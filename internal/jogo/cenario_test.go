package jogo

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"regexp"
	"slices"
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
	for _, f := range []string{"cenario", "natureza", "animado", "ruinas", "vilarejos"} {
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
	ruinas := regexp.MustCompile(`(\w+): \['ruinas', (\d+), 3[,\]]`).FindAllStringSubmatch(string(js), -1)
	if len(ruinas) != 7 {
		t.Fatalf("esperadas 7 peças pequenas na folha das ruínas, há %d", len(ruinas))
	}
	for _, p := range ruinas {
		col, _ := strconv.Atoi(p[2])
		confere("ruinas", p[1], col*16, 48)
	}
	vilarejos := regexp.MustCompile(`(\w+): \['vilarejos', (\d+), 0[,\]]`).FindAllStringSubmatch(string(js), -1)
	if len(vilarejos) != 13 {
		t.Fatalf("esperadas 13 peças na folha dos vilarejos, há %d", len(vilarejos))
	}
	for _, p := range vilarejos {
		col, _ := strconv.Atoi(p[2])
		confere("vilarejos", p[1], col*16, 0)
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
	for _, renque := range RENQUES {
		for _, peca := range renque {
			pedidas[peca]++
		}
	}
	for peca, n := range pedidas {
		if conta[peca] < n {
			t.Errorf("%s: couberam %d de %d", peca, conta[peca], n)
		}
		medida := regexp.MustCompile(`\b` + peca + `: \['(?:cenario|natureza|ruinas)', \d+, \d+, (\d+), (\d+)\]`).FindSubmatch(js)
		if medida == nil {
			t.Errorf("%s não está em GRANDES, de web/cenario.js", peca)
			continue
		}
		if larga := string(medida[1]) == "32" && string(medida[2]) != "40"; larga != LARGAS[peca] {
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

// Os renques entram por último: tirá-los deixa o vale exatamente como seria sem eles. E nenhum tapa onde nasce uma criatura.
func TestRenquesDasRuinas(t *testing.T) {
	m := NewMapa()
	var fachadas []Enfeite
	for i, e := range m.Cenario {
		if e.Peca == "fachada_queimada" || e.Peca == "fachada_caida" {
			fachadas = append(fachadas, e)
		} else if len(fachadas) > 0 {
			t.Fatalf("%s, na posição %d, veio depois dos renques", e.Peca, i)
		}
	}
	i := 0
	for _, renque := range RENQUES {
		for k, peca := range renque {
			if i >= len(fachadas) {
				t.Fatalf("só couberam %d fachadas", len(fachadas))
			}
			if e, q := fachadas[i], fachadas[i-k]; e.Peca != peca || e.Y != q.Y || e.X != q.X+k*2 {
				t.Errorf("fachada %d fora do renque: %+v", i, e)
			}
			i++
		}
	}
	for _, e := range fachadas {
		if m.Chao[m.I(e.X, e.Y)] != T.Ruina || m.Chao[m.I(e.X+1, e.Y)] != T.Ruina {
			t.Errorf("fachada fora do chão da cidade, em %d,%d", e.X, e.Y)
		}
		for _, c := range m.Criaturas {
			if c.X >= e.X && c.X < e.X+2 && c.Y <= e.Y && c.Y > e.Y-3 {
				t.Errorf("%s nasce atrás de uma fachada, em %d,%d", c.Tipo, c.X, c.Y)
			}
		}
	}
}

// O chão próprio dos vilarejos é só cor, e as marcas da história ficam em chão livre, fora da trilha e longe de recurso.
func TestChaoEMarcasDosVilarejos(t *testing.T) {
	m := NewMapa()
	js, err := os.ReadFile("../../web/cenario.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range LUGARES {
		c, ok := COBERTURA[l.ID]
		if !ok || c.Raio == 0 {
			continue
		}
		n := 0
		for y := l.Y - 10; y <= l.Y+10; y++ {
			for x := l.X - 10; x <= l.X+10; x++ {
				if m.Chao[m.I(x, y)] == c.Chao {
					n++
				}
			}
		}
		if n < 100 {
			t.Errorf("%s: só %d casas com o chão próprio", l.Nome, n)
		}
	}
	// No pátio do Pouso Seco e no acampamento tudo é terra batida: ali a trilha não se distingue pelo chão.
	patio := func(x, y int) bool {
		for _, l := range LUGARES {
			if l.ID == "acampamento" && math.Hypot(float64(x-l.X), float64(y-l.Y)) < float64(l.Raio) {
				return true
			}
			if COBERTURA[l.ID].Chao == T.Terra && COBERTURA[l.ID].Raio > 0 && math.Hypot(float64(x-l.X), float64(y-l.Y)) < 12 {
				return true
			}
		}
		return false
	}
	recurso := map[int]bool{}
	for _, r := range m.Recursos {
		recurso[m.I(r.X, r.Y)] = true
	}
	bloco := regexp.MustCompile(`(?:SINOS|BOTAS|LAMPARINAS|GALERIA|PAO|NUCLEOS|MUDAS|LOBOS|LATA|PASSAGEM|MANTA|FLORES|FOGUEIRAS|PICARETA|GOLENS|ARADO|TRIGO) = ([^;]+);`).FindAllSubmatch(js, -1)
	if len(bloco) != 17 {
		t.Fatalf("esperadas 17 listas de marcas em cenario.js, há %d", len(bloco))
	}
	for _, b := range bloco {
		for _, p := range regexp.MustCompile(`\[(\d+), (\d+)\]`).FindAllSubmatch(b[1], -1) {
			x, _ := strconv.Atoi(string(p[1]))
			y, _ := strconv.Atoi(string(p[2]))
			if c := m.Chao[m.I(x, y)]; !m.Livre(x, y) || recurso[m.I(x, y)] || c == T.Terra && !patio(x, y) || c == T.Praca {
				t.Errorf("marca em %d,%d: casa ocupada ou no meio do caminho", x, y)
			}
		}
	}
}

// A cerca da Porteira deixa a trilha passar entre os dois postes, e o navegador desenha a porteira no mesmo lugar.
func TestCercaDaPorteira(t *testing.T) {
	m := NewMapa()
	p := PORTEIRA
	for i, livre := range []bool{false, true, true, false} {
		if m.Livre(p.X+i, p.Y) != livre {
			t.Errorf("casa %d,%d: livre deveria ser %v", p.X+i, p.Y, livre)
		}
	}
	if m.Chao[m.I(p.X+1, p.Y)] != T.Terra || m.Chao[m.I(p.X+2, p.Y)] != T.Terra {
		t.Error("a trilha não passa pela porteira")
	}
	n := 0
	for _, e := range m.Cenario {
		if e.Peca == "cerca" {
			n++
		}
	}
	if n < 12 {
		t.Errorf("só %d pedaços de cerca", n)
	}
	js, err := os.ReadFile("../../web/porteira.js")
	if err != nil {
		t.Fatal(err)
	}
	onde := regexp.MustCompile(`PORTEIRA = \{ x: (\d+), y: (\d+) \}`).FindSubmatch(js)
	if onde == nil || string(onde[1]) != strconv.Itoa(p.X) || string(onde[2]) != strconv.Itoa(p.Y) {
		t.Errorf("web/porteira.js e o servidor discordam do lugar da porteira: %s", onde)
	}
}

// A estalagem ocupa seis casas de largura, e a tropa do pátio, as escoras da grota e os lampiões dos picos couberam todos, com o mesmo tamanho dos dois lados.
func TestPecasDeLugarCerto(t *testing.T) {
	m := NewMapa()
	js, err := os.ReadFile("../../web/cenario.js")
	if err != nil {
		t.Fatal(err)
	}
	postas := map[Enfeite]bool{}
	for _, e := range m.Cenario {
		postas[e] = true
	}
	for _, e := range slices.Concat(TROPA, ESCORAS, LAMPIOES, TENDAS) {
		if !postas[e] {
			t.Errorf("%s não coube em %d,%d", e.Peca, e.X, e.Y)
		}
		largura := 16
		if LARGAS[e.Peca] {
			largura = 32
		}
		if !regexp.MustCompile(fmt.Sprintf(`\b%s: \['vilarejos', \d+, \d+, %d, 32\]`, e.Peca, largura)).Match(js) {
			t.Errorf("%s: o cliente e o servidor discordam da largura", e.Peca)
		}
	}
	for _, c := range m.Casas {
		if c.Obra != "estalagem" {
			continue
		}
		if c.L != 6 {
			t.Errorf("estalagem com %d casas de largura", c.L)
		}
		for _, r := range m.Recursos {
			if r.X >= c.X && r.X < c.X+c.L && r.Y >= c.Y && r.Y < c.Y+c.A {
				t.Errorf("recurso dentro da estalagem, em %d,%d", r.X, r.Y)
			}
		}
	}
}

// A passarela do brejo é só desenho: as tábuas inteiras ficam em terra livre, as outras na água, e em nenhum lugar cobre recurso ou peça grande.
func TestPassarelaDoBrejo(t *testing.T) {
	m := NewMapa()
	js, err := os.ReadFile("../../web/cenario.js")
	if err != nil {
		t.Fatal(err)
	}
	ocupada := map[Ponto]bool{}
	for _, r := range m.Recursos {
		ocupada[Ponto{X: r.X, Y: r.Y}] = true
	}
	for _, e := range m.Cenario {
		for _, c := range e.casasDe() {
			ocupada[c] = true
		}
	}
	trechos := regexp.MustCompile(`\{ x: (\d+), y: (\d+), t: '([^']+)' \}`).FindAllSubmatch(js, -1)
	if len(trechos) != 2 {
		t.Fatalf("esperados 2 trechos de passarela, há %d", len(trechos))
	}
	for _, tr := range trechos {
		x0, _ := strconv.Atoi(string(tr[1]))
		y, _ := strconv.Atoi(string(tr[2]))
		for i, peca := range string(tr[3]) {
			if peca == ' ' {
				continue
			}
			p := Ponto{X: x0 + i, Y: y}
			agua := m.Chao[m.I(p.X, p.Y)] == T.Agua
			if ocupada[p] || (!agua && !m.Livre(p.X, p.Y)) || (peca == 'i') == agua {
				t.Errorf("tábua %q em lugar errado, em %d,%d", peca, p.X, p.Y)
			}
		}
	}
}

// As galerias das minas são só desenho: cada boca fica no pé de um paredão, com chão livre na frente.
func TestGaleriasDasMinas(t *testing.T) {
	m := NewMapa()
	js, err := os.ReadFile("../../web/cenario.js")
	if err != nil {
		t.Fatal(err)
	}
	bocas := regexp.MustCompile(`\{ p: 'galeria_\w+', x: (\d+), y: (\d+) \}`).FindAllSubmatch(js, -1)
	if len(bocas) != 8 {
		t.Fatalf("esperadas 8 galerias, há %d", len(bocas))
	}
	for _, b := range bocas {
		x, _ := strconv.Atoi(string(b[1]))
		y, _ := strconv.Atoi(string(b[2]))
		for a := 0; a < 2; a++ {
			if m.Chao[m.I(x+a, y)] != T.Penhasco || m.Chao[m.I(x+a, y-1)] != T.Penhasco || !m.Livre(x+a, y+1) {
				t.Errorf("galeria em %d,%d: sem paredão atrás ou sem chão na frente", x, y)
			}
		}
	}
}

// Cada peça que se mexe tem os seis quadros na folha animada, do tamanho da peça parada.
func TestCenarioAnimado(t *testing.T) {
	js, err := os.ReadFile("../../web/cenario.js")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("../../arte/cenario/animado.json")
	if err != nil {
		t.Fatal(err)
	}
	type lugar struct{ X, Y, L, A int }
	folha := map[string]lugar{}
	if err := json.Unmarshal(raw, &folha); err != nil {
		t.Fatal(err)
	}
	animadas := regexp.MustCompile(`(\w+): \{ y: (\d+), ms: \d+`).FindAllStringSubmatch(string(js), -1)
	if len(animadas) != 4 || len(folha) != 24 {
		t.Fatalf("%d peças animadas em cenario.js e %d quadros na folha", len(animadas), len(folha))
	}
	for _, m := range animadas {
		parada := regexp.MustCompile(`\b` + m[1] + `: \['\w+', \d+, \d+, (\d+), (\d+)\]`).FindStringSubmatch(string(js))
		if parada == nil {
			t.Errorf("%s não está em GRANDES", m[1])
			continue
		}
		y, _ := strconv.Atoi(m[2])
		l, _ := strconv.Atoi(parada[1])
		a, _ := strconv.Atoi(parada[2])
		for n := range 6 {
			if q := folha[m[1]+"_"+strconv.Itoa(n)]; q != (lugar{n * l, y, l, a}) {
				t.Errorf("%s, quadro %d: %+v na folha", m[1], n, q)
			}
		}
	}
}
