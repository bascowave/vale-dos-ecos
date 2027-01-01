// Vale dos Ecos — ponto de entrada do servidor.
// Uso: go run ./cmd/vale-dos-ecos   (ou o binário vale-dos-ecos)
//
// Ambiente: PORT (3737), HOST (127.0.0.1), DATABASE_URL (PostgreSQL em produção;
// sobrepõe BANCO), BANCO (dados/vale.db, ":memory:" em memória),
// MORADORES (10), LIMITE_CONTAS (20), PROXY=1 (confia em X-Forwarded-For),
// PROXY_SEGREDO (opcional, >= 16 caracteres; autentica X-Vale-Client-IP enviado pela borda, ex.: Cloudflare Pages),
// URL_PUBLICA (endereço https público; liga OAuth), OAUTH_HOSTS (hosts extras no redirect_uri),
// HTTP_NA_REDE=1 (só rede de teste), SENHA_SCRYPT (manter|apagar, padrão manter),
// HIBP_ATIVO (1|0, padrão 1; desliga a consulta de senhas vazadas em ambientes isolados),
// MFA_ENCRYPTION_KEYS / MFA_ENCRYPTION_ACTIVE (cofre AES-256-GCM para segredos TOTP; opcional até ativar MFA),
// GOOGLE_CLIENT_ID e GOOGLE_CLIENT_SECRET (opcionais; ligam o login com Google OIDC),
// EMAIL_REMETENTE e EMAIL_BREVO_API_KEY (ou BREVO_API_KEY), EMAIL_RESEND_API_KEY ou EMAIL_SMTP_HOST
// (opcionais; ligam e-mail verificado e recuperação com fallback automático; EMAIL_PROVEDOR ordena/restringe),
// MASMORRAS=1 (abre as entradas das masmorras: Covil das Raízes, Cofre das Cinzas e Mina Congelada),
// COVIL=1 (o mesmo, com nível e equipamento emprestados; só em 127.0.0.1, com banco próprio),
// MODERADORES (contas que enxergam o vale inteiro, separadas por vírgula),
// CODIGO_FONTE (endereço para /codigo, exigido pela AGPL).
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	"github.com/bascowave/vale-dos-ecos/internal/transporte"
)

func executarHealthcheck(endereco string) error {
	cli := &http.Client{Timeout: 3 * time.Second}
	resp, err := cli.Get(endereco)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthcheck respondeu HTTP %d", resp.StatusCode)
	}
	return nil
}

func envInt(nome string, padrao int) int {
	if v := os.Getenv(nome); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return padrao
}

func envBoolPadrao(nome string, padrao bool) bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv(nome)))
	if v == "" {
		return padrao
	}
	switch v {
	case "0", "false", "nao", "não", "off":
		return false
	case "1", "true", "sim", "on":
		return true
	default:
		return padrao
	}
}

const minTamProxySegredo = 16

func lerProxySegredo(getenv func(string) string) (string, error) {
	v := strings.TrimSpace(getenv("PROXY_SEGREDO"))
	if v == "" {
		return "", nil
	}
	if strings.ContainsAny(v, "\r\n") {
		return "", fmt.Errorf("PROXY_SEGREDO não pode conter quebras de linha.")
	}
	if len(v) < minTamProxySegredo {
		return "", fmt.Errorf("PROXY_SEGREDO precisa ter pelo menos %d caracteres (gere um com: go run ./cmd/copia-cifrada chave).", minTamProxySegredo)
	}
	return v, nil
}

func prepararCofreMFA(banco *jogo.Banco, getenv func(string) string) (*jogo.Cofre, int, error) {
	cofre, err := jogo.CofreMFADoAmbiente(getenv)
	if err != nil {
		return nil, 0, err
	}
	if cofre == nil {
		ativos, err := banco.ContasComMFAAtivo()
		if err != nil {
			return nil, 0, fmt.Errorf("não foi possível verificar se há contas com MFA ativo: %w", err)
		}
		if ativos > 0 {
			return nil, 0, fmt.Errorf("há %d conta(s) com MFA ativo no banco; defina MFA_ENCRYPTION_KEYS e MFA_ENCRYPTION_ACTIVE para iniciar o servidor", ativos)
		}
		if _, err := banco.LimparMFAPendentesExpirados(0); err != nil {
			return nil, 0, fmt.Errorf("não foi possível limpar cadastros MFA pendentes expirados: %w", err)
		}
		return nil, 0, nil
	}
	recifrados, err := banco.RotacionarCofreMFA(cofre)
	if err != nil {
		return nil, 0, err
	}
	return cofre, recifrados, nil
}

