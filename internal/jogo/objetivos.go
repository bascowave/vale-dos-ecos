// Planejador de contratos e missões: mostra cada objetivo com estado e requisitos e monta a rota que aproveita o que se sobrepõe.
// A mesma caçada vale para todos os pedidos aceitos daquela criatura; itens entregues, não: cada pedido leva os seus.
// Só recomenda. Aceitar, e mandar executar, continua sendo escolha de quem joga.
package jogo

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

const maxPassosRota = 30

// EtapaVista descreve uma etapa de contrato ou missão.
type EtapaVista struct {
	N          int    `json:"n"`
	Tipo       string `json:"tipo"`
	Alvo       string `json:"alvo"`
	Quantidade int    `json:"quantidade"`
	Feito      int    `json:"feito"`    // em contratos de entrega, entregue + disponivel
	Situacao   string `json:"situacao"` // "concluida" | "atual" | "pendente"
	// Só em contratos de entrega aceitos: o que o quadro já recebeu e o que ainda está com o personagem.
	Entregue   *int `json:"entregue,omitempty"`
	Disponivel *int `json:"disponivel,omitempty"`
}

// RequisitoObjetivo é um nível ou confiança exigida.
type RequisitoObjetivo struct {
	Requisito string `json:"requisito"`
	Exige     int    `json:"exige"`
	Atual     int    `json:"atual"`
	Atende    bool   `json:"atende"`
}

// PremioObjetivo é a recompensa de um contrato ou missão.
type PremioObjetivo struct {
	Ouro  int64          `json:"ouro"`
	XP    map[string]int `json:"xp"`
	Itens map[string]int `json:"itens"`
}

// Objetivo é um contrato ou missão visível ao jogador.
type Objetivo struct {
	ID           string              `json:"id"`
	Tipo         string              `json:"tipo"` // "contrato" | "missao"
	Contrato     *int64              `json:"contrato"`
	Quadro       string              `json:"quadro"`
	Lugar        string              `json:"lugar"`
	Nome         string              `json:"nome"`
	Estado       string              `json:"estado"` // "pronto" | "aceito" | "disponivel" | "bloqueado"
	Etapa        *int                `json:"etapa"`
	Etapas       []EtapaVista        `json:"etapas"`
	Requisitos   []RequisitoObjetivo `json:"requisitos"`
	Motivo       *string             `json:"motivo"`
	Premio       PremioObjetivo      `json:"premio"`
	ProximoPasso string              `json:"proximo_passo"`
}

// ContaPara indica quanto uma caçada compartilhada adianta para um objetivo.
type ContaPara struct {
	ID     string `json:"id"`
	Faltam int    `json:"faltam"`
}

// Compartilhado descreve uma caçada que conta para mais de um objetivo.
type Compartilhado struct {
	Alvo      string      `json:"alvo"`
	Abates    int         `json:"abates"`
	SemJuntar int         `json:"sem_juntar"`
	ContaPara []ContaPara `json:"conta_para"`
}

// ParadaRota indica um objetivo deixado fora da rota e o motivo.
type ParadaRota struct {
	ID     string `json:"id"`
	Motivo string `json:"motivo"`
}

// Rota é uma sequência sugerida de passos.
type Rota struct {
	Passos         []Passo         `json:"passos"`
	Compartilhados []Compartilhado `json:"compartilhados"`
	Minutos        int             `json:"minutos"`
	Avisos         []string        `json:"avisos"`
	Paradas        []ParadaRota    `json:"paradas"`
	Cortada        bool            `json:"cortada"`
}

// Recomendacao sugere aceitar um pedido antes de sair.
type Recomendacao struct {
	ID       string `json:"id"`
	Tipo     string `json:"tipo"`
	Contrato *int64 `json:"contrato"`
	Quadro   string `json:"quadro"`
	Porque   string `json:"porque"`
	Como     string `json:"como"`
}

// Planejamento é a saída completa do planejador.
type Planejamento struct {
	Vagas                  int            `json:"vagas"`
	ContratosHoje          int            `json:"contratos_hoje"`
	ContratosLimite        int            `json:"contratos_limite"`
	ContratosGrandesHoje   int            `json:"contratos_grandes_hoje"`
	ContratosGrandesLimite int            `json:"contratos_grandes_limite"`
	Objetivos              []Objetivo     `json:"objetivos"`
	Rota                   Rota           `json:"rota"`
	Aceitar                []Recomendacao `json:"aceitar"`
	RotaSeAceitar          *Rota          `json:"rota_se_aceitar"`
}

