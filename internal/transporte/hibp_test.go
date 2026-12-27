package transporte

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func sha1Partes(senha string) (string, string) {
	sum := sha1.Sum([]byte(senha))
	h := strings.ToUpper(hex.EncodeToString(sum[:]))
	return h[:5], h[5:]
}

func TestClienteHIBPPrefixoPaddingCacheLRUTTL(t *testing.T) {
	vazada := "VazadaCaseSensitiva!2026"
	vazadaOutroCase := "vazadacasesensitiva!2026"
	padZero := "PreenchimentoZero!2026"
	limpa := "SenhaLimpaUnica#987654"

	pVaz, sVaz := sha1Partes(vazada)
	pOutro, _ := sha1Partes(vazadaOutroCase)
	pZero, sZero := sha1Partes(padZero)
	pLimpa, _ := sha1Partes(limpa)

	if pVaz == pOutro {
		t.Fatal("esperava prefixos diferentes para testar sensibilidade de caixa")
	}

	var mu sync.Mutex
	chamadas := map[string]int{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Add-Padding") != "true" {
			t.Errorf("esperava Add-Padding: true, veio %q", r.Header.Get("Add-Padding"))
		}
		prefixo := strings.TrimPrefix(r.URL.Path, "/range/")
		if len(prefixo) != 5 {
			t.Errorf("prefixo inválido: %q", prefixo)
		}
		mu.Lock()
		chamadas[prefixo]++
		mu.Unlock()

		w.WriteHeader(http.StatusOK)
		switch prefixo {
		case pVaz:
			fmt.Fprintf(w, "00000000000000000000000000000000000:0\r\n%s:42\r\nLINHA_INVALIDA\r\n", sVaz)
		case pZero:
			fmt.Fprintf(w, "%s:0\r\n", sZero)
		default:
			fmt.Fprint(w, "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA:1\r\n")
		}
	}))
	defer srv.Close()

	relogio := time.Date(2026, 12, 27, 18, 0, 0, 0, time.UTC)
	var relMu sync.Mutex
	cli := NewClienteHIBP(OpcoesHIBP{
		BaseURL:     srv.URL + "/range/",
		Timeout:     time.Second,
		TTL:         5 * time.Minute,
		MaxEntradas: 2,
		Agora: func() time.Time {
			relMu.Lock()
			defer relMu.Unlock()
			return relogio
		},
	})

	ctx := context.Background()
	if !cli.Vazada(ctx, vazada) {
		t.Fatal("senha vazada deveria retornar true")
	}
	// Cache hit: segunda chamada ao mesmo prefixo não faz nova requisição HTTP.
	if !cli.Vazada(ctx, vazada) {
		t.Fatal("cache hit deveria continuar retornando true")
	}
	if cli.Vazada(ctx, vazadaOutroCase) {
		t.Fatal("senha com caixa diferente não estava vazada no mock")
	}
	// Linha com :0 (Add-Padding) não deve contar como vazada.
	if cli.Vazada(ctx, padZero) {
		t.Fatal("sufixo com contagem 0 (padding) não deveria contar como vazada")
	}
	// Nesse ponto MaxEntradas=2 contém [pZero, pOutro] (pVaz foi evictado pelo LRU).
	// Tocar pOutro promove pOutro; consultar pLimpa evicta pZero.
	_ = cli.Vazada(ctx, vazadaOutroCase)
	if cli.Vazada(ctx, limpa) {
		t.Fatal("senha limpa deveria retornar false")
	}
	// Reconsultar pVaz (que foi evictado) precisa gerar uma 2ª chamada HTTP.
	if !cli.Vazada(ctx, vazada) {
		t.Fatal("reconsulta de pVaz após evicção LRU deveria retornar true")
	}

	mu.Lock()
	cVaz := chamadas[pVaz]
	cOutro := chamadas[pOutro]
	cZero := chamadas[pZero]
	cLimpa := chamadas[pLimpa]
	mu.Unlock()
	if cVaz != 2 || cOutro != 1 || cZero != 1 || cLimpa != 1 {
		t.Fatalf("contagem de chamadas inesperada: vaz=%d outro=%d zero=%d limpa=%d", cVaz, cOutro, cZero, cLimpa)
	}

	// Expiração de TTL deve forçar nova consulta para pVaz.
	relMu.Lock()
	relogio = relogio.Add(6 * time.Minute)
	relMu.Unlock()
	if !cli.Vazada(ctx, vazada) {
		t.Fatal("após TTL expirar deveria recarregar pVaz")
	}
	mu.Lock()
	cVazDepois := chamadas[pVaz]
	mu.Unlock()
	if cVazDepois != 3 {
		t.Fatalf("esperava 3 chamadas para pVaz após expiração de TTL, veio %d", cVazDepois)
	}
}

