// A sala de um grupo numa masmorra e a luta da Escora Viva, a chefe do Covil das Raízes (docs/PROPOSTA-COVIL.md).
// Cada Covil é uma sala, também das outras masmorras: nelas, os golpes da chefe ficam em `luta` (cofre.go e mina.go).
// Quem abre as salas, cuida das entradas e dos prêmios é a Masmorra (masmorra.go).

package jogo

import (
	"fmt"
	"math"
	"sort"
)

// EVENTO_COVIL marca as criaturas das salas no campo Evento. De qual sala é, diz o campo SalaID.
const EVENTO_COVIL = "covil"

const (
	ESCORA = "escora_viva"
	CASULO = "covil_casulo"
	RAIZ   = "covil_raiz"
)

const (
	SALA_LARGURA = 17
	SALA_ALTURA  = 13

	COVIL_MAXIMO     = 5
	COVIL_VIDA       = 4800.0
	COVIL_VIDA_EXTRA = 4200.0
	COVIL_FURIA_APOS = int64(7 * 60_000)
	COVIL_FURIA      = 2.0
	COVIL_FASE3      = 1.15 // quanto os golpes crescem na última fase
	COVIL_BRASA      = 1.6  // dano no peito aberto

	raizAviso    = int64(1200)
	raizCada     = int64(13_000)
	raizCadaFim  = int64(10_000)
	raizGolpes   = 3
	casuloCada   = int64(28_000)
	casuloPrazo  = int64(15_000)
	casuloVida   = 150.0
	casuloExtra  = 90.0
	casuloCura   = 0.04
	casuloAberta = int64(4000)

	escorarDura   = int64(8000)
	escorarCada   = int64(24_000)
	escorarFolga  = int64(3000) // tempo para correr até a chefe antes da primeira pedra
	escorarAbrigo = 2
	pedraCada     = int64(1500)
	pedraAviso    = int64(700)
	pedraForca    = 1.2

	covilRecomeca = int64(8000)

	covilAtaqueBase = 35
)

var covilFases = []float64{1, 0.65, 0.3}

// FASES_COVIL descreve as fases para a tela.
var FASES_COVIL = []FaseModelo{
	{Nome: "A passagem", Objetivo: "Saia do chão marcado. Se a raiz prender alguém, 3 golpes soltam."},
	{Nome: "O abrigo", Objetivo: "Quebre os casulos em 15 s: o peito dela se abre."},
	{Nome: "O teto", Objetivo: "Quando ela erguer a viga, corra para perto dela e golpeie a brasa."},
}

// CRIATURAS_COVIL fica fora de CRIATURAS e de CRIATURAS_EVENTO: nada disto aparece no jogo comum.
var CRIATURAS_COVIL = map[string]Criatura{
	ESCORA: {
		Nome: "Escora Viva", Nivel: 20, Vida: int(COVIL_VIDA), Ataque: covilAtaqueBase, Defesa: 10, Passo: 420, Saque: []Saque{},
		Pancada: &Pancada{Cada: 7000, Aviso: 1300, Raio: 2, Forca: 2.2, Onde: "alvo"},
		Troca:   8000,
		Falas: &Falas{Inicio: "Por aqui não. O teto está cedendo.", Ajuda: []string{"Fica quieto aí. Já passa."},
			Furia: "Falta gente. AINDA FALTA GENTE.", Queda: "Passou todo mundo? Então eu solto."},
	},
	CASULO: {Nome: "Casulo", Nivel: 20, Vida: int(casuloVida), Passo: 1000, Saque: []Saque{}},
	RAIZ:   {Nome: "Raiz", Nivel: 20, Vida: raizGolpes, Passo: 1000, Saque: []Saque{}},
	CONTADORA: {
		Nome: "Contadora de Cinzas", Nivel: 20, Vida: int(COVIL_VIDA), Ataque: covilAtaqueBase, Defesa: 10, Passo: 420, Saque: []Saque{},
		Pancada: &Pancada{Cada: 7000, Aviso: 1300, Raio: 2, Forca: 2.2, Onde: "alvo"},
		Troca:   8000,
		Falas: &Falas{Inicio: "O cofre só abre para o dono. Qual é o seu nome?", Ajuda: []string{"Um momento. Vou contar de novo."},
			Furia: "Está errado! Conta OUTRA VEZ!", Queda: "Fechou. Pode levar, então."},
	},
	LANTERNEIRA: {
		Nome: "Lanterneira de Gelo", Nivel: 20, Vida: int(COVIL_VIDA), Ataque: covilAtaqueBase, Defesa: 10, Passo: 420, Saque: []Saque{},
		Pancada: &Pancada{Cada: 7000, Aviso: 1300, Raio: 2, Forca: 2.2, Onde: "alvo"},
		Troca:   8000,
		Falas: &Falas{Inicio: "Cuidado com o degrau. Esta luz é para quem volta.", Ajuda: []string{"Fiquem na luz. Fiquem na luz."},
			Furia: "Apagou! Eles não vão achar o CAMINHO!", Queda: "Já subiram todos? Então pode apagar."},
	},
}

// covilComida é quanta comida leva um companheiro (e quem usa o servidor de teste).
const covilComida = 30

// EstadoCovil é o momento da sala.
type EstadoCovil string

const (
	CovilEspera  EstadoCovil = "espera"
	CovilLuta    EstadoCovil = "luta"
	CovilVitoria EstadoCovil = "vitoria"
	CovilDerrota EstadoCovil = "derrota"
)

// alvoNoChao é um golpe anunciado numa casa só: brasa que vira raiz ou pedra do teto.
type alvoNoChao struct {
	x, y  int
	desde int64
	em    int64
	pedra bool
	forca float64 // quanto fere, se não for o de uma pedra
}

// lutaPropria são os golpes de uma chefe que não é a Escora Viva.
type lutaPropria interface {
	comecar()
	passo()
	limparChao()
	ajustar(dano float64) float64 // o dano de um golpe na chefe
	ajudar(r *companheiro)        // a vez de um companheiro
	vista(v *VistaCovil)
}

// PartesCovil é o que cada um fez na luta.
type PartesCovil struct {
	Nome   string  `json:"nome"`
	Dano   float64 `json:"dano"`
	Caiu   bool    `json:"caiu"`
	Comeu  int     `json:"comeu"`
	Premio string  `json:"-"` // peça que ganhou
	comida int
	saiu   bool // foi embora antes do fim
	modos  map[string]float64
}

