package jogo

import (
	"encoding/json"
	"testing"
)

// conferirOuro prova que a sessão explica cada moeda: nada some nem aparece sem origem.
func conferirOuro(t *testing.T, p *Jogador, antes int64, onde string) {
	t.Helper()
	s := p.D.Sessao
	if s == nil {
		if p.D.Ouro != antes {
			t.Fatalf("%s: ouro mudou de %d para %d sem sessão", onde, antes, p.D.Ouro)
		}
		return
	}
	if conta := somaOuro(s.Entradas) - somaOuro(s.Saidas) + s.Recebido - s.Pago - s.Retido; p.D.Ouro-antes != conta {
		t.Fatalf("%s: o ouro mudou %d e a sessão explica %d (%+v)", onde, p.D.Ouro-antes, conta, s)
	}
}

func TestSessaoContaTrabalhoEOuro(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Sessao")
	w.mundo.Conectar(p)
	ouro := p.D.Ouro
	pl := plano([]Passo{passoDe("coletar", "pinheiro", 8), passoItem("vender", "madeira_pinho", 0), passoDe("cacar", "rato", 2)})
	if r := w.mundo.IniciarPlano(p, pl, "humano"); !r.Ok {
		t.Fatal(r.Erro)
	}
	w.avancar(900, func() bool { return p.D.Plano == nil })
	if p.D.Plano != nil {
		t.Fatal("o plano não terminou")
	}
	conferirOuro(t, p, ouro, "depois do plano")
	s := p.D.Sessao
	if s.Conseguidos["madeira_pinho"] != 8 || s.Vendidos["madeira_pinho"] != 8 {
		t.Fatalf("madeira: conseguidos %d, vendidos %d", s.Conseguidos["madeira_pinho"], s.Vendidos["madeira_pinho"])
	}
	if s.Abates["rato"] < 2 || s.Dano <= 0 || s.XP[PericiaCorte] != p.D.XP[PericiaCorte] || s.XP[PericiaCombate] != p.D.XP[PericiaCombate] {
		t.Fatalf("luta ou experiência não bate: %+v", s)
	}
	if len(s.Fins) != 1 || s.Fins[0].Como != "concluido" {
		t.Fatalf("fins: %+v", s.Fins)
	}
	o := DadosSessao(w.mundo, p)
	if o.Modos["rotina"].Segundos == 0 || o.AtivoSegundos == 0 {
		t.Fatalf("sem tempo de rotina: %+v", o)
	}
	// Parado na praça o tempo de atividade não corre.
	antes := o.AtivoSegundos
	w.avancar(30, func() bool { return w.mundo.Atividade(p) == AtividadeEsperando })
	ativo := DadosSessao(w.mundo, p).AtivoSegundos
	w.avancar(60)
	if d := DadosSessao(w.mundo, p).AtivoSegundos - ativo; d > 1 {
		t.Fatalf("parado contou %d s (antes %d)", d, antes)
	}
}

func TestSessaoTransferenciaNaoEhGanho(t *testing.T) {
	w := novoMundo(t)
	a, b := w.jogador("Vende"), w.jogador("Compra")
	a.D.Cofre["madeira_pinho"] = 20
	a.D.Ouro, b.D.Ouro = 500, 2000
	for _, p := range []*Jogador{a, b} { // o mercado pede níveis somados
		for per := range PERICIAS {
			p.D.XP[Pericia(per)] = XpDoNivel(5)
		}
	}
	// Cofre para mochila não é ganho.
	if s := a.D.Sessao; s != nil && Contar(s.Conseguidos) != 0 {
		t.Fatalf("conseguidos sem trabalho: %+v", s.Conseguidos)
	}
	enc := w.mundo.Mercado.Encomendar(b, "madeira_pinho", 10, 20)
	if !enc.Ok {
		t.Fatal(enc.Erro)
	}
	conferirOuro(t, b, 2000, "encomenda aberta")
	if b.D.Sessao.Retido != 200 || somaOuro(b.D.Sessao.Saidas) != 0 {
		t.Fatalf("encomenda aberta: %+v", b.D.Sessao)
	}
	if r := w.mundo.Mercado.Anunciar(a, "madeira_pinho", 4, 20); !r.Ok {
		t.Fatal(r.Erro)
	}
	conferirOuro(t, a, 500, "vendeu 4")
	conferirOuro(t, b, 2000, "recebeu 4")
	if a.D.Sessao.Recebido <= 0 || a.D.Sessao.Entradas["mercado"] != 0 {
		t.Fatalf("venda entre jogadores virou ganho do mundo: %+v", a.D.Sessao)
	}
	if b.D.Sessao.Conseguidos["madeira_pinho"] != 0 {
		t.Fatalf("compra entre jogadores virou item conseguido: %+v", b.D.Sessao)
	}
	ofertas, _ := w.banco.OfertasDe(b.D.ID)
	for _, o := range ofertas {
		if r := w.mundo.Mercado.Cancelar(b, o.ID); !r.Ok {
			t.Fatal(r.Erro)
		}
	}
	conferirOuro(t, b, 2000, "encomenda cancelada")
	if b.D.Sessao.Retido != 0 {
		t.Fatalf("sobrou retido: %d", b.D.Sessao.Retido)
	}
}

