// WebSocket dos navegadores: VEP-v2 binário (subprotocolo "vale-v2") + fallback legado JSON ("vale-v1").
//
// Concorrência e hierarquia estrita de travas (nunca inverter):
//  1. m.mu      (estado do jogo: Tick, CapturarQuadro, tratar, sair, expulsar)
//  2. r.mu      (mapa r.conexoes: apenas adicionar/remover/copiar fatia)
//  3. c.stMu    (estado de protocolo de uma única conexão)
//  4. c.envio.mu (fila FIFO G2 folha — nunca adquire outra trava)
//
// Pipeline de tick em 2 fases:
//
//	Fase 1 (sob m.mu): Tick + CapturarQuadro(snap) captura snapshot imutável + frios sujos.
//	Fase 2 (fora de m.mu): TransmitirQuadro(snap) faz AOI + encoding VEP-v2 em paralelo (2 workers
//	       quando online >= 16) e enfileira nos escritores assíncronos G2 sem travar o mundo.
package transporte

import (
	"bytes"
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
	"github.com/bascowave/vale-dos-ecos/internal/protocolo"
	"github.com/gorilla/websocket"
)

const (
	maxConexoes         = 1000
	maxConexoesPorIP    = 50
	maxConexoesPorConta = 5
	codigoMuitasAbas    = 4029 // fechamento próprio (4000-4999): o cliente espera ~60 s antes de reconectar
	limiteWSHandshake   = 300  // aberturas de /ws por IP a cada 10 min; folga para 50 pessoas na mesma rede reconectarem
	maxFalhasEntrarWS   = 5
	wsPrazoInicio       = 15 * time.Second
	maxPayload          = 16 * 1024
	pingCada            = 30 * time.Second
	fichasMax           = 60.0
	fichasPorMs         = 0.03
	grupoCada           = 8                 // quadros entre atualizações de vitais/grupo
	andamentoCada       = 40                // quadros entre atualizações de andamento (2 s)
	andamentoFullCada   = andamentoCada * 8 // quadros entre refresh completo de ganho no andamento (16 s)
	sessaoCada          = 60                // quadros entre envios da sessão de jogo, se ela mudou (3 s)
	jornadaCada         = 40                // quadros entre contas do próximo objetivo, se algo mudou (2 s)
	janelaGrupo         = 20_000
	vpMinX              = 11
	vpMaxX              = 22
	vpPadraoX           = 16
	vpMinY              = 11
	vpMaxY              = 17
	vpPadraoY           = 12
	resyncCooldownMs    = 1000
	limiteMultidao      = 20
	capFxEstranhos      = 8
	maxPendFX           = 256
	maxPendChats        = 64
	chatGlobalMax       = 3.0   // rajada curta permitida sem atrapalhar conversa normal/testes
	chatGlobalPorMs     = 0.001 // 1 msg / 1000 ms no chat global (grupo não tem limite)
	minConnsParalelo    = 16
)

type chatItem struct {
	Em     int64  `json:"em"`
	De     string `json:"de"`
	ID     int64  `json:"id"`
	Agente bool   `json:"agente"`
	Grupo  bool   `json:"grupo"`
	Texto  string `json:"texto"`
}

var upgrader = websocket.Upgrader{
	// A verificação de origem é feita em handleWS antes do Upgrade.
	CheckOrigin:       func(r *http.Request) bool { return true },
	Subprotocols:      []string{protocolo.SubprotocoloV2, protocolo.SubprotocoloV1},
	EnableCompression: false,
}

// entVista guarda o último estado público enviado ao cliente para uma entidade visível em VEP-v2.
type entVista struct {
	versao       int
	classe       uint8
	x, y         uint8
	vida         uint32
	vidaMax      uint32
	nivelCombate uint8
	acao         uint8
	controle     uint8
	cargas       uint8
	lookVer      uint16
}

type baldeChatGlobal struct {
	fichas float64
	em     int64
}

// conexao é um cliente WebSocket (jogador, espectador ou ainda sem entrar).
type conexao struct {
	ws      *websocket.Conn
	envio   *filaEnvio
	cookie  string
	ip      string
	vivo    atomic.Bool
	protoV2 atomic.Bool
	contaID atomic.Int64 // 0 se não entrou; mantido em sincronia com p

	// Taxa de entrada (tocados apenas pela goroutine r.ler desta conexão).
	fichas       float64
	em           int64
	falhasEntrar int
	autenticado  bool

	// Estado de jogo (tocados apenas sob m.mu).
	p       *jogo.Jogador
	ouvinte *jogo.Ouvinte

	// Estado de protocolo e sessão (protegido por stMu, Nível 3).
	stMu                  sync.Mutex
	sessao                string
	sessaoHash            string
	assiste               bool
	helloFeito            bool
	epoch                 uint16
	seq                   uint16
	teveKeyframe          bool
	precisaKeyframe       bool
	precisaEuColdFull     bool
	hidden                bool
	rx, ry                int
	seenLook              map[uint32]uint16
	entVistas             map[uint32]entVista
	salaVista             uint32
	ultimoFlushTick       uint64
	ultimoResyncMs        int64
	ultimoVisKeyframeMs   int64
	euInitEnviado         bool
	ultimoProgressoTick   uint64
	ultimoGrupoChave      string // chaveGrupo do último retrato enviado; vazia pede outro
	ultimoGrupoVitals     []protocolo.GrupoMembroVital
	ultimoGrupoVitalsTick uint64
	camX, camY            int

	// Acumuladores entre ticks sem flush (garantem zero perda de eventos/deltas em 10/5/1 Hz).
	pendFX         []jogo.EfeitoSnap
	pendChats      []chatItem
	pendUrgent     bool
	pendEuHotMask  uint32
	pendEu         jogo.JogadorSnap
	ultimaVidaEu   int
	ultimoConserto int64
	ultimoVenda    map[string]int64
	euXPPrev       map[jogo.Pericia]int
	euInvPrev      map[string]int
	euDesgPrev     map[string]uint16

	// Estado legado vale-v1 e versionamento de mensagens frias.
	visto     map[string]int // id da entidade -> última versão enviada (vale-v1)
	grupo     string         // último JSON de grupo enviado (vale-v1)
	andamento string         // última chave estrutural do plano enviada
	eventos   int            // última versão de ocorrências enviada
	covil     string         // chave da última vista da masmorra enviada
	sessaoVer uint64         // última versão da sessão de jogo enviada; 0 pede outra
	sessaoTem uint64         // quadro desse envio
	jornada   uint64         // última versão do próximo objetivo enviada
	chefes    string         // último retrato dos chefes do mundo enviado
}

// workerScratch guarda buffers reutilizados por uma goroutine da Fase 2 (zero data race).
type workerScratch struct {
	vizBuf      []int32
	perto       map[uint32]struct{}
	pertoV1     map[string]struct{}
	removes     []uint32
	metas       []protocolo.PlayerMeta
	spawns      []protocolo.Spawn
	deltas      []protocolo.Delta
	fxs         []protocolo.FX
	grupoVitals []protocolo.GrupoMembroVital
	xpDeltas    []protocolo.XPDelta
	invDeltas   []protocolo.InvDelta
	desgDeltas  []protocolo.DesgasteDelta
	chaoItems   []protocolo.ChaoItem
	novosV1     []string
	foramV1     []string
	fxV1        []map[string]any
}

func novoWorkerScratch() workerScratch {
	return workerScratch{
		vizBuf:      make([]int32, 0, 128),
		perto:       make(map[uint32]struct{}, 128),
		pertoV1:     make(map[string]struct{}, 128),
		removes:     make([]uint32, 0, 32),
		metas:       make([]protocolo.PlayerMeta, 0, 16),
		spawns:      make([]protocolo.Spawn, 0, 32),
		deltas:      make([]protocolo.Delta, 0, 64),
		fxs:         make([]protocolo.FX, 0, 32),
		grupoVitals: make([]protocolo.GrupoMembroVital, 0, 5),
		xpDeltas:    make([]protocolo.XPDelta, 0, 6),
		invDeltas:   make([]protocolo.InvDelta, 0, 16),
		desgDeltas:  make([]protocolo.DesgasteDelta, 0, 8),
		chaoItems:   make([]protocolo.ChaoItem, 0, 8),
		novosV1:     make([]string, 0, 32),
		foramV1:     make([]string, 0, 32),
		fxV1:        make([]map[string]any, 0, 32),
	}
}

// quadroRede é um slot do double-buffer da Fase 1 -> Fase 2.
type quadroRede struct {
	tickSeq         uint64
	quadro          jogo.QuadroSnap
	euV1            map[int64][]byte
	euColdV2        map[int64][]byte
	grupoV1         map[int64]string
	grupoChave      map[int64]string
	grupoColdV2     map[int64][]byte
	progChave       map[int64]string
	progFullV1      map[int64][]byte
	progFullV2      map[int64][]byte
	progTickV2      map[int64]*protocolo.ProgressoTick
	eventosPronto   bool
	eventosVer      int
	eventosLista    string
	eventosMarcados map[int64][]string
	chefesLista     string
	chefesV1        []byte
	chefesV2        []byte
	covilChave      map[int64]string
	covilV1         map[int64][]byte
	covilV2         map[int64][]byte
	frias           map[int64]*friasConta
}

// friasConta são a sessão de jogo e o próximo objetivo prontos para as conexões de uma conta.
type friasConta struct {
	sessaoVer, jornadaVer uint64
	sessaoV1, sessaoV2    []byte
	jornadaV1, jornadaV2  []byte
}

// jornadaPronta guarda o último objetivo montado de uma conta conectada, para não refazê-lo sem necessidade.
type jornadaPronta struct {
	de  uint64 // VersaoJornada em que foi montado
	ver uint64 // sobe só quando o conteúdo muda
	em  uint64
	raw []byte
}

func (q *quadroRede) preparar() {
	if q.euV1 == nil {
		q.euV1 = map[int64][]byte{}
		q.euColdV2 = map[int64][]byte{}
		q.grupoV1 = map[int64]string{}
		q.grupoChave = map[int64]string{}
		q.grupoColdV2 = map[int64][]byte{}
		q.progChave = map[int64]string{}
		q.progFullV1 = map[int64][]byte{}
		q.progFullV2 = map[int64][]byte{}
		q.progTickV2 = map[int64]*protocolo.ProgressoTick{}
		q.eventosMarcados = map[int64][]string{}
		q.covilV1 = map[int64][]byte{}
		q.covilV2 = map[int64][]byte{}
		q.covilChave = map[int64]string{}
		q.frias = map[int64]*friasConta{}
	} else {
		clear(q.euV1)
		clear(q.euColdV2)
		clear(q.grupoV1)
		clear(q.grupoChave)
		clear(q.grupoColdV2)
		clear(q.progChave)
		clear(q.progFullV1)
		clear(q.progFullV2)
		clear(q.progTickV2)
		clear(q.eventosMarcados)
		clear(q.covilV1)
		clear(q.covilV2)
		clear(q.covilChave)
		clear(q.frias)
	}
	q.eventosPronto = false
	q.eventosVer = 0
	q.eventosLista = ""
	q.chefesLista = ""
	q.chefesV1 = nil
	q.chefesV2 = nil
}

// Rede é o conjunto de conexões WebSocket e o pipeline de serialização em 2 fases.
type Rede struct {
	srv             *Servidor
	mundo           *jogo.Mundo
	banco           *jogo.Banco
	versao          string
	catalogo        *protocolo.Catalogo
	lerCookie       func(*http.Request) string
	conexoes        map[*conexao]bool
	connsPorIP      map[string]int
	chatGlobal      map[int64]*baldeChatGlobal // protegido por m.mu
	mu              sync.Mutex                 // Nível 2: protege apenas conexoes e connsPorIP
	boasVindasBytes []byte
	boasVindas      string
	quadros         uint64
	eventosEm       uint64
	cacheEventosVer int
	cacheEventosStr string
	jornadas        map[int64]*jornadaPronta // só sob m.mu
	jornadaVer      uint64

	// Double-buffer de snapshots + scratches dos 2 workers (acessados pelo laço único do tick).
	slotMu    sync.Mutex
	slotIdx   int
	slots     [2]quadroRede
	scratches [2]workerScratch
	connsBuf  []*conexao

	camera struct {
		x, y int
		id   string
		ate  int64
	}
}

func construirCatalogo(m *jogo.Mundo) *protocolo.Catalogo {
	itens := make([]string, 0, len(jogo.ITENS))
	for k := range jogo.ITENS {
		itens = append(itens, k)
	}
	criaturas := make([]string, 0, len(jogo.CRIATURAS)+len(jogo.CRIATURAS_EVENTO)+len(jogo.CRIATURAS_COVIL)+len(jogo.CRIATURAS_DESAFIO))
	for k := range jogo.CRIATURAS {
		criaturas = append(criaturas, k)
	}
	for k := range jogo.CRIATURAS_DESAFIO {
		criaturas = append(criaturas, k)
	}
	if m.Eventos != nil {
		for k := range jogo.CRIATURAS_EVENTO {
			criaturas = append(criaturas, k)
		}
	}
	if m.Masmorra != nil {
		for k := range jogo.CRIATURAS_COVIL {
			criaturas = append(criaturas, k)
		}
	}
	recursos := make([]string, 0, len(jogo.RECURSOS))
	for k := range jogo.RECURSOS {
		recursos = append(recursos, k)
	}
	return protocolo.NovoCatalogo(itens, criaturas, recursos, jogo.PERICIAS)
}

// NewRede monta a rede, pré-calcula o catálogo VEP-v2 e registra callbacks do mundo.
func NewRede(s *Servidor, m *jogo.Mundo, banco *jogo.Banco, versao string, lerCookie func(*http.Request) string) *Rede {
	if lerCookie == nil {
		lerCookie = func(*http.Request) string { return "" }
	}
	bv := boasVindasJSON(m, versao)
	r := &Rede{
		srv:             s,
		mundo:           m,
		banco:           banco,
		versao:          versao,
		catalogo:        construirCatalogo(m),
		lerCookie:       lerCookie,
		conexoes:        map[*conexao]bool{},
		jornadas:        map[int64]*jornadaPronta{},
		connsPorIP:      map[string]int{},
		chatGlobal:      map[int64]*baldeChatGlobal{},
		boasVindasBytes: bv,
		boasVindas:      string(bv),
		scratches:       [2]workerScratch{novoWorkerScratch(), novoWorkerScratch()},
		connsBuf:        make([]*conexao, 0, 64),
	}
	r.camera.x, r.camera.y = 80, 80

	m.AoFalar = append(m.AoFalar, func(f jogo.Fala) {
		var rawV1 []byte
		item := chatItem{
			Em: f.T, De: f.De, ID: f.ID, Agente: f.Agente, Grupo: f.Grupo != nil, Texto: f.Texto,
		}
		alvos := r.snapshotConexoes()
		for _, c := range alvos {
			if c.envio.Fechado() {
				continue
			}
			if f.Grupo != nil && (c.p == nil || func() bool {
				g := m.Grupos.De(c.p)
				return g == nil || g.ID != *f.Grupo
			}()) {
				continue
			}
			if c.protoV2.Load() {
				c.stMu.Lock()
				if len(c.pendChats) >= maxPendChats {
					copy(c.pendChats, c.pendChats[1:])
					c.pendChats[len(c.pendChats)-1] = item
				} else {
					c.pendChats = append(c.pendChats, item)
				}
				c.stMu.Unlock()
				continue
			}
			if rawV1 == nil {
				rawV1 = falaJSONBytes(f)
			}
			c.envio.EnviarTextoBytes(rawV1)
		}
	})
	if m.Eventos != nil {
		m.Eventos.AddAoTerminar(func(conta int64, res jogo.ResultadoEvento) {
			premio := ""
			if res.Premio != nil {
				premio = jogo.DescreverPremio(*res.Premio)
			}
			raw, _ := json.Marshal(map[string]any{
				"t": "resultado", "id": res.ID, "modelo": res.Modelo, "nome": res.Nome,
				"estado": res.Estado, "elegivel": res.Elegivel, "contribuicao": int(math.Round(res.Parte * 100)),
				"pontos": res.Pontos, "modo": jogo.MODOS_ECO[res.Modo], "mortes": res.Mortes,
				"motivo": res.Motivo, "premio": premio,
			})
			cold := codificarCold(raw)
			alvos := r.snapshotConexoes()
			for _, c := range alvos {
				if c.contaID.Load() == conta {
					r.enviarFrioPreCodificado(c, raw, cold)
				}
			}
		})
	}
	// Sonda de vida (30 s): valida sessão fora de m.mu via ContaDaSessaoRapida e envia Ping via G2.
	go func() {
		t := time.NewTicker(pingCada)
		defer t.Stop()
		for {
			select {
			case <-s.parar:
				return
			case <-t.C:
			}
			alvos := r.snapshotConexoes()
			for _, c := range alvos {
				if c.envio.Fechado() {
					continue
				}
				if !c.vivo.Load() {
					c.fechar()
					continue
				}
				c.vivo.Store(false)
				c.envio.EnviarPing()
				if c.contaID.Load() == 0 {
					continue
				}
				c.stMu.Lock()
				tok := c.sessao
				c.stMu.Unlock()
				if tok == "" {
					continue
				}
				if _, ok := r.banco.ContaDaSessaoRapida(tok); !ok {
					r.mundo.Travar()
					c.stMu.Lock()
					mesma := c.p != nil && c.sessao == tok
					c.stMu.Unlock()
					if mesma {
						r.expulsar(c)
					}
					r.mundo.Destravar()
				} else {
					r.banco.TocarSessao(tok, r.srv.agoraMs())
				}
			}
		}
	}()
	return r
}

