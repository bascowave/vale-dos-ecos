// Limites econômicos do agente (K#6): proteção autoritativa no servidor contra
// prompt-injection induzindo o agente a operar o mercado ou drenar o ouro da conta.
package jogo

import (
	"fmt"
	"strings"
)

const (
	// AgenteJanelaOuroMs é a janela deslizante (1 hora) do teto de gasto de ouro do agente.
	AgenteJanelaOuroMs int64 = 3_600_000
	// AgenteTetoOuroMax é o maior teto configurável pelo jogador (sanidade de entrada).
	AgenteTetoOuroMax int64 = 10_000_000

	maxRegistrosGastoAgente = 120
)

// LimitesAgenteSaida resume os limites econômicos configurados pelo dono para o agente.
type LimitesAgenteSaida struct {
	MercadoPermitido bool  `json:"mercado_permitido"`
	TetoOuroHora     int64 `json:"teto_ouro_hora"`
	GastoOuroHora    int64 `json:"gasto_ouro_hora"`
	RestaOuroHora    int64 `json:"resta_ouro_hora"` // -1 quando sem teto
}

// AgenteMercadoPermitido diz se o dono liberou o uso do mercado entre jogadores para o agente.
func (m *Mundo) AgenteMercadoPermitido(p *Jogador) bool {
	if p == nil || p.D == nil {
		return false
	}
	return !p.D.AgenteMercadoBloqueado
}

// AgentePodeUsarMercado devolve "" se o agente pode operar o mercado, ou o motivo da recusa.
func (m *Mundo) AgentePodeUsarMercado(p *Jogador) string {
	if !m.AgenteMercadoPermitido(p) {
		return "O dono desligou o uso do mercado pelo agente. Peça para liberar no painel \"Eco\" do jogo."
	}
	return ""
}

func (m *Mundo) podarGastosAgente(p *Jogador) {
	if p == nil || p.D == nil || len(p.D.AgenteGastos) == 0 {
		return
	}
	corte := m.Agora - AgenteJanelaOuroMs
	vivos := p.D.AgenteGastos[:0]
	for _, g := range p.D.AgenteGastos {
		if g.Ouro > 0 && g.Em > corte {
			vivos = append(vivos, g)
		}
	}
	if len(vivos) == 0 {
		p.D.AgenteGastos = nil
	} else {
		p.D.AgenteGastos = vivos
	}
}

// AgenteGastoNaHora devolve quanto ouro o agente gastou ou reteve nos últimos 60 minutos.
// Seguro em cópias somente leitura (JogadorLeitura).
func (m *Mundo) AgenteGastoNaHora(p *Jogador) int64 {
	if p == nil || p.D == nil || len(p.D.AgenteGastos) == 0 {
		return 0
	}
	corte := m.Agora - AgenteJanelaOuroMs
	var total int64
	if !p.leitura {
		m.podarGastosAgente(p)
	}
	for _, g := range p.D.AgenteGastos {
		if g.Ouro > 0 && g.Em > corte {
			total += g.Ouro
		}
	}
	return total
}

// AgenteRestaOuroHora devolve quanto o agente ainda pode gastar na hora atual, ou -1 se não há teto.
func (m *Mundo) AgenteRestaOuroHora(p *Jogador) int64 {
	if p == nil || p.D == nil || p.D.AgenteTetoOuroHora <= 0 {
		return -1
	}
	resta := p.D.AgenteTetoOuroHora - m.AgenteGastoNaHora(p)
	if resta < 0 {
		return 0
	}
	return resta
}

// AgentePodeGastar confere se o agente pode gastar ou reter `valor` de ouro dentro do teto/hora.
func (m *Mundo) AgentePodeGastar(p *Jogador, valor int64) string {
	if p == nil || p.D == nil || valor <= 0 || p.D.AgenteTetoOuroHora <= 0 {
		return ""
	}
	gasto := m.AgenteGastoNaHora(p)
	if gasto+valor > p.D.AgenteTetoOuroHora {
		resta := max64i(0, p.D.AgenteTetoOuroHora-gasto)
		return fmt.Sprintf("Limite de gasto do agente atingido (%d/%d de ouro na última hora; restam %d). Ajuste no painel \"Eco\" ou aguarde a janela liberar.", gasto, p.D.AgenteTetoOuroHora, resta)
	}
	return ""
}

