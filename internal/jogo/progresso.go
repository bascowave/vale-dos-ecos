// Andamento do plano: o que já foi feito, há quanto tempo e quanto falta. Nada aqui é porcentagem inventada:
// a previsão diz de onde vem e, quando não há dado confiável, fica sem número e explica por quê.
package jogo

import (
	"fmt"
	"sort"
	"strings"
)

// Previsao estima quanto tempo falta e diz de onde veio o número.
type Previsao struct {
	Segundos *int   `json:"segundos"`
	Base     string `json:"base"` // "ritmo_atual" | "volta_anterior" | "tabela" | "prazo" | "rota" | "soma" | "" (JSON null)
	Piso     bool   `json:"piso"`
	Motivo   string `json:"motivo,omitempty"`
}

func (v Previsao) MarshalJSON() ([]byte, error) {
	var base any
	if v.Base != "" {
		base = v.Base
	}
	out := struct {
		Segundos *int   `json:"segundos"`
		Base     any    `json:"base"`
		Piso     bool   `json:"piso"`
		Motivo   string `json:"motivo,omitempty"`
	}{
		Segundos: v.Segundos,
		Base:     base,
		Piso:     v.Piso,
		Motivo:   v.Motivo,
	}
	return marshalJSON(out)
}

// Ganho resume XP, itens e ouro (real ou previsto).
type Ganho struct {
	XP    map[string]int     `json:"xp"`
	Itens map[string]float64 `json:"itens"`
	Ouro  float64            `json:"ouro"`
}

// PassoProgresso descreve o andamento do passo atual.
type PassoProgresso struct {
	N             int      `json:"n"`
	Texto         string   `json:"texto"`
	Feito         *int     `json:"feito"`
	Quantidade    *int     `json:"quantidade"`
	AtivoSegundos int      `json:"ativo_segundos"`
	Previsao      Previsao `json:"previsao"`
}

// PassoListaProgresso é uma linha da lista de passos do plano.
type PassoListaProgresso struct {
	N          int    `json:"n"`
	Texto      string `json:"texto"`
	Situacao   string `json:"situacao"` // "concluido" | "atual" | "pendente"
	Feito      *int   `json:"feito"`
	Quantidade *int   `json:"quantidade"`
}

// GanhoProgresso compara o real com o previsto.
type GanhoProgresso struct {
	Real            Ganho    `json:"real"`
	PrevistoAteAgora Ganho   `json:"previsto_ate_agora"`
	Previsto        Ganho    `json:"previsto"`
	PrevistoEscopo  string   `json:"previsto_escopo"` // "plano" | "volta"
	Premissas       []string `json:"premissas"`
}

// ProgressoPlano é o estado completo do andamento do plano atual.
type ProgressoPlano struct {
	Situacao        string                `json:"situacao"` // "rodando" | "pausado"
	Atividade       string                `json:"atividade"`
	Passo           *PassoProgresso       `json:"passo"`
	Passos          []PassoListaProgresso `json:"passos"`
	PassosConcluidos int                  `json:"passos_concluidos"`
	PassosTotal     int                   `json:"passos_total"`
	Volta           int                   `json:"volta"`
	Voltas          *int                  `json:"voltas"`
	Desde           int64                 `json:"desde"`
	AtivoSegundos   int                   `json:"ativo_segundos"`
	TemposSegundos  map[string]int        `json:"tempos_segundos"`
	PrevisaoVolta   Previsao              `json:"previsao_volta"`
	PrevisaoPlano   Previsao              `json:"previsao_plano"`
	Ganho           GanhoProgresso        `json:"ganho"`
}

// Premissas explica o que entra e o que fica fora da previsão de ganho.
var Premissas = []string{
	"Coleta e fabricação: experiência e itens exatos por unidade.",
	"Caça: média do saque e do ouro, matando tudo sozinho; em grupo ou com ajuda, muda.",
	"Vendas, anúncios e entregas não entram no ouro previsto: o preço varia. Compras e taxas da oficina entram como gasto.",
	"O real soma tudo que veio enquanto o plano rodava, inclusive lutas no caminho e entregas; itens gastos na fabricação não são descontados.",
}

const premissaFolego = "O fôlego não entra na previsão: ela supõe rendimento cheio e não soma o bônus de descanso. Sem horas cheias, vem menos e demora mais."

