// Pacote protocolo implementa o Vale Wire Protocol (VEP-v2):
// codec binário compacto para o hot-path (OP_TICK / OP_KEYFRAME / controles)
// e envelope JSON versionado com deflate-raw seletivo (>= 1024 B) para o cold-path.
//
// Espelho bit-a-bit de web/protocolo.js, sem dependências externas (apenas stdlib Go).
package protocolo

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"math"
	"sort"
	"strconv"
	"sync"
	"unicode/utf8"
)

const (
	VersaoProto      uint8  = 2
	SchemaID                = "vep-v2.2"
	SubprotocoloV2          = "vale-v2"
	SubprotocoloV1          = "vale-v1"
	LimiarCompressao        = 1024
	SemIndice        uint16 = 0xFFFF
	SemPatente       uint8  = 0xFF
	SemPrevPiso      uint8  = 0xFF
	DesgasteRemover  uint16 = 0xFFFF

	MaxArray  = 4096
	MaxString = 2048
	MaxNome   = 64
	MaxFrame  = 1 << 20 // 1 MiB
	MaxNumID  = 0x1FFFFFFF
)

// Bits do Byte 0 do cabeçalho: [ver:3][comp:1][has_seq:1][urgent:1][reserved:2].
const (
	FlagVerMask uint8 = 0x07
	FlagComp    uint8 = 0x08
	FlagHasSeq  uint8 = 0x10
	FlagUrgent  uint8 = 0x20
)

// Opcodes (Byte 1).
const (
	OpHelloC     uint8 = 0x01
	OpHelloS     uint8 = 0x02
	OpTick       uint8 = 0x03
	OpKeyframe   uint8 = 0x04
	OpResync     uint8 = 0x05
	OpVisibility uint8 = 0x06
	OpViewport   uint8 = 0x07
	OpJSONCold   uint8 = 0x10
)

// Seções de OP_TICK / OP_KEYFRAME (prefixadas por [sec_id:u8][byte_len:uvarint]).
const (
	SecRemoves       uint8 = 0x01
	SecPlayerMeta    uint8 = 0x02
	SecSpawns        uint8 = 0x03
	SecDeltas        uint8 = 0x04
	SecFX            uint8 = 0x05
	SecCam           uint8 = 0x06
	SecEuHot         uint8 = 0x07
	SecGrupoVitals   uint8 = 0x08
	SecProgressoTick uint8 = 0x09
)

// Prefixos de WireID (3 bits baixos): (kind3 & 0x7) | (num << 3).
const (
	KindNone     uint8 = 0
	KindJogador  uint8 = 1 // 'j'
	KindCriatura uint8 = 2 // 'c'
	KindRecurso  uint8 = 3 // 'r'
	KindEvento   uint8 = 4 // 'e'
	KindChao     uint8 = 5 // 's'
)

// Tipos de spawn em SecSpawns.
const (
	SpawnJogador  uint8 = 1
	SpawnCriatura uint8 = 2
	SpawnRecurso  uint8 = 3
)

// Máscara de campos em SecDeltas.
const (
	DeltaPos          uint8 = 0x01
	DeltaVida         uint8 = 0x02
	DeltaVidaMaxNivel uint8 = 0x04
	DeltaAcaoControle uint8 = 0x08
	DeltaCargas       uint8 = 0x10
	DeltaLookVer      uint8 = 0x20
	DeltaHasExt       uint8 = 0x80
)

// Máscara de campos em SecEuHot (uint16 LE).
const (
	EuVida      uint16 = 0x0001
	EuOuro      uint16 = 0x0002
	EuXP        uint16 = 0x0004
	EuInv       uint16 = 0x0008
	EuDesgaste  uint16 = 0x0010
	EuChao      uint16 = 0x0020
	EuAlvo      uint16 = 0x0040
	EuProgresso uint16 = 0x0080
	EuFlags     uint16 = 0x0100
	EuHasExt    uint16 = 0x8000
)

// Bits de EuHot.Flags.
const (
	EuFlagCaido      uint8 = 0x01
	EuFlagVeneno     uint8 = 0x02
	EuFlagFuga       uint8 = 0x04
	EuFlagAssumido   uint8 = 0x08
	EuFlagAgente     uint8 = 0x10
	EuFlagAgenteVivo uint8 = 0x20
	EuFlagGuarda     uint8 = 0x40
)

// Tipos de efeito em SecFX (todos os 18 tipos do jogo).
const (
	FxDano       uint8 = 0
	FxVeneno     uint8 = 1
	FxAviso      uint8 = 2
	FxTiro       uint8 = 3
	FxCura       uint8 = 4
	FxItem       uint8 = 5
	FxNivel      uint8 = 6
	FxConquista  uint8 = 7
	FxFala       uint8 = 8
	FxSussurro   uint8 = 9
	FxPonto      uint8 = 10
	FxPensar     uint8 = 11
	FxPose       uint8 = 12
	FxAbrigo     uint8 = 13
	FxBrasa      uint8 = 14
	FxPedraBatch uint8 = 15
	FxMorte      uint8 = 16
	FxQueda      uint8 = 17
)

// Motivos de OP_RESYNC.
const (
	ResyncSeqGap     uint8 = 1
	ResyncUnknownEnt uint8 = 2
	ResyncDecodeErr  uint8 = 3
	ResyncTabResume  uint8 = 4
)

// Flags auxiliares.
const (
	SpawnFlagEvento  uint8 = 0x01
	SpawnFlagDesafio uint8 = 0x02
	GrupoHasStats    uint8 = 0x01
	ProgInativo      uint8 = 0
	ProgPausado      uint8 = 128
)

var (
	// SchemaHash é o FNV-1a 32-bit canônico de SchemaID (idêntico a SCHEMA_HASH em web/protocolo.js).
	SchemaHash = FNV32a([]byte(SchemaID))

	AcoesPadrao      = []string{"", "corte", "mineracao", "pesca", "coleta", "oficio"}
	ControlesPadrao  = []string{"h", "r", "a", "m"}
	AtividadesPadrao = []string{
		"andando", "coletando", "lutando", "fabricando", "descansando",
		"guardando", "reabastecendo", "esperando", "recuando", "caido", "pausado",
	}

	ErrVersao    = errors.New("protocolo: versao invalida")
	ErrTruncado  = errors.New("protocolo: buffer truncado")
	ErrLimite    = errors.New("protocolo: limite excedido")
	ErrUTF8      = errors.New("protocolo: utf-8 invalido")
	ErrOpcode    = errors.New("protocolo: opcode desconhecido")
	ErrWireID    = errors.New("protocolo: wireId invalido")
	ErrAparencia = errors.New("protocolo: aparencia fora do intervalo 0..15")
	ErrComprimir = errors.New("protocolo: erro de compressao deflate-raw")
)

// FNV32a calcula o hash FNV-1a de 32 bits.
func FNV32a(b []byte) uint32 {
	h := fnv.New32a()
	_, _ = h.Write(b)
	return h.Sum32()
}

// ParseWireID converte um ID canônico ("j42", "c0", "r10", "e7", "s3") em WireID uint32.
// String vazia devolve (0, true). IDs não-numéricos devolvem (0, false).
func ParseWireID(id string) (uint32, bool) {
	if id == "" {
		return 0, true
	}
	if len(id) < 2 {
		return 0, false
	}
	var kind uint8
	switch id[0] {
	case 'j':
		kind = KindJogador
	case 'c':
		kind = KindCriatura
	case 'r':
		kind = KindRecurso
	case 'e':
		kind = KindEvento
	case 's':
		kind = KindChao
	default:
		return 0, false
	}
	n, err := strconv.ParseUint(id[1:], 10, 32)
	if err != nil || n > MaxNumID {
		return 0, false
	}
	return uint32(kind) | uint32(n<<3), true
}

// FormatWireID reconstrói o ID canônico em string ("j42", "e7", "s3"). 0 devolve "".
func FormatWireID(w uint32) string {
	if w == 0 {
		return ""
	}
	var pref string
	switch uint8(w & 0x7) {
	case KindJogador:
		pref = "j"
	case KindCriatura:
		pref = "c"
	case KindRecurso:
		pref = "r"
	case KindEvento:
		pref = "e"
	case KindChao:
		pref = "s"
	default:
		return ""
	}
	return pref + strconv.FormatUint(uint64(w>>3), 10)
}

