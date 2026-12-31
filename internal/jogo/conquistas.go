// Catálogo de conquistas: só dados e contas puras. Quem conta os feitos e grava é feitos.go.
// Depois de publicada, uma conquista não muda de meta: aposente-a (Situacao) e crie outra, com id novo.
// "Todos" é sempre a lista fechada de uma edição.
//
// Porte fiel de src/conquistas.ts.
package jogo

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Raridade identifica o grau de uma conquista (comum, rara, epica).
type Raridade string

const (
	RaridadeComum Raridade = "comum"
	RaridadeRara  Raridade = "rara"
	RaridadeEpica Raridade = "epica"
)

// InfoRaridade guarda o rótulo e os pontos de uma raridade.
type InfoRaridade struct {
	Nome   string `json:"nome"`
	Pontos int    `json:"pontos"`
}

// RARIDADES mapeia cada raridade para seu nome e pontuação.
var RARIDADES = map[Raridade]InfoRaridade{
	RaridadeComum: {Nome: "Comum", Pontos: 10},
	RaridadeRara:  {Nome: "Rara", Pontos: 35},
	RaridadeEpica: {Nome: "Épica", Pontos: 100},
}

// OrdemRaridades preserva a ordem de declaração.
var OrdemRaridades = []Raridade{RaridadeComum, RaridadeRara, RaridadeEpica}

// RaridadesJSON preserva a ordem exata das chaves no JSON enviado à UI.
type RaridadesJSON struct {
	Comum InfoRaridade `json:"comum"`
	Rara  InfoRaridade `json:"rara"`
	Epica InfoRaridade `json:"epica"`
}

// Familia agrupa conquistas no catálogo e no ranking.
type Familia string

const (
	FamiliaColeta     Familia = "coleta"
	FamiliaCaca       Familia = "caca"
	FamiliaChefes     Familia = "chefes"
	FamiliaOficio     Familia = "oficio"
	FamiliaPericias   Familia = "pericias"
	FamiliaContratos  Familia = "contratos"
	FamiliaExploracao Familia = "exploracao"
	FamiliaColecoes   Familia = "colecoes"
	FamiliaEventos    Familia = "eventos"
	FamiliaMasmorras  Familia = "masmorras"
)

// FAMILIAS mapeia o id de cada família para o nome exibido.
var FAMILIAS = map[Familia]string{
	FamiliaColeta:     "Coleta",
	FamiliaCaca:       "Caça",
	FamiliaChefes:     "Chefes",
	FamiliaOficio:     "Ofício",
	FamiliaPericias:   "Perícias e patentes",
	FamiliaContratos:  "Contratos e histórias",
	FamiliaExploracao: "Exploração",
	FamiliaColecoes:   "Coleções",
	FamiliaEventos:    "Eventos",
	FamiliaMasmorras:  "Masmorras",
}

// OrdemFamilias preserva a ordem de declaração.
var OrdemFamilias = []Familia{
	FamiliaColeta, FamiliaCaca, FamiliaChefes, FamiliaOficio, FamiliaPericias,
	FamiliaContratos, FamiliaExploracao, FamiliaColecoes, FamiliaEventos, FamiliaMasmorras,
}

// FamiliasJSON preserva a ordem exata das chaves no JSON enviado à UI.
type FamiliasJSON struct {
	Coleta     string `json:"coleta"`
	Caca       string `json:"caca"`
	Chefes     string `json:"chefes"`
	Oficio     string `json:"oficio"`
	Pericias   string `json:"pericias"`
	Contratos  string `json:"contratos"`
	Exploracao string `json:"exploracao"`
	Colecoes   string `json:"colecoes"`
	Eventos    string `json:"eventos"`
	Masmorras  string `json:"masmorras"`
}

// Requisito indica o recurso opcional que precisa estar ligado para exibir a conquista.
type Requisito string

const (
	ReqEventos   Requisito = "eventos"
	ReqMasmorras Requisito = "masmorras"
)

// ParteConquista exige que a soma das chaves alcance Meta.
type ParteConquista struct {
	Chaves []string `json:"chaves"`
	Meta   int      `json:"meta"`
}

// Conquista é uma entrada do catálogo imutável da edição.
type Conquista struct {
	ID         string           `json:"id"`
	Familia    Familia          `json:"familia"`
	Cartao     string           `json:"cartao"`
	CartaoNome string           `json:"cartaoNome"`
	Icone      string           `json:"icone"`
	Raridade   *Raridade        `json:"raridade"` // nil: marca, sem raridade, sem pontos e fora da contagem
	Edicao     int              `json:"edicao"`
	Nome       string           `json:"nome"`
	Texto      string           `json:"texto"`
	Partes     []ParteConquista `json:"partes"`
	Situacao   string           `json:"situacao"` // "ativa" | "aposentada"
	Requer     Requisito        `json:"requer,omitempty"`
	Titulo     *string          `json:"titulo,omitempty"` // título liberado no perfil (épicas)
}

// LinhaConquistaDef guarda as três metas e nomes de uma trilha comum/rara/épica.
type LinhaConquistaDef struct {
	Metas [3]int
	Nomes [3]string
}

// JogoOficioDef descreve um conjunto de equipamentos no ofício.
type JogoOficioDef struct {
	Nome  string
	Pecas []string
	Linha LinhaConquistaDef
}

type baseConquista struct {
	familia    Familia
	cartao     string
	cartaoNome string
	icone      string
}

func ptrRaridade(r Raridade) *Raridade { return &r }

func criarConquista(b baseConquista, sufixo string, raridade *Raridade, nome, texto string, partes []ParteConquista, requer Requisito) *Conquista {
	var titulo *string
	if raridade != nil && *raridade == RaridadeEpica {
		t := nome
		titulo = &t
	}
	return &Conquista{
		ID:         b.cartao + "_" + sufixo,
		Familia:    b.familia,
		Cartao:     b.cartao,
		CartaoNome: b.cartaoNome,
		Icone:      b.icone,
		Raridade:   raridade,
		Edicao:     1,
		Nome:       nome,
		Texto:      texto,
		Partes:     partes,
		Situacao:   "ativa",
		Requer:     requer,
		Titulo:     titulo,
	}
}

