// Jornada: as lições de quem chega e o próximo objetivo de qualquer um, com o que ele exige, quanto falta e um plano
// pronto para fazer ou destravar. Só recomenda: aceitar e começar continuam sendo escolha de quem joga.
package jogo

import (
	"fmt"
	"math"
)

// LicaoAgente é a lição opcional sobre o agente de IA: fica no guia e não conta para completar os primeiros passos.
const LicaoAgente = "agente"

// Onde é um ponto do mapa com nome.
type Onde struct {
	X    int    `json:"x"`
	Y    int    `json:"y"`
	Nome string `json:"nome"`
}

// Destravar é a atividade que resolve o que falta.
type Destravar struct {
	Texto  string   `json:"texto"`
	Plano  *Plano   `json:"plano"`
	Textos []string `json:"textos"`
}

// PassoGuia é uma lição ou um objetivo. O texto das lições é da tela, que sabe se a pessoa usa toque ou teclado.
type PassoGuia struct {
	ID         string              `json:"id"`
	Tipo       string              `json:"tipo"` // "licao" | "missao" | "contrato"
	Titulo     string              `json:"titulo,omitempty"`
	Texto      string              `json:"texto,omitempty"`
	Estado     string              `json:"estado"` // o de Objetivo; em lição, "aceito" | "concluida" | "bloqueado"
	Feito      int                 `json:"feito"`
	Total      int                 `json:"total"`
	Requisitos []RequisitoObjetivo `json:"requisitos"`
	Aprender   string              `json:"aprender,omitempty"` // lição que explica como se faz
	Wiki       string              `json:"wiki,omitempty"`     // rota da wiki, como "item/espada_cobre"
	Onde       *Onde               `json:"onde"`
	Quadro     string              `json:"quadro,omitempty"`
	Contrato   *int64              `json:"contrato"` // para aceitar
	Plano      *Plano              `json:"plano"`
	Textos     []string            `json:"textos"`
	Destravar  *Destravar          `json:"destravar"`
}

// JornadaSaida é o que a tela recebe.
type JornadaSaida struct {
	Primeiros bool       `json:"primeiros"` // ainda nos primeiros passos
	Feitas    []string   `json:"feitas"`
	Total     int        `json:"total"`
	Objetivo  *PassoGuia `json:"objetivo"`
}

// licoesFeitas junta o que foi marcado com o que a ficha prova. Quem já jogava não refaz o que sabe.
func licoesFeitas(d *DadosPersonagem) map[string]bool {
	f := map[string]bool{}
	if d.Primeiros != nil {
		for _, k := range *d.Primeiros {
			f[k] = true
		}
	}
	xp := func(ps ...Pericia) bool {
		for _, p := range ps {
			if d.XP[p] > 0 {
				return true
			}
		}
		return false
	}
	f["combate"] = f["combate"] || xp(PericiaCombate)
	f["coletar"] = f["coletar"] || xp(PericiaCorte, PericiaMineracao, PericiaPesca, PericiaColeta)
	f["fabricar"] = f["fabricar"] || xp(PericiaOficio)
	if h := d.Historia; h != nil {
		f["cura"] = f["cura"] || len(h.Comidos) > 0
		f["contrato"] = f["contrato"] || h.Contratos > 0
	}
	for _, c := range d.Contratos {
		f["contrato"] = f["contrato"] || c.Aceito
	}
	for _, n := range d.XpModo["r"] {
		f["rotina"] = f["rotina"] || n > 0
	}
	for s, k := range d.Equipado {
		f["equipar"] = f["equipar"] || (k != "" && !(s == SlotArma && k == "espada_treino"))
	}
	for _, k := range PrimeirosLista {
		f["andar"] = f["andar"] || f[k]
	}
	return f
}

func listaDeFeitas(f map[string]bool) []string {
	l := []string{}
	for _, k := range PrimeirosLista {
		if f[k] {
			l = append(l, k)
		}
	}
	return l
}

// acertarPrimeiros atualiza, na entrada, quem estava no meio da lista de antes: ela ficou maior, e parte dela a
// ficha já prova. Primeiros nulo continua querendo dizer "terminou ou dispensou".
func acertarPrimeiros(d *DadosPersonagem) {
	if d.Primeiros == nil {
		return
	}
	l := listaDeFeitas(licoesFeitas(d))
	if len(l) == len(PrimeirosLista) {
		d.Primeiros = nil
		return
	}
	d.Primeiros = &l
}

