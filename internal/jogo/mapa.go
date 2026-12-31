// Geração determinística do vale: mesmo seed, mesmo mapa.

package jogo

import "math"

var T = struct {
	Relva, Mata, Terra, Areia, Agua, Rocha, Penhasco, Ruina, Muro, Brejo, Praca, Casa, Tabua, Neve, Fenda uint8
}{
	Relva: 0, Mata: 1, Terra: 2, Areia: 3, Agua: 4, Rocha: 5, Penhasco: 6,
	Ruina: 7, Muro: 8, Brejo: 9, Praca: 10, Casa: 11, Tabua: 12, Neve: 13, Fenda: 14,
}

func bloqueiaChao(t uint8) bool {
	switch t {
	case T.Agua, T.Penhasco, T.Muro, T.Casa:
		return true
	}
	return false
}

type Lugar struct {
	ID        string   `json:"id"`
	Nome      string   `json:"nome"`
	X         int      `json:"x"`
	Y         int      `json:"y"`
	Raio      int      `json:"raio"`
	Nivel     string   `json:"nivel"`
	Descricao string   `json:"descricao"`
	Vilarejo  bool     `json:"vilarejo,omitempty"`
	Quem      string   `json:"quem,omitempty"`
	Corpo     int      `json:"corpo,omitempty"`
	Saudacao  string   `json:"saudacao,omitempty"`
	Pedidos   []Pedido `json:"pedidos,omitempty"`
}

// Estrutura é um móvel do mundo (cofre, forja, quadro, npc...). `Quadro` é o id do lugar a que o quadro ou encarregado pertence.
type Estrutura struct {
	ID        string    `json:"id"`
	Tipo      string    `json:"tipo"`
	Nome      string    `json:"nome"`
	X         int       `json:"x"`
	Y         int       `json:"y"`
	Quadro    string    `json:"quadro,omitempty"`
	Aparencia Aparencia `json:"aparencia,omitempty"`
	Servico   string    `json:"servico,omitempty"`
	Papel     string    `json:"papel,omitempty"`
	Saudacao  string    `json:"saudacao,omitempty"`
}

type Ponto struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type PontoRecurso struct {
	Tipo string `json:"tipo"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
}

type PontoCriatura struct {
	Tipo string `json:"tipo"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
}

type Casa struct {
	X   int `json:"x"`
	Y   int `json:"y"`
	L   int `json:"l"`
	A   int `json:"a"`
	Cor int `json:"cor"`
	// Obra é a construção com desenho próprio, de web/construcoes.js. Vazia: casa comum.
	Obra string `json:"obra,omitempty"`
}

// OBRAS_VILAREJO diz qual das três casas de um vilarejo é uma construção com desenho próprio.
var OBRAS_VILAREJO = map[string]struct {
	Casa int
	Obra string
}{
	"moinho":  {0, "moinho"},
	"salina":  {1, "casa_pescador"},
	"atalaia": {1, "torre"},
	"abrigo":  {0, "casa_aberta"},
	"ladeira": {0, "boca_mina"},
	"porteira": {2, "galpao"},
	"pouso": {0, "estalagem"},
}

// REGIOES são as regiões que dão forma ao terreno. Os vilarejos entram depois, nos vãos entre elas.
var REGIOES = []Lugar{
	{ID: "vila", Nome: "Vila do Eco", X: 80, Y: 80, Raio: 13, Nivel: "1+", Descricao: "Cofre, mercadora, forja, bancada, fogueira, quadro de contratos e mercado. Zona segura."},
	{ID: "prado", Nome: "Prado das Ervas", X: 101, Y: 99, Raio: 15, Nivel: "1-4", Descricao: "Ratos-do-campo, gosmas e erva-do-sol."},
	{ID: "pinheiral", Nome: "Pinheiral", X: 50, Y: 78, Raio: 17, Nivel: "1-6", Descricao: "Pinheiros por toda parte; alguns ratos."},
	{ID: "pedreira", Nome: "Pedreira Velha", X: 84, Y: 45, Raio: 15, Nivel: "1-6", Descricao: "Veios de cobre e gosmas."},
	{ID: "lago", Nome: "Lago Espelho", X: 109, Y: 76, Raio: 17, Nivel: "1-8", Descricao: "Cardumes de lambari nas margens."},
	{ID: "bosque", Nome: "Bosque Antigo", X: 24, Y: 56, Raio: 16, Nivel: "7-14", Descricao: "Carvalhos, aroeiras e lobos que caçam em bando."},
	{ID: "brejo", Nome: "Brejo Sussurrante", X: 80, Y: 128, Raio: 17, Nivel: "9-15", Descricao: "Flor-noturna, dourados, tucunarés e gosmas."},
	{ID: "acampamento", Nome: "Acampamento Goblin", X: 38, Y: 126, Raio: 15, Nivel: "11-20", Descricao: "Goblins em bando e arqueiros; pau-brasa nos arredores."},
	{ID: "grota", Nome: "Grota da Bruma", X: 22, Y: 95, Raio: 13, Nivel: "15-25", Descricao: "Passagem enevoada a oeste com pau-brasa, ferro, prata-lua, ursos-da-grota e rondantes da bruma."},
	{ID: "minas", Nome: "Minas Altas", X: 116, Y: 24, Raio: 17, Nivel: "10-24", Descricao: "Ferro, hulha, prata-lua, arnica-da-serra e golens de pedra (pacíficos até serem atacados)."},
	{ID: "ruinas", Nome: "Ruínas de Cinza", X: 134, Y: 130, Raio: 17, Nivel: "16-30", Descricao: "Esqueletos e o Guardião de Cinzas, um chefe para 3 ou mais."},
	{ID: "costa", Nome: "Costa Partida", X: 142, Y: 60, Raio: 13, Nivel: "26-32", Descricao: "Peixe-lua, lírio-de-sal e caranguejos-couraça."},
	{ID: "picos", Nome: "Picos do Inverno", X: 31, Y: 23, Raio: 15, Nivel: "28-40", Descricao: "Cedro-branco, estelita, lobos-brancos, golens de gelo e o Soberano do Inverno, chefe para um grupo cheio."},
	{ID: "fenda", Nome: "Fenda do Sino", X: 166, Y: 162, Raio: 18, Nivel: "40-50", Descricao: "Basalto vitrificado com veios roxo-âmbar a sudeste das ruínas: pau-sino, ecolita, peixe-eco, flor-de-eco, cães-de-cinza, colossos do sino e o Eco do Sino, chefe para 4 ou 5."},
}

var LUGARES = montarLugares()

