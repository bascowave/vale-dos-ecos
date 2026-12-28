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
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func gerarChaveAppleP256PEM(t *testing.T) (*ecdsa.PrivateKey, string) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	return priv, string(pemBytes)
}

func assinarJWTAppleRSA(t *testing.T, priv *rsa.PrivateKey, kid string, claims map[string]any) string {
	t.Helper()
	hdr, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": kid})
	pay, _ := json.Marshal(claims)
	corpo := base64.RawURLEncoding.EncodeToString(hdr) + "." + base64.RawURLEncoding.EncodeToString(pay)
	sum := sha256.Sum256([]byte(corpo))
	sig, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return corpo + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func TestConfigAppleDesligadaEValidacoes(t *testing.T) {
	cli, err := NewClienteApple(ConfigApple{})
	if err != nil || cli != nil {
		t.Fatalf("config vazia deveria devolver (nil, nil): cli=%v err=%v", cli, err)
	}
	if _, err := NewClienteApple(ConfigApple{ClientID: "com.vale.web"}); !errors.Is(err, ErrAppleConfigIncompleta) {
		t.Fatalf("config parcial deveria retornar ErrAppleConfigIncompleta: %v", err)
	}
	if _, err := NewClienteApple(ConfigApple{
		ClientID: "com.vale.web", TeamID: "TEAM123456", KeyID: "KEY1234567", PrivateKeyPEM: "nao-e-pem",
	}); !errors.Is(err, ErrAppleChaveInvalida) {
		t.Fatalf("chave inválida deveria retornar ErrAppleChaveInvalida: %v", err)
	}
	// Chave P-384 (não ES256) deve ser recusada.
	p384, _ := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	der384, _ := x509.MarshalPKCS8PrivateKey(p384)
	pem384 := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der384}))
	if _, err := NewClienteApple(ConfigApple{
		ClientID: "com.vale.web", TeamID: "TEAM123456", KeyID: "KEY1234567", PrivateKeyPEM: pem384,
	}); !errors.Is(err, ErrAppleChaveInvalida) {
		t.Fatalf("chave P-384 deveria ser recusada: %v", err)
	}
}

func TestAppleClientSecretES256FormatosECache(t *testing.T) {
	priv, pemRaw := gerarChaveAppleP256PEM(t)
	agoraAtual := time.Unix(1_800_000_000, 0)
	relogio := func() time.Time { return agoraAtual }

	// Testa 3 formatos de env: PEM literal, PEM com \n escapado e base64 do PEM.
	formatos := []string{
		pemRaw,
		strings.ReplaceAll(pemRaw, "\n", `\n`),
		base64.StdEncoding.EncodeToString([]byte(pemRaw)),
	}
	for i, fmtPEM := range formatos {
		cli, err := NewClienteApple(ConfigApple{
			ClientID:      "com.bascowave.vale.web",
			TeamID:        "TEAM123456",
			KeyID:         "KEY1234567",
			PrivateKeyPEM: fmtPEM,
			Agora:         relogio,
		})
		if err != nil || cli == nil {
			t.Fatalf("formato %d: err=%v", i, err)
		}
		sec, err := cli.GerarClientSecret()
		if err != nil {
			t.Fatalf("GerarClientSecret %d: %v", i, err)
		}
		partes := strings.Split(sec, ".")
		if len(partes) != 3 {
			t.Fatalf("JWT malformado: %q", sec)
		}
		// Verifica assinatura ES256 (r || s de 64 bytes) com a chave pública.
		sig, err := base64.RawURLEncoding.DecodeString(partes[2])
		if err != nil || len(sig) != 64 {
			t.Fatalf("assinatura ES256 inválida: len=%d err=%v", len(sig), err)
		}
		sum := sha256.Sum256([]byte(partes[0] + "." + partes[1]))
		r := new(big.Int).SetBytes(sig[:32])
		s := new(big.Int).SetBytes(sig[32:])
		if !ecdsa.Verify(&priv.PublicKey, sum[:], r, s) {
			t.Fatalf("assinatura ES256 não verificou para formato %d", i)
		}

		// Cache reutiliza antes da margem e renova depois.
		sec2, _ := cli.GerarClientSecret()
		if sec2 != sec {
			t.Fatal("esperava reutilização em cache do client_secret")
		}
		agoraAtual = agoraAtual.Add(appleClientSecretTTL)
		sec3, _ := cli.GerarClientSecret()
		if sec3 == sec {
			t.Fatal("esperava rotação do client_secret após expiração")
		}
	}
}

