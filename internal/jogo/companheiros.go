// Companheiros: personagens do servidor que completam o time numa masmorra. Só existem dentro da sala, não têm
// conta, não vão para o banco e não recebem prêmio. Jogam pelas mesmas regras de todos: andam, comem, desviam e
// golpeiam pelos mesmos comandos de uma pessoa.

package jogo

import (
	"math"
	"strconv"
)

const (
	companheiroAtento = 0.75 // chance de perceber cada golpe anunciado
	companheiroReage  = 350  // ms entre o aviso e a reação

	// ultimoIDDeRede é o maior número que cabe num ID do VEP-v2. Os companheiros contam dele para baixo, longe das contas.
	ultimoIDDeRede = 0x1FFFFFFF
)

var nomesCompanheiros = []string{"Téo", "Rosa", "Dito", "Lina", "Nilo"}

type companheiro struct {
	p      *Jogador
	atento float64
	viu    map[any]bool // decisão por golpe: percebeu ou não
	espera int64
}

// novoCompanheiro cria um personagem sem conta, com o nível e o equipamento pedidos.
func (mm *Masmorra) novoCompanheiro(n, nivel int, po *portaMasmorra) *companheiro {
	m := mm.mundo
	mm.proxBot++
	id := -mm.proxBot
	d := &DadosPersonagem{
		ID: id, Nome: nomesCompanheiros[n%len(nomesCompanheiros)] + " (bot)", Aparencia: AparenciaDe(uint32(mm.proxBot * 7919)),
		XP: map[Pericia]int{}, Mochila: map[string]int{}, Cofre: map[string]int{}, Equipado: map[Slot]string{},
		Quadros: map[string]*Quadro{}, Contratos: []Contrato{}, Grimorio: map[string]Plano{},
		Desgaste: map[string]float64{}, Instintos: InstintosPadrao, Historia: &HistoriaDeVida{Balanco: *novoBalanco(m.Agora)},
	}
	for k := range PERICIAS {
		d.XP[Pericia(k)] = 0
	}
	d.XP[PericiaCombate] = XpDoNivel(nivel)
	vestir(d, nivel)
	p := &Jogador{
		Corpo: m.corpo("j"+strconv.FormatInt(ultimoIDDeRede+id, 10), po.Sala.X, po.Sala.Y), D: d, Evitar: map[string]int64{},
		Eventos: []Evento{}, Balanco: novoBalanco(m.Agora), Relogio: m.Agora, RegenEm: m.Agora + 1000, Recentes: []Plano{},
		LookVer: 1, Mudou: MudPos | MudVida | MudMaxVidaLv | MudAcao | MudLook,
	}
	p.Classe = "j"
	d.Vida = float64(m.VidaMaxima(p))
	return &companheiro{p: p, atento: companheiroAtento, viu: map[any]bool{}}
}

func (r *companheiro) percebe(m *Mundo, chave any, chance float64) bool {
	v, ok := r.viu[chave]
	if !ok {
		v = m.sorte() < chance
		r.viu[chave] = v
	}
	return v
}

func (r *companheiro) mover(m *Mundo, x, y int) {
	if ehBot(r.p.D.ID) {
		m.Mover(r.p, x, y)
		return
	}
	dx, dy := sinal(x), sinal(y)
	if dx == 0 && dy == 0 {
		r.p.Direcao = nil
		return
	}
	r.p.Direcao = &Direcao{X: dx, Y: dy}
}

func (r *companheiro) fugir(m *Mundo, x, y int) {
	melhor, nota := [2]int{}, -1.0
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			if (dx == 0 && dy == 0) || !m.Mapa.PodePasso(r.p.X, r.p.Y, dx, dy) {
				continue
			}
			n := float64(cheb(r.p.X+dx, r.p.Y+dy, x, y))
			if dx != 0 && dy != 0 {
				n -= 0.5
			}
			if n > nota {
				melhor, nota = [2]int{dx, dy}, n
			}
		}
	}
	r.mover(m, melhor[0], melhor[1])
}

func (r *companheiro) mirar(m *Mundo, id string) {
	if r.p.Direcao != nil {
		r.mover(m, 0, 0)
	}
	if r.p.Foco == nil || r.p.Foco.ID != id {
		if ehBot(r.p.D.ID) {
			m.Mirar(r.p, id)
		} else {
			r.p.Foco = &Foco{Tipo: "atacar", ID: id}
		}
	}
}

// rumo anda em linha reta até a casa e para nela: a sala não tem obstáculos.
func (r *companheiro) rumo(m *Mundo, x, y int) {
	r.p.Foco, r.p.Rota = nil, nil
	r.mover(m, x-r.p.X, y-r.p.Y)
}

