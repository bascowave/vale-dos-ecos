package transporte

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	"github.com/bascowave/vale-dos-ecos/internal/protocolo"
	"github.com/gorilla/websocket"
)

// O3-7 (M12 — transporte): bloqueio de homóglifos não-latinos, marcas combinantes (Zalgo),
// nomes de NPCs e staff/sistema em /api/registrar e SugerirNomePersonagem, preservando NFC latino.
func TestOnda3ValidacaoNomesHomoglifosEReservados(t *testing.T) {
	rejeitados := []string{
		"\u0410dmin",           // 'А' cirílico + dmin
		"J\u043eao",            // 'о' cirílico
		"A\u0300\u0301\u0302b", // marcas combinantes Zalgo
		"Iara",
		"iara",
		"Leocadio",
		"Leocádio",
		"Seu_Nico",
		"SeuNico",
		"Filomena",
		"Quiteria",
		"Quitéria",
		"Admin",
		"Moderador",
		"Sistema",
		"Vale_dos_Ecos",
		"Suporte",
	}
	for _, nome := range rejeitados {
		if norm, errMsg := validarNomeConta(nome); errMsg == "" {
			t.Errorf("validarNomeConta(%q) deveria rejeitar, aceitou como %q", nome, norm)
		}
	}

	// Amostra ponta a ponta via HTTP em /api/registrar (homóglifo, NPC, staff e NFD -> NFC).
	st := novoServidorTeste(t)
	for _, nome := range []string{"\u0410dmin", "Iara", "Leocádio", "Admin"} {
		resp, body := st.jsonReq(http.MethodPost, "/api/registrar", map[string]any{
			"nome":  nome,
			"senha": "frase forte de teste m12",
		}, "")
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("/api/registrar(%q) deveria rejeitar com 400, veio %d (%v)", nome, resp.StatusCode, body)
		}
	}

	// Nome latino em NFD ("Joa\u0303o") é normalizado para NFC ("João") e aceito.
	resp, body := st.jsonReq(http.MethodPost, "/api/registrar", map[string]any{
		"nome":  "Joa\u0303o",
		"senha": "frase forte de teste m12",
	}, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("nome latino NFD deveria ser aceito em NFC, veio %d (%v)", resp.StatusCode, body)
	}
	if _, ok := st.srv.banco.ContaPorNome("João"); !ok {
		t.Fatal("conta deveria ter sido salva em NFC como João")
	}

	// SugerirNomePersonagem não sugere nomes reservados (NPC/staff).
	if got := SugerirNomePersonagem("Admin", "admin@exemplo.com"); got != "" {
		t.Fatalf("SugerirNomePersonagem sugeriu nome reservado: %q", got)
	}
	if got := SugerirNomePersonagem("Iara", "iara@exemplo.com"); got != "" {
		t.Fatalf("SugerirNomePersonagem sugeriu nome de NPC: %q", got)
	}
}

