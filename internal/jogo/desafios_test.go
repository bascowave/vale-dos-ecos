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

func TestDesafiosComidaRecomendadaERevancheJogadorReal(t *testing.T) {
	// 1. Comida recomendada por faixa/veneno e presença no catálogo.
	if got := DESAFIOS["gosma_mae"].ComidaRecomendada(); !strings.Contains(got, "Lambari") {
		t.Fatalf("gosma_mae comida=%q", got)
	}
	if got := DESAFIOS["rebenta_forno"].ComidaRecomendada(); !strings.Contains(got, "Dourado") {
		t.Fatalf("rebenta_forno comida=%q", got)
	}
	if got := DESAFIOS["fiandeira"].ComidaRecomendada(); !strings.Contains(got, "Poção de vida") {
		t.Fatalf("fiandeira comida=%q", got)
	}
	if got := DESAFIOS["surdo"].ComidaRecomendada(); !strings.Contains(got, "Tucunaré") {
		t.Fatalf("surdo comida=%q", got)
	}
	if got := DESAFIOS["mensageiro"].ComidaRecomendada(); !strings.Contains(got, "Tônico de arnica") {
		t.Fatalf("mensageiro comida=%q", got)
	}
	if got := DESAFIOS["vigia_da_neve"].ComidaRecomendada(); !strings.Contains(got, "Peixe-lua") {
		t.Fatalf("vigia_da_neve comida=%q", got)
	}

	// 2. Simulação com jogador humano real + Fôlego ligado.
	b, err := Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { b.Fechar() })
	m := NewMundo(b, &OpcoesMundo{Agora: 1_800_000_000_000, Sorte: CriarSorteio(42), Folego: true})
	id, ok, err := b.CriarConta("Real", "senha-de-teste")
	if err != nil || !ok {
		t.Fatalf("criar conta: ok=%v err=%v", ok, err)
	}
	p := m.Entrar(id)
	p.Conexoes = 1
	d := DESAFIOS["rebenta_forno"]
	arma, armadura := d.EquipamentoMinimo()
	for k := range p.D.XP {
		p.D.XP[k] = XpDoNivel(d.CombateMinimo())
	}
	p.D.Equipado = map[Slot]string{SlotArma: arma, SlotArmadura: armadura}
	p.D.Mochila = map[string]int{"dourado_assado": 25}
	p.D.Vida = float64(m.VidaMaxima(p))

	// Antes de vencer o capítulo, revanche é recusada.
	if r := m.Desafios.AlternarRevanche(p, d.ID); r.Ok {
		t.Fatal("não deveria liberar revanche antes de concluir o capítulo")
	}

	// Conclui capítulo 2 da vila (índice 1 -> Missao = 2).
	q := m.Contratos.Quadro(p, "vila")
	q.Missao = 2
	q.Etapa = nil
	cat := m.Desafios.CatalogoDesafios()[d.ID].(map[string]any)
	if cat["comida"] != d.ComidaRecomendada() {
		t.Fatalf("catálogo sem comida recomendada: %+v", cat)
	}
	matchRE(t, VerQuadros(m, p), `revanche disponível hoje: Rebenta-Forno`)

	// Marca a revanche no mapa e vai andando até o boss à mão.
	if r := m.Desafios.AlternarRevanche(p, d.ID); !r.Ok {
		t.Fatalf("marcar revanche: %s", r.Erro)
	}
	pt := m.Desafios.Ponto(d)
	m.IrPara(p, pt.X, pt.Y+1)
	avancar := func(segundos float64, parar func() bool) {
		for fim := m.Agora + int64(segundos*1000); m.Agora < fim; {
			m.Tick(m.Agora + TICK)
			m.Efeitos = nil
			if parar != nil && parar() {
				break
			}
		}
	}
	avancar(120, func() bool { return len(m.CriaturasEvento) == 1 })
	if len(m.CriaturasEvento) != 1 {
		t.Fatalf("boss deveria surgir ao chegar andando em (%d,%d); jogador em (%d,%d)", pt.X, pt.Y+1, p.X, p.Y)
	}

	ouroAntes, xpAntes := p.D.Ouro, p.D.XP[PericiaCombate]
	boss := m.CriaturasEvento[0]
	m.Mirar(p, boss.ID)
	reclicarEm := int64(0)
	for fim := m.Agora + 180_000; m.Agora < fim && len(m.CriaturasEvento) > 0; {
		m.Tick(m.Agora + TICK)
		m.Efeitos = nil
		if p.RenasceEm != 0 {
			t.Fatal("jogador humano com dourado deveria vencer a revanche")
		}
		if len(m.CriaturasEvento) == 0 {
			break
		}
		boss = m.CriaturasEvento[0]
		if p.D.Vida <= float64(m.VidaMaxima(p))*0.65 && m.Agora >= p.ComerEm && p.D.Mochila["dourado_assado"] > 0 {
			m.Comer(p, "dourado_assado")
		}
		if boss.Aviso != nil {
			a := boss.Aviso
			if cheb(p.X, p.Y, a.X, a.Y) <= a.Raio && m.Agora >= a.Desde+600 && len(p.Rota) == 0 {
				for _, dxy := range [8][2]int{{2, 0}, {-2, 0}, {0, 2}, {0, -2}, {2, 2}, {-2, 2}, {2, -2}, {-2, -2}} {
					nx, ny := p.X+dxy[0], p.Y+dxy[1]
					if cheb(nx, ny, a.X, a.Y) > a.Raio && m.Mapa.Livre(nx, ny) {
						m.IrPara(p, nx, ny)
						reclicarEm = m.Agora + 500
						break
					}
				}
			}
		} else if (p.Foco == nil || p.Foco.ID != boss.ID) && m.Agora >= reclicarEm {
			m.Mirar(p, boss.ID)
		}
	}
	if !m.Desafios.RevancheVencidaHoje(p, d.ID) {
		t.Fatal("revanche deveria constar como vencida hoje")
	}
	if p.D.Ouro <= ouroAntes || p.D.XP[PericiaCombate] <= xpAntes {
		t.Fatalf("faltou recompensa de revanche: ouro %d->%d xp %d->%d", ouroAntes, p.D.Ouro, xpAntes, p.D.XP[PericiaCombate])
	}
	if p.D.Folego == nil || p.D.Folego.Gasto <= 0 {
		t.Fatalf("revanche deveria gastar fôlego: %+v", p.D.Folego)
	}
	matchRE(t, ultimo(p, "premio"), "Revanche contra Rebenta-Forno")

	// Segunda tentativa no mesmo dia deve ser recusada tanto à mão quanto por rotina.
	if r := m.Desafios.AlternarRevanche(p, d.ID); r.Ok {
		t.Fatal("não deveria deixar marcar revanche já vencida hoje")
	}
	if r := m.Desafios.Comecar(p, d); r.Ok {
		t.Fatal("não deveria iniciar segunda revanche no mesmo dia")
	}
	matchRE(t, VerQuadros(m, p), `revanche de Rebenta-Forno: vencida hoje`)

	// No dia seguinte, libera automaticamente e o Eco vence pela rotina.
	m.Agora += DIA
	p.D.Vida = float64(m.VidaMaxima(p))
	p.D.Mochila["dourado_assado"] = 25
	if r := m.IniciarPlano(p, plano([]Passo{{Acao: "desafio", Alvo: ptrStr(d.ID)}}), "agente"); !r.Ok {
		t.Fatalf("rotina revanche dia seguinte: %s", r.Erro)
	}
	avancar(240, func() bool { return p.D.Plano == nil })
	matchRE(t, ultimo(p, "plano"), "concluído")
	if !m.Desafios.RevancheVencidaHoje(p, d.ID) {
		t.Fatal("revanche do dia seguinte deveria ficar marcada como vencida")
	}

	// 3. Distribuição real de 200 sorteios por faixa: ~12% equipamento, nenhum item acima do nível do boss.
	for _, idBoss := range []string{"gosma_mae", "rebenta_forno", "primeiro_turno", "vigia_da_neve"} {
		db := DESAFIOS[idBoss]
		equip := 0
		for i := 0; i < 200; i++ {
			item, qtd := m.Desafios.sortearSaqueRevanche(db, 1)
			if item == "" || qtd <= 0 {
				t.Fatalf("%s sorteio vazio: %q x%d", idBoss, item, qtd)
			}
			it := ITENS[item]
			if it.Tipo == "equipamento" {
				equip++
				if it.Nivel > db.Nivel {
					t.Fatalf("%s sorteou equipamento acima do nível: %s (nv %d > %d)", idBoss, item, it.Nivel, db.Nivel)
				}
			}
		}
		if equip < 10 || equip > 45 {
			t.Fatalf("%s taxa de equipamento fora do esperado (~24/200): %d/200", idBoss, equip)
		}
		t.Logf("drop %-15s nv=%2d -> equipamento=%2d/200 (%.1f%%)", idBoss, db.Nivel, equip, float64(equip)/2)
	}
}

