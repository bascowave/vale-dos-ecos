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
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func TestMCPRateLimitJanelaDeslizante(t *testing.T) {
	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	var relogio atomic.Int64
	relogio.Store(1_800_000_059_000) // t = 59 s na borda de um minuto
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: relogio.Load()})
	srv := NewServidor(mundo, banco, jogo.NewMoradores(mundo, banco, 0), Config{
		Host:  "127.0.0.1",
		Porta: 0,
		Agora: func() int64 { return relogio.Load() },
	})
	h := httptest.NewServer(http.HandlerFunc(srv.handler))
	defer func() {
		h.Close()
		srv.Parar()
		_ = banco.Fechar()
	}()

	conta, ok, err := banco.CriarConta("JanelaMCP", "frase boa janela deslizante")
	if err != nil || !ok {
		t.Fatalf("CriarConta: %d %v %v", conta, ok, err)
	}
	chave, err := banco.GerarChave(conta)
	if err != nil {
		t.Fatal(err)
	}

	enviar := func(payload any) *http.Response {
		b, _ := json.Marshal(payload)
		req, _ := http.NewRequest(http.MethodPost, h.URL+"/mcp", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+chave)
		resp, err := h.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.ReadAll(resp.Body)
		resp.Body.Close()
		return resp
	}

	lote10 := make([]any, 10)
	for i := range lote10 {
		lote10[i] = map[string]any{"jsonrpc": "2.0", "id": i + 1, "method": "ping"}
	}
	// 24 lotes de 10 = 240 chamadas em t = 59 s.
	for i := 0; i < 24; i++ {
		if r := enviar(lote10); r.StatusCode != http.StatusOK {
			t.Fatalf("lote #%d falhou em t=59s: %d", i+1, r.StatusCode)
		}
	}

	// Avança só 2 s (cruzando a borda do minuto): janela deslizante NÃO zera e bloqueia a 241ª.
	relogio.Add(2_000)
	r429 := enviar(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"})
	if r429.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("janela deslizante deveria bloquear rajada cruzando minuto (429), veio %d", r429.StatusCode)
	}
	retry, err := strconv.Atoi(r429.Header.Get("Retry-After"))
	if err != nil || retry < 55 || retry > 60 {
		t.Fatalf("Retry-After inesperado para janela restante de 58s: %q", r429.Header.Get("Retry-After"))
	}

	// Avança para além dos 60 s desde t=59s: chamadas voltam a passar.
	relogio.Add(58_001)
	if r := enviar(map[string]any{"jsonrpc": "2.0", "id": 2, "method": "ping"}); r.StatusCode != http.StatusOK {
		t.Fatalf("após expirar a janela deslizante deveria dar 200, veio %d", r.StatusCode)
	}
}

