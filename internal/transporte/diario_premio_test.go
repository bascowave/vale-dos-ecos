package transporte

import (
	"testing"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

// O aviso "premio" é o único com a lista do que se ganhou: não pode ser cortado numa enxurrada de avisos.
func TestDiarioNaoCortaOPremio(t *testing.T) {
	l := []jogo.Evento{{Tipo: "premio", Texto: "prêmio"}}
	for i := 0; i < 20; i++ {
		l = append(l, jogo.Evento{Tipo: "aviso"})
	}
	if out := recentesComQuedas(l, 12); len(out) != 12 || out[0].Tipo != "premio" {
		t.Fatalf("o prêmio foi cortado: %+v", out)
	}
}
