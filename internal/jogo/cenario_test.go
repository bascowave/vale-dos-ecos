package jogo

import (
	"bytes"
	"encoding/json"
	"os"
	"regexp"
	"strconv"
	"testing"
)

// As folhas do jogo são cópias das de arte/cenario, e web/cenario.js aponta cada peça para o lugar certo nelas.
func TestCenarioFolhasEPecas(t *testing.T) {
	js, err := os.ReadFile("../../web/cenario.js")
	if err != nil {
		t.Fatal(err)
	}
	type lugar struct{ X, Y, A int }
	onde := map[string]map[string]lugar{}
	for _, f := range []string{"cenario", "natureza"} {
		jogo, err := os.ReadFile("../../web/arte/" + f + ".png")
		if err != nil {
			t.Fatal(err)
		}
		arte, err := os.ReadFile("../../arte/cenario/" + f + ".png")
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(jogo, arte) {
			t.Errorf("%s.png: web/arte difere de arte/cenario", f)
		}
		raw, err := os.ReadFile("../../arte/cenario/" + f + ".json")
		if err != nil {
			t.Fatal(err)
		}
		m := map[string]lugar{}
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatal(err)
		}
		onde[f] = m
	}
	confere := func(folha, nome string, x, y int) {
		if l, ok := onde[folha][nome]; !ok || l != (lugar{X: x, Y: y, A: 16}) {
			t.Errorf("%s: esperado em %d,%d de %s, está em %+v", nome, x, y, folha, l)
		}
	}
	primeira := regexp.MustCompile(`(\w+): \['cenario', (\d+), 0`).FindAllStringSubmatch(string(js), -1)
	if len(primeira) != 8 {
		t.Fatalf("esperadas 8 peças na primeira folha, há %d", len(primeira))
	}
	for _, p := range primeira {
		col, _ := strconv.Atoi(p[2])
		confere("cenario", p[1], col*16, 0)
	}
	lista := regexp.MustCompile(`fromEntries\(\[([^\]]+)\]`).FindSubmatch(js)
	if lista == nil {
		t.Fatal("lista de peças da segunda folha não encontrada em cenario.js")
	}
	segunda := regexp.MustCompile(`'(\w+)'`).FindAllSubmatch(lista[1], -1)
	if len(segunda) != 16 {
		t.Fatalf("esperadas 16 peças na segunda folha, há %d", len(segunda))
	}
	for i, p := range segunda {
		confere("natureza", string(p[1]), i*16, 72)
	}
}

func TestPlantioCompletoEDesenhado(t *testing.T) {
	js, err := os.ReadFile("../../web/cenario.js")
	if err != nil {
		t.Fatal(err)
	}
	conta := map[string]int{}
	for _, e := range NewMapa().Cenario {
		conta[e.Peca]++
	}
	pedidas := map[string]int{}
	for _, p := range PLANTIO {
		pedidas[p.peca] += p.quantos
	}
	for peca, n := range pedidas {
		if conta[peca] < n {
			t.Errorf("%s: couberam %d de %d", peca, conta[peca], n)
		}
		medida := regexp.MustCompile(`\b` + peca + `: \['(?:cenario|natureza)', \d+, \d+, (\d+), (\d+)\]`).FindSubmatch(js)
		if medida == nil {
			t.Errorf("%s não está em GRANDES, de web/cenario.js", peca)
			continue
		}
		if larga := string(medida[1]) == "32" && string(medida[2]) == "32"; larga != LARGAS[peca] {
			t.Errorf("%s: o cliente e o servidor discordam da largura", peca)
		}
	}
}

func TestPlantioNaoFechaPassagemNemMexeNoResto(t *testing.T) {
	m := NewMapa()
	ocupado := map[int]string{}
	for _, e := range m.Cenario {
		for _, c := range e.casasDe() {
			k := m.I(c.X, c.Y)
			if ocupado[k] != "" || m.Livre(c.X, c.Y) {
				t.Errorf("%s em %d,%d: casa repetida ou livre", e.Peca, c.X, c.Y)
			}
			ocupado[k] = e.Peca
		}
	}
	// Sem as peças, o que se alcança a pé é o mesmo, fora as casas que elas ocupam.
	com := m.alcancaveis()
	for k := range ocupado {
		m.Bloqueado[k] = 0
	}
	for k, v := range m.alcancaveis() {
		if v != com[k] && ocupado[k] == "" {
			t.Errorf("casa %d,%d ficou cercada", k%m.Lado, k/m.Lado)
		}
	}
	for _, r := range m.Recursos {
		if ocupado[m.I(r.X, r.Y)] != "" {
			t.Errorf("peça sobre recurso em %d,%d", r.X, r.Y)
		}
	}
	for _, c := range m.Criaturas {
		if ocupado[m.I(c.X, c.Y)] != "" {
			t.Errorf("peça onde nasce %s", c.Tipo)
		}
	}
}
