package transporte

// Fluxo de login social (Google OIDC e Sign in with Apple) compatível com __Host-vale SameSite=Strict:
// estado PKCE/nonce preso a cookie temporário (SameSite=Lax no Google GET; SameSite=None; Secure no Apple form_post),
// callback redireciona via 303 See Other com ticket único de 60 s no fragmento (#social=...) e conclusão same-origin.

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	"golang.org/x/text/unicode/norm"
)

const (
	prazoEstadoOIDC         int64 = 10 * 60_000 // 10 min para completar no Google
	prazoTicketSocial       int64 = 60_000      // 60 s para handoff same-origin
	prazoCadastroSocial     int64 = 10 * 60_000 // 10 min para escolher nome e visual
	maxPendentesSocial            = 5000
	maxPendentesSocialPorIP       = 20
	limiteSocial                  = 30
)

type estadoOIDC struct {
	provedor     string
	acao         string // "entrar", "autorizar", "vincular", "excluir"
	contaAlvo    int64
	pedidoOAuth  string
	outro        bool
	origem       string // "", "excluir"
	ip           string
	codeVerifier string
	nonce        string
	cookieHash   string
	ate          int64
}

type ticketSocial struct {
	provedor        string
	acao            string
	contaAlvo       int64
	pedidoOAuth     string
	outro           bool
	sujeito         string
	email           string
	emailVerificado bool
	nomeSocial      string
	ate             int64
}

type cadastroSocial struct {
	provedor string
	sujeito  string
	email    string
	ate      int64
}

// ControladorSocial mantém estados OIDC, handoff tickets de 60 s e tokens de cadastro social.
type ControladorSocial struct {
	google *ClienteGoogleOIDC
	apple  *ClienteApple
	base   string
	agora  func() int64

	mu        sync.Mutex
	estados   map[string]*estadoOIDC
	tickets   map[string]*ticketSocial
	cadastros map[string]*cadastroSocial
	parar     chan struct{}
	once      sync.Once
}

// NewControladorSocial cria o controlador social com Google OIDC e limpeza periódica a cada 60 s.
func NewControladorSocial(google *ClienteGoogleOIDC, base string, agoraFn func() int64) *ControladorSocial {
	return NewControladorSocialProvedores(google, nil, base, agoraFn)
}

// NewControladorSocialProvedores cria o controlador social com Google OIDC e/ou Sign in with Apple.
func NewControladorSocialProvedores(google *ClienteGoogleOIDC, apple *ClienteApple, base string, agoraFn func() int64) *ControladorSocial {
	if (google == nil && apple == nil) || base == "" {
		return nil
	}
	if agoraFn == nil {
		agoraFn = func() int64 { return time.Now().UnixMilli() }
	}
	c := &ControladorSocial{
		google:    google,
		apple:     apple,
		base:      strings.TrimRight(base, "/"),
		agora:     agoraFn,
		estados:   map[string]*estadoOIDC{},
		tickets:   map[string]*ticketSocial{},
		cadastros: map[string]*cadastroSocial{},
		parar:     make(chan struct{}),
	}
	go func() {
		tk := time.NewTicker(60 * time.Second)
		defer tk.Stop()
		for {
			select {
			case <-tk.C:
				c.Limpar()
			case <-c.parar:
				return
			}
		}
	}()
	return c
}

// Parar encerra a goroutine de limpeza (idempotente).
func (c *ControladorSocial) Parar() {
	if c == nil {
		return
	}
	c.once.Do(func() { close(c.parar) })
}

// Limpar remove estados, tickets e cadastros vencidos.
func (c *ControladorSocial) Limpar() {
	if c == nil {
		return
	}
	t := c.agora()
	c.mu.Lock()
	for k, v := range c.estados {
		if v.ate <= t {
			delete(c.estados, k)
		}
	}
	for k, v := range c.tickets {
		if v.ate <= t {
			delete(c.tickets, k)
		}
	}
	for k, v := range c.cadastros {
		if v.ate <= t {
			delete(c.cadastros, k)
		}
	}
	c.mu.Unlock()
}

// RedirectURI devolve o callback público configurado para Google OIDC.
func (c *ControladorSocial) RedirectURI() string {
	return c.base + "/auth/google/callback"
}

