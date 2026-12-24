// Ponto de entrada HTTP: página, contas, WebSocket, MCP e o laço do jogo.
// Porte de src/servidor.ts.
//
// Concorrência: como o TS é single-thread, todo acesso ao Mundo/Banco a partir
// de handlers, WS e MCP passa por m.Travar()/Destravar(). O laço do tick trava
// uma vez para Tick + Transmitir (atômico).
package transporte

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	"github.com/bascowave/vale-dos-ecos/web"
)

// Config são os ajustes do servidor vindos do ambiente (main.go preenche).
type Config struct {
	Host         string // HOST, padrão 127.0.0.1
	Porta        int    // PORT, padrão 3737
	CodigoFonte  string // CODIGO_FONTE, padrão o repositório no GitHub
	Proxy        bool   // PROXY=1: confia em X-Forwarded-For
	LimiteContas int    // LIMITE_CONTAS, padrão 20 tentativas por IP a cada 10 min
}

// Servidor reúne mundo, banco, rede, MCP e o estado HTTP.
type Servidor struct {
	mundo     *jogo.Mundo
	banco     *jogo.Banco
	moradores *jogo.Moradores
	rede      *Rede
	mcp       *Mcp
	wiki      []byte
	srv       *http.Server
	parar     chan struct{}
	pararOnce sync.Once

	cfg Config

	// Limite de login/cadastro por IP.
	tentMu     sync.Mutex
	tentativas map[string]*tentativa
	limparTent *time.Ticker

	// Cache do ranking (ler todos os personagens é caro).
	concMu       sync.Mutex
	concorrentes []jogo.Concorrente
	lidosEm      int64
}

type tentativa struct {
	n  int
	em int64
}

// NewServidor monta o servidor sobre um mundo já criado.
func NewServidor(m *jogo.Mundo, banco *jogo.Banco, moradores *jogo.Moradores, cfg Config) *Servidor {
	s := &Servidor{
		mundo: m, banco: banco, moradores: moradores,
		parar: make(chan struct{}), cfg: cfg,
		tentativas: map[string]*tentativa{},
	}
	s.mcp = NewMcp(s)
	s.rede = NewRede(s, m, banco)
	wiki, _ := json.Marshal(jogo.DadosDaWiki(m.Mapa))
	s.wiki = wiki
	return s
}

// Parar sinaliza o encerramento (idempotente).
func (s *Servidor) Parar() { s.pararOnce.Do(func() { close(s.parar) }) }

// ===== estáticos ==========================================================

var tiposMIME = map[string]string{
	".html":  "text/html; charset=utf-8",
	".js":    "text/javascript; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".svg":   "image/svg+xml",
	".woff2": "font/woff2",
}

// PUBLICOS é a lista fechada de arquivos servidos (como no TS: nada fora dela).
var PUBLICOS = map[string]string{
	"/":                        "index.html",
	"/wiki":                    "wiki.html",
	"/estilo.css":              "estilo.css",
	"/jogo.js":                 "jogo.js",
	"/pintura.js":              "pintura.js",
	"/aparencia.js":            "aparencia.js",
	"/personagem.js":           "personagem.js",
	"/criador.js":              "criador.js",
	"/paineis.js":              "paineis.js",
	"/icone.svg":               "icone.svg",
	"/wiki.js":                 "wiki.js",
	"/wiki.css":                "wiki.css",
	"/fontes/titulo-500.woff2": "fontes/titulo-500.woff2",
	"/fontes/titulo-700.woff2": "fontes/titulo-700.woff2",
	"/fontes/texto-400.woff2":  "fontes/texto-400.woff2",
	"/fontes/texto-700.woff2":  "fontes/texto-700.woff2",
}

const csp = "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; connect-src 'self' ws: wss:; frame-ancestors 'none'; base-uri 'none'"

