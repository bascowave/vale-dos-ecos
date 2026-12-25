// Aparência do personagem: uma lista curta de números, um por campo, na ordem de CAMPOS.
// Só muda o desenho, nunca a regra. Nomes, cores e desenhos de cada opção ficam em web/aparencia.js.

package jogo

import (
	"encoding/json"
	"math"
	"reflect"
	"strconv"
	"strings"
)

// Aparencia é um número por campo, na ordem de CAMPOS.
type Aparencia []int

// Campo descreve um campo de aparência: a chave usada no TS, o rótulo legível e quantas opções tem.
// Campo novo entra sempre no fim: quem não o tem recebe 0.
type Campo struct {
	Chave  string `json:"chave"`
	Rotulo string `json:"rotulo"`
	Opcoes int    `json:"opcoes"`
}

var CAMPOS = []Campo{
	{Chave: "corpo", Rotulo: "Corpo", Opcoes: 2},
	{Chave: "pele", Rotulo: "Pele", Opcoes: 8},
	{Chave: "cabelo", Rotulo: "Cabelo", Opcoes: 13},
	{Chave: "corCabelo", Rotulo: "Cor do cabelo", Opcoes: 12},
	{Chave: "olhos", Rotulo: "Olhos", Opcoes: 6},
	{Chave: "barba", Rotulo: "Barba", Opcoes: 5},
	{Chave: "traje", Rotulo: "Traje", Opcoes: 3},
	{Chave: "corRoupa", Rotulo: "Cor da roupa", Opcoes: 10},
	{Chave: "corCalca", Rotulo: "Cor da calça", Opcoes: 6},
}

// limites é a quantidade de opções de cada campo, na ordem de CAMPOS (Object.values(CAMPOS) no TS).
var limites = func() []int {
	l := make([]int, len(CAMPOS))
	for i, c := range CAMPOS {
		l[i] = c.Opcoes
	}
	return l
}()

// antigos são os seis visuais de antes da personalização, guardados como um número só.
var antigos = []Aparencia{
	{0, 2, 1, 2, 0, 0, 0, 0, 0}, {1, 1, 6, 4, 2, 0, 0, 1, 1}, {0, 5, 1, 0, 0, 0, 0, 2, 2},
	{1, 2, 6, 3, 1, 0, 0, 3, 1}, {0, 3, 1, 6, 3, 0, 0, 4, 3}, {1, 6, 6, 0, 0, 0, 0, 5, 0},
}

// LerAparencia aceita qualquer coisa vinda do cliente e devolve uma aparência válida.
func LerAparencia(a any) Aparencia {
	if a != nil {
		rv := reflect.ValueOf(a)
		if rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array {
			out := make(Aparencia, len(limites))
			for i, n := range limites {
				if i < rv.Len() {
					if v, ok := inteiro(rv.Index(i).Interface()); ok && v >= 0 && v < n {
						out[i] = v
					}
				}
			}
			return out
		}
	}
	return antigo(a)
}

func antigo(a any) Aparencia {
	f := numeroJS(a)
	if math.IsNaN(f) || f == 0 {
		f = 0
	}
	n := len(antigos)
	idx := 0
	if !math.IsInf(f, 0) {
		idx = int(f) % n // % do JS trunca para zero
		if idx < 0 {
			idx = ((idx % n) + n) % n
		}
	}
	base := antigos[idx]
	out := make(Aparencia, len(base))
	copy(out, base)
	return out
}

// AparenciaDe é o visual variado e sempre igual para o mesmo id: serve a quem não escolheu e aos moradores.
func AparenciaDe(id uint32, corpo ...int) Aparencia {
	s := (id + 1) * 2654435761
	a := make(Aparencia, len(limites))
	for i, n := range limites {
		s = (s ^ (s >> 15)) * 2246822519
		s = s ^ (s >> 13)
		a[i] = int(s % uint32(n))
	}
	f := a[0]
	if len(corpo) > 0 {
		f = corpo[0]
	}
	t := a[6]
	a[0] = f
	if f == 1 {
		a[5] = 0 // o sorteio evita combinações raras; a escolha de cada um é livre
	} else if t == 2 {
		a[6] = 0
	}
	return a
}