// RedirectURIApple devolve o callback público configurado para Sign in with Apple (form_post).
func (c *ControladorSocial) RedirectURIApple() string {
	return c.base + "/auth/apple/callback"
}

func (c *ControladorSocial) iniciarEstado(est *estadoOIDC) (state, challenge, cookieVal string, ok bool) {
	verifier := jogo.NovoToken("", 32)
	nonce := jogo.NovoToken("", 32)
	state = jogo.NovoToken("", 32)
	cookieVal = jogo.NovoToken("", 32)
	now := c.agora()
	est.codeVerifier = verifier
	est.nonce = nonce
	est.cookieHash = jogo.Resumo(cookieVal)
	est.ate = now + prazoEstadoOIDC

	c.mu.Lock()
	defer c.mu.Unlock()
	if est.ip != "" {
		qtdIP := 0
		var antigoIP string
		var ateAntigoIP int64
		for k, v := range c.estados {
			if v.ate <= now {
				delete(c.estados, k)
				continue
			}
			if v.ip == est.ip {
				qtdIP++
				if antigoIP == "" || v.ate < ateAntigoIP {
					antigoIP = k
					ateAntigoIP = v.ate
				}
			}
		}
		if qtdIP >= maxPendentesSocialPorIP && antigoIP != "" {
			delete(c.estados, antigoIP)
		}
	}
	if len(c.estados) >= maxPendentesSocial {
		var maisAntigo string
		var ateAntigo int64
		for k, v := range c.estados {
			if v.ate <= now {
				delete(c.estados, k)
				continue
			}
			if maisAntigo == "" || v.ate < ateAntigo {
				maisAntigo = k
				ateAntigo = v.ate
			}
		}
		if len(c.estados) >= maxPendentesSocial && maisAntigo != "" {
			delete(c.estados, maisAntigo)
		}
	}
	c.estados[state] = est
	return state, jogo.DesafioPKCE(verifier), cookieVal, true
}

func (c *ControladorSocial) consumirEstado(state, cookieVal, provedor string) (*estadoOIDC, bool) {
	if state == "" {
		return nil, false
	}
	c.mu.Lock()
	est := c.estados[state]
	delete(c.estados, state)
	c.mu.Unlock()
	if est == nil || est.ate <= c.agora() {
		return nil, false
	}
	if provedor != "" && est.provedor != provedor {
		return nil, false
	}
	if cookieVal == "" || !jogo.Iguais([]byte(jogo.Resumo(cookieVal)), []byte(est.cookieHash)) {
		return nil, false
	}
	return est, true
}

func (c *ControladorSocial) criarTicket(tk *ticketSocial) (string, bool) {
	tok := jogo.NovoToken("", 32)
	now := c.agora()
	tk.ate = now + prazoTicketSocial
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.tickets) >= maxPendentesSocial {
		var maisAntigo string
		var ateAntigo int64
		for k, v := range c.tickets {
			if v.ate <= now {
				delete(c.tickets, k)
				continue
			}
			if maisAntigo == "" || v.ate < ateAntigo {
				maisAntigo = k
				ateAntigo = v.ate
			}
		}
		if len(c.tickets) >= maxPendentesSocial && maisAntigo != "" {
			delete(c.tickets, maisAntigo)
		}
	}
	c.tickets[tok] = tk
	return tok, true
}

func (c *ControladorSocial) consumirTicket(tok string) (*ticketSocial, bool) {
	if tok == "" {
		return nil, false
	}
	c.mu.Lock()
	tk := c.tickets[tok]
	delete(c.tickets, tok)
	c.mu.Unlock()
	if tk == nil || tk.ate <= c.agora() {
		return nil, false
	}
	return tk, true
}

func (c *ControladorSocial) criarCadastro(provedor, sujeito, email string) (string, bool) {
	tok := jogo.NovoToken("", 32)
	now := c.agora()
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.cadastros) >= maxPendentesSocial {
		var maisAntigo string
		var ateAntigo int64
		for k, v := range c.cadastros {
			if v.ate <= now {
				delete(c.cadastros, k)
				continue
			}
			if maisAntigo == "" || v.ate < ateAntigo {
				maisAntigo = k
				ateAntigo = v.ate
			}
		}
		if len(c.cadastros) >= maxPendentesSocial && maisAntigo != "" {
			delete(c.cadastros, maisAntigo)
		}
	}
	c.cadastros[tok] = &cadastroSocial{
		provedor: provedor,
		sujeito:  sujeito,
		email:    email,
		ate:      now + prazoCadastroSocial,
	}
	return tok, true
}

