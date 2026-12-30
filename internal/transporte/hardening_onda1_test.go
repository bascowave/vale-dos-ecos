package transporte

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type enviadorLento struct {
	mu       sync.Mutex
	atraso   time.Duration
	enviados []MensagemEmail
}

func (e *enviadorLento) Enviar(_ context.Context, msg MensagemEmail) error {
	if e.atraso > 0 {
		time.Sleep(e.atraso)
	}
	e.mu.Lock()
	e.enviados = append(e.enviados, msg)
	e.mu.Unlock()
	return nil
}

func (e *enviadorLento) esperar(t *testing.T, qtd int) MensagemEmail {
	t.Helper()
	prazo := time.Now().Add(3 * time.Second)
	for time.Now().Before(prazo) {
		e.mu.Lock()
		if len(e.enviados) >= qtd {
			m := e.enviados[len(e.enviados)-1]
			e.mu.Unlock()
			return m
		}
		e.mu.Unlock()
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timeout aguardando %d e-mails assíncronos", qtd)
	return MensagemEmail{}
}

// emitirTokenOAuthTeste executa o fluxo PKCE completo e retorna access_token, refresh_token e client_id.
func emitirTokenOAuthTeste(t *testing.T, st *servidorTeste, sessToken, escopos string) (access, refresh, clientID string) {
	t.Helper()
	redirect := "https://cliente.exemplo.com/cb"
	rReg, mReg := st.jsonReq("POST", "/oauth/registrar", map[string]any{
		"client_name":   "Cliente Hardening",
		"redirect_uris": []string{redirect},
	}, "")
	if rReg.StatusCode != 201 {
		t.Fatalf("oauth/registrar: %d %v", rReg.StatusCode, mReg)
	}
	clientID = mReg["client_id"].(string)

	verifier := strings.Repeat("h", 43)
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])

	q := url.Values{
		"client_id":             {clientID},
		"redirect_uri":          {redirect},
		"response_type":         {"code"},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
		"scope":                 {escopos},
		"state":                 {"st-hardening"},
	}
	cli := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	rAut, err := cli.Get(st.http.URL + "/oauth/autorizar?" + q.Encode())
	if err != nil {
		t.Fatal(err)
	}
	rAut.Body.Close()
	if rAut.StatusCode != http.StatusFound {
		t.Fatalf("oauth/autorizar: status=%d loc=%s", rAut.StatusCode, rAut.Header.Get("Location"))
	}
	uLoc, _ := url.Parse(rAut.Header.Get("Location"))
	pedido := uLoc.Query().Get("pedido")

	rCons, mCons := st.jsonReq("POST", "/api/oauth/consentir", map[string]any{
		"pedido":  pedido,
		"sim":     true,
		"escopos": strings.Fields(escopos),
	}, sessToken)
	if rCons.StatusCode != 200 {
		t.Fatalf("oauth/consentir: %d %v", rCons.StatusCode, mCons)
	}
	uCB, _ := url.Parse(mCons["ir"].(string))
	code := uCB.Query().Get("code")
	if code == "" {
		t.Fatalf("code vazio em %v", mCons)
	}

	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {redirect},
		"client_id":     {clientID},
		"code_verifier": {verifier},
	}
	reqTok, _ := http.NewRequest("POST", st.http.URL+"/oauth/token", strings.NewReader(form.Encode()))
	reqTok.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	respTok, err := cli.Do(reqTok)
	if err != nil {
		t.Fatal(err)
	}
	defer respTok.Body.Close()
	raw, _ := io.ReadAll(respTok.Body)
	var mTok map[string]any
	_ = json.Unmarshal(raw, &mTok)
	if respTok.StatusCode != 200 {
		t.Fatalf("oauth/token: %d %s", respTok.StatusCode, raw)
	}
	return mTok["access_token"].(string), mTok["refresh_token"].(string), clientID
}

func novoServidorTesteOAuth(t *testing.T, agoraFn func() int64) *servidorTeste {
	t.Helper()
	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{
		Agora:      time.Now().UnixMilli(),
		Sorte:      jogo.CriarSorteio(13),
		Conquistas: jogo.FaseMostrar,
		Eventos:    true,
		Masmorras:  true,
	})
	povo := jogo.NewMoradores(mundo, banco, 0)
	srv := NewServidor(mundo, banco, povo, Config{
		Host:               "127.0.0.1",
		Porta:              0,
		LimiteContas:       100,
		LimiteCadastroHora: 100,
		LimiteCadastroDia:  500,
		URLPublica:         "https://vale.exemplo.com",
		OAuthHosts:         []string{"cliente.exemplo.com"},
		Agora:              agoraFn,
	})
	h := httptest.NewServer(http.HandlerFunc(srv.handler))
	t.Cleanup(func() {
		h.Close()
		srv.Parar()
		srv.rede.Fechar()
		mundo.Fechar()
		_ = banco.Fechar()
	})
	return &servidorTeste{t: t, srv: srv, http: h}
}

func mcpRaw(h *httptest.Server, bearer, method string, params any) (int, map[string]any, error) {
	body, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  method,
		"params":  params,
	})
	req, _ := http.NewRequest("POST", h.URL+"/mcp", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	return resp.StatusCode, out, nil
}

