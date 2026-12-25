// A luta da Contadora de Cinzas, a chefe do Cofre das Cinzas (docs/PROPOSTA-COFRE.md). A sala, o time, a dificuldade
// e os prêmios são os mesmos de toda masmorra (covil.go e masmorra.go); aqui ficam só os golpes dela.

package jogo

import (
	"math"
	"slices"
)

const CONTADORA = "contadora_cinzas"

const (
	// A noite: faixas de fogo que varrem a sala sempre na mesma ordem, sorteada no começo da luta.
	noiteFaixas   = 4
	noiteAviso    = int64(1500)
	noiteEntre    = int64(1700)
	noiteEntreFim = int64(1400)
	noiteCada     = int64(19_000)
	noiteForca    = 1.1

	// A moeda: quem a recebe tem um tempo para se afastar antes de ela cair no chão.
	moedaPrazo = int64(4000)
	moedaAviso = int64(1200)
	moedaCada  = int64(15_000)
	moedaRaio  = 2
	moedaForca = 1.5

	// Os pratos: ela se fecha, e só abre com todos ocupados ao mesmo tempo.
	pratosCada   = int64(28_000)
	pratosPrazo  = int64(11_000)
	pratosFirmes = int64(1500)
	pratosMaximo = 3
	pratosForca  = 1.3
	pratosCura   = 0.04
	pratosAberta = int64(5000)
)

// FASES_COFRE descreve as fases para a tela.
var FASES_COFRE = []FaseModelo{
	{Nome: "A conta", Objetivo: "O fogo vem em faixas, sempre na mesma ordem: decore. Com a moeda em brasa, afaste-se dos colegas."},
	{Nome: "A balança", Objetivo: "Quando ela se fechar, ocupem todos os pratos ao mesmo tempo."},
	{Nome: "A sétima noite", Objetivo: "A ordem do fogo é a mesma, só que mais rápida."},
}

// faixasDoCofre são as seis partes da sala que o fogo cobre: três em pé e três deitadas (x, y, largura, altura).
var faixasDoCofre = [][4]int{
	{0, 0, 6, SALA_ALTURA}, {6, 0, 5, SALA_ALTURA}, {11, 0, 6, SALA_ALTURA},
	{0, 0, SALA_LARGURA, 4}, {0, 4, SALA_LARGURA, 5}, {0, 9, SALA_LARGURA, 4},
}

// pratosDoCofre são as casas onde os pratos aparecem, longe umas das outras.
var pratosDoCofre = [][2]int{{3, 5}, {13, 5}, {8, 10}}

type lutaCofre struct {
	cv *Covil

	noite    []int // ordem das faixas nesta luta
	faixa    int   // quantas desta noite já vieram
	noiteEm  int64
	moedaEm  int64
	moedaAte int64
	marcados []*Jogador
	pratos   []Ponto
	pratosEm int64
	fechaAte int64 // prazo para ocupar os pratos; 0 é porta aberta
	cheios   int64 // desde quando estão todos ocupados
}

func novaLutaCofre(cv *Covil) lutaPropria { return &lutaCofre{cv: cv} }

func (l *lutaCofre) limparChao() {
	l.faixa, l.moedaAte, l.marcados, l.pratos, l.fechaAte, l.cheios = 0, 0, nil, nil, 0, 0
}

func (l *lutaCofre) comecar() {
	t := l.cv.mundo.Agora
	ordem := []int{0, 1, 2, 3, 4, 5}
	for i := len(ordem) - 1; i > 0; i-- {
		j := int(l.cv.mundo.sorte() * float64(i+1))
		ordem[i], ordem[j] = ordem[j], ordem[i]
	}
	l.noite = ordem[:noiteFaixas]
	l.noiteEm, l.moedaEm, l.pratosEm = t+9000, t+5000, 0
}

