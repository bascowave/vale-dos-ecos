// Quem pode entrar e por onde: cookie da sessão, origem dos pedidos e limite de tentativas.
package transporte

import (
	"crypto/sha256"
	"crypto/subtle"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

var loopbackHosts = map[string]bool{
	"localhost": true,
	"127.0.0.1": true,
	"[::1]":     true,
	"::1":       true,
}

const (
	dezMinMs             int64 = 600_000
	umaHoraMs            int64 = 3_600_000
	umDiaMs              int64 = 86_400_000
	maxEntradasLimitador       = 50_000
)

// Limitador conta tentativas por chave dentro de uma janela deslizante simples.
type Limitador struct {
	mu     sync.Mutex
	contas map[string]*tentativa
	janela int64
	agora  func() int64
	parar  chan struct{}
	once   sync.Once
}

// NewLimitador cria um Limitador com limpeza periódica a cada 60 s.
func NewLimitador(janelaMs int64, agoraFn func() int64) *Limitador {
	if janelaMs <= 0 {
		janelaMs = dezMinMs
	}
	if agoraFn == nil {
		agoraFn = func() int64 { return time.Now().UnixMilli() }
	}
	l := &Limitador{
		contas: map[string]*tentativa{},
		janela: janelaMs,
		agora:  agoraFn,
		parar:  make(chan struct{}),
	}
	go func() {
		tk := time.NewTicker(60 * time.Second)
		defer tk.Stop()
		for {
			select {
			case <-tk.C:
				l.Limpar()
			case <-l.parar:
				return
			}
		}
	}()
	return l
}

// Parar encerra a goroutine de limpeza (idempotente).
func (l *Limitador) Parar() {
	l.once.Do(func() { close(l.parar) })
}

// Limpar remove chaves cuja janela já expirou.
func (l *Limitador) Limpar() {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.agora()
	for k, v := range l.contas {
		if now-v.em >= l.janela {
			delete(l.contas, k)
		}
	}
}

// Excedeu conta mais uma tentativa para chave e diz se passou do limite.
func (l *Limitador) Excedeu(chave string, limite int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.agora()
	t := l.contas[chave]
	if t == nil && len(l.contas) >= maxEntradasLimitador {
		for k, v := range l.contas {
			if now-v.em >= l.janela {
				delete(l.contas, k)
			}
		}
		if len(l.contas) >= maxEntradasLimitador {
			return true
		}
	}
	if t == nil || now-t.em >= l.janela {
		t = &tentativa{n: 0, em: now}
		l.contas[chave] = t
	}
	t.n++
	return t.n > limite
}

// Reservar tenta reservar uma vaga dentro da janela sem ultrapassar o limite.
func (l *Limitador) Reservar(chave string, limite int) bool {
	if limite <= 0 {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.agora()
	t := l.contas[chave]
	if t == nil && len(l.contas) >= maxEntradasLimitador {
		for k, v := range l.contas {
			if now-v.em >= l.janela {
				delete(l.contas, k)
			}
		}
		if len(l.contas) >= maxEntradasLimitador {
			return false
		}
	}
	if t == nil || now-t.em >= l.janela {
		t = &tentativa{n: 0, em: now}
		l.contas[chave] = t
	}
	if t.n >= limite {
		return false
	}
	t.n++
	return true
}

// Devolver estorna uma vaga reservada quando a operação falha antes de concluir.
func (l *Limitador) Devolver(chave string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	t := l.contas[chave]
	if t == nil {
		return
	}
	if t.n > 1 {
		t.n--
	} else {
		delete(l.contas, chave)
	}
}

// EsperaSegundos devolve quantos segundos faltam para a janela da chave expirar (mínimo 1).
func (l *Limitador) EsperaSegundos(chave string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	t := l.contas[chave]
	if t == nil {
		return int(l.janela / 1000)
	}
	falta := l.janela - (l.agora() - t.em)
	if falta <= 1000 {
		return 1
	}
	return int((falta + 999) / 1000)
}

// Contar devolve quantas tentativas a chave já acumulou na janela ativa, sem incrementar.
func (l *Limitador) Contar(chave string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	t := l.contas[chave]
	if t == nil || l.agora()-t.em >= l.janela {
		return 0
	}
	return t.n
}

// Esquecer limpa o contador de uma chave.
func (l *Limitador) Esquecer(chave string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.contas, chave)
}

// EsquecerPrefixo limpa todos os contadores cujas chaves começam com prefixo.
func (l *Limitador) EsquecerPrefixo(prefixo string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for k := range l.contas {
		if strings.HasPrefix(k, prefixo) {
			delete(l.contas, k)
		}
	}
}

var reV4 = regexp.MustCompile(`(?i)^(?:::ffff:)?(\d+\.\d+\.\d+\.\d+)$`)

// RedeDoIP normaliza IPv4 (inclusive ::ffff:) e reduz IPv6 ao bloco /64.
func RedeDoIP(ip string) string {
	if m := reV4.FindStringSubmatch(ip); m != nil {
		return m[1]
	}
	if !strings.Contains(ip, ":") {
		return ip
	}
	semZona := strings.SplitN(strings.ToLower(ip), "%", 2)[0]
	partes := strings.SplitN(semZona, "::", 2)
	var ini []string
	if partes[0] != "" {
		ini = strings.Split(partes[0], ":")
	}
	var fim []string
	hasComp := len(partes) == 2
	if hasComp && partes[1] != "" {
		fim = strings.Split(partes[1], ":")
	}
	grupos := make([]string, 0, 8)
	grupos = append(grupos, ini...)
	if hasComp {
		faltam := 8 - len(ini) - len(fim)
		if faltam < 0 {
			faltam = 0
		}
		for i := 0; i < faltam; i++ {
			grupos = append(grupos, "0")
		}
		grupos = append(grupos, fim...)
	}
	if len(grupos) > 4 {
		grupos = grupos[:4]
	}
	for i, g := range grupos {
		trimmed := strings.TrimLeft(g, "0")
		if trimmed == "" {
			grupos[i] = "0"
		} else {
			grupos[i] = trimmed
		}
	}
	return strings.Join(grupos, ":") + "::/64"
}

const (
	// HeaderProxyIP carrega o IP real do cliente enviado por um proxy de borda autenticado (ex.: Cloudflare Pages _worker.js).
	HeaderProxyIP = "X-Vale-Client-IP"
	// HeaderProxySegredo autentica HeaderProxyIP usando o segredo compartilhado PROXY_SEGREDO.
	HeaderProxySegredo = "X-Vale-Proxy-Segredo"
)

func segredoProxyConfere(recebido, esperado string) bool {
	if esperado == "" || recebido == "" {
		return false
	}
	a := sha256.Sum256([]byte(recebido))
	b := sha256.Sum256([]byte(esperado))
	return subtle.ConstantTimeCompare(a[:], b[:]) == 1
}

func extrairIPDeXFF(valores []string) (string, bool) {
	for i := len(valores) - 1; i >= 0; i-- {
		partes := strings.Split(valores[i], ",")
		for j := len(partes) - 1; j >= 0; j-- {
			cand := strings.TrimSpace(partes[j])
			if cand == "" {
				continue
			}
			if addr, err := netip.ParseAddr(cand); err == nil {
				return RedeDoIP(addr.WithZone("").Unmap().String()), true
			}
			// O valor mais próximo do proxy reverso não é um IP válido: não recua para IPs enviados pelo cliente.
			return "", false
		}
	}
	return "", false
}

// IPDe extrai o IP (ou /64 no IPv6) da requisição.
func IPDe(req *http.Request, atrasDeProxy bool) string {
	return IPDeBorda(req, atrasDeProxy, "")
}

// IPDeBorda extrai o IP (ou /64 no IPv6) da requisição. Quando segredoProxy está definido,
// entra em modo estrito de borda: confia em X-Vale-Client-IP apenas quando X-Vale-Proxy-Segredo
// confere em tempo constante (sem duplicatas) e nunca cai em X-Forwarded-For (vai direto para RemoteAddr).
// Sem segredoProxy e com atrasDeProxy=true, lê o último endereço IP válido de X-Forwarded-For (multi-header).
func IPDeBorda(req *http.Request, atrasDeProxy bool, segredoProxy string) string {
	if segredoProxy != "" {
		segs := req.Header.Values(HeaderProxySegredo)
		ips := req.Header.Values(HeaderProxyIP)
		if len(segs) == 1 && len(ips) == 1 && segredoProxyConfere(segs[0], segredoProxy) {
			if ip := strings.TrimSpace(ips[0]); ip != "" {
				if addr, err := netip.ParseAddr(ip); err == nil {
					return RedeDoIP(addr.WithZone("").Unmap().String())
				}
			}
		}
	} else if atrasDeProxy {
		if ip, ok := extrairIPDeXFF(req.Header.Values("X-Forwarded-For")); ok {
			return ip
		}
	}
	host := req.RemoteAddr
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	if host == "" {
		return "?"
	}
	return RedeDoIP(host)
}

func hostSemPorta(req *http.Request) string {
	u, err := url.Parse("http://" + req.Host)
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Hostname())
}