// O1-1: /api/auth/social/concluir revalida step-up se MFA foi ativado ou expirou entre iniciar e concluir.
func TestHardeningO1_SocialVincularRevalidaStepUpEmConcluir(t *testing.T) {
	st, prov, _, agoraMs := novoServidorTesteSocialEMFA(t)
	org := st.http.URL

	// Conta sem senha local (criada via Apple), sem MFA no momento do iniciar.
	conta, ok, err := st.srv.banco.CadastrarSocial("StepUpVinc", "apple", "sub-step-apple", "step@ex.com")
	if err != nil || !ok {
		t.Fatalf("CadastrarSocial: ok=%v err=%v", ok, err)
	}
	sessTok, err := st.srv.banco.CriarSessao(conta)
	if err != nil {
		t.Fatal(err)
	}
	hdr := map[string]string{"Origin": org, "Authorization": "Bearer " + sessTok}

	// Inicia vínculo Google enquanto MFA ainda não está ativo.
	rIni, bIni := st.req("POST", "/api/auth/social/iniciar", map[string]any{"provedor": "google", "acao": "vincular"}, hdr)
	if rIni.StatusCode != 200 {
		t.Fatalf("social/iniciar: %d %s", rIni.StatusCode, bIni)
	}
	var mIni map[string]string
	_ = json.Unmarshal(bIni, &mIni)
	uAuth, _ := url.Parse(mIni["url"])
	qAuth := uAuth.Query()
	oidcCookie := cookiePorPrefixo(rIni, "vale_oidc_")
	nonce := qAuth.Get("nonce")
	challenge := qAuth.Get("code_challenge")
	prov.mu.Lock()
	prov.proximo = func(code, verifier, redirectURI string) (string, int) {
		if code != "ok" || jogo.DesafioPKCE(verifier) != challenge || redirectURI != org+"/auth/google/callback" {
			return "", 400
		}
		return prov.assinarRS256("rsa-1", map[string]any{
			"iss":            "https://accounts.google.com",
			"sub":            "sub-step-google",
			"aud":            "client-vale-123",
			"iat":            agoraMs.Load()/1000 - 5,
			"exp":            agoraMs.Load()/1000 + 600,
			"nonce":          nonce,
			"email":          "step@gmail.com",
			"email_verified": true,
			"name":           "Step",
		}), 200
	}
	prov.mu.Unlock()

	reqCB, _ := http.NewRequest("GET", org+"/auth/google/callback?code=ok&state="+qAuth.Get("state"), nil)
	reqCB.Header.Set("Cookie", oidcCookie)
	cli := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	respCB, err := cli.Do(reqCB)
	if err != nil {
		t.Fatal(err)
	}
	respCB.Body.Close()
	loc := respCB.Header.Get("Location")
	idx := strings.Index(loc, "#social=")
	if idx < 0 {
		t.Fatalf("esperava #social= em %s", loc)
	}
	ticket := loc[idx+len("#social="):]

	// Ativa MFA na conta ANTES de concluir o ticket de vínculo (sessão tem mfa_em=0!).
	cad, err := st.srv.banco.IniciarCadastroMFA(conta, "StepUpVinc", "ValeDosEcos", st.srv.cofreMFA)
	if err != nil {
		t.Fatal(err)
	}
	cod, _ := jogo.CodigoTOTP(cad.Segredo, time.UnixMilli(agoraMs.Load()))
	if _, err := st.srv.banco.ConfirmarCadastroMFA(conta, cod, st.srv.cofreMFA, time.UnixMilli(agoraMs.Load())); err != nil {
		t.Fatal(err)
	}

	// /api/auth/social/concluir deve barrar com 403 mfaNecessario!
	rConc, bConc := st.req("POST", "/api/auth/social/concluir", map[string]any{"ticket": ticket}, hdr)
	if rConc.StatusCode != 403 || !strings.Contains(string(bConc), "mfaNecessario") {
		t.Fatalf("esperava 403 mfaNecessario em social/concluir sem step-up, obtido %d %s", rConc.StatusCode, bConc)
	}
}

// O1-3a: OAuth vale:jogar não lista nem executa moderar; vale:moderar libera só para quem tem cargo e sem exclusão marcada.
func TestHardeningO1_OAuthEscopoModerar(t *testing.T) {
	st := novoServidorTesteOAuth(t, nil)

	idMod, ok, err := st.srv.banco.CadastrarSocial("ModOAuth", "google", "sub-mod-oauth", "mod@ex.com")
	if err != nil || !ok {
		t.Fatal(err)
	}
	idComum, ok, err := st.srv.banco.CadastrarSocial("ComumOAuth", "google", "sub-comum-oauth", "comum@ex.com")
	if err != nil || !ok {
		t.Fatal(err)
	}
	st.srv.mundo.Travar()
	st.srv.mundo.Moderacao, _ = jogo.NewModeracao(st.srv.mundo, []string{"ModOAuth"})
	st.srv.mundo.Destravar()

	sessMod, _ := st.srv.banco.CriarSessao(idMod)
	sessComum, _ := st.srv.banco.CriarSessao(idComum)

	// 1) Moderador com token OAuth apenas vale:ler vale:jogar NÃO vê nem executa moderar.
	tokJogar, _, _ := emitirTokenOAuthTeste(t, st, sessMod, "vale:ler vale:jogar")
	codeList, outList, err := mcpRaw(st.http, tokJogar, "tools/list", map[string]any{})
	if err != nil || codeList != 200 {
		t.Fatalf("tools/list jogar: %d %v", codeList, err)
	}
	rawList, _ := json.Marshal(outList)
	if strings.Contains(string(rawList), `"name":"moderar"`) {
		t.Fatalf("tools/list com vale:jogar não deveria expor moderar: %s", rawList)
	}
	codeCall, outCall, _ := mcpRaw(st.http, tokJogar, "tools/call", map[string]any{
		"name": "moderar", "arguments": map[string]any{},
	})
	resCall, _ := outCall["result"].(map[string]any)
	rawCall, _ := json.Marshal(resCall)
	if codeCall != 200 || resCall["isError"] != true || !strings.Contains(string(rawCall), `scope=\"vale:ler vale:jogar vale:moderar`) {
		t.Fatalf("moderar com vale:jogar deveria falhar por escopo: %d %s", codeCall, rawCall)
	}

	// 2) Moderador com escopo vale:moderar vê e executa moderar normalmente.
	tokMod, _, _ := emitirTokenOAuthTeste(t, st, sessMod, "vale:ler vale:moderar")
	_, outListMod, _ := mcpRaw(st.http, tokMod, "tools/list", map[string]any{})
	rawListMod, _ := json.Marshal(outListMod)
	if !strings.Contains(string(rawListMod), `"name":"moderar"`) {
		t.Fatalf("tools/list com vale:moderar deveria expor moderar: %s", rawListMod)
	}
	_, outModOk, _ := mcpRaw(st.http, tokMod, "tools/call", map[string]any{
		"name": "moderar", "arguments": map[string]any{},
	})
	resModOk, _ := outModOk["result"].(map[string]any)
	if resModOk["isError"] == true {
		t.Fatalf("moderar com vale:moderar deveria ter sucesso: %v", resModOk)
	}

	// 3) Jogador comum mesmo com escopo vale:moderar continua barrado pelo cargo.
	tokComum, _, _ := emitirTokenOAuthTeste(t, st, sessComum, "vale:ler vale:moderar")
	_, outComum, _ := mcpRaw(st.http, tokComum, "tools/call", map[string]any{
		"name": "moderar", "arguments": map[string]any{},
	})
	resComum, _ := outComum["result"].(map[string]any)
	if resComum["isError"] != true {
		t.Fatalf("jogador comum não deveria moderar mesmo com vale:moderar: %v", resComum)
	}

	// 4) Moderador com exclusão marcada não pode moderar.
	if _, err := st.srv.banco.AgendarExclusao(idMod, time.Now().UnixMilli()+86400_000); err != nil {
		t.Fatal(err)
	}
	// Usa nova chave/token após AgendarExclusao? Não — para testar a recusa explícita no handler moderar
	// mesmo antes de a sessão/token expirar, marcamos apagar_em diretamente via AgendarExclusao (que também revoga),
	// então reemitimos token OAuth via banco apenas para validar a barreira direta de ExclusaoMarcada no moderar.
	agora := time.Now().UnixMilli()
	_ = st.srv.banco.CriarClienteOAuth("cli-mod-exc", "App Exc", []string{"https://cliente.exemplo.com/cb"}, agora)
	autExc, err := st.srv.banco.CriarAutorizacao(idMod, "cli-mod-exc", "vale:ler vale:moderar", "https://vale.exemplo.com/mcp", agora)
	if err != nil {
		t.Fatal(err)
	}
	tokModExc := "vat_mod_exclusao_marcada_123456"
	if err := st.srv.banco.GuardarTokenOAuth(tokModExc, "acesso", autExc, "vale:ler vale:moderar", agora+3600_000); err != nil {
		t.Fatal(err)
	}
	codeModExc, outModExc, _ := mcpRaw(st.http, tokModExc, "tools/call", map[string]any{
		"name": "moderar", "arguments": map[string]any{},
	})
	if codeModExc == 200 {
		resModExc, _ := outModExc["result"].(map[string]any)
		if resModExc["isError"] != true {
			t.Fatalf("moderador com exclusão marcada não deveria moderar: %v", resModExc)
		}
	}
}

