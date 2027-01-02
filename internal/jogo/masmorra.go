// Masmorras: as entradas no vale, uma sala para cada grupo, os companheiros que completam o time e os prêmios.
// As salas de cada masmorra ficam no mesmo canto do mapa, cavado uma vez só. Quem está em salas diferentes não se vê nem se
// atinge: é o campo SalaID de cada corpo que separa uma da outra. As lutas estão em covil.go, cofre.go e mina.go.

package jogo

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"sort"
	"strings"
)

const (
	MASMORRA_COVIL = "covil_raizes" // os mesmos nomes que as conquistas usam
	MASMORRA_COFRE = "cofre_cinzas"
	MASMORRA_MINA  = "mina_congelada"

	COVIL_NIVEL     = 16
	COVIL_TIME      = 3   // tamanho do time quando ninguém escolhe outro
	COVIL_COM_GENTE = 0.1 // experiência a mais por outra pessoa no time; companheiros não contam

	// PREMIOS_DE_MASMORRA é quantas vitórias por dia pagam prêmio, somando todas as masmorras.
	PREMIOS_DE_MASMORRA = 2

	pertoDaEntrada  = 4
	calmaParaEntrar = int64(5000) // tempo sem lutar, para a masmorra não servir de fuga
)

// ModeloMasmorra é o que muda de uma masmorra para outra.
type ModeloMasmorra struct {
	ID, Nome     string
	Artigo       string // "o" ou "a"
	Onde         string // para quem ainda não chegou lá
	Tipo         string // desenho da entrada
	Boca         Ponto  // a entrada; para-se uma casa abaixo dela
	Chefe        string
	Chao         uint8
	Fases        []FaseModelo
	Dificuldades []DificuldadeCovil
	luta         func(*Covil) lutaPropria // nil é a da Escora Viva
}

// MASMORRAS, na ordem em que a tela mostra.
var MASMORRAS = []*ModeloMasmorra{
	{ID: MASMORRA_COVIL, Nome: "Covil das Raízes", Artigo: "o", Onde: "ao sul da Grota da Bruma", Tipo: "covil", Boca: Ponto{X: 22, Y: 104},
		Chefe: ESCORA, Chao: T.Terra, Fases: FASES_COVIL, Dificuldades: DIFICULDADES_COVIL},
	{ID: MASMORRA_COFRE, Nome: "Cofre das Cinzas", Artigo: "o", Onde: "no muro a noroeste das Ruínas de Cinza", Tipo: "cofre_cinzas", Boca: Ponto{X: 127, Y: 119},
		Chefe: CONTADORA, Chao: T.Ruina, Fases: FASES_COFRE, Dificuldades: DIFICULDADES_COFRE, luta: novaLutaCofre},
	{ID: MASMORRA_MINA, Nome: "Mina Congelada", Artigo: "a", Onde: "no paredão a oeste das Minas Altas", Tipo: "mina_congelada", Boca: Ponto{X: 90, Y: 28},
		Chefe: LANTERNEIRA, Chao: T.Neve, Fases: FASES_MINA, Dificuldades: DIFICULDADES_MINA, luta: novaLutaMina},
}

// masmorraDe acha o modelo pelo nome, ou nil.
func masmorraDe(id string) *ModeloMasmorra {
	for _, q := range MASMORRAS {
		if q.ID == id {
			return q
		}
	}
	return nil
}

// DificuldadeCovil são os números de uma dificuldade. Os golpes são os mesmos em todas; mudam a força, o ritmo e o prêmio.
type DificuldadeCovil struct {
	ID, Nome string
	Nivel    int                   // combate que exige de cada pessoa
	Chefe    int                   // nível que a tela mostra na chefe
	Material string                // de que são as peças, para a tela
	sufixo   string                // o mesmo, nos nomes dos itens
	XP         float64               // experiência da vitória
	ChancePeca float64               // se > 0, chance de sortear peça de equipamento (senão entrega Ouro + Recursos)
	Ouro       int64                 // ouro da vitória, no lugar da peça (ou alternativo quando ChancePeca > 0)
	Recursos   []QuantiaDeItem       // recursos da vitória, no lugar da peça (ou alternativo quando ChancePeca > 0)
	Vida     float64               // quanto multiplica a vida da chefe e dos casulos
	Ataque   [COVIL_MAXIMO]float64 // ataque da chefe por tamanho do time
	Ritmo    float64               // quanto encurta a espera entre raízes e entre casulos
	Raizes   int                   // raízes a mais por vez; no Cofre, moedas; na Mina, vezes que o gelo racha
}

// QuantiaDeItem é um item e quantos dele.
type QuantiaDeItem struct {
	Item string
	N    int
}

// recursos descreve o prêmio em recursos, ou "" se ele é outro.
func (d *DificuldadeCovil) recursos() string {
	partes := []string{}
	for _, q := range d.Recursos {
		partes = append(partes, fmt.Sprintf("%d× %s", q.N, ITENS[q.Item].Nome))
	}
	return strings.Join(partes, ", ")
}

// DIFICULDADES_COVIL, da mais fácil à mais difícil. Medidas com TestMasmorraMedicao: com ataque muito maior, um golpe
// em cheio derruba quem tem o nível mínimo, e o time cai em cadeia.
var DIFICULDADES_COVIL = []DificuldadeCovil{
	{ID: "normal", Nome: "Normal", Nivel: COVIL_NIVEL, Chefe: 20, Material: "ferro", sufixo: "ferro", XP: 3000,
		Vida: 1, Ataque: [COVIL_MAXIMO]float64{35, 48, 60, 60, 60}, Ritmo: 1},
	{ID: "dificil", Nome: "Difícil", Nivel: 24, Chefe: 28, Material: "prata-lua", sufixo: "lua", XP: 6000,
		Vida: 1.7, Ataque: [COVIL_MAXIMO]float64{65, 88, 108, 108, 108}, Ritmo: 0.85, Raizes: 1},
	{ID: "pesadelo", Nome: "Pesadelo", Nivel: 34, Chefe: 38, Material: "estelita", sufixo: "estelar", XP: 12000,
		ChancePeca: 0.5, Ouro: 1000, Recursos: []QuantiaDeItem{{"barra_estelar", 4}},
		Vida: 2.5, Ataque: [COVIL_MAXIMO]float64{112, 152, 188, 188, 188}, Ritmo: 0.7, Raizes: 1},
}

