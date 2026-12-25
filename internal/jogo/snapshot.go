// snapshot.go — captura imutável em 2 fases (CapturarQuadro) para serialização
// AOI + VEP-v2 fora de m.mu sem data races (go test -race).

package jogo

import (
	"math"
	"strconv"
)

// Classes numéricas de entidades no snapshot (alinhadas a VEP-v2 SecSpawns kind:u8).
const (
	ClasseJogador  uint8 = 1
	ClasseCriatura uint8 = 2
	ClasseRecurso  uint8 = 3
)

// LookSnap guarda os metadados visuais/públicos estáveis de um jogador (SecPlayerMeta).
// Apenas tipos valor: imutável e seguro para leitura concorrente sem locks.
type LookSnap struct {
	ID           string
	Conta        int64
	LookVer      uint16
	Nome         string
	Aparencia    [9]uint8
	Arma         string
	Armadura     string
	Patente      int8 // -1 = nil (morador), >=0 = índice em PATENTES
	NivelCombate uint8
	VidaMax      int
	Controle     string
}

// EntidadeSnap é uma cópia imutável do estado público de uma entidade ativa no tick.
type EntidadeSnap struct {
	ID           string
	Classe       uint8
	Conta        int64
	X            int
	Y            int
	Dur          int
	Versao       int
	SalaID       uint32
	Mudou        uint8
	Tipo         string
	Vida         float64
	VidaMax      float64
	Evento       uint8 // 0=comum, 1=evento/covil, 2=desafio de missão
	Cargas       int
	NivelCombate int
	Acao         string
	Controle     string
	LookVer      uint16
	LookIdx      int32 // índice em QuadroSnap.Looks (-1 para criaturas/recursos)
	GrupoID      int64
	PublicoJSON  string // cópia do JSON cacheado se já existente (vale-v1)
}

// EfeitoSnap é uma cópia imutável de um efeito visual/sonoro emitido no tick.
type EfeitoSnap struct {
	X      int
	Y      int
	SalaID uint32
	K      string
	I      string
	De     string
	DeX    int
	DeY    int
	T      string
	P      string
	S      string
	V      float64
	Q      int
	N      int
	R      int
	MS     int64
	Pedras [][2]int
	F      map[string]any // cópia rasa imutável para fallback vale-v1
}

// MonteSnap é uma cópia imutável de um monte no chão pertencente ao jogador.
type MonteSnap struct {
	ID    int
	Item  string
	N     int
	X     int
	Y     int
	Resta int64
}

// ProgressoSnap é uma cópia imutável da barra de progresso do jogador.
type ProgressoSnap struct {
	Ativo bool
	Tipo  string
	Item  string
	Resta int64
	Dur   int
}

// MembroGrupoSnap é uma cópia imutável de um membro do grupo para SecGrupoVitals.
type MembroGrupoSnap struct {
	ID       string
	Conta    int64
	Nome     string
	Online   bool
	Controle string
	Vida     int
	VidaMax  int
	Nivel    uint8
	X        int
	Y        int
}

// JogadorSnap captura o estado pessoal "hot" + dirty mask do jogador para serialização fora de m.mu.
type JogadorSnap struct {
	Conta     int64
	ID        string
	X         int
	Y         int
	SalaID    uint32
	GrupoID   int64
	Conexoes  int
	EuSujo    uint32
	SujoV1    bool
	Vida      int
	VidaMax   int
	Ouro      int64
	Alvo      string
	Flags     uint8
	Progresso ProgressoSnap
	XP        map[Pericia]int    // copiado apenas para conectados com EuXP sujo
	Mochila   map[string]int     // copiado apenas para conectados com EuInv sujo
	Desgaste  map[string]float64 // copiado apenas para conectados com EuDesgaste sujo
	Chao      []MonteSnap        // copiado apenas para conectados com EuChao sujo
	TemPlano  bool
}

