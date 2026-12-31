// O mesmo que o texto do MCP, em dados: um contrato estável para quem não quer ler prosa.
// Só o que é do próprio personagem; nada de chaves, tokens ou conta.
package jogo

import (
	"encoding/json"
	"math"
)

func marshalJSON(v any) ([]byte, error) { return json.Marshal(v) }

var eventosDeJogador = map[string]bool{
	"mencao": true, "fala_grupo": true, "convite": true, "resposta_grupo": true, "grupo": true,
}

// EventoSaida é o formato estruturado de um evento entregue via MCP.
type EventoSaida struct {
	ID        int64  `json:"id"`
	Tipo      string `json:"tipo"`
	Texto     string `json:"texto"`
	Em        int64  `json:"em"`
	Status    string `json:"status"` // "novo" | "visto"
	DeJogador bool   `json:"de_jogador"`
}

// PlanoSaida é o formato estruturado do plano em execução.
type PlanoSaida struct {
	Nome     *string `json:"nome"`
	Intencao *string `json:"intencao"`
	Origem   string  `json:"origem"`
	ProgressoPlano
}

// PosicaoSaida é a posição atual no mapa.
type PosicaoSaida struct {
	X     int     `json:"x"`
	Y     int     `json:"y"`
	Lugar *string `json:"lugar"`
}

// PericiaSaida descreve nível e XP de uma perícia.
type PericiaSaida struct {
	Nivel          int  `json:"nivel"`
	XP             int  `json:"xp"`
	XPParaOProximo *int `json:"xp_para_o_proximo"`
}

// EquipamentoSaida descreve um item vestido e seu desgaste.
type EquipamentoSaida struct {
	Item     string `json:"item"`
	Desgaste int    `json:"desgaste"`
}

// MochilaSaida descreve uso, capacidade e itens da mochila.
type MochilaSaida struct {
	Usados     int            `json:"usados"`
	Capacidade int            `json:"capacidade"`
	Itens      map[string]int `json:"itens"`
}

// ObservarSaida é o structuredContent de observar.
type ObservarSaida struct {
	Nome         string                      `json:"nome"`
	Vida         int                         `json:"vida"`
	VidaMaxima   int                         `json:"vida_maxima"`
	Caido        bool                        `json:"caido"`
	Ouro         int64                       `json:"ouro"`
	Posicao      PosicaoSaida                `json:"posicao"`
	Controle     string                      `json:"controle"`
	Pericias     map[string]PericiaSaida     `json:"pericias"`
	Equipamentos map[string]EquipamentoSaida `json:"equipamentos"`
	Mochila      MochilaSaida                `json:"mochila"`
	Cofre        map[string]int              `json:"cofre"`
	Instintos    Instintos                   `json:"instintos"`
	Plano        *PlanoSaida                 `json:"plano"`
	EmAndamento  []Objetivo                  `json:"em_andamento"`
	Eventos      []EventoSaida               `json:"eventos"`
	Folego        *FolegoSaida        `json:"folego,omitempty"`
	Sessao        *SessaoSaida        `json:"sessao,omitempty"`
	Masmorras     *MasmorrasSaida     `json:"masmorras,omitempty"`
	LimitesAgente *LimitesAgenteSaida `json:"limites_agente,omitempty"`
}

// GanhoAguardarSaida inclui abates e mortes além de xp/itens/ouro.
type GanhoAguardarSaida struct {
	XP     map[string]int `json:"xp"`
	Itens  map[string]int `json:"itens"`
	Ouro   int64          `json:"ouro"`
	Abates map[string]int `json:"abates"`
	Mortes int            `json:"mortes"`
	// Comidos é a comida e as poções usadas no período; não é descontada de Itens.
	Comidos map[string]int `json:"comidos,omitempty"`
}

// AguardarSaida é o structuredContent de aguardar.
type AguardarSaida struct {
	DesdeSegundos int                `json:"desde_segundos"`
	Ganho         GanhoAguardarSaida `json:"ganho"`
	Eventos       []EventoSaida      `json:"eventos"`
	Vida          int                `json:"vida"`
	VidaMaxima    int                `json:"vida_maxima"`
	Ouro          int64              `json:"ouro"`
	Posicao       PosicaoSaida       `json:"posicao"`
	EspacosLivres int                `json:"espacos_livres"`
	Plano         *PlanoSaida        `json:"plano"`
	Folego        *FolegoSaida       `json:"folego,omitempty"`
}

// ConferidoSaida é o formato público de cada achado da conferência.
type ConferidoSaida struct {
	Passo int       `json:"passo"`
	Tipo  TipoAviso `json:"tipo"`
	Texto string    `json:"texto"`
}

// ConferirSaida é o structuredContent de conferir_plano.
type ConferirSaida struct {
	PodeComecar bool             `json:"pode_comecar"`
	Erros       []string         `json:"erros"`
	Avisos      []string         `json:"avisos"`
	Conferencia []ConferidoSaida `json:"conferencia"`
}

// ExecutarSaida é o structuredContent de executar_plano.
type ExecutarSaida struct {
	Iniciado bool        `json:"iniciado"`
	Avisos   []string    `json:"avisos"`
	Plano    *PlanoSaida `json:"plano"`
}

