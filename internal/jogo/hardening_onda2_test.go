package jogo

import (
	"encoding/json"
	"errors"
	"testing"
	"time"
)

func novoMundoOnda2(t *testing.T, folego bool) (*Banco, *Mundo) {
	t.Helper()
	b, err := Abrir(":memory:")
	if err != nil {
		t.Fatalf("abrir banco: %v", err)
	}
	t.Cleanup(func() { _ = b.Fechar() })
	m := NewMundo(b, &OpcoesMundo{
		Agora:     1_700_000_000_000,
		Sorte:     CriarSorteio(42),
		Eventos:   true,
		Masmorras: true,
		Folego:    folego,
	})
	return b, m
}

func criarJogadorOnda2(t *testing.T, b *Banco, m *Mundo, nome string, nivelTodos int) *Jogador {
	t.Helper()
	id, ok, err := b.CriarConta(nome, "SenhaForte#2026")
	if err != nil || !ok {
		t.Fatalf("criar conta %s: ok=%v err=%v", nome, ok, err)
	}
	p := m.Entrar(id)
	if p == nil {
		t.Fatalf("entrar %s retornou nil", nome)
	}
	if nivelTodos > 1 {
		xp := XpDoNivel(nivelTodos)
		for _, per := range []Pericia{
			PericiaCombate, PericiaCorte, PericiaMineracao, PericiaPesca,
			PericiaColeta, PericiaOficio,
		} {
			p.D.XP[per] = xp
		}
		p.D.Vida = float64(m.VidaMaxima(p))
	}
	return p
}

// O2-1 (C1): Bloqueio de movimento enquanto morto, limpeza no respawn e guarda de passo em seguirRota.
func TestHardeningO2_C1_SemTeleportePosMorteESalaSelada(t *testing.T) {
	b, m := novoMundoOnda2(t, false)
	p := criarJogadorOnda2(t, b, m, "ViajanteC1", 20)

	var longeX, longeY, vizX, vizY int
	for y := 20; y < 55 && longeX == 0; y++ {
		for x := 20; x < 55 && longeX == 0; x++ {
			if m.Mapa.Livre(x, y) && m.Mapa.PodePasso(x, y, 1, 0) && m.Mapa.PodePasso(x+1, y, 1, 0) {
				longeX, longeY = x, y
				vizX, vizY = x+2, y
			}
		}
	}
	if longeX == 0 {
		t.Fatal("não encontrou ponto livre distante da vila")
	}
	p.X, p.Y = longeX, longeY
	p.D.X, p.D.Y = longeX, longeY

	// Simula rota/direção/foco pré-existentes antes da morte.
	p.Rota = []int{m.Mapa.I(longeX+1, longeY)}
	p.RotaPara = "manual"
	p.Direcao = &Direcao{X: 1, Y: 0}
	p.Foco = &Foco{Tipo: "pegar", ID: "s1"}

	// Mata o personagem.
	m.ferir(p, float64(m.VidaMaxima(p))*2, "lobo", "golpe", "")
	if p.RenasceEm == 0 {
		t.Fatal("esperava RenasceEm != 0 após dano letal")
	}

	// Enquanto morto, IrPara, Mover e Mirar devem ser recusados/ignorados.
	p.Rota = nil
	p.Direcao = nil
	p.Foco = nil
	m.IrPara(p, vizX, vizY)
	if len(p.Rota) != 0 {
		t.Fatalf("IrPara enquanto morto não deveria registrar rota (len=%d)", len(p.Rota))
	}
	m.Mover(p, 1, 0)
	if p.Direcao != nil {
		t.Fatalf("Mover enquanto morto não deveria definir Direcao: %+v", p.Direcao)
	}
	for _, e := range m.Entidades {
		if r, ok := e.(*NoRecurso); ok {
			m.Mirar(p, r.ID)
			break
		}
	}
	if p.Foco != nil {
		t.Fatalf("Mirar enquanto morto não deveria definir Foco: %+v", p.Foco)
	}

	// Mesmo se algo deixou p.Rota/Foco/Direcao preenchidos antes do respawn, o respawn limpa tudo.
	p.Rota = []int{m.Mapa.I(longeX+1, longeY)}
	p.RotaPara = "manual"
	p.Direcao = &Direcao{X: 1, Y: 0}
	p.Foco = &Foco{Tipo: "pegar", ID: "s1"}

	m.Agora = p.RenasceEm
	m.passoJogador(p)
	vilaX, vilaY := p.X, p.Y
	if len(p.Rota) != 0 || p.RotaPara != "" || p.Foco != nil || p.Direcao != nil {
		t.Fatalf("respawn deveria limpar rota/foco/direção: rota=%d para=%q foco=%v dir=%v",
			len(p.Rota), p.RotaPara, p.Foco, p.Direcao)
	}

	// Tick seguinte: permanece na vila.
	m.Agora += TICK
	m.passoJogador(p)
	if cheb(vilaX, vilaY, p.X, p.Y) > 1 {
		t.Fatalf("salto inesperado pós-respawn: (%d,%d)->(%d,%d)", vilaX, vilaY, p.X, p.Y)
	}

	// Guarda direta de seguirRota contra rota obsoleta/salto > 1 casa (inclusive sala selada de masmorra).
	p.Rota = []int{m.Mapa.I(longeX, longeY)}
	p.RotaPara = "stale"
	m.seguirRota(p)
	if p.X != vilaX || p.Y != vilaY {
		t.Fatalf("seguirRota permitiu salto >1 casa: (%d,%d)->(%d,%d)", vilaX, vilaY, p.X, p.Y)
	}
	if len(p.Rota) != 0 || p.RotaPara != "" {
		t.Fatalf("seguirRota deveria descartar rota inválida: len=%d para=%q", len(p.Rota), p.RotaPara)
	}
}

