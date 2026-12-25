package jogo

import (
	"encoding/json"
	"strings"
	"testing"
)

func comFolego(t *testing.T) *ambiente {
	a := novoMundo(t)
	a.mundo.Folego = true
	return a
}

// noFolego põe a conta do dia num ponto conhecido.
func noFolego(a *ambiente, p *Jogador, gasto, descanso int64) *Folego {
	f := a.mundo.folego(p)
	f.Gasto, f.Descanso = gasto, descanso
	return f
}

func TestFolegoFaixas(t *testing.T) {
	for _, c := range []struct {
		gasto int64
		rende float64
		resta int64
	}{{0, 1, 6 * horaMs}, {FOLEGO_CHEIO - 1, 1, 1}, {FOLEGO_CHEIO, 0.5, 4 * horaMs}, {FOLEGO_METADE - 1, 0.5, 1}, {FOLEGO_METADE, 0.1, 0}, {20 * horaMs, 0.1, 0}} {
		f := Folego{Gasto: c.gasto}
		if f.rende() != c.rende || f.resta() != c.resta {
			t.Errorf("gasto %d: rende %v resta %d", c.gasto, f.rende(), f.resta())
		}
	}
}

func TestFolegoViraODiaEGuardaDescanso(t *testing.T) {
	for _, c := range []struct{ gasto, descanso, dias, quer int64 }{
		{2 * horaMs, 0, 1, 4 * horaMs},
		{9 * horaMs, 0, 1, 0},
		{9 * horaMs, 3 * horaMs, 1, 3 * horaMs},
		{6 * horaMs, 0, 2, 6 * horaMs},
		{0, 0, 30, DESCANSO_MAX},
	} {
		f := Folego{Dia: 1000, Gasto: c.gasto, Descanso: c.descanso, Chefes: 2}
		if !f.virar(1000+c.dias*ecoDiaMs) || f.Descanso != c.quer || f.Gasto != 0 || f.Chefes != 0 {
			t.Errorf("%+v virou %+v", c, f)
		}
		if f.virar(f.Dia) || f.virar(f.Dia-ecoDiaMs) {
			t.Error("o mesmo dia, ou um relógio que voltou, não pode renovar")
		}
	}
	// A virada é a dos quadros: 6 h UTC, 3 h em Brasília.
	a := comFolego(t)
	p := a.jogador("Virada")
	noFolego(a, p, 9*horaMs, 0)
	m := a.mundo
	fim := InicioDoDia(m.Agora) + ecoDiaMs
	m.Agora = fim - 1
	exigir(t, m.folego(p).Gasto == 9*horaMs, "renovou cedo")
	m.Agora = fim
	exigir(t, m.folego(p).Gasto == 0, "não renovou")
	exigir(t, strings.Contains(ultimo(p, "folego"), "Um novo dia"), ultimo(p, "folego"))
	exigir(t, m.Contratos.RenovaEm() == ecoDiaMs, "o fôlego e os quadros viram em horas diferentes")
}

func TestFolegoDesligadoEMoradoresNaoMudamNada(t *testing.T) {
	a := novoMundo(t)
	p := a.jogador("Antigo")
	exigir(t, a.mundo.folego(p) == nil && p.D.Folego == nil && LinhaDoFolego(a.mundo, p) == "", "desligado não conta")
	a.mundo.respirar(p, 1000)
	exigir(t, a.mundo.rendimento(p) == Rendimento{1, 1})
	exigir(t, !strings.Contains(Observar(a.mundo, p)+Guia(a.mundo, p, "geral")+Guia(a.mundo, p, "planos"), "ôlego"), "desligado, o agente não ouve falar dele")
	b, _ := json.Marshal(DadosObservar(a.mundo, p, 0))
	exigir(t, !strings.Contains(string(b), "folego"), "saída mudou")
	a.mundo.Folego = true
	a.mundo.Moradores[p.D.ID] = true
	exigir(t, a.mundo.folego(p) == nil, "morador não tem fôlego")
}

