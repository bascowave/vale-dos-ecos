package jogo

import (
	"strings"
	"testing"
)

// O número é o que resta hoje, e o zero também aparece.
func TestLinhaDoFolegoDizVitoriasRestantes(t *testing.T) {
	a := comFolego(t)
	p := a.jogador("Saldo")
	for usadas, quer := range []string{
		"Vitórias cheias restantes hoje, em chefes e eventos: 2 de 2.",
		"Vitórias cheias restantes hoje, em chefes e eventos: 1 de 2.",
		"Vitórias cheias restantes hoje, em chefes e eventos: 0 de 2; até o dia virar, vale o prêmio comum.",
	} {
		a.mundo.folego(p).Vitorias = usadas
		if l := LinhaDoFolego(a.mundo, p); !strings.HasSuffix(l, " "+quer) {
			t.Errorf("usadas %d: %q", usadas, l)
		}
	}
}
