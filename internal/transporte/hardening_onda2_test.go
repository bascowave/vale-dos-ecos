package transporte

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	"github.com/bascowave/vale-dos-ecos/internal/protocolo"
	"github.com/gorilla/websocket"
)

// O2-8 (M3): Rede.sair(c) limpa c.pendChats evitando vazamento de chat privado de grupo.
func TestHardeningO2_M3_LimparPendChatsAoSair(t *testing.T) {
	st := novoServidorTeste(t)
	_, _ = st.jsonReq("POST", "/api/registrar", map[string]any{"nome": "GrupoO2M3", "senha": "SenhaForte#2026"}, "")
	id, _ := st.srv.banco.ContaPorNome("GrupoO2M3")

	st.srv.mundo.Travar()
	p := st.srv.mundo.Entrar(id)
	c := &conexao{
		p:         p,
		pendChats: []chatItem{{Em: time.Now().UnixMilli(), De: "Aliado", ID: 99, Grupo: true, Texto: "segredo-grupo"}},
	}
	c.protoV2.Store(true)
	st.srv.rede.sair(c)
	c.stMu.Lock()
	restantes := len(c.pendChats)
	c.stMu.Unlock()
	st.srv.mundo.Destravar()

	if restantes != 0 {
		t.Fatalf("Rede.sair deveria limpar c.pendChats, restaram %d itens", restantes)
	}
}

// O2-9 (M4): OpVisibility respeita cooldown resyncCooldownMs evitando amplificação de keyframes.
func TestHardeningO2_M4_OpVisibilityCooldownKeyframe(t *testing.T) {
	st := novoServidorTeste(t)
	c := &conexao{
		entVistas: map[uint32]entVista{1: {}},
	}
	c.protoV2.Store(true)

	keyframes := 0
	agoraMs := time.Now().UnixMilli()
	for i := 0; i < 10; i++ {
		_ = st.srv.rede.tratarBinario(c, protocolo.CodificarVisibility(true), agoraMs+int64(i*10))
		_ = st.srv.rede.tratarBinario(c, protocolo.CodificarVisibility(false), agoraMs+int64(i*10+5))
		c.stMu.Lock()
		if c.precisaKeyframe && c.pendUrgent {
			keyframes++
			c.precisaKeyframe = false
			c.pendUrgent = false
		}
		c.stMu.Unlock()
	}
	if keyframes != 1 {
		t.Fatalf("rajada de 10 OpVisibility dentro de 100ms deveria disparar no máximo 1 keyframe, disparou %d", keyframes)
	}

	// Após passar resyncCooldownMs, nova transição volta a emitir keyframe.
	depois := agoraMs + resyncCooldownMs + 50
	_ = st.srv.rede.tratarBinario(c, protocolo.CodificarVisibility(true), depois)
	_ = st.srv.rede.tratarBinario(c, protocolo.CodificarVisibility(false), depois+5)
	c.stMu.Lock()
	rearmou := c.precisaKeyframe && c.pendUrgent
	c.stMu.Unlock()
	if !rearmou {
		t.Fatal("após resyncCooldownMs, OpVisibility deveria voltar a emitir keyframe")
	}
}

