package jogo

import (
	"testing"
)

func TestNovidadesConteudoEGrota(t *testing.T) {
	for _, id := range []string{"vara_tosca", "foice_ferro"} {
		if _, ok := ITENS[id]; !ok {
			t.Errorf("item ausente: %s", id)
		}
	}
	for _, c := range []string{"urso", "rondante"} {
		if _, ok := CRIATURAS[c]; !ok {
			t.Errorf("criatura ausente: %s", c)
		}
	}
	w := novoMundo(t)
	achouGrota := false
	for _, l := range LUGARES {
		if l.ID == "grota" {
			achouGrota = true
		}
	}
	if !achouGrota {
		t.Fatal("lugar grota ausente")
	}
	achouUrso, achouRondante := false, false
	for _, c := range w.mundo.Criaturas {
		if c.Tipo == "urso" {
			achouUrso = true
		}
		if c.Tipo == "rondante" {
			achouRondante = true
		}
	}
	if !achouUrso || !achouRondante {
		t.Fatalf("Grota sem monstros: urso=%v rondante=%v", achouUrso, achouRondante)
	}
}

func TestNovidadesChaoLargadoEExpiracao(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Derrubador")
	p.D.Mochila["madeira_pinho"] = 5
	if r := w.mundo.LargarItem(p, "madeira_pinho", ptrInt(2)); !r.Ok {
		t.Fatalf("LargarItem: %s", r.Erro)
	}
	if p.D.Mochila["madeira_pinho"] != 3 {
		t.Fatalf("mochila esperada 3, veio %d", p.D.Mochila["madeira_pinho"])
	}
	if len(p.D.Chao) != 1 || p.D.Chao[0].Item != "madeira_pinho" || p.D.Chao[0].N != 2 || !p.D.Chao[0].Largado {
		t.Fatalf("chão inesperado: %+v", p.D.Chao)
	}
	// Após DuraNoChao, o monte expira.
	w.mundo.Agora += DuraNoChao + 1000
	w.mundo.Tick(w.mundo.Agora)
	if len(p.D.Chao) != 0 {
		t.Fatalf("monte deveria ter expirado: %+v", p.D.Chao)
	}
}

func TestNovidadesTomarBreveRetomarEPrimeiros(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Humano")
	pl := plano([]Passo{{Acao: "esperar", Segundos: ptrInt(120)}})
	if r := w.mundo.IniciarPlano(p, pl, "agente"); !r.Ok {
		t.Fatalf("IniciarPlano: %s", r.Erro)
	}
	// Um plano curto (breve=true) interrompe o anterior e guarda em Interrompido.
	plBreve := plano([]Passo{{Acao: "esperar", Segundos: ptrInt(5)}})
	if r := w.mundo.IniciarPlano(p, plBreve, "humano", true); !r.Ok {
		t.Fatalf("IniciarPlano breve: %s", r.Erro)
	}
	if p.D.Interrompido == nil {
		t.Fatal("esperava plano anterior em Interrompido")
	}
	w.mundo.Tomar(p)
	if !p.Assumido {
		t.Fatal("Tomar deveria marcar Assumido")
	}
	w.mundo.Retomar(p)
	if p.Assumido {
		t.Fatal("Retomar deveria liberar Assumido")
	}
	// DispensarAgente encerra plano de agente e limpa Interrompido de agente.
	p.D.Interrompido = &EstadoPlano{Origem: "agente"}
	p.D.Plano = &EstadoPlano{Origem: "agente", Plano: pl, Situacao: "rodando"}
	w.mundo.DispensarAgente(p)
	if p.D.Plano != nil || p.D.Interrompido != nil {
		t.Fatalf("DispensarAgente deveria limpar planos de agente: plano=%v int=%v", p.D.Plano, p.D.Interrompido)
	}

	// Primeiro registra cada marco uma única vez.
	w.mundo.Primeiro(p, "contrato")
	w.mundo.Primeiro(p, "contrato")
	if p.D.Primeiros == nil || len(*p.D.Primeiros) != 1 || (*p.D.Primeiros)[0] != "contrato" {
		t.Fatalf("Primeiros inesperado: %+v", p.D.Primeiros)
	}
}