// DIFICULDADES_COFRE pagam em ouro, perto do que 10 minutos de caça rendem no nível que cada uma exige.
var DIFICULDADES_COFRE = []DificuldadeCovil{
	{ID: "normal", Nome: "Normal", Nivel: COVIL_NIVEL, Chefe: 20, Material: "ouro", XP: 3000, Ouro: 600,
		Vida: 1, Ataque: [COVIL_MAXIMO]float64{38, 46, 48, 48, 48}, Ritmo: 1},
	{ID: "dificil", Nome: "Difícil", Nivel: 24, Chefe: 28, Material: "ouro", XP: 6000, Ouro: 1200,
		Vida: 1.5, Ataque: [COVIL_MAXIMO]float64{72, 78, 82, 74, 72}, Ritmo: 0.85, Raizes: 1},
	{ID: "pesadelo", Nome: "Pesadelo", Nivel: 34, Chefe: 38, Material: "ouro", XP: 12000, Ouro: 2400,
		Vida: 2.1, Ataque: [COVIL_MAXIMO]float64{142, 142, 138, 122, 118}, Ritmo: 0.7, Raizes: 1},
}

// DIFICULDADES_MINA pagam em recursos: os que as peças do nível seguinte pedem e que mais demoram a juntar. Na loja
// valem menos que o ouro do Cofre; quem ganha é quem forja.
var DIFICULDADES_MINA = []DificuldadeCovil{
	{ID: "normal", Nome: "Normal", Nivel: COVIL_NIVEL, Chefe: 20, Material: "recursos", XP: 3000,
		Recursos: []QuantiaDeItem{{"barra_aco", 6}, {"minerio_lua", 10}, {"nucleo", 3}},
		Vida:     1.05, Ataque: [COVIL_MAXIMO]float64{34, 49, 53, 54, 55}, Ritmo: 1},
	{ID: "dificil", Nome: "Difícil", Nivel: 24, Chefe: 28, Material: "recursos", XP: 6000,
		Recursos: []QuantiaDeItem{{"barra_lua", 10}, {"madeira_brasa", 10}, {"nucleo", 6}, {"minerio_estelar", 4}},
		Vida:     1.6, Ataque: [COVIL_MAXIMO]float64{72, 94, 102, 102, 104}, Ritmo: 0.85, Raizes: 1},
	{ID: "pesadelo", Nome: "Pesadelo", Nivel: 34, Chefe: 38, Material: "recursos", XP: 12000,
		Recursos: []QuantiaDeItem{{"barra_estelar", 8}, {"madeira_cedro", 10}, {"nucleo_gelo", 4}, {"pele_branca", 4}, {"carapaca", 4}},
		Vida:     2.4, Ataque: [COVIL_MAXIMO]float64{138, 176, 184, 184, 182}, Ritmo: 0.7, Raizes: 1},
}

// PREMIO_COVIL são os tipos de peça que a vitória sorteia, no material da dificuldade. O peso é a chance relativa.
var PREMIO_COVIL = []struct {
	Peca string
	Peso float64
}{
	{"espada", 3}, {"cota", 3}, {"machado", 1}, {"picareta", 1}, {"vara", 1}, {"foice", 1},
}

// Masmorra guarda as salas abertas.
type Masmorra struct {
	mundo  *Mundo
	Teste  bool // empresta nível e equipamento a quem entra; só no computador de quem testa
	Portas []*portaMasmorra
	Salas  map[uint32]*Covil

	proxima    uint32
	proxBot    int64
	hoje       map[int64]premiosDoDia
	encerradas map[uint32]EstadoCovil
	encOrdem   []uint32
	aGravar    []*fimDeSala
	gravaEm    int64
}

type premiosDoDia struct {
	dia int64
	n   int
}

type fimDeSala struct {
	gravar func() error
	depois func()
	contas []int64
}

func ehBot(id int64) bool { return id < 0 }

// portaMasmorra é uma masmorra neste mapa: por onde se entra e onde ficam as salas dela.
type portaMasmorra struct {
	modelo  *ModeloMasmorra
	Sala    struct{ X, Y, L, A int }
	Entrada Ponto
}

func (po *portaMasmorra) naSala(x, y int) bool {
	s := po.Sala
	return x >= s.X && x < s.X+s.L && y >= s.Y && y < s.Y+s.A
}

// abrirMasmorras põe as entradas no vale e cava as salas.
func (m *Mapa) abrirMasmorras() []*portaMasmorra {
	portas := []*portaMasmorra{}
	for _, q := range MASMORRAS {
		po := &portaMasmorra{modelo: q, Entrada: Ponto{X: q.Boca.X, Y: q.Boca.Y + 1}}
		po.Sala.L, po.Sala.A = SALA_LARGURA, SALA_ALTURA
		po.Sala.X, po.Sala.Y = m.abrirSala(q.Chao, portas)
		portas = append(portas, po)
	}
	for _, q := range MASMORRAS {
		m.Estruturas = append(m.Estruturas, Estrutura{ID: "e_" + q.Tipo, Tipo: q.Tipo, Nome: q.Nome, Papel: "Masmorra", X: q.Boca.X, Y: q.Boca.Y})
		m.Bloqueado[m.I(q.Boca.X, q.Boca.Y)] = 1
	}
	return portas
}

