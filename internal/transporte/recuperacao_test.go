package transporte

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

type enviadorFake struct {
	mu       sync.Mutex
	enviados []MensagemEmail
	err      error
}

func (f *enviadorFake) Enviar(_ context.Context, msg MensagemEmail) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	f.enviados = append(f.enviados, msg)
	return nil
}

func (f *enviadorFake) ultimo() (MensagemEmail, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.enviados) == 0 {
		return MensagemEmail{}, false
	}
	return f.enviados[len(f.enviados)-1], true
}

func (f *enviadorFake) total() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.enviados)
}

func (f *enviadorFake) esperarNovo(t *testing.T, antes int) MensagemEmail {
	t.Helper()
	prazo := time.Now().Add(2 * time.Second)
	for time.Now().Before(prazo) {
		f.mu.Lock()
		if len(f.enviados) > antes {
			msg := f.enviados[len(f.enviados)-1]
			f.mu.Unlock()
			return msg
		}
		f.mu.Unlock()
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("e-mail não chegou na fila assíncrona (antes=%d, atual=%d)", antes, f.total())
	return MensagemEmail{}
}

func extrairTokenDoLink(texto, marcador string) string {
	idx := strings.Index(texto, marcador)
	if idx < 0 {
		return ""
	}
	resto := texto[idx+len(marcador):]
	if sp := strings.IndexAny(resto, " \t\r\n"); sp >= 0 {
		return resto[:sp]
	}
	return resto
}

func TestEnviadorResendESMTPLocal(t *testing.T) {
	// Sem credenciais: desativado sem erro.
	envNil, err := NewEnviadorEmail(ConfigEmail{})
	if err != nil || envNil != nil {
		t.Fatalf("sem credenciais deveria retornar (nil, nil): env=%v err=%v", envNil, err)
	}
	// Credencial sem remetente falha na partida.
	if _, err := NewEnviadorEmail(ConfigEmail{ResendAPIKey: "re_123"}); err == nil {
		t.Fatal("esperava erro sem EMAIL_REMETENTE")
	}

	// Resend HTTP mockado (TLS obrigatório).
	var authRecebido string
	var payload map[string]any
	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authRecebido = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&payload)
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"id":"em_1"}`))
	}))
	defer ts.Close()

	env, err := NewEnviadorEmail(ConfigEmail{
		Remetente:    "Vale dos Ecos <nao-responder@vale.exemplo.com>",
		ResendAPIKey: "re_chave_teste",
		ResendURL:    ts.URL,
		HTTPClient:   ts.Client(),
	})
	if err != nil || env == nil {
		t.Fatalf("NewEnviadorEmail resend: %v", err)
	}
	if err := env.Enviar(context.Background(), MensagemEmail{
		Para:    "ana@exemplo.com",
		Assunto: "Teste",
		Texto:   "Corpo de teste",
	}); err != nil {
		t.Fatalf("Enviar resend: %v", err)
	}
	if authRecebido != "Bearer re_chave_teste" || payload["subject"] != "Teste" {
		t.Fatalf("envio resend inesperado: auth=%q payload=%v", authRecebido, payload)
	}
	// Proteção contra header injection (\r\n).
	if err := env.Enviar(context.Background(), MensagemEmail{
		Para: "ana@exemplo.com\r\nBcc: invasor@evil.com", Assunto: "Teste", Texto: "x",
	}); err == nil {
		t.Fatal("deveria recusar CRLF no destinatário")
	}

	// Servidor SMTP mínimo local (modo nenhum apenas p/ teste unitário).
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	recebido := make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_, _ = conn.Write([]byte("220 localhost ESMTP\r\n"))
		buf := make([]byte, 4096)
		var all strings.Builder
		emDados := false
		for {
			_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
			n, err := conn.Read(buf)
			if n > 0 {
				chunk := string(buf[:n])
				all.WriteString(chunk)
				if emDados {
					if strings.Contains(all.String(), "\r\n.\r\n") {
						_, _ = conn.Write([]byte("250 OK\r\n"))
						emDados = false
					}
					continue
				}
				upper := strings.ToUpper(chunk)
				switch {
				case strings.Contains(upper, "EHLO") || strings.Contains(upper, "HELO"):
					_, _ = conn.Write([]byte("250-localhost\r\n250 OK\r\n"))
				case strings.Contains(upper, "MAIL FROM"):
					_, _ = conn.Write([]byte("250 OK\r\n"))
				case strings.Contains(upper, "RCPT TO"):
					_, _ = conn.Write([]byte("250 OK\r\n"))
				case strings.Contains(upper, "DATA"):
					emDados = true
					_, _ = conn.Write([]byte("354 End data\r\n"))
				case strings.Contains(upper, "QUIT"):
					_, _ = conn.Write([]byte("221 Bye\r\n"))
					recebido <- all.String()
					return
				}
			}
			if err != nil {
				recebido <- all.String()
				return
			}
		}
	}()
	host, portaStr, _ := net.SplitHostPort(ln.Addr().String())
	var porta int
	for _, ch := range portaStr {
		porta = porta*10 + int(ch-'0')
	}
	envSMTP, err := NewEnviadorEmail(ConfigEmail{
		Remetente: "nao-responder@vale.exemplo.com",
		SMTPHost:  host,
		SMTPPort:  porta,
		SMTPTLS:   "nenhum",
	})
	if err != nil {
		t.Fatalf("NewEnviadorEmail smtp: %v", err)
	}
	if err := envSMTP.Enviar(context.Background(), MensagemEmail{
		Para: "bia@exemplo.com", Assunto: "Link SMTP", Texto: "Oi Bia",
	}); err != nil {
		t.Fatalf("Enviar smtp: %v", err)
	}
	select {
	case dados := <-recebido:
		if !strings.Contains(dados, "Subject: Link SMTP") || !strings.Contains(dados, "Oi Bia") {
			t.Fatalf("payload SMTP inesperado: %s", dados)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout esperando envio SMTP local")
	}
}

func novoServidorTesteComEmail(t *testing.T) (*servidorTeste, *enviadorFake) {
	t.Helper()
	fake := &enviadorFake{}
	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: time.Now().UnixMilli(), Sorte: jogo.CriarSorteio(1)})
	povo := jogo.NewMoradores(mundo, banco, 0)

	var srv *Servidor
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		srv.handler(w, r)
	}))
	t.Cleanup(ts.Close)

	srv = NewServidor(mundo, banco, povo, Config{
		Host:          "127.0.0.1",
		Porta:         0,
		URLPublica:    ts.URL,
		EnviadorEmail: fake,
	})
	t.Cleanup(func() {
		srv.Parar()
		srv.rede.Fechar()
		banco.Fechar()
	})
	return &servidorTeste{t: t, srv: srv, http: ts}, fake
}

func TestEmailVerificadoERecuperacaoSenhaFluxoCompleto(t *testing.T) {
	st, fake := novoServidorTesteComEmail(t)
	org := st.http.URL

	// 1. Provedores indicam email=true e página /recuperar serve normalmente.
	resp, raw := st.req("GET", "/api/auth/provedores", nil, nil)
	if resp.StatusCode != 200 || !strings.Contains(string(raw), `"email":true`) {
		t.Fatalf("provedores: %d %s", resp.StatusCode, raw)
	}
	if rPag, bPag := st.req("GET", "/recuperar", nil, nil); rPag.StatusCode != 200 || !strings.Contains(string(bPag), "recuperar.js") {
		t.Fatalf("/recuperar: %d", rPag.StatusCode)
	}
	if rJS, _ := st.req("GET", "/recuperar.js", nil, nil); rJS.StatusCode != 200 {
		t.Fatalf("/recuperar.js: %d", rJS.StatusCode)
	}

	// 2. Cria conta + chave MCP + aba WebSocket aberta.
	rReg, bReg := st.req("POST", "/api/registrar", map[string]any{
		"nome": "ClaraRec", "senha": "senha inicial clara 2026", "cookie": true,
	}, map[string]string{"Origin": org})
	if rReg.StatusCode != 200 {
		t.Fatalf("registrar: %d %s", rReg.StatusCode, bReg)
	}
	cookieClara := strings.SplitN(rReg.Header.Get("Set-Cookie"), ";", 2)[0]
	rCh, bCh := st.req("POST", "/api/chave", map[string]any{}, map[string]string{"Origin": org, "Cookie": cookieClara})
	if rCh.StatusCode != 200 {
		t.Fatalf("chave: %d %s", rCh.StatusCode, bCh)
	}
	var mCh map[string]string
	_ = json.Unmarshal(bCh, &mCh)
	chaveMCP := mCh["chave"]

	ws := dialWSComCookie(t, org, org, cookieClara, "")

	// 3. Vincular e-mail exige senha atual para conta com senha.
	if rSemS, _ := st.req("POST", "/api/conta/email/iniciar", map[string]any{"email": "clara@exemplo.com"}, map[string]string{"Origin": org, "Cookie": cookieClara}); rSemS.StatusCode != 400 {
		t.Fatalf("sem senhaAtual deveria dar 400, deu %d", rSemS.StatusCode)
	}
	if rErrS, _ := st.req("POST", "/api/conta/email/iniciar", map[string]any{"email": "clara@exemplo.com", "senhaAtual": "errada errada"}, map[string]string{"Origin": org, "Cookie": cookieClara}); rErrS.StatusCode != 401 {
		t.Fatalf("senhaAtual errada deveria dar 401, deu %d", rErrS.StatusCode)
	}

	antesVer := fake.total()
	rIni, bIni := st.req("POST", "/api/conta/email/iniciar", map[string]any{
		"email": "Clara@Exemplo.COM", "senhaAtual": "senha inicial clara 2026",
	}, map[string]string{"Origin": org, "Cookie": cookieClara})
	if rIni.StatusCode != 200 {
		t.Fatalf("iniciar verificação de e-mail: %d %s", rIni.StatusCode, bIni)
	}
	msgVer := fake.esperarNovo(t, antesVer)
	if msgVer.Para != "clara@exemplo.com" {
		t.Fatalf("e-mail de verificação não enviado: %+v", msgVer)
	}
	tokVer := extrairTokenDoLink(msgVer.Texto, "/recuperar#verificar=")
	if tokVer == "" {
		t.Fatalf("token de verificação ausente no corpo: %s", msgVer.Texto)
	}

	// Confirmar e-mail.
	rConf, bConf := st.req("POST", "/api/conta/email/confirmar", map[string]any{"token": tokVer}, map[string]string{"Origin": org})
	if rConf.StatusCode != 200 || !strings.Contains(string(bConf), `"clara@exemplo.com"`) {
		t.Fatalf("confirmar e-mail: %d %s", rConf.StatusCode, bConf)
	}
	// Reuso devolve 410.
	if rReuso, _ := st.req("POST", "/api/conta/email/confirmar", map[string]any{"token": tokVer}, map[string]string{"Origin": org}); rReuso.StatusCode != 410 {
		t.Fatalf("reuso de verificação deveria dar 410, deu %d", rReuso.StatusCode)
	}

	// 4. Pedido de recuperação para conta inexistente devolve 200 neutro e NÃO envia e-mail.
	antes := fake.total()
	rNeutro, bNeutro := st.req("POST", "/api/recuperar/pedir", map[string]any{"identificador": "naoexiste@exemplo.com"}, map[string]string{"Origin": org})
	if rNeutro.StatusCode != 200 || fake.total() != antes {
		t.Fatalf("pedido neutro: status=%d body=%s emails=%d/%d", rNeutro.StatusCode, bNeutro, fake.total(), antes)
	}

	// Pedido de recuperação pelo nome do personagem envia link para o e-mail verificado.
	antesRec := fake.total()
	rPed, bPed := st.req("POST", "/api/recuperar/pedir", map[string]any{"identificador": "ClaraRec"}, map[string]string{"Origin": org})
	if rPed.StatusCode != 200 {
		t.Fatalf("pedir recuperação: %d %s", rPed.StatusCode, bPed)
	}
	msgRec := fake.esperarNovo(t, antesRec)
	tokRec := extrairTokenDoLink(msgRec.Texto, "/recuperar#redefinir=")
	if tokRec == "" || msgRec.Para != "clara@exemplo.com" {
		t.Fatalf("e-mail de recuperação inválido: %+v", msgRec)
	}

	// 5. Senha fraca devolve 400 SEM queimar o link de recuperação.
	if rFraca, _ := st.req("POST", "/api/recuperar/redefinir", map[string]any{"token": tokRec, "novaSenha": "12345678"}, map[string]string{"Origin": org}); rFraca.StatusCode != 400 {
		t.Fatalf("senha fraca deveria dar 400, deu %d", rFraca.StatusCode)
	}

	// Redefinição válida troca a senha, derruba sessão, WebSocket, chave MCP e tokens OAuth imediatamente.
	rRed, bRed := st.req("POST", "/api/recuperar/redefinir", map[string]any{"token": tokRec, "novaSenha": "nova senha forte da clara"}, map[string]string{"Origin": org})
	if rRed.StatusCode != 200 || !strings.Contains(string(bRed), `"ClaraRec"`) {
		t.Fatalf("redefinir senha: %d %s", rRed.StatusCode, bRed)
	}
	if !esperarTipoWS(t, ws, "sessao_invalida", 3*time.Second) {
		t.Fatal("WebSocket antigo deveria ter recebido sessao_invalida imediatamente")
	}
	if rReusoRec, _ := st.req("POST", "/api/recuperar/redefinir", map[string]any{"token": tokRec, "novaSenha": "outra senha qualquer 99"}, map[string]string{"Origin": org}); rReusoRec.StatusCode != 410 {
		t.Fatalf("reuso de recuperação deveria dar 410, deu %d", rReusoRec.StatusCode)
	}
	if _, okCh := st.srv.banco.ContaDaChave(chaveMCP); okCh {
		t.Fatal("chave MCP deveria ser revogada pela recuperação de senha")
	}
	// Login com nova senha funciona; senha antiga falha.
	if rAnt, _ := st.req("POST", "/api/entrar", map[string]any{"nome": "ClaraRec", "senha": "senha inicial clara 2026"}, map[string]string{"Origin": org}); rAnt.StatusCode != 401 {
		t.Fatalf("senha antiga deveria falhar: %d", rAnt.StatusCode)
	}
	rNova, _ := st.req("POST", "/api/entrar", map[string]any{"nome": "ClaraRec", "senha": "nova senha forte da clara", "cookie": true}, map[string]string{"Origin": org})
	if rNova.StatusCode != 200 {
		t.Fatalf("login com nova senha falhou: %d", rNova.StatusCode)
	}
	cookieNovo := strings.SplitN(rNova.Header.Get("Set-Cookie"), ";", 2)[0]

	// 6. Remover e-mail de recuperação exige senha atual e limpa o endereço.
	if rRem, _ := st.req("POST", "/api/conta/email/remover", map[string]any{"senhaAtual": "nova senha forte da clara"}, map[string]string{"Origin": org, "Cookie": cookieNovo}); rRem.StatusCode != 200 {
		t.Fatalf("remover e-mail falhou: %d", rRem.StatusCode)
	}
	rAc, bAc := st.req("GET", "/api/conta/acesso", nil, map[string]string{"Cookie": cookieNovo})
	if rAc.StatusCode != 200 || !strings.Contains(string(bAc), `"email":""`) {
		t.Fatalf("acesso após remover e-mail inesperado: %d %s", rAc.StatusCode, bAc)
	}
}