// O1-3b: Token OAuth somente leitura (vale:ler) nunca materializa conta offline nem altera AgenteEm.
func TestHardeningO1_OAuthSomenteLeituraNaoAtivaOffline(t *testing.T) {
	st := novoServidorTesteOAuth(t, nil)

	conta, ok, err := st.srv.banco.CadastrarSocial("OfflineRO", "google", "sub-off-ro", "ro@ex.com")
	if err != nil || !ok {
		t.Fatal(err)
	}
	sess, _ := st.srv.banco.CriarSessao(conta)
	tokLer, _, _ := emitirTokenOAuthTeste(t, st, sess, "vale:ler")

	ferramentasLeitura := []struct {
		nome string
		args map[string]any
	}{
		{"observar", map[string]any{}},
		{"guia", map[string]any{"tema": "geral"}},
		{"objetivos", map[string]any{}},
		{"conferir_plano", map[string]any{"passos": []any{map[string]any{"acao": "coletar", "alvo": "madeira", "quantidade": 5}}}},
		{"grupo", map[string]any{"operacao": "ver"}},
		{"contratos", map[string]any{"operacao": "ver"}},
		{"grimorio", map[string]any{"operacao": "listar"}},
		{"conquistas", map[string]any{}},
		{"eventos", map[string]any{}},
		{"mercado", map[string]any{"operacao": "minhas"}},
		{"aguardar", map[string]any{"segundos": 1}},
	}
	for _, f := range ferramentasLeitura {
		code, out, err := mcpRaw(st.http, tokLer, "tools/call", map[string]any{
			"name": f.nome, "arguments": f.args,
		})
		if err != nil || code != 200 {
			t.Fatalf("%s com vale:ler falhou HTTP: code=%d err=%v", f.nome, code, err)
		}
		res, _ := out["result"].(map[string]any)
		if res["isError"] == true {
			t.Fatalf("%s com vale:ler retornou isError=true: %v", f.nome, res)
		}
		st.srv.mundo.Travar()
		estaOnline := st.srv.mundo.Jogadores[conta] != nil
		st.srv.mundo.Destravar()
		if estaOnline {
			t.Fatalf("ferramenta de leitura %s materializou conta offline em mundo.Jogadores!", f.nome)
		}
	}

	// Quando online, vale:ler não deve tocar em AgenteEm.
	st.srv.mundo.Travar()
	p := st.srv.mundo.Entrar(conta)
	p.AgenteEm = 0
	st.srv.mundo.Destravar()
	_, _, _ = mcpRaw(st.http, tokLer, "tools/call", map[string]any{"name": "observar", "arguments": map[string]any{}})
	st.srv.mundo.Travar()
	agenteEm := p.AgenteEm
	st.srv.mundo.Destravar()
	if agenteEm != 0 {
		t.Fatalf("observar com vale:ler alterou AgenteEm para %d", agenteEm)
	}
}

