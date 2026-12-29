package jogo

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestContratosCotaDiariaEEscalaFolego(t *testing.T) {
	a := comFolego(t)
	m := a.mundo
	p := a.jogador("Contratante")
	for k := range PERICIAS {
		p.D.XP[Pericia(k)] = XpDoNivel(20)
	}
	// Prepara entregas rápidas de madeira_pinho em dois quadros para controlar exatamente tamanhos e entregas.
	p.D.Cofre["madeira_pinho"] = 2000
	p.D.Contratos = []Contrato{
		{ID: 1, Quadro: "vila", Tamanho: 2, Tipo: TipoEntregar, Alvo: "madeira_pinho", Quantidade: 5, Ouro: 1000, XP: 1000, Pericia: PericiaCorte},
		{ID: 2, Quadro: "vila", Tamanho: 2, Tipo: TipoEntregar, Alvo: "madeira_pinho", Quantidade: 5, Ouro: 1000, XP: 1000, Pericia: PericiaCorte},
		{ID: 3, Quadro: "moinho", Tamanho: 2, Tipo: TipoEntregar, Alvo: "madeira_pinho", Quantidade: 5, Ouro: 1000, XP: 1000, Pericia: PericiaCorte},
		{ID: 4, Quadro: "vila", Tamanho: 0, Tipo: TipoEntregar, Alvo: "madeira_pinho", Quantidade: 5, Ouro: 1000, XP: 1000, Pericia: PericiaCorte},
		{ID: 5, Quadro: "vila", Tamanho: 0, Tipo: TipoEntregar, Alvo: "madeira_pinho", Quantidade: 5, Ouro: 1000, XP: 1000, Pericia: PericiaCorte},
		{ID: 6, Quadro: "vila", Tamanho: 1, Tipo: TipoEntregar, Alvo: "madeira_pinho", Quantidade: 5, Ouro: 1000, XP: 1000, Pericia: PericiaCorte},
		{ID: 7, Quadro: "vila", Tamanho: 0, Tipo: TipoEntregar, Alvo: "madeira_pinho", Quantidade: 5, Ouro: 1000, XP: 1000, Pericia: PericiaCorte},
		{ID: 8, Quadro: "vila", Tamanho: 0, Tipo: TipoEntregar, Alvo: "madeira_pinho", Quantidade: 5, Ouro: 1000, XP: 1000, Pericia: PericiaCorte},
		{ID: 9, Quadro: "vila", Tamanho: 0, Tipo: TipoEntregar, Alvo: "madeira_pinho", Quantidade: 5, Ouro: 1000, XP: 1000, Pericia: PericiaCorte},
	}

	// 1. Descanso (+50% XP) NÃO amplifica prêmio de contrato; rendimento cheio paga 100% exato.
	noFolego(a, p, 0, 2*horaMs)
	exigir(t, m.Contratos.Aceitar(p, 1).Ok, "aceitar grande 1")
	ouro0, xp0 := p.D.Ouro, p.D.XP[PericiaCorte]
	exigir(t, m.Contratos.Entregar(p, "vila") == 1, "entregar grande 1")
	exigir(t, p.D.Ouro-ouro0 == 1000, "ouro cheio", p.D.Ouro-ouro0)
	exigir(t, p.D.XP[PericiaCorte]-xp0 == 1000, "xp cheio sem bônus de descanso", p.D.XP[PericiaCorte]-xp0)
	exigir(t, m.Contratos.Quadro(p, "vila").Confianca == 4, "confiança grande=4")

	// 2. Em 50% de fôlego, ouro e XP vêm pela metade, mas confiança continua 100% (+4).
	noFolego(a, p, FOLEGO_CHEIO, 0)
	exigir(t, m.Contratos.Aceitar(p, 2).Ok, "aceitar grande 2")
	ouro0, xp0 = p.D.Ouro, p.D.XP[PericiaCorte]
	exigir(t, m.Contratos.Entregar(p, "vila") == 1, "entregar grande 2")
	exigir(t, p.D.Ouro-ouro0 == 500, "ouro metade", p.D.Ouro-ouro0)
	exigir(t, p.D.XP[PericiaCorte]-xp0 == 500, "xp metade", p.D.XP[PericiaCorte]-xp0)
	exigir(t, m.Contratos.Quadro(p, "vila").Confianca == 8, "confiança 100% em fôlego baixo")

	// 3. Após 2 grandes concluídos no dia, aceitar um 3º grande falha, e ListarObjetivos marca como bloqueado.
	if r3 := m.Contratos.Aceitar(p, 3); r3.Ok {
		t.Fatal("não deveria deixar aceitar 3º contrato grande no mesmo dia")
	}
	plan := Planejar(m, p)
	exigir(t, plan.ContratosHoje == 2 && plan.ContratosGrandesHoje == 2 && plan.ContratosLimite == CONTRATOS_POR_DIA && plan.ContratosGrandesLimite == CONTRATOS_GRANDES_POR_DIA, plan)
	bloqueouGrande := false
	for _, o := range plan.Objetivos {
		if o.Contrato != nil && *o.Contrato == 3 && o.Estado == "bloqueado" {
			bloqueouGrande = true
		}
	}
	exigir(t, bloqueouGrande, "contrato grande #3 deveria aparecer bloqueado em objetivos")

	// 4. Em 5% de fôlego (pós-10 h), ouro e XP caem para 5% e confiança continua inteira.
	noFolego(a, p, FOLEGO_METADE, 0)
	// Aceita #4, #5, #6 (3 aceitos simultâneos), conclui 3 -> total 5/6 no dia.
	for _, id := range []int64{4, 5, 6} {
		exigir(t, m.Contratos.Aceitar(p, id).Ok, "aceitar", id)
	}
	ouro0, xp0 = p.D.Ouro, p.D.XP[PericiaCorte]
	exigir(t, m.Contratos.Entregar(p, "vila") == 3, "entregar 4,5,6")
	// Com confiança >= 4 (Conhecido, +5% bônus), cada 1000 vira 1050 * 0.05 = 52 ou 53 -> 3 contratos ~ 157-159.
	if ganhoOuro := p.D.Ouro - ouro0; ganhoOuro < 140 || ganhoOuro > 175 {
		t.Fatalf("ouro em 5%% fora do esperado (~157): %d", ganhoOuro)
	}
	if ganhoXP := p.D.XP[PericiaCorte] - xp0; ganhoXP < 140 || ganhoXP > 175 {
		t.Fatalf("xp em 5%% fora do esperado (~157): %d", ganhoXP)
	}

	// 5. Aceita #7 e #8 antes de fechar o 6º; entrega #7 (bate 6/6) -> #8 fica preservado!
	exigir(t, m.Contratos.Aceitar(p, 7).Ok, "aceitar 7")
	exigir(t, m.Contratos.Aceitar(p, 8).Ok, "aceitar 8")
	// Entrega apenas 1 de #7 e #8 no mesmo Entregar: só #7 deve concluir; #8 permanece aceito para amanhã.
	exigir(t, m.Contratos.Entregar(p, "vila") == 1, "entregar 6º contrato")
	feito, _ := m.Contratos.ConcluidosHoje(p)
	exigir(t, feito == CONTRATOS_POR_DIA, "deveria parar exatamente em 6/dia:", feito)
	exigir(t, contratoAceito(p.D.Contratos, 8) != nil, "contrato #8 já aceito deveria ficar preservado")

	// Não deixa aceitar o 9º no mesmo dia.
	if r9 := m.Contratos.Aceitar(p, 9); r9.Ok {
		t.Fatal("não deveria aceitar novo contrato após atingir 6/dia")
	}
	// EntregarParcial no #8 também não pode concluir nem consumir madeira enquanto a cota diária estiver cheia.
	madeiraAntes := p.D.Cofre["madeira_pinho"]
	if levou, comp, errTxt := m.Contratos.EntregarParcial(p, 8); levou != 0 || comp || errTxt == "" {
		t.Fatalf("EntregarParcial não deveria concluir #8 com cota diária esgotada: levou=%d comp=%v err=%q", levou, comp, errTxt)
	}
	exigir(t, p.D.Cofre["madeira_pinho"] == madeiraAntes, "EntregarParcial bloqueado não pode consumir material")

	// 6. Missão única da história continua pagando 100% mesmo em fôlego mínimo (5%).
	qVila := m.Contratos.Quadro(p, "vila")
	mi := Historias["vila"].Missoes[0]
	qVila.Missao = 0
	qVila.Etapa = &EtapaQuadro{N: len(mi.Etapas)} // todas as etapas cumpridas
	ouro0 = p.D.Ouro
	exigir(t, m.Contratos.Entregar(p, "vila") == 1, "missão deveria entregar mesmo com cota de contratos cheia")
	exigir(t, p.D.Ouro-ouro0 == PremioDaMissao(mi).Ouro, "missão única deve pagar 100% mesmo a 5% de fôlego")

	// 7. Após virada do dia (06:00 UTC), a cota zera e o contrato #8 preservado é entregue normalmente.
	m.Agora += DIA
	exigir(t, m.Contratos.Entregar(p, "vila") == 1, "entregar #8 no dia seguinte")
	exigir(t, contratoAceito(p.D.Contratos, 8) == nil, "#8 deveria ter sido concluído no dia seguinte")
	feitoNovo, grandesNovo := m.Contratos.ConcluidosHoje(p)
	exigir(t, feitoNovo == 1 && grandesNovo == 0, feitoNovo, grandesNovo)
}

