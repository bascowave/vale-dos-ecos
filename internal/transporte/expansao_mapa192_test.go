package transporte

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func TestTransporteMapa192Nivel50AlforjesEMCP(t *testing.T) {
	// 1. Mensagens WS e passos de plano aceitam 0..191 e recusam 192 / -1.
	for _, ok := range [][2]int{{0, 0}, {159, 159}, {160, 160}, {166, 162}, {191, 191}} {
		raw, _ := json.Marshal(map[string]any{"t": "ir", "x": ok[0], "y": ok[1]})
		if _, _, valido := interpretar(raw); !valido {
			t.Errorf("mensagem ir (%d,%d) deveria ser aceita", ok[0], ok[1])
		}
		x, y := ok[0], ok[1]
		if !validarPassoJSON(jogo.Passo{Acao: "ir", X: &x, Y: &y}) {
			t.Errorf("passo ir (%d,%d) deveria ser aceito", ok[0], ok[1])
		}
	}
	for _, ruim := range [][2]int{{-1, 0}, {0, -1}, {192, 0}, {0, 192}, {200, 200}} {
		raw, _ := json.Marshal(map[string]any{"t": "ir", "x": ruim[0], "y": ruim[1]})
		if _, _, valido := interpretar(raw); valido {
			t.Errorf("mensagem ir (%d,%d) deveria ser recusada", ruim[0], ruim[1])
		}
		x, y := ruim[0], ruim[1]
		if validarPassoJSON(jogo.Passo{Acao: "ir", X: &x, Y: &y}) {
			t.Errorf("passo ir (%d,%d) deveria ser recusado", ruim[0], ruim[1])
		}
	}

	// 2. Esquema MCP anuncia x/y até 191 e acima_do_nivel até 50.
	tools := ferramentasMCP(true, true, true, true)
	var achouPlano bool
	for _, tool := range tools {
		if tool["name"] != "executar_plano" {
			continue
		}
		achouPlano = true
		schema := tool["inputSchema"].(map[string]any)["properties"].(map[string]any)
		passosProps := schema["passos"].(map[string]any)["items"].(map[string]any)["properties"].(map[string]any)
		if got := passosProps["x"].(map[string]any)["maximum"]; got != jogo.MAPA_LADO-1 {
			t.Errorf("MCP x.maximum=%v, want %d", got, jogo.MAPA_LADO-1)
		}
		if got := passosProps["y"].(map[string]any)["maximum"]; got != jogo.MAPA_LADO-1 {
			t.Errorf("MCP y.maximum=%v, want %d", got, jogo.MAPA_LADO-1)
		}
		guardaProps := schema["guarda"].(map[string]any)["properties"].(map[string]any)
		if got := guardaProps["acima_do_nivel"].(map[string]any)["maximum"]; got != jogo.NIVEL_MAXIMO {
			t.Errorf("MCP guarda.acima_do_nivel.maximum=%v, want %d", got, jogo.NIVEL_MAXIMO)
		}
	}
	if !achouPlano {
		t.Fatal("ferramenta executar_plano ausente no esquema MCP")
	}

	// 3. /dados.<ver>.json entrega lado 192, 51 marcos de nível (0..50), patente Voz do Vale (300) e 6 alforjes.
	st := novoServidorTeste(t)
	resp, body := st.req(http.MethodGet, "/dados."+st.srv.versao+".json", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("/dados status=%d", resp.StatusCode)
	}
	var dados struct {
		Lado     int `json:"lado"`
		Niveis   []int `json:"niveis"`
		Patentes []struct {
			Nome string `json:"nome"`
			Soma int    `json:"soma"`
		} `json:"patentes"`
		Mochila struct {
			Base    int   `json:"base"`
			Alforje int   `json:"alforje"`
			Precos  []int `json:"precos"`
		} `json:"mochila"`
	}
	if err := json.Unmarshal(body, &dados); err != nil {
		t.Fatal(err)
	}
	if dados.Lado != 192 {
		t.Errorf("dados.lado=%d, want 192", dados.Lado)
	}
	if len(dados.Niveis) != jogo.NIVEL_MAXIMO+1 || dados.Niveis[jogo.NIVEL_MAXIMO-1] != jogo.XpDoNivel(jogo.NIVEL_MAXIMO) {
		t.Errorf("dados.niveis inesperado: len=%d nv50=%d want=%d", len(dados.Niveis), dados.Niveis[jogo.NIVEL_MAXIMO-1], jogo.XpDoNivel(jogo.NIVEL_MAXIMO))
	}
	ultima := dados.Patentes[len(dados.Patentes)-1]
	if ultima.Nome != "Voz do Vale" || ultima.Soma != 300 {
		t.Errorf("última patente inesperada: %+v", ultima)
	}
	if dados.Mochila.Base != 60 || dados.Mochila.Alforje != 20 || len(dados.Mochila.Precos) != 6 || dados.Mochila.Precos[4] != 10000 || dados.Mochila.Precos[5] != 25000 {
		t.Errorf("mochila inesperada: %+v", dados.Mochila)
	}
}