// NewMasmorra monta as salas nas portas que abrirMasmorras deixou no mapa.
func NewMasmorra(m *Mundo, portas []*portaMasmorra, teste bool) *Masmorra {
	return &Masmorra{
		mundo: m, Teste: teste, Portas: portas, Salas: map[uint32]*Covil{},
		hoje: map[int64]premiosDoDia{}, encerradas: map[uint32]EstadoCovil{},
	}
}

func (mm *Masmorra) registrarEncerrada(id uint32, como EstadoCovil) {
	if mm.encerradas == nil {
		mm.encerradas = map[uint32]EstadoCovil{}
	}
	if _, ja := mm.encerradas[id]; !ja {
		mm.encOrdem = append(mm.encOrdem, id)
	}
	mm.encerradas[id] = como
	for len(mm.encOrdem) > 64 {
		velha := mm.encOrdem[0]
		mm.encOrdem = mm.encOrdem[1:]
		delete(mm.encerradas, velha)
	}
}

func (mm *Masmorra) portaPorID(id string) *portaMasmorra {
	if mm == nil {
		return nil
	}
	for _, po := range mm.Portas {
		if po.modelo.ID == id {
			return po
		}
	}
	return nil
}

// noPasso diz se o jogador está executando agora o passo de plano "masmorra" para este modelo.
func (mm *Masmorra) noPasso(p *Jogador, modeloID string) bool {
	e := p.D.Plano
	if e == nil || e.Situacao != "rodando" || e.Indice >= len(e.Plano.Passos) {
		return false
	}
	s := e.Plano.Passos[e.Indice]
	return s.Acao == "masmorra" && alvoTexto(s) == modeloID
}

// Saida é a entrada da masmorra em cujas salas a casa fica, ou nil se ela é do vale.
func (mm *Masmorra) Saida(x, y int) *Ponto {
	if mm != nil {
		for _, po := range mm.Portas {
			if po.naSala(x, y) {
				return &po.Entrada
			}
		}
	}
	return nil
}

// salaDe devolve a sala em que o jogador está, ou nil.
func (m *Mundo) salaDe(p *Jogador) *Covil {
	if m.Masmorra == nil || p.SalaID == SalaMundo {
		return nil
	}
	return m.Masmorra.Salas[p.SalaID]
}

// SalaDe é a versão de salaDe para o transporte. Chamar com m.mu tomado.
func (m *Mundo) SalaDe(p *Jogador) *Covil { return m.salaDe(p) }

// portaDe é a masmorra diante de cuja entrada o jogador está. No servidor de teste, de longe, vale a primeira.
func (mm *Masmorra) portaDe(p *Jogador) *portaMasmorra {
	if mm == nil || p.SalaID != SalaMundo {
		return nil
	}
	for _, po := range mm.Portas {
		if cheb(p.X, p.Y, po.Entrada.X, po.Entrada.Y) <= pertoDaEntrada {
			return po
		}
	}
	if mm.Teste {
		return mm.Portas[0]
	}
	return nil
}

// naPorta: diante da entrada nenhuma criatura começa briga, para o grupo se juntar em paz.
func (mm *Masmorra) naPorta(p *Jogador) bool {
	po := mm.portaDe(p)
	return po != nil && cheb(p.X, p.Y, po.Entrada.X, po.Entrada.Y) <= pertoDaEntrada
}

func (mm *Masmorra) grupoDe(p *Jogador) int64 {
	if g := mm.mundo.Grupos.De(p); g != nil {
		return g.ID
	}
	return 0
}

// doGrupo é a sala que o grupo do jogador abriu nesta masmorra, se há alguma.
func (mm *Masmorra) doGrupo(p *Jogador, po *portaMasmorra) *Covil {
	g := mm.grupoDe(p)
	if g == 0 {
		return nil
	}
	ids := make([]uint32, 0, len(mm.Salas))
	for id := range mm.Salas {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		if cv := mm.Salas[id]; cv.grupo == g && cv.porta == po && (cv.Estado == CovilEspera || cv.Estado == CovilLuta) {
			return cv
		}
	}
	return nil
}

// Entrar leva o jogador à sala do grupo dele ou abre uma nova, na masmorra da entrada em que ele está. No servidor
// de teste dá para dizer qual.
func (mm *Masmorra) Entrar(p *Jogador, qual ...string) Resultado {
	m, po := mm.mundo, mm.portaDe(p)
	if mm.Teste && po != nil && len(qual) > 0 {
		for _, q := range mm.Portas {
			if q.modelo.ID == qual[0] {
				po = q
			}
		}
	}
	switch {
	case m.Moradores[p.D.ID]:
		return Falha("Moradores não entram em masmorras.")
	case p.RenasceEm != 0:
		return Falha("Espere voltar à vila.")
	case p.SalaID != SalaMundo:
		return Falha("Você já está na sala.")
	case po == nil:
		onde := []string{}
		for _, q := range mm.Portas {
			onde = append(onde, "a d"+q.modelo.Artigo+" "+q.modelo.Nome+" fica "+q.modelo.Onde)
		}
		return Falha("Vá até a entrada: " + strings.Join(onde, "; ") + ".")
	case !mm.Teste && m.Nivel(p, PericiaCombate) < po.modelo.Dificuldades[0].Nivel:
		return Falha(fmt.Sprintf("%s %s exige combate %d; o seu é %d.", strings.ToUpper(po.modelo.Artigo), po.modelo.Nome, po.modelo.Dificuldades[0].Nivel, m.Nivel(p, PericiaCombate)))
	case p.Veneno != nil:
		return Falha("Cure o veneno antes de entrar.")
	case p.CombateEm != 0 && m.Agora-p.CombateEm < calmaParaEntrar:
		return Falha("Termine a luta antes de entrar.")
	}
	cv := mm.doGrupo(p, po)
	if cv != nil && cv.Estado != CovilEspera {
		return Falha("Seu grupo já está lutando. Espere a luta terminar.")
	}
	if cv != nil && len(cv.dentro) >= COVIL_MAXIMO {
		return Falha(fmt.Sprintf("A sala está cheia: cabem %d.", COVIL_MAXIMO))
	}
	if cv != nil && !mm.Teste && m.Nivel(p, PericiaCombate) < cv.dif().Nivel {
		return Falha(fmt.Sprintf("Seu grupo escolheu o %s, que exige combate %d; o seu é %d.", cv.dif().Nome, cv.dif().Nivel, m.Nivel(p, PericiaCombate)))
	}
	if cv == nil {
		mm.proxima++
		cv = novoCovil(mm, po, mm.proxima)
		cv.grupo = mm.grupoDe(p)
		mm.Salas[cv.ID] = cv
	}
	if mm.Teste {
		mm.emprestar(p, cv.dif().Nivel)
	}
	cv.receber(p)
	return Resultado{Ok: true}
}

