// apple.go — provedor desacoplado de Sign in with Apple (Task 4.1) em Go stdlib pura:
// geração de client_secret JWT assinado em ES256 (chave .p8 PKCS#8 P-256), URL de autorização
// com response_mode=form_post, parser do callback form_post (com nome opcional do primeiro acesso),
// troca de authorization_code e validação criptográfica de id_token (RS256/ES256) via JWKS em cache.
//
// Fica desligado quando APPLE_CLIENT_ID / APPLE_TEAM_ID / APPLE_KEY_ID / APPLE_PRIVATE_KEY
// não estão configurados, pronto para acoplamento direto à base de identidades sociais da Sprint 3.

package transporte

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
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
	appleAuthURLPadrao  = "https://appleid.apple.com/auth/authorize"
	appleTokenURLPadrao = "https://appleid.apple.com/auth/token"
	appleJWKSURLPadrao  = "https://appleid.apple.com/auth/keys"
	appleIssuerPadrao   = "https://appleid.apple.com"

	appleClientSecretTTL    = 5 * time.Minute
	appleClientSecretMargem = 60 * time.Second
	appleTimeoutHTTP        = 6 * time.Second
	appleMaxCorpo           = 256 * 1024
	appleMaxCorpoCallback   = 16 * 1024
	appleJWKSCachePadrao    = time.Hour
	appleJWKSCacheMin       = 5 * time.Minute
	appleJWKSCacheMax       = 6 * time.Hour
	appleJWKSCooldown       = 30 * time.Second
	appleToleranciaExp      = 60 * time.Second
	appleToleranciaIat      = 5 * time.Minute
)

var (
	// ErrAppleConfigIncompleta indica configuração parcial de variáveis APPLE_*.
	ErrAppleConfigIncompleta = errors.New("apple: configuração incompleta (defina APPLE_CLIENT_ID, APPLE_TEAM_ID, APPLE_KEY_ID e APPLE_PRIVATE_KEY)")
	// ErrAppleChaveInvalida indica chave privada .p8 inválida ou fora da curva P-256.
	ErrAppleChaveInvalida = errors.New("apple: chave privada ES256 (PKCS#8 P-256) inválida")
	// ErrAppleCallbackInvalido indica callback form_post ausente, grande demais ou malformado.
	ErrAppleCallbackInvalido = errors.New("apple: callback inválido")
	// ErrAppleTokenInvalido indica id_token ou resposta da Apple inválida.
	ErrAppleTokenInvalido = errors.New("apple: token inválido")
)

// ConfigApple configura o provedor Sign in with Apple na web.
// Todos os 4 campos obrigatórios vazios mantêm o provedor desligado (NewClienteApple devolve nil, nil).
type ConfigApple struct {
	ClientID      string // Services ID web (ex.: com.bascowave.valedosecos.web)
	TeamID        string // Team ID de 10 caracteres da conta Apple Developer
	KeyID         string // Key ID de 10 caracteres da chave Sign in with Apple
	PrivateKeyPEM string // Conteúdo da chave .p8 em PEM (aceita \n escapado ou base64 do PEM)
	AuthURL       string // opcional (testes)
	TokenURL      string // opcional (testes)
	JWKSURL       string // opcional (testes)
	Issuer        string // opcional (testes)
	HTTPClient    *http.Client
	Agora         func() time.Time
}

// CallbackApple representa os campos entregues pelo POST application/x-www-form-urlencoded da Apple.
type CallbackApple struct {
	Code  string
	State string
	Error string
	Nome  string
	Email string
}

// ClaimsApple traz os dados criptograficamente verificados do id_token da Apple.
type ClaimsApple struct {
	Sujeito         string
	Email           string
	EmailVerificado bool
	EmailPrivado    bool
	Nome            string
}

// ClienteApple gerencia autorização, client_secret ES256, troca de código e verificação JWKS da Apple.
type ClienteApple struct {
	clientID string
	teamID   string
	keyID    string
	chave    *ecdsa.PrivateKey
	authURL  string
	tokenURL string
	jwksURL  string
	issuer   string
	http     *http.Client
	agora    func() time.Time

	secMu     sync.Mutex
	secAtual  string
	secExpira time.Time

	jwksMu        sync.Mutex
	chaves        map[string]crypto.PublicKey
	jwksExpiraEm  time.Time
	ultimoRefresh time.Time
}

