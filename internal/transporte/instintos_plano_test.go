package transporte

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

// O relato: executar_plano conferia o espaço com os instintos antigos e só depois aplicava os que vieram na chamada.
func TestMcpExecutarPlanoConfereComInstintosNovos(t *testing.T) {
	st := novoServidorTeste(t)
	a := novoAgenteQA(t, st, "InstintoQA")
	base := jogo.Instintos{CurarAbaixo: 61, FugirAbaixo: 17, MochilaCheia: "depositar", Revidar: false, Esquivar: true}
	preparar := func(mochilaCheia string) {
		a.mexer(func(m *jogo.Mundo, p *jogo.Jogador) {
			m.Parar(p)
			p.D.Mochila = map[string]int{}
			p.D.Cofre = map[string]int{"minerio_ferro": 1715}
			p.D.Instintos = base
			p.D.Instintos.MochilaCheia = mochilaCheia
		})
	}
	passos := []any{map[string]any{"acao": "coletar", "alvo": "erva_sol", "quantidade": 2130}}
	// O que cada instinto faz a conferência dizer; vender não tem do que avisar.
	marca := map[string]string{"depositar": "enchem com 425 de 2130", "vender": "", "parar": `está em \"parar\"`}

	conferirCaso := func(de string, instintos map[string]any, quer jogo.Instintos) {
		t.Helper()
		onde, _ := json.Marshal(map[string]any{"de": de, "instintos": instintos})
		preparar(de)
		args := map[string]any{"intencao": "QA", "passos": passos}
		if instintos != nil {
			args["instintos"] = instintos
		}
		executar := a.dados("executar_plano", args)
		if executar["iniciado"] != true {
			t.Fatalf("%s: não começou: %v", onde, executar)
		}
		a.mexer(func(m *jogo.Mundo, p *jogo.Jogador) {
			if p.D.Instintos != quer {
				t.Errorf("%s: ficou %+v, queria %+v", onde, p.D.Instintos, quer)
			}
			m.SalvarTudo()
		})
		if d, err := st.srv.banco.CarregarPersonagem(a.id); err != nil || d == nil || d.Instintos != quer || d.Plano == nil {
			t.Errorf("%s: gravou %+v, %v", onde, d, err)
		}
		// Mesmo personagem, já com os instintos novos: conferir_plano tem de dizer o mesmo.
		preparar(quer.MochilaCheia)
		conferir := a.dados("conferir_plano", map[string]any{"passos": passos})
		x, _ := json.Marshal(executar["avisos"])
		c, _ := json.Marshal(conferir["avisos"])
		if string(x) != string(c) {
			t.Errorf("%s: executar avisou %s e conferir %s", onde, x, c)
		}
		for instinto, texto := range marca {
			if texto != "" && strings.Contains(string(x), texto) != (instinto == quer.MochilaCheia) {
				t.Errorf("%s: aviso de %q errado: %s", onde, instinto, x)
			}
		}
		if quer.MochilaCheia == "vender" && string(x) != "[]" {
			t.Errorf("%s: vender avisou %s", onde, x)
		}
	}

	for de := range marca {
		quer := base
		quer.MochilaCheia = de
		conferirCaso(de, nil, quer)
		conferirCaso(de, map[string]any{}, quer)
		for para := range marca {
			quer.MochilaCheia = para
			conferirCaso(de, map[string]any{"mochila_cheia": para}, quer)
		}
		// mochila_cheia omitida, com zero e booleano presentes: só eles mudam.
		quer.MochilaCheia, quer.CurarAbaixo, quer.Revidar = de, 0, true
		conferirCaso(de, map[string]any{"curar_abaixo": 0, "revidar": true}, quer)
	}
}

func TestMcpPlanoRecusadoNaoMudaInstintosNemPlano(t *testing.T) {
	st := novoServidorTeste(t)
	a := novoAgenteQA(t, st, "RecusaQA")
	a.usar("executar_plano", map[string]any{"intencao": "o de antes", "passos": []any{map[string]any{"acao": "esperar", "segundos": 600}}})
	var antes *jogo.EstadoPlano
	var instintos jogo.Instintos
	a.mexer(func(m *jogo.Mundo, p *jogo.Jogador) { antes, instintos = p.D.Plano, p.D.Instintos })
	if antes == nil {
		t.Fatal("o plano de antes não começou")
	}
	vender := map[string]any{"mochila_cheia": "vender", "curar_abaixo": 5, "revidar": false}
	bom := map[string]any{"acao": "coletar", "alvo": "erva_sol"}
	for _, c := range []struct {
		nome      string
		passo     map[string]any
		instintos any
		erro      string
	}{
		{"alvo inexistente", map[string]any{"acao": "coletar", "alvo": "nao_existe"}, vender, "O plano não começou"},
		{"impossível", map[string]any{"acao": "equipar", "item": "espada_ferro"}, vender, "O plano não começou"},
		{"ação inválida", map[string]any{"acao": "voar"}, vender, "passo inválido"},
		{"mochila_cheia inválida", bom, map[string]any{"mochila_cheia": "queimar", "curar_abaixo": 5}, "mochila_cheia inválido"},
		{"curar fora da faixa", bom, map[string]any{"mochila_cheia": "vender", "curar_abaixo": 96}, "curar_abaixo"},
		{"instintos de outro tipo", bom, "vender", "instintos inválidos"},
	} {
		s := a.usar("executar_plano", map[string]any{"intencao": "QA", "passos": []any{c.passo}, "instintos": c.instintos})
		contemQA(t, c.nome, s, c.erro, `"isError":true`)
		a.mexer(func(m *jogo.Mundo, p *jogo.Jogador) {
			if p.D.Instintos != instintos || p.D.Plano != antes || antes.Situacao != "rodando" {
				t.Errorf("%s: mudou para %+v, plano %+v", c.nome, p.D.Instintos, p.D.Plano)
			}
			m.SalvarAgora()
		})
		if d, err := st.srv.banco.CarregarPersonagem(a.id); err != nil || d == nil || d.Instintos != instintos || d.Plano == nil || d.Plano.Plano.Intencao == nil || *d.Plano.Plano.Intencao != "o de antes" {
			t.Errorf("%s: gravou %+v, %v", c.nome, d, err)
		}
	}
}

// dados chama a ferramenta e devolve o structuredContent.
func (a *agenteQA) dados(nome string, args map[string]any) map[string]any {
	a.t.Helper()
	out := mcpCall(a.t, a.st.http, a.chave, "tools/call", map[string]any{"name": nome, "arguments": args})
	r, _ := out["result"].(map[string]any)
	d, ok := r["structuredContent"].(map[string]any)
	if !ok {
		a.t.Fatalf("%s: %v", nome, out)
	}
	return d
}
