// Planos e instintos: o que um morador (ou o jogador) pretende fazer, passo a passo.

package jogo

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var separadores = regexp.MustCompile(`[\s-]+`)

// ACOES são os verbos que um passo aceita (o mesmo vocabulário de `mcp.ts` e do corpo).
var ACOES = []string{
	"coletar", "cacar", "ir", "fabricar", "vender", "comprar", "anunciar", "encomendar",
	"depositar", "retirar", "equipar", "comer", "entregar_contratos", "ampliar_mochila",
	"consertar", "seguir", "reunir_grupo", "esperar",
}

// InstintosPadrao é o comportamento de quem não ajustou nada.
var InstintosPadrao = Instintos{CurarAbaixo: 50, FugirAbaixo: 20, MochilaCheia: "depositar", Revidar: true, Esquivar: true}

// Passo é uma ação com seus parâmetros; os opcionais são ponteiros para distinguir "ausente" de zero.
type Passo struct {
	Acao       string  `json:"acao"`
	Alvo       *string `json:"alvo,omitempty"`
	Item       *string `json:"item,omitempty"`
	Quantidade *int    `json:"quantidade,omitempty"`
	Preco      *int    `json:"preco,omitempty"`
	X          *int    `json:"x,omitempty"`
	Y          *int    `json:"y,omitempty"`
	Segundos   *int    `json:"segundos,omitempty"`
}

type Instintos struct {
	CurarAbaixo  int    `json:"curar_abaixo"`
	FugirAbaixo  int    `json:"fugir_abaixo"`
	MochilaCheia string `json:"mochila_cheia"`
	Revidar      bool   `json:"revidar"`
	Esquivar     bool   `json:"esquivar"`
}

type Plano struct {
	Nome     *string `json:"nome,omitempty"`
	Intencao *string `json:"intencao,omitempty"`
	Passos   []Passo `json:"passos"`
	Repetir  int     `json:"repetir"`
}

type EstadoPlano struct {
	Plano       Plano  `json:"plano"`
	Indice      int    `json:"indice"`
	Feito       int    `json:"feito"`
	Volta       int    `json:"volta"`
	Situacao    string `json:"situacao"`
	Origem      string `json:"origem"`
	Inicio      int64  `json:"inicio"`
	Avancou     bool   `json:"avancou"`
	Mortes      int    `json:"mortes"`
	UltimaQueda *int64 `json:"ultimaQueda,omitempty"`
	Prazo       *int64 `json:"prazo,omitempty"`
}

func (l Lugar) GetNome() string { return l.Nome }

func ptrStr(s string) *string { return &s }
func ptrInt(i int) *int       { return &i }

func normalJS(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		r = unicode.ToLower(r)
		if base, ok := semAcento[r]; ok {
			r = base
		}
		b.WriteRune(r)
	}
	return separadores.ReplaceAllString(strings.TrimSpace(b.String()), "_")
}

func lugarPorID(id string) *Lugar {
	for i := range LUGARES {
		if LUGARES[i].ID == id {
			return &LUGARES[i]
		}
	}
	return nil
}

func LugarTabela() map[string]Lugar {
	t := make(map[string]Lugar, len(LUGARES))
	for _, l := range LUGARES {
		t[l.ID] = l
	}
	return t
}

func ehVilarejo(id string) bool {
	for i := range VILAREJOS {
		if VILAREJOS[i].ID == id {
			return true
		}
	}
	return false
}

// Resolver aceita id ou nome ("Pinheiro", "erva-do-sol") e devolve o id.
func Resolver[T Nomeavel](tabela map[string]T, texto string) (string, bool) {
	t := normalJS(texto)
	if _, ok := tabela[t]; ok {
		return t, true
	}
	for id, v := range tabela {
		if normalJS(v.GetNome()) == t {
			return id, true
		}
	}
	return "", false
}