var acoesQueContam = map[string]bool{"coletar": true, "cacar": true, "fabricar": true}
var acoesQueRendem = map[string]bool{"coletar": true, "cacar": true, "fabricar": true, "comprar": true}

func segDeMs(ms float64) int {
	v := jsRound(ms / 1000)
	if v < 0 {
		return 0
	}
	return v
}

func prevNada(motivo string) Previsao {
	return Previsao{Segundos: nil, Base: "", Piso: false, Motivo: motivo}
}

func prevSeg(s int, base string, piso bool) Previsao {
	v := s
	return Previsao{Segundos: &v, Base: base, Piso: piso}
}

func tabelaTempo(m *Mundo, p *Jogador, s Passo) (float64, bool) {
	switch s.Acao {
	case "coletar":
		return Esforco("entregar", RECURSOS[alvoTexto(s)].Item), true
	case "fabricar":
		return float64(RECEITAS[itemTextoID(s)].Tempo) / 1000, true
	default:
		c := CRIATURAS[alvoTexto(s)]
		if c.Chefe || c.Nivel > m.Nivel(p, PericiaCombate)+3 {
			return 0, false
		}
		return Esforco("cacar", alvoTexto(s)), true
	}
}

func itemTextoID(p Passo) string {
	if p.Item == nil {
		return ""
	}
	return *p.Item
}

func prevFuturo(m *Mundo, p *Jogador, e *EstadoPlano, i int) Previsao {
	s := e.Plano.Passos[i]
	if i < len(e.Duracoes) && e.Duracoes[i] != nil && e.Volta > 0 {
		return prevSeg(segDeMs(float64(e.Duracoes[i].MS)), "volta_anterior", false)
	}
	if acoesQueContam[s.Acao] {
		t, ok := tabelaTempo(m, p, s)
		if !ok {
			if CRIATURAS[alvoTexto(s)].Chefe {
				return prevNada("luta com chefe não tem tempo previsível")
			}
			return prevNada("alvo bem acima do seu nível")
		}
		q := 0
		if s.Quantidade != nil {
			q = *s.Quantidade
		}
		return prevSeg(jsRound(t*float64(q)), "tabela", true)
	}
	if s.Acao == "esperar" {
		sec := 0
		if s.Segundos != nil {
			sec = *s.Segundos
		}
		return prevSeg(sec, "prazo", false)
	}
	if s.Acao == "desafio" {
		return prevNada("a luta do desafio não tem tempo previsível")
	}
	if s.Acao == "evento" {
		return prevNada("depende do horário e da luta do evento")
	}
	if s.Acao == "seguir" && (s.Segundos == nil || *s.Segundos == 0) {
		return prevNada("seguir sem prazo não termina sozinho")
	}
	return prevSeg(0, "tabela", true)
}

func prevAtual(m *Mundo, p *Jogador, e *EstadoPlano) Previsao {
	if e.Indice < 0 || e.Indice >= len(e.Plano.Passos) {
		return prevSeg(0, "soma", false)
	}
	s := e.Plano.Passos[e.Indice]
	if acoesQueContam[s.Acao] {
		q := 0
		if s.Quantidade != nil {
			q = *s.Quantidade
		}
		resta := q - e.Feito
		ms := e.AtivoPasso
		ritmo := 0.0
		if e.Feito >= 3 && e.PrimeiroEm != nil {
			ritmo = float64(ms-*e.PrimeiroEm) / float64(e.Feito-1)
		}
		if ritmo > 0 && e.PrimeiroEm != nil && ms-*e.PrimeiroEm >= 15_000 && !CRIATURAS[alvoTexto(s)].Chefe {
			return prevSeg(segDeMs(ritmo*float64(resta)), "ritmo_atual", false)
		}
		if e.Indice < len(e.Duracoes) && e.Duracoes[e.Indice] != nil && e.Duracoes[e.Indice].Feito > 0 && e.Volta > 0 {
			antes := e.Duracoes[e.Indice]
			return prevSeg(segDeMs((float64(antes.MS)/float64(antes.Feito))*float64(resta)), "volta_anterior", false)
		}
		t, ok := tabelaTempo(m, p, s)
		if !ok {
			if CRIATURAS[alvoTexto(s)].Chefe {
				return prevNada("luta com chefe não tem tempo previsível")
			}
			return prevNada("alvo bem acima do seu nível; a previsão aparece depois dos primeiros abates")
		}
		return prevSeg(jsRound(t*float64(resta)), "tabela", true)
	}
	if s.Acao == "esperar" {
		if e.Feito != 0 {
			return prevSeg(segDeMs(float64(p.EsperaAte-m.Agora)), "prazo", false)
		}
		sec := 0
		if s.Segundos != nil {
			sec = *s.Segundos
		}
		return prevSeg(sec, "prazo", false)
	}
	if s.Acao == "desafio" {
		return prevNada("a luta do desafio não tem tempo previsível")
	}
	if s.Acao == "evento" {
		if e.Ocorrencia != "" {
			return prevNada("luta de evento não tem tempo previsível")
		}
		return prevNada("esperando o evento abrir")
	}
	if e.Prazo != nil {
		v := segDeMs(float64(*e.Prazo - m.Agora))
		return Previsao{Segundos: &v, Base: "prazo", Piso: false, Motivo: "no máximo; pode terminar antes"}
	}
	if s.Acao == "seguir" && (s.Segundos == nil || *s.Segundos == 0) {
		return prevNada("seguir sem prazo não termina sozinho")
	}
	if len(p.Rota) > 0 {
		return prevSeg(jsRound(float64(len(p.Rota))*0.23), "rota", false)
	}
	return prevNada("sem dados ainda")
}