func TestLoboAlfaTeto3PremiosDiaEConquistas(t *testing.T) {
	// 1. SortearPremio paga cheio nas 3 primeiras vitórias e 0 a partir da 4ª.
	mod := MODELOS[ModeloLoboAlfa]
	for v := 0; v < VITORIAS_INTEIRAS; v++ {
		pr := SortearPremio(mod, DadosSorteioPremio{Nivel: 12, VitoriasHoje: v, Parte: 1, Modo: "h"}, CriarSorteio(uint32(v+1)))
		if pr.XP <= 0 || pr.Ouro <= 0 || pr.Fragmentos <= 0 {
			t.Fatalf("vitória %d deveria pagar prêmio cheio: %+v", v+1, pr)
		}
	}
	pr4 := SortearPremio(mod, DadosSorteioPremio{Nivel: 12, VitoriasHoje: VITORIAS_INTEIRAS, Parte: 1, Modo: "h"}, CriarSorteio(99))
	if pr4.XP != 0 || pr4.Ouro != 0 || pr4.Fragmentos != 0 || len(pr4.Itens) != 0 {
		t.Fatalf("4ª vitória no mesmo dia deveria pagar 0: %+v", pr4)
	}

	// 2. Eventos.terminar: 4 vitórias no mesmo dia -> 3 recompensas gravadas, 4ª sem recompensa mas com pontos e aviso claro.
	b, err := Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { b.Fechar() })
	inicio := InicioDoDia(1_800_000_000_000) + 3_600_000
	m := NewMundo(b, &OpcoesMundo{Agora: inicio, Sorte: CriarSorteio(7), Eventos: true, Folego: true})
	id, ok, err := b.CriarConta("Cacadora", "senha-forte-evento")
	if err != nil || !ok {
		t.Fatalf("criar conta: %v %v", ok, err)
	}
	p := m.Entrar(id)
	p.D.XP[PericiaCombate] = XpDoNivel(12)

	for rodada := 1; rodada <= 4; rodada++ {
		o := &Ocorrencia{
			ID:        "lobo_alfa:teste:" + itoa(rodada),
			Modelo:    ModeloLoboAlfa,
			Estado:    EstadoEventoAtiva,
			Inicio:    m.Agora,
			Semana:    SemanaDe(m.Agora),
			Decorrido: 60_000,
			Inscritos: map[int64]*InscritoEvento{
				p.D.ID: {
					Conta:    p.D.ID,
					Nome:     p.D.Nome,
					Nivel:    12,
					Contado:  true,
					Janelas:  10,
					Dano:     PorModo{"h": 1000, "r": 0, "a": 0},
					Sofrido:  novoPorModo(),
					Objetivo: novoPorModo(),
				},
			},
		}
		m.Eventos.Vivas[o.ID] = o
		_ = b.GravarOcorrencia(LinhaOcorrencia{
			ID: o.ID, Modelo: string(o.Modelo), Categoria: string(mod.Categoria),
			Inicio: o.Inicio, Estado: string(o.Estado), Semana: o.Semana, Dados: "{}", Salvo: m.Agora,
		})
		m.Eventos.terminar(o, EstadoEventoConcluida, "O Lobo Alfa caiu!")
		m.Agora += 60_000
	}
	pendentes, err := b.RecompensasPendentes(p.D.ID)
	if err != nil {
		t.Fatal(err)
	}
	// 3 prêmios de ocorrência (eventuais metas semanais usam origem "semana:...").
	premiosLobo := 0
	for _, r := range pendentes {
		if strings.HasPrefix(r.Origem, "lobo_alfa:teste:") {
			premiosLobo++
		}
	}
	if premiosLobo != VITORIAS_INTEIRAS {
		t.Fatalf("esperava exatamente %d prêmios de Lobo Alfa no dia, obteve %d", VITORIAS_INTEIRAS, premiosLobo)
	}
	evFim := ultimo(p, "evento_fim")
	if !strings.Contains(evFim, "Os 3 prêmios de Lobo Alfa de hoje já foram") {
		t.Fatalf("esperava aviso de cota na 4ª vitória, recebeu: %q", evFim)
	}
	// A 4ª participação ainda soma pontos elegíveis no histórico semanal.
	parts, err := b.ParticipacoesDaSemana(SemanaDe(inicio), &p.D.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(parts) != 4 || parts[3].Pontos <= 0 {
		t.Fatalf("4ª vitória deveria registrar participação e pontos: %+v", parts)
	}

	// 3. ContarOcorrencias em feitos.go: evento limitado a 3/dia e dia alinhado a 06:00 UTC para eventos e masmorras.
	virada := InicioDoDia(1_800_000_000_000) + ecoDiaMs // 06:00 UTC exato
	lista := []ResultadoOcorrencia{}
	// 5 vitórias de Lobo Alfa antes das 06:00 UTC -> contam 3; +2 depois das 06:00 UTC -> total 5.
	for i := 0; i < 5; i++ {
		lista = append(lista, ResultadoOcorrencia{
			Ocorrencia: "ev-d1-" + itoa(i), Conta: 1, Elegivel: true, Venceu: true,
			Modelo: string(ModeloLoboAlfa), Categoria: "minichefe", Em: virada - 60_000 + int64(i*1000),
			Modos: ModosResultadoOcorrencia{H: 100},
		})
	}
	for i := 0; i < 2; i++ {
		lista = append(lista, ResultadoOcorrencia{
			Ocorrencia: "ev-d2-" + itoa(i), Conta: 1, Elegivel: true, Venceu: true,
			Modelo: string(ModeloLoboAlfa), Categoria: "minichefe", Em: virada + 60_000 + int64(i*1000),
			Modos: ModosResultadoOcorrencia{H: 100},
		})
	}
	// 3 masmorras antes das 06:00 UTC (05:59) -> contam 2; +3 depois (06:01) -> contam +2 = 4.
	for i := 0; i < 3; i++ {
		lista = append(lista, ResultadoOcorrencia{
			Ocorrencia: "ms-d1-" + itoa(i), Conta: 1, Elegivel: true, Venceu: true,
			Modelo: MASMORRA_COVIL, Categoria: "masmorra", Em: virada - 60_000 + int64(i*1000),
			Modos: ModosResultadoOcorrencia{H: 100},
		})
		lista = append(lista, ResultadoOcorrencia{
			Ocorrencia: "ms-d2-" + itoa(i), Conta: 1, Elegivel: true, Venceu: true,
			Modelo: MASMORRA_COVIL, Categoria: "masmorra", Em: virada + 60_000 + int64(i*1000),
			Modos: ModosResultadoOcorrencia{H: 100},
		})
	}
	cont := ContarOcorrencias(lista)
	if cont["evento:lobo_alfa"][0] != 5 {
		t.Fatalf("evento:lobo_alfa = %d, esperado 5 (3 dia 1 + 2 dia 2)", cont["evento:lobo_alfa"][0])
	}
	if cont["masmorra:covil_raizes"][0] != 4 {
		t.Fatalf("masmorra:covil_raizes = %d, esperado 4 (2 antes de 06:00 UTC + 2 depois)", cont["masmorra:covil_raizes"][0])
	}
}

