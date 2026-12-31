package transporte

import (
	"strings"
	"testing"

	"github.com/bascowave/vale-dos-ecos/web"
)

// Redefinir a senha desliga a chave do agente e os aplicativos conectados:
// a tela (antes e depois de salvar) e o e-mail precisam dizer isso.
func TestRecuperacaoAvisaQueAgentesSaoDesligados(t *testing.T) {
	js, err := web.FS.ReadFile("recuperar.js")
	if err != nil {
		t.Fatal(err)
	}
	tela := string(js)
	if strings.Contains(tela, "continuam funcionando") {
		t.Fatal("recuperar.js ainda diz que os agentes continuam funcionando")
	}
	msg := MontarEmailRecuperacao("Clara", "clara@exemplo.test", "https://exemplo.test/x")
	for nome, texto := range map[string]string{"tela": tela, "e-mail texto": msg.Texto, "e-mail html": msg.HTML} {
		for _, trecho := range []string{"a chave do agente e os aplicativos conectados", "conectar o agente de novo"} {
			if !strings.Contains(texto, trecho) {
				t.Errorf("%s: falta %q", nome, trecho)
			}
		}
	}
	if n := strings.Count(tela, "a chave do agente e os aplicativos conectados"); n != 2 {
		t.Errorf("tela: o aviso deve aparecer antes e depois de salvar, apareceu %d vez(es)", n)
	}
}
