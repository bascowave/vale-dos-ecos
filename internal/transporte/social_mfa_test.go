package transporte

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func novoServidorTesteSocialEMFA(t *testing.T) (*servidorTeste, *provedorOIDCFake, *enviadorFake, *atomic.Int64) {
	t.Helper()
	fake := novoProvedorOIDCFake(t)
	envEmail := &enviadorFake{}
	var agoraMs atomic.Int64
	agoraMs.Store(1_760_000_000_000)

	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	cofre := novoCofreMFATeste(t)
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: agoraMs.Load(), Sorte: jogo.CriarSorteio(1)})
	povo := jogo.NewMoradores(mundo, banco, 0)

	var srv *Servidor
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		srv.handler(w, r)
	}))
	t.Cleanup(ts.Close)

	srv = NewServidor(mundo, banco, povo, Config{
		Host:          "127.0.0.1",
		Porta:         0,
		URLPublica:    ts.URL,
		CofreMFA:      cofre,
		Agora:         agoraMs.Load,
		Google:        fake.config(func() time.Time { return time.UnixMilli(agoraMs.Load()) }),
		EnviadorEmail: envEmail,
	})
	t.Cleanup(func() {
		srv.Parar()
		srv.rede.Fechar()
		banco.Fechar()
	})

	ts.Client().CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	st := &servidorTeste{t: t, srv: srv, http: ts}
	return st, fake, envEmail, &agoraMs
}

func cookiePorPrefixo(resp *http.Response, prefixo string) string {
	for _, sc := range resp.Header.Values("Set-Cookie") {
		kv := strings.SplitN(sc, ";", 2)[0]
		if strings.HasPrefix(kv, prefixo) {
			return kv
		}
	}
	return ""
}

