package transporte

import (
	"crypto/rand"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func TestAuditoriaCabecalhosCSRFELimites(t *testing.T) {
	st := novoServidorMFATeste(t, true, true)
	orig := st.http.URL

	// 1. Cabeçalhos de segurança na página principal e nos ativos estáticos.
	resp, _, _ := st.req("GET", "/", nil, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("GET /: %d", resp.StatusCode)
	}
	for hdr, esperado := range map[string]string{
		"X-Content-Type-Options":  "nosniff",
		"Referrer-Policy":         "no-referrer",
		"X-Frame-Options":         "DENY",
		"Permissions-Policy":      "camera=(), microphone=(), geolocation=()",
		"Content-Security-Policy": st.srv.csp,
	} {
		if got := resp.Header.Get(hdr); got != esperado {
			t.Errorf("GET / cabeçalho %s = %q, esperado %q", hdr, got, esperado)
		}
	}

	// 2. pessoa.bin nunca recebe Content-Encoding: gzip (já é gzip interno p/ DecompressionStream).
	respBin, _, _ := st.req("GET", "/arte/pessoa.bin", nil, map[string]string{"Accept-Encoding": "gzip"})
	if respBin.StatusCode != 200 {
		t.Fatalf("GET /arte/pessoa.bin: %d", respBin.StatusCode)
	}
	if enc := respBin.Header.Get("Content-Encoding"); enc != "" {
		t.Fatalf("/arte/pessoa.bin não pode ser recomprimido: Content-Encoding=%q", enc)
	}

	// 3. 404 também protege contra MIME sniffing.
	resp404, _, _ := st.req("GET", "/rota-inexistente-auditoria", nil, nil)
	if resp404.StatusCode != 404 || resp404.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("404 sem nosniff: status=%d hdr=%q", resp404.StatusCode, resp404.Header.Get("X-Content-Type-Options"))
	}

	// 4. Cabeçalhos de rotas sensíveis JSON + rejeição CSRF (Origin externa e Content-Type errado).
	respReg, _, raw := st.req("POST", "/api/registrar", map[string]any{"nome": "AudSeg", "senha": "frase-forte-auditoria", "cookie": true}, map[string]string{"Origin": orig})
	if respReg.StatusCode != 200 {
		t.Fatalf("registrar: %d %s", respReg.StatusCode, raw)
	}
	ck, _ := cookieDe(respReg, "vale_0")

	respDisp, _, _ := st.req("GET", "/api/conta/dispositivos", nil, map[string]string{"Cookie": ck})
	if respDisp.StatusCode != 200 {
		t.Fatalf("GET dispositivos: %d", respDisp.StatusCode)
	}
	for hdr, esperado := range map[string]string{
		"Cache-Control":          "no-store",
		"X-Content-Type-Options": "nosniff",
		"Referrer-Policy":        "no-referrer",
		"X-Frame-Options":        "DENY",
	} {
		if got := respDisp.Header.Get(hdr); got != esperado {
			t.Errorf("GET /api/conta/dispositivos cabeçalho %s = %q, esperado %q", hdr, got, esperado)
		}
	}

	// Origin de outro site é bloqueada com 403.
	respCSRF, _, _ := st.req("POST", "/api/conta/dispositivos/sessoes/revogar-outras", map[string]any{}, map[string]string{"Origin": "https://malicioso.exemplo", "Cookie": ck})
	if respCSRF.StatusCode != 403 {
		t.Fatalf("CSRF com Origin externa deveria devolver 403, veio %d", respCSRF.StatusCode)
	}

	// Rate limit nas rotas endurecidas (/api/conta/dispositivos/* e /api/chave).
	st.srv.cfg.LimiteContas = 3
	hdrOK := map[string]string{"Origin": orig, "Cookie": ck}
	for i := 0; i < 3; i++ {
		r, _, _ := st.req("POST", "/api/conta/dispositivos/sessoes/revogar-outras", map[string]any{}, hdrOK)
		if r.StatusCode != 200 {
			t.Fatalf("tentativa %d deveria passar: %d", i+1, r.StatusCode)
		}
	}
	r429, _, _ := st.req("POST", "/api/conta/dispositivos/sessoes/revogar-outras", map[string]any{}, hdrOK)
	if r429.StatusCode != http.StatusTooManyRequests || r429.Header.Get("Retry-After") != "600" {
		t.Fatalf("4ª tentativa deveria retornar 429 Retry-After=600, veio %d (%q)", r429.StatusCode, r429.Header.Get("Retry-After"))
	}

	for i := 0; i < 3; i++ {
		r, _, _ := st.req("POST", "/api/chave", map[string]any{}, hdrOK)
		if r.StatusCode != 200 {
			t.Fatalf("chave tentativa %d deveria passar: %d", i+1, r.StatusCode)
		}
	}
	rChave429, _, _ := st.req("POST", "/api/chave", map[string]any{}, hdrOK)
	if rChave429.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("4ª geração de chave deveria retornar 429, veio %d", rChave429.StatusCode)
	}
}