// EmpacotarAparencia compacta 10 inteiros (0..15) em 5 bytes (nibbles LSB-first).
func EmpacotarAparencia(a [10]uint8) ([5]byte, error) {
	var out [5]byte
	for i := 0; i < 10; i++ {
		if a[i] > 15 {
			return out, ErrAparencia
		}
	}
	out[0] = (a[0] & 0x0F) | ((a[1] & 0x0F) << 4)
	out[1] = (a[2] & 0x0F) | ((a[3] & 0x0F) << 4)
	out[2] = (a[4] & 0x0F) | ((a[5] & 0x0F) << 4)
	out[3] = (a[6] & 0x0F) | ((a[7] & 0x0F) << 4)
	out[4] = (a[8] & 0x0F) | ((a[9] & 0x0F) << 4)
	return out, nil
}

// DesempacotarAparencia reconstrói os 10 inteiros (0..15) a partir de 5 bytes.
func DesempacotarAparencia(b [5]byte) [10]uint8 {
	return [10]uint8{
		b[0] & 0x0F, (b[0] >> 4) & 0x0F,
		b[1] & 0x0F, (b[1] >> 4) & 0x0F,
		b[2] & 0x0F, (b[2] >> 4) & 0x0F,
		b[3] & 0x0F, (b[3] >> 4) & 0x0F,
		b[4] & 0x0F, (b[4] >> 4) & 0x0F,
	}
}

// DesgasteParaU16 converte desgaste float64 (0..100) para centésimos uint16.
func DesgasteParaU16(v float64) uint16 {
	if v <= 0 {
		return 0
	}
	n := math.Round(v * 100)
	if n >= float64(DesgasteRemover-1) {
		return DesgasteRemover - 1
	}
	return uint16(n)
}

// U16ParaDesgaste converte centésimos uint16 para float64.
func U16ParaDesgaste(v uint16) float64 {
	return float64(v) / 100.0
}

// Catalogo guarda tabelas ordenadas deterministicamente para interning de strings.
type Catalogo struct {
	Itens         []string
	Criaturas     []string
	Recursos      []string
	Pericias      []string
	PericiasNomes []string
	Acoes         []string
	Controles     []string
	Atividades    []string
	MundoHash     string

	itemIdx      map[string]uint16
	criaturaIdx  map[string]uint16
	recursoIdx   map[string]uint16
	periciaIdx   map[string]uint8
	acaoIdx      map[string]uint8
	controleIdx  map[string]uint8
	atividadeIdx map[string]uint8
}

// NovoCatalogo cria tabelas determinísticas (ordem ASCII/UTF-8 crescente, sem duplicatas)
// para itens, criaturas (incluindo eventos e covil), recursos e perícias, e calcula MundoHash.
func NovoCatalogo(itens, criaturas, recursos []string, pericias map[string]string) *Catalogo {
	cat := &Catalogo{
		Itens:        dedupOrdenar(itens),
		Criaturas:    dedupOrdenar(criaturas),
		Recursos:     dedupOrdenar(recursos),
		Acoes:        append([]string(nil), AcoesPadrao...),
		Controles:    append([]string(nil), ControlesPadrao...),
		Atividades:   append([]string(nil), AtividadesPadrao...),
		itemIdx:      make(map[string]uint16, len(itens)),
		criaturaIdx:  make(map[string]uint16, len(criaturas)),
		recursoIdx:   make(map[string]uint16, len(recursos)),
		periciaIdx:   make(map[string]uint8, len(pericias)*2),
		acaoIdx:      make(map[string]uint8, len(AcoesPadrao)),
		controleIdx:  make(map[string]uint8, len(ControlesPadrao)),
		atividadeIdx: make(map[string]uint8, len(AtividadesPadrao)),
	}
	pKeys := make([]string, 0, len(pericias))
	for k := range pericias {
		pKeys = append(pKeys, k)
	}
	sort.Strings(pKeys)
	cat.Pericias = pKeys
	cat.PericiasNomes = make([]string, len(pKeys))
	for i, k := range pKeys {
		nome := pericias[k]
		if nome == "" {
			nome = k
		}
		cat.PericiasNomes[i] = nome
		cat.periciaIdx[k] = uint8(i)
		cat.periciaIdx[nome] = uint8(i)
	}
	for i, s := range cat.Itens {
		cat.itemIdx[s] = uint16(i)
	}
	for i, s := range cat.Criaturas {
		cat.criaturaIdx[s] = uint16(i)
	}
	for i, s := range cat.Recursos {
		cat.recursoIdx[s] = uint16(i)
	}
	for i, s := range cat.Acoes {
		cat.acaoIdx[s] = uint8(i)
	}
	for i, s := range cat.Controles {
		cat.controleIdx[s] = uint8(i)
	}
	for i, s := range cat.Atividades {
		cat.atividadeIdx[s] = uint8(i)
	}

	h := sha256.New()
	escreverLista := func(xs []string) {
		for _, s := range xs {
			_, _ = h.Write([]byte(s))
			_, _ = h.Write([]byte{0})
		}
		_, _ = h.Write([]byte{'\n'})
	}
	escreverLista(cat.Itens)
	escreverLista(cat.Criaturas)
	escreverLista(cat.Recursos)
	escreverLista(cat.Pericias)
	cat.MundoHash = hex.EncodeToString(h.Sum(nil)[:8])
	return cat
}

func dedupOrdenar(in []string) []string {
	if len(in) == 0 {
		return []string{}
	}
	cp := make([]string, len(in))
	copy(cp, in)
	sort.Strings(cp)
	out := cp[:0]
	for _, s := range cp {
		if len(out) == 0 || out[len(out)-1] != s {
			out = append(out, s)
		}
	}
	return out
}

func (c *Catalogo) ItemIdx(nome string) uint16 {
	if nome == "" {
		return SemIndice
	}
	if i, ok := c.itemIdx[nome]; ok {
		return i
	}
	return SemIndice
}

func (c *Catalogo) ItemNome(idx uint16) string {
	if idx == SemIndice || int(idx) >= len(c.Itens) {
		return ""
	}
	return c.Itens[idx]
}

func (c *Catalogo) CriaturaIdx(nome string) uint16 {
	if i, ok := c.criaturaIdx[nome]; ok {
		return i
	}
	return SemIndice
}

func (c *Catalogo) CriaturaNome(idx uint16) string {
	if idx == SemIndice || int(idx) >= len(c.Criaturas) {
		return ""
	}
	return c.Criaturas[idx]
}

func (c *Catalogo) RecursoIdx(nome string) uint16 {
	if i, ok := c.recursoIdx[nome]; ok {
		return i
	}
	return SemIndice
}

func (c *Catalogo) RecursoNome(idx uint16) string {
	if idx == SemIndice || int(idx) >= len(c.Recursos) {
		return ""
	}
	return c.Recursos[idx]
}

func (c *Catalogo) PericiaIdx(chaveOuNome string) (uint8, bool) {
	i, ok := c.periciaIdx[chaveOuNome]
	return i, ok
}

func (c *Catalogo) AcaoIdx(acao string) uint8 {
	return c.acaoIdx[acao]
}

func (c *Catalogo) ControleIdx(ctrl string) uint8 {
	return c.controleIdx[ctrl]
}

func (c *Catalogo) AtividadeAtivo(situacao, atividade string) uint8 {
	if situacao == "" {
		return ProgInativo
	}
	if situacao == "pausado" {
		return ProgPausado
	}
	if idx, ok := c.atividadeIdx[atividade]; ok {
		return idx + 1
	}
	return 1
}

// ===== Tipos de mensagem ====================================================

type Cabecalho struct {
	Versao uint8
	Comp   bool
	HasSeq bool
	Urgent bool
	Opcode uint8
	Epoch  uint16
	Seq    uint16
}

