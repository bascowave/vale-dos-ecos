package jogo

import (
	"encoding/json"
	"fmt"
	"image/png"
	"os"
	"regexp"
	"strings"
	"testing"
)

// web/itens.js é gerado: tem de mostrar, pixel a pixel, o que está na folha de arte/itens.
func TestIconesDeItensIguaisAFolha(t *testing.T) {
	js, err := os.ReadFile("../../web/itens.js")
	if err != nil {
		t.Fatal(err)
	}
	arq, err := os.Open("../../arte/itens/itens.png")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = arq.Close() }()
	folha, err := png.Decode(arq)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("../../arte/itens/itens.json")
	if err != nil {
		t.Fatal(err)
	}
	var onde map[string]struct{ X, Y, L, A int }
	if err := json.Unmarshal(raw, &onde); err != nil {
		t.Fatal(err)
	}
	texto := strings.ReplaceAll(string(js), "\r\n", "\n")
	achados := regexp.MustCompile("(?m)^  (\\w+): \\[`\n([^`]+)`, \\{ ([^}]+) \\}\\],$").FindAllStringSubmatch(texto, -1)
	if len(achados) != len(onde) || len(onde) == 0 {
		t.Fatalf("%d ícones em itens.js e %d na folha", len(achados), len(onde))
	}
	for _, m := range achados {
		nome := m[1]
		if _, ok := ITENS[nome]; !ok {
			t.Errorf("%s não é um item do jogo", nome)
		}
		lugar, ok := onde[nome]
		if !ok {
			t.Errorf("%s não está na folha", nome)
			continue
		}
		cores := map[byte]string{}
		for _, c := range regexp.MustCompile(`(\w): '(#[0-9a-f]{6})'`).FindAllStringSubmatch(m[3], -1) {
			cores[c[1][0]] = c[2]
		}
		linhas := strings.Split(m[2], "\n")
		if len(linhas) != lugar.A {
			t.Errorf("%s: %d linhas, esperadas %d", nome, len(linhas), lugar.A)
			continue
		}
		for y, l := range linhas {
			if len(l) != lugar.L {
				t.Errorf("%s: linha %d com %d pixels", nome, y, len(l))
				continue
			}
			for x := range len(l) {
				r, g, b, a := folha.At(lugar.X+x, lugar.Y+y).RGBA()
				quer := ""
				if a > 0 {
					quer = fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8)
				}
				if tem := cores[l[x]]; tem != quer {
					t.Errorf("%s em %d,%d: %q, na folha %q", nome, x, y, tem, quer)
				}
			}
		}
	}
}
