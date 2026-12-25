// WebSocket dos navegadores: envia só o que mudou, só para quem está perto.
// Porte de src/rede.ts.
//
// Concorrência: o TS é single-thread; aqui todo acesso ao Mundo/Banco passa por
// m.Travar()/Destravar() (o mutex do próprio Mundo). Os métodos públicos de Rede
// travam por conta própria; transmitir() assume a trava já tomada pelo laço do
// tick (tick + transmissão atômicos, como no TS).
package transporte

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	"github.com/gorilla/websocket"
)

const (
	maxConexoes = 1000
	maxPayload  = 16 * 1024
	pingCada    = 30 * time.Second
	fichasMax   = 60.0
	fichasPorMs = 0.03
	grupoCada   = 8  // quadros entre uma atualização de grupo e outra
	andamentoCada = 40 // quadros entre atualizações de andamento (2 s)
	janelaGrupo = 20_000
)

var upgrader = websocket.Upgrader{
	// A verificação de origem é feita em handleWS antes do Upgrade.
	CheckOrigin: func(r *http.Request) bool { return true },
}

// conexao é um cliente WebSocket (jogador, espectador ou ainda sem entrar).
type conexao struct {
	ws         *websocket.Conn
	wmu        sync.Mutex // um escritor por vez (gorilla não permite concorrência)
	cookie     string
	sessao     string
	p          *jogo.Jogador
	assiste    bool
	visto      map[string]int // id da entidade → última versão enviada
	fichas     float64
	em         int64  // ms do último quadro de fichas
	grupo      string // último JSON de grupo enviado (comparação por string, como no TS)
	andamento  string // última chave de andamento enviada
	eventos    int    // última versão de ocorrências enviada
	covil      string // o que já foi enviado da masmorra
	chefes     string // último retrato dos chefes do mundo enviado
	ouvinte    *jogo.Ouvinte
	fecharOnce sync.Once
	vivo       atomic.Bool
	fechado    atomic.Bool
}

// Rede é o conjunto de conexões e o que cada uma já viu.
type Rede struct {
	srv        *Servidor
	mundo      *jogo.Mundo
	banco      *jogo.Banco
	lerCookie  func(*http.Request) string
	conexoes   map[*conexao]bool
	mu         sync.Mutex // protege conexoes (handleWS e o ticker rodam fora do m.mu do mundo)
	boasVindas string
	quadros    int
	eventosEm  int // próximo quadro em que a tela pode receber ocorrências
	camera     struct {
		x, y int
		sala int
		id   string
		ate  int64
	}
}

// NewRede monta a rede e registra o callback de falas do mundo.
func NewRede(s *Servidor, m *jogo.Mundo, banco *jogo.Banco, versao string, lerCookie func(*http.Request) string) *Rede {
	if lerCookie == nil {
		lerCookie = func(*http.Request) string { return "" }
	}
	r := &Rede{srv: s, mundo: m, banco: banco, lerCookie: lerCookie, conexoes: map[*conexao]bool{}}
	r.boasVindas = string(boasVindasJSON(m, versao))
	m.AoFalar = append(m.AoFalar, func(f jogo.Fala) {
		j := falaJSON(f)
		var alvos []*conexao
		r.mu.Lock()
		for c := range r.conexoes {
			alvos = append(alvos, c)
		}
		r.mu.Unlock()
		for _, c := range alvos {
			if f.Grupo == nil || (c.p != nil && func() bool {
				g := m.Grupos.De(c.p)
				return g != nil && g.ID == *f.Grupo
			}()) {
				r.enviar(c, j)
			}
		}
	})
	if m.Eventos != nil {
		m.Eventos.AddAoTerminar(func(conta int64, res jogo.ResultadoEvento) {
			premio := ""
			if res.Premio != nil {
				premio = jogo.DescreverPremio(*res.Premio)
			}
			b, _ := json.Marshal(map[string]any{
				"t": "resultado", "id": res.ID, "modelo": res.Modelo, "nome": res.Nome,
				"estado": res.Estado, "elegivel": res.Elegivel, "contribuicao": int(math.Round(res.Parte * 100)),
				"pontos": res.Pontos, "modo": jogo.MODOS_ECO[res.Modo], "mortes": res.Mortes,
				"motivo": res.Motivo, "premio": premio,
			})
			msg := string(b)
			var alvos []*conexao
			r.mu.Lock()
			for c := range r.conexoes {
				alvos = append(alvos, c)
			}
			r.mu.Unlock()
			for _, c := range alvos {
				if c.p != nil && c.p.D.ID == conta {
					r.enviar(c, msg)
				}
			}
		})
	}
	// Sonda de vida: quem não responde pong é derrubado (como o setInterval de 30 s do TS).
	go func() {
		t := time.NewTicker(pingCada)
		defer t.Stop()
		for {
			select {
			case <-s.parar:
				return
			case <-t.C:
			}
			var alvos []*conexao
			r.mu.Lock()
			for c := range r.conexoes {
				alvos = append(alvos, c)
			}
			r.mu.Unlock()
			for _, c := range alvos {
				if !c.vivo.Load() {
					c.ws.Close()
					continue
				}
				c.vivo.Store(false)
				_ = c.ws.WriteControl(websocket.PingMessage, []byte{}, time.Now().Add(5*time.Second))
				r.mundo.Travar()
				if c.p != nil && c.sessao != "" {
					if _, ok := r.banco.ContaDaSessao(c.sessao); !ok {
						r.expulsar(c)
					}
				}
				r.mundo.Destravar()
			}
		}
	}()
	return r
}

// Online é quantos clientes estão conectados.
func (r *Rede) Online() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.conexoes)
}

// EncerrarSessao expulsa todas as abas abertas com o token dado.
func (r *Rede) EncerrarSessao(token string) {
	if token == "" {
		return
	}
	var alvos []*conexao
	r.mu.Lock()
	for c := range r.conexoes {
		alvos = append(alvos, c)
	}
	r.mu.Unlock()
	r.mundo.Travar()
	defer r.mundo.Destravar()
	for _, c := range alvos {
		if c.p != nil && c.sessao == token {
			r.expulsar(c)
		}
	}
}

func (r *Rede) expulsar(c *conexao) {
	r.sair(c)
	c.visto = map[string]int{}
	r.enviar(c, `{"t":"sessao_invalida"}`)
}

// Fechar encerra todas as conexões com código 1001.
func (r *Rede) Fechar() {
	r.mu.Lock()
	var alvos []*conexao
	for c := range r.conexoes {
		alvos = append(alvos, c)
	}
	r.mu.Unlock()
	for _, c := range alvos {
		_ = c.ws.WriteControl(websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseGoingAway, "servidor reiniciando"),
			time.Now().Add(2*time.Second))
		c.ws.Close()
	}
}

// ===== mensagens vindas do cliente =======================================

// dadosMsg carrega os campos compostos já validados de uma mensagem.
type dadosMsg struct {
	plano       *jogo.Plano
	instintos   *jogo.Instintos
	aparencia   *jogo.Aparencia
	frase       *string
	temDestaque bool
	destaque    []string
	temTitulo   bool
	titulo      *string
}