func TestRevanchesLimite3DiaEscalaVeteranoEAjudaGrupo(t *testing.T) {
	a := comFolego(t)
	m := a.mundo
	vet := a.jogador("Veterano")
	amigo := a.jogador("Amigo")
	novato := a.jogador("Novato")

	// Libera 4 desafios em 4 quadros diferentes para Veterano (nv 40) e Amigo (nv 14).
	desafiosIDs := []string{"gosma_mae", "rebenta_forno", "orelha_rasgada", "capataz"}
	for _, p := range []*Jogador{vet, amigo} {
		for _, id := range desafiosIDs {
			q, cap, ok := origemDoDesafio(id)
			exigir(t, ok, id)
			m.Contratos.Quadro(p, q).Missao = cap + 1
		}
	}
	vet.D.XP[PericiaCombate] = XpDoNivel(40)
	vet.D.Equipado = map[Slot]string{SlotArma: "espada_estelar", SlotArmadura: "cota_estelar"}
	vet.D.Vida = float64(m.VidaMaxima(vet))

	amigo.D.XP[PericiaCombate] = XpDoNivel(14)
	amigo.D.Equipado = map[Slot]string{SlotArma: "espada_ferro", SlotArmadura: "cota_ferro"}
	amigo.D.Vida = float64(m.VidaMaxima(amigo))

	// 1. Escala de veterano: gosma_mae (nv 8) contra Veterano nv 40 tem vida e força muito maiores que a ficha base.
	d0 := DESAFIOS["gosma_mae"]
	baseVida := float64(CRIATURAS_DESAFIO[d0.ID].Vida)
	exigir(t, m.Desafios.Comecar(vet, d0).Ok, "começar revanche veterano")
	lVet := m.Desafios.lutaDe(vet)
	exigir(t, lVet != nil && lVet.revanche, "luta deveria ser revanche")
	if lVet.c.VidaMax <= baseVida*2.5 {
		t.Fatalf("vida da revanche para veterano nv 40 não escalou: %.0f vs base %.0f", lVet.c.VidaMax, baseVida)
	}
	if forcaVet := m.Desafios.Forca(lVet.c, vet); forcaVet <= 2.0 {
		t.Fatalf("força da revanche para veterano nv 40 não escalou: %.2f", forcaVet)
	}
	// Conclui a 1ª, 2ª e 3ª revanches premiadas no mesmo dia.
	for i := 0; i < REVANCHES_POR_DIA; i++ {
		d := DESAFIOS[desafiosIDs[i]]
		if i > 0 {
			exigir(t, m.Desafios.Comecar(vet, d).Ok, "começar revanche", i+1)
		}
		l := m.Desafios.lutaDe(vet)
		exigir(t, m.Desafios.EhRevanche(l.id, vet), "revanche premiada gasta fôlego")
		l.c.Danos[vet.D.ID] = l.c.VidaMax
		m.Desafios.AoAbater(l.c)
	}
	exigir(t, m.Desafios.RevanchesHoje(vet) == REVANCHES_POR_DIA && m.Desafios.RevanchesRestantes(vet) == 0, "cota 3/3")

	// 2. 4ª revanche solo no mesmo dia é recusada em AlternarRevanche e Comecar.
	d4 := DESAFIOS[desafiosIDs[3]]
	if r := m.Desafios.AlternarRevanche(vet, d4.ID); r.Ok {
		t.Fatal("não deveria deixar marcar 4ª revanche no mesmo dia")
	}
	if r := m.Desafios.Comecar(vet, d4); r.Ok {
		t.Fatal("não deveria deixar iniciar 4ª revanche solo no mesmo dia")
	}

	// 3. Ajuda em grupo numa revanche após 3/dia: entra sem prêmio e sem gastar fôlego.
	exigir(t, m.Grupos.Convidar(amigo, vet.D.Nome).Ok, "convidar")
	exigir(t, m.Grupos.Responder(vet, true).Ok, "aceitar")
	exigir(t, m.Desafios.Comecar(amigo, d4).Ok, "amigo inicia revanche")
	lGrupo := m.Desafios.lutaDe(amigo)
	exigir(t, m.Desafios.EntrarNaLuta(vet, lGrupo.id).Ok, "veterano sem cota pode ajudar amigo na revanche")
	exigir(t, !m.Desafios.EhRevanche(lGrupo.id, vet), "ajuda sem prêmio não deve gastar fôlego")
	exigir(t, m.Desafios.EhRevanche(lGrupo.id, amigo), "amigo com cota deve gastar fôlego")
	ouroVetAntes, xpVetAntes := vet.D.Ouro, vet.D.XP[PericiaCombate]
	ouroAmigoAntes := amigo.D.Ouro
	lGrupo.c.Danos[amigo.D.ID] = lGrupo.c.VidaMax / 2
	lGrupo.c.Danos[vet.D.ID] = lGrupo.c.VidaMax / 2
	m.Desafios.AoAbater(lGrupo.c)
	exigir(t, amigo.D.Ouro > ouroAmigoAntes, "amigo deveria receber prêmio da revanche")
	exigir(t, vet.D.Ouro == ouroVetAntes && vet.D.XP[PericiaCombate] == xpVetAntes, "veterano ajudando não deve receber prêmio")
	matchRE(t, ultimo(vet, "chefe"), "ajudou a vencer")

	// 4. Regra anti-carregamento em etapa de missão preservada (1.0x HP/força e veterano fora da etapa é recusado).
	noDesafio(a, novato, "moinho", 1) // etapa gosma_mae
	exigir(t, m.Grupos.Sair(vet).Ok, "sair grupo")
	exigir(t, m.Grupos.Convidar(novato, vet.D.Nome).Ok, "convidar novato")
	exigir(t, m.Grupos.Responder(vet, true).Ok, "aceitar novato")
	exigir(t, m.Desafios.Comecar(novato, d0).Ok, "novato inicia etapa da missão")
	lMis := m.Desafios.lutaDe(novato)
	exigir(t, !lMis.revanche && lMis.c.VidaMax == baseVida && m.Desafios.Forca(lMis.c, novato) == 1.0, "missão não escala")
	if r := m.Desafios.EntrarNaLuta(vet, lMis.id); r.Ok {
		t.Fatal("veterano que já concluiu o capítulo não pode entrar na etapa de missão de um novato")
	}

	// 5. Após virada do dia, a cota de revanches renova.
	m.Agora += DIA
	exigir(t, m.Desafios.RevanchesHoje(vet) == 0 && m.Desafios.RevanchesRestantes(vet) == REVANCHES_POR_DIA, "cota deveria renovar")
}

