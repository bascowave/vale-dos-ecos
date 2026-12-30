package transporte

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func TestMCPQuedaNaoSomeComMuitosAvisos(t *testing.T) {
	l := []jogo.Evento{{Seq: 1, Tipo: "morte", Texto: "caiu"}}
	for i := 2; i <= 40; i++ {
		l = append(l, jogo.Evento{Seq: int64(i), Tipo: "luta", Texto: fmt.Sprint(i)})
	}
	r := recentesComQuedas(l, 12)
	if len(r) != 12 || r[0].Tipo != "morte" || r[1].Seq != 30 || r[11].Seq != 40 {
		t.Fatalf("linhas = %+v", r)
	}
	for i := range l {
		l[i].Tipo = "morte"
	}
	if r = recentesComQuedas(l, 12); len(r) != 12 || r[0].Seq != 29 {
		t.Fatalf("só quedas: %+v", r)
	}
}

func TestMCPPlanoNovoContaAQuedaNaoLida(t *testing.T) {
	st := novoServidorTeste(t)
	m := st.srv.mcp
	conta, ok, err := st.srv.banco.CriarConta("QuedaNaoLida", "frase boa para o teste")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	plano := map[string]any{"intencao": "testar", "passos": []any{map[string]any{"acao": "esperar", "segundos": float64(60)}}}
	executar := func() string {
		r, _ := m.chamar("executar_plano", plano, conta, nil, false, nil, t.Context())
		if r.IsError {
			t.Fatalf("executar_plano: %+v", r.Content)
		}
		return r.Content[0]["text"].(string)
	}
	executar()
	st.srv.mundo.Travar()
	st.srv.mundo.Evento(st.srv.mundo.Entrar(conta), "morte", "Lobo Alfa derrubou você.")
	st.srv.mundo.Destravar()
	m.varrerExpirados(time.Now().UnixMilli() + 6*3_600_000) // seis horas sem consultar
	if s := executar(); !strings.Contains(s, "Lobo Alfa derrubou você.") {
		t.Fatalf("a queda se perdeu: %s", s)
	}
	if s := executar(); strings.Contains(s, "Lobo Alfa derrubou você.") {
		t.Fatalf("a queda foi repetida: %s", s)
	}

	st.srv.mundo.Travar()
	delete(m.cursores, conta) // como depois de um reinício do servidor
	st.srv.mundo.Evento(st.srv.mundo.Entrar(conta), "morte", "Urso derrubou você.")
	st.srv.mundo.Destravar()
	if s := executar(); !strings.Contains(s, "Urso derrubou você.") {
		t.Fatalf("a queda depois do reinício se perdeu: %s", s)
	}

	st.srv.mundo.Travar()
	p := st.srv.mundo.Entrar(conta)
	p.D.Grimorio = map[string]jogo.Plano{"rotina": p.D.Plano.Plano}
	st.srv.mundo.Evento(p, "evento_cancelado", "Lobo Alfa foi cancelado.")
	st.srv.mundo.Destravar()
	r, _ := m.chamar("grimorio", map[string]any{"operacao": "executar", "nome": "rotina"}, conta, nil, false, nil, t.Context())
	if s := r.Content[0]["text"].(string); r.IsError || !strings.Contains(s, "Lobo Alfa foi cancelado.") {
		t.Fatalf("o plano salvo perdeu o cancelamento: %s", s)
	}
}
