package transporte

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func clienteTLSTeste(t *testing.T, servers ...*httptest.Server) *http.Client {
	t.Helper()
	pool := x509.NewCertPool()
	for _, s := range servers {
		if cert := s.Certificate(); cert != nil {
			pool.AddCert(cert)
		}
	}
	cli := &http.Client{
		Timeout: 2 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{RootCAs: pool},
		},
	}
	t.Cleanup(cli.CloseIdleConnections)
	return cli
}

type reqBrevoCapturada struct {
	APIKey      string
	ContentType string
	Accept      string
	Sender      map[string]string   `json:"sender"`
	To          []map[string]string `json:"to"`
	Subject     string              `json:"subject"`
	TextContent string              `json:"textContent"`
	HTMLContent string              `json:"htmlContent"`
	Tags        []string            `json:"tags"`
}

func TestEnviadorBrevoHTTPv3(t *testing.T) {
	// Credencial Brevo sem remetente falha na partida.
	if _, err := NewEnviadorEmail(ConfigEmail{BrevoAPIKey: "xkeysib-teste"}); err == nil {
		t.Fatal("esperava erro sem EMAIL_REMETENTE")
	}

	var mu sync.Mutex
	var capturadas []reqBrevoCapturada
	var statusResp atomic.Int32
	statusResp.Store(201)
	var corpoResp atomic.Value
	corpoResp.Store(`{"messageId":"<msg-1@relay.brevo.com>"}`)

	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var c reqBrevoCapturada
		_ = json.NewDecoder(r.Body).Decode(&c)
		c.APIKey = r.Header.Get("api-key")
		c.ContentType = r.Header.Get("Content-Type")
		c.Accept = r.Header.Get("Accept")
		mu.Lock()
		capturadas = append(capturadas, c)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(int(statusResp.Load()))
		_, _ = w.Write([]byte(corpoResp.Load().(string)))
	}))
	defer ts.Close()

	env, err := NewEnviadorEmail(ConfigEmail{
		Remetente:   "Vale dos Ecos <nao-responder@valedosecos.com>",
		BrevoAPIKey: "xkeysib-segredo-teste-123",
		BrevoURL:    ts.URL,
		HTTPClient:  ts.Client(),
	})
	if err != nil || env == nil {
		t.Fatalf("NewEnviadorEmail brevo: env=%v err=%v", env, err)
	}
	if desc := DescreverEnviadorEmail(env); desc != "brevo" {
		t.Fatalf("DescreverEnviadorEmail = %q, esperado brevo", desc)
	}

	msg := MontarEmailVerificacao("Clara<script>", "clara@exemplo.com", "https://valedosecos.com/recuperar#verificar=tok123")
	if err := env.Enviar(context.Background(), msg); err != nil {
		t.Fatalf("Enviar brevo: %v", err)
	}

	mu.Lock()
	if len(capturadas) != 1 {
		mu.Unlock()
		t.Fatalf("esperava 1 requisição Brevo, obteve %d", len(capturadas))
	}
	c := capturadas[0]
	mu.Unlock()

	if c.APIKey != "xkeysib-segredo-teste-123" {
		t.Fatalf("header api-key inesperado: %q", c.APIKey)
	}
	if c.ContentType != "application/json" || c.Accept != "application/json" {
		t.Fatalf("headers inesperados: content-type=%q accept=%q", c.ContentType, c.Accept)
	}
	if c.Sender["name"] != "Vale dos Ecos" || c.Sender["email"] != "nao-responder@valedosecos.com" {
		t.Fatalf("sender inesperado: %+v", c.Sender)
	}
	if len(c.To) != 1 || c.To[0]["email"] != "clara@exemplo.com" {
		t.Fatalf("to inesperado: %+v", c.To)
	}
	if c.Subject != msg.Assunto || !strings.Contains(c.TextContent, "tok123") {
		t.Fatalf("assunto/texto inesperados: subject=%q text=%q", c.Subject, c.TextContent)
	}
	if !strings.Contains(c.HTMLContent, "Clara&lt;script&gt;") || strings.Contains(c.HTMLContent, "<script>") {
		t.Fatalf("HTML não escapou o nome do personagem: %s", c.HTMLContent)
	}
	if len(c.Tags) != 1 || c.Tags[0] != "verificacao" {
		t.Fatalf("tags inesperadas: %+v", c.Tags)
	}

	// Remetente sem nome de exibição omite sender.name e mensagem sem HTML gera htmlContent escapado.
	envBare, err := NewEnviadorEmail(ConfigEmail{
		Remetente:   "nao-responder@valedosecos.com",
		BrevoAPIKey: "xkeysib-bare",
		BrevoURL:    ts.URL,
		HTTPClient:  ts.Client(),
	})
	if err != nil {
		t.Fatalf("NewEnviadorEmail bare: %v", err)
	}
	if err := envBare.Enviar(context.Background(), MensagemEmail{
		Para:    "bia@exemplo.com",
		Assunto: "Simples",
		Texto:   "Linha 1\n<tag>",
	}); err != nil {
		t.Fatalf("Enviar simples brevo: %v", err)
	}
	mu.Lock()
	cBare := capturadas[len(capturadas)-1]
	mu.Unlock()
	if _, temNome := cBare.Sender["name"]; temNome {
		t.Fatalf("sender.name deveria ser omitido para remetente puro: %+v", cBare.Sender)
	}
	if !strings.Contains(cBare.HTMLContent, "Linha 1<br>&lt;tag&gt;") {
		t.Fatalf("htmlContent automático inesperado: %s", cBare.HTMLContent)
	}

	// Erros da Brevo retornam status + código sanitizado sem vazar a chave da API.
	statusResp.Store(429)
	corpoResp.Store(`{"code":"too_many_requests","message":"limite atingido"}`)
	err = env.Enviar(context.Background(), msg)
	if err == nil || !strings.Contains(err.Error(), "status 429 (too_many_requests)") {
		t.Fatalf("erro 429 inesperado: %v", err)
	}
	if strings.Contains(err.Error(), "xkeysib-segredo-teste-123") {
		t.Fatalf("erro vazou a chave de API: %v", err)
	}

	statusResp.Store(402)
	corpoResp.Store(`{"code":"not_enough_credits","message":"sem créditos"}`)
	err = env.Enviar(context.Background(), msg)
	if err == nil || !strings.Contains(err.Error(), "status 402 (not_enough_credits)") {
		t.Fatalf("erro 402 inesperado: %v", err)
	}

	// Proteção contra CRLF injection em destinatário, assunto e tag.
	for _, ruim := range []MensagemEmail{
		{Para: "a@b.com\r\nBcc: x@y.com", Assunto: "Ok", Texto: "x"},
		{Para: "a@b.com", Assunto: "Ok\nBcc: x@y.com", Texto: "x"},
		{Para: "a@b.com", Assunto: "Ok", Texto: "x", Tag: "ver\r\n"},
	} {
		if err := env.Enviar(context.Background(), ruim); err == nil {
			t.Fatalf("deveria recusar cabeçalho com CRLF: %+v", ruim)
		}
	}
}

