package transporte

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"io"
	"io/fs"
	"math"
	"math/big"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	"github.com/bascowave/vale-dos-ecos/web"
)

// O4-1 (M14-WS/MCP) e O4-2 (M14-CSP):
// - /ws rejeita Host estranho (DNS rebinding) quando servidor escuta em loopback;
// - /mcp sempre devolve Cache-Control: no-store e X-Content-Type-Options: nosniff;
// - CSP sem 'unsafe-inline', com object-src 'none' e connect-src restrito (wss://<host> explícito em produção para Safari antigo);
// - HSTS enviado quando forcarHTTPS está ativo (URL_PUBLICA https) e omitido em HTTP local.
func TestOnda4_M14_WSHostValidoMCPHeadersECSP(t *testing.T) {
	// 1. /ws em loopback bloqueia DNS rebinding (Host estranho -> 403).
	stLocal := novoServidorMFATeste(t, false, false)
	reqWS := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/ws", nil)
	reqWS.Host = "evil.example:3737"
	reqWS.Header.Set("Upgrade", "websocket")
	reqWS.Header.Set("Connection", "Upgrade")
	recWS := httptest.NewRecorder()
	stLocal.srv.handler(recWS, reqWS)
	if recWS.Code != http.StatusForbidden {
		t.Fatalf("/ws com Host estranho deveria responder 403, deu %d", recWS.Code)
	}
	if recWS.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("esperava X-Content-Type-Options: nosniff no 403 de /ws, veio %q", recWS.Header().Get("X-Content-Type-Options"))
	}

	// 2. /mcp devolve no-store e nosniff tanto em 401/405 quanto em 200 JSON-RPC.
	reqMCP401 := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	reqMCP401.Host = "127.0.0.1:3737"
	reqMCP401.Header.Set("Content-Type", "application/json")
	recMCP401 := httptest.NewRecorder()
	stLocal.srv.handler(recMCP401, reqMCP401)
	if recMCP401.Code != http.StatusUnauthorized {
		t.Fatalf("/mcp sem token deveria responder 401, deu %d", recMCP401.Code)
	}
	if recMCP401.Header().Get("Cache-Control") != "no-store" || recMCP401.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("/mcp 401 sem cabeçalhos obrigatórios: cc=%q nosniff=%q", recMCP401.Header().Get("Cache-Control"), recMCP401.Header().Get("X-Content-Type-Options"))
	}

	conta, ok, err := stLocal.srv.banco.Cadastrar("McpHdrO4", "senha-forte-o4")
	if err != nil || !ok {
		t.Fatalf("cadastrar: %v %v", ok, err)
	}
	chave, err := stLocal.srv.banco.GerarChave(conta)
	if err != nil {
		t.Fatalf("gerar chave: %v", err)
	}
	reqMCP200 := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	reqMCP200.Host = "127.0.0.1:3737"
	reqMCP200.Header.Set("Content-Type", "application/json")
	reqMCP200.Header.Set("Authorization", "Bearer "+chave)
	recMCP200 := httptest.NewRecorder()
	stLocal.srv.handler(recMCP200, reqMCP200)
	if recMCP200.Code != http.StatusOK {
		t.Fatalf("/mcp ping deveria responder 200, deu %d (%s)", recMCP200.Code, recMCP200.Body.String())
	}
	if recMCP200.Header().Get("Cache-Control") != "no-store" || recMCP200.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("/mcp 200 sem cabeçalhos obrigatórios: cc=%q nosniff=%q", recMCP200.Header().Get("Cache-Control"), recMCP200.Header().Get("X-Content-Type-Options"))
	}

	// 3. CSP endurecida em "/" e HSTS condicional à produção HTTPS.
	reqHomeLocal := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/", nil)
	reqHomeLocal.Host = "127.0.0.1:3737"
	recHomeLocal := httptest.NewRecorder()
	stLocal.srv.handler(recHomeLocal, reqHomeLocal)
	cspHeader := recHomeLocal.Header().Get("Content-Security-Policy")
	if strings.Contains(cspHeader, "'unsafe-inline'") {
		t.Fatalf("CSP não deve conter 'unsafe-inline': %q", cspHeader)
	}
	if !strings.Contains(cspHeader, "object-src 'none'") || !strings.Contains(cspHeader, "connect-src 'self';") {
		t.Fatalf("CSP deveria restringir connect-src e object-src: %q", cspHeader)
	}
	if strings.Contains(cspHeader, "ws:") || strings.Contains(cspHeader, "wss:") {
		t.Fatalf("CSP não deve abrir ws:/wss: global: %q", cspHeader)
	}
	if recHomeLocal.Header().Get("Strict-Transport-Security") != "" {
		t.Fatalf("HSTS não deve ser enviado em HTTP local: %q", recHomeLocal.Header().Get("Strict-Transport-Security"))
	}

	// Produção HTTPS (forcarHTTPS = true): HSTS obrigatório e connect-src explícito wss://valedosecos.com (Safari < 15.4).
	bancoProd, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer bancoProd.Fechar()
	mundoProd := jogo.NewMundo(bancoProd, &jogo.OpcoesMundo{Agora: time.Now().UnixMilli()})
	srvProd := NewServidor(mundoProd, bancoProd, nil, Config{
		Host:        "0.0.0.0",
		Porta:       3737,
		CodigoFonte: "https://example.com/vale",
		URLPublica:  "https://valedosecos.com",
	})
	defer srvProd.Parar()
	reqProd := httptest.NewRequest(http.MethodGet, "https://valedosecos.com/", nil)
	reqProd.Host = "valedosecos.com"
	recProd := httptest.NewRecorder()
	srvProd.handler(recProd, reqProd)
	if !strings.Contains(recProd.Header().Get("Strict-Transport-Security"), "max-age=31536000") {
		t.Fatalf("esperava HSTS em produção HTTPS, veio %q", recProd.Header().Get("Strict-Transport-Security"))
	}
	cspProd := recProd.Header().Get("Content-Security-Policy")
	if !strings.Contains(cspProd, "connect-src 'self' wss://valedosecos.com;") {
		t.Fatalf("CSP de produção deveria conter connect-src 'self' wss://valedosecos.com;: %q", cspProd)
	}
	if strings.Contains(cspProd, " ws:") || strings.Contains(cspProd, " wss: ") || strings.Contains(cspProd, " wss:;") {
		t.Fatalf("CSP de produção não deve abrir ws:/wss: global: %q", cspProd)
	}
	if got := montarCSP("https://vale.exemplo.org:8443"); !strings.Contains(got, "connect-src 'self' wss://vale.exemplo.org:8443;") {
		t.Fatalf("montarCSP com porta HTTPS inesperado: %q", got)
	}
	if got := montarCSP("http://localhost:3737"); !strings.Contains(got, "connect-src 'self' ws://localhost:3737;") {
		t.Fatalf("montarCSP loopback HTTP inesperado: %q", got)
	}
}

