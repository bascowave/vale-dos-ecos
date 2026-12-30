package transporte

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	"github.com/gorilla/websocket"
)

func TestCookiesOrigemESeguranca(t *testing.T) {
	c := NewCookies(3737, false)
	tok := jogo.NovoToken("", 32)
	if len(tok) != 43 {
		t.Fatalf("token len = %d, esperado 43", len(tok))
	}

	reqLocal := httptest.NewRequest("GET", "http://localhost:3737/", nil)
	reqLocal.Host = "localhost:3737"
	sc := c.Escrever(reqLocal, tok, 60)
	if !strings.HasPrefix(sc, "vale_3737="+tok) || strings.Contains(sc, "Secure") || !strings.Contains(sc, "HttpOnly") {
		t.Fatalf("cookie local inesperado: %s", sc)
	}
	reqLocal.Header.Set("Cookie", "vale_3737="+tok)
	if got := c.Ler(reqLocal); got != tok {
		t.Fatalf("Ler local = %q, esperado %q", got, tok)
	}
	// Duplicado deve ser recusado.
	reqDup := httptest.NewRequest("GET", "http://localhost:3737/", nil)
	reqDup.Host = "localhost:3737"
	reqDup.Header.Add("Cookie", "vale_3737="+tok)
	reqDup.Header.Add("Cookie", "vale_3737="+tok)
	if got := c.Ler(reqDup); got != "" {
		t.Fatalf("cookie duplicado deveria ser recusado: %q", got)
	}

	// Token fora do formato de 43 caracteres deve ser recusado.
	reqCurto := httptest.NewRequest("GET", "http://localhost:3737/", nil)
	reqCurto.Host = "localhost:3737"
	reqCurto.Header.Set("Cookie", "vale_3737=curto")
	if got := c.Ler(reqCurto); got != "" {
		t.Fatalf("token curto deveria ser recusado: %q", got)
	}

	// Produção exige __Host-vale com Secure.
	reqProd := httptest.NewRequest("GET", "https://vale.exemplo.com/", nil)
	reqProd.Host = "vale.exemplo.com"
	scProd := c.Escrever(reqProd, tok, 60)
	if !strings.HasPrefix(scProd, "__Host-vale="+tok) || !strings.Contains(scProd, "; Secure") {
		t.Fatalf("cookie prod inesperado: %s", scProd)
	}

	// HTTP_NA_REDE=1 volta para vale_<porta> sem Secure.
	cRede := NewCookies(3737, true)
	if scR := cRede.Escrever(reqProd, tok, 60); !strings.HasPrefix(scR, "vale_3737=") || strings.Contains(scR, "Secure") {
		t.Fatalf("cookie rede teste inesperado: %s", scR)
	}

	// Origem: propria, nenhuma, sem_https, outra.
	reqSem := httptest.NewRequest("POST", "https://vale.exemplo.com/api/entrar", nil)
	reqSem.Host = "vale.exemplo.com"
	if got := c.Origem(reqSem, "https://vale.exemplo.com"); got != "nenhuma" {
		t.Fatalf("Origem sem header = %q", got)
	}
	reqFetch := httptest.NewRequest("POST", "https://vale.exemplo.com/api/entrar", nil)
	reqFetch.Host = "vale.exemplo.com"
	reqFetch.Header.Set("Sec-Fetch-Site", "cross-site")
	if got := c.Origem(reqFetch, "https://vale.exemplo.com"); got != "outra" {
		t.Fatalf("Origem cross-site = %q", got)
	}
	reqHTTP := httptest.NewRequest("POST", "http://vale.exemplo.com/api/entrar", nil)
	reqHTTP.Host = "vale.exemplo.com"
	reqHTTP.Header.Set("Origin", "http://vale.exemplo.com")
	if got := c.Origem(reqHTTP, ""); got != "sem_https" {
		t.Fatalf("Origem http prod = %q", got)
	}
	reqOK := httptest.NewRequest("POST", "https://vale.exemplo.com/api/entrar", nil)
	reqOK.Host = "vale.exemplo.com"
	reqOK.Header.Set("Origin", "https://vale.exemplo.com")
	if got := c.Origem(reqOK, "https://vale.exemplo.com"); got != "propria" {
		t.Fatalf("Origem https prod = %q", got)
	}
}