// PrepararPlano confere os passos, troca nomes por ids e preenche os padrões. Os erros dizem como corrigir.
func PrepararPlano(plano Plano, nivel func(Pericia) int) (Plano, []string, []string) {
	erros := []string{}
	avisos := []string{}
	passos := make([]Passo, 0, len(plano.Passos))
	for n, bruto := range plano.Passos {
		p := bruto
		onde := fmt.Sprintf("Passo %d (%s)", n+1, p.Acao)
		precisaItem := func(aceita func(id string) bool, dica string) {
			if p.Item == nil || *p.Item == "" {
				erros = append(erros, fmt.Sprintf(`%s: faltou "item".`, onde))
				return
			}
			original := *p.Item
			id, ok := Resolver(ITENS, original)
			if !ok || !aceita(id) {
				erros = append(erros, fmt.Sprintf(`%s: item "%s" não serve aqui; %s.`, onde, original, dica))
			} else {
				p.Item = ptrStr(id)
			}
		}
		if p.Acao != "encomendar" && p.Segundos != nil && *p.Segundos > 600 {
			erros = append(erros, fmt.Sprintf(`%s: "segundos" vai até 600.`, onde))
		}
		switch p.Acao {
		case "coletar":
			texto := ""
			if p.Alvo != nil {
				texto = *p.Alvo
			} else if p.Item != nil {
				texto = *p.Item
			}
			id, ok := Resolver(RECURSOS, texto)
			if !ok { // pediu pelo item ("madeira_pinho"): acha o recurso que o fornece
				if item, ok2 := Resolver(ITENS, texto); ok2 {
					for _, rid := range ordemRecursos {
						if RECURSOS[rid].Item == item {
							id, ok = rid, true
							break
						}
					}
				}
			}
			if !ok {
				erros = append(erros, fmt.Sprintf(`%s: recurso "%s" não existe. Opções: %s.`, onde, texto, strings.Join(ordemRecursos, ", ")))
				break
			}
			r := RECURSOS[id]
			if lv := nivel(r.Pericia); lv < r.Nivel {
				erros = append(erros, fmt.Sprintf("%s: %s exige %s nível %d; o seu é %d.", onde, r.Nome, r.Pericia, r.Nivel, lv))
			}
			p.Alvo = ptrStr(id)
			p.Item = nil
			if p.Quantidade == nil {
				p.Quantidade = ptrInt(10)
			}
		case "cacar":
			alvo := ""
			if p.Alvo != nil {
				alvo = *p.Alvo
			}
			id, ok := Resolver(CRIATURAS, alvo)
			if !ok {
				erros = append(erros, fmt.Sprintf(`%s: criatura "%s" não existe. Opções: %s.`, onde, alvo, strings.Join(ordemCriaturas, ", ")))
				break
			}
			if CRIATURAS[id].Nivel > nivel("combate")+3 {
				avisos = append(avisos, fmt.Sprintf("%s: %s é nível %d e você tem combate %d; risco alto de cair.", onde, CRIATURAS[id].Nome, CRIATURAS[id].Nivel, nivel("combate")))
			}
			p.Alvo = ptrStr(id)
			if p.Quantidade == nil {
				p.Quantidade = ptrInt(5)
			}
		case "ir":
			if p.X != nil && p.Y != nil {
				p.Alvo = nil
				break
			}
			alvo := ""
			if p.Alvo != nil {
				alvo = *p.Alvo
			}
			id, ok := Resolver(LugarTabela(), alvo)
			if !ok {
				ids := make([]string, 0, len(LUGARES))
				for _, l := range LUGARES {
					ids = append(ids, l.ID)
				}
				erros = append(erros, fmt.Sprintf(`%s: informe alvo (%s) ou x e y.`, onde, strings.Join(ids, ", ")))
			} else {
				p.Alvo = ptrStr(id)
			}
		case "fabricar":
			precisaItem(func(id string) bool { _, ok := RECEITAS[id]; return ok }, `consulte guia(tema: "receitas")`)
			if p.Quantidade == nil {
				p.Quantidade = ptrInt(1)
			}
			if p.Item != nil && *p.Item != "" {
				if r, ok := RECEITAS[*p.Item]; ok {
					if lv := nivel("oficio"); lv < r.Nivel {
						avisos = append(avisos, fmt.Sprintf("%s: exige ofício %d; o seu é %d. Suba ofício antes deste passo.", onde, r.Nivel, lv))
					}
				}
			}
		case "comprar":
			precisaItem(func(id string) bool {
				it, ok := ITENS[id]
				return ok && it.Loja != 0
			}, "a mercadora só vende pao, espada_treino, machado_tosco e picareta_tosca")
			if p.Quantidade == nil {
				p.Quantidade = ptrInt(1)
			}
		case "anunciar", "encomendar":
			precisaItem(func(id string) bool {
				_, ok := ITENS[id]
				return ok
			}, `consulte guia(tema: "itens")`)
			if p.Quantidade == nil {
				p.Quantidade = ptrInt(10)
			}
			if p.Preco == nil || *p.Preco == 0 {
				erros = append(erros, fmt.Sprintf(`%s: faltou "preco", o ouro por unidade; consulte mercado(operacao: "listar").`, onde))
			}
		case "retirar", "equipar", "comer":
			precisaItem(func(id string) bool {
				_, ok := ITENS[id]
				return ok
			}, `consulte guia(tema: "itens")`)
			if p.Acao == "retirar" && p.Quantidade == nil {
				p.Quantidade = ptrInt(1)
			}
		case "vender", "depositar":
			if p.Item != nil && *p.Item != "" {
				precisaItem(func(id string) bool {
					_, ok := ITENS[id]
					return ok
				}, `consulte guia(tema: "itens")`)
			}
		case "entregar_contratos": // sem alvo é o quadro da vila, como nas rotinas de sempre
			if p.Alvo == nil || *p.Alvo == "" {
				break
			}
			id, ok := Resolver(LugarTabela(), *p.Alvo)
			if ok && id == "vila" {
				p.Alvo = nil
			} else if ok && ehVilarejo(id) {
				p.Alvo = ptrStr(id)
			} else {
				nomes := make([]string, 0, len(VILAREJOS)+1)
				nomes = append(nomes, "vila")
				for _, v := range VILAREJOS {
					nomes = append(nomes, v.ID)
				}
				erros = append(erros, fmt.Sprintf(`%s: não há quadro em "%s". Opções: %s.`, onde, *p.Alvo, strings.Join(nomes, ", ")))
			}
		case "esperar":
			if p.Segundos == nil {
				p.Segundos = ptrInt(10)
			}
		case "reunir_grupo":
			if p.Segundos == nil {
				p.Segundos = ptrInt(60)
			}
		}
		passos = append(passos, p)
	}
	saida := plano
	saida.Passos = passos
	return saida, erros, avisos
}

