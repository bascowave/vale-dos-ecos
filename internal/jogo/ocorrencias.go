// Eventos em dados: o que são, onde e quando acontecem, quanto exigem e quanto pagam. O motor fica em eventos.go.
// As criaturas daqui ficam fora de CRIATURAS de propósito: assim não viram contrato, caça comum, saque nem ranking de abates.
package jogo

// ModeloId identifica um modelo de evento.
type ModeloId string

const (
	ModeloLoboAlfa     ModeloId = "lobo_alfa"
	ModeloInvasaoPrado ModeloId = "invasao_prado"
)

// Categoria classifica o evento para a contagem de pontos da semana.
type Categoria string

const (
	CategoriaMinichefe Categoria = "minichefe"
	CategoriaEvento    Categoria = "evento"
)

// CRIATURAS_EVENTO fica fora de CRIATURAS para não virar contrato, caça comum ou ranking.
var CRIATURAS_EVENTO = map[string]Criatura{
	"lobo_alfa": {
		Nome: "Lobo Alfa", Nivel: 11, Vida: 2900, Ataque: 8, Defesa: 4, XP: 0, Passo: 300, Agressivo: false, Ouro: [2]int{0, 0}, Renasce: 0, Saque: []Saque{},
		Pancada: &Pancada{Cada: 7500, Aviso: 1300, Raio: 1, Forca: 2, Onde: "alvo"},
		Furia:   &Furia{Apos: 0, Forca: 1.4},
		Troca:   8000,
		Falas:   &Falas{Inicio: "Rrrrr...", Ajuda: []string{"Auuuuuuu!"}, Furia: "GRRRAAAU!", Queda: "Auuu..."},
	},
	"espantalho": {
		Nome: "Espantalho Oco", Nivel: 8, Vida: 900, Ataque: 9, Defesa: 2, XP: 0, Passo: 420, Agressivo: false, Ouro: [2]int{0, 0}, Renasce: 0, Saque: []Saque{},
		Pancada: &Pancada{Cada: 8000, Aviso: 1400, Raio: 1, Forca: 1.9, Onde: "alvo"},
		Furia:   &Furia{Apos: 0, Forca: 1},
		Troca:   8000,
		Falas:   &Falas{Inicio: "Quem plantou, plantou. Agora eu colho.", Ajuda: []string{}, Furia: "", Queda: "Só... palha..."},
	},
}

// Ficha devolve a definição de qualquer criatura do vale, comum ou de evento.
func Ficha(tipo string) (Criatura, bool) {
	if c, ok := CRIATURAS[tipo]; ok {
		return c, true
	}
	if c, ok := CRIATURAS_EVENTO[tipo]; ok {
		return c, true
	}
	if c, ok := CRIATURAS_DESAFIO[tipo]; ok {
		return c, true
	}
	c, ok := CRIATURAS_COVIL[tipo]
	return c, ok
}

// ItemRaro é um item sorteado com baixa chance em vitórias inteiras.
type ItemRaro struct {
	Item   string  `json:"item"`
	Chance float64 `json:"chance"`
}

// TabelaPremio define faixas [mínimo, máximo] sorteadas para cada participante.
type TabelaPremio struct {
	XP         int               `json:"xp"`
	Ouro       [2]int            `json:"ouro"`
	Fragmentos int               `json:"fragmentos"`
	Itens      map[string][2]int `json:"itens"`
	Raros      []ItemRaro        `json:"raros"`
}

// FaseModelo descreve uma fase visível do evento.
type FaseModelo struct {
	Nome     string `json:"nome"`
	Objetivo string `json:"objetivo"`
}

// Modelo define um evento do vale.
type Modelo struct {
	ID          ModeloId     `json:"id"`
	Nome        string       `json:"nome"`
	Categoria   Categoria    `json:"categoria"`
	Lugar       string       `json:"lugar"`
	Resumo      string       `json:"resumo"`
	X           int          `json:"x"`
	Y           int          `json:"y"`
	Raio        int          `json:"raio"`
	Minimo      int          `json:"minimo"`
	Recomendado [2]int       `json:"recomendado"`
	Anuncio     int64        `json:"anuncio"`
	Limite      int64        `json:"limite"`
	Reunir      int64        `json:"reunir"` // da primeira pessoa na área até a luta começar
	Fases       []FaseModelo `json:"fases"`
	Pontos      int          `json:"pontos"`
	Premio      TabelaPremio `json:"premio"`
}

// GetNome permite usar Resolver(MODELOS, ...).
func (m Modelo) GetNome() string { return m.Nome }

const minEventoMs int64 = 60_000

