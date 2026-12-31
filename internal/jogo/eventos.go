// Motor dos eventos: agenda, inscrição, fases, contribuição, recuperação e fechamento.
// As regras em números estão em ocorrencias.go.
// agendada → anunciada → aberta → ativa → concluida | fracassada | cancelada.
package jogo

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
)

// EstadoEvento descreve o ciclo de vida de uma ocorrência.
type EstadoEvento string

const (
	EstadoEventoAgendada   EstadoEvento = "agendada"
	EstadoEventoAnunciada  EstadoEvento = "anunciada"
	EstadoEventoAberta     EstadoEvento = "aberta"
	EstadoEventoAtiva      EstadoEvento = "ativa"
	EstadoEventoConcluida  EstadoEvento = "concluida"
	EstadoEventoFracassada EstadoEvento = "fracassada"
	EstadoEventoCancelada  EstadoEvento = "cancelada"
)

// PorModo acumula contribuição por modo ("h", "r", "a").
type PorModo map[string]float64

func novoPorModo() PorModo { return PorModo{"h": 0, "r": 0, "a": 0} }

func somaPorModo(m PorModo) float64 { return m["h"] + m["r"] + m["a"] }

// InscritoEvento guarda o estado de um participante dentro de uma ocorrência.
type InscritoEvento struct {
	Conta    int64   `json:"conta"`
	Nome     string  `json:"nome"`
	Nivel    int     `json:"nivel"`
	Contado  bool    `json:"contado"`
	Saiu     bool    `json:"saiu"`
	Dano     PorModo `json:"dano"`
	Sofrido  PorModo `json:"sofrido"`
	Objetivo PorModo `json:"objetivo"`
	Mortes   int     `json:"mortes"`
	Janelas  int     `json:"janelas"`
	Janela   int     `json:"janela"`
	GolpeEm  int64   `json:"golpeEm"`
	// Quedas soma as quedas da ocorrência inteira. Mortes recomeça quando a luta recomeça, porque pesa no prêmio.
	Quedas int `json:"quedas,omitempty"`
}

// PontoEvento é um mourão ou o Seu Nico defendido na Invasão do Prado.
type PontoEvento struct {
	Nome   string `json:"nome"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
	Vida   int    `json:"vida"`
	Max    int    `json:"max"`
	Pessoa bool   `json:"pessoa,omitempty"`
}

// Ocorrencia é uma instância viva de evento.
type Ocorrencia struct {
	ID         string
	Modelo     ModeloId
	Inicio     int64
	Fim        *int64
	Estado     EstadoEvento
	Fase       int
	Semana     int
	Inscritos  map[int64]*InscritoEvento
	N          int
	Decorrido  int64
	AbertaEm   int64
	ReunirEm   int64
	VazioDesde int64
	GracaAte   int64
	Pontos     []PontoEvento
	Fila       int
	NasceEm    int64
	Abatidos   int
	Ondas      int
	DanoLider  float64
	Chefe      *CriaturaViva
	Ajudantes  []*CriaturaViva
	Creditados map[string]map[int64]bool
	Motivo     string
	Lutou      bool // a luta chegou a começar, mesmo que depois a área tenha esvaziado
}

// ResultadoEvento resume o desfecho individual de um participante.
type ResultadoEvento struct {
	ID       string
	Modelo   ModeloId
	Nome     string
	Estado   EstadoEvento
	Elegivel bool
	Parte    float64
	Pontos   int
	Modo     ModoEco
	Mortes   int
	Premio   *PremioEvento
	Motivo   string
}

// VistaPontoEvento é o formato enviado ao cliente WebSocket para um ponto defendido.
type VistaPontoEvento struct {
	Nome   string `json:"nome"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
	V      int    `json:"v"`
	M      int    `json:"m"`
	Pessoa bool   `json:"pessoa,omitempty"`
}

// VistaOcorrencia é o formato enviado ao cliente WebSocket e ao resumo do agente.
type VistaOcorrencia struct {
	ID        string             `json:"id"`
	Modelo    ModeloId           `json:"modelo"`
	Estado    EstadoEvento       `json:"estado"`
	Inicio    int64              `json:"inicio"`
	Fase      int                `json:"fase"`
	Inscritos int                `json:"inscritos"`
	Lutando   int                `json:"lutando"`
	Fechada   bool               `json:"fechada"`
	Comeca    *int64             `json:"comeca"`
	Ate       *int64             `json:"ate"`
	Chefe     *string            `json:"chefe"`
	Pontos    []VistaPontoEvento `json:"pontos"`
}

// MetaPessoalEventos é uma meta semanal vista pelo jogador.
type MetaPessoalEventos struct {
	Pontos int    `json:"pontos"`
	Premio string `json:"premio"`
	Feita  bool   `json:"feita"`
}

// SemanaPessoalEventos resume o progresso da semana do jogador.
type SemanaPessoalEventos struct {
	Pontos  int                  `json:"pontos"`
	Termina int64                `json:"termina"`
	Metas   []MetaPessoalEventos `json:"metas"`
}

// TrocaPessoalEventos mostra uma troca e se o jogador já pode fazê-la.
type TrocaPessoalEventos struct {
	ID         string         `json:"id"`
	Nome       string         `json:"nome"`
	Fragmentos int            `json:"fragmentos"`
	Ouro       int64          `json:"ouro"`
	Itens      map[string]int `json:"itens"`
	Trava      string         `json:"trava"`
}

// ResultadoPessoalEventos é uma linha do histórico pessoal de eventos.
type ResultadoPessoalEventos struct {
	ID           string `json:"id"`
	Nome         string `json:"nome"`
	Em           int64  `json:"em"`
	Estado       string `json:"estado"`
	Elegivel     bool   `json:"elegivel"`
	Contribuicao int    `json:"contribuicao"`
	Pontos       int    `json:"pontos"`
	Modo         string `json:"modo"`
	Mortes       int    `json:"mortes"`
	Premio       string `json:"premio"`
	Motivo       string `json:"motivo"` // o que encerrou o evento: tempo, queda do chefe, fuga do Seu Nico
}

// PessoalEventos reúne os dados pessoais da aba Eventos e da ferramenta MCP.
type PessoalEventos struct {
	Semana     SemanaPessoalEventos      `json:"semana"`
	Fragmentos int                       `json:"fragmentos"`
	Titulos    []string                  `json:"titulos"`
	Caixa      []CaixaItem               `json:"caixa"`
	Trocas     []TrocaPessoalEventos     `json:"trocas"`
	Resultados []ResultadoPessoalEventos `json:"resultados"`
}

// CatalogoModelo expõe os campos públicos de um modelo de evento.
type CatalogoModelo struct {
	Nome        string       `json:"nome"`
	Categoria   Categoria    `json:"categoria"`
	Lugar       string       `json:"lugar"`
	Resumo      string       `json:"resumo"`
	X           int          `json:"x"`
	Y           int          `json:"y"`
	Raio        int          `json:"raio"`
	Minimo      int          `json:"minimo"`
	Recomendado [2]int       `json:"recomendado"`
	Limite      int64        `json:"limite"`
	Fases       []FaseModelo `json:"fases"`
	Pontos      int          `json:"pontos"`
	Premio      TabelaPremio `json:"premio"`
}

const (
	eventoDiaMs     int64 = 86_400_000
	eventoHoraMs    int64 = 3_600_000
	defendeRaio           = 3
	maxRecentesHist       = 20
)

var lugarDosPontos = []PontoEvento{
	{Nome: "Mourão do poente", X: 97, Y: 94},
	{Nome: "Mourão do meio", X: 101, Y: 97},
	{Nome: "Mourão do nascente", X: 106, Y: 94},
	{Nome: "Seu Nico", X: 101, Y: 92, Pessoa: true},
}

var nascentesInvasao = [][2]int{{95, 106}, {101, 107}, {107, 106}, {112, 99}, {112, 91}}

func longeCheb(ax, ay, bx, by int) int {
	dx := ax - bx
	if dx < 0 {
		dx = -dx
	}
	dy := ay - by
	if dy < 0 {
		dy = -dy
	}
	if dx > dy {
		return dx
	}
	return dy
}

type fechamentoEvento struct {
	o      *Ocorrencia
	contas []int64
	gravar func() error
	depois func()
}

// Eventos coordena agenda, inscrição, combate, pontuação e encerramento dos eventos.
type Eventos struct {
	Vivas  map[string]*Ocorrencia
	Versao int

	mundo      *Mundo
	banco      *Banco
	sorte      func() float64
	aoTerminar []func(conta int64, r ResultadoEvento)
	recentes   map[string]map[int64]ResultadoEvento
	ordemRec   []string
	fechando   []*fechamentoEvento
	em         int64
	ultimo     int64
	avisoEm    int64
}

// NewEventos carrega ocorrências abertas do banco e prepara o motor de eventos.
func NewEventos(m *Mundo, b *Banco, sorte func() float64) *Eventos {
	ev := &Eventos{
		Vivas:    map[string]*Ocorrencia{},
		Versao:   1,
		mundo:    m,
		banco:    b,
		sorte:    sorte,
		recentes: map[string]map[int64]ResultadoEvento{},
		ultimo:   m.Agora,
	}
	if abertas, err := b.OcorrenciasAbertas(); err == nil {
		for _, l := range abertas {
			ev.carregar(l)
		}
	}
	return ev
}

