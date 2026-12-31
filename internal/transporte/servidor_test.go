package transporte

// Porte de test/servidor.test.ts: integração HTTP + WebSocket + MCP.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	"github.com/gorilla/websocket"
)

type servidorTeste struct {
	t     *testing.T
	srv   *Servidor
	http  *httptest.Server
	parar chan struct{}
	feito chan struct{}
}

func novoServidorTeste(t *testing.T) *servidorTeste {
	t.Helper()
	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatalf("abrir banco: %v", err)
	}
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: time.Now().UnixMilli()})
	povo := jogo.NewMoradores(mundo, banco, 2)
	srv := NewServidor(mundo, banco, povo, Config{
		Host:         "127.0.0.1",
		Porta:        0,
		CodigoFonte:  "https://example.com/vale",
		LimiteContas: 14,
	})
	h := httptest.NewServer(http.HandlerFunc(srv.handler))
	st := &servidorTeste{t: t, srv: srv, http: h, parar: make(chan struct{}), feito: make(chan struct{})}
	go func() {
		defer close(st.feito)
		tk := time.NewTicker(25 * time.Millisecond)
		defer tk.Stop()
		for {
			select {
			case <-st.parar:
				return
			case <-tk.C:
				srv.mundo.Travar()
				srv.mundo.Tick(time.Now().UnixMilli())
				srv.rede.transmitir()
				srv.mundo.Destravar()
			}
		}
	}()
	t.Cleanup(func() {
		close(st.parar)
		<-st.feito
		h.Close()
		srv.Parar()
		srv.mundo.Travar()
		srv.mundo.SalvarTudo()
		srv.mundo.Destravar()
		_ = banco.Fechar()
	})
	return st
}