func TestMCPAguardarConcorrenciaLoteEFolego(t *testing.T) {
	st := novoServidorTeste(t)
	st.srv.mundo.Travar()
	st.srv.mundo.Folego = true
	st.srv.mundo.Destravar()

	conta, ok, err := st.srv.banco.CriarConta("EsperaMCP", "frase boa aguardar mcp")
	if err != nil || !ok {
		t.Fatalf("CriarConta: %d %v %v", conta, ok, err)
	}
	chave, err := st.srv.banco.GerarChave(conta)
	if err != nil {
		t.Fatal(err)
	}
	auth := map[string]string{"Authorization": "Bearer " + chave}

	// 1. aguardar dentro de lote JSON-RPC (>1 item) é recusado imediatamente.
	t0 := time.Now()
	lote := []any{
		map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": "aguardar", "arguments": map[string]any{"segundos": 10}}},
		map[string]any{"jsonrpc": "2.0", "id": 2, "method": "ping"},
	}
	resp, raw := st.req(http.MethodPost, "/mcp", lote, auth)
	if resp.StatusCode != http.StatusOK || time.Since(t0) > 2*time.Second {
		t.Fatalf("lote com aguardar falhou ou travou: status=%d dur=%v body=%s", resp.StatusCode, time.Since(t0), raw)
	}
	if !strings.Contains(string(raw), "em lote") {
		t.Fatalf("esperava erro de aguardar em lote, veio: %s", raw)
	}

	// 2. Apenas 1 aguardar simultâneo por conta; o 2º é recusado de imediato e o 1º acorda no evento de fôlego.
	// Primeiro sincroniza cursor via observar.
	_ = mcpCall(t, st.http, chave, "tools/call", map[string]any{"name": "observar", "arguments": map[string]any{}})

	resCh := make(chan map[string]any, 1)
	go func() {
		resCh <- mcpCall(t, st.http, chave, "tools/call", map[string]any{
			"name":      "aguardar",
			"arguments": map[string]any{"segundos": 15},
		})
	}()

	// Espera o primeiro aguardar entrar em espera.
	deadline := time.Now().Add(3 * time.Second)
	for {
		st.srv.mcp.mu.Lock()
		ativo := st.srv.mcp.aguardando[conta]
		st.srv.mcp.mu.Unlock()
		if ativo {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("primeiro aguardar não registrou estado ativo a tempo")
		}
		time.Sleep(15 * time.Millisecond)
	}

	// Segundo aguardar simultâneo da mesma conta falha na hora.
	tDup := time.Now()
	dup := mcpCall(t, st.http, chave, "tools/call", map[string]any{
		"name":      "aguardar",
		"arguments": map[string]any{"segundos": 15},
	})
	dupStr := jsonDe(dup)
	if time.Since(tDup) > 2*time.Second || !strings.Contains(dupStr, "Já existe um aguardar em andamento") {
		t.Fatalf("segundo aguardar simultâneo deveria falhar de imediato: dur=%v resp=%s", time.Since(tDup), dupStr)
	}

	// Dispara evento de mudança de fôlego ("folego"): o primeiro aguardar deve acordar imediatamente.
	st.srv.mundo.Travar()
	p := st.srv.mundo.Jogadores[conta]
	st.srv.mundo.Evento(p, "folego", "Fôlego: as horas cheias de hoje acabaram.")
	st.srv.mundo.Destravar()

	select {
	case r1 := <-resCh:
		s1 := jsonDe(r1)
		if !strings.Contains(s1, "horas cheias") {
			t.Fatalf("aguardar não devolveu evento de fôlego: %s", s1)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("aguardar não acordou com o evento folego")
	}

	// 3. Schema e execução de sem_folego: "minimo".
	tl := jsonDe(mcpCall(t, st.http, chave, "tools/list", map[string]any{}))
	if !strings.Contains(tl, `"minimo"`) {
		t.Fatalf("tools/list com fôlego deveria listar sem_folego=minimo: %s", tl)
	}
	ex := jsonDe(mcpCall(t, st.http, chave, "tools/call", map[string]any{
		"name": "executar_plano",
		"arguments": map[string]any{
			"intencao":   "testar minimo",
			"sem_folego": "minimo",
			"passos":     []any{map[string]any{"acao": "coletar", "alvo": "pinheiro", "quantidade": 5}},
		},
	}))
	if !strings.Contains(ex, `"iniciado":true`) {
		t.Fatalf("executar_plano com sem_folego=minimo falhou: %s", ex)
	}
}

func TestMCPLeiturasForaDaTravaDoMundo(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "leituras-mcp.db")
	banco, err := jogo.Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{
		Agora:      time.Now().UnixMilli(),
		Eventos:    true,
		Conquistas: jogo.FaseMostrar,
		Folego:     true,
	})
	srv := NewServidor(mundo, banco, jogo.NewMoradores(mundo, banco, 1), Config{
		Host:  "127.0.0.1",
		Porta: 0,
	})
	h := httptest.NewServer(http.HandlerFunc(srv.handler))
	defer func() {
		h.Close()
		srv.Parar()
		_ = banco.Fechar()
	}()

	conta, ok, err := banco.CriarConta("LeitorMCP", "frase boa leitor mcp")
	if err != nil || !ok {
		t.Fatalf("CriarConta: %d %v %v", conta, ok, err)
	}
	chave, err := banco.GerarChave(conta)
	if err != nil {
		t.Fatal(err)
	}

	// Cria uma oferta no mercado para testar mercado(listar), mercado(listar, item), mercado(minhas) e conferir_plano.
	mundo.Travar()
	p := mundo.Entrar(conta)
	p.D.XP[jogo.PericiaCombate] = jogo.XpDoNivel(7)
	p.D.Mochila["pao"] = 5
	if r := mundo.Mercado.Anunciar(p, "pao", 2, 10); !r.Ok {
		mundo.Destravar()
		t.Fatalf("Anunciar: %s", r.Erro)
	}
	mundo.Destravar()

	chamadas := []struct {
		nome string
		args map[string]any
		quer string
	}{
		{"conquistas", map[string]any{"operacao": "ranking"}, "Ranking de conquistas"},
		{"conquistas", map[string]any{"operacao": "proximas"}, "conquistas"},
		{"eventos", map[string]any{"operacao": "ranking"}, "Contribuição da semana"},
		{"eventos", map[string]any{"operacao": "resultados"}, "Fragmentos de eco"},
		{"mercado", map[string]any{"operacao": "listar"}, "pao"},
		{"mercado", map[string]any{"operacao": "listar", "item": "pao"}, "À venda"},
		{"mercado", map[string]any{"operacao": "minhas"}, "vende pao"},
		{"conferir_plano", map[string]any{"passos": []any{map[string]any{"acao": "coletar", "alvo": "pinheiro", "quantidade": 5}}}, "pode começar"},
	}

	// Executa em paralelo para exercitar -race e leituras concorrentes no pool RO fora de m.mu.
	var wg sync.WaitGroup
	for _, tc := range chamadas {
		tc := tc
		wg.Add(1)
		go func() {
			defer wg.Done()
			res := jsonDe(mcpCall(t, h, chave, "tools/call", map[string]any{"name": tc.nome, "arguments": tc.args}))
			if strings.Contains(res, `"isError":true`) || !strings.Contains(res, tc.quer) {
				t.Errorf("%s(%v) inesperado: %s", tc.nome, tc.args, res)
			}
		}()
	}
	wg.Wait()

	// Verifica que /mercado.json e /api/eventos/ranking também funcionam fora da trava longa.
	for _, rota := range []string{"/mercado.json", "/api/eventos/ranking"} {
		resp, err := h.Client().Get(h.URL + rota)
		if err != nil {
			t.Fatalf("GET %s: %v", rota, err)
		}
		_, _ = io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s = %d", rota, resp.StatusCode)
		}
	}
}

