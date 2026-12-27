package transporte

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	"github.com/gorilla/websocket"
)

func dialWSComCookie(t *testing.T, httpURL, origin, cookieKV, bearer string) *websocket.Conn {
	t.Helper()
	u, err := url.Parse(httpURL)
	if err != nil {
		t.Fatal(err)
	}
	u.Scheme = "ws"
	u.Path = "/ws"
	hdr := http.Header{"Origin": []string{origin}}
	if cookieKV != "" {
		hdr.Set("Cookie", cookieKV)
	}
	c, _, err := websocket.DefaultDialer.Dial(u.String(), hdr)
	if err != nil {
		t.Fatalf("dial ws: %v", err)
	}
	t.Cleanup(func() { c.Close() })
	_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, _, err := c.ReadMessage(); err != nil {
		t.Fatalf("boas-vindas ws: %v", err)
	}
	entrar := map[string]any{"t": "entrar"}
	if bearer != "" {
		entrar["token"] = bearer
	}
	if err := c.WriteJSON(entrar); err != nil {
		t.Fatalf("enviar entrar: %v", err)
	}
	fim := time.Now().Add(3 * time.Second)
	for time.Now().Before(fim) {
		_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
		_, raw, err := c.ReadMessage()
		if err != nil {
			t.Fatalf("esperando entrou: %v", err)
		}
		var m map[string]any
		_ = json.Unmarshal(raw, &m)
		if m["t"] == "entrou" {
			return c
		}
	}
	t.Fatal("ws não recebeu entrou")
	return nil
}

func esperarTipoWS(t *testing.T, c *websocket.Conn, tipo string, prazo time.Duration) bool {
	t.Helper()
	fim := time.Now().Add(prazo)
	for time.Now().Before(fim) {
		_ = c.SetReadDeadline(time.Now().Add(prazo))
		_, raw, err := c.ReadMessage()
		if err != nil {
			return false
		}
		var m map[string]any
		_ = json.Unmarshal(raw, &m)
		if m["t"] == tipo {
			return true
		}
	}
	return false
}

