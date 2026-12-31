package jogo

import (
	"encoding/json"
	"errors"
	"testing"
)

// TestPostgresHardeningO2_A6_GravPorIDRollbackEBaixarOferta valida O2-6 no PostgreSQL 17
// (inclusive salvarLotePostgres com multi-row UPSERT + synchronous_commit=off).
func TestPostgresHardeningO2_A6_GravPorIDRollbackEBaixarOferta(t *testing.T) {
	b, _ := abrirPostgresTeste(t, true)
	m := NewMundo(b, &OpcoesMundo{Agora: 1_700_000_000_000, Sorte: CriarSorteio(42), Eventos: true})
	p := criarJogadorOnda2(t, b, m, "PG17O2A6", 10)

	p.D.Ouro = 100
	if err := b.Salvar(p.D.ID, p.D); err != nil {
		t.Fatal(err)
	}
	p.D.Ouro = 500
	snap500 := clonarDadosPersonagem(p.D)
	seqAsync := b.ProxSeqGravacao()

	p.D.Ouro = 999
	if err := b.Transacao(func() error {
		if err := b.Salvar(p.D.ID, p.D); err != nil {
			return err
		}
		return errors.New("rollback simulado PG17")
	}); err == nil {
		t.Fatal("esperava erro no rollback PG17")
	}

	if err := b.SalvarLoteComSeq([]*DadosPersonagem{snap500}, seqAsync); err != nil {
		t.Fatalf("SalvarLoteComSeq PG17 falhou: %v", err)
	}
	carregado, err := b.CarregarPersonagem(p.D.ID)
	if err != nil {
		t.Fatal(err)
	}
	if carregado.Ouro != 500 {
		t.Fatalf("PG17 rollback suprimiu salvarLotePostgres válido: ouro=%d, esperado=500", carregado.Ouro)
	}

	// BaixarOferta no PG17.
	if err := b.BaixarOferta(999999, 5); err == nil {
		t.Fatal("PG17 BaixarOferta deveria falhar para oferta inexistente")
	}
	idOf, err := b.CriarOferta(LadoVenda, p.D.ID, "madeira_pinho", 5, 10, m.Agora, m.Agora+100_000)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.BaixarOferta(idOf, 999); err == nil {
		t.Fatal("PG17 BaixarOferta deveria falhar para quantidade > saldo")
	}
	if of, ok := b.Oferta(idOf); !ok || of.Quantidade != 5 {
		t.Fatalf("PG17 oferta alterada indevidamente: ok=%v qtd=%d", ok, of.Quantidade)
	}
	if err := b.BaixarOferta(idOf, 2); err != nil {
		t.Fatalf("PG17 BaixarOferta parcial: %v", err)
	}
	if err := b.BaixarOferta(idOf, 3); err != nil {
		t.Fatalf("PG17 BaixarOferta total: %v", err)
	}
	if _, ok := b.Oferta(idOf); ok {
		t.Fatal("PG17 oferta deveria ter sido removida")
	}
}

