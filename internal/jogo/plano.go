// Planos e instintos: o que um morador (ou o jogador) pretende fazer, passo a passo.

package jogo

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var (
	separadores = regexp.MustCompile(`[\s-]+`)
	formatoBiDi = regexp.MustCompile(`[\p{Cf}]`)
)

// limparTextoCurto remove caracteres de formatação/BiDi (U+202E etc.), troca demais controles por espaço
// e trunca no limite de runas informado.
func limparTextoCurto(s string, maxRunes int) string {
	semFmt := formatoBiDi.ReplaceAllString(s, "")
	limpo := strings.TrimSpace(controleChars.ReplaceAllString(semFmt, " "))
	r := []rune(limpo)
	if maxRunes > 0 && len(r) > maxRunes {
		r = r[:maxRunes]
	}
	return strings.TrimSpace(string(r))
}

// ACOES são os verbos que um passo aceita (o mesmo vocabulário de `mcp.ts` e do corpo).
var ACOES = []string{
	"coletar", "cacar", "ir", "fabricar", "vender", "comprar", "anunciar", "encomendar",
	"depositar", "retirar", "largar", "pegar", "equipar", "comer", "entregar_contratos", "entregar_parcial", "ampliar_mochila",
	"consertar", "seguir", "reunir_grupo", "esperar", "desafio",
}

// ACOES_EVENTO só ficam visíveis aos agentes quando EVENTOS=1.
var ACOES_EVENTO = []string{"evento", "trocar"}

// ACOES_MASMORRA só ficam visíveis aos agentes quando MASMORRAS=1.
var ACOES_MASMORRA = []string{"masmorra"}

// TodasAcoes devolve ACOES seguidas de ACOES_EVENTO e ACOES_MASMORRA.
func TodasAcoes() []string {
	out := make([]string, 0, len(ACOES)+len(ACOES_EVENTO)+len(ACOES_MASMORRA))
	out = append(out, ACOES...)
	out = append(out, ACOES_EVENTO...)
	out = append(out, ACOES_MASMORRA...)
	return out
}

// Atividade descreve o que o personagem está fazendo agora durante um plano.
type Atividade string

const (
	AtividadeAndando      Atividade = "andando"
	AtividadeColetando    Atividade = "coletando"
	AtividadeLutando      Atividade = "lutando"
	AtividadeFabricando   Atividade = "fabricando"
	AtividadeDescansando  Atividade = "descansando"
	AtividadeGuardando    Atividade = "guardando"
	AtividadeReabastecendo Atividade = "reabastecendo"
	AtividadeEsperando    Atividade = "esperando"
	AtividadeRecuando     Atividade = "recuando"
	AtividadeCaido        Atividade = "caido"
)

// Guarda define limites opcionais de segurança impostos pelo próprio plano.
type Guarda struct {
	Regioes         []string `json:"regioes,omitempty"`
	AcimaDoNivel    int      `json:"acima_do_nivel"`
	ComidaMinima    int      `json:"comida_minima"`
	ComidaAlvo      int      `json:"comida_alvo"`
	OrcamentoComida int      `json:"orcamento_comida"`
	SemComida       string   `json:"sem_comida"` // "voltar" | "continuar"
}

// GuardaPadrao devolve uma Guarda preenchida com os padrões do esquema Zod.
func GuardaPadrao() Guarda {
	return Guarda{AcimaDoNivel: 3, ComidaAlvo: 10, SemComida: "voltar"}
}

// UnmarshalJSON aplica os padrões para campos omitidos, preservando zeros explícitos.
func (g *Guarda) UnmarshalJSON(data []byte) error {
	type alias Guarda
	aux := alias(GuardaPadrao())
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	*g = Guarda(aux)
	return nil
}