// O2-4 (A4): Comandos WS (eventos, mercado, perfil online/offline, conquistas, personalizar, plano,
// conferir_plano e entrar repetido) funcionam em 2 fases fora de m.mu sem regressão.
func TestHardeningO2_A4_ComandosWS2Fases(t *testing.T) {
	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{
		Agora:   time.Now().UnixMilli(),
		Eventos: true,
	})
	povo := jogo.NewMoradores(mundo, banco, 0)
	srv := NewServidor(mundo, banco, povo, Config{
		Host:         "127.0.0.1",
		Porta:        0,
		LimiteContas: 50,
	})
	h := httptest.NewServer(http.HandlerFunc(srv.handler))
	t.Cleanup(func() {
		h.Close()
		srv.Parar()
		_ = banco.Fechar()
	})
	st := &servidorTeste{t: t, srv: srv, http: h}
	_, reg1 := st.jsonReq("POST", "/api/registrar", map[string]any{"nome": "AlfaO2A4", "senha": "SenhaForte#2026"}, "")
	tok1, _ := reg1["token"].(string)
	_, _ = st.jsonReq("POST", "/api/registrar", map[string]any{"nome": "OffO2A4", "senha": "SenhaForte#2026"}, "")
	id1, _ := st.srv.banco.ContaPorNome("AlfaO2A4")
	idOff, _ := st.srv.banco.ContaPorNome("OffO2A4")

	// Garante personagem offline persistido no banco e removido da memória.
	st.srv.mundo.Travar()
	pOff := st.srv.mundo.Entrar(idOff)
	st.srv.mundo.Personalizar(pOff, jogo.Personalizacao{Frase: ptrString("Frase offline O2")})
	st.srv.mundo.SalvarTudo()
	delete(st.srv.mundo.Jogadores, idOff)
	delete(st.srv.mundo.Entidades, pOff.ID)
	st.srv.mundo.Destravar()

	wsURL := "ws" + strings.TrimPrefix(st.http.URL, "http") + "/ws"
	ws, _, err := websocket.DefaultDialer.Dial(wsURL, http.Header{"Origin": {st.http.URL}})
	if err != nil {
		t.Fatalf("dial ws: %v", err)
	}
	defer ws.Close()

	lerTipo := func(tipo string) map[string]any {
		t.Helper()
		_ = ws.SetReadDeadline(time.Now().Add(5 * time.Second))
		for {
			_, raw, err := ws.ReadMessage()
			if err != nil {
				t.Fatalf("esperando mensagem %q: %v", tipo, err)
			}
			var msg map[string]any
			if json.Unmarshal(raw, &msg) == nil && msg["t"] == tipo {
				return msg
			}
		}
	}

	// 1. entrar + entrar repetido na mesma conta não duplica conexão nem falha.
	_ = ws.WriteJSON(map[string]any{"t": "entrar", "token": tok1})
	ent1 := lerTipo("entrou")
	if ent1["nome"] != "AlfaO2A4" {
		t.Fatalf("entrou inesperado: %v", ent1)
	}
	_ = ws.WriteJSON(map[string]any{"t": "entrar", "token": tok1})
	_ = lerTipo("entrou")
	st.srv.mundo.Travar()
	conns := st.srv.mundo.Jogadores[id1].Conexoes
	st.srv.mundo.Destravar()
	if conns != 1 {
		t.Fatalf("entrar repetido no mesmo socket deixou Conexoes=%d (esperado 1)", conns)
	}

	// 2. perfil offline (2 fases via pool RO fora de m.mu) e perfil inexistente.
	_ = ws.WriteJSON(map[string]any{"t": "perfil", "nome": "OffO2A4"})
	perfOff := lerTipo("perfil")
	if perfOff["nome"] != "OffO2A4" || perfOff["frase"] != "Frase offline O2" {
		t.Fatalf("perfil offline inesperado: %v", perfOff)
	}
	_ = ws.WriteJSON(map[string]any{"t": "perfil", "nome": "NaoExisteO2"})
	errPerf := lerTipo("erro")
	if !strings.Contains(errPerf["texto"].(string), "Ninguém") {
		t.Fatalf("erro perfil inexistente inesperado: %v", errPerf)
	}

	// 3. mercado (2 fases fora de m.mu).
	_ = ws.WriteJSON(map[string]any{"t": "mercado"})
	merc := lerTipo("mercado")
	if _, ok := merc["precos"]; !ok {
		t.Fatalf("resposta mercado sem precos: %v", merc)
	}

	// 4. eventos (2 fases fora de m.mu).
	_ = ws.WriteJSON(map[string]any{"t": "eventos"})
	evMsg := lerTipo("eventos")
	if sem, ok := evMsg["semana"].(map[string]any); !ok || sem["metas"] == nil {
		t.Fatalf("resposta eventos sem semana.metas: %v", evMsg)
	}

	// 5. conferir_plano e plano (ofertas pré-lidas fora de m.mu).
	planoEsp := map[string]any{"passos": []any{map[string]any{"acao": "esperar", "segundos": 1}}, "repetir": 1}
	_ = ws.WriteJSON(map[string]any{"t": "conferir_plano", "n": 42, "plano": planoEsp})
	prev := lerTipo("previa")
	if prev["pode"] != true || prev["n"] != float64(42) {
		t.Fatalf("previa inesperada: %v", prev)
	}
	_ = ws.WriteJSON(map[string]any{"t": "plano", "plano": planoEsp, "conferido": true})
	_ = ws.WriteJSON(map[string]any{"t": "personalizar", "frase": "Nova frase A4"})
	// Aguarda processamento da fila WS.
	_ = ws.WriteJSON(map[string]any{"t": "perfil", "nome": "AlfaO2A4"})
	perfOn := lerTipo("perfil")
	if perfOn["frase"] != "Nova frase A4" {
		t.Fatalf("perfil online após personalizar: %v", perfOn)
	}

	// 6. conquistas (2 fases fora de m.mu) e concorrência de perfil online sob mutações de Equipado/Abates.
	if st.srv.mundo.Feitos != nil && st.srv.mundo.Feitos.Mostra() {
		_ = ws.WriteJSON(map[string]any{"t": "conquistas", "vistas": true})
		conqMsg := lerTipo("conquistas")
		if _, ok := conqMsg["itens"]; !ok {
			t.Fatalf("resposta conquistas sem itens: %v", conqMsg)
		}
	}

	pronto := make(chan struct{})
	go func() {
		defer close(pronto)
		for i := 0; i < 40; i++ {
			st.srv.mundo.Travar()
			if p := st.srv.mundo.Jogadores[id1]; p != nil {
				if p.D.Historia != nil {
					p.D.Historia.Abates["lobo"]++
				}
				if i%2 == 0 {
					p.D.Equipado[jogo.SlotArma] = "espada_ferro"
				} else {
					delete(p.D.Equipado, jogo.SlotArma)
				}
			}
			st.srv.mundo.Destravar()
			time.Sleep(time.Millisecond)
		}
	}()
	for i := 0; i < 8; i++ {
		_ = ws.WriteJSON(map[string]any{"t": "perfil", "nome": "AlfaO2A4"})
		_ = lerTipo("perfil")
	}
	<-pronto
}

// O2-4 (A4): MCP executar_plano com pré-carga de ofertas fora de m.mu.
func TestHardeningO2_A4_MCPExecutarPlanoComOfertasPreLidas(t *testing.T) {
	st := novoServidorTeste(t)
	_, reg := st.jsonReq("POST", "/api/registrar", map[string]any{"nome": "MCPO2A4", "senha": "SenhaForte#2026"}, "")
	tok, _ := reg["token"].(string)
	_, ch := st.jsonReq("POST", "/api/chave", map[string]any{}, tok)
	chave, _ := ch["chave"].(string)

	resp := mcpCall(t, st.http, chave, "tools/call", map[string]any{
		"name": "executar_plano",
		"arguments": map[string]any{
			"intencao": "Testar pré-carga de ofertas fora de m.mu",
			"passos":   []any{map[string]any{"acao": "esperar", "segundos": 2}},
		},
	})
	res, _ := resp["result"].(map[string]any)
	if isErr, _ := res["isError"].(bool); isErr {
		t.Fatalf("executar_plano retornou erro: %v", res)
	}
}

func ptrString(s string) *string { return &s }