func responderJSON(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("content-type", "application/json; charset=utf-8")
	w.Header().Set("cache-control", "no-store")
	w.WriteHeader(status)
	b, _ := json.Marshal(corpo)
	_, _ = w.Write(b)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	responderJSON(w, status, map[string]string{"erro": msg})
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

// handler é o http.Handler do servidor.
func (s *Servidor) handler(w http.ResponseWriter, req *http.Request) {
	if req.URL.Path == "/ws" {
		s.rede.handleWS(w, req)
		return
	}
	ww := &respWriter{ResponseWriter: w}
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
	local := s.cfg.Host == "127.0.0.1" || s.cfg.Host == "localhost" || s.cfg.Host == "::1"
	if local && !hostValido(req) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte("Host recusado."))
		return // proteção contra DNS rebinding: recusa hosts estranhos
	}
	switch {
	case rota == "/mcp":
		s.mcp.ServeHTTP(w, req)
		return
	case strings.HasPrefix(rota, "/api/"):
		s.api(w, req, rota)
		return
	case rota == "/codigo":
		http.Redirect(w, req, s.cfg.CodigoFonte, http.StatusFound)
		return
	case rota == "/wiki.json" && req.Method == http.MethodGet:
		w.Header().Set("content-type", "application/json; charset=utf-8")
		w.Header().Set("cache-control", "no-cache")
		w.Header().Set("x-content-type-options", "nosniff")
		_, _ = w.Write(s.wiki)
		return
	case rota == "/mercado.json" && req.Method == http.MethodGet:
		s.mundo.Travar()
		precos := map[string]int64{}
		for _, k := range jogo.OrdemItens() {
			precos[k] = s.mundo.PrecoDeVenda(k)
		}
		resumo := s.mundo.Mercado.Resumo()
		s.mundo.Destravar()
		responderJSON(w, 200, map[string]any{"precos": precos, "resumo": resumo})
		return
	}
	arq, ok := PUBLICOS[rota]
	if !ok || (req.Method != http.MethodGet && req.Method != http.MethodHead) {
		w.Header().Set("content-type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("Não encontrado"))
		return
	}
	dado, err := fs.ReadFile(web.FS, arq)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("Não encontrado"))
		return
	}
	ext := path.Ext(arq)
	cache := "no-cache"
	if ext == ".woff2" {
		cache = "public, max-age=604800"
	}
	w.Header().Set("content-type", tiposMIME[ext])
	w.Header().Set("cache-control", cache)
	w.Header().Set("x-content-type-options", "nosniff")
	w.Header().Set("referrer-policy", "no-referrer")
	w.Header().Set("content-security-policy", csp)
	w.WriteHeader(http.StatusOK)
	if req.Method != http.MethodHead {
		_, _ = w.Write(dado)
	}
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

var nomeConta = regexp.MustCompile(`^[\p{L}][\p{L}\p{N}_]{2,15}$`)

// ipDe extrai o IP do cliente (último X-Forwarded-For se atrás de proxy).
func (s *Servidor) ipDe(req *http.Request) string {
	if s.cfg.Proxy {
		if fwd := req.Header.Get("X-Forwarded-For"); fwd != "" {
			partes := strings.Split(fwd, ",")
			return strings.TrimSpace(partes[len(partes)-1])
		}
	}
	if host, _, err := net.SplitHostPort(req.RemoteAddr); err == nil {
		return host
	}
	if req.RemoteAddr != "" {
		return req.RemoteAddr
	}
	return "?"
}

// excedeu conta uma tentativa de login/cadastro; true quando passou do limite.
func (s *Servidor) excedeu(ip string) bool {
	agora := time.Now().UnixMilli()
	s.tentMu.Lock()
	defer s.tentMu.Unlock()
	t := s.tentativas[ip]
	if t == nil {
		t = &tentativa{em: agora}
		s.tentativas[ip] = t
	}
	t.n++
	return t.n > s.cfg.LimiteContas
}

func (s *Servidor) limparTentativas() {
	agora := time.Now().UnixMilli()
	s.tentMu.Lock()
	defer s.tentMu.Unlock()
	for k, v := range s.tentativas {
		if agora-v.em > 600_000 {
			delete(s.tentativas, k)
		}
	}
}

