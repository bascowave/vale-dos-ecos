// Como o mundo é descrito em texto para um modelo de linguagem: curto, com ids prontos para uso.
// Porte de src/resumo.ts.
//
// Divergências conhecidas do TS:
//   - mapas Go não têm ordem de inserção: mochila, cofre e balanços saem em ordem
//     alfabética de chave, e Object.entries(ITENS/RECEITAS/CRIATURAS) usa as
//     listas ordemX (a ordem de declaração do TS);
//   - "Equipado" e "gastadas" saem na ordem fixa das slots.
package jogo

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// TEMAS são os assuntos aceitos pela ferramenta guia.
var TEMAS = []string{"geral", "planos", "recursos", "criaturas", "receitas", "itens", "lugares", "precos"}

var nomeControle = map[string]string{"h": "humano", "r": "rotina", "a": "agente de IA", "m": "morador do servidor"}

// slotsEquipado é a ordem fixa dos slots (arma, armadura, machado, picareta, vara, foice).
var slotsEquipado = []Slot{SlotArma, SlotArmadura, SlotMachado, SlotPicareta, SlotVara, SlotFoice}

func chavesOrdenadas[V any](m map[string]V) []string {
	k := make([]string, 0, len(m))
	for key := range m {
		k = append(k, key)
	}
	sort.Strings(k)
	return k
}

// lista é o "k×n, k×n" do TS (ou "vazio").
func lista(m map[string]int) string {
	if len(m) == 0 {
		return "vazio"
	}
	partes := make([]string, 0, len(m))
	for _, k := range chavesOrdenadas(m) {
		partes = append(partes, fmt.Sprintf("%s×%d", k, m[k]))
	}
	return strings.Join(partes, ", ")
}

func listaPericia(m map[Pericia]int) string {
	if len(m) == 0 {
		return "vazio"
	}
	chaves := make([]string, 0, len(m))
	for k := range m {
		chaves = append(chaves, string(k))
	}
	sort.Strings(chaves)
	partes := make([]string, 0, len(chaves))
	for _, k := range chaves {
		partes = append(partes, fmt.Sprintf("%s×%d", k, m[Pericia(k)]))
	}
	return strings.Join(partes, ", ")
}

// ResumirBalanco é a linha curta do que aconteceu num período.
func ResumirBalanco(b *Balanco) string {
	partes := []string{}
	for _, k := range chavesOrdenadas(b.Itens) {
		partes = append(partes, fmt.Sprintf("+%d %s", b.Itens[k], k))
	}
	{
		chaves := make([]string, 0, len(b.XP))
		for k := range b.XP {
			chaves = append(chaves, string(k))
		}
		sort.Strings(chaves)
		for _, k := range chaves {
			partes = append(partes, fmt.Sprintf("+%d xp de %s", b.XP[Pericia(k)], k))
		}
	}
	for _, k := range chavesOrdenadas(b.Abates) {
		partes = append(partes, fmt.Sprintf("%d %s abatido(s)", b.Abates[k], k))
	}
	if b.Ouro != 0 {
		sinal := ""
		if b.Ouro > 0 {
			sinal = "+"
		}
		partes = append(partes, fmt.Sprintf("%s%d de ouro", sinal, b.Ouro))
	}
	for _, k := range chavesOrdenadas(b.Comidos) {
		partes = append(partes, fmt.Sprintf("-%d %s (comeu)", b.Comidos[k], k))
	}
	if b.Mortes != 0 {
		partes = append(partes, fmt.Sprintf("%d queda(s)", b.Mortes))
	}
	if len(partes) == 0 {
		return "nada novo"
	}
	return strings.Join(partes, ", ")
}

func intOuIndefinido(i *int) string {
	if i == nil {
		return "undefined"
	}
	return fmt.Sprintf("%d", *i)
}

// ResumirPlano é a linha do plano em andamento (ou parado).
func ResumirPlano(p *Jogador) string {
	e := p.D.Plano
	if e == nil {
		return "Sem plano ativo (personagem parado)."
	}
	total := len(e.Plano.Passos)
	var passo *Passo
	if e.Indice >= 0 && e.Indice < total {
		passo = &e.Plano.Passos[e.Indice]
	}
	conta := ""
	if passo != nil && (passo.Acao == "coletar" || passo.Acao == "cacar" || passo.Acao == "fabricar") {
		conta = fmt.Sprintf(" [%d/%s]", e.Feito, intOuIndefinido(passo.Quantidade))
	}
	volta := ""
	if e.Plano.Repetir != 1 {
		if e.Plano.Repetir != 0 {
			volta = fmt.Sprintf(", volta %d/%d", e.Volta+1, e.Plano.Repetir)
		} else {
			volta = fmt.Sprintf(", volta %d (sem fim)", e.Volta+1)
		}
	}
	extra := ""
	if p.Fuga {
		extra = " — recuando para se curar"
	} else if p.Guardando {
		extra = " — esvaziando a mochila"
	}
	nome := ""
	if e.Plano.Nome != nil && *e.Plano.Nome != "" {
		nome = fmt.Sprintf(" \"%s\"", *e.Plano.Nome)
	}
	indice := e.Indice + 1
	if indice > total {
		indice = total
	}
	meio := "fechando a volta"
	if passo != nil {
		meio = DescreverPasso(*passo) + conta
	}
	depois := ""
	if p.D.Interrompido != nil {
		depois = " Depois, volta ao plano interrompido."
	}
	return fmt.Sprintf("Plano %s%s: passo %d/%d%s: %s%s.%s", e.Situacao, nome, indice, total, volta, meio, extra, depois)
}

