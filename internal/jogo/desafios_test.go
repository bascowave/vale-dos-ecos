package jogo

import (
	"slices"
	"strings"
	"testing"
)

// noDesafio deixa o personagem na etapa do desafio, com o mínimo que ele pede.
func noDesafio(w *ambiente, p *Jogador, quadro string, capitulo int) Desafio {
	mi := Historias[quadro].Missoes[capitulo]
	d := DESAFIOS[mi.Etapas[len(mi.Etapas)-1].Alvo]
	for k := range p.D.XP {
		p.D.XP[k] = XpDoNivel(d.CombateMinimo())
	}
	arma, armadura := d.EquipamentoMinimo()
	p.D.Equipado = map[Slot]string{SlotArma: arma, SlotArmadura: armadura}
	p.D.Mochila = map[string]int{"dourado_assado": 20}
	p.D.Vida = float64(w.mundo.VidaMaxima(p))
	p.Conexoes = 1
	q := w.mundo.Contratos.Quadro(p, quadro)
	q.Missao = capitulo
	q.Etapa = &EtapaQuadro{N: len(mi.Etapas) - 1, Regra: REGRA_DESAFIOS}
	return d
}

func porNoDesafio(w *ambiente, p *Jogador, d Desafio) {
	q := w.mundo.Desafios.Ponto(d)
	porEntidade(w.mundo, p, q.X, q.Y+1)
}

func TestDesafiosUmPorCapituloEForaDoJogoComum(t *testing.T) {
	w := novoMundo(t)
	vistos := map[string]bool{}
	for _, id := range QUADROS {
		for n, mi := range Historias[id].Missoes {
			nova := false
			for i, e := range mi.Etapas {
				if nova && !e.Nova {
					t.Errorf("%s: etapa antiga depois de uma nova", mi.Nome)
				}
				nova = nova || e.Nova
				if e.Tipo != TipoDesafio {
					continue
				}
				if i != len(mi.Etapas)-1 || n < 1 || vistos[e.Alvo] {
					t.Errorf("%s: desafio fora do lugar ou repetido", mi.Nome)
				}
				vistos[e.Alvo] = true
			}
			if (n == 1 || n == 2) != nova {
				t.Errorf("%s: etapas novas = %v", mi.Nome, nova)
			}
			// a história fecha com desafio nos quadros que não fecham com um chefe do mapa ou com o recado
			recado := slices.ContainsFunc(mi.Etapas, func(e Etapa) bool { return e.Tipo == TipoDizer })
			if ult := mi.Etapas[len(mi.Etapas)-1]; n == len(Historias[id].Missoes)-1 && ult.Tipo != TipoDesafio && !CRIATURAS[ult.Alvo].Chefe && !recado {
				t.Errorf("%s: a história termina sem luta", mi.Nome)
			}
			if n != 2 {
				continue
			}
			// o material extra do terceiro capítulo pede uma viagem a mais, não um nível que o resto não pedia de longe
			if e := mi.Etapas[len(mi.Etapas)-2]; e.Tipo != TipoEntregar || !e.Nova {
				t.Errorf("%s: faltou o material de outra região", mi.Nome)
			}
		}
	}
	if len(vistos) != len(DESAFIOS) || len(DESAFIOS) != len(ordemDesafios) {
		t.Errorf("%d desafios nas histórias, %d escritos", len(vistos), len(DESAFIOS))
	}
	for _, d := range ordemDesafios {
		if _, ok := CRIATURAS[d.Base]; !ok || lugarPorID(d.Lugar) == nil {
			t.Errorf("%s: base ou lugar não existe", d.ID)
		}
		for _, tabela := range []map[string]Criatura{CRIATURAS, CRIATURAS_EVENTO, CRIATURAS_COVIL} {
			if _, ok := tabela[d.ID]; ok {
				t.Errorf("%s vazou para o jogo comum", d.ID)
			}
		}
		arma, armadura := d.EquipamentoMinimo()
		if arma == "" || armadura == "" || ITENS[arma].Nivel > d.CombateMinimo() || ITENS[armadura].Nivel > d.CombateMinimo() {
			t.Errorf("%s: equipamento impossível: %s, %s", d.ID, arma, armadura)
		}
		q := w.mundo.Desafios.Ponto(d)
		if w.mundo.Mapa.Seguro(q.X, q.Y) || !w.mundo.Mapa.Livre(q.X, q.Y) {
			t.Errorf("%s: ponto ruim %v", d.ID, q)
		}
		if v := d.Valor(); v.XP > XpDoNivel(d.Nivel+1)-XpDoNivel(d.Nivel) || v.XP <= 0 || v.Ouro <= 0 {
			t.Errorf("%s: prêmio %+v", d.ID, v)
		}
	}
}

