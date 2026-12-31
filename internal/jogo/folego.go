package jogo

import (
	"fmt"
	"math"
)

// O fôlego é quanto da atividade do dia rende por inteiro. Ele é um só por personagem: pessoa, rotina e
// agente gastam do mesmo. Caçar, coletar e fabricar gastam fôlego. Missões da história e eventos não
// sofrem redução de fôlego; já o ouro e a experiência dos contratos acompanham o fôlego do momento (sem
// bônus de descanso), preservando a confiança e a contagem de abates em 100%.
const (
	horaMs int64 = 3_600_000

	FOLEGO_CHEIO  = 6 * horaMs  // até aqui, no dia, tudo rende 100%
	FOLEGO_METADE = 10 * horaMs // daqui até aqui, metade; depois, 5%
	DESCANSO_MAX  = 12 * horaMs

	RENDE_METADE   = 0.5
	RENDE_MINIMO   = 0.05
	BONUS_DESCANSO = 0.5 // só na experiência: ouro e itens não recebem, para não inflar a economia

	// danoDeQuemLutou é a parte da vida do chefe que dá direito ao saque.
	danoDeQuemLutou = 0.04
)

// Folego é o que fica gravado no personagem. Quem é de antes dele começa com o dia inteiro e sem descanso.
type Folego struct {
	Dia      int64 `json:"dia"`                // início do dia do jogo a que a conta se refere
	Gasto    int64 `json:"gasto"`              // ms de atividade no dia
	Descanso int64 `json:"descanso,omitempty"` // ms de horas cheias que sobraram de outros dias
	Vitorias int   `json:"vitorias,omitempty"` // vitórias cheias usadas no dia, em chefes e eventos
}

// virar passa a conta para o dia pedido e guarda como descanso as horas cheias que sobraram.
func (f *Folego) virar(dia int64) bool {
	if dia <= f.Dia {
		return false
	}
	dias := (dia - f.Dia) / ecoDiaMs
	f.Descanso = min64(DESCANSO_MAX, f.Descanso+max64i(0, FOLEGO_CHEIO-f.Gasto)+(dias-1)*FOLEGO_CHEIO)
	f.Dia, f.Gasto, f.Vitorias = dia, 0, 0
	return true
}

// rende é a parte da recompensa que a atividade paga agora.
func (f *Folego) rende() float64 {
	switch {
	case f.Gasto < FOLEGO_CHEIO:
		return 1
	case f.Gasto < FOLEGO_METADE:
		return RENDE_METADE
	}
	return RENDE_MINIMO
}

// resta são os ms até o rendimento mudar; 0 quando já está no mínimo.
func (f *Folego) resta() int64 {
	switch {
	case f.Gasto < FOLEGO_CHEIO:
		return FOLEGO_CHEIO - f.Gasto
	case f.Gasto < FOLEGO_METADE:
		return FOLEGO_METADE - f.Gasto
	}
	return 0
}

// folego devolve a conta do dia, ou nil para quem não tem fôlego: servidor sem ele e moradores, que
// abastecem o mercado e não sobem no ranking.
func (m *Mundo) folego(p *Jogador) *Folego {
	if !m.Folego || m.Moradores[p.D.ID] {
		return nil
	}
	dia := InicioDoDia(m.Agora)
	if p.D.Folego == nil {
		p.D.Folego = &Folego{Dia: dia}
		MarcarEuSujo(p, EuFolego)
	} else if p.D.Folego.virar(dia) {
		MarcarEuSujo(p, EuFolego)
		remedirRitmo(p)
		m.Evento(p, "folego", "Um novo dia no vale. "+LinhaDoFolego(m, p))
	}
	return p.D.Folego
}

// criaturaGastaFolego diz se golpear ou lutar contra esta criatura consome fôlego do dia.
func (m *Mundo) criaturaGastaFolego(p *Jogador, c *CriaturaViva, f *Folego) bool {
	if c == nil || f == nil {
		return false
	}
	if c.Evento != "" {
		return m.Desafios != nil && m.Desafios.EhRevanche(c.Evento, p)
	}
	return !CRIATURAS[c.Tipo].Chefe || f.Vitorias >= VITORIAS_CHEIAS
}

// gastaFolego diz se o que o personagem faz agora conta como atividade.
func (m *Mundo) gastaFolego(p *Jogador, f *Folego) bool {
	if p.RenasceEm != 0 {
		return false
	}
	switch m.Atividade(p) {
	case AtividadeColetando, AtividadeFabricando:
		return true
	case AtividadeLutando:
		c, ok := m.Entidades[p.Foco.ID].(*CriaturaViva)
		if ok && m.criaturaGastaFolego(p, c, f) {
			return true
		}
	}
	// A janela do ciclo do golpe (GOLPE = 1,2 s) continua contando mesmo se o personagem
	// der passos para longe durante a recarga, fechando kiting de fôlego via WebSocket.
	return m.Agora < p.FolegoLutaAte
}

