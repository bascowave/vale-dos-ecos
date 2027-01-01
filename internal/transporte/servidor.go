// Ponto de entrada HTTP: página, contas, WebSocket, MCP e o laço do jogo.
// Porte de src/servidor.ts.
//
// Concorrência: como o TS é single-thread, todo acesso ao Mundo/Banco a partir
// de handlers, WS e MCP passa por m.Travar()/Destravar(). O laço do tick trava
// uma vez para Tick + Transmitir (atômico).
package transporte

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	"github.com/bascowave/vale-dos-ecos/web"
	"golang.org/x/text/unicode/norm"
)

// Config são os ajustes do servidor vindos do ambiente (main.go preenche).
type Config struct {
	Host               string                 // HOST, padrão 127.0.0.1
	Porta              int                    // PORT, padrão 3737
	CodigoFonte        string                 // CODIGO_FONTE, padrão o repositório no GitHub
	Proxy              bool                   // PROXY=1: confia em X-Forwarded-For
	ProxySegredo       string                 // PROXY_SEGREDO: segredo compartilhado para autenticar X-Vale-Client-IP vindo da borda
	LimiteContas       int                    // LIMITE_CONTAS, padrão 20 tentativas por IP a cada 10 min
	LimiteCadastroHora int                    // LIMITE_CADASTRO_HORA, padrão 3 cadastros por IP por hora
	LimiteCadastroDia  int                    // LIMITE_CADASTRO_DIA, padrão 5 cadastros por IP por dia
	URLPublica         string                 // URL_PUBLICA: endereço https público (liga OAuth)
	OAuthHosts         []string               // OAUTH_HOSTS: hosts extras aceitos no redirect_uri
	HTTPNaRede         bool                   // HTTP_NA_REDE=1: só para rede de teste
	HIBPAtivo          bool                   // HIBP_ATIVO=1: bloqueia senhas vazadas via API HIBP (k-anonymity)
	VerificadorHIBP    VerificadorSenhaVazada // opcional (testes); sobrepõe HIBPAtivo
	CofreMFA           *jogo.Cofre            // opcional: cofre AES-256-GCM dos segredos TOTP (MFA_ENCRYPTION_*)
	Agora              func() int64           // opcional (testes): relógio em ms usado por MFA/OAuth/step-up/social
	Google             ConfigGoogle           // GOOGLE_CLIENT_ID / GOOGLE_CLIENT_SECRET: login social Google OIDC
	Apple              ConfigApple            // APPLE_CLIENT_ID / APPLE_TEAM_ID / APPLE_KEY_ID / APPLE_PRIVATE_KEY: Sign in with Apple
	ClienteApple       *ClienteApple          // opcional (testes/main); sobrepõe Apple
	Email              ConfigEmail            // EMAIL_REMETENTE + EMAIL_BREVO_API_KEY (ou BREVO_API_KEY), EMAIL_RESEND_API_KEY ou EMAIL_SMTP_HOST
	EnviadorEmail      EnviadorEmail          // opcional (testes); sobrepõe Email
}

const (
	limiteNome           = 30     // senhas erradas por personagem a cada 10 min, somando IPs desconhecidos
	limiteNomeIP         = 10     // tentativas por par (personagem, IP desconhecido) a cada 10 min
	gracaNomeSobAtaqueMs = 15_000 // sob ataque distribuído (>= limiteNome), libera 1 tentativa/15s para IP inédito
	limiteSenhaConta     = 10     // tentativas de troca de senha por conta a cada 10 min
	TamanhoBlocoMapa     = 16     // lado de cada bloco X/Y servido sob demanda em /mapa-blocos.<ver>.bin
	maxBlocosPorReq      = 36     // limite de blocos por requisição (grade 6×6)
	limiteBlocosPorIP    = 1200   // requisições de blocos por IP a cada 10 min
)

// recursoCache guarda um recurso estático/derivado pré-comprimido em RAM com ETag SHA-256.
type recursoCache struct {
	raw          []byte
	gzip         []byte // nil para tipos não comprimíveis (ex.: pessoa.bin, .png, .woff2)
	etag         string
	contentType  string
	cacheControl string
	comSeguranca bool
}

// Servidor reúne mundo, banco, rede, MCP e o estado HTTP.
type Servidor struct {
	mundo      *jogo.Mundo
	banco      *jogo.Banco
	moradores  *jogo.Moradores
	rede       *Rede
	mcp        *Mcp
	oauth      *OAuth
	social     *ControladorSocial
	email      EnviadorEmail
	hibp       VerificadorSenhaVazada
	cofreMFA   *jogo.Cofre
	mfa        *jogo.ControladorMFA
	agoraFn    func() int64
	cookies    *Cookies
	urlPublica string
	versao     string
	srv        *http.Server
	parar      chan struct{}
	pararOnce  sync.Once

	// Cache HTTP pré-comprimido no boot (zero fs.ReadFile/gzip/m.mu por GET).
	wiki            []byte
	cacheEstaticos  map[string]*recursoCache
	cacheWiki       *recursoCache
	cacheDados      *recursoCache
	cacheMapa       *recursoCache
	rotaDados       string
	rotaMapa        string
	rotaMapaBlocos  string
	blocosMapa      [][]byte
	blocosLado      int
	cacheConquistas *recursoCache

	cfg Config

	// Limite de login/cadastro por IP e por personagem.
	porIP      *Limitador
	porNome    *Limitador
	porNomeIP  *Limitador
	regHora    *Limitador
	regDia     *Limitador
	conhMu     sync.Mutex
	conhecidos map[string]bool
	gracaNome  map[string]int64 // chaveLoginNome -> último instante em que um IP inédito recebeu tentativa sob ataque

	// Cache do ranking (ler todos os personagens é caro).
	concMu       sync.Mutex
	concorrentes []jogo.Concorrente
	lidosEm      int64

	// Cache do ranking de eventos (10 s por filtro).
	rankEvMu sync.Mutex
	rankEv   map[string]cacheRankingEv

	// Fila assíncrona limitada para envio de e-mails (elimina oráculo de timing em recuperação/verificação).
	emailMu      sync.Mutex
	emailFila    chan tarefaEmail
	emailFechado bool
	emailWG      sync.WaitGroup
}

type tarefaEmail struct {
	msg  MensagemEmail
	tipo string
}

type cacheRankingEv struct {
	em     int64
	linhas []jogo.Colocado
}

type tentativa struct {
	n  int
	em int64
}

func ehLocal(host string) bool {
	return host == "127.0.0.1" || host == "localhost" || host == "::1"
}

// NewServidor monta o servidor sobre um mundo já criado.
func NewServidor(m *jogo.Mundo, banco *jogo.Banco, moradores *jogo.Moradores, cfg Config) *Servidor {
	if cfg.LimiteContas <= 0 {
		cfg.LimiteContas = 20
	}
	if cfg.LimiteCadastroHora <= 0 {
		cfg.LimiteCadastroHora = 3
	}
	if cfg.LimiteCadastroDia <= 0 {
		cfg.LimiteCadastroDia = 5
	}
	local := ehLocal(cfg.Host)
	urlPub := ""
	if cfg.URLPublica != "" {
		u, err := LerURLPublica(cfg.URLPublica)
		if err != nil {
			panic(err)
		}
		urlPub = u
	} else if local && cfg.Porta > 0 {
		urlPub = fmt.Sprintf("http://localhost:%d", cfg.Porta)
	}
	var hibp VerificadorSenhaVazada
	if cfg.VerificadorHIBP != nil {
		hibp = cfg.VerificadorHIBP
	} else if cfg.HIBPAtivo {
		hibp = NewClienteHIBP()
	}
	var envEmail EnviadorEmail
	if cfg.EnviadorEmail != nil {
		envEmail = cfg.EnviadorEmail
	} else {
		e, err := NewEnviadorEmail(cfg.Email)
		if err != nil {
			panic(err)
		}
		envEmail = e
	}
	agoraFn := cfg.Agora
	if agoraFn == nil {
		agoraFn = func() int64 { return time.Now().UnixMilli() }
	}
	forcarHTTPS := strings.HasPrefix(urlPub, "https://") || (!local && !cfg.HTTPNaRede)
	s := &Servidor{
		mundo:      m,
		banco:      banco,
		moradores:  moradores,
		email:      envEmail,
		hibp:       hibp,
		cofreMFA:   cfg.CofreMFA,
		mfa:        jogo.NewControladorMFA(agoraFn),
		agoraFn:    agoraFn,
		parar:      make(chan struct{}),
		cfg:        cfg,
		cookies:    NewCookiesSeguros(cfg.Porta, cfg.HTTPNaRede, forcarHTTPS),
		urlPublica: urlPub,
		porIP:      NewLimitador(dezMinMs, nil),
		porNome:    NewLimitador(dezMinMs, agoraFn),
		porNomeIP:  NewLimitador(dezMinMs, agoraFn),
		regHora:    NewLimitador(umaHoraMs, agoraFn),
		regDia:     NewLimitador(umDiaMs, agoraFn),
		conhecidos: map[string]bool{},
		gracaNome:  map[string]int64{},
		versao:     calcularVersao(m),
	}
	if envEmail != nil {
		s.emailFila = make(chan tarefaEmail, 128)
		s.emailWG.Add(1)
		go s.lacoEmails()
	}
	if urlPub != "" {
		s.oauth = NewOAuth(banco, urlPub, OpcoesOAuth{
			Hosts: cfg.OAuthHosts,
			AoSair: func(conta int64) {
				s.mundo.Travar()
				if p := s.mundo.Jogadores[conta]; p != nil {
					s.mundo.DispensarAgente(p)
				}
				s.mundo.Destravar()
				if s.mcp != nil {
					s.mcp.AcordarConta(conta)
				}
			},
			Excedeu: func(req *http.Request, que string, limite int) bool {
				return s.excedeu(req, que, limite)
			},
			IPDe: func(req *http.Request) string {
				return s.ipDe(req)
			},
			Agora: agoraFn,
		})
		cliGoogle := NewClienteGoogleOIDC(cfg.Google)
		var cliApple *ClienteApple
		if cfg.ClienteApple != nil {
			cliApple = cfg.ClienteApple
		} else {
			a, err := NewClienteApple(cfg.Apple)
			if err != nil {
				panic(err)
			}
			cliApple = a
		}
		if cliGoogle != nil || cliApple != nil {
			s.social = NewControladorSocialProvedores(cliGoogle, cliApple, urlPub, agoraFn)
		}
	}
	s.mcp = NewMcp(s)
	s.rede = NewRede(s, m, banco, s.versao, s.cookies.Ler)
	s.cacheEstaticos = montarCacheEstaticos()
	dadosWiki := jogo.DadosDaWiki(m.Mapa)
	if m.Folego {
		dadosWiki.Textos.Jogar = append(append([]jogo.SecaoGuia(nil), dadosWiki.Textos.Jogar...), jogo.GuiaFolego())
	}
	wiki, _ := json.Marshal(dadosWiki)
	s.wiki = wiki
	s.cacheWiki = novoRecursoCache(wiki, "application/json; charset=utf-8", "no-cache", true, false)
	s.rotaDados = "/dados." + s.versao + ".json"
	s.rotaMapa = "/mapa." + s.versao + ".bin"
	s.rotaMapaBlocos = "/mapa-blocos." + s.versao + ".bin"
	s.blocosLado, s.blocosMapa = fatiarMapaBlocos(m.Mapa.Chao, m.Mapa.Lado)
	s.cacheDados = novoRecursoCache(dadosMundoJSON(m, s.versao), "application/json; charset=utf-8", "public, max-age=31536000, immutable", true, false)
	s.cacheMapa = novoRecursoCache(empacotarMapa4Bit(m.Mapa.Chao), "application/octet-stream", "public, max-age=31536000, immutable", true, false)
	if m.Feitos != nil && m.Feitos.Mostra() {
		catBytes, _ := json.Marshal(m.Feitos.Catalogo())
		s.cacheConquistas = novoRecursoCache(catBytes, "application/json; charset=utf-8", "no-cache", true, false)
	}
	return s
}