// QuadroSnap é o retrato imutável de um tick inteiro, pronto para AOI + encoding
// em múltiplas goroutines sem segurar m.mu. Reutilize a mesma struct entre ticks
// (double-buffering) para zero alocações no regime estacionário.
type QuadroSnap struct {
	Quadro          uint64
	Agora           int64
	GrupoVer        uint64
	EventosVer      int
	CovilVer        int
	CovilTemGente   bool
	Entidades       []EntidadeSnap
	Grade           [GradeCelulas][]int32
	PorID           map[string]int32
	PorConta        map[int64]int32
	Looks           []LookSnap
	Efeitos         []EfeitoSnap
	Jogadores       []JogadorSnap
	JogadorPorConta map[int64]int32
	JogadoresAtivos []int32
	Grupos          map[int64][]MembroGrupoSnap
}

// LimparEuSujo limpa bits específicos de EuSujo em um jogador (chamar com m.mu tomado).
func LimparEuSujo(p *Jogador, mask uint32) {
	if p != nil {
		p.EuSujo &^= mask
	}
}

// VizinhosNoBuffer consulta a grade espacial imutável do snapshot em [cx-rx..cx+rx, cy-ry..cy+ry]
// sem nenhum lock e sem alocar, preenchendo dst com índices em q.Entidades.
func (q *QuadroSnap) VizinhosNoBuffer(cx, cy, rx, ry int, dst []int32) []int32 {
	out := dst[:0]
	if q == nil || cx+rx < 0 || cy+ry < 0 {
		return out
	}
	x0 := clampCelula((cx - rx) / BlocoGrade)
	x1 := clampCelula((cx + rx) / BlocoGrade)
	y0 := clampCelula((cy - ry) / BlocoGrade)
	y1 := clampCelula((cy + ry) / BlocoGrade)
	for by := y0; by <= y1; by++ {
		base := by * GradeLado
		for bx := x0; bx <= x1; bx++ {
			for _, idx := range q.Grade[base+bx] {
				e := &q.Entidades[idx]
				if absInt(e.X-cx) <= rx && absInt(e.Y-cy) <= ry {
					out = append(out, idx)
				}
			}
		}
	}
	return out
}

// EntidadePorID devolve o EntidadeSnap pelo ID da entidade ("j42", "c1", "r5", "e2").
func (q *QuadroSnap) EntidadePorID(id string) (*EntidadeSnap, bool) {
	if q == nil {
		return nil, false
	}
	idx, ok := q.PorID[id]
	if !ok || int(idx) >= len(q.Entidades) {
		return nil, false
	}
	return &q.Entidades[idx], true
}

// EntidadePorConta devolve o EntidadeSnap de um jogador pela conta.
func (q *QuadroSnap) EntidadePorConta(conta int64) (*EntidadeSnap, bool) {
	if q == nil {
		return nil, false
	}
	idx, ok := q.PorConta[conta]
	if !ok || int(idx) >= len(q.Entidades) {
		return nil, false
	}
	return &q.Entidades[idx], true
}

// LookDe devolve o LookSnap associado a um EntidadeSnap de jogador (ou nil).
func (q *QuadroSnap) LookDe(e *EntidadeSnap) *LookSnap {
	if q == nil || e == nil || e.LookIdx < 0 || int(e.LookIdx) >= len(q.Looks) {
		return nil
	}
	return &q.Looks[e.LookIdx]
}

// JogadorDe devolve o JogadorSnap pelo ID da conta.
func (q *QuadroSnap) JogadorDe(conta int64) (*JogadorSnap, bool) {
	if q == nil {
		return nil, false
	}
	idx, ok := q.JogadorPorConta[conta]
	if !ok || int(idx) >= len(q.Jogadores) {
		return nil, false
	}
	return &q.Jogadores[idx], true
}

func copiarAparencia9(a Aparencia) [9]uint8 {
	var out [9]uint8
	for i := 0; i < len(out) && i < len(a); i++ {
		if a[i] > 0 {
			if a[i] > 255 {
				out[i] = 255
			} else {
				out[i] = uint8(a[i])
			}
		}
	}
	return out
}