// TestPostgresHardeningO2_A5_M6_A7_MercadoVitoriaCheiaEChefe valida O2-5 e O2-7 ponta a ponta no PostgreSQL 17.
func TestPostgresHardeningO2_A5_M6_A7_MercadoVitoriaCheiaEChefe(t *testing.T) {
	b, _ := abrirPostgresTeste(t, true)
	m := NewMundo(b, &OpcoesMundo{
		Agora:     1_700_000_000_000,
		Sorte:     CriarSorteio(42),
		Eventos:   true,
		Masmorras: true,
		Folego:    true,
	})

	// O2-5 (A5 + M6) no PG17.
	p := criarJogadorOnda2(t, b, m, "PG17O2A5", 10)
	p.X, p.Y = m.Mapa.Nascimento.X, m.Mapa.Nascimento.Y
	p.D.Cofre["madeira_pinho"] = ESPACOS_COFRE
	p.D.Mochila = map[string]int{"madeira_pinho": 15}
	resAn := m.Mercado.Anunciar(p, "madeira_pinho", 15, 10)
	if !resAn.Ok {
		t.Fatalf("PG17 Anunciar: %s", resAn.Erro)
	}
	ofID := *resAn.Valor.(Fechado).ID
	p.X, p.Y = 20, 20
	if r := m.Mercado.Cancelar(p, ofID); r.Ok {
		t.Fatal("PG17 Cancelar fora da vila deveria falhar")
	}
	p.X, p.Y = m.Mapa.Nascimento.X, m.Mapa.Nascimento.Y
	if r := m.Mercado.Cancelar(p, ofID); !r.Ok {
		t.Fatalf("PG17 Cancelar na vila com espaço na mochila: %s", r.Erro)
	}
	pDisco, err := b.CarregarPersonagem(p.D.ID)
	if err != nil {
		t.Fatal(err)
	}
	if Contar(pDisco.Cofre) > ESPACOS_COFRE || pDisco.Mochila["madeira_pinho"] != 15 {
		t.Fatalf("PG17 cofre/mochila inconsistentes: cofre=%d mochila=%d", Contar(pDisco.Cofre), pDisco.Mochila["madeira_pinho"])
	}

	// O2-7 (A7) Vitória Cheia offline atômica no PG17.
	pEv := criarJogadorOnda2(t, b, m, "PG17O2A7", 30)
	if err := b.Salvar(pEv.D.ID, pEv.D); err != nil {
		t.Fatal(err)
	}
	ev := m.Eventos
	o := ev.nova("lobo_alfa:pg17a7", ModeloLoboAlfa, m.Agora-60_000)
	o.Estado = EstadoEventoAtiva
	o.Decorrido = 60_000
	o.N = 1
	o.Inscritos[pEv.D.ID] = &InscritoEvento{
		Conta: pEv.D.ID, Nome: pEv.D.Nome, Nivel: 30, Contado: true, Janelas: 10,
		Dano:    map[string]float64{"h": 5000, "r": 0, "a": 0},
		Sofrido: map[string]float64{"h": 100, "r": 0, "a": 0},
	}
	ev.Vivas[o.ID] = o
	delete(m.Jogadores, pEv.D.ID)

	ev.terminar(o, EstadoEventoConcluida, "Derrotado")
	rec, okRec := b.Recompensa(o.ID, pEv.D.ID)
	if !okRec {
		t.Fatal("PG17 esperava recompensa criada")
	}
	var pr PremioEvento
	if err := json.Unmarshal([]byte(rec.Premio), &pr); err != nil || !pr.Cheia {
		t.Fatalf("PG17 esperava Cheia=true: err=%v pr=%+v", err, pr)
	}
	pEvDisco, err := b.CarregarPersonagem(pEv.D.ID)
	if err != nil {
		t.Fatal(err)
	}
	if pEvDisco.Folego == nil || pEvDisco.Folego.Vitorias != 1 {
		t.Fatalf("PG17 Folego.Vitorias offline deveria ser 1: %+v", pEvDisco.Folego)
	}

	// Leitura rápida (pool RO) no PG17 para O2-4 (A4).
	if cid, ok := b.ContaPorNomeRapido("pg17o2a7"); !ok || cid != pEv.D.ID {
		t.Fatalf("PG17 ContaPorNomeRapido falhou: ok=%v cid=%d", ok, cid)
	}
	if b.ExclusaoMarcadaRapido(pEv.D.ID) {
		t.Fatal("PG17 ExclusaoMarcadaRapido deveria ser false")
	}
	if dRap, err := b.CarregarPersonagemRapido(pEv.D.ID); err != nil || dRap == nil || dRap.ID != pEv.D.ID {
		t.Fatalf("PG17 CarregarPersonagemRapido falhou: err=%v d=%+v", err, dRap)
	}
	if b.TemChaveRapido(pEv.D.ID) {
		t.Fatal("PG17 TemChaveRapido deveria ser false sem chave")
	}
}