// ListarObjetivos devolve todas as missões e contratos atuais com estado e requisitos.
func ListarObjetivos(m *Mundo, p *Jogador) []Objetivo {
	k := m.Contratos
	l := make([]Objetivo, 0)
	aceitos := 0
	for _, c := range p.D.Contratos {
		if c.Aceito {
			aceitos++
		}
	}
	vagas := CONTRATOS_ACEITOS - aceitos
	requisito := func(per Pericia, exige int) RequisitoObjetivo {
		atual := m.Nivel(p, per)
		return RequisitoObjetivo{Requisito: string(per), Exige: exige, Atual: atual, Atende: atual >= exige}
	}
	for _, id := range QUADROS {
		q := k.Quadro(p, id)
		h := Historias[id]
		if q.Missao < 0 || q.Missao >= len(h.Missoes) {
			continue
		}
		s, _ := MissaoAtual(id, q)
		trava := k.Trava(p, id)
		pronta := k.MissaoPronta(p, id)
		gi := q.Missao
		if gi > len(CONFIANCA)-1 {
			gi = len(CONFIANCA) - 1
		}
		grau := CONFIANCA[gi]
		var etapaPtr *int
		nVal := -1
		if q.Etapa != nil {
			nVal = q.Etapa.N
			eNum := nVal + 1
			if eNum > len(s.Etapas) {
				eNum = len(s.Etapas)
			}
			etapaPtr = &eNum
		}
		viva, vivaFeito, temViva := k.EtapaEmCurso(p, id)
		e := k.Encarregado(id)
		premio := PremioDaMissao(s)
		estado := "disponivel"
		if pronta {
			estado = "pronto"
		} else if q.Etapa != nil {
			estado = "aceito"
		} else if trava != "" {
			estado = "bloqueado"
		}
		etapas := make([]EtapaVista, 0, len(s.Etapas))
		for i, x := range s.Etapas {
			feito := 0
			sit := "pendente"
			if nVal >= 0 && i < nVal {
				feito = x.Quantidade
				sit = "concluida"
			} else if nVal >= 0 && i == nVal {
				if temViva {
					feito = vivaFeito
				}
				sit = "atual"
			}
			etapas = append(etapas, EtapaVista{N: i + 1, Tipo: x.Tipo, Alvo: x.Alvo, Quantidade: x.Quantidade, Feito: feito, Situacao: sit})
		}
		reqs := make([]RequisitoObjetivo, 0)
		for _, ex := range exigenciasOrdenadas(s) {
			reqs = append(reqs, requisito(ex.Pericia, ex.Nivel))
		}
		if grau.Pontos != 0 {
			reqs = append(reqs, RequisitoObjetivo{Requisito: "confianca", Exige: grau.Pontos, Atual: q.Confianca, Atende: GrauDe(q.Confianca) >= gi})
		}
		var motivo *string
		if trava != "" {
			motivo = ptrStr(trava)
		}
		xpMap := map[string]int{}
		for pk, pv := range premio.XP {
			xpMap[string(pk)] = pv
		}
		itensMap := map[string]int{}
		for ik, iv := range s.Itens {
			itensMap[ik] = iv
		}
		var prox string
		if pronta {
			if id == "vila" {
				prox = "entregar_contratos"
			} else {
				prox = "entregar_contratos com alvo " + id
			}
		} else if temViva {
			prox = DescreverPedido(PedidoVisto{Tipo: viva.Tipo, Alvo: viva.Alvo, Quantidade: viva.Quantidade - vivaFeito})
			if viva.Tipo == TipoDesafio {
				prox = m.Desafios.ComoVencer(p, DESAFIOS[viva.Alvo])
			}
		} else if trava != "" {
			prox = trava
		} else if e != nil {
			prox = fmt.Sprintf(`falar com %s: ir a x %d, y %d e usar contratos(operacao "aceitar_missao", quadro "%s")`, e.Nome, e.X, e.Y, id)
		}
		l = append(l, Objetivo{
			ID: "missao:" + id, Tipo: "missao", Contrato: nil, Quadro: id, Lugar: nomeDo(id),
			Nome: s.Nome, Estado: estado, Etapa: etapaPtr, Etapas: etapas, Requisitos: reqs,
			Motivo: motivo, Premio: PremioObjetivo{Ouro: premio.Ouro, XP: xpMap, Itens: itensMap}, ProximoPasso: prox,
		})
	}
	for _, c := range p.D.Contratos {
		feito := 0
		if c.Aceito {
			feito = k.Feito(p, c)
		}
		pronto := k.Pronto(p, c)
		f := mustFonte(c.Tipo, c.Alvo)
		estado := "disponivel"
		var etapaPtr *int
		sit := "pendente"
		if pronto {
			estado = "pronto"
			sit = "concluida"
		} else if c.Aceito {
			estado = "aceito"
			sit = "atual"
		}
		if c.Aceito {
			etapaPtr = ptrInt(1)
		}
		exige := f.Nivel
		if f.Pericia == PericiaCombate && exige-2 > 1 {
			exige -= 2
		} else if f.Pericia == PericiaCombate {
			exige = 1
		}
		var motivo *string
		travaCota := ""
		if !c.Aceito {
			travaCota = k.travaCota(p, c.Tamanho, false)
		}
		if travaCota != "" {
			estado = "bloqueado"
			motivo = ptrStr(travaCota)
		} else if !c.Aceito && vagas < 1 {
			motivo = ptrStr(fmt.Sprintf("Limite de %d contratos aceitos: entregue um ou desista antes.", CONTRATOS_ACEITOS))
		}
		var prox string
		if pronto {
			if c.Quadro == "vila" {
				prox = "entregar_contratos"
			} else {
				prox = "entregar_contratos com alvo " + c.Quadro
			}
		} else if c.Aceito {
			prox = DescreverPedido(PedidoVisto{Tipo: c.Tipo, Alvo: c.Alvo, Quantidade: c.Quantidade - feito})
		} else if travaCota != "" {
			prox = travaCota
		} else if vagas < 1 {
			prox = "esperar uma vaga"
		} else {
			prox = fmt.Sprintf(`contratos(operacao "aceitar", contrato %d)`, c.ID)
		}
		etapa := EtapaVista{N: 1, Tipo: c.Tipo, Alvo: c.Alvo, Quantidade: c.Quantidade, Feito: feito, Situacao: sit}
		if c.Aceito && c.Tipo == TipoEntregar {
			etapa.Entregue, etapa.Disponivel = ptrInt(c.Entregue), ptrInt(k.Disponivel(p, c))
			if !pronto && *etapa.Disponivel > 0 {
				prox += fmt.Sprintf(`; ou levar já o que tem, com {"acao":"entregar_parcial","contrato":%d}`, c.ID)
			}
		}
		cid := c.ID
		l = append(l, Objetivo{
			ID: fmt.Sprintf("contrato:%d", c.ID), Tipo: "contrato", Contrato: &cid, Quadro: c.Quadro, Lugar: nomeDo(c.Quadro),
			Nome: DescreverPedido(PedidoVisto{Tipo: c.Tipo, Alvo: c.Alvo, Quantidade: c.Quantidade}), Estado: estado, Etapa: etapaPtr,
			Etapas:     []EtapaVista{etapa},
			Requisitos: []RequisitoObjetivo{requisito(f.Pericia, exige)}, Motivo: motivo,
			Premio:       PremioObjetivo{Ouro: c.Ouro, XP: map[string]int{string(c.Pericia): c.XP}, Itens: map[string]int{}},
			ProximoPasso: prox,
		})
	}
	return l
}

