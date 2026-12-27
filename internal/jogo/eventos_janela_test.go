package jogo

import (
	"math"
	"path/filepath"
	"strings"
	"testing"
)

// alfaAberto abre o Lobo Alfa num mundo com arquivo, para dar para reiniciar.
func alfaAberto(t *testing.T) (*ambiente, *Ocorrencia, string) {
	t.Helper()
	arq := filepath.Join(t.TempDir(), "janela.db")
	w := novoMundoArquivo(t, arq, 11, 1_800_000_000_000, true)
	o := abrirEvento(w, ModeloLoboAlfa)
	exigir(t, o.Estado == EstadoEventoAberta && o.Chefe != nil, o.Estado)
	return w, o, arq
}

// chegar põe alguém pronto na área, encostado no lugar do Alfa.
func chegar(w *ambiente, nome string, nivel, i int) *Jogador {
	p := w.jogador(nome)
	prepararJogadorEvento(w.mundo, p, nivel)
	vagas := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}}
	m := MODELOS[ModeloLoboAlfa]
	porEntidade(w.mundo, p, m.X+vagas[i][0], m.Y+vagas[i][1])
	return p
}

func ecoNoAlfa(t *testing.T, w *ambiente, p *Jogador) {
	t.Helper()
	r := w.mundo.IniciarPlano(p, plano([]Passo{{Acao: "evento", Alvo: ptrStr("lobo_alfa")}}), "humano")
	exigir(t, r.Ok, r.Erro)
}

// Um veterano no lugar desde a abertura, clicando sem parar ou pelo Eco, não tira vida do Alfa antes do fim da
// contagem que o cliente mostra. O Alfa também não bate nele.
func TestAlfaDormeAteOFimDaContagem(t *testing.T) {
	for _, eco := range []bool{false, true} {
		w, o, _ := alfaAberto(t)
		p := chegar(w, "Veterano", 25, 0)
		if eco {
			ecoNoAlfa(t, w, p)
		} else {
			w.mundo.Mirar(p, o.Chefe.ID) // o clique inscreve, mas não ataca
			exigir(t, w.mundo.Eventos.Inscrito(o.ID, p.D.ID) && p.Foco == nil, "clique", p.Foco)
			matchRE(t, ultimo(p, "aviso"), "ainda não pode ser atacado")
		}
		w.avancar(1)
		v := w.mundo.Eventos.Vista()[0]
		exigir(t, v.Modelo == ModeloLoboAlfa && v.Comeca != nil, v)
		fim, vida := *v.Comeca, p.D.Vida
		exigir(t, fim-w.mundo.Agora >= MODELOS[ModeloLoboAlfa].Reunir-1000, fim-w.mundo.Agora)
		for w.mundo.Agora+TICK < fim {
			if !eco {
				w.mundo.Mirar(p, o.Chefe.ID)
				p.Foco = &Foco{Tipo: "atacar", ID: o.Chefe.ID} // nem com o foco posto à força
			}
			w.avancar(TICK / 1000.0)
			exigir(t, o.Estado == EstadoEventoAberta && o.Chefe.Vida == o.Chefe.VidaMax && len(o.Chefe.Danos) == 0,
				"eco", eco, "faltavam", fim-w.mundo.Agora, o.Estado, o.Chefe.Vida)
			exigir(t, p.D.Vida == vida, "apanhou na contagem")
		}
		w.avancar(1)
		exigir(t, o.Estado == EstadoEventoAtiva && o.N == 1, o.Estado, o.N)
		if !eco {
			w.mundo.Mirar(p, o.Chefe.ID)
		}
		w.avancar(5)
		exigir(t, o.Chefe.Vida < o.Chefe.VidaMax, "depois da contagem a luta vale")
		_ = w.banco.Fechar()
	}
}