// AddAoTerminar registra um callback disparado após o encerramento persistido de cada evento.
func (ev *Eventos) AddAoTerminar(fn func(conta int64, r ResultadoEvento)) {
	ev.aoTerminar = append(ev.aoTerminar, fn)
}

// ===== agenda ===============================================================

// Atual devolve a ocorrência em curso ou a próxima agendada para o modelo.
func (ev *Eventos) Atual(modelo ModeloId) *Ocorrencia {
	for _, o := range ev.Vivas {
		if o.Modelo == modelo {
			return o
		}
	}
	return nil
}

func (ev *Eventos) invasoes(perto int64) []int64 {
	d := int64(math.Floor(float64(perto)/float64(eventoDiaMs))) * eventoDiaMs
	out := make([]int64, 0, 4*len(HORAS_DA_INVASAO))
	for n := int64(-1); n <= 2; n++ {
		for _, h := range HORAS_DA_INVASAO {
			out = append(out, d+n*eventoDiaMs+int64(h)*eventoHoraMs)
		}
	}
	return out
}

func (ev *Eventos) proximo(modelo ModeloId) int64 {
	t := ev.mundo.Agora
	if modelo == ModeloInvasaoPrado {
		for _, i := range ev.invasoes(t) {
			if i > t && !ev.banco.ExisteOcorrencia(fmt.Sprintf("%s:%d", modelo, i)) {
				return i
			}
		}
		return t + eventoDiaMs
	}
	a, b := int64(10*minEventoMs), int64(20*minEventoMs)
	if _, existe := ev.banco.UltimaOcorrencia(string(modelo)); existe {
		a, b = VOLTA_DO_ALFA_MIN, VOLTA_DO_ALFA_MAX
	}
	quando := t + int64(jsRound(float64(a)+ev.sorte()*float64(b-a)))
	for _, i := range ev.invasoes(t) {
		diff := quando - i
		if diff < 0 {
			diff = -diff
		}
		if diff < FOLGA_DO_ALFA {
			return i + FOLGA_DO_ALFA + int64(jsRound(ev.sorte()*600_000))
		}
	}
	return quando
}

func (ev *Eventos) agendar(modelo ModeloId) {
	inicio := ev.proximo(modelo)
	o := ev.nova(fmt.Sprintf("%s:%d", modelo, inicio), modelo, inicio)
	if err := ev.gravar(o); err != nil {
		ev.mundo.Falhas++
		fmt.Fprintf(os.Stderr, "Não foi possível gravar o agendamento de %s; nova tentativa em seguida: %v\n", o.ID, err)
	}
	ev.Vivas[o.ID] = o
	ev.Versao++
}

func (ev *Eventos) nova(id string, modelo ModeloId, inicio int64) *Ocorrencia {
	return &Ocorrencia{
		ID:         id,
		Modelo:     modelo,
		Inicio:     inicio,
		Estado:     EstadoEventoAgendada,
		Semana:     SemanaDe(inicio),
		Inscritos:  map[int64]*InscritoEvento{},
		Pontos:     []PontoEvento{},
		Ajudantes:  []*CriaturaViva{},
		Creditados: map[string]map[int64]bool{},
	}
}

// ===== memória e disco ======================================================

type dadosOcorrencia struct {
	Inscritos []*InscritoEvento `json:"inscritos"`
	N         int               `json:"n"`
	Decorrido int64             `json:"decorrido"`
	Pontos    []PontoEvento     `json:"pontos"`
	Abatidos  int               `json:"abatidos"`
	Ondas     int               `json:"ondas"`
	DanoLider float64           `json:"danoLider"`
	Motivo    string            `json:"motivo,omitempty"`
	Lutou     bool              `json:"lutou,omitempty"`
}

func (ev *Eventos) linha(o *Ocorrencia) LinhaOcorrencia {
	ins := make([]*InscritoEvento, 0, len(o.Inscritos))
	for _, i := range o.Inscritos {
		ins = append(ins, i)
	}
	raw, _ := json.Marshal(dadosOcorrencia{
		Inscritos: ins,
		N:         o.N,
		Decorrido: o.Decorrido,
		Pontos:    o.Pontos,
		Abatidos:  o.Abatidos,
		Ondas:     o.Ondas,
		DanoLider: o.DanoLider,
		Motivo:    o.Motivo,
		Lutou:     o.Lutou,
	})
	return LinhaOcorrencia{
		ID:        o.ID,
		Modelo:    string(o.Modelo),
		Categoria: string(MODELOS[o.Modelo].Categoria),
		Inicio:    o.Inicio,
		Fim:       o.Fim,
		Estado:    string(o.Estado),
		Fase:      o.Fase,
		Semana:    o.Semana,
		Dados:     string(raw),
		Salvo:     ev.mundo.Agora,
	}
}

func (ev *Eventos) gravar(o *Ocorrencia) error {
	return ev.banco.GravarOcorrencia(ev.linha(o))
}

// SnapshotLinhas devolve cópias imutáveis das ocorrências vivas para gravação fora de m.mu.
func (ev *Eventos) SnapshotLinhas() []LinhaOcorrencia {
	if ev == nil || len(ev.Vivas) == 0 {
		return nil
	}
	out := make([]LinhaOcorrencia, 0, len(ev.Vivas))
	for _, o := range ev.Vivas {
		l := ev.linha(o)
		if l.Fim != nil {
			f := *l.Fim
			l.Fim = &f
		}
		out = append(out, l)
	}
	return out
}

// Salvar grava todas as ocorrências junto com os personagens. As agendadas entram: já podem ter inscritos.
func (ev *Eventos) Salvar() {
	for _, o := range ev.Vivas {
		_ = ev.gravar(o)
	}
}

// gravarInscricao guarda na hora quem entrou ou saiu. Se falhar, Salvar tenta de novo em seguida.
func (ev *Eventos) gravarInscricao(o *Ocorrencia) {
	if err := ev.gravar(o); err != nil {
		ev.mundo.Falhas++
		fmt.Fprintf(os.Stderr, "Não foi possível gravar a inscrição em %s; nova tentativa em seguida: %v\n", o.ID, err)
	}
}

func (ev *Eventos) carregar(l LinhaOcorrencia) {
	t := ev.mundo.Agora
	mid := ModeloId(l.Modelo)
	if _, ok := MODELOS[mid]; !ok {
		fim := t
		l.Fim = &fim
		l.Estado = string(EstadoEventoCancelada)
		l.Salvo = t
		_ = ev.banco.GravarOcorrencia(l)
		return
	}
	var d dadosOcorrencia
	_ = json.Unmarshal([]byte(l.Dados), &d)
	o := ev.nova(l.ID, mid, l.Inicio)
	o.Estado = EstadoEvento(l.Estado)
	o.Fase = l.Fase
	o.Lutou = d.Lutou || o.Estado == EstadoEventoAtiva // antes do abrir abaixo, que grava de novo
	for _, i := range d.Inscritos {
		if i.Dano == nil {
			i.Dano = novoPorModo()
		}
		if i.Sofrido == nil {
			i.Sofrido = novoPorModo()
		}
		if i.Objetivo == nil {
			i.Objetivo = novoPorModo()
		}
		if i.Quedas < i.Mortes { // gravado antes de Quedas existir
			i.Quedas = i.Mortes
		}
		o.Inscritos[i.Conta] = i
	}
	ev.Vivas[o.ID] = o
	ref := l.Salvo
	if o.Estado == EstadoEventoAgendada || o.Estado == EstadoEventoAnunciada {
		ref = o.Inicio
		if t < ref {
			ref = t
		}
	}
	if t-ref > FORA_DO_AR {
		ev.cancelar(o, "O servidor ficou fora do ar.")
		return
	}
	if o.Estado == EstadoEventoAberta {
		ev.abrir(o)
		return
	}
	if o.Estado != EstadoEventoAtiva {
		return
	}
	o.N = d.N
	o.Decorrido = d.Decorrido
	o.Abatidos = d.Abatidos
	o.Ondas = d.Ondas
	o.Pontos = d.Pontos
	o.DanoLider = 0
	o.GracaAte = t + GRACA
	o.NasceEm = t + 10_000
	for _, i := range o.Inscritos {
		i.GolpeEm = 0
	}
	if o.Modelo == ModeloLoboAlfa {
		ev.surgirAlfa(o)
		c := o.Chefe
		c.VidaMax = ev.vidaDoChefe(o)
		frac := 1.0
		if o.Fase >= 0 && o.Fase < len(FASE_DO_ALFA) {
			frac = FASE_DO_ALFA[o.Fase]
		}
		c.Vida = math.Round(c.VidaMax * frac)
		if o.Fase == 1 {
			ev.uivar(o)
		}
	} else if o.Fase == 3 {
		ev.surgirLider(o)
	} else {
		o.Fila = ev.tamanhoDaOnda(o)
	}
}

// ===== inscrição ============================================================

func (ev *Eventos) dentro(o *Ocorrencia, p *Jogador) bool {
	m := MODELOS[o.Modelo]
	return longeCheb(p.X, p.Y, m.X, m.Y) <= m.Raio
}

