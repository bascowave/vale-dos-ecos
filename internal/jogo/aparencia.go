// Aparência do personagem: uma lista curta de números, um por campo, na ordem de CAMPOS.
// Só muda o desenho, nunca a regra. Nomes, cores e desenhos de cada opção ficam em web/aparencia.js.

package jogo

import (
	"encoding/json"
	"math"
	"net/url"
	"reflect"
	"sort"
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
	{Chave: "corDetalhe", Rotulo: "Cor do detalhe", Opcoes: 10},
}

// APELIDOS_CAMPOS mapeia nomes antigos/alternativos de campos para a chave canônica em CAMPOS.
var APELIDOS_CAMPOS = map[string]string{
	"genero":      "corpo",
	"sexo":        "corpo",
	"cor_cabelo":  "corCabelo",
	"cabelo_cor":  "corCabelo",
	"cor_olhos":   "olhos",
	"roupa":       "traje",
	"cor_roupa":   "corRoupa",
	"cor_calca":   "corCalca",
	"cor_detalhe": "corDetalhe",
	"detalhe":     "corDetalhe",
	"enfeite":     "corDetalhe",
}

// APELIDOS_OPCOES mapeia nomes legíveis (minúsculos, sem acento) para o índice da opção em cada campo.
var APELIDOS_OPCOES = map[string]map[string]int{
	"corDetalhe": {
		"dourado": 0, "ouro": 0,
		"vermelho": 1, "carmim": 1,
		"prata": 2, "prateado": 2, "cinza": 2,
		"verde": 3, "esmeralda": 3,
		"azul": 4, "safira": 4,
		"roxo": 5, "ametista": 5,
		"cobre": 6, "bronze": 6, "laranja": 6,
		"preto": 7, "obsidiana": 7,
		"branco": 8, "marfim": 8,
		"turquesa": 9, "ciano": 9, "eco": 9,
	},
	"traje": {
		"tunica": 0, "camisa": 0,
		"colete":  1,
		"vestido": 2, "saia": 2,
	},
}

var indiceCampo, indiceCampoNorm = func() (map[string]int, map[string]int) {
	exato := make(map[string]int, len(CAMPOS))
	norm := make(map[string]int, len(CAMPOS))
	for i, c := range CAMPOS {
		exato[c.Chave] = i
		norm[normalJS(c.Chave)] = i
	}
	return exato, norm
}()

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
	{0, 2, 1, 2, 0, 0, 0, 0, 0, 0}, {1, 1, 6, 4, 2, 0, 0, 1, 1, 0}, {0, 5, 1, 0, 0, 0, 0, 2, 2, 0},
	{1, 2, 6, 3, 1, 0, 0, 3, 1, 0}, {0, 3, 1, 6, 3, 0, 0, 4, 3, 0}, {1, 6, 6, 0, 0, 0, 0, 5, 0, 0},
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

func resolverChaveCampo(k string) (Campo, int, bool) {
	trimmed := strings.TrimSpace(k)
	if trimmed == "" {
		return Campo{}, -1, false
	}
	norm := normalJS(trimmed)
	canon := trimmed
	if mapped, ok := APELIDOS_CAMPOS[canon]; ok {
		canon = mapped
	} else if mapped, ok := APELIDOS_CAMPOS[norm]; ok {
		canon = mapped
	}
	if idx, ok := indiceCampo[canon]; ok {
		return CAMPOS[idx], idx, true
	}
	if idx, ok := indiceCampoNorm[norm]; ok {
		return CAMPOS[idx], idx, true
	}
	return Campo{}, -1, false
}

func resolverOpcaoCampo(chave string, v any) (int, bool) {
	if n, ok := inteiro(v); ok {
		return n, true
	}
	if s, ok := v.(string); ok {
		if opcoes := APELIDOS_OPCOES[chave]; opcoes != nil {
			if n, ok := opcoes[normalJS(s)]; ok {
				return n, true
			}
		}
	}
	return 0, false
}

func inteiroEstrito(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, false
	}
	return n, true
}

// LerAparenciaMapa lê um mapa de aparência resolvendo apelidos de campo e opção.
// Chaves desconhecidas e valores inválidos ou fora do limite mantêm 0.
func LerAparenciaMapa(m map[string]any) Aparencia {
	out := make(Aparencia, len(CAMPOS))
	chaves := make([]string, 0, len(m))
	for k := range m {
		chaves = append(chaves, k)
	}
	sort.Strings(chaves)
	// Apelidos primeiro, chaves canônicas depois, para precedência determinística.
	for _, k := range chaves {
		if _, ehCanon := indiceCampo[k]; ehCanon {
			continue
		}
		campo, idx, ok := resolverChaveCampo(k)
		if !ok {
			continue
		}
		if v, ok := resolverOpcaoCampo(campo.Chave, m[k]); ok && v >= 0 && v < campo.Opcoes {
			out[idx] = v
		}
	}
	for _, k := range chaves {
		idx, ehCanon := indiceCampo[k]
		if !ehCanon {
			continue
		}
		campo := CAMPOS[idx]
		if v, ok := resolverOpcaoCampo(campo.Chave, m[k]); ok && v >= 0 && v < campo.Opcoes {
			out[idx] = v
		}
	}
	return out
}

