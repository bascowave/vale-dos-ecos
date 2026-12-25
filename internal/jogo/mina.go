// A luta da Lanterneira de Gelo, a chefe da Mina Congelada (docs/PROPOSTA-MINA.md). A sala, o time, a dificuldade
// e os prêmios são os mesmos de toda masmorra (covil.go e masmorra.go); aqui ficam só os golpes dela.

package jogo

import (
	"math"
	"slices"
)

const LANTERNEIRA = "lanterneira_gelo"

const (
	// O gelo racha em xadrez: metade das casas, depois a outra. O lugar seguro é onde acabou de rachar.
	xadrezLado     = 2
	xadrezVezes    = 2
	xadrezAviso    = int64(1400)
	xadrezEntre    = int64(1600)
	xadrezEntreFim = int64(1450)
	xadrezCada     = int64(15_000)
	xadrezForca    = 1.1

	// A avalanche atravessa a sala e deixa duas passagens, nunca a mais de 3 passos de ninguém.
	avalancheAviso = int64(1500)
	avalancheEntre = int64(400)
	avalancheCada  = int64(18_000)
	avalancheForca = 1.3

	// O apagão: só um lampião fica aceso, e ele muda de lugar. Longe da luz, o frio fere a cada segundo.
	apagaoCada  = int64(30_000)
	apagaoLuzes = 2
	luzDura     = int64(6500)
	luzFolga    = int64(2800) // tempo para chegar à luz antes de o frio ferir
	luzRaio     = 2
	frioCada    = int64(1000)
	frioForca   = 0.8
	apagaoCura  = 0.04
	minaAberta  = int64(5000)
)

// FASES_MINA descreve as fases para a tela.
var FASES_MINA = []FaseModelo{
	{Nome: "O turno", Objetivo: "O gelo racha em xadrez: pise onde acabou de rachar. Na avalanche, corra para a passagem."},
	{Nome: "O apagão", Objetivo: "Fique perto do lampião aceso, que muda de lugar. Com todos na luz no fim, a lanterna dela racha."},
	{Nome: "A última subida", Objetivo: "O gelo racha mais depressa. Aguente até o fim do turno."},
}

// lampioesDaMina são as casas onde a luz pode acender.
var lampioesDaMina = [][2]int{{3, 3}, {13, 3}, {13, 9}, {3, 9}}

type lutaMina struct {
	cv *Covil

	racha       int // quantas vezes o gelo já rachou neste golpe
	lado        int // a metade do xadrez que racha primeiro
	xadrezEm    int64
	avalancheEm int64
	apagaoEm    int64
	apagaoAte   int64 // 0 é sala iluminada
	lampiao     int
	luzDesde    int64
	luzes       int // quantas já acenderam neste apagão
	frioEm      int64
}

func novaLutaMina(cv *Covil) lutaPropria { return &lutaMina{cv: cv} }

func (l *lutaMina) limparChao() { l.racha, l.apagaoAte, l.luzes = 0, 0, 0 }

func (l *lutaMina) comecar() {
	t := l.cv.mundo.Agora
	l.xadrezEm, l.avalancheEm, l.apagaoEm = t+6000, t+14_000, 0
}

func (l *lutaMina) passo() {
	cv := l.cv
	t, c := cv.mundo.Agora, cv.Chefe
	if cv.Fase < 2 && c.Vida/c.VidaMax <= covilFases[cv.Fase+1] {
		cv.Fase++
		cv.limparChao()
		l.xadrezEm, l.avalancheEm, l.apagaoEm = t+3000, t+11_000, t+1500
		cv.mudou()
	}
	cv.cairNoChao()
	if cv.Estado != CovilLuta {
		return
	}
	if l.apagaoAte != 0 {
		l.vigiarLuz()
	}
	if t < cv.abertaAte {
		return
	}
	livres := cv.livres()
	if len(livres) == 0 {
		return
	}
	if c.Aviso == nil && l.apagaoAte == 0 {
		switch {
		case l.racha > 0:
			l.rachar()
		case len(cv.chao) > 0: // um golpe de cada vez
		case cv.Fase == 1 && t >= l.apagaoEm:
			l.apagar()
		case t >= l.xadrezEm:
			l.rachar()
		case t >= l.avalancheEm:
			l.despencar()
		}
	}
	cv.agir(livres)
}