func somarPrevisoes(l []Previsao) Previsao {
	total := 0
	piso := false
	for _, x := range l {
		if x.Segundos == nil {
			return prevNada(x.Motivo)
		}
		total += *x.Segundos
		if x.Piso {
			piso = true
		}
	}
	return prevSeg(total, "soma", piso)
}

func novoGanho() Ganho {
	return Ganho{XP: map[string]int{}, Itens: map[string]float64{}}
}

func acumularRenda(g *Ganho, s Passo, n int) {
	if n <= 0 {
		return
	}
	switch s.Acao {
	case "coletar":
		r := RECURSOS[alvoTexto(s)]
		g.XP[string(r.Pericia)] += r.XP * n
		g.Itens[r.Item] += float64(n)
	case "cacar":
		c := CRIATURAS[alvoTexto(s)]
		g.XP["combate"] += c.XP * n
		g.Ouro += float64(c.Ouro[0]+c.Ouro[1]) / 2 * float64(n)
		for _, q := range c.Saque {
			g.Itens[q.Item] += q.Chance * (float64(q.Min+q.Max) / 2) * float64(n)
		}
	case "fabricar":
		it := itemTextoID(s)
		r := RECEITAS[it]
		g.XP["oficio"] += r.XP * n
		g.Itens[it] += float64(n)
		g.Ouro -= float64(r.Ouro * n)
	case "comprar":
		it := itemTextoID(s)
		g.Itens[it] += float64(n)
		g.Ouro -= float64(ITENS[it].Loja * n)
	}
}

func arredondarGanho(g Ganho) Ganho {
	itens := make(map[string]float64, len(g.Itens))
	for k, n := range g.Itens {
		itens[k] = float64(jsRound(n*10)) / 10
	}
	return Ganho{Ouro: float64(jsRound(g.Ouro)), XP: g.XP, Itens: itens}
}