// Parar sinaliza o encerramento (idempotente).
func (s *Servidor) Parar() {
	s.pararOnce.Do(func() {
		close(s.parar)
		s.pararEmails()
		if s.porIP != nil {
			s.porIP.Parar()
		}
		if s.porNome != nil {
			s.porNome.Parar()
		}
		if s.porNomeIP != nil {
			s.porNomeIP.Parar()
		}
		if s.regHora != nil {
			s.regHora.Parar()
		}
		if s.regDia != nil {
			s.regDia.Parar()
		}
		if s.oauth != nil {
			s.oauth.Parar()
		}
		if s.social != nil {
			s.social.Parar()
		}
	})
}

func (s *Servidor) lacoEmails() {
	defer s.emailWG.Done()
	for t := range s.emailFila {
		ctxEnv, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		if err := s.email.Enviar(ctxEnv, t.msg); err != nil {
			fmt.Fprintf(os.Stderr, "Erro ao enviar e-mail de %s: %v\n", t.tipo, err)
		}
		cancel()
	}
}

func (s *Servidor) enfileirarEmail(msg MensagemEmail, tipo string) {
	if s.email == nil {
		return
	}
	s.emailMu.Lock()
	if s.emailFechado || s.emailFila == nil {
		s.emailMu.Unlock()
		return
	}
	select {
	case s.emailFila <- tarefaEmail{msg: msg, tipo: tipo}:
	default:
		fmt.Fprintf(os.Stderr, "Fila de e-mail lotada; descartando envio de %s\n", tipo)
	}
	s.emailMu.Unlock()
}

func (s *Servidor) pararEmails() {
	s.emailMu.Lock()
	if !s.emailFechado && s.emailFila != nil {
		s.emailFechado = true
		close(s.emailFila)
	}
	s.emailMu.Unlock()
}

func (s *Servidor) aguardarEmails(prazo time.Duration) {
	s.pararEmails()
	feito := make(chan struct{})
	go func() {
		s.emailWG.Wait()
		close(feito)
	}()
	select {
	case <-feito:
	case <-time.After(prazo):
	}
}

// ===== estáticos ==========================================================

var tiposMIME = map[string]string{
	".html":  "text/html; charset=utf-8",
	".js":    "text/javascript; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".svg":   "image/svg+xml",
	".png":   "image/png",
	".webp":  "image/webp",
	".jpg":   "image/jpeg",
	".bin":   "application/octet-stream",
	".woff2": "font/woff2",

	".webmanifest": "application/manifest+json",
}

// PUBLICOS é a lista fechada de arquivos servidos (como no TS: nada fora dela).
var PUBLICOS = montarPublicos()

func montarPublicos() map[string]string {
	m := map[string]string{
		"/":                        "index.html",
		"/wiki":                    "wiki.html",
		"/autorizar":               "autorizar.html",
		"/excluir-conta":           "excluir.html",
		"/excluir.js":              "excluir.js",
		"/recuperar":               "recuperar.html",
		"/recuperar.js":            "recuperar.js",
		"/privacy":                 "privacy.html",
		"/terms":                   "terms.html",
		"/legal.css":               "legal.css",
		"/moderacao":               "moderacao.html",
		"/moderacao.js":            "moderacao.js",
		"/moderacao.css":           "moderacao.css",
		"/estilo.css":              "estilo.css",
		"/jogo.js":                 "jogo.js",
		"/audio.js":                "audio.js",
		"/musica.js":               "musica.js",
		"/pintura.js":              "pintura.js",
		"/animacao.js":             "animacao.js",
		"/aparencia.js":            "aparencia.js",
		"/personagem.js":           "personagem.js",
		"/corpo.js":                "corpo.js",
		"/gpu_paleta.js":           "gpu_paleta.js",
		"/medidor.js":              "medidor.js",
		"/criador.js":              "criador.js",
		"/paineis.js":              "paineis.js",
		"/conquistas.js":           "conquistas.js",
		"/eventos.js":              "eventos.js",
		"/agenda.js":               "agenda.js",
		"/covil.js":                "covil.js",
		"/cena.js":                 "cena.js",
		"/introducao.js":           "introducao.js",
		"/vitrine.js":              "vitrine.js",
		"/entrada.js":              "entrada.js",
		"/cenario.js":              "cenario.js",
		"/atmosfera.js":            "atmosfera.js",
		"/reflexo.js":              "reflexo.js",
		"/mapa_arte.js":            "mapa_arte.js",
		"/blocos_mapa.js":          "blocos_mapa.js",
		"/itens.js":                "itens.js",
		"/construcoes.js":          "construcoes.js",
		"/dom.js":                  "dom.js",
		"/jornada.js":              "jornada.js",
		"/evolucao.js":             "evolucao.js",
		"/planos.js":               "planos.js",
		"/comparar.js":             "comparar.js",
		"/protocolo.js":            "protocolo.js",
		"/rede.js":                 "rede.js",
		"/arte/cenario.png":        "arte/cenario.png",
		"/arte/ruinas.png":         "arte/ruinas.png",
		"/arte/vilarejos.png":      "arte/vilarejos.png",
		"/porteira.js":             "porteira.js",
		"/arte/natureza.png":       "arte/natureza.png",
		"/arte/animado.png":        "arte/animado.png",
		"/arte/construcoes.png":    "arte/construcoes.png",
		"/arte/introducao.png":     "arte/introducao.png",
		"/icone.svg":               "icone.svg",
		"/wiki.js":                 "wiki.js",
		"/wiki.css":                "wiki.css",
		"/autorizar.js":            "autorizar.js",
		"/sessao.js":               "sessao.js",
		"/seguranca.js":            "seguranca.js",
		"/social.js":               "social.js",
		"/arte/pessoa.bin":         "arte/pessoa.bin",
		"/fontes/titulo-500.woff2": "fontes/titulo-500.woff2",
		"/fontes/titulo-700.woff2": "fontes/titulo-700.woff2",
		"/fontes/texto-400.woff2":  "fontes/texto-400.woff2",
		"/fontes/texto-700.woff2":  "fontes/texto-700.woff2",

		// Aplicativo instalado pelo navegador (PWA).
		"/app.webmanifest":            "app.webmanifest",
		"/arte/icone-192.png":         "arte/icone-192.png",
		"/arte/icone-512.png":         "arte/icone-512.png",
		"/arte/icone-recorte-512.png": "arte/icone-recorte-512.png",
		"/arte/icone-apple-180.png":   "arte/icone-apple-180.png",

		// Página de entrada e prévia do link.
		"/arte/entrada-vale.webp":   "arte/entrada-vale.webp",
		"/arte/entrada-mao.webp":    "arte/entrada-mao.webp",
		"/arte/entrada-rotina.webp": "arte/entrada-rotina.webp",
		"/arte/entrada-agente.webp": "arte/entrada-agente.webp",
		"/arte/compartilhar.jpg":    "arte/compartilhar.jpg",
	}
	for _, c := range jogo.OrdemCriaturas() {
		m["/arte/"+c+".png"] = "arte/" + c + ".png"
	}
	for c := range jogo.CRIATURAS_EVENTO {
		m["/arte/"+c+".png"] = "arte/" + c + ".png"
	}
	for c := range jogo.CRIATURAS_COVIL {
		m["/arte/"+c+".png"] = "arte/" + c + ".png"
	}
	return m
}

