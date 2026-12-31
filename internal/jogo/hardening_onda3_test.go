package jogo

import (
	"errors"
	"math"
	"path/filepath"
	"strings"
	"testing"
)

// O3-1 (A8): membro parado em grupo não pode burlar FOLEGO=1 recebendo 100% de XP/saque
// sem gastar fôlego sobre os abates de um carregador já em 5%; e grupo/seguir respeitam SalaID.
func TestOnda3CaronaEmGrupoFolegoESalaID(t *testing.T) {
	a := comFolego(t)
	m := a.mundo

	carregador := a.jogador("Carregador")
	carona := a.jogador("Carona")
	parceiro := a.jogador("Parceiro")
	for _, p := range []*Jogador{carregador, carona, parceiro} {
		p.Conexoes = 1
		p.D.XP[PericiaCombate] = XpDoNivel(20)
		p.D.Vida = float64(m.VidaMaxima(p))
		porEntidade(m, p, 80, 80)
	}
	exigir(t, m.Grupos.Convidar(carregador, "Carona").Ok, "convidar carona")
	exigir(t, m.Grupos.Responder(carona, true).Ok, "aceitar carona")
	exigir(t, m.Grupos.Convidar(carregador, "Parceiro").Ok, "convidar parceiro")
	exigir(t, m.Grupos.Responder(parceiro, true).Ok, "aceitar parceiro")

	// Carregador já está exausto (5%); carona está com fôlego cheio + descanso; parceiro também está cheio.
	noFolego(a, carregador, FOLEGO_METADE+horaMs, 0)
	noFolego(a, carona, 0, 2*horaMs)
	noFolego(a, parceiro, 0, 0)

	// Criatura perto do grupo: carregador causa 100% do dano, carona causa 0%, parceiro fora da sala!
	parceiro.SalaID = 77
	c := &CriaturaViva{
		Corpo:   Corpo{ID: "c_a8_1", X: 81, Y: 80},
		Tipo:    "urso",
		Vida:    0,
		VidaMax: 340,
		Danos:   map[int64]float64{carregador.D.ID: 340},
	}

	xpCarregadorAntes := carregador.D.XP[PericiaCombate]
	xpCaronaAntes := carona.D.XP[PericiaCombate]
	xpParceiroAntes := parceiro.D.XP[PericiaCombate]

	m.abater(c)

	ganhoCarregador := carregador.D.XP[PericiaCombate] - xpCarregadorAntes
	ganhoCarona := carona.D.XP[PericiaCombate] - xpCaronaAntes
	ganhoParceiro := parceiro.D.XP[PericiaCombate] - xpParceiroAntes

	// Parceiro em outra sala não pode receber XP nem aparecer em PertoNaSala do mundo aberto.
	exigir(t, ganhoCarregador > 0, "carregador deveria ganhar XP > 0:", ganhoCarregador)
	exigir(t, ganhoParceiro == 0, "membro em outra sala recebeu XP:", ganhoParceiro)
	exigir(t, len(m.Grupos.PertoNaSala(m.Grupos.De(carregador), Ponto{80, 80}, 0)) == 2, "PertoNaSala vazou sala")

	// Carona parado (0 dano) é limitado ao rendimento do combatente (5%, sem bônus de descanso) e gasta fôlego.
	// parcial() arredonda estocasticamente entre floor e ceil (273*0,05 = 13,65 -> 13 ou 14), então validamos o teto exato de 5%.
	xpGrupo := (float64(CRIATURAS["urso"].XP) * 1.4) / 2.0
	tetoExausto := int(math.Ceil(xpGrupo * m.rendimento(carregador).XP))
	exigir(t, ganhoCarregador <= tetoExausto && ganhoCarona <= tetoExausto && ganhoCarona <= ganhoCarregador+1,
		"carona superou o teto exausto do carregador:", ganhoCarona, "carregador:", ganhoCarregador, "teto:", tetoExausto)
	exigir(t, m.folego(carona).Gasto > 0, "carona parado deveria gastar fôlego ao receber XP do grupo")

	// Em co-op real (parceiro na mesma sala causando metade do dano), o parceiro cheio preserva seu próprio rendimento (100%).
	parceiro.SalaID = 0
	c2 := &CriaturaViva{
		Corpo:   Corpo{ID: "c_a8_2", X: 81, Y: 80},
		Tipo:    "urso",
		Vida:    0,
		VidaMax: 340,
		Danos:   map[int64]float64{carregador.D.ID: 170, parceiro.D.ID: 170},
	}
	xpParceiroAntes = parceiro.D.XP[PericiaCombate]
	xpCarregadorAntes = carregador.D.XP[PericiaCombate]
	m.abater(c2)
	exigir(t, parceiro.D.XP[PericiaCombate]-xpParceiroAntes > carregador.D.XP[PericiaCombate]-xpCarregadorAntes,
		"parceiro ativo em co-op deveria manter rendimento cheio acima do carregador exausto")

	// Seguir líder em outra sala não atravessa coordenadas para fora da sala.
	carregador.SalaID = 88
	carona.SalaID = 0
	porEntidade(m, carregador, 95, 95)
	exigir(t, m.IniciarPlano(carona, plano([]Passo{{Acao: "seguir", Alvo: ptrStr("Carregador")}}), "rotina").Ok, "seguir")
	m.Tick(m.Agora + 200)
	exigir(t, len(carona.Rota) == 0 && carona.SalaID == 0, "seguir não deve traçar rota para líder em outra sala")
}

