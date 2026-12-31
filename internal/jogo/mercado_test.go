package jogo

// Porte de test/mercado.test.ts.

import (
	"math"
	"strings"
	"testing"
)

func liberarMercado(ps ...*Jogador) {
	for _, p := range ps {
		p.D.XP[PericiaCombate] = XpDoNivel(7) // soma >= 12 (MERCADO_SOMA_MINIMA)
	}
}

func TestMercadoAnunciarEEncomendar(t *testing.T) {
	w := novoMundo(t)
	ana := w.jogador("Ana")
	bia := w.jogador("Bia")
	liberarMercado(ana, bia)
	w.mundo.Travar()
	defer w.mundo.Destravar()

	ana.D.Mochila["pao"] = 10
	bia.D.Ouro = 200
	antesAna := ana.D.Ouro

	// Ana anuncia 5 pães a 6 (dentro do teto de loja = 7); ninguém encomendou ainda.
	r := w.mundo.Mercado.Anunciar(ana, "pao", 5, 6)
	if !r.Ok {
		t.Fatalf("anunciar: %+v", r)
	}
	f := r.Valor.(Fechado)
	if f.Feito != 0 || f.Aberto != 5 || f.ID == nil {
		t.Fatalf("fechado: %+v", f)
	}
	if ana.D.Mochila["pao"] != 5 {
		t.Fatalf("mochila de Ana: %d", ana.D.Mochila["pao"])
	}

	// Bia encomenda 3 pães a 6: casa na hora com o anúncio de Ana.
	r = w.mundo.Mercado.Encomendar(bia, "pao", 3, 6)
	if !r.Ok {
		t.Fatalf("encomendar: %+v", r)
	}
	f = r.Valor.(Fechado)
	if f.Feito != 3 || f.Aberto != 0 {
		t.Fatalf("fechado compra: %+v", f)
	}
	if bia.D.Mochila["pao"] != 3 {
		t.Fatalf("Bia deveria ter 3 pães: %d", bia.D.Mochila["pao"])
	}
	// Bia pagou 18; Ana recebeu 18 menos a taxa (5% arredondada para cima).
	taxa := int64(math.Ceil(18 * TAXA_MERCADO))
	if bia.D.Ouro != 200-18 {
		t.Fatalf("ouro de Bia: %d", bia.D.Ouro)
	}
	if ana.D.Ouro != antesAna+18-taxa {
		t.Fatalf("ouro de Ana: %d (esperado %d)", ana.D.Ouro, antesAna+18-taxa)
	}
}

func TestMercadoVendaNaHora(t *testing.T) {
	w := novoMundo(t)
	ana := w.jogador("Ana")
	bia := w.jogador("Bia")
	liberarMercado(ana, bia)
	w.mundo.Travar()
	defer w.mundo.Destravar()

	bia.D.Ouro = 100
	ana.D.Mochila["pao"] = 4

	// Bia encomenda 4 pães a 7 (retém 28).
	r := w.mundo.Mercado.Encomendar(bia, "pao", 4, 7)
	if !r.Ok {
		t.Fatalf("encomendar: %+v", r)
	}
	f := r.Valor.(Fechado)
	if f.Aberto != 4 || f.ID == nil {
		t.Fatalf("encomenda aberta: %+v", f)
	}
	if bia.D.Ouro != 100-28 {
		t.Fatalf("ouro retido: %d", bia.D.Ouro)
	}
	// Ana vende 4 pães a 5: o preço pedido (5) é menor que o da encomenda (7),
	// então fecha na hora pelo preço da encomenda.
	r = w.mundo.Mercado.Anunciar(ana, "pao", 4, 5)
	if !r.Ok {
		t.Fatalf("anunciar: %+v", r)
	}
	f = r.Valor.(Fechado)
	if f.Feito != 4 || f.Aberto != 0 {
		t.Fatalf("venda na hora: %+v", f)
	}
	// Bia já começa com 3 pães na mochila; os 4 comprados vão para o cofre.
	if bia.D.Cofre["pao"] != 4 || bia.D.Mochila["pao"] != 3 {
		t.Fatalf("itens: cofre=%d mochila=%d", bia.D.Cofre["pao"], bia.D.Mochila["pao"])
	}
}

func TestMercadoCancelar(t *testing.T) {
	w := novoMundo(t)
	ana := w.jogador("Ana")
	bia := w.jogador("Bia")
	liberarMercado(ana, bia)
	w.mundo.Travar()
	defer w.mundo.Destravar()

	ana.D.Mochila["pao"] = 10
	r := w.mundo.Mercado.Anunciar(ana, "pao", 4, 7)
	if !r.Ok {
		t.Fatalf("anunciar: %+v", r)
	}
	id := *r.Valor.(Fechado).ID
	if r := w.mundo.Mercado.Cancelar(bia, id); r.Ok {
		t.Fatal("Bia não é dona do anúncio")
	}
	if r := w.mundo.Mercado.Cancelar(ana, id); !r.Ok {
		t.Fatalf("cancelar: %+v", r)
	}
	// Os itens cancelados voltam para o cofre.
	if ana.D.Mochila["pao"]+ana.D.Cofre["pao"] != 10 || ana.D.Cofre["pao"] != 4 {
		t.Fatalf("itens deveriam voltar ao cofre: mochila=%d cofre=%d", ana.D.Mochila["pao"], ana.D.Cofre["pao"])
	}
	if r := w.mundo.Mercado.Cancelar(ana, id); r.Ok {
		t.Fatal("cancelar de novo deveria falhar")
	}
}

