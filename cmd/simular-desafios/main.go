// Balanceamento dos desafios das missões: vai até o lugar e luta de verdade, com o motor do jogo e banco em memória.
// Uso: go run ./cmd/simular-desafios [sementes] [níveis acima do mínimo] [comidas] [pessoas] [id da comida]
package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func comidaPara(nivel int) string {
	switch {
	case nivel >= 39:
		return "peixe_eco_assado"
	case nivel >= 26:
		return "peixe_lua_assado"
	case nivel >= 12:
		return "dourado_assado"
	default:
		return "lambari_assado"
	}
}

func main() {
	arg := func(i, padrao int) int {
		if len(os.Args) > i {
			if n, err := strconv.Atoi(os.Args[i]); err == nil {
				return n
			}
		}
		return padrao
	}
	sementes, acima, comidas, pessoas := arg(1, 10), arg(2, 0), arg(3, 12), arg(4, 1)
	fmt.Printf("%-18s %5s %9s %9s %8s  %s\n", "desafio", "nível", "vitórias", "segundos", "comidas", "equipamento")
	for _, quadro := range jogo.QUADROS {
		for n, mi := range jogo.Historias[quadro].Missoes {
			ult := mi.Etapas[len(mi.Etapas)-1]
			if ult.Tipo != jogo.TipoDesafio {
				continue
			}
			d := jogo.DESAFIOS[ult.Alvo]
			arma, armadura := d.EquipamentoMinimo()
			vitorias, comeu := 0, 0
			tempos := []float64{}
			for s := 1; s <= sementes; s++ {
				banco, err := jogo.Abrir(":memory:")
				if err != nil {
					panic(err)
				}
				m := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: 1_800_000_000_000, Sorte: jogo.CriarSorteio(uint32(s * 7919))})
				time := []*jogo.Jogador{}
				comida := comidaPara(d.Nivel)
				if len(os.Args) > 5 {
					comida = os.Args[5]
				}
				for i := 0; i < pessoas; i++ {
					id, _, err := banco.CriarConta(fmt.Sprintf("Teste%d", i), "senha-de-teste")
					if err != nil {
						panic(err)
					}
					p := m.Entrar(id)
					p.Conexoes = 1
					for k := range p.D.XP {
						p.D.XP[k] = jogo.XpDoNivel(d.CombateMinimo() + acima)
					}
					p.D.Vida = float64(m.VidaMaxima(p))
					p.D.Equipado = map[jogo.Slot]string{jogo.SlotArma: arma, jogo.SlotArmadura: armadura}
					p.D.Mochila = map[string]int{comida: comidas}
					q := m.Contratos.Quadro(p, quadro)
					q.Missao, q.Etapa = n, &jogo.EtapaQuadro{N: len(mi.Etapas) - 1, Regra: jogo.REGRA_DESAFIOS}
					time = append(time, p)
				}
				for _, p := range time[1:] {
					m.Grupos.Convidar(time[0], p.D.Nome)
					m.Grupos.Responder(p, true)
				}
				for _, p := range time {
					alvo := d.ID
					if r := m.IniciarPlano(p, jogo.Plano{Passos: []jogo.Passo{{Acao: "desafio", Alvo: &alvo}}, Repetir: 1}, "agente"); !r.Ok {
						panic(r.Erro)
					}
				}
				t, comecou, antes := m.Agora, int64(0), 0
				for fim := t + 900_000; t < fim && time[0].D.Plano != nil; {
					t += 50
					m.Tick(t)
					if comecou == 0 && len(m.CriaturasEvento) > 0 {
						comecou, antes = t, time[0].D.Mochila[comida]
					}
				}
				if q := time[0].D.Quadros[quadro]; q.Etapa != nil && q.Etapa.N == len(mi.Etapas) {
					vitorias++
					tempos = append(tempos, float64(t-comecou)/1000)
					comeu += antes - time[0].D.Mochila[comida]
				}
				banco.Fechar()
			}
			sort.Float64s(tempos)
			mediana, media := 0.0, 0.0
			if vitorias > 0 {
				mediana, media = tempos[len(tempos)/2], float64(comeu)/float64(vitorias)
			}
			fmt.Printf("%-18s %5d %6d/%-2d %9.0f %8.1f  %s + %s\n", d.ID, d.Nivel, vitorias, sementes, mediana, media, arma, armadura)
		}
	}
}