func calcularVersao(m *jogo.Mundo) string {
	chaves := make([]string, 0, len(PUBLICOS))
	for k := range PUBLICOS {
		chaves = append(chaves, k)
	}
	sort.Strings(chaves)
	h := sha256.New()
	for _, k := range chaves {
		arq := PUBLICOS[k]
		switch path.Ext(arq) {
		case ".html", ".js", ".css", ".png", ".bin", ".webp", ".jpg":
			if dado, err := fs.ReadFile(web.FS, arq); err == nil {
				_, _ = h.Write(dado)
			}
		}
	}
	if m != nil {
		lado := 0
		if m.Mapa != nil {
			lado = m.Mapa.Lado
			_, _ = h.Write(dadosMundoJSON(m, ""))
			_, _ = h.Write(m.Mapa.Chao)
		}
		_, _ = fmt.Fprintf(h, "|ev=%t|cv=%t|cq=%t|fg=%t|lado=%d|nv=%d|xpmax=%d|pat=%d|alf=%d",
			m.Eventos != nil, m.Masmorra != nil, m.Feitos != nil && m.Feitos.Mostra(), m.Folego,
			lado, jogo.NIVEL_MAXIMO, jogo.XpDoNivel(jogo.NIVEL_MAXIMO), len(jogo.PATENTES), len(jogo.PRECO_ALFORJES))
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}

// extensaoComprimivel lista APENAS arquivos de web.FS seguros para pré-compressão HTTP gzip.
// CRÍTICO: nunca comprimir .bin (web/arte/pessoa.bin já é gzip interno p/ DecompressionStream),
// .png, .webp, .jpg ou .woff2.
func extensaoComprimivel(ext string) bool {
	switch ext {
	case ".html", ".js", ".css", ".svg", ".json", ".webmanifest":
		return true
	}
	return false
}

func comprimirGzipNivel(raw []byte, nivel int) []byte {
	var buf bytes.Buffer
	gz, err := gzip.NewWriterLevel(&buf, nivel)
	if err != nil {
		return nil
	}
	if _, err := gz.Write(raw); err != nil {
		_ = gz.Close()
		return nil
	}
	if err := gz.Close(); err != nil {
		return nil
	}
	if buf.Len() < len(raw) {
		out := make([]byte, buf.Len())
		copy(out, buf.Bytes())
		return out
	}
	return nil
}

func novoRecursoCache(raw []byte, contentType, cacheControl string, comprimir, comSeguranca bool) *recursoCache {
	sum := sha256.Sum256(raw)
	rc := &recursoCache{
		raw:          raw,
		etag:         `"` + hex.EncodeToString(sum[:8]) + `"`,
		contentType:  contentType,
		cacheControl: cacheControl,
		comSeguranca: comSeguranca,
	}
	if comprimir {
		rc.gzip = comprimirGzipNivel(raw, gzip.BestCompression)
	}
	return rc
}

func montarCacheEstaticos() map[string]*recursoCache {
	cache := make(map[string]*recursoCache, len(PUBLICOS))
	for rota, arq := range PUBLICOS {
		dado, err := fs.ReadFile(web.FS, arq)
		if err != nil {
			continue
		}
		ext := path.Ext(arq)
		cc := "no-cache"
		if ext == ".woff2" {
			cc = "public, max-age=604800"
		}
		cache[rota] = novoRecursoCache(dado, tiposMIME[ext], cc, extensaoComprimivel(ext), true)
	}
	return cache
}

func aceitaGzip(req *http.Request) bool {
	ae := req.Header.Get("Accept-Encoding")
	if ae == "" {
		return false
	}
	for _, parte := range strings.Split(ae, ",") {
		tok := strings.TrimSpace(strings.ToLower(parte))
		if tok == "gzip" {
			return true
		}
		if strings.HasPrefix(tok, "gzip;") {
			if strings.Contains(tok, "q=0") && !strings.Contains(tok, "q=0.") {
				return false
			}
			return true
		}
	}
	return false
}

func etagCombina(inm, etag string) bool {
	if inm == "" || etag == "" {
		return false
	}
	for _, parte := range strings.Split(inm, ",") {
		p := strings.TrimSpace(parte)
		if p == "*" || p == etag || p == "W/"+etag {
			return true
		}
	}
	return false
}

func servirCache(w http.ResponseWriter, req *http.Request, rc *recursoCache) {
	if rc == nil {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("Não encontrado"))
		return
	}
	w.Header().Set("content-type", rc.contentType)
	w.Header().Set("cache-control", rc.cacheControl)
	w.Header().Set("x-content-type-options", "nosniff")
	w.Header().Set("etag", rc.etag)
	if rc.comSeguranca {
		w.Header().Set("referrer-policy", "no-referrer")
		w.Header().Set("x-frame-options", "DENY")
		w.Header().Set("permissions-policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("content-security-policy", csp)
	}
	if len(rc.gzip) > 0 {
		w.Header().Set("vary", "Accept-Encoding")
	}
	if etagCombina(req.Header.Get("If-None-Match"), rc.etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	corpo := rc.raw
	if len(rc.gzip) > 0 && aceitaGzip(req) {
		w.Header().Set("content-encoding", "gzip")
		corpo = rc.gzip
	}
	w.Header().Set("content-length", strconv.Itoa(len(corpo)))
	w.WriteHeader(http.StatusOK)
	if req.Method != http.MethodHead {
		_, _ = w.Write(corpo)
	}
}

const csp = "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; connect-src 'self' ws: wss:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'"

const bytesBlocoMapa = (TamanhoBlocoMapa * TamanhoBlocoMapa) / 2 // 128 B (16×16 tiles em 4 bits)

// fatiarMapaBlocos pré-computa no boot o mapa em blocos 16×16 de nibbles crus (2 tiles/byte).
// Tiles além da borda (quando lado não é múltiplo de TamanhoBlocoMapa) são preenchidos com T.Agua.
func fatiarMapaBlocos(chao []uint8, lado int) (int, [][]byte) {
	if lado <= 0 || len(chao) == 0 {
		return 0, nil
	}
	nb := (lado + TamanhoBlocoMapa - 1) / TamanhoBlocoMapa
	blocos := make([][]byte, nb*nb)
	for by := 0; by < nb; by++ {
		for bx := 0; bx < nb; bx++ {
			b := make([]byte, bytesBlocoMapa)
			baseY := by * TamanhoBlocoMapa
			baseX := bx * TamanhoBlocoMapa
			k := 0
			for dy := 0; dy < TamanhoBlocoMapa; dy++ {
				y := baseY + dy
				for dx := 0; dx < TamanhoBlocoMapa; dx++ {
					x := baseX + dx
					tile := jogo.T.Agua
					if x < lado && y < lado {
						if idx := y*lado + x; idx < len(chao) {
							tile = chao[idx] & 0x0F
						}
					}
					if k&1 == 0 {
						b[k>>1] = tile
					} else {
						b[k>>1] |= tile << 4
					}
					k++
				}
			}
			blocos[by*nb+bx] = b
		}
	}
	return nb, blocos
}

func parseCoordBloco(s string, limite int) (int, bool) {
	if len(s) == 0 || len(s) > 4 || (len(s) > 1 && s[0] == '0') {
		return 0, false
	}
	n := 0
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch < '0' || ch > '9' {
			return 0, false
		}
		n = n*10 + int(ch-'0')
	}
	if n < 0 || n >= limite {
		return 0, false
	}
	return n, true
}

// servirMapaBlocos serve blocos X/Y/Z pré-computados no boot, sem tocar em m.mu.
func (s *Servidor) servirMapaBlocos(w http.ResponseWriter, req *http.Request) {
	if s.blocosLado <= 0 || len(s.blocosMapa) == 0 {
		erroJSON(w, http.StatusNotFound, "Mapa em blocos indisponível.")
		return
	}
	if s.excedeu(req, "blocos", limiteBlocosPorIP) {
		erroJSON(w, http.StatusTooManyRequests, "Muitas requisições de blocos. Espere um pouco.", map[string]string{"retry-after": "60"})
		return
	}
	rq := req.URL.RawQuery
	if len(rq) > 512 {
		erroJSON(w, http.StatusBadRequest, "Consulta de blocos grande demais.")
		return
	}
	if strings.HasPrefix(rq, "&") || strings.HasSuffix(rq, "&") || strings.Contains(rq, "&&") {
		erroJSON(w, http.StatusBadRequest, "Consulta de blocos inválida.")
		return
	}
	q, err := url.ParseQuery(rq)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, "Consulta de blocos inválida.")
		return
	}
	for k := range q {
		if k != "b" && k != "z" {
			erroJSON(w, http.StatusBadRequest, "Parâmetro de bloco inválido.")
			return
		}
	}
	if zs, ok := q["z"]; ok {
		if len(zs) != 1 || zs[0] != "0" {
			erroJSON(w, http.StatusBadRequest, "Camada z inválida.")
			return
		}
	}
	bs, ok := q["b"]
	if !ok || len(bs) != 1 || bs[0] == "" {
		erroJSON(w, http.StatusBadRequest, "Parâmetro b inválido.")
		return
	}
	if len(bs[0]) > 320 || strings.Count(bs[0], ",") >= maxBlocosPorReq {
		erroJSON(w, http.StatusBadRequest, "Quantidade de blocos excede o limite.")
		return
	}
	partes := strings.Split(bs[0], ",")
	if len(partes) > maxBlocosPorReq {
		erroJSON(w, http.StatusBadRequest, "Quantidade de blocos excede o limite.")
		return
	}
	type coordBloco struct {
		bx, by int
		idx    int
	}
	visto := make(map[int]bool, len(partes))
	unicos := make([]coordBloco, 0, len(partes))
	for _, p := range partes {
		sep := strings.IndexByte(p, ':')
		if sep <= 0 || sep == len(p)-1 || strings.IndexByte(p[sep+1:], ':') >= 0 {
			erroJSON(w, http.StatusBadRequest, "Coordenada de bloco inválida.")
			return
		}
		bx, okX := parseCoordBloco(p[:sep], s.blocosLado)
		by, okY := parseCoordBloco(p[sep+1:], s.blocosLado)
		if !okX || !okY || bx > 255 || by > 255 {
			erroJSON(w, http.StatusBadRequest, "Coordenada de bloco fora do mapa.")
			return
		}
		idx := by*s.blocosLado + bx
		if idx < 0 || idx >= len(s.blocosMapa) {
			erroJSON(w, http.StatusBadRequest, "Coordenada de bloco fora do mapa.")
			return
		}
		if visto[idx] {
			continue
		}
		visto[idx] = true
		unicos = append(unicos, coordBloco{bx: bx, by: by, idx: idx})
	}
	if len(unicos) == 0 {
		erroJSON(w, http.StatusBadRequest, "Nenhum bloco informado.")
		return
	}

	count := len(unicos)
	raw := make([]byte, 4+count*(4+bytesBlocoMapa))
	raw[0] = 1
	raw[1] = uint8(TamanhoBlocoMapa)
	raw[2] = uint8(count & 0xFF)
	raw[3] = uint8((count >> 8) & 0xFF)
	off := 4
	for _, c := range unicos {
		raw[off] = uint8(c.bx)
		raw[off+1] = uint8(c.by)
		raw[off+2] = 0 // z
		raw[off+3] = 0 // flags
		copy(raw[off+4:], s.blocosMapa[c.idx])
		off += 4 + bytesBlocoMapa
	}

	sum := sha256.Sum256(raw)
	etag := `"` + hex.EncodeToString(sum[:8]) + `"`
	w.Header().Set("content-type", "application/octet-stream")
	w.Header().Set("cache-control", "public, max-age=31536000, immutable")
	w.Header().Set("x-content-type-options", "nosniff")
	w.Header().Set("referrer-policy", "no-referrer")
	w.Header().Set("x-frame-options", "DENY")
	w.Header().Set("permissions-policy", "camera=(), microphone=(), geolocation=()")
	w.Header().Set("content-security-policy", csp)
	w.Header().Set("etag", etag)
	if len(raw) >= 256 {
		w.Header().Set("vary", "Accept-Encoding")
	}
	if etagCombina(req.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	corpo := raw
	if len(raw) >= 256 && aceitaGzip(req) {
		var buf bytes.Buffer
		gz := mcpGzipPool.Get().(*gzip.Writer)
		gz.Reset(&buf)
		_, werr := gz.Write(raw)
		cerr := gz.Close()
		gz.Reset(io.Discard)
		mcpGzipPool.Put(gz)
		if werr == nil && cerr == nil && buf.Len() < len(raw) {
			w.Header().Set("content-encoding", "gzip")
			corpo = buf.Bytes()
		}
	}
	w.Header().Set("content-length", strconv.Itoa(len(corpo)))
	w.WriteHeader(http.StatusOK)
	if req.Method != http.MethodHead {
		_, _ = w.Write(corpo)
	}
}