func montarLugares() []Lugar {
	out := make([]Lugar, 0, len(REGIOES)+len(VILAREJOS))
	out = append(out, REGIOES...)
	for _, v := range VILAREJOS {
		l := v.Lugar
		l.Quem, l.Corpo, l.Saudacao, l.Pedidos = v.Quem, v.Corpo, v.Saudacao, v.Pedidos
		out = append(out, l)
	}
	return out
}

// CriarSorteio é o mulberry32 do TS, com o mesmo overflow de 32 bits.
func CriarSorteio(seed uint32) func() float64 {
	a := seed
	return func() float64 {
		a += 0x6d2b79f5
		t := (a ^ (a >> 15)) * (1 | a)
		t = (t + (t^(t>>7))*(61|t)) ^ t
		return float64(t^(t>>14)) / 4294967296
	}
}

func criarRuido(seed uint32) func(x, y float64) float64 {
	h := func(x, y float64) float64 {
		n := uint32(int64(x))*374761393 ^ uint32(int64(y))*668265263 ^ seed
		n = (n ^ (n >> 13)) * 1274126177
		return float64(n^(n>>16)) / 4294967296
	}
	s := func(t float64) float64 { return t * t * (3 - 2*t) }
	return func(x, y float64) float64 {
		xi, yi := math.Floor(x), math.Floor(y)
		u, v := s(x-xi), s(y-yi)
		a := float64(h(xi, yi)*(1-u)) + float64(h(xi+1, yi)*u)
		b := float64(h(xi, yi+1)*(1-u)) + float64(h(xi+1, yi+1)*u)
		return float64(a*(1-v)) + float64(b*v)
	}
}

type Mapa struct {
	Lado       int             `json:"lado"`
	Chao       []uint8         `json:"chao"`
	Bloqueado  []uint8         `json:"bloqueado"`
	Estruturas []Estrutura     `json:"estruturas"`
	Recursos   []PontoRecurso  `json:"recursos"`
	Criaturas  []PontoCriatura `json:"criaturas"`
	Casas      []Casa          `json:"casas"`
	Cenario    []Enfeite       `json:"cenario"`
	Nascimento Ponto           `json:"nascimento"`
	// Memória reaproveitada pelo A*, para não alocar a cada busca.
	custo   []float32
	veio    []int32
	visto   []uint32
	fechado []uint32
	heapNos []int
	heapPri []float64
	rodada  uint32
	alcance []uint8 // até onde se chega a pé; só existe com o mapa pronto
}

const (
	// MAPA_LADO é o lado atual do vale em casas (192×192, múltiplo de 16 e 8).
	// Cresce apenas para Leste (x: 160..191) e Sul (y: 160..191), preservando (0..159, 0..159) e a Vila em (80, 80).
	MAPA_LADO        = 192
	mapaLadoOriginal = 160
)

func NewMapa(seed ...uint32) *Mapa {
	sd := uint32(20261224)
	if len(seed) > 0 {
		sd = seed[0]
	}
	m := &Mapa{
		Lado:       MAPA_LADO,
		Estruturas: []Estrutura{},
		Recursos:   []PontoRecurso{},
		Criaturas:  []PontoCriatura{},
		Casas:      []Casa{},
		Cenario:    []Enfeite{},
		Nascimento: Ponto{X: 80, Y: 82},
	}
	n := m.Lado * m.Lado
	m.Chao = make([]uint8, n)
	m.Bloqueado = make([]uint8, n)
	m.custo = make([]float32, n)
	m.veio = make([]int32, n)
	m.visto = make([]uint32, n)
	m.fechado = make([]uint32, n)
	m.heapNos = make([]int, 0, 256)
	m.heapPri = make([]float64, 0, 256)
	m.gerar(sd)
	m.plantar(sd)
	m.cobrir(sd)
	m.alcance = m.alcancaveis()
	return m
}

func (m *Mapa) I(x, y int) int { return y*m.Lado + x }

func (m *Mapa) Dentro(x, y int) bool {
	return x >= 0 && y >= 0 && x < m.Lado && y < m.Lado
}

func (m *Mapa) Livre(x, y int) bool {
	return m.Dentro(x, y) && m.Bloqueado[m.I(x, y)] == 0
}

func (m *Mapa) LugarEm(x, y int) *Lugar {
	var melhor *Lugar
	d := math.Inf(1)
	for i := range LUGARES {
		l := &LUGARES[i]
		q := math.Hypot(float64(l.X-x), float64(l.Y-y)) / float64(l.Raio)
		if q < 1.15 && q < d {
			d = q
			melhor = l
		}
	}
	return melhor
}

func (m *Mapa) NaVila(x, y int) bool {
	return math.Hypot(float64(x-80), float64(y-80)) <= 13
}

