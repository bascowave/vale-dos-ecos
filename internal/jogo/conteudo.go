// Todo o conteúdo do jogo (itens, recursos, criaturas, receitas) fica aqui.
// Para expandir o mundo, comece por este arquivo.

package jogo

// Pericia é a perícia treinada por uma rotina de coleta ou fabricação.
type Pericia string

const (
	PericiaCombate   Pericia = "combate"
	PericiaCorte     Pericia = "corte"
	PericiaMineracao Pericia = "mineracao"
	PericiaPesca     Pericia = "pesca"
	PericiaColeta    Pericia = "coleta"
	PericiaOficio    Pericia = "oficio"
)

// Slot é o espaço de equipamento que uma peça ocupa.
type Slot string

const (
	SlotArma     Slot = "arma"
	SlotArmadura Slot = "armadura"
	SlotMachado  Slot = "machado"
	SlotPicareta Slot = "picareta"
	SlotVara     Slot = "vara"
	SlotFoice    Slot = "foice"
)

// Estacao é a bancada onde uma receita é fabricada.
type Estacao string

const (
	EstacaoForja    Estacao = "forja"
	EstacaoBancada  Estacao = "bancada"
	EstacaoFogueira Estacao = "fogueira"
)

// Nomeavel é qualquer tabela do conteúdo que possa ser resolvida por nome.
type Nomeavel interface {
	GetNome() string
}

// par é uma linha de tabela: a chave do objeto TS e o valor.
type par[T any] struct {
	Chave string
	Valor T
}

// montarMapa converte linhas ordenadas no mapa Go e na lista de chaves na ordem
// de declaração do TS (Object.keys percorre na ordem de inserção).
func montarMapa[T any](pares []par[T]) (map[string]T, []string) {
	m := make(map[string]T, len(pares))
	ordem := make([]string, 0, len(pares))
	for _, p := range pares {
		m[p.Chave] = p.Valor
		ordem = append(ordem, p.Chave)
	}
	return m, ordem
}

var PERICIAS, ordemPericias = montarMapa([]par[string]{
	{"combate", "Combate"},
	{"corte", "Corte"},
	{"mineracao", "Mineração"},
	{"pesca", "Pesca"},
	{"coleta", "Coleta"},
	{"oficio", "Ofício"},
})

type Item struct {
	Nome     string  `json:"nome"`
	Tipo     string  `json:"tipo"`
	Preco    int     `json:"preco"` // quanto a mercadora paga com a demanda cheia
	Cura     int     `json:"cura,omitempty"`
	Antidoto bool    `json:"antidoto,omitempty"` // também corta o veneno
	Slot     Slot    `json:"slot,omitempty"`
	Ataque   int     `json:"ataque,omitempty"`
	Defesa   int     `json:"defesa,omitempty"`
	Rapidez  float64 `json:"rapidez,omitempty"` // 0.2 = 20% mais rápido ao coletar
	Nivel    int     `json:"nivel,omitempty"`   // nível exigido na perícia do slot
	Loja     int     `json:"loja,omitempty"`    // preço de compra na mercadora (se ela vender)
}

func (i Item) GetNome() string { return i.Nome }