// O1-3c: aguardar na fase 2 acorda imediatamente e retorna 401 quando chave eco_, OAuth ou conta é revogada/excluída.
func TestHardeningO1_AguardarRevalidaEAcordaNaRevogacaoEExclusao(t *testing.T) {
	casos := []struct {
		nome   string
		acao   func(t *testing.T, st *servidorTeste, conta int64, sess, chave, tokOAuth, clientID string)
		usarOA bool
	}{
		{
			nome: "revogar_chave_eco",
			acao: func(t *testing.T, st *servidorTeste, _ int64, sess, _, _, _ string) {
				resp, _ := st.jsonReq("POST", "/api/chave/revogar", map[string]any{}, sess)
				if resp.StatusCode != 200 {
					t.Fatalf("revogar chave: %d", resp.StatusCode)
				}
			},
		},
		{
			nome:   "revogar_oauth",
			usarOA: true,
			acao: func(t *testing.T, st *servidorTeste, _ int64, _, _, tokOAuth, clientID string) {
				form := url.Values{"token": {tokOAuth}, "client_id": {clientID}}
				req, _ := http.NewRequest("POST", st.http.URL+"/oauth/revogar", strings.NewReader(form.Encode()))
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				resp, err := http.DefaultClient.Do(req)
				if err != nil || resp.StatusCode != 200 {
					t.Fatalf("oauth/revogar: err=%v resp=%v", err, resp)
				}
				resp.Body.Close()
			},
		},
		{
			nome: "desativar_ou_agendar_exclusao",
			acao: func(t *testing.T, st *servidorTeste, conta int64, _, _, _, _ string) {
				if _, err := st.srv.rede.DesativarConta(conta, time.Now().UnixMilli()); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			nome: "remover_conta",
			acao: func(t *testing.T, st *servidorTeste, conta int64, _, _, _, _ string) {
				if err := st.srv.banco.RemoverConta(conta); err != nil {
					t.Fatal(err)
				}
				st.srv.mcp.AcordarConta(conta)
			},
		},
	}

	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			st := novoServidorTesteOAuth(t, nil)
			conta, ok, err := st.srv.banco.CadastrarSocial("Wait"+tc.nome[:6], "google", "sub-wait-"+tc.nome, "w@ex.com")
			if err != nil || !ok {
				t.Fatal(err)
			}
			sess, _ := st.srv.banco.CriarSessao(conta)
			chave, _ := st.srv.banco.GerarChave(conta)
			bearer := chave
			var tokOA, clientID string
			if tc.usarOA {
				tokOA, _, clientID = emitirTokenOAuthTeste(t, st, sess, "vale:ler vale:jogar")
				bearer = tokOA
			}

			type respWait struct {
				code int
				dur  time.Duration
				err  error
			}
			ch := make(chan respWait, 1)
			go func() {
				ini := time.Now()
				code, _, err := mcpRaw(st.http, bearer, "tools/call", map[string]any{
					"name": "aguardar", "arguments": map[string]any{"segundos": 15},
				})
				ch <- respWait{code: code, dur: time.Since(ini), err: err}
			}()

			// Aguarda entrar no timer de aguardar e dispara revogação/exclusão.
			time.Sleep(150 * time.Millisecond)
			tc.acao(t, st, conta, sess, chave, tokOA, clientID)

			res := <-ch
			if res.err != nil {
				t.Fatalf("erro HTTP em aguardar: %v", res.err)
			}
			if res.code != http.StatusUnauthorized {
				t.Fatalf("esperava HTTP 401 após %s, obtido %d (dur=%v)", tc.nome, res.code, res.dur)
			}
			if res.dur > 3*time.Second {
				t.Fatalf("aguardar não acordou rápido após %s (levou %v)", tc.nome, res.dur)
			}
		})
	}
}

// O1-7: Servidor.Rodar drena HTTP em voo antes de fechar mundo e banco (SQLite e PG17 quando TEST_DATABASE_URL definido).
func TestHardeningO1_ShutdownDrenaHTTPEAntesDeFecharBanco(t *testing.T) {
	executar := func(t *testing.T, banco *jogo.Banco) {
		mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: time.Now().UnixMilli(), Sorte: jogo.CriarSorteio(17)})
		povo := jogo.NewMoradores(mundo, banco, 0)

		conta, ok, err := banco.CriarConta("ShutUser", "SenhaShutdownForte#2026")
		if err != nil || !ok {
			t.Fatalf("CriarConta: ok=%v err=%v", ok, err)
		}
		chave, err := banco.GerarChave(conta)
		if err != nil {
			t.Fatal(err)
		}

		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		porta := ln.Addr().(*net.TCPAddr).Port
		_ = ln.Close()

		srv := NewServidor(mundo, banco, povo, Config{
			Host:         "127.0.0.1",
			Porta:        porta,
			LimiteContas: 50,
		})
		baseURL := fmt.Sprintf("http://127.0.0.1:%d", porta)

		ctx, cancel := context.WithCancel(context.Background())
		doneRodar := make(chan struct{})
		var errRodar error
		go func() {
			errRodar = srv.Rodar(ctx)
			close(doneRodar)
		}()
		t.Cleanup(func() {
			cancel()
			<-doneRodar
		})

		// Espera /api/estado responder 200.
		pronto := false
		for i := 0; i < 100; i++ {
			resp, err := http.Get(baseURL + "/api/estado")
			if err == nil {
				resp.Body.Close()
				if resp.StatusCode == 200 {
					pronto = true
					break
				}
			}
			time.Sleep(20 * time.Millisecond)
		}
		if !pronto {
			t.Fatal("Servidor.Rodar não ficou saudável a tempo")
		}

		// Dispara simultaneamente um /mcp aguardar(10s) e um /api/entrar (Argon2id em voo).
		var codeWait, codeLogin atomic.Int32
		var errWait, errLogin error
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			body, _ := json.Marshal(map[string]any{
				"jsonrpc": "2.0", "id": 1, "method": "tools/call",
				"params": map[string]any{"name": "aguardar", "arguments": map[string]any{"segundos": 10}},
			})
			req, _ := http.NewRequest("POST", baseURL+"/mcp", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+chave)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				errWait = err
				return
			}
			defer resp.Body.Close()
			_, _ = io.ReadAll(resp.Body)
			codeWait.Store(int32(resp.StatusCode))
		}()
		go func() {
			defer wg.Done()
			body, _ := json.Marshal(map[string]any{"nome": "ShutUser", "senha": "SenhaShutdownForte#2026"})
			req, _ := http.NewRequest("POST", baseURL+"/api/entrar", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				errLogin = err
				return
			}
			defer resp.Body.Close()
			_, _ = io.ReadAll(resp.Body)
			codeLogin.Store(int32(resp.StatusCode))
		}()

		// Pequena pausa para ambas requisições entrarem nos handlers, então inicia shutdown.
		time.Sleep(120 * time.Millisecond)
		cancel()

		wg.Wait()
		<-doneRodar
		if errRodar != nil {
			t.Fatalf("Rodar retornou erro no shutdown: %v", errRodar)
		}
		if errLogin != nil || codeLogin.Load() != 200 {
			t.Fatalf("login em voo durante shutdown falhou: code=%d err=%v (esperava 200 com pool ainda aberto)", codeLogin.Load(), errLogin)
		}
		if errWait != nil || codeWait.Load() != http.StatusServiceUnavailable {
			t.Fatalf("aguardar em voo durante shutdown deveria devolver 503, obteve code=%d err=%v", codeWait.Load(), errWait)
		}
	}

	t.Run("sqlite", func(t *testing.T) {
		b, err := jogo.Abrir(":memory:")
		if err != nil {
			t.Fatal(err)
		}
		executar(t, b)
	})

	if baseDSN := strings.TrimSpace(os.Getenv("TEST_DATABASE_URL")); jogo.EhPostgres(baseDSN) {
		t.Run("postgres17", func(t *testing.T) {
			adminDB, err := sql.Open("pgx", baseDSN)
			if err != nil {
				t.Fatal(err)
			}
			schema := fmt.Sprintf("vale_shut_%d", time.Now().UnixNano())
			if _, err := adminDB.Exec("CREATE SCHEMA " + schema); err != nil {
				adminDB.Close()
				t.Fatal(err)
			}
			t.Cleanup(func() {
				_, _ = adminDB.Exec("DROP SCHEMA IF EXISTS " + schema + " CASCADE")
				_ = adminDB.Close()
			})
			u, _ := url.Parse(baseDSN)
			q := u.Query()
			q.Set("search_path", schema)
			u.RawQuery = q.Encode()
			b, err := jogo.AbrirOpcoes(u.String(), false)
			if err != nil {
				t.Fatal(err)
			}
			executar(t, b)
		})
	}
}

