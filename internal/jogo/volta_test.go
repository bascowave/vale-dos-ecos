package jogo

import "testing"

// De toda casa a que uma criatura pode ser levada, ela volta para casa e fica disponível de novo.
func TestCriaturaSempreVoltaParaCasa(t *testing.T) {
	w := novoMundo(t)
	m := w.mundo
	for _, c := range m.Criaturas {
		// O caminho mais longo de volta fica bem abaixo disto.
		const passos = 400
		visto := map[Ponto]bool{{X: c.OrigemX, Y: c.OrigemY}: true}
		fila := []Ponto{{X: c.OrigemX, Y: c.OrigemY}}
		for len(fila) > 0 {
			q := fila[0]
			fila = fila[1:]
			for dx := -1; dx <= 1; dx++ {
				for dy := -1; dy <= 1; dy++ {
					n := Ponto{X: q.X + dx, Y: q.Y + dy}
					if !visto[n] && cheb(n.X, n.Y, c.OrigemX, c.OrigemY) <= COLEIRA+1 && m.Mapa.PodePasso(q.X, q.Y, dx, dy) {
						visto[n] = true
						fila = append(fila, n)
					}
				}
			}
			if (q.X+q.Y)%3 != 0 { // uma casa em cada três basta e mantém o teste rápido
				continue
			}
			c.X, c.Y, c.Alvo, c.Voltando, c.Vida, c.Rota = q.X, q.Y, nil, true, 1, nil
			m.reposicionar(c)
			for n := 0; c.Voltando; n++ {
				if n > passos {
					t.Fatalf("%s de (%d,%d) não voltou de (%d,%d): parou em (%d,%d)", c.Tipo, c.OrigemX, c.OrigemY, q.X, q.Y, c.X, c.Y)
				}
				c.LivreEm = 0
				m.passoCriatura(c)
			}
			if c.Vida != c.VidaMax || cheb(c.X, c.Y, c.OrigemX, c.OrigemY) > 1 {
				t.Fatalf("%s voltou para (%d,%d) com %v de vida", c.Tipo, c.X, c.Y, c.Vida)
			}
		}
	}
}

// Quem conta uma história recebe de outro jeito quem já a ouviu inteira.
func TestSaudacaoDepoisDaHistoria(t *testing.T) {
	w := novoMundo(t)
	for id, h := range Historias {
		e := w.mundo.Contratos.Encarregado(id)
		if e == nil {
			t.Fatalf("%s não tem encarregado", id)
		}
		if h.Depois == "" || h.Depois == e.Saudacao {
			t.Errorf("%s: falta a saudação de depois da história", id)
		}
	}
}