// ValidarGuarda confere os limites numéricos e valores válidos de Guarda.
func ValidarGuarda(g *Guarda) error {
	if g == nil {
		return nil
	}
	if g.Regioes != nil && (len(g.Regioes) < 1 || len(g.Regioes) > 6) {
		return fmt.Errorf("guarda.regioes precisa ter de 1 a 6 lugares. Para aceitar qualquer região dentro do limite de nível, omita o campo.")
	}
	for _, r := range g.Regioes {
		if len(r) > 40 {
			return fmt.Errorf("guarda.regioes: nome grande demais.")
		}
	}
	if g.AcimaDoNivel < 0 || g.AcimaDoNivel > NIVEL_MAXIMO {
		return fmt.Errorf("guarda.acima_do_nivel precisa ser entre 0 e %d.", NIVEL_MAXIMO)
	}
	if g.ComidaMinima < 0 || g.ComidaMinima > 50 {
		return fmt.Errorf("guarda.comida_minima precisa ser entre 0 e 50.")
	}
	if g.ComidaAlvo < 1 || g.ComidaAlvo > 100 {
		return fmt.Errorf("guarda.comida_alvo precisa ser entre 1 e 100.")
	}
	if g.OrcamentoComida < 0 || g.OrcamentoComida > 100_000 {
		return fmt.Errorf("guarda.orcamento_comida precisa ser entre 0 e 100000.")
	}
	if g.SemComida == "" {
		g.SemComida = "voltar"
	}
	if g.SemComida != "voltar" && g.SemComida != "continuar" {
		return fmt.Errorf(`guarda.sem_comida precisa ser "voltar" ou "continuar".`)
	}
	return nil
}

// DuracaoPasso registra quanto tempo levou a última execução de um passo.
type DuracaoPasso struct {
	MS    int64 `json:"ms"`
	Feito int   `json:"feito"`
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
	Segundos    *int    `json:"segundos,omitempty"`
	Contrato    *int64  `json:"contrato,omitempty"`    // só em entregar_parcial
	Dificuldade *string `json:"dificuldade,omitempty"` // só em masmorra ("normal" | "dificil" | "pesadelo")
	Time        *int    `json:"time,omitempty"`        // só em masmorra (1..5; padrão 3)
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
	Guarda   *Guarda `json:"guarda,omitempty"`
	// SemFolego diz o que fazer quando as horas cheias do dia acabam: "" ou "continuar" segue; "parar" guarda e encerra.
	SemFolego string `json:"sem_folego,omitempty"`
}

type EstadoPlano struct {
	Plano        Plano               `json:"plano"`
	Indice       int                 `json:"indice"`
	Feito        int                 `json:"feito"`
	Volta        int                 `json:"volta"`
	Situacao     string              `json:"situacao"`
	Origem       string              `json:"origem"`
	Inicio       int64               `json:"inicio"`
	Avancou      bool                `json:"avancou"`
	Mortes       int                 `json:"mortes"`
	UltimaQueda  *int64              `json:"ultimaQueda,omitempty"`
	Ocorrencia   string              `json:"ocorrencia,omitempty"`
	Prazo        *int64              `json:"prazo,omitempty"`
	Ativo        int64               `json:"ativo,omitempty"`
	AtivoPasso   int64               `json:"ativoPasso,omitempty"`
	PrimeiroEm   *int64              `json:"primeiroEm,omitempty"`
	Tempos       map[Atividade]int64 `json:"tempos,omitempty"`
	Duracoes     []*DuracaoPasso     `json:"duracoes,omitempty"`
	Ganhos       *Balanco            `json:"ganhos,omitempty"`
	GastoComida  int                 `json:"gastoComida,omitempty"`
	Abastecendo  bool                `json:"abastecendo,omitempty"`
	SemComida    bool                `json:"semComida,omitempty"`
	Recuos       int                 `json:"recuos,omitempty"`
	SemAlvoDesde *int64              `json:"semAlvoDesde,omitempty"`
	Recolher     string              `json:"recolher,omitempty"`
	Breve        bool                `json:"breve,omitempty"`
	// Pausar pede a pausa segura: ir a um lugar seguro e aí parar (veja previa.go).
	Pausar bool `json:"pausar,omitempty"`
	// FeitoAntes é quanto o passo já tinha feito quando o fôlego mudou: o ritmo medido conta dali.
	FeitoAntes int `json:"feitoAntes,omitempty"`
	// Pendencias são os passos que seguiram sem fazer tudo, por índice. O fim do plano as repete; as de contrato
	// passam antes por pendenciasAoFim, que troca a foto do passo pela situação de agora.
	Pendencias map[int]string `json:"pendencias,omitempty"`
	// Guardados é o que o próprio plano levou ao cofre sem um passo pedir: conta para o depositar com quantidade.
	Guardados map[string]int `json:"guardados,omitempty"`
	// FugasSemComida conta as fugas seguidas sem comida na mochila e sem avançar o passo.
	FugasSemComida int `json:"fugasSemComida,omitempty"`
	// FugasNoEvento conta os recuos por vida baixa no passo "evento" em curso.
	FugasNoEvento int `json:"fugasNoEvento,omitempty"`
	// CuraFracaDita diz que o diário já explicou, neste passo, por que os recuos se repetem.
	CuraFracaDita bool `json:"curaFracaDita,omitempty"`
	// SalaMasmorra guarda a sala em curso durante um passo "masmorra".
	SalaMasmorra uint32 `json:"salaMasmorra,omitempty"`
	// SalaEm é quando o Eco entrou nessa sala: depois de um reinício, diz se a vitória dela chegou a ser gravada.
	SalaEm int64 `json:"salaEm,omitempty"`
}