func (c *ControladorSocial) consultarCadastro(tok string) (*cadastroSocial, bool) {
	if tok == "" {
		return nil, false
	}
	c.mu.Lock()
	cad := c.cadastros[tok]
	c.mu.Unlock()
	if cad == nil || cad.ate <= c.agora() {
		return nil, false
	}
	copia := *cad
	return &copia, true
}

func (c *ControladorSocial) consumirCadastro(tok string) {
	if tok == "" {
		return
	}
	c.mu.Lock()
	delete(c.cadastros, tok)
	c.mu.Unlock()
}

// SugerirNomePersonagem deriva uma sugestão válida (3..16 chars, começando por letra) do nome ou e-mail Google.
func SugerirNomePersonagem(nomeGoogle, email string) string {
	candidatos := []string{}
	if n := strings.TrimSpace(nomeGoogle); n != "" {
		if partes := strings.Fields(n); len(partes) > 0 {
			candidatos = append(candidatos, partes[0])
		}
	}
	if idx := strings.IndexByte(email, '@'); idx > 0 {
		candidatos = append(candidatos, email[:idx])
	}
	for _, raw := range candidatos {
		decomp := norm.NFD.String(raw)
		var b strings.Builder
		for _, r := range decomp {
			if unicode.Is(unicode.Mn, r) {
				continue
			}
			if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' {
				if b.Len() == 0 && !((r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z')) {
					continue
				}
				b.WriteRune(r)
				if b.Len() >= 16 {
					break
				}
			}
		}
		cand := b.String()
		if _, errNome := validarNomeConta(cand); errNome == "" {
			return cand
		}
	}
	return ""
}

func nomeProvedorSocial(provedor string) string {
	switch provedor {
	case "apple":
		return "Apple"
	default:
		return "Google"
	}
}

func (s *Servidor) googleAtivo() bool {
	return s.social != nil && s.social.google != nil
}

func (s *Servidor) appleAtivo() bool {
	return s.social != nil && s.social.apple != nil
}

func (s *Servidor) socialAtivo() bool {
	return s.googleAtivo() || s.appleAtivo()
}

func (s *Servidor) provedorSocialAtivo(provedor string) bool {
	switch provedor {
	case "google":
		return s.googleAtivo()
	case "apple":
		return s.appleAtivo()
	default:
		return false
	}
}

func destinoRetornoSocial(est *estadoOIDC) string {
	if est == nil {
		return "/"
	}
	switch est.acao {
	case "autorizar":
		if est.pedidoOAuth != "" {
			return "/autorizar?pedido=" + url.QueryEscape(est.pedidoOAuth)
		}
		return "/autorizar"
	case "excluir":
		if est.origem == "excluir" {
			return "/excluir-conta"
		}
		return "/"
	default:
		return "/"
	}
}

func (s *Servidor) handleGoogleCallback(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("cache-control", "no-store")
	w.Header().Set("referrer-policy", "no-referrer")
	w.Header().Set("x-content-type-options", "nosniff")
	w.Header().Set("x-frame-options", "DENY")
	w.Header().Add("set-cookie", s.cookies.ApagarOIDC(req))

	if req.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		_, _ = w.Write([]byte("Método não permitido."))
		return
	}
	if !s.googleAtivo() {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("Não encontrado"))
		return
	}
	if s.excedeu(req, "social_cb", limiteSocial*2) {
		http.Redirect(w, req, "/#social_erro=limite", http.StatusSeeOther)
		return
	}
	q := req.URL.Query()
	est, ok := s.social.consumirEstado(q.Get("state"), s.cookies.LerOIDC(req), "google")
	if !ok {
		http.Redirect(w, req, "/#social_erro=sessao", http.StatusSeeOther)
		return
	}
	dest := destinoRetornoSocial(est)
	if errCode := q.Get("error"); errCode != "" {
		cod := "falha"
		if errCode == "access_denied" {
			cod = "cancelado"
		}
		http.Redirect(w, req, dest+"#social_erro="+cod, http.StatusSeeOther)
		return
	}
	code := strings.TrimSpace(q.Get("code"))
	if code == "" {
		http.Redirect(w, req, dest+"#social_erro=falha", http.StatusSeeOther)
		return
	}
	claims, err := s.social.google.TrocarEValidar(req.Context(), code, s.social.RedirectURI(), est.codeVerifier, est.nonce)
	if err != nil {
		http.Redirect(w, req, dest+"#social_erro=falha", http.StatusSeeOther)
		return
	}
	ticket, ok := s.social.criarTicket(&ticketSocial{
		provedor:        est.provedor,
		acao:            est.acao,
		contaAlvo:       est.contaAlvo,
		pedidoOAuth:     est.pedidoOAuth,
		outro:           est.outro,
		sujeito:         claims.Sujeito,
		email:           claims.Email,
		emailVerificado: claims.EmailVerificado,
		nomeSocial:      claims.Nome,
	})
	if !ok {
		http.Redirect(w, req, dest+"#social_erro=limite", http.StatusSeeOther)
		return
	}
	http.Redirect(w, req, dest+"#social="+ticket, http.StatusSeeOther)
}