// ResumirGrupo são as linhas do grupo do personagem (e dos convites).
func ResumirGrupo(m *Mundo, p *Jogador) []string {
	l := []string{}
	g := m.Grupos.De(p)
	if g != nil {
		partes := make([]string, 0, len(g.Membros))
		for _, q := range g.Membros {
			j := m.Jogadores[q.ID]
			papel := ""
			if q.ID == g.Lider {
				papel = ", lidera"
			}
			if j == nil {
				partes = append(partes, fmt.Sprintf("%s [fora do vale%s]", q.Nome, papel))
				continue
			}
			voce := ""
			if j == p {
				voce = " (você)"
			}
			lugar := "campo aberto"
			if ll := m.Mapa.LugarEm(j.X, j.Y); ll != nil {
				lugar = ll.Nome
			}
			partes = append(partes, fmt.Sprintf("%s%s [vida %d/%d, combate %d, %s, %s (%d,%d)%s]",
				q.Nome, voce, int(math.Ceil(j.D.Vida)), m.VidaMaxima(j), m.Nivel(j, PericiaCombate),
				nomeControle[m.Controle(j)], lugar, j.X, j.Y, papel))
		}
		l = append(l, fmt.Sprintf("Grupo (%d/%d): %s.", len(g.Membros), MAX_GRUPO, strings.Join(partes, "; ")))
	}
	if c := m.Grupos.ConvitesPara(p); len(c) > 0 {
		nomes := make([]string, 0, len(c))
		for _, q := range c {
			nomes = append(nomes, q.Nome)
		}
		l = append(l, fmt.Sprintf("Convites de grupo esperando resposta: %s. Responda com a ferramenta grupo.", strings.Join(nomes, ", ")))
	}
	return l
}

func falta(ms int64) string {
	if ms > 86_400_000 {
		return fmt.Sprintf("%d d", int(math.Round(float64(ms)/86_400_000)))
	}
	h := int(math.Round(float64(ms) / 3_600_000))
	if h < 1 {
		h = 1
	}
	return fmt.Sprintf("%d h", h)
}

// MinhasOfertas é o que o personagem tem aberto no mercado.
func MinhasOfertas(m *Mundo, p *Jogador) []string {
	ofertas, err := m.Banco.OfertasDe(p.D.ID)
	if err != nil {
		return []string{}
	}
	return FormatarMinhasOfertas(ofertas, m.Agora)
}

// FormatarMinhasOfertas formata a lista de ofertas abertas do personagem sem tocar no mundo.
func FormatarMinhasOfertas(ofertas []Oferta, agora int64) []string {
	l := make([]string, 0, len(ofertas))
	for _, o := range ofertas {
		lado := "encomenda"
		if o.Lado == LadoVenda {
			lado = "vende"
		}
		l = append(l, fmt.Sprintf("#%d %s %s×%d a %d cada (vence em %s)", o.ID, lado, o.Item, o.Quantidade, o.Preco, falta(o.Vence-agora)))
	}
	return l
}

func historiaResumo(r *ResumoItem) string {
	if r == nil || r.Volume == 0 {
		return "sem negócios em 7 dias"
	}
	media := "?"
	if r.Media != nil {
		media = fmt.Sprintf("%v", *r.Media)
	}
	ultimo := "?"
	if r.Ultimo != nil {
		ultimo = fmt.Sprintf("%d", *r.Ultimo)
	}
	return fmt.Sprintf("7 dias: média %s, último %s, %d un.", media, ultimo, r.Volume)
}

func aVendaDesde(v *int64) string {
	if v == nil {
		return "ninguém vende"
	}
	return fmt.Sprintf("à venda desde %d", *v)
}

// ResumirMercado resume os preços de todos os itens ou avisa que está vazio.
func ResumirMercado(m *Mundo) string {
	resumo := m.Mercado.Resumo()
	precos := make(map[string]int64, len(resumo))
	for k := range resumo {
		precos[k] = m.PrecoDeVenda(k)
	}
	return FormatarResumoMercado(resumo, precos)
}

// FormatarResumoMercado formata o resumo do mercado a partir de dados já lidos fora de m.mu.
func FormatarResumoMercado(resumo map[string]ResumoItem, precos map[string]int64) string {
	if len(resumo) == 0 {
		return "Mercado vazio no momento."
	}
	chaves := make([]string, 0, len(resumo))
	for k := range resumo {
		chaves = append(chaves, k)
	}
	sort.Strings(chaves)
	l := make([]string, 0, len(chaves))
	for _, k := range chaves {
		r := resumo[k]
		compra := "ninguém procura"
		if r.Compra != nil {
			compra = fmt.Sprintf("encomendas até %d", *r.Compra)
		}
		l = append(l, fmt.Sprintf("%s: %s; %s; %s; mercadora paga %d", k, aVendaDesde(r.Venda), compra, historiaResumo(&r), precos[k]))
	}
	return strings.Join(l, "\n") + "\nUse listar com item para ver as ofertas e os ids."
}

// VerMercado detalha um item: histórico, ofertas de venda e de compra.
func VerMercado(m *Mundo, item string) string {
	resumo := m.Mercado.Resumo()
	ofertas, err := m.Banco.Ofertas(item, 15, m.Agora)
	if err != nil {
		ofertas = []Oferta{}
	}
	return FormatarVerMercado(item, resumo, ofertas, m.PrecoDeVenda(item))
}

// FormatarVerMercado formata o livro de ofertas de um item a partir de dados já lidos fora de m.mu.
func FormatarVerMercado(item string, resumo map[string]ResumoItem, ofertas []Oferta, precoVenda int64) string {
	r, tem := resumo[item]
	var rr *ResumoItem
	if tem {
		rr = &r
	}
	lado := func(l Lado) []string {
		out := []string{}
		for _, x := range ofertas {
			if x.Lado == l {
				out = append(out, fmt.Sprintf("  #%d %d× a %d, de %s", x.ID, x.Quantidade, x.Preco, x.DonoNome))
			}
		}
		return out
	}
	l := []string{fmt.Sprintf("%s: %s; a mercadora paga %d.", item, historiaResumo(rr), precoVenda), "À venda (use fechar para comprar):"}
	if v := lado(LadoVenda); len(v) > 0 {
		l = append(l, v...)
	} else {
		l = append(l, "  nada")
	}
	l = append(l, "Encomendas (use fechar para vender):")
	if c := lado(LadoCompra); len(c) > 0 {
		l = append(l, c...)
	} else {
		l = append(l, "  nenhuma")
	}
	return strings.Join(l, "\n")
}

