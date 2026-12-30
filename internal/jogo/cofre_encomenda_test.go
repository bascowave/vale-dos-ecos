package jogo

import "testing"

// Itens anunciados já saíram do cofre: não ocupam lugar na hora de encomendar.
func TestAnuncioNaoOcupaEspacoDeEncomenda(t *testing.T) {
	b, m := novoMundoOnda2(t, false)
	p := criarJogadorOnda2(t, b, m, "Encomendador", 10)
	p.X, p.Y = m.Mapa.Nascimento.X, m.Mapa.Nascimento.Y
	p.D.Ouro = 1_000_000
	p.D.Mochila = map[string]int{}
	p.D.Cofre = map[string]int{"madeira_pinho": 1990}
	if r := m.Mercado.Anunciar(p, "madeira_pinho", 1990, 10); !r.Ok {
		t.Fatalf("Anunciar: %s", r.Erro)
	}
	preco, _ := FaixaDePreco("pao")
	if r := m.Mercado.Encomendar(p, "pao", 20, preco); !r.Ok {
		t.Fatalf("Encomendar: %s", r.Erro)
	}
	if e := m.Mercado.EspacoNoCofre(p); e != ESPACOS_COFRE-20 {
		t.Fatalf("EspacoNoCofre=%d, esperado %d", e, ESPACOS_COFRE-20)
	}
}
