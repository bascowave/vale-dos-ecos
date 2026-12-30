package jogo

import (
	"path/filepath"
	"strings"
	"testing"
)

// fimPremiado encerra um evento em que a pessoa contribuiu sozinha e devolve os avisos de fim e de prêmio.
func fimPremiado(t *testing.T, modelo ModeloId, estado EstadoEvento, antes func(w *ambiente, p *Jogador, o *Ocorrencia)) (*ambiente, *Jogador, []string, []string) {
	t.Helper()
	w := novoMundoArquivo(t, filepath.Join(t.TempDir(), "premio.db"), 7, 1_800_000_000_000, true)
	t.Cleanup(func() { _ = w.banco.Fechar() })
	p := w.jogador("Premiada")
	prepararJogadorEvento(w.mundo, p, 10)
	o := abrirEvento(w, modelo)
	exigir(t, w.mundo.Eventos.Inscrever(p, o.ID).Ok, "inscrever")
	i := o.Inscritos[p.D.ID]
	w.mundo.Eventos.contar(o, i, p)
	i.Janelas = 100
	i.Dano["h"], i.Objetivo["h"] = 1000, 10
	o.Ondas = 2
	if antes != nil {
		antes(w, p, o)
	}
	p.Eventos = nil
	w.mundo.Eventos.terminar(o, estado, "Fim.")
	w.avancar(5)
	fim, premio := avisosDoFim(p)
	return w, p, fim, premio
}

func avisosDoFim(p *Jogador) (fim, premio []string) {
	for _, e := range p.Eventos {
		switch e.Tipo {
		case "evento_fim":
			fim = append(fim, e.Texto)
		case "premio":
			premio = append(premio, e.Texto)
		}
	}
	return
}

func conferirSemLista(t *testing.T, fim []string) {
	t.Helper()
	exigir(t, len(fim) == 1, "um aviso de fim", fim)
	exigir(t, strings.Contains(fim[0], "pontos de eco.") && strings.Contains(fim[0], "O prêmio vem em seguida."), fim[0])
	exigir(t, !strings.Contains(fim[0], "de ouro") && !strings.Contains(fim[0], " XP"), "a lista não pode repetir: "+fim[0])
}

func TestFimDeEventoNaoRepeteOPremio(t *testing.T) {
	for _, c := range []struct {
		nome   string
		modelo ModeloId
		estado EstadoEvento
	}{{"vitória", ModeloLoboAlfa, EstadoEventoConcluida}, {"derrota elegível", ModeloInvasaoPrado, EstadoEventoFracassada}} {
		t.Run(c.nome, func(t *testing.T) {
			_, _, fim, premio := fimPremiado(t, c.modelo, c.estado, nil)
			conferirSemLista(t, fim)
			exigir(t, len(premio) == 1 && strings.Contains(premio[0], "de ouro") && strings.Contains(premio[0], "estão no cofre"), premio)
		})
	}
}

func TestFimDeEventoComCofreCheio(t *testing.T) {
	w, p, fim, premio := fimPremiado(t, ModeloLoboAlfa, EstadoEventoConcluida, func(_ *ambiente, p *Jogador, _ *Ocorrencia) {
		p.D.Cofre = map[string]int{"tora": ESPACOS_COFRE}
	})
	conferirSemLista(t, fim)
	exigir(t, len(premio) == 1 && strings.Contains(premio[0], "esperam na caixa de recompensas"), premio)
	p.D.Cofre["tora"] = 0
	p.Eventos = nil
	w.mundo.Premios.Pagar(p)
	_, depois := avisosDoFim(p)
	exigir(t, len(depois) == 1 && strings.HasPrefix(depois[0], "Caixa de recompensas:"), depois)
}

func TestFimDeEventoComMetaDaSemana(t *testing.T) {
	var ouro int64
	var fragmentos int
	_, p, fim, premio := fimPremiado(t, ModeloLoboAlfa, EstadoEventoConcluida, func(w *ambiente, p *Jogador, o *Ocorrencia) {
		l := w.mundo.Eventos.linha(o)
		l.ID = "anterior"
		exigir(t, w.banco.GravarOcorrencia(l) == nil, "ocorrência anterior")
		exigir(t, w.banco.RegistrarParticipacao(LinhaParticipacao{
			Ocorrencia: "anterior", Conta: p.D.ID, Nivel: 10, Modo: "h", Modos: "{}", Elegivel: 1, Pontos: METAS[0].Pontos - 1,
		}) == nil, "participação anterior")
		ouro, fragmentos = p.D.Ouro, p.D.Fragmentos
	})
	conferirSemLista(t, fim)
	exigir(t, len(premio) == 2 && premio[0] != premio[1], "dois recibos distintos", premio)
	exigir(t, strings.Count(strings.Join(premio, " "), "Meta da semana") == 1, premio)
	exigir(t, p.D.Fragmentos == fragmentos+1+METAS[0].Premio.Fragmentos && p.D.Ouro > ouro+METAS[0].Premio.Ouro, "um crédito cada", p.D.Fragmentos, p.D.Ouro)
}
