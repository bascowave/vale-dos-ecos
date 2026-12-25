package jogo

import (
	"errors"
	"testing"
)

// Uma ficha que não grava não pode impedir o salvamento dos outros nem o do resto do mundo.
func TestSalvarFichaComErroNaoSeguraOsOutros(t *testing.T) {
	for _, assincrono := range []bool{false, true} {
		w := novoMundo(t)
		salvar := func() {
			w.mundo.Travar()
			defer w.mundo.Destravar()
			if assincrono {
				w.mundo.SalvarTudoAssincrono()
				w.mundo.AguardarSalvamento()
			} else {
				w.mundo.SalvarTudo()
			}
		}
		ouro := func(p *Jogador) int64 {
			d, err := w.banco.CarregarPersonagem(p.D.ID)
			if err != nil || d == nil {
				t.Fatalf("carregar %s: %v", p.D.Nome, err)
			}
			return d.Ouro
		}
		medido := func() (n int64) {
			if err := w.banco.queryRow(`SELECT COALESCE(SUM(criado), 0) FROM economia WHERE origem = 'teste'`).Scan(&n); err != nil {
				t.Fatal(err)
			}
			return n
		}
		todos := []*Jogador{w.jogador("Ana"), w.jogador("Bia"), w.jogador("Caio"), w.jogador("Duda"), w.jogador("Eva")}
		salvar()
		bia := todos[1]
		antes := map[*Jogador]int64{}
		for _, p := range todos {
			antes[p] = ouro(p)
			w.mundo.GanharOuro(p, 100, "teste")
		}
		w.banco.setAntesSalvar(func(id int64) error {
			if id == bia.D.ID {
				return errors.New("ficha ruim")
			}
			return nil
		})
		salvar()
		salvar() // a ficha ruim continua lá: nada pode ser contado duas vezes
		for _, p := range todos {
			quer := antes[p] + 100
			if p == bia {
				quer = antes[p]
			}
			if veio := ouro(p); veio != quer {
				t.Errorf("assíncrono=%v: %s tem %d de ouro gravado, e deveria ter %d", assincrono, p.D.Nome, veio, quer)
			}
		}
		if n := medido(); n != 500 {
			t.Errorf("assíncrono=%v: a medida do ouro deveria ser 500, e veio %d", assincrono, n)
		}

		// Passado o erro, a ficha que faltava é gravada sem precisar mudar de novo.
		w.banco.setAntesSalvar(nil)
		salvar()
		if veio := ouro(bia); veio != antes[bia]+100 {
			t.Errorf("assíncrono=%v: Bia deveria ter sido gravada depois do erro, e tem %d", assincrono, veio)
		}
		if n := medido(); n != 500 {
			t.Errorf("assíncrono=%v: a medida do ouro mudou para %d", assincrono, n)
		}
	}
}

// Igual ao de cima, com o erro vindo do próprio banco no meio da transação: a conta sumiu, e a ficha não tem dono.
func salvarComContaApagada(t *testing.T, b *Banco) {
	m := NewMundo(b, &OpcoesMundo{Agora: 1_800_000_000_000, Sorte: CriarSorteio(7)})
	var todos []*Jogador
	for _, nome := range []string{"SalvaAna", "SalvaBia", "SalvaCaio", "SalvaDuda"} {
		id, ok, err := b.CriarConta(nome, "senha-de-teste")
		if err != nil || !ok {
			t.Fatalf("criar %s: %v", nome, err)
		}
		todos = append(todos, m.Entrar(id))
	}
	m.SalvarTudo()
	if err := b.RemoverConta(todos[1].D.ID); err != nil {
		t.Fatal(err)
	}
	for _, p := range todos {
		m.GanharOuro(p, 100, "teste")
	}
	m.SalvarTudoAssincrono()
	m.AguardarSalvamento()
	for i, p := range todos {
		d, err := b.CarregarPersonagem(p.D.ID)
		if err != nil {
			t.Fatal(err)
		}
		if i == 1 {
			if d != nil {
				t.Error("a ficha da conta apagada não deveria existir")
			}
			continue
		}
		if d == nil || d.Ouro != p.D.Ouro {
			t.Errorf("%s não foi gravada: %+v", p.D.Nome, d)
		}
	}
	var n int64
	if err := b.queryRow(`SELECT COALESCE(SUM(criado), 0) FROM economia WHERE origem = 'teste'`).Scan(&n); err != nil || n != 400 {
		t.Errorf("a medida do ouro deveria ser 400, e veio %d (%v)", n, err)
	}
}

func TestSalvarComContaApagada(t *testing.T) { salvarComContaApagada(t, novoMundo(t).banco) }

func TestPostgresSalvarComContaApagada(t *testing.T) {
	b, _ := abrirPostgresTeste(t, true)
	salvarComContaApagada(t, b)
}