// CalcularProgresso calcula o andamento do plano em curso (ou nil se não há plano).
func CalcularProgresso(m *Mundo, p *Jogador) *ProgressoPlano {
	e := p.D.Plano
	if e == nil {
		return nil
	}
	l := e.Plano.Passos
	parado := e.Situacao == "pausado"
	var voltas *int
	if e.Plano.Repetir != 0 {
		v := e.Plano.Repetir
		voltas = &v
	}
	var agora Previsao
	var volta Previsao
	if parado {
		agora = prevNada("em pausa")
		volta = agora
	} else {
		agora = prevAtual(m, p, e)
		listaV := []Previsao{agora}
		for i := e.Indice + 1; i < len(l); i++ {
			listaV = append(listaV, prevFuturo(m, p, e, i))
		}
		volta = somarPrevisoes(listaV)
	}
	restam := 0
	if voltas != nil {
		restam = *voltas - e.Volta - 1
	}
	var cheia *Previsao
	if restam > 0 {
		listaC := make([]Previsao, 0, len(l))
		for i := range l {
			listaC = append(listaC, prevFuturo(m, p, e, i))
		}
		c := somarPrevisoes(listaC)
		cheia = &c
	}
	var planoPrev Previsao
	if parado {
		planoPrev = agora
	} else if voltas == nil {
		planoPrev = prevNada("rotina sem fim: roda até alguém parar")
	} else if cheia != nil {
		if cheia.Segundos == nil {
			planoPrev = somarPrevisoes([]Previsao{volta, *cheia})
		} else {
			mult := *cheia.Segundos * restam
			planoPrev = somarPrevisoes([]Previsao{volta, {Segundos: &mult, Base: cheia.Base, Piso: cheia.Piso, Motivo: cheia.Motivo}})
		}
	} else {
		planoPrev = volta
	}

	previsto := novoGanho()
	feito := novoGanho()
	rep := 1
	if voltas != nil {
		rep = *voltas
	}
	passosLista := make([]PassoListaProgresso, 0, len(l))
	for i, x := range l {
		if acoesQueRendem[x.Acao] {
			q := 0
			if x.Quantidade != nil {
				q = *x.Quantidade
			}
			acumularRenda(&previsto, x, q*rep)
			extra := 0
			if i < e.Indice {
				extra = 1
			}
			parcial := 0
			if i == e.Indice && acoesQueContam[x.Acao] {
				parcial = e.Feito
			}
			acumularRenda(&feito, x, q*(e.Volta+extra)+parcial)
		}
		sit := "pendente"
		if i < e.Indice {
			sit = "concluido"
		} else if i == e.Indice {
			sit = "atual"
		}
		var feitoP, qtdP *int
		if acoesQueContam[x.Acao] {
			q := 0
			if x.Quantidade != nil {
				q = *x.Quantidade
			}
			qtdP = ptrInt(q)
			if i < e.Indice {
				feitoP = ptrInt(q)
			} else if i == e.Indice {
				feitoP = ptrInt(e.Feito)
			} else {
				feitoP = ptrInt(0)
			}
		}
		passosLista = append(passosLista, PassoListaProgresso{
			N: i + 1, Texto: DescreverPasso(x), Situacao: sit, Feito: feitoP, Quantidade: qtdP,
		})
	}

	var passoAtual *PassoProgresso
	if e.Indice >= 0 && e.Indice < len(l) {
		s := l[e.Indice]
		var fp, qp *int
		if acoesQueContam[s.Acao] {
			fp = ptrInt(e.Feito)
			q := 0
			if s.Quantidade != nil {
				q = *s.Quantidade
			}
			qp = ptrInt(q)
		}
		passoAtual = &PassoProgresso{
			N: e.Indice + 1, Texto: DescreverPasso(s), Feito: fp, Quantidade: qp,
			AtivoSegundos: segDeMs(float64(e.AtivoPasso)), Previsao: agora,
		}
	}

	ativ := "pausado"
	if !parado {
		ativ = string(m.Atividade(p))
	}
	temposSeg := map[string]int{}
	for k, v := range e.Tempos {
		temposSeg[string(k)] = segDeMs(float64(v))
	}
	realG := novoGanho()
	if e.Ganhos != nil {
		for k, v := range e.Ganhos.XP {
			realG.XP[string(k)] = v
		}
		for k, v := range e.Ganhos.Itens {
			realG.Itens[k] = float64(v)
		}
		realG.Ouro = float64(e.Ganhos.Ouro)
	}
	escopo := "volta"
	if voltas != nil {
		escopo = "plano"
	}
	concluidos := e.Indice
	if concluidos > len(l) {
		concluidos = len(l)
	}
	premissas := Premissas
	if m.folego(p) != nil {
		premissas = append(append([]string(nil), Premissas...), premissaFolego)
	}
	return &ProgressoPlano{
		Situacao:         e.Situacao,
		Atividade:        ativ,
		Passo:            passoAtual,
		Passos:           passosLista,
		PassosConcluidos: concluidos,
		PassosTotal:      len(l),
		Volta:            e.Volta + 1,
		Voltas:           voltas,
		Desde:            e.Inicio,
		AtivoSegundos:    segDeMs(float64(e.Ativo)),
		TemposSegundos:   temposSeg,
		PrevisaoVolta:    volta,
		PrevisaoPlano:    planoPrev,
		Ganho: GanhoProgresso{
			Real:             realG,
			PrevistoAteAgora: arredondarGanho(feito),
			Previsto:         arredondarGanho(previsto),
			PrevistoEscopo:   escopo,
			Premissas:        premissas,
		},
	}
}