// Seguro: a vila e os vilarejos. Ali nada ataca e a vida volta depressa.
func (m *Mapa) Seguro(x, y int) bool {
	if m.NaVila(x, y) {
		return true
	}
	for i := range VILAREJOS {
		v := &VILAREJOS[i]
		if math.Hypot(float64(x-v.X), float64(y-v.Y)) <= float64(v.Raio)+0.5 {
			return true
		}
	}
	return false
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// jsRound imita Math.round: arredonda meios para cima.
func jsRound(x float64) int {
	return int(math.Floor(x + 0.5))
}

func (m *Mapa) gerar(seed uint32) {
	lado, chao := m.Lado, m.Chao
	sorte := CriarSorteio(seed)
	ruido, ruido2 := criarRuido(seed), criarRuido(seed^0x5bd1)
	lugar := func(id string) *Lugar {
		for i := range REGIOES {
			if REGIOES[i].ID == id {
				return &REGIOES[i]
			}
		}
		return nil
	}
	originais := make([]Lugar, 0, len(REGIOES))
	for _, l := range REGIOES {
		if l.ID != "grota" && l.ID != "fenda" {
			originais = append(originais, l)
		}
	}
	chaoDo := map[string]uint8{
		"vila": T.Relva, "prado": T.Relva, "pinheiral": T.Mata, "pedreira": T.Rocha, "lago": T.Relva,
		"bosque": T.Mata, "brejo": T.Brejo, "acampamento": T.Terra, "minas": T.Rocha, "ruinas": T.Ruina, "costa": T.Areia, "picos": T.Neve,
	}

	for y := 0; y < lado; y++ {
		for x := 0; x < lado; x++ {
			r := ruido(float64(x)/7, float64(y)/7)
			r2 := ruido2(float64(x)/15, float64(y)/15)
			var t uint8 = T.Relva
			if r2 > 0.62 {
				t = T.Mata
			}
			for i := range originais {
				l := &originais[i]
				d := math.Hypot(float64(l.X-x), float64(l.Y-y)) + (r-0.5)*9
				if d < float64(l.Raio) {
					t = chaoDo[l.ID]
				}
			}
			// Cristas de penhasco entre as regiões, sempre fora dos lugares.
			fora := true
			for i := range originais {
				l := &originais[i]
				if math.Hypot(float64(l.X-x), float64(l.Y-y)) <= float64(l.Raio)+2 {
					fora = false
					break
				}
			}
			if fora && math.Abs(ruido(float64(x)/11+40, float64(y)/11+40)-0.5) < 0.045 {
				t = T.Penhasco
			}
			// Preserva como transitável o que era praia (areia) na borda leste/sul do mapa 160×160,
			// evitando que posições salvas válidas fiquem presas em cristas de penhasco.
			if t == T.Penhasco && x < mapaLadoOriginal && y < mapaLadoOriginal {
				borda160 := math.Min(math.Min(float64(x), float64(y)), math.Min(float64(mapaLadoOriginal-1-x), float64(mapaLadoOriginal-1-y))) + r*5
				if borda160 >= 6 && borda160 < 8 {
					t = T.Relva
				}
			}
			borda := math.Min(math.Min(float64(x), float64(y)), math.Min(float64(lado-1-x), float64(lado-1-y))) + r*5
			if borda < 6 {
				t = T.Agua
			} else if borda < 8 {
				t = T.Areia
			}
			chao[m.I(x, y)] = t
		}
	}

	lagoa := func(cx, cy, rx, ry int) {
		for y := cy - ry - 3; y <= cy+ry+3; y++ {
			for x := cx - rx - 3; x <= cx+rx+3; x++ {
				if !m.Dentro(x, y) {
					continue
				}
				d := math.Hypot(float64(x-cx)/float64(rx), float64(y-cy)/float64(ry)) + (ruido(float64(x)/4, float64(y)/4)-0.5)*0.35
				if d < 1 {
					chao[m.I(x, y)] = T.Agua
				} else if d < 1.22 {
					chao[m.I(x, y)] = T.Areia
				}
			}
		}
	}
	lagoa(121, 74, 10, 8)
	lagoa(147, 55, 5, 4)
	lagoa(138, 66, 4, 3)
	lagoa(74, 133, 6, 4)
	lagoa(89, 126, 5, 4)

	// Paredes internas dão forma às áreas de rocha e às ruínas.
	for _, id := range []string{"pedreira", "minas", "picos"} {
		l := lugar(id)
		for y := l.Y - l.Raio; y <= l.Y+l.Raio; y++ {
			for x := l.X - l.Raio; x <= l.X+l.Raio; x++ {
				if m.Dentro(x, y) && (chao[m.I(x, y)] == T.Rocha || chao[m.I(x, y)] == T.Neve) && ruido2(float64(x)/4.5, float64(y)/4.5) > 0.7 {
					chao[m.I(x, y)] = T.Penhasco
				}
			}
		}
	}
	ru := lugar("ruinas")
	for _, raio := range []int{7, 13} {
		for g := 0; g < 360; g++ {
			a := float64(g) * math.Pi / 180
			x := jsRound(float64(ru.X) + math.Cos(a)*float64(raio))
			y := jsRound(float64(ru.Y) + math.Sin(a)*float64(raio))
			if m.Dentro(x, y) && ruido(float64(x)/3, float64(y)/3) > 0.34 && g%90 > 14 {
				chao[m.I(x, y)] = T.Muro
			}
		}
	}

	// Vila: praça, casas e estruturas.
	for y := 70; y <= 90; y++ {
		for x := 69; x <= 91; x++ {
			d := math.Hypot(float64(x-80)/1.15, float64(y-80))
			if d < 8 {
				chao[m.I(x, y)] = T.Praca
			} else if d < 12.5 {
				chao[m.I(x, y)] = T.Relva
			}
		}
	}

	// Estradas: linhas tortas da vila até cada lugar; garantem que tudo é alcançável.
	estrada := func(ax, ay, bx, by int, piso uint8) {
		x, y := float64(ax), float64(ay)
		fase := sorte() * 9
		total := math.Hypot(float64(bx-ax), float64(by-ay))
		for passo := 0; passo < 600 && math.Hypot(float64(bx)-x, float64(by)-y) > 1.2; passo++ {
			resta := math.Hypot(float64(bx)-x, float64(by)-y)
			ang := math.Atan2(float64(by)-y, float64(bx)-x) + math.Sin(float64(passo)/7+fase)*0.65*math.Min(1, resta/(total*0.3))
			x += math.Cos(ang) * 0.8
			y += math.Sin(ang) * 0.8
			for dy := 0; dy <= 1; dy++ {
				for dx := 0; dx <= 1; dx++ {
					px := jsRound(x) + dx
					py := jsRound(y) + dy
					if !m.Dentro(px, py) {
						continue
					}
					c := chao[m.I(px, py)]
					if c == T.Praca {
						continue
					}
					if c == T.Agua {
						chao[m.I(px, py)] = T.Tabua
					} else {
						chao[m.I(px, py)] = piso
					}
				}
			}
		}
	}
	ligar := func(a, b string, off ...int) {
		ox, oy := 0, 0
		if len(off) > 0 {
			ox = off[0]
		}
		if len(off) > 1 {
			oy = off[1]
		}
		p, q := lugar(a), lugar(b)
		estrada(p.X, p.Y, q.X+ox, q.Y+oy, T.Terra)
	}
	ligar("vila", "prado")
	ligar("vila", "pinheiral")
	ligar("vila", "pedreira")
	ligar("vila", "lago")
	ligar("pinheiral", "bosque")
	ligar("vila", "brejo", 0, -8)
	ligar("brejo", "acampamento")
	ligar("pinheiral", "acampamento")
	ligar("pedreira", "minas")
	ligar("prado", "ruinas")
	ligar("minas", "costa")
	ligar("bosque", "picos")

	casa := func(x, y, l, a, cor int, obra string) {
		m.Casas = append(m.Casas, Casa{X: x, Y: y, L: l, A: a, Cor: cor, Obra: obra})
		for j := y; j < y+a; j++ {
			for i := x; i < x+l; i++ {
				chao[m.I(i, j)] = T.Casa
			}
		}
	}
	casa(70, 71, 5, 4, 0, "ferraria")
	casa(85, 70, 5, 4, 1, "taverna")
	casa(69, 85, 4, 4, 2, "capela")
	casa(87, 85, 5, 4, 0, "")
	casa(77, 69, 4, 3, 2, "")

	for k := 0; k < len(chao); k++ {
		if bloqueiaChao(chao[k]) {
			m.Bloqueado[k] = 1
		} else {
			m.Bloqueado[k] = 0
		}
	}

	estrutura := func(id, tipo, nome string, x, y int) {
		m.Estruturas = append(m.Estruturas, Estrutura{ID: id, Tipo: tipo, Nome: nome, X: x, Y: y})
		m.Bloqueado[m.I(x, y)] = 1
	}
	estrutura("e_cofre", "cofre", "Cofre", 76, 76)
	estrutura("e_mercadora", "mercadora", "Iara", 84, 76)
	m.Estruturas[len(m.Estruturas)-1].Servico = "mercadora"
	m.Estruturas[len(m.Estruturas)-1].Papel = "Mercadora"
	m.Estruturas[len(m.Estruturas)-1].Saudacao = "Hoje pago isto. Amanhã, talvez outra coisa. Leva um pão?"
	m.Estruturas[len(m.Estruturas)-1].Aparencia = Aparencia{1, 4, 6, 0, 0, 0, 2, 1, 1, 0}
	estrutura("e_forja", "forja", "Forja", 74, 80)
	estrutura("e_bancada", "bancada", "Bancada", 75, 84)
	estrutura("e_fogueira", "fogueira", "Fogueira", 80, 79)
	estrutura("e_quadro", "quadro", "Quadro de contratos", 80, 75)
	estrutura("e_mercado", "mercado", "Banca do mercado", 86, 80)
	estrutura("e_placa", "placa", "A placa do Trato", 77, 82)
	for _, n := range NPCS {
		tipo := "npc"
		quadro := ""
		if n.Servico == "quadro" {
			tipo = "encarregado"
			quadro = "vila"
		}
		estrutura("e_npc_"+n.ID, tipo, n.Nome, n.X, n.Y)
		e := &m.Estruturas[len(m.Estruturas)-1]
		e.Servico = n.Servico
		e.Papel = n.Papel
		e.Saudacao = n.Saudacao
		e.Aparencia = n.Aparencia
		e.Quadro = quadro
	}

	// Só se espalha conteúdo onde se chega a pé.
	// Na fase original (0..159), respeita os limites antigos para que nenhum recurso ou criatura
	// das 12 regiões originais e do campo aberto original mude de lugar com a expansão 192×192.
	faseOriginal := true
	eraAgua160 := func(x, y int) bool {
		if x < 0 || y < 0 || x >= mapaLadoOriginal || y >= mapaLadoOriginal {
			return true
		}
		b160 := math.Min(math.Min(float64(x), float64(y)), math.Min(float64(mapaLadoOriginal-1-x), float64(mapaLadoOriginal-1-y))) + ruido(float64(x)/7, float64(y)/7)*5
		return b160 < 6
	}
	livreNaFase := func(x, y int) bool {
		if !m.Livre(x, y) {
			return false
		}
		if faseOriginal && eraAgua160(x, y) {
			return false
		}
		return true
	}
	alcanceOriginal := func() []uint8 {
		v := make([]uint8, lado*lado)
		ini := m.I(m.Nascimento.X, m.Nascimento.Y)
		fila := []int{ini}
		v[ini] = 1
		for len(fila) > 0 {
			k := fila[len(fila)-1]
			fila = fila[:len(fila)-1]
			x, y := k%lado, k/lado
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				nx, ny := x+d[0], y+d[1]
				if livreNaFase(nx, ny) {
					q := m.I(nx, ny)
					if v[q] == 0 {
						v[q] = 1
						fila = append(fila, q)
					}
				}
			}
		}
		return v
	}
	alcance := alcanceOriginal()
	vago := func(x, y int) bool {
		return livreNaFase(x, y) && alcance[m.I(x, y)] == 1
	}
	podeBloquear := func(x, y int) bool {
		// Evita que um recurso feche passagens: exige vizinhança aberta e fora da estrada.
		if !m.Dentro(x, y) || !vago(x, y) {
			return false
		}
		c := chao[m.I(x, y)]
		if c == T.Terra || c == T.Tabua || c == T.Praca {
			return false
		}
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if !livreNaFase(x+dx, y+dy) {
					return false
				}
			}
		}
		return true
	}
	espalhar := func(id, tipo string, quantos int, ok func(x, y int) bool, bloqueia bool) {
		l := lugar(id)
		postos := 0
		for k := 0; k < quantos*60 && postos < quantos; k++ {
			a := sorte() * math.Pi * 2
			d := math.Sqrt(sorte()) * float64(l.Raio)
			x := jsRound(float64(l.X) + math.Cos(a)*d)
			y := jsRound(float64(l.Y) + math.Sin(a)*d)
			if !m.Dentro(x, y) || m.NaVila(x, y) || !ok(x, y) {
				continue
			}
			m.Recursos = append(m.Recursos, PontoRecurso{Tipo: tipo, X: x, Y: y})
			postos++
			if bloqueia {
				m.Bloqueado[m.I(x, y)] = 1
			}
		}
	}
	margem := func(x, y int) bool {
		if chao[m.I(x, y)] != T.Agua {
			return false
		}
		for i := range m.Recursos {
			r := &m.Recursos[i]
			if absInt(r.X-x)+absInt(r.Y-y) < 3 {
				return false
			}
		}
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			if m.Dentro(x+d[0], y+d[1]) && vago(x+d[0], y+d[1]) {
				return true
			}
		}
		return false
	}
	espalhar("pinheiral", "pinheiro", 62, podeBloquear, true)
	espalhar("bosque", "carvalho", 34, podeBloquear, true)
	espalhar("acampamento", "arvore_brasa", 14, podeBloquear, true)
	espalhar("pedreira", "cobre", 30, podeBloquear, true)
	espalhar("minas", "ferro", 22, podeBloquear, true)
	espalhar("minas", "prata_lua", 11, podeBloquear, true)
	espalhar("lago", "cardume_lambari", 12, margem, false)
	espalhar("brejo", "cardume_dourado", 9, margem, false)
	espalhar("prado", "erva_sol", 26, podeBloquear, true)
	espalhar("brejo", "flor_noturna", 18, podeBloquear, true)
	espalhar("costa", "cardume_lua", 8, margem, false)
	espalhar("costa", "lirio", 16, podeBloquear, true)

	povoar := func(id, tipo string, quantos int, dentroDe, longeDoCentro float64) {
		l := lugar(id)
		postos := 0
		for k := 0; k < quantos*60 && postos < quantos; k++ {
			a := sorte() * math.Pi * 2
			d := math.Max(longeDoCentro, math.Sqrt(sorte())*float64(l.Raio)*dentroDe)
			x := jsRound(float64(l.X) + math.Cos(a)*d)
			y := jsRound(float64(l.Y) + math.Sin(a)*d)
			if !m.Dentro(x, y) || !vago(x, y) || math.Hypot(float64(x-80), float64(y-80)) < 17 {
				continue
			}
			m.Criaturas = append(m.Criaturas, PontoCriatura{Tipo: tipo, X: x, Y: y})
			postos++
		}
	}
	povoar("prado", "rato", 14, 1, 0)
	povoar("pinheiral", "rato", 5, 1, 0)
	povoar("prado", "gosma", 7, 1, 0)
	povoar("pedreira", "gosma", 7, 1, 0)
	povoar("bosque", "lobo", 9, 1, 0)
	povoar("brejo", "gosma", 7, 1, 0)
	povoar("acampamento", "goblin", 10, 1, 0)
	povoar("ruinas", "esqueleto", 14, 1, 0)
	povoar("minas", "golem", 8, 1, 0)
	povoar("ruinas", "guardiao", 1, 0.12, 0)
	povoar("acampamento", "arqueiro", 5, 1, 0)
	povoar("costa", "caranguejo", 9, 1, 0)

	// Campo aberto: quanto mais longe da vila, mais perigoso e mais rico. Perto dela nada ataca primeiro.
	type faixa struct {
		limite float64
		feras  []string
		coisas []string
	}
	faixas := []faixa{
		{42, []string{"rato", "gosma", "gosma"}, []string{"pinheiro", "erva_sol", "cobre", "carvalho"}},
		{62, []string{"aranha", "aranha", "lobo"}, []string{"carvalho"}},
		{999, []string{"aranha", "goblin", "lobo"}, []string{"arvore_brasa", "arvore_brasa", "carvalho"}},
	}
	bichos, plantas := 0, 0
	for k := 0; k < 9000 && (bichos < 70 || plantas < 110); k++ {
		x := int(sorte() * float64(mapaLadoOriginal))
		y := int(sorte() * float64(mapaLadoOriginal))
		qual := sorte()
		d := math.Hypot(float64(x-80), float64(y-80))
		if d < 22 || !vago(x, y) {
			continue
		}
		perto := false
		for i := range REGIOES {
			l := &REGIOES[i]
			if l.ID == "fenda" {
				continue
			}
			if math.Hypot(float64(l.X-x), float64(l.Y-y)) < float64(l.Raio)*1.15 {
				perto = true
				break
			}
		}
		if perto {
			continue
		}
		var f *faixa
		for i := range faixas {
			if d < faixas[i].limite {
				f = &faixas[i]
				break
			}
		}
		if k%2 != 0 && bichos < 70 {
			m.Criaturas = append(m.Criaturas, PontoCriatura{Tipo: f.feras[int(qual*float64(len(f.feras)))], X: x, Y: y})
			bichos++
		} else if plantas < 110 && podeBloquear(x, y) {
			m.Recursos = append(m.Recursos, PontoRecurso{Tipo: f.coisas[int(qual*float64(len(f.coisas)))], X: x, Y: y})
			m.Bloqueado[m.I(x, y)] = 1
			plantas++
		}
	}
	faseOriginal = false
	alcance = m.alcancaveis()

	// Os picos têm sorteio próprio: mexer neles não muda o resto do vale. Cedro e estelita ficam na borda, longe do chefe e dos lobos.
	sorte = CriarSorteio(seed ^ 0x91c05)
	naBorda := func(x, y int) bool {
		return podeBloquear(x, y) && math.Hypot(float64(x-31), float64(y-23)) > 12
	}
	espalhar("picos", "arvore_cedro", 16, naBorda, true)
	espalhar("picos", "estelita", 13, naBorda, true)
	povoar("picos", "lobo_branco", 6, 0.6, 8)
	povoar("picos", "golem_gelo", 5, 1, 9)
	povoar("picos", "soberano", 1, 0.15, 0)

	// Grota da Bruma: sorteio próprio ao final da geração, sem deslocar recursos nem criaturas das 12 regiões originais.
	{
		g := lugar("grota")
		naGrota := func(x, y int) bool {
			return math.Hypot(float64(x-g.X), float64(y-g.Y)) <= float64(g.Raio)
		}
		recs := make([]PontoRecurso, 0, len(m.Recursos))
		for _, r := range m.Recursos {
			if !naGrota(r.X, r.Y) {
				recs = append(recs, r)
				continue
			}
			k := m.I(r.X, r.Y)
			if bloqueiaChao(chao[k]) {
				m.Bloqueado[k] = 1
			} else {
				m.Bloqueado[k] = 0
			}
		}
		m.Recursos = recs
		crias := make([]PontoCriatura, 0, len(m.Criaturas))
		for _, c := range m.Criaturas {
			if !naGrota(c.X, c.Y) {
				crias = append(crias, c)
			}
		}
		m.Criaturas = crias
		ocupados := make(map[int]bool, len(m.Recursos))
		for _, r := range m.Recursos {
			ocupados[m.I(r.X, r.Y)] = true
		}
		for y := g.Y - g.Raio - 4; y <= g.Y+g.Raio+4; y++ {
			for x := g.X - g.Raio - 4; x <= g.X+g.Raio+4; x++ {
				if !m.Dentro(x, y) {
					continue
				}
				k := m.I(x, y)
				c := chao[k]
				if ocupados[k] || c == T.Agua || c == T.Areia || c == T.Terra || c == T.Tabua || c == T.Praca {
					continue
				}
				dist := math.Hypot(float64(x-g.X), float64(y-g.Y))
				if dist+(ruido(float64(x)/7, float64(y)/7)-0.5)*7 >= float64(g.Raio) {
					continue
				}
				t := T.Mata
				if ruido2(float64(x)/6, float64(y)/6) > 0.55 {
					t = T.Rocha
				}
				if t == T.Rocha && dist > 3 && ruido2(float64(x)/4.5, float64(y)/4.5) > 0.72 {
					t = T.Penhasco
				}
				chao[k] = t
				if bloqueiaChao(t) {
					m.Bloqueado[k] = 1
				} else {
					m.Bloqueado[k] = 0
				}
			}
		}
		trilha := func(destinoID string) {
			dest := lugar(destinoID)
			for _, k := range m.Caminho(g.X, g.Y, dest.X, dest.Y, 2) {
				x, y := k%lado, k/lado
				if chao[k] == T.Terra || chao[k] == T.Tabua {
					break
				}
				for _, pt := range [][2]int{{x, y}, {x + 1, y}} {
					if m.Livre(pt[0], pt[1]) {
						kk := m.I(pt[0], pt[1])
						if chao[kk] != T.Praca {
							chao[kk] = T.Terra
						}
					}
				}
			}
		}
		trilha("pinheiral")
		trilha("acampamento")
		alcance = m.alcancaveis()
		sorte = CriarSorteio(seed ^ 0x6707a)
		espalhar("grota", "arvore_brasa", 8, podeBloquear, true)
		espalhar("grota", "ferro", 8, podeBloquear, true)
		espalhar("grota", "prata_lua", 5, podeBloquear, true)
		povoar("grota", "urso", 8, 1, 0)
		povoar("grota", "rondante", 7, 1, 0)
	}

	for n := range VILAREJOS {
		v := &VILAREJOS[n]
		m.erguer(v.ID, v.Nome, v.Quem, v.Saudacao, AparenciaDe(uint32(900+n), v.Corpo), v.X, v.Y, n)
	}

	// Recursos do meio do caminho, níveis 14 a 19: postos por último e com sorteio próprio, para nada do que já
	// existe sair do lugar.
	alcance = m.alcancaveis()
	sorte = CriarSorteio(seed ^ 0x3a7c1)
	espalhar("bosque", "arvore_aroeira", 14, podeBloquear, true)
	espalhar("minas", "hulha", 13, podeBloquear, true)
	// A margem do brejo já é disputada pelo dourado: um cardume por vez, com mais tentativas.
	for k, antes := 0, len(m.Recursos); k < 40 && len(m.Recursos) < antes+7; k++ {
		espalhar("brejo", "cardume_tucunare", 1, margem, false)
	}
	espalhar("minas", "arnica", 14, podeBloquear, true)

	// Campo aberto expandido (faixas Leste x >= 160 e Sul y >= 160): sorteio próprio no fim da geração,
	// sem deslocar nada de 0..159. Inclui a 4ª faixa (dist >= 88 da vila) para o quadrante novo.
	alcance = m.alcancaveis()
	sorte = CriarSorteio(seed ^ 0xe9a192)
	faixasExp := []faixa{
		{42, []string{"rato", "gosma", "gosma"}, []string{"pinheiro", "erva_sol", "cobre", "carvalho"}},
		{62, []string{"aranha", "aranha", "lobo"}, []string{"carvalho"}},
		{88, []string{"aranha", "goblin", "lobo"}, []string{"arvore_brasa", "arvore_brasa", "carvalho"}},
		{999, []string{"esqueleto", "rondante", "caranguejo"}, []string{"arvore_brasa", "prata_lua", "flor_noturna"}},
	}
	bichosExp, plantasExp := 0, 0
	const metaBichosExp, metaPlantasExp = 25, 35 // somam aos 70/110 originais -> ~95 criaturas e ~145 nós
	for k := 0; k < 12000 && (bichosExp < metaBichosExp || plantasExp < metaPlantasExp); k++ {
		x := int(sorte() * float64(lado))
		y := int(sorte() * float64(lado))
		qual := sorte()
		if x < mapaLadoOriginal && y < mapaLadoOriginal {
			continue
		}
		d := math.Hypot(float64(x-80), float64(y-80))
		if d < 22 || !vago(x, y) {
			continue
		}
		perto := false
		for i := range REGIOES {
			l := &REGIOES[i]
			if math.Hypot(float64(l.X-x), float64(l.Y-y)) < float64(l.Raio)*1.15 {
				perto = true
				break
			}
		}
		if !perto {
			for i := range VILAREJOS {
				v := &VILAREJOS[i]
				if math.Hypot(float64(v.X-x), float64(v.Y-y)) < 12 {
					perto = true
					break
				}
			}
		}
		if perto {
			continue
		}
		var f *faixa
		for i := range faixasExp {
			if d < faixasExp[i].limite {
				f = &faixasExp[i]
				break
			}
		}
		if k%2 != 0 && bichosExp < metaBichosExp {
			m.Criaturas = append(m.Criaturas, PontoCriatura{Tipo: f.feras[int(qual*float64(len(f.feras)))], X: x, Y: y})
			bichosExp++
		} else if plantasExp < metaPlantasExp && podeBloquear(x, y) {
			m.Recursos = append(m.Recursos, PontoRecurso{Tipo: f.coisas[int(qual*float64(len(f.coisas)))], X: x, Y: y})
			m.Bloqueado[m.I(x, y)] = 1
			plantasExp++
		}
	}

	// Fenda do Sino (166, 162, raio 18, Nv 40-50): terreno basalto vitrificado (T.Fenda), lagoas minerais
	// na borda e povoamento com PRNG isolado no fim da geração, preservando 100% de 0..159.
	{
		f := lugar("fenda")
		ocupados := make(map[int]bool, len(m.Recursos)+len(m.Criaturas))
		for _, r := range m.Recursos {
			ocupados[m.I(r.X, r.Y)] = true
		}
		for _, c := range m.Criaturas {
			ocupados[m.I(c.X, c.Y)] = true
		}
		for y := f.Y - f.Raio - 4; y <= f.Y+f.Raio+4; y++ {
			for x := f.X - f.Raio - 4; x <= f.X+f.Raio+4; x++ {
				if !m.Dentro(x, y) {
					continue
				}
				k := m.I(x, y)
				c := chao[k]
				if ocupados[k] || c == T.Agua || c == T.Areia || c == T.Terra || c == T.Tabua || c == T.Praca || c == T.Casa || c == T.Muro {
					continue
				}
				dist := math.Hypot(float64(x-f.X), float64(y-f.Y))
				if dist+(ruido(float64(x)/7, float64(y)/7)-0.5)*7 >= float64(f.Raio) {
					continue
				}
				t := T.Fenda
				// Cristas esparsas de basalto no anel intermediário, deixando livre a arena central (dist <= 6) e a faixa externa.
				if dist > 6.5 && dist < 13 && (x >= mapaLadoOriginal || y >= mapaLadoOriginal) && ruido2(float64(x)/4.5, float64(y)/4.5) > 0.74 {
					t = T.Penhasco
				}
				chao[k] = t
				if bloqueiaChao(t) {
					m.Bloqueado[k] = 1
				} else {
					m.Bloqueado[k] = 0
				}
			}
		}
		// Duas lagoas minerais na borda sul/sudeste da Fenda (dist > 13, fora de 0..159) para cardume_eco.
		lagoaMineral := func(cx, cy, rx, ry int) {
			for y := cy - ry - 2; y <= cy+ry+2; y++ {
				for x := cx - rx - 2; x <= cx+rx+2; x++ {
					if !m.Dentro(x, y) || (x < mapaLadoOriginal && y < mapaLadoOriginal) {
						continue
					}
					k := m.I(x, y)
					if ocupados[k] || chao[k] == T.Terra || chao[k] == T.Tabua || chao[k] == T.Praca || chao[k] == T.Casa {
						continue
					}
					d := math.Hypot(float64(x-cx)/float64(rx), float64(y-cy)/float64(ry)) + (ruido(float64(x)/4, float64(y)/4)-0.5)*0.3
					if d < 1 {
						chao[k] = T.Agua
						m.Bloqueado[k] = 1
					} else if d < 1.35 && chao[k] != T.Agua {
						chao[k] = T.Fenda
						m.Bloqueado[k] = 0
					}
				}
			}
		}
		lagoaMineral(156, 174, 4, 3)
		lagoaMineral(177, 173, 4, 3)

		// Estrada ligando Ruínas de Cinza à Fenda do Sino.
		ru := lugar("ruinas")
		for _, k := range m.Caminho(f.X, f.Y, ru.X, ru.Y, 2) {
			x, y := k%lado, k/lado
			if chao[k] == T.Terra || chao[k] == T.Tabua {
				break
			}
			for _, pt := range [][2]int{{x, y}, {x + 1, y}} {
				if m.Livre(pt[0], pt[1]) {
					kk := m.I(pt[0], pt[1])
					if !ocupados[kk] && chao[kk] != T.Praca {
						chao[kk] = T.Terra
					}
				}
			}
		}

		alcance = m.alcancaveis()
		sorte = CriarSorteio(seed ^ 0xf34da5)
		naBordaFenda := func(x, y int) bool {
			return podeBloquear(x, y) && (x >= mapaLadoOriginal || y >= mapaLadoOriginal) && math.Hypot(float64(x-f.X), float64(y-f.Y)) > 13
		}
		margemFenda := func(x, y int) bool {
			return (x >= mapaLadoOriginal || y >= mapaLadoOriginal) && math.Hypot(float64(x-f.X), float64(y-f.Y)) > 13 && margem(x, y)
		}
		espalhar("fenda", "arvore_sino", 16, naBordaFenda, true)
		espalhar("fenda", "ecolita", 13, naBordaFenda, true)
		for k, antes := 0, len(m.Recursos); k < 60 && len(m.Recursos) < antes+8; k++ {
			espalhar("fenda", "cardume_eco", 1, margemFenda, false)
		}
		espalhar("fenda", "flor_eco", 16, naBordaFenda, true)

		// Povoamento: Cão-de-cinza no anel intermediário (alcançável pela invocação do chefe dentro de COLEIRA-1),
		// Colosso do Sino mais ao largo e o chefe Eco do Sino no centro.
		povoar("fenda", "cao_cinza", 7, 0.58, 8)
		povoar("fenda", "colosso_sino", 6, 1, 10)
		povoar("fenda", "eco_sino", 1, 0.15, 0)
	}

	// Um recurso posto depois pode ter cercado alguém: ninguém nasce onde não se chega.
	fim := m.alcancaveis()
	novas := make([]PontoCriatura, 0, len(m.Criaturas))
	for _, c := range m.Criaturas {
		if fim[m.I(c.X, c.Y)] == 1 {
			novas = append(novas, c)
		}
	}
	m.Criaturas = novas
}

