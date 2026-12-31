package jogo

import (
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

// lutar joga a luta: as pessoas da lista jogam como companheiros, com a atenção dada.
func (s *salaTeste) lutar(atento float64, gente ...*Jogador) {
	s.t.Helper()
	if r := s.cv.Comecar(gente[0]); !r.Ok {
		s.t.Fatal(r.Erro)
	}
	l := []*companheiro{}
	for _, p := range gente {
		l = append(l, &companheiro{p: p, atento: atento, viu: map[any]bool{}})
	}
	for s.cv.Estado == CovilLuta && s.m.Agora-s.cv.Inicio < 12*60_000 {
		s.andar(TICK, func() {
			for _, r := range l {
				r.jogar(s.cv)
			}
		})
	}
}

// vencer deixa a chefe por um golpe, com a parte de cada um já feita.
func (s *salaTeste) vencer(gente ...*Jogador) {
	s.t.Helper()
	if s.cv.Estado == CovilEspera {
		if r := s.cv.Comecar(gente[0]); !r.Ok {
			s.t.Fatal(r.Erro)
		}
	}
	for _, p := range gente {
		s.cv.AoFerir(s.cv.Chefe, p, s.cv.Chefe.VidaMax/4)
	}
	s.cv.AoAbater(s.cv.Chefe)
	s.andar(covilRecomeca+3000, nil)
}

func TestMasmorraEntrada(t *testing.T) {
	s := novoVale(t, 21, 1, 15)
	p, mm := s.p[0], s.m.Masmorra
	if r := mm.Entrar(p); r.Ok || !strings.Contains(r.Erro, "16") {
		t.Fatalf("abaixo do nível não entra: %+v", r)
	}
	p.D.XP[PericiaCombate] = XpDoNivel(COVIL_NIVEL)
	mm.levar(p, s.m.Mapa.Nascimento.X, s.m.Mapa.Nascimento.Y)
	if r := mm.Entrar(p); r.Ok {
		t.Fatal("de longe não entra")
	}
	mm.levar(p, mm.Portas[0].Entrada.X, mm.Portas[0].Entrada.Y)
	p.CombateEm = s.m.Agora
	if r := mm.Entrar(p); r.Ok {
		t.Fatal("a masmorra não serve para fugir de luta")
	}
	p.CombateEm = 0
	arma, xp := p.D.Equipado[SlotArma], p.D.XP[PericiaCombate]
	s.entrar(p)
	if p.D.Equipado[SlotArma] != arma || p.D.XP[PericiaCombate] != xp {
		t.Fatal("cada um joga com o que é seu")
	}
}

// Duas salas dividem as mesmas casas do mapa, e nada passa de uma para a outra.
func TestMasmorraCadaGrupoNaSuaSala(t *testing.T) {
	s := novoVale(t, 23, 3, 20)
	a, b, c := s.p[0], s.p[1], s.p[2]
	s.agrupar(a, b)
	s.entrar(a)
	sa := s.cv
	sa.EscolherTime(a, 1)
	s.entrar(c)
	sc := s.cv
	sc.EscolherTime(c, 1)
	s.entrar(b)
	if s.cv != sa || sa == sc || len(s.m.Masmorra.Salas) != 2 {
		t.Fatal("o grupo divide a sala, e quem é de fora tem a sua")
	}
	sa.Comecar(a)
	sa.raizEm, sa.Chefe.LivreEm = 1<<60, 1<<60
	if s.m.podeGolpear(sa.Chefe, c) || s.m.podeSofrer(sa.Chefe, c) || !s.m.podeGolpear(sa.Chefe, a) {
		t.Fatal("a chefe de uma sala não existe para a outra")
	}
	c.X, c.Y = sa.Chefe.X, sa.Chefe.Y+1
	vida := c.D.Vida
	sa.Chefe.Aviso = &AvisoCriatura{X: c.X, Y: c.Y, Raio: 3}
	s.m.soltarPancada(sa.Chefe)
	if c.D.Vida != vida {
		t.Fatal("a pancada atravessou de sala")
	}
	s.m.Efeitos = nil
	sa.lancarRaizes(sa.livres())
	s.m.Dizer(sa.Chefe, "oi")
	for _, f := range s.m.Efeitos {
		if f.F["k"] == "fala" && f.SalaID != sa.ID {
			t.Fatal("a fala da chefe saiu da sala")
		}
	}
	if sc.Estado != CovilEspera {
		t.Fatal("a luta de uma sala não começa a da outra")
	}
	s.vencer2(sa, a, b)
	if sc.Estado != CovilEspera || c.SalaID != sc.ID || a.SalaID != SalaMundo {
		t.Fatal("fechar uma sala não mexe na outra")
	}
}

func (s *salaTeste) vencer2(cv *Covil, gente ...*Jogador) {
	s.t.Helper()
	s.cv = cv
	s.vencer(gente...)
}

func TestMasmorraCompanheiros(t *testing.T) {
	s := novoVale(t, 25, 2, 23)
	a, b := s.p[0], s.p[1]
	s.agrupar(a, b)
	s.entrar(a)
	if s.cv.Time != COVIL_TIME || len(s.cv.bots) != COVIL_TIME-1 {
		t.Fatalf("o time vem completo: %d com %d companheiros", s.cv.Time, len(s.cv.bots))
	}
	r := s.cv.bots[0].p
	if s.m.Nivel(r, PericiaCombate) != 23 || r.D.Equipado[SlotArma] != "espada_lua" || s.m.Controle(r) != "m" {
		t.Fatal("companheiro tem o nível e o equipamento parecidos com os da pessoa")
	}
	s.entrar(b)
	if len(s.cv.bots) != 1 || len(s.cv.dentro) != 3 {
		t.Fatal("quem chega toma a vaga de um companheiro")
	}
	if s.cv.EscolherTime(b, 4).Ok || s.cv.EscolherTime(a, 1).Ok || s.cv.EscolherTime(a, 6).Ok || !s.cv.EscolherTime(a, 5).Ok || len(s.cv.dentro) != 5 {
		t.Fatal("quem abriu escolhe o time, de quantos são até 5")
	}
	casas := map[[2]int]bool{}
	for _, p := range s.cv.dentro {
		casas[[2]int{p.X, p.Y}] = true
	}
	if len(casas) != 5 {
		t.Fatal("cada um na sua casa")
	}
	s.cv.Comecar(a)
	s.cv.Sair(a)
	s.cv.Sair(b)
	s.andar(TICK, nil)
	if s.cv.Estado != CovilDerrota {
		t.Fatal("companheiros não lutam sem ninguém")
	}
	s.andar(covilRecomeca+500, nil)
	if len(s.m.Moradores) != 0 || len(s.m.Masmorra.Salas) != 0 {
		t.Fatal("companheiros somem com a sala")
	}
	for _, e := range s.m.Entidades {
		if j, ok := e.(*Jogador); ok && ehBot(j.D.ID) {
			t.Fatal("companheiro ficou no vale")
		}
	}
	if l, err := s.m.Banco.CarregarPersonagem(r.D.ID); err == nil && l != nil {
		t.Fatal("companheiro foi parar no banco")
	}
}

func TestMasmorraPremios(t *testing.T) {
	s := novoVale(t, 27, 2, 20)
	a, b := s.p[0], s.p[1]
	s.agrupar(a, b)
	pecas := func(p *Jogador) int {
		n := 0
		for _, q := range PREMIO_COVIL {
			n += p.D.Cofre[q.Peca+"_ferro"]
		}
		return n
	}
	ganhos := []int{}
	for k := 1; k <= 3; k++ {
		s.entrar(a)
		s.entrar(b)
		xp := a.D.XP[PericiaCombate]
		if k == 1 {
			s.cv.Comecar(a)
			s.cv.AoFerir(s.cv.Chefe, b, 1) // quase nada: não vale prêmio
			s.vencer(a)
		} else {
			s.vencer(a, b)
		}
		ganhos = append(ganhos, a.D.XP[PericiaCombate]-xp)
		if quer := min(k, 2); pecas(a) != quer {
			t.Fatalf("vitória %d: %d peças, esperava %d", k, pecas(a), quer)
		}
		if pecas(b) != k-1 {
			t.Fatalf("vitória %d: quem não ajudou tem %d peças", k, pecas(b))
		}
	}
	if quer := jsRound(DIFICULDADES_COVIL[0].XP * (1 + COVIL_COM_GENTE)); ganhos[0] != quer || ganhos[1] != quer || ganhos[2] != 0 {
		t.Fatalf("experiência %v, esperava %d nas duas primeiras", ganhos, quer)
	}
	if s.m.Masmorra.Restam(a.D.ID) != 0 {
		t.Fatal("dois prêmios por dia")
	}
	s.m.Masmorra.hoje = map[int64]premiosDoDia{} // como depois de reiniciar o servidor
	if s.m.Masmorra.Restam(a.D.ID) != 0 {
		t.Fatal("o limite do dia vem do banco")
	}
	if v, err := s.m.Banco.VitoriasDesde(a.D.ID, MASMORRA_COVIL, 0); err != nil || v != 3 {
		t.Fatalf("%d vitórias registradas (err=%v)", v, err)
	}
	s.andar(24*3_600_000/1000, nil)
	s.m.Agora += 24 * 3_600_000
	if s.m.Masmorra.Restam(a.D.ID) != PREMIOS_DE_MASMORRA {
		t.Fatal("no dia seguinte há prêmios de novo")
	}
}

// Quem sai do jogo dentro da sala reaparece na entrada, não numa sala que não é a sua.
func TestMasmorraReconexao(t *testing.T) {
	s := novoVale(t, 29, 1, 20)
	p := s.p[0]
	s.entrar(p)
	p.Conexoes = 0
	s.andar(1000, nil)
	if s.m.Jogadores[p.D.ID] != nil || len(s.m.Masmorra.Salas) != 0 {
		t.Fatal("sem ninguém, a sala fecha")
	}
	q := s.m.Entrar(p.D.ID)
	q.Conexoes = 1
	s.andar(100, nil)
	e := s.m.Masmorra.Portas[0].Entrada
	if q.X != e.X || q.Y != e.Y || q.SalaID != SalaMundo {
		t.Fatalf("voltou em %d,%d, sala %d", q.X, q.Y, q.SalaID)
	}
}

func TestMasmorraLutaComCompanheiros(t *testing.T) {
	s := novoVale(t, 31, 1, 20)
	s.entrar(s.p[0])
	s.lutar(0.9, s.p[0])
	if s.cv.Estado != CovilVitoria {
		t.Fatal("uma pessoa atenta com dois companheiros deveria vencer")
	}
	for _, r := range s.cv.bots {
		if s.cv.partes[r.p].Dano == 0 || s.cv.partes[r.p].Premio != "" {
			t.Fatal("companheiro ajuda e não ganha prêmio")
		}
	}
}

// TestMasmorraMedicao só roda com COVIL_MEDIR=lutas: uma pessoa e os companheiros, por tamanho do time.
func TestMasmorraMedicao(t *testing.T) {
	lutas, _ := strconv.Atoi(os.Getenv("COVIL_MEDIR"))
	if lutas == 0 {
		t.Skip("defina COVIL_MEDIR=20 para medir")
	}
	porta := 0
	switch os.Getenv("COVIL_QUAL") {
	case "cofre":
		porta = 1
	case "mina":
		porta = 2
	}
	for _, caso := range [][2]int{{0, 16}, {0, 20}, {1, 24}, {1, 28}, {2, 34}, {2, 38}} {
		nivel := caso[1]
		for _, atento := range []float64{0.5, 0.85} {
			for n := 1; n <= 5; n++ {
				t.Run(strconv.Itoa(nivel)+"/"+strconv.Itoa(int(atento*100))+"/"+strconv.Itoa(n), func(t *testing.T) {
					t.Parallel()
					venceu, ms := 0, int64(0)
					for k := 0; k < lutas; k++ {
						s := novoVale(t, uint32(1000*n+10*nivel+k+1), 1, nivel)
						e := s.m.Masmorra.Portas[porta].Entrada
						s.m.Masmorra.levar(s.p[0], e.X, e.Y)
						s.entrar(s.p[0])
						s.cv.EscolherDificuldade(s.p[0], caso[0])
						s.cv.EscolherTime(s.p[0], n)
						s.lutar(atento, s.p[0])
						if s.cv.Estado == CovilVitoria {
							venceu++
							ms += s.cv.Fim - s.cv.Inicio
						}
					}
					t.Logf("%s vence %3d%%  %.1f min", t.Name(), 100*venceu/lutas, float64(ms)/float64(max(venceu, 1))/60_000)
				})
			}
		}
	}
}

// A dificuldade exige nível de todos, endurece a chefe e troca o material do prêmio.
func TestMasmorraDificuldades(t *testing.T) {
	s := novoVale(t, 33, 2, 24)
	a, b := s.p[0], s.p[1]
	s.agrupar(a, b)
	b.D.XP[PericiaCombate] = XpDoNivel(20)
	s.entrar(a)
	if s.cv.EscolherDificuldade(a, 2).Ok || s.cv.EscolherDificuldade(a, 3).Ok || s.cv.EscolherDificuldade(a, -1).Ok {
		t.Fatal("o Pesadelo exige 34, e fora da lista não há nada")
	}
	if r := s.cv.EscolherDificuldade(a, 1); !r.Ok {
		t.Fatal(r.Erro)
	}
	if r := s.m.Masmorra.Entrar(b); r.Ok || !strings.Contains(r.Erro, "24") {
		t.Fatalf("quem não tem o nível não entra na sala difícil: %+v", r)
	}
	s.cv.EscolherDificuldade(a, 0)
	cv := s.cv
	s.entrar(b)
	if s.cv != cv || cv.EscolherDificuldade(a, 1).Ok || cv.EscolherDificuldade(b, 0).Ok {
		t.Fatal("com alguém abaixo do nível não sobe, e só quem abriu escolhe")
	}
	cv.Sair(b)
	cv.EscolherDificuldade(a, 1)
	cv.EscolherTime(a, 2)
	if n := s.m.Nivel(cv.bots[0].p, PericiaCombate); n != 24 {
		t.Fatalf("companheiro no nível %d", n)
	}
	xp := a.D.XP[PericiaCombate]
	cv.Comecar(a)
	if cv.EscolherDificuldade(a, 0).Ok || cv.Chefe.VidaMax != math.Round(9000*DIFICULDADES_COVIL[1].Vida) {
		t.Fatalf("durante a luta não muda, e a vida cresce: %v", cv.Chefe.VidaMax)
	}
	s.vencer(a)
	n := 0
	for _, q := range PREMIO_COVIL {
		n += a.D.Cofre[q.Peca+"_lua"]
	}
	if n != 1 || a.D.XP[PericiaCombate]-xp != int(DIFICULDADES_COVIL[1].XP) {
		t.Fatalf("%d peças de prata-lua e %d de experiência", n, a.D.XP[PericiaCombate]-xp)
	}
	for _, d := range DIFICULDADES_COVIL {
		for _, q := range PREMIO_COVIL {
			if ITENS[q.Peca+"_"+d.sufixo].Nome == "" {
				t.Fatalf("não existe %s_%s", q.Peca, d.sufixo)
			}
		}
	}
}
