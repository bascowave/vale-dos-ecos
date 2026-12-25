package jogo

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

// comoNoRelato é o personagem do relato de QA: mochila de 140, combate 23, mineração 15, coleta 6.
func comoNoRelato(w *ambiente, nome string) *Jogador {
	p := w.jogador(nome)
	p.Conexoes = 1 // sem isso, sai do mundo quando o plano acaba
	p.D.Alforjes = 4
	p.D.XP[PericiaCombate] = XpDoNivel(23)
	p.D.XP[PericiaMineracao] = XpDoNivel(15)
	p.D.XP[PericiaColeta] = XpDoNivel(6)
	p.D.XP[PericiaOficio] = XpDoNivel(10)
	p.D.Vida = float64(w.mundo.VidaMaxima(p))
	p.D.Mochila = map[string]int{}
	p.D.Cofre = map[string]int{}
	return p
}

func rodar(t *testing.T, w *ambiente, p *Jogador, segundos float64, pl Plano) []Conferido {
	t.Helper()
	_, erros, _, conf := w.mundo.ConferirPlano(p, pl)
	if len(erros) > 0 {
		t.Fatal(erros)
	}
	if r := w.mundo.IniciarPlano(p, pl, "agente"); !r.Ok {
		t.Fatal(r.Erro)
	}
	teto := maxInt(w.mundo.Capacidade(p), Contar(p.D.Mochila))
	w.avancar(segundos, func() bool {
		if n := Contar(p.D.Mochila); n > teto || Contar(p.D.Cofre) > ESPACOS_COFRE {
			t.Fatalf("passou do teto: mochila %d, cofre %d", n, Contar(p.D.Cofre))
		}
		return p.D.Plano == nil
	})
	if p.D.Plano != nil {
		t.Fatalf("o plano não terminou: %+v", p.D.Plano)
	}
	return conf
}

func fimDe(p *Jogador) string {
	for i := len(p.Eventos) - 1; i >= 0; i-- {
		if s := p.Eventos[i]; s.Tipo == "plano_concluido" || s.Tipo == "plano_falhou" {
			return s.Tipo + ": " + s.Texto
		}
	}
	return ""
}

func TestRetirarQuantidadeExplicita(t *testing.T) {
	casos := []struct {
		nome                string
		comida, cofre, pede int
		naMochila, passos   int
		fim                 string
		tipo                TipoAviso
	}{
		{"cabe exato", 27, 565, 113, 113, 2, "plano_concluido", ""},
		{"falta uma vaga", 27, 565, 114, 113, 1, "113 de 114", AvisoInterrompe},
		{"mochila cheia", 140, 565, 5, 0, 1, "a mochila está cheia", AvisoInterrompe},
		{"cofre com menos", 0, 40, 41, 40, 1, "40 de 41.*tudo o que há no cofre", AvisoInterrompe},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			w := novoMundo(t)
			p := comoNoRelato(w, "Retira")
			p.D.Mochila["pao"] = c.comida
			p.D.Cofre["minerio_ferro"] = c.cofre
			// O segundo passo mostra se o plano seguiu com a premissa errada.
			conf := rodar(t, w, p, 60, plano([]Passo{
				{Acao: "retirar", Item: ptrStr("minerio_ferro"), Quantidade: ptrInt(c.pede)},
				{Acao: "largar", Item: ptrStr("minerio_ferro"), Quantidade: ptrInt(1)},
			}))
			matchRE(t, fimDe(p), c.fim)
			largou := 0
			if c.passos == 2 {
				largou = 1
			}
			if p.D.Mochila["minerio_ferro"] != c.naMochila-largou || p.D.Cofre["minerio_ferro"] != c.cofre-c.naMochila {
				t.Error("itens:", p.D.Mochila, p.D.Cofre)
			}
			if c.tipo == "" && len(conf) != 0 || c.tipo != "" && !temTipoAviso(conf, c.tipo) {
				t.Errorf("conferência: %+v", conf)
			}
		})
	}
}

func TestRetirarSemQuantidadeEUma(t *testing.T) {
	w := novoMundo(t)
	p := comoNoRelato(w, "Uma")
	p.D.Cofre["minerio_ferro"] = 9
	rodar(t, w, p, 60, plano([]Passo{{Acao: "retirar", Item: ptrStr("minerio_ferro")}}))
	if p.D.Mochila["minerio_ferro"] != 1 || !strings.HasPrefix(fimDe(p), "plano_concluido") {
		t.Error(p.D.Mochila, fimDe(p))
	}
}

