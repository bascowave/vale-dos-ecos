package jogo

import "testing"

func nochao(p *Jogador, item string) int {
	n := 0
	for _, s := range p.D.Chao {
		if s.Item == item {
			n += s.N
		}
	}
	return n
}

// Anúncio vencido devolve tudo ao cofre, mesmo acima do limite, sem criar nem perder itens.
func TestAnuncioVencidoComCofreCheioNaoMudaOTotal(t *testing.T) {
	for _, offline := range []bool{false, true} {
		nome := "online"
		if offline {
			nome = "offline"
		}
		t.Run(nome, func(t *testing.T) {
			b, m := novoMundoOnda2(t, false)
			p := criarJogadorOnda2(t, b, m, "Vencido"+nome, 10)
			p.X, p.Y = m.Mapa.Nascimento.X, m.Mapa.Nascimento.Y
			p.D.Cofre = map[string]int{"pao": ESPACOS_COFRE}
			p.D.Mochila = map[string]int{"madeira_pinho": 20}
			if r := m.Mercado.Anunciar(p, "madeira_pinho", 20, 10); !r.Ok {
				t.Fatalf("Anunciar: %s", r.Erro)
			}
			p.D.Mochila = map[string]int{"pao": m.Capacidade(p)}
			conta := p.D.ID
			m.SalvarTudo()
			if offline {
				m.Retirar(conta)
			}
			m.Agora += PRAZO_ANUNCIO + 60_000
			m.Mercado.vencerEm = 0
			m.Mercado.Tick()

			d := p.D
			if offline {
				var err error
				if d, err = b.CarregarPersonagem(conta); err != nil {
					t.Fatal(err)
				}
			}
			if d.Cofre["madeira_pinho"] != 20 || d.Mochila["madeira_pinho"] != 0 {
				t.Fatalf("itens vencidos: cofre=%d mochila=%d, esperado 20 e 0", d.Cofre["madeira_pinho"], d.Mochila["madeira_pinho"])
			}
		})
	}
}

// Mochila já acima do limite: ganhar 1 item cria exatamente 1.
func TestMochilaAcimaDoLimiteNaoMultiplica(t *testing.T) {
	b, m := novoMundoOnda2(t, false)
	p := criarJogadorOnda2(t, b, m, "Lotado", 10)
	p.D.Mochila = map[string]int{"pao": m.Capacidade(p) + 30}
	p.D.Chao = nil
	if e := m.Espaco(p); e != 0 {
		t.Fatalf("Espaco=%d, esperado 0", e)
	}
	if v := m.receberOuDeixar(p, "madeira_pinho", 1, p.X, p.Y); v != 0 {
		t.Fatalf("receberOuDeixar=%d, esperado 0", v)
	}
	if n := p.D.Mochila["madeira_pinho"] + nochao(p, "madeira_pinho"); n != 1 {
		t.Fatalf("há %d itens, esperado 1", n)
	}
	if v := m.receber(p, "madeira_pinho", -5); v != 0 {
		t.Fatalf("receber(-5)=%d, esperado 0", v)
	}
}