// erguer abre uma clareira para o vilarejo, com casas, quadro e uma trilha até a estrada mais próxima no rumo da vila. Não usa sorteio: o resto do vale fica como está.
func (m *Mapa) erguer(id, nome, quem, saudacao string, aparencia Aparencia, cx, cy, n int) {
	chao, bloqueado := m.Chao, m.Bloqueado
	longe := func(p Ponto) float64 {
		return math.Hypot(float64(p.X-cx), float64(p.Y-cy))
	}
	recs := make([]PontoRecurso, 0, len(m.Recursos))
	for _, r := range m.Recursos {
		if longe(Ponto{X: r.X, Y: r.Y}) > 8 {
			recs = append(recs, r)
			continue
		}
		k := m.I(r.X, r.Y)
		if bloqueiaChao(chao[k]) {
			bloqueado[k] = 1
		} else {
			bloqueado[k] = 0
		}
	}
	m.Recursos = recs
	crias := make([]PontoCriatura, 0, len(m.Criaturas))
	for _, c := range m.Criaturas {
		if longe(Ponto{X: c.X, Y: c.Y}) > 11 {
			crias = append(crias, c)
		}
	}
	m.Criaturas = crias
	for y := cy - 8; y <= cy+8; y++ {
		for x := cx - 8; x <= cx+8; x++ {
			d := math.Hypot(float64(x-cx), float64(y-cy))
			k := m.I(x, y)
			if d > 7.5 {
				continue
			}
			if math.Hypot(float64(x-cx)/1.3, float64(y-cy)) < 2.6 {
				chao[k] = T.Praca
			} else if bloqueiaChao(chao[k]) {
				chao[k] = T.Relva
			}
			bloqueado[k] = 0
		}
	}
	casa := func(x, y, l, a, cor int) {
		m.Casas = append(m.Casas, Casa{X: x, Y: y, L: l, A: a, Cor: cor % 3})
		for j := y; j < y+a; j++ {
			for i := x; i < x+l; i++ {
				chao[m.I(i, j)] = T.Casa
				bloqueado[m.I(i, j)] = 1
			}
		}
	}
	terceira := cx + 3
	if n%2 != 0 {
		terceira = cx - 6
	}
	casa(cx-6, cy-4, 4, 3, n)
	casa(cx+3, cy-4, 4, 3, n+1)
	casa(terceira, cy+2, 4, 3, n+2)
	if o, ok := OBRAS_VILAREJO[id]; ok {
		m.Casas[len(m.Casas)-3+o.Casa].Obra = o.Obra
	}
	for _, k := range m.Caminho(cx, cy+1, m.Nascimento.X, m.Nascimento.Y, 3) {
		x, y := k%m.Lado, k/m.Lado
		if chao[k] == T.Terra || chao[k] == T.Tabua {
			break
		}
		for _, c := range [][2]int{{x, y}, {x + 1, y}} {
			if m.Livre(c[0], c[1]) {
				kk := m.I(c[0], c[1])
				if chao[kk] != T.Praca {
					chao[kk] = T.Terra
				}
			}
		}
	}
	por := func(e Estrutura) {
		m.Estruturas = append(m.Estruturas, e)
		bloqueado[m.I(e.X, e.Y)] = 1
	}
	por(Estrutura{ID: "e_quadro_" + id, Tipo: "quadro", Nome: "Contratos: " + nome, X: cx, Y: cy - 2, Quadro: id})
	por(Estrutura{ID: "e_encarregado_" + id, Tipo: "encarregado", Nome: quem, X: cx + 1, Y: cy - 2, Quadro: id, Aparencia: aparencia, Servico: "quadro", Papel: "Cuida do quadro", Saudacao: saudacao})
}