type HelloC struct {
	ProtoVer   int    `json:"protoVer"`
	SchemaHash uint32 `json:"schemaHash"`
	MundoHash  string `json:"mundoHash"`
	Caps       uint32 `json:"caps,omitempty"`
	Rx         uint8  `json:"rx,omitempty"`
	Ry         uint8  `json:"ry,omitempty"`
	Hidden     bool   `json:"hidden,omitempty"`
}

type HelloS struct {
	ProtoVer     int    `json:"protoVer"`
	SchemaHash   uint32 `json:"schemaHash"`
	MundoHash    string `json:"mundoHash"`
	Versao       string `json:"versao"`
	Caps         uint32 `json:"caps,omitempty"`
	Conquistas   bool   `json:"conquistas,omitempty"`
	EventosAtivo bool   `json:"eventosAtivo,omitempty"`
	CovilAtivo   bool   `json:"covilAtivo,omitempty"`
	FolegoAtivo  bool   `json:"folegoAtivo,omitempty"`
	DadosURL      string `json:"dadosUrl,omitempty"`
	MapaURL       string `json:"mapaUrl,omitempty"`
	MapaBlocosURL string `json:"mapaBlocosUrl,omitempty"`
	Epoch         uint16 `json:"epoch"`
	TickHz       uint8  `json:"tickHz"`
	RoomID       uint32 `json:"roomId,omitempty"`
}

type PlayerMeta struct {
	ID           uint32
	LookVer      uint16
	Nome         string
	Aparencia    [10]uint8
	Arma         uint16
	Armadura     uint16
	Patente      uint8 // SemPatente (0xFF) = null
	NivelCombate uint8
	VidaMax      uint32
	Controle     uint8
}

type Spawn struct {
	Kind    uint8 // SpawnJogador, SpawnCriatura, SpawnRecurso
	ID      uint32
	LookVer uint16
	TipoIdx uint16
	X       uint8
	Y       uint8
	Dur10   uint8 // dur = Dur10 * 10 ms
	Vida    uint32
	VidaMax uint32
	Acao    uint8
	Flags   uint8 // bit0 = ev (criatura)
	Cargas  uint8 // recurso
}

type Delta struct {
	ID           uint32
	Mask         uint8
	X            uint8
	Y            uint8
	Dur10        uint8
	Vida         uint32
	VidaMax      uint32
	NivelCombate uint8
	Acao         uint8
	Controle     uint8
	Cargas       uint8
	LookVer      uint16
	Ext          []byte
}

type Ponto struct {
	X uint8
	Y uint8
}

type FX struct {
	Tipo        uint8
	I           uint32
	De          uint32
	X           uint8
	Y           uint8
	DeX         uint8
	DeY         uint8
	R           uint8
	V           uint32
	Q           uint32
	ItemIdx     uint16
	CriaturaIdx uint16
	PericiaIdx  uint8
	N           uint8
	Ms          uint16
	S           string
	Pontos      []Ponto
}

type Cam struct {
	X uint8
	Y uint8
}

type XPDelta struct {
	PericiaIdx uint8
	Val        uint64
}

type InvDelta struct {
	ItemIdx uint16
	Qtd     uint32 // 0 = remover chave
}

type DesgasteDelta struct {
	ItemIdx uint16
	Val100  uint16 // DesgasteRemover (0xFFFF) = remover chave
}

type ChaoItem struct {
	ID      uint32
	X       uint8
	Y       uint8
	ItemIdx uint16
	N       uint32
	Resta   uint32
}

type EuHot struct {
	DirtyMask uint16
	Vida      uint32
	VidaMax   uint32
	Ouro      uint64
	XP        []XPDelta
	Inv       []InvDelta
	Desgaste  []DesgasteDelta
	Chao      []ChaoItem
	Alvo      uint32
	ProgAtivo bool
	ProgResta uint32
	ProgDur   uint32
	Flags     uint8
	Ext       []byte
}

type GrupoMembroVital struct {
	ID      uint32
	Ctrl    uint8
	Flags   uint8 // GrupoHasStats
	Vida    uint32
	VidaMax uint32
	Nivel   uint8
	X       uint8
	Y       uint8
}

type ProgressoTick struct {
	Ativo            uint8 // 0=inativo, 1..11=rodando+atividade, 128=pausado
	Voltas           uint32
	Volta            uint32
	PassosConcluidos uint32
	PassosTotal      uint32
	AtivoSeg         uint32
	FaltaPasso       string
	FaltaPlano       string
	PassoFeito       uint32
	PassoQtd         uint32
	PrevSeg          uint32
	PrevPiso         uint8 // 0=false, 1=true, 0xFF=null
}

type TickFrame struct {
	Epoch          uint16
	Seq            uint16
	Urgent         bool
	IsKeyframe     bool
	RoomID         uint32
	Removes        []uint32
	PlayerMetas    []PlayerMeta
	Spawns         []Spawn
	Deltas         []Delta
	FX             []FX
	Cam            *Cam
	EuHot          *EuHot
	GrupoVitals    []GrupoMembroVital
	HasGrupoVitals bool
	Progresso      *ProgressoTick
}

type ResyncMsg struct {
	Epoch  uint16
	Seq    uint16
	Reason uint8
}

type VisibilityMsg struct {
	Hidden bool
}

type ViewportMsg struct {
	Rx uint8
	Ry uint8
}

type FrameDecodificado struct {
	Cab        Cabecalho
	HelloC     *HelloC
	HelloS     *HelloS
	Tick       *TickFrame
	Resync     *ResyncMsg
	Visibility *VisibilityMsg
	Viewport   *ViewportMsg
	JSONCold   json.RawMessage
}

// ===== Pool de buffers internos (zero data race: retorno sempre copiado) ====

var scratchPool = sync.Pool{
	New: func() any {
		b := make([]byte, 0, 1024)
		return &b
	},
}

func pegarScratch() *[]byte {
	p := scratchPool.Get().(*[]byte)
	*p = (*p)[:0]
	return p
}

func devolverScratch(p *[]byte) {
	if cap(*p) <= 64*1024 {
		*p = (*p)[:0]
		scratchPool.Put(p)
	}
}

func clonar(b []byte) []byte {
	out := make([]byte, len(b))
	copy(out, b)
	return out
}

// ===== Compressão RFC 1951 deflate-raw ======================================

func comprimirSeCompensar(raw []byte) ([]byte, bool, error) {
	if len(raw) < LimiarCompressao {
		return raw, false, nil
	}
	var buf bytes.Buffer
	buf.Grow(len(raw) / 2)
	w, err := flate.NewWriter(&buf, flate.BestSpeed)
	if err != nil {
		return nil, false, fmt.Errorf("%w: %v", ErrComprimir, err)
	}
	if _, err := w.Write(raw); err != nil {
		_ = w.Close()
		return nil, false, fmt.Errorf("%w: %v", ErrComprimir, err)
	}
	if err := w.Close(); err != nil {
		return nil, false, fmt.Errorf("%w: %v", ErrComprimir, err)
	}
	comp := buf.Bytes()
	if len(comp) < len(raw) {
		return comp, true, nil
	}
	return raw, false, nil
}

func descomprimirRaw(comp []byte) ([]byte, error) {
	r := flate.NewReader(bytes.NewReader(comp))
	defer r.Close()
	out, err := io.ReadAll(io.LimitReader(r, MaxFrame+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrComprimir, err)
	}
	if len(out) > MaxFrame {
		return nil, ErrLimite
	}
	return out, nil
}

// ===== Helpers de escrita/leitura binária ===================================

func appendU16(b []byte, v uint16) []byte {
	return binary.LittleEndian.AppendUint16(b, v)
}

func appendU32(b []byte, v uint32) []byte {
	return binary.LittleEndian.AppendUint32(b, v)
}

func appendUvarint(b []byte, v uint64) []byte {
	return binary.AppendUvarint(b, v)
}

func appendStr(b []byte, s string, maxLen int) ([]byte, error) {
	if len(s) > maxLen {
		return nil, ErrLimite
	}
	if !utf8.ValidString(s) {
		return nil, ErrUTF8
	}
	b = appendUvarint(b, uint64(len(s)))
	return append(b, s...), nil
}

func appendSecao(dst []byte, secID uint8, corpo []byte) []byte {
	dst = append(dst, secID)
	dst = appendUvarint(dst, uint64(len(corpo)))
	return append(dst, corpo...)
}