// O3-9 (K#6 — transporte): dono configura toggle de mercado e teto/hora via WS (aba Eco),
// recebe confirmação em eu_cold (VEP-v2) e o servidor impõe os limites sobre MCP (mercado e planos).
func TestOnda3LimitesEconomicosAgenteWSVariandoMCP(t *testing.T) {
	st := novoServidorTeste2Fases(t, &jogo.OpcoesMundo{})
	w := st.srv.mundo

	_, regDono := st.jsonReq(http.MethodPost, "/api/registrar", map[string]any{
		"nome": "DonoKSeis", "senha": "frase forte dono k6",
	}, "")
	_, regOutro := st.jsonReq(http.MethodPost, "/api/registrar", map[string]any{
		"nome": "VendedorKSeis", "senha": "frase forte vendedor k6",
	}, "")
	_ = regOutro
	tokDono := regDono["token"].(string)
	idDono, _ := st.srv.banco.ContaPorNome("DonoKSeis")
	idOutro, _ := st.srv.banco.ContaPorNome("VendedorKSeis")
	chave, err := st.srv.banco.GerarChave(idDono)
	if err != nil {
		t.Fatal(err)
	}

	w.Travar()
	pDono := w.Entrar(idDono)
	pOutro := w.Entrar(idOutro)
	pDono.D.XP[jogo.PericiaCombate] = jogo.XpDoNivel(10)
	pOutro.D.XP[jogo.PericiaCombate] = jogo.XpDoNivel(10)
	pDono.D.Ouro, pOutro.D.Ouro = 3000, 3000
	pDono.D.Mochila["pao"] = 10
	pOutro.D.Mochila["pao"] = 10
	rOf := w.Mercado.Anunciar(pOutro, "pao", 10, 6)
	w.Destravar()
	if !rOf.Ok {
		t.Fatalf("anunciar vendedor: %+v", rOf)
	}
	idOf := *rOf.Valor.(jogo.Fechado).ID

	// Conecta o dono em VEP-v2 e envia agente_limites pelo WebSocket.
	u, _ := url.Parse(st.http.URL)
	u.Scheme, u.Path = "ws", "/ws"
	ws, _, err := (&websocket.Dialer{Subprotocols: []string{protocolo.SubprotocoloV2}}).Dial(
		u.String(), http.Header{"Origin": []string{"http://" + u.Host}},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	hc, _ := protocolo.CodificarHelloC(protocolo.HelloC{ProtoVer: int(protocolo.VersaoProto), SchemaHash: protocolo.SchemaHash, Rx: 16, Ry: 12})
	_ = ws.WriteMessage(websocket.BinaryMessage, hc)
	_ = ws.WriteJSON(map[string]any{"t": "entrar", "token": tokDono})

	var mu sync.Mutex
	var ultimoCold map[string]any
	go func() {
		for {
			_, raw, err := ws.ReadMessage()
			if err != nil {
				return
			}
			f, err := protocolo.DecodificarFrame(raw)
			if err != nil || f.Cab.Opcode != protocolo.OpJSONCold {
				continue
			}
			var m map[string]any
			if json.Unmarshal(f.JSONCold, &m) == nil && m["t"] == "eu_cold" {
				mu.Lock()
				if ultimoCold == nil {
					ultimoCold = map[string]any{}
				}
				for k, v := range m {
					ultimoCold[k] = v
				}
				mu.Unlock()
			}
		}
	}()
	esperarCold := func(desc string, cond func(map[string]any) bool) {
		t.Helper()
		for fim := time.Now().Add(4 * time.Second); time.Now().Before(fim); time.Sleep(25 * time.Millisecond) {
			mu.Lock()
			ok := ultimoCold != nil && cond(ultimoCold)
			mu.Unlock()
			if ok {
				return
			}
		}
		mu.Lock()
		defer mu.Unlock()
		t.Fatalf("timeout esperando eu_cold (%s); estado=%v", desc, ultimoCold)
	}
	esperarCold("inicial", func(m map[string]any) bool {
		v, ok := m["agenteMercado"].(bool)
		return ok && v
	})

	// 1. Dono desliga o mercado para o agente + habilita controle do agente.
	_ = ws.WriteJSON(map[string]any{"t": "agente", "sim": true})
	_ = ws.WriteJSON(map[string]any{"t": "agente_limites", "mercado": false})
	esperarCold("mercado=false", func(m map[string]any) bool {
		v, ok := m["agenteMercado"].(bool)
		return ok && !v
	})

	// MCP consegue listar o mercado (leitura livre), mas é bloqueado em anunciar/encomendar/fechar.
	resList := jsonDe(mcpCall(t, st.http, chave, "tools/call", map[string]any{
		"name": "mercado", "arguments": map[string]any{"operacao": "listar", "item": "pao"},
	}))
	if strings.Contains(resList, `"isError":true`) {
		t.Fatalf("leitura do mercado deveria continuar liberada: %s", resList)
	}
	resBloq := jsonDe(mcpCall(t, st.http, chave, "tools/call", map[string]any{
		"name": "mercado", "arguments": map[string]any{"operacao": "fechar", "oferta": idOf, "quantidade": 1},
	}))
	if !strings.Contains(resBloq, `"isError":true`) || !strings.Contains(resBloq, "desligou o uso do mercado") {
		t.Fatalf("MCP fechar deveria ser bloqueado com mercado desligado: %s", resBloq)
	}
	resPlanoBloq := jsonDe(mcpCall(t, st.http, chave, "tools/call", map[string]any{
		"name": "executar_plano", "arguments": map[string]any{
			"intencao": "Comprar pao no mercado",
			"passos":   []any{map[string]any{"acao": "encomendar", "item": "pao", "quantidade": 1, "preco": 6}},
		},
	}))
	if !strings.Contains(resPlanoBloq, `"isError":true`) || !strings.Contains(resPlanoBloq, "desligou o uso do mercado") {
		t.Fatalf("MCP executar_plano com encomendar deveria ser bloqueado: %s", resPlanoBloq)
	}

	// 2. Dono religa mercado e define teto de 20 ouro/hora.
	_ = ws.WriteJSON(map[string]any{"t": "agente_limites", "mercado": true, "tetoOuroHora": 20})
	esperarCold("teto=20", func(m map[string]any) bool {
		mk, _ := m["agenteMercado"].(bool)
		teto, _ := m["agenteTetoOuroHora"].(float64)
		return mk && int64(teto) == 20
	})

	// MCP fecha 3 pães × 6 = 18 (<= 20): passa e atualiza agenteGastoHora no eu_cold.
	resOk := jsonDe(mcpCall(t, st.http, chave, "tools/call", map[string]any{
		"name": "mercado", "arguments": map[string]any{"operacao": "fechar", "oferta": idOf, "quantidade": 3},
	}))
	if strings.Contains(resOk, `"isError":true`) {
		t.Fatalf("MCP fechar 18 ouro dentro do teto 20 falhou: %s", resOk)
	}
	esperarCold("gasto=18", func(m map[string]any) bool {
		g, _ := m["agenteGastoHora"].(float64)
		return int64(g) == 18
	})

	// Próxima compra de 1 pão (6 ouro -> 18+6=24 > 20) é bloqueada no servidor.
	resTeto := jsonDe(mcpCall(t, st.http, chave, "tools/call", map[string]any{
		"name": "mercado", "arguments": map[string]any{"operacao": "fechar", "oferta": idOf, "quantidade": 1},
	}))
	if !strings.Contains(resTeto, `"isError":true`) || !strings.Contains(resTeto, "Limite de gasto") {
		t.Fatalf("MCP fechar acima do teto deveria falhar: %s", resTeto)
	}
}

// O3-10 (K#9): ataque distribuído contra um nome de conta bloqueia IPs atacantes e limita IPs inéditos
// a 1 tentativa a cada 15 s (evitando força bruta), mas permite que o dono legítimo entre por IP novo (ex.: 4G).
func TestOnda3LoginSobAtaqueDistribuidoNaoTravaDonoEmIPNovo(t *testing.T) {
	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	var relogio atomic.Int64
	relogio.Store(1_800_000_000_000)
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: relogio.Load(), Sorte: jogo.CriarSorteio(1)})
	srv := NewServidor(mundo, banco, jogo.NewMoradores(mundo, banco, 0), Config{
		Host:         "0.0.0.0",
		Porta:        0,
		Proxy:        true,
		LimiteContas: 50,
		Agora:        func() int64 { return relogio.Load() },
	})
	h := httptest.NewServer(http.HandlerFunc(srv.handler))
	defer func() {
		h.Close()
		srv.Parar()
		srv.rede.Fechar()
		_ = banco.Fechar()
	}()

	const senhaReal = "frase forte do dono k9"
	postLogin := func(rota, ip, nome, senha string) int {
		b, _ := json.Marshal(map[string]any{"nome": nome, "senha": senha})
		req, _ := http.NewRequest(http.MethodPost, h.URL+rota, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Forwarded-For", ip)
		resp, err := h.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.ReadAll(resp.Body)
		resp.Body.Close()
		return resp.StatusCode
	}

	// Cria conta pelo IP de casa (já fica conhecido).
	if st := postLogin("/api/registrar", "203.0.113.10", "DonoKNove", senhaReal); st != http.StatusOK {
		t.Fatalf("registrar: %d", st)
	}

	// Botnet faz 30 tentativas falhas de IPs distintos (saturando limiteNome = 30).
	for i := 1; i <= limiteNome; i++ {
		ipBot := "198.51.100." + strconvItoa(i)
		st := postLogin("/api/entrar", ipBot, "DonoKNove", "senha errada botnet")
		if st != http.StatusUnauthorized {
			t.Fatalf("bot #%d (%s): esperado 401, veio %d", i, ipBot, st)
		}
	}

	// 1. IP de bot que já falhou é bloqueado imediatamente com 429.
	if st := postLogin("/api/entrar", "198.51.100.1", "DonoKNove", "outra senha"); st != http.StatusTooManyRequests {
		t.Fatalf("IP atacante repetido deveria dar 429, veio %d", st)
	}

	// 2. Um bot inédito consome a janela de graça de 15 s (401), e o bot inédito seguinte no mesmo segundo leva 429.
	if st := postLogin("/api/entrar", "198.51.100.200", "DonoKNove", "senha errada inedita"); st != http.StatusUnauthorized {
		t.Fatalf("1º IP inédito na janela deveria receber 401 (não 429), veio %d", st)
	}
	if st := postLogin("/api/entrar", "198.51.100.201", "DonoKNove", "rajada inedita"); st != http.StatusTooManyRequests {
		t.Fatalf("2º IP inédito dentro dos 15 s deveria dar 429, veio %d", st)
	}

	// 3. Dono entrando de um IP inédito (4G) consegue logar assim que a janela de graça de 15 s abre,
	// sem precisar esperar o bloqueio global do ataque expirar.
	relogio.Add(gracaNomeSobAtaqueMs + 100)
	if st := postLogin("/api/entrar", "203.0.113.99", "DonoKNove", senhaReal); st != http.StatusOK {
		t.Fatalf("dono em IP novo (4G) deveria conseguir logar após cooldown de graça, veio %d", st)
	}

	// 4. IP conhecido do dono (de casa) também entra normalmente.
	if st := postLogin("/api/entrar", "203.0.113.10", "DonoKNove", senhaReal); st != http.StatusOK {
		t.Fatalf("IP conhecido do dono deveria entrar com 200, veio %d", st)
	}
}

