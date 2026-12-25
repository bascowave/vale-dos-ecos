package jogo

import (
	"os"
	"strconv"
	"testing"
)

type salaTeste struct {
	t  *testing.T
	m  *Mundo
	cv *Covil
	p  []*Jogador
}

func novaSala(t *testing.T, seed uint32, n, nivel int) *salaTeste {
	t.Helper()
	banco, err := Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = banco.Fechar() })
	m := NewMundo(banco, &OpcoesMundo{Agora: 1_800_000_000_000, Sorte: CriarSorteio(seed), Covil: true})
	s := &salaTeste{t: t, m: m, cv: m.Covil}
	for i := 0; i < n; i++ {
		id, ok, err := banco.CriarConta("Prova"+strconv.Itoa(i), "senha-de-teste")
		if err != nil || !ok {
			t.Fatalf("conta: %v %v", ok, err)
		}
		p := m.Entrar(id)
		p.Conexoes = 1
		if r := m.Covil.Entrar(p, nivel); !r.Ok {
			t.Fatal(r.Erro)
		}
		s.p = append(s.p, p)
	}
	return s
}

func (s *salaTeste) andar(ms int64, cada func()) {
	for fim := s.m.Agora + ms; s.m.Agora < fim; {
		s.m.Tick(s.m.Agora + TICK)
		s.m.Efeitos = nil
		if cada != nil {
			cada()
		}
	}
	if s.m.Falhas > 0 {
		s.t.Fatalf("%d passos terminaram em erro", s.m.Falhas)
	}
}

func (s *salaTeste) ate(limite int64, pronto func() bool) {
	s.t.Helper()
	for fim := s.m.Agora + limite; s.m.Agora < fim; {
		s.andar(TICK, nil)
		if pronto() {
			return
		}
	}
	s.t.Fatal("não aconteceu a tempo")
}

func TestCovilSoExisteLigado(t *testing.T) {
	banco, err := Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer banco.Fechar()
	m := NewMundo(banco, &OpcoesMundo{Agora: 1_800_000_000_000, Sorte: CriarSorteio(1)})
	if m.Covil != nil {
		t.Fatal("a sala só pode existir com a opção ligada")
	}
	for k := range CRIATURAS_COVIL {
		if _, tem := CRIATURAS[k]; tem {
			t.Fatalf("%s vazou para as criaturas comuns", k)
		}
		if _, tem := CRIATURAS_EVENTO[k]; tem {
			t.Fatalf("%s vazou para os eventos", k)
		}
	}
	// A sala é fechada, e o resto do vale segue inteiro.
	s := novaSala(t, 1, 1, 20)
	n := s.m.Mapa.Nascimento
	if s.m.Mapa.Caminho(n.X, n.Y, s.cv.Sala.X+3, s.cv.Sala.Y+3) != nil {
		t.Fatal("dá para chegar à sala a pé")
	}
	for _, l := range LUGARES {
		if !s.cv.naSala(l.X, l.Y) && m.Mapa.Livre(l.X, l.Y) != s.m.Mapa.Livre(l.X, l.Y) {
			t.Fatalf("a sala estragou %s", l.ID)
		}
	}
	for y := 0; y < SALA_ALTURA; y++ {
		for x := 0; x < SALA_LARGURA; x++ {
			if !s.m.Mapa.Livre(s.cv.Sala.X+x, s.cv.Sala.Y+y) {
				t.Fatal("há obstáculo na sala")
			}
		}
	}
}

func TestCovilRaizPrendeESolta(t *testing.T) {
	s := novaSala(t, 3, 2, 20)
	a, b := s.p[0], s.p[1]
	s.cv.Comecar(a)
	s.cv.raizEm = 1 << 60
	s.cv.Chefe.LivreEm = 1 << 60 // só a raiz importa aqui
	s.cv.prender(a)
	x := a.X
	s.m.Mover(a, 1, 0)
	s.andar(1000, nil)
	if a.X != x || !s.cv.Parado(a) {
		t.Fatal("quem está preso não anda")
	}
	s.m.Mirar(a, s.cv.Chefe.ID)
	vida := s.cv.Chefe.Vida
	s.andar(300, nil)
	if s.cv.Chefe.Vida != vida || s.cv.presos[a] == nil || s.cv.presos[a].Vida != 2 {
		t.Fatal("o golpe do preso deveria acertar a raiz e valer 1")
	}
	b.X, b.Y = a.X+1, a.Y
	s.m.Mirar(b, s.cv.presos[a].ID)
	s.andar(1300, nil)
	if s.cv.Parado(a) {
		t.Fatal("o golpe do colega deveria contar para soltar")
	}
	if a.Foco == nil && s.cv.Estado == CovilLuta {
		s.andar(100, nil)
	}
	s.m.Mover(a, 1, 0)
	s.andar(500, nil)
	if a.X == x {
		t.Fatal("solto, deveria andar")
	}
}