// desviar tira o companheiro do chão marcado e da pancada. Devolve as casas que ele viu em perigo e se já agiu.
func (r *companheiro) desviar(cv *Covil) (map[[2]int]bool, bool) {
	m, p, c := cv.mundo, r.p, cv.Chefe
	perigo := map[[2]int]bool{}
	for _, a := range cv.chao {
		if m.Agora >= a.desde+companheiroReage && r.percebe(m, [1]int64{a.desde}, r.atento) {
			perigo[[2]int{a.x, a.y}] = true
		}
	}
	if perigo[[2]int{p.X, p.Y}] {
		x, y, perto := p.X, p.Y, math.MaxInt
		for i := cv.Sala.X; i < cv.Sala.X+cv.Sala.L; i++ {
			for j := cv.Sala.Y; j < cv.Sala.Y+cv.Sala.A; j++ {
				if d := cheb(p.X, p.Y, i, j)*2 + absInt(p.X-i) + absInt(p.Y-j); !perigo[[2]int{i, j}] && d < perto {
					x, y, perto = i, j, d
				}
			}
		}
		r.rumo(m, x, y)
		return perigo, true
	}
	if a := c.Aviso; a != nil && m.Agora >= a.Desde+companheiroReage && cheb(p.X, p.Y, a.X, a.Y) <= a.Raio+1 && r.percebe(m, a.Desde, r.atento) {
		if cheb(p.X, p.Y, a.X, a.Y) <= a.Raio {
			p.Foco = nil
			r.fugir(m, a.X, a.Y)
		} else {
			r.mover(m, 0, 0)
		}
		return perigo, true
	}
	return perigo, false
}

// avancar golpeia a chefe, sem atravessar o perigo que viu.
func (r *companheiro) avancar(cv *Covil, perigo map[[2]int]bool) {
	m, p, c := cv.mundo, r.p, cv.Chefe
	if cheb(p.X, p.Y, c.X, c.Y) > 1 {
		for q := range perigo {
			if cheb(q[0], q[1], p.X, p.Y) <= 1 {
				p.Foco = nil
				r.mover(m, 0, 0)
				return
			}
		}
	}
	r.mirar(m, c.ID)
}

// jogar decide o próximo gesto: comer, desviar, socorrer, quebrar casulo ou golpear a chefe.
func (r *companheiro) jogar(cv *Covil) {
	p, m := r.p, cv.mundo
	if !cv.Luta("", p) || p.RenasceEm != 0 {
		return
	}
	if ehBot(p.D.ID) {
		if p.D.Vida < float64(m.VidaMaxima(p))*0.55 {
			for _, k := range []string{"dourado_assado", "pocao_vida", "peixe_lua_assado"} {
				if p.D.Mochila[k] > 0 {
					m.Comer(p, k)
				}
			}
		}
	} else {
		m.curar(p)
	}
	if m.Agora < r.espera {
		return
	}
	r.espera = m.Agora + 100
	if cv.luta != nil {
		cv.luta.ajudar(r)
		return
	}
	mirar := func(id string) { r.mirar(m, id) }
	c := cv.Chefe
	if cv.presos[p] != nil {
		if p.Foco == nil {
			mirar(cv.presos[p].ID)
		}
		return
	}
	if cv.escorandoAt != 0 && (r.percebe(m, cv.escorandoAt, r.atento+0.08) || cheb(p.X, p.Y, c.X, c.Y) <= 1) {
		mirar(c.ID)
		return
	}
	if a := c.Aviso; a != nil && m.Agora >= a.Desde+companheiroReage && cheb(p.X, p.Y, a.X, a.Y) <= a.Raio && r.percebe(m, a.Desde, r.atento) {
		p.Foco = nil
		r.fugir(m, a.X, a.Y)
		return
	}
	for _, a := range cv.chao {
		if a.x == p.X && a.y == p.Y && m.Agora >= a.em-raizAviso+companheiroReage && r.percebe(m, a.em, r.atento*0.8) {
			p.Foco = nil
			r.fugir(m, a.x, a.y)
			return
		}
	}
	if a := c.Aviso; a != nil && cheb(p.X, p.Y, a.X, a.Y) <= a.Raio+1 && r.viu[a.Desde] { // já fora: espera cair
		r.mover(m, 0, 0)
		return
	}
	for _, q := range cv.dentro {
		if x := cv.presos[q]; x != nil && (!ehBot(q.D.ID) || r.percebe(m, x.ID, 0.6)) { // gente primeiro
			mirar(x.ID)
			return
		}
	}
	if len(cv.casulos) > 0 {
		mirar(cv.casulos[0].ID)
		return
	}
	mirar(c.ID)
}
