package jogo

import (
	"path/filepath"
	"strings"
	"testing"
)

const motivoAbandono = "Quem começou a luta saiu da área e ninguém voltou."

// lutaAlfa começa a luta do Lobo Alfa num banco em arquivo, para poder reiniciar o servidor.
func lutaAlfa(t *testing.T, arq string) (*ambiente, *Jogador, *Ocorrencia) {
	w := novoMundoArquivo(t, arq, 7, 1_800_000_000_000, true)
	p := w.jogador("Recua")
	prepararJogadorEvento(w.mundo, p, 10)
	o := abrirEvento(w, ModeloLoboAlfa)
	porEntidade(w.mundo, p, 34, 60)
	exigir(t, w.mundo.Eventos.Inscrever(p, o.ID).Ok, "inscrever")
	w.avancar(60, func() bool { return o.Estado == EstadoEventoAtiva })
	exigir(t, o.Estado == EstadoEventoAtiva, "a luta não começou")
	return w, p, o
}

func recuar(w *ambiente, p *Jogador) {
	porEntidade(w.mundo, p, w.mundo.Mapa.Nascimento.X, w.mundo.Mapa.Nascimento.Y)
}

func conferirAbandono(t *testing.T, w *ambiente, p *Jogador, o *Ocorrencia) {
	t.Helper()
	w.avancar(900, func() bool { return o.Fim != nil })
	exigir(t, o.Estado == EstadoEventoCancelada, o.Estado)
	exigir(t, strings.HasPrefix(o.Motivo, motivoAbandono), "motivo: "+o.Motivo)
	w.avancar(5)
	avisos := 0
	for _, e := range p.Eventos {
		if e.Tipo == "evento_cancelado" {
			avisos++
			exigir(t, strings.Contains(e.Texto, motivoAbandono), e.Texto)
		}
	}
	exigir(t, avisos == 1, "avisos de cancelamento", avisos)
	res := w.mundo.Eventos.Pessoal(p)
	exigir(t, len(res.Resultados) == 1 && res.Resultados[0].Pontos == 0 && !res.Resultados[0].Elegivel && res.Semana.Pontos == 0, res)
	exigir(t, strings.Contains(ResumirPessoalEventos(res, w.mundo.Agora), motivoAbandono), "resultados")
}

func TestEventoAbandonadoDizQueALutaComecou(t *testing.T) {
	w, p, o := lutaAlfa(t, filepath.Join(t.TempDir(), "abandono.db"))
	defer w.banco.Fechar()
	recuar(w, p)
	w.avancar(900, func() bool { return o.Estado == EstadoEventoAberta })
	exigir(t, o.Estado == EstadoEventoAberta, "a área vazia deveria reabrir", o.Estado)
	conferirAbandono(t, w, p, o)
}

func TestEventoVazioDesdeAAberturaNaoMudou(t *testing.T) {
	w := novoMundoArquivo(t, filepath.Join(t.TempDir(), "vazio.db"), 7, 1_800_000_000_000, true)
	defer w.banco.Fechar()
	o := abrirEvento(w, ModeloLoboAlfa)
	w.avancar(900, func() bool { return o.Fim != nil })
	exigir(t, o.Estado == EstadoEventoCancelada && o.Motivo == "Ninguém apareceu.", o.Motivo)
}

// O reinício entre a reabertura e o cancelamento não pode esquecer que houve luta.
func TestEventoAbandonadoSobreviveAoReinicio(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "reinicio.db")
	w, p, o := lutaAlfa(t, arq)
	recuar(w, p)
	w.avancar(900, func() bool { return o.Estado == EstadoEventoAberta })
	exigir(t, o.Estado == EstadoEventoAberta, o.Estado)
	id, conta, agora := o.ID, p.D.ID, w.mundo.Agora
	w.mundo.SalvarTudo()
	_ = w.banco.Fechar()

	w2 := novoMundoArquivo(t, arq, 8, agora+1000, true)
	defer w2.banco.Fechar()
	o2 := w2.mundo.Eventos.Vivas[id]
	exigir(t, o2 != nil && o2.Estado == EstadoEventoAberta, "o evento não voltou aberto")
	p2 := w2.mundo.Entrar(conta)
	p2.Conexoes = 1
	recuar(w2, p2)
	conferirAbandono(t, w2, p2, o2)
}

// Voltar depois da reabertura e vencer é vitória normal.
func TestEventoRetomadoEVencido(t *testing.T) {
	w, p, o := lutaAlfa(t, filepath.Join(t.TempDir(), "volta.db"))
	defer w.banco.Fechar()
	recuar(w, p)
	w.avancar(900, func() bool { return o.Estado == EstadoEventoAberta })
	porEntidade(w.mundo, p, 34, 60)
	p.D.Vida = float64(w.mundo.VidaMaxima(p))
	w.avancar(120, func() bool { return o.Estado == EstadoEventoAtiva })
	exigir(t, o.Estado == EstadoEventoAtiva, "a luta deveria recomeçar", o.Estado)
	w.mundo.Eventos.terminar(o, EstadoEventoConcluida, "")
	exigir(t, o.Estado == EstadoEventoConcluida && !strings.Contains(o.Motivo, "ninguém voltou"), o.Estado, o.Motivo)
}