var ITENS, ordemItens = montarMapa([]par[Item]{
	{"madeira_pinho", Item{Nome: "Madeira de pinho", Tipo: "recurso", Preco: 3}},
	{"madeira_carvalho", Item{Nome: "Madeira de carvalho", Tipo: "recurso", Preco: 8}},
	{"madeira_aroeira", Item{Nome: "Madeira de aroeira", Tipo: "recurso", Preco: 11}},
	{"madeira_brasa", Item{Nome: "Pau-brasa", Tipo: "recurso", Preco: 14}},
	{"minerio_cobre", Item{Nome: "Minério de cobre", Tipo: "recurso", Preco: 4}},
	{"minerio_ferro", Item{Nome: "Minério de ferro", Tipo: "recurso", Preco: 8}},
	{"hulha", Item{Nome: "Hulha", Tipo: "recurso", Preco: 11}},
	{"minerio_lua", Item{Nome: "Prata-lua bruta", Tipo: "recurso", Preco: 15}},
	{"lambari", Item{Nome: "Lambari", Tipo: "recurso", Preco: 3}},
	{"dourado", Item{Nome: "Dourado", Tipo: "recurso", Preco: 8}},
	{"tucunare", Item{Nome: "Tucunaré", Tipo: "recurso", Preco: 13}},
	{"erva_sol", Item{Nome: "Erva-do-sol", Tipo: "recurso", Preco: 4}},
	{"flor_noturna", Item{Nome: "Flor-noturna", Tipo: "recurso", Preco: 9}},
	{"arnica", Item{Nome: "Arnica-da-serra", Tipo: "recurso", Preco: 14}},
	{"madeira_cedro", Item{Nome: "Cedro-branco", Tipo: "recurso", Preco: 26}},
	{"minerio_estelar", Item{Nome: "Estelita bruta", Tipo: "recurso", Preco: 32}},
	{"peixe_lua", Item{Nome: "Peixe-lua", Tipo: "recurso", Preco: 20}},
	{"lirio_sal", Item{Nome: "Lírio-de-sal", Tipo: "recurso", Preco: 20}},
	{"madeira_sino", Item{Nome: "Pau-sino", Tipo: "recurso", Preco: 44}},
	{"minerio_eco", Item{Nome: "Ecolita bruta", Tipo: "recurso", Preco: 56}},
	{"peixe_eco", Item{Nome: "Peixe-eco", Tipo: "recurso", Preco: 36}},
	{"flor_eco", Item{Nome: "Flor-de-eco", Tipo: "recurso", Preco: 38}},

	{"couro", Item{Nome: "Couro", Tipo: "material", Preco: 6}},
	{"gosma", Item{Nome: "Gosma", Tipo: "material", Preco: 4}},
	{"presa", Item{Nome: "Presa de lobo", Tipo: "material", Preco: 9}},
	{"osso", Item{Nome: "Osso antigo", Tipo: "material", Preco: 13}},
	{"nucleo", Item{Nome: "Núcleo de golem", Tipo: "material", Preco: 45}},
	{"seda", Item{Nome: "Seda de aranha", Tipo: "material", Preco: 11}},
	{"carapaca", Item{Nome: "Carapaça", Tipo: "material", Preco: 40}},
	{"pele_branca", Item{Nome: "Pele branca", Tipo: "material", Preco: 46}},
	{"nucleo_gelo", Item{Nome: "Núcleo de gelo", Tipo: "material", Preco: 95}},
	{"cinza_viva", Item{Nome: "Cinza viva", Tipo: "material", Preco: 75}},
	{"nucleo_eco", Item{Nome: "Núcleo de eco", Tipo: "material", Preco: 160}},
	{"barra_cobre", Item{Nome: "Barra de cobre", Tipo: "material", Preco: 11}},
	{"barra_ferro", Item{Nome: "Barra de ferro", Tipo: "material", Preco: 22}},
	{"barra_aco", Item{Nome: "Barra de aço", Tipo: "material", Preco: 32}},
	{"barra_lua", Item{Nome: "Barra de prata-lua", Tipo: "material", Preco: 44}},
	{"barra_estelar", Item{Nome: "Barra de estelita", Tipo: "material", Preco: 95}},
	{"barra_eco", Item{Nome: "Barra de ecolita", Tipo: "material", Preco: 170}},

	{"pao", Item{Nome: "Pão da vila", Tipo: "comida", Preco: 2, Cura: 18, Loja: 7}},
	{"lambari_assado", Item{Nome: "Lambari assado", Tipo: "comida", Preco: 6, Cura: 28}},
	{"dourado_assado", Item{Nome: "Dourado assado", Tipo: "comida", Preco: 14, Cura: 75}},
	{"tucunare_assado", Item{Nome: "Tucunaré assado", Tipo: "comida", Preco: 21, Cura: 115}},
	{"pocao_vida", Item{Nome: "Poção de vida", Tipo: "comida", Preco: 24, Cura: 130, Antidoto: true}},
	{"peixe_lua_assado", Item{Nome: "Peixe-lua assado", Tipo: "comida", Preco: 30, Cura: 170}},
	{"tonico", Item{Nome: "Tônico de arnica", Tipo: "comida", Preco: 40, Cura: 195, Antidoto: true}},
	{"elixir", Item{Nome: "Elixir do sal", Tipo: "comida", Preco: 62, Cura: 280, Antidoto: true}},
	{"peixe_eco_assado", Item{Nome: "Peixe-eco assado", Tipo: "comida", Preco: 52, Cura: 240}},
	{"elixir_eco", Item{Nome: "Elixir do Eco", Tipo: "comida", Preco: 105, Cura: 400, Antidoto: true}},

	{"espada_treino", Item{Nome: "Espada de treino", Tipo: "equipamento", Preco: 3, Slot: SlotArma, Ataque: 3, Loja: 20}},
	{"espada_cobre", Item{Nome: "Espada de cobre", Tipo: "equipamento", Preco: 48, Slot: SlotArma, Ataque: 8, Nivel: 4}},
	{"espada_ferro", Item{Nome: "Espada de ferro", Tipo: "equipamento", Preco: 130, Slot: SlotArma, Ataque: 16, Nivel: 11}},
	{"espada_lua", Item{Nome: "Lâmina de prata-lua", Tipo: "equipamento", Preco: 340, Slot: SlotArma, Ataque: 28, Nivel: 21}},
	{"espada_estelar", Item{Nome: "Lâmina de estelita", Tipo: "equipamento", Preco: 900, Slot: SlotArma, Ataque: 42, Nivel: 31}},
	{"espada_eco", Item{Nome: "Lâmina de ecolita", Tipo: "equipamento", Preco: 2200, Slot: SlotArma, Ataque: 58, Nivel: 41}},
	{"gibao_couro", Item{Nome: "Gibão de couro", Tipo: "equipamento", Preco: 40, Slot: SlotArmadura, Defesa: 4, Nivel: 3}},
	{"manto_seda", Item{Nome: "Manto de seda", Tipo: "equipamento", Preco: 85, Slot: SlotArmadura, Defesa: 7, Nivel: 8}},
	{"cota_ferro", Item{Nome: "Cota de ferro", Tipo: "equipamento", Preco: 160, Slot: SlotArmadura, Defesa: 11, Nivel: 12}},
	{"cota_lua", Item{Nome: "Cota de prata-lua", Tipo: "equipamento", Preco: 420, Slot: SlotArmadura, Defesa: 20, Nivel: 22}},
	{"cota_estelar", Item{Nome: "Cota de estelita", Tipo: "equipamento", Preco: 1100, Slot: SlotArmadura, Defesa: 31, Nivel: 32}},
	{"cota_eco", Item{Nome: "Cota de ecolita", Tipo: "equipamento", Preco: 2600, Slot: SlotArmadura, Defesa: 44, Nivel: 42}},
	{"machado_tosco", Item{Nome: "Machado tosco", Tipo: "equipamento", Preco: 3, Slot: SlotMachado, Rapidez: 0.1, Loja: 25}},
	{"machado_ferro", Item{Nome: "Machado de ferro", Tipo: "equipamento", Preco: 90, Slot: SlotMachado, Rapidez: 0.3, Nivel: 9}},
	{"machado_aco", Item{Nome: "Machado de aço", Tipo: "equipamento", Preco: 150, Slot: SlotMachado, Rapidez: 0.33, Nivel: 15}},
	{"machado_lua", Item{Nome: "Machado de prata-lua", Tipo: "equipamento", Preco: 240, Slot: SlotMachado, Rapidez: 0.45, Nivel: 19}},
	{"machado_estelar", Item{Nome: "Machado de estelita", Tipo: "equipamento", Preco: 650, Slot: SlotMachado, Rapidez: 0.55, Nivel: 29}},
	{"machado_eco", Item{Nome: "Machado de ecolita", Tipo: "equipamento", Preco: 1500, Slot: SlotMachado, Rapidez: 0.62, Nivel: 39}},
	{"picareta_tosca", Item{Nome: "Picareta tosca", Tipo: "equipamento", Preco: 3, Slot: SlotPicareta, Rapidez: 0.1, Loja: 25}},
	{"picareta_ferro", Item{Nome: "Picareta de ferro", Tipo: "equipamento", Preco: 90, Slot: SlotPicareta, Rapidez: 0.3, Nivel: 9}},
	{"picareta_aco", Item{Nome: "Picareta de aço", Tipo: "equipamento", Preco: 150, Slot: SlotPicareta, Rapidez: 0.33, Nivel: 15}},
	{"picareta_lua", Item{Nome: "Picareta de prata-lua", Tipo: "equipamento", Preco: 240, Slot: SlotPicareta, Rapidez: 0.45, Nivel: 19}},
	{"picareta_estelar", Item{Nome: "Picareta de estelita", Tipo: "equipamento", Preco: 650, Slot: SlotPicareta, Rapidez: 0.55, Nivel: 29}},
	{"picareta_eco", Item{Nome: "Picareta de ecolita", Tipo: "equipamento", Preco: 1500, Slot: SlotPicareta, Rapidez: 0.62, Nivel: 39}},
	{"vara_tosca", Item{Nome: "Vara tosca", Tipo: "equipamento", Preco: 3, Slot: SlotVara, Rapidez: 0.1, Loja: 25}},
	{"vara_ferro", Item{Nome: "Vara de ferro", Tipo: "equipamento", Preco: 85, Slot: SlotVara, Rapidez: 0.3, Nivel: 9}},
	{"vara_aco", Item{Nome: "Vara de aço", Tipo: "equipamento", Preco: 140, Slot: SlotVara, Rapidez: 0.33, Nivel: 15}},
	{"vara_lua", Item{Nome: "Vara de prata-lua", Tipo: "equipamento", Preco: 230, Slot: SlotVara, Rapidez: 0.45, Nivel: 19}},
	{"vara_estelar", Item{Nome: "Vara de estelita", Tipo: "equipamento", Preco: 620, Slot: SlotVara, Rapidez: 0.55, Nivel: 29}},
	{"vara_eco", Item{Nome: "Vara de ecolita", Tipo: "equipamento", Preco: 1450, Slot: SlotVara, Rapidez: 0.62, Nivel: 39}},
	{"foice_tosca", Item{Nome: "Foice tosca", Tipo: "equipamento", Preco: 3, Slot: SlotFoice, Rapidez: 0.1, Loja: 25}},
	{"foice_ferro", Item{Nome: "Foice de ferro", Tipo: "equipamento", Preco: 85, Slot: SlotFoice, Rapidez: 0.3, Nivel: 9}},
	{"foice_aco", Item{Nome: "Foice de aço", Tipo: "equipamento", Preco: 140, Slot: SlotFoice, Rapidez: 0.33, Nivel: 15}},
	{"foice_lua", Item{Nome: "Foice de prata-lua", Tipo: "equipamento", Preco: 230, Slot: SlotFoice, Rapidez: 0.45, Nivel: 19}},
	{"foice_estelar", Item{Nome: "Foice de estelita", Tipo: "equipamento", Preco: 620, Slot: SlotFoice, Rapidez: 0.55, Nivel: 29}},
	{"foice_eco", Item{Nome: "Foice de ecolita", Tipo: "equipamento", Preco: 1450, Slot: SlotFoice, Rapidez: 0.62, Nivel: 39}},

	{"coroa", Item{Nome: "Coroa de cinzas", Tipo: "trofeu", Preco: 600}},
	{"coroa_gelo", Item{Nome: "Coroa do inverno", Tipo: "trofeu", Preco: 2500}},
	{"badalo_sino", Item{Nome: "Badalo do Sino", Tipo: "trofeu", Preco: 5000}},
})

