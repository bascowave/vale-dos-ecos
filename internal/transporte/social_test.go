package transporte

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func novoServidorTesteComGoogle(t *testing.T) (*servidorTeste, *provedorOIDCFake, *int64) {
	t.Helper()
	fake := novoProvedorOIDCFake(t)
	agoraMs := time.Now().UnixMilli()
	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: agoraMs, Sorte: jogo.CriarSorteio(1)})
	povo := jogo.NewMoradores(mundo, banco, 0)

	var srv *Servidor
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		srv.handler(w, r)
	}))
	t.Cleanup(ts.Close)

	srv = NewServidor(mundo, banco, povo, Config{
		Host:       "127.0.0.1",
		Porta:      0,
		URLPublica: ts.URL,
		Google:     fake.config(func() time.Time { return time.UnixMilli(agoraMs) }),
	})
	srv.social.agora = func() int64 { return agoraMs }
	t.Cleanup(func() {
		srv.Parar()
		srv.rede.Fechar()
		banco.Fechar()
	})

	ts.Client().CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	st := &servidorTeste{t: t, srv: srv, http: ts}
	return st, fake, &agoraMs
}

func TestSugerirNomePersonagem(t *testing.T) {
	casos := []struct {
		nome, email, quer string
	}{
		{"João Pedro", "jp@gmail.com", "Joao"},
		{"Érica_99", "erica@gmail.com", "Erica_99"},
		{"12", "marina.costa@gmail.com", "marinacosta"},
		{"", "99@gmail.com", ""},
	}
	for _, c := range casos {
		if got := SugerirNomePersonagem(c.nome, c.email); got != c.quer {
			t.Errorf("SugerirNomePersonagem(%q, %q) = %q, queria %q", c.nome, c.email, got, c.quer)
		}
	}
}

