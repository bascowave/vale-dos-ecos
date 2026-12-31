package jogo

import (
	"strings"
	"testing"
)

// O4-4 (B1): Mundo.Orcar não aplica piso artificial de 1g em vendas unitárias de baixa demanda (<= 3g com fator 0,25),
// PrecoDeVenda reflete o valor real (0g), e venderNpc/passo vender recusam vendas de 0g sem remover o item nem alterar a demanda.
func TestOnda4_B1_OrcarSemPisoArbitrarioEmBaixaDemanda(t *testing.T) {
	w := novoMundo(t)
	m := w.mundo
	p := w.jogador("MercadorB1")

	// Derruba demanda de pao (Preco 2) e espada_treino (Preco 3) para o piso 0,25.
	m.demanda["pao"] = Demanda{Fator: 0.25, Em: m.Agora}
	m.demanda["espada_treino"] = Demanda{Fator: 0.25, Em: m.Agora}

	ouro1Pao, _ := m.Orcar("pao", 1)
	if ouro1Pao != 0 {
		t.Fatalf("1× pao a fator 0,25 deveria orçar 0g (0,50 truncado), deu %d", ouro1Pao)
	}
	if pv := m.PrecoDeVenda("pao"); pv != 0 {
		t.Fatalf("PrecoDeVenda(pao) a fator 0,25 deveria ser 0, deu %d", pv)
	}
	ouro2Pao, _ := m.Orcar("pao", 2)
	if ouro2Pao != 1 {
		t.Fatalf("2× pao a fator 0,25 deveria orçar 1g, deu %d", ouro2Pao)
	}
	ouro10Pao, _ := m.Orcar("pao", 10)
	if ouro10Pao != 5 {
		t.Fatalf("10× pao a fator 0,25 deveria orçar 5g, deu %d", ouro10Pao)
	}

	ouro1Treino, _ := m.Orcar("espada_treino", 1)
	if ouro1Treino != 0 {
		t.Fatalf("1× espada_treino a fator 0,25 deveria orçar 0g (0,75 truncado), deu %d", ouro1Treino)
	}
	if pv := m.PrecoDeVenda("espada_treino"); pv != 0 {
		t.Fatalf("PrecoDeVenda(espada_treino) a fator 0,25 deveria ser 0, deu %d", pv)
	}
	ouro4Treino, _ := m.Orcar("espada_treino", 4)
	if ouro4Treino != 3 {
		t.Fatalf("4× espada_treino a fator 0,25 deveria orçar 3g, deu %d", ouro4Treino)
	}

	// Agente e mercado exibem o valor real (0) para pao.
	if g := Guia(m, p, "precos"); !strings.Contains(g, "pao 0 (2)") {
		t.Fatalf("Guia(precos) deveria mostrar 'pao 0 (2)', veio: %s", g)
	}
	if vm := VerMercado(m, "pao"); !strings.Contains(vm, "a mercadora paga 0.") {
		t.Fatalf("VerMercado(pao) deveria mostrar 'a mercadora paga 0.', veio: %s", vm)
	}

	// Fronteira da 70ª venda unitária de pão (f = 0,49) e piso (f = 0,25):
	// venderNpc recusa sem remover o item, sem alterar a demanda e sem somar ouro/Vendidos.
	p.D.Mochila["pao"] = 10
	p.D.Ouro = 0
	for _, fator := range []float64{0.49, 0.25} {
		antesDem := Demanda{Fator: fator, Em: m.Agora - 1000}
		m.demanda["pao"] = antesDem
		if got := m.venderNpc(p, "pao", 1); got != 0 {
			t.Fatalf("f=%.2f: venderNpc 1× pao deveria retornar 0, deu %d", fator, got)
		}
		if p.D.Mochila["pao"] != 10 {
			t.Fatalf("f=%.2f: venda recusada não deve remover item (restou %d)", fator, p.D.Mochila["pao"])
		}
		if m.demanda["pao"] != antesDem {
			t.Fatalf("f=%.2f: venda recusada não deve alterar demanda: antes=%+v depois=%+v", fator, antesDem, m.demanda["pao"])
		}
		if p.D.Ouro != 0 {
			t.Fatalf("f=%.2f: ouro não deve mudar em venda recusada: %d", fator, p.D.Ouro)
		}
	}

	// Prévia mantém Pode=true com AvisoCondicional alertando 0 de ouro.
	itemPao, qtd1 := "pao", 1
	prev := m.PreverPlano(p, Plano{Passos: []Passo{{Acao: "vender", Item: &itemPao, Quantidade: &qtd1}}, Repetir: 1})
	if !prev.Pode {
		t.Fatalf("PreverPlano deveria permitir plano com demanda baixa (recuperável): %+v", prev.Avisos)
	}
	achouAvisoPrev := false
	for _, av := range prev.Avisos {
		if av.Tipo == AvisoCondicional && strings.Contains(av.Texto, "0 de ouro") {
			achouAvisoPrev = true
			break
		}
	}
	if !achouAvisoPrev {
		t.Fatalf("PreverPlano deveria emitir AvisoCondicional sobre '0 de ouro': %+v", prev.Avisos)
	}

	// Passo de plano "vender" 1× pao junto à Iara (83, 76) falha sem perder item nem alterar demanda.
	demAntesPlano := m.demanda["pao"]
	porEntidade(m, p, 83, 76)
	p.D.Plano = &EstadoPlano{
		Origem: "humano",
		Plano:  Plano{Passos: []Passo{{Acao: "vender", Item: &itemPao, Quantidade: &qtd1}}, Repetir: 1},
		Indice: 0,
	}
	m.conduzir(p)
	if p.D.Plano != nil {
		t.Fatal("passo vender com total 0 deveria encerrar o plano com falha")
	}
	if p.D.Mochila["pao"] != 10 {
		t.Fatalf("passo vender recusado não deve remover item: mochila=%d", p.D.Mochila["pao"])
	}
	if m.demanda["pao"] != demAntesPlano {
		t.Fatalf("passo vender recusado não deve alterar demanda: antes=%+v depois=%+v", demAntesPlano, m.demanda["pao"])
	}
	achouFalhaVenda := false
	for _, ev := range p.Eventos {
		if strings.Contains(ev.Texto, "não paga nem 1 de ouro") {
			achouFalhaVenda = true
			break
		}
	}
	if !achouFalhaVenda {
		t.Fatalf("esperava aviso 'não paga nem 1 de ouro' nos eventos: %+v", p.Eventos)
	}

	// Venda em lote de 10× pao a f=0,25 funciona normalmente e paga 5g.
	ganhoLote := m.venderNpc(p, "pao", 10)
	if ganhoLote != ouro10Pao || ganhoLote != 5 {
		t.Fatalf("lote de 10× pao deveria render 5g, deu %d", ganhoLote)
	}
	if p.D.Mochila["pao"] != 0 {
		t.Fatalf("esperava mochila vazia de pao após venda em lote, restou %d", p.D.Mochila["pao"])
	}
}

