package transporte

import (
	"strings"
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

// Prêmios não podem empurrar uma queda para fora de "Antes deste plano".
func TestPremiosNaoEscondemQueda(t *testing.T) {
	p := &jogo.Jogador{D: &jogo.DadosPersonagem{ID: 1}}
	for i, tipo := range []string{"morte", "premio", "premio", "premio", "evento_fim", "premio"} {
		p.Eventos = append(p.Eventos, jogo.Evento{Seq: int64(i + 1), Tipo: tipo, Texto: tipo})
	}
	out := (&Mcp{cursores: map[int64]int64{}}).quedasNaoVistas(p)
	if got := strings.Join(out, " "); got != "- morte - premio - premio - evento_fim - premio" {
		t.Fatalf("saiu: %s", got)
	}
}
