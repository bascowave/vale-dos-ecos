package transporte

// Camada de envio de e-mail transacional em Go stdlib pura, configurável por ambiente:
// suporta API HTTP v3 da Brevo (EMAIL_BREVO_API_KEY ou BREVO_API_KEY), API HTTP da Resend
// (EMAIL_RESEND_API_KEY) e SMTP com TLS/STARTTLS (EMAIL_SMTP_HOST), com fallback automático
// entre os provedores configurados (ordem padrão: brevo -> resend -> smtp, ou EMAIL_PROVEDOR).
// Sem credenciais configuradas, fica desativada com segurança.

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"mime"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	brevoURLPadrao  = "https://api.brevo.com/v3/smtp/email"
	resendURLPadrao = "https://api.resend.com/emails"
	emailTimeout    = 8 * time.Second
)

// MensagemEmail representa um e-mail transacional a enviar.
type MensagemEmail struct {
	Para    string
	Assunto string
	Texto   string
	HTML    string // opcional; versão HTML escapada gerada por MontarEmailVerificacao/MontarEmailRecuperacao/MontarEmailAlertaSeguranca
	Tag     string // opcional; etiqueta transacional (ex.: "verificacao", "recuperacao", "seguranca")
}

// EnviadorEmail abstrai o provedor transacional (Brevo HTTP v3, Resend HTTP, SMTP, fallback ou fake em testes).
type EnviadorEmail interface {
	Enviar(ctx context.Context, msg MensagemEmail) error
}

type enviadorNomeado interface {
	EnviadorEmail
	nomeProvedor() string
}

// ConfigEmail reúne as opções de envio vindas das variáveis de ambiente.
type ConfigEmail struct {
	Remetente    string // EMAIL_REMETENTE (ex.: "Vale dos Ecos <nao-responder@valedosecos.com>")
	Provedor     string // EMAIL_PROVEDOR (opcional; ex.: "brevo", "brevo,resend", "brevo,smtp")
	BrevoAPIKey  string // EMAIL_BREVO_API_KEY (ou fallback BREVO_API_KEY)
	BrevoURL     string // EMAIL_BREVO_URL (opcional, exige https://; padrão https://api.brevo.com/v3/smtp/email)
	ResendAPIKey string // EMAIL_RESEND_API_KEY
	ResendURL    string // EMAIL_RESEND_URL (opcional, exige https://; padrão https://api.resend.com/emails)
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
	if contemQuebra(para) {
		return "", errors.New("email: destinatário inválido")
	}
	p := strings.TrimSpace(para)
	if p == "" || strings.ContainsAny(p, ",;") {
		return "", errors.New("email: destinatário inválido")
	}
	addr, err := mail.ParseAddress(p)
	if err != nil || addr == nil || addr.Address == "" || addr.Address != p || contemQuebra(addr.Address) {
		return "", errors.New("email: destinatário inválido")
	}
	return addr.Address, nil
}

func validarMensagemEmail(msg MensagemEmail) (string, error) {
	dest, err := validarDestinatarioEmail(msg.Para)
	if err != nil || contemQuebra(msg.Assunto) || contemQuebra(msg.Tag) {
		return "", errors.New("email: cabeçalho inválido")
	}
	return dest, nil
}

// DescreverEnviadorEmail resume os provedores ativos para log de inicialização (sem segredos).
func DescreverEnviadorEmail(env EnviadorEmail) string {
	if env == nil {
		return "desligado"
	}
	if fb, ok := env.(*enviadorFallback); ok && len(fb.lista) > 0 {
		nomes := make([]string, 0, len(fb.lista))
		for _, p := range fb.lista {
			nomes = append(nomes, p.nomeProvedor())
		}
		if len(nomes) == 1 {
			return nomes[0]
		}
		return fmt.Sprintf("%s (fallback: %s)", nomes[0], strings.Join(nomes[1:], ", "))
	}
	if n, ok := env.(enviadorNomeado); ok {
		return n.nomeProvedor()
	}
	return "personalizado"
}