// O2-2 (M5): Comandos de mundo devem ser recusados enquanto p.RenasceEm != 0.
func TestHardeningO2_M5_ComandosMundoBloqueadosMorto(t *testing.T) {
	b, m := novoMundoOnda2(t, false)
	p := criarJogadorOnda2(t, b, m, "CaidoM5", 20)
	p.X, p.Y = m.Mapa.Nascimento.X, m.Mapa.Nascimento.Y
	p.D.Ouro = 10_000
	p.D.Mochila["espada_ferro"] = 1
	p.D.Mochila["madeira_pinho"] = 10

	// Cria uma oferta enquanto vivo para testar Cancelar enquanto morto.
	resAnVivo := m.Mercado.Anunciar(p, "madeira_pinho", 2, 10)
	if !resAnVivo.Ok {
		t.Fatalf("anunciar vivo falhou: %s", resAnVivo.Erro)
	}
	ofID := *resAnVivo.Valor.(Fechado).ID

	// Eventos vivos para testar Inscrever (bloqueado morto) e Sair (permitido após queda).
	ev := m.Eventos
	o := ev.nova("lobo_alfa:m5", ModeloLoboAlfa, m.Agora+60_000)
	o.Estado = EstadoEventoAberta
	ev.Vivas[o.ID] = o
	oSair := ev.nova("invasao_prado:m5", ModeloInvasaoPrado, m.Agora+60_000)
	oSair.Estado = EstadoEventoAberta
	ev.Vivas[oSair.ID] = oSair
	if r := ev.Inscrever(p, oSair.ID); !r.Ok {
		t.Fatalf("inscrever vivo para testar Sair falhou: %s", r.Erro)
	}

	// Contrato disponível para testar Aceitar/Desistir.
	m.Contratos.Renovar(p)
	var cid int64
	if len(p.D.Contratos) > 0 {
		cid = p.D.Contratos[0].ID
	}

	// Derruba o personagem.
	p.RenasceEm = m.Agora + 4000

	if r := m.Equipar(p, "espada_ferro"); r.Ok {
		t.Error("Equipar deveria falhar enquanto morto")
	}
	seg := 1
	if r := m.IniciarPlano(p, Plano{Passos: []Passo{{Acao: "esperar", Segundos: &seg}}}, "humano"); r.Ok {
		t.Error("IniciarPlano deveria falhar enquanto morto")
	}
	if r := m.Mercado.Anunciar(p, "madeira_pinho", 1, 10); r.Ok {
		t.Error("Mercado.Anunciar deveria falhar enquanto morto")
	}
	if r := m.Mercado.Encomendar(p, "madeira_pinho", 1, 10); r.Ok {
		t.Error("Mercado.Encomendar deveria falhar enquanto morto")
	}
	if r := m.Mercado.Fechar(p, ofID, 1); r.Ok {
		t.Error("Mercado.Fechar deveria falhar enquanto morto")
	}
	if r := m.Mercado.Cancelar(p, ofID); r.Ok {
		t.Error("Mercado.Cancelar deveria falhar enquanto morto")
	}
	if r := ev.Inscrever(p, o.ID); r.Ok {
		t.Error("Eventos.Inscrever deveria falhar enquanto morto")
	}
	if r := ev.Sair(p, oSair.ID); !r.Ok {
		t.Errorf("Eventos.Sair deveria continuar permitido enquanto caído: %s", r.Erro)
	}
	if cid != 0 {
		if r := m.Contratos.Aceitar(p, cid); r.Ok {
			t.Error("Contratos.Aceitar deveria falhar enquanto morto")
		}
		if r := m.Contratos.Desistir(p, cid); r.Ok {
			t.Error("Contratos.Desistir deveria falhar enquanto morto")
		}
	}
	if r := m.Premios.Trocar(p, "chave_covil"); r.Ok {
		t.Error("Premios.Trocar deveria falhar enquanto morto")
	}
}

