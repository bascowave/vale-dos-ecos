package transporte

// Camada de envio de e-mail transacional em Go stdlib pura, configurável por ambiente:
// suporta API HTTP da Resend (EMAIL_RESEND_API_KEY) ou SMTP com TLS/STARTTLS (EMAIL_SMTP_HOST).
// Sem credenciais configuradas, fica desativada com segurança.

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	resendURLPadrao = "https://api.resend.com/emails"
	emailTimeout    = 8 * time.Second
)

// MensagemEmail representa um e-mail transacional a enviar.
type MensagemEmail struct {
	Para    string
	Assunto string
	Texto   string
}

// EnviadorEmail abstrai o provedor transacional (Resend HTTP, SMTP ou fake em testes).
type EnviadorEmail interface {
	Enviar(ctx context.Context, msg MensagemEmail) error
}

// ConfigEmail reúne as opções de envio vindas das variáveis de ambiente.
type ConfigEmail struct {
	Remetente    string // EMAIL_REMETENTE (ex.: "Vale dos Ecos <nao-responder@valedosecos.com.br>")
	ResendAPIKey string // EMAIL_RESEND_API_KEY
	ResendURL    string // EMAIL_RESEND_URL (opcional, padrão https://api.resend.com/emails)
	SMTPHost     string // EMAIL_SMTP_HOST
	SMTPPort     int    // EMAIL_SMTP_PORT (padrão 587)
	SMTPUser     string // EMAIL_SMTP_USER
	SMTPPass     string // EMAIL_SMTP_PASS
	SMTPTLS      string // EMAIL_SMTP_TLS: "starttls" (padrão), "tls" ou "nenhum"
	HTTPClient   *http.Client
}

func contemQuebra(s string) bool {
	return strings.ContainsAny(s, "\r\n\x00")
}

func validarDestinatarioEmail(para string) (string, error) {
	p := strings.TrimSpace(para)
	if p == "" || contemQuebra(p) || strings.ContainsAny(p, ",;") {
		return "", errors.New("email: destinatário inválido")
	}
	addr, err := mail.ParseAddress(p)
	if err != nil || addr == nil || addr.Address == "" || addr.Address != p || contemQuebra(addr.Address) {
		return "", errors.New("email: destinatário inválido")
	}
	return addr.Address, nil
}

func validarURLEndpointEmail(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" || contemQuebra(s) {
		return "", errors.New("email: URL do provedor inválida")
	}
	u, err := url.Parse(s)
	if err != nil || !strings.EqualFold(u.Scheme, "https") || u.Host == "" || u.Hostname() == "" || u.User != nil {
		return "", errors.New("email: URL do provedor deve usar https://")
	}
	return u.String(), nil
}

// NewEnviadorEmail cria o enviador configurado. Devolve (nil, nil) quando o envio não está habilitado.
func NewEnviadorEmail(cfg ConfigEmail) (EnviadorEmail, error) {
	rem := strings.TrimSpace(cfg.Remetente)
	resendKey := strings.TrimSpace(cfg.ResendAPIKey)
	smtpHost := strings.TrimSpace(cfg.SMTPHost)
	if resendKey == "" && smtpHost == "" {
		return nil, nil
	}
	if rem == "" {
		return nil, errors.New("email: EMAIL_REMETENTE é obrigatório quando o envio de e-mail está configurado")
	}
	if contemQuebra(rem) {
		return nil, errors.New("email: EMAIL_REMETENTE inválido")
	}
	addr, err := mail.ParseAddress(rem)
	if err != nil || addr == nil || addr.Address == "" {
		return nil, errors.New("email: EMAIL_REMETENTE inválido")
	}
	if resendKey != "" {
		endpoint := strings.TrimSpace(cfg.ResendURL)
		if endpoint == "" {
			endpoint = resendURLPadrao
		}
		endpoint, err = validarURLEndpointEmail(endpoint)
		if err != nil {
			return nil, err
		}
		cli := &http.Client{Timeout: emailTimeout}
		if cfg.HTTPClient != nil {
			copia := *cfg.HTTPClient
			if copia.Timeout <= 0 {
				copia.Timeout = emailTimeout
			}
			cli = &copia
		}
		cli.CheckRedirect = func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}
		return &enviadorResend{
			remetente: rem,
			apiKey:    resendKey,
			url:       endpoint,
			http:      cli,
		}, nil
	}
	porta := cfg.SMTPPort
	if porta <= 0 {
		porta = 587
	}
	modoTLS := strings.ToLower(strings.TrimSpace(cfg.SMTPTLS))
	if modoTLS == "" {
		if porta == 465 {
			modoTLS = "tls"
		} else {
			modoTLS = "starttls"
		}
	}
	if modoTLS != "starttls" && modoTLS != "tls" && modoTLS != "nenhum" {
		return nil, fmt.Errorf("email: EMAIL_SMTP_TLS inválido (%q); use starttls, tls ou nenhum", modoTLS)
	}
	return &enviadorSMTP{
		remetenteCab:  rem,
		remetenteAddr: addr.Address,
		host:          smtpHost,
		porta:         porta,
		usuario:       cfg.SMTPUser,
		senha:         cfg.SMTPPass,
		modoTLS:       modoTLS,
	}, nil
}

type enviadorResend struct {
	remetente string
	apiKey    string
	url       string
	http      *http.Client
}

