package jogo

import "testing"

// novaMina abre uma sala da Mina Congelada só com pessoas e começa a luta com a chefe parada e nenhum golpe marcado.
func novaMina(t *testing.T, seed uint32, n, nivel int) (*salaTeste, *lutaMina) {
	t.Helper()
	s := novoVale(t, seed, n, nivel)
	s.agrupar(s.p...)
	e := s.m.Masmorra.Portas[2].Entrada
	for i, p := range s.p {
		s.m.Masmorra.levar(p, e.X, e.Y)
		s.entrar(p)
		if i == 0 {
			s.cv.EscolherTime(p, 1)
		}
	}
	l, ok := s.cv.luta.(*lutaMina)
	if !ok || s.cv.Chefe.Tipo != LANTERNEIRA {
		t.Fatal("a entrada das Minas Altas leva à Mina Congelada")
	}
	s.cv.Comecar(s.p[0])
	s.cv.Chefe.LivreEm = 1 << 60
	l.xadrezEm, l.avalancheEm, l.apagaoEm = 1<<60, 1<<60, 1<<60
	return s, l
}

func (s *salaTeste) por(p *Jogador, x, y int) {
	p.X, p.Y, p.Dur = s.cv.Sala.X+x, s.cv.Sala.Y+y, 0
	s.m.reposicionar(p)
}

func TestMinaEntradaESalas(t *testing.T) {
	s := novoVale(t, 61, 1, 20)
	mm, n := s.m.Masmorra, s.m.Mapa.Nascimento
	mina := mm.Portas[2]
	if s.m.Mapa.Caminho(n.X, n.Y, mina.Entrada.X, mina.Entrada.Y) == nil {
		t.Fatal("não dá para chegar à entrada a pé")
	}
	for i, a := range mm.Portas {
		if s.m.Mapa.Caminho(n.X, n.Y, a.Sala.X+3, a.Sala.Y+3) != nil {
			t.Fatalf("dá para chegar a pé à sala de %s", a.modelo.Nome)
		}
		for y := a.Sala.Y; y < a.Sala.Y+SALA_ALTURA; y++ {
			for x := a.Sala.X; x < a.Sala.X+SALA_LARGURA; x++ {
				if !s.m.Mapa.Livre(x, y) {
					t.Fatalf("há obstáculo na sala de %s", a.modelo.Nome)
				}
			}
		}
		for _, b := range mm.Portas[i+1:] {
			if absInt(a.Sala.X-b.Sala.X) < SALA_LARGURA && absInt(a.Sala.Y-b.Sala.Y) < SALA_ALTURA {
				t.Fatalf("as salas de %s e %s se misturam", a.modelo.Nome, b.modelo.Nome)
			}
		}
	}
	// O que a sala tirou do lugar continua onde se alcança.
	for _, r := range s.m.Mapa.Recursos {
		if mm.Saida(r.X, r.Y) != nil {
			t.Fatalf("%s ficou dentro de uma sala", r.Tipo)
		}
	}
	antes, junto := NewMapa(), func(m *Mapa, r PontoRecurso) bool {
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			if m.Dentro(r.X+d[0], r.Y+d[1]) && m.alcance[m.I(r.X+d[0], r.Y+d[1])] != 0 {
				return true
			}
		}
		return false
	}
	mudou := 0
	for i, r := range s.m.Mapa.Recursos {
		if q := antes.Recursos[i]; q != r {
			mudou++
			if q.Tipo != r.Tipo || !junto(s.m.Mapa, r) {
				t.Fatalf("%s foi de %d,%d para %d,%d, onde não se alcança", q.Tipo, q.X, q.Y, r.X, r.Y)
			}
		} else if junto(antes, q) && !junto(s.m.Mapa, r) {
			t.Fatalf("a sala cercou %s em %d,%d", r.Tipo, r.X, r.Y)
		}
	}
	if mudou > 3 {
		t.Fatalf("as salas mudaram %d pontos de coleta de lugar", mudou)
	}
}