// Regressão pós-review #142: após errar a senha muitas vezes (estourando porNomeIP),
// redefinir a senha via link de recuperação desbloqueia o login imediato do mesmo IP.
func TestOnda3RedefinirSenhaDesbloqueiaPorNomeIP(t *testing.T) {
	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	var relogio atomic.Int64
	relogio.Store(1_800_000_000_000)
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: relogio.Load(), Sorte: jogo.CriarSorteio(1)})
	srv := NewServidor(mundo, banco, jogo.NewMoradores(mundo, banco, 0), Config{
		Host:         "0.0.0.0",
		Porta:        0,
		Proxy:        true,
		LimiteContas: 50,
		Agora:        func() int64 { return relogio.Load() },
	})
	h := httptest.NewServer(http.HandlerFunc(srv.handler))
	defer func() {
		h.Close()
		srv.Parar()
		srv.rede.Fechar()
		_ = banco.Fechar()
	}()

	post := func(rota, ip string, payload map[string]any) int {
		b, _ := json.Marshal(payload)
		req, _ := http.NewRequest(http.MethodPost, h.URL+rota, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Forwarded-For", ip)
		resp, err := h.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.ReadAll(resp.Body)
		resp.Body.Close()
		return resp.StatusCode
	}

	id, ok, err := banco.CriarConta("Esquecido", "senha antiga valida 1")
	if err != nil || !ok {
		t.Fatalf("CriarConta: %d %v %v", id, ok, err)
	}
	const ipJogador = "203.0.113.55"

	// Jogador erra a senha limiteNomeIP vezes e trava na tentativa seguinte (429).
	for i := 0; i < limiteNomeIP; i++ {
		if st := post("/api/entrar", ipJogador, map[string]any{"nome": "Esquecido", "senha": "senha errada tentativa"}); st != http.StatusUnauthorized {
			t.Fatalf("tentativa #%d: esperado 401, veio %d", i+1, st)
		}
	}
	if st := post("/api/entrar", ipJogador, map[string]any{"nome": "Esquecido", "senha": "senha antiga valida 1"}); st != http.StatusTooManyRequests {
		t.Fatalf("deveria estar bloqueado (429) antes da redefinição, veio %d", st)
	}

	// Jogador redefine a senha pelo link de recuperação.
	tokRec, err := banco.CriarTokenRecuperacao(id, jogo.TipoRecuperarSenha, "esquecido@exemplo.com", prazoRecuperarSenha)
	if err != nil {
		t.Fatal(err)
	}
	if st := post("/api/recuperar/redefinir", ipJogador, map[string]any{
		"token":     tokRec,
		"novaSenha": "nova senha forte recuperada",
	}); st != http.StatusOK {
		t.Fatalf("redefinir senha deveria retornar 200, veio %d", st)
	}

	// Login imediato do mesmo IP com a nova senha NÃO pode continuar bloqueado por 10 min.
	if st := post("/api/entrar", ipJogador, map[string]any{
		"nome":  "Esquecido",
		"senha": "nova senha forte recuperada",
	}); st != http.StatusOK {
		t.Fatalf("login imediato após redefinir senha deveria retornar 200, veio %d", st)
	}
}