// Duracao formata segundos como "42 s", "12 min" ou "1,5 h".
func Duracao(s int) string {
	if s < 90 {
		return fmt.Sprintf("%d s", s)
	}
	if s < 5400 {
		return fmt.Sprintf("%d min", jsRound(float64(s)/60))
	}
	return strings.ReplaceAll(fmt.Sprintf("%.1f h", float64(s)/3600), ".", ",")
}

var basePrevisao = map[string]string{
	"ritmo_atual":    "no ritmo medido",
	"volta_anterior": "pela volta anterior",
	"tabela":         "pela tabela, sem a viagem",
	"prazo":          "pelo prazo",
	"rota":           "pela rota",
	"soma":           "somando os passos",
}

// DizerPrevisao transforma uma Previsao em frase legível.
func DizerPrevisao(v Previsao) string {
	if v.Segundos == nil {
		return fmt.Sprintf("indeterminado (%s)", v.Motivo)
	}
	pref := "cerca de "
	if v.Piso {
		pref = "pelo menos "
	}
	mot := ""
	if v.Motivo != "" {
		mot = fmt.Sprintf(" (%s)", v.Motivo)
	}
	return fmt.Sprintf("%s%s %s%s", pref, Duracao(*v.Segundos), basePrevisao[v.Base], mot)
}

// ResumirProgresso resume o andamento em texto, para o agente.
func ResumirProgresso(g *ProgressoPlano) string {
	listaG := func(x Ganho) string {
		partes := []string{}
		xpKeys := make([]string, 0, len(x.XP))
		for k := range x.XP {
			xpKeys = append(xpKeys, k)
		}
		sort.Strings(xpKeys)
		for _, k := range xpKeys {
			partes = append(partes, fmt.Sprintf("%d xp de %s", x.XP[k], k))
		}
		itKeys := make([]string, 0, len(x.Itens))
		for k := range x.Itens {
			itKeys = append(itKeys, k)
		}
		sort.Strings(itKeys)
		for _, k := range itKeys {
			partes = append(partes, fmt.Sprintf("%g %s", x.Itens[k], k))
		}
		if x.Ouro != 0 {
			partes = append(partes, fmt.Sprintf("%g de ouro", x.Ouro))
		}
		if len(partes) == 0 {
			return "nada"
		}
		return strings.Join(partes, ", ")
	}
	passoTxt := ""
	if g.Passo != nil && g.Passo.Quantidade != nil {
		passoTxt = fmt.Sprintf("; passo atual %d/%d", *g.Passo.Feito, *g.Passo.Quantidade)
	}
	temposPartes := []string{}
	tKeys := make([]string, 0, len(g.TemposSegundos))
	for k, v := range g.TemposSegundos {
		if v != 0 {
			tKeys = append(tKeys, k)
		}
	}
	sort.Strings(tKeys)
	for _, k := range tKeys {
		temposPartes = append(temposPartes, fmt.Sprintf("%s %s", k, Duracao(g.TemposSegundos[k])))
	}
	temposTxt := "começando"
	if len(temposPartes) > 0 {
		temposTxt = strings.Join(temposPartes, ", ")
	}
	faltaPasso := "fechando a volta"
	if g.Passo != nil {
		faltaPasso = DizerPrevisao(g.Passo.Previsao)
	}
	voltaExtra := ""
	if g.Voltas == nil || *g.Voltas != 1 {
		voltaExtra = "; nesta volta: " + DizerPrevisao(g.PrevisaoVolta)
	}
	return strings.Join([]string{
		fmt.Sprintf("Andamento: %d/%d passos concluídos%s. Agora: %s. %s de trabalho (%s).",
			g.PassosConcluidos, g.PassosTotal, passoTxt, g.Atividade, Duracao(g.AtivoSegundos), temposTxt),
		fmt.Sprintf("Falta neste passo: %s. Falta no plano: %s%s.",
			faltaPasso, DizerPrevisao(g.PrevisaoPlano), voltaExtra),
		fmt.Sprintf("Ganho real: %s. Previsto até aqui (média de caça, sem vendas): %s.",
			listaG(g.Ganho.Real), listaG(g.Ganho.PrevistoAteAgora)),
	}, "\n")
}