func TestRetirarParcialNaoFabrica(t *testing.T) {
	w := novoMundo(t)
	p := comoNoRelato(w, "Dependente")
	p.D.Mochila["pao"] = 137
	p.D.Cofre["minerio_ferro"], p.D.Cofre["madeira_pinho"] = 10, 10
	rodar(t, w, p, 60, plano([]Passo{
		{Acao: "retirar", Item: ptrStr("minerio_ferro"), Quantidade: ptrInt(4)},
		{Acao: "fabricar", Item: ptrStr("barra_ferro"), Quantidade: ptrInt(2)},
	}))
	matchRE(t, fimDe(p), "Passo 1 falhou.*3 de 4")
	if p.D.Mochila["barra_ferro"] != 0 {
		t.Error("fabricou:", p.D.Mochila)
	}
}

func TestDepositarQuantidadeExplicita(t *testing.T) {
	casos := []struct {
		nome       string
		livre, foi int
		fim        string
		avisa      bool
	}{
		{"cabe exato", 55, 55, "plano_concluido: Plano concluído.$", false},
		{"falta uma vaga", 54, 54, "plano_falhou.*54 de 55.*Ficam 1 na mochila", true},
		{"relato", 47, 47, "plano_falhou.*47 de 55.*Ficam 8 na mochila", true},
		{"cofre cheio", 0, 0, "plano_falhou.*0 de 55.*Ficam 55 na mochila", true},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			w := novoMundo(t)
			p := comoNoRelato(w, "Deposita")
			p.D.Mochila["pao"], p.D.Mochila["erva_sol"] = 27, 55
			p.D.Cofre["minerio_ferro"] = ESPACOS_COFRE - c.livre
			conf := rodar(t, w, p, 60, plano([]Passo{{Acao: "depositar", Item: ptrStr("erva_sol"), Quantidade: ptrInt(55)}}))
			matchRE(t, fimDe(p), c.fim)
			if p.D.Cofre["erva_sol"] != c.foi || p.D.Mochila["erva_sol"] != 55-c.foi || p.D.Mochila["pao"] != 27 {
				t.Error("itens:", p.D.Mochila, p.D.Cofre)
			}
			if temTipoAviso(conf, AvisoInterrompe) != c.avisa || !w.mundo.Mapa.Seguro(p.X, p.Y) {
				t.Errorf("conferência: %+v", conf)
			}
		})
	}
}

// Coletar, voltar e depositar é o plano do relato: a conta só fecha seguindo os passos.
func TestDepositarDepoisDeColetar(t *testing.T) {
	w := novoMundo(t)
	p := comoNoRelato(w, "Herbalista")
	p.D.Mochila["pao"] = 27
	p.D.Cofre["minerio_ferro"], p.D.Cofre["erva_sol"] = 1943, 10
	conf := rodar(t, w, p, 900, plano([]Passo{
		{Acao: "coletar", Alvo: ptrStr("erva_sol"), Quantidade: ptrInt(55)},
		{Acao: "ir", Alvo: ptrStr("vila")},
		{Acao: "depositar", Item: ptrStr("erva_sol"), Quantidade: ptrInt(55)},
	}))
	if len(conf) != 1 || conf[0].Passo != 3 || conf[0].Tipo != AvisoCondicional || !strings.Contains(conf[0].Texto, "47 de 55") {
		t.Errorf("conferência: %+v", conf)
	}
	matchRE(t, fimDe(p), "Passo 3 falhou.*47 de 55.*Ficam 8")
	if p.D.Cofre["erva_sol"] != 57 || p.D.Mochila["erva_sol"] != 8 {
		t.Error(p.D.Mochila, p.D.Cofre)
	}
}