func TestGoogleOIDCFluxoCompletoCadastroLoginVinculoEExclusao(t *testing.T) {
	st, fake, agoraMs := novoServidorTesteComGoogle(t)
	org := st.http.URL

	// 1. Descoberta de provedores.
	resp, raw := st.req("GET", "/api/auth/provedores", nil, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("provedores: %d %s", resp.StatusCode, raw)
	}
	var prov map[string]bool
	_ = json.Unmarshal(raw, &prov)
	if !prov["google"] {
		t.Fatalf("google deveria estar ativo: %v", prov)
	}

	executarGoogle := func(acao string, extraBody map[string]any, cookieSess, sub, email, nome string) (string, string) {
		t.Helper()
		corpo := map[string]any{"provedor": "google", "acao": acao}
		for k, v := range extraBody {
			corpo[k] = v
		}
		hdr := map[string]string{"Origin": org}
		if cookieSess != "" {
			hdr["Cookie"] = cookieSess
		}
		rIni, bIni := st.req("POST", "/api/auth/social/iniciar", corpo, hdr)
		if rIni.StatusCode != 200 {
			t.Fatalf("iniciar %s: %d %s", acao, rIni.StatusCode, bIni)
		}
		var mIni map[string]string
		_ = json.Unmarshal(bIni, &mIni)
		oidcCookie := strings.SplitN(rIni.Header.Get("Set-Cookie"), ";", 2)[0]
		if !strings.Contains(rIni.Header.Get("Set-Cookie"), "SameSite=Lax") {
			t.Fatalf("cookie OIDC deveria ser SameSite=Lax: %s", rIni.Header.Get("Set-Cookie"))
		}
		uAuth, err := url.Parse(mIni["url"])
		if err != nil {
			t.Fatal(err)
		}
		qAuth := uAuth.Query()
		state := qAuth.Get("state")
		nonce := qAuth.Get("nonce")
		challenge := qAuth.Get("code_challenge")

		fake.mu.Lock()
		fake.proximo = func(code, verifier, redirectURI string) (string, int) {
			if code != "code-ok" || jogo.DesafioPKCE(verifier) != challenge || redirectURI != org+"/auth/google/callback" {
				return "", 400
			}
			return fake.assinarRS256("rsa-1", map[string]any{
				"iss":            "https://accounts.google.com",
				"sub":            sub,
				"aud":            "client-vale-123",
				"iat":            (*agoraMs)/1000 - 5,
				"exp":            (*agoraMs)/1000 + 300,
				"nonce":          nonce,
				"email":          email,
				"email_verified": true,
				"name":           nome,
			}), 200
		}
		fake.mu.Unlock()

		// Callback SEM cookie OIDC deve ser recusado (proteção Login CSRF).
		rCSRF, _ := st.req("GET", "/auth/google/callback?code=code-ok&state=inexistente", nil, nil)
		if rCSRF.StatusCode != 303 || !strings.Contains(rCSRF.Header.Get("Location"), "#social_erro=sessao") {
			t.Fatalf("esperava 303 erro sessao sem cookie: %d %s", rCSRF.StatusCode, rCSRF.Header.Get("Location"))
		}

		// Callback legítimo com cookie SameSite=Lax -> 303 See Other com ticket no fragmento.
		rCB, _ := st.req("GET", "/auth/google/callback?code=code-ok&state="+url.QueryEscape(state), nil, map[string]string{"Cookie": oidcCookie})
		if rCB.StatusCode != 303 {
			t.Fatalf("callback %s: %d loc=%s", acao, rCB.StatusCode, rCB.Header.Get("Location"))
		}
		loc := rCB.Header.Get("Location")
		if rCB.Header.Get("Referrer-Policy") != "no-referrer" || !strings.Contains(rCB.Header.Get("Set-Cookie"), "Max-Age=0") {
			t.Fatalf("headers do callback incorretos: ref=%q sc=%q", rCB.Header.Get("Referrer-Policy"), rCB.Header.Get("Set-Cookie"))
		}
		idx := strings.Index(loc, "#social=")
		if idx < 0 {
			t.Fatalf("esperava #social= no redirect: %s", loc)
		}
		return loc[idx+len("#social="):], loc
	}

	// 2. Primeiro acesso via Google -> retorna token de cadastro + sugestão de nome.
	ticket1, _ := executarGoogle("entrar", nil, "", "sub-joao-1", "joao@gmail.com", "João Silva")
	rConc, bConc := st.req("POST", "/api/auth/social/concluir", map[string]any{"ticket": ticket1}, map[string]string{"Origin": org})
	if rConc.StatusCode != 200 {
		t.Fatalf("concluir primeiro acesso: %d %s", rConc.StatusCode, bConc)
	}
	var mConc map[string]any
	_ = json.Unmarshal(bConc, &mConc)
	if mConc["estado"] != "cadastro" || mConc["nomeSugerido"] != "Joao" || mConc["email"] != "joao@gmail.com" {
		t.Fatalf("resposta primeiro acesso inesperada: %v", mConc)
	}
	cadTok := mConc["cadastro"].(string)

	// Reuso do ticket de 60 s é recusado (410).
	if rDup, _ := st.req("POST", "/api/auth/social/concluir", map[string]any{"ticket": ticket1}, map[string]string{"Origin": org}); rDup.StatusCode != 410 {
		t.Fatalf("reuso de ticket deveria dar 410, deu %d", rDup.StatusCode)
	}

	// Conta tradicional existente ocupa "Joao" para testar que 409 NÃO queima o token de cadastro.
	if _, _, err := st.srv.banco.CriarConta("Joao", "frase tradicional segura"); err != nil {
		t.Fatal(err)
	}
	if rConf, _ := st.req("POST", "/api/auth/social/completar", map[string]any{"cadastro": cadTok, "nome": "Joao", "cookie": true}, map[string]string{"Origin": org}); rConf.StatusCode != 409 {
		t.Fatalf("nome já usado deveria dar 409, deu %d", rConf.StatusCode)
	}

	// Escolhe outro nome e conclui o cadastro social recebendo cookie SameSite=Strict.
	rComp, bComp := st.req("POST", "/api/auth/social/completar", map[string]any{"cadastro": cadTok, "nome": "JoaoVale", "cookie": true}, map[string]string{"Origin": org})
	if rComp.StatusCode != 200 {
		t.Fatalf("completar cadastro social: %d %s", rComp.StatusCode, bComp)
	}
	scSess := rComp.Header.Get("Set-Cookie")
	if !strings.Contains(scSess, "SameSite=Strict") {
		t.Fatalf("cookie da sessão deve continuar SameSite=Strict: %s", scSess)
	}
	cookieJoao := strings.SplitN(scSess, ";", 2)[0]

	// GET /api/conta/acesso mostra sem senha e com Google conectado.
	rAc, bAc := st.req("GET", "/api/conta/acesso", nil, map[string]string{"Cookie": cookieJoao})
	if rAc.StatusCode != 200 {
		t.Fatalf("conta/acesso: %d %s", rAc.StatusCode, bAc)
	}
	var mAc map[string]any
	_ = json.Unmarshal(bAc, &mAc)
	if mAc["temSenha"] != false {
		t.Fatalf("conta social nova deveria ter temSenha=false: %v", mAc)
	}

	// Desvincular sem senha é bloqueado (anti-lockout).
	if rDesv, _ := st.req("POST", "/api/auth/social/desvincular", map[string]any{"provedor": "google"}, map[string]string{"Origin": org, "Cookie": cookieJoao}); rDesv.StatusCode != 400 {
		t.Fatalf("desvincular único método deveria dar 400, deu %d", rDesv.StatusCode)
	}

	// 3. Exclusão de conta sem senha via reautenticação Google na página pública /excluir-conta.
	ticketEx, locEx := executarGoogle("excluir", map[string]any{"origem": "excluir"}, "", "sub-joao-1", "joao@gmail.com", "João Silva")
	if !strings.HasPrefix(locEx, "/excluir-conta#social=") {
		t.Fatalf("redirect de exclusão inesperado: %s", locEx)
	}
	rEx, bEx := st.req("POST", "/api/auth/social/concluir", map[string]any{"ticket": ticketEx}, map[string]string{"Origin": org, "Cookie": cookieJoao})
	if rEx.StatusCode != 200 {
		t.Fatalf("excluir com Google: %d %s", rEx.StatusCode, bEx)
	}
	var mEx map[string]any
	_ = json.Unmarshal(bEx, &mEx)
	if mEx["estado"] != "excluido" || mEx["nome"] != "JoaoVale" {
		t.Fatalf("resposta exclusão inesperada: %v", mEx)
	}

	// 4. Entrar novamente com Google cancela a exclusão pendente (voltou: true).
	ticketVolta, _ := executarGoogle("entrar", nil, "", "sub-joao-1", "joao@gmail.com", "João Silva")
	rVolta, bVolta := st.req("POST", "/api/auth/social/concluir", map[string]any{"ticket": ticketVolta}, map[string]string{"Origin": org})
	if rVolta.StatusCode != 200 {
		t.Fatalf("entrar novamente com Google: %d %s", rVolta.StatusCode, bVolta)
	}
	var mVolta map[string]any
	_ = json.Unmarshal(bVolta, &mVolta)
	if mVolta["estado"] != "entrou" || mVolta["nome"] != "JoaoVale" || mVolta["voltou"] != true {
		t.Fatalf("esperava voltou=true ao reentrar com Google: %v", mVolta)
	}

	// 5. Ticket vencido (> 60 s) é recusado com 410.
	ticketExp, _ := executarGoogle("entrar", nil, "", "sub-joao-1", "joao@gmail.com", "João Silva")
	*agoraMs += prazoTicketSocial + 1000
	if rExp, _ := st.req("POST", "/api/auth/social/concluir", map[string]any{"ticket": ticketExp}, map[string]string{"Origin": org}); rExp.StatusCode != 410 {
		t.Fatalf("ticket expirado deveria dar 410, deu %d", rExp.StatusCode)
	}

	// 6. Vincular Google a conta tradicional existente exige senhaAtual + bloqueio de session swap.
	rTrad, _ := st.req("POST", "/api/entrar", map[string]any{"nome": "Joao", "senha": "frase tradicional segura", "cookie": true}, map[string]string{"Origin": org})
	cookieTrad := strings.SplitN(rTrad.Header.Get("Set-Cookie"), ";", 2)[0]

	if rSemSenha, _ := st.req("POST", "/api/auth/social/iniciar", map[string]any{"provedor": "google", "acao": "vincular"}, map[string]string{"Origin": org, "Cookie": cookieTrad}); rSemSenha.StatusCode != 400 {
		t.Fatalf("vincular sem senhaAtual em conta com senha deveria dar 400, deu %d", rSemSenha.StatusCode)
	}
	if rSenhaErr, _ := st.req("POST", "/api/auth/social/iniciar", map[string]any{"provedor": "google", "acao": "vincular", "senhaAtual": "errada errada"}, map[string]string{"Origin": org, "Cookie": cookieTrad}); rSenhaErr.StatusCode != 401 {
		t.Fatalf("vincular com senhaAtual errada deveria dar 401, deu %d", rSenhaErr.StatusCode)
	}
	ticketVinc, _ := executarGoogle("vincular", map[string]any{"senhaAtual": "frase tradicional segura"}, cookieTrad, "sub-trad-99", "trad@gmail.com", "Joao Trad")
	// Sem sessão (ou com outra sessão) não pode concluir o vínculo.
	if rSwap, _ := st.req("POST", "/api/auth/social/concluir", map[string]any{"ticket": ticketVinc}, map[string]string{"Origin": org}); rSwap.StatusCode != 401 {
		t.Fatalf("vincular sem sessão deveria dar 401, deu %d", rSwap.StatusCode)
	}
	ticketVinc2, _ := executarGoogle("vincular", map[string]any{"senhaAtual": "frase tradicional segura"}, cookieTrad, "sub-trad-99", "trad@gmail.com", "Joao Trad")
	rVOk, bVOk := st.req("POST", "/api/auth/social/concluir", map[string]any{"ticket": ticketVinc2}, map[string]string{"Origin": org, "Cookie": cookieTrad})
	if rVOk.StatusCode != 200 {
		t.Fatalf("vincular Google: %d %s", rVOk.StatusCode, bVOk)
	}
	// Desvincular de conta com senha exige senhaAtual.
	if rSemS, _ := st.req("POST", "/api/auth/social/desvincular", map[string]any{"provedor": "google"}, map[string]string{"Origin": org, "Cookie": cookieTrad}); rSemS.StatusCode != 400 {
		t.Fatalf("desvincular sem senhaAtual deveria dar 400, deu %d", rSemS.StatusCode)
	}
	if rOkDesv, _ := st.req("POST", "/api/auth/social/desvincular", map[string]any{"provedor": "google", "senhaAtual": "frase tradicional segura"}, map[string]string{"Origin": org, "Cookie": cookieTrad}); rOkDesv.StatusCode != 200 {
		t.Fatalf("desvincular com senhaAtual falhou: %d", rOkDesv.StatusCode)
	}

	// 7. Conta social (sem senha local) cria sua primeira senha via /api/conta/senha sem senhaAtual.
	cookieJoaoNovo := strings.SplitN(rVolta.Header.Get("Set-Cookie"), ";", 2)[0]
	rCriaSenha, bCriaSenha := st.req("POST", "/api/conta/senha", map[string]any{
		"novaSenha": "primeira senha local 2026",
	}, map[string]string{"Origin": org, "Cookie": cookieJoaoNovo})
	if rCriaSenha.StatusCode != 200 {
		t.Fatalf("criar primeira senha em conta social: %d %s", rCriaSenha.StatusCode, bCriaSenha)
	}
	var mCriaSenha map[string]any
	_ = json.Unmarshal(bCriaSenha, &mCriaSenha)
	if mCriaSenha["criada"] != true {
		t.Fatalf("esperava criada=true: %v", mCriaSenha)
	}
	// Agora entra normalmente com nome e senha!
	if rEntS, _ := st.req("POST", "/api/entrar", map[string]any{"nome": "JoaoVale", "senha": "primeira senha local 2026"}, map[string]string{"Origin": org}); rEntS.StatusCode != 200 {
		t.Fatalf("login com primeira senha criada falhou: %d", rEntS.StatusCode)
	}

	// 8. OAuth 2.1 /autorizar com Google no modo outro=true (emite token temporário sem Set-Cookie).
	rReg, bReg := st.req("POST", "/oauth/registrar", map[string]any{
		"client_name":   "Agente Social",
		"redirect_uris": []string{"http://127.0.0.1:9999/cb"},
	}, nil)
	if rReg.StatusCode != 201 {
		t.Fatalf("registrar oauth: %d %s", rReg.StatusCode, bReg)
	}
	var mReg map[string]any
	_ = json.Unmarshal(bReg, &mReg)
	cid := mReg["client_id"].(string)
	rAut, _ := st.req("GET", "/oauth/autorizar?client_id="+url.QueryEscape(cid)+"&redirect_uri="+url.QueryEscape("http://127.0.0.1:9999/cb")+"&response_type=code&code_challenge="+jogo.DesafioPKCE("verificador-de-teste-com-mais-de-43-caracteres-12345")+"&code_challenge_method=S256", nil, nil)
	if rAut.StatusCode != 302 {
		t.Fatalf("oauth autorizar: %d", rAut.StatusCode)
	}
	locAut := rAut.Header.Get("Location")
	pedidoID := strings.TrimPrefix(locAut, "/autorizar?pedido=")

	ticketAut, locAutRet := executarGoogle("autorizar", map[string]any{"pedido": pedidoID, "outro": true}, "", "sub-joao-1", "joao@gmail.com", "João Silva")
	if !strings.HasPrefix(locAutRet, "/autorizar?pedido="+pedidoID+"#social=") {
		t.Fatalf("redirect de /autorizar inesperado: %s", locAutRet)
	}
	rConcAut, bConcAut := st.req("POST", "/api/auth/social/concluir", map[string]any{"ticket": ticketAut}, map[string]string{"Origin": org})
	if rConcAut.StatusCode != 200 || rConcAut.Header.Get("Set-Cookie") != "" {
		t.Fatalf("autorizar outro=true não deveria gravar cookie: %d sc=%q body=%s", rConcAut.StatusCode, rConcAut.Header.Get("Set-Cookie"), bConcAut)
	}
	var mConcAut map[string]any
	_ = json.Unmarshal(bConcAut, &mConcAut)
	if tokTmp, _ := mConcAut["token"].(string); tokTmp == "" {
		t.Fatalf("esperava token temporário em outro=true: %v", mConcAut)
	}
}

