// OAuth 2.1 para aplicativos que entram no MCP sem chave copiada à mão (ChatGPT e outros clientes remotos).
// Só código de autorização com PKCE S256, clientes públicos registrados na hora e tokens opacos guardados como hash.
package transporte

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

// EscoposOAuth são as permissões disponíveis para aplicativos conectados via OAuth.
var EscoposOAuth = map[string]string{
	"vale:ler":     "Ver o personagem, o andamento, os contratos e o chat por perto",
	"vale:jogar":   "Jogar por você: planos, mercado, contratos, grupo e chat",
	"vale:moderar": "Moderar o vale: alertas, falas, diários e relatos (apenas moderadores)",
}

var todosEscopos = []string{"vale:ler", "vale:jogar"}
var ordemEscoposOAuth = []string{"vale:ler", "vale:jogar", "vale:moderar"}

const (
	oauthMinMs               int64 = 60_000
	oauthHoraMs              int64 = 60 * oauthMinMs
	oauthDiaMs               int64 = 24 * oauthHoraMs
	prazoPedidoOAuth         int64 = 10 * oauthMinMs
	prazoCodigoOAuth         int64 = oauthMinMs
	prazoAcessoOAuth         int64 = oauthHoraMs
	prazoRenovOAuth          int64 = 30 * oauthDiaMs
	prazoMaxAutorizacaoOAuth int64 = 90 * oauthDiaMs
	maxPendentes                   = 5000
	maxPendentesPorIP              = 20
	limiteOAuthAutorizar           = 60
	limiteOAuthRegistrar           = 60
	limiteOAuthToken               = 120  // falhas por IP a cada 10 min (renovações válidas não consomem este balde)
	limiteOAuthTokenBruto          = 1200 // teto bruto de segurança por IP a cada 10 min (conectores hospedados)
	limiteOAuthRevogar             = 60
)

type pedidoOAuth struct {
	cliente  string
	redirect string
	desafio  string
	escopos  []string
	estado   *string
	ip       string
	ate      int64
}

type codigoOAuth struct {
	pedidoOAuth
	conta       int64
	autorizacao *int64
}

// AcessoOAuth identifica a conta e os escopos concedidos por um Bearer token OAuth.
type AcessoOAuth struct {
	Conta   int64
	Escopos map[string]bool
}

type recusaOAuth struct {
	codigo string
	texto  string
}

func (e recusaOAuth) Error() string { return e.texto }

// LerURLPublica valida o endereço público do servidor (fora de localhost, exige https).
func LerURLPublica(texto string) (string, error) {
	u, err := url.Parse(texto)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", fmt.Errorf("URL_PUBLICA inválida.")
	}
	if (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return "", fmt.Errorf("URL_PUBLICA é só o endereço, sem caminho: https://vale.exemplo.com")
	}
	host := strings.ToLower(u.Hostname())
	if u.Scheme != "https" && !(u.Scheme == "http" && loopbackHosts[host]) {
		return "", fmt.Errorf("URL_PUBLICA precisa ser https.")
	}
	return u.Scheme + "://" + u.Host, nil
}

// OpcoesOAuth configura o servidor OAuth 2.1.
type OpcoesOAuth struct {
	Hosts   []string
	AoSair  func(conta int64)
	Excedeu func(req *http.Request, que string, limite int) bool
	IPDe    func(req *http.Request) string
	Agora   func() int64
}

// OAuth implementa descoberta, registro dinâmico, autorização PKCE S256, troca e revogação.
type OAuth struct {
	Recurso   string
	Metadados string

	banco   *jogo.Banco
	base    string
	hosts   map[string]bool
	aoSair  func(conta int64)
	excedeu func(req *http.Request, que string, limite int) bool
	ipDe    func(req *http.Request) string
	agora   func() int64

	mu      sync.Mutex
	pedidos map[string]*pedidoOAuth
	codigos map[string]*codigoOAuth
	parar   chan struct{}
	once    sync.Once
}