func inteiroDe(v any) (int, bool) {
	f, ok := v.(float64)
	if !ok || math.Trunc(f) != f || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return int(f), true
}

func textoDe(m map[string]any, k string) (string, bool) {
	v, ok := m[k]
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

func inteiroMsg(m map[string]any, k string, min, max int) (int, bool) {
	v, ok := m[k]
	if !ok {
		return 0, false
	}
	n, ok := inteiroDe(v)
	if !ok || n < min || n > max {
		return 0, false
	}
	return n, true
}

func textoMsg(m map[string]any, k string, min, max int) (string, bool) {
	v, ok := m[k]
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	if !ok || utf8.RuneCountInString(s) < min || utf8.RuneCountInString(s) > max {
		return "", false
	}
	return s, true
}

// textoMsgOpcional valida uma string opcional: ausente vale; presente tem de ser string dentro do limite.
func textoMsgOpcional(m map[string]any, k string, max int) (*string, bool) {
	v, tem := m[k]
	if !tem {
		return nil, true
	}
	if v == nil {
		return nil, false // zod .optional() não aceita null
	}
	s, ok := v.(string)
	if !ok || utf8.RuneCountInString(s) > max {
		return nil, false
	}
	return &s, true
}

func boolMsg(m map[string]any, k string) (bool, bool) {
	v, ok := m[k]
	if !ok {
		return false, false
	}
	b, ok := v.(bool)
	return b, ok
}

func emACOES(acao string) bool {
	for _, a := range jogo.TodasAcoes() {
		if a == acao {
			return true
		}
	}
	return false
}

// validarPassoJSON confere um passo do esquema (faixas do zod esquemaPasso).
func validarPassoJSON(p jogo.Passo) bool {
	if !emACOES(p.Acao) {
		return false
	}
	if p.Alvo != nil && utf8.RuneCountInString(*p.Alvo) > 40 {
		return false
	}
	if p.Item != nil && utf8.RuneCountInString(*p.Item) > 40 {
		return false
	}
	if p.Quantidade != nil && (*p.Quantidade < 1 || *p.Quantidade > 5000) {
		return false
	}
	if p.Preco != nil && (*p.Preco < 1 || *p.Preco > 1_000_000) {
		return false
	}
	if p.X != nil && (*p.X < 0 || *p.X > 159) {
		return false
	}
	if p.Y != nil && (*p.Y < 0 || *p.Y > 159) {
		return false
	}
	if p.Segundos != nil && (*p.Segundos < 1 || *p.Segundos > 43_200) {
		return false
	}
	return true
}

// parsePlanoJSON valida o esquemaPlano (com repetir padrão 1) de um valor JSON cru.
func parsePlanoJSON(v any) (*jogo.Plano, bool) {
	if v == nil {
		return nil, false
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, false
	}
	var fio struct {
		Nome     *string      `json:"nome"`
		Intencao *string      `json:"intencao"`
		Passos   []jogo.Passo `json:"passos"`
		Repetir  *int         `json:"repetir"`
		Guarda   *jogo.Guarda `json:"guarda"`
		SemFolego string      `json:"sem_folego"`
	}
	if err := json.Unmarshal(b, &fio); err != nil {
		return nil, false
	}
	if jogo.ValidarSemFolego(fio.SemFolego) != nil {
		return nil, false
	}
	if fio.Guarda != nil {
		if err := jogo.ValidarGuarda(fio.Guarda); err != nil {
			return nil, false
		}
	}
	if fio.Nome != nil {
		n := strings.TrimSpace(*fio.Nome)
		if utf8.RuneCountInString(n) > 40 {
			return nil, false
		}
		fio.Nome = &n
	}
	if fio.Intencao != nil {
		n := strings.TrimSpace(*fio.Intencao)
		if utf8.RuneCountInString(n) > 200 {
			return nil, false
		}
		fio.Intencao = &n
	}
	if len(fio.Passos) < 1 || len(fio.Passos) > 30 {
		return nil, false
	}
	for _, p := range fio.Passos {
		if !validarPassoJSON(p) {
			return nil, false
		}
	}
	repetir := 1
	if fio.Repetir != nil {
		repetir = *fio.Repetir
	}
	if repetir < 0 || repetir > 1000 {
		return nil, false
	}
	return &jogo.Plano{Nome: fio.Nome, Intencao: fio.Intencao, Passos: fio.Passos, Repetir: repetir, Guarda: fio.Guarda, SemFolego: fio.SemFolego}, true
}

// parseInstintosJSON valida o esquemaInstintos completo (todos os campos).
func parseInstintosJSON(v any) (*jogo.Instintos, bool) {
	if v == nil {
		return nil, false
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, false
	}
	var fio struct {
		CurarAbaixo  *int    `json:"curar_abaixo"`
		FugirAbaixo  *int    `json:"fugir_abaixo"`
		MochilaCheia *string `json:"mochila_cheia"`
		Revidar      *bool   `json:"revidar"`
		Esquivar     *bool   `json:"esquivar"`
	}
	if err := json.Unmarshal(b, &fio); err != nil {
		return nil, false
	}
	if fio.CurarAbaixo == nil || *fio.CurarAbaixo < 0 || *fio.CurarAbaixo > 95 {
		return nil, false
	}
	if fio.FugirAbaixo == nil || *fio.FugirAbaixo < 0 || *fio.FugirAbaixo > 90 {
		return nil, false
	}
	if fio.MochilaCheia == nil {
		return nil, false
	}
	switch *fio.MochilaCheia {
	case "depositar", "vender", "parar":
	default:
		return nil, false
	}
	if fio.Revidar == nil || fio.Esquivar == nil {
		return nil, false
	}
	return &jogo.Instintos{
		CurarAbaixo:  *fio.CurarAbaixo,
		FugirAbaixo:  *fio.FugirAbaixo,
		MochilaCheia: *fio.MochilaCheia,
		Revidar:      *fio.Revidar,
		Esquivar:     *fio.Esquivar,
	}, true
}

// aparenciaValida confere o esquemaAparencia: 9 inteiros, cada um dentro do limite do campo.
func aparenciaValida(v any) (*jogo.Aparencia, bool) {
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

// inteiroLivre valida um z.int() sem faixa (ids de contrato/oferta).
func inteiroLivre(m map[string]any, k string) (int64, bool) {
	v, ok := m[k]
	if !ok {
		return 0, false
	}
	f, ok := v.(float64)
	if !ok || math.Trunc(f) != f || math.IsNaN(f) || math.IsInf(f, 0) || math.Abs(f) > 1<<53 {
		return 0, false
	}
	return int64(f), true
}

// interpretar valida a mensagem contra o union discriminado do TS.
// Devolve o mapa decodificado e os campos compostos, ou ok=false.
func interpretar(bruto []byte) (map[string]any, *dadosMsg, bool) {
	var m map[string]any
	if err := json.Unmarshal(bruto, &m); err != nil || m == nil {
		return nil, nil, false
	}
	t, ok := m["t"].(string)
	if !ok {
		return nil, nil, false
	}
	d := &dadosMsg{}
	switch t {
	case "entrar":
		if _, tem := m["token"]; tem {
			tok, ok := textoDe(m, "token")
			if !ok || utf8.RuneCountInString(tok) > 100 {
				return nil, nil, false
			}
		}
	case "assistir", "parar", "assumir", "devolver", "dispensar_passos", "mercado", "rota":
	case "dir":
		if _, ok := inteiroMsg(m, "x", -1, 1); !ok {
			return nil, nil, false
		}
		if _, ok := inteiroMsg(m, "y", -1, 1); !ok {
			return nil, nil, false
		}
	case "ir":
		if _, ok := inteiroMsg(m, "x", 0, 159); !ok {
			return nil, nil, false
		}
		if _, ok := inteiroMsg(m, "y", 0, 159); !ok {
			return nil, nil, false
		}
	case "alvo":
		if _, ok := textoMsg(m, "id", 0, 12); !ok {
			return nil, nil, false
		}
	case "plano":
		pl, ok := parsePlanoJSON(m["plano"])
		if !ok {
			return nil, nil, false
		}
		if _, tem := m["breve"]; tem {
			if _, ok := m["breve"].(bool); !ok {
				return nil, nil, false
			}
		}
		d.plano = pl
	case "agente":
		if _, ok := boolMsg(m, "sim"); !ok {
			return nil, nil, false
		}
	case "instintos":
		ins, ok := parseInstintosJSON(m["instintos"])
		if !ok {
			return nil, nil, false
		}
		d.instintos = ins
	case "equipar", "comer":
		if _, ok := textoMsg(m, "item", 1, 40); !ok {
			return nil, nil, false
		}
	case "largar":
		if _, ok := textoMsg(m, "item", 1, 40); !ok {
			return nil, nil, false
		}
		if _, tem := m["quantidade"]; tem {
			if _, ok := inteiroMsg(m, "quantidade", 1, 5000); !ok {
				return nil, nil, false
			}
		}
	case "chat":
		if _, ok := textoMsg(m, "texto", 1, 200); !ok {
			return nil, nil, false
		}
		if _, tem := m["grupo"]; tem {
			if _, ok := m["grupo"].(bool); !ok {
				return nil, nil, false
			}
		}
	case "grupo":
		op, _ := m["op"].(string)
		switch op {
		case "convidar", "aceitar", "recusar", "sair", "expulsar":
		default:
			return nil, nil, false
		}
		if _, ok := textoMsgOpcional(m, "nome", 40); !ok {
			return nil, nil, false
		}
	case "personalizar":
		if _, tem := m["aparencia"]; tem {
			ap, ok := aparenciaValida(m["aparencia"])
			if !ok {
				return nil, nil, false
			}
			d.aparencia = ap
		}
		frase, ok := textoMsgOpcional(m, "frase", 80)
		if !ok {
			return nil, nil, false
		}
		d.frase = frase
	case "perfil":
		if _, ok := textoMsg(m, "nome", 1, 40); !ok {
			return nil, nil, false
		}
	case "contrato":
		op, _ := m["op"].(string)
		if op != "aceitar" && op != "desistir" {
			return nil, nil, false
		}
		if _, ok := inteiroLivre(m, "id"); !ok {
			return nil, nil, false
		}
	case "missao":
		if _, ok := textoMsg(m, "quadro", 1, 40); !ok {
			return nil, nil, false
		}
	case "anunciar", "encomendar":
		if _, ok := textoMsg(m, "item", 1, 40); !ok {
			return nil, nil, false
		}
		if _, ok := inteiroMsg(m, "quantidade", 1, 2000); !ok {
			return nil, nil, false
		}
		if _, ok := inteiroMsg(m, "preco", 1, 1_000_000); !ok {
			return nil, nil, false
		}
	case "fechar_oferta":
		if _, ok := inteiroLivre(m, "id"); !ok {
			return nil, nil, false
		}
		if _, ok := inteiroMsg(m, "quantidade", 1, 2000); !ok {
			return nil, nil, false
		}
	case "cancelar_oferta":
		if _, ok := inteiroLivre(m, "id"); !ok {
			return nil, nil, false
		}
	case "conquistas":
		if v, tem := m["vistas"]; tem {
			if _, ok := v.(bool); !ok {
				return nil, nil, false
			}
		}
		if v, tem := m["destaque"]; tem {
			arr, ok := v.([]any)
			if !ok || len(arr) > 3 {
				return nil, nil, false
			}
			dest := make([]string, len(arr))
			for i, raw := range arr {
				s, ok := raw.(string)
				if !ok || utf8.RuneCountInString(s) > 60 {
					return nil, nil, false
				}
				dest[i] = s
			}
			d.temDestaque = true
			d.destaque = dest
		}
		if v, tem := m["titulo"]; tem {
			if v == nil {
				d.temTitulo = true
				d.titulo = nil
			} else if s, ok := v.(string); ok && utf8.RuneCountInString(s) <= 60 {
				cp := s
				d.temTitulo = true
				d.titulo = &cp
			} else {
				return nil, nil, false
			}
		}
	case "eventos":
	case "covil":
		op, _ := m["op"].(string)
		if op != "entrar" && op != "time" && op != "comecar" && op != "sair" {
			return nil, nil, false
		}
		if op == "time" {
			if _, ok := inteiroDe(m["n"]); !ok {
				return nil, nil, false
			}
		}
	case "evento":
		op, _ := m["op"].(string)
		if op != "participar" && op != "sair" {
			return nil, nil, false
		}
		if _, ok := textoMsg(m, "id", 1, 40); !ok {
			return nil, nil, false
		}
	case "grimorio":
		op, _ := m["op"].(string)
		if op != "salvar" && op != "apagar" {
			return nil, nil, false
		}
		if _, ok := textoMsg(m, "nome", 1, 40); !ok {
			return nil, nil, false
		}
		if _, tem := m["plano"]; tem {
			pl, ok := parsePlanoJSON(m["plano"])
			if !ok {
				return nil, nil, false
			}
			d.plano = pl
		}
	default:
		return nil, nil, false
	}
	return m, d, true
}

// ===== conexão =============================================================

// handleWS atende /ws: só páginas servidas por este mesmo endereço (Origin == Host).
func (r *Rede) handleWS(w http.ResponseWriter, req *http.Request) {
	orig := r.srv.cookies.Origem(req, r.srv.urlPublica)
	if orig == "outra" || orig == "sem_https" {
		http.Error(w, "origem recusada", http.StatusForbidden)
		return
	}
	ws, err := upgrader.Upgrade(w, req, nil)
	if err != nil {
		return // o Upgrade já respondeu o erro
	}
	cookie := ""
	if orig == "propria" {
		cookie = r.lerCookie(req)
	}
	c := &conexao{ws: ws, cookie: cookie, visto: map[string]int{}, fichas: fichasMax, em: time.Now().UnixMilli()}
	c.vivo.Store(true)
	r.mu.Lock()
	lotado := len(r.conexoes) >= maxConexoes
	if !lotado {
		r.conexoes[c] = true
	}
	r.mu.Unlock()
	if lotado {
		_ = ws.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(1013, "cheio"), time.Now().Add(2*time.Second))
		ws.Close()
		return
	}
	ws.SetReadLimit(maxPayload)
	ws.SetPongHandler(func(string) error { c.vivo.Store(true); return nil })
	r.enviar(c, r.boasVindas)
	go r.ler(c)
}

func (c *conexao) fechar() {
	c.fecharOnce.Do(func() {
		c.fechado.Store(true)
		c.ws.Close()
	})
}

// ler é o laço de leitura de uma conexão.
func (r *Rede) ler(c *conexao) {
	defer func() {
		c.fechar()
		r.mu.Lock()
		delete(r.conexoes, c)
		r.mu.Unlock()
		r.mundo.Travar()
		r.sair(c)
		r.mundo.Destravar()
	}()
	for {
		_, dado, err := c.ws.ReadMessage()
		if err != nil {
			return
		}
		agora := time.Now().UnixMilli()
		c.fichas = math.Min(fichasMax, c.fichas+float64(agora-c.em)*fichasPorMs)
		c.em = agora
		if c.fichas < 1 {
			continue
		}
		c.fichas--
		m, d, ok := interpretar(dado)
		if !ok {
			r.enviar(c, `{"t":"erro","texto":"Pedido inválido."}`)
			continue
		}
		if m["t"] == "ir" || m["t"] == "rota" || m["t"] == "conquistas" || m["t"] == "eventos" {
			c.fichas -= 2 // procurar caminho, planejar e consultar conquistas/eventos custam mais
		}
		func() {
			defer func() {
				if rec := recover(); rec != nil {
					fmt.Printf("Erro ao tratar mensagem %v: %v\n", m["t"], rec)
					r.enviar(c, `{"t":"erro","texto":"Algo deu errado no servidor."}`)
				}
			}()
			r.mundo.Travar()
			defer r.mundo.Destravar()
			r.tratar(c, m, d)
		}()
	}
}

// ===== envio =================================================================

func falaJSON(f jogo.Fala) string {
	b, _ := json.Marshal(map[string]any{
		"t": "chat", "em": f.T, "de": f.De, "id": f.ID, "agente": f.Agente,
		"grupo": f.Grupo != nil, "texto": f.Texto,
	})
	return string(b)
}

// enviar manda um texto já serializado; objetos JSON são montados por quem chama.
func (r *Rede) enviar(c *conexao, dado string) {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	if c.fechado.Load() {
		return
	}
	_ = c.ws.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if err := c.ws.WriteMessage(websocket.TextMessage, []byte(dado)); err != nil {
		c.fechar()
	}
}

// ===== boas-vindas (mensagem "mundo") ========================================

func boasVindasJSON(m *jogo.Mundo, versao string) []byte {
	lugares := make([]map[string]any, 0, len(jogo.LUGARES))
	for _, l := range jogo.LUGARES {
		lm := map[string]any{
			"id": l.ID, "nome": l.Nome, "x": l.X, "y": l.Y, "raio": l.Raio, "nivel": l.Nivel,
		}
		if l.Vilarejo {
			lm["vilarejo"] = true
		}
		lugares = append(lugares, lm)
	}
	vilarejos := map[string]any{}
	for _, v := range jogo.VILAREJOS {
		vilarejos[v.ID] = map[string]any{"quem": v.Quem, "saudacao": v.Saudacao, "pedidos": v.Pedidos}
	}
	chavesH := make([]string, 0, len(jogo.Historias))
	for k := range jogo.Historias {
		chavesH = append(chavesH, k)
	}
	sort.Strings(chavesH)
	historias := map[string]any{}
	for _, k := range chavesH {
		h := jogo.Historias[k]
		missoes := make([]map[string]any, 0, len(h.Missoes))
		for _, mi := range h.Missoes {
			premio := jogo.PremioDaMissao(mi)
			b, _ := json.Marshal(mi)
			var mm map[string]any
			_ = json.Unmarshal(b, &mm)
			mm["premio"] = map[string]any{"ouro": premio.Ouro, "xp": premio.XP}
			mm["minutos"] = jogo.MinutosDaMissao(mi)
			missoes = append(missoes, mm)
		}
		historias[k] = map[string]any{"nome": h.Nome, "quem": h.Quem, "missoes": missoes}
	}
	limites := map[string]int{}
	for _, k := range jogo.OrdemItens() {
		limites[k] = jogo.LimiteDeCompra(k)
	}
	niveis := make([]int, 0, jogo.NIVEL_MAXIMO+1)
	for n := 0; n <= jogo.NIVEL_MAXIMO; n++ {
		niveis = append(niveis, jogo.XpDoNivel(n+1))
	}
	payload := map[string]any{
		"t": "mundo", "versao": versao, "conquistas": m.Feitos != nil && m.Feitos.Mostra(), "lado": m.Mapa.Lado, "chao": base64.StdEncoding.EncodeToString(m.Mapa.Chao),
		"casas": m.Mapa.Casas, "estruturas": m.Mapa.Estruturas, "lugares": lugares, "cenario": m.Mapa.Cenario,
		"vilarejos": vilarejos, "trato": jogo.Trato,
		"historias": historias, "desafios": m.Desafios.CatalogoDesafios(), "confianca": jogo.CONFIANCA, "alcanceConversa": jogo.AlcanceConversa,
		"tamanhos": jogo.TAMANHOS, "maxAceitos": jogo.CONTRATOS_ACEITOS,
		"itens": jogo.ITENS, "recursos": jogo.RECURSOS, "criaturas": jogo.CRIATURAS,
		"receitas": jogo.RECEITAS, "pericias": jogo.PERICIAS,
		"mochila": map[string]any{"base": jogo.ESPACOS_MOCHILA, "alforje": jogo.ESPACOS_POR_ALFORJE, "precos": jogo.PRECO_ALFORJES},
		"patentes": jogo.PATENTES, "modos": jogo.MODOS, "limites": limites, "niveis": niveis,
	}
	if m.Eventos != nil {
		payload["eventos"] = map[string]any{
			"modelos":   jogo.CatalogoEventos(),
			"criaturas": jogo.CRIATURAS_EVENTO,
			"faixas":    jogo.FAIXAS,
			"modos":     jogo.MODOS_ECO,
		}
	}
	if m.Masmorra != nil {
		payload["covil"] = map[string]any{"criaturas": jogo.CRIATURAS_COVIL, "chefe": jogo.ESCORA, "sala": m.Masmorra.Sala, "entrada": m.Masmorra.Entrada, "nivel": jogo.COVIL_NIVEL}
	}
	b, _ := json.Marshal(payload)
	return b
}

// ===== tratamento =============================================================

// tratar despacha a mensagem validada. Deve ser chamada com m.mu tomado.
func (r *Rede) tratar(c *conexao, m map[string]any, d *dadosMsg) {
	w := r.mundo
	t, _ := m["t"].(string)
	if t == "assistir" {
		r.sair(c)
		c.assiste = true
		c.visto = map[string]int{}
		c.eventos = 0
		return
	}
	if t == "entrar" {
		token, _ := m["token"].(string)
		if token == "" {
			token = c.cookie
		}
		var conta int64
		var okSessao bool
		if token != "" {
			conta, okSessao = r.banco.ContaDaSessao(token)
		}
		var p *jogo.Jogador
		if okSessao {
			p = w.Entrar(conta)
			if p == nil {
				r.enviar(c, `{"t":"erro","texto":"Não consegui abrir seu personagem. Ele continua guardado; avise quem cuida do servidor."}`)
				return
			}
		}
		if p == nil {
			r.enviar(c, `{"t":"sessao_invalida"}`)
			return
		}
		r.sair(c)
		c.p = p
		c.sessao = token
		c.assiste = false
		c.visto = map[string]int{}
		ausencia := w.Conectar(p)
		c.ouvinte = &jogo.Ouvinte{F: func(e jogo.Evento) {
			b, _ := json.Marshal(map[string]any{"t": "evento", "tipo": e.Tipo, "texto": e.Texto, "em": e.T})
			r.enviar(c, string(b))
		}}
		p.Ouvintes = append(p.Ouvintes, c.ouvinte)
		eventos := p.Eventos
		if len(eventos) > 30 {
			eventos = eventos[len(eventos)-30:]
		}
		ev := make([]map[string]any, 0, len(eventos))
		for _, e := range eventos {
			ev = append(ev, map[string]any{"tipo": e.Tipo, "texto": e.Texto, "em": e.T})
		}
		entrou, _ := json.Marshal(map[string]any{
			"t": "entrou", "id": p.ID, "nome": p.D.Nome, "ausencia": ausencia,
			"chave": r.banco.TemChave(p.D.ID), "eventos": ev,
		})
		r.enviar(c, string(entrou))
		c.grupo = ""
		c.andamento = ""
		c.eventos = 0
		c.covil = ""
		ini := len(w.Falas) - 20
		if ini < 0 {
			ini = 0
		}
		falas := append(append([]jogo.Fala{}, w.Falas[ini:]...), w.Grupos.FalasDe(p)...)
		sort.SliceStable(falas, func(i, j int) bool { return falas[i].T < falas[j].T })
		for _, f := range falas {
			r.enviar(c, falaJSON(f))
		}
		r.enviar(c, r.eu(p))
		return
	}
	p := c.p
	if p == nil {
		return
	}
	erro := func(res jogo.Resultado) bool {
		if !res.Ok {
			b, _ := json.Marshal(map[string]any{"t": "erro", "texto": res.Erro})
			r.enviar(c, string(b))
		}
		return res.Ok
	}
	feito := func(texto string) {
		w.Evento(p, "mercado", texto)
		r.mercado(c, p)
	}
	num := func(k string) int { n, _ := inteiroDe(m[k]); return n }
	str := func(k string) string { s, _ := textoDe(m, k); return s }
	idLivre := func(k string) int64 { n, _ := inteiroLivre(m, k); return n }
	switch t {
	case "dir":
		w.Mover(p, num("x"), num("y"))
	case "ir":
		w.IrPara(p, num("x"), num("y"))
	case "alvo":
		w.Mirar(p, str("id"))
	case "plano":
		breve, _ := boolMsg(m, "breve")
		res := w.IniciarPlano(p, *d.plano, "humano", breve)
		if erro(res) {
			for _, a := range res.Avisos {
				b, _ := json.Marshal(map[string]any{"t": "erro", "texto": a})
				r.enviar(c, string(b))
			}
		}
	case "dispensar_passos":
		p.D.Primeiros = nil
		p.Sujo = true
	case "assumir":
		w.Tomar(p)
	case "parar":
		if w.Controle(p) == "a" {
			w.Tomar(p)
		} else {
			w.Parar(p)
		}
	case "devolver":
		w.Retomar(p)
	case "agente":
		sim, _ := boolMsg(m, "sim")
		w.PermitirAgente(p, sim)
	case "instintos":
		p.D.Instintos = *d.instintos
		p.Sujo = true
	case "equipar":
		erro(w.Equipar(p, str("item")))
	case "comer":
		erro(w.Comer(p, str("item")))
	case "largar":
		var qtd *int
		if _, tem := m["quantidade"]; tem {
			q := num("quantidade")
			qtd = &q
		}
		erro(w.LargarItem(p, str("item"), qtd))
	case "conquistas":
		f := w.Feitos
		if f == nil || !f.Mostra() {
			break
		}
		if vistas, _ := boolMsg(m, "vistas"); vistas {
			f.MarcarVistas(p)
		}
		if d.temDestaque || d.temTitulo {
			erro(f.Enfeitar(p, jogo.EnfeiteConquistas{
				TemDestaque: d.temDestaque,
				Destaque:    d.destaque,
				TemTitulo:   d.temTitulo,
				Titulo:      d.titulo,
			}))
		}
		b, _ := json.Marshal(f.Pessoal(p))
		var mm map[string]any
		_ = json.Unmarshal(b, &mm)
		mm["t"] = "conquistas"
		out, _ := json.Marshal(mm)
		r.enviar(c, string(out))
	case "eventos":
		if w.Eventos != nil {
			b, _ := json.Marshal(w.Eventos.Pessoal(p))
			var mm map[string]any
			_ = json.Unmarshal(b, &mm)
			mm["t"] = "eventos"
			out, _ := json.Marshal(mm)
			r.enviar(c, string(out))
		}
	case "covil":
		if w.Masmorra == nil {
			erro(jogo.Falha("As masmorras não estão abertas neste servidor."))
			break
		}
		if str("op") == "entrar" {
			erro(w.Masmorra.Entrar(p))
			break
		}
		cv := w.SalaDe(p)
		if cv == nil {
			erro(jogo.Falha("Você não está na sala."))
			break
		}
		switch str("op") {
		case "time":
			erro(cv.EscolherTime(p, num("n")))
		case "comecar":
			erro(cv.Comecar(p))
		case "sair":
			erro(cv.Sair(p))
		}
	case "evento":
		if w.Eventos == nil {
			erro(jogo.Falha("Os eventos estão desligados neste servidor."))
			break
		}
		var res jogo.Resultado
		if str("op") == "participar" {
			res = w.Eventos.Inscrever(p, str("id"))
		} else {
			res = w.Eventos.Sair(p, str("id"))
		}
		if erro(res) {
			if s, ok := res.Valor.(string); ok {
				w.Evento(p, "ocorrencia", s)
			}
		}
	case "chat":
		grupo, _ := boolMsg(m, "grupo")
		erro(w.Falar(p, str("texto"), false, grupo))
	case "grupo":
		g := w.Grupos
		op, _ := m["op"].(string)
		nome := str("nome")
		var res jogo.Resultado
		switch op {
		case "convidar":
			res = g.Convidar(p, nome)
		case "expulsar":
			res = g.Expulsar(p, nome)
		case "sair":
			res = g.Sair(p)
		case "aceitar":
			if nome != "" {
				res = g.Responder(p, true, nome)
			} else {
				res = g.Responder(p, true)
			}
		case "recusar":
			if nome != "" {
				res = g.Responder(p, false, nome)
			} else {
				res = g.Responder(p, false)
			}
		}
		if erro(res) && op == "convidar" {
			b, _ := json.Marshal(map[string]any{
				"t": "evento", "tipo": "grupo", "texto": fmt.Sprintf("Convite enviado a %s.", nome), "em": w.Agora,
			})
			r.enviar(c, string(b))
		}
	case "personalizar":
		w.Personalizar(p, jogo.Personalizacao{Aparencia: d.aparencia, Frase: d.frase})
	case "perfil":
		f := w.Perfil(str("nome"))
		if f != nil {
			mm := perfilMap(f)
			mm["t"] = "perfil"
			b, _ := json.Marshal(mm)
			r.enviar(c, string(b))
		} else {
			b, _ := json.Marshal(map[string]any{"t": "erro", "texto": "Ninguém com esse nome."})
			r.enviar(c, string(b))
		}
	case "mercado":
		r.mercado(c, p)
	case "contrato", "missao":
		var res jogo.Resultado
		if t == "missao" {
			res = w.Contratos.AceitarMissao(p, str("quadro"))
		} else if m["op"] == "aceitar" {
			res = w.Contratos.Aceitar(p, idLivre("id"))
		} else {
			res = w.Contratos.Desistir(p, idLivre("id"))
		}
		if erro(res) {
			if s, ok := res.Valor.(string); ok {
				w.Evento(p, "pedido", s)
			}
		}
	case "rota":
		j := jogo.Planejar(w, p)
		comTextos := func(rt jogo.Rota) map[string]any {
			b, _ := json.Marshal(rt)
			var mm map[string]any
			_ = json.Unmarshal(b, &mm)
			textos := make([]string, 0, len(rt.Passos))
			for _, s := range rt.Passos {
				textos = append(textos, jogo.DescreverPasso(s))
			}
			mm["textos"] = textos
			return mm
		}
		var rotaSeAceitar any
		if j.RotaSeAceitar != nil {
			rotaSeAceitar = comTextos(*j.RotaSeAceitar)
		}
		b, _ := json.Marshal(map[string]any{
			"t":             "rota",
			"objetivos":     j.Objetivos,
			"rota":          comTextos(j.Rota),
			"aceitar":       j.Aceitar,
			"rotaSeAceitar": rotaSeAceitar,
		})
		r.enviar(c, string(b))
	case "anunciar", "encomendar":
		item := str("item")
		if id, ok := jogo.Resolver(jogo.ITENS, item); ok {
			item = id
		}
		var res jogo.Resultado
		if t == "anunciar" {
			res = w.Mercado.Anunciar(p, item, num("quantidade"), num("preco"))
		} else {
			res = w.Mercado.Encomendar(p, item, num("quantidade"), num("preco"))
		}
		if erro(res) {
			if f, ok := res.Valor.(jogo.Fechado); ok {
				feito(f.Texto)
			}
		}
	case "fechar_oferta":
		res := w.Mercado.Fechar(p, idLivre("id"), num("quantidade"))
		if erro(res) {
			if s, ok := res.Valor.(string); ok {
				feito(s)
			}
		}
	case "cancelar_oferta":
		res := w.Mercado.Cancelar(p, idLivre("id"))
		if erro(res) {
			if s, ok := res.Valor.(string); ok {
				feito(s)
			}
		}
	case "grimorio":
		op, _ := m["op"].(string)
		nome := str("nome")
		if op == "apagar" {
			if _, tem := p.D.Grimorio[nome]; tem {
				delete(p.D.Grimorio, nome)
			}
			p.Sujo = true
			break
		}
		var res jogo.Resultado
		if d.plano != nil {
			planoPrep, erros, _ := jogo.PrepararPlano(*d.plano, func(jogo.Pericia) int { return 99 })
			if len(erros) > 0 {
				res = jogo.Falha(erros[0])
			} else {
				res = w.SalvarNoGrimorio(p, nome, &planoPrep)
			}
		} else {
			res = w.SalvarNoGrimorio(p, nome, nil)
		}
		erro(res)
	}
}

// perfilMap serializa o Perfil do jogo como mapa JSON.
func perfilMap(f *jogo.Perfil) map[string]any {
	b, _ := json.Marshal(f)
	var mm map[string]any
	_ = json.Unmarshal(b, &mm)
	return mm
}

// sair desconecta o jogador da conexão (mu já tomado).
func (r *Rede) sair(c *conexao) {
	if c.p == nil {
		return
	}
	if c.ouvinte != nil {
		ovs := c.p.Ouvintes
		for i, o := range ovs {
			if o == c.ouvinte {
				c.p.Ouvintes = append(ovs[:i], ovs[i+1:]...)
				break
			}
		}
		c.ouvinte = nil
	}
	r.mundo.Desconectar(c.p)
	c.p = nil
	c.sessao = ""
}

// mercado envia o estado do mercado para a conexão.
func (r *Rede) mercado(c *conexao, p *jogo.Jogador) {
	w := r.mundo
	precos := map[string]int64{}
	for _, k := range jogo.OrdemItens() {
		precos[k] = w.PrecoDeVenda(k)
	}
	ofertas, err := r.banco.Ofertas("", 0)
	if err != nil {
		ofertas = []jogo.Oferta{}
	}
	of := make([]map[string]any, 0, len(ofertas))
	for _, o := range ofertas {
		of = append(of, map[string]any{
			"id": o.ID, "lado": o.Lado, "item": o.Item, "q": o.Quantidade,
			"preco": o.Preco, "de": o.DonoNome, "minha": o.Dono == p.D.ID,
		})
	}
	minhas, err := r.banco.OfertasDe(p.D.ID)
	if err != nil {
		minhas = []jogo.Oferta{}
	}
	me := make([]map[string]any, 0, len(minhas))
	for _, o := range minhas {
		me = append(me, map[string]any{
			"id": o.ID, "lado": o.Lado, "item": o.Item, "q": o.Quantidade,
			"preco": o.Preco, "resta": o.Vence - w.Agora,
		})
	}
	b, _ := json.Marshal(map[string]any{
		"t": "mercado", "precos": precos, "resumo": w.Mercado.Resumo(),
		"perto": w.Mapa.NaVila(p.X, p.Y), "ofertas": of, "minhas": me,
	})
	r.enviar(c, string(b))
}

// eu monta a mensagem "eu" (estado privado do personagem).
func (r *Rede) eu(p *jogo.Jogador) string {
	w := r.mundo
	d := p.D
	e := d.Plano
	var progresso any
	if p.Progresso != nil {
		progresso = map[string]any{
			"dur": p.Progresso.Dur, "resta": p.Progresso.Fim - w.Agora, "item": p.Progresso.Item,
		}
	}
	var alvo any
	if p.Foco != nil {
		alvo = p.Foco.ID
	}
	contratos := make([]any, 0, len(d.Contratos))
	for _, k := range d.Contratos {
		feito := 0
		if k.Aceito {
			feito = w.Contratos.Feito(p, k)
		}
		cm := contratoMsg(k, feito, w.Contratos.Pronto(p, k))
		cm["minutos"] = jogo.MinutosPara(k.Tipo, k.Alvo, k.Quantidade-feito)
		contratos = append(contratos, cm)
	}
	quadros := map[string]any{}
	for _, id := range jogo.QUADROS {
		q := w.Contratos.Quadro(p, id)
		var etapa any
		if q.Etapa != nil {
			etapa = q.Etapa.N
		}
		feitoEtapa := 0
		var minutosEtapa *int
		if eEt, f, ok := w.Contratos.EtapaEmCurso(p, id); ok {
			feitoEtapa = f
			minutosEtapa = jogo.MinutosPara(eEt.Tipo, eEt.Alvo, eEt.Quantidade-f)
		}
		etapas := 0
		var antigo any // quem aceitou o capítulo antes dos desafios tem menos etapas e o prêmio de então
		if mi, ok := jogo.MissaoAtual(id, q); ok {
			etapas = len(mi.Etapas)
			if etapas < len(jogo.Historias[id].Missoes[q.Missao].Etapas) {
				pr := jogo.PremioDaMissao(mi)
				antigo = map[string]any{"ouro": pr.Ouro, "xp": pr.XP}
			}
		}
		quadros[id] = map[string]any{
			"etapas": etapas, "premio": antigo,
			"minutos": minutosEtapa, "confianca": q.Confianca, "missao": q.Missao, "etapa": etapa,
			"feito": feitoEtapa, "pronta": w.Contratos.MissaoPronta(p, id), "trava": w.Contratos.Trava(p, id),
		}
	}
	var plano any
	if e != nil {
		passos := make([]map[string]any, 0, len(e.Plano.Passos))
		for _, s := range e.Plano.Passos {
			pm := map[string]any{"texto": jogo.DescreverPasso(s)}
			if s.Acao == "coletar" || s.Acao == "cacar" || s.Acao == "fabricar" {
				if s.Quantidade != nil {
					pm["q"] = *s.Quantidade
				}
			} else {
				pm["q"] = 0
			}
			passos = append(passos, pm)
		}
		var depois any
		if d.Interrompido != nil {
			depois = d.Interrompido.Origem
		}
		pm := map[string]any{
			"breve": e.Breve, "depois": depois,
			"situacao": e.Situacao, "origem": e.Origem, "indice": e.Indice,
			"feito": e.Feito, "volta": e.Volta, "repetir": e.Plano.Repetir, "passos": passos,
		}
		if e.Plano.Nome != nil {
			pm["nome"] = *e.Plano.Nome
		}
		plano = pm
	}
	venda := map[string]int64{}
	for k, n := range d.Mochila {
		v, _ := w.Orcar(k, n)
		venda[k] = v
	}
	chao := make([]map[string]any, 0, len(d.Chao))
	for _, s := range d.Chao {
		chao = append(chao, map[string]any{
			"i": "s" + strconv.Itoa(s.ID), "item": s.Item, "n": s.N, "x": s.X, "y": s.Y, "resta": s.Ate - w.Agora,
		})
	}
	pensamento := ""
	if e != nil && e.Plano.Intencao != nil {
		pensamento = *e.Plano.Intencao
	}
	renoEm := w.Contratos.RenovaEm()
	var primeiros any
	if d.Primeiros != nil {
		primeiros = *d.Primeiros
	}
	mm := map[string]any{
		"t": "eu", "aparencia": d.Aparencia, "desgaste": mapaDesgaste(d),
		"conserto": w.CustoConserto(p), "veneno": p.Veneno != nil, "venda": venda,
		"espacos": w.Capacidade(p), "alforje": w.PrecoAlforje(p),
		"vida": int(math.Ceil(d.Vida)), "vidaMax": w.VidaMaxima(p), "ouro": d.Ouro,
		"xp": d.XP, "mochila": mapaInt(d.Mochila), "cofre": mapaInt(d.Cofre), "equipado": mapaSlot(d.Equipado),
		"ataque": int(math.Round(w.Ataque(p))), "defesa": int(math.Round(w.Defesa(p))),
		"instintos": d.Instintos, "grimorio": d.Grimorio,
		"agente":     d.AgentePermitido,
		"agenteVivo": p.AgenteEm > 0 && w.Agora-p.AgenteEm < 60_000,
		"assumido":   p.Assumido, "pensamento": pensamento, "caido": p.RenasceEm > 0,
		"fuga": p.Fuga, "chao": chao, "progresso": progresso, "alvo": alvo,
		"contratos": contratos, "renova": int(math.Ceil(float64(renoEm) / 60_000)),
		"quadros": quadros, "plano": plano, "dicas": jogo.Oportunidades(w, p, true), "primeiros": primeiros,
	}
	if f := jogo.DadosFolego(w, p); f != nil {
		mm["folego"] = f
	}
	b, _ := json.Marshal(mm)
	return string(b)
}

// mapaDesgaste garante objeto (o TS manda `d.desgaste ?? {}`).
func mapaDesgaste(d *jogo.DadosPersonagem) map[string]float64 {
	out := map[string]float64{}
	for k, v := range d.Desgaste {
		out[k] = v
	}
	return out
}

func mapaInt(m map[string]int) map[string]int {
	if m == nil {
		return map[string]int{}
	}
	return m
}

func mapaSlot(m map[jogo.Slot]string) map[string]string {
	out := map[string]string{}
	for k, v := range m {
		out[string(k)] = v
	}
	return out
}

func contratoMsg(c jogo.Contrato, feito int, pronto bool) map[string]any {
	b, _ := json.Marshal(c)
	var mm map[string]any
	_ = json.Unmarshal(b, &mm)
	mm["feito"] = feito
	mm["pronto"] = pronto
	return mm
}

// grupo monta a mensagem "grupo" para a conexão (comparada por string a cada 8 quadros).
func (r *Rede) grupo(p *jogo.Jogador) string {
	w := r.mundo
	g := w.Grupos.De(p)
	convites := []string{}
	for _, c := range w.Grupos.ConvitesPara(p) {
		convites = append(convites, c.Nome)
	}
	var lider any
	if g != nil {
		lider = "j" + strconv.FormatInt(g.Lider, 10)
	}
	membros := []map[string]any{}
	if g != nil {
		for _, mb := range g.Membros {
			mm := map[string]any{"i": "j" + strconv.FormatInt(mb.ID, 10), "nome": mb.Nome}
			if j := w.Jogadores[mb.ID]; j != nil {
				mm["v"] = int(math.Ceil(j.D.Vida))
				mm["m"] = w.VidaMaxima(j)
				mm["l"] = w.Nivel(j, jogo.PericiaCombate)
				mm["c"] = w.Controle(j)
				mm["x"] = j.X
				mm["y"] = j.Y
			}
			membros = append(membros, mm)
		}
	}
	b, _ := json.Marshal(map[string]any{"t": "grupo", "convites": convites, "lider": lider, "membros": membros})
	return string(b)
}

// moverCamera acompanha alguém em ação e troca de tempos em tempos.
func (r *Rede) moverCamera() {
	w := r.mundo
	k := &r.camera
	if alvo := w.Entidades[k.id]; alvo == nil || w.Agora > k.ate {
		ativos := make([]*jogo.Jogador, 0, len(w.Jogadores))
		for _, p := range w.Jogadores {
			if p.D.Plano != nil || p.Conexoes > 0 {
				ativos = append(ativos, p)
			}
		}
		if len(ativos) > 0 {
			novo := ativos[rand.Intn(len(ativos))]
			k.id = novo.ID
		} else {
			k.id = ""
		}
		k.ate = w.Agora + janelaGrupo
	}
	if e := w.Entidades[k.id]; e != nil {
		c2 := e.GetCorpo()
		k.x, k.y, k.sala = c2.X, c2.Y, c2.Sala
	} else {
		k.x, k.y, k.sala = 80, 80, 0
	}
}

// transmitir envia um quadro de rede por tick. Chamar com m.mu tomado.
func (r *Rede) transmitir() {
	w := r.mundo
	efeitos := w.Efeitos
	w.Efeitos = []jogo.Efeito{}
	r.quadros++
	r.moverCamera()
	r.mu.Lock()
	defer r.mu.Unlock()
	for c := range r.conexoes {
		p := c.p
		if p == nil && !c.assiste {
			continue
		}
		x, y, sala := r.camera.x, r.camera.y, r.camera.sala
		if p != nil {
			x, y, sala = p.X, p.Y, p.Sala
		}
		novos := []string{}
		perto := map[string]bool{}
		for _, e := range w.Vizinhos(x, y) {
			if cr, ok := e.(*jogo.CriaturaViva); ok && cr.RenasceEm > 0 {
				continue // criaturas abatidas somem
			}
			c2 := e.GetCorpo()
			if c2.Sala != sala {
				continue // cada grupo só vê a própria sala
			}
			perto[c2.ID] = true
			if c.visto[c2.ID] != c2.Versao {
				c.visto[c2.ID] = c2.Versao
				novos = append(novos, w.Publico(e))
			}
		}
		foram := []string{}
		for id := range c.visto {
			if !perto[id] {
				foram = append(foram, id)
				delete(c.visto, id)
			}
		}
		sort.Strings(foram)
		fx := []map[string]any{}
		for _, f := range efeitos {
			if f.Sala == sala && absDiff(f.X, x) <= 25 && absDiff(f.Y, y) <= 17 {
				fm := map[string]any{"x": f.X, "y": f.Y}
				for k, v := range f.F {
					fm[k] = v
				}
				fx = append(fx, fm)
			}
		}
		if len(novos) > 0 || len(foram) > 0 || len(fx) > 0 || p == nil {
			fb, _ := json.Marshal(foram)
			xb, _ := json.Marshal(fx)
			quadro := `{"t":"q","e":[` + strings.Join(novos, ",") + `],"s":` + string(fb) + `,"f":` + string(xb)
			if p == nil {
				quadro += fmt.Sprintf(`,"cam":[%d,%d]`, x, y)
			}
			quadro += "}"
			r.enviar(c, quadro)
		}
		if p != nil && p.Sujo {
			r.enviar(c, r.eu(p))
		}
		if p != nil {
			r.andamento(c, p)
		}
		if p != nil && r.quadros%grupoCada == 0 {
			j := r.grupo(p)
			if j != c.grupo {
				c.grupo = j
				r.enviar(c, j)
			}
		}
	}
	r.ocorrencias()
	r.chefes()
	r.covil()
	for _, p := range w.Jogadores {
		p.Sujo = false
	}
}

func (r *Rede) ocorrencias() {
	e := r.mundo.Eventos
	if e == nil || r.quadros < r.eventosEm {
		return
	}
	var lista string
	for c := range r.conexoes {
		if c.eventos == e.Versao || (c.p == nil && !c.assiste) {
			continue
		}
		c.eventos = e.Versao
		if lista == "" {
			b, _ := json.Marshal(e.Vista())
			lista = string(b)
		}
		seus := []string{}
		if c.p != nil {
			seus = e.Marcados(c.p.D.ID)
		}
		sb, _ := json.Marshal(seus)
		r.enviar(c, fmt.Sprintf(`{"t":"ocorrencias","agora":%d,"lista":%s,"seus":%s}`, r.mundo.Agora, lista, sb))
	}
	if lista != "" {
		r.eventosEm = r.quadros + 20
	}
}

// chefes conta a quem joga, uma vez por segundo e só se mudou, como estão os chefes do mundo.
func (r *Rede) chefes() {
	if r.quadros%20 != 0 {
		return
	}
	b, _ := json.Marshal(r.mundo.VistaChefes())
	lista := string(b)
	for c := range r.conexoes {
		if c.p == nil || c.chefes == lista {
			continue
		}
		c.chefes = lista
		r.enviar(c, fmt.Sprintf(`{"t":"chefes","agora":%d,"lista":%s}`, r.mundo.Agora, lista))
	}
}

// covil manda a sala da masmorra, ou a entrada, a quem ainda não viu como está.
func (r *Rede) covil() {
	mm := r.mundo.Masmorra
	if mm == nil {
		return
	}
	for c := range r.conexoes {
		if c.p == nil {
			continue
		}
		k := mm.Chave(c.p)
		if c.covil == k {
			continue
		}
		c.covil = k
		b, _ := json.Marshal(mm.Vista(c.p))
		r.enviar(c, string(b))
	}
}

func (r *Rede) andamento(c *conexao, p *jogo.Jogador) {
	e := p.D.Plano
	chave := "nada"
	if e != nil {
		chave = fmt.Sprintf("%d,%d,%d,%s", e.Inicio, e.Indice, e.Volta, e.Situacao)
	}
	if chave == c.andamento && (e == nil || r.quadros%andamentoCada != 0) {
		return
	}
	c.andamento = chave
	g := jogo.CalcularProgresso(r.mundo, p)
	var payload any
	if g != nil {
		b, _ := json.Marshal(g)
		var mm map[string]any
		_ = json.Unmarshal(b, &mm)
		if g.Passo != nil {
			mm["falta_passo"] = jogo.DizerPrevisao(g.Passo.Previsao)
		} else {
			mm["falta_passo"] = nil
		}
		mm["falta_volta"] = jogo.DizerPrevisao(g.PrevisaoVolta)
		mm["falta_plano"] = jogo.DizerPrevisao(g.PrevisaoPlano)
		payload = mm
	}
	b, _ := json.Marshal(map[string]any{"t": "progresso", "p": payload})
	r.enviar(c, string(b))
}

func absDiff(a, b int) int {
	if a > b {
		return a - b
	}
	return b - a
}