// O4-7 (B4): Ativar MFA revoga imediatamente todas as outras sessões pré-MFA, mantendo apenas a sessão atual.
func TestOnda4_B4_AtivarMFARevogaDemaisSessoesPreMFA(t *testing.T) {
	st := novoServidorMFATeste(t, true, false)

	// Cadastra conta (sessão A) e abre uma segunda sessão pré-MFA (sessão B).
	resp, m, raw := st.req("POST", "/api/registrar", map[string]any{"nome": "AtivaMfaB4", "senha": "senha-forte-o4"}, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("registrar: %d %s", resp.StatusCode, raw)
	}
	sessA, _ := m["token"].(string)

	resp, m, raw = st.req("POST", "/api/entrar", map[string]any{"nome": "AtivaMfaB4", "senha": "senha-forte-o4"}, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("entrar B: %d %s", resp.StatusCode, raw)
	}
	sessB, _ := m["token"].(string)
	if sessA == "" || sessB == "" || sessA == sessB {
		t.Fatalf("tokens inválidos: A=%q B=%q", sessA, sessB)
	}

	hdrA := map[string]string{"Authorization": "Bearer " + sessA}
	hdrB := map[string]string{"Authorization": "Bearer " + sessB}

	// Confirma que ambas funcionam antes da ativação do MFA.
	if r, _, _ := st.req("POST", "/api/mfa/status", map[string]any{}, hdrB); r.StatusCode != 200 {
		t.Fatalf("sessB deveria funcionar antes do MFA, deu %d", r.StatusCode)
	}

	// Inicia e ativa MFA usando sessA.
	resp, m, raw = st.req("POST", "/api/mfa/iniciar", map[string]any{"senhaAtual": "senha-forte-o4"}, hdrA)
	if resp.StatusCode != 200 {
		t.Fatalf("mfa/iniciar: %d %s", resp.StatusCode, raw)
	}
	segredo, _ := m["segredo"].(string)
	resp, _, raw = st.req("POST", "/api/mfa/ativar", map[string]any{"codigo": st.codigoAgora(segredo)}, hdrA)
	if resp.StatusCode != 200 {
		t.Fatalf("mfa/ativar: %d %s", resp.StatusCode, raw)
	}

	// sessB (pré-MFA) precisa estar revogada imediatamente; sessA permanece válida.
	if r, _, _ := st.req("POST", "/api/mfa/status", map[string]any{}, hdrB); r.StatusCode != 401 {
		t.Fatalf("sessão pré-MFA B deveria ser revogada após ativar MFA (401), deu %d", r.StatusCode)
	}
	if r, _, _ := st.req("POST", "/api/mfa/status", map[string]any{}, hdrA); r.StatusCode != 200 {
		t.Fatalf("sessão atual A deveria continuar ativa após ativar MFA, deu %d", r.StatusCode)
	}
}