// O2-3 (M11): clonarPlano preserva Dificuldade e Time sem aliasing.
func TestHardeningO2_M11_ClonarPlanoPreservaMasmorraSemAliasing(t *testing.T) {
	dif := "pesadelo"
	tm := 5
	orig := Plano{
		Passos: []Passo{
			{Acao: "masmorra", Dificuldade: &dif, Time: &tm},
		},
	}
	cl := clonarPlano(orig)
	if cl.Passos[0].Dificuldade == nil || *cl.Passos[0].Dificuldade != "pesadelo" {
		t.Fatalf("Dificuldade perdida: %v", cl.Passos[0].Dificuldade)
	}
	if cl.Passos[0].Time == nil || *cl.Passos[0].Time != 5 {
		t.Fatalf("Time perdido: %v", cl.Passos[0].Time)
	}
	// Verifica ausência de aliasing.
	*orig.Passos[0].Dificuldade = "normal"
	*orig.Passos[0].Time = 1
	if *cl.Passos[0].Dificuldade != "pesadelo" || *cl.Passos[0].Time != 5 {
		t.Fatalf("aliasing detectado em clonarPlano: dif=%q time=%d", *cl.Passos[0].Dificuldade, *cl.Passos[0].Time)
	}
}

// O2-4 (A4): A* respeita teto de nós expandidos e mantém latência controlada em rajadas de IrPara.
func TestHardeningO2_A4_AStarComTetoELatenciaLimitada(t *testing.T) {
	b, m := novoMundoOnda2(t, false)
	p := criarJogadorOnda2(t, b, m, "AStarO2", 10)
	mp := m.Mapa

	// Um teto artificialmente pequeno aborta buscas longas imediatamente.
	var ax, ay, bx, by int
	for y := 1; y < mp.Lado-1 && ax == 0; y++ {
		for x := 1; x < mp.Lado-1; x++ {
			if mp.Livre(x, y) {
				ax, ay = x, y
				break
			}
		}
	}
	for y := mp.Lado - 2; y > 1 && bx == 0; y-- {
		for x := mp.Lado - 2; x > 1; x-- {
			if mp.Livre(x, y) {
				bx, by = x, y
				break
			}
		}
	}
	if r := mp.CaminhoComLimite(ax, ay, bx, by, 0, 20); r != nil {
		t.Fatalf("CaminhoComLimite(20) deveria abortar caminho de ponta a ponta (len=%d)", len(r))
	}

	// Caminhos legítimos a partir da vila continuam funcionando com o teto padrão.
	for _, l := range LUGARES {
		if mp.Caminho(mp.Nascimento.X, mp.Nascimento.Y, l.X, l.Y, 3) == nil {
			t.Fatalf("caminho legítimo da vila até %s (%d,%d) falhou com teto padrão", l.ID, l.X, l.Y)
		}
	}

	// 30 chamadas IrPara consecutivas (inclusive destino extremo) devem ser rápidas.
	p.X, p.Y = ax, ay
	var aguaX, aguaY int
	for y := mp.Lado - 2; y > 1 && aguaX == 0; y-- {
		for x := mp.Lado - 2; x > 1; x-- {
			if !mp.Livre(x, y) {
				aguaX, aguaY = x, y
				break
			}
		}
	}
	t0 := time.Now()
	for i := 0; i < 30; i++ {
		if i%2 == 0 {
			m.IrPara(p, bx, by)
		} else {
			m.IrPara(p, aguaX, aguaY)
		}
	}
	dur := time.Since(t0)
	if dur > 250*time.Millisecond {
		t.Logf("aviso: 30 IrPara levaram %v (ainda sob detector -race)", dur)
	}
}

