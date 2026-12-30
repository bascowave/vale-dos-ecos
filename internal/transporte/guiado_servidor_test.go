package transporte

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/protocolo"
	"github.com/gorilla/websocket"
)

// clienteGuiado lê as mensagens frias de uma conexão, em v1 ou v2, como a tela faria.
type clienteGuiado struct {
	t      *testing.T
	ws     *websocket.Conn
	frias  chan map[string]any
	fechou chan struct{}
}

func conectarGuiado(t *testing.T, st *servidorTeste, sub, tok string, oculto bool) *clienteGuiado {
	t.Helper()
	u, _ := url.Parse(st.http.URL)
	u.Scheme, u.Path = "ws", "/ws"
	d := websocket.Dialer{Subprotocols: []string{sub}}
	ws, _, err := d.Dial(u.String(), http.Header{"Origin": []string{"http://" + u.Host}})
	if err != nil {
		t.Fatal(err)
	}
	c := &clienteGuiado{t: t, ws: ws, frias: make(chan map[string]any, 4096), fechou: make(chan struct{})}
	if sub == protocolo.SubprotocoloV2 {
		b, err := protocolo.CodificarHelloC(protocolo.HelloC{ProtoVer: int(protocolo.VersaoProto), SchemaHash: protocolo.SchemaHash, Caps: 1, Rx: 14, Ry: 11, Hidden: oculto})
		if err != nil {
			t.Fatal(err)
		}
		if err := ws.WriteMessage(websocket.BinaryMessage, b); err != nil {
			t.Fatal(err)
		}
	}
	go func() {
		defer close(c.fechou)
		for {
			tipo, raw, err := ws.ReadMessage()
			if err != nil {
				return
			}
			if tipo == websocket.BinaryMessage {
				f, err := protocolo.DecodificarFrame(raw)
				if err != nil || f.Cab.Opcode != protocolo.OpJSONCold {
					continue
				}
				raw = f.JSONCold
			}
			var m map[string]any
			if json.Unmarshal(raw, &m) == nil {
				c.frias <- m
			}
		}
	}()
	c.manda(map[string]any{"t": "entrar", "token": tok})
	return c
}

func (c *clienteGuiado) manda(m map[string]any) {
	c.t.Helper()
	if err := c.ws.WriteJSON(m); err != nil {
		c.t.Fatal(err)
	}
}

func (c *clienteGuiado) espera(tipo string, prazo time.Duration, serve func(map[string]any) bool) map[string]any {
	c.t.Helper()
	fim := time.After(prazo)
	for {
		select {
		case m := <-c.frias:
			if m["t"] == tipo && (serve == nil || serve(m)) {
				return m
			}
		case <-fim:
			c.t.Fatalf("não chegou %q", tipo)
			return nil
		}
	}
}

func (c *clienteGuiado) conta(prazo time.Duration) map[string]int {
	n := map[string]int{}
	fim := time.After(prazo)
	for {
		select {
		case m := <-c.frias:
			n[m["t"].(string)]++
		case <-fim:
			return n
		}
	}
}

func TestSessaoJornadaEPreviaNoTransporte(t *testing.T) {
	for _, sub := range []string{protocolo.SubprotocoloV2, protocolo.SubprotocoloV1} {
		t.Run(sub, func(t *testing.T) {
			t.Parallel()
			st := novoServidorTeste2Fases(t, nil)
			_, reg := st.jsonReq("POST", "/api/registrar", map[string]any{"nome": "Guiada", "senha": "senha forte guiada"}, "")
			tok := reg["token"].(string)
			c := conectarGuiado(t, st, sub, tok, false)
			j := c.espera("jornada", 3*time.Second, nil)["j"].(map[string]any)
			if o := j["objetivo"].(map[string]any); o["id"] != "licao:andar" || j["primeiros"] != true {
				t.Fatalf("jornada: %v", j)
			}

			// Parada na praça, nada muda e nada se repete.
			c.conta(2500 * time.Millisecond)
			if n := c.conta(3 * time.Second); n["jornada"] != 0 || n["sessao"] != 0 {
				t.Fatalf("mensagens repetidas sem novidade: %v", n)
			}

			lenha := map[string]any{"nome": "Lenha", "repetir": 1, "passos": []any{map[string]any{"acao": "coletar", "alvo": "pinheiro", "quantidade": 3}}}
			c.manda(map[string]any{"t": "conferir_plano", "n": 7, "plano": lenha})
			pv := c.espera("previa", 2*time.Second, nil)
			if pv["n"] != 7.0 || pv["pode"] != true || pv["substitui"] != "" {
				t.Fatalf("prévia: %v", pv)
			}
			c.manda(map[string]any{"t": "plano", "conferido": true, "plano": pv["plano"]})
			c.espera("jornada", 5*time.Second, func(m map[string]any) bool {
				for _, k := range m["j"].(map[string]any)["feitas"].([]any) {
					if k == "rotina" {
						return true
					}
				}
				return false
			})
			s := c.espera("sessao", 5*time.Second, func(m map[string]any) bool { return m["s"] != nil })["s"].(map[string]any)
			desde := s["desde"]
			c.manda(map[string]any{"t": "pausar"})
			c.espera("progresso", 3*time.Second, func(m map[string]any) bool {
				p, _ := m["p"].(map[string]any)
				return p != nil && p["situacao"] == "pausado"
			})
			c.manda(map[string]any{"t": "jornada", "op": "licoes"})
			if l := c.espera("licoes", 2*time.Second, nil)["lista"].([]any); len(l) != 9 {
				t.Fatalf("lições: %d", len(l))
			}
			c.manda(map[string]any{"t": "sessao", "op": "apagar"})
			c.espera("erro", 2*time.Second, nil)

			// Cair e voltar continua a mesma sessão, já na chegada.
			c.ws.Close()
			<-c.fechou
			c = conectarGuiado(t, st, sub, tok, false)
			if s := c.espera("sessao", 3*time.Second, nil)["s"].(map[string]any); s["desde"] != desde {
				t.Fatalf("a reconexão abriu outra sessão: %v → %v", desde, s["desde"])
			}
			c.manda(map[string]any{"t": "sessao", "op": "recomecar"})
			c.espera("sessao", 3*time.Second, func(m map[string]any) bool { return m["s"].(map[string]any)["desde"] != desde })
			c.ws.Close()
		})
	}
}

func TestSessaoNaoVaiParaAbaOculta(t *testing.T) {
	t.Parallel()
	st := novoServidorTeste2Fases(t, nil)
	_, reg := st.jsonReq("POST", "/api/registrar", map[string]any{"nome": "Oculta", "senha": "senha forte oculta"}, "")
	c := conectarGuiado(t, st, protocolo.SubprotocoloV2, reg["token"].(string), true)
	defer c.ws.Close()
	if n := c.conta(1500 * time.Millisecond); n["entrou"] != 1 || n["jornada"]+n["sessao"] != 0 {
		t.Fatalf("aba oculta: %v", n)
	}
	if err := c.ws.WriteMessage(websocket.BinaryMessage, protocolo.CodificarVisibility(false)); err != nil {
		t.Fatal(err)
	}
	c.espera("jornada", 3*time.Second, nil)
}