// Covil é a sala de um grupo.
type Covil struct {
	mundo       *Mundo
	masmorra    *Masmorra
	porta       *portaMasmorra
	luta        lutaPropria // nil é a luta da Escora Viva
	ID          uint32
	Dificuldade int // posição em DIFICULDADES_COVIL
	Time        int // tamanho do time: as vagas que sobram são dos companheiros
	pedido      int
	grupo       int64 // quem pode entrar depois; 0 é uma sala de uma pessoa só
	bots        []*companheiro
	pilotos     map[*Jogador]*companheiro // jogadores reais conduzidos pelo passo de plano "masmorra"

	Sala   struct{ X, Y, L, A int }
	Estado EstadoCovil
	Versao int
	N      int // quantos começaram a luta
	Fase   int
	Chefe  *CriaturaViva

	dentro    []*Jogador
	presos    map[*Jogador]*CriaturaViva
	guardados map[*Jogador]*CriaturaViva
	casulos   []*CriaturaViva
	chao      []alvoNoChao
	partes    map[*Jogador]*PartesCovil

	Inicio      int64
	Fim         int64
	raizEm      int64
	casuloEm    int64
	casuloAte   int64
	escorarEm   int64
	escorandoAt int64
	pedraEm     int64
	abertaAte   int64
	recomecaEm  int64
}

// abrirSala cava a sala no canto do vale onde menos se passa. Recursos e criaturas pesam:
// a sala não toma lugar de coleta.
func (m *Mapa) abrirSala(chao uint8, outras []*portaMasmorra) (int, int) {
	const borda = 3
	l, a := SALA_LARGURA+2*borda, SALA_ALTURA+2*borda
	ocupado := make([]int, m.Lado*m.Lado)
	for i, v := range m.alcance {
		ocupado[i] = int(v)
	}
	marcar := func(x, y, peso int) {
		if m.Dentro(x, y) {
			ocupado[m.I(x, y)] += peso
		}
	}
	for _, e := range m.Estruturas {
		marcar(e.X, e.Y, 10_000)
	}
	for _, o := range outras { // nem a sala de outra masmorra; as paredes podem ser as mesmas
		for y := o.Sala.Y; y < o.Sala.Y+SALA_ALTURA; y++ {
			for x := o.Sala.X; x < o.Sala.X+SALA_LARGURA; x++ {
				marcar(x, y, 10_000)
			}
		}
	}
	for _, c := range m.Casas {
		for y := c.Y; y < c.Y+c.A; y++ {
			for x := c.X; x < c.X+c.L; x++ {
				marcar(x, y, 10_000)
			}
		}
	}
	for _, l := range LUGARES { // nem o centro de um lugar, nem um vilarejo
		for y := l.Y - 4; y <= l.Y+4; y++ {
			for x := l.X - 4; x <= l.X+4; x++ {
				marcar(x, y, 10_000)
			}
		}
	}
	for _, r := range m.Recursos {
		marcar(r.X, r.Y, 5000)
	}
	for _, q := range m.Criaturas {
		marcar(q.X, q.Y, 1000)
	}
	mx, my, menor := 0, 0, math.MaxInt
	for y := 0; y+a <= m.Lado; y++ {
		for x := 0; x+l <= m.Lado; x++ {
			s := 0
			for j := y; j < y+a && s < menor; j++ {
				for i := x; i < x+l; i++ {
					s += ocupado[m.I(i, j)]
				}
			}
			if s < menor {
				mx, my, menor = x, y, s
			}
		}
	}
	na := func(x, y int) bool { return x >= mx && x < mx+l && y >= my && y < my+a }
	sx, sy := mx+borda, my+borda
	for y := my; y < my+a; y++ {
		for x := mx; x < mx+l; x++ {
			k := m.I(x, y)
			if x >= sx && x < sx+SALA_LARGURA && y >= sy && y < sy+SALA_ALTURA {
				m.Chao[k], m.Bloqueado[k] = chao, 0
			} else {
				m.Chao[k], m.Bloqueado[k] = T.Penhasco, 1
			}
		}
	}
	cenario := m.Cenario[:0]
	for _, e := range m.Cenario {
		if !na(e.X, e.Y) {
			cenario = append(cenario, e)
		}
	}
	m.Cenario = cenario
	m.alcance = m.alcancaveis()
	for i := range m.Recursos { // o que se colhia ali passa para o descampado mais próximo, onde não fecha caminho
		if r := &m.Recursos[i]; na(r.X, r.Y) {
			r.X, r.Y = m.livrePerto(r.X, r.Y, 1)
			m.Bloqueado[m.I(r.X, r.Y)] = 1
			m.alcance = m.alcancaveis()
		}
	}
	for i := range m.Criaturas { // e quem vivia ali, para a casa livre mais próxima
		if c := &m.Criaturas[i]; na(c.X, c.Y) {
			c.X, c.Y = m.livrePerto(c.X, c.Y, 0)
		}
	}
	return sx, sy
}

// livrePerto é a casa mais próxima a que se chega a pé e onde nenhuma criatura nasce, com `folga` casas livres em volta.
func (m *Mapa) livrePerto(x, y, folga int) (int, int) {
	aberta := func(a, b int) bool {
		for j := b - folga; j <= b+folga; j++ {
			for i := a - folga; i <= a+folga; i++ {
				if !m.Livre(i, j) || m.alcance[m.I(i, j)] == 0 {
					return false
				}
			}
		}
		return true
	}
	for d := 1; d < m.Lado; d++ {
		for b := y - d; b <= y+d; b++ {
			for a := x - d; a <= x+d; a++ {
				if cheb(a, b, x, y) != d || !aberta(a, b) {
					continue
				}
				usada := false
				for _, c := range m.Criaturas {
					usada = usada || (c.X == a && c.Y == b)
				}
				if !usada {
					return a, b
				}
			}
		}
	}
	return x, y
}

func novoCovil(mm *Masmorra, po *portaMasmorra, id uint32) *Covil {
	cv := &Covil{mundo: mm.mundo, masmorra: mm, porta: po, ID: id, Estado: CovilEspera, Versao: 1, Time: COVIL_TIME, pedido: COVIL_TIME, Sala: po.Sala}
	if po.modelo.luta != nil {
		cv.luta = po.modelo.luta(cv)
	}
	cv.limpar()
	return cv
}

func (cv *Covil) limpar() {
	cv.presos, cv.guardados = map[*Jogador]*CriaturaViva{}, map[*Jogador]*CriaturaViva{}
	cv.partes = map[*Jogador]*PartesCovil{}
	cv.pilotos = map[*Jogador]*companheiro{}
	cv.casulos, cv.chao = nil, nil
	cv.N, cv.Fase = 0, 0
	cv.escorandoAt, cv.abertaAte, cv.casuloAte, cv.recomecaEm = 0, 0, 0, 0
	if cv.luta != nil {
		cv.luta.limparChao()
	}
}