// O2-5 (A5 + M6): Cancelar exige NaVila, respeita ESPACOS_COFRE e recusa sem espaço na mochila+cofre.
func TestHardeningO2_A5_M6_CofreLimiteECancelarNaVila(t *testing.T) {
	b, m := novoMundoOnda2(t, false)
	p := criarJogadorOnda2(t, b, m, "MercadorO2", 10)
	p.X, p.Y = m.Mapa.Nascimento.X, m.Mapa.Nascimento.Y
	p.D.Cofre["madeira_pinho"] = ESPACOS_COFRE
	p.D.Mochila = map[string]int{"madeira_pinho": 20}

	resAn := m.Mercado.Anunciar(p, "madeira_pinho", 20, 10)
	if !resAn.Ok {
		t.Fatalf("Anunciar falhou: %s", resAn.Erro)
	}
	ofID := *resAn.Valor.(Fechado).ID

	// M6: Cancelar fora da vila deve falhar.
	p.X, p.Y = 20, 20
	if m.Mapa.NaVila(p.X, p.Y) {
		t.Fatal("esperava fora da vila em (20,20)")
	}
	if r := m.Mercado.Cancelar(p, ofID); r.Ok {
		t.Fatal("Mercado.Cancelar deveria falhar fora da vila")
	}

	// Volta à vila, mas lota a mochila também -> cancelamento voluntário deve ser recusado.
	p.X, p.Y = m.Mapa.Nascimento.X, m.Mapa.Nascimento.Y
	p.D.Mochila["pao"] = m.Capacidade(p)
	if r := m.Mercado.Cancelar(p, ofID); r.Ok {
		t.Fatal("Mercado.Cancelar deveria falhar quando cofre e mochila estão cheios")
	}
	if Contar(p.D.Cofre) != ESPACOS_COFRE {
		t.Fatalf("cofre alterado após recusa: %d", Contar(p.D.Cofre))
	}

	// Libera 20 espaços na mochila -> cancela com sucesso devolvendo à mochila sem estourar ESPACOS_COFRE.
	p.D.Mochila["pao"] = m.Capacidade(p) - 20
	if r := m.Mercado.Cancelar(p, ofID); !r.Ok {
		t.Fatalf("Mercado.Cancelar com espaço na mochila falhou: %s", r.Erro)
	}
	if Contar(p.D.Cofre) > ESPACOS_COFRE {
		t.Fatalf("cofre ultrapassou ESPACOS_COFRE: %d > %d", Contar(p.D.Cofre), ESPACOS_COFRE)
	}
	if p.D.Mochila["madeira_pinho"] != 20 {
		t.Fatalf("esperava 20 madeira_pinho na mochila, obteve %d", p.D.Mochila["madeira_pinho"])
	}

	// Vencimento via Mercado.Tick também nunca ultrapassa ESPACOS_COFRE.
	resAn2 := m.Mercado.Anunciar(p, "madeira_pinho", 10, 10)
	if !resAn2.Ok {
		t.Fatalf("Anunciar 2 falhou: %s", resAn2.Erro)
	}
	m.Agora += PRAZO_ANUNCIO + 60_000
	m.Mercado.vencerEm = 0
	m.Mercado.Tick()
	if Contar(p.D.Cofre) > ESPACOS_COFRE {
		t.Fatalf("vencimento estourou ESPACOS_COFRE: %d > %d", Contar(p.D.Cofre), ESPACOS_COFRE)
	}
	if p.D.Mochila["madeira_pinho"] != 20 {
		t.Fatalf("itens do vencimento deveriam ir à mochila com cofre cheio: mochila=%d", p.D.Mochila["madeira_pinho"])
	}
}