func (r *Rede) snapshotConexoes() []*conexao {
	r.mu.Lock()
	alvos := make([]*conexao, 0, len(r.conexoes))
	for c := range r.conexoes {
		alvos = append(alvos, c)
	}
	r.mu.Unlock()
	return alvos
}

// proximoQuadro alterna o slot do double-buffer para o próximo tick.
func (r *Rede) proximoQuadro() *quadroRede {
	r.slotMu.Lock()
	idx := r.slotIdx
	r.slotIdx ^= 1
	r.slotMu.Unlock()
	return &r.slots[idx]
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
	alvos := r.snapshotConexoes()
	r.mundo.Travar()
	defer r.mundo.Destravar()
	for _, c := range alvos {
		c.stMu.Lock()
		bate := c.p != nil && c.sessao == token
		c.stMu.Unlock()
		if bate {
			r.expulsar(c)
		}
	}
}

// EncerrarSessaoPorHash expulsa imediatamente todas as abas WebSocket da conta
// que correspondem ao hash SHA-256 da sessão revogada.
func (r *Rede) EncerrarSessaoPorHash(conta int64, hash string) {
	if conta == 0 || hash == "" {
		return
	}
	hashBytes := []byte(hash)
	alvos := r.snapshotConexoes()
	r.mundo.Travar()
	defer r.mundo.Destravar()
	for _, c := range alvos {
		c.stMu.Lock()
		bate := c.p != nil && c.p.D.ID == conta && jogo.Iguais([]byte(c.sessaoHash), hashBytes)
		c.stMu.Unlock()
		if bate {
			r.expulsar(c)
		}
	}
}

// EncerrarSessoesDaConta expulsa todas as abas abertas da conta, exceto as que já usam excetoToken.
func (r *Rede) EncerrarSessoesDaConta(conta int64, excetoToken string) {
	if conta == 0 {
		return
	}
	r.mundo.Travar()
	defer r.mundo.Destravar()
	for _, c := range r.snapshotConexoes() {
		c.stMu.Lock()
		bate := c.p != nil && c.p.D.ID == conta && (excetoToken == "" || c.sessao != excetoToken)
		c.stMu.Unlock()
		if bate {
			r.expulsar(c)
		}
	}
}

// DesativarConta marca a exclusão, expulsa todas as abas da conta e tira o personagem do vale.
// Devolve quando a conta será apagada.
func (r *Rede) DesativarConta(conta, em int64) (int64, error) {
	r.mundo.Travar()
	defer r.mundo.Destravar()
	em, err := r.banco.AgendarExclusao(conta, em)
	if err != nil {
		return 0, err
	}
	for _, c := range r.snapshotConexoes() {
		if c.p != nil && c.p.D.ID == conta {
			r.expulsar(c)
		}
	}
	r.mundo.Desativar(conta)
	if r.srv != nil {
		if r.srv.mfa != nil {
			r.srv.mfa.RevogarDesafiosDaConta(conta)
		}
		if r.srv.oauth != nil {
			r.srv.oauth.RevogarPendentesDaConta(conta)
		}
		if r.srv.mcp != nil {
			r.srv.mcp.AcordarConta(conta)
		}
	}
	return em, nil
}

var msgSessaoInvalidaRaw = []byte(`{"t":"sessao_invalida"}`)
var msgSessaoInvalidaCold = codificarCold(msgSessaoInvalidaRaw)

// expulsar desconecta o jogador da conexão (chamar sob m.mu).
func (r *Rede) expulsar(c *conexao) {
	r.sair(c)
	c.stMu.Lock()
	c.visto = map[string]int{}
	clear(c.entVistas)
	c.precisaKeyframe = false
	c.stMu.Unlock()
	r.enviarFrioPreCodificado(c, msgSessaoInvalidaRaw, msgSessaoInvalidaCold)
}

// Fechar encerra todas as conexões com código 1001.
func (r *Rede) Fechar() {
	alvos := r.snapshotConexoes()
	for _, c := range alvos {
		c.envio.FecharCom(websocket.CloseGoingAway, "servidor reiniciando")
	}
}

// ===== mensagens vindas do cliente =======================================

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

