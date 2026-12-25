// Sala de teste do Covil das Raízes: a luta da Escora Viva (docs/PROPOSTA-COVIL.md).
// Só existe com OpcoesMundo.Covil. Não dá prêmio, abate nem conquista: serve para acertar a luta antes da masmorra.

package jogo

import (
	"fmt"
	"math"
	"sort"
)

// EVENTO_COVIL marca as criaturas da sala no campo Evento.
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
)

// covilAtaque é o ataque da chefe por tamanho do grupo. Medido com robôs (TestCovilMedicao): acima disto,
// um golpe em cheio derruba quem tem o nível mínimo, e o grupo cai em cadeia.
var covilAtaque = [COVIL_MAXIMO]float64{35, 48, 62, 66, 70}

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
		Nome: "Escora Viva", Nivel: 20, Vida: int(COVIL_VIDA), Ataque: 35, Defesa: 10, Passo: 420, Saque: []Saque{},
		Pancada: &Pancada{Cada: 7000, Aviso: 1300, Raio: 2, Forca: 2.2, Onde: "alvo"},
		Troca:   8000,
		Falas: &Falas{Inicio: "Por aqui não. O teto está cedendo.", Ajuda: []string{"Fica quieto aí. Já passa."},
			Furia: "Falta gente. AINDA FALTA GENTE.", Queda: "Passou todo mundo? Então eu solto."},
	},
	CASULO: {Nome: "Casulo", Nivel: 20, Vida: int(casuloVida), Passo: 1000, Saque: []Saque{}},
	RAIZ:   {Nome: "Raiz", Nivel: 20, Vida: raizGolpes, Passo: 1000, Saque: []Saque{}},
}

// KIT_COVIL é o equipamento emprestado a quem entra na sala, por nível de Combate.
var KIT_COVIL = map[int]struct {
	Arma, Armadura, Comida string
}{
	16: {"espada_ferro", "cota_ferro", "dourado_assado"},
	20: {"espada_ferro", "cota_ferro", "dourado_assado"},
	22: {"espada_lua", "cota_lua", "pocao_vida"},
}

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
	em    int64
	pedra bool
}

// PartesCovil é o que cada um fez na luta.
type PartesCovil struct {
	Nome   string  `json:"nome"`
	Dano   float64 `json:"dano"`
	Caiu   bool    `json:"caiu"`
	Comeu  int     `json:"comeu"`
	comida int
}

// Covil é a sala de teste.
type Covil struct {
	mundo  *Mundo
	Sala   struct{ X, Y, L, A int }
	Estado EstadoCovil
	Versao int
	N      int // quantos começaram a luta
	Fase   int
	Chefe  *CriaturaViva

	dentro    []*Jogador
	dentroIDs map[int64]bool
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

// abrirSala cava a sala no canto do vale onde menos se passa. Só o mundo de teste chama.
func (m *Mapa) abrirSala() (int, int) {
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
	for _, c := range m.Casas {
		for y := c.Y; y < c.Y+c.A; y++ {
			for x := c.X; x < c.X+c.L; x++ {
				marcar(x, y, 10_000)
			}
		}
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
				m.Chao[k], m.Bloqueado[k] = T.Terra, 0
			} else {
				m.Chao[k], m.Bloqueado[k] = T.Penhasco, 1
			}
		}
	}
	recursos := m.Recursos[:0]
	for _, r := range m.Recursos {
		if !na(r.X, r.Y) {
			recursos = append(recursos, r)
		}
	}
	m.Recursos = recursos
	criaturas := m.Criaturas[:0]
	for _, c := range m.Criaturas {
		if !na(c.X, c.Y) {
			criaturas = append(criaturas, c)
		}
	}
	m.Criaturas = criaturas
	cenario := m.Cenario[:0]
	for _, e := range m.Cenario {
		if !na(e.X, e.Y) {
			cenario = append(cenario, e)
		}
	}
	m.Cenario = cenario
	m.alcance = m.alcancaveis()
	return sx, sy
}