func (s *Servidor) handleAppleCallback(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("cache-control", "no-store")
	w.Header().Set("referrer-policy", "no-referrer")
	w.Header().Set("x-content-type-options", "nosniff")
	w.Header().Set("x-frame-options", "DENY")
	w.Header().Add("set-cookie", s.cookies.ApagarOIDCCrossPost(req))

	if req.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		_, _ = w.Write([]byte("Método não permitido."))
		return
	}
	if !s.appleAtivo() {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("Não encontrado"))
		return
	}
	if s.excedeu(req, "social_cb", limiteSocial*2) {
		http.Redirect(w, req, "/#social_erro=limite", http.StatusSeeOther)
		return
	}
	cb, err := LerCallbackApple(req)
	if err != nil {
		http.Redirect(w, req, "/#social_erro=falha", http.StatusSeeOther)
		return
	}
	est, ok := s.social.consumirEstado(cb.State, s.cookies.LerOIDC(req), "apple")
	if !ok {
		http.Redirect(w, req, "/#social_erro=sessao", http.StatusSeeOther)
		return
	}
	dest := destinoRetornoSocial(est)
	if cb.Error != "" {
		cod := "falha"
		if cb.Error == "user_cancelled_authorize" || cb.Error == "access_denied" {
			cod = "cancelado"
		}
		http.Redirect(w, req, dest+"#social_erro="+cod, http.StatusSeeOther)
		return
	}
	if cb.Code == "" {
		http.Redirect(w, req, dest+"#social_erro=falha", http.StatusSeeOther)
		return
	}
	claims, err := s.social.apple.TrocarEValidar(req.Context(), cb.Code, s.social.RedirectURIApple(), est.nonce, cb.Nome)
	if err != nil {
		http.Redirect(w, req, dest+"#social_erro=falha", http.StatusSeeOther)
		return
	}
	ticket, ok := s.social.criarTicket(&ticketSocial{
		provedor:        est.provedor,
		acao:            est.acao,
		contaAlvo:       est.contaAlvo,
		pedidoOAuth:     est.pedidoOAuth,
		outro:           est.outro,
		sujeito:         claims.Sujeito,
		email:           claims.Email,
		emailVerificado: claims.EmailVerificado,
		nomeSocial:      claims.Nome,
	})
	if !ok {
		http.Redirect(w, req, dest+"#social_erro=limite", http.StatusSeeOther)
		return
	}
	http.Redirect(w, req, dest+"#social="+ticket, http.StatusSeeOther)
}

