package jogo

import (
	"errors"
	"testing"
)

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

func TestMoradoresVenderFalhaFechada(t *testing.T) {
	a := novoMundo(t)
	povo := NewMoradores(a.mundo, a.banco, 1)
	povo.Pensar()
	var p *Jogador
	for _, j := range a.mundo.Jogadores {
		p = j
	}
	porEntidade(a.mundo, p, a.mundo.Mapa.Nascimento.X, a.mundo.Mapa.Nascimento.Y)
	p.D.Cofre["madeira_pinho"] = 60

	if _, err := a.banco.DB.Exec(`ALTER TABLE ofertas RENAME TO ofertas_tmp`); err != nil {
		t.Fatalf("renomear ofertas: %v", err)
	}
	povo.vender(p)
	if _, err := a.banco.DB.Exec(`ALTER TABLE ofertas_tmp RENAME TO ofertas`); err != nil {
		t.Fatalf("restaurar ofertas: %v", err)
	}
	if p.D.Cofre["madeira_pinho"] != 60 {
		t.Fatalf("vender alterou cofre mesmo com falha ao ler ofertas: %d", p.D.Cofre["madeira_pinho"])
	}
	ofertas, err := a.banco.OfertasDe(p.D.ID)
	if err != nil {
		t.Fatalf("OfertasDe: %v", err)
	}
	if len(ofertas) != 0 {
		t.Fatalf("vender não deveria anunciar quando OfertasDe falha: %+v", ofertas)
	}
}

func TestDesconectarEPodeSairSemGravacaoDupla(t *testing.T) {
	a := novoMundo(t)
	p := a.jogador("Solo")
	a.mundo.Conectar(p)
	p.D.Plano = nil

	salvamentos := 0
	a.banco.setAntesSalvar(func(_ int64) error {
		salvamentos++
		return nil
	})

	a.mundo.Desconectar(p)
	if salvamentos != 1 {
		t.Fatalf("Desconectar deveria salvar 1 vez, salvou %d", salvamentos)
	}
	a.mundo.Tick(a.mundo.Agora + TICK)
	if a.mundo.Jogadores[p.D.ID] != nil {
		t.Fatal("jogador desconectado sem plano deveria sair no Tick")
	}
	if salvamentos != 1 {
		t.Fatalf("podeSair não deveria regravar ficha limpa (esperado 1, obteve %d)", salvamentos)
	}

	// Falha transitória em Desconectar mantém DBSujo=true e podeSair grava novamente.
	a2 := novoMundo(t)
	p2 := a2.jogador("Retenta")
	a2.mundo.Conectar(p2)
	p2.D.Plano = nil
	p2.D.Ouro = 777
	tentativas := 0
	a2.banco.setAntesSalvar(func(_ int64) error {
		tentativas++
		if tentativas == 1 {
			return errors.New("falha simulada")
		}
		return nil
	})

	a2.mundo.Desconectar(p2)
	if !p2.DBSujo {
		t.Fatal("DBSujo deveria continuar true após falha no Desconectar")
	}
	a2.mundo.Tick(a2.mundo.Agora + TICK)
	if tentativas != 2 {
		t.Fatalf("podeSair deveria regravar após falha no Desconectar (esperado 2, obteve %d)", tentativas)
	}
	d, err := a2.banco.CarregarPersonagem(p2.D.ID)
	if err != nil || d == nil || d.Ouro != 777 {
		t.Fatalf("dados perdidos após retentativa em podeSair: d=%+v err=%v", d, err)
	}
}

func TestFeitosLimpaVivosAoSair(t *testing.T) {
	b := abrirTeste(t)
	a := novoMundoFeitos(t, b, 7, FaseMostrar, false)
	p := a.jogador("Viajante")
	a.mundo.Conectar(p)
	_ = a.mundo.Feitos.vivo(p)
	if a.mundo.Feitos.vivos[p] == nil {
		t.Fatal("esperava entrada em Feitos.vivos enquanto online")
	}

	a.mundo.Desconectar(p)
	a.mundo.Tick(a.mundo.Agora + TICK)
	if a.mundo.Jogadores[p.D.ID] != nil {
		t.Fatal("esperava saída do jogador")
	}
	if a.mundo.Feitos.vivos[p] != nil {
		t.Fatal("Feitos.vivos manteve referência do jogador após saída (vazamento de memória)")
	}

	// Com conquista pendente em aGravar, Saiu aguarda Fechar() gravar e limpa vivos em seguida.
	p2 := a.jogador("Conquistador")
	a.mundo.Conectar(p2)
	v2 := a.mundo.Feitos.vivo(p2)
	v2.pendentes["coleta_cobre_3"] = pendenciaFeito{em: a.mundo.Agora}
	a.mundo.Feitos.aGravar[p2] = true
	a.mundo.Desconectar(p2)
	a.mundo.Tick(a.mundo.Agora + TICK)
	if a.mundo.Jogadores[p2.D.ID] != nil {
		t.Fatal("esperava saída de p2")
	}
	if a.mundo.Feitos.vivos[p2] != nil {
		t.Fatal("Feitos.vivos deveria ser limpo após Fechar() processar p2")
	}
}