// NewOAuth cria o gerenciador OAuth com limpeza periódica a cada minuto.
func NewOAuth(banco *jogo.Banco, base string, o OpcoesOAuth) *OAuth {
	hosts := map[string]bool{}
	for _, h := range o.Hosts {
		h = strings.TrimSpace(strings.ToLower(h))
		if h != "" {
			hosts[h] = true
		}
	}
	aoSair := o.AoSair
	if aoSair == nil {
		aoSair = func(int64) {}
	}
	excedeu := o.Excedeu
	if excedeu == nil {
		excedeu = func(*http.Request, string, int) bool { return false }
	}
	ipDe := o.IPDe
	if ipDe == nil {
		ipDe = func(*http.Request) string { return "" }
	}
	agoraFn := o.Agora
	if agoraFn == nil {
		agoraFn = func() int64 { return time.Now().UnixMilli() }
	}
	oa := &OAuth{
		Recurso:   base + "/mcp",
		Metadados: base + "/.well-known/oauth-protected-resource/mcp",
		banco:     banco,
		base:      base,
		hosts:     hosts,
		aoSair:    aoSair,
		excedeu:   excedeu,
		ipDe:      ipDe,
		agora:     agoraFn,
		pedidos:   map[string]*pedidoOAuth{},
		codigos:   map[string]*codigoOAuth{},
		parar:     make(chan struct{}),
	}
	go func() {
		tk := time.NewTicker(60 * time.Second)
		defer tk.Stop()
		for {
			select {
			case <-tk.C:
				oa.Limpar()
			case <-oa.parar:
				return
			}
		}
	}()
	return oa
}

// Parar encerra a goroutine de limpeza (idempotente).
func (oa *OAuth) Parar() {
	oa.once.Do(func() { close(oa.parar) })
}

// Limpar remove pedidos e códigos expirados e limpa tokens vencidos no banco.
func (oa *OAuth) Limpar() {
	t := oa.agora()
	oa.mu.Lock()
	for k, v := range oa.pedidos {
		if v.ate < t {
			delete(oa.pedidos, k)
		}
	}
	for k, v := range oa.codigos {
		if v.ate+prazoPedidoOAuth < t {
			delete(oa.codigos, k)
		}
	}
	oa.mu.Unlock()
	oa.banco.LimparOAuth(t)
}

// RevogarPendentesDaConta descarta todos os authorization codes em voo pertencentes à conta.
func (oa *OAuth) RevogarPendentesDaConta(conta int64) {
	if oa == nil || conta == 0 {
		return
	}
	oa.mu.Lock()
	for k, c := range oa.codigos {
		if c.conta == conta {
			delete(oa.codigos, k)
		}
	}
	oa.mu.Unlock()
}

var (
	reChatGPTOAuth = regexp.MustCompile(`^/connector/oauth/[\w-]+$`)
	reDesafioPKCE  = regexp.MustCompile(`^[\w-]{43}$`)
	reVerifierPKCE = regexp.MustCompile(`^[A-Za-z0-9._~-]{43,128}$`)
)

func (oa *OAuth) redirectAceito(texto string) bool {
	if len(texto) > 500 || strings.Contains(texto, "#") {
		return false
	}
	u, err := url.Parse(texto)
	if err != nil || u.Scheme == "" || u.Host == "" || u.Fragment != "" || u.User != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if u.Scheme == "http" {
		return loopbackHosts[host]
	}
	if u.Scheme != "https" || u.Port() != "" {
		return false
	}
	return (host == "chatgpt.com" && (u.Path == "/connector_platform_oauth_redirect" || reChatGPTOAuth.MatchString(u.Path))) || oa.hosts[host]
}

func mesmoRedirect(registrado, pedido string) bool {
	if registrado == pedido {
		return true
	}
	a, err1 := url.Parse(registrado)
	b, err2 := url.Parse(pedido)
	if err1 != nil || err2 != nil || a.Scheme != "http" || !loopbackHosts[strings.ToLower(a.Hostname())] {
		return false
	}
	a.Host = a.Hostname()
	b.Host = b.Hostname()
	return a.String() == b.String()
}

func lerEscoposOAuth(texto string) ([]string, error) {
	texto = strings.TrimSpace(texto)
	if texto == "" {
		return []string{"vale:ler"}, nil
	}
	partes := strings.Fields(texto)
	vistos := map[string]bool{}
	for _, e := range partes {
		if _, ok := EscoposOAuth[e]; !ok && e != "offline_access" {
			return nil, recusaOAuth{codigo: "invalid_scope", texto: "Escopos aceitos: " + strings.Join(ordemEscoposOAuth, " ") + "."}
		}
		vistos[e] = true
	}
	out := []string{}
	for _, e := range ordemEscoposOAuth {
		if e == "vale:ler" || vistos[e] {
			out = append(out, e)
		}
	}
	return out, nil
}

