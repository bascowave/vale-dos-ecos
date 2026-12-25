// Masmorras: a entrada no vale, uma sala para cada grupo, os companheiros que completam o time e os prêmios.
// Todas as salas ficam no mesmo canto do mapa, cavado uma vez só. Quem está em salas diferentes não se vê nem se
// atinge: é o campo SalaID de cada corpo que separa uma da outra. A luta em si está em covil.go.

package jogo

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"sort"
)

const (
	MASMORRA_COVIL = "covil_raizes" // o mesmo nome que as conquistas usam

	COVIL_NIVEL     = 16
	COVIL_TIME      = 3 // tamanho do time quando ninguém escolhe outro
	COVIL_XP        = 3000
	COVIL_COM_GENTE = 0.1 // experiência a mais por outra pessoa no time; companheiros não contam

	// PREMIOS_DE_MASMORRA é quantas vitórias por dia pagam prêmio, somando todas as masmorras.
	PREMIOS_DE_MASMORRA = 2

	pertoDaEntrada  = 4
	calmaParaEntrar = int64(5000) // tempo sem lutar, para a masmorra não servir de fuga
)

// ENTRADA_COVIL é a boca da masmorra, no paredão ao sul da Grota da Bruma, e a casa em que se para diante dela.
var ENTRADA_COVIL = struct{ X, Y int }{22, 104}

// PREMIO_COVIL são as peças que a vitória no Normal sorteia. O peso é a chance relativa.
var PREMIO_COVIL = []struct {
	Item string
	Peso float64
}{
	{"espada_ferro", 3}, {"cota_ferro", 3}, {"machado_ferro", 1}, {"picareta_ferro", 1}, {"vara_ferro", 1}, {"foice_ferro", 1},
}

// Masmorra guarda as salas abertas.
type Masmorra struct {
	mundo   *Mundo
	Teste   bool // empresta nível e equipamento a quem entra; só no computador de quem testa
	Sala    struct{ X, Y, L, A int }
	Entrada Ponto
	Salas   map[uint32]*Covil

	proxima uint32
	proxBot int64
	hoje    map[int64]premiosDoDia
	aGravar []*fimDeSala
	gravaEm int64
}

type premiosDoDia struct {
	dia int64
	n   int
}

type fimDeSala struct {
	gravar func() error
	contas []int64
}

func ehBot(id int64) bool { return id < 0 }

// abrirMasmorra põe a entrada na Grota e cava as salas.
func (m *Mapa) abrirMasmorra() (int, int) {
	x, y := m.abrirSala()
	m.Estruturas = append(m.Estruturas, Estrutura{ID: "e_covil", Tipo: "covil", Nome: "Covil das Raízes", Papel: "Masmorra", X: ENTRADA_COVIL.X, Y: ENTRADA_COVIL.Y})
	m.Bloqueado[m.I(ENTRADA_COVIL.X, ENTRADA_COVIL.Y)] = 1
	return x, y
}

// NewMasmorra monta as salas sobre um mapa em que abrirMasmorra já passou.
func NewMasmorra(m *Mundo, x, y int, teste bool) *Masmorra {
	mm := &Masmorra{mundo: m, Teste: teste, Entrada: Ponto{X: ENTRADA_COVIL.X, Y: ENTRADA_COVIL.Y + 1}, Salas: map[uint32]*Covil{}, hoje: map[int64]premiosDoDia{}}
	mm.Sala.X, mm.Sala.Y, mm.Sala.L, mm.Sala.A = x, y, SALA_LARGURA, SALA_ALTURA
	return mm
}

func (mm *Masmorra) naSala(x, y int) bool {
	s := mm.Sala
	return x >= s.X && x < s.X+s.L && y >= s.Y && y < s.Y+s.A
}

// salaDe devolve a sala em que o jogador está, ou nil.
func (m *Mundo) salaDe(p *Jogador) *Covil {
	if m.Masmorra == nil || p.SalaID == SalaMundo {
		return nil
	}
	return m.Masmorra.Salas[p.SalaID]
}

// SalaDe é a versão de salaDe para o transporte. Chamar com m.mu tomado.
func (m *Mundo) SalaDe(p *Jogador) *Covil { return m.salaDe(p) }

// Perto diz se o jogador está diante da entrada.
func (mm *Masmorra) Perto(p *Jogador) bool {
	return mm.naPorta(p) || (mm.Teste && p.SalaID == SalaMundo)
}