// Cookies gerencia o cookie de sessão (__Host-vale em produção, vale_<porta> em localhost/rede de teste).
type Cookies struct {
	porta       int
	httpNaRede  bool
	forcarHTTPS bool
}

// NewCookies cria o gerenciador de cookies.
func NewCookies(porta int, httpNaRede bool) *Cookies {
	return &Cookies{porta: porta, httpNaRede: httpNaRede}
}

// NewCookiesSeguros cria o gerenciador de cookies travando __Host- e Secure em produção
// (quando URL_PUBLICA é https ou o servidor escuta fora de loopback sem HTTP_NA_REDE=1),
// impedindo que um cabeçalho Host: localhost degrade a segurança do cookie.
func NewCookiesSeguros(porta int, httpNaRede, forcarHTTPS bool) *Cookies {
	return &Cookies{porta: porta, httpNaRede: httpNaRede, forcarHTTPS: forcarHTTPS && !httpNaRede}
}

func (c *Cookies) aberto(req *http.Request) bool {
	if c.httpNaRede {
		return true
	}
	if c.forcarHTTPS {
		return false
	}
	return loopbackHosts[hostSemPorta(req)]
}

func (c *Cookies) nome(req *http.Request) string {
	if c.aberto(req) {
		return "vale_" + strconv.Itoa(c.porta)
	}
	return "__Host-vale"
}