func TestMercadoAntitransferenciaRegras(t *testing.T) {
	w := novoMundo(t)
	m := w.mundo
	novato := w.jogador("Novato")
	ana := w.jogador("Ana")
	bia := w.jogador("Bia")
	carlos := w.jogador("Carlos")

	// 1. Soma mínima de níveis 12 (moradores isentos).
	novato.D.Mochila["madeira_pinho"] = 10
	novato.D.Ouro = 500
	if r := m.Mercado.Anunciar(novato, "madeira_pinho", 5, 5); r.Ok {
		t.Fatal("soma 6 não deveria anunciar no mercado")
	}
	if r := m.Mercado.Encomendar(novato, "madeira_pinho", 5, 5); r.Ok {
		t.Fatal("soma 6 não deveria encomendar no mercado")
	}
	m.Moradores[novato.D.ID] = true
	if r := m.Mercado.Anunciar(novato, "madeira_pinho", 1, 5); !r.Ok {
		t.Fatalf("morador deveria ser isento da soma mínima: %s", r.Erro)
	}
	delete(m.Moradores, novato.D.ID)

	liberarMercado(ana, bia, carlos)
	ana.D.Mochila["madeira_pinho"], ana.D.Ouro = 50, 5000
	bia.D.Mochila["madeira_pinho"], bia.D.Ouro = 50, 5000
	carlos.D.Mochila["madeira_pinho"], carlos.D.Ouro = 50, 5000

	// 2. Faixa de preço por valor de referência em todos os itens do catálogo.
	for _, k := range ordemItens {
		minP, maxP := FaixaDePreco(k)
		if minP < 1 || maxP < minP {
			t.Fatalf("FaixaDePreco inválida para %s: [%d, %d]", k, minP, maxP)
		}
	}
	minPinho, maxPinho := FaixaDePreco("madeira_pinho")
	if r := m.Mercado.Anunciar(ana, "madeira_pinho", 1, maxPinho+1); r.Ok {
		t.Fatalf("preço acima da faixa (%d > %d) deveria falhar", maxPinho+1, maxPinho)
	}
	if minPinho > 1 {
		if r := m.Mercado.Encomendar(ana, "madeira_pinho", 1, minPinho-1); r.Ok {
			t.Fatalf("preço abaixo da faixa (%d < %d) deveria falhar", minPinho-1, minPinho)
		}
	}

	// 3. Prioridade estrita de melhor preço em Fechar (lado VENDA).
	// Cancela a oferta de morador para começar livro limpo.
	ofsNov, _ := w.banco.OfertasDe(novato.D.ID)
	for _, o := range ofsNov {
		m.Mercado.Cancelar(novato, o.ID)
	}
	rAna := m.Mercado.Anunciar(ana, "madeira_pinho", 5, 5)
	rBia := m.Mercado.Anunciar(bia, "madeira_pinho", 5, 10)
	exigir(t, rAna.Ok && rBia.Ok, "anúncios de venda")
	idAna := *rAna.Valor.(Fechado).ID
	idBia := *rBia.Valor.(Fechado).ID
	// Carlos tenta comprar a oferta mais cara de Bia (10) pulando a de Ana (5): RECUSADO.
	if r := m.Mercado.Fechar(carlos, idBia, 1); r.Ok || !strings.Contains(r.Erro, "mais barato") {
		t.Fatalf("Fechar venda pulando menor preço deveria falhar: %+v", r)
	}
	// Carlos compra toda a oferta de Ana (5) -> agora Bia (10) é o menor preço e fecha normalmente!
	exigir(t, m.Mercado.Fechar(carlos, idAna, 5).Ok, "fechar menor preço")
	exigir(t, m.Mercado.Fechar(carlos, idBia, 1).Ok, "fechar próximo preço após esgotar o menor")
	exigir(t, m.Mercado.Cancelar(bia, idBia).Ok, "limpar venda restante")

	// 4. Prioridade estrita de melhor preço em Fechar (lado COMPRA).
	rcAna := m.Mercado.Encomendar(ana, "madeira_pinho", 5, 10)
	rcBia := m.Mercado.Encomendar(bia, "madeira_pinho", 5, 5)
	exigir(t, rcAna.Ok && rcBia.Ok, "encomendas de compra")
	idcAna := *rcAna.Valor.(Fechado).ID
	idcBia := *rcBia.Valor.(Fechado).ID
	// Carlos tenta vender para a encomenda mais barata de Bia (5) pulando a de Ana (10): RECUSADO.
	if r := m.Mercado.Fechar(carlos, idcBia, 1); r.Ok || !strings.Contains(r.Erro, "pagando mais") {
		t.Fatalf("Fechar compra pulando maior preço deveria falhar: %+v", r)
	}
	exigir(t, m.Mercado.Fechar(carlos, idcAna, 5).Ok, "vender para maior preço")
	exigir(t, m.Mercado.Fechar(carlos, idcBia, 1).Ok, "vender para próxima encomenda após esgotar a maior")

	// 5. Limite 4 h e limite diário (equipamento 4/4 h e 8/dia; material 300/4 h e 1.000/dia).
	exigir(t, LimiteDeCompra("espada_ferro") == 4 && LimiteDeCompraDiario("espada_ferro") == 8, "limites equip")
	exigir(t, LimiteDeCompra("madeira_pinho") == 300 && LimiteDeCompraDiario("madeira_pinho") == 1000, "limites material")
	m.Agora = InicioDoDia(m.Agora) + horaMs
	// Simula 4 espadas compradas agora e mais 4 depois de 5 h (mesmo dia do jogo): 9ª espada é bloqueada pelo teto diário de 8.
	exigir(t, w.banco.RegistrarNegocio("espada_ferro", 4, 100, carlos.D.ID, m.Agora) == nil, "reg 1")
	exigir(t, m.Mercado.PodeComprar(carlos, "espada_ferro") == 0, "bateu 4/4h")
	m.Agora += 5 * horaMs
	exigir(t, m.Mercado.PodeComprar(carlos, "espada_ferro") == 4, "janela 4h renovou, faltam 4 no dia")
	exigir(t, w.banco.RegistrarNegocio("espada_ferro", 4, 100, carlos.D.ID, m.Agora) == nil, "reg 2")
	m.Agora += 5 * horaMs
	exigir(t, m.Mercado.PodeComprar(carlos, "espada_ferro") == 0, "bateu teto diário de 8/dia mesmo fora da janela de 4h")
	// No dia seguinte (após 06:00 UTC), libera novamente.
	m.Agora = InicioDoDia(m.Agora) + ecoDiaMs + horaMs
	exigir(t, m.Mercado.PodeComprar(carlos, "espada_ferro") == 4, "dia novo renova teto diário")
}

