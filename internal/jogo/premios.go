// Prêmios de evento: sorteio, registro e entrega única. Experiência, ouro e fragmentos saem na hora;
// itens vão ao cofre e, sem lugar, esperam na caixa.
package jogo

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// PremioEvento é o prêmio sorteado ao fim de um evento ou meta semanal.
type PremioEvento struct {
	Nome       string         `json:"nome"`
	XP         int            `json:"xp"`
	Modo       string         `json:"modo"` // "h" | "r" | "a"
	Ouro       int64          `json:"ouro"`
	Fragmentos int            `json:"fragmentos"`
	Itens      map[string]int `json:"itens"`
	Cheia      bool           `json:"cheia,omitempty"` // vitória cheia do dia (veja vitoria_cheia.go)
}

// VITORIAS_INTEIRAS é o limite de vitórias premiadas por dia e por evento.
const VITORIAS_INTEIRAS = 3

// DadosSorteioPremio fornece os parâmetros de sorteio de um prêmio.
type DadosSorteioPremio struct {
	Nivel        int
	VitoriasHoje int
	Parte        float64
	Modo         string
}

// SortearPremio sorteia uma única vez o prêmio de um participante.
// Após VITORIAS_INTEIRAS no mesmo dia, o evento não paga mais prêmio (mantém apenas pontos e ajuda).
func SortearPremio(m Modelo, d DadosSorteioPremio, sorte func() float64) PremioEvento {
	if d.VitoriasHoje >= VITORIAS_INTEIRAS {
		return PremioEvento{
			Nome:  m.Nome,
			Modo:  d.Modo,
			Itens: map[string]int{},
		}
	}
	t := m.Premio
	q := d.Parte
	entre := func(f [2]int) float64 { return float64(f[0]) + sorte()*float64(f[1]-f[0]) }
	acima := d.Nivel - m.Recomendado[1]
	if acima < 0 {
		acima = 0
	}
	itens := map[string]int{}
	for _, k := range chavesOrdenadas(t.Itens) {
		n := jsRound(entre(t.Itens[k]) * q)
		if n > 0 {
			itens[k] = n
		}
	}
	if d.Parte >= 1 {
		for _, r := range t.Raros {
			if sorte() < r.Chance {
				itens[r.Item]++
			}
		}
	}
	fatorXP := 1 - float64(acima)*0.075
	if fatorXP < 0.25 {
		fatorXP = 0.25
	}
	frag := 0
	if d.Parte >= 1 {
		frag = t.Fragmentos
	}
	return PremioEvento{
		Nome:       m.Nome,
		Modo:       d.Modo,
		XP:         jsRound(float64(t.XP) * q * fatorXP),
		Ouro:       int64(jsRound(entre(t.Ouro) * q)),
		Fragmentos: frag,
		Itens:      itens,
	}
}

// DescreverPremio formata o prêmio em português legível.
func DescreverPremio(p PremioEvento) string {
	partes := []string{}
	if p.XP > 0 {
		partes = append(partes, fmt.Sprintf("%d de experiência em %s", p.XP, PERICIAS[string(PericiaCombate)]))
	}
	if p.Ouro > 0 {
		partes = append(partes, fmt.Sprintf("%d de ouro", p.Ouro))
	}
	if p.Fragmentos > 0 {
		suf := ""
		if p.Fragmentos > 1 {
			suf = "s"
		}
		partes = append(partes, fmt.Sprintf("%d fragmento%s de eco", p.Fragmentos, suf))
	}
	for _, k := range chavesOrdenadas(p.Itens) {
		if p.Itens[k] > 0 {
			partes = append(partes, fmt.Sprintf("%d× %s", p.Itens[k], ITENS[k].Nome))
		}
	}
	if len(partes) == 0 {
		return "nada"
	}
	return strings.Join(partes, ", ")
}

// CaixaItem representa itens aguardando espaço no cofre.
type CaixaItem struct {
	Nome  string         `json:"nome"`
	Itens map[string]int `json:"itens"`
}

// Premios gerencia registro, pagamento idempotente, caixa e trocas de fragmentos.
type Premios struct {
	mundo     *Mundo
	banco     *Banco
	pendentes map[int64]bool
	em        int64
}

// NewPremios carrega as contas com recompensas pendentes no banco.
func NewPremios(m *Mundo, b *Banco) *Premios {
	pend := map[int64]bool{}
	if ids, err := b.ContasComPendencia(); err == nil {
		for _, id := range ids {
			pend[id] = true
		}
	}
	return &Premios{mundo: m, banco: b, pendentes: pend}
}