// O depósito automático no meio da coleta já guardou parte: pedir o total depois não é falha.
func TestDepositarOQueSobrouDoDepositoAutomatico(t *testing.T) {
	w := novoMundo(t)
	p := comoNoRelato(w, "Lenhador")
	p.D.Mochila["pao"] = 120
	rodar(t, w, p, 900, plano([]Passo{
		{Acao: "coletar", Alvo: ptrStr("pinheiro"), Quantidade: ptrInt(30)},
		{Acao: "depositar", Item: ptrStr("madeira_pinho"), Quantidade: ptrInt(30)},
	}))
	matchRE(t, fimDe(p), "plano_concluido: Plano concluído.$")
	matchRE(t, ultimo(p, "aviso"), "Depositou 10× .*o passo pedia 30")
	if p.D.Cofre["madeira_pinho"] != 30 {
		t.Error(p.D.Mochila, p.D.Cofre)
	}
}

func TestDepositarTudoDizOQueFicou(t *testing.T) {
	w := novoMundo(t)
	p := comoNoRelato(w, "Tudo")
	p.D.Mochila["pao"], p.D.Mochila["erva_sol"], p.D.Mochila["minerio_ferro"] = 3, 10, 10
	p.D.Cofre["madeira_pinho"] = ESPACOS_COFRE - 12
	conf := rodar(t, w, p, 60, plano([]Passo{{Acao: "depositar"}, {Acao: "esperar", Segundos: ptrInt(1)}}))
	matchRE(t, fimDe(p), "plano_concluido.*Ficou pendente: passo 1.*8× Minério de ferro")
	if !temTipoAviso(conf, AvisoCondicional) || p.D.Mochila["pao"] != 3 || Contar(p.D.Cofre) != ESPACOS_COFRE {
		t.Errorf("%+v %v", conf, p.D.Mochila)
	}

	// Rotina sem fim com o cofre cheio termina sozinha, em segurança e dizendo por quê.
	rodar(t, w, p, 1200, plano([]Passo{{Acao: "coletar", Alvo: ptrStr("pinheiro"), Quantidade: ptrInt(60)}, {Acao: "depositar"}}, 0))
	matchRE(t, fimDe(p), "plano_falhou.*o cofre lotou.*Fez \\d+ de 60")
	if !w.mundo.Mapa.Seguro(p.X, p.Y) {
		t.Error("parou fora da zona segura")
	}
}

// Com o cofre cheio, a sobra de um ingrediente não tem para onde ir: antes, a mochila passava do teto.
func TestFabricarComCofreCheioRespeitaOTeto(t *testing.T) {
	w := novoMundo(t)
	p := comoNoRelato(w, "Ferreiro")
	p.D.Mochila["minerio_ferro"] = 100
	p.D.Cofre["madeira_pinho"] = ESPACOS_COFRE
	rodar(t, w, p, 400, plano([]Passo{{Acao: "fabricar", Item: ptrStr("barra_ferro"), Quantidade: ptrInt(50)}}))
	matchRE(t, fimDe(p), "plano_concluido")
	if p.D.Mochila["barra_ferro"]+p.D.Cofre["barra_ferro"] != 50 || p.D.Cofre["madeira_pinho"]+p.D.Mochila["madeira_pinho"] != ESPACOS_COFRE-50 {
		t.Error(p.D.Mochila, p.D.Cofre)
	}
}