func (cv *Covil) naSala(x, y int) bool { return cv.porta.naSala(x, y) }

// Dentro diz se o jogador está na sala por ter entrado nela. Quem cai sai da lista na hora.
func (cv *Covil) Dentro(p *Jogador) bool {
	if cv == nil {
		return false
	}
	for _, q := range cv.dentro {
		if q == p {
			return true
		}
	}
	return false
}

func (cv *Covil) mudou() { cv.Versao++ }

// ===== entrar, começar e sair ===============================================

// receber põe o jogador na sala. Quem confere se ele pode entrar é a Masmorra.
func (cv *Covil) receber(p *Jogador) {
	m := cv.mundo
	if p.D.Plano != nil && !cv.masmorra.noPasso(p, cv.porta.modelo.ID) {
		m.EncerrarPlano(p, "parado", "Rotina encerrada para entrar na masmorra.")
	}
	m.largar(p)
	p.Veneno = nil
	cv.dentro = append(cv.dentro, p)
	p.SalaID = cv.ID
	m.tocarLook(p)
	p.Mudou |= MudVida | MudMaxVidaLv
	MarcarEuSujo(p, EuVitals|EuXP|EuInv|EuDesgaste|EuEquipado|EuFlags)
	x, y := cv.lugar()
	cv.masmorra.levar(p, x, y)
	if cv.Chefe == nil {
		cv.Chefe = cv.surgir(cv.porta.modelo.Chefe, cv.Sala.X+cv.Sala.L/2, cv.Sala.Y+3, COVIL_VIDA)
	}
	cv.acertarTime()
	cv.mudou()
}

// lugar é uma casa livre na fila de entrada, ao pé da sala.
func (cv *Covil) lugar() (int, int) {
	y := cv.Sala.Y + cv.Sala.A - 2
	for _, d := range []int{0, -1, 1, -2, 2, -3, 3} {
		x, livre := cv.Sala.X+cv.Sala.L/2+d, true
		for _, q := range cv.dentro {
			livre = livre && (q.X != x || q.Y != y)
		}
		if livre {
			return x, y
		}
	}
	return cv.Sala.X + cv.Sala.L/2, y
}

// surgir cria uma criatura desta sala.
func (cv *Covil) surgir(tipo string, x, y int, vida float64) *CriaturaViva {
	c := cv.mundo.Surgir(tipo, x, y, EVENTO_COVIL, vida)
	c.SalaID = cv.ID
	return c
}

// pessoas são os jogadores de verdade na sala, na ordem em que entraram. O primeiro é quem manda nela.
func (cv *Covil) pessoas() []*Jogador {
	out := []*Jogador{}
	for _, p := range cv.dentro {
		if !ehBot(p.D.ID) {
			out = append(out, p)
		}
	}
	return out
}

func (cv *Covil) dono(p *Jogador) bool {
	l := cv.pessoas()
	return len(l) > 0 && l[0] == p
}

// EscolherTime muda o tamanho do time. Os companheiros ocupam o que falta.
func (cv *Covil) EscolherTime(p *Jogador, n int) Resultado {
	switch {
	case !cv.dono(p):
		return Falha("Só quem abriu a sala escolhe o time.")
	case cv.Estado != CovilEspera:
		return Falha("A luta já começou.")
	case n < len(cv.pessoas()) || n < 1 || n > COVIL_MAXIMO:
		return Falha(fmt.Sprintf("O time vai de %d a %d.", max(1, len(cv.pessoas())), COVIL_MAXIMO))
	}
	cv.pedido = n
	cv.acertarTime()
	cv.mudou()
	return Resultado{Ok: true}
}

// dif são as regras da dificuldade escolhida.
func (cv *Covil) dif() *DificuldadeCovil { return &cv.porta.modelo.Dificuldades[cv.Dificuldade] }

// ficha é a da chefe desta sala.
func (cv *Covil) ficha() Criatura { return CRIATURAS_COVIL[cv.porta.modelo.Chefe] }

// EscolherDificuldade troca a dificuldade antes da luta. Todas as pessoas da sala precisam ter o nível dela.
func (cv *Covil) EscolherDificuldade(p *Jogador, n int) Resultado {
	switch {
	case !cv.dono(p):
		return Falha("Só quem abriu a sala escolhe a dificuldade.")
	case cv.Estado != CovilEspera:
		return Falha("A luta já começou.")
	case n < 0 || n >= len(cv.porta.modelo.Dificuldades):
		return Falha("Essa dificuldade não existe.")
	}
	d := cv.porta.modelo.Dificuldades[n]
	for _, q := range cv.pessoas() {
		if nivel := cv.mundo.Nivel(q, PericiaCombate); nivel < d.Nivel && !cv.masmorra.Teste {
			return Falha(fmt.Sprintf("O %s exige combate %d; o de %s é %d.", d.Nome, d.Nivel, q.D.Nome, nivel))
		}
	}
	cv.Dificuldade = n
	if cv.masmorra.Teste {
		for _, q := range cv.pessoas() {
			cv.masmorra.emprestar(q, d.Nivel)
		}
	}
	cv.acertarTime()
	cv.mudou()
	return Resultado{Ok: true}
}

// acertarTime chama ou dispensa companheiros, no nível médio de quem entrou.
func (cv *Covil) acertarTime() {
	gente := cv.pessoas()
	cv.Time = max(cv.pedido, len(gente))
	nivel := 0
	for _, p := range gente {
		nivel += cv.mundo.Nivel(p, PericiaCombate)
	}
	if len(gente) > 0 {
		nivel = max(cv.dif().Nivel, (nivel+len(gente)/2)/len(gente))
	}
	if len(cv.bots) == cv.Time-len(gente) && (len(cv.bots) == 0 || cv.mundo.Nivel(cv.bots[0].p, PericiaCombate) == nivel) {
		return
	}
	cv.dispensar()
	if len(gente) == 0 {
		return
	}
	for n := cv.Time - len(gente); n > 0; n-- {
		r := cv.masmorra.novoCompanheiro(len(cv.bots), nivel, cv.porta)
		r.p.SalaID = cv.ID
		r.p.X, r.p.Y = cv.lugar()
		cv.mundo.Moradores[r.p.D.ID] = true // de fora de conquistas, economia e classificações
		cv.mundo.por(r.p)
		cv.bots = append(cv.bots, r)
		cv.dentro = append(cv.dentro, r.p)
	}
}