func TestTrocarSenhaFluxoCookieBearerEExpulsaoAbas(t *testing.T) {
	st := novoServidorTeste(t)
	org := st.http.URL

	// Conta principal com cookie A.
	resp, b := st.req("POST", "/api/registrar", map[string]any{
		"nome": "TrocaUser", "senha": "frase inicial segura", "cookie": true,
	}, map[string]string{"Origin": org})
	if resp.StatusCode != 200 {
		t.Fatalf("registrar cookie A: %d %s", resp.StatusCode, b)
	}
	cookieA := strings.SplitN(resp.Header.Get("Set-Cookie"), ";", 2)[0]

	// Segundo aparelho (cookie B) e terceiro cliente (Bearer C).
	resp, b = st.req("POST", "/api/entrar", map[string]any{
		"nome": "TrocaUser", "senha": "frase inicial segura", "cookie": true,
	}, map[string]string{"Origin": org})
	if resp.StatusCode != 200 {
		t.Fatalf("entrar cookie B: %d %s", resp.StatusCode, b)
	}
	cookieB := strings.SplitN(resp.Header.Get("Set-Cookie"), ";", 2)[0]

	resp, mC := st.jsonReq("POST", "/api/entrar", map[string]any{
		"nome": "TrocaUser", "senha": "frase inicial segura",
	}, "")
	if resp.StatusCode != 200 {
		t.Fatalf("entrar bearer C: %d %v", resp.StatusCode, mC)
	}
	tokenC := mC["token"].(string)

	// Chave de agente MCP não deve ser derrubada pela troca de senha.
	resp, mCh := st.jsonReq("POST", "/api/chave", map[string]any{}, tokenC)
	if resp.StatusCode != 200 {
		t.Fatalf("gerar chave: %d %v", resp.StatusCode, mCh)
	}
	chaveMCP := mCh["chave"].(string)

	// Outro jogador que NÃO deve ser afetado.
	resp, b = st.req("POST", "/api/registrar", map[string]any{
		"nome": "OutroJog", "senha": "outra frase forte", "cookie": true,
	}, map[string]string{"Origin": org})
	if resp.StatusCode != 200 {
		t.Fatalf("registrar outro: %d %s", resp.StatusCode, b)
	}
	cookieOutro := strings.SplitN(resp.Header.Get("Set-Cookie"), ";", 2)[0]

	wsA := dialWSComCookie(t, st.http.URL, org, cookieA, "")
	wsB := dialWSComCookie(t, st.http.URL, org, cookieB, "")
	wsC := dialWSComCookie(t, st.http.URL, org, "", tokenC)
	wsOutro := dialWSComCookie(t, st.http.URL, org, cookieOutro, "")

	// Validações negativas.
	resp, _ = st.req("POST", "/api/conta/senha", map[string]any{
		"senhaAtual": "frase inicial segura", "novaSenha": "outra senha muito boa",
	}, map[string]string{"Origin": org})
	if resp.StatusCode != 401 {
		t.Fatalf("sem sessão: %d, esperado 401", resp.StatusCode)
	}

	resp, _ = st.req("POST", "/api/conta/senha", map[string]any{
		"senhaAtual": "frase inicial segura", "novaSenha": "outra senha muito boa",
	}, map[string]string{"Origin": "https://malicioso.example", "Cookie": cookieA})
	if resp.StatusCode != 403 {
		t.Fatalf("outra origem: %d, esperado 403", resp.StatusCode)
	}

	resp, _ = st.req("POST", "/api/conta/senha", map[string]any{
		"senhaAtual": "frase inicial segura", "novaSenha": "123",
	}, map[string]string{"Origin": org, "Cookie": cookieA})
	if resp.StatusCode != 400 {
		t.Fatalf("nova senha curta: %d, esperado 400", resp.StatusCode)
	}

	resp, _ = st.req("POST", "/api/conta/senha", map[string]any{
		"senhaAtual": "frase inicial segura", "novaSenha": "frase inicial segura",
	}, map[string]string{"Origin": org, "Cookie": cookieA})
	if resp.StatusCode != 400 {
		t.Fatalf("nova senha igual à atual: %d, esperado 400", resp.StatusCode)
	}

	resp, _ = st.req("POST", "/api/conta/senha", map[string]any{
		"senhaAtual": "senha errada aqui", "novaSenha": "nova frase com acentuação!",
	}, map[string]string{"Origin": org, "Cookie": cookieA})
	if resp.StatusCode != 401 {
		t.Fatalf("senha atual errada: %d, esperado 401", resp.StatusCode)
	}

	// Troca válida via cookie mantendo o formato atual (espaços, acento e pontuação).
	novaSenha := "nova frase com acentuação!"
	resp, b = st.req("POST", "/api/conta/senha", map[string]any{
		"senhaAtual": "frase inicial segura", "novaSenha": novaSenha,
	}, map[string]string{"Origin": org, "Cookie": cookieA})
	if resp.StatusCode != 200 {
		t.Fatalf("trocar senha cookie: %d %s", resp.StatusCode, b)
	}
	var body map[string]any
	_ = json.Unmarshal(b, &body)
	if body["ok"] != true || body["token"] != nil {
		t.Fatalf("resposta cookie inesperada: %v", body)
	}
	setCookie := resp.Header.Get("Set-Cookie")
	if !strings.Contains(setCookie, "HttpOnly") || !strings.Contains(setCookie, "SameSite=Strict") {
		t.Fatalf("Set-Cookie inválido: %q", setCookie)
	}
	cookieNova := strings.SplitN(setCookie, ";", 2)[0]
	if cookieNova == cookieA || cookieNova == cookieB {
		t.Fatalf("cookie deveria ter sido rotacionado: %q", cookieNova)
	}

	// Todas as abas com sessões antigas recebem sessao_invalida imediatamente (sem esperar 30 s).
	for nomeAba, ws := range map[string]*websocket.Conn{"wsA": wsA, "wsB": wsB, "wsC": wsC} {
		if !esperarTipoWS(t, ws, "sessao_invalida", 2*time.Second) {
			t.Fatalf("%s não recebeu sessao_invalida imediatamente", nomeAba)
		}
	}

	// Outro jogador continua normalmente.
	if err := wsOutro.WriteJSON(map[string]any{"t": "rota"}); err != nil {
		t.Fatalf("escrever em wsOutro: %v", err)
	}
	if !esperarTipoWS(t, wsOutro, "rota", 2*time.Second) {
		t.Fatal("wsOutro foi desconectado indevidamente")
	}

	// Sessões antigas foram revogadas.
	for nomeSessao, hdr := range map[string]map[string]string{
		"cookieA": {"Origin": org, "Cookie": cookieA},
		"cookieB": {"Origin": org, "Cookie": cookieB},
		"tokenC":  {"Authorization": "Bearer " + tokenC},
	} {
		r, _ := st.req("POST", "/api/chave", map[string]any{}, hdr)
		if r.StatusCode != 401 {
			t.Fatalf("%s ainda válida: %d", nomeSessao, r.StatusCode)
		}
	}

	// Novo cookie funciona tanto no HTTP quanto em nova conexão WS.
	wsNova := dialWSComCookie(t, st.http.URL, org, cookieNova, "")
	if err := wsNova.WriteJSON(map[string]any{"t": "rota"}); err != nil {
		t.Fatalf("escrever em wsNova: %v", err)
	}
	if !esperarTipoWS(t, wsNova, "rota", 2*time.Second) {
		t.Fatal("wsNova não respondeu rota")
	}

	// Chave MCP continua funcionando normalmente.
	resp, _ = st.req("POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}, map[string]string{
		"Authorization": "Bearer " + chaveMCP,
	})
	if resp.StatusCode != 200 {
		t.Fatalf("chave MCP deveria continuar válida após troca de senha: %d", resp.StatusCode)
	}

	// Login antigo falha, login novo funciona.
	resp, _ = st.jsonReq("POST", "/api/entrar", map[string]any{"nome": "TrocaUser", "senha": "frase inicial segura"}, "")
	if resp.StatusCode != 401 {
		t.Fatalf("senha antiga ainda funciona: %d", resp.StatusCode)
	}
	resp, mLogin := st.jsonReq("POST", "/api/entrar", map[string]any{"nome": "TrocaUser", "senha": novaSenha}, "")
	if resp.StatusCode != 200 || mLogin["token"] == nil {
		t.Fatalf("nova senha falhou no login: %d %v", resp.StatusCode, mLogin)
	}
	tokBearer := mLogin["token"].(string)

	// Troca via Bearer devolve novo token no JSON sem Set-Cookie e expulsa wsNova.
	resp, mTroca := st.jsonReq("POST", "/api/conta/senha", map[string]any{
		"senhaAtual": novaSenha, "novaSenha": "terceira senha bem segura",
	}, tokBearer)
	if resp.StatusCode != 200 || mTroca["ok"] != true || mTroca["token"] == nil {
		t.Fatalf("troca via bearer: %d %v", resp.StatusCode, mTroca)
	}
	if resp.Header.Get("Set-Cookie") != "" {
		t.Fatalf("bearer não deveria enviar Set-Cookie: %q", resp.Header.Get("Set-Cookie"))
	}
	if !esperarTipoWS(t, wsNova, "sessao_invalida", 2*time.Second) {
		t.Fatal("wsNova deveria ser expulsa após troca via bearer")
	}
	novoBearer := mTroca["token"].(string)
	resp, _ = st.jsonReq("POST", "/api/chave", map[string]any{}, tokBearer)
	if resp.StatusCode != 401 {
		t.Fatalf("bearer antigo ainda válido: %d", resp.StatusCode)
	}
	resp, _ = st.jsonReq("POST", "/api/chave", map[string]any{}, novoBearer)
	if resp.StatusCode != 200 {
		t.Fatalf("novo bearer deveria funcionar: %d", resp.StatusCode)
	}
}