type leitor struct {
	b   []byte
	pos int
}

func (l *leitor) resto() int { return len(l.b) - l.pos }

func (l *leitor) u8() (uint8, error) {
	if l.pos >= len(l.b) {
		return 0, ErrTruncado
	}
	v := l.b[l.pos]
	l.pos++
	return v, nil
}

func (l *leitor) u16() (uint16, error) {
	if l.pos+2 > len(l.b) {
		return 0, ErrTruncado
	}
	v := binary.LittleEndian.Uint16(l.b[l.pos : l.pos+2])
	l.pos += 2
	return v, nil
}

func (l *leitor) u32() (uint32, error) {
	if l.pos+4 > len(l.b) {
		return 0, ErrTruncado
	}
	v := binary.LittleEndian.Uint32(l.b[l.pos : l.pos+4])
	l.pos += 4
	return v, nil
}

func (l *leitor) uvarint() (uint64, error) {
	v, n := binary.Uvarint(l.b[l.pos:])
	if n == 0 {
		return 0, ErrTruncado
	}
	if n < 0 {
		return 0, ErrLimite
	}
	l.pos += n
	return v, nil
}

func (l *leitor) uvarint32() (uint32, error) {
	v, err := l.uvarint()
	if err != nil {
		return 0, err
	}
	if v > math.MaxUint32 {
		return 0, ErrLimite
	}
	return uint32(v), nil
}

func (l *leitor) count(max int) (int, error) {
	v, err := l.uvarint()
	if err != nil {
		return 0, err
	}
	if v > uint64(max) {
		return 0, ErrLimite
	}
	return int(v), nil
}

func (l *leitor) bytesN(n int) ([]byte, error) {
	if n < 0 || l.pos+n > len(l.b) {
		return nil, ErrTruncado
	}
	s := l.b[l.pos : l.pos+n]
	l.pos += n
	return s, nil
}

func (l *leitor) str(maxLen int) (string, error) {
	n, err := l.count(maxLen)
	if err != nil {
		return "", err
	}
	raw, err := l.bytesN(n)
	if err != nil {
		return "", err
	}
	if !utf8.Valid(raw) {
		return "", ErrUTF8
	}
	return string(raw), nil
}

func montarByte0(comp, hasSeq, urgent bool) uint8 {
	b := VersaoProto & FlagVerMask
	if comp {
		b |= FlagComp
	}
	if hasSeq {
		b |= FlagHasSeq
	}
	if urgent {
		b |= FlagUrgent
	}
	return b
}

// ===== Codificadores ========================================================

func codificarEnvelopeJSON(op uint8, raw []byte, tentarComp bool) ([]byte, error) {
	if len(raw) > MaxFrame {
		return nil, ErrLimite
	}
	payload := raw
	comp := false
	if tentarComp {
		var err error
		payload, comp, err = comprimirSeCompensar(raw)
		if err != nil {
			return nil, err
		}
	}
	out := make([]byte, 2+len(payload))
	out[0] = montarByte0(comp, false, false)
	out[1] = op
	copy(out[2:], payload)
	return out, nil
}

func CodificarHelloC(h HelloC) ([]byte, error) {
	raw, err := json.Marshal(h)
	if err != nil {
		return nil, err
	}
	return codificarEnvelopeJSON(OpHelloC, raw, true)
}

func CodificarHelloS(h HelloS) ([]byte, error) {
	raw, err := json.Marshal(h)
	if err != nil {
		return nil, err
	}
	return codificarEnvelopeJSON(OpHelloS, raw, true)
}

func CodificarJSONCold(raw []byte) ([]byte, error) {
	return codificarEnvelopeJSON(OpJSONCold, raw, true)
}

func CodificarJSONColdSemComp(raw []byte) ([]byte, error) {
	return codificarEnvelopeJSON(OpJSONCold, raw, false)
}

func CodificarResync(r ResyncMsg) []byte {
	out := make([]byte, 7)
	out[0] = montarByte0(false, false, false)
	out[1] = OpResync
	binary.LittleEndian.PutUint16(out[2:4], r.Epoch)
	binary.LittleEndian.PutUint16(out[4:6], r.Seq)
	out[6] = r.Reason
	return out
}

func CodificarVisibility(hidden bool) []byte {
	var h uint8
	if hidden {
		h = 1
	}
	return []byte{montarByte0(false, false, false), OpVisibility, h}
}

func CodificarViewport(rx, ry uint8) []byte {
	return []byte{montarByte0(false, false, false), OpViewport, rx, ry}
}

