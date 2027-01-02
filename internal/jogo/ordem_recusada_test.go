package jogo

import "testing"

// Um clique que o jogo recusa não dá nada para o personagem fazer: não pode tirar a proteção de quem está em guarda.
func TestOrdemRecusadaNaoDesligaAGuarda(t *testing.T) {
	arvoreAlta := func(m *Mundo, p *Jogador) string {
		for id, e := range m.Entidades {
			if n, ok := e.(*NoRecurso); ok {
				if r := RECURSOS[n.Tipo]; m.Nivel(p, r.Pericia) < r.Nivel {
					return id
				}
			}
		}
		t.Fatal("não há recurso acima do nível")
		return ""
	}
	semCaminho := func(m *Mundo, p *Jogador) (int, int) {
		for y := 0; y < m.Mapa.Lado; y++ {
			for x := 0; x < m.Mapa.Lado; x++ {
				if !m.Mapa.Livre(x, y) && m.Mapa.Caminho(p.X, p.Y, x, y, 1) == nil {
					return x, y
				}
			}
		}
		t.Fatal("não há ponto sem caminho")
		return 0, 0
	}
	encher := func(m *Mundo, p *Jogador) {
		p.D.Mochila["pedra"] += m.Espaco(p)
		if m.Espaco(p) != 0 {
			t.Fatal("a mochila não encheu")
		}
	}
	for nome, ordem := range map[string]func(*Mundo, *Jogador){
		"casa onde já está": func(m *Mundo, p *Jogador) { m.IrPara(p, p.X, p.Y) },
		"monte com a mochila cheia": func(m *Mundo, p *Jogador) {
			encher(m, p)
			p.D.Chao = []Monte{{ID: 1, Item: "pedra", N: 1, X: p.X + 2, Y: p.Y, Ate: m.Agora + 600_000}}
			m.Mirar(p, "s1")
		},
		"recurso com a mochila cheia": func(m *Mundo, p *Jogador) {
			encher(m, p)
			for id, e := range m.Entidades {
				if n, ok := e.(*NoRecurso); ok && m.Nivel(p, RECURSOS[n.Tipo].Pericia) >= RECURSOS[n.Tipo].Nivel {
					m.Mirar(p, id)
					return
				}
			}
			t.Fatal("não há recurso do nível")
		},
		"recurso acima do nível": func(m *Mundo, p *Jogador) { m.Mirar(p, arvoreAlta(m, p)) },
		"ponto sem caminho":      func(m *Mundo, p *Jogador) { x, y := semCaminho(m, p); m.IrPara(p, x, y) },
	} {
		w, p := pararNaLuta(t, "lobo", 0.4, func(m *Mundo, p *Jogador) {
			m.PararPeloAgente(p)
			p.D.Fuga = true
			ordem(m, p)
		})
		if !p.D.EmGuarda || !p.D.Fuga {
			t.Errorf("%s: guarda=%v fuga=%v", nome, p.D.EmGuarda, p.D.Fuga)
		}
		w.avancar(float64(TICK) / 1000)
		if p.D.Mochila["dourado_assado"] != 9 {
			t.Errorf("%s: não se curou", nome)
		}
		p.D.EmGuarda, p.D.Fuga = false, true
		ordem(w.mundo, p)
		if p.D.EmGuarda || p.D.Fuga {
			t.Errorf("%s: sem guarda, a recusa não liga nada: guarda=%v fuga=%v", nome, p.D.EmGuarda, p.D.Fuga)
		}
	}
}

func TestOrdemAceitaDesligaAGuarda(t *testing.T) {
	_, p := pararNaLuta(t, "lobo", 0.4, func(m *Mundo, p *Jogador) {
		m.PararPeloAgente(p)
		m.IrPara(p, m.Mapa.Nascimento.X, m.Mapa.Nascimento.Y)
	})
	if p.D.EmGuarda || len(p.Rota) == 0 {
		t.Errorf("guarda=%v rota=%d", p.D.EmGuarda, len(p.Rota))
	}
}

// A tela só anuncia a guarda enquanto ela vale: fora de lugar seguro, de pé e sem plano rodando.
func TestMarcaDaGuarda(t *testing.T) {
	w, p := pararNaLuta(t, "lobo", 1, pararAgente)
	m := w.mundo
	if m.flagsDe(p)&FlagGuarda == 0 {
		t.Fatal("em guarda no campo, deveria marcar")
	}
	w.avancar(float64(TICK) / 1000)
	if p.ultimasFlags&FlagGuarda == 0 {
		t.Error("a mudança não chegou à tela")
	}
	x, y := p.X, p.Y
	porEntidade(m, p, m.Mapa.Nascimento.X, m.Mapa.Nascimento.Y)
	if m.flagsDe(p)&FlagGuarda != 0 {
		t.Error("na vila não há do que se defender")
	}
	porEntidade(m, p, x, y)
	p.RenasceEm = m.Agora + 1000
	if m.flagsDe(p)&FlagGuarda != 0 {
		t.Error("caído não está em guarda")
	}
	p.RenasceEm = 0
	m.Tomar(p)
	if m.flagsDe(p)&FlagGuarda != 0 {
		t.Error("assumir apaga a marca")
	}
}