// DispensarPrimeiros fecha os primeiros passos. O guia continua à disposição.
func (m *Mundo) DispensarPrimeiros(p *Jogador) {
	p.D.Primeiros = nil
	MarcarEuSujo(p, EuPrimeiros)
}

// RetomarPrimeiros volta a mostrar os primeiros passos que faltam.
func (m *Mundo) RetomarPrimeiros(p *Jogador) Resultado {
	l := listaDeFeitas(licoesFeitas(p.D))
	if len(l) == len(PrimeirosLista) {
		return Falha("Você já fez todos os primeiros passos.")
	}
	p.D.Primeiros = &l
	MarcarEuSujo(p, EuPrimeiros)
	return Resultado{Ok: true}
}

func planoGuia(nome string, passos []Passo) (*Plano, []string) {
	if len(passos) == 0 {
		return nil, nil
	}
	if n := []rune(nome); len(n) > 40 {
		nome = string(n[:40])
	}
	textos := make([]string, 0, len(passos))
	for _, s := range passos {
		textos = append(textos, DescreverPasso(s))
	}
	return &Plano{Nome: &nome, Passos: passos, Repetir: 1}, textos
}

func passoDe(acao, alvo string, n int) Passo {
	return Passo{Acao: acao, Alvo: ptrStr(alvo), Quantidade: ptrInt(n)}
}

func passoItem(acao, item string, n int) Passo {
	s := Passo{Acao: acao, Item: ptrStr(item)}
	if n > 0 {
		s.Quantidade = ptrInt(n)
	}
	return s
}

func (m *Mundo) maisPerto(p *Jogador, acao, alvo, nome string) *Onde {
	var o *Onde
	melhor := math.MaxInt
	for _, q := range m.Pontos(acao, alvo) {
		if d := cheb(p.X, p.Y, q.X, q.Y); d < melhor {
			melhor, o = d, &Onde{X: q.X, Y: q.Y, Nome: nome}
		}
	}
	return o
}

// licao monta uma lição com um plano que dá para fazer com o que o personagem tem agora.
func (m *Mundo) licao(p *Jogador, id string, feita bool) PassoGuia {
	g := PassoGuia{ID: "licao:" + id, Tipo: "licao", Estado: "aceito", Total: 1, Requisitos: []RequisitoObjetivo{}, Aprender: id}
	if feita {
		g.Estado, g.Feito = "concluida", 1
	}
	tem := func(k string) int { return p.D.Mochila[k] + p.D.Cofre[k] }
	switch id {
	case "combate":
		g.Wiki, g.Onde = "bicho/rato", m.maisPerto(p, "cacar", "rato", CRIATURAS["rato"].Nome)
		g.Plano, g.Textos = planoGuia("Primeira caçada", []Passo{passoDe("cacar", "rato", 3)})
	case "cura":
		g.Wiki = "item/pao"
		if m.comidaNaMochila(p) == 0 {
			g.Estado = "bloqueado"
			g.Destravar = m.obterComida(p)
		}
	case "coletar":
		g.Wiki, g.Onde = "recurso/pinheiro", m.maisPerto(p, "coletar", "pinheiro", RECURSOS["pinheiro"].Nome)
		g.Plano, g.Textos = planoGuia("Primeira coleta", []Passo{passoDe("coletar", "pinheiro", 5), {Acao: "depositar"}})
	case "fabricar":
		g.Wiki = "item/lambari_assado"
		passos := []Passo{}
		if n := 3 - tem("lambari"); n > 0 {
			passos = append(passos, passoDe("coletar", "cardume_lambari", n))
		}
		g.Plano, g.Textos = planoGuia("Lambari na fogueira", append(passos, passoItem("fabricar", "lambari_assado", 3)))
	case "contrato":
		if c := m.contratoSimples(p); c != nil {
			g.Contrato, g.Quadro = &c.ID, c.Quadro
			g.Texto = DescreverPedido(PedidoVisto{Tipo: c.Tipo, Alvo: c.Alvo, Quantidade: c.Quantidade})
		}
	case "rotina":
		g.Plano, g.Textos = planoGuia("Primeira rotina", []Passo{passoDe("coletar", "pinheiro", 20), {Acao: "depositar"}})
		if g.Plano != nil {
			g.Plano.Repetir = 0
		}
	case "equipar":
		m.licaoEquipar(p, &g)
	}
	return g
}

