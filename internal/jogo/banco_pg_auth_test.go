package jogo

import (
	"crypto/rand"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestPostgresHardeningO1_DesvincularSocialSemWriteSkewDuasInstancias valida que
// SELECT ... FOR UPDATE na linha de contas bloqueia write skew em PostgreSQL 17
// (READ COMMITTED) mesmo entre duas instâncias independentes sem b.txMu compartilhado.
func TestPostgresHardeningO1_DesvincularSocialSemWriteSkewDuasInstancias(t *testing.T) {
	b1, dsn := abrirPostgresTeste(t, true)
	b2, err := AbrirOpcoes(dsn, true)
	if err != nil {
		t.Fatalf("abrir segunda instância PG no mesmo schema: %v", err)
	}
	t.Cleanup(func() { _ = b2.Fechar() })

	for rodada := 0; rodada < 15; rodada++ {
		nome := fmt.Sprintf("SkewPG%02d", rodada)
		conta, criado, err := b1.CadastrarSocial(nome, "google", fmt.Sprintf("sub-g-%d", rodada), "s@ex.com")
		if err != nil || !criado {
			t.Fatalf("rodada %d cadastrar: criado=%v err=%v", rodada, criado, err)
		}
		if err := b1.VincularIdentidadeSocial(conta, "apple", fmt.Sprintf("sub-a-%d", rodada), "s@ex.com"); err != nil {
			t.Fatalf("rodada %d vincular apple: %v", rodada, err)
		}

		start := make(chan struct{})
		var wg sync.WaitGroup
		var ok1, ok2 bool
		var err1, err2 error
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			ok1, err1 = b1.DesvincularIdentidadeSocial(conta, "google")
		}()
		go func() {
			defer wg.Done()
			<-start
			ok2, err2 = b2.DesvincularIdentidadeSocial(conta, "apple")
		}()
		close(start)
		wg.Wait()

		est, err := b1.EstadoAcesso(conta)
		if err != nil {
			t.Fatalf("rodada %d EstadoAcesso: %v", rodada, err)
		}
		if !est.TemSenha && len(est.Identidades) == 0 {
			t.Fatalf("write skew na rodada %d: okG=%v(err=%v) okA=%v(err=%v) deixou conta sem métodos de acesso!",
				rodada, ok1, err1, ok2, err2)
		}
		if ok1 && ok2 {
			t.Fatalf("rodada %d: ambos desvincularam simultaneamente (okG=%v okA=%v)", rodada, ok1, ok2)
		}
		if !ok1 && !ok2 {
			t.Fatalf("rodada %d: nenhum conseguiu desvincular (errG=%v errA=%v)", rodada, err1, err2)
		}
		if len(est.Identidades) != 1 {
			t.Fatalf("rodada %d: esperava exatamente 1 identidade restante, obteve %d", rodada, len(est.Identidades))
		}
	}
}