// OrdemItens devolve as chaves de ITENS na ordem de declaração do TS.
func OrdemItens() []string { return append([]string(nil), ordemItens...) }

// OrdemRecursos devolve as chaves de RECURSOS na ordem de declaração do TS.
func OrdemRecursos() []string { return append([]string(nil), ordemRecursos...) }

// OrdemCriaturas devolve as chaves de CRIATURAS na ordem de declaração do TS.
func OrdemCriaturas() []string { return append([]string(nil), ordemCriaturas...) }

// OrdemReceitas devolve as chaves de RECEITAS na ordem de declaração do TS.
func OrdemReceitas() []string { return append([]string(nil), ordemReceitas...) }

// OrdemPericias devolve as chaves de PERICIAS na ordem de declaração do TS.
func OrdemPericias() []string { return append([]string(nil), ordemPericias...) }

var PERICIA_DO_SLOT = map[Slot]Pericia{
	SlotArma:     PericiaCombate,
	SlotArmadura: PericiaCombate,
	SlotMachado:  PericiaCorte,
	SlotPicareta: PericiaMineracao,
	SlotVara:     PericiaPesca,
	SlotFoice:    PericiaColeta,
}

type Recurso struct {
	Nome    string  `json:"nome"`
	Pericia Pericia `json:"pericia"`
	Nivel   int     `json:"nivel"`
	Item    string  `json:"item"`
	XP      int     `json:"xp"`
	Tempo   int     `json:"tempo"`
	Cargas  int     `json:"cargas"`
	Renasce int     `json:"renasce"`
}

func (r Recurso) GetNome() string { return r.Nome }

var RECURSOS, ordemRecursos = montarMapa([]par[Recurso]{
	{"pinheiro", Recurso{Nome: "Pinheiro", Pericia: PericiaCorte, Nivel: 1, Item: "madeira_pinho", XP: 10, Tempo: 2400, Cargas: 6, Renasce: 35_000}},
	{"carvalho", Recurso{Nome: "Carvalho", Pericia: PericiaCorte, Nivel: 9, Item: "madeira_carvalho", XP: 22, Tempo: 3200, Cargas: 6, Renasce: 50_000}},
	{"arvore_aroeira", Recurso{Nome: "Aroeira", Pericia: PericiaCorte, Nivel: 14, Item: "madeira_aroeira", XP: 28, Tempo: 3700, Cargas: 5, Renasce: 65_000}},
	{"arvore_brasa", Recurso{Nome: "Árvore de pau-brasa", Pericia: PericiaCorte, Nivel: 19, Item: "madeira_brasa", XP: 42, Tempo: 4200, Cargas: 5, Renasce: 80_000}},
	{"arvore_cedro", Recurso{Nome: "Cedro-branco", Pericia: PericiaCorte, Nivel: 26, Item: "madeira_cedro", XP: 72, Tempo: 5000, Cargas: 5, Renasce: 100_000}},
	{"arvore_sino", Recurso{Nome: "Árvore-sino", Pericia: PericiaCorte, Nivel: 39, Item: "madeira_sino", XP: 122, Tempo: 5600, Cargas: 5, Renasce: 120_000}},
	{"cobre", Recurso{Nome: "Veio de cobre", Pericia: PericiaMineracao, Nivel: 1, Item: "minerio_cobre", XP: 11, Tempo: 2600, Cargas: 5, Renasce: 35_000}},
	{"ferro", Recurso{Nome: "Veio de ferro", Pericia: PericiaMineracao, Nivel: 10, Item: "minerio_ferro", XP: 23, Tempo: 3500, Cargas: 5, Renasce: 55_000}},
	{"hulha", Recurso{Nome: "Veio de hulha", Pericia: PericiaMineracao, Nivel: 15, Item: "hulha", XP: 29, Tempo: 4000, Cargas: 5, Renasce: 70_000}},
	{"prata_lua", Recurso{Nome: "Veio de prata-lua", Pericia: PericiaMineracao, Nivel: 20, Item: "minerio_lua", XP: 47, Tempo: 4600, Cargas: 4, Renasce: 90_000}},
	{"estelita", Recurso{Nome: "Veio de estelita", Pericia: PericiaMineracao, Nivel: 29, Item: "minerio_estelar", XP: 82, Tempo: 5600, Cargas: 4, Renasce: 110_000}},
	{"ecolita", Recurso{Nome: "Veio de ecolita", Pericia: PericiaMineracao, Nivel: 40, Item: "minerio_eco", XP: 138, Tempo: 6200, Cargas: 4, Renasce: 130_000}},
	{"cardume_lambari", Recurso{Nome: "Cardume de lambari", Pericia: PericiaPesca, Nivel: 1, Item: "lambari", XP: 10, Tempo: 2500, Cargas: 8, Renasce: 30_000}},
	{"cardume_dourado", Recurso{Nome: "Cardume de dourado", Pericia: PericiaPesca, Nivel: 12, Item: "dourado", XP: 30, Tempo: 3800, Cargas: 6, Renasce: 50_000}},
	{"cardume_tucunare", Recurso{Nome: "Cardume de tucunaré", Pericia: PericiaPesca, Nivel: 19, Item: "tucunare", XP: 40, Tempo: 4200, Cargas: 6, Renasce: 60_000}},
	{"cardume_lua", Recurso{Nome: "Cardume de peixe-lua", Pericia: PericiaPesca, Nivel: 26, Item: "peixe_lua", XP: 58, Tempo: 4600, Cargas: 6, Renasce: 70_000}},
	{"cardume_eco", Recurso{Nome: "Cardume de peixe-eco", Pericia: PericiaPesca, Nivel: 39, Item: "peixe_eco", XP: 118, Tempo: 5200, Cargas: 5, Renasce: 85_000}},
	{"erva_sol", Recurso{Nome: "Erva-do-sol", Pericia: PericiaColeta, Nivel: 1, Item: "erva_sol", XP: 9, Tempo: 1700, Cargas: 2, Renasce: 28_000}},
	{"flor_noturna", Recurso{Nome: "Flor-noturna", Pericia: PericiaColeta, Nivel: 12, Item: "flor_noturna", XP: 29, Tempo: 2600, Cargas: 2, Renasce: 50_000}},
	{"arnica", Recurso{Nome: "Arnica-da-serra", Pericia: PericiaColeta, Nivel: 19, Item: "arnica", XP: 41, Tempo: 3100, Cargas: 2, Renasce: 57_000}},
	{"lirio", Recurso{Nome: "Lírio-de-sal", Pericia: PericiaColeta, Nivel: 26, Item: "lirio_sal", XP: 56, Tempo: 3400, Cargas: 2, Renasce: 65_000}},
	{"flor_eco", Recurso{Nome: "Flor-de-eco", Pericia: PericiaColeta, Nivel: 39, Item: "flor_eco", XP: 112, Tempo: 4000, Cargas: 2, Renasce: 80_000}},
})