func TestRevancheSaqueProporcionalSemPisoEmFolegoBaixo(t *testing.T) {
	b, err := Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { b.Fechar() })
	m := NewMundo(b, &OpcoesMundo{Agora: 1_800_000_000_000, Sorte: CriarSorteio(99), Folego: true})
	d := DESAFIOS["vigia_da_neve"]

	const n = 2000
	somaCheio, somaMinimo, zerosMinimo := 0, 0, 0
	for i := 0; i < n; i++ {
		_, q1 := m.Desafios.sortearSaqueRevanche(d, 1.0)
		somaCheio += q1
		_, q01 := m.Desafios.sortearSaqueRevanche(d, RENDE_MINIMO)
		somaMinimo += q01
		if q01 == 0 {
			zerosMinimo++
		}
	}
	if zerosMinimo == 0 {
		t.Fatal("a 10% de fôlego, sortearSaqueRevanche não deveria impor piso mínimo de 1 item")
	}
	razao := float64(somaMinimo) / float64(somaCheio)
	if razao < 0.06 || razao > 0.14 {
		t.Fatalf("saque a 10%% fora da proporção esperada (~0.10): cheio=%d minimo=%d razao=%.3f zeros=%d", somaCheio, somaMinimo, razao, zerosMinimo)
	}
}