// O4-8 (B5): Origin duplicado, paridade Apple OIDC (nonce/iat/azp/JWKS use=sig) e bloqueio CR/LF/NUL/múltiplos destinatários em e-mail.
func TestOnda4_B5_OrigemDuplicadaAppleParidadeEEmailCabecalhos(t *testing.T) {
	// 1. Origin duplicado deve ser classificado como "outra".
	ck := NewCookiesSeguros(3737, false, true)
	req := httptest.NewRequest(http.MethodPost, "https://valedosecos.com/api/entrar", nil)
	req.Host = "valedosecos.com"
	req.Header.Add("Origin", "https://valedosecos.com")
	req.Header.Add("Origin", "https://atacante.exemplo")
	if got := ck.Origem(req, "https://valedosecos.com"); got != "outra" {
		t.Fatalf("Origin duplicado deveria retornar 'outra', veio %q", got)
	}

	// 2. Apple OIDC paridade com oidc.go: nonce obrigatório, iat obrigatório, multi-aud exige azp, JWKS ignora use!=sig.
	_, pemRaw := gerarChaveAppleP256PEM(t)
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	jwksBody, _ := json.Marshal(map[string]any{
		"keys": []map[string]any{
			{
				"kty": "RSA", "kid": "enc-only", "use": "enc",
				"n": base64.RawURLEncoding.EncodeToString(rsaKey.N.Bytes()),
				"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(rsaKey.E)).Bytes()),
			},
			{
				"kty": "RSA", "kid": "sig-ok", "use": "sig",
				"n": base64.RawURLEncoding.EncodeToString(rsaKey.N.Bytes()),
				"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(rsaKey.E)).Bytes()),
			},
		},
	})
	jwksSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(jwksBody)
	}))
	defer jwksSrv.Close()

	now := time.Unix(1_767_000_000, 0)
	cli, err := NewClienteApple(ConfigApple{
		ClientID:      "com.vale.web",
		TeamID:        "TEAM123456",
		KeyID:         "KEY1234567",
		PrivateKeyPEM: pemRaw,
		JWKSURL:       jwksSrv.URL,
		Agora:         func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("NewClienteApple: %v", err)
	}

	// Token assinado com chave use="enc" deve falhar.
	tokEnc := assinarJWTAppleRSA(t, rsaKey, "enc-only", map[string]any{
		"iss": appleIssuerPadrao, "sub": "sub1", "aud": "com.vale.web",
		"iat": now.Unix(), "exp": now.Add(5 * time.Minute).Unix(), "nonce": "n1",
	})
	if _, err := cli.ValidarIDToken(context.Background(), tokEnc, "n1"); err == nil {
		t.Fatal("Apple JWKS não deveria aceitar chave com use='enc'")
	}

	// Nonce vazio deve falhar (paridade com Google OIDC).
	tokValido := assinarJWTAppleRSA(t, rsaKey, "sig-ok", map[string]any{
		"iss": appleIssuerPadrao, "sub": "sub1", "aud": "com.vale.web",
		"iat": now.Unix(), "exp": now.Add(5 * time.Minute).Unix(), "nonce": "n1",
	})
	if _, err := cli.ValidarIDToken(context.Background(), tokValido, ""); err == nil {
		t.Fatal("ValidarIDToken deveria exigir nonceEsperado não vazio")
	}

	// iat == 0 deve falhar (paridade com Google OIDC).
	tokSemIat := assinarJWTAppleRSA(t, rsaKey, "sig-ok", map[string]any{
		"iss": appleIssuerPadrao, "sub": "sub1", "aud": "com.vale.web",
		"exp": now.Add(5 * time.Minute).Unix(), "nonce": "n1",
	})
	if _, err := cli.ValidarIDToken(context.Background(), tokSemIat, "n1"); err == nil {
		t.Fatal("ValidarIDToken deveria rejeitar id_token sem iat positivo")
	}

	// Multi-aud sem azp correspondente deve falhar.
	tokMultiAud := assinarJWTAppleRSA(t, rsaKey, "sig-ok", map[string]any{
		"iss": appleIssuerPadrao, "sub": "sub1", "aud": []string{"com.vale.web", "outro.app"},
		"azp": "outro.app", "iat": now.Unix(), "exp": now.Add(5 * time.Minute).Unix(), "nonce": "n1",
	})
	if _, err := cli.ValidarIDToken(context.Background(), tokMultiAud, "n1"); err == nil {
		t.Fatal("ValidarIDToken deveria rejeitar multi-aud com azp diferente")
	}

	// Token válido com nonce e iat passa.
	if cl, err := cli.ValidarIDToken(context.Background(), tokValido, "n1"); err != nil || cl.Sujeito != "sub1" {
		t.Fatalf("token Apple válido falhou: cl=%+v err=%v", cl, err)
	}

	// 3. Proteção contra injeção de cabeçalhos nos 3 provedores (Brevo, Resend e SMTP):
	// CR/LF/NUL (inclusive em Tag) e múltiplos destinatários.
	brevoEnv, err := NewEnviadorEmail(ConfigEmail{
		Remetente:   "Vale <nao-responder@valedosecos.com>",
		BrevoAPIKey: "xkeysib_teste",
		BrevoURL:    "https://127.0.0.1:1/v3/smtp/email",
	})
	if err != nil {
		t.Fatalf("NewEnviadorEmail brevo: %v", err)
	}
	resendEnv, err := NewEnviadorEmail(ConfigEmail{
		Remetente:    "Vale <nao-responder@valedosecos.com>",
		ResendAPIKey: "re_teste",
		ResendURL:    "https://127.0.0.1:1/emails",
	})
	if err != nil {
		t.Fatalf("NewEnviadorEmail resend: %v", err)
	}
	smtpEnv, err := NewEnviadorEmail(ConfigEmail{
		Remetente: "Vale <nao-responder@valedosecos.com>",
		SMTPHost:  "127.0.0.1",
		SMTPPort:  1,
		SMTPTLS:   "nenhum",
	})
	if err != nil {
		t.Fatalf("NewEnviadorEmail smtp: %v", err)
	}
	msgsMaliciosas := []MensagemEmail{
		{Para: "vitima@exemplo.com\r\nBcc: atacante@exemplo.com", Assunto: "Ok", Texto: "x"},
		{Para: "vitima@exemplo.com\x00atacante@exemplo.com", Assunto: "Ok", Texto: "x"},
		{Para: "a@exemplo.com, b@exemplo.com", Assunto: "Ok", Texto: "x"},
		{Para: "a@exemplo.com; b@exemplo.com", Assunto: "Ok", Texto: "x"},
		{Para: "vitima@exemplo.com", Assunto: "Assunto\r\nBcc: atacante@exemplo.com", Texto: "x"},
		{Para: "vitima@exemplo.com", Assunto: "Assunto\x00invalido", Texto: "x"},
		{Para: "vitima@exemplo.com", Assunto: "Ok", Texto: "x", Tag: "seguranca\x00extra"},
	}
	for _, prov := range []struct {
		nome string
		env  EnviadorEmail
	}{
		{"brevo", brevoEnv},
		{"resend", resendEnv},
		{"smtp", smtpEnv},
	} {
		for _, msg := range msgsMaliciosas {
			if err := prov.env.Enviar(context.Background(), msg); err == nil || !strings.Contains(err.Error(), "cabeçalho inválido") {
				t.Errorf("%s deveria rejeitar cabeçalho malicioso (%+v), veio: %v", prov.nome, msg, err)
			}
		}
	}
}

