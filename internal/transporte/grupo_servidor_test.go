package transporte

import (
	"encoding/json"
	"net/http"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	"github.com/bascowave/vale-dos-ecos/internal/protocolo"
	"github.com/gorilla/websocket"
)

// O retrato do grupo só vai a quem teve grupo, liderança ou convites mudados. Passos e vida dos membros
// não podem virar mensagem para o servidor inteiro: vão nos vitais, e só a quem é do grupo.
func TestVEPv2GrupoSoVaiQuandoMuda(t *testing.T) {
	st := novoServidorTeste2Fases(t, &jogo.OpcoesMundo{})
	w := st.srv.mundo
	conta := func(nome string) (int64, string) {
		_, reg := st.jsonReq("POST", "/api/registrar", map[string]any{"nome": nome, "senha": "senha forte do grupo"}, "")
		id, ok := st.srv.banco.ContaPorNome(nome)
		if !ok {
			t.Fatalf("conta %s não criada", nome)
		}
		return id, reg["token"].(string)
	}
	idAna, _ := conta("GrupoAna")
	idBia, _ := conta("GrupoBia")
	idSolo, tokSolo := conta("GrupoSolo")

	u, _ := url.Parse(st.http.URL)
	u.Scheme, u.Path = "ws", "/ws"
	d := websocket.Dialer{Subprotocols: []string{protocolo.SubprotocoloV2}}
	ws, _, err := d.Dial(u.String(), http.Header{"Origin": []string{"http://" + u.Host}})
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	hc, _ := protocolo.CodificarHelloC(protocolo.HelloC{ProtoVer: int(protocolo.VersaoProto), SchemaHash: protocolo.SchemaHash, Rx: 16, Ry: 12})
	if err := ws.WriteMessage(websocket.BinaryMessage, hc); err != nil {
		t.Fatal(err)
	}
	if err := ws.WriteJSON(map[string]any{"t": "entrar", "token": tokSolo}); err != nil {
		t.Fatal(err)
	}

	type retrato struct {
		T        string           `json:"t"`
		Lider    *string          `json:"lider"`
		Convites []string         `json:"convites"`
		Membros  []map[string]any `json:"membros"`
	}
	var mu sync.Mutex
	var retratos []retrato
	vitais := 0
	go func() {
		for {
			_, raw, err := ws.ReadMessage()
			if err != nil {
				return
			}
			f, err := protocolo.DecodificarFrame(raw)
			if err != nil {
				continue
			}
			mu.Lock()
			if f.Tick != nil && f.Tick.HasGrupoVitals {
				vitais++
			}
			var r retrato
			if f.Cab.Opcode == protocolo.OpJSONCold && json.Unmarshal(f.JSONCold, &r) == nil && r.T == "grupo" {
				retratos = append(retratos, r)
			}
			mu.Unlock()
		}
	}()
	contar := func() (int, int) {
		mu.Lock()
		defer mu.Unlock()
		return len(retratos), vitais
	}
	esperar := func(oque string, ok func(retrato) bool) {
		t.Helper()
		for fim := time.Now().Add(4 * time.Second); time.Now().Before(fim); time.Sleep(20 * time.Millisecond) {
			mu.Lock()
			certo := len(retratos) > 0 && ok(retratos[len(retratos)-1])
			mu.Unlock()
			if certo {
				return
			}
		}
		t.Fatalf("não chegou: %s", oque)
	}
	comTrava := func(f func()) {
		w.Travar()
		defer w.Destravar()
		f()
	}
	var ana, bia *jogo.Jogador
	passear := func() (passos int) {
		x, y := 0, 0
		comTrava(func() { x, y = ana.X, ana.Y })
		for i := 0; i < 60; i++ {
			comTrava(func() {
				if ana.X != x || ana.Y != y {
					passos++
					x, y = ana.X, ana.Y
				}
				dx := 6
				if i/20%2 == 1 {
					dx = -6
				}
				if i%20 == 0 {
					w.IrPara(ana, ana.X+dx, ana.Y)
					w.IrPara(bia, bia.X+dx, bia.Y)
				}
			})
			time.Sleep(25 * time.Millisecond)
		}
		return passos
	}

	esperar("o primeiro retrato", func(r retrato) bool { return r.Lider == nil })
	comTrava(func() {
		ana, bia = w.Entrar(idAna), w.Entrar(idBia)
		ana.Conexoes, bia.Conexoes = 1, 1
		w.Grupos.Convidar(ana, "GrupoBia")
		if r := w.Grupos.Responder(bia, true); !r.Ok {
			t.Errorf("formar grupo: %+v", r)
		}
	})
	time.Sleep(500 * time.Millisecond)
	antes, _ := contar()
	if n := passear(); n < 3 {
		t.Fatalf("Ana deveria ter andado, e deu %d passos", n)
	}
	if depois, _ := contar(); depois != antes {
		t.Errorf("quem está sem grupo recebeu %d retratos porque outros andaram", depois-antes)
	}

	comTrava(func() { w.Grupos.Convidar(ana, "GrupoSolo") })
	esperar("o convite", func(r retrato) bool { return len(r.Convites) == 1 && r.Convites[0] == "GrupoAna" })
	comTrava(func() { w.Grupos.Responder(w.Jogadores[idSolo], true) })
	esperar("o grupo de três", func(r retrato) bool { return len(r.Membros) == 3 && len(r.Convites) == 0 })
	time.Sleep(500 * time.Millisecond)

	antes, vitaisAntes := contar()
	passear()
	depois, vitaisDepois := contar()
	if depois != antes {
		t.Errorf("os passos do grupo viraram %d retratos completos", depois-antes)
	}
	if vitaisDepois == vitaisAntes {
		t.Error("a posição dos membros deveria continuar chegando pelos vitais")
	}

	// A liderança conta como mudança, seja quem for que a troque.
	comTrava(func() { w.Grupos.De(ana).Lider = idBia })
	esperar("a nova liderança", func(r retrato) bool { return r.Lider != nil && *r.Lider == bia.ID })
}