type etapaFila struct {
	tipo   string
	alvo   string
	faltam int
}

type filaObj struct {
	id     string
	quadro string
	missao bool
	etapas []etapaFila
	parou  bool
}

func novaFila(o Objetivo) *filaObj {
	etapas := make([]etapaFila, 0)
	for _, e := range o.Etapas {
		if e.Situacao == "concluida" && !(o.Tipo == "contrato" && e.Tipo == "entregar") {
			continue
		}
		faltam := e.Quantidade - e.Feito
		if e.Tipo == "entregar" {
			faltam = e.Quantidade // o que está com o personagem sai do estoque, mais adiante
			if e.Entregue != nil {
				faltam -= *e.Entregue
			}
		}
		if faltam > 0 {
			etapas = append(etapas, etapaFila{tipo: e.Tipo, alvo: e.Alvo, faltam: faltam})
		}
	}
	return &filaObj{id: o.ID, quadro: o.Quadro, missao: o.Tipo == "missao", etapas: etapas}
}

// MontarRota cruza objetivos e monta a sequência de passos aproveitando caçadas em comum.
func MontarRota(m *Mundo, p *Jogador, objetivos []Objetivo) Rota {
	r := Rota{
		Passos:         make([]Passo, 0),
		Compartilhados: make([]Compartilhado, 0),
		Avisos:         make([]string, 0),
		Paradas:        make([]ParadaRota, 0),
	}
	filas := make([]*filaObj, 0, len(objetivos))
	for _, o := range objetivos {
		filas = append(filas, novaFila(o))
	}
	estoque := make(map[string]int, len(p.D.Cofre)+len(p.D.Mochila))
	for k, n := range p.D.Cofre {
		estoque[k] = n
	}
	for k, n := range p.D.Mochila {
		estoque[k] += n
	}
	xp := make(map[Pericia]int, len(p.D.XP))
	for k, n := range p.D.XP {
		xp[k] = n
	}
	aqui := Ponto{X: p.X, Y: p.Y}
	segundos := 0.0
	longe := func(q Ponto) int { return maxInt(absInt(q.X-aqui.X), absInt(q.Y-aqui.Y)) }
	perto := func(l []Ponto) Ponto {
		melhor := l[0]
		for _, q := range l[1:] {
			if longe(q) < longe(melhor) {
				melhor = q
			}
		}
		return melhor
	}
	por := func(s Passo) {
		if len(r.Passos) > 0 {
			u := &r.Passos[len(r.Passos)-1]
			if u.Acao == s.Acao && alvoTexto(*u) == alvoTexto(s) && itemTextoID(*u) == itemTextoID(s) &&
				u.Quantidade != nil && *u.Quantidade > 0 && s.Quantidade != nil && *s.Quantidade > 0 {
				*u.Quantidade += *s.Quantidade
				return
			}
		}
		r.Passos = append(r.Passos, s)
	}
	parar := func(f *filaObj, motivo string) {
		f.parou = true
		r.Paradas = append(r.Paradas, ParadaRota{ID: f.id, Motivo: motivo})
	}
	atual := func(f *filaObj) *etapaFila {
		if f.parou || len(f.etapas) == 0 {
			return nil
		}
		return &f.etapas[0]
	}
	addAviso := func(msg string) {
		for _, a := range r.Avisos {
			if a == msg {
				return
			}
		}
		r.Avisos = append(r.Avisos, msg)
	}

	cacar := func(alvo string, abates int) {
		por(Passo{Acao: "cacar", Alvo: ptrStr(alvo), Quantidade: ptrInt(abates)})
		segundos += float64(abates) * Esforco("cacar", alvo)
		if pts := m.Pontos("cacar", alvo); len(pts) > 0 {
			aqui = perto(pts)
		}
		if CRIATURAS[alvo].Nivel > NivelDoXp(xp[PericiaCombate])+3 {
			addAviso(fmt.Sprintf("%s é nível %d, bem acima do seu combate.", CRIATURAS[alvo].Nome, CRIATURAS[alvo].Nivel))
		}
		juntos := []*filaObj{}
		for _, f := range filas {
			if e := atual(f); e != nil && e.tipo == "cacar" && e.alvo == alvo {
				juntos = append(juntos, f)
			}
		}
		if len(juntos) > 1 {
			semJuntar := 0
			cp := make([]ContaPara, 0, len(juntos))
			for _, f := range juntos {
				semJuntar += f.etapas[0].faltam
				cp = append(cp, ContaPara{ID: f.id, Faltam: f.etapas[0].faltam})
			}
			r.Compartilhados = append(r.Compartilhados, Compartilhado{Alvo: alvo, Abates: abates, SemJuntar: semJuntar, ContaPara: cp})
		}
		for _, f := range juntos {
			f.etapas[0].faltam -= abates
			if f.etapas[0].faltam <= 0 {
				f.etapas = f.etapas[1:]
			}
		}
	}

	var obter func(item string, n int) string
	obter = func(item string, n int) string {
		usa := minInt(n, estoque[item])
		if usa > 0 {
			estoque[item] -= usa
		}
		n -= usa
		if n <= 0 {
			return ""
		}
		alvoRec := ""
		for _, rid := range ordemRecursos {
			if RECURSOS[rid].Item == item {
				alvoRec = rid
				break
			}
		}
		if alvoRec != "" {
			f := RECURSOS[alvoRec]
			if NivelDoXp(xp[f.Pericia]) < f.Nivel {
				return fmt.Sprintf("%s exige %s %d.", f.Nome, PERICIAS[string(f.Pericia)], f.Nivel)
			}
			por(Passo{Acao: "coletar", Alvo: ptrStr(alvoRec), Quantidade: ptrInt(n)})
			xp[f.Pericia] += f.XP * n
			segundos += float64(n) * Esforco("entregar", item)
			if pts := m.Pontos("coletar", alvoRec); len(pts) > 0 {
				aqui = perto(pts)
			}
			return ""
		}
		if c, ok := RECEITAS[item]; ok {
			ings := make([]string, 0, len(c.Ingredientes))
			for i := range c.Ingredientes {
				ings = append(ings, i)
			}
			sort.Strings(ings)
			for _, i := range ings {
				if nao := obter(i, c.Ingredientes[i]*n); nao != "" {
					return nao
				}
			}
			if NivelDoXp(xp[PericiaOficio]) < c.Nivel {
				return fmt.Sprintf("%s exige Ofício %d.", ITENS[item].Nome, c.Nivel)
			}
			por(Passo{Acao: "fabricar", Item: ptrStr(item), Quantidade: ptrInt(n)})
			xp[PericiaOficio] += c.XP * n
			segundos += float64(n*c.Tempo) / 1000
			aqui = m.Mapa.Nascimento
			return ""
		}
		for _, cid := range ordemCriaturas {
			b := CRIATURAS[cid]
			if b.Chefe {
				continue
			}
			for _, s := range b.Saque {
				if s.Item == item {
					addAviso(fmt.Sprintf("%s vem de saque: a quantidade de abates é uma média com 20%% de folga e pode faltar.", ITENS[item].Nome))
					abates := int(math.Ceil((float64(n) / ((s.Chance * float64(s.Min+s.Max)) / 2)) * 1.2))
					cacar(cid, abates)
					return ""
				}
			}
		}
		return fmt.Sprintf("Não há como conseguir %s.", ITENS[item].Nome)
	}

	entregar := func(quadro string) {
		step := Passo{Acao: "entregar_contratos"}
		if quadro != "vila" {
			step.Alvo = ptrStr(quadro)
		}
		por(step)
		if l := lugarPorID(quadro); l != nil {
			aqui = Ponto{X: l.X, Y: l.Y}
		}
		for _, f := range filas {
			if f.quadro == quadro && !f.parou && len(f.etapas) == 0 {
				f.parou = true
			}
		}
	}

	for guarda := 0; guarda < 100; guarda++ {
		vivas := []*filaObj{}
		for _, f := range filas {
			if atual(f) != nil {
				vivas = append(vivas, f)
			}
		}
		if len(vivas) == 0 {
			break
		}
		outras := []*filaObj{}
		for _, f := range vivas {
			if atual(f).tipo != "cacar" {
				outras = append(outras, f)
			}
		}
		if len(outras) > 0 {
			chegar := []*filaObj{}
			for _, f := range outras {
				e := atual(f)
				if e == nil || e.tipo == "cacar" {
					continue
				}
				if e.tipo == "visitar" {
					por(Passo{Acao: "ir", Alvo: ptrStr(e.alvo)})
					if l := lugarPorID(e.alvo); l != nil {
						aqui = Ponto{X: l.X, Y: l.Y}
					}
					f.etapas = f.etapas[1:]
					continue
				}
				if e.tipo == TipoEscutar {
					por(Passo{Acao: "ir", Alvo: ptrStr(e.alvo)})
					if l := lugarPorID(e.alvo); l != nil {
						aqui = Ponto{X: l.X, Y: l.Y}
					}
					parar(f, fmt.Sprintf("Depois de chegar, é preciso ficar parado em %s por %d segundos.", nomeDo(e.alvo), e.faltam))
					continue
				}
				if e.tipo == TipoDizer {
					parar(f, DescreverPedido(PedidoVisto{Tipo: e.tipo, Alvo: e.alvo, Quantidade: 1})+". Nenhum passo de rotina faz isso.")
					continue
				}
				if e.tipo == TipoDesafio {
					d := DESAFIOS[e.alvo]
					if nao := d.FaltaEquipamento(p.D.Equipado); nao != "" {
						parar(f, nao)
						continue
					}
					por(Passo{Acao: "desafio", Alvo: ptrStr(e.alvo)})
					aqui = m.Desafios.Ponto(d)
					addAviso(fmt.Sprintf("%s é uma luta difícil: leve %s. Cair ou se afastar perde a tentativa e encerra a rotina.", d.Nome, d.ComidaRecomendada()))
					f.etapas = f.etapas[1:]
					continue
				}
				if e.tipo == "fabricar" {
					guardado := estoque[e.alvo]
					estoque[e.alvo] = 0
					nao := obter(e.alvo, e.faltam)
					if nao != "" {
						estoque[e.alvo] = guardado
						parar(f, nao)
					} else {
						estoque[e.alvo] = guardado + e.faltam
						f.etapas = f.etapas[1:]
					}
					continue
				}
				if nao := obter(e.alvo, e.faltam); nao != "" {
					parar(f, nao)
					continue
				}
				if f.missao {
					chegar = append(chegar, f)
				} else {
					f.etapas = f.etapas[1:]
				}
			}
			for len(chegar) > 0 {
				melhor := chegar[0]
				melhorDist := math.MaxInt
				for _, f := range chegar {
					if l := lugarPorID(f.quadro); l != nil {
						if d := longe(Ponto{X: l.X, Y: l.Y}); d < melhorDist {
							melhorDist = d
							melhor = f
						}
					}
				}
				quadro := melhor.quadro
				prox := []*filaObj{}
				for _, f := range chegar {
					if f.quadro == quadro {
						f.etapas = f.etapas[1:]
						// A mesma entrega segue pelas etapas seguintes que o estoque já cobre (Contratos.Entregar).
						for e := atual(f); e != nil && e.tipo == TipoEntregar && estoque[e.alvo] >= e.faltam; e = atual(f) {
							estoque[e.alvo] -= e.faltam
							f.etapas = f.etapas[1:]
						}
					} else {
						prox = append(prox, f)
					}
				}
				chegar = prox
				entregar(quadro)
			}
			continue
		}
		for _, f := range vivas {
			if CRIATURAS[atual(f).alvo].Chefe {
				parar(f, fmt.Sprintf("%s é chefe: vá em grupo.", CRIATURAS[atual(f).alvo].Nome))
			}
		}
		caca := []*filaObj{}
		for _, f := range filas {
			if atual(f) != nil {
				caca = append(caca, f)
			}
		}
		if len(caca) == 0 {
			continue
		}
		vistos := map[string]bool{}
		alvos := []string{}
		for _, f := range caca {
			a := atual(f).alvo
			if !vistos[a] {
				vistos[a] = true
				alvos = append(alvos, a)
			}
		}
		quantos := func(a string) int {
			n := 0
			for _, f := range caca {
				if atual(f).alvo == a {
					n++
				}
			}
			return n
		}
		depois := func(a string) int {
			for _, f := range caca {
				if atual(f).alvo == a {
					continue
				}
				for _, e := range f.etapas[1:] {
					if e.tipo == "cacar" && e.alvo == a {
						return 1
					}
				}
			}
			return 0
		}
		minDist := func(a string) int {
			pts := m.Pontos("cacar", a)
			if len(pts) == 0 {
				return math.MaxInt
			}
			melhor := math.MaxInt
			for _, q := range pts {
				if d := longe(q); d < melhor {
					melhor = d
				}
			}
			return melhor
		}
		sort.SliceStable(alvos, func(i, j int) bool {
			a, b := alvos[i], alvos[j]
			if da, db := depois(a), depois(b); da != db {
				return da < db
			}
			if qa, qb := quantos(a), quantos(b); qa != qb {
				return qa > qb
			}
			return minDist(a) < minDist(b)
		})
		alvo := alvos[0]
		maxFaltam := 0
		for _, f := range caca {
			if atual(f).alvo == alvo && atual(f).faltam > maxFaltam {
				maxFaltam = atual(f).faltam
			}
		}
		cacar(alvo, maxFaltam)
	}
	for {
		prontas := []*filaObj{}
		for _, f := range filas {
			if !f.parou && len(f.etapas) == 0 {
				prontas = append(prontas, f)
			}
		}
		if len(prontas) == 0 {
			break
		}
		melhor := prontas[0]
		melhorDist := math.MaxInt
		for _, f := range prontas {
			if l := lugarPorID(f.quadro); l != nil {
				if d := longe(Ponto{X: l.X, Y: l.Y}); d < melhorDist {
					melhorDist = d
					melhor = f
				}
			}
		}
		entregar(melhor.quadro)
	}
	r.Minutos = int(math.Ceil(segundos / 60))
	if len(r.Passos) > maxPassosRota {
		r.Passos = r.Passos[:maxPassosRota]
		r.Cortada = true
		r.Avisos = append(r.Avisos, fmt.Sprintf("A rota passa de %d passos: estes são os primeiros. Planeje de novo quando terminarem.", maxPassosRota))
	}
	return r
}