// O4-9 (B6): inteiroDe rejeita floats acima de 2^53 (precisão perdida / truncamento em IDs).
func TestOnda4_B6_InteiroDeRejeitaFloatsGigantes(t *testing.T) {
	if n, ok := inteiroDe(float64(42)); !ok || n != 42 {
		t.Fatalf("inteiroDe(42): n=%d ok=%v", n, ok)
	}
	if n, ok := inteiroDe(float64(1 << 53)); !ok || n != 1<<53 {
		t.Fatalf("inteiroDe(2^53): n=%d ok=%v", n, ok)
	}
	for _, ruim := range []float64{
		float64(1<<53) + 2,
		-float64(1<<53) - 2,
		1e20,
		1e308,
		math.NaN(),
		math.Inf(1),
		1.5,
	} {
		if n, ok := inteiroDe(ruim); ok {
			t.Errorf("inteiroDe(%v) deveria rejeitar, retornou %d", ruim, n)
		}
	}
}

// O4-11 (B8): Sessão temporária curta no modo "outro" e zero innerHTML/style inline no frontend embutido.
func TestOnda4_B8_SessaoTemporariaModoOutroEZeroInnerHTMLWeb(t *testing.T) {
	st := novoServidorMFATeste(t, false, false)
	resp, _, raw := st.req("POST", "/api/registrar", map[string]any{"nome": "OutroModoO4", "senha": "senha-forte-o4"}, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("registrar: %d %s", resp.StatusCode, raw)
	}
	resp, m, raw := st.req("POST", "/api/entrar", map[string]any{
		"nome": "OutroModoO4", "senha": "senha-forte-o4", "cookie": false, "temporaria": true,
	}, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("entrar temporaria: %d %s", resp.StatusCode, raw)
	}
	tok, _ := m["token"].(string)
	if tok == "" {
		t.Fatal("esperava token na sessão temporária")
	}
	conta, ok := st.srv.banco.ContaDaSessao(tok)
	if !ok {
		t.Fatal("sessão temporária deveria estar ativa imediatamente")
	}
	sessoes, err := st.srv.banco.ListarSessoesAtivas(conta, tok, st.agora.Load())
	if err != nil {
		t.Fatalf("ListarSessoesAtivas: %v", err)
	}
	var achou bool
	for _, s := range sessoes {
		if s.Atual {
			achou = true
			if dur := s.ExpiraEm - s.CriadoEm; dur > ttlSessaoTemporariaMs+10_000 {
				t.Fatalf("sessão temporária deveria expirar em ~15 min, veio %d ms", dur)
			}
		}
	}
	if !achou {
		t.Fatal("sessão temporária atual não encontrada na listagem")
	}

	// Regra permanente: nenhum JS em web/ pode usar innerHTML/outerHTML/insertAdjacentHTML,
	// nem HTML pode conter <style> ou style= (compatível com CSP style-src 'self').
	reHTMLPerigoso := regexp.MustCompile(`\.(innerHTML|outerHTML)\s*=|insertAdjacentHTML\s*\(`)
	reEstiloInline := regexp.MustCompile(`(?i)<style\b|\bstyle\s*=`)
	err = fs.WalkDir(web.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if !strings.HasSuffix(p, ".js") && !strings.HasSuffix(p, ".html") {
			return nil
		}
		raw, rerr := fs.ReadFile(web.FS, p)
		if rerr != nil {
			return rerr
		}
		if strings.HasSuffix(p, ".js") && reHTMLPerigoso.Match(raw) {
			t.Errorf("web/%s contém atribuição proibida de innerHTML/outerHTML/insertAdjacentHTML", p)
		}
		if strings.HasSuffix(p, ".html") && reEstiloInline.Match(raw) {
			t.Errorf("web/%s contém estilo inline proibido pela CSP style-src 'self'", p)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk web.Arquivos: %v", err)
	}
}

// O4-13 (Gov): Eventos críticos de segurança disparam e-mail de alerta assíncrono quando a conta tem e-mail verificado.
func TestOnda4_Gov_AlertasEmailEventosCriticos(t *testing.T) {
	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer banco.Fechar()
	env := &enviadorLento{}
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: time.Now().UnixMilli()})
	srv := NewServidor(mundo, banco, nil, Config{
		Host:          "127.0.0.1",
		Porta:         0,
		CodigoFonte:   "https://example.com/vale",
		LimiteContas:  50,
		CofreMFA:      novoCofreMFATeste(t),
		EnviadorEmail: env,
	})
	defer srv.Parar()
	ts := httptest.NewServer(http.HandlerFunc(srv.handler))
	defer ts.Close()

	reqJSON := func(metodo, rota string, corpo any, tok string) (*http.Response, map[string]any) {
		t.Helper()
		var body io.Reader
		if corpo != nil {
			b, _ := json.Marshal(corpo)
			body = bytes.NewReader(b)
		}
		req, err := http.NewRequest(metodo, ts.URL+rota, body)
		if err != nil {
			t.Fatal(err)
		}
		if corpo != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if tok != "" {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		var m map[string]any
		_ = json.Unmarshal(raw, &m)
		return resp, m
	}

	// Cria conta, confirma e-mail verificado e aciona dois eventos críticos: nova chave de agente e troca de senha.
	r, m := reqJSON("POST", "/api/registrar", map[string]any{"nome": "AlertaGovO4", "senha": "senha-inicial-o4"}, "")
	if r.StatusCode != 200 {
		t.Fatalf("registrar: %d %v", r.StatusCode, m)
	}
	tok := m["token"].(string)
	conta, ok := banco.ContaDaSessao(tok)
	if !ok {
		t.Fatal("sessão não encontrada")
	}
	verTok, err := banco.CriarTokenRecuperacao(conta, jogo.TipoVerificarEmail, "dono@exemplo.com", 60_000)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := banco.ConfirmarVerificacaoEmail(verTok); err != nil {
		t.Fatal(err)
	}

	// Evento crítico 1: gerar chave do agente.
	r, m = reqJSON("POST", "/api/chave", map[string]any{}, tok)
	if r.StatusCode != 200 {
		t.Fatalf("gerar chave: %d %v", r.StatusCode, m)
	}
	msg1 := env.esperar(t, 1)
	if msg1.Para != "dono@exemplo.com" || !strings.Contains(msg1.Assunto, "chave de agente") {
		t.Fatalf("alerta de chave inesperado: %+v", msg1)
	}
	if msg1.Tag != "seguranca" || !strings.Contains(msg1.HTML, "Aviso de segurança") || !strings.Contains(msg1.HTML, "chave de agente") {
		t.Fatalf("HTML/tag do alerta de segurança inesperados: tag=%q html=%s", msg1.Tag, msg1.HTML)
	}
	alertaXSS := MontarEmailAlertaSeguranca("Ana<script>", "ana@exemplo.com", "Senha alterada", "Chrome<b>")
	if alertaXSS.Tag != "seguranca" ||
		strings.Contains(alertaXSS.HTML, "<script>") ||
		strings.Contains(alertaXSS.HTML, "<b>") ||
		!strings.Contains(alertaXSS.HTML, "&lt;script&gt;") ||
		!strings.Contains(alertaXSS.HTML, "&lt;b&gt;") {
		t.Fatalf("MontarEmailAlertaSeguranca não escapou HTML/tag corretamente: tag=%q html=%s", alertaXSS.Tag, alertaXSS.HTML)
	}

	// Evento crítico 2: alterar senha.
	r, m = reqJSON("POST", "/api/conta/senha", map[string]any{
		"senhaAtual": "senha-inicial-o4",
		"novaSenha":  "outra-senha-muito-forte-o4",
	}, tok)
	if r.StatusCode != 200 {
		t.Fatalf("alterar senha: %d %v", r.StatusCode, m)
	}
	msg2 := env.esperar(t, 2)
	if msg2.Para != "dono@exemplo.com" || !strings.Contains(msg2.Assunto, "Senha alterada") {
		t.Fatalf("alerta de troca de senha inesperado: %+v", msg2)
	}
}