func (m *Mundo) comidaNaMochila(p *Jogador) int {
	n := 0
	for k, q := range p.D.Mochila {
		if ITENS[k].Cura > 0 {
			n += q
		}
	}
	return n
}

func (m *Mundo) obterComida(p *Jogador) *Destravar {
	if preco := int64(ITENS["pao"].Loja); p.D.Ouro >= preco {
		pl, t := planoGuia("Comprar pão", []Passo{passoItem("comprar", "pao", int(min64(3, p.D.Ouro/preco)))})
		return &Destravar{Texto: "Falta comida na mochila.", Plano: pl, Textos: t}
	}
	pl, t := planoGuia("Pescar e assar", []Passo{passoDe("coletar", "cardume_lambari", 3), passoItem("fabricar", "lambari_assado", 3)})
	return &Destravar{Texto: "Falta comida na mochila.", Plano: pl, Textos: t}
}

// licaoEquipar usa uma peça que a pessoa já tenha; sem nenhuma, a ferramenta mais barata da mercadora.
func (m *Mundo) licaoEquipar(p *Jogador, g *PassoGuia) {
	serve := func(k string) bool {
		i := ITENS[k]
		return i.Slot != "" && p.D.Equipado[i.Slot] != k && m.Nivel(p, PERICIA_DO_SLOT[i.Slot]) >= maxInt(1, i.Nivel)
	}
	for _, k := range ordemItens {
		if !serve(k) {
			continue
		}
		var passos []Passo
		if p.D.Mochila[k] > 0 {
			passos = []Passo{passoItem("equipar", k, 0)}
		} else if p.D.Cofre[k] > 0 {
			passos = []Passo{passoItem("retirar", k, 1), passoItem("equipar", k, 0)}
		} else {
			continue
		}
		g.Wiki = "item/" + k
		g.Plano, g.Textos = planoGuia("Vestir "+ITENS[k].Nome, passos)
		return
	}
	const peca = "machado_tosco"
	preco := int64(ITENS[peca].Loja)
	g.Wiki = "item/" + peca
	g.Requisitos = []RequisitoObjetivo{{Requisito: "ouro", Exige: int(preco), Atual: int(min64(p.D.Ouro, math.MaxInt32)), Atende: p.D.Ouro >= preco}}
	if p.D.Ouro >= preco {
		g.Plano, g.Textos = planoGuia("Primeira ferramenta", []Passo{passoItem("comprar", peca, 1), passoItem("equipar", peca, 0)})
		return
	}
	if g.Estado != "concluida" {
		g.Estado = "bloqueado"
	}
	const recurso = "pinheiro"
	item := RECURSOS[recurso].Item
	falta, n := preco-p.D.Ouro, 1
	for ; n < 40; n++ {
		if o, _ := m.Orcar(item, n); o >= falta {
			break
		}
	}
	pl, t := planoGuia("Ouro para a ferramenta", []Passo{passoDe("coletar", recurso, n), passoItem("vender", item, 0)})
	g.Destravar = &Destravar{Texto: fmt.Sprintf("Faltam %d de ouro. Madeira se vende para a mercadora.", falta), Plano: pl, Textos: t}
}

// contratoSimples é o contrato novo mais curto que a pessoa pode aceitar agora, de preferência na vila.
func (m *Mundo) contratoSimples(p *Jogador) *Contrato {
	aceitos := 0
	for _, c := range p.D.Contratos {
		if c.Aceito {
			aceitos++
		}
	}
	if aceitos >= CONTRATOS_ACEITOS {
		return nil
	}
	var melhor *Contrato
	peso := func(c *Contrato) float64 {
		s := Esforco(c.Tipo, c.Alvo) * float64(c.Quantidade)
		if c.Quadro != "vila" {
			s += 1e6
		}
		return s
	}
	for i := range p.D.Contratos {
		c := &p.D.Contratos[i]
		if c.Aceito || m.Contratos.travaCota(p, c.Tamanho, false) != "" {
			continue
		}
		if melhor == nil || peso(c) < peso(melhor) {
			melhor = c
		}
	}
	if melhor == nil {
		return nil
	}
	copia := *melhor
	return &copia
}

