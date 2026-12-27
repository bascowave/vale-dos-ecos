package jogo

import (
	"slices"
	"testing"
)

func TestConteudoReferenciasValidas(t *testing.T) {
	for _, r := range RECURSOS {
		if _, ok := ITENS[r.Item]; !ok {
			t.Errorf("recurso aponta item inexistente: %s -> %s", r.Nome, r.Item)
		}
	}
	for k, r := range RECEITAS {
		if _, ok := ITENS[k]; !ok {
			t.Errorf("receita sem item: %s", k)
		}
		for i := range r.Ingredientes {
			if _, ok := ITENS[i]; !ok {
				t.Errorf("receita %s usa ingrediente inexistente: %s", k, i)
			}
		}
	}
	for _, c := range CRIATURAS {
		for _, s := range c.Saque {
			if _, ok := ITENS[s.Item]; !ok {
				t.Errorf("criatura %s saque item inexistente: %s", c.Nome, s.Item)
			}
		}
	}
}

func TestMapaDeterministicoAlcancavel(t *testing.T) {
	m := NewMapa()
	n := NewMapa()
	if !slices.Equal(m.Chao, n.Chao) {
		t.Fatal("mapas com o mesmo seed divergiram")
	}
	for _, l := range LUGARES {
		if m.Caminho(80, 82, l.X, l.Y, 3) == nil {
			t.Errorf("lugar inalcançável: %s", l.ID)
		}
	}
	for _, r := range m.Recursos {
		if m.Caminho(80, 82, r.X, r.Y, 1) == nil {
			t.Errorf("recurso inalcançável: %s %d,%d", r.Tipo, r.X, r.Y)
		}
	}
	for _, c := range m.Criaturas {
		if m.Caminho(80, 82, c.X, c.Y, 0) == nil {
			t.Errorf("criatura inalcançável: %s", c.Tipo)
		}
	}
}

func TestPlanoCompletoColetaDepositaFundeEVende(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Ana")
	r := w.mundo.IniciarPlano(p, plano([]Passo{
		{Acao: "coletar", Alvo: ptrStr("cobre"), Quantidade: ptrInt(12)},
		{Acao: "depositar"},
		{Acao: "fabricar", Item: ptrStr("Barra de cobre"), Quantidade: ptrInt(6)},
		{Acao: "vender", Item: ptrStr("barra_cobre")},
	}), "agente")
	if !r.Ok {
		t.Fatalf("plano recusado: %s", r.Erro)
	}
	s := w.avancar(600, func() bool { return p.D.Plano == nil })
	matchRE(t, ultimo(p, "plano"), "concluído")
	if s >= 300 {
		t.Errorf("levou %.0fs", s)
	}
	if p.D.Cofre["minerio_cobre"] != 0 {
		t.Errorf("cofre deveria estar sem minério de cobre: %d", p.D.Cofre["minerio_cobre"])
	}
	if p.D.Mochila["barra_cobre"] != 0 {
		t.Errorf("mochila deveria estar sem barra de cobre: %d", p.D.Mochila["barra_cobre"])
	}
	if p.D.Ouro <= 60 {
		t.Errorf("ouro: %d", p.D.Ouro)
	}
	if p.D.XP[PericiaMineracao] < 132 {
		t.Errorf("xp mineração: %d", p.D.XP[PericiaMineracao])
	}
	if p.D.XP[PericiaOficio] < 84 {
		t.Errorf("xp ofício: %d", p.D.XP[PericiaOficio])
	}
}

func TestMochilaCheiaGuardaNoCofre(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Bia")
	w.mundo.IniciarPlano(p, plano([]Passo{
		{Acao: "coletar", Alvo: ptrStr("pinheiro"), Quantidade: ptrInt(90)},
	}), "agente")
	w.avancar(1500, func() bool { return p.D.Plano == nil })
	matchRE(t, ultimo(p, "plano"), "concluído")
	if p.D.Cofre["madeira_pinho"]+p.D.Mochila["madeira_pinho"] != 90 {
		t.Errorf("madeira guardada: cofre %d + mochila %d", p.D.Cofre["madeira_pinho"], p.D.Mochila["madeira_pinho"])
	}
	if Contar(p.D.Mochila) > 60 {
		t.Errorf("mochila com %d unidades", Contar(p.D.Mochila))
	}
}