func (e *EstadoPlano) anotarPendencia(texto string) {
	if e.Pendencias == nil {
		e.Pendencias = map[int]string{}
	}
	e.Pendencias[e.Indice] = texto
}

const nadaEntregue = "nada foi entregue: "

var numeroDeContrato = regexp.MustCompile(`contrato #(\d+)`)

// pendenciasAoFim lista o que o plano deixou por fazer. O texto anotado num passo de contrato envelhece: outro passo,
// ou uma ordem breve no meio, pode completar o contrato. Por isso dele só valem os números; a situação sai da lista
// de contratos, uma vez por contrato, e o que não está mais em andamento não aparece.
func (m *Mundo) pendenciasAoFim(p *Jogador, e *EstadoPlano) []string {
	citados := map[int][]int64{} // passo → contratos que a anotação dele cita
	dono := map[int64]int{}      // contrato → passo que fala por ele: o último parcial ou, sem parcial, o último em massa
	for i, passo := range e.Plano.Passos {
		if passo.Acao != "entregar_parcial" && passo.Acao != "entregar_contratos" {
			continue
		}
		for _, n := range numeroDeContrato.FindAllStringSubmatch(e.Pendencias[i], -1) {
			id, _ := strconv.ParseInt(n[1], 10, 64)
			citados[i] = append(citados[i], id)
			if antes, ok := dono[id]; !ok || passo.Acao == "entregar_parcial" || e.Plano.Passos[antes].Acao != "entregar_parcial" {
				dono[id] = i
			}
		}
	}
	out := []string{}
	for i, passo := range e.Plano.Passos {
		s := e.Pendencias[i]
		if len(citados[i]) > 0 {
			partes := []string{}
			for _, id := range citados[i] {
				x := contratoAceito(p.D.Contratos, id)
				if x == nil || dono[id] != i {
					continue
				}
				if passo.Acao == "entregar_parcial" {
					partes = append(partes, parcialEmAberto(*x))
				} else {
					partes = append(partes, m.Contratos.situacao(p, *x))
				}
			}
			if len(partes) == 0 {
				continue
			}
			prefixo := ""
			if strings.HasPrefix(s, nadaEntregue) {
				prefixo = nadaEntregue
			}
			s = prefixo + juntar(partes, ", ") + "."
		}
		if s != "" {
			out = append(out, fmt.Sprintf("passo %d, %s", i+1, s))
		}
	}
	return out
}