func (e *enviadorResend) Enviar(ctx context.Context, msg MensagemEmail) error {
	dest, err := validarDestinatarioEmail(msg.Para)
	if err != nil || contemQuebra(msg.Assunto) || contemQuebra(e.remetente) {
		return errors.New("email: cabeçalho inválido")
	}
	corpo, err := json.Marshal(map[string]any{
		"from":    e.remetente,
		"to":      []string{dest},
		"subject": msg.Assunto,
		"text":    msg.Texto,
	})
	if err != nil {
		return err
	}
	reqCtx, cancel := context.WithTimeout(ctx, emailTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, e.url, bytes.NewReader(corpo))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+e.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := e.http.Do(req)
	if err != nil {
		return fmt.Errorf("email resend: %w", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return fmt.Errorf("email resend: redirecionamento bloqueado (status %d)", resp.StatusCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("email resend: status %d", resp.StatusCode)
	}
	return nil
}

type enviadorSMTP struct {
	remetenteCab  string
	remetenteAddr string
	host          string
	porta         int
	usuario       string
	senha         string
	modoTLS       string
}

func (e *enviadorSMTP) Enviar(ctx context.Context, msg MensagemEmail) error {
	dest, err := validarDestinatarioEmail(msg.Para)
	if err != nil || contemQuebra(msg.Assunto) || contemQuebra(e.remetenteCab) {
		return errors.New("email: cabeçalho inválido")
	}
	endereco := net.JoinHostPort(e.host, strconv.Itoa(e.porta))
	dialer := &net.Dialer{Timeout: emailTimeout}
	tlsCfg := &tls.Config{ServerName: e.host, MinVersion: tls.VersionTLS12}

	var conn net.Conn
	if e.modoTLS == "tls" {
		td := &tls.Dialer{NetDialer: dialer, Config: tlsCfg}
		conn, err = td.DialContext(ctx, "tcp", endereco)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", endereco)
	}
	if err != nil {
		return fmt.Errorf("email smtp conectar: %w", err)
	}
	_ = conn.SetDeadline(time.Now().Add(emailTimeout))

	cli, err := smtp.NewClient(conn, e.host)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("email smtp cliente: %w", err)
	}
	defer func() { _ = cli.Close() }()

	if e.modoTLS == "starttls" {
		if ok, _ := cli.Extension("STARTTLS"); !ok {
			return errors.New("email smtp: servidor não oferece STARTTLS")
		}
		if err := cli.StartTLS(tlsCfg); err != nil {
			return fmt.Errorf("email smtp starttls: %w", err)
		}
	}
	if e.usuario != "" {
		auth := smtp.PlainAuth("", e.usuario, e.senha, e.host)
		if err := cli.Auth(auth); err != nil {
			return fmt.Errorf("email smtp autenticar: %w", err)
		}
	}
	if err := cli.Mail(e.remetenteAddr); err != nil {
		return fmt.Errorf("email smtp MAIL FROM: %w", err)
	}
	if err := cli.Rcpt(dest); err != nil {
		return fmt.Errorf("email smtp RCPT TO: %w", err)
	}
	w, err := cli.Data()
	if err != nil {
		return fmt.Errorf("email smtp DATA: %w", err)
	}
	textoNorm := strings.ReplaceAll(strings.ReplaceAll(msg.Texto, "\r\n", "\n"), "\n", "\r\n")
	payload := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s\r\n",
		e.remetenteCab, dest, msg.Assunto, textoNorm)
	if _, err := w.Write([]byte(payload)); err != nil {
		_ = w.Close()
		return fmt.Errorf("email smtp escrever: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("email smtp finalizar: %w", err)
	}
	_ = cli.Quit()
	return nil
}

// MontarEmailVerificacao cria a mensagem de confirmação de e-mail opcional da conta.
func MontarEmailVerificacao(nome, para, link string) MensagemEmail {
	return MensagemEmail{
		Para:    para,
		Assunto: "Confirme seu e-mail no Vale dos Ecos",
		Texto: fmt.Sprintf(
			"Olá, %s.\n\nUse o link abaixo em até 30 minutos para confirmar este e-mail como endereço de recuperação da sua conta no Vale dos Ecos:\n\n%s\n\nSe você não pediu isso, basta ignorar esta mensagem.",
			nome, link,
		),
	}
}

// MontarEmailRecuperacao cria a mensagem com link de uso único para redefinir a senha.
func MontarEmailRecuperacao(nome, para, link string) MensagemEmail {
	return MensagemEmail{
		Para:    para,
		Assunto: "Recuperar acesso no Vale dos Ecos",
		Texto: fmt.Sprintf(
			"Olá, %s.\n\nRecebemos um pedido para redefinir a senha do seu personagem no Vale dos Ecos. Abra o link abaixo em até 15 minutos (ele vale uma única vez):\n\n%s\n\nAo redefinir a senha, as sessões abertas em navegadores, a chave do agente e os aplicativos conectados são desligados na hora; depois é preciso conectar o agente de novo. Se você não pediu isso, ignore esta mensagem e sua senha continuará igual.",
			nome, link,
		),
	}
}

// MontarEmailAlertaSeguranca cria um aviso automático para eventos críticos da conta.
func MontarEmailAlertaSeguranca(nome, para, tituloEvento, detalhe string) MensagemEmail {
	assunto := strings.NewReplacer("\r", " ", "\n", " ", "\x00", "").Replace("Aviso de segurança: " + tituloEvento + " · Vale dos Ecos")
	extra := ""
	if d := strings.TrimSpace(detalhe); d != "" {
		extra = "\nDetalhe: " + d
	}
	return MensagemEmail{
		Para:    para,
		Assunto: assunto,
		Texto: fmt.Sprintf(
			"Olá, %s.\n\nRegistramos uma alteração de segurança na sua conta do Vale dos Ecos:\nEvento: %s%s\n\nSe foi você, não é preciso fazer nada. Se você não reconhece essa ação, troque sua senha imediatamente, revogue as outras sessões em Perfil → Segurança da conta e confira suas chaves de agente e contas vinculadas.",
			nome, tituloEvento, extra,
		),
	}
}