// O3-2 (A9) e O3-3 (A10): Eventos.Sair zera elegibilidade/prêmio mantendo Contado,
// vidaDoChefe é estritamente monotônica ao entrar novato, e partes() exclui 0-contrib e Saiu de n.
func TestOnda3EventosSairEscalaMonotonicaEPartes(t *testing.T) {
	m := MODELOS[ModeloLoboAlfa]
	w := novoMundoArquivo(t, filepath.Join(t.TempDir(), "ev_onda3.db"), 7, 1_800_000_000_000, true)
	t.Cleanup(func() { _ = w.banco.Fechar() })
	ev := w.mundo.Eventos
	o := abrirEvento(w, ModeloLoboAlfa)

	vets := make([]*Jogador, 5)
	for i := range vets {
		p := w.jogador([]string{"VetUm", "VetDois", "VetTres", "VetQuatro", "VetCinco"}[i])
		prepararJogadorEvento(w.mundo, p, 35)
		porEntidade(w.mundo, p, m.X+1+i, m.Y)
		exigir(t, ev.Inscrever(p, o.ID).Ok, "inscrever vet")
		vets[i] = p
	}
	ev.iniciar(o)
	vida5Vets := o.Chefe.VidaMax

	// 5 alts nível 7 entram na luta: vidaDoChefe NUNCA pode diminuir nem cair abaixo de vida5Vets.
	alts := make([]*Jogador, 5)
	for i := range alts {
		p := w.jogador([]string{"AltUm", "AltDois", "AltTres", "AltQuatro", "AltCinco"}[i])
		prepararJogadorEvento(w.mundo, p, 7)
		porEntidade(w.mundo, p, m.X+1+i, m.Y+1)
		exigir(t, ev.Inscrever(p, o.ID).Ok, "inscrever alt")
		ev.contar(o, o.Inscritos[p.D.ID], p)
		alts[i] = p
	}
	exigir(t, o.Chefe.VidaMax >= vida5Vets, "vidaDoChefe encolheu com alts:", o.Chefe.VidaMax, "<", vida5Vets)
	exigir(t, o.Chefe.VidaMax == vida5Vets, "5 alts nv7 não podem alterar o HP acima do teto dos 5 veteranos:", o.Chefe.VidaMax, vida5Vets)

	// Monotonicidade geral para ambos os modelos (1..5 veteranos nv40 + alts nv7): adicionar novato nunca reduz vidaDoChefe.
	for _, mid := range IDS_MODELOS {
		for nv := 1; nv <= ESCALA_MAXIMA; nv++ {
			oc := &Ocorrencia{Modelo: mid, Inscritos: map[int64]*InscritoEvento{}}
			for j := 0; j < nv; j++ {
				oc.Inscritos[int64(j+1)] = &InscritoEvento{Conta: int64(j + 1), Nivel: NIVEL_MAXIMO, Contado: true}
			}
			oc.N = nv
			antes := ev.vidaDoChefe(oc)
			for a := 0; a < 3; a++ {
				id := int64(100 + a)
				oc.Inscritos[id] = &InscritoEvento{Conta: id, Nivel: MODELOS[mid].Minimo, Contado: true}
				oc.N++
				depois := ev.vidaDoChefe(oc)
				exigir(t, depois >= antes, "vidaDoChefe encolheu ao adicionar novato:", mid, nv, a, antes, depois)
				antes = depois
			}
		}
	}

	// 5 veteranos dão dano igual; 5 alts ficam em 0 contribuição; VetCinco sai antes do fim.
	for _, v := range vets {
		ins := o.Inscritos[v.D.ID]
		ins.Dano["h"] = 1000
		ins.Janelas = 3
	}
	exigir(t, ev.Sair(vets[4], o.ID).Ok, "VetCinco sair")
	insSaiu := o.Inscritos[vets[4].D.ID]
	exigir(t, insSaiu.Saiu && insSaiu.Contado, "estado após Sair incorreto:", insSaiu)

	// partes(): alts com 0 contribuição não inflam n; quem saiu fica com parte 0,
	// mas o dano dele continua pareado com o total de contribuintes para não punir quem ficou até o fim.
	pt := ev.partes(o)
	exigir(t, pt[vets[4].D.ID].parte == 0, "quem saiu deveria ter parte 0:", pt[vets[4].D.ID].parte)
	for _, v := range vets[:4] {
		// D total = 5000 (5 contribuintes reais), cada um dos 4 restantes fez 1000 => (1000/5000)*5 = 1.0 (sem inflar por alts vazios nem punir por colegas que saíram!)
		if math.Abs(pt[v.D.ID].parte-1.0) > 1e-6 {
			t.Fatalf("parte inesperada para %s: got %v want 1.0", v.D.Nome, pt[v.D.ID].parte)
		}
	}
	for _, alt := range alts {
		exigir(t, pt[alt.D.ID].parte == 0, "alt parado deveria ter parte 0:", pt[alt.D.ID].parte)
	}

	// Cenário extremo: 5 lutam igual e 4 saem — o único que ficou até o fim mantém parte 1.0 e ganha prêmio/pontos!
	for _, v := range vets[1:4] {
		exigir(t, ev.Sair(v, o.ID).Ok, "sair colega:", v.D.Nome)
	}
	ptSolo := ev.partes(o)
	if math.Abs(ptSolo[vets[0].D.ID].parte-1.0) > 1e-6 {
		t.Fatalf("único restante após 4/5 saírem deveria ter parte 1.0, veio %v", ptSolo[vets[0].D.ID].parte)
	}
	for _, v := range vets[1:] {
		exigir(t, ptSolo[v.D.ID].parte == 0, "quem saiu deveria manter parte 0:", v.D.Nome, ptSolo[v.D.ID].parte)
	}

	// Ao terminar com vitória, os 4 que saíram não ganham pontos nem prêmio; o único que ficou ganha tudo.
	o.Chefe.Vida = 0
	ev.terminar(o, EstadoEventoConcluida, "O Lobo Alfa caiu.")
	resSaiu := ev.recentes[o.ID][vets[4].D.ID]
	resFicou := ev.recentes[o.ID][vets[0].D.ID]
	exigir(t, !resSaiu.Elegivel && resSaiu.Pontos == 0 && resSaiu.Premio == nil, "quem saiu não deve receber pontos/prêmio:", resSaiu)
	exigir(t, resFicou.Elegivel && resFicou.Pontos > 0 && resFicou.Premio != nil, "veterano que ficou até o fim deveria receber pontos/prêmio:", resFicou)
	vitSaiu, err := w.banco.VitoriasDesde(vets[4].D.ID, string(ModeloLoboAlfa), 0)
	exigir(t, err == nil && vitSaiu == 0, "quem saiu não deveria contar vitória:", vitSaiu, err)
	vitFicou, err := w.banco.VitoriasDesde(vets[0].D.ID, string(ModeloLoboAlfa), 0)
	exigir(t, err == nil && vitFicou == 1, "veterano elegível deveria contar vitória:", vitFicou, err)
}