// respirar conta o tempo de atividade e avisa quando o rendimento muda.
func (m *Mundo) respirar(p *Jogador, dt int64) {
	f := m.folego(p)
	if f == nil || dt <= 0 || !m.gastaFolego(p, f) {
		return
	}
	m.consumirFolego(p, f, dt)
}

// consumirFolego aplica dt ms de gasto no fôlego do dia e avisa quando o rendimento muda.
func (m *Mundo) consumirFolego(p *Jogador, f *Folego, dt int64) {
	if f == nil || dt <= 0 {
		return
	}
	antes := f.rende()
	antesRestaMin := minutosDe(f.resta())
	antesDescMin := minutosDe(min64(f.Descanso, f.resta()))
	if antes == 1 {
		if f.Descanso > 0 && f.Descanso <= dt {
			p.D.Sessao.remedir()
		}
		f.Descanso = max64i(0, f.Descanso-dt)
	}
	f.Gasto += dt
	m.naSessao(p, func(s *Sessao) { s.Folego += dt })
	p.Sujo = true
	MarcarDBSujo(p)
	depois := f.rende()
	if depois != antes || minutosDe(f.resta()) != antesRestaMin || minutosDe(min64(f.Descanso, f.resta())) != antesDescMin {
		MarcarEuSujo(p, EuFolego)
	}
	if depois != antes {
		remedirRitmo(p)
		m.Evento(p, "folego", LinhaDoFolego(m, p))
	}
}

// limitarRendimentoCarona impede que membros ociosos do grupo furem FOLEGO=1 recebendo
// rendimento (ou bônus de descanso) acima dos combatentes ativos do próprio grupo.
func limitarRendimentoCarona(proprio, combatentes Rendimento) Rendimento {
	xp := math.Min(math.Min(1, proprio.XP), combatentes.XP)
	saque := math.Min(proprio.Saque, combatentes.Saque)
	return Rendimento{XP: xp, Saque: saque}
}

// remedirRitmo faz o ritmo do passo valer só do rendimento novo em diante.
func remedirRitmo(p *Jogador) {
	p.D.Sessao.remedir()
	if e := p.D.Plano; e != nil && e.PrimeiroEm != nil {
		v := e.AtivoPasso
		e.PrimeiroEm, e.FeitoAntes = &v, e.Feito
	}
}

// Rendimento é por quanto se multiplica cada parte da recompensa.
type Rendimento struct {
	XP    float64
	Saque float64 // ouro e itens
}

func (m *Mundo) rendimento(p *Jogador) Rendimento {
	f := m.folego(p)
	if f == nil {
		return Rendimento{1, 1}
	}
	r := f.rende()
	if r == 1 && f.Descanso > 0 {
		return Rendimento{1 + BONUS_DESCANSO, 1}
	}
	return Rendimento{r, r}
}

// rendimentoNoChefe não deixa a falta de fôlego reduzir uma vitória cheia de quem lutou de verdade.
func (m *Mundo) rendimentoNoChefe(p *Jogador, parte float64) Rendimento {
	r := m.rendimento(p)
	if parte >= danoDeQuemLutou && m.temVitoriaCheia(p) {
		return Rendimento{math.Max(1, r.XP), 1}
	}
	return r
}

// parcial aplica o rendimento e sorteia a fração: arredondar sempre daria 0 ou o dobro em prêmios pequenos.
func (m *Mundo) parcial(v, r float64) int {
	if r == 1 {
		return jsRound(v)
	}
	v *= r
	n := math.Floor(v)
	if fr := v - n; fr > 1e-9 && m.sorte() < fr {
		n++
	}
	return int(n)
}

// veioItem decide se um item sai: com rendimento cheio, sempre.
func (m *Mundo) veioItem(r Rendimento) bool { return r.Saque >= 1 || m.sorte() < r.Saque }

// pararSemFolego cumpre "sem_folego: parar" (fim das horas cheias) e "sem_folego: minimo" (queda a 5%):
// guarda tudo no cofre e encerra o plano. Devolve true enquanto cuidar disso.
func (m *Mundo) pararSemFolego(p *Jogador, e *EstadoPlano, passo Passo) bool {
	if (e.Plano.SemFolego != "parar" && e.Plano.SemFolego != "minimo") || !acoesQueContam[passo.Acao] || p.Progresso != nil {
		return false
	}
	f := m.folego(p)
	if f == nil {
		return false
	}
	var texto string
	if e.Plano.SemFolego == "parar" {
		if f.rende() == 1 {
			return false
		}
		texto = "As horas cheias de hoje acabaram e o plano parou, como pedido."
	} else {
		if f.rende() > RENDE_MINIMO {
			return false
		}
		texto = "O fôlego de hoje chegou ao mínimo e o plano parou, como pedido."
	}
	leva := false
	for k := range p.D.Mochila {
		leva = leva || guardavel(k)
	}
	if leva {
		if !m.naEstrutura(p, "cofre", "") {
			return true
		}
		if m.depositar(p, "", math.MaxInt32) > 0 {
			texto += " O que ele juntou está no cofre."
		}
		if sobra := sobraDe(p.D.Mochila, ""); sobra != "" {
			texto += fmt.Sprintf(" O cofre lotou (%d) e ficou na mochila: %s.", ESPACOS_COFRE, sobra)
		}
	}
	m.EncerrarPlano(p, "concluido", texto+" Elas renovam às 3 h de Brasília.")
	return true
}

