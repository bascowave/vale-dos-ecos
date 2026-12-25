// Listas de classificação do vale. Só leem o que os personagens já guardam; nada
// aqui altera o jogo. Porte de src/ranking.ts.

package jogo

import "sort"

// MODOS são os nomes dos modos de controle, como aparecem na interface.
var MODOS = map[string]string{"h": "Manual", "r": "Rotina", "a": "Agente de IA"}

// ordemModos é a ordem de MODOS (o TS usa a ordem de declaração).
var ordemModos = []string{"h", "r", "a"}

// CHEFES são as criaturas chefe do vale, na ordem de CRIATURAS.
var CHEFES = montarChefes()

func montarChefes() []string {
	chefes := []string{}
	for _, id := range ordemCriaturas {
		if CRIATURAS[id].Chefe {
			chefes = append(chefes, id)
		}
	}
	return chefes
}

// LISTAS são as classificações disponíveis: geral, cada perícia e cada chefe.
var LISTAS = montarListas()

func montarListas() []string {
	listas := []string{"geral"}
	listas = append(listas, ordemPericias...)
	listas = append(listas, CHEFES...)
	return listas
}

// Concorrente é o recorte de DadosPersonagem de que a classificação precisa.
type Concorrente struct {
	ID       int64
	Nome     string
	XP       map[Pericia]int
	XpModo   XpPorModo
	Historia *HistoriaDeVida
}

// ConcorrenteDe extrai o recorte de classificação de um personagem salvo.
func ConcorrenteDe(d *DadosPersonagem) Concorrente {
	return Concorrente{ID: d.ID, Nome: d.Nome, XP: d.XP, XpModo: d.XpModo, Historia: d.Historia}
}

// Posicao é uma linha da classificação. `valor` ordena a lista; `xp` desempata
// (nas listas de chefe não há experiência).
type Posicao struct {
	ID    int64  `json:"id"`
	Pos   int    `json:"pos"`
	Nome  string `json:"nome"`
	Valor int    `json:"valor"`
	XP    int    `json:"xp"`
}

func contemTexto(lista []string, s string) bool {
	for _, x := range lista {
		if x == s {
			return true
		}
	}
	return false
}

// Classificar ordena todo mundo em uma lista. Com `modo`, vale só a experiência
// ganha naquele modo: o nível mostrado é o que ela daria sozinha. Abates de chefe
// não são separados por modo. Quem ainda não pontuou fica de fora.
func Classificar(todos []Concorrente, lista string, modo ...Modo) []Posicao {
	chefe := contemTexto(CHEFES, lista)
	var m Modo
	if len(modo) > 0 {
		m = modo[0]
	}
	todas := make([]Posicao, 0, len(todos))
	for _, d := range todos {
		p := Posicao{ID: d.ID, Pos: 0, Nome: d.Nome}
		if chefe {
			if d.Historia != nil {
				p.Valor = d.Historia.Abates[lista]
			}
			p.XP = 0
			todas = append(todas, p)
			continue
		}
		xp := d.XP
		if m != "" {
			if x := d.XpModo[m]; x != nil {
				xp = x
			} else {
				xp = map[Pericia]int{}
			}
		}
		if lista != "geral" {
			v := xp[Pericia(lista)]
			p.Valor = NivelDoXp(v)
			p.XP = v
		} else {
			p.Valor = SomaDosNiveis(xp)
			total := 0
			for _, v := range xp {
				total += v
			}
			p.XP = total
		}
		todas = append(todas, p)
	}

	filtradas := todas[:0]
	for _, p := range todas {
		if chefe {
			if p.Valor > 0 {
				filtradas = append(filtradas, p)
			}
		} else if p.XP > 0 {
			filtradas = append(filtradas, p)
		}
	}

	sort.SliceStable(filtradas, func(i, j int) bool {
		a, b := filtradas[i], filtradas[j]
		if a.Valor != b.Valor {
			return a.Valor > b.Valor
		}
		if a.XP != b.XP {
			return a.XP > b.XP
		}
		return a.ID < b.ID
	})

	// empate divide a posição
	for i := range filtradas {
		if i > 0 && filtradas[i-1].Valor == filtradas[i].Valor && filtradas[i-1].XP == filtradas[i].XP {
			filtradas[i].Pos = filtradas[i-1].Pos
		} else {
			filtradas[i].Pos = i + 1
		}
	}
	return filtradas
}

// MesclarConcorrentesVivos sobrepõe os dados vivos de m.Jogadores sobre a lista lida
// de Banco.ConcorrentesRapido() (fora de m.mu) e remove moradores. Chamar com m.mu tomado.
func (m *Mundo) MesclarConcorrentesVivos(base []Concorrente) []Concorrente {
	out := make([]Concorrente, 0, len(base))
	vistos := make(map[int64]bool, len(base))
	for _, c := range base {
		if m.Moradores[c.ID] {
			continue
		}
		vistos[c.ID] = true
		if j := m.Jogadores[c.ID]; j != nil {
			out = append(out, Concorrente{
				ID:       j.D.ID,
				Nome:     j.D.Nome,
				XP:       clonarXP(j.D.XP),
				XpModo:   clonarXpModo(j.D.XpModo),
				Historia: clonarHistoria(j.D.Historia),
			})
		} else {
			out = append(out, c)
		}
	}
	for id, j := range m.Jogadores {
		if m.Moradores[id] || vistos[id] {
			continue
		}
		out = append(out, Concorrente{
			ID:       j.D.ID,
			Nome:     j.D.Nome,
			XP:       clonarXP(j.D.XP),
			XpModo:   clonarXpModo(j.D.XpModo),
			Historia: clonarHistoria(j.D.Historia),
		})
	}
	return out
}

// SnapshotMoradores devolve uma cópia leve de (m.Agora, m.Moradores) para consultas RO fora de m.mu.
func (m *Mundo) SnapshotMoradores() (int64, map[int64]bool) {
	cp := make(map[int64]bool, len(m.Moradores))
	for id, ok := range m.Moradores {
		if ok {
			cp[id] = true
		}
	}
	return m.Agora, cp
}