// emprestar prepara quem testa: nível e equipamento, sem precisar evoluir antes.
func (mm *Masmorra) emprestar(p *Jogador, nivel int) {
	m := mm.mundo
	if m.Nivel(p, PericiaCombate) < nivel {
		p.D.XP[PericiaCombate] = XpDoNivel(nivel + 4)
	}
	vestir(p.D, m.Nivel(p, PericiaCombate))
	p.D.Vida = float64(m.VidaMaxima(p))
	m.tocarLook(p)
	p.Mudou |= MudVida | MudMaxVidaLv
	MarcarEuSujo(p, EuVitals|EuXP|EuInv|EuDesgaste|EuEquipado)
}

// vestir dá o equipamento e a comida do nível, para companheiros e para o servidor de teste.
func vestir(d *DadosPersonagem, nivel int) {
	arma, cota, comida := "espada_ferro", "cota_ferro", "dourado_assado"
	switch {
	case nivel >= 32:
		arma, cota, comida = "espada_estelar", "cota_estelar", "peixe_lua_assado"
	case nivel >= 22:
		arma, cota, comida = "espada_lua", "cota_lua", "pocao_vida"
	}
	d.Equipado[SlotArma], d.Equipado[SlotArmadura] = arma, cota
	delete(d.Desgaste, arma)
	delete(d.Desgaste, cota)
	d.Mochila[comida] = covilComida
}

// Tick avança as salas e grava os fins de luta que ainda não foram para o disco.
func (mm *Masmorra) Tick() {
	m := mm.mundo
	ids := make([]uint32, 0, len(mm.Salas))
	for id := range mm.Salas {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		cv := mm.Salas[id]
		m.isolar(fmt.Sprintf("covil%d", id), cv.Tick)
	}
	if len(mm.aGravar) > 0 && m.Agora >= mm.gravaEm {
		resta := mm.aGravar[:0]
		for _, f := range mm.aGravar {
			if err := m.Banco.Transacao(f.gravar); err != nil {
				m.Falhas++
				fmt.Fprintf(os.Stderr, "Não foi possível gravar o fim da masmorra; nova tentativa em seguida: %v\n", err)
				mm.gravaEm = m.Agora + 5000
				resta = append(resta, f)
				continue
			}
			if f.depois != nil {
				f.depois()
			}
			for _, conta := range f.contas {
				delete(mm.hoje, conta)
				m.Premios.Avisar(conta)
				if m.Feitos != nil {
					m.Feitos.AoConcluir(conta)
				}
			}
		}
		mm.aGravar = resta
	}
}

func (mm *Masmorra) levar(p *Jogador, x, y int) {
	p.X, p.Y, p.D.X, p.D.Y = x, y, x, y
	p.Dur, p.Rota, p.Direcao, p.Foco, p.Agressor = 0, nil, nil, nil, nil
	mm.mundo.definirFuga(p, false)
	MarcarEuSujo(p, EuAlvo|EuFlags)
	MarcarDBSujo(p)
	mm.mundo.reposicionar(p)
}

// restamComErro devolve quantas vitórias ainda pagam prêmio hoje e o erro de leitura, se houver.
func (mm *Masmorra) restamComErro(conta int64) (int, error) {
	dia := InicioDoDia(mm.mundo.Agora)
	h, ok := mm.hoje[conta]
	if !ok || h.dia != dia {
		n, err := mm.mundo.Banco.MasmorrasVencidasDesde(conta, dia)
		if err != nil {
			mm.mundo.Falhas++
			return 0, err
		}
		h = premiosDoDia{dia: dia, n: n}
		mm.hoje[conta] = h
	}
	return max(0, PREMIOS_DE_MASMORRA-h.n), nil
}

// Restam é quantas vitórias ainda pagam prêmio hoje. Fail-closed em erro de banco.
func (mm *Masmorra) Restam(conta int64) int {
	r, err := mm.restamComErro(conta)
	if err != nil {
		return 0
	}
	return r
}