func TestDesafiosQuemJaTinhaAceitoTerminaComoAntes(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Antiga")
	k := w.mundo.Contratos
	mi := Historias["ladeira"].Missoes[2]
	q := k.Quadro(p, "ladeira")
	q.Missao, q.Etapa = 2, &EtapaQuadro{N: 2} // salvo sem Regra: aceito antes da mudança
	atual, _ := MissaoAtual("ladeira", q)
	if len(atual.Etapas) != 3 || len(mi.Etapas) != 5 {
		t.Fatalf("etapas: %d de %d", len(atual.Etapas), len(mi.Etapas))
	}
	p.D.Cofre["barra_ferro"] = 45
	ouro := p.D.Ouro
	k.Entregar(p, "ladeira")
	if q.Missao != 3 {
		t.Fatalf("o capítulo antigo não fechou: %+v", q.Etapa)
	}
	if p.D.Ouro != ouro+PremioDaMissao(atual).Ouro || PremioDaMissao(atual).Ouro >= PremioDaMissao(mi).Ouro {
		t.Errorf("prêmio antigo: %d", p.D.Ouro-ouro)
	}
	// etapas todas cumpridas antes da mudança também fecham
	q.Missao, q.Etapa = 2, &EtapaQuadro{N: 3}
	if !k.MissaoPronta(p, "ladeira") {
		t.Error("devia estar pronta")
	}
}

func TestDesafiosPelaRotinaAteOPremio(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Rita")
	d := noDesafio(w, p, "moinho", 1)
	r := MontarRota(w.mundo, p, ListarObjetivos(w.mundo, p)[1:2])
	if len(r.Passos) != 2 || r.Passos[0].Acao != "desafio" || r.Passos[1].Acao != "entregar_contratos" {
		t.Fatalf("rota: %+v", r)
	}
	matchRE(t, VerQuadros(w.mundo, p), `Gosma-Mãe \(nível 8\).*"acao":"desafio","alvo":"gosma_mae"`)
	xp := p.D.XP[PericiaCombate]
	if s := w.mundo.IniciarPlano(p, plano(r.Passos), "agente"); !s.Ok {
		t.Fatal(s.Erro)
	}
	w.avancar(900, func() bool { return p.D.Plano == nil })
	matchRE(t, ultimo(p, "plano"), "concluído")
	if q := p.D.Quadros["moinho"]; q.Missao != 2 || q.Etapa != nil {
		t.Errorf("quadro: %+v", q)
	}
	if p.D.XP[PericiaCombate] < xp+d.Valor().XP {
		t.Error("o prêmio do desafio não veio")
	}
	if len(w.mundo.CriaturasEvento) != 0 || p.D.Historia.Missoes != 1 {
		t.Error("sobrou criatura ou faltou contar o capítulo")
	}
}