// O1-8: Flood em /api/entrar com nome "senha|<id>" ou "rec_alvo|<id>" não colide com os limitadores internos.
func TestHardeningO1_NamespacesLimitadorLoginNaoColidem(t *testing.T) {
	st, _ := novoServidorTesteComEmail(t)
	_, mReg := st.jsonReq("POST", "/api/registrar", map[string]any{
		"nome": "VitimaM2", "senha": "senha original segura",
	}, "")
	sess := mReg["token"].(string)
	contaID, ok := st.srv.banco.ContaDaSessao(sess)
	if !ok {
		t.Fatal("conta não encontrada")
	}

	// Estoura falhas de login usando os nomes sintéticos "senha|<id>" e "rec_alvo|<id>".
	for i := 0; i < limiteNome+2; i++ {
		st.srv.porNome.Excedeu(chaveLoginNome(fmt.Sprintf("senha|%d", contaID)), limiteNome)
		st.srv.porNome.Excedeu(chaveLoginNome(fmt.Sprintf("rec_alvo|%d", contaID)), limiteNome)
	}

	// Troca de senha da conta real NÃO pode receber 429!
	rTroca, mTroca := st.jsonReq("POST", "/api/conta/senha", map[string]any{
		"senhaAtual": "senha original segura",
		"novaSenha":  "nova senha segura 2026",
	}, sess)
	if rTroca.StatusCode != 200 {
		t.Fatalf("troca de senha foi bloqueada por colisão de namespace: %d %v", rTroca.StatusCode, mTroca)
	}
}