// NewCovil monta a sala sobre um mapa em que abrirSala já passou.
func NewCovil(m *Mundo, x, y int) *Covil {
	cv := &Covil{mundo: m, Estado: CovilEspera, Versao: 1, dentroIDs: map[int64]bool{}}
	cv.Sala.X, cv.Sala.Y, cv.Sala.L, cv.Sala.A = x, y, SALA_LARGURA, SALA_ALTURA
	cv.limpar()
	return cv
}

func (cv *Covil) limpar() {
	cv.presos, cv.guardados = map[*Jogador]*CriaturaViva{}, map[*Jogador]*CriaturaViva{}
	cv.partes = map[*Jogador]*PartesCovil{}
	cv.casulos, cv.chao = nil, nil
	cv.N, cv.Fase = 0, 0
	cv.escorandoAt, cv.abertaAte, cv.casuloAte, cv.recomecaEm = 0, 0, 0, 0
}

func (cv *Covil) naSala(x, y int) bool {
	s := cv.Sala
	return x >= s.X && x < s.X+s.L && y >= s.Y && y < s.Y+s.A
}

// Dentro diz se o jogador está na sala por ter entrado nela (O(1) via dentroIDs).
func (cv *Covil) Dentro(p *Jogador) bool {
	if cv == nil || p == nil {
		return false
	}
	return cv.dentroIDs[p.D.ID]
}

// Participantes devolve os IDs das contas atualmente dentro da sala do Covil.
func (cv *Covil) Participantes() []int64 {
	if cv == nil || len(cv.dentro) == 0 {
		return nil
	}
	out := make([]int64, 0, len(cv.dentro))
	for _, p := range cv.dentro {
		out = append(out, p.D.ID)
	}
	return out
}

// TemGente diz se há ao menos um jogador dentro da sala do Covil.
func (cv *Covil) TemGente() bool {
	return cv != nil && len(cv.dentro) > 0
}

// Fases devolve a definição estática das fases da Escora Viva (para /dados.<ver>.json).
func (cv *Covil) Fases() []FaseModelo { return FASES_COVIL }

// CovilFases devolve a definição estática das fases do Covil (usada em dados estáticos cacheados).
func CovilFases() []FaseModelo { return FASES_COVIL }

// CovilParticipantes devolve os IDs das contas dentro do Covil (nil se desligado ou vazio).
func (m *Mundo) CovilParticipantes() []int64 {
	if m.Covil == nil {
		return nil
	}
	return m.Covil.Participantes()
}

// TemGenteNoCovil diz se há ao menos um jogador dentro do Covil.
func (m *Mundo) TemGenteNoCovil() bool {
	return m.Covil != nil && m.Covil.TemGente()
}

// CovilFases devolve a definição estática das fases do Covil.
func (m *Mundo) CovilFases() []FaseModelo { return FASES_COVIL }

func (cv *Covil) mudou() { cv.Versao++ }

func (cv *Covil) levar(p *Jogador, x, y int) {
	p.X, p.Y, p.D.X, p.D.Y = x, y, x, y
	p.Dur, p.Rota, p.Direcao, p.Foco, p.Agressor, p.Fuga = 0, nil, nil, nil, nil, false
	MarcarEuSujo(p, EuAlvo|EuFlags)
	MarcarDBSujo(p)
	cv.mundo.reposicionar(p)
}

// ===== entrar, começar e sair ===============================================

// Entrar leva o jogador à sala com o equipamento de teste do nível pedido.
func (cv *Covil) Entrar(p *Jogador, nivel int) Resultado {
	kit, ok := KIT_COVIL[nivel]
	if !ok {
		return Falha("Os níveis de teste são 16, 20 e 22.")
	}
	if p.RenasceEm != 0 {
		return Falha("Espere voltar à vila.")
	}
	if cv.Dentro(p) {
		return Falha("Você já está na sala.")
	}
	if cv.Estado != CovilEspera {
		return Falha("Há uma luta em andamento. Espere ela terminar.")
	}
	if len(cv.dentro) >= COVIL_MAXIMO {
		return Falha(fmt.Sprintf("A sala está cheia: cabem %d.", COVIL_MAXIMO))
	}
	m := cv.mundo
	if p.D.Plano != nil {
		m.EncerrarPlano(p, "parado", "Rotina encerrada para entrar no Covil.")
	}
	m.largar(p)
	p.D.XP[PericiaCombate] = XpDoNivel(nivel)
	p.D.Equipado[SlotArma], p.D.Equipado[SlotArmadura] = kit.Arma, kit.Armadura
	delete(p.D.Desgaste, kit.Arma)
	delete(p.D.Desgaste, kit.Armadura)
	p.D.Mochila[kit.Comida] = covilComida
	p.D.Vida = float64(m.VidaMaxima(p))
	p.Veneno = nil
	cv.dentro = append(cv.dentro, p)
	cv.dentroIDs[p.D.ID] = true
	p.SalaID = SalaCovil
	m.tocarLook(p)
	p.Mudou |= MudVida | MudMaxVidaLv
	MarcarEuSujo(p, EuVitals|EuXP|EuInv|EuDesgaste|EuEquipado|EuFlags)
	cv.levar(p, cv.Sala.X+cv.Sala.L/2-2+len(cv.dentro)-1, cv.Sala.Y+cv.Sala.A-2)
	if cv.Chefe == nil {
		cv.surgir()
	}
	cv.mudou()
	return Resultado{Ok: true}
}

