package jogo

import (
	"testing"
)

func partidaBase() Partida {
	return Partida{
		XP:         map[Pericia]int{},
		Mochila:    map[string]int{},
		Cofre:      map[string]int{},
		Chao:       map[string]int{},
		Equipado:   map[Slot]string{},
		Ouro:       50,
		Capacidade: 20,
		Instintos:  Instintos{CurarAbaixo: 50, FugirAbaixo: 25, MochilaCheia: "depositar", Revidar: true, Esquivar: true},
		Encomendas: map[string]bool{},
	}
}

func temTipoAviso(lista []Conferido, tipo TipoAviso) bool {
	for _, c := range lista {
		if c.Tipo == tipo {
			return true
		}
	}
	return false
}

func TestConferirSequenciaPreRequisitos(t *testing.T) {
	// Coletar antes de fabricar satisfaz o material exigido pelo passo seguinte.
	pl := plano([]Passo{
		{Acao: "coletar", Alvo: ptrStr("cobre"), Quantidade: ptrInt(2)},
		{Acao: "fabricar", Item: ptrStr("barra_cobre"), Quantidade: ptrInt(1)},
	})
	d := partidaBase()
	d.Equipado[SlotPicareta] = "picareta_tosca"
	res := ConferirSequencia(pl, d)
	if temTipoAviso(res, AvisoImpossivel) {
		t.Fatalf("coletar -> fabricar não deveria ser impossível: %+v", res)
	}

	// Fabricar sem material e sem passo anterior vira impossivel.
	semMat := plano([]Passo{{Acao: "fabricar", Item: ptrStr("barra_cobre"), Quantidade: ptrInt(1)}})
	res = ConferirSequencia(semMat, partidaBase())
	if !temTipoAviso(res, AvisoImpossivel) {
		t.Fatalf("esperava impossivel por falta de material: %+v", res)
	}

	// Ouro insuficiente para comprar -> impossivel.
	compraCara := plano([]Passo{{Acao: "comprar", Item: ptrStr("pao"), Quantidade: ptrInt(100)}})
	dPobre := partidaBase()
	dPobre.Ouro = 1
	res = ConferirSequencia(compraCara, dPobre)
	if !temTipoAviso(res, AvisoImpossivel) {
		t.Fatalf("esperava impossivel por falta de ouro: %+v", res)
	}

	// Venda aberta torna o teto de ouro infinito -> não deve bloquear como impossivel.
	dVenda := partidaBase()
	dVenda.Ouro = 1
	dVenda.VendasAbertas = true
	res = ConferirSequencia(compraCara, dVenda)
	if temTipoAviso(res, AvisoImpossivel) {
		t.Fatalf("com venda aberta não deveria ser impossivel: %+v", res)
	}
	if !temTipoAviso(res, AvisoCondicional) {
		t.Fatalf("esperava condicional com venda aberta: %+v", res)
	}

	// Encomenda aberta libera item condicional para fabricar.
	dEnc := partidaBase()
	dEnc.Encomendas["tora"] = true
	res = ConferirSequencia(semMat, dEnc)
	if temTipoAviso(res, AvisoImpossivel) {
		t.Fatalf("com encomenda aberta não deveria ser impossivel: %+v", res)
	}
	if !temTipoAviso(res, AvisoCondicional) {
		t.Fatalf("esperava condicional com encomenda aberta: %+v", res)
	}

	// Sem ferramenta / nível insuficiente para ferro -> impossivel.
	mineraFerro := plano([]Passo{{Acao: "coletar", Alvo: ptrStr("ferro"), Quantidade: ptrInt(1)}})
	res = ConferirSequencia(mineraFerro, partidaBase())
	if !temTipoAviso(res, AvisoImpossivel) {
		t.Fatalf("esperava impossivel por nível de mineração: %+v", res)
	}

	// Guardavel separa recursos/materiais de comidas/equipamentos.
	if !Guardavel("tora") {
		t.Error("tora deveria ser guardável")
	}
	if Guardavel("pao") {
		t.Error("pao não deveria ser guardável")
	}
}

func TestConferirSequenciaInterrompeERisco(t *testing.T) {
	// Comprar mais do que cabe na mochila -> interrompe (faz parte) ou aviso.
	d := partidaBase()
	d.Ouro = 5000
	d.Capacidade = 2
	d.Instintos.MochilaCheia = "parar"
	pl := plano([]Passo{{Acao: "coletar", Alvo: ptrStr("pinheiro"), Quantidade: ptrInt(10)}})
	res := ConferirSequencia(pl, d)
	if len(res) == 0 {
		t.Fatalf("esperava aviso de mochila cheia/parar: %+v", res)
	}
	// ConferirPlano via Mundo detecta alvo fora da guarda.regioes e acima do nível.
	w := novoMundo(t)
	p := w.jogador("Conf")
	g := &Guarda{Regioes: []string{"vila"}, AcimaDoNivel: 1, ComidaAlvo: 10, SemComida: "voltar"}
	plReg := plano([]Passo{{Acao: "cacar", Alvo: ptrStr("urso"), Quantidade: ptrInt(1)}})
	plReg.Guarda = g
	_, erros, avisos, conf := w.mundo.ConferirPlano(p, plReg)
	if len(erros) == 0 && len(avisos) == 0 && len(conf) == 0 {
		t.Fatal("esperava erros ou avisos para urso fora da vila")
	}
}