func iniciarSMTPFakeLocal(t *testing.T) (string, int, <-chan string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	recebido := make(chan string, 4)
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				_, _ = c.Write([]byte("220 localhost ESMTP\r\n"))
				buf := make([]byte, 4096)
				var all strings.Builder
				emDados := false
				for {
					_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
					n, err := c.Read(buf)
					if n > 0 {
						chunk := string(buf[:n])
						all.WriteString(chunk)
						if emDados {
							if strings.Contains(all.String(), "\r\n.\r\n") {
								_, _ = c.Write([]byte("250 OK\r\n"))
								emDados = false
							}
							continue
						}
						upper := strings.ToUpper(chunk)
						switch {
						case strings.Contains(upper, "EHLO") || strings.Contains(upper, "HELO"):
							_, _ = c.Write([]byte("250-localhost\r\n250 OK\r\n"))
						case strings.Contains(upper, "MAIL FROM"):
							_, _ = c.Write([]byte("250 OK\r\n"))
						case strings.Contains(upper, "RCPT TO"):
							_, _ = c.Write([]byte("250 OK\r\n"))
						case strings.Contains(upper, "DATA"):
							emDados = true
							_, _ = c.Write([]byte("354 End data\r\n"))
						case strings.Contains(upper, "QUIT"):
							_, _ = c.Write([]byte("221 Bye\r\n"))
							recebido <- all.String()
							return
						}
					}
					if err != nil {
						return
					}
				}
			}(conn)
		}
	}()
	host, portaStr, _ := net.SplitHostPort(ln.Addr().String())
	porta, _ := strconv.Atoi(portaStr)
	return host, porta, recebido
}