func TestCacaInicianteDerrubaRatos(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Caio")
	w.mundo.IniciarPlano(p, plano([]Passo{
		{Acao: "cacar", Alvo: ptrStr("rato"), Quantidade: ptrInt(8)},
	}), "agente")
	w.avancar(900, func() bool { return p.D.Plano == nil })
	matchRE(t, ultimo(p, "plano"), "concluído")
	if p.Balanco.Abates["rato"] != 8 {
		t.Errorf("abates de rato: %d", p.Balanco.Abates["rato"])
	}
	if p.Balanco.Mortes != 0 {
		t.Errorf("mortes: %d", p.Balanco.Mortes)
	}
}

func TestMortePerdeOuroRenasceEDesiste(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Davi")
	p.D.Ouro = 1000
	p.D.Instintos.FugirAbaixo = 0
	r := w.mundo.IniciarPlano(p, plano([]Passo{
		{Acao: "cacar", Alvo: ptrStr("esqueleto"), Quantidade: ptrInt(5)},
	}), "agente")
	if !r.Ok || len(r.Avisos) != 1 {
		t.Fatalf("plano: ok=%v avisos=%v erro=%s", r.Ok, r.Avisos, r.Erro)
	}
	w.avancar(900, func() bool { return p.D.Plano == nil })
	w.avancar(5)
	matchRE(t, ultimo(p, "plano"), "caiu 2 vezes")
	if n := len([]rune(ultimo(p, "plano"))); n > 120 { // a tela corta avisos mais longos
		t.Fatalf("o aviso tem %d letras e sairia cortado", n)
	}
	if p.D.Ouro >= 860 {
		t.Errorf("ouro depois de duas quedas: %d", p.D.Ouro)
	}
	if !w.mundo.Mapa.NaVila(p.X, p.Y) {
		t.Error("deveria ter renascido na vila")
	}
}

func TestValidacaoErrosDizemOAQueCorrigir(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Eva")
	erro := func(passos []Passo) string {
		r := w.mundo.IniciarPlano(p, plano(passos), "agente")
		if r.Ok {
			t.Fatalf("plano deveria falhar: %+v", passos)
		}
		return r.Erro
	}
	matchRE(t, erro([]Passo{{Acao: "coletar", Alvo: ptrStr("dragão")}}), "Opções: pinheiro")
	matchRE(t, erro([]Passo{{Acao: "coletar", Alvo: ptrStr("prata_lua")}}), "nível 20")
	matchRE(t, erro([]Passo{{Acao: "comprar", Item: ptrStr("coroa")}}), "mercadora só vende")
	matchRE(t, erro([]Passo{{Acao: "coletar", Alvo: ptrStr("constructor")}}), "não existe")
	if esquemaPlanoValido(Plano{Passos: []Passo{{Acao: "coletar", Alvo: ptrStr("cobre"), Quantidade: ptrInt(-5)}}}) {
		t.Error("quantidade -5 deveria falhar o esquema")
	}
}

func TestControleHumanoAssumeAgenteBloqueado(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Fabi")
	w.mundo.Conectar(p)
	p.AgenteEm = w.mundo.Agora
	w.mundo.IniciarPlano(p, plano([]Passo{
		{Acao: "coletar", Alvo: ptrStr("cobre"), Quantidade: ptrInt(5)},
	}), "agente")
	w.avancar(3)
	if w.mundo.Controle(p) != "a" {
		t.Errorf("controle: %s", w.mundo.Controle(p))
	}
	w.mundo.Mover(p, 1, 0)
	w.avancar(1)
	w.mundo.Mover(p, 0, 0)
	if p.D.Plano == nil || p.D.Plano.Situacao != "pausado" {
		t.Fatalf("plano deveria estar pausado: %+v", p.D.Plano)
	}
	matchRE(t, w.mundo.AgentePode(p), "humano assumiu")
	if w.mundo.Controle(p) != "h" {
		t.Errorf("controle depois de assumir: %s", w.mundo.Controle(p))
	}
	w.mundo.Retomar(p)
	if s := w.mundo.AgentePode(p); s != "" {
		t.Errorf("agente deveria poder agir: %q", s)
	}
	w.avancar(200, func() bool { return p.D.Plano == nil })
	matchRE(t, ultimo(p, "plano"), "concluído")
	w.mundo.PermitirAgente(p, false)
	matchRE(t, w.mundo.AgentePode(p), "desligou")
}