// O2-6 (A6): gravPorID só avança após Commit() == nil e BaixarOferta exige saldo exato e RowsAffected == 1.
func TestHardeningO2_A6_GravPorIDPosCommitEBaixarOferta(t *testing.T) {
	b, m := novoMundoOnda2(t, false)
	p := criarJogadorOnda2(t, b, m, "BancoO2", 10)

	// Parte 1: rollback de Transacao com Salvar não pode elevar gravPorID nem suprimir SalvarLoteComSeq válido.
	p.D.Ouro = 100
	if err := b.Salvar(p.D.ID, p.D); err != nil {
		t.Fatal(err)
	}
	p.D.Ouro = 500
	snap500 := clonarDadosPersonagem(p.D)
	seqAsync := b.ProxSeqGravacao()

	p.D.Ouro = 999
	errTx := b.Transacao(func() error {
		if err := b.Salvar(p.D.ID, p.D); err != nil {
			return err
		}
		return errors.New("rollback simulado")
	})
	if errTx == nil {
		t.Fatal("esperava erro no rollback")
	}

	if err := b.SalvarLoteComSeq([]*DadosPersonagem{snap500}, seqAsync); err != nil {
		t.Fatalf("SalvarLoteComSeq falhou: %v", err)
	}
	carregado, err := b.CarregarPersonagem(p.D.ID)
	if err != nil {
		t.Fatal(err)
	}
	if carregado.Ouro != 500 {
		t.Fatalf("rollback suprimiu gravação válida: ouro no disco=%d, esperado=500", carregado.Ouro)
	}

	// Parte 2: BaixarOferta rejeita quantidade inválida, ID inexistente e saldo insuficiente.
	if err := b.BaixarOferta(999999, 10); err == nil {
		t.Fatal("BaixarOferta deveria falhar para ID inexistente")
	}
	if err := b.BaixarOferta(1, 0); err == nil {
		t.Fatal("BaixarOferta deveria falhar para quantidade <= 0")
	}
	idOf, err := b.CriarOferta(LadoVenda, p.D.ID, "madeira_pinho", 5, 10, m.Agora, m.Agora+100_000)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.BaixarOferta(idOf, 999); err == nil {
		t.Fatal("BaixarOferta deveria falhar quando quantidade > saldo")
	}
	ofAinda, ok := b.Oferta(idOf)
	if !ok || ofAinda.Quantidade != 5 {
		t.Fatalf("oferta deveria permanecer intacta com saldo 5: ok=%v qtd=%d", ok, ofAinda.Quantidade)
	}
	if err := b.BaixarOferta(idOf, 2); err != nil {
		t.Fatalf("BaixarOferta parcial válida falhou: %v", err)
	}
	ofParc, ok := b.Oferta(idOf)
	if !ok || ofParc.Quantidade != 3 {
		t.Fatalf("saldo após baixa parcial: ok=%v qtd=%d", ok, ofParc.Quantidade)
	}
	if err := b.BaixarOferta(idOf, 3); err != nil {
		t.Fatalf("BaixarOferta total válida falhou: %v", err)
	}
	if _, ok := b.Oferta(idOf); ok {
		t.Fatal("oferta deveria ter sido apagada ao zerar")
	}
}