func (l *lutaCofre) passo() {
	cv := l.cv
	t, c := cv.mundo.Agora, cv.Chefe
	if cv.Fase < 2 && c.Vida/c.VidaMax <= covilFases[cv.Fase+1] {
		cv.Fase++
		cv.limparChao()
		l.noiteEm, l.moedaEm, l.pratosEm = t+3000, max64i(l.moedaEm, t+6000), t+1500
		cv.mudou()
	}
	cv.cairNoChao()
	if cv.Estado != CovilLuta {
		return
	}
	if l.fechaAte != 0 {
		l.vigiarPratos()
		return
	}
	if t < cv.abertaAte {
		return
	}
	livres := cv.livres()
	if len(livres) == 0 {
		return
	}
	if l.moedaAte != 0 && t >= l.moedaAte {
		l.derramar()
	}
	if c.Aviso == nil {
		switch {
		case l.faixa > 0 || t >= l.noiteEm:
			l.queimar()
		case cv.Fase == 1 && l.moedaAte == 0 && len(cv.chao) == 0 && t >= l.pratosEm:
			l.fechar(livres)
			return
		case l.moedaAte == 0 && t >= l.moedaEm:
			l.marcar(livres)
		}
	}
	cv.agir(livres)
}

// cair anuncia um golpe em várias casas de uma vez, num efeito só.
func (l *lutaCofre) cair(casas [][2]int, aviso int64, forca float64) {
	cv := l.cv
	t := cv.mundo.Agora
	for _, q := range casas {
		cv.chao = append(cv.chao, alvoNoChao{x: q[0], y: q[1], desde: t, em: t + aviso, pedra: true, forca: forca})
	}
	cv.mundo.efeito(cv.Chefe.X, cv.Chefe.Y, map[string]any{"k": "pedra_batch", "ms": aviso, "pedras": casas})
}

// ===== a noite ==============================================================

func (l *lutaCofre) queimar() {
	cv := l.cv
	t := cv.mundo.Agora
	if t < l.noiteEm {
		return
	}
	entre := noiteEntre
	if cv.Fase == 2 {
		entre = noiteEntreFim
	}
	if l.faixa == 0 {
		cv.pose("noite", entre*int64(len(l.noite)))
	}
	f := faixasDoCofre[l.noite[l.faixa]]
	casas := make([][2]int, 0, f[2]*f[3])
	for y := f[1]; y < f[1]+f[3]; y++ {
		for x := f[0]; x < f[0]+f[2]; x++ {
			casas = append(casas, [2]int{cv.Sala.X + x, cv.Sala.Y + y})
		}
	}
	l.cair(casas, noiteAviso, noiteForca)
	cv.Chefe.LivreEm = max64i(cv.Chefe.LivreEm, t+entre) // enquanto o fogo corre, ela só ergue a chave
	l.noiteEm = t + entre
	if l.faixa++; l.faixa == len(l.noite) {
		l.faixa, l.noiteEm = 0, t+cv.cada(noiteCada)
	}
}

// ===== a moeda ==============================================================

func (l *lutaCofre) moedasDaVez() int {
	return 1 + l.cv.N/4 + l.cv.dif().Raizes
}

func (l *lutaCofre) marcar(livres []*Jogador) {
	cv := l.cv
	t := cv.mundo.Agora
	l.moedaAte = t + moedaPrazo
	l.moedaEm = t + cv.cada(moedaCada)
	l.marcados = nil
	soltos := slices.Clone(livres)
	for k := l.moedasDaVez(); k > 0 && len(soltos) > 0; k-- {
		i := int(cv.mundo.sorte() * float64(len(soltos)))
		l.marcados = append(l.marcados, soltos[i])
		cv.mundo.Evento(soltos[i], "luta", "Você está com a moeda em brasa. Afaste-se dos colegas, e saia de onde ela cair.")
		soltos = slices.Delete(soltos, i, i+1)
	}
	cv.pose("moeda", 900)
	cv.mudou()
}