// Chegadas escalonadas, de 2 a 5 pessoas, com um veterano na frente: quem chega na contagem começa junto, com a
// vida do Alfa já medida para todos.
func TestAlfaChegadasNaContagem(t *testing.T) {
	for n := 2; n <= 5; n++ {
		w, o, _ := alfaAberto(t)
		ev := w.mundo.Eventos
		niveis := []int{25, 9, 10, 11, 12}[:n]
		for i, nv := range niveis {
			p := chegar(w, []string{"Vete", "Bento", "Caio", "Dora", "Enzo"}[i], nv, i)
			ecoNoAlfa(t, w, p)
			w.avancar(25 / float64(n))
			exigir(t, o.Estado == EstadoEventoAberta && o.Chefe.Vida == o.Chefe.VidaMax, n, i, o.Estado)
		}
		w.avancar(30, func() bool { return o.Estado == EstadoEventoAtiva })
		exigir(t, o.N == n && o.Chefe.Vida == o.Chefe.VidaMax && o.Chefe.VidaMax == ev.vidaDoChefe(o), n, o.N, o.Chefe.Vida)
		soma := 0.0
		for _, nv := range niveis {
			soma += escalaDeVida(MODELOS[ModeloLoboAlfa], nv)
		}
		quer := math.Round((2900 + 2750*float64(n-1)) * soma / float64(n))
		exigir(t, o.Chefe.VidaMax == quer, "a dificuldade coletiva mudou", n, o.Chefe.VidaMax, quer)
		_ = w.banco.Fechar()
	}
}

// Depois da metade: quem se inscreveu antes entra e a parte que resta do Alfa não muda; quem não se inscreveu, não.
func TestAlfaEntradaPertoDaMetade(t *testing.T) {
	for _, nivel := range []int{25, 10} {
		w, o, _ := alfaAberto(t)
		ev, m := w.mundo.Eventos, MODELOS[ModeloLoboAlfa]
		chegar(w, "Primeiro", nivel, 0)
		exigir(t, ev.Inscrever(w.mundo.Jogadores[1], o.ID).Ok, "inscrição")
		caminho := chegar(w, "Caminho", 10, 1)
		porEntidade(w.mundo, caminho, 80, 82)
		exigir(t, ev.Inscrever(caminho, o.ID).Ok, "inscrição de longe")
		w.avancar(45, func() bool { return o.Estado == EstadoEventoAtiva })
		exigir(t, o.N == 1, "quem não chegou não conta", o.N)

		// Logo acima da metade, a inscrição nova ainda vale.
		o.Chefe.Vida = math.Ceil(o.Chefe.VidaMax*0.5) + 1
		tardio := chegar(w, "Tardio", 9, 2)
		exigir(t, ev.EntrarNaLuta(tardio, o.ID).Ok && ev.Luta(o.ID, tardio), "acima da metade")

		o.Chefe.Vida = math.Floor(o.Chefe.VidaMax * 0.45)
		novo := chegar(w, "Novo", 10, 3)
		r := ev.EntrarNaLuta(novo, o.ID)
		exigir(t, !r.Ok && strings.Contains(r.Erro, "metade") && !ev.Luta(o.ID, novo), r)

		exigir(t, ev.Luta(o.ID, caminho), "inscrito a tempo não pode ser barrado")
		antes, n := o.Chefe.Vida/o.Chefe.VidaMax, o.N
		porEntidade(w.mundo, caminho, m.X+1, m.Y)
		w.avancar(0.5, func() bool { return o.Inscritos[caminho.D.ID].Contado })
		exigir(t, o.Inscritos[caminho.D.ID].Contado && o.N > n && ev.NaLuta(o.ID, caminho), "não entrou", o.N)
		exigir(t, math.Abs(o.Chefe.Vida/o.Chefe.VidaMax-antes) < 0.02, "a entrada mexeu na parte que resta")

		// Quem sai abre mão da vaga: depois da metade, não volta.
		exigir(t, ev.Sair(caminho, o.ID).Ok && !ev.EntrarNaLuta(caminho, o.ID).Ok, "saiu e voltou")
		// Chegar no fim não rende: a presença mínima continua valendo.
		o.Decorrido = 200_000
		ev.terminar(o, EstadoEventoConcluida, "O Alfa caiu.")
		exigir(t, !ev.Contou(o.ID, caminho.D.ID), "prêmio sem lutar")
		_ = w.banco.Fechar()
	}
}