func intTexto(i *int) string {
	if i == nil {
		return "undefined"
	}
	return strconv.Itoa(*i)
}

func itemTexto(p Passo) string {
	if p.Item == nil || *p.Item == "" {
		return ""
	}
	if it, ok := ITENS[*p.Item]; ok {
		return it.Nome
	}
	return *p.Item
}

func alvoTexto(p Passo) string {
	if p.Alvo == nil {
		return ""
	}
	return *p.Alvo
}

// DescreverPasso é a frase curta que o diário e a interface mostram.
func DescreverPasso(p Passo) string {
	q := intTexto(p.Quantidade)
	item := itemTexto(p)
	switch p.Acao {
	case "coletar":
		nome := ""
		if r, ok := RECURSOS[alvoTexto(p)]; ok {
			nome = ITENS[r.Item].Nome
		}
		return fmt.Sprintf("Coletar %s× %s", q, nome)
	case "cacar":
		nome := ""
		if c, ok := CRIATURAS[alvoTexto(p)]; ok {
			nome = c.Nome
		}
		return fmt.Sprintf("Caçar %s× %s", q, nome)
	case "ir":
		if alvo := alvoTexto(p); alvo != "" {
			nome := "undefined"
			if l := lugarPorID(alvo); l != nil {
				nome = l.Nome
			}
			return "Ir até " + nome
		}
		return fmt.Sprintf("Ir até (%s, %s)", intTexto(p.X), intTexto(p.Y))
	case "fabricar":
		return fmt.Sprintf("Fabricar %s× %s", q, item)
	case "comprar":
		return fmt.Sprintf("Comprar %s× %s", q, item)
	case "anunciar":
		return fmt.Sprintf("Anunciar até %s× %s a %s cada", q, item, intTexto(p.Preco))
	case "encomendar":
		return fmt.Sprintf("Encomendar até %s× %s a %s cada", q, item, intTexto(p.Preco))
	case "retirar":
		return fmt.Sprintf("Retirar %s× %s", q, item)
	case "vender":
		prefixo := ""
		if p.Quantidade != nil && *p.Quantidade != 0 {
			prefixo = fmt.Sprintf("%d× ", *p.Quantidade)
		}
		alvo := item
		if alvo == "" {
			alvo = "recursos e materiais"
		}
		return "Vender " + prefixo + alvo
	case "depositar":
		prefixo := ""
		if p.Quantidade != nil && *p.Quantidade != 0 {
			prefixo = fmt.Sprintf("%d× ", *p.Quantidade)
		}
		alvo := item
		if alvo == "" {
			alvo = "recursos e materiais"
		}
		return "Depositar " + prefixo + alvo
	case "equipar":
		return "Equipar " + item
	case "comer":
		return "Consumir " + item
	case "entregar_contratos":
		if alvo := alvoTexto(p); alvo != "" {
			nome := "undefined"
			if l := lugarPorID(alvo); l != nil {
				nome = l.Nome
			}
			return "Entregar no quadro em " + nome
		}
		return "Entregar no quadro na vila"
	case "ampliar_mochila":
		return "Ampliar a mochila"
	case "consertar":
		return "Consertar o equipamento"
	case "seguir":
		alvo := "quem lidera o grupo"
		if p.Alvo != nil {
			alvo = *p.Alvo
		}
		sufixo := ""
		if p.Segundos != nil && *p.Segundos != 0 {
			sufixo = fmt.Sprintf(" por %ds", *p.Segundos)
		}
		return "Seguir " + alvo + sufixo
	case "reunir_grupo":
		return "Reunir o grupo"
	case "esperar":
		return fmt.Sprintf("Esperar %ss", intTexto(p.Segundos))
	}
	return ""
}