func (c *Cookies) nomeConfianca(req *http.Request) string {
	if c.aberto(req) {
		return "vale_confianca_" + strconv.Itoa(c.porta)
	}
	return "__Host-vale-confianca"
}

var reTokenCookie = regexp.MustCompile(`^[\w-]{43}$`)

func (c *Cookies) lerPorNome(req *http.Request, nome string) string {
	prefixo := nome + "="
	bruto := strings.Join(req.Header.Values("Cookie"), "; ")
	if bruto == "" {
		return ""
	}
	achados := []string{}
	for _, parte := range strings.Split(bruto, ";") {
		p := strings.TrimSpace(parte)
		if strings.HasPrefix(p, prefixo) {
			achados = append(achados, p[len(prefixo):])
		}
	}
	if len(achados) != 1 || !reTokenCookie.MatchString(achados[0]) {
		return ""
	}
	return achados[0]
}

func (c *Cookies) escreverPorNome(req *http.Request, nome, token string, segundos int) string {
	sec := ""
	if !c.aberto(req) {
		sec = "; Secure"
	}
	return nome + "=" + token + "; Path=/; Max-Age=" + strconv.Itoa(segundos) + "; HttpOnly; SameSite=Strict" + sec
}

// Ler devolve o token do cookie de sessão, rejeitando duplicatas e formatos inválidos.
func (c *Cookies) Ler(req *http.Request) string {
	return c.lerPorNome(req, c.nome(req))
}

// Escrever monta o valor do cabeçalho Set-Cookie da sessão.
func (c *Cookies) Escrever(req *http.Request, token string, segundos int) string {
	return c.escreverPorNome(req, c.nome(req), token, segundos)
}

// Apagar monta o cabeçalho Set-Cookie que remove o cookie da sessão.
func (c *Cookies) Apagar(req *http.Request) string {
	return c.Escrever(req, "", 0)
}

// LerConfianca devolve o token do cookie de navegador confiável (30 dias), rejeitando duplicatas e formatos inválidos.
func (c *Cookies) LerConfianca(req *http.Request) string {
	return c.lerPorNome(req, c.nomeConfianca(req))
}

// EscreverConfianca monta o cabeçalho Set-Cookie do navegador confiável (__Host-vale-confianca em produção).
func (c *Cookies) EscreverConfianca(req *http.Request, token string, segundos int) string {
	return c.escreverPorNome(req, c.nomeConfianca(req), token, segundos)
}

// ApagarConfianca monta o cabeçalho Set-Cookie que remove o cookie de navegador confiável.
func (c *Cookies) ApagarConfianca(req *http.Request) string {
	return c.EscreverConfianca(req, "", 0)
}

func (c *Cookies) nomeOIDC(req *http.Request) string {
	if c.aberto(req) {
		return "vale_oidc_" + strconv.Itoa(c.porta)
	}
	return "__Host-vale-oidc"
}