func TestRedeDoIPESenhaRuim(t *testing.T) {
	casos := map[string]string{
		"1.2.3.4":                   "1.2.3.4",
		"::ffff:192.0.2.1":          "192.0.2.1",
		"2001:0db8:0000:0001::9999": "2001:db8:0:1::/64",
		"2001:db8:0:1::1":           "2001:db8:0:1::/64",
	}
	for in, want := range casos {
		if got := RedeDoIP(in); got != want {
			t.Errorf("RedeDoIP(%q) = %q, esperado %q", in, got, want)
		}
	}
	if SenhaRuim("1234567", "Ana") == "" {
		t.Error("senha curta deveria ser recusada")
	}
	if SenhaRuim("password123", "Ana") == "" {
		t.Error("senha comum deveria ser recusada")
	}
	if SenhaRuim("aaaaaaa", "Ana") == "" || SenhaRuim("aaaaaaaaaa", "Ana") == "" {
		t.Error("senha com poucos caracteres únicos deveria ser recusada")
	}
	if SenhaRuim("ana1234", "Ana") == "" || SenhaRuim("Ana2026!", "Ana") == "" {
		t.Error("senha baseada no nome deveria ser recusada")
	}
	if SenhaRuim("rio azul calma cedo", "Ana") != "" {
		t.Error("frase forte deveria ser aceita")
	}
}