func (cv *Covil) dispensar() {
	for _, r := range cv.bots {
		cv.mundo.esquecer(r.p)
		cv.mundo.tirar(r.p)
		delete(cv.mundo.Moradores, r.p.D.ID)
	}
	cv.bots = nil
	cv.dentro = cv.pessoas()
}

// Sair devolve o jogador à entrada.
func (cv *Covil) Sair(p *Jogador) Resultado {
	if !cv.Dentro(p) {
		return Falha("Você não está na sala.")
	}
	cv.embora(p)
	return Resultado{Ok: true}
}

// embora tira da sala quem ainda está de pé, para a entrada.
func (cv *Covil) embora(p *Jogador) {
	cv.retirar(p)
	if q := cv.partes[p]; q != nil && cv.Estado == CovilLuta {
		q.saiu = true
	}
	p.SalaID = SalaMundo
	e := cv.porta.Entrada
	cv.masmorra.levar(p, e.X, e.Y)
	if cv.Estado == CovilEspera {
		cv.acertarTime()
	}
}

// reescalarCompanheiros rebaixa o nível e equipamento dos bots em luta se quem
// ficou na sala tiver média menor do que o nível inicial (impede carregar novatos
// entrando com um veterano para gerar bots de nível alto e abandonando em seguida).
func (cv *Covil) reescalarCompanheiros() {
	if len(cv.bots) == 0 {
		return
	}
	gente := cv.pessoas()
	if len(gente) == 0 {
		return
	}
	soma := 0
	for _, q := range gente {
		soma += cv.mundo.Nivel(q, PericiaCombate)
	}
	alvo := max(cv.dif().Nivel, (soma+len(gente)/2)/len(gente))
	mudou := false
	for _, r := range cv.bots {
		if r.p.RenasceEm != 0 {
			continue
		}
		atual := cv.mundo.Nivel(r.p, PericiaCombate)
		if atual <= alvo {
			continue
		}
		mudou = true
		vidaMaxAntes := float64(cv.mundo.VidaMaxima(r.p))
		frac := 1.0
		if vidaMaxAntes > 0 {
			frac = r.p.D.Vida / vidaMaxAntes
		}
		comidaRestante := cv.comida(r.p)
		for k := range r.p.D.Mochila {
			if ITENS[k].Cura > 0 {
				delete(r.p.D.Mochila, k)
			}
		}
		r.p.D.XP[PericiaCombate] = XpDoNivel(alvo)
		vestir(r.p.D, alvo)
		for k := range r.p.D.Mochila {
			if ITENS[k].Cura > 0 {
				if comidaRestante <= 0 {
					delete(r.p.D.Mochila, k)
				} else if r.p.D.Mochila[k] > comidaRestante {
					r.p.D.Mochila[k] = comidaRestante
				}
			}
		}
		novaMax := float64(cv.mundo.VidaMaxima(r.p))
		if r.p.D.Vida > 0 {
			r.p.D.Vida = math.Min(novaMax, math.Max(1, math.Round(novaMax*frac)))
		}
		r.p.LookVer++
		r.p.Mudou |= MudVida | MudMaxVidaLv | MudLook
		cv.mundo.mudou(r.p)
	}
	if mudou {
		cv.mudou()
	}
}

func (cv *Covil) retirar(p *Jogador) {
	cv.livrar(p)
	delete(cv.pilotos, p)
	for i, q := range cv.dentro {
		if q == p {
			cv.dentro = append(cv.dentro[:i:i], cv.dentro[i+1:]...)
			break
		}
	}
	if cv.Chefe != nil && cv.Chefe.Alvo == p {
		cv.Chefe.Alvo = nil
	}
	if cv.Estado == CovilLuta {
		cv.reescalarCompanheiros()
	}
	cv.mudou()
}

// livrar tira o jogador da raiz ou do casulo em que estiver.
func (cv *Covil) livrar(p *Jogador) {
	if r := cv.presos[p]; r != nil {
		delete(cv.presos, p)
		cv.mundo.Remover(r)
	}
	delete(cv.guardados, p)
}

// Comecar inicia a luta com quem está na sala.
func (cv *Covil) Comecar(p *Jogador) Resultado {
	if p.RenasceEm != 0 {
		return Falha("Você está caído.")
	}
	if !cv.Dentro(p) {
		return Falha("Entre na sala primeiro.")
	}
	if cv.Estado != CovilEspera || cv.Chefe == nil {
		return Falha("A luta já começou.")
	}
	if !cv.dono(p) {
		return Falha("Quem começa a luta é " + cv.pessoas()[0].D.Nome + ".")
	}
	cv.iniciar()
	return Resultado{Ok: true}
}

func (cv *Covil) iniciar() {
	t, c := cv.mundo.Agora, cv.Chefe
	cv.limpar()
	cv.Estado, cv.N, cv.Inicio = CovilLuta, len(cv.dentro), t
	c.VidaMax = math.Round((COVIL_VIDA + COVIL_VIDA_EXTRA*float64(cv.N-1)) * cv.dif().Vida)
	c.Vida = c.VidaMax
	c.LutaDesde, c.PancadaEm, c.LivreEm = t, t+3000, t+1000
	cv.raizEm = t + 6000
	for _, p := range cv.dentro {
		cv.partes[p] = &PartesCovil{Nome: p.D.Nome, comida: cv.comida(p), modos: map[string]float64{}}
	}
	if cv.luta != nil {
		cv.luta.comecar()
	}
	cv.mundo.dizer(c, cv.ficha().Falas.Inicio)
	c.Mudou |= MudVida | MudMaxVidaLv
	cv.mundo.mudou(c)
	cv.mudou()
}

func (cv *Covil) comida(p *Jogador) int {
	n := 0
	for k, q := range p.D.Mochila {
		if ITENS[k].Cura > 0 {
			n += q
		}
	}
	return n
}

// ===== laço =================================================================