func TestFolegoSoGastaTrabalhando(t *testing.T) {
	a := comFolego(t)
	m := a.mundo
	p := a.jogador("Minerador")
	p.Conexoes = 1 // parado e sem ninguém, ele sairia do mundo
	f := m.folego(p)
	a.avancar(5)
	exigir(t, f.Gasto == 0, "parado gastou", f.Gasto)
	r := m.IniciarPlano(p, plano([]Passo{{Acao: "coletar", Alvo: ptrStr("pinheiro"), Quantidade: ptrInt(5)}}), "rotina")
	exigir(t, r.Ok, r.Erro)
	x, y := p.X, p.Y
	andou, contou := false, int64(0)
	a.avancar(300, func() bool {
		if f.Gasto == 0 && cheb(p.X, p.Y, x, y) > 3 {
			andou = true
		}
		if e := p.D.Plano; e != nil {
			contou = e.Tempos[AtividadeColetando] + e.Tempos[AtividadeLutando]
		}
		return p.D.Plano == nil
	})
	exigir(t, andou, "deveria ter andado sem gastar")
	exigir(t, contou > 0 && p.D.Plano == nil, "não coletou")
	exigir(t, f.Gasto >= contou && f.Gasto <= contou+2*TICK, "gasto", f.Gasto, "coletando", contou)
}

func TestFolegoGastoAvisaEConsomeDescanso(t *testing.T) {
	a := comFolego(t)
	p := a.jogador("Aviso")
	f := noFolego(a, p, FOLEGO_CHEIO-500, horaMs)
	p.Progresso = &Progresso{Tipo: "coletar"}
	exigir(t, a.mundo.rendimento(p) == Rendimento{1.5, 1}, "o descanso só vale para experiência")
	a.mundo.respirar(p, 400)
	exigir(t, f.Descanso == horaMs-400 && ultimo(p, "folego") == "")
	a.mundo.respirar(p, 400)
	matchRE(t, ultimo(p, "folego"), "rendem 50%")
	exigir(t, a.mundo.rendimento(p) == Rendimento{0.5, 0.5})
	antes := f.Descanso
	a.mundo.respirar(p, 400)
	exigir(t, f.Descanso == antes, "sem horas cheias o descanso fica guardado")
	f.Gasto = FOLEGO_METADE - 1
	a.mundo.respirar(p, 400)
	matchRE(t, ultimo(p, "folego"), "rendem 10%")
}

func TestFolegoParcialNaMedia(t *testing.T) {
	m := comFolego(t).mundo
	for _, c := range []struct{ v, r float64 }{{5, 0.1}, {3, 0.5}, {7, 1.5}} {
		s := 0
		for i := 0; i < 20000; i++ {
			s += m.parcial(c.v, c.r)
		}
		if media := float64(s) / 20000; media < c.v*c.r*0.95 || media > c.v*c.r*1.05 {
			t.Errorf("%v×%v deu média %v", c.v, c.r, media)
		}
	}
}

func TestFolegoColetaRendeMenosEPlanoContaItens(t *testing.T) {
	a := comFolego(t)
	m := a.mundo
	p := a.jogador("Lenhador")
	noFolego(a, p, FOLEGO_CHEIO, 0)
	xp := p.D.XP[PericiaCorte]
	coletas := 0
	tinha := false
	r := m.IniciarPlano(p, plano([]Passo{{Acao: "coletar", Alvo: ptrStr("pinheiro"), Quantidade: ptrInt(20)}}), "rotina")
	exigir(t, r.Ok, r.Erro)
	a.avancar(1500, func() bool {
		tem := p.Progresso != nil
		if tinha && !tem {
			coletas++
		}
		tinha = tem
		return p.D.Plano == nil
	})
	exigir(t, p.D.Plano == nil, "não terminou")
	item := RECURSOS["pinheiro"].Item
	exigir(t, p.D.Mochila[item]+p.D.Cofre[item] == 20, "itens", p.D.Mochila[item])
	exigir(t, coletas >= 28 && coletas <= 60, "coletas", coletas)
	ganho, cheio := p.D.XP[PericiaCorte]-xp, coletas*RECURSOS["pinheiro"].XP
	exigir(t, float64(ganho) > 0.4*float64(cheio) && float64(ganho) < 0.6*float64(cheio), "xp", ganho, "de", cheio)
}