// Reinício no meio da contagem, área que esvazia e queda de conexão: a contagem recomeça inteira, no servidor.
// Uma luta ativa não volta para a contagem por causa de um reinício.
func TestAlfaContagemResisteAReinicioEAbandono(t *testing.T) {
	w, o, arq := alfaAberto(t)
	reunir := MODELOS[ModeloLoboAlfa].Reunir
	p := chegar(w, "Vete", 25, 0)
	ecoNoAlfa(t, w, p)
	w.avancar(float64(reunir)/1000 - 5)
	exigir(t, o.Estado == EstadoEventoAberta && o.ReunirEm > 0, o.Estado)

	// Sair da área zera a contagem; a volta não aproveita o que já passou.
	w.mundo.DispensarAgente(p)
	w.mundo.EncerrarPlano(p, "parado", "")
	porEntidade(w.mundo, p, 80, 82)
	w.avancar(1)
	exigir(t, o.ReunirEm == 0, "a contagem seguiu sem ninguém")
	porEntidade(w.mundo, p, 30, 60)
	w.avancar(1)
	exigir(t, o.ReunirEm-w.mundo.Agora > reunir-2000, o.ReunirEm-w.mundo.Agora)
	w.avancar(10)
	w.mundo.SalvarTudo()
	agora := w.mundo.Agora
	_ = w.banco.Fechar()

	w2 := novoMundoArquivo(t, arq, 12, agora+5000, true)
	o2 := w2.mundo.Eventos.Atual(ModeloLoboAlfa)
	exigir(t, o2 != nil && o2.ID == o.ID && o2.Estado == EstadoEventoAberta && o2.ReunirEm == 0, o2)
	p2 := w2.mundo.Entrar(p.D.ID)
	p2.Conexoes = 1
	exigir(t, w2.mundo.Eventos.Inscrito(o2.ID, p2.D.ID), "a inscrição se perdeu no reinício")
	ecoNoAlfa(t, w2, p2)
	w2.avancar(float64(reunir)/1000 - 1)
	exigir(t, o2.Estado == EstadoEventoAberta && o2.Chefe.Vida == o2.Chefe.VidaMax, "o reinício furou a contagem")
	w2.avancar(6)
	exigir(t, o2.Estado == EstadoEventoAtiva && o2.Chefe.Vida < o2.Chefe.VidaMax, o2.Estado, o2.Chefe.Vida)

	// Luta ativa atravessa o reinício ativa.
	w2.mundo.SalvarTudo()
	agora = w2.mundo.Agora
	_ = w2.banco.Fechar()
	w3 := novoMundoArquivo(t, arq, 13, agora+5000, true)
	defer w3.banco.Fechar()
	o3 := w3.mundo.Eventos.Atual(ModeloLoboAlfa)
	exigir(t, o3.Estado == EstadoEventoAtiva && o3.N == 1, o3.Estado)
	p3 := w3.mundo.Entrar(p.D.ID)
	p3.Conexoes = 1
	exigir(t, w3.mundo.Eventos.Luta(o3.ID, p3), "a luta ativa voltou para a contagem")

	// Abandonada, ela recomeça do zero, com contagem nova.
	w3.mundo.EncerrarPlano(p3, "parado", "")
	porEntidade(w3.mundo, p3, 80, 82)
	w3.avancar(150, func() bool { return o3.Estado == EstadoEventoAberta })
	exigir(t, o3.Estado == EstadoEventoAberta && !w3.mundo.Eventos.Luta(o3.ID, p3), o3.Estado)
	porEntidade(w3.mundo, p3, 30, 60)
	w3.avancar(1)
	exigir(t, o3.ReunirEm-w3.mundo.Agora > reunir-2000 && o3.Chefe.Vida == o3.Chefe.VidaMax, "contagem depois do abandono")
}

func TestResultadosDizemOQueEncerrouOEvento(t *testing.T) {
	for _, motivo := range []string{"O tempo acabou.", "O Seu Nico precisou fugir."} {
		w, o, g := lutaDeEvento(t, ModeloInvasaoPrado, 25)
		w.mundo.Eventos.terminar(o, EstadoEventoFracassada, motivo)
		r := w.mundo.Eventos.Pessoal(g[0]).Resultados
		exigir(t, len(r) == 1 && r[0].Motivo == motivo, r)
		texto := ResumirResultadosEventos(w.mundo, g[0])
		exigir(t, strings.Contains(texto, "fracassada ("+strings.TrimSuffix(motivo, ".")+")"), texto)
	}
}
