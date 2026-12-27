// Balanceamento dos eventos: joga de verdade, com o motor do jogo, banco em memória e personagens fictícios.
// Uso: go run ./cmd/simular-eventos lobo_alfa 1x9,2x9,3x9,5x9 6
// Um time de níveis diferentes se escreve com +: 1x24+2x9.
package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func kitPara(n int) (arma, armadura string) {
	switch {
	case n >= 32:
		return "espada_estelar", "cota_estelar"
	case n >= 22:
		return "espada_lua", "cota_lua"
	case n >= 12:
		return "espada_ferro", "cota_ferro"
	case n >= 11:
		return "espada_ferro", "manto_seda"
	case n >= 7:
		return "espada_cobre", "manto_seda"
	case n >= 3:
		return "espada_cobre", "gibao_couro"
	default:
		return "espada_treino", ""
	}
}

// comidaPara é a comida que alguém do nível costuma levar.
func comidaPara(n int) string {
	switch {
	case n >= 30:
		return "peixe_lua_assado"
	case n >= 21:
		return "tucunare_assado"
	case n >= 12:
		return "dourado_assado"
	default:
		return "lambari_assado"
	}
}

func main() {
	modelo := "lobo_alfa"
	times := "1x9,2x9,3x9,5x9,1x12,3x12"
	sementes := 6
	if len(os.Args) >= 2 {
		modelo = os.Args[1]
	}
	if len(os.Args) >= 3 {
		times = os.Args[2]
	}
	if len(os.Args) >= 4 {
		if n, err := strconv.Atoi(os.Args[3]); err == nil && n > 0 {
			sementes = n
		}
	}
	mod, ok := jogo.MODELOS[jogo.ModeloId(modelo)]
	if !ok {
		ids := make([]string, len(jogo.IDS_MODELOS))
		for i, id := range jogo.IDS_MODELOS {
			ids[i] = string(id)
		}
		fmt.Fprintf(os.Stderr, "Eventos: %s\n", strings.Join(ids, ", "))
		os.Exit(1)
	}
	for _, timeStr := range strings.Split(times, ",") {
		niveis := []int{}
		for _, grupo := range strings.Split(timeStr, "+") {
			partesT := strings.Split(grupo, "x")
			if len(partesT) != 2 {
				continue
			}
			n, _ := strconv.Atoi(partesT[0])
			nivel, _ := strconv.Atoi(partesT[1])
			for ; n > 0; n-- {
				niveis = append(niveis, nivel)
			}
		}
		q := len(niveis)
		if q < 1 {
			continue
		}
		vitorias, quedasTotal, comidaTotal := 0, 0, 0
		var segTotal float64
		var partes, elegiveis, pontos []float64
		fins := []string{}
		for s := 1; s <= sementes; s++ {
			banco, err := jogo.Abrir(":memory:")
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{
				Agora:   1_800_000_000_000,
				Sorte:   jogo.CriarSorteio(uint32(s * 7919)),
				Eventos: true,
			})
			t := mundo.Agora
			for i, nivel := range niveis {
				arma, armadura := kitPara(nivel)
				id, _, err := banco.CriarConta(fmt.Sprintf("Teste%d", i), "senha-de-teste")
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
				p := mundo.Entrar(id)
				p.Conexoes = 1
				for k := range p.D.XP {
					p.D.XP[k] = jogo.XpDoNivel(nivel)
				}
				p.D.Vida = float64(mundo.VidaMaxima(p))
				p.D.Equipado = map[jogo.Slot]string{jogo.SlotArma: arma}
				if armadura != "" {
					p.D.Equipado[jogo.SlotArmadura] = armadura
				}
				p.D.Mochila = map[string]int{comidaPara(nivel): 25}
				alvo := modelo
				seg := 43_200
				origem := "humano"
				if i%2 == 1 {
					origem = "agente"
				}
				r := mundo.IniciarPlano(p, jogo.Plano{Passos: []jogo.Passo{{Acao: "evento", Alvo: &alvo, Segundos: &seg}}, Repetir: 1}, origem)
				if !r.Ok {
					fmt.Fprintln(os.Stderr, r.Erro)
					os.Exit(1)
				}
			}
			var res []jogo.ResultadoEvento
			var abriu int64
			ultima := ""
			mundo.Eventos.AddAoTerminar(func(_ int64, r jogo.ResultadoEvento) { res = append(res, r) })
			for len(res) == 0 && t < 1_800_000_000_000+9*3_600_000 {
				o := mundo.Eventos.Atual(mod.ID)
				t += 50
				if o == nil || o.Estado == jogo.EstadoEventoAgendada {
					t += 950
				}
				mundo.Tick(t)
				if o != nil && o.Estado == jogo.EstadoEventoAtiva && abriu == 0 {
					abriu = t
				}
				if o != nil {
					vs := make([]string, len(o.Pontos))
					for i, x := range o.Pontos {
						vs[i] = strconv.Itoa(x.Vida)
					}
					ultima = fmt.Sprintf("%d:%s", o.Fase+1, strings.Join(vs, "/"))
				} else {
					ultima = ""
				}
				for _, p := range mundo.Jogadores {
					if p.D.Plano != nil {
						p.D.Plano.Mortes = 0
					}
				}
				mundo.Efeitos = nil
			}
			for _, r := range res {
				partes = append(partes, r.Parte)
				el := 0.0
				if r.Elegivel {
					el = 1
				}
				elegiveis = append(elegiveis, el)
				quedasTotal += r.Mortes
				pontos = append(pontos, float64(r.Pontos))
			}
			for _, p := range mundo.Jogadores {
				comidaTotal += 25 - p.D.Mochila[comidaPara(mundo.Nivel(p, jogo.PericiaCombate))]
			}
			sigla := "D"
			if len(res) > 0 && res[0].Estado == jogo.EstadoEventoConcluida {
				vitorias++
				sigla = "V"
			}
			segTotal += float64(t-abriu) / 1000
			fins = append(fins, sigla+ultima)
			_ = banco.Fechar()
		}
		med := func(l []float64) float64 {
			if len(l) == 0 {
				return 0
			}
			s := 0.0
			for _, x := range l {
				s += x
			}
			return s / float64(len(l))
		}
		minP, maxP := 0.0, 0.0
		if len(partes) > 0 {
			minP, maxP = partes[0], partes[0]
			for _, x := range partes[1:] {
				if x < minP {
					minP = x
				}
				if x > maxP {
					maxP = x
				}
			}
		}
		nF := float64(sementes)
		fmt.Printf("%s %s: %d/%d vitórias, %d s, %.2f quedas e %.1f comidas por pessoa, parte %.2f–%.2f, elegíveis %d%%, %.1f pontos | %s\n",
			modelo, timeStr, vitorias, sementes, int(math.Round(segTotal/nF)),
			float64(quedasTotal)/nF/float64(q), float64(comidaTotal)/nF/float64(q),
			minP, maxP, int(math.Round(med(elegiveis)*100)), med(pontos), strings.Join(fins, " "))
	}
}