// O1-9: AlterarSenha, recuperação e exclusão revogam desafios MFA e códigos OAuth pendentes; exclusão bloqueia OAuth.
func TestHardeningO1_RevogacaoDesafiosMFAECodigosOAuth(t *testing.T) {
	st := novoServidorTesteOAuth(t, nil)

	_, mReg := st.jsonReq("POST", "/api/registrar", map[string]any{
		"nome": "RevM9User", "senha": "senha inicial m9",
	}, "")
	sess := mReg["token"].(string)
	contaID, _ := st.srv.banco.ContaDaSessao(sess)

	// Cria cliente OAuth + pedido + código pendente + desafio MFA pendente.
	redirect := "https://cliente.exemplo.com/cb"
	_, mCli := st.jsonReq("POST", "/oauth/registrar", map[string]any{
		"client_name": "App M9", "redirect_uris": []string{redirect},
	}, "")
	clientID := mCli["client_id"].(string)

	criarCodigo := func() (string, string) {
		verifier := strings.Repeat("m", 43)
		sum := sha256.Sum256([]byte(verifier))
		challenge := base64.RawURLEncoding.EncodeToString(sum[:])
		q := url.Values{
			"client_id": {clientID}, "redirect_uri": {redirect}, "response_type": {"code"},
			"code_challenge": {challenge}, "code_challenge_method": {"S256"}, "scope": {"vale:ler"},
		}
		loc, err := st.srv.oauth.AutorizarComIP(q, "127.0.0.1")
		if err != nil {
			t.Fatal(err)
		}
		u, _ := url.Parse(loc)
		ped := u.Query().Get("pedido")
		red := st.srv.oauth.Consentir(contaID, ped, true, []string{"vale:ler"}, true)
		if red == "" {
			t.Fatal("Consentir retornou string vazia")
		}
		uCB, _ := url.Parse(red)
		return uCB.Query().Get("code"), verifier
	}

	// 1) Troca de senha revoga desafio MFA e código OAuth pendente.
	desID, err := st.srv.mfa.CriarDesafio(jogo.DesafioMFA{Conta: contaID})
	if err != nil {
		t.Fatal(err)
	}
	cod1, ver1 := criarCodigo()

	rTroca, _ := st.jsonReq("POST", "/api/conta/senha", map[string]any{
		"senhaAtual": "senha inicial m9", "novaSenha": "senha trocada m9",
	}, sess)
	if rTroca.StatusCode != 200 {
		t.Fatalf("trocar senha: %d", rTroca.StatusCode)
	}
	if _, err := st.srv.mfa.ConsultarDesafio(desID); err == nil {
		t.Fatal("desafio MFA não foi revogado após AlterarSenha")
	}
	if _, err := st.srv.oauth.Trocar(url.Values{
		"grant_type": {"authorization_code"}, "code": {cod1}, "redirect_uri": {redirect},
		"client_id": {clientID}, "code_verifier": {ver1},
	}); err == nil {
		t.Fatal("código OAuth não foi revogado após AlterarSenha")
	}

	// 2) Exclusão marcada bloqueia Consentir e revoga códigos/desafios via DesativarConta.
	desID2, _ := st.srv.mfa.CriarDesafio(jogo.DesafioMFA{Conta: contaID})
	cod2, ver2 := criarCodigo()
	if _, err := st.srv.rede.DesativarConta(contaID, time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	if _, err := st.srv.mfa.ConsultarDesafio(desID2); err == nil {
		t.Fatal("desafio MFA não foi revogado após DesativarConta")
	}
	if _, err := st.srv.oauth.Trocar(url.Values{
		"grant_type": {"authorization_code"}, "code": {cod2}, "redirect_uri": {redirect},
		"client_id": {clientID}, "code_verifier": {ver2},
	}); err == nil {
		t.Fatal("código OAuth não foi revogado após DesativarConta")
	}

	// Novo Consentir com exclusão marcada deve ser recusado.
	verifier := strings.Repeat("x", 43)
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	loc, err := st.srv.oauth.AutorizarComIP(url.Values{
		"client_id": {clientID}, "redirect_uri": {redirect}, "response_type": {"code"},
		"code_challenge": {challenge}, "code_challenge_method": {"S256"}, "scope": {"vale:ler"},
	}, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(loc)
	redExc := st.srv.oauth.Consentir(contaID, u.Query().Get("pedido"), true, []string{"vale:ler"}, true)
	if !strings.Contains(redExc, "error=access_denied") && redExc != "" {
		t.Fatalf("Consentir deveria ser recusado (vazio ou access_denied) para conta com exclusão marcada, obteve %q", redExc)
	}
}

// O1-10 + Kronos #7: Limite por conta em email/remover e social/desvincular + envio de e-mail assíncrono sem oráculo de tempo.
func TestHardeningO1_LimiteSenhaContaEmailSocialEEmailAssincrono(t *testing.T) {
	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: time.Now().UnixMilli(), Sorte: jogo.CriarSorteio(19)})
	povo := jogo.NewMoradores(mundo, banco, 0)
	env := &enviadorLento{atraso: 250 * time.Millisecond}
	srv := NewServidor(mundo, banco, povo, Config{
		Host:               "127.0.0.1",
		Porta:              0,
		LimiteContas:       50,
		LimiteCadastroHora: 50,
		LimiteCadastroDia:  100,
		URLPublica:         "http://127.0.0.1",
		EnviadorEmail:      env,
	})
	h := httptest.NewServer(http.HandlerFunc(srv.handler))
	t.Cleanup(func() {
		h.Close()
		srv.Parar()
		srv.aguardarEmails(2 * time.Second)
		srv.rede.Fechar()
		mundo.Fechar()
		_ = banco.Fechar()
	})
	st := &servidorTeste{t: t, srv: srv, http: h}

	_, mReg := st.jsonReq("POST", "/api/registrar", map[string]any{
		"nome": "TimingUser", "senha": "senha timing segura",
	}, "")
	sess := mReg["token"].(string)
	conta, _ := banco.ContaDaSessao(sess)

	// Verifica e-mail direto no banco para testar recuperação sem depender de outro envio.
	tokEm, err := banco.CriarTokenRecuperacao(conta, jogo.TipoVerificarEmail, "timing@ex.com", 600_000)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := banco.ConfirmarVerificacaoEmail(tokEm); err != nil {
		t.Fatal(err)
	}

	// 1) Oráculo de tempo: mesmo com SMTP levando 250ms, /api/recuperar/pedir responde < 120ms para existente e inexistente!
	tIniEx := time.Now()
	rEx, _ := st.jsonReq("POST", "/api/recuperar/pedir", map[string]any{"identificador": "timing@ex.com"}, "")
	durEx := time.Since(tIniEx)

	tIniInex := time.Now()
	rInex, _ := st.jsonReq("POST", "/api/recuperar/pedir", map[string]any{"identificador": "naoexiste@ex.com"}, "")
	durInex := time.Since(tIniInex)

	if rEx.StatusCode != 200 || rInex.StatusCode != 200 {
		t.Fatalf("recuperar/pedir status inesperado: ex=%d inex=%d", rEx.StatusCode, rInex.StatusCode)
	}
	if durEx > 150*time.Millisecond {
		t.Fatalf("recuperar/pedir bloqueou no envio de e-mail (%v vs inexistente %v)", durEx, durInex)
	}
	// Confirma que o e-mail foi efetivamente entregue em segundo plano.
	msg := env.esperar(t, 1)
	if msg.Para != "timing@ex.com" {
		t.Fatalf("e-mail assíncrono inesperado: %+v", msg)
	}

	// 2) Limite por conta em /api/conta/email/remover (e compartilhado com confirmarSenhaAtual):
	// evita gastar 10 hashes Argon2id preenchendo o balde até limiteSenhaConta-1 e disparando as últimas falhas reais.
	chaveConta := fmt.Sprintf("senha|%d", conta)
	for i := 0; i < limiteSenhaConta-1; i++ {
		srv.porNome.Excedeu(chaveConta, limiteSenhaConta)
	}
	rFail, _ := st.jsonReq("POST", "/api/conta/email/remover", map[string]any{"senhaAtual": "errada errada"}, sess)
	if rFail.StatusCode != 401 {
		t.Fatalf("última tentativa antes do teto deveria dar 401, obtido %d", rFail.StatusCode)
	}
	r429, _ := st.jsonReq("POST", "/api/conta/email/remover", map[string]any{"senhaAtual": "errada errada"}, sess)
	if r429.StatusCode != 429 {
		t.Fatalf("esperava 429 no limite por conta em email/remover, obtido %d", r429.StatusCode)
	}
	// /api/auth/social/desvincular usa o mesmo limite por conta e também bloqueia com 429.
	r429Soc, _ := st.jsonReq("POST", "/api/auth/social/desvincular", map[string]any{"provedor": "google", "senhaAtual": "errada errada"}, sess)
	if r429Soc.StatusCode != 429 {
		t.Fatalf("esperava 429 no limite por conta em social/desvincular, obtido %d", r429Soc.StatusCode)
	}
}