// Tick avança a sala: quem saiu, as fases, os golpes, os companheiros e o fim.
func (cv *Covil) Tick() {
	m, t := cv.mundo, cv.mundo.Agora
	m.sala = cv.ID
	defer func() { m.sala = SalaMundo }()
	for _, p := range cv.pessoas() {
		if m.Jogadores[p.D.ID] != p { // já saiu do jogo: ao voltar, aparece na entrada
			cv.retirar(p)
			if q := cv.partes[p]; q != nil && cv.Estado == CovilLuta {
				q.saiu = true
			}
			if cv.Estado == CovilEspera {
				cv.acertarTime()
			}
		} else if p.D.Plano != nil && !cv.masmorra.noPasso(p, cv.porta.modelo.ID) {
			m.EncerrarPlano(p, "parado", "Rotinas não funcionam dentro da masmorra.")
		}
	}
	gente := len(cv.pessoas())
	switch cv.Estado {
	case CovilEspera:
		if gente == 0 {
			cv.fechar()
		}
	case CovilLuta:
		if gente == 0 { // companheiros não vencem por ninguém
			cv.encerrar(CovilDerrota)
			return
		}
		cv.passo()
		for _, r := range cv.bots {
			if cv.Estado == CovilLuta && r.p.RenasceEm == 0 {
				r.jogar(cv)
				m.passoJogador(r.p)
			}
		}
		for _, p := range cv.pessoas() {
			if cv.Estado != CovilLuta || p.RenasceEm != 0 || !cv.masmorra.noPasso(p, cv.porta.modelo.ID) {
				delete(cv.pilotos, p)
				continue
			}
			r := cv.pilotos[p]
			if r == nil {
				r = &companheiro{p: p, atento: companheiroAtento, viu: map[any]bool{}}
				cv.pilotos[p] = r
			}
			r.jogar(cv)
		}
	default:
		if t >= cv.recomecaEm {
			cv.fechar()
		}
	}
}

// fechar desfaz a sala. Quem ainda está nela volta à entrada.
func (cv *Covil) fechar() {
	cv.dispensar()
	for _, p := range cv.pessoas() {
		cv.embora(p)
	}
	cv.dispensar()
	cv.limparChao()
	if cv.Chefe != nil {
		cv.mundo.Remover(cv.Chefe)
		cv.Chefe = nil
	}
	delete(cv.masmorra.Salas, cv.ID)
}

func (cv *Covil) limparChao() {
	for p := range cv.presos {
		cv.livrar(p)
	}
	for _, c := range cv.casulos {
		cv.mundo.Remover(c)
	}
	cv.casulos, cv.chao, cv.casuloAte = nil, nil, 0
	if cv.luta != nil {
		cv.luta.limparChao()
	}
	cv.guardados = map[*Jogador]*CriaturaViva{}
}

func (cv *Covil) encerrar(como EstadoCovil) {
	m, c := cv.mundo, cv.Chefe
	cv.Estado, cv.Fim, cv.recomecaEm = como, m.Agora, m.Agora+covilRecomeca
	for p := range cv.pilotos {
		p.Direcao, p.Foco = nil, nil
	}
	cv.pilotos = map[*Jogador]*companheiro{}
	cv.limparChao()
	c.Aviso, c.Alvo = nil, nil
	delete(m.avisos, c)
	cv.escorandoAt, cv.abertaAte = 0, 0
	for p, q := range cv.partes {
		q.Comeu = max(0, q.comida-cv.comida(p))
	}
	cv.masmorra.registrarEncerrada(cv.ID, como)
	cv.masmorra.concluir(cv, como == CovilVitoria)
	cv.mudou()
}

func (cv *Covil) pose(p string, ms int64) {
	cv.mundo.efeito(cv.Chefe.X, cv.Chefe.Y, map[string]any{"k": "pose", "i": cv.Chefe.ID, "p": p, "ms": ms})
}

// livres são os que a chefe pode atingir: de pé e fora dos casulos.
func (cv *Covil) livres() []*Jogador {
	out := []*Jogador{}
	for _, p := range cv.dentro {
		if p.RenasceEm == 0 && p.D.Vida > 0 && cv.guardados[p] == nil {
			out = append(out, p)
		}
	}
	return out
}

func (cv *Covil) sortear(l []*Jogador) *Jogador {
	return l[int(cv.mundo.sorte()*float64(len(l)))]
}

// enfurecer: a luta que se arrasta fica mais dura.
func (cv *Covil) enfurecer() {
	m, c := cv.mundo, cv.Chefe
	if c.Furioso || m.Agora-cv.Inicio <= COVIL_FURIA_APOS {
		return
	}
	c.Furioso = true
	m.dizer(c, cv.ficha().Falas.Furia)
	for _, p := range cv.dentro {
		m.Evento(p, "luta", "A "+cv.ficha().Nome+" se enfureceu!")
	}
	cv.mudou()
}

func (cv *Covil) passo() {
	cv.enfurecer()
	if cv.luta != nil {
		cv.luta.passo()
		return
	}
	t, c := cv.mundo.Agora, cv.Chefe
	f := c.Vida / c.VidaMax
	if cv.Fase < 2 && f <= covilFases[cv.Fase+1] {
		cv.Fase++
		cv.limparChao()
		cv.casuloEm = t + escorarDura + 1000
		cv.escorar()
		cv.mudou()
	} else if cv.Fase == 2 && cv.escorandoAt == 0 && t >= cv.escorarEm {
		cv.escorar()
	}
	cv.cairNoChao()
	if cv.Estado != CovilLuta {
		return
	}
	cv.vigiarCasulos()
	if cv.escorandoAt != 0 {
		if t < cv.escorandoAt {
			cv.soltarPedras()
			return
		}
		cv.escorandoAt = 0
		cv.escorarEm = t + escorarCada - escorarDura
		c.PancadaEm = t + 2500
		cv.raizEm = max64i(cv.raizEm, t+4000)
		cv.mudou()
	}
	if t < cv.abertaAte {
		return
	}
	livres := cv.livres()
	if len(livres) == 0 {
		return
	}
	if t >= cv.raizEm && c.Aviso == nil {
		cv.lancarRaizes(livres)
	}
	if cv.Fase == 1 && cv.casuloAte == 0 && t >= cv.casuloEm && c.Aviso == nil {
		cv.fecharCasulos(livres)
		livres = cv.livres()
		if len(livres) == 0 {
			return
		}
	}
	cv.agir(livres)
}

// agir: anda, bate e anuncia a pancada, com as mesmas regras das outras criaturas.
func (cv *Covil) agir(livres []*Jogador) {
	m, t, c := cv.mundo, cv.mundo.Agora, cv.Chefe
	if t < c.LivreEm {
		return
	}
	if c.Aviso != nil {
		m.soltarPancada(c)
		return
	}
	serve := false
	outros := []*Jogador{}
	for _, p := range livres {
		if p == c.Alvo {
			serve = true
		} else {
			outros = append(outros, p)
		}
	}
	if !serve || t >= c.TrocaEm {
		if len(outros) > 0 {
			c.Alvo = cv.sortear(outros)
		}
		c.TrocaEm = t + int64(cv.ficha().Troca)
	}
	if c.Alvo.Agressor == nil {
		c.Alvo.Agressor = c
	}
	m.lutar(c, c.Alvo)
}

// ===== raízes ===============================================================