func TestExclusaoSemSenhaFallbackQuandoGoogleDesligado(t *testing.T) {
	st := novoServidorTeste(t)
	org := st.http.URL
	id, ok, err := st.srv.banco.CadastrarSocial("SemSenha", "google", "sub-off", "off@gmail.com")
	if err != nil || !ok {
		t.Fatalf("CadastrarSocial: ok=%v err=%v", ok, err)
	}
	tok, err := st.srv.banco.CriarSessao(id)
	if err != nil {
		t.Fatal(err)
	}

	// Nome errado falha.
	if resp, _ := st.jsonReq("POST", "/api/conta/excluir", map[string]any{"nome": "Outro", "confirmarNome": true}, tok); resp.StatusCode != 400 {
		t.Fatalf("nome errado deveria dar 400, deu %d", resp.StatusCode)
	}
	// Sem sessão falha.
	if resp, _ := st.req("POST", "/api/conta/excluir", map[string]any{"nome": "SemSenha", "confirmarNome": true}, map[string]string{"Origin": org}); resp.StatusCode != 401 {
		t.Fatalf("sem sessão deveria dar 401, deu %d", resp.StatusCode)
	}
	// Com sessão e nome exato funciona quando Google está desligado.
	resp, m := st.jsonReq("POST", "/api/conta/excluir", map[string]any{"nome": "SemSenha", "confirmarNome": true}, tok)
	if resp.StatusCode != 200 || m["ok"] != true {
		t.Fatalf("exclusão fallback sem senha falhou: %d %v", resp.StatusCode, m)
	}
	// Conta com senha NÃO pode usar confirmarNome sem senha.
	idCom, _, _ := st.srv.banco.CriarConta("ComSenha", "frase segura local")
	tokCom, _ := st.srv.banco.CriarSessao(idCom)
	if resp, _ := st.jsonReq("POST", "/api/conta/excluir", map[string]any{"nome": "ComSenha", "confirmarNome": true}, tokCom); resp.StatusCode != 400 {
		t.Fatalf("conta com senha não deveria poder excluir só com confirmarNome: %d", resp.StatusCode)
	}
}