func TestMasmorrasCovilPesadelo50e50EPassoPlanoPiloto(t *testing.T) {
	// 1. Covil Pesadelo distribui ~50% peça de estelita e ~50% (4x barra_estelar + 1.000 ouro).
	b, err := Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { b.Fechar() })
	m := NewMundo(b, &OpcoesMundo{Agora: InicioDoDia(1_800_000_000_000) + horaMs, Sorte: CriarSorteio(123), Masmorras: true, Folego: true})
	id, ok, err := b.CriarConta("Pesadelo", "senha-forte-pesadelo")
	if err != nil || !ok {
		t.Fatalf("criar conta: %v %v", ok, err)
	}
	p := m.Entrar(id)
	p.D.XP[PericiaCombate] = XpDoNivel(38)
	p.D.Equipado = map[Slot]string{SlotArma: "espada_estelar", SlotArmadura: "cota_estelar"}
	p.D.Vida = float64(m.VidaMaxima(p))

	po := m.Masmorra.portaPorID(MASMORRA_COVIL)
	pecas, alt := 0, 0
	const amostras = 200
	for i := 0; i < amostras; i++ {
		delete(m.Masmorra.hoje, p.D.ID)
		m.Masmorra.hoje[p.D.ID] = premiosDoDia{dia: InicioDoDia(m.Agora), n: 0}
		cv := novoCovil(m.Masmorra, po, uint32(100+i))
		cv.Dificuldade = 2 // Pesadelo
		cv.Chefe = &CriaturaViva{VidaMax: 1000}
		cv.Inicio, cv.Fim = m.Agora, m.Agora+60_000
		cv.partes[p] = &PartesCovil{Nome: p.D.Nome, Dano: 1000, modos: map[string]float64{"a": 1000}}
		m.Masmorra.concluir(cv, true)
		txt := cv.partes[p].Premio
		if strings.Contains(txt, "Barra de estelita") && strings.Contains(txt, "1000 de ouro") {
			alt++
		} else if strings.Contains(txt, "estelita") {
			pecas++
		} else {
			t.Fatalf("prêmio inesperado no Covil Pesadelo: %q", txt)
		}
		m.Masmorra.aGravar = nil
	}
	if pecas < 75 || pecas > 125 || pecas+alt != amostras {
		t.Fatalf("distribuição Covil Pesadelo fora de 50/50: pecas=%d alt=%d", pecas, alt)
	}

	// 2. DadosMasmorras em observar: entradas, níveis, prêmios restantes e ZERO telégrafos.
	delete(m.Masmorra.hoje, p.D.ID)
	obs := DadosObservar(m, p, 0)
	if obs.Masmorras == nil || obs.Masmorras.PremiosRestantes != PREMIOS_DE_MASMORRA || len(obs.Masmorras.Entradas) != len(MASMORRAS) {
		t.Fatalf("DadosMasmorras inesperado: %+v", obs.Masmorras)
	}
	rawObs, _ := json.Marshal(obs.Masmorras)
	if strings.Contains(string(rawObs), "aviso") || strings.Contains(string(rawObs), "chao") || strings.Contains(string(rawObs), "escora") {
		t.Fatalf("observar.masmorras não deve vazar telégrafos: %s", string(rawObs))
	}

	// 3. Execução ponta a ponta do passo de plano "masmorra" por agente (piloto companheiro + comida/equipamento reais + 0 fôlego).
	p.D.XP[PericiaCombate] = XpDoNivel(20)
	p.D.Equipado = map[Slot]string{SlotArma: "espada_ferro", SlotArmadura: "cota_ferro"}
	p.D.Mochila = map[string]int{"dourado_assado": 30}
	p.D.Vida = float64(m.VidaMaxima(p))
	p.D.Instintos = InstintosPadrao
	delete(m.Masmorra.hoje, p.D.ID)
	porEntidade(m, p, po.Entrada.X, po.Entrada.Y)

	folegoAntes := m.folego(p).Gasto
	dif := "normal"
	timeSz := 3
	pl := Plano{
		Passos:  []Passo{{Acao: "masmorra", Alvo: ptrStr(MASMORRA_COVIL), Dificuldade: &dif, Time: &timeSz}},
		Repetir: 1,
	}
	r := m.IniciarPlano(p, pl, "agente")
	if !r.Ok {
		t.Fatalf("IniciarPlano masmorra: %s", r.Erro)
	}
	entrouNaSala := false
	for i := 0; i < 6000 && p.D.Plano != nil; i++ {
		m.Tick(m.Agora + TICK)
		m.Efeitos = nil
		if p.SalaID != SalaMundo {
			entrouNaSala = true
		}
	}
	if !entrouNaSala {
		t.Fatal("agente não entrou na sala da masmorra")
	}
	if p.D.Plano != nil {
		t.Fatalf("plano de masmorra não concluiu em 5 min simulados; sala=%d estado=%+v", p.SalaID, p.D.Plano)
	}
	if p.SalaID != SalaMundo {
		t.Fatalf("personagem deveria ter voltado ao vale após concluir a masmorra, sala=%d", p.SalaID)
	}
	matchRE(t, ultimo(p, "plano"), "concluído")
	if m.folego(p).Gasto != folegoAntes {
		t.Fatalf("masmorra não deveria gastar fôlego: antes=%d depois=%d", folegoAntes, m.folego(p).Gasto)
	}
	// Avança 3 s para entregar o prêmio pendente e verifica que usou equipamento/comida reais.
	for i := 0; i < 60; i++ {
		m.Tick(m.Agora + TICK)
	}
	if m.Masmorra.Restam(p.D.ID) != PREMIOS_DE_MASMORRA-1 {
		t.Fatalf("prêmios restantes esperados=%d, obteve=%d", PREMIOS_DE_MASMORRA-1, m.Masmorra.Restam(p.D.ID))
	}
	if p.D.Desgaste["espada_ferro"] <= 0 {
		t.Fatal("piloto de masmorra deveria gastar a arma real do personagem")
	}
}