// O4-9 (B6): EMAIL_RESEND_URL exige https:// sem credenciais/quebras e bloqueia redirecionamento HTTP (3xx).
func TestOnda4_B6_EmailResendExigeHTTPSENaoSegueRedirect(t *testing.T) {
	for _, ruim := range []string{
		"http://api.resend.com/emails",
		"http://127.0.0.1:8080/emails",
		"ftp://api.resend.com/emails",
		"https://user:pass@api.resend.com/emails",
		"https://api.resend.com/emails\r\nX-Bad: 1",
	} {
		if _, err := NewEnviadorEmail(ConfigEmail{
			Remetente:    "Vale <nao-responder@valedosecos.com>",
			ResendAPIKey: "re_teste",
			ResendURL:    ruim,
		}); err == nil {
			t.Errorf("NewEnviadorEmail deveria rejeitar ResendURL insegura/inválida: %q", ruim)
		}
	}

	var hitsRedirect atomic.Int32
	alvoRedirect := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hitsRedirect.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer alvoRedirect.Close()

	origem := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, alvoRedirect.URL, http.StatusFound)
	}))
	defer origem.Close()

	cliChamador := origem.Client()
	env, err := NewEnviadorEmail(ConfigEmail{
		Remetente:    "Vale <nao-responder@valedosecos.com>",
		ResendAPIKey: "re_teste",
		ResendURL:    origem.URL,
		HTTPClient:   cliChamador,
	})
	if err != nil {
		t.Fatalf("NewEnviadorEmail redirect TLS: %v", err)
	}
	if cliChamador.CheckRedirect != nil {
		t.Fatal("NewEnviadorEmail não deve mutar o HTTPClient do chamador")
	}
	err = env.Enviar(context.Background(), MensagemEmail{
		Para:    "destino@exemplo.com",
		Assunto: "Teste redirect",
		Texto:   "Corpo",
	})
	if err == nil || !strings.Contains(err.Error(), "redirecionamento") {
		t.Fatalf("esperava erro de redirecionamento bloqueado, veio: %v", err)
	}
	if hitsRedirect.Load() != 0 {
		t.Fatalf("redirect não deveria ter sido seguido (hits=%d)", hitsRedirect.Load())
	}
}