func responderJSON(w http.ResponseWriter, status int, corpo any, extra ...map[string]string) {
	w.Header().Set("content-type", "application/json; charset=utf-8")
	w.Header().Set("cache-control", "no-store")
	w.Header().Set("x-content-type-options", "nosniff")
	w.Header().Set("referrer-policy", "no-referrer")
	w.Header().Set("x-frame-options", "DENY")
	for _, mp := range extra {
		for k, v := range mp {
			w.Header().Set(k, v)
		}
	}
	w.WriteHeader(status)
	b, _ := json.Marshal(corpo)
	_, _ = w.Write(b)
}

func erroJSON(w http.ResponseWriter, status int, msg string, extra ...map[string]string) {
	responderJSON(w, status, map[string]string{"erro": msg}, extra...)
}

var errGrande = errors.New("grande demais")

// corpo lê o JSON do corpo da requisição (máx. 4096 bytes, como no TS).
// errGrande reproduz o erro genérico do TS (vira 500); JSON inválido vira 400.
func corpoReq(req *http.Request) (map[string]any, error) {
	defer req.Body.Close()
	b, err := io.ReadAll(io.LimitReader(req.Body, 4097))
	if err != nil {
		return nil, err
	}
	if len(b) > 4096 {
		return nil, errGrande
	}
	if len(b) == 0 {
		return map[string]any{}, nil
	}
	var j any
	if err := json.Unmarshal(b, &j); err != nil {
		return nil, err
	}
	if m, ok := j.(map[string]any); ok {
		return m, nil
	}
	return map[string]any{}, nil
}

// ===== HTTP =================================================================

// respWriter registra se a resposta já começou (para o recover do handler).
type respWriter struct {
	http.ResponseWriter
	wrote bool
}

func (w *respWriter) WriteHeader(code int) {
	w.wrote = true
	w.ResponseWriter.WriteHeader(code)
}

func (w *respWriter) Write(b []byte) (int, error) {
	w.wrote = true
	return w.ResponseWriter.Write(b)
}

func (w *respWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// handler é o http.Handler do servidor.
func (s *Servidor) handler(w http.ResponseWriter, req *http.Request) {
	if req.URL.Path == "/ws" {
		s.rede.handleWS(w, req)
		return
	}
	ww := &respWriter{ResponseWriter: w}
	rc := http.NewResponseController(ww)
	_ = rc.SetReadDeadline(time.Now().Add(15 * time.Second))
	_ = rc.SetWriteDeadline(time.Now().Add(30 * time.Second))
	defer func() {
		if rec := recover(); rec != nil {
			fmt.Fprintf(os.Stderr, "Erro HTTP: %v\n", rec)
			if !ww.wrote {
				erroJSON(ww, 500, "Erro interno.")
			}
		}
	}()
	s.despachar(ww, req)
}

// despachar roteia a requisição (com a resposta já embrulhada).
func (s *Servidor) despachar(w http.ResponseWriter, req *http.Request) {
	rota := req.URL.Path
	local := ehLocal(s.cfg.Host)
	if local && !hostValido(req) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte("Host recusado."))
		return // proteção contra DNS rebinding: recusa hosts estranhos
	}
	if rota == "/mcp" {
		s.mcp.ServeHTTP(w, req)
		return
	}
	if s.oauth != nil && s.oauth.Atender(w, req) {
		return
	}
	switch {
	case rota == "/auth/google/callback":
		s.handleGoogleCallback(w, req)
		return
	case rota == "/auth/apple/callback":
		s.handleAppleCallback(w, req)
		return
	case strings.HasPrefix(rota, "/api/"):
		s.api(w, req, rota)
		return
	case rota == "/codigo":
		http.Redirect(w, req, s.cfg.CodigoFonte, http.StatusFound)
		return
	case rota == "/wiki.json" && (req.Method == http.MethodGet || req.Method == http.MethodHead):
		servirCache(w, req, s.cacheWiki)
		return
	case rota == s.rotaDados && (req.Method == http.MethodGet || req.Method == http.MethodHead):
		servirCache(w, req, s.cacheDados)
		return
	case rota == s.rotaMapa && (req.Method == http.MethodGet || req.Method == http.MethodHead):
		servirCache(w, req, s.cacheMapa)
		return
	case rota == s.rotaMapaBlocos && (req.Method == http.MethodGet || req.Method == http.MethodHead):
		s.servirMapaBlocos(w, req)
		return
	case rota == "/mercado.json" && req.Method == http.MethodGet:
		s.mundo.Travar()
		agora := s.mundo.Agora
		precos := map[string]int64{}
		for _, k := range jogo.OrdemItens() {
			precos[k] = s.mundo.PrecoDeVenda(k)
		}
		s.mundo.Destravar()
		resumo := s.mundo.Mercado.ResumoSemTrava(agora)
		responderJSON(w, 200, map[string]any{"precos": precos, "resumo": resumo})
		return
	}
	rc, ok := s.cacheEstaticos[rota]
	if !ok || (req.Method != http.MethodGet && req.Method != http.MethodHead) {
		w.Header().Set("content-type", "text/plain; charset=utf-8")
		w.Header().Set("x-content-type-options", "nosniff")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("Não encontrado"))
		return
	}
	servirCache(w, req, rc)
}

// hostValido aceita só hosts locais quando o servidor escuta em loopback
// (equivalente ao localhostHostValidation do @modelcontextprotocol/node).
func hostValido(req *http.Request) bool {
	host := req.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	switch host {
	case "localhost", "127.0.0.1", "::1", "[::1]":
		return true
	}
	return false
}

// ===== API ==================================================================

// nomeConta restringe nomes novos ao alfabeto latino (após NFC), dígitos ASCII e "_",
// bloqueando homóglifos de outros scripts (cirílico, grego etc.) e marcas combinantes soltas.
var nomeConta = regexp.MustCompile(`^[\p{Latin}][\p{Latin}0-9_]{2,15}$`)

var nomesReservadosBase = montarNomesReservados()