func poupadosMin(r Rota) float64 {
	s := 0.0
	for _, c := range r.Compartilhados {
		s += (float64(c.SemJuntar-c.Abates) * Esforco("cacar", c.Alvo)) / 60
	}
	return s
}

// Planejar monta o planejamento completo: objetivos, rota atual e sugestões para aceitar antes.
func Planejar(m *Mundo, p *Jogador) Planejamento {
	objetivos := ListarObjetivos(m, p)
	ativos := []Objetivo{}
	opcoes := []Objetivo{}
	for _, o := range objetivos {
		if o.Estado == "pronto" || o.Estado == "aceito" {
			ativos = append(ativos, o)
		} else if o.Estado == "disponivel" {
			opcoes = append(opcoes, o)
		}
	}
	rota := MontarRota(m, p, ativos)
	aceitos := 0
	for _, c := range p.D.Contratos {
		if c.Aceito {
			aceitos++
		}
	}
	vagas := maxInt(0, CONTRATOS_ACEITOS-aceitos)
	livres := vagas
	escolhidos := []Objetivo{}
	melhor := poupadosMin(rota)

	cacas := func(o Objetivo) []string {
		out := []string{}
		for _, e := range o.Etapas {
			if e.Tipo == "cacar" && e.Situacao != "concluida" && !CRIATURAS[e.Alvo].Chefe {
				out = append(out, e.Alvo)
			}
		}
		return out
	}
	contemObj := func(list []Objetivo, id string) bool {
		for _, o := range list {
			if o.ID == id {
				return true
			}
		}
		return false
	}
	contemStr := func(list []string, s string) bool {
		for _, x := range list {
			if x == s {
				return true
			}
		}
		return false
	}

	for volta := 0; volta < CONTRATOS_ACEITOS+1; volta++ {
		var achouL []Objetivo
		achouVale := melhor
		alvosVistos := map[string]bool{}
		alvosOrdem := []string{}
		for _, o := range opcoes {
			for _, a := range cacas(o) {
				if !alvosVistos[a] {
					alvosVistos[a] = true
					alvosOrdem = append(alvosOrdem, a)
				}
			}
		}
		for _, alvo := range alvosOrdem {
			novos := []Objetivo{}
			for _, o := range opcoes {
				if !contemObj(escolhidos, o.ID) && contemStr(cacas(o), alvo) {
					novos = append(novos, o)
				}
			}
			cs := []Objetivo{}
			ms := []Objetivo{}
			for _, o := range novos {
				if o.Tipo == "contrato" {
					cs = append(cs, o)
				} else {
					ms = append(ms, o)
				}
			}
			sort.SliceStable(cs, func(i, j int) bool {
				return cs[i].Etapas[0].Quantidade > cs[j].Etapas[0].Quantidade
			})
			if len(cs) > livres {
				cs = cs[:livres]
			}
			cand := append(ms, cs...)
			if len(cand) == 0 {
				continue
			}
			tudo := make([]Objetivo, 0, len(ativos)+len(escolhidos)+len(cand))
			tudo = append(tudo, ativos...)
			tudo = append(tudo, escolhidos...)
			tudo = append(tudo, cand...)
			vale := poupadosMin(MontarRota(m, p, tudo))
			if vale > achouVale+0.5 {
				achouL = cand
				achouVale = vale
			}
		}
		if len(achouL) == 0 {
			break
		}
		escolhidos = append(escolhidos, achouL...)
		melhor = achouVale
		for _, o := range achouL {
			if o.Tipo == "contrato" {
				livres--
			}
		}
	}

	var junto *Rota
	if len(escolhidos) > 0 {
		tudo := make([]Objetivo, 0, len(ativos)+len(escolhidos))
		tudo = append(tudo, ativos...)
		tudo = append(tudo, escolhidos...)
		jr := MontarRota(m, p, tudo)
		junto = &jr
	}
	aceitar := make([]Recomendacao, 0)
	uteis := map[string]bool{}
	if junto != nil {
		for _, o := range escolhidos {
			for _, c := range junto.Compartilhados {
				achou := false
				for _, x := range c.ContaPara {
					if x.ID == o.ID {
						achou = true
						break
					}
				}
				if achou {
					aceitar = append(aceitar, Recomendacao{
						ID: o.ID, Tipo: o.Tipo, Contrato: o.Contrato, Quadro: o.Quadro, Como: o.ProximoPasso,
						Porque: fmt.Sprintf("A mesma caçada de %d× %s conta para %d pedidos; separados, seriam %d.", c.Abates, CRIATURAS[c.Alvo].Nome, len(c.ContaPara), c.SemJuntar),
					})
					uteis[o.ID] = true
					break
				}
			}
		}
	}
	var rotaSeAceitar *Rota
	if len(aceitar) > 0 {
		tudo := make([]Objetivo, 0, len(ativos)+len(aceitar))
		tudo = append(tudo, ativos...)
		for _, o := range escolhidos {
			if uteis[o.ID] {
				tudo = append(tudo, o)
			}
		}
		rs := MontarRota(m, p, tudo)
		rotaSeAceitar = &rs
	}
	conclHoje, grandesHoje := m.Contratos.ConcluidosHoje(p)
	return Planejamento{
		Vagas: vagas, ContratosHoje: conclHoje, ContratosLimite: CONTRATOS_POR_DIA,
		ContratosGrandesHoje: grandesHoje, ContratosGrandesLimite: CONTRATOS_GRANDES_POR_DIA,
		Objetivos: objetivos, Rota: rota, Aceitar: aceitar, RotaSeAceitar: rotaSeAceitar,
	}
}