// CodificarTick codifica OP_TICK ou OP_KEYFRAME (quando f.IsKeyframe == true).
func CodificarTick(f *TickFrame) ([]byte, error) {
	if f == nil {
		return nil, errors.New("protocolo: TickFrame nil")
	}
	bp := pegarScratch()
	defer devolverScratch(bp)
	sp := pegarScratch()
	defer devolverScratch(sp)

	body := *bp
	sec := *sp

	if f.IsKeyframe {
		body = appendU32(body, f.RoomID)
	}

	if len(f.Removes) > 0 {
		if len(f.Removes) > MaxArray {
			return nil, ErrLimite
		}
		sec = sec[:0]
		sec = appendUvarint(sec, uint64(len(f.Removes)))
		for _, id := range f.Removes {
			sec = appendUvarint(sec, uint64(id))
		}
		body = appendSecao(body, SecRemoves, sec)
	}

	if len(f.PlayerMetas) > 0 {
		if len(f.PlayerMetas) > MaxArray {
			return nil, ErrLimite
		}
		sec = sec[:0]
		sec = appendUvarint(sec, uint64(len(f.PlayerMetas)))
		for i := range f.PlayerMetas {
			m := &f.PlayerMetas[i]
			sec = appendUvarint(sec, uint64(m.ID))
			sec = appendU16(sec, m.LookVer)
			var err error
			sec, err = appendStr(sec, m.Nome, MaxNome)
			if err != nil {
				return nil, err
			}
			ap, err := EmpacotarAparencia(m.Aparencia)
			if err != nil {
				return nil, err
			}
			sec = append(sec, ap[:]...)
			sec = appendU16(sec, m.Arma)
			sec = appendU16(sec, m.Armadura)
			sec = append(sec, m.Patente, m.NivelCombate)
			sec = appendUvarint(sec, uint64(m.VidaMax))
			sec = append(sec, m.Controle)
		}
		body = appendSecao(body, SecPlayerMeta, sec)
	}

	if len(f.Spawns) > 0 {
		if len(f.Spawns) > MaxArray {
			return nil, ErrLimite
		}
		sec = sec[:0]
		sec = appendUvarint(sec, uint64(len(f.Spawns)))
		for i := range f.Spawns {
			s := &f.Spawns[i]
			sec = append(sec, s.Kind)
			sec = appendUvarint(sec, uint64(s.ID))
			switch s.Kind {
			case SpawnJogador:
				sec = appendU16(sec, s.LookVer)
				sec = append(sec, s.X, s.Y, s.Dur10)
				sec = appendUvarint(sec, uint64(s.Vida))
				sec = append(sec, s.Acao)
			case SpawnCriatura:
				sec = appendU16(sec, s.TipoIdx)
				sec = append(sec, s.X, s.Y, s.Dur10)
				sec = appendUvarint(sec, uint64(s.Vida))
				sec = appendUvarint(sec, uint64(s.VidaMax))
				sec = append(sec, s.Flags)
			case SpawnRecurso:
				sec = appendU16(sec, s.TipoIdx)
				sec = append(sec, s.X, s.Y, s.Cargas)
			default:
				return nil, fmt.Errorf("protocolo: spawn kind invalido %d", s.Kind)
			}
		}
		body = appendSecao(body, SecSpawns, sec)
	}

	if len(f.Deltas) > 0 {
		if len(f.Deltas) > MaxArray {
			return nil, ErrLimite
		}
		sec = sec[:0]
		sec = appendUvarint(sec, uint64(len(f.Deltas)))
		for i := range f.Deltas {
			d := &f.Deltas[i]
			mask := d.Mask
			if len(d.Ext) > 0 {
				mask |= DeltaHasExt
			}
			sec = appendUvarint(sec, uint64(d.ID))
			sec = append(sec, mask)
			if mask&DeltaPos != 0 {
				sec = append(sec, d.X, d.Y, d.Dur10)
			}
			if mask&DeltaVida != 0 {
				sec = appendUvarint(sec, uint64(d.Vida))
			}
			if mask&DeltaVidaMaxNivel != 0 {
				sec = appendUvarint(sec, uint64(d.VidaMax))
				sec = append(sec, d.NivelCombate)
			}
			if mask&DeltaAcaoControle != 0 {
				sec = append(sec, d.Acao, d.Controle)
			}
			if mask&DeltaCargas != 0 {
				sec = append(sec, d.Cargas)
			}
			if mask&DeltaLookVer != 0 {
				sec = appendU16(sec, d.LookVer)
			}
			if mask&DeltaHasExt != 0 {
				if len(d.Ext) > MaxString {
					return nil, ErrLimite
				}
				sec = appendUvarint(sec, uint64(len(d.Ext)))
				sec = append(sec, d.Ext...)
			}
		}
		body = appendSecao(body, SecDeltas, sec)
	}

	if len(f.FX) > 0 {
		if len(f.FX) > MaxArray {
			return nil, ErrLimite
		}
		sec = sec[:0]
		sec = appendUvarint(sec, uint64(len(f.FX)))
		for i := range f.FX {
			x := &f.FX[i]
			sec = append(sec, x.Tipo)
			var err error
			switch x.Tipo {
			case FxDano:
				sec = appendUvarint(sec, uint64(x.I))
				sec = appendUvarint(sec, uint64(x.De))
				sec = append(sec, x.X, x.Y)
				sec = appendUvarint(sec, uint64(x.V))
			case FxVeneno:
				sec = appendUvarint(sec, uint64(x.I))
				sec = append(sec, x.X, x.Y)
				sec = appendUvarint(sec, uint64(x.V))
			case FxAviso:
				sec = appendUvarint(sec, uint64(x.I))
				sec = append(sec, x.X, x.Y, x.R)
				sec = appendU16(sec, x.Ms)
			case FxTiro:
				sec = append(sec, x.DeX, x.DeY, x.X, x.Y)
			case FxCura:
				sec = appendUvarint(sec, uint64(x.I))
				sec = append(sec, x.X, x.Y)
				sec = appendUvarint(sec, uint64(x.V))
			case FxItem:
				sec = appendUvarint(sec, uint64(x.I))
				sec = append(sec, x.X, x.Y)
				sec = appendU16(sec, x.ItemIdx)
				sec = appendUvarint(sec, uint64(x.Q))
			case FxNivel:
				sec = appendUvarint(sec, uint64(x.I))
				sec = append(sec, x.X, x.Y, x.PericiaIdx, x.N)
			case FxConquista:
				sec = appendUvarint(sec, uint64(x.I))
				sec = append(sec, x.X, x.Y)
			case FxFala:
				sec = appendUvarint(sec, uint64(x.I))
				sec = append(sec, x.X, x.Y)
				sec, err = appendStr(sec, x.S, MaxString)
			case FxSussurro:
				sec = append(sec, x.X, x.Y)
				sec, err = appendStr(sec, x.S, MaxString)
			case FxPonto:
				sec = append(sec, x.X, x.Y)
			case FxPensar:
				sec = appendUvarint(sec, uint64(x.I))
				sec, err = appendStr(sec, x.S, MaxString)
			case FxPose:
				sec = appendUvarint(sec, uint64(x.I))
				sec, err = appendStr(sec, x.S, MaxNome)
				if err == nil {
					sec = appendU16(sec, x.Ms)
				}
			case FxAbrigo:
				sec = appendUvarint(sec, uint64(x.I))
				sec = append(sec, x.R)
				sec = appendU16(sec, x.Ms)
			case FxBrasa:
				sec = append(sec, x.X, x.Y)
				sec = appendU16(sec, x.Ms)
			case FxPedraBatch:
				if len(x.Pontos) > 255 {
					return nil, ErrLimite
				}
				sec = appendU16(sec, x.Ms)
				sec = append(sec, uint8(len(x.Pontos)))
				for _, pt := range x.Pontos {
					sec = append(sec, pt.X, pt.Y)
				}
			case FxMorte:
				sec = appendUvarint(sec, uint64(x.I))
				sec = append(sec, x.X, x.Y)
				sec = appendU16(sec, x.CriaturaIdx)
			case FxQueda:
				sec = appendUvarint(sec, uint64(x.I))
				sec = append(sec, x.X, x.Y)
			default:
				return nil, fmt.Errorf("protocolo: fx tipo invalido %d", x.Tipo)
			}
			if err != nil {
				return nil, err
			}
		}
		body = appendSecao(body, SecFX, sec)
	}

	if f.Cam != nil {
		sec = sec[:0]
		sec = append(sec, f.Cam.X, f.Cam.Y)
		body = appendSecao(body, SecCam, sec)
	}

	if f.EuHot != nil {
		eh := f.EuHot
		mask := eh.DirtyMask
		if len(eh.Ext) > 0 {
			mask |= EuHasExt
		}
		sec = sec[:0]
		sec = appendU16(sec, mask)
		if mask&EuVida != 0 {
			sec = appendUvarint(sec, uint64(eh.Vida))
			sec = appendUvarint(sec, uint64(eh.VidaMax))
		}
		if mask&EuOuro != 0 {
			sec = appendUvarint(sec, eh.Ouro)
		}
		if mask&EuXP != 0 {
			if len(eh.XP) > MaxArray {
				return nil, ErrLimite
			}
			sec = appendUvarint(sec, uint64(len(eh.XP)))
			for _, x := range eh.XP {
				sec = append(sec, x.PericiaIdx)
				sec = appendUvarint(sec, x.Val)
			}
		}
		if mask&EuInv != 0 {
			if len(eh.Inv) > MaxArray {
				return nil, ErrLimite
			}
			sec = appendUvarint(sec, uint64(len(eh.Inv)))
			for _, iv := range eh.Inv {
				sec = appendU16(sec, iv.ItemIdx)
				sec = appendUvarint(sec, uint64(iv.Qtd))
			}
		}
		if mask&EuDesgaste != 0 {
			if len(eh.Desgaste) > MaxArray {
				return nil, ErrLimite
			}
			sec = appendUvarint(sec, uint64(len(eh.Desgaste)))
			for _, dg := range eh.Desgaste {
				sec = appendU16(sec, dg.ItemIdx)
				sec = appendU16(sec, dg.Val100)
			}
		}
		if mask&EuChao != 0 {
			if len(eh.Chao) > MaxArray {
				return nil, ErrLimite
			}
			sec = appendUvarint(sec, uint64(len(eh.Chao)))
			for _, ch := range eh.Chao {
				sec = appendUvarint(sec, uint64(ch.ID))
				sec = append(sec, ch.X, ch.Y)
				sec = appendU16(sec, ch.ItemIdx)
				sec = appendUvarint(sec, uint64(ch.N))
				sec = appendUvarint(sec, uint64(ch.Resta))
			}
		}
		if mask&EuAlvo != 0 {
			sec = appendUvarint(sec, uint64(eh.Alvo))
		}
		if mask&EuProgresso != 0 {
			if eh.ProgAtivo {
				sec = append(sec, 1)
				sec = appendUvarint(sec, uint64(eh.ProgResta))
				sec = appendUvarint(sec, uint64(eh.ProgDur))
			} else {
				sec = append(sec, 0)
			}
		}
		if mask&EuFlags != 0 {
			sec = append(sec, eh.Flags)
		}
		if mask&EuHasExt != 0 {
			if len(eh.Ext) > MaxString {
				return nil, ErrLimite
			}
			sec = appendUvarint(sec, uint64(len(eh.Ext)))
			sec = append(sec, eh.Ext...)
		}
		body = appendSecao(body, SecEuHot, sec)
	}

	if f.HasGrupoVitals || len(f.GrupoVitals) > 0 {
		if len(f.GrupoVitals) > MaxArray {
			return nil, ErrLimite
		}
		sec = sec[:0]
		sec = appendUvarint(sec, uint64(len(f.GrupoVitals)))
		for i := range f.GrupoVitals {
			m := &f.GrupoVitals[i]
			sec = appendUvarint(sec, uint64(m.ID))
			sec = append(sec, m.Ctrl, m.Flags)
			if m.Flags&GrupoHasStats != 0 {
				sec = appendUvarint(sec, uint64(m.Vida))
				sec = appendUvarint(sec, uint64(m.VidaMax))
				sec = append(sec, m.Nivel, m.X, m.Y)
			}
		}
		body = appendSecao(body, SecGrupoVitals, sec)
	}

	if f.Progresso != nil {
		pr := f.Progresso
		sec = sec[:0]
		sec = append(sec, pr.Ativo)
		if pr.Ativo != ProgInativo {
			sec = appendUvarint(sec, uint64(pr.Voltas))
			sec = appendUvarint(sec, uint64(pr.Volta))
			sec = appendUvarint(sec, uint64(pr.PassosConcluidos))
			sec = appendUvarint(sec, uint64(pr.PassosTotal))
			sec = appendUvarint(sec, uint64(pr.AtivoSeg))
			var err error
			sec, err = appendStr(sec, pr.FaltaPasso, MaxString)
			if err != nil {
				return nil, err
			}
			sec, err = appendStr(sec, pr.FaltaPlano, MaxString)
			if err != nil {
				return nil, err
			}
			sec = appendUvarint(sec, uint64(pr.PassoFeito))
			sec = appendUvarint(sec, uint64(pr.PassoQtd))
			sec = appendUvarint(sec, uint64(pr.PrevSeg))
			sec = append(sec, pr.PrevPiso)
		}
		body = appendSecao(body, SecProgressoTick, sec)
	}

	*bp = body
	*sp = sec

	if len(body) > MaxFrame {
		return nil, ErrLimite
	}
	payload, comp, err := comprimirSeCompensar(body)
	if err != nil {
		return nil, err
	}
	op := OpTick
	if f.IsKeyframe {
		op = OpKeyframe
	}
	out := make([]byte, 6+len(payload))
	out[0] = montarByte0(comp, true, f.Urgent)
	out[1] = op
	binary.LittleEndian.PutUint16(out[2:4], f.Epoch)
	binary.LittleEndian.PutUint16(out[4:6], f.Seq)
	copy(out[6:], payload)
	return out, nil
}

