package jogo

import (
	"slices"
	"strings"
	"testing"
)

// novoCofre abre uma sala do Cofre das Cinzas só com pessoas, do mesmo grupo.
func novoCofre(t *testing.T, seed uint32, n, nivel int) (*salaTeste, *lutaCofre) {
	t.Helper()
	s := novoVale(t, seed, n, nivel)
	s.agrupar(s.p...)
	e := s.m.Masmorra.Portas[1].Entrada
	for i, p := range s.p {
		s.m.Masmorra.levar(p, e.X, e.Y)
		s.entrar(p)
		if i == 0 {
			s.cv.EscolherTime(p, 1)
		}
	}
	l, ok := s.cv.luta.(*lutaCofre)
	if !ok || s.cv.Chefe.Tipo != CONTADORA {
		t.Fatal("a entrada das Ruínas leva ao Cofre")
	}
	return s, l
}

// quieta começa a luta com a chefe parada e nenhum golpe marcado.
func quieta(s *salaTeste, l *lutaCofre) {
	s.cv.Comecar(s.p[0])
	s.cv.Chefe.LivreEm = 1 << 60
	l.noiteEm, l.moedaEm, l.pratosEm = 1<<60, 1<<60, 1<<60
}

func TestCofreEntradaESala(t *testing.T) {
	s := novoVale(t, 41, 2, 20)
	a, b := s.p[0], s.p[1]
	mm := s.m.Masmorra
	covil, cofre := mm.Portas[0], mm.Portas[1]
	n := s.m.Mapa.Nascimento
	if s.m.Mapa.Caminho(n.X, n.Y, cofre.Entrada.X, cofre.Entrada.Y) == nil {
		t.Fatal("não dá para chegar à entrada a pé")
	}
	if s.m.Mapa.Caminho(n.X, n.Y, cofre.Sala.X+3, cofre.Sala.Y+3) != nil {
		t.Fatal("dá para chegar à sala a pé")
	}
	if cheb(covil.Sala.X, covil.Sala.Y, cofre.Sala.X, cofre.Sala.Y) < SALA_LARGURA {
		t.Fatal("as salas das duas masmorras se misturam")
	}
	for y := 0; y < SALA_ALTURA; y++ {
		for x := 0; x < SALA_LARGURA; x++ {
			if !s.m.Mapa.Livre(cofre.Sala.X+x, cofre.Sala.Y+y) || !s.m.Mapa.Livre(covil.Sala.X+x, covil.Sala.Y+y) {
				t.Fatal("há obstáculo na sala")
			}
		}
	}
	s.agrupar(a, b)
	s.entrar(a) // Covil
	mm.levar(b, cofre.Entrada.X, cofre.Entrada.Y)
	s.entrar(b)
	if s.m.salaDe(a) == s.m.salaDe(b) || !cofre.naSala(b.X, b.Y) || !covil.naSala(a.X, a.Y) {
		t.Fatal("cada entrada leva à sua masmorra")
	}
	s.cv.Sair(b)
	if b.X != cofre.Entrada.X || b.Y != cofre.Entrada.Y {
		t.Fatal("sair devolve à entrada certa")
	}
	s.entrar(b)
	s.cv.Comecar(b)
	s.m.ferir(b, 9999, CONTADORA, "dano", s.cv.Chefe.ID)
	s.andar(5000, nil)
	if b.SalaID != SalaMundo || cheb(b.X, b.Y, cofre.Entrada.X, cofre.Entrada.Y) != 0 {
		t.Fatal("quem cai acorda na entrada do Cofre")
	}
	s.andar(covilRecomeca, nil)
	s.entrar(b)
	b.Conexoes = 0
	s.andar(1000, nil)
	if q := s.m.Entrar(b.D.ID); q.X != cofre.Entrada.X || q.Y != cofre.Entrada.Y {
		t.Fatal("quem sai do jogo lá dentro volta na entrada do Cofre")
	}
}

// O fogo vem na mesma ordem a cada noite, cobre a faixa anunciada e dá tempo de sair.
func TestCofreNoiteSeRepete(t *testing.T) {
	s, l := novoCofre(t, 43, 1, 20)
	p := s.p[0]
	quieta(s, l)
	ordem := slices.Clone(l.noite)
	for noite := 0; noite < 2; noite++ {
		for k, f := range ordem {
			q := faixasDoCofre[f]
			fora := faixasDoCofre[f/3*3+(f%3+1)%3]
			p.D.Vida = float64(s.m.VidaMaxima(p))
			dentro := (noite+k)%2 == 0
			if !dentro {
				q = fora
			}
			p.X, p.Y, p.Dur = s.cv.Sala.X+q[0]+1, s.cv.Sala.Y+q[1]+1, 0
			s.m.reposicionar(p)
			vida := p.D.Vida
			l.noiteEm = s.m.Agora
			s.andar(noiteAviso-100, nil)
			if p.D.Vida != vida {
				t.Fatal("feriu antes da hora")
			}
			l.noiteEm = 1 << 60
			s.andar(300, nil)
			if (p.D.Vida < vida) != dentro {
				t.Fatalf("noite %d, faixa %d: dentro=%v, vida %v para %v", noite, k, dentro, vida, p.D.Vida)
			}
		}
		if l.faixa != 0 {
			t.Fatal("a noite termina na última faixa")
		}
	}
	for _, f := range faixasDoCofre {
		if min(f[2], f[3]) > 6 || f[0]+f[2] > SALA_LARGURA || f[1]+f[3] > SALA_ALTURA {
			t.Fatalf("faixa %v: não dá para sair a tempo, ou passa da sala", f)
		}
	}
}