func limparNomeCliente(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == ' ' || r == '.' || r == '_' || r == '(' || r == ')' || r == '-' {
			b.WriteRune(r)
		}
	}
	s := strings.TrimSpace(b.String())
	runes := []rune(s)
	if len(runes) > 60 {
		s = string(runes[:60])
	}
	if s == "" {
		return "Aplicativo sem nome"
	}
	return s
}

// Registrar cria um novo cliente público OAuth 2.1.
func (oa *OAuth) Registrar(j map[string]any) (map[string]any, error) {
	lista, ok := j["redirect_uris"].([]any)
	if !ok || len(lista) == 0 || len(lista) > 5 {
		return nil, recusaOAuth{codigo: "invalid_redirect_uri", texto: "redirect_uris: de 1 a 5 endereços de aplicativos aceitos por este servidor."}
	}
	redirects := make([]string, 0, len(lista))
	for _, item := range lista {
		s, ok := item.(string)
		if !ok || !oa.redirectAceito(s) {
			return nil, recusaOAuth{codigo: "invalid_redirect_uri", texto: "redirect_uris: de 1 a 5 endereços de aplicativos aceitos por este servidor."}
		}
		redirects = append(redirects, s)
	}
	nomeRaw, _ := j["client_name"].(string)
	nome := limparNomeCliente(nomeRaw)
	id := jogo.NovoToken("vc_", 16)
	t := oa.agora()
	if !oa.banco.CriarClienteOAuth(id, nome, redirects, t) {
		return nil, recusaOAuth{codigo: "temporarily_unavailable", texto: "Registros demais. Tente mais tarde."}
	}
	return map[string]any{
		"client_id":                  id,
		"client_id_issued_at":        t / 1000,
		"client_name":                nome,
		"redirect_uris":              redirects,
		"grant_types":                []string{"authorization_code", "refresh_token"},
		"response_types":             []string{"code"},
		"token_endpoint_auth_method": "none",
		"scope":                      strings.Join(todosEscopos, " "),
	}, nil
}

func (oa *OAuth) responderRedirect(redirect string, estado *string, campos map[string]string) string {
	u, err := url.Parse(redirect)
	if err != nil {
		return redirect
	}
	q := u.Query()
	for k, v := range campos {
		q.Set(k, v)
	}
	if estado != nil {
		q.Set("state", *estado)
	}
	q.Set("iss", oa.base)
	u.RawQuery = q.Encode()
	return u.String()
}

// Autorizar valida o pedido de autorização e devolve a URL de redirecionamento.
func (oa *OAuth) Autorizar(q url.Values) (string, error) {
	return oa.AutorizarComIP(q, "")
}