func (m *Mapa) alcancaveis() []uint8 {
	v := make([]uint8, m.Lado*m.Lado)
	ini := m.I(m.Nascimento.X, m.Nascimento.Y)
	fila := []int{ini}
	v[ini] = 1
	for len(fila) > 0 {
		k := fila[len(fila)-1]
		fila = fila[:len(fila)-1]
		x, y := k%m.Lado, k/m.Lado
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, ny := x+d[0], y+d[1]
			if m.Livre(nx, ny) {
				q := m.I(nx, ny)
				if v[q] == 0 {
					v[q] = 1
					fila = append(fila, q)
				}
			}
		}
	}
	return v
}

// LinhaLivre: há linha de visão entre duas casas? Paredes, árvores e pedras barram; água não.
func (m *Mapa) LinhaLivre(ax, ay, bx, by int) bool {
	n := absInt(bx - ax)
	if v := absInt(by - ay); v > n {
		n = v
	}
	for k := 1; k < n; k++ {
		i := m.I(
			jsRound(float64(ax)+(float64(bx-ax)*float64(k))/float64(n)),
			jsRound(float64(ay)+(float64(by-ay)*float64(k))/float64(n)),
		)
		if i >= 0 && i < len(m.Bloqueado) && m.Bloqueado[i] != 0 && m.Chao[i] != T.Agua {
			return false
		}
	}
	return true
}