func (mm *Masmorra) sortearPremioMasmorra(d *DificuldadeCovil, nome, maior string, gente int) (PremioEvento, string) {
	pr := PremioEvento{Nome: nome, Modo: maior, XP: jsRound(d.XP * (1 + COVIL_COM_GENTE*float64(gente-1)))}
	var texto string
	switch {
	case d.ChancePeca > 0:
		if mm.mundo.sorte() < d.ChancePeca {
			peca := mm.sortearPeca(d)
			pr.Itens = map[string]int{peca: 1}
			texto = ITENS[peca].Nome + ", no cofre da vila"
		} else {
			pr.Ouro = d.Ouro
			if len(d.Recursos) > 0 {
				pr.Itens = map[string]int{}
				for _, r := range d.Recursos {
					pr.Itens[r.Item] = r.N
				}
			}
			partes := []string{}
			if len(d.Recursos) > 0 {
				partes = append(partes, d.recursos()+" (no cofre)")
			}
			if d.Ouro > 0 {
				partes = append(partes, fmt.Sprintf("%d de ouro", d.Ouro))
			}
			texto = strings.Join(partes, " + ")
		}
	case d.Ouro > 0:
		pr.Ouro = d.Ouro
		texto = fmt.Sprintf("%d de ouro", d.Ouro)
	case len(d.Recursos) > 0:
		pr.Itens = map[string]int{}
		for _, r := range d.Recursos {
			pr.Itens[r.Item] = r.N
		}
		texto = d.recursos() + ", no cofre da vila"
	default:
		peca := mm.sortearPeca(d)
		pr.Itens = map[string]int{peca: 1}
		texto = ITENS[peca].Nome + ", no cofre da vila"
	}
	return pr, texto
}

func (mm *Masmorra) sortearPeca(d *DificuldadeCovil) string {
	total := 0.0
	for _, q := range PREMIO_COVIL {
		total += q.Peso
	}
	s := mm.mundo.sorte() * total
	for _, q := range PREMIO_COVIL {
		if s -= q.Peso; s < 0 {
			return q.Peca + "_" + d.sufixo
		}
	}
	return PREMIO_COVIL[0].Peca + "_" + d.sufixo
}

// concluir registra a luta e os prêmios. Quem caiu lutando também recebe; quem saiu por vontade própria, não.
func (mm *Masmorra) concluir(cv *Covil, venceu bool) {
	m := mm.mundo
	d, nome, modelo := cv.dif(), cv.porta.modelo.Nome, cv.porta.modelo.ID
	if cv.Dificuldade > 0 {
		nome += " (" + d.Nome + ")"
	}
	dados, _ := json.Marshal(map[string]string{"dificuldade": d.ID})
	estado := EstadoEventoFracassada
	if venceu {
		estado = EstadoEventoConcluida
	}
	gente := 0
	for p := range cv.partes {
		if !ehBot(p.D.ID) {
			gente++
		}
	}
	id := fmt.Sprintf("%s:%d:%d", modelo, cv.Inicio, cv.ID)
	fim := cv.Fim
	oc := LinhaOcorrencia{ID: id, Modelo: modelo, Categoria: "masmorra", Inicio: cv.Inicio, Fim: &fim,
		Estado: string(estado), Fase: cv.Fase, Semana: SemanaDe(cv.Inicio), Dados: string(dados), Salvo: m.Agora}
	type premioPendenteMasmorra struct {
		p     *Jogador
		q     *PartesCovil
		pr    PremioEvento
		texto string
	}
	dia := InicioDoDia(m.Agora)
	f := &fimDeSala{}
	linhas := []LinhaParticipacao{}
	premios := map[int64]PremioEvento{}
	pendentesCota := map[int64]premioPendenteMasmorra{}
	todos := make([]*Jogador, 0, len(cv.partes))
	for p := range cv.partes {
		todos = append(todos, p)
	}
	sort.Slice(todos, func(i, j int) bool { return todos[i].D.ID < todos[j].D.ID }) // mapa sai em ordem qualquer
	for _, p := range todos {
		q := cv.partes[p]
		if ehBot(p.D.ID) || q.saiu {
			continue
		}
		parte := q.Dano / cv.Chefe.VidaMax
		elegivel := parte >= danoDeQuemLutou
		modos, _ := json.Marshal(q.modos)
		maior := "h"
		for _, k := range []string{"r", "a"} {
			if q.modos[k] > q.modos[maior] {
				maior = k
			}
		}
		l := LinhaParticipacao{Ocorrencia: id, Conta: p.D.ID, Nivel: m.Nivel(p, PericiaCombate), Contribuicao: math.Min(1, parte),
			Desempenho: math.Min(1, parte), Modo: string(ModoDe(q.modos)), Modos: string(modos)}
		if q.Caiu {
			l.Mortes = 1
		}
		if elegivel {
			l.Elegivel = 1
		}
		linhas = append(linhas, l)
		f.contas = append(f.contas, p.D.ID)
		switch {
		case !venceu:
		case !elegivel:
			m.Evento(p, "aviso", "Você quase não golpeou a "+cv.ficha().Nome+": esta vitória não rendeu prêmio.")
		default:
			restam, errRestam := mm.restamComErro(p.D.ID)
			switch {
			case errRestam != nil:
				pr, texto := mm.sortearPremioMasmorra(d, nome, maior, gente)
				pendentesCota[p.D.ID] = premioPendenteMasmorra{p: p, q: q, pr: pr, texto: texto}
			case restam == 0:
				m.Evento(p, "aviso", fmt.Sprintf("Os %d prêmios de masmorra de hoje já foram. Os próximos vêm às 3 h de Brasília.", PREMIOS_DE_MASMORRA))
			default:
				pr, texto := mm.sortearPremioMasmorra(d, nome, maior, gente)
				q.Premio = texto
				premios[p.D.ID] = pr
				mm.hoje[p.D.ID] = premiosDoDia{dia: dia, n: PREMIOS_DE_MASMORRA - restam + 1}
			}
		}
	}
	if len(linhas) == 0 {
		return
	}
	var resolvidosPremio []premioPendenteMasmorra
	var resolvidosEsgotados []*Jogador
	f.gravar = func() error {
		resolvidosPremio = nil
		resolvidosEsgotados = nil
		if err := m.Banco.GravarOcorrencia(oc); err != nil {
			return err
		}
		for _, l := range linhas {
			if cand, pend := pendentesCota[l.Conta]; pend {
				n, err := m.Banco.MasmorrasVencidasDesde(l.Conta, dia)
				if err != nil {
					return err
				}
				if err := m.Banco.RegistrarParticipacao(l); err != nil {
					return err
				}
				if n < PREMIOS_DE_MASMORRA {
					if err := m.Premios.Criar(id, l.Conta, cand.pr); err != nil {
						return err
					}
					resolvidosPremio = append(resolvidosPremio, cand)
				} else {
					resolvidosEsgotados = append(resolvidosEsgotados, cand.p)
				}
				continue
			}
			if err := m.Banco.RegistrarParticipacao(l); err != nil {
				return err
			}
			if pr, ok := premios[l.Conta]; ok {
				if err := m.Premios.Criar(id, l.Conta, pr); err != nil {
					return err
				}
			}
		}
		return nil
	}
	f.depois = func() {
		if len(resolvidosPremio) > 0 {
			for _, cand := range resolvidosPremio {
				cand.q.Premio = cand.texto
			}
			cv.mudou()
		}
		for _, p := range resolvidosEsgotados {
			m.Evento(p, "aviso", fmt.Sprintf("Os %d prêmios de masmorra de hoje já foram. Os próximos vêm às 3 h de Brasília.", PREMIOS_DE_MASMORRA))
		}
	}
	mm.aGravar = append(mm.aGravar, f)
	mm.gravaEm = 0
}

