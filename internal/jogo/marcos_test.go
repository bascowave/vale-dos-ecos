package jogo

import (
	"math"
	"testing"
)

// marcosNovos são os recursos do meio do caminho e as ferramentas que saem deles.
var marcosNovos = map[string]bool{
	"arvore_aroeira": true, "hulha": true, "cardume_tucunare": true, "arnica": true,
	"machado_aco": true, "picareta_aco": true, "vara_aco": true, "foice_aco": true,
}

// ritmo é a melhor experiência por segundo que uma perícia de coleta alcança num nível, sem viagem.
func ritmo(pericia Pericia, nivel int, comMarcos bool) (float64, string) {
	rapidez := 0.0
	for k, i := range ITENS {
		if PERICIA_DO_SLOT[i.Slot] == pericia && i.Nivel <= nivel && (comMarcos || !marcosNovos[k]) {
			rapidez = math.Max(rapidez, i.Rapidez)
		}
	}
	melhor, qual := 0.0, ""
	for k, r := range RECURSOS {
		if r.Pericia != pericia || r.Nivel > nivel || (!comMarcos && marcosNovos[k]) {
			continue
		}
		bonus := rapidez + math.Min(0.25, float64(nivel-r.Nivel)*0.012)
		if v := float64(r.XP) / (float64(r.Tempo) / 1000 * (1 - bonus)); v > melhor {
			melhor, qual = v, k
		}
	}
	return melhor, qual
}

// Os recursos do meio do caminho são marcos, não atalhos: valem a pena quando se abrem, e o caminho até o 40
// continua do mesmo tamanho.
func TestMarcosNaoEncurtamOCaminho(t *testing.T) {
	horas := func(p Pericia, de, ate int, com bool) float64 {
		s := 0.0
		for n := de; n < ate; n++ {
			v, _ := ritmo(p, n, com)
			s += float64(XpDoNivel(n+1)-XpDoNivel(n)) / v / 3600
		}
		return s
	}
	for k := range RECURSOS {
		if !marcosNovos[k] {
			continue
		}
		r := RECURSOS[k]
		sem, _ := ritmo(r.Pericia, r.Nivel, false)
		com, qual := ritmo(r.Pericia, r.Nivel, true)
		// Os marcos de níveis 14–19 são calibrados contra o caminho 1 → 40 (os recursos Tier 5 Nv 39–40 entram na Entrega 3/3).
		const tetoMarcos = 40
		antes, depois := horas(r.Pericia, 1, tetoMarcos, false), horas(r.Pericia, 1, tetoMarcos, true)
		a, d := horas(r.Pericia, 12, 26, false), horas(r.Pericia, 12, 26, true)
		t.Logf("%s: no %d rende %+.1f%% (melhor: %s); do 12 ao 26, %.1f h → %.1f h; do 1 ao 40, %.1f h → %.1f h (%+.2f%%)",
			k, r.Nivel, (com/sem-1)*100, qual, a, d, antes, depois, (depois/antes-1)*100)
		if qual != k {
			t.Errorf("%s: ao abrir, %s ainda rende mais", k, qual)
		}
		if depois < antes*0.985 {
			t.Errorf("%s encurtou o caminho até o 40 em mais de 1,5%%", k)
		}
	}
}

// Do recurso ao produto, jogado no motor por quem acabou de chegar ao nível de cada coisa.
func TestMarcosDoRecursoAoProduto(t *testing.T) {
	for _, c := range []struct {
		recurso, item, produto string
		guardado               map[string]int
	}{
		{"arvore_aroeira", "madeira_aroeira", "machado_aco", map[string]int{"barra_aco": 2}},
		{"hulha", "hulha", "barra_aco", map[string]int{"minerio_ferro": 4}},
		{"cardume_tucunare", "tucunare", "tucunare_assado", nil},
		{"arnica", "arnica", "tonico", map[string]int{"flor_noturna": 2, "gosma": 2}},
	} {
		w := novoMundo(t)
		p := w.jogador("Marta")
		r, f := RECURSOS[c.recurso], RECEITAS[c.produto]
		p.D.XP[PericiaCombate] = XpDoNivel(20) // os bichos do caminho não são o assunto
		p.D.XP[r.Pericia] = XpDoNivel(r.Nivel)
		p.D.XP[PericiaOficio] = XpDoNivel(f.Nivel)
		p.D.Ouro = 500
		for k, n := range c.guardado {
			p.D.Cofre[k] = n
		}
		antes := p.D.XP[r.Pericia]
		res := w.mundo.IniciarPlano(p, plano([]Passo{
			{Acao: "coletar", Alvo: ptrStr(c.recurso), Quantidade: ptrInt(2)},
			{Acao: "depositar"},
			{Acao: "fabricar", Item: ptrStr(c.produto), Quantidade: ptrInt(1)},
		}), "agente")
		if !res.Ok {
			t.Errorf("%s: plano recusado: %s", c.recurso, res.Erro)
			continue
		}
		w.avancar(600, func() bool { return p.D.Plano == nil })
		matchRE(t, ultimo(p, "plano"), "concluído")
		if p.D.Mochila[c.produto]+p.D.Cofre[c.produto] != 1 {
			t.Errorf("%s: não saiu %s", c.recurso, c.produto)
		}
		if n := p.D.XP[r.Pericia] - antes; n != 2*r.XP {
			t.Errorf("%s: %d de experiência por 2 coletas", c.recurso, n)
		}
	}
}
