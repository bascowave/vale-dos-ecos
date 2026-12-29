package transporte

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func TestRegistroLimiteHoraEDiaSeparadoDoLogin(t *testing.T) {
	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: 1_800_000_000_000, Sorte: jogo.CriarSorteio(1)})
	povo := jogo.NewMoradores(mundo, banco, 0)

	var relogio atomic.Int64
	relogio.Store(1_800_000_000_000)

	srv := NewServidor(mundo, banco, povo, Config{
		Host:               "127.0.0.1",
		Porta:              0,
		LimiteContas:       20,
		LimiteCadastroHora: 3,
		LimiteCadastroDia:  5,
		Agora:              func() int64 { return relogio.Load() },
	})
	h := httptest.NewServer(http.HandlerFunc(srv.handler))
	defer func() {
		h.Close()
		srv.Parar()
		_ = banco.Fechar()
	}()

	post := func(rota string, corpo map[string]any) *http.Response {
		t.Helper()
		b, _ := json.Marshal(corpo)
		resp, err := http.Post(h.URL+rota, "application/json", bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}

	// Falha de validação (senha fraca) não consome cota de cadastro.
	resp := post("/api/registrar", map[string]any{"nome": "Fraco1", "senha": "123"})
	_ = resp.Body.Close()
	if resp.StatusCode != 400 {
		t.Fatalf("esperava 400 em senha curta, obteve %d", resp.StatusCode)
	}

	// 3 cadastros válidos no mesmo IP dentro de 1 hora passam.
	for i, nome := range []string{"ContaUm", "ContaDois", "ContaTres"} {
		r := post("/api/registrar", map[string]any{"nome": nome, "senha": "frase boa numero " + string(rune('a'+i))})
		_ = r.Body.Close()
		if r.StatusCode != 200 {
			t.Fatalf("cadastro %s falhou: status %d", nome, r.StatusCode)
		}
	}

	// Nome duplicado (409) ou 4º cadastro na mesma hora -> 4º cadastro barra com 429 + Retry-After.
	r4 := post("/api/registrar", map[string]any{"nome": "ContaQuatro", "senha": "frase boa numero d"})
	_ = r4.Body.Close()
	if r4.StatusCode != 429 || r4.Header.Get("Retry-After") == "" {
		t.Fatalf("4º cadastro na mesma hora deveria retornar 429 com Retry-After, obteve %d (%q)", r4.StatusCode, r4.Header.Get("Retry-After"))
	}

	// Login continua liberado mesmo com o limite horário de cadastros atingido.
	rLogin := post("/api/entrar", map[string]any{"nome": "ContaUm", "senha": "frase boa numero a"})
	_ = rLogin.Body.Close()
	if rLogin.StatusCode != 200 {
		t.Fatalf("login deveria continuar liberado: status %d", rLogin.StatusCode)
	}

	// Avança 61 minutos: libera mais 2 cadastros (total 5/dia), e o 6º no mesmo dia bate 429.
	relogio.Add(61 * 60_000)
	for i, nome := range []string{"ContaQuatro", "ContaCinco"} {
		r := post("/api/registrar", map[string]any{"nome": nome, "senha": "frase boa numero " + string(rune('e'+i))})
		_ = r.Body.Close()
		if r.StatusCode != 200 {
			t.Fatalf("cadastro %s após 1 h falhou: status %d", nome, r.StatusCode)
		}
	}
	r6 := post("/api/registrar", map[string]any{"nome": "ContaSeis", "senha": "frase boa numero g"})
	_ = r6.Body.Close()
	if r6.StatusCode != 429 || r6.Header.Get("Retry-After") == "" {
		t.Fatalf("6º cadastro no mesmo dia deveria retornar 429 com Retry-After, obteve %d", r6.StatusCode)
	}

	// Avança 24 h: renova o limite diário e permite cadastrar novamente.
	relogio.Add(24 * 3_600_000)
	r7 := post("/api/registrar", map[string]any{"nome": "ContaSeis", "senha": "frase boa numero g"})
	_ = r7.Body.Close()
	if r7.StatusCode != 200 {
		t.Fatalf("cadastro no dia seguinte deveria passar, obteve %d", r7.StatusCode)
	}
}

