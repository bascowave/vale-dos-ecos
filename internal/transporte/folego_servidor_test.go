package transporte

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func TestServidorFolegoPeloAgenteEPelaTela(t *testing.T) {
	st := novoServidorTeste(t)
	id, ok, err := st.srv.banco.CriarConta("Folegudo", "senha-de-teste")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	chave, err := st.srv.banco.GerarChave(id)
	if err != nil {
		t.Fatal(err)
	}
	pedir := func(metodo string, params any) string {
		return jsonDe(mcpCall(t, st.http, chave, metodo, params))
	}
	usar := func(nome string, args map[string]any) string {
		return pedir("tools/call", map[string]any{"name": nome, "arguments": args})
	}
	tela := func() string {
		st.srv.mundo.Travar()
		defer st.srv.mundo.Destravar()
		return st.srv.rede.eu(st.srv.mundo.Entrar(id))
	}
	wiki := func(srv *Servidor) bool { return strings.Contains(string(srv.wiki), "Fôlego e descanso") }

	// Desligado: nada muda para o agente nem para a tela.
	if s := pedir("tools/list", map[string]any{}) + usar("observar", nil) + tela(); strings.Contains(s, "olego") || strings.Contains(s, "Fôlego") || wiki(st.srv) {
		t.Fatal("o fôlego apareceu num servidor sem ele")
	}

	st.srv.mundo.Travar()
	st.srv.mundo.Folego = true
	st.srv.mundo.Destravar()
	if s := pedir("tools/list", map[string]any{}); strings.Count(s, `"sem_folego"`) != 2 || strings.Count(s, `"renova_minutos"`) != 2 {
		t.Error("ferramentas sem o fôlego:", strings.Count(s, `"sem_folego"`), strings.Count(s, `"renova_minutos"`))
	}
	if s := usar("observar", nil); !strings.Contains(s, "Fôlego: 6 h com rendimento cheio") || !strings.Contains(s, `"resta_minutos":360`) {
		t.Error("observar:", s)
	}
	if s := tela(); !strings.Contains(s, `"folego":{"rendimento":100,"resta_minutos":360`) {
		t.Error("tela:", s)
	}
	plano := func(sem string) map[string]any {
		return map[string]any{"intencao": "teste", "sem_folego": sem, "passos": []any{map[string]any{"acao": "coletar", "alvo": "pinheiro", "quantidade": 5}}}
	}
	if s := usar("executar_plano", plano("dormir")); !strings.Contains(s, "sem_folego precisa ser") {
		t.Error("aceitou valor inválido:", s)
	}
	if s := usar("executar_plano", plano("parar")); !strings.Contains(s, `"iniciado":true`) {
		t.Error("executar:", s)
	}
	st.srv.mundo.Travar()
	if e := st.srv.mundo.Jogadores[id].D.Plano; e == nil || e.Plano.SemFolego != "parar" {
		t.Error("o plano perdeu o sem_folego")
	}
	st.srv.mundo.Destravar()

	// A rotina da tela usa outro leitor.
	pl, ok := parsePlanoJSON(map[string]any{"sem_folego": "parar", "passos": []any{map[string]any{"acao": "coletar", "alvo": "pinheiro"}}})
	if !ok || pl.SemFolego != "parar" {
		t.Error("rotina perdeu o sem_folego")
	}
	if _, ok := parsePlanoJSON(map[string]any{"sem_folego": "x", "passos": []any{map[string]any{"acao": "coletar", "alvo": "pinheiro"}}}); ok {
		t.Error("rotina aceitou valor inválido")
	}
	st.srv.mundo.Travar() // o mundo do teste já está andando, e montar um servidor mexe nele
	comFolego := NewServidor(st.srv.mundo, st.srv.banco, jogo.NewMoradores(st.srv.mundo, st.srv.banco, 0), Config{Host: "127.0.0.1"})
	st.srv.mundo.Destravar()
	if !wiki(comFolego) {
		t.Error("a wiki não explica o fôlego")
	}
}

func jsonDe(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