func TestEnviadorEmailFallbackEOrdemProvedores(t *testing.T) {
	if DescreverEnviadorEmail(nil) != "desligado" {
		t.Fatal("nil deveria descrever como desligado")
	}

	// Validações fail-fast de EMAIL_PROVEDOR e EMAIL_SMTP_TLS mesmo como fallback.
	casosErro := []ConfigEmail{
		{Remetente: "a@b.com", Provedor: "mailgun", BrevoAPIKey: "k"},
		{Remetente: "a@b.com", Provedor: " , ", BrevoAPIKey: "k"},
		{Remetente: "a@b.com", Provedor: "brevo"},
		{Remetente: "a@b.com", Provedor: "resend"},
		{Remetente: "a@b.com", Provedor: "smtp"},
		{Remetente: "a@b.com", BrevoAPIKey: "k", SMTPHost: "127.0.0.1", SMTPTLS: "invalido"},
	}
	for i, cfg := range casosErro {
		if _, err := NewEnviadorEmail(cfg); err == nil {
			t.Fatalf("caso %d deveria falhar na criação: %+v", i, cfg)
		}
	}

	var brevoStatus atomic.Int32
	var resendStatus atomic.Int32
	var brevoHits atomic.Int32
	var resendHits atomic.Int32
	var resendHTML string
	var mu sync.Mutex

	tsBrevo := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		brevoHits.Add(1)
		w.WriteHeader(int(brevoStatus.Load()))
		_, _ = w.Write([]byte(`{"code":"too_many_requests"}`))
	}))
	defer tsBrevo.Close()

	tsResend := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resendHits.Add(1)
		var p map[string]any
		_ = json.NewDecoder(r.Body).Decode(&p)
		mu.Lock()
		if h, ok := p["html"].(string); ok {
			resendHTML = h
		}
		mu.Unlock()
		w.WriteHeader(int(resendStatus.Load()))
		_, _ = w.Write([]byte(`{"id":"re_ok"}`))
	}))
	defer tsResend.Close()

	cliTLS := clienteTLSTeste(t, tsBrevo, tsResend)
	smtpHost, smtpPort, smtpCh := iniciarSMTPFakeLocal(t)

	// Cadeia padrão: brevo -> resend -> smtp.
	env, err := NewEnviadorEmail(ConfigEmail{
		Remetente:    "Vale dos Ecos <nao-responder@valedosecos.com>",
		BrevoAPIKey:  "xkeysib-1",
		BrevoURL:     tsBrevo.URL,
		ResendAPIKey: "re_1",
		ResendURL:    tsResend.URL,
		SMTPHost:     smtpHost,
		SMTPPort:     smtpPort,
		SMTPTLS:      "nenhum",
		HTTPClient:   cliTLS,
	})
	if err != nil {
		t.Fatalf("NewEnviadorEmail cadeia: %v", err)
	}
	if desc := DescreverEnviadorEmail(env); desc != "brevo (fallback: resend, smtp)" {
		t.Fatalf("descrição inesperada: %q", desc)
	}

	// 1. Brevo falha com 429 -> fallback automático para Resend funciona (com HTML incluso).
	brevoStatus.Store(429)
	resendStatus.Store(200)
	msg := MontarEmailRecuperacao("Lia", "lia@exemplo.com", "https://valedosecos.com/recuperar#redefinir=abc")
	if err := env.Enviar(context.Background(), msg); err != nil {
		t.Fatalf("fallback brevo->resend falhou: %v", err)
	}
	if brevoHits.Load() != 1 || resendHits.Load() != 1 {
		t.Fatalf("hits inesperados: brevo=%d resend=%d", brevoHits.Load(), resendHits.Load())
	}
	mu.Lock()
	if !strings.Contains(resendHTML, "redefinir=abc") {
		mu.Unlock()
		t.Fatalf("resend não recebeu HTML no fallback: %q", resendHTML)
	}
	mu.Unlock()

	// 2. Brevo (500) + Resend (503) falham -> fallback automático para SMTP entrega!
	brevoStatus.Store(500)
	resendStatus.Store(503)
	if err := env.Enviar(context.Background(), msg); err != nil {
		t.Fatalf("fallback brevo->resend->smtp falhou: %v", err)
	}
	select {
	case dados := <-smtpCh:
		if !strings.Contains(dados, "redefinir=abc") {
			t.Fatalf("SMTP fallback não recebeu o link: %s", dados)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout esperando envio no fallback SMTP")
	}

	// 3. Erro local de CRLF não aciona nenhum provedor.
	bAntes, rAntes := brevoHits.Load(), resendHits.Load()
	if err := env.Enviar(context.Background(), MensagemEmail{Para: "x@y.com\r\n", Assunto: "Ok", Texto: "x"}); err == nil {
		t.Fatal("deveria falhar com CRLF")
	}
	if brevoHits.Load() != bAntes || resendHits.Load() != rAntes {
		t.Fatal("erro de cabeçalho inválido não deve tentar provedores")
	}

	// 4. Ordem explícita EMAIL_PROVEDOR="resend,brevo" chama Resend primeiro e cai para Brevo.
	brevoStatus.Store(201)
	resendStatus.Store(500)
	bAntes, rAntes = brevoHits.Load(), resendHits.Load()
	envInv, err := NewEnviadorEmail(ConfigEmail{
		Remetente:    "Vale dos Ecos <nao-responder@valedosecos.com>",
		Provedor:     "resend, brevo",
		BrevoAPIKey:  "xkeysib-1",
		BrevoURL:     tsBrevo.URL,
		ResendAPIKey: "re_1",
		ResendURL:    tsResend.URL,
		HTTPClient:   cliTLS,
	})
	if err != nil {
		t.Fatalf("NewEnviadorEmail ordem explícita: %v", err)
	}
	if desc := DescreverEnviadorEmail(envInv); desc != "resend (fallback: brevo)" {
		t.Fatalf("descrição ordem explícita inesperada: %q", desc)
	}
	if err := envInv.Enviar(context.Background(), msg); err != nil {
		t.Fatalf("fallback resend->brevo falhou: %v", err)
	}
	if resendHits.Load() != rAntes+1 || brevoHits.Load() != bAntes+1 {
		t.Fatalf("esperava 1 hit em resend e 1 em brevo, obteve resend=%d brevo=%d", resendHits.Load()-rAntes, brevoHits.Load()-bAntes)
	}

	// 5. Seleção exclusiva EMAIL_PROVEDOR="smtp" ignora Brevo/Resend configurados.
	bAntes, rAntes = brevoHits.Load(), resendHits.Load()
	envSoSMTP, err := NewEnviadorEmail(ConfigEmail{
		Remetente:    "nao-responder@valedosecos.com",
		Provedor:     "smtp",
		BrevoAPIKey:  "xkeysib-ignorado",
		BrevoURL:     tsBrevo.URL,
		ResendAPIKey: "re_ignorado",
		ResendURL:    tsResend.URL,
		SMTPHost:     smtpHost,
		SMTPPort:     smtpPort,
		SMTPTLS:      "nenhum",
	})
	if err != nil {
		t.Fatalf("NewEnviadorEmail somente smtp: %v", err)
	}
	if desc := DescreverEnviadorEmail(envSoSMTP); desc != "smtp" {
		t.Fatalf("descrição somente smtp: %q", desc)
	}
	if err := envSoSMTP.Enviar(context.Background(), MensagemEmail{Para: "c@exemplo.com", Assunto: "Só SMTP", Texto: "Oi"}); err != nil {
		t.Fatalf("Enviar somente smtp: %v", err)
	}
	if brevoHits.Load() != bAntes || resendHits.Load() != rAntes {
		t.Fatal("EMAIL_PROVEDOR=smtp não deveria chamar Brevo nem Resend")
	}
	select {
	case dados := <-smtpCh:
		if !strings.Contains(dados, "=?utf-8?q?") {
			t.Fatalf("assunto UTF-8 deveria usar RFC 2047 no SMTP: %s", dados)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout esperando envio somente SMTP")
	}
}

func TestFluxoCadastroConfirmacaoERecuperacaoComBrevo(t *testing.T) {
	var brevoFalhar atomic.Bool
	brevoCh := make(chan reqBrevoCapturada, 8)
	resendCh := make(chan map[string]any, 8)

	tsBrevo := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if brevoFalhar.Load() {
			w.WriteHeader(429)
			_, _ = w.Write([]byte(`{"code":"too_many_requests","message":"daily limit"}`))
			return
		}
		var c reqBrevoCapturada
		_ = json.NewDecoder(r.Body).Decode(&c)
		c.APIKey = r.Header.Get("api-key")
		w.WriteHeader(201)
		_, _ = w.Write([]byte(`{"messageId":"<brevo-ok@relay.brevo.com>"}`))
		brevoCh <- c
	}))
	defer tsBrevo.Close()

	tsResend := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p map[string]any
		_ = json.NewDecoder(r.Body).Decode(&p)
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"id":"resend-fallback-ok"}`))
		resendCh <- p
	}))
	defer tsResend.Close()

	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: time.Now().UnixMilli(), Sorte: jogo.CriarSorteio(43)})
	povo := jogo.NewMoradores(mundo, banco, 0)

	var srv *Servidor
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		srv.handler(w, r)
	}))
	t.Cleanup(ts.Close)

	srv = NewServidor(mundo, banco, povo, Config{
		Host:               "127.0.0.1",
		Porta:              0,
		URLPublica:         ts.URL,
		LimiteContas:       50,
		LimiteCadastroHora: 20,
		LimiteCadastroDia:  50,
		Email: ConfigEmail{
			Remetente:    "Vale dos Ecos <nao-responder@valedosecos.com>",
			BrevoAPIKey:  "xkeysib-integracao-43",
			BrevoURL:     tsBrevo.URL,
			ResendAPIKey: "re_fallback_43",
			ResendURL:    tsResend.URL,
			HTTPClient:   clienteTLSTeste(t, tsBrevo, tsResend),
		},
	})
	t.Cleanup(func() {
		srv.Parar()
		srv.aguardarEmails(2 * time.Second)
		srv.rede.Fechar()
		banco.Fechar()
	})
	st := &servidorTeste{t: t, srv: srv, http: ts}
	org := ts.URL

	// 1. E-mail malformado no cadastro retorna 400 sem criar a conta.
	if rBad, _ := st.req("POST", "/api/registrar", map[string]any{
		"nome": "ElenaBad", "senha": "frase forte da elena", "email": "nao-eh-email", "cookie": true,
	}, map[string]string{"Origin": org}); rBad.StatusCode != 400 {
		t.Fatalf("cadastro com e-mail inválido deveria dar 400, deu %d", rBad.StatusCode)
	}
	if _, existe := banco.ContaPorNome("ElenaBad"); existe {
		t.Fatal("conta não deveria ter sido criada com e-mail inválido")
	}

	// 2. Cadastro com e-mail opcional dispara e-mail de confirmação via Brevo HTTP v3.
	rReg, bReg := st.req("POST", "/api/registrar", map[string]any{
		"nome": "ElenaBrevo", "senha": "frase forte da elena 2026", "email": "Elena@Exemplo.COM", "cookie": true,
	}, map[string]string{"Origin": org})
	if rReg.StatusCode != 200 || !strings.Contains(string(bReg), `"emailConfirmacao":true`) {
		t.Fatalf("cadastro com e-mail: %d %s", rReg.StatusCode, bReg)
	}
	cookieElena := strings.SplitN(rReg.Header.Get("Set-Cookie"), ";", 2)[0]

	var verReq reqBrevoCapturada
	select {
	case verReq = <-brevoCh:
	case <-time.After(3 * time.Second):
		t.Fatal("e-mail de confirmação de cadastro não chegou na Brevo")
	}
	if verReq.APIKey != "xkeysib-integracao-43" || verReq.Sender["email"] != "nao-responder@valedosecos.com" {
		t.Fatalf("requisição Brevo de confirmação inválida: %+v", verReq)
	}
	if len(verReq.To) != 1 || verReq.To[0]["email"] != "elena@exemplo.com" {
		t.Fatalf("destinatário de confirmação inesperado: %+v", verReq.To)
	}
	if len(verReq.Tags) != 1 || verReq.Tags[0] != "verificacao" {
		t.Fatalf("tag Brevo esperada verificacao, obteve %+v", verReq.Tags)
	}
	tokVer := extrairTokenDoLink(verReq.TextContent, "/recuperar#verificar=")
	if tokVer == "" || !strings.Contains(verReq.HTMLContent, "/recuperar#verificar="+tokVer) {
		t.Fatalf("token ausente no texto/HTML da confirmação: text=%q html=%q", verReq.TextContent, verReq.HTMLContent)
	}

	// Confirma o e-mail de cadastro via /api/conta/email/confirmar.
	rConf, bConf := st.req("POST", "/api/conta/email/confirmar", map[string]any{"token": tokVer}, map[string]string{"Origin": org})
	if rConf.StatusCode != 200 || !strings.Contains(string(bConf), `"elena@exemplo.com"`) {
		t.Fatalf("confirmar e-mail de cadastro: %d %s", rConf.StatusCode, bConf)
	}
	rAcesso, bAcesso := st.req("GET", "/api/conta/acesso", nil, map[string]string{"Cookie": cookieElena})
	if rAcesso.StatusCode != 200 || !strings.Contains(string(bAcesso), `"email":"elena@exemplo.com"`) {
		t.Fatalf("acesso após confirmação inesperado: %d %s", rAcesso.StatusCode, bAcesso)
	}

	// 3. Outro cadastro tentando o mesmo e-mail já verificado não vaza existência nem dispara envio.
	rDup, bDup := st.req("POST", "/api/registrar", map[string]any{
		"nome": "OutroBrevo", "senha": "outra frase forte 2026", "email": "elena@exemplo.com", "cookie": true,
	}, map[string]string{"Origin": org})
	if rDup.StatusCode != 200 || !strings.Contains(string(bDup), `"emailConfirmacao":true`) {
		t.Fatalf("cadastro com e-mail já em uso deveria responder neutro: %d %s", rDup.StatusCode, bDup)
	}
	select {
	case extra := <-brevoCh:
		t.Fatalf("não deveria enviar confirmação para e-mail já verificado em outra conta: %+v", extra)
	case <-time.After(150 * time.Millisecond):
	}

	// 4. Fluxo de recuperação via Brevo: gera chave MCP + WS ativo, redefine senha e valida revogação.
	rCh, bCh := st.req("POST", "/api/chave", map[string]any{}, map[string]string{"Origin": org, "Cookie": cookieElena})
	if rCh.StatusCode != 200 {
		t.Fatalf("gerar chave: %d %s", rCh.StatusCode, bCh)
	}
	var mCh map[string]string
	_ = json.Unmarshal(bCh, &mCh)
	chaveMCP := mCh["chave"]
	select {
	case alertaCh := <-brevoCh:
		if len(alertaCh.Tags) != 1 || alertaCh.Tags[0] != "seguranca" {
			t.Fatalf("tag Brevo esperada seguranca para alerta de chave, obteve %+v", alertaCh.Tags)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("alerta de segurança da chave não chegou na Brevo")
	}
	ws := dialWSComCookie(t, org, org, cookieElena, "")

	rPed, bPed := st.req("POST", "/api/recuperar/pedir", map[string]any{"identificador": "elena@exemplo.com"}, map[string]string{"Origin": org})
	if rPed.StatusCode != 200 {
		t.Fatalf("pedir recuperação: %d %s", rPed.StatusCode, bPed)
	}
	var recReq reqBrevoCapturada
	select {
	case recReq = <-brevoCh:
	case <-time.After(3 * time.Second):
		t.Fatal("e-mail de recuperação não chegou na Brevo")
	}
	if len(recReq.Tags) != 1 || recReq.Tags[0] != "recuperacao" {
		t.Fatalf("tag Brevo esperada recuperacao, obteve %+v", recReq.Tags)
	}
	tokRec := extrairTokenDoLink(recReq.TextContent, "/recuperar#redefinir=")
	if tokRec == "" || !strings.Contains(recReq.HTMLContent, "/recuperar#redefinir="+tokRec) {
		t.Fatalf("token de recuperação ausente no texto/HTML")
	}

	rRed, bRed := st.req("POST", "/api/recuperar/redefinir", map[string]any{
		"token": tokRec, "novaSenha": "nova senha elena brevo 2026",
	}, map[string]string{"Origin": org})
	if rRed.StatusCode != 200 || !strings.Contains(string(bRed), `"ElenaBrevo"`) {
		t.Fatalf("redefinir senha via Brevo: %d %s", rRed.StatusCode, bRed)
	}
	if !esperarTipoWS(t, ws, "sessao_invalida", 3*time.Second) {
		t.Fatal("WS antigo deveria ser encerrado na recuperação")
	}
	if _, okCh := banco.ContaDaChave(chaveMCP); okCh {
		t.Fatal("chave MCP deveria ser revogada na recuperação")
	}
	select {
	case alertaRec := <-brevoCh:
		if len(alertaRec.Tags) != 1 || alertaRec.Tags[0] != "seguranca" {
			t.Fatalf("tag Brevo esperada seguranca para alerta de senha redefinida, obteve %+v", alertaRec.Tags)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("alerta de segurança de senha redefinida não chegou na Brevo")
	}

	// 5. Brevo fora da cota (429): recuperação aciona fallback automático para Resend e conclui!
	brevoFalhar.Store(true)
	rPedFB, _ := st.req("POST", "/api/recuperar/pedir", map[string]any{"identificador": "ElenaBrevo"}, map[string]string{"Origin": org})
	if rPedFB.StatusCode != 200 {
		t.Fatalf("pedir recuperação com fallback: %d", rPedFB.StatusCode)
	}
	var resendPayload map[string]any
	select {
	case resendPayload = <-resendCh:
	case <-time.After(3 * time.Second):
		t.Fatal("fallback para Resend não disparou quando Brevo retornou 429")
	}
	textoFB, _ := resendPayload["text"].(string)
	tokFB := extrairTokenDoLink(textoFB, "/recuperar#redefinir=")
	if tokFB == "" {
		t.Fatalf("token ausente no e-mail do fallback Resend: %+v", resendPayload)
	}
	rRedFB, bRedFB := st.req("POST", "/api/recuperar/redefinir", map[string]any{
		"token": tokFB, "novaSenha": "terceira senha forte elena 2026",
	}, map[string]string{"Origin": org})
	if rRedFB.StatusCode != 200 {
		t.Fatalf("redefinir senha após fallback: %d %s", rRedFB.StatusCode, bRedFB)
	}
	rEnt, _ := st.req("POST", "/api/entrar", map[string]any{
		"nome": "ElenaBrevo", "senha": "terceira senha forte elena 2026", "cookie": true,
	}, map[string]string{"Origin": org})
	if rEnt.StatusCode != 200 {
		t.Fatalf("login com senha redefinida via fallback falhou: %d", rEnt.StatusCode)
	}
}

func TestEnviadorEmailExigeURLHTTPS(t *testing.T) {
	urlsInvalidas := []struct {
		nome string
		url  string
	}{
		{"http_remoto", "http://api.brevo.com/v3/smtp/email"},
		{"http_loopback", "http://127.0.0.1:8080/v3/smtp/email"},
		{"esquema_ftp", "ftp://api.brevo.com/v3/smtp/email"},
		{"esquema_file", "file:///etc/passwd"},
		{"sem_esquema", "//api.brevo.com/v3/smtp/email"},
		{"opaca", "https:api.brevo.com/v3/smtp/email"},
		{"sem_host", "https:///v3/smtp/email"},
		{"sem_hostname", "https://:443/v3/smtp/email"},
		{"com_userinfo_senha", "https://usuario:segredo-oculto@api.brevo.com/v3/smtp/email"},
		{"com_userinfo_sem_senha", "https://usuario@api.brevo.com/v3/smtp/email"},
		{"com_crlf", "https://api.brevo.com/v3/smtp/email\r\nX-Inject: 1"},
		{"com_lf_final", "https://api.brevo.com/v3/smtp/email\n"},
		{"com_cr_final", "https://api.brevo.com/v3/smtp/email\r"},
		{"com_nul", "https://api.brevo.com/v3/smtp/email\x00"},
		{"porta_invalida", "https://api.brevo.com:invalida/v3/smtp/email"},
	}

	for _, tc := range urlsInvalidas {
		t.Run("brevo_"+tc.nome, func(t *testing.T) {
			_, err := NewEnviadorEmail(ConfigEmail{
				Remetente:   "Vale dos Ecos <nao-responder@valedosecos.com>",
				BrevoAPIKey: "xkeysib-teste",
				BrevoURL:    tc.url,
			})
			if err == nil {
				t.Fatalf("EMAIL_BREVO_URL %q deveria ser rejeitada na partida", tc.url)
			}
			if !strings.Contains(err.Error(), "EMAIL_BREVO_URL") {
				t.Fatalf("erro deveria identificar EMAIL_BREVO_URL: %v", err)
			}
			if strings.Contains(err.Error(), "segredo-oculto") || strings.Contains(err.Error(), "xkeysib-teste") {
				t.Fatalf("erro vazou credencial: %v", err)
			}
		})

		t.Run("resend_"+tc.nome, func(t *testing.T) {
			_, err := NewEnviadorEmail(ConfigEmail{
				Remetente:    "Vale dos Ecos <nao-responder@valedosecos.com>",
				ResendAPIKey: "re_teste",
				ResendURL:    tc.url,
			})
			if err == nil {
				t.Fatalf("EMAIL_RESEND_URL %q deveria ser rejeitada na partida", tc.url)
			}
			if !strings.Contains(err.Error(), "EMAIL_RESEND_URL") {
				t.Fatalf("erro deveria identificar EMAIL_RESEND_URL: %v", err)
			}
			if strings.Contains(err.Error(), "segredo-oculto") || strings.Contains(err.Error(), "re_teste") {
				t.Fatalf("erro vazou credencial: %v", err)
			}
		})
	}

	// Mesmo configurada como fallback, URL não-HTTPS do segundo provedor falha rápido na partida.
	if _, err := NewEnviadorEmail(ConfigEmail{
		Remetente:    "Vale dos Ecos <nao-responder@valedosecos.com>",
		BrevoAPIKey:  "xkeysib-teste",
		BrevoURL:     "https://api.brevo.com/v3/smtp/email",
		ResendAPIKey: "re_teste",
		ResendURL:    "http://api.resend.com/emails",
	}); err == nil || !strings.Contains(err.Error(), "EMAIL_RESEND_URL") {
		t.Fatalf("esperava erro fail-fast para EMAIL_RESEND_URL http:// no fallback, obteve: %v", err)
	}

	// URLs https:// válidas (incluindo maiúsculas no esquema e espaços laterais) são aceitas.
	for _, u := range []string{
		"https://api.brevo.com/v3/smtp/email",
		"  https://api.brevo.com/v3/smtp/email  ",
		"HTTPS://api.brevo.com:443/v3/smtp/email",
		"https://[::1]:8443/v3/smtp/email",
	} {
		env, err := NewEnviadorEmail(ConfigEmail{
			Remetente:    "Vale dos Ecos <nao-responder@valedosecos.com>",
			BrevoAPIKey:  "xkeysib-ok",
			BrevoURL:     u,
			ResendAPIKey: "re_ok",
			ResendURL:    u,
		})
		if err != nil || env == nil {
			t.Fatalf("URL https válida %q deveria ser aceita: env=%v err=%v", u, env, err)
		}
	}
}

func TestEnviadorEmailBloqueiaRedirectENaoMutaHTTPClient(t *testing.T) {
	var destinoHits atomic.Int32
	var destinoAPIKey atomic.Value
	var destinoAuth atomic.Value

	tsDestino := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		destinoHits.Add(1)
		destinoAPIKey.Store(r.Header.Get("api-key"))
		destinoAuth.Store(r.Header.Get("Authorization"))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer tsDestino.Close()

	var statusRedirect atomic.Int32
	statusRedirect.Store(http.StatusFound)
	tsRedirect := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", tsDestino.URL+"/capturar-credencial")
		w.WriteHeader(int(statusRedirect.Load()))
	}))
	defer tsRedirect.Close()

	msg := MensagemEmail{Para: "clara@exemplo.com", Assunto: "Teste redirect", Texto: "Corpo"}

	// 1. Brevo: bloqueia 302 e 307 sem encaminhar api-key nem mutar HTTPClient do chamador
	// (e aplica emailTimeout na cópia quando o Timeout do chamador é <= 0).
	var sentinelBrevo atomic.Int32
	cliChamadorBrevo := clienteTLSTeste(t, tsRedirect, tsDestino)
	cliChamadorBrevo.Timeout = 0
	cliChamadorBrevo.CheckRedirect = func(*http.Request, []*http.Request) error {
		sentinelBrevo.Add(1)
		return nil
	}

	envBrevo, err := NewEnviadorEmail(ConfigEmail{
		Remetente:   "Vale dos Ecos <nao-responder@valedosecos.com>",
		BrevoAPIKey: "xkeysib-segredo-nao-vazar",
		BrevoURL:    tsRedirect.URL,
		HTTPClient:  cliChamadorBrevo,
	})
	if err != nil {
		t.Fatalf("NewEnviadorEmail brevo redirect: %v", err)
	}
	eb, ok := envBrevo.(*enviadorBrevo)
	if !ok {
		t.Fatalf("esperava *enviadorBrevo, obteve %T", envBrevo)
	}
	if eb.http == cliChamadorBrevo {
		t.Fatal("NewEnviadorEmail não fez cópia rasa de cfg.HTTPClient")
	}
	if eb.http.Timeout != emailTimeout {
		t.Fatalf("cópia deveria receber emailTimeout (%v) quando Timeout <= 0, obteve %v", emailTimeout, eb.http.Timeout)
	}
	if cliChamadorBrevo.Timeout != 0 {
		t.Fatalf("Timeout do HTTPClient do chamador foi mutado para %v", cliChamadorBrevo.Timeout)
	}

	for _, cod := range []int32{http.StatusFound, http.StatusTemporaryRedirect} {
		statusRedirect.Store(cod)
		err = envBrevo.Enviar(context.Background(), msg)
		if err == nil || !strings.Contains(err.Error(), "redirecionamento HTTP bloqueado") || !strings.Contains(err.Error(), strconv.Itoa(int(cod))) {
			t.Fatalf("brevo status %d deveria retornar erro explícito de redirect bloqueado, obteve: %v", cod, err)
		}
		if strings.Contains(err.Error(), "xkeysib-segredo-nao-vazar") || strings.Contains(err.Error(), tsDestino.URL) {
			t.Fatalf("erro de redirect vazou segredo ou destino: %v", err)
		}
	}
	if destinoHits.Load() != 0 {
		t.Fatalf("redirect da Brevo foi seguido (%d hits, api-key=%v)", destinoHits.Load(), destinoAPIKey.Load())
	}
	if sentinelBrevo.Load() != 0 {
		t.Fatalf("CheckRedirect do chamador não deveria ter sido usado pela Brevo (chamadas=%d)", sentinelBrevo.Load())
	}
	// Verifica que o CheckRedirect original do chamador continua intacto.
	if errOrig := cliChamadorBrevo.CheckRedirect(nil, nil); errOrig != nil || sentinelBrevo.Load() != 1 {
		t.Fatalf("CheckRedirect do HTTPClient do chamador foi mutado: err=%v sentinel=%d", errOrig, sentinelBrevo.Load())
	}

	// 2. Resend: bloqueia 302 sem encaminhar Authorization, preserva Timeout > 0 na cópia
	// e não muta o HTTPClient do chamador.
	statusRedirect.Store(http.StatusFound)
	var sentinelResend atomic.Int32
	cliChamadorResend := clienteTLSTeste(t, tsRedirect, tsDestino)
	cliChamadorResend.Timeout = 3 * time.Second
	cliChamadorResend.CheckRedirect = func(*http.Request, []*http.Request) error {
		sentinelResend.Add(1)
		return nil
	}

	envResend, err := NewEnviadorEmail(ConfigEmail{
		Remetente:    "Vale dos Ecos <nao-responder@valedosecos.com>",
		ResendAPIKey: "re_segredo_nao_vazar",
		ResendURL:    tsRedirect.URL,
		HTTPClient:   cliChamadorResend,
	})
	if err != nil {
		t.Fatalf("NewEnviadorEmail resend redirect: %v", err)
	}
	er, ok := envResend.(*enviadorResend)
	if !ok {
		t.Fatalf("esperava *enviadorResend, obteve %T", envResend)
	}
	if er.http == cliChamadorResend {
		t.Fatal("NewEnviadorEmail não fez cópia rasa de cfg.HTTPClient para Resend")
	}
	if er.http.Timeout != 3*time.Second {
		t.Fatalf("cópia deveria preservar Timeout positivo (3s), obteve %v", er.http.Timeout)
	}

	err = envResend.Enviar(context.Background(), msg)
	if err == nil || !strings.Contains(err.Error(), "redirecionamento HTTP bloqueado") || !strings.Contains(err.Error(), "302") {
		t.Fatalf("resend status 302 deveria retornar erro explícito de redirect bloqueado, obteve: %v", err)
	}
	if strings.Contains(err.Error(), "re_segredo_nao_vazar") || strings.Contains(err.Error(), tsDestino.URL) {
		t.Fatalf("erro de redirect Resend vazou segredo ou destino: %v", err)
	}
	if destinoHits.Load() != 0 {
		t.Fatalf("redirect da Resend foi seguido (%d hits, auth=%v)", destinoHits.Load(), destinoAuth.Load())
	}
	if sentinelResend.Load() != 0 {
		t.Fatalf("CheckRedirect do chamador não deveria ter sido usado pela Resend (chamadas=%d)", sentinelResend.Load())
	}
	if cliChamadorResend.Timeout != 3*time.Second {
		t.Fatalf("Timeout do HTTPClient do chamador Resend foi mutado para %v", cliChamadorResend.Timeout)
	}
	if errOrig := cliChamadorResend.CheckRedirect(nil, nil); errOrig != nil || sentinelResend.Load() != 1 {
		t.Fatalf("CheckRedirect do HTTPClient do chamador Resend foi mutado: err=%v sentinel=%d", errOrig, sentinelResend.Load())
	}

	// 3. Cliente HTTP padrão (cfg.HTTPClient == nil) nasce com emailTimeout e CheckRedirect bloqueando redirects.
	envPadrao, err := NewEnviadorEmail(ConfigEmail{
		Remetente:   "Vale dos Ecos <nao-responder@valedosecos.com>",
		BrevoAPIKey: "xkeysib-padrao",
	})
	if err != nil {
		t.Fatalf("NewEnviadorEmail padrão: %v", err)
	}
	ep := envPadrao.(*enviadorBrevo)
	if ep.http == nil || ep.http.Timeout != emailTimeout || ep.http.CheckRedirect == nil {
		t.Fatalf("cliente padrão mal configurado: %+v", ep.http)
	}
	if errCR := ep.http.CheckRedirect(nil, nil); errCR != http.ErrUseLastResponse {
		t.Fatalf("CheckRedirect padrão deveria devolver http.ErrUseLastResponse, obteve %v", errCR)
	}
}
