// Simulação autoritativa do vale. Ninguém fora deste arquivo altera o estado do jogo.
// Todo o tempo vem de m.Agora, então os testes podem acelerar o relógio.
//
// Porte fiel de src/mundo.ts.
package jogo

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// TICK é o intervalo do laço, em milissegundos.
const TICK = 50

const (
	PASSO          = 200
	PASSO_DIAGONAL = 300
	GOLPE          = 1200
	GOLPE_CRIATURA = 1600
)

const (
	ALCANCE_X = 25
	ALCANCE_Y = 17
	BLOCO     = 16

	// Grade espacial fixa (MAPA_LADO×MAPA_LADO dividido em células 8×8 -> 24×24 = 576 células).
	BlocoGrade   = 8
	GradeLado    = MAPA_LADO / BlocoGrade
	GradeCelulas = GradeLado * GradeLado
)

// REACAO: quanto o piloto demora a perceber um golpe anunciado: não reage melhor que uma pessoa atenta.
const REACAO = 350

const DESCANSA_ABAIXO = 0.55

const (
	COLEIRA        = 14
	VISAO_CRIATURA = 4
)

var limiteAusencia = envHoras("LIMITE_AUSENCIA_H", 12)

const (
	AGENTE_PRESENTE   = 180_000
	retomarChefe      = 60_000 // depois de reiniciar, tempo para voltar à luta antes de o chefe se recuperar
	voltaDoHumano     = 60_000 // queda de rede ou página recarregada: o Eco espera isto antes de retomar o controle
	vigia             = 9      // casas em volta da toca de uma criatura agressiva onde ela pode alcançar alguém
	maxRecuos         = 3      // recuos da guarda até o plano ser dado como inviável
	maxFugasFome      = 3      // fugas seguidas sem comida e sem avanço até o plano parar
	semAlvoMax        = 5 * 60_000
	tentarSaidaDeNovo = 5_000 // backoff de gravação síncrona quando podeSair falha
)

var ferramentaDaPericia = map[Pericia]Slot{
	PericiaCorte:     SlotMachado,
	PericiaMineracao: SlotPicareta,
	PericiaPesca:     SlotVara,
	PericiaColeta:    SlotFoice,
}

func rendeu(b *Balanco) string {
	l := []string{}
	for _, k := range chavesOrdenadas(b.Itens) {
		l = append(l, fmt.Sprintf("%d× %s", b.Itens[k], ITENS[k].Nome))
	}
	xpKeys := make([]string, 0, len(b.XP))
	for k := range b.XP {
		xpKeys = append(xpKeys, string(k))
	}
	sort.Strings(xpKeys)
	for _, k := range xpKeys {
		l = append(l, fmt.Sprintf("%d de experiência em %s", b.XP[Pericia(k)], PERICIAS[k]))
	}
	if b.Ouro != 0 {
		sinal := ""
		if b.Ouro > 0 {
			sinal = "+"
		}
		l = append(l, fmt.Sprintf("%s%d de ouro", sinal, b.Ouro))
	}
	for _, k := range chavesOrdenadas(b.Comidos) {
		l = append(l, fmt.Sprintf("comeu %d× %s", b.Comidos[k], ITENS[k].Nome))
	}
	if len(l) == 0 {
		return ""
	}
	return ": " + strings.Join(l, ", ")
}

// TempoCurto formata durações em português curto para avisos e planos.
func TempoCurto(ms int64) string { return tempoCurto(ms) }

func tempoCurto(ms int64) string {
	if ms < 90_000 {
		return fmt.Sprintf("%d s", jsRound(float64(ms)/1000))
	}
	if ms < 5_400_000 {
		return fmt.Sprintf("%d min", jsRound(float64(ms)/60_000))
	}
	return strings.ReplaceAll(fmt.Sprintf("%.1f h", float64(ms)/3_600_000), ".", ",")
}

// sanear retira itens desconhecidos ou quantidades inválidas ao carregar um personagem.
func sanear(d *DadosPersonagem) {
	saiu := []string{}
	if math.IsNaN(float64(d.Ouro)) || math.IsInf(float64(d.Ouro), 0) || d.Ouro < 0 {
		saiu = append(saiu, fmt.Sprintf("ouro %d", d.Ouro))
		d.Ouro = 0
	}
	for _, mp := range []map[string]int{d.Mochila, d.Cofre} {
		for k, n := range mp {
			if _, ok := ITENS[k]; !ok || n <= 0 {
				kk := k
				if len(kk) > 40 {
					kk = kk[:40]
				}
				saiu = append(saiu, fmt.Sprintf("%s %d", kk, n))
				delete(mp, k)
			}
		}
	}
	if d.Chao != nil {
		limpo := make([]Monte, 0, len(d.Chao))
		for _, s := range d.Chao {
			if _, ok := ITENS[s.Item]; ok && s.N > 0 {
				limpo = append(limpo, s)
			} else {
				kk := s.Item
				if len(kk) > 40 {
					kk = kk[:40]
				}
				saiu = append(saiu, fmt.Sprintf("chão: %s %d", kk, s.N))
			}
		}
		d.Chao = limpo
	}
	if len(saiu) > 0 {
		fmt.Fprintf(os.Stderr, "Conta %d: valores inválidos retirados ao carregar: %s\n", d.ID, strings.Join(saiu, ", "))
	}
}

// OpcoesMundo são os ajustes do construtor: relógio, sorte e semente do mapa.
type OpcoesMundo struct {
	Agora      int64
	Sorte      func() float64
	Seed       uint32
	Eventos    bool
	Masmorras  bool // as entradas das masmorras no mapa
	Covil      bool // masmorras com nível e equipamento emprestados; nunca no servidor público
	Conquistas FaseConquistas
	Folego     bool // horas cheias por dia; desligado, tudo rende sempre por inteiro
}

type chefeSalvo struct {
	Vida      float64      `json:"vida"`
	RenasceEm int64        `json:"renasceEm"`
	Danos     [][2]float64 `json:"danos"`
	Luta      int64        `json:"luta"`
	Invocou   int          `json:"invocou"`
	Furioso   bool         `json:"furioso"`
}