func (cv *Covil) surgir() {
	cv.Chefe = cv.mundo.Surgir(ESCORA, cv.Sala.X+cv.Sala.L/2, cv.Sala.Y+3, EVENTO_COVIL, COVIL_VIDA)
}

// Sair devolve o jogador à vila.
func (cv *Covil) Sair(p *Jogador) Resultado {
	if !cv.Dentro(p) {
		return Falha("Você não está na sala.")
	}
	cv.retirar(p)
	n := cv.mundo.Mapa.Nascimento
	cv.levar(p, n.X, n.Y)
	return Resultado{Ok: true}
}

func (cv *Covil) retirar(p *Jogador) {
	cv.livrar(p)
	delete(cv.dentroIDs, p.D.ID)
	p.SalaID = SalaMundo
	for i, q := range cv.dentro {
		if q == p {
			cv.dentro = append(cv.dentro[:i:i], cv.dentro[i+1:]...)
			break
		}
	}
	if cv.Chefe != nil && cv.Chefe.Alvo == p {
		cv.Chefe.Alvo = nil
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
	if !cv.Dentro(p) {
		return Falha("Entre na sala primeiro.")
	}
	if cv.Estado != CovilEspera || cv.Chefe == nil {
		return Falha("A luta já começou.")
	}
	cv.iniciar()
	return Resultado{Ok: true}
}

func (cv *Covil) iniciar() {
	t, c := cv.mundo.Agora, cv.Chefe
	cv.limpar()
	cv.Estado, cv.N, cv.Inicio = CovilLuta, len(cv.dentro), t
	c.VidaMax = COVIL_VIDA + COVIL_VIDA_EXTRA*float64(cv.N-1)
	c.Vida = c.VidaMax
	c.LutaDesde, c.PancadaEm, c.LivreEm = t, t+3000, t+1000
	cv.raizEm = t + 6000
	for _, p := range cv.dentro {
		cv.partes[p] = &PartesCovil{Nome: p.D.Nome, comida: cv.comida(p)}
	}
	cv.mundo.dizer(c, CRIATURAS_COVIL[ESCORA].Falas.Inicio)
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

// Tick avança a sala: quem saiu, as fases, os golpes e o recomeço.
// Não varre m.Jogadores: reconexões presas na sala são tratadas em Mundo.Entrar.
func (cv *Covil) Tick() {
	m, t := cv.mundo, cv.mundo.Agora
	for _, p := range append([]*Jogador{}, cv.dentro...) {
		if m.Jogadores[p.D.ID] != p {
			cv.retirar(p)
		}
	}
	switch cv.Estado {
	case CovilLuta:
		if len(cv.dentro) == 0 {
			cv.encerrar(CovilDerrota)
			return
		}
		cv.passo()
	case CovilVitoria, CovilDerrota:
		if t >= cv.recomecaEm {
			cv.recomecar()
		}
	case CovilEspera:
		if len(cv.dentro) == 0 && cv.Chefe != nil {
			m.Remover(cv.Chefe)
			cv.Chefe = nil
		}
	}
}

func (cv *Covil) limparChao() {
	for p := range cv.presos {
		cv.livrar(p)
	}
	for _, c := range cv.casulos {
		cv.mundo.Remover(c)
	}
	cv.casulos, cv.chao, cv.casuloAte = nil, nil, 0
	cv.guardados = map[*Jogador]*CriaturaViva{}
}

func (cv *Covil) encerrar(como EstadoCovil) {
	m, c := cv.mundo, cv.Chefe
	cv.Estado, cv.Fim, cv.recomecaEm = como, m.Agora, m.Agora+covilRecomeca
	cv.limparChao()
	c.Aviso, c.Alvo = nil, nil
	delete(m.avisos, c)
	cv.escorandoAt, cv.abertaAte = 0, 0
	for p, q := range cv.partes {
		q.Comeu = max(0, q.comida-cv.comida(p))
	}
	cv.mudou()
}

// recomecar deixa a sala pronta para outra tentativa, com vida cheia e comida de novo.
func (cv *Covil) recomecar() {
	m := cv.mundo
	if cv.Chefe != nil {
		m.Remover(cv.Chefe)
		cv.Chefe = nil
	}
	cv.Estado, cv.recomecaEm, cv.Fase = CovilEspera, 0, 0
	for _, p := range cv.dentro {
		p.D.Vida = float64(m.VidaMaxima(p))
		if kit, ok := KIT_COVIL[m.Nivel(p, PericiaCombate)]; ok {
			p.D.Mochila[kit.Comida] = covilComida
		}
		p.Mudou |= MudVida
		MarcarEuSujo(p, EuVitals|EuInv)
		m.mudou(p)
	}
	if len(cv.dentro) > 0 {
		cv.surgir()
	}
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

func (cv *Covil) passo() {
	m, t, c := cv.mundo, cv.mundo.Agora, cv.Chefe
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
	if !c.Furioso && t-cv.Inicio > COVIL_FURIA_APOS {
		c.Furioso = true
		m.dizer(c, CRIATURAS_COVIL[ESCORA].Falas.Furia)
		for _, p := range cv.dentro {
			m.Evento(p, "luta", "A Escora Viva se enfureceu!")
		}
		cv.mudou()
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
		c.TrocaEm = t + int64(CRIATURAS_COVIL[ESCORA].Troca)
	}
	if c.Alvo.Agressor == nil {
		c.Alvo.Agressor = c
	}
	m.lutar(c, c.Alvo)
}

// ===== raízes ===============================================================

// raizesDaVez: uma, e mais uma por dupla, para o grupo ter a quem ajudar.
func (cv *Covil) raizesDaVez() int { return 1 + cv.N/2 }

func (cv *Covil) lancarRaizes(livres []*Jogador) {
	m, t := cv.mundo, cv.mundo.Agora
	cada := raizCada
	if cv.Fase == 2 {
		cada = raizCadaFim
	}
	cv.raizEm = t + cada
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
		cv.chao = append(cv.chao, alvoNoChao{x: p.X, y: p.Y, em: t + raizAviso})
		m.efeito(p.X, p.Y, map[string]any{"k": "brasa", "ms": raizAviso})
	}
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
				m.atingir(cv.Chefe, p, pedraForca)
			} else if cv.presos[p] == nil {
				cv.prender(p)
			}
		}
	}
}