func resolverOrdemProvedores(cfg ConfigEmail) ([]string, bool, error) {
	raw := strings.TrimSpace(cfg.Provedor)
	if raw != "" {
		partes := strings.Split(raw, ",")
		ordem := make([]string, 0, len(partes))
		vistos := map[string]bool{}
		for _, p := range partes {
			nome := strings.ToLower(strings.TrimSpace(p))
			if nome == "" {
				continue
			}
			switch nome {
			case "brevo", "resend", "smtp":
			default:
				return nil, true, fmt.Errorf("email: EMAIL_PROVEDOR inválido (%q); use brevo, resend ou smtp", nome)
			}
			if !vistos[nome] {
				vistos[nome] = true
				ordem = append(ordem, nome)
			}
		}
		if len(ordem) == 0 {
			return nil, true, errors.New("email: EMAIL_PROVEDOR inválido; informe brevo, resend ou smtp")
		}
		return ordem, true, nil
	}

	var ordem []string
	if strings.TrimSpace(cfg.BrevoAPIKey) != "" {
		ordem = append(ordem, "brevo")
	}
	if strings.TrimSpace(cfg.ResendAPIKey) != "" {
		ordem = append(ordem, "resend")
	}
	if strings.TrimSpace(cfg.SMTPHost) != "" {
		ordem = append(ordem, "smtp")
	}
	return ordem, false, nil
}