// Regressão pós-review #142: erro transitório de banco ao encerrar evento ou masmorra faz rollback
// e retenta na fila (ev.fechando / mm.aGravar), preservando fail-closed sem perder o prêmio de vez.
func TestOnda3FalhaBancoFimEventoEMasmorraNaoPerdePremio(t *testing.T) {
	// 1. Evento: falha transitória em VitoriasDesde adia o fechamento e entrega o prêmio no retry.
	mDef := MODELOS[ModeloLoboAlfa]
	w := novoMundoArquivo(t, filepath.Join(t.TempDir(), "ev_retry.db"), 11, 1_800_000_000_000, true)
	t.Cleanup(func() { _ = w.banco.Fechar() })
	ev := w.mundo.Eventos
	o := abrirEvento(w, ModeloLoboAlfa)
	p := w.jogador("HeroiEvento")
	prepararJogadorEvento(w.mundo, p, 20)
	porEntidade(w.mundo, p, mDef.X+1, mDef.Y)
	exigir(t, ev.Inscrever(p, o.ID).Ok, "inscrever")
	ev.iniciar(o)
	ins := o.Inscritos[p.D.ID]
	ins.Dano["h"] = 2000
	ins.Janelas = 4
	o.Chefe.Vida = 0

	falharCota := true
	w.banco.mu.Lock()
	w.banco.antesCotaFn = func() error {
		if falharCota {
			return errors.New("falha transitória simulada na consulta de cota")
		}
		return nil
	}
	w.banco.mu.Unlock()

	ev.terminar(o, EstadoEventoConcluida, "O Alfa caiu.")
	exigir(t, len(ev.fechando) == 1, "fechamento deveria permanecer na fila para retentativa após erro de banco")
	if _, ok := w.banco.Recompensa(o.ID, p.D.ID); ok {
		t.Fatal("não deveria gravar recompensa antes da confirmação da cota")
	}
	// Nenhuma participação órfã (sem prêmio) pode ter sido comitada.
	falharCota = false
	vitsAntesRetry, err := w.banco.VitoriasDesde(p.D.ID, string(ModeloLoboAlfa), 0)
	exigir(t, err == nil && vitsAntesRetry == 0, "participação não pode ser comitada sem prêmio durante falha de cota:", vitsAntesRetry, err)

	// Quando o banco volta e ev.Tick() roda, tudo fecha atomicamente e o prêmio é entregue.
	w.mundo.Agora += 500
	ev.Tick()
	exigir(t, len(ev.fechando) == 0, "fila de fechamento deveria drenar após recuperação do banco")
	res := ev.recentes[o.ID][p.D.ID]
	exigir(t, res.Elegivel && res.Premio != nil, "prêmio deveria ter sido concedido no retry:", res)
	if _, ok := w.banco.Recompensa(o.ID, p.D.ID); !ok {
		t.Fatal("recompensa deveria existir no banco após retry do evento")
	}
	vitsDepoisRetry, err := w.banco.VitoriasDesde(p.D.ID, string(ModeloLoboAlfa), 0)
	exigir(t, err == nil && vitsDepoisRetry == 1, "vitória deveria constar no banco após retry:", vitsDepoisRetry, err)

	// 2. Masmorra: falha transitória em MasmorrasVencidasDesde não desperdiça o prêmio nem avisa "já foram".
	s := novoVale(t, 41, 1, 20)
	pm := s.p[0]
	delete(s.m.Masmorra.hoje, pm.D.ID)
	s.entrar(pm)
	cv := s.cv
	cv.Comecar(pm)
	cv.partes[pm].Dano = cv.Chefe.VidaMax
	cv.partes[pm].modos["h"] = cv.Chefe.VidaMax
	cv.Inicio, cv.Fim = s.m.Agora, s.m.Agora+30_000

	falharMasmorra := true
	s.m.Banco.mu.Lock()
	s.m.Banco.antesCotaFn = func() error {
		if falharMasmorra {
			return errors.New("falha transitória simulada na consulta de masmorra")
		}
		return nil
	}
	s.m.Banco.mu.Unlock()

	avisosAntes := len(pm.Eventos)
	s.m.Masmorra.concluir(cv, true)
	for _, av := range pm.Eventos[avisosAntes:] {
		if strings.Contains(av.Texto, "já foram") {
			t.Fatalf("erro transitório de banco não deve acusar cota esgotada: %q", av.Texto)
		}
	}
	// Primeira tentativa no Tick falha -> mantém na fila sem gravar participação sem prêmio.
	s.m.Masmorra.Tick()
	exigir(t, len(s.m.Masmorra.aGravar) == 1, "fim da masmorra deveria permanecer em aGravar após erro de banco")

	// Banco volta -> próximo Tick (após 5 s de backoff) grava participação + recompensa atomicamente.
	falharMasmorra = false
	vitsMasmAntes, err := s.m.Banco.MasmorrasVencidasDesde(pm.D.ID, 0)
	exigir(t, err == nil && vitsMasmAntes == 0, "masmorra não pode ter comitado participação sem prêmio:", vitsMasmAntes, err)
	s.m.Agora += 6_000
	s.m.Masmorra.Tick()
	exigir(t, len(s.m.Masmorra.aGravar) == 0, "aGravar deveria drenar após recuperação do banco")
	exigir(t, cv.partes[pm].Premio != "", "texto do prêmio da masmorra deveria ser preenchido após retry")
	vitsMasmDepois, err := s.m.Banco.MasmorrasVencidasDesde(pm.D.ID, 0)
	exigir(t, err == nil && vitsMasmDepois == 1, "vitória da masmorra deveria constar após retry:", vitsMasmDepois, err)
	pend, err := s.m.Banco.RecompensasPendentes(pm.D.ID)
	exigir(t, err == nil && len(pend) == 1, "prêmio da masmorra deveria estar pendente para entrega:", len(pend), err)
	xpAntes := pm.D.XP[PericiaCombate]
	s.m.Premios.Pagar(pm)
	exigir(t, pm.D.XP[PericiaCombate] > xpAntes, "prêmio da masmorra deveria ser pago após retry")
}