// ValidarSemFolego confere o que o plano faz quando o fôlego cai.
func ValidarSemFolego(s string) error {
	if s != "" && s != "continuar" && s != "parar" && s != "minimo" {
		return fmt.Errorf(`sem_folego precisa ser "continuar", "parar" ou "minimo".`)
	}
	return nil
}

// FolegoSaida é o fôlego como a tela e o agente o recebem.
type FolegoSaida struct {
	Rendimento int `json:"rendimento"`       // % de experiência, ouro e itens agora, sem o descanso
	Resta      int `json:"resta_minutos"`    // até o rendimento mudar; 0 se já está no mínimo
	Faixa      int `json:"faixa_minutos"`    // tamanho da faixa atual, para a barra
	Descanso   int `json:"descanso_minutos"` // com 50% a mais de experiência
	Renova     int `json:"renova_minutos"`
	// Vitorias são as vitórias cheias que restam hoje; VitoriaCheia, quanto cada uma vale no nível da pessoa.
	Vitorias     int                       `json:"vitorias_cheias"`
	VitoriaCheia map[string]ValorDaVitoria `json:"vitoria_cheia"`
}

func minutosDe(ms int64) int { return int(math.Ceil(float64(ms) / 60_000)) }

// DadosFolego devolve nil se o personagem não tem fôlego.
func DadosFolego(m *Mundo, p *Jogador) *FolegoSaida {
	f := m.folego(p)
	if f == nil {
		return nil
	}
	faixa, descanso := int64(0), int64(0)
	switch f.rende() {
	case 1:
		faixa, descanso = FOLEGO_CHEIO, min64(f.Descanso, f.resta())
	case RENDE_METADE:
		faixa = FOLEGO_METADE - FOLEGO_CHEIO
	}
	return &FolegoSaida{
		Rendimento: jsRound(f.rende() * 100), Resta: minutosDe(f.resta()), Faixa: minutosDe(faixa),
		Descanso: minutosDe(descanso), Vitorias: maxInt(0, VITORIAS_CHEIAS-f.Vitorias), VitoriaCheia: m.valoresDaVitoria(p),
		Renova: minutosDe(f.Dia + ecoDiaMs - m.Agora),
	}
}

// horasEMinutos escreve 200 como "3 h 20 min".
func horasEMinutos(min int) string {
	h, r := min/60, min%60
	switch {
	case h == 0:
		return fmt.Sprintf("%d min", r)
	case r == 0:
		return fmt.Sprintf("%d h", h)
	}
	return fmt.Sprintf("%d h %d min", h, r)
}

// LinhaDoFolego resume o fôlego em uma linha, ou "" se o personagem não tem.
func LinhaDoFolego(m *Mundo, p *Jogador) string {
	d := DadosFolego(m, p)
	if d == nil {
		return ""
	}
	renova := fmt.Sprintf(" Renova às 3 h de Brasília, em %s.", horasEMinutos(d.Renova))
	renova += fmt.Sprintf(" Vitórias cheias restantes hoje, em chefes e eventos: %d de %d", d.Vitorias, VITORIAS_CHEIAS)
	if d.Vitorias == 0 {
		renova += "; até o dia virar, vale o prêmio comum"
	}
	renova += "."
	switch {
	case d.Rendimento == 100 && d.Descanso > 0:
		return fmt.Sprintf("Fôlego: %s com rendimento cheio, %s com 50%% a mais de experiência pelo descanso.", horasEMinutos(d.Resta), horasEMinutos(d.Descanso)) + renova
	case d.Rendimento == 100:
		return fmt.Sprintf("Fôlego: %s com rendimento cheio.", horasEMinutos(d.Resta)) + renova
	case d.Resta > 0:
		return fmt.Sprintf("Fôlego: as horas cheias de hoje acabaram. Caçar e coletar rendem %d%% por mais %s; fabricar rende a peça inteira e %d%% da experiência.", d.Rendimento, horasEMinutos(d.Resta), d.Rendimento) + renova
	}
	return fmt.Sprintf("Fôlego: caçar e coletar rendem %d%% até o dia virar; fabricar rende a peça inteira e %d%% da experiência.", d.Rendimento, d.Rendimento) + renova
}