// DificuldadeVista é o que a tela mostra de cada dificuldade.
type DificuldadeVista struct {
	Nome       string  `json:"nome"`
	Nivel      int     `json:"nivel"`
	Chefe      int     `json:"chefe"`
	Material   string  `json:"material"`
	ChancePeca float64 `json:"chance_peca,omitempty"`
	Ouro       int64   `json:"ouro,omitempty"`
	Recursos   string  `json:"recursos,omitempty"`
	XP         int     `json:"xp"`
}

// PortaVista é uma masmorra nos dados estáticos, que vão uma vez só.
type PortaVista struct {
	ID           string             `json:"id"`
	Nome         string             `json:"nome"`
	Artigo       string             `json:"artigo"`
	Chefe        string             `json:"chefe"`
	Sala         any                `json:"sala"`
	Entrada      Ponto              `json:"entrada"`
	Fases        []FaseModelo       `json:"fases"`
	Dificuldades []DificuldadeVista `json:"dificuldades"`
}

// VistaPortas descreve as masmorras abertas.
func (mm *Masmorra) VistaPortas() []PortaVista {
	out := []PortaVista{}
	for _, po := range mm.Portas {
		q := po.modelo
		v := PortaVista{ID: q.ID, Nome: q.Nome, Artigo: q.Artigo, Chefe: q.Chefe, Sala: po.Sala, Entrada: po.Entrada, Fases: q.Fases}
		for _, d := range q.Dificuldades {
			v.Dificuldades = append(v.Dificuldades, DificuldadeVista{Nome: d.Nome, Nivel: d.Nivel, Chefe: d.Chefe, Material: d.Material, ChancePeca: d.ChancePeca, Ouro: d.Ouro, Recursos: d.recursos(), XP: int(d.XP)})
		}
		out = append(out, v)
	}
	return out
}

// VistaMasmorra é o que vê quem está diante da entrada.
type VistaMasmorra struct {
	T           string   `json:"t"`
	Agora       int64    `json:"agora"`
	Masmorra    string   `json:"masmorra"` // a desta entrada
	Estado      string   `json:"estado"`   // "porta" ou "longe"
	Dentro      bool     `json:"dentro"`
	Nivel       int      `json:"nivel"`
	Premio      int      `json:"premios"` // quantos ainda restam hoje
	Teste       bool     `json:"teste"`
	Gente       []string `json:"gente"` // quem do grupo já está lá dentro
	Lutando     bool     `json:"lutando"`
	Dificuldade int      `json:"dificuldade"` // a que o grupo escolheu
}

// Chave muda quando há algo novo a mostrar ao jogador; é o que evita mandar a mesma vista de novo.
func (mm *Masmorra) Chave(p *Jogador) string {
	if cv := mm.daVista(p); cv != nil {
		return fmt.Sprintf("s%d.%d", cv.ID, cv.Versao)
	}
	po := mm.portaDe(p)
	if po == nil {
		return ""
	}
	n, luta := 0, false
	if cv := mm.doGrupo(p, po); cv != nil {
		n, luta = cv.Versao, cv.Estado == CovilLuta
	}
	return fmt.Sprintf("p%s.%d.%d.%t", po.modelo.ID, mm.Restam(p.D.ID), n, luta)
}

// daVista é a sala que o jogador acompanha: a dele ou, se caiu, a do time que ainda luta.
func (mm *Masmorra) daVista(p *Jogador) *Covil {
	if cv := mm.mundo.salaDe(p); cv != nil {
		return cv
	}
	for _, cv := range mm.Salas {
		if q := cv.partes[p]; q != nil && !q.saiu {
			return cv
		}
	}
	return nil
}

// Vista monta o que mostrar ao jogador: a sala dele, a entrada ou nada. A compacta omite as fases, que o cliente
// VEP-v2 já recebeu nos dados estáticos. Chamar com m.mu tomado.
func (mm *Masmorra) Vista(p *Jogador, compacta bool) any {
	if cv := mm.daVista(p); cv != nil {
		return cv.vista(p, !compacta)
	}
	v := VistaMasmorra{T: "covil", Agora: mm.mundo.Agora, Estado: "longe", Nivel: COVIL_NIVEL, Teste: mm.Teste, Gente: []string{}}
	po := mm.portaDe(p)
	if po == nil {
		return v
	}
	v.Masmorra, v.Estado, v.Premio = po.modelo.ID, "porta", mm.Restam(p.D.ID)
	if cv := mm.doGrupo(p, po); cv != nil {
		v.Lutando, v.Dificuldade = cv.Estado == CovilLuta, cv.Dificuldade
		for _, q := range cv.dentro {
			if !ehBot(q.D.ID) {
				v.Gente = append(v.Gente, q.D.Nome)
			}
		}
	}
	return v
}