// ===== o gelo em xadrez =====================================================

func (l *lutaMina) rachar() {
	cv := l.cv
	t := cv.mundo.Agora
	if t < l.xadrezEm {
		return
	}
	vezes, entre := xadrezVezes+cv.dif().Raizes, xadrezEntre
	if cv.Fase == 2 {
		entre = xadrezEntreFim
	}
	if l.racha == 0 {
		l.lado = int(cv.mundo.sorte() * 2)
		cv.pose("rachar", entre*int64(vezes))
	}
	casas := [][2]int{}
	for y := 0; y < cv.Sala.A; y++ {
		for x := 0; x < cv.Sala.L; x++ {
			if (x/xadrezLado+y/xadrezLado+l.lado+l.racha)%2 == 0 {
				casas = append(casas, [2]int{cv.Sala.X + x, cv.Sala.Y + y})
			}
		}
	}
	cv.cair(casas, xadrezAviso, xadrezForca)
	cv.Chefe.LivreEm = max64i(cv.Chefe.LivreEm, t+entre)
	l.xadrezEm = t + entre
	if l.racha++; l.racha == vezes {
		l.racha, l.xadrezEm = 0, t+cv.cada(xadrezCada)
		l.avalancheEm = max64i(l.avalancheEm, t+entre+3000)
	}
}

// ===== a avalanche ==========================================================

// despencar derruba a neve em três pedaços da sala, de um lado para o outro. Duas passagens ficam livres.
func (l *lutaMina) despencar() {
	cv := l.cv
	m, t := cv.mundo, cv.mundo.Agora
	alto, daDireita := 1+int(m.sorte()*3), m.sorte() < 0.5
	passagem := func(y int) bool { return y == alto || y == alto+1 || y == alto+7 || y == alto+8 }
	for k := 0; k < 3; k++ {
		de, ate := k*6, min((k+1)*6, cv.Sala.L)
		vez := k
		if daDireita {
			vez = 2 - k
		}
		casas := [][2]int{}
		for y := 0; y < cv.Sala.A; y++ {
			for x := de; x < ate && !passagem(y); x++ {
				casas = append(casas, [2]int{cv.Sala.X + x, cv.Sala.Y + y})
			}
		}
		cv.cair(casas, avalancheAviso+avalancheEntre*int64(vez), avalancheForca)
	}
	dura := avalancheAviso + 2*avalancheEntre
	cv.pose("avalanche", dura)
	cv.Chefe.LivreEm = max64i(cv.Chefe.LivreEm, t+dura)
	l.avalancheEm = t + cv.cada(avalancheCada)
	l.xadrezEm = max64i(l.xadrezEm, t+dura+3000)
}

// ===== o apagão =============================================================

func (l *lutaMina) apagar() {
	cv := l.cv
	m, t, c := cv.mundo, cv.mundo.Agora, cv.Chefe
	l.apagaoAte = t + luzDura*apagaoLuzes
	l.apagaoEm = t + cv.cada(apagaoCada)
	l.luzes = 0
	l.acender()
	c.PancadaEm = l.apagaoAte + minaAberta + 2000 // no escuro ela não anuncia pancada: ninguém é tirado da luz
	def, _ := Ficha(LANTERNEIRA)
	m.dizer(c, def.Falas.Ajuda[0])
	cv.pose("apagar", l.apagaoAte-t)
}

// acender muda a luz para outro lampião.
func (l *lutaMina) acender() {
	cv := l.cv
	t := cv.mundo.Agora
	if l.luzes == 0 {
		l.lampiao = int(cv.mundo.sorte() * float64(len(lampioesDaMina)))
	} else {
		l.lampiao = (l.lampiao + 1 + int(cv.mundo.sorte()*float64(len(lampioesDaMina)-1))) % len(lampioesDaMina)
	}
	l.luzes++
	l.luzDesde, l.frioEm = t, t+luzFolga
	cv.mudou()
}

