// Sessão: o que rendeu e o que custou desde que o personagem entrou no vale, seja quem for que joga. É um registro à
// parte dos balanços: aqui o ouro vem por origem, e o que só muda de lugar (cofre, encomenda, venda entre jogadores)
// não se mistura com ganho.
package jogo

import (
	"fmt"
	"math"
	"strings"
)

const (
	pausaDaSessao = 30 * 60_000 // fora do vale por mais do que isto, a próxima entrada abre outra sessão
	janelaRitmo   = 10 * 60_000 // o ritmo sai das duas últimas janelas: de 10 a 20 minutos de atividade
	ritmoMinimo   = 2 * 60_000  // com menos atividade medida do que isto, não há ritmo a mostrar
	longeDemais   = 48 * 3600   // segundos: uma estimativa além disso não ajuda ninguém
	maxFins       = 5
)

// ParteSessao é a fatia de um modo de controle na sessão.
type ParteSessao struct {
	Ativo  int64 `json:"ativo"` // ms de atividade
	XP     int   `json:"xp,omitempty"`
	Abates int   `json:"abates,omitempty"`
}

// JanelaRitmo é um trecho de atividade de onde sai o ritmo por hora.
type JanelaRitmo struct {
	Ativo int64           `json:"ativo"`
	XP    map[Pericia]int `json:"xp,omitempty"`
	Ouro  int64           `json:"ouro,omitempty"`
}

// FimDePlano guarda por que um plano terminou, para a pessoa não depender do diário.
type FimDePlano struct {
	Nome  string `json:"nome,omitempty"`
	Como  string `json:"como"` // "concluido" | "falhou" | "parado"
	Texto string `json:"texto"`
	Em    int64  `json:"em"`
}

// Sessao fica gravada com o personagem: sobrevive a reconexão, troca de mapa e reinício do servidor.
type Sessao struct {
	Curva  int                   `json:"curva,omitempty"` // a curva em que a experiência foi contada
	Desde  int64                 `json:"desde"`
	Ate    int64                 `json:"ate"` // último instante no vale
	Tempos map[Atividade]int64   `json:"tempos,omitempty"`
	Modos  map[Modo]*ParteSessao `json:"modos,omitempty"`
	XP     map[Pericia]int       `json:"xp,omitempty"`
	Folego int64                 `json:"folego,omitempty"` // ms gastos do fôlego

	// Itens. Conseguidos são os coletados, saqueados, fabricados ou ganhos de prêmio.
	Conseguidos map[string]int `json:"conseguidos,omitempty"`
	Comprados   map[string]int `json:"comprados,omitempty"`
	Usados      map[string]int `json:"usados,omitempty"` // comida e material de oficina
	Vendidos    map[string]int `json:"vendidos,omitempty"`
	Entregues   map[string]int `json:"entregues,omitempty"`

	// Ouro. Entradas e Saidas são do mundo, por origem; negócio entre jogadores fica fora delas.
	Entradas map[string]int64 `json:"entradas,omitempty"`
	Saidas   map[string]int64 `json:"saidas,omitempty"`
	Recebido int64            `json:"recebido,omitempty"` // de outros jogadores
	Pago     int64            `json:"pago,omitempty"`     // a outros jogadores
	Retido   int64            `json:"retido,omitempty"`   // foi para encomendas nesta sessão, menos o que voltou ou foi pago

	Abates    map[string]int     `json:"abates,omitempty"`
	Quedas    int                `json:"quedas,omitempty"`
	Dano      float64            `json:"dano,omitempty"`
	Sofrido   float64            `json:"sofrido,omitempty"`
	Curado    float64            `json:"curado,omitempty"`    // pela comida
	Descansou float64            `json:"descansou,omitempty"` // vida que voltou sozinha
	Desgaste  map[string]float64 `json:"desgaste,omitempty"`  // pontos de desgaste por peça
	Quebras   int                `json:"quebras,omitempty"`

	Janela   JanelaRitmo  `json:"janela"`
	Anterior *JanelaRitmo `json:"anterior,omitempty"`
	Fins     []FimDePlano `json:"fins,omitempty"`
}

func mais[K comparable, V int | int64 | float64](mapa *map[K]V, k K, n V) {
	if n == 0 {
		return
	}
	if *mapa == nil {
		*mapa = map[K]V{}
	}
	(*mapa)[k] += n
}