func TestAcessoCookieSessaoMultiAbaLimiteEPayload(t *testing.T) {
	st := novoServidorTeste(t)
	org := st.http.URL

	// Registrar com cookie: true exige Origin própria e devolve Set-Cookie HttpOnly sem token no corpo.
	resp, b := st.req("POST", "/api/registrar", map[string]any{
		"nome": "CookieUser", "senha": "frase boa de teste", "cookie": true,
	}, map[string]string{"Origin": org})
	if resp.StatusCode != 200 {
		t.Fatalf("registrar cookie: %d %s", resp.StatusCode, b)
	}
	setCookie := resp.Header.Get("Set-Cookie")
	if !strings.Contains(setCookie, "HttpOnly") || !strings.Contains(setCookie, "SameSite=Strict") {
		t.Fatalf("Set-Cookie inválido: %q", setCookie)
	}
	var regBody map[string]any
	_ = json.Unmarshal(b, &regBody)
	if regBody["token"] != nil {
		t.Fatalf("não deveria expor token quando cookie: true: %v", regBody)
	}
	cookieKV := strings.SplitN(setCookie, ";", 2)[0]

	// Duas abas WS com o mesmo cookie recebem sessao_invalida quando /api/sair é chamado.
	u, _ := url.Parse(st.http.URL)
	u.Scheme = "ws"
	u.Path = "/ws"
	dialAba := func() *websocket.Conn {
		c, _, err := websocket.DefaultDialer.Dial(u.String(), http.Header{
			"Origin": []string{org},
			"Cookie": []string{cookieKV},
		})
		if err != nil {
			t.Fatalf("dial aba: %v", err)
		}
		t.Cleanup(func() { c.Close() })
		// Lê boas-vindas e entra usando o cookie (sem enviar token).
		_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
		_, _, err = c.ReadMessage()
		if err != nil {
			t.Fatal(err)
		}
		if err := c.WriteJSON(map[string]any{"t": "entrar"}); err != nil {
			t.Fatal(err)
		}
		fim := time.Now().Add(3 * time.Second)
		for time.Now().Before(fim) {
			_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
			_, msg, err := c.ReadMessage()
			if err != nil {
				t.Fatalf("esperando entrou: %v", err)
			}
			var m map[string]any
			_ = json.Unmarshal(msg, &m)
			if m["t"] == "entrou" {
				return c
			}
		}
		t.Fatal("aba não recebeu entrou")
		return nil
	}
	aba1 := dialAba()
	aba2 := dialAba()

	resp, _ = st.req("POST", "/api/sair", map[string]any{}, map[string]string{
		"Origin": org, "Cookie": cookieKV,
	})
	if resp.StatusCode != 200 {
		t.Fatalf("sair: %d", resp.StatusCode)
	}
	for idx, aba := range []*websocket.Conn{aba1, aba2} {
		achou := false
		fim := time.Now().Add(3 * time.Second)
		for time.Now().Before(fim) {
			_ = aba.SetReadDeadline(time.Now().Add(2 * time.Second))
			_, msg, err := aba.ReadMessage()
			if err != nil {
				break
			}
			var m map[string]any
			_ = json.Unmarshal(msg, &m)
			if m["t"] == "sessao_invalida" {
				achou = true
				break
			}
		}
		if !achou {
			t.Fatalf("aba %d não recebeu sessao_invalida", idx+1)
		}
	}

	// /api/sessao troca Bearer por cookie e invalida o Bearer antigo.
	resp, m := st.jsonReq("POST", "/api/entrar", map[string]any{"nome": "CookieUser", "senha": "frase boa de teste"}, "")
	if resp.StatusCode != 200 {
		t.Fatalf("entrar bearer: %d %v", resp.StatusCode, m)
	}
	bearer := m["token"].(string)
	resp, _ = st.req("POST", "/api/sessao", map[string]any{}, map[string]string{
		"Origin": org, "Authorization": "Bearer " + bearer,
	})
	if resp.StatusCode != 200 || !strings.Contains(resp.Header.Get("Set-Cookie"), "HttpOnly") {
		t.Fatalf("/api/sessao falhou: %d %v", resp.StatusCode, resp.Header)
	}
	resp, _ = st.jsonReq("POST", "/api/chave", map[string]any{}, bearer)
	if resp.StatusCode != 401 {
		t.Fatalf("bearer antigo deveria estar inválido: %d", resp.StatusCode)
	}

	// Payload acima de 4096 bytes -> 413.
	grande := map[string]any{"nome": "CookieUser", "senha": strings.Repeat("a", 5000)}
	resp, _ = st.req("POST", "/api/entrar", grande, nil)
	if resp.StatusCode != 413 {
		t.Fatalf("payload grande: %d, esperado 413", resp.StatusCode)
	}

	// HTTP em host não-local sem HTTPS é recusado.
	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer banco.Fechar()
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: time.Now().UnixMilli()})
	srvProd := NewServidor(mundo, banco, jogo.NewMoradores(mundo, banco, 0), Config{Host: "0.0.0.0", Porta: 0})
	defer srvProd.Parar()
	req := httptest.NewRequest("POST", "http://vale.exemplo.com/api/entrar", strings.NewReader(`{"nome":"a","senha":"b"}`))
	req.Host = "vale.exemplo.com"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://vale.exemplo.com")
	rr := httptest.NewRecorder()
	srvProd.handler(rr, req)
	if rr.Code != 403 {
		t.Fatalf("http prod deveria dar 403: %d %s", rr.Code, rr.Body.String())
	}

	// IP conhecido fura trava por nome (travado/acertou).
	srvProd.acertou("ana", "ana|1.2.3.4")
	for i := 0; i < limiteNome+5; i++ {
		if srvProd.travado("ana", "ana|1.2.3.4") {
			t.Fatal("IP conhecido não deveria ser travado")
		}
	}
	travou := false
	for i := 0; i < limiteNome+5; i++ {
		if srvProd.travado("ana", "ana|9.9.9.9") {
			travou = true
			break
		}
	}
	if !travou {
		t.Fatal("IP desconhecido deveria travar após limiteNome tentativas")
	}
}

