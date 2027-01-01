package jogo

import "testing"

func TestMoradorNaoExpulsoPorAusencia(t *testing.T) {
	a := novoMundo(t)
	povo := NewMoradores(a.mundo, a.banco, 3)
	povo.Pensar()

	if len(a.mundo.Jogadores) != 3 {
		t.Fatalf("esperava 3 moradores online após Pensar, obteve %d", len(a.mundo.Jogadores))
	}

	// Avança além do limite de ausência sem WebSocket nem ação de agente.
	a.mundo.Agora += limiteAusencia + 60_000
	var amostra *Jogador
	for _, p := range a.mundo.Jogadores {
		amostra = p
		exigir(t, p.D.Plano != nil, "morador deveria ter plano ativo")
		exigir(t, !a.mundo.podeSair(p), "morador com plano não pode sair por ausência")
	}

	a.mundo.Tick(a.mundo.Agora + TICK)
	if len(a.mundo.Jogadores) != 3 {
		t.Fatalf("moradores foram expulsos no Tick: ficaram %d", len(a.mundo.Jogadores))
	}
	for _, p := range a.mundo.Jogadores {
		exigir(t, p.D.Plano != nil, "morador perdeu o plano no Tick")
	}

	// Mesmo sem plano (janela entre terminar um plano e o próximo Pensar), não sai do mundo.
	amostra.D.Plano = nil
	exigir(t, !a.mundo.podeSair(amostra), "morador sem plano também não pode sair")
	a.mundo.Tick(a.mundo.Agora + TICK)
	if a.mundo.Jogadores[amostra.D.ID] == nil {
		t.Fatal("morador sem plano foi removido no Tick")
	}

	povo.Pensar()
	exigir(t, amostra.D.Plano != nil, "morador sem plano deveria receber novo plano ao pensar")
}

func TestNewMoradoresRespeitaQuantosEZero(t *testing.T) {
	a := novoMundo(t)
	povo4 := NewMoradores(a.mundo, a.banco, 4)
	povo4.Pensar()
	if len(a.mundo.Jogadores) != 4 || len(a.mundo.Moradores) != 4 {
		t.Fatalf("quantos=4: jogadores=%d moradores=%d", len(a.mundo.Jogadores), len(a.mundo.Moradores))
	}

	povo2 := NewMoradores(a.mundo, a.banco, 2)
	if len(a.mundo.Jogadores) != 2 || len(a.mundo.Moradores) != 4 {
		t.Fatalf("quantos=2: jogadores=%d moradores=%d", len(a.mundo.Jogadores), len(a.mundo.Moradores))
	}
	povo2.Pensar()
	if len(a.mundo.Jogadores) != 2 {
		t.Fatalf("quantos=2 após Pensar: jogadores=%d", len(a.mundo.Jogadores))
	}

	povo0 := NewMoradores(a.mundo, a.banco, 0)
	if len(a.mundo.Jogadores) != 0 || len(a.mundo.Moradores) != 4 {
		t.Fatalf("quantos=0: jogadores=%d moradores=%d", len(a.mundo.Jogadores), len(a.mundo.Moradores))
	}
	povo0.Pensar()
	if len(a.mundo.Jogadores) != 0 {
		t.Fatalf("quantos=0 após Pensar: jogadores=%d", len(a.mundo.Jogadores))
	}

	povoNeg := NewMoradores(a.mundo, a.banco, -1)
	povoNeg.Pensar()
	if len(a.mundo.Jogadores) != 0 || len(a.mundo.Moradores) != 4 {
		t.Fatalf("quantos=-1 após Pensar: jogadores=%d moradores=%d", len(a.mundo.Jogadores), len(a.mundo.Moradores))
	}
}

func TestMoradoresVenderReaproveitaOfertasERespeitaTeto(t *testing.T) {
	a := novoMundo(t)
	povo := NewMoradores(a.mundo, a.banco, 1)
	povo.Pensar()

	var p *Jogador
	for _, j := range a.mundo.Jogadores {
		p = j
	}
	if p == nil {
		t.Fatal("esperava 1 morador online")
	}

	porEntidade(a.mundo, p, a.mundo.Mapa.Nascimento.X, a.mundo.Mapa.Nascimento.Y)
	exigir(t, a.mundo.Mapa.NaVila(p.X, p.Y), "nascimento deveria ficar na vila")

	p.D.Cofre["madeira_pinho"] = 60
	p.D.Cofre["madeira_carvalho"] = 60
	p.D.Cofre["madeira_aroeira"] = 60
	p.D.Cofre["minerio_cobre"] = 60

	if r := a.mundo.Mercado.Anunciar(p, "madeira_pinho", 5, 4); !r.Ok {
		t.Fatalf("anúncio inicial falhou: %s", r.Erro)
	}

	// 1ª chamada: anuncia madeira_aroeira (não duplica madeira_pinho).
	povo.vender(p)
	// 2ª chamada: anuncia madeira_carvalho (atinge o teto de 3 vendas abertas).
	povo.vender(p)
	// 3ª chamada: respeita o teto e não anuncia minerio_cobre.
	povo.vender(p)

	ofertas, err := a.banco.OfertasDe(p.D.ID)
	if err != nil {
		t.Fatalf("OfertasDe: %v", err)
	}
	if len(ofertas) != 3 {
		t.Fatalf("esperava 3 vendas abertas, obteve %d: %+v", len(ofertas), ofertas)
	}
	itens := map[string]int64{}
	for _, o := range ofertas {
		if o.Lado != LadoVenda {
			t.Fatalf("esperava apenas vendas, obteve %+v", o)
		}
		itens[o.Item] += o.Quantidade
	}
	if itens["madeira_pinho"] != 5 || itens["madeira_aroeira"] == 0 || itens["madeira_carvalho"] == 0 || itens["minerio_cobre"] != 0 {
		t.Fatalf("itens anunciados inesperados: %+v", itens)
	}

	abertas := povo.vendasAbertas(p)
	if abertas["madeira_pinho"] != 5 || abertas["madeira_aroeira"] != itens["madeira_aroeira"] || abertas["madeira_carvalho"] != itens["madeira_carvalho"] {
		t.Fatalf("vendasAbertas divergiu: %+v vs %+v", abertas, itens)
	}
}
