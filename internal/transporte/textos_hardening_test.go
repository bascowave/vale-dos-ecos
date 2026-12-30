package transporte

import (
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	"github.com/bascowave/vale-dos-ecos/web"
)

// A política de privacidade lista todos os escopos OAuth, e o guia de implantação
// não promete X-Forwarded-For quando há PROXY_SEGREDO.
func TestTextosDeEscoposEProxy(t *testing.T) {
	privacidade, err := web.FS.ReadFile("privacy.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, escopo := range ordemEscoposOAuth {
		if !strings.Contains(string(privacidade), "<code>"+escopo+"</code>") {
			t.Errorf("privacy.html não cita o escopo %s", escopo)
		}
	}
	guia, err := os.ReadFile("../../docs/IMPLANTACAO-CLOUDFLARE-PAGES.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(guia), "o `X-Forwarded-For` é ignorado") {
		t.Error("o guia não diz que o X-Forwarded-For é ignorado com PROXY_SEGREDO")
	}
}

// Quem erra um código de reserva não pode ser mandado conferir o aplicativo.
func TestErroDeCodigoMFAServeParaReserva(t *testing.T) {
	w := httptest.NewRecorder()
	(&Servidor{}).responderErroMFA(w, jogo.ErrMFACodigoInvalido)
	if corpo := w.Body.String(); strings.Contains(corpo, "aplicativo") {
		t.Errorf("mensagem cita o aplicativo: %s", corpo)
	}
}
