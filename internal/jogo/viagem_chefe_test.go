package jogo

import (
	"slices"
	"testing"
)

func lugarDoTeste(t *testing.T, id string) Lugar {
	t.Helper()
	l := lugarPorID(id)
	if l == nil {
		t.Fatalf("lugar %q não existe", id)
	}
	return *l
}

// A viagem até a Fenda passa ao largo do Guardião de Cinzas, saindo da vila ou da Fundição Velha.
func TestViagemAteAFendaContornaOGuardiao(t *testing.T) {
	for _, origem := range []string{"vila", "fundicao_velha"} {
		for _, semente := range []uint32{1, 7, 99} {
			w := novoMundo(t, semente)
			m := w.mundo
			o, f := lugarDoTeste(t, origem), lugarDoTeste(t, "fenda")
			if origem == "vila" {
				o.X, o.Y = m.Mapa.Nascimento.X, m.Mapa.Nascimento.Y
			}
			g := acharCriatura(m, "guardiao")
			p := w.jogador("Viajante")
			p.D.XP[PericiaCombate] = XpDoNivel(45)
			p.D.Equipado = map[Slot]string{SlotArma: "espada_estelar", SlotArmadura: "cota_estelar"}
			p.D.Mochila = map[string]int{}
			p.D.Vida = float64(m.VidaMaxima(p))
			porEntidade(m, p, o.X, o.Y)

			rota := m.rotaSegura(p, f.X, f.Y, 3, false)
			if rota == nil {
				t.Fatalf("%s, semente %d: sem caminho até a Fenda", origem, semente)
			}
			for _, k := range rota {
				if x, y := k%m.Mapa.Lado, k/m.Mapa.Lado; cheb(x, y, g.OrigemX, g.OrigemY) <= vigia {
					t.Fatalf("%s, semente %d: a rota passa em (%d,%d), na área do Guardião", origem, semente, x, y)
				}
			}

			if r := m.IniciarPlano(p, plano([]Passo{{Acao: "ir", Alvo: ptrStr("fenda")}}), "agente"); !r.Ok {
				t.Fatal(r.Erro)
			}
			chegou, guardiao := false, false
			w.avancar(900, func() bool {
				guardiao = guardiao || p.Agressor == g
				chegou = cheb(p.X, p.Y, f.X, f.Y) <= 3
				return chegou
			})
			if !chegou || guardiao {
				t.Errorf("%s, semente %d: chegou=%v, atacado pelo Guardião=%v, em (%d,%d)", origem, semente, chegou, guardiao, p.X, p.Y)
			}
		}
	}
}

// Contornar só encarece: entre os lugares do vale nenhum caminho some, quem vai ao chefe vai direto,
// e a máscara em cache da guarda não é alterada.
func TestContornarChefeNaoFechaCaminho(t *testing.T) {
	w := novoMundo(t)
	m := w.mundo
	p := w.jogador("Andarilha")
	for _, de := range LUGARES {
		for _, ate := range LUGARES {
			porEntidade(m, p, de.X, de.Y)
			direto := m.Mapa.Caminho(de.X, de.Y, ate.X, ate.Y, 3)
			if viagem := m.rotaSegura(p, ate.X, ate.Y, 3, false); (viagem == nil) != (direto == nil) {
				t.Errorf("%s → %s: direto=%v viagem=%v", de.ID, ate.ID, direto != nil, viagem != nil)
			}
		}
	}

	g := acharCriatura(m, "guardiao")
	porEntidade(m, p, m.Mapa.Nascimento.X, m.Mapa.Nascimento.Y)
	ruinas := lugarDoTeste(t, "ruinas")
	for _, alvo := range [][3]int{{ruinas.X, ruinas.Y, 3}, {g.X, g.Y, 1}} {
		if got, want := m.rotaSegura(p, alvo[0], alvo[1], alvo[2], false), m.Mapa.Caminho(p.X, p.Y, alvo[0], alvo[1], alvo[2]); !slices.Equal(got, want) {
			t.Errorf("quem vai a (%d,%d) deveria seguir direto", alvo[0], alvo[1])
		}
	}

	mask := m.mascara(40) // o Guardião, nível 26, fica fora dela
	antes := slices.Clone(mask)
	fenda := lugarDoTeste(t, "fenda")
	if out := m.contornarChefes(p.X, p.Y, fenda.X, fenda.Y, mask); slices.Equal(out, antes) {
		t.Fatal("esperava a área do Guardião somada à máscara")
	}
	if !slices.Equal(m.mascara(40), antes) {
		t.Fatal("a máscara em cache foi alterada")
	}
}