// RegistrarGastoAgente contabiliza ouro gasto ou retido pelo agente na janela deslizante de 1 hora.
func (m *Mundo) RegistrarGastoAgente(p *Jogador, valor int64) {
	if p == nil || p.D == nil || p.leitura || valor <= 0 {
		return
	}
	m.podarGastosAgente(p)
	n := len(p.D.AgenteGastos)
	if n > 0 && p.D.AgenteGastos[n-1].Em == m.Agora {
		p.D.AgenteGastos[n-1].Ouro += valor
	} else {
		p.D.AgenteGastos = append(p.D.AgenteGastos, GastoAgente{Em: m.Agora, Ouro: valor})
	}
	// Compacta registros muito frequentes por minuto (mantendo o timestamp mais recente do balde,
	// portanto sempre conservador) para limitar o tamanho no JSON persistido.
	if len(p.D.AgenteGastos) > maxRegistrosGastoAgente {
		comp := make([]GastoAgente, 0, 64)
		for _, g := range p.D.AgenteGastos {
			minuto := g.Em / 60_000
			if k := len(comp); k > 0 && comp[k-1].Em/60_000 == minuto {
				comp[k-1].Ouro += g.Ouro
				if g.Em > comp[k-1].Em {
					comp[k-1].Em = g.Em
				}
			} else {
				comp = append(comp, g)
			}
		}
		p.D.AgenteGastos = comp
	}
	MarcarEuSujo(p, EuAgenteLimites)
}

// ConfigurarLimitesAgente aplica as preferências econômicas do dono (aba Eco -> Agente de IA).
func (m *Mundo) ConfigurarLimitesAgente(p *Jogador, mercado *bool, tetoOuroHora *int64) Resultado {
	if p == nil || p.D == nil {
		return Falha("Personagem indisponível.")
	}
	if tetoOuroHora != nil {
		if *tetoOuroHora < 0 || *tetoOuroHora > AgenteTetoOuroMax {
			return Falha(fmt.Sprintf("O teto de ouro por hora precisa ficar entre 0 e %d.", AgenteTetoOuroMax))
		}
		p.D.AgenteTetoOuroHora = *tetoOuroHora
	}
	if mercado != nil {
		p.D.AgenteMercadoBloqueado = !*mercado
	}
	MarcarEuSujo(p, EuAgenteLimites)
	MarcarDBSujo(p)
	return Resultado{Ok: true}
}

func planoUsaMercado(plano Plano) bool {
	for _, s := range plano.Passos {
		if s.Acao == "anunciar" || s.Acao == "encomendar" {
			return true
		}
	}
	return false
}

// DadosLimitesAgente devolve os limites econômicos quando há alguma restrição ativa (nil no padrão livre).
func DadosLimitesAgente(m *Mundo, p *Jogador) *LimitesAgenteSaida {
	if p == nil || p.D == nil || (!p.D.AgenteMercadoBloqueado && p.D.AgenteTetoOuroHora <= 0) {
		return nil
	}
	return &LimitesAgenteSaida{
		MercadoPermitido: !p.D.AgenteMercadoBloqueado,
		TetoOuroHora:     p.D.AgenteTetoOuroHora,
		GastoOuroHora:    m.AgenteGastoNaHora(p),
		RestaOuroHora:    m.AgenteRestaOuroHora(p),
	}
}

// LinhaLimitesAgente resume os limites econômicos do agente para o texto de observar, ou "" quando livres.
func LinhaLimitesAgente(m *Mundo, p *Jogador) string {
	d := DadosLimitesAgente(m, p)
	if d == nil {
		return ""
	}
	partes := []string{}
	if !d.MercadoPermitido {
		partes = append(partes, "mercado desligado pelo dono")
	}
	if d.TetoOuroHora > 0 {
		partes = append(partes, fmt.Sprintf("teto de ouro %d/h (gasto %d, restam %d)", d.TetoOuroHora, d.GastoOuroHora, d.RestaOuroHora))
	}
	return "Limites do Eco: " + strings.Join(partes, "; ") + "."
}