// O3-4 (M1): trocar ferramenta durante a coleta cancela Progresso, impedindo harvest em velocidade
// de ferramenta Tier 4 com zero desgaste.
func TestOnda3TrocarFerramentaCancelaColeta(t *testing.T) {
	a := novoMundo(t)
	m := a.mundo
	p := a.jogador("Lenhador")
	p.Conexoes = 1
	p.D.XP[PericiaCorte] = XpDoNivel(25)
	p.D.Mochila["machado_tosco"] = 1
	p.D.Mochila["machado_aco"] = 1
	exigir(t, m.Equipar(p, "machado_aco").Ok, "equipar machado de aço")

	// Acha um pinheiro vivo no mapa e posiciona o jogador ao lado.
	var alvo *NoRecurso
	for _, r := range m.Recursos {
		if r.Tipo == "pinheiro" && r.Cargas > 0 {
			alvo = r
			break
		}
	}
	exigir(t, alvo != nil, "pinheiro não encontrado")
	porEntidade(m, p, alvo.X, alvo.Y)
	m.Mirar(p, alvo.ID)

	// Avança um tick para iniciar Progresso com machado_aco.
	m.Tick(m.Agora + TICK)
	exigir(t, p.Progresso != nil && p.Progresso.Slot == SlotMachado, "coleta não iniciou com SlotMachado:", p.Progresso)

	// Trocar para machado_tosco no meio da barra cancela Progresso imediatamente.
	exigir(t, m.Equipar(p, "machado_tosco").Ok, "trocar para machado_tosco")
	exigir(t, p.Progresso == nil, "trocar ferramenta deveria cancelar Progresso em andamento")

	// Trocar arma (slot diferente) durante coleta com machado NÃO cancela a coleta.
	p.D.Mochila["espada_treino"] = 1
	m.Tick(m.Agora + TICK)
	exigir(t, p.Progresso != nil && p.Progresso.Slot == SlotMachado, "coleta não reiniciou")
	exigir(t, m.Equipar(p, "espada_treino").Ok, "equipar arma")
	exigir(t, p.Progresso != nil, "trocar slot não relacionado não deveria cancelar coleta")
}