type Veneno struct {
	Chance float64 `json:"chance"`
	Dano   int     `json:"dano"`
	Vezes  int     `json:"vezes"`
}

type Pancada struct {
	Cada  int     `json:"cada"`
	Aviso int     `json:"aviso"`
	Raio  int     `json:"raio"`
	Forca float64 `json:"forca"`
	Onde  string  `json:"onde"` // 'si' | 'alvo'
}

type Invoca struct {
	Tipo    string    `json:"tipo"`
	Quantos int       `json:"quantos"`
	Em      []float64 `json:"em"`
}

type Furia struct {
	Apos  int     `json:"apos"`
	Forca float64 `json:"forca"`
}

type Falas struct {
	Inicio string   `json:"inicio"`
	Ajuda  []string `json:"ajuda"`
	Furia  string   `json:"furia"`
	Queda  string   `json:"queda"`
}

type Saque struct {
	Item   string  `json:"item"`
	Chance float64 `json:"chance"`
	Min    int     `json:"min"`
	Max    int     `json:"max"`
}

type Criatura struct {
	Nome      string   `json:"nome"`
	Nivel     int      `json:"nivel"`
	Vida      int      `json:"vida"`
	Ataque    int      `json:"ataque"`
	Defesa    int      `json:"defesa"`
	XP        int      `json:"xp"`
	Passo     int      `json:"passo"`
	Agressivo bool     `json:"agressivo"`
	Ouro      [2]int   `json:"ouro"`
	Renasce   int      `json:"renasce"`
	Chefe     bool     `json:"chefe,omitempty"`
	Veneno    *Veneno  `json:"veneno,omitempty"`  // dano por segundo, depois do golpe
	Alcance   int      `json:"alcance,omitempty"` // ataca de longe, se houver linha livre
	Bando     int      `json:"bando,omitempty"`   // ao apanhar, chama iguais a até N casas
	Pancada   *Pancada `json:"pancada,omitempty"` // golpe em área, anunciado no chão
	Invoca    *Invoca  `json:"invoca,omitempty"`  // chama ajuda ao cair a estas frações da vida
	Furia     *Furia   `json:"furia,omitempty"`   // luta longa demais: passa a bater muito mais forte
	Troca     int      `json:"troca,omitempty"`   // muda de alvo a cada N ms, se houver mais de um
	Falas     *Falas   `json:"falas,omitempty"`   // o que um chefe diz durante a luta
	Saque     []Saque  `json:"saque"`
}

func (c Criatura) GetNome() string { return c.Nome }

