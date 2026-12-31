// Imprime um resumo do mapa gerado: útil ao mexer em mapa.go.
// Uso: go run ./cmd/ver-mapa
package main

import (
	"fmt"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func main() {
	t0 := time.Now()
	m := jogo.NewMapa()
	fmt.Println("gerado em", time.Since(t0).Milliseconds(), "ms")
	s := ".\"-:~_^,#%o=+*!"
	for y := 0; y < m.Lado; y += 2 {
		l := ""
		for x := 0; x < m.Lado; x++ {
			if x == 80 && y == 82 {
				l += "@"
			} else {
				l += string(rune(s[m.Chao[m.I(x, y)]]))
			}
		}
		fmt.Println(l)
	}
	contaRec := map[string]int{}
	for _, r := range m.Recursos {
		contaRec[r.Tipo]++
	}
	contaCri := map[string]int{}
	for _, c := range m.Criaturas {
		contaCri[c.Tipo]++
	}
	fmt.Println(contaRec)
	fmt.Println(contaCri)
	for _, l := range jogo.LUGARES {
		c := m.Caminho(80, 82, l.X, l.Y, 3)
		if c == nil {
			fmt.Println(l.ID, "INALCANÇÁVEL")
		} else {
			fmt.Println(l.ID, len(c))
		}
	}
}