func copiarMapa[K comparable, V any](src map[K]V) map[K]V {
	if src == nil {
		return nil
	}
	out := make(map[K]V, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

func clonarSessao(s *Sessao) *Sessao {
	if s == nil {
		return nil
	}
	c := *s
	c.Tempos, c.XP = copiarMapa(s.Tempos), copiarMapa(s.XP)
	c.Conseguidos, c.Comprados, c.Usados = copiarMapa(s.Conseguidos), copiarMapa(s.Comprados), copiarMapa(s.Usados)
	c.Vendidos, c.Entregues = copiarMapa(s.Vendidos), copiarMapa(s.Entregues)
	c.Entradas, c.Saidas = copiarMapa(s.Entradas), copiarMapa(s.Saidas)
	c.Abates, c.Desgaste = copiarMapa(s.Abates), copiarMapa(s.Desgaste)
	if s.Modos != nil {
		c.Modos = make(map[Modo]*ParteSessao, len(s.Modos))
		for k, v := range s.Modos {
			if v != nil {
				q := *v
				c.Modos[k] = &q
			}
		}
	}
	c.Janela.XP = copiarMapa(s.Janela.XP)
	if s.Anterior != nil {
		a := *s.Anterior
		a.XP = copiarMapa(s.Anterior.XP)
		c.Anterior = &a
	}
	c.Fins = append([]FimDePlano(nil), s.Fins...)
	return &c
}

func (s *Sessao) modo(k string) *ParteSessao {
	if s.Modos == nil {
		s.Modos = map[Modo]*ParteSessao{}
	}
	q := s.Modos[Modo(k)]
	if q == nil {
		q = &ParteSessao{}
		s.Modos[Modo(k)] = q
	}
	return q
}

// remedir joga fora o ritmo medido: algo mudou o rendimento, e o de antes não diz mais nada sobre o de agora.
func (s *Sessao) remedir() {
	if s != nil {
		s.Janela, s.Anterior = JanelaRitmo{}, nil
	}
}

// ouro lança uma entrada (n > 0) ou saída do mundo.
func (s *Sessao) ouro(origem string, n int64) {
	if origem == "" {
		origem = "outros"
	}
	if n > 0 {
		mais(&s.Entradas, origem, n)
	} else {
		mais(&s.Saidas, origem, -n)
	}
	s.Janela.Ouro += n
}

func somaOuro(l map[string]int64) (t int64) {
	for _, n := range l {
		t += n
	}
	return t
}

func (m *Mundo) novaSessao(p *Jogador) *Sessao {
	return &Sessao{Curva: p.D.Curva, Desde: m.Agora, Ate: m.Agora}
}

// naSessao anota na sessão de p. Moradores não têm sessão.
func (m *Mundo) naSessao(p *Jogador, f func(s *Sessao)) {
	if p == nil || p.D == nil || m.Moradores[p.D.ID] {
		return
	}
	if p.D.Sessao == nil {
		p.D.Sessao = m.novaSessao(p)
	}
	f(p.D.Sessao)
	p.sessaoVer++
	MarcarDBSujo(p)
}

// passarSessao conta o tempo. Parado sem fazer nada não entra: quem conversa na praça não estraga a própria média.
func (m *Mundo) passarSessao(p *Jogador, dt int64) {
	if s := p.D.Sessao; s != nil {
		s.Ate = m.Agora
	}
	if dt <= 0 {
		return
	}
	a := m.Atividade(p)
	if a == AtividadeEsperando || a == AtividadeCaido {
		return
	}
	m.naSessao(p, func(s *Sessao) {
		mais(&s.Tempos, a, dt)
		s.modo(m.Controle(p)).Ativo += dt
		if s.Janela.Ativo >= janelaRitmo {
			velha := s.Janela
			s.Anterior, s.Janela = &velha, JanelaRitmo{}
		}
		s.Janela.Ativo += dt
	})
}

// retomarSessao decide, na entrada do personagem no mundo, se a sessão continua ou se começa outra.
func (m *Mundo) retomarSessao(p *Jogador) {
	if m.Moradores[p.D.ID] {
		p.D.Sessao = nil
		return
	}
	if s := p.D.Sessao; s != nil && m.Agora-s.Ate < pausaDaSessao && s.Desde <= m.Agora && s.Curva == p.D.Curva {
		return
	}
	m.RecomecarSessao(p)
}

// RecomecarSessao fecha a contagem, com uma linha no diário, e abre outra.
func (m *Mundo) RecomecarSessao(p *Jogador) {
	if m.Moradores[p.D.ID] {
		return
	}
	if t := m.DizerSessao(p); t != "" {
		m.Evento(p, "sessao", "Sessão encerrada. "+t)
	}
	p.D.Sessao = m.novaSessao(p)
	p.sessaoVer++
	MarcarDBSujo(p)
}

// VersaoSessao muda sempre que a sessão muda: o transporte só monta a mensagem quando há novidade.
func (p *Jogador) VersaoSessao() uint64 { return p.sessaoVer }

// DizerSessao resume a sessão em uma linha, ou "" se nada aconteceu.
func (m *Mundo) DizerSessao(p *Jogador) string {
	s := p.D.Sessao
	if s == nil {
		return ""
	}
	var ativo int64
	for _, n := range s.Tempos {
		ativo += n
	}
	partes := []string{}
	xp := 0
	for _, n := range s.XP {
		xp += n
	}
	if xp > 0 {
		partes = append(partes, fmt.Sprintf("%d de experiência", xp))
	}
	if n := Contar(s.Conseguidos); n > 0 {
		partes = append(partes, fmt.Sprintf("%d item(ns)", n))
	}
	if n := somaOuro(s.Entradas) - somaOuro(s.Saidas); n != 0 {
		partes = append(partes, fmt.Sprintf("saldo de %+d de ouro", n))
	}
	if n := Contar(s.Abates); n > 0 {
		partes = append(partes, fmt.Sprintf("%d abate(s)", n))
	}
	if s.Quedas > 0 {
		partes = append(partes, fmt.Sprintf("%d queda(s)", s.Quedas))
	}
	if len(partes) == 0 {
		return ""
	}
	return fmt.Sprintf("Em %s de atividade: %s.", tempoCurto(ativo), strings.Join(partes, ", "))
}

// EstimativaNivel diz quanto falta para o próximo nível de uma perícia no ritmo medido.
type EstimativaNivel struct {
	Pericia  string `json:"pericia"`
	Nivel    int    `json:"nivel"` // o próximo
	Falta    int    `json:"falta"` // experiência
	PorHora  int    `json:"por_hora"`
	Segundos *int   `json:"segundos"`
	Motivo   string `json:"motivo,omitempty"`
}

// RitmoSessao é o que a atividade recente rende por hora.
type RitmoSessao struct {
	Segundos int               `json:"segundos"` // de atividade em que foi medido
	XP       int               `json:"xp"`
	Ouro     int64             `json:"ouro"` // saldo com o mundo, sem negócios entre jogadores
	Niveis   []EstimativaNivel `json:"niveis"`
}

// ParteSaida é a fatia de um modo na saída.
type ParteSaida struct {
	Segundos int `json:"segundos"`
	XP       int `json:"xp"`
	Abates   int `json:"abates"`
}

// SessaoSaida é a sessão como a tela e o agente a recebem.
type SessaoSaida struct {
	Desde          int64                 `json:"desde"`
	AtivoSegundos  int                   `json:"ativo_segundos"`
	TemposSegundos map[string]int        `json:"tempos_segundos"`
	Modos          map[string]ParteSaida `json:"modos"` // humano, rotina, agente
	XP             map[string]int        `json:"xp"`
	Ritmo          *RitmoSessao          `json:"ritmo"`
	SemRitmo       string                `json:"sem_ritmo,omitempty"`
	Itens          ItensSessao           `json:"itens"`
	Ouro           OuroSessao            `json:"ouro"`
	Luta           LutaSessao            `json:"luta"`
	Desgaste       map[string]int        `json:"desgaste"` // pontos por peça
	Quebras        int                   `json:"quebras"`
	FolegoSegundos int                   `json:"folego_segundos,omitempty"` // ausente em servidor sem fôlego
	Fins           []FimDePlano          `json:"fins"`
}

// ItensSessao separa o que entrou e saiu por motivo.
type ItensSessao struct {
	Conseguidos map[string]int `json:"conseguidos"`
	Comprados   map[string]int `json:"comprados"`
	Usados      map[string]int `json:"usados"`
	Vendidos    map[string]int `json:"vendidos"`
	Entregues   map[string]int `json:"entregues"`
}

// OuroSessao separa o ouro do mundo do que só passou entre jogadores.
type OuroSessao struct {
	Ganho    int64            `json:"ganho"`
	Gasto    int64            `json:"gasto"`
	Saldo    int64            `json:"saldo"`
	Entradas map[string]int64 `json:"entradas"`
	Saidas   map[string]int64 `json:"saidas"`
	Recebido int64            `json:"recebido"`
	Pago     int64            `json:"pago"`
	Retido   int64            `json:"retido"`
}

// LutaSessao é o combate da sessão.
type LutaSessao struct {
	Dano      int            `json:"dano"`
	Sofrido   int            `json:"sofrido"`
	Curado    int            `json:"curado"`
	Descansou int            `json:"descansou"`
	PorSeg    float64        `json:"dano_por_segundo"` // no tempo lutando
	Abates    map[string]int `json:"abates"`
	Quedas    int            `json:"quedas"`
}

var nomeDoModo = map[Modo]string{"h": "humano", "r": "rotina", "a": "agente"}

func cheio[K comparable, V any](m map[K]V) map[K]V {
	if m == nil {
		return map[K]V{}
	}
	return copiarMapa(m)
}

// DadosSessao monta a saída, ou nil para quem não tem sessão.
func DadosSessao(m *Mundo, p *Jogador) *SessaoSaida {
	s := p.D.Sessao
	if s == nil {
		return nil
	}
	o := &SessaoSaida{
		Desde: s.Desde, TemposSegundos: map[string]int{}, Modos: map[string]ParteSaida{}, XP: map[string]int{},
		Itens: ItensSessao{cheio(s.Conseguidos), cheio(s.Comprados), cheio(s.Usados), cheio(s.Vendidos), cheio(s.Entregues)},
		Ouro: OuroSessao{
			Ganho: somaOuro(s.Entradas), Gasto: somaOuro(s.Saidas), Entradas: cheio(s.Entradas), Saidas: cheio(s.Saidas),
			Recebido: s.Recebido, Pago: s.Pago, Retido: s.Retido,
		},
		Luta: LutaSessao{
			Dano: jsRound(s.Dano), Sofrido: jsRound(s.Sofrido), Curado: jsRound(s.Curado), Descansou: jsRound(s.Descansou),
			Abates: cheio(s.Abates), Quedas: s.Quedas,
		},
		Desgaste: map[string]int{}, Quebras: s.Quebras, FolegoSegundos: int(s.Folego / 1000),
		Fins: append([]FimDePlano{}, s.Fins...),
	}
	o.Ouro.Saldo = o.Ouro.Ganho - o.Ouro.Gasto
	var ativo int64
	for k, n := range s.Tempos {
		ativo += n
		o.TemposSegundos[string(k)] = int(n / 1000)
	}
	o.AtivoSegundos = int(ativo / 1000)
	for k, q := range s.Modos {
		if nome := nomeDoModo[k]; nome != "" && q != nil {
			o.Modos[nome] = ParteSaida{Segundos: int(q.Ativo / 1000), XP: q.XP, Abates: q.Abates}
		}
	}
	for k, n := range s.XP {
		o.XP[string(k)] = n
	}
	for k, n := range s.Desgaste {
		if n >= 1 {
			o.Desgaste[k] = int(n)
		}
	}
	if t := s.Tempos[AtividadeLutando]; t >= 1000 {
		o.Luta.PorSeg = math.Round(s.Dano/(float64(t)/1000)*10) / 10
	}
	o.Ritmo, o.SemRitmo = m.ritmoDaSessao(p, s)
	return o
}

func (m *Mundo) ritmoDaSessao(p *Jogador, s *Sessao) (*RitmoSessao, string) {
	ativo, ouro, xp := s.Janela.Ativo, s.Janela.Ouro, copiarMapa(s.Janela.XP)
	if a := s.Anterior; a != nil {
		ativo += a.Ativo
		ouro += a.Ouro
		for k, n := range a.XP {
			mais(&xp, k, n)
		}
	}
	if ativo < ritmoMinimo {
		return nil, fmt.Sprintf("O ritmo aparece com %d minutos de atividade.", ritmoMinimo/60_000)
	}
	porHora := func(n float64) float64 { return n * float64(horaMs) / float64(ativo) }
	r := &RitmoSessao{Segundos: int(ativo / 1000), Ouro: int64(math.Round(porHora(float64(ouro)))), Niveis: []EstimativaNivel{}}
	var muda int64 // ms de atividade até o rendimento mudar; 0 se não muda
	if f := m.folego(p); f != nil {
		muda = f.resta()
		if f.rende() == 1 && f.Descanso > 0 {
			muda = min64(muda, f.Descanso)
		}
	}
	total := 0
	for _, k := range ordemPericias {
		n := xp[Pericia(k)]
		if n <= 0 {
			continue
		}
		total += n
		e := EstimativaNivel{Pericia: k, PorHora: jsRound(porHora(float64(n)))}
		nivel := m.Nivel(p, Pericia(k))
		if nivel >= NIVEL_MAXIMO {
			e.Nivel, e.Motivo = nivel, "já está no nível máximo"
			r.Niveis = append(r.Niveis, e)
			continue
		}
		e.Nivel, e.Falta = nivel+1, XpDoNivel(nivel+1)-p.D.XP[Pericia(k)]
		seg := float64(e.Falta) * float64(ativo) / float64(n) / 1000
		if seg > longeDemais {
			e.Motivo = "longe demais para estimar neste ritmo"
		} else {
			e.Segundos = ptrInt(int(math.Ceil(seg)))
			if muda > 0 && seg*1000 > float64(muda) {
				e.Motivo = "o rendimento do fôlego muda antes disso"
			}
		}
		r.Niveis = append(r.Niveis, e)
	}
	r.XP = jsRound(porHora(float64(total)))
	return r, ""
}
