package jogo

import (
	"strings"
	"testing"
)

// noLimite põe alguém de vida cheia 240 (combate 25) longe da vila, com o limite de fuga em 132 (55%).
func noLimite(t *testing.T, vida float64, mochila map[string]int) (*ambiente, *Jogador) {
	t.Helper()
	w := novoMundo(t)
	p := w.jogador("Basco")
	p.Conexoes = 1
	p.D.XP[PericiaCombate] = XpDoNivel(25)
	porEntidade(w.mundo, p, 34, 60)
	for _, c := range w.mundo.Criaturas {
		c.RenasceEm = w.mundo.Agora + 9_000_000
	}
	p.D.Instintos.CurarAbaixo, p.D.Instintos.FugirAbaixo = 70, 55
	p.D.Mochila, p.D.Equipado[SlotArmadura] = mochila, ""
	exigir(t, w.mundo.VidaMaxima(p) == 240 && !w.mundo.Mapa.Seguro(p.X, p.Y), w.mundo.VidaMaxima(p))
	p.D.Vida = vida
	r := w.mundo.IniciarPlano(p, plano([]Passo{{Acao: "esperar", Segundos: ptrInt(60)}}), "agente")
	exigir(t, r.Ok, r.Erro)
	return w, p
}

// atacado põe um urso (nível 17) mirando a pessoa, sem deixá-lo agir.
func atacado(w *ambiente, p *Jogador) *CriaturaViva {
	for _, c := range w.mundo.Criaturas {
		if c.Tipo == "urso" {
			c.RenasceEm, c.Alvo, c.LivreEm = 0, p, w.mundo.Agora+9_000_000
			porEntidade(w.mundo, c, p.X+1, p.Y)
			p.Agressor = c
			return c
		}
	}
	return nil
}

func TestCuraDeEmergencia(t *testing.T) {
	for _, tc := range []struct {
		nome    string
		vida    float64
		mochila map[string]int
		atacado bool
		recarga int64
		come    string
		foge    bool
	}{
		{"só a forte evita a fuga", 100, map[string]int{"pao": 43, "elixir": 2}, false, 0, "elixir", false},
		{"as duas evitam: a menor", 100, map[string]int{"pocao_vida": 1, "elixir": 2}, false, 0, "pocao_vida", false},
		{"a menor que alcança, não a mais próxima da vida cheia", 100, map[string]int{"dourado_assado": 1, "elixir": 2, "pao": 5}, false, 0, "dourado_assado", false},
		{"nenhuma evita: foge e guarda a escolha de sempre", 60, map[string]int{"pao": 43, "lambari_assado": 4}, false, 0, "lambari_assado", true},
		{"sem comida: foge", 100, map[string]int{}, false, 0, "", true},
		{"em recarga: foge, o limite é do jogador", 100, map[string]int{"elixir": 2}, false, 1400, "", true},
		{"longe do limite e sem inimigo: economiza", 160, map[string]int{"lambari_assado": 5, "elixir": 2}, false, 0, "lambari_assado", false},
		{"na vida do limite, e a menor aguenta os golpes que vêm", 132, map[string]int{"dourado_assado": 1, "elixir": 2}, true, 0, "dourado_assado", false},
		{"a um golpe do limite: não espera cair", 138, map[string]int{"pao": 5, "elixir": 2}, true, 0, "elixir", false},
	} {
		t.Run(tc.nome, func(t *testing.T) {
			w, p := noLimite(t, tc.vida, tc.mochila)
			if tc.atacado {
				atacado(w, p)
			}
			if tc.recarga > 0 {
				p.ComerEm = w.mundo.Agora + tc.recarga
			}
			antes := map[string]int{}
			for k, n := range p.D.Mochila {
				antes[k] = n
			}
			w.avancar(0.05)
			for k, n := range antes {
				quer := n
				if k == tc.come {
					quer--
				}
				exigir(t, p.D.Mochila[k] == quer, k, "ficou com", p.D.Mochila[k], "esperado", quer)
			}
			exigir(t, p.D.Fuga == tc.foge, "fuga", p.D.Fuga, "vida", p.D.Vida)
			if tc.foge {
				matchRE(t, ultimo(p, "fuga"), `^Vida baixa: recuando para a vila\. Vida \d+ de 240, limite 132; `)
			}
		})
	}
}

// O diário diz a vida antes e depois, o item, o limite e a recarga.
func TestDiarioDaCuraEDaFuga(t *testing.T) {
	w, p := noLimite(t, 100, map[string]int{"pao": 1, "elixir": 1})
	w.avancar(0.05)
	exigir(t, strings.Contains(ultimo(p, "cura"), "Elixir do sal, vida 100 → 240 de 240") && strings.Contains(ultimo(p, "cura"), "132"), ultimo(p, "cura"))
	p.D.Vida = 100
	w.avancar(0.05)
	matchRE(t, ultimo(p, "fuga"), `Vida 100 de 240, limite 132; comida em recarga por 2,9\d* s\.|recarga por 3,0 s\.`)

	w, p = noLimite(t, 60, map[string]int{"pao": 1})
	w.avancar(0.05)
	matchRE(t, ultimo(p, "fuga"), `Vida 78 de 240, limite 132; Pão da vila não bastou \(era 60\)\.`)
	w, p = noLimite(t, 60, map[string]int{})
	w.avancar(0.05)
	matchRE(t, ultimo(p, "fuga"), `sem comida nem poção na mochila\.`)
}

// O veneno conta como dano até a próxima mordida, menos para quem come o antídoto.
func TestCuraContaOVeneno(t *testing.T) {
	w, p := noLimite(t, 130, map[string]int{"pao": 5, "pocao_vida": 1})
	item, emergencia := w.mundo.escolherCura(p)
	exigir(t, item == "pocao_vida", "a mais próxima do que falta já é a poção", item, emergencia)
	p.D.Vida = 160
	p.D.Mochila = map[string]int{"dourado_assado": 1, "pocao_vida": 1}
	item, _ = w.mundo.escolherCura(p)
	exigir(t, item == "dourado_assado", item)
	p.Veneno = &VenenoAtivo{Dano: 40, Restam: 5, De: "aranha"}
	item, emergencia = w.mundo.escolherCura(p)
	exigir(t, item == "pocao_vida" && emergencia, item)
}

// Já em fuga ou na vila, a cura forte fica guardada.
func TestCuraForaDePerigoEconomiza(t *testing.T) {
	w, p := noLimite(t, 100, map[string]int{"tucunare_assado": 5, "elixir": 2})
	p.D.Vida = 20
	p.D.Fuga = true
	item, emergencia := w.mundo.escolherCura(p)
	exigir(t, item == "elixir" && !emergencia, item) // faltam 220: a de sempre já era o elixir
	p.D.Vida = 100
	p.D.Mochila = map[string]int{"pao": 5, "elixir": 2}
	p.D.Fuga = false
	_, emergencia = w.mundo.escolherCura(p)
	exigir(t, emergencia, "fora da vila é emergência")
	porEntidade(w.mundo, p, 80, 82)
	_, emergencia = w.mundo.escolherCura(p)
	exigir(t, !emergencia, "na vila não é")
}