// UnmarshalJSON aceita o horário com fração que o servidor Node gravava ao abater um chefe.
func (c *chefeSalvo) UnmarshalJSON(data []byte) error {
	type igual chefeSalvo
	aux := struct {
		*igual
		RenasceEm float64 `json:"renasceEm"`
		Luta      float64 `json:"luta"`
	}{igual: (*igual)(c)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	c.RenasceEm = int64(aux.RenasceEm)
	c.Luta = int64(aux.Luta)
	return nil
}

type eventoRetido struct {
	p     *Jogador
	tipo  string
	texto string
}

// Mundo é o estado autoritativo do vale.
type Mundo struct {
	Mapa            *Mapa
	Banco           *Banco
	Agora           int64
	Jogadores       map[int64]*Jogador
	Criaturas       []*CriaturaViva
	CriaturasEvento []*CriaturaViva
	Folego          bool // há horas cheias por dia (veja folego.go)
	Recursos        map[string]*NoRecurso
	Entidades       map[string]Entidade
	Moradores       map[int64]bool
	Grupos          *Grupos
	Mercado         *Mercado
	Contratos       *Contratos
	Feitos          *Feitos
	Premios         *Premios
	Eventos         *Eventos
	Masmorra        *Masmorra
	sala            uint32 // sala da masmorra em que as coisas estão acontecendo; 0 é o vale
	Desafios        *Desafios
	Falas           []Fala
	Efeitos         []Efeito
	Quadros         uint64

	chefes          []*CriaturaViva
	avisos          map[*CriaturaViva]bool
	AoFalar         []func(Fala)
	Moderacao       *Moderacao // nil: servidor sem moderadores
	blocos          [GradeCelulas][]Entidade
	porTipo         map[string][]*NoRecurso
	demanda         map[string]Demanda
	estrutura       map[string]Estrutura
	sorte           func() float64
	seq             int64 // parte do relógio, para os ids dos eventos continuarem crescendo depois de reiniciar
	versoes         int
	salvarEm        int64
	sussurroEm      int64
	Falhas          int // passos de personagem ou criatura que terminaram em erro
	calados         map[string]int64
	mascaras        map[int][]uint8
	retidos         *[]eventoRetido
	caixaDia        map[string][2]int64
	proximaDeEvento int

	// Estado do salvamento periódico assíncrono (executa SalvarLote fora de m.mu).
	// Hierarquia de travas: m.mu -> saveMu (folha; nunca adquire m.mu ou banco).
	saveMu        sync.Mutex
	saveWg        sync.WaitGroup
	saveEmCurso   bool
	saveFechado   bool
	saveEmVoo     map[int64]bool
	falhaSalvoIDs map[int64]bool
	falhaCaixaDia map[string][2]int64

	// mu serializa o Tick com as chamadas do transporte. Os métodos exportados
	// que o transporte usa travam mu por conta própria; os auxiliares internos
	// (e os métodos chamados por Grupos/Mercado/Contratos) assumem que quem
	// chama já está sob a trava ou na goroutine do Tick — para esses, use
	// Travar/Destravar.
	mu sync.Mutex
}

// Travar/Destravar expõem o mutex do mundo para o transporte serializar
// chamadas que não passam pelos métodos com trava (Grupos, Mercado, Contratos
// e os getters). Nunca chame dentro de um método do próprio Mundo.
func (m *Mundo) Travar()    { m.mu.Lock() }
func (m *Mundo) Destravar() { m.mu.Unlock() }

// Contar soma as quantidades de um mapa de itens.
func Contar(m map[string]int) int {
	var n int
	for _, v := range m {
		n += v
	}
	return n
}

func cheb(ax, ay, bx, by int) int {
	dx := absInt(ax - bx)
	dy := absInt(ay - by)
	if dx > dy {
		return dx
	}
	return dy
}

func guardavel(id string) bool {
	t := ITENS[id].Tipo
	return t == "recurso" || t == "material"
}

func timeNow() int64 { return time.Now().UnixMilli() }

func jsonString(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}

// sortBy ordena estável, como o Array.prototype.sort do JS.
func sortBy[T any](s []T, less func(a, b T) bool) {
	sort.SliceStable(s, func(i, j int) bool { return less(s[i], s[j]) })
}

// envHoras lê uma duração em horas de uma variável de ambiente (ms).
func envHoras(nome string, padrao float64) int64 {
	v := os.Getenv(nome)
	f, err := strconv.ParseFloat(v, 64)
	if v == "" || err != nil {
		f = padrao
	}
	return int64(f * 3_600_000)
}

// juntarInstintos replica `{...INSTINTOS_PADRAO, ...d.instintos}`: contas
// antigas (sem a chave ou com ela zerada) ficam com o padrão. JSON sempre
// grava o objeto inteiro, então um struct zerado só aparece quando a chave
// faltava de verdade.
func juntarInstintos(padrao, atual Instintos) Instintos {
	if atual == (Instintos{}) {
		return padrao
	}
	return atual
}

// NewMundo monta o mundo sobre um banco, opcionalmente com relógio, sorte e semente.
func NewMundo(banco *Banco, o *OpcoesMundo) *Mundo {
	m := &Mundo{
		Banco:           banco,
		Agora:           timeNow(),
		sorte:           rand.Float64,
		Jogadores:       map[int64]*Jogador{},
		Criaturas:       []*CriaturaViva{},
		CriaturasEvento: []*CriaturaViva{},
		Recursos:        map[string]*NoRecurso{},
		Entidades:       map[string]Entidade{},
		Moradores:       map[int64]bool{},
		Falas:           []Fala{},
		Efeitos:         []Efeito{},
		chefes:          []*CriaturaViva{},
		avisos:          map[*CriaturaViva]bool{},
		porTipo:         map[string][]*NoRecurso{},
		demanda:         map[string]Demanda{},
		estrutura:       map[string]Estrutura{},
		calados:         map[string]int64{},
		mascaras:        map[int][]uint8{},
		caixaDia:        map[string][2]int64{},
		versoes:         1,
	}
	if o != nil {
		if o.Agora != 0 {
			m.Agora = o.Agora
		}
		if o.Sorte != nil {
			m.sorte = o.Sorte
		}
		m.Folego = o.Folego
		if o.Seed != 0 {
			m.Mapa = NewMapa(o.Seed)
		} else {
			m.Mapa = NewMapa()
		}
	} else {
		m.Mapa = NewMapa()
	}
	m.seq = m.Agora
	m.salvarEm = m.Agora + 15_000
	m.Desafios = NewDesafios(m)
	if o != nil && (o.Masmorras || o.Covil) {
		m.Masmorra = NewMasmorra(m, m.Mapa.abrirMasmorras(), o.Covil)
	}
	for _, e := range m.Mapa.Estruturas {
		if e.Quadro == "" && e.Tipo != "npc" {
			m.estrutura[e.Tipo] = e
		}
	}
	_ = banco.Ler("demanda", &m.demanda)
	if m.demanda == nil {
		m.demanda = map[string]Demanda{}
	}
	m.Grupos = NewGrupos(m, banco)
	m.Mercado = NewMercado(m, banco)
	m.Contratos = NewContratos(m, m.sorte)
	if o != nil && o.Conquistas != "" {
		m.Feitos = NewFeitos(m, banco, o.Conquistas)
	}
	for n, p := range m.Mapa.Recursos {
		r := &NoRecurso{
			Corpo:  m.corpo("r"+strconv.Itoa(n), p.X, p.Y),
			Tipo:   p.Tipo,
			Cargas: RECURSOS[p.Tipo].Cargas,
		}
		r.Classe = "r"
		m.Recursos[r.ID] = r
		m.por(r)
		m.porTipo[p.Tipo] = append(m.porTipo[p.Tipo], r)
	}
	salvosChefes := map[string]chefeSalvo{}
	if !banco.Ler("chefes", &salvosChefes) && banco.Ler("chefes", nil) {
		fmt.Fprintln(os.Stderr, "Chefes: o estado salvo está ilegível; todos começam inteiros.")
	}
	for n, p := range m.Mapa.Criaturas {
		c := m.criarCriatura("c"+strconv.Itoa(n), p.Tipo, p.X, p.Y, float64(CRIATURAS[p.Tipo].Vida))
		c.LivreEm = m.Agora + int64(m.sorte()*4000)
		if CRIATURAS[p.Tipo].Chefe {
			m.chefes = append(m.chefes, c)
			if s, ok := salvosChefes[p.Tipo]; ok {
				m.restaurarChefe(c, s)
			}
		}
		m.Criaturas = append(m.Criaturas, c)
		m.por(c)
	}
	m.Premios = NewPremios(m, banco)
	if o != nil && o.Eventos {
		m.Eventos = NewEventos(m, banco, m.sorte)
	}
	if m.Feitos != nil {
		var reqs []Requisito
		if m.Eventos != nil {
			reqs = append(reqs, ReqEventos)
		}
		if m.Masmorra != nil {
			reqs = append(reqs, ReqMasmorras)
		}
		m.Feitos.LigarOcorrencias(FonteDoBanco(banco.DB), reqs)
		if m.Eventos != nil {
			m.Eventos.AddAoTerminar(func(conta int64, _ ResultadoEvento) {
				m.Feitos.AoConcluir(conta)
			})
		}
	}
	if ativos, err := banco.ComPlanoAtivo(); err == nil {
		for _, id := range ativos {
			m.Entrar(id, nil)
		}
	}
	if banco != nil {
		banco.AoFechar(m.AguardarSalvamento)
	}
	return m
}

func (m *Mundo) criarCriatura(id, tipo string, x, y int, vida float64) *CriaturaViva {
	c := &CriaturaViva{
		Corpo:   m.corpo(id, x, y),
		Tipo:    tipo,
		Vida:    vida,
		VidaMax: vida,
		OrigemX: x,
		OrigemY: y,
		LivreEm: m.Agora,
		Danos:   map[int64]float64{},
	}
	c.Classe = "c"
	return c
}

func (m *Mundo) restaurarChefe(c *CriaturaViva, s chefeSalvo) {
	def := CRIATURAS[c.Tipo]
	if s.RenasceEm > m.Agora {
		c.Vida = 0
		limite := m.Agora + int64(float64(def.Renasce)*1.15)
		if s.RenasceEm < limite {
			c.RenasceEm = s.RenasceEm
		} else {
			c.RenasceEm = limite
		}
		return
	}
	if s.RenasceEm != 0 || !(s.Vida > 0 && s.Vida < c.VidaMax) {
		return
	}
	c.Vida = s.Vida
	c.Danos = map[int64]float64{}
	for _, par := range s.Danos {
		c.Danos[int64(par[0])] = par[1]
	}
	c.Invocou = s.Invocou
	c.Furioso = s.Furioso
	c.LutaDesde = m.Agora - s.Luta
	c.PancadaEm = m.Agora + 3000
	c.RecuperaEm = m.Agora + retomarChefe
}

func (m *Mundo) snapshotChefes() map[string]chefeSalvo {
	out := make(map[string]chefeSalvo, len(m.chefes))
	for _, c := range m.chefes {
		danos := make([][2]float64, 0, len(c.Danos))
		for id, d := range c.Danos {
			danos = append(danos, [2]float64{float64(id), d})
		}
		luta := int64(0)
		if c.LutaDesde != 0 {
			luta = m.Agora - c.LutaDesde
		}
		out[c.Tipo] = chefeSalvo{
			Vida: c.Vida, RenasceEm: c.RenasceEm, Danos: danos,
			Luta: luta, Invocou: c.Invocou, Furioso: c.Furioso,
		}
	}
	return out
}

func (m *Mundo) salvarChefes() error {
	return m.Banco.Gravar("chefes", m.snapshotChefes())
}

// Surgir põe no vale uma criatura de evento. Ela some com Remover; nunca renasce.
func (m *Mundo) Surgir(tipo string, x, y int, evento string, vida float64) *CriaturaViva {
	m.proximaDeEvento++
	c := m.criarCriatura("e"+strconv.Itoa(m.proximaDeEvento), tipo, x, y, vida)
	c.Evento = evento
	c.Mudou = MudPos | MudVida | MudMaxVidaLv
	c.PancadaEm = m.Agora + 3000
	c.LivreEm = m.Agora + 800
	m.CriaturasEvento = append(m.CriaturasEvento, c)
	m.por(c)
	return c
}

// Remover retira uma criatura de evento do vale.
func (m *Mundo) Remover(c *CriaturaViva) {
	delete(m.avisos, c)
	c.Aviso = nil
	c.Alvo = nil
	c.Vida = 0
	m.tirar(c)
	for i, x := range m.CriaturasEvento {
		if x == c {
			m.CriaturasEvento = append(m.CriaturasEvento[:i], m.CriaturasEvento[i+1:]...)
			break
		}
	}
}

// palco é quem conduz uma criatura fora do jogo comum: um evento do vale ou a sala do Covil.
type palco interface {
	EntrarNaLuta(p *Jogador, id string) Resultado
	Luta(id string, p *Jogador) bool
	NaLuta(id string, p *Jogador) bool
	AjustarGolpe(c *CriaturaViva, p *Jogador, dano float64) float64
	Forca(c *CriaturaViva, p *Jogador) float64
	AoFerir(c *CriaturaViva, p *Jogador, dano float64)
	AoSofrer(c *CriaturaViva, p *Jogador, dano float64)
	AoAbater(c *CriaturaViva)
}

// palcoDe devolve quem conduz a criatura, ou nil se ela é comum ou se quem a conduz está desligado.
func (m *Mundo) palcoDe(c *CriaturaViva) palco {
	switch {
	case c.Evento == "":
	case strings.HasPrefix(c.Evento, EVENTO_DESAFIO):
		return m.Desafios
	case c.Evento == EVENTO_COVIL:
		if m.Masmorra != nil {
			if cv := m.Masmorra.Salas[c.SalaID]; cv != nil {
				return cv
			}
		}
	case m.Eventos != nil:
		return m.Eventos
	}
	return nil
}

func (m *Mundo) podeGolpear(c *CriaturaViva, p *Jogador) bool {
	pal := m.palcoDe(c)
	return c.Evento == "" || (pal != nil && pal.Luta(c.Evento, p))
}

func (m *Mundo) podeSofrer(c *CriaturaViva, p *Jogador) bool {
	pal := m.palcoDe(c)
	return c.Evento == "" || (pal != nil && pal.NaLuta(c.Evento, p))
}

// ===== espaço ============================================================

func (m *Mundo) corpo(id string, x, y int) Corpo {
	return Corpo{ID: id, X: x, Y: y, Bloco: -1, Versao: 0, JSON: ""}
}

func clampCelula(v int) int {
	if v < 0 {
		return 0
	}
	if v >= GradeLado {
		return GradeLado - 1
	}
	return v
}

func (m *Mundo) blocoDe(x, y int) int {
	return clampCelula(y/BlocoGrade)*GradeLado + clampCelula(x/BlocoGrade)
}

func removerDaCelula(lista []Entidade, id string) []Entidade {
	for i, x := range lista {
		if x.GetCorpo().ID == id {
			last := len(lista) - 1
			lista[i] = lista[last]
			lista[last] = nil
			return lista[:last]
		}
	}
	return lista
}

func marcarEntidadeMudou(e Entidade, bits uint8) {
	switch v := e.(type) {
	case *Jogador:
		v.Mudou |= bits
	case *CriaturaViva:
		v.Mudou |= bits
	case *NoRecurso:
		v.Mudou |= bits
	}
}

func (m *Mundo) por(e Entidade) {
	m.Entidades[e.GetCorpo().ID] = e
	m.reposicionar(e)
}

func (m *Mundo) tirar(e Entidade) {
	c := e.GetCorpo()
	if c.Bloco >= 0 && c.Bloco < GradeCelulas {
		m.blocos[c.Bloco] = removerDaCelula(m.blocos[c.Bloco], c.ID)
		c.Bloco = -1
	}
	delete(m.Entidades, c.ID)
}

func (m *Mundo) reposicionar(e Entidade) {
	c := e.GetCorpo()
	b := m.blocoDe(c.X, c.Y)
	if b != c.Bloco {
		if c.Bloco >= 0 && c.Bloco < GradeCelulas {
			m.blocos[c.Bloco] = removerDaCelula(m.blocos[c.Bloco], c.ID)
		}
		m.blocos[b] = append(m.blocos[b], e)
		c.Bloco = b
	}
	marcarEntidadeMudou(e, MudPos)
	m.mudou(e)
}

// Mudou marca a entidade como alterada para o próximo envio de rede.
func (m *Mundo) Mudou(e Entidade) { m.mudou(e) }

// MarcarDBSujo marca o jogador para gravação no próximo SalvarTudo.
func (m *Mundo) MarcarDBSujo(p *Jogador) { MarcarDBSujo(p) }

// MarcarEuSujo marca bits do estado pessoal do jogador (e p.Sujo/DBSujo).
func (m *Mundo) MarcarEuSujo(p *Jogador, bits uint32) { MarcarEuSujo(p, bits) }

func (m *Mundo) tocarLook(p *Jogador) {
	if p == nil {
		return
	}
	p.LookVer++
	if p.LookVer == 0 {
		p.LookVer = 1
	}
	p.Mudou |= MudLook
	m.mudou(p)
}

func (m *Mundo) mudou(e Entidade) {
	c := e.GetCorpo()
	m.versoes++
	c.Versao = m.versoes
	c.JSON = ""
}

// VizinhosNoBuffer preenche dst com as entidades dentro de [cx-rx..cx+rx, cy-ry..cy+ry] sem alocar.
func (m *Mundo) VizinhosNoBuffer(cx, cy, rx, ry int, dst []Entidade) []Entidade {
	out := dst[:0]
	if cx+rx < 0 || cy+ry < 0 {
		return out
	}
	x0 := clampCelula((cx - rx) / BlocoGrade)
	x1 := clampCelula((cx + rx) / BlocoGrade)
	y0 := clampCelula((cy - ry) / BlocoGrade)
	y1 := clampCelula((cy + ry) / BlocoGrade)
	for by := y0; by <= y1; by++ {
		base := by * GradeLado
		for bx := x0; bx <= x1; bx++ {
			for _, e := range m.blocos[base+bx] {
				c := e.GetCorpo()
				if absInt(c.X-cx) <= rx && absInt(c.Y-cy) <= ry {
					out = append(out, e)
				}
			}
		}
	}
	return out
}

// Vizinhos percorre as entidades perto de (x,y) dentro do alcance.
func (m *Mundo) Vizinhos(x, y int, alc ...int) []Entidade {
	ax, ay := ALCANCE_X, ALCANCE_Y
	if len(alc) > 0 {
		ax = alc[0]
	}
	if len(alc) > 1 {
		ay = alc[1]
	}
	return m.VizinhosNoBuffer(x, y, ax, ay, []Entidade{})
}

type publicoR struct {
	I string `json:"i"`
	K string `json:"k"`
	T string `json:"t"`
	X int    `json:"x"`
	Y int    `json:"y"`
	G int    `json:"g"`
}

type publicoC struct {
	I  string  `json:"i"`
	K  string  `json:"k"`
	T  string  `json:"t"`
	X  int     `json:"x"`
	Y  int     `json:"y"`
	D  int     `json:"d"`
	V  float64 `json:"v"`
	M  float64 `json:"m"`
	EV int     `json:"ev,omitempty"`
}

type publicoJ struct {
	I string    `json:"i"`
	K string    `json:"k"`
	N string    `json:"n"`
	X int       `json:"x"`
	Y int       `json:"y"`
	D int       `json:"d"`
	V float64   `json:"v"`
	M float64   `json:"m"`
	L int       `json:"l"`
	R *int      `json:"r"`
	C string    `json:"c"`
	A Aparencia `json:"a"`
	Q [2]string `json:"q"`
	Z string    `json:"z"`
}

func (m *Mundo) acaoPublica(p *Jogador) string {
	if p.Progresso == nil {
		return ""
	}
	if p.Progresso.Tipo == "fabricar" {
		return "oficio"
	}
	tipo := ""
	if p.Foco != nil {
		if r, ok := m.Entidades[p.Foco.ID].(*NoRecurso); ok {
			tipo = r.Tipo
		}
	}
	if rec, ok := RECURSOS[tipo]; ok {
		return string(rec.Pericia)
	}
	return "coleta"
}

// Publico é o estado público (o que qualquer cliente pode ver), serializado uma só vez por mudança.
func (m *Mundo) Publico(e Entidade) string {
	c := e.GetCorpo()
	if c.JSON != "" {
		return c.JSON
	}
	var texto string
	switch c.Classe {
	case "r":
		r := e.(*NoRecurso)
		g := 0
		if r.Cargas > 0 {
			g = 1
		}
		texto = jsonString(publicoR{I: c.ID, K: "r", T: r.Tipo, X: c.X, Y: c.Y, G: g})
	case "c":
		cr := e.(*CriaturaViva)
		ev := 0
		if cr.Evento != "" {
			ev = 1
			if _, ok := DESAFIOS[cr.Tipo]; ok {
				ev = 2
			}
		}
		texto = jsonString(publicoC{I: c.ID, K: "c", T: cr.Tipo, X: c.X, Y: c.Y, D: cr.Dur, V: cr.Vida, M: cr.VidaMax, EV: ev})
	default:
		p := e.(*Jogador)
		z := m.acaoPublica(p)
		texto = jsonString(publicoJ{
			I: c.ID, K: "j", N: p.D.Nome, X: c.X, Y: c.Y, D: p.Dur,
			V: math.Ceil(p.D.Vida), M: float64(m.VidaMaxima(p)), L: m.Nivel(p, PericiaCombate), R: m.patente(p.D),
			C: m.Controle(p), A: p.D.Aparencia,
			Q: [2]string{p.D.Equipado[SlotArma], p.D.Equipado[SlotArmadura]}, Z: z,
		})
	}
	c.JSON = texto
	return texto
}

// ===== atributos =========================================================

// Nivel é o nível do personagem numa perícia.
func (m *Mundo) Nivel(p *Jogador, per Pericia) int { return NivelDoXp(p.D.XP[per]) }

// Patente é o índice em PATENTES. Moradores não têm patente nem entram nos rankings.
func (m *Mundo) patente(d *DadosPersonagem) *int {
	return m.patenteCom(d, m.Moradores[d.ID])
}

func (m *Mundo) patenteCom(d *DadosPersonagem, ehMorador bool) *int {
	if ehMorador {
		return nil
	}
	n := PatenteDaSoma(SomaDosNiveis(d.XP))
	return &n
}

// Patente é a versão pública do cálculo de patente de um personagem.
func (m *Mundo) Patente(d *DadosPersonagem) *int { return m.patente(d) }

// VidaMaxima é a vida cheia do personagem.
func (m *Mundo) VidaMaxima(p *Jogador) int { return 40 + 8*m.Nivel(p, PericiaCombate) }

// Ataque é o ataque efetivo, já com o desgaste da arma.
func (m *Mundo) Ataque(p *Jogador) float64 {
	return 4 + 1.1*float64(m.Nivel(p, PericiaCombate)) + float64(ITENS[p.D.Equipado[SlotArma]].Ataque)*m.estado(p, SlotArma)
}

// Defesa é a defesa efetiva, já com o desgaste da armadura.
func (m *Mundo) Defesa(p *Jogador) float64 {
	return 0.5*float64(m.Nivel(p, PericiaCombate)) + float64(ITENS[p.D.Equipado[SlotArmadura]].Defesa)*m.estado(p, SlotArmadura)
}

// estado: quanto a peça ainda rende: inteira até DESGASTE_PESA, depois cai aos poucos até metade, quando quebra.
func (m *Mundo) estado(p *Jogador, s Slot) float64 {
	return rendeGasta(p.D.Desgaste[p.D.Equipado[s]])
}

func rendeGasta(g float64) float64 {
	if g > DESGASTE_PESA {
		return 1 - 0.5*(g-DESGASTE_PESA)/(100-DESGASTE_PESA)
	}
	return 1
}

// gastar: só peças fabricadas (com nível exigido) se gastam: o equipamento de quem começa não dá trabalho.
func (m *Mundo) gastar(p *Jogador, s Slot) {
	k := p.D.Equipado[s]
	if k == "" || ITENS[k].Nivel == 0 {
		return
	}
	if p.D.Desgaste == nil {
		p.D.Desgaste = map[string]float64{}
	}
	antes := p.D.Desgaste[k]
	depois := antes + 100.0/DURA_GOLPES
	m.naSessao(p, func(s *Sessao) { mais(&s.Desgaste, k, 100.0/DURA_GOLPES) })
	if depois > 100-1e-6 {
		m.quebrar(p, s, k)
		return
	}
	p.D.Desgaste[k] = depois
	MarcarEuSujo(p, EuDesgaste)
	if antes < DESGASTE_PESA && depois >= DESGASTE_PESA {
		m.Evento(p, "aviso", fmt.Sprintf("Desgaste: %s já rende menos. Conserte na forja antes que quebre.", ITENS[k].Nome))
	} else if antes < DESGASTE_CRITICO && depois >= DESGASTE_CRITICO {
		m.Evento(p, "aviso", fmt.Sprintf("%s está para quebrar! Conserte na forja.", ITENS[k].Nome))
	}
}

// quebrar: a peça se perde. Se houver outra que sirva na mochila, a melhor entra no lugar:
// ninguém fica de mãos vazias no meio da luta.
func (m *Mundo) quebrar(p *Jogador, s Slot, k string) {
	delete(p.D.Equipado, s)
	delete(p.D.Desgaste, k)
	m.naSessao(p, func(q *Sessao) { q.Quebras++ })
	forca := func(i string) float64 {
		return float64(ITENS[i].Ataque) + float64(ITENS[i].Defesa) + ITENS[i].Rapidez
	}
	cands := []string{}
	for i := range p.D.Mochila {
		if ITENS[i].Slot == s {
			cands = append(cands, i)
		}
	}
	sortBy(cands, func(a, b string) bool { return forca(b) < forca(a) })
	reserva := ""
	for _, i := range cands {
		if m.Equipar(p, i).Ok {
			reserva = i
			break
		}
	}
	texto := ITENS[k].Nome + " quebrou por falta de conserto."
	if reserva != "" {
		texto += " No lugar, da mochila: " + ITENS[reserva].Nome + "."
	}
	m.Evento(p, "aviso", texto)
	if p.D.Ausencia != nil {
		avisos := append(append([]string{}, p.D.Ausencia.Avisos...), texto)
		if len(avisos) > 10 {
			avisos = avisos[len(avisos)-10:]
		}
		p.D.Ausencia.Avisos = avisos
	}
	MarcarEuSujo(p, EuEquipado|EuDesgaste|EuInv)
	m.tocarLook(p)
}

// consertar: conserta as peças equipadas com ao menos `minimo`% de desgaste,
// da mais gasta para a menos, até onde o ouro (e, para agente, o teto/hora) der.
func (m *Mundo) consertar(p *Jogador, minimo float64) {
	total := int64(0)
	porAgente := p.D.Plano != nil && p.D.Plano.Origem == "agente"
	limiteMsg := ""
	gasto := func(k string) float64 { return p.D.Desgaste[k] }
	cands := []string{}
	for _, k := range p.D.Equipado {
		if gasto(k) >= minimo {
			cands = append(cands, k)
		}
	}
	sortBy(cands, func(a, b string) bool { return gasto(b) < gasto(a) })
	for _, k := range cands {
		custo := m.precoConserto(p, k)
		if p.D.Ouro < custo {
			continue
		}
		if porAgente {
			if msg := m.AgentePodeGastar(p, total+custo); msg != "" {
				limiteMsg = msg
				continue
			}
		}
		p.D.Ouro -= custo
		total += custo
		delete(p.D.Desgaste, k)
	}
	if total > 0 {
		p.D.Ouro += total
		m.GastarOuro(p, total, "conserto")
		if porAgente {
			m.RegistrarGastoAgente(p, total)
		}
		m.Evento(p, "oficio", fmt.Sprintf("Equipamento consertado por %d de ouro.", total))
		m.mudou(p)
	} else if limiteMsg != "" {
		m.Evento(p, "aviso", limiteMsg)
	} else {
		m.Evento(p, "aviso", fmt.Sprintf("Faltou ouro para o conserto (%d).", m.CustoConserto(p)))
	}
	MarcarEuSujo(p, EuDesgaste|EuOuro)
}

func (m *Mundo) precoConserto(p *Jogador, k string) int64 {
	return int64(math.Ceil(float64(ITENS[k].Preco) * CONSERTO * p.D.Desgaste[k] / 100))
}

// CustoConserto é quanto custaria consertar tudo o que está equipado.
func (m *Mundo) CustoConserto(p *Jogador) int64 {
	var s int64
	for _, k := range p.D.Equipado {
		s += m.precoConserto(p, k)
	}
	return s
}

func (m *Mundo) golpeCalc(ataque, defesa float64) int {
	return int(math.Max(1, math.Round(ataque*(0.75+m.sorte()*0.5)*100/(100+defesa*4))))
}

// Controle: quem está no comando, visível para todos: 'h' humano, 'r' rotina do
// próprio humano, 'a' agente de IA, 'm' morador do servidor.
func (m *Mundo) Controle(p *Jogador) string {
	if m.Moradores[p.D.ID] {
		return "m"
	}
	if e := p.D.Plano; e != nil && e.Situacao == "rodando" {
		if e.Origem == "agente" {
			return "a"
		}
		return "r"
	}
	if !p.Assumido && p.AgenteEm > 0 && m.Agora-p.AgenteEm < 60_000 {
		return "a"
	}
	return "h"
}

// ===== entrada e saída ===================================================

// Entrar põe o personagem no mundo, carregando do banco ou criando a ficha.
// Devolve nil se a conta não existe, se está desativada ou se a ficha guardada não pôde ser lida:
// nesse caso ela fica intacta no banco, sem virar um personagem novo.
func (m *Mundo) Entrar(conta int64, aparencia ...*Aparencia) *Jogador {
	var apArg *Aparencia
	if len(aparencia) > 0 {
		apArg = aparencia[0]
	}
	if ja, ok := m.Jogadores[conta]; ok {
		return ja
	}
	if m.Banco.ExclusaoMarcada(conta) {
		return nil
	}
	d, err := m.Banco.CarregarPersonagem(conta)
	if err != nil {
		quem := "ficha" + strconv.FormatInt(conta, 10)
		if m.calados[quem] <= m.Agora {
			m.calados[quem] = m.Agora + 60_000
			fmt.Fprintf(os.Stderr, "Conta %d fica de fora, com a ficha preservada: %v\n", conta, err)
		}
		return nil
	}
	if d == nil {
		nome, ok := m.Banco.NomeDaConta(conta)
		if !ok {
			return nil
		}
		xp := map[Pericia]int{}
		for k := range PERICIAS {
			xp[Pericia(k)] = 0
		}
		ap := AparenciaDe(uint32(conta))
		if apArg != nil {
			ap = *apArg
		}
		d = &DadosPersonagem{
			ID:              conta,
			Nome:            nome,
			X:               m.Mapa.Nascimento.X,
			Y:               m.Mapa.Nascimento.Y,
			Vida:            48,
			Ouro:            15,
			Aparencia:       ap,
			Criado:          m.Agora,
			XP:              xp,
			Mochila:         map[string]int{"pao": 3},
			Cofre:           map[string]int{},
			Equipado:        map[Slot]string{SlotArma: "espada_treino"},
			Contratos:       []Contrato{},
			ProximoContrato: 1,
			Grimorio:        map[string]Plano{},
			Instintos:       InstintosPadrao,
			AgentePermitido: true,
			UltimaPresenca:  m.Agora,
			Primeiros:       &[]string{},
		}
	}
	sanear(d)
	acertarCurva(d)
	acertarPrimeiros(d)
	var ap Aparencia
	ap = LerAparencia(d.Aparencia)
	d.Aparencia = ap
	if d.Historia == nil {
		d.Historia = &HistoriaDeVida{Balanco: *novoBalanco(m.Agora)}
	}
	// contas antigas ganham os instintos novos
	d.Instintos = juntarInstintos(InstintosPadrao, d.Instintos)
	// de quando peça gasta não quebrava: dá tempo de chegar à forja
	for k, v := range d.Desgaste {
		if v >= 100 {
			d.Desgaste[k] = DESGASTE_CRITICO
		}
	}
	realocado := d.Vida <= 0 || !m.Mapa.Livre(d.X, d.Y) || m.Masmorra.Saida(d.X, d.Y) != nil
	if d.Vida <= 0 || !m.Mapa.Livre(d.X, d.Y) {
		d.X = m.Mapa.Nascimento.X
		d.Y = m.Mapa.Nascimento.Y
	} else if e := m.Masmorra.Saida(d.X, d.Y); e != nil { // saiu do jogo lá dentro: volta na entrada
		d.X, d.Y = e.X, e.Y
	}
	d.Plano.perderSala()
	d.Interrompido.perderSala()
	var soltaEm int64
	if d.Plano != nil && (d.Plano.Situacao == "pausado" || d.Plano.Pausar) {
		soltaEm = m.Agora + voltaDoHumano
	}
	p := &Jogador{
		Corpo:    m.corpo("j"+strconv.FormatInt(conta, 10), d.X, d.Y),
		D:        d,
		RegenEm:  m.Agora + 1000,
		Evitar:   map[string]int64{},
		Eventos:  []Evento{},
		Assumido: d.Plano != nil && d.Plano.Situacao == "pausado" && d.Plano.Origem == "agente",
		SoltaEm:  soltaEm,
		Relogio:  m.Agora,
		Balanco:  novoBalanco(m.Agora),
		Sujo:     true,
		DBSujo:   true,
		LookVer:  1,
		Mudou:    MudPos | MudVida | MudMaxVidaLv | MudAcao | MudLook,
		EuSujo:   EuTudoMask,
		Recentes: []Plano{},
	}
	p.Classe = "j"
	if d.UltimoPlano != nil {
		p.Recentes = append(p.Recentes, *d.UltimoPlano)
	}
	if d.Plano != nil {
		p.Recentes = append(p.Recentes, d.Plano.Plano)
	}
	if d.Vida <= 0 {
		d.Vida = float64(m.VidaMaxima(p))
	}
	m.sanearGuardaFuga(p, realocado)
	if m.Grupos != nil {
		p.grupoID = m.Grupos.GrupoID(conta)
	}
	p.ultimoControle = m.Controle(p)
	p.ultimasFlags = m.flagsDe(p)
	m.retomarSessao(p)
	m.Contratos.Renovar(p)
	m.Jogadores[conta] = p
	m.por(p)
	if m.Feitos != nil {
		m.Feitos.Entrou(p)
	}
	return p
}

// JogadorLeitura devolve o jogador já online no mundo (sem alterar presença) ou carrega
// uma visão somente leitura da ficha sem materializar o personagem em m.Jogadores nem gravar no banco.
// Deve ser chamado sob m.Travar().
func (m *Mundo) JogadorLeitura(conta int64) (*Jogador, bool) {
	if ja, ok := m.Jogadores[conta]; ok {
		return ja, true
	}
	if m.Banco.ExclusaoMarcada(conta) {
		return nil, false
	}
	d, err := m.Banco.CarregarPersonagem(conta)
	if err != nil {
		return nil, false
	}
	if d == nil {
		nome, ok := m.Banco.NomeDaConta(conta)
		if !ok {
			return nil, false
		}
		xp := map[Pericia]int{}
		for k := range PERICIAS {
			xp[Pericia(k)] = 0
		}
		d = &DadosPersonagem{
			ID:              conta,
			Nome:            nome,
			X:               m.Mapa.Nascimento.X,
			Y:               m.Mapa.Nascimento.Y,
			Vida:            48,
			Ouro:            15,
			Aparencia:       AparenciaDe(uint32(conta)),
			Criado:          m.Agora,
			XP:              xp,
			Mochila:         map[string]int{"pao": 3},
			Cofre:           map[string]int{},
			Equipado:        map[Slot]string{SlotArma: "espada_treino"},
			Contratos:       []Contrato{},
			ProximoContrato: 1,
			Grimorio:        map[string]Plano{},
			Instintos:       InstintosPadrao,
			AgentePermitido: true,
			UltimaPresenca:  m.Agora,
			Primeiros:       &[]string{},
		}
	}
	sanear(d)
	acertarCurva(d)
	d.Aparencia = LerAparencia(d.Aparencia)
	if d.Historia == nil {
		d.Historia = &HistoriaDeVida{Balanco: *novoBalanco(m.Agora)}
	}
	d.Instintos = juntarInstintos(InstintosPadrao, d.Instintos)
	realocado := d.Vida <= 0 || !m.Mapa.Livre(d.X, d.Y) || m.Masmorra.Saida(d.X, d.Y) != nil
	if d.Vida <= 0 || !m.Mapa.Livre(d.X, d.Y) {
		d.X = m.Mapa.Nascimento.X
		d.Y = m.Mapa.Nascimento.Y
	} else if e := m.Masmorra.Saida(d.X, d.Y); e != nil {
		d.X, d.Y = e.X, e.Y
	}
	p := &Jogador{
		Corpo:    m.corpo("j"+strconv.FormatInt(conta, 10), d.X, d.Y),
		D:        d,
		Evitar:   map[string]int64{},
		Eventos:  []Evento{},
		Relogio:  m.Agora,
		Balanco:  novoBalanco(m.Agora),
		Recentes: []Plano{},
	}
	p.Classe = "j"
	p.leitura = true
	if d.Vida <= 0 {
		d.Vida = float64(m.VidaMaxima(p))
	}
	m.sanearGuardaFuga(p, realocado)
	if m.Grupos != nil {
		p.grupoID = m.Grupos.GrupoID(conta)
	}
	return p, false
}

// Personalizar troca o visual ou a frase do perfil. Não interrompe o que o personagem está fazendo.
func (m *Mundo) Personalizar(p *Jogador, z Personalizacao) {
	if z.Aparencia != nil {
		p.D.Aparencia = *z.Aparencia
		m.tocarLook(p)
	}
	if z.Frase != nil {
		f := strings.TrimSpace(controleChars.ReplaceAllString(*z.Frase, " "))
		if len([]rune(f)) > 80 {
			f = string([]rune(f)[:80])
		}
		p.D.Frase = f
	}
	MarcarEuSujo(p, EuAparencia)
	m.mudou(p)
}

// PerfilOnline monta o perfil público de um personagem online sem tocar no banco.
func (m *Mundo) PerfilOnline(p *Jogador) *Perfil {
	if p == nil || p.D == nil {
		return nil
	}
	c := m.Controle(p)
	ehMorador := m.Moradores[p.D.ID]
	var tem map[string]LinhaConquista
	if m.Feitos != nil && m.Feitos.Mostra() && !ehMorador {
		tem = m.Feitos.vivo(p).tem
	}
	return m.MontarPerfil(p.D.ID, p.D, tem, &c, m.Agora, ehMorador)
}

// MontarPerfil monta o resumo público de um personagem a partir de dados já carregados (pode rodar fora de m.mu).
// Clona mapas mutáveis (Equipado e Historia.Abates) para permitir serialização JSON fora de m.mu sem data race.
func (m *Mundo) MontarPerfil(conta int64, d *DadosPersonagem, tem map[string]LinhaConquista, controle *string, agora int64, ehMorador bool) *Perfil {
	if d == nil {
		return nil
	}
	j := &Jogador{Corpo: Corpo{ID: "j" + strconv.FormatInt(conta, 10)}, D: d}
	h := d.Historia
	niveis := map[Pericia]int{}
	for k, xp := range d.XP {
		niveis[k] = NivelDoXp(xp)
	}
	hist := PerfilHistoria{Desde: agora, Abates: map[string]int{}}
	if h != nil {
		hist.Desde = h.Desde
		if len(h.Abates) > 0 {
			abates := make(map[string]int, len(h.Abates))
			for k, v := range h.Abates {
				abates[k] = v
			}
			hist.Abates = abates
		}
		hist.Mortes = h.Mortes
		hist.Contratos = h.Contratos
		hist.Missoes = h.Missoes
		hist.Coletados = Contar(h.Itens)
	}
	equipado := make(map[Slot]string, len(d.Equipado))
	for k, v := range d.Equipado {
		equipado[k] = v
	}
	frase := ""
	if d.Frase != "" {
		frase = d.Frase
	}
	var conq *FichaConquistas
	if m.Feitos != nil {
		conq = m.Feitos.FichaCom(conta, d, tem, ehMorador)
	}
	return &Perfil{
		ID:         "j" + strconv.FormatInt(conta, 10),
		Nome:       d.Nome,
		Frase:      frase,
		Aparencia:  LerAparencia(d.Aparencia),
		Equipado:   equipado,
		Criado:     d.Criado,
		Controle:   controle,
		Niveis:     niveis,
		Patente:    m.patenteCom(d, ehMorador),
		Titulo:     d.Titulo,
		VidaMaxima: m.VidaMaxima(j),
		Ataque:     jsRound(m.Ataque(j)),
		Defesa:     jsRound(m.Defesa(j)),
		Historia:   hist,
		Conquistas: conq,
	}
}

// Perfil é o resumo público de um personagem pelo nome da conta.
func (m *Mundo) Perfil(nome string) *Perfil {
	conta, ok := m.Banco.ContaPorNome(nome)
	if !ok || m.Banco.ExclusaoMarcada(conta) {
		return nil
	}
	if p := m.Jogadores[conta]; p != nil {
		return m.PerfilOnline(p)
	}
	d, _ := m.Banco.CarregarPersonagem(conta)
	if d == nil {
		return nil
	}
	ehMorador := m.Moradores[conta]
	var tem map[string]LinhaConquista
	if m.Feitos != nil && m.Feitos.Mostra() && !ehMorador {
		tem = m.Feitos.gravadas(conta)
	}
	return m.MontarPerfil(conta, d, tem, nil, m.Agora, ehMorador)
}

// Conectar avisa que um cliente chegou; devolve o balanço da ausência, se havia.
func (m *Mundo) Conectar(p *Jogador) *Balanco {
	p.Conexoes++
	p.SoltaEm = 0
	p.D.UltimaPresenca = m.Agora
	MarcarEuSujo(p, EuTudoMask)
	if p.Conexoes > 1 {
		return nil
	}
	a := p.D.Ausencia
	p.D.Ausencia = nil
	return a
}

// AgenteAgiu marca o agente como presente. A presença vai também para a ficha, para um reinício do servidor
// não confundir um agente ativo com ninguém por perto; a ficha só é regravada depois de 1 minuto.
func (m *Mundo) AgenteAgiu(p *Jogador) {
	p.AgenteEm = m.Agora
	if m.Agora-p.D.UltimaPresenca >= 60_000 {
		p.D.UltimaPresenca = m.Agora
		MarcarDBSujo(p)
	}
}

// Desconectar avisa que um cliente saiu.
func (m *Mundo) Desconectar(p *Jogador) {
	p.Conexoes = maxInt(0, p.Conexoes-1)
	if p.Conexoes > 0 {
		return
	}
	p.Direcao = nil
	p.D.UltimaPresenca = m.Agora
	p.D.Ausencia = novoBalanco(m.Agora)
	if p.Assumido || (p.D.Plano != nil && (p.D.Plano.Situacao == "pausado" || p.D.Plano.Pausar)) {
		p.SoltaEm = m.Agora + voltaDoHumano
	}
	MarcarDBSujo(p)
	if m.Banco.Salvar(p.D.ID, p.D) == nil {
		p.DBSujo = false
		p.salvarTentarEm = 0
		m.limparFalhaSalvo(p.D.ID)
	}
}

func (m *Mundo) soltar(p *Jogador) {
	p.SoltaEm = 0
	m.Retomar(p)
	if p.D.Ausencia != nil {
		av := append(append([]string{}, p.D.Ausencia.Avisos...), "Você saiu no comando e não voltou em 1 minuto: seu Eco retomou o controle.")
		if len(av) > 10 {
			av = av[len(av)-10:]
		}
		p.D.Ausencia.Avisos = av
	}
}

// Retirar tira do vale um personagem do servidor que não existe mais. O que é dele fica guardado.
func (m *Mundo) Retirar(id int64) {
	p := m.Jogadores[id]
	if p == nil {
		return
	}
	m.EncerrarPlano(p, "parado", "Deixou a estrada.")
	if m.Banco.Salvar(p.D.ID, p.D) == nil {
		p.DBSujo = false
		p.salvarTentarEm = 0
		m.limparFalhaSalvo(p.D.ID)
	}
	m.tirar(p)
	delete(m.Jogadores, id)
	m.esquecer(p)
	if m.Feitos != nil {
		m.Feitos.Saiu(p)
	}
}

func (m *Mundo) podeSair(p *Jogador) bool {
	if m.Moradores[p.D.ID] {
		return false
	}
	if p.Conexoes > 0 || p.SoltaEm != 0 || len(p.Ouvintes) > 0 || p.RenasceEm != 0 || p.Veneno != nil || m.Agora-p.AgenteEm < AGENTE_PRESENTE || m.Agora-p.CombateEm < 10_000 {
		return false
	}
	if p.D.Plano == nil {
		return true
	}
	visto := max64i(p.D.UltimaPresenca, p.AgenteEm)
	// Iniciar um plano de agente também é presença: vale para a ficha salva sem a dele.
	if e := p.D.Plano; e.Origem == "agente" {
		visto = max64i(visto, e.Inicio)
	}
	if m.Agora-visto < limiteAusencia {
		return false
	}
	p.D.Interrompido = nil
	m.EncerrarPlano(p, "parado", "O Eco descansou: limite de tempo sem ninguém por perto.")
	return true
}

type loteSalvamento struct {
	seq         uint64
	dia         int64
	ids         []int64
	dados       []*DadosPersonagem
	demanda     map[string]Demanda
	chefes      map[string]chefeSalvo
	ocorrencias []LinhaOcorrencia
	medido      map[string][2]int64
}

func clonarPtrStr(p *string) *string {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func clonarPtrInt(p *int) *int {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func clonarPtrInt64(p *int64) *int64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func clonarPlano(p Plano) Plano {
	cp := p
	cp.Nome = clonarPtrStr(p.Nome)
	cp.Intencao = clonarPtrStr(p.Intencao)
	if p.Passos != nil {
		cp.Passos = make([]Passo, len(p.Passos))
		for i, s := range p.Passos {
			cp.Passos[i] = Passo{
				Acao:        s.Acao,
				Alvo:        clonarPtrStr(s.Alvo),
				Item:        clonarPtrStr(s.Item),
				Quantidade:  clonarPtrInt(s.Quantidade),
				Preco:       clonarPtrInt(s.Preco),
				X:           clonarPtrInt(s.X),
				Y:           clonarPtrInt(s.Y),
				Segundos:    clonarPtrInt(s.Segundos),
				Contrato:    clonarPtrInt64(s.Contrato),
				Dificuldade: clonarPtrStr(s.Dificuldade),
				Time:        clonarPtrInt(s.Time),
			}
		}
	}
	if p.Guarda != nil {
		g := *p.Guarda
		if g.Regioes != nil {
			g.Regioes = append([]string(nil), g.Regioes...)
		}
		cp.Guarda = &g
	}
	return cp
}

func clonarEstadoPlano(e *EstadoPlano) *EstadoPlano {
	if e == nil {
		return nil
	}
	cp := *e
	cp.Plano = clonarPlano(e.Plano)
	cp.UltimaQueda = clonarPtrInt64(e.UltimaQueda)
	cp.Prazo = clonarPtrInt64(e.Prazo)
	cp.PrimeiroEm = clonarPtrInt64(e.PrimeiroEm)
	cp.SemAlvoDesde = clonarPtrInt64(e.SemAlvoDesde)
	if e.Tempos != nil {
		cp.Tempos = make(map[Atividade]int64, len(e.Tempos))
		for k, v := range e.Tempos {
			cp.Tempos[k] = v
		}
	}
	if e.Duracoes != nil {
		cp.Duracoes = make([]*DuracaoPasso, len(e.Duracoes))
		for i, d := range e.Duracoes {
			if d != nil {
				dd := *d
				cp.Duracoes[i] = &dd
			}
		}
	}
	if e.Pendencias != nil {
		cp.Pendencias = make(map[int]string, len(e.Pendencias))
		for i, s := range e.Pendencias {
			cp.Pendencias[i] = s
		}
	}
	if e.Guardados != nil {
		cp.Guardados = copiarItens(e.Guardados)
	}
	cp.Ganhos = clonarBalanco(e.Ganhos)
	return &cp
}

// clonarDadosPersonagem cria uma cópia profunda imutável de DadosPersonagem
// para serialização e persistência fora de m.mu sem data races.
func clonarDadosPersonagem(d *DadosPersonagem) *DadosPersonagem {
	if d == nil {
		return nil
	}
	cp := *d
	if d.Aparencia != nil {
		cp.Aparencia = append(Aparencia(nil), d.Aparencia...)
	}
	cp.XP = clonarXP(d.XP)
	if d.Mochila != nil {
		cp.Mochila = make(map[string]int, len(d.Mochila))
		for k, v := range d.Mochila {
			cp.Mochila[k] = v
		}
	}
	if d.Cofre != nil {
		cp.Cofre = make(map[string]int, len(d.Cofre))
		for k, v := range d.Cofre {
			cp.Cofre[k] = v
		}
	}
	if d.Equipado != nil {
		cp.Equipado = make(map[Slot]string, len(d.Equipado))
		for k, v := range d.Equipado {
			cp.Equipado[k] = v
		}
	}
	if d.Contratos != nil {
		cp.Contratos = append([]Contrato(nil), d.Contratos...)
	}
	cp.Quadros = clonarQuadros(d.Quadros)
	if d.Grimorio != nil {
		cp.Grimorio = make(map[string]Plano, len(d.Grimorio))
		for k, v := range d.Grimorio {
			cp.Grimorio[k] = clonarPlano(v)
		}
	}
	cp.Plano = clonarEstadoPlano(d.Plano)
	cp.Interrompido = clonarEstadoPlano(d.Interrompido)
	if d.UltimoPlano != nil {
		u := clonarPlano(*d.UltimoPlano)
		cp.UltimoPlano = &u
	}
	cp.Ausencia = clonarBalanco(d.Ausencia)
	cp.Historia = clonarHistoria(d.Historia)
	cp.Sessao = clonarSessao(d.Sessao)
	if d.Primeiros != nil {
		pr := append([]string(nil), (*d.Primeiros)...)
		cp.Primeiros = &pr
	}
	cp.XpModo = clonarXpModo(d.XpModo)
	if d.Chao != nil {
		cp.Chao = append([]Monte(nil), d.Chao...)
	}
	if d.Titulos != nil {
		cp.Titulos = append([]string(nil), d.Titulos...)
	}
	cp.Feitos = clonarFeitos(d.Feitos)
	if d.Folego != nil {
		f := *d.Folego
		cp.Folego = &f
	}
	if d.Desgaste != nil {
		cp.Desgaste = make(map[string]float64, len(d.Desgaste))
		for k, v := range d.Desgaste {
			cp.Desgaste[k] = v
		}
	}
	if d.Revanches != nil {
		cp.Revanches = clonarMapaInt(d.Revanches)
	}
	if d.RevanchesAtivas != nil {
		cp.RevanchesAtivas = make(map[string]bool, len(d.RevanchesAtivas))
		for k, v := range d.RevanchesAtivas {
			cp.RevanchesAtivas[k] = v
		}
	}
	if d.AgenteGastos != nil {
		cp.AgenteGastos = append([]GastoAgente(nil), d.AgenteGastos...)
	}
	return &cp
}

func (m *Mundo) reaplicarFalhasSalvo() {
	m.saveMu.Lock()
	ids := m.falhaSalvoIDs
	caixa := m.falhaCaixaDia
	m.falhaSalvoIDs = nil
	m.falhaCaixaDia = nil
	m.saveMu.Unlock()

	for id := range ids {
		if p := m.Jogadores[id]; p != nil {
			p.DBSujo = true
		}
	}
	for k, v := range caixa {
		cur := m.caixaDia[k]
		cur[0] += v[0]
		cur[1] += v[1]
		m.caixaDia[k] = cur
	}
}

func (m *Mundo) salvamentoEmVoo(id int64) bool {
	m.saveMu.Lock()
	emVoo := m.saveEmVoo[id]
	m.saveMu.Unlock()
	return emVoo
}

func (m *Mundo) falhouSalvamento(id int64) bool {
	m.saveMu.Lock()
	falhou := m.falhaSalvoIDs[id]
	m.saveMu.Unlock()
	return falhou
}

func (m *Mundo) limparFalhaSalvo(id int64) {
	m.saveMu.Lock()
	delete(m.falhaSalvoIDs, id)
	m.saveMu.Unlock()
}

func (m *Mundo) registrarFalhaLoteTravado(lote *loteSalvamento) {
	if lote == nil {
		return
	}
	if len(lote.ids) > 0 {
		if m.falhaSalvoIDs == nil {
			m.falhaSalvoIDs = make(map[int64]bool, len(lote.ids))
		}
		for _, id := range lote.ids {
			m.falhaSalvoIDs[id] = true
		}
	}
	if len(lote.medido) > 0 {
		if m.falhaCaixaDia == nil {
			m.falhaCaixaDia = make(map[string][2]int64, len(lote.medido))
		}
		for k, v := range lote.medido {
			cur := m.falhaCaixaDia[k]
			cur[0] += v[0]
			cur[1] += v[1]
			m.falhaCaixaDia[k] = cur
		}
	}
}

func (m *Mundo) registrarFalhaLote(lote *loteSalvamento) {
	if lote == nil {
		return
	}
	m.saveMu.Lock()
	m.registrarFalhaLoteTravado(lote)
	m.saveMu.Unlock()
}

func (m *Mundo) montarLoteSalvamento(todos, clonar bool) *loteSalvamento {
	m.reaplicarFalhasSalvo()
	lote := &loteSalvamento{
		seq:     m.Banco.ProxSeqGravacao(),
		dia:     InicioDoDia(m.Agora),
		demanda: make(map[string]Demanda, len(m.demanda)),
		chefes:  m.snapshotChefes(),
		medido:  make(map[string][2]int64, len(m.caixaDia)),
	}
	for k, v := range m.demanda {
		lote.demanda[k] = v
	}
	for k, v := range m.caixaDia {
		lote.medido[k] = v
		delete(m.caixaDia, k)
	}
	if m.Eventos != nil {
		lote.ocorrencias = m.Eventos.SnapshotLinhas()
	}
	for _, p := range m.Jogadores {
		if todos || p.DBSujo {
			lote.ids = append(lote.ids, p.D.ID)
			if clonar {
				lote.dados = append(lote.dados, clonarDadosPersonagem(p.D))
			} else {
				lote.dados = append(lote.dados, p.D)
			}
			p.DBSujo = false
		}
	}
	return lote
}

// persistirLote grava o lote numa transação só. Se ela falhar, tenta cada parte separada: uma ficha ou um
// registro com erro não pode impedir o resto de ser salvo. Devolve o que ficou sem gravar, ou nil.
func (m *Mundo) persistirLote(lote *loteSalvamento) *loteSalvamento {
	if lote == nil || m.Banco == nil {
		return nil
	}
	medir := func(k string, v [2]int64) error {
		partes := strings.SplitN(k, "|", 2)
		morador := len(partes) == 2 && partes[1] == "1"
		return m.Banco.SomarEconomia(lote.dia, partes[0], morador, v[0], v[1])
	}
	err := m.Banco.Transacao(func() error {
		if err := m.Banco.SalvarLoteComSeq(lote.dados, lote.seq); err != nil {
			return err
		}
		if err := m.Banco.Gravar("demanda", lote.demanda); err != nil {
			return err
		}
		if err := m.Banco.Gravar("chefes", lote.chefes); err != nil {
			return err
		}
		for _, oc := range lote.ocorrencias {
			if err := m.Banco.GravarOcorrencia(oc); err != nil {
				return err
			}
		}
		for k, v := range lote.medido {
			if err := medir(k, v); err != nil {
				return err
			}
		}
		return nil
	})
	if err == nil {
		return nil
	}
	fmt.Fprintf(os.Stderr, "Salvamento: o lote de %d personagem(ns) falhou: %v\n", len(lote.dados), err)

	// Com o banco fora do ar, tentar parte por parte só faria esperar: tudo volta no próximo salvamento.
	ctx, cancelar := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelar()
	if err := m.Banco.DB.PingContext(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Salvamento: banco fora do ar, nada foi gravado: %v\n", err)
		return lote
	}

	resto := &loteSalvamento{medido: map[string][2]int64{}}
	m.salvarDividindo(lote.dados, lote.seq, resto)
	// Cada parte tem a sua transação: no PostgreSQL, um erro dentro de uma transação condena o resto dela.
	// Demanda, chefes e ocorrências não entram em resto porque todo salvamento já os grava de novo.
	parte := func(nome string, f func() error) bool {
		err := m.Banco.Transacao(f)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Salvamento: %s ficou sem gravar: %v\n", nome, err)
		}
		return err == nil
	}
	parte("a demanda", func() error { return m.Banco.Gravar("demanda", lote.demanda) })
	parte("o estado dos chefes", func() error { return m.Banco.Gravar("chefes", lote.chefes) })
	for _, oc := range lote.ocorrencias {
		parte("a ocorrência "+oc.ID, func() error { return m.Banco.GravarOcorrencia(oc) })
	}
	for k, v := range lote.medido {
		if !parte("a medida de ouro "+k, func() error { return medir(k, v) }) {
			resto.medido[k] = v
		}
	}
	return resto
}

// salvarDividindo grava as fichas partindo a lista ao meio a cada erro, até isolar as que não gravam.
// Assim um defeito numa ficha custa poucas transações, e não uma por personagem.
func (m *Mundo) salvarDividindo(dados []*DadosPersonagem, seq uint64, resto *loteSalvamento) {
	if len(dados) == 0 {
		return
	}
	err := m.Banco.SalvarLoteComSeq(dados, seq)
	if err == nil {
		return
	}
	if len(dados) == 1 {
		fmt.Fprintf(os.Stderr, "Salvamento: a conta %d ficou sem gravar: %v\n", dados[0].ID, err)
		resto.ids = append(resto.ids, dados[0].ID)
		return
	}
	meio := len(dados) / 2
	m.salvarDividindo(dados[:meio], seq, resto)
	m.salvarDividindo(dados[meio:], seq, resto)
}

// AguardarSalvamento espera o término de qualquer gravação assíncrona em andamento.
// Seguro chamar com ou sem m.mu tomado (a goroutine de gravação nunca adquire m.mu).
func (m *Mundo) AguardarSalvamento() {
	if m == nil {
		return
	}
	m.saveWg.Wait()
}

// SalvarTudoAssincrono clona os jogadores com DBSujo sob m.mu (< 1 ms) e executa
// SalvarLote em goroutine serializada fora de m.mu. Se um salvamento já estiver em curso,
// pula este ciclo preservando DBSujo para o próximo. Chamar sob m.mu.
func (m *Mundo) SalvarTudoAssincrono() {
	m.saveMu.Lock()
	if m.saveEmCurso || m.saveFechado {
		m.saveMu.Unlock()
		return
	}
	m.saveEmCurso = true
	m.saveWg.Add(1)
	m.saveMu.Unlock()

	lote := m.montarLoteSalvamento(false, true)
	if len(lote.ids) > 0 {
		m.saveMu.Lock()
		if m.saveEmVoo == nil {
			m.saveEmVoo = make(map[int64]bool, len(lote.ids))
		}
		for _, id := range lote.ids {
			m.saveEmVoo[id] = true
		}
		m.saveMu.Unlock()
	}
	go func() {
		concluiu := false
		defer func() {
			m.saveMu.Lock()
			if !concluiu && len(lote.ids) > 0 {
				if m.falhaSalvoIDs == nil {
					m.falhaSalvoIDs = make(map[int64]bool, len(lote.ids))
				}
				for _, id := range lote.ids {
					m.falhaSalvoIDs[id] = true
				}
			}
			for _, id := range lote.ids {
				delete(m.saveEmVoo, id)
			}
			m.saveEmCurso = false
			m.saveMu.Unlock()
			m.saveWg.Done()
		}()
		resto := m.persistirLote(lote)
		// Atualiza falhaSalvoIDs antes de limpar saveEmVoo sob a mesma trava folha.
		m.saveMu.Lock()
		m.registrarFalhaLoteTravado(resto)
		concluiu = true
		m.saveMu.Unlock()
	}()
}

// SalvarTudo drena qualquer gravação assíncrona em curso e grava sincronamente os jogadores
// com alterações persistentes (DBSujo), demanda, chefes, eventos e a medida diária de ouro.
func (m *Mundo) SalvarTudo() { m.salvarMundo(false) }

// SalvarAgora drena qualquer gravação assíncrona em curso e força a gravação síncrona de
// todos os jogadores em memória (independente de DBSujo).
func (m *Mundo) SalvarAgora() { m.salvarMundo(true) }

// Fechar impede novos salvamentos assíncronos, aguarda os em curso e persiste todos os jogadores.
func (m *Mundo) Fechar() {
	m.Travar()
	m.saveMu.Lock()
	m.saveFechado = true
	m.saveMu.Unlock()
	m.SalvarAgora()
	m.Destravar()
}

func (m *Mundo) salvarMundo(todos bool) {
	m.AguardarSalvamento()
	lote := m.montarLoteSalvamento(todos, false)
	if resto := m.persistirLote(lote); resto != nil {
		m.registrarFalhaLote(resto)
		m.reaplicarFalhasSalvo()
	}
}

type retratoMundo struct {
	p            *Jogador
	ouro         int64
	vida         float64
	mochila      map[string]int
	cofre        map[string]int
	xp           map[Pericia]int
	xpModo       XpPorModo
	contratos    []Contrato
	proxContr    int64
	quadros      map[string]*Quadro
	fragmentos   int
	titulos      []string
	titulo       string
	ausencia     *Balanco
	historia     *HistoriaDeVida
	feitos       *DadosFeitos
	balanco      *Balanco
	plano        *EstadoPlano
	ganhos       *Balanco
	sessao       *Sessao
	folego       *Folego
	agenteGastos []GastoAgente
}

func clonarXP(src map[Pericia]int) map[Pericia]int {
	if src == nil {
		return nil
	}
	out := make(map[Pericia]int, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

func clonarXpModo(src XpPorModo) XpPorModo {
	if src == nil {
		return nil
	}
	out := make(XpPorModo, len(src))
	for k, v := range src {
		out[k] = clonarXP(v)
	}
	return out
}

func clonarQuadros(src map[string]*Quadro) map[string]*Quadro {
	if src == nil {
		return nil
	}
	out := make(map[string]*Quadro, len(src))
	for k, q := range src {
		if q == nil {
			continue
		}
		cp := *q
		if q.Etapa != nil {
			et := *q.Etapa
			cp.Etapa = &et
		}
		out[k] = &cp
	}
	return out
}

// Atomico executa f numa transação SQLite e desfaz memória, efeitos, economia e avisos em caso de erro.
func (m *Mundo) Atomico(contas []int64, f func() error) error {
	vistos := map[int64]bool{}
	antes := make([]retratoMundo, 0, len(contas))
	for _, id := range contas {
		if vistos[id] {
			continue
		}
		vistos[id] = true
		p := m.Jogadores[id]
		if p == nil {
			continue
		}
		var contr []Contrato
		if p.D.Contratos != nil {
			contr = append([]Contrato(nil), p.D.Contratos...)
		}
		var tits []string
		if p.D.Titulos != nil {
			tits = append([]string(nil), p.D.Titulos...)
		}
		var ganhos *Balanco
		if p.D.Plano != nil {
			ganhos = clonarBalanco(p.D.Plano.Ganhos)
		}
		var folego *Folego
		if p.D.Folego != nil {
			fcp := *p.D.Folego
			folego = &fcp
		}
		var agenteGastos []GastoAgente
		if p.D.AgenteGastos != nil {
			agenteGastos = append([]GastoAgente(nil), p.D.AgenteGastos...)
		}
		antes = append(antes, retratoMundo{
			p: p, ouro: p.D.Ouro, vida: p.D.Vida,
			mochila: clonarMapaInt(p.D.Mochila), cofre: clonarMapaInt(p.D.Cofre),
			xp: clonarXP(p.D.XP), xpModo: clonarXpModo(p.D.XpModo),
			contratos: contr, proxContr: p.D.ProximoContrato, quadros: clonarQuadros(p.D.Quadros),
			fragmentos: p.D.Fragmentos, titulos: tits, titulo: p.D.Titulo,
			ausencia: clonarBalanco(p.D.Ausencia), historia: clonarHistoria(p.D.Historia),
			feitos:  clonarFeitos(p.D.Feitos),
			balanco: clonarBalanco(p.Balanco), plano: p.D.Plano, ganhos: ganhos,
			sessao: clonarSessao(p.D.Sessao), folego: folego, agenteGastos: agenteGastos,
		})
	}
	caixaAntes := make(map[string][2]int64, len(m.caixaDia))
	for k, v := range m.caixaDia {
		caixaAntes[k] = v
	}
	efeitosAntes := len(m.Efeitos)
	var desfazerFeitos func()
	if m.Feitos != nil {
		desfazerFeitos = m.Feitos.Foto(contas)
	}
	var avisos []eventoRetido
	m.retidos = &avisos
	err := m.Banco.Transacao(f)
	m.retidos = nil
	if err != nil {
		for _, r := range antes {
			r.p.D.Ouro = r.ouro
			r.p.D.Vida = r.vida
			r.p.D.Mochila = r.mochila
			r.p.D.Cofre = r.cofre
			r.p.D.XP = r.xp
			r.p.D.XpModo = r.xpModo
			r.p.D.Contratos = r.contratos
			r.p.D.ProximoContrato = r.proxContr
			r.p.D.Quadros = r.quadros
			r.p.D.Fragmentos = r.fragmentos
			r.p.D.Titulos = r.titulos
			r.p.D.Titulo = r.titulo
			r.p.D.Ausencia = r.ausencia
			r.p.D.Historia = r.historia
			r.p.D.Feitos = r.feitos
			r.p.Balanco = r.balanco
			r.p.D.Sessao = r.sessao
			r.p.D.Folego = r.folego
			r.p.D.AgenteGastos = r.agenteGastos
			r.p.sessaoVer++
			if r.plano != nil {
				r.plano.Ganhos = r.ganhos
			}
			MarcarEuSujo(r.p, EuTudoMask)
			m.mudou(r.p)
		}
		m.caixaDia = caixaAntes
		m.Efeitos = m.Efeitos[:efeitosAntes]
		if desfazerFeitos != nil {
			desfazerFeitos()
		}
		return err
	}
	for _, a := range avisos {
		m.Evento(a.p, a.tipo, a.texto)
	}
	return nil
}

// ===== eventos ===========================================================

// Evento põe uma linha no diário do personagem e avisa quem estiver ouvindo.
func (m *Mundo) Evento(p *Jogador, tipo, texto string) {
	if m.retidos != nil {
		*m.retidos = append(*m.retidos, eventoRetido{p: p, tipo: tipo, texto: texto})
		return
	}
	m.seq++
	e := Evento{Seq: m.seq, T: m.Agora, Tipo: tipo, Texto: texto}
	p.Eventos = append(p.Eventos, e)
	if len(p.Eventos) > 80 {
		p.Eventos = p.Eventos[1:]
	}
	for _, o := range append([]*Ouvinte{}, p.Ouvintes...) {
		o.F(e)
	}
}

// Efeito emite um efeito visual/sonoro no mapa.
func (m *Mundo) Efeito(x, y int, f map[string]any) { m.efeito(x, y, f) }

func (m *Mundo) efeito(x, y int, f map[string]any) {
	sala := m.sala
	if id, ok := f["i"].(string); ok && sala == SalaMundo {
		if e := m.Entidades[id]; e != nil {
			sala = e.GetCorpo().SalaID
		}
	}
	m.Efeitos = append(m.Efeitos, Efeito{X: x, Y: y, F: f, SalaID: sala})
}

// Primeiro marca um dos primeiros passos de quem acabou de chegar.
func (m *Mundo) Primeiro(p *Jogador, passo string) {
	if p.D.Primeiros == nil {
		return
	}
	l := *p.D.Primeiros
	for _, x := range l {
		if x == passo {
			return
		}
	}
	l = append(l, passo)
	p.D.Primeiros = &l
	MarcarEuSujo(p, EuPrimeiros)
	if len(l) == len(PrimeirosLista) {
		p.D.Primeiros = nil
		m.Evento(p, "primeiros", "Primeiros passos completos. Daqui em diante, o vale é seu.")
	}
}

func (m *Mundo) anotar(p *Jogador, f func(b *Balanco)) {
	f(p.Balanco)
	if p.D.Ausencia != nil {
		f(p.D.Ausencia)
	}
	if p.D.Historia != nil {
		f(&p.D.Historia.Balanco)
	}
	if e := p.D.Plano; e != nil && e.Situacao == "rodando" {
		if e.Ganhos == nil {
			e.Ganhos = novoBalanco(m.Agora)
		}
		f(e.Ganhos)
	}
}

// TomarBalanco entrega o balanço acumulado e começa outro.
func (m *Mundo) TomarBalanco(p *Jogador) *Balanco {
	b := p.Balanco
	p.Balanco = novoBalanco(m.Agora)
	return b
}

// GanharXp soma experiência numa perícia, sobe de nível e reabre os quadros.
func (m *Mundo) GanharXp(p *Jogador, per Pericia, xp int, modoOpt ...string) {
	antes := m.Nivel(p, per)
	patente := m.patente(p.D)
	modo := m.Controle(p)
	if len(modoOpt) > 0 && modoOpt[0] != "" {
		modo = modoOpt[0]
	}
	p.D.XP[per] += xp
	if modo != "m" {
		if p.D.XpModo == nil {
			p.D.XpModo = XpPorModo{}
		}
		if p.D.XpModo[Modo(modo)] == nil {
			p.D.XpModo[Modo(modo)] = map[Pericia]int{}
		}
		p.D.XpModo[Modo(modo)][per] += xp
	}
	m.anotar(p, func(b *Balanco) { b.XP[per] += xp })
	m.naSessao(p, func(s *Sessao) {
		mais(&s.XP, per, xp)
		mais(&s.Janela.XP, per, xp)
		s.modo(modo).XP += xp
	})
	depois := m.Nivel(p, per)
	if depois > antes {
		if per == PericiaCombate {
			p.D.Vida = float64(m.VidaMaxima(p))
			p.Mudou |= MudVida | MudMaxVidaLv
			m.tocarLook(p)
			maskSubiu := EuVitals | EuDicas
			if m.Folego {
				maskSubiu |= EuFolego
			}
			MarcarEuSujo(p, maskSubiu)
		}
		m.Contratos.Renovar(p) // nível novo pode preencher quadros que estavam sem pedido ao alcance
		m.efeito(p.X, p.Y, map[string]any{"k": "nivel", "i": p.ID, "p": PERICIAS[string(per)], "n": depois})
		m.Evento(p, "nivel", fmt.Sprintf("%s subiu para o nível %d.", PERICIAS[string(per)], depois))
		nova := m.patente(p.D)
		if nova != nil && (patente == nil || *nova != *patente) {
			m.tocarLook(p)
			m.Evento(p, "patente", fmt.Sprintf("Nova patente: %s!", PATENTES[*nova].Nome))
		}
		if m.Feitos != nil {
			m.Feitos.Subiu(p, per)
		}
		m.mudou(p)
	}
	MarcarEuSujo(p, EuXP)
}

// GanharOuro soma ouro ao personagem e registra a origem na medida diária.
func (m *Mundo) GanharOuro(p *Jogador, n int64, origemOpt ...string) {
	if n != 0 {
		p.D.Ouro += n
		origem := ""
		if len(origemOpt) > 0 {
			origem = origemOpt[0]
		}
		m.anotar(p, func(b *Balanco) { b.Ouro += n })
		m.naSessao(p, func(s *Sessao) { s.ouro(origem, n) })
		if origem != "" {
			m.MedirOuro(p, origem, n)
		}
		MarcarEuSujo(p, EuOuro)
	}
}

// GastarOuro subtrai ouro do personagem e registra a saída na medida diária.
func (m *Mundo) GastarOuro(p *Jogador, n int64, origem string) {
	if n != 0 {
		p.D.Ouro -= n
		m.anotar(p, func(b *Balanco) { b.Ouro -= n })
		m.naSessao(p, func(s *Sessao) { s.ouro(origem, -n) })
		if origem != "" {
			m.MedirOuro(p, origem, -n)
		}
		MarcarEuSujo(p, EuOuro)
	}
}

// MedirOuro acumula ouro criado (n>0) ou destruído (n<0) para o relatório econômico diário.
func (m *Mundo) MedirOuro(p *Jogador, origem string, n int64) {
	mor := "0"
	if p != nil && m.Moradores[p.D.ID] {
		mor = "1"
	}
	k := origem + "|" + mor
	v := m.caixaDia[k]
	if n > 0 {
		v[0] += n
	} else {
		v[1] += -n
	}
	m.caixaDia[k] = v
}

// Guardar põe itens direto no cofre sem conferir espaço (quem chama já conferiu).
func (m *Mundo) Guardar(p *Jogador, item string, n int) {
	p.D.Cofre[item] += n
	m.anotar(p, func(b *Balanco) { b.Itens[item] += n })
	m.naSessao(p, func(s *Sessao) { mais(&s.Conseguidos, item, n) })
	MarcarEuSujo(p, EuCofre)
}

// Capacidade é quanto a mochila aguenta com os alforjes que ele tem.
func (m *Mundo) Capacidade(p *Jogador) int {
	return ESPACOS_MOCHILA + ESPACOS_POR_ALFORJE*p.D.Alforjes
}

// PrecoAlforje é o preço da próxima ampliação, ou nil se já está no máximo.
func (m *Mundo) PrecoAlforje(p *Jogador) *int {
	if p.D.Alforjes >= len(PRECO_ALFORJES) {
		return nil
	}
	v := PRECO_ALFORJES[p.D.Alforjes]
	return &v
}

// Espaco é quanto ainda cabe na mochila; zero quando ela já passou do limite.
func (m *Mundo) Espaco(p *Jogador) int { return maxInt(0, m.Capacidade(p)-Contar(p.D.Mochila)) }

// receber: guarda na mochila o que couber e devolve quanto coube.
func (m *Mundo) receber(p *Jogador, item string, n int) int { return m.receberComo(p, item, n, false) }

// receberComo separa, na sessão, o que foi comprado do que foi conseguido.
func (m *Mundo) receberComo(p *Jogador, item string, n int, comprado bool) int {
	cabe := maxInt(0, minInt(n, m.Espaco(p)))
	if cabe > 0 {
		p.D.Mochila[item] += cabe
		MarcarEuSujo(p, EuInv)
		m.anotar(p, func(b *Balanco) { b.Itens[item] += cabe })
		m.naSessao(p, func(s *Sessao) {
			if comprado {
				mais(&s.Comprados, item, cabe)
			} else {
				mais(&s.Conseguidos, item, cabe)
			}
		})
		for _, r := range RECURSOS {
			if r.Item == item {
				m.Primeiro(p, "coletar")
				break
			}
		}
	}
	return cabe
}

func (m *Mundo) receberOuDeixar(p *Jogador, item string, n int, x, y int) int {
	veio := m.receber(p, item, n)
	if veio >= n {
		return veio
	}
	m.porNoChao(p, item, n-veio, x, y, false)
	if m.Agora >= p.AvisoChaoEm {
		p.AvisoChaoEm = m.Agora + 30_000
		m.Evento(p, "aviso", fmt.Sprintf("Mochila cheia: %d× %s no chão. Só você pode pegar, por %d minutos.", n-veio, ITENS[item].Nome, DuraNoChao/60_000))
	}
	return veio
}

func (m *Mundo) porNoChao(p *Jogador, item string, n int, x, y int, largado bool) {
	ate := m.Agora + DuraNoChao
	for i := range p.D.Chao {
		s := &p.D.Chao[i]
		if s.Item == item && s.X == x && s.Y == y && s.Largado == largado {
			s.N += n
			s.Ate = ate
			MarcarEuSujo(p, EuChao)
			return
		}
	}
	id := p.D.ProximoMonte
	if id == 0 {
		id = 1
	}
	p.D.ProximoMonte = id + 1
	p.D.Chao = append(p.D.Chao, Monte{ID: id, Item: item, N: n, X: x, Y: y, Ate: ate, Largado: largado})
	if len(p.D.Chao) > MaxNoChao {
		pior := 0
		piorVal := ITENS[p.D.Chao[0].Item].Preco * p.D.Chao[0].N
		for i := 1; i < len(p.D.Chao); i++ {
			v := ITENS[p.D.Chao[i].Item].Preco * p.D.Chao[i].N
			if v < piorVal {
				pior = i
				piorVal = v
			}
		}
		p.D.Chao = append(p.D.Chao[:pior], p.D.Chao[pior+1:]...)
	}
	MarcarEuSujo(p, EuChao)
}

func (m *Mundo) recolher(p *Jogador, comLargados bool) int {
	total := 0
	for i := range p.D.Chao {
		s := &p.D.Chao[i]
		if cheb(p.X, p.Y, s.X, s.Y) > 1 || s.Ate <= m.Agora || (s.Largado && !comLargados) {
			continue
		}
		q := minInt(s.N, m.Espaco(p))
		if q < 1 {
			break
		}
		if s.Largado {
			p.D.Mochila[s.Item] += q
		} else {
			m.receber(p, s.Item, q)
		}
		s.N -= q
		total += q
		m.efeito(p.X, p.Y, map[string]any{"k": "item", "i": p.ID, "t": s.Item, "q": q})
	}
	if total > 0 {
		resto := p.D.Chao[:0]
		for _, s := range p.D.Chao {
			if s.N > 0 {
				resto = append(resto, s)
			}
		}
		p.D.Chao = resto
		MarcarEuSujo(p, EuInv|EuChao)
	}
	return total
}

func (m *Mundo) montePerto(p *Jogador, comLargados bool, dist int) *Monte {
	var melhor *Monte
	melhorD := 0
	for i := range p.D.Chao {
		s := &p.D.Chao[i]
		if s.Ate <= m.Agora || (!comLargados && s.Largado) {
			continue
		}
		d := cheb(p.X, p.Y, s.X, s.Y)
		if dist >= 0 && d > dist {
			continue
		}
		if p.Evitar["s"+strconv.Itoa(s.ID)] >= m.Agora {
			continue
		}
		if melhor == nil || d < melhorD {
			melhor = s
			melhorD = d
		}
	}
	return melhor
}

// TirarDe tira n unidades de um mapa de itens, apagando a chave se zerar.
func (m *Mundo) TirarDe(mapa map[string]int, item string, n int) {
	tirarDe(mapa, item, n)
}

// ===== comandos ==========================================================

// assumir: o humano mexeu no personagem: pausa o plano e, se havia agente, tranca o agente até ser devolvido.
func (m *Mundo) assumir(p *Jogador) {
	e := p.D.Plano
	p.OrdemEm = m.Agora
	if !p.Assumido && ((e != nil && e.Origem == "agente" && e.Situacao == "rodando") || (m.Agora-p.AgenteEm < 120_000 && p.AgenteEm > 0)) {
		p.Assumido = true
		m.Evento(p, "humano", "Você assumiu o controle. O agente espera até você devolver.")
	}
	if e != nil {
		e.Pausar = false
		if e.Situacao == "rodando" {
			e.Situacao = "pausado"
		}
	}
	if p.D.Interrompido != nil {
		p.D.Interrompido.Situacao = "pausado"
	}
	p.Foco = nil
	p.Rota = nil
	m.definirFuga(p, false)
	m.definirGuarda(p, false)
	p.Guardando = false
	p.EsperaAte = 0
	m.largar(p)
	MarcarEuSujo(p, EuFlags|EuPlano|EuAlvo)
	m.tocarLook(p)
}

// Tomar é o botão "Assumir": segura o personagem sem precisar andar.
func (m *Mundo) Tomar(p *Jogador) {
	m.assumir(p)
	p.Direcao = nil
}

// mochilaCheia avisa quem mandou pegar algo sem ter onde pôr.
func (m *Mundo) mochilaCheia(p *Jogador) bool {
	if m.Espaco(p) > 0 {
		return false
	}
	m.Evento(p, "aviso", "A mochila está cheia.")
	return true
}

// ordenar assume para cumprir um clique e devolve o que chamar se o jogo recusar a ordem: sem nada para fazer,
// quem estava em guarda continua nela, e quem recuava continua recuando.
func (m *Mundo) ordenar(p *Jogador) (recusada func()) {
	guarda, recuava := p.D.EmGuarda, p.D.Fuga
	m.assumir(p)
	p.Direcao = nil
	return func() {
		if guarda {
			m.definirGuarda(p, true)
			m.definirFuga(p, recuava)
		}
	}
}

func (m *Mundo) largar(p *Jogador) {
	if p.Progresso != nil {
		p.Progresso = nil
		p.Mudou |= MudAcao
		MarcarEuSujo(p, EuProgresso)
		m.mudou(p)
	}
}

// Mover segura a direção (o humano andando).
func (m *Mundo) Mover(p *Jogador, x, y int) {
	if p.RenasceEm != 0 {
		p.Direcao = nil
		return
	}
	dx, dy := sinal(x), sinal(y)
	if dx == 0 && dy == 0 {
		p.Direcao = nil
		return
	}
	p.OrdemEm = m.Agora
	if p.Direcao == nil {
		m.assumir(p)
	}
	m.Primeiro(p, "andar")
	p.Direcao = &Direcao{X: dx, Y: dy}
}

// IrPara manda o personagem caminhar até um ponto.
func (m *Mundo) IrPara(p *Jogador, x, y int) {
	if p.RenasceEm != 0 || !m.Mapa.Dentro(x, y) {
		return
	}
	recusada := m.ordenar(p)
	m.Primeiro(p, "andar")
	extra := 1
	if m.Mapa.Livre(x, y) {
		extra = 0
	}
	if rota := m.Mapa.Caminho(p.X, p.Y, x, y, extra); len(rota) > 0 {
		p.Rota = rota
		p.RotaPara = "manual"
	} else {
		recusada()
	}
}

// Mirar aponta o foco para uma criatura, um recurso ou um monte no chão.
func (m *Mundo) Mirar(p *Jogador, id string) {
	if p.RenasceEm != 0 {
		return
	}
	for _, s := range p.D.Chao {
		if "s"+strconv.Itoa(s.ID) == id {
			recusada := m.ordenar(p)
			if m.mochilaCheia(p) {
				recusada()
				return
			}
			p.Foco = &Foco{Tipo: "pegar", ID: id}
			return
		}
	}
	e, ok := m.Entidades[id]
	if !ok {
		return
	}
	c := e.GetCorpo()
	if c.Classe == "j" {
		return
	}
	recusada := m.ordenar(p)
	if cc, ok := e.(*CriaturaViva); ok && cc.Evento != "" {
		pal := m.palcoDe(cc)
		if pal == nil {
			m.Evento(p, "aviso", "Os eventos estão desligados neste servidor.")
			recusada()
			return
		}
		if r := pal.EntrarNaLuta(p, cc.Evento); !r.Ok {
			m.Evento(p, "aviso", r.Erro)
			recusada()
			return
		}
	}
	if c.Classe == "r" {
		r := RECURSOS[e.(*NoRecurso).Tipo]
		if m.Nivel(p, r.Pericia) < r.Nivel {
			m.Evento(p, "aviso", fmt.Sprintf("%s exige %s nível %d.", r.Nome, PERICIAS[string(r.Pericia)], r.Nivel))
			recusada()
			return
		}
		if m.mochilaCheia(p) {
			recusada()
			return
		}
		p.Foco = &Foco{Tipo: "coletar", ID: id}
		return
	}
	p.Foco = &Foco{Tipo: "atacar", ID: id}
}

// AgentePode diz por que um agente não pode controlar o personagem, ou "" se pode.
func (m *Mundo) AgentePode(p *Jogador) string {
	if !p.D.AgentePermitido {
		return "O dono do personagem desligou o controle por agente. Peça para religar no painel \"Eco\" do jogo."
	}
	if p.Assumido {
		return "O humano assumiu o controle do personagem. Espere ele devolver (use aguardar) e não insista."
	}
	if p.D.Plano != nil && p.D.Plano.Pausar {
		return "O humano pediu para pausar em um lugar seguro. Espere ele devolver o controle (use aguardar)."
	}
	return ""
}

// ConferirPlano valida o plano e simula os pré-requisitos passo a passo, sem começar nada.
func (m *Mundo) ConferirPlano(p *Jogador, bruto Plano) (Plano, []string, []string, []Conferido) {
	return m.conferirPlanoCom(p, bruto, p.D.Instintos)
}

// ConferirPlanoComOfertas faz o mesmo que ConferirPlano usando ofertas já lidas fora de m.mu.
func (m *Mundo) ConferirPlanoComOfertas(p *Jogador, bruto Plano, abertas []Oferta) (Plano, []string, []string, []Conferido) {
	return m.conferirPlanoComOfertas(p, bruto, p.D.Instintos, abertas)
}

// conferirPlanoCom confere o plano com os instintos que vão valer durante ele, que podem ainda não ser os do personagem.
func (m *Mundo) conferirPlanoCom(p *Jogador, bruto Plano, instintos Instintos) (Plano, []string, []string, []Conferido) {
	abertas, _ := m.Banco.OfertasDe(p.D.ID)
	return m.conferirPlanoComOfertas(p, bruto, instintos, abertas)
}

// conferirPlanoParaPrevia é a conferência da prévia mostrada ao jogador: as mesmas regras, com avisos escritos para
// quem não tem a guarda do plano à mão e com a checagem do que a venda cobre.
func (m *Mundo) conferirPlanoParaPrevia(p *Jogador, bruto Plano) (Plano, []string, []string, []Conferido) {
	abertas, _ := m.Banco.OfertasDe(p.D.ID)
	return m.conferirPlanoComOfertasCom(p, bruto, p.D.Instintos, abertas, true)
}

func (m *Mundo) conferirPlanoComOfertas(p *Jogador, bruto Plano, instintos Instintos, abertas []Oferta) (Plano, []string, []string, []Conferido) {
	return m.conferirPlanoComOfertasCom(p, bruto, instintos, abertas, false)
}

func (m *Mundo) conferirPlanoComOfertasCom(p *Jogador, bruto Plano, instintos Instintos, abertas []Oferta, previa bool) (Plano, []string, []string, []Conferido) {
	plano, erros, avisos := PrepararPlano(bruto, func(per Pericia) int { return m.Nivel(p, per) })
	if len(erros) > 0 {
		return plano, erros, avisos, []Conferido{}
	}
	d := p.D
	encomendas := map[string]bool{}
	vendasAbertas := false
	for _, o := range abertas {
		if o.Lado == LadoCompra {
			encomendas[o.Item] = true
		} else {
			vendasAbertas = true
		}
	}
	chao := map[string]int{}
	for _, s := range d.Chao {
		chao[s.Item] += s.N
	}
	partida := Partida{
		XP:            d.XP,
		Mochila:       d.Mochila,
		Cofre:         d.Cofre,
		Chao:          chao,
		Equipado:      d.Equipado,
		Ouro:          d.Ouro,
		Capacidade:    m.Capacidade(p),
		Instintos:     instintos,
		Contratos:     d.Contratos,
		Quadros:       d.Quadros,
		Encomendas:    encomendas,
		VendasAbertas: vendasAbertas,
		EmPerigo:      !m.Mapa.Seguro(p.X, p.Y),
	}
	conf := ConferirSequencia(plano, partida)
	conf = append(conf, conferirEspaco(plano, partida)...)
	m.conferirAlvos(p, plano, &conf, previa)
	m.conferirEventos(p, plano, &conf)
	m.conferirDesafios(p, plano, &conf)
	if previa {
		conf = append(conf, m.conferirVendaNaPrevia(p, plano)...)
	}
	sort.SliceStable(conf, func(i, j int) bool { return conf[i].Passo < conf[j].Passo })
	outErros := []string{}
	outAvisos := append([]string{}, avisos...)
	for _, c := range conf {
		if c.Tipo == AvisoImpossivel {
			outErros = append(outErros, c.Texto)
		} else {
			outAvisos = append(outAvisos, c.Texto)
		}
	}
	return plano, outErros, outAvisos, conf
}

func (m *Mundo) conferirEventos(p *Jogador, plano Plano, r *[]Conferido) {
	nivel := m.Nivel(p, PericiaCombate)
	for n, s := range plano.Passos {
		if s.Acao != "evento" && s.Acao != "trocar" {
			continue
		}
		anota := func(tipo TipoAviso, texto string) {
			*r = append(*r, Conferido{Passo: n + 1, Tipo: tipo, Texto: fmt.Sprintf("Passo %d (%s): %s", n+1, s.Acao, texto)})
		}
		if m.Eventos == nil {
			anota(AvisoImpossivel, "os eventos estão desligados neste servidor.")
			continue
		}
		if s.Acao == "trocar" {
			if nao := m.Premios.Trava(p, alvoTexto(s)); nao != "" {
				tipo := AvisoCondicional
				if len(plano.Passos) == 1 {
					tipo = AvisoImpossivel
				}
				anota(tipo, nao)
			}
			continue
		}
		mod := MODELOS[ModeloId(alvoTexto(s))]
		if nivel < mod.Minimo {
			anota(AvisoImpossivel, fmt.Sprintf("%s exige combate %d; o seu é %d.", mod.Nome, mod.Minimo, nivel))
		} else if nivel < mod.Recomendado[0] {
			anota(AvisoRisco, fmt.Sprintf("%s é recomendado do nível %d ao %d e o seu é %d: vá com mais gente e leve comida.", mod.Nome, mod.Recomendado[0], mod.Recomendado[1], nivel))
		}
		seg := 1200
		if s.Segundos != nil {
			seg = *s.Segundos
		}
		if abre := m.Eventos.Atual(mod.ID); abre != nil && abre.Inicio-m.Agora > int64(seg)*1000 {
			anota(AvisoCondicional, fmt.Sprintf("o próximo abre em %s e o passo espera no máximo %s. Aumente \"segundos\" ou ponha este passo mais tarde.", tempoCurto(abre.Inicio-m.Agora), tempoCurto(int64(seg)*1000)))
		}
	}
}

func (m *Mundo) conferirAlvos(p *Jogador, plano Plano, r *[]Conferido, previa bool) {
	g := plano.Guarda
	combate := m.Nivel(p, PericiaCombate)
	vistos := map[string]bool{}
	for n, s := range plano.Passos {
		alvo := alvoTexto(s)
		if (s.Acao != "coletar" && s.Acao != "cacar") ||
			(s.Acao == "cacar" && (CRIATURAS[alvo].Chefe || (g == nil && CRIATURAS[alvo].Nivel > combate+3))) ||
			vistos[alvo] {
			continue
		}
		vistos[alvo] = true
		todos := m.Pontos(s.Acao, alvo)
		nome := ""
		if s.Acao == "coletar" {
			nome = RECURSOS[alvo].Nome
		} else {
			nome = CRIATURAS[alvo].Nome
		}
		acima := 3
		var regioes []string
		if g != nil {
			acima = g.AcimaDoNivel
			regioes = g.Regioes
		}
		serve := m.dentroDa(regioes, acima, combate)
		bons := []Ponto{}
		ruins := []Ponto{}
		for _, q := range todos {
			if serve(q) {
				bons = append(bons, q)
			} else {
				ruins = append(ruins, q)
			}
		}
		lugaresDe := func(l []Ponto) string { return strings.Join(m.regioesDe(l), ", ") }
		if g != nil && len(bons) == 0 {
			// Só indica região que a guarda aceitaria: as que ficam perto de criatura acima do limite não resolvem.
			semRegiao, aceitos := m.dentroDa(nil, acima, combate), []Ponto{}
			for _, q := range todos {
				if semRegiao(q) {
					aceitos = append(aceitos, q)
				}
			}
			dica := fmt.Sprintf("Com este limite de nível, há em: %s.", lugaresDe(aceitos))
			if len(aceitos) == 0 {
				dica = fmt.Sprintf("Há em: %s, mas sempre perto de criaturas agressivas acima do nível %d, o limite deste plano.", lugaresDe(todos), combate+acima)
			}
			*r = append(*r, Conferido{Passo: n + 1, Tipo: AvisoImpossivel, Texto: fmt.Sprintf("Passo %d (%s): nenhum ponto de %s cabe na guarda deste plano. %s", n+1, s.Acao, nome, dica)})
		} else if g == nil && len(bons) < len(todos) {
			texto := fmt.Sprintf("Passo %d (%s): %d de %d pontos de %s ficam perto de criaturas agressivas bem acima do seu nível (%s). Para ficar longe delas, use a guarda do plano.", n+1, s.Acao, len(todos)-len(bons), len(todos), nome, lugaresDe(ruins))
			if previa {
				texto = fmt.Sprintf("Passo %d (%s): Há criaturas fortes perto de alguns pontos de %s. Fique de olho na vida.", n+1, s.Acao, nome)
			}
			*r = append(*r, Conferido{Passo: n + 1, Tipo: AvisoRisco, Menor: float64(len(bons)) > float64(len(todos))*0.67, Texto: texto})
		}
	}
}

// Pontos devolve todos os pontos onde um recurso ou criatura existe (origem para criaturas).
func (m *Mundo) Pontos(acao, tipo string) []Ponto {
	if acao == "coletar" {
		out := make([]Ponto, 0, len(m.porTipo[tipo]))
		for _, r := range m.porTipo[tipo] {
			out = append(out, Ponto{X: r.X, Y: r.Y})
		}
		return out
	}
	out := []Ponto{}
	for _, c := range m.Criaturas {
		if c.Tipo == tipo {
			out = append(out, Ponto{X: c.OrigemX, Y: c.OrigemY})
		}
	}
	return out
}

// regioesDe diz em que regiões ficam os pontos, com os ids que guarda.regioes aceita.
func (m *Mundo) regioesDe(pontos []Ponto) []string {
	vistos, out := map[string]bool{}, []string{}
	for _, q := range pontos {
		id := CampoAberto
		if l := m.Mapa.LugarEm(q.X, q.Y); l != nil {
			id = l.ID
		}
		if !vistos[id] {
			vistos[id] = true
			out = append(out, id)
		}
	}
	return out
}

func (m *Mundo) dentroDa(regioes []string, acima, combate int) func(Ponto) bool {
	mask := m.mascara(combate + acima)
	var ls []*Lugar
	for _, id := range regioes {
		if l := lugarPorID(id); l != nil {
			ls = append(ls, l)
		}
	}
	return func(q Ponto) bool {
		if mask[m.Mapa.I(q.X, q.Y)] != 0 {
			return false
		}
		if len(regioes) == 0 {
			return true
		}
		// O lugar que o jogo mostra para o ponto vale sempre, inclusive nenhum: é o que a conferência indica.
		aqui := CampoAberto
		if l := m.Mapa.LugarEm(q.X, q.Y); l != nil {
			aqui = l.ID
		}
		for _, id := range regioes {
			if id == aqui {
				return true
			}
		}
		for _, a := range ls {
			if math.Hypot(float64(q.X-a.X), float64(q.Y-a.Y)) <= float64(a.Raio)+1 {
				return true
			}
		}
		return false
	}
}

func (m *Mundo) mascara(teto int) []uint8 {
	if mask, ok := m.mascaras[teto]; ok {
		return mask
	}
	mask := make([]uint8, m.Mapa.Lado*m.Mapa.Lado)
	for _, c := range m.Criaturas {
		def := CRIATURAS[c.Tipo]
		if !def.Agressivo || def.Nivel <= teto {
			continue
		}
		for y := c.OrigemY - vigia; y <= c.OrigemY+vigia; y++ {
			for x := c.OrigemX - vigia; x <= c.OrigemX+vigia; x++ {
				if m.Mapa.Dentro(x, y) && !m.Mapa.Seguro(x, y) {
					mask[m.Mapa.I(x, y)] = 1
				}
			}
		}
	}
	m.mascaras[teto] = mask
	return mask
}

// contornarChefes faz a viagem passar ao largo das feras chefes que não são o destino: custa mais, nunca proíbe.
// Quem parte de dentro da área ou vai até ela segue direto. `perigo` pode vir do cache e não é alterado.
func (m *Mundo) contornarChefes(deX, deY, x, y int, perigo []uint8) []uint8 {
	var novo []uint8
	for _, c := range m.Criaturas {
		def := CRIATURAS[c.Tipo]
		if !def.Chefe || !def.Agressivo || cheb(deX, deY, c.OrigemX, c.OrigemY) <= vigia || cheb(x, y, c.OrigemX, c.OrigemY) <= vigia {
			continue
		}
		if novo == nil {
			novo = make([]uint8, m.Mapa.Lado*m.Mapa.Lado)
			copy(novo, perigo)
		}
		for j := c.OrigemY - vigia; j <= c.OrigemY+vigia; j++ {
			for i := c.OrigemX - vigia; i <= c.OrigemX+vigia; i++ {
				if m.Mapa.Dentro(i, j) && !m.Mapa.Seguro(i, j) {
					novo[m.Mapa.I(i, j)] = 1
				}
			}
		}
	}
	if novo == nil {
		return perigo
	}
	return novo
}

func (m *Mundo) guardaAtiva(p *Jogador) *Guarda {
	if p.D.Plano != nil && p.D.Plano.Situacao == "rodando" {
		return p.D.Plano.Plano.Guarda
	}
	return nil
}

func (m *Mundo) tetoDa(p *Jogador, g *Guarda) int {
	return m.Nivel(p, PericiaCombate) + g.AcimaDoNivel
}

func (m *Mundo) rotaSegura(p *Jogador, x, y, dist int, rigido bool) []int {
	var perigo []uint8
	if g := m.guardaAtiva(p); g != nil {
		perigo = m.mascara(m.tetoDa(p, g))
	}
	// Só no modo flexível: no rígido a área do chefe viraria proibição e poderia sumir o caminho.
	if !rigido && p.SalaID == SalaMundo {
		perigo = m.contornarChefes(p.X, p.Y, x, y, perigo)
	}
	return m.Mapa.CaminhoComPerigo(p.X, p.Y, x, y, dist, perigo, rigido)
}

// IniciarPlano valida e começa um plano, do humano ou de um agente.
// Se breve=true, passa na frente do plano atual e o retoma ao encerrar.
func (m *Mundo) IniciarPlano(p *Jogador, bruto Plano, origem string, breveOpt ...bool) Resultado {
	abertas, _ := m.Banco.OfertasDe(p.D.ID)
	return m.iniciarPlano(p, bruto, origem, nil, len(breveOpt) > 0 && breveOpt[0], abertas)
}

// IniciarPlanoComOfertas faz o mesmo que IniciarPlano usando ofertas pré-lidas fora de m.mu.
func (m *Mundo) IniciarPlanoComOfertas(p *Jogador, bruto Plano, origem string, abertas []Oferta, breveOpt ...bool) Resultado {
	return m.iniciarPlano(p, bruto, origem, nil, len(breveOpt) > 0 && breveOpt[0], abertas)
}

// IniciarPlanoComInstintos começa um plano e troca os instintos junto: a conferência já usa os novos,
// e um plano recusado não muda nem os instintos nem o plano atual.
func (m *Mundo) IniciarPlanoComInstintos(p *Jogador, bruto Plano, origem string, novos Instintos) Resultado {
	abertas, _ := m.Banco.OfertasDe(p.D.ID)
	return m.iniciarPlano(p, bruto, origem, &novos, false, abertas)
}

// IniciarPlanoComInstintosEOfertas faz o mesmo que IniciarPlanoComInstintos usando ofertas pré-lidas fora de m.mu.
func (m *Mundo) IniciarPlanoComInstintosEOfertas(p *Jogador, bruto Plano, origem string, novos Instintos, abertas []Oferta) Resultado {
	return m.iniciarPlano(p, bruto, origem, &novos, false, abertas)
}

func (m *Mundo) iniciarPlano(p *Jogador, bruto Plano, origem string, novos *Instintos, breve bool, abertas []Oferta) Resultado {
	if p.RenasceEm != 0 {
		return Falha("Você está caído.")
	}
	instintos := p.D.Instintos
	if novos != nil {
		instintos = *novos
	}
	plano, erros, todos, conf := m.conferirPlanoComOfertas(p, bruto, instintos, abertas)
	if len(erros) > 0 {
		return Falha(strings.Join(erros, "\n"))
	}
	if origem == "agente" && planoUsaMercado(plano) {
		if msg := m.AgentePodeUsarMercado(p); msg != "" {
			return Falha(msg)
		}
	}
	if novos != nil {
		p.D.Instintos = instintos
		MarcarEuSujo(p, EuInstintos)
	}
	avisos := todos
	if origem != "agente" {
		avisos = []string{}
		for _, a := range todos {
			menor := false
			for _, c := range conf {
				if c.Menor && c.Texto == a {
					menor = true
					break
				}
			}
			if !menor {
				avisos = append(avisos, a)
			}
		}
	}
	atual := p.D.Plano
	var espera *EstadoPlano
	if breve {
		if atual != nil && atual.Breve {
			espera = p.D.Interrompido
		} else {
			espera = atual
		}
	}
	sitEspera := ""
	if espera != nil {
		sitEspera = espera.Situacao
	}
	if origem == "humano" {
		m.assumir(p)
		if !breve {
			m.Primeiro(p, "rotina")
		}
	}
	p.D.Interrompido = espera
	if espera != nil {
		espera.Situacao = sitEspera
	}
	p.Direcao = nil
	p.Foco = nil
	p.Rota = nil
	m.definirFuga(p, false)
	p.Guardando = false
	p.EsperaAte = 0
	p.Evitar = map[string]int64{}
	m.definirGuarda(p, false)
	m.largar(p)
	p.D.Plano = &EstadoPlano{
		Plano:    plano,
		Indice:   0,
		Feito:    0,
		Volta:    0,
		Situacao: "rodando",
		Origem:   origem,
		Inicio:   m.Agora,
		Tempos:   map[Atividade]int64{},
		Duracoes: []*DuracaoPasso{},
		Ganhos:   novoBalanco(m.Agora),
		Breve:    breve,
	}
	p.Relogio = m.Agora
	rec := p.Recentes
	if len(rec) > 7 {
		rec = rec[len(rec)-7:]
	}
	p.Recentes = append(append([]Plano{}, rec...), plano)
	if plano.Intencao != nil && *plano.Intencao != "" {
		m.efeito(p.X, p.Y, map[string]any{"k": "pensar", "i": p.ID, "s": *plano.Intencao})
	}
	texto := "Plano iniciado"
	if plano.Nome != nil && *plano.Nome != "" {
		texto += ": " + *plano.Nome
	}
	texto += ". " + DescreverPasso(plano.Passos[0])
	if len(plano.Passos) > 1 {
		texto += fmt.Sprintf(" e mais %d passo(s)", len(plano.Passos)-1)
	}
	m.Evento(p, "plano", texto+".")
	MarcarEuSujo(p, EuPlano|EuFlags)
	m.tocarLook(p)
	res := Resultado{Ok: true}
	if len(avisos) > 0 {
		res.Avisos = avisos
	}
	return res
}

// EncerrarPlano termina o plano e registra o motivo no diário.
func (m *Mundo) EncerrarPlano(p *Jogador, como, texto string) {
	fim := p.D.Plano
	if fim == nil {
		return
	}
	if como != "parado" && fim.Ativo >= 60_000 && fim.Ganhos != nil {
		m.Evento(p, "resumo", fmt.Sprintf("%s de trabalho%s.", tempoCurto(fim.Ativo), rendeu(fim.Ganhos)))
	}
	// uma ordem breve não toma o lugar da rotina que ainda pode ir para o grimório
	if !fim.Breve || p.D.UltimoPlano == nil {
		ultimo := clonarPlano(fim.Plano)
		p.D.UltimoPlano = &ultimo
		MarcarDBSujo(p)
	}
	p.D.Plano = nil
	MarcarDBSujo(p)
	if como != "parado" && fim.Situacao == "rodando" { // em pausa, é a pessoa quem conduz
		m.definirGuarda(p, true) // o plano acabou sozinho, talvez no meio de um bando: os instintos seguem até a próxima ordem
	}
	p.Foco = nil
	p.Rota = nil
	p.Guardando = false
	m.definirFuga(p, false)
	p.EsperaAte = 0
	m.largar(p)
	MarcarEuSujo(p, EuPlano|EuFlags|EuAlvo)
	m.tocarLook(p)
	// Revanche indisponível é regra do jogo, não sinal de defeito para a moderação.
	if como == "falhou" && !strings.HasPrefix(texto, semLutaNoPlano) {
		m.Moderacao.planoFalhou(p, texto)
	}
	m.Evento(p, "plano_"+como, texto)
	if !fim.Breve || como == "falhou" {
		m.naSessao(p, func(s *Sessao) {
			f := FimDePlano{Como: como, Texto: texto, Em: m.Agora}
			if fim.Plano.Nome != nil {
				f.Nome = *fim.Plano.Nome
			}
			if s.Fins = append(s.Fins, f); len(s.Fins) > maxFins {
				s.Fins = s.Fins[len(s.Fins)-maxFins:]
			}
		})
	}
	volta := p.D.Interrompido
	if volta == nil {
		return
	}
	p.D.Interrompido = nil
	p.D.Plano = volta
	p.Evitar = map[string]int64{}
	if (p.Conexoes > 0 && como == "parado") || (p.Assumido && volta.Origem == "agente") {
		volta.Situacao = "pausado"
	}
	if volta.Situacao == "rodando" {
		m.definirGuarda(p, false) // quem cuida é o plano que voltou
		quem := "à rotina"
		if volta.Origem == "agente" {
			quem = "ao plano do agente"
		}
		nome := ""
		if volta.Plano.Nome != nil && *volta.Plano.Nome != "" {
			nome = ": " + *volta.Plano.Nome
		}
		m.Evento(p, "plano", fmt.Sprintf("De volta %s%s.", quem, nome))
	} else {
		m.Evento(p, "plano", "O plano anterior ficou em pausa.")
	}
}

func (m *Mundo) definirGuarda(p *Jogador, sim bool) {
	if p == nil || p.D == nil || p.D.EmGuarda == sim {
		return
	}
	p.D.EmGuarda = sim
	MarcarDBSujo(p)
	MarcarEuSujo(p, EuFlags)
}

func (m *Mundo) definirFuga(p *Jogador, sim bool) {
	if p == nil || p.D == nil || p.D.Fuga == sim {
		return
	}
	p.D.Fuga = sim
	MarcarDBSujo(p)
	MarcarEuSujo(p, EuFlags)
}

// sanearGuardaFuga corrige combinações impossíveis ao carregar uma ficha sem marcar sujeira de banco/rede.
func (m *Mundo) sanearGuardaFuga(p *Jogador, realocado bool) {
	if p == nil || p.D == nil {
		return
	}
	d := p.D
	rodando := d.Plano != nil && d.Plano.Situacao == "rodando"
	if rodando {
		d.EmGuarda = false
	}
	if realocado || (!d.EmGuarda && !rodando) || (m.Mapa.Seguro(p.X, p.Y) && d.Vida >= float64(m.VidaMaxima(p))*0.85) {
		d.Fuga = false
	}
}

func (m *Mundo) parar(p *Jogador, ativarGuarda bool) {
	recuava := p.D.Fuga && p.RenasceEm == 0
	tinhaFoco := p.Foco != nil
	p.Foco = nil
	p.Rota = nil
	p.Direcao = nil
	m.largar(p)
	if !ativarGuarda {
		m.definirGuarda(p, false)
		m.definirFuga(p, false)
	}
	m.EncerrarPlano(p, "parado", "Plano interrompido.")
	if ativarGuarda {
		if e := p.D.Plano; e == nil || e.Situacao != "rodando" { // senão o plano que esperava voltou, e quem cuida é ele
			m.definirGuarda(p, true)
		}
		if recuava {
			m.definirFuga(p, true)
		}
	}
	if tinhaFoco {
		MarcarEuSujo(p, EuAlvo)
	}
}

// Parar interrompe o que estiver em curso.
func (m *Mundo) Parar(p *Jogador) {
	m.parar(p, false)
}

// PararPeloAgente encerra o plano e deixa o personagem em guarda. O agente responde em segundos, tarde demais para uma
// luta: o Eco continua se curando, se defendendo e recuando sozinho. Diz se havia perigo na hora.
func (m *Mundo) PararPeloAgente(p *Jogador) (emPerigo bool) {
	emPerigo = p.RenasceEm == 0 && (p.Agressor != nil || p.D.Fuga)
	m.parar(p, true)
	return emPerigo
}

// guardar é o passo de quem o agente parou ou de quem ficou sem plano no campo. Os instintos só olham o último agressor,
// que num bando pode estar longe enquanto outros batem de perto: aqui vale quem está ao alcance. De quem ele não
// enfrenta, ou atira de longe, recua.
func (m *Mundo) guardar(p *Jogador) bool {
	if !p.D.Fuga && p.Veneno == nil && p.SalaID == SalaMundo && m.Mapa.Seguro(p.X, p.Y) {
		return false // em lugar seguro e sem veneno, a vida volta sozinha, sem gastar comida
	}
	perigo := false
	if p.SalaID == SalaMundo && !p.D.Fuga {
		perto, dist := p.Agressor, 3
		if perto != nil {
			dist = cheb(p.X, p.Y, perto.X, perto.Y)
			perigo = !m.enfrenta(p, perto)
		}
		flechas := false
		for _, e := range m.Vizinhos(p.X, p.Y, 6, 6) {
			c, ok := e.(*CriaturaViva)
			if !ok || c.Alvo != p || c.RenasceEm != 0 || !m.podeSofrer(c, p) {
				continue
			}
			d := cheb(p.X, p.Y, c.X, c.Y)
			if d <= 2 && !m.enfrenta(p, c) {
				perigo = true
			}
			if dist > 2 && d <= 2 {
				perto, dist = c, d
			}
			if def, _ := Ficha(c.Tipo); d > 2 && def.Alcance >= d {
				flechas = true
			}
		}
		p.Agressor = perto
		perigo = perigo || (flechas && dist > 2)
		perigo = perigo || (perto != nil && !p.D.Instintos.Revidar)
	}
	if m.instintos(p) {
		return true
	}
	if !perigo {
		return false
	}
	m.definirFuga(p, true)
	p.Foco = nil
	p.Rota = nil
	m.largar(p)
	m.Evento(p, "fuga", "Parado, mas em perigo: recuando para a vila.")
	MarcarEuSujo(p, EuFlags|EuAlvo)
	return true
}

// SeDefende diz se a guarda está valendo agora: sem plano rodando, de pé e fora de lugar seguro.
func (m *Mundo) SeDefende(p *Jogador) bool {
	if p == nil || p.D == nil || !p.D.EmGuarda || p.RenasceEm != 0 || (p.D.Plano != nil && p.D.Plano.Situacao == "rodando") {
		return false
	}
	return p.SalaID != SalaMundo || !m.Mapa.Seguro(p.X, p.Y)
}

// flagsDe junta às marcas do personagem a que depende do lugar.
func (m *Mundo) flagsDe(p *Jogador) uint8 {
	f := p.FlagsBitmask(m.Agora)
	if m.SeDefende(p) {
		f |= FlagGuarda
	}
	return f
}

// enfrenta diz se o nível do agressor deixa os instintos revidarem.
func (m *Mundo) enfrenta(p *Jogador, a *CriaturaViva) bool {
	def, ok := Ficha(a.Tipo)
	return ok && def.Nivel <= m.Nivel(p, PericiaCombate)+6
}

// Retomar devolve o controle ao Eco.
func (m *Mundo) Retomar(p *Jogador) {
	p.Assumido = false
	p.Direcao = nil
	p.Rota = nil
	p.Foco = nil
	if p.D.Plano != nil {
		m.definirGuarda(p, false) // sem plano para assumir, a guarda continua: soltar passa por aqui sozinho
		p.D.Plano.Situacao = "rodando"
		p.D.Plano.Pausar = false
	}
	if p.D.Interrompido != nil {
		p.D.Interrompido.Situacao = "rodando"
	}
	m.Evento(p, "devolvido", "Controle devolvido ao Eco.")
	MarcarEuSujo(p, EuPlano|EuFlags|EuAlvo)
	m.tocarLook(p)
}

// PermitirAgente liga ou desliga o controle por agente.
func (m *Mundo) PermitirAgente(p *Jogador, sim bool) {
	p.D.AgentePermitido = sim
	if !sim && p.D.Interrompido != nil && p.D.Interrompido.Origem == "agente" {
		p.D.Interrompido = nil
	}
	if !sim && p.D.Plano != nil && p.D.Plano.Origem == "agente" {
		m.EncerrarPlano(p, "parado", "Controle por agente desligado pelo dono.")
	}
	MarcarEuSujo(p, EuFlags)
	MarcarDBSujo(p)
}

// DispensarAgente para o plano do agente quando a chave ou o acesso é revogado.
func (m *Mundo) DispensarAgente(p *Jogador) {
	if p.D.Interrompido != nil && p.D.Interrompido.Origem == "agente" {
		p.D.Interrompido = nil
	}
	if p.D.Plano != nil && p.D.Plano.Origem == "agente" {
		m.EncerrarPlano(p, "parado", "Acesso do agente revogado: o plano dele parou.")
	}
	p.AgenteEm = 0
	p.Assumido = false
	MarcarEuSujo(p, EuFlags|EuPlano)
	m.tocarLook(p)
}

func chaveReservadaGrimorio(nome string) bool {
	switch strings.ToLower(nome) {
	case "__proto__", "constructor", "prototype", "valueof", "tostring", "hasownproperty":
		return true
	}
	return false
}

// SalvarNoGrimorio guarda um plano: sem plano explícito, o recente com esse nome ou o último iniciado.
func (m *Mundo) SalvarNoGrimorio(p *Jogador, nome string, plano *Plano) Resultado {
	n := limparTextoCurto(nome, 40)
	if plano == nil {
		for i := len(p.Recentes) - 1; i >= 0; i-- {
			if p.Recentes[i].Nome != nil && *p.Recentes[i].Nome == n {
				copia := p.Recentes[i]
				plano = &copia
				break
			}
		}
		if plano == nil && len(p.Recentes) > 0 {
			copia := p.Recentes[len(p.Recentes)-1]
			plano = &copia
		}
	}
	if n == "" {
		return Falha("Dê um nome ao plano.")
	}
	if chaveReservadaGrimorio(n) {
		return Falha("Esse nome não pode ser usado no grimório.")
	}
	if plano == nil {
		return Falha("Você ainda não executou nenhum plano para salvar.")
	}
	if _, existe := p.D.Grimorio[n]; !existe && len(p.D.Grimorio) >= 20 {
		return Falha("O grimório está cheio (20 planos). Apague um antes.")
	}
	novo := *plano
	novo.Nome = &n
	if novo.Intencao != nil {
		if in := limparTextoCurto(*novo.Intencao, 120); in != "" {
			novo.Intencao = ptrStr(in)
		} else {
			novo.Intencao = nil
		}
	}
	p.D.Grimorio[n] = novo
	MarcarEuSujo(p, EuGrimorio)
	return Resultado{Ok: true}
}

// Equipar põe na mão a peça da mochila, devolvendo a anterior.
func (m *Mundo) Equipar(p *Jogador, item string) Resultado {
	if p.RenasceEm != 0 {
		return Falha("Você está caído.")
	}
	i, ok := ITENS[item]
	if !ok || i.Slot == "" {
		nome := item
		if ok {
			nome = i.Nome
		}
		return Falha(nome + " não é equipamento.")
	}
	if p.D.Mochila[item] <= 0 {
		return Falha(i.Nome + " não está na mochila.")
	}
	per := PERICIA_DO_SLOT[i.Slot]
	nivel := i.Nivel
	if nivel == 0 {
		nivel = 1
	}
	if m.Nivel(p, per) < nivel {
		return Falha(fmt.Sprintf("%s exige %s nível %d.", i.Nome, PERICIAS[string(per)], i.Nivel))
	}
	antes := p.D.Equipado[i.Slot]
	m.TirarDe(p.D.Mochila, item, 1)
	if antes != "" {
		p.D.Mochila[antes]++
	}
	p.D.Equipado[i.Slot] = item
	// Trocar a ferramenta durante uma coleta cancela o progresso em curso (impede coleta rápida com desgaste zero).
	if p.Progresso != nil && p.Progresso.Tipo == "coletar" && (p.Progresso.Slot == i.Slot || p.Progresso.Slot == "") {
		p.Progresso = nil
		p.Mudou |= MudAcao
		MarcarEuSujo(p, EuProgresso)
		m.mudou(p)
	}
	m.Primeiro(p, "equipar")
	MarcarEuSujo(p, EuEquipado|EuInv)
	m.tocarLook(p)
	return Resultado{Ok: true}
}

// LargarItem joga itens da mochila no chão, visíveis só para o dono.
func (m *Mundo) LargarItem(p *Jogador, item string, qtd *int) Resultado {
	if _, ok := ITENS[item]; !ok {
		return Falha(fmt.Sprintf(`Item "%s" não existe.`, item))
	}
	n := p.D.Mochila[item]
	if qtd != nil {
		if *qtd < 1 {
			return Falha("Quantidade inválida.")
		}
		if *qtd < n {
			n = *qtd
		}
	}
	if n < 1 {
		return Falha(ITENS[item].Nome + " não está na mochila.")
	}
	if p.RenasceEm != 0 {
		return Falha("Você está caído.")
	}
	if len(p.D.Chao) >= MaxNoChao {
		return Falha("Você já tem coisas demais no chão. Pegue algumas antes.")
	}
	m.TirarDe(p.D.Mochila, item, n)
	MarcarEuSujo(p, EuInv)
	m.porNoChao(p, item, n, p.X, p.Y, true)
	return Resultado{Ok: true}
}

// Comer come um item que cura, com recarga entre mordidas.
func (m *Mundo) Comer(p *Jogador, item string) Resultado {
	i, ok := ITENS[item]
	if !ok || i.Cura <= 0 {
		nome := item
		if ok {
			nome = i.Nome
		}
		return Falha(nome + " não se come.")
	}
	if p.D.Mochila[item] <= 0 {
		return Falha("Você não tem " + i.Nome + ".")
	}
	if m.Agora < p.ComerEm {
		return Falha("Ainda mastigando.")
	}
	if p.RenasceEm != 0 {
		return Falha("Você está caído.")
	}
	m.TirarDe(p.D.Mochila, item, 1)
	m.anotar(p, func(b *Balanco) { b.comeu(item, 1) })
	p.ComerEm = m.Agora + RECARGA_COMIDA
	antes := p.D.Vida
	p.D.Vida = math.Min(float64(m.VidaMaxima(p)), p.D.Vida+float64(i.Cura))
	m.naSessao(p, func(s *Sessao) {
		mais(&s.Usados, item, 1)
		s.Curado += math.Max(0, p.D.Vida-antes)
	})
	if i.Antidoto {
		p.Veneno = nil
	}
	m.efeito(p.X, p.Y, map[string]any{"k": "cura", "i": p.ID, "v": i.Cura})
	p.Mudou |= MudVida
	m.Primeiro(p, "cura")
	MarcarEuSujo(p, EuVitals|EuInv|EuFlags)
	m.mudou(p)
	return Resultado{Ok: true}
}

// Falar põe uma mensagem no chat (ou só no grupo).
func (m *Mundo) Falar(p *Jogador, texto string, agente bool, paraGrupo bool) Resultado {
	limpo := []rune(strings.TrimSpace(controleChars.ReplaceAllString(texto, " ")))
	if len(limpo) > 200 {
		limpo = limpo[:200]
	}
	lim := string(limpo)
	if lim == "" {
		return Falha("Mensagem vazia.")
	}
	if m.Agora-p.FalouEm < 1500 {
		return Falha("Espere um instante antes de falar de novo.")
	}
	var grupo *Grupo
	if g := m.Grupos.De(p); g != nil {
		grupo = g
	}
	if paraGrupo && grupo == nil {
		return Falha("Você não está em um grupo.")
	}
	if !paraGrupo {
		if r, ouviu := m.Contratos.dizerRecado(p, lim); ouviu {
			p.FalouEm = m.Agora
			return r // o recado é só para quem o espera: não vai ao chat
		}
	}
	p.FalouEm = m.Agora
	f := Fala{T: m.Agora, De: p.D.Nome, ID: p.D.ID, Agente: agente, Texto: lim}
	if paraGrupo && grupo != nil {
		gid := grupo.ID
		f.Grupo = &gid
		m.Grupos.RegistrarFala(grupo, f)
		for _, g := range m.AoFalar {
			g(f)
		}
		for _, q := range m.Grupos.Presentes(grupo) {
			if q != p && q.AgenteEm > 0 && m.Agora-q.AgenteEm < AGENTE_PRESENTE {
				m.Evento(q, "fala_grupo", fmt.Sprintf("%s falou no chat do grupo.", p.D.Nome))
			}
		}
		return Resultado{Ok: true}
	}
	m.Falas = append(m.Falas, f)
	if len(m.Falas) > 60 {
		m.Falas = m.Falas[1:]
	}
	m.efeito(p.X, p.Y, map[string]any{"k": "fala", "i": p.ID, "s": lim})
	for _, g := range m.AoFalar {
		g(f)
	}
	minusculo := strings.ToLower(lim)
	for _, q := range m.Jogadores {
		if q != p && strings.Contains(minusculo, strings.ToLower(q.D.Nome)) {
			m.Evento(q, "mencao", fmt.Sprintf("%s mencionou você no chat.", p.D.Nome))
		}
	}
	return Resultado{Ok: true}
}

// ===== economia ==========================================================

func (m *Mundo) fator(item string) float64 {
	d, ok := m.demanda[item]
	if !ok {
		return 1
	}
	return 1 - (1-d.Fator)*math.Pow(0.5, math.Max(0, float64(m.Agora-d.Em))/600_000)
}

// PrecoDeVenda é quanto a mercadora paga pelo item agora.
func (m *Mundo) PrecoDeVenda(item string) int64 {
	return int64(math.Max(1, math.Round(float64(ITENS[item].Preco)*m.fator(item))))
}

// Orcar diz quanto a mercadora paga agora por n unidades e o novo fator de demanda.
func (m *Mundo) Orcar(item string, n int) (int64, float64) {
	f := m.fator(item)
	total := 0.0
	for k := 0; k < n; k++ {
		total += float64(ITENS[item].Preco) * f
		f = math.Max(0.25, f*0.99)
	}
	return int64(math.Max(1, math.Floor(total))), f
}

// venderNpc: a mercadora paga menos a cada unidade: farm em massa derruba o próprio preço.
func (m *Mundo) venderNpc(p *Jogador, item string, n int) int64 {
	ouro, f := m.Orcar(item, n)
	m.demanda[item] = Demanda{Fator: f, Em: m.Agora}
	m.TirarDe(p.D.Mochila, item, n)
	m.naSessao(p, func(s *Sessao) { mais(&s.Vendidos, item, n) })
	MarcarEuSujo(p, EuInv)
	m.GanharOuro(p, ouro, "mercadora")
	return ouro
}

// Lancar acerta ouro e cofre de um personagem, esteja ele no vale ou não.
// Quem está fora lê o aviso ao voltar. Só dentro de uma transação.
func (m *Mundo) Lancar(conta int64, l Lancamento) error {
	p := m.Jogadores[conta]
	var d *DadosPersonagem
	if p != nil {
		d = p.D
	} else {
		var err error
		if d, err = m.Banco.CarregarPersonagem(conta); err != nil {
			return err
		}
	}
	if d == nil {
		return fmt.Errorf("Personagem %d não encontrado.", conta)
	}
	contas := func(b *Balanco) {
		b.Ouro += l.Ouro
		if l.Item != "" && !l.Devolucao {
			b.Itens[l.Item] += l.N
		}
	}
	d.Ouro += l.Ouro
	if l.Item != "" {
		noCofre := l.N
		// Devolução vai inteira ao cofre, mesmo acima do limite; só o cancelamento usa NaMochila.
		naMochila := l.NaMochila
		if noCofre > 0 {
			if d.Cofre == nil {
				d.Cofre = map[string]int{}
			}
			d.Cofre[l.Item] += noCofre
		}
		if naMochila > 0 {
			if d.Mochila == nil {
				d.Mochila = map[string]int{}
			}
			d.Mochila[l.Item] += naMochila
		}
	}
	naSessao := func(s *Sessao) {
		s.Retido += l.Retem
		if n := l.Ouro + l.Retem; n > 0 {
			s.Recebido += n
		} else {
			s.Pago -= n
		}
		if l.Item != "" && !l.Devolucao {
			mais(&s.Comprados, l.Item, l.N)
		}
		if l.Vendeu != "" {
			mais(&s.Vendidos, l.Vendeu, l.Vendidos)
		}
	}
	if p == nil && d.Sessao != nil {
		naSessao(d.Sessao)
	}
	if p != nil {
		m.anotar(p, contas)
		m.naSessao(p, naSessao)
		MarcarEuSujo(p, EuOuro|EuCofre|EuInv)
		if l.Aviso != "" {
			m.Evento(p, "mercado", l.Aviso)
		}
	} else {
		if d.Ausencia == nil {
			d.Ausencia = novoBalanco(m.Agora)
		}
		contas(d.Ausencia)
		if l.Aviso != "" {
			avs := append(append([]string{}, d.Ausencia.Avisos...), l.Aviso)
			if len(avs) > 10 {
				avs = avs[len(avs)-10:]
			}
			d.Ausencia.Avisos = avs
		}
	}
	return m.Banco.Salvar(conta, d)
}

// ===== simulação =========================================================

// Tick avança a simulação até o instante dado.
func (m *Mundo) Tick(agora int64) {
	m.Agora = agora
	m.Quadros++
	idS := make([]int64, 0, len(m.Jogadores))
	for id := range m.Jogadores {
		idS = append(idS, id)
	}
	sortIDs(idS)
	for _, id := range idS {
		p := m.Jogadores[id]
		if p == nil {
			continue
		}
		if p.SoltaEm != 0 && agora >= p.SoltaEm {
			m.soltar(p)
		}
		m.sala = p.SalaID
		m.isolar(p.ID, func() { m.passoJogador(p) })
		m.sala = SalaMundo
		m.sincronizarEstadoJogador(p)
		if !m.salvamentoEmVoo(p.D.ID) && m.podeSair(p) {
			if p.DBSujo || m.falhouSalvamento(p.D.ID) {
				if agora < p.salvarTentarEm {
					continue
				}
				if m.Banco.Salvar(p.D.ID, p.D) != nil {
					p.DBSujo = true
					p.salvarTentarEm = agora + tentarSaidaDeNovo
					continue
				}
				p.DBSujo = false
				p.salvarTentarEm = 0
				m.limparFalhaSalvo(p.D.ID)
			} else {
				p.salvarTentarEm = 0
			}
			m.tirar(p)
			delete(m.Jogadores, p.D.ID)
			m.esquecer(p)
			if m.Feitos != nil {
				m.Feitos.Saiu(p)
			}
		}
	}
	for _, c := range m.Criaturas {
		m.isolar(c.ID, func() { m.passoCriatura(c) })
	}
	if m.Eventos != nil {
		evCri := append([]*CriaturaViva(nil), m.CriaturasEvento...)
		for _, c := range evCri {
			if c.Evento == EVENTO_COVIL || strings.HasPrefix(c.Evento, EVENTO_DESAFIO) {
				continue // quem conduz cada sala é o Covil, e cada desafio, os Desafios
			}
			m.isolar(c.ID, func() { m.passoDeEvento(c) })
		}
		m.isolar("eventos", func() { m.Eventos.Tick() })
	}
	m.isolar("desafios", func() { m.Desafios.Tick() })
	if m.Masmorra != nil {
		m.isolar("masmorra", func() { m.Masmorra.Tick() })
	}
	if m.Premios != nil {
		m.isolar("premios", func() { m.Premios.Tick() })
	}
	for _, r := range m.Recursos {
		if r.RenasceEm != 0 && agora >= r.RenasceEm {
			r.RenasceEm = 0
			r.Cargas = RECURSOS[r.Tipo].Cargas
			r.Mudou |= MudCargas
			m.mudou(r)
		}
	}
	m.Mercado.Tick()
	m.isolar("grupos", m.Grupos.Tick)
	if m.Feitos != nil {
		m.Feitos.Fechar()
	}
	m.isolar("moderacao", m.Moderacao.Tick)
	if agora >= m.sussurroEm {
		m.sussurrar()
	}
	if agora >= m.salvarEm {
		m.salvarEm = agora + 15_000
		m.SalvarTudoAssincrono()
	}
}

// Isolar executa f recuperando panics para que um erro isolado não derrube o tick.
func (m *Mundo) Isolar(id string, f func()) { m.isolar(id, f) }

func (m *Mundo) isolar(id string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			m.Falhas++
			if m.calados[id] > m.Agora {
				return
			}
			m.calados[id] = m.Agora + 60_000
			fmt.Fprintf(os.Stderr, "Erro no passo de %s: %v\n", id, r)
			m.Moderacao.RegistrarErro(id, fmt.Sprint(r))
		}
	}()
	f()
}

// sussurrar: o brejo sussurra de vez em quando, por perto de quem está passando por lá e ainda não entregou o recado.
func (m *Mundo) sussurrar() {
	m.sussurroEm = m.Agora + 3000
	la := []*Jogador{}
	for _, p := range m.Jogadores {
		if p.Conexoes > 0 && p.RenasceEm == 0 && !m.Contratos.entregouRecado(p) {
			if l := m.Mapa.LugarEm(p.X, p.Y); l != nil && l.ID == "brejo" {
				la = append(la, p)
			}
		}
	}
	if len(la) == 0 {
		return
	}
	p := la[int(m.sorte()*float64(len(la)))]
	x := p.X + jsRound(m.sorte()*10-5)
	y := p.Y - 3
	if m.sorte() >= 0.5 {
		y = p.Y + 3
	}
	m.efeito(x, y, map[string]any{"k": "sussurro", "s": SUSSURROS[int(m.sorte()*float64(len(SUSSURROS)))]})
	m.sussurroEm = m.Agora + 15_000 + int64(m.sorte()*20_000)
}

// Comentar fala só em balão, para quem está perto: não entra no chat.
func (m *Mundo) Comentar(p *Jogador, s string) {
	m.efeito(p.X, p.Y, map[string]any{"k": "fala", "i": p.ID, "s": s})
}

func (m *Mundo) esquecer(p *Jogador) {
	for _, c := range m.Criaturas {
		if c.Alvo == p {
			c.Alvo = nil
		}
	}
	for _, c := range m.CriaturasEvento {
		if c.Alvo == p {
			c.Alvo = nil
		}
	}
}

func (m *Mundo) andar(e Entidade, dx, dy, passo, diagonal int) {
	c := e.GetCorpo()
	c.X += dx
	c.Y += dy
	dur := passo
	if dx != 0 && dy != 0 {
		dur = diagonal
	}
	switch v := e.(type) {
	case *Jogador:
		v.Dur = dur
		v.LivreEm = max64i(v.LivreEm, m.Agora-TICK) + int64(dur)
		v.D.X = c.X
		v.D.Y = c.Y
		MarcarDBSujo(v)
		if len(v.D.Chao) > 0 {
			m.recolher(v, false)
		}
		if m.Feitos != nil && v.SalaID == SalaMundo {
			m.Feitos.Pisou(v)
		}
	case *CriaturaViva:
		v.Dur = dur
		v.LivreEm = max64i(v.LivreEm, m.Agora-TICK) + int64(dur)
	}
	m.reposicionar(e)
}

// SUSSURROS são as frases que o brejo solta de vez em quando.
var SUSSURROS = []string{
	"...mino, pode...",
	"...descansar, ele disse...",
	"...não esquecer, não esquecer...",
	"...a estrada ainda arde, vou pelo sul...",
	"...diga a ele que pode...",
	"...foi o rei quem mandou...",
}

var controleChars = regexp.MustCompile(`[\p{C}]`)

// Atividade descreve o que o personagem está fazendo agora durante um plano.
func (m *Mundo) Atividade(p *Jogador) Atividade {
	if p.RenasceEm != 0 {
		return AtividadeCaido
	}
	e := p.D.Plano
	if p.D.Fuga || (e != nil && e.Recolher != "") {
		return AtividadeRecuando
	}
	if p.Progresso != nil {
		if p.Progresso.Tipo == "fabricar" {
			return AtividadeFabricando
		}
		return AtividadeColetando
	}
	if p.Foco != nil && p.Foco.Tipo == "atacar" {
		if c, ok := m.Entidades[p.Foco.ID]; ok {
			ec := c.GetCorpo()
			if cheb(p.X, p.Y, ec.X, ec.Y) <= 1 {
				return AtividadeLutando
			}
		}
	}
	if p.Guardando {
		return AtividadeGuardando
	}
	if e != nil && e.Abastecendo {
		return AtividadeReabastecendo
	}
	if p.Descansando && p.Agressor == nil && p.Foco == nil {
		return AtividadeDescansando
	}
	if len(p.Rota) > 0 || p.Foco != nil {
		return AtividadeAndando
	}
	return AtividadeEsperando
}

func (m *Mundo) cronometrar(p *Jogador) {
	e := p.D.Plano
	dt := m.Agora - p.Relogio
	if dt < 0 {
		dt = 0
	}
	if dt > 1000 {
		dt = 1000
	}
	p.Relogio = m.Agora
	m.respirar(p, dt)
	m.passarSessao(p, dt)
	if e == nil || e.Situacao != "rodando" {
		return
	}
	a := m.Atividade(p)
	if e.Tempos == nil {
		e.Tempos = map[Atividade]int64{}
	}
	e.Tempos[a] += dt
	e.Ativo += dt
	e.AtivoPasso += dt
	if dt > 0 {
		MarcarDBSujo(p)
	}
}

// sincronizarEstadoJogador detecta transições implícitas (ex: timeout de AgenteEm, foco/flags/ação)
// garantindo que LookVer, Mudou e EuSujo reflitam fielmente o estado atual.
func (m *Mundo) sincronizarEstadoJogador(p *Jogador) {
	if ctrl := m.Controle(p); ctrl != p.ultimoControle {
		p.ultimoControle = ctrl
		p.Mudou |= MudAcao
		m.tocarLook(p)
		MarcarEuSujo(p, EuFlags)
	}
	alvo := ""
	if p.Foco != nil {
		alvo = p.Foco.ID
	}
	if alvo != p.ultimoAlvo {
		p.ultimoAlvo = alvo
		p.EuSujo |= EuAlvo
		p.Sujo = true
	}
	if fl := m.flagsDe(p); fl != p.ultimasFlags {
		p.ultimasFlags = fl
		p.EuSujo |= EuFlags
		p.Sujo = true
	}
	if acao := m.acaoPublica(p); acao != p.ultimaAcao {
		p.ultimaAcao = acao
		p.Mudou |= MudAcao
		m.mudou(p)
	}
}

func (m *Mundo) passoJogador(p *Jogador) {
	t := m.Agora
	m.cronometrar(p)
	if p.RenasceEm != 0 {
		if t >= p.RenasceEm {
			p.RenasceEm = 0
			p.D.Vida = float64(m.VidaMaxima(p)) * 0.6
			volta := m.Mapa.Nascimento
			if p.SalaID != SalaMundo { // caiu numa masmorra: acorda na entrada
				if e := m.Masmorra.Saida(p.X, p.Y); e != nil {
					volta = *e
				}
				p.SalaID = SalaMundo
			}
			p.X, p.Y = volta.X, volta.Y
			p.D.X, p.D.Y = p.X, p.Y
			p.Dur = 0
			p.Rota = nil
			p.RotaPara = ""
			p.Foco = nil
			p.Direcao = nil
			m.largar(p)
			p.Mudou |= MudVida
			MarcarEuSujo(p, EuVitals|EuFlags|EuAlvo)
			m.reposicionar(p)
		}
		return
	}
	if p.Veneno != nil && t >= p.Veneno.Em {
		v := p.Veneno
		v.Em = t + 1000
		v.Restam--
		if v.Restam <= 0 {
			p.Veneno = nil
		}
		p.CombateEm = t
		m.ferir(p, float64(v.Dano), v.De, "veneno", "")
		if p.RenasceEm != 0 {
			return
		}
	}
	if t >= p.RegenEm {
		if len(p.D.Chao) > 0 {
			exp := false
			for _, s := range p.D.Chao {
				if s.Ate <= t {
					exp = true
					break
				}
			}
			if exp {
				vivos := p.D.Chao[:0]
				for _, s := range p.D.Chao {
					if s.Ate > t {
						vivos = append(vivos, s)
					}
				}
				p.D.Chao = vivos
				MarcarEuSujo(p, EuChao)
			}
		}
		p.RegenEm = t + 1000
		max := m.VidaMaxima(p)
		lugar := m.Mapa.LugarEm(p.X, p.Y)
		if p.SalaID != SalaMundo {
			lugar = nil // a sala não fica em lugar nenhum do vale
		}
		if p.D.Quadros == nil {
			p.D.Quadros = map[string]*Quadro{}
		}
		if q := p.D.Quadros["vila"]; q == nil || q.Ciclo != m.Contratos.Ciclo() {
			m.Contratos.Renovar(p)
		}
		if lugar != nil {
			m.Contratos.Registrar(p, "visitar", lugar.ID)
		}
		m.Contratos.escutar(p, lugar)
		if m.Feitos != nil && p.SalaID == SalaMundo {
			m.Feitos.Permaneceu(p)
		}
		if p.D.Vida < float64(max) && p.Veneno == nil && t-p.CombateEm > 6000 {
			reg := 0.02
			if m.Mapa.Seguro(p.X, p.Y) {
				reg = 0.07
			}
			antes := p.D.Vida
			p.D.Vida = math.Min(float64(max), p.D.Vida+float64(max)*reg)
			m.naSessao(p, func(s *Sessao) { s.Descansou += p.D.Vida - antes })
			p.Mudou |= MudVida
			MarcarEuSujo(p, EuVitals)
			m.mudou(p)
		}
	}
	if p.Agressor != nil && (p.Agressor.RenasceEm != 0 || p.Agressor.Alvo != p) {
		p.Agressor = nil
	}
	if t < p.LivreEm {
		return
	}
	if cv := m.salaDe(p); cv.Parado(p) {
		cv.passoParado(p)
		return
	}
	if p.Direcao != nil {
		x, y := p.Direcao.X, p.Direcao.Y
		mp := m.Mapa
		if mp.PodePasso(p.X, p.Y, x, y) {
			m.andar(p, x, y, PASSO, PASSO_DIAGONAL)
		} else if x != 0 && mp.PodePasso(p.X, p.Y, x, 0) {
			m.andar(p, x, 0, PASSO, PASSO_DIAGONAL)
		} else if y != 0 && mp.PodePasso(p.X, p.Y, 0, y) {
			m.andar(p, 0, y, PASSO, PASSO_DIAGONAL)
		}
		return
	}
	rodando := p.D.Plano != nil && p.D.Plano.Situacao == "rodando"
	if rodando && m.instintos(p) {
		return
	}
	if p.D.EmGuarda && !rodando && m.guardar(p) {
		return
	}
	if p.Foco != nil {
		m.seguirFoco(p)
		return
	}
	if len(p.Rota) > 0 {
		m.seguirRota(p)
		return
	}
	if rodando {
		m.conduzir(p)
		return
	}
	if p.Agressor != nil && p.D.Instintos.Revidar && cheb(p.X, p.Y, p.Agressor.X, p.Agressor.Y) <= 2 {
		p.Foco = &Foco{Tipo: "atacar", ID: p.Agressor.ID, Auto: true}
	}
}

func (m *Mundo) seguirRota(p *Jogador) {
	if p.RenasceEm != 0 || len(p.Rota) == 0 {
		p.Rota = nil
		p.RotaPara = ""
		return
	}
	k := p.Rota[0]
	p.Rota = p.Rota[1:]
	x := k % m.Mapa.Lado
	y := k / m.Mapa.Lado
	dx, dy := x-p.X, y-p.Y
	if absInt(dx) > 1 || absInt(dy) > 1 || (dx == 0 && dy == 0) || !m.Mapa.PodePasso(p.X, p.Y, dx, dy) {
		p.Rota = nil
		p.RotaPara = ""
		return
	}
	m.andar(p, dx, dy, PASSO, PASSO_DIAGONAL)
}

// aproximar: anda rumo ao alvo. Devolve "chegou", "indo" ou "impossivel".
func (m *Mundo) aproximar(p *Jogador, x, y, dist int) string {
	if cheb(p.X, p.Y, x, y) <= dist {
		p.Rota = nil
		return "chegou"
	}
	chave := fmt.Sprintf("%d,%d,%d", x, y, dist)
	if len(p.Rota) == 0 || p.RotaPara != chave {
		r := m.rotaSegura(p, x, y, dist, false)
		if r == nil {
			return "impossivel"
		}
		p.Rota = r
		p.RotaPara = chave
	}
	if len(p.Rota) > 0 {
		m.seguirRota(p)
	}
	return "indo"
}

// duracaoDaColeta são os ms de uma unidade com a ferramenta dada, já com o desgaste dela e o nível de quem coleta.
func (m *Mundo) duracaoDaColeta(p *Jogador, def Recurso, ferramenta string) int {
	bonus := ITENS[ferramenta].Rapidez*rendeGasta(p.D.Desgaste[ferramenta]) + math.Min(0.25, float64(m.Nivel(p, def.Pericia)-def.Nivel)*0.012)
	return jsRound(float64(def.Tempo) * (1 - bonus))
}

func (m *Mundo) seguirFoco(p *Jogador) {
	f := p.Foco
	e := m.Entidades[f.ID]
	t := m.Agora
	soltar := func() {
		p.Foco = nil
		p.Rota = nil
		m.largar(p)
	}
	if f.Tipo == "pegar" {
		var monte *Monte
		for i := range p.D.Chao {
			if "s"+strconv.Itoa(p.D.Chao[i].ID) == f.ID {
				monte = &p.D.Chao[i]
				break
			}
		}
		if monte == nil {
			soltar()
			return
		}
		r := m.aproximar(p, monte.X, monte.Y, 1)
		if r == "indo" {
			return
		}
		if r == "impossivel" {
			p.Evitar[f.ID] = t + 60_000
		} else if m.recolher(p, true) == 0 {
			m.Evento(p, "aviso", "A mochila está cheia.")
		}
		soltar()
		return
	}
	if f.Tipo == "atacar" {
		c, ok := e.(*CriaturaViva)
		if !ok || c.RenasceEm != 0 || !m.podeGolpear(c, p) {
			soltar()
			return
		}
		if cheb(p.X, p.Y, c.X, c.Y) > 1 {
			// A criatura se mexe: só recalcula a rota quando ela muda de casa.
			if m.aproximar(p, c.X, c.Y, 1) == "impossivel" {
				p.Evitar[c.ID] = t + 20_000
				soltar()
			}
			return
		}
		p.Rota = nil
		if t < p.GolpeEm {
			return
		}
		p.GolpeEm = t + GOLPE
		p.CombateEm = t
		if f := m.folego(p); f != nil && m.criaturaGastaFolego(p, c, f) {
			p.FolegoLutaAte = t + GOLPE
		}
		defC, _ := Ficha(c.Tipo)
		pal := m.palcoDe(c)
		dano := float64(m.golpeCalc(m.Ataque(p), float64(defC.Defesa)))
		if pal != nil {
			dano = pal.AjustarGolpe(c, p, dano)
		}
		dano = math.Min(c.Vida, dano)
		c.Vida -= dano
		if c.Danos == nil {
			c.Danos = map[int64]float64{}
		}
		c.Danos[p.D.ID] += dano
		m.naSessao(p, func(s *Sessao) { s.Dano += dano })
		if c.Alvo == nil {
			c.Alvo = p
		}
		m.abrirLuta(c)
		if m.Feitos != nil {
			m.Feitos.Feriu(p, c, dano)
		}
		if bando := defC.Bando; bando != 0 {
			for _, o := range m.Vizinhos(c.X, c.Y, bando, bando) {
				if cc, ok := o.(*CriaturaViva); ok && cc.Tipo == c.Tipo && cc.Evento == c.Evento && cc.Alvo == nil && cc.RenasceEm == 0 && !cc.Voltando {
					cc.Alvo = p
				}
			}
		}
		m.gastar(p, SlotArma)
		m.efeito(c.X, c.Y, map[string]any{"k": "dano", "i": c.ID, "v": dano, "de": p.ID})
		c.Mudou |= MudVida
		m.mudou(c)
		if pal != nil {
			pal.AoFerir(c, p, dano)
		}
		if c.Vida <= 0 {
			if pal != nil {
				pal.AoAbater(c)
			} else {
				m.abater(c)
			}
			soltar()
		}
		return
	}
	r, ok := e.(*NoRecurso)
	if !ok || r.Cargas <= 0 {
		soltar()
		return
	}
	if cheb(p.X, p.Y, r.X, r.Y) > 1 {
		if m.aproximar(p, r.X, r.Y, 1) == "impossivel" {
			p.Evitar[r.ID] = t + 60_000
			soltar()
		}
		return
	}
	def := RECURSOS[r.Tipo]
	slot, temSlot := ferramentaDaPericia[def.Pericia]
	if p.Progresso == nil {
		if m.Espaco(p) < 1 {
			if p.D.Plano == nil || p.D.Plano.Situacao != "rodando" {
				m.Evento(p, "aviso", "A mochila está cheia.")
			}
			soltar()
			return
		}
		dur := m.duracaoDaColeta(p, def, p.D.Equipado[slot])
		p.Progresso = &Progresso{Tipo: "coletar", Item: def.Item, Fim: t + int64(dur), Dur: dur, Slot: slot}
		p.Mudou |= MudAcao
		MarcarEuSujo(p, EuProgresso)
		m.mudou(p)
		return
	}
	if t < p.Progresso.Fim {
		return
	}
	p.Progresso = nil
	p.Mudou |= MudAcao
	MarcarEuSujo(p, EuProgresso)
	r.Cargas--
	r.Mudou |= MudCargas
	if r.Cargas <= 0 {
		r.RenasceEm = t + int64(float64(def.Renasce)*(0.8+m.sorte()*0.4))
		m.mudou(r)
	}
	if temSlot {
		m.gastar(p, slot)
	}
	rende := m.rendimento(p)
	veio := m.veioItem(rende)
	if veio {
		if m.Feitos != nil {
			m.Feitos.Coletou(p, r.Tipo, 1, r.X, r.Y)
		}
		if m.receberOuDeixar(p, def.Item, 1, p.X, p.Y) > 0 {
			m.efeito(p.X, p.Y, map[string]any{"k": "item", "i": p.ID, "t": def.Item, "q": 1})
		}
	}
	m.GanharXp(p, def.Pericia, m.parcial(float64(def.XP), rende.XP))
	// O plano conta itens, não tentativas: o passo seguinte conta com o que este juntou.
	if ep := p.D.Plano; veio && ep != nil && ep.Situacao == "rodando" && ep.Indice < len(ep.Plano.Passos) {
		passo := ep.Plano.Passos[ep.Indice]
		if passo.Acao == "coletar" && passo.Alvo != nil && *passo.Alvo == r.Tipo {
			m.contarFeito(ep)
			if ep.Feito >= *passo.Quantidade {
				soltar()
				m.proximoPasso(p)
			}
		}
	}
	if r.Cargas <= 0 {
		soltar()
	}
}

func (m *Mundo) abater(c *CriaturaViva) {
	if m.Feitos != nil {
		m.Feitos.Abateu(c)
	}
	def := CRIATURAS[c.Tipo]
	c.Vida = 0
	c.RenasceEm = m.Agora + int64(float64(def.Renasce)*(0.85+m.sorte()*0.3))
	c.Alvo = nil
	m.acalmar(c)
	m.efeito(c.X, c.Y, map[string]any{"k": "morte", "i": c.ID, "t": c.Tipo})
	if def.Falas != nil {
		m.dizer(c, def.Falas.Queda)
	}
	// Cada grupo conta como um time só; quem está sozinho é um time de um.
	type timeInfo struct {
		g       *Grupo
		membros []*Jogador
		dano    float64
	}
	times := []*timeInfo{}
	porChave := map[any]*timeInfo{}
	ids := make([]int64, 0, len(c.Danos))
	for id := range c.Danos {
		ids = append(ids, id)
	}
	sortIDs(ids)
	for _, id := range ids {
		dano := c.Danos[id]
		j := m.Jogadores[id]
		if j == nil || j.SalaID != c.SalaID {
			continue
		}
		g := m.Grupos.De(j)
		var chave any = j.D.ID
		if g != nil {
			chave = g // o ponteiro, e não g.ID: o número do grupo pode ser igual ao de uma conta
		}
		ti := porChave[chave]
		if ti == nil {
			ti = &timeInfo{g: g}
			if g != nil {
				ti.membros = m.Grupos.PertoNaSala(g, Ponto{X: c.X, Y: c.Y}, c.SalaID)
			}
			porChave[chave] = ti
			times = append(times, ti)
		}
		achou := false
		for _, x := range ti.membros {
			if x == j {
				achou = true
				break
			}
		}
		if !achou {
			ti.membros = append(ti.membros, j)
		}
		ti.dano += dano
	}
	sort.SliceStable(times, func(a, b int) bool { return times[a].dano > times[b].dano })
	rende := func(j *Jogador) Rendimento {
		if def.Chefe {
			return m.rendimentoNoChefe(j, c.Danos[j.D.ID]/c.VidaMax)
		}
		return m.rendimento(j)
	}
	cheias := map[*Jogador]ValorDaVitoria{}
	for n, ti := range times {
		parte := ti.dano / c.VidaMax
		k := len(ti.membros)
		// Com fôlego ligado em grupo, mede o rendimento médio (ponderado por dano) dos combatentes ativos
		// para impedir carona ociosa com rendimento 100%/descanso às custas de um lutador exausto (5%).
		rCombatentes := Rendimento{1, 1}
		if k > 1 && m.Folego && ti.dano > 0 {
			var somaXP, somaSaque, somaDano float64
			for _, j := range ti.membros {
				if dj := c.Danos[j.D.ID]; dj > 0 {
					rj := rende(j)
					somaXP += rj.XP * dj
					somaSaque += rj.Saque * dj
					somaDano += dj
				}
			}
			if somaDano > 0 {
				rCombatentes = Rendimento{XP: somaXP / somaDano, Saque: somaSaque / somaDano}
			}
		}
		limiarAtivo := 1.0 / float64(2*k)
		rendeNoTime := func(j *Jogador) Rendimento {
			rj := rende(j)
			if k > 1 && m.Folego && ti.dano > 0 && c.Danos[j.D.ID]/ti.dano < limiarAtivo {
				return limitarRendimentoCarona(rj, rCombatentes)
			}
			return rj
		}
		// O total cresce com o grupo: juntos, ninguém ganha menos do que ganharia lutando lado a lado sem grupo.
		xp := (float64(def.XP) * math.Min(1, parte*1.4) * (1 + 0.4*float64(k-1))) / float64(k)
		// Em grupo, quem está mais de 8 níveis abaixo da criatura aprende menos: contas fracas não sobem de carona.
		for _, j := range ti.membros {
			if k > 1 && m.Folego && !def.Chefe && c.Danos[j.D.ID] <= 0 {
				if fj := m.folego(j); fj != nil && !m.gastaFolego(j, fj) {
					m.consumirFolego(j, fj, GOLPE)
				}
			}
			q := xp
			if k > 1 {
				q = xp * math.Min(1, float64(m.Nivel(j, PericiaCombate)+8)/float64(def.Nivel))
			}
			ganha := m.parcial(q, rendeNoTime(j).XP)
			if def.Chefe && c.Danos[j.D.ID]/c.VidaMax >= danoDeQuemLutou && m.temVitoriaCheia(j) {
				cheias[j] = valorDaVitoria(c.Tipo, m.Nivel(j, PericiaCombate))
				ganha = maxInt(ganha, cheias[j].XP)
			}
			m.GanharXp(j, PericiaCombate, ganha)
		}
		if parte < 0.15 && n > 0 && !def.Chefe {
			continue
		}
		for _, j := range ti.membros {
			if def.Chefe && c.Danos[j.D.ID]/c.VidaMax < danoDeQuemLutou {
				continue
			}
			m.creditarAbate(j, c.Tipo)
		}
		ouro := func() float64 { return float64(def.Ouro[0]) + m.sorte()*float64(def.Ouro[1]-def.Ouro[0]) }
		dar := func(j *Jogador, item string, q int) int {
			r := m.receberOuDeixar(j, item, q, c.X, c.Y)
			if r > 0 {
				m.efeito(j.X, j.Y, map[string]any{"k": "item", "i": j.ID, "t": item, "q": r})
			}
			return r
		}
		partilha := []string{}
		if def.Chefe {
			// chefe: cada um que causou ao menos 4% do dano sorteia o próprio saque
			for _, j := range ti.membros {
				if c.Danos[j.D.ID]/c.VidaMax >= danoDeQuemLutou {
					ganho := rendeNoTime(j).Saque
					moedas := int64(m.parcial(ouro()*math.Max(0.35, parte/float64(k)), ganho))
					cheia, ehCheia := cheias[j]
					moedas = max64i(moedas, cheia.Ouro)
					veio := []string{fmt.Sprintf("%d de ouro", moedas)}
					m.GanharOuro(j, moedas, "chefes")
					for _, s := range def.Saque {
						if m.sorte() < s.Chance*ganho {
							q := s.Min + int(m.sorte()*float64(s.Max-s.Min+1))
							r := dar(j, s.Item, q)
							suf := ""
							if r < q {
								suf = " (ficou no chão)"
							}
							veio = append(veio, fmt.Sprintf("%d× %s%s", q, ITENS[s.Item].Nome, suf))
						}
					}
					partilha = append(partilha, fmt.Sprintf("%s: %s", j.D.Nome, strings.Join(veio, ", ")))
					if ehCheia {
						m.usarVitoriaCheia(j)
						m.Evento(j, "premio", fmt.Sprintf("Vitória cheia contra %s: %s.", def.Nome, vitoriasRestantes(j.D.Folego)))
					}
				}
			}
		} else if n == 0 {
			// criatura comum: ouro dividido e itens em rodízio
			total := jsRound(ouro())
			vez := 0
			if ti.g != nil {
				vez = ti.g.Vez
				ti.g.Vez++
			}
			for z, j := range ti.membros {
				extra := 0
				if (z+vez)%k < total%k {
					extra = 1
				}
				m.GanharOuro(j, int64(m.parcial(float64(total/k+extra), rendeNoTime(j).Saque)), "caca")
			}
			for _, s := range def.Saque {
				if m.sorte() < s.Chance {
					q := s.Min + int(m.sorte()*float64(s.Max-s.Min+1))
					quem := ti.membros[vez%k]
					for z := 0; z < k && m.Espaco(quem) < q; z++ {
						quem = ti.membros[(vez+z)%k]
					}
					if m.veioItem(rendeNoTime(quem)) {
						dar(quem, s.Item, q)
					}
				}
			}
		}
		if def.Chefe {
			for _, j := range ti.membros {
				txt := def.Nome + " caiu!"
				if len(partilha) > 0 {
					txt += " " + strings.Join(partilha, ". ") + "."
				}
				m.Evento(j, "chefe", txt)
			}
		}
	}
	lutaram := []*Jogador{}
	if def.Chefe {
		for _, ti := range times {
			lutaram = append(lutaram, ti.membros...)
		}
	}
	for k := range c.Danos {
		delete(c.Danos, k)
	}
	c.Mudou |= MudVida
	m.mudou(c)
	// O abate de um chefe vai para o disco junto com o saque.
	if def.Chefe {
		if err := m.Banco.Transacao(func() error {
			for _, j := range lutaram {
				if err := m.Banco.Salvar(j.D.ID, j.D); err != nil {
					return err
				}
			}
			return m.salvarChefes()
		}); err != nil {
			m.Falhas++
			for _, j := range lutaram {
				MarcarDBSujo(j)
			}
			fmt.Fprintf(os.Stderr, "Não foi possível gravar o abate do chefe %s; nova tentativa no próximo salvamento: %v\n", c.Tipo, err)
		} else {
			for _, j := range lutaram {
				j.DBSujo = false
			}
		}
	}
}

func (m *Mundo) creditarAbate(j *Jogador, tipo string) {
	m.anotar(j, func(b *Balanco) { b.Abates[tipo]++ })
	m.naSessao(j, func(s *Sessao) {
		mais(&s.Abates, tipo, 1)
		s.modo(m.Controle(j)).Abates++
	})
	m.Primeiro(j, "combate")
	MarcarDBSujo(j)
	m.Contratos.Registrar(j, "cacar", tipo)
	ep := j.D.Plano
	if ep == nil || ep.Situacao != "rodando" {
		return
	}
	passos := ep.Plano.Passos
	agora := ""
	if ep.Indice < len(passos) {
		agora = passos[ep.Indice].Acao
	}
	var seguinte *Passo
	if ep.Indice+1 < len(passos) {
		seguinte = &passos[ep.Indice+1]
	}
	if agora == "seguir" {
		ep.Avancou = true
	}
	// Revidou a caminho da caçada: o abate já vale para o passo de caça que vem a seguir.
	if (agora == "ir" || agora == "reunir_grupo") && seguinte != nil && seguinte.Acao == "cacar" && seguinte.Alvo != nil && *seguinte.Alvo == tipo {
		m.proximoPasso(j)
	}
	if ep.Indice < len(passos) {
		passo := passos[ep.Indice]
		if passo.Acao == "cacar" && passo.Alvo != nil && *passo.Alvo == tipo {
			m.contarFeito(ep)
			MarcarEuSujo(j, EuPlano)
			if passo.Quantidade != nil && ep.Feito >= *passo.Quantidade {
				m.proximoPasso(j)
			}
		}
	}
}

// trocarAlvo: o alvo caiu ou fugiu: a criatura vira para outro agressor por perto; sem nenhum, volta e se recupera.
func (m *Mundo) trocarAlvo(c *CriaturaViva) {
	var melhor *Jogador
	dano := 0.0
	ids := make([]int64, 0, len(c.Danos))
	for id := range c.Danos {
		ids = append(ids, id)
	}
	sortIDs(ids)
	for _, id := range ids {
		d := c.Danos[id]
		j := m.Jogadores[id]
		if j != nil && j != c.Alvo && j.D.Vida > 0 && j.RenasceEm == 0 && d > dano && cheb(c.X, c.Y, j.X, j.Y) <= 10 && !m.Mapa.Seguro(j.X, j.Y) {
			melhor = j
			dano = d
		}
	}
	c.Alvo = melhor
	c.Voltando = melhor == nil
}

func (m *Mundo) acalmar(c *CriaturaViva) {
	c.Aviso = nil
	delete(m.avisos, c)
	c.LutaDesde = 0
	c.TrocaEm = 0
	c.Invocou = 0
	c.Furioso = false
	c.RecuperaEm = 0
}

func (m *Mundo) ferir(p *Jogador, dano float64, tipo, k, de string) {
	sofreu := math.Max(0, math.Min(dano, p.D.Vida))
	m.naSessao(p, func(s *Sessao) { s.Sofrido += sofreu })
	p.D.Vida -= dano
	f := map[string]any{"k": k, "i": p.ID, "v": dano}
	if de != "" {
		f["de"] = de
	}
	m.efeito(p.X, p.Y, f)
	p.Mudou |= MudVida
	MarcarEuSujo(p, EuVitals|EuFlags)
	m.mudou(p)
	if p.D.Vida <= 0 {
		m.derrubar(p, tipo)
	}
}

// atingir: golpe de uma criatura já com a fúria aplicada.
func (m *Mundo) atingir(c *CriaturaViva, p *Jogador, forca float64) {
	def, _ := Ficha(c.Tipo)
	f := 1.0
	pal := m.palcoDe(c)
	if pal != nil {
		f = pal.Forca(c, p)
	} else if c.Furioso && def.Furia != nil {
		f = def.Furia.Forca
	}
	antes := p.D.Vida
	p.CombateEm = m.Agora
	m.gastar(p, SlotArmadura)
	if def.Veneno != nil && m.sorte() < def.Veneno.Chance {
		p.Veneno = &VenenoAtivo{Dano: def.Veneno.Dano, Restam: def.Veneno.Vezes, Em: m.Agora + 1000, De: c.Tipo}
	}
	m.ferir(p, float64(m.golpeCalc(float64(def.Ataque)*forca*f, m.Defesa(p))), c.Tipo, "dano", c.ID)
	if pal != nil {
		sofreu := antes - p.D.Vida
		if sofreu > antes {
			sofreu = antes
		}
		pal.AoSofrer(c, p, sofreu)
	}
}

func (m *Mundo) envolvidos(c *CriaturaViva) []*Jogador {
	out := []*Jogador{}
	ids := make([]int64, 0, len(c.Danos))
	for id := range c.Danos {
		ids = append(ids, id)
	}
	sortIDs(ids)
	for _, id := range ids {
		j := m.Jogadores[id]
		if j != nil && j.RenasceEm == 0 && cheb(c.X, c.Y, j.X, j.Y) <= 12 {
			out = append(out, j)
		}
	}
	return out
}

func (m *Mundo) abrirLuta(c *CriaturaViva) {
	if c.LutaDesde != 0 {
		return
	}
	c.LutaDesde = m.Agora
	c.PancadaEm = m.Agora + 3000
	if def, ok := Ficha(c.Tipo); ok && def.Falas != nil {
		m.dizer(c, def.Falas.Inicio)
	}
}

// Dizer exibe um balão de fala da criatura.
func (m *Mundo) Dizer(c *CriaturaViva, s string) { m.dizer(c, s) }

func (m *Mundo) dizer(c *CriaturaViva, s string) {
	if s != "" {
		m.efeito(c.X, c.Y, map[string]any{"k": "fala", "i": c.ID, "s": s})
	}
}

// manhas: o que só um chefe faz: chamar ajuda, trocar de alvo e se enfurecer.
func (m *Mundo) manhas(c *CriaturaViva) {
	def := CRIATURAS[c.Tipo]
	t := m.Agora
	gente := m.envolvidos(c)
	if len(gente) == 0 {
		return
	}
	if def.Invoca != nil && c.Invocou < len(def.Invoca.Em) && c.Vida/c.VidaMax <= def.Invoca.Em[c.Invocou] {
		if def.Falas != nil && c.Invocou < len(def.Falas.Ajuda) {
			m.dizer(c, def.Falas.Ajuda[c.Invocou])
		}
		c.Invocou++
		perto := []*CriaturaViva{}
		for _, o := range m.Criaturas {
			if o.Tipo == def.Invoca.Tipo && o.Alvo == nil && cheb(o.OrigemX, o.OrigemY, c.X, c.Y) < COLEIRA-1 {
				perto = append(perto, o)
			}
		}
		if len(perto) > def.Invoca.Quantos {
			perto = perto[:def.Invoca.Quantos]
		}
		vagas := [][2]int{{2, 0}, {-2, 0}, {0, 2}, {0, -2}, {2, 2}, {-2, -2}}
		for _, o := range perto {
			var vaga *[2]int
			for i := range vagas {
				if m.Mapa.Livre(c.X+vagas[i][0], c.Y+vagas[i][1]) {
					vaga = &vagas[i]
					break
				}
			}
			if vaga == nil {
				continue
			}
			o.RenasceEm = 0
			o.Vida = o.VidaMax
			for k := range o.Danos {
				delete(o.Danos, k)
			}
			o.Voltando = false
			o.X = c.X + vaga[0]
			o.Y = c.Y + vaga[1]
			o.Dur = 0
			o.Alvo = gente[int(m.sorte()*float64(len(gente)))]
			m.reposicionar(o)
		}
		if len(perto) > 0 {
			for _, p := range gente {
				m.Evento(p, "luta", def.Nome+" chamou ajuda!")
			}
		}
	}
	if def.Troca != 0 && t >= c.TrocaEm {
		c.TrocaEm = t + int64(def.Troca)
		outros := []*Jogador{}
		for _, p := range gente {
			if p != c.Alvo {
				outros = append(outros, p)
			}
		}
		if len(outros) > 0 {
			c.Alvo = outros[int(m.sorte()*float64(len(outros)))]
		}
	}
	if def.Furia != nil && !c.Furioso && t-c.LutaDesde > int64(def.Furia.Apos) {
		c.Furioso = true
		if def.Falas != nil {
			m.dizer(c, def.Falas.Furia)
		}
		for _, p := range gente {
			m.Evento(p, "luta", def.Nome+" se enfureceu!")
		}
	}
}

func (m *Mundo) derrubar(p *Jogador, tipo string) {
	if m.Feitos != nil {
		m.Feitos.Caiu(p)
	}
	perda := int64(math.Floor(float64(p.D.Ouro) * PERDA_MORTE))
	if p.SalaID != SalaMundo {
		perda = 0 // cair na masmorra custa só a tentativa
	}
	p.D.Vida = 0
	p.RenasceEm = m.Agora + 4000
	p.CombateEm = 0
	p.FolegoLutaAte = 0
	p.Foco = nil
	p.Rota = nil
	p.Direcao = nil
	m.definirFuga(p, false)
	p.Agressor = nil
	p.Guardando = false
	p.Progresso = nil
	p.Dur = 0
	p.Veneno = nil
	m.GastarOuro(p, perda, "quedas")
	m.anotar(p, func(b *Balanco) {
		b.Mortes++
	})
	m.naSessao(p, func(s *Sessao) { s.Quedas++ })
	m.efeito(p.X, p.Y, map[string]any{"k": "queda", "i": p.ID})
	defTipo, _ := Ficha(tipo)
	if p.SalaID != SalaMundo {
		m.Evento(p, "morte", fmt.Sprintf("%s derrubou você. Você acorda na entrada, sem perder ouro.", defTipo.Nome))
	} else {
		m.Evento(p, "morte", fmt.Sprintf("%s derrubou você. Perdeu %d de ouro e volta à vila.", defTipo.Nome, perda))
	}
	for _, o := range m.Criaturas {
		if o.Alvo == p {
			m.trocarAlvo(o)
		}
	}
	for _, o := range m.CriaturasEvento {
		if o.Alvo == p {
			o.Alvo = nil
		}
	}
	if m.Eventos != nil {
		m.Eventos.AoCair(p)
	}
	if cv := m.salaDe(p); cv != nil {
		cv.AoCair(p)
	}
	m.Desafios.AoCair(p)
	e := p.D.Plano
	if e != nil && m.Agora-deref64(e.UltimaQueda) > 1_800_000 {
		e.Mortes = 0 // rotinas longas: só quedas seguidas contam
	}
	if e != nil {
		t := m.Agora
		e.UltimaQueda = &t
		e.Mortes++
		if e.Mortes >= 2 {
			m.EncerrarPlano(p, "falhou", "Plano abandonado: caiu 2 vezes em menos de meia hora. Leve comida, melhore o equipamento ou mude o alvo.")
		}
	}
	p.Mudou |= MudVida
	MarcarEuSujo(p, EuVitals|EuOuro|EuAlvo|EuProgresso|EuFlags)
	m.mudou(p)
}

// ===== criaturas =========================================================

func (m *Mundo) passoCriatura(c *CriaturaViva) {
	t := m.Agora
	def := CRIATURAS[c.Tipo]
	if c.RenasceEm != 0 {
		if t < c.RenasceEm {
			return
		}
		c.RenasceEm = 0
		c.Vida = c.VidaMax
		c.X = c.OrigemX
		c.Y = c.OrigemY
		c.Dur = 0
		c.Voltando = false
		for k := range c.Danos {
			delete(c.Danos, k)
		}
		c.Mudou |= MudPos | MudVida
		m.reposicionar(c)
		return
	}
	if t < c.LivreEm {
		return
	}
	if c.Aviso != nil {
		m.soltarPancada(c)
		return
	}
	if c.RecuperaEm != 0 && t >= c.RecuperaEm {
		c.RecuperaEm = 0
		if c.Alvo == nil {
			c.Voltando = true
		}
	}
	longe := cheb(c.X, c.Y, c.OrigemX, c.OrigemY)
	if c.Alvo != nil && (c.Alvo.RenasceEm != 0 || m.Jogadores[c.Alvo.D.ID] == nil || longe > COLEIRA || m.Mapa.Seguro(c.Alvo.X, c.Alvo.Y) || cheb(c.X, c.Y, c.Alvo.X, c.Alvo.Y) > 12) {
		if longe > COLEIRA {
			c.Alvo = nil
			c.Voltando = true
		} else {
			m.trocarAlvo(c)
		}
	}
	if c.Voltando {
		m.acalmar(c)
		if longe <= 1 {
			c.Voltando = false
			c.Vida = c.VidaMax
			for k := range c.Danos {
				delete(c.Danos, k)
			}
			c.Mudou |= MudVida
			m.mudou(c)
			return
		}
		// Em linha reta, um obstáculo o prenderia num vaivém sem fim, fora do alcance das caçadas.
		lado := m.Mapa.Lado
		if len(c.Rota) == 0 || cheb(c.X, c.Y, c.Rota[0]%lado, c.Rota[0]/lado) != 1 {
			c.Rota = m.Mapa.Caminho(c.X, c.Y, c.OrigemX, c.OrigemY, 1)
		}
		if len(c.Rota) == 0 {
			c.X = c.OrigemX
			c.Y = c.OrigemY
			c.Dur = 0
			m.reposicionar(c)
			return
		}
		k := c.Rota[0]
		c.Rota = c.Rota[1:]
		passo := float64(def.Passo) * 0.7
		m.andar(c, k%lado-c.X, k/lado-c.Y, jsRound(passo), jsRound(passo*1.4))
		return
	}
	c.Rota = nil
	if c.Alvo == nil && def.Agressivo {
		d, espera := VISAO_CRIATURA+1, false
		for _, e := range m.Vizinhos(c.X, c.Y, VISAO_CRIATURA, VISAO_CRIATURA) {
			p, ok := e.(*Jogador)
			if !ok || p.RenasceEm != 0 || p.SalaID != c.SalaID || m.Mapa.Seguro(p.X, p.Y) || m.Masmorra.naPorta(p) {
				continue
			}
			if !def.Chefe && m.Nivel(p, PericiaCombate) >= def.Nivel+4 {
				continue
			}
			if def.Chefe && m.Contratos.trazRecado(p, c.Tipo) != "" {
				espera = true // ouve antes de lutar
				continue
			}
			if dd := cheb(c.X, c.Y, p.X, p.Y); dd < d {
				d = dd
				c.Alvo = p
			}
		}
		if c.Alvo == nil && espera {
			c.LivreEm = t + 500 // parado, para que se possa chegar perto e falar
			return
		}
	}
	if c.Alvo != nil {
		p := c.Alvo
		if p.Agressor == nil {
			p.Agressor = c
		}
		m.abrirLuta(c)
		if def.Chefe {
			m.manhas(c)
			if c.Alvo != p {
				return
			}
		}
		m.lutar(c, p)
		return
	}
	if m.sorte() < 0.3 {
		dx := int(m.sorte()*3) - 1
		dy := int(m.sorte()*3) - 1
		if (dx != 0 || dy != 0) && absInt(c.X+dx-c.OrigemX) <= 4 && absInt(c.Y+dy-c.OrigemY) <= 4 && m.Mapa.PodePasso(c.X, c.Y, dx, dy) {
			m.andar(c, dx, dy, jsRound(float64(def.Passo)*1.6), jsRound(float64(def.Passo)*2.2))
		}
	}
	c.LivreEm = max64i(c.LivreEm, t+700+int64(m.sorte()*1800))
}

func (m *Mundo) soltarPancada(c *CriaturaViva) {
	a := c.Aviso
	def, _ := Ficha(c.Tipo)
	g := def.Pancada
	t := m.Agora
	c.Aviso = nil
	delete(m.avisos, c)
	c.PancadaEm = t + int64(g.Cada)
	c.GolpeEm = t + GOLPE_CRIATURA
	for _, e := range m.Vizinhos(a.X, a.Y, a.Raio, a.Raio) {
		p, ok := e.(*Jogador)
		if !ok || p.RenasceEm != 0 || m.Mapa.Seguro(p.X, p.Y) {
			continue
		}
		if !m.podeSofrer(c, p) {
			continue
		}
		m.atingir(c, p, g.Forca)
	}
}

func (m *Mundo) lutar(c *CriaturaViva, p *Jogador) {
	t := m.Agora
	def, _ := Ficha(c.Tipo)
	dist := cheb(c.X, c.Y, p.X, p.Y)
	g := def.Pancada
	if g != nil && t >= c.PancadaEm && dist <= mapaRaio(g, c) {
		ox, oy := p.X, p.Y
		if g.Onde == "si" {
			ox, oy = c.X, c.Y
		}
		c.Aviso = &AvisoCriatura{X: ox, Y: oy, Raio: g.Raio, Desde: t, Fim: t + int64(g.Aviso)}
		c.LivreEm = t + int64(g.Aviso)
		m.avisos[c] = true
		m.efeito(ox, oy, map[string]any{"k": "aviso", "i": c.ID, "r": g.Raio, "ms": g.Aviso})
		return
	}
	if def.Alcance != 0 && dist > 1 && dist <= def.Alcance && m.Mapa.LinhaLivre(c.X, c.Y, p.X, p.Y) {
		if t < c.GolpeEm {
			return
		}
		c.GolpeEm = t + GOLPE_CRIATURA
		m.efeito(p.X, p.Y, map[string]any{"k": "tiro", "de": []int{c.X, c.Y}})
		m.atingir(c, p, 1)
		return
	}
	if dist > 1 {
		if !m.rumo(c, p.X, p.Y, float64(def.Passo)) {
			c.LivreEm = t + 400
		}
		return
	}
	if t < c.GolpeEm {
		return
	}
	c.GolpeEm = t + GOLPE_CRIATURA
	m.atingir(c, p, 1)
}

func (m *Mundo) passoDeEvento(c *CriaturaViva) {
	t := m.Agora
	if t < c.LivreEm {
		return
	}
	if c.Aviso != nil {
		m.soltarPancada(c)
		return
	}
	def, _ := Ficha(c.Tipo)
	p := m.Eventos.EscolherAlvo(c)
	c.Alvo = p
	if p != nil {
		c.Rota = nil
		if p.Agressor == nil {
			p.Agressor = c
		}
		m.abrirLuta(c)
		m.lutar(c, p)
		return
	}
	cm := c.Meta
	if cm == nil {
		c.LivreEm = t + 500
		return
	}
	if cheb(c.X, c.Y, cm.X, cm.Y) <= 1 {
		if t >= c.GolpeEm {
			c.GolpeEm = t + GOLPE_CRIATURA
			m.Eventos.GolpearMeta(c)
		}
		return
	}
	if len(c.Rota) == 0 {
		c.Rota = m.Mapa.Caminho(c.X, c.Y, cm.X, cm.Y, 1)
	}
	if len(c.Rota) == 0 {
		c.LivreEm = t + 1000
		return
	}
	k := c.Rota[0]
	c.Rota = c.Rota[1:]
	m.andar(c, k%m.Mapa.Lado-c.X, k/m.Mapa.Lado-c.Y, def.Passo, jsRound(float64(def.Passo)*1.4))
}

func mapaRaio(g *Pancada, c *CriaturaViva) int {
	if g.Onde == "si" {
		return g.Raio
	}
	return g.Raio + 1
}

func (m *Mundo) rumo(c *CriaturaViva, x, y int, passo float64) bool {
	dx := sinalInt(x - c.X)
	dy := sinalInt(y - c.Y)
	ali := [5][2]int{{dx, dy}, {dx, 0}, {0, dy}, {dx, -dy}, {-dx, dy}}
	ali[3][1] = 0
	if dy != 0 {
		ali[3][1] = -dy
	} else {
		ali[3][1] = 1
	}
	ali[4][0] = 1
	if dx != 0 {
		ali[4][0] = -dx
	}
	ali[4][1] = dy
	for _, a := range ali {
		if (a[0] != 0 || a[1] != 0) && m.Mapa.PodePasso(c.X, c.Y, a[0], a[1]) {
			m.andar(c, a[0], a[1], jsRound(passo), jsRound(passo*1.4))
			return true
		}
	}
	return false
}

func sinalInt(n int) int {
	if n > 0 {
		return 1
	}
	if n < 0 {
		return -1
	}
	return 0
}

// ===== piloto (executor de planos) =======================================

// instintos: reações de sobrevivência. Devolve true se já usou a vez do personagem.
func (m *Mundo) instintos(p *Jogador) bool {
	i := p.D.Instintos
	max := m.VidaMaxima(p)
	comeu, antes := m.curar(p)
	if p.SalaID != SalaMundo {
		return false
	}
	if i.Esquivar && len(m.avisos) > 0 && m.esquivar(p) {
		return true
	}
	if g := m.guardaAtiva(p); g != nil && p.Agressor != nil && p.Agressor.Evento == "" && !p.D.Fuga && CRIATURAS[p.Agressor.Tipo].Nivel > m.tetoDa(p, g) && !m.Mapa.Seguro(p.X, p.Y) {
		e := p.D.Plano
		if p.Foco != nil {
			p.Evitar[p.Foco.ID] = m.Agora + 10*60_000
		}
		m.definirFuga(p, true)
		p.Foco = nil
		p.Rota = nil
		m.largar(p)
		e.Recuos++
		m.Evento(p, "fuga", fmt.Sprintf("%s (nível %d) passa do limite da guarda: recuando para a vila.", CRIATURAS[p.Agressor.Tipo].Nome, CRIATURAS[p.Agressor.Tipo].Nivel))
		if e.Recuos >= maxRecuos {
			e.Recolher = fmt.Sprintf("%d recuos por criaturas acima do limite da guarda.", maxRecuos)
		}
	}
	if !p.D.Fuga && p.D.Vida/float64(max)*100 < float64(i.FugirAbaixo) {
		dano := m.danoProvavel(p, RECARGA_COMIDA)
		m.definirFuga(p, true)
		p.Foco = nil
		p.Rota = nil
		m.largar(p)
		m.Evento(p, "fuga", "Vida baixa: recuando para a vila. "+m.motivoDaFuga(p, comeu, antes))
		m.avisarCuraFraca(p, dano)
		m.fugiuSemComida(p)
	}
	if p.D.Fuga {
		if m.Mapa.Seguro(p.X, p.Y) {
			p.Rota = nil
			if p.D.Vida >= float64(max)*0.85 {
				m.definirFuga(p, false)
			} else {
				return true
			}
		} else {
			m.aproximar(p, m.Mapa.Nascimento.X, m.Mapa.Nascimento.Y, 3)
			return true
		}
	}
	if p.D.Plano != nil && (p.D.Plano.Recolher != "" || p.D.Plano.Pausar) {
		return false
	}
	a := p.Agressor
	if a != nil && i.Revidar && (p.Foco == nil || p.Foco.Tipo != "atacar") && cheb(p.X, p.Y, a.X, a.Y) <= 2 {
		if m.enfrenta(p, a) {
			m.largar(p)
			p.Rota = nil
			p.Foco = &Foco{Tipo: "atacar", ID: a.ID, Auto: true}
		}
	}
	return false
}

// lutaPorPlano diz se o passo atual do plano é dos que se cumprem no campo, onde a comida decide.
func lutaPorPlano(p *Jogador) bool {
	e := p.D.Plano
	if e == nil || e.Situacao != "rodando" || e.Indice >= len(e.Plano.Passos) {
		return false
	}
	acao := e.Plano.Passos[e.Indice].Acao
	return acao == "cacar" || acao == "coletar"
}

// fugiuSemComida encerra o plano que só vai e volta: sem comida, várias fugas seguidas sem nenhum avanço.
func (m *Mundo) fugiuSemComida(p *Jogador) {
	if !lutaPorPlano(p) || temComida(p) {
		return
	}
	e := p.D.Plano
	e.FugasSemComida++
	if e.FugasSemComida < maxFugasFome || e.Recolher != "" {
		return
	}
	e.Recolher = fmt.Sprintf("a comida acabou e %d fugas não renderam.", maxFugasFome)
	noCofre := false
	for k, n := range p.D.Cofre {
		noCofre = noCofre || (n > 0 && ITENS[k].Cura > 0)
	}
	if noCofre {
		e.Recolher += " Retire mais do cofre."
	} else {
		e.Recolher += " Cozinhe ou compre mais."
	}
}

// esquivar: sai de um golpe anunciado, depois de um tempo de reação. Devolve true se usou a vez.
func (m *Mundo) esquivar(p *Jogador) bool {
	for c := range m.avisos {
		if c.Aviso == nil {
			continue
		}
		if !m.podeSofrer(c, p) {
			continue
		}
		a := c.Aviso
		d := cheb(p.X, p.Y, a.X, a.Y)
		if d > a.Raio+1 {
			continue
		}
		if d > a.Raio {
			// já fora: não volta para dentro
			if p.Foco == nil || p.Foco.Tipo != "atacar" {
				return false
			}
			e := m.Entidades[p.Foco.ID]
			if e == nil {
				return true
			}
			ec := e.GetCorpo()
			return cheb(p.X, p.Y, ec.X, ec.Y) > 1
		}
		if m.Agora < a.Desde+REACAO {
			return false
		}
		var melhor [2]int
		tem := false
		nota := math.Inf(-1)
		for _, dxy := range [8][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
			x, y := dxy[0], dxy[1]
			longe := cheb(p.X+x, p.Y+y, a.X, a.Y)
			if longe <= d {
				continue
			}
			// Entre saídas iguais, a que fica perto da toca da criatura: levá-la para longe faria a luta recomeçar.
			n := -math.Hypot(float64(p.X+x-c.OrigemX), float64(p.Y+y-c.OrigemY))
			if x != 0 && y != 0 {
				n -= 0.5
			}
			if n > nota && m.Mapa.PodePasso(p.X, p.Y, x, y) {
				nota = n
				melhor = [2]int{x, y}
				tem = true
			}
		}
		if !tem {
			return false
		}
		m.largar(p)
		p.Rota = nil
		m.andar(p, melhor[0], melhor[1], PASSO, PASSO_DIAGONAL)
		return true
	}
	return false
}

func (m *Mundo) contarFeito(e *EstadoPlano) {
	e.Avancou = true
	e.Feito++
	e.FugasSemComida = 0
	if e.Feito == 1 {
		v := e.AtivoPasso
		e.PrimeiroEm = &v
	}
}

func (m *Mundo) proximoPasso(p *Jogador) {
	e := p.D.Plano
	if e == nil {
		return
	}
	ms := e.AtivoPasso
	for len(e.Duracoes) <= e.Indice {
		e.Duracoes = append(e.Duracoes, nil)
	}
	e.Duracoes[e.Indice] = &DuracaoPasso{MS: ms, Feito: e.Feito}
	if e.Indice < len(e.Plano.Passos) {
		s := e.Plano.Passos[e.Indice]
		if ms >= 60_000 && s.Quantidade != nil && e.Feito >= *s.Quantidade {
			m.Evento(p, "etapa", fmt.Sprintf("Passo %d de %d concluído em %s: %s.", e.Indice+1, len(e.Plano.Passos), tempoCurto(ms), DescreverPasso(s)))
		}
	}
	e.AtivoPasso = 0
	e.PrimeiroEm = nil
	e.FeitoAntes = 0
	e.SemAlvoDesde = nil
	e.Ocorrencia = ""
	e.SalaMasmorra, e.SalaEm = 0, 0
	e.FugasNoEvento = 0
	e.CuraFracaDita = false
	e.Indice++
	e.Feito = 0
	e.FugasSemComida = 0
	e.Prazo = nil
	p.Guardando = false
	p.EsperaAte = 0
	MarcarEuSujo(p, EuPlano)
}

// naEstrutura: caminha até uma estrutura; falha o plano se não houver caminho.
func (m *Mundo) naEstrutura(p *Jogador, tipo, quadro string) bool {
	var e Estrutura
	if quadro != "" {
		for _, q := range m.Mapa.Estruturas {
			if q.Tipo == tipo && q.Quadro == quadro {
				e = q
				break
			}
		}
	} else {
		e = m.estrutura[tipo]
	}
	r := m.aproximar(p, e.X, e.Y, 1)
	if r == "impossivel" {
		m.EncerrarPlano(p, "falhou", "Sem caminho até "+e.Nome+".")
	}
	return r == "chegou"
}

func (m *Mundo) depositar(p *Jogador, item string, n int) int {
	total := moverAoCofre(p.D.Mochila, p.D.Cofre, item, n)
	if total > 0 {
		MarcarEuSujo(p, EuInv|EuCofre)
	}
	return total
}

func (m *Mundo) conduzir(p *Jogador) {
	e := p.D.Plano
	t := m.Agora
	if e == nil || e.Indice >= len(e.Plano.Passos) {
		if e == nil {
			return
		}
		e.Volta++
		e.Indice = 0
		acabou := e.Plano.Repetir != 0 && e.Volta >= e.Plano.Repetir
		if motivo := m.semLutaEmTudo(p, e); motivo != "" && (acabou || !e.Avancou) {
			m.EncerrarPlano(p, "falhou", semLutaNoPlano+motivo)
		} else if acabou {
			txt := "Plano concluído"
			if e.Plano.Nome != nil && *e.Plano.Nome != "" {
				txt += ": " + *e.Plano.Nome
			}
			txt += "."
			if pend := m.pendenciasAoFim(p, e); len(pend) > 0 {
				txt += " Ficou pendente: " + strings.Join(pend, " ")
			}
			m.EncerrarPlano(p, "concluido", txt)
		} else if !e.Avancou {
			m.EncerrarPlano(p, "falhou", "A última volta não rendeu nada, então o plano parou.")
		}
		e.Avancou = false
		MarcarEuSujo(p, EuPlano)
		return
	}
	passo := e.Plano.Passos[e.Indice]
	falhar := func(texto string) {
		m.EncerrarPlano(p, "falhou", fmt.Sprintf("Passo %d falhou: %s", e.Indice+1, texto))
	}
	if e.Pausar {
		if m.Mapa.Seguro(p.X, p.Y) || m.aproximar(p, m.Mapa.Nascimento.X, m.Mapa.Nascimento.Y, 3) != "indo" {
			m.pausarAqui(p)
		}
		return
	}
	if e.Recolher != "" {
		if m.Mapa.Seguro(p.X, p.Y) || m.aproximar(p, m.Mapa.Nascimento.X, m.Mapa.Nascimento.Y, 3) != "indo" {
			quem := ""
			if e.Plano.Guarda != nil {
				quem = " pela guarda"
			}
			m.EncerrarPlano(p, "falhou", "Plano encerrado"+quem+", em segurança: "+e.Recolher)
		}
		return
	}
	if m.pararSemFolego(p, e, passo) {
		return
	}
	if p.Guardando { // mochila cheia no meio da coleta
		vende := p.D.Instintos.MochilaCheia == "vender"
		tipo := "cofre"
		if vende {
			tipo = "mercadora"
		}
		if !m.naEstrutura(p, tipo, "") {
			return
		}
		if vende {
			var o int64
			itens := []string{}
			for k := range p.D.Mochila {
				if guardavel(k) {
					itens = append(itens, k)
				}
			}
			sortStrings(itens)
			for _, k := range itens {
				o += m.venderNpc(p, k, p.D.Mochila[k])
			}
			if o != 0 {
				m.Evento(p, "venda", fmt.Sprintf("Mochila cheia: vendeu tudo por %d de ouro.", o))
			}
		} else {
			m.guardarNoCaminho(p)
		}
		p.Guardando = false
		if m.Espaco(p) < 1 {
			fez := fmt.Sprintf(" Fez %d de %s.", e.Feito, intTexto(passo.Quantidade))
			if sobra := sobraDe(p.D.Mochila, ""); sobra != "" {
				falhar(fmt.Sprintf("o cofre lotou (%d) e a mochila está cheia: não coube %s.%s", ESPACOS_COFRE, sobra, fez))
			} else {
				falhar("a mochila está cheia de comida ou equipamento." + fez)
			}
		}
		return
	}
	if t < p.EsperaAte {
		return
	}
	alvo := ""
	if passo.Alvo != nil {
		alvo = *passo.Alvo
	}
	switch passo.Acao {
	case "coletar", "cacar":
		g := e.Plano.Guarda
		if passo.Acao == "coletar" {
			r := RECURSOS[alvo]
			if lv := m.Nivel(p, r.Pericia); lv < r.Nivel {
				falhar(fmt.Sprintf("%s exige %s nível %d; o seu é %d.", r.Nome, PERICIAS[string(r.Pericia)], r.Nivel, lv))
				return
			}
		}
		if g != nil && m.abastecer(p, e, g) {
			return
		}
		// Um passo longo gasta uma peça inteira: se a rotina prevê conserto e o ouro dá, não espera chegar a vez dele.
		def, temCriatura := CRIATURAS[alvo]
		if !(temCriatura && def.Chefe) && temAcao(e.Plano.Passos, "consertar") {
			for _, k := range p.D.Equipado {
				if p.D.Desgaste[k] >= DESGASTE_CRITICO && p.D.Ouro >= m.precoConserto(p, k) {
					if m.naEstrutura(p, "forja", "") {
						m.consertar(p, 30)
					}
					return
				}
			}
		}
		if m.Espaco(p) < 1 {
			if p.D.Instintos.MochilaCheia == "parar" {
				falhar(`mochila cheia (o instinto está em "parar").`)
				return
			}
			p.Guardando = true
			return
		}
		if !(temCriatura && def.Chefe) { // recupera o fôlego entre uma luta e outra; na próxima pancada, volta a lutar
			v := p.D.Vida / float64(m.VidaMaxima(p))
			if v < DESCANSA_ABAIXO {
				p.Descansando = true
			} else if v > 0.9 {
				p.Descansando = false
			}
			if p.Descansando && p.Agressor == nil {
				p.EsperaAte = t + 500
				return
			}
		}
		if sobra := m.montePerto(p, false, 25); sobra != nil {
			p.Foco = &Foco{Tipo: "pegar", ID: "s" + strconv.Itoa(sobra.ID)}
			return
		}
		alvoE := m.procurar(p, passo.Acao, alvo)
		if alvoE != nil {
			tipoFoco := "atacar"
			if passo.Acao == "coletar" {
				tipoFoco = "coletar"
			}
			p.Foco = &Foco{Tipo: tipoFoco, ID: alvoE.GetCorpo().ID}
			e.SemAlvoDesde = nil
		} else {
			p.EsperaAte = t + 1500 // tudo esgotado: aproxima-se da região e espera renascer
			var serve func(Ponto) bool
			if g != nil {
				serve = m.dentroDa(g.Regioes, g.AcimaDoNivel, m.Nivel(p, PericiaCombate))
			}
			lista := []Entidade{}
			if passo.Acao == "coletar" {
				for _, r := range m.porTipo[alvo] {
					if serve == nil || serve(Ponto{X: r.X, Y: r.Y}) {
						lista = append(lista, r)
					}
				}
			} else {
				for _, c := range m.Criaturas {
					if c.Tipo == alvo && (serve == nil || serve(Ponto{X: c.OrigemX, Y: c.OrigemY})) {
						lista = append(lista, c)
					}
				}
			}
			if e.SemAlvoDesde == nil {
				v := e.Ativo
				e.SemAlvoDesde = &v
			}
			if len(lista) == 0 || (g != nil && !(temCriatura && def.Chefe) && e.Ativo-*e.SemAlvoDesde > semAlvoMax) {
				e.Recolher = "nenhum alvo ao alcance por um caminho que a guarda aceite."
				p.EsperaAte = 0
				return
			}
			perto := lista[0]
			pc := perto.GetCorpo()
			for _, b := range lista[1:] {
				bc := b.GetCorpo()
				if cheb(p.X, p.Y, bc.X, bc.Y) < cheb(p.X, p.Y, pc.X, pc.Y) {
					perto = b
					pc = bc
				}
			}
			if cheb(p.X, p.Y, pc.X, pc.Y) > 8 {
				if r := m.rotaSegura(p, pc.X, pc.Y, 6, true); r != nil {
					p.Rota = r
					p.RotaPara = "espera"
				}
			}
		}
		return
	case "ir":
		var l *Lugar
		for i := range LUGARES {
			if LUGARES[i].ID == alvo {
				l = &LUGARES[i]
				break
			}
		}
		x, y := 0, 0
		if l != nil {
			x, y = l.X, l.Y
		} else if passo.X != nil && passo.Y != nil {
			x, y = *passo.X, *passo.Y
		}
		dist := 1
		if l != nil {
			dist = 3
		} else if m.Mapa.Livre(x, y) {
			dist = 0
		}
		r := m.aproximar(p, x, y, dist)
		if r == "impossivel" {
			falhar("não há caminho até lá.")
		} else if r == "chegou" {
			m.proximoPasso(p)
		}
		return
	case "fabricar":
		item := ""
		if passo.Item != nil {
			item = *passo.Item
		}
		q := 1
		if passo.Quantidade != nil {
			q = *passo.Quantidade
		}
		m.fabricar(p, item, q, falhar)
		return
	case "vender":
		if !m.naEstrutura(p, "mercadora", "") {
			return
		}
		itens := []string{}
		if passo.Item != nil {
			itens = []string{*passo.Item}
		} else {
			for k := range p.D.Mochila {
				if guardavel(k) {
					itens = append(itens, k)
				}
			}
			sortStrings(itens)
		}
		var ouro int64
		total := 0
		for _, k := range itens {
			n := p.D.Mochila[k]
			if passo.Quantidade != nil && *passo.Quantidade < n {
				n = *passo.Quantidade
			}
			if n > 0 {
				ouro += m.venderNpc(p, k, n)
				total += n
			}
		}
		if ouro != 0 {
			e.Avancou = true
			nomeV := "itens"
			if passo.Item != nil {
				nomeV = ITENS[*passo.Item].Nome
			}
			m.Evento(p, "venda", fmt.Sprintf("Vendeu %d× %s por %d de ouro.", total, nomeV, ouro))
		} else {
			m.Evento(p, "venda", "Nada para vender na mochila.")
		}
		m.proximoPasso(p)
		return
	case "comprar":
		if !m.naEstrutura(p, "mercadora", "") {
			return
		}
		item := ""
		if passo.Item != nil {
			item = *passo.Item
		}
		q := 1
		if passo.Quantidade != nil {
			q = *passo.Quantidade
		}
		n := minInt(q, m.Espaco(p))
		custo := int64(n) * int64(ITENS[item].Loja)
		if n < 1 {
			falhar("a mochila está cheia. " + textoCompra("Comprou", item, 0, q, ""))
			return
		}
		if p.D.Ouro < custo { // sem ouro para o que cabe, não leva nada
			falhar(fmt.Sprintf("custa %d de ouro e você tem %d. %s", int64(q)*int64(ITENS[item].Loja), p.D.Ouro, textoCompra("Comprou", item, 0, q, "")))
			return
		}
		if e.Origem == "agente" {
			if msg := m.AgentePodeGastar(p, custo); msg != "" {
				falhar(msg)
				return
			}
		}
		m.GastarOuro(p, custo, "mercadora")
		if e.Origem == "agente" {
			m.RegistrarGastoAgente(p, custo)
		}
		m.receberComo(p, item, n, true)
		if n < q { // os passos seguintes contam com a quantidade pedida
			falhar(textoCompra("comprou", item, n, q, "não cabe mais na mochila"))
			return
		}
		m.proximoPasso(p)
		return
	case "ampliar_mochila":
		custo := m.PrecoAlforje(p)
		if custo == nil {
			falhar("a mochila já está no tamanho máximo.")
			return
		}
		if p.D.Ouro < int64(*custo) {
			falhar(fmt.Sprintf("a próxima ampliação custa %d de ouro e você tem %d.", *custo, p.D.Ouro))
			return
		}
		if e.Origem == "agente" {
			if msg := m.AgentePodeGastar(p, int64(*custo)); msg != "" {
				falhar(msg)
				return
			}
		}
		if !m.naEstrutura(p, "mercadora", "") {
			return
		}
		c := int64(*custo)
		if e.Origem == "agente" {
			if msg := m.AgentePodeGastar(p, c); msg != "" {
				falhar(msg)
				return
			}
		}
		m.GastarOuro(p, c, "alforjes")
		if e.Origem == "agente" {
			m.RegistrarGastoAgente(p, c)
		}
		p.D.Alforjes++
		MarcarEuSujo(p, EuInv)
		e.Avancou = true
		m.Evento(p, "melhoria", fmt.Sprintf("Mochila ampliada: agora leva %d unidades.", m.Capacidade(p)))
		m.proximoPasso(p)
		return
	case "consertar":
		// no meio de uma rotina, só vale a viagem se algo estiver bem gasto
		minimo := 30.0
		if e.Plano.Repetir == 1 {
			minimo = 1.0
		}
		gasto := false
		for _, k := range p.D.Equipado {
			if p.D.Desgaste[k] >= minimo {
				gasto = true
				break
			}
		}
		if !gasto {
			m.proximoPasso(p)
			return
		}
		if !m.naEstrutura(p, "forja", "") {
			return
		}
		m.consertar(p, minimo)
		m.proximoPasso(p)
		return
	case "anunciar":
		// "até N à venda": repetir a rotina não empilha anúncios
		if e.Origem == "agente" {
			if msg := m.AgentePodeUsarMercado(p); msg != "" {
				falhar(msg)
				return
			}
		}
		if !m.naEstrutura(p, "mercado", "") {
			return
		}
		k := ""
		if passo.Item != nil {
			k = *passo.Item
		}
		q := 1
		if passo.Quantidade != nil {
			q = *passo.Quantidade
		}
		falta := q - int(m.Mercado.Aberto(p, LadoVenda, k))
		n := minInt(falta, p.D.Mochila[k]+p.D.Cofre[k])
		if n > 0 {
			r := m.Mercado.AnunciarComo(p, k, n, *passo.Preco, e.Origem == "agente")
			if r.Ok {
				m.Evento(p, "mercado", r.Valor.(Fechado).Texto)
				e.Avancou = true
			} else {
				m.Evento(p, "aviso", r.Erro)
			}
		} else if falta > 0 {
			m.Evento(p, "aviso", fmt.Sprintf("Não há %s para anunciar.", ITENS[k].Nome))
		}
		m.proximoPasso(p)
		return
	case "encomendar":
		if e.Origem == "agente" {
			if msg := m.AgentePodeUsarMercado(p); msg != "" {
				falhar(msg)
				return
			}
		}
		if !m.naEstrutura(p, "mercado", "") {
			return
		}
		k := ""
		if passo.Item != nil {
			k = *passo.Item
		}
		preco := 1
		if passo.Preco != nil {
			preco = *passo.Preco
		}
		aberto := m.Mercado.Aberto(p, LadoCompra, k)
		if e.Feito == 0 { // na chegada: completa a encomenda até N, com o ouro que houver
			e.Feito = 1
			falta := 0
			if passo.Quantidade != nil {
				falta = *passo.Quantidade - int(aberto)
			}
			ouroDisp := p.D.Ouro
			limitadoPorTeto := false
			if e.Origem == "agente" {
				if resta := m.AgenteRestaOuroHora(p); resta >= 0 && resta < ouroDisp {
					ouroDisp = resta
					limitadoPorTeto = true
				}
			}
			n := minInt(minInt(falta, int(ouroDisp/int64(preco))), minInt(m.Mercado.PodeComprar(p, k), int(m.Mercado.EspacoNoCofre(p))))
			if n > 0 {
				r := m.Mercado.EncomendarComo(p, k, n, preco, e.Origem == "agente")
				if !r.Ok {
					falhar(r.Erro)
					return
				}
				txt := r.Valor.(Fechado).Texto
				if n < falta {
					txt += fmt.Sprintf(" Pediu %d de %d: o ouro, o cofre ou o limite de compra não deu para mais.", n, falta)
				}
				m.Evento(p, "mercado", txt)
				e.Avancou = true
			} else if falta > 0 && aberto == 0 {
				if limitadoPorTeto && p.D.Ouro >= int64(preco) {
					falhar(m.AgentePodeGastar(p, int64(preco)))
				} else if p.D.Ouro < int64(preco) {
					falhar(fmt.Sprintf("uma unidade de %s a %d não cabe nos seus %d de ouro.", ITENS[k].Nome, preco, p.D.Ouro))
				} else {
					falhar(fmt.Sprintf("o cofre ou o limite de compra a cada 4 horas não permite encomendar mais %s.", ITENS[k].Nome))
				}
				return
			}
			if passo.Segundos != nil {
				pz := t + int64(*passo.Segundos)*1000
				e.Prazo = &pz
				return
			}
		} else if aberto != 0 && (e.Prazo == nil || t < *e.Prazo) {
			p.EsperaAte = t + 1000
			return
		}
		m.proximoPasso(p)
		return
	case "depositar":
		if m.naEstrutura(p, "cofre", "") {
			item := ""
			if passo.Item != nil {
				item = *passo.Item
			}
			n := math.MaxInt32
			if passo.Quantidade != nil {
				n = *passo.Quantidade
			}
			quer := aDepositar(p.D.Mochila, item, n)
			ja, pede := 0, quer
			if item != "" && passo.Quantidade != nil {
				ja, pede = minInt(n-quer, minInt(e.Guardados[item], p.D.Cofre[item])), n
			}
			foi := m.depositar(p, item, n)
			if passo.Quantidade != nil && foi < quer {
				falhar(textoDeposito("depositou", item, foi+ja, pede, aDepositar(p.D.Mochila, item, math.MaxInt32)))
				return
			}
			if passo.Quantidade != nil && foi+ja < pede { // os passos seguintes contam com a quantidade pedida
				falhar(textoSemItem("depositou", item, foi+ja, pede))
				return
			}
			// Sem quantidade, é "o que couber": segue, mas sem dizer que guardou tudo.
			if sobra := sobraDe(p.D.Mochila, item); passo.Quantidade == nil && sobra != "" {
				e.anotarPendencia(fmt.Sprintf("o cofre lotou (%d) e ficou na mochila: %s.", ESPACOS_COFRE, sobra))
				m.Evento(p, "aviso", fmt.Sprintf("Passo %d: %s", e.Indice+1, e.Pendencias[e.Indice]))
			} else {
				delete(e.Pendencias, e.Indice)
				if ja > 0 {
					tirarDe(e.Guardados, item, ja)
					m.Evento(p, "aviso", fmt.Sprintf("Depositou %d× %s, tudo o que havia na mochila; o passo pedia %d e o plano já tinha guardado %d no caminho.", foi, ITENS[item].Nome, n, ja))
				}
			}
			m.proximoPasso(p)
		}
		return
	case "retirar":
		if !m.naEstrutura(p, "cofre", "") {
			return
		}
		item := ""
		if passo.Item != nil {
			item = *passo.Item
		}
		q := 1
		if passo.Quantidade != nil {
			q = *passo.Quantidade
		}
		tem := p.D.Cofre[item]
		n := minInt(minInt(q, tem), m.Espaco(p))
		if n < 1 {
			if p.D.Cofre[item] > 0 {
				falhar("a mochila está cheia.")
			} else {
				falhar(fmt.Sprintf("não há %s no cofre.", ITENS[item].Nome))
			}
			return
		}
		antes := copiarItens(p.D.Cofre)
		m.TirarDe(p.D.Cofre, item, n)
		p.D.Mochila[item] += n
		m.anotarGuardados(p, antes)
		MarcarEuSujo(p, EuInv|EuCofre)
		if n < q { // os passos seguintes contam com a quantidade pedida
			falhar(textoRetirada("retirou", item, n, q, n == tem))
			return
		}
		m.proximoPasso(p)
		return
	case "largar":
		item := ""
		if passo.Item != nil {
			item = *passo.Item
		}
		r := m.LargarItem(p, item, passo.Quantidade)
		if r.Ok {
			m.proximoPasso(p)
		} else {
			falhar(r.Erro)
		}
		return
	case "pegar":
		s := m.montePerto(p, true, -1)
		if s == nil {
			m.proximoPasso(p)
			return
		}
		if m.Espaco(p) < 1 {
			falhar("a mochila está cheia.")
			return
		}
		p.Foco = &Foco{Tipo: "pegar", ID: "s" + strconv.Itoa(s.ID)}
		return
	case "equipar", "comer":
		item := ""
		if passo.Item != nil {
			item = *passo.Item
		}
		if passo.Acao == "comer" && t < p.ComerEm {
			return
		}
		if passo.Acao == "equipar" && p.D.Equipado[ITENS[item].Slot] == item {
			m.proximoPasso(p)
			return
		}
		var r Resultado
		if passo.Acao == "equipar" {
			r = m.Equipar(p, item)
		} else {
			r = m.Comer(p, item)
		}
		if r.Ok {
			m.proximoPasso(p)
		} else {
			falhar(r.Erro)
		}
		return
	case "entregar_contratos":
		if !m.naEstrutura(p, "quadro", alvo) {
			return
		}
		alvoQ := alvo
		if alvoQ == "" {
			alvoQ = "vila"
		}
		if m.Contratos.Entregar(p, alvoQ) > 0 {
			e.Avancou = true
			// Numa volta seguinte, "nada foi entregue" deixou de ser verdade; os contratos citados ainda podem estar abertos.
			if s, ok := e.Pendencias[e.Indice]; ok {
				e.Pendencias[e.Indice] = strings.TrimPrefix(s, nadaEntregue)
			}
		} else {
			m.Evento(p, "aviso", "Nada pronto para entregar neste quadro.")
			// Sem isto, "Plano concluído" soaria como contrato pago.
			if s := m.Contratos.emAberto(p, alvoQ); s != "" {
				e.anotarPendencia(nadaEntregue + s)
			}
		}
		m.proximoPasso(p)
		return
	case "entregar_parcial":
		x, erro := aceitoDeEntrega(p.D.Contratos, contratoDoPasso(passo))
		if erro != "" {
			falhar(erro)
			return
		}
		quadro := x.Quadro
		if quadro == "vila" {
			quadro = ""
		}
		if !m.naEstrutura(p, "quadro", quadro) {
			return
		}
		nomeItem, id, total := ITENS[x.Alvo].Nome, x.ID, x.Quantidade
		levou, completo, _ := m.Contratos.EntregarParcial(p, id)
		if levou > 0 || completo {
			e.Avancou = true
		}
		if completo {
			delete(e.Pendencias, e.Indice)
		} else {
			if levou > 0 {
				m.Evento(p, "pedido", fmt.Sprintf("Entrega parcial: %d× %s. Contrato #%d com %d de %d; o pagamento sai ao completar.", levou, nomeItem, id, x.Entregue, total))
			} else {
				m.Evento(p, "aviso", fmt.Sprintf("Você não tem %s para o contrato #%d: ele segue com %d de %d.", nomeItem, id, x.Entregue, total))
			}
			e.anotarPendencia(parcialEmAberto(*x) + ".")
		}
		m.proximoPasso(p)
		return
	case "seguir":
		g := m.Grupos.De(p)
		if g == nil {
			falhar("você não está em um grupo.")
			return
		}
		var mbr *Membro
		if passo.Alvo != nil {
			for i := range g.Membros {
				if strings.ToLower(g.Membros[i].Nome) == strings.ToLower(strings.TrimSpace(*passo.Alvo)) {
					mbr = &g.Membros[i]
					break
				}
			}
		} else {
			for i := range g.Membros {
				if g.Membros[i].ID == g.Lider {
					mbr = &g.Membros[i]
					break
				}
			}
		}
		if mbr == nil {
			nomes := make([]string, 0, len(g.Membros))
			for _, q := range g.Membros {
				nomes = append(nomes, q.Nome)
			}
			quem := ""
			if passo.Alvo != nil {
				quem = *passo.Alvo
			}
			falhar(fmt.Sprintf("%s não está no seu grupo (%s).", quem, strings.Join(nomes, ", ")))
			return
		}
		if mbr.ID == p.D.ID {
			falhar(`quem lidera é você; diga em "alvo" quem seguir.`)
			return
		}
		l := m.Jogadores[mbr.ID]
		if l == nil {
			falhar(mbr.Nome + " saiu do vale.")
			return
		}
		if passo.Segundos != nil {
			if e.Prazo == nil {
				pz := t + int64(*passo.Segundos)*1000
				e.Prazo = &pz
			}
			if t >= *e.Prazo {
				m.proximoPasso(p)
				return
			}
		}
		if l.SalaID != p.SalaID {
			p.Rota = nil
			p.RotaPara = ""
			p.EsperaAte = t + 400
			return
		}
		if luta := m.lutaDoGrupo(p, l, g); luta != nil {
			p.Foco = &Foco{Tipo: "atacar", ID: luta.ID}
			return
		}
		if l.RenasceEm != 0 || cheb(p.X, p.Y, l.X, l.Y) <= 2 {
			p.EsperaAte = t + 150
			return
		}
		r := m.Mapa.Caminho(p.X, p.Y, l.X, l.Y, 2)
		if r == nil {
			p.EsperaAte = t + 1000
			return
		}
		// Quem é seguido se mexe: anda um trecho curto e recalcula.
		corte := 3
		if len(r) > 14 {
			corte = 8
		}
		if len(r) < corte {
			corte = len(r)
		}
		p.Rota = r[:corte]
		p.RotaPara = "seguir"
		if len(p.Rota) > 0 {
			m.seguirRota(p)
		}
		return
	case "reunir_grupo":
		g := m.Grupos.De(p)
		if g == nil {
			falhar("você não está em um grupo.")
			return
		}
		outros := []*Jogador{}
		for _, q := range m.Grupos.Presentes(g) {
			if q != p {
				outros = append(outros, q)
			}
		}
		if len(outros) == 0 {
			falhar("ninguém mais do grupo está no vale.")
			return
		}
		faltam := []*Jogador{}
		for _, q := range outros {
			if q.SalaID != p.SalaID || q.RenasceEm != 0 || cheb(p.X, p.Y, q.X, q.Y) > 6 {
				faltam = append(faltam, q)
			}
		}
		if e.Prazo == nil {
			seg := 0
			if passo.Segundos != nil {
				seg = *passo.Segundos
			}
			pz := t + int64(seg)*1000
			e.Prazo = &pz
		}
		if len(faltam) == 0 {
			m.Evento(p, "grupo", "Grupo reunido.")
			m.proximoPasso(p)
		} else if t >= *e.Prazo {
			nomes := make([]string, 0, len(faltam))
			for _, q := range faltam {
				nomes = append(nomes, q.D.Nome)
			}
			falhar(fmt.Sprintf("o grupo não se reuniu a tempo; faltou %s.", strings.Join(nomes, ", ")))
		} else {
			p.EsperaAte = t + 400
		}
		return
	case "desafio":
		m.passoDesafio(p, e, falhar)
		return
	case "masmorra":
		m.passoMasmorra(p, e, falhar)
		return
	case "evento":
		m.passoEvento(p, e, falhar)
		return
	case "trocar":
		if m.Eventos == nil {
			falhar("os eventos estão desligados neste servidor.")
			return
		}
		if !m.naEstrutura(p, "mercadora", "") {
			return
		}
		tid := alvoTexto(passo)
		var custoTroca int64
		if tr, ok := TROCAS[tid]; ok {
			custoTroca = tr.Ouro
		}
		if e.Origem == "agente" && custoTroca > 0 {
			if msg := m.AgentePodeGastar(p, custoTroca); msg != "" {
				falhar(msg)
				return
			}
		}
		r := m.Premios.Trocar(p, tid)
		if !r.Ok {
			falhar(r.Erro)
			return
		}
		if e.Origem == "agente" && custoTroca > 0 {
			m.RegistrarGastoAgente(p, custoTroca)
		}
		e.Avancou = true
		if txt, ok := r.Valor.(string); ok {
			m.Evento(p, "premio", txt)
		}
		m.proximoPasso(p)
		return
	case "esperar":
		if e.Feito != 0 {
			m.proximoPasso(p)
		} else {
			e.Feito = 1
			seg := 0
			if passo.Segundos != nil {
				seg = *passo.Segundos
			}
			p.EsperaAte = t + int64(seg)*1000
		}
		return
	}
}

func (m *Mundo) passoEvento(p *Jogador, e *EstadoPlano, falhar func(string)) {
	ev := m.Eventos
	t := m.Agora
	passo := e.Plano.Passos[e.Indice]
	mod, ok := MODELOS[ModeloId(alvoTexto(passo))]
	if ev == nil || !ok {
		falhar("os eventos estão desligados neste servidor.")
		return
	}
	o := ev.Atual(mod.ID)
	if e.Ocorrencia != "" && (o == nil || o.ID != e.Ocorrencia) {
		if ev.Contou(e.Ocorrencia, p.D.ID) {
			e.Avancou = true
		}
		m.proximoPasso(p)
		return
	}
	if o == nil || o.Estado == EstadoEventoAgendada {
		if e.Prazo == nil {
			seg := 1200
			if passo.Segundos != nil {
				seg = *passo.Segundos
			}
			pz := t + int64(seg)*1000
			e.Prazo = &pz
		}
		if t >= *e.Prazo {
			m.Evento(p, "aviso", mod.Nome+" não abriu a tempo.")
			m.proximoPasso(p)
			return
		}
		p.EsperaAte = t + 1000
		return
	}
	if e.Ocorrencia == "" {
		r := ev.Inscrever(p, o.ID)
		if !r.Ok {
			if m.Nivel(p, PericiaCombate) < mod.Minimo {
				falhar(r.Erro)
			} else {
				m.Evento(p, "aviso", r.Erro)
				m.proximoPasso(p)
			}
			return
		}
		e.Ocorrencia = o.ID
		e.Prazo = nil
	}
	if !ev.Inscrito(o.ID, p.D.ID) {
		m.proximoPasso(p)
		return
	}
	v := p.D.Vida / float64(m.VidaMaxima(p))
	if o.Estado != EstadoEventoAtiva && v < 0.9 && p.Agressor == nil {
		p.EsperaAte = t + 500
		return
	}
	if alvo := ev.AlvoPara(p, o.ID); alvo != nil {
		p.Foco = &Foco{Tipo: "atacar", ID: alvo.ID}
		return
	}
	ox, oy, dist := ev.PostoPara(p, o.ID)
	r := m.aproximar(p, ox, oy, dist)
	if r == "impossivel" {
		falhar("não há caminho até lá.")
	} else if r == "chegou" {
		p.EsperaAte = t + 300
	}
}

func temAcao(passos []Passo, acao string) bool {
	for _, p := range passos {
		if p.Acao == acao {
			return true
		}
	}
	return false
}

func (m *Mundo) abastecer(p *Jogador, e *EstadoPlano, g *Guarda) bool {
	if g.ComidaMinima == 0 {
		return false
	}
	come := func(mp map[string]int) []string {
		out := []string{}
		for k := range mp {
			if ITENS[k].Cura > 0 {
				out = append(out, k)
			}
		}
		return out
	}
	tem := func() int {
		s := 0
		for _, k := range come(p.D.Mochila) {
			s += p.D.Mochila[k]
		}
		return s
	}
	if tem() >= g.ComidaMinima && (!e.Abastecendo || tem() >= g.ComidaAlvo) {
		e.Abastecendo = false
		e.SemComida = false
		return false
	}
	if e.SemComida {
		return false
	}
	e.Abastecendo = true
	cheia := p.D.Instintos.MochilaCheia
	falta := g.ComidaAlvo - tem()
	if m.Espaco(p) < 1 && cheia != "parar" {
		p.Guardando = true
		return true
	}
	noCofre := come(p.D.Cofre)
	if len(noCofre) > 0 && m.Espaco(p) >= 1 {
		if !m.naEstrutura(p, "cofre", "") {
			return true
		}
		if cheia == "depositar" && m.Espaco(p) < falta {
			m.guardarNoCaminho(p)
		}
		sort.SliceStable(noCofre, func(i, j int) bool {
			return ITENS[noCofre[i]].Preco < ITENS[noCofre[j]].Preco
		})
		antes := tem()
		for _, k := range noCofre {
			n := minInt(minInt(g.ComidaAlvo-tem(), p.D.Cofre[k]), m.Espaco(p))
			if n < 1 {
				break
			}
			m.TirarDe(p.D.Cofre, k, n)
			p.D.Mochila[k] += n
		}
		if tem() > antes {
			MarcarEuSujo(p, EuInv|EuCofre)
			m.Evento(p, "reabastecer", fmt.Sprintf("Reabasteceu no cofre: %d comida(s).", tem()-antes))
		}
		if tem() >= g.ComidaAlvo {
			return true
		}
	}
	preco := ITENS["pao"].Loja
	verba64 := min64(int64(g.OrcamentoComida-e.GastoComida), p.D.Ouro)
	if e.Origem == "agente" {
		if resta := m.AgenteRestaOuroHora(p); resta >= 0 && resta < verba64 {
			verba64 = resta
		}
	}
	verba := int(verba64)
	podeComprar := 0
	if preco > 0 && verba > 0 {
		podeComprar = minInt(minInt(g.ComidaAlvo-tem(), verba/preco), m.Espaco(p))
	}
	if podeComprar >= 1 {
		if !m.naEstrutura(p, "mercadora", "") {
			return true
		}
		if cheia == "vender" && m.Espaco(p) < g.ComidaAlvo-tem() {
			var o int64
			for _, k := range chavesOrdenadas(p.D.Mochila) {
				if Guardavel(k) {
					o += m.venderNpc(p, k, p.D.Mochila[k])
				}
			}
			if o != 0 {
				m.Evento(p, "venda", fmt.Sprintf("Abriu espaço para a comida: vendeu tudo por %d de ouro.", o))
			}
		}
		verba64 = min64(int64(g.OrcamentoComida-e.GastoComida), p.D.Ouro)
		if e.Origem == "agente" {
			if resta := m.AgenteRestaOuroHora(p); resta >= 0 && resta < verba64 {
				verba64 = resta
			}
		}
		verba = int(verba64)
		n := minInt(minInt(g.ComidaAlvo-tem(), verba/preco), m.Espaco(p))
		if n >= 1 {
			custo := int64(n * preco)
			m.GastarOuro(p, custo, "mercadora")
			if e.Origem == "agente" {
				m.RegistrarGastoAgente(p, custo)
			}
			e.GastoComida += int(custo)
			m.receberComo(p, "pao", n, true)
			m.Evento(p, "reabastecer", fmt.Sprintf("Comprou %d× %s por %d de ouro (%d de %d do orçamento de comida).", n, ITENS["pao"].Nome, custo, e.GastoComida, g.OrcamentoComida))
		}
	}
	e.Abastecendo = false
	if tem() >= g.ComidaMinima {
		return true
	}
	porque := fmt.Sprintf("só %d comida(s) na mochila, nada no cofre e o orçamento de comida (%d de %d) ou o ouro (%d) não dá para mais.", tem(), e.GastoComida, g.OrcamentoComida, p.D.Ouro)
	if g.SemComida == "continuar" {
		e.SemComida = true
		m.Evento(p, "aviso", "Seguindo sem reabastecer: "+porque)
	} else {
		e.Recolher = porque
	}
	return true
}

func (m *Mundo) fabricar(p *Jogador, item string, quantidade int, falhar func(string)) {
	e := p.D.Plano
	r := RECEITAS[item]
	ing := r.Ingredientes
	if m.Nivel(p, PericiaOficio) < r.Nivel {
		falhar(fmt.Sprintf("%s exige Ofício nível %d; o seu é %d.", ITENS[item].Nome, r.Nivel, m.Nivel(p, PericiaOficio)))
		return
	}
	if p.D.Ouro < int64(r.Ouro) {
		falhar(fmt.Sprintf("a oficina cobra %d de ouro por %s e você tem %d.", r.Ouro, ITENS[item].Nome, p.D.Ouro))
		return
	}
	if e != nil && e.Origem == "agente" && r.Ouro > 0 {
		if msg := m.AgentePodeGastar(p, int64(r.Ouro)); msg != "" {
			falhar(msg)
			return
		}
	}
	temIng := func() bool {
		for k, n := range ing {
			if p.D.Mochila[k] < n {
				return false
			}
		}
		return true
	}
	if p.Progresso != nil {
		if m.Agora < p.Progresso.Fim {
			return
		}
		p.Progresso = nil
		p.Mudou |= MudAcao
		MarcarEuSujo(p, EuProgresso)
		m.mudou(p)
		if temIng() {
			for k, n := range ing {
				m.TirarDe(p.D.Mochila, k, n)
				m.naSessao(p, func(s *Sessao) { mais(&s.Usados, k, n) })
			}
			MarcarEuSujo(p, EuInv)
			m.Primeiro(p, "fabricar")
			if r.Ouro != 0 {
				m.GastarOuro(p, int64(r.Ouro), "oficina")
				if e != nil && e.Origem == "agente" {
					m.RegistrarGastoAgente(p, int64(r.Ouro))
				}
			}
			m.receber(p, item, 1)
			m.GanharXp(p, PericiaOficio, m.parcial(float64(r.XP), m.rendimento(p).XP)) // a peça sai inteira: o material já foi gasto
			m.efeito(p.X, p.Y, map[string]any{"k": "item", "i": p.ID, "t": item, "q": 1})
			m.Contratos.Registrar(p, "fabricar", item)
			if m.Feitos != nil {
				m.Feitos.Fabricou(p, item)
			}
			if e != nil {
				m.contarFeito(e)
				if e.Feito >= quantidade {
					m.Evento(p, "oficio", fmt.Sprintf("Fabricou %d× %s.", quantidade, ITENS[item].Nome))
					m.proximoPasso(p)
				}
			}
		}
		return
	}
	if temIng() {
		if !m.naEstrutura(p, string(r.Estacao), "") {
			return
		}
		p.Progresso = &Progresso{Tipo: "fabricar", Item: item, Fim: m.Agora + int64(r.Tempo), Dur: r.Tempo}
		p.Mudou |= MudAcao
		MarcarEuSujo(p, EuProgresso)
		m.mudou(p)
		return
	}
	// Faltou material na mochila: busca no cofre, tantos conjuntos quanto couberem.
	chaves := make([]string, 0, len(ing))
	for k := range ing {
		chaves = append(chaves, k)
	}
	sortStrings(chaves)
	falta := []string{}
	for _, k := range chaves {
		if p.D.Mochila[k]+p.D.Cofre[k] < ing[k] {
			falta = append(falta, fmt.Sprintf("%s %d/%d", ITENS[k].Nome, p.D.Mochila[k]+p.D.Cofre[k], ing[k]))
		}
	}
	if len(falta) > 0 {
		extra := ""
		if e != nil && e.Feito != 0 {
			extra = fmt.Sprintf(" Fez %d de %d.", e.Feito, quantidade)
		}
		falhar(fmt.Sprintf("faltam materiais para %s (%s).%s", ITENS[item].Nome, strings.Join(falta, ", "), extra))
		return
	}
	if !m.naEstrutura(p, "cofre", "") {
		return
	}
	feito := 0
	if e != nil {
		feito = e.Feito
	}
	antes := copiarItens(p.D.Cofre)
	coube := buscarMateriais(p.D.Mochila, p.D.Cofre, m.Capacidade(p), ing, quantidade-feito)
	m.anotarGuardados(p, antes)
	MarcarEuSujo(p, EuInv|EuCofre)
	if !coube {
		falhar(fmt.Sprintf("não há espaço na mochila para os materiais. Fez %d de %d.", feito, quantidade))
	}
}

// lutaDoGrupo: criatura que o seguido ataca ou que ameaça alguém do grupo ali perto (na mesma sala).
func (m *Mundo) lutaDoGrupo(p *Jogador, l *Jogador, g *Grupo) *CriaturaViva {
	if l.SalaID != p.SalaID {
		return nil
	}
	vale := func(c *CriaturaViva) *CriaturaViva {
		if c == nil || c.SalaID != p.SalaID || c.RenasceEm != 0 || c.Voltando || !m.podeGolpear(c, p) || cheb(p.X, p.Y, c.X, c.Y) > 12 || p.Evitar[c.ID] >= m.Agora {
			return nil
		}
		return c
	}
	var doFoco *CriaturaViva
	if l.Foco != nil && l.Foco.Tipo == "atacar" {
		if c, ok := m.Entidades[l.Foco.ID].(*CriaturaViva); ok {
			doFoco = vale(c)
		}
	}
	if doFoco != nil && cheb(l.X, l.Y, doFoco.X, doFoco.Y) <= 6 {
		return doFoco
	}
	candidatos := append([]*Jogador{l}, m.Grupos.PertoNaSala(g, Ponto{X: p.X, Y: p.Y}, p.SalaID, 10)...)
	for _, q := range candidatos {
		if c := vale(q.Agressor); c != nil && cheb(q.X, q.Y, c.X, c.Y) <= 3 {
			return c
		}
	}
	return nil
}

// procurar: alvo mais próximo que ninguém está usando, com caminho até ele.
func (m *Mundo) procurar(p *Jogador, acao, tipo string) Entidade {
	ocupados := map[string]int{}
	for _, q := range m.Jogadores {
		if q != p && q.Foco != nil {
			ocupados[q.Foco.ID]++
		}
	}
	chefe := acao == "cacar" && CRIATURAS[tipo].Chefe
	lista := []Entidade{}
	if acao == "coletar" {
		for _, r := range m.porTipo[tipo] {
			if r.Cargas > 0 {
				lista = append(lista, r)
			}
		}
	} else {
		for _, c := range m.Criaturas {
			if c.Tipo == tipo && c.RenasceEm == 0 && !c.Voltando {
				lista = append(lista, c)
			}
		}
	}
	var serve func(Ponto) bool
	if g := m.guardaAtiva(p); g != nil {
		serve = m.dentroDa(g.Regioes, g.AcimaDoNivel, m.Nivel(p, PericiaCombate))
	}
	type cand struct {
		e  Entidade
		d  int
		or int
	}
	ord := []cand{}
	for i, e := range lista {
		ec := e.GetCorpo()
		pt := Ponto{X: ec.X, Y: ec.Y}
		if cv, ok := e.(*CriaturaViva); ok {
			pt = Ponto{X: cv.OrigemX, Y: cv.OrigemY}
		}
		if (serve != nil && !serve(pt)) || p.Evitar[ec.ID] >= m.Agora {
			continue
		}
		d := cheb(p.X, p.Y, ec.X, ec.Y)
		if !chefe {
			d += ocupados[ec.ID] * 10
		}
		ord = append(ord, cand{e: e, d: d, or: i})
	}
	sort.SliceStable(ord, func(a, b int) bool { return ord[a].d < ord[b].d })
	if len(ord) > 4 {
		ord = ord[:4]
	}
	for _, c := range ord {
		ec := c.e.GetCorpo()
		rota := m.rotaSegura(p, ec.X, ec.Y, 1, true)
		if rota != nil {
			p.Rota = rota
			p.RotaPara = fmt.Sprintf("%d,%d,1", ec.X, ec.Y)
			return c.e
		}
		p.Evitar[ec.ID] = m.Agora + 60_000
	}
	return nil
}

// ===== utilidades ========================================================

func deref64(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}

func sortIDs(a []int64) {
	sort.Slice(a, func(i, j int) bool { return a[i] < a[j] })
}

func sortStrings(a []string) {
	sort.Strings(a)
}

func sinal(n int) int {
	if n > 0 {
		return 1
	}
	if n < 0 {
		return -1
	}
	return 0
}