func TestRedeEncerrarSessoesDaContaExcetoToken(t *testing.T) {
	st := novoServidorTeste(t)
	org := st.http.URL

	resp, m1 := st.jsonReq("POST", "/api/registrar", map[string]any{"nome": "ExcetoUser", "senha": "frase boa exceto"}, "")
	if resp.StatusCode != 200 {
		t.Fatalf("registrar: %d %v", resp.StatusCode, m1)
	}
	tokManter := m1["token"].(string)
	resp, m2 := st.jsonReq("POST", "/api/entrar", map[string]any{"nome": "ExcetoUser", "senha": "frase boa exceto"}, "")
	if resp.StatusCode != 200 {
		t.Fatalf("entrar 2: %d %v", resp.StatusCode, m2)
	}
	tokExpulsar := m2["token"].(string)

	conta, ok := st.srv.banco.ContaPorNome("ExcetoUser")
	if !ok {
		t.Fatal("conta não encontrada")
	}

	wsManter := dialWSComCookie(t, st.http.URL, org, "", tokManter)
	wsExpulsar := dialWSComCookie(t, st.http.URL, org, "", tokExpulsar)

	st.srv.rede.EncerrarSessoesDaConta(conta, tokManter)

	if !esperarTipoWS(t, wsExpulsar, "sessao_invalida", 2*time.Second) {
		t.Fatal("wsExpulsar deveria receber sessao_invalida")
	}
	if err := wsManter.WriteJSON(map[string]any{"t": "rota"}); err != nil {
		t.Fatalf("escrever em wsManter: %v", err)
	}
	if !esperarTipoWS(t, wsManter, "rota", 2*time.Second) {
		t.Fatal("wsManter deveria continuar conectada")
	}
}