func TestNovidadesNPCProximidadeSanearIsolarEMercadoRollback(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Viajante")

	// Longe de Benedito (81,75) não aceita missão.
	porEntidade(w.mundo, p, 10, 10)
	if r := w.mundo.Contratos.AceitarMissao(p, "vila"); r.Ok {
		t.Fatal("não deveria aceitar missão longe do NPC")
	}
	// Perto de Benedito aceita.
	porEntidade(w.mundo, p, 81, 75)
	if r := w.mundo.Contratos.AceitarMissao(p, "vila"); !r.Ok {
		t.Fatalf("deveria aceitar missão perto de Benedito: %s", r.Erro)
	}

	// sanear limpa saldo negativo, item inexistente, quantidade zero e monte inválido.
	d := &DadosPersonagem{
		ID:      p.D.ID,
		Ouro:    -5,
		Mochila: map[string]int{"fantasma": 3, "madeira_pinho": 0, "pao": 2},
		Cofre:   map[string]int{"nada": 1},
		Chao:    []Monte{{ID: 1, Item: "invalido", N: 1}, {ID: 2, Item: "madeira_pinho", N: 0}, {ID: 3, Item: "madeira_pinho", N: 4}},
	}
	sanear(d)
	if d.Ouro != 0 || d.Mochila["pao"] != 2 || len(d.Mochila) != 1 || len(d.Cofre) != 0 || len(d.Chao) != 1 || d.Chao[0].Item != "madeira_pinho" {
		t.Fatalf("sanear incorreto: %+v", d)
	}

	// isolar recupera panic e incrementa Falhas.
	antes := w.mundo.Falhas
	w.mundo.isolar("teste", func() { panic("boom") })
	if w.mundo.Falhas != antes+1 {
		t.Fatalf("Falhas = %d, esperado %d", w.mundo.Falhas, antes+1)
	}

	// Rollback atômico do Mercado quando o banco falha.
	b2, err := Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	m2 := NewMundo(b2, &OpcoesMundo{Agora: 1_800_000_000_000, Sorte: CriarSorteio(9)})
	id, _, err := b2.CriarConta("Mercador", "senha-forte-1")
	if err != nil {
		t.Fatal(err)
	}
	v := m2.Entrar(id)
	liberarMercado(v)
	v.D.Ouro = 100
	v.D.Mochila["madeira_pinho"] = 5
	res := m2.Mercado.Anunciar(v, "madeira_pinho", 2, 10)
	if !res.Ok {
		t.Fatalf("Anunciar: %s", res.Erro)
	}
	fechado, ok := res.Valor.(Fechado)
	if !ok || fechado.ID == nil {
		t.Fatalf("esperava oferta aberta: %+v", res.Valor)
	}
	ouroAntes := v.D.Ouro
	toraAntes := v.D.Mochila["madeira_pinho"]
	cofreAntes := v.D.Cofre["madeira_pinho"]
	// Fecha o SQLite para forçar erro de gravação em Cancelar.
	_ = b2.Fechar()
	rCanc := m2.Mercado.Cancelar(v, *fechado.ID)
	if rCanc.Ok {
		t.Fatal("Cancelar deveria falhar com banco fechado")
	}
	if v.D.Ouro != ouroAntes || v.D.Mochila["madeira_pinho"] != toraAntes || v.D.Cofre["madeira_pinho"] != cofreAntes {
		t.Fatalf("estado em memória deveria ter sido desfeito: ouro=%d/%d mochila=%d/%d cofre=%d/%d",
			v.D.Ouro, ouroAntes, v.D.Mochila["madeira_pinho"], toraAntes, v.D.Cofre["madeira_pinho"], cofreAntes)
	}
}