func abrirBancoMemO4(t *testing.T) *Banco {
	t.Helper()
	b, err := Abrir(":memory:")
	if err != nil {
		t.Fatalf("abrir banco: %v", err)
	}
	t.Cleanup(func() { _ = b.Fechar() })
	return b
}

// O4-5 (B2): LargarItem bloqueado fora de SalaMundo e companheiros reescalados em CovilLuta
// em todos os caminhos de saída do veterano (botão sair, desconexão no Tick e queda em AoCair).
func TestOnda4_B2_LargarItemMasmorraEReescalaCompanheirosCovilLuta(t *testing.T) {
	caminhos := []struct {
		nome string
		sair func(m *Mundo, cv *Covil, vet *Jogador)
	}{
		{
			nome: "sair_botao",
			sair: func(_ *Mundo, cv *Covil, vet *Jogador) {
				if r := cv.Sair(vet); !r.Ok {
					panic("veterano sair: " + r.Erro)
				}
			},
		},
		{
			nome: "desconexao_tick",
			sair: func(m *Mundo, cv *Covil, vet *Jogador) {
				delete(m.Jogadores, vet.D.ID)
				cv.Tick()
			},
		},
		{
			nome: "queda_ao_cair",
			sair: func(_ *Mundo, cv *Covil, vet *Jogador) {
				cv.AoCair(vet)
			},
		},
	}

	for i, c := range caminhos {
		t.Run(c.nome, func(t *testing.T) {
			b := abrirBancoMemO4(t)
			m := NewMundo(b, &OpcoesMundo{Agora: 1_800_000_000_000, Sorte: CriarSorteio(42), Masmorras: true})
			t.Cleanup(func() { m.Fechar() })

			idVet, ok, err := b.Cadastrar("VeteranoB2", "senha-forte-o4")
			if err != nil || !ok {
				t.Fatalf("cadastrar vet: %v %v", ok, err)
			}
			idNov, ok, err := b.Cadastrar("NovatoB2", "senha-forte-o4")
			if err != nil || !ok {
				t.Fatalf("cadastrar nov: %v %v", ok, err)
			}
			vet := m.Entrar(idVet)
			nov := m.Entrar(idNov)
			vet.D.XP[PericiaCombate] = XpDoNivel(40)
			nov.D.XP[PericiaCombate] = XpDoNivel(20)
			vet.D.Vida = float64(m.VidaMaxima(vet))
			nov.D.Vida = float64(m.VidaMaxima(nov))

			if r := m.Grupos.Convidar(nov, vet.D.Nome); !r.Ok {
				t.Fatalf("convidar: %s", r.Erro)
			}
			if r := m.Grupos.Responder(vet, true); !r.Ok {
				t.Fatalf("responder: %s", r.Erro)
			}

			po := m.Masmorra.Portas[0]
			for _, p := range []*Jogador{nov, vet} {
				p.D.Mochila["pao"] = 5
				m.Masmorra.levar(p, po.Entrada.X, po.Entrada.Y)
			}
			if r := m.Masmorra.Entrar(nov); !r.Ok {
				t.Fatalf("novato entrar: %s", r.Erro)
			}
			if r := m.Masmorra.Entrar(vet); !r.Ok {
				t.Fatalf("veterano entrar: %s", r.Erro)
			}

			if i == 0 {
				// Parte 1: LargarItem dentro da masmorra deve ser recusado.
				q := 1
				if r := m.LargarItem(nov, "pao", &q); r.Ok {
					t.Fatal("LargarItem deveria ser bloqueado fora de SalaMundo")
				}
				if nov.D.Mochila["pao"] != 5 || len(nov.D.Chao) != 0 {
					t.Fatalf("estado alterado após recusa de LargarItem: mochila=%d chao=%d", nov.D.Mochila["pao"], len(nov.D.Chao))
				}
			}

			// Parte 2: Iniciar luta com 2 humanos (média 30) + bots Nv 30, depois veterano sai/cai/desconecta.
			cv := m.Masmorra.doGrupo(nov, po)
			if cv == nil || len(cv.bots) == 0 {
				t.Fatalf("esperava sala com bots: cv=%v", cv)
			}
			if nvBotAntes := m.Nivel(cv.bots[0].p, PericiaCombate); nvBotAntes != 30 {
				t.Fatalf("nível inicial do bot deveria ser 30, veio %d", nvBotAntes)
			}
			if r := cv.Comecar(nov); !r.Ok {
				t.Fatalf("Comecar: %s", r.Erro)
			}
			// Simula bot já tendo gasto comida e sofrido dano (60%, acima do gatilho de comer 55% no Tick) antes da saída do veterano.
			bot := cv.bots[0].p
			bot.D.Vida = float64(m.VidaMaxima(bot)) * 0.6
			for k := range bot.D.Mochila {
				if ITENS[k].Cura > 0 {
					bot.D.Mochila[k] = 7
				}
			}

			c.sair(m, cv, vet)
			if nvBotDepois := m.Nivel(bot, PericiaCombate); nvBotDepois != 20 {
				t.Fatalf("bot deveria ser reescalado para nível 20 após %s do veterano, ficou %d", c.nome, nvBotDepois)
			}
			if bot.D.Equipado[SlotArma] != "espada_ferro" {
				t.Fatalf("equipamento do bot deveria ser rebaixado para espada_ferro, ficou %s", bot.D.Equipado[SlotArma])
			}
			if comida := cv.comida(bot); comida > 7 {
				t.Fatalf("reescala não pode reabastecer comida do bot: ficou %d > 7", comida)
			}
			if bot.D.Vida > float64(m.VidaMaxima(bot))*0.65 {
				t.Fatalf("reescala não pode curar o bot: vida=%.0f max=%d", bot.D.Vida, m.VidaMaxima(bot))
			}
		})
	}
}