// AutorizarComIP valida o pedido de autorização aplicando cota por IP e despejo do mais antigo no teto global.
func (oa *OAuth) AutorizarComIP(q url.Values, ip string) (string, error) {
	um := func(k string) (*string, error) {
		l := q[k]
		if len(l) > 1 {
			return nil, recusaOAuth{codigo: "invalid_request", texto: k + " repetido."}
		}
		if len(l) == 0 {
			return nil, nil
		}
		v := l[0]
		return &v, nil
	}
	cid, err := um("client_id")
	if err != nil {
		return "", err
	}
	cidVal := ""
	if cid != nil {
		cidVal = *cid
	}
	cliente, ok := oa.banco.ClienteOAuth(cidVal)
	if !ok {
		return "", recusaOAuth{codigo: "invalid_client", texto: "Este aplicativo não está registrado aqui. Conecte de novo a partir dele."}
	}
	redirectPtr, err := um("redirect_uri")
	if err != nil {
		return "", err
	}
	redirect := ""
	if redirectPtr != nil {
		redirect = *redirectPtr
	}
	registrado := false
	for _, r := range cliente.Redirects {
		if mesmoRedirect(r, redirect) {
			registrado = true
			break
		}
	}
	if redirect == "" || !oa.redirectAceito(redirect) || !registrado {
		return "", recusaOAuth{codigo: "invalid_request", texto: "O endereço de retorno não é o que o aplicativo registrou."}
	}
	var estado *string
	falha := func(codigo, texto string) (string, error) {
		return oa.responderRedirect(redirect, estado, map[string]string{"error": codigo, "error_description": texto}), nil
	}
	estado, err = um("state")
	if err != nil {
		return falha("invalid_request", err.Error())
	}
	if estado != nil && len(*estado) > 2000 {
		estado = nil
		return falha("invalid_request", "state grande demais.")
	}
	respType, err := um("response_type")
	if err != nil {
		return falha("invalid_request", err.Error())
	}
	if respType == nil || *respType != "code" {
		return falha("unsupported_response_type", "Use response_type=code.")
	}
	desafio, err := um("code_challenge")
	if err != nil {
		return falha("invalid_request", err.Error())
	}
	metodo, err := um("code_challenge_method")
	if err != nil {
		return falha("invalid_request", err.Error())
	}
	if metodo == nil || *metodo != "S256" || desafio == nil || !reDesafioPKCE.MatchString(*desafio) {
		return falha("invalid_request", "PKCE com S256 é obrigatório.")
	}
	recurso, err := um("resource")
	if err != nil {
		return falha("invalid_request", err.Error())
	}
	if recurso != nil && *recurso != oa.Recurso {
		return falha("invalid_target", "O recurso é "+oa.Recurso+".")
	}
	scopePtr, err := um("scope")
	if err != nil {
		return falha("invalid_request", err.Error())
	}
	scopeVal := ""
	if scopePtr != nil {
		scopeVal = *scopePtr
	}
	escopos, err := lerEscoposOAuth(scopeVal)
	if err != nil {
		if r, ok := err.(recusaOAuth); ok {
			return falha(r.codigo, r.texto)
		}
		return "", err
	}
	now := oa.agora()
	oa.mu.Lock()
	defer oa.mu.Unlock()
	if ip != "" {
		qtdIP := 0
		var antigoIP string
		var ateAntigoIP int64
		for k, v := range oa.pedidos {
			if v.ate <= now {
				delete(oa.pedidos, k)
				continue
			}
			if v.ip == ip {
				qtdIP++
				if antigoIP == "" || v.ate < ateAntigoIP {
					antigoIP = k
					ateAntigoIP = v.ate
				}
			}
		}
		if qtdIP >= maxPendentesPorIP && antigoIP != "" {
			delete(oa.pedidos, antigoIP)
		}
	}
	if len(oa.pedidos) >= maxPendentes {
		var maisAntigo string
		var ateAntigo int64
		for k, v := range oa.pedidos {
			if v.ate <= now {
				delete(oa.pedidos, k)
				continue
			}
			if maisAntigo == "" || v.ate < ateAntigo {
				maisAntigo = k
				ateAntigo = v.ate
			}
		}
		if len(oa.pedidos) >= maxPendentes && maisAntigo != "" {
			delete(oa.pedidos, maisAntigo)
		}
	}
	id := jogo.NovoToken("", 32)
	oa.pedidos[id] = &pedidoOAuth{
		cliente: cliente.ID, redirect: redirect, desafio: *desafio, escopos: escopos, estado: estado, ip: ip, ate: now + prazoPedidoOAuth,
	}
	return "/autorizar?pedido=" + id, nil
}

// VerPedido devolve os dados para a página de consentimento, ou nil se inválido/expirado.
func (oa *OAuth) VerPedido(id string) map[string]any {
	oa.mu.Lock()
	p := oa.pedidos[id]
	if p != nil && p.ate <= oa.agora() {
		p = nil
	}
	oa.mu.Unlock()
	if p == nil {
		return nil
	}
	c, ok := oa.banco.ClienteOAuth(p.cliente)
	if !ok {
		return nil
	}
	u, _ := url.Parse(p.redirect)
	escopos := make([]map[string]string, 0, len(p.escopos))
	for _, e := range p.escopos {
		escopos = append(escopos, map[string]string{"id": e, "texto": EscoposOAuth[e]})
	}
	destino := ""
	if u != nil {
		destino = u.Host
	}
	return map[string]any{
		"aplicativo": c.Nome,
		"destino":    destino,
		"escopos":    escopos,
	}
}

