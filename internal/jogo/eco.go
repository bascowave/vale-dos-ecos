// Pontos de Eco: semana, faixas e a conta do ranking. Só contas puras; quem grava é o motor de eventos.
package jogo

import (
	"math"
	"sort"
	"strings"
)

const (
	ecoDiaMs     int64 = 86_400_000
	ecoSemanaMs  int64 = 7 * ecoDiaMs
	ecoSegundaMs int64 = 4*ecoDiaMs + HORA_DOS_QUADROS
	// MELHORES é o limite de melhores participações por categoria na semana.
	MELHORES = 3
)

// SemanaDe devolve o índice da semana de um timestamp (vira segunda às 6h UTC).
func SemanaDe(t int64) int {
	return int(math.Floor(float64(t-ecoSegundaMs) / float64(ecoSemanaMs)))
}

// InicioDaSemana devolve o início em ms UTC da semana informada.
func InicioDaSemana(s int) int64 {
	return int64(s)*ecoSemanaMs + ecoSegundaMs
}

// InicioDoDia devolve o início do dia do jogo (vira às 6h UTC).
func InicioDoDia(t int64) int64 {
	return int64(math.Floor(float64(t-HORA_DOS_QUADROS)/float64(ecoDiaMs)))*ecoDiaMs + HORA_DOS_QUADROS
}

// Faixa identifica uma faixa de nível de combate.
type Faixa string

const (
	FaixaIniciante     Faixa = "iniciante"
	FaixaIntermediario Faixa = "intermediario"
	FaixaAvancado      Faixa = "avancado"
)

// FaixaInfo descreve uma faixa de nível.
type FaixaInfo struct {
	Nome string `json:"nome"`
	De   int    `json:"de"`
	Ate  int    `json:"ate"`
}

// FAIXAS lista as faixas de nível do ranking de eventos.
var FAIXAS = map[Faixa]FaixaInfo{
	FaixaIniciante:     {Nome: "Níveis 1 a 14", De: 1, Ate: 14},
	FaixaIntermediario: {Nome: "Níveis 15 a 25", De: 15, Ate: 25},
	FaixaAvancado:      {Nome: "Níveis 26 a 40", De: 26, Ate: 40},
}

// FaixaDe classifica o nível de combate.
func FaixaDe(nivel int) Faixa {
	if nivel <= 14 {
		return FaixaIniciante
	}
	if nivel <= 25 {
		return FaixaIntermediario
	}
	return FaixaAvancado
}

// ModoEco é o modo predominante de participação em eventos.
type ModoEco string

// MODOS_ECO mapeia os modos para o rótulo exibido.
var MODOS_ECO = map[ModoEco]string{
	"h":     "Manual",
	"r":     "Rotina",
	"a":     "Agente",
	"misto": "Misto",
}

// MetaEco é uma meta semanal de pontos de eco.
type MetaEco struct {
	Pontos int
	Premio PremioEvento
}

// METAS lista as metas semanais e seus prêmios.
var METAS = []MetaEco{
	{Pontos: 60, Premio: PremioEvento{Fragmentos: 1, Ouro: 100, Itens: map[string]int{}}},
	{Pontos: 130, Premio: PremioEvento{Fragmentos: 2, Ouro: 200, Itens: map[string]int{"pocao_vida": 3}}},
	{Pontos: 200, Premio: PremioEvento{Fragmentos: 3, Ouro: 400, Itens: map[string]int{}}},
}

// ModoDe escolhe um modo só quando ele fez >= 90% da contribuição; senão misto.
func ModoDe(m map[string]float64) ModoEco {
	total := 0.0
	for _, n := range m {
		total += n
	}
	if total > 0 {
		for _, k := range []ModoEco{"h", "r", "a"} {
			if m[string(k)] >= 0.9*total {
				return k
			}
		}
	}
	return "misto"
}