// raizesDaVez: uma, e mais uma por dupla, para o grupo ter a quem ajudar. As dificuldades maiores somam outras.
func (cv *Covil) raizesDaVez() int { return 1 + cv.N/2 + cv.dif().Raizes }

// cada encurta uma espera no ritmo da dificuldade.
func (cv *Covil) cada(ms int64) int64 { return int64(float64(ms) * cv.dif().Ritmo) }

func (cv *Covil) lancarRaizes(livres []*Jogador) {
	m, t := cv.mundo, cv.mundo.Agora
	cada := raizCada
	if cv.Fase == 2 {
		cada = raizCadaFim
	}
	cv.raizEm = t + cv.cada(cada)
	soltos := []*Jogador{}
	for _, p := range livres {
		if cv.presos[p] == nil {
			soltos = append(soltos, p)
		}
	}
	cv.pose("prender", raizAviso+300)
	cv.Chefe.LivreEm = max64i(cv.Chefe.LivreEm, t+raizAviso)
	for k := cv.raizesDaVez(); k > 0 && len(soltos) > 0; k-- {
		i := int(m.sorte() * float64(len(soltos)))
		p := soltos[i]
		soltos = append(soltos[:i:i], soltos[i+1:]...)
		cv.chao = append(cv.chao, alvoNoChao{x: p.X, y: p.Y, desde: t, em: t + raizAviso})
		m.efeito(p.X, p.Y, map[string]any{"k": "brasa", "ms": raizAviso})
	}
}

// cair anuncia um golpe em várias casas de uma vez, num efeito só.
func (cv *Covil) cair(casas [][2]int, aviso int64, forca float64) {
	t := cv.mundo.Agora
	for _, q := range casas {
		cv.chao = append(cv.chao, alvoNoChao{x: q[0], y: q[1], desde: t, em: t + aviso, pedra: true, forca: forca})
	}
	cv.mundo.efeito(cv.Chefe.X, cv.Chefe.Y, map[string]any{"k": "pedra_batch", "ms": aviso, "pedras": casas})
}

// cairNoChao resolve as brasas e as pedras cujo aviso terminou.
func (cv *Covil) cairNoChao() {
	m, t := cv.mundo, cv.mundo.Agora
	resta := []alvoNoChao{}
	vencidos := []alvoNoChao{}
	for _, a := range cv.chao {
		if t >= a.em {
			vencidos = append(vencidos, a)
		} else {
			resta = append(resta, a)
		}
	}
	cv.chao = resta
	for _, a := range vencidos {
		for _, p := range cv.livres() {
			if p.X != a.x || p.Y != a.y {
				continue
			}
			if a.pedra {
				m.atingir(cv.Chefe, p, a.forca)
			} else if cv.presos[p] == nil {
				cv.prender(p)
			}
		}
	}
}

func (cv *Covil) prender(p *Jogador) {
	m := cv.mundo
	r := cv.surgir(RAIZ, p.X, p.Y, raizGolpes)
	cv.presos[p] = r
	p.Direcao, p.Rota = nil, nil
	if p.Foco != nil && p.Foco.Tipo == "atacar" { // quem já lutava segue golpeando, agora a raiz
		p.Foco = &Foco{Tipo: "atacar", ID: r.ID}
	}
	m.Evento(p, "luta", fmt.Sprintf("Uma raiz prendeu você. %d golpes soltam, seus ou dos colegas.", raizGolpes))
	cv.mudou()
}

// Parado diz se o jogador não pode andar: preso numa raiz ou guardado num casulo.
func (cv *Covil) Parado(p *Jogador) bool {
	return cv != nil && (cv.presos[p] != nil || cv.guardados[p] != nil)
}

// passoParado é a vez de quem está preso: só golpeia a raiz. No casulo, espera.
func (cv *Covil) passoParado(p *Jogador) {
	p.Direcao, p.Rota = nil, nil
	r := cv.presos[p]
	if r == nil || p.Foco == nil {
		return
	}
	p.Foco.Tipo, p.Foco.ID = "atacar", r.ID
	cv.mundo.seguirFoco(p)
	if cv.presos[p] == nil && cv.Luta("", p) { // soltou-se: volta para a chefe
		p.Foco = &Foco{Tipo: "atacar", ID: cv.Chefe.ID}
	}
}

// ===== casulos ==============================================================

func (cv *Covil) casulosDaVez() int {
	if cv.N >= 4 {
		return 2
	}
	return 1
}

func (cv *Covil) fecharCasulos(livres []*Jogador) {
	m, t := cv.mundo, cv.mundo.Agora
	vida := math.Round((casuloVida + casuloExtra*float64(cv.N-1)) * cv.dif().Vida)
	cv.casuloAte = t + casuloPrazo
	cv.casuloEm = t + cv.cada(casuloCada)
	m.dizer(cv.Chefe, CRIATURAS_COVIL[ESCORA].Falas.Ajuda[0])
	n := cv.casulosDaVez()
	if len(livres) > 1 { // alguém precisa ficar de fora para quebrar
		p := cv.sortear(livres)
		cv.livrar(p)
		c := cv.surgir(CASULO, p.X, p.Y, vida)
		cv.casulos = append(cv.casulos, c)
		cv.guardados[p] = c
		p.Direcao, p.Rota, p.Foco = nil, nil, nil
		if cv.Chefe.Alvo == p {
			cv.Chefe.Alvo = nil
		}
		m.Evento(p, "luta", "Você está num casulo. Seus colegas precisam quebrá-lo.")
		n--
	}
	for ; n > 0; n-- {
		x, y := cv.vaga()
		cv.casulos = append(cv.casulos, cv.surgir(CASULO, x, y, vida))
	}
	cv.mudou()
}

// vaga: uma casa da sala a 3 ou mais passos da chefe e de outro casulo, longe das paredes.
func (cv *Covil) vaga() (int, int) {
	s, m := cv.Sala, cv.mundo
	x, y := s.X+s.L/2, s.Y+s.A/2
	for k := 0; k < 40; k++ {
		a, b := s.X+1+int(m.sorte()*float64(s.L-2)), s.Y+1+int(m.sorte()*float64(s.A-2))
		d := cheb(a, b, cv.Chefe.X, cv.Chefe.Y)
		bom := d >= 3 && d <= 6
		for _, c := range cv.casulos {
			bom = bom && cheb(a, b, c.X, c.Y) >= 3
		}
		if bom {
			return a, b
		}
	}
	return x, y
}

