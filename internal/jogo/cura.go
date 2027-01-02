// O que o Eco come sozinho. Fora de perigo, a comida mais próxima do que falta de vida, para não desperdiçar.
// Quando essa comida deixaria a vida abaixo do limite de fuga, a menor que evita a fuga.
package jogo

import (
	"fmt"
	"math"
	"strings"
)

const (
	RECARGA_COMIDA = 3000 // ms entre uma mordida e outra
	MARGEM_DA_CURA = 0.05 // folga acima do limite de fuga, em parte da vida cheia
)

// danoProvavel é o que os inimigos que miram o jogador tiram, em média, durante ms. Não gasta sorteio.
// O golpe em área só entra para quem não esquiva.
func (m *Mundo) danoProvavel(p *Jogador, ms int64) float64 {
	total := 0.0
	golpes := math.Ceil(float64(ms) / GOLPE_CRIATURA)
	for _, e := range m.Vizinhos(p.X, p.Y, 8, 8) {
		c, ok := e.(*CriaturaViva)
		if !ok || c.Alvo != p || c.RenasceEm != 0 || !m.podeSofrer(c, p) {
			continue
		}
		def, ok := Ficha(c.Tipo)
		if !ok {
			continue
		}
		f := 1.0
		if pal := m.palcoDe(c); pal != nil {
			f = pal.Forca(c, p)
		} else if c.Furioso && def.Furia != nil {
			f = def.Furia.Forca
		}
		golpe := math.Max(1, math.Round(float64(def.Ataque)*f*100/(100+m.Defesa(p)*4)))
		total += golpe * golpes
		if def.Pancada != nil && !p.D.Instintos.Esquivar && c.PancadaEm <= m.Agora+ms {
			total += golpe * (def.Pancada.Forca - 1)
		}
	}
	return total
}

// escolherCura devolve a comida que o Eco deve comer agora, "" se não há nenhuma. Emergência é quando a escolha
// de sempre levaria à fuga e outra comida da mochila a evita. O limite de fuga continua sendo o do jogador.
func (m *Mundo) escolherCura(p *Jogador) (item string, emergencia bool) {
	max, vida := float64(m.VidaMaxima(p)), p.D.Vida
	comidas := []string{}
	for _, k := range ordemItens {
		if ITENS[k].Cura > 0 && p.D.Mochila[k] > 0 {
			comidas = append(comidas, k)
		}
	}
	if len(comidas) == 0 {
		return "", false
	}
	normal := comidas[0]
	dif := func(k string) float64 { return math.Abs(float64(ITENS[k].Cura) - (max - vida)) }
	for _, k := range comidas[1:] {
		if dif(k) < dif(normal) {
			normal = k
		}
	}
	piso := max * float64(p.D.Instintos.FugirAbaixo) / 100
	if p.D.Fuga || piso <= 0 || m.Mapa.Seguro(p.X, p.Y) {
		return normal, false
	}
	golpes := m.danoProvavel(p, RECARGA_COMIDA)
	depois := func(k string) float64 { return math.Min(max, vida+float64(ITENS[k].Cura)) }
	// sobra é a vida esperada quando der para comer de novo
	sobra := func(k string) float64 {
		v := depois(k) - golpes
		if p.Veneno != nil && !ITENS[k].Antidoto {
			v -= float64(p.Veneno.Dano * minInt(p.Veneno.Restam, RECARGA_COMIDA/1000))
		}
		return v
	}
	if sobra(normal) >= piso {
		return normal, false
	}
	melhor, segura := "", false
	for _, k := range comidas {
		if depois(k) < piso {
			continue // a fuga viria do mesmo jeito
		}
		s := sobra(k) >= piso+max*MARGEM_DA_CURA
		troca := melhor == ""
		switch {
		case troca:
		case s != segura:
			troca = s
		case s: // entre as seguras, a que cura menos; se a vida enche igual, a mais fraca
			troca = ITENS[k].Cura < ITENS[melhor].Cura
		case sobra(k) != sobra(melhor):
			troca = sobra(k) > sobra(melhor)
		default:
			troca = ITENS[k].Cura < ITENS[melhor].Cura
		}
		if troca {
			melhor, segura = k, s
		}
	}
	if melhor == "" {
		return normal, false
	}
	return melhor, melhor != normal
}