// CampoAberto é a região da guarda para o que fica fora de todos os lugares. Não é destino do passo ir.
const CampoAberto = "campo_aberto"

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
		if p.Acao != "encomendar" && p.Acao != "evento" && p.Segundos != nil && *p.Segundos > 600 {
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
		case "comprar":
			precisaItem(func(id string) bool {
				it, ok := ITENS[id]
				return ok && it.Loja != 0
			}, "a mercadora só vende pao, espada_treino, machado_tosco, picareta_tosca, vara_tosca e foice_tosca")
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
		case "retirar", "largar", "equipar", "comer":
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
		case "entregar_parcial": // o quadro é o do contrato; leva tudo o que há, para que repetir o passo não mude a conta
			if p.Contrato == nil {
				erros = append(erros, fmt.Sprintf(`%s: faltou "contrato", o número dele em contratos(operacao: "ver").`, onde))
			}
			if p.Quantidade != nil {
				erros = append(erros, fmt.Sprintf(`%s: não aceita "quantidade": leva tudo o que você tem para o contrato, até completar.`, onde))
			}
			p.Alvo, p.Item = nil, nil
		case "desafio":
			alvo := alvoTexto(p)
			id, ok := Resolver(DESAFIOS, alvo)
			if !ok {
				erros = append(erros, fmt.Sprintf(`%s: desafio "%s" não existe. O alvo é o que a etapa da missão mostra.`, onde, alvo))
				break
			}
			p.Alvo = ptrStr(id)
		case "esperar":
			if p.Segundos == nil {
				p.Segundos = ptrInt(10)
			}
		case "reunir_grupo":
			if p.Segundos == nil {
				p.Segundos = ptrInt(60)
			}
		case "evento":
			alvo := ""
			if p.Alvo != nil {
				alvo = *p.Alvo
			} else if p.Item != nil {
				alvo = *p.Item
			}
			id, ok := Resolver(ModelosPorString, alvo)
			if !ok {
				opcoes := make([]string, len(IDS_MODELOS))
				for i, mid := range IDS_MODELOS {
					opcoes[i] = string(mid)
				}
				erros = append(erros, fmt.Sprintf(`%s: "%s" não existe. Opções: %s.`, onde, alvo, strings.Join(opcoes, ", ")))
				break
			}
			p.Alvo = ptrStr(id)
			p.Item = nil
			if p.Segundos == nil {
				p.Segundos = ptrInt(1200)
			}
		case "trocar":
			alvo := ""
			if p.Alvo != nil {
				alvo = *p.Alvo
			} else if p.Item != nil {
				alvo = *p.Item
			}
			id, ok := Resolver(TROCAS, alvo)
			if !ok {
				erros = append(erros, fmt.Sprintf(`%s: "%s" não existe. Opções: %s.`, onde, alvo, strings.Join(OrdemTrocas, ", ")))
				break
			}
			p.Alvo = ptrStr(id)
			p.Item = nil
		case "masmorra":
			alvo := alvoTexto(p)
			if alvo == "" && p.Item != nil {
				alvo = *p.Item
			}
			q, ok := resolverMasmorra(alvo)
			if !ok {
				opcoes := make([]string, len(MASMORRAS))
				for i, ms := range MASMORRAS {
					opcoes[i] = ms.ID
				}
				erros = append(erros, fmt.Sprintf(`%s: masmorra "%s" não existe. Opções: %s.`, onde, alvo, strings.Join(opcoes, ", ")))
				break
			}
			p.Alvo = ptrStr(q.ID)
			p.Item = nil
			difIdx := 0
			if p.Dificuldade != nil && *p.Dificuldade != "" {
				idx, found := resolverDificuldadeMasmorra(q, *p.Dificuldade)
				if !found {
					difs := make([]string, len(q.Dificuldades))
					for i, d := range q.Dificuldades {
						difs[i] = d.ID
					}
					erros = append(erros, fmt.Sprintf(`%s: dificuldade "%s" não existe. Opções: %s.`, onde, *p.Dificuldade, strings.Join(difs, ", ")))
					break
				}
				difIdx = idx
			}
			p.Dificuldade = ptrStr(q.Dificuldades[difIdx].ID)
			if p.Time == nil {
				p.Time = ptrInt(COVIL_TIME)
			} else if *p.Time < 1 || *p.Time > COVIL_MAXIMO {
				erros = append(erros, fmt.Sprintf(`%s: "time" precisa ser entre 1 e %d.`, onde, COVIL_MAXIMO))
			}
		}
		passos = append(passos, p)
	}
	saida := plano
	saida.Passos = passos
	if saida.Nome != nil {
		if n := limparTextoCurto(*saida.Nome, 40); n != "" {
			saida.Nome = ptrStr(n)
		} else {
			saida.Nome = nil
		}
	}
	if saida.Intencao != nil {
		if in := limparTextoCurto(*saida.Intencao, 120); in != "" {
			saida.Intencao = ptrStr(in)
		} else {
			saida.Intencao = nil
		}
	}
	if plano.Guarda != nil {
		g := *plano.Guarda
		if g.SemComida == "" {
			g.SemComida = "voltar"
		}
		if err := ValidarGuarda(&g); err != nil {
			erros = append(erros, err.Error())
		}
		lugares := LugarTabela()
		teto := nivel(PericiaCombate) + g.AcimaDoNivel
		if g.Regioes != nil {
			lugares[CampoAberto] = Lugar{ID: CampoAberto, Nome: "Campo aberto"}
			opcoes := make([]string, 0, len(LUGARES)+1)
			for _, l := range LUGARES {
				opcoes = append(opcoes, l.ID)
			}
			opcoes = append(opcoes, CampoAberto)
			regs := make([]string, 0, len(g.Regioes))
			for _, t := range g.Regioes {
				id, ok := Resolver(lugares, t)
				if !ok {
					erros = append(erros, fmt.Sprintf(`Guarda: o lugar "%s" não existe. Opções: %s.`, t, strings.Join(opcoes, ", ")))
					regs = append(regs, t)
				} else {
					regs = append(regs, id)
				}
			}
			g.Regioes = regs
		}
		if g.ComidaMinima > g.ComidaAlvo {
			g.ComidaAlvo = g.ComidaMinima
		}
		for n, p := range passos {
			if p.Acao == "cacar" {
				if c, ok := CRIATURAS[alvoTexto(p)]; ok && c.Nivel > teto {
					erros = append(erros, fmt.Sprintf("Passo %d (cacar): %s é nível %d e a guarda deste plano só aceita até %d. Aumente acima_do_nivel ou troque o alvo.", n+1, c.Nome, c.Nivel, teto))
				}
			}
		}
		saida.Guarda = &g
	}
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