// derramar faz cada moeda cair onde está quem a leva.
func (l *lutaCofre) derramar() {
	cv := l.cv
	for _, p := range l.marcados {
		if p.RenasceEm != 0 || !cv.Dentro(p) {
			continue
		}
		casas := [][2]int{}
		for y := p.Y - moedaRaio; y <= p.Y+moedaRaio; y++ {
			for x := p.X - moedaRaio; x <= p.X+moedaRaio; x++ {
				if cv.naSala(x, y) {
					casas = append(casas, [2]int{x, y})
				}
			}
		}
		l.cair(casas, moedaAviso, moedaForca)
	}
	l.marcados, l.moedaAte = nil, 0
	cv.mudou()
}

// ===== os pratos da balança =================================================

func (l *lutaCofre) fechar(livres []*Jogador) {
	cv := l.cv
	m, t, c := cv.mundo, cv.mundo.Agora, cv.Chefe
	n := min(len(livres), pratosMaximo)
	inicio := int(m.sorte() * float64(len(pratosDoCofre)))
	l.pratos = nil
	for k := 0; k < n; k++ {
		q := pratosDoCofre[(inicio+k)%len(pratosDoCofre)]
		l.pratos = append(l.pratos, Ponto{X: cv.Sala.X + q[0], Y: cv.Sala.Y + q[1]})
	}
	l.fechaAte, l.cheios = t+pratosPrazo, 0
	l.pratosEm = t + cv.cada(pratosCada)
	c.Dur, c.LivreEm = 0, l.fechaAte
	def, _ := Ficha(CONTADORA)
	m.dizer(c, def.Falas.Ajuda[0])
	cv.pose("fechar", pratosPrazo)
	cv.mudou()
}

func (l *lutaCofre) ocupado(q Ponto) bool {
	return slices.ContainsFunc(l.cv.livres(), func(p *Jogador) bool { return p.X == q.X && p.Y == q.Y })
}

func (l *lutaCofre) vigiarPratos() {
	cv := l.cv
	m, t, c := cv.mundo, cv.mundo.Agora, cv.Chefe
	if gente := len(cv.livres()); gente > 0 && gente < len(l.pratos) { // alguém caiu: não se pede o impossível
		l.pratos = l.pratos[:gente]
		cv.mudou()
	}
	if slices.ContainsFunc(l.pratos, func(q Ponto) bool { return !l.ocupado(q) }) {
		l.cheios = 0
	} else if l.cheios == 0 {
		l.cheios = t
	}
	abriu := l.cheios != 0 && t-l.cheios >= pratosFirmes
	if !abriu && t < l.fechaAte {
		return
	}
	l.pratos, l.fechaAte, l.cheios = nil, 0, 0
	l.noiteEm, l.moedaEm = max64i(l.noiteEm, t+pratosAberta+2000), max64i(l.moedaEm, t+pratosAberta+4000)
	if abriu {
		cv.abertaAte = t + pratosAberta
		c.LivreEm = cv.abertaAte
		cv.pose("aberta", pratosAberta)
		cv.mudou()
		return
	}
	c.LivreEm = t + 1500
	cv.pose("noite", 900)
	antes := c.Vida
	c.Vida = math.Min(c.VidaMax*covilFases[cv.Fase], c.Vida+math.Round(c.VidaMax*pratosCura))
	m.efeito(c.X, c.Y, map[string]any{"k": "cura", "i": c.ID, "v": c.Vida - antes})
	c.Mudou |= MudVida
	m.mudou(c)
	for _, p := range cv.livres() {
		m.Evento(p, "luta", "A conta não fechou: o cofre inteiro ardeu, e ela recuperou vida.")
		m.atingir(c, p, pratosForca)
	}
	cv.mudou()
}

// ===== o que a sala pergunta ================================================

// ajustar: fechada, nada a fere; aberta, o golpe vale mais.
func (l *lutaCofre) ajustar(dano float64) float64 {
	switch {
	case l.fechaAte != 0:
		return 0
	case l.cv.mundo.Agora < l.cv.abertaAte:
		return math.Round(dano * COVIL_BRASA)
	}
	return dano
}

