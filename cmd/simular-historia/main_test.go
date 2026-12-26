package main

import (
	"testing"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func conferir(t *testing.T, s *sim) {
	t.Helper()
	for k, n := range s.p.D.Cofre {
		if n < 0 {
			t.Errorf("%s: %d de %s no cofre", s.pf.nome, n, k)
		}
	}
	if s.p.D.Ouro < 0 {
		t.Errorf("%s: ouro %d", s.pf.nome, s.p.D.Ouro)
	}
	for id, h := range jogo.Historias { // capítulos em ordem, e só os que o jogo deu por concluídos
		feitos, antes := 0, 0.0
		for n := range h.Missoes {
			if d, ok := s.fim[capitulo{id, n}]; ok {
				if feitos != n || d < antes {
					t.Errorf("%s: %s %d fora de ordem", s.pf.nome, id, n+1)
				}
				feitos, antes = feitos+1, d
			}
		}
		if q := s.p.D.Quadros[id]; q.Missao != feitos {
			t.Errorf("%s: %s no capítulo %d, relatório diz %d", s.pf.nome, id, q.Missao, feitos)
		}
	}
}

func TestPerfisSeguemAsRegras(t *testing.T) {
	feitos := map[string]int{}
	for _, pf := range perfis {
		a, b := simular(pf, 1, 1, 0.65), simular(pf, 1, 1, 0.65)
		conferir(t, a)
		if len(a.fim) != len(b.fim) || a.p.D.XP[jogo.PericiaCombate] != b.p.D.XP[jogo.PericiaCombate] {
			t.Errorf("%s: a mesma semente deu resultados diferentes", pf.nome)
		}
		feitos[pf.nome] = len(a.fim)
	}
	if feitos["agente rápido"] <= feitos["humano"] {
		t.Errorf("quem joga 16 vezes mais deveria ir mais longe: %v", feitos)
	}
}

// Da partida de 25/12/2026: 1.020 pinhos em 39 minutos, do nível 7 ao 9 de Corte, em farm contínuo.
func TestTempoDeColetaPertoDaPartidaReal(t *testing.T) {
	s := simular(perfil{"partida", 24 * 60, 1, 0}, 1, 1, 1)
	s.p.D.XP[jogo.PericiaCorte] = jogo.XpDoNivel(8)
	s.p.D.Equipado[jogo.SlotMachado] = "machado_tosco"
	if m := 1020 * s.tempoColeta(jogo.RECURSOS["pinheiro"]) / 60; m < 39*0.8 || m > 39*1.2 {
		t.Errorf("1.020 pinhos em %.0f minutos; na partida foram 39", m)
	}
}
