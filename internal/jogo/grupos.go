// Grupos: até 5 personagens, jogados por gente ou por agentes, com as mesmas regras.
// Porte de src/grupos.ts.

package jogo

import (
	"fmt"
	"sort"
	"strings"
)

// MAX_GRUPO é o tamanho máximo de um grupo.
const MAX_GRUPO = 5

const (
	validadeConvite = 120_000
	esperaRecusa    = 60_000
	perto           = 20
	esperaLider     = 60_000 // quem lidera e sai do vale tem este tempo para voltar antes de perder a liderança
)

// Membro é alguém do grupo (id e nome do personagem).
type Membro struct {
	ID   int64  `json:"id"`
	Nome string `json:"nome"`
}

// Grupo é um grupo de personagens.
type Grupo struct {
	ID      int64    `json:"id"`
	Lider   int64    `json:"lider"`
	Membros []Membro `json:"membros"`
	Vez     int      `json:"vez"`
}

func igualNome(a, b string) bool {
	return strings.ToLower(a) == strings.ToLower(strings.TrimSpace(b))
}

// Grupos guarda os grupos do vale, os convites pendentes e as conversas de grupo.
type Grupos struct {
	Mundo        *Mundo
	Banco        *Banco
	Todos        map[int64]*Grupo
	DoPersonagem map[int64]*Grupo
	Convites     map[int64]map[int64]int64 // convidado → quem convidou → validade
	Recusas      map[string]int64          // "quem>convidado" → até quando não pode insistir
	Falas        map[int64][]Fala
	Proximo      int64
	semLider     map[int64]int64 // grupo → desde quando quem lidera está fora do vale
	conferirEm   int64
}

// NewGrupos monta os grupos a partir do que está gravado no banco.
func NewGrupos(mundo *Mundo, banco *Banco) *Grupos {
	g := &Grupos{
		Mundo:        mundo,
		Banco:        banco,
		Todos:        map[int64]*Grupo{},
		DoPersonagem: map[int64]*Grupo{},
		Convites:     map[int64]map[int64]int64{},
		Recusas:      map[string]int64{},
		Falas:        map[int64][]Fala{},
		Proximo:      1,
		semLider:     map[int64]int64{},
	}
	var salvos []*Grupo
	if banco.Ler("grupos", &salvos) {
		for _, gr := range salvos {
			if gr == nil {
				continue
			}
			g.Todos[gr.ID] = gr
			if gr.ID+1 > g.Proximo {
				g.Proximo = gr.ID + 1
			}
			for _, m := range gr.Membros {
				g.DoPersonagem[m.ID] = gr
			}
		}
	}
	return g
}

func (g *Grupos) gravar() {
	lista := make([]*Grupo, 0, len(g.Todos))
	for _, gr := range g.Todos {
		lista = append(lista, gr)
	}
	sort.SliceStable(lista, func(i, j int) bool { return lista[i].ID < lista[j].ID })
	_ = g.Banco.Gravar("grupos", lista)
}

// De devolve o grupo do personagem, ou nil.
func (g *Grupos) De(p *Jogador) *Grupo {
	return g.DoPersonagem[p.D.ID]
}

// GrupoID devolve o ID do grupo da conta (0 se estiver solo).
func (g *Grupos) GrupoID(conta int64) int64 {
	if gr := g.DoPersonagem[conta]; gr != nil {
		return gr.ID
	}
	return 0
}

// TemConvites informa em O(1) se há convites pendentes (possivelmente expirados) para a conta.
func (g *Grupos) TemConvites(conta int64) bool {
	return len(g.Convites[conta]) > 0
}

func (g *Grupos) definirGrupoJogador(conta, grupoID int64) {
	if g.Mundo != nil {
		if p := g.Mundo.Jogadores[conta]; p != nil {
			p.grupoID = grupoID
		}
	}
}

