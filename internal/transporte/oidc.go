package transporte

// Cliente Google OIDC em Go stdlib pura: autorização com PKCE S256 + state + nonce,
// troca do código por id_token e validação criptográfica (RS256/ES256) com cache de JWKS.

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

const (
	googleAuthURLPadrao  = "https://accounts.google.com/o/oauth2/v2/auth"
	googleTokenURLPadrao = "https://oauth2.googleapis.com/token"
	googleJWKSURLPadrao  = "https://www.googleapis.com/oauth2/v3/certs"

	oidcTimeoutHTTP    = 6 * time.Second
	oidcMaxCorpo       = 256 * 1024
	jwksCachePadrao    = time.Hour
	jwksCacheMin       = 5 * time.Minute
	jwksCacheMax       = 6 * time.Hour
	jwksCooldownRefres = 30 * time.Second
	oidcToleranciaExp  = 60 * time.Second
	oidcToleranciaIat  = 5 * time.Minute
)

var googleIssuersPadrao = []string{
	"https://accounts.google.com",
	"accounts.google.com",
}

// ConfigGoogle configura o login social via Google OIDC.
// Quando ClientID ou ClientSecret está vazio, o provedor fica desativado.
type ConfigGoogle struct {
	ClientID     string
	ClientSecret string
	AuthURL      string   // opcional (testes)
	TokenURL     string   // opcional (testes)
	JWKSURL      string   // opcional (testes)
	Issuers      []string // opcional (testes)
	HTTPClient   *http.Client
	Agora        func() time.Time
}

// ClaimsOIDC traz as informações verificadas do id_token.
type ClaimsOIDC struct {
	Sujeito         string
	Email           string
	EmailVerificado bool
	Nome            string
}

// ClienteGoogleOIDC gerencia autorização, troca de código e verificação JWKS para Google OIDC.
type ClienteGoogleOIDC struct {
	clientID     string
	clientSecret string
	authURL      string
	tokenURL     string
	jwksURL      string
	issuers      map[string]bool
	http         *http.Client
	agora        func() time.Time

	jwksMu        sync.Mutex
	chaves        map[string]crypto.PublicKey
	jwksExpiraEm  time.Time
	ultimoRefresh time.Time
}

// NewClienteGoogleOIDC devolve nil se ClientID ou ClientSecret não estiver preenchido.
func NewClienteGoogleOIDC(cfg ConfigGoogle) *ClienteGoogleOIDC {
	cid := strings.TrimSpace(cfg.ClientID)
	sec := strings.TrimSpace(cfg.ClientSecret)
	if cid == "" || sec == "" {
		return nil
	}
	authURL := strings.TrimSpace(cfg.AuthURL)
	if authURL == "" {
		authURL = googleAuthURLPadrao
	}
	tokenURL := strings.TrimSpace(cfg.TokenURL)
	if tokenURL == "" {
		tokenURL = googleTokenURLPadrao
	}
	jwksURL := strings.TrimSpace(cfg.JWKSURL)
	if jwksURL == "" {
		jwksURL = googleJWKSURLPadrao
	}
	issList := cfg.Issuers
	if len(issList) == 0 {
		issList = googleIssuersPadrao
	}
	issuers := make(map[string]bool, len(issList))
	for _, s := range issList {
		s = strings.TrimSpace(s)
		if s != "" {
			issuers[s] = true
		}
	}
	cli := cfg.HTTPClient
	if cli == nil {
		cli = &http.Client{Timeout: oidcTimeoutHTTP}
	}
	agoraFn := cfg.Agora
	if agoraFn == nil {
		agoraFn = time.Now
	}
	return &ClienteGoogleOIDC{
		clientID:     cid,
		clientSecret: sec,
		authURL:      authURL,
		tokenURL:     tokenURL,
		jwksURL:      jwksURL,
		issuers:      issuers,
		http:         cli,
		agora:        agoraFn,
		chaves:       map[string]crypto.PublicKey{},
	}
}

