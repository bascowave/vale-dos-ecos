package jogo

import (
	"path/filepath"
	"strings"
	"testing"
)

// noAlfa abre o Lobo Alfa com a pessoa inscrita na área e a luta em andamento.
func noAlfa(t *testing.T) (*ambiente, *Jogador, *Ocorrencia) {
	t.Helper()
	w := novoMundoArquivo(t, filepath.Join(t.TempDir(), "alfa.db"), 7, 1_800_000_000_000, true)
	t.Cleanup(func() { _ = w.banco.Fechar() })
	p := w.jogador("Fnk")
	prepararJogadorEvento(w.mundo, p, 10)
	o := abrirEvento(w, ModeloLoboAlfa)
	porEntidade(w.mundo, p, 34, 60)
	if r := w.mundo.Eventos.Inscrever(p, o.ID); !r.Ok {
		t.Fatal(r.Erro)
	}
	w.avancar(60, func() bool { return o.Estado == EstadoEventoAtiva })
	if o.Estado != EstadoEventoAtiva {
		t.Fatalf("a luta não começou: %s", o.Estado)
	}
	return w, p, o
}

// Cair sozinho no evento reinicia a luta e depois a cancela. A queda precisa aparecer no diário, na contagem e nos resultados.
func TestQuedaNoEventoCanceladoFicaRegistrada(t *testing.T) {
	w, p, o := noAlfa(t)
	p.D.Ouro = 75_897
	p.D.Mochila = map[string]int{"couro": 60, "pocao_vida": 16}
	w.mundo.TomarBalanco(p)
	w.mundo.derrubar(p, "lobo_alfa")

	exigir(t, p.D.Ouro == 69_826, "ouro depois da queda", p.D.Ouro)
	exigir(t, p.D.Mochila["couro"] == 60 && p.D.Mochila["pocao_vida"] == 16, "cair não tira itens", p.D.Mochila)
	matchRE(t, ultimo(p, "morte"), `Perdeu 6071 de ouro`)
	exigir(t, p.Balanco.Mortes == 1, "quedas na contagem", p.Balanco.Mortes)

	w.avancar(500, func() bool { return o.Fim != nil })
	exigir(t, o.Estado == EstadoEventoCancelada, o.Estado)
	exigir(t, o.Inscritos[p.D.ID].Mortes == 0, "a luta recomeçou: a queda antiga não pesa no prêmio")
	res := w.mundo.Eventos.Pessoal(p)
	if len(res.Resultados) != 1 {
		t.Fatalf("resultados = %+v", res.Resultados)
	}
	r := res.Resultados[0]
	exigir(t, r.ID == o.ID && r.Estado == "cancelada" && r.Mortes == 1 && !r.Elegivel && r.Pontos == 0, r)
	vits, errVits := w.banco.VitoriasDesde(p.D.ID, string(ModeloLoboAlfa), 0)
	exigir(t, res.Semana.Pontos == 0 && errVits == nil && vits == 0, "cancelado não vale nada")
	matchRE(t, ResumirPessoalEventos(res, w.mundo.Agora), `Lobo Alfa, cancelada \(Quem começou a luta saiu da área e ninguém voltou\. Inscritos: 1\).*1 queda\(s\)\. Id lobo_alfa:`)
}

// Quem caiu e não voltou aparece no resultado mesmo quando outros terminam a luta.
func TestQuedaAntesDoRecomecoApareceNoFim(t *testing.T) {
	w, p, o := noAlfa(t)
	w.mundo.derrubar(p, "lobo_alfa")
	w.mundo.Eventos.reabrir(o)
	w.mundo.Eventos.terminar(o, EstadoEventoFracassada, "O tempo acabou.")
	l, err := w.banco.UltimasParticipacoes(p.D.ID, 8)
	exigir(t, err == nil && len(l) == 1 && l[0].Mortes == 1 && l[0].Elegivel == 0, l, err)
	exigir(t, !w.mundo.Eventos.Contou(o.ID, p.D.ID))
}

// Desistir depois de cair não apaga a queda, mas a pessoa deixa de contar como inscrita.
func TestSairDepoisDaQuedaGuardaORegistro(t *testing.T) {
	w, p, o := noAlfa(t)
	w.mundo.derrubar(p, "lobo_alfa")
	w.mundo.Eventos.reabrir(o)
	if r := w.mundo.Eventos.Sair(p, o.ID); !r.Ok {
		t.Fatal(r.Erro)
	}
	w.mundo.Eventos.reabrir(o)
	exigir(t, !w.mundo.Eventos.Inscrito(o.ID, p.D.ID))
	w.mundo.Eventos.cancelar(o, "Ninguém apareceu.")
	exigir(t, o.Motivo == "Ninguém apareceu.", o.Motivo)
	l, _ := w.banco.UltimasParticipacoes(p.D.ID, 8)
	exigir(t, len(l) == 1 && l[0].Mortes == 1 && l[0].Pontos == 0, l)
}

// O servidor que volta depois de muito tempo cancela o evento ao carregar, e o inscrito acha o motivo.
func TestCancelarAoCarregarDeixaRastro(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "fora.db")
	w := novoMundoArquivo(t, arq, 7, 1_800_000_000_000, true)
	p := w.jogador("Fica")
	prepararJogadorEvento(w.mundo, p, 10)
	o := abrirEvento(w, ModeloLoboAlfa)
	if r := w.mundo.Eventos.Inscrever(p, o.ID); !r.Ok {
		t.Fatal(r.Erro)
	}
	conta, agora := p.D.ID, w.mundo.Agora
	_ = w.banco.Fechar()
	w2 := novoMundoArquivo(t, arq, 8, agora+eventoDiaMs, true)
	defer w2.banco.Fechar()
	l, err := w2.banco.UltimasParticipacoes(conta, 8)
	exigir(t, err == nil && len(l) == 1 && l[0].Estado == "cancelada", l, err)
	motivos, _ := w2.banco.MotivosDosEventos(conta, 8)
	exigir(t, motivos[o.ID] == "O servidor ficou fora do ar. Inscritos: 1.", motivos)
}