func TestDesafiosCairOuSeAfastarRecomeca(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Caio")
	d := noDesafio(w, p, "porteira", 1)
	q := p.D.Quadros["porteira"]
	porNoDesafio(w, p, d)
	w.mundo.IniciarPlano(p, plano([]Passo{{Acao: "desafio", Alvo: ptrStr(d.ID)}}), "agente")
	w.avancar(20, func() bool { return len(w.mundo.CriaturasEvento) == 1 })
	c := w.mundo.CriaturasEvento[0]
	c.Vida = 5
	w.mundo.ferir(p, 10_000, d.ID, "dano", c.ID)
	w.avancar(1)
	if q.Etapa.N != len(Historias["porteira"].Missoes[1].Etapas)-1 || len(w.mundo.CriaturasEvento) != 0 {
		t.Error("quem cai não cumpre a etapa")
	}
	if p.D.Plano != nil {
		t.Error("a rotina devia parar na derrota")
	}
	matchRE(t, ultimo(p, "plano_falhou"), "Você caiu")

	// à mão: aparece na chegada, com a vida cheia de novo, e vai embora se a pessoa se afasta
	w.avancar(10, func() bool { return p.RenasceEm == 0 })
	p.D.Vida = float64(w.mundo.VidaMaxima(p))
	porNoDesafio(w, p, d)
	w.avancar(2, func() bool { return len(w.mundo.CriaturasEvento) == 1 })
	if len(w.mundo.CriaturasEvento) != 1 || w.mundo.CriaturasEvento[0].Vida != float64(CRIATURAS_DESAFIO[d.ID].Vida) {
		t.Fatal("devia voltar inteiro")
	}
	porEntidade(w.mundo, p, 80, 84)
	w.avancar(1)
	if len(w.mundo.CriaturasEvento) != 0 {
		t.Error("devia ter ido embora")
	}
	matchRE(t, ultimo(p, "luta"), "se afastou")
}

func TestDesafiosEquipamentoEComida(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Nico")
	d := noDesafio(w, p, "atalaia", 1)
	p.D.Equipado[SlotArma] = "espada_cobre"
	porNoDesafio(w, p, d)
	w.avancar(3)
	if len(w.mundo.CriaturasEvento) != 0 {
		t.Error("não devia aparecer para quem veio mal armado")
	}
	matchRE(t, ultimo(p, "aviso"), "vista arma de nível 11")
	avisos := 0
	for _, e := range p.Eventos {
		if e.Tipo == "aviso" && strings.Contains(e.Texto, "vista arma") {
			avisos++
		}
	}
	if avisos != 1 {
		t.Errorf("avisou %d vezes", avisos)
	}
	r := MontarRota(w.mundo, p, ListarObjetivos(w.mundo, p))
	parou := false
	for _, x := range r.Paradas {
		parou = parou || strings.Contains(x.Motivo, "arma de nível 11")
	}
	if !parou {
		t.Errorf("a rota devia dizer o que falta: %+v", r.Paradas)
	}
	p.D.Equipado[SlotArma] = "espada_lua" // melhor que o mínimo também serve
	p.D.Mochila = map[string]int{}
	w.mundo.IniciarPlano(p, plano([]Passo{{Acao: "desafio", Alvo: ptrStr("Olho-Só")}}), "agente")
	w.avancar(5, func() bool { return p.D.Plano == nil })
	matchRE(t, ultimo(p, "plano_falhou"), "sem comida")
}

func TestDesafiosEmGrupoSoContaParaQuemEstaNaEtapaEFicaDePe(t *testing.T) {
	w := novoMundo(t)
	a, b, forte := w.jogador("Ana"), w.jogador("Bia"), w.jogador("Forte")
	d := noDesafio(w, a, "moinho", 1)
	noDesafio(w, b, "moinho", 1)
	noDesafio(w, forte, "abrigo", 2)
	forte.D.Quadros["abrigo"].Etapa = nil
	w.mundo.Grupos.Convidar(a, "Bia")
	w.mundo.Grupos.Responder(b, true)
	w.mundo.Grupos.Convidar(a, "Forte")
	w.mundo.Grupos.Responder(forte, true)
	for _, p := range []*Jogador{a, b, forte} {
		porNoDesafio(w, p, d)
	}
	w.avancar(2, func() bool { return len(w.mundo.CriaturasEvento) == 1 })
	w.avancar(1)
	if len(w.mundo.CriaturasEvento) != 1 {
		t.Fatalf("o grupo divide um só: %d", len(w.mundo.CriaturasEvento))
	}
	c := w.mundo.CriaturasEvento[0]
	if c.VidaMax <= float64(CRIATURAS_DESAFIO[d.ID].Vida)*1.5 {
		t.Errorf("devia crescer com o grupo: %v", c.VidaMax)
	}
	if w.mundo.podeGolpear(c, forte) || w.mundo.podeSofrer(c, forte) {
		t.Error("quem não está na etapa não luta por ninguém")
	}
	w.mundo.ferir(b, 10_000, d.ID, "dano", c.ID)
	if w.mundo.podeGolpear(c, b) {
		t.Error("quem caiu não volta a esta luta")
	}
	c.Danos[a.D.ID], c.Danos[b.D.ID] = c.VidaMax/2, c.VidaMax/2
	w.mundo.Desafios.AoAbater(c)
	fim := len(Historias["moinho"].Missoes[1].Etapas)
	if a.D.Quadros["moinho"].Etapa.N != fim || b.D.Quadros["moinho"].Etapa.N != fim-1 {
		t.Errorf("etapas: %d e %d", a.D.Quadros["moinho"].Etapa.N, b.D.Quadros["moinho"].Etapa.N)
	}
}