func (ev *Eventos) fechada(o *Ocorrencia) bool {
	if o.Estado != EstadoEventoAtiva {
		return false
	}
	if o.Modelo == ModeloLoboAlfa {
		return o.Chefe != nil && o.Chefe.Vida <= o.Chefe.VidaMax*0.5
	}
	return o.Fase == 3 && o.Chefe != nil && o.Chefe.Vida <= o.Chefe.VidaMax*0.5
}

// Inscrever inscreve um jogador numa ocorrência aberta ou futura. A inscrição nova fecha quando o chefe passa da
// metade da vida; quem se inscreveu antes disso pode chegar e lutar até o fim.
func (ev *Eventos) Inscrever(p *Jogador, id string) Resultado {
	if p.RenasceEm != 0 {
		return Falha("Você está caído.")
	}
	o := ev.Vivas[id]
	if o == nil {
		return Falha("Esse evento já terminou.")
	}
	m := MODELOS[o.Modelo]
	nivel := ev.mundo.Nivel(p, PericiaCombate)
	ja := o.Inscritos[p.D.ID]
	if ev.mundo.Moradores[p.D.ID] {
		return Falha("Moradores não participam de eventos.")
	}
	if ja != nil && !ja.Saiu {
		return Resultado{Ok: true, Valor: fmt.Sprintf("Você já está em %s.", m.Nome)}
	}
	if nivel < m.Minimo {
		return Falha(fmt.Sprintf("%s exige combate %d; o seu é %d.", m.Nome, m.Minimo, nivel))
	}
	if ev.fechada(o) {
		return Falha(fmt.Sprintf("A entrada em %s já fechou: a luta passou da metade.", m.Nome))
	}
	if ja != nil {
		ja.Saiu = false
	} else {
		o.Inscritos[p.D.ID] = &InscritoEvento{
			Conta:    p.D.ID,
			Nome:     p.D.Nome,
			Nivel:    nivel,
			Dano:     novoPorModo(),
			Sofrido:  novoPorModo(),
			Objetivo: novoPorModo(),
			Janela:   -1,
		}
	}
	ev.Versao++
	ev.gravarInscricao(o)
	msg := "Esteja na área quando abrir."
	if o.Estado == EstadoEventoAtiva {
		msg = "A luta já começou."
	} else if o.Estado == EstadoEventoAberta {
		msg = "Está aberto: vá até lá."
	}
	return Resultado{Ok: true, Valor: fmt.Sprintf("Inscrição feita: %s. %s", m.Nome, msg)}
}

// Sair remove a inscrição de um jogador.
// Desistir continua permitido enquanto o personagem está caído (quem caiu na luta pode sair sem apagar a queda).
func (ev *Eventos) Sair(p *Jogador, id string) Resultado {
	o := ev.Vivas[id]
	var i *InscritoEvento
	if o != nil {
		i = o.Inscritos[p.D.ID]
	}
	if o == nil || i == nil || i.Saiu {
		return Falha("Você não está nesse evento.")
	}
	if i.Contado || i.Quedas > 0 {
		i.Saiu = true
	} else {
		delete(o.Inscritos, p.D.ID)
	}
	for _, c := range ev.dela(o) {
		if c.Alvo == p {
			c.Alvo = nil
		}
	}
	ev.Versao++
	ev.gravarInscricao(o)
	return Resultado{Ok: true, Valor: fmt.Sprintf("Você saiu de %s.", MODELOS[o.Modelo].Nome)}
}

// Inscrito diz se a conta está inscrita e ativa na ocorrência.
func (ev *Eventos) Inscrito(id string, conta int64) bool {
	o := ev.Vivas[id]
	if o == nil {
		return false
	}
	i := o.Inscritos[conta]
	return i != nil && !i.Saiu
}

// EntrarNaLuta inscreve automaticamente quando o jogador ataca uma criatura do evento. Durante a contagem, a
// inscrição vale, mas o ataque não.
func (ev *Eventos) EntrarNaLuta(p *Jogador, id string) Resultado {
	o := ev.Vivas[id]
	r := ev.Inscrever(p, id)
	if !r.Ok || o.Estado == EstadoEventoAtiva {
		return r
	}
	quando := "quando alguém inscrito chegar à área"
	if o.ReunirEm != 0 {
		quando = "em " + TempoCurto(o.ReunirEm-ev.mundo.Agora)
	}
	return Falha(fmt.Sprintf("%s ainda não pode ser atacado. Você está inscrito; a contagem para a luta termina %s.", MODELOS[o.Modelo].Nome, quando))
}

// Luta diz se o jogador pode mirar e bater nas criaturas da ocorrência. Antes do fim da contagem, ninguém pode:
// quem chega primeiro, de qualquer nível e jogando ou pelo Eco, espera os outros.
func (ev *Eventos) Luta(id string, p *Jogador) bool {
	o := ev.Vivas[id]
	if o == nil || o.Estado != EstadoEventoAtiva {
		return false
	}
	i := o.Inscritos[p.D.ID]
	return i != nil && !i.Saiu
}

// NaLuta diz se o jogador pode ser perseguido e atingido pelas criaturas da ocorrência.
func (ev *Eventos) NaLuta(id string, p *Jogador) bool {
	o := ev.Vivas[id]
	if o == nil || o.Estado != EstadoEventoAtiva {
		return false
	}
	i := o.Inscritos[p.D.ID]
	return i != nil && i.Contado && !i.Saiu
}

// Contou diz se a conta teve participação elegível no evento recém-encerrado.
func (ev *Eventos) Contou(id string, conta int64) bool {
	r, ok := ev.recentes[id]
	if !ok {
		return false
	}
	res, ok := r[conta]
	return ok && res.Elegivel
}

type presenteEvento struct {
	i *InscritoEvento
	p *Jogador
}

func (ev *Eventos) presentes(o *Ocorrencia) []presenteEvento {
	out := []presenteEvento{}
	for _, i := range o.Inscritos {
		if i.Saiu {
			continue
		}
		if p := ev.mundo.Jogadores[i.Conta]; p != nil && ev.dentro(o, p) {
			out = append(out, presenteEvento{i: i, p: p})
		}
	}
	return out
}

func (ev *Eventos) contar(o *Ocorrencia, i *InscritoEvento, p *Jogador) {
	if i.Contado {
		return
	}
	i.Contado = true
	i.Nivel = ev.mundo.Nivel(p, PericiaCombate)
	o.N++
	ev.Versao++
	if o.Estado != EstadoEventoAtiva || o.Chefe == nil {
		return
	}
	// quem chega no meio aumenta a vida do chefe, na proporção que resta; nunca a diminui
	c := o.Chefe
	nova := ev.vidaDoChefe(o)
	if nova <= c.VidaMax {
		return
	}
	c.Vida = math.Round(c.Vida * nova / c.VidaMax)
	c.VidaMax = nova
	ev.mundo.Mudou(c)
}

// ===== laço =================================================================

// Tick avança a agenda, os eventos vivos e tenta regravar fechamentos pendentes.
func (ev *Eventos) Tick() {
	t := ev.mundo.Agora
	if t < ev.em {
		return
	}
	ev.em = t + 250
	dt := t - ev.ultimo
	if dt < 0 {
		dt = 0
	} else if dt > 1000 {
		dt = 1000
	}
	ev.ultimo = t
	vivas := make([]*Ocorrencia, 0, len(ev.Vivas))
	for _, o := range ev.Vivas {
		vivas = append(vivas, o)
	}
	for _, o := range vivas {
		func() {
			defer func() {
				if rec := recover(); rec != nil {
					ev.mundo.Falhas++
					fmt.Fprintf(os.Stderr, "Evento %s encerrado por erro: %v\n", o.ID, rec)
					if _, existe := ev.Vivas[o.ID]; existe {
						ev.cancelar(o, "Falha no evento.")
					}
				}
			}()
			ev.passo(o, dt)
		}()
	}
	fech := append([]*fechamentoEvento(nil), ev.fechando...)
	for _, f := range fech {
		ev.fechar(f)
	}
	for _, m := range IDS_MODELOS {
		if ev.Atual(m) == nil {
			ev.agendar(m)
		}
	}
}

func (ev *Eventos) passo(o *Ocorrencia, dt int64) {
	t := ev.mundo.Agora
	m := MODELOS[o.Modelo]
	if o.Estado == EstadoEventoAgendada {
		if t >= o.Inicio-m.Anuncio {
			o.Estado = EstadoEventoAnunciada
			_ = ev.gravar(o)
			ev.Versao++
			mins := jsRound(float64(o.Inicio-t) / 60_000)
			if mins < 1 {
				mins = 1
			}
			ev.avisar(o, fmt.Sprintf("%s abre em %d min.", m.Nome, mins), "ocorrencia")
		}
		return
	}
	if o.Estado == EstadoEventoAnunciada {
		if t >= o.Inicio {
			ev.abrir(o)
			ev.avisar(o, fmt.Sprintf("%s abriu! Vá até a área para lutar.", m.Nome), "ocorrencia")
		}
		return
	}
	la := ev.presentes(o)
	if o.Estado == EstadoEventoAberta {
		if len(la) == 0 {
			o.ReunirEm = 0
			if t-o.AbertaEm >= SEM_NINGUEM {
				motivo := "Ninguém apareceu."
				if o.Lutou {
					motivo = "Quem começou a luta saiu da área e ninguém voltou."
				}
				ev.cancelar(o, motivo)
			}
			return
		}
		o.AbertaEm = t
		if o.ReunirEm == 0 {
			o.ReunirEm = t + m.Reunir
			ev.Versao++
			ev.avisar(o, fmt.Sprintf("%s: a luta começa em %s. Ninguém ataca antes.", m.Nome, TempoCurto(m.Reunir)), "ocorrencia")
		}
		if t >= o.ReunirEm {
			ev.iniciar(o)
		}
		return
	}
	for _, x := range la { // inscrição nova fecha na metade; quem está aqui se inscreveu a tempo
		ev.contar(o, x.i, x.p)
	}
	temContado := false
	for _, x := range la {
		if x.i.Contado {
			temContado = true
			break
		}
	}
	if temContado {
		o.VazioDesde = 0
		o.GracaAte = 0
		o.Decorrido += dt
	} else if t >= o.GracaAte {
		if o.VazioDesde == 0 {
			o.VazioDesde = t
		}
		o.Decorrido += dt
		if t-o.VazioDesde >= ABANDONO {
			ev.reabrir(o)
			return
		}
	} else {
		return
	}
	if o.Decorrido >= m.Limite {
		ev.terminar(o, EstadoEventoFracassada, "O tempo acabou.")
		return
	}
	if o.Modelo == ModeloLoboAlfa {
		ev.passoDoAlfa(o)
	} else {
		ev.passoDaInvasao(o, la)
	}
}