// pedido é o "tipo alvo ×n" ou "tipo alvo f/n" do TS.
func pedido(q PedidoVisto, feito *int) string {
	if feito == nil {
		return fmt.Sprintf("%s %s ×%d", q.Tipo, q.Alvo, q.Quantidade)
	}
	return fmt.Sprintf("%s %s %d/%d", q.Tipo, q.Alvo, *feito, q.Quantidade)
}

func pedidoEtapa(e Etapa) PedidoVisto {
	return PedidoVisto{Tipo: e.Tipo, Alvo: e.Alvo, Quantidade: e.Quantidade}
}

func pedidoContrato(c Contrato) PedidoVisto {
	return PedidoVisto{Tipo: c.Tipo, Alvo: c.Alvo, Quantidade: c.Quantidade}
}

// contaDaEntrega separa o que o quadro já recebeu do que ainda é do personagem.
func contaDaEntrega(quantidade, entregue, disponivel int) string {
	s := fmt.Sprintf("entregue %d de %d, disponível %d (com você, ainda não entregue)", entregue, quantidade, disponivel)
	if falta := quantidade - entregue - disponivel; falta > 0 {
		s += fmt.Sprintf(", falta conseguir %d", falta)
	}
	return s
}

func pagoTexto(c Contrato) string {
	return fmt.Sprintf("%d de ouro, %d xp de %s", c.Ouro, c.XP, c.Pericia)
}

// EmAndamento lista as missões e os contratos aceitos do personagem.
func EmAndamento(m *Mundo, p *Jogador) []string {
	k := m.Contratos
	l := []string{}
	for _, id := range QUADROS {
		q := k.Quadro(p, id)
		if q.Etapa == nil {
			continue
		}
		h, ok := Historias[id]
		if !ok || q.Missao < 0 || q.Missao >= len(h.Missoes) {
			continue
		}
		s, _ := MissaoAtual(id, q)
		e, feito, temEtapa := k.EtapaEmCurso(p, id)
		meio := "tudo feito"
		if temEtapa {
			meio = pedido(pedidoEtapa(e), &feito)
			if e.Tipo == TipoEscutar || e.Tipo == TipoDizer {
				meio = DescreverPedido(PedidoVisto{Tipo: e.Tipo, Alvo: e.Alvo, Quantidade: e.Quantidade - feito})
			}
			if e.Tipo == TipoDesafio {
				meio = m.Desafios.ComoVencer(p, DESAFIOS[e.Alvo])
			}
		}
		pronta := ""
		if k.MissaoPronta(p, id) {
			pronta = " → PRONTA, entregue no quadro"
		}
		etapa := q.Etapa.N + 1
		if etapa > len(s.Etapas) {
			etapa = len(s.Etapas)
		}
		l = append(l, fmt.Sprintf("  - missão %q (%s), etapa %d/%d: %s%s", s.Nome, id, etapa, len(s.Etapas), meio, pronta))
	}
	for _, c := range p.D.Contratos {
		if !c.Aceito {
			continue
		}
		feito := k.Feito(p, c)
		pronto := ""
		if k.Pronto(p, c) {
			pronto = "PRONTO, entregue no quadro; "
		}
		conta := pedido(pedidoContrato(c), &feito)
		if c.Tipo == TipoEntregar {
			conta = fmt.Sprintf("entregar %s, %s", c.Alvo, contaDaEntrega(c.Quantidade, c.Entregue, k.Disponivel(p, c)))
		}
		l = append(l, fmt.Sprintf("  - contrato #%d (%s): %s → %s%s", c.ID, c.Quadro, conta, pronto, pagoTexto(c)))
	}
	for _, d := range ordemDesafios {
		if p.D.RevanchesAtivas[d.ID] && m.Desafios.RevancheDisponivel(p, d.ID) {
			l = append(l, fmt.Sprintf("  - revanche marcada: %s", m.Desafios.ComoVencer(p, d)))
		}
	}
	return l
}

// VerQuadros mostra o que está em andamento, as ofertas do dia e a missão de cada quadro.
func VerQuadros(m *Mundo, p *Jogador) string {
	k := m.Contratos
	andamento := EmAndamento(m, p)
	l := []string{"Em andamento:"}
	if len(andamento) > 0 {
		l = append(l, andamento...)
	} else {
		l = append(l, "  - nada")
	}
	feitoHoje, grandesHoje := k.ConcluidosHoje(p)
	l = append(l, fmt.Sprintf("Quadros (ofertas trocam em %s; até %d aceitos por vez; concluídos hoje: %d/%d, Trabalho de fôlego: %d/%d; revanches premiadas hoje: %d/%d):",
		falta(k.RenovaEm()), CONTRATOS_ACEITOS, feitoHoje, CONTRATOS_POR_DIA, grandesHoje, CONTRATOS_GRANDES_POR_DIA, m.Desafios.RevanchesHoje(p), REVANCHES_POR_DIA))
	for _, id := range QUADROS {
		q := k.Quadro(p, id)
		h, ok := Historias[id]
		if !ok {
			continue
		}
		var s *Missao
		if q.Missao >= 0 && q.Missao < len(h.Missoes) {
			s = &h.Missoes[q.Missao]
		}
		trava := k.Trava(p, id)
		grau := GrauDe(q.Confianca)
		if grau < 0 {
			grau = 0
		}
		l = append(l, fmt.Sprintf("%s: confiança %d (%s)", id, q.Confianca, CONFIANCA[grau].Nome))
		if s == nil {
			l = append(l, fmt.Sprintf("  história %q concluída", h.Nome))
		} else if q.Etapa != nil {
			l = append(l, fmt.Sprintf("  missão %q em andamento", s.Nome))
		} else {
			partes := make([]string, 0, len(s.Etapas))
			for _, e := range s.Etapas {
				partes = append(partes, pedido(pedidoEtapa(e), nil))
			}
			premio := PremioDaMissao(*s)
			enc := k.Encarregado(id)
			ex, ey := 0, 0
			if enc != nil {
				ex, ey = enc.X, enc.Y
			}
			linha := fmt.Sprintf("  missão %q, com %s em (%d,%d): %q Etapas: %s. Prêmio: %d de ouro, %s.", s.Nome, h.Quem, ex, ey, s.Abertura, strings.Join(partes, " → "), premio.Ouro, lista(s.Itens))
			if trava != "" {
				linha += " BLOQUEADA: " + trava
			}
			l = append(l, linha)
		}
		revRestam := m.Desafios.RevanchesRestantes(p)
		for _, rv := range m.Desafios.RevanchesDoQuadro(p, id) {
			d := DESAFIOS[rv["id"].(string)]
			if rv["vencida"].(bool) {
				l = append(l, fmt.Sprintf("  revanche de %s: vencida hoje", d.Nome))
			} else if revRestam <= 0 {
				l = append(l, fmt.Sprintf("  revanche de %s: limite diário de %d revanches premiadas atingido", d.Nome, REVANCHES_POR_DIA))
			} else {
				l = append(l, fmt.Sprintf(`  revanche disponível hoje: %s (nível %d, em %s; use {"acao":"desafio","alvo":"%s"}, recomendado: %s)`, d.Nome, d.Nivel, nomeDo(d.Lugar), d.ID, d.ComidaRecomendada()))
			}
		}
		for _, c := range p.D.Contratos {
			if c.Quadro == id && !c.Aceito {
				l = append(l, fmt.Sprintf("  #%d %s: %s → %s", c.ID, NomeDoTamanho(c), pedido(pedidoContrato(c), nil), pagoTexto(c)))
			}
		}
	}
	return strings.Join(l, "\n")
}