func (st *servidorTeste) req(metodo, rota string, corpo any, hdr map[string]string) (*http.Response, []byte) {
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
	resp, err := st.http.Client().Do(req)
	if err != nil {
		st.t.Fatalf("do %s %s: %v", metodo, rota, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, b
}

func (st *servidorTeste) jsonReq(metodo, rota string, corpo any, token string) (*http.Response, map[string]any) {
	hdr := map[string]string{}
	if token != "" {
		hdr["Authorization"] = "Bearer " + token
	}
	resp, b := st.req(metodo, rota, corpo, hdr)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	return resp, m
}

func TestServidorIntegracao(t *testing.T) {
	st := novoServidorTeste(t)
	ap := []int{0, 0, 0, 0, 0, 0, 0, 0, 0}

	var token, nome string
	var chave string

	t.Run("contas", func(t *testing.T) {
		resp, m := st.jsonReq("POST", "/api/registrar", map[string]any{"nome": "Teste", "senha": "senha-de-teste", "aparencia": ap}, "")
		if resp.StatusCode != 200 || m["token"] == nil || m["nome"] != "Teste" {
			t.Fatalf("registrar: %d %v", resp.StatusCode, m)
		}
		token = m["token"].(string)
		nome = m["nome"].(string)

		resp, _ = st.jsonReq("POST", "/api/registrar", map[string]any{"nome": "Teste", "senha": "senha-de-teste"}, "")
		if resp.StatusCode != 409 {
			t.Fatalf("nome repetido: %d", resp.StatusCode)
		}
		resp, _ = st.jsonReq("POST", "/api/registrar", map[string]any{"nome": "<b>", "senha": "senha-de-teste"}, "")
		if resp.StatusCode != 400 {
			t.Fatalf("nome inválido: %d", resp.StatusCode)
		}
		resp, _ = st.jsonReq("POST", "/api/registrar", map[string]any{"nome": "Curta", "senha": "123"}, "")
		if resp.StatusCode != 400 {
			t.Fatalf("senha curta: %d", resp.StatusCode)
		}
		resp, _ = st.jsonReq("POST", "/api/entrar", map[string]any{"nome": "Teste", "senha": "errada"}, "")
		if resp.StatusCode != 401 {
			t.Fatalf("senha errada: %d", resp.StatusCode)
		}
		resp, m = st.jsonReq("POST", "/api/entrar", map[string]any{"nome": "Teste", "senha": "senha-de-teste"}, "")
		if resp.StatusCode != 200 || m["token"] == nil {
			t.Fatalf("entrar: %d %v", resp.StatusCode, m)
		}
		// aparência inválida (9 e 10 campos)
		resp, _ = st.jsonReq("POST", "/api/registrar", map[string]any{
			"nome": "Bela", "senha": "senha-de-teste", "aparencia": []int{99, 0, 0, 0, 0, 0, 0, 0, 0},
		}, "")
		if resp.StatusCode != 400 {
			t.Fatalf("aparência inválida: %d", resp.StatusCode)
		}
		resp, _ = st.jsonReq("POST", "/api/registrar", map[string]any{
			"nome": "Bela", "senha": "senha-de-teste", "aparencia": []int{0, 0, 0, 0, 0, 0, 0, 0, 0, 99},
		}, "")
		if resp.StatusCode != 400 {
			t.Fatalf("aparência 10 campos inválida (corDetalhe): %d", resp.StatusCode)
		}
		resp, _ = st.jsonReq("POST", "/api/registrar", map[string]any{
			"nome": "Bela", "senha": "senha-de-teste", "aparencia": []int{0, 0, 0, 0, 0, 0, 0, 0},
		}, "")
		if resp.StatusCode != 400 {
			t.Fatalf("aparência 8 campos deveria falhar: %d", resp.StatusCode)
		}
		resp, _ = st.jsonReq("POST", "/api/registrar", map[string]any{
			"nome": "Bela", "senha": "senha-de-teste", "aparencia": map[string]any{"detalhe": 1, "corDetalhe": 2},
		}, "")
		if resp.StatusCode != 400 {
			t.Fatalf("aparência com apelido duplicado deveria falhar: %d", resp.StatusCode)
		}
		resp, _ = st.jsonReq("POST", "/api/registrar", map[string]any{
			"nome": "Bela", "senha": "senha-de-teste", "aparencia": map[string]any{strings.Repeat("k", 49): 0},
		}, "")
		if resp.StatusCode != 400 {
			t.Fatalf("aparência com chave >48 deveria falhar: %d", resp.StatusCode)
		}
		resp, _ = st.jsonReq("POST", "/api/registrar", map[string]any{
			"nome": "Bela", "senha": "senha-de-teste", "aparencia": map[string]any{"cor_detalhe": strings.Repeat("a", 49)},
		}, "")
		if resp.StatusCode != 400 {
			t.Fatalf("aparência com valor >48 deveria falhar: %d", resp.StatusCode)
		}
		if _, ok := aparenciaDoJSON(map[string]any{"cor_detalhe": "turquesa"}); !ok {
			t.Fatalf("apelido único válido deveria ser aceito")
		}
		if _, ok := aparenciaDoJSON(map[string]any{"-cor-detalhe-": "turquesa"}); ok {
			t.Fatalf("chave com hífens externos não deve passar validação")
		}
		if ap, ok := aparenciaDoJSON(map[string]any{"traje": "tu\u0301nica"}); !ok || (*ap)[6] != 0 {
			t.Fatalf("NFD válido deveria ser aceito: ok=%v ap=%v", ok, ap)
		}
		if _, ok := aparenciaDoJSON(map[string]any{"corDetalhe": 1e30}); ok {
			t.Fatalf("float fora de faixa 1e30 deve ser rejeitado")
		}
		if ap, ok := aparenciaDoJSON([]any{1, 2, 3, 4, 5, 0, 1, 2, 3}); !ok || len(*ap) != len(jogo.CAMPOS) || (*ap)[9] != 0 {
			t.Fatalf("array legado de 9 campos deveria ser aceito: ok=%v ap=%v", ok, ap)
		}
		// corpo inválido e método errado
		req, _ := http.NewRequest("POST", st.http.URL+"/api/registrar", strings.NewReader("{x"))
		req.Header.Set("Content-Type", "application/json")
		r2, err := st.http.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		r2.Body.Close()
		if r2.StatusCode != 400 {
			t.Fatalf("json inválido: %d", r2.StatusCode)
		}
		resp, _ = st.req("GET", "/api/registrar", nil, nil)
		if resp.StatusCode != 405 {
			t.Fatalf("GET registrar: %d", resp.StatusCode)
		}
		resp, _ = st.req("POST", "/api/registrar", map[string]any{"nome": "Teste", "senha": "senha-de-teste"}, map[string]string{"Content-Type": "text/plain"})
		if resp.StatusCode != 415 {
			t.Fatalf("content-type: %d", resp.StatusCode)
		}
	})

	t.Run("host recusado", func(t *testing.T) {
		req, _ := http.NewRequest("GET", st.http.URL+"/api/estado", nil)
		req.Host = "malicioso.example"
		resp, err := st.http.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != 403 {
			t.Fatalf("host estranho: %d", resp.StatusCode)
		}
	})

	t.Run("estáticos e segurança", func(t *testing.T) {
		resp, b := st.req("GET", "/", nil, nil)
		if resp.StatusCode != 200 || !strings.Contains(resp.Header.Get("Content-Security-Policy"), "frame-ancestors 'none'") {
			t.Fatalf("index: %d csp=%q", resp.StatusCode, resp.Header.Get("Content-Security-Policy"))
		}
		if resp.Header.Get("X-Content-Type-Options") != "nosniff" || resp.Header.Get("Referrer-Policy") != "no-referrer" {
			t.Fatalf("headers: %v", resp.Header)
		}
		if len(b) == 0 {
			t.Fatal("index vazio")
		}
		resp, _ = st.req("GET", "/nao-existe.js", nil, nil)
		if resp.StatusCode != 404 {
			t.Fatalf("inexistente: %d", resp.StatusCode)
		}
		resp, _ = st.req("POST", "/", nil, nil)
		if resp.StatusCode != 404 {
			t.Fatalf("POST index: %d", resp.StatusCode)
		}
		resp, _ = st.jsonReq("POST", "/api/nao-existe", map[string]any{}, token)
		if resp.StatusCode != 404 {
			t.Fatalf("api inexistente: %d", resp.StatusCode)
		}
	})

	t.Run("licença /codigo", func(t *testing.T) {
		cli := &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}
		resp, err := cli.Get(st.http.URL + "/codigo")
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != 302 || resp.Header.Get("Location") != "https://example.com/vale" {
			t.Fatalf("codigo: %d %q", resp.StatusCode, resp.Header.Get("Location"))
		}
	})

	t.Run("wiki", func(t *testing.T) {
		resp, b := st.req("GET", "/wiki.json", nil, nil)
		if resp.StatusCode != 200 {
			t.Fatalf("wiki.json: %d", resp.StatusCode)
		}
		if resp.Header.Get("Cache-Control") != "no-cache" || resp.Header.Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("headers wiki: %v", resp.Header)
		}
		var w map[string]any
		if err := json.Unmarshal(b, &w); err != nil {
			t.Fatal(err)
		}
		if w["lado"] != float64(jogo.MAPA_LADO) {
			t.Fatalf("lado: %v", w["lado"])
		}
		for _, k := range []string{"lugares", "itens", "criaturas", "receitas", "textos"} {
			if w[k] == nil {
				t.Fatalf("falta %q no wiki", k)
			}
		}
		resp, _ = st.req("GET", "/wiki", nil, nil)
		if resp.StatusCode != 200 {
			t.Fatalf("/wiki: %d", resp.StatusCode)
		}
	})

	t.Run("privacidade e termos", func(t *testing.T) {
		resp, indexHTML := st.req("GET", "/", nil, nil)
		if resp.StatusCode != 200 || !strings.Contains(string(indexHTML), `href="/privacy"`) || !strings.Contains(string(indexHTML), `href="/terms"`) {
			t.Fatalf("página inicial deve trazer links para /privacy e /terms (status=%d)", resp.StatusCode)
		}
		for _, tc := range []struct {
			rota      string
			canonical string
			titulo    string
			trecho    string
		}{
			{"/privacy", "https://valedosecos.com/privacy", "Política de Privacidade", "Google API Services User Data Policy"},
			{"/terms", "https://valedosecos.com/terms", "Termos de Uso", "/privacy"},
		} {
			resp, b := st.req("GET", tc.rota, nil, nil)
			if resp.StatusCode != 200 {
				t.Fatalf("GET %s: %d", tc.rota, resp.StatusCode)
			}
			if !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") {
				t.Fatalf("%s content-type=%q", tc.rota, resp.Header.Get("Content-Type"))
			}
			if resp.Header.Get("X-Content-Type-Options") != "nosniff" || resp.Header.Get("Referrer-Policy") != "no-referrer" || !strings.Contains(resp.Header.Get("Content-Security-Policy"), "frame-ancestors 'none'") {
				t.Fatalf("%s headers de segurança ausentes: %v", tc.rota, resp.Header)
			}
			corpo := string(b)
			if strings.Contains(corpo, "noindex") {
				t.Fatalf("%s não deve conter noindex", tc.rota)
			}
			for _, esperado := range []string{tc.canonical, tc.titulo, tc.trecho, `href="/legal.css"`} {
				if !strings.Contains(corpo, esperado) {
					t.Errorf("%s não contém %q", tc.rota, esperado)
				}
			}
			respHead, bHead := st.req("HEAD", tc.rota, nil, nil)
			if respHead.StatusCode != 200 || len(bHead) != 0 {
				t.Fatalf("HEAD %s: status=%d len=%d", tc.rota, respHead.StatusCode, len(bHead))
			}
		}
		respCSS, css := st.req("GET", "/legal.css", nil, nil)
		if respCSS.StatusCode != 200 || !strings.HasPrefix(respCSS.Header.Get("Content-Type"), "text/css") || len(css) == 0 {
			t.Fatalf("/legal.css: status=%d ct=%q len=%d", respCSS.StatusCode, respCSS.Header.Get("Content-Type"), len(css))
		}
	})

	t.Run("aplicativo instalável", func(t *testing.T) {
		resp, b := st.req("GET", "/app.webmanifest", nil, nil)
		if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "application/manifest+json" {
			t.Fatalf("manifesto: %d %q", resp.StatusCode, resp.Header.Get("Content-Type"))
		}
		var m struct {
			Icons []struct{ Src, Sizes string }
		}
		if err := json.Unmarshal(b, &m); err != nil || len(m.Icons) == 0 {
			t.Fatalf("manifesto sem ícones: %v", err)
		}
		m.Icons = append(m.Icons, struct{ Src, Sizes string }{"/arte/icone-apple-180.png", "180x180"})
		for _, i := range m.Icons {
			resp, b := st.req("GET", i.Src, nil, nil)
			if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "image/png" {
				t.Fatalf("%s: %d %q", i.Src, resp.StatusCode, resp.Header.Get("Content-Type"))
			}
			c, err := png.DecodeConfig(bytes.NewReader(b))
			if err != nil || fmt.Sprintf("%dx%d", c.Width, c.Height) != i.Sizes {
				t.Fatalf("%s: %dx%d, manifesto diz %s (%v)", i.Src, c.Width, c.Height, i.Sizes, err)
			}
		}
	})

	t.Run("mercado.json", func(t *testing.T) {
		resp, b := st.req("GET", "/mercado.json", nil, nil)
		if resp.StatusCode != 200 {
			t.Fatalf("mercado.json: %d", resp.StatusCode)
		}
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		if m["precos"] == nil || m["resumo"] == nil {
			t.Fatalf("mercado.json: %v", m)
		}
	})

	t.Run("ranking", func(t *testing.T) {
		resp, _ := st.req("GET", "/api/ranking?lista=nada", nil, nil)
		if resp.StatusCode != 400 {
			t.Fatalf("lista inválida: %d", resp.StatusCode)
		}
		resp, _ = st.req("GET", "/api/ranking?modo=nada", nil, nil)
		if resp.StatusCode != 400 {
			t.Fatalf("modo inválido: %d", resp.StatusCode)
		}
		resp, m := st.jsonReq("GET", "/api/ranking?lista=geral", nil, token)
		if resp.StatusCode != 200 {
			t.Fatalf("ranking: %d", resp.StatusCode)
		}
		linhas, ok := m["linhas"].([]any)
		if !ok || m["total"] == nil {
			t.Fatalf("ranking sem forma esperada: %v", m)
		}
		// personagem sem XP não pontua e por isso não aparece.
		if len(linhas) != 0 {
			t.Fatalf("ranking deveria estar vazio sem XP: %v", linhas)
		}
	})

	t.Run("estado e sessão", func(t *testing.T) {
		resp, m := st.jsonReq("GET", "/api/estado", nil, "")
		if resp.StatusCode != 200 || m["humanos"] == nil || m["moradores"] == nil {
			t.Fatalf("estado: %d %v", resp.StatusCode, m)
		}
		resp, _ = st.jsonReq("POST", "/api/chave", map[string]any{}, "")
		if resp.StatusCode != 401 {
			t.Fatalf("chave sem sessão: %d", resp.StatusCode)
		}
		resp, m = st.jsonReq("POST", "/api/chave", map[string]any{}, token)
		if resp.StatusCode != 200 || m["chave"] == nil {
			t.Fatalf("gerar chave: %d %v", resp.StatusCode, m)
		}
		chave = m["chave"].(string)
	})

	t.Run("mcp", func(t *testing.T) {
		resp, _ := st.req("POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}, nil)
		if resp.StatusCode != 401 || resp.Header.Get("WWW-Authenticate") != "Bearer" {
			t.Fatalf("mcp sem chave: %d %q", resp.StatusCode, resp.Header.Get("WWW-Authenticate"))
		}
		resp, _ = st.req("GET", "/mcp", nil, map[string]string{"Authorization": "Bearer " + chave})
		if resp.StatusCode != 405 {
			t.Fatalf("mcp GET: %d", resp.StatusCode)
		}
		auth := map[string]string{"Authorization": "Bearer " + chave}

		// initialize
		resp, b := st.req("POST", "/mcp", map[string]any{
			"jsonrpc": "2.0", "id": 1, "method": "initialize",
			"params": map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "teste", "version": "1"}},
		}, auth)
		if resp.StatusCode != 200 {
			t.Fatalf("initialize: %d %s", resp.StatusCode, b)
		}
		var r map[string]any
		_ = json.Unmarshal(b, &r)
		res := r["result"].(map[string]any)
		if !strings.Contains(res["instructions"].(string), "Vale dos Ecos") {
			t.Fatalf("instructions: %v", res["instructions"])
		}

		// tools/list
		resp, b = st.req("POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"}, auth)
		_ = json.Unmarshal(b, &r)
		tools, _ := r["result"].(map[string]any)["tools"].([]any)
		nomes := map[string]bool{}
		for _, x := range tools {
			nomes[x.(map[string]any)["name"].(string)] = true
		}
		for _, n := range []string{"observar", "guia", "executar_plano", "aguardar", "falar", "grupo", "mercado", "contratos", "parar"} {
			if !nomes[n] {
				t.Fatalf("ferramenta %q ausente: %v", n, nomes)
			}
		}

		// notificação sem id -> 202
		resp, _ = st.req("POST", "/mcp", map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"}, auth)
		if resp.StatusCode != 202 {
			t.Fatalf("notificação: %d", resp.StatusCode)
		}

		chamar := func(nome string, args map[string]any, timeout time.Duration) (string, bool) {
			cli := &http.Client{Timeout: timeout}
			body, _ := json.Marshal(map[string]any{
				"jsonrpc": "2.0", "id": 9, "method": "tools/call",
				"params": map[string]any{"name": nome, "arguments": args},
			})
			req, _ := http.NewRequest("POST", st.http.URL+"/mcp", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+chave)
			r, err := cli.Do(req)
			if err != nil {
				t.Fatalf("mcp %s: %v", nome, err)
			}
			defer r.Body.Close()
			bb, _ := io.ReadAll(r.Body)
			var out map[string]any
			if err := json.Unmarshal(bb, &out); err != nil {
				t.Fatalf("mcp %s resposta: %v (%s)", nome, err, bb)
			}
			rr, _ := out["result"].(map[string]any)
			if rr == nil {
				t.Fatalf("mcp %s sem result: %s", nome, bb)
			}
			content, _ := rr["content"].([]any)
			txt := ""
			if len(content) > 0 {
				txt, _ = content[0].(map[string]any)["text"].(string)
			}
			isErr, _ := rr["isError"].(bool)
			return txt, isErr
		}

		// guia
		if txt, isErr := chamar("guia", map[string]any{"tema": "geral"}, 5*time.Second); isErr || !strings.Contains(txt, "Vale") {
			t.Fatalf("guia: isErr=%v txt=%q", isErr, txt)
		}
		// argumento inválido vira isError
		if _, isErr := chamar("guia", map[string]any{"tema": "nada"}, 5*time.Second); !isErr {
			t.Fatal("guia com tema inválido deveria falhar")
		}
		// observar
		if txt, isErr := chamar("observar", map[string]any{}, 5*time.Second); isErr || txt == "" {
			t.Fatalf("observar: isErr=%v txt=%q", isErr, txt)
		}
		// executar plano curto e aguardar
		txt, isErr := chamar("executar_plano", map[string]any{
			"intencao": "testar o servidor",
			"passos":   []any{map[string]any{"acao": "esperar", "segundos": 1}},
			"repetir":  1,
		}, 5*time.Second)
		if isErr {
			t.Fatalf("executar_plano: %s", txt)
		}
		txt, isErr = chamar("aguardar", map[string]any{"segundos": 10}, 20*time.Second)
		if isErr || !strings.Contains(txt, "Plano") {
			t.Fatalf("aguardar: isErr=%v txt=%q", isErr, txt)
		}
		// lote JSON-RPC
		resp, b = st.req("POST", "/mcp", []any{
			map[string]any{"jsonrpc": "2.0", "id": 11, "method": "ping"},
			map[string]any{"jsonrpc": "2.0", "id": 12, "method": "resources/list"},
		}, auth)
		if resp.StatusCode != 200 {
			t.Fatalf("lote: %d %s", resp.StatusCode, b)
		}
		var lote []any
		if err := json.Unmarshal(b, &lote); err != nil || len(lote) != 2 {
			t.Fatalf("lote resposta: %s", b)
		}
		// método desconhecido
		resp, b = st.req("POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 13, "method": "x/y"}, auth)
		_ = json.Unmarshal(b, &r)
		if r["error"] == nil {
			t.Fatalf("método desconhecido: %s", b)
		}
	})

	t.Run("chave revogada", func(t *testing.T) {
		resp, m := st.jsonReq("POST", "/api/chave/revogar", map[string]any{}, token)
		if resp.StatusCode != 200 || m["ok"] != true {
			t.Fatalf("revogar: %d %v", resp.StatusCode, m)
		}
		resp, _ = st.req("POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}, map[string]string{"Authorization": "Bearer " + chave})
		if resp.StatusCode != 401 {
			t.Fatalf("chave revogada: %d", resp.StatusCode)
		}
		// sair encerra a sessão
		resp, _ = st.jsonReq("POST", "/api/sair", map[string]any{}, token)
		if resp.StatusCode != 200 {
			t.Fatalf("sair: %d", resp.StatusCode)
		}
		resp, _ = st.jsonReq("POST", "/api/chave", map[string]any{}, token)
		if resp.StatusCode != 401 {
			t.Fatalf("sessão encerrada: %d", resp.StatusCode)
		}
		_ = nome
	})

	t.Run("websocket", func(t *testing.T) {
		u, _ := url.Parse(st.http.URL)
		u.Scheme = "ws"
		u.Path = "/ws"
		org := "http://" + u.Host

		// origem estranha recusada
		d := websocket.Dialer{}
		bad := "http://" + u.Host
		hdrBad := http.Header{"Origin": []string{"http://malicioso.example"}}
		if _, _, err := d.Dial(u.String(), hdrBad); err == nil {
			t.Fatal("origem estranha deveria ser recusada")
		}
		_ = bad

		c, _, err := websocket.DefaultDialer.Dial(u.String(), http.Header{"Origin": []string{org}})
		if err != nil {
			t.Fatalf("dial ws: %v", err)
		}
		defer c.Close()
		_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
		_, primeiro, err := c.ReadMessage()
		if err != nil {
			t.Fatalf("boas-vindas: %v", err)
		}
		var bem map[string]any
		if err := json.Unmarshal(primeiro, &bem); err != nil || bem["t"] != "mundo" {
			t.Fatalf("esperava mundo: %s", primeiro)
		}

		// entrar com token (a sessão anterior foi encerrada no teste de chave)
		_, m := st.jsonReq("POST", "/api/entrar", map[string]any{"nome": "Teste", "senha": "senha-de-teste"}, "")
		tok2, _ := m["token"].(string)
		if tok2 == "" {
			t.Fatalf("login para ws: %v", m)
		}
		_ = c.WriteJSON(map[string]any{"t": "entrar", "token": tok2})
		achou := false
		fim := time.Now().Add(5 * time.Second)
		for time.Now().Before(fim) {
			_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
			_, msg, err := c.ReadMessage()
			if err != nil {
				break
			}
			var x map[string]any
			_ = json.Unmarshal(msg, &x)
			if x["t"] == "entrou" {
				achou = true
				break
			}
		}
		if !achou {
			t.Fatal("não recebeu entrou")
		}
	})

	t.Run("limite de contas", func(t *testing.T) {
		ultimo := 0
		for i := 0; i < 16; i++ {
			resp, _ := st.jsonReq("POST", "/api/entrar", map[string]any{"nome": "Teste", "senha": "errada"}, "")
			ultimo = resp.StatusCode
			if ultimo == 429 {
				break
			}
		}
		if ultimo != 429 {
			t.Fatalf("limite de tentativas não atingido: %d", ultimo)
		}
	})

	t.Run("novidades http, mcp estruturado e ws", func(t *testing.T) {
		// Arquivos públicos novos.
		for _, rota := range []string{"/autorizar", "/sessao.js", "/arte/urso.png", "/arte/pessoa.bin"} {
			resp, b := st.req("GET", rota, nil, nil)
			if resp.StatusCode != 200 || len(b) == 0 {
				t.Fatalf("asset %s: status=%d len=%d", rota, resp.StatusCode, len(b))
			}
		}

		// Conta limpa para testar MCP estruturado e WS.
		banco2, err := jogo.Abrir(":memory:")
		if err != nil {
			t.Fatal(err)
		}
		mundo2 := jogo.NewMundo(banco2, &jogo.OpcoesMundo{Agora: time.Now().UnixMilli()})
		srv2 := NewServidor(mundo2, banco2, jogo.NewMoradores(mundo2, banco2, 0), Config{
			Host: "127.0.0.1", Porta: 0, CodigoFonte: "https://example.com/vale", LimiteContas: 50,
		})
		h2 := httptest.NewServer(http.HandlerFunc(srv2.handler))
		defer func() {
			h2.Close()
			srv2.Parar()
			_ = banco2.Fechar()
		}()
		postJSON := func(rota string, corpo any, bearer string) map[string]any {
			b, _ := json.Marshal(corpo)
			req, _ := http.NewRequest("POST", h2.URL+rota, bytes.NewReader(b))
			req.Header.Set("Content-Type", "application/json")
			if bearer != "" {
				req.Header.Set("Authorization", "Bearer "+bearer)
			}
			r, err := h2.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Body.Close()
			raw, _ := io.ReadAll(r.Body)
			var out map[string]any
			_ = json.Unmarshal(raw, &out)
			return out
		}
		reg := postJSON("/api/registrar", map[string]any{"nome": "Estrut", "senha": "frase boa estrut"}, "")
		tok := reg["token"].(string)
		ch := postJSON("/api/chave", map[string]any{}, tok)["chave"].(string)
		mcpCall := func(tool string, args map[string]any) map[string]any {
			out := postJSON("/mcp", map[string]any{
				"jsonrpc": "2.0", "id": 1, "method": "tools/call",
				"params": map[string]any{"name": tool, "arguments": args},
			}, ch)
			return out["result"].(map[string]any)
		}
		for _, tool := range []string{"observar", "objetivos"} {
			res := mcpCall(tool, map[string]any{})
			if res["structuredContent"] == nil {
				t.Fatalf("%s sem structuredContent: %v", tool, res)
			}
		}
		conf := mcpCall("conferir_plano", map[string]any{"passos": []any{map[string]any{"acao": "esperar", "segundos": 1}}})
		if conf["structuredContent"] == nil {
			t.Fatalf("conferir_plano sem structuredContent: %v", conf)
		}
		exec := mcpCall("executar_plano", map[string]any{
			"intencao": "estruturado", "passos": []any{map[string]any{"acao": "esperar", "segundos": 1}},
		})
		if exec["structuredContent"] == nil {
			t.Fatalf("executar_plano sem structuredContent: %v", exec)
		}
		ag := mcpCall("aguardar", map[string]any{"segundos": 2})
		if ag["structuredContent"] == nil {
			t.Fatalf("aguardar sem structuredContent: %v", ag)
		}

		// WS traz versao no mundo e responde rota, assumir e largar.
		u, _ := url.Parse(h2.URL)
		u.Scheme = "ws"
		u.Path = "/ws"
		c, _, err := websocket.DefaultDialer.Dial(u.String(), http.Header{"Origin": []string{h2.URL}})
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
		_, bemBytes, err := c.ReadMessage()
		if err != nil {
			t.Fatal(err)
		}
		var bem map[string]any
		_ = json.Unmarshal(bemBytes, &bem)
		if bem["versao"] == nil || bem["versao"] == "" {
			t.Fatalf("mundo sem versao: %v", bem)
		}
		_ = c.WriteJSON(map[string]any{"t": "entrar", "token": tok})
		_ = c.WriteJSON(map[string]any{"t": "rota"})
		_ = c.WriteJSON(map[string]any{"t": "assumir"})
		_ = c.WriteJSON(map[string]any{"t": "largar", "item": "tora", "quantidade": 1})
		achouRota := false
		fim := time.Now().Add(3 * time.Second)
		for time.Now().Before(fim) {
			_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
			_, msg, err := c.ReadMessage()
			if err != nil {
				break
			}
			var m map[string]any
			_ = json.Unmarshal(msg, &m)
			if m["t"] == "rota" {
				achouRota = true
				break
			}
		}
		if !achouRota {
			t.Fatal("WS não respondeu rota")
		}
	})
}
