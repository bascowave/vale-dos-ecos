// Ritmo da história: em que dia cada perfil de jogador termina cada capítulo, e o que o segura entre um e outro.
// Contratos, missões, confiança, fôlego, níveis e prêmios são os do jogo, num mundo em memória. Só o tempo de cada
// ação é de tabela, sem andar pelo mapa: 30 dias levam segundos. As premissas estão nas constantes abaixo.
// Uso: go run ./cmd/simular-historia [-dias 30] [-sementes 5] [-minutos 0] [-vitorias -1] [-aproveita 0.65] [-csv]
package main

import (
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"
	"sort"
	"strings"
	"sync"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

const (
	entreColetas  = 0.6  // segundos de um ponto ao outro, como na previsão do jogo
	entreLutas    = 3.0  // segundos até o próximo alvo, como na previsão do jogo
	comidaPorLuta = 1.28 // pescar e assar o que se come: na partida de 25/12/2026, 124 peixes em 109 abates
	minutoVisita  = 3.0
	minutoDesafio = 5.0  // ida, preparo e perto de 1 minuto de luta; com 12 comidas boas vence sempre
	minutoEvento  = 10.0 // espera e luta de um evento
	minutoChefe   = 15.0
	grupoDoChefe  = 3 // quantos vencem o Guardião; quem joga só fica parado nesse capítulo
)

type perfil struct {
	nome     string
	minutos  float64 // conectado por dia
	grupo    int     // pessoas que caçam juntas, todas no mesmo ponto da história
	vitorias int     // vitórias cheias por dia, em eventos
}

var perfis = []perfil{
	{"agente rápido", 24 * 60, 1, 2},
	{"humano", 90, 1, 1},
	{"cooperativo", 90, 3, 1},
}

type capitulo struct {
	quadro string
	n      int
}

// acabou interrompe a simulação no meio de qualquer tarefa quando os dias terminam.
type acabou struct{}

type sim struct {
	m         *jogo.Mundo
	p         *jogo.Jogador
	pf        perfil
	sorte     *rand.Rand
	aproveita float64
	dias      int
	dia       int
	resta     float64 // segundos que ainda há para jogar hoje
	equipando bool
	uso       string             // em que se está gastando o tempo agora
	tempo     map[string]float64 // segundos conectados por uso
	treinando jogo.Pericia       // de quem é o treino em curso; o que ele obriga a treinar conta para a outra perícia
	treino    map[jogo.Pericia]float64
	fim       map[capitulo]float64
	niveis    map[jogo.Pericia]int
}

// ===== relógio =====

func (s *sim) gastar(seg float64, folego bool) {
	conectado := seg
	if folego {
		conectado = seg / s.aproveita
		if f := s.p.D.Folego; f != nil {
			if f.Gasto < jogo.FOLEGO_CHEIO {
				f.Descanso = max(0, f.Descanso-int64(seg*1000))
			}
			f.Gasto += int64(seg * 1000)
		}
	}
	s.tempo[s.uso] += conectado
	if s.uso == "treino" {
		s.treino[s.treinando] += conectado
	}
	s.resta -= conectado
	s.m.Agora += int64(conectado * 1000)
	if s.resta <= 0 {
		s.novoDia()
	}
}

func (s *sim) novoDia() {
	s.dia++
	if s.dia > s.dias {
		panic(acabou{})
	}
	s.m.Agora = inicio + int64(s.dia-1)*86_400_000
	s.resta = s.pf.minutos * 60
	jogo.DadosFolego(s.m, s.p) // vira o dia do fôlego
	s.m.Contratos.Renovar(s.p)
	for range s.pf.vitorias {
		s.vitoriaCheia(jogo.ModeloInvasaoPrado)
	}
}

func (s *sim) agora() float64 {
	return float64(s.dia-1) + 1 - s.resta/(s.pf.minutos*60)
}

func (s *sim) no(uso string, f func()) {
	antes := s.uso
	s.uso = uso
	f()
	s.uso = antes
}

// rende devolve o rendimento de experiência e de itens agora.
func (s *sim) rende() (xp, item float64) {
	d := jogo.DadosFolego(s.m, s.p)
	r := float64(d.Rendimento) / 100
	if d.Descanso > 0 {
		return 1 + jogo.BONUS_DESCANSO, r
	}
	return r, r
}

func (s *sim) inteiro(v float64) int {
	n := math.Floor(v)
	if s.sorte.Float64() < v-n {
		n++
	}
	return int(n)
}

func (s *sim) nivel(per jogo.Pericia) int { return s.m.Nivel(s.p, per) }

// vitoriaCheia paga o que valorDaVitoria paga no jogo.
func (s *sim) vitoriaCheia(id jogo.ModeloId) {
	n := s.nivel(jogo.PericiaCombate)
	if n < jogo.MODELOS[id].Minimo {
		return
	}
	s.no("eventos", func() { s.gastar(minutoEvento*60, false) })
	s.premioCheio(string(id), n)
}

func (s *sim) premioCheio(id string, n int) {
	if s.p.D.Folego.Vitorias >= jogo.VITORIAS_CHEIAS {
		return
	}
	s.p.D.Folego.Vitorias++
	horas := float64(jogo.MINUTOS_DA_VITORIA[id]) / 60
	base := min(n, jogo.NIVEL_MAXIMO-1)
	xp := min(int(horas*jogo.CACA_XP_POR_HORA*float64(n)), jogo.XpDoNivel(base+1)-jogo.XpDoNivel(base))
	s.m.GanharXp(s.p, jogo.PericiaCombate, xp)
	s.m.GanharOuro(s.p, int64(horas*jogo.CACA_OURO_POR_HORA*float64(n)))
}

// ===== ações =====

func slotDa(per jogo.Pericia) jogo.Slot {
	for _, sl := range []jogo.Slot{jogo.SlotMachado, jogo.SlotPicareta, jogo.SlotVara, jogo.SlotFoice} {
		if jogo.PERICIA_DO_SLOT[sl] == per {
			return sl
		}
	}
	return ""
}

func (s *sim) tempoColeta(r jogo.Recurso) float64 {
	bonus := jogo.ITENS[s.p.D.Equipado[slotDa(r.Pericia)]].Rapidez + math.Min(0.25, math.Max(0, float64(s.nivel(r.Pericia)-r.Nivel))*0.012)
	return float64(r.Tempo)/1000*(1-bonus) + entreColetas
}

func (s *sim) tempoLuta(tipo string, pessoas int) float64 {
	c, k := jogo.CRIATURAS[tipo], float64(pessoas)
	golpe := math.Max(1, s.m.Ataque(s.p)*100/(100+4*float64(c.Defesa))) * k
	luta := (math.Ceil(float64(c.Vida)/golpe)-1)*jogo.GOLPE/1000 + entreLutas
	if k == 1 {
		luta = math.Min(luta, jogo.Esforco("cacar", tipo))
	}
	return luta * comidaPorLuta
}

func (s *sim) coletar(id string) {
	r := jogo.RECURSOS[id]
	xp, item := s.rende()
	s.gastar(s.tempoColeta(r), true)
	s.m.GanharXp(s.p, r.Pericia, s.inteiro(float64(r.XP)*xp))
	if s.sorte.Float64() < item {
		s.p.D.Cofre[r.Item]++
	}
}

// xpPorAbate é a parte de cada um: o total cresce 40% por colega e é dividido.
func xpPorAbate(tipo string, pessoas int) float64 {
	k := float64(pessoas)
	return float64(jogo.CRIATURAS[tipo].XP) * (1 + 0.4*(k-1)) / k
}

// pessoasPara diz quantos caçam juntos: em grupo cada um recebe menos por abate, e só vale a pena se for mais rápido.
func (s *sim) pessoasPara(tipo string, porAbate func(pessoas int) float64) int {
	k := s.pf.grupo
	if porAbate(k)/s.tempoLuta(tipo, k) > porAbate(1)/s.tempoLuta(tipo, 1) {
		return k
	}
	return 1
}

func (s *sim) pessoasPeloSaque(tipo string) int {
	return s.pessoasPara(tipo, func(k int) float64 { return 1 / float64(k) })
}

func (s *sim) pessoasPelaXp(tipo string) int {
	return s.pessoasPara(tipo, func(k int) float64 { return xpPorAbate(tipo, k) })
}

// tempoSaque são os segundos de caça por unidade de um item.
func (s *sim) tempoSaque(tipo, item string) float64 {
	k := s.pessoasPeloSaque(tipo)
	return s.tempoLuta(tipo, k) * float64(k) / porAbate(tipo, item)
}

func (s *sim) cacar(tipo string, pessoas int) {
	c, k := jogo.CRIATURAS[tipo], float64(pessoas)
	xp, item := s.rende()
	s.gastar(s.tempoLuta(tipo, pessoas), true)
	s.m.GanharXp(s.p, jogo.PericiaCombate, s.inteiro(xpPorAbate(tipo, pessoas)*xp))
	s.m.GanharOuro(s.p, int64(s.inteiro(float64(c.Ouro[0]+c.Ouro[1])/2/k*item)))
	for _, q := range c.Saque {
		if s.sorte.Float64() < q.Chance*item/k {
			s.p.D.Cofre[q.Item] += q.Min + s.sorte.Intn(q.Max-q.Min+1)
		}
	}
	s.m.Contratos.Registrar(s.p, "cacar", tipo)
}

// fabricar faz n peças, buscando antes o que faltar.
func (s *sim) fabricar(item string, n int) {
	r := jogo.RECEITAS[item]
	s.garantir(jogo.PericiaOficio, r.Nivel)
	for falta := true; falta; { // treinar no meio pode gastar o que já se juntou
		falta = false
		for _, i := range chaves(r.Ingredientes) {
			if s.p.D.Cofre[i] < r.Ingredientes[i]*n {
				falta = true
				s.obter(i, r.Ingredientes[i]*n)
			}
		}
	}
	for range n {
		s.ouro(int64(r.Ouro))
		s.m.GastarOuro(s.p, int64(r.Ouro), "oficina")
		for i, q := range r.Ingredientes {
			s.p.D.Cofre[i] -= q
		}
		xp, _ := s.rende()
		s.gastar(float64(r.Tempo)/1000, true)
		s.m.GanharXp(s.p, jogo.PericiaOficio, s.inteiro(float64(r.XP)*xp))
		s.p.D.Cofre[item]++
		s.m.Contratos.Registrar(s.p, "fabricar", item)
	}
}

func (s *sim) ouro(n int64) {
	for s.p.D.Ouro < n {
		s.no("ouro", func() { id := s.melhorCaca(); s.cacar(id, s.pessoasPelaXp(id)) })
	}
}

// obter junta n unidades de um item: coleta, fabrica ou caça, treinando antes se faltar nível.
func (s *sim) obter(item string, n int) {
	for s.p.D.Cofre[item] < n {
		if id, r, ok := recursoDe(item); ok {
			s.garantir(r.Pericia, r.Nivel)
			s.coletar(id)
		} else if _, ok := jogo.RECEITAS[item]; ok {
			s.fabricar(item, n-s.p.D.Cofre[item])
		} else {
			c := s.quemLarga(item)
			s.garantir(jogo.PericiaCombate, jogo.CRIATURAS[c].Nivel-2)
			s.cacar(c, s.pessoasPeloSaque(c))
		}
	}
}

func recursoDe(item string) (string, jogo.Recurso, bool) {
	for _, id := range jogo.OrdemRecursos() {
		if r := jogo.RECURSOS[id]; r.Item == item {
			return id, r, true
		}
	}
	return "", jogo.Recurso{}, false
}

func porAbate(tipo, item string) float64 {
	v := 0.0
	for _, q := range jogo.CRIATURAS[tipo].Saque {
		if q.Item == item {
			v += q.Chance * float64(q.Min+q.Max) / 2
		}
	}
	return v
}

// quemLarga é a criatura comum que rende o item mais depressa entre as que dá para caçar, ou a mais fraca delas.
func (s *sim) quemLarga(item string) string {
	melhor, taxa, fraca := "", 0.0, ""
	for _, id := range jogo.OrdemCriaturas() {
		c := jogo.CRIATURAS[id]
		q := porAbate(id, item)
		if c.Chefe || q == 0 {
			continue
		}
		if fraca == "" {
			fraca = id
		}
		if t := 1 / s.tempoSaque(id, item); c.Nivel-2 <= s.nivel(jogo.PericiaCombate) && t > taxa {
			melhor, taxa = id, t
		}
	}
	if melhor == "" {
		return fraca
	}
	return melhor
}

func (s *sim) melhorCaca() string {
	melhor, taxa := "rato", 0.0
	for _, id := range jogo.OrdemCriaturas() {
		c := jogo.CRIATURAS[id]
		if k := s.pessoasPelaXp(id); !c.Chefe && c.Nivel <= s.nivel(jogo.PericiaCombate) && xpPorAbate(id, k)/s.tempoLuta(id, k) > taxa {
			melhor, taxa = id, xpPorAbate(id, k)/s.tempoLuta(id, k)
		}
	}
	return melhor
}

// ===== contas de tempo, para escolher o que fazer =====

// custo são os segundos para juntar n de um item com o nível de agora, mais o treino que faltar para poder fazê-lo.
func (s *sim) custo(item string, n int) float64 {
	n -= s.p.D.Cofre[item]
	if n <= 0 {
		return 0
	}
	if _, r, ok := recursoDe(item); ok {
		return float64(n)*s.tempoColeta(r) + s.custoNivel(r.Pericia, r.Nivel)
	}
	if r, ok := jogo.RECEITAS[item]; ok {
		t := float64(n)*float64(r.Tempo)/1000 + s.custoNivel(jogo.PericiaOficio, r.Nivel)
		for _, i := range chaves(r.Ingredientes) {
			t += s.custo(i, r.Ingredientes[i]*n)
		}
		return t
	}
	c := s.quemLarga(item)
	return float64(n)*s.tempoSaque(c, item) + s.custoNivel(jogo.PericiaCombate, jogo.CRIATURAS[c].Nivel-2)
}

func (s *sim) custoNivel(per jogo.Pericia, n int) float64 {
	falta := jogo.XpDoNivel(n) - s.p.D.XP[per]
	if falta <= 0 {
		return 0
	}
	_, ritmo := s.melhorTreino(per)
	return float64(falta) / ritmo
}

// alcanca diz se dá para fazer o item agora, sem treinar nada.
func (s *sim) alcanca(item string) bool {
	if _, r, ok := recursoDe(item); ok {
		return s.nivel(r.Pericia) >= r.Nivel
	}
	if r, ok := jogo.RECEITAS[item]; ok {
		if s.nivel(jogo.PericiaOficio) < r.Nivel {
			return false
		}
		for i := range r.Ingredientes {
			if !s.alcanca(i) {
				return false
			}
		}
		return true
	}
	return jogo.CRIATURAS[s.quemLarga(item)].Nivel-2 <= s.nivel(jogo.PericiaCombate)
}

// melhorTreino é o que mais rende experiência por segundo numa perícia, contando o tempo de juntar material.
func (s *sim) melhorTreino(per jogo.Pericia) (string, float64) {
	melhor, taxa := "", 0.0
	ver := func(id string, xp, seg float64) {
		if v := xp / seg; v > taxa {
			melhor, taxa = id, v
		}
	}
	switch per {
	case jogo.PericiaCombate:
		id := s.melhorCaca()
		k := s.pessoasPelaXp(id)
		ver(id, xpPorAbate(id, k), s.tempoLuta(id, k))
	case jogo.PericiaOficio:
		for _, id := range jogo.OrdemReceitas() {
			if r := jogo.RECEITAS[id]; r.Ouro == 0 && s.alcanca(id) {
				ver(id, float64(r.XP), float64(r.Tempo)/1000+s.materiais(r))
			}
		}
	default:
		for _, id := range jogo.OrdemRecursos() {
			if r := jogo.RECURSOS[id]; r.Pericia == per && s.nivel(per) >= r.Nivel {
				ver(id, float64(r.XP), s.tempoColeta(r))
			}
		}
	}
	return melhor, taxa
}

// materiais é o tempo dos ingredientes de uma peça, sem contar o que já está guardado.
func (s *sim) materiais(r jogo.Receita) float64 {
	t := 0.0
	for _, i := range chaves(r.Ingredientes) {
		q := float64(r.Ingredientes[i])
		if _, rec, ok := recursoDe(i); ok {
			t += q * s.tempoColeta(rec)
		} else if sub, ok := jogo.RECEITAS[i]; ok {
			t += q * (float64(sub.Tempo)/1000 + s.materiais(sub))
		} else {
			t += q * s.tempoSaque(s.quemLarga(i), i)
		}
	}
	return t
}

// ===== treino, contratos e equipamento =====

func (s *sim) garantir(per jogo.Pericia, n int) {
	for s.nivel(per) < n {
		s.treinar(per)
	}
}

// treinar faz um contrato da perícia, se houver, ou uma leva do que mais rende.
func (s *sim) treinar(per jogo.Pericia) {
	antes := s.treinando
	s.treinando = per
	s.no("treino", func() {
		s.equipar()
		if x := s.contrato(func(c jogo.Contrato) bool { return c.Pericia == per }); x != nil {
			s.cumprir(*x)
			return
		}
		id, _ := s.melhorTreino(per)
		switch per {
		case jogo.PericiaCombate:
			for range 20 {
				s.cacar(id, s.pessoasPelaXp(id))
			}
		case jogo.PericiaOficio:
			s.fabricar(id, 20)
		default:
			for range 60 {
				s.coletar(id)
			}
		}
	})
	s.treinando = antes
}

// podeContratoHoje informa se a cota diária ainda deixa aceitar e concluir este contrato hoje.
func (s *sim) podeContratoHoje(x jogo.Contrato) bool {
	total, grandes := s.m.Contratos.RestamHoje(s.p)
	if total <= 0 {
		return false
	}
	if x.Tamanho == 2 && grandes <= 0 {
		return false
	}
	return true
}

// contrato escolhe, entre os que dá para cumprir agora, o que rende mais confiança por segundo, e o aceita.
func (s *sim) contrato(serve func(jogo.Contrato) bool) *jogo.Contrato {
	aceitos := 0
	for _, x := range s.p.D.Contratos {
		if x.Aceito {
			aceitos++
		}
	}
	var melhor *jogo.Contrato
	taxa := 0.0
	for i := range s.p.D.Contratos {
		x := &s.p.D.Contratos[i]
		if !serve(*x) || !s.podeContratoHoje(*x) || (!x.Aceito && aceitos >= jogo.CONTRATOS_ACEITOS) || (x.Tipo == "entregar" && !s.alcanca(x.Alvo)) {
			continue
		}
		if v := float64(jogo.ConfiancaDoContrato(x.Tamanho)) / (60 + s.custoContrato(*x)); v > taxa {
			melhor, taxa = x, v
		}
	}
	if melhor == nil {
		return nil
	}
	c := *melhor
	if !c.Aceito {
		if !s.m.Contratos.Aceitar(s.p, c.ID).Ok {
			return nil
		}
	}
	return &c
}

func (s *sim) custoContrato(x jogo.Contrato) float64 {
	if x.Tipo == "cacar" {
		return float64(x.Quantidade-x.Feito) * s.tempoLuta(x.Alvo, s.pf.grupo)
	}
	return s.custo(x.Alvo, x.Quantidade)
}

func (s *sim) cumprir(x jogo.Contrato) {
	if x.Tipo == "cacar" {
		for n := x.Feito; n < x.Quantidade; n++ {
			s.cacar(x.Alvo, s.pf.grupo)
		}
	} else {
		s.obter(x.Alvo, x.Quantidade)
	}
	s.m.Contratos.Entregar(s.p, x.Quadro)
}

var slots = []jogo.Slot{jogo.SlotArma, jogo.SlotArmadura, jogo.SlotMachado, jogo.SlotPicareta, jogo.SlotVara, jogo.SlotFoice}

// equipar troca cada peça pela melhor que o nível deixa usar e que já se sabe fazer ou comprar.
func (s *sim) equipar() {
	if s.equipando {
		return
	}
	s.equipando = true
	defer func() { s.equipando = false }()
	forca := func(i jogo.Item) float64 { return float64(i.Ataque+i.Defesa) + i.Rapidez*100 }
	for _, sl := range slots {
		melhor, atual := "", forca(jogo.ITENS[s.p.D.Equipado[sl]])
		for _, id := range jogo.OrdemItens() {
			it := jogo.ITENS[id]
			if it.Slot != sl || it.Nivel > s.nivel(jogo.PERICIA_DO_SLOT[sl]) || forca(it) <= atual {
				continue
			}
			r, faz := jogo.RECEITAS[id]
			if s.p.D.Cofre[id] > 0 || (it.Loja > 0 && s.p.D.Ouro >= int64(it.Loja)) || (faz && s.p.D.Ouro >= int64(r.Ouro) && s.alcanca(id)) {
				melhor, atual = id, forca(it)
			}
		}
		if melhor != "" {
			s.vestir(melhor)
		}
	}
}

func (s *sim) vestir(id string) {
	it := jogo.ITENS[id]
	s.no("equipamento", func() {
		if s.p.D.Cofre[id] == 0 && it.Loja > 0 {
			s.ouro(int64(it.Loja))
			s.m.GastarOuro(s.p, int64(it.Loja), "loja")
			s.p.D.Cofre[id]++
		}
		s.obter(id, 1)
	})
	s.p.D.Cofre[id]--
	s.p.D.Equipado[it.Slot] = id
}

// ===== história =====

type tarefa struct {
	custo float64
	fazer func()
}

// etapa monta a tarefa da etapa em curso de um quadro. ok é falso se ela não é possível para o perfil.
func (s *sim) etapa(id string) (tarefa, bool) {
	k := s.m.Contratos
	e, feito, tem := k.EtapaEmCurso(s.p, id)
	if !tem {
		return tarefa{0, func() { k.Entregar(s.p, id) }}, true
	}
	falta := e.Quantidade - feito
	switch e.Tipo {
	case jogo.TipoEscutar:
		return tarefa{minutoVisita*60 + float64(falta), func() {
			s.gastar(minutoVisita*60+float64(falta), false)
			for range falta {
				k.Registrar(s.p, e.Tipo, e.Alvo)
			}
		}}, true
	case jogo.TipoVisitar, jogo.TipoDizer:
		return tarefa{minutoVisita * 60, func() { s.gastar(minutoVisita*60, false); k.Registrar(s.p, e.Tipo, e.Alvo) }}, true
	case jogo.TipoEntregar:
		return tarefa{s.custo(e.Alvo, e.Quantidade), func() { s.obter(e.Alvo, e.Quantidade); k.Entregar(s.p, id) }}, true
	case jogo.TipoFabricar:
		r := jogo.RECEITAS[e.Alvo]
		c := s.custoNivel(jogo.PericiaOficio, r.Nivel) + float64(falta*r.Tempo)/1000
		for _, i := range chaves(r.Ingredientes) {
			c += s.custo(i, r.Ingredientes[i]*falta)
		}
		return tarefa{c, func() { s.fabricar(e.Alvo, falta) }}, true
	case jogo.TipoDesafio:
		arma, armadura := jogo.DESAFIOS[e.Alvo].EquipamentoMinimo()
		pecas, c := []string{}, minutoDesafio*60
		for _, i := range []string{arma, armadura} {
			it := jogo.ITENS[i]
			if jogo.ITENS[s.p.D.Equipado[it.Slot]].Nivel < it.Nivel {
				pecas = append(pecas, i)
				c += s.custo(i, 1)
			}
		}
		return tarefa{c, func() {
			for _, i := range pecas {
				if jogo.ITENS[s.p.D.Equipado[jogo.ITENS[i].Slot]].Nivel < jogo.ITENS[i].Nivel {
					s.vestir(i)
				}
			}
			s.gastar(minutoDesafio*60, false)
			k.Registrar(s.p, e.Tipo, e.Alvo)
		}}, true
	}
	c := jogo.CRIATURAS[e.Alvo]
	if c.Chefe {
		if s.pf.grupo < grupoDoChefe {
			return tarefa{}, false
		}
		return tarefa{minutoChefe*60 + s.custoNivel(jogo.PericiaCombate, c.Nivel), func() {
			s.garantir(jogo.PericiaCombate, c.Nivel)
			s.gastar(minutoChefe*60, false)
			s.premioCheio(e.Alvo, s.nivel(jogo.PericiaCombate))
			k.Registrar(s.p, e.Tipo, e.Alvo)
		}}, true
	}
	return tarefa{s.custoNivel(jogo.PericiaCombate, c.Nivel-2) + float64(falta)*s.tempoLuta(e.Alvo, s.pf.grupo), func() {
		s.garantir(jogo.PericiaCombate, c.Nivel-2)
		s.cacar(e.Alvo, s.pf.grupo)
	}}, true
}

// abrir monta a tarefa que mais aproxima do próximo capítulo de um quadro fechado.
func (s *sim) abrir(id string) (tarefa, bool) {
	q := s.m.Contratos.Quadro(s.p, id)
	mi := jogo.Historias[id].Missoes[q.Missao]
	pontos := jogo.CONFIANCA[min(q.Missao, len(jogo.CONFIANCA)-1)].Pontos - q.Confianca
	total := 0.0
	exige := jogo.ExigenciaDaMissao(mi)
	falta := jogo.Pericia("")
	for _, k := range jogo.OrdemPericias() {
		per := jogo.Pericia(k)
		if c := s.custoNivel(per, exige[per]); exige[per] > 0 && c > 0 {
			total += c
			falta = per
		}
	}
	if pontos > 0 {
		total += float64(pontos) * 450 // o contrato grande dá 4 pontos em 30 minutos
		doQuadro := func(c jogo.Contrato) bool { return c.Quadro == id }
		for _, x := range s.p.D.Contratos {
			if doQuadro(x) && s.podeContratoHoje(x) && (x.Tipo == "cacar" || s.alcanca(x.Alvo)) {
				return tarefa{total, func() {
					if c := s.contrato(doQuadro); c != nil {
						s.no("contratos", func() { s.cumprir(*c) })
					} else {
						s.cumprirAceito()
					}
				}}, true
			}
		}
	}
	if falta == "" { // só falta confiança, e o quadro de hoje já acabou
		return tarefa{}, false
	}
	return tarefa{total, func() { s.treinar(falta) }}, true
}

// cumprirAceito libera uma vaga de contrato: conclui um que dê, ou devolve o primeiro.
func (s *sim) cumprirAceito() {
	aceito := func(c jogo.Contrato) bool { return c.Aceito }
	if c := s.contrato(aceito); c != nil {
		s.no("contratos", func() { s.cumprir(*c) })
		return
	}
	for _, x := range s.p.D.Contratos {
		if x.Aceito {
			s.m.Contratos.Desistir(s.p, x.ID)
			return
		}
	}
}

// passo faz a tarefa mais barata que leva a história adiante. Devolve false quando não há mais história.
func (s *sim) passo() bool {
	k := s.m.Contratos
	var melhor *tarefa
	ver := func(t tarefa, ok bool) {
		if ok && (melhor == nil || t.custo < melhor.custo) {
			melhor = &t
		}
	}
	abertos := 0
	for _, id := range jogo.QUADROS {
		q := k.Quadro(s.p, id)
		if q.Etapa == nil && q.Missao < len(jogo.Historias[id].Missoes) && k.Trava(s.p, id) == "" {
			q.Etapa = &jogo.EtapaQuadro{Regra: jogo.REGRA_DESAFIOS} // aceitar pede estar ao lado de quem conta
		}
		switch {
		case q.Etapa != nil:
			t, ok := s.etapa(id)
			if ok {
				abertos++
			}
			ver(t, ok)
		case q.Missao < len(jogo.Historias[id].Missoes):
			abertos++
			ver(s.abrir(id))
		}
	}
	if abertos == 0 {
		return false
	}
	antes := map[string]int{}
	for _, id := range jogo.QUADROS {
		antes[id] = k.Quadro(s.p, id).Missao
	}
	defer func() { // também quando os dias acabam no meio
		for _, id := range jogo.QUADROS {
			for n := antes[id]; n < k.Quadro(s.p, id).Missao; n++ {
				s.fim[capitulo{id, n}] = s.agora()
			}
		}
	}()
	s.uso = "história"
	if melhor == nil { // tudo espera a confiança de amanhã: treina a perícia mais atrasada
		pior := jogo.PericiaCombate
		for _, p := range jogo.OrdemPericias() {
			if s.nivel(jogo.Pericia(p)) < s.nivel(pior) {
				pior = jogo.Pericia(p)
			}
		}
		s.treinar(pior)
		return true
	}
	s.equipar()
	melhor.fazer()
	return true
}

// ===== execução =====

const semente0 = 7919

var inicio = jogo.InicioDoDia(1_800_000_000_000)

func simular(pf perfil, dias, semente int, aproveita float64) (s *sim) {
	banco, err := jogo.Abrir(":memory:")
	if err != nil {
		panic(err)
	}
	defer banco.Fechar()
	if _, err := banco.UsarCurva(true); err != nil {
		panic(err)
	}
	m := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: inicio, Sorte: jogo.CriarSorteio(uint32(semente * semente0)), Folego: true})
	id, _, err := banco.CriarConta("Teste", "senha-de-teste")
	if err != nil {
		panic(err)
	}
	s = &sim{m: m, p: m.Entrar(id), pf: pf, sorte: rand.New(rand.NewSource(int64(semente))), aproveita: aproveita, dias: dias,
		uso: "história", tempo: map[string]float64{}, treino: map[jogo.Pericia]float64{}, fim: map[capitulo]float64{}, niveis: map[jogo.Pericia]int{}}
	defer func() {
		if e := recover(); e != nil {
			if _, ok := e.(acabou); !ok {
				panic(e)
			}
		}
		for _, k := range jogo.OrdemPericias() {
			s.niveis[jogo.Pericia(k)] = s.nivel(jogo.Pericia(k))
		}
	}()
	s.novoDia()
	for s.passo() {
	}
	return s
}