// Presentes são os membros que estão no mundo agora, inclusive o próprio.
func (g *Grupos) Presentes(gr *Grupo) []*Jogador {
	out := make([]*Jogador, 0, len(gr.Membros))
	for _, m := range gr.Membros {
		if p := g.Mundo.Jogadores[m.ID]; p != nil {
			out = append(out, p)
		}
	}
	return out
}

// PertoNaSala são os membros presentes na mesma sala (`SalaID == salaID`) a até `dist` casas de `onde`.
func (g *Grupos) PertoNaSala(gr *Grupo, onde Ponto, salaID uint32, dist ...int) []*Jogador {
	d := perto
	if len(dist) > 0 {
		d = dist[0]
	}
	out := []*Jogador{}
	for _, p := range g.Presentes(gr) {
		if p.SalaID == salaID && maxInt(absInt(p.X-onde.X), absInt(p.Y-onde.Y)) <= d {
			out = append(out, p)
		}
	}
	return out
}

// Perto são os membros presentes na sala atual do mundo a até `dist` casas de `onde`.
func (g *Grupos) Perto(gr *Grupo, onde Ponto, dist ...int) []*Jogador {
	return g.PertoNaSala(gr, onde, g.Mundo.sala, dist...)
}

func (g *Grupos) avisar(gr *Grupo, tipo, texto string) {
	for _, p := range g.Presentes(gr) {
		g.Mundo.Evento(p, tipo, texto)
		MarcarEuSujo(p, EuDicas)
	}
}