func TestOAuthTokenRenovacoesValidasEmIPCompartilhado(t *testing.T) {
	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: time.Now().UnixMilli()})
	srv := NewServidor(mundo, banco, jogo.NewMoradores(mundo, banco, 0), Config{
		Host:         "0.0.0.0",
		Porta:        0,
		Proxy:        true,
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
	ipCompartilhado := "198.51.100.77"
	doJSON := func(rota string, corpo any, hdr map[string]string) (*http.Response, map[string]any) {
		b, _ := json.Marshal(corpo)
		req, _ := http.NewRequest(http.MethodPost, h.URL+rota, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Forwarded-For", ipCompartilhado)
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
	doForm := func(form url.Values) (*http.Response, map[string]any) {
		req, _ := http.NewRequest(http.MethodPost, h.URL+"/oauth/token", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("X-Forwarded-For", ipCompartilhado)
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

	redirect := "https://cliente.exemplo.com/cb"
	_, reg := doJSON("/oauth/registrar", map[string]any{
		"client_name": "ConectorHospedado", "redirect_uris": []string{redirect},
	}, nil)
	clientID := reg["client_id"].(string)

	_, contaResp := doJSON("/api/registrar", map[string]any{
		"nome": "SharedIP", "senha": "frase boa ip compartilhado",
	}, nil)
	sessHdr := map[string]string{"Authorization": "Bearer " + contaResp["token"].(string)}

	verifier := strings.Repeat("s", 43)
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	q := url.Values{
		"client_id":             {clientID},
		"redirect_uri":          {redirect},
		"response_type":         {"code"},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
		"scope":                 {"vale:ler"},
		"resource":              {"https://vale.exemplo.com/mcp"},
	}
	rAuth, err := cli.Get(h.URL + "/oauth/autorizar?" + q.Encode())
	if err != nil || rAuth.StatusCode != 302 {
		t.Fatalf("autorizar: %v %d", err, rAuth.StatusCode)
	}
	rAuth.Body.Close()
	loc, _ := url.Parse(rAuth.Header.Get("Location"))
	_, cons := doJSON("/api/oauth/consentir", map[string]any{"pedido": loc.Query().Get("pedido"), "sim": true}, sessHdr)
	retU, _ := url.Parse(cons["ir"].(string))

	resp, tok := doForm(url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {clientID},
		"redirect_uri":  {redirect},
		"code":          {retU.Query().Get("code")},
		"code_verifier": {verifier},
		"resource":      {"https://vale.exemplo.com/mcp"},
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("trocar code: %d %v", resp.StatusCode, tok)
	}
	rt := tok["refresh_token"].(string)

	// Mais de limiteOAuthToken (120) renovações legítimas seguidas no mesmo IP devem passar com 200 OK.
	for i := 0; i < limiteOAuthToken+10; i++ {
		r, body := doForm(url.Values{
			"grant_type":    {"refresh_token"},
			"client_id":     {clientID},
			"refresh_token": {rt},
		})
		if r.StatusCode != http.StatusOK {
			t.Fatalf("renovação válida #%d em IP compartilhado falhou: %d %v", i+1, r.StatusCode, body)
		}
		rt = body["refresh_token"].(string)
	}
}