// NewClienteApple valida ConfigApple e devolve (nil, nil) quando o provedor não está configurado.
// Se apenas parte das variáveis estiver definida, falha imediatamente para evitar configuração quebrada.
func NewClienteApple(cfg ConfigApple) (*ClienteApple, error) {
	cid := strings.TrimSpace(cfg.ClientID)
	tid := strings.TrimSpace(cfg.TeamID)
	kid := strings.TrimSpace(cfg.KeyID)
	pemRaw := strings.TrimSpace(cfg.PrivateKeyPEM)

	if cid == "" && tid == "" && kid == "" && pemRaw == "" {
		return nil, nil
	}
	if cid == "" || tid == "" || kid == "" || pemRaw == "" {
		return nil, ErrAppleConfigIncompleta
	}
	chave, err := carregarChavePrivadaApple(pemRaw)
	if err != nil {
		return nil, err
	}
	authURL := strings.TrimSpace(cfg.AuthURL)
	if authURL == "" {
		authURL = appleAuthURLPadrao
	}
	tokenURL := strings.TrimSpace(cfg.TokenURL)
	if tokenURL == "" {
		tokenURL = appleTokenURLPadrao
	}
	jwksURL := strings.TrimSpace(cfg.JWKSURL)
	if jwksURL == "" {
		jwksURL = appleJWKSURLPadrao
	}
	issuer := strings.TrimSpace(cfg.Issuer)
	if issuer == "" {
		issuer = appleIssuerPadrao
	}
	cli := cfg.HTTPClient
	if cli == nil {
		cli = &http.Client{Timeout: appleTimeoutHTTP}
	}
	agoraFn := cfg.Agora
	if agoraFn == nil {
		agoraFn = time.Now
	}
	return &ClienteApple{
		clientID: cid,
		teamID:   tid,
		keyID:    kid,
		chave:    chave,
		authURL:  authURL,
		tokenURL: tokenURL,
		jwksURL:  jwksURL,
		issuer:   issuer,
		http:     cli,
		agora:    agoraFn,
		chaves:   map[string]crypto.PublicKey{},
	}, nil
}

// carregarChavePrivadaApple aceita PEM literal, PEM com "\n" escapado em variável de ambiente
// ou base64 padrão/URL do arquivo .p8. Exige chave privada ECDSA na curva P-256 (ES256).
func carregarChavePrivadaApple(raw string) (*ecdsa.PrivateKey, error) {
	texto := strings.TrimSpace(raw)
	if strings.Contains(texto, `\n`) {
		texto = strings.ReplaceAll(texto, `\n`, "\n")
	}
	if !strings.Contains(texto, "-----BEGIN ") {
		if dec, err := base64.StdEncoding.DecodeString(texto); err == nil && strings.Contains(string(dec), "-----BEGIN ") {
			texto = string(dec)
		} else if decURL, err := base64.RawURLEncoding.DecodeString(texto); err == nil && strings.Contains(string(decURL), "-----BEGIN ") {
			texto = string(decURL)
		}
	}
	bloco, _ := pem.Decode([]byte(texto))
	if bloco == nil {
		return nil, ErrAppleChaveInvalida
	}
	if k, err := x509.ParsePKCS8PrivateKey(bloco.Bytes); err == nil {
		ec, ok := k.(*ecdsa.PrivateKey)
		if !ok || ec.Curve != elliptic.P256() {
			return nil, ErrAppleChaveInvalida
		}
		return ec, nil
	}
	if ec, err := x509.ParseECPrivateKey(bloco.Bytes); err == nil {
		if ec.Curve != elliptic.P256() {
			return nil, ErrAppleChaveInvalida
		}
		return ec, nil
	}
	return nil, ErrAppleChaveInvalida
}

// URLAutorizacao monta a URL de autorização da Apple usando response_mode=form_post (exigido quando scope inclui name/email).
func (a *ClienteApple) URLAutorizacao(redirectURI, state, nonce string) string {
	q := url.Values{}
	q.Set("response_type", "code")
	q.Set("response_mode", "form_post")
	q.Set("client_id", a.clientID)
	q.Set("redirect_uri", redirectURI)
	q.Set("scope", "name email")
	q.Set("state", state)
	q.Set("nonce", nonce)
	return a.authURL + "?" + q.Encode()
}