// O4-6 (B3): Passo "comprar" em plano salvo revalida ITENS[item].Loja > 0 na execução.
func TestOnda4_B3_PassoComprarRevalidaLojaPositiva(t *testing.T) {
	w := novoMundo(t)
	m := w.mundo
	p := w.jogador("CompradorB3")
	// Coloca junto à mercadora Iara (84, 76) na Vila do Eco.
	porEntidade(m, p, 83, 76)
	p.D.Ouro = 500

	// Injeta plano legado salvo com item fora de loja (minerio_ferro tem Loja == 0).
	item := "minerio_ferro"
	qtd := 3
	p.D.Plano = &EstadoPlano{
		Origem: "humano",
		Plano: Plano{
			Passos: []Passo{{Acao: "comprar", Item: &item, Quantidade: &qtd}},
		},
		Indice: 0,
	}
	m.conduzir(p)

	if p.D.Mochila["minerio_ferro"] != 0 {
		t.Fatalf("não deveria entregar item fora de loja de graça: mochila=%d", p.D.Mochila["minerio_ferro"])
	}
	if p.D.Ouro != 500 {
		t.Fatalf("ouro não deveria mudar: %d", p.D.Ouro)
	}
	if p.D.Plano != nil {
		t.Fatal("plano com item fora de loja deveria encerrar com falha")
	}
	achou := false
	for _, ev := range p.Eventos {
		if strings.Contains(ev.Texto, "não vende") {
			achou = true
			break
		}
	}
	if !achou {
		t.Fatalf("esperava aviso de item fora de loja nos eventos: %+v", p.Eventos)
	}
}