func TestCofreMoeda(t *testing.T) {
	s, l := novoCofre(t, 45, 2, 20)
	a, b := s.p[0], s.p[1]
	quieta(s, l)
	l.marcar([]*Jogador{a})
	if v := s.cv.Vista(b); v.Moeda == 0 || !slices.Equal(v.Marcados, []string{a.ID}) {
		t.Fatalf("a tela precisa saber quem leva a moeda: %+v", v.Marcados)
	}
	a.X, a.Y = s.cv.Sala.X+3, s.cv.Sala.Y+3
	b.X, b.Y = a.X+1, a.Y
	va, vb := a.D.Vida, b.D.Vida
	s.andar(moedaPrazo+100, nil)
	a.X = s.cv.Sala.X + 12 // saiu depois que ela caiu
	s.andar(moedaAviso+100, nil)
	if a.D.Vida < va || b.D.Vida >= vb {
		t.Fatalf("a moeda fere quem ficou onde ela caiu: %v e %v", a.D.Vida-va, b.D.Vida-vb)
	}
	if len(l.marcados) != 0 || l.moedaAte != 0 {
		t.Fatal("a moeda acabou")
	}
}

func TestCofrePratos(t *testing.T) {
	s, l := novoCofre(t, 47, 2, 20)
	a, b := s.p[0], s.p[1]
	quieta(s, l)
	c := s.cv.Chefe
	c.Vida = c.VidaMax * 0.6
	s.andar(TICK, nil)
	if s.cv.Fase != 1 {
		t.Fatal("ao passar de 65% muda de fase")
	}
	l.noiteEm, l.moedaEm, l.pratosEm = 1<<60, 1<<60, 1<<60
	l.fechar(s.cv.livres())
	if len(l.pratos) != 2 || s.cv.AjustarGolpe(c, nil, 10) != 0 {
		t.Fatal("um prato por pessoa, e fechada nada a fere")
	}
	por := func(p *Jogador, q Ponto) { p.X, p.Y, p.Dur = q.X, q.Y, 0; s.m.reposicionar(p) }
	por(a, l.pratos[0])
	s.andar(pratosFirmes+500, nil)
	if s.cv.AjustarGolpe(c, nil, 10) != 0 {
		t.Fatal("um prato só não abre")
	}
	por(b, l.pratos[1])
	s.andar(pratosFirmes+200, nil)
	if l.fechaAte != 0 || s.cv.AjustarGolpe(c, nil, 10) != 16 {
		t.Fatal("com todos ocupados ela se abre, e o golpe vale 60% a mais")
	}
	s.andar(pratosAberta, nil)
	c.LivreEm = 1 << 60
	l.fechar(s.cv.livres())
	por(a, Ponto{X: s.cv.Sala.X, Y: s.cv.Sala.Y})
	vida, antes := a.D.Vida, c.Vida
	s.andar(pratosPrazo+100, nil)
	if a.D.Vida >= vida || c.Vida <= antes || c.Vida > c.VidaMax*0.65 {
		t.Fatalf("sem ocupar, todos se ferem e ela recupera vida: %v, %v", a.D.Vida-vida, c.Vida-antes)
	}
	l.fechar(s.cv.livres())
	s.cv.Sair(b)
	s.andar(TICK, nil)
	if len(l.pratos) != 1 {
		t.Fatal("quando alguém sai, sobra um prato por pessoa")
	}
}

func TestCofrePremioEmOuro(t *testing.T) {
	s, _ := novoCofre(t, 49, 1, 24)
	p := s.p[0]
	s.cv.EscolherDificuldade(p, 1)
	ouro, xp, cofre := p.D.Ouro, p.D.XP[PericiaCombate], len(p.D.Cofre)
	s.vencer(p)
	d := DIFICULDADES_COFRE[1]
	if p.D.Ouro-ouro != d.Ouro || p.D.XP[PericiaCombate]-xp != int(d.XP) || len(p.D.Cofre) != cofre {
		t.Fatalf("ganhou %d de ouro e %d de experiência", p.D.Ouro-ouro, p.D.XP[PericiaCombate]-xp)
	}
	if v, err := s.m.Banco.VitoriasDesde(p.D.ID, MASMORRA_COFRE, 0); err != nil || v != 1 || s.m.Masmorra.Restam(p.D.ID) != PREMIOS_DE_MASMORRA-1 {
		t.Fatal("a vitória conta para o Cofre e para o limite das duas masmorras")
	}
	s.m.Masmorra.levar(p, s.m.Mapa.Nascimento.X, s.m.Mapa.Nascimento.Y)
	if r := s.m.Masmorra.Entrar(p); r.Ok || !strings.Contains(r.Erro, "Ruínas") {
		t.Fatalf("de longe, diz onde ficam as entradas: %+v", r)
	}
}

func TestCofreLutaComCompanheiros(t *testing.T) {
	s := novoVale(t, 51, 1, 20)
	e := s.m.Masmorra.Portas[1].Entrada
	s.m.Masmorra.levar(s.p[0], e.X, e.Y)
	s.entrar(s.p[0])
	s.lutar(0.9, s.p[0])
	if s.cv.Estado != CovilVitoria {
		t.Fatalf("uma pessoa atenta com dois companheiros deveria vencer: fase %d, vida %v", s.cv.Fase, s.cv.Chefe.Vida)
	}
}
