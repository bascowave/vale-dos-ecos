package jogo

import (
	"strings"
	"testing"
)

func conferirCarga(mochilaCheia string, mochila, cofre map[string]int, passos []Passo) string {
	inst := InstintosPadrao
	inst.MochilaCheia = mochilaCheia
	r := ConferirSequencia(Plano{Passos: passos, Repetir: 1}, Partida{
		XP: map[Pericia]int{}, Mochila: mochila, Cofre: cofre, Capacidade: 20, Instintos: inst,
	})
	textos := []string{}
	for _, c := range r {
		textos = append(textos, c.Texto)
	}
	return strings.Join(textos, " | ")
}

// Fabricar consome o que está na mochila e libera espaço para a coleta seguinte.
func TestConferirFabricarLiberaEspaco(t *testing.T) {
	cobre := func(q int) Passo { return Passo{Acao: "coletar", Alvo: ptrStr("cobre"), Quantidade: ptrInt(q)} }
	barras := func(q int) Passo { return Passo{Acao: "fabricar", Item: ptrStr("barra_cobre"), Quantidade: ptrInt(q)} }
	issue := []Passo{cobre(20), barras(10), cobre(10), barras(5)}
	for _, inst := range []string{"vender", "parar", "depositar"} {
		if a := conferirCarga(inst, nil, nil, issue); a != "" {
			t.Errorf("%s: %s", inst, a)
		}
	}

	// Transbordo de verdade continua avisando.
	transborda := []Passo{cobre(20), barras(10), cobre(11)}
	if a := conferirCarga("parar", nil, nil, transborda); !strings.Contains(a, "pode parar antes de juntar 11") {
		t.Errorf("parar com transbordo: %q", a)
	}
	transborda = append(transborda[:2:2], cobre(20), barras(10))
	if a := conferirCarga("vender", nil, nil, transborda); !strings.Contains(a, "não garantido") {
		t.Errorf("vender com transbordo: %q", a)
	}

	// Ingrediente que só estava no cofre não libera espaço.
	doCofre := []Passo{barras(10), cobre(11)}
	if a := conferirCarga("parar", nil, map[string]int{"minerio_cobre": 20}, doCofre); !strings.Contains(a, "pode parar antes") {
		t.Errorf("ingrediente do cofre: %q", a)
	}

	// Falta real de material continua avisando.
	if a := conferirCarga("vender", nil, nil, []Passo{cobre(10), barras(10)}); !strings.Contains(a, "Minério de cobre 10/20") {
		t.Errorf("falta de material: %q", a)
	}
}