func TestGuardaCampoAberto(t *testing.T) {
	w := novoMundo(t)
	m := w.mundo
	p := comoNoRelato(w, "Cacador")
	com := func(alvo string, n, acima int, regioes ...string) Plano {
		pl := plano([]Passo{{Acao: "cacar", Alvo: ptrStr(alvo), Quantidade: ptrInt(n)}})
		pl.Guarda = &Guarda{Regioes: regioes, AcimaDoNivel: acima, ComidaAlvo: 10, SemComida: "voltar"}
		return pl
	}

	// Toda região que o jogo indica para um alvo é aceita pela guarda, com o mesmo id.
	for _, alvo := range ordemCriaturas {
		for _, r := range m.regioesDe(m.Pontos("cacar", alvo)) {
			serve, tem := m.dentroDa([]string{r}, 40, 23), false
			for _, q := range m.Pontos("cacar", alvo) {
				tem = tem || serve(q)
			}
			if !tem {
				t.Errorf("%s: a guarda recusa %s", alvo, r)
			}
		}
	}

	// Campo aberto não é "qualquer lugar": deixa de fora os lugares e o que passa do limite de nível.
	aberto, prado := m.dentroDa([]string{CampoAberto}, 3, 23), m.dentroDa([]string{"prado"}, 3, 23)
	if l := lugarPorID("prado"); aberto(Ponto{X: l.X, Y: l.Y}) || !prado(Ponto{X: l.X, Y: l.Y}) {
		t.Error("campo aberto engoliu o prado")
	}
	mask, dentro := m.mascara(9), 0
	for y := 0; y < m.Mapa.Lado; y++ {
		for x := 0; x < m.Mapa.Lado; x++ {
			if mask[m.Mapa.I(x, y)] != 0 && m.dentroDa([]string{CampoAberto}, 0, 9)(Ponto{X: x, Y: y}) {
				dentro++
			}
		}
	}
	if dentro > 0 {
		t.Error("campo aberto aceitou", dentro, "casas acima do limite")
	}
	if _, erros, _, _ := m.ConferirPlano(p, plano([]Passo{{Acao: "ir", Alvo: ptrStr(CampoAberto)}})); len(erros) == 0 {
		t.Error("campo aberto virou destino de ir")
	}

	// O limite de nível continua recusando a aranha (nível 9) para quem não o alcança.
	fraco := w.jogador("Fraco")
	if _, erros, _, _ := m.ConferirPlano(fraco, com("aranha", 5, 3, CampoAberto)); !strings.Contains(strings.Join(erros, " "), "só aceita até 4") {
		t.Error("limite de nível:", erros)
	}
	if _, erros, _, _ := m.ConferirPlano(p, com("aranha", 5, 3, "prado")); !strings.Contains(strings.Join(erros, " "), "há em: campo_aberto") {
		t.Error("dica:", erros)
	}

	// E a caçada acontece, só com aranhas de campo aberto.
	antes := p.D.XP[PericiaCombate]
	fora := 0
	pl := com("aranha", 5, 3, "campo aberto")
	if r := m.IniciarPlano(p, pl, "agente"); !r.Ok {
		t.Fatal(r.Erro)
	}
	w.avancar(900, func() bool {
		if p.Foco != nil && !p.Foco.Auto && p.Foco.Tipo == "atacar" {
			if c, ok := m.Entidades[p.Foco.ID].(*CriaturaViva); ok && !aberto(Ponto{X: c.OrigemX, Y: c.OrigemY}) {
				fora++
			}
		}
		return p.D.Plano == nil
	})
	matchRE(t, fimDe(p), "plano_concluido")
	if p.D.XP[PericiaCombate]-antes < 5*CRIATURAS["aranha"].XP || fora > 0 {
		t.Error("xp", p.D.XP[PericiaCombate]-antes, "fora", fora)
	}
}

// Contratos e missões que pedem aranhas precisam andar com a guarda ligada.
func TestGuardaServeAContratoEMissaoDeAranha(t *testing.T) {
	w := novoMundo(t)
	p := comoNoRelato(w, "Contratado")
	p.D.Contratos = []Contrato{contratoTeste(func(c *Contrato) {
		c.Tipo, c.Alvo, c.Quantidade, c.Feito, c.Aceito = TipoCacar, "aranha", 3, 0, true
	})}
	quantos := 0
	for _, l := range Historias {
		for _, ms := range l.Missoes {
			for _, et := range ms.Etapas {
				if et.Tipo != TipoCacar || et.Alvo != "aranha" {
					continue
				}
				quantos++
				pl := plano([]Passo{{Acao: "cacar", Alvo: ptrStr("aranha"), Quantidade: ptrInt(et.Quantidade)}})
				pl.Guarda = &Guarda{Regioes: []string{CampoAberto}, AcimaDoNivel: 3, ComidaAlvo: 10, SemComida: "voltar"}
				if _, erros, _, _ := w.mundo.ConferirPlano(p, pl); len(erros) > 0 {
					t.Error(ms.Nome, erros)
				}
			}
		}
	}
	if quantos != 3 {
		t.Error("missões de aranha:", quantos)
	}
	pl := plano([]Passo{{Acao: "cacar", Alvo: ptrStr("aranha"), Quantidade: ptrInt(3)}})
	pl.Guarda = &Guarda{Regioes: []string{CampoAberto}, AcimaDoNivel: 3, ComidaAlvo: 10, SemComida: "voltar"}
	rodar(t, w, p, 900, pl)
	if p.D.Contratos[0].Feito != 3 {
		t.Errorf("contrato: %+v", p.D.Contratos[0])
	}
}