// ValidarAparenciaMapa valida estritamente um mapa vindo da rede com a mesma normalização (normalJS)
// usada por LerAparenciaMapa: rejeita chaves desconhecidas, duplicatas/apelidos conflitantes,
// strings >48 bytes e valores fora dos limites.
func ValidarAparenciaMapa(m map[string]any) (Aparencia, bool) {
	if len(m) == 0 || len(m) > len(CAMPOS) {
		return nil, false
	}
	out := make(Aparencia, len(CAMPOS))
	vistos := make([]bool, len(CAMPOS))
	for k, raw := range m {
		if len(k) > 48 {
			return nil, false
		}
		campo, idx, ok := resolverChaveCampo(k)
		if !ok || vistos[idx] {
			return nil, false
		}
		vistos[idx] = true
		if s, ehStr := raw.(string); ehStr && len(s) > 48 {
			return nil, false
		}
		n, ok := resolverOpcaoCampo(campo.Chave, raw)
		if !ok || n < 0 || n >= campo.Opcoes {
			return nil, false
		}
		out[idx] = n
	}
	return out, true
}

// CodificarVisualCodigo normaliza a aparência e retorna o código compartilhável "v1-a.b.c...".
func CodificarVisualCodigo(a Aparencia) string {
	norm := LerAparencia(a)
	partes := make([]string, len(norm))
	for i, v := range norm {
		partes[i] = strconv.Itoa(v)
	}
	return "v1-" + strings.Join(partes, ".")
}

// DecodificarVisualCodigo interpreta "v1-a.b.c..." (9 ou 10 inteiros) ou "chave=valor&...".
// Códigos legados de 9 campos recebem corDetalhe=0. Rejeita entradas vazias, malformadas ou fora dos limites.
func DecodificarVisualCodigo(codigo string) (Aparencia, bool) {
	s := strings.TrimSpace(codigo)
	if len(s) == 0 || len(s) > 512 {
		return nil, false
	}
	if strings.HasPrefix(s, "#visual=") {
		s = strings.TrimPrefix(s, "#visual=")
	} else if strings.HasPrefix(s, "visual=") {
		s = strings.TrimPrefix(s, "visual=")
	}
	if strings.HasPrefix(s, "v1-") {
		partes := strings.Split(s[3:], ".")
		if len(partes) != 9 && len(partes) != len(CAMPOS) {
			return nil, false
		}
		out := make(Aparencia, len(CAMPOS))
		for i, p := range partes {
			n, ok := inteiroEstrito(p)
			if !ok || n < 0 || n >= CAMPOS[i].Opcoes {
				return nil, false
			}
			out[i] = n
		}
		return out, true
	}
	query := strings.TrimPrefix(s, "?")
	if !strings.Contains(query, "=") {
		return nil, false
	}
	pares := strings.Split(query, "&")
	if len(pares) > len(CAMPOS) {
		return nil, false
	}
	out := make(Aparencia, len(CAMPOS))
	vistos := make([]bool, len(CAMPOS))
	reconhecidos := 0
	for _, par := range pares {
		if par == "" {
			return nil, false
		}
		kRaw, vRaw, ok := strings.Cut(par, "=")
		if !ok {
			return nil, false
		}
		k, err := url.QueryUnescape(kRaw)
		if err != nil {
			return nil, false
		}
		v, err := url.QueryUnescape(vRaw)
		if err != nil {
			return nil, false
		}
		campo, idx, ok := resolverChaveCampo(k)
		if !ok || vistos[idx] {
			return nil, false
		}
		vistos[idx] = true
		var n int
		if num, ok := inteiroEstrito(strings.TrimSpace(v)); ok {
			n = num
		} else if opcoes := APELIDOS_OPCOES[campo.Chave]; opcoes != nil {
			var achou bool
			n, achou = opcoes[normalJS(v)]
			if !achou {
				return nil, false
			}
		} else {
			return nil, false
		}
		if n < 0 || n >= campo.Opcoes {
			return nil, false
		}
		out[idx] = n
		reconhecidos++
	}
	if reconhecidos == 0 {
		return nil, false
	}
	return out, true
}

func antigo(a any) Aparencia {
	f := numeroJS(a)
	if math.IsNaN(f) || f == 0 {
		f = 0
	}
	n := len(antigos)
	idx := 0
	if !math.IsInf(f, 0) && math.Abs(f) <= float64(1<<53) {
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
		if uint64(n) > uint64(math.MaxInt) {
			return 0, false
		}
		return int(n), true
	case uint8:
		return int(n), true
	case uint16:
		return int(n), true
	case uint32:
		return int(n), true
	case uint64:
		if n > uint64(math.MaxInt) {
			return 0, false
		}
		return int(n), true
	case float32:
		f := float64(n)
		if math.IsNaN(f) || math.IsInf(f, 0) || math.Abs(f) > float64(1<<53) || f != math.Trunc(f) {
			return 0, false
		}
		return int(f), true
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) || math.Abs(n) > float64(1<<53) || n != math.Trunc(n) {
			return 0, false
		}
		return int(n), true
	case json.Number:
		f, err := n.Float64()
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || math.Abs(f) > float64(1<<53) || f != math.Trunc(f) {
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