func clonarDesgaste(src map[string]float64) map[string]float64 {
	if len(src) == 0 {
		return map[string]float64{}
	}
	out := make(map[string]float64, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

func anyString(m map[string]any, k string) string {
	v, _ := m[k].(string)
	return v
}

func anyFloat(m map[string]any, k string) float64 {
	switch x := m[k].(type) {
	case float64:
		return x
	case float32:
		return float64(x)
	case int:
		return float64(x)
	case int64:
		return float64(x)
	default:
		return 0
	}
}

func anyInt(m map[string]any, k string) int {
	switch x := m[k].(type) {
	case int:
		return x
	case int64:
		return int(x)
	case float64:
		return int(x)
	default:
		return 0
	}
}

func anyInt64(m map[string]any, k string) int64 {
	switch x := m[k].(type) {
	case int64:
		return x
	case int:
		return int64(x)
	case float64:
		return int64(x)
	default:
		return 0
	}
}

func converterEfeitoSnap(ef Efeito, salaID uint32) EfeitoSnap {
	f := ef.F
	out := EfeitoSnap{
		X:      ef.X,
		Y:      ef.Y,
		SalaID: salaID,
		K:      anyString(f, "k"),
		I:      anyString(f, "i"),
		T:      anyString(f, "t"),
		P:      anyString(f, "p"),
		S:      anyString(f, "s"),
		V:      anyFloat(f, "v"),
		Q:      anyInt(f, "q"),
		N:      anyInt(f, "n"),
		R:      anyInt(f, "r"),
		MS:     anyInt64(f, "ms"),
	}
	switch de := f["de"].(type) {
	case string:
		out.De = de
	case []int:
		if len(de) >= 2 {
			out.DeX = de[0]
			out.DeY = de[1]
		}
	}
	if pedras, ok := f["pedras"].([][2]int); ok && len(pedras) > 0 {
		cp := make([][2]int, len(pedras))
		copy(cp, pedras)
		out.Pedras = cp
	}
	if len(f) > 0 {
		clone := make(map[string]any, len(f))
		for k, v := range f {
			switch sl := v.(type) {
			case []int:
				c := make([]int, len(sl))
				copy(c, sl)
				clone[k] = c
			case [][2]int:
				c := make([][2]int, len(sl))
				copy(c, sl)
				clone[k] = c
			default:
				clone[k] = v
			}
		}
		out.F = clone
	}
	return out
}

// CapturarQuadro preenche dst com um snapshot imutável do tick atual (chamar sob m.mu
// logo após Tick). Zera os bits Mudou das entidades, drena m.Efeitos e limpa p.EuSujo/p.Sujo
// após copiá-los para o snapshot, permitindo serialização VEP-v2/v1 em paralelo fora de m.mu.
func (m *Mundo) CapturarQuadro(dst *QuadroSnap) {
	if dst == nil {
		return
	}
	dst.Quadro = m.Quadros
	dst.Agora = m.Agora
	dst.GrupoVer = m.GrupoVer
	if m.Eventos != nil {
		dst.EventosVer = m.Eventos.Versao
	} else {
		dst.EventosVer = 0
	}
	if m.Covil != nil {
		dst.CovilVer = m.Covil.Versao
		dst.CovilTemGente = m.Covil.TemGente()
	} else {
		dst.CovilVer = 0
		dst.CovilTemGente = false
	}

	dst.Entidades = dst.Entidades[:0]
	dst.Looks = dst.Looks[:0]
	dst.Efeitos = dst.Efeitos[:0]
	dst.Jogadores = dst.Jogadores[:0]
	dst.JogadoresAtivos = dst.JogadoresAtivos[:0]
	for i := range dst.Grade {
		dst.Grade[i] = dst.Grade[i][:0]
	}
	if dst.PorID == nil {
		dst.PorID = make(map[string]int32, len(m.Entidades))
	} else {
		clear(dst.PorID)
	}
	if dst.PorConta == nil {
		dst.PorConta = make(map[int64]int32, len(m.Jogadores))
	} else {
		clear(dst.PorConta)
	}
	if dst.JogadorPorConta == nil {
		dst.JogadorPorConta = make(map[int64]int32, len(m.Jogadores))
	} else {
		clear(dst.JogadorPorConta)
	}
	if dst.Grupos == nil {
		dst.Grupos = map[int64][]MembroGrupoSnap{}
	} else {
		clear(dst.Grupos)
	}

	var gruposComOnline map[int64]bool

	for b := 0; b < GradeCelulas; b++ {
		celula := m.blocos[b]
		for _, e := range celula {
			switch v := e.(type) {
			case *CriaturaViva:
				if v.RenasceEm > 0 {
					v.Mudou = 0
					continue // criaturas abatidas somem
				}
				idx := int32(len(dst.Entidades))
				var ev uint8
				if v.Evento != "" {
					ev = 1
					if _, ok := DESAFIOS[v.Tipo]; ok {
						ev = 2
					}
				}
				dst.Entidades = append(dst.Entidades, EntidadeSnap{
					ID:          v.ID,
					Classe:      ClasseCriatura,
					X:           v.X,
					Y:           v.Y,
					Dur:         v.Dur,
					Versao:      v.Versao,
					SalaID:      v.SalaID,
					Mudou:       v.Mudou,
					Tipo:        v.Tipo,
					Vida:        v.Vida,
					VidaMax:     v.VidaMax,
					Evento:      ev,
					LookIdx:     -1,
					PublicoJSON: v.JSON,
				})
				dst.Grade[b] = append(dst.Grade[b], idx)
				dst.PorID[v.ID] = idx
				v.Mudou = 0

			case *NoRecurso:
				idx := int32(len(dst.Entidades))
				dst.Entidades = append(dst.Entidades, EntidadeSnap{
					ID:          v.ID,
					Classe:      ClasseRecurso,
					X:           v.X,
					Y:           v.Y,
					Versao:      v.Versao,
					SalaID:      v.SalaID,
					Mudou:       v.Mudou,
					Tipo:        v.Tipo,
					Cargas:      v.Cargas,
					LookIdx:     -1,
					PublicoJSON: v.JSON,
				})
				dst.Grade[b] = append(dst.Grade[b], idx)
				dst.PorID[v.ID] = idx
				v.Mudou = 0

			case *Jogador:
				m.sincronizarEstadoJogador(v)
				ctrl := m.Controle(v)
				acao := m.acaoPublica(v)
				nvComb := m.Nivel(v, PericiaCombate)
				vMax := m.VidaMaxima(v)
				vAtual := math.Ceil(v.D.Vida)
				pat := int8(-1)
				if pt := m.patente(v.D); pt != nil {
					pat = int8(*pt)
				}
				lookIdx := int32(len(dst.Looks))
				dst.Looks = append(dst.Looks, LookSnap{
					ID:           v.ID,
					Conta:        v.D.ID,
					LookVer:      v.LookVer,
					Nome:         v.D.Nome,
					Aparencia:    copiarAparencia9(v.D.Aparencia),
					Arma:         v.D.Equipado[SlotArma],
					Armadura:     v.D.Equipado[SlotArmadura],
					Patente:      pat,
					NivelCombate: uint8(nvComb),
					VidaMax:      vMax,
					Controle:     ctrl,
				})
				idx := int32(len(dst.Entidades))
				dst.Entidades = append(dst.Entidades, EntidadeSnap{
					ID:           v.ID,
					Classe:       ClasseJogador,
					Conta:        v.D.ID,
					X:            v.X,
					Y:            v.Y,
					Dur:          v.Dur,
					Versao:       v.Versao,
					SalaID:       v.SalaID,
					Mudou:        v.Mudou,
					Vida:         vAtual,
					VidaMax:      float64(vMax),
					NivelCombate: nvComb,
					Acao:         acao,
					Controle:     ctrl,
					LookVer:      v.LookVer,
					LookIdx:      lookIdx,
					GrupoID:      v.grupoID,
					PublicoJSON:  v.JSON,
				})
				dst.Grade[b] = append(dst.Grade[b], idx)
				dst.PorID[v.ID] = idx
				dst.PorConta[v.D.ID] = idx
				if v.D.Plano != nil || v.Conexoes > 0 {
					dst.JogadoresAtivos = append(dst.JogadoresAtivos, idx)
				}

				alvo := ""
				if v.Foco != nil {
					alvo = v.Foco.ID
				}
				var prog ProgressoSnap
				if v.Progresso != nil {
					resta := v.Progresso.Fim - m.Agora
					if resta < 0 {
						resta = 0
					}
					prog = ProgressoSnap{
						Ativo: true,
						Tipo:  v.Progresso.Tipo,
						Item:  v.Progresso.Item,
						Resta: resta,
						Dur:   v.Progresso.Dur,
					}
				}
				js := JogadorSnap{
					Conta:     v.D.ID,
					ID:        v.ID,
					X:         v.X,
					Y:         v.Y,
					SalaID:    v.SalaID,
					GrupoID:   v.grupoID,
					Conexoes:  v.Conexoes,
					EuSujo:    v.EuSujo,
					SujoV1:    v.Sujo,
					Vida:      int(vAtual),
					VidaMax:   vMax,
					Ouro:      v.D.Ouro,
					Alvo:      alvo,
					Flags:     v.FlagsBitmask(m.Agora),
					Progresso: prog,
					TemPlano:  v.D.Plano != nil,
				}
				if v.Conexoes > 0 {
					if v.EuSujo&EuXP != 0 {
						js.XP = clonarXP(v.D.XP)
					}
					if v.EuSujo&EuInv != 0 {
						js.Mochila = clonarMapaInt(v.D.Mochila)
					}
					if v.EuSujo&EuDesgaste != 0 {
						js.Desgaste = clonarDesgaste(v.D.Desgaste)
					}
					if v.EuSujo&EuChao != 0 {
						ch := make([]MonteSnap, 0, len(v.D.Chao))
						for _, s := range v.D.Chao {
							ch = append(ch, MonteSnap{
								ID: s.ID, Item: s.Item, N: s.N, X: s.X, Y: s.Y, Resta: s.Ate - m.Agora,
							})
						}
						js.Chao = ch
					}
					if v.grupoID != 0 {
						if gruposComOnline == nil {
							gruposComOnline = map[int64]bool{}
						}
						gruposComOnline[v.grupoID] = true
					}
				}
				jIdx := int32(len(dst.Jogadores))
				dst.Jogadores = append(dst.Jogadores, js)
				dst.JogadorPorConta[v.D.ID] = jIdx
				v.Mudou = 0
				v.EuSujo = 0
				v.Sujo = false
			}
		}
	}

	if m.Grupos != nil && len(gruposComOnline) > 0 {
		for gid := range gruposComOnline {
			gr := m.Grupos.Todos[gid]
			if gr == nil {
				continue
			}
			membros := make([]MembroGrupoSnap, 0, len(gr.Membros))
			for _, mb := range gr.Membros {
				ms := MembroGrupoSnap{
					ID:    "j" + strconv.FormatInt(mb.ID, 10),
					Conta: mb.ID,
					Nome:  mb.Nome,
				}
				if j := m.Jogadores[mb.ID]; j != nil {
					ms.Online = true
					ms.Controle = m.Controle(j)
					ms.Vida = int(math.Ceil(j.D.Vida))
					ms.VidaMax = m.VidaMaxima(j)
					ms.Nivel = uint8(m.Nivel(j, PericiaCombate))
					ms.X = j.X
					ms.Y = j.Y
				}
				membros = append(membros, ms)
			}
			dst.Grupos[gid] = membros
		}
	}

	for _, ef := range m.Efeitos {
		salaID := SalaMundo
		if m.Covil != nil && m.Covil.naSala(ef.X, ef.Y) {
			salaID = SalaCovil
		}
		dst.Efeitos = append(dst.Efeitos, converterEfeitoSnap(ef, salaID))
	}
	m.Efeitos = m.Efeitos[:0]
}
