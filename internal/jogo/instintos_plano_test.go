package jogo

import (
	"reflect"
	"strings"
	"testing"
)

func TestIniciarPlanoComInstintosEAtomico(t *testing.T) {
	w := novoMundo(t)
	p := comoNoRelato(w, "Instintiva")
	if r := w.mundo.IniciarPlano(p, plano([]Passo{{Acao: "esperar", Segundos: ptrInt(600)}}), "agente"); !r.Ok {
		t.Fatal(r.Erro)
	}
	limpar := func() { p.EuSujo, p.Sujo, p.DBSujo = 0, false, false }
	velhos, atual, recentes, eventos := p.D.Instintos, p.D.Plano, len(p.Recentes), len(p.Eventos)
	novos := Instintos{CurarAbaixo: 0, FugirAbaixo: 0, MochilaCheia: "vender"}

	limpar()
	for nome, passo := range map[string]Passo{
		"inválido":   {Acao: "coletar", Alvo: ptrStr("nao_existe")},
		"impossível": {Acao: "equipar", Item: ptrStr("espada_ferro")},
	} {
		if r := w.mundo.IniciarPlanoComInstintos(p, plano([]Passo{passo}), "agente", novos); r.Ok || r.Erro == "" {
			t.Errorf("%s: aceitou: %+v", nome, r)
		}
		if p.D.Instintos != velhos || p.D.Plano != atual || atual.Situacao != "rodando" || len(p.Recentes) != recentes || len(p.Eventos) != eventos {
			t.Errorf("%s: o plano recusado deixou rastro: %+v %+v", nome, p.D.Instintos, p.D.Plano)
		}
		if p.EuSujo != 0 || p.Sujo || p.DBSujo {
			t.Errorf("%s: marcou sujeira: %b %v %v", nome, p.EuSujo, p.Sujo, p.DBSujo)
		}
	}

	pl := plano([]Passo{{Acao: "coletar", Alvo: ptrStr("erva_sol"), Quantidade: ptrInt(2130)}})
	p.D.Cofre = map[string]int{"minerio_ferro": 1715}
	if r := w.mundo.IniciarPlanoComInstintos(p, pl, "agente", novos); !r.Ok || len(r.Avisos) != 0 {
		t.Fatalf("vender: %+v", r)
	}
	if p.D.Instintos != novos || p.D.Plano == atual || p.EuSujo&EuInstintos == 0 || !p.DBSujo {
		t.Errorf("não aplicou: %+v %b %v", p.D.Instintos, p.EuSujo, p.DBSujo)
	}
	// Sem instintos, valem os do personagem, e eles não são marcados como mudados.
	limpar()
	if r := w.mundo.IniciarPlano(p, pl, "agente"); !r.Ok || len(r.Avisos) != 0 || p.D.Instintos != novos || p.EuSujo&EuInstintos != 0 {
		t.Errorf("sem instintos: %+v %+v %b", r, p.D.Instintos, p.EuSujo)
	}
	novos.MochilaCheia = "depositar"
	r := w.mundo.IniciarPlanoComInstintos(p, pl, "agente", novos)
	_, _, avisos, _ := w.mundo.ConferirPlano(p, pl)
	if !r.Ok || !strings.Contains(strings.Join(r.Avisos, "\n"), "o cofre enchem com") || !reflect.DeepEqual(r.Avisos, avisos) {
		t.Errorf("depositar: %+v, conferir: %v", r, avisos)
	}
}