// DadosEventos converte eventos internos para a saída estruturada.
func DadosEventos(l []Evento, cursor int64) []EventoSaida {
	out := make([]EventoSaida, 0, len(l))
	for _, e := range l {
		status := "visto"
		if e.Seq > cursor {
			status = "novo"
		}
		out = append(out, EventoSaida{
			ID:        e.Seq,
			Tipo:      e.Tipo,
			Texto:     e.Texto,
			Em:        e.T,
			Status:    status,
			DeJogador: eventosDeJogador[e.Tipo],
		})
	}
	return out
}

// DadosPlano devolve o andamento estruturado do plano atual (ou nil).
func DadosPlano(m *Mundo, p *Jogador) *PlanoSaida {
	g := CalcularProgresso(m, p)
	e := p.D.Plano
	if g == nil || e == nil {
		return nil
	}
	return &PlanoSaida{
		Nome:      e.Plano.Nome,
		Intencao:  e.Plano.Intencao,
		Origem:    e.Origem,
		ProgressoPlano: *g,
	}
}

func posicaoSaida(m *Mundo, p *Jogador) PosicaoSaida {
	var lugar *string
	if l := m.Mapa.LugarEm(p.X, p.Y); l != nil {
		lugar = ptrStr(l.ID)
	}
	return PosicaoSaida{X: p.X, Y: p.Y, Lugar: lugar}
}

func copiaMapaInt(src map[string]int) map[string]int {
	out := make(map[string]int, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

// DadosObservar monta o structuredContent da ferramenta observar.
func DadosObservar(m *Mundo, p *Jogador, cursor int64) ObservarSaida {
	d := p.D
	controleMap := map[string]string{"h": "humano", "r": "rotina", "a": "agente", "m": "morador"}
	pericias := make(map[string]PericiaSaida, len(ordemPericias))
	for _, k := range ordemPericias {
		per := Pericia(k)
		n := m.Nivel(p, per)
		var prox *int
		if n < NIVEL_MAXIMO {
			v := XpDoNivel(n+1) - d.XP[per]
			prox = &v
		}
		pericias[k] = PericiaSaida{Nivel: n, XP: d.XP[per], XPParaOProximo: prox}
	}
	equip := map[string]EquipamentoSaida{}
	for s, it := range d.Equipado {
		equip[string(s)] = EquipamentoSaida{Item: it, Desgaste: int(math.Floor(d.Desgaste[it]))}
	}
	emAndamento := make([]Objetivo, 0)
	for _, o := range ListarObjetivos(m, p) {
		if o.Estado == "aceito" || o.Estado == "pronto" {
			emAndamento = append(emAndamento, o)
		}
	}
	evs := p.Eventos
	if len(evs) > 12 {
		evs = evs[len(evs)-12:]
	}
	return ObservarSaida{
		Nome:         d.Nome,
		Vida:         int(math.Ceil(d.Vida)),
		VidaMaxima:   m.VidaMaxima(p),
		Caido:        p.RenasceEm > 0,
		Ouro:         d.Ouro,
		Posicao:      posicaoSaida(m, p),
		Controle:     controleMap[m.Controle(p)],
		Pericias:     pericias,
		Equipamentos: equip,
		Mochila:      MochilaSaida{Usados: Contar(d.Mochila), Capacidade: m.Capacidade(p), Itens: copiaMapaInt(d.Mochila)},
		Cofre:        copiaMapaInt(d.Cofre),
		Instintos:    d.Instintos,
		Plano:        DadosPlano(m, p),
		EmAndamento:  emAndamento,
		Eventos:      DadosEventos(evs, cursor),
		Folego:        DadosFolego(m, p),
		Sessao:        DadosSessao(m, p),
		Masmorras:     DadosMasmorras(m, p),
		LimitesAgente: DadosLimitesAgente(m, p),
	}
}

// DadosAguardar monta o structuredContent da ferramenta aguardar.
func DadosAguardar(m *Mundo, p *Jogador, b *Balanco, desde int, novos []Evento) AguardarSaida {
	xpMap := map[string]int{}
	for k, v := range b.XP {
		xpMap[string(k)] = v
	}
	return AguardarSaida{
		DesdeSegundos: desde,
		Ganho: GanhoAguardarSaida{
			XP:     xpMap,
			Itens:  copiaMapaInt(b.Itens),
			Ouro:   b.Ouro,
			Abates: copiaMapaInt(b.Abates),
			Mortes: b.Mortes,

			Comidos: b.Comidos,
		},
		Eventos:       DadosEventos(novos, 0),
		Vida:          int(math.Ceil(p.D.Vida)),
		VidaMaxima:    m.VidaMaxima(p),
		Ouro:          p.D.Ouro,
		Posicao:       posicaoSaida(m, p),
		EspacosLivres: m.Espaco(p),
		Plano:         DadosPlano(m, p),
		Folego:        DadosFolego(m, p),
	}
}

// DadosConferir monta o structuredContent da ferramenta conferir_plano.
func DadosConferir(erros, avisos []string, conferencia []Conferido) ConferirSaida {
	if erros == nil {
		erros = []string{}
	}
	if avisos == nil {
		avisos = []string{}
	}
	conf := make([]ConferidoSaida, 0, len(conferencia))
	for _, c := range conferencia {
		conf = append(conf, ConferidoSaida{Passo: c.Passo, Tipo: c.Tipo, Texto: c.Texto})
	}
	return ConferirSaida{
		PodeComecar: len(erros) == 0,
		Erros:       erros,
		Avisos:      avisos,
		Conferencia: conf,
	}
}

// DadosObjetivos devolve o planejamento pronto para serialização estruturada.
func DadosObjetivos(j Planejamento) Planejamento {
	return j
}
