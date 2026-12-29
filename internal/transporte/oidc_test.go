package transporte

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type provedorOIDCFake struct {
	t        *testing.T
	srv      *httptest.Server
	mu       sync.Mutex
	rsaKeys  map[string]*rsa.PrivateKey
	ecKeys   map[string]*ecdsa.PrivateKey
	jwksHits atomic.Int32
	proximo  func(code, verifier, redirectURI string) (string, int)
	maxAge   string
}

func novoProvedorOIDCFake(t *testing.T) *provedorOIDCFake {
	t.Helper()
	kRSA, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	kEC, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	p := &provedorOIDCFake{
		t:       t,
		rsaKeys: map[string]*rsa.PrivateKey{"rsa-1": kRSA},
		ecKeys:  map[string]*ecdsa.PrivateKey{"ec-1": kEC},
		maxAge:  "public, max-age=3600",
	}
	p.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/certs":
			p.jwksHits.Add(1)
			p.mu.Lock()
			keys := []map[string]any{}
			for kid, k := range p.rsaKeys {
				eBytes := big.NewInt(int64(k.E)).Bytes()
				keys = append(keys, map[string]any{
					"kid": kid,
					"kty": "RSA",
					"use": "sig",
					"alg": "RS256",
					"n":   base64.RawURLEncoding.EncodeToString(k.N.Bytes()),
					"e":   base64.RawURLEncoding.EncodeToString(eBytes),
				})
			}
			for kid, k := range p.ecKeys {
				x := make([]byte, 32)
				y := make([]byte, 32)
				k.X.FillBytes(x)
				k.Y.FillBytes(y)
				keys = append(keys, map[string]any{
					"kid": kid,
					"kty": "EC",
					"use": "sig",
					"alg": "ES256",
					"crv": "P-256",
					"x":   base64.RawURLEncoding.EncodeToString(x),
					"y":   base64.RawURLEncoding.EncodeToString(y),
				})
			}
			cc := p.maxAge
			p.mu.Unlock()
			if cc != "" {
				w.Header().Set("Cache-Control", cc)
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"keys": keys})
		case "/token":
			if err := r.ParseForm(); err != nil {
				w.WriteHeader(400)
				return
			}
			p.mu.Lock()
			fn := p.proximo
			p.mu.Unlock()
			if fn == nil {
				w.WriteHeader(500)
				return
			}
			tok, status := fn(r.Form.Get("code"), r.Form.Get("code_verifier"), r.Form.Get("redirect_uri"))
			if status == 0 {
				status = 200
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			if status == 200 {
				_ = json.NewEncoder(w).Encode(map[string]any{"id_token": tok, "token_type": "Bearer"})
			} else {
				_ = json.NewEncoder(w).Encode(map[string]any{"error": "invalid_grant"})
			}
		default:
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(p.srv.Close)
	return p
}

func (p *provedorOIDCFake) config(agora func() time.Time) ConfigGoogle {
	return ConfigGoogle{
		ClientID:     "client-vale-123",
		ClientSecret: "segredo-vale-456",
		AuthURL:      p.srv.URL + "/auth",
		TokenURL:     p.srv.URL + "/token",
		JWKSURL:      p.srv.URL + "/certs",
		HTTPClient:   p.srv.Client(),
		Agora:        agora,
	}
}