func (cv *Covil) prender(p *Jogador) {
	m := cv.mundo
	r := m.Surgir(RAIZ, p.X, p.Y, EVENTO_COVIL, raizGolpes)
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
	vida := casuloVida + casuloExtra*float64(cv.N-1)
	cv.casuloAte = t + casuloPrazo
	cv.casuloEm = t + casuloCada
	m.dizer(cv.Chefe, CRIATURAS_COVIL[ESCORA].Falas.Ajuda[0])
	n := cv.casulosDaVez()
	if len(livres) > 1 { // alguém precisa ficar de fora para quebrar
		p := cv.sortear(livres)
		cv.livrar(p)
		c := m.Surgir(CASULO, p.X, p.Y, EVENTO_COVIL, vida)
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
		cv.casulos = append(cv.casulos, m.Surgir(CASULO, x, y, EVENTO_COVIL, vida))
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
		cv.chao = append(cv.chao, alvoNoChao{x: x, y: y, em: t + pedraAviso, pedra: true})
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
	case !cv.Dentro(p):
		return Falha("Entre na sala do Covil para lutar.")
	case cv.guardados[p] != nil:
		return Falha("Você está num casulo. Espere seus colegas.")
	case cv.Estado == CovilEspera:
		return cv.Comecar(p)
	case cv.Estado != CovilLuta:
		return Falha("A luta acabou. A sala se refaz em instantes.")
	}
	return Resultado{Ok: true}
}