func TestCovilBrasaDaParaDesviar(t *testing.T) {
	for _, desvia := range []bool{false, true} {
		s := novaSala(t, 5, 1, 20)
		p := s.p[0]
		s.cv.Comecar(p)
		s.cv.lancarRaizes(s.cv.livres())
		s.cv.raizEm = 1 << 60
		s.cv.Chefe.LivreEm = 1 << 60
		if desvia {
			s.m.Mover(p, 1, 0)
		}
		s.andar(raizAviso+100, nil)
		if s.cv.Parado(p) == desvia {
			t.Fatalf("desvia=%v, preso=%v", desvia, s.cv.Parado(p))
		}
	}
}

func TestCovilCasulos(t *testing.T) {
	s := novaSala(t, 7, 3, 20)
	s.cv.Comecar(s.p[0])
	c := s.cv.Chefe
	c.Vida = c.VidaMax * 0.6
	s.andar(TICK, nil)
	if s.cv.Fase != 1 || s.cv.escorandoAt == 0 {
		t.Fatal("ao passar de 65% ela escora o teto e muda de fase")
	}
	s.cv.escorandoAt, s.cv.raizEm = 0, 1<<60
	s.cv.fecharCasulos(s.cv.livres())
	if len(s.cv.casulos) != 1 || len(s.cv.guardados) != 1 {
		t.Fatalf("em 3, um casulo com alguém dentro: %d e %d", len(s.cv.casulos), len(s.cv.guardados))
	}
	var preso *Jogador
	for p := range s.cv.guardados {
		preso = p
	}
	c.LivreEm = 1 << 60
	vida := preso.D.Vida
	antes := c.Vida
	s.andar(casuloPrazo+200, nil)
	if c.Vida <= antes || c.Vida > c.VidaMax*0.65 {
		t.Fatalf("sem quebrar, ela recupera vida sem voltar de fase: %v para %v", antes, c.Vida)
	}
	if s.cv.Parado(preso) || preso.D.Vida < vida {
		t.Fatal("quem estava no casulo sai ileso")
	}
	s.cv.fecharCasulos(s.cv.livres())
	s.cv.casulos[0].Vida = 1
	var fora *Jogador
	for _, p := range s.p {
		if !s.cv.Parado(p) {
			fora = p
		}
	}
	s.m.Mirar(fora, s.cv.casulos[0].ID)
	s.cv.prender(preso2(s, fora))
	s.ate(6000, func() bool { return s.cv.abertaAte != 0 && len(s.cv.guardados) == 0 })
	if len(s.cv.presos) != 0 || len(s.cv.chao) != 0 {
		t.Fatal("com o peito aberto, nenhuma raiz segura ninguém")
	}
	if s.cv.AjustarGolpe(c, 10) != 16 {
		t.Fatal("com o peito aberto o golpe vale 60% a mais")
	}

	um := novaSala(t, 7, 1, 20)
	um.cv.Comecar(um.p[0])
	um.cv.fecharCasulos(um.cv.livres())
	if len(um.cv.guardados) != 0 || len(um.cv.casulos) != 1 {
		t.Fatal("sozinho, o casulo vem vazio")
	}
}

// preso2 devolve alguém livre que não seja o jogador dado.
func preso2(s *salaTeste, menos *Jogador) *Jogador {
	for _, p := range s.p {
		if p != menos && !s.cv.Parado(p) {
			return p
		}
	}
	s.t.Fatal("não sobrou ninguém livre")
	return nil
}