func contratoDoPasso(p Passo) int64 {
	if p.Contrato == nil {
		return 0
	}
	return *p.Contrato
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
	case "largar":
		prefixo := ""
		if p.Quantidade != nil && *p.Quantidade != 0 {
			prefixo = fmt.Sprintf("%d× ", *p.Quantidade)
		}
		return "Largar " + prefixo + item
	case "pegar":
		return "Pegar o que está no chão"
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
	case "entregar_parcial":
		return fmt.Sprintf("Entregar o que houver do contrato #%d", contratoDoPasso(p))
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
	case "desafio":
		return "Enfrentar " + DESAFIOS[alvoTexto(p)].Nome
	case "reunir_grupo":
		return "Reunir o grupo"
	case "evento":
		nome := alvoTexto(p)
		if m, ok := MODELOS[ModeloId(nome)]; ok {
			nome = m.Nome
		}
		return "Participar: " + nome
	case "trocar":
		nome := alvoTexto(p)
		if tr, ok := TROCAS[nome]; ok {
			nome = tr.Nome
		}
		return "Trocar fragmentos: " + nome
	case "masmorra":
		nome := alvoTexto(p)
		if q := masmorraDe(nome); q != nil {
			nome = q.Nome
			if p.Dificuldade != nil {
				if idx, ok := resolverDificuldadeMasmorra(q, *p.Dificuldade); ok {
					nome += " (" + q.Dificuldades[idx].Nome + ")"
				}
			}
		}
		return "Masmorra: " + nome
	case "esperar":
		return fmt.Sprintf("Esperar %ss", intTexto(p.Segundos))
	}
	return ""
}