// O3-5 (M7): veneno renova CombateEm a cada tick, impede podeSair e bloqueia entrada em masmorra.
func TestOnda3VenenoBloqueiaSaidaEMasmorra(t *testing.T) {
	s := novoVale(t, 29, 1, 30)
	m := s.m
	p := s.p[0]
	p.Conexoes = 0
	p.D.Vida = 100
	p.CombateEm = 0
	p.Veneno = &VenenoAtivo{Dano: 5, Restam: 3, Em: m.Agora + 100, De: "Serpente"}

	// Enquanto envenenado, podeSair é falso mesmo com CombateEm zerado e sem conexões.
	exigir(t, !m.podeSair(p), "jogador envenenado não pode sair do mundo")

	// Tick de veneno aplica dano e renova CombateEm = t.
	tVen := m.Agora + 100
	m.Tick(tVen)
	exigir(t, p.CombateEm == tVen, "tick de veneno deveria atualizar CombateEm:", p.CombateEm, tVen)
	exigir(t, p.Veneno != nil && p.Veneno.Restam == 2, "veneno deveria continuar ativo")

	// Entrada em masmorra é recusada enquanto envenenado (mesmo com CombateEm antigo).
	p.CombateEm = 0
	mm := m.Masmorra
	exigir(t, mm != nil && len(mm.Portas) > 0, "sem porta de masmorra")
	mm.levar(p, mm.Portas[0].Entrada.X, mm.Portas[0].Entrada.Y)
	r := mm.Entrar(p)
	exigir(t, !r.Ok && strings.Contains(r.Erro, "veneno"), "deveria recusar entrada envenenado:", r)
}

// O3-6 (M8): chefe de mundo (guardiao/soberano) só credita Abates para quem causou >= 4% da vida.
func TestOnda3ChefeMundoExigeDanoMinimoParaAbate(t *testing.T) {
	a := novoMundo(t)
	m := a.mundo
	tanque := a.jogador("Tanque")
	carona := a.jogador("TagUmDano")
	parado := a.jogador("ZeroDano")
	for _, p := range []*Jogador{tanque, carona, parado} {
		p.D.XP[PericiaCombate] = XpDoNivel(35)
		porEntidade(m, p, 80, 80)
	}
	exigir(t, m.Grupos.Convidar(tanque, "TagUmDano").Ok, "convidar carona")
	exigir(t, m.Grupos.Responder(carona, true).Ok, "aceitar carona")
	exigir(t, m.Grupos.Convidar(tanque, "ZeroDano").Ok, "convidar parado")
	exigir(t, m.Grupos.Responder(parado, true).Ok, "aceitar parado")

	c := &CriaturaViva{
		Corpo:   Corpo{ID: "c_guardiao_m8", X: 81, Y: 80},
		Tipo:    "guardiao",
		Vida:    0,
		VidaMax: 1000,
		Danos: map[int64]float64{
			tanque.D.ID: 999, // 99.9% >= 4%
			carona.D.ID: 1,   // 0.1% < 4%
			// parado: 0 dano
		},
	}
	m.abater(c)
	abatesDe := func(p *Jogador) int {
		if p.D.Historia == nil {
			return 0
		}
		return p.D.Historia.Abates["guardiao"]
	}
	exigir(t, abatesDe(tanque) == 1 && tanque.Balanco.Abates["guardiao"] == 1, "tanque deveria receber crédito de abate:", abatesDe(tanque), tanque.Balanco.Abates["guardiao"])
	exigir(t, abatesDe(carona) == 0 && carona.Balanco.Abates["guardiao"] == 0, "1 de dano (< 4%) não deve creditar abate de chefe:", abatesDe(carona), carona.Balanco.Abates["guardiao"])
	exigir(t, abatesDe(parado) == 0 && parado.Balanco.Abates["guardiao"] == 0, "0 de dano em grupo não deve creditar abate de chefe:", abatesDe(parado), parado.Balanco.Abates["guardiao"])
}