func (ev *Eventos) avisar(o *Ocorrencia, texto, tipo string) {
	for _, i := range o.Inscritos {
		if i.Saiu {
			continue
		}
		if p := ev.mundo.Jogadores[i.Conta]; p != nil {
			ev.mundo.Evento(p, tipo, texto)
		}
	}
}

func (ev *Eventos) abrir(o *Ocorrencia) {
	o.Estado = EstadoEventoAberta
	o.AbertaEm = ev.mundo.Agora
	o.ReunirEm = 0
	o.Fase = 0
	o.N = 0
	if o.Modelo == ModeloLoboAlfa {
		ev.surgirAlfa(o)
	} else {
		o.Pontos = ev.montarPontos(1)
	}
	_ = ev.gravar(o)
	ev.Versao++
}

func (ev *Eventos) iniciar(o *Ocorrencia) {
	la := ev.presentes(o)
	for _, x := range la {
		ev.contar(o, x.i, x.p)
	}
	o.Estado = EstadoEventoAtiva
	o.Lutou = true
	o.Decorrido = 0
	o.VazioDesde = 0
	o.ReunirEm = 0
	if o.Modelo == ModeloLoboAlfa {
		c := o.Chefe
		c.VidaMax = ev.vidaDoChefe(o)
		c.Vida = c.VidaMax
		ev.mundo.Mudou(c)
	} else {
		o.Pontos = ev.montarPontos(o.N)
		o.Fila = ev.tamanhoDaOnda(o)
		o.NasceEm = ev.mundo.Agora + 3000
	}
	_ = ev.gravar(o)
	ev.Versao++
	m := MODELOS[o.Modelo]
	ev.avisar(o, fmt.Sprintf("%s começou. %s", m.Nome, m.Fases[0].Objetivo), "ocorrencia")
}

func (ev *Eventos) reabrir(o *Ocorrencia) {
	ev.limpar(o)
	for id, i := range o.Inscritos {
		if i.Saiu && i.Quedas == 0 {
			delete(o.Inscritos, id)
		} else {
			i.Contado = false
			i.Dano = novoPorModo()
			i.Sofrido = novoPorModo()
			i.Objetivo = novoPorModo()
			i.Mortes = 0
			i.Janelas = 0
			i.Janela = -1
		}
	}
	o.Decorrido = 0
	o.Abatidos = 0
	o.Ondas = 0
	o.DanoLider = 0
	o.VazioDesde = 0
	o.GracaAte = 0
	o.Fila = 0
	ev.abrir(o)
	ev.avisar(o, fmt.Sprintf("%s: a área ficou vazia e a luta recomeçou do zero.", MODELOS[o.Modelo].Nome), "ocorrencia")
}

func (ev *Eventos) dela(o *Ocorrencia) []*CriaturaViva {
	out := []*CriaturaViva{}
	for _, c := range ev.mundo.CriaturasEvento {
		if c.Evento == o.ID {
			out = append(out, c)
		}
	}
	return out
}

func (ev *Eventos) limpar(o *Ocorrencia) {
	for _, c := range ev.dela(o) {
		ev.mundo.Remover(c)
	}
	o.Chefe = nil
	o.Ajudantes = []*CriaturaViva{}
	o.Creditados = map[string]map[int64]bool{}
}

func (ev *Eventos) mudarFase(o *Ocorrencia, n int) {
	o.Fase = n
	_ = ev.gravar(o)
	ev.Versao++
	f := MODELOS[o.Modelo].Fases[n]
	ev.avisar(o, fmt.Sprintf("%s: %s", f.Nome, f.Objetivo), "luta")
}

func (ev *Eventos) vaga(x, y int) Ponto {
	for r := 0; r < 5; r++ {
		for b := -r; b <= r; b++ {
			for a := -r; a <= r; a++ {
				if longeCheb(a, b, 0, 0) == r && ev.mundo.Mapa.Livre(x+a, y+b) {
					return Ponto{X: x + a, Y: y + b}
				}
			}
		}
	}
	return Ponto{X: x, Y: y}
}

// ===== Lobo Alfa ============================================================

func (ev *Eventos) surgirAlfa(o *Ocorrencia) {
	m := MODELOS[ModeloLoboAlfa]
	o.Chefe = ev.mundo.Surgir("lobo_alfa", m.X, m.Y, o.ID, float64(CRIATURAS_EVENTO["lobo_alfa"].Vida))
	o.Chefe.Meta = &Ponto{X: m.X, Y: m.Y}
}

func (ev *Eventos) uivar(o *Ocorrencia) {
	c := o.Chefe
	voltas := [][2]int{{2, 0}, {-2, 0}, {0, 2}, {0, -2}, {2, 2}}
	alfaDef := CRIATURAS_EVENTO["lobo_alfa"]
	if alfaDef.Falas != nil && len(alfaDef.Falas.Ajuda) > 0 {
		ev.mundo.Dizer(c, alfaDef.Falas.Ajuda[0])
	}
	k := o.N
	if k < 1 {
		k = 1
	} else if k > ESCALA_MAXIMA {
		k = ESCALA_MAXIMA
	}
	qtd := LOBOS_DO_UIVO[k-1]
	for i := 0; i < qtd && i < len(voltas); i++ {
		v := ev.vaga(c.X+voltas[i][0], c.Y+voltas[i][1])
		l := ev.mundo.Surgir("lobo", v.X, v.Y, o.ID, math.Round(float64(CRIATURAS["lobo"].Vida)*o.escalaDoTime()))
		l.Meta = &Ponto{X: c.OrigemX, Y: c.OrigemY}
		o.Ajudantes = append(o.Ajudantes, l)
	}
}

func (ev *Eventos) passoDoAlfa(o *Ocorrencia) {
	c := o.Chefe
	if c == nil || c.VidaMax <= 0 {
		return
	}
	f := c.Vida / c.VidaMax
	if o.Fase == 0 && f <= FASE_DO_ALFA[1] {
		ev.mudarFase(o, 1)
		ev.uivar(o)
	}
	if o.Fase == 1 && f <= FASE_DO_ALFA[2] {
		ev.mudarFase(o, 2)
		if alfaDef := CRIATURAS_EVENTO["lobo_alfa"]; alfaDef.Falas != nil {
			ev.mundo.Dizer(c, alfaDef.Falas.Furia)
		}
	}
}

// ===== Invasão do Prado =====================================================

func (ev *Eventos) montarPontos(n int) []PontoEvento {
	k := n
	if k < 1 {
		k = 1
	} else if k > 8 {
		k = 8
	}
	out := make([]PontoEvento, len(lugarDosPontos))
	for i, p := range lugarDosPontos {
		base := VIDA_DO_MOURAO
		if p.Pessoa {
			base = VIDA_DO_MORADOR
		}
		mx := jsRound(float64(base) * (0.75 + 0.25*float64(k)))
		p.Vida = mx
		p.Max = mx
		out[i] = p
	}
	return out
}

func (ev *Eventos) tamanhoDaOnda(o *Ocorrencia) int {
	w := ONDAS[o.Fase]
	k := o.N
	if k < 1 {
		k = 1
	} else if k > 8 {
		k = 8
	}
	return w.Base + w.PorPessoa*k
}

func (ev *Eventos) pontoPara(o *Ocorrencia) PontoEvento {
	deBoa := []PontoEvento{}
	for _, p := range o.Pontos {
		if !p.Pessoa && p.Vida > 0 {
			deBoa = append(deBoa, p)
		}
	}
	if (len(deBoa) < 3 && ev.sorte() < 0.5) || len(deBoa) == 0 {
		return o.Pontos[len(o.Pontos)-1]
	}
	return deBoa[int(ev.sorte()*float64(len(deBoa)))]
}

func (ev *Eventos) surgirInvasor(o *Ocorrencia) {
	w := ONDAS[o.Fase]
	nasc := nascentesInvasao[int(ev.sorte()*float64(len(nascentesInvasao)))]
	v := ev.vaga(nasc[0], nasc[1])
	tipo := w.Tipos[int(ev.sorte()*float64(len(w.Tipos)))]
	c := ev.mundo.Surgir(tipo, v.X, v.Y, o.ID, math.Round(w.Vida*o.escalaDoTime()))
	p := ev.pontoPara(o)
	c.Meta = &Ponto{X: p.X, Y: p.Y}
	o.Ajudantes = append(o.Ajudantes, c)
}