// GerarClientSecret gera (ou reutiliza em cache) o JWT ES256 exigido pela Apple como client_secret.
func (a *ClienteApple) GerarClientSecret() (string, error) {
	a.secMu.Lock()
	defer a.secMu.Unlock()

	now := a.agora()
	if a.secAtual != "" && now.Add(appleClientSecretMargem).Before(a.secExpira) {
		return a.secAtual, nil
	}

	exp := now.Add(appleClientSecretTTL)
	hdr, err := json.Marshal(map[string]string{
		"alg": "ES256",
		"kid": a.keyID,
	})
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(map[string]any{
		"iss": a.teamID,
		"iat": now.Unix(),
		"exp": exp.Unix(),
		"aud": a.issuer,
		"sub": a.clientID,
	})
	if err != nil {
		return "", err
	}
	corpo := base64.RawURLEncoding.EncodeToString(hdr) + "." + base64.RawURLEncoding.EncodeToString(payload)
	sum := sha256.Sum256([]byte(corpo))
	r, s, err := ecdsa.Sign(rand.Reader, a.chave, sum[:])
	if err != nil {
		return "", fmt.Errorf("apple: assinar client_secret: %w", err)
	}
	// RFC 7515 ES256 usa assinatura fixa r || s de 64 bytes (32 + 32 em big-endian).
	var sig [64]byte
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])

	tok := corpo + "." + base64.RawURLEncoding.EncodeToString(sig[:])
	a.secAtual = tok
	a.secExpira = exp
	return tok, nil
}

// LerCallbackApple lê o POST form_post enviado pela Apple (incluindo o campo opcional user no primeiro acesso).
func LerCallbackApple(req *http.Request) (*CallbackApple, error) {
	if req == nil || req.Method != http.MethodPost {
		return nil, ErrAppleCallbackInvalido
	}
	ct := strings.ToLower(strings.TrimSpace(req.Header.Get("Content-Type")))
	if !strings.HasPrefix(ct, "application/x-www-form-urlencoded") {
		return nil, ErrAppleCallbackInvalido
	}
	defer req.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(req.Body, appleMaxCorpoCallback+1))
	if err != nil || len(raw) > appleMaxCorpoCallback {
		return nil, ErrAppleCallbackInvalido
	}
	vals, err := url.ParseQuery(string(raw))
	if err != nil {
		return nil, ErrAppleCallbackInvalido
	}
	cb := &CallbackApple{
		Code:  strings.TrimSpace(vals.Get("code")),
		State: strings.TrimSpace(vals.Get("state")),
		Error: strings.TrimSpace(vals.Get("error")),
	}
	if userRaw := strings.TrimSpace(vals.Get("user")); userRaw != "" {
		var u struct {
			Name struct {
				FirstName string `json:"firstName"`
				LastName  string `json:"lastName"`
			} `json:"name"`
			Email string `json:"email"`
		}
		if json.Unmarshal([]byte(userRaw), &u) == nil {
			cb.Nome = strings.TrimSpace(strings.TrimSpace(u.Name.FirstName) + " " + strings.TrimSpace(u.Name.LastName))
			cb.Email = strings.TrimSpace(u.Email)
		}
	}
	if cb.Error == "" && (cb.Code == "" || cb.State == "") {
		return nil, ErrAppleCallbackInvalido
	}
	return cb, nil
}