// URLAutorizacao monta a URL de redirecionamento ao Google com PKCE S256, state e nonce.
func (g *ClienteGoogleOIDC) URLAutorizacao(redirectURI, state, nonce, codeChallenge string) string {
	q := url.Values{}
	q.Set("client_id", g.clientID)
	q.Set("redirect_uri", redirectURI)
	q.Set("response_type", "code")
	q.Set("scope", "openid email profile")
	q.Set("state", state)
	q.Set("nonce", nonce)
	q.Set("code_challenge", codeChallenge)
	q.Set("code_challenge_method", "S256")
	q.Set("prompt", "select_account")
	sep := "?"
	if strings.Contains(g.authURL, "?") {
		sep = "&"
	}
	return g.authURL + sep + q.Encode()
}

// TrocarEValidar troca o authorization code por tokens no Google e valida assinatura e claims do id_token.
func (g *ClienteGoogleOIDC) TrocarEValidar(ctx context.Context, code, redirectURI, codeVerifier, nonceEsperado string) (*ClaimsOIDC, error) {
	if code == "" || redirectURI == "" || codeVerifier == "" || nonceEsperado == "" {
		return nil, errors.New("oidc: parâmetros obrigatórios ausentes")
	}
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", redirectURI)
	form.Set("client_id", g.clientID)
	form.Set("client_secret", g.clientSecret)
	form.Set("code_verifier", codeVerifier)

	reqCtx, cancel := context.WithTimeout(ctx, oidcTimeoutHTTP)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, g.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("oidc: montar pedido de token: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := g.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("oidc: consultar token: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, oidcMaxCorpo+1))
	if err != nil {
		return nil, fmt.Errorf("oidc: ler resposta de token: %w", err)
	}
	if len(raw) > oidcMaxCorpo {
		return nil, errors.New("oidc: resposta de token grande demais")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("oidc: token recusado (%d)", resp.StatusCode)
	}
	var res struct {
		IDToken string `json:"id_token"`
	}
	if err := json.Unmarshal(raw, &res); err != nil || strings.TrimSpace(res.IDToken) == "" {
		return nil, errors.New("oidc: id_token ausente na resposta")
	}
	return g.ValidarIDToken(ctx, res.IDToken, nonceEsperado)
}