// sessao devolve o token e a conta da sessão, ou false.
func (s *Servidor) sessao(req *http.Request) (string, int64, bool) {
	auth := req.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "Bearer ") || len(auth) <= 7 {
		return "", 0, false
	}
	token := strings.TrimSpace(auth[7:])
	conta, ok := s.banco.ContaDaSessao(token)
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
		s.mundo.Travar()
		conc := s.lerConcorrentes()
		var modos []jogo.Modo
		if modo != "" {
			modos = append(modos, jogo.Modo(modo))
		}
		todos := jogo.Classificar(conc, lista, modos...)
		_, conta, temConta := s.sessao(req)
		s.mundo.Destravar()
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
	if req.Method != http.MethodPost {
		erroJSON(w, 405, "Método não permitido.")
		return
	}
	if !strings.HasPrefix(strings.ToLower(req.Header.Get("Content-Type")), "application/json") {
		erroJSON(w, 415, "Envie JSON.")
		return
	}
	if rota == "/api/registrar" || rota == "/api/entrar" {
		if s.excedeu(s.ipDe(req)) {
			erroJSON(w, 429, "Muitas tentativas. Espere alguns minutos.")
			return
		}
		j, err := corpoReq(req)
		if err != nil {
			if errors.Is(err, errGrande) {
				erroJSON(w, 500, "Erro interno.")
			} else {
				erroJSON(w, 400, "JSON inválido.")
			}
			return
		}
		nome, nomeStr := j["nome"].(string)
		senha, senhaStr := j["senha"].(string)
		if !nomeStr || !senhaStr || utf8.RuneCountInString(senha) > 200 {
			erroJSON(w, 400, "Informe nome e senha.")
			return
		}
		var conta int64
		var ok bool
		var aerr error
		if rota == "/api/registrar" {
			if !nomeConta.MatchString(nome) {
				erroJSON(w, 400, "O nome precisa ter de 3 a 16 letras ou números, começando por letra.")
				return
			}
			if utf8.RuneCountInString(senha) < 8 {
				erroJSON(w, 400, "A senha precisa ter pelo menos 8 caracteres.")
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
			conta, ok, aerr = s.banco.CriarConta(nome, senha)
			if aerr != nil {
				erroJSON(w, 500, "Erro interno.")
				return
			}
			if !ok {
				erroJSON(w, 409, "Esse nome já tem dono.")
				return
			}
			s.mundo.Travar()
			if p := s.mundo.Entrar(conta, ap); p != nil {
				_ = s.banco.Salvar(p.D.ID, p.D)
			}
			s.mundo.Destravar()
		} else {
			conta, ok = s.banco.ConferirSenha(nome, senha)
			if !ok {
				erroJSON(w, 401, "Nome ou senha não conferem.")
				return
			}
		}
		token, err := s.banco.CriarSessao(conta)
		if err != nil {
			erroJSON(w, 500, "Erro interno.")
			return
		}
		nomeDono, _ := s.banco.NomeDaConta(conta)
		responderJSON(w, 200, map[string]any{"token": token, "nome": nomeDono})
		return
	}
	token, conta, ok := s.sessao(req)
	if !ok {
		erroJSON(w, 401, "Entre de novo.")
		return
	}
	switch rota {
	case "/api/chave":
		chave, err := s.banco.GerarChave(conta)
		if err != nil {
			erroJSON(w, 500, "Erro interno.")
			return
		}
		responderJSON(w, 200, map[string]string{"chave": chave})
	case "/api/chave/revogar":
		if err := s.banco.RevogarChave(conta); err != nil {
			erroJSON(w, 500, "Erro interno.")
			return
		}
		responderJSON(w, 200, map[string]bool{"ok": true})
	case "/api/sair":
		if err := s.banco.EncerrarSessao(token); err != nil {
			erroJSON(w, 500, "Erro interno.")
			return
		}
		responderJSON(w, 200, map[string]bool{"ok": true})
	default:
		erroJSON(w, 404, "Não existe.")
	}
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

// lerConcorrentes devolve o cache de 30 s do ranking. Chamar com m.mu tomado.
func (s *Servidor) lerConcorrentes() []jogo.Concorrente {
	agora := time.Now().UnixMilli()
	s.concMu.Lock()
	defer s.concMu.Unlock()
	if agora-s.lidosEm > 30_000 {
		entradas, err := s.banco.Ranking()
		if err == nil {
			lista := make([]jogo.Concorrente, 0, len(entradas))
			for _, e := range entradas {
				var d struct {
					ID       int64                `json:"id"`
					Nome     string               `json:"nome"`
					XP       map[jogo.Pericia]int `json:"xp"`
					XpModo   jogo.XpPorModo       `json:"xpModo"`
					Historia *jogo.HistoriaDeVida `json:"historia"`
				}
				if err := json.Unmarshal(e.Dados, &d); err != nil {
					continue
				}
				if s.mundo.Moradores[d.ID] {
					continue
				}
				if j := s.mundo.Jogadores[d.ID]; j != nil {
					lista = append(lista, jogo.Concorrente{
						ID: j.D.ID, Nome: j.D.Nome, XP: j.D.XP, XpModo: j.D.XpModo, Historia: j.D.Historia,
					})
				} else {
					lista = append(lista, jogo.Concorrente{
						ID: d.ID, Nome: d.Nome, XP: d.XP, XpModo: d.XpModo, Historia: d.Historia,
					})
				}
			}
			s.concorrentes = lista
			s.lidosEm = agora
		}
	}
	return s.concorrentes
}

// ===== laço =================================================================

// Rodar sobe o HTTP e o laço do jogo; bloqueia até Parar() ou sinal.
func (s *Servidor) Rodar(ctx context.Context) error {
	endereco := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Porta)
	s.srv = &http.Server{
		Addr:              endereco,
		Handler:           http.HandlerFunc(s.handler),
		ReadHeaderTimeout: 10 * time.Second,
	}
	s.limparTent = time.NewTicker(60 * time.Second)
	go func() {
		for {
			select {
			case <-s.parar:
				return
			case <-s.limparTent.C:
				s.limparTentativas()
			}
		}
	}()

	// Laço de passo fixo: se o processo atrasar, recupera alguns ticks em vez de esticar o tempo.
	medidor := jogo.NewMedidor(jogo.TICK, nil)
	proximo := time.Now().UnixMilli()
	laco := time.NewTicker(jogo.TICK / 2 * time.Millisecond)
	go func() {
		for {
			select {
			case <-s.parar:
				laco.Stop()
				return
			case <-laco.C:
			}
			n := 0
			for time.Now().UnixMilli() >= proximo && n < 5 {
				n++
				inicio := agoraMs()
				g0 := s.banco.TempoGravando().Seconds() * 1000
				c0 := cpuMs()
				s.mundo.Travar()
				s.mundo.Tick(proximo)
				s.rede.transmitir()
				s.mundo.Destravar()
				simulado := agoraMs()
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
	go func() {
		for {
			select {
			case <-s.parar:
				pensar.Stop()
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

	erro := make(chan error, 1)
	go func() { erro <- s.srv.ListenAndServe() }()
	fmt.Printf("Vale dos Ecos no ar\n  Jogo: http://localhost:%d\n  MCP:  http://localhost:%d/mcp\n", s.cfg.Porta, s.cfg.Porta)

	select {
	case <-ctx.Done():
	case <-s.parar:
	case e := <-erro:
		if e != nil && !errors.Is(e, http.ErrServerClosed) {
			return e
		}
	}
	// Encerrar: para os laços, fecha conexões e grava tudo.
	s.Parar()
	if s.limparTent != nil {
		s.limparTent.Stop()
	}
	s.rede.Fechar()
	s.mundo.Travar()
	s.mundo.SalvarTudo()
	s.mundo.Destravar()
	_ = s.banco.Fechar()
	ctx2, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = s.srv.Shutdown(ctx2)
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

// cpuMs soma user+system do processo em ms (lê /proc/self/stat; 0 fora do Linux).
func cpuMs() float64 {
	b, err := os.ReadFile("/proc/self/stat")
	if err != nil {
		return 0
	}
	// campos 14 e 15 (utime, stime) em jiffies, depois do último ')' do nome.
	s := string(b)
	i := strings.LastIndex(s, ")")
	if i < 0 {
		return 0
	}
	campos := strings.Fields(s[i+1:])
	if len(campos) < 13 {
		return 0
	}
	utime, err1 := strconv.ParseFloat(campos[11], 64)
	stime, err2 := strconv.ParseFloat(campos[12], 64)
	if err1 != nil || err2 != nil {
		return 0
	}
	const hz = 100.0 // USER_HZ no Linux
	return (utime + stime) * 1000 / hz
}