// ===== leitura MCP e passo de plano =========================================

func resolverMasmorra(texto string) (*ModeloMasmorra, bool) {
	t := normalJS(texto)
	if t == "" {
		return nil, false
	}
	for _, q := range MASMORRAS {
		if normalJS(q.ID) == t || normalJS(q.Nome) == t || normalJS(q.Tipo) == t {
			return q, true
		}
	}
	return nil, false
}

func resolverDificuldadeMasmorra(q *ModeloMasmorra, texto string) (int, bool) {
	t := normalJS(texto)
	if t == "" {
		return 0, true
	}
	for i, d := range q.Dificuldades {
		if normalJS(d.ID) == t || normalJS(d.Nome) == t {
			return i, true
		}
	}
	return 0, false
}

// EntradaMasmorraSaida resume uma masmorra para observar (sem telégrafos nem estado interno de luta).
type EntradaMasmorraSaida struct {
	ID           string   `json:"id"`
	Nome         string   `json:"nome"`
	Entrada      Ponto    `json:"entrada"`
	NivelMinimo  int      `json:"nivel_minimo"`
	Dificuldades []string `json:"dificuldades"`
	GrupoNaSala  []string `json:"grupo_na_sala,omitempty"`
	GrupoLutando bool     `json:"grupo_lutando,omitempty"`
}

// MasmorrasSaida é o resumo estratégico das masmorras em observar (só quando MASMORRAS=1).
type MasmorrasSaida struct {
	PremiosRestantes int                    `json:"premios_restantes"`
	PremiosLimite    int                    `json:"premios_limite"`
	NaSala           string                 `json:"na_sala,omitempty"`
	EstadoSala       string                 `json:"estado_sala,omitempty"`
	DificuldadeSala  string                 `json:"dificuldade_sala,omitempty"`
	Entradas         []EntradaMasmorraSaida `json:"entradas"`
}

// DadosMasmorras devolve o estado estratégico de masmorras para observar (nil quando desligado).
func DadosMasmorras(m *Mundo, p *Jogador) *MasmorrasSaida {
	mm := m.Masmorra
	if mm == nil {
		return nil
	}
	out := &MasmorrasSaida{
		PremiosRestantes: mm.Restam(p.D.ID),
		PremiosLimite:    PREMIOS_DE_MASMORRA,
		Entradas:         make([]EntradaMasmorraSaida, 0, len(mm.Portas)),
	}
	if cv := mm.daVista(p); cv != nil {
		out.NaSala = cv.porta.modelo.ID
		out.EstadoSala = string(cv.Estado)
		out.DificuldadeSala = cv.dif().ID
	}
	for _, po := range mm.Portas {
		q := po.modelo
		difs := make([]string, len(q.Dificuldades))
		for i, d := range q.Dificuldades {
			difs[i] = fmt.Sprintf("%s (nv %d)", d.ID, d.Nivel)
		}
		e := EntradaMasmorraSaida{
			ID:           q.ID,
			Nome:         q.Nome,
			Entrada:      po.Entrada,
			NivelMinimo:  q.Dificuldades[0].Nivel,
			Dificuldades: difs,
		}
		if cv := mm.doGrupo(p, po); cv != nil {
			e.GrupoLutando = cv.Estado == CovilLuta
			for _, g := range cv.pessoas() {
				e.GrupoNaSala = append(e.GrupoNaSala, g.D.Nome)
			}
		}
		out.Entradas = append(out.Entradas, e)
	}
	return out
}

// LinhaDeMasmorras resume masmorras em texto curto para o observar do agente.
func LinhaDeMasmorras(m *Mundo, p *Jogador) string {
	d := DadosMasmorras(m, p)
	if d == nil {
		return ""
	}
	partes := make([]string, 0, len(d.Entradas))
	for _, e := range d.Entradas {
		s := fmt.Sprintf("%s (%s, x %d y %d, combate %d+)", e.ID, e.Nome, e.Entrada.X, e.Entrada.Y, e.NivelMinimo)
		if len(e.GrupoNaSala) > 0 {
			st := "na espera"
			if e.GrupoLutando {
				st = "lutando"
			}
			s += fmt.Sprintf(" [grupo %s: %s]", st, strings.Join(e.GrupoNaSala, ", "))
		}
		partes = append(partes, s)
	}
	extra := ""
	if d.NaSala != "" {
		extra = fmt.Sprintf(" Você está em %s (%s, %s).", d.NaSala, d.DificuldadeSala, d.EstadoSala)
	}
	return fmt.Sprintf("Masmorras (prêmios hoje: %d de %d restantes, 0 fôlego): %s.%s",
		d.PremiosRestantes, d.PremiosLimite, strings.Join(partes, "; "), extra)
}

// salaPerdida marca, no plano que voltou do banco, que ele estava numa sala que já não existe: as salas vivem só na
// memória. Guardar o número antigo não serve, porque a contagem recomeça e outra sala pode ganhar o mesmo.
const salaPerdida = ^uint32(0)

func (e *EstadoPlano) perderSala() {
	if e != nil && e.SalaMasmorra != 0 {
		e.SalaMasmorra = salaPerdida
	}
}

