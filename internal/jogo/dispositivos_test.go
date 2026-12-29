package jogo

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestResumirDispositivo(t *testing.T) {
	casos := []struct {
		ua   string
		want string
	}{
		{"", "Navegador desconhecido"},
		{"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36", "Chrome · Windows"},
		{"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 Edg/131.0.0.0", "Edge · Windows"},
		{"Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Mobile/15E148 Safari/604.1", "Safari · iPhone"},
		{"Mozilla/5.0 (Linux; Android 15; Pixel 9) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36", "Chrome · Android"},
		{"Mozilla/5.0 (X11; Linux x86_64; rv:132.0) Gecko/20100101 Firefox/132.0", "Firefox · Linux"},
		{"Mozilla/5.0 (Macintosh; Intel Mac OS X 14_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Safari/605.1.15", "Safari · macOS"},
		{"Mozilla/5.0 (Linux; Android 14; SM-S918B) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/26.0 Chrome/122.0.0.0 Mobile Safari/537.36", "Samsung Internet · Android"},
		{"curl/8.10.1", "Cliente de API"},
		{"Go-http-client/2.0", "Cliente de API"},
		{"<script>alert(1)</script>", "Navegador desconhecido"},
	}
	for _, c := range casos {
		if got := ResumirDispositivo(c.ua); got != c.want {
			t.Errorf("ResumirDispositivo(%q) = %q, esperado %q", c.ua, got, c.want)
		}
	}
	if limpo := SanitizarRotuloDispositivo("  Chrome\n\t<script> · Windows  "); limpo != "Chrome script · Windows" {
		t.Fatalf("SanitizarRotuloDispositivo inesperado: %q", limpo)
	}
}