// O1-11 + Kronos #2: POST /api/conta/senha preserva agentes por padrão e revoga chave eco_ + OAuth com revogarAgentes:true.
func TestHardeningO1_TrocaSenhaRevogarAgentesOpcional(t *testing.T) {
	st := novoServidorTesteOAuth(t, nil)

	_, mReg := st.jsonReq("POST", "/api/registrar", map[string]any{
		"nome": "AgenteTroca", "senha": "senha inicial agente",
	}, "")
	sess := mReg["token"].(string)
	_, mCh := st.jsonReq("POST", "/api/chave", map[string]any{}, sess)
	chave := mCh["chave"].(string)
	tokOA, _, _ := emitirTokenOAuthTeste(t, st, sess, "vale:ler")

	// 1) Troca padrão (sem revogarAgentes): mantém chave e OAuth ativos e rotaciona sessão.
	r1, m1 := st.jsonReq("POST", "/api/conta/senha", map[string]any{
		"senhaAtual": "senha inicial agente", "novaSenha": "senha dois agente",
	}, sess)
	if r1.StatusCode != 200 {
		t.Fatalf("troca 1: %d %v", r1.StatusCode, m1)
	}
	sess2, _ := m1["token"].(string)
	if sess2 == "" {
		t.Fatalf("troca 1 não devolveu novo token de sessão: %v", m1)
	}
	if code, _, _ := mcpRaw(st.http, chave, "tools/list", map[string]any{}); code != 200 {
		t.Fatalf("chave eco_ deveria continuar válida após troca padrão, code=%d", code)
	}
	if code, _, _ := mcpRaw(st.http, tokOA, "tools/list", map[string]any{}); code != 200 {
		t.Fatalf("token OAuth deveria continuar válido após troca padrão, code=%d", code)
	}

	// 2) Troca com revogarAgentes: true revoga tanto chave eco_ quanto OAuth.
	r2, m2 := st.jsonReq("POST", "/api/conta/senha", map[string]any{
		"senhaAtual":     "senha dois agente",
		"novaSenha":      "senha tres agente",
		"revogarAgentes": true,
	}, sess2)
	if r2.StatusCode != 200 {
		t.Fatalf("troca 2: %d %v", r2.StatusCode, m2)
	}
	if code, _, _ := mcpRaw(st.http, chave, "tools/list", map[string]any{}); code != 401 {
		t.Fatalf("chave eco_ deveria retornar 401 com revogarAgentes=true, code=%d", code)
	}
	if code, _, _ := mcpRaw(st.http, tokOA, "tools/list", map[string]any{}); code != 401 {
		t.Fatalf("token OAuth deveria retornar 401 com revogarAgentes=true, code=%d", code)
	}
}