// Em ordem de nível.
var CRIATURAS, ordemCriaturas = montarMapa([]par[Criatura]{
	{"rato", Criatura{Nome: "Rato-do-campo", Nivel: 1, Vida: 18, Ataque: 3, Defesa: 0, XP: 12, Passo: 420, Agressivo: false, Ouro: [2]int{0, 1}, Renasce: 14_000, Saque: []Saque{{Item: "couro", Chance: 0.3, Min: 1, Max: 1}}}},
	{"gosma", Criatura{Nome: "Gosma", Nivel: 3, Vida: 42, Ataque: 5, Defesa: 0, XP: 38, Passo: 520, Agressivo: false, Ouro: [2]int{0, 3}, Renasce: 16_000, Veneno: &Veneno{Chance: 0.25, Dano: 1, Vezes: 4}, Saque: []Saque{{Item: "gosma", Chance: 0.6, Min: 1, Max: 2}}}},
	{"lobo", Criatura{Nome: "Lobo", Nivel: 7, Vida: 80, Ataque: 7, Defesa: 2, XP: 66, Passo: 300, Agressivo: true, Ouro: [2]int{2, 6}, Renasce: 24_000, Bando: 5, Saque: []Saque{{Item: "couro", Chance: 0.7, Min: 1, Max: 2}, {Item: "presa", Chance: 0.35, Min: 1, Max: 1}}}},
	{"aranha", Criatura{Nome: "Aranha-tecelã", Nivel: 9, Vida: 120, Ataque: 8, Defesa: 3, XP: 92, Passo: 280, Agressivo: true, Ouro: [2]int{1, 5}, Renasce: 26_000, Veneno: &Veneno{Chance: 0.35, Dano: 2, Vezes: 5}, Saque: []Saque{{Item: "seda", Chance: 0.8, Min: 1, Max: 2}}}},
	{"goblin", Criatura{Nome: "Goblin", Nivel: 11, Vida: 120, Ataque: 8, Defesa: 5, XP: 130, Passo: 320, Agressivo: true, Ouro: [2]int{8, 18}, Renasce: 28_000, Bando: 2, Saque: []Saque{{Item: "minerio_ferro", Chance: 0.3, Min: 1, Max: 2}, {Item: "pao", Chance: 0.25, Min: 1, Max: 1}}}},
	{"arqueiro", Criatura{Nome: "Goblin arqueiro", Nivel: 13, Vida: 105, Ataque: 8, Defesa: 3, XP: 135, Passo: 340, Agressivo: true, Ouro: [2]int{8, 18}, Renasce: 30_000, Alcance: 5, Saque: []Saque{{Item: "madeira_carvalho", Chance: 0.4, Min: 1, Max: 2}}}},
	{"esqueleto", Criatura{Nome: "Esqueleto", Nivel: 16, Vida: 270, Ataque: 15, Defesa: 8, XP: 270, Passo: 360, Agressivo: true, Ouro: [2]int{14, 28}, Renasce: 32_000, Pancada: &Pancada{Cada: 9000, Aviso: 1100, Raio: 1, Forca: 2.2, Onde: "alvo"}, Saque: []Saque{{Item: "osso", Chance: 0.7, Min: 1, Max: 2}}}},
	{"urso", Criatura{Nome: "Urso-da-grota", Nivel: 18, Vida: 340, Ataque: 19, Defesa: 11, XP: 390, Passo: 440, Agressivo: false, Ouro: [2]int{18, 35}, Renasce: 34_000, Pancada: &Pancada{Cada: 8500, Aviso: 1100, Raio: 1, Forca: 2.1, Onde: "si"}, Saque: []Saque{{Item: "couro", Chance: 0.9, Min: 2, Max: 3}, {Item: "presa", Chance: 0.45, Min: 1, Max: 2}}}},
	{"rondante", Criatura{Nome: "Rondante da Bruma", Nivel: 20, Vida: 410, Ataque: 22, Defesa: 13, XP: 510, Passo: 340, Agressivo: true, Ouro: [2]int{22, 44}, Renasce: 36_000, Veneno: &Veneno{Chance: 0.3, Dano: 3, Vezes: 5}, Saque: []Saque{{Item: "seda", Chance: 0.6, Min: 1, Max: 2}, {Item: "osso", Chance: 0.5, Min: 1, Max: 2}, {Item: "minerio_lua", Chance: 0.25, Min: 1, Max: 1}}}},
	{"golem", Criatura{Nome: "Golem de pedra", Nivel: 22, Vida: 480, Ataque: 27, Defesa: 15, XP: 620, Passo: 560, Agressivo: false, Ouro: [2]int{28, 55}, Renasce: 42_000, Pancada: &Pancada{Cada: 8000, Aviso: 1200, Raio: 1, Forca: 2.4, Onde: "si"}, Saque: []Saque{{Item: "nucleo", Chance: 0.3, Min: 1, Max: 1}, {Item: "minerio_lua", Chance: 0.4, Min: 1, Max: 2}}}},
	{"guardiao", Criatura{Nome: "Guardião de Cinzas", Nivel: 26, Vida: 8000, Ataque: 55, Defesa: 16, XP: 9000, Passo: 380, Agressivo: true, Ouro: [2]int{350, 600}, Renasce: 600_000, Chefe: true, Pancada: &Pancada{Cada: 7000, Aviso: 1300, Raio: 2, Forca: 2.2, Onde: "alvo"}, Invoca: &Invoca{Tipo: "esqueleto", Quantos: 2, Em: []float64{0.66, 0.33}}, Furia: &Furia{Apos: 150_000, Forca: 2.5}, Troca: 8000,
		Falas: &Falas{Inicio: "Alto. A cidade está fechada até o rei voltar.", Ajuda: []string{"Aos postos! O fogo não passa daqui!", "Quem ainda estiver de pé, comigo!"}, Furia: "Outra vez, não. OUTRA VEZ, NÃO.", Queda: "Rendido... quem assume o turno?"},
		Saque: []Saque{{Item: "nucleo", Chance: 1, Min: 2, Max: 4}, {Item: "coroa", Chance: 0.25, Min: 1, Max: 1}}}},
	{"caranguejo", Criatura{Nome: "Caranguejo-couraça", Nivel: 28, Vida: 600, Ataque: 30, Defesa: 26, XP: 1000, Passo: 460, Agressivo: false, Ouro: [2]int{50, 95}, Renasce: 44_000, Pancada: &Pancada{Cada: 7500, Aviso: 1000, Raio: 1, Forca: 2.2, Onde: "alvo"}, Saque: []Saque{{Item: "carapaca", Chance: 0.6, Min: 1, Max: 1}}}},
	{"lobo_branco", Criatura{Nome: "Lobo-branco", Nivel: 32, Vida: 640, Ataque: 32, Defesa: 18, XP: 880, Passo: 270, Agressivo: true, Ouro: [2]int{30, 60}, Renasce: 44_000, Bando: 4, Saque: []Saque{{Item: "pele_branca", Chance: 0.65, Min: 1, Max: 1}}}},
	{"golem_gelo", Criatura{Nome: "Golem de gelo", Nivel: 36, Vida: 820, Ataque: 36, Defesa: 24, XP: 1700, Passo: 540, Agressivo: false, Ouro: [2]int{50, 95}, Renasce: 55_000, Pancada: &Pancada{Cada: 7000, Aviso: 1300, Raio: 2, Forca: 2.2, Onde: "si"}, Saque: []Saque{{Item: "nucleo_gelo", Chance: 0.4, Min: 1, Max: 1}, {Item: "minerio_estelar", Chance: 0.4, Min: 1, Max: 2}}}},
	{"soberano", Criatura{Nome: "Soberano do Inverno", Nivel: 38, Vida: 21000, Ataque: 80, Defesa: 26, XP: 32000, Passo: 360, Agressivo: true, Ouro: [2]int{1200, 2000}, Renasce: 900_000, Chefe: true, Pancada: &Pancada{Cada: 6000, Aviso: 1300, Raio: 2, Forca: 2.2, Onde: "alvo"}, Invoca: &Invoca{Tipo: "lobo_branco", Quantos: 3, Em: []float64{0.75, 0.5, 0.25}}, Furia: &Furia{Apos: 200_000, Forca: 2.5}, Troca: 7000,
		Falas: &Falas{Inicio: "Fale baixo.", Ajuda: []string{"Guia.", "Neblina.", "Fiel... ainda está aí?"}, Furia: "Vocês não sabem o que estão acordando.", Queda: "Escutem. Começou de novo."},
		Saque: []Saque{{Item: "nucleo_gelo", Chance: 1, Min: 2, Max: 4}, {Item: "coroa_gelo", Chance: 0.25, Min: 1, Max: 1}}}},
	{"cao_cinza", Criatura{Nome: "Cão-de-cinza", Nivel: 43, Vida: 1020, Ataque: 46, Defesa: 29, XP: 2400, Passo: 260, Agressivo: true, Ouro: [2]int{65, 120}, Renasce: 46_000, Bando: 3, Saque: []Saque{{Item: "cinza_viva", Chance: 0.65, Min: 1, Max: 2}, {Item: "pele_branca", Chance: 0.3, Min: 1, Max: 1}}}},
	{"colosso_sino", Criatura{Nome: "Colosso do Sino", Nivel: 46, Vida: 1280, Ataque: 52, Defesa: 34, XP: 3600, Passo: 540, Agressivo: false, Ouro: [2]int{90, 165}, Renasce: 56_000, Pancada: &Pancada{Cada: 6500, Aviso: 1200, Raio: 2, Forca: 2.3, Onde: "si"}, Saque: []Saque{{Item: "nucleo_eco", Chance: 0.4, Min: 1, Max: 1}, {Item: "minerio_eco", Chance: 0.45, Min: 1, Max: 2}}}},
	{"eco_sino", Criatura{Nome: "Eco do Sino", Nivel: 48, Vida: 28000, Ataque: 108, Defesa: 32, XP: 52000, Passo: 350, Agressivo: true, Ouro: [2]int{2000, 3400}, Renasce: 1_200_000, Chefe: true, Pancada: &Pancada{Cada: 5500, Aviso: 1200, Raio: 2, Forca: 2.3, Onde: "alvo"}, Invoca: &Invoca{Tipo: "cao_cinza", Quantos: 3, Em: []float64{0.75, 0.5, 0.25}}, Furia: &Furia{Apos: 220_000, Forca: 2.5}, Troca: 6500,
		Falas: &Falas{Inicio: "O sino partiu. O som, não.", Ajuda: []string{"Primeira badalada.", "Segunda badalada.", "Terceira. Ninguém sai."}, Furia: "SETENTA NOITES! O FOGO NÃO APAGA!", Queda: "Silêncio... enfim, silêncio."},
		Saque: []Saque{{Item: "nucleo_eco", Chance: 1, Min: 2, Max: 4}, {Item: "badalo_sino", Chance: 0.25, Min: 1, Max: 1}}}},
})