func (cv *Covil) vigiarCasulos() {
	m, t, c := cv.mundo, cv.mundo.Agora, cv.Chefe
	if cv.casuloAte == 0 {
		return
	}
	if len(cv.casulos) == 0 {
		cv.limparChao() // a recompensa é golpear: nenhuma raiz segura ninguém agora
		cv.abertaAte = t + casuloAberta
		cv.raizEm = max64i(cv.raizEm, cv.abertaAte+1000)
		c.Aviso = nil
		delete(m.avisos, c)
		c.LivreEm = max64i(c.LivreEm, cv.abertaAte)
		cv.pose("aberta", casuloAberta)
		cv.mudou()
		return
	}
	if t < cv.casuloAte {
		return
	}
	cura := math.Round(c.VidaMax * casuloCura * float64(len(cv.casulos)))
	antes := c.Vida
	c.Vida = math.Min(c.VidaMax*covilFases[cv.Fase], c.Vida+cura)
	m.efeito(c.X, c.Y, map[string]any{"k": "cura", "i": c.ID, "v": c.Vida - antes})
	c.Mudou |= MudVida
	m.mudou(c)
	for _, q := range cv.casulos {
		m.Remover(q)
	}
	cv.casulos, cv.casuloAte = nil, 0
	cv.guardados = map[*Jogador]*CriaturaViva{}
	for _, p := range cv.dentro {
		m.Evento(p, "luta", "O casulo se fechou de vez: ela recuperou vida.")
	}
	cv.mudou()
}

// ===== escorar o teto =======================================================

func (cv *Covil) escorar() {
	m, t, c := cv.mundo, cv.mundo.Agora, cv.Chefe
	cv.limparChao() // ninguém fica preso longe do abrigo
	c.Aviso = nil
	delete(m.avisos, c)
	cv.abertaAte = 0
	cv.escorandoAt = t + escorarDura
	cv.pedraEm = t + escorarFolga - pedraAviso
	c.Dur = 0
	c.LivreEm = cv.escorandoAt
	m.dizer(c, "Passem! Eu seguro!")
	m.efeito(c.X, c.Y, map[string]any{"k": "abrigo", "i": c.ID, "r": escorarAbrigo, "ms": escorarDura})
	cv.pose("escorar", escorarDura)
	cv.mudou()
}

// soltarPedras: quem está longe da viga tem uma pedra anunciada na própria casa. Debaixo dela não cai nenhuma.
// Emite um único efeito "pedra_batch" com todas as casas da salva em vez de dezenas de eventos separados.
func (cv *Covil) soltarPedras() {
	m, t, c := cv.mundo, cv.mundo.Agora, cv.Chefe
	if t < cv.pedraEm || t+pedraAviso > cv.escorandoAt {
		return
	}
	cv.pedraEm = t + pedraCada
	pedras := make([][2]int, 0, 16)
	cair := func(x, y int) {
		for _, a := range cv.chao {
			if a.pedra && a.x == x && a.y == y {
				return // uma pedra só por casa
			}
		}
		cv.chao = append(cv.chao, alvoNoChao{x: x, y: y, desde: t, em: t + pedraAviso, pedra: true, forca: pedraForca})
		pedras = append(pedras, [2]int{x, y})
	}
	for _, p := range cv.livres() {
		if cheb(p.X, p.Y, c.X, c.Y) <= escorarAbrigo {
			continue
		}
		for _, d := range [][2]int{{0, 0}, {1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}} { // em volta também: desviar de lado não basta
			if x, y := p.X+d[0], p.Y+d[1]; cv.naSala(x, y) && cheb(x, y, c.X, c.Y) > escorarAbrigo {
				cair(x, y)
			}
		}
	}
	for k := 0; k < 5; k++ { // e o resto do teto, para se ver onde não ficar
		x, y := cv.Sala.X+int(m.sorte()*float64(cv.Sala.L)), cv.Sala.Y+int(m.sorte()*float64(cv.Sala.A))
		if cheb(x, y, c.X, c.Y) > escorarAbrigo {
			cair(x, y)
		}
	}
	if len(pedras) > 0 {
		m.efeito(c.X, c.Y, map[string]any{"k": "pedra_batch", "ms": pedraAviso, "pedras": pedras})
	}
}

// ===== o que o mundo pergunta e conta =======================================

// Luta diz se o jogador pode golpear as criaturas da sala agora.
func (cv *Covil) Luta(_ string, p *Jogador) bool {
	return cv.Dentro(p) && cv.Estado == CovilLuta && cv.guardados[p] == nil
}

// NaLuta diz se os golpes da chefe alcançam o jogador.
func (cv *Covil) NaLuta(_ string, p *Jogador) bool { return cv.Luta("", p) }

// EntrarNaLuta: o primeiro golpe mirado na chefe começa a luta.
func (cv *Covil) EntrarNaLuta(p *Jogador, _ string) Resultado {
	switch {
	case p.RenasceEm != 0:
		return Falha("Você está caído.")
	case !cv.Dentro(p):
		return Falha("Entre na sala da masmorra para lutar.")
	case cv.guardados[p] != nil:
		return Falha("Você está num casulo. Espere seus colegas.")
	case cv.Estado == CovilEspera:
		return cv.Comecar(p)
	case cv.Estado != CovilLuta:
		return Falha("A luta acabou.")
	}
	return Resultado{Ok: true}
}

func (cv *Covil) aberta() bool { return cv.escorandoAt != 0 || cv.mundo.Agora < cv.abertaAte }

// AjustarGolpe: cada golpe numa raiz vale 1, e a brasa exposta sofre mais.
func (cv *Covil) AjustarGolpe(c *CriaturaViva, _ *Jogador, dano float64) float64 {
	switch {
	case c.Tipo == RAIZ:
		return 1
	case cv.luta != nil:
		return cv.luta.ajustar(dano)
	case c == cv.Chefe && cv.aberta():
		return math.Round(dano * COVIL_BRASA)
	}
	return dano
}

// Forca é o multiplicador de ataque da chefe: cresce com o grupo, na última fase e na fúria.
func (cv *Covil) Forca(*CriaturaViva, *Jogador) float64 {
	f := cv.dif().Ataque[max(cv.N, 1)-1] / covilAtaqueBase
	if cv.Fase == 2 {
		f *= COVIL_FASE3
	}
	if cv.Chefe != nil && cv.Chefe.Furioso {
		f *= COVIL_FURIA
	}
	return f
}

// AoFerir soma o dano que cada um causou à chefe.
func (cv *Covil) AoFerir(c *CriaturaViva, p *Jogador, dano float64) {
	if q := cv.partes[p]; q != nil && c == cv.Chefe {
		q.Dano += dano
		q.modos[cv.mundo.Controle(p)] += dano
	}
}

// AoSofrer não é usado na sala.
func (cv *Covil) AoSofrer(*CriaturaViva, *Jogador, float64) {}