// Consentir registra a decisão do usuário e devolve a URL de retorno (ou "" se o pedido expirou).
func (oa *OAuth) Consentir(conta int64, id string, sim bool, escoposPedido []string, filtrar bool) string {
	oa.mu.Lock()
	p := oa.pedidos[id]
	if p == nil || p.ate <= oa.agora() {
		oa.mu.Unlock()
		return ""
	}
	delete(oa.pedidos, id)
	if !sim || oa.banco.ExclusaoMarcada(conta) {
		oa.mu.Unlock()
		return oa.responderRedirect(p.redirect, p.estado, map[string]string{"error": "access_denied", "error_description": "A pessoa recusou."})
	}
	aceitos := p.escopos
	if filtrar {
		marcados := map[string]bool{}
		for _, e := range escoposPedido {
			marcados[e] = true
		}
		aceitos = []string{}
		for _, e := range p.escopos {
			if e == "vale:ler" || marcados[e] {
				aceitos = append(aceitos, e)
			}
		}
	}
	codigo := jogo.NovoToken("vco_", 32)
	oa.codigos[codigo] = &codigoOAuth{
		pedidoOAuth: pedidoOAuth{
			cliente: p.cliente, redirect: p.redirect, desafio: p.desafio, escopos: aceitos, estado: p.estado, ate: oa.agora() + prazoCodigoOAuth,
		},
		conta: conta,
	}
	oa.mu.Unlock()
	return oa.responderRedirect(p.redirect, p.estado, map[string]string{"code": codigo})
}

func (oa *OAuth) emitir(autorizacao, criadoEm int64, escopos, todos []string) (map[string]any, error) {
	at := jogo.NovoToken("vat_", 32)
	rt := jogo.NovoToken("vrt_", 32)
	t := oa.agora()
	expAcesso := t + prazoAcessoOAuth
	expRenov := t + prazoRenovOAuth
	if criadoEm > 0 {
		teto := criadoEm + prazoMaxAutorizacaoOAuth
		if t >= teto {
			return nil, recusaOAuth{codigo: "invalid_grant", texto: "Autorização expirada. Conecte de novo."}
		}
		if expAcesso > teto {
			expAcesso = teto
		}
		if expRenov > teto {
			expRenov = teto
		}
	}
	if err := oa.banco.GuardarTokenOAuth(at, "acesso", autorizacao, strings.Join(escopos, " "), expAcesso); err != nil {
		if errors.Is(err, jogo.ErrAutorizacaoInvalida) {
			return nil, recusaOAuth{codigo: "invalid_grant", texto: "Acesso revogado. Conecte de novo."}
		}
		return nil, err
	}
	if err := oa.banco.GuardarTokenOAuth(rt, "renovacao", autorizacao, strings.Join(todos, " "), expRenov); err != nil {
		if errors.Is(err, jogo.ErrAutorizacaoInvalida) {
			return nil, recusaOAuth{codigo: "invalid_grant", texto: "Acesso revogado. Conecte de novo."}
		}
		return nil, err
	}
	expiresIn := (expAcesso - t) / 1000
	if expiresIn < 1 {
		expiresIn = 1
	}
	return map[string]any{
		"access_token":  at,
		"token_type":    "Bearer",
		"expires_in":    expiresIn,
		"refresh_token": rt,
		"scope":         strings.Join(escopos, " "),
	}, nil
}

func (oa *OAuth) derrubar(autorizacao int64) {
	if conta, ok := oa.banco.ApagarAutorizacao(autorizacao); ok {
		oa.aoSair(conta)
	}
}