func (l *lutaMina) luz() Ponto {
	q := lampioesDaMina[l.lampiao]
	return Ponto{X: l.cv.Sala.X + q[0], Y: l.cv.Sala.Y + q[1]}
}

func (l *lutaMina) aquecido(x, y int) bool {
	q := l.luz()
	return cheb(x, y, q.X, q.Y) <= luzRaio
}

func (l *lutaMina) vigiarLuz() {
	cv := l.cv
	m, t, c := cv.mundo, cv.mundo.Agora, cv.Chefe
	if t >= l.apagaoAte {
		l.apagaoAte = 0
		l.xadrezEm, l.avalancheEm = max64i(l.xadrezEm, t+minaAberta+2000), max64i(l.avalancheEm, t+minaAberta+9000)
		if !slices.ContainsFunc(cv.livres(), func(p *Jogador) bool { return !l.aquecido(p.X, p.Y) }) {
			cv.abertaAte = t + minaAberta
			c.LivreEm = cv.abertaAte
			cv.pose("aberta", minaAberta)
			cv.mudou()
			return
		}
		antes := c.Vida
		c.Vida = math.Min(c.VidaMax*covilFases[cv.Fase], c.Vida+math.Round(c.VidaMax*apagaoCura))
		m.efeito(c.X, c.Y, map[string]any{"k": "cura", "i": c.ID, "v": c.Vida - antes})
		c.Mudou |= MudVida
		m.mudou(c)
		for _, p := range cv.dentro {
			m.Evento(p, "luta", "Faltou alguém na luz: a lanterna dela se refez, e ela recuperou vida.")
		}
		cv.mudou()
		return
	}
	if t >= l.frioEm {
		l.frioEm = t + frioCada
		for _, p := range cv.livres() {
			if !l.aquecido(p.X, p.Y) {
				m.atingir(c, p, frioForca)
			}
		}
	}
	if l.luzes < apagaoLuzes && t >= l.luzDesde+luzDura {
		l.acender()
	}
}

// ===== o que a sala pergunta ================================================

// ajustar: com a lanterna rachada, o golpe vale mais.
func (l *lutaMina) ajustar(dano float64) float64 {
	if l.cv.mundo.Agora < l.cv.abertaAte {
		return math.Round(dano * COVIL_BRASA)
	}
	return dano
}

func (l *lutaMina) vista(v *VistaCovil) {
	if l.apagaoAte != 0 {
		q := l.luz()
		v.Apagao, v.Lampiao, v.LuzRaio = l.apagaoAte, &q, luzRaio
	}
}

// ajudar é a vez de um companheiro: sai do gelo, corre para a luz ou golpeia.
func (l *lutaMina) ajudar(r *companheiro) {
	cv, p := l.cv, r.p
	m, c := cv.mundo, cv.Chefe
	perigo, feito := r.desviar(cv)
	if feito {
		return
	}
	if l.apagaoAte != 0 && m.Agora >= l.luzDesde+companheiroReage &&
		(ehBot(p.D.ID) || r.percebe(m, [2]int64{l.apagaoAte, int64(l.luzes)}, r.atento+0.1)) {
		q := l.luz()
		if !l.aquecido(p.X, p.Y) {
			r.rumo(m, q.X, q.Y)
			return
		}
		if cheb(p.X, p.Y, c.X, c.Y) > 1 { // só chega perto dela sem sair da luz
			x, y, perto := p.X, p.Y, math.MaxInt
			for i := c.X - 1; i <= c.X+1; i++ {
				for j := c.Y - 1; j <= c.Y+1; j++ {
					if d := cheb(p.X, p.Y, i, j); (i != c.X || j != c.Y) && cv.naSala(i, j) && l.aquecido(i, j) && d < perto {
						x, y, perto = i, j, d
					}
				}
			}
			r.rumo(m, x, y)
			return
		}
	}
	r.avancar(cv, perigo)
}
