package jogo

import (
	"path/filepath"
	"testing"
)

// Quem se inscreve horas antes continua inscrito depois de um reinício, mesmo sem desligamento limpo.
func TestEventosInscricaoAntecipadaSobreviveReinicio(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "inscricao.db")
	w := novoMundoArquivo(t, arq, 7, 1_800_000_000_000, true)
	fica, sai := w.jogador("Fica"), w.jogador("Desiste")
	prepararJogadorEvento(w.mundo, fica, 10)
	prepararJogadorEvento(w.mundo, sai, 10)
	w.avancar(1)
	o := w.mundo.Eventos.Atual(ModeloInvasaoPrado)
	if o == nil || o.Estado != EstadoEventoAgendada {
		t.Fatalf("a invasão deveria estar só agendada: %+v", o)
	}
	for _, p := range []*Jogador{fica, sai} {
		if r := w.mundo.Eventos.Inscrever(p, o.ID); !r.Ok {
			t.Fatalf("inscrever: %s", r.Erro)
		}
	}
	if r := w.mundo.Eventos.Sair(sai, o.ID); !r.Ok {
		t.Fatalf("sair: %s", r.Erro)
	}
	id, idFica, idSai, agora := o.ID, fica.D.ID, sai.D.ID, w.mundo.Agora
	_ = w.banco.Fechar() // sem SalvarTudo: como numa queda do servidor

	w2 := novoMundoArquivo(t, arq, 8, agora+10_000, true)
	defer w2.banco.Fechar()
	if !w2.mundo.Eventos.Inscrito(id, idFica) {
		t.Error("a inscrição antecipada se perdeu no reinício")
	}
	if w2.mundo.Eventos.Inscrito(id, idSai) {
		t.Error("quem saiu voltou inscrito depois do reinício")
	}
}

// Se o prêmio não puder ser gravado, o fim do evento inteiro espera a próxima tentativa.
func TestEventosFalhaAoCriarPremioNaoFechaSemPagar(t *testing.T) {
	for _, tc := range []struct{ nome, origem string }{
		{"prêmio do evento", "lobo_alfa:%"},
		{"meta da semana", "semana:%"},
	} {
		t.Run(tc.nome, func(t *testing.T) {
			w := novoMundoArquivo(t, filepath.Join(t.TempDir(), "premio.db"), 7, 1_800_000_000_000, true)
			defer w.banco.Fechar()
			p := w.jogador("Vencedor")
			prepararJogadorEvento(w.mundo, p, 10)
			o := abrirEvento(w, ModeloLoboAlfa)
			porEntidade(w.mundo, p, 34, 60)
			if r := w.mundo.Eventos.Inscrever(p, o.ID); !r.Ok {
				t.Fatalf("inscrever: %s", r.Erro)
			}
			w.avancar(20, func() bool { return o.Estado == EstadoEventoAtiva })
			i := o.Inscritos[p.D.ID]
			i.Dano["h"], i.Janelas = 100, 1

			// Pontos de antes na mesma semana, para a vitória alcançar a meta de 60.
			for _, n := range []string{"a", "b"} {
				fim := w.mundo.Agora
				if err := w.banco.GravarOcorrencia(LinhaOcorrencia{ID: "antes:" + n, Modelo: "invasao_prado", Categoria: "evento",
					Inicio: o.Inicio - 1, Fim: &fim, Estado: "concluida", Semana: o.Semana, Dados: "{}", Salvo: fim}); err != nil {
					t.Fatal(err)
				}
				if err := w.banco.RegistrarParticipacao(LinhaParticipacao{Ocorrencia: "antes:" + n, Conta: p.D.ID, Nivel: 10,
					Modo: "h", Modos: "{}", Elegivel: 1, Pontos: 25}); err != nil {
					t.Fatal(err)
				}
			}
			contar := func(sql string, args ...any) (n int) {
				t.Helper()
				if err := w.banco.DB.QueryRow(sql, args...).Scan(&n); err != nil {
					t.Fatal(err)
				}
				return n
			}
			if _, err := w.banco.DB.Exec(`CREATE TRIGGER quebra BEFORE INSERT ON recompensas WHEN NEW.origem LIKE '` + tc.origem + `'
				BEGIN SELECT RAISE(ABORT, 'disco'); END`); err != nil {
				t.Fatal(err)
			}
			w.mundo.Eventos.terminar(o, EstadoEventoConcluida, "O Alfa caiu.")
			w.avancar(1)
			if n := contar(`SELECT COUNT(*) FROM participacoes WHERE ocorrencia = ?`, o.ID); n != 0 {
				t.Error("a participação foi gravada sem o prêmio")
			}
			if n := contar(`SELECT COUNT(*) FROM ocorrencias WHERE id = ? AND fim IS NOT NULL`, o.ID); n != 0 {
				t.Error("o evento fechou sem o prêmio")
			}
			if w.mundo.Falhas == 0 {
				t.Error("a falha não foi contada")
			}

			if _, err := w.banco.DB.Exec(`DROP TRIGGER quebra`); err != nil {
				t.Fatal(err)
			}
			w.avancar(5)
			for _, origem := range []string{o.ID, "semana:%"} {
				if n := contar(`SELECT COUNT(*) FROM recompensas WHERE conta = ? AND origem LIKE ? AND entregue_em IS NOT NULL`, p.D.ID, origem); n != 1 {
					t.Errorf("recompensas entregues de %s = %d, esperado 1", origem, n)
				}
			}
			if p.D.Fragmentos != 2 { // 1 do Alfa e 1 da meta
				t.Errorf("fragmentos = %d, esperado 2", p.D.Fragmentos)
			}
			w.avancar(5)
			if p.D.Fragmentos != 2 {
				t.Errorf("pagou de novo: %d fragmentos", p.D.Fragmentos)
			}
		})
	}
}
