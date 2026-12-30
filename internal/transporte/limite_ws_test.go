package transporte

import (
	"net/http"
	"testing"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

// Recusa por lotação não gasta a cota de aberturas do IP; as aberturas aceitas continuam limitadas.
func TestWSLotadoNaoGastaCotaDeAberturas(t *testing.T) {
	st := novoServidorTeste2Fases(t, &jogo.OpcoesMundo{})
	st.srv.cfg.Proxy = true
	const ip = "198.51.100.7"
	abrir := func() int {
		req, err := http.NewRequest("GET", st.http.URL+"/ws", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-Forwarded-For", ip)
		req.Header.Set("X-Forwarded-Proto", "https")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	ocupar := func(n int) {
		st.srv.rede.mu.Lock()
		st.srv.rede.connsPorIP[ip] = n
		st.srv.rede.mu.Unlock()
	}

	ocupar(maxConexoesPorIP)
	for i := 0; i < limiteWSHandshake+10; i++ {
		if c := abrir(); c != http.StatusServiceUnavailable {
			t.Fatalf("lotado, tentativa %d: %d, esperado 503", i, c)
		}
	}
	// Com vaga, chega ao Upgrade, que responde 400 por ser um GET comum: passou pelos dois limites.
	ocupar(0)
	for i := 0; i < limiteWSHandshake; i++ {
		if c := abrir(); c != http.StatusBadRequest {
			t.Fatalf("com vaga, abertura %d: %d, esperado 400 do Upgrade", i, c)
		}
	}
	if c := abrir(); c != http.StatusTooManyRequests {
		t.Fatalf("acima da cota: %d, esperado 429", c)
	}
}