type Receita struct {
	Estacao      Estacao        `json:"estacao"`
	Nivel        int            `json:"nivel"`
	XP           int            `json:"xp"`
	Tempo        int            `json:"tempo"`
	Ouro         int            `json:"ouro,omitempty"` // taxa da oficina por peça: um ralo de ouro que cresce com o nível
	Ingredientes map[string]int `json:"ingredientes"`
}

var RECEITAS, ordemReceitas = montarMapa([]par[Receita]{
	{"lambari_assado", Receita{Estacao: EstacaoFogueira, Nivel: 1, XP: 24, Tempo: 1500, Ingredientes: map[string]int{"lambari": 1}}},
	{"dourado_assado", Receita{Estacao: EstacaoFogueira, Nivel: 12, XP: 90, Tempo: 2200, Ingredientes: map[string]int{"dourado": 1}}},
	{"pocao_vida", Receita{Estacao: EstacaoFogueira, Nivel: 10, XP: 120, Tempo: 3000, Ingredientes: map[string]int{"flor_noturna": 1, "erva_sol": 2, "gosma": 1}}},
	{"barra_cobre", Receita{Estacao: EstacaoForja, Nivel: 1, XP: 42, Tempo: 2200, Ingredientes: map[string]int{"minerio_cobre": 2}}},
	{"barra_ferro", Receita{Estacao: EstacaoForja, Nivel: 9, XP: 102, Tempo: 3000, Ingredientes: map[string]int{"minerio_ferro": 2, "madeira_pinho": 1}}},
	{"barra_aco", Receita{Estacao: EstacaoForja, Nivel: 14, XP: 125, Tempo: 3600, Ingredientes: map[string]int{"minerio_ferro": 2, "hulha": 1}}},
	{"barra_lua", Receita{Estacao: EstacaoForja, Nivel: 19, XP: 228, Tempo: 4200, Ingredientes: map[string]int{"minerio_lua": 2, "madeira_carvalho": 1}}},
	{"espada_cobre", Receita{Estacao: EstacaoForja, Nivel: 3, XP: 150, Tempo: 4000, Ingredientes: map[string]int{"barra_cobre": 3, "madeira_pinho": 2}}},
	{"espada_ferro", Receita{Estacao: EstacaoForja, Nivel: 11, XP: 360, Tempo: 5000, Ouro: 80, Ingredientes: map[string]int{"barra_ferro": 3, "madeira_carvalho": 2, "presa": 1}}},
	{"espada_lua", Receita{Estacao: EstacaoForja, Nivel: 21, XP: 900, Tempo: 7000, Ouro: 900, Ingredientes: map[string]int{"barra_lua": 3, "madeira_brasa": 2, "nucleo": 1}}},
	{"gibao_couro", Receita{Estacao: EstacaoBancada, Nivel: 2, XP: 120, Tempo: 4000, Ingredientes: map[string]int{"couro": 5}}},
	{"cota_ferro", Receita{Estacao: EstacaoForja, Nivel: 13, XP: 450, Tempo: 6000, Ouro: 100, Ingredientes: map[string]int{"barra_ferro": 4, "couro": 4}}},
	{"cota_lua", Receita{Estacao: EstacaoForja, Nivel: 23, XP: 1140, Tempo: 8000, Ouro: 1100, Ingredientes: map[string]int{"barra_lua": 4, "osso": 6, "nucleo": 1}}},
	{"machado_ferro", Receita{Estacao: EstacaoBancada, Nivel: 10, XP: 270, Tempo: 5000, Ouro: 60, Ingredientes: map[string]int{"barra_ferro": 2, "madeira_carvalho": 2}}},
	{"machado_aco", Receita{Estacao: EstacaoBancada, Nivel: 15, XP: 320, Tempo: 5800, Ouro: 220, Ingredientes: map[string]int{"barra_aco": 2, "madeira_aroeira": 2}}},
	{"machado_lua", Receita{Estacao: EstacaoBancada, Nivel: 20, XP: 660, Tempo: 7000, Ouro: 600, Ingredientes: map[string]int{"barra_lua": 2, "madeira_brasa": 2}}},
	{"picareta_ferro", Receita{Estacao: EstacaoBancada, Nivel: 10, XP: 270, Tempo: 5000, Ouro: 60, Ingredientes: map[string]int{"barra_ferro": 2, "madeira_carvalho": 2}}},
	{"picareta_aco", Receita{Estacao: EstacaoBancada, Nivel: 15, XP: 320, Tempo: 5800, Ouro: 220, Ingredientes: map[string]int{"barra_aco": 2, "madeira_aroeira": 2}}},
	{"picareta_lua", Receita{Estacao: EstacaoBancada, Nivel: 20, XP: 660, Tempo: 7000, Ouro: 600, Ingredientes: map[string]int{"barra_lua": 2, "madeira_brasa": 2}}},
	{"manto_seda", Receita{Estacao: EstacaoBancada, Nivel: 7, XP: 240, Tempo: 4500, Ouro: 30, Ingredientes: map[string]int{"seda": 6, "couro": 3}}},
	{"tucunare_assado", Receita{Estacao: EstacaoFogueira, Nivel: 19, XP: 98, Tempo: 2400, Ingredientes: map[string]int{"tucunare": 1}}},
	{"tonico", Receita{Estacao: EstacaoFogueira, Nivel: 19, XP: 128, Tempo: 3200, Ingredientes: map[string]int{"arnica": 1, "flor_noturna": 1, "gosma": 1}}},
	{"peixe_lua_assado", Receita{Estacao: EstacaoFogueira, Nivel: 26, XP: 170, Tempo: 2600, Ingredientes: map[string]int{"peixe_lua": 1}}},
	{"elixir", Receita{Estacao: EstacaoFogueira, Nivel: 27, XP: 260, Tempo: 3400, Ingredientes: map[string]int{"lirio_sal": 1, "flor_noturna": 2, "gosma": 1}}},
	{"barra_estelar", Receita{Estacao: EstacaoForja, Nivel: 28, XP: 420, Tempo: 5000, Ingredientes: map[string]int{"minerio_estelar": 2, "madeira_brasa": 1}}},
	{"espada_estelar", Receita{Estacao: EstacaoForja, Nivel: 30, XP: 2000, Tempo: 9000, Ouro: 5000, Ingredientes: map[string]int{"barra_estelar": 4, "madeira_cedro": 3, "nucleo_gelo": 1}}},
	{"cota_estelar", Receita{Estacao: EstacaoForja, Nivel: 31, XP: 2400, Tempo: 10000, Ouro: 6000, Ingredientes: map[string]int{"barra_estelar": 5, "carapaca": 6, "pele_branca": 4}}},
	{"machado_estelar", Receita{Estacao: EstacaoBancada, Nivel: 29, XP: 1400, Tempo: 8000, Ouro: 3000, Ingredientes: map[string]int{"barra_estelar": 3, "madeira_cedro": 2}}},
	{"picareta_estelar", Receita{Estacao: EstacaoBancada, Nivel: 29, XP: 1400, Tempo: 8000, Ouro: 3000, Ingredientes: map[string]int{"barra_estelar": 3, "madeira_cedro": 2}}},
	{"vara_ferro", Receita{Estacao: EstacaoBancada, Nivel: 10, XP: 270, Tempo: 5000, Ouro: 50, Ingredientes: map[string]int{"barra_ferro": 1, "madeira_carvalho": 2, "seda": 2}}},
	{"vara_aco", Receita{Estacao: EstacaoBancada, Nivel: 15, XP: 320, Tempo: 5800, Ouro: 220, Ingredientes: map[string]int{"barra_aco": 1, "madeira_aroeira": 2, "seda": 3}}},
	{"vara_lua", Receita{Estacao: EstacaoBancada, Nivel: 20, XP: 660, Tempo: 7000, Ouro: 500, Ingredientes: map[string]int{"barra_lua": 1, "madeira_brasa": 2, "seda": 4}}},
	{"vara_estelar", Receita{Estacao: EstacaoBancada, Nivel: 29, XP: 1400, Tempo: 8000, Ouro: 2600, Ingredientes: map[string]int{"barra_estelar": 2, "madeira_cedro": 2, "seda": 6}}},
	{"foice_ferro", Receita{Estacao: EstacaoBancada, Nivel: 10, XP: 270, Tempo: 5000, Ouro: 50, Ingredientes: map[string]int{"barra_ferro": 2, "madeira_carvalho": 1, "couro": 2}}},
	{"foice_aco", Receita{Estacao: EstacaoBancada, Nivel: 15, XP: 320, Tempo: 5800, Ouro: 220, Ingredientes: map[string]int{"barra_aco": 2, "madeira_aroeira": 1, "couro": 3}}},
	{"foice_lua", Receita{Estacao: EstacaoBancada, Nivel: 20, XP: 660, Tempo: 7000, Ouro: 500, Ingredientes: map[string]int{"barra_lua": 2, "madeira_brasa": 1, "osso": 2}}},
	{"foice_estelar", Receita{Estacao: EstacaoBancada, Nivel: 29, XP: 1400, Tempo: 8000, Ouro: 2600, Ingredientes: map[string]int{"barra_estelar": 2, "madeira_cedro": 2, "carapaca": 2}}},
	{"peixe_eco_assado", Receita{Estacao: EstacaoFogueira, Nivel: 39, XP: 310, Tempo: 3000, Ingredientes: map[string]int{"peixe_eco": 1}}},
	{"elixir_eco", Receita{Estacao: EstacaoFogueira, Nivel: 40, XP: 480, Tempo: 4000, Ingredientes: map[string]int{"flor_eco": 1, "lirio_sal": 2, "cinza_viva": 1}}},
	{"barra_eco", Receita{Estacao: EstacaoForja, Nivel: 39, XP: 760, Tempo: 5800, Ingredientes: map[string]int{"minerio_eco": 2, "madeira_cedro": 1}}},
	{"machado_eco", Receita{Estacao: EstacaoBancada, Nivel: 39, XP: 2600, Tempo: 9000, Ouro: 9000, Ingredientes: map[string]int{"barra_eco": 3, "madeira_sino": 2}}},
	{"picareta_eco", Receita{Estacao: EstacaoBancada, Nivel: 39, XP: 2600, Tempo: 9000, Ouro: 9000, Ingredientes: map[string]int{"barra_eco": 3, "madeira_sino": 2}}},
	{"vara_eco", Receita{Estacao: EstacaoBancada, Nivel: 39, XP: 2600, Tempo: 9000, Ouro: 9000, Ingredientes: map[string]int{"barra_eco": 2, "madeira_sino": 2, "seda": 8}}},
	{"foice_eco", Receita{Estacao: EstacaoBancada, Nivel: 39, XP: 2600, Tempo: 9000, Ouro: 9000, Ingredientes: map[string]int{"barra_eco": 3, "madeira_sino": 2, "cinza_viva": 2}}},
	{"espada_eco", Receita{Estacao: EstacaoForja, Nivel: 41, XP: 3800, Tempo: 10500, Ouro: 15000, Ingredientes: map[string]int{"barra_eco": 5, "madeira_sino": 3, "nucleo_eco": 2}}},
	{"cota_eco", Receita{Estacao: EstacaoForja, Nivel: 42, XP: 4400, Tempo: 11500, Ouro: 18000, Ingredientes: map[string]int{"barra_eco": 6, "cinza_viva": 6, "nucleo_eco": 2}}},
})