func TestCovilAbrigoSobAViga(t *testing.T) {
	for _, perto := range []bool{true, false} {
		s := novaSala(t, 9, 1, 20)
		p := s.p[0]
		s.cv.Comecar(p)
		s.cv.Fase = 2
		s.cv.raizEm = 1 << 60
		c := s.cv.Chefe
		d := 7
		if perto {
			d = escorarAbrigo
		}
		p.X, p.Y = c.X+d, c.Y
		s.cv.escorar()
		vida := p.D.Vida
		s.andar(escorarDura-100, nil)
		if (p.D.Vida == vida) != perto {
			t.Fatalf("perto=%v, vida %v para %v", perto, vida, p.D.Vida)
		}
	}
}

func TestCovilVitoriaDerrotaESaida(t *testing.T) {
	s := novaSala(t, 11, 2, 20)
	a, b := s.p[0], s.p[1]
	a.D.Ouro = 1000
	xp := a.D.XP[PericiaCombate]
	s.m.Mirar(a, s.cv.Chefe.ID) // o primeiro golpe começa a luta
	if s.cv.Estado != CovilLuta || s.cv.Chefe.VidaMax != 9000 {
		t.Fatalf("estado %s, vida %v", s.cv.Estado, s.cv.Chefe.VidaMax)
	}
	s.cv.Fase = 2
	s.cv.escorarEm = 1 << 60
	s.cv.Chefe.Vida = 1
	s.ate(8000, func() bool { return s.cv.Estado == CovilVitoria })
	if a.D.XP[PericiaCombate] != xp || a.D.Historia.Abates[ESCORA] != 0 || a.D.Ouro != 1000 {
		t.Fatal("a sala de teste não dá prêmio nem abate")
	}
	s.ate(covilRecomeca+500, func() bool { return s.cv.Estado == CovilEspera })
	if s.cv.Chefe == nil || s.cv.Chefe.Vida <= 0 {
		t.Fatal("a chefe deveria voltar para outra tentativa")
	}
	if r := s.cv.Sair(b); !r.Ok || s.cv.naSala(b.X, b.Y) {
		t.Fatal("sair leva à vila")
	}
	s.cv.Comecar(a)
	s.m.ferir(a, 9999, ESCORA, "dano", s.cv.Chefe.ID)
	if s.cv.Estado != CovilDerrota || a.D.Ouro != 1000 || s.cv.Dentro(a) {
		t.Fatal("a queda encerra a luta sem custar ouro")
	}
	s.andar(covilRecomeca+500, nil)
	if s.cv.Estado != CovilEspera || s.cv.Chefe != nil || len(s.m.CriaturasEvento) != 0 {
		t.Fatal("vazia, a sala não deixa nada para trás")
	}
	if s.cv.naSala(a.X, a.Y) || a.RenasceEm != 0 {
		t.Fatal("quem caiu volta à vila")
	}
}

// ===== robôs: medem a luta no motor de verdade ===============================

type robo struct {
	p      *Jogador
	atento float64
	viu    map[any]bool // decisão por golpe: percebeu ou não
	espera int64
	parado bool
}

func (r *robo) percebe(s *salaTeste, chave any, chance float64) bool {
	v, ok := r.viu[chave]
	if !ok {
		v = s.m.sorte() < chance
		r.viu[chave] = v
	}
	return v
}

func (r *robo) fugir(s *salaTeste, x, y int) {
	melhor, nota := [2]int{}, -1.0
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			if (dx == 0 && dy == 0) || !s.m.Mapa.PodePasso(r.p.X, r.p.Y, dx, dy) {
				continue
			}
			n := float64(cheb(r.p.X+dx, r.p.Y+dy, x, y))
			if dx != 0 && dy != 0 {
				n -= 0.5
			}
			if n > nota {
				melhor, nota = [2]int{dx, dy}, n
			}
		}
	}
	s.m.Mover(r.p, melhor[0], melhor[1])
}