func (s *Servidor) apiSocialIniciar(w http.ResponseWriter, req *http.Request, origem string) {
	if origem != "propria" {
		erroJSON(w, 403, "Pedido de outra página.")
		return
	}
	if !s.socialAtivo() {
		erroJSON(w, 404, "Login social não está ligado neste servidor.")
		return
	}
	if s.excedeu(req, "social", limiteSocial) {
		erroJSON(w, 429, "Muitas tentativas. Espere alguns minutos.", map[string]string{"retry-after": "600"})
		return
	}
	j, err := corpoReq(req)
	if err != nil {
		if errors.Is(err, errGrande) {
			erroJSON(w, 413, "Pedido grande demais.", map[string]string{"connection": "close"})
		} else {
			erroJSON(w, 400, "JSON inválido.")
		}
		return
	}
	provedor, _ := j["provedor"].(string)
	if provedor == "" {
		provedor = "google"
	}
	if !jogo.ProvedorSocialValido(provedor) {
		erroJSON(w, 400, "Esse provedor não está disponível.")
		return
	}
	if !s.provedorSocialAtivo(provedor) {
		erroJSON(w, 404, "Entrar com "+nomeProvedorSocial(provedor)+" não está ligado neste servidor.")
		return
	}
	acao, _ := j["acao"].(string)
	if acao == "" {
		acao = "entrar"
	}
	var contaAlvo int64
	pedidoOAuth := ""
	outro := false
	origemTela := ""

	switch acao {
	case "entrar":
	case "autorizar":
		pedidoOAuth, _ = j["pedido"].(string)
		if s.oauth == nil || pedidoOAuth == "" || s.oauth.VerPedido(pedidoOAuth) == nil {
			erroJSON(w, 410, "Este pedido venceu ou já foi respondido. Volte ao aplicativo e conecte de novo.")
			return
		}
		outro, _ = j["outro"].(bool)
	case "vincular":
		sessTok, conta, ok := s.sessao(req)
		if !ok {
			erroJSON(w, 401, "Entre de novo.")
			return
		}
		if !s.exigirStepUp(w, conta, sessTok, "Confirme o código do autenticador para conectar sua conta "+nomeProvedorSocial(provedor)+".") {
			return
		}
		temSenha, errSenha := s.banco.ContaTemSenha(conta)
		if errSenha != nil {
			erroJSON(w, 500, "Erro interno.")
			return
		}
		if temSenha {
			senhaAtual, _ := j["senhaAtual"].(string)
			if _, ok := s.confirmarSenhaAtual(w, req, conta, senhaAtual); !ok {
				return
			}
		}
		contaAlvo = conta
	case "excluir":
		if _, conta, ok := s.sessao(req); ok {
			contaAlvo = conta
		}
		if o, _ := j["origem"].(string); o == "excluir" {
			origemTela = "excluir"
		}
	default:
		erroJSON(w, 400, "Ação inválida.")
		return
	}

	state, challenge, cookieVal, ok := s.social.iniciarEstado(&estadoOIDC{
		provedor:    provedor,
		acao:        acao,
		contaAlvo:   contaAlvo,
		pedidoOAuth: pedidoOAuth,
		outro:       outro,
		origem:      origemTela,
		ip:          s.ipDe(req),
	})
	if !ok {
		erroJSON(w, 503, "Pedidos demais agora. Tente de novo em instantes.", map[string]string{"retry-after": "5"})
		return
	}
	var urlAuth, setCookie string
	if provedor == "apple" {
		urlAuth = s.social.apple.URLAutorizacao(s.social.RedirectURIApple(), state, s.social.nonceDoEstado(state))
		setCookie = s.cookies.EscreverOIDCCrossPost(req, cookieVal, int(prazoEstadoOIDC/1000))
	} else {
		urlAuth = s.social.google.URLAutorizacao(s.social.RedirectURI(), state, s.social.nonceDoEstado(state), challenge)
		setCookie = s.cookies.EscreverOIDC(req, cookieVal, int(prazoEstadoOIDC/1000))
	}
	responderJSON(w, 200, map[string]string{"url": urlAuth}, map[string]string{
		"set-cookie": setCookie,
	})
}

func (c *ControladorSocial) nonceDoEstado(state string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e := c.estados[state]; e != nil {
		return e.nonce
	}
	return ""
}

