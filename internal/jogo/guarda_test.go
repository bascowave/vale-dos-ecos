package jogo

import (
	"encoding/json"
	"testing"
)

func TestGuardaPadroesEValidacao(t *testing.T) {
	var g Guarda
	if err := json.Unmarshal([]byte(`{"acima_do_nivel":0,"comida_minima":0}`), &g); err != nil {
		t.Fatal(err)
	}
	if g.AcimaDoNivel != 0 || g.ComidaMinima != 0 || g.ComidaAlvo != 10 || g.SemComida != "voltar" {
		t.Fatalf("padrões/zeros incorretos: %+v", g)
	}
	if err := ValidarGuarda(&g); err != nil {
		t.Fatalf("guarda válida recusada: %v", err)
	}
	invalidas := []Guarda{
		{Regioes: []string{}, AcimaDoNivel: 3, ComidaAlvo: 10, SemComida: "voltar"},
		{Regioes: []string{"a", "b", "c", "d", "e", "f", "g"}, AcimaDoNivel: 3, ComidaAlvo: 10, SemComida: "voltar"},
		{AcimaDoNivel: NIVEL_MAXIMO + 1, ComidaAlvo: 10, SemComida: "voltar"},
		{AcimaDoNivel: 3, ComidaAlvo: 0, SemComida: "voltar"},
		{AcimaDoNivel: 3, ComidaAlvo: 10, SemComida: "fugir"},
	}
	for i, inv := range invalidas {
		if err := ValidarGuarda(&inv); err == nil {
			t.Errorf("guarda inválida #%d aceita: %+v", i, inv)
		}
	}
}

func TestGuardaAbastecerEVoltar(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Cauteloso")
	p.D.Ouro = 100
	pl := plano([]Passo{{Acao: "esperar", Segundos: ptrInt(30)}})
	pl.Guarda = &Guarda{
		AcimaDoNivel:    3,
		ComidaMinima:    2,
		ComidaAlvo:      4,
		OrcamentoComida: 50,
		SemComida:       "voltar",
	}
	r := w.mundo.IniciarPlano(p, pl, "agente")
	if !r.Ok {
		t.Fatalf("IniciarPlano: %s", r.Erro)
	}
	// Esvazia comida e aciona abastecer na vila.
	p.D.Mochila = map[string]int{}
	p.D.Cofre = map[string]int{}
	if !w.mundo.abastecer(p, p.D.Plano, pl.Guarda) {
		t.Fatal("abastecer deveria agir sem comida")
	}
	// Avança para ver o personagem comprar comida ou sinalizar sem comida dentro do orçamento.
	w.avancar(20, func() bool { return p.D.Mochila["pao"] > 0 || p.D.Plano == nil || p.D.Plano.SemComida })
	if p.D.Plano != nil && p.D.Plano.GastoComida > pl.Guarda.OrcamentoComida {
		t.Fatalf("gastou acima do orçamento: %d > %d", p.D.Plano.GastoComida, pl.Guarda.OrcamentoComida)
	}

	// Sem ouro e sem comida com sem_comida="continuar" não encerra o plano.
	p2 := w.jogador("Teimoso")
	p2.D.Ouro = 0
	p2.D.Mochila = map[string]int{}
	p2.D.Cofre = map[string]int{}
	pl2 := plano([]Passo{{Acao: "esperar", Segundos: ptrInt(60)}})
	pl2.Guarda = &Guarda{
		AcimaDoNivel:    3,
		ComidaMinima:    3,
		ComidaAlvo:      5,
		OrcamentoComida: 0,
		SemComida:       "continuar",
	}
	if r2 := w.mundo.IniciarPlano(p2, pl2, "agente"); !r2.Ok {
		t.Fatalf("IniciarPlano p2: %s", r2.Erro)
	}
	w.mundo.abastecer(p2, p2.D.Plano, pl2.Guarda)
	if p2.D.Plano == nil {
		t.Fatal("sem_comida=continuar não deveria encerrar o plano")
	}
}

func TestGuardaMascaraERecuo(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Desviador")
	g := &Guarda{AcimaDoNivel: 0, ComidaAlvo: 10, SemComida: "voltar"}
	m := w.mundo.mascara(w.mundo.tetoDa(p, g))
	if len(m) == 0 {
		t.Fatal("máscara de perigo vazia")
	}
	// Verifica que a máscara marca ao menos uma célula de criatura acima do nível 1.
	marcadas := 0
	for _, b := range m {
		if b != 0 {
			marcadas++
		}
	}
	if marcadas == 0 {
		t.Fatal("esperava células perigosas marcadas acima do nível 1")
	}
	// Verifica que rotaSegura devolve rota válida dentro da própria vila.
	rota := w.mundo.rotaSegura(p, p.X+1, p.Y, 0, true)
	if len(rota) == 0 {
		t.Fatal("rotaSegura curta dentro da vila não deveria falhar")
	}
	if maxRecuos != 3 {
		t.Fatalf("maxRecuos = %d, esperado 3", maxRecuos)
	}
}