func (r *robo) jogar(s *salaTeste) {
	p, cv, m := r.p, s.cv, s.m
	if !cv.Dentro(p) || cv.Estado != CovilLuta {
		return
	}
	if p.D.Vida < float64(m.VidaMaxima(p))*0.55 {
		for _, k := range []string{"dourado_assado", "pocao_vida"} {
			if p.D.Mochila[k] > 0 {
				m.Comer(p, k)
			}
		}
	}
	if m.Agora < r.espera || cv.guardados[p] != nil {
		return
	}
	r.espera = m.Agora + 100
	mirar := func(id string) {
		if p.Direcao != nil {
			m.Mover(p, 0, 0)
		}
		if p.Foco == nil || p.Foco.ID != id {
			m.Mirar(p, id)
		}
	}
	c := cv.Chefe
	if cv.presos[p] != nil {
		if p.Foco == nil {
			mirar(cv.presos[p].ID)
		}
		return
	}
	if cv.escorandoAt != 0 {
		if r.percebe(s, cv.escorandoAt, r.atento+0.08) || cheb(p.X, p.Y, c.X, c.Y) <= 1 {
			mirar(c.ID)
			return
		}
	}
	if a := c.Aviso; a != nil && m.Agora >= a.Desde+REACAO && cheb(p.X, p.Y, a.X, a.Y) <= a.Raio && r.percebe(s, a.Desde, r.atento) {
		p.Foco = nil
		r.fugir(s, a.X, a.Y)
		return
	}
	for _, a := range cv.chao {
		if a.x == p.X && a.y == p.Y && m.Agora >= a.em-raizAviso+REACAO && r.percebe(s, a.em, r.atento*0.8) {
			p.Foco = nil
			r.fugir(s, a.x, a.y)
			return
		}
	}
	if a := c.Aviso; a != nil && cheb(p.X, p.Y, a.X, a.Y) <= a.Raio+1 && r.viu[a.Desde] { // já fora: espera cair
		m.Mover(p, 0, 0)
		return
	}
	for _, q := range s.p {
		if x := cv.presos[q]; x != nil && r.percebe(s, x.ID, 0.6) {
			mirar(x.ID)
			return
		}
	}
	if len(cv.casulos) > 0 {
		mirar(cv.casulos[0].ID)
		return
	}
	mirar(c.ID)
}

type medida struct {
	vence, quedas, comidas int
	ms                     int64
}

func medirCovil(t *testing.T, n, nivel int, atento float64, lutas int) medida {
	var r medida
	for k := 0; k < lutas; k++ {
		s := novaSala(t, uint32(1000*n+10*nivel+k+1), n, nivel)
		bots := []*robo{}
		for _, p := range s.p {
			bots = append(bots, &robo{p: p, atento: atento, viu: map[any]bool{}})
		}
		s.cv.Comecar(s.p[0])
		for s.cv.Estado == CovilLuta && s.m.Agora-s.cv.Inicio < 12*60_000 {
			s.andar(TICK, func() {
				for _, b := range bots {
					b.jogar(s)
				}
			})
		}
		if s.cv.Estado == CovilVitoria {
			r.vence++
			r.ms += s.cv.Fim - s.cv.Inicio
			for _, q := range s.cv.partes {
				r.comidas += q.Comeu
			}
		}
		for _, q := range s.cv.partes {
			if q.Caiu {
				r.quedas++
			}
		}
	}
	return r
}

// TestCovilMedicao só roda com COVIL_MEDIR=lutas: joga a luta inteira com robôs e mostra o equilíbrio.
func TestCovilMedicao(t *testing.T) {
	lutas, _ := strconv.Atoi(os.Getenv("COVIL_MEDIR"))
	if lutas == 0 {
		t.Skip("defina COVIL_MEDIR=20 para medir")
	}
	for _, nivel := range []int{16, 20, 22} {
		for _, atento := range []float64{0.5, 0.85} {
			for n := 1; n <= 5; n++ {
				t.Run(strconv.Itoa(nivel)+"/"+strconv.Itoa(int(atento*100))+"/"+strconv.Itoa(n), func(t *testing.T) {
					t.Parallel()
					r := medirCovil(t, n, nivel, atento, lutas)
					v := max(r.vence, 1)
					t.Logf("vence %3d%%  %.1f min  comidas %.0f  quedas por luta %.1f", 100*r.vence/lutas, float64(r.ms)/float64(v)/60_000, float64(r.comidas)/float64(v*n), float64(r.quedas)/float64(lutas))
				})
			}
		}
	}
}

// TestCovilLutaInteira: uma luta completa com robôs atentos passa pelas três fases e termina.
func TestCovilLutaInteira(t *testing.T) {
	for _, n := range []int{1, 3} {
		if r := medirCovil(t, n, 22, 0.95, 1); r.vence != 1 {
			t.Fatalf("%d robôs atentos deveriam vencer", n)
		}
	}
}