func exercitarDispositivosESeguranca(t *testing.T, b *Banco) {
	t.Helper()
	ana, ok, err := b.CriarConta("AnaDisp", "senha-forte-dispositivos")
	if err != nil || !ok {
		t.Fatalf("CriarConta Ana: ok=%v err=%v", ok, err)
	}
	bia, ok, err := b.CriarConta("BiaDisp", "senha-forte-dispositivos")
	if err != nil || !ok {
		t.Fatalf("CriarConta Bia: ok=%v err=%v", ok, err)
	}

	t0 := time.Now().UnixMilli()
	s1, err := b.CriarSessaoDetalhada(ana, 0, "Chrome · Windows", t0)
	if err != nil {
		t.Fatalf("CriarSessaoDetalhada s1: %v", err)
	}
	s2, err := b.CriarSessaoDetalhada(ana, t0+1000, "Safari · iPhone", t0+1000)
	if err != nil {
		t.Fatalf("CriarSessaoDetalhada s2: %v", err)
	}
	s3, err := b.CriarSessaoDetalhada(ana, 0, "Firefox · Linux", t0+2000)
	if err != nil {
		t.Fatalf("CriarSessaoDetalhada s3: %v", err)
	}
	sBia, err := b.CriarSessaoDetalhada(bia, 0, "Edge · Windows", t0+3000)
	if err != nil {
		t.Fatalf("CriarSessaoDetalhada sBia: %v", err)
	}

	// Toque dentro do intervalo de 5 min é amortecido; depois de 5 min atualiza ultimo_uso.
	b.TocarSessao(s1, t0+60_000)
	b.TocarSessao(s1, t0+IntervaloToqueSessaoMs+10_000)

	sessoes, err := b.ListarSessoesAtivas(ana, s1, t0+IntervaloToqueSessaoMs+20_000)
	if err != nil {
		t.Fatalf("ListarSessoesAtivas: %v", err)
	}
	if len(sessoes) != 3 {
		t.Fatalf("esperava 3 sessões ativas, veio %d", len(sessoes))
	}
	// A sessão atual sempre fica no topo e nunca expõe token nem hash.
	if !sessoes[0].Atual || sessoes[0].Rotulo != "Chrome · Windows" {
		t.Fatalf("sessão atual deveria ficar no topo: %+v", sessoes[0])
	}
	if sessoes[0].UltimoUso != t0+IntervaloToqueSessaoMs+10_000 {
		t.Fatalf("ultimo_uso da s1 não atualizou após 5 min: %d", sessoes[0].UltimoUso)
	}
	for _, s := range sessoes {
		if !strings.HasPrefix(s.ID, "ses_") || strings.Contains(s.ID, s1) || strings.Contains(s.ID, Resumo(s1)) {
			t.Fatalf("id público inválido ou vazando token: %q", s.ID)
		}
	}

	// Bia não consegue revogar sessão da Ana.
	if _, _, rem, err := b.RevogarSessaoPorID(bia, sessoes[1].ID); err != nil || rem {
		t.Fatalf("Bia não deveria revogar sessão da Ana: rem=%v err=%v", rem, err)
	}

	// Ana revoga uma sessão específica (s3) e recebe o hash para expulsão imediata do WS.
	var idS3 string
	for _, s := range sessoes {
		if s.Rotulo == "Firefox · Linux" {
			idS3 = s.ID
		}
	}
	if idS3 == "" {
		t.Fatalf("não encontrou id da sessão s3 em %+v", sessoes)
	}
	hashS3, rotS3, rem, err := b.RevogarSessaoPorID(ana, idS3)
	if err != nil || !rem || hashS3 != Resumo(s3) || rotS3 != "Firefox · Linux" {
		t.Fatalf("RevogarSessaoPorID s3: hash=%q rot=%q rem=%v err=%v", hashS3, rotS3, rem, err)
	}
	if _, ok := b.ContaDaSessaoRapida(s3); ok {
		t.Fatal("s3 deveria estar invalidada imediatamente após RevogarSessaoPorID")
	}

	// Gera chave Eco e autorização OAuth para garantir que RevogarOutrasSessoes não derruba agentes/apps.
	chaveEco, err := b.GerarChave(ana)
	if err != nil {
		t.Fatal(err)
	}
	if !b.CriarClienteOAuth("vc_disp", "AppDisp", []string{"http://127.0.0.1/cb"}, t0) {
		t.Fatal("CriarClienteOAuth")
	}
	if _, err := b.CriarAutorizacao(ana, "vc_disp", "vale:ler", "https://vale.exemplo/mcp", t0); err != nil {
		t.Fatal(err)
	}

	// Revogar outras sessões encerra s2, preserva s1, preserva sBia, chave Eco e OAuth.
	removidas, err := b.RevogarOutrasSessoes(ana, s1)
	if err != nil || removidas != 1 {
		t.Fatalf("RevogarOutrasSessoes: removidas=%d err=%v (esperado 1)", removidas, err)
	}
	if _, ok := b.ContaDaSessaoRapida(s2); ok {
		t.Fatal("s2 deveria ter sido revogada")
	}
	if c, ok := b.ContaDaSessaoRapida(s1); !ok || c != ana {
		t.Fatalf("s1 deveria continuar ativa: c=%d ok=%v", c, ok)
	}
	if c, ok := b.ContaDaSessaoRapida(sBia); !ok || c != bia {
		t.Fatalf("sBia deveria continuar ativa: c=%d ok=%v", c, ok)
	}
	if c, ok := b.ContaDaChave(chaveEco); !ok || c != ana {
		t.Fatal("chave Eco não deveria ser afetada por RevogarOutrasSessoes")
	}
	if apps := b.Autorizacoes(ana); len(apps) != 1 {
		t.Fatalf("apps OAuth não deveriam ser afetados: %d", len(apps))
	}

	// Navegadores confiáveis (MFA): listagem, destaque do atual e revogação individual.
	d1, _, err := b.CriarDispositivoConfiavelComRotulo(ana, "Chrome · Windows", t0)
	if err != nil {
		t.Fatal(err)
	}
	d2, _, err := b.CriarDispositivoConfiavelComRotulo(ana, "Safari · iPhone", t0+5000)
	if err != nil {
		t.Fatal(err)
	}
	confs, err := b.ListarDispositivosConfiaveis(ana, d1, t0+10_000)
	if err != nil || len(confs) != 2 {
		t.Fatalf("ListarDispositivosConfiaveis: len=%d err=%v", len(confs), err)
	}
	if !confs[0].Atual || confs[0].Rotulo != "Chrome · Windows" {
		t.Fatalf("navegador confiável atual deveria ficar no topo: %+v", confs[0])
	}
	// Bia não revoga navegador da Ana.
	if _, _, rem, err := b.RevogarDispositivoConfiavelPorID(bia, confs[1].ID); err != nil || rem {
		t.Fatalf("Bia não deveria revogar dispositivo da Ana: rem=%v err=%v", rem, err)
	}
	hashD2, rotD2, rem, err := b.RevogarDispositivoConfiavelPorID(ana, confs[1].ID)
	if err != nil || !rem || hashD2 != Resumo(d2) || rotD2 != "Safari · iPhone" {
		t.Fatalf("RevogarDispositivoConfiavelPorID d2: hash=%q rot=%q rem=%v err=%v", hashD2, rotD2, rem, err)
	}
	if okVal, err := b.ValidarDispositivoConfiavel(ana, d2, t0+20_000); err != nil || okVal {
		t.Fatalf("d2 revogado não deveria validar: ok=%v err=%v", okVal, err)
	}
	if okVal, err := b.ValidarDispositivoConfiavel(ana, d1, t0+20_000); err != nil || !okVal {
		t.Fatalf("d1 deveria continuar válido: ok=%v err=%v", okVal, err)
	}

	// Trilha de segurança: ordenação decrescente, isolamento por conta e poda em MaxEventosSegurancaPorConta.
	for i := 0; i < MaxEventosSegurancaPorConta+15; i++ {
		if err := b.RegistrarEventoSeguranca(ana, EventoSessaoRevogada, fmt.Sprintf("Chrome · Windows #%03d", i), t0+int64(i)*1000); err != nil {
			t.Fatalf("RegistrarEventoSeguranca %d: %v", i, err)
		}
	}
	if err := b.RegistrarEventoSeguranca(bia, EventoSenhaAlterada, "Edge · Windows", t0+999_999); err != nil {
		t.Fatal(err)
	}
	evs, err := b.ListarEventosSeguranca(ana, 50)
	if err != nil || len(evs) != 50 {
		t.Fatalf("ListarEventosSeguranca(50): len=%d err=%v", len(evs), err)
	}
	if evs[0].Detalhe != fmt.Sprintf("Chrome · Windows #%03d", MaxEventosSegurancaPorConta+14) {
		t.Fatalf("evento mais recente inesperado: %+v", evs[0])
	}
	if evs[0].Titulo != "Aparelho desconectado" {
		t.Fatalf("título inesperado: %q", evs[0].Titulo)
	}
	var totalAna int
	if err := b.queryRow(`SELECT COUNT(*) FROM eventos_seguranca WHERE conta = ?`, ana).Scan(&totalAna); err != nil {
		t.Fatal(err)
	}
	if totalAna != MaxEventosSegurancaPorConta {
		t.Fatalf("poda de eventos_seguranca: total=%d, esperado %d", totalAna, MaxEventosSegurancaPorConta)
	}
	evsBia, err := b.ListarEventosSeguranca(bia, 20)
	if err != nil || len(evsBia) != 1 || evsBia[0].Tipo != EventoSenhaAlterada {
		t.Fatalf("eventos da Bia inesperados: %+v err=%v", evsBia, err)
	}
}