// TrocarEValidar troca o authorization_code pelo id_token no endpoint da Apple e valida assinatura e claims.
func (a *ClienteApple) TrocarEValidar(ctx context.Context, code, redirectURI, nonceEsperado, nomeCallback string) (*ClaimsApple, error) {
	if strings.TrimSpace(code) == "" || strings.TrimSpace(redirectURI) == "" || strings.TrimSpace(nonceEsperado) == "" {
		return nil, ErrAppleTokenInvalido
	}
	clientSecret, err := a.GerarClientSecret()
	if err != nil {
		return nil, err
	}
	form := url.Values{}
	form.Set("client_id", a.clientID)
	form.Set("client_secret", clientSecret)
	form.Set("code", code)
	form.Set("grant_type", "authorization_code")
	form.Set("redirect_uri", redirectURI)

	reqCtx, cancel := context.WithTimeout(ctx, appleTimeoutHTTP)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, a.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := a.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("apple: trocar código: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, appleMaxCorpo+1))
	if err != nil || len(body) > appleMaxCorpo {
		return nil, ErrAppleTokenInvalido
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("apple: endpoint de token respondeu %d", resp.StatusCode)
	}
	var tokResp struct {
		IDToken string `json:"id_token"`
		Error   string `json:"error"`
	}
	if err := json.Unmarshal(body, &tokResp); err != nil || tokResp.Error != "" || tokResp.IDToken == "" {
		return nil, ErrAppleTokenInvalido
	}
	claims, err := a.ValidarIDToken(ctx, tokResp.IDToken, nonceEsperado)
	if err != nil {
		return nil, err
	}
	if claims.Nome == "" && strings.TrimSpace(nomeCallback) != "" {
		claims.Nome = strings.TrimSpace(nomeCallback)
	}
	return claims, nil
}

// ValidarIDToken verifica assinatura RS256/ES256 contra o JWKS da Apple, issuer, audience, validade e nonce.
func (a *ClienteApple) ValidarIDToken(ctx context.Context, idToken, nonceEsperado string) (*ClaimsApple, error) {
	partes := strings.Split(idToken, ".")
	if len(partes) != 3 {
		return nil, ErrAppleTokenInvalido
	}
	hdrBytes, err := base64.RawURLEncoding.DecodeString(partes[0])
	if err != nil {
		return nil, ErrAppleTokenInvalido
	}
	var hdr struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := json.Unmarshal(hdrBytes, &hdr); err != nil {
		return nil, ErrAppleTokenInvalido
	}
	if (hdr.Alg != "RS256" && hdr.Alg != "ES256") || hdr.Kid == "" {
		return nil, ErrAppleTokenInvalido
	}

	pub, err := a.chavePublica(ctx, hdr.Kid)
	if err != nil {
		return nil, err
	}
	sig, err := base64.RawURLEncoding.DecodeString(partes[2])
	if err != nil {
		return nil, ErrAppleTokenInvalido
	}
	assinado := []byte(partes[0] + "." + partes[1])
	sum := sha256.Sum256(assinado)

	switch hdr.Alg {
	case "RS256":
		rsaPub, ok := pub.(*rsa.PublicKey)
		if !ok {
			return nil, ErrAppleTokenInvalido
		}
		if err := rsa.VerifyPKCS1v15(rsaPub, crypto.SHA256, sum[:], sig); err != nil {
			return nil, ErrAppleTokenInvalido
		}
	case "ES256":
		ecPub, ok := pub.(*ecdsa.PublicKey)
		if !ok || ecPub.Curve != elliptic.P256() || len(sig) != 64 {
			return nil, ErrAppleTokenInvalido
		}
		r := new(big.Int).SetBytes(sig[:32])
		s := new(big.Int).SetBytes(sig[32:])
		if !ecdsa.Verify(ecPub, sum[:], r, s) {
			return nil, ErrAppleTokenInvalido
		}
	}

	payBytes, err := base64.RawURLEncoding.DecodeString(partes[1])
	if err != nil {
		return nil, ErrAppleTokenInvalido
	}
	var pay struct {
		Iss            string `json:"iss"`
		Sub            string `json:"sub"`
		Aud            any    `json:"aud"`
		Azp            string `json:"azp"`
		Exp            int64  `json:"exp"`
		Iat            int64  `json:"iat"`
		Nonce          string `json:"nonce"`
		Email          string `json:"email"`
		EmailVerified  any    `json:"email_verified"`
		IsPrivateEmail any    `json:"is_private_email"`
	}
	if err := json.Unmarshal(payBytes, &pay); err != nil {
		return nil, ErrAppleTokenInvalido
	}
	sub := strings.TrimSpace(pay.Sub)
	if pay.Iss != a.issuer || sub == "" || len(sub) > 255 {
		return nil, ErrAppleTokenInvalido
	}
	if !appleConfereAud(pay.Aud, pay.Azp, a.clientID) {
		return nil, ErrAppleTokenInvalido
	}
	nowUnix := a.agora().Unix()
	if pay.Exp <= 0 || nowUnix > pay.Exp+int64(appleToleranciaExp/time.Second) {
		return nil, ErrAppleTokenInvalido
	}
	if pay.Iat <= 0 || pay.Iat > nowUnix+int64(appleToleranciaIat/time.Second) {
		return nil, ErrAppleTokenInvalido
	}
	if strings.TrimSpace(nonceEsperado) == "" {
		return nil, ErrAppleTokenInvalido
	}
	// Apple devolve o nonce literal passado em /auth/authorize; aceita também SHA-256 hex caso usado pelo cliente.
	esperadoHash := jogo.Resumo(nonceEsperado)
	if !jogo.Iguais([]byte(pay.Nonce), []byte(nonceEsperado)) && !jogo.Iguais([]byte(pay.Nonce), []byte(esperadoHash)) {
		return nil, ErrAppleTokenInvalido
	}
	emailNorm := ""
	if norm, ok := jogo.NormalizarEmail(pay.Email); ok {
		emailNorm = norm
	}
	return &ClaimsApple{
		Sujeito:         sub,
		Email:           emailNorm,
		EmailVerificado: appleBoolFlex(pay.EmailVerified) && emailNorm != "",
		EmailPrivado:    appleBoolFlex(pay.IsPrivateEmail),
	}, nil
}

func appleConfereAud(aud any, azp, clientID string) bool {
	switch v := aud.(type) {
	case string:
		return v == clientID
	case []any:
		achou := false
		for _, item := range v {
			if s, ok := item.(string); ok && s == clientID {
				achou = true
				break
			}
		}
		if !achou {
			return false
		}
		if len(v) > 1 {
			return azp == clientID
		}
		return true
	}
	return false
}

// appleBoolFlex trata claims da Apple que podem vir como boolean (true) ou string ("true").
func appleBoolFlex(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case string:
		return strings.EqualFold(strings.TrimSpace(x), "true")
	default:
		return false
	}
}