func TestAusenciaPlanoSegueEResumoNaVolta(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Gil")
	w.mundo.Conectar(p)
	w.mundo.IniciarPlano(p, plano([]Passo{
		{Acao: "coletar", Alvo: ptrStr("pinheiro"), Quantidade: ptrInt(20)},
	}, 0), "humano")
	w.mundo.Desconectar(p)
	w.avancar(400)
	if w.mundo.Jogadores[p.D.ID] == nil {
		t.Fatal("com plano, continua no mundo")
	}
	ativos, err := w.banco.ComPlanoAtivo()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(ativos, p.D.ID) {
		t.Error("conta com plano deveria constar em ComPlanoAtivo")
	}
	a := w.mundo.Conectar(p)
	if a == nil {
		t.Fatal("ausência nil")
	}
	if a.Itens["madeira_pinho"] <= 30 {
		t.Errorf("itens coletados na ausência: %d", a.Itens["madeira_pinho"])
	}
	if a.XP[PericiaCorte] <= 300 {
		t.Errorf("xp de corte na ausência: %d", a.XP[PericiaCorte])
	}
	w.mundo.Parar(p)
	w.mundo.Desconectar(p)
	w.avancar(200)
	if w.mundo.Jogadores[p.D.ID] != nil {
		t.Error("sem plano, sai do mundo")
	}
}

func TestEconomiaPrecoCaiERecupera(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Hugo")
	p.D.Mochila = map[string]int{"minerio_ferro": 60}
	antes := w.mundo.PrecoDeVenda("minerio_ferro")
	w.mundo.IniciarPlano(p, plano([]Passo{{Acao: "vender"}}), "agente")
	w.avancar(30, func() bool { return p.D.Plano == nil })
	if float64(p.D.Ouro-15) >= float64(60)*float64(antes)*0.8 {
		t.Errorf("vendeu caro demais: ouro %d, preço %d", p.D.Ouro, antes)
	}
	depois := w.mundo.PrecoDeVenda("minerio_ferro")
	if float64(depois) >= float64(antes)*0.65 {
		t.Errorf("preço não caiu: %d -> %d", antes, depois)
	}
	w.avancar(3600)
	if w.mundo.PrecoDeVenda("minerio_ferro") < int64(float64(antes)*0.95) {
		t.Errorf("preço não recuperou: %d -> %d", antes, w.mundo.PrecoDeVenda("minerio_ferro"))
	}
}

func TestChefeGrupoRecompensa(t *testing.T) {
	w := novoMundo(t)
	nomes := []string{"Kai", "Lia", "Max", "Nina"}
	time := make([]*Jogador, 0, len(nomes))
	for _, nome := range nomes {
		time = append(time, w.jogador(nome))
	}
	for _, p := range time {
		p.D.XP[PericiaCombate] = XpDoNivel(24)
		p.D.Vida = float64(w.mundo.VidaMaxima(p))
		p.D.Equipado = map[Slot]string{SlotArma: "espada_lua", SlotArmadura: "cota_lua"}
		p.D.Mochila = map[string]int{"pocao_vida": 10}
		w.mundo.IniciarPlano(p, plano([]Passo{
			{Acao: "ir", Alvo: ptrStr("ruinas")},
			{Acao: "cacar", Alvo: ptrStr("guardiao"), Quantidade: ptrInt(1)},
		}), "agente")
	}
	s := w.avancar(400, func() bool {
		for _, p := range time {
			if p.D.Plano != nil {
				return false
			}
		}
		return true
	})
	for _, p := range time {
		if p.Balanco.Abates["guardiao"] != 1 {
			t.Errorf("%s: abates guardião %d (%s, %.0fs)", p.D.Nome, p.Balanco.Abates["guardiao"], ultimo(p, "plano"), s)
		}
	}
	comSaque := 0
	for _, p := range time {
		if p.Balanco.Ouro > 60 {
			comSaque++
		}
	}
	if comSaque < 3 {
		t.Error("quem contribuiu recebeu saque")
	}
}