// manhas descreve o que uma criatura faz além de bater, para decidir se vale a luta.
func manhas(c Criatura) string {
	l := []string{}
	if c.Veneno != nil {
		l = append(l, fmt.Sprintf("veneno %d%% (%d/s por %ds)", int(math.Round(c.Veneno.Chance*100)), c.Veneno.Dano, c.Veneno.Vezes))
	}
	if c.Alcance != 0 {
		l = append(l, fmt.Sprintf("ataca a até %d casas", c.Alcance))
	}
	if c.Bando != 0 {
		l = append(l, "chama o bando")
	}
	if c.Pancada != nil {
		l = append(l, fmt.Sprintf("golpe em área anunciado (raio %d, %v× o dano)", c.Pancada.Raio, c.Pancada.Forca))
	}
	if c.Invoca != nil {
		l = append(l, fmt.Sprintf("chama %s", c.Invoca.Tipo))
	}
	if c.Furia != nil {
		l = append(l, fmt.Sprintf("enfurece após %ds de luta", c.Furia.Apos/1000))
	}
	if len(l) == 0 {
		return ""
	}
	return "; " + strings.Join(l, ", ")
}

// Oportunidades são dicas concretas do que o personagem pode fazer agora.
// Com pessoa=true, o texto usa nomes legíveis do jogo em vez de ids e nomes de passos.
func Oportunidades(m *Mundo, p *Jogador, pessoaOpt ...bool) []string {
	pessoa := len(pessoaOpt) > 0 && pessoaOpt[0]
	nome := func(kit string) string {
		if pessoa {
			return ITENS[kit].Nome
		}
		return kit
	}
	o := []string{}
	tem := func(k string) int { return p.D.Mochila[k] + p.D.Cofre[k] }
	k := m.Contratos
	prontos := []string{}
	for _, id := range QUADROS {
		n := 0
		for _, c := range p.D.Contratos {
			if c.Quadro == id && k.Pronto(p, c) {
				n++
			}
		}
		if k.MissaoPronta(p, id) {
			n++
		}
		if n > 0 {
			lNome := ""
			if l := lugarPorID(id); l != nil {
				lNome = l.Nome
			}
			if id != "vila" && !pessoa {
				lNome += fmt.Sprintf(" (alvo %s)", id)
			}
			prontos = append(prontos, fmt.Sprintf("%d em %s", n, lNome))
		}
	}
	if len(prontos) > 0 {
		sufixo := " Use o passo entregar_contratos."
		if pessoa {
			sufixo = ""
		}
		o = append(o, fmt.Sprintf("Pronto para entregar: %s.%s", strings.Join(prontos, ", "), sufixo))
	}
	var novas []string
	for _, id := range QUADROS {
		h, ok := Historias[id]
		if !ok {
			continue
		}
		q := k.Quadro(p, id)
		if q.Missao >= 0 && q.Missao < len(h.Missoes) && h.Missoes[q.Missao].Nome != "" && q.Etapa == nil && k.Trava(p, id) == "" {
			if l := lugarPorID(id); l != nil {
				novas = append(novas, l.Nome)
			}
		}
	}
	if len(novas) > 0 {
		o = append(o, fmt.Sprintf("Missão esperando você em: %s.", strings.Join(novas, ", ")))
	}
	custo := m.PrecoAlforje(p)
	if custo != nil && p.D.Ouro >= int64(*custo) {
		if pessoa {
			o = append(o, fmt.Sprintf("Dá para ampliar a mochila por %d de ouro, com Iara, na vila.", *custo))
		} else {
			o = append(o, fmt.Sprintf("Dá para ampliar a mochila por %d de ouro: passo ampliar_mochila.", *custo))
		}
	}
	var gastas []string
	for _, s := range slotsEquipado {
		if kit, ok := p.D.Equipado[s]; ok {
			if g := p.D.Desgaste[kit]; g >= 60 {
				if pessoa {
					gastas = append(gastas, fmt.Sprintf("%s: %d%% de desgaste", nome(kit), int(math.Floor(g))))
				} else {
					gastas = append(gastas, fmt.Sprintf("%s está %d%% gasto", kit, int(math.Floor(g))))
				}
			}
		}
	}
	if len(gastas) > 0 {
		if pessoa {
			o = append(o, fmt.Sprintf("%s. Conserte na forja da vila por %d de ouro. Rende cada vez menos e, em 100%%, quebra e se perde.", strings.Join(gastas, ", "), m.CustoConserto(p)))
		} else {
			o = append(o, fmt.Sprintf("%s: passo consertar (%d de ouro). Rende cada vez menos e, em 100%%, quebra e se perde.", strings.Join(gastas, ", "), m.CustoConserto(p)))
		}
	}
	forca := func(kit string) float64 {
		i, ok := ITENS[kit]
		if !ok {
			return 0
		}
		return float64(i.Ataque+i.Defesa) + i.Rapidez*100
	}
	for _, id := range ordemItens {
		i := ITENS[id]
		if i.Slot == "" || forca(id) <= forca(p.D.Equipado[i.Slot]) {
			continue
		}
		podeUsar := m.Nivel(p, PERICIA_DO_SLOT[i.Slot]) >= maxInt(i.Nivel, 1)
		r, temReceita := RECEITAS[id]
		if tem(id) > 0 && podeUsar {
			if pessoa {
				dica := "Está no cofre: retire e equipe"
				if p.D.Mochila[id] > 0 {
					dica = "Equipe pela mochila"
				}
				o = append(o, fmt.Sprintf("Você tem algo melhor para usar: %s. %s.", nome(id), dica))
			} else {
				prefixo := ""
				if p.D.Mochila[id] == 0 {
					prefixo = "retirar e "
				}
				o = append(o, fmt.Sprintf("Você tem %s, melhor que o equipado: %sequipar.", id, prefixo))
			}
		} else if tem(id) == 0 && podeUsar && temReceita && m.Nivel(p, PericiaOficio) >= r.Nivel && p.D.Ouro >= int64(r.Ouro) && ingredientesTem(p, r.Ingredientes, tem) {
			if pessoa {
				o = append(o, fmt.Sprintf("Dá para fabricar agora, e é melhor que o que você usa: %s.", nome(id)))
			} else {
				o = append(o, fmt.Sprintf("Dá para fabricar %s agora, melhor que o equipado.", id))
			}
		} else if tem(id) == 0 && podeUsar && i.Loja != 0 && p.D.Equipado[i.Slot] == "" && p.D.Ouro >= int64(i.Loja) {
			o = append(o, fmt.Sprintf("Dá para comprar %s por %d de ouro.", nome(id), i.Loja))
		}
	}
	temComida := false
	for k2 := range p.D.Mochila {
		if i, ok := ITENS[k2]; ok && i.Cura != 0 {
			temComida = true
			break
		}
	}
	if !temComida {
		o = append(o, fmt.Sprintf("Sem comida na mochila: leve %s, %s ou %s antes de lutar.", nome("pao"), nome("lambari_assado"), nome("pocao_vida")))
	}
	if len(o) > 5 {
		o = o[:5]
	}
	return o
}