func TestClienteHIBPFailOpenTimeoutEErro(t *testing.T) {
	vazada := "SenhaQueVazou#777"
	pVaz, sVaz := sha1Partes(vazada)

	var modo atomic.Int32 // 0 = lento (timeout), 1 = erro 500, 2 = 200 OK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch modo.Load() {
		case 0:
			select {
			case <-r.Context().Done():
			case <-time.After(2 * time.Second):
			}
			return
		case 1:
			w.WriteHeader(http.StatusInternalServerError)
			return
		default:
			if strings.TrimPrefix(r.URL.Path, "/range/") == pVaz {
				fmt.Fprintf(w, "%s:15\r\n", sVaz)
			}
		}
	}))
	defer srv.Close()

	cli := NewClienteHIBP(OpcoesHIBP{
		BaseURL: srv.URL + "/range/",
		Timeout: 80 * time.Millisecond,
	})

	// Timeout -> fail-open rápido e sem cachear a falha.
	t0 := time.Now()
	if cli.Vazada(context.Background(), vazada) {
		t.Fatal("timeout deveria falhar aberto retornando false")
	}
	if time.Since(t0) > time.Second {
		t.Fatalf("timeout demorou demais: %v", time.Since(t0))
	}

	// HTTP 500 -> fail-open e sem cachear a falha.
	modo.Store(1)
	if cli.Vazada(context.Background(), vazada) {
		t.Fatal("HTTP 500 deveria falhar aberto retornando false")
	}

	// Recuperou -> consulta de novo e detecta vazamento.
	modo.Store(2)
	if !cli.Vazada(context.Background(), vazada) {
		t.Fatal("após recuperação do serviço, senha vazada deveria retornar true")
	}
}

func TestClienteHIBPConcorrente(t *testing.T) {
	vazada := "ConcorrenteVazada!88"
	pVaz, sVaz := sha1Partes(vazada)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.TrimPrefix(r.URL.Path, "/range/") == pVaz {
			fmt.Fprintf(w, "%s:9\r\n", sVaz)
			return
		}
		fmt.Fprint(w, "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB:3\r\n")
	}))
	defer srv.Close()

	cli := NewClienteHIBP(OpcoesHIBP{
		BaseURL:     srv.URL + "/range/",
		Timeout:     time.Second,
		MaxEntradas: 4,
	})

	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			if idx%2 == 0 {
				if !cli.Vazada(context.Background(), vazada) {
					t.Errorf("goroutine %d: esperava true", idx)
				}
			} else {
				s := fmt.Sprintf("SenhaLimpaConcorrente-%d", idx)
				if cli.Vazada(context.Background(), s) {
					t.Errorf("goroutine %d: esperava false para %s", idx, s)
				}
			}
		}(i)
	}
	wg.Wait()
}

