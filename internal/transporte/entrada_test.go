package transporte

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

// As imagens da entrada e da prévia do link saem com o tipo certo, sem recompressão, e a página aponta para elas.
func TestImagensEPreviaDaEntrada(t *testing.T) {
	ts := novoServidorTeste2Fases(t, nil).http

	pedir := func(rota string) (*http.Response, []byte) {
		req, _ := http.NewRequest("GET", ts.URL+rota, nil)
		req.Header.Set("Accept-Encoding", "gzip")
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		corpo, _ := io.ReadAll(resp.Body)
		return resp, corpo
	}

	for rota, tipo := range map[string]string{
		"/arte/entrada-vale.webp":   "image/webp",
		"/arte/entrada-mao.webp":    "image/webp",
		"/arte/entrada-rotina.webp": "image/webp",
		"/arte/entrada-agente.webp": "image/webp",
		"/arte/compartilhar.jpg":    "image/jpeg",
	} {
		resp, corpo := pedir(rota)
		if resp.StatusCode != http.StatusOK || len(corpo) == 0 {
			t.Fatalf("%s: status=%d bytes=%d", rota, resp.StatusCode, len(corpo))
		}
		if ct := resp.Header.Get("Content-Type"); ct != tipo {
			t.Fatalf("%s: Content-Type=%q, queria %q", rota, ct, tipo)
		}
		if ce := resp.Header.Get("Content-Encoding"); ce != "" {
			t.Fatalf("%s não pode ser recomprimida: Content-Encoding=%q", rota, ce)
		}
	}

	req, _ := http.NewRequest("GET", ts.URL+"/", nil)
	resp, err := ts.Client().Do(req) // sem cabeçalho próprio, o cliente do Go descompacta sozinho
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	html, _ := io.ReadAll(resp.Body)
	for _, trecho := range []string{
		`<meta property="og:title" content="Vale dos Ecos — RPG online em português">`,
		`<meta property="og:image" content="https://valedosecos.com/arte/compartilhar.jpg">`,
		`<meta name="twitter:card" content="summary_large_image">`,
	} {
		if !strings.Contains(string(html), trecho) {
			t.Fatalf("index.html sem %s", trecho)
		}
	}
}
