package jogo

import (
	"bytes"
	"encoding/json"
	"os"
	"regexp"
	"strconv"
	"testing"
)

// As construções estão no mapa, têm lugar na folha e cabem no chão da casa que ocupam.
func TestConstrucoesNoMapaENaFolha(t *testing.T) {
	ler := func(arq string) []byte {
		b, err := os.ReadFile(arq)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	if !bytes.Equal(ler("../../web/arte/construcoes.png"), ler("../../arte/construcoes/construcoes.png")) {
		t.Error("construcoes.png: web/arte difere de arte/construcoes")
	}
	type lugar struct{ X, Y, L, A int }
	var folha map[string]lugar
	if err := json.Unmarshal(ler("../../arte/construcoes/construcoes.json"), &folha); err != nil {
		t.Fatal(err)
	}
	noJogo := map[string]lugar{}
	for _, m := range regexp.MustCompile(`(\w+): \[(\d+), (\d+), (\d+), (\d+)\]`).FindAllStringSubmatch(string(ler("../../web/construcoes.js")), -1) {
		n := [4]int{}
		for i := range n {
			n[i], _ = strconv.Atoi(m[i+2])
		}
		noJogo[m[1]] = lugar{n[0], n[1], n[2], n[3]}
	}
	vistas := map[string]int{}
	m := NewMapa()
	for _, e := range m.Cenario {
		if m.atrasDeObra(e) {
			t.Errorf("%s em %d,%d fica escondida atrás de uma construção", e.Peca, e.X, e.Y)
		}
	}
	for _, c := range m.Casas {
		if c.Obra == "" {
			continue
		}
		vistas[c.Obra]++
		l, ok := noJogo[c.Obra]
		if !ok || l != folha[c.Obra] {
			t.Errorf("%s: no jogo em %+v, na folha em %+v", c.Obra, l, folha[c.Obra])
		}
		if l.L != c.L*16 || l.A < c.A*16 {
			t.Errorf("%s: desenho de %d×%d numa casa de %d×%d", c.Obra, l.L, l.A, c.L*16, c.A*16)
		}
	}
	for _, nome := range []string{"taverna", "ferraria", "capela", "moinho", "casa_pescador", "torre", "casa_aberta", "boca_mina", "galpao", "estalagem"} {
		if vistas[nome] != 1 {
			t.Errorf("%s: %d no mapa, esperada 1", nome, vistas[nome])
		}
	}
}
