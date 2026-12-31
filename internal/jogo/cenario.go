package jogo

import (
	"math"
	"strings"
)

// Enfeite é uma árvore ou um objeto grande do cenário: não se coleta nem se usa, mas ocupa lugar.
// X, Y é a casa da base; as peças largas ocupam também a casa à direita. O desenho fica em web/cenario.js.
type Enfeite struct {
	Peca string `json:"p"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
}

// LARGAS são as peças que ocupam duas casas.
var LARGAS = map[string]bool{
	"pedregulho": true, "tronco_caido": true, "poco": true, "barraca": true,
	"barco": true, "arco_ruina": true, "cristais_estelita": true, "monte_feno": true,
	"fachada_queimada": true, "fachada_caida": true,
	"carroca": true, "carroca_lona": true, "mula": true,
	"escora": true, "escora_brotada": true,
	"tenda_couro": true, "tenda_lona": true, "tenda_barco": true, "tenda_ossos": true, "tenda_galhos": true,
}

type plantio struct {
	lugar   string
	peca    string
	quantos int
}

// PLANTIO diz quantas peças cada lugar recebe. Mudar aqui não desloca recursos nem criaturas.
var PLANTIO = []plantio{
	{"vila", "poco", 1}, {"vila", "ipe_rosa", 4}, {"vila", "lampiao", 4},
	{"prado", "monte_feno", 3}, {"prado", "macieira", 7},
	{"pinheiral", "barraca", 2}, {"pinheiral", "pinheiro_alto", 9},
	{"pedreira", "pedregulho", 5},
	{"lago", "salgueiro", 4},
	{"bosque", "tronco_caido", 4}, {"bosque", "carvalho_anciao", 4}, {"bosque", "betula", 8},
	{"brejo", "salgueiro", 6}, {"brejo", "arvore_seca", 2}, {"brejo", "juncos", 9},
	{"grota", "pedregulho", 2}, {"grota", "betula", 3},
	{"minas", "cristais_estelita", 3}, {"minas", "pedregulho", 3}, {"minas", "tocha", 6},
	{"ruinas", "arco_ruina", 4}, {"ruinas", "coluna", 5}, {"ruinas", "coluna_quebrada", 6}, {"ruinas", "estandarte", 3}, {"ruinas", "arvore_seca", 4},
	{"costa", "barco", 2}, {"costa", "mastro_partido", 3}, {"costa", "coqueiro", 8},
	{"picos", "pedregulho", 2}, {"picos", "pinheiro_nevado", 11},
}

// RENQUES são as casas que sobraram das ruas das ruínas, todas iguais: primeiro as coladas, depois as que ficaram sozinhas.
var RENQUES = [][]string{
	{"fachada_queimada", "fachada_caida", "fachada_queimada"},
	{"fachada_queimada", "fachada_caida", "fachada_queimada"},
	{"fachada_queimada", "fachada_caida", "fachada_queimada"},
	{"fachada_queimada"}, {"fachada_caida"}, {"fachada_queimada"}, {"fachada_queimada"},
}

// porVilarejo é o que cada vilarejo ganha, se couber entre as casas.
var porVilarejo = []string{"poco", "macieira", "ipe_rosa", "lampiao"}

// COBERTURA dá a um vilarejo o chão que é só dele, até o raio dado em casas, e troca as árvores que não são dali.
// Com raio zero, o chão fica como está e só as árvores mudam.
// Cada troca é de uma casa por uma casa, então não muda o sorteio.
var COBERTURA = map[string]struct {
	Chao  uint8
	Raio  float64
	Troca map[string]string
}{
	"abrigo":         {T.Neve, 10.5, map[string]string{"macieira": "pinheiro_nevado", "ipe_rosa": "pinheiro_nevado"}},
	"ladeira":        {T.Rocha, 9.5, map[string]string{"macieira": "betula", "ipe_rosa": "lampiao"}},
	"porteira":       {Troca: map[string]string{"macieira": "pinheiro_alto", "ipe_rosa": "pinheiro_alto"}},
	"pouso":          {T.Terra, 8, map[string]string{"macieira": "arvore_seca", "ipe_rosa": "lampiao"}},
	"fundicao_velha": {T.Rocha, 8.5, map[string]string{"macieira": "arvore_seca", "ipe_rosa": "lampiao"}},
}

// casasDe devolve as casas que a peça ocupa.
func (e Enfeite) casasDe() []Ponto {
	c := []Ponto{{X: e.X, Y: e.Y}}
	if LARGAS[e.Peca] {
		c = append(c, Ponto{X: e.X + 1, Y: e.Y})
	}
	return c
}

// plantar põe as peças grandes com o mapa já pronto e com sorteio próprio: o resto do vale fica como está.
// Em volta de cada uma sobra sempre uma casa livre, então nenhuma fecha passagem.
func (m *Mapa) plantar(seed uint32) {
	sorte := CriarSorteio(seed ^ 0xce7a10)
	alcance := m.alcancaveis()
	reservado := make([]bool, len(m.Chao)) // onde nasce bicho, onde se atende e onde há evento
	reservar := func(x, y, r int) {
		for b := -r; b <= r; b++ {
			for a := -r; a <= r; a++ {
				if m.Dentro(x+a, y+b) {
					reservado[m.I(x+a, y+b)] = true
				}
			}
		}
	}
	for _, c := range m.Criaturas {
		reservar(c.X, c.Y, 1)
	}
	for _, e := range m.Estruturas {
		reservar(e.X, e.Y, 2)
	}
	for _, p := range lugarDosPontos {
		reservar(p.X, p.Y, 3)
	}
	for _, l := range LUGARES {
		reservar(l.X, l.Y, 2)
	}
	naTerra := false // só o acampamento, que é todo de terra batida, aceita peça nesse chão
	cabe := func(e Enfeite) bool {
		for _, c := range e.casasDe() {
			if !m.Dentro(c.X, c.Y) || reservado[m.I(c.X, c.Y)] || alcance[m.I(c.X, c.Y)] == 0 {
				return false
			}
			if t := m.Chao[m.I(c.X, c.Y)]; t == T.Terra && !naTerra || t == T.Tabua || t == T.Praca {
				return false
			}
			for b := -1; b <= 1; b++ {
				for a := -1; a <= 1; a++ {
					if !m.Livre(c.X+a, c.Y+b) {
						return false
					}
				}
			}
		}
		return true
	}
	por := func(l *Lugar, peca string, quantos int) {
		postos := 0
		for k := 0; k < quantos*120 && postos < quantos; k++ {
			ang := sorte() * math.Pi * 2
			d := math.Sqrt(sorte()) * float64(l.Raio)
			e := Enfeite{Peca: peca, X: jsRound(float64(l.X) + float64(math.Cos(ang)*d)), Y: jsRound(float64(l.Y) + float64(math.Sin(ang)*d))}
			if !cabe(e) {
				continue
			}
			m.Cenario = append(m.Cenario, e)
			for _, c := range e.casasDe() {
				m.Bloqueado[m.I(c.X, c.Y)] = 1
			}
			postos++
		}
	}
	for _, p := range PLANTIO {
		for i := range LUGARES {
			if LUGARES[i].ID == p.lugar {
				por(&LUGARES[i], p.peca, p.quantos)
			}
		}
	}
	for i := range LUGARES {
		if LUGARES[i].Vilarejo {
			for _, peca := range porVilarejo {
				if troca, ok := COBERTURA[LUGARES[i].ID].Troca[peca]; ok {
					peca = troca
				}
				por(&LUGARES[i], peca, 1)
			}
		}
	}
	// Peça escondida atrás de uma construção vai para a casa livre mais próxima. Fica para o fim para não mexer no sorteio das outras.
	for i, e := range m.Cenario {
		if !m.atrasDeObra(e) {
			continue
		}
		for _, c := range e.casasDe() {
			m.Bloqueado[m.I(c.X, c.Y)] = 0
		}
		melhor, perto := e, math.Inf(1)
		for b := -8; b <= 8; b++ {
			for a := -8; a <= 8; a++ {
				q := Enfeite{Peca: e.Peca, X: e.X + a, Y: e.Y + b}
				if d := math.Hypot(float64(a), float64(b)); d < perto && !m.atrasDeObra(q) && cabe(q) {
					melhor, perto = q, d
				}
			}
		}
		m.Cenario[i] = melhor
		for _, c := range melhor.casasDe() {
			m.Bloqueado[m.I(c.X, c.Y)] = 1
		}
	}
	m.cercar()
	m.hospedar(cabe)
	m.fixar(ESCORAS, cabe)
	m.fixar(LAMPIOES, cabe)
	naTerra = true
	m.fixar(TENDAS, cabe)
	naTerra = false
	// Peças de cenário da Fenda do Sino: sorteio próprio antes dos renques, sem deslocar o resto do vale.
	for i := range LUGARES {
		if LUGARES[i].ID == "fenda" {
			sorteFenda := CriarSorteio(seed ^ 0xf34da9)
			porFenda := func(peca string, quantos int) {
				postos := 0
				for k := 0; k < quantos*120 && postos < quantos; k++ {
					ang := sorteFenda() * math.Pi * 2
					d := math.Sqrt(sorteFenda()) * float64(LUGARES[i].Raio)
					if d < 5.5 {
						continue
					}
					e := Enfeite{Peca: peca, X: jsRound(float64(LUGARES[i].X) + float64(math.Cos(ang)*d)), Y: jsRound(float64(LUGARES[i].Y) + float64(math.Sin(ang)*d))}
					if !cabe(e) || m.Chao[m.I(e.X, e.Y)] != T.Fenda {
						continue
					}
					m.Cenario = append(m.Cenario, e)
					for _, c := range e.casasDe() {
						m.Bloqueado[m.I(c.X, c.Y)] = 1
					}
					postos++
				}
			}
			porFenda("cristais_estelita", 4)
			porFenda("coluna_quebrada", 4)
			porFenda("tocha", 4)
			break
		}
	}
	m.plantarRenques(seed, cabe)
}

// PORTEIRA é a casa do poste esquerdo da porteira de Gaspar. A passagem são as duas casas à direita dele, por onde a trilha desce.
var PORTEIRA = Ponto{X: 60, Y: 63}

// cercar põe a cerca da Porteira, de um lado e do outro da passagem. As pontas ficam abertas: ela não fecha nada, só mostra por onde se entra.
func (m *Mapa) cercar() {
	for x := PORTEIRA.X - 6; x <= PORTEIRA.X+10; x++ {
		if x == PORTEIRA.X+1 || x == PORTEIRA.X+2 || !m.Livre(x, PORTEIRA.Y) {
			continue
		}
		m.Cenario = append(m.Cenario, Enfeite{Peca: "cerca", X: x, Y: PORTEIRA.Y})
		m.Bloqueado[m.I(x, PORTEIRA.Y)] = 1
	}
}

// TROPA é o que os tropeiros deixam no pátio do Pouso Seco.
var TROPA = []Enfeite{{"carroca_lona", 113, 130}, {"carroca", 98, 131}, {"carroca_lona", 108, 137}, {"mula", 101, 130}}

// ESCORAS são os pórticos de pau-brasa que sobraram da passagem dos tropeiros, na Grota da Bruma. As mais perto do
// Covil das Raízes já brotaram.
var ESCORAS = []Enfeite{
	{"escora", 20, 83}, {"escora", 28, 84}, {"escora", 20, 89}, {"escora", 13, 96},
	{"escora_brotada", 25, 96}, {"escora_brotada", 26, 105}, {"escora_brotada", 20, 106},
}

// LAMPIOES são os que alguém deixou pela subida dos Picos do Inverno: todos iguais, de quatro em quatro casas, e apagados.
var LAMPIOES = []Enfeite{
	{"lampiao_apagado", 30, 37}, {"lampiao_apagado", 35, 37}, {"lampiao_apagado", 31, 33},
	{"lampiao_apagado", 30, 29}, {"lampiao_apagado", 34, 29}, {"lampiao_apagado", 30, 20},
	{"lampiao_apagado", 34, 21}, {"lampiao_apagado", 30, 16}, {"lampiao_apagado", 34, 16},
}

// TENDAS são as do Acampamento Goblin. Cada uma é de um material e de um jeito, e nenhuma fica em fila com outra.
var TENDAS = []Enfeite{
	{"tenda_couro", 33, 120}, {"tenda_lona", 43, 117}, {"tenda_barco", 45, 126}, {"tenda_ossos", 38, 131}, {"tenda_galhos", 29, 129},
}

// fixar põe peças de lugar certo, depois do sorteio das outras, para não mudar o lugar de nenhuma.
func (m *Mapa) fixar(pecas []Enfeite, cabe func(Enfeite) bool) {
	for _, e := range pecas {
		if !cabe(e) {
			continue
		}
		m.Cenario = append(m.Cenario, e)
		for _, c := range e.casasDe() {
			m.Bloqueado[m.I(c.X, c.Y)] = 1
		}
	}
}

// hospedar estica a estalagem do Pouso Seco duas casas para o oeste, por cima da pedra que já fechava ali, e põe a
// tropa no pátio. Vem depois do sorteio das outras peças, para não mudar o lugar de nenhuma.
func (m *Mapa) hospedar(cabe func(Enfeite) bool) {
	for i := range m.Casas {
		c := &m.Casas[i]
		if c.Obra != "estalagem" {
			continue
		}
		c.X, c.L = c.X-2, c.L+2
		for y := c.Y; y < c.Y+c.A; y++ {
			for x := c.X; x < c.X+c.L; x++ {
				m.Chao[m.I(x, y)] = T.Casa
				m.Bloqueado[m.I(x, y)] = 1
			}
		}
	}
	m.fixar(TROPA, cabe)
}

// plantarRenques põe os renques de fachadas nas ruínas, longe de onde o chefe luta. Tem sorteio próprio e vem por
// último, para não mudar o lugar de nenhuma outra peça.
func (m *Mapa) plantarRenques(seed uint32, cabe func(Enfeite) bool) {
	var ruinas *Lugar
	for i := range LUGARES {
		if LUGARES[i].ID == "ruinas" {
			ruinas = &LUGARES[i]
		}
	}
	sorte := CriarSorteio(seed ^ 0x7e2075)
	livre := func(x, y int) bool {
		for _, c := range m.Criaturas {
			if c.Tipo == "guardiao" && math.Hypot(float64(c.X-x), float64(c.Y-y)) < 8 {
				return false
			}
		}
		for _, e := range m.Cenario { // um renque não encosta em outro, nem por trás
			if strings.HasPrefix(e.Peca, "fachada") && absInt(e.X-x) < 4 && absInt(e.Y-y) < 5 {
				return false
			}
		}
		for a := 0; a < 2; a++ { // só no chão da cidade
			if m.Chao[m.I(x+a, y)] != T.Ruina || m.Chao[m.I(x+a, y+1)] != T.Ruina {
				return false
			}
		}
		// A fachada tem três casas de altura: atrás dela não pode nascer nem ficar nada que se procure.
		for b := 1; b <= 3; b++ {
			for a := 0; a < 2; a++ {
				if !m.Livre(x+a, y-b) {
					return false
				}
				for _, c := range m.Criaturas {
					if c.X == x+a && c.Y == y-b {
						return false
					}
				}
			}
		}
		return true
	}
	postos := 0
	for k := 0; k < 12000 && postos < len(RENQUES); k++ {
		renque := RENQUES[postos]
		ang, d := sorte()*math.Pi*2, math.Sqrt(sorte())*float64(ruinas.Raio)
		x, y := jsRound(float64(ruinas.X)+float64(math.Cos(ang)*d)), jsRound(float64(ruinas.Y)+float64(math.Sin(ang)*d))
		grupo := make([]Enfeite, len(renque))
		ok := true
		for i, peca := range renque {
			grupo[i] = Enfeite{Peca: peca, X: x + i*2, Y: y}
			ok = ok && cabe(grupo[i]) && livre(x+i*2, y)
		}
		if !ok {
			continue
		}
		for _, e := range grupo {
			m.Cenario = append(m.Cenario, e)
			for _, c := range e.casasDe() {
				m.Bloqueado[m.I(c.X, c.Y)] = 1
			}
		}
		postos++
	}
}

// cobrir troca o chão em volta dos vilarejos de COBERTURA, com a borda irregular. Vem depois de tudo e só muda a cor
// do chão: onde se anda, os recursos e as criaturas ficam como estavam.
func (m *Mapa) cobrir(seed uint32) {
	ruido := criarRuido(seed ^ 0x4e7e)
	for _, l := range LUGARES {
		c, ok := COBERTURA[l.ID]
		if !ok || c.Raio == 0 {
			continue
		}
		alcance := int(c.Raio) + 3
		for y := l.Y - alcance; y <= l.Y+alcance; y++ {
			for x := l.X - alcance; x <= l.X+alcance; x++ {
				if !m.Dentro(x, y) {
					continue
				}
				k := m.I(x, y)
				d := math.Hypot(float64(x-l.X), float64(y-l.Y)) + (ruido(float64(x)/2.5, float64(y)/2.5)-0.5)*5
				if t := m.Chao[k]; d < c.Raio && (t == T.Relva || t == T.Mata) {
					m.Chao[k] = c.Chao
				}
			}
		}
	}
}

// atrasDeObra: a peça some atrás de uma construção com desenho próprio? Elas passam até três casas do próprio chão.
func (m *Mapa) atrasDeObra(e Enfeite) bool {
	for _, c := range m.Casas {
		for _, p := range e.casasDe() {
			if c.Obra != "" && p.X >= c.X && p.X < c.X+c.L && p.Y >= c.Y-3 && p.Y < c.Y {
				return true
			}
		}
	}
	return false
}