// Regressão pós-review #142: contas criadas antes da Onda 3 com símbolos raros não-NFC
// (ex.: Angstrom U+212B, Ohm U+2126, NFD ou script não-latino) continuam entrando normalmente,
// enquanto contas NFC novas continuam aceitando entrada NFD no login.
func TestOnda3LoginPreservaContasLegadasNaoNFC(t *testing.T) {
	st := novoServidorTeste(t)
	const senha = "frase forte conta legada"

	casos := []struct {
		salvo string
		login string
	}{
		{"\u212bngstrom", "\u212bngstrom"},     // U+212B Angstrom (NFC vira U+00C5 Å)
		{"\u2126mega", "\u2126mega"},           // U+2126 Ohm (NFC vira U+03A9 Ω)
		{"Joa\u0303oLeg", "Joa\u0303oLeg"},     // NFD legado
		{"\u0410dminLeg", "\u0410dminLeg"},     // Cirílico legado
		{"Jo\u00e3oNfc", "Joa\u0303oNfc"},      // NFC no banco, cliente envia NFD
	}
	for _, tc := range casos {
		if _, ok, err := st.srv.banco.CriarConta(tc.salvo, senha); err != nil || !ok {
			t.Fatalf("CriarConta(%q): ok=%v err=%v", tc.salvo, ok, err)
		}
		resp, body := st.jsonReq(http.MethodPost, "/api/entrar", map[string]any{
			"nome":  tc.login,
			"senha": senha,
		}, "")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("/api/entrar(%q para salvo %q) deveria aceitar com 200, veio %d (%v)", tc.login, tc.salvo, resp.StatusCode, body)
		}
	}
}

func strconvItoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