func (p *provedorOIDCFake) assinarRS256(kid string, claims map[string]any) string {
	p.t.Helper()
	p.mu.Lock()
	chave := p.rsaKeys[kid]
	p.mu.Unlock()
	cab, _ := json.Marshal(map[string]any{"alg": "RS256", "typ": "JWT", "kid": kid})
	pay, _ := json.Marshal(claims)
	msg := base64.RawURLEncoding.EncodeToString(cab) + "." + base64.RawURLEncoding.EncodeToString(pay)
	sum := sha256.Sum256([]byte(msg))
	sig, err := rsa.SignPKCS1v15(rand.Reader, chave, crypto.SHA256, sum[:])
	if err != nil {
		p.t.Fatal(err)
	}
	return msg + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func (p *provedorOIDCFake) assinarES256(kid string, claims map[string]any) string {
	p.t.Helper()
	p.mu.Lock()
	chave := p.ecKeys[kid]
	p.mu.Unlock()
	cab, _ := json.Marshal(map[string]any{"alg": "ES256", "typ": "JWT", "kid": kid})
	pay, _ := json.Marshal(claims)
	msg := base64.RawURLEncoding.EncodeToString(cab) + "." + base64.RawURLEncoding.EncodeToString(pay)
	sum := sha256.Sum256([]byte(msg))
	r, s, err := ecdsa.Sign(rand.Reader, chave, sum[:])
	if err != nil {
		p.t.Fatal(err)
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	return msg + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func TestGoogleOIDCValidacaoJWKSRotacaoEClaims(t *testing.T) {
	fake := novoProvedorOIDCFake(t)
	relogio := time.Unix(1_760_000_000, 0)
	cli := NewClienteGoogleOIDC(fake.config(func() time.Time { return relogio }))
	if cli == nil {
		t.Fatal("esperava cliente Google ativo")
	}

	// URL de autorização contém PKCE S256, state e nonce.
	uStr := cli.URLAutorizacao("https://vale.exemplo.com/auth/google/callback", "st-1", "nc-1", "ch-1")
	u, err := url.Parse(uStr)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("client_id") != "client-vale-123" || q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") != "ch-1" || q.Get("state") != "st-1" || q.Get("nonce") != "nc-1" {
		t.Fatalf("URLAutorizacao inesperada: %s", uStr)
	}

	baseClaims := func() map[string]any {
		return map[string]any{
			"iss":            "https://accounts.google.com",
			"sub":            "google-sub-42",
			"aud":            "client-vale-123",
			"iat":            relogio.Unix() - 10,
			"exp":            relogio.Unix() + 600,
			"nonce":          "nonce-secreto",
			"email":          "Lia@Gmail.COM",
			"email_verified": true,
			"name":           "Lia Silva",
		}
	}

	// RS256 válido + cache JWKS.
	tokRSA := fake.assinarRS256("rsa-1", baseClaims())
	cl, err := cli.ValidarIDToken(context.Background(), tokRSA, "nonce-secreto")
	if err != nil || cl.Sujeito != "google-sub-42" || cl.Email != "lia@gmail.com" || !cl.EmailVerificado || cl.Nome != "Lia Silva" {
		t.Fatalf("RS256 válido: cl=%+v err=%v", cl, err)
	}
	// ES256 válido usando o mesmo cache (não refaz HTTP).
	tokEC := fake.assinarES256("ec-1", baseClaims())
	if _, err := cli.ValidarIDToken(context.Background(), tokEC, "nonce-secreto"); err != nil {
		t.Fatalf("ES256 válido falhou: %v", err)
	}
	if fake.jwksHits.Load() != 1 {
		t.Fatalf("JWKS deveria usar cache, hits=%d", fake.jwksHits.Load())
	}

	// Rotação de chave: kid novo após cooldown dispara novo fetch.
	relogio = relogio.Add(45 * time.Second)
	kRSA2, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	fake.mu.Lock()
	fake.rsaKeys["rsa-2"] = kRSA2
	fake.mu.Unlock()
	tokRSA2 := fake.assinarRS256("rsa-2", baseClaims())
	if _, err := cli.ValidarIDToken(context.Background(), tokRSA2, "nonce-secreto"); err != nil {
		t.Fatalf("rotação de chave falhou: %v", err)
	}
	if fake.jwksHits.Load() != 2 {
		t.Fatalf("esperava 2 fetches JWKS após rotação, obteve %d", fake.jwksHits.Load())
	}

	// Kid inexistente logo em seguida respeita cooldown (não faz 3º fetch).
	tokKidFalso := strings.Replace(tokRSA2, strings.Split(tokRSA2, ".")[0], base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256","kid":"desconhecido"}`)), 1)
	if _, err := cli.ValidarIDToken(context.Background(), tokKidFalso, "nonce-secreto"); err == nil {
		t.Fatal("kid desconhecido deveria falhar")
	}
	if fake.jwksHits.Load() != 2 {
		t.Fatalf("cooldown de JWKS não segurou flood: hits=%d", fake.jwksHits.Load())
	}

	// Casos de recusa obrigatórios.
	casos := []struct {
		nome   string
		mutar  func(m map[string]any)
		nonce  string
		rawTok string
	}{
		{"nonce errado", nil, "outro-nonce", ""},
		{"emissor inválido", func(m map[string]any) { m["iss"] = "https://malicioso.example" }, "nonce-secreto", ""},
		{"audiência errada", func(m map[string]any) { m["aud"] = "outro-client" }, "nonce-secreto", ""},
		{"multi-aud sem azp", func(m map[string]any) { m["aud"] = []string{"client-vale-123", "outro"} }, "nonce-secreto", ""},
		{"expirado", func(m map[string]any) { m["exp"] = relogio.Unix() - 120 }, "nonce-secreto", ""},
		{"iat futuro", func(m map[string]any) { m["iat"] = relogio.Unix() + 600 }, "nonce-secreto", ""},
		{"sub vazio", func(m map[string]any) { m["sub"] = "   " }, "nonce-secreto", ""},
		{"alg none", nil, "nonce-secreto", base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","kid":"rsa-1"}`)) + "." + strings.Split(tokRSA, ".")[1] + "."},
	}
	for _, c := range casos {
		tok := c.rawTok
		if tok == "" {
			m := baseClaims()
			if c.mutar != nil {
				c.mutar(m)
			}
			tok = fake.assinarRS256("rsa-1", m)
		}
		if _, err := cli.ValidarIDToken(context.Background(), tok, c.nonce); err == nil {
			t.Errorf("caso %q deveria ter falhado", c.nome)
		}
	}

	// Multi-aud com azp correto deve passar.
	mMulti := baseClaims()
	mMulti["aud"] = []string{"client-vale-123", "outro"}
	mMulti["azp"] = "client-vale-123"
	if _, err := cli.ValidarIDToken(context.Background(), fake.assinarRS256("rsa-1", mMulti), "nonce-secreto"); err != nil {
		t.Fatalf("multi-aud com azp correto deveria passar: %v", err)
	}
}