// faltaNivel acha o primeiro nível que falta para um pedido, seguindo os ingredientes das receitas.
func (m *Mundo) faltaNivel(p *Jogador, tipo, alvo string) (Pericia, int, bool) {
	if tipo == "cacar" {
		c := CRIATURAS[alvo]
		return PericiaCombate, c.Nivel - 3, !c.Chefe && m.Nivel(p, PericiaCombate) < c.Nivel-3
	}
	if tipo != TipoEntregar && tipo != TipoFabricar {
		return "", 0, false
	}
	if r, ok := RECEITAS[alvo]; ok {
		for _, k := range chavesOrdenadas(r.Ingredientes) {
			if per, n, falta := m.faltaNivel(p, TipoEntregar, k); falta {
				return per, n, true
			}
		}
	}
	f, err := FonteDoPedido(tipo, alvo)
	if err != nil {
		return "", 0, false
	}
	exige := f.Nivel
	if f.Pericia == PericiaCombate {
		exige -= 3
	}
	return f.Pericia, exige, m.Nivel(p, f.Pericia) < exige
}

// treinar indica a melhor atividade ao alcance para subir uma perícia até o nível pedido.
func (m *Mundo) treinar(p *Jogador, per Pericia, nivel int) *Destravar {
	n, falta := m.Nivel(p, per), XpDoNivel(nivel)-p.D.XP[per]
	if falta <= 0 {
		return nil
	}
	quantos := func(xp, teto int) int {
		return minInt(teto, maxInt(1, int(math.Ceil(float64(falta)/float64(maxInt(1, xp))))))
	}
	d := &Destravar{Texto: fmt.Sprintf("Suba %s do nível %d ao %d: faltam %d de experiência.", PERICIAS[string(per)], n, nivel, falta)}
	var passos []Passo
	switch per {
	case PericiaCombate:
		melhor := ""
		for _, k := range ordemCriaturas {
			c := CRIATURAS[k]
			if !c.Chefe && c.Nivel <= n && (melhor == "" || c.Nivel > CRIATURAS[melhor].Nivel) && len(m.Pontos("cacar", k)) > 0 {
				melhor = k
			}
		}
		if melhor != "" {
			passos = []Passo{passoDe("cacar", melhor, quantos(CRIATURAS[melhor].XP, 40))}
		}
	case PericiaOficio:
		melhor := ""
		for _, k := range ordemReceitas {
			r := RECEITAS[k]
			if r.Nivel > n || r.Ouro > 0 || (melhor != "" && r.XP <= RECEITAS[melhor].XP) {
				continue
			}
			serve := true
			for i := range r.Ingredientes {
				q := recursoDoItem(i)
				serve = serve && q != "" && m.Nivel(p, RECURSOS[q].Pericia) >= RECURSOS[q].Nivel
			}
			if serve {
				melhor = k
			}
		}
		if melhor != "" {
			r := RECEITAS[melhor]
			q := quantos(r.XP, 15)
			for _, i := range chavesOrdenadas(r.Ingredientes) {
				if x := q*r.Ingredientes[i] - p.D.Mochila[i] - p.D.Cofre[i]; x > 0 {
					passos = append(passos, passoDe("coletar", recursoDoItem(i), x))
				}
			}
			passos = append(passos, passoItem("fabricar", melhor, q))
		}
	default:
		melhor := ""
		for _, k := range ordemRecursos {
			r := RECURSOS[k]
			if r.Pericia == per && r.Nivel <= n && (melhor == "" || r.Nivel > RECURSOS[melhor].Nivel) {
				melhor = k
			}
		}
		if melhor != "" {
			passos = []Passo{passoDe("coletar", melhor, quantos(RECURSOS[melhor].XP, 50)), {Acao: "depositar"}}
		}
	}
	d.Plano, d.Textos = planoGuia("Treinar "+PERICIAS[string(per)], passos)
	return d
}

func recursoDoItem(item string) string {
	for _, k := range ordemRecursos {
		if RECURSOS[k].Item == item {
			return k
		}
	}
	return ""
}

var licaoDoTipo = map[string]string{"cacar": "combate", TipoEntregar: "coletar", TipoFabricar: "fabricar", TipoVisitar: "andar", TipoDesafio: "equipar"}