func (cv *Covil) aberta() bool { return cv.escorandoAt != 0 || cv.mundo.Agora < cv.abertaAte }

// AjustarGolpe: cada golpe numa raiz vale 1, e a brasa exposta sofre mais.
func (cv *Covil) AjustarGolpe(c *CriaturaViva, dano float64) float64 {
	switch {
	case c.Tipo == RAIZ:
		return 1
	case c == cv.Chefe && cv.aberta():
		return math.Round(dano * COVIL_BRASA)
	}
	return dano
}

// Forca é o multiplicador de ataque da chefe: cresce com o grupo, na última fase e na fúria.
func (cv *Covil) Forca(*CriaturaViva) float64 {
	f := covilAtaque[max(cv.N, 1)-1] / float64(CRIATURAS_COVIL[ESCORA].Ataque)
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
	}
}

// AoSofrer não é usado na sala.
func (cv *Covil) AoSofrer(*CriaturaViva, *Jogador, float64) {}

// AoCair tira da luta quem caiu; sem ninguém de pé, a sala vence.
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
	if cv.Estado == CovilLuta && len(cv.dentro) == 0 {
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
		m.Remover(c)
	case ESCORA:
		c.Vida = 0
		m.dizer(c, CRIATURAS_COVIL[ESCORA].Falas.Queda)
		cv.encerrar(CovilVitoria)
		c.Mudou |= MudVida
		m.mudou(c)
		for _, p := range cv.dentro {
			m.Evento(p, "chefe", fmt.Sprintf("A Escora Viva caiu em %s!", tempoCurto(cv.Fim-cv.Inicio)))
		}
	}
	cv.mudou()
}

// ===== tela =================================================================

// VistaCovil é o retrato da sala para um jogador.
type VistaCovil struct {
	T       string        `json:"t"`
	Agora   int64         `json:"agora"`
	Estado  EstadoCovil   `json:"estado"`
	Dentro  bool          `json:"dentro"`
	Preso   bool          `json:"preso"`
	Casulo  bool          `json:"casulo"`
	Gente   []string      `json:"gente"`
	Maximo  int           `json:"maximo"`
	Niveis  []int         `json:"niveis"`
	Fase    int           `json:"fase"`
	Fases   []FaseModelo  `json:"fases,omitempty"`
	Chefe   string        `json:"chefe"`
	Inicio  int64         `json:"inicio"`
	Fim     int64         `json:"fim"`
	Escora  int64         `json:"escora"`  // até quando segura o teto
	Aberta  int64         `json:"aberta"`  // até quando o peito fica aberto
	Casulos int64         `json:"casulos"` // prazo para quebrar os casulos
	Volta   int64         `json:"volta"`   // quando a sala se refaz
	Partes  []PartesCovil `json:"partes"`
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
		fases = FASES_COVIL
	}
	v := VistaCovil{T: "covil", Agora: cv.mundo.Agora, Estado: cv.Estado, Maximo: COVIL_MAXIMO, Fase: cv.Fase, Fases: fases,
		Gente: []string{}, Niveis: []int{}, Partes: []PartesCovil{},
		Inicio: cv.Inicio, Fim: cv.Fim, Escora: cv.escorandoAt, Aberta: cv.abertaAte, Casulos: cv.casuloAte, Volta: cv.recomecaEm}
	for n := range KIT_COVIL {
		v.Niveis = append(v.Niveis, n)
	}
	sort.Ints(v.Niveis)
	for _, q := range cv.dentro {
		v.Gente = append(v.Gente, q.D.Nome)
	}
	if cv.Chefe != nil {
		v.Chefe = cv.Chefe.ID
	}
	if p != nil {
		v.Dentro, v.Preso, v.Casulo = cv.Dentro(p), cv.presos[p] != nil, cv.guardados[p] != nil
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