// guiaFolego é o que o guia do agente explica, só em servidor com fôlego.
func guiaFolego() string {
	return fmt.Sprintf(`
- Fôlego: a cada dia, as primeiras %d horas caçando, coletando ou fabricando rendem 100%%; as %d seguintes, %d%%; depois, %d%%. Vale para experiência, ouro e itens, e é um só para você, a rotina e o seu dono. Andar, negociar, conversar e esperar não gastam. Renova às 3 h de Brasília.
- Sem horas cheias, nem toda coleta rende o item, e o passo coletar só conta as que renderam. A peça fabricada sai sempre inteira. Abates continuam valendo para contratos e missões. Missões da história pagam sempre o prêmio inteiro; contratos pagam ouro e experiência conforme o fôlego do momento (sem bônus de descanso), mantendo confiança em 100%%, até %d contratos concluídos por dia (%d de Trabalho de fôlego) somando os 8 quadros. Eventos não sofrem redução de fôlego e pagam prêmio até %d vitórias por dia por evento.
- Vitória cheia: as %d primeiras vitórias do dia, somando chefes do mapa e eventos, pagam de 30 a 60 minutos de caça no seu nível (nunca mais do que um nível), mesmo sem horas cheias, e lutar com o chefe não gasta fôlego. Depois, vale o prêmio comum. Em eventos, só vencer conta; no chefe, é preciso causar ao menos 4%% do dano. Veja quanto vale em eventos(operacao: "detalhe").
- Horas cheias que sobram viram descanso (até %d horas), que dá %d%% a mais de experiência. Com rendimento baixo, prefira missões, eventos, mercado e masmorras.`,
		FOLEGO_CHEIO/horaMs, (FOLEGO_METADE-FOLEGO_CHEIO)/horaMs, jsRound(RENDE_METADE*100), jsRound(RENDE_MINIMO*100), CONTRATOS_POR_DIA, CONTRATOS_GRANDES_POR_DIA, VITORIAS_INTEIRAS, VITORIAS_CHEIAS, DESCANSO_MAX/horaMs, jsRound(BONUS_DESCANSO*100))
}

func guiaPlanosFolego() string {
	return fmt.Sprintf(`
- sem_folego (opcional, ao lado de repetir): "parar" guarda tudo no cofre e encerra o plano quando as horas cheias (100%%) acabam; "minimo" guarda e encerra quando o rendimento cai para o mínimo (%d%%, após %d h); "continuar", o padrão, segue com rendimento menor.`,
		jsRound(RENDE_MINIMO*100), FOLEGO_METADE/horaMs)
}

// GuiaFolego é a seção da wiki.
func GuiaFolego() SecaoGuia {
	return SecaoGuia{ID: "folego", Titulo: "Fôlego e descanso", Texto: []string{
		fmt.Sprintf("Todo dia você tem %d horas cheias para caçar, coletar e fabricar. Depois delas, por %d horas a experiência, o ouro e os itens vêm pela metade, e então em %d%%. A peça fabricada sai sempre inteira. Andar, conversar e negociar não gastam, e tudo renova às 3 h da manhã de Brasília.", FOLEGO_CHEIO/horaMs, (FOLEGO_METADE-FOLEGO_CHEIO)/horaMs, jsRound(RENDE_MINIMO*100)),
		fmt.Sprintf("As horas cheias que sobram viram descanso, até %d horas, e o descanso dá %d%% a mais de experiência. O fôlego não reduz missões da história, confiança de contratos nem eventos (que pagam prêmio até %d vitórias por dia por evento); já o ouro e a experiência dos contratos acompanham o fôlego do momento, sem bônus de descanso, com limite de %d contratos concluídos por dia (até %d grandes) somando os 8 quadros. Ele é do personagem: você, a rotina e o agente usam o mesmo.", DESCANSO_MAX/horaMs, jsRound(BONUS_DESCANSO*100), VITORIAS_INTEIRAS, CONTRATOS_POR_DIA, CONTRATOS_GRANDES_POR_DIA),
		fmt.Sprintf("As %d primeiras vitórias do dia, somando chefes do mapa e eventos, são vitórias cheias: cada uma vale de 30 a 60 minutos de caça no seu nível, sem passar de um nível inteiro. Depois delas, vencer paga o prêmio comum.", VITORIAS_CHEIAS),
		fmt.Sprintf("A partir do nível %d, cada nível pede 50%% a mais de experiência do que pedia antes. Quem já jogava teve a experiência convertida: ninguém perdeu nível nem o que já tinha andado até o próximo.", NIVEL_DO_CUSTO),
	}}
}