// naPorta: diante da entrada nenhuma criatura começa briga, para o grupo se juntar em paz.
func (mm *Masmorra) naPorta(p *Jogador) bool {
	return mm != nil && p.SalaID == SalaMundo && cheb(p.X, p.Y, mm.Entrada.X, mm.Entrada.Y) <= pertoDaEntrada
}

func (mm *Masmorra) grupoDe(p *Jogador) int64 {
	if g := mm.mundo.Grupos.De(p); g != nil {
		return g.ID
	}
	return 0
}

// doGrupo é a sala que o grupo do jogador abriu, se há alguma.
func (mm *Masmorra) doGrupo(p *Jogador) *Covil {
	g := mm.grupoDe(p)
	if g == 0 {
		return nil
	}
	ids := make([]uint32, 0, len(mm.Salas))
	for id := range mm.Salas {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		if cv := mm.Salas[id]; cv.grupo == g && (cv.Estado == CovilEspera || cv.Estado == CovilLuta) {
			return cv
		}
	}
	return nil
}

// Entrar leva o jogador à sala do grupo dele ou abre uma nova.
func (mm *Masmorra) Entrar(p *Jogador) Resultado {
	m := mm.mundo
	switch {
	case m.Moradores[p.D.ID]:
		return Falha("Moradores não entram em masmorras.")
	case p.RenasceEm != 0:
		return Falha("Espere voltar à vila.")
	case p.SalaID != SalaMundo:
		return Falha("Você já está na sala.")
	case !mm.Perto(p):
		return Falha("Vá até a entrada do Covil, ao sul da Grota da Bruma.")
	case !mm.Teste && m.Nivel(p, PericiaCombate) < COVIL_NIVEL:
		return Falha(fmt.Sprintf("O Covil das Raízes exige combate %d; o seu é %d.", COVIL_NIVEL, m.Nivel(p, PericiaCombate)))
	case p.CombateEm != 0 && m.Agora-p.CombateEm < calmaParaEntrar:
		return Falha("Termine a luta antes de entrar.")
	}
	cv := mm.doGrupo(p)
	if cv != nil && cv.Estado != CovilEspera {
		return Falha("Seu grupo já está lutando. Espere a luta terminar.")
	}
	if cv != nil && len(cv.dentro) >= COVIL_MAXIMO {
		return Falha(fmt.Sprintf("A sala está cheia: cabem %d.", COVIL_MAXIMO))
	}
	if cv == nil {
		mm.proxima++
		cv = novoCovil(mm, mm.proxima)
		cv.grupo = mm.grupoDe(p)
		mm.Salas[cv.ID] = cv
	}
	if mm.Teste {
		mm.emprestar(p)
	}
	cv.receber(p)
	return Resultado{Ok: true}
}

// emprestar prepara quem testa: nível e equipamento, sem precisar evoluir antes.
func (mm *Masmorra) emprestar(p *Jogador) {
	m := mm.mundo
	if m.Nivel(p, PericiaCombate) < COVIL_NIVEL {
		p.D.XP[PericiaCombate] = XpDoNivel(20)
	}
	vestir(p.D, m.Nivel(p, PericiaCombate))
	p.D.Vida = float64(m.VidaMaxima(p))
}

// vestir dá o equipamento e a comida do nível, para companheiros e para o servidor de teste.
func vestir(d *DadosPersonagem, nivel int) {
	arma, cota, comida := "espada_ferro", "cota_ferro", "dourado_assado"
	switch {
	case nivel >= 32:
		arma, cota, comida = "espada_estelar", "cota_estelar", "peixe_lua_assado"
	case nivel >= 22:
		arma, cota, comida = "espada_lua", "cota_lua", "pocao_vida"
	}
	d.Equipado[SlotArma], d.Equipado[SlotArmadura] = arma, cota
	delete(d.Desgaste, arma)
	delete(d.Desgaste, cota)
	d.Mochila[comida] = covilComida
}

