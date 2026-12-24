package transporte

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func TestOAuthFluxoCompletoEscoposEReplay(t *testing.T) {
	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: time.Now().UnixMilli()})
	povo := jogo.NewMoradores(mundo, banco, 1)
	srv := NewServidor(mundo, banco, povo, Config{
		Host:         "0.0.0.0",
		Porta:        0,
		CodigoFonte:  "https://example.com/vale",
		LimiteContas: 50,
		URLPublica:   "https://vale.exemplo.com",
		OAuthHosts:   []string{"cliente.exemplo.com"},
	})
	h := httptest.NewServer(http.HandlerFunc(srv.handler))
	defer func() {
		h.Close()
		srv.Parar()
		_ = banco.Fechar()
	}()

	cli := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse },
	}
	doJSON := func(metodo, rota string, corpo any, hdr map[string]string) (*http.Response, map[string]any) {
		b, _ := json.Marshal(corpo)
		req, _ := http.NewRequest(metodo, h.URL+rota, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		for k, v := range hdr {
			req.Header.Set(k, v)
		}
		resp, err := cli.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		var out map[string]any
		_ = json.Unmarshal(raw, &out)
		return resp, out
	}
	doForm := func(rota string, form url.Values) (*http.Response, map[string]any) {
		req, _ := http.NewRequest("POST", h.URL+rota, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp, err := cli.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		var out map[string]any
		_ = json.Unmarshal(raw, &out)
		return resp, out
	}

	// 1. Discovery.
	r1, err := cli.Get(h.URL + "/.well-known/oauth-protected-resource/mcp")
	if err != nil || r1.StatusCode != 200 {
		t.Fatalf("protected resource: %v %d", err, r1.StatusCode)
	}
	r1.Body.Close()
	r2, err := cli.Get(h.URL + "/.well-known/oauth-authorization-server")
	if err != nil || r2.StatusCode != 200 {
		t.Fatalf("auth server metadata: %v %d", err, r2.StatusCode)
	}
	r2.Body.Close()

	// 2. Registro dinâmico: aceita chatgpt.com e OAuthHosts, recusa host estranho.
	resp, _ := doJSON("POST", "/oauth/registrar", map[string]any{
		"client_name": "Evil", "redirect_uris": []string{"https://evil.example/cb"},
	}, nil)
	if resp.StatusCode != 400 {
		t.Fatalf("host estranho deveria ser recusado: %d", resp.StatusCode)
	}
	redirect := "https://cliente.exemplo.com/cb"
	resp, reg := doJSON("POST", "/oauth/registrar", map[string]any{
		"client_name": "Meu App", "redirect_uris": []string{redirect, "https://chatgpt.com/connector_platform_oauth_redirect"},
	}, nil)
	if resp.StatusCode != 201 || reg["client_id"] == nil {
		t.Fatalf("registrar cliente: %d %v", resp.StatusCode, reg)
	}
	clientID := reg["client_id"].(string)

	// Conta para consentir.
	_, contaResp := doJSON("POST", "/api/registrar", map[string]any{
		"nome": "OAuthAna", "senha": "frase boa oauth",
	}, nil)
	sessToken := contaResp["token"].(string)
	sessHdr := map[string]string{"Authorization": "Bearer " + sessToken}

	iniciarPKCE := func(escopos string) (string, string) {
		verifier := strings.Repeat("v", 43)
		sum := sha256.Sum256([]byte(verifier))
		challenge := base64.RawURLEncoding.EncodeToString(sum[:])
		q := url.Values{
			"client_id":             {clientID},
			"redirect_uri":          {redirect},
			"response_type":         {"code"},
			"code_challenge":        {challenge},
			"code_challenge_method": {"S256"},
			"scope":                 {escopos},
			"resource":              {"https://vale.exemplo.com/mcp"},
			"state":                 {"xyz"},
		}
		resp, err := cli.Get(h.URL + "/oauth/autorizar?" + q.Encode())
		if err != nil || resp.StatusCode != 302 {
			t.Fatalf("autorizar: %v %d", err, resp.StatusCode)
		}
		resp.Body.Close()
		loc, _ := url.Parse(resp.Header.Get("Location"))
		return loc.Query().Get("pedido"), verifier
	}

	// 3. Fluxo com apenas vale:ler -> MCP permite leitura e nega escrita com insufficient_scope.
	pid, verifier := iniciarPKCE("vale:ler vale:jogar")
	if pid == "" {
		t.Fatal("pedido vazio")
	}
	resp, ped := doJSON("POST", "/api/oauth/pedido", map[string]any{"pedido": pid}, sessHdr)
	if resp.StatusCode != 200 || ped["aplicativo"] != "Meu App" {
		t.Fatalf("ver pedido: %d %v", resp.StatusCode, ped)
	}
	resp, cons := doJSON("POST", "/api/oauth/consentir", map[string]any{
		"pedido": pid, "sim": true, "escopos": []string{"vale:ler"},
	}, sessHdr)
	if resp.StatusCode != 200 {
		t.Fatalf("consentir: %d %v", resp.StatusCode, cons)
	}
	retU, _ := url.Parse(cons["ir"].(string))
	code := retU.Query().Get("code")
	if code == "" || retU.Query().Get("state") != "xyz" {
		t.Fatalf("redirect inválido: %s", cons["ir"])
	}
	resp, tok := doForm("/oauth/token", url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {clientID},
		"redirect_uri":  {redirect},
		"code":          {code},
		"code_verifier": {verifier},
		"resource":      {"https://vale.exemplo.com/mcp"},
	})
	if resp.StatusCode != 200 || tok["access_token"] == nil || tok["refresh_token"] == nil {
		t.Fatalf("trocar code: %d %v", resp.StatusCode, tok)
	}
	at := tok["access_token"].(string)
	rt := tok["refresh_token"].(string)

	// Leitura permitida.
	resp, obs := doJSON("POST", "/mcp", map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": "observar", "arguments": map[string]any{}},
	}, map[string]string{"Authorization": "Bearer " + at})
	if resp.StatusCode != 200 {
		t.Fatalf("mcp observar: %d %v", resp.StatusCode, obs)
	}
	// Escrita negada com _meta.mcp/www_authenticate insufficient_scope.
	resp, neg := doJSON("POST", "/mcp", map[string]any{
		"jsonrpc": "2.0", "id": 2, "method": "tools/call",
		"params": map[string]any{"name": "executar_plano", "arguments": map[string]any{
			"intencao": "testar escopo", "passos": []any{map[string]any{"acao": "esperar", "segundos": 1}},
		}},
	}, map[string]string{"Authorization": "Bearer " + at})
	resNeg := neg["result"].(map[string]any)
	meta, _ := resNeg["_meta"].(map[string]any)
	ww, _ := meta["mcp/www_authenticate"].([]any)
	if resNeg["isError"] != true || len(ww) == 0 || !strings.Contains(ww[0].(string), "insufficient_scope") {
		t.Fatalf("esperava insufficient_scope: %d %v", resp.StatusCode, neg)
	}

	// 4. Refresh rotation e revogação por replay de refresh token.
	resp, tok2 := doForm("/oauth/token", url.Values{
		"grant_type":    {"refresh_token"},
		"client_id":     {clientID},
		"refresh_token": {rt},
	})
	if resp.StatusCode != 200 || tok2["access_token"] == nil {
		t.Fatalf("refresh: %d %v", resp.StatusCode, tok2)
	}
	// Replay do refresh antigo revoga toda a autorização.
	resp, _ = doForm("/oauth/token", url.Values{
		"grant_type":    {"refresh_token"},
		"client_id":     {clientID},
		"refresh_token": {rt},
	})
	if resp.StatusCode != 400 {
		t.Fatalf("replay refresh deveria dar 400: %d", resp.StatusCode)
	}
	resp, _ = doJSON("POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 3, "method": "ping"},
		map[string]string{"Authorization": "Bearer " + tok2["access_token"].(string)})
	if resp.StatusCode != 401 {
		t.Fatalf("token após replay deveria estar revogado: %d", resp.StatusCode)
	}

	// 5. Replay de authorization_code também revoga autorização.
	pid2, ver2 := iniciarPKCE("vale:ler")
	_, cons2 := doJSON("POST", "/api/oauth/consentir", map[string]any{"pedido": pid2, "sim": true}, sessHdr)
	retU2, _ := url.Parse(cons2["ir"].(string))
	code2 := retU2.Query().Get("code")
	_, tok3 := doForm("/oauth/token", url.Values{
		"grant_type": {"authorization_code"}, "client_id": {clientID}, "redirect_uri": {redirect},
		"code": {code2}, "code_verifier": {ver2},
	})
	if tok3["access_token"] == nil {
		t.Fatalf("troca code2 falhou: %v", tok3)
	}
	resp, _ = doForm("/oauth/token", url.Values{
		"grant_type": {"authorization_code"}, "client_id": {clientID}, "redirect_uri": {redirect},
		"code": {code2}, "code_verifier": {ver2},
	})
	if resp.StatusCode != 400 {
		t.Fatalf("replay code2 deveria dar 400: %d", resp.StatusCode)
	}
	resp, _ = doJSON("POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 4, "method": "ping"},
		map[string]string{"Authorization": "Bearer " + tok3["access_token"].(string)})
	if resp.StatusCode != 401 {
		t.Fatalf("token após replay de code deveria dar 401: %d", resp.StatusCode)
	}

	// 6. Conectados e desconectar.
	pid3, ver3 := iniciarPKCE("vale:ler vale:jogar")
	_, cons3 := doJSON("POST", "/api/oauth/consentir", map[string]any{"pedido": pid3, "sim": true}, sessHdr)
	retU3, _ := url.Parse(cons3["ir"].(string))
	_, tok4 := doForm("/oauth/token", url.Values{
		"grant_type": {"authorization_code"}, "client_id": {clientID}, "redirect_uri": {redirect},
		"code": {retU3.Query().Get("code")}, "code_verifier": {ver3},
	})
	resp, lista := doJSON("POST", "/api/oauth/conectados", map[string]any{}, sessHdr)
	apps, _ := lista["aplicativos"].([]any)
	if resp.StatusCode != 200 || len(apps) != 1 {
		t.Fatalf("conectados: %d %v", resp.StatusCode, lista)
	}
	appID := apps[0].(map[string]any)["id"]
	resp, _ = doJSON("POST", "/api/oauth/desconectar", map[string]any{"id": appID}, sessHdr)
	if resp.StatusCode != 200 {
		t.Fatalf("desconectar: %d", resp.StatusCode)
	}
	resp, _ = doJSON("POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 5, "method": "ping"},
		map[string]string{"Authorization": "Bearer " + tok4["access_token"].(string)})
	if resp.StatusCode != 401 {
		t.Fatalf("token após desconectar deveria dar 401: %d", resp.StatusCode)
	}
}
