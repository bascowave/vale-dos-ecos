package transporte

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	"github.com/bascowave/vale-dos-ecos/internal/protocolo"
	"github.com/gorilla/websocket"
)

// Duas pessoas em salas diferentes ocupam as mesmas casas do mapa: pela rede, uma não pode ver nada da outra.
func TestServidorMasmorraSalasSeparadas(t *testing.T) {
	banco, err := jogo.Abrir(filepath.Join(t.TempDir(), "vale.db"))
	if err != nil {
		t.Fatal(err)
	}
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: time.Now().UnixMilli(), Masmorras: true})
	srv := NewServidor(mundo, banco, jogo.NewMoradores(mundo, banco, 0), Config{
		Host: "127.0.0.1", CodigoFonte: "https://example.com/vale", LimiteContas: 50,
	})
	h := httptest.NewServer(http.HandlerFunc(srv.handler))
	parar, feito := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(feito)
		tk := time.NewTicker(25 * time.Millisecond)
		defer tk.Stop()
		for {
			select {
			case <-parar:
				return
			case <-tk.C:
				mundo.Travar()
				mundo.Tick(time.Now().UnixMilli())
				srv.rede.transmitir()
				mundo.Destravar()
			}
		}
	}()
	defer func() { close(parar); <-feito; h.Close(); srv.Parar(); _ = banco.Fechar() }()

	type cliente struct {
		id     string
		sala   map[string]any
		vistos map[string]bool
	}
	entrar := func(nome string) *cliente {
		conta, _, _ := banco.CriarConta(nome, "senha-de-teste")
		tok, _ := banco.CriarSessao(conta)
		mundo.Travar()
		p := mundo.Entrar(conta)
		p.D.XP[jogo.PericiaCombate] = jogo.XpDoNivel(20)
		p.X, p.Y = mundo.Masmorra.Portas[0].Entrada.X, mundo.Masmorra.Portas[0].Entrada.Y
		p.D.X, p.D.Y = p.X, p.Y
		mundo.SalvarTudo()
		mundo.Destravar()
		c := &cliente{id: p.ID, vistos: map[string]bool{}}
		ws, info, ate := conectarWSConq(t, h, http.Header{}, map[string]any{"t": "entrar", "token": tok})
		t.Cleanup(func() { _ = ws.Close() })
		if info["covil"] == nil {
			t.Fatal("o mundo não anuncia a masmorra")
		}
		ate(func(m map[string]any) bool { return m["t"] == "covil" && m["estado"] == "porta" }, 5*time.Second)
		if err := ws.WriteJSON(map[string]any{"t": "covil", "op": "entrar"}); err != nil {
			t.Fatal(err)
		}
		c.sala = ate(func(m map[string]any) bool { return m["t"] == "covil" && m["estado"] == "espera" }, 5*time.Second)
		_ = ws.WriteJSON(map[string]any{"t": "covil", "op": "time", "n": 2})
		ate(func(m map[string]any) bool { return m["t"] == "covil" && m["time"] == 2.0 }, 5*time.Second)
		_ = ws.WriteJSON(map[string]any{"t": "covil", "op": "comecar"})
		fim := time.Now().Add(1200 * time.Millisecond)
		ate(func(m map[string]any) bool {
			if m["t"] == "q" {
				for _, e := range m["e"].([]any) {
					c.vistos[e.(map[string]any)["i"].(string)] = true
				}
				for _, f := range m["f"].([]any) {
					if i, ok := f.(map[string]any)["i"].(string); ok {
						c.vistos[i] = true
					}
				}
			}
			return time.Now().After(fim)
		}, 5*time.Second)
		return c
	}
	a := entrar("Ana")
	b := entrar("Bia")
	if a.sala["chefe"] == b.sala["chefe"] || !b.vistos[b.sala["chefe"].(string)] {
		t.Fatalf("cada sala tem a sua chefe: %v e %v", a.sala["chefe"], b.sala["chefe"])
	}
	if b.vistos[a.id] || b.vistos[a.sala["chefe"].(string)] {
		t.Fatal("quem está numa sala viu a outra")
	}
}