// inteiro imita Number.isInteger: só números inteiros servem.
func inteiro(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int8:
		return int(n), true
	case int16:
		return int(n), true
	case int32:
		return int(n), true
	case int64:
		return int(n), true
	case uint:
		return int(n), true
	case uint8:
		return int(n), true
	case uint16:
		return int(n), true
	case uint32:
		return int(n), true
	case uint64:
		return int(n), true
	case float32:
		f := float64(n)
		if math.IsNaN(f) || math.IsInf(f, 0) || f != math.Trunc(f) {
			return 0, false
		}
		return int(f), true
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) || n != math.Trunc(n) {
			return 0, false
		}
		return int(n), true
	case json.Number:
		f, err := n.Float64()
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || f != math.Trunc(f) {
			return 0, false
		}
		return int(f), true
	}
	return 0, false
}

// numeroJS imita Number(a) || 0 do TS.
func numeroJS(a any) float64 {
	switch v := a.(type) {
	case nil:
		return 0
	case bool:
		if v {
			return 1
		}
		return 0
	case int:
		return float64(v)
	case int8:
		return float64(v)
	case int16:
		return float64(v)
	case int32:
		return float64(v)
	case int64:
		return float64(v)
	case uint:
		return float64(v)
	case uint8:
		return float64(v)
	case uint16:
		return float64(v)
	case uint32:
		return float64(v)
	case uint64:
		return float64(v)
	case float32:
		return float64(v)
	case float64:
		return v
	case json.Number:
		f, err := v.Float64()
		if err != nil {
			return 0
		}
		return f
	case string:
		s := strings.TrimSpace(v)
		if s == "" {
			return 0
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return 0
		}
		return f
	}
	return 0
}

// semAcento é o equivalente prático de normalize('NFD') + remoção das marcas.
var semAcento = map[rune]rune{
	'à': 'a', 'á': 'a', 'â': 'a', 'ã': 'a', 'ä': 'a', 'å': 'a', 'ā': 'a', 'ă': 'a', 'ą': 'a',
	'ç': 'c', 'ć': 'c', 'ĉ': 'c', 'ċ': 'c', 'č': 'c',
	'è': 'e', 'é': 'e', 'ê': 'e', 'ë': 'e', 'ē': 'e', 'ĕ': 'e', 'ė': 'e', 'ę': 'e', 'ě': 'e',
	'ì': 'i', 'í': 'i', 'î': 'i', 'ï': 'i', 'ĩ': 'i', 'ī': 'i', 'ĭ': 'i', 'į': 'i', 'ı': 'i',
	'ñ': 'n', 'ń': 'n', 'ņ': 'n', 'ň': 'n',
	'ò': 'o', 'ó': 'o', 'ô': 'o', 'õ': 'o', 'ö': 'o', 'ø': 'o', 'ō': 'o', 'ŏ': 'o', 'ő': 'o',
	'ù': 'u', 'ú': 'u', 'û': 'u', 'ü': 'u', 'ũ': 'u', 'ū': 'u', 'ŭ': 'u', 'ů': 'u', 'ű': 'u', 'ų': 'u',
	'ý': 'y', 'ÿ': 'y', 'ŷ': 'y',
	'ś': 's', 'ŝ': 's', 'ş': 's', 'š': 's',
	'ź': 'z', 'ż': 'z', 'ž': 'z',
	'ł': 'l', 'ľ': 'l', 'ŀ': 'l',
	'đ': 'd', 'ď': 'd',
	'ť': 't', 'ţ': 't', 'ŧ': 't',
	'ŕ': 'r', 'ř': 'r',
	'ĝ': 'g', 'ğ': 'g', 'ġ': 'g', 'ģ': 'g',
	'ĥ': 'h', 'ħ': 'h',
	'ĵ': 'j',
	'ķ': 'k',
	'ŵ': 'w',
}