func TestMercadoLongeEValidacao(t *testing.T) {
	w := novoMundo(t)
	ana := w.jogador("Ana")
	liberarMercado(ana)
	w.mundo.Travar()
	defer w.mundo.Destravar()

	ana.D.Mochila["pao"] = 5
	// longe da vila
	porEntidade(w.mundo, ana, 10, 10)
	if !w.mundo.Mapa.NaVila(10, 10) {
		r := w.mundo.Mercado.Anunciar(ana, "pao", 1, 5)
		if r.Ok || !strings.Contains(r.Erro, "vila") {
			t.Fatalf("longe: %+v", r)
		}
	}
	porEntidade(w.mundo, ana, 80, 82)
	if r := w.mundo.Mercado.Anunciar(ana, "item_que_nao_existe", 1, 5); r.Ok {
		t.Fatal("item inválido deveria falhar")
	}
	if r := w.mundo.Mercado.Anunciar(ana, "pao", 0, 5); r.Ok {
		t.Fatal("quantidade zero deveria falhar")
	}
	if r := w.mundo.Mercado.Anunciar(ana, "pao", 5, 0); r.Ok {
		t.Fatal("preço zero deveria falhar")
	}
	if r := w.mundo.Mercado.Encomendar(ana, "pao", 1, 6); !r.Ok {
		t.Fatalf("encomenda válida: %+v", r)
	}
}

func TestMercadoResumoEHistorico(t *testing.T) {
	w := novoMundo(t)
	ana := w.jogador("Ana")
	bia := w.jogador("Bia")
	liberarMercado(ana, bia)
	w.mundo.Travar()
	defer w.mundo.Destravar()

	ana.D.Mochila["pao"] = 5
	bia.D.Ouro = 50
	_ = w.mundo.Mercado.Anunciar(ana, "pao", 2, 6)
	_ = w.mundo.Mercado.Encomendar(bia, "pao", 1, 6)
	r := w.mundo.Mercado.Resumo()
	item, ok := r["pao"]
	if !ok {
		t.Fatalf("resumo sem pão: %+v", r)
	}
	if item.Ultimo == nil || *item.Ultimo != 6 || item.Volume != 1 {
		t.Fatalf("histórico do pão: %+v", item)
	}
	// O resumo fica em cache (60s); avançar o tempo o renova.
	w.avancar(61)
	_ = w.mundo.Mercado.Resumo()
	_ = item
}

func TestMercadoIgnoraOfertaVencida(t *testing.T) {
	w := novoMundo(t)
	ana := w.jogador("Ana")
	bia := w.jogador("Bia")
	liberarMercado(ana, bia)
	w.mundo.Travar()
	defer w.mundo.Destravar()

	ana.D.Mochila["pao"] = 5
	bia.D.Ouro = 100
	if _, err := w.banco.CriarOferta(LadoVenda, ana.D.ID, "pao", 2, 6, w.mundo.Agora-10_000, w.mundo.Agora-1); err != nil {
		t.Fatalf("criar oferta vencida: %v", err)
	}
	r := w.mundo.Mercado.Encomendar(bia, "pao", 2, 6)
	if !r.Ok {
		t.Fatalf("encomendar: %+v", r)
	}
	f := r.Valor.(Fechado)
	if f.Feito != 0 || f.Aberto != 2 {
		t.Fatalf("oferta vencida não deveria casar: %+v", f)
	}
}

func TestMercadoCancelarRollbackSemDuplicar(t *testing.T) {
	w := novoMundo(t)
	ana := w.jogador("Ana")
	liberarMercado(ana)
	w.mundo.Travar()
	defer w.mundo.Destravar()

	ana.D.Mochila["pao"] = 10
	r := w.mundo.Mercado.Anunciar(ana, "pao", 4, 7)
	if !r.Ok {
		t.Fatalf("anunciar: %+v", r)
	}
	id := *r.Valor.(Fechado).ID
	cofreAntes := ana.D.Cofre["pao"]
	ouroAntes := ana.D.Ouro

	// Força falha de banco ao salvar durante devolver dentro de Atomico.
	if err := w.mundo.Atomico([]int64{ana.D.ID}, func() error {
		o, ok := w.banco.Oferta(id)
		if !ok {
			t.Fatal("oferta deveria existir")
		}
		// Remove oferta via query direta e dispara erro ao salvar conta inexistente.
		if err := w.mundo.Mercado.devolver(o, ""); err != nil {
			return err
		}
		return w.mundo.Lancar(999999, Lancamento{Ouro: 5})
	}); err == nil {
		t.Fatal("Atomico deveria falhar e desfazer")
	}
	if ana.D.Cofre["pao"] != cofreAntes || ana.D.Ouro != ouroAntes {
		t.Fatalf("rollback falhou: cofre=%d (era %d), ouro=%d (era %d)", ana.D.Cofre["pao"], cofreAntes, ana.D.Ouro, ouroAntes)
	}
	if _, ok := w.banco.Oferta(id); !ok {
		t.Fatal("oferta deveria continuar ativa após rollback")
	}
}