// Metade das casas racha, depois a outra: quem pisa onde acabou de rachar escapa das duas.
func TestMinaXadrez(t *testing.T) {
	s, l := novaMina(t, 63, 1, 20)
	p := s.p[0]
	s.por(p, 0, 0)
	l.xadrezEm = s.m.Agora
	s.andar(TICK, nil)
	marcada := map[[2]int]bool{}
	for _, a := range s.cv.chao {
		marcada[[2]int{a.x - s.cv.Sala.X, a.y - s.cv.Sala.Y}] = true
	}
	for y := 0; y < SALA_ALTURA; y++ {
		for x := 0; x < SALA_LARGURA; x++ {
			perto := false
			for dy := -xadrezLado; dy <= xadrezLado; dy++ {
				for dx := -xadrezLado; dx <= xadrezLado; dx++ {
					k := [2]int{x + dx, y + dy}
					perto = perto || k[0] >= 0 && k[1] >= 0 && k[0] < SALA_LARGURA && k[1] < SALA_ALTURA && marcada[k] != marcada[[2]int{x, y}]
				}
			}
			if !perto {
				t.Fatalf("de %d,%d não dá para trocar de metade a tempo", x, y)
			}
		}
	}
	a, b := 0, 2 // a: racha primeiro; b: racha depois
	if !marcada[[2]int{0, 0}] {
		a, b = 2, 0
	}
	s.por(p, b, 0)
	vida := p.D.Vida
	s.andar(xadrezAviso+50, nil)
	if p.D.Vida != vida {
		t.Fatal("feriu quem estava na metade segura")
	}
	s.por(p, a, 0)
	s.andar(xadrezEntre+100, nil)
	if p.D.Vida < vida {
		t.Fatal("feriu quem pisou onde acabou de rachar")
	}
	if l.racha != 0 || l.xadrezEm <= s.m.Agora {
		t.Fatal("no Normal o gelo racha duas vezes e descansa")
	}
	l.xadrezEm = s.m.Agora
	s.andar(xadrezAviso+xadrezEntre+200, nil)
	if p.D.Vida >= vida {
		t.Fatal("quem fica parado se fere numa das duas")
	}
}

func TestMinaAvalanche(t *testing.T) {
	s, l := novaMina(t, 65, 1, 20)
	p := s.p[0]
	for k := 0; k < 12; k++ {
		l.despencar()
		if len(s.cv.chao) > 255 {
			t.Fatal("não cabe no protocolo")
		}
		livre := [SALA_ALTURA]bool{}
		for y := range livre {
			livre[y] = true
		}
		for _, a := range s.cv.chao {
			livre[a.y-s.cv.Sala.Y] = false
		}
		passagem := 0
		for y := range livre {
			perto := SALA_ALTURA
			for j := range livre {
				if livre[j] {
					perto = min(perto, absInt(j-y))
				}
			}
			if perto > 3 {
				t.Fatalf("da linha %d a passagem fica a %d passos", y, perto)
			}
			if livre[y] {
				passagem = y
			}
		}
		fora := passagem - 2
		for _, c := range []struct {
			y    int
			fere bool
		}{{passagem, false}, {fora, true}} {
			s.cv.chao = nil
			l.despencar()
			livre = [SALA_ALTURA]bool{}
			for y := range livre {
				livre[y] = true
			}
			for _, a := range s.cv.chao {
				livre[a.y-s.cv.Sala.Y] = false
			}
			p.D.Vida = float64(s.m.VidaMaxima(p))
			s.por(p, 8, c.y)
			vida, fere := p.D.Vida, !livre[c.y]
			s.andar(avalancheAviso+2*avalancheEntre+100, nil)
			if (p.D.Vida < vida) != fere {
				t.Fatalf("linha %d: deveria ferir=%v", c.y, fere)
			}
		}
	}
}

