package jogo

import (
	"strings"
	"testing"
)

func TestProgressoRitmoVoltaPausaEGanhos(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Cronista")

	if CalcularProgresso(w.mundo, p) != nil {
		t.Fatal("sem plano deveria devolver nil")
	}

	pl := plano([]Passo{
		{Acao: "coletar", Alvo: ptrStr("pinheiro"), Quantidade: ptrInt(10)},
	}, 2)
	if r := w.mundo.IniciarPlano(p, pl, "agente"); !r.Ok {
		t.Fatalf("IniciarPlano: %s", r.Erro)
	}
	e := p.D.Plano
	e.Feito = 5
	zero := int64(0)
	e.PrimeiroEm = &zero
	e.Ativo = 16_000
	e.AtivoPasso = 16_000
	e.Ganhos = &Balanco{
		XP:     map[Pericia]int{PericiaCorte: 50},
		Itens:  map[string]int{"tora": 5},
		Ouro:   0,
		Abates: map[string]int{},
	}
	g := CalcularProgresso(w.mundo, p)
	if g == nil || g.Situacao != "rodando" {
		t.Fatalf("progresso inesperado: %+v", g)
	}
	if g.Passo == nil || g.Passo.Previsao.Base != "ritmo_atual" || g.Passo.Previsao.Segundos == nil || *g.Passo.Previsao.Segundos != 20 {
		t.Fatalf("esperava previsão ritmo_atual=20s: %+v", g.Passo)
	}
	if g.Ganho.Real.XP[string(PericiaCorte)] != 50 || g.Ganho.Real.Itens["tora"] != 5 {
		t.Fatalf("ganhos reais inesperados: %+v", g.Ganho.Real)
	}
	if txt := ResumirProgresso(g); !strings.Contains(txt, "5/10") {
		t.Fatalf("resumo sem contagem: %s", txt)
	}

	// Volta anterior registrada serve como base para previsão de passo futuro.
	e.Volta = 1
	e.Duracoes = []*DuracaoPasso{{MS: 12_000, Feito: 10}}
	prev := prevFuturo(w.mundo, p, e, 0)
	if prev.Base != "volta_anterior" || prev.Segundos == nil || *prev.Segundos != 12 {
		t.Fatalf("esperava volta_anterior=12s: %+v", prev)
	}

	// Pausa preserva situacao="pausado".
	e.Situacao = "pausado"
	if gp := CalcularProgresso(w.mundo, p); gp == nil || gp.Situacao != "pausado" {
		t.Fatalf("esperava pausado: %+v", gp)
	}

	// Plano sem fim (repetir=0) não inventa tempo total.
	e.Situacao = "rodando"
	e.Plano.Repetir = 0
	if gi := CalcularProgresso(w.mundo, p); gi == nil || gi.PrevisaoPlano.Segundos != nil || !strings.Contains(gi.PrevisaoPlano.Motivo, "sem fim") {
		t.Fatalf("esperava motivo sem fim: %+v", gi)
	}

	// Chefe não inventa previsão.
	e.Plano.Passos = []Passo{{Acao: "cacar", Alvo: ptrStr("soberano"), Quantidade: ptrInt(1)}}
	e.Duracoes = nil
	e.Volta = 0
	e.Feito = 0
	if gc := CalcularProgresso(w.mundo, p); gc == nil || gc.Passo == nil || gc.Passo.Previsao.Segundos != nil {
		t.Fatalf("chefe não deveria ter previsão numérica: %+v", gc)
	}

	// Formatação auxiliar.
	if Duracao(65) != "65 s" || Duracao(120) != "2 min" {
		t.Fatalf("Duracao inesperada: %q / %q", Duracao(65), Duracao(120))
	}
	if !strings.Contains(DizerPrevisao(prevNada("sem dados")), "sem dados") {
		t.Fatalf("DizerPrevisao sem motivo")
	}
}