func TestIPDeBorda(t *testing.T) {
	const segredo = "segredo-borda-cloudflare-123456"

	novoReq := func() *http.Request {
		r := httptest.NewRequest("POST", "https://origem.valedosecos.com/api/entrar", nil)
		r.RemoteAddr = "10.0.0.5:43210"
		r.Header.Set("X-Forwarded-For", "198.51.100.1, 172.70.10.2")
		return r
	}

	// Sem segredo configurado no servidor, ignora X-Vale-Client-IP mesmo se enviado.
	r := novoReq()
	r.Header.Set(HeaderProxyIP, "203.0.113.7")
	r.Header.Set(HeaderProxySegredo, segredo)
	if got := IPDeBorda(r, true, ""); got != "172.70.10.2" {
		t.Fatalf("sem segredo configurado: got=%q, esperado 172.70.10.2", got)
	}

	// Segredo válido + IPv4 válido -> usa X-Vale-Client-IP acima do XFF da borda.
	if got := IPDeBorda(r, true, segredo); got != "203.0.113.7" {
		t.Fatalf("com segredo válido IPv4: got=%q, esperado 203.0.113.7", got)
	}

	// Segredo válido + IPv6 -> reduz para /64.
	r6 := novoReq()
	r6.Header.Set(HeaderProxyIP, "2001:0db8:0000:0001::abcd")
	r6.Header.Set(HeaderProxySegredo, segredo)
	if got := IPDeBorda(r6, true, segredo); got != "2001:db8:0:1::/64" {
		t.Fatalf("com segredo válido IPv6: got=%q, esperado 2001:db8:0:1::/64", got)
	}

	// Segredo válido + IPv4 mapeado em IPv6 -> normaliza para IPv4.
	rMap := novoReq()
	rMap.Header.Set(HeaderProxyIP, "::ffff:203.0.113.8")
	rMap.Header.Set(HeaderProxySegredo, segredo)
	if got := IPDeBorda(rMap, true, segredo); got != "203.0.113.8" {
		t.Fatalf("com segredo válido ::ffff: got=%q, esperado 203.0.113.8", got)
	}

	// Segredo errado -> em modo estrito de borda (segredo != ""), ignora X-Forwarded-For e cai em RemoteAddr.
	rErrado := novoReq()
	rErrado.Header.Set(HeaderProxyIP, "203.0.113.7")
	rErrado.Header.Set(HeaderProxySegredo, "segredo-errado")
	if got := IPDeBorda(rErrado, true, segredo); got != "10.0.0.5" {
		t.Fatalf("segredo errado PROXY=1 (modo estrito): got=%q, esperado 10.0.0.5", got)
	}
	if got := IPDeBorda(rErrado, false, segredo); got != "10.0.0.5" {
		t.Fatalf("segredo errado PROXY=0: got=%q, esperado 10.0.0.5", got)
	}

	// Cabeçalhos duplicados (header smuggling) são recusados (cai em RemoteAddr, não XFF).
	rDup := novoReq()
	rDup.Header.Add(HeaderProxyIP, "203.0.113.7")
	rDup.Header.Add(HeaderProxyIP, "203.0.113.8")
	rDup.Header.Set(HeaderProxySegredo, segredo)
	if got := IPDeBorda(rDup, true, segredo); got != "10.0.0.5" {
		t.Fatalf("IP duplicado deveria cair em RemoteAddr: got=%q", got)
	}
	rDupSeg := novoReq()
	rDupSeg.Header.Set(HeaderProxyIP, "203.0.113.7")
	rDupSeg.Header.Add(HeaderProxySegredo, segredo)
	rDupSeg.Header.Add(HeaderProxySegredo, "outro")
	if got := IPDeBorda(rDupSeg, true, segredo); got != "10.0.0.5" {
		t.Fatalf("segredo duplicado deveria cair em RemoteAddr: got=%q", got)
	}

	// IP inválido em X-Vale-Client-IP -> cai em RemoteAddr (não XFF).
	for _, ipInvalido := range []string{"", "nao-e-ip", "1.2.3.4, 5.6.7.8", "1.2.3.4:8080"} {
		rInv := novoReq()
		rInv.Header.Set(HeaderProxyIP, ipInvalido)
		rInv.Header.Set(HeaderProxySegredo, segredo)
		if got := IPDeBorda(rInv, true, segredo); got != "10.0.0.5" {
			t.Fatalf("IP inválido %q deveria cair em RemoteAddr: got=%q", ipInvalido, got)
		}
	}

	// Multi-header X-Forwarded-For sem segredo: lê o último cabeçalho válido (nunca o primeiro forjado) e recusa não-IP.
	rMulti := httptest.NewRequest("POST", "https://origem.valedosecos.com/api/entrar", nil)
	rMulti.RemoteAddr = "10.0.0.5:43210"
	rMulti.Header.Add("X-Forwarded-For", "198.51.100.99")
	rMulti.Header.Add("X-Forwarded-For", "203.0.113.7")
	if got := IPDeBorda(rMulti, true, ""); got != "203.0.113.7" {
		t.Fatalf("multi-header XFF: got=%q, esperado 203.0.113.7", got)
	}
	rLixo := httptest.NewRequest("POST", "https://origem.valedosecos.com/api/entrar", nil)
	rLixo.RemoteAddr = "10.0.0.5:43210"
	rLixo.Header.Add("X-Forwarded-For", "198.51.100.99, nao-eh-ip")
	if got := IPDeBorda(rLixo, true, ""); got != "10.0.0.5" {
		t.Fatalf("XFF com lixo no fim deveria cair em RemoteAddr: got=%q", got)
	}
}