func TestMinaApagao(t *testing.T) {
	s, l := novaMina(t, 67, 2, 20)
	a, b, c := s.p[0], s.p[1], s.cv.Chefe
	c.Vida = c.VidaMax * 0.6
	s.andar(TICK, nil)
	if s.cv.Fase != 1 {
		t.Fatal("ao passar de 65% muda de fase")
	}
	juntos := func(ps ...*Jogador) {
		q := lampioesDaMina[l.lampiao]
		for i, p := range ps {
			s.por(p, q[0]+i, q[1])
		}
	}
	comecar := func() {
		l.xadrezEm, l.avalancheEm = 1<<60, 1<<60
		a.D.Vida, b.D.Vida = float64(s.m.VidaMaxima(a)), float64(s.m.VidaMaxima(b))
		l.apagar()
		c.LivreEm = 1 << 60
	}
	comecar()
	primeiro := l.lampiao
	if v := s.cv.Vista(a); v.Apagao == 0 || v.Lampiao == nil || v.LuzRaio != luzRaio {
		t.Fatal("a tela precisa saber onde está a luz")
	}
	juntos(a)
	q := lampioesDaMina[(l.lampiao+2)%4]
	s.por(b, q[0], q[1])
	va, vb := a.D.Vida, b.D.Vida
	s.andar(luzFolga-100, nil)
	if b.D.Vida != vb {
		t.Fatal("o frio feriu antes de dar tempo de chegar à luz")
	}
	s.andar(frioCada, nil)
	if a.D.Vida != va || b.D.Vida >= vb {
		t.Fatalf("o frio fere só quem está longe da luz: %v e %v", a.D.Vida-va, b.D.Vida-vb)
	}
	juntos(a, b)
	s.andar(luzDura-luzFolga-frioCada+200, nil)
	if l.lampiao == primeiro || l.luzes != 2 {
		t.Fatal("a luz muda de lampião")
	}
	juntos(a, b)
	s.andar(luzDura, nil)
	if l.apagaoAte != 0 || s.cv.AjustarGolpe(c, nil, 10) != 16 || s.cv.Vista(a).Lampiao != nil {
		t.Fatal("com todos na luz, a lanterna racha e o golpe vale 60% a mais")
	}
	s.andar(minaAberta, nil)
	if s.cv.AjustarGolpe(c, nil, 10) != 10 {
		t.Fatal("depois ela se refaz")
	}
	comecar()
	antes := c.Vida
	for l.apagaoAte != 0 {
		juntos(a)
		q := lampioesDaMina[(l.lampiao+2)%4]
		s.por(b, q[0], q[1])
		b.D.Vida = float64(s.m.VidaMaxima(b))
		s.andar(TICK, nil)
	}
	if c.Vida <= antes || c.Vida > c.VidaMax*0.65 || s.cv.AjustarGolpe(c, nil, 10) != 10 {
		t.Fatalf("faltou alguém na luz: ela recupera vida e não se abre (%v)", c.Vida-antes)
	}
}

func TestMinaPremioEmRecursos(t *testing.T) {
	for n, d := range DIFICULDADES_MINA {
		s, _ := novaMina(t, uint32(69+n), 1, 36)
		p := s.p[0]
		s.cv.Dificuldade = n
		ouro, antes, xp := p.D.Ouro, map[string]int{}, p.D.XP[PericiaCombate]
		for _, r := range d.Recursos {
			if _, ok := ITENS[r.Item]; !ok || ITENS[r.Item].Tipo == "equipamento" {
				t.Fatalf("%s não é recurso", r.Item)
			}
			antes[r.Item] = p.D.Cofre[r.Item]
		}
		s.cv.partes[p].Dano = s.cv.Chefe.VidaMax
		s.cv.encerrar(CovilVitoria)
		s.andar(1000, nil)
		for _, r := range d.Recursos {
			if p.D.Cofre[r.Item]-antes[r.Item] != r.N {
				t.Fatalf("%s: ganhou %d de %s, não %d", d.Nome, p.D.Cofre[r.Item]-antes[r.Item], r.Item, r.N)
			}
		}
		if p.D.Ouro != ouro || p.D.XP[PericiaCombate]-xp != int(d.XP) {
			t.Fatal("a Mina paga em recursos e experiência")
		}
	}
	valor := 0
	for n, d := range DIFICULDADES_MINA {
		v := 0
		for _, r := range d.Recursos {
			v += r.N * ITENS[r.Item].Preco
		}
		if v <= valor || int64(v) > DIFICULDADES_COFRE[n].Ouro {
			t.Fatalf("%s: vender os recursos rende %d; o Cofre paga %d", d.Nome, v, DIFICULDADES_COFRE[n].Ouro)
		}
		valor = v
	}
}

func TestMinaLutaComCompanheiros(t *testing.T) {
	s := novoVale(t, 73, 1, 20)
	e := s.m.Masmorra.Portas[2].Entrada
	s.m.Masmorra.levar(s.p[0], e.X, e.Y)
	s.entrar(s.p[0])
	s.lutar(0.9, s.p[0])
	if s.cv.Estado != CovilVitoria {
		t.Fatalf("uma pessoa atenta com dois companheiros deveria vencer: fase %d, vida %v", s.cv.Fase, s.cv.Chefe.Vida)
	}
}