// ===== previsão =====

func previsaoInicial(t *testing.T, w *ambiente, p *Jogador, pl Plano) Previsao {
	t.Helper()
	if r := w.mundo.IniciarPlano(p, pl, "agente"); !r.Ok {
		t.Fatal(r.Erro)
	}
	return CalcularProgresso(w.mundo, p).PrevisaoPlano
}

// medir roda o plano até o fim e devolve a previsão do começo e os segundos que levou.
func medir(t *testing.T, w *ambiente, p *Jogador, pl Plano) (Previsao, float64) {
	t.Helper()
	v := previsaoInicial(t, w, p, pl)
	if v.Segundos == nil {
		t.Fatal(v.Motivo)
	}
	s := w.avancar(7200, func() bool { return p.D.Plano == nil })
	if !strings.HasPrefix(fimDe(p), "plano_concluido") {
		t.Fatal(fimDe(p))
	}
	return v, s
}

func TestPrevisaoAcompanhaFerramentaENivel(t *testing.T) {
	ferro := func(n int) Plano {
		return plano([]Passo{{Acao: "coletar", Alvo: ptrStr("ferro"), Quantidade: ptrInt(n)}})
	}
	antes := math.MaxInt32
	for _, f := range []string{"", "picareta_tosca", "picareta_ferro"} {
		w := novoMundo(t)
		p := comoNoRelato(w, "Mineiro")
		delete(p.D.Equipado, SlotPicareta)
		if f != "" {
			p.D.Equipado[SlotPicareta] = f
		}
		v, levou := medir(t, w, p, ferro(200))
		t.Logf("%q: previu %s, levou %.0f s", f, DizerPrevisao(v), levou)
		if *v.Segundos >= antes || v.Piso || !strings.Contains(DizerPrevisao(v), "cerca de") {
			t.Errorf("%q: %+v", f, v)
		}
		if r := float64(*v.Segundos) / levou; r < 0.6 || r > 1.1 {
			t.Errorf("%q: previu %d s e levou %.0f", f, *v.Segundos, levou)
		}
		antes = *v.Segundos
	}

	// O relato: 600 minérios com picareta de ferro davam "pelo menos 41 min" e levaram menos de 30.
	w := novoMundo(t)
	p := comoNoRelato(w, "Relato")
	p.D.Equipado[SlotPicareta] = "picareta_ferro"
	if v := previsaoInicial(t, w, p, ferro(600)); *v.Segundos > 30*60 || *v.Segundos < 20*60 || v.Piso {
		t.Errorf("relato: %s", DizerPrevisao(v))
	}
	// Peça gasta rende menos, e equipar outra no caminho muda o passo seguinte.
	nova := *CalcularProgresso(w.mundo, p).PrevisaoPlano.Segundos
	p.D.Desgaste = map[string]float64{"picareta_ferro": 95}
	if g := *CalcularProgresso(w.mundo, p).PrevisaoPlano.Segundos; g <= nova {
		t.Error("desgaste ignorado", g, nova)
	}
	p.D.Desgaste = nil
	p.D.Equipado[SlotPicareta] = "picareta_tosca"
	p.D.Mochila["picareta_ferro"] = 1
	troca := ferro(600)
	troca.Passos = append([]Passo{{Acao: "equipar", Item: ptrStr("picareta_ferro")}}, troca.Passos...)
	if v := previsaoInicial(t, w, p, troca); absInt(*v.Segundos-nova) > 1 {
		t.Error("equipar no caminho ignorado", *v.Segundos, nova)
	}
}

func TestPrevisaoDeCacaNaoEMinimo(t *testing.T) {
	for _, alvo := range []string{"rato", "gosma", "aranha"} {
		w := novoMundo(t)
		p := comoNoRelato(w, "Forte")
		v, levou := medir(t, w, p, plano([]Passo{{Acao: "cacar", Alvo: ptrStr(alvo), Quantidade: ptrInt(20)}}))
		t.Logf("%s: previu %s, levou %.0f s", alvo, DizerPrevisao(v), levou)
		if r := float64(*v.Segundos) / levou; v.Piso || r < 0.5 || r > 2 {
			t.Errorf("%s: previu %+v (%d s) e levou %.0f", alvo, v, *v.Segundos, levou)
		}
	}
}

