package transporte

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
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
		p.X, p.Y = mundo.Masmorra.Entrada.X, mundo.Masmorra.Entrada.Y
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