// TestPostgresHardeningO1_RedefinirSenhaReplay20xSemFilaArgonERevogacaoAgentes valida no PG17:
// 1) 20 goroutines disputando o mesmo token de recuperação só executam 1 hash Argon2id (sem DoS da fila);
// 2) sessões, chave eco_, tokens OAuth (e caches) e outros tokens de recuperação são revogados.
func TestPostgresHardeningO1_RedefinirSenhaReplay20xSemFilaArgonERevogacaoAgentes(t *testing.T) {
	b, _ := abrirPostgresTeste(t, false)

	conta, ok, err := b.CadastrarSocial("ResetPG17", "google", "sub-reset-pg17", "reset@pg.ex")
	if err != nil || !ok {
		t.Fatalf("CadastrarSocial PG: ok=%v err=%v", ok, err)
	}
	sess, err := b.CriarSessao(conta)
	if err != nil {
		t.Fatal(err)
	}
	chave, err := b.GerarChave(conta)
	if err != nil {
		t.Fatal(err)
	}
	agora := time.Now().UnixMilli()
	if !b.CriarClienteOAuth("cli-pg-reset", "App PG Reset", []string{"https://cliente.ex/cb"}, agora) {
		t.Fatal("CriarClienteOAuth PG falhou")
	}
	autID, err := b.CriarAutorizacao(conta, "cli-pg-reset", "vale:ler vale:jogar", "https://vale.ex/mcp", agora)
	if err != nil {
		t.Fatal(err)
	}
	tokAcesso := "vat_pg_reset_acesso_1234567890"
	tokRefresh := "vrt_pg_reset_refresh_1234567890"
	if err := b.GuardarTokenOAuth(tokAcesso, "acesso", autID, "vale:ler vale:jogar", agora+3600_000); err != nil {
		t.Fatal(err)
	}
	if err := b.GuardarTokenOAuth(tokRefresh, "renovacao", autID, "vale:ler vale:jogar", agora+86400_000); err != nil {
		t.Fatal(err)
	}
	// Aquece os caches em memória.
	_, _ = b.ContaDaSessaoRapida(sess)
	_, _ = b.ContaDaChave(chave)
	_, _ = b.TokenOAuth(tokAcesso, "acesso")

	tokRec, err := b.CriarTokenRecuperacao(conta, TipoRecuperarSenha, "reset@pg.ex", 600_000)
	if err != nil {
		t.Fatal(err)
	}
	tokEmailPend, err := b.CriarTokenRecuperacao(conta, TipoVerificarEmail, "reset@pg.ex", 600_000)
	if err != nil {
		t.Fatal(err)
	}

	const n = 20
	var aceitos, rejeitados atomic.Int32
	start := make(chan struct{})
	var wg sync.WaitGroup
	inicio := time.Now()
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			cid, _, err := b.RedefinirSenhaComToken(tokRec, "NovaSenhaFortePG#2026")
			if err == nil && cid == conta {
				aceitos.Add(1)
			} else if errors.Is(err, ErrTokenRecuperacaoInvalid) {
				rejeitados.Add(1)
			} else {
				t.Errorf("erro inesperado RedefinirSenhaComToken PG: cid=%d err=%v", cid, err)
			}
		}()
	}
	close(start)
	wg.Wait()
	dur := time.Since(inicio)

	if aceitos.Load() != 1 || rejeitados.Load() != n-1 {
		t.Fatalf("replay 20x PG: aceitos=%d rejeitados=%d (dur=%v)", aceitos.Load(), rejeitados.Load(), dur)
	}
	if dur > 12*time.Second {
		t.Fatalf("replay 20x PG demorou %v — deduplicação pré-Argon2id não evitou fila!", dur)
	}
	if _, ok := b.ContaDaSessaoRapida(sess); ok {
		t.Fatal("sessão permaneceu ativa no cache após recuperação no PG17")
	}
	if _, ok := b.ContaDaChave(chave); ok {
		t.Fatal("chave eco_ permaneceu ativa após recuperação no PG17")
	}
	if _, ok := b.TokenOAuth(tokAcesso, "acesso"); ok {
		t.Fatal("token OAuth de acesso permaneceu ativo após recuperação no PG17")
	}
	if _, ok := b.TokenOAuth(tokRefresh, "renovacao"); ok {
		t.Fatal("token OAuth de renovação permaneceu ativo após recuperação no PG17")
	}
	if _, ok := b.ConsultarTokenRecuperacao(tokEmailPend, TipoVerificarEmail); ok {
		t.Fatal("token de verificação pendente permaneceu ativo após recuperação no PG17")
	}
}