func passoCurtoJSON(s Passo) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// ResumirPlanejamento formata o planejamento em texto, com ids prontos para uso.
func ResumirPlanejamento(j Planejamento) string {
	visto := func(o Objetivo) string {
		etapas := make([]string, 0, len(o.Etapas))
		for _, e := range o.Etapas {
			pref := ""
			if e.Situacao == "concluida" {
				pref = "✓ "
			} else if e.Situacao == "atual" {
				pref = "→ "
			}
			if e.Entregue != nil {
				etapas = append(etapas, fmt.Sprintf("%s%s %s, %s", pref, e.Tipo, e.Alvo, contaDaEntrega(e.Quantidade, *e.Entregue, *e.Disponivel)))
				continue
			}
			etapas = append(etapas, fmt.Sprintf("%s%s %s %d/%d", pref, e.Tipo, e.Alvo, e.Feito, e.Quantidade))
		}
		nome := ""
		if o.Tipo == "missao" {
			nome = fmt.Sprintf(`"%s", `, o.Nome)
		}
		ponto := "."
		if o.Estado == "bloqueado" {
			ponto = ""
		}
		return fmt.Sprintf("  - %s [%s] %s%s: %s. Próximo: %s%s", o.ID, o.Estado, nome, o.Lugar, strings.Join(etapas, " · "), o.ProximoPasso, ponto)
	}
	resumirRota := func(r Rota) []string {
		linhas := []string{}
		for _, c := range r.Compartilhados {
			cp := make([]string, 0, len(c.ContaPara))
			for _, x := range c.ContaPara {
				cp = append(cp, fmt.Sprintf("%s (faltam %d)", x.ID, x.Faltam))
			}
			linhas = append(linhas, fmt.Sprintf("  Aproveita: %d× %s conta para %s; separados, %d.", c.Abates, c.Alvo, strings.Join(cp, ", "), c.SemJuntar))
		}
		ps := make([]string, 0, len(r.Passos))
		for _, s := range r.Passos {
			ps = append(ps, passoCurtoJSON(s))
		}
		linhas = append(linhas, fmt.Sprintf("  passos: [%s]", strings.Join(ps, ", ")))
		linhas = append(linhas, fmt.Sprintf("  Cerca de %d min de trabalho pela tabela, sem viagem nem descanso.", r.Minutos))
		for _, a := range r.Avisos {
			linhas = append(linhas, "  Atenção: "+a)
		}
		for _, a := range r.Paradas {
			linhas = append(linhas, fmt.Sprintf("  %s fica de fora: %s", a.ID, a.Motivo))
		}
		return linhas
	}
	linhas := []string{fmt.Sprintf("Contratos aceitos: %d de %d; concluídos hoje: %d de %d (Trabalho de fôlego: %d de %d). Missões não ocupam vaga.", CONTRATOS_ACEITOS-j.Vagas, CONTRATOS_ACEITOS, j.ContratosHoje, j.ContratosLimite, j.ContratosGrandesHoje, j.ContratosGrandesLimite)}
	rotulos := []struct{ estado, titulo string }{
		{"pronto", "Prontos para entregar"},
		{"aceito", "Em andamento"},
		{"disponivel", "Disponíveis"},
		{"bloqueado", "Bloqueados"},
	}
	for _, rt := range rotulos {
		grupo := []Objetivo{}
		for _, o := range j.Objetivos {
			if o.Estado == rt.estado {
				grupo = append(grupo, o)
			}
		}
		if len(grupo) > 0 {
			linhas = append(linhas, rt.titulo+":")
			for _, o := range grupo {
				linhas = append(linhas, visto(o))
			}
		}
	}
	if len(j.Rota.Passos) > 0 {
		linhas = append(linhas, "Rota para o que já está aceito (envie em executar_plano, se quiser):")
		linhas = append(linhas, resumirRota(j.Rota)...)
	} else {
		linhas = append(linhas, "Nada aceito para montar uma rota.")
	}
	if len(j.Aceitar) > 0 {
		linhas = append(linhas, "Vale aceitar antes (sugestão, nada foi aceito):")
		for _, a := range j.Aceitar {
			linhas = append(linhas, fmt.Sprintf("  - %s: %s Como: %s.", a.ID, a.Porque, a.Como))
		}
		linhas = append(linhas, "Rota depois de aceitar tudo isso:")
		linhas = append(linhas, resumirRota(*j.RotaSeAceitar)...)
	}
	return strings.Join(linhas, "\n")
}
