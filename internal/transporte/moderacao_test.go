package transporte

import (
	"strings"
	"testing"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func TestModeracaoSoParaQuemTemCargo(t *testing.T) {
	st := novoServidorTeste(t)
	entrar := func(nome string) (token, chave string) {
		t.Helper()
		_, m := st.jsonReq("POST", "/api/registrar", map[string]any{"nome": nome, "senha": "senha-de-teste"}, "")
		token, _ = m["token"].(string)
		_, m = st.jsonReq("POST", "/api/chave", map[string]any{}, token)
		chave, _ = m["chave"].(string)
		if token == "" || chave == "" {
			t.Fatalf("entrar %s: %v", nome, m)
		}
		return
	}
	basco, chaveBasco := entrar("Basco")
	ana, chaveAna := entrar("Ana")
	st.srv.mundo.Travar()
	st.srv.mundo.Moderacao, _ = jogo.NewModeracao(st.srv.mundo, []string{"Basco"})
	st.srv.mundo.Destravar()

	ferramentas := func(chave string) string {
		b := ""
		r, _ := mcpCall(t, st.http, chave, "tools/list", map[string]any{})["result"].(map[string]any)
		l, _ := r["tools"].([]any)
		for _, f := range l {
			b += f.(map[string]any)["name"].(string) + " "
		}
		return b
	}
	if !strings.Contains(ferramentas(chaveBasco), "moderar") || strings.Contains(ferramentas(chaveAna), "moderar") {
		t.Fatal("a ferramenta é só do moderador")
	}
	moderar := func(chave string, args map[string]any) (string, bool) {
		t.Helper()
		r, _ := mcpCall(t, st.http, chave, "tools/call", map[string]any{"name": "moderar", "arguments": args})["result"].(map[string]any)
		c, _ := r["content"].([]any)
		if len(c) == 0 {
			return "", true
		}
		erro, _ := r["isError"].(bool)
		return c[0].(map[string]any)["text"].(string), erro
	}
	if txt, erro := moderar(chaveAna, map[string]any{}); !erro || strings.Contains(txt, "Alertas") {
		t.Fatalf("Ana moderou: %q", txt)
	}
	if txt, erro := moderar(chaveBasco, map[string]any{}); erro || !strings.Contains(txt, "Jogadores no vale: ") || !strings.Contains(txt, "Relatos abertos: 0.") {
		t.Fatalf("ronda: %q", txt)
	}
	if txt, erro := moderar(chaveBasco, map[string]any{"operacao": "relatar", "tipo": "bug", "jogador": "Ana", "texto": "Ficou presa na ponte"}); erro {
		t.Fatalf("relatar: %q", txt)
	}
	if txt, _ := moderar(chaveBasco, map[string]any{"operacao": "relatos"}); !strings.Contains(txt, "Ficou presa na ponte") {
		t.Fatalf("relatos: %q", txt)
	}

	for token, quer := range map[string]int{"": 401, ana: 404, basco: 200} {
		if resp, _ := st.jsonReq("GET", "/api/moderacao", nil, token); resp.StatusCode != quer {
			t.Errorf("GET: %d, e deveria ser %d", resp.StatusCode, quer)
		}
	}
	if resp, _ := st.jsonReq("POST", "/api/moderacao/resolver", map[string]any{"id": 1}, ana); resp.StatusCode != 404 {
		t.Fatalf("Ana resolveu: %d", resp.StatusCode)
	}
	if resp, m := st.jsonReq("POST", "/api/moderacao/resolver", map[string]any{"id": 1}, basco); resp.StatusCode != 200 {
		t.Fatalf("resolver: %d %v", resp.StatusCode, m)
	}
	if resp, m := st.jsonReq("POST", "/api/moderacao/relatar", map[string]any{"tipo": "bug", "texto": "Outro problema"}, basco); resp.StatusCode != 200 {
		t.Fatalf("relatar pela página: %d %v", resp.StatusCode, m)
	}
	if resp, b := st.req("GET", "/moderacao", nil, nil); resp.StatusCode != 200 || !strings.Contains(string(b), "moderacao.js") {
		t.Fatalf("página: %d", resp.StatusCode)
	}
}
