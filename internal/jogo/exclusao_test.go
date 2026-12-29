package jogo

import "testing"

// excluirConta percorre o caminho inteiro: desativar, desistir, desativar de novo e, no fim do prazo, apagar.
func excluirConta(t *testing.T, b *Banco) {
	w := novoMundoEm(t, b)
	m := w.mundo
	ana, bia := w.jogador("Ana"), w.jogador("Bia")
	id := ana.D.ID
	m.Travar()
	defer m.Destravar()

	if r := m.Grupos.Convidar(ana, "Bia"); !r.Ok {
		t.Fatal(r)
	}
	if r := m.Grupos.Responder(bia, true); !r.Ok {
		t.Fatal(r)
	}
	ana.D.Mochila["pao"], ana.D.Ouro = 10, 500
	liberarMercado(ana)
	if r := m.Mercado.Anunciar(ana, "pao", 4, 7); !r.Ok {
		t.Fatal(r)
	}
	espera := 600
	if r := m.IniciarPlano(ana, plano([]Passo{{Acao: "esperar", Segundos: &espera}}), "humano"); !r.Ok {
		t.Fatal(r)
	}
	sessao, err := b.CriarSessao(id)
	if err != nil {
		t.Fatal(err)
	}
	chave, err := b.GerarChave(id)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.RegistrarNegocio("pao", 1, 5, id, m.Agora); err != nil {
		t.Fatal(err)
	}
	m.SalvarAgora()

	fim := m.Agora + PrazoExclusao
	if em, err := b.AgendarExclusao(id, fim); err != nil || em != fim {
		t.Fatalf("agendar: %d %v", em, err)
	}
	m.Desativar(id)
	if _, ok := b.ContaDaSessao(sessao); ok {
		t.Error("a sessão deveria ter caído")
	}
	if _, ok := b.ContaDaChave(chave); ok {
		t.Error("a chave do agente deveria ter caído")
	}
	if m.Jogadores[id] != nil || m.Entrar(id) != nil {
		t.Error("conta desativada não entra no vale")
	}
	if m.Perfil("Ana") != nil {
		t.Error("o perfil deveria sumir")
	}
	if m.Grupos.DoPersonagem[id] != nil || m.Grupos.De(bia) != nil {
		t.Error("o grupo de dois deveria ter se desfeito")
	}
	if o, _ := b.OfertasDe(id); len(o) != 0 {
		t.Errorf("sobrou anúncio: %+v", o)
	}
	if ids, _ := b.ComPlanoAtivo(); len(ids) != 0 {
		t.Errorf("o plano voltaria sozinho ao reiniciar: %v", ids)
	}
	ranking := func() (tem bool) {
		l, err := b.RankingResumo()
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range l {
			tem = tem || c.ID == id
		}
		return
	}
	if ranking() {
		t.Error("conta desativada não aparece no ranking")
	}

	// Pedir de novo não adia o prazo, e antes da hora nada é apagado.
	if em, err := b.AgendarExclusao(id, fim+1000); err != nil || em != fim {
		t.Errorf("o prazo mudou: %d %v", em, err)
	}
	if n := m.ApagarContasVencidas(fim - 1); n != 0 {
		t.Errorf("apagou %d antes da hora", n)
	}

	// Desistiu: volta tudo, com o que estava anunciado no cofre.
	if voltou, err := b.CancelarExclusao(id); err != nil || !voltou {
		t.Fatalf("cancelar: %v %v", voltou, err)
	}
	if voltou, _ := b.CancelarExclusao(id); voltou {
		t.Error("não havia mais o que cancelar")
	}
	if n := m.ApagarContasVencidas(fim + 1); n != 0 {
		t.Error("apagou a conta de quem desistiu")
	}
	p := m.Entrar(id)
	if p == nil || p.D.Mochila["pao"] != 6 || p.D.Cofre["pao"] != 4 || p.D.Ouro != ana.D.Ouro || p.D.Plano != nil {
		t.Fatalf("a ficha não voltou como estava: %+v", p)
	}
	if !ranking() {
		t.Error("quem voltou aparece de novo no ranking")
	}

	// Passou o prazo: some a conta e o que era dela, e o nome fica livre.
	if _, err := b.AgendarExclusao(id, fim); err != nil {
		t.Fatal(err)
	}
	m.Desativar(id)
	if n := m.ApagarContasVencidas(fim); n != 1 {
		t.Fatalf("apagou %d", n)
	}
	for _, q := range []string{
		`SELECT COUNT(*) FROM contas WHERE id = ?`, `SELECT COUNT(*) FROM personagens WHERE id = ?`,
		`SELECT COUNT(*) FROM ranking_resumo WHERE conta = ?`, `SELECT COUNT(*) FROM negocios WHERE comprador = ?`,
	} {
		var n int
		if err := b.queryRow(q, id).Scan(&n); err != nil || n != 0 {
			t.Errorf("%s: %d %v", q, n, err)
		}
	}
	if b.queryRow(`SELECT 1 FROM contas WHERE id = ?`, bia.D.ID).Scan(new(int)) != nil {
		t.Error("a conta de Bia não podia ser tocada")
	}
	if _, ok, err := b.CriarConta("Ana", "outra-senha-boa"); !ok || err != nil {
		t.Errorf("o nome deveria estar livre: %v %v", ok, err)
	}
}

func TestExcluirConta(t *testing.T) { excluirConta(t, novoMundo(t).banco) }

func TestPostgresExcluirConta(t *testing.T) {
	b, _ := abrirPostgresTeste(t, true)
	excluirConta(t, b)
}