func ingredientesTem(p *Jogador, ings map[string]int, tem func(string) int) bool {
	for g, n := range ings {
		if tem(g) < n {
			return false
		}
	}
	return true
}

// Observar é o estado completo do personagem em texto.
func Observar(m *Mundo, p *Jogador) string {
	var l *Lugar
	if ll := m.Mapa.LugarEm(p.X, p.Y); ll != nil {
		l = ll
	}
	pericias := make([]string, 0, len(ordemPericias))
	for _, k := range ordemPericias {
		per := Pericia(k)
		n := m.Nivel(p, per)
		s := fmt.Sprintf("%s %d", k, n)
		if n < NIVEL_MAXIMO {
			s += fmt.Sprintf(" (faltam %d xp)", XpDoNivel(n+1)-p.D.XP[per])
		}
		pericias = append(pericias, s)
	}
	type pertoV struct {
		n int
		d int
	}
	perto := map[string]*pertoV{}
	var pessoas []string
	for _, e := range m.Vizinhos(p.X, p.Y) {
		if e == Entidade(p) {
			continue
		}
		c := e.GetCorpo()
		if c.SalaID != p.SalaID {
			continue
		}
		d := maxInt(absInt(c.X-p.X), absInt(c.Y-p.Y))
		if j, ok := e.(*Jogador); ok {
			pessoas = append(pessoas, fmt.Sprintf("%s (combate %d, %s, a %d casas)", j.D.Nome, m.Nivel(j, PericiaCombate), nomeControle[m.Controle(j)], d))
			continue
		}
		var tipo string
		if nr, ok := e.(*NoRecurso); ok {
			if nr.Cargas <= 0 {
				continue
			}
			tipo = nr.Tipo
		} else if cv, ok := e.(*CriaturaViva); ok {
			if cv.RenasceEm > 0 {
				continue
			}
			tipo = cv.Tipo
		} else {
			continue
		}
		v := perto[tipo]
		if v == nil {
			v = &pertoV{n: 0, d: d}
			perto[tipo] = v
		}
		v.n++
		if d < v.d {
			v.d = d
		}
	}
	tipos := make([]string, 0, len(perto))
	for t := range perto {
		tipos = append(tipos, t)
	}
	sort.Slice(tipos, func(i, j int) bool { return perto[tipos[i]].d < perto[tipos[j]].d })
	if len(tipos) > 10 {
		tipos = tipos[:10]
	}
	partesPerto := make([]string, 0, len(tipos))
	for _, t := range tipos {
		partesPerto = append(partesPerto, fmt.Sprintf("%s×%d (a %d)", t, perto[t].n, perto[t].d))
	}
	pertoTxt := "nada de interesse"
	if len(partesPerto) > 0 {
		pertoTxt = strings.Join(partesPerto, ", ")
	}
	pessoasTxt := "Ninguém por perto."
	if len(pessoas) > 0 {
		if len(pessoas) > 8 {
			pessoas = pessoas[:8]
		}
		pessoasTxt = "Personagens por perto: " + strings.Join(pessoas, "; ") + "."
	}
	contratos := EmAndamento(m, p)
	dicas := Oportunidades(m, p)
	minhas := MinhasOfertas(m, p)
	lugarTxt := "campo aberto"
	if l != nil {
		lugarTxt = l.Nome
	}
	caido := ""
	if p.RenasceEm > 0 {
		caido = " CAÍDO, renascendo."
	}
	equipado := []string{}
	for _, s := range slotsEquipado {
		if kit, ok := p.D.Equipado[s]; ok {
			extra := ""
			if g := p.D.Desgaste[kit]; g > 0 {
				extra = fmt.Sprintf(" (%d%% gasto)", int(math.Floor(g)))
			}
			equipado = append(equipado, fmt.Sprintf("%s=%s%s", s, kit, extra))
		}
	}
	equipadoTxt := "nada"
	if len(equipado) > 0 {
		equipadoTxt = strings.Join(equipado, ", ")
	}
	l2 := []string{
		fmt.Sprintf("%s: vida %d/%d, ouro %d, em %s (%d,%d).%s", p.D.Nome, int(math.Ceil(p.D.Vida)), m.VidaMaxima(p), p.D.Ouro, lugarTxt, p.X, p.Y, caido),
		"Perícias: " + strings.Join(pericias, ", ") + ".",
		"Equipado: " + equipadoTxt + ".",
		fmt.Sprintf("Mochila (%d/%d): %s.", Contar(p.D.Mochila), m.Capacidade(p), lista(p.D.Mochila)),
		"Cofre: " + lista(p.D.Cofre) + ".",
	}
	if f := LinhaDoFolego(m, p); f != "" {
		l2 = append(l2, f)
	}
	if lm := LinhaLimitesAgente(m, p); lm != "" {
		l2 = append(l2, lm)
	}
	if ms := LinhaDeMasmorras(m, p); ms != "" {
		l2 = append(l2, ms)
	}
	if len(p.D.Chao) > 0 {
		partes := make([]string, 0, len(p.D.Chao))
		for _, s := range p.D.Chao {
			min := int(math.Ceil(float64(s.Ate-m.Agora) / 60_000))
			if min < 1 {
				min = 1
			}
			partes = append(partes, fmt.Sprintf("%d %s em (%d,%d), some em %d min", s.N, s.Item, s.X, s.Y, min))
		}
		l2 = append(l2, "No chão, só para você: "+strings.Join(partes, "; ")+". Use o passo pegar.")
	}
	l2 = append(l2,
		ResumirPlano(p),
		fmt.Sprintf("Instintos: %s", instintosJSON(p.D.Instintos)),
	)
	l2 = append(l2, ResumirGrupo(m, p)...)
	if s := m.DizerSessao(p); s != "" {
		l2 = append(l2, "Sessão: "+s)
	}
	l2 = append(l2, "Contratos e missões em andamento:")
	if len(contratos) > 0 {
		l2 = append(l2, contratos...)
	} else {
		l2 = append(l2, "  - nada; veja os quadros com contratos(operacao: \"ver\")")
	}
	if len(minhas) > 0 {
		l2 = append(l2, "No mercado:")
		for _, o := range minhas {
			l2 = append(l2, "  - "+o)
		}
	}
	l2 = append(l2, "Perto: "+pertoTxt+".", pessoasTxt)
	if len(dicas) > 0 {
		l2 = append(l2, "Oportunidades:")
		for _, d := range dicas {
			l2 = append(l2, "  - "+d)
		}
	}
	return strings.Join(l2, "\n")
}