func TestDispositivosEEventosSegurancaSQLite(t *testing.T) {
	b, err := Abrir(filepath.Join(t.TempDir(), "disp.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	exercitarDispositivosESeguranca(t, b)
}

func TestMigracaoBackfillDispositivosLegados(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "legado.db")
	b, err := Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	ana, _, err := b.CriarConta("AnaLegada", "senha-forte-legada")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UnixMilli()
	exp := now + DiasSessao*msPorDia
	// Simula linhas antigas gravadas antes da Sprint 4 (id_publico = '', criado = 0, ultimo_uso = 0).
	if _, err := b.exec(`INSERT INTO sessoes (token, conta, expira, mfa_em, id_publico, rotulo, criado, ultimo_uso) VALUES (?, ?, ?, ?, '', '', 0, 0)`,
		Resumo("tok-legado-1"), ana, exp, now+5000); err != nil {
		t.Fatal(err)
	}
	if _, err := b.exec(`INSERT INTO mfa_dispositivos (token, conta, criado, expira, usado_em, id_publico, rotulo) VALUES (?, ?, ?, ?, ?, '', '')`,
		Resumo("disp-legado-1"), ana, now, exp, now+1000); err != nil {
		t.Fatal(err)
	}
	_ = b.Fechar()

	// Reabrir aplica o backfill determinístico.
	b2, err := Abrir(arq)
	if err != nil {
		t.Fatalf("reabrir: %v", err)
	}
	defer b2.Fechar()
	sessoes, err := b2.ListarSessoesAtivas(ana, "tok-legado-1", now+10_000)
	if err != nil || len(sessoes) != 1 {
		t.Fatalf("sessões pós-backfill: %+v err=%v", sessoes, err)
	}
	if !strings.HasPrefix(sessoes[0].ID, "ses_") || !sessoes[0].Atual || sessoes[0].CriadoEm != now || sessoes[0].UltimoUso != now+5000 {
		t.Fatalf("metadados backfill sessão inesperados: %+v", sessoes[0])
	}
	confs, err := b2.ListarDispositivosConfiaveis(ana, "disp-legado-1", now+10_000)
	if err != nil || len(confs) != 1 {
		t.Fatalf("confiáveis pós-backfill: %+v err=%v", confs, err)
	}
	if !strings.HasPrefix(confs[0].ID, "dsp_") || !confs[0].Atual || confs[0].Rotulo != "Navegador desconhecido" {
		t.Fatalf("metadados backfill confiável inesperados: %+v", confs[0])
	}
}

func TestDispositivosConcorrenciaRace(t *testing.T) {
	b, err := Abrir(filepath.Join(t.TempDir(), "disp-race.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	conta, _, err := b.CriarConta("RaceDisp", "senha-forte-race")
	if err != nil {
		t.Fatal(err)
	}
	tokBase, err := b.CriarSessaoDetalhada(conta, 0, "Chrome · Linux", time.Now().UnixMilli())
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errCh := make(chan error, 32)
	for g := 0; g < 6; g++ {
		g := g
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 10; i++ {
				now := time.Now().UnixMilli()
				tok, err := b.CriarSessaoDetalhada(conta, 0, fmt.Sprintf("Firefox · Linux %d", g), now)
				if err != nil {
					errCh <- err
					return
				}
				b.TocarSessao(tok, now+IntervaloToqueSessaoMs+1)
				if _, err := b.ListarSessoesAtivas(conta, tokBase, now); err != nil {
					errCh <- err
					return
				}
				if err := b.RegistrarEventoSeguranca(conta, EventoSessaoRevogada, "Firefox · Linux", now); err != nil {
					errCh <- err
					return
				}
				if err := b.EncerrarSessao(tok); err != nil {
					errCh <- err
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("erro em concorrência dispositivos: %v", err)
	}
}

func TestPostgresDispositivosEEventosSeguranca(t *testing.T) {
	b, dsn := abrirPostgresTeste(t, true)
	exercitarDispositivosESeguranca(t, b)

	// Simula banco PG anterior à Sprint 4 (sem colunas novas e sem eventos_seguranca) e valida migração + backfill.
	ana, _ := b.ContaPorNome("AnaDisp")
	for _, stmt := range []string{
		`DROP TABLE IF EXISTS eventos_seguranca`,
		`DROP INDEX IF EXISTS idx_sessoes_conta_id_publico`,
		`DROP INDEX IF EXISTS idx_mfa_dispositivos_conta_id_publico`,
		`ALTER TABLE sessoes DROP COLUMN id_publico, DROP COLUMN rotulo, DROP COLUMN criado, DROP COLUMN ultimo_uso`,
		`ALTER TABLE mfa_dispositivos DROP COLUMN id_publico, DROP COLUMN rotulo`,
	} {
		if _, err := b.DB.Exec(stmt); err != nil {
			t.Fatalf("preparar legado PG (%s): %v", stmt, err)
		}
	}
	b2, err := Abrir(dsn)
	if err != nil {
		t.Fatalf("reabrir PG migrando Sprint 4: %v", err)
	}
	defer b2.Fechar()
	sessoes, err := b2.ListarSessoesAtivas(ana, "", time.Now().UnixMilli())
	if err != nil || len(sessoes) == 0 || !strings.HasPrefix(sessoes[0].ID, "ses_") {
		t.Fatalf("sessões pós-migração PG inesperadas: %+v err=%v", sessoes, err)
	}
	confs, err := b2.ListarDispositivosConfiaveis(ana, "", time.Now().UnixMilli())
	if err != nil || len(confs) == 0 || !strings.HasPrefix(confs[0].ID, "dsp_") {
		t.Fatalf("confiáveis pós-migração PG inesperados: %+v err=%v", confs, err)
	}
}