// PodePasso: um passo é válido se o destino é livre e a diagonal não corta quina.
func (m *Mapa) PodePasso(x, y, dx, dy int) bool {
	if !m.Livre(x+dx, y+dy) {
		return false
	}
	return dx == 0 || dy == 0 || (m.Livre(x+dx, y) && m.Livre(x, y+dy))
}

// semSaida responde na hora quando o destino não se alcança a pé.
func (m *Mapa) semSaida(ax, ay, bx, by, dist int) bool {
	if len(m.alcance) == 0 || m.alcance[m.I(ax, ay)] == 0 {
		return false
	}
	for y := by - dist; y <= by+dist; y++ {
		for x := bx - dist; x <= bx+dist; x++ {
			if m.Dentro(x, y) && m.alcance[m.I(x, y)] != 0 {
				return false
			}
		}
	}
	return true
}

// Caminho é o A* em 8 direções. Para quando chega a `dist` casas do alvo. Devolve índices, ou nil.
func (m *Mapa) Caminho(ax, ay, bx, by int, dist ...int) []int {
	d := 0
	if len(dist) > 0 {
		d = dist[0]
	}
	return m.CaminhoComPerigo(ax, ay, bx, by, d, nil, false)
}

// CaminhoComPerigo é o A* em 8 direções evitando casas marcadas em `perigo`.
// Com `rigido`, não entra nelas (exceto se já partir do perigo); sem ele, aplica custo extra.
// Cada casa é expandida no máximo uma vez: o pior caso é o número de casas do mapa.
func (m *Mapa) CaminhoComPerigo(ax, ay, bx, by, dist int, perigo []uint8, rigido bool) []int {
	perto := func(x, y int) bool {
		dx, dy := absInt(x-bx), absInt(y-by)
		if dy > dx {
			dx = dy
		}
		return dx <= dist
	}
	if perto(ax, ay) {
		return []int{}
	}
	if m.semSaida(ax, ay, bx, by, dist) {
		return nil
	}
	lado := m.Lado
	custo, veio, visto := m.custo, m.veio, m.visto
	if len(m.fechado) != len(visto) {
		m.fechado = make([]uint32, len(visto))
	}
	fechado := m.fechado
	m.rodada++
	if m.rodada == 0 {
		clear(visto)
		clear(fechado)
		m.rodada = 1
	}
	r := m.rodada
	h := func(x, y int) float64 {
		dx, dy := absInt(x-bx), absInt(y-by)
		mx, mn := float64(dx), float64(dy)
		if mn > mx {
			mx, mn = mn, mx
		}
		return mx + float64(0.414*mn)
	}
	nos := m.heapNos[:0]
	pri := m.heapPri[:0]
	por := func(k int, p float64) {
		i := len(nos)
		nos = append(nos, k)
		pri = append(pri, p)
		for i > 0 {
			j := (i - 1) >> 1
			if pri[j] <= p {
				break
			}
			nos[i] = nos[j]
			pri[i] = pri[j]
			i = j
		}
		nos[i] = k
		pri[i] = p
	}
	tirar := func() int {
		topo := nos[0]
		k := nos[len(nos)-1]
		nos = nos[:len(nos)-1]
		p := pri[len(pri)-1]
		pri = pri[:len(pri)-1]
		n := len(nos)
		if n > 0 {
			i := 0
			for {
				f := 2*i + 1
				if f >= n {
					break
				}
				if f+1 < n && pri[f+1] < pri[f] {
					f++
				}
				if pri[f] >= p {
					break
				}
				nos[i] = nos[f]
				pri[i] = pri[f]
				i = f
			}
			nos[i] = k
			pri[i] = p
		}
		return topo
	}
	defer func() {
		m.heapNos = nos[:0]
		m.heapPri = pri[:0]
	}()
	ini := m.I(ax, ay)
	proibe := rigido && !(len(perigo) > ini && perigo[ini] != 0)
	custo[ini] = 0
	visto[ini] = r
	veio[ini] = -1
	por(ini, h(ax, ay))
	for len(nos) > 0 {
		k := tirar()
		if fechado[k] == r {
			continue
		}
		fechado[k] = r
		x, y := k%lado, k/lado
		if perto(x, y) {
			c := make([]int, 0, 16)
			for q := k; q != ini; q = int(veio[q]) {
				c = append(c, q)
			}
			for i, j := 0, len(c)-1; i < j; i, j = i+1, j-1 {
				c[i], c[j] = c[j], c[i]
			}
			return c
		}
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if (dx == 0 && dy == 0) || !m.PodePasso(x, y, dx, dy) {
					continue
				}
				q := m.I(x+dx, y+dy)
				if fechado[q] == r {
					continue
				}
				ruim := len(perigo) > q && perigo[q] != 0
				if ruim && proibe {
					continue
				}
				g := float64(custo[k]) + 1
				if dx != 0 && dy != 0 {
					g = float64(custo[k]) + 1.414
				}
				if ruim {
					g += 8
				}
				if visto[q] == r && float64(custo[q]) <= g+1e-4 {
					continue
				}
				visto[q] = r
				custo[q] = float32(g)
				veio[q] = int32(k)
				por(q, g+h(x+dx, y+dy))
			}
		}
	}
	return nil
}