// O4-8 (B5) e O4-11 (B8): CriarSessaoTemporaria respeita TTL curto e VarrerSessoesToque remove entradas antigas.
func TestOnda4_B5_B8_SessaoTemporariaEVarrerSessoesToque(t *testing.T) {
	b := abrirBancoMemO4(t)
	conta, ok, err := b.Cadastrar("TempSessO4", "senha-forte-o4")
	if err != nil || !ok {
		t.Fatalf("cadastrar: ok=%v err=%v", ok, err)
	}
	agoraMs := agora()
	tokCurta, err := b.CriarSessaoTemporaria(conta, 0, "Chrome · Linux", agoraMs, 5_000)
	if err != nil {
		t.Fatalf("CriarSessaoTemporaria: %v", err)
	}
	if _, ok := b.lerSessaoAtiva(tokCurta, agoraMs+4_000); !ok {
		t.Fatal("sessão temporária deveria estar ativa dentro do TTL")
	}
	if _, ok := b.lerSessaoAtiva(tokCurta, agoraMs+6_000); ok {
		t.Fatal("sessão temporária deveria expirar logo após o TTL de 5s")
	}

	// Insere marca antiga em sessoesToque e garante que VarrerSessoesToque a remove.
	b.sessoesToque.Store("hash-antigo-o4", agoraMs-3*IntervaloToqueSessaoMs)
	b.sessoesToque.Store("hash-recente-o4", agoraMs)
	removidas := b.VarrerSessoesToque(agoraMs)
	if removidas < 1 {
		t.Fatalf("esperava >= 1 entrada removida de sessoesToque, veio %d", removidas)
	}
	if _, existe := b.sessoesToque.Load("hash-antigo-o4"); existe {
		t.Fatal("entrada antiga deveria ter sido removida de sessoesToque")
	}
	if _, existe := b.sessoesToque.Load("hash-recente-o4"); !existe {
		t.Fatal("entrada recente deveria permanecer em sessoesToque")
	}
}

// O4-13 (Gov): EmailVerificadoDaConta retorna apenas e-mail já verificado.
func TestOnda4_Gov_EmailVerificadoDaConta(t *testing.T) {
	b := abrirBancoMemO4(t)
	conta, ok, err := b.Cadastrar("EmailVerO4", "senha-forte-o4")
	if err != nil || !ok {
		t.Fatalf("cadastrar: ok=%v err=%v", ok, err)
	}
	if _, _, tem := b.EmailVerificadoDaConta(conta); tem {
		t.Fatal("conta nova não deveria ter e-mail verificado")
	}
	tok, err := b.CriarTokenRecuperacao(conta, TipoVerificarEmail, "alerta@exemplo.com", 60_000)
	if err != nil {
		t.Fatalf("CriarTokenRecuperacao: %v", err)
	}
	// Antes de confirmar, continua não verificado.
	if _, _, tem := b.EmailVerificadoDaConta(conta); tem {
		t.Fatal("e-mail ainda pendente não deve ser retornado por EmailVerificadoDaConta")
	}
	if _, _, err := b.ConfirmarVerificacaoEmail(tok); err != nil {
		t.Fatalf("ConfirmarVerificacaoEmail: %v", err)
	}
	nome, email, tem := b.EmailVerificadoDaConta(conta)
	if !tem || nome != "EmailVerO4" || email != "alerta@exemplo.com" {
		t.Fatalf("EmailVerificadoDaConta inesperado: tem=%v nome=%q email=%q", tem, nome, email)
	}
}