// ValidarIDToken verifica assinatura (RS256/ES256 via JWKS em cache) e claims do JWT.
func (g *ClienteGoogleOIDC) ValidarIDToken(ctx context.Context, idToken, nonceEsperado string) (*ClaimsOIDC, error) {
	partes := strings.Split(idToken, ".")
	if len(partes) != 3 {
		return nil, errors.New("oidc: id_token malformado")
	}
	cabBytes, err := base64.RawURLEncoding.DecodeString(partes[0])
	if err != nil {
		return nil, errors.New("oidc: cabeçalho do id_token inválido")
	}
	var cab struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := json.Unmarshal(cabBytes, &cab); err != nil {
		return nil, errors.New("oidc: JSON do cabeçalho inválido")
	}
	if cab.Alg != "RS256" && cab.Alg != "ES256" {
		return nil, fmt.Errorf("oidc: algoritmo não aceito: %q", cab.Alg)
	}
	if cab.Kid == "" {
		return nil, errors.New("oidc: kid ausente no cabeçalho")
	}
	assinatura, err := base64.RawURLEncoding.DecodeString(partes[2])
	if err != nil {
		return nil, errors.New("oidc: assinatura malformada")
	}
	chave, err := g.chavePublica(ctx, cab.Kid)
	if err != nil {
		return nil, err
	}
	mensagem := []byte(partes[0] + "." + partes[1])
	digest := sha256.Sum256(mensagem)
	switch cab.Alg {
	case "RS256":
		pub, ok := chave.(*rsa.PublicKey)
		if !ok {
			return nil, errors.New("oidc: chave pública incompatível com RS256")
		}
		if err := rsa.VerifyPKCS1v15(pub, crypto.SHA256, digest[:], assinatura); err != nil {
			return nil, errors.New("oidc: assinatura RS256 inválida")
		}
	case "ES256":
		pub, ok := chave.(*ecdsa.PublicKey)
		if !ok || len(assinatura) != 64 {
			return nil, errors.New("oidc: assinatura ou chave incompatível com ES256")
		}
		r := new(big.Int).SetBytes(assinatura[:32])
		s := new(big.Int).SetBytes(assinatura[32:])
		if !ecdsa.Verify(pub, digest[:], r, s) {
			return nil, errors.New("oidc: assinatura ES256 inválida")
		}
	}

	payBytes, err := base64.RawURLEncoding.DecodeString(partes[1])
	if err != nil {
		return nil, errors.New("oidc: payload do id_token inválido")
	}
	var claims struct {
		Iss           string `json:"iss"`
		Sub           string `json:"sub"`
		Aud           any    `json:"aud"`
		Azp           string `json:"azp"`
		Exp           int64  `json:"exp"`
		Iat           int64  `json:"iat"`
		Nonce         string `json:"nonce"`
		Email         string `json:"email"`
		EmailVerified any    `json:"email_verified"`
		Name          string `json:"name"`
	}
	if err := json.Unmarshal(payBytes, &claims); err != nil {
		return nil, errors.New("oidc: JSON do payload inválido")
	}
	if !g.issuers[claims.Iss] {
		return nil, errors.New("oidc: emissor não autorizado")
	}
	if !g.confereAudiencia(claims.Aud, claims.Azp) {
		return nil, errors.New("oidc: audiência não confere")
	}
	now := g.agora()
	if claims.Exp <= 0 || time.Unix(claims.Exp, 0).Add(oidcToleranciaExp).Before(now) {
		return nil, errors.New("oidc: id_token vencido")
	}
	if claims.Iat <= 0 || time.Unix(claims.Iat, 0).After(now.Add(oidcToleranciaIat)) {
		return nil, errors.New("oidc: iat do id_token inválido")
	}
	if !jogo.Iguais([]byte(claims.Nonce), []byte(nonceEsperado)) {
		return nil, errors.New("oidc: nonce não confere")
	}
	sub := strings.TrimSpace(claims.Sub)
	if sub == "" || len(sub) > 255 {
		return nil, errors.New("oidc: sub inválido")
	}

	emailNorm := ""
	if norm, ok := jogo.NormalizarEmail(claims.Email); ok {
		emailNorm = norm
	}
	emailVer := false
	switch v := claims.EmailVerified.(type) {
	case bool:
		emailVer = v
	case string:
		emailVer = strings.EqualFold(strings.TrimSpace(v), "true")
	}
	return &ClaimsOIDC{
		Sujeito:         sub,
		Email:           emailNorm,
		EmailVerificado: emailVer && emailNorm != "",
		Nome:            strings.TrimSpace(claims.Name),
	}, nil
}

func (g *ClienteGoogleOIDC) confereAudiencia(aud any, azp string) bool {
	switch v := aud.(type) {
	case string:
		return v == g.clientID
	case []any:
		achou := false
		for _, item := range v {
			if s, ok := item.(string); ok && s == g.clientID {
				achou = true
				break
			}
		}
		if !achou {
			return false
		}
		if len(v) > 1 {
			return azp == g.clientID
		}
		return true
	default:
		return false
	}
}

func (g *ClienteGoogleOIDC) chavePublica(ctx context.Context, kid string) (crypto.PublicKey, error) {
	now := g.agora()
	g.jwksMu.Lock()
	if now.Before(g.jwksExpiraEm) {
		if pub, ok := g.chaves[kid]; ok {
			g.jwksMu.Unlock()
			return pub, nil
		}
		// Se o kid é desconhecido (possível rotação), só refaz fetch após o cooldown.
		if !g.ultimoRefresh.IsZero() && now.Sub(g.ultimoRefresh) < jwksCooldownRefres {
			g.jwksMu.Unlock()
			return nil, errors.New("oidc: chave pública desconhecida")
		}
	}
	g.jwksMu.Unlock()

	novas, ttl, err := g.buscarJWKS(ctx)
	if err != nil {
		return nil, err
	}
	now = g.agora()
	g.jwksMu.Lock()
	g.chaves = novas
	g.ultimoRefresh = now
	g.jwksExpiraEm = now.Add(ttl)
	pub, ok := g.chaves[kid]
	g.jwksMu.Unlock()
	if !ok {
		return nil, errors.New("oidc: chave pública não encontrada no JWKS")
	}
	return pub, nil
}