func (ev *Eventos) surgirLider(o *Ocorrencia) {
	v := ev.vaga(101, 106)
	nico := o.Pontos[len(o.Pontos)-1]
	espDef := CRIATURAS_EVENTO["espantalho"]
	o.Chefe = ev.mundo.Surgir("espantalho", v.X, v.Y, o.ID, ev.vidaDoChefe(o))
	o.Chefe.Meta = &Ponto{X: nico.X, Y: nico.Y}
	ev.Versao++
	if espDef.Falas != nil {
		ev.mundo.Dizer(o.Chefe, espDef.Falas.Inicio)
	}
}

func (ev *Eventos) passoDaInvasao(o *Ocorrencia, la []presenteEvento) {
	t := ev.mundo.Agora
	if o.Fase < 3 {
		if o.Fila > 0 && t >= o.NasceEm {
			o.Fila--
			k := o.N
			if k < 1 {
				k = 1
			} else if k > 8 {
				k = 8
			}
			o.NasceEm = t + int64(6000/k)
			ev.surgirInvasor(o)
		}
		if o.Fila == 0 && len(o.Ajudantes) == 0 {
			o.Ondas++
			o.NasceEm = t + 6000
			ev.mudarFase(o, o.Fase+1)
			if o.Fase < 3 {
				o.Fila = ev.tamanhoDaOnda(o)
			}
		}
	} else if o.Chefe == nil && t >= o.NasceEm {
		ev.surgirLider(o)
	}
	if t < ev.avisoEm {
		return
	}
	ev.avisoEm = t + 5000
	crias := ev.dela(o)
	for _, x := range la {
		if !x.i.Contado || x.p.RenasceEm != 0 || t-x.i.GolpeEm >= 10_000 || !ev.valida(x.p) {
			continue
		}
		defendendo := false
		for _, q := range o.Pontos {
			if q.Vida <= 0 || longeCheb(x.p.X, x.p.Y, q.X, q.Y) > defendeRaio {
				continue
			}
			for _, c := range crias {
				if longeCheb(c.X, c.Y, q.X, q.Y) <= defendeRaio {
					defendendo = true
					break
				}
			}
			if defendendo {
				break
			}
		}
		if defendendo {
			x.i.Objetivo[ev.modo(x.p)] += 0.4
			ev.marcar(o, x.i)
		}
	}
}

// ===== o que o mundo pergunta e conta =======================================

func (ev *Eventos) valida(p *Jogador) bool {
	if e := p.D.Plano; e != nil && e.Situacao == "rodando" {
		if e.Indice >= 0 && e.Indice < len(e.Plano.Passos) {
			a := e.Plano.Passos[e.Indice].Acao
			return a == "evento" || a == "seguir"
		}
		return false
	}
	if p.Foco != nil && p.Foco.Tipo == "atacar" && !p.Foco.Auto {
		return true
	}
	return ev.mundo.Agora-p.OrdemEm < 30_000
}

func (ev *Eventos) modo(p *Jogador) string {
	m := ev.mundo.Controle(p)
	if m == "m" || m == "" {
		return "r"
	}
	return m
}

func (ev *Eventos) marcar(o *Ocorrencia, i *InscritoEvento) {
	j := int(o.Decorrido / JANELA)
	if j != i.Janela {
		i.Janela = j
		i.Janelas++
	}
}

func (ev *Eventos) capanga(o *Ocorrencia, c *CriaturaViva) bool {
	return o.Modelo == ModeloInvasaoPrado && c != o.Chefe
}

// TetoDoGolpe limita o dano por golpe contra invasores comuns para dar vez a jogadores novos. O veterano entre
// novatos tem um teto maior, na proporção da vida que o nível dele pôs a mais nos invasores.
func (ev *Eventos) TetoDoGolpe(c *CriaturaViva, p *Jogador) float64 {
	o := ev.Vivas[c.Evento]
	if o != nil && ev.capanga(o, c) {
		return math.Ceil(c.VidaMax * TETO_DO_GOLPE * math.Max(1, ev.pesoNoTime(o, p)))
	}
	return math.Inf(1)
}

// AjustarGolpe aplica o teto do golpe.
func (ev *Eventos) AjustarGolpe(c *CriaturaViva, p *Jogador, dano float64) float64 {
	return math.Min(ev.TetoDoGolpe(c, p), dano)
}

// Forca devolve o multiplicador de ataque da criatura de evento contra o jogador.
func (ev *Eventos) Forca(c *CriaturaViva, p *Jogador) float64 {
	o := ev.Vivas[c.Evento]
	if o == nil {
		return 1
	}
	escala := escalaDeForca(MODELOS[o.Modelo], ev.mundo.Nivel(p, PericiaCombate))
	if ev.capanga(o, c) {
		return NIVEL_INVASOR * escala
	}
	if c.Tipo == "lobo_alfa" && o.Fase == 2 {
		if f := CRIATURAS_EVENTO[c.Tipo].Furia; f != nil {
			return f.Forca * escala
		}
	}
	return escala
}

// AoFerir contabiliza dano causado numa criatura de evento.
func (ev *Eventos) AoFerir(c *CriaturaViva, p *Jogador, dano float64) {
	o := ev.Vivas[c.Evento]
	if o == nil {
		return
	}
	i := o.Inscritos[p.D.ID]
	if i == nil || o.Estado != EstadoEventoAtiva {
		return
	}
	if !i.Contado {
		ev.contar(o, i, p)
	}
	if c == o.Chefe && c.Vida <= c.VidaMax*0.5 && c.Vida+dano > c.VidaMax*0.5 {
		ev.Versao++
	}
	i.GolpeEm = ev.mundo.Agora
	if !ev.valida(p) {
		return
	}
	m := ev.modo(p)
	i.Dano[m] += dano
	ev.marcar(o, i)
	if o.Modelo != ModeloInvasaoPrado {
		return
	}
	if c == o.Chefe {
		teto := TETO_DA_PARTE / float64(o.N)
		fez := c.Danos[p.D.ID] / c.VidaMax
		antes := fez - dano/c.VidaMax
		i.Objetivo[m] += PESO_DO_LIDER * (math.Min(teto, fez) - math.Min(teto, antes))
		o.DanoLider += dano / c.VidaMax
		return
	}
	s := o.Creditados[c.ID]
	if s == nil {
		s = map[int64]bool{}
		o.Creditados[c.ID] = s
	}
	// ao lado de veteranos o invasor tem mais vida; o mínimo de cada um segue o próprio nível
	parte := math.Min(1, ev.pesoNoTime(o, p))
	if !s[p.D.ID] && c.Danos[p.D.ID] >= c.VidaMax*CREDITO_MINIMO*parte {
		s[p.D.ID] = true
		i.Objetivo[m]++
	}
}

// AoSofrer contabiliza dano recebido de uma criatura de evento. Desconta a escala do nível: o veterano apanha
// mais, e sem o desconto a parte de quem luta ao lado dele encolheria.
func (ev *Eventos) AoSofrer(c *CriaturaViva, p *Jogador, dano float64) {
	o := ev.Vivas[c.Evento]
	if o == nil {
		return
	}
	i := o.Inscritos[p.D.ID]
	if i != nil && ev.mundo.Agora-i.GolpeEm < 10_000 && ev.valida(p) {
		i.Sofrido[ev.modo(p)] += dano / escalaDeForca(MODELOS[o.Modelo], ev.mundo.Nivel(p, PericiaCombate))
	}
}

// AoCair registra uma queda do jogador durante a luta na área do evento.
func (ev *Eventos) AoCair(p *Jogador) {
	for _, o := range ev.Vivas {
		i := o.Inscritos[p.D.ID]
		if o.Estado == EstadoEventoAtiva && i != nil && i.Contado && ev.dentro(o, p) {
			i.Mortes++
			i.Quedas++
		}
	}
}

// AoAbater remove uma criatura de evento e conclui a ocorrência se era o chefe.
func (ev *Eventos) AoAbater(c *CriaturaViva) {
	o := ev.Vivas[c.Evento]
	ev.mundo.Efeito(c.X, c.Y, map[string]any{"k": "morte", "i": c.ID, "t": c.Tipo})
	if def, ok := Ficha(c.Tipo); ok && def.Falas != nil {
		ev.mundo.Dizer(c, def.Falas.Queda)
	}
	lider := o != nil && o.Chefe == c
	ev.mundo.Remover(c)
	if o == nil {
		return
	}
	if lider {
		motivo := "O Prado está a salvo."
		if o.Modelo == ModeloLoboAlfa {
			motivo = "O Alfa caiu."
		}
		ev.terminar(o, EstadoEventoConcluida, motivo)
		return
	}
	filtrados := make([]*CriaturaViva, 0, len(o.Ajudantes))
	for _, a := range o.Ajudantes {
		if a != c {
			filtrados = append(filtrados, a)
		}
	}
	o.Ajudantes = filtrados
	delete(o.Creditados, c.ID)
	if o.Modelo == ModeloInvasaoPrado {
		o.Abatidos++
	}
}