// ===== Decodificadores ======================================================

// DecodificarCabecalho lê apenas o cabeçalho (2 ou 6 bytes) e devolve o offset do payload.
func DecodificarCabecalho(buf []byte) (Cabecalho, int, error) {
	if len(buf) < 2 {
		return Cabecalho{}, 0, ErrTruncado
	}
	if len(buf) > MaxFrame {
		return Cabecalho{}, 0, ErrLimite
	}
	b0 := buf[0]
	ver := b0 & FlagVerMask
	if ver != VersaoProto {
		return Cabecalho{}, 0, ErrVersao
	}
	cab := Cabecalho{
		Versao: ver,
		Comp:   b0&FlagComp != 0,
		HasSeq: b0&FlagHasSeq != 0,
		Urgent: b0&FlagUrgent != 0,
		Opcode: buf[1],
	}
	if !cab.HasSeq {
		return cab, 2, nil
	}
	if len(buf) < 6 {
		return Cabecalho{}, 0, ErrTruncado
	}
	cab.Epoch = binary.LittleEndian.Uint16(buf[2:4])
	cab.Seq = binary.LittleEndian.Uint16(buf[4:6])
	return cab, 6, nil
}

func opcodeValido(op uint8) bool {
	switch op {
	case OpHelloC, OpHelloS, OpTick, OpKeyframe, OpResync, OpVisibility, OpViewport, OpJSONCold:
		return true
	}
	return false
}

func opcodeClienteValido(op uint8) bool {
	switch op {
	case OpHelloC, OpResync, OpVisibility, OpViewport, OpJSONCold:
		return true
	}
	return false
}

func capSeguro(n, resto, minBytes int) int {
	if n <= 0 || resto <= 0 || minBytes <= 0 {
		return 0
	}
	max := resto / minBytes
	if n < max {
		return n
	}
	return max
}

// DecodificarFrame decodifica qualquer frame VEP-v2 com validação estrita de limites.
func DecodificarFrame(buf []byte) (*FrameDecodificado, error) {
	cab, off, err := DecodificarCabecalho(buf)
	if err != nil {
		return nil, err
	}
	if !opcodeValido(cab.Opcode) {
		return nil, ErrOpcode
	}
	payload := buf[off:]
	if cab.Comp {
		payload, err = descomprimirRaw(payload)
		if err != nil {
			return nil, err
		}
	}
	return decodificarPayload(cab, payload)
}

// DecodificarFrameCliente aceita apenas opcodes C->S, recusa compressão vinda do cliente
// e aplica o limite de tamanho de payload antes da decodificação.
func DecodificarFrameCliente(buf []byte, maxPayload int) (*FrameDecodificado, error) {
	cab, off, err := DecodificarCabecalho(buf)
	if err != nil {
		return nil, err
	}
	if !opcodeClienteValido(cab.Opcode) {
		return nil, ErrOpcode
	}
	if cab.Comp {
		return nil, ErrLimite
	}
	payload := buf[off:]
	if maxPayload > 0 && len(payload) > maxPayload {
		return nil, ErrLimite
	}
	return decodificarPayload(cab, payload)
}

func decodificarPayload(cab Cabecalho, payload []byte) (*FrameDecodificado, error) {
	res := &FrameDecodificado{Cab: cab}
	switch cab.Opcode {
	case OpHelloC:
		var h HelloC
		if err := json.Unmarshal(payload, &h); err != nil {
			return nil, err
		}
		res.HelloC = &h
		return res, nil

	case OpHelloS:
		var h HelloS
		if err := json.Unmarshal(payload, &h); err != nil {
			return nil, err
		}
		res.HelloS = &h
		return res, nil

	case OpJSONCold:
		if !utf8.Valid(payload) || !json.Valid(payload) {
			return nil, ErrUTF8
		}
		res.JSONCold = clonar(payload)
		return res, nil

	case OpResync:
		if len(payload) != 5 {
			return nil, ErrTruncado
		}
		res.Resync = &ResyncMsg{
			Epoch:  binary.LittleEndian.Uint16(payload[0:2]),
			Seq:    binary.LittleEndian.Uint16(payload[2:4]),
			Reason: payload[4],
		}
		return res, nil

	case OpVisibility:
		if len(payload) != 1 {
			return nil, ErrTruncado
		}
		res.Visibility = &VisibilityMsg{Hidden: payload[0] != 0}
		return res, nil

	case OpViewport:
		if len(payload) != 2 {
			return nil, ErrTruncado
		}
		res.Viewport = &ViewportMsg{Rx: payload[0], Ry: payload[1]}
		return res, nil

	case OpTick, OpKeyframe:
		if !cab.HasSeq {
			return nil, ErrTruncado
		}
		tf, err := decodificarTick(cab, payload)
		if err != nil {
			return nil, err
		}
		res.Tick = tf
		return res, nil

	default:
		return nil, ErrOpcode
	}
}