// abates mata n vezes a mesma criatura com o golpe todo do jogador.
func abates(a *ambiente, p *Jogador, tipo string, n int) (xp int, ouro int64, itens int) {
	var c *CriaturaViva
	for _, x := range a.mundo.Criaturas {
		if x.Tipo == tipo {
			c = x
			break
		}
	}
	p.D.Alforjes = len(PRECO_ALFORJES)
	xp0, ouro0 := p.D.XP[PericiaCombate], p.D.Ouro
	for i := 0; i < n; i++ {
		p.D.Mochila = map[string]int{}
		p.D.Chao = nil
		c.Danos = map[int64]float64{p.D.ID: c.VidaMax}
		a.mundo.abater(c)
		itens += Contar(p.D.Mochila)
	}
	return p.D.XP[PericiaCombate] - xp0, p.D.Ouro - ouro0, itens
}

func TestFolegoCacaReduzTudoMasOAbateConta(t *testing.T) {
	a := comFolego(t)
	p := a.jogador("Cacador")
	const n = 1500
	noFolego(a, p, 0, 0)
	xp, ouro, itens := abates(a, p, "rato", n)
	noFolego(a, p, FOLEGO_METADE, 0)
	antes := a.mundo.TomarBalanco(p).Abates["rato"]
	xp2, ouro2, itens2 := abates(a, p, "rato", n)
	exigir(t, antes == n && a.mundo.TomarBalanco(p).Abates["rato"] == n, "abates não contaram")
	for _, c := range []struct {
		nome         string
		cheio, tenta float64
	}{{"xp", float64(xp), float64(xp2)}, {"ouro", float64(ouro), float64(ouro2)}, {"itens", float64(itens), float64(itens2)}} {
		if r := c.tenta / c.cheio; r < 0.06 || r > 0.14 {
			t.Errorf("%s: %v de %v (%.3f)", c.nome, c.tenta, c.cheio, r)
		}
	}
	noFolego(a, p, 0, horaMs)
	xp3, ouro3, _ := abates(a, p, "rato", n)
	exigir(t, float64(xp3) > 1.45*float64(xp) && float64(xp3) < 1.55*float64(xp), "descanso", xp3, xp)
	exigir(t, float64(ouro3) < 1.1*float64(ouro), "o descanso não pode dar ouro")
}

func TestFolegoDuasVitoriasInteirasContraChefe(t *testing.T) {
	a := comFolego(t)
	p := a.jogador("Heroi")
	f := noFolego(a, p, FOLEGO_METADE, 0)
	def := CRIATURAS["guardiao"]
	exigir(t, def.Chefe, "guardiao deveria ser chefe")
	for i := 0; i < CHEFES_INTEIROS; i++ {
		xp, ouro, _ := abates(a, p, "guardiao", 1)
		exigir(t, xp == def.XP && ouro >= int64(def.Ouro[0]), "vitória inteira", xp, ouro)
	}
	exigir(t, f.Chefes == 2, f.Chefes)
	xp, _, _ := abates(a, p, "guardiao", 1)
	exigir(t, xp <= def.XP/10+1, "a terceira segue o fôlego", xp)
	// Quem só encostou no chefe não usa a vitória inteira.
	q := a.jogador("Carona")
	noFolego(a, q, FOLEGO_METADE, 0)
	exigir(t, a.mundo.rendimentoNoChefe(q, 0.01).XP == RENDE_MINIMO)
}

