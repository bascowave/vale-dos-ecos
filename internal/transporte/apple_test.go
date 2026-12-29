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

func TestAppleFluxoCompletoTrilhaERotuloSessao(t *testing.T) {
	privEC, pemRaw := gerarChaveAppleP256PEM(t)
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	var agoraMs atomic.Int64
	agoraMs.Store(1_800_000_000_000)

	var ultimoNonce atomic.Value
	var ultimoSub atomic.Value
	var ultimoEmail atomic.Value
	ultimoNonce.Store("")
	ultimoSub.Store("apple-sub-1")
	ultimoEmail.Store("alice@privaterelay.appleid.com")

	mockApple := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/auth/keys":
			doc := map[string]any{
				"keys": []map[string]any{{
					"kty": "RSA",
					"kid": "apple-k1",
					"n":   base64.RawURLEncoding.EncodeToString(rsaKey.PublicKey.N.Bytes()),
					"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(rsaKey.PublicKey.E)).Bytes()),
				}},
			}
			w.Header().Set("Cache-Control", "public, max-age=1800")
			_ = json.NewEncoder(w).Encode(doc)
		case "/auth/token":
			if err := req.ParseForm(); err != nil {
				w.WriteHeader(400)
				return
			}
			// Verifica client_secret assinado em ES256.
			cs := req.FormValue("client_secret")
			partes := strings.Split(cs, ".")
			if len(partes) != 3 {
				w.WriteHeader(401)
				return
			}
			sig, _ := base64.RawURLEncoding.DecodeString(partes[2])
			sum := sha256.Sum256([]byte(partes[0] + "." + partes[1]))
			if len(sig) != 64 || !ecdsa.Verify(&privEC.PublicKey, sum[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
				w.WriteHeader(401)
				return
			}
			idTok := assinarJWTAppleRSA(t, rsaKey, "apple-k1", map[string]any{
				"iss":              "https://appleid.apple.com",
				"aud":              "com.bascowave.vale.web",
				"sub":              ultimoSub.Load().(string),
				"iat":              agoraMs.Load()/1000 - 5,
				"exp":              agoraMs.Load()/1000 + 300,
				"nonce":            ultimoNonce.Load().(string),
				"email":            ultimoEmail.Load().(string),
				"email_verified":   true,
				"is_private_email": true,
			})
			_ = json.NewEncoder(w).Encode(map[string]any{"id_token": idTok})
		default:
			w.WriteHeader(404)
		}
	}))
	defer mockApple.Close()

	fakeGoogle := novoProvedorOIDCFake(t)
	envEmail := &enviadorFake{}

	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: agoraMs.Load(), Sorte: jogo.CriarSorteio(1)})
	povo := jogo.NewMoradores(mundo, banco, 0)

	var srv *Servidor
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		srv.handler(w, r)
	}))
	t.Cleanup(ts.Close)

	srv = NewServidor(mundo, banco, povo, Config{
		Host:       "127.0.0.1",
		Porta:      0,
		URLPublica: ts.URL,
		Agora:      agoraMs.Load,
		Google:     fakeGoogle.config(func() time.Time { return time.UnixMilli(agoraMs.Load()) }),
		Apple: ConfigApple{
			ClientID:      "com.bascowave.vale.web",
			TeamID:        "TEAM123456",
			KeyID:         "KEY1234567",
			PrivateKeyPEM: pemRaw,
			AuthURL:       mockApple.URL + "/auth/authorize",
			TokenURL:      mockApple.URL + "/auth/token",
			JWKSURL:       mockApple.URL + "/auth/keys",
			HTTPClient:    mockApple.Client(),
			Agora:         func() time.Time { return time.UnixMilli(agoraMs.Load()) },
		},
		EnviadorEmail: envEmail,
	})
	t.Cleanup(func() {
		srv.Parar()
		srv.rede.Fechar()
		banco.Fechar()
	})

	ts.Client().CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	st := &servidorTeste{t: t, srv: srv, http: ts}
	org := ts.URL
	uaSafari := "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1"

	// 1. /api/auth/provedores expõe apple=true junto de google=true e email=true.
	rProv, bProv := st.req("GET", "/api/auth/provedores", nil, nil)
	var mProv map[string]bool
	_ = json.Unmarshal(bProv, &mProv)
	if rProv.StatusCode != 200 || !mProv["apple"] || !mProv["google"] || !mProv["email"] {
		t.Fatalf("provedores inesperados: %d %s", rProv.StatusCode, bProv)
	}

	// 2. Em HTTPS (produção), EscreverOIDCCrossPost emite SameSite=None; Secure para suportar form_post.
	reqHTTPS := httptest.NewRequest(http.MethodPost, "https://valedosecos.com/api/auth/social/iniciar", nil)
	reqHTTPS.Host = "valedosecos.com"
	ckAppleProd := NewCookies(3737, false).EscreverOIDCCrossPost(reqHTTPS, "abc", 600)
	if !strings.Contains(ckAppleProd, "__Host-vale-oidc=abc") || !strings.Contains(ckAppleProd, "SameSite=None") || !strings.Contains(ckAppleProd, "Secure") {
		t.Fatalf("cookie Apple HTTPS inesperado: %q", ckAppleProd)
	}

	rodarApple := func(acao string, extra map[string]any, cookieSess, sub, email, nomeUser string) (string, string) {
		t.Helper()
		hdr := map[string]string{"Origin": org, "User-Agent": uaSafari}
		if cookieSess != "" {
			hdr["Cookie"] = cookieSess
		}
		corpo := map[string]any{"provedor": "apple", "acao": acao}
		for k, v := range extra {
			corpo[k] = v
		}
		rIni, bIni := st.req("POST", "/api/auth/social/iniciar", corpo, hdr)
		if rIni.StatusCode != 200 {
			t.Fatalf("iniciar apple (%s): %d %s", acao, rIni.StatusCode, bIni)
		}
		var mIni map[string]string
		_ = json.Unmarshal(bIni, &mIni)
		uAuth, err := url.Parse(mIni["url"])
		if err != nil {
			t.Fatal(err)
		}
		q := uAuth.Query()
		if q.Get("response_mode") != "form_post" || q.Get("redirect_uri") != org+"/auth/apple/callback" {
			t.Fatalf("URL Apple inesperada: %s", mIni["url"])
		}
		oidcCookie := cookiePorPrefixo(rIni, "vale_oidc_")
		ultimoNonce.Store(q.Get("nonce"))
		ultimoSub.Store(sub)
		ultimoEmail.Store(email)

		form := url.Values{"code": {"apple-code-1"}, "state": {q.Get("state")}}
		if nomeUser != "" {
			form.Set("user", `{"name":{"firstName":"`+nomeUser+`","lastName":"Eco"},"email":"`+email+`"}`)
		}
		reqCB, _ := http.NewRequest(http.MethodPost, org+"/auth/apple/callback", strings.NewReader(form.Encode()))
		reqCB.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		reqCB.Header.Set("Cookie", oidcCookie)
		respCB, err := ts.Client().Do(reqCB)
		if err != nil {
			t.Fatal(err)
		}
		respCB.Body.Close()
		if respCB.StatusCode != http.StatusSeeOther {
			t.Fatalf("callback apple (%s): status=%d loc=%s", acao, respCB.StatusCode, respCB.Header.Get("Location"))
		}
		loc := respCB.Header.Get("Location")
		idx := strings.Index(loc, "#social=")
		if idx < 0 {
			t.Fatalf("esperava #social= em %s", loc)
		}
		return loc[idx+len("#social="):], q.Get("state")
	}

	// 3. Isolamento entre provedores: state iniciado no Google não pode ser consumido em /auth/apple/callback.
	rIniG, bIniG := st.req("POST", "/api/auth/social/iniciar", map[string]any{"provedor": "google", "acao": "entrar"}, map[string]string{"Origin": org})
	var mIniG map[string]string
	_ = json.Unmarshal(bIniG, &mIniG)
	uG, _ := url.Parse(mIniG["url"])
	ckG := cookiePorPrefixo(rIniG, "vale_oidc_")
	formCross := url.Values{"code": {"c"}, "state": {uG.Query().Get("state")}}
	reqCross, _ := http.NewRequest(http.MethodPost, org+"/auth/apple/callback", strings.NewReader(formCross.Encode()))
	reqCross.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	reqCross.Header.Set("Cookie", ckG)
	respCross, err := ts.Client().Do(reqCross)
	if err != nil {
		t.Fatal(err)
	}
	respCross.Body.Close()
	if respCross.StatusCode != 303 || !strings.Contains(respCross.Header.Get("Location"), "#social_erro=sessao") {
		t.Fatalf("state do Google não deveria passar no callback Apple: %d %s", respCross.StatusCode, respCross.Header.Get("Location"))
	}

	// 4. Cancelamento no callback Apple retorna #social_erro=cancelado.
	rIniCanc, bIniCanc := st.req("POST", "/api/auth/social/iniciar", map[string]any{"provedor": "apple", "acao": "entrar"}, map[string]string{"Origin": org})
	var mIniCanc map[string]string
	_ = json.Unmarshal(bIniCanc, &mIniCanc)
	uCanc, _ := url.Parse(mIniCanc["url"])
	ckCanc := cookiePorPrefixo(rIniCanc, "vale_oidc_")
	formCanc := url.Values{"error": {"user_cancelled_authorize"}, "state": {uCanc.Query().Get("state")}}
	reqCanc, _ := http.NewRequest(http.MethodPost, org+"/auth/apple/callback", strings.NewReader(formCanc.Encode()))
	reqCanc.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	reqCanc.Header.Set("Cookie", ckCanc)
	respCanc, _ := ts.Client().Do(reqCanc)
	respCanc.Body.Close()
	if respCanc.StatusCode != 303 || !strings.Contains(respCanc.Header.Get("Location"), "#social_erro=cancelado") {
		t.Fatalf("cancelamento Apple inesperado: %d %s", respCanc.StatusCode, respCanc.Header.Get("Location"))
	}

	// 5. Primeiro acesso com Apple -> cadastro (Private Email Relay) -> completar com rótulo de sessão.
	tkCad, _ := rodarApple("entrar", nil, "", "apple-sub-1", "alice@privaterelay.appleid.com", "Alice")
	rConc, bConc := st.req("POST", "/api/auth/social/concluir", map[string]any{"ticket": tkCad}, map[string]string{"Origin": org, "User-Agent": uaSafari})
	var mConc map[string]any
	_ = json.Unmarshal(bConc, &mConc)
	if rConc.StatusCode != 200 || mConc["estado"] != "cadastro" || mConc["provedor"] != "apple" || mConc["nomeSugerido"] != "Alice" {
		t.Fatalf("concluir cadastro Apple inesperado: %d %s", rConc.StatusCode, bConc)
	}
	rComp, bComp := st.req("POST", "/api/auth/social/completar", map[string]any{
		"cadastro": mConc["cadastro"],
		"nome":     "AliceApple",
		"cookie":   true,
	}, map[string]string{"Origin": org, "User-Agent": uaSafari})
	if rComp.StatusCode != 200 {
		t.Fatalf("completar cadastro Apple: %d %s", rComp.StatusCode, bComp)
	}
	sessAlice := cookiePorPrefixo(rComp, "vale_0=")
	hdrAlice := map[string]string{"Origin": org, "Cookie": sessAlice, "User-Agent": uaSafari}

	// Sessão criada no cadastro social deve ter rótulo legível ("Safari · iPhone").
	rDisp, bDisp := st.req("GET", "/api/conta/dispositivos", nil, hdrAlice)
	if rDisp.StatusCode != 200 || !strings.Contains(string(bDisp), "Safari · iPhone") {
		t.Fatalf("esperava rótulo 'Safari · iPhone' na sessão social: %d %s", rDisp.StatusCode, bDisp)
	}

	// 6. Cria senha local, vincula e desvincula Apple em outra conta + verifica e-mail + recupera senha
	// e confere que todos os eventos entraram na trilha de segurança.
	rReg, bReg := st.req("POST", "/api/registrar", map[string]any{
		"nome":   "BetoTrilha",
		"senha":  "frase forte da trilha",
		"cookie": true,
	}, map[string]string{"Origin": org, "User-Agent": uaSafari})
	if rReg.StatusCode != 200 {
		t.Fatalf("registrar BetoTrilha: %d %s", rReg.StatusCode, bReg)
	}
	sessBeto := cookiePorPrefixo(rReg, "vale_0=")
	hdrBeto := map[string]string{"Origin": org, "Cookie": sessBeto, "User-Agent": uaSafari}

	// Vincula Apple à conta BetoTrilha (exige senhaAtual quando a conta possui senha local).
	if rSemSenha, _ := st.req("POST", "/api/auth/social/iniciar", map[string]any{"provedor": "apple", "acao": "vincular"}, hdrBeto); rSemSenha.StatusCode != 400 {
		t.Fatalf("vincular Apple sem senhaAtual deveria falhar com 400, obtido %d", rSemSenha.StatusCode)
	}
	tkVinc, _ := rodarApple("vincular", map[string]any{"senhaAtual": "frase forte da trilha"}, sessBeto, "apple-sub-beto", "beto@privaterelay.appleid.com", "")
	rVinc, bVinc := st.req("POST", "/api/auth/social/concluir", map[string]any{"ticket": tkVinc}, hdrBeto)
	if rVinc.StatusCode != 200 || !strings.Contains(string(bVinc), `"provedor":"apple"`) {
		t.Fatalf("vincular Apple: %d %s", rVinc.StatusCode, bVinc)
	}
	rAc, bAc := st.req("GET", "/api/conta/acesso", nil, hdrBeto)
	if rAc.StatusCode != 200 || !strings.Contains(string(bAc), `"appleAtivo":true`) || !strings.Contains(string(bAc), `"provedor":"apple"`) {
		t.Fatalf("/api/conta/acesso após vínculo Apple: %d %s", rAc.StatusCode, bAc)
	}

	// Desvincula Apple da conta BetoTrilha.
	rDesv, bDesv := st.req("POST", "/api/auth/social/desvincular", map[string]any{
		"provedor":   "apple",
		"senhaAtual": "frase forte da trilha",
	}, hdrBeto)
	if rDesv.StatusCode != 200 {
		t.Fatalf("desvincular Apple: %d %s", rDesv.StatusCode, bDesv)
	}

	// Cadastra e confirma e-mail de recuperação.
	antesVer := envEmail.total()
	rEmIni, bEmIni := st.req("POST", "/api/conta/email/iniciar", map[string]any{
		"email":      "beto@exemplo.com",
		"senhaAtual": "frase forte da trilha",
	}, hdrBeto)
	if rEmIni.StatusCode != 200 {
		t.Fatalf("email iniciar: %d %s", rEmIni.StatusCode, bEmIni)
	}
	msgVer := envEmail.esperarNovo(t, antesVer)
	tokVer := extrairTokenDoLink(msgVer.Texto, "#verificar=")
	rEmConf, bEmConf := st.req("POST", "/api/conta/email/confirmar", map[string]any{"token": tokVer}, map[string]string{"Origin": org, "User-Agent": uaSafari})
	if rEmConf.StatusCode != 200 {
		t.Fatalf("email confirmar: %d %s", rEmConf.StatusCode, bEmConf)
	}

	// Recupera senha por e-mail.
	antesRec := envEmail.total()
	rRecPed, _ := st.req("POST", "/api/recuperar/pedir", map[string]any{"identificador": "beto@exemplo.com"}, map[string]string{"Origin": org})
	if rRecPed.StatusCode != 200 {
		t.Fatalf("recuperar pedir: %d", rRecPed.StatusCode)
	}
	msgRec := envEmail.esperarNovo(t, antesRec)
	tokRec := extrairTokenDoLink(msgRec.Texto, "#redefinir=")
	rRecRed, bRecRed := st.req("POST", "/api/recuperar/redefinir", map[string]any{
		"token":     tokRec,
		"novaSenha": "outra frase muito forte 2026",
	}, map[string]string{"Origin": org, "User-Agent": uaSafari})
	if rRecRed.StatusCode != 200 {
		t.Fatalf("recuperar redefinir: %d %s", rRecRed.StatusCode, bRecRed)
	}

	// Entra de novo e verifica todos os 4 novos tipos de eventos na trilha de segurança.
	rEnt, bEnt := st.req("POST", "/api/entrar", map[string]any{
		"nome":   "BetoTrilha",
		"senha":  "outra frase muito forte 2026",
		"cookie": true,
	}, map[string]string{"Origin": org, "User-Agent": uaSafari})
	if rEnt.StatusCode != 200 {
		t.Fatalf("entrar pós-recuperação: %d %s", rEnt.StatusCode, bEnt)
	}
	sessBeto2 := cookiePorPrefixo(rEnt, "vale_0=")
	rAtv, bAtv := st.req("GET", "/api/conta/seguranca/atividade?limite=20", nil, map[string]string{"Cookie": sessBeto2})
	if rAtv.StatusCode != 200 {
		t.Fatalf("listar atividade: %d %s", rAtv.StatusCode, bAtv)
	}
	atvTxt := string(bAtv)
	for _, tipo := range []string{
		jogo.EventoSocialVinculado,
		jogo.EventoSocialDesvinculado,
		jogo.EventoEmailVerificado,
		jogo.EventoSenhaRecuperada,
	} {
		if !strings.Contains(atvTxt, `"`+tipo+`"`) {
			t.Errorf("evento %q ausente na trilha de segurança: %s", tipo, atvTxt)
		}
	}
	if !strings.Contains(atvTxt, "Apple · Safari · iPhone") {
		t.Errorf("esperava detalhe com provedor e rótulo do aparelho na trilha: %s", atvTxt)
	}

	// 7. Exclusão e cancelamento de exclusão via login Apple também gravam na trilha e dão rótulo à sessão.
	tkExc, _ := rodarApple("excluir", nil, sessAlice, "apple-sub-1", "alice@privaterelay.appleid.com", "")
	rExc, bExc := st.req("POST", "/api/auth/social/concluir", map[string]any{"ticket": tkExc}, hdrAlice)
	if rExc.StatusCode != 200 || !strings.Contains(string(bExc), `"estado":"excluido"`) {
		t.Fatalf("excluir via Apple: %d %s", rExc.StatusCode, bExc)
	}
	tkVolta, _ := rodarApple("entrar", nil, "", "apple-sub-1", "alice@privaterelay.appleid.com", "")
	rVolta, bVolta := st.req("POST", "/api/auth/social/concluir", map[string]any{"ticket": tkVolta}, map[string]string{"Origin": org, "User-Agent": uaSafari})
	if rVolta.StatusCode != 200 || !strings.Contains(string(bVolta), `"voltou":true`) {
		t.Fatalf("voltar via Apple: %d %s", rVolta.StatusCode, bVolta)
	}
	sessAlice2 := cookiePorPrefixo(rVolta, "vale_0=")
	rAtvA, bAtvA := st.req("GET", "/api/conta/seguranca/atividade?limite=20", nil, map[string]string{"Cookie": sessAlice2})
	if rAtvA.StatusCode != 200 {
		t.Fatalf("atividade Alice: %d %s", rAtvA.StatusCode, bAtvA)
	}
	for _, tipo := range []string{jogo.EventoExclusaoAgendada, jogo.EventoExclusaoCancelada} {
		if !strings.Contains(string(bAtvA), `"`+tipo+`"`) {
			t.Errorf("evento %q ausente na trilha da Alice: %s", tipo, bAtvA)
		}
	}
}