func lerConfigEmail(getenv func(string) string) transporte.ConfigEmail {
	brevoKey := strings.TrimSpace(getenv("EMAIL_BREVO_API_KEY"))
	if brevoKey == "" {
		brevoKey = strings.TrimSpace(getenv("BREVO_API_KEY"))
	}
	portaSMTP := 587
	if v := strings.TrimSpace(getenv("EMAIL_SMTP_PORT")); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			portaSMTP = n
		}
	}
	return transporte.ConfigEmail{
		Remetente:    getenv("EMAIL_REMETENTE"),
		Provedor:     getenv("EMAIL_PROVEDOR"),
		BrevoAPIKey:  brevoKey,
		BrevoURL:     getenv("EMAIL_BREVO_URL"),
		ResendAPIKey: getenv("EMAIL_RESEND_API_KEY"),
		ResendURL:    getenv("EMAIL_RESEND_URL"),
		SMTPHost:     getenv("EMAIL_SMTP_HOST"),
		SMTPPort:     portaSMTP,
		SMTPUser:     getenv("EMAIL_SMTP_USER"),
		SMTPPass:     getenv("EMAIL_SMTP_PASS"),
		SMTPTLS:      getenv("EMAIL_SMTP_TLS"),
	}
}

func main() {
	porta := envInt("PORT", 3737)
	if len(os.Args) > 1 && (os.Args[1] == "-healthcheck" || os.Args[1] == "--healthcheck") {
		if err := executarHealthcheck(fmt.Sprintf("http://127.0.0.1:%d/api/estado", porta)); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	host := os.Getenv("HOST")
	if host == "" {
		host = "127.0.0.1"
	}
	proxySegredo, err := lerProxySegredo(os.Getenv)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	covil := os.Getenv("COVIL") == "1"
	if covil && host != "127.0.0.1" && host != "localhost" || covil && (os.Getenv("PROXY") == "1" || proxySegredo != "" || os.Getenv("URL_PUBLICA") != "") {
		fmt.Fprintln(os.Stderr, "COVIL=1 é só para teste: entrega equipamento e nível de graça. Use HOST=127.0.0.1, sem PROXY, PROXY_SEGREDO nem URL_PUBLICA.")
		os.Exit(1)
	}
	arquivo := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if arquivo == "" || covil {
		arquivo = os.Getenv("BANCO")
	}
	if arquivo == "" {
		arquivo = filepath.Join("dados", "vale.db")
		if covil {
			arquivo = filepath.Join("dados", "covil-teste.db") // nunca o banco do jogo
		}
	}
	moradores := envInt("MORADORES", 10)
	limiteContas := envInt("LIMITE_CONTAS", 20)
	limiteCadastroHora := envInt("LIMITE_CADASTRO_HORA", 3)
	limiteCadastroDia := envInt("LIMITE_CADASTRO_DIA", 5)
	codigoFonte := os.Getenv("CODIGO_FONTE")
	if codigoFonte == "" {
		codigoFonte = "https://github.com/bascowave/vale-dos-ecos"
	}
	u, err := url.Parse(codigoFonte)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		fmt.Fprintln(os.Stderr, "CODIGO_FONTE precisa ser um endereço http ou https.")
		os.Exit(1)
	}

	senhaScrypt := os.Getenv("SENHA_SCRYPT")
	if senhaScrypt == "" {
		senhaScrypt = "manter"
	}
	if senhaScrypt != "manter" && senhaScrypt != "apagar" {
		fmt.Fprintln(os.Stderr, "SENHA_SCRYPT é 'manter' ou 'apagar'.")
		os.Exit(1)
	}
	var oauthHosts []string
	for _, h := range strings.Split(os.Getenv("OAUTH_HOSTS"), ",") {
		if h = strings.TrimSpace(h); h != "" {
			oauthHosts = append(oauthHosts, h)
		}
	}

	if arquivo != ":memory:" && !jogo.EhPostgres(arquivo) {
		if err := os.MkdirAll(filepath.Dir(arquivo), 0o750); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	banco, err := jogo.AbrirOpcoes(arquivo, senhaScrypt == "manter")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if banco.EhPostgres() {
		fmt.Printf("Banco: PostgreSQL (%s)\n", jogo.MascararDSN(arquivo))
	} else {
		fmt.Printf("Banco: SQLite (%s)\n", arquivo)
	}
	if antigas := banco.SenhasAntigas(); antigas > 0 {
		fmt.Printf("Senhas ainda no formato antigo (scrypt): %d\n", antigas)
	}
	cofreMFA, recifradosMFA, err := prepararCofreMFA(banco, os.Getenv)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if recifradosMFA > 0 {
		fmt.Printf("Segredos MFA recifrados para a chave %s: %d\n", cofreMFA.Ativa(), recifradosMFA)
	}
	faseConq, err := jogo.LerFase(os.Getenv("CONQUISTAS"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// Os níveis mais caros vêm junto com o fôlego. A conversão das fichas vem antes de o mundo abrir.
	folego := os.Getenv("FOLEGO") == "1"
	convertidas, err := banco.UsarCurva(folego)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if convertidas > 0 {
		fmt.Printf("Fichas com a experiência convertida para a curva %s: %d\n", map[bool]string{true: "do fôlego", false: "de sempre"}[folego], convertidas)
	}
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{
		Agora:      time.Now().UnixMilli(),
		Eventos:    os.Getenv("EVENTOS") == "1",
		Masmorras:  os.Getenv("MASMORRAS") == "1",
		Covil:      covil,
		Conquistas: faseConq,
		Folego:     folego,
	})
	if nomes := strings.TrimSpace(os.Getenv("MODERADORES")); nomes != "" {
		moderacao, faltam := jogo.NewModeracao(mundo, strings.Split(nomes, ","))
		mundo.Moderacao = moderacao
		for _, n := range faltam {
			fmt.Fprintf(os.Stderr, "MODERADORES: não existe conta com o nome %q; ninguém ganhou esse cargo.\n", n)
		}
	}
	povo := jogo.NewMoradores(mundo, banco, moradores)

	cfgEmail := lerConfigEmail(os.Getenv)
	envEmail, err := transporte.NewEnviadorEmail(cfgEmail)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if envEmail != nil {
		fmt.Printf("E-mail transacional: %s\n", transporte.DescreverEnviadorEmail(envEmail))
		if strings.TrimSpace(os.Getenv("URL_PUBLICA")) == "" && host != "127.0.0.1" && host != "localhost" && host != "::1" {
			fmt.Fprintln(os.Stderr, "Aviso: envio de e-mail configurado, mas URL_PUBLICA está vazia; links de verificação e recuperação ficarão desativados até definir URL_PUBLICA.")
		}
	}

	cfgApple := transporte.ConfigApple{
		ClientID:      os.Getenv("APPLE_CLIENT_ID"),
		TeamID:        os.Getenv("APPLE_TEAM_ID"),
		KeyID:         os.Getenv("APPLE_KEY_ID"),
		PrivateKeyPEM: os.Getenv("APPLE_PRIVATE_KEY"),
	}
	cliApple, err := transporte.NewClienteApple(cfgApple)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	cfg := transporte.Config{
		Host:               host,
		Porta:              porta,
		CodigoFonte:        codigoFonte,
		Proxy:              os.Getenv("PROXY") == "1",
		ProxySegredo:       proxySegredo,
		LimiteContas:       limiteContas,
		LimiteCadastroHora: limiteCadastroHora,
		LimiteCadastroDia:  limiteCadastroDia,
		URLPublica:         os.Getenv("URL_PUBLICA"),
		OAuthHosts:         oauthHosts,
		HTTPNaRede:         os.Getenv("HTTP_NA_REDE") == "1",
		HIBPAtivo:          envBoolPadrao("HIBP_ATIVO", true),
		CofreMFA:           cofreMFA,
		Google: transporte.ConfigGoogle{
			ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
			ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		},
		ClienteApple:  cliApple,
		EnviadorEmail: envEmail,
	}
	srv := transporte.NewServidor(mundo, banco, povo, cfg)
	if err := srv.RodarSinais(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
