package jogo

import (
	"math"
	"path/filepath"
	"testing"
)

func TestEscalaDosEventosPorNivel(t *testing.T) {
	for _, id := range IDS_MODELOS {
		m := MODELOS[id]
		vida, forca := 1.0, 1.0
		for n := 1; n <= NIVEL_MAXIMO; n++ {
			v, f := escalaDeVida(m, n), escalaDeForca(m, n)
			if n <= m.Recomendado[1] && (v != 1 || f != 1) {
				t.Errorf("%s: o nível %d está na faixa recomendada e mudou: %v, %v", id, n, v, f)
			}
			if n > m.Recomendado[1] && (v <= vida || f <= forca) {
				t.Errorf("%s: o nível %d devia exigir mais que o anterior: %v, %v", id, n, v, f)
			}
			vida, forca = v, f
		}
	}
}

// lutaDeEvento abre o evento e põe na luta um jogador de cada nível.
func lutaDeEvento(t *testing.T, id ModeloId, niveis ...int) (*ambiente, *Ocorrencia, []*Jogador) {
	t.Helper()
	w := novoMundoArquivo(t, filepath.Join(t.TempDir(), "escala.db"), 11, 1_800_000_000_000, true)
	t.Cleanup(func() { _ = w.banco.Fechar() })
	o := abrirEvento(w, id)
	gente := []*Jogador{}
	for i, n := range niveis {
		p := w.jogador([]string{"Ana", "Bento", "Caio", "Dora"}[i])
		prepararJogadorEvento(w.mundo, p, n)
		porEntidade(w.mundo, p, MODELOS[id].X+2, MODELOS[id].Y+i)
		exigir(t, w.mundo.Eventos.Inscrever(p, o.ID).Ok, "não entrou")
		gente = append(gente, p)
	}
	w.mundo.Eventos.iniciar(o)
	exigir(t, o.N == len(niveis), o.N)
	return w, o, gente
}

func TestVidaDoChefeSegueOTime(t *testing.T) {
	m := MODELOS[ModeloLoboAlfa]
	w, o, _ := lutaDeEvento(t, ModeloLoboAlfa, 24)
	ev := w.mundo.Eventos
	quer := math.Round(2900 * escalaDeVida(m, 24))
	exigir(t, o.Chefe.VidaMax == quer && o.Chefe.Vida == quer, o.Chefe.VidaMax, quer)

	// quem chega no meio nunca diminui a vida, e a parte que resta fica igual
	o.Chefe.Vida = quer * 0.8
	novato := w.jogador("Novato")
	prepararJogadorEvento(w.mundo, novato, 9)
	porEntidade(w.mundo, novato, m.X+3, m.Y)
	exigir(t, ev.Inscrever(novato, o.ID).Ok, "não entrou")
	ev.contar(o, o.Inscritos[novato.D.ID], novato)
	misto := math.Round((2900 + VIDA_POR_EXTRA) * (escalaDeVida(m, 24) + 1) / 2)
	exigir(t, o.Chefe.VidaMax == math.Max(quer, misto), o.Chefe.VidaMax, quer, misto)
	exigir(t, math.Abs(o.Chefe.Vida/o.Chefe.VidaMax-0.8) < 0.001, o.Chefe.Vida, o.Chefe.VidaMax)

	// o reinício volta com a vida do mesmo time
	ev.Salvar()
	volta := NewEventos(w.mundo, w.banco, w.mundo.sorte).Atual(ModeloLoboAlfa)
	exigir(t, volta != nil && volta.Chefe != nil && volta.Chefe.VidaMax == misto, volta, misto)
}

func TestCadaUmApanhaPeloProprioNivel(t *testing.T) {
	m := MODELOS[ModeloInvasaoPrado]
	w, o, g := lutaDeEvento(t, ModeloInvasaoPrado, 5, 38)
	ev, novato, veterano := w.mundo.Eventos, g[0], g[1]
	ev.surgirInvasor(o)
	c := o.Ajudantes[0]
	exigir(t, c.VidaMax == math.Round(ONDAS[0].Vida*o.escalaDoTime()) && c.VidaMax > ONDAS[0].Vida, c.VidaMax)
	exigir(t, ev.Forca(c, novato) == NIVEL_INVASOR, ev.Forca(c, novato))
	exigir(t, ev.Forca(c, veterano) == NIVEL_INVASOR*escalaDeForca(m, 38), ev.Forca(c, veterano))

	// o veterano não fica preso à vida que ele mesmo pôs nos invasores
	exigir(t, ev.TetoDoGolpe(c, novato) == math.Ceil(c.VidaMax*TETO_DO_GOLPE), ev.TetoDoGolpe(c, novato))
	exigir(t, ev.TetoDoGolpe(c, veterano) > ev.TetoDoGolpe(c, novato), ev.TetoDoGolpe(c, veterano))

	// o crédito pelo invasor pede do novato o mesmo golpe de sempre, e do veterano os 10% inteiros
	for i, p := range g {
		pede := []float64{ONDAS[0].Vida * CREDITO_MINIMO, c.VidaMax * CREDITO_MINIMO}[i]
		for _, tc := range []struct{ dano, credito float64 }{{pede * 0.9, 0}, {pede * 1.02, 1}} {
			p.OrdemEm = w.mundo.Agora
			c.Danos = map[int64]float64{p.D.ID: tc.dano}
			ev.AoFerir(c, p, tc.dano)
			exigir(t, somaPorModo(o.Inscritos[p.D.ID].Objetivo) == tc.credito, p.D.Nome, tc, o.Inscritos[p.D.ID].Objetivo)
		}
	}
}