func TestFolegoFabricarNaoPerdeAPeca(t *testing.T) {
	a := comFolego(t)
	p := a.jogador("Ferreiro")
	noFolego(a, p, FOLEGO_METADE, 0)
	p.D.Mochila = map[string]int{}
	for k, n := range RECEITAS["barra_cobre"].Ingredientes {
		p.D.Cofre[k] = n * 10
	}
	r := a.mundo.IniciarPlano(p, plano([]Passo{{Acao: "fabricar", Item: ptrStr("barra_cobre"), Quantidade: ptrInt(10)}}), "rotina")
	exigir(t, r.Ok, r.Erro)
	a.avancar(300, func() bool { return p.D.Plano == nil })
	exigir(t, p.D.Mochila["barra_cobre"] == 10, p.D.Mochila)
	exigir(t, p.D.XP[PericiaOficio] < 10*RECEITAS["barra_cobre"].XP/2, "xp", p.D.XP[PericiaOficio])
}

func TestFolegoPararGuardaTudoEEncerra(t *testing.T) {
	a := comFolego(t)
	p := a.jogador("Cuidadoso")
	noFolego(a, p, FOLEGO_CHEIO-10_000, 0)
	pl := plano([]Passo{{Acao: "coletar", Alvo: ptrStr("pinheiro"), Quantidade: ptrInt(500)}}, 0)
	pl.SemFolego = "parar"
	r := a.mundo.IniciarPlano(p, pl, "agente")
	exigir(t, r.Ok, r.Erro)
	a.avancar(400, func() bool { return p.D.Plano == nil })
	exigir(t, p.D.Plano == nil, "deveria ter parado")
	matchRE(t, ultimo(p, "plano_concluido"), "horas cheias.*cofre")
	item := RECURSOS["pinheiro"].Item
	exigir(t, p.D.Mochila[item] == 0 && p.D.Cofre[item] > 0, p.D.Mochila, p.D.Cofre)
	exigir(t, ValidarSemFolego("parar") == nil && ValidarSemFolego("outro") != nil)
}

func TestFolegoContratosMissoesEventosInteiros(t *testing.T) {
	a := comFolego(t)
	p := a.jogador("Premiado")
	noFolego(a, p, FOLEGO_METADE, 0)
	xp, ouro := p.D.XP[PericiaCombate], p.D.Ouro
	if err := a.mundo.Premios.Criar("teste:1", p.D.ID, PremioEvento{Nome: "Teste", XP: 500, Ouro: 70}); err != nil {
		t.Fatal(err)
	}
	a.mundo.Premios.Pagar(p)
	exigir(t, p.D.XP[PericiaCombate]-xp == 500 && p.D.Ouro-ouro == 70, "prêmio reduzido")
}

func TestFolegoFicaGravadoEFichaAntigaComecaCheia(t *testing.T) {
	a := comFolego(t)
	p := a.jogador("Gravado")
	noFolego(a, p, 3*horaMs, 2*horaMs).Chefes = 1
	b, err := json.Marshal(p.D)
	if err != nil {
		t.Fatal(err)
	}
	var d DadosPersonagem
	if err := json.Unmarshal(b, &d); err != nil {
		t.Fatal(err)
	}
	exigir(t, d.Folego != nil && *d.Folego == *p.D.Folego, d.Folego)
	p.D.Folego = nil // ficha de antes do fôlego
	exigir(t, DadosFolego(a.mundo, p).Resta == 360 && DadosFolego(a.mundo, p).Descanso == 0)
	matchRE(t, Observar(a.mundo, p), "Fôlego: 6 h com rendimento cheio. Renova às 3 h de Brasília")
	exigir(t, strings.Contains(Guia(a.mundo, p, "geral"), "Fôlego:") && strings.Contains(Guia(a.mundo, p, "planos"), "sem_folego"))
}