func (s *Servidor) apiSocialConcluir(w http.ResponseWriter, req *http.Request, origem string) {
	if origem != "propria" {
		erroJSON(w, 403, "Pedido de outra página.")
		return
	}
	if !s.socialAtivo() {
		erroJSON(w, 404, "Login social não está ligado neste servidor.")
		return
	}
	if s.excedeu(req, "social", limiteSocial) {
		erroJSON(w, 429, "Muitas tentativas. Espere alguns minutos.", map[string]string{"retry-after": "600"})
		return
	}
	j, err := corpoReq(req)
	if err != nil {
		if errors.Is(err, errGrande) {
			erroJSON(w, 413, "Pedido grande demais.", map[string]string{"connection": "close"})
		} else {
			erroJSON(w, 400, "JSON inválido.")
		}
		return
	}
	tok, _ := j["ticket"].(string)
	tk, ok := s.social.consumirTicket(tok)
	if !ok {
		erroJSON(w, 410, "Este acesso venceu ou já foi usado. Tente entrar de novo.")
		return
	}

	switch tk.acao {
	case "entrar", "autorizar":
		conta, achou, err := s.banco.BuscarContaSocial(tk.provedor, tk.sujeito)
		if err != nil {
			erroJSON(w, 500, "Erro interno.")
			return
		}
		if !achou {
			cad, criado := s.social.criarCadastro(tk.provedor, tk.sujeito, tk.email)
			if !criado {
				erroJSON(w, 503, "Pedidos demais agora. Tente de novo em instantes.", map[string]string{"retry-after": "5"})
				return
			}
			responderJSON(w, 200, map[string]any{
				"estado":       "cadastro",
				"cadastro":     cad,
				"provedor":     tk.provedor,
				"email":        tk.email,
				"nomeSugerido": SugerirNomePersonagem(tk.nomeSocial, tk.email),
			})
			return
		}
		_ = s.banco.AtualizarUsoSocial(tk.provedor, tk.sujeito, tk.email)
		temMFA, errMFA := s.banco.TemMFAAtivo(conta)
		if errMFA != nil {
			s.responderErroConsultaMFA(w)
			return
		}
		if temMFA {
			outro := tk.acao == "autorizar" && tk.outro
			s.entrarComMFAOpcoes(w, req, conta, !outro, origem, true, outro)
			return
		}
		voltou, err := s.banco.CancelarExclusao(conta)
		if err != nil {
			erroJSON(w, 500, "Erro interno.")
			return
		}
		if voltou {
			s.registrarSeguranca(conta, jogo.EventoExclusaoCancelada, s.rotuloDispositivo(req))
		}
		nomeDono, _ := s.banco.NomeDaConta(conta)
		if tk.acao == "autorizar" && tk.outro {
			sessTok, err := s.banco.CriarSessaoTemporaria(conta, 0, s.rotuloDispositivo(req), s.agoraMs(), ttlSessaoTemporariaMs)
			if err != nil {
				erroJSON(w, 500, "Erro interno.")
				return
			}
			responderJSON(w, 200, map[string]any{
				"estado": "entrou",
				"nome":   nomeDono,
				"voltou": voltou,
				"token":  sessTok,
			})
			return
		}
		setCookie, err := s.abrirSessao(w, req, conta)
		if err != nil {
			erroJSON(w, 500, "Erro interno.")
			return
		}
		responderJSON(w, 200, map[string]any{
			"estado": "entrou",
			"nome":   nomeDono,
			"voltou": voltou,
		}, map[string]string{"set-cookie": setCookie})
		return

	case "vincular":
		sessTok, contaAtual, okSess := s.sessao(req)
		if !okSess || contaAtual != tk.contaAlvo {
			erroJSON(w, 401, "Entre de novo para concluir o vínculo.")
			return
		}
		nomeProv := nomeProvedorSocial(tk.provedor)
		if !s.exigirStepUp(w, contaAtual, sessTok, "Confirme o código do autenticador para concluir a conexão com sua conta "+nomeProv+".") {
			return
		}
		if err := s.banco.VincularIdentidadeSocial(contaAtual, tk.provedor, tk.sujeito, tk.email); err != nil {
			if errors.Is(err, jogo.ErrIdentidadeJaVinculada) {
				erroJSON(w, 409, "Essa conta "+nomeProv+" já está ligada a outro personagem ou você já tem uma conta "+nomeProv+" conectada.")
				return
			}
			erroJSON(w, 500, "Erro interno.")
			return
		}
		s.registrarSeguranca(contaAtual, jogo.EventoSocialVinculado, nomeProv+" · "+s.rotuloDispositivo(req))
		responderJSON(w, 200, map[string]any{
			"estado":   "vinculado",
			"provedor": tk.provedor,
			"email":    tk.email,
		})
		return

	case "excluir":
		nomeProv := nomeProvedorSocial(tk.provedor)
		conta, achou, err := s.banco.BuscarContaSocial(tk.provedor, tk.sujeito)
		if err != nil {
			erroJSON(w, 500, "Erro interno.")
			return
		}
		if !achou {
			erroJSON(w, 404, "Essa conta "+nomeProv+" não está ligada a nenhum personagem do vale.")
			return
		}
		if tk.contaAlvo > 0 && conta != tk.contaAlvo {
			erroJSON(w, 403, "A conta "+nomeProv+" escolhida não pertence ao personagem conectado.")
			return
		}
		sessTok, daqui, temSessao := s.sessao(req)
		nomeDono, _ := s.banco.NomeDaConta(conta)
		temMFA, errMFA := s.banco.TemMFAAtivo(conta)
		if errMFA != nil {
			s.responderErroConsultaMFA(w)
			return
		}
		if temMFA {
			stepUpOK := temSessao && daqui == conta && s.banco.SessaoMFARecente(sessTok, s.agoraMs(), jogo.MFAJanelaStepUpMs)
			if !stepUpOK {
				if s.cofreMFA == nil {
					s.responderErroMFA(w, jogo.ErrMFASemCofre)
					return
				}
				desafio, err := s.mfa.CriarDesafio(jogo.DesafioMFA{
					Conta:      conta,
					Finalidade: "excluir",
				})
				if err != nil {
					s.responderErroMFA(w, err)
					return
				}
				responderJSON(w, 200, map[string]any{
					"estado":  "mfa",
					"mfa":     true,
					"acao":    "excluir",
					"nome":    nomeDono,
					"desafio": desafio,
				})
				return
			}
		}
		em, err := s.rede.DesativarConta(conta, s.agoraMs()+jogo.PrazoExclusao)
		if err != nil {
			erroJSON(w, 500, "Não foi possível excluir a conta agora. Nada mudou; tente de novo.")
			return
		}
		s.registrarSeguranca(conta, jogo.EventoExclusaoAgendada, nomeProv+" · "+s.rotuloDispositivo(req))
		if temSessao && daqui == conta && origem == "propria" {
			var conf string
			if s.cookies.LerConfianca(req) != "" {
				conf = s.cookies.ApagarConfianca(req)
			}
			adicionarCookies(w, s.cookies.Apagar(req), conf)
		}
		responderJSON(w, 200, map[string]any{
			"estado":  "excluido",
			"nome":    nomeDono,
			"apagaEm": em,
		})
		return

	default:
		erroJSON(w, 400, "Ação inválida.")
	}
}