// Criar registra um prêmio único para (origem, conta). Repetir não duplica nem é erro.
// Chamar dentro de uma transação e devolver o erro a ela: sem o prêmio gravado, nada do resto pode valer.
func (pr *Premios) Criar(origem string, conta int64, premio PremioEvento) error {
	_, err := pr.CriarContando(origem, conta, premio)
	return err
}

// CriarContando registra um prêmio único para (origem, conta) e informa se ele foi realmente criado agora.
func (pr *Premios) CriarContando(origem string, conta int64, premio PremioEvento) (bool, error) {
	if premio.Itens == nil {
		premio.Itens = map[string]int{}
	}
	pj, _ := json.Marshal(premio)
	ij, _ := json.Marshal(premio.Itens)
	return pr.banco.CriarRecompensa(origem, conta, string(pj), string(ij), pr.mundo.Agora)
}

// Avisar sinaliza que a conta tem algo a receber após confirmação da transação.
func (pr *Premios) Avisar(conta int64) {
	pr.pendentes[conta] = true
	pr.em = 0
}

// Tick tenta entregar prêmios pendentes aos jogadores online a cada 2 s.
func (pr *Premios) Tick() {
	if len(pr.pendentes) == 0 || pr.mundo.Agora < pr.em {
		return
	}
	pr.em = pr.mundo.Agora + 2000
	ids := make([]int64, 0, len(pr.pendentes))
	for id := range pr.pendentes {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, conta := range ids {
		if p := pr.mundo.Jogadores[conta]; p != nil {
			pr.mundo.Isolar(fmt.Sprintf("premio%d", conta), func() { pr.Pagar(p) })
		}
	}
}

// Pagar entrega prêmios de forma idempotente (repetir ou reiniciar nunca paga duas vezes).
func (pr *Premios) Pagar(p *Jogador) {
	w := pr.mundo
	conta := p.D.ID
	linhas, err := pr.banco.RecompensasPendentes(conta)
	if err != nil {
		return
	}
	for _, l := range linhas {
		cabem := ESPACOS_COFRE - Contar(p.D.Cofre)
		if l.PagoEm != nil && cabem <= 0 {
			continue
		}
		_ = w.Atomico([]int64{conta}, func() error {
			var premio PremioEvento
			var resta map[string]int
			if err := json.Unmarshal([]byte(l.Premio), &premio); err != nil {
				return err
			}
			if err := json.Unmarshal([]byte(l.Resta), &resta); err != nil {
				resta = map[string]int{}
			}
			nova := pr.banco.MarcarPaga(l.Origem, conta, w.Agora)
			if !nova && l.PagoEm == nil {
				return nil
			}
			if nova {
				if premio.XP > 0 {
					w.GanharXp(p, PericiaCombate, premio.XP, premio.Modo)
				}
				w.GanharOuro(p, premio.Ouro, "eventos")
				if premio.Fragmentos > 0 {
					p.D.Fragmentos += premio.Fragmentos
				}
			}
			vaga := cabem
			veio := 0
			for _, k := range chavesOrdenadas(resta) {
				n := resta[k]
				q := n
				if vaga < q {
					q = vaga
				}
				if q <= 0 {
					continue
				}
				vaga -= q
				veio += q
				w.Guardar(p, k, q)
				if q == n {
					delete(resta, k)
				} else {
					resta[k] = n - q
				}
			}
			falta := Contar(resta)
			restaJSON, _ := json.Marshal(resta)
			var entregue *int64
			if falta == 0 {
				v := w.Agora
				entregue = &v
			}
			if err := pr.banco.BaixarRecompensa(l.Origem, conta, string(restaJSON), entregue); err != nil {
				return err
			}
			if nova {
				suf := ""
				if Contar(premio.Itens) > 0 {
					if falta > 0 {
						suf = fmt.Sprintf(" O cofre encheu: %d item(ns) esperam na caixa de recompensas, sem prazo.", falta)
					} else {
						suf = " Os itens estão no cofre."
					}
				}
				w.Evento(p, "premio", fmt.Sprintf("%s: %s.%s", premio.Nome, DescreverPremio(premio), suf))
			} else if veio > 0 {
				w.Evento(p, "premio", fmt.Sprintf("Caixa de recompensas: %d item(ns) de %s foram para o cofre.", veio, premio.Nome))
			}
			MarcarEuSujo(p, EuOuro|EuXP|EuCofre|EuDicas)
			return pr.banco.Salvar(p.D.ID, p.D)
		})
	}
	if restam, err := pr.banco.RecompensasPendentes(conta); err == nil && len(restam) == 0 {
		delete(pr.pendentes, conta)
	}
}

// TemPendencia informa se a conta tem itens pendentes registrados em memória (chamar sob trava do mundo).
func (pr *Premios) TemPendencia(conta int64) bool {
	return pr != nil && pr.pendentes[conta]
}

// Caixa devolve os prêmios já pagos com itens aguardando espaço no cofre.
func (pr *Premios) Caixa(conta int64) []CaixaItem {
	if !pr.pendentes[conta] {
		return []CaixaItem{}
	}
	linhas, err := pr.banco.RecompensasPendentes(conta)
	if err != nil {
		return []CaixaItem{}
	}
	return caixaDeLinhas(linhas)
}

// CaixaSemTrava devolve os prêmios já pagos com itens aguardando espaço no cofre usando o pool somente leitura.
func (pr *Premios) CaixaSemTrava(conta int64) []CaixaItem {
	linhas, err := pr.banco.RecompensasPendentesRapido(conta)
	if err != nil {
		return []CaixaItem{}
	}
	return caixaDeLinhas(linhas)
}

func caixaDeLinhas(linhas []LinhaRecompensa) []CaixaItem {
	out := []CaixaItem{}
	for _, l := range linhas {
		if l.PagoEm == nil {
			continue
		}
		var premio PremioEvento
		var resta map[string]int
		_ = json.Unmarshal([]byte(l.Premio), &premio)
		_ = json.Unmarshal([]byte(l.Resta), &resta)
		out = append(out, CaixaItem{Nome: premio.Nome, Itens: resta})
	}
	return out
}

// Trava explica por que a troca não pode ser feita agora, ou devolve "".
func (pr *Premios) Trava(p *Jogador, id string) string {
	t, ok := TROCAS[id]
	if !ok {
		return fmt.Sprintf(`Não há troca "%s". Opções: %s.`, id, strings.Join(OrdemTrocas, ", "))
	}
	if t.Titulo != "" {
		for _, tt := range p.D.Titulos {
			if tt == t.Titulo {
				return "Você já tem esse título."
			}
		}
	}
	if p.D.Fragmentos < t.Fragmentos {
		return fmt.Sprintf("%s custa %d fragmentos de eco e você tem %d.", t.Nome, t.Fragmentos, p.D.Fragmentos)
	}
	if p.D.Ouro < t.Ouro {
		return fmt.Sprintf("%s custa também %d de ouro.", t.Nome, t.Ouro)
	}
	faltam := []string{}
	for _, k := range chavesOrdenadas(t.Itens) {
		n := t.Itens[k]
		if p.D.Mochila[k]+p.D.Cofre[k] < n {
			faltam = append(faltam, fmt.Sprintf("%d× %s", n, ITENS[k].Nome))
		}
	}
	if len(faltam) > 0 {
		return "Faltam materiais: " + strings.Join(faltam, ", ") + "."
	}
	if t.Item != "" && Contar(p.D.Cofre) >= ESPACOS_COFRE {
		return "O cofre está cheio."
	}
	return ""
}

// Trocar resgata uma troca por fragmentos de eco com atomicidade.
func (pr *Premios) Trocar(p *Jogador, id string) Resultado {
	if p.RenasceEm != 0 {
		return Falha("Você está caído.")
	}
	if nao := pr.Trava(p, id); nao != "" {
		return Falha(nao)
	}
	t := TROCAS[id]
	w := pr.mundo
	err := w.Atomico([]int64{p.D.ID}, func() error {
		p.D.Fragmentos -= t.Fragmentos
		w.GastarOuro(p, t.Ouro, "trocas")
		for _, k := range chavesOrdenadas(t.Itens) {
			n := t.Itens[k]
			m := p.D.Mochila[k]
			if n < m {
				m = n
			}
			if m > 0 {
				w.TirarDe(p.D.Mochila, k, m)
			}
			if n > m {
				w.TirarDe(p.D.Cofre, k, n-m)
			}
			w.naSessao(p, func(s *Sessao) { mais(&s.Usados, k, t.Itens[k]) })
		}
		if t.Item != "" {
			w.Guardar(p, t.Item, 1)
		}
		if t.Titulo != "" {
			p.D.Titulos = append(p.D.Titulos, t.Titulo)
			p.D.Titulo = t.Titulo
		}
		MarcarEuSujo(p, EuOuro|EuInv|EuCofre|EuAparencia)
		return pr.banco.Salvar(p.D.ID, p.D)
	})
	if err != nil {
		return Falha("Não foi possível concluir a troca agora.")
	}
	onde := "Aparece no seu perfil."
	if t.Item != "" {
		onde = "Está no cofre."
	}
	return Resultado{Ok: true, Valor: fmt.Sprintf("%s: troca feita. %s", t.Nome, onde)}
}
