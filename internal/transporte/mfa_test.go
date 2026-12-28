package transporte

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func novoCofreMFATeste(t *testing.T) *jogo.Cofre {
	t.Helper()
	chave := make([]byte, 32)
	if _, err := rand.Read(chave); err != nil {
		t.Fatal(err)
	}
	cofre, err := jogo.NovoCofre(map[string][]byte{"v1": chave}, "v1")
	if err != nil {
		t.Fatalf("novo cofre mfa: %v", err)
	}
	return cofre
}

type servidorMFATeste struct {
	t     *testing.T
	srv   *Servidor
	http  *httptest.Server
	agora *atomic.Int64
}

func novoServidorMFATeste(t *testing.T, comCofre bool, comOAuth bool) *servidorMFATeste {
	t.Helper()
	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatalf("abrir banco: %v", err)
	}
	var relogio atomic.Int64
	relogio.Store(time.Now().UnixMilli())
	agoraFn := func() int64 { return relogio.Load() }

	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: agoraFn()})
	cfg := Config{
		Host:         "127.0.0.1",
		Porta:        0,
		CodigoFonte:  "https://example.com/vale",
		LimiteContas: 50,
		Agora:        agoraFn,
	}
	if comCofre {
		cfg.CofreMFA = novoCofreMFATeste(t)
	}
	if comOAuth {
		cfg.Host = "0.0.0.0"
		cfg.HTTPNaRede = true
		cfg.URLPublica = "https://vale.exemplo.com"
		cfg.OAuthHosts = []string{"cliente.exemplo.com"}
	}
	srv := NewServidor(mundo, banco, jogo.NewMoradores(mundo, banco, 0), cfg)
	h := httptest.NewServer(http.HandlerFunc(srv.handler))
	t.Cleanup(func() {
		h.Close()
		srv.Parar()
		_ = banco.Fechar()
	})
	return &servidorMFATeste{t: t, srv: srv, http: h, agora: &relogio}
}

func (st *servidorMFATeste) avancar(d time.Duration) {
	st.agora.Add(d.Milliseconds())
}

func (st *servidorMFATeste) codigoAgora(segredo string) string {
	st.t.Helper()
	cod, err := jogo.CodigoTOTP(segredo, time.UnixMilli(st.agora.Load()))
	if err != nil {
		st.t.Fatalf("CodigoTOTP: %v", err)
	}
	return cod
}