const NIVEL_MAXIMO = 50

func NivelDoXp(xp int) int {
	n := 1
	for n < NIVEL_MAXIMO && xp >= XpDoNivel(n+1) {
		n++
	}
	return n
}

// SomaDosNiveis soma os níveis das perícias; perícia sem experiência conta como nível 1, então a soma começa em 6.
func SomaDosNiveis(xp map[Pericia]int) int {
	s := 0
	for k := range PERICIAS {
		s += NivelDoXp(xp[Pericia(k)])
	}
	return s
}

type Patente struct {
	Nome string `json:"nome"`
	Soma int    `json:"soma"`
}

// PATENTES são os títulos de cada jogador, pela soma dos níveis. A experiência nunca diminui, então patente conquistada não se perde.
var PATENTES = []Patente{
	{Nome: "Forasteiro", Soma: 6},
	{Nome: "Aprendiz", Soma: 30},
	{Nome: "Andarilho", Soma: 60},
	{Nome: "Veterano", Soma: 110},
	{Nome: "Mestre", Soma: 170},
	{Nome: "Lenda do Vale", Soma: 240},
	{Nome: "Voz do Vale", Soma: 300},
}

// PatenteDaSoma devolve o índice da última patente alcançada, ou -1.
func PatenteDaSoma(soma int) int {
	for i := len(PATENTES) - 1; i >= 0; i-- {
		if soma >= PATENTES[i].Soma {
			return i
		}
	}
	return -1
}