func (g *ClienteGoogleOIDC) buscarJWKS(ctx context.Context) (map[string]crypto.PublicKey, time.Duration, error) {
	reqCtx, cancel := context.WithTimeout(ctx, oidcTimeoutHTTP)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, g.jwksURL, nil)
	if err != nil {
		return nil, 0, fmt.Errorf("oidc: montar pedido JWKS: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	resp, err := g.http.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("oidc: consultar JWKS: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, oidcMaxCorpo+1))
	if err != nil {
		return nil, 0, fmt.Errorf("oidc: ler JWKS: %w", err)
	}
	if len(raw) > oidcMaxCorpo || resp.StatusCode != http.StatusOK {
		return nil, 0, fmt.Errorf("oidc: JWKS inválido (%d)", resp.StatusCode)
	}
	var doc struct {
		Keys []struct {
			Kid string `json:"kid"`
			Kty string `json:"kty"`
			Use string `json:"use"`
			N   string `json:"n"`
			E   string `json:"e"`
			Crv string `json:"crv"`
			X   string `json:"x"`
			Y   string `json:"y"`
		} `json:"keys"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, 0, errors.New("oidc: JSON do JWKS inválido")
	}
	chaves := make(map[string]crypto.PublicKey, len(doc.Keys))
	for _, k := range doc.Keys {
		if k.Kid == "" || (k.Use != "" && k.Use != "sig") {
			continue
		}
		switch k.Kty {
		case "RSA":
			nb, err1 := base64.RawURLEncoding.DecodeString(k.N)
			eb, err2 := base64.RawURLEncoding.DecodeString(k.E)
			if err1 != nil || err2 != nil || len(nb) < 128 || len(eb) == 0 || len(eb) > 8 {
				continue
			}
			eVal := new(big.Int).SetBytes(eb)
			if !eVal.IsInt64() || eVal.Int64() < 3 {
				continue
			}
			chaves[k.Kid] = &rsa.PublicKey{
				N: new(big.Int).SetBytes(nb),
				E: int(eVal.Int64()),
			}
		case "EC":
			if k.Crv != "P-256" {
				continue
			}
			xb, err1 := base64.RawURLEncoding.DecodeString(k.X)
			yb, err2 := base64.RawURLEncoding.DecodeString(k.Y)
			if err1 != nil || err2 != nil || len(xb) == 0 || len(yb) == 0 {
				continue
			}
			x := new(big.Int).SetBytes(xb)
			y := new(big.Int).SetBytes(yb)
			if !elliptic.P256().IsOnCurve(x, y) {
				continue
			}
			chaves[k.Kid] = &ecdsa.PublicKey{Curve: elliptic.P256(), X: x, Y: y}
		}
	}
	if len(chaves) == 0 {
		return nil, 0, errors.New("oidc: nenhuma chave pública válida no JWKS")
	}
	return chaves, ttlDoCacheControl(resp.Header.Get("Cache-Control")), nil
}

func ttlDoCacheControl(cc string) time.Duration {
	for _, parte := range strings.Split(cc, ",") {
		p := strings.TrimSpace(strings.ToLower(parte))
		if strings.HasPrefix(p, "max-age=") {
			if seg, err := strconv.Atoi(strings.TrimSpace(p[len("max-age="):])); err == nil && seg > 0 {
				d := time.Duration(seg) * time.Second
				if d < jwksCacheMin {
					return jwksCacheMin
				}
				if d > jwksCacheMax {
					return jwksCacheMax
				}
				return d
			}
		}
	}
	return jwksCachePadrao
}