// EscolherAlvo escolhe o próximo jogador inscrito para a criatura de evento.
func (ev *Eventos) EscolherAlvo(c *CriaturaViva) *Jogador {
	o := ev.Vivas[c.Evento]
	if o == nil || o.Estado != EstadoEventoAtiva {
		return nil
	}
	t := ev.mundo.Agora
	serve := func(p *Jogador) bool {
		return p != nil && p.RenasceEm == 0 && p.D.Vida > 0 && ev.mundo.Jogadores[p.D.ID] == p && ev.NaLuta(o.ID, p) && ev.dentro(o, p) && !ev.mundo.Mapa.Seguro(p.X, p.Y)
	}
	if ev.capanga(o, c) {
		if serve(c.Alvo) && longeCheb(c.X, c.Y, c.Alvo.X, c.Alvo.Y) <= 6 {
			return c.Alvo
		}
		return nil
	}
	alcance := math.MaxInt
	if o.Modelo == ModeloInvasaoPrado {
		alcance = 8
	}
	if serve(c.Alvo) && longeCheb(c.X, c.Y, c.Alvo.X, c.Alvo.Y) <= alcance && (c != o.Chefe || t < c.TrocaEm) {
		return c.Alvo
	}
	gente := []*Jogador{}
	for _, x := range ev.presentes(o) {
		if serve(x.p) && longeCheb(c.X, c.Y, x.p.X, x.p.Y) <= alcance {
			gente = append(gente, x.p)
		}
	}
	if len(gente) == 0 {
		return nil
	}
	if c == o.Chefe {
		if def, ok := Ficha(c.Tipo); ok {
			c.TrocaEm = t + int64(def.Troca)
		}
		outros := []*Jogador{}
		for _, p := range gente {
			if p != c.Alvo {
				outros = append(outros, p)
			}
		}
		if len(outros) > 0 {
			return outros[int(ev.sorte()*float64(len(outros)))]
		}
	}
	melhor := gente[0]
	md := longeCheb(c.X, c.Y, melhor.X, melhor.Y)
	for _, p := range gente[1:] {
		if d := longeCheb(c.X, c.Y, p.X, p.Y); d < md {
			melhor, md = p, d
		}
	}
	return melhor
}