// O3-7 (M12 — jogo): sanitização de BiDi/controles em Plano e bloqueio de chaves de protótipo no Grimório.
func TestOnda3SanitizacaoPlanoEGrimorio(t *testing.T) {
	a := novoMundo(t)
	m := a.mundo
	p := a.jogador("Escriba")

	pl, erros, _ := PrepararPlano(Plano{
		Nome:     ptrStr("Plano\u202e\x07Falso"),
		Intencao: ptrStr("Ca\u2066\u200bçar \n javalis"),
		Passos:   []Passo{{Acao: "ir", Alvo: ptrStr("vila")}},
	}, func(Pericia) int { return 10 })
	exigir(t, len(erros) == 0, "PrepararPlano falhou:", erros)
	exigir(t, pl.Nome != nil && !strings.ContainsAny(*pl.Nome, "\u202e\x07") && *pl.Nome == "Plano Falso", "BiDi/controle não removido do nome:", pl.Nome)
	exigir(t, pl.Intencao != nil && !strings.ContainsAny(*pl.Intencao, "\u2066\u200b\n"), "BiDi/controle não removido da intenção:", pl.Intencao)

	for _, chave := range []string{"__proto__", "constructor", "prototype", "toString", "valueOf", "hasOwnProperty", "CONSTRUCTOR"} {
		r := m.SalvarNoGrimorio(p, chave, &pl)
		exigir(t, !r.Ok, "chave reservada deveria ser bloqueada no grimório:", chave)
	}
	rOk := m.SalvarNoGrimorio(p, "Minha\u202eRota", &pl)
	exigir(t, rOk.Ok, "nome comum no grimório deveria salvar:", rOk.Erro)
	_, temLimpo := p.D.Grimorio["MinhaRota"]
	exigir(t, temLimpo, "nome salvo no grimório deveria estar sem caracteres BiDi:", p.D.Grimorio)
}

