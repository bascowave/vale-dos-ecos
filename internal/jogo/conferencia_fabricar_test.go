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

	// Fabricar com material do cofre não aumenta a conta: ao buscar lá, o jogo guarda o que não é
	// ingrediente, e somar o produto daria aviso falso.
	pinho := func(q int) Passo { return Passo{Acao: "coletar", Alvo: ptrStr("pinheiro"), Quantidade: ptrInt(q)} }
	doCofre := []Passo{barras(10), cobre(11)}
	if a := conferirCarga("parar", nil, map[string]int{"minerio_cobre": 20}, doCofre); strings.Contains(a, "pode parar antes") {
		t.Errorf("ingrediente do cofre: %q", a)
	}
	r := ConferirSequencia(Plano{Passos: []Passo{pinho(30), barras(28), pinho(5)}, Repetir: 1}, Partida{
		XP: map[Pericia]int{}, Cofre: map[string]int{"minerio_cobre": 200}, Capacidade: 60,
		Instintos: Instintos{MochilaCheia: "parar"},
	})
	if len(r) != 0 {
		t.Errorf("barras do cofre entre duas coletas: %+v", r)
	}

	// Em cadeia: barras feitas só com o cofre não contam, então gastá-las depois não libera espaço.
	// Só o pinho coletado libera: 10 - 4 + 2 = 8, e mais 13 passam de 20.
	espadas := Passo{Acao: "fabricar", Item: ptrStr("espada_cobre"), Quantidade: ptrInt(2)}
	cadeia := []Passo{barras(10), pinho(10), espadas, cobre(13)}
	if a := conferirCarga("parar", nil, map[string]int{"minerio_cobre": 20}, cadeia); !strings.Contains(a, "pode parar antes de juntar 13") {
		t.Errorf("cadeia com material do cofre: %q", a)
	}
	cadeia[3] = cobre(12)
	if a := conferirCarga("parar", nil, map[string]int{"minerio_cobre": 20}, cadeia); strings.Contains(a, "pode parar antes") {
		t.Errorf("cadeia que cabe: %q", a)
	}

	// Falta real de material continua avisando.
	if a := conferirCarga("vender", nil, nil, []Passo{cobre(10), barras(10)}); !strings.Contains(a, "Minério de cobre 10/20") {
		t.Errorf("falta de material: %q", a)
	}
}