func decodificarTick(cab Cabecalho, payload []byte) (*TickFrame, error) {
	l := leitor{b: payload}
	tf := &TickFrame{
		Epoch:      cab.Epoch,
		Seq:        cab.Seq,
		Urgent:     cab.Urgent,
		IsKeyframe: cab.Opcode == OpKeyframe,
	}
	if tf.IsKeyframe {
		rid, err := l.u32()
		if err != nil {
			return nil, err
		}
		tf.RoomID = rid
	}
	var vistos uint16
	for l.resto() > 0 {
		secID, err := l.u8()
		if err != nil {
			return nil, err
		}
		if secID >= 1 && secID <= 15 {
			bit := uint16(1) << secID
			if vistos&bit != 0 {
				return nil, ErrOpcode
			}
			vistos |= bit
		}
		secLen64, err := l.uvarint()
		if err != nil {
			return nil, err
		}
		if secLen64 > uint64(l.resto()) {
			return nil, ErrTruncado
		}
		secBytes, err := l.bytesN(int(secLen64))
		if err != nil {
			return nil, err
		}
		sl := leitor{b: secBytes}
		switch secID {
		case SecRemoves:
			n, err := sl.count(MaxArray)
			if err != nil {
				return nil, err
			}
			ids := make([]uint32, 0, capSeguro(n, sl.resto(), 1))
			for i := 0; i < n; i++ {
				id, err := sl.uvarint32()
				if err != nil {
					return nil, err
				}
				ids = append(ids, id)
			}
			tf.Removes = ids

		case SecPlayerMeta:
			n, err := sl.count(MaxArray)
			if err != nil {
				return nil, err
			}
			metas := make([]PlayerMeta, 0, capSeguro(n, sl.resto(), 16))
			for i := 0; i < n; i++ {
				id, err := sl.uvarint32()
				if err != nil {
					return nil, err
				}
				lv, err := sl.u16()
				if err != nil {
					return nil, err
				}
				nome, err := sl.str(MaxNome)
				if err != nil {
					return nil, err
				}
				apRaw, err := sl.bytesN(5)
				if err != nil {
					return nil, err
				}
				var ap5 [5]byte
				copy(ap5[:], apRaw)
				arma, err := sl.u16()
				if err != nil {
					return nil, err
				}
				armadura, err := sl.u16()
				if err != nil {
					return nil, err
				}
				patente, err := sl.u8()
				if err != nil {
					return nil, err
				}
				nivel, err := sl.u8()
				if err != nil {
					return nil, err
				}
				vidaMax, err := sl.uvarint32()
				if err != nil {
					return nil, err
				}
				ctrl, err := sl.u8()
				if err != nil {
					return nil, err
				}
				metas = append(metas, PlayerMeta{
					ID:           id,
					LookVer:      lv,
					Nome:         nome,
					Aparencia:    DesempacotarAparencia(ap5),
					Arma:         arma,
					Armadura:     armadura,
					Patente:      patente,
					NivelCombate: nivel,
					VidaMax:      vidaMax,
					Controle:     ctrl,
				})
			}
			tf.PlayerMetas = metas

		case SecSpawns:
			n, err := sl.count(MaxArray)
			if err != nil {
				return nil, err
			}
			spawns := make([]Spawn, 0, capSeguro(n, sl.resto(), 7))
			for i := 0; i < n; i++ {
				kind, err := sl.u8()
				if err != nil {
					return nil, err
				}
				id, err := sl.uvarint32()
				if err != nil {
					return nil, err
				}
				sp := Spawn{Kind: kind, ID: id}
				switch kind {
				case SpawnJogador:
					if sp.LookVer, err = sl.u16(); err != nil {
						return nil, err
					}
					if sp.X, err = sl.u8(); err != nil {
						return nil, err
					}
					if sp.Y, err = sl.u8(); err != nil {
						return nil, err
					}
					if sp.Dur10, err = sl.u8(); err != nil {
						return nil, err
					}
					if sp.Vida, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					if sp.Acao, err = sl.u8(); err != nil {
						return nil, err
					}
				case SpawnCriatura:
					if sp.TipoIdx, err = sl.u16(); err != nil {
						return nil, err
					}
					if sp.X, err = sl.u8(); err != nil {
						return nil, err
					}
					if sp.Y, err = sl.u8(); err != nil {
						return nil, err
					}
					if sp.Dur10, err = sl.u8(); err != nil {
						return nil, err
					}
					if sp.Vida, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					if sp.VidaMax, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					if sp.Flags, err = sl.u8(); err != nil {
						return nil, err
					}
				case SpawnRecurso:
					if sp.TipoIdx, err = sl.u16(); err != nil {
						return nil, err
					}
					if sp.X, err = sl.u8(); err != nil {
						return nil, err
					}
					if sp.Y, err = sl.u8(); err != nil {
						return nil, err
					}
					if sp.Cargas, err = sl.u8(); err != nil {
						return nil, err
					}
				default:
					return nil, fmt.Errorf("protocolo: spawn kind desconhecido %d", kind)
				}
				spawns = append(spawns, sp)
			}
			tf.Spawns = spawns

		case SecDeltas:
			n, err := sl.count(MaxArray)
			if err != nil {
				return nil, err
			}
			deltas := make([]Delta, 0, capSeguro(n, sl.resto(), 2))
			for i := 0; i < n; i++ {
				var d Delta
				if d.ID, err = sl.uvarint32(); err != nil {
					return nil, err
				}
				if d.Mask, err = sl.u8(); err != nil {
					return nil, err
				}
				if d.Mask&DeltaPos != 0 {
					if d.X, err = sl.u8(); err != nil {
						return nil, err
					}
					if d.Y, err = sl.u8(); err != nil {
						return nil, err
					}
					if d.Dur10, err = sl.u8(); err != nil {
						return nil, err
					}
				}
				if d.Mask&DeltaVida != 0 {
					if d.Vida, err = sl.uvarint32(); err != nil {
						return nil, err
					}
				}
				if d.Mask&DeltaVidaMaxNivel != 0 {
					if d.VidaMax, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					if d.NivelCombate, err = sl.u8(); err != nil {
						return nil, err
					}
				}
				if d.Mask&DeltaAcaoControle != 0 {
					if d.Acao, err = sl.u8(); err != nil {
						return nil, err
					}
					if d.Controle, err = sl.u8(); err != nil {
						return nil, err
					}
				}
				if d.Mask&DeltaCargas != 0 {
					if d.Cargas, err = sl.u8(); err != nil {
						return nil, err
					}
				}
				if d.Mask&DeltaLookVer != 0 {
					if d.LookVer, err = sl.u16(); err != nil {
						return nil, err
					}
				}
				if d.Mask&DeltaHasExt != 0 {
					extLen, err := sl.count(MaxString)
					if err != nil {
						return nil, err
					}
					ext, err := sl.bytesN(extLen)
					if err != nil {
						return nil, err
					}
					d.Ext = clonar(ext)
				}
				deltas = append(deltas, d)
			}
			tf.Deltas = deltas

		case SecFX:
			n, err := sl.count(MaxArray)
			if err != nil {
				return nil, err
			}
			fxs := make([]FX, 0, capSeguro(n, sl.resto(), 2))
			for i := 0; i < n; i++ {
				tipo, err := sl.u8()
				if err != nil {
					return nil, err
				}
				fx := FX{Tipo: tipo}
				switch tipo {
				case FxDano:
					if fx.I, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					if fx.De, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					if fx.X, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.Y, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.V, err = sl.uvarint32(); err != nil {
						return nil, err
					}
				case FxVeneno:
					if fx.I, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					if fx.X, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.Y, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.V, err = sl.uvarint32(); err != nil {
						return nil, err
					}
				case FxAviso:
					if fx.I, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					if fx.X, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.Y, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.R, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.Ms, err = sl.u16(); err != nil {
						return nil, err
					}
				case FxTiro:
					if fx.DeX, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.DeY, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.X, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.Y, err = sl.u8(); err != nil {
						return nil, err
					}
				case FxCura:
					if fx.I, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					if fx.X, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.Y, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.V, err = sl.uvarint32(); err != nil {
						return nil, err
					}
				case FxItem:
					if fx.I, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					if fx.X, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.Y, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.ItemIdx, err = sl.u16(); err != nil {
						return nil, err
					}
					if fx.Q, err = sl.uvarint32(); err != nil {
						return nil, err
					}
				case FxNivel:
					if fx.I, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					if fx.X, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.Y, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.PericiaIdx, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.N, err = sl.u8(); err != nil {
						return nil, err
					}
				case FxConquista:
					if fx.I, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					if fx.X, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.Y, err = sl.u8(); err != nil {
						return nil, err
					}
				case FxFala:
					if fx.I, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					if fx.X, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.Y, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.S, err = sl.str(MaxString); err != nil {
						return nil, err
					}
				case FxSussurro:
					if fx.X, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.Y, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.S, err = sl.str(MaxString); err != nil {
						return nil, err
					}
				case FxPonto:
					if fx.X, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.Y, err = sl.u8(); err != nil {
						return nil, err
					}
				case FxPensar:
					if fx.I, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					if fx.S, err = sl.str(MaxString); err != nil {
						return nil, err
					}
				case FxPose:
					if fx.I, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					if fx.S, err = sl.str(MaxNome); err != nil {
						return nil, err
					}
					if fx.Ms, err = sl.u16(); err != nil {
						return nil, err
					}
				case FxAbrigo:
					if fx.I, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					if fx.R, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.Ms, err = sl.u16(); err != nil {
						return nil, err
					}
				case FxBrasa:
					if fx.X, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.Y, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.Ms, err = sl.u16(); err != nil {
						return nil, err
					}
				case FxPedraBatch:
					if fx.Ms, err = sl.u16(); err != nil {
						return nil, err
					}
					cnt, err := sl.u8()
					if err != nil {
						return nil, err
					}
					pts := make([]Ponto, cnt)
					for j := 0; j < int(cnt); j++ {
						if pts[j].X, err = sl.u8(); err != nil {
							return nil, err
						}
						if pts[j].Y, err = sl.u8(); err != nil {
							return nil, err
						}
					}
					fx.Pontos = pts
				case FxMorte:
					if fx.I, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					if fx.X, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.Y, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.CriaturaIdx, err = sl.u16(); err != nil {
						return nil, err
					}
				case FxQueda:
					if fx.I, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					if fx.X, err = sl.u8(); err != nil {
						return nil, err
					}
					if fx.Y, err = sl.u8(); err != nil {
						return nil, err
					}
				default:
					return nil, fmt.Errorf("protocolo: fx tipo desconhecido %d", tipo)
				}
				fxs = append(fxs, fx)
			}
			tf.FX = fxs

		case SecCam:
			x, err := sl.u8()
			if err != nil {
				return nil, err
			}
			y, err := sl.u8()
			if err != nil {
				return nil, err
			}
			tf.Cam = &Cam{X: x, Y: y}

		case SecEuHot:
			eh := &EuHot{}
			if eh.DirtyMask, err = sl.u16(); err != nil {
				return nil, err
			}
			m := eh.DirtyMask
			if m&EuVida != 0 {
				if eh.Vida, err = sl.uvarint32(); err != nil {
					return nil, err
				}
				if eh.VidaMax, err = sl.uvarint32(); err != nil {
					return nil, err
				}
			}
			if m&EuOuro != 0 {
				if eh.Ouro, err = sl.uvarint(); err != nil {
					return nil, err
				}
			}
			if m&EuXP != 0 {
				n, err := sl.count(MaxArray)
				if err != nil {
					return nil, err
				}
				eh.XP = make([]XPDelta, 0, capSeguro(n, sl.resto(), 2))
				for i := 0; i < n; i++ {
					var x XPDelta
					if x.PericiaIdx, err = sl.u8(); err != nil {
						return nil, err
					}
					if x.Val, err = sl.uvarint(); err != nil {
						return nil, err
					}
					eh.XP = append(eh.XP, x)
				}
			}
			if m&EuInv != 0 {
				n, err := sl.count(MaxArray)
				if err != nil {
					return nil, err
				}
				eh.Inv = make([]InvDelta, 0, capSeguro(n, sl.resto(), 3))
				for i := 0; i < n; i++ {
					var iv InvDelta
					if iv.ItemIdx, err = sl.u16(); err != nil {
						return nil, err
					}
					if iv.Qtd, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					eh.Inv = append(eh.Inv, iv)
				}
			}
			if m&EuDesgaste != 0 {
				n, err := sl.count(MaxArray)
				if err != nil {
					return nil, err
				}
				eh.Desgaste = make([]DesgasteDelta, 0, capSeguro(n, sl.resto(), 4))
				for i := 0; i < n; i++ {
					var dg DesgasteDelta
					if dg.ItemIdx, err = sl.u16(); err != nil {
						return nil, err
					}
					if dg.Val100, err = sl.u16(); err != nil {
						return nil, err
					}
					eh.Desgaste = append(eh.Desgaste, dg)
				}
			}
			if m&EuChao != 0 {
				n, err := sl.count(MaxArray)
				if err != nil {
					return nil, err
				}
				eh.Chao = make([]ChaoItem, 0, capSeguro(n, sl.resto(), 8))
				for i := 0; i < n; i++ {
					var chao ChaoItem
					if chao.ID, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					if chao.X, err = sl.u8(); err != nil {
						return nil, err
					}
					if chao.Y, err = sl.u8(); err != nil {
						return nil, err
					}
					if chao.ItemIdx, err = sl.u16(); err != nil {
						return nil, err
					}
					if chao.N, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					if chao.Resta, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					eh.Chao = append(eh.Chao, chao)
				}
			}
			if m&EuAlvo != 0 {
				if eh.Alvo, err = sl.uvarint32(); err != nil {
					return nil, err
				}
			}
			if m&EuProgresso != 0 {
				at, err := sl.u8()
				if err != nil {
					return nil, err
				}
				eh.ProgAtivo = at != 0
				if eh.ProgAtivo {
					if eh.ProgResta, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					if eh.ProgDur, err = sl.uvarint32(); err != nil {
						return nil, err
					}
				}
			}
			if m&EuFlags != 0 {
				if eh.Flags, err = sl.u8(); err != nil {
					return nil, err
				}
			}
			if m&EuHasExt != 0 {
				extLen, err := sl.count(MaxString)
				if err != nil {
					return nil, err
				}
				ext, err := sl.bytesN(extLen)
				if err != nil {
					return nil, err
				}
				eh.Ext = clonar(ext)
			}
			tf.EuHot = eh

		case SecGrupoVitals:
			n, err := sl.count(MaxArray)
			if err != nil {
				return nil, err
			}
			ms := make([]GrupoMembroVital, 0, capSeguro(n, sl.resto(), 3))
			for i := 0; i < n; i++ {
				var gm GrupoMembroVital
				if gm.ID, err = sl.uvarint32(); err != nil {
					return nil, err
				}
				if gm.Ctrl, err = sl.u8(); err != nil {
					return nil, err
				}
				if gm.Flags, err = sl.u8(); err != nil {
					return nil, err
				}
				if gm.Flags&GrupoHasStats != 0 {
					if gm.Vida, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					if gm.VidaMax, err = sl.uvarint32(); err != nil {
						return nil, err
					}
					if gm.Nivel, err = sl.u8(); err != nil {
						return nil, err
					}
					if gm.X, err = sl.u8(); err != nil {
						return nil, err
					}
					if gm.Y, err = sl.u8(); err != nil {
						return nil, err
					}
				}
				ms = append(ms, gm)
			}
			tf.GrupoVitals = ms
			tf.HasGrupoVitals = true

		case SecProgressoTick:
			pr := &ProgressoTick{}
			if pr.Ativo, err = sl.u8(); err != nil {
				return nil, err
			}
			if pr.Ativo != ProgInativo {
				if pr.Voltas, err = sl.uvarint32(); err != nil {
					return nil, err
				}
				if pr.Volta, err = sl.uvarint32(); err != nil {
					return nil, err
				}
				if pr.PassosConcluidos, err = sl.uvarint32(); err != nil {
					return nil, err
				}
				if pr.PassosTotal, err = sl.uvarint32(); err != nil {
					return nil, err
				}
				if pr.AtivoSeg, err = sl.uvarint32(); err != nil {
					return nil, err
				}
				if pr.FaltaPasso, err = sl.str(MaxString); err != nil {
					return nil, err
				}
				if pr.FaltaPlano, err = sl.str(MaxString); err != nil {
					return nil, err
				}
				if pr.PassoFeito, err = sl.uvarint32(); err != nil {
					return nil, err
				}
				if pr.PassoQtd, err = sl.uvarint32(); err != nil {
					return nil, err
				}
				if pr.PrevSeg, err = sl.uvarint32(); err != nil {
					return nil, err
				}
				if pr.PrevPiso, err = sl.u8(); err != nil {
					return nil, err
				}
			}
			tf.Progresso = pr

		default:
			// Seção futura desconhecida: ignorada com segurança pelo byte_len.
			continue
		}
		if sl.resto() != 0 {
			return nil, ErrTruncado
		}
	}
	return tf, nil
}