func normalizarChaveNome(s string) string {
	decomp := norm.NFD.String(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range decomp {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

func montarNomesReservados() map[string]bool {
	res := map[string]bool{}
	add := func(nome string) {
		k := normalizarChaveNome(nome)
		if k != "" {
			res[k] = true
			if semSub := strings.ReplaceAll(k, "_", ""); semSub != "" {
				res[semSub] = true
			}
		}
	}
	// NPCs da praça e vilarejos
	add("Iara")
	add("Seu_Nico")
	add("Quiteria")
	for _, n := range jogo.NPCS {
		add(n.Nome)
	}
	for _, v := range jogo.VILAREJOS {
		add(v.Quem)
	}
	// Nomes institucionais / moderação / sistema
	for _, termo := range []string{
		"admin", "administrador", "administrator",
		"moderador", "moderator", "mod",
		"sistema", "system", "suporte", "support",
		"staff", "gm", "gamemaster", "oficial",
		"valedosecos", "vale_dos_ecos",
		"servidor", "server", "root", "owner", "dono", "desenvolvedor",
	} {
		add(termo)
	}
	return res
}

// NomeReservado informa se o nome colide com NPCs do vale ou termos reservados de staff/sistema.
func NomeReservado(nome string) bool {
	k := normalizarChaveNome(nome)
	if k == "" {
		return false
	}
	if nomesReservadosBase[k] {
		return true
	}
	semSub := strings.ReplaceAll(k, "_", "")
	return nomesReservadosBase[semSub]
}

// validarNomeConta normaliza o nome para NFC e valida formato latino + lista de reservados.
func validarNomeConta(raw string) (string, string) {
	nome := norm.NFC.String(raw)
	if !nomeConta.MatchString(nome) {
		return "", "O nome precisa ter de 3 a 16 letras latinas ou números, começando por letra."
	}
	if NomeReservado(nome) {
		return "", "Esse nome é reservado pelo vale. Escolha outro."
	}
	return nome, ""
}

func (s *Servidor) ipDe(req *http.Request) string {
	return IPDeBorda(req, s.cfg.Proxy, s.cfg.ProxySegredo)
}

func (s *Servidor) excedeu(req *http.Request, que string, limite int) bool {
	return s.porIP.Excedeu(que+"|"+s.ipDe(req), limite)
}

func chaveQuemLogin(nome string) string {
	quem := strings.ToLower(norm.NFC.String(nome))
	if len(quem) > 40 {
		corte := 0
		for i := range quem {
			if i > 40 {
				break
			}
			corte = i
		}
		if corte > 0 {
			quem = quem[:corte]
		} else {
			quem = quem[:40]
		}
	}
	return quem
}

func chaveLoginNome(nome string) string {
	return "login|" + chaveQuemLogin(nome)
}

// limparBloqueioLogin remove travas de login por conta, por par (conta, IP) e cooldown de graça
// após redefinição ou troca de senha, impedindo que o dono legítimo continue bloqueado.
func (s *Servidor) limparBloqueioLogin(nome string) {
	quem := chaveQuemLogin(nome)
	chave := "login|" + quem
	s.conhMu.Lock()
	delete(s.gracaNome, chave)
	s.conhMu.Unlock()
	s.porNome.Esquecer(chave)
	s.porNomeIP.EsquecerPrefixo(quem + "|")
}

func (s *Servidor) travado(nome, lugar string) bool {
	s.conhMu.Lock()
	conhecido := s.conhecidos[lugar]
	s.conhMu.Unlock()
	if conhecido {
		return false
	}
	chave := chaveLoginNome(nome)
	// Antes da saturação global por nome, vale o teto por par (nome, IP) e o teto global.
	if !s.porNome.Excedeu(chave, limiteNome) {
		return s.porNomeIP.Excedeu(lugar, limiteNomeIP)
	}
	// Sob ataque distribuído contra o nome (>= limiteNome):
	// - qualquer IP que já falhou nesta conta é bloqueado imediatamente;
	// - um IP inédito (ex.: dono entrando pelo 4G) ganha 1 tentativa controlada por cooldown global
	//   (1 a cada 15 s), evitando DoS total ao dono sem abrir margem para força bruta distribuída.
	if s.porNomeIP.Contar(lugar) > 0 {
		return true
	}
	agora := s.agoraMs()
	s.conhMu.Lock()
	if ultimo, ok := s.gracaNome[chave]; ok && agora-ultimo < gracaNomeSobAtaqueMs {
		s.conhMu.Unlock()
		return true
	}
	if len(s.gracaNome) > 50_000 {
		s.gracaNome = map[string]int64{}
	}
	s.gracaNome[chave] = agora
	s.conhMu.Unlock()
	_ = s.porNomeIP.Excedeu(lugar, limiteNomeIP)
	return false
}

func (s *Servidor) acertou(nome, lugar string) {
	chave := chaveLoginNome(nome)
	s.conhMu.Lock()
	if len(s.conhecidos) > 50_000 {
		s.conhecidos = map[string]bool{}
	}
	s.conhecidos[lugar] = true
	delete(s.gracaNome, chave)
	s.conhMu.Unlock()
	s.porNome.Esquecer(chave)
	s.porNomeIP.Esquecer(lugar)
}

func (s *Servidor) derrubarSessao(token string) {
	_ = s.banco.EncerrarSessao(token)
	s.rede.EncerrarSessao(token)
}

func (s *Servidor) abrirSessaoComMFA(w http.ResponseWriter, req *http.Request, conta, mfaEm int64) (string, error) {
	if velha := s.cookies.Ler(req); velha != "" {
		s.derrubarSessao(velha)
	}
	token, err := s.banco.CriarSessaoDetalhada(conta, mfaEm, s.rotuloDispositivo(req), s.agoraMs())
	if err != nil {
		return "", err
	}
	return s.cookies.Escrever(req, token, jogo.DiasSessao*86_400), nil
}

func (s *Servidor) abrirSessao(w http.ResponseWriter, req *http.Request, conta int64) (string, error) {
	return s.abrirSessaoComMFA(w, req, conta, 0)
}

// sessao devolve o token e a conta da sessão (Authorization: Bearer ou cookie HttpOnly).
func (s *Servidor) sessao(req *http.Request) (string, int64, bool) {
	var token string
	if vals := req.Header.Values("Authorization"); len(vals) > 0 {
		auth := vals[0]
		if len(auth) > 7 && strings.HasPrefix(auth, "Bearer ") {
			t := strings.TrimSpace(auth[7:])
			if reTokenCookie.MatchString(t) {
				token = t
			}
		}
	} else if req.Method == http.MethodGet || s.cookies.Origem(req, s.urlPublica) == "propria" {
		token = s.cookies.Ler(req)
	}
	if token == "" {
		return "", 0, false
	}
	conta, ok := s.banco.ContaDaSessaoRapida(token)
	if ok {
		s.banco.TocarSessao(token, s.agoraMs())
	}
	return token, conta, ok
}

func (s *Servidor) api(w http.ResponseWriter, req *http.Request, rota string) {
	if rota == "/api/estado" {
		s.mundo.Travar()
		conta := map[string]int{"humanos": 0, "rotinas": 0, "agentes": 0, "moradores": 0}
		chave := map[string]string{"h": "humanos", "r": "rotinas", "a": "agentes", "m": "moradores"}
		for _, p := range s.mundo.Jogadores {
			if k, ok := chave[s.mundo.Controle(p)]; ok {
				conta[k]++
			}
		}
		s.mundo.Destravar()
		responderJSON(w, 200, conta)
		return
	}
	if rota == "/api/ranking" {
		q := req.URL.Query()
		lista := q.Get("lista")
		if lista == "" {
			lista = "geral"
		}
		modo := q.Get("modo")
		emLista := false
		for _, l := range jogo.LISTAS {
			if l == lista {
				emLista = true
				break
			}
		}
		modoValido := modo == "" || modoExiste(modo)
		if !emLista || !modoValido {
			erroJSON(w, 400, "Esse ranking não existe.")
			return
		}
		conc := s.lerConcorrentes()
		var modos []jogo.Modo
		if modo != "" {
			modos = append(modos, jogo.Modo(modo))
		}
		todos := jogo.Classificar(conc, lista, modos...)
		_, conta, temConta := s.sessao(req)
		publica := func(p jogo.Posicao) map[string]any {
			return map[string]any{"pos": p.Pos, "nome": p.Nome, "valor": p.Valor, "xp": p.XP}
		}
		linhas := make([]map[string]any, 0, 20)
		for i, p := range todos {
			if i >= 20 {
				break
			}
			linhas = append(linhas, publica(p))
		}
		var voce any
		if temConta {
			for _, p := range todos {
				if p.ID == conta {
					voce = publica(p)
					break
				}
			}
		}
		responderJSON(w, 200, map[string]any{"linhas": linhas, "total": len(todos), "voce": voce})
		return
	}
	if rota == "/api/conquistas" || rota == "/api/conquistas/ranking" {
		f := s.mundo.Feitos
		if f == nil || !f.Mostra() {
			erroJSON(w, 404, "Não existe.")
			return
		}
		if req.Method != http.MethodGet && (rota != "/api/conquistas" || req.Method != http.MethodHead) {
			erroJSON(w, 405, "Método não permitido.")
			return
		}
		if rota == "/api/conquistas" {
			servirCache(w, req, s.cacheConquistas)
			return
		}
		q := req.URL.Query()
		ordem := q.Get("ordem")
		if ordem == "" {
			ordem = "total"
		}
		modo := q.Get("modo")
		familia := q.Get("familia")
		raridade := q.Get("raridade")
		_, modoOk := jogo.MODOS_CONQUISTA[jogo.ModoConquista(modo)]
		_, famOk := jogo.FAMILIAS[jogo.Familia(familia)]
		_, rarOk := jogo.RARIDADES[jogo.Raridade(raridade)]
		if (ordem != "total" && ordem != "pontos") || (modo != "" && !modoOk) || (familia != "" && !famOk) || (raridade != "" && !rarOk) {
			erroJSON(w, 400, "Esse ranking não existe.")
			return
		}
		var contaPtr *int64
		if _, conta, ok := s.sessao(req); ok {
			c := conta
			contaPtr = &c
		}
		s.mundo.Travar()
		agora, moradores := s.mundo.SnapshotMoradores()
		s.mundo.Destravar()
		rk := f.RankingSemTrava(agora, moradores, jogo.FiltroRankingConquistas{
			Ordem:    ordem,
			Modo:     jogo.ModoConquista(modo),
			Familia:  jogo.Familia(familia),
			Raridade: jogo.Raridade(raridade),
		}, contaPtr)
		responderJSON(w, 200, rk)
		return
	}
	if rota == "/api/eventos/ranking" {
		if s.mundo.Eventos == nil {
			erroJSON(w, 404, "Os eventos estão desligados neste servidor.")
			return
		}
		q := req.URL.Query()
		modo := q.Get("modo")
		faixa := q.Get("faixa")
		semana := q.Get("semana")
		if semana == "" {
			semana = "atual"
		}
		if modo != "" {
			if _, ok := jogo.MODOS_ECO[jogo.ModoEco(modo)]; !ok {
				erroJSON(w, 400, "Esse ranking não existe.")
				return
			}
		}
		if faixa != "" {
			if _, ok := jogo.FAIXAS[jogo.Faixa(faixa)]; !ok {
				erroJSON(w, 400, "Esse ranking não existe.")
				return
			}
		}
		if semana != "atual" && semana != "passada" {
			erroJSON(w, 400, "Esse ranking não existe.")
			return
		}
		todos := s.rankingDeEventos(jogo.ModoEco(modo), jogo.Faixa(faixa), semana == "passada")
		_, conta, temConta := s.sessao(req)
		linhas := make([]jogo.Colocado, 0, 20)
		var voce any
		for i, p := range todos {
			if i < 20 {
				linhas = append(linhas, p)
			}
			if temConta && p.Conta == conta {
				voce = p
			}
		}
		responderJSON(w, 200, map[string]any{"linhas": linhas, "total": len(todos), "voce": voce})
		return
	}
	if rota == "/api/auth/provedores" {
		if req.Method != http.MethodGet && req.Method != http.MethodHead {
			erroJSON(w, 405, "Método não permitido.")
			return
		}
		responderJSON(w, 200, map[string]bool{
			"google": s.googleAtivo(),
			"apple":  s.appleAtivo(),
			"email":  s.emailAtivo(),
		})
		return
	}
	if rota == "/api/conta/acesso" && req.Method == http.MethodGet {
		_, conta, ok := s.sessao(req)
		if !ok {
			erroJSON(w, 401, "Entre de novo.")
			return
		}
		s.apiContaAcesso(w, conta)
		return
	}
	if rota == "/api/moderacao" {
		_, conta, ok := s.sessao(req)
		if !ok {
			erroJSON(w, 401, "Entre de novo.")
			return
		}
		s.verModeracao(w, req, conta)
		return
	}
	if req.Method == http.MethodGet && (rota == "/api/conta/dispositivos" || rota == "/api/conta/seguranca/atividade") {
		token, conta, ok := s.sessao(req)
		if !ok {
			erroJSON(w, 401, "Entre de novo.")
			return
		}
		if rota == "/api/conta/dispositivos" {
			s.apiDispositivosLeitura(w, req, token, conta)
			return
		}
		s.apiSegurancaAtividade(w, req, conta, 0)
		return
	}
	if req.Method != http.MethodPost {
		erroJSON(w, 405, "Método não permitido.")
		return
	}
	if !strings.HasPrefix(strings.ToLower(req.Header.Get("Content-Type")), "application/json") {
		erroJSON(w, 415, "Envie JSON.")
		return
	}
	origem := s.cookies.Origem(req, s.urlPublica)
	if origem == "outra" {
		erroJSON(w, 403, "Pedido de outra página.")
		return
	}
	if origem == "sem_https" {
		erroJSON(w, 403, "Este endereço não usa https, e a senha viajaria aberta. Abra o vale pelo endereço https.")
		return
	}
	if rota == "/api/mfa/verificar" {
		s.verificarMFALogin(w, req, origem)
		return
	}
	if rota == "/api/auth/social/iniciar" {
		s.apiSocialIniciar(w, req, origem)
		return
	}
	if rota == "/api/auth/social/concluir" {
		s.apiSocialConcluir(w, req, origem)
		return
	}
	if rota == "/api/auth/social/completar" {
		s.apiSocialCompletar(w, req, origem)
		return
	}
	if rota == "/api/conta/email/confirmar" {
		s.apiEmailConfirmar(w, req)
		return
	}
	if rota == "/api/recuperar/pedir" {
		s.apiRecuperarPedir(w, req)
		return
	}
	if rota == "/api/recuperar/redefinir" {
		s.apiRecuperarRedefinir(w, req, origem)
		return
	}
	if rota == "/api/registrar" || rota == "/api/entrar" || rota == "/api/conta/excluir" {
		espere := func() {
			erroJSON(w, 429, "Muitas tentativas. Espere alguns minutos.", map[string]string{"retry-after": "600"})
		}
		if s.excedeu(req, "", s.cfg.LimiteContas) {
			espere()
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
		if rota == "/api/conta/excluir" {
			if _, temDesafio := j["desafio"]; temDesafio {
				s.concluirExclusaoDesafio(w, req, j, origem)
				return
			}
		}
		nome, nomeStr := j["nome"].(string)
		senha, senhaStr := j["senha"].(string)
		confirmarNome, _ := j["confirmarNome"].(bool)
		if rota == "/api/conta/excluir" && confirmarNome && (!senhaStr || senha == "") {
			_, daqui, temSessao := s.sessao(req)
			if !temSessao {
				erroJSON(w, 401, "Entre de novo.")
				return
			}
			temSenha, errSenha := s.banco.ContaTemSenha(daqui)
			if errSenha != nil {
				erroJSON(w, 500, "Erro interno.")
				return
			}
			if temSenha {
				erroJSON(w, 400, "Informe nome e senha.")
				return
			}
			if s.socialAtivo() {
				ids, err := s.banco.IdentidadesDaConta(daqui)
				if err != nil {
					erroJSON(w, 500, "Erro interno.")
					return
				}
				var ativos []string
				for _, id := range ids {
					if s.provedorSocialAtivo(id.Provedor) {
						ativos = append(ativos, nomeProvedorSocial(id.Provedor))
					}
				}
				if len(ativos) > 0 {
					erroJSON(w, 400, "Confirme a exclusão entrando com "+strings.Join(ativos, " ou ")+".")
					return
				}
			}
			nomeDono, okNome := s.banco.NomeDaConta(daqui)
			if !okNome || !nomeStr || !strings.EqualFold(strings.TrimSpace(nome), nomeDono) {
				erroJSON(w, 400, "Digite exatamente o nome do personagem para confirmar.")
				return
			}
			// Mesmo sem senha local, contas com MFA ativo exigem confirmação de segundo fator antes da exclusão.
			s.excluirContaAposSenha(w, req, daqui, j, origem)
			return
		}
		if !nomeStr || !senhaStr || utf8.RuneCountInString(senha) > 200 {
			erroJSON(w, 400, "Informe nome e senha.")
			return
		}
		var conta int64
		var ok, voltou bool
		var aerr error
		var emailCadastro string
		if rota == "/api/registrar" {
			var erroNome string
			nome, erroNome = validarNomeConta(nome)
			if erroNome != "" {
				erroJSON(w, 400, erroNome)
				return
			}
			if rawEmail, tem := j["email"]; tem {
				sEmail, okStr := rawEmail.(string)
				if !okStr {
					erroJSON(w, 400, "Informe um endereço de e-mail válido.")
					return
				}
				sEmail = strings.TrimSpace(sEmail)
				if sEmail != "" {
					norm, okEmail := jogo.NormalizarEmail(sEmail)
					if !okEmail {
						erroJSON(w, 400, "Informe um endereço de e-mail válido.")
						return
					}
					emailCadastro = norm
				}
			}
			if ruim := SenhaRuim(senha, nome); ruim != "" {
				erroJSON(w, 400, ruim)
				return
			}
			if vazada := s.verificarSenhaVazada(req.Context(), senha); vazada != "" {
				erroJSON(w, 400, vazada)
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
			ip := s.ipDe(req)
			if !s.regHora.Reservar(ip, s.cfg.LimiteCadastroHora) {
				erroJSON(w, 429, "Muitas contas criadas deste endereço na última hora. Espere um pouco para tentar de novo.", map[string]string{"retry-after": strconv.Itoa(s.regHora.EsperaSegundos(ip))})
				return
			}
			if !s.regDia.Reservar(ip, s.cfg.LimiteCadastroDia) {
				s.regHora.Devolver(ip)
				erroJSON(w, 429, "Limite diário de contas criadas deste endereço atingido. Tente novamente amanhã.", map[string]string{"retry-after": strconv.Itoa(s.regDia.EsperaSegundos(ip))})
				return
			}
			devolverCadastro := true
			defer func() {
				if devolverCadastro {
					s.regHora.Devolver(ip)
					s.regDia.Devolver(ip)
				}
			}()
			conta, ok, aerr = s.banco.Cadastrar(nome, senha)
			if errors.Is(aerr, jogo.ErrOcupado) {
				erroJSON(w, 503, "Muita gente entrando agora. Tente de novo em instantes.", map[string]string{"retry-after": "5"})
				return
			}
			if aerr != nil {
				erroJSON(w, 500, "Erro interno.")
				return
			}
			if !ok {
				erroJSON(w, 409, "Esse nome já tem dono.")
				return
			}
			devolverCadastro = false
			quem := chaveQuemLogin(nome)
			s.acertou(quem, quem+"|"+ip)
			s.mundo.Travar()
			if p := s.mundo.Entrar(conta, ap); p != nil {
				_ = s.banco.Salvar(p.D.ID, p.D)
			}
			s.mundo.Destravar()
		} else {
			quem := chaveQuemLogin(nome)
			lugar := quem + "|" + s.ipDe(req)
			if s.travado(quem, lugar) {
				espere()
				return
			}
			conta, ok, aerr = s.banco.ConferirSenha(nome, senha)
			if errors.Is(aerr, jogo.ErrOcupado) {
				erroJSON(w, 503, "Muita gente entrando agora. Tente de novo em instantes.", map[string]string{"retry-after": "5"})
				return
			}
			if aerr != nil {
				erroJSON(w, 500, "Erro interno.")
				return
			}
			if !ok {
				erroJSON(w, 401, "Nome ou senha não conferem.")
				return
			}
			s.acertou(quem, lugar)
			if rota == "/api/conta/excluir" {
				// Não pede sessão: a senha (e o segundo fator, se MFA ativo) basta, inclusive em /excluir-conta.
				s.excluirContaAposSenha(w, req, conta, j, origem)
				return
			}
			temMFA, aerr := s.banco.TemMFAAtivo(conta)
			if aerr != nil {
				s.responderErroConsultaMFA(w)
				return
			}
			if temMFA {
				querCookie, _ := j["cookie"].(bool)
				s.entrarComMFA(w, req, conta, querCookie, origem)
				return
			}
			if voltou, aerr = s.banco.CancelarExclusao(conta); aerr != nil {
				erroJSON(w, 500, "Erro interno.")
				return
			}
			if voltou {
				s.registrarSeguranca(conta, jogo.EventoExclusaoCancelada, s.rotuloDispositivo(req))
			}
		}
		nomeDono, _ := s.banco.NomeDaConta(conta)
		emailConfirmacao := false
		if rota == "/api/registrar" && emailCadastro != "" && s.emailAtivo() {
			s.enfileirarVerificacaoCadastro(req, conta, nomeDono, emailCadastro)
			emailConfirmacao = true
		}
		if querCookie, _ := j["cookie"].(bool); querCookie && origem == "propria" {
			setCookie, err := s.abrirSessao(w, req, conta)
			if err != nil {
				erroJSON(w, 500, "Erro interno.")
				return
			}
			resp := map[string]any{"nome": nomeDono, "voltou": voltou}
			if emailConfirmacao {
				resp["emailConfirmacao"] = true
			}
			responderJSON(w, 200, resp, map[string]string{"set-cookie": setCookie})
			return
		}
		token, err := s.banco.CriarSessaoDetalhada(conta, 0, s.rotuloDispositivo(req), s.agoraMs())
		if err != nil {
			erroJSON(w, 500, "Erro interno.")
			return
		}
		resp := map[string]any{"token": token, "nome": nomeDono, "voltou": voltou}
		if emailConfirmacao {
			resp["emailConfirmacao"] = true
		}
		responderJSON(w, 200, resp)
		return
	}
	if rota == "/api/sair" {
		if token, _, ok := s.sessao(req); ok {
			s.derrubarSessao(token)
		}
		var extra []map[string]string
		if len(req.Header.Values("Authorization")) == 0 && origem == "propria" {
			extra = append(extra, map[string]string{"set-cookie": s.cookies.Apagar(req)})
		}
		responderJSON(w, 200, map[string]bool{"ok": true}, extra...)
		return
	}
	token, conta, ok := s.sessao(req)
	if !ok {
		erroJSON(w, 401, "Entre de novo.")
		return
	}
	switch {
	case strings.HasPrefix(rota, "/api/moderacao/"):
		s.mudarModeracao(w, req, rota, conta)
	case rota == "/api/sessao":
		if origem != "propria" || len(req.Header.Values("Authorization")) == 0 {
			erroJSON(w, 400, "Nada para trocar.")
			return
		}
		mfaEm, _ := s.banco.SessaoMFAEm(token)
		setCookie, err := s.abrirSessaoComMFA(w, req, conta, mfaEm)
		if err != nil {
			erroJSON(w, 500, "Erro interno.")
			return
		}
		s.derrubarSessao(token)
		nomeDono, _ := s.banco.NomeDaConta(conta)
		responderJSON(w, 200, map[string]string{"nome": nomeDono}, map[string]string{"set-cookie": setCookie})
	case strings.HasPrefix(rota, "/api/mfa/"):
		s.apiMFA(w, req, rota, token, conta, origem)
	case rota == "/api/conta/dispositivos" || strings.HasPrefix(rota, "/api/conta/dispositivos/") || strings.HasPrefix(rota, "/api/conta/seguranca/"):
		s.apiDispositivosMutacao(w, req, rota, token, conta, origem)
	case rota == "/api/conta/senha":
		s.trocarSenha(w, req, conta, token, origem)
	case rota == "/api/auth/social/desvincular":
		s.apiSocialDesvincular(w, req, token, conta)
	case rota == "/api/conta/email/iniciar":
		s.apiEmailIniciar(w, req, token, conta)
	case rota == "/api/conta/email/remover":
		s.apiEmailRemover(w, req, token, conta)
	case rota == "/api/chave":
		if s.excedeu(req, "chave", s.cfg.LimiteContas) {
			erroJSON(w, 429, "Muitas tentativas. Espere alguns minutos.", map[string]string{"retry-after": "600"})
			return
		}
		if !s.exigirStepUp(w, conta, token, "Confirme o código do autenticador para gerar a chave do agente.") {
			return
		}
		chave, err := s.banco.GerarChave(conta)
		if err != nil {
			erroJSON(w, 500, "Erro interno.")
			return
		}
		s.mcp.AcordarConta(conta)
		s.registrarSeguranca(conta, jogo.EventoChaveEcoCriada, s.rotuloDispositivo(req))
		responderJSON(w, 200, map[string]string{"chave": chave})
	case rota == "/api/chave/revogar":
		if s.excedeu(req, "chave", s.cfg.LimiteContas) {
			erroJSON(w, 429, "Muitas tentativas. Espere alguns minutos.", map[string]string{"retry-after": "600"})
			return
		}
		tinhaChave := s.banco.TemChave(conta)
		if err := s.banco.RevogarChave(conta); err != nil {
			erroJSON(w, 500, "Erro interno.")
			return
		}
		if tinhaChave {
			s.registrarSeguranca(conta, jogo.EventoChaveEcoRevogada, s.rotuloDispositivo(req))
		}
		s.mundo.Travar()
		if p := s.mundo.Jogadores[conta]; p != nil {
			s.mundo.DispensarAgente(p)
		}
		s.mundo.Destravar()
		s.mcp.AcordarConta(conta)
		responderJSON(w, 200, map[string]bool{"ok": true})
	case strings.HasPrefix(rota, "/api/oauth/"):
		if s.oauth == nil {
			erroJSON(w, 404, "Entrar por aplicativo não está ligado neste servidor.")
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
		sumiu := "Este pedido venceu ou já foi respondido. Volte ao aplicativo e conecte de novo."
		switch rota {
		case "/api/oauth/pedido":
			pid, _ := j["pedido"].(string)
			v := s.oauth.VerPedido(pid)
			if v == nil {
				erroJSON(w, 410, sumiu)
				return
			}
			nomeDono, _ := s.banco.NomeDaConta(conta)
			v["personagem"] = nomeDono
			precisaStepUp, aerr := s.precisaStepUp(conta, token)
			if aerr != nil {
				s.responderErroConsultaMFA(w)
				return
			}
			v["precisaStepUp"] = precisaStepUp
			responderJSON(w, 200, v)
		case "/api/oauth/consentir":
			pid, _ := j["pedido"].(string)
			sim, _ := j["sim"].(bool)
			if sim && !s.exigirStepUp(w, conta, token, "Confirme o código do autenticador para conectar este aplicativo.") {
				return
			}
			var escopos []string
			filtrar := false
			if lista, ok := j["escopos"].([]any); ok {
				filtrar = true
				for _, item := range lista {
					if str, ok := item.(string); ok {
						escopos = append(escopos, str)
					}
				}
			}
			ir := s.oauth.Consentir(conta, pid, sim, escopos, filtrar)
			if ir == "" {
				erroJSON(w, 410, sumiu)
				return
			}
			responderJSON(w, 200, map[string]string{"ir": ir})
		case "/api/oauth/conectados":
			responderJSON(w, 200, map[string]any{"aplicativos": s.oauth.Conectados(conta)})
		case "/api/oauth/desconectar":
			if s.excedeu(req, "oauth_desc", s.cfg.LimiteContas) {
				erroJSON(w, 429, "Muitas tentativas. Espere alguns minutos.", map[string]string{"retry-after": "600"})
				return
			}
			idVal, _ := inteiroDe(j["id"])
			if !s.oauth.Desconectar(conta, int64(idVal)) {
				erroJSON(w, 404, "Esse aplicativo não está conectado.")
				return
			}
			responderJSON(w, 200, map[string]bool{"ok": true})
		default:
			erroJSON(w, 404, "Não existe.")
		}
	default:
		erroJSON(w, 404, "Não existe.")
	}
}

func (s *Servidor) trocarSenha(w http.ResponseWriter, req *http.Request, conta int64, token, origem string) {
	if !s.exigirStepUp(w, conta, token, "Confirme o código do autenticador para trocar a senha.") {
		return
	}
	espere := func() {
		erroJSON(w, 429, "Muitas tentativas. Espere alguns minutos.", map[string]string{"retry-after": "600"})
	}
	chaveConta := "senha|" + strconv.FormatInt(conta, 10)
	ipExcedeu := s.excedeu(req, "senha", s.cfg.LimiteContas)
	contaExcedeu := s.porNome.Excedeu(chaveConta, limiteSenhaConta)
	if ipExcedeu || contaExcedeu {
		espere()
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
	temSenha, errSenha := s.banco.ContaTemSenha(conta)
	if errSenha != nil {
		erroJSON(w, 500, "Erro interno.")
		return
	}
	senhaAtual, okAtual := j["senhaAtual"].(string)
	novaSenha, okNova := j["novaSenha"].(string)
	if !okNova || novaSenha == "" || utf8.RuneCountInString(novaSenha) > 200 {
		erroJSON(w, 400, "Informe a nova senha.")
		return
	}
	if temSenha && (!okAtual || senhaAtual == "" || utf8.RuneCountInString(senhaAtual) > 200) {
		erroJSON(w, 400, "Informe a senha atual e a nova senha.")
		return
	}
	nomeDono, okNome := s.banco.NomeDaConta(conta)
	if !okNome {
		erroJSON(w, 401, "Entre de novo.")
		return
	}
	if ruim := SenhaRuim(novaSenha, nomeDono); ruim != "" {
		erroJSON(w, 400, ruim)
		return
	}
	if temSenha && novaSenha == senhaAtual {
		erroJSON(w, 400, "A nova senha precisa ser diferente da atual.")
		return
	}
	if vazada := s.verificarSenhaVazada(req.Context(), novaSenha); vazada != "" {
		erroJSON(w, 400, vazada)
		return
	}
	if temSenha {
		idConf, okSenha, aerr := s.banco.ConferirSenha(nomeDono, senhaAtual)
		if errors.Is(aerr, jogo.ErrOcupado) {
			erroJSON(w, 503, "Muita gente entrando agora. Tente de novo em instantes.", map[string]string{"retry-after": "5"})
			return
		}
		if aerr != nil {
			erroJSON(w, 500, "Erro interno.")
			return
		}
		if !okSenha || idConf != conta {
			erroJSON(w, 401, "A senha atual não confere.")
			return
		}
	}
	mfaEmAtual, _ := s.banco.SessaoMFAEm(token)
	if err := s.banco.AlterarSenha(conta, novaSenha); err != nil {
		if errors.Is(err, jogo.ErrOcupado) {
			erroJSON(w, 503, "Muita gente entrando agora. Tente de novo em instantes.", map[string]string{"retry-after": "5"})
			return
		}
		erroJSON(w, 500, "Erro interno.")
		return
	}
	s.porNome.Esquecer(chaveConta)
	s.limparBloqueioLogin(nomeDono)
	s.mfa.RevogarDesafiosDaConta(conta)
	if s.oauth != nil {
		s.oauth.RevogarPendentesDaConta(conta)
	}
	if revogarAgentes, _ := j["revogarAgentes"].(bool); revogarAgentes {
		_ = s.banco.RevogarAgentesDaConta(conta)
		s.mundo.Travar()
		if p := s.mundo.Jogadores[conta]; p != nil {
			s.mundo.DispensarAgente(p)
		}
		s.mundo.Destravar()
		s.mcp.AcordarConta(conta)
	}
	s.registrarSeguranca(conta, jogo.EventoSenhaAlterada, s.rotuloDispositivo(req))

	novoToken, err := s.banco.CriarSessaoDetalhada(conta, mfaEmAtual, s.rotuloDispositivo(req), s.agoraMs())
	if err != nil {
		s.rede.EncerrarSessoesDaConta(conta, "")
		erroJSON(w, 500, "Senha alterada, mas não foi possível renovar a sessão. Entre de novo.")
		return
	}
	s.rede.EncerrarSessoesDaConta(conta, novoToken)

	if len(req.Header.Values("Authorization")) == 0 && origem == "propria" {
		setCookie := s.cookies.Escrever(req, novoToken, jogo.DiasSessao*86_400)
		var setConf string
		if s.cookies.LerConfianca(req) != "" {
			setConf = s.cookies.ApagarConfianca(req)
		}
		adicionarCookies(w, setCookie, setConf)
		responderJSON(w, 200, map[string]any{"ok": true, "criada": !temSenha})
		return
	}
	responderJSON(w, 200, map[string]any{"ok": true, "criada": !temSenha, "token": novoToken})
}

func (s *Servidor) verificarSenhaVazada(ctx context.Context, senha string) string {
	if s.hibp != nil && s.hibp.Vazada(ctx, senha) {
		return msgSenhaVazada
	}
	return ""
}

// aparenciaDoJSON valida o esquemaAparencia (mesma regra de rede.go).
func aparenciaDoJSON(v any) (*jogo.Aparencia, bool) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, false
	}
	var a []int
	if err := json.Unmarshal(b, &a); err != nil || len(a) != len(jogo.CAMPOS) {
		return nil, false
	}
	for i, n := range a {
		if n < 0 || n >= jogo.CAMPOS[i].Opcoes {
			return nil, false
		}
	}
	ap := jogo.Aparencia(a)
	return &ap, true
}

func modoExiste(modo string) bool {
	_, ok := jogo.MODOS[modo]
	return ok
}

// rankingDeEventos cacheia o ranking de eventos por 10 s por filtro e consulta o banco fora de m.mu.
func (s *Servidor) rankingDeEventos(modo jogo.ModoEco, faixa jogo.Faixa, passada bool) []jogo.Colocado {
	s.mundo.Travar()
	sem := s.mundo.Eventos.Semana()
	_, moradores := s.mundo.SnapshotMoradores()
	s.mundo.Destravar()
	if passada {
		sem--
	}
	agoraMs := s.agoraMs()
	chave := fmt.Sprintf("%s|%s|%d", modo, faixa, sem)
	s.rankEvMu.Lock()
	if s.rankEv != nil {
		if r, ok := s.rankEv[chave]; ok && agoraMs-r.em <= 10_000 {
			linhas := r.linhas
			s.rankEvMu.Unlock()
			return linhas
		}
	}
	s.rankEvMu.Unlock()

	linhas := s.mundo.Eventos.RankingSemTrava(sem, moradores, jogo.FiltroEco{Modo: modo, Faixa: faixa})

	s.rankEvMu.Lock()
	if s.rankEv == nil {
		s.rankEv = map[string]cacheRankingEv{}
	}
	s.rankEv[chave] = cacheRankingEv{em: agoraMs, linhas: linhas}
	s.rankEvMu.Unlock()
	return linhas
}

// lerConcorrentes devolve o cache de 30 s do ranking sem segurar m.mu durante o I/O de banco.
func (s *Servidor) lerConcorrentes() []jogo.Concorrente {
	agora := time.Now().UnixMilli()
	s.concMu.Lock()
	if s.concorrentes != nil && agora-s.lidosEm <= 30_000 {
		lista := s.concorrentes
		s.concMu.Unlock()
		return lista
	}
	s.concMu.Unlock()

	base, err := s.banco.ConcorrentesRapido()
	if err != nil {
		s.concMu.Lock()
		lista := s.concorrentes
		s.concMu.Unlock()
		return lista
	}
	s.mundo.Travar()
	mesclados := s.mundo.MesclarConcorrentesVivos(base)
	s.mundo.Destravar()

	s.concMu.Lock()
	s.concorrentes = mesclados
	s.lidosEm = agora
	s.concMu.Unlock()
	return mesclados
}

func (s *Servidor) apagarContasVencidas() {
	defer func() {
		if rec := recover(); rec != nil {
			fmt.Fprintf(os.Stderr, "Erro na exclusão de contas: %v\n", rec)
		}
	}()
	s.mundo.Travar()
	defer s.mundo.Destravar()
	if n := s.mundo.ApagarContasVencidas(time.Now().UnixMilli()); n > 0 {
		fmt.Printf("Contas excluídas a pedido do dono: %d\n", n)
	}
}

// ===== laço =================================================================

// Rodar sobe o HTTP e o laço do jogo; bloqueia até Parar() ou sinal.
func (s *Servidor) Rodar(ctx context.Context) error {
	endereco := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Porta)
	s.srv = &http.Server{
		Addr:              endereco,
		Handler:           http.HandlerFunc(s.handler),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    32 << 10,
	}

	// Laço de passo fixo: se o processo atrasar, recupera alguns ticks em vez de esticar o tempo.
	var bgWG sync.WaitGroup
	medidor := jogo.NewMedidor(jogo.TICK, nil)
	proximo := time.Now().UnixMilli()
	laco := time.NewTicker(jogo.TICK / 2 * time.Millisecond)
	bgWG.Add(1)
	go func() {
		defer bgWG.Done()
		defer laco.Stop()
		for {
			select {
			case <-s.parar:
				return
			case <-laco.C:
			}
			n := 0
			for time.Now().UnixMilli() >= proximo && n < 5 {
				n++
				inicio := agoraMs()
				g0 := s.banco.TempoGravando().Seconds() * 1000
				c0 := cpuMs()
				snap := s.rede.proximoQuadro()
				s.mundo.Travar()
				s.mundo.Tick(proximo)
				s.rede.CapturarQuadro(snap)
				s.mundo.Destravar()
				simulado := agoraMs()
				s.rede.TransmitirQuadro(snap)
				fim := agoraMs()
				medidor.Tick(jogo.AmostraTick{
					Inicio:   inicio,
					Simulado: simulado,
					Fim:      fim,
					Gravacao: s.banco.TempoGravando().Seconds()*1000 - g0,
					CPU:      cpuMs() - c0,
				})
				proximo += jogo.TICK
			}
			if time.Now().UnixMilli()-proximo > 1000 {
				proximo = time.Now().UnixMilli()
			}
		}
	}()

	// Moradores pensam a cada 2 s.
	pensar := time.NewTicker(2 * time.Second)
	bgWG.Add(1)
	go func() {
		defer bgWG.Done()
		defer pensar.Stop()
		for {
			select {
			case <-s.parar:
				return
			case <-pensar.C:
			}
			func() {
				defer func() {
					if rec := recover(); rec != nil {
						fmt.Fprintf(os.Stderr, "Erro nos moradores: %v\n", rec)
					}
				}()
				s.mundo.Travar()
				s.moradores.Pensar()
				s.mundo.Destravar()
			}()
		}
	}()

	// Contas com o prazo de exclusão vencido somem na subida e depois a cada 10 minutos;
	// também limpa tokens de recuperação/verificação expirados.
	apagar := time.NewTicker(10 * time.Minute)
	bgWG.Add(1)
	go func() {
		defer bgWG.Done()
		defer apagar.Stop()
		for {
			s.apagarContasVencidas()
			s.banco.LimparTokensRecuperacao(s.agoraMs())
			s.mfa.Limpar()
			_ = s.banco.LimparDispositivosMFAExpirados(s.agoraMs())
			_, _ = s.banco.LimparMFAPendentesExpirados(s.agoraMs())
			select {
			case <-s.parar:
				return
			case <-apagar.C:
			}
		}
	}()

	erro := make(chan error, 1)
	go func() { erro <- s.srv.ListenAndServe() }()
	fmt.Printf("Vale dos Ecos no ar\n  Jogo: http://localhost:%d\n  MCP:  http://localhost:%d/mcp\n", s.cfg.Porta, s.cfg.Porta)

	select {
	case <-ctx.Done():
	case <-s.parar:
	case e := <-erro:
		if e != nil && !errors.Is(e, http.ErrServerClosed) {
			s.Parar()
			bgWG.Wait()
			return e
		}
	}
	// Encerrar na ordem segura: sinaliza parada (acorda aguardar e laços), fecha WebSockets (o
	// jogo já parou), drena HTTP em voo, fecha quem entrou nesse meio-tempo, espera os laços de
	// fundo e só então fecha mundo e banco.
	s.Parar()
	s.rede.Fechar()
	ctx2, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = s.srv.Shutdown(ctx2)
	s.rede.Fechar()
	bgWG.Wait()
	s.aguardarEmails(2 * time.Second)
	s.mundo.Fechar()
	_ = s.banco.Fechar()
	return nil
}

// RodarSinais sobe o servidor e o encerra em SIGINT/SIGTERM.
func (s *Servidor) RodarSinais(ctx context.Context) error {
	ctx2, cancelar := context.WithCancel(ctx)
	defer cancelar()
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		select {
		case <-sig:
			cancelar()
		case <-ctx2.Done():
		}
	}()
	return s.Rodar(ctx2)
}

// agoraMs é o relógio monotônico em ms (para o Medidor).
func agoraMs() float64 {
	return float64(time.Now().UnixNano()) / 1e6
}