func bloquearRedirectEmail(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

func prepararHTTPClientEmail(base *http.Client) *http.Client {
	var cli http.Client
	if base != nil {
		cli = *base
	}
	if cli.Timeout <= 0 {
		cli.Timeout = emailTimeout
	}
	cli.CheckRedirect = bloquearRedirectEmail
	return &cli
}

func validarEndpointEmail(variavel, bruto, padrao string) (string, error) {
	if strings.ContainsAny(bruto, "\r\n\x00") {
		return "", fmt.Errorf("email: %s inválida (caractere de controle não permitido)", variavel)
	}
	endpoint := strings.TrimSpace(bruto)
	if endpoint == "" {
		endpoint = padrao
	}
	u, err := url.Parse(endpoint)
	if err != nil {
		return "", fmt.Errorf("email: %s inválida", variavel)
	}
	if !strings.EqualFold(u.Scheme, "https") {
		return "", fmt.Errorf("email: %s deve usar esquema https://", variavel)
	}
	if u.Host == "" || u.Hostname() == "" {
		return "", fmt.Errorf("email: %s inválida (host ausente)", variavel)
	}
	if u.User != nil {
		return "", fmt.Errorf("email: %s inválida (credenciais na URL não são permitidas)", variavel)
	}
	return endpoint, nil
}

// NewEnviadorEmail cria o enviador configurado (ou cadeia com fallback automático quando há mais de um provedor).
// Devolve (nil, nil) quando o envio não está habilitado.
func NewEnviadorEmail(cfg ConfigEmail) (EnviadorEmail, error) {
	ordem, explicito, err := resolverOrdemProvedores(cfg)
	if err != nil {
		return nil, err
	}
	if len(ordem) == 0 {
		return nil, nil
	}

	rem := strings.TrimSpace(cfg.Remetente)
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

	brevoEndpoint, err := validarEndpointEmail("EMAIL_BREVO_URL", cfg.BrevoURL, brevoURLPadrao)
	if err != nil {
		return nil, err
	}
	resendEndpoint, err := validarEndpointEmail("EMAIL_RESEND_URL", cfg.ResendURL, resendURLPadrao)
	if err != nil {
		return nil, err
	}

	cliHTTP := prepararHTTPClientEmail(cfg.HTTPClient)

	lista := make([]enviadorNomeado, 0, len(ordem))
	for _, nome := range ordem {
		switch nome {
		case "brevo":
			chave := strings.TrimSpace(cfg.BrevoAPIKey)
			if chave == "" {
				if explicito {
					return nil, errors.New("email: EMAIL_PROVEDOR inclui brevo, mas EMAIL_BREVO_API_KEY (ou BREVO_API_KEY) está vazia")
				}
				continue
			}
			lista = append(lista, &enviadorBrevo{
				remetenteNome: strings.TrimSpace(addr.Name),
				remetenteAddr: addr.Address,
				apiKey:        chave,
				url:           brevoEndpoint,
				http:          cliHTTP,
			})
		case "resend":
			chave := strings.TrimSpace(cfg.ResendAPIKey)
			if chave == "" {
				if explicito {
					return nil, errors.New("email: EMAIL_PROVEDOR inclui resend, mas EMAIL_RESEND_API_KEY está vazia")
				}
				continue
			}
			lista = append(lista, &enviadorResend{
				remetente: rem,
				apiKey:    chave,
				url:       resendEndpoint,
				http:      cliHTTP,
			})
		case "smtp":
			host := strings.TrimSpace(cfg.SMTPHost)
			if host == "" {
				if explicito {
					return nil, errors.New("email: EMAIL_PROVEDOR inclui smtp, mas EMAIL_SMTP_HOST está vazio")
				}
				continue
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
			lista = append(lista, &enviadorSMTP{
				remetenteCab:  rem,
				remetenteAddr: addr.Address,
				host:          host,
				porta:         porta,
				usuario:       cfg.SMTPUser,
				senha:         cfg.SMTPPass,
				modoTLS:       modoTLS,
			})
		}
	}
	if len(lista) == 0 {
		return nil, nil
	}
	if len(lista) == 1 {
		return lista[0], nil
	}
	return &enviadorFallback{lista: lista}, nil
}

type enviadorFallback struct {
	lista []enviadorNomeado
}

func (f *enviadorFallback) nomeProvedor() string {
	return DescreverEnviadorEmail(f)
}

func (f *enviadorFallback) Enviar(ctx context.Context, msg MensagemEmail) error {
	if _, err := validarMensagemEmail(msg); err != nil {
		return err
	}
	var erros []error
	for i, env := range f.lista {
		if ctx.Err() != nil {
			erros = append(erros, ctx.Err())
			break
		}
		err := env.Enviar(ctx, msg)
		if err == nil {
			return nil
		}
		erros = append(erros, err)
		if i+1 < len(f.lista) {
			fmt.Fprintf(os.Stderr, "E-mail: falha em %s (%v); tentando fallback %s\n",
				env.nomeProvedor(), err, f.lista[i+1].nomeProvedor())
		}
	}
	return errors.Join(erros...)
}

func extrairCodigoErroJSON(corpo []byte) string {
	var parsed struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(corpo, &parsed); err != nil {
		return ""
	}
	c := strings.TrimSpace(parsed.Code)
	if c == "" || len(c) > 64 {
		return ""
	}
	for _, r := range c {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-') {
			return ""
		}
	}
	return c
}

func htmlDoEmail(msg MensagemEmail) string {
	if strings.TrimSpace(msg.HTML) != "" {
		return msg.HTML
	}
	escapado := html.EscapeString(msg.Texto)
	escapado = strings.ReplaceAll(strings.ReplaceAll(escapado, "\r\n", "\n"), "\n", "<br>")
	return "<!doctype html><html lang=\"pt-BR\"><body><p>" + escapado + "</p></body></html>"
}

type enviadorBrevo struct {
	remetenteNome string
	remetenteAddr string
	apiKey        string
	url           string
	http          *http.Client
}

func (e *enviadorBrevo) nomeProvedor() string { return "brevo" }

func (e *enviadorBrevo) Enviar(ctx context.Context, msg MensagemEmail) error {
	dest, err := validarMensagemEmail(msg)
	if err != nil {
		return err
	}
	if contemQuebra(e.remetenteAddr) || contemQuebra(e.remetenteNome) {
		return errors.New("email: cabeçalho inválido")
	}
	sender := map[string]string{"email": e.remetenteAddr}
	if e.remetenteNome != "" {
		sender["name"] = e.remetenteNome
	}
	payload := map[string]any{
		"sender":      sender,
		"to":          []map[string]string{{"email": dest}},
		"subject":     msg.Assunto,
		"textContent": msg.Texto,
		"htmlContent": htmlDoEmail(msg),
	}
	if tag := strings.TrimSpace(msg.Tag); tag != "" {
		payload["tags"] = []string{tag}
	}
	corpo, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	reqCtx, cancel := context.WithTimeout(ctx, emailTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, e.url, bytes.NewReader(corpo))
	if err != nil {
		return err
	}
	req.Header.Set("api-key", e.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := e.http.Do(req)
	if err != nil {
		return fmt.Errorf("email brevo: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return fmt.Errorf("email brevo: redirecionamento HTTP bloqueado (status %d)", resp.StatusCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if cod := extrairCodigoErroJSON(body); cod != "" {
			return fmt.Errorf("email brevo: status %d (%s)", resp.StatusCode, cod)
		}
		return fmt.Errorf("email brevo: status %d", resp.StatusCode)
	}
	return nil
}

type enviadorResend struct {
	remetente string
	apiKey    string
	url       string
	http      *http.Client
}

func (e *enviadorResend) nomeProvedor() string { return "resend" }

func (e *enviadorResend) Enviar(ctx context.Context, msg MensagemEmail) error {
	dest, err := validarMensagemEmail(msg)
	if err != nil || contemQuebra(e.remetente) {
		return errors.New("email: cabeçalho inválido")
	}
	payload := map[string]any{
		"from":    e.remetente,
		"to":      []string{dest},
		"subject": msg.Assunto,
		"text":    msg.Texto,
	}
	if strings.TrimSpace(msg.HTML) != "" {
		payload["html"] = msg.HTML
	}
	corpo, err := json.Marshal(payload)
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
		return fmt.Errorf("email resend: redirecionamento HTTP bloqueado (status %d)", resp.StatusCode)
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

func (e *enviadorSMTP) nomeProvedor() string { return "smtp" }

func (e *enviadorSMTP) Enviar(ctx context.Context, msg MensagemEmail) error {
	dest, err := validarMensagemEmail(msg)
	if err != nil {
		return err
	}
	if contemQuebra(e.remetenteCab) {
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
	assuntoCab := mime.QEncoding.Encode("utf-8", msg.Assunto)
	textoNorm := strings.ReplaceAll(strings.ReplaceAll(msg.Texto, "\r\n", "\n"), "\n", "\r\n")
	payload := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s\r\n",
		e.remetenteCab, dest, assuntoCab, textoNorm)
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

func montarEmailHTML(titulo, saudacao, intro, textoBotao, link, rodape string) string {
	t := html.EscapeString(titulo)
	s := html.EscapeString(saudacao)
	in := html.EscapeString(intro)
	btn := html.EscapeString(textoBotao)
	href := html.EscapeString(link)
	rod := html.EscapeString(rodape)
	return fmt.Sprintf(`<!doctype html>
<html lang="pt-BR">
<body style="margin:0;padding:24px;background:#f5f1ea;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;color:#2a1b33;">
  <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" style="max-width:560px;margin:0 auto;background:#ffffff;border:2px solid #2a1b33;border-radius:6px;overflow:hidden;">
    <tr>
      <td style="background:#2a1b33;color:#ffd27a;padding:18px 24px;font-size:20px;font-weight:700;">Vale dos Ecos</td>
    </tr>
    <tr>
      <td style="padding:24px;font-size:15px;line-height:1.55;">
        <h1 style="margin:0 0 12px;font-size:20px;color:#2a1b33;">%s</h1>
        <p style="margin:0 0 12px;">%s</p>
        <p style="margin:0 0 20px;">%s</p>
        <p style="margin:0 0 20px;">
          <a href="%s" style="display:inline-block;background:#2a1b33;color:#ffd27a;text-decoration:none;font-weight:700;padding:12px 20px;border-radius:4px;">%s</a>
        </p>
        <p style="margin:0 0 8px;font-size:13px;color:#5a4a63;">Se o botão não abrir, copie e cole este link no navegador:</p>
        <p style="margin:0 0 20px;font-size:13px;word-break:break-all;"><a href="%s" style="color:#2a1b33;">%s</a></p>
        <p style="margin:0;font-size:13px;color:#5a4a63;border-top:1px solid #e7dfd1;padding-top:14px;">%s</p>
      </td>
    </tr>
  </table>
</body>
</html>`, t, s, in, href, btn, href, href, rod)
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
		HTML: montarEmailHTML(
			"Confirme seu e-mail",
			fmt.Sprintf("Olá, %s.", nome),
			"Use o botão abaixo em até 30 minutos para confirmar este e-mail como endereço de recuperação da sua conta no Vale dos Ecos.",
			"Confirmar e-mail",
			link,
			"Se você não pediu isso, basta ignorar esta mensagem.",
		),
		Tag: "verificacao",
	}
}

// MontarEmailRecuperacao cria a mensagem com link de uso único para redefinir a senha.
func MontarEmailRecuperacao(nome, para, link string) MensagemEmail {
	aviso := "Ao redefinir a senha, as sessões abertas em navegadores, a chave do agente e os aplicativos conectados são desligados na hora; depois é preciso conectar o agente de novo. Se você não pediu isso, ignore esta mensagem e sua senha continuará igual."
	return MensagemEmail{
		Para:    para,
		Assunto: "Recuperar acesso no Vale dos Ecos",
		Texto: fmt.Sprintf(
			"Olá, %s.\n\nRecebemos um pedido para redefinir a senha do seu personagem no Vale dos Ecos. Abra o link abaixo em até 15 minutos (ele vale uma única vez):\n\n%s\n\n%s",
			nome, link, aviso,
		),
		HTML: montarEmailHTML(
			"Recuperar acesso",
			fmt.Sprintf("Olá, %s.", nome),
			"Recebemos um pedido para redefinir a senha do seu personagem no Vale dos Ecos. Abra o botão abaixo em até 15 minutos (ele vale uma única vez).",
			"Redefinir senha",
			link,
			aviso,
		),
		Tag: "recuperacao",
	}
}

func montarEmailAlertaHTML(titulo, saudacao, evento, detalhe, rodape string) string {
	t := html.EscapeString(titulo)
	s := html.EscapeString(saudacao)
	ev := html.EscapeString(evento)
	rod := html.EscapeString(rodape)
	blocoDetalhe := ""
	if d := strings.TrimSpace(detalhe); d != "" {
		blocoDetalhe = fmt.Sprintf(`<p style="margin:0 0 16px;padding:10px 12px;background:#f5f1ea;border-left:3px solid #2a1b33;font-size:14px;"><strong>Detalhe:</strong> %s</p>`, html.EscapeString(d))
	}
	return fmt.Sprintf(`<!doctype html>
<html lang="pt-BR">
<body style="margin:0;padding:24px;background:#f5f1ea;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;color:#2a1b33;">
  <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" style="max-width:560px;margin:0 auto;background:#ffffff;border:2px solid #2a1b33;border-radius:6px;overflow:hidden;">
    <tr>
      <td style="background:#2a1b33;color:#ffd27a;padding:18px 24px;font-size:20px;font-weight:700;">Vale dos Ecos</td>
    </tr>
    <tr>
      <td style="padding:24px;font-size:15px;line-height:1.55;">
        <h1 style="margin:0 0 12px;font-size:20px;color:#2a1b33;">%s</h1>
        <p style="margin:0 0 12px;">%s</p>
        <p style="margin:0 0 12px;">Registramos uma alteração de segurança na sua conta do Vale dos Ecos:</p>
        <p style="margin:0 0 16px;"><strong>Evento:</strong> %s</p>
        %s
        <p style="margin:0;font-size:13px;color:#5a4a63;border-top:1px solid #e7dfd1;padding-top:14px;">%s</p>
      </td>
    </tr>
  </table>
</body>
</html>`, t, s, ev, blocoDetalhe, rod)
}

// MontarEmailAlertaSeguranca cria um aviso automático para eventos críticos da conta.
func MontarEmailAlertaSeguranca(nome, para, tituloEvento, detalhe string) MensagemEmail {
	assunto := strings.NewReplacer("\r", " ", "\n", " ", "\x00", "").Replace("Aviso de segurança: " + tituloEvento + " · Vale dos Ecos")
	extra := ""
	if d := strings.TrimSpace(detalhe); d != "" {
		extra = "\nDetalhe: " + d
	}
	rodape := "Se foi você, não é preciso fazer nada. Se você não reconhece essa ação, troque sua senha imediatamente, revogue as outras sessões em Perfil → Segurança da conta e confira suas chaves de agente e contas vinculadas."
	return MensagemEmail{
		Para:    para,
		Assunto: assunto,
		Texto: fmt.Sprintf(
			"Olá, %s.\n\nRegistramos uma alteração de segurança na sua conta do Vale dos Ecos:\nEvento: %s%s\n\n%s",
			nome, tituloEvento, extra, rodape,
		),
		HTML: montarEmailAlertaHTML(
			"Aviso de segurança",
			fmt.Sprintf("Olá, %s.", nome),
			tituloEvento,
			detalhe,
			rodape,
		),
		Tag: "seguranca",
	}
}