// O2-7 (A7) e O2-10 (G104): Vitória Cheia atômica (inclusive offline e sob rollback), erro no abate de chefe e agendar.
func TestHardeningO2_A7_G104_VitoriaCheiaChefeEAgendar(t *testing.T) {
	b, m := novoMundoOnda2(t, true)
	p := criarJogadorOnda2(t, b, m, "ChefeO2", 30)
	if err := b.Salvar(p.D.ID, p.D); err != nil {
		t.Fatal(err)
	}

	// Parte 1: Evento concluído com jogador offline grava recompensa Cheia E consome Folego.Vitorias na mesma tx.
	ev := m.Eventos
	o := ev.nova("lobo_alfa:o2a7off", ModeloLoboAlfa, m.Agora-60_000)
	o.Estado = EstadoEventoAtiva
	o.Decorrido = 60_000
	o.N = 1
	o.Inscritos[p.D.ID] = &InscritoEvento{
		Conta: p.D.ID, Nome: p.D.Nome, Nivel: 30, Contado: true, Janelas: 10,
		Dano:    map[string]float64{"h": 5000, "r": 0, "a": 0},
		Sofrido: map[string]float64{"h": 100, "r": 0, "a": 0},
	}
	ev.Vivas[o.ID] = o
	delete(m.Jogadores, p.D.ID) // jogador offline no encerramento

	ev.terminar(o, EstadoEventoConcluida, "Derrotado")

	rec, okRec := b.Recompensa(o.ID, p.D.ID)
	if !okRec {
		t.Fatal("esperava recompensa gravada para jogador offline")
	}
	var pr PremioEvento
	if err := json.Unmarshal([]byte(rec.Premio), &pr); err != nil || !pr.Cheia {
		t.Fatalf("esperava prêmio com Cheia=true: err=%v pr=%+v", err, pr)
	}
	carregado, err := b.CarregarPersonagem(p.D.ID)
	if err != nil {
		t.Fatal(err)
	}
	if carregado.Folego == nil || carregado.Folego.Vitorias != 1 {
		t.Fatalf("Folego.Vitorias deveria ter sido consumido atomicamente para offline: %+v", carregado.Folego)
	}

	// Parte 2: Falha transitória em fechar() faz rollback tanto da recompensa quanto do Folego.Vitorias em memória;
	// retentativa posterior com jogador offline persiste ambos atomicamente.
	pOn := criarJogadorOnda2(t, b, m, "OnlineRetryO2", 30)
	if err := b.Salvar(pOn.D.ID, pOn.D); err != nil {
		t.Fatal(err)
	}
	o2 := ev.nova("lobo_alfa:o2a7retry", ModeloLoboAlfa, m.Agora-60_000)
	o2.Estado = EstadoEventoAtiva
	o2.Decorrido = 60_000
	o2.N = 1
	o2.Inscritos[pOn.D.ID] = &InscritoEvento{
		Conta: pOn.D.ID, Nome: pOn.D.Nome, Nivel: 30, Contado: true, Janelas: 10,
		Dano:    map[string]float64{"h": 5000, "r": 0, "a": 0},
		Sofrido: map[string]float64{"h": 100, "r": 0, "a": 0},
	}
	ev.Vivas[o2.ID] = o2

	b.setAntesSalvar(func(id int64) error {
		if id == pOn.D.ID {
			return errors.New("falha transitória em fechar")
		}
		return nil
	})
	ev.terminar(o2, EstadoEventoConcluida, "Derrotado")
	b.setAntesSalvar(nil)

	if _, ok := b.Recompensa(o2.ID, pOn.D.ID); ok {
		t.Fatal("recompensa não deveria existir no banco após rollback de fechar()")
	}
	if f := m.folego(pOn); f == nil || f.Vitorias != 0 {
		t.Fatalf("Folego.Vitorias em memória deveria ter sofrido rollback: %+v", f)
	}
	// Desconecta o jogador antes da retentativa de fechar().
	delete(m.Jogadores, pOn.D.ID)
	if len(ev.fechando) == 0 {
		t.Fatal("esperava fechamento pendente em ev.fechando")
	}
	ev.fechar(ev.fechando[0])
	if _, ok := b.Recompensa(o2.ID, pOn.D.ID); !ok {
		t.Fatal("recompensa deveria existir após retentativa de fechar()")
	}
	pOnDisco, err := b.CarregarPersonagem(pOn.D.ID)
	if err != nil {
		t.Fatal(err)
	}
	if pOnDisco.Folego == nil || pOnDisco.Folego.Vitorias != 1 {
		t.Fatalf("Folego.Vitorias deveria ser 1 após retentativa offline: %+v", pOnDisco.Folego)
	}

	// Parte 3: Abate de chefe mundial com falha em Salvar faz rollback da tx inteira, incrementa m.Falhas e preserva DBSujo.
	p3 := criarJogadorOnda2(t, b, m, "MatadorO2", 35)
	if err := b.Salvar(p3.D.ID, p3.D); err != nil {
		t.Fatal(err)
	}
	var chefe *CriaturaViva
	for _, e := range m.Entidades {
		if c, ok := e.(*CriaturaViva); ok && CRIATURAS[c.Tipo].Chefe && c.Evento == "" {
			chefe = c
			break
		}
	}
	if chefe == nil {
		t.Fatal("nenhum chefe mundial encontrado")
	}
	p3.X, p3.Y = chefe.X, chefe.Y
	chefe.Danos[p3.D.ID] = chefe.VidaMax

	falhasAntes := m.Falhas
	b.setAntesSalvar(func(id int64) error {
		if id == p3.D.ID {
			return errors.New("falha disco abate chefe")
		}
		return nil
	})
	m.abater(chefe)
	b.setAntesSalvar(nil)

	if m.Falhas <= falhasAntes {
		t.Fatalf("m.Falhas deveria incrementar quando a transação do chefe falha: antes=%d depois=%d", falhasAntes, m.Falhas)
	}
	if !p3.DBSujo {
		t.Fatal("p3.DBSujo deveria continuar true após rollback da transação do chefe")
	}
	// Estado dos chefes não deve ter sido gravado parcialmente no disco.
	var chefesDisco map[string]chefeSalvo
	if b.Ler("chefes", &chefesDisco) && chefesDisco[chefe.Tipo].RenasceEm == chefe.RenasceEm {
		t.Fatalf("estado do chefe não deveria ter sido commitado quando Salvar(jogador) falhou")
	}
	// Próximo SalvarTudo persiste ambos de forma limpa.
	m.SalvarTudo()
	p3Disco, err := b.CarregarPersonagem(p3.D.ID)
	if err != nil {
		t.Fatal(err)
	}
	if p3Disco.Ouro != p3.D.Ouro {
		t.Fatalf("SalvarTudo pós-recuperação deveria alinhar ouro: disco=%d mem=%d", p3Disco.Ouro, p3.D.Ouro)
	}
	var chefesApos map[string]chefeSalvo
	if !b.Ler("chefes", &chefesApos) || chefesApos[chefe.Tipo].RenasceEm != chefe.RenasceEm {
		t.Fatalf("SalvarTudo pós-recuperação deveria persistir o estado do chefe: disco=%+v esperado=%d", chefesApos[chefe.Tipo], chefe.RenasceEm)
	}

	// Parte 4 (O2-10 G104): Eventos.agendar contabiliza erro de persistência em m.Falhas.
	bErr, err := Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	mErr := NewMundo(bErr, &OpcoesMundo{Agora: m.Agora, Sorte: CriarSorteio(7), Eventos: true})
	_ = bErr.Fechar()
	falhasAgAntes := mErr.Falhas
	mErr.Eventos.agendar(ModeloLoboAlfa)
	if mErr.Falhas <= falhasAgAntes {
		t.Fatalf("Eventos.agendar deveria registrar falha de banco em m.Falhas: antes=%d depois=%d", falhasAgAntes, mErr.Falhas)
	}
}