// Tick avança as salas e grava os fins de luta que ainda não foram para o disco.
func (mm *Masmorra) Tick() {
	m := mm.mundo
	ids := make([]uint32, 0, len(mm.Salas))
	for id := range mm.Salas {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		cv := mm.Salas[id]
		m.isolar(fmt.Sprintf("covil%d", id), cv.Tick)
	}
	if len(mm.aGravar) > 0 && m.Agora >= mm.gravaEm {
		resta := mm.aGravar[:0]
		for _, f := range mm.aGravar {
			if err := m.Banco.Transacao(f.gravar); err != nil {
				m.Falhas++
				fmt.Fprintf(os.Stderr, "Não foi possível gravar o fim da masmorra; nova tentativa em seguida: %v\n", err)
				mm.gravaEm = m.Agora + 5000
				resta = append(resta, f)
				continue
			}
			for _, conta := range f.contas {
				delete(mm.hoje, conta)
				m.Premios.Avisar(conta)
				if m.Feitos != nil {
					m.Feitos.AoConcluir(conta)
				}
			}
		}
		mm.aGravar = resta
	}
}

func (mm *Masmorra) levar(p *Jogador, x, y int) {
	p.X, p.Y, p.D.X, p.D.Y = x, y, x, y
	p.Dur, p.Rota, p.Direcao, p.Foco, p.Agressor, p.Fuga = 0, nil, nil, nil, nil, false
	MarcarEuSujo(p, EuAlvo|EuFlags)
	MarcarDBSujo(p)
	mm.mundo.reposicionar(p)
}

// Restam é quantas vitórias ainda pagam prêmio hoje.
func (mm *Masmorra) Restam(conta int64) int {
	dia := InicioDoDia(mm.mundo.Agora)
	h, ok := mm.hoje[conta]
	if !ok || h.dia != dia {
		h = premiosDoDia{dia: dia, n: mm.mundo.Banco.MasmorrasVencidasDesde(conta, dia)}
		mm.hoje[conta] = h
	}
	return max(0, PREMIOS_DE_MASMORRA-h.n)
}

func (mm *Masmorra) sortearPeca() string {
	total := 0.0
	for _, q := range PREMIO_COVIL {
		total += q.Peso
	}
	s := mm.mundo.sorte() * total
	for _, q := range PREMIO_COVIL {
		if s -= q.Peso; s < 0 {
			return q.Item
		}
	}
	return PREMIO_COVIL[0].Item
}

// concluir registra a luta e os prêmios. Quem caiu lutando também recebe; quem saiu por vontade própria, não.
func (mm *Masmorra) concluir(cv *Covil, venceu bool) {
	m := mm.mundo
	estado := EstadoEventoFracassada
	if venceu {
		estado = EstadoEventoConcluida
	}
	gente := 0
	for p := range cv.partes {
		if !ehBot(p.D.ID) {
			gente++
		}
	}
	id := fmt.Sprintf("%s:%d:%d", MASMORRA_COVIL, cv.Inicio, cv.ID)
	fim := cv.Fim
	oc := LinhaOcorrencia{ID: id, Modelo: MASMORRA_COVIL, Categoria: "masmorra", Inicio: cv.Inicio, Fim: &fim,
		Estado: string(estado), Fase: cv.Fase, Semana: SemanaDe(cv.Inicio), Dados: "{}", Salvo: m.Agora}
	f := &fimDeSala{}
	linhas := []LinhaParticipacao{}
	premios := map[int64]PremioEvento{}
	todos := make([]*Jogador, 0, len(cv.partes))
	for p := range cv.partes {
		todos = append(todos, p)
	}
	sort.Slice(todos, func(i, j int) bool { return todos[i].D.ID < todos[j].D.ID }) // mapa sai em ordem qualquer
	for _, p := range todos {
		q := cv.partes[p]
		if ehBot(p.D.ID) || q.saiu {
			continue
		}
		parte := q.Dano / cv.Chefe.VidaMax
		elegivel := parte >= danoDeQuemLutou
		modos, _ := json.Marshal(q.modos)
		maior := "h"
		for _, k := range []string{"r", "a"} {
			if q.modos[k] > q.modos[maior] {
				maior = k
			}
		}
		l := LinhaParticipacao{Ocorrencia: id, Conta: p.D.ID, Nivel: m.Nivel(p, PericiaCombate), Contribuicao: math.Min(1, parte),
			Desempenho: math.Min(1, parte), Modo: string(ModoDe(q.modos)), Modos: string(modos)}
		if q.Caiu {
			l.Mortes = 1
		}
		if elegivel {
			l.Elegivel = 1
		}
		linhas = append(linhas, l)
		f.contas = append(f.contas, p.D.ID)
		switch {
		case !venceu:
		case !elegivel:
			m.Evento(p, "aviso", "Você quase não golpeou a Escora Viva: esta vitória não rendeu prêmio.")
		case mm.Restam(p.D.ID) == 0:
			m.Evento(p, "aviso", fmt.Sprintf("Os %d prêmios de masmorra de hoje já foram. Os próximos vêm às 3 h de Brasília.", PREMIOS_DE_MASMORRA))
		default:
			peca := mm.sortearPeca()
			q.Premio = ITENS[peca].Nome
			premios[p.D.ID] = PremioEvento{Nome: "Covil das Raízes", Modo: maior, Itens: map[string]int{peca: 1},
				XP: jsRound(COVIL_XP * (1 + COVIL_COM_GENTE*float64(gente-1)))}
			mm.hoje[p.D.ID] = premiosDoDia{dia: InicioDoDia(m.Agora), n: PREMIOS_DE_MASMORRA - mm.Restam(p.D.ID) + 1}
		}
	}
	if len(linhas) == 0 {
		return
	}
	f.gravar = func() error {
		if err := m.Banco.GravarOcorrencia(oc); err != nil {
			return err
		}
		for _, l := range linhas {
			if err := m.Banco.RegistrarParticipacao(l); err != nil {
				return err
			}
			if pr, ok := premios[l.Conta]; ok {
				if err := m.Premios.Criar(id, l.Conta, pr); err != nil {
					return err
				}
			}
		}
		return nil
	}
	mm.aGravar = append(mm.aGravar, f)
	mm.gravaEm = 0
}