// TestPostgresHardeningO1_Sprint1a4AuthMFAESocialECascade garante cobertura permanente na CI
// PostgreSQL 17 de todas as tabelas e fluxos de MFA, dispositivos, social, e-mail, trilha e exclusão em cascata.
func TestPostgresHardeningO1_Sprint1a4AuthMFAESocialECascade(t *testing.T) {
	b, _ := abrirPostgresTeste(t, true)
	m := NewMundo(b, &OpcoesMundo{Agora: 1_700_000_000_000, Sorte: CriarSorteio(42)})
	t.Cleanup(m.Fechar)

	k1, k2 := make([]byte, 32), make([]byte, 32)
	_, _ = rand.Read(k1)
	_, _ = rand.Read(k2)
	cofre1, err := NovoCofre(map[string][]byte{"k1": k1}, "k1")
	if err != nil {
		t.Fatal(err)
	}
	cofre2, err := NovoCofre(map[string][]byte{"k1": k1, "k2": k2}, "k2")
	if err != nil {
		t.Fatal(err)
	}

	conta, ok, err := b.CadastrarSocial("AuthFullPG", "google", "sub-auth-full-pg", "auth@pg.ex")
	if err != nil || !ok {
		t.Fatalf("CadastrarSocial: ok=%v err=%v", ok, err)
	}

	// 1) MFA: cadastro, TOTP replay 20x, recovery replay 20x, dispositivo confiável e rotação de cofre.
	cad, err := b.IniciarCadastroMFA(conta, "AuthFullPG", "ValeDosEcos", cofre1)
	if err != nil {
		t.Fatalf("IniciarCadastroMFA PG: %v", err)
	}
	t0 := time.Unix(1_700_000_000, 0)
	cod0, err := CodigoTOTP(cad.Segredo, t0)
	if err != nil {
		t.Fatal(err)
	}
	codsRec, err := b.ConfirmarCadastroMFA(conta, cod0, cofre1, t0)
	if err != nil || len(codsRec) != MFACodigosRecuperacaoQtd {
		t.Fatalf("ConfirmarCadastroMFA PG: len=%d err=%v", len(codsRec), err)
	}

	t1 := t0.Add(30 * time.Second)
	cod1, _ := CodigoTOTP(cad.Segredo, t1)
	var okTOTP atomic.Int32
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if okV, errV := b.VerificarTOTP(conta, cod1, cofre1, t1); okV && errV == nil {
				okTOTP.Add(1)
			}
		}()
	}
	close(start)
	wg.Wait()
	if okTOTP.Load() != 1 {
		t.Fatalf("VerificarTOTP replay 20x PG aceitou %d vezes (esperado 1)", okTOTP.Load())
	}

	var okRec atomic.Int32
	start2 := make(chan struct{})
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start2
			if okC, errC := b.ConsumirCodigoRecuperacao(conta, codsRec[0], t1.UnixMilli()); okC && errC == nil {
				okRec.Add(1)
			}
		}()
	}
	close(start2)
	wg.Wait()
	if okRec.Load() != 1 {
		t.Fatalf("ConsumirCodigoRecuperacao replay 20x PG aceitou %d vezes (esperado 1)", okRec.Load())
	}

	tokDisp, _, err := b.CriarDispositivoConfiavelComRotulo(conta, "Chrome Linux PG", t1.UnixMilli())
	if err != nil {
		t.Fatalf("CriarDispositivoConfiavelComRotulo PG: %v", err)
	}
	if okD, err := b.ValidarDispositivoConfiavel(conta, tokDisp, t1.UnixMilli()+1000); err != nil || !okD {
		t.Fatalf("ValidarDispositivoConfiavel PG: ok=%v err=%v", okD, err)
	}
	if rot, err := b.RotacionarCofreMFA(cofre2); err != nil || rot != 1 {
		t.Fatalf("RotacionarCofreMFA PG: rot=%d err=%v", rot, err)
	}

	// 2) Verificação de e-mail replay 20x + trilha de segurança.
	tokEmail, err := b.CriarTokenRecuperacao(conta, TipoVerificarEmail, "auth.ver@pg.ex", 600_000)
	if err != nil {
		t.Fatal(err)
	}
	var okEm atomic.Int32
	start3 := make(chan struct{})
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start3
			if cid, _, err := b.ConfirmarVerificacaoEmail(tokEmail); err == nil && cid == conta {
				okEm.Add(1)
			}
		}()
	}
	close(start3)
	wg.Wait()
	if okEm.Load() != 1 {
		t.Fatalf("ConfirmarVerificacaoEmail replay 20x PG aceitou %d vezes (esperado 1)", okEm.Load())
	}
	b.RegistrarEventoSeguranca(conta, EventoEmailVerificado, "Chrome Linux PG", t1.UnixMilli())
	evs, err := b.ListarEventosSeguranca(conta, 10)
	if err != nil || len(evs) == 0 {
		t.Fatalf("ListarEventosSeguranca PG: len=%d err=%v", len(evs), err)
	}

	// 3) Exclusão agendada + ApagarContasVencidas: ON DELETE CASCADE limpa tabelas filhas e anonimiza negócios.
	if err := b.RegistrarNegocio("pao", 2, 10, conta, t1.UnixMilli()); err != nil {
		t.Fatalf("RegistrarNegocio PG: %v", err)
	}
	em, err := b.AgendarExclusao(conta, t1.UnixMilli())
	if err != nil {
		t.Fatalf("AgendarExclusao PG: %v", err)
	}
	if apagadas := m.ApagarContasVencidas(em + 1); apagadas != 1 {
		t.Fatalf("ApagarContasVencidas PG: esperava 1, obteve %d", apagadas)
	}
	for _, tabela := range []string{
		"identidades_sociais",
		"tokens_recuperacao",
		"mfa_totp",
		"mfa_codigos",
		"mfa_dispositivos",
		"eventos_seguranca",
	} {
		var n int
		if err := b.queryRow("SELECT COUNT(*) FROM "+tabela+" WHERE conta = ?", conta).Scan(&n); err != nil {
			t.Fatalf("contar %s PG: %v", tabela, err)
		}
		if n != 0 {
			t.Fatalf("ON DELETE CASCADE falhou em %s: sobraram %d linhas", tabela, n)
		}
	}
	var compradorAnon int64
	if err := b.queryRow(`SELECT comprador FROM negocios WHERE item = ? AND em = ?`, "pao", t1.UnixMilli()).Scan(&compradorAnon); err != nil {
		t.Fatalf("consultar negocio anonimizado PG: %v", err)
	}
	if compradorAnon != 0 {
		t.Fatalf("esperava comprador anonimizado=0 após ApagarContasVencidas, obteve %d", compradorAnon)
	}
}
