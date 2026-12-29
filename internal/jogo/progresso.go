// Andamento do plano: o que já foi feito, há quanto tempo e quanto falta. Nada aqui é porcentagem inventada:
// a previsão diz de onde vem e, quando não há dado confiável, fica sem número e explica por quê.
package jogo

import (
	"fmt"
	"math"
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
	// Consumido é a comida e as poções que o personagem usou durante o plano. Real não a desconta.
	Consumido map[string]int `json:"consumido,omitempty"`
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

const premissaFolego = "O fôlego não entra no ganho previsto, que supõe rendimento cheio e não soma o bônus de descanso: sem horas cheias, vem menos. O tempo previsto de coleta já conta a queda do rendimento, mas não a das próximas voltas."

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

// entreColetas são os segundos médios de um nó ao outro, e preparoDaLuta os de chegar ao próximo alvo e se refazer.
const (
	entreColetas  = 0.6
	preparoDaLuta = 3.0
)

// tabelaTempo são os segundos por unidade no passo i, com o equipamento e o nível de agora. Só a oficina tem tempo
// exato e serve de mínimo; coleta e caça são médias, e a realidade fica dos dois lados delas.
func tabelaTempo(m *Mundo, p *Jogador, e *EstadoPlano, i int) (seg float64, minimo, ok bool) {
	s := e.Plano.Passos[i]
	switch s.Acao {
	case "coletar":
		r := RECURSOS[alvoTexto(s)]
		return float64(m.duracaoDaColeta(p, r, ferramentaNoPasso(p, e, i, ferramentaDaPericia[r.Pericia])))/1000 + entreColetas, false, true
	case "fabricar":
		return float64(RECEITAS[itemTextoID(s)].Tempo) / 1000, true, true
	default:
		c := CRIATURAS[alvoTexto(s)]
		if c.Chefe || c.Nivel > m.Nivel(p, PericiaCombate)+3 {
			return 0, false, false
		}
		// A tabela é de quem está no nível da criatura; quem bate mais forte acaba antes.
		golpe := math.Max(1, m.Ataque(p)*100/(100+4*float64(c.Defesa)))
		luta := (math.Ceil(float64(c.Vida)/golpe)-1)*GOLPE/1000 + preparoDaLuta
		return math.Min(Esforco("cacar", alvoTexto(s)), luta), false, true
	}
}

// ferramentaNoPasso é a que estará vestida no passo i: a do último equipar até lá, ou a de agora.
func ferramentaNoPasso(p *Jogador, e *EstadoPlano, i int, slot Slot) string {
	for j := i - 1; j >= maxInt(0, e.Indice); j-- {
		if s := e.Plano.Passos[j]; s.Acao == "equipar" && ITENS[itemTextoID(s)].Slot == slot {
			return itemTextoID(s)
		}
	}
	return p.D.Equipado[slot]
}

// relogio adianta o fôlego ao longo da previsão: um passo gasta as horas cheias com que o seguinte contaria.
type relogio struct {
	folego *Folego // cópia; nil se o personagem não tem fôlego
	agora  int64
}

func novoRelogio(m *Mundo, p *Jogador) *relogio {
	r := &relogio{agora: m.Agora}
	if f := m.folego(p); f != nil {
		c := *f
		r.folego = &c
	}
	return r
}

// gastar passa `seg` segundos de trabalho. Se for coleta, `seg` supõe rendimento cheio, e o que falta render
// vira mais tempo: o passo conta itens, não tentativas. Devolve os segundos que passam.
func (r *relogio) gastar(seg float64, coleta bool) float64 {
	f := r.folego
	if f == nil {
		return seg
	}
	falta, total := seg*1000, 0.0
	for volta := 0; falta > 0 && volta < 100; volta++ {
		rende := 1.0
		if coleta {
			rende = f.rende()
		}
		trecho := f.Dia + ecoDiaMs - r.agora // o fôlego renova na virada do dia
		if resta := f.resta(); resta > 0 {
			trecho = min64(trecho, resta)
		}
		if trecho <= 0 {
			f.virar(f.Dia + ecoDiaMs)
			continue
		}
		t := math.Min(falta/rende, float64(trecho))
		falta -= t * rende
		if falta < 1 {
			falta = 0
		}
		total += t
		ms := int64(math.Ceil(t))
		f.Gasto += ms
		r.agora += ms
	}
	return (total + falta) / 1000
}

func itemTextoID(p Passo) string {
	if p.Item == nil {
		return ""
	}
	return *p.Item
}

func prevFuturo(m *Mundo, p *Jogador, e *EstadoPlano, i int) Previsao {
	return prevDoPasso(m, p, e, i, novoRelogio(m, p))
}

func prevDoPasso(m *Mundo, p *Jogador, e *EstadoPlano, i int, rel *relogio) Previsao {
	s := e.Plano.Passos[i]
	if i < len(e.Duracoes) && e.Duracoes[i] != nil && e.Volta > 0 {
		return prevSeg(segDeMs(float64(e.Duracoes[i].MS)), "volta_anterior", false)
	}
	if acoesQueContam[s.Acao] {
		t, minimo, ok := tabelaTempo(m, p, e, i)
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
		return prevTabela(rel.gastar(t*float64(q), s.Acao == "coletar"), minimo)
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
	if s.Acao == "masmorra" {
		return prevNada("a luta da masmorra não tem tempo previsível")
	}
	if s.Acao == "evento" {
		return prevNada("depende do horário e da luta do evento")
	}
	if s.Acao == "seguir" && (s.Segundos == nil || *s.Segundos == 0) {
		return prevNada("seguir sem prazo não termina sozinho")
	}
	return prevSeg(0, "tabela", true)
}

// prevTabela arredonda um mínimo para baixo: "pelo menos" não pode passar do que levou.
func prevTabela(seg float64, minimo bool) Previsao {
	if minimo {
		return prevSeg(int(seg), "tabela", true)
	}
	return prevSeg(jsRound(seg), "tabela", false)
}

func prevAtual(m *Mundo, p *Jogador, e *EstadoPlano, rel *relogio) Previsao {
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
		if base := maxInt(1, e.FeitoAntes); e.PrimeiroEm != nil && e.Feito-base >= 2 {
			ritmo = float64(ms-*e.PrimeiroEm) / float64(e.Feito-base)
		}
		if ritmo > 0 && e.PrimeiroEm != nil && ms-*e.PrimeiroEm >= 15_000 && !CRIATURAS[alvoTexto(s)].Chefe {
			seg := ritmo * float64(resta) / 1000
			if s.Acao == "coletar" && rel.folego != nil {
				seg *= rel.folego.rende() // o ritmo medido já traz o rendimento de agora
			}
			return prevSeg(jsRound(rel.gastar(seg, s.Acao == "coletar")), "ritmo_atual", false)
		}
		if e.Indice < len(e.Duracoes) && e.Duracoes[e.Indice] != nil && e.Duracoes[e.Indice].Feito > 0 && e.Volta > 0 {
			antes := e.Duracoes[e.Indice]
			return prevSeg(segDeMs((float64(antes.MS)/float64(antes.Feito))*float64(resta)), "volta_anterior", false)
		}
		t, minimo, ok := tabelaTempo(m, p, e, e.Indice)
		if !ok {
			if CRIATURAS[alvoTexto(s)].Chefe {
				return prevNada("luta com chefe não tem tempo previsível")
			}
			return prevNada("alvo bem acima do seu nível; a previsão aparece depois dos primeiros abates")
		}
		seg := t * float64(resta)
		if pr := p.Progresso; pr != nil && pr.Tipo == "fabricar" && s.Acao == "fabricar" { // a peça em curso já andou
			seg -= float64(int64(pr.Dur)-max64i(0, pr.Fim-m.Agora)) / 1000
		}
		return prevTabela(rel.gastar(seg, s.Acao == "coletar"), minimo)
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
	if s.Acao == "masmorra" {
		return prevNada("a luta da masmorra não tem tempo previsível")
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
	if s.Acao == "equipar" || s.Acao == "comer" || s.Acao == "largar" { // na hora, sem viagem
		return prevSeg(0, "tabela", true)
	}
	if len(p.Rota) > 0 {
		return prevSeg(jsRound(float64(len(p.Rota))*0.23), "rota", false)
	}
	return prevNada("sem dados ainda")
}

func somarPrevisoes(l []Previsao) Previsao {
	total := 0
	piso, estimado, tabela := false, false, false
	for _, x := range l {
		if x.Segundos == nil {
			return prevNada(x.Motivo)
		}
		total += *x.Segundos
		piso = piso || x.Piso
		// Uma parcela estimada, ou um prazo que pode acabar antes, tira da soma a garantia de ser o mínimo.
		estimado = estimado || !(x.Piso || (x.Base == "prazo" && x.Motivo == ""))
		tabela = tabela || x.Base == "tabela" || x.Motivo == motivoSemViagem
	}
	v := prevSeg(total, "soma", piso && !estimado)
	if tabela {
		v.Motivo = motivoSemViagem
	}
	return v
}

const motivoSemViagem = "o que é de tabela não conta a viagem"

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
	rel := novoRelogio(m, p)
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
		agora = prevAtual(m, p, e, rel)
		listaV := []Previsao{agora}
		for i := e.Indice + 1; i < len(l); i++ {
			listaV = append(listaV, prevDoPasso(m, p, e, i, rel))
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
			listaC = append(listaC, prevDoPasso(m, p, e, i, rel))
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
	var consumido map[string]int
	if e.Ganhos != nil {
		if len(e.Ganhos.Comidos) > 0 {
			consumido = copiaMapaInt(e.Ganhos.Comidos)
		}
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
			Consumido:        consumido,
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

// duracaoMinima é Duracao arredondada para baixo.
func duracaoMinima(s int) string {
	switch {
	case s < 120:
		return fmt.Sprintf("%d s", s)
	case s < 5400:
		return Duracao(s - s%60)
	}
	return Duracao(s - s%360)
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
	pref, tempo := "cerca de ", Duracao(*v.Segundos)
	if v.Piso {
		pref, tempo = "pelo menos ", duracaoMinima(*v.Segundos)
	}
	mot := ""
	if v.Motivo != "" {
		mot = fmt.Sprintf(" (%s)", v.Motivo)
	}
	return fmt.Sprintf("%s%s %s%s", pref, tempo, basePrevisao[v.Base], mot)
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
	gasto := ""
	if len(g.Ganho.Consumido) > 0 {
		partes := []string{}
		for _, k := range chavesOrdenadas(g.Ganho.Consumido) {
			partes = append(partes, fmt.Sprintf("-%d %s", g.Ganho.Consumido[k], k))
		}
		gasto = " Comida usada: " + strings.Join(partes, ", ") + "."
	}
	return strings.Join([]string{
		fmt.Sprintf("Andamento: %d/%d passos concluídos%s. Agora: %s. %s de trabalho (%s).",
			g.PassosConcluidos, g.PassosTotal, passoTxt, g.Atividade, Duracao(g.AtivoSegundos), temposTxt),
		fmt.Sprintf("Falta neste passo: %s. Falta no plano: %s%s.",
			faltaPasso, DizerPrevisao(g.PrevisaoPlano), voltaExtra),
		fmt.Sprintf("Ganho real: %s.%s Previsto até aqui (média de caça, sem vendas): %s.",
			listaG(g.Ganho.Real), gasto, listaG(g.Ganho.PrevistoAteAgora)),
	}, "\n")
}