func TestTrocarSenhaContaLegadaScrypt(t *testing.T) {
	st := novoServidorTeste(t)

	// Cria conta e rebaixa para formato legado scrypt (argon = NULL) com senha antiga.
	id, ok, err := st.srv.banco.CriarConta("LegadaUser", "temp senha 123")
	if err != nil || !ok {
		t.Fatalf("criar conta: id=%d ok=%v err=%v", id, ok, err)
	}
	sal := jogo.NovoSal()
	hashVelho, err := jogo.ScryptAntigo("antiga com espaço!", sal)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.srv.banco.DB.Exec(`UPDATE contas SET senha = ?, sal = ?, argon = NULL WHERE id = ?`, hashVelho, sal, id); err != nil {
		t.Fatal(err)
	}
	tok, err := st.srv.banco.CriarSessao(id)
	if err != nil {
		t.Fatal(err)
	}

	resp, m := st.jsonReq("POST", "/api/conta/senha", map[string]any{
		"senhaAtual": "antiga com espaço!", "novaSenha": "nova senha migrada ok",
	}, tok)
	if resp.StatusCode != 200 || m["ok"] != true {
		t.Fatalf("troca conta legada: %d %v", resp.StatusCode, m)
	}
	if st.srv.banco.SenhasAntigas() != 0 {
		t.Fatalf("conta legada deveria ter migrado para argon2id, restantes=%d", st.srv.banco.SenhasAntigas())
	}
	if gotID, ok, err := st.srv.banco.ConferirSenha("LegadaUser", "nova senha migrada ok"); err != nil || !ok || gotID != id {
		t.Fatalf("nova senha falhou: id=%d ok=%v err=%v", gotID, ok, err)
	}
}