func (s *Servidor) apiSocialCompletar(w http.ResponseWriter, req *http.Request, origem string) {
	if origem != "propria" {
		erroJSON(w, 403, "Pedido de outra página.")
		return
	}
	if !s.socialAtivo() {
		erroJSON(w, 404, "Login social não está ligado neste servidor.")
		return
	}
	if s.excedeu(req, "", s.cfg.LimiteContas) {
		erroJSON(w, 429, "Muitas tentativas. Espere alguns minutos.", map[string]string{"retry-after": "600"})
		return
	}
	j, err := corpoReq(req)
	if err != nil {
		if errors.Is(err, errGrande) {
			erroJSON(w, 413, "Pedido grande demais.", map[string]string{"connection": "close"})
		} else {
			erroJSON(w, 400, "JSON inválido.")
		}
		return
	}
	cadTok, _ := j["cadastro"].(string)
	cad, ok := s.social.consultarCadastro(cadTok)
	if !ok {
		erroJSON(w, 410, "Este cadastro venceu. Tente entrar de novo.")
		return
	}
	nomeProv := nomeProvedorSocial(cad.provedor)
	nome, okNome := j["nome"].(string)
	nome = strings.TrimSpace(nome)
	var erroNome string
	if okNome {
		nome, erroNome = validarNomeConta(nome)
	} else {
		erroNome = "O nome precisa ter de 3 a 16 letras latinas ou números, começando por letra."
	}
	if erroNome != "" {
		erroJSON(w, 400, erroNome)
		return
	}
	var ap *jogo.Aparencia
	if v, tem := j["aparencia"]; tem {
		a, valido := aparenciaDoJSON(v)
		if !valido {
			erroJSON(w, 400, "Essa aparência não existe.")
			return
		}
		ap = a
	}
	conta, criado, err := s.banco.CadastrarSocial(nome, cad.provedor, cad.sujeito, cad.email)
	if errors.Is(err, jogo.ErrIdentidadeJaVinculada) {
		s.social.consumirCadastro(cadTok)
		erroJSON(w, 409, "Essa conta "+nomeProv+" já tem um personagem no vale.")
		return
	}
	if err != nil {
		erroJSON(w, 500, "Erro interno.")
		return
	}
	if !criado {
		// Não consome o token de cadastro: a pessoa pode escolher outro nome sem repetir o login externo.
		erroJSON(w, 409, "Esse nome já tem dono.")
		return
	}
	s.social.consumirCadastro(cadTok)

	s.mundo.Travar()
	if p := s.mundo.Entrar(conta, ap); p != nil {
		_ = s.banco.Salvar(p.D.ID, p.D)
	}
	s.mundo.Destravar()

	nomeDono, _ := s.banco.NomeDaConta(conta)
	if querCookie, _ := j["cookie"].(bool); querCookie && origem == "propria" {
		setCookie, err := s.abrirSessao(w, req, conta)
		if err != nil {
			erroJSON(w, 500, "Erro interno.")
			return
		}
		responderJSON(w, 200, map[string]any{"nome": nomeDono, "voltou": false}, map[string]string{"set-cookie": setCookie})
		return
	}
	token, err := s.banco.CriarSessaoDetalhada(conta, 0, s.rotuloDispositivo(req), s.agoraMs())
	if err != nil {
		erroJSON(w, 500, "Erro interno.")
		return
	}
	responderJSON(w, 200, map[string]any{"token": token, "nome": nomeDono, "voltou": false})
}

