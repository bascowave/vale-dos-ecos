package jogo

// Porte de test/ranking.test.ts.

import "testing"

func TestRankingClassificar(t *testing.T) {
	ana := Concorrente{ID: 1, Nome: "Ana", XP: map[Pericia]int{PericiaCombate: 100, PericiaCorte: 50}}
	bia := Concorrente{ID: 2, Nome: "Bia", XP: map[Pericia]int{PericiaCombate: 300, PericiaCorte: 10}}
	caio := Concorrente{ID: 3, Nome: "Caio", XP: map[Pericia]int{}}
	todos := []Concorrente{ana, bia, caio}

	t.Run("geral ordena por soma dos níveis", func(t *testing.T) {
		ls := Classificar(todos, "geral")
		if len(ls) != 2 {
			t.Fatalf("esperava 2 pontuados, veio %d: %+v", len(ls), ls)
		}
		if ls[0].Nome != "Ana" || ls[0].Pos != 1 {
			t.Fatalf("primeiro deveria ser Ana: %+v", ls)
		}
		if ls[1].Nome != "Bia" || ls[1].Pos != 2 {
			t.Fatalf("segundo deveria ser Bia: %+v", ls)
		}
	})

	t.Run("lista de perícia ordena pelo nível da perícia", func(t *testing.T) {
		ls := Classificar(todos, string(PericiaCorte))
		if len(ls) != 2 || ls[0].Nome != "Ana" {
			t.Fatalf("corte: %+v", ls)
		}
		if ls[0].Valor != NivelDoXp(50) {
			t.Fatalf("valor: %d", ls[0].Valor)
		}
	})

	t.Run("modo vazio não filtra nada", func(t *testing.T) {
		if ls := Classificar(todos, "geral", Modo("")); len(ls) != 2 {
			t.Fatalf("modo vazio deveria ser como sem modo: %+v", ls)
		}
	})

	t.Run("modo usa só a xp daquele modo", func(t *testing.T) {
		cs := []Concorrente{
			{ID: 1, Nome: "Ana", XP: map[Pericia]int{PericiaCombate: 300}, XpModo: XpPorModo{"r": {PericiaCombate: 10}}},
			{ID: 2, Nome: "Bia", XP: map[Pericia]int{PericiaCombate: 100}, XpModo: XpPorModo{"r": {PericiaCombate: 200}}},
		}
		ls := Classificar(cs, "geral", Modo("r"))
		if len(ls) != 2 || ls[0].Nome != "Bia" {
			t.Fatalf("modo r: %+v", ls)
		}
	})

	t.Run("lista desconhecida devolve vazio", func(t *testing.T) {
		if ls := Classificar(todos, "nao_existe"); len(ls) != 0 {
			t.Fatalf("lista desconhecida: %+v", ls)
		}
		if !contemTexto(LISTAS, "geral") {
			t.Fatal("LISTAS deveria conter geral")
		}
	})

	t.Run("empate desempata por xp e depois por id", func(t *testing.T) {
		a := Concorrente{ID: 10, Nome: "A", XP: map[Pericia]int{PericiaCombate: 100}}
		b := Concorrente{ID: 11, Nome: "B", XP: map[Pericia]int{PericiaCombate: 100}}
		ls := Classificar([]Concorrente{b, a}, string(PericiaCombate))
		if len(ls) != 2 || ls[0].ID != 10 {
			t.Fatalf("empate: %+v", ls)
		}
	})
}

func TestRankingConcorrenteDe(t *testing.T) {
	d := &DadosPersonagem{ID: 7, Nome: "Ana", XP: map[Pericia]int{PericiaCombate: 10}}
	c := ConcorrenteDe(d)
	if c.ID != 7 || c.Nome != "Ana" || c.XP[PericiaCombate] != 10 {
		t.Fatalf("concorrente: %+v", c)
	}
}