// O4-13 (Gov): Cota por conta nos alertas de segurança por e-mail (2/h por tipo, 10/dia por conta)
// mantendo o registro integral na aba Atividade e protegendo maxEntradasLimitador em Reservar.
func TestOnda4_Gov_CotaAlertasEmailSegurancaPorConta(t *testing.T) {
	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer banco.Fechar()

	var relogio atomic.Int64
	relogio.Store(time.Now().UnixMilli())
	agoraFn := func() int64 { return relogio.Load() }

	env := &enviadorFake{}
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: agoraFn()})
	srv := NewServidor(mundo, banco, nil, Config{
		Host:          "127.0.0.1",
		Porta:         0,
		CodigoFonte:   "https://example.com/vale",
		LimiteContas:  50,
		CofreMFA:      novoCofreMFATeste(t),
		EnviadorEmail: env,
		Agora:         agoraFn,
	})
	defer srv.Parar()
	ts := httptest.NewServer(http.HandlerFunc(srv.handler))
	defer ts.Close()

	reqJSON := func(metodo, rota string, corpo any, tok string) (*http.Response, map[string]any) {
		t.Helper()
		var body io.Reader
		if corpo != nil {
			b, _ := json.Marshal(corpo)
			body = bytes.NewReader(b)
		}
		req, err := http.NewRequest(metodo, ts.URL+rota, body)
		if err != nil {
			t.Fatal(err)
		}
		if corpo != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if tok != "" {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		var m map[string]any
		_ = json.Unmarshal(raw, &m)
		return resp, m
	}

	criarEVerificar := func(nome, email string) (int64, string) {
		t.Helper()
		r, m := reqJSON("POST", "/api/registrar", map[string]any{"nome": nome, "senha": "senha-forte-cota-o4"}, "")
		if r.StatusCode != 200 {
			t.Fatalf("registrar %s: %d %v", nome, r.StatusCode, m)
		}
		tok := m["token"].(string)
		conta, ok := banco.ContaDaSessao(tok)
		if !ok {
			t.Fatalf("sessão de %s não encontrada", nome)
		}
		verTok, err := banco.CriarTokenRecuperacao(conta, jogo.TipoVerificarEmail, email, 60_000)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := banco.ConfirmarVerificacaoEmail(verTok); err != nil {
			t.Fatal(err)
		}
		return conta, tok
	}

	contaA, tokA := criarEVerificar("CotaEmailA", "a@exemplo.com")
	contaB, _ := criarEVerificar("CotaEmailB", "b@exemplo.com")

	// 1. Rajada do mesmo tipo (teto 2/h) em POST /api/chave: 4 chamadas 200 OK, apenas 2 e-mails.
	for i := 0; i < 4; i++ {
		r, m := reqJSON("POST", "/api/chave", map[string]any{}, tokA)
		if r.StatusCode != 200 {
			t.Fatalf("gerar chave #%d: %d %v", i+1, r.StatusCode, m)
		}
	}
	env.esperarNovo(t, 0)
	env.esperarNovo(t, 1)

	// 2. Alerta crítico distinto ainda passa após rajada de chave (e prova FIFO que 3º e 4º foram suprimidos).
	srv.registrarSeguranca(contaA, jogo.EventoSenhaAlterada, "troca pos rajada")
	msg3 := env.esperarNovo(t, 2)
	if env.total() != 3 || msg3.Para != "a@exemplo.com" || !strings.Contains(msg3.Assunto, "Senha alterada") {
		t.Fatalf("alerta #3 inesperado: total=%d msg=%+v", env.total(), msg3)
	}
	evsA, err := banco.ListarEventosSeguranca(contaA, 20)
	if err != nil {
		t.Fatal(err)
	}
	chavesGravadas := 0
	for _, ev := range evsA {
		if ev.Tipo == jogo.EventoChaveEcoCriada {
			chavesGravadas++
		}
	}
	if chavesGravadas != 4 {
		t.Fatalf("esperava 4 eventos de chave na aba Atividade, veio %d", chavesGravadas)
	}

	// 3. Teto diário 10/conta sem afetar segunda conta.
	restantes := []string{
		jogo.EventoSenhaAlterada,
		jogo.EventoMFAAtivado,
		jogo.EventoMFAAtivado,
		jogo.EventoMFADesativado,
		jogo.EventoMFADesativado,
		jogo.EventoSocialVinculado,
		jogo.EventoSocialVinculado,
	}
	for i, tipo := range restantes {
		antes := 3 + i
		srv.registrarSeguranca(contaA, tipo, "preencher cota diaria")
		env.esperarNovo(t, antes)
	}
	if env.total() != 10 {
		t.Fatalf("esperava total=10 após completar cota diária de ContaA, veio %d", env.total())
	}

	// 11º alerta da ContaA deve ser suprimido no e-mail (mas gravado no histórico); ContaB segue livre.
	srv.registrarSeguranca(contaA, jogo.EventoExclusaoAgendada, "excedeu dia")
	srv.registrarSeguranca(contaB, jogo.EventoExclusaoAgendada, "conta B livre")
	msg11 := env.esperarNovo(t, 10)
	if env.total() != 11 || msg11.Para != "b@exemplo.com" || !strings.Contains(msg11.Assunto, "Exclusão da conta agendada") {
		t.Fatalf("alerta #11 inesperado: total=%d msg=%+v", env.total(), msg11)
	}
	evsA30, err := banco.ListarEventosSeguranca(contaA, 30)
	if err != nil {
		t.Fatal(err)
	}
	achouExclusao := false
	for _, ev := range evsA30 {
		if ev.Tipo == jogo.EventoExclusaoAgendada {
			achouExclusao = true
			break
		}
	}
	if !achouExclusao {
		t.Fatal("esperava EventoExclusaoAgendada de ContaA gravado em ListarEventosSeguranca mesmo com e-mail suprimido")
	}

	// 4. Reset de janela +1h e +24h.
	relogio.Add(umaHoraMs + 1000)
	srv.registrarSeguranca(contaA, jogo.EventoChaveEcoCriada, "ainda bloqueada no dia")
	srv.registrarSeguranca(contaB, jogo.EventoChaveEcoCriada, "B #1")
	srv.registrarSeguranca(contaB, jogo.EventoChaveEcoCriada, "B #2")
	srv.registrarSeguranca(contaB, jogo.EventoChaveEcoCriada, "B #3 suprimida na hora")
	msg12 := env.esperarNovo(t, 11)
	msg13 := env.esperarNovo(t, 12)
	if env.total() != 13 || msg12.Para != "b@exemplo.com" || msg13.Para != "b@exemplo.com" {
		t.Fatalf("esperava 2 e-mails apenas para ContaB após +1h: total=%d msg12=%+v msg13=%+v", env.total(), msg12, msg13)
	}

	relogio.Add(umaHoraMs + 1000)
	srv.registrarSeguranca(contaB, jogo.EventoChaveEcoCriada, "B #4 apos reset 1h")
	msg14 := env.esperarNovo(t, 13)
	if env.total() != 14 || msg14.Para != "b@exemplo.com" || !strings.Contains(msg14.Assunto, "chave de agente") {
		t.Fatalf("alerta #14 (reset +1h de ContaB) inesperado: total=%d msg=%+v", env.total(), msg14)
	}

	relogio.Add(umDiaMs + 1000)
	srv.registrarSeguranca(contaA, jogo.EventoExclusaoAgendada, "A apos reset 24h")
	msg15 := env.esperarNovo(t, 14)
	if env.total() != 15 || msg15.Para != "a@exemplo.com" || !strings.Contains(msg15.Assunto, "Exclusão da conta agendada") {
		t.Fatalf("alerta #15 (reset +24h de ContaA) inesperado: total=%d msg=%+v", env.total(), msg15)
	}

	// 5. Guarda maxEntradasLimitador em Limitador.Reservar (fail-closed com entradas ativas, evicção após expirar).
	lim := NewLimitador(umaHoraMs, agoraFn)
	defer lim.Parar()
	nowLim := agoraFn()
	lim.mu.Lock()
	for i := 0; i < maxEntradasLimitador; i++ {
		lim.contas[strconv.Itoa(i)] = &tentativa{n: 1, em: nowLim}
	}
	lim.mu.Unlock()
	if lim.Reservar("nova-ativa", 1) {
		t.Fatal("Limitador.Reservar deveria recusar (fail-closed) com mapa cheio de entradas ativas")
	}
	relogio.Add(umaHoraMs + 1000)
	if !lim.Reservar("nova-apos-expirar", 1) {
		t.Fatal("Limitador.Reservar deveria evictar entradas expiradas e aceitar nova chave")
	}
}