func TestServidorHIBPCadastroTrocaSenhaEFailOpen(t *testing.T) {
	senhaVazada := "frase-forte-mas-vazada-2026"
	senhaLimpa := "frase-nova-muito-boa-99"
	senhaOutra := "outra-frase-limpa-2026"

	pVaz, sVaz := sha1Partes(senhaVazada)
	var derrubar atomic.Bool
	hibpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if derrubar.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		if strings.TrimPrefix(r.URL.Path, "/range/") == pVaz {
			fmt.Fprintf(w, "%s:120\r\n", sVaz)
			return
		}
		fmt.Fprint(w, "CCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCC:0\r\n")
	}))
	defer hibpSrv.Close()

	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: time.Now().UnixMilli()})
	srv := NewServidor(mundo, banco, jogo.NewMoradores(mundo, banco, 0), Config{
		Host:            "127.0.0.1",
		Porta:           0,
		CodigoFonte:     "https://example.com/vale",
		LimiteContas:    30,
		VerificadorHIBP: NewClienteHIBP(OpcoesHIBP{BaseURL: hibpSrv.URL + "/range/", Timeout: time.Second}),
	})
	h := httptest.NewServer(http.HandlerFunc(srv.handler))
	t.Cleanup(func() {
		h.Close()
		srv.Parar()
		_ = banco.Fechar()
	})
	st := &servidorTeste{t: t, srv: srv, http: h}

	// 1) Cadastro com senha vazada é bloqueado com 400 e não cria conta.
	resp, m := st.jsonReq("POST", "/api/registrar", map[string]any{
		"nome": "HibpUser", "senha": senhaVazada,
	}, "")
	if resp.StatusCode != 400 || !strings.Contains(fmt.Sprint(m["erro"]), "vazamentos") {
		t.Fatalf("cadastro vazada: status=%d body=%v", resp.StatusCode, m)
	}
	if _, existe := banco.ContaPorNome("HibpUser"); existe {
		t.Fatal("conta não deveria ter sido criada com senha vazada")
	}

	// 2) Cadastro com senha limpa passa.
	resp, m = st.jsonReq("POST", "/api/registrar", map[string]any{
		"nome": "HibpUser", "senha": senhaLimpa,
	}, "")
	if resp.StatusCode != 200 || m["token"] == nil {
		t.Fatalf("cadastro limpo: status=%d body=%v", resp.StatusCode, m)
	}
	tok := m["token"].(string)

	// 3) Troca de senha para senha vazada é bloqueada com 400 sem derrubar a sessão.
	resp, m = st.jsonReq("POST", "/api/conta/senha", map[string]any{
		"senhaAtual": senhaLimpa, "novaSenha": senhaVazada,
	}, tok)
	if resp.StatusCode != 400 || !strings.Contains(fmt.Sprint(m["erro"]), "vazamentos") {
		t.Fatalf("troca vazada: status=%d body=%v", resp.StatusCode, m)
	}
	if _, ok := banco.ContaDaSessaoRapida(tok); !ok {
		t.Fatal("sessão não deveria cair quando nova senha é recusada pelo HIBP")
	}

	// 4) HIBP roda ANTES de NaVez: mesmo com NaVez lotada, senha vazada devolve 400 (não 503).
	soltar := make(chan struct{})
	lotou := make(chan struct{}, 1)
	var wg sync.WaitGroup
	for i := 0; i < jogo.ArgonConcorrencia()+44; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, nerr := jogo.NaVez(func() (struct{}, error) {
				<-soltar
				return struct{}{}, nil
			})
			if errors.Is(nerr, jogo.ErrOcupado) {
				select {
				case lotou <- struct{}{}:
				default:
				}
			}
		}()
	}
	<-lotou
	respReg, _ := st.jsonReq("POST", "/api/registrar", map[string]any{"nome": "OutroHibp", "senha": senhaVazada}, "")
	respTroca, _ := st.jsonReq("POST", "/api/conta/senha", map[string]any{"senhaAtual": senhaLimpa, "novaSenha": senhaVazada}, tok)
	close(soltar)
	wg.Wait()
	if respReg.StatusCode != 400 || respTroca.StatusCode != 400 {
		t.Fatalf("HIBP deveria rodar antes de NaVez: registrar=%d trocar=%d (esperado 400)", respReg.StatusCode, respTroca.StatusCode)
	}

	// 5) Troca de senha para senha limpa funciona.
	resp, m = st.jsonReq("POST", "/api/conta/senha", map[string]any{
		"senhaAtual": senhaLimpa, "novaSenha": senhaOutra,
	}, tok)
	if resp.StatusCode != 200 || m["ok"] != true {
		t.Fatalf("troca limpa: status=%d body=%v", resp.StatusCode, m)
	}

	// 6) Login nunca é bloqueado pelo HIBP (contas já existentes continuam entrando).
	if _, _, err := banco.CriarConta("ContaAntiga", senhaVazada); err != nil {
		t.Fatal(err)
	}
	resp, m = st.jsonReq("POST", "/api/entrar", map[string]any{"nome": "ContaAntiga", "senha": senhaVazada}, "")
	if resp.StatusCode != 200 {
		t.Fatalf("login de conta legada com senha vazada não deveria ser bloqueado: %d %v", resp.StatusCode, m)
	}

	// 7) Fail-open com serviço fora do ar: lista local (SenhaRuim) continua bloqueando senhas óbvias,
	// mas senha forte passa normalmente.
	derrubar.Store(true)
	resp, _ = st.jsonReq("POST", "/api/registrar", map[string]any{"nome": "LocalCheck", "senha": "password123"}, "")
	if resp.StatusCode != 400 {
		t.Fatalf("SenhaRuim deveria continuar bloqueando quando HIBP falha: %d", resp.StatusCode)
	}
	resp, m = st.jsonReq("POST", "/api/registrar", map[string]any{"nome": "FailOpenOk", "senha": "frase-nova-fail-open-77"}, "")
	if resp.StatusCode != 200 {
		t.Fatalf("fail-open deveria permitir cadastro forte: %d %v", resp.StatusCode, m)
	}
}