const (
	ESPACOS_MOCHILA           = 60 // unidades carregadas, antes das ampliações
	ESPACOS_POR_ALFORJE       = 20
	CICLO_CONTRATOS           = 24 * 3_600_000
	HORA_DOS_QUADROS          = 6 * 3_600_000 // 6 h em UTC, 3 h da manhã em Brasília
	CONTRATOS_POR_QUADRO      = 3             // um de cada tamanho
	CONTRATOS_ACEITOS         = 3             // em andamento ao mesmo tempo; aceito, não vence
	CONTRATOS_POR_DIA         = 6             // concluídos por dia somando os 9 quadros
	CONTRATOS_GRANDES_POR_DIA = 2             // destes, no máximo 2 de tamanho "Trabalho de fôlego"
	MERCADO_SOMA_MINIMA       = 12            // soma mínima de níveis para anunciar, encomendar ou fechar no mercado
	DuraNoChao                int64 = 10 * 60_000 // o que não coube na mochila, ou foi largado, espera o dono este tempo
	MaxNoChao                       = 20           // montes no chão por personagem
	ESPACOS_COFRE                   = 2000
	PRAZO_ANUNCIO             = 7 * 86_400_000 // anúncios e encomendas vencem em 7 dias; o histórico de preços cobre o mesmo período
	MAX_ANUNCIOS              = 12             // abertos por personagem, somando vendas e encomendas
	JANELA_COMPRA             = 4 * 3_600_000
	CONSERTO                  = 1    // consertar uma peça toda gasta custa esta fração do preço dela
	DURA_GOLPES               = 3000 // golpes dados, recebidos ou coletas até a peça quebrar
	DESGASTE_PESA             = 60   // % de desgaste a partir da qual a peça rende cada vez menos (metade, perto de quebrar)
	DESGASTE_CRITICO          = 90   // % em que a peça está para quebrar: rotinas com o passo consertar largam tudo e vão à forja
)

// PRECO_ALFORJES: cada ampliação custa mais: é o principal ralo de ouro.
var PRECO_ALFORJES = []int{150, 500, 1500, 4000, 10000, 25000}

var TAMANHOS = []string{"Serviço", "Empreitada", "Trabalho de fôlego"}

// MINUTOS_TAMANHO: tempo de rotina no nível do pedido, sem contar a viagem até o quadro.
var MINUTOS_TAMANHO = []int{6, 15, 30}

var BONUS_TAMANHO = []float64{1, 1.15, 1.35}

const TAXA_MERCADO = 0.05 // destruída a cada venda entre jogadores

const PERDA_MORTE = 0.08 // fração do ouro perdida ao cair

type Confianca struct {
	Nome   string  `json:"nome"`
	Pontos int     `json:"pontos"`
	Bonus  float64 `json:"bonus"`
}

// CONFIANCA é quanto cada povoado confia no personagem: abre capítulos da história de lá e melhora o pagamento.
var CONFIANCA = []Confianca{
	{Nome: "Desconhecido", Pontos: 0, Bonus: 0},
	{Nome: "Conhecido", Pontos: 4, Bonus: 0.05},
	{Nome: "De confiança", Pontos: 14, Bonus: 0.1},
	{Nome: "Da casa", Pontos: 32, Bonus: 0.15},
}

// LimiteDeCompra é quanto cada um pode comprar de um item a cada 4 h: ninguém esvazia o mercado sozinho.
func LimiteDeCompra(item string) int {
	tipo := ITENS[item].Tipo
	if tipo == "equipamento" || tipo == "trofeu" {
		return 4
	}
	return 300
}

// LimiteDeCompraDiario é quanto cada um pode comprar de um item desde a virada do dia (06:00 UTC).
func LimiteDeCompraDiario(item string) int {
	tipo := ITENS[item].Tipo
	if tipo == "equipamento" || tipo == "trofeu" {
		return 8
	}
	return 1000
}

// valoresReferencia guarda o valor de referência pré-calculado de cada item do catálogo.
var valoresReferencia = montarValoresReferencia()

func montarValoresReferencia() map[string]int {
	memo := make(map[string]int, len(ITENS))
	visitando := make(map[string]bool)
	var calc func(id string) int
	calc = func(id string) int {
		if v, ok := memo[id]; ok {
			return v
		}
		it, ok := ITENS[id]
		if !ok {
			return 0
		}
		ref := it.Preco
		if it.Loja > ref {
			ref = it.Loja
		}
		if r, tem := RECEITAS[id]; tem && !visitando[id] {
			visitando[id] = true
			forja := r.Ouro
			for ing, n := range r.Ingredientes {
				forja += n * calc(ing)
			}
			delete(visitando, id)
			if forja > ref {
				ref = forja
			}
		}
		memo[id] = ref
		return ref
	}
	for _, id := range ordemItens {
		calc(id)
	}
	return memo
}

// ValorReferencia devolve max(Preco, Loja, custo de forja) do item.
func ValorReferencia(item string) int {
	if v, ok := valoresReferencia[item]; ok {
		return v
	}
	return ITENS[item].Preco
}

// FaixaDePreco devolve os limites [min, max] permitidos para anúncios e encomendas de um item.
// Itens vendidos sem limite na loja da vila (Loja > 0) nunca aceitam preço acima do preço de loja,
// evitando funil de ouro em livro fino acima do preço da mercadora.
func FaixaDePreco(item string) (int, int) {
	it := ITENS[item]
	minP := it.Preco / 2
	if minP < 1 {
		minP = 1
	}
	if it.Loja > 0 {
		maxP := it.Loja
		if maxP < minP {
			maxP = minP
		}
		return minP, maxP
	}
	maxP := 4 * ValorReferencia(item)
	if maxP < 25 {
		maxP = 25
	}
	return minP, maxP
}