// guiar transforma um objetivo da lista no passo que a tela mostra.
func (m *Mundo) guiar(p *Jogador, o Objetivo) PassoGuia {
	g := PassoGuia{ID: o.ID, Tipo: o.Tipo, Titulo: o.Nome, Estado: o.Estado, Requisitos: o.Requisitos, Quadro: o.Quadro}
	if o.Motivo != nil {
		g.Texto = *o.Motivo
	}
	encarregado := func() *Onde {
		if e := m.Contratos.Encarregado(o.Quadro); e != nil {
			return &Onde{X: e.X, Y: e.Y, Nome: e.Nome}
		}
		return nil
	}
	var etapa *EtapaVista
	for i := range o.Etapas {
		if e := &o.Etapas[i]; e.Situacao != "concluida" {
			etapa = e
			break
		}
	}
	if etapa != nil {
		g.Aprender = licaoDoTipo[etapa.Tipo]
		if etapa.Tipo == TipoEntregar && recursoDoItem(etapa.Alvo) == "" {
			g.Aprender = "fabricar"
		}
		if _, ok := ITENS[etapa.Alvo]; ok {
			g.Wiki = "item/" + etapa.Alvo
		} else if etapa.Tipo == "cacar" {
			g.Wiki = "bicho/" + etapa.Alvo
		} else if etapa.Tipo == TipoVisitar || etapa.Tipo == TipoEscutar {
			g.Wiki = "lugar/" + etapa.Alvo
		}
	}
	switch o.Estado {
	case "pronto":
		g.Aprender, g.Onde, g.Feito, g.Total = "contrato", encarregado(), 1, 1
		g.Texto = "Tudo pronto para entregar em " + o.Lugar + "."
		s := Passo{Acao: "entregar_contratos"}
		if o.Quadro != "vila" {
			s.Alvo = ptrStr(o.Quadro)
		}
		g.Plano, g.Textos = planoGuia("Entregar em "+o.Lugar, []Passo{s})
	case "aceito":
		premio := ""
		if o.Tipo == "contrato" {
			premio = fmt.Sprintf("Paga %d de ouro.", o.Premio.Ouro)
		}
		if etapa != nil {
			g.Feito, g.Total = etapa.Feito, etapa.Quantidade
			if o.Tipo == "missao" {
				g.Texto = DescreverPedido(PedidoVisto{Tipo: etapa.Tipo, Alvo: etapa.Alvo, Quantidade: etapa.Quantidade})
			} else if premio != "" {
				g.Texto = premio
			}
			switch etapa.Tipo {
			case "cacar":
				g.Onde = m.maisPerto(p, "cacar", etapa.Alvo, CRIATURAS[etapa.Alvo].Nome)
			case TipoEntregar:
				if r := recursoDoItem(etapa.Alvo); r != "" {
					g.Onde = m.maisPerto(p, "coletar", r, RECURSOS[r].Nome)
				}
			case TipoVisitar, TipoEscutar:
				if l := lugarPorID(etapa.Alvo); l != nil {
					g.Onde = &Onde{X: l.X, Y: l.Y, Nome: l.Nome}
				}
			case TipoDesafio:
				q := m.Desafios.Ponto(DESAFIOS[etapa.Alvo])
				g.Onde = &Onde{X: q.X, Y: q.Y, Nome: DESAFIOS[etapa.Alvo].Nome}
			}
			if per, n, falta := m.faltaNivel(p, etapa.Tipo, etapa.Alvo); falta {
				g.Destravar = m.treinar(p, per, n)
				g.Requisitos = []RequisitoObjetivo{{Requisito: string(per), Exige: n, Atual: m.Nivel(p, per)}}
			}
		}
		if g.Destravar == nil {
			r := MontarRota(m, p, []Objetivo{o})
			g.Plano, g.Textos = planoGuia(o.Nome, r.Passos)
			if len(r.Paradas) > 0 {
				g.Texto = r.Paradas[0].Motivo
				if premio != "" {
					g.Texto = premio + " " + g.Texto
				}
			} else if premio != "" {
				g.Texto = premio
			}
		}
		if premio != "" && g.Texto == "" {
			g.Texto = premio
		}
	case "disponivel":
		if o.Tipo == "contrato" {
			g.Contrato, g.Aprender = o.Contrato, "contrato"
			g.Texto = fmt.Sprintf("No quadro de %s. Paga %d de ouro.", o.Lugar, o.Premio.Ouro)
			break
		}
		g.Onde = encarregado()
		if g.Onde != nil {
			g.Texto = fmt.Sprintf("%s espera você em %s.", g.Onde.Nome, o.Lugar)
			g.Plano, g.Textos = planoGuia("Ir até "+g.Onde.Nome, []Passo{{Acao: "ir", X: ptrInt(g.Onde.X), Y: ptrInt(g.Onde.Y)}})
		}
	case "bloqueado":
		for _, r := range o.Requisitos {
			if r.Atende {
				continue
			}
			if r.Requisito == "confianca" {
				g.Destravar = &Destravar{Texto: fmt.Sprintf("Cumpra contratos de %s: confiança em %d de %d.", o.Lugar, r.Atual, r.Exige)}
			} else {
				g.Destravar = m.treinar(p, Pericia(r.Requisito), r.Exige)
			}
			g.Feito, g.Total = r.Atual, r.Exige
			break
		}
	}
	return g
}