// O1-12 + O1-13 (Kronos #3 e #11): OAuth refresh tem teto absoluto de 90 dias e /oauth/revogar exige client_id e token.
func TestHardeningO1_OAuthTetoAbsoluto90DiasERevogacaoExigeClientID(t *testing.T) {
	var relogio atomic.Int64
	relogio.Store(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).UnixMilli())
	st := novoServidorTesteOAuth(t, func() int64 { return relogio.Load() })

	conta, ok, err := st.srv.banco.CadastrarSocial("OAuth90d", "google", "sub-oa-90d", "oa90@ex.com")
	if err != nil || !ok {
		t.Fatal(err)
	}
	sess, _ := st.srv.banco.CriarSessao(conta)
	access, refresh, clientID := emitirTokenOAuthTeste(t, st, sess, "vale:ler")

	// O1-13: /oauth/revogar sem client_id ou sem token retorna 400 invalid_request (não no-op 200).
	postRev := func(v url.Values) (int, map[string]any) {
		req, _ := http.NewRequest("POST", st.http.URL+"/oauth/revogar", strings.NewReader(v.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		var m map[string]any
		_ = json.Unmarshal(raw, &m)
		return resp.StatusCode, m
	}
	if code, m := postRev(url.Values{"token": {access}}); code != 400 || m["error"] != "invalid_request" {
		t.Fatalf("/oauth/revogar sem client_id deveria dar 400 invalid_request, obtido %d %v", code, m)
	}
	if code, m := postRev(url.Values{"client_id": {clientID}}); code != 400 || m["error"] != "invalid_request" {
		t.Fatalf("/oauth/revogar sem token deveria dar 400 invalid_request, obtido %d %v", code, m)
	}
	// Token continua válido após chamadas 400.
	if st.srv.oauth.Acesso(access) == nil {
		t.Fatal("token não deveria ter sido revogado por chamadas inválidas")
	}

	// O1-12: avança 85 dias (25 -> 55 -> 85 para nunca expirar o refresh de 30 dias no meio).
	renovar := func(ref string) (int, map[string]any) {
		form := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {ref}, "client_id": {clientID}}
		req, _ := http.NewRequest("POST", st.http.URL+"/oauth/token", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		var m map[string]any
		_ = json.Unmarshal(raw, &m)
		return resp.StatusCode, m
	}

	for _, passoDias := range []int64{25, 25, 25, 10} { // total = 85 dias
		relogio.Add(passoDias * oauthDiaMs)
		code, m := renovar(refresh)
		if code != 200 {
			t.Fatalf("refresh no dia acumulado falhou: %d %v", code, m)
		}
		refresh = m["refresh_token"].(string)
	}

	// No dia 85, o refresh emitido deve ter validade cortada ao teto de 90 dias (5 dias restantes, não 30).
	rowRef, ok := st.srv.banco.TokenOAuth(refresh, "renovacao")
	if !ok {
		t.Fatal("refresh recém-emitido no dia 85 deveria existir")
	}
	tetoEsperado := rowRef.AutorizacaoCriada + prazoMaxAutorizacaoOAuth
	if rowRef.Expira != tetoEsperado {
		t.Fatalf("refresh no dia 85 deveria ter Expira limitado a criado+90d (%d), obtido %d", tetoEsperado, rowRef.Expira)
	}

	// Avança +6 dias (dia 91 > 90): refresh DEVE ser recusado com 400 invalid_grant!
	relogio.Add(6 * oauthDiaMs)
	if code, m := renovar(refresh); code != 400 || m["error"] != "invalid_grant" {
		t.Fatalf("refresh no dia 91 deveria falhar com 400 invalid_grant, obtido %d %v", code, m)
	}
}

// O1-14 (Kronos #12): Piscinas pendentes de OAuth e Social aplicam cota por IP (20) e não bloqueiam outros IPs.
func TestHardeningO1_LimitesPiscinaPorIPOAuthESocial(t *testing.T) {
	st := novoServidorTesteOAuth(t, nil)
	redirect := "https://cliente.exemplo.com/cb"
	_, mReg := st.jsonReq("POST", "/oauth/registrar", map[string]any{
		"client_name": "PoolCap", "redirect_uris": []string{redirect},
	}, "")
	clientID := mReg["client_id"].(string)

	verifier := strings.Repeat("p", 43)
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	q := url.Values{
		"client_id": {clientID}, "redirect_uri": {redirect}, "response_type": {"code"},
		"code_challenge": {challenge}, "code_challenge_method": {"S256"}, "scope": {"vale:ler"},
	}

	// 1) OAuth: 50 pedidos do mesmo IP ficam limitados a maxPendentesPorIP (20).
	for i := 0; i < 50; i++ {
		if _, err := st.srv.oauth.AutorizarComIP(q, "198.51.100.10"); err != nil {
			t.Fatalf("AutorizarComIP #%d: %v", i, err)
		}
	}
	st.srv.oauth.mu.Lock()
	qtdOAuth := len(st.srv.oauth.pedidos)
	st.srv.oauth.mu.Unlock()
	if qtdOAuth > maxPendentesPorIP {
		t.Fatalf("OAuth pedidos de 1 IP excederam cota por IP: %d > %d", qtdOAuth, maxPendentesPorIP)
	}
	if _, err := st.srv.oauth.AutorizarComIP(q, "198.51.100.99"); err != nil {
		t.Fatalf("outro IP não deveria ser bloqueado no OAuth: %v", err)
	}

	// 2) Social: 50 estados do mesmo IP ficam limitados a maxPendentesSocialPorIP (20).
	ctrlSoc := NewControladorSocial(&ClienteGoogleOIDC{}, "https://vale.exemplo.com", nil)
	for i := 0; i < 50; i++ {
		if _, _, _, ok := ctrlSoc.iniciarEstado(&estadoOIDC{provedor: "google", acao: "entrar", ip: "198.51.100.10"}); !ok {
			t.Fatalf("iniciarEstado #%d retornou false", i)
		}
	}
	ctrlSoc.mu.Lock()
	qtdSoc := len(ctrlSoc.estados)
	ctrlSoc.mu.Unlock()
	if qtdSoc > maxPendentesSocialPorIP {
		t.Fatalf("Social estados de 1 IP excederam cota por IP: %d > %d", qtdSoc, maxPendentesSocialPorIP)
	}
	if _, _, _, ok := ctrlSoc.iniciarEstado(&estadoOIDC{provedor: "google", acao: "entrar", ip: "198.51.100.99"}); !ok {
		t.Fatal("outro IP não deveria ser bloqueado no Social")
	}
}

// O1-15 (Kronos #14): Em produção (URLPublica https:// ou HOST=0.0.0.0 sem HTTPNaRede),
// um cabeçalho Host: localhost:3737 não pode degradar o cookie perdendo __Host- e Secure.
func TestHardeningO1_CookieProducaoNaoDegradaComHostLocalhost(t *testing.T) {
	ckProd := NewCookiesSeguros(3737, false, true)
	reqHostSpoof := httptest.NewRequest("POST", "http://localhost:3737/api/entrar", nil)
	reqHostSpoof.Host = "localhost:3737"

	cab := ckProd.Escrever(reqHostSpoof, "tok-prod-123", 3600)
	if !strings.HasPrefix(cab, "__Host-vale=") || !strings.Contains(cab, "; Secure") {
		t.Fatalf("cookie de produção degradou com Host: localhost -> %q", cab)
	}
	cabOIDC := ckProd.EscreverOIDC(reqHostSpoof, "oidc-123", 600)
	if !strings.HasPrefix(cabOIDC, "__Host-vale-oidc=") || !strings.Contains(cabOIDC, "; Secure") {
		t.Fatalf("cookie OIDC de produção degradou com Host: localhost -> %q", cabOIDC)
	}

	// Em servidor configurado com Host=0.0.0.0 e URLPublica=https://valedosecos.com,
	// /api/registrar com cookie=true e Host: localhost:3737 ainda emite __Host-vale; Secure.
	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer banco.Fechar()
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: time.Now().UnixMilli(), Sorte: jogo.CriarSorteio(23)})
	defer mundo.Fechar()
	povo := jogo.NewMoradores(mundo, banco, 0)
	srv := NewServidor(mundo, banco, povo, Config{
		Host:         "0.0.0.0",
		Porta:        3737,
		URLPublica:   "https://valedosecos.com",
		LimiteContas: 50,
	})
	defer srv.Parar()

	body, _ := json.Marshal(map[string]any{"nome": "ProdCookie", "senha": "senha prod cookie", "cookie": true})
	req := httptest.NewRequest("POST", "http://localhost:3737/api/registrar", bytes.NewReader(body))
	req.Host = "localhost:3737"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://valedosecos.com")
	rec := httptest.NewRecorder()
	srv.handler(rec, req)
	if rec.Code != 200 {
		t.Fatalf("registrar prod cookie: %d %s", rec.Code, rec.Body.String())
	}
	setCookies := strings.Join(rec.Header().Values("Set-Cookie"), "\n")
	if !strings.Contains(setCookies, "__Host-vale=") || !strings.Contains(setCookies, "; Secure") {
		t.Fatalf("servidor produção degradou Set-Cookie com Host: localhost -> %q", setCookies)
	}

	// Dev local (Host=127.0.0.1 sem URLPublica https) continua emitindo cookie local HTTP.
	ckLocal := NewCookiesSeguros(3737, false, false)
	cabLocal := ckLocal.Escrever(reqHostSpoof, "tok-local", 3600)
	if !strings.HasPrefix(cabLocal, "vale_3737=") || strings.Contains(cabLocal, "; Secure") {
		t.Fatalf("cookie local dev inesperado: %q", cabLocal)
	}
}
