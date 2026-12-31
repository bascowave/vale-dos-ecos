package jogo

import (
	"math"
	"sort"
)

// Escala dos eventos pelo nível. Até o topo do nível recomendado, a luta é a de sempre. Acima dele:
//   - a vida dos inimigos acompanha o golpe do time, pela média de quem está na luta;
//   - o dano que cada um leva acompanha a própria vida e defesa. Assim quem está no nível do evento apanha o
//     mesmo de sempre, ainda que lute ao lado de veteranos.
//
// A referência é o personagem com a melhor arma e armadura do nível, como nos desafios. O prêmio não muda aqui.
const VETERANO_NIVEIS = 10 // quantos níveis acima do recomendado até a exigência extra ficar inteira

// exigencia é quanto a luta pede de um veterano além de acompanhar o nível dele.
type exigencia struct {
	Vida  float64 // na vida dos inimigos
	Forca float64 // no dano recebido
}

// EXIGENCIA_DE_VETERANO foi medida com cmd/simular-eventos. Na Invasão, a vida pesa em dobro: cada inimigo
// que demora a cair também derruba os mourões.
var EXIGENCIA_DE_VETERANO = map[ModeloId]exigencia{
	ModeloLoboAlfa:     {Vida: 2.3, Forca: 1.5},
	ModeloInvasaoPrado: {Vida: 1.3, Forca: 1.3},
}

// melhorEquipamento é a melhor arma e a melhor armadura que o nível deixa vestir.
func melhorEquipamento(nivel int) (arma, armadura string) {
	for _, k := range ordemItens {
		it := ITENS[k]
		if it.Nivel > nivel {
			continue
		}
		if it.Slot == SlotArma && (arma == "" || it.Nivel > ITENS[arma].Nivel) {
			arma = k
		}
		if it.Slot == SlotArmadura && (armadura == "" || it.Nivel > ITENS[armadura].Nivel) {
			armadura = k
		}
	}
	return arma, armadura
}

// ataqueDeReferencia e aguentaDeReferencia medem quanto alguém do nível bate e quanto aguenta apanhar.
func ataqueDeReferencia(nivel int) float64 {
	arma, _ := melhorEquipamento(nivel)
	return 4 + 1.1*float64(nivel) + float64(ITENS[arma].Ataque)
}

func aguentaDeReferencia(nivel int) float64 {
	_, armadura := melhorEquipamento(nivel)
	n := float64(nivel)
	return (40 + 8*n) * (100 + 4*(0.5*n+float64(ITENS[armadura].Defesa))) / 100
}

func exigenciaDeVeterano(m Modelo, nivel int, cheia float64) float64 {
	return 1 + (cheia-1)*math.Min(1, float64(nivel-m.Recomendado[1])/VETERANO_NIVEIS)
}

// escalaDeVida diz por quanto a vida dos inimigos cresce para alguém deste nível.
func escalaDeVida(m Modelo, nivel int) float64 {
	if nivel <= m.Recomendado[1] {
		return 1
	}
	return ataqueDeReferencia(nivel) / ataqueDeReferencia(m.Recomendado[1]) * exigenciaDeVeterano(m, nivel, EXIGENCIA_DE_VETERANO[m.ID].Vida)
}

// escalaDeForca diz por quanto cresce o golpe que alguém deste nível leva.
func escalaDeForca(m Modelo, nivel int) float64 {
	if nivel <= m.Recomendado[1] {
		return 1
	}
	return aguentaDeReferencia(nivel) / aguentaDeReferencia(m.Recomendado[1]) * exigenciaDeVeterano(m, nivel, EXIGENCIA_DE_VETERANO[m.ID].Forca)
}

// escalasOrdenadas devolve as escalas de vida de quem entrou na luta, da maior para a menor.
func (o *Ocorrencia) escalasOrdenadas() []float64 {
	m := MODELOS[o.Modelo]
	vals := make([]float64, 0, len(o.Inscritos))
	for _, i := range o.Inscritos {
		if i.Contado {
			vals = append(vals, escalaDeVida(m, i.Nivel))
		}
	}
	sort.Slice(vals, func(a, b int) bool { return vals[a] > vals[b] })
	return vals
}

// escalaDoTime é a média das maiores escalas (até ESCALA_MAXIMA) de quem entrou na luta.
// Assim contas secundárias de nível baixo além do teto nunca diluem a vida dos inimigos.
// Vem do nível gravado na inscrição, então um reinício não a muda.
func (o *Ocorrencia) escalaDoTime() float64 {
	vals := o.escalasOrdenadas()
	if len(vals) == 0 {
		return 1
	}
	k := minInt(len(vals), ESCALA_MAXIMA)
	soma := 0.0
	for j := 0; j < k; j++ {
		soma += vals[j]
	}
	return soma / float64(k)
}

// pesoNoTime compara a escala de um jogador com a média do time: acima de 1 para o veterano entre novatos,
// abaixo de 1 para o novato entre veteranos.
func (ev *Eventos) pesoNoTime(o *Ocorrencia, p *Jogador) float64 {
	return escalaDeVida(MODELOS[o.Modelo], ev.mundo.Nivel(p, PericiaCombate)) / o.escalaDoTime()
}

// vidaDoChefe é a vida cheia do chefe para o time de agora.
// Como escalaDoTime usa apenas a média das top ESCALA_MAXIMA escalas, adicionar
// participantes de nível baixo além do teto nunca dilui o HP do chefe (e para n <= 5
// preserva integralmente a dificuldade coletiva existente).
func (ev *Eventos) vidaDoChefe(o *Ocorrencia) float64 {
	tipo, extra := "espantalho", VIDA_POR_LIDER_EXTRA
	if o.Modelo == ModeloLoboAlfa {
		tipo, extra = "lobo_alfa", VIDA_POR_EXTRA
	}
	k := maxInt(1, minInt(o.N, ESCALA_MAXIMA))
	return math.Round((float64(CRIATURAS_EVENTO[tipo].Vida) + extra*float64(k-1)) * o.escalaDoTime())
}