func TestSessaoRollbackECopia(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Volta")
	w.mundo.GanharXp(p, PericiaCorte, 10)
	antes, _ := json.Marshal(p.D.Sessao)
	c := clonarSessao(p.D.Sessao)
	func() {
		defer func() { _ = recover() }()
		_ = w.mundo.Atomico([]int64{p.D.ID}, func() error {
			w.mundo.GanharXp(p, PericiaCorte, 99)
			panic("falhou no meio")
		})
	}()
	if agora, _ := json.Marshal(p.D.Sessao); string(agora) != string(antes) {
		t.Fatalf("a falha deixou rastro na sessão:\n%s\n%s", antes, agora)
	}
	w.mundo.GanharXp(p, PericiaCorte, 5)
	if c.XP[PericiaCorte] != 10 {
		t.Fatal("a cópia compartilha mapas com a original")
	}
}

func TestSessaoReconexaoEReinicio(t *testing.T) {
	banco, err := Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer banco.Fechar()
	w := novoMundoEm(t, banco)
	p := w.jogador("Reinicia")
	w.mundo.GanharXp(p, PericiaPesca, 40)
	w.avancar(1)
	desde := p.D.Sessao.Desde
	w.mundo.SalvarTudo()
	abrir := func(depois int64) *Jogador {
		m2 := NewMundo(banco, &OpcoesMundo{Agora: w.mundo.Agora + depois, Sorte: CriarSorteio(3)})
		return m2.Entrar(p.D.ID)
	}
	if q := abrir(29 * 60_000); q.D.Sessao.Desde != desde || q.D.Sessao.XP[PericiaPesca] != 40 {
		t.Fatalf("voltar em 29 min deveria continuar a sessão: %+v", q.D.Sessao)
	}
	q := abrir(31 * 60_000)
	if q.D.Sessao.Desde == desde || len(q.D.Sessao.XP) != 0 {
		t.Fatalf("voltar em 31 min deveria abrir outra: %+v", q.D.Sessao)
	}
	matchRE(t, ultimo(q, "sessao"), "40 de experiência")
}

func TestSessaoRitmoHonesto(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Ritmo")
	s := w.mundo.novaSessao(p)
	p.D.Sessao = s
	s.Janela = JanelaRitmo{Ativo: 60_000, XP: map[Pericia]int{PericiaCorte: 50}}
	if r, m := w.mundo.ritmoDaSessao(p, s); r != nil || m == "" {
		t.Fatal("um minuto não dá ritmo")
	}
	s.Janela.Ativo = 10 * 60_000
	r, _ := w.mundo.ritmoDaSessao(p, s)
	if r.XP != 300 || len(r.Niveis) != 1 || r.Niveis[0].PorHora != 300 || r.Niveis[0].Segundos == nil {
		t.Fatalf("ritmo: %+v", r)
	}
	p.D.XP[PericiaCorte] = XpDoNivel(NIVEL_MAXIMO - 1)
	if r, _ = w.mundo.ritmoDaSessao(p, s); r.Niveis[0].Segundos != nil || r.Niveis[0].Motivo == "" {
		t.Fatalf("estimativa absurda deveria calar: %+v", r.Niveis[0])
	}
}