// ConvitesPara lista os convites ainda válidos que o personagem recebeu.
func (g *Grupos) ConvitesPara(p *Jogador) []Membro {
	c := g.Convites[p.D.ID]
	if c == nil {
		return []Membro{}
	}
	for id, ate := range c {
		if ate < g.Mundo.Agora || g.Mundo.Jogadores[id] == nil {
			delete(c, id)
		}
	}
	ids := make([]int64, 0, len(c))
	for id := range c {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	out := make([]Membro, 0, len(ids))
	for _, id := range ids {
		q := g.Mundo.Jogadores[id]
		if q == nil {
			continue
		}
		out = append(out, Membro{ID: id, Nome: q.D.Nome})
	}
	return out
}

// Convidar manda um convite para o personagem com esse nome.
func (g *Grupos) Convidar(p *Jogador, nome string) Resultado {
	grupo := g.De(p)
	var q *Jogador
	ids := make([]int64, 0, len(g.Mundo.Jogadores))
	for id := range g.Mundo.Jogadores {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		j := g.Mundo.Jogadores[id]
		if igualNome(j.D.Nome, nome) {
			q = j
			break
		}
	}
	if grupo != nil && grupo.Lider != p.D.ID {
		return Falha("Só quem lidera o grupo pode convidar.")
	}
	if grupo != nil && len(grupo.Membros) >= MAX_GRUPO {
		return Falha(fmt.Sprintf("O grupo já tem %d membros.", MAX_GRUPO))
	}
	if q == nil {
		return Falha(fmt.Sprintf("%s não está no vale agora.", nome))
	}
	if q == p {
		return Falha("Você não pode convidar a si mesmo.")
	}
	if g.Mundo.Moradores[q.D.ID] {
		return Falha("Moradores do vale não entram em grupos.")
	}
	if g.De(q) != nil {
		return Falha(fmt.Sprintf("%s já está em um grupo.", q.D.Nome))
	}
	chave := fmt.Sprintf("%d>%d", p.D.ID, q.D.ID)
	if g.Recusas[chave] > g.Mundo.Agora {
		return Falha(fmt.Sprintf("%s recusou há pouco. Espere um minuto para convidar de novo.", q.D.Nome))
	}
	atuais := g.ConvitesPara(q)
	for _, c := range atuais {
		if c.ID == p.D.ID {
			return Falha(fmt.Sprintf("%s ainda não respondeu ao seu convite.", q.D.Nome))
		}
	}
	if len(atuais) >= 5 {
		return Falha(fmt.Sprintf("%s já tem convites demais esperando.", q.D.Nome))
	}
	c := g.Convites[q.D.ID]
	if c == nil {
		c = map[int64]int64{}
		g.Convites[q.D.ID] = c
	}
	c[p.D.ID] = g.Mundo.Agora + validadeConvite
	g.Mundo.Evento(q, "convite", fmt.Sprintf("%s convidou você para um grupo.", p.D.Nome))
	return Resultado{Ok: true}
}

// Responder aceita ou recusa um convite. Sem nome, vale o convite mais recente.
func (g *Grupos) Responder(p *Jogador, aceita bool, nome ...string) Resultado {
	n := ""
	if len(nome) > 0 {
		n = nome[0]
	}
	l := g.ConvitesPara(p)
	var c *Membro
	if n != "" {
		for i := range l {
			if igualNome(l[i].Nome, n) {
				c = &l[i]
				break
			}
		}
	} else if len(l) > 0 {
		c = &l[len(l)-1]
	}
	if c == nil {
		if n != "" {
			return Falha(fmt.Sprintf("Não há convite de %s.", n))
		}
		return Falha("Não há convites esperando resposta.")
	}
	if aceita && g.De(p) != nil {
		return Falha("Saia do grupo atual antes de entrar em outro.")
	}
	if cs := g.Convites[p.D.ID]; cs != nil {
		delete(cs, c.ID)
	}
	quem := g.Mundo.Jogadores[c.ID]
	if quem == nil {
		return Falha(fmt.Sprintf("Não há convite de %s.", c.Nome))
	}
	if !aceita {
		for k, ate := range g.Recusas {
			if ate <= g.Mundo.Agora {
				delete(g.Recusas, k)
			}
		}
		g.Recusas[fmt.Sprintf("%d>%d", c.ID, p.D.ID)] = g.Mundo.Agora + esperaRecusa
		g.Mundo.Evento(quem, "resposta_grupo", fmt.Sprintf("%s recusou o convite.", p.D.Nome))
		return Resultado{Ok: true}
	}
	gr := g.De(quem)
	if gr != nil && gr.Lider != c.ID {
		return Falha(fmt.Sprintf("%s não lidera mais um grupo. Peça outro convite.", c.Nome))
	}
	if gr != nil && len(gr.Membros) >= MAX_GRUPO {
		return Falha("Esse grupo já encheu.")
	}
	if gr == nil {
		gr = &Grupo{ID: g.Proximo, Lider: c.ID, Membros: []Membro{{ID: c.ID, Nome: c.Nome}}, Vez: 0}
		g.Proximo++
		g.Todos[gr.ID] = gr
		g.DoPersonagem[c.ID] = gr
		g.definirGrupoJogador(c.ID, gr.ID)
	}
	gr.Membros = append(gr.Membros, Membro{ID: p.D.ID, Nome: p.D.Nome})
	g.DoPersonagem[p.D.ID] = gr
	g.definirGrupoJogador(p.D.ID, gr.ID)
	delete(g.Convites, p.D.ID)
	g.gravar()
	liderNome := ""
	for _, m := range gr.Membros {
		if m.ID == gr.Lider {
			liderNome = m.Nome
			break
		}
	}
	g.avisar(gr, "resposta_grupo", fmt.Sprintf("%s entrou no grupo de %s.", p.D.Nome, liderNome))
	return Resultado{Ok: true}
}

// Sair tira o personagem do grupo.
func (g *Grupos) Sair(p *Jogador) Resultado {
	gr := g.De(p)
	if gr == nil {
		return Falha("Você não está em um grupo.")
	}
	g.remover(gr, p.D.ID)
	g.Mundo.Evento(p, "grupo", "Você saiu do grupo.")
	return Resultado{Ok: true}
}

// Expulsar remove outro membro do grupo (só quem lidera).
func (g *Grupos) Expulsar(p *Jogador, nome string) Resultado {
	gr := g.De(p)
	if gr == nil || gr.Lider != p.D.ID {
		return Falha("Só quem lidera o grupo pode remover alguém.")
	}
	var m *Membro
	for i := range gr.Membros {
		if igualNome(gr.Membros[i].Nome, nome) {
			m = &gr.Membros[i]
			break
		}
	}
	if m == nil {
		return Falha(fmt.Sprintf("%s não está no seu grupo.", nome))
	}
	if m.ID == p.D.ID {
		return Falha("Para deixar o grupo, use sair.")
	}
	id := m.ID
	g.remover(gr, id)
	if q := g.Mundo.Jogadores[id]; q != nil {
		g.Mundo.Evento(q, "grupo", "Você foi removido do grupo.")
	}
	return Resultado{Ok: true}
}

func (g *Grupos) remover(gr *Grupo, id int64) {
	var m Membro
	achou := false
	for _, q := range gr.Membros {
		if q.ID == id {
			m = q
			achou = true
			break
		}
	}
	if !achou {
		return
	}
	filtered := gr.Membros[:0]
	for _, q := range gr.Membros {
		if q.ID != id {
			filtered = append(filtered, q)
		}
	}
	gr.Membros = filtered
	delete(g.DoPersonagem, id)
	g.definirGrupoJogador(id, 0)
	if len(gr.Membros) < 2 {
		g.avisar(gr, "grupo", fmt.Sprintf("%s saiu e o grupo se desfez.", m.Nome))
		for _, q := range gr.Membros {
			delete(g.DoPersonagem, q.ID)
			g.definirGrupoJogador(q.ID, 0)
		}
		delete(g.Todos, gr.ID)
		delete(g.Falas, gr.ID)
		delete(g.semLider, gr.ID)
	} else {
		if gr.Lider == id {
			lider := gr.Membros[0].ID
			if presentes := g.Presentes(gr); len(presentes) > 0 {
				lider = presentes[0].D.ID
			}
			gr.Lider = lider
		}
		liderNome := ""
		for _, q := range gr.Membros {
			if q.ID == gr.Lider {
				liderNome = q.Nome
				break
			}
		}
		g.avisar(gr, "grupo", fmt.Sprintf("%s saiu do grupo. Quem lidera é %s.", m.Nome, liderNome))
	}
	g.gravar()
}

// Tick passa a liderança adiante quando quem lidera sai do vale e não volta a tempo.
// Sem isso, ninguém mais poderia convidar nem remover. Se não há ninguém no vale, espera alguém voltar.
func (g *Grupos) Tick() {
	t := g.Mundo.Agora
	if t < g.conferirEm {
		return
	}
	g.conferirEm = t + 1000
	mudou := false
	for id, gr := range g.Todos {
		if g.Mundo.Jogadores[gr.Lider] != nil {
			delete(g.semLider, id)
			continue
		}
		desde, ok := g.semLider[id]
		if !ok {
			g.semLider[id] = t
			continue
		}
		presentes := g.Presentes(gr)
		if t-desde < esperaLider || len(presentes) == 0 {
			continue
		}
		novo := presentes[0]
		gr.Lider = novo.D.ID
		delete(g.semLider, id)
		mudou = true
		g.avisar(gr, "grupo", fmt.Sprintf("Quem liderava saiu do vale. Agora quem lidera é %s.", novo.D.Nome))
	}
	if mudou {
		g.gravar()
	}
}

// RegistrarFala guarda uma fala no histórico do grupo (máximo 30).
func (g *Grupos) RegistrarFala(gr *Grupo, f Fala) {
	l := append(g.Falas[gr.ID], f)
	if len(l) > 30 {
		l = l[len(l)-30:]
	}
	g.Falas[gr.ID] = l
}

// FalasDe devolve as falas do grupo do personagem.
func (g *Grupos) FalasDe(p *Jogador) []Fala {
	gr := g.De(p)
	if gr == nil {
		return []Fala{}
	}
	if l := g.Falas[gr.ID]; l != nil {
		return l
	}
	return []Fala{}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func max64i(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