// GolpearMeta aplica o golpe de uma criatura da Invasão do Prado ao mourão ou ao Seu Nico.
func (ev *Eventos) GolpearMeta(c *CriaturaViva) {
	o := ev.Vivas[c.Evento]
	if o == nil || o.Modelo != ModeloInvasaoPrado || o.Estado != EstadoEventoAtiva || c.Meta == nil {
		return
	}
	idx := -1
	for i := range o.Pontos {
		if o.Pontos[i].X == c.Meta.X && o.Pontos[i].Y == c.Meta.Y {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	q := &o.Pontos[idx]
	if q.Vida <= 0 {
		novo := ev.pontoPara(o)
		c.Meta = &Ponto{X: novo.X, Y: novo.Y}
		c.Rota = nil
		return
	}
	dano := 1
	if c == o.Chefe {
		dano = 3
	}
	q.Vida -= dano
	if q.Vida < 0 {
		q.Vida = 0
	}
	ev.Versao++
	ev.mundo.Efeito(q.X, q.Y, map[string]any{"k": "ponto", "x": q.X, "y": q.Y})
	if q.Vida > 0 {
		return
	}
	if q.Pessoa {
		ev.terminar(o, EstadoEventoFracassada, "O Seu Nico precisou fugir.")
	} else {
		ev.avisar(o, q.Nome+" caiu!", "luta")
	}
}

// AlvoPara escolhe o alvo para um plano no passo `evento`.
func (ev *Eventos) AlvoPara(p *Jogador, id string) *CriaturaViva {
	o := ev.Vivas[id]
	if o == nil || o.Estado != EstadoEventoAtiva || !ev.Luta(id, p) || !ev.dentro(o, p) {
		return nil
	}
	lista := []*CriaturaViva{}
	for _, c := range ev.dela(o) {
		if p.Evitar[c.ID] < ev.mundo.Agora {
			lista = append(lista, c)
		}
	}
	perto := lista
	if o.Modelo == ModeloLoboAlfa {
		perto = []*CriaturaViva{}
		for _, c := range lista {
			if c != o.Chefe && longeCheb(c.X, c.Y, p.X, p.Y) <= 2 {
				perto = append(perto, c)
			}
		}
		if len(perto) == 0 {
			return o.Chefe
		}
	}
	if len(perto) == 0 {
		return nil
	}
	focos := map[string]int{}
	for _, x := range ev.presentes(o) {
		if x.p != p && x.p.Foco != nil {
			focos[x.p.Foco.ID]++
		}
	}
	nota := func(c *CriaturaViva) int {
		sc := longeCheb(c.X, c.Y, p.X, p.Y)
		if c != o.Chefe {
			sc += focos[c.ID] * 3
		}
		if c.Meta != nil && longeCheb(c.X, c.Y, c.Meta.X, c.Meta.Y) <= 2 {
			sc -= 4
		}
		return sc
	}
	melhor := perto[0]
	mn := nota(melhor)
	for _, c := range perto[1:] {
		if n := nota(c); n < mn {
			melhor, mn = c, n
		}
	}
	return melhor
}

// PostoPara devolve onde o jogador deve ficar aguardando ou defendendo na área do evento.
func (ev *Eventos) PostoPara(p *Jogador, id string) (x, y, dist int) {
	o := ev.Vivas[id]
	m := MODELOS[o.Modelo]
	if o.Modelo == ModeloLoboAlfa {
		return m.X, m.Y, 5
	}
	var melhor *PontoEvento
	mr := 2.0
	for i := range o.Pontos {
		q := &o.Pontos[i]
		if q.Vida <= 0 {
			continue
		}
		r := float64(q.Vida) / float64(q.Max)
		if r < mr {
			melhor, mr = q, r
		}
	}
	if melhor != nil {
		return melhor.X, melhor.Y, 3
	}
	return m.X, m.Y, 3
}

// ===== fim ==================================================================

type parteCalculada struct {
	parte float64
	modos PorModo
}

func (ev *Eventos) partes(o *Ocorrencia) map[int64]parteCalculada {
	l := []*InscritoEvento{}
	contribuintes := 0
	for _, i := range o.Inscritos {
		if i.Contado {
			l = append(l, i)
			contrib := false
			if o.Modelo == ModeloLoboAlfa {
				contrib = somaPorModo(i.Dano) > 0 || somaPorModo(i.Sofrido) > 0
			} else {
				contrib = somaPorModo(i.Objetivo) > 0
			}
			if contrib {
				contribuintes++
			}
		}
	}
	n := float64(contribuintes)
	if n < 1 {
		n = 1
	}
	D, S, sumObj := 0.0, 0.0, 0.0
	for _, i := range l {
		D += somaPorModo(i.Dano)
		S += somaPorModo(i.Sofrido)
		sumObj += somaPorModo(i.Objetivo)
	}
	T := math.Max(float64(o.Abatidos)+PESO_DO_LIDER*math.Min(1, o.DanoLider), sumObj)
	peso := 1.0
	if S > 0 {
		peso = 0.8
	}
	r := make(map[int64]parteCalculada, len(l))
	for _, i := range l {
		modos := novoPorModo()
		if i.Saiu {
			r[i.Conta] = parteCalculada{parte: 0, modos: modos}
			continue
		}
		for _, k := range []string{"h", "r", "a"} {
			if o.Modelo == ModeloLoboAlfa {
				val := 0.0
				if D > 0 {
					val += peso * i.Dano[k] / D
				}
				if S > 0 {
					val += 0.2 * i.Sofrido[k] / S
				}
				modos[k] = val * n
			} else if T > 0 {
				modos[k] = (i.Objetivo[k] / T) * n
			}
		}
		r[i.Conta] = parteCalculada{parte: ParteLimitada(somaPorModo(modos)), modos: modos}
	}
	return r
}

func (ev *Eventos) cancelar(o *Ocorrencia, motivo string) {
	linhas := []func() error{}
	inscritos := 0
	for _, i := range o.Inscritos {
		if !i.Saiu {
			inscritos++
		}
		if !i.Saiu || i.Quedas > 0 { // quem caiu e saiu também precisa achar a queda
			linhas = append(linhas, ev.linhaSemLuta(o, i))
		}
	}
	if inscritos > 0 {
		motivo += fmt.Sprintf(" Inscritos: %d.", inscritos)
	}
	ev.avisar(o, fmt.Sprintf("%s foi cancelado. %s", MODELOS[o.Modelo].Nome, motivo), "evento_cancelado")
	ev.encerrar(o, EstadoEventoCancelada, motivo, linhas, map[int64]ResultadoEvento{}, nil)
}

// linhaSemLuta guarda no histórico quem se inscreveu e não chegou ao fim da luta. Não vale ponto, prêmio nem
// conquista: serve para a pessoa saber o que houve.
func (ev *Eventos) linhaSemLuta(o *Ocorrencia, i *InscritoEvento) func() error {
	l := LinhaParticipacao{Ocorrencia: o.ID, Conta: i.Conta, Nivel: i.Nivel, Modo: "misto", Modos: "{}", Mortes: i.Quedas}
	if p := ev.mundo.Jogadores[i.Conta]; p != nil {
		l.Modo = ev.modo(p)
	}
	return func() error {
		existe, err := ev.banco.ExisteConta(l.Conta)
		if err != nil || !existe { // conta apagada depois da inscrição: não pode travar o fechamento
			return err
		}
		return ev.banco.RegistrarParticipacao(l)
	}
}

func (ev *Eventos) terminar(o *Ocorrencia, estado EstadoEvento, motivo string) {
	m := MODELOS[o.Modelo]
	t := ev.mundo.Agora
	venceu := estado == EstadoEventoConcluida
	fracao := 0.0
	if venceu {
		fracao = 1
	} else if o.Modelo == ModeloInvasaoPrado {
		fracao = 0.5 * float64(o.Ondas) / 3
	}
	partes := ev.partes(o)
	total := math.Max(1, math.Ceil(float64(o.Decorrido)/float64(JANELA)))
	dia := InicioDoDia(t)
	resultados := map[int64]ResultadoEvento{}
	resultadosTx := map[int64]ResultadoEvento{}
	linhas := []func() error{}

	contasOrd := make([]int64, 0, len(o.Inscritos))
	for conta := range o.Inscritos {
		contasOrd = append(contasOrd, conta)
	}
	sort.Slice(contasOrd, func(a, b int) bool { return contasOrd[a] < contasOrd[b] })

	for _, contaID := range contasOrd {
		i := o.Inscritos[contaID]
		if !i.Contado {
			if i.Quedas > 0 { // caiu, a luta recomeçou e outros a terminaram
				linhas = append(linhas, ev.linhaSemLuta(o, i))
			}
			continue
		}
		pc := partes[i.Conta]
		elegivel := !i.Saiu && pc.parte >= MINIMO_DA_PARTE && float64(i.Janelas) >= MINIMO_DE_JANELAS*total
		desempenho := math.Min(1, pc.parte) - 0.25*float64(i.Mortes)
		if desempenho < 0 {
			desempenho = 0
		}
		modosFloat := map[string]float64{"h": pc.modos["h"], "r": pc.modos["r"], "a": pc.modos["a"]}
		modo := ModoDe(modosFloat)
		maior := "h"
		if pc.modos["r"] > pc.modos[maior] {
			maior = "r"
		}
		if pc.modos["a"] > pc.modos[maior] {
			maior = "a"
		}
		pontos := 0
		if elegivel && fracao > 0 {
			pontos = PontosDe(m.Categoria, desempenho, fracao)
		}
		motBase := motivo
		if !elegivel {
			if i.Saiu {
				motBase = motivo + " Você saiu antes do fim do evento."
			} else {
				motBase = motivo + " Sua participação ficou abaixo do mínimo para prêmio e pontos."
			}
		}
		resBase := ResultadoEvento{
			ID: o.ID, Modelo: m.ID, Nome: m.Nome, Estado: estado, Elegivel: elegivel,
			Parte: pc.parte, Pontos: pontos, Modo: modo, Mortes: i.Quedas, Motivo: motBase,
		}
		resultados[i.Conta] = resBase
		ins := *i
		elInt := 0
		if elegivel {
			elInt = 1
		}
		modosRaw, _ := json.Marshal(pc.modos)
		var prBaseSorteado *PremioEvento
		linhas = append(linhas, func() error {
			res := resBase
			var premio *PremioEvento
			if elegivel && fracao > 0 {
				vitoriasHoje, errVit := ev.banco.VitoriasDesde(ins.Conta, string(m.ID), dia)
				if errVit != nil {
					return errVit
				}
				if vitoriasHoje < VITORIAS_INTEIRAS {
					if prBaseSorteado == nil {
						pr := SortearPremio(m, DadosSorteioPremio{
							Nivel:        ins.Nivel,
							VitoriasHoje: vitoriasHoje,
							Parte:        fracao,
							Modo:         maior,
						}, ev.sorte)
						prBaseSorteado = &pr
					}
					pr := *prBaseSorteado
					if venceu && ev.mundo.Folego && !ev.mundo.Moradores[ins.Conta] {
						cheia, errCheia := ev.mundo.temVitoriaCheiaComErro(ins.Conta)
						if errCheia != nil {
							return errCheia
						}
						if cheia {
							pr.encher(m.ID, ins.Nivel)
						}
					}
					premio = &pr
				} else {
					res.Motivo = motivo + fmt.Sprintf(" Os %d prêmios de %s de hoje já foram. Eles voltam às 3 h de Brasília.", VITORIAS_INTEIRAS, m.Nome)
				}
			}
			if err := ev.banco.RegistrarParticipacao(LinhaParticipacao{
				Ocorrencia: o.ID, Conta: ins.Conta, Nivel: ins.Nivel, Contribuicao: pc.parte,
				Desempenho: desempenho, Modo: string(modo), Modos: string(modosRaw),
				Mortes: ins.Quedas, Elegivel: elInt, Pontos: pontos,
			}); err != nil {
				return err
			}
			if premio != nil {
				criada, err := ev.mundo.Premios.CriarContando(o.ID, ins.Conta, *premio)
				if err != nil {
					return err
				}
				if criada && premio.Cheia {
					if err := ev.mundo.consumirVitoriaCheiaNaTx(ins.Conta); err != nil {
						return err
					}
				}
				res.Premio = premio
			}
			if pontos > 0 {
				if err := ev.darMetas(o.Semana, ins.Conta, maior); err != nil {
					return err
				}
			}
			resultadosTx[ins.Conta] = res
			return nil
		})
	}
	ev.encerrar(o, estado, motivo, linhas, resultados, resultadosTx)
}

func (ev *Eventos) darMetas(semana int, conta int64, modo string) error {
	c := conta
	linhas, err := ev.banco.ParticipacoesDaSemana(semana, &c)
	if err != nil {
		return err
	}
	tem := SomarPontos(linhas)
	for _, mt := range METAS {
		if tem >= mt.Pontos {
			itens := map[string]int{}
			for k, v := range mt.Premio.Itens {
				itens[k] = v
			}
			if err := ev.mundo.Premios.Criar(fmt.Sprintf("semana:%d:%d", semana, mt.Pontos), conta, PremioEvento{
				Nome:       fmt.Sprintf("Meta da semana, %d pontos de eco", mt.Pontos),
				XP:         0,
				Modo:       modo,
				Ouro:       mt.Premio.Ouro,
				Fragmentos: mt.Premio.Fragmentos,
				Itens:      itens,
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

func (ev *Eventos) encerrar(o *Ocorrencia, estado EstadoEvento, motivo string, linhas []func() error, resultados, resultadosTx map[int64]ResultadoEvento) {
	ev.limpar(o)
	delete(ev.Vivas, o.ID)
	o.Estado = estado
	fim := ev.mundo.Agora
	o.Fim = &fim
	o.Motivo = motivo
	ev.Versao++
	ev.recentes[o.ID] = resultados
	ev.ordemRec = append(ev.ordemRec, o.ID)
	if len(ev.ordemRec) > maxRecentesHist {
		delete(ev.recentes, ev.ordemRec[0])
		ev.ordemRec = ev.ordemRec[1:]
	}
	contasCheias := []int64{}
	if estado == EstadoEventoConcluida && ev.mundo.Folego {
		for conta, r := range resultados {
			if r.Elegivel && !ev.mundo.Moradores[conta] {
				contasCheias = append(contasCheias, conta)
			}
		}
		sort.Slice(contasCheias, func(a, b int) bool { return contasCheias[a] < contasCheias[b] })
	}
	f := &fechamentoEvento{
		o:      o,
		contas: contasCheias,
		gravar: func() error {
			for k := range resultadosTx {
				delete(resultadosTx, k)
			}
			if err := ev.gravar(o); err != nil {
				return err
			}
			for _, g := range linhas {
				if err := g(); err != nil {
					return err
				}
			}
			return nil
		},
		depois: func() {
			for conta, r := range resultadosTx {
				resultados[conta] = r
			}
			for conta, r := range resultados {
				ev.mundo.Premios.Avisar(conta)
				if p := ev.mundo.Jogadores[conta]; p != nil {
					resTxt := "derrota"
					if r.Estado == EstadoEventoConcluida {
						resTxt = "vitória"
					}
					extra := ""
					if r.Elegivel {
						extra = fmt.Sprintf(" Contribuição de %d%% da parte justa. +%d pontos de eco.", jsRound(r.Parte*100), r.Pontos)
						if r.Premio != nil {
							if f := ev.mundo.folego(p); r.Premio.Cheia && f != nil {
								extra += " Vitória cheia: " + vitoriasRestantes(f) + "."
							}
							// a lista e o estado da entrega saem só no aviso "premio"
							extra += " O prêmio vem em seguida."
						}
					}
					ev.mundo.Evento(p, "evento_fim", fmt.Sprintf("%s: %s. %s%s", r.Nome, resTxt, r.Motivo, extra))
				}
				for _, g := range ev.aoTerminar {
					g(conta, r)
				}
			}
		},
	}
	ev.fechando = append(ev.fechando, f)
	ev.fechar(f)
}

func (ev *Eventos) fechar(f *fechamentoEvento) {
	if err := ev.mundo.Atomico(f.contas, f.gravar); err != nil {
		ev.mundo.Falhas++
		fmt.Fprintf(os.Stderr, "Não foi possível gravar o fim de %s; nova tentativa em seguida: %v\n", f.o.ID, err)
		return
	}
	for i, x := range ev.fechando {
		if x == f {
			ev.fechando = append(ev.fechando[:i], ev.fechando[i+1:]...)
			break
		}
	}
	f.depois()
}

// ===== leitura ==============================================================

// Vista prepara os eventos atuais para exibição em clientes.
func (ev *Eventos) Vista() []VistaOcorrencia {
	out := []VistaOcorrencia{}
	for _, id := range IDS_MODELOS {
		o := ev.Atual(id)
		if o == nil {
			continue
		}
		ins := 0
		for _, i := range o.Inscritos {
			if !i.Saiu {
				ins++
			}
		}
		var comeca, ate *int64
		if o.ReunirEm != 0 {
			v := o.ReunirEm
			comeca = &v
		}
		if o.Estado == EstadoEventoAtiva {
			v := ev.mundo.Agora + MODELOS[o.Modelo].Limite - o.Decorrido
			ate = &v
		}
		var chefe *string
		if o.Chefe != nil {
			v := o.Chefe.ID
			chefe = &v
		}
		pontos := make([]VistaPontoEvento, len(o.Pontos))
		for i, p := range o.Pontos {
			pontos[i] = VistaPontoEvento{Nome: p.Nome, X: p.X, Y: p.Y, V: p.Vida, M: p.Max, Pessoa: p.Pessoa}
		}
		out = append(out, VistaOcorrencia{
			ID: o.ID, Modelo: o.Modelo, Estado: o.Estado, Inicio: o.Inicio, Fase: o.Fase,
			Inscritos: ins, Lutando: o.N, Fechada: ev.fechada(o), Comeca: comeca, Ate: ate, Chefe: chefe, Pontos: pontos,
		})
	}
	return out
}

// Marcados devolve os ids de ocorrências em que a conta está inscrita.
func (ev *Eventos) Marcados(conta int64) []string {
	out := []string{}
	for _, o := range ev.Vivas {
		if ev.Inscrito(o.ID, conta) {
			out = append(out, o.ID)
		}
	}
	sort.Strings(out)
	return out
}

// Semana devolve a semana atual de pontos de eco.
func (ev *Eventos) Semana() int { return SemanaDe(ev.mundo.Agora) }

// Ranking devolve o ranking semanal filtrado, excluindo moradores do servidor.
func (ev *Eventos) Ranking(f FiltroEco, semana *int) []Colocado {
	s := ev.Semana()
	if semana != nil {
		s = *semana
	}
	linhas, err := ev.banco.ParticipacoesDaSemana(s, nil)
	if err != nil {
		return []Colocado{}
	}
	return filtrarRankingEventos(linhas, f, ev.mundo.Moradores)
}

// RankingSemTrava devolve o ranking semanal usando o pool somente leitura (sem exigir m.mu durante o I/O).
func (ev *Eventos) RankingSemTrava(semana int, moradores map[int64]bool, f FiltroEco) []Colocado {
	linhas, err := ev.banco.ParticipacoesDaSemanaRapido(semana, nil)
	if err != nil {
		return []Colocado{}
	}
	return filtrarRankingEventos(linhas, f, moradores)
}

func filtrarRankingEventos(linhas []LinhaParticipacao, f FiltroEco, moradores map[int64]bool) []Colocado {
	todos := ClassificarEco(linhas, f)
	out := make([]Colocado, 0, len(todos))
	for _, c := range todos {
		if !moradores[c.Conta] {
			out = append(out, c)
		}
	}
	return out
}

// SnapshotPessoalEventos guarda os dados em memória de um jogador para montar PessoalEventos fora de m.mu.
type SnapshotPessoalEventos struct {
	Conta        int64
	Semana       int
	Agora        int64
	Fragmentos   int
	Titulos      []string
	Trocas       []TrocaPessoalEventos
	TemPendencia bool
}

// CapturarPessoal extrai o estado em memória necessário para consultar resultados de eventos fora de m.mu.
func (ev *Eventos) CapturarPessoal(p *Jogador) SnapshotPessoalEventos {
	trocas := make([]TrocaPessoalEventos, 0, len(OrdemTrocas))
	for _, tid := range OrdemTrocas {
		t := TROCAS[tid]
		trocas = append(trocas, TrocaPessoalEventos{
			ID: tid, Nome: t.Nome, Fragmentos: t.Fragmentos, Ouro: t.Ouro, Itens: t.Itens, Trava: ev.mundo.Premios.Trava(p, tid),
		})
	}
	titulos := []string{}
	if len(p.D.Titulos) > 0 {
		titulos = append(titulos, p.D.Titulos...)
	}
	return SnapshotPessoalEventos{
		Conta:        p.D.ID,
		Semana:       ev.Semana(),
		Agora:        ev.mundo.Agora,
		Fragmentos:   p.D.Fragmentos,
		Titulos:      titulos,
		Trocas:       trocas,
		TemPendencia: ev.mundo.Premios.TemPendencia(p.D.ID),
	}
}

// PessoalSemTrava monta a visão pessoal de eventos usando o pool somente leitura (fora de m.mu).
func (ev *Eventos) PessoalSemTrava(snap SnapshotPessoalEventos) PessoalEventos {
	id := snap.Conta
	minhas, _ := ev.banco.ParticipacoesDaSemanaRapido(snap.Semana, &id)
	ultimas, _ := ev.banco.UltimasParticipacoesRapido(id, 8)
	motivos, _ := ev.banco.MotivosDosEventosRapido(id, 8)
	caixa := []CaixaItem{}
	if snap.TemPendencia {
		caixa = ev.mundo.Premios.CaixaSemTrava(id)
	}
	return montarPessoalEventos(snap, minhas, ultimas, motivos, caixa, ev.banco.RecompensaRapido)
}

// Pessoal monta a visão pessoal de semana, fragmentos, caixa, trocas e últimos eventos.
func (ev *Eventos) Pessoal(p *Jogador) PessoalEventos {
	snap := ev.CapturarPessoal(p)
	id := snap.Conta
	minhas, _ := ev.banco.ParticipacoesDaSemana(snap.Semana, &id)
	ultimas, _ := ev.banco.UltimasParticipacoes(id, 8)
	motivos, _ := ev.banco.MotivosDosEventos(id, 8)
	return montarPessoalEventos(snap, minhas, ultimas, motivos, ev.mundo.Premios.Caixa(id), ev.banco.Recompensa)
}

func montarPessoalEventos(
	snap SnapshotPessoalEventos,
	minhas []LinhaParticipacao,
	ultimas []LinhaParticipacao,
	motivos map[string]string,
	caixa []CaixaItem,
	lerRecompensa func(origem string, conta int64) (*LinhaRecompensa, bool),
) PessoalEventos {
	pontos := SomarPontos(minhas)
	metas := make([]MetaPessoalEventos, len(METAS))
	for i, mt := range METAS {
		metas[i] = MetaPessoalEventos{Pontos: mt.Pontos, Premio: DescreverPremio(mt.Premio), Feita: pontos >= mt.Pontos}
	}
	res := make([]ResultadoPessoalEventos, 0, len(ultimas))
	for _, l := range ultimas {
		nome := l.Modelo
		if m, ok := MODELOS[ModeloId(l.Modelo)]; ok {
			nome = m.Nome
		} else if q := masmorraDe(l.Modelo); q != nil {
			nome = q.Nome
		}
		premioTxt := ""
		if rec, ok := lerRecompensa(l.Ocorrencia, snap.Conta); ok {
			var pr PremioEvento
			if json.Unmarshal([]byte(rec.Premio), &pr) == nil {
				premioTxt = DescreverPremio(pr)
			}
		}
		modoTxt, ok := MODOS_ECO[ModoEco(l.Modo)]
		if !ok {
			modoTxt = l.Modo
		}
		res = append(res, ResultadoPessoalEventos{
			ID: l.Ocorrencia, Nome: nome, Em: l.Inicio, Estado: l.Estado, Elegivel: l.Elegivel != 0,
			Contribuicao: jsRound(l.Contribuicao * 100), Pontos: l.Pontos, Modo: modoTxt, Mortes: l.Mortes, Premio: premioTxt,
			Motivo: motivos[l.Ocorrencia],
		})
	}
	return PessoalEventos{
		Semana:     SemanaPessoalEventos{Pontos: pontos, Termina: InicioDaSemana(snap.Semana + 1), Metas: metas},
		Fragmentos: snap.Fragmentos,
		Titulos:    snap.Titulos,
		Caixa:      caixa,
		Trocas:     snap.Trocas,
		Resultados: res,
	}
}

// CatalogoEventos devolve os modelos públicos de evento sem os números internos de equilíbrio.
func CatalogoEventos() map[ModeloId]CatalogoModelo {
	out := make(map[ModeloId]CatalogoModelo, len(MODELOS))
	for _, id := range IDS_MODELOS {
		m := MODELOS[id]
		out[id] = CatalogoModelo{
			Nome: m.Nome, Categoria: m.Categoria, Lugar: m.Lugar, Resumo: m.Resumo,
			X: m.X, Y: m.Y, Raio: m.Raio, Minimo: m.Minimo, Recomendado: m.Recomendado,
			Limite: m.Limite, Fases: m.Fases, Pontos: m.Pontos, Premio: m.Premio,
		}
	}
	return out
}