func (l *lutaCofre) vista(v *VistaCovil) {
	v.Fechada, v.Moeda, v.Pratos = l.fechaAte, l.moedaAte, l.pratos
	for _, p := range l.marcados {
		v.Marcados = append(v.Marcados, p.ID)
	}
}

// ajudar é a vez de um companheiro: sai do fogo, leva a moeda para longe, ocupa um prato ou golpeia.
func (l *lutaCofre) ajudar(r *companheiro) {
	cv, p := l.cv, r.p
	m, c := cv.mundo, cv.Chefe
	perigo := map[[2]int]bool{}
	for _, a := range cv.chao {
		if m.Agora >= a.desde+companheiroReage && r.percebe(m, a.em, r.atento) {
			perigo[[2]int{a.x, a.y}] = true
		}
	}
	if perigo[[2]int{p.X, p.Y}] {
		x, y, perto := p.X, p.Y, math.MaxInt
		for i := cv.Sala.X; i < cv.Sala.X+cv.Sala.L; i++ {
			for j := cv.Sala.Y; j < cv.Sala.Y+cv.Sala.A; j++ {
				if d := cheb(p.X, p.Y, i, j)*2 + absInt(p.X-i) + absInt(p.Y-j); !perigo[[2]int{i, j}] && d < perto {
					x, y, perto = i, j, d
				}
			}
		}
		r.rumo(m, x, y)
		return
	}
	if a := c.Aviso; a != nil && m.Agora >= a.Desde+companheiroReage && cheb(p.X, p.Y, a.X, a.Y) <= a.Raio+1 && r.percebe(m, a.Desde, r.atento) {
		if cheb(p.X, p.Y, a.X, a.Y) <= a.Raio {
			p.Foco = nil
			r.fugir(m, a.X, a.Y)
		} else {
			m.Mover(p, 0, 0)
		}
		return
	}
	if slices.Contains(l.marcados, p) && r.percebe(m, l.moedaAte, r.atento) {
		var perto *Jogador
		for _, q := range cv.livres() {
			if q != p && (perto == nil || cheb(p.X, p.Y, q.X, q.Y) < cheb(p.X, p.Y, perto.X, perto.Y)) {
				perto = q
			}
		}
		if perto != nil && cheb(p.X, p.Y, perto.X, perto.Y) <= moedaRaio+1 {
			p.Foco = nil
			r.fugir(m, perto.X, perto.Y)
			return
		}
	}
	if l.fechaAte != 0 && m.Agora >= l.fechaAte-pratosPrazo+companheiroReage && (ehBot(p.D.ID) || r.percebe(m, l.fechaAte, r.atento+0.1)) { // ela avisa em voz alta
		if q := l.pratoDe(p); q != nil {
			r.rumo(m, q.X, q.Y)
			return
		}
	}
	if cheb(p.X, p.Y, c.X, c.Y) > 1 { // não atravessa o fogo que viu
		for q := range perigo {
			if cheb(q[0], q[1], p.X, p.Y) <= 1 {
				p.Foco = nil
				m.Mover(p, 0, 0)
				return
			}
		}
	}
	r.mirar(m, c.ID)
}

// pratoDe é o prato que cabe a alguém: o que já ocupa ou um dos vazios, repartidos com os bots na frente.
func (l *lutaCofre) pratoDe(p *Jogador) *Ponto {
	vazios := []*Ponto{}
	for i := range l.pratos {
		q := &l.pratos[i]
		if p.X == q.X && p.Y == q.Y {
			return q
		}
		if !l.ocupado(*q) {
			vazios = append(vazios, q)
		}
	}
	vez := 0
	for _, bots := range []bool{true, false} {
		for _, q := range l.cv.livres() {
			if ehBot(q.D.ID) != bots || slices.ContainsFunc(l.pratos, func(a Ponto) bool { return a.X == q.X && a.Y == q.Y }) {
				continue
			}
			if q == p {
				if vez < len(vazios) {
					return vazios[vez]
				}
				return nil
			}
			vez++
		}
	}
	return nil
}
