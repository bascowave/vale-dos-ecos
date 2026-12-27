package transporte

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	"github.com/gorilla/websocket"
)

func TestExcluirContaPelaAPI(t *testing.T) {
	st := novoServidorTeste(t)
	quem := map[string]any{"nome": "Saida", "senha": "senha-de-teste"}
	resp, m := st.jsonReq("POST", "/api/registrar", quem, "")
	if resp.StatusCode != 200 {
		t.Fatalf("registrar: %d %v", resp.StatusCode, m)
	}
	token := m["token"].(string)

	ws, _, err := websocket.DefaultDialer.Dial(strings.Replace(st.http.URL, "http", "ws", 1)+"/ws", http.Header{"Origin": []string{st.http.URL}})
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	esperar := func(tipo string) {
		t.Helper()
		_ = ws.SetReadDeadline(time.Now().Add(5 * time.Second))
		for {
			_, b, err := ws.ReadMessage()
			if err != nil {
				t.Fatalf("esperando %s: %v", tipo, err)
			}
			var x struct{ T string }
			if json.Unmarshal(b, &x) == nil && x.T == tipo {
				return
			}
		}
	}
	_ = ws.WriteJSON(map[string]any{"t": "entrar", "token": token})
	esperar("entrou")

	// Só a sessão não basta, nem a senha errada.
	if resp, _ := st.jsonReq("POST", "/api/conta/excluir", map[string]any{"nome": "Saida"}, token); resp.StatusCode != 400 {
		t.Fatalf("sem senha: %d", resp.StatusCode)
	}
	if resp, _ := st.jsonReq("POST", "/api/conta/excluir", map[string]any{"nome": "Saida", "senha": "errada-errada"}, token); resp.StatusCode != 401 {
		t.Fatalf("senha errada: %d", resp.StatusCode)
	}
	if resp, _ := st.jsonReq("POST", "/api/chave", map[string]any{}, token); resp.StatusCode != 200 {
		t.Fatalf("a senha errada não podia derrubar a sessão: %d", resp.StatusCode)
	}

	resp, m = st.jsonReq("POST", "/api/conta/excluir", quem, "")
	em, _ := m["apagaEm"].(float64)
	if falta := int64(em) - time.Now().UnixMilli(); resp.StatusCode != 200 || falta > jogo.PrazoExclusao || falta < jogo.PrazoExclusao-60_000 {
		t.Fatalf("excluir: %d %v", resp.StatusCode, m)
	}
	esperar("sessao_invalida")
	if resp, _ := st.jsonReq("POST", "/api/chave", map[string]any{}, token); resp.StatusCode != 401 {
		t.Fatalf("a sessão deveria ter caído: %d", resp.StatusCode)
	}
	if resp, _ := st.jsonReq("POST", "/api/registrar", quem, ""); resp.StatusCode != 409 {
		t.Fatalf("o nome fica reservado durante o prazo: %d", resp.StatusCode)
	}

	// Entrar de novo cancela a exclusão, e só avisa uma vez.
	for _, quer := range []bool{true, false} {
		resp, m = st.jsonReq("POST", "/api/entrar", quem, "")
		if resp.StatusCode != 200 || m["voltou"] != quer {
			t.Fatalf("entrar: %d %v, queria voltou=%v", resp.StatusCode, m, quer)
		}
	}
	_ = ws.WriteJSON(map[string]any{"t": "entrar", "token": m["token"]})
	esperar("entrou")

	if resp, b := st.req("GET", "/excluir-conta", nil, nil); resp.StatusCode != 200 || !strings.Contains(string(b), "excluir.js") {
		t.Fatalf("página: %d", resp.StatusCode)
	}
	if resp, _ := st.req("GET", "/excluir.js", nil, nil); resp.StatusCode != 200 {
		t.Fatalf("script: %d", resp.StatusCode)
	}
}