// curar come se a vida pede e a recarga deixa. Devolve o que comeu e a vida de antes, para o diário.
func (m *Mundo) curar(p *Jogador) (comeu string, antes float64) {
	max := float64(m.VidaMaxima(p))
	if p.D.Vida/max*100 >= float64(p.D.Instintos.CurarAbaixo) || m.Agora < p.ComerEm {
		return "", 0
	}
	item, emergencia := m.escolherCura(p)
	if item == "" {
		return "", 0
	}
	antes = p.D.Vida
	if r := m.Comer(p, item); !r.Ok {
		return "", 0
	}
	if emergencia {
		m.Evento(p, "cura", fmt.Sprintf("Cura de emergência: %s, vida %.0f → %.0f de %.0f, para não cair abaixo de %.0f e fugir.",
			ITENS[item].Nome, antes, p.D.Vida, max, max*float64(p.D.Instintos.FugirAbaixo)/100))
	}
	if lutaPorPlano(p) && !temComida(p) {
		m.Evento(p, "aviso", "A comida da mochila acabou. O plano segue enquanto as lutas renderem.")
	}
	return item, antes
}

// motivoDaFuga diz por que nenhuma comida evitou a fuga.
func (m *Mundo) motivoDaFuga(p *Jogador, comeu string, antes float64) string {
	max := float64(m.VidaMaxima(p))
	s := fmt.Sprintf("Vida %.0f de %.0f, limite %.0f; ", p.D.Vida, max, max*float64(p.D.Instintos.FugirAbaixo)/100)
	switch {
	case comeu != "":
		return s + fmt.Sprintf("%s não bastou (era %.0f).", ITENS[comeu].Nome, antes)
	case !temComida(p):
		return s + "sem comida nem poção na mochila."
	case m.Agora < p.ComerEm:
		return s + strings.Replace(fmt.Sprintf("comida em recarga por %.1f s.", float64(p.ComerEm-m.Agora)/1000), ".", ",", 1)
	default:
		return s + "o Eco só come abaixo de " + itoa(p.D.Instintos.CurarAbaixo) + "%."
	}
}

// avisarCuraFraca explica, a partir do segundo recuo do mesmo evento, que a comida levada não acompanha o dano. dano é o que
// os inimigos tiravam entre uma mordida e outra quando a pessoa recuou.
func (m *Mundo) avisarCuraFraca(p *Jogador, dano float64) {
	e := p.D.Plano
	if e == nil || e.Situacao != "rodando" || e.Indice >= len(e.Plano.Passos) || e.Plano.Passos[e.Indice].Acao != "evento" {
		return
	}
	e.FugasNoEvento++
	if e.FugasNoEvento < 2 || e.CuraFracaDita {
		return
	}
	melhor := ""
	for _, k := range ordemItens {
		if p.D.Mochila[k] > 0 && ITENS[k].Cura > 0 && (melhor == "" || ITENS[k].Cura > ITENS[melhor].Cura) {
			melhor = k
		}
	}
	txt := fmt.Sprintf("Recuo nº %d neste evento: ", e.FugasNoEvento)
	if melhor == "" {
		txt += "não há comida nem poção na mochila."
	} else {
		if float64(ITENS[melhor].Cura) >= dano {
			return // a cura acompanha: o recuo veio de outra coisa, como o limite de fuga alto
		}
		txt += fmt.Sprintf("cura insuficiente. A melhor da mochila, %s, cura %d.", ITENS[melhor].Nome, ITENS[melhor].Cura)
	}
	if dano > 0 {
		txt += fmt.Sprintf(" O inimigo tira cerca de %.0f a cada %d s, o tempo entre uma mordida e outra: leve item de cura ≥ %.0f ou lute com mais gente.", dano, RECARGA_COMIDA/1000, math.Ceil(dano))
	} else {
		txt += " Leve comida ou poção antes de voltar."
	}
	e.CuraFracaDita = true
	m.Evento(p, "aviso", txt)
}