// Uma conta apagada depois da inscrição não pode travar o fechamento do evento.
func TestCancelarComContaApagadaFecha(t *testing.T) {
	w := novoMundoArquivo(t, filepath.Join(t.TempDir(), "apagada.db"), 7, 1_800_000_000_000, true)
	defer w.banco.Fechar()
	p, some := w.jogador("Fica"), w.jogador("Some")
	prepararJogadorEvento(w.mundo, p, 10)
	prepararJogadorEvento(w.mundo, some, 10)
	o := abrirEvento(w, ModeloLoboAlfa)
	for _, x := range []*Jogador{p, some} {
		if r := w.mundo.Eventos.Inscrever(x, o.ID); !r.Ok {
			t.Fatal(r.Erro)
		}
	}
	if _, err := w.banco.DB.Exec(`DELETE FROM contas WHERE id = ?`, some.D.ID); err != nil {
		t.Fatal(err)
	}
	w.mundo.Eventos.cancelar(o, "Ninguém apareceu.")
	exigir(t, len(w.mundo.Eventos.fechando) == 0, "o fechamento ficou preso")
	l, _ := w.banco.UltimasParticipacoes(p.D.ID, 8)
	exigir(t, len(l) == 1 && l[0].Estado == "cancelada", l)
}

// Só com poções na mochila, o Eco bebe em vez de dizer que está sem comida.
func TestSoComPocoesBebe(t *testing.T) {
	w, p := noLimite(t, 40, map[string]int{"pocao_vida": 16})
	p.D.Instintos = InstintosPadrao
	w.avancar(0.05)
	exigir(t, p.D.Mochila["pocao_vida"] == 15 && p.D.Vida > 160 && !p.D.Fuga, p.D.Mochila, p.D.Vida, p.D.Fuga)
	exigir(t, ultimo(p, "fuga") == "", ultimo(p, "fuga"))
}

// O que se come entra na conta do plano, sem se misturar com o que se ganhou.
func TestComidaUsadaApareceNoAndamento(t *testing.T) {
	w, p := noLimite(t, 100, map[string]int{"pao": 3})
	for i := 0; i < 2; i++ {
		p.ComerEm = 0
		if r := w.mundo.Comer(p, "pao"); !r.Ok {
			t.Fatal(r.Erro)
		}
	}
	g := p.D.Plano.Ganhos
	exigir(t, g != nil && g.Comidos["pao"] == 2 && g.Itens["pao"] == 0, g)
	matchRE(t, ResumirBalanco(p.Balanco), `-2 pao \(comeu\)`)
	matchRE(t, rendeu(g), `comeu 2× Pão da vila`)
	matchRE(t, ResumirProgresso(CalcularProgresso(w.mundo, p)), `Ganho real: .*\. Comida usada: -2 pao\. Previsto`)
	c := clonarBalanco(g)
	c.comeu("pao", 5)
	exigir(t, g.Comidos["pao"] == 2, "a cópia não pode mudar o original")
}

// No segundo recuo do evento, o diário diz que a cura não acompanha e quanto precisaria curar.
func TestRecuoRepetidoNoEventoAvisaCuraFraca(t *testing.T) {
	w, p := noLimite(t, 200, map[string]int{"pao": 30})
	p.D.Plano.Plano.Passos = []Passo{{Acao: "evento", Alvo: ptrStr("lobo_alfa")}}
	avisos := func() (n int) {
		for _, e := range p.Eventos {
			if e.Tipo == "aviso" && strings.Contains(e.Texto, "Recuo nº") {
				n++
			}
		}
		return n
	}
	w.mundo.avisarCuraFraca(p, 70)
	exigir(t, avisos() == 0, "um recuo só não é laço")
	w.mundo.avisarCuraFraca(p, 70)
	matchRE(t, ultimo(p, "aviso"), `cura insuficiente.*Pão da vila, cura 18.*cura ≥ 70`)
	w.mundo.avisarCuraFraca(p, 70)
	exigir(t, avisos() == 1, "avisa uma vez por evento", avisos())

	p.D.Plano.FugasNoEvento, p.D.Plano.CuraFracaDita = 1, false
	p.D.Mochila["elixir"] = 1
	w.mundo.avisarCuraFraca(p, 70)
	exigir(t, avisos() == 1, "com cura que acompanha, não avisa")
	p.D.Mochila = map[string]int{"pao": 30}
	w.mundo.avisarCuraFraca(p, 0)
	exigir(t, avisos() == 1, "sem dano no momento, ainda não dá para dizer")
	w.mundo.avisarCuraFraca(p, 70)
	exigir(t, avisos() == 2, "um recuo sem dano não cala os seguintes")

	p.D.Plano.FugasNoEvento, p.D.Plano.CuraFracaDita = 0, false
	atacado(w, p)
	for i := 0; i < 2; i++ {
		p.D.Vida, p.D.Fuga, p.ComerEm = 60, false, w.mundo.Agora+2000
		w.mundo.instintos(p)
	}
	exigir(t, p.D.Plano.FugasNoEvento == 2 && avisos() == 3, "o recuo de verdade também conta", p.D.Plano.FugasNoEvento, avisos())
}