func (a *ClienteApple) chavePublica(ctx context.Context, kid string) (crypto.PublicKey, error) {
	a.jwksMu.Lock()
	now := a.agora()
	if a.chaves != nil && now.Before(a.jwksExpiraEm) {
		if k, ok := a.chaves[kid]; ok {
			a.jwksMu.Unlock()
			return k, nil
		}
		if now.Sub(a.ultimoRefresh) < appleJWKSCooldown {
			a.jwksMu.Unlock()
			return nil, ErrAppleTokenInvalido
		}
	}
	a.jwksMu.Unlock()

	chaves, ttl, err := a.buscarJWKS(ctx)
	if err != nil {
		return nil, err
	}
	a.jwksMu.Lock()
	a.chaves = chaves
	a.ultimoRefresh = a.agora()
	a.jwksExpiraEm = a.ultimoRefresh.Add(ttl)
	k, ok := a.chaves[kid]
	a.jwksMu.Unlock()
	if !ok {
		return nil, ErrAppleTokenInvalido
	}
	return k, nil
}

func (a *ClienteApple) buscarJWKS(ctx context.Context) (map[string]crypto.PublicKey, time.Duration, error) {
	reqCtx, cancel := context.WithTimeout(ctx, appleTimeoutHTTP)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, a.jwksURL, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := a.http.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("apple: buscar jwks: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, 0, fmt.Errorf("apple: jwks status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, appleMaxCorpo+1))
	if err != nil || len(body) > appleMaxCorpo {
		return nil, 0, ErrAppleTokenInvalido
	}
	var doc struct {
		Keys []struct {
			Kty string `json:"kty"`
			Kid string `json:"kid"`
			Use string `json:"use"`
			N   string `json:"n"`
			E   string `json:"e"`
			Crv string `json:"crv"`
			X   string `json:"x"`
			Y   string `json:"y"`
		} `json:"keys"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return nil, 0, ErrAppleTokenInvalido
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
			chaves[k.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(nb), E: int(eVal.Int64())}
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
		return nil, 0, ErrAppleTokenInvalido
	}
	ttl := appleTTLDoCacheControl(resp.Header.Get("Cache-Control"))
	return chaves, ttl, nil
}

func appleTTLDoCacheControl(cc string) time.Duration {
	for _, parte := range strings.Split(cc, ",") {
		p := strings.TrimSpace(strings.ToLower(parte))
		if strings.HasPrefix(p, "max-age=") {
			if seg, err := strconv.Atoi(strings.TrimPrefix(p, "max-age=")); err == nil && seg > 0 {
				d := time.Duration(seg) * time.Second
				if d < appleJWKSCacheMin {
					return appleJWKSCacheMin
				}
				if d > appleJWKSCacheMax {
					return appleJWKSCacheMax
				}
				return d
			}
		}
	}
	return appleJWKSCachePadrao
}