// ObjetivoAtual escolhe o próximo objetivo, ou nil se não há nada em aberto.
func (m *Mundo) ObjetivoAtual(p *Jogador) *PassoGuia {
	if p.D.Primeiros != nil {
		f := licoesFeitas(p.D)
		var reserva *PassoGuia
		for _, k := range PrimeirosLista {
			if f[k] {
				continue
			}
			g := m.licao(p, k, false)
			// Comer de vida cheia desperdiça comida: esta espera a hora em que serve.
			if k == "cura" && p.D.Vida >= float64(m.VidaMaxima(p)) {
				g.Plano, g.Textos = planoGuia("Caçar até precisar comer", []Passo{passoDe("cacar", "rato", 3)})
				reserva = &g
				continue
			}
			return &g
		}
		if reserva != nil {
			return reserva
		}
	}
	l := ListarObjetivos(m, p)
	aceitos := 0
	for _, o := range l {
		if o.Tipo == "contrato" && (o.Estado == "aceito" || o.Estado == "pronto") {
			aceitos++
		}
	}
	simples := m.contratoSimples(p)
	peso := func(o Objetivo) int {
		contrato := o.Tipo == "contrato"
		switch {
		case o.Estado == "pronto":
			return 0
		case o.Estado == "aceito" && !contrato:
			return 1
		case o.Estado == "aceito":
			return 2
		case o.Estado == "disponivel" && !contrato:
			return 3
		case o.Estado == "disponivel" && simples != nil && *o.Contrato == simples.ID:
			return 4
		case o.Estado == "bloqueado" && !contrato:
			return 5
		}
		return 9
	}
	melhor := -1
	for i, o := range l {
		if peso(o) < 9 && (melhor < 0 || peso(o) < peso(l[melhor])) {
			melhor = i
		}
	}
	if melhor < 0 {
		return nil
	}
	g := m.guiar(p, l[melhor])
	// O primeiro objetivo em curso pode estar travado; outro em curso que ande vale mais.
	if g.Estado == "aceito" && g.Plano == nil {
		for _, o := range l {
			if o.Estado != "aceito" || o.ID == g.ID {
				continue
			}
			if x := m.guiar(p, o); x.Plano != nil {
				return &x
			}
		}
	}
	return &g
}

// VersaoJornada muda quando o próximo objetivo pode ter mudado: o transporte só o refaz nessa hora.
func (p *Jogador) VersaoJornada() uint64 { return p.jornadaVer }

// Licoes é o guia inteiro, na ordem, com a lição opcional do agente no fim.
func (m *Mundo) Licoes(p *Jogador) []PassoGuia {
	f := licoesFeitas(p.D)
	l := make([]PassoGuia, 0, len(PrimeirosLista)+1)
	for _, k := range PrimeirosLista {
		l = append(l, m.licao(p, k, f[k]))
	}
	return append(l, PassoGuia{ID: "licao:" + LicaoAgente, Tipo: "licao", Estado: "opcional", Requisitos: []RequisitoObjetivo{}, Aprender: LicaoAgente, Wiki: "agente"})
}

// DadosJornada monta a mensagem do cartão.
func DadosJornada(m *Mundo, p *Jogador) JornadaSaida {
	return JornadaSaida{Primeiros: p.D.Primeiros != nil, Feitas: listaDeFeitas(licoesFeitas(p.D)), Total: len(PrimeirosLista), Objetivo: m.ObjetivoAtual(p)}
}