// PontosDe calcula os pontos de uma participação. Derrota paga fração da base, sem bônus.
func PontosDe(c Categoria, desempenho, parte float64) int {
	base := 0
	for _, id := range IDS_MODELOS {
		if MODELOS[id].Categoria == c {
			base = MODELOS[id].Pontos
			break
		}
	}
	if parte < 1 {
		return jsRound(float64(base) * parte)
	}
	d := desempenho
	if d < 0 {
		d = 0
	} else if d > 1 {
		d = 1
	}
	return jsRound(float64(base) * (1 + 0.2*d))
}

// ParteLimitada aplica o teto de parte justa.
func ParteLimitada(n float64) float64 {
	if n > TETO_DA_PARTE {
		return TETO_DA_PARTE
	}
	return n
}

// SomarPontos soma as MELHORES participações de cada categoria.
func SomarPontos(linhas []LinhaParticipacao) int {
	por := map[string][]int{}
	for _, x := range linhas {
		por[x.Categoria] = append(por[x.Categoria], x.Pontos)
	}
	total := 0
	for _, v := range por {
		sort.Slice(v, func(i, j int) bool { return v[i] > v[j] })
		lim := MELHORES
		if len(v) < lim {
			lim = len(v)
		}
		for i := 0; i < lim; i++ {
			total += v[i]
		}
	}
	return total
}

// Colocado é uma linha do ranking semanal de eventos.
type Colocado struct {
	Conta         int64   `json:"-"`
	Nome          string  `json:"nome"`
	Pontos        int     `json:"pontos"`
	Participacoes int     `json:"participacoes"`
	Nivel         int     `json:"nivel"`
	Faixa         Faixa   `json:"faixa"`
	Posicao       int     `json:"posicao"`
	Modo          ModoEco `json:"modo"`
}

// FiltroEco restringe o ranking de eventos por modo e/ou faixa.
type FiltroEco struct {
	Modo  ModoEco
	Faixa Faixa
}

// ClassificarEco monta o ranking semanal de pontos de eco com empates dividindo posição.
func ClassificarEco(linhas []LinhaParticipacao, f FiltroEco) []Colocado {
	por := map[int64][]LinhaParticipacao{}
	for _, l := range linhas {
		por[l.Conta] = append(por[l.Conta], l)
	}
	r := make([]Colocado, 0, len(por))
	for conta, todas := range por {
		valem := todas
		if f.Modo != "" {
			valem = make([]LinhaParticipacao, 0, len(todas))
			for _, l := range todas {
				if ModoEco(l.Modo) == f.Modo {
					valem = append(valem, l)
				}
			}
		}
		ultima := todas[0]
		for _, l := range todas[1:] {
			if l.Inicio >= ultima.Inicio {
				ultima = l
			}
		}
		modos := map[string]float64{}
		parts := 0
		for _, l := range valem {
			modos[l.Modo] += float64(l.Pontos)
			if l.Pontos > 0 {
				parts++
			}
		}
		pts := SomarPontos(valem)
		faixa := FaixaDe(ultima.Nivel)
		if pts <= 0 || (f.Faixa != "" && faixa != f.Faixa) {
			continue
		}
		r = append(r, Colocado{
			Conta:         conta,
			Nome:          ultima.Nome,
			Pontos:        pts,
			Participacoes: parts,
			Nivel:         ultima.Nivel,
			Faixa:         faixa,
			Modo:          ModoDe(modos),
		})
	}
	sort.Slice(r, func(i, j int) bool {
		if r[i].Pontos != r[j].Pontos {
			return r[i].Pontos > r[j].Pontos
		}
		return strings.ToLower(r[i].Nome) < strings.ToLower(r[j].Nome)
	})
	for i := range r {
		if i > 0 && r[i-1].Pontos == r[i].Pontos {
			r[i].Posicao = r[i-1].Posicao
		} else {
			r[i].Posicao = i + 1
		}
	}
	return r
}