func TestRateLimitProxySegredoEOrigemSeparada(t *testing.T) {
	const segredo = "segredo-borda-cloudflare-123456"
	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer banco.Fechar()
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: time.Now().UnixMilli()})
	srv := NewServidor(mundo, banco, jogo.NewMoradores(mundo, banco, 0), Config{
		Host:         "0.0.0.0",
		Porta:        3737,
		Proxy:        true,
		ProxySegredo: segredo,
		LimiteContas: 2,
		URLPublica:   "https://valedosecos.com",
	})
	defer srv.Parar()

	enviar := func(rota, corpo string, extra map[string]string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "https://origem.valedosecos.com"+rota, strings.NewReader(corpo))
		req.Host = "origem.valedosecos.com"
		req.RemoteAddr = "10.0.0.9:12345"
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "https://valedosecos.com")
		req.Header.Set("X-Forwarded-For", "172.70.10.2")
		for k, v := range extra {
			req.Header.Set(k, v)
		}
		rr := httptest.NewRecorder()
		srv.handler(rr, req)
		return rr
	}

	// 1. Mesmo com Host=origem.valedosecos.com, Origin=URL_PUBLICA é aceita e emite __Host-vale com Secure.
	rr := enviar("/api/registrar", `{"nome":"BordaOk","senha":"frase forte de borda","cookie":true}`, map[string]string{
		HeaderProxyIP:      "198.51.100.10",
		HeaderProxySegredo: segredo,
	})
	if rr.Code != 200 {
		t.Fatalf("registrar atrás da borda: %d %s", rr.Code, rr.Body.String())
	}
	sc := rr.Header().Get("Set-Cookie")
	if !strings.HasPrefix(sc, "__Host-vale=") || !strings.Contains(sc, "; Secure") || !strings.Contains(sc, "SameSite=Strict") {
		t.Fatalf("Set-Cookie inesperado: %q", sc)
	}

	// 2. Jogador A esgota LimiteContas (2) no seu IP real; Jogador B na mesma borda Cloudflare não é bloqueado.
	_ = enviar("/api/entrar", `{"nome":"BordaOk","senha":"errada"}`, map[string]string{
		HeaderProxyIP:      "198.51.100.10",
		HeaderProxySegredo: segredo,
	})
	rrBloqA := enviar("/api/entrar", `{"nome":"BordaOk","senha":"errada"}`, map[string]string{
		HeaderProxyIP:      "198.51.100.10",
		HeaderProxySegredo: segredo,
	})
	if rrBloqA.Code != 429 {
		t.Fatalf("jogador A deveria receber 429 no limite, obteve %d", rrBloqA.Code)
	}

	rrJogB := enviar("/api/entrar", `{"nome":"BordaOk","senha":"frase forte de borda","cookie":true}`, map[string]string{
		HeaderProxyIP:      "198.51.100.20",
		HeaderProxySegredo: segredo,
	})
	if rrJogB.Code != 200 {
		t.Fatalf("jogador B atrás da mesma borda não deveria ser bloqueado: %d %s", rrJogB.Code, rrJogB.Body.String())
	}

	// 3. Atacante forjando X-Vale-Client-IP sem segredo compartilha o limite do X-Forwarded-For da borda.
	for i := 0; i < 2; i++ {
		_ = enviar("/api/entrar", `{"nome":"BordaOk","senha":"errada"}`, map[string]string{
			HeaderProxyIP: "203.0.113." + string(rune('1'+i)),
		})
	}
	rrForj := enviar("/api/entrar", `{"nome":"BordaOk","senha":"errada"}`, map[string]string{
		HeaderProxyIP: "203.0.113.99",
	})
	if rrForj.Code != 429 {
		t.Fatalf("cabeçalho forjado sem segredo deveria compartilhar limite do XFF e retornar 429, obteve %d", rrForj.Code)
	}
}