// MODELOS reúne os eventos disponíveis.
var MODELOS = map[ModeloId]Modelo{
	ModeloLoboAlfa: {
		ID: ModeloLoboAlfa, Nome: "Lobo Alfa", Categoria: CategoriaMinichefe, Lugar: "bosque",
		Resumo: "O chefe da matilha do Bosque Antigo. Investe, chama os lobos e se enfurece no fim.",
		X: 29, Y: 60, Raio: 9, Minimo: 7, Recomendado: [2]int{9, 12}, Anuncio: 3 * minEventoMs, Limite: 10 * minEventoMs,
		Reunir: 30_000, // a pé, o lugar mais longe do vale fica a uns 26 s dali
		Fases: []FaseModelo{
			{Nome: "A caçada", Objetivo: "Derrote o Lobo Alfa. Saia do chão marcado antes da investida."},
			{Nome: "O uivo", Objetivo: "Os lobos vieram ajudar. Derrube-os ou siga no Alfa."},
			{Nome: "Fúria", Objetivo: "O Alfa bate mais forte. Termine a luta."},
		},
		Pontos: 20,
		Premio: TabelaPremio{
			XP: 2000, Ouro: [2]int{100, 140}, Fragmentos: 1,
			Itens: map[string][2]int{"couro": {12, 16}, "presa": {6, 10}},
			Raros: []ItemRaro{{Item: "pocao_vida", Chance: 0.15}, {Item: "machado_ferro", Chance: 0.04}},
		},
	},
	ModeloInvasaoPrado: {
		ID: ModeloInvasaoPrado, Nome: "Invasão do Prado", Categoria: CategoriaEvento, Lugar: "prado",
		Resumo: "Três ondas contra os mourões do Prado e, no fim, quem as mandou. Defender o ponto vale tanto quanto derrubar.",
		X: 101, Y: 95, Raio: 13, Minimo: 3, Recomendado: [2]int{3, 8}, Anuncio: 15 * minEventoMs, Limite: 10 * minEventoMs,
		Reunir: 10_000,
		Fases: []FaseModelo{
			{Nome: "Primeira onda", Objetivo: "Defenda os três mourões."},
			{Nome: "Segunda onda", Objetivo: "Defenda os mourões. Vêm gosmas e lobos."},
			{Nome: "Terceira onda", Objetivo: "Última onda: não deixe chegarem ao Seu Nico."},
			{Nome: "O Espantalho Oco", Objetivo: "Derrote o Espantalho Oco antes que ele alcance o Seu Nico."},
		},
		Pontos: 50,
		Premio: TabelaPremio{
			XP: 1800, Ouro: [2]int{40, 60}, Fragmentos: 1,
			Itens: map[string][2]int{"couro": {6, 10}, "gosma": {6, 10}, "lambari_assado": {3, 5}},
			Raros: []ItemRaro{{Item: "pocao_vida", Chance: 0.1}},
		},
	},
}

// IDS_MODELOS é a lista ordenada de ids dos modelos de evento.
var IDS_MODELOS = []ModeloId{ModeloLoboAlfa, ModeloInvasaoPrado}

// ModelosPorString facilita usar Resolver com mapas string.
var ModelosPorString = func() map[string]Modelo {
	m := make(map[string]Modelo, len(MODELOS))
	for k, v := range MODELOS {
		m[string(k)] = v
	}
	return m
}()

// OndaDef define uma onda da Invasão do Prado.
type OndaDef struct {
	Base      int
	PorPessoa int
	Tipos     []string
	Vida      float64
}

const (
	VIDA_POR_EXTRA       = 2750.0
	ESCALA_MAXIMA        = 5
	VOLTA_DO_ALFA_MIN    = 45 * minEventoMs
	VOLTA_DO_ALFA_MAX    = 75 * minEventoMs
	FOLGA_DO_ALFA        = 15 * minEventoMs
	VIDA_DO_MOURAO       = 40
	VIDA_DO_MORADOR      = 30
	VIDA_POR_LIDER_EXTRA = 800.0
	NIVEL_INVASOR        = 0.75
	TETO_DO_GOLPE        = 0.25
	CREDITO_MINIMO       = 0.1
	PESO_DO_LIDER        = 6.0
	SEM_NINGUEM          = 5 * minEventoMs
	ABANDONO             = 30_000
	FORA_DO_AR           = 10 * minEventoMs
	GRACA                = 60_000
	JANELA               = 20_000
	MINIMO_DA_PARTE      = 0.25
	MINIMO_DE_JANELAS    = 0.4
	TETO_DA_PARTE        = 1.5
)

var (
	LOBOS_DO_UIVO    = []int{1, 2, 3, 4, 5}
	FASE_DO_ALFA     = []float64{1, 0.6, 0.3}
	HORAS_DA_INVASAO = []int{16, 22}
	ONDAS            = []OndaDef{
		{Base: 2, PorPessoa: 5, Tipos: []string{"rato", "rato", "gosma"}, Vida: 80},
		{Base: 3, PorPessoa: 6, Tipos: []string{"gosma", "lobo"}, Vida: 100},
		{Base: 3, PorPessoa: 8, Tipos: []string{"gosma", "lobo", "lobo"}, Vida: 110},
	}
)

// TrocaEco representa uma troca de fragmentos de eco com a mercadora.
type TrocaEco struct {
	Nome       string         `json:"nome"`
	Fragmentos int            `json:"fragmentos"`
	Ouro       int64          `json:"ouro"`
	Itens      map[string]int `json:"itens"`
	Item       string         `json:"item,omitempty"`
	Titulo     string         `json:"titulo,omitempty"`
}

// GetNome permite usar Resolver(TROCAS, ...).
func (t TrocaEco) GetNome() string { return t.Nome }

// TROCAS lista as recompensas resgatáveis com fragmentos de eco.
var TROCAS = map[string]TrocaEco{
	"machado_ferro": {Nome: "Machado de ferro", Fragmentos: 5, Ouro: 60, Itens: map[string]int{"barra_ferro": 1, "madeira_carvalho": 2}, Item: "machado_ferro"},
	"titulo_voz":    {Nome: "Título “Voz do Vale”", Fragmentos: 8, Ouro: 0, Itens: map[string]int{}, Titulo: "Voz do Vale"},
}

// OrdemTrocas mantém ordem determinística ao listar as trocas.
var OrdemTrocas = []string{"machado_ferro", "titulo_voz"}