// Trocar atende authorization_code e refresh_token.
func (oa *OAuth) Trocar(q url.Values) (map[string]any, error) {
	nao := func(texto string) error { return recusaOAuth{codigo: "invalid_grant", texto: texto} }
	cliente := q.Get("client_id")
	cli, ok := oa.banco.ClienteOAuth(cliente)
	if !ok {
		return nil, recusaOAuth{codigo: "invalid_client", texto: "Aplicativo desconhecido."}
	}
	if _, hasRec := q["resource"]; hasRec && q.Get("resource") != oa.Recurso {
		return nil, recusaOAuth{codigo: "invalid_target", texto: "O recurso é " + oa.Recurso + "."}
	}
	switch q.Get("grant_type") {
	case "authorization_code":
		code := q.Get("code")
		oa.mu.Lock()
		c := oa.codigos[code]
		if c == nil || c.cliente != cliente {
			oa.mu.Unlock()
			return nil, nao("Código inválido.")
		}
		if c.autorizacao != nil {
			authID := *c.autorizacao
			oa.mu.Unlock()
			oa.derrubar(authID)
			return nil, nao("Código já usado: o acesso que ele deu foi revogado.")
		}
		if c.ate <= oa.agora() {
			oa.mu.Unlock()
			return nil, nao("Código vencido.")
		}
		if q.Get("redirect_uri") != c.redirect {
			oa.mu.Unlock()
			return nil, nao("redirect_uri diferente do pedido.")
		}
		prova := q.Get("code_verifier")
		if !reVerifierPKCE.MatchString(prova) || !jogo.Iguais([]byte(jogo.DesafioPKCE(prova)), []byte(c.desafio)) {
			delete(oa.codigos, code)
			oa.mu.Unlock()
			return nil, nao("PKCE não confere.")
		}
		if oa.banco.ExclusaoMarcada(c.conta) {
			delete(oa.codigos, code)
			oa.mu.Unlock()
			return nil, nao("Conta desativada.")
		}
		criadoEm := oa.agora()
		authID, err := oa.banco.CriarAutorizacao(c.conta, cliente, strings.Join(c.escopos, " "), oa.Recurso, criadoEm)
		if err != nil {
			oa.mu.Unlock()
			return nil, err
		}
		c.autorizacao = &authID
		escopos := append([]string(nil), c.escopos...)
		contaAuth := c.conta
		oa.mu.Unlock()
		_ = oa.banco.RegistrarEventoSeguranca(contaAuth, jogo.EventoOAuthAutorizado, cli.Nome, criadoEm)
		return oa.emitir(authID, criadoEm, escopos, escopos)

	case "refresh_token":
		rt := q.Get("refresh_token")
		t, ok := oa.banco.TokenOAuth(rt, "renovacao")
		if !ok || t.Cliente != cliente || t.Recurso != oa.Recurso {
			return nil, nao("Token inválido.")
		}
		if oa.banco.ExclusaoMarcada(t.Conta) {
			oa.derrubar(t.Autorizacao)
			return nil, nao("Conta desativada.")
		}
		if t.Usado != 0 {
			oa.derrubar(t.Autorizacao)
			return nil, nao("Token já usado: por segurança, o acesso foi revogado. Conecte de novo.")
		}
		now := oa.agora()
		if t.Expira <= now {
			return nil, nao("Token vencido.")
		}
		if t.AutorizacaoCriada > 0 && now >= t.AutorizacaoCriada+prazoMaxAutorizacaoOAuth {
			oa.derrubar(t.Autorizacao)
			return nil, nao("Autorização expirada. Conecte de novo.")
		}
		tem := strings.Fields(t.Escopos)
		temSet := map[string]bool{}
		for _, e := range tem {
			temSet[e] = true
		}
		quer := tem
		if s := q.Get("scope"); s != "" {
			var err error
			quer, err = lerEscoposOAuth(s)
			if err != nil {
				return nil, err
			}
		}
		for _, e := range quer {
			if !temSet[e] {
				return nil, recusaOAuth{codigo: "invalid_scope", texto: "Não dá para pedir mais do que foi autorizado."}
			}
		}
		gastou, err := oa.banco.GastarTokenOAuth(rt)
		if err != nil {
			return nil, err
		}
		if !gastou {
			oa.derrubar(t.Autorizacao)
			return nil, nao("Token já usado: por segurança, o acesso foi revogado. Conecte de novo.")
		}
		return oa.emitir(t.Autorizacao, t.AutorizacaoCriada, quer, tem)
	default:
		return nil, recusaOAuth{codigo: "unsupported_grant_type", texto: "Use authorization_code ou refresh_token."}
	}
}

// Revogar revoga o acesso ligado a um token (exige client_id e token; se não existir, responde OK conforme RFC 7009).
func (oa *OAuth) Revogar(q url.Values) error {
	cid := strings.TrimSpace(q.Get("client_id"))
	s := strings.TrimSpace(q.Get("token"))
	if cid == "" || s == "" {
		return recusaOAuth{codigo: "invalid_request", texto: "Informe client_id e token."}
	}
	t, ok := oa.banco.TokenOAuth(s, "renovacao")
	if !ok {
		t, ok = oa.banco.TokenOAuth(s, "acesso")
	}
	if ok && t.Cliente == cid {
		oa.derrubar(t.Autorizacao)
	}
	return nil
}