// AoCair tira da luta quem caiu; sem nenhuma pessoa de pé, a sala vence. O corpo fica até a hora de voltar.
func (cv *Covil) AoCair(p *Jogador) {
	if !cv.Dentro(p) {
		return
	}
	if q := cv.partes[p]; q != nil {
		q.Caiu = true
		q.Comeu = max(0, q.comida-cv.comida(p))
		q.comida = q.Comeu + cv.comida(p)
	}
	cv.retirar(p)
	if cv.Estado == CovilLuta && len(cv.pessoas()) == 0 {
		cv.encerrar(CovilDerrota)
	}
}

// AoAbater: a raiz solta quem prendia, o casulo se abre, e a chefe encerra a luta.
func (cv *Covil) AoAbater(c *CriaturaViva) {
	m := cv.mundo
	switch c.Tipo {
	case RAIZ:
		for p, r := range cv.presos {
			if r == c {
				delete(cv.presos, p)
			}
		}
		m.efeito(c.X, c.Y, map[string]any{"k": "morte", "i": c.ID, "t": c.Tipo})
		m.Remover(c)
	case CASULO:
		for i, q := range cv.casulos {
			if q == c {
				cv.casulos = append(cv.casulos[:i:i], cv.casulos[i+1:]...)
				break
			}
		}
		for p, q := range cv.guardados {
			if q == c {
				delete(cv.guardados, p)
			}
		}
		m.efeito(c.X, c.Y, map[string]any{"k": "morte", "i": c.ID, "t": c.Tipo})
		m.Remover(c)
	case cv.porta.modelo.Chefe:
		c.Vida = 0
		m.efeito(c.X, c.Y, map[string]any{"k": "morte", "i": c.ID, "t": c.Tipo})
		m.dizer(c, cv.ficha().Falas.Queda)
		cv.encerrar(CovilVitoria)
		c.Mudou |= MudVida
		m.mudou(c)
		for _, p := range cv.dentro {
			m.Evento(p, "chefe", fmt.Sprintf("A %s caiu em %s!", cv.ficha().Nome, tempoCurto(cv.Fim-cv.Inicio)))
		}
	}
	cv.mudou()
}

// ===== tela =================================================================

// VistaCovil é o retrato da sala para um jogador.
type VistaCovil struct {
	T           string        `json:"t"`
	Agora       int64         `json:"agora"`
	Masmorra    string        `json:"masmorra"`
	Estado      EstadoCovil   `json:"estado"`
	Dentro      bool          `json:"dentro"`
	Dono        bool          `json:"dono"`        // quem escolhe o time e a dificuldade e começa
	Dificuldade int           `json:"dificuldade"` // posição em DIFICULDADES_COVIL
	Time        int           `json:"time"`        // tamanho do time, com companheiros
	Pessoas     int           `json:"pessoas"`     // quantos são gente
	Premio      string        `json:"premio"`      // peça que este jogador ganhou
	Preso       bool          `json:"preso"`
	Casulo      bool          `json:"casulo"`
	Gente       []string      `json:"gente"`
	Maximo      int           `json:"maximo"`
	Fase        int           `json:"fase"`
	Fases       []FaseModelo  `json:"fases,omitempty"`
	Chefe       string        `json:"chefe"`
	Inicio      int64         `json:"inicio"`
	Fim         int64         `json:"fim"`
	Escora      int64         `json:"escora"`            // até quando segura o teto
	Aberta      int64         `json:"aberta"`            // até quando o peito fica aberto
	Casulos     int64         `json:"casulos"`           // prazo para quebrar os casulos
	Volta       int64         `json:"volta"`             // quando a sala fecha
	Fechada     int64         `json:"fechada,omitempty"` // Cofre: prazo para ocupar os pratos
	Pratos      []Ponto       `json:"pratos,omitempty"`
	Moeda       int64         `json:"moeda,omitempty"`    // Cofre: quando as moedas caem
	Marcados    []string      `json:"marcados,omitempty"` // e quem as leva
	Apagao      int64         `json:"apagao,omitempty"`   // Mina: até quando dura o escuro
	Lampiao     *Ponto        `json:"lampiao,omitempty"`  // o que está aceso
	LuzRaio     int           `json:"luzRaio,omitempty"`  // até onde ele aquece
	Partes      []PartesCovil `json:"partes"`
}

// Vista monta o retrato da sala (com Fases, compatível com vale-v1). Chamar com m.mu tomado.
func (cv *Covil) Vista(p *Jogador) VistaCovil {
	return cv.vista(p, true)
}

// VistaCompacta monta o retrato da sala omitindo Fases estáticas (já enviadas em /dados.<ver>.json).
func (cv *Covil) VistaCompacta(p *Jogador) VistaCovil {
	return cv.vista(p, false)
}

func (cv *Covil) vista(p *Jogador, comFases bool) VistaCovil {
	var fases []FaseModelo
	if comFases {
		fases = cv.porta.modelo.Fases
	}
	v := VistaCovil{T: "covil", Agora: cv.mundo.Agora, Masmorra: cv.porta.modelo.ID, Estado: cv.Estado, Maximo: COVIL_MAXIMO, Fase: cv.Fase, Fases: fases,
		Gente: []string{}, Dificuldade: cv.Dificuldade, Time: cv.Time, Pessoas: len(cv.pessoas()), Partes: []PartesCovil{},
		Inicio: cv.Inicio, Fim: cv.Fim, Escora: cv.escorandoAt, Aberta: cv.abertaAte, Casulos: cv.casuloAte, Volta: cv.recomecaEm}
	for _, q := range cv.dentro {
		v.Gente = append(v.Gente, q.D.Nome)
	}
	if cv.Chefe != nil {
		v.Chefe = cv.Chefe.ID
	}
	if cv.luta != nil {
		cv.luta.vista(&v)
	}
	if p != nil {
		v.Dentro, v.Preso, v.Casulo = cv.Dentro(p), cv.presos[p] != nil, cv.guardados[p] != nil
		v.Dono = cv.dono(p)
		if q := cv.partes[p]; q != nil {
			v.Premio = q.Premio
		}
	}
	if cv.Estado == CovilVitoria || cv.Estado == CovilDerrota {
		for _, q := range cv.partes {
			v.Partes = append(v.Partes, *q)
		}
		sort.Slice(v.Partes, func(i, j int) bool {
			if v.Partes[i].Dano != v.Partes[j].Dano {
				return v.Partes[i].Dano > v.Partes[j].Dano
			}
			return v.Partes[i].Nome < v.Partes[j].Nome
		})
	}
	return v
}