// ===== relatório =====

func chaves[V any](m map[string]V) []string {
	l := make([]string, 0, len(m))
	for k := range m {
		l = append(l, k)
	}
	sort.Strings(l)
	return l
}

func mediana(l []float64) float64 {
	l = append([]float64{}, l...)
	sort.Float64s(l)
	return l[len(l)/2]
}

func capitulos() []capitulo {
	l := []capitulo{}
	for _, id := range jogo.QUADROS {
		for n := range jogo.Historias[id].Missoes {
			l = append(l, capitulo{id, n})
		}
	}
	return l
}

// diaDe é a mediana do dia em que o capítulo acabou; infinito se a maioria não o terminou.
func diaDe(rodadas []*sim, c capitulo) float64 {
	l := []float64{}
	for _, s := range rodadas {
		if d, ok := s.fim[c]; ok {
			l = append(l, d)
		} else {
			l = append(l, math.Inf(1))
		}
	}
	return mediana(l)
}

func escreverDia(d float64) string {
	if math.IsInf(d, 1) {
		return "–"
	}
	return fmt.Sprintf("%.1f", d)
}

func exigencias(c capitulo) string {
	e := jogo.ExigenciaDaMissao(jogo.Historias[c.quadro].Missoes[c.n])
	l := []string{}
	for _, k := range jogo.OrdemPericias() {
		if n := e[jogo.Pericia(k)]; n > 1 {
			l = append(l, fmt.Sprintf("%s %d", k, n))
		}
	}
	return strings.Join(l, ", ")
}

