// Verificação de senhas vazadas via Have I Been Pwned (k-anonymity por prefixo SHA-1).
package transporte

import (
	"bufio"
	"container/list"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	hibpURLPadrao    = "https://api.pwnedpasswords.com/range/"
	hibpTimeout      = 1800 * time.Millisecond
	hibpTTLPadrao    = 15 * time.Minute
	hibpMaxEntradas  = 100 // cada lista ocupa ~220 KB em memória: 100 dão uns 22 MB
	hibpMaxRespostaB = 256 * 1024

	msgSenhaVazada = "Essa senha já apareceu em vazamentos de dados. Escolha outra; uma frase curta funciona bem."
)

// VerificadorSenhaVazada informa se uma senha aparece em vazamentos conhecidos.
// Falhas de rede ou timeout devem falhar aberto (devolver false) para não travar cadastros.
type VerificadorSenhaVazada interface {
	Vazada(ctx context.Context, senha string) bool
}

// OpcoesHIBP ajusta endereço, tempo limite e cache do ClienteHIBP (útil em testes).
type OpcoesHIBP struct {
	BaseURL     string
	Timeout     time.Duration
	TTL         time.Duration
	MaxEntradas int
	Client      *http.Client
	Agora       func() time.Time
}

type entradaHIBP struct {
	prefixo string
	sufixos map[string]struct{}
	expira  time.Time
}

// ClienteHIBP consulta a API Pwned Passwords enviando apenas os 5 primeiros hex do SHA-1,
// com Add-Padding: true, timeout curto, cache LRU em memória e fail-open automático.
type ClienteHIBP struct {
	baseURL     string
	timeout     time.Duration
	ttl         time.Duration
	maxEntradas int
	client      *http.Client
	agora       func() time.Time

	mu    sync.Mutex
	itens map[string]*list.Element
	ordem *list.List
}

// NewClienteHIBP cria um ClienteHIBP com valores padrão seguros.
func NewClienteHIBP(ops ...OpcoesHIBP) *ClienteHIBP {
	var cfg OpcoesHIBP
	if len(ops) > 0 {
		cfg = ops[0]
	}
	baseURL := strings.TrimSpace(cfg.BaseURL)
	if baseURL == "" {
		baseURL = hibpURLPadrao
	}
	if !strings.HasSuffix(baseURL, "/") {
		baseURL += "/"
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = hibpTimeout
	}
	ttl := cfg.TTL
	if ttl <= 0 {
		ttl = hibpTTLPadrao
	}
	maxEnt := cfg.MaxEntradas
	if maxEnt <= 0 {
		maxEnt = hibpMaxEntradas
	}
	cli := cfg.Client
	if cli == nil {
		cli = &http.Client{Timeout: timeout}
	}
	agoraFn := cfg.Agora
	if agoraFn == nil {
		agoraFn = time.Now
	}
	return &ClienteHIBP{
		baseURL:     baseURL,
		timeout:     timeout,
		ttl:         ttl,
		maxEntradas: maxEnt,
		client:      cli,
		agora:       agoraFn,
		itens:       make(map[string]*list.Element),
		ordem:       list.New(),
	}
}

// Vazada consulta o prefixo SHA-1 (case-sensitive) no cache LRU ou na API HIBP.
// Em qualquer erro de rede, status != 200 ou timeout, falha aberto retornando false.
func (c *ClienteHIBP) Vazada(ctx context.Context, senha string) bool {
	if c == nil || senha == "" {
		return false
	}
	sum := sha1.Sum([]byte(senha))
	hexHash := strings.ToUpper(hex.EncodeToString(sum[:]))
	prefixo, sufixo := hexHash[:5], hexHash[5:]

	if sufixos, ok := c.lerCache(prefixo); ok {
		_, achou := sufixos[sufixo]
		return achou
	}

	sufixos, ok := c.consultar(ctx, prefixo)
	if !ok {
		return false // fail-open: não cacheia falhas temporárias
	}
	c.gravarCache(prefixo, sufixos)
	_, achou := sufixos[sufixo]
	return achou
}

func (c *ClienteHIBP) lerCache(prefixo string) (map[string]struct{}, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	elem, ok := c.itens[prefixo]
	if !ok {
		return nil, false
	}
	ent := elem.Value.(*entradaHIBP)
	if !c.agora().Before(ent.expira) {
		c.ordem.Remove(elem)
		delete(c.itens, prefixo)
		return nil, false
	}
	c.ordem.MoveToFront(elem)
	return ent.sufixos, true
}

func (c *ClienteHIBP) gravarCache(prefixo string, sufixos map[string]struct{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	expira := c.agora().Add(c.ttl)
	if elem, ok := c.itens[prefixo]; ok {
		ent := elem.Value.(*entradaHIBP)
		ent.sufixos = sufixos
		ent.expira = expira
		c.ordem.MoveToFront(elem)
		return
	}
	ent := &entradaHIBP{prefixo: prefixo, sufixos: sufixos, expira: expira}
	elem := c.ordem.PushFront(ent)
	c.itens[prefixo] = elem
	for c.ordem.Len() > c.maxEntradas {
		antigo := c.ordem.Back()
		if antigo == nil {
			break
		}
		c.ordem.Remove(antigo)
		delete(c.itens, antigo.Value.(*entradaHIBP).prefixo)
	}
}

func (c *ClienteHIBP) consultar(ctx context.Context, prefixo string) (map[string]struct{}, bool) {
	if ctx == nil {
		ctx = context.Background()
	}
	ctxReq, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctxReq, http.MethodGet, c.baseURL+prefixo, nil)
	if err != nil {
		return nil, false
	}
	req.Header.Set("Add-Padding", "true")
	req.Header.Set("User-Agent", "vale-dos-ecos")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return nil, false
	}

	sufixos := make(map[string]struct{})
	sc := bufio.NewScanner(io.LimitReader(resp.Body, hibpMaxRespostaB))
	for sc.Scan() {
		linha := strings.TrimSpace(sc.Text())
		if linha == "" {
			continue
		}
		suf, cntStr, ok := strings.Cut(linha, ":")
		if !ok {
			continue
		}
		suf = strings.ToUpper(strings.TrimSpace(suf))
		if len(suf) != 35 {
			continue
		}
		cnt, err := strconv.Atoi(strings.TrimSpace(cntStr))
		if err != nil || cnt <= 0 {
			// Linhas de preenchimento (Add-Padding: true) chegam com contagem 0 e não são vazamentos.
			continue
		}
		sufixos[suf] = struct{}{}
	}
	if sc.Err() != nil {
		return nil, false
	}
	return sufixos, true
}