func TestTrocarSenhaLimitesEFilaOcupada(t *testing.T) {
	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: time.Now().UnixMilli()})
	srv := NewServidor(mundo, banco, jogo.NewMoradores(mundo, banco, 0), Config{
		Host: "127.0.0.1", Porta: 0, CodigoFonte: "https://example.com/vale", LimiteContas: 5, Proxy: true,
	})
	h := httptest.NewServer(http.HandlerFunc(srv.handler))
	t.Cleanup(func() {
		h.Close()
		srv.Parar()
		_ = banco.Fechar()
	})
	st := &servidorTeste{t: t, srv: srv, http: h}

	id1, _, err := banco.CriarConta("LimUser1", "frase forte um")
	if err != nil {
		t.Fatal(err)
	}
	tok1, err := banco.CriarSessao(id1)
	if err != nil {
		t.Fatal(err)
	}
	id2, _, err := banco.CriarConta("LimUser2", "frase forte dois")
	if err != nil {
		t.Fatal(err)
	}
	tok2, err := banco.CriarSessao(id2)
	if err != nil {
		t.Fatal(err)
	}

	// Limite por IP (LimiteContas = 5) usando contas diferentes no mesmo IP.
	for i := 0; i < 5; i++ {
		tok := tok1
		if i%2 == 1 {
			tok = tok2
		}
		resp, _ := st.req("POST", "/api/conta/senha", map[string]any{
			"senhaAtual": "errada", "novaSenha": "nova frase valida",
		}, map[string]string{
			"Authorization":   "Bearer " + tok,
			"X-Forwarded-For": "198.51.100.10",
		})
		if resp.StatusCode != 401 {
			t.Fatalf("tentativa IP %d: %d, esperado 401", i+1, resp.StatusCode)
		}
	}
	resp, _ := st.req("POST", "/api/conta/senha", map[string]any{
		"senhaAtual": "errada", "novaSenha": "nova frase valida",
	}, map[string]string{
		"Authorization":   "Bearer " + tok2,
		"X-Forwarded-For": "198.51.100.10",
	})
	if resp.StatusCode != 429 || resp.Header.Get("Retry-After") != "600" {
		t.Fatalf("limite por IP: status=%d retry-after=%q", resp.StatusCode, resp.Header.Get("Retry-After"))
	}

	// Limite por conta (limiteSenhaConta = 10) mesmo trocando o IP a cada pedido.
	id3, _, err := banco.CriarConta("LimUser3", "frase forte tres")
	if err != nil {
		t.Fatal(err)
	}
	tok3, err := banco.CriarSessao(id3)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < limiteSenhaConta; i++ {
		resp, _ := st.req("POST", "/api/conta/senha", map[string]any{
			"senhaAtual": "errada", "novaSenha": "nova frase valida",
		}, map[string]string{
			"Authorization":   "Bearer " + tok3,
			"X-Forwarded-For": "203.0.113." + strconv.Itoa(10+i),
		})
		if resp.StatusCode != 401 {
			t.Fatalf("tentativa conta %d: %d, esperado 401", i+1, resp.StatusCode)
		}
	}
	resp, _ = st.req("POST", "/api/conta/senha", map[string]any{
		"senhaAtual": "frase forte tres", "novaSenha": "nova frase valida",
	}, map[string]string{
		"Authorization":   "Bearer " + tok3,
		"X-Forwarded-For": "203.0.113.99",
	})
	if resp.StatusCode != 429 || resp.Header.Get("Retry-After") != "600" {
		t.Fatalf("limite por conta: status=%d retry-after=%q", resp.StatusCode, resp.Header.Get("Retry-After"))
	}

	// Fila NaVez lotada devolve 503 Retry-After: 5 sem derrubar a sessão.
	id4, _, err := banco.CriarConta("FilaUser", "frase forte quatro")
	if err != nil {
		t.Fatal(err)
	}
	tok4, err := banco.CriarSessao(id4)
	if err != nil {
		t.Fatal(err)
	}
	soltar := make(chan struct{})
	lotou := make(chan struct{}, 1)
	var wg sync.WaitGroup
	total := jogo.ArgonConcorrencia() + 40 + 4
	for i := 0; i < total; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, nerr := jogo.NaVez(func() (struct{}, error) {
				<-soltar
				return struct{}{}, nil
			})
			if errors.Is(nerr, jogo.ErrOcupado) {
				select {
				case lotou <- struct{}{}:
				default:
				}
			}
		}()
	}
	select {
	case <-lotou:
	case <-time.After(5 * time.Second):
		close(soltar)
		wg.Wait()
		t.Fatal("não conseguiu saturar a fila NaVez")
	}

	resp, _ = st.req("POST", "/api/conta/senha", map[string]any{
		"senhaAtual": "frase forte quatro", "novaSenha": "outra frase forte ok",
	}, map[string]string{
		"Authorization":   "Bearer " + tok4,
		"X-Forwarded-For": "203.0.113.50",
	})
	close(soltar)
	wg.Wait()

	if resp.StatusCode != 503 || resp.Header.Get("Retry-After") != "5" {
		t.Fatalf("NaVez lotada: status=%d retry-after=%q", resp.StatusCode, resp.Header.Get("Retry-After"))
	}
	if _, ok := banco.ContaDaSessaoRapida(tok4); !ok {
		t.Fatal("sessão não deveria ser invalidada em 503")
	}
}