// LerOIDC devolve o token do cookie temporário de transação OIDC (SameSite=Lax).
func (c *Cookies) LerOIDC(req *http.Request) string {
	return c.lerPorNome(req, c.nomeOIDC(req))
}

// EscreverOIDC cria o cookie curto de transação OIDC (SameSite=Lax, Path=/ para compatibilidade com __Host-).
func (c *Cookies) EscreverOIDC(req *http.Request, token string, segundos int) string {
	sec := ""
	if !c.aberto(req) {
		sec = "; Secure"
	}
	return c.nomeOIDC(req) + "=" + token + "; Path=/; Max-Age=" + strconv.Itoa(segundos) + "; HttpOnly; SameSite=Lax" + sec
}

// ApagarOIDC remove o cookie temporário de transação OIDC.
func (c *Cookies) ApagarOIDC(req *http.Request) string {
	return c.EscreverOIDC(req, "", 0)
}

// EscreverOIDCCrossPost cria o cookie curto de transação OIDC para callbacks cross-site via POST
// (ex.: Sign in with Apple com response_mode=form_post). Em HTTPS usa SameSite=None; Secure para
// que o navegador envie o cookie no POST vindo de appleid.apple.com; em HTTP local cai para SameSite=Lax.
func (c *Cookies) EscreverOIDCCrossPost(req *http.Request, token string, segundos int) string {
	if c.aberto(req) {
		return c.EscreverOIDC(req, token, segundos)
	}
	return c.nomeOIDC(req) + "=" + token + "; Path=/; Max-Age=" + strconv.Itoa(segundos) + "; HttpOnly; SameSite=None; Secure"
}

// ApagarOIDCCrossPost remove o cookie temporário de transação OIDC cross-site POST.
func (c *Cookies) ApagarOIDCCrossPost(req *http.Request) string {
	return c.EscreverOIDCCrossPost(req, "", 0)
}

// Origem classifica a origem do pedido: "propria", "nenhuma", "sem_https" ou "outra".
func (c *Cookies) Origem(req *http.Request, publica string) string {
	vals := req.Header.Values("Origin")
	if len(vals) == 0 {
		if req.Header.Get("Sec-Fetch-Site") != "" {
			return "outra"
		}
		return "nenhuma"
	}
	if len(vals) > 1 {
		return "outra"
	}
	o := vals[0]
	if publica != "" && o == publica {
		return "propria"
	}
	u, err := url.Parse(o)
	if err != nil {
		return "outra"
	}
	if u.Host != req.Host || (u.Scheme != "http" && u.Scheme != "https") {
		return "outra"
	}
	if u.Scheme == "https" || c.aberto(req) {
		return "propria"
	}
	return "sem_https"
}

var senhasComuns = func() map[string]bool {
	lista := strings.Fields("12345678 123456789 1234567890 0123456789 87654321 987654321 11111111 00000000 12341234 11223344 123123123 1q2w3e4r 1q2w3e4r5t 1qaz2wsx qwertyui qwertyuiop qwerty123 asdfghjk asdfghjkl zxcvbnm1 password password1 password123 passw0rd iloveyou princess football baseball sunshine superman starwars trustno1 whatever letmein1 welcome1 admin123 abcd1234 abc12345 abcdefgh senha123 senha1234 senha12345 minhasenha mudar123 brasil123 flamengo corinthians palmeiras saopaulo valedosecos")
	m := make(map[string]bool, len(lista))
	for _, s := range lista {
		m[s] = true
	}
	return m
}()

var reSoResto = regexp.MustCompile(`^\W*\d{0,4}\W*$`)

// SenhaRuim explica por que a senha não serve para uma conta nova, ou devolve "".
func SenhaRuim(senha, nome string) string {
	if utf8.RuneCountInString(senha) < 8 {
		return "A senha precisa ter pelo menos 8 caracteres."
	}
	s := strings.ToLower(senha)
	n := strings.ToLower(nome)
	unicos := map[rune]bool{}
	for _, r := range s {
		unicos[r] = true
	}
	if senhasComuns[s] || len(unicos) < 3 {
		return "Essa senha é das primeiras que alguém tentaria. Escolha outra; uma frase curta funciona bem."
	}
	resto := s
	if n != "" {
		resto = strings.ReplaceAll(s, n, "")
	}
	if n != "" && strings.Contains(s, n) && reSoResto.MatchString(resto) {
		return "A senha não pode ser o próprio nome. Escolha outra; uma frase curta funciona bem."
	}
	return ""
}