// O material extra da lagoa já pediu Corte 28 num capítulo que não pedia Corte, e segurava a história por dias.
func TestLagoaNaoPedeCorteAlemDoCapituloAnterior(t *testing.T) {
	ms := Historias["salina"].Missoes
	antes, lagoa := ExigenciaDaMissao(ms[1]), ExigenciaDaMissao(ms[2])
	if lagoa[PericiaCorte] > antes[PericiaCorte] {
		t.Errorf("%s pede Corte %d; o capítulo anterior, %d", ms[2].Nome, lagoa[PericiaCorte], antes[PericiaCorte])
	}
}

// Os capítulos dos níveis 14 a 17 entraram antes do que era o quarto: ninguém perde nem repete o que já fez.
func TestCapitulosNovosNaoEmbaralhamOProgresso(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Veterana")
	k := w.mundo.Contratos
	etapa := &EtapaQuadro{N: 1, Regra: REGRA_DESAFIOS}
	antigos := map[string]string{"moinho": "Farinha para longe", "porteira": "Os que subiram", "ladeira": "Galeria do norte"}
	for id, antigo := range antigos {
		fim, novos := len(Historias[id].Missoes), 2
		if id == "ladeira" {
			novos = 0
		}
		if fim != 4+novos || Historias[id].Missoes[fim-1].Nome != antigo {
			t.Fatalf("%s: a ordem dos capítulos mudou", id)
		}
		for _, c := range []struct {
			antes  int
			etapa  *EtapaQuadro
			depois int
		}{{2, etapa, 2}, {3, nil, 3}, {3, etapa, 3 + novos}, {4, nil, 4 + novos}} {
			p.D.Quadros[id] = &Quadro{Missao: c.antes, Etapa: c.etapa}
			for vez := 0; vez < 2; vez++ { // converte uma vez só
				if q := k.Quadro(p, id); q.Missao != c.depois || q.Etapa != c.etapa {
					t.Errorf("%s: do %d foi para %d, esperado %d", id, c.antes, q.Missao, c.depois)
				}
			}
		}
	}
	// o progresso feito já na ordem nova não anda sozinho
	p.D.Quadros["moinho"] = nil
	q := k.Quadro(p, "moinho")
	q.Missao, q.Etapa = 3, etapa
	if clonarQuadros(p.D.Quadros)["moinho"].Ordem != ORDEM_CAPITULOS || k.Quadro(p, "moinho").Missao != 3 {
		t.Error("converteu quem já estava na ordem nova")
	}
}

// Quem vai da vila a um desafio não passa à vista de um chefe.
func TestDesafiosLongeDosChefes(t *testing.T) {
	w := novoMundo(t)
	m := w.mundo
	for _, d := range ordemDesafios {
		q := m.Desafios.Ponto(d)
		rota := m.Mapa.Caminho(m.Mapa.Nascimento.X, m.Mapa.Nascimento.Y, q.X, q.Y, 1)
		if len(rota) == 0 {
			t.Fatalf("%s: não há caminho até (%d,%d)", d.Nome, q.X, q.Y)
		}
		if m.passaPorChefe(rota) {
			t.Errorf("%s em (%d,%d): o caminho passa à vista de um chefe", d.Nome, q.X, q.Y)
		}
		for _, c := range m.chefes {
			if n := cheb(q.X, q.Y, c.OrigemX, c.OrigemY); n <= VISAO_CRIATURA+4 {
				t.Errorf("%s aparece a %d casas de %s", d.Nome, n, CRIATURAS[c.Tipo].Nome)
			}
		}
	}
}