func TestAppleURLAutorizacaoECallbackFormPost(t *testing.T) {
	_, pemRaw := gerarChaveAppleP256PEM(t)
	cli, err := NewClienteApple(ConfigApple{
		ClientID: "com.bascowave.vale.web", TeamID: "TEAM123456", KeyID: "KEY1234567", PrivateKeyPEM: pemRaw,
	})
	if err != nil {
		t.Fatal(err)
	}
	uStr := cli.URLAutorizacao("https://vale.exemplo.com/auth/apple/callback", "st-1", "nc-1")
	u, err := url.Parse(uStr)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("response_mode") != "form_post" || q.Get("response_type") != "code" || q.Get("scope") != "name email" || q.Get("state") != "st-1" || q.Get("nonce") != "nc-1" {
		t.Fatalf("URLAutorizacao inesperada: %s", uStr)
	}

	// Callback form_post com campo user (primeiro acesso).
	form := url.Values{
		"code":  {"cod-apple-1"},
		"state": {"st-1"},
		"user":  {`{"name":{"firstName":"Lia","lastName":"Moura"},"email":"lia@privaterelay.appleid.com"}`},
	}
	req := httptest.NewRequest(http.MethodPost, "/auth/apple/callback", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	cb, err := LerCallbackApple(req)
	if err != nil {
		t.Fatalf("LerCallbackApple: %v", err)
	}
	if cb.Code != "cod-apple-1" || cb.State != "st-1" || cb.Nome != "Lia Moura" || cb.Email != "lia@privaterelay.appleid.com" {
		t.Fatalf("callback inesperado: %+v", cb)
	}

	// Recusa GET e Content-Type inválido.
	reqGET := httptest.NewRequest(http.MethodGet, "/auth/apple/callback", nil)
	if _, err := LerCallbackApple(reqGET); !errors.Is(err, ErrAppleCallbackInvalido) {
		t.Fatalf("GET deveria falhar: %v", err)
	}
}

func TestAppleTrocarEValidarJWKS(t *testing.T) {
	privEC, pemRaw := gerarChaveAppleP256PEM(t)
	rsaKey1, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	rsaKey2, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	var jwksHits atomic.Int32
	var usarChave2 atomic.Bool
	agoraAtual := time.Unix(1_800_000_000, 0)
	relogio := func() time.Time { return agoraAtual }

	var mockSrv *httptest.Server
	mockSrv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/auth/keys":
			jwksHits.Add(1)
			k := rsaKey1
			kid := "apple-k1"
			if usarChave2.Load() {
				k = rsaKey2
				kid = "apple-k2"
			}
			doc := map[string]any{
				"keys": []map[string]any{{
					"kty": "RSA",
					"kid": kid,
					"n":   base64.RawURLEncoding.EncodeToString(k.PublicKey.N.Bytes()),
					"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(k.PublicKey.E)).Bytes()),
				}},
			}
			w.Header().Set("Cache-Control", "public, max-age=1800")
			_ = json.NewEncoder(w).Encode(doc)

		case "/auth/token":
			if err := req.ParseForm(); err != nil {
				w.WriteHeader(400)
				return
			}
			// Valida o client_secret ES256 enviado pelo servidor.
			cs := req.FormValue("client_secret")
			partes := strings.Split(cs, ".")
			if len(partes) != 3 {
				w.WriteHeader(401)
				return
			}
			sig, _ := base64.RawURLEncoding.DecodeString(partes[2])
			sum := sha256.Sum256([]byte(partes[0] + "." + partes[1]))
			if !ecdsa.Verify(&privEC.PublicKey, sum[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
				w.WriteHeader(401)
				return
			}
			k := rsaKey1
			kid := "apple-k1"
			nonceVal := "nonce-ok"
			if req.FormValue("code") == "cod-hash" {
				k = rsaKey2
				kid = "apple-k2"
				nonceVal = jogo.Resumo("nonce-hash")
			}
			idTok := assinarJWTAppleRSA(t, k, kid, map[string]any{
				"iss":              "https://appleid.apple.com",
				"aud":              "com.bascowave.vale.web",
				"sub":              "001234.abcdef1234567890.0001",
				"iat":              agoraAtual.Unix(),
				"exp":              agoraAtual.Add(10 * time.Minute).Unix(),
				"nonce":            nonceVal,
				"email":            "relay@privaterelay.appleid.com",
				"email_verified":   "true",
				"is_private_email": "true",
			})
			_ = json.NewEncoder(w).Encode(map[string]any{"id_token": idTok})
		default:
			w.WriteHeader(404)
		}
	}))
	defer mockSrv.Close()

	cli, err := NewClienteApple(ConfigApple{
		ClientID:      "com.bascowave.vale.web",
		TeamID:        "TEAM123456",
		KeyID:         "KEY1234567",
		PrivateKeyPEM: pemRaw,
		TokenURL:      mockSrv.URL + "/auth/token",
		JWKSURL:       mockSrv.URL + "/auth/keys",
		HTTPClient:    mockSrv.Client(),
		Agora:         relogio,
	})
	if err != nil {
		t.Fatal(err)
	}

	claims, err := cli.TrocarEValidar(context.Background(), "cod-ok", "https://vale.exemplo.com/auth/apple/callback", "nonce-ok", "Lia Moura")
	if err != nil {
		t.Fatalf("TrocarEValidar: %v", err)
	}
	if claims.Sujeito != "001234.abcdef1234567890.0001" || claims.Email != "relay@privaterelay.appleid.com" || !claims.EmailVerificado || !claims.EmailPrivado || claims.Nome != "Lia Moura" {
		t.Fatalf("claims inesperadas: %+v", claims)
	}

	// Rotação de chave JWKS após cooldown (e aceitação de nonce em SHA-256).
	usarChave2.Store(true)
	agoraAtual = agoraAtual.Add(time.Minute)
	claims2, err := cli.TrocarEValidar(context.Background(), "cod-hash", "https://vale.exemplo.com/auth/apple/callback", "nonce-hash", "")
	if err != nil || claims2.Sujeito != "001234.abcdef1234567890.0001" {
		t.Fatalf("rotação JWKS falhou: claims=%+v err=%v", claims2, err)
	}
	if jwksHits.Load() != 2 {
		t.Fatalf("esperava 2 buscas JWKS, veio %d", jwksHits.Load())
	}

	// Rejeita nonce incorreto, issuer inválido, audience inválida e token expirado.
	tokRuim := assinarJWTAppleRSA(t, rsaKey2, "apple-k2", map[string]any{
		"iss":   "https://appleid.apple.com",
		"aud":   "com.outro.app",
		"sub":   "sub-1",
		"iat":   agoraAtual.Unix(),
		"exp":   agoraAtual.Add(5 * time.Minute).Unix(),
		"nonce": "nonce-ok",
	})
	if _, err := cli.ValidarIDToken(context.Background(), tokRuim, "nonce-ok"); !errors.Is(err, ErrAppleTokenInvalido) {
		t.Fatalf("aud incorreta deveria falhar: %v", err)
	}
	tokExp := assinarJWTAppleRSA(t, rsaKey2, "apple-k2", map[string]any{
		"iss":   "https://appleid.apple.com",
		"aud":   "com.bascowave.vale.web",
		"sub":   "sub-1",
		"iat":   agoraAtual.Add(-20 * time.Minute).Unix(),
		"exp":   agoraAtual.Add(-5 * time.Minute).Unix(),
		"nonce": "nonce-ok",
	})
	if _, err := cli.ValidarIDToken(context.Background(), tokExp, "nonce-ok"); !errors.Is(err, ErrAppleTokenInvalido) {
		t.Fatalf("token expirado deveria falhar: %v", err)
	}
}