func TestGrimorioGuardaPlano(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Lina")
	if w.mundo.SalvarNoGrimorio(p, "x", nil).Ok {
		t.Error("sem plano terminado não deveria salvar")
	}
	for _, par := range [][2]string{{"a", "pao"}, {"b", "machado_tosco"}} {
		p.D.Ouro = 100
		w.mundo.IniciarPlano(p, planoNome(par[0], []Passo{
			{Acao: "comprar", Item: ptrStr(par[1]), Quantidade: ptrInt(1)},
		}), "agente")
		w.avancar(60, func() bool { return p.D.Plano == nil })
	}
	if !w.mundo.SalvarNoGrimorio(p, "a", nil).Ok {
		t.Error("salvar pelo nome")
	}
	if p.D.Grimorio["a"].Passos[0].Item == nil || *p.D.Grimorio["a"].Passos[0].Item != "pao" {
		t.Error("grimório 'a' deveria guardar a compra de pão")
	}
	if !w.mundo.SalvarNoGrimorio(p, "novo", nil).Ok {
		t.Error("salvar o mais recente")
	}
	if p.D.Grimorio["novo"].Passos[0].Item == nil || *p.D.Grimorio["novo"].Passos[0].Item != "machado_tosco" {
		t.Error("grimório 'novo' deveria guardar a compra de machado")
	}
}

// Issue 30: a rotina termina sozinha, o personagem sai da memória e o agente só volta depois.
func TestGrimorioGuardaPlanoConcluidoDepoisDeDescarregar(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Lina")
	id := p.D.ID
	p.D.Ouro = 100
	w.mundo.IniciarPlano(p, planoNome("Rotina", []Passo{
		{Acao: "comprar", Item: ptrStr("pao"), Quantidade: ptrInt(2)},
	}), "agente")
	w.avancar(400, func() bool { return w.mundo.Jogadores[id] == nil })
	if w.mundo.Jogadores[id] != nil {
		t.Fatal("o personagem deveria ter saído da memória")
	}
	p = w.mundo.Entrar(id)
	if p == nil || p.D.Plano != nil {
		t.Fatalf("deveria voltar sem plano ativo: %+v", p)
	}
	if r := w.mundo.SalvarNoGrimorio(p, "Rotina", nil); !r.Ok {
		t.Fatalf("salvar depois de recarregar: %s", r.Erro)
	}
	g := p.D.Grimorio["Rotina"]
	if len(g.Passos) != 1 || g.Passos[0].Acao != "comprar" || *g.Passos[0].Item != "pao" || *g.Passos[0].Quantidade != 2 {
		t.Errorf("passos guardados: %+v", g.Passos)
	}
}

// Uma ordem breve encerrada depois da rotina não apaga a rotina guardada.
func TestUltimoPlanoIgnoraOrdemBreve(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Lina")
	for _, x := range []struct {
		nome  string
		breve bool
	}{{"Rotina", false}, {"Ordem", true}} {
		p.D.Plano = &EstadoPlano{Plano: planoNome(x.nome, []Passo{{Acao: "esperar", Segundos: ptrInt(5)}}), Situacao: "rodando", Breve: x.breve}
		w.mundo.EncerrarPlano(p, "concluido", "Plano concluído.")
	}
	if u := p.D.UltimoPlano; u == nil || *u.Nome != "Rotina" {
		t.Errorf("último plano: %+v", u)
	}
}

func TestRaloDeOuroMochilaAmpliada(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Rui")
	w.mundo.Conectar(p)
	p.D.Ouro = 215
	w.mundo.IniciarPlano(p, plano([]Passo{{Acao: "ampliar_mochila"}}), "agente")
	w.avancar(30, func() bool { return p.D.Plano == nil })
	if w.mundo.Capacidade(p) != 80 {
		t.Errorf("capacidade: %d", w.mundo.Capacidade(p))
	}
	if p.D.Ouro != 65 {
		t.Errorf("ouro: %d", p.D.Ouro)
	}
	w.mundo.IniciarPlano(p, plano([]Passo{{Acao: "ampliar_mochila"}}), "agente")
	w.avancar(1)
	matchRE(t, ultimo(p, "plano"), "custa 500")
}