// VistaMasmorra é o que vê quem está diante da entrada.
type VistaMasmorra struct {
	T       string   `json:"t"`
	Agora   int64    `json:"agora"`
	Estado  string   `json:"estado"` // "porta" ou "longe"
	Dentro  bool     `json:"dentro"`
	Nivel   int      `json:"nivel"`
	Premio  int      `json:"premios"` // quantos ainda restam hoje
	Teste   bool     `json:"teste"`
	Gente   []string `json:"gente"` // quem do grupo já está lá dentro
	Lutando bool     `json:"lutando"`
}

// Chave muda quando há algo novo a mostrar ao jogador; é o que evita mandar a mesma vista de novo.
func (mm *Masmorra) Chave(p *Jogador) string {
	if cv := mm.daVista(p); cv != nil {
		return fmt.Sprintf("s%d.%d", cv.ID, cv.Versao)
	}
	if !mm.Perto(p) {
		return ""
	}
	n, luta := 0, false
	if cv := mm.doGrupo(p); cv != nil {
		n, luta = cv.Versao, cv.Estado == CovilLuta
	}
	return fmt.Sprintf("p%d.%d.%t", mm.Restam(p.D.ID), n, luta)
}

// daVista é a sala que o jogador acompanha: a dele ou, se caiu, a do time que ainda luta.
func (mm *Masmorra) daVista(p *Jogador) *Covil {
	if cv := mm.mundo.salaDe(p); cv != nil {
		return cv
	}
	for _, cv := range mm.Salas {
		if q := cv.partes[p]; q != nil && !q.saiu {
			return cv
		}
	}
	return nil
}

// Vista monta o que mostrar ao jogador: a sala dele, a entrada ou nada. A compacta omite as fases, que o cliente
// VEP-v2 já recebeu nos dados estáticos. Chamar com m.mu tomado.
func (mm *Masmorra) Vista(p *Jogador, compacta bool) any {
	if cv := mm.daVista(p); cv != nil {
		return cv.vista(p, !compacta)
	}
	v := VistaMasmorra{T: "covil", Agora: mm.mundo.Agora, Estado: "longe", Nivel: COVIL_NIVEL, Teste: mm.Teste, Gente: []string{}}
	if !mm.Perto(p) {
		return v
	}
	v.Estado, v.Premio = "porta", mm.Restam(p.D.ID)
	if cv := mm.doGrupo(p); cv != nil {
		v.Lutando = cv.Estado == CovilLuta
		for _, q := range cv.dentro {
			if !ehBot(q.D.ID) {
				v.Gente = append(v.Gente, q.D.Nome)
			}
		}
	}
	return v
}