func TestIntegracaoMFAComGoogleOIDCEmailESemSenha(t *testing.T) {
	st, fake, envEmail, agoraMs := novoServidorTesteSocialEMFA(t)
	org := st.http.URL

	rodarGoogle := func(acao, cookieSess, sub, email, nome string) (string, int, []byte) {
		t.Helper()
		hdr := map[string]string{"Origin": org}
		if cookieSess != "" {
			hdr["Cookie"] = cookieSess
		}
		rIni, bIni := st.req("POST", "/api/auth/social/iniciar", map[string]any{"provedor": "google", "acao": acao}, hdr)
		if rIni.StatusCode != 200 {
			return "", rIni.StatusCode, bIni
		}
		var mIni map[string]string
		_ = json.Unmarshal(bIni, &mIni)
		oidcCookie := cookiePorPrefixo(rIni, "vale_oidc_")
		uAuth, err := url.Parse(mIni["url"])
		if err != nil {
			t.Fatal(err)
		}
		q := uAuth.Query()
		state, nonce, challenge := q.Get("state"), q.Get("nonce"), q.Get("code_challenge")

		fake.mu.Lock()
		fake.proximo = func(code, verifier, redirectURI string) (string, int) {
			if code != "code-mfa" || jogo.DesafioPKCE(verifier) != challenge || redirectURI != org+"/auth/google/callback" {
				return "", 400
			}
			return fake.assinarRS256("rsa-1", map[string]any{
				"iss":            "https://accounts.google.com",
				"sub":            sub,
				"aud":            "client-vale-123",
				"iat":            agoraMs.Load()/1000 - 5,
				"exp":            agoraMs.Load()/1000 + 300,
				"nonce":          nonce,
				"email":          email,
				"email_verified": true,
				"name":           nome,
			}), 200
		}
		fake.mu.Unlock()

		rCB, _ := st.req("GET", "/auth/google/callback?code=code-mfa&state="+url.QueryEscape(state), nil, map[string]string{"Cookie": oidcCookie})
		if rCB.StatusCode != 303 {
			t.Fatalf("callback %s: %d loc=%s", acao, rCB.StatusCode, rCB.Header.Get("Location"))
		}
		loc := rCB.Header.Get("Location")
		idx := strings.Index(loc, "#social=")
		if idx < 0 {
			t.Fatalf("esperava #social= em %s", loc)
		}
		return loc[idx+len("#social="):], 200, nil
	}

	// 1. Cria conta social sem senha local via Google.
	tkCad, status, _ := rodarGoogle("entrar", "", "sub-mfa-1", "mfa@gmail.com", "Luna")
	if status != 200 {
		t.Fatalf("iniciar google: %d", status)
	}
	rConc, bConc := st.req("POST", "/api/auth/social/concluir", map[string]any{"ticket": tkCad}, map[string]string{"Origin": org})
	var mConc map[string]any
	_ = json.Unmarshal(bConc, &mConc)
	if rConc.StatusCode != 200 || mConc["estado"] != "cadastro" {
		t.Fatalf("concluir cadastro: %d %s", rConc.StatusCode, bConc)
	}
	rComp, bComp := st.req("POST", "/api/auth/social/completar", map[string]any{
		"cadastro": mConc["cadastro"],
		"nome":     "LunaMFA",
		"cookie":   true,
	}, map[string]string{"Origin": org})
	if rComp.StatusCode != 200 {
		t.Fatalf("completar cadastro: %d %s", rComp.StatusCode, bComp)
	}
	sessCookie := cookiePorPrefixo(rComp, "vale_0=")
	hdrSess := map[string]string{"Origin": org, "Cookie": sessCookie}

	// 2. Conta sem senha ativa MFA sem senhaAtual; /api/mfa/status informa temSenha=false.
	rSt, bSt := st.req("POST", "/api/mfa/status", map[string]any{}, hdrSess)
	var mSt map[string]any
	_ = json.Unmarshal(bSt, &mSt)
	if rSt.StatusCode != 200 || mSt["temSenha"] != false || mSt["disponivel"] != true {
		t.Fatalf("status MFA conta social inesperado: %d %s", rSt.StatusCode, bSt)
	}
	rIniMFA, bIniMFA := st.req("POST", "/api/mfa/iniciar", map[string]any{}, hdrSess)
	if rIniMFA.StatusCode != 200 {
		t.Fatalf("iniciar MFA sem senha local falhou: %d %s", rIniMFA.StatusCode, bIniMFA)
	}
	var mIniMFA map[string]any
	_ = json.Unmarshal(bIniMFA, &mIniMFA)
	segredo := mIniMFA["segredo"].(string)
	cod1, err := jogo.CodigoTOTP(segredo, time.UnixMilli(agoraMs.Load()))
	if err != nil {
		t.Fatal(err)
	}
	rAtiv, bAtiv := st.req("POST", "/api/mfa/ativar", map[string]any{"codigo": cod1}, hdrSess)
	if rAtiv.StatusCode != 200 {
		t.Fatalf("ativar MFA: %d %s", rAtiv.StatusCode, bAtiv)
	}

	// 3. Login com Google numa conta com MFA ativo NÃO pode pular o segundo fator.
	agoraMs.Add(31_000)
	tkLogin1, _, _ := rodarGoogle("entrar", "", "sub-mfa-1", "mfa@gmail.com", "Luna")
	rLogin1, bLogin1 := st.req("POST", "/api/auth/social/concluir", map[string]any{"ticket": tkLogin1}, map[string]string{"Origin": org})
	var mLogin1 map[string]any
	_ = json.Unmarshal(bLogin1, &mLogin1)
	if rLogin1.StatusCode != 200 || mLogin1["estado"] != "mfa" || mLogin1["mfa"] != true || cookiePorPrefixo(rLogin1, "vale_0=") != "" {
		t.Fatalf("Google login com MFA deveria exigir desafio sem abrir sessão: %d %s sc=%v", rLogin1.StatusCode, bLogin1, rLogin1.Header.Values("Set-Cookie"))
	}

	// Completa o desafio MFA marcando navegador confiável (30 dias).
	cod2, _ := jogo.CodigoTOTP(segredo, time.UnixMilli(agoraMs.Load()))
	rVer, bVer := st.req("POST", "/api/mfa/verificar", map[string]any{
		"desafio": mLogin1["desafio"],
		"codigo":  cod2,
		"confiar": true,
	}, map[string]string{"Origin": org})
	if rVer.StatusCode != 200 {
		t.Fatalf("verificar MFA após Google: %d %s", rVer.StatusCode, bVer)
	}
	confCookie := cookiePorPrefixo(rVer, "vale_confianca_0=")
	if confCookie == "" {
		t.Fatalf("esperava cookie de navegador confiável: %v", rVer.Header.Values("Set-Cookie"))
	}

	// 4. Novo login Google com navegador confiável entra sem pedir TOTP, mas sessão nasce SEM step-up (mfa_em=0).
	agoraMs.Add(31_000)
	tkLogin2, _, _ := rodarGoogle("entrar", "", "sub-mfa-1", "mfa@gmail.com", "Luna")
	rLogin2, bLogin2 := st.req("POST", "/api/auth/social/concluir", map[string]any{"ticket": tkLogin2}, map[string]string{
		"Origin": org,
		"Cookie": confCookie,
	})
	var mLogin2 map[string]any
	_ = json.Unmarshal(bLogin2, &mLogin2)
	if rLogin2.StatusCode != 200 || mLogin2["estado"] != "entrou" {
		t.Fatalf("Google login com navegador confiável falhou: %d %s", rLogin2.StatusCode, bLogin2)
	}
	sessConf := cookiePorPrefixo(rLogin2, "vale_0=")
	hdrConf := map[string]string{"Origin": org, "Cookie": sessConf}

	// 5. Ações sensíveis de Sprint 3 exigem step-up nesta sessão (403 mfaNecessario).
	if _, stCode, b := rodarGoogle("vincular", sessConf, "sub-outro", "o@g.com", "O"); stCode != 403 || !strings.Contains(string(b), "mfaNecessario") {
		t.Fatalf("vincular Google sem step-up deveria dar 403 mfaNecessario: %d %s", stCode, b)
	}
	rEmBloq, bEmBloq := st.req("POST", "/api/conta/email/iniciar", map[string]any{"email": "luna@exemplo.com"}, hdrConf)
	if rEmBloq.StatusCode != 403 || !strings.Contains(string(bEmBloq), "mfaNecessario") {
		t.Fatalf("adicionar e-mail sem step-up deveria dar 403 mfaNecessario: %d %s", rEmBloq.StatusCode, bEmBloq)
	}

	// Confirma step-up, cadastra e confirma e-mail de recuperação e cria senha local.
	cod3, _ := jogo.CodigoTOTP(segredo, time.UnixMilli(agoraMs.Load()))
	rStep, bStep := st.req("POST", "/api/mfa/confirmar", map[string]any{"codigo": cod3}, hdrConf)
	if rStep.StatusCode != 200 {
		t.Fatalf("confirmar step-up: %d %s", rStep.StatusCode, bStep)
	}
	antesEm := envEmail.total()
	rEmOk, bEmOk := st.req("POST", "/api/conta/email/iniciar", map[string]any{"email": "luna@exemplo.com"}, hdrConf)
	if rEmOk.StatusCode != 200 {
		t.Fatalf("adicionar e-mail com step-up: %d %s", rEmOk.StatusCode, bEmOk)
	}
	msgVer := envEmail.esperarNovo(t, antesEm)
	tokVer := extrairTokenDoLink(msgVer.Texto, "#verificar=")
	rConfEm, bConfEm := st.req("POST", "/api/conta/email/confirmar", map[string]any{"token": tokVer}, map[string]string{"Origin": org})
	if rConfEm.StatusCode != 200 {
		t.Fatalf("confirmar e-mail: %d %s", rConfEm.StatusCode, bConfEm)
	}

	// 6. Recuperação de senha por e-mail revoga sessões E navegadores confiáveis, mantendo MFA ativo!
	antesRec := envEmail.total()
	rPedRec, bPedRec := st.req("POST", "/api/recuperar/pedir", map[string]any{"identificador": "luna@exemplo.com"}, map[string]string{"Origin": org})
	if rPedRec.StatusCode != 200 {
		t.Fatalf("pedir recuperação: %d %s", rPedRec.StatusCode, bPedRec)
	}
	msgRec := envEmail.esperarNovo(t, antesRec)
	tokRec := extrairTokenDoLink(msgRec.Texto, "#redefinir=")
	rRedef, bRedef := st.req("POST", "/api/recuperar/redefinir", map[string]any{
		"token":     tokRec,
		"novaSenha": "nova frase forte apos recuperacao",
	}, map[string]string{"Origin": org, "Cookie": confCookie})
	if rRedef.StatusCode != 200 {
		t.Fatalf("redefinir senha: %d %s", rRedef.StatusCode, bRedef)
	}

	// Navegador confiável antigo NÃO pode mais pular MFA no login Google após recuperação de senha!
	agoraMs.Add(31_000)
	tkLogin3, _, _ := rodarGoogle("entrar", "", "sub-mfa-1", "mfa@gmail.com", "Luna")
	rLogin3, bLogin3 := st.req("POST", "/api/auth/social/concluir", map[string]any{"ticket": tkLogin3}, map[string]string{
		"Origin": org,
		"Cookie": confCookie,
	})
	var mLogin3 map[string]any
	_ = json.Unmarshal(bLogin3, &mLogin3)
	if rLogin3.StatusCode != 200 || mLogin3["estado"] != "mfa" {
		t.Fatalf("após recuperação de senha, navegador confiável antigo não pode pular MFA: %d %s", rLogin3.StatusCode, bLogin3)
	}

	// 7. Exclusão de conta via Google com MFA ativo exige desafio MFA antes de desativar.
	tkExc, _, _ := rodarGoogle("excluir", "", "sub-mfa-1", "mfa@gmail.com", "Luna")
	rExc1, bExc1 := st.req("POST", "/api/auth/social/concluir", map[string]any{"ticket": tkExc}, map[string]string{"Origin": org})
	var mExc1 map[string]any
	_ = json.Unmarshal(bExc1, &mExc1)
	if rExc1.StatusCode != 200 || mExc1["estado"] != "mfa" || mExc1["acao"] != "excluir" || mExc1["desafio"] == "" {
		t.Fatalf("exclusão via Google com MFA deveria exigir desafio: %d %s", rExc1.StatusCode, bExc1)
	}
	contaID, okID := st.srv.banco.ContaPorNome("LunaMFA")
	if !okID || st.srv.banco.ExclusaoMarcada(contaID) {
		t.Fatal("conta não deveria ter sido marcada para exclusão antes de confirmar MFA")
	}
	cod4, _ := jogo.CodigoTOTP(segredo, time.UnixMilli(agoraMs.Load()))
	rExc2, bExc2 := st.req("POST", "/api/conta/excluir", map[string]any{
		"desafio": mExc1["desafio"],
		"codigo":  cod4,
	}, map[string]string{"Origin": org})
	if rExc2.StatusCode != 200 {
		t.Fatalf("concluir exclusão via desafio MFA: %d %s", rExc2.StatusCode, bExc2)
	}
	if !st.srv.banco.ExclusaoMarcada(contaID) {
		t.Fatal("conta deveria estar marcada para exclusão após confirmar MFA")
	}

	// 8. Fail-closed: erro de banco ao consultar MFA no login Google retorna 503 sem emitir sessão.
	agoraMs.Add(31_000)
	tkFail, _, _ := rodarGoogle("entrar", "", "sub-mfa-1", "mfa@gmail.com", "Luna")
	if _, err := st.srv.banco.DB.Exec(`DROP TABLE mfa_totp`); err != nil {
		t.Fatal(err)
	}
	rFail, bFail := st.req("POST", "/api/auth/social/concluir", map[string]any{"ticket": tkFail}, map[string]string{"Origin": org})
	if rFail.StatusCode != http.StatusServiceUnavailable || cookiePorPrefixo(rFail, "vale_0=") != "" {
		t.Fatalf("falha de banco no login Google deveria dar 503 sem sessão: %d %s", rFail.StatusCode, bFail)
	}
}