// Acesso devolve a conta e os escopos de um token de acesso válido para este recurso.
func (oa *OAuth) Acesso(token string) *AcessoOAuth {
	t, ok := oa.banco.TokenOAuth(token, "acesso")
	now := oa.agora()
	if !ok || t.Expira <= now || t.Recurso != oa.Recurso {
		return nil
	}
	if t.AutorizacaoCriada > 0 && now >= t.AutorizacaoCriada+prazoMaxAutorizacaoOAuth {
		return nil
	}
	escopos := map[string]bool{}
	for _, e := range strings.Fields(t.Escopos) {
		escopos[e] = true
	}
	return &AcessoOAuth{Conta: t.Conta, Escopos: escopos}
}

// Conectados lista os aplicativos autorizados por uma conta.
func (oa *OAuth) Conectados(conta int64) []map[string]any {
	lista := oa.banco.Autorizacoes(conta)
	out := make([]map[string]any, 0, len(lista))
	for _, a := range lista {
		joga := false
		for _, e := range strings.Fields(a.Escopos) {
			if e == "vale:jogar" {
				joga = true
				break
			}
		}
		out = append(out, map[string]any{
			"id":         a.ID,
			"aplicativo": a.Nome,
			"desde":      a.Criado,
			"joga":       joga,
		})
	}
	return out
}

// Desconectar revoga uma autorização pertencente à conta.
func (oa *OAuth) Desconectar(conta, id int64) bool {
	for _, a := range oa.banco.Autorizacoes(conta) {
		if a.ID == id {
			oa.derrubar(id)
			_ = oa.banco.RegistrarEventoSeguranca(conta, jogo.EventoOAuthRevogado, a.Nome, oa.agora())
			return true
		}
	}
	return false
}