func (s *Servidor) apiSocialDesvincular(w http.ResponseWriter, req *http.Request, token string, conta int64) {
	if s.excedeu(req, "social", limiteSocial) {
		erroJSON(w, 429, "Muitas tentativas. Espere alguns minutos.", map[string]string{"retry-after": "600"})
		return
	}
	j, err := corpoReq(req)
	if err != nil {
		if errors.Is(err, errGrande) {
			erroJSON(w, 413, "Pedido grande demais.", map[string]string{"connection": "close"})
		} else {
			erroJSON(w, 400, "JSON inválido.")
		}
		return
	}
	provedor, _ := j["provedor"].(string)
	if !jogo.ProvedorSocialValido(provedor) {
		erroJSON(w, 400, "Provedor inválido.")
		return
	}
	nomeProv := nomeProvedorSocial(provedor)
	if !s.exigirStepUp(w, conta, token, "Confirme o código do autenticador para desconectar sua conta "+nomeProv+".") {
		return
	}
	temSenha, errSenha := s.banco.ContaTemSenha(conta)
	if errSenha != nil {
		erroJSON(w, 500, "Erro interno.")
		return
	}
	if temSenha {
		senhaAtual, _ := j["senhaAtual"].(string)
		if _, ok := s.confirmarSenhaAtual(w, req, conta, senhaAtual); !ok {
			return
		}
	}
	removeu, err := s.banco.DesvincularIdentidadeSocial(conta, provedor)
	if errors.Is(err, jogo.ErrUltimoMetodoAcesso) {
		erroJSON(w, 400, "Crie uma senha ou mantenha outro acesso conectado antes de desconectar a conta "+nomeProv+", para não perder o acesso à conta.")
		return
	}
	if err != nil {
		erroJSON(w, 500, "Erro interno.")
		return
	}
	if !removeu {
		erroJSON(w, 404, "Esse provedor não está conectado nesta conta.")
		return
	}
	s.registrarSeguranca(conta, jogo.EventoSocialDesvinculado, nomeProv+" · "+s.rotuloDispositivo(req))
	responderJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Servidor) apiContaAcesso(w http.ResponseWriter, conta int64) {
	est, err := s.banco.EstadoAcesso(conta)
	if err != nil {
		erroJSON(w, 500, "Erro interno.")
		return
	}
	responderJSON(w, 200, map[string]any{
		"temSenha":          est.TemSenha,
		"googleAtivo":       s.googleAtivo(),
		"appleAtivo":        s.appleAtivo(),
		"emailAtivo":        s.emailAtivo(),
		"email":             est.Email,
		"emailVerificadoEm": est.EmailVerificadoEm,
		"identidades":       est.Identidades,
	})
}
