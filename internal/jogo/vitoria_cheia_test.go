package jogo

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestVitoriaCheiaValores(t *testing.T) {
	for id, min := range MINUTOS_DA_VITORIA {
		if min < 30 || min > 60 {
			t.Errorf("%s vale %d min; o combinado é de 30 a 60", id, min)
		}
		if _, ok := CRIATURAS[id]; !ok {
			if _, ok = MODELOS[ModeloId(id)]; !ok {
				t.Errorf("%s não existe", id)
			}
		}
		antes := ValorDaVitoria{}
		for n := 1; n <= NIVEL_MAXIMO; n++ {
			v := valorDaVitoria(id, n)
			if v.XP < antes.XP || v.Ouro <= antes.Ouro {
				t.Errorf("%s: nível %d paga menos que o anterior", id, n)
			}
			if n < NIVEL_MAXIMO && v.XP > XpDoNivel(n+1)-XpDoNivel(n) {
				t.Errorf("%s: nível %d ganha mais de um nível", id, n)
			}
			antes = v
		}
	}
	for id, c := range CRIATURAS {
		if c.Chefe && MINUTOS_DA_VITORIA[id] == 0 {
			t.Errorf("chefe %s sem valor", id)
		}
	}
	exigir(t, valorDaVitoria("lobo_alfa", 23) == ValorDaVitoria{39100, 2760}, valorDaVitoria("lobo_alfa", 23))
}

func TestVitoriaCheiaContraChefe(t *testing.T) {
	a := comFolego(t)
	p := a.jogador("Heroi")
	p.D.XP[PericiaCombate] = XpDoNivel(30)
	f := noFolego(a, p, FOLEGO_METADE, 0)
	def := CRIATURAS["guardiao"]
	exigir(t, def.XP < valorDaVitoria("guardiao", 30).XP, "o teste precisa de um prêmio maior que o comum")
	for i := 1; i <= VITORIAS_CHEIAS; i++ {
		v := valorDaVitoria("guardiao", a.mundo.Nivel(p, PericiaCombate))
		xp, ouro, _ := abates(a, p, "guardiao", 1)
		exigir(t, xp == v.XP && ouro == v.Ouro, "vitória", i, xp, ouro, v)
		exigir(t, f.Vitorias == i, f.Vitorias)
	}
	matchRE(t, ultimo(p, "premio"), "última vitória cheia de hoje")
	xp, ouro, _ := abates(a, p, "guardiao", 1)
	exigir(t, xp <= def.XP/10+1 && ouro <= int64(def.Ouro[1])/10+1, "a terceira segue o fôlego", xp, ouro)
	exigir(t, f.Vitorias == VITORIAS_CHEIAS, "a comum não conta")
}

func TestVitoriaCheiaPedeQueATenhaLutado(t *testing.T) {
	a := comFolego(t)
	m := a.mundo
	p, q := a.jogador("Forte"), a.jogador("Carona")
	noFolego(a, p, 0, 0)
	noFolego(a, q, 0, 0)
	var c *CriaturaViva
	for _, x := range m.Criaturas {
		if x.Tipo == "soberano" {
			c = x
		}
	}
	xp := q.D.XP[PericiaCombate]
	c.Danos = map[int64]float64{p.D.ID: 0.97 * c.VidaMax, q.D.ID: 0.03 * c.VidaMax}
	m.abater(c)
	exigir(t, m.folego(p).Vitorias == 1 && m.folego(q).Vitorias == 0, "contagem errada")
	exigir(t, q.D.XP[PericiaCombate]-xp < CRIATURAS["soberano"].XP/10, "carona ganhou demais")
}

func TestVitoriaCheiaNoEvento(t *testing.T) {
	for _, tc := range []struct {
		nome   string
		folego bool
		usadas int
	}{{"cheia", true, 1}, {"sem sobra", true, 2}, {"desligado", false, 0}} {
		w := novoMundoArquivo(t, filepath.Join(t.TempDir(), "vc.db"), 11, 1_800_000_000_000, true)
		m := w.mundo
		m.Folego = tc.folego
		p := w.jogador("Cacadora")
		prepararJogadorEvento(m, p, 23)
		arma, armadura := melhorEquipamento(23)
		p.D.Equipado = map[Slot]string{SlotArma: arma, SlotArmadura: armadura}
		if tc.folego {
			f := m.folego(p)
			f.Gasto, f.Vitorias = FOLEGO_METADE, tc.usadas
		}
		xp, ouro := p.D.XP[PericiaCombate], p.D.Ouro
		var res *ResultadoEvento
		m.Eventos.AddAoTerminar(func(conta int64, r ResultadoEvento) { res = &r })
		// o plano espera a hora marcada, vai até lá e luta
		r := m.IniciarPlano(p, plano([]Passo{{Acao: "evento", Alvo: ptrStr("lobo_alfa"), Segundos: ptrInt(7200)}}), "humano")
		exigir(t, r.Ok, r.Erro)
		w.avancar(3000, func() bool { return res != nil })
		if res == nil || res.Estado != EstadoEventoConcluida || res.Premio == nil {
			t.Fatalf("%s: sem vitória: %+v", tc.nome, res)
		}
		w.avancar(5)
		m.Premios.Pagar(p)
		v := valorDaVitoria("lobo_alfa", 23)
		if tc.nome == "cheia" {
			exigir(t, res.Premio.Cheia && res.Premio.XP == v.XP && res.Premio.Ouro == v.Ouro, *res.Premio)
			exigir(t, m.folego(p).Vitorias == 2, m.folego(p).Vitorias)
			exigir(t, p.D.XP[PericiaCombate]-xp >= v.XP && p.D.Ouro-ouro >= v.Ouro, "não foi pago inteiro")
			matchRE(t, ultimo(p, "evento_fim"), "Vitória cheia: foi a última")
			matchRE(t, LinhaDaVitoria(m, p, "lobo_alfa"), "já foram")
		} else {
			exigir(t, !res.Premio.Cheia && res.Premio.XP == jsRound(2000*0.25) && res.Premio.Ouro <= 140, tc.nome, *res.Premio)
			exigir(t, !strings.Contains(ultimo(p, "evento_fim"), "cheia"))
		}
		_ = w.banco.Fechar()
	}
}

func TestVitoriaCheiaNuncaPagaMenosQueOComum(t *testing.T) {
	pr := PremioEvento{XP: 1800, Ouro: 60}
	pr.encher(ModeloInvasaoPrado, 1)
	exigir(t, pr.XP == 1800 && pr.Ouro == 180 && pr.Cheia, pr)
}