func TestAuditoriaRotacaoChavesBackupEMFA(t *testing.T) {
	chV1 := make([]byte, 32)
	chV2 := make([]byte, 32)
	_, _ = rand.Read(chV1)
	_, _ = rand.Read(chV2)

	// 1. Checklist de rotação do cofre de backup (v1 -> v1+v2 -> somente v2).
	cofreV1, err := jogo.NovoCofre(map[string][]byte{"v1": chV1}, "v1")
	if err != nil {
		t.Fatal(err)
	}
	aadBackup := []byte("backup:2026-12-28")
	envV1, err := cofreV1.Cifrar([]byte("dados-backup-simulado"), aadBackup)
	if err != nil {
		t.Fatal(err)
	}
	cofreTransicao, err := jogo.NovoCofre(map[string][]byte{"v1": chV1, "v2": chV2}, "v2")
	if err != nil {
		t.Fatal(err)
	}
	if !cofreTransicao.PrecisaRotacao(envV1) {
		t.Fatal("envelope v1 deveria indicar PrecisaRotacao com ativa=v2")
	}
	claro, err := cofreTransicao.Decifrar(envV1, aadBackup)
	if err != nil || string(claro) != "dados-backup-simulado" {
		t.Fatalf("decifrar v1 na transição falhou: %q %v", claro, err)
	}
	envV2, err := cofreTransicao.Cifrar(claro, aadBackup)
	if err != nil || !strings.HasPrefix(envV2, "v1.v2.") {
		t.Fatalf("envelope v2 inesperado: %q err=%v", envV2, err)
	}
	cofreSoV2, err := jogo.NovoCofre(map[string][]byte{"v2": chV2}, "v2")
	if err != nil {
		t.Fatal(err)
	}
	if prova, err := cofreSoV2.Decifrar(envV2, aadBackup); err != nil || string(prova) != "dados-backup-simulado" {
		t.Fatalf("decifrar v2 somente com v2 falhou: %q %v", prova, err)
	}
	if _, err := cofreSoV2.Decifrar(envV1, aadBackup); err == nil {
		t.Fatal("envelope v1 não deveria abrir depois que v1 foi removida")
	}

	// 2. Checklist de rotação do cofre MFA (v1 -> v1+v2 -> somente v2) mantendo TOTP funcional.
	b, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	conta, _, err := b.CriarConta("RotMFA", "senha-forte-rotacao")
	if err != nil {
		t.Fatal(err)
	}
	agora := time.Unix(1_800_000_000, 0)
	cad, err := b.IniciarCadastroMFAEm(conta, "RotMFA", jogo.TOTPIssuerPadrao, cofreV1, agora.UnixMilli())
	if err != nil {
		t.Fatal(err)
	}
	cod1, err := jogo.CodigoTOTP(cad.Segredo, agora)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.ConfirmarCadastroMFA(conta, cod1, cofreV1, agora); err != nil {
		t.Fatal(err)
	}
	// Fail-closed: tentar subir somente com v2 antes de rotacionar recusa a partida.
	if _, err := b.RotacionarCofreMFA(cofreSoV2); err == nil {
		t.Fatal("esperava falha ao iniciar só com v2 antes da rotação")
	}
	// Transição v1+v2 recifra automaticamente para v2.
	recifrados, err := b.RotacionarCofreMFA(cofreTransicao)
	if err != nil || recifrados != 1 {
		t.Fatalf("RotacionarCofreMFA transição: n=%d err=%v", recifrados, err)
	}
	// Agora somente com v2: 0 pendentes e TOTP continua validando normalmente.
	recifrados2, err := b.RotacionarCofreMFA(cofreSoV2)
	if err != nil || recifrados2 != 0 {
		t.Fatalf("RotacionarCofreMFA pós-rotação: n=%d err=%v", recifrados2, err)
	}
	agoraDepois := agora.Add(35 * time.Second)
	cod2, _ := jogo.CodigoTOTP(cad.Segredo, agoraDepois)
	if ok, err := b.VerificarTOTP(conta, cod2, cofreSoV2, agoraDepois); err != nil || !ok {
		t.Fatalf("VerificarTOTP após rotação v2 falhou: ok=%v err=%v", ok, err)
	}
}
