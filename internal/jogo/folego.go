package jogo

import (
	"fmt"
	"math"
)

// O fôlego é quanto da atividade do dia rende por inteiro. Ele é um só por personagem: pessoa, rotina e
// agente gastam do mesmo. Só caçar, coletar e fabricar gastam. Contratos, missões e eventos pagam por
// inteiro, porque já têm o próprio limite.
const (
	horaMs int64 = 3_600_000

	FOLEGO_CHEIO  = 6 * horaMs  // até aqui, no dia, tudo rende 100%
	FOLEGO_METADE = 10 * horaMs // daqui até aqui, metade; depois, um décimo
	DESCANSO_MAX  = 12 * horaMs

	RENDE_METADE   = 0.5
	RENDE_MINIMO   = 0.1
	BONUS_DESCANSO = 0.5 // só na experiência: ouro e itens não recebem, para não inflar a economia

	// CHEFES_INTEIROS são as vitórias do dia contra chefes do mapa que pagam por inteiro e não gastam fôlego.
	CHEFES_INTEIROS = 2
	// danoDeQuemLutou é a parte da vida do chefe que dá direito ao saque.
	danoDeQuemLutou = 0.04
)

// Folego é o que fica gravado no personagem. Quem é de antes dele começa com o dia inteiro e sem descanso.
type Folego struct {
	Dia      int64 `json:"dia"`                // início do dia do jogo a que a conta se refere
	Gasto    int64 `json:"gasto"`              // ms de atividade no dia
	Descanso int64 `json:"descanso,omitempty"` // ms de horas cheias que sobraram de outros dias
	Chefes   int   `json:"chefes,omitempty"`   // vitórias contra chefes no dia
}

// virar passa a conta para o dia pedido e guarda como descanso as horas cheias que sobraram.
func (f *Folego) virar(dia int64) bool {
	if dia <= f.Dia {
		return false
	}
	dias := (dia - f.Dia) / ecoDiaMs
	f.Descanso = min64(DESCANSO_MAX, f.Descanso+max64i(0, FOLEGO_CHEIO-f.Gasto)+(dias-1)*FOLEGO_CHEIO)
	f.Dia, f.Gasto, f.Chefes = dia, 0, 0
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
		p.Sujo = true
	} else if p.D.Folego.virar(dia) {
		p.Sujo = true
		m.Evento(p, "folego", "Um novo dia no vale. "+LinhaDoFolego(m, p))
	}
	return p.D.Folego
}

// gastaFolego diz se o que o personagem faz agora conta como atividade.
func (m *Mundo) gastaFolego(p *Jogador, f *Folego) bool {
	switch m.Atividade(p) {
	case AtividadeColetando, AtividadeFabricando:
		return true
	case AtividadeLutando:
		c, ok := m.Entidades[p.Foco.ID].(*CriaturaViva)
		if !ok || c.Evento != "" {
			return false
		}
		return !CRIATURAS[c.Tipo].Chefe || f.Chefes >= CHEFES_INTEIROS
	}
	return false
}