func TestRegistroRespeitaIPDeBordaCloudflare(t *testing.T) {
	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: 1_800_000_000_000, Sorte: jogo.CriarSorteio(2)})
	povo := jogo.NewMoradores(mundo, banco, 0)

	segredo := "segredo-borda-teste-1234567890"
	srv := NewServidor(mundo, banco, povo, Config{
		Host:               "127.0.0.1",
		Porta:              0,
		Proxy:              true,
		ProxySegredo:       segredo,
		LimiteContas:       20,
		LimiteCadastroHora: 1,
		LimiteCadastroDia:  5,
	})
	h := httptest.NewServer(http.HandlerFunc(srv.handler))
	defer func() {
		h.Close()
		srv.Parar()
		_ = banco.Fechar()
	}()

	postComBorda := func(nome, ip, seg string) *http.Response {
		t.Helper()
		b, _ := json.Marshal(map[string]any{"nome": nome, "senha": "frase boa borda " + nome})
		req, err := http.NewRequest(http.MethodPost, h.URL+"/api/registrar", bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		if ip != "" {
			req.Header.Set(HeaderProxyIP, ip)
		}
		if seg != "" {
			req.Header.Set(HeaderProxySegredo, seg)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}

	// Cliente A esgota a cota horária (1/h) no seu próprio IP autenticado pela borda.
	r1 := postComBorda("BordaUm", "203.0.113.10", segredo)
	_ = r1.Body.Close()
	if r1.StatusCode != 200 {
		t.Fatalf("primeiro cadastro do IP A falhou: status %d", r1.StatusCode)
	}
	r2 := postComBorda("BordaDois", "203.0.113.10", segredo)
	_ = r2.Body.Close()
	if r2.StatusCode != 429 {
		t.Fatalf("segundo cadastro do IP A deveria retornar 429, obteve %d", r2.StatusCode)
	}

	// Cliente B atrás do mesmo Worker Cloudflare tem cota própria pelo IP autenticado.
	r3 := postComBorda("BordaTres", "203.0.113.20", segredo)
	_ = r3.Body.Close()
	if r3.StatusCode != 200 {
		t.Fatalf("primeiro cadastro do IP B deveria passar com ProxySegredo válido, obteve %d", r3.StatusCode)
	}
}

func TestMCPMasmorrasObservarEConferirPlano(t *testing.T) {
	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{
		Agora:     1_800_000_000_000,
		Sorte:     jogo.CriarSorteio(5),
		Masmorras: true,
		Folego:    true,
	})
	povo := jogo.NewMoradores(mundo, banco, 0)
	srv := NewServidor(mundo, banco, povo, Config{Host: "127.0.0.1", Porta: 0})
	h := httptest.NewServer(http.HandlerFunc(srv.handler))
	defer func() {
		h.Close()
		srv.Parar()
		_ = banco.Fechar()
	}()

	conta, ok, err := banco.CriarConta("Masmorreiro", "frase boa masmorra mcp")
	if err != nil || !ok {
		t.Fatalf("CriarConta: %d %v %v", conta, ok, err)
	}
	chave, err := banco.GerarChave(conta)
	if err != nil {
		t.Fatal(err)
	}

	// 1. tools/list expõe ação masmorra, dificuldade/time e sem_folego mínimo 5%.
	lista := jsonDe(mcpCall(t, h, chave, "tools/list", nil))
	if !strings.Contains(lista, `"masmorra"`) || !strings.Contains(lista, `"dificuldade"`) || !strings.Contains(lista, "5%, após 10 h") {
		t.Fatalf("tools/list faltando masmorra ou fôlego 5%%: %s", lista)
	}

	// 2. guia(tema: "planos") explica o passo masmorra.
	guia := jsonDe(mcpCall(t, h, chave, "tools/call", map[string]any{"name": "guia", "arguments": map[string]any{"tema": "planos"}}))
	if !strings.Contains(guia, "masmorra{alvo,dificuldade?,time?}") {
		t.Fatalf("guia(planos) deveria incluir masmorra: %s", guia)
	}

	// 3. observar traz masmorras (entradas, prêmios restantes) sem telégrafos.
	obs := jsonDe(mcpCall(t, h, chave, "tools/call", map[string]any{"name": "observar", "arguments": map[string]any{}}))
	if !strings.Contains(obs, `"premios_restantes":2`) || !strings.Contains(obs, `"covil_raizes"`) {
		t.Fatalf("observar faltando dados de masmorras: %s", obs)
	}

	// 4. conferir_plano bloqueia combate < 16 e libera com combate >= 16.
	confBaixo := jsonDe(mcpCall(t, h, chave, "tools/call", map[string]any{
		"name": "conferir_plano",
		"arguments": map[string]any{
			"passos": []any{map[string]any{"acao": "masmorra", "alvo": "covil_raizes", "dificuldade": "normal", "time": 3}},
		},
	}))
	if !strings.Contains(confBaixo, `"pode_comecar":false`) {
		t.Fatalf("combate 1 deveria ser recusado em conferir_plano para covil_raizes: %s", confBaixo)
	}

	mundo.Travar()
	p := mundo.Entrar(conta)
	p.D.XP[jogo.PericiaCombate] = jogo.XpDoNivel(20)
	mundo.Destravar()

	confOk := jsonDe(mcpCall(t, h, chave, "tools/call", map[string]any{
		"name": "conferir_plano",
		"arguments": map[string]any{
			"passos": []any{map[string]any{"acao": "masmorra", "alvo": "covil_raizes", "dificuldade": "normal", "time": 3}},
		},
	}))
	if !strings.Contains(confOk, `"pode_comecar":true`) {
		t.Fatalf("combate 20 deveria passar em conferir_plano para covil_raizes: %s", confOk)
	}
}