func mustConta(t *testing.T, id string) int64 {
	t.Helper()
	n, err := strconv.ParseInt(id[1:], 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// Pelo protocolo binário: a sala troca o keyframe, os companheiros aparecem e a sala do outro grupo não.
func TestVEPv2MasmorraSalasECompanheiros(t *testing.T) {
	st := novoServidorTeste2Fases(t, &jogo.OpcoesMundo{Agora: time.Now().UnixMilli(), Masmorras: true})
	mundo, banco := st.srv.mundo, st.srv.banco
	type visto struct {
		ws    *websocket.Conn
		id    string
		sala  uint32
		ids   map[string]bool
		nomes map[string]bool
		vista map[string]any
	}
	ler := func(c *visto, pronto func() bool) {
		t.Helper()
		for fim := time.Now().Add(8 * time.Second); !pronto(); {
			if time.Now().After(fim) {
				t.Fatalf("esperou demais: sala %d, vista %v", c.sala, c.vista)
			}
			_ = c.ws.SetReadDeadline(time.Now().Add(3 * time.Second))
			_, raw, err := c.ws.ReadMessage()
			if err != nil {
				t.Fatal(err)
			}
			f, err := protocolo.DecodificarFrame(raw)
			if err != nil {
				t.Fatal(err)
			}
			if f.Cab.Opcode == protocolo.OpJSONCold {
				var m map[string]any
				if json.Unmarshal(f.JSONCold, &m) == nil && m["t"] == "covil" {
					c.vista = m
				}
			}
			if f.Tick == nil {
				continue
			}
			if f.Tick.IsKeyframe {
				c.sala, c.ids = f.Tick.RoomID, map[string]bool{}
			}
			for _, w := range f.Tick.Removes {
				delete(c.ids, protocolo.FormatWireID(w))
			}
			for _, s := range f.Tick.Spawns {
				c.ids[protocolo.FormatWireID(s.ID)] = true
			}
			for _, p := range f.Tick.PlayerMetas {
				c.nomes[p.Nome] = true
			}
		}
	}
	entrar := func(nome string, porta int) *visto {
		t.Helper()
		conta, _, _ := banco.CriarConta(nome, "senha-de-teste")
		tok, _ := banco.CriarSessao(conta)
		mundo.Travar()
		p := mundo.Entrar(conta)
		p.D.XP[jogo.PericiaCombate] = jogo.XpDoNivel(20)
		p.X, p.Y = mundo.Masmorra.Portas[porta].Entrada.X, mundo.Masmorra.Portas[porta].Entrada.Y
		p.D.X, p.D.Y = p.X, p.Y
		mundo.MarcarDBSujo(p)
		mundo.SalvarTudo()
		mundo.Destravar()
		u, _ := url.Parse(st.http.URL)
		d := websocket.Dialer{Subprotocols: []string{protocolo.SubprotocoloV2}}
		ws, _, err := d.Dial("ws://"+u.Host+"/ws", http.Header{"Origin": []string{"http://" + u.Host}})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = ws.Close() })
		ola, _ := protocolo.CodificarHelloC(protocolo.HelloC{ProtoVer: int(protocolo.VersaoProto), SchemaHash: protocolo.SchemaHash, Caps: 1, Rx: 14, Ry: 11})
		_ = ws.WriteMessage(websocket.BinaryMessage, ola)
		_ = ws.WriteJSON(map[string]any{"t": "entrar", "token": tok})
		c := &visto{ws: ws, id: p.ID, ids: map[string]bool{}, nomes: map[string]bool{}}
		ler(c, func() bool { return c.vista["estado"] == "porta" })
		_ = ws.WriteJSON(map[string]any{"t": "covil", "op": "entrar"})
		ler(c, func() bool {
			chefe, _ := c.vista["chefe"].(string)
			return c.sala != jogo.SalaMundo && c.vista["estado"] == "espera" && c.ids[chefe] && c.ids[c.id] && len(c.ids) == 4
		})
		if c.vista["fases"] != nil {
			t.Fatal("as fases já vão nos dados estáticos")
		}
		if !c.nomes["Téo (bot)"] || !c.nomes["Rosa (bot)"] {
			t.Fatalf("os companheiros não apareceram: %v", c.nomes)
		}
		return c
	}
	a := entrar("Ana", 0)
	_ = a.ws.WriteJSON(map[string]any{"t": "covil", "op": "dificuldade", "n": 1}) // nível 20: recusado
	_ = a.ws.WriteJSON(map[string]any{"t": "covil", "op": "time", "n": 2})
	ler(a, func() bool { return a.vista["time"] == 2.0 })
	if a.vista["dificuldade"] != 0.0 {
		t.Fatal("o Difícil abriu para quem não tem o nível")
	}
	mundo.Travar()
	mundo.Jogadores[mustConta(t, a.id)].D.XP[jogo.PericiaCombate] = jogo.XpDoNivel(24)
	mundo.Destravar()
	_ = a.ws.WriteJSON(map[string]any{"t": "covil", "op": "dificuldade", "n": 1})
	ler(a, func() bool { return a.vista["dificuldade"] == 1.0 })
	b := entrar("Bia", 0)
	if a.sala == b.sala || a.vista["chefe"] == b.vista["chefe"] || b.ids[a.id] || b.ids[a.vista["chefe"].(string)] {
		t.Fatal("quem está numa sala viu a outra")
	}
	_ = b.ws.WriteJSON(map[string]any{"t": "covil", "op": "sair"})
	ler(b, func() bool { return b.sala == jogo.SalaMundo && b.vista["estado"] == "porta" && b.ids[b.id] })
	for id := range b.ids {
		if id == b.vista["chefe"] {
			t.Fatal("a chefe saiu junto para o vale")
		}
	}
	// A entrada das Ruínas leva ao Cofre, com a chefe e o canto do mapa dele.
	c := entrar("Caio", 1)
	if a.vista["masmorra"] != "covil_raizes" || c.vista["masmorra"] != "cofre_cinzas" {
		t.Fatalf("cada entrada leva à sua masmorra: %v e %v", a.vista["masmorra"], c.vista["masmorra"])
	}
	if d := entrar("Davi", 2); d.vista["masmorra"] != "mina_congelada" {
		t.Fatalf("a entrada das Minas Altas levou a %v", d.vista["masmorra"])
	}
	_ = c.ws.WriteJSON(map[string]any{"t": "covil", "op": "comecar"})
	ler(c, func() bool { return c.vista["estado"] == "luta" })
	_ = c.ws.WriteJSON(map[string]any{"t": "covil", "op": "sair"})
	ler(c, func() bool {
		return c.sala == jogo.SalaMundo && c.vista["estado"] == "porta" && c.vista["masmorra"] == "cofre_cinzas"
	})
}