// "Pelo menos" só vale se nunca passar do que levou, em qualquer momento do passo.
func TestPrevisaoMinimaCumpre(t *testing.T) {
	w := novoMundo(t)
	p := comoNoRelato(w, "Fornalha")
	p.D.Cofre["minerio_ferro"], p.D.Cofre["madeira_pinho"] = 60, 30
	pl := plano([]Passo{{Acao: "fabricar", Item: ptrStr("barra_ferro"), Quantidade: ptrInt(30)}, {Acao: "depositar"}})
	if r := w.mundo.IniciarPlano(p, pl, "agente"); !r.Ok {
		t.Fatal(r.Erro)
	}
	type nota struct {
		em int64
		s  int
	}
	notas := []nota{}
	w.avancar(400, func() bool {
		if g := CalcularProgresso(w.mundo, p); g != nil && g.PrevisaoPlano.Piso {
			notas = append(notas, nota{w.mundo.Agora, *g.PrevisaoPlano.Segundos})
		}
		return p.D.Plano == nil
	})
	if len(notas) == 0 {
		t.Fatal("nenhum mínimo dado")
	}
	for _, n := range notas {
		if float64(n.s) > float64(w.mundo.Agora-n.em)/1000 {
			t.Fatalf("prometeu pelo menos %d s e faltavam %.2f", n.s, float64(w.mundo.Agora-n.em)/1000)
		}
	}
	if s := duracaoMinima(119) + " " + duracaoMinima(179); s != "119 s 2 min" {
		t.Error(s)
	}

	// Num plano misto, uma parcela estimada tira a garantia da soma.
	misto := plano([]Passo{pl.Passos[0], {Acao: "coletar", Alvo: ptrStr("pinheiro"), Quantidade: ptrInt(5)}, {Acao: "esperar", Segundos: ptrInt(5)}})
	p.D.Cofre["minerio_ferro"], p.D.Cofre["madeira_pinho"] = 60, 30
	v := previsaoInicial(t, w, p, misto)
	if v.Piso || !strings.Contains(DizerPrevisao(v), "não conta a viagem") {
		t.Error(DizerPrevisao(v))
	}
}

func TestPrevisaoContaAPerdaDeFolego(t *testing.T) {
	coleta := plano([]Passo{{Acao: "coletar", Alvo: ptrStr("pinheiro"), Quantidade: ptrInt(100)}})
	prever := func(gasto int64) int {
		a := comFolego(t)
		p := a.jogador("Cansado")
		noFolego(a, p, gasto, 0)
		return *previsaoInicial(t, a, p, coleta).Segundos
	}
	cheio, metade, minimo := prever(0), prever(FOLEGO_CHEIO), prever(FOLEGO_METADE)
	if absInt(metade-2*cheio) > 2 || absInt(minimo-10*cheio) > 10 {
		t.Error("cheio, metade, mínimo:", cheio, metade, minimo)
	}
	// Acabar no meio do passo fica entre os dois: cem segundos cheios e o resto em dobro.
	if meio := prever(FOLEGO_CHEIO - 100_000); absInt(meio-(100+2*(cheio-100))) > 2 {
		t.Error("no meio:", meio, "de", cheio)
	}

	// O ritmo medido recomeça quando o rendimento muda e acompanha o que de fato falta.
	a := comFolego(t)
	p := a.jogador("Medido")
	noFolego(a, p, FOLEGO_CHEIO-60_000, 0)
	pl := plano([]Passo{{Acao: "coletar", Alvo: ptrStr("pinheiro"), Quantidade: ptrInt(300)}})
	if r := a.mundo.IniciarPlano(p, pl, "agente"); !r.Ok {
		t.Fatal(r.Erro)
	}
	a.avancar(3600, func() bool { return p.D.Plano.Feito >= 150 })
	v := CalcularProgresso(a.mundo, p).PrevisaoPlano
	resto := a.avancar(7200, func() bool { return p.D.Plano == nil })
	t.Logf("previu %d, faltavam %.0f", *v.Segundos, resto)
	if r := float64(*v.Segundos) / resto; r < 0.7 || r > 1.3 {
		t.Error(fmt.Sprintf("previu %d s e faltavam %.0f", *v.Segundos, resto))
	}
}