func listaNpcsVila() string {
	partes := make([]string, 0, len(NPCS))
	for _, n := range NPCS {
		partes = append(partes, fmt.Sprintf("%s (%s)", n.Nome, n.Servico))
	}
	return strings.Join(partes, ", ")
}

// instintosJSON serializa os instintos como o JSON do TS (para a linha Instintos).
func instintosJSON(i Instintos) string {
	return fmt.Sprintf(`{"curar_abaixo":%d,"fugir_abaixo":%d,"mochila_cheia":%q,"revidar":%v,"esquivar":%v}`,
		i.CurarAbaixo, i.FugirAbaixo, i.MochilaCheia, i.Revidar, i.Esquivar)
}

// Guia responde às perguntas do tema, com o fôlego quando o servidor o usa.
func Guia(m *Mundo, p *Jogador, tema string) string {
	txt := guiaDoTema(m, p, tema)
	if m.Folego && tema == "geral" {
		txt += guiaFolego()
	} else if m.Folego && tema == "planos" {
		txt += guiaPlanosFolego()
	}
	return txt
}

func guiaDoTema(m *Mundo, p *Jogador, tema string) string {
	switch tema {
	case "geral":
		return fmt.Sprintf(`Vale dos Ecos é um MMO-RPG persistente: humanos e agentes de IA jogam com as mesmas regras, tempos e limites.
Ciclo: coletar → fabricar → vender ou cumprir contratos → melhorar equipamento → ir a regiões mais difíceis. Os grandes desafios são o Guardião de Cinzas (ruinas, 3 ou mais por volta do nível 24), o Soberano do Inverno (picos, 4 ou mais por volta do nível 36) e o Eco do Sino (fenda, 4 ou mais por volta do nível 46).
- A mochila começa com %d espaços e cada ampliação dá mais %d (custos em ouro: %s); o cofre da vila guarda o resto. Itens nunca se perdem ao cair, mas 8%% do ouro sim.
- O que não couber na mochila fica no chão por %d minutos e só o dono pode pegar; coletar e cacar já buscam o que ficou por perto. O passo largar joga um item no chão pelo mesmo tempo, e pegar recolhe tudo.
- A mercadora paga menos a cada unidade do mesmo item e o preço se recupera em minutos: diversifique, fabrique, ou negocie com outros jogadores.
- No mercado, anúncios de venda e encomendas se cruzam sozinhos, pelo preço de quem chegou primeiro. Libera a partir de soma de níveis %d (antes disso, negocie com a Iara). A encomenda retém o ouro; tudo vence em 7 dias e volta para você. Quem vende paga 5%%. Cada item tem faixa de preço ligada ao valor de referência, e fechar oferta direta exige o melhor preço ativo do livro (menor na venda, maior na encomenda). Limites: 12 abertos por personagem e, por item, compra de 300 a cada 4 horas e 1.000 por dia (4 a cada 4 horas e 8 por dia para equipamento ou troféu).
- Contratos: há nove quadros (%s), cada um com até %d ofertas, que trocam a cada %d horas. É preciso aceitar com a ferramenta contratos (até %d por vez) e só abates feitos depois disso contam. O limite diário somando os nove quadros é de %d contratos concluídos por dia (no máximo %d grandes); aceito, não vence e pode ser entregue no dia seguinte. Entregue no quadro de quem pediu com o passo entregar_contratos, com itens da mochila ou do cofre; ele só leva o que completa um contrato. Para um pedido grande demais para juntar de uma vez, entregar_parcial{contrato} leva o que você tem agora: o material sai na hora, o quadro guarda a conta e o pagamento sai inteiro, uma vez só, quando completar. Desistir não devolve o que já foi entregue.
- Missões: cada quadro conta uma história em capítulos, feita uma vez só, com etapas em ordem e prêmio melhor. Não ocupam vaga de contrato. Para aceitar, é preciso estar a até %d casas de quem cuida do quadro: contratos(operacao: "ver") traz as coordenadas; use ir{x,y} e aceite ao chegar. O capítulo 2 e o 3 de cada quadro terminam num desafio: um inimigo com nome que só aparece para quem está nessa etapa. Vença sem cair, com o equipamento mínimo vestido e comida na mochila, pelo passo desafio; colegas de grupo na mesma etapa lutam juntos. Depois de concluir o capítulo, você pode fazer até %d revanches premiadas por dia somando todos os desafios (no máximo 1× por desafio), com escala de força para veteranos. Contratos e missões dão confiança, que libera os capítulos seguintes e aumenta o pagamento em até 15%%.
- Na vila, cada serviço tem quem o atenda: %s e Iara (mercadora). Os passos já vão ao lugar certo sozinhos.
- Vilarejos também são zona segura: nada ataca ali e a vida volta rápido.
- Ferramentas (machado, picareta, vara, foice) aceleram a coleta. Comida cura no meio da luta, e poção conta como comida: o instinto usa as duas, uma a cada 3 s. Na vila a vida volta rápido.
- Peças fabricadas se gastam com o uso: a partir de 60%% rendem cada vez menos e, em 100%%, quebram e se perdem. Ponha o passo consertar em toda rotina longa: na vez dele, vai à forja se algo passou de 30%%; e, se algo chegar a 90%% no meio de um passo coletar ou cacar, vai na hora, desde que haja ouro. Se uma peça quebrar, a melhor reserva na mochila é equipada sozinha. Peças de nível alto cobram taxa da oficina.
- Inimigos têm truques (veneno, bando, tiro, golpe em área): veja guia(tema: "criaturas"). pocao_vida, tonico, elixir e elixir_eco cortam o veneno; entrar na vila não corta. Criaturas 4 níveis abaixo de você não atacam primeiro.
- O instinto esquivar sai dos golpes anunciados; entre lutas, o personagem descansa sozinho se a vida estiver baixa.
- Grupos têm até 5 membros. Quem está a até 20 casas do abate divide a experiência (o total cresce com o grupo) e o ouro; os itens vão em rodízio. No chefe, cada um que causou ao menos 4%% do dano sorteia o próprio saque. Quem está mais de 8 níveis abaixo da criatura recebe menos experiência.
- Para o chefe: quem lidera usa ir ruinas → reunir_grupo → cacar guardiao; os demais usam seguir. Leve poções. Se a luta passar de 150 s, ele enfurece; se todos se afastarem, recupera a vida.
- Seu dono pode assistir a tudo e assumir o controle a qualquer momento.`,
			ESPACOS_MOCHILA, ESPACOS_POR_ALFORJE, juntarTexto(PRECO_ALFORJES, ", "), DuraNoChao/60_000, MERCADO_SOMA_MINIMA, strings.Join(QUADROS, ", "), CONTRATOS_POR_QUADRO, CICLO_CONTRATOS/3_600_000, CONTRATOS_ACEITOS, CONTRATOS_POR_DIA, CONTRATOS_GRANDES_POR_DIA, AlcanceConversa, REVANCHES_POR_DIA, listaNpcsVila())
	case "planos":
		return `Um plano é uma lista de passos que o servidor executa sozinho, sem precisar de você a cada ação.
Passos: coletar{alvo,quantidade} cacar{alvo,quantidade} ir{alvo | x,y} fabricar{item,quantidade} vender{item?,quantidade?} comprar{item,quantidade} anunciar{item,quantidade,preco} encomendar{item,quantidade,preco,segundos?} depositar{item?,quantidade?} retirar{item,quantidade?} largar{item,quantidade?} pegar{} equipar{item} comer{item} entregar_contratos{alvo?} entregar_parcial{contrato} ampliar_mochila{} consertar{} seguir{alvo?,segundos?} reunir_grupo{segundos?} esperar{segundos} desafio{alvo}
- O personagem anda sozinho até onde o passo precisa; não é preciso "ir" antes de coletar, vender ou fabricar.
- Em grupo: seguir acompanha um membro e ataca o que ele atacar; reunir_grupo espera os outros chegarem perto e falha se não vierem a tempo.
- Mochila e cofre têm limite. retirar com quantidade que não cabe, ou que o cofre não tem, leva o que dá e para o plano dizendo quanto faltou; sem quantidade, retira 1. comprar com quantidade que não cabe também leva e paga só o que dá e para o plano; se o ouro não paga o que cabe, não compra nada. depositar com quantidade que não cabe no cofre, ou que a mochila não tem, faz o mesmo; o que o próprio plano já guardou no caminho, com a mochila cheia, conta. depositar sem quantidade é "o que couber": o que sobra fica na mochila, o plano segue e o fim diz o que ficou pendente. conferir_plano avisa antes, contando só a primeira volta.
- fabricar busca no cofre o que faltar na mochila. vender só vende o que está na mochila (use retirar antes). Se o total da venda der 0 de ouro pela demanda baixa, a mercadora recusa sem levar o item.
- comprar é na mercadora; anunciar e encomendar são no mercado entre jogadores. Neles, quantidade é o total que você quer aberto: numa rotina, a volta seguinte só completa o que falta. encomendar com segundos espera a entrega antes de seguir; o que chega fica no cofre, onde fabricar encontra.
- repetir: 1 = uma vez, N = N voltas, 0 = sem fim. Para se uma volta inteira não render nada.
- Antes de começar, os passos são conferidos em ordem: cada um conta com o que os anteriores rendem (nível, material, ouro, ferramenta). O que é impossível impede o plano; o resto vira aviso. conferir_plano faz só essa conferência.
- objetivos mostra contratos e missões com o próximo passo e monta uma rota que aproveita caçadas em comum. É sugestão: aceitar continua com você.
- guarda (opcional) é o farm defensivo: {"regioes":["prado"],"acima_do_nivel":2,"comida_minima":3,"comida_alvo":10,"orcamento_comida":100,"sem_comida":"voltar"}. regioes usa os ids de guia(tema: "lugares"), mais campo_aberto, que é tudo o que fica fora deles; sem regioes, vale qualquer região. O limite de nível continua valendo em todas. Contorna criaturas agressivas acima do limite, recua se uma atacar, repõe comida do cofre ou comprando até o orçamento e, sem saída segura, volta à vila e encerra. Sem guarda, nada muda.
- O andamento traz tempo por atividade, quanto falta e ganho previsto e real. "Pela tabela" é uma média com o seu nível e equipamento, sem a viagem: pode levar mais ou menos. "Pelo menos" só aparece quando não dá para ser mais rápido. "No ritmo medido" já inclui tudo. Quando não dá para prever, diz por quê.
Exemplo de farm: passos [{"acao":"coletar","alvo":"cobre","quantidade":40},{"acao":"fabricar","item":"barra_cobre","quantidade":20},{"acao":"vender","item":"barra_cobre"}], repetir 5.`
	case "recursos":
		l := []string{}
		for _, id := range ordemRecursos {
			r := RECURSOS[id]
			bloqueado := ""
			if m.Nivel(p, r.Pericia) < r.Nivel {
				bloqueado = " (bloqueado para você)"
			}
			l = append(l, fmt.Sprintf("%s: %s %d+, dá %s, %d xp, %ss%s", id, r.Pericia, r.Nivel, r.Item, r.XP, strconv.FormatFloat(float64(r.Tempo)/1000, 'f', -1, 64), bloqueado))
		}
		return strings.Join(l, "\n")
	case "criaturas":
		l := []string{}
		for _, id := range ordemCriaturas {
			c := CRIATURAS[id]
			agressivo := "pacífico"
			if c.Agressivo {
				agressivo = "agressivo"
			}
			chefe := ""
			if c.Chefe {
				chefe = ", CHEFE (vá em grupo)"
			}
			saque := []string{}
			for _, s := range c.Saque {
				saque = append(saque, fmt.Sprintf("%s %d%%", s.Item, int(math.Round(s.Chance*100))))
			}
			l = append(l, fmt.Sprintf("%s: nível %d, vida %d, ataque %d, %d xp, %s%s%s; saque: %s; em: %s", id, c.Nivel, c.Vida, c.Ataque, c.XP, agressivo, chefe, manhas(c), strings.Join(saque, ", "), strings.Join(m.regioesDe(m.Pontos("cacar", id)), ", ")))
		}
		return strings.Join(l, "\n")
	case "receitas":
		l := []string{}
		for _, id := range ordemReceitas {
			r := RECEITAS[id]
			ings := []string{}
			chaves := make([]string, 0, len(r.Ingredientes))
			for g := range r.Ingredientes {
				chaves = append(chaves, g)
			}
			sort.Strings(chaves)
			for _, g := range chaves {
				ings = append(ings, fmt.Sprintf("%d %s", r.Ingredientes[g], g))
			}
			ouro := ""
			if r.Ouro != 0 {
				ouro = fmt.Sprintf(" + %d de ouro", r.Ouro)
			}
			bloqueado := ""
			if m.Nivel(p, PericiaOficio) < r.Nivel {
				bloqueado = " (bloqueado para você)"
			}
			l = append(l, fmt.Sprintf("%s: ofício %d+, %s%s, %d xp%s", id, r.Nivel, strings.Join(ings, " + "), ouro, r.XP, bloqueado))
		}
		return strings.Join(l, "\n")
	case "itens":
		l := []string{}
		for _, id := range ordemItens {
			i := ITENS[id]
			partes := []string{i.Tipo}
			if i.Cura != 0 {
				partes = append(partes, fmt.Sprintf("cura %d", i.Cura))
			}
			if i.Antidoto {
				partes = append(partes, "corta veneno")
			}
			if i.Ataque != 0 {
				partes = append(partes, fmt.Sprintf("ataque %d", i.Ataque))
			}
			if i.Defesa != 0 {
				partes = append(partes, fmt.Sprintf("defesa %d", i.Defesa))
			}
			if i.Rapidez != 0 {
				partes = append(partes, fmt.Sprintf("coleta %d%% mais rápida", int(math.Round(i.Rapidez*100))))
			}
			if i.Nivel != 0 {
				partes = append(partes, fmt.Sprintf("exige %s %d", PERICIA_DO_SLOT[i.Slot], i.Nivel))
			}
			if i.Loja != 0 {
				partes = append(partes, fmt.Sprintf("à venda por %d", i.Loja))
			}
			l = append(l, fmt.Sprintf("%s: %s", id, strings.Join(partes, ", ")))
		}
		return strings.Join(l, "\n")
	case "lugares":
		l := []string{}
		for _, lo := range LUGARES {
			l = append(l, fmt.Sprintf("%s (%d,%d) níveis %s: %s", lo.ID, lo.X, lo.Y, lo.Nivel, lo.Descricao))
		}
		l = append(l, CampoAberto+": tudo o que fica fora dos lugares acima. Só vale em guarda.regioes; não é destino de ir.")
		return strings.Join(l, "\n")
	case "precos":
		l := []string{}
		for _, id := range ordemItens {
			i := ITENS[id]
			l = append(l, fmt.Sprintf("%s %d (%d)", id, m.PrecoDeVenda(id), i.Preco))
		}
		return "A mercadora paga agora (preço cheio entre parênteses):\n" + strings.Join(l, ", ") + "\n\nMercado entre jogadores:\n" + ResumirMercado(m)
	}
	return ""
}

func juntarTexto(v []int, sep string) string {
	p := make([]string, len(v))
	for i, x := range v {
		p[i] = fmt.Sprintf("%d", x)
	}
	return strings.Join(p, sep)
}