// respirar conta o tempo de atividade e avisa quando o rendimento muda.
func (m *Mundo) respirar(p *Jogador, dt int64) {
	f := m.folego(p)
	if f == nil || dt <= 0 || !m.gastaFolego(p, f) {
		return
	}
	antes := f.rende()
	if antes == 1 {
		f.Descanso = max64i(0, f.Descanso-dt)
	}
	f.Gasto += dt
	p.Sujo = true
	if f.rende() != antes {
		m.Evento(p, "folego", LinhaDoFolego(m, p))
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

// rendimentoNoChefe paga por inteiro as primeiras vitórias do dia de quem lutou de verdade.
func (m *Mundo) rendimentoNoChefe(p *Jogador, parte float64) Rendimento {
	r := m.rendimento(p)
	if f := m.folego(p); f != nil && f.Chefes < CHEFES_INTEIROS && parte >= danoDeQuemLutou {
		return Rendimento{math.Max(1, r.XP), 1}
	}
	return r
}

func (m *Mundo) venceuChefe(p *Jogador) {
	if f := m.folego(p); f != nil {
		f.Chefes++
		p.Sujo = true
	}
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

// pararSemFolego cumpre o "sem_folego: parar": guarda tudo no cofre e encerra o plano. Devolve true
// enquanto cuidar disso.
func (m *Mundo) pararSemFolego(p *Jogador, e *EstadoPlano, passo Passo) bool {
	if e.Plano.SemFolego != "parar" || !acoesQueContam[passo.Acao] || p.Progresso != nil {
		return false
	}
	if f := m.folego(p); f == nil || f.rende() == 1 {
		return false
	}
	leva := false
	for k := range p.D.Mochila {
		leva = leva || guardavel(k)
	}
	texto := "As horas cheias de hoje acabaram e o plano parou, como pedido."
	if leva {
		if !m.naEstrutura(p, "cofre", "") {
			return true
		}
		if m.depositar(p, "", math.MaxInt32) > 0 {
			texto += " O que ele juntou está no cofre."
		}
	}
	m.EncerrarPlano(p, "concluido", texto+" Elas renovam às 3 h de Brasília.")
	return true
}

// ValidarSemFolego confere o que o plano faz quando as horas cheias acabam.
func ValidarSemFolego(s string) error {
	if s != "" && s != "continuar" && s != "parar" {
		return fmt.Errorf(`sem_folego precisa ser "continuar" ou "parar".`)
	}
	return nil
}

// FolegoSaida é o fôlego como a tela e o agente o recebem.
type FolegoSaida struct {
	Rendimento int `json:"rendimento"`       // % de experiência, ouro e itens agora, sem o descanso
	Resta      int `json:"resta_minutos"`    // até o rendimento mudar; 0 se já está no mínimo
	Faixa      int `json:"faixa_minutos"`    // tamanho da faixa atual, para a barra
	Descanso   int `json:"descanso_minutos"` // com 50% a mais de experiência
	Chefes     int `json:"chefes_inteiros"`  // vitórias contra chefes que ainda pagam por inteiro hoje
	Renova     int `json:"renova_minutos"`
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
		Descanso: minutosDe(descanso), Chefes: maxInt(0, CHEFES_INTEIROS-f.Chefes),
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
- Sem horas cheias, nem toda coleta rende o item, e o passo coletar só conta as que renderam. A peça fabricada sai sempre inteira. Abates continuam valendo para contratos e missões, que pagam o prêmio inteiro. O fôlego também não reduz os eventos nem as %d primeiras vitórias do dia contra chefes.
- Horas cheias que sobram viram descanso (até %d horas), que dá %d%% a mais de experiência. Com rendimento baixo, prefira contratos, missões, eventos, mercado e fabricação.`,
		FOLEGO_CHEIO/horaMs, (FOLEGO_METADE-FOLEGO_CHEIO)/horaMs, jsRound(RENDE_METADE*100), jsRound(RENDE_MINIMO*100), CHEFES_INTEIROS, DESCANSO_MAX/horaMs, jsRound(BONUS_DESCANSO*100))
}

const guiaPlanosFolego = `
- sem_folego (opcional, ao lado de repetir): "parar" guarda tudo no cofre e encerra o plano quando as horas cheias do dia acabam; "continuar", o padrão, segue com rendimento menor.`

// GuiaFolego é a seção da wiki.
func GuiaFolego() SecaoGuia {
	return SecaoGuia{ID: "folego", Titulo: "Fôlego e descanso", Texto: []string{
		fmt.Sprintf("Todo dia você tem %d horas cheias para caçar, coletar e fabricar. Depois delas, por %d horas a experiência, o ouro e os itens vêm pela metade, e então em %d%%. A peça fabricada sai sempre inteira. Andar, conversar e negociar não gastam, e tudo renova às 3 h da manhã de Brasília.", FOLEGO_CHEIO/horaMs, (FOLEGO_METADE-FOLEGO_CHEIO)/horaMs, jsRound(RENDE_MINIMO*100)),
		fmt.Sprintf("As horas cheias que sobram viram descanso, até %d horas, e o descanso dá %d%% a mais de experiência. O fôlego não reduz contratos, missões, eventos nem as %d primeiras vitórias do dia contra chefes. O fôlego é do personagem: você, a rotina e o agente usam o mesmo.", DESCANSO_MAX/horaMs, jsRound(BONUS_DESCANSO*100), CHEFES_INTEIROS),
	}}
}
