package transporte

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	"github.com/bascowave/vale-dos-ecos/internal/protocolo"
	"github.com/gorilla/websocket"
)

// Aba acima do limite de 5 por conta: o servidor manda o aviso e fecha com o código próprio (4029), e o aviso
// chega antes do fechamento tanto em vale-v1 quanto em vale-v2.
func TestMuitasAbasAvisoAntesDoFechamento(t *testing.T) {
	for _, v2 := range []bool{false, true} {
		nome := "MuitasAbasV1"
		if v2 {
			nome = "MuitasAbasV2"
		}
		t.Run(nome, func(t *testing.T) {
			st := novoServidorTeste2Fases(t, &jogo.OpcoesMundo{})
			_, reg := st.jsonReq("POST", "/api/registrar", map[string]any{"nome": nome, "senha": "senha forte muitas abas"}, "")
			tok, _ := reg["token"].(string)
			if tok == "" {
				t.Fatalf("registrar: %v", reg)
			}
			org := st.http.URL
			// Ocupa as 5 vagas da conta com abas já entradas.
			for i := 0; i < maxConexoesPorConta; i++ {
				_ = dialWSComCookie(t, st.http.URL, org, "", tok)
			}

			u, _ := url.Parse(st.http.URL)
			u.Scheme = "ws"
			u.Path = "/ws"
			origem := "http://" + u.Host
			var c *websocket.Conn
			var err error
			if v2 {
				d := websocket.Dialer{Subprotocols: []string{protocolo.SubprotocoloV2}}
				c, _, err = d.Dial(u.String(), http.Header{"Origin": []string{origem}})
				if err != nil {
					t.Fatalf("dial v2: %v", err)
				}
				hc, _ := protocolo.CodificarHelloC(protocolo.HelloC{ProtoVer: int(protocolo.VersaoProto), SchemaHash: protocolo.SchemaHash, Rx: 16, Ry: 12})
				if err := c.WriteMessage(websocket.BinaryMessage, hc); err != nil {
					t.Fatal(err)
				}
				// Espera o HelloS antes de mandar entrar.
				_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
				for {
					mt, raw, err := c.ReadMessage()
					if err != nil {
						t.Fatalf("hello v2: %v", err)
					}
					if mt != websocket.BinaryMessage {
						continue
					}
					f, err := protocolo.DecodificarFrame(raw)
					if err == nil && f.Cab.Opcode == protocolo.OpHelloS {
						break
					}
				}
			} else {
				c, _, err = websocket.DefaultDialer.Dial(u.String(), http.Header{"Origin": []string{origem}})
				if err != nil {
					t.Fatalf("dial v1: %v", err)
				}
				_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
				if _, _, err := c.ReadMessage(); err != nil {
					t.Fatalf("boas-vindas v1: %v", err)
				}
			}
			t.Cleanup(func() { c.Close() })
			if err := c.WriteJSON(map[string]any{"t": "entrar", "token": tok}); err != nil {
				t.Fatal(err)
			}

			aviso := false
			var fechamento error
			fim := time.Now().Add(4 * time.Second)
			for time.Now().Before(fim) {
				_ = c.SetReadDeadline(fim)
				mt, raw, err := c.ReadMessage()
				if err != nil {
					fechamento = err
					break
				}
				if mt == websocket.BinaryMessage && v2 {
					f, err := protocolo.DecodificarFrame(raw)
					if err != nil || f.Cab.Opcode != protocolo.OpJSONCold {
						continue
					}
					var obj map[string]any
					if json.Unmarshal(f.JSONCold, &obj) == nil && obj["t"] == "erro" && obj["texto"] == "Muitas abas abertas nesta conta." {
						aviso = true
					}
				} else if mt == websocket.TextMessage && !v2 {
					var obj map[string]any
					if json.Unmarshal(raw, &obj) == nil && obj["t"] == "erro" && obj["texto"] == "Muitas abas abertas nesta conta." {
						aviso = true
					}
				}
			}
			if !aviso {
				t.Fatalf("o aviso não chegou antes do fechamento (fechamento=%v)", fechamento)
			}
			var ce *websocket.CloseError
			if !errors.As(fechamento, &ce) || ce.Code != codigoMuitasAbas {
				t.Fatalf("fechamento = %v, esperado CloseError %d", fechamento, codigoMuitasAbas)
			}
		})
	}
}
