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

func subirTesteConquistas(t *testing.T, arq string, fase jogo.FaseConquistas, eventos bool) (*Servidor, *jogo.Banco, *httptest.Server, func()) {
	t.Helper()
	banco, err := jogo.Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{
		Agora: time.Now().UnixMilli(), Eventos: eventos, Conquistas: fase,
	})
	srv := NewServidor(mundo, banco, jogo.NewMoradores(mundo, banco, 2), Config{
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
	fechar := func(salvar bool) {
		close(parar)
		<-feito
		h.Close()
		srv.Parar()
		if salvar {
			srv.mundo.Travar()
			srv.mundo.SalvarTudo()
			srv.mundo.Destravar()
		}
		_ = banco.Fechar()
	}
	return srv, banco, h, func() { fechar(false) }
}

func httpJSONReq(t *testing.T, h *httptest.Server, metodo, rota string, corpo any, hdr map[string]string) (*http.Response, map[string]any) {
	t.Helper()
	var r io.Reader
	if corpo != nil {
		b, _ := json.Marshal(corpo)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(metodo, h.URL+rota, r)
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

func mcpCall(t *testing.T, h *httptest.Server, chave string, method string, params any) map[string]any {
	t.Helper()
	_, out := httpJSONReq(t, h, "POST", "/mcp", map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": method, "params": params,
	}, map[string]string{"Authorization": "Bearer " + chave})
	return out
}

func conectarWSConq(t *testing.T, h *httptest.Server, hdr http.Header, entrar map[string]any) (*websocket.Conn, map[string]any, func(func(map[string]any) bool, time.Duration) map[string]any) {
	t.Helper()
	u, _ := url.Parse(h.URL)
	u.Scheme = "ws"
	u.Path = "/ws"
	ws, _, err := websocket.DefaultDialer.Dial(u.String(), hdr)
	if err != nil {
		t.Fatalf("dial ws: %v", err)
	}
	msgs := make(chan map[string]any, 256)
	go func() {
		for {
			_, raw, err := ws.ReadMessage()
			if err != nil {
				close(msgs)
				return
			}
			var m map[string]any
			if json.Unmarshal(raw, &m) == nil {
				msgs <- m
			}
		}
	}()
	ate := func(pred func(map[string]any) bool, wait time.Duration) map[string]any {
		timer := time.NewTimer(wait)
		defer timer.Stop()
		for {
			select {
			case m, ok := <-msgs:
				if !ok {
					t.Fatal("ws fechou antes da mensagem esperada")
				}
				if pred(m) {
					return m
				}
			case <-timer.C:
				t.Fatal("timeout esperando mensagem ws")
			}
		}
	}
	if err := ws.WriteJSON(entrar); err != nil {
		t.Fatal(err)
	}
	mundo := ate(func(m map[string]any) bool { return m["t"] == "mundo" }, 10*time.Second)
	ate(func(m map[string]any) bool { return m["t"] == "eu" }, 10*time.Second)
	return ws, mundo, ate
}

func TestServidorConquistasFluxoCompleto(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "vale.db")
	banco, err := jogo.Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	w := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: time.Now().UnixMilli(), Conquistas: jogo.FaseContar})
	anaID, _, _ := banco.CriarConta("Ana", "senha-de-teste")
	biaID, _, _ := banco.CriarConta("Bia", "senha-de-teste")
	ana, bia := w.Entrar(anaID), w.Entrar(biaID)
	w.Conectar(ana)
	w.Conectar(bia)
	w.Tick(w.Agora + jogo.TICK)
	ana.D.Feitos.N["coleta:pinheiro"] = jogo.Contador{2999, 0, 0, 0}
	for _, r := range w.Recursos {
		if r.Tipo == "pinheiro" && w.Mapa.Livre(r.X+1, r.Y) {
			ana.D.X = r.X + 1
			ana.D.Y = r.Y
			break
		}
	}
	w.MarcarDBSujo(ana)
	w.SalvarTudo()
	tok, _ := banco.CriarSessao(anaID)
	chave, _ := banco.GerarChave(anaID)
	_ = banco.Fechar()

	// 1. CONQUISTAS=0
	_, _, h0, stop0 := subirTesteConquistas(t, arq, jogo.FaseDesligada, false)
	if r, _ := httpJSONReq(t, h0, "GET", "/api/conquistas", nil, nil); r.StatusCode != 404 {
		t.Fatalf("desligado /api/conquistas: %d", r.StatusCode)
	}
	if r, _ := httpJSONReq(t, h0, "GET", "/api/conquistas/ranking", nil, nil); r.StatusCode != 404 {
		t.Fatalf("desligado /api/conquistas/ranking: %d", r.StatusCode)
	}
	tools0 := mcpCall(t, h0, chave, "tools/list", nil)["result"].(map[string]any)["tools"].([]any)
	if len(tools0) != 12 {
		t.Fatalf("desligado mcp tools=%d, want 12", len(tools0))
	}
	ws0, m0, _ := conectarWSConq(t, h0, nil, map[string]any{"t": "entrar", "token": tok})
	if m0["conquistas"] != false {
		t.Fatalf("mundo.conquistas deveria ser false: %v", m0["conquistas"])
	}
	ws0.Close()
	stop0()

	// 2. CONQUISTAS=1
	_, _, h1, stop1 := subirTesteConquistas(t, arq, jogo.FaseMostrar, false)
	ws1, m1, ate1 := conectarWSConq(t, h1, nil, map[string]any{"t": "entrar", "token": tok})
	if m1["conquistas"] != true {
		t.Fatalf("mundo.conquistas deveria ser true: %v", m1["conquistas"])
	}
	_ = ws1.WriteJSON(map[string]any{"t": "plano", "plano": map[string]any{
		"passos": []any{map[string]any{"acao": "coletar", "alvo": "pinheiro", "quantidade": 3}}, "repetir": 1,
	}})
	aviso := ate1(func(m map[string]any) bool { return m["t"] == "evento" && m["tipo"] == "conquista" }, 30*time.Second)
	if !strings.Contains(aviso["texto"].(string), "Conquista comum: Cheiro de resina") {
		t.Fatalf("aviso inesperado: %v", aviso)
	}
	_ = ws1.WriteJSON(map[string]any{"t": "conquistas"})
	meu := ate1(func(m map[string]any) bool { return m["t"] == "conquistas" }, 10*time.Second)
	if meu["total"] != float64(1) || meu["disponiveis"] != float64(170) || meu["novas"] != float64(1) {
		t.Fatalf("pessoal inesperado: total=%v disp=%v novas=%v", meu["total"], meu["disponiveis"], meu["novas"])
	}
	_ = ws1.WriteJSON(map[string]any{"t": "conquistas", "vistas": true})
	if v := ate1(func(m map[string]any) bool { return m["t"] == "conquistas" }, 10*time.Second); v["novas"] != float64(0) {
		t.Fatalf("vistas não zerou: %v", v["novas"])
	}
	_ = ws1.WriteJSON(map[string]any{"t": "conquistas", "destaque": []string{"a", "b", "c", "d"}})
	ate1(func(m map[string]any) bool { return m["t"] == "erro" }, 10*time.Second)

	rCat, cat := httpJSONReq(t, h1, "GET", "/api/conquistas", nil, nil)
	if rCat.StatusCode != 200 || cat["total"] != float64(170) {
		t.Fatalf("catálogo inesperado: %d %v", rCat.StatusCode, cat["total"])
	}
	rRk, rk := httpJSONReq(t, h1, "GET", "/api/conquistas/ranking?ordem=pontos&modo=h&familia=coleta&raridade=comum", nil, map[string]string{"Authorization": "Bearer " + tok})
	if rRk.StatusCode != 200 || len(rk["linhas"].([]any)) != 1 || rk["voce"] == nil {
		t.Fatalf("ranking inesperado: %d %v", rRk.StatusCode, rk)
	}
	for _, q := range []string{"ordem=ouro", "modo=m", "modo=toString", "familia=x", "raridade=constructor"} {
		if r, _ := httpJSONReq(t, h1, "GET", "/api/conquistas/ranking?"+q, nil, nil); r.StatusCode != 400 {
			t.Fatalf("query ruim %s: status=%d", q, r.StatusCode)
		}
	}
	if r, _ := httpJSONReq(t, h1, "POST", "/api/conquistas", map[string]any{}, nil); r.StatusCode != 405 {
		t.Fatalf("POST /api/conquistas=%d", r.StatusCode)
	}
	if resp, err := h1.Client().Get(h1.URL + "/conquistas.js"); err != nil || resp.StatusCode != 200 {
		t.Fatalf("/conquistas.js falhou: %v", err)
	} else {
		resp.Body.Close()
	}

	tools1 := mcpCall(t, h1, chave, "tools/list", nil)["result"].(map[string]any)["tools"].([]any)
	if len(tools1) != 13 {
		t.Fatalf("ligado mcp tools=%d, want 13", len(tools1))
	}
	resObt := mcpCall(t, h1, chave, "tools/call", map[string]any{"name": "conquistas", "arguments": map[string]any{"operacao": "obtidas"}})["result"].(map[string]any)
	txtObt := resObt["content"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(txtObt, "[Comum] Cheiro de resina: obtida, modo Manual") {
		t.Fatalf("mcp obtidas inesperado: %s", txtObt)
	}
	resDar := mcpCall(t, h1, chave, "tools/call", map[string]any{"name": "conquistas", "arguments": map[string]any{"operacao": "dar"}})["result"].(map[string]any)
	if resDar["isError"] != true {
		t.Fatalf("operacao dar deveria dar isError: %+v", resDar)
	}
	ws1.Close()
	stop1()

	// 3. Reinício sem salvar na saída preserva conquista e não duplica.
	_, _, h2, stop2 := subirTesteConquistas(t, arq, jogo.FaseMostrar, false)
	ws2, _, ate2 := conectarWSConq(t, h2, nil, map[string]any{"t": "entrar", "token": tok})
	_ = ws2.WriteJSON(map[string]any{"t": "conquistas"})
	dep := ate2(func(m map[string]any) bool { return m["t"] == "conquistas" }, 10*time.Second)
	if dep["total"] != float64(1) || dep["novas"] != float64(0) {
		t.Fatalf("pós-reinício inesperado: %v %v", dep["total"], dep["novas"])
	}
	ws2.Close()
	stop2()

	bCheck, err := jogo.Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	defer bCheck.Fechar()
	var cnt int
	var ic string
	_ = bCheck.DB.QueryRow(`SELECT COUNT(*) FROM conquistas`).Scan(&cnt)
	_ = bCheck.DB.QueryRow(`PRAGMA integrity_check`).Scan(&ic)
	if cnt != 1 || ic != "ok" {
		t.Fatalf("integridade falhou: cnt=%d ic=%s", cnt, ic)
	}
}