func trioConquista(b baseConquista, nomes [3]string, metas [3]int, texto func(int) string, partes func(int) []ParteConquista, requer Requisito) []*Conquista {
	out := make([]*Conquista, 3)
	for i := 0; i < 3; i++ {
		out[i] = criarConquista(b, strconv.Itoa(i+1), ptrRaridade(OrdemRaridades[i]), nomes[i], texto(metas[i]), partes(metas[i]), requer)
	}
	return out
}

func umaParte(chaves []string, meta int) []ParteConquista {
	return []ParteConquista{{Chaves: chaves, Meta: meta}}
}

func cadaParte(chaves []string, meta int) []ParteConquista {
	out := make([]ParteConquista, len(chaves))
	for i, c := range chaves {
		out[i] = ParteConquista{Chaves: []string{c}, Meta: meta}
	}
	return out
}

// FormatarIntPTBR formata inteiros com ponto como separador de milhar (ex.: 3.000).
func FormatarIntPTBR(v int) string {
	neg := v < 0
	if neg {
		v = -v
	}
	s := strconv.Itoa(v)
	if len(s) <= 3 {
		if neg {
			return "-" + s
		}
		return s
	}
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	rem := len(s) % 3
	if rem > 0 {
		b.WriteString(s[:rem])
		b.WriteByte('.')
	}
	for i := rem; i < len(s); i += 3 {
		if i > rem {
			b.WriteByte('.')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

// FormatarDecimalPTBR formata número com até 1 casa decimal e vírgula (ex.: 1,5 ou 9).
func FormatarDecimalPTBR(v float64) string {
	r := math.Round(v*10) / 10
	if r == 0 {
		r = 0 // evita -0
	}
	if r == math.Trunc(r) {
		return FormatarIntPTBR(int(r))
	}
	neg := r < 0
	if neg {
		r = -r
	}
	inteiro := int(math.Trunc(r))
	dec := int(math.Round((r - float64(inteiro)) * 10))
	if dec == 10 {
		inteiro++
		dec = 0
	}
	s := FormatarIntPTBR(inteiro)
	if dec != 0 {
		s += "," + strconv.Itoa(dec)
	}
	if neg {
		return "-" + s
	}
	return s
}

func minusculaPT(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	r[0] = unicode.ToLower(r[0])
	return string(r)
}

func produtoNome(k string) string { return minusculaPT(ITENS[k].Nome) }

func ateGrau(l [3][]string, g int) []string {
	var out []string
	for i := 0; i <= g && i < len(l); i++ {
		out = append(out, l[i]...)
	}
	return out
}

// ===== metas da primeira edição ============================================
// Referências simuladas: comum perto de 1h30 de trabalho dedicado, rara perto de 7h30, épica perto de 30h, no nível do alvo.

var ordemColeta = []string{
	"pinheiro", "cobre", "cardume_lambari", "erva_sol",
	"carvalho", "ferro", "cardume_dourado", "flor_noturna",
	"arvore_brasa", "prata_lua", "cardume_lua", "lirio",
	"arvore_cedro", "estelita",
}

// COLETA define as metas e nomes das conquistas de coleta.
var COLETA = map[string]LinhaConquistaDef{
	"pinheiro":        {Metas: [3]int{3000, 15000, 60000}, Nomes: [3]string{"Cheiro de resina", "Clareira aberta", "O Pinheiral lembra"}},
	"cobre":           {Metas: [3]int{3000, 15000, 60000}, Nomes: [3]string{"Primeira faísca", "Veio aberto", "Pedreira acordada"}},
	"cardume_lambari": {Metas: [3]int{3000, 15000, 60000}, Nomes: [3]string{"Linha na água", "Margem cheia", "Espelho sem fundo"}},
	"erva_sol":        {Metas: [3]int{3000, 15000, 60000}, Nomes: [3]string{"Punhado de sol", "Canteiro inteiro", "Verão guardado"}},
	"carvalho":        {Metas: [3]int{2000, 10000, 40000}, Nomes: [3]string{"Casca grossa", "Cem anéis", "O bosque cede"}},
	"ferro":           {Metas: [3]int{2000, 10000, 40000}, Nomes: [3]string{"Mão calejada", "Galeria funda", "Montanha oca"}},
	"cardume_dourado": {Metas: [3]int{2000, 10000, 40000}, Nomes: [3]string{"Brilho no anzol", "Cardume cercado", "Rio de ouro"}},
	"flor_noturna":    {Metas: [3]int{2000, 10000, 40000}, Nomes: [3]string{"Colheita às escuras", "Noite em flor", "O brejo sussurra seu nome"}},
	"arvore_brasa":    {Metas: [3]int{1500, 7500, 30000}, Nomes: [3]string{"Lenha que não apaga", "Braseiro", "Coração de brasa"}},
	"prata_lua":       {Metas: [3]int{1500, 7500, 30000}, Nomes: [3]string{"Lua na pedra", "Quarto crescente", "Lua cheia"}},
	"cardume_lua":     {Metas: [3]int{2000, 10000, 40000}, Nomes: [3]string{"Maré baixa", "Maré alta", "A lua mordeu a isca"}},
	"lirio":           {Metas: [3]int{2000, 10000, 40000}, Nomes: [3]string{"Sal nos dedos", "Jardim de sal", "Mar de lírios"}},
	"arvore_cedro":    {Metas: [3]int{1200, 6000, 24000}, Nomes: [3]string{"Neve nos ombros", "Mata branca", "O silêncio dos cedros"}},
	"estelita":        {Metas: [3]int{1200, 6000, 24000}, Nomes: [3]string{"Caco de estrela", "Céu minerado", "Constelação"}},
}

var ordemCaca = []string{
	"rato", "gosma", "lobo", "aranha", "goblin", "arqueiro",
	"esqueleto", "urso", "rondante", "golem",
	"caranguejo", "lobo_branco", "golem_gelo",
}

// CACA define as metas e nomes das conquistas de caça.
var CACA = map[string]LinhaConquistaDef{
	"rato":        {Metas: [3]int{2000, 10000, 40000}, Nomes: [3]string{"Paiol fechado", "Terror do paiol", "Nem migalha sobrou"}},
	"gosma":       {Metas: [3]int{1000, 5000, 20000}, Nomes: [3]string{"Passo pegajoso", "Fora do compasso", "O último pulo"}},
	"lobo":        {Metas: [3]int{800, 4000, 16000}, Nomes: [3]string{"Olhos na trilha", "Contra a matilha", "A matilha recua"}},
	"aranha":      {Metas: [3]int{450, 2250, 9000}, Nomes: [3]string{"Fio cortado", "Estrada limpa", "Tear vazio"}},
	"goblin":      {Metas: [3]int{600, 3000, 12000}, Nomes: [3]string{"Briga de acampamento", "Acampamento em alerta", "Sem tambores"}},
	"arqueiro":    {Metas: [3]int{600, 3000, 12000}, Nomes: [3]string{"Flecha desviada", "Aljava vazia", "Nenhuma flecha a mais"}},
	"esqueleto":   {Metas: [3]int{350, 1750, 7000}, Nomes: [3]string{"Descanso devido", "Ronda desfeita", "Sétima cinza"}},
	"urso":        {Metas: [3]int{300, 1500, 6000}, Nomes: [3]string{"Abraço recusado", "Senhor da grota", "Grota sem rugido"}},
	"rondante":    {Metas: [3]int{300, 1500, 6000}, Nomes: [3]string{"Vulto na bruma", "Bruma rasgada", "Quem ronda agora"}},
	"golem":       {Metas: [3]int{250, 1250, 5000}, Nomes: [3]string{"Pedra contra pedra", "Pedreiro ao contrário", "Expediente encerrado"}},
	"caranguejo":  {Metas: [3]int{200, 1000, 4000}, Nomes: [3]string{"Casca dura", "Quebra-couraça", "Costa conquistada"}},
	"lobo_branco": {Metas: [3]int{100, 500, 2000}, Nomes: [3]string{"Rastro na neve", "Uivo distante", "O dono voltou"}},
	"golem_gelo":  {Metas: [3]int{75, 375, 1500}, Nomes: [3]string{"Gelo rachado", "Degelo", "Primavera à força"}},
}

var ordemProdutos = []string{
	"barra_cobre", "barra_ferro", "barra_lua", "barra_estelar",
	"lambari_assado", "pocao_vida", "dourado_assado", "peixe_lua_assado", "elixir",
}

// PRODUTOS define as metas e nomes das conquistas de ofício por produto.
var PRODUTOS = map[string]LinhaConquistaDef{
	"barra_cobre":      {Metas: [3]int{800, 4000, 16000}, Nomes: [3]string{"Forja acesa", "Rubro constante", "Rio de cobre"}},
	"barra_ferro":      {Metas: [3]int{600, 3000, 12000}, Nomes: [3]string{"Martelo firme", "Bigorna gasta", "Ferro sem fim"}},
	"barra_lua":        {Metas: [3]int{400, 2000, 8000}, Nomes: [3]string{"Prata derretida", "Luar em barras", "Cofre da lua"}},
	"barra_estelar":    {Metas: [3]int{300, 1500, 6000}, Nomes: [3]string{"Estrela fundida", "Céu na forja", "Forja celeste"}},
	"lambari_assado":   {Metas: [3]int{1200, 6000, 24000}, Nomes: [3]string{"Cheiro de brasa", "Fogueira cheia", "Banquete do vale"}},
	"pocao_vida":       {Metas: [3]int{400, 2000, 8000}, Nomes: [3]string{"Primeiro frasco", "Prateleira vermelha", "Boticário do vale"}},
	"dourado_assado":   {Metas: [3]int{1000, 5000, 20000}, Nomes: [3]string{"Ponto certo", "Mesa farta", "Ninguém com fome"}},
	"peixe_lua_assado": {Metas: [3]int{1000, 5000, 20000}, Nomes: [3]string{"Ceia ao luar", "Cozinha da costa", "Mestre-cuca da maré"}},
	"elixir":           {Metas: [3]int{400, 2000, 8000}, Nomes: [3]string{"Gota de sal", "Alambique", "Essência do mar"}},
}

var pecasOficio = []string{"espada", "cota", "machado", "picareta", "vara", "foice"}

func mapearPecas(sufixo string) []string {
	out := make([]string, len(pecasOficio))
	for i, p := range pecasOficio {
		out[i] = p + "_" + sufixo
	}
	return out
}

var ordemJogos = []string{"ferro", "lua", "estelar"}

// JOGOS define as conquistas de fabricação de conjuntos de equipamento.
var JOGOS = map[string]JogoOficioDef{
	"ferro": {
		Nome:  "Peças de ferro",
		Pecas: mapearPecas("ferro"),
		Linha: LinhaConquistaDef{Metas: [3]int{30, 150, 600}, Nomes: [3]string{"Aprendiz de ferreiro", "Ferreiro da vila", "Arsenal de ferro"}},
	},
	"lua": {
		Nome:  "Peças de prata-lua",
		Pecas: mapearPecas("lua"),
		Linha: LinhaConquistaDef{Metas: [3]int{10, 40, 150}, Nomes: [3]string{"Fio de prata", "Oficina da lua", "Armeiro da lua"}},
	},
	"estelar": {
		Nome:  "Peças de estelita",
		Pecas: mapearPecas("estelar"),
		Linha: LinhaConquistaDef{Metas: [3]int{3, 12, 40}, Nomes: [3]string{"Primeira estrela forjada", "Mãos de estrela", "Armeiro das estrelas"}},
	},
}

// LIVRO lista as receitas da primeira edição em três faixas de nível de ofício.
var LIVRO = [3][]string{
	{"barra_cobre", "lambari_assado", "gibao_couro", "espada_cobre", "manto_seda", "barra_ferro", "pocao_vida", "machado_ferro", "picareta_ferro", "vara_ferro", "foice_ferro", "espada_ferro", "dourado_assado", "cota_ferro"},
	{"barra_lua", "machado_lua", "picareta_lua", "vara_lua", "foice_lua", "espada_lua", "cota_lua"},
	{"peixe_lua_assado", "elixir", "barra_estelar", "machado_estelar", "picareta_estelar", "vara_estelar", "foice_estelar", "espada_estelar", "cota_estelar"},
}

var ordemNiveis = []string{"combate", "corte", "mineracao", "pesca", "coleta", "oficio"}

// NIVEIS define os nomes das conquistas de nível por perícia.
var NIVEIS = map[string][3]string{
	"combate":   {"Punho firme", "Lâmina conhecida", "Braço do vale"},
	"corte":     {"Bom de machado", "Lenhador", "Senhor das matas"},
	"mineracao": {"Bom de picareta", "Mineiro", "Coração da montanha"},
	"pesca":     {"Bom de vara", "Pescador", "Senhor das águas"},
	"coleta":    {"Bom de foice", "Herborista", "Guardião dos jardins"},
	"oficio":    {"Bom de bancada", "Artesão", "Mestre do ofício"},
}

// LUGARES_1 e REGIOES_1 são as listas fechadas da primeira edição.
var LUGARES_1 = []string{
	"vila", "prado", "pinheiral", "pedreira", "lago", "bosque", "brejo",
	"acampamento", "grota", "minas", "ruinas", "costa", "picos",
	"moinho", "porteira", "ladeira", "atalaia", "pouso", "salina", "abrigo",
}

var REGIOES_1 = LUGARES_1[1:13]

var bestiario1 = [3][]string{
	{"rato", "gosma", "lobo", "aranha", "goblin", "arqueiro"},
	{"esqueleto", "urso", "rondante", "golem"},
	{"caranguejo", "lobo_branco", "golem_gelo"},
}

var natureza1 = [3][]string{
	{"pinheiro", "cobre", "cardume_lambari", "erva_sol"},
	{"carvalho", "ferro", "cardume_dourado", "flor_noturna", "arvore_brasa", "prata_lua"},
	{"cardume_lua", "lirio", "arvore_cedro", "estelita"},
}

var chefes1 = []string{"guardiao", "soberano"}

// DEPOIS_DA_1 é o conteúdo que chegou com a primeira edição já publicada. Não tem conquista, para não mudar as
// metas de quem já começou, mas a contagem fica guardada para a próxima edição.
var DEPOIS_DA_1 = map[string]bool{
	"coleta:arvore_aroeira": true, "coleta:hulha": true, "coleta:cardume_tucunare": true, "coleta:arnica": true,
	"feito:barra_aco": true, "feito:tucunare_assado": true, "feito:tonico": true,
	"feito:machado_aco": true, "feito:picareta_aco": true, "feito:vara_aco": true, "feito:foice_aco": true,
	// Expansão 3/3 (Fenda do Sino, Fundição Velha e Tier 5 Ecolita): contadores gravados para a próxima edição.
	"coleta:arvore_sino": true, "coleta:ecolita": true, "coleta:cardume_eco": true, "coleta:flor_eco": true,
	"feito:peixe_eco_assado": true, "feito:elixir_eco": true, "feito:barra_eco": true,
	"feito:machado_eco": true, "feito:picareta_eco": true, "feito:vara_eco": true, "feito:foice_eco": true,
	"feito:espada_eco": true, "feito:cota_eco": true,
	"abate:cao_cinza": true, "abate:colosso_sino": true, "vitoria:eco_sino": true,
	"lugar:fenda": true, "lugar:fundicao_velha": true, "regiao:fenda": true,
}

// SEGUNDOS_NO_LUGAR é a permanência que torna um lugar conhecido.
const SEGUNDOS_NO_LUGAR = 120

// CONQUISTAS contém todo o catálogo (170 da primeira edição + 10 futuras).
var CONQUISTAS = montarConquistas()

// POR_ID permite acesso rápido a uma conquista pelo id.
var POR_ID = montarPorID(CONQUISTAS)

func montarPorID(lista []*Conquista) map[string]*Conquista {
	m := make(map[string]*Conquista, len(lista))
	for _, c := range lista {
		m[c.ID] = c
	}
	return m
}

func montarConquistas() []*Conquista {
	var l []*Conquista
	for _, k := range ordemColeta {
		def := COLETA[k]
		rec := RECURSOS[k]
		l = append(l, trioConquista(
			baseConquista{familia: FamiliaColeta, cartao: "coleta_" + k, cartaoNome: rec.Nome, icone: rec.Item},
			def.Nomes, def.Metas,
			func(m int) string {
				return fmt.Sprintf("Tire %s unidades de %s da natureza.", FormatarIntPTBR(m), produtoNome(rec.Item))
			},
			func(m int) []ParteConquista { return umaParte([]string{"coleta:" + k}, m) },
			"",
		)...)
	}
	for _, k := range ordemCaca {
		def := CACA[k]
		cri := CRIATURAS[k]
		l = append(l, trioConquista(
			baseConquista{familia: FamiliaCaca, cartao: "caca_" + k, cartaoNome: cri.Nome, icone: "c:" + k},
			def.Nomes, def.Metas,
			func(m int) string { return fmt.Sprintf("Vença %s vezes: %s.", FormatarIntPTBR(m), cri.Nome) },
			func(m int) []ParteConquista { return umaParte([]string{"abate:" + k}, m) },
			"",
		)...)
	}

	g := baseConquista{familia: FamiliaChefes, cartao: "chefe_guardiao", cartaoNome: CRIATURAS["guardiao"].Nome, icone: "c:guardiao"}
	s := baseConquista{familia: FamiliaChefes, cartao: "chefe_soberano", cartaoNome: CRIATURAS["soberano"].Nome, icone: "c:soberano"}
	l = append(l,
		criarConquista(g, "1", ptrRaridade(RaridadeRara), "Quem assume o turno", "Vença o Guardião de Cinzas pela primeira vez.", umaParte([]string{"vitoria:guardiao"}, 1), ""),
		criarConquista(g, "de_pe", ptrRaridade(RaridadeRara), "Turno sem baixa", "Vença o Guardião de Cinzas sem cair na luta.", umaParte([]string{"de_pe:guardiao"}, 1), ""),
		criarConquista(g, "2", ptrRaridade(RaridadeRara), "Vigia das Cinzas", "Vença o Guardião de Cinzas 30 vezes.", umaParte([]string{"vitoria:guardiao"}, 30), ""),
		criarConquista(g, "3", ptrRaridade(RaridadeEpica), "O último anel", "Vença o Guardião de Cinzas 100 vezes.", umaParte([]string{"vitoria:guardiao"}, 100), ""),
		criarConquista(s, "1", ptrRaridade(RaridadeEpica), "Escutem, começou de novo", "Vença o Soberano do Inverno pela primeira vez.", umaParte([]string{"vitoria:soberano"}, 1), ""),
		criarConquista(s, "de_pe", ptrRaridade(RaridadeEpica), "De pé na neve", "Vença o Soberano do Inverno sem cair na luta.", umaParte([]string{"de_pe:soberano"}, 1), ""),
		criarConquista(s, "2", ptrRaridade(RaridadeEpica), "Inverno sem fim", "Vença o Soberano do Inverno 60 vezes.", umaParte([]string{"vitoria:soberano"}, 60), ""),
		criarConquista(
			baseConquista{familia: FamiliaChefes, cartao: "chefes_edicao", cartaoNome: "Chefes do vale, primeira edição", icone: "coroa"},
			"1", ptrRaridade(RaridadeEpica), "Duas coroas",
			"Vença os dois chefes da primeira edição: o Guardião de Cinzas e o Soberano do Inverno.",
			cadaParte(prefixar("vitoria:", chefes1), 1), "",
		),
	)

	for _, k := range ordemProdutos {
		def := PRODUTOS[k]
		l = append(l, trioConquista(
			baseConquista{familia: FamiliaOficio, cartao: "oficio_" + k, cartaoNome: ITENS[k].Nome, icone: k},
			def.Nomes, def.Metas,
			func(m int) string { return fmt.Sprintf("Faça %s unidades de %s.", FormatarIntPTBR(m), produtoNome(k)) },
			func(m int) []ParteConquista { return umaParte([]string{"feito:" + k}, m) },
			"",
		)...)
	}
	for _, k := range ordemJogos {
		j := JOGOS[k]
		chaves := prefixar("feito:", j.Pecas)
		l = append(l, trioConquista(
			baseConquista{familia: FamiliaOficio, cartao: "oficio_pecas_" + k, cartaoNome: j.Nome, icone: j.Pecas[0]},
			j.Linha.Nomes, j.Linha.Metas,
			func(m int) string {
				return fmt.Sprintf("Faça %s %s, de qualquer tipo.", FormatarIntPTBR(m), minusculaPT(j.Nome))
			},
			func(m int) []ParteConquista { return umaParte(chaves, m) },
			"",
		)...)
	}
	livroBase := baseConquista{familia: FamiliaOficio, cartao: "oficio_livro", cartaoNome: "Livro de receitas", icone: "ui_oficio"}
	nomesLivro := [3]string{"Caderno de receitas", "Livro manchado", "Livro completo"}
	for i, nome := range nomesLivro {
		r := ateGrau(LIVRO, i)
		l = append(l, criarConquista(
			livroBase, strconv.Itoa(i+1), ptrRaridade(OrdemRaridades[i]), nome,
			fmt.Sprintf("Faça ao menos uma vez cada uma destas %d receitas.", len(r)),
			cadaParte(prefixar("feito:", r), 1), "",
		))
	}

	for _, k := range ordemNiveis {
		nomes := NIVEIS[k]
		rot := PERICIAS[k]
		l = append(l, trioConquista(
			baseConquista{familia: FamiliaPericias, cartao: "nivel_" + k, cartaoNome: rot, icone: "ui_pericias"},
			nomes, [3]int{15, 25, 40},
			func(m int) string { return fmt.Sprintf("Chegue ao nível %d em %s.", m, rot) },
			func(m int) []ParteConquista { return umaParte([]string{"nivel:" + k}, m) },
			"",
		)...)
	}
	patenteNomes := map[int]string{110: "Veterano", 170: "Mestre", 240: "Lenda do Vale"}
	l = append(l, trioConquista(
		baseConquista{familia: FamiliaPericias, cartao: "patente", cartaoNome: "Patente", icone: "ui_perfil"},
		[3]string{"Rosto conhecido", "Palavra de mestre", "Lenda viva"}, [3]int{110, 170, 240},
		func(m int) string {
			return fmt.Sprintf("Chegue à patente %s, com soma %d dos níveis.", patenteNomes[m], m)
		},
		func(m int) []ParteConquista { return umaParte([]string{"soma"}, m) },
		"",
	)...)

	cb := func(cartao, cartaoNome string) baseConquista {
		return baseConquista{familia: FamiliaContratos, cartao: cartao, cartaoNome: cartaoNome, icone: "ui_contratos"}
	}
	l = append(l, trioConquista(cb("contratos", "Contratos cumpridos"),
		[3]string{"Palavra cumprida", "Braço de confiança", "Trezentas palavras"}, [3]int{15, 75, 300},
		func(m int) string { return fmt.Sprintf("Entregue %d contratos.", m) },
		func(m int) []ParteConquista { return umaParte([]string{"contrato"}, m) }, "")...)
	l = append(l, trioConquista(cb("folego", "Trabalhos de fôlego"),
		[3]string{"Dia puxado", "Sem descanso", "Fôlego de ferro"}, [3]int{5, 25, 100},
		func(m int) string { return fmt.Sprintf("Entregue %d contratos do tamanho Trabalho de fôlego.", m) },
		func(m int) []ParteConquista { return umaParte([]string{"contrato:folego"}, m) }, "")...)
	l = append(l, trioConquista(cb("capitulos", "Histórias do vale"),
		[3]string{"Bom ouvinte", "Quem conta um conto", "O vale inteiro numa voz"}, [3]int{8, 16, 26},
		func(m int) string { return fmt.Sprintf("Conclua %d capítulos das histórias dos quadros.", m) },
		func(m int) []ParteConquista { return umaParte([]string{"capitulo"}, m) }, "")...)
	l = append(l, trioConquista(cb("casa", "Confiança"),
		[3]string{"Uma cadeira à mesa", "Quatro portas abertas", "Casa em todo lugar"}, [3]int{1, 4, 8},
		func(m int) string {
			pal := "quadros"
			if m == 1 {
				pal = "quadro"
			}
			return fmt.Sprintf("Seja “Da casa” em %d %s.", m, pal)
		},
		func(m int) []ParteConquista { return umaParte([]string{"casa"}, m) }, "")...)

	xb := func(cartao, cartaoNome string) baseConquista {
		return baseConquista{familia: FamiliaExploracao, cartao: cartao, cartaoNome: cartaoNome, icone: "ui_mapa"}
	}
	l = append(l,
		criarConquista(xb("lugares", "Lugares do vale"), "1", ptrRaridade(RaridadeComum), "Pé na estrada",
			"Conheça os 20 lugares do vale. Fique 2 minutos em cada um, sem contar o tempo caído.",
			cadaParte(prefixar("lugar:", LUGARES_1), SEGUNDOS_NO_LUGAR), ""),
		criarConquista(xb("quadrantes", "Cantos do vale"), "1", ptrRaridade(RaridadeRara), "Palmo a palmo",
			"Pise em 380 quadrantes diferentes do mapa. Cada um tem 8 por 8 casas.",
			umaParte([]string{"quadrante"}, 380), ""),
		criarConquista(xb("raizes", "Trabalho em cada região"), "1", ptrRaridade(RaridadeEpica), "Raízes em toda parte",
			"Faça 2.000 coletas ou caçadas válidas em cada uma das 12 regiões fora da vila.",
			cadaParte(prefixar("regiao:", REGIOES_1), 2000), ""),
	)

	bb := baseConquista{familia: FamiliaColecoes, cartao: "bestiario", cartaoNome: "Bestiário", icone: "c:lobo"}
	ab := baseConquista{familia: FamiliaColecoes, cartao: "natureza", cartaoNome: "Natureza", icone: "flor_noturna"}
	bestiario3 := append(cadaParte(prefixar("abate:", ateGrau(bestiario1, 2)), 300), cadaParte(prefixar("vitoria:", chefes1), 1)...)
	l = append(l,
		criarConquista(bb, "1", ptrRaridade(RaridadeComum), "Caderno de campo",
			"Vença 200 vezes cada uma das 6 criaturas até o nível 13.",
			cadaParte(prefixar("abate:", ateGrau(bestiario1, 0)), 200), ""),
		criarConquista(bb, "2", ptrRaridade(RaridadeRara), "Naturalista",
			"Vença 200 vezes cada uma das 10 criaturas até o nível 22.",
			cadaParte(prefixar("abate:", ateGrau(bestiario1, 1)), 200), ""),
		criarConquista(bb, "3", ptrRaridade(RaridadeEpica), "Bestiário completo",
			"Vença 300 vezes cada uma das 13 criaturas da primeira edição e, uma vez, cada um dos 2 chefes.",
			bestiario3, ""),
		criarConquista(ab, "1", ptrRaridade(RaridadeComum), "Cesta variada",
			"Tire da natureza 750 de cada um dos 4 recursos iniciais.",
			cadaParte(prefixar("coleta:", ateGrau(natureza1, 0)), 750), ""),
		criarConquista(ab, "2", ptrRaridade(RaridadeRara), "Despensa do vale",
			"Tire da natureza 1.000 de cada um dos 10 recursos da primeira edição até o nível 20.",
			cadaParte(prefixar("coleta:", ateGrau(natureza1, 1)), 1000), ""),
		criarConquista(ab, "3", ptrRaridade(RaridadeEpica), "Um pouco de tudo, e muito",
			"Tire da natureza 3.000 de cada um dos 14 recursos da primeira edição.",
			cadaParte(prefixar("coleta:", ateGrau(natureza1, 2)), 3000), ""),
	)

	// Futuras (eventos e masmorras)
	alfa := baseConquista{familia: FamiliaEventos, cartao: "evento_lobo_alfa", cartaoNome: "Lobo Alfa", icone: "presa"}
	prado := baseConquista{familia: FamiliaEventos, cartao: "evento_invasao_prado", cartaoNome: "Invasão do Prado", icone: "erva_sol"}
	cofre := baseConquista{familia: FamiliaMasmorras, cartao: "masmorra_cofre_cinzas", cartaoNome: "Cofre das Cinzas", icone: "coroa"}
	covil := baseConquista{familia: FamiliaMasmorras, cartao: "masmorra_covil_raizes", cartaoNome: "Covil das Raízes", icone: "madeira_brasa"}
	mina := baseConquista{familia: FamiliaMasmorras, cartao: "masmorra_mina_congelada", cartaoNome: "Mina Congelada", icone: "nucleo_gelo"}
	l = append(l, trioConquista(alfa,
		[3]string{"Quem uiva por último", "Matilha de um só", "O bosque obedece"}, [3]int{1, 25, 100},
		func(m int) string {
			if m == 1 {
				return "Vença o Lobo Alfa com participação válida."
			}
			return fmt.Sprintf("Vença o Lobo Alfa %d vezes com participação válida.", m)
		},
		func(m int) []ParteConquista { return umaParte([]string{"evento:lobo_alfa"}, m) }, ReqEventos)...)
	l = append(l, trioConquista(prado,
		[3]string{"Mourão em pé", "Cerca do Seu Nico", "O Prado não cai"}, [3]int{1, 15, 60},
		func(m int) string {
			if m == 1 {
				return "Vença uma Invasão do Prado com participação válida."
			}
			return fmt.Sprintf("Vença %d Invasões do Prado com participação válida.", m)
		},
		func(m int) []ParteConquista { return umaParte([]string{"evento:invasao_prado"}, m) }, ReqEventos)...)
	l = append(l,
		criarConquista(covil, "tentativa", nil, "Boca do Covil",
			"Vá até o fim do Covil das Raízes com participação válida, mesmo perdendo.",
			umaParte([]string{"tentativa:covil_raizes"}, 1), ReqMasmorras),
		criarConquista(covil, "1", ptrRaridade(RaridadeRara), "Fundo do Covil",
			"Conclua o Covil das Raízes pela primeira vez.",
			umaParte([]string{"masmorra:covil_raizes"}, 1), ReqMasmorras),
		criarConquista(covil, "2", ptrRaridade(RaridadeRara), "Raiz por raiz",
			"Conclua o Covil das Raízes 10 vezes. Valem até 2 por dia.",
			umaParte([]string{"masmorra:covil_raizes"}, 10), ReqMasmorras),
		criarConquista(covil, "3", ptrRaridade(RaridadeEpica), "O que cresce no escuro",
			"Conclua o Covil das Raízes 50 vezes. Valem até 2 por dia.",
			umaParte([]string{"masmorra:covil_raizes"}, 50), ReqMasmorras),
		criarConquista(cofre, "tentativa", nil, "Do lado de dentro",
			"Vá até o fim do Cofre das Cinzas com participação válida, mesmo perdendo.",
			umaParte([]string{"tentativa:cofre_cinzas"}, 1), ReqMasmorras),
		criarConquista(cofre, "1", ptrRaridade(RaridadeRara), "A conta fechou",
			"Conclua o Cofre das Cinzas pela primeira vez.",
			umaParte([]string{"masmorra:cofre_cinzas"}, 1), ReqMasmorras),
		criarConquista(cofre, "2", ptrRaridade(RaridadeRara), "Prova dos nove",
			"Conclua o Cofre das Cinzas 10 vezes. Valem até 2 por dia.",
			umaParte([]string{"masmorra:cofre_cinzas"}, 10), ReqMasmorras),
		criarConquista(cofre, "3", ptrRaridade(RaridadeEpica), "Tesouro de Toada",
			"Conclua o Cofre das Cinzas 50 vezes. Valem até 2 por dia.",
			umaParte([]string{"masmorra:cofre_cinzas"}, 50), ReqMasmorras),
		criarConquista(mina, "tentativa", nil, "Fim da linha",
			"Vá até o fim da Mina Congelada com participação válida, mesmo perdendo.",
			umaParte([]string{"tentativa:mina_congelada"}, 1), ReqMasmorras),
		criarConquista(mina, "1", ptrRaridade(RaridadeRara), "Luz acesa",
			"Conclua a Mina Congelada pela primeira vez.",
			umaParte([]string{"masmorra:mina_congelada"}, 1), ReqMasmorras),
		criarConquista(mina, "2", ptrRaridade(RaridadeRara), "Turno da noite",
			"Conclua a Mina Congelada 10 vezes. Valem até 2 por dia.",
			umaParte([]string{"masmorra:mina_congelada"}, 10), ReqMasmorras),
		criarConquista(mina, "3", ptrRaridade(RaridadeEpica), "Quem volta da montanha",
			"Conclua a Mina Congelada 50 vezes. Valem até 2 por dia.",
			umaParte([]string{"masmorra:mina_congelada"}, 50), ReqMasmorras),
	)
	return l
}

func prefixar(pref string, lista []string) []string {
	out := make([]string, len(lista))
	for i, s := range lista {
		out[i] = pref + s
	}
	return out
}

// AssinaturaConquista identifica as metas de uma conquista publicada.
func AssinaturaConquista(c *Conquista) string {
	partes := make([]string, len(c.Partes))
	for i, p := range c.Partes {
		ch := append([]string(nil), p.Chaves...)
		sort.Strings(ch)
		partes[i] = fmt.Sprintf("%s>=%d", strings.Join(ch, "+"), p.Meta)
	}
	sort.Strings(partes)
	return strings.Join(partes, " & ")
}

// PontosDeConquista devolve a pontuação atual da conquista (0 para marcas).
func PontosDeConquista(c *Conquista) int {
	if c == nil || c.Raridade == nil {
		return 0
	}
	return RARIDADES[*c.Raridade].Pontos
}

// RotuloConquista devolve o nome exibido para uma chave de contador.
func RotuloConquista(chave string) string {
	tipo, k, ok := strings.Cut(chave, ":")
	if !ok {
		return ""
	}
	switch tipo {
	case "coleta":
		if r, ok := RECURSOS[k]; ok {
			return r.Nome
		}
		return k
	case "abate", "vitoria", "de_pe":
		if c, ok := CRIATURAS[k]; ok {
			return c.Nome
		}
		return k
	case "feito":
		if it, ok := ITENS[k]; ok {
			return it.Nome
		}
		return k
	case "lugar", "regiao":
		for _, l := range LUGARES {
			if l.ID == k {
				return l.Nome
			}
		}
		return k
	default:
		return ""
	}
}

// ===== modos ================================================================

// Parcelas representa [h, r, a, x, s] de um feito ou conquista.
type Parcelas [5]float64

// ModoConquista indica o modo dominante de obtenção.
type ModoConquista string

const (
	ModoConqH ModoConquista = "h"
	ModoConqR ModoConquista = "r"
	ModoConqA ModoConquista = "a"
	ModoConqX ModoConquista = "x"
	ModoConqS ModoConquista = "s"
)

// MODOS_CONQUISTA mapeia cada modo ao rótulo exibido.
var MODOS_CONQUISTA = map[ModoConquista]string{
	ModoConqH: "Manual",
	ModoConqR: "Rotina",
	ModoConqA: "Agente de IA",
	ModoConqX: "Misto",
	ModoConqS: "Antes do registro",
}

// OrdemModosConquista preserva a ordem posicional [h, r, a, x, s].
var OrdemModosConquista = []ModoConquista{ModoConqH, ModoConqR, ModoConqA, ModoConqX, ModoConqS}

// ModosConquistaJSON preserva a ordem exata das chaves no JSON enviado à UI
// (web/conquistas.js indexa Object.keys(catalogo.modos) em paralelo a i.modos).
type ModosConquistaJSON struct {
	H string `json:"h"`
	R string `json:"r"`
	A string `json:"a"`
	X string `json:"x"`
	S string `json:"s"`
}

// DOMINIO é a fração mínima (90%) para um comando ser considerado dominante.
const DOMINIO = 0.9

var comandosDominio = [3]string{"h", "r", "a"}

// Dominante retorna "h", "r", "a" se o comando atingiu >= 90% do total, ou "".
func Dominante(l []float64, total float64) string {
	if !(total > 0) {
		return ""
	}
	for i, cmd := range comandosDominio {
		if i < len(l) && l[i]/total >= DOMINIO-1e-9 {
			return cmd
		}
	}
	return ""
}

// ModoDas devolve o modo dominante das parcelas; acima de 10% sem registro vira 's'.
func ModoDas(p Parcelas) ModoConquista {
	t := p[0] + p[1] + p[2] + p[3] + p[4]
	if !(t > 0) || p[4]/t > 1-DOMINIO+1e-9 {
		return ModoConqS
	}
	if d := Dominante(p[:], t); d != "" {
		return ModoConquista(d)
	}
	return ModoConqX
}

// ===== ranking ==============================================================

// Desbloqueio é uma linha bruta da tabela conquistas para classificação.
type Desbloqueio struct {
	Conta int64
	ID    string
	Em    int64
	Modo  ModoConquista
}

// FiltroRankingConquistas define a ordem e filtros do ranking de conquistas.
type FiltroRankingConquistas struct {
	Ordem    string // "" | "total" | "pontos"
	Modo     ModoConquista
	Familia  Familia
	Raridade Raridade
}

// PosicaoConquistas é uma linha pública do ranking (Conta é omitido no JSON).
type PosicaoConquistas struct {
	Conta  int64  `json:"-"`
	Pos    int    `json:"pos"`
	Nome   string `json:"nome"`
	Total  int    `json:"total"`
	Pontos int    `json:"pontos"`
	Epicas int    `json:"epicas"`
	Raras  int    `json:"raras"`
	Comuns int    `json:"comuns"`
}

// ClassificarConquistas ordena jogadores por quantidade ou pontos, com empate e desempate por chegada.
func ClassificarConquistas(todos []Desbloqueio, nomes map[int64]string, f FiltroRankingConquistas) []PosicaoConquistas {
	type acum struct {
		p      PosicaoConquistas
		ultimo int64
	}
	porConta := map[int64]*acum{}
	for _, d := range todos {
		c := POR_ID[d.ID]
		nome, temNome := nomes[d.Conta]
		if c == nil || c.Raridade == nil || !temNome {
			continue
		}
		if f.Modo != "" && d.Modo != f.Modo {
			continue
		}
		if f.Familia != "" && c.Familia != f.Familia {
			continue
		}
		if f.Raridade != "" && *c.Raridade != f.Raridade {
			continue
		}
		a := porConta[d.Conta]
		if a == nil {
			a = &acum{p: PosicaoConquistas{Conta: d.Conta, Nome: nome}}
			porConta[d.Conta] = a
		}
		a.p.Total++
		a.p.Pontos += PontosDeConquista(c)
		switch *c.Raridade {
		case RaridadeEpica:
			a.p.Epicas++
		case RaridadeRara:
			a.p.Raras++
		case RaridadeComum:
			a.p.Comuns++
		}
		if d.Em > a.ultimo {
			a.ultimo = d.Em
		}
	}
	type item struct {
		a *acum
		k [4]int64
	}
	chave := func(a *acum) [4]int64 {
		if f.Ordem == "pontos" {
			return [4]int64{int64(a.p.Pontos), int64(a.p.Epicas), int64(a.p.Raras), -a.ultimo}
		}
		return [4]int64{int64(a.p.Total), int64(a.p.Pontos), -a.ultimo, 0}
	}
	comparar := func(a, b [4]int64) int {
		for i := 0; i < 4; i++ {
			if a[i] != b[i] {
				if b[i] > a[i] {
					return 1
				}
				return -1
			}
		}
		return 0
	}
	lista := make([]item, 0, len(porConta))
	for _, a := range porConta {
		lista = append(lista, item{a: a, k: chave(a)})
	}
	sort.Slice(lista, func(i, j int) bool {
		if cmp := comparar(lista[i].k, lista[j].k); cmp != 0 {
			return cmp < 0
		}
		return lista[i].a.p.Conta < lista[j].a.p.Conta
	})
	out := make([]PosicaoConquistas, len(lista))
	for i := range lista {
		if i > 0 && comparar(lista[i-1].k, lista[i].k) == 0 {
			lista[i].a.p.Pos = lista[i-1].a.p.Pos
		} else {
			lista[i].a.p.Pos = i + 1
		}
		out[i] = lista[i].a.p
	}
	return out
}