func main() {
	dias := flag.Int("dias", 30, "dias simulados")
	sementes := flag.Int("sementes", 5, "rodadas por perfil; o relatório traz a mediana")
	minutos := flag.Float64("minutos", 0, "minutos por dia dos perfis humano e cooperativo (0 = o padrão)")
	vitorias := flag.Int("vitorias", -1, "vitórias cheias por dia em todos os perfis (-1 = o padrão)")
	aproveita := flag.Float64("aproveita", 0.65, "parte do tempo conectado que é atividade; o resto é viagem, cofre e preparo")
	csv := flag.Bool("csv", false, "só a tabela de capítulos, em CSV")
	flag.Parse()
	if *dias < 1 || *sementes < 1 || *aproveita <= 0 || *aproveita > 1 {
		fmt.Fprintln(os.Stderr, "dias e sementes a partir de 1; aproveita acima de 0 e até 1")
		os.Exit(2)
	}
	lista := append([]perfil{}, perfis...)
	for i := range lista {
		if *minutos > 0 && lista[i].minutos < 24*60 {
			lista[i].minutos = *minutos
		}
		if *vitorias >= 0 {
			lista[i].vitorias = min(*vitorias, jogo.VITORIAS_CHEIAS)
		}
	}
	res := make([][]*sim, len(lista))
	var wg sync.WaitGroup
	vagas := make(chan struct{}, 4)
	for i, pf := range lista {
		res[i] = make([]*sim, *sementes)
		for k := range *sementes {
			wg.Add(1)
			go func() {
				defer wg.Done()
				vagas <- struct{}{}
				defer func() { <-vagas }()
				res[i][k] = simular(pf, *dias, k+1, *aproveita)
			}()
		}
	}
	wg.Wait()

	caps := capitulos()
	if *csv {
		fmt.Print("quadro,capitulo,nome,exige")
		for _, pf := range lista {
			fmt.Print(",", pf.nome)
		}
		fmt.Println()
		for _, c := range caps {
			fmt.Printf("%s,%d,%q,%q", c.quadro, c.n+1, jogo.Historias[c.quadro].Missoes[c.n].Nome, exigencias(c))
			for i := range lista {
				fmt.Print(",", strings.ReplaceAll(escreverDia(diaDe(res[i], c)), "–", ""))
			}
			fmt.Println()
		}
		return
	}

	fmt.Printf("Dia em que cada capítulo termina (mediana de %d rodadas, %d dias; – é não terminou)\n\n%-32s", *sementes, *dias, "")
	for _, pf := range lista {
		fmt.Printf(" %13s", pf.nome)
	}
	fmt.Println("  exige")
	for _, c := range caps {
		fmt.Printf("%-32s", fmt.Sprintf("%s %d %s", c.quadro, c.n+1, jogo.Historias[c.quadro].Missoes[c.n].Nome))
		for i := range lista {
			fmt.Printf(" %13s", escreverDia(diaDe(res[i], c)))
		}
		fmt.Printf("  %s\n", exigencias(c))
	}

	fmt.Print("\nCapítulos terminados até o fim do dia\n")
	for _, d := range []int{1, 3, 7, 14, 21, 30, 45, 60, 90} {
		if d > *dias {
			break
		}
		fmt.Printf("%-32s", fmt.Sprintf("dia %d", d))
		for i := range lista {
			n := 0
			for _, c := range caps {
				if diaDe(res[i], c) <= float64(d) {
					n++
				}
			}
			fmt.Printf(" %13s", fmt.Sprintf("%d/%d", n, len(caps)))
		}
		fmt.Println()
	}

	for i, pf := range lista {
		fmt.Printf("\n%s: %.0f min por dia, grupo de %d, %d vitória(s) cheia(s) por dia\n", pf.nome, pf.minutos, pf.grupo, pf.vitorias)
		feitos := []capitulo{}
		for _, c := range caps {
			if !math.IsInf(diaDe(res[i], c), 1) {
				feitos = append(feitos, c)
			}
		}
		sort.SliceStable(feitos, func(a, b int) bool { return diaDe(res[i], feitos[a]) < diaDe(res[i], feitos[b]) })
		type espera struct {
			de, ate float64
			texto   string
		}
		esperas, antes := []espera{}, 0.0
		for _, c := range feitos {
			d := diaDe(res[i], c)
			esperas = append(esperas, espera{antes, d, fmt.Sprintf("%s %d (%s)", c.quadro, c.n+1, exigencias(c))})
			antes = d
		}
		if len(feitos) < len(caps) {
			esperas = append(esperas, espera{antes, float64(*dias), "o fim da simulação"})
		}
		sort.SliceStable(esperas, func(a, b int) bool { return esperas[a].ate-esperas[a].de > esperas[b].ate-esperas[b].de })
		if pf.grupo < grupoDoChefe {
			fmt.Println("  os capítulos de chefe (atalaia 4 e abrigo 4) pedem grupo e ficam de fora")
		}
		fmt.Println("  maiores esperas sem terminar capítulo:")
		for _, e := range esperas[:min(3, len(esperas))] {
			fmt.Printf("    %.1f dias, do %.1f ao %.1f, até %s\n", e.ate-e.de, e.de, e.ate, e.texto)
		}
		uso, treino, total := map[string]float64{}, map[string]float64{}, 0.0
		niveis := map[string][]float64{}
		for _, s := range res[i] {
			for k, v := range s.tempo {
				uso[k] += v
				total += v
			}
			for k, v := range s.treino {
				treino[string(k)] += v
			}
			for k, v := range s.niveis {
				niveis[string(k)] = append(niveis[string(k)], float64(v))
			}
		}
		partes := func(m map[string]float64) string {
			ks := chaves(m)
			sort.SliceStable(ks, func(a, b int) bool { return m[ks[a]] > m[ks[b]] })
			l := []string{}
			for _, k := range ks {
				l = append(l, fmt.Sprintf("%s %.0f%%", k, 100*m[k]/total))
			}
			return strings.Join(l, ", ")
		}
		fmt.Printf("  tempo conectado: %s\n  treino por perícia: %s\n  níveis no fim:", partes(uso), partes(treino))
		for _, k := range jogo.OrdemPericias() {
			fmt.Printf(" %s %.0f", k, mediana(niveis[k]))
		}
		fmt.Println()
	}
}
