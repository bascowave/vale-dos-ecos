package transporte

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestContratoCloudflarePages(t *testing.T) {
	dirCF := filepath.Join("..", "..", "deploy", "cloudflare-pages")

	// 1. _routes.json válido e dentro dos limites do Cloudflare Pages.
	rawRoutes, err := os.ReadFile(filepath.Join(dirCF, "_routes.json"))
	if err != nil {
		t.Fatalf("ler _routes.json: %v", err)
	}
	var routes struct {
		Version int      `json:"version"`
		Include []string `json:"include"`
		Exclude []string `json:"exclude"`
	}
	if err := json.Unmarshal(rawRoutes, &routes); err != nil {
		t.Fatalf("json _routes.json: %v", err)
	}
	if routes.Version != 1 {
		t.Fatalf("_routes.json version = %d, esperado 1", routes.Version)
	}
	if len(routes.Include) == 0 || len(routes.Include)+len(routes.Exclude) > 100 {
		t.Fatalf("contagem de regras inválida: include=%d exclude=%d", len(routes.Include), len(routes.Exclude))
	}
	contem := func(lista []string, alvo string) bool {
		for _, item := range lista {
			if len(item) > 100 {
				t.Errorf("regra excede 100 caracteres: %q", item)
			}
			if item == alvo {
				return true
			}
		}
		return false
	}
	for _, obrig := range []string{"/ws", "/api/*", "/auth/*", "/oauth/*", "/.well-known/*", "/mcp", "/codigo", "/*.json", "/*.bin"} {
		if !contem(routes.Include, obrig) {
			t.Errorf("_routes.json sem regra obrigatória em include: %q", obrig)
		}
	}
	if !contem(routes.Exclude, "/arte/*") {
		t.Error("_routes.json precisa excluir /arte/* para manter pessoa.bin e sprites direto na CDN")
	}

	// 2. _headers mantém paridade de CSP com servidor.go, detach de Cache-Control em /fontes/* e pessoa.bin binário.
	rawHeaders, err := os.ReadFile(filepath.Join(dirCF, "_headers"))
	if err != nil {
		t.Fatalf("ler _headers: %v", err)
	}
	headersTxt := string(rawHeaders)
	for _, trecho := range []string{
		"X-Content-Type-Options: nosniff",
		"Referrer-Policy: no-referrer",
		"X-Frame-Options: DENY",
		"Permissions-Policy: camera=(), microphone=(), geolocation=()",
		"Content-Security-Policy: " + montarCSP("https://valedosecos.com"),
		"! Cache-Control",
		"Cache-Control: public, max-age=604800",
		"/arte/pessoa.bin",
		"Content-Type: application/octet-stream",
	} {
		if !strings.Contains(headersTxt, trecho) {
			t.Errorf("_headers não contém trecho esperado: %q", trecho)
		}
	}

	// 3. Wiki usa caminhos absolutos (seguro se servida com barra final /wiki/).
	dirWeb := filepath.Join("..", "..", "web")
	wikiHTML, err := os.ReadFile(filepath.Join(dirWeb, "wiki.html"))
	if err != nil {
		t.Fatalf("ler wiki.html: %v", err)
	}
	for _, proibido := range []string{`href="icone.svg"`, `href="wiki.css"`, `href="codigo"`, `src="wiki.js"`} {
		if strings.Contains(string(wikiHTML), proibido) {
			t.Errorf("wiki.html ainda contém caminho relativo %s", proibido)
		}
	}
	wikiCSS, err := os.ReadFile(filepath.Join(dirWeb, "wiki.css"))
	if err != nil {
		t.Fatalf("ler wiki.css: %v", err)
	}
	if strings.Contains(string(wikiCSS), "url(fontes/") {
		t.Error("wiki.css ainda contém caminho relativo url(fontes/...)")
	}
	wikiJS, err := os.ReadFile(filepath.Join(dirWeb, "wiki.js"))
	if err != nil {
		t.Fatalf("ler wiki.js: %v", err)
	}
	for _, proibido := range []string{`fetch('wiki.json')`, `fetch('mercado.json')`} {
		if strings.Contains(string(wikiJS), proibido) {
			t.Errorf("wiki.js ainda contém caminho relativo %s", proibido)
		}
	}

	// 4. Páginas legais (/privacy e /terms) usam caminhos absolutos e têm links na página inicial.
	indexHTML, err := os.ReadFile(filepath.Join(dirWeb, "index.html"))
	if err != nil {
		t.Fatalf("ler index.html: %v", err)
	}
	for _, link := range []string{`href="/privacy"`, `href="/terms"`} {
		if !strings.Contains(string(indexHTML), link) {
			t.Errorf("index.html deve apontar para %s", link)
		}
	}
	for _, arq := range []string{"privacy.html", "terms.html"} {
		raw, err := os.ReadFile(filepath.Join(dirWeb, arq))
		if err != nil {
			t.Fatalf("ler %s: %v", arq, err)
		}
		s := string(raw)
		for _, proibido := range []string{`href="icone.svg"`, `href="legal.css"`, `href="privacy"`, `href="terms"`} {
			if strings.Contains(s, proibido) {
				t.Errorf("%s contém caminho relativo %s", arq, proibido)
			}
		}
	}
	legalCSS, err := os.ReadFile(filepath.Join(dirWeb, "legal.css"))
	if err != nil {
		t.Fatalf("ler legal.css: %v", err)
	}
	if strings.Contains(string(legalCSS), "url(fontes/") {
		t.Error("legal.css ainda contém caminho relativo url(fontes/...)")
	}
}