// O3-8 (M13 — SQLite): equipamento desgastado bloqueado no mercado, teto de preço de itens de loja,
// filtro de ofertas vencidas nas consultas SQL e fail-closed de cotas diárias em erro de banco.
func TestOnda3MercadoDesgasteTetoLojaVencidasEFailClosed(t *testing.T) {
	w := novoMundo(t)
	m := w.mundo
	ana := w.jogador("AnaM13")
	bia := w.jogador("BiaM13")
	liberarMercado(ana, bia)
	ana.D.Ouro, bia.D.Ouro = 5000, 5000

	// 1. FaixaDePreco respeita it.Loja como teto para itens vendidos em loja.
	_, maxPao := FaixaDePreco("pao")
	exigir(t, maxPao == ITENS["pao"].Loja && maxPao == 7, "teto de pao deveria ser 7:", maxPao)
	_, maxEspada := FaixaDePreco("espada_treino")
	exigir(t, maxEspada == ITENS["espada_treino"].Loja && maxEspada == 20, "teto de espada_treino:", maxEspada)
	rCaro := m.Mercado.Anunciar(ana, "pao", 1, 8)
	exigir(t, !rCaro.Ok, "anunciar pão acima do preço de loja (8 > 7) deveria falhar")

	// 2. Equipamento desgastado não pode ser anunciado nem entregue em ordem de compra.
	ana.D.Mochila["espada_cobre"] = 1
	if ana.D.Desgaste == nil {
		ana.D.Desgaste = map[string]float64{}
	}
	ana.D.Desgaste["espada_cobre"] = 45
	rDesg := m.Mercado.Anunciar(ana, "espada_cobre", 1, 30)
	exigir(t, !rDesg.Ok && strings.Contains(rDesg.Erro, "desgastado"), "deveria recusar venda de item desgastado:", rDesg)

	rEnc := m.Mercado.Encomendar(bia, "espada_cobre", 1, 30)
	exigir(t, rEnc.Ok, "encomendar espada_cobre:", rEnc.Erro)
	idEnc := *rEnc.Valor.(Fechado).ID
	rFech := m.Mercado.Fechar(ana, idEnc, 1)
	exigir(t, !rFech.Ok && strings.Contains(rFech.Erro, "desgastado"), "deveria recusar fechar compra com item desgastado:", rFech)

	// Após consertar (desgaste 0), a venda passa normalmente.
	ana.D.Desgaste["espada_cobre"] = 0
	exigir(t, m.Mercado.Fechar(ana, idEnc, 1).Ok, "item consertado deveria vender")

	// 3. Ofertas vencidas (vence <= agora) não aparecem nas leituras SQL nem nas contrapartes.
	ana.D.Mochila["pao"] = 10
	rAn := m.Mercado.Anunciar(ana, "pao", 5, 6)
	exigir(t, rAn.Ok, "anunciar pao:", rAn.Erro)
	contraAntes, err := w.banco.Contrapartes(LadoCompra, "pao", 7, bia.D.ID, m.Agora)
	exigir(t, err == nil && len(contraAntes) == 1, "Contrapartes ativa deveria retornar 1 oferta:", contraAntes, err)
	futuro := m.Agora + PRAZO_ANUNCIO + 1000
	ofVivas, err := w.banco.Ofertas("pao", 10, futuro)
	exigir(t, err == nil && len(ofVivas) == 0, "Ofertas retornou oferta vencida:", ofVivas, err)
	ofRap, err := w.banco.OfertasRapido("pao", 10, futuro)
	exigir(t, err == nil && len(ofRap) == 0, "OfertasRapido retornou oferta vencida:", ofRap, err)
	contra, err := w.banco.Contrapartes(LadoCompra, "pao", 7, bia.D.ID, futuro)
	exigir(t, err == nil && len(contra) == 0, "Contrapartes retornou oferta vencida:", contra, err)
	mel, err := w.banco.MelhoresPrecos(futuro)
	exigir(t, err == nil && len(mel) == 0, "MelhoresPrecos retornou oferta vencida:", mel, err)
	melRap, err := w.banco.MelhoresPrecosRapido(futuro)
	exigir(t, err == nil && len(melRap) == 0, "MelhoresPrecosRapido retornou oferta vencida:", melRap, err)

	// 4. Fail-closed: com banco fechado, VitoriasDesde/MasmorrasVencidasDesde retornam erro
	// e Masmorra.Restam devolve 0 (nunca libera cota infinita).
	bFechado, err := Abrir(":memory:")
	exigir(t, err == nil, err)
	mFail := NewMundo(bFechado, &OpcoesMundo{Agora: m.Agora, Sorte: CriarSorteio(2), Covil: true})
	_ = bFechado.Fechar()
	if _, err := bFechado.VitoriasDesde(1, string(ModeloLoboAlfa), 0); err == nil {
		t.Fatal("VitoriasDesde deveria retornar erro com banco fechado")
	}
	if _, err := bFechado.MasmorrasVencidasDesde(1, 0); err == nil {
		t.Fatal("MasmorrasVencidasDesde deveria retornar erro com banco fechado")
	}
	exigir(t, mFail.Masmorra.Restam(1) == 0, "Masmorra.Restam deveria ser 0 em falha de banco (fail-closed)")
}