func (st *servidorMFATeste) req(metodo, rota string, corpo any, hdr map[string]string) (*http.Response, map[string]any, []byte) {
	st.t.Helper()
	var r io.Reader
	if corpo != nil {
		b, err := json.Marshal(corpo)
		if err != nil {
			st.t.Fatalf("marshal: %v", err)
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(metodo, st.http.URL+rota, r)
	if err != nil {
		st.t.Fatalf("request: %v", err)
	}
	if corpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	cli := &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := cli.Do(req)
	if err != nil {
		st.t.Fatalf("do %s %s: %v", metodo, rota, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	return resp, m, b
}

func cookieDe(resp *http.Response, prefixo string) (kv, completo string) {
	for _, sc := range resp.Header.Values("Set-Cookie") {
		if strings.HasPrefix(sc, prefixo+"=") {
			return strings.SplitN(sc, ";", 2)[0], sc
		}
	}
	return "", ""
}

func ativarMFAParaConta(t *testing.T, st *servidorMFATeste, hdr map[string]string, senha string) (segredo string, codigos []string) {
	t.Helper()
	resp, m, raw := st.req("POST", "/api/mfa/iniciar", map[string]any{"senhaAtual": senha}, hdr)
	if resp.StatusCode != 200 {
		t.Fatalf("mfa iniciar: %d %s", resp.StatusCode, raw)
	}
	segredo, _ = m["segredo"].(string)
	qrDataURI, _ := m["qrDataUri"].(string)
	if segredo == "" || !strings.HasPrefix(qrDataURI, "data:image/svg+xml;base64,") {
		t.Fatalf("resposta iniciar inválida: %v", m)
	}
	cod := st.codigoAgora(segredo)
	resp, m, raw = st.req("POST", "/api/mfa/ativar", map[string]any{"codigo": cod}, hdr)
	if resp.StatusCode != 200 || m["ok"] != true {
		t.Fatalf("mfa ativar: %d %s", resp.StatusCode, raw)
	}
	lista, _ := m["codigos"].([]any)
	if len(lista) != jogo.MFACodigosRecuperacaoQtd {
		t.Fatalf("esperava %d códigos de recuperação, veio %d", jogo.MFACodigosRecuperacaoQtd, len(lista))
	}
	for _, item := range lista {
		codigos = append(codigos, item.(string))
	}
	return segredo, codigos
}

func TestCookiesConfianca(t *testing.T) {
	c := NewCookies(3737, false)
	tok := jogo.NovoToken("", 32)

	reqProd := httptest.NewRequest("GET", "https://vale.exemplo.com/", nil)
	reqProd.Host = "vale.exemplo.com"
	scProd := c.EscreverConfianca(reqProd, tok, jogo.MFADiasDispositivo*86_400)
	if !strings.HasPrefix(scProd, "__Host-vale-confianca="+tok) || !strings.Contains(scProd, "; Secure") || !strings.Contains(scProd, "HttpOnly") || !strings.Contains(scProd, "SameSite=Strict") {
		t.Fatalf("cookie confiança prod inválido: %q", scProd)
	}
	reqProd.Header.Set("Cookie", "__Host-vale-confianca="+tok)
	if got := c.LerConfianca(reqProd); got != tok {
		t.Fatalf("LerConfianca prod = %q, esperado %q", got, tok)
	}
	// Duplicado ou formato ruim deve ser rejeitado.
	reqProd.Header.Add("Cookie", "__Host-vale-confianca="+tok)
	if got := c.LerConfianca(reqProd); got != "" {
		t.Fatalf("cookie confiança duplicado deveria ser recusado: %q", got)
	}
	reqLocal := httptest.NewRequest("GET", "http://localhost:3737/", nil)
	reqLocal.Host = "localhost:3737"
	scLocal := c.EscreverConfianca(reqLocal, tok, 60)
	if !strings.HasPrefix(scLocal, "vale_confianca_3737="+tok) || strings.Contains(scLocal, "Secure") {
		t.Fatalf("cookie confiança local inválido: %q", scLocal)
	}
	if apag := c.ApagarConfianca(reqLocal); !strings.Contains(apag, "vale_confianca_3737=;") || !strings.Contains(apag, "Max-Age=0") {
		t.Fatalf("ApagarConfianca inválido: %q", apag)
	}
}

func TestMFACadastroAtivacaoLoginEDispositivoConfiavel(t *testing.T) {
	// 1. Servidor sem CofreMFA informa disponivel=false e devolve 503 em /api/mfa/iniciar.
	stSem := novoServidorMFATeste(t, false, false)
	resp, m, _ := stSem.req("POST", "/api/registrar", map[string]any{"nome": "SemCofre", "senha": "frase boa sem cofre"}, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("registrar sem cofre: %d %v", resp.StatusCode, m)
	}
	hdrSem := map[string]string{"Authorization": "Bearer " + m["token"].(string)}
	resp, m, _ = stSem.req("POST", "/api/mfa/status", map[string]any{}, hdrSem)
	if resp.StatusCode != 200 || m["disponivel"] != false || m["ativo"] != false {
		t.Fatalf("status sem cofre inesperado: %d %v", resp.StatusCode, m)
	}
	resp, _, _ = stSem.req("POST", "/api/mfa/iniciar", map[string]any{"senhaAtual": "frase boa sem cofre"}, hdrSem)
	if resp.StatusCode != 503 {
		t.Fatalf("iniciar sem cofre deveria dar 503, veio %d", resp.StatusCode)
	}

	// 2. Servidor com CofreMFA: cadastro, ativação, login em 2 etapas e navegador confiável 30 dias.
	st := novoServidorMFATeste(t, true, false)
	org := st.http.URL

	// Arquivo estático seguranca.js precisa estar em PUBLICOS e embutido.
	resp, _, raw := st.req("GET", "/seguranca.js", nil, nil)
	if resp.StatusCode != 200 || !strings.Contains(string(raw), "abrirSeguranca") {
		t.Fatalf("GET /seguranca.js: %d", resp.StatusCode)
	}

	resp, _, raw = st.req("POST", "/api/registrar", map[string]any{
		"nome": "MfaAna", "senha": "frase forte da ana", "cookie": true,
	}, map[string]string{"Origin": org})
	if resp.StatusCode != 200 {
		t.Fatalf("registrar ana: %d %s", resp.StatusCode, raw)
	}
	sessCookie, _ := cookieDe(resp, "vale_0")
	hdrCookie := map[string]string{"Origin": org, "Cookie": sessCookie}

	// Senha errada no /api/mfa/iniciar é recusada.
	resp, _, _ = st.req("POST", "/api/mfa/iniciar", map[string]any{"senhaAtual": "errada"}, hdrCookie)
	if resp.StatusCode != 401 {
		t.Fatalf("iniciar senha errada: %d, esperado 401", resp.StatusCode)
	}

	// Inicia e ativa MFA.
	segredo, _ := ativarMFAParaConta(t, st, hdrCookie, "frase forte da ana")

	// Status confirma ativo + stepUpAtivo logo após ativação.
	resp, m, _ = st.req("POST", "/api/mfa/status", map[string]any{}, hdrCookie)
	if resp.StatusCode != 200 || m["ativo"] != true || m["disponivel"] != true || m["stepUpAtivo"] != true || m["codigosRestantes"] != float64(8) {
		t.Fatalf("status após ativar: %d %v", resp.StatusCode, m)
	}
	// Tentar iniciar de novo com MFA já ativo retorna 409.
	resp, _, _ = st.req("POST", "/api/mfa/iniciar", map[string]any{"senhaAtual": "frase forte da ana"}, hdrCookie)
	if resp.StatusCode != 409 {
		t.Fatalf("iniciar já ativo: %d, esperado 409", resp.StatusCode)
	}

	// Login em /api/entrar exige 2ª etapa e não emite cookie de sessão ainda.
	resp, m, _ = st.req("POST", "/api/entrar", map[string]any{
		"nome": "MfaAna", "senha": "frase forte da ana", "cookie": true,
	}, map[string]string{"Origin": org})
	if resp.StatusCode != 200 || m["mfa"] != true || m["podeConfiar"] != true || m["nome"] != "MfaAna" {
		t.Fatalf("entrar etapa 1 MFA: %d %v", resp.StatusCode, m)
	}
	if resp.Header.Get("Set-Cookie") != "" {
		t.Fatalf("etapa 1 não pode emitir cookie: %q", resp.Header.Get("Set-Cookie"))
	}
	desafio := m["desafio"].(string)

	// Reutilizar o mesmo passo TOTP da ativação é bloqueado (anti-replay).
	resp, m, _ = st.req("POST", "/api/mfa/verificar", map[string]any{
		"desafio": desafio, "codigo": st.codigoAgora(segredo), "confiar": true,
	}, map[string]string{"Origin": org})
	if resp.StatusCode != 401 {
		t.Fatalf("replay TOTP deveria dar 401, veio %d %v", resp.StatusCode, m)
	}

	// Avança 30 s e conclui login marcando navegador confiável por 30 dias.
	st.avancar(30 * time.Second)
	resp, m, raw = st.req("POST", "/api/mfa/verificar", map[string]any{
		"desafio": desafio, "codigo": st.codigoAgora(segredo), "confiar": true,
	}, map[string]string{"Origin": org})
	if resp.StatusCode != 200 || m["nome"] != "MfaAna" || m["token"] != nil {
		t.Fatalf("verificar login MFA: %d %s", resp.StatusCode, raw)
	}
	sess2, scSess2 := cookieDe(resp, "vale_0")
	confCookie, scConf := cookieDe(resp, "vale_confianca_0")
	if sess2 == "" || confCookie == "" || !strings.Contains(scSess2, "HttpOnly") || !strings.Contains(scConf, "HttpOnly") {
		t.Fatalf("cookies esperados na verificação com confiar=true: %v", resp.Header.Values("Set-Cookie"))
	}

	// Nova entrada com o cookie de confiança pula MFA, mas a sessão criada NÃO tem step-up (mfa_em=NULL).
	resp, m, raw = st.req("POST", "/api/entrar", map[string]any{
		"nome": "MfaAna", "senha": "frase forte da ana", "cookie": true,
	}, map[string]string{"Origin": org, "Cookie": confCookie})
	if resp.StatusCode != 200 || m["mfa"] != nil || m["nome"] != "MfaAna" {
		t.Fatalf("entrada com navegador confiável falhou: %d %s", resp.StatusCode, raw)
	}
	sessConf, _ := cookieDe(resp, "vale_0")
	if sessConf == "" {
		t.Fatalf("esperava cookie de sessão ao entrar com confiança: %v", resp.Header.Values("Set-Cookie"))
	}
	resp, m, _ = st.req("POST", "/api/mfa/status", map[string]any{}, map[string]string{"Origin": org, "Cookie": sessConf})
	if resp.StatusCode != 200 || m["stepUpAtivo"] != false || m["dispositivosAtivos"] != float64(1) {
		t.Fatalf("sessão de dispositivo confiável não pode ter stepUpAtivo: %d %v", resp.StatusCode, m)
	}
	resp, m, _ = st.req("POST", "/api/chave", map[string]any{}, map[string]string{"Origin": org, "Cookie": sessConf})
	if resp.StatusCode != 403 || m["mfaNecessario"] != true {
		t.Fatalf("ação sensível em sessão de confiança deveria exigir step-up: %d %v", resp.StatusCode, m)
	}

	// Cookie de confiança da Ana não serve para outra conta com MFA.
	resp, m, _ = st.req("POST", "/api/registrar", map[string]any{"nome": "MfaBeto", "senha": "frase forte do beto"}, nil)
	hdrBeto := map[string]string{"Authorization": "Bearer " + m["token"].(string)}
	ativarMFAParaConta(t, st, hdrBeto, "frase forte do beto")
	resp, m, _ = st.req("POST", "/api/entrar", map[string]any{
		"nome": "MfaBeto", "senha": "frase forte do beto", "cookie": true,
	}, map[string]string{"Origin": org, "Cookie": confCookie})
	if resp.StatusCode != 200 || m["mfa"] != true {
		t.Fatalf("cookie de confiança de outra conta não podia pular MFA: %d %v", resp.StatusCode, m)
	}

	// Revogar navegadores confiáveis limpa o cookie e exige MFA de novo na entrada.
	resp, _, raw = st.req("POST", "/api/mfa/dispositivos/revogar", map[string]any{}, map[string]string{"Origin": org, "Cookie": sessConf + "; " + confCookie})
	if resp.StatusCode != 200 {
		t.Fatalf("revogar dispositivos: %d %s", resp.StatusCode, raw)
	}
	if _, scApag := cookieDe(resp, "vale_confianca_0"); !strings.Contains(scApag, "Max-Age=0") {
		t.Fatalf("revogar dispositivos deveria apagar cookie de confiança: %v", resp.Header.Values("Set-Cookie"))
	}
	resp, m, _ = st.req("POST", "/api/entrar", map[string]any{
		"nome": "MfaAna", "senha": "frase forte da ana", "cookie": true,
	}, map[string]string{"Origin": org, "Cookie": confCookie})
	if resp.StatusCode != 200 || m["mfa"] != true {
		t.Fatalf("após revogar dispositivos, entrada deveria voltar a pedir MFA: %d %v", resp.StatusCode, m)
	}

	// Validade de 30 dias do dispositivo confiável: após expirar, volta a exigir MFA.
	st.avancar(30 * time.Second)
	resp, _, raw = st.req("POST", "/api/mfa/verificar", map[string]any{
		"desafio": m["desafio"], "codigo": st.codigoAgora(segredo), "confiar": true,
	}, map[string]string{"Origin": org})
	if resp.StatusCode != 200 {
		t.Fatalf("recriar dispositivo confiável: %d %s", resp.StatusCode, raw)
	}
	conf2, _ := cookieDe(resp, "vale_confianca_0")
	st.avancar(time.Duration(jogo.MFADiasDispositivo)*24*time.Hour + time.Minute)
	resp, m, _ = st.req("POST", "/api/entrar", map[string]any{
		"nome": "MfaAna", "senha": "frase forte da ana", "cookie": true,
	}, map[string]string{"Origin": org, "Cookie": conf2})
	if resp.StatusCode != 200 || m["mfa"] != true {
		t.Fatalf("após 30 dias, dispositivo confiável deveria vencer: %d %v", resp.StatusCode, m)
	}
}

func TestMFACodigosRecuperacaoRegenerarEDesativar(t *testing.T) {
	st := novoServidorMFATeste(t, true, false)

	resp, m, _ := st.req("POST", "/api/registrar", map[string]any{"nome": "RecUser", "senha": "frase boa recuperacao"}, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("registrar: %d %v", resp.StatusCode, m)
	}
	hdr := map[string]string{"Authorization": "Bearer " + m["token"].(string)}
	segredo, codigos := ativarMFAParaConta(t, st, hdr, "frase boa recuperacao")

	// Login usando código de recuperação (sem cookie => Bearer mode, podeConfiar=false).
	resp, m, _ = st.req("POST", "/api/entrar", map[string]any{"nome": "RecUser", "senha": "frase boa recuperacao"}, nil)
	if resp.StatusCode != 200 || m["mfa"] != true || m["podeConfiar"] != false {
		t.Fatalf("entrar bearer etapa 1: %d %v", resp.StatusCode, m)
	}
	resp, m, _ = st.req("POST", "/api/mfa/verificar", map[string]any{
		"desafio": m["desafio"], "codigo": codigos[0], "recuperacao": true,
	}, nil)
	if resp.StatusCode != 200 || m["token"] == nil || m["usouRecuperacao"] != true || m["codigosRestantes"] != float64(7) {
		t.Fatalf("login com recuperação: %d %v", resp.StatusCode, m)
	}
	hdr2 := map[string]string{"Authorization": "Bearer " + m["token"].(string)}

	// Reuso do mesmo código de recuperação falha.
	resp, m, _ = st.req("POST", "/api/entrar", map[string]any{"nome": "RecUser", "senha": "frase boa recuperacao"}, nil)
	resp, _, _ = st.req("POST", "/api/mfa/verificar", map[string]any{"desafio": m["desafio"], "codigo": codigos[0]}, nil)
	if resp.StatusCode != 401 {
		t.Fatalf("reuso de código de recuperação deveria dar 401, veio %d", resp.StatusCode)
	}

	// Após 5 min, regenerar códigos exige step-up primeiro.
	st.avancar(6 * time.Minute)
	resp, m, _ = st.req("POST", "/api/mfa/codigos/regenerar", map[string]any{"senhaAtual": "frase boa recuperacao"}, hdr2)
	if resp.StatusCode != 403 || m["mfaNecessario"] != true {
		t.Fatalf("regenerar sem step-up: %d %v", resp.StatusCode, m)
	}

	// Faz step-up e regenera códigos (invalida anteriores).
	resp, m, _ = st.req("POST", "/api/mfa/confirmar", map[string]any{"codigo": st.codigoAgora(segredo)}, hdr2)
	if resp.StatusCode != 200 || m["ok"] != true {
		t.Fatalf("confirmar step-up: %d %v", resp.StatusCode, m)
	}
	resp, _, _ = st.req("POST", "/api/mfa/codigos/regenerar", map[string]any{"senhaAtual": "errada"}, hdr2)
	if resp.StatusCode != 401 {
		t.Fatalf("regenerar senha errada: %d", resp.StatusCode)
	}
	resp, m, _ = st.req("POST", "/api/mfa/codigos/regenerar", map[string]any{"senhaAtual": "frase boa recuperacao"}, hdr2)
	if resp.StatusCode != 200 || m["ok"] != true {
		t.Fatalf("regenerar códigos: %d %v", resp.StatusCode, m)
	}
	novosRaw := m["codigos"].([]any)
	if len(novosRaw) != 8 {
		t.Fatalf("esperava 8 códigos novos, veio %d", len(novosRaw))
	}
	novoCod := novosRaw[0].(string)

	// Código antigo (codigos[1]) não serve mais; código novo funciona no step-up!
	st.avancar(6 * time.Minute)
	resp, _, _ = st.req("POST", "/api/mfa/confirmar", map[string]any{"codigo": codigos[1], "recuperacao": true}, hdr2)
	if resp.StatusCode != 401 {
		t.Fatalf("código antigo ainda valia após regenerar: %d", resp.StatusCode)
	}
	resp, m, _ = st.req("POST", "/api/mfa/confirmar", map[string]any{"codigo": novoCod, "recuperacao": true}, hdr2)
	if resp.StatusCode != 200 || m["usouRecuperacao"] != true || m["codigosRestantes"] != float64(7) {
		t.Fatalf("código novo deveria funcionar no step-up: %d %v", resp.StatusCode, m)
	}

	// Desativar MFA: sem step-up falha; com step-up + senha atual funciona e mantém a sessão ativa.
	st.avancar(6 * time.Minute)
	resp, m, _ = st.req("POST", "/api/mfa/desativar", map[string]any{"senhaAtual": "frase boa recuperacao"}, hdr2)
	if resp.StatusCode != 403 || m["mfaNecessario"] != true {
		t.Fatalf("desativar sem step-up: %d %v", resp.StatusCode, m)
	}
	resp, _, _ = st.req("POST", "/api/mfa/confirmar", map[string]any{"codigo": st.codigoAgora(segredo)}, hdr2)
	if resp.StatusCode != 200 {
		t.Fatalf("step-up para desativar: %d", resp.StatusCode)
	}
	resp, _, _ = st.req("POST", "/api/mfa/desativar", map[string]any{"senhaAtual": "errada"}, hdr2)
	if resp.StatusCode != 401 {
		t.Fatalf("desativar senha errada: %d", resp.StatusCode)
	}
	resp, m, _ = st.req("POST", "/api/mfa/desativar", map[string]any{"senhaAtual": "frase boa recuperacao"}, hdr2)
	if resp.StatusCode != 200 || m["ok"] != true {
		t.Fatalf("desativar mfa: %d %v", resp.StatusCode, m)
	}
	// Login agora volta a ser em 1 etapa.
	resp, m, _ = st.req("POST", "/api/entrar", map[string]any{"nome": "RecUser", "senha": "frase boa recuperacao"}, nil)
	if resp.StatusCode != 200 || m["mfa"] != nil || m["token"] == nil {
		t.Fatalf("login após desativar MFA deveria ser direto: %d %v", resp.StatusCode, m)
	}
}

func TestMFAStepUpTodasAcoesSensiveisEExclusao(t *testing.T) {
	st := novoServidorMFATeste(t, true, true)
	org := st.http.URL

	// Registra cliente OAuth para testar consentimento com step-up.
	redirect := "https://cliente.exemplo.com/cb"
	resp, reg, _ := st.req("POST", "/oauth/registrar", map[string]any{
		"client_name": "AppMFA", "redirect_uris": []string{redirect},
	}, nil)
	if resp.StatusCode != 201 {
		t.Fatalf("registrar app oauth: %d %v", resp.StatusCode, reg)
	}
	clientID := reg["client_id"].(string)

	iniciarPedidoOAuth := func() string {
		verifier := strings.Repeat("m", 43)
		sum := sha256.Sum256([]byte(verifier))
		challenge := base64.RawURLEncoding.EncodeToString(sum[:])
		q := url.Values{
			"client_id": {clientID}, "redirect_uri": {redirect}, "response_type": {"code"},
			"code_challenge": {challenge}, "code_challenge_method": {"S256"},
			"scope": {"vale:ler vale:jogar"}, "resource": {"https://vale.exemplo.com/mcp"},
		}
		r, _, _ := st.req("GET", "/oauth/autorizar?"+q.Encode(), nil, nil)
		if r.StatusCode != 302 {
			t.Fatalf("oauth autorizar: %d", r.StatusCode)
		}
		loc, _ := url.Parse(r.Header.Get("Location"))
		return loc.Query().Get("pedido")
	}

	// Cria conta em cookie mode, ativa MFA e cria dispositivo confiável.
	resp, _, raw := st.req("POST", "/api/registrar", map[string]any{
		"nome": "StepAna", "senha": "frase inicial stepup", "cookie": true,
	}, map[string]string{"Origin": org})
	if resp.StatusCode != 200 {
		t.Fatalf("registrar: %d %s", resp.StatusCode, raw)
	}
	sessCookie, _ := cookieDe(resp, "vale_0")
	hdr := map[string]string{"Origin": org, "Cookie": sessCookie}
	segredo, _ := ativarMFAParaConta(t, st, hdr, "frase inicial stepup")

	// Cria navegador confiável via login 2 etapas.
	resp, m, _ := st.req("POST", "/api/entrar", map[string]any{
		"nome": "StepAna", "senha": "frase inicial stepup", "cookie": true,
	}, map[string]string{"Origin": org})
	st.avancar(30 * time.Second)
	resp, _, _ = st.req("POST", "/api/mfa/verificar", map[string]any{
		"desafio": m["desafio"], "codigo": st.codigoAgora(segredo), "confiar": true,
	}, map[string]string{"Origin": org})
	sessCookie, _ = cookieDe(resp, "vale_0")
	confCookie, _ := cookieDe(resp, "vale_confianca_0")
	hdr = map[string]string{"Origin": org, "Cookie": sessCookie + "; " + confCookie}

	// Expira janela de step-up (5 min + 1 s).
	st.avancar(5*time.Minute + time.Second)

	// 1. Chave Eco exige step-up; revogar NÃO exige.
	resp, m, _ = st.req("POST", "/api/chave", map[string]any{}, hdr)
	if resp.StatusCode != 403 || m["mfaNecessario"] != true {
		t.Fatalf("/api/chave sem step-up: %d %v", resp.StatusCode, m)
	}
	resp, _, _ = st.req("POST", "/api/chave/revogar", map[string]any{}, hdr)
	if resp.StatusCode != 200 {
		t.Fatalf("/api/chave/revogar deveria funcionar sem step-up: %d", resp.StatusCode)
	}

	// 2. OAuth consentimento (sim=true) exige step-up sem consumir o pedido; recusar (sim=false) não exige.
	pidRecusa := iniciarPedidoOAuth()
	resp, m, _ = st.req("POST", "/api/oauth/pedido", map[string]any{"pedido": pidRecusa}, hdr)
	if resp.StatusCode != 200 || m["precisaStepUp"] != true {
		t.Fatalf("ver pedido deveria indicar precisaStepUp=true: %d %v", resp.StatusCode, m)
	}
	resp, m, _ = st.req("POST", "/api/oauth/consentir", map[string]any{"pedido": pidRecusa, "sim": false}, hdr)
	if resp.StatusCode != 200 || !strings.Contains(m["ir"].(string), "access_denied") {
		t.Fatalf("recusar OAuth não deveria exigir step-up: %d %v", resp.StatusCode, m)
	}

	pidAceite := iniciarPedidoOAuth()
	resp, m, _ = st.req("POST", "/api/oauth/consentir", map[string]any{"pedido": pidAceite, "sim": true}, hdr)
	if resp.StatusCode != 403 || m["mfaNecessario"] != true {
		t.Fatalf("consentir OAuth sem step-up: %d %v", resp.StatusCode, m)
	}

	// 3. Troca de senha exige step-up.
	resp, m, _ = st.req("POST", "/api/conta/senha", map[string]any{
		"senhaAtual": "frase inicial stepup", "novaSenha": "nova frase pos stepup",
	}, hdr)
	if resp.StatusCode != 403 || m["mfaNecessario"] != true {
		t.Fatalf("trocar senha sem step-up: %d %v", resp.StatusCode, m)
	}

	// Confirma step-up uma vez -> libera todas as ações na janela de 5 min!
	resp, _, raw = st.req("POST", "/api/mfa/confirmar", map[string]any{"codigo": st.codigoAgora(segredo)}, hdr)
	if resp.StatusCode != 200 {
		t.Fatalf("step-up confirmar: %d %s", resp.StatusCode, raw)
	}
	// Mesmo pedido OAuth (não foi queimado no 403!) agora conclui.
	resp, m, _ = st.req("POST", "/api/oauth/consentir", map[string]any{"pedido": pidAceite, "sim": true}, hdr)
	if resp.StatusCode != 200 || !strings.Contains(m["ir"].(string), "code=") {
		t.Fatalf("consentir OAuth após step-up: %d %v", resp.StatusCode, m)
	}
	// Gerar chave Eco agora conclui.
	resp, m, _ = st.req("POST", "/api/chave", map[string]any{}, hdr)
	if resp.StatusCode != 200 || !strings.HasPrefix(m["chave"].(string), "eco_") {
		t.Fatalf("/api/chave após step-up: %d %v", resp.StatusCode, m)
	}
	// Troca de senha agora conclui, preserva mfa_em na nova sessão e apaga cookie de confiança!
	resp, _, raw = st.req("POST", "/api/conta/senha", map[string]any{
		"senhaAtual": "frase inicial stepup", "novaSenha": "nova frase pos stepup",
	}, hdr)
	if resp.StatusCode != 200 {
		t.Fatalf("trocar senha após step-up: %d %s", resp.StatusCode, raw)
	}
	sessPosTroca, _ := cookieDe(resp, "vale_0")
	_, scConfApag := cookieDe(resp, "vale_confianca_0")
	if sessPosTroca == "" || !strings.Contains(scConfApag, "Max-Age=0") {
		t.Fatalf("troca de senha deveria rotacionar sessão e apagar cookie de confiança: %v", resp.Header.Values("Set-Cookie"))
	}
	hdrPosTroca := map[string]string{"Origin": org, "Cookie": sessPosTroca}
	// Nova sessão manteve mfa_em recente: outra chave gera sem pedir código de novo.
	resp, _, _ = st.req("POST", "/api/chave", map[string]any{}, hdrPosTroca)
	if resp.StatusCode != 200 {
		t.Fatalf("nova sessão após troca de senha deveria preservar janela step-up: %d", resp.StatusCode)
	}

	// 4. Exclusão pública (/excluir-conta, sem sessão): exige desafio MFA e isola finalidade!
	resp, _, _ = st.req("POST", "/api/conta/excluir", map[string]any{
		"nome": "StepAna", "senha": "senha errada",
	}, nil)
	if resp.StatusCode != 401 {
		t.Fatalf("excluir senha errada não pode vazar MFA: %d", resp.StatusCode)
	}
	resp, m, _ = st.req("POST", "/api/conta/excluir", map[string]any{
		"nome": "StepAna", "senha": "nova frase pos stepup",
	}, nil)
	if resp.StatusCode != 403 || m["mfaNecessario"] != true || m["desafio"] == nil {
		t.Fatalf("excluir público com MFA deveria retornar 403+desafio: %d %v", resp.StatusCode, m)
	}
	desExcluir := m["desafio"].(string)

	// Isolamento de finalidade: desafio de exclusão não pode ser usado em /api/mfa/verificar!
	st.avancar(30 * time.Second)
	resp, _, _ = st.req("POST", "/api/mfa/verificar", map[string]any{
		"desafio": desExcluir, "codigo": st.codigoAgora(segredo),
	}, nil)
	if resp.StatusCode != 410 {
		t.Fatalf("desafio de exclusão aceito em /api/mfa/verificar: %d", resp.StatusCode)
	}

	// Conclui exclusão pública com código válido no desafio.
	resp, m, raw = st.req("POST", "/api/conta/excluir", map[string]any{
		"desafio": desExcluir, "codigo": st.codigoAgora(segredo),
	}, nil)
	if resp.StatusCode != 200 || m["ok"] != true || m["apagaEm"] == nil {
		t.Fatalf("excluir etapa 2 MFA: %d %s", resp.StatusCode, raw)
	}

	// 5. Cancelamento de exclusão pendente SÓ acontece depois de passar pelo MFA!
	contaID, _ := st.srv.banco.ContaPorNome("StepAna")
	if !st.srv.banco.ExclusaoMarcada(contaID) {
		t.Fatal("conta deveria estar com exclusão marcada")
	}
	resp, m, _ = st.req("POST", "/api/entrar", map[string]any{
		"nome": "StepAna", "senha": "nova frase pos stepup", "cookie": true,
	}, map[string]string{"Origin": org})
	if resp.StatusCode != 200 || m["mfa"] != true || m["exclusaoPendente"] != true {
		t.Fatalf("entrar conta em exclusão com MFA: %d %v", resp.StatusCode, m)
	}
	desLogin := m["desafio"].(string)
	if !st.srv.banco.ExclusaoMarcada(contaID) {
		t.Fatal("apenas digitar a senha não podia cancelar exclusão pendente antes do MFA")
	}
	// Desafio de login não pode ser usado em /api/conta/excluir!
	resp, _, _ = st.req("POST", "/api/conta/excluir", map[string]any{
		"desafio": desLogin, "codigo": "000000",
	}, nil)
	if resp.StatusCode != 410 {
		t.Fatalf("desafio de login aceito em /api/conta/excluir: %d", resp.StatusCode)
	}
	// Código errado não cancela exclusão.
	resp, _, _ = st.req("POST", "/api/mfa/verificar", map[string]any{
		"desafio": desLogin, "codigo": "000000",
	}, map[string]string{"Origin": org})
	if resp.StatusCode != 401 || !st.srv.banco.ExclusaoMarcada(contaID) {
		t.Fatalf("código errado não podia cancelar exclusão: %d", resp.StatusCode)
	}
	// Código certo cancela a exclusão e devolve voltou=true.
	st.avancar(30 * time.Second)
	resp, m, raw = st.req("POST", "/api/mfa/verificar", map[string]any{
		"desafio": desLogin, "codigo": st.codigoAgora(segredo),
	}, map[string]string{"Origin": org})
	if resp.StatusCode != 200 || m["voltou"] != true || st.srv.banco.ExclusaoMarcada(contaID) {
		t.Fatalf("verificar MFA deveria cancelar exclusão: %d %s", resp.StatusCode, raw)
	}
	sessVoltou, _ := cookieDe(resp, "vale_0")

	// 6. Exclusão dentro do jogo com step-up recente (< 5 min) conclui direto em 1 passo!
	resp, m, raw = st.req("POST", "/api/conta/excluir", map[string]any{
		"nome": "StepAna", "senha": "nova frase pos stepup",
	}, map[string]string{"Origin": org, "Cookie": sessVoltou})
	if resp.StatusCode != 200 || m["ok"] != true {
		t.Fatalf("excluir dentro do jogo com step-up recente falhou: %d %s", resp.StatusCode, raw)
	}
}

func TestMFALimitesTentativasEDesafioExpirado(t *testing.T) {
	st := novoServidorMFATeste(t, true, false)

	resp, m, _ := st.req("POST", "/api/registrar", map[string]any{"nome": "LimMfa", "senha": "frase boa limite mfa"}, nil)
	hdr := map[string]string{"Authorization": "Bearer " + m["token"].(string)}
	ativarMFAParaConta(t, st, hdr, "frase boa limite mfa")

	// Desafio expirado após 5 min retorna 410.
	resp, m, _ = st.req("POST", "/api/entrar", map[string]any{"nome": "LimMfa", "senha": "frase boa limite mfa"}, nil)
	desExp := m["desafio"].(string)
	st.avancar(5*time.Minute + time.Second)
	resp, _, _ = st.req("POST", "/api/mfa/verificar", map[string]any{"desafio": desExp, "codigo": "123456"}, nil)
	if resp.StatusCode != 410 {
		t.Fatalf("desafio expirado deveria dar 410, veio %d", resp.StatusCode)
	}

	// 5 tentativas erradas queimam o desafio (5ª devolve 429); 2 desafios queimados (10 falhas) travam a conta.
	for rodada := 0; rodada < 2; rodada++ {
		resp, m, _ = st.req("POST", "/api/entrar", map[string]any{"nome": "LimMfa", "senha": "frase boa limite mfa"}, nil)
		if resp.StatusCode != 200 {
			t.Fatalf("rodada %d entrar: %d %v", rodada+1, resp.StatusCode, m)
		}
		des := m["desafio"].(string)
		for i := 1; i <= jogo.MFAMaxTentativasDesafio; i++ {
			resp, _, _ = st.req("POST", "/api/mfa/verificar", map[string]any{"desafio": des, "codigo": "000000"}, nil)
			esperado := 401
			if i == jogo.MFAMaxTentativasDesafio {
				esperado = 429
			}
			if resp.StatusCode != esperado {
				t.Fatalf("rodada %d tentativa %d: status=%d esperado=%d", rodada+1, i, resp.StatusCode, esperado)
			}
		}
	}
	// Após 10 falhas na conta, novo /api/entrar já retorna 429 com Retry-After: 600.
	resp, _, _ = st.req("POST", "/api/entrar", map[string]any{"nome": "LimMfa", "senha": "frase boa limite mfa"}, nil)
	if resp.StatusCode != 429 || resp.Header.Get("Retry-After") != "600" {
		t.Fatalf("conta bloqueada após 10 falhas: status=%d retry=%q", resp.StatusCode, resp.Header.Get("Retry-After"))
	}
}

func TestMFAFalhaBancoRetorna503SemBypass(t *testing.T) {
	st := novoServidorMFATeste(t, true, true)
	org := st.http.URL

	// Registra cliente OAuth para validar step-up de consentimento sob falha de banco.
	redirect := "https://cliente.exemplo.com/cb"
	resp, reg, _ := st.req("POST", "/oauth/registrar", map[string]any{
		"client_name": "AppFalhaMFA", "redirect_uris": []string{redirect},
	}, nil)
	if resp.StatusCode != 201 {
		t.Fatalf("registrar app oauth: %d %v", resp.StatusCode, reg)
	}
	clientID := reg["client_id"].(string)

	verifier := strings.Repeat("f", 43)
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	q := url.Values{
		"client_id": {clientID}, "redirect_uri": {redirect}, "response_type": {"code"},
		"code_challenge": {challenge}, "code_challenge_method": {"S256"},
		"scope": {"vale:ler vale:jogar"}, "resource": {"https://vale.exemplo.com/mcp"},
	}
	rOAuth, _, _ := st.req("GET", "/oauth/autorizar?"+q.Encode(), nil, nil)
	if rOAuth.StatusCode != 302 {
		t.Fatalf("oauth autorizar: %d", rOAuth.StatusCode)
	}
	loc, _ := url.Parse(rOAuth.Header.Get("Location"))
	pid := loc.Query().Get("pedido")

	// Cria conta, ativa MFA e vence a janela de step-up (5 min).
	resp, _, raw := st.req("POST", "/api/registrar", map[string]any{
		"nome": "FailAna", "senha": "frase forte falha mfa", "cookie": true,
	}, map[string]string{"Origin": org})
	if resp.StatusCode != 200 {
		t.Fatalf("registrar: %d %s", resp.StatusCode, raw)
	}
	sessCookie, _ := cookieDe(resp, "vale_0")
	hdrCookie := map[string]string{"Origin": org, "Cookie": sessCookie}
	ativarMFAParaConta(t, st, hdrCookie, "frase forte falha mfa")
	st.avancar(6 * time.Minute)

	contaID, okConta := st.srv.banco.ContaPorNome("FailAna")
	if !okConta {
		t.Fatal("conta FailAna deveria existir")
	}

	// Induz erro real de consulta em mfa_totp enquanto contas e sessoes continuam respondendo.
	if _, err := st.srv.banco.DB.Exec(`DROP TABLE mfa_totp`); err != nil {
		t.Fatalf("DROP TABLE mfa_totp: %v", err)
	}

	// 1. Login (cookie e Bearer) DEVE responder 503 sem emitir sessão nem cookie!
	resp, m, raw := st.req("POST", "/api/entrar", map[string]any{
		"nome": "FailAna", "senha": "frase forte falha mfa", "cookie": true,
	}, map[string]string{"Origin": org})
	if resp.StatusCode != http.StatusServiceUnavailable || resp.Header.Get("Set-Cookie") != "" || m["token"] != nil {
		t.Fatalf("login cookie sob falha MFA deveria dar 503 sem sessão: status=%d setCookie=%q body=%s", resp.StatusCode, resp.Header.Get("Set-Cookie"), raw)
	}
	resp, m, raw = st.req("POST", "/api/entrar", map[string]any{
		"nome": "FailAna", "senha": "frase forte falha mfa",
	}, nil)
	if resp.StatusCode != http.StatusServiceUnavailable || m["token"] != nil {
		t.Fatalf("login bearer sob falha MFA deveria dar 503 sem token: status=%d body=%s", resp.StatusCode, raw)
	}

	// 2. Gerar chave Eco DEVE responder 503 sem emitir chave!
	resp, m, raw = st.req("POST", "/api/chave", map[string]any{}, hdrCookie)
	if resp.StatusCode != http.StatusServiceUnavailable || m["chave"] != nil {
		t.Fatalf("/api/chave sob falha MFA deveria dar 503 sem chave: status=%d body=%s", resp.StatusCode, raw)
	}

	// 3. Troca de senha DEVE responder 503 sem alterar senha!
	resp, _, raw = st.req("POST", "/api/conta/senha", map[string]any{
		"senhaAtual": "frase forte falha mfa", "novaSenha": "outra frase forte 2026",
	}, hdrCookie)
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("/api/conta/senha sob falha MFA deveria dar 503: status=%d body=%s", resp.StatusCode, raw)
	}

	// 4. OAuth pedido e consentimento DEVEM responder 503 sem liberar redirecionamento!
	resp, _, raw = st.req("POST", "/api/oauth/pedido", map[string]any{"pedido": pid}, hdrCookie)
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("/api/oauth/pedido sob falha MFA deveria dar 503: status=%d body=%s", resp.StatusCode, raw)
	}
	resp, m, raw = st.req("POST", "/api/oauth/consentir", map[string]any{"pedido": pid, "sim": true}, hdrCookie)
	if resp.StatusCode != http.StatusServiceUnavailable || m["ir"] != nil {
		t.Fatalf("/api/oauth/consentir sob falha MFA deveria dar 503 sem ir: status=%d body=%s", resp.StatusCode, raw)
	}

	// 5. Exclusão de conta DEVE responder 503 e NÃO agendar exclusão!
	resp, _, raw = st.req("POST", "/api/conta/excluir", map[string]any{
		"nome": "FailAna", "senha": "frase forte falha mfa",
	}, nil)
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("/api/conta/excluir sob falha MFA deveria dar 503: status=%d body=%s", resp.StatusCode, raw)
	}
	if st.srv.banco.ExclusaoMarcada(contaID) {
		t.Fatal("exclusão de conta não podia ser agendada quando consulta MFA falhou")
	}

	// 6. Rotas de gestão MFA também respondem 503 diante da falha do banco.
	for _, caso := range []struct {
		rota  string
		corpo map[string]any
	}{
		{"/api/mfa/status", map[string]any{}},
		{"/api/mfa/iniciar", map[string]any{"senhaAtual": "frase forte falha mfa"}},
		{"/api/mfa/confirmar", map[string]any{"codigo": "123456"}},
		{"/api/mfa/codigos/regenerar", map[string]any{"senhaAtual": "frase forte falha mfa"}},
		{"/api/mfa/desativar", map[string]any{"senhaAtual": "frase forte falha mfa"}},
	} {
		resp, _, raw = st.req("POST", caso.rota, caso.corpo, hdrCookie)
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf("%s sob falha MFA deveria dar 503: status=%d body=%s", caso.rota, resp.StatusCode, raw)
		}
	}
}