func TestServidorConquistasCookieEEventos(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "vale-ce.db")
	banco, err := jogo.Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	t0 := time.Now().UnixMilli()
	conta, _, _ := banco.CriarConta("Ana", "senha-de-teste")
	w := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: t0})
	w.Entrar(conta)
	w.SalvarTudo()
	chave, _ := banco.GerarChave(conta)
	_ = banco.GravarOcorrencia(jogo.LinhaOcorrencia{
		ID: "lobo_alfa:1", Modelo: "lobo_alfa", Categoria: "minichefe",
		Inicio: t0 - 1000, Fim: &t0, Estado: "concluida", Fase: 3, Semana: jogo.SemanaDe(t0), Salvo: t0, Dados: "{}",
	})
	_ = banco.RegistrarParticipacao(jogo.LinhaParticipacao{
		Ocorrencia: "lobo_alfa:1", Conta: conta, Nivel: 12, Contribuicao: 1, Desempenho: 1,
		Modo: "misto", Modos: `{"h":0.5,"r":0.5,"a":0}`, Mortes: 0, Elegivel: 1, Pontos: 24,
	})
	_ = banco.Fechar()

	// CONQUISTAS=1 e EVENTOS=1
	_, _, h1, stop1 := subirTesteConquistas(t, arq, jogo.FaseMostrar, true)
	r, body := httpJSONReq(t, h1, "POST", "/api/entrar", map[string]any{"nome": "Ana", "senha": "senha-de-teste", "cookie": true}, map[string]string{"Origin": h1.URL})
	if r.StatusCode != 200 {
		t.Fatalf("entrar cookie: %d %v", r.StatusCode, body)
	}
	if _, temTok := body["token"]; temTok {
		t.Fatal("cookie=true não deveria devolver token no body")
	}
	setCookie := r.Header.Get("Set-Cookie")
	if !strings.Contains(strings.ToLower(setCookie), "httponly") {
		t.Fatalf("esperava HttpOnly: %s", setCookie)
	}
	cookieVal := strings.SplitN(setCookie, ";", 2)[0]
	wsHdr := http.Header{"Cookie": {cookieVal}, "Origin": {h1.URL}}
	ws, mundo, ate := conectarWSConq(t, h1, wsHdr, map[string]any{"t": "entrar"})
	if mundo["conquistas"] != true || mundo["eventos"] == nil {
		t.Fatalf("mundo deveria ter conquistas e eventos")
	}
	ate(func(m map[string]any) bool { return m["t"] == "evento" && m["tipo"] == "conquista" }, 10*time.Second)
	_ = ws.WriteJSON(map[string]any{"t": "conquistas"})
	meu := ate(func(m map[string]any) bool { return m["t"] == "conquistas" }, 10*time.Second)
	if meu["disponiveis"] != float64(176) {
		t.Fatalf("disponiveis=%v want 176", meu["disponiveis"])
	}
	ws.Close()
	tools := mcpCall(t, h1, chave, "tools/list", nil)["result"].(map[string]any)["tools"].([]any)
	if len(tools) != 14 {
		t.Fatalf("conquistas+eventos mcp tools=%d want 14", len(tools))
	}
	stop1()

	// Só CONQUISTAS=1 (EVENTOS=0): 13 tools e 170 no catálogo.
	_, _, h2, stop2 := subirTesteConquistas(t, arq, jogo.FaseMostrar, false)
	tools2 := mcpCall(t, h2, chave, "tools/list", nil)["result"].(map[string]any)["tools"].([]any)
	if len(tools2) != 13 {
		t.Fatalf("só conquistas mcp tools=%d want 13", len(tools2))
	}
	if _, cat2 := httpJSONReq(t, h2, "GET", "/api/conquistas", nil, nil); cat2["total"] != float64(170) {
		t.Fatalf("cat2 total=%v want 170", cat2["total"])
	}
	stop2()

	// Tudo desligado: 12 tools.
	_, _, h3, stop3 := subirTesteConquistas(t, arq, jogo.FaseDesligada, false)
	tools3 := mcpCall(t, h3, chave, "tools/list", nil)["result"].(map[string]any)["tools"].([]any)
	if len(tools3) != 12 {
		t.Fatalf("tudo desligado mcp tools=%d want 12", len(tools3))
	}
	stop3()
}