// O3-9 (K#6): toggle de mercado + teto de ouro/hora do agente enforced no servidor (mercado,
// planos do agente, janela deslizante de 1h, rollback atômico, persistência e observar).
func TestOnda3LimitesEconomicosDoAgente(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "limites_agente.db")
	w := novoMundoArquivo(t, arq, 5, 1_800_000_000_000, false)
	defer func() { _ = w.banco.Fechar() }()
	m := w.mundo
	p := w.jogador("DonoEco")
	outro := w.jogador("ParceiroMk")
	p.Conexoes = 1
	outro.Conexoes = 1
	liberarMercado(p, outro)
	p.D.Ouro = 5000
	p.D.Mochila["pao"] = 10
	outro.D.Ouro = 5000
	outro.D.Mochila["pao"] = 10

	// Padrão: mercado liberado, sem teto, Observar sem ruído extra.
	exigir(t, m.AgenteMercadoPermitido(p) && DadosLimitesAgente(m, p) == nil && LinhaLimitesAgente(m, p) == "", "padrão deveria ser livre")

	// Validação de faixa do teto.
	neg := int64(-1)
	exigir(t, !m.ConfigurarLimitesAgente(p, nil, &neg).Ok, "teto negativo deveria falhar")
	alto := AgenteTetoOuroMax + 1
	exigir(t, !m.ConfigurarLimitesAgente(p, nil, &alto).Ok, "teto acima do máximo deveria falhar")

	// 1. Toggle de mercado desligado bloqueia mercado pelo agente e planos com anunciar/encomendar,
	// mas continua permitindo o dono humano operar o mercado normalmente.
	desligar := false
	exigir(t, m.ConfigurarLimitesAgente(p, &desligar, nil).Ok, "desligar mercado")
	exigir(t, !m.Mercado.AnunciarComo(p, "pao", 2, 6, true).Ok, "agente não pode anunciar com mercado desligado")
	exigir(t, !m.Mercado.EncomendarComo(p, "pao", 2, 6, true).Ok, "agente não pode encomendar com mercado desligado")
	exigir(t, m.Mercado.Anunciar(p, "pao", 2, 6).Ok, "humano deve continuar podendo anunciar")

	rPlanoMk := m.IniciarPlano(p, plano([]Passo{{Acao: "encomendar", Item: ptrStr("pao"), Quantidade: ptrInt(2), Preco: ptrInt(6)}}), "agente")
	exigir(t, !rPlanoMk.Ok, "plano de agente com encomendar deveria ser bloqueado quando mercado está desligado")
	rPlanoHum := m.IniciarPlano(p, plano([]Passo{{Acao: "encomendar", Item: ptrStr("pao"), Quantidade: ptrInt(1), Preco: ptrInt(6)}}), "humano")
	exigir(t, rPlanoHum.Ok, "rotina do dono deveria continuar permitida:", rPlanoHum.Erro)
	m.EncerrarPlano(p, "parado", "")

	// 2. Religa mercado e configura teto de 50 de ouro/hora.
	ligar := true
	teto50 := int64(50)
	exigir(t, m.ConfigurarLimitesAgente(p, &ligar, &teto50).Ok, "ligar mercado + teto 50")
	exigir(t, strings.Contains(Observar(m, p), "Limites do Eco"), "Observar deveria informar limites ativos")
	obs := DadosObservar(m, p, 0)
	exigir(t, obs.LimitesAgente != nil && obs.LimitesAgente.TetoOuroHora == 50 && obs.LimitesAgente.MercadoPermitido, "DadosObservar sem LimitesAgente")

	// Outro anuncia 10 pães a 6 cada (60 total).
	rOut := m.Mercado.Anunciar(outro, "pao", 10, 6)
	exigir(t, rOut.Ok, "outro anunciar:", rOut.Erro)
	idOut := *rOut.Valor.(Fechado).ID

	// Agente compra 5 pães por 30 ouro: dentro do teto de 50 -> sucesso e contabiliza 30.
	exigir(t, m.Mercado.FecharComo(p, idOut, 5, true).Ok, "compra de 30 dentro do teto 50")
	exigir(t, m.AgenteGastoNaHora(p) == 30 && m.AgenteRestaOuroHora(p) == 20, "gasto/resta:", m.AgenteGastoNaHora(p), m.AgenteRestaOuroHora(p))

	// Tentar encomendar mais 4 pães a 6 (24 ouro -> 30+24=54 > 50) é recusado sem alterar ouro nem gastos.
	ouroAntes := p.D.Ouro
	rExc := m.Mercado.EncomendarComo(p, "pao", 4, 6, true)
	exigir(t, !rExc.Ok && strings.Contains(rExc.Erro, "Limite de gasto"), "deveria bloquear acima do teto:", rExc)
	exigir(t, p.D.Ouro == ouroAntes && m.AgenteGastoNaHora(p) == 30, "estado vazou após recusa de teto")

	// Tentar comprar pão da Iara via plano do agente acima do restante (3 × 7 = 21 > 20) bloqueia o passo.
	porEntidade(m, p, m.Mapa.Nascimento.X, m.Mapa.Nascimento.Y)
	exigir(t, m.IniciarPlano(p, plano([]Passo{{Acao: "comprar", Item: ptrStr("pao"), Quantidade: ptrInt(3)}}), "agente").Ok, "iniciar plano comprar")
	w.avancar(10, func() bool { return p.D.Plano == nil })
	exigir(t, p.D.Ouro == ouroAntes && m.AgenteGastoNaHora(p) == 30, "plano comprar do agente burlou teto")

	// Comprar 2 pães (14 <= 20) passa e leva gasto para 44.
	exigir(t, m.IniciarPlano(p, plano([]Passo{{Acao: "comprar", Item: ptrStr("pao"), Quantidade: ptrInt(2)}}), "agente").Ok, "iniciar plano comprar 2")
	w.avancar(10, func() bool { return p.D.Plano == nil })
	exigir(t, m.AgenteGastoNaHora(p) == 44, "gasto após comprar 2 pães deveria ser 44, veio:", m.AgenteGastoNaHora(p))

	// 3. Persistência: salva e reabre do disco; limites e gasto na hora sobrevivem.
	m.SalvarAgora()
	m2 := NewMundo(w.banco, &OpcoesMundo{Agora: m.Agora + 60_000, Sorte: CriarSorteio(5)})
	p2 := m2.Entrar(p.D.ID)
	exigir(t, p2.D.AgenteTetoOuroHora == 50 && m2.AgenteGastoNaHora(p2) == 44, "limites não persistiram:", p2.D.AgenteTetoOuroHora, m2.AgenteGastoNaHora(p2))

	// 4. Janela deslizante: após 1 hora completa, gasto zera e novas compras passam.
	m2.Agora = m.Agora + AgenteJanelaOuroMs + 5_000
	exigir(t, m2.AgenteGastoNaHora(p2) == 0 && m2.AgenteRestaOuroHora(p2) == 50, "janela deslizante não expirou:", m2.AgenteGastoNaHora(p2))
}
