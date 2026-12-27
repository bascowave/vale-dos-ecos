package transporte

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	"github.com/gorilla/websocket"
)

func TestServidorEventosLigadoEDesligado(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "ev.db")
	subir := func(ligado bool) (*Servidor, *jogo.Banco, *httptest.Server, func()) {
		banco, err := jogo.Abrir(arq)
		if err != nil {
			t.Fatal(err)
		}
		mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: time.Now().UnixMilli(), Eventos: ligado})
		srv := NewServidor(mundo, banco, jogo.NewMoradores(mundo, banco, 0), Config{
			Host: "127.0.0.1", Porta: 0, CodigoFonte: "https://example.com/vale", LimiteContas: 50,
		})
		h := httptest.NewServer(http.HandlerFunc(srv.handler))
		parar := make(chan struct{})
		feito := make(chan struct{})
		go func() {
			defer close(feito)
			tk := time.NewTicker(25 * time.Millisecond)
			defer tk.Stop()
			for {
				select {
				case <-parar:
					return
				case <-tk.C:
					srv.mundo.Travar()
					srv.mundo.Tick(time.Now().UnixMilli())
					srv.rede.transmitir()
					srv.mundo.Destravar()
				}
			}
		}()
		fechar := func() {
			close(parar)
			<-feito
			h.Close()
			srv.Parar()
			srv.mundo.Travar()
			srv.mundo.SalvarTudo()
			srv.mundo.Destravar()
			_ = banco.Fechar()
		}
		return srv, banco, h, fechar
	}

	// 1. Eventos ligados.
	srv, banco, h, fechar := subir(true)
	doJSON := func(base, metodo, rota string, corpo any, hdr map[string]string) (*http.Response, map[string]any) {
		var r io.Reader
		if corpo != nil {
			b, _ := json.Marshal(corpo)
			r = bytes.NewReader(b)
		}
		req, _ := http.NewRequest(metodo, base+rota, r)
		if corpo != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		for k, v := range hdr {
			req.Header.Set(k, v)
		}
		resp, err := h.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		var out map[string]any
		_ = json.Unmarshal(raw, &out)
		return resp, out
	}

	// Assets novos.
	for _, rota := range []string{"/arte/lobo_alfa.png", "/arte/espantalho.png", "/eventos.js", "/agenda.js", "/covil.js", "/cena.js", "/introducao.js", "/arte/introducao.png", "/arte/escora_viva.png", "/arte/covil_casulo.png", "/arte/covil_raiz.png", "/cenario.js", "/atmosfera.js", "/reflexo.js", "/arte/ruinas.png", "/itens.js", "/construcoes.js", "/arte/construcoes.png", "/arte/cenario.png", "/arte/natureza.png", "/arte/animado.png"} {
		resp, err := h.Client().Get(h.URL + rota)
		if err != nil || resp.StatusCode != 200 {
			t.Fatalf("asset %s falhou: err=%v status=%d", rota, err, resp.StatusCode)
		}
		resp.Body.Close()
	}

	// Registra conta e grava uma participação na semana atual.
	_, reg := doJSON(h.URL, "POST", "/api/registrar", map[string]any{"nome": "Teste", "senha": "frase forte eventos"}, nil)
	tok := reg["token"].(string)
	_, chBody := doJSON(h.URL, "POST", "/api/chave", map[string]any{}, map[string]string{"Authorization": "Bearer " + tok})
	chave := chBody["chave"].(string)
	contaID, _ := banco.ContaPorNome("Teste")
	srv.mundo.Travar()
	plTeste := srv.mundo.Entrar(contaID)
	plTeste.D.XP[jogo.PericiaCombate] = jogo.XpDoNivel(3)
	_ = banco.Salvar(contaID, plTeste.D)
	srv.mundo.Tick(srv.mundo.Agora)
	sem := srv.mundo.Eventos.Semana()
	inv := srv.mundo.Eventos.Atual(jogo.ModeloInvasaoPrado)
	if inv == nil {
		srv.mundo.Destravar()
		t.Fatal("invasao não agendada")
	}
	invID := inv.ID
	_ = banco.RegistrarParticipacao(jogo.LinhaParticipacao{
		Ocorrencia: invID, Conta: contaID, Nivel: 5, Contribuicao: 1, Desempenho: 1,
		Modo: "h", Modos: `{"h":1}`, Mortes: 0, Elegivel: 1, Pontos: 60,
	})
	// Perto da virada (segunda, 6h UTC) a próxima invasão já é da semana seguinte: traz para a atual.
	if _, err := banco.DB.Exec(`UPDATE ocorrencias SET semana = ? WHERE id = ?`, sem, invID); err != nil {
		srv.mundo.Destravar()
		t.Fatal(err)
	}
	srv.mundo.Destravar()

	// Ranking filtra, oculta conta e recusa parâmetros ruins.
	resp, rk := doJSON(h.URL, "GET", "/api/eventos/ranking", nil, nil)
	linhas, _ := rk["linhas"].([]any)
	if resp.StatusCode != 200 || len(linhas) != 1 {
		t.Fatalf("ranking eventos: %d %v", resp.StatusCode, rk)
	}
	l0 := linhas[0].(map[string]any)
	if l0["nome"] != "Teste" || l0["pontos"] != float64(60) || l0["conta"] != nil {
		t.Fatalf("linha ranking inesperada: %v", l0)
	}
	resp, rkEu := doJSON(h.URL, "GET", "/api/eventos/ranking?modo=h", nil, map[string]string{"Authorization": "Bearer " + tok})
	if resp.StatusCode != 200 || rkEu["voce"] == nil {
		t.Fatalf("ranking voce: %d %v", resp.StatusCode, rkEu)
	}
	for _, q := range []string{"?modo=m", "?modo=toString", "?faixa=constructor", "?semana=9"} {
		r, _ := doJSON(h.URL, "GET", "/api/eventos/ranking"+q, nil, nil)
		if r.StatusCode != 400 {
			t.Fatalf("filtro ruim %s deveria dar 400: %d", q, r.StatusCode)
		}
	}

	// WS traz eventos no mundo, ocorrencias e aceita participar/sair.
	u, _ := url.Parse(h.URL)
	u.Scheme = "ws"
	u.Path = "/ws"
	c, _, err := websocket.DefaultDialer.Dial(u.String(), http.Header{"Origin": []string{h.URL}})
	if err != nil {
		t.Fatal(err)
	}
	_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, bemBytes, err := c.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	var bem map[string]any
	_ = json.Unmarshal(bemBytes, &bem)
	if bem["eventos"] == nil {
		t.Fatalf("mundo sem eventos quando ligado: %v", bem)
	}
	_ = c.WriteJSON(map[string]any{"t": "entrar", "token": tok})
	_ = c.WriteJSON(map[string]any{"t": "evento", "op": "participar", "id": invID})
	achouIns := false
	fim := time.Now().Add(4 * time.Second)
	for time.Now().Before(fim) {
		_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
		_, msg, err := c.ReadMessage()
		if err != nil {
			break
		}
		var m map[string]any
		_ = json.Unmarshal(msg, &m)
		if m["t"] == "ocorrencias" {
			if seus, _ := m["seus"].([]any); len(seus) == 1 && seus[0] == invID {
				achouIns = true
				break
			}
		}
	}
	if !achouIns {
		t.Fatal("WS não confirmou inscrição em ocorrencias")
	}
	c.Close()

	// MCP com 13 ferramentas e ferramenta eventos readOnlyHint=true.
	authMCP := map[string]string{"Authorization": "Bearer " + chave}
	_, tl := doJSON(h.URL, "POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}, authMCP)
	tools := tl["result"].(map[string]any)["tools"].([]any)
	if len(tools) != 13 {
		t.Fatalf("esperava 13 ferramentas MCP, veio %d", len(tools))
	}
	_, guia := doJSON(h.URL, "POST", "/mcp", map[string]any{
		"jsonrpc": "2.0", "id": 2, "method": "tools/call",
		"params": map[string]any{"name": "guia", "arguments": map[string]any{"tema": "planos"}},
	}, authMCP)
	guiaTxt := guia["result"].(map[string]any)["content"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(guiaTxt, "evento{alvo") {
		t.Fatalf("guia(planos) sem eventos: %s", guiaTxt)
	}
	_, obs := doJSON(h.URL, "POST", "/mcp", map[string]any{
		"jsonrpc": "2.0", "id": 3, "method": "tools/call",
		"params": map[string]any{"name": "observar", "arguments": map[string]any{}},
	}, authMCP)
	obsTxt := obs["result"].(map[string]any)["content"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(obsTxt, "Eventos (ferramenta eventos)") {
		t.Fatalf("observar sem linha de eventos: %s", obsTxt)
	}
	_, nao := doJSON(h.URL, "POST", "/mcp", map[string]any{
		"jsonrpc": "2.0", "id": 4, "method": "tools/call",
		"params": map[string]any{"name": "executar_plano", "arguments": map[string]any{
			"intencao": "x", "passos": []any{map[string]any{"acao": "evento", "alvo": "lobo_alfa"}},
		}},
	}, authMCP)
	if nao["result"].(map[string]any)["isError"] != true {
		t.Fatalf("nível 1 não deveria entrar no Lobo Alfa: %v", nao)
	}
	fechar()

	// 2. Mesmo banco com eventos desligados: 12 ferramentas, sem eventos no mundo, ranking 404.
	_, _, hOff, fecharOff := subir(false)
	defer fecharOff()
	resp, _ = doJSON(hOff.URL, "GET", "/api/eventos/ranking", nil, nil)
	if resp.StatusCode != 404 {
		t.Fatalf("ranking eventos desligado deveria dar 404: %d", resp.StatusCode)
	}
	resp, _ = doJSON(hOff.URL, "GET", "/api/ranking", nil, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("ranking normal deveria dar 200: %d", resp.StatusCode)
	}
	_, tlOff := doJSON(hOff.URL, "POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}, authMCP)
	rawTools, _ := json.Marshal(tlOff["result"].(map[string]any)["tools"])
	toolsOff := tlOff["result"].(map[string]any)["tools"].([]any)
	if len(toolsOff) != 12 || strings.Contains(string(rawTools), "lobo_alfa") {
		t.Fatalf("desligado deveria ter 12 ferramentas sem lobo_alfa: len=%d", len(toolsOff))
	}
	u2, _ := url.Parse(hOff.URL)
	u2.Scheme = "ws"
	u2.Path = "/ws"
	c2, _, err := websocket.DefaultDialer.Dial(u2.String(), http.Header{"Origin": []string{hOff.URL}})
	if err != nil {
		t.Fatal(err)
	}
	defer c2.Close()
	_ = c2.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, bemOffBytes, err := c2.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	var bemOff map[string]any
	_ = json.Unmarshal(bemOffBytes, &bemOff)
	if _, tem := bemOff["eventos"]; tem {
		t.Fatalf("mundo não deveria trazer eventos desligados: %v", bemOff)
	}
	_ = c2.WriteJSON(map[string]any{"t": "entrar", "token": tok})
	_ = c2.WriteJSON(map[string]any{"t": "evento", "op": "participar", "id": invID})
	achouErro := false
	fim2 := time.Now().Add(3 * time.Second)
	for time.Now().Before(fim2) {
		_ = c2.SetReadDeadline(time.Now().Add(2 * time.Second))
		_, msg, err := c2.ReadMessage()
		if err != nil {
			break
		}
		var m map[string]any
		_ = json.Unmarshal(msg, &m)
		if m["t"] == "erro" && strings.Contains(m["texto"].(string), "desligados") {
			achouErro = true
			break
		}
	}
	if !achouErro {
		t.Fatal("WS desligado não devolveu erro claro")
	}
}