// voltarDaSalaPerdida decide o passo "masmorra" que o reinício do servidor interrompeu. Se a vitória já estava gravada,
// o passo conta como feito: lutar de novo gastaria outro prêmio do dia. Senão o Eco tenta outra vez, desde a porta.
func (m *Mundo) voltarDaSalaPerdida(p *Jogador, e *EstadoPlano, q *ModeloMasmorra) {
	venceu := false
	if e.SalaEm != 0 { // planos salvos antes de este campo existir só podem tentar de novo
		var err error
		if venceu, err = m.Banco.VenceuMasmorraDesde(p.D.ID, q.ID, e.SalaEm); err != nil {
			m.Falhas++
			p.EsperaAte = m.Agora + 5000
			return
		}
	}
	e.SalaMasmorra, e.SalaEm = 0, 0
	MarcarDBSujo(p)
	if venceu {
		e.Avancou = true
		m.proximoPasso(p)
		return
	}
	m.Evento(p, "aviso", "O servidor reiniciou no meio da masmorra. Seu Eco vai tentar de novo; o prêmio do dia não foi gasto.")
}

// passoMasmorra executa o passo de plano "masmorra": caminha até a entrada, entra na sala,
// escolhe dificuldade/time se for o dono e luta conduzido pelo mesmo piloto dos companheiros.
func (m *Mundo) passoMasmorra(p *Jogador, e *EstadoPlano, falhar func(string)) {
	mm := m.Masmorra
	if mm == nil {
		falhar("as masmorras estão desligadas neste servidor.")
		return
	}
	passo := e.Plano.Passos[e.Indice]
	q := masmorraDe(alvoTexto(passo))
	po := mm.portaPorID(alvoTexto(passo))
	if q == nil || po == nil {
		falhar("essa masmorra não existe.")
		return
	}
	difIdx := 0
	if passo.Dificuldade != nil {
		if idx, ok := resolverDificuldadeMasmorra(q, *passo.Dificuldade); ok {
			difIdx = idx
		}
	}
	timePed := COVIL_TIME
	if passo.Time != nil && *passo.Time >= 1 && *passo.Time <= COVIL_MAXIMO {
		timePed = *passo.Time
	}

	if e.SalaMasmorra == salaPerdida {
		m.voltarDaSalaPerdida(p, e, q)
		return
	}
	if e.SalaMasmorra != 0 {
		if cv := mm.Salas[e.SalaMasmorra]; cv != nil {
			switch cv.Estado {
			case CovilVitoria:
				if cv.Dentro(p) {
					cv.embora(p)
				}
				e.SalaMasmorra = 0
				e.Avancou = true
				m.proximoPasso(p)
			case CovilDerrota:
				if cv.Dentro(p) {
					cv.embora(p)
				}
				e.SalaMasmorra = 0
				falhar(fmt.Sprintf("o time caiu n%s %s.", q.Artigo, q.Nome))
			case CovilEspera:
				if !cv.Dentro(p) {
					e.SalaMasmorra = 0
					falhar("você saiu da sala antes da luta começar.")
					return
				}
				if cv.dono(p) {
					if cv.Dificuldade != difIdx {
						if r := cv.EscolherDificuldade(p, difIdx); !r.Ok {
							cv.embora(p)
							e.SalaMasmorra = 0
							falhar(r.Erro)
							return
						}
					}
					nTime := max(timePed, len(cv.pessoas()))
					if cv.pedido != nTime {
						if r := cv.EscolherTime(p, nTime); !r.Ok {
							cv.embora(p)
							e.SalaMasmorra = 0
							falhar(r.Erro)
							return
						}
					}
					if r := cv.Comecar(p); !r.Ok {
						cv.embora(p)
						e.SalaMasmorra = 0
						falhar(r.Erro)
						return
					}
				} else {
					p.EsperaAte = m.Agora + 300
				}
			case CovilLuta:
				// Dentro da sala quem pilota é cv.Tick via companheiro; se caiu e já voltou à entrada, aguarda o fim do time.
				if !cv.Dentro(p) {
					p.EsperaAte = m.Agora + 400
				}
			}
			return
		}
		como, ok := mm.encerradas[e.SalaMasmorra]
		e.SalaMasmorra = 0
		if ok && como == CovilVitoria {
			e.Avancou = true
			m.proximoPasso(p)
			return
		}
		falhar(fmt.Sprintf("a luta n%s %s terminou sem vitória.", q.Artigo, q.Nome))
		return
	}

	if p.SalaID != SalaMundo {
		if cv := m.salaDe(p); cv != nil && cv.porta == po {
			e.SalaMasmorra, e.SalaEm = cv.ID, m.Agora
			return
		}
		falhar("saia da sala atual antes de entrar em outra masmorra.")
		return
	}
	if !mm.Teste && !temComida(p) {
		falhar(fmt.Sprintf("sem comida na mochila, entrar n%s %s não tem como dar certo.", q.Artigo, q.Nome))
		return
	}
	if !mm.Teste {
		switch m.aproximar(p, po.Entrada.X, po.Entrada.Y, pertoDaEntrada) {
		case "impossivel":
			falhar("não há caminho até a entrada da masmorra.")
			return
		case "indo":
			return
		}
	}
	if p.Agressor == nil && p.D.Vida < 0.95*float64(m.VidaMaxima(p)) {
		p.EsperaAte = m.Agora + 500
		return
	}
	if p.CombateEm != 0 && m.Agora-p.CombateEm < calmaParaEntrar {
		p.EsperaAte = p.CombateEm + calmaParaEntrar
		return
	}
	if cv := mm.doGrupo(p, po); cv != nil && cv.Estado == CovilLuta {
		p.EsperaAte = m.Agora + 1000
		return
	}
	if r := mm.Entrar(p, q.ID); !r.Ok {
		falhar(r.Erro)
		return
	}
	e.SalaMasmorra, e.SalaEm = p.SalaID, m.Agora
}