// Atender trata as rotas /.well-known/oauth-* e /oauth/*. Devolve false se a rota não for OAuth.
func (oa *OAuth) Atender(w http.ResponseWriter, req *http.Request) bool {
	jsonResp := func(status int, corpo any) bool {
		w.Header().Set("content-type", "application/json; charset=utf-8")
		w.Header().Set("cache-control", "no-store")
		w.Header().Set("pragma", "no-cache")
		w.Header().Set("x-content-type-options", "nosniff")
		w.Header().Set("referrer-policy", "no-referrer")
		w.Header().Set("x-frame-options", "DENY")
		w.WriteHeader(status)
		b, _ := json.Marshal(corpo)
		_, _ = w.Write(b)
		return true
	}
	r := req.URL.Path
	if r == "/.well-known/oauth-protected-resource" || r == "/.well-known/oauth-protected-resource/mcp" {
		return jsonResp(http.StatusOK, map[string]any{
			"resource":                 oa.Recurso,
			"authorization_servers":    []string{oa.base},
			"scopes_supported":         ordemEscoposOAuth,
			"bearer_methods_supported": []string{"header"},
			"resource_name":            "Vale dos Ecos",
		})
	}
	if r == "/.well-known/oauth-authorization-server" {
		return jsonResp(http.StatusOK, map[string]any{
			"issuer":                                         oa.base,
			"authorization_endpoint":                         oa.base + "/oauth/autorizar",
			"token_endpoint":                                 oa.base + "/oauth/token",
			"registration_endpoint":                          oa.base + "/oauth/registrar",
			"revocation_endpoint":                            oa.base + "/oauth/revogar",
			"scopes_supported":                               ordemEscoposOAuth,
			"response_types_supported":                       []string{"code"},
			"response_modes_supported":                       []string{"query"},
			"grant_types_supported":                          []string{"authorization_code", "refresh_token"},
			"code_challenge_methods_supported":               []string{"S256"},
			"token_endpoint_auth_methods_supported":          []string{"none"},
			"revocation_endpoint_auth_methods_supported":     []string{"none"},
			"authorization_response_iss_parameter_supported": true,
			"client_id_metadata_document_supported":          false,
		})
	}
	if !strings.HasPrefix(r, "/oauth/") {
		return false
	}
	responderRecusa := func(err error) bool {
		if rc, ok := err.(recusaOAuth); ok {
			status := http.StatusBadRequest
			if rc.codigo == "invalid_client" {
				status = http.StatusUnauthorized
			}
			return jsonResp(status, map[string]string{"error": rc.codigo, "error_description": rc.texto})
		}
		return jsonResp(http.StatusInternalServerError, map[string]string{"error": "server_error", "error_description": "Erro interno."})
	}
	if r == "/oauth/autorizar" && req.Method == http.MethodGet {
		if oa.excedeu(req, "autorizar", limiteOAuthAutorizar) {
			return responderRecusa(recusaOAuth{codigo: "temporarily_unavailable", texto: "Muitas tentativas. Espere alguns minutos."})
		}
		loc, err := oa.AutorizarComIP(req.URL.Query(), oa.ipDe(req))
		if err != nil {
			return responderRecusa(err)
		}
		w.Header().Set("location", loc)
		w.Header().Set("cache-control", "no-store")
		w.Header().Set("referrer-policy", "no-referrer")
		w.WriteHeader(http.StatusFound)
		return true
	}
	if req.Method != http.MethodPost {
		return jsonResp(http.StatusMethodNotAllowed, map[string]string{"error": "invalid_request", "error_description": "Método não permitido."})
	}
	if r != "/oauth/registrar" && r != "/oauth/token" && r != "/oauth/revogar" {
		return jsonResp(http.StatusNotFound, map[string]string{"error": "invalid_request", "error_description": "Não existe."})
	}
	if r == "/oauth/registrar" && oa.excedeu(req, "registrar", limiteOAuthRegistrar) {
		w.Header().Set("retry-after", "600")
		return jsonResp(http.StatusTooManyRequests, map[string]string{"error": "temporarily_unavailable", "error_description": "Muitos registros. Espere alguns minutos."})
	}
	if r == "/oauth/token" && oa.excedeu(req, "oauth_token_bruto", limiteOAuthTokenBruto) {
		w.Header().Set("retry-after", "600")
		return jsonResp(http.StatusTooManyRequests, map[string]string{"error": "temporarily_unavailable", "error_description": "Muitas tentativas. Espere alguns minutos."})
	}
	if r == "/oauth/revogar" && oa.excedeu(req, "oauth_revogar", limiteOAuthRevogar) {
		w.Header().Set("retry-after", "600")
		return jsonResp(http.StatusTooManyRequests, map[string]string{"error": "temporarily_unavailable", "error_description": "Muitas tentativas. Espere alguns minutos."})
	}
	defer req.Body.Close()
	raw, err := io.ReadAll(http.MaxBytesReader(w, req.Body, 16_385))
	if err != nil || len(raw) > 16_384 {
		return responderRecusa(recusaOAuth{codigo: "invalid_request", texto: "Pedido grande demais."})
	}
	tipo := strings.ToLower(req.Header.Get("Content-Type"))
	if r == "/oauth/registrar" {
		var j map[string]any
		if !strings.HasPrefix(tipo, "application/json") || json.Unmarshal(raw, &j) != nil || j == nil {
			return responderRecusa(recusaOAuth{codigo: "invalid_client_metadata", texto: "Envie JSON."})
		}
		res, err := oa.Registrar(j)
		if err != nil {
			return responderRecusa(err)
		}
		return jsonResp(http.StatusCreated, res)
	}
	falhaToken := func(err error) bool {
		if r == "/oauth/token" && oa.excedeu(req, "oauth_token", limiteOAuthToken) {
			w.Header().Set("retry-after", "600")
			return jsonResp(http.StatusTooManyRequests, map[string]string{"error": "temporarily_unavailable", "error_description": "Muitas tentativas. Espere alguns minutos."})
		}
		return responderRecusa(err)
	}
	if !strings.HasPrefix(tipo, "application/x-www-form-urlencoded") {
		return falhaToken(recusaOAuth{codigo: "invalid_request", texto: "Envie como formulário."})
	}
	q, err := url.ParseQuery(string(raw))
	if err != nil {
		return falhaToken(recusaOAuth{codigo: "invalid_request", texto: "Formulário inválido."})
	}
	for k, vals := range q {
		if len(vals) > 1 {
			return falhaToken(recusaOAuth{codigo: "invalid_request", texto: k + " repetido."})
		}
	}
	if r == "/oauth/token" {
		res, err := oa.Trocar(q)
		if err != nil {
			return falhaToken(err)
		}
		return jsonResp(http.StatusOK, res)
	}
	if err := oa.Revogar(q); err != nil {
		return responderRecusa(err)
	}
	return jsonResp(http.StatusOK, map[string]any{})
}