func TestMFACadastroPendenteExpiradoHTTP(t *testing.T) {
	st := novoServidorMFATeste(t, true, false)

	resp, m, raw := st.req("POST", "/api/registrar", map[string]any{
		"nome": "PendHTTP", "senha": "frase forte pend http",
	}, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("registrar: %d %s", resp.StatusCode, raw)
	}
	hdr := map[string]string{"Authorization": "Bearer " + m["token"].(string)}

	// Inicia cadastro e confirma status pendente=true.
	resp, m, raw = st.req("POST", "/api/mfa/iniciar", map[string]any{"senhaAtual": "frase forte pend http"}, hdr)
	if resp.StatusCode != 200 {
		t.Fatalf("iniciar: %d %s", resp.StatusCode, raw)
	}
	segredo := m["segredo"].(string)
	resp, m, _ = st.req("POST", "/api/mfa/status", map[string]any{}, hdr)
	if resp.StatusCode != 200 || m["pendente"] != true || m["ativo"] != false {
		t.Fatalf("status pendente esperado: %d %v", resp.StatusCode, m)
	}

	// Após vencer MFATTLPendenteMs (30 min), status volta a pendente=false e ativação é recusada com 400.
	st.avancar(time.Duration(jogo.MFATTLPendenteMs)*time.Millisecond + time.Second)
	resp, m, _ = st.req("POST", "/api/mfa/status", map[string]any{}, hdr)
	if resp.StatusCode != 200 || m["pendente"] != false || m["ativo"] != false {
		t.Fatalf("status após vencer pendência deveria ser pendente=false: %d %v", resp.StatusCode, m)
	}
	resp, _, raw = st.req("POST", "/api/mfa/ativar", map[string]any{"codigo": st.codigoAgora(segredo)}, hdr)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("ativar pendência vencida deveria dar 400: %d %s", resp.StatusCode, raw)
	}

	// Reiniciar o cadastro com o relógio já avançado funciona normalmente.
	ativarMFAParaConta(t, st, hdr, "frase forte pend http")
}