func textoMsgOpcional(m map[string]any, k string, max int) (*string, bool) {
	v, tem := m[k]
	if !tem {
		return nil, true
	}
	if v == nil {
		return nil, false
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
	if p.Contrato != nil && *p.Contrato < 1 {
		return false
	}
	if p.Preco != nil && (*p.Preco < 1 || *p.Preco > 1_000_000) {
		return false
	}
	if p.X != nil && (*p.X < 0 || *p.X >= jogo.MAPA_LADO) {
		return false
	}
	if p.Y != nil && (*p.Y < 0 || *p.Y >= jogo.MAPA_LADO) {
		return false
	}
	if p.Segundos != nil && (*p.Segundos < 1 || *p.Segundos > 43_200) {
		return false
	}
	if p.Dificuldade != nil && utf8.RuneCountInString(*p.Dificuldade) > 30 {
		return false
	}
	if p.Time != nil && (*p.Time < 1 || *p.Time > jogo.COVIL_MAXIMO) {
		return false
	}
	return true
}

func parsePlanoJSON(v any) (*jogo.Plano, bool) {
	if v == nil {
		return nil, false
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, false
	}
	var fio struct {
		Nome      *string      `json:"nome"`
		Intencao  *string      `json:"intencao"`
		Passos    []jogo.Passo `json:"passos"`
		Repetir   *int         `json:"repetir"`
		Guarda    *jogo.Guarda `json:"guarda"`
		SemFolego string       `json:"sem_folego"`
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

var semAcentoAparencia = strings.NewReplacer(
	"à", "a", "á", "a", "â", "a", "ã", "a", "ä", "a",
	"è", "e", "é", "e", "ê", "e", "ë", "e",
	"ì", "i", "í", "i", "î", "i", "ï", "i",
	"ò", "o", "ó", "o", "ô", "o", "õ", "o", "ö", "o",
	"ù", "u", "ú", "u", "û", "u", "ü", "u",
	"ç", "c", "ñ", "n",
	"-", " ",
)

func normAparencia(s string) string {
	limpo := semAcentoAparencia.Replace(strings.ToLower(strings.TrimSpace(s)))
	return strings.Join(strings.Fields(limpo), "_")
}

func inteiroAparencia(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int8:
		return int(n), true
	case int16:
		return int(n), true
	case int32:
		return int(n), true
	case int64:
		return int(n), true
	case uint:
		return int(n), true
	case uint8:
		return int(n), true
	case uint16:
		return int(n), true
	case uint32:
		return int(n), true
	case uint64:
		return int(n), true
	case float32:
		f := float64(n)
		if math.IsNaN(f) || math.IsInf(f, 0) || f != math.Trunc(f) {
			return 0, false
		}
		return int(f), true
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) || n != math.Trunc(n) {
			return 0, false
		}
		return int(n), true
	case json.Number:
		f, err := n.Float64()
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || f != math.Trunc(f) {
			return 0, false
		}
		return int(f), true
	}
	return 0, false
}

func mapaAparenciaValido(m map[string]any) bool {
	if len(m) == 0 || len(m) > len(jogo.CAMPOS) {
		return false
	}
	vistos := make([]bool, len(jogo.CAMPOS))
	for k, raw := range m {
		if len(k) > 48 {
			return false
		}
		canon := strings.TrimSpace(k)
		if canon == "" {
			return false
		}
		norm := normAparencia(canon)
		if mapped, ok := jogo.APELIDOS_CAMPOS[canon]; ok {
			canon = mapped
		} else if mapped, ok := jogo.APELIDOS_CAMPOS[norm]; ok {
			canon = mapped
		}
		idx := -1
		for i, c := range jogo.CAMPOS {
			if c.Chave == canon || normAparencia(c.Chave) == norm {
				idx = i
				canon = c.Chave
				break
			}
		}
		if idx < 0 || vistos[idx] {
			return false
		}
		vistos[idx] = true
		limite := jogo.CAMPOS[idx].Opcoes
		if n, ok := inteiroAparencia(raw); ok {
			if n < 0 || n >= limite {
				return false
			}
			continue
		}
		s, ok := raw.(string)
		if !ok || len(s) > 48 {
			return false
		}
		opcoes := jogo.APELIDOS_OPCOES[canon]
		if opcoes == nil {
			return false
		}
		n, ok := opcoes[normAparencia(s)]
		if !ok || n < 0 || n >= limite {
			return false
		}
	}
	return true
}

func aparenciaValida(v any) (*jogo.Aparencia, bool) {
	if m, ok := v.(map[string]any); ok {
		if !mapaAparenciaValido(m) {
			return nil, false
		}
		ap := jogo.LerAparenciaMapa(m)
		return &ap, true
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, false
	}
	var a []int
	if err := json.Unmarshal(b, &a); err != nil || (len(a) != 9 && len(a) != len(jogo.CAMPOS)) {
		return nil, false
	}
	for i, n := range a {
		if n < 0 || n >= jogo.CAMPOS[i].Opcoes {
			return nil, false
		}
	}
	if len(a) == 9 {
		a = append(a, 0)
	}
	ap := jogo.Aparencia(a)
	return &ap, true
}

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
	case "assistir", "parar", "assumir", "devolver", "dispensar_passos", "mercado", "rota", "pausar":
	case "sessao":
		if op, _ := m["op"].(string); op != "recomecar" {
			return nil, nil, false
		}
	case "jornada":
		if op, _ := m["op"].(string); op != "retomar" && op != "licoes" {
			return nil, nil, false
		}
	case "conferir_plano":
		if _, ok := inteiroMsg(m, "n", 0, 1<<30); !ok {
			return nil, nil, false
		}
		pl, ok := parsePlanoJSON(m["plano"])
		if !ok {
			return nil, nil, false
		}
		d.plano = pl
	case "dir":
		if _, ok := inteiroMsg(m, "x", -1, 1); !ok {
			return nil, nil, false
		}
		if _, ok := inteiroMsg(m, "y", -1, 1); !ok {
			return nil, nil, false
		}
	case "ir":
		if _, ok := inteiroMsg(m, "x", 0, jogo.MAPA_LADO-1); !ok {
			return nil, nil, false
		}
		if _, ok := inteiroMsg(m, "y", 0, jogo.MAPA_LADO-1); !ok {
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
		if v, tem := m["conferido"]; tem {
			if _, ok := v.(bool); !ok {
				return nil, nil, false
			}
		}
		d.plano = pl
	case "agente":
		if _, ok := boolMsg(m, "sim"); !ok {
			return nil, nil, false
		}
	case "agente_limites":
		_, temMk := m["mercado"]
		_, temTeto := m["tetoOuroHora"]
		if !temMk && !temTeto {
			return nil, nil, false
		}
		if temMk {
			if _, ok := boolMsg(m, "mercado"); !ok {
				return nil, nil, false
			}
		}
		if temTeto {
			if _, ok := inteiroMsg(m, "tetoOuroHora", 0, int(jogo.AgenteTetoOuroMax)); !ok {
				return nil, nil, false
			}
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
	case "revanche":
		if _, ok := textoMsg(m, "alvo", 1, 40); !ok {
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
		if op != "entrar" && op != "time" && op != "dificuldade" && op != "comecar" && op != "sair" {
			return nil, nil, false
		}
		if op == "time" || op == "dificuldade" {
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

func clampViewport(rx, ry int) (int, int) {
	if rx == 0 {
		rx = vpPadraoX
	}
	if ry == 0 {
		ry = vpPadraoY
	}
	if rx < vpMinX {
		rx = vpMinX
	} else if rx > vpMaxX {
		rx = vpMaxX
	}
	if ry < vpMinY {
		ry = vpMinY
	} else if ry > vpMaxY {
		ry = vpMaxY
	}
	return rx, ry
}

func proximoEpoch(cur uint16) uint16 {
	next := cur + 1
	if next == 0 {
		next = 1
	}
	return next
}

// handleWS atende /ws: só páginas servidas por este mesmo endereço (Origin == Host).
func (r *Rede) handleWS(w http.ResponseWriter, req *http.Request) {
	orig := r.srv.cookies.Origem(req, r.srv.urlPublica)
	if orig == "outra" || orig == "sem_https" {
		http.Error(w, "origem recusada", http.StatusForbidden)
		return
	}
	ip := r.srv.ipDe(req)
	ehLoopback := !r.srv.cfg.Proxy && (ip == "127.0.0.1" || ip == "::1")
	r.mu.Lock()
	lotadoAntes := len(r.conexoes) >= maxConexoes || (!ehLoopback && r.connsPorIP[ip] >= maxConexoesPorIP)
	r.mu.Unlock()
	if lotadoAntes {
		w.Header().Set("Retry-After", "5")
		http.Error(w, "cheio", http.StatusServiceUnavailable)
		return
	}
	// Conta só depois da lotação: quem é recusado por "cheio" insiste e gastaria a cota de toda a rede.
	if !ehLoopback && r.srv.excedeu(req, "ws", limiteWSHandshake) {
		w.Header().Set("Retry-After", "600")
		http.Error(w, "muitas conexões", http.StatusTooManyRequests)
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
	ehV2 := ws.Subprotocol() == protocolo.SubprotocoloV2
	c := &conexao{
		ws:             ws,
		envio:          novoEnvio(ws),
		cookie:         cookie,
		ip:             ip,
		fichas:         fichasMax,
		em:             time.Now().UnixMilli(),
		epoch:          1,
		rx:             vpPadraoX,
		ry:             vpPadraoY,
		camX:           -1,
		camY:           -1,
		ultimoConserto: -1,
		seenLook:       map[uint32]uint16{},
		entVistas:      map[uint32]entVista{},
		visto:          map[string]int{},
		euXPPrev:       map[jogo.Pericia]int{},
		euInvPrev:      map[string]int{},
		euDesgPrev:     map[string]uint16{},
	}
	c.vivo.Store(true)
	c.protoV2.Store(ehV2)

	r.mu.Lock()
	lotado := len(r.conexoes) >= maxConexoes || (!ehLoopback && r.connsPorIP[ip] >= maxConexoesPorIP)
	if !lotado {
		if r.connsPorIP == nil {
			r.connsPorIP = map[string]int{}
		}
		r.conexoes[c] = true
		r.connsPorIP[ip]++
	}
	r.mu.Unlock()
	if lotado {
		c.envio.FecharCom(1013, "cheio")
		return
	}
	ws.SetReadLimit(maxPayload)
	_ = ws.SetReadDeadline(time.Now().Add(wsPrazoInicio))
	ws.SetPongHandler(func(string) error { c.vivo.Store(true); return nil })
	if !ehV2 {
		c.envio.EnviarTextoBytes(r.boasVindasBytes)
	}
	go r.ler(c)
}

func (c *conexao) fechar() {
	if c.envio != nil {
		c.envio.Fechar()
	} else if c.ws != nil {
		_ = c.ws.Close()
	}
}

// ler é o laço de leitura de uma conexão (aceita frames binários VEP-v2 e comandos JSON de texto).
func (r *Rede) ler(c *conexao) {
	defer func() {
		c.fechar()
		r.mu.Lock()
		delete(r.conexoes, c)
		if c.ip != "" && r.connsPorIP != nil {
			if n := r.connsPorIP[c.ip] - 1; n <= 0 {
				delete(r.connsPorIP, c.ip)
			} else {
				r.connsPorIP[c.ip] = n
			}
		}
		r.mu.Unlock()
		r.mundo.Travar()
		r.sair(c)
		r.mundo.Destravar()
	}()
	for {
		msgType, dado, err := c.ws.ReadMessage()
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

		if msgType == websocket.BinaryMessage {
			if !c.protoV2.Load() {
				continue
			}
			jsonPayload := r.tratarBinario(c, dado, agora)
			if len(jsonPayload) == 0 {
				continue
			}
			dado = jsonPayload
		}

		m, d, ok := interpretar(dado)
		if !ok {
			r.enviarFrio(c, `{"t":"erro","texto":"Pedido inválido."}`)
			continue
		}
		if m["t"] == "entrar" {
			if c.autenticado {
				c.fichas -= 5
			}
			token, _ := m["token"].(string)
			if token == "" {
				token = c.cookie
			}
			var conta int64
			var okSessao bool
			if token != "" && reTokenCookie.MatchString(token) {
				conta, okSessao = r.banco.ContaDaSessaoRapida(token)
			}
			if !okSessao {
				r.enviarFrioPreCodificado(c, msgSessaoInvalidaRaw, msgSessaoInvalidaCold)
				c.falhasEntrar++
				if c.falhasEntrar >= maxFalhasEntrarWS {
					c.envio.FecharCom(1008, "sessão inválida")
					return
				}
				continue
			}
			c.falhasEntrar = 0
			temChave := r.banco.TemChaveRapido(conta)
			func() {
				defer func() {
					if rec := recover(); rec != nil {
						fmt.Printf("Erro ao tratar mensagem entrar: %v\n", rec)
						r.enviarFrio(c, `{"t":"erro","texto":"Algo deu errado no servidor."}`)
					}
				}()
				r.mundo.Travar()
				defer r.mundo.Destravar()
				r.tratarEntrarComChave(c, conta, token, temChave)
			}()
			if c.contaID.Load() != 0 && !c.autenticado {
				c.autenticado = true
				_ = c.ws.SetReadDeadline(time.Time{})
			}
			continue
		}
		switch m["t"] {
		case "ir", "rota", "conferir_plano", "plano":
			c.fichas -= 5
		case "conquistas", "eventos", "jornada", "mercado", "perfil", "personalizar":
			c.fichas -= 2
		}
		// Leituras/comandos com I/O de banco rodam em 2 fases fora de m.mu para proteger o tick de 50 ms.
		switch m["t"] {
		case "eventos":
			r.tratarEventosWS(c)
			continue
		case "mercado":
			r.tratarMercadoWS(c)
			continue
		case "perfil":
			nome, _ := textoDe(m, "nome")
			r.tratarPerfilWS(c, nome)
			continue
		case "conquistas":
			r.tratarConquistasWS(c, m, d)
			continue
		case "plano", "conferir_plano":
			var ofertas []jogo.Oferta
			if conta := c.contaID.Load(); conta != 0 {
				ofertas, _ = r.banco.OfertasDeRapido(conta)
			}
			func() {
				defer func() {
					if rec := recover(); rec != nil {
						fmt.Printf("Erro ao tratar mensagem %v: %v\n", m["t"], rec)
						r.enviarFrio(c, `{"t":"erro","texto":"Algo deu errado no servidor."}`)
					}
				}()
				r.mundo.Travar()
				defer r.mundo.Destravar()
				r.tratarComOfertas(c, m, d, ofertas)
			}()
			continue
		case "anunciar", "encomendar", "fechar_oferta", "cancelar_oferta":
			var mercSnap *mercadoSnapWS
			func() {
				defer func() {
					if rec := recover(); rec != nil {
						fmt.Printf("Erro ao tratar mensagem %v: %v\n", m["t"], rec)
						r.enviarFrio(c, `{"t":"erro","texto":"Algo deu errado no servidor."}`)
					}
				}()
				r.mundo.Travar()
				defer r.mundo.Destravar()
				mercSnap = r.tratarAcaoMercadoWS(c, m)
			}()
			if mercSnap != nil {
				r.enviarMercadoSemTrava(c, *mercSnap)
			}
			continue
		}
		func() {
			defer func() {
				if rec := recover(); rec != nil {
					fmt.Printf("Erro ao tratar mensagem %v: %v\n", m["t"], rec)
					r.enviarFrio(c, `{"t":"erro","texto":"Algo deu errado no servidor."}`)
				}
			}()
			r.mundo.Travar()
			defer r.mundo.Destravar()
			r.tratar(c, m, d)
		}()
		if m["t"] == "assistir" && !c.autenticado {
			c.autenticado = true
			_ = c.ws.SetReadDeadline(time.Time{})
		}
	}
}

// tratarBinario despacha frames de controle VEP-v2 fora de m.mu.
// Se o frame for OpJSONCold, devolve o JSON interno para o despachante de comandos.
func (r *Rede) tratarBinario(c *conexao, dado []byte, agoraMs int64) []byte {
	fr, err := protocolo.DecodificarFrameCliente(dado, maxPayload)
	if err != nil {
		return nil
	}
	switch fr.Cab.Opcode {
	case protocolo.OpHelloC:
		c.stMu.Lock()
		jaHello := c.helloFeito
		c.stMu.Unlock()
		if jaHello {
			return nil
		}
		hc := fr.HelloC
		if hc == nil || hc.ProtoVer != int(protocolo.VersaoProto) || hc.SchemaHash != protocolo.SchemaHash {
			// Incompatibilidade de versão/schema: degrada limpo para vale-v1 JSON.
			c.stMu.Lock()
			c.protoV2.Store(false)
			c.helloFeito = false
			c.stMu.Unlock()
			c.envio.EnviarTextoBytes(r.boasVindasBytes)
			return nil
		}
		rx, ry := clampViewport(int(hc.Rx), int(hc.Ry))
		c.stMu.Lock()
		c.rx = rx
		c.ry = ry
		c.hidden = hc.Hidden
		c.helloFeito = true
		c.precisaKeyframe = true
		if c.epoch == 0 {
			c.epoch = 1
		}
		epoch := c.epoch
		roomID := c.salaVista
		c.stMu.Unlock()

		hs := protocolo.HelloS{
			ProtoVer:     int(protocolo.VersaoProto),
			SchemaHash:   protocolo.SchemaHash,
			MundoHash:    r.catalogo.MundoHash,
			Versao:       r.versao,
			Caps:         1,
			Conquistas:   r.mundo.Feitos != nil && r.mundo.Feitos.Mostra(),
			EventosAtivo: r.mundo.Eventos != nil,
			CovilAtivo:   r.mundo.Masmorra != nil,
			FolegoAtivo:  r.mundo.Folego,
			DadosURL:      "/dados." + r.versao + ".json",
			MapaURL:       "/mapa." + r.versao + ".bin",
			MapaBlocosURL: "/mapa-blocos." + r.versao + ".bin",
			Epoch:         epoch,
			TickHz:       uint8(1000 / jogo.TICK),
			RoomID:       roomID,
		}
		if b, err := protocolo.CodificarHelloS(hs); err == nil {
			c.envio.EnviarBinario(b)
		}
		return nil

	case protocolo.OpResync:
		c.stMu.Lock()
		if agoraMs-c.ultimoResyncMs < resyncCooldownMs {
			c.stMu.Unlock()
			return nil
		}
		c.ultimoResyncMs = agoraMs
		c.epoch = proximoEpoch(c.epoch)
		c.seq = 0
		clear(c.entVistas)
		clear(c.seenLook)
		c.ultimoGrupoChave = ""
		c.ultimoGrupoVitals = nil
		c.ultimoGrupoVitalsTick = 0
		c.ultimoConserto = -1
		c.ultimoVenda = nil
		c.precisaKeyframe = true
		c.precisaEuColdFull = true
		c.pendUrgent = true
		c.stMu.Unlock()
		return nil

	case protocolo.OpVisibility:
		if fr.Visibility == nil {
			return nil
		}
		c.stMu.Lock()
		estavaOculto := c.hidden
		c.hidden = fr.Visibility.Hidden
		if estavaOculto && !c.hidden && agoraMs-c.ultimoVisKeyframeMs >= resyncCooldownMs {
			c.ultimoVisKeyframeMs = agoraMs
			c.epoch = proximoEpoch(c.epoch)
			c.seq = 0
			clear(c.entVistas)
			c.precisaKeyframe = true
			c.pendUrgent = true
		}
		c.stMu.Unlock()
		return nil

	case protocolo.OpViewport:
		if fr.Viewport == nil {
			return nil
		}
		rx, ry := clampViewport(int(fr.Viewport.Rx), int(fr.Viewport.Ry))
		c.stMu.Lock()
		c.rx = rx
		c.ry = ry
		c.stMu.Unlock()
		return nil

	case protocolo.OpJSONCold:
		return fr.JSONCold
	}
	return nil
}

// ===== envio =================================================================

func codificarCold(raw []byte) []byte {
	b, err := protocolo.CodificarJSONCold(raw)
	if err != nil {
		return nil
	}
	return b
}

func falaJSONBytes(f jogo.Fala) []byte {
	b, _ := json.Marshal(map[string]any{
		"t": "chat", "em": f.T, "de": f.De, "id": f.ID, "agente": f.Agente,
		"grupo": f.Grupo != nil, "texto": f.Texto,
	})
	return b
}

// enviarFrio manda JSON no envelope correto (OP_JSON_COLD em vale-v2; TextMessage em vale-v1).
func (r *Rede) enviarFrio(c *conexao, dado string) {
	r.enviarFrioBytes(c, []byte(dado))
}

func (r *Rede) enviarFrioBytes(c *conexao, raw []byte) {
	if c.envio.Fechado() {
		return
	}
	if c.protoV2.Load() {
		if frame := codificarCold(raw); frame != nil {
			c.envio.EnviarBinario(frame)
		}
		return
	}
	c.envio.EnviarTextoBytes(raw)
}

func (r *Rede) enviarFrioPreCodificado(c *conexao, rawV1, coldV2 []byte) {
	if c.envio.Fechado() {
		return
	}
	if c.protoV2.Load() {
		if coldV2 != nil {
			c.envio.EnviarBinario(coldV2)
		}
		return
	}
	c.envio.EnviarTextoBytes(rawV1)
}

// ===== boas-vindas e /dados.<ver>.json ======================================

type lugarMundoJSON struct {
	ID       string `json:"id"`
	Nome     string `json:"nome"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Raio     int    `json:"raio"`
	Nivel    string `json:"nivel"`
	Vilarejo bool   `json:"vilarejo,omitempty"`
}

type vilarejoMundoJSON struct {
	Quem     string        `json:"quem"`
	Saudacao string        `json:"saudacao"`
	Pedidos  []jogo.Pedido `json:"pedidos"`
}

type missaoMundoJSON struct {
	jogo.Missao
	Premio  jogo.Premio `json:"premio"`
	Minutos int         `json:"minutos"`
}

type historiaMundoJSON struct {
	Nome    string            `json:"nome"`
	Quem    string            `json:"quem"`
	Depois  string            `json:"depois"`
	Missoes []missaoMundoJSON `json:"missoes"`
}

// montarPayloadMundo gera o mapa estático do mundo (com ou sem chao base64 e "t":"mundo").
func montarPayloadMundo(m *jogo.Mundo, versao string, incluirChaoBase64 bool) map[string]any {
	lugares := make([]lugarMundoJSON, 0, len(jogo.LUGARES))
	for _, l := range jogo.LUGARES {
		lugares = append(lugares, lugarMundoJSON{
			ID: l.ID, Nome: l.Nome, X: l.X, Y: l.Y, Raio: l.Raio, Nivel: l.Nivel, Vilarejo: l.Vilarejo,
		})
	}
	vilarejos := make(map[string]vilarejoMundoJSON, len(jogo.VILAREJOS))
	for _, v := range jogo.VILAREJOS {
		vilarejos[v.ID] = vilarejoMundoJSON{Quem: v.Quem, Saudacao: v.Saudacao, Pedidos: v.Pedidos}
	}
	chavesH := make([]string, 0, len(jogo.Historias))
	for k := range jogo.Historias {
		chavesH = append(chavesH, k)
	}
	sort.Strings(chavesH)
	historias := make(map[string]historiaMundoJSON, len(chavesH))
	for _, k := range chavesH {
		h := jogo.Historias[k]
		missoes := make([]missaoMundoJSON, 0, len(h.Missoes))
		for _, mi := range h.Missoes {
			missoes = append(missoes, missaoMundoJSON{
				Missao:  mi,
				Premio:  jogo.PremioDaMissao(mi),
				Minutos: jogo.MinutosDaMissao(mi),
			})
		}
		historias[k] = historiaMundoJSON{Nome: h.Nome, Quem: h.Quem, Depois: h.Depois, Missoes: missoes}
	}
	limites := make(map[string]int, len(jogo.ITENS))
	for _, k := range jogo.OrdemItens() {
		limites[k] = jogo.LimiteDeCompra(k)
	}
	niveis := make([]int, 0, jogo.NIVEL_MAXIMO+1)
	for n := 0; n <= jogo.NIVEL_MAXIMO; n++ {
		niveis = append(niveis, jogo.XpDoNivel(n+1))
	}
	cenario := m.Mapa.Cenario
	if cenario == nil {
		cenario = []jogo.Enfeite{}
	}
	ondeRecursos := map[string][][2]int{}
	for _, r := range m.Mapa.Recursos {
		ondeRecursos[r.Tipo] = append(ondeRecursos[r.Tipo], [2]int{r.X, r.Y})
	}
	payload := map[string]any{
		"versao": versao, "conquistas": m.Feitos != nil && m.Feitos.Mostra(), "lado": m.Mapa.Lado,
		"casas": m.Mapa.Casas, "estruturas": m.Mapa.Estruturas, "lugares": lugares, "cenario": cenario, "ondeRecursos": ondeRecursos,
		"vilarejos": vilarejos, "trato": jogo.Trato,
		"historias": historias, "desafios": m.Desafios.CatalogoDesafios(), "confianca": jogo.CONFIANCA, "alcanceConversa": jogo.AlcanceConversa,
		"tamanhos": jogo.TAMANHOS, "maxAceitos": jogo.CONTRATOS_ACEITOS,
		"maxContratosDia": jogo.CONTRATOS_POR_DIA, "maxContratosGrandesDia": jogo.CONTRATOS_GRANDES_POR_DIA,
		"maxRevanchesDia": jogo.REVANCHES_POR_DIA, "mercadoSomaMinima": jogo.MERCADO_SOMA_MINIMA,
		"itens": jogo.ITENS, "recursos": jogo.RECURSOS, "criaturas": jogo.CRIATURAS,
		"receitas": jogo.RECEITAS, "pericias": jogo.PERICIAS,
		"mochila":  map[string]any{"base": jogo.ESPACOS_MOCHILA, "alforje": jogo.ESPACOS_POR_ALFORJE, "precos": jogo.PRECO_ALFORJES},
		"patentes": jogo.PATENTES, "modos": jogo.MODOS, "limites": limites, "niveis": niveis,
	}
	if incluirChaoBase64 {
		payload["t"] = "mundo"
		payload["chao"] = base64.StdEncoding.EncodeToString(m.Mapa.Chao)
	}
	if m.Folego {
		payload["folego"] = true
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
		payload["covil"] = map[string]any{
			"criaturas": jogo.CRIATURAS_COVIL,
			"masmorras": m.Masmorra.VistaPortas(),
		}
	}
	return payload
}

func boasVindasJSON(m *jogo.Mundo, versao string) []byte {
	b, _ := json.Marshal(montarPayloadMundo(m, versao, true))
	return b
}

// dadosMundoJSON gera o conteúdo de /dados.<versao>.json (estático, imutável, sem chao base64).
func dadosMundoJSON(m *jogo.Mundo, versao string) []byte {
	b, _ := json.Marshal(montarPayloadMundo(m, versao, false))
	return b
}

// empacotarMapa4Bit empacota 2 tiles (0..14) por byte: byte[k] = (chao[2k] & 0x0F) | ((chao[2k+1] & 0x0F) << 4).
func empacotarMapa4Bit(chao []uint8) []byte {
	n := (len(chao) + 1) / 2
	out := make([]byte, n)
	for k := 0; k < n; k++ {
		lo := chao[2*k] & 0x0F
		var hi uint8
		if 2*k+1 < len(chao) {
			hi = chao[2*k+1] & 0x0F
		}
		out[k] = lo | (hi << 4)
	}
	return out
}

// ===== envelopes tipados (sem Marshal -> Unmarshal -> Marshal) ===============

type msgConquistas struct {
	T string `json:"t"`
	jogo.PessoalConquistas
}

type msgEventos struct {
	T string `json:"t"`
	jogo.PessoalEventos
}

type msgPerfil struct {
	T string `json:"t"`
	*jogo.Perfil
}

type rotaComTextos struct {
	jogo.Rota
	Textos []string `json:"textos"`
}

type msgRota struct {
	T             string              `json:"t"`
	Objetivos     []jogo.Objetivo     `json:"objetivos"`
	Rota          rotaComTextos       `json:"rota"`
	Aceitar       []jogo.Recomendacao `json:"aceitar"`
	RotaSeAceitar *rotaComTextos      `json:"rotaSeAceitar"`
}

type contratoRespJSON struct {
	ID         int64        `json:"id"`
	Quadro     string       `json:"quadro"`
	Tamanho    int          `json:"tamanho"`
	Tipo       string       `json:"tipo"`
	Alvo       string       `json:"alvo"`
	Quantidade int          `json:"quantidade"`
	Feito      int          `json:"feito"`
	Ouro       int64        `json:"ouro"`
	XP         int          `json:"xp"`
	Pericia    jogo.Pericia `json:"pericia"`
	Aceito     bool         `json:"aceito,omitempty"`
	Pronto     bool         `json:"pronto"`
	Entregue   int          `json:"entregue"`
	Disponivel int          `json:"disponivel"`
	Minutos    *int         `json:"minutos"`
}

type progressoComFalta struct {
	*jogo.ProgressoPlano
	FaltaPasso *string `json:"falta_passo"`
	FaltaVolta string  `json:"falta_volta"`
	FaltaPlano string  `json:"falta_plano"`
}

type msgPrevia struct {
	T string `json:"t"`
	N int    `json:"n"` // o mesmo do pedido: a tela descarta resposta velha
	jogo.PreviaPlano
}

type msgProgresso struct {
	T string `json:"t"`
	P any    `json:"p"`
}

// ===== tratamento =============================================================

// tratar despacha a mensagem validada. Deve ser chamada com m.mu tomado.
func (r *Rede) tratar(c *conexao, m map[string]any, d *dadosMsg) {
	w := r.mundo
	t, _ := m["t"].(string)
	if t == "assistir" {
		r.sair(c)
		c.stMu.Lock()
		c.assiste = true
		c.visto = map[string]int{}
		clear(c.entVistas)
		clear(c.seenLook)
		c.pendFX = c.pendFX[:0]
		c.pendChats = c.pendChats[:0]
		c.pendUrgent = false
		c.pendEuHotMask = 0
		c.eventos = 0
		c.camX, c.camY = -1, -1
		c.salaVista = jogo.SalaMundo
		if c.teveKeyframe {
			c.epoch = proximoEpoch(c.epoch)
			c.seq = 0
		}
		c.precisaKeyframe = true
		c.stMu.Unlock()
		return
	}
	if t == "entrar" {
		token, _ := m["token"].(string)
		if token == "" {
			token = c.cookie
		}
		if token == "" || !reTokenCookie.MatchString(token) {
			r.enviarFrioPreCodificado(c, msgSessaoInvalidaRaw, msgSessaoInvalidaCold)
			return
		}
		conta, okSessao := r.banco.ContaDaSessaoRapida(token)
		if !okSessao {
			r.enviarFrioPreCodificado(c, msgSessaoInvalidaRaw, msgSessaoInvalidaCold)
			return
		}
		r.tratarEntrar(c, conta, token)
		return
	}
	p := c.p
	if p == nil {
		return
	}
	erro := func(res jogo.Resultado) bool {
		if !res.Ok {
			b, _ := json.Marshal(map[string]any{"t": "erro", "texto": res.Erro})
			r.enviarFrioBytes(c, b)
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
		conferido, _ := boolMsg(m, "conferido") // a pessoa já leu os avisos na prévia
		if erro(res) && !conferido {
			for _, a := range res.Avisos {
				b, _ := json.Marshal(map[string]any{"t": "erro", "texto": a})
				r.enviarFrioBytes(c, b)
			}
		}
	case "conferir_plano":
		b, _ := json.Marshal(msgPrevia{T: "previa", N: num("n"), PreviaPlano: w.PreverPlano(p, *d.plano)})
		r.enviarFrioBytes(c, b)
	case "pausar":
		erro(w.PausarEmSeguranca(p))
	case "sessao":
		w.RecomecarSessao(p)
		c.stMu.Lock()
		c.sessaoVer = 0
		c.stMu.Unlock()
	case "jornada":
		if m["op"] == "retomar" {
			erro(w.RetomarPrimeiros(p))
			break
		}
		b, _ := json.Marshal(map[string]any{"t": "licoes", "lista": w.Licoes(p)})
		r.enviarFrioBytes(c, b)
	case "dispensar_passos":
		w.DispensarPrimeiros(p)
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
	case "agente_limites":
		var mercadoPtr *bool
		if _, tem := m["mercado"]; tem {
			v, ok := boolMsg(m, "mercado")
			if !ok {
				erro(jogo.Falha("Valor inválido para mercado do agente."))
				break
			}
			mercadoPtr = &v
		}
		var tetoPtr *int64
		if raw, tem := m["tetoOuroHora"]; tem {
			v, ok := inteiroDe(raw)
			if !ok || v < 0 || int64(v) > jogo.AgenteTetoOuroMax {
				erro(jogo.Falha(fmt.Sprintf("O teto de ouro por hora precisa ficar entre 0 e %d.", jogo.AgenteTetoOuroMax)))
				break
			}
			v64 := int64(v)
			tetoPtr = &v64
		}
		erro(w.ConfigurarLimitesAgente(p, mercadoPtr, tetoPtr))
	case "instintos":
		p.D.Instintos = *d.instintos
		jogo.MarcarEuSujo(p, jogo.EuInstintos)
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
		out, _ := json.Marshal(msgConquistas{T: "conquistas", PessoalConquistas: f.Pessoal(p)})
		r.enviarFrioBytes(c, out)
	case "eventos":
		if w.Eventos != nil {
			out, _ := json.Marshal(msgEventos{T: "eventos", PessoalEventos: w.Eventos.Pessoal(p)})
			r.enviarFrioBytes(c, out)
		}
	case "covil":
		if w.Masmorra == nil {
			erro(jogo.Falha("As masmorras não estão abertas neste servidor."))
			break
		}
		if str("op") == "entrar" {
			erro(w.Masmorra.Entrar(p, str("masmorra")))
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
		case "dificuldade":
			erro(cv.EscolherDificuldade(p, num("n")))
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
		if !grupo {
			agoraMs := w.Agora
			if r.chatGlobal == nil {
				r.chatGlobal = map[int64]*baldeChatGlobal{}
			}
			balde := r.chatGlobal[p.D.ID]
			if balde == nil {
				balde = &baldeChatGlobal{fichas: chatGlobalMax, em: agoraMs}
				r.chatGlobal[p.D.ID] = balde
			} else if dt := agoraMs - balde.em; dt > 0 {
				balde.fichas = math.Min(chatGlobalMax, balde.fichas+float64(dt)*chatGlobalPorMs)
				balde.em = agoraMs
			} else if dt < 0 {
				balde.em = agoraMs
			}
			if balde.fichas < 1.0 {
				erro(jogo.Falha("Aguarde um instante antes de falar de novo no chat global."))
				break
			}
			balde.fichas -= 1.0
			if len(r.chatGlobal) > 2000 {
				for id, b := range r.chatGlobal {
					if agoraMs-b.em > 60_000 {
						delete(r.chatGlobal, id)
					}
				}
			}
		}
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
			r.enviarFrioBytes(c, b)
		}
	case "personalizar":
		w.Personalizar(p, jogo.Personalizacao{Aparencia: d.aparencia, Frase: d.frase})
	case "perfil":
		f := w.Perfil(str("nome"))
		if f != nil {
			b, _ := json.Marshal(msgPerfil{T: "perfil", Perfil: f})
			r.enviarFrioBytes(c, b)
		} else {
			b, _ := json.Marshal(map[string]any{"t": "erro", "texto": "Ninguém com esse nome."})
			r.enviarFrioBytes(c, b)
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
	case "revanche":
		res := w.Desafios.AlternarRevanche(p, str("alvo"))
		if erro(res) {
			if s, ok := res.Valor.(string); ok && s != "" {
				w.Evento(p, "pedido", s)
			}
		}
	case "rota":
		j := jogo.Planejar(w, p)
		comTextos := func(rt jogo.Rota) rotaComTextos {
			textos := make([]string, 0, len(rt.Passos))
			for _, s := range rt.Passos {
				textos = append(textos, jogo.DescreverPasso(s))
			}
			return rotaComTextos{Rota: rt, Textos: textos}
		}
		var rotaSeAceitar *rotaComTextos
		if j.RotaSeAceitar != nil {
			ct := comTextos(*j.RotaSeAceitar)
			rotaSeAceitar = &ct
		}
		b, _ := json.Marshal(msgRota{
			T:             "rota",
			Objetivos:     j.Objetivos,
			Rota:          comTextos(j.Rota),
			Aceitar:       j.Aceitar,
			RotaSeAceitar: rotaSeAceitar,
		})
		r.enviarFrioBytes(c, b)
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
			jogo.MarcarEuSujo(p, jogo.EuGrimorio)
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

// tratarEntrar conecta uma conta já autenticada à conexão WebSocket (m.mu já tomado).
func (r *Rede) tratarEntrar(c *conexao, conta int64, token string) {
	r.tratarEntrarComChave(c, conta, token, r.banco.TemChave(conta))
}

func (r *Rede) tratarEntrarComChave(c *conexao, conta int64, token string, temChave bool) {
	w := r.mundo
	r.mu.Lock()
	ativas := 0
	for outra := range r.conexoes {
		if outra != c && outra.contaID.Load() == conta {
			ativas++
		}
	}
	r.mu.Unlock()
	if ativas >= maxConexoesPorConta {
		r.enviarFrio(c, `{"t":"erro","texto":"Muitas abas abertas nesta conta."}`)
		c.envio.FecharCom(codigoMuitasAbas, "muitas abas")
		return
	}
	p := w.Entrar(conta)
	if p == nil {
		r.enviarFrio(c, `{"t":"erro","texto":"Não consegui abrir seu personagem. Ele continua guardado; avise quem cuida do servidor."}`)
		return
	}
	var ausencia *jogo.Balanco
	if c.p == p {
		p.D.UltimaPresenca = w.Agora
		jogo.MarcarEuSujo(p, jogo.EuTudoMask)
	} else {
		r.sair(c)
		c.p = p
		c.contaID.Store(p.D.ID)
		c.ouvinte = &jogo.Ouvinte{F: func(e jogo.Evento) {
			b, _ := json.Marshal(map[string]any{"t": "evento", "tipo": e.Tipo, "texto": e.Texto, "em": e.T})
			r.enviarFrioBytes(c, b)
		}}
		p.Ouvintes = append(p.Ouvintes, c.ouvinte)
		ausencia = w.Conectar(p)
	}
	ehV2 := c.protoV2.Load()

	c.stMu.Lock()
	c.sessao = token
	c.sessaoHash = jogo.Resumo(token)
	c.assiste = false
	c.visto = map[string]int{}
	clear(c.entVistas)
	clear(c.seenLook)
	c.pendFX = c.pendFX[:0]
	c.pendChats = c.pendChats[:0]
	c.pendUrgent = false
	c.pendEuHotMask = 0
	c.grupo = ""
	c.andamento = ""
	c.eventos = 0
	c.covil = ""
	c.sessaoVer, c.sessaoTem, c.jornada = 0, 0, 0
	c.chefes = ""
	c.camX, c.camY = -1, -1
	c.salaVista = p.SalaID
	c.ultimaVidaEu = int(math.Ceil(p.D.Vida))
	c.ultimoConserto = w.CustoConserto(p)
	c.ultimoGrupoVitals = nil
	c.ultimoGrupoVitalsTick = 0
	c.ultimoProgressoTick = 0
	clear(c.euXPPrev)
	for pk, xv := range p.D.XP {
		c.euXPPrev[pk] = xv
	}
	clear(c.euInvPrev)
	for ik, iv := range p.D.Mochila {
		if iv > 0 {
			c.euInvPrev[ik] = iv
		}
	}
	clear(c.euDesgPrev)
	for dk, dv := range p.D.Desgaste {
		c.euDesgPrev[dk] = protocolo.DesgasteParaU16(dv)
	}
	if c.teveKeyframe {
		c.epoch = proximoEpoch(c.epoch)
		c.seq = 0
	}
	c.precisaKeyframe = true
	c.precisaEuColdFull = false
	c.euInitEnviado = ehV2
	c.stMu.Unlock()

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
		"chave": temChave, "eventos": ev,
	})
	r.enviarFrioBytes(c, entrou)

	ini := len(w.Falas) - 20
	if ini < 0 {
		ini = 0
	}
	falas := append(append([]jogo.Fala{}, w.Falas[ini:]...), w.Grupos.FalasDe(p)...)
	sort.SliceStable(falas, func(i, j int) bool { return falas[i].T < falas[j].T })
	if ehV2 {
		if len(falas) > 0 {
			lista := make([]chatItem, 0, len(falas))
			for _, f := range falas {
				lista = append(lista, chatItem{
					Em: f.T, De: f.De, ID: f.ID, Agente: f.Agente, Grupo: f.Grupo != nil, Texto: f.Texto,
				})
			}
			if b, err := json.Marshal(struct {
				T     string     `json:"t"`
				Lista []chatItem `json:"lista"`
			}{T: "chats", Lista: lista}); err == nil {
				r.enviarFrioBytes(c, b)
			}
		}
		vendaInit := r.vendaDe(p)
		consertoInit := w.CustoConserto(p)
		r.enviarFrioBytes(c, r.euColdInicialBytes(p))
		r.enviarFrioBytes(c, r.grupoBytes(p))
		c.stMu.Lock()
		c.ultimoGrupoChave = r.chaveGrupo(p)
		c.ultimoConserto = consertoInit
		c.ultimoVenda = vendaInit
		c.stMu.Unlock()
	} else {
		for _, f := range falas {
			r.enviarFrioBytes(c, falaJSONBytes(f))
		}
		r.enviarFrioBytes(c, r.euBytes(p))
	}
}

// sair desconecta o jogador da conexão (m.mu já tomado).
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
	if c.p.Conexoes == 0 {
		delete(r.jornadas, c.p.D.ID)
	}
	c.p = nil
	c.contaID.Store(0)
	c.stMu.Lock()
	c.sessao = ""
	c.sessaoHash = ""
	c.euInitEnviado = false
	c.pendChats = c.pendChats[:0]
	c.stMu.Unlock()
}

type mercadoSnapWS struct {
	conta  int64
	agora  int64
	perto  bool
	precos map[string]int64
}

func (r *Rede) capturarMercado(p *jogo.Jogador) mercadoSnapWS {
	w := r.mundo
	precos := make(map[string]int64, len(jogo.ITENS))
	for _, k := range jogo.OrdemItens() {
		precos[k] = w.PrecoDeVenda(k)
	}
	return mercadoSnapWS{
		conta:  p.D.ID,
		agora:  w.Agora,
		perto:  w.Mapa.NaVila(p.X, p.Y),
		precos: precos,
	}
}

func (r *Rede) enviarMercadoSemTrava(c *conexao, snap mercadoSnapWS) {
	ofertas, err := r.banco.OfertasRapido("", 0)
	if err != nil {
		ofertas = []jogo.Oferta{}
	}
	of := make([]map[string]any, 0, len(ofertas))
	for _, o := range ofertas {
		of = append(of, map[string]any{
			"id": o.ID, "lado": o.Lado, "item": o.Item, "q": o.Quantidade,
			"preco": o.Preco, "de": o.DonoNome, "minha": o.Dono == snap.conta,
		})
	}
	minhas, err := r.banco.OfertasDeRapido(snap.conta)
	if err != nil {
		minhas = []jogo.Oferta{}
	}
	me := make([]map[string]any, 0, len(minhas))
	for _, o := range minhas {
		me = append(me, map[string]any{
			"id": o.ID, "lado": o.Lado, "item": o.Item, "q": o.Quantidade,
			"preco": o.Preco, "resta": o.Vence - snap.agora,
		})
	}
	b, _ := json.Marshal(map[string]any{
		"t": "mercado", "precos": snap.precos, "resumo": r.mundo.Mercado.ResumoSemTrava(snap.agora),
		"perto": snap.perto, "ofertas": of, "minhas": me,
	})
	r.enviarFrioBytes(c, b)
}

func (r *Rede) tratarEventosWS(c *conexao) {
	defer func() {
		if rec := recover(); rec != nil {
			fmt.Printf("Erro ao tratar mensagem eventos: %v\n", rec)
			r.enviarFrio(c, `{"t":"erro","texto":"Algo deu errado no servidor."}`)
		}
	}()
	w := r.mundo
	var snap jogo.SnapshotPessoalEventos
	var ok bool
	w.Travar()
	if c.p != nil && w.Eventos != nil {
		snap = w.Eventos.CapturarPessoal(c.p)
		ok = true
	}
	w.Destravar()
	if !ok {
		return
	}
	out, _ := json.Marshal(msgEventos{T: "eventos", PessoalEventos: w.Eventos.PessoalSemTrava(snap)})
	r.enviarFrioBytes(c, out)
}

func (r *Rede) tratarMercadoWS(c *conexao) {
	defer func() {
		if rec := recover(); rec != nil {
			fmt.Printf("Erro ao tratar mensagem mercado: %v\n", rec)
			r.enviarFrio(c, `{"t":"erro","texto":"Algo deu errado no servidor."}`)
		}
	}()
	w := r.mundo
	var snap mercadoSnapWS
	var ok bool
	w.Travar()
	if c.p != nil {
		snap = r.capturarMercado(c.p)
		ok = true
	}
	w.Destravar()
	if !ok {
		return
	}
	r.enviarMercadoSemTrava(c, snap)
}

func (r *Rede) tratarPerfilWS(c *conexao, nome string) {
	defer func() {
		if rec := recover(); rec != nil {
			fmt.Printf("Erro ao tratar mensagem perfil: %v\n", rec)
			r.enviarFrio(c, `{"t":"erro","texto":"Algo deu errado no servidor."}`)
		}
	}()
	if c.contaID.Load() == 0 {
		return
	}
	conta, ok := r.banco.ContaPorNomeRapido(nome)
	if !ok || r.banco.ExclusaoMarcadaRapido(conta) {
		b, _ := json.Marshal(map[string]any{"t": "erro", "texto": "Ninguém com esse nome."})
		r.enviarFrioBytes(c, b)
		return
	}
	w := r.mundo
	var perfil *jogo.Perfil
	var agora int64
	var ehMorador bool
	w.Travar()
	agora = w.Agora
	ehMorador = w.Moradores[conta]
	if p := w.Jogadores[conta]; p != nil {
		perfil = w.PerfilOnline(p)
	}
	w.Destravar()
	if perfil == nil {
		d, _ := r.banco.CarregarPersonagemRapido(conta)
		if d != nil {
			var tem map[string]jogo.LinhaConquista
			if w.Feitos != nil && w.Feitos.Mostra() && !ehMorador {
				tem = w.Feitos.GravadasRapido(conta)
			}
			perfil = w.MontarPerfil(conta, d, tem, nil, agora, ehMorador)
		}
	}
	if perfil != nil {
		b, _ := json.Marshal(msgPerfil{T: "perfil", Perfil: perfil})
		r.enviarFrioBytes(c, b)
	} else {
		b, _ := json.Marshal(map[string]any{"t": "erro", "texto": "Ninguém com esse nome."})
		r.enviarFrioBytes(c, b)
	}
}

func (r *Rede) tratarConquistasWS(c *conexao, m map[string]any, d *dadosMsg) {
	defer func() {
		if rec := recover(); rec != nil {
			fmt.Printf("Erro ao tratar mensagem conquistas: %v\n", rec)
			r.enviarFrio(c, `{"t":"erro","texto":"Algo deu errado no servidor."}`)
		}
	}()
	w := r.mundo
	f := w.Feitos
	if f == nil || !f.Mostra() {
		return
	}
	// Aquece cache de contagem fora de m.mu antes da leitura pessoal.
	w.Travar()
	agoraSnap, moradores := w.SnapshotMoradores()
	w.Destravar()
	f.AtualizarContagem(agoraSnap, moradores)

	vistas, _ := boolMsg(m, "vistas")
	var conta int64
	var agoraVistas int64
	var pessoal jogo.PessoalConquistas
	var temResp bool
	var erroTxt string

	w.Travar()
	if p := c.p; p != nil {
		conta = p.D.ID
		if vistas {
			agoraVistas = f.MarcarVistasEmMemoria(p)
		}
		if d.temDestaque || d.temTitulo {
			if res := f.Enfeitar(p, jogo.EnfeiteConquistas{
				TemDestaque: d.temDestaque,
				Destaque:    d.destaque,
				TemTitulo:   d.temTitulo,
				Titulo:      d.titulo,
			}); !res.Ok {
				erroTxt = res.Erro
			}
		}
		pessoal = f.Pessoal(p)
		temResp = true
	}
	w.Destravar()

	if !temResp {
		return
	}
	if vistas && conta != 0 {
		f.GravarVistasBanco(conta, agoraVistas)
	}
	if erroTxt != "" {
		b, _ := json.Marshal(map[string]any{"t": "erro", "texto": erroTxt})
		r.enviarFrioBytes(c, b)
	}
	out, _ := json.Marshal(msgConquistas{T: "conquistas", PessoalConquistas: pessoal})
	r.enviarFrioBytes(c, out)
}

func (r *Rede) tratarComOfertas(c *conexao, m map[string]any, d *dadosMsg, ofertas []jogo.Oferta) {
	p := c.p
	if p == nil {
		return
	}
	w := r.mundo
	t, _ := m["t"].(string)
	num := func(k string) int { n, _ := inteiroDe(m[k]); return n }
	switch t {
	case "plano":
		breve, _ := boolMsg(m, "breve")
		res := w.IniciarPlanoComOfertas(p, *d.plano, "humano", ofertas, breve)
		if !res.Ok {
			b, _ := json.Marshal(map[string]any{"t": "erro", "texto": res.Erro})
			r.enviarFrioBytes(c, b)
			return
		}
		conferido, _ := boolMsg(m, "conferido")
		if !conferido {
			for _, a := range res.Avisos {
				b, _ := json.Marshal(map[string]any{"t": "erro", "texto": a})
				r.enviarFrioBytes(c, b)
			}
		}
	case "conferir_plano":
		b, _ := json.Marshal(msgPrevia{T: "previa", N: num("n"), PreviaPlano: w.PreverPlanoComOfertas(p, *d.plano, ofertas)})
		r.enviarFrioBytes(c, b)
	}
}

func (r *Rede) tratarAcaoMercadoWS(c *conexao, m map[string]any) *mercadoSnapWS {
	p := c.p
	if p == nil {
		return nil
	}
	w := r.mundo
	t, _ := m["t"].(string)
	num := func(k string) int { n, _ := inteiroDe(m[k]); return n }
	str := func(k string) string { s, _ := textoDe(m, k); return s }
	idLivre := func(k string) int64 { n, _ := inteiroLivre(m, k); return n }
	var res jogo.Resultado
	var texto string
	switch t {
	case "anunciar", "encomendar":
		item := str("item")
		if id, ok := jogo.Resolver(jogo.ITENS, item); ok {
			item = id
		}
		if t == "anunciar" {
			res = w.Mercado.Anunciar(p, item, num("quantidade"), num("preco"))
		} else {
			res = w.Mercado.Encomendar(p, item, num("quantidade"), num("preco"))
		}
		if res.Ok {
			if f, ok := res.Valor.(jogo.Fechado); ok {
				texto = f.Texto
			}
		}
	case "fechar_oferta":
		res = w.Mercado.Fechar(p, idLivre("id"), num("quantidade"))
		if res.Ok {
			texto, _ = res.Valor.(string)
		}
	case "cancelar_oferta":
		res = w.Mercado.Cancelar(p, idLivre("id"))
		if res.Ok {
			texto, _ = res.Valor.(string)
		}
	}
	if !res.Ok {
		b, _ := json.Marshal(map[string]any{"t": "erro", "texto": res.Erro})
		r.enviarFrioBytes(c, b)
		return nil
	}
	if texto != "" {
		w.Evento(p, "mercado", texto)
		snap := r.capturarMercado(p)
		return &snap
	}
	return nil
}

// mercado envia o estado do mercado para a conexão (sob m.mu).
func (r *Rede) mercado(c *conexao, p *jogo.Jogador) {
	w := r.mundo
	precos := map[string]int64{}
	for _, k := range jogo.OrdemItens() {
		precos[k] = w.PrecoDeVenda(k)
	}
	ofertas, err := r.banco.Ofertas("", 0, w.Agora)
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
	r.enviarFrioBytes(c, b)
}

// ===== montagem de "eu" / "eu_cold" (sob m.mu) ===============================

func (r *Rede) contratosDe(p *jogo.Jogador) []contratoRespJSON {
	w := r.mundo
	d := p.D
	contratos := make([]contratoRespJSON, 0, len(d.Contratos))
	for _, k := range d.Contratos {
		feito, disponivel := 0, 0
		if k.Aceito {
			feito, disponivel = w.Contratos.Feito(p, k), w.Contratos.Disponivel(p, k)
		}
		contratos = append(contratos, contratoRespJSON{
			ID:         k.ID,
			Quadro:     k.Quadro,
			Tamanho:    k.Tamanho,
			Tipo:       k.Tipo,
			Alvo:       k.Alvo,
			Quantidade: k.Quantidade,
			Feito:      feito,
			Ouro:       k.Ouro,
			XP:         k.XP,
			Pericia:    k.Pericia,
			Aceito:     k.Aceito,
			Pronto:     w.Contratos.Pronto(p, k),
			Entregue:   k.Entregue,
			Disponivel: disponivel,
			Minutos:    jogo.MinutosPara(k.Tipo, k.Alvo, k.Quantidade-feito),
		})
	}
	return contratos
}

func (r *Rede) quadrosDe(p *jogo.Jogador) map[string]any {
	w := r.mundo
	quadros := make(map[string]any, len(jogo.QUADROS))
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
			"revanches": w.Desafios.RevanchesDoQuadro(p, id),
		}
	}
	return quadros
}

func (r *Rede) planoDe(p *jogo.Jogador) (any, string) {
	d := p.D
	e := d.Plano
	if e == nil {
		return nil, ""
	}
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
		"breve": e.Breve, "depois": depois, "pausar": e.Pausar,
		"situacao": e.Situacao, "origem": e.Origem, "indice": e.Indice,
		"feito": e.Feito, "volta": e.Volta, "repetir": e.Plano.Repetir, "passos": passos,
	}
	if e.Plano.Nome != nil {
		pm["nome"] = *e.Plano.Nome
	}
	pensamento := ""
	if e.Plano.Intencao != nil {
		pensamento = *e.Plano.Intencao
	}
	return pm, pensamento
}

func (r *Rede) vendaDe(p *jogo.Jogador) map[string]int64 {
	w := r.mundo
	venda := make(map[string]int64, len(p.D.Mochila))
	for k, n := range p.D.Mochila {
		v, _ := w.Orcar(k, n)
		venda[k] = v
	}
	return venda
}

func (r *Rede) euMapaCompleto(p *jogo.Jogador, tipo string) map[string]any {
	w := r.mundo
	d := p.D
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
	plano, pensamento := r.planoDe(p)
	chao := make([]map[string]any, 0, len(d.Chao))
	for _, s := range d.Chao {
		chao = append(chao, map[string]any{
			"i": "s" + strconv.Itoa(s.ID), "item": s.Item, "n": s.N, "x": s.X, "y": s.Y, "resta": s.Ate - w.Agora,
		})
	}
	renoEm := w.Contratos.RenovaEm()
	var primeiros any
	if d.Primeiros != nil {
		primeiros = *d.Primeiros
	}
	contratosHoje, contratosGrandesHoje := w.Contratos.ConcluidosHoje(p)
	mm := map[string]any{
		"t": tipo, "aparencia": d.Aparencia, "desgaste": mapaDesgaste(d),
		"conserto": w.CustoConserto(p), "veneno": p.Veneno != nil, "venda": r.vendaDe(p),
		"espacos": w.Capacidade(p), "alforje": w.PrecoAlforje(p),
		"vida": int(math.Ceil(d.Vida)), "vidaMax": w.VidaMaxima(p), "ouro": d.Ouro,
		"xp": d.XP, "mochila": mapaInt(d.Mochila), "cofre": mapaInt(d.Cofre), "equipado": mapaSlot(d.Equipado),
		"ataque": int(math.Round(w.Ataque(p))), "defesa": int(math.Round(w.Defesa(p))),
		"instintos": d.Instintos, "grimorio": d.Grimorio,
		"agente":             d.AgentePermitido,
		"agenteMercado":      !d.AgenteMercadoBloqueado,
		"agenteTetoOuroHora": d.AgenteTetoOuroHora,
		"agenteGastoHora":    w.AgenteGastoNaHora(p),
		"agenteVivo":         p.AgenteEm > 0 && w.Agora-p.AgenteEm < 60_000,
		"assumido":   p.Assumido, "pensamento": pensamento, "caido": p.RenasceEm > 0,
		"fuga": p.Fuga, "guarda": w.SeDefende(p), "chao": chao, "progresso": progresso, "alvo": alvo,
		"contratos": r.contratosDe(p), "renova": int(math.Ceil(float64(renoEm) / 60_000)),
		"contratosHoje": contratosHoje, "contratosGrandesHoje": contratosGrandesHoje,
		"revanchesHoje": w.Desafios.RevanchesHoje(p),
		"quadros":       r.quadrosDe(p), "plano": plano, "dicas": jogo.Oportunidades(w, p, true), "primeiros": primeiros,
	}
	if f := jogo.DadosFolego(w, p); f != nil {
		mm["folego"] = f
	}
	return mm
}

func (r *Rede) eu(p *jogo.Jogador) string {
	return string(r.euBytes(p))
}

func (r *Rede) euBytes(p *jogo.Jogador) []byte {
	b, _ := json.Marshal(r.euMapaCompleto(p, "eu"))
	return b
}

func (r *Rede) euColdInicialBytes(p *jogo.Jogador) []byte {
	b, _ := json.Marshal(r.euMapaCompleto(p, "eu_cold"))
	return b
}

// euColdParcialBytes gera {"t":"eu_cold", ...} contendo apenas os campos frios sujos em mask
// (além de venda/conserto derivados quando mochila/desgaste mudam).
func (r *Rede) euColdParcialBytes(p *jogo.Jogador, mask uint32, vendaPreCalc map[string]int64) []byte {
	cold := mask & (jogo.EuColdMask | jogo.EuInv | jogo.EuDesgaste)
	if cold == 0 {
		return nil
	}
	w := r.mundo
	d := p.D
	mm := map[string]any{"t": "eu_cold"}
	if cold&jogo.EuContratos != 0 {
		mm["contratos"] = r.contratosDe(p)
		mm["renova"] = int(math.Ceil(float64(w.Contratos.RenovaEm()) / 60_000))
		ch, cgh := w.Contratos.ConcluidosHoje(p)
		mm["contratosHoje"] = ch
		mm["contratosGrandesHoje"] = cgh
	}
	if cold&jogo.EuQuadros != 0 {
		mm["quadros"] = r.quadrosDe(p)
		mm["revanchesHoje"] = w.Desafios.RevanchesHoje(p)
	}
	if cold&jogo.EuCofre != 0 {
		mm["cofre"] = mapaInt(d.Cofre)
	}
	if cold&jogo.EuGrimorio != 0 {
		mm["grimorio"] = d.Grimorio
	}
	if cold&jogo.EuInstintos != 0 {
		mm["instintos"] = d.Instintos
	}
	if cold&jogo.EuPlano != 0 {
		plano, pensamento := r.planoDe(p)
		mm["plano"] = plano
		mm["pensamento"] = pensamento
		mm["espacos"] = w.Capacidade(p)
		mm["alforje"] = w.PrecoAlforje(p)
	}
	if cold&jogo.EuDicas != 0 {
		mm["dicas"] = jogo.Oportunidades(w, p, true)
		mm["ataque"] = int(math.Round(w.Ataque(p)))
		mm["defesa"] = int(math.Round(w.Defesa(p)))
		mm["conserto"] = w.CustoConserto(p)
		mm["espacos"] = w.Capacidade(p)
		mm["alforje"] = w.PrecoAlforje(p)
	}
	if cold&jogo.EuPrimeiros != 0 {
		var primeiros any
		if d.Primeiros != nil {
			primeiros = *d.Primeiros
		}
		mm["primeiros"] = primeiros
	}
	if cold&jogo.EuAparencia != 0 {
		mm["aparencia"] = d.Aparencia
	}
	if cold&jogo.EuEquipado != 0 {
		mm["equipado"] = mapaSlot(d.Equipado)
		mm["ataque"] = int(math.Round(w.Ataque(p)))
		mm["defesa"] = int(math.Round(w.Defesa(p)))
		mm["conserto"] = w.CustoConserto(p)
	}
	if cold&jogo.EuFolego != 0 {
		if f := jogo.DadosFolego(w, p); f != nil {
			mm["folego"] = f
		}
	}
	if cold&jogo.EuAgenteLimites != 0 {
		mm["agenteMercado"] = !d.AgenteMercadoBloqueado
		mm["agenteTetoOuroHora"] = d.AgenteTetoOuroHora
		mm["agenteGastoHora"] = w.AgenteGastoNaHora(p)
	}
	if mask&jogo.EuInv != 0 {
		if vendaPreCalc != nil {
			mm["venda"] = vendaPreCalc
		} else {
			mm["venda"] = r.vendaDe(p)
		}
	}
	if mask&jogo.EuDesgaste != 0 {
		mm["conserto"] = w.CustoConserto(p)
	}
	b, _ := json.Marshal(mm)
	return b
}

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

// chaveGrupo resume o que só o retrato completo do grupo leva: quem é membro, quem lidera e os convites.
// Vida, posição e presença ficam de fora, porque vão em SecGrupoVitals. Chamar sob m.mu.
func (r *Rede) chaveGrupo(p *jogo.Jogador) string {
	gs := r.mundo.Grupos
	g := gs.De(p)
	if g == nil && !gs.TemConvites(p.D.ID) {
		return "-"
	}
	var sb strings.Builder
	sb.WriteByte('-')
	if g != nil {
		fmt.Fprintf(&sb, "g%d,%d", g.ID, g.Lider)
		for _, mb := range g.Membros {
			fmt.Fprintf(&sb, ",%d", mb.ID)
		}
	}
	for _, c := range gs.ConvitesPara(p) {
		fmt.Fprintf(&sb, ";%d", c.ID)
	}
	return sb.String()
}

func (r *Rede) grupoBytes(p *jogo.Jogador) []byte {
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
	return b
}

func (r *Rede) progressoJSON(g *jogo.ProgressoPlano) []byte {
	var payload any
	if g != nil {
		var faltaPasso *string
		if g.Passo != nil {
			fp := jogo.DizerPrevisao(g.Passo.Previsao)
			faltaPasso = &fp
		}
		payload = progressoComFalta{
			ProgressoPlano: g,
			FaltaPasso:     faltaPasso,
			FaltaVolta:     jogo.DizerPrevisao(g.PrevisaoVolta),
			FaltaPlano:     jogo.DizerPrevisao(g.PrevisaoPlano),
		}
	}
	b, _ := json.Marshal(msgProgresso{T: "progresso", P: payload})
	return b
}

func (r *Rede) progressoTickBinario(g *jogo.ProgressoPlano) *protocolo.ProgressoTick {
	if g == nil {
		return &protocolo.ProgressoTick{Ativo: protocolo.ProgInativo}
	}
	pt := &protocolo.ProgressoTick{
		Ativo:            r.catalogo.AtividadeAtivo(g.Situacao, g.Atividade),
		Volta:            clampU32Int(g.Volta),
		PassosConcluidos: clampU32Int(g.PassosConcluidos),
		PassosTotal:      clampU32Int(g.PassosTotal),
		AtivoSeg:         clampU32Int(g.AtivoSegundos),
		FaltaPlano:       truncarUTF8(jogo.DizerPrevisao(g.PrevisaoPlano), protocolo.MaxString),
		PrevPiso:         protocolo.SemPrevPiso,
	}
	if g.Voltas != nil && *g.Voltas > 0 {
		pt.Voltas = uint32(*g.Voltas)
	}
	if g.Passo != nil {
		pt.FaltaPasso = truncarUTF8(jogo.DizerPrevisao(g.Passo.Previsao), protocolo.MaxString)
		if g.Passo.Feito != nil && *g.Passo.Feito > 0 {
			pt.PassoFeito = uint32(*g.Passo.Feito)
		}
		if g.Passo.Quantidade != nil && *g.Passo.Quantidade > 0 {
			pt.PassoQtd = uint32(*g.Passo.Quantidade)
		}
		if g.Passo.Previsao.Segundos != nil {
			pt.PrevSeg = clampU32Int(*g.Passo.Previsao.Segundos)
			if g.Passo.Previsao.Piso {
				pt.PrevPiso = 1
			} else {
				pt.PrevPiso = 0
			}
		}
	}
	return pt
}

// ===== Pipeline 2-fases: Fase 1 (sob m.mu) + Fase 2 (paralela fora de m.mu) ==

// transmitir mantém compatibilidade com testes legados que chamam transmitir() já sob m.mu.
// Seguro porque TransmitirQuadro nunca adquire m.mu.
func (r *Rede) transmitir() {
	snap := r.proximoQuadro()
	r.CapturarQuadro(snap)
	r.TransmitirQuadro(snap)
}

// capturarFrias prepara a sessão e o próximo objetivo de quem está com a tela aberta. Os dois só vão quando mudam.
func (r *Rede) capturarFrias(snap *quadroRede, p *jogo.Jogador, v2 bool, sessaoVer, sessaoTem, jornadaVer uint64) {
	conta := p.D.ID
	da := func() *friasConta {
		f := snap.frias[conta]
		if f == nil {
			f = &friasConta{}
			snap.frias[conta] = f
		}
		return f
	}
	if ver := p.VersaoSessao() + 1; ver != sessaoVer && (sessaoVer == 0 || r.quadros >= sessaoTem+sessaoCada) {
		f := da()
		f.sessaoVer = ver
		if (v2 && f.sessaoV2 == nil) || (!v2 && f.sessaoV1 == nil) {
			raw, _ := json.Marshal(map[string]any{"t": "sessao", "s": jogo.DadosSessao(r.mundo, p)})
			if v2 {
				f.sessaoV2 = codificarCold(raw)
			} else {
				f.sessaoV1 = raw
			}
		}
	}
	j := r.jornadas[conta]
	if j == nil {
		j = &jornadaPronta{}
		r.jornadas[conta] = j
	}
	if de := p.VersaoJornada() + 1; j.de != de && (j.raw == nil || r.quadros >= j.em+jornadaCada) {
		raw, _ := json.Marshal(map[string]any{"t": "jornada", "j": jogo.DadosJornada(r.mundo, p)})
		if !bytes.Equal(raw, j.raw) {
			r.jornadaVer++
			j.ver, j.raw = r.jornadaVer, raw
		}
		j.de, j.em = de, r.quadros
	}
	if j.ver != jornadaVer {
		f := da()
		f.jornadaVer = j.ver
		if v2 && f.jornadaV2 == nil {
			f.jornadaV2 = codificarCold(j.raw)
		} else if !v2 {
			f.jornadaV1 = j.raw
		}
	}
}

// CapturarQuadro executa a Fase 1 sob m.mu: prepara payloads frios apenas para conexões sujas
// e chama m.CapturarQuadro(&snap.quadro) para produzir o snapshot imutável da Fase 2.
func (r *Rede) CapturarQuadro(snap *quadroRede) {
	w := r.mundo
	r.quadros++
	snap.preparar()
	snap.tickSeq = r.quadros

	alvos := r.snapshotConexoes()
	precisaEventos := false
	progCalc := make(map[int64]*jogo.ProgressoPlano)
	calcularProg := func(p *jogo.Jogador) *jogo.ProgressoPlano {
		if g, ok := progCalc[p.D.ID]; ok {
			return g
		}
		g := jogo.CalcularProgresso(w, p)
		progCalc[p.D.ID] = g
		return g
	}

	for _, c := range alvos {
		if c.envio.Fechado() {
			continue
		}
		v2 := c.protoV2.Load()
		p := c.p // leitura segura sob m.mu

		c.stMu.Lock()
		assiste := c.assiste
		helloFeito := c.helloFeito
		cAndamento := c.andamento
		cEventos := c.eventos
		cCovil := c.covil
		cSessao, cSessaoTem, cJornada, oculto := c.sessaoVer, c.sessaoTem, c.jornada, c.hidden
		cGrupoChave := c.ultimoGrupoChave
		cEuColdFull := c.precisaEuColdFull
		cUltConserto := c.ultimoConserto
		c.stMu.Unlock()

		if v2 && !helloFeito {
			continue
		}
		if p == nil {
			if assiste && w.Eventos != nil && r.quadros >= r.eventosEm && cEventos != w.Eventos.Versao {
				precisaEventos = true
			}
			continue
		}

		conta := p.D.ID
		// eu (vale-v1) vs eu_cold (vale-v2)
		if !v2 {
			if p.Sujo && snap.euV1[conta] == nil {
				snap.euV1[conta] = r.euBytes(p)
			}
		} else if cEuColdFull {
			snap.euColdV2[conta] = codificarCold(r.euColdInicialBytes(p))
			consertoAtual := w.CustoConserto(p)
			vendaAtual := r.vendaDe(p)
			c.stMu.Lock()
			c.precisaEuColdFull = false
			c.ultimoConserto = consertoAtual
			c.ultimoVenda = vendaAtual
			clear(c.euXPPrev)
			for pk, xv := range p.D.XP {
				c.euXPPrev[pk] = xv
			}
			clear(c.euInvPrev)
			for ik, iv := range p.D.Mochila {
				if iv > 0 {
					c.euInvPrev[ik] = iv
				}
			}
			clear(c.euDesgPrev)
			for dk, dv := range p.D.Desgaste {
				c.euDesgPrev[dk] = protocolo.DesgasteParaU16(dv)
			}
			c.stMu.Unlock()
		} else if maskCold := p.EuSujo & (jogo.EuColdMask | jogo.EuInv | jogo.EuDesgaste); maskCold != 0 {
			var consertoAtual int64 = -1
			if maskCold&(jogo.EuDesgaste|jogo.EuEquipado|jogo.EuDicas) != 0 {
				consertoAtual = w.CustoConserto(p)
			}
			if maskCold&jogo.EuDesgaste != 0 && cUltConserto >= 0 && consertoAtual == cUltConserto {
				maskCold &^= jogo.EuDesgaste
			}
			var vendaAtual map[string]int64
			if maskCold&jogo.EuInv != 0 {
				vendaAtual = r.vendaDe(p)
				c.stMu.Lock()
				igualVenda := mapasInt64Iguais(c.ultimoVenda, vendaAtual)
				c.stMu.Unlock()
				if igualVenda {
					maskCold &^= jogo.EuInv
				}
			}
			if maskCold != 0 {
				if snap.euColdV2[conta] == nil {
					if raw := r.euColdParcialBytes(p, maskCold, vendaAtual); raw != nil {
						snap.euColdV2[conta] = codificarCold(raw)
					}
				}
				if consertoAtual >= 0 || vendaAtual != nil {
					c.stMu.Lock()
					if consertoAtual >= 0 {
						c.ultimoConserto = consertoAtual
					}
					if vendaAtual != nil {
						c.ultimoVenda = vendaAtual
					}
					c.stMu.Unlock()
				}
			}
		}

		// andamento / progresso
		chave := "nada"
		if e := p.D.Plano; e != nil {
			chave = fmt.Sprintf("%d,%d,%d,%s", e.Inicio, e.Indice, e.Volta, e.Situacao)
		}
		snap.progChave[conta] = chave
		if chave != cAndamento {
			g := calcularProg(p)
			if !v2 {
				if snap.progFullV1[conta] == nil {
					snap.progFullV1[conta] = r.progressoJSON(g)
				}
			} else if snap.progFullV2[conta] == nil {
				snap.progFullV2[conta] = codificarCold(r.progressoJSON(g))
			}
		} else if p.D.Plano != nil && r.quadros%andamentoCada == 0 {
			g := calcularProg(p)
			if !v2 {
				if snap.progFullV1[conta] == nil {
					snap.progFullV1[conta] = r.progressoJSON(g)
				}
			} else if r.quadros%andamentoFullCada == 0 {
				if snap.progFullV2[conta] == nil {
					snap.progFullV2[conta] = codificarCold(r.progressoJSON(g))
				}
			} else if snap.progTickV2[conta] == nil {
				snap.progTickV2[conta] = r.progressoTickBinario(g)
			}
		}

		// grupo frio
		if !v2 {
			if r.quadros%grupoCada == 0 && snap.grupoV1[conta] == "" {
				snap.grupoV1[conta] = string(r.grupoBytes(p))
			}
		} else if r.quadros%grupoCada == 0 || cGrupoChave == "" {
			chave := r.chaveGrupo(p)
			if chave != cGrupoChave && snap.grupoColdV2[conta] == nil {
				snap.grupoChave[conta] = chave
				snap.grupoColdV2[conta] = codificarCold(r.grupoBytes(p))
			}
		}

		// ocorrências de eventos
		if w.Eventos != nil && r.quadros >= r.eventosEm && cEventos != w.Eventos.Versao {
			precisaEventos = true
			if _, ok := snap.eventosMarcados[conta]; !ok {
				snap.eventosMarcados[conta] = w.Eventos.Marcados(conta)
			}
		}

		if !oculto {
			r.capturarFrias(snap, p, v2, cSessao, cSessaoTem, cJornada)
		}

		// masmorra: a sala de quem está nela ou a entrada de quem está diante dela
		if w.Masmorra != nil {
			if chave := w.Masmorra.Chave(p); chave != cCovil {
				snap.covilChave[conta] = chave
				if !v2 {
					if snap.covilV1[conta] == nil {
						snap.covilV1[conta], _ = json.Marshal(w.Masmorra.Vista(p, false))
					}
				} else if snap.covilV2[conta] == nil {
					b, _ := json.Marshal(w.Masmorra.Vista(p, true))
					snap.covilV2[conta] = codificarCold(b)
				}
			}
		}
	}

	if precisaEventos && w.Eventos != nil {
		if r.cacheEventosVer != w.Eventos.Versao || r.cacheEventosStr == "" {
			b, _ := json.Marshal(w.Eventos.Vista())
			r.cacheEventosStr = string(b)
			r.cacheEventosVer = w.Eventos.Versao
		}
		snap.eventosPronto = true
		snap.eventosVer = w.Eventos.Versao
		snap.eventosLista = r.cacheEventosStr
		r.eventosEm = r.quadros + 20
	}

	if r.quadros%20 == 0 {
		b, _ := json.Marshal(w.VistaChefes())
		lista := string(b)
		snap.chefesLista = lista
		msg := []byte(fmt.Sprintf(`{"t":"chefes","agora":%d,"lista":%s}`, w.Agora, lista))
		snap.chefesV1 = msg
		snap.chefesV2 = codificarCold(msg)
	}

	// Captura o snapshot imutável do mundo e limpa Mudou/EuSujo/Sujo/Efeitos.
	w.CapturarQuadro(&snap.quadro)
}

// moverCameraSnap atualiza a câmera de espectadores usando apenas o QuadroSnap imutável (fora de m.mu).
func (r *Rede) moverCameraSnap(q *jogo.QuadroSnap) {
	k := &r.camera
	alvo, ok := q.EntidadePorID(k.id)
	if !ok || alvo.SalaID != jogo.SalaMundo || q.Agora > k.ate {
		var candidatos []int32
		for _, idx := range q.JogadoresAtivos {
			if q.Entidades[idx].SalaID == jogo.SalaMundo {
				candidatos = append(candidatos, idx)
			}
		}
		if len(candidatos) > 0 {
			escolhido := &q.Entidades[candidatos[rand.Intn(len(candidatos))]]
			k.id = escolhido.ID
			alvo = escolhido
			ok = true
		} else {
			k.id = ""
			alvo = nil
			ok = false
		}
		k.ate = q.Agora + janelaGrupo
	}
	if ok && alvo != nil {
		k.x, k.y = alvo.X, alvo.Y
	} else {
		k.x, k.y = 80, 80
	}
}

// TransmitirQuadro executa a Fase 2 fora de m.mu: distribui conexões entre 2 workers
// quando online >= 16, faz AOI em QuadroSnap.VizinhosNoBuffer e serializa VEP-v2/v1.
func (r *Rede) TransmitirQuadro(snap *quadroRede) {
	r.moverCameraSnap(&snap.quadro)

	r.mu.Lock()
	conns := r.connsBuf[:0]
	for c := range r.conexoes {
		conns = append(conns, c)
	}
	r.connsBuf = conns
	r.mu.Unlock()

	nOnline := len(conns)
	if nOnline == 0 {
		return
	}
	if nOnline >= minConnsParalelo {
		meio := nOnline / 2
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			r.processarLote(snap, conns[:meio], nOnline, &r.scratches[0])
		}()
		go func() {
			defer wg.Done()
			r.processarLote(snap, conns[meio:], nOnline, &r.scratches[1])
		}()
		wg.Wait()
	} else {
		r.processarLote(snap, conns, nOnline, &r.scratches[0])
	}
	clear(conns)
}

func (r *Rede) processarLote(snap *quadroRede, lote []*conexao, nOnline int, sc *workerScratch) {
	for _, c := range lote {
		if c.envio.Fechado() {
			continue
		}
		if c.protoV2.Load() {
			r.processarV2(snap, c, nOnline, sc)
		} else {
			r.processarV1(snap, c, sc)
		}
	}
}

func (r *Rede) processarV2(snap *quadroRede, c *conexao, nOnline int, sc *workerScratch) {
	var envios [8]itemEnvio
	listaEnvios := envios[:0]

	c.stMu.Lock()
	if !c.helloFeito {
		c.stMu.Unlock()
		return
	}
	conta := c.contaID.Load()
	if conta == 0 && !c.assiste {
		c.stMu.Unlock()
		return
	}
	q := &snap.quadro
	var cx, cy int
	var curSala uint32
	var euID string
	var gid int64
	var js *jogo.JogadorSnap
	var temJS bool
	if conta != 0 {
		js, temJS = q.JogadorDe(conta)
		if !temJS {
			c.stMu.Unlock()
			return
		}
		cx, cy = js.X, js.Y
		curSala = js.SalaID
		euID = js.ID
		gid = js.GrupoID
	} else {
		cx, cy = r.camera.x, r.camera.y
		curSala = jogo.SalaMundo
	}

	// Mudança de sala (ex.: entrar/sair do Covil) -> keyframe atômico imediato.
	if c.teveKeyframe && curSala != c.salaVista {
		c.salaVista = curSala
		c.epoch = proximoEpoch(c.epoch)
		c.seq = 0
		clear(c.entVistas)
		c.precisaKeyframe = true
		c.precisaEuColdFull = true
		c.pendUrgent = true
	}

	// Acumula deltas hot pessoais entre ticks sem flush.
	if temJS && js.EuSujo != 0 {
		hot := js.EuSujo & jogo.EuHotMask
		if hot != 0 {
			c.pendEuHotMask |= hot
			c.pendEu.Vida = js.Vida
			c.pendEu.VidaMax = js.VidaMax
			c.pendEu.Ouro = js.Ouro
			c.pendEu.Alvo = js.Alvo
			c.pendEu.Progresso = js.Progresso
			c.pendEu.Flags = js.Flags
			if hot&jogo.EuXP != 0 && js.XP != nil {
				c.pendEu.XP = js.XP
			}
			if hot&jogo.EuInv != 0 && js.Mochila != nil {
				c.pendEu.Mochila = js.Mochila
			}
			if hot&jogo.EuDesgaste != 0 && js.Desgaste != nil {
				c.pendEu.Desgaste = js.Desgaste
			}
			if hot&jogo.EuChao != 0 {
				c.pendEu.Chao = js.Chao
			}
			if (hot&jogo.EuVitals != 0 && js.Vida < c.ultimaVidaEu) ||
				(hot&jogo.EuFlags != 0 && js.Flags&jogo.FlagCaido != 0) {
				c.pendUrgent = true
			}
			c.ultimaVidaEu = js.Vida
		}
	}

	// Acumula FX dentro da área visível entre ticks sem flush (nunca perde eventos transitórios).
	rx, ry := c.rx, c.ry
	for i := range q.Efeitos {
		ef := &q.Efeitos[i]
		if ef.SalaID != curSala {
			continue
		}
		if curSala == jogo.SalaMundo && (absDiff(ef.X, cx) > rx+2 || absDiff(ef.Y, cy) > ry+2) {
			continue
		}
		if ehFxUrgente(ef, euID) {
			c.pendUrgent = true
		}
		if len(c.pendFX) < maxPendFX {
			c.pendFX = append(c.pendFX, *ef)
		} else if ehFxPrioritario(ef, euID, gid, q) {
			// Substitui o último FX não prioritário se o buffer encher em aba oculta.
			for j := len(c.pendFX) - 1; j >= 0; j-- {
				if !ehFxPrioritario(&c.pendFX[j], euID, gid, q) {
					c.pendFX[j] = *ef
					break
				}
			}
		}
	}

	// Mensagens frias preparadas na Fase 1 (OP_JSON_COLD).
	if conta != 0 {
		if raw := snap.euColdV2[conta]; raw != nil {
			listaEnvios = append(listaEnvios, itemEnvio{tipo: websocket.BinaryMessage, dado: raw})
		}
		if raw := snap.grupoColdV2[conta]; raw != nil && c.ultimoGrupoChave != snap.grupoChave[conta] {
			c.ultimoGrupoChave = snap.grupoChave[conta]
			c.ultimoGrupoVitals = nil
			c.ultimoGrupoVitalsTick = 0
			listaEnvios = append(listaEnvios, itemEnvio{tipo: websocket.BinaryMessage, dado: raw})
		}
		if ch, ok := snap.progChave[conta]; ok {
			mudou := ch != c.andamento
			if mudou {
				c.andamento = ch
			}
			if raw := snap.progFullV2[conta]; raw != nil && (mudou || (!c.hidden && snap.tickSeq%andamentoFullCada == 0)) {
				listaEnvios = append(listaEnvios, itemEnvio{tipo: websocket.BinaryMessage, dado: raw})
			}
		}
		if snap.chefesLista != "" && c.chefes != snap.chefesLista && snap.chefesV2 != nil {
			c.chefes = snap.chefesLista
			listaEnvios = append(listaEnvios, itemEnvio{tipo: websocket.BinaryMessage, dado: snap.chefesV2})
		}
		if chave, ok := snap.covilChave[conta]; ok && c.covil != chave {
			if raw := snap.covilV2[conta]; raw != nil {
				c.covil = chave
				listaEnvios = append(listaEnvios, itemEnvio{tipo: websocket.BinaryMessage, dado: raw})
			}
		}
		if f := snap.frias[conta]; f != nil && !c.hidden {
			if f.sessaoV2 != nil && f.sessaoVer != c.sessaoVer {
				c.sessaoVer, c.sessaoTem = f.sessaoVer, snap.tickSeq
				listaEnvios = append(listaEnvios, itemEnvio{tipo: websocket.BinaryMessage, dado: f.sessaoV2})
			}
			if f.jornadaV2 != nil && f.jornadaVer != c.jornada {
				c.jornada = f.jornadaVer
				listaEnvios = append(listaEnvios, itemEnvio{tipo: websocket.BinaryMessage, dado: f.jornadaV2})
			}
		}
	}
	if snap.eventosPronto && c.eventos != snap.eventosVer {
		c.eventos = snap.eventosVer
		seus := snap.eventosMarcados[conta]
		if seus == nil {
			seus = []string{}
		}
		sb, _ := json.Marshal(seus)
		raw := []byte(fmt.Sprintf(`{"t":"ocorrencias","agora":%d,"lista":%s,"seus":%s}`, q.Agora, snap.eventosLista, sb))
		if cold := codificarCold(raw); cold != nil {
			listaEnvios = append(listaEnvios, itemEnvio{tipo: websocket.BinaryMessage, dado: cold})
		}
	}

	// Cadência adaptativa: 10 Hz (<=250), 5 Hz (>250, casa 1:1 com PASSO=200ms), 1 Hz (hidden).
	var flushCada uint64 = 2
	if c.hidden {
		flushCada = 20
	} else if nOnline > 250 {
		flushCada = 4
	}
	urgente := c.precisaKeyframe || (!c.hidden && c.pendUrgent) || len(c.pendChats) >= maxPendChats
	naHora := c.ultimoFlushTick == 0 || snap.tickSeq-c.ultimoFlushTick >= flushCada
	temProgTick := !c.hidden && conta != 0 && snap.progTickV2[conta] != nil

	if !urgente && !naHora && !temProgTick {
		c.stMu.Unlock()
		for _, it := range listaEnvios {
			c.envio.EnviarBinario(it.dado)
		}
		return
	}

	// Coalesce mensagens de chat pendentes num único OP_JSON_COLD {"t":"chats","lista":[...]} por ciclo de flush.
	if len(c.pendChats) > 0 {
		if raw, err := json.Marshal(struct {
			T     string     `json:"t"`
			Lista []chatItem `json:"lista"`
		}{T: "chats", Lista: c.pendChats}); err == nil {
			if cold := codificarCold(raw); cold != nil {
				listaEnvios = append(listaEnvios, itemEnvio{tipo: websocket.BinaryMessage, dado: cold})
			}
		}
		c.pendChats = c.pendChats[:0]
	}

	// Monta OP_KEYFRAME ou OP_TICK no scratch do worker.
	clear(sc.perto)
	sc.removes = sc.removes[:0]
	sc.metas = sc.metas[:0]
	sc.spawns = sc.spawns[:0]
	sc.deltas = sc.deltas[:0]
	sc.fxs = sc.fxs[:0]
	sc.grupoVitals = sc.grupoVitals[:0]

	isKF := c.precisaKeyframe
	if isKF {
		clear(c.entVistas)
		c.salaVista = curSala
	}

	sc.vizBuf = q.VizinhosNoBuffer(cx, cy, rx, ry, sc.vizBuf)
	for _, idx := range sc.vizBuf {
		e := &q.Entidades[idx]
		if e.SalaID != curSala {
			continue
		}
		wid, ok := protocolo.ParseWireID(e.ID)
		if !ok || wid == 0 {
			continue
		}
		sc.perto[wid] = struct{}{}

		x8, y8 := clampU8(e.X), clampU8(e.Y)
		dur10 := durPara10(e.Dur)
		vida32 := clampU32Float(e.Vida)
		vidaMax32 := clampU32Float(e.VidaMax)
		nv8 := clampU8(e.NivelCombate)
		acao8 := r.catalogo.AcaoIdx(e.Acao)
		ctrl8 := r.catalogo.ControleIdx(e.Controle)
		cargas8 := clampU8(e.Cargas)

		prev, jaViu := c.entVistas[wid]
		if isKF || !jaViu {
			switch e.Classe {
			case jogo.ClasseJogador:
				if sentLV, temLook := c.seenLook[wid]; !temLook || sentLV != e.LookVer {
					if lk := q.LookDe(e); lk != nil {
						sc.metas = append(sc.metas, montarPlayerMeta(wid, lk, r.catalogo))
						c.seenLook[wid] = e.LookVer
					}
				}
				sc.spawns = append(sc.spawns, protocolo.Spawn{
					Kind:    protocolo.SpawnJogador,
					ID:      wid,
					LookVer: e.LookVer,
					X:       x8,
					Y:       y8,
					Dur10:   dur10,
					Vida:    vida32,
					Acao:    acao8,
				})
			case jogo.ClasseCriatura:
				var fl uint8
				if e.Evento == 1 {
					fl |= protocolo.SpawnFlagEvento
				} else if e.Evento == 2 {
					fl |= protocolo.SpawnFlagEvento | protocolo.SpawnFlagDesafio
				}
				sc.spawns = append(sc.spawns, protocolo.Spawn{
					Kind:    protocolo.SpawnCriatura,
					ID:      wid,
					TipoIdx: r.catalogo.CriaturaIdx(e.Tipo),
					X:       x8,
					Y:       y8,
					Dur10:   dur10,
					Vida:    vida32,
					VidaMax: vidaMax32,
					Flags:   fl,
				})
			case jogo.ClasseRecurso:
				sc.spawns = append(sc.spawns, protocolo.Spawn{
					Kind:    protocolo.SpawnRecurso,
					ID:      wid,
					TipoIdx: r.catalogo.RecursoIdx(e.Tipo),
					X:       x8,
					Y:       y8,
					Cargas:  cargas8,
				})
			}
			c.entVistas[wid] = entVista{
				versao: e.Versao, classe: e.Classe, x: x8, y: y8, vida: vida32, vidaMax: vidaMax32,
				nivelCombate: nv8, acao: acao8, controle: ctrl8, cargas: cargas8, lookVer: e.LookVer,
			}
			continue
		}

		if prev.versao == e.Versao && prev.lookVer == e.LookVer {
			continue
		}
		var mask uint8
		if x8 != prev.x || y8 != prev.y {
			mask |= protocolo.DeltaPos
		}
		if vida32 != prev.vida {
			mask |= protocolo.DeltaVida
		}
		if vidaMax32 != prev.vidaMax || nv8 != prev.nivelCombate {
			mask |= protocolo.DeltaVidaMaxNivel
		}
		if acao8 != prev.acao || ctrl8 != prev.controle {
			mask |= protocolo.DeltaAcaoControle
		}
		if e.Classe == jogo.ClasseRecurso && cargas8 != prev.cargas {
			mask |= protocolo.DeltaCargas
		}
		if e.Classe == jogo.ClasseJogador && e.LookVer != prev.lookVer {
			mask |= protocolo.DeltaLookVer
			if sentLV, temLook := c.seenLook[wid]; !temLook || sentLV != e.LookVer {
				if lk := q.LookDe(e); lk != nil {
					sc.metas = append(sc.metas, montarPlayerMeta(wid, lk, r.catalogo))
					c.seenLook[wid] = e.LookVer
				}
			}
		}
		if mask != 0 {
			sc.deltas = append(sc.deltas, protocolo.Delta{
				ID:           wid,
				Mask:         mask,
				X:            x8,
				Y:            y8,
				Dur10:        dur10,
				Vida:         vida32,
				VidaMax:      vidaMax32,
				NivelCombate: nv8,
				Acao:         acao8,
				Controle:     ctrl8,
				Cargas:       cargas8,
				LookVer:      e.LookVer,
			})
		}
		c.entVistas[wid] = entVista{
			versao: e.Versao, classe: e.Classe, x: x8, y: y8, vida: vida32, vidaMax: vidaMax32,
			nivelCombate: nv8, acao: acao8, controle: ctrl8, cargas: cargas8, lookVer: e.LookVer,
		}
	}

	if !isKF {
		for wid := range c.entVistas {
			if _, ok := sc.perto[wid]; !ok {
				sc.removes = append(sc.removes, wid)
				delete(c.entVistas, wid)
			}
		}
	}
	if len(c.seenLook) > 1000 {
		for wid := range c.seenLook {
			if _, ok := c.entVistas[wid]; !ok {
				delete(c.seenLook, wid)
			}
		}
	}

	// Priorização de FX em zonas lotadas (>20 entidades na tela): limita flutuantes cosméticos de estranhos a 8.
	lotado := len(sc.perto) > limiteMultidao
	estranhos := 0
	for i := range c.pendFX {
		ef := &c.pendFX[i]
		if lotado && ehFxCosmeticoEstranho(ef, euID, gid, q) {
			if estranhos >= capFxEstranhos {
				continue
			}
			estranhos++
		}
		sc.fxs = appendFXBinario(sc.fxs, ef, r.catalogo)
	}
	c.pendFX = c.pendFX[:0]

	// Câmera de espectador: só envia se mudou ou em keyframe.
	var camPtr *protocolo.Cam
	if conta == 0 {
		if isKF || cx != c.camX || cy != c.camY {
			camPtr = &protocolo.Cam{X: clampU8(cx), Y: clampU8(cy)}
			c.camX, c.camY = cx, cy
		}
	}

	// SecEuHot
	var euHot *protocolo.EuHot
	if temJS {
		mask := c.pendEuHotMask
		if isKF {
			mask |= jogo.EuVitals | jogo.EuOuro | jogo.EuAlvo | jogo.EuProgresso | jogo.EuFlags
		}
		if mask != 0 {
			c.pendEu.Vida = js.Vida
			c.pendEu.VidaMax = js.VidaMax
			c.pendEu.Ouro = js.Ouro
			c.pendEu.Alvo = js.Alvo
			c.pendEu.Progresso = js.Progresso
			c.pendEu.Flags = js.Flags
			eh := construirEuHot(mask, &c.pendEu, c, r.catalogo, sc)
			if eh != nil && eh.DirtyMask != 0 {
				euHot = eh
			}
			c.pendEuHotMask = 0
		}
	}

	// SecGrupoVitals
	hasGrupoVitals := false
	if temJS && gid != 0 && (isKF || c.ultimoGrupoVitalsTick == 0 || snap.tickSeq-c.ultimoGrupoVitalsTick >= grupoCada) {
		c.ultimoGrupoVitalsTick = snap.tickSeq
		if membros := q.Grupos[gid]; len(membros) > 0 {
			for i := range membros {
				mb := &membros[i]
				wid, ok := protocolo.ParseWireID(mb.ID)
				if !ok || wid == 0 {
					continue
				}
				gv := protocolo.GrupoMembroVital{
					ID:   wid,
					Ctrl: r.catalogo.ControleIdx(mb.Controle),
				}
				if mb.Online {
					gv.Flags = protocolo.GrupoHasStats
					gv.Vida = clampU32Int(mb.Vida)
					gv.VidaMax = clampU32Int(mb.VidaMax)
					gv.Nivel = mb.Nivel
					gv.X = clampU8(mb.X)
					gv.Y = clampU8(mb.Y)
				}
				sc.grupoVitals = append(sc.grupoVitals, gv)
			}
			if isKF || !grupoVitalsIguais(c.ultimoGrupoVitals, sc.grupoVitals) {
				hasGrupoVitals = true
				c.ultimoGrupoVitals = append(c.ultimoGrupoVitals[:0], sc.grupoVitals...)
			}
		}
	}

	// SecProgressoTick
	var progTick *protocolo.ProgressoTick
	if temProgTick {
		progTick = snap.progTickV2[conta]
		c.ultimoProgressoTick = snap.tickSeq
	}

	temConteudo := isKF ||
		len(sc.removes) > 0 ||
		len(sc.metas) > 0 ||
		len(sc.spawns) > 0 ||
		len(sc.deltas) > 0 ||
		len(sc.fxs) > 0 ||
		camPtr != nil ||
		euHot != nil ||
		hasGrupoVitals ||
		progTick != nil

	if temConteudo {
		var seq uint16
		if isKF {
			if c.epoch == 0 {
				c.epoch = 1
			}
			seq = 0
			c.seq = 0
			c.precisaKeyframe = false
			c.teveKeyframe = true
		} else {
			c.seq++
			seq = c.seq
		}
		tf := protocolo.TickFrame{
			Epoch:          c.epoch,
			Seq:            seq,
			Urgent:         urgente,
			IsKeyframe:     isKF,
			RoomID:         curSala,
			Removes:        sc.removes,
			PlayerMetas:    sc.metas,
			Spawns:         sc.spawns,
			Deltas:         sc.deltas,
			FX:             sc.fxs,
			Cam:            camPtr,
			EuHot:          euHot,
			GrupoVitals:    sc.grupoVitals,
			HasGrupoVitals: hasGrupoVitals,
			Progresso:      progTick,
		}
		if frame, err := protocolo.CodificarTick(&tf); err == nil {
			listaEnvios = append(listaEnvios, itemEnvio{tipo: websocket.BinaryMessage, dado: frame})
		}
	}

	c.ultimoFlushTick = snap.tickSeq
	c.pendUrgent = false
	c.stMu.Unlock()

	for _, it := range listaEnvios {
		c.envio.EnviarBinario(it.dado)
	}
}

func (r *Rede) processarV1(snap *quadroRede, c *conexao, sc *workerScratch) {
	var envios [8][]byte
	listaEnvios := envios[:0]

	c.stMu.Lock()
	conta := c.contaID.Load()
	if conta == 0 && !c.assiste {
		c.stMu.Unlock()
		return
	}
	q := &snap.quadro
	var cx, cy int
	var curSala uint32
	if conta != 0 {
		js, ok := q.JogadorDe(conta)
		if !ok {
			c.stMu.Unlock()
			return
		}
		cx, cy = js.X, js.Y
		curSala = js.SalaID
	} else {
		cx, cy = r.camera.x, r.camera.y
		curSala = jogo.SalaMundo
	}

	clear(sc.pertoV1)
	sc.novosV1 = sc.novosV1[:0]
	sc.foramV1 = sc.foramV1[:0]
	sc.fxV1 = sc.fxV1[:0]

	sc.vizBuf = q.VizinhosNoBuffer(cx, cy, jogo.ALCANCE_X, jogo.ALCANCE_Y, sc.vizBuf)
	for _, idx := range sc.vizBuf {
		e := &q.Entidades[idx]
		if e.SalaID != curSala {
			continue
		}
		sc.pertoV1[e.ID] = struct{}{}
		if c.visto[e.ID] != e.Versao {
			c.visto[e.ID] = e.Versao
			pub := e.PublicoJSON
			if pub == "" {
				pub = formatarPublicoSnap(e, q.LookDe(e))
			}
			sc.novosV1 = append(sc.novosV1, pub)
		}
	}
	for id := range c.visto {
		if _, ok := sc.pertoV1[id]; !ok {
			sc.foramV1 = append(sc.foramV1, id)
			delete(c.visto, id)
		}
	}
	sort.Strings(sc.foramV1)

	for i := range q.Efeitos {
		ef := &q.Efeitos[i]
		if ef.SalaID != curSala {
			continue
		}
		if curSala != jogo.SalaMundo || (absDiff(ef.X, cx) <= jogo.ALCANCE_X && absDiff(ef.Y, cy) <= jogo.ALCANCE_Y) {
			fm := make(map[string]any, len(ef.F)+2)
			fm["x"] = ef.X
			fm["y"] = ef.Y
			for k, v := range ef.F {
				fm[k] = v
			}
			sc.fxV1 = append(sc.fxV1, fm)
		}
	}

	// Corrige bug de 20 Hz do espectador: envia cam só quando (camX, camY) mudou ou houve entidades/fx.
	camMudou := conta == 0 && (cx != c.camX || cy != c.camY)
	if len(sc.novosV1) > 0 || len(sc.foramV1) > 0 || len(sc.fxV1) > 0 || camMudou {
		fb, _ := json.Marshal(sc.foramV1)
		xb, _ := json.Marshal(sc.fxV1)
		var sb strings.Builder
		sb.WriteString(`{"t":"q","e":[`)
		for i, s := range sc.novosV1 {
			if i > 0 {
				sb.WriteByte(',')
			}
			sb.WriteString(s)
		}
		sb.WriteString(`],"s":`)
		sb.Write(fb)
		sb.WriteString(`,"f":`)
		sb.Write(xb)
		if conta == 0 {
			sb.WriteString(fmt.Sprintf(`,"cam":[%d,%d]`, cx, cy))
			c.camX, c.camY = cx, cy
		}
		sb.WriteByte('}')
		listaEnvios = append(listaEnvios, []byte(sb.String()))
	}

	if conta != 0 {
		if raw := snap.euV1[conta]; raw != nil {
			listaEnvios = append(listaEnvios, raw)
		}
		if ch, ok := snap.progChave[conta]; ok {
			if raw := snap.progFullV1[conta]; raw != nil {
				c.andamento = ch
				listaEnvios = append(listaEnvios, raw)
			}
		}
		if gStr := snap.grupoV1[conta]; gStr != "" && gStr != c.grupo {
			c.grupo = gStr
			listaEnvios = append(listaEnvios, []byte(gStr))
		}
		if snap.chefesLista != "" && c.chefes != snap.chefesLista && snap.chefesV1 != nil {
			c.chefes = snap.chefesLista
			listaEnvios = append(listaEnvios, snap.chefesV1)
		}
		if chave, ok := snap.covilChave[conta]; ok && c.covil != chave {
			if raw := snap.covilV1[conta]; raw != nil {
				c.covil = chave
				listaEnvios = append(listaEnvios, raw)
			}
		}
		if f := snap.frias[conta]; f != nil {
			if f.sessaoV1 != nil && f.sessaoVer != c.sessaoVer {
				c.sessaoVer, c.sessaoTem = f.sessaoVer, snap.tickSeq
				listaEnvios = append(listaEnvios, f.sessaoV1)
			}
			if f.jornadaV1 != nil && f.jornadaVer != c.jornada {
				c.jornada = f.jornadaVer
				listaEnvios = append(listaEnvios, f.jornadaV1)
			}
		}
	}

	if snap.eventosPronto && c.eventos != snap.eventosVer {
		c.eventos = snap.eventosVer
		seus := snap.eventosMarcados[conta]
		if seus == nil {
			seus = []string{}
		}
		sb, _ := json.Marshal(seus)
		listaEnvios = append(listaEnvios, []byte(fmt.Sprintf(`{"t":"ocorrencias","agora":%d,"lista":%s,"seus":%s}`, q.Agora, snap.eventosLista, sb)))
	}

	c.stMu.Unlock()

	for _, b := range listaEnvios {
		c.envio.EnviarTextoBytes(b)
	}
}

// ===== auxiliares de conversão VEP-v2 / V1 ===================================

func montarPlayerMeta(wid uint32, lk *jogo.LookSnap, cat *protocolo.Catalogo) protocolo.PlayerMeta {
	pat := protocolo.SemPatente
	if lk.Patente >= 0 {
		pat = uint8(lk.Patente)
	}
	var ap [10]uint8
	for i := 0; i < 10; i++ {
		v := lk.Aparencia[i]
		if v > 15 {
			v = 15
		}
		ap[i] = v
	}
	return protocolo.PlayerMeta{
		ID:           wid,
		LookVer:      lk.LookVer,
		Nome:         truncarUTF8(lk.Nome, protocolo.MaxNome),
		Aparencia:    ap,
		Arma:         cat.ItemIdx(lk.Arma),
		Armadura:     cat.ItemIdx(lk.Armadura),
		Patente:      pat,
		NivelCombate: lk.NivelCombate,
		VidaMax:      clampU32Int(lk.VidaMax),
		Controle:     cat.ControleIdx(lk.Controle),
	}
}

func construirEuHot(mask uint32, eu *jogo.JogadorSnap, c *conexao, cat *protocolo.Catalogo, sc *workerScratch) *protocolo.EuHot {
	eh := &protocolo.EuHot{}
	var outMask uint16

	if mask&jogo.EuVitals != 0 {
		outMask |= protocolo.EuVida
		eh.Vida = clampU32Int(eu.Vida)
		eh.VidaMax = clampU32Int(eu.VidaMax)
	}
	if mask&jogo.EuOuro != 0 {
		outMask |= protocolo.EuOuro
		if eu.Ouro > 0 {
			eh.Ouro = uint64(eu.Ouro)
		}
	}
	if mask&jogo.EuXP != 0 && eu.XP != nil {
		sc.xpDeltas = sc.xpDeltas[:0]
		for _, pk := range cat.Pericias {
			per := jogo.Pericia(pk)
			val := eu.XP[per]
			if prev, ok := c.euXPPrev[per]; !ok || prev != val {
				if idx, okIdx := cat.PericiaIdx(pk); okIdx {
					sc.xpDeltas = append(sc.xpDeltas, protocolo.XPDelta{
						PericiaIdx: idx,
						Val:        uint64(max(0, val)),
					})
				}
				c.euXPPrev[per] = val
			}
		}
		if len(sc.xpDeltas) > 0 {
			outMask |= protocolo.EuXP
			eh.XP = sc.xpDeltas
		}
	}
	if mask&jogo.EuInv != 0 && eu.Mochila != nil {
		sc.invDeltas = sc.invDeltas[:0]
		for k := range c.euInvPrev {
			if eu.Mochila[k] <= 0 {
				if idx := cat.ItemIdx(k); idx != protocolo.SemIndice {
					sc.invDeltas = append(sc.invDeltas, protocolo.InvDelta{ItemIdx: idx, Qtd: 0})
				}
				delete(c.euInvPrev, k)
			}
		}
		for k, qtd := range eu.Mochila {
			if qtd <= 0 {
				continue
			}
			if c.euInvPrev[k] != qtd {
				if idx := cat.ItemIdx(k); idx != protocolo.SemIndice {
					sc.invDeltas = append(sc.invDeltas, protocolo.InvDelta{ItemIdx: idx, Qtd: uint32(qtd)})
				}
				c.euInvPrev[k] = qtd
			}
		}
		if len(sc.invDeltas) > 0 {
			outMask |= protocolo.EuInv
			eh.Inv = sc.invDeltas
		}
	}
	if mask&jogo.EuDesgaste != 0 && eu.Desgaste != nil {
		sc.desgDeltas = sc.desgDeltas[:0]
		for k := range c.euDesgPrev {
			if _, ok := eu.Desgaste[k]; !ok {
				if idx := cat.ItemIdx(k); idx != protocolo.SemIndice {
					sc.desgDeltas = append(sc.desgDeltas, protocolo.DesgasteDelta{
						ItemIdx: idx,
						Val100:  protocolo.DesgasteRemover,
					})
				}
				delete(c.euDesgPrev, k)
			}
		}
		for k, v := range eu.Desgaste {
			v100 := protocolo.DesgasteParaU16(v)
			if old, ok := c.euDesgPrev[k]; !ok || old != v100 {
				if idx := cat.ItemIdx(k); idx != protocolo.SemIndice {
					sc.desgDeltas = append(sc.desgDeltas, protocolo.DesgasteDelta{
						ItemIdx: idx,
						Val100:  v100,
					})
				}
				c.euDesgPrev[k] = v100
			}
		}
		if len(sc.desgDeltas) > 0 {
			outMask |= protocolo.EuDesgaste
			eh.Desgaste = sc.desgDeltas
		}
	}
	if mask&jogo.EuChao != 0 {
		outMask |= protocolo.EuChao
		sc.chaoItems = sc.chaoItems[:0]
		for i := range eu.Chao {
			ch := &eu.Chao[i]
			wid, _ := protocolo.ParseWireID("s" + strconv.Itoa(ch.ID))
			resta := ch.Resta
			if resta < 0 {
				resta = 0
			}
			sc.chaoItems = append(sc.chaoItems, protocolo.ChaoItem{
				ID:      wid,
				X:       clampU8(ch.X),
				Y:       clampU8(ch.Y),
				ItemIdx: cat.ItemIdx(ch.Item),
				N:       clampU32Int(ch.N),
				Resta:   clampU32Int64(resta),
			})
		}
		eh.Chao = sc.chaoItems
	}
	if mask&jogo.EuAlvo != 0 {
		outMask |= protocolo.EuAlvo
		eh.Alvo, _ = protocolo.ParseWireID(eu.Alvo)
	}
	if mask&jogo.EuProgresso != 0 {
		outMask |= protocolo.EuProgresso
		eh.ProgAtivo = eu.Progresso.Ativo
		if eu.Progresso.Ativo {
			eh.ProgResta = clampU32Int64(eu.Progresso.Resta)
			eh.ProgDur = clampU32Int(eu.Progresso.Dur)
		}
	}
	if mask&jogo.EuFlags != 0 {
		outMask |= protocolo.EuFlags
		eh.Flags = eu.Flags
	}
	eh.DirtyMask = outMask
	return eh
}

func ehFxUrgente(ef *jogo.EfeitoSnap, euID string) bool {
	switch ef.K {
	case "aviso", "abrigo", "brasa", "pedra_batch", "pedra", "pose":
		return true
	case "dano", "veneno", "queda":
		return euID != "" && ef.I == euID
	}
	return false
}

func ehFxPrioritario(ef *jogo.EfeitoSnap, euID string, gid int64, q *jogo.QuadroSnap) bool {
	switch ef.K {
	case "aviso", "abrigo", "brasa", "pedra_batch", "pedra", "pose", "tiro", "nivel", "conquista", "ponto", "fala", "sussurro", "pensar", "veneno", "morte", "queda":
		return true
	}
	return !ehFxCosmeticoEstranho(ef, euID, gid, q)
}

func ehFxCosmeticoEstranho(ef *jogo.EfeitoSnap, euID string, gid int64, q *jogo.QuadroSnap) bool {
	if ef.K != "dano" && ef.K != "cura" && ef.K != "item" {
		return false
	}
	if euID != "" && (ef.I == euID || ef.De == euID) {
		return false
	}
	// Verifica se envolve chefe/evento ou membro do próprio grupo.
	checarEnt := func(id string) bool {
		if id == "" {
			return false
		}
		e, ok := q.EntidadePorID(id)
		if !ok {
			return false
		}
		if e.Classe == jogo.ClasseCriatura {
			if e.Evento != 0 || jogo.CRIATURAS[e.Tipo].Chefe {
				return true
			}
		}
		if gid != 0 && e.Classe == jogo.ClasseJogador && e.GrupoID == gid {
			return true
		}
		return false
	}
	if checarEnt(ef.I) || checarEnt(ef.De) {
		return false
	}
	return true
}

func appendFXBinario(dst []protocolo.FX, ef *jogo.EfeitoSnap, cat *protocolo.Catalogo) []protocolo.FX {
	widI, _ := protocolo.ParseWireID(ef.I)
	widDe, _ := protocolo.ParseWireID(ef.De)
	switch ef.K {
	case "dano":
		return append(dst, protocolo.FX{
			Tipo: protocolo.FxDano, I: widI, De: widDe, X: clampU8(ef.X), Y: clampU8(ef.Y), V: clampU32Float(ef.V),
		})
	case "veneno":
		return append(dst, protocolo.FX{
			Tipo: protocolo.FxVeneno, I: widI, X: clampU8(ef.X), Y: clampU8(ef.Y), V: clampU32Float(ef.V),
		})
	case "aviso":
		return append(dst, protocolo.FX{
			Tipo: protocolo.FxAviso, I: widI, X: clampU8(ef.X), Y: clampU8(ef.Y), R: clampU8(ef.R), Ms: clampU16Int64(ef.MS),
		})
	case "tiro":
		return append(dst, protocolo.FX{
			Tipo: protocolo.FxTiro, DeX: clampU8(ef.DeX), DeY: clampU8(ef.DeY), X: clampU8(ef.X), Y: clampU8(ef.Y),
		})
	case "cura":
		return append(dst, protocolo.FX{
			Tipo: protocolo.FxCura, I: widI, X: clampU8(ef.X), Y: clampU8(ef.Y), V: clampU32Float(ef.V),
		})
	case "item":
		return append(dst, protocolo.FX{
			Tipo: protocolo.FxItem, I: widI, X: clampU8(ef.X), Y: clampU8(ef.Y), ItemIdx: cat.ItemIdx(ef.T), Q: clampU32Int(ef.Q),
		})
	case "nivel":
		pIdx, _ := cat.PericiaIdx(ef.P)
		return append(dst, protocolo.FX{
			Tipo: protocolo.FxNivel, I: widI, X: clampU8(ef.X), Y: clampU8(ef.Y), PericiaIdx: pIdx, N: clampU8(ef.N),
		})
	case "conquista":
		return append(dst, protocolo.FX{
			Tipo: protocolo.FxConquista, I: widI, X: clampU8(ef.X), Y: clampU8(ef.Y),
		})
	case "fala":
		return append(dst, protocolo.FX{
			Tipo: protocolo.FxFala, I: widI, X: clampU8(ef.X), Y: clampU8(ef.Y), S: truncarUTF8(ef.S, protocolo.MaxString),
		})
	case "sussurro":
		return append(dst, protocolo.FX{
			Tipo: protocolo.FxSussurro, X: clampU8(ef.X), Y: clampU8(ef.Y), S: truncarUTF8(ef.S, protocolo.MaxString),
		})
	case "ponto":
		return append(dst, protocolo.FX{
			Tipo: protocolo.FxPonto, X: clampU8(ef.X), Y: clampU8(ef.Y),
		})
	case "pensar":
		return append(dst, protocolo.FX{
			Tipo: protocolo.FxPensar, I: widI, S: truncarUTF8(ef.S, protocolo.MaxString),
		})
	case "pose":
		return append(dst, protocolo.FX{
			Tipo: protocolo.FxPose, I: widI, S: truncarUTF8(ef.P, protocolo.MaxNome), Ms: clampU16Int64(ef.MS),
		})
	case "abrigo":
		return append(dst, protocolo.FX{
			Tipo: protocolo.FxAbrigo, I: widI, R: clampU8(ef.R), Ms: clampU16Int64(ef.MS),
		})
	case "brasa":
		return append(dst, protocolo.FX{
			Tipo: protocolo.FxBrasa, X: clampU8(ef.X), Y: clampU8(ef.Y), Ms: clampU16Int64(ef.MS),
		})
	case "pedra":
		return append(dst, protocolo.FX{
			Tipo: protocolo.FxPedraBatch, Ms: clampU16Int64(ef.MS), Pontos: []protocolo.Ponto{{X: clampU8(ef.X), Y: clampU8(ef.Y)}},
		})
	case "pedra_batch":
		ms := clampU16Int64(ef.MS)
		for ini := 0; ini < len(ef.Pedras); ini += 255 {
			fim := ini + 255
			if fim > len(ef.Pedras) {
				fim = len(ef.Pedras)
			}
			pts := make([]protocolo.Ponto, 0, fim-ini)
			for _, pt := range ef.Pedras[ini:fim] {
				pts = append(pts, protocolo.Ponto{X: clampU8(pt[0]), Y: clampU8(pt[1])})
			}
			dst = append(dst, protocolo.FX{Tipo: protocolo.FxPedraBatch, Ms: ms, Pontos: pts})
		}
		return dst
	case "morte":
		return append(dst, protocolo.FX{
			Tipo: protocolo.FxMorte, I: widI, X: clampU8(ef.X), Y: clampU8(ef.Y), CriaturaIdx: cat.CriaturaIdx(ef.T),
		})
	case "queda":
		return append(dst, protocolo.FX{
			Tipo: protocolo.FxQueda, I: widI, X: clampU8(ef.X), Y: clampU8(ef.Y),
		})
	}
	return dst
}

func grupoVitalsIguais(a, b []protocolo.GrupoMembroVital) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func formatarPublicoSnap(e *jogo.EntidadeSnap, lk *jogo.LookSnap) string {
	switch e.Classe {
	case jogo.ClasseRecurso:
		g := 0
		if e.Cargas > 0 {
			g = 1
		}
		b, _ := json.Marshal(struct {
			I string `json:"i"`
			K string `json:"k"`
			T string `json:"t"`
			X int    `json:"x"`
			Y int    `json:"y"`
			G int    `json:"g"`
		}{I: e.ID, K: "r", T: e.Tipo, X: e.X, Y: e.Y, G: g})
		return string(b)
	case jogo.ClasseCriatura:
		ev := int(e.Evento)
		b, _ := json.Marshal(struct {
			I  string  `json:"i"`
			K  string  `json:"k"`
			T  string  `json:"t"`
			X  int     `json:"x"`
			Y  int     `json:"y"`
			D  int     `json:"d"`
			V  float64 `json:"v"`
			M  float64 `json:"m"`
			EV int     `json:"ev,omitempty"`
		}{I: e.ID, K: "c", T: e.Tipo, X: e.X, Y: e.Y, D: e.Dur, V: e.Vida, M: e.VidaMax, EV: ev})
		return string(b)
	default:
		nome := ""
		var ap [10]int
		var eq [2]string
		var pat *int
		if lk != nil {
			nome = lk.Nome
			for i := 0; i < 10; i++ {
				ap[i] = int(lk.Aparencia[i])
			}
			eq = [2]string{lk.Arma, lk.Armadura}
			if lk.Patente >= 0 {
				pVal := int(lk.Patente)
				pat = &pVal
			}
		}
		b, _ := json.Marshal(struct {
			I string    `json:"i"`
			K string    `json:"k"`
			N string    `json:"n"`
			X int       `json:"x"`
			Y int       `json:"y"`
			D int       `json:"d"`
			V float64   `json:"v"`
			M float64   `json:"m"`
			L int       `json:"l"`
			R *int      `json:"r"`
			C string    `json:"c"`
			A [10]int   `json:"a"`
			Q [2]string `json:"q"`
			Z string    `json:"z"`
		}{
			I: e.ID, K: "j", N: nome, X: e.X, Y: e.Y, D: e.Dur,
			V: e.Vida, M: e.VidaMax, L: e.NivelCombate, R: pat,
			C: e.Controle, A: ap, Q: eq, Z: e.Acao,
		})
		return string(b)
	}
}

func durPara10(durMs int) uint8 {
	if durMs <= 0 {
		return 0
	}
	v := (durMs + 5) / 10
	if v > 255 {
		return 255
	}
	return uint8(v)
}

func clampU8(v int) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v)
}

func clampU16Int64(v int64) uint16 {
	if v <= 0 {
		return 0
	}
	if v >= math.MaxUint16 {
		return math.MaxUint16
	}
	return uint16(v)
}

func clampU32Int(v int) uint32 {
	if v <= 0 {
		return 0
	}
	return uint32(v)
}

func clampU32Int64(v int64) uint32 {
	if v <= 0 {
		return 0
	}
	if v >= math.MaxUint32 {
		return math.MaxUint32
	}
	return uint32(v)
}

func clampU32Float(v float64) uint32 {
	if v <= 0 || math.IsNaN(v) {
		return 0
	}
	r := math.Round(v)
	if r >= math.MaxUint32 {
		return math.MaxUint32
	}
	return uint32(r)
}

func truncarUTF8(s string, maxBytes int) string {
	if len(s) <= maxBytes && utf8.ValidString(s) {
		return s
	}
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, "")
	}
	if len(s) <= maxBytes {
		return s
	}
	n := maxBytes
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

func absDiff(a, b int) int {
	if a > b {
		return a - b
	}
	return b - a
}

func mapasInt64Iguais(a, b map[string]int64) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil || len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if bv, ok := b[k]; !ok || bv != v {
			return false
		}
	}
	return true
}
