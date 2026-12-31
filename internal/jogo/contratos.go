// Contratos e missões. Contrato: trabalho avulso, renovado uma vez por dia, que o jogador escolhe e aceita.
// Missão: capítulo da história de cada quadro, feito uma vez só. Os dois rendem confiança, e a confiança abre os próximos capítulos.
//
// Porte fiel de src/contratos.ts.
package jogo

import (
	"fmt"
	"math"
	"sort"
)

// QUADROS são os quadros de contratos: a vila e cada vilarejo, na ordem de VILAREJOS.
var QUADROS = montarQuadros()

func montarQuadros() []string {
	out := []string{"vila"}
	for _, v := range VILAREJOS {
		out = append(out, v.ID)
	}
	return out
}

// Fonte é de onde sai o que um pedido quer: a perícia e o nível que ele exige, e quanto ensina por unidade.
type Fonte struct {
	Pericia Pericia `json:"pericia"`
	Nivel   int     `json:"nivel"`
	XP      int     `json:"xp"`
}

// Premio é o que uma missão paga e exige, calculado das etapas.
type Premio struct {
	Ouro int64           `json:"ouro"`
	XP   map[Pericia]int `json:"xp"`
}

// Exigencia é um requisito de perícia (nível mínimo) de uma missão.
type Exigencia struct {
	Pericia Pericia `json:"pericia"`
	Nivel   int     `json:"nivel"`
}

// PedidoVisto é o recorte de um pedido (ou etapa) usado por DescreverPedido.
type PedidoVisto struct {
	Tipo       string
	Alvo       string
	Quantidade int
}

func nomeDo(id string) string {
	for _, l := range LUGARES {
		if l.ID == id {
			return l.Nome
		}
	}
	return id
}

// FonteDoPedido devolve de onde sai o que um pedido quer: a perícia e o nível que ele exige, e quanto ensina por unidade.
func FonteDoPedido(tipo, alvo string) (Fonte, error) {
	if tipo == "cacar" {
		c := CRIATURAS[alvo]
		return Fonte{Pericia: PericiaCombate, Nivel: c.Nivel, XP: c.XP}, nil
	}
	for _, k := range ordemRecursos {
		r := RECURSOS[k]
		if r.Item == alvo {
			return Fonte{Pericia: r.Pericia, Nivel: r.Nivel, XP: r.XP}, nil
		}
	}
	if f, ok := RECEITAS[alvo]; ok {
		return Fonte{Pericia: PericiaOficio, Nivel: f.Nivel, XP: f.XP}, nil
	}
	c, ok := quemLarga(alvo)
	if !ok {
		return Fonte{}, fmt.Errorf("Pedido sem origem: %s", alvo)
	}
	return Fonte{Pericia: PericiaCombate, Nivel: c.Nivel, XP: c.XP}, nil
}

func mustFonte(tipo, alvo string) Fonte {
	f, err := FonteDoPedido(tipo, alvo)
	if err != nil {
		panic(err)
	}
	return f
}

func quemLarga(item string) (Criatura, bool) {
	for _, k := range ordemCriaturas {
		c := CRIATURAS[k]
		if c.Chefe {
			continue
		}
		for _, s := range c.Saque {
			if s.Item == item {
				return c, true
			}
		}
	}
	return Criatura{}, false
}

func lutaDe(nivel int) float64 {
	n := float64(nivel)
	return 4 + 0.9*n + 0.017*n*n
}

// Esforco são segundos por unidade, para quem está no nível do pedido e com o equipamento dele.
// Curvas ajustadas a rotinas simuladas de 15 min, com idas ao cofre e descanso.
func Esforco(tipo, alvo string) float64 {
	if tipo == "cacar" {
		return lutaDe(CRIATURAS[alvo].Nivel)
	}
	for _, k := range ordemRecursos {
		r := RECURSOS[k]
		if r.Item == alvo {
			return float64(r.Tempo)/1000 + 0.6
		}
	}
	if f, ok := RECEITAS[alvo]; ok {
		s := float64(f.Tempo) / 1000
		for _, ing := range ordemItens {
			n, ok := f.Ingredientes[ing]
			if !ok {
				continue
			}
			s += float64(n) * Esforco("entregar", ing)
		}
		return s
	}
	c, _ := quemLarga(alvo)
	var s Saque
	for _, x := range c.Saque {
		if x.Item == alvo {
			s = x
			break
		}
	}
	return lutaDe(c.Nivel) / ((s.Chance * float64(s.Min+s.Max)) / 2)
}

// MinutosPara estima minutos de rotina para o que falta, sem a viagem.
// nil quando não dá para prever: chefe depende do grupo, visita depende da distância.
func MinutosPara(tipo, alvo string, falta int) *int {
	if tipo == "visitar" || tipo == TipoDesafio || tipo == TipoEscutar || tipo == TipoDizer || (tipo == "cacar" && CRIATURAS[alvo].Chefe) {
		return nil
	}
	if falta <= 0 {
		return ptrInt(0)
	}
	t := "entregar"
	if tipo == "cacar" {
		t = "cacar"
	}
	v := int(math.Ceil(float64(falta) * Esforco(t, alvo) / 60))
	if v < 1 {
		v = 1
	}
	return &v
}

// MinutosDaMissao soma o tempo das etapas. Entregar o que a etapa anterior mandou fabricar não conta de novo.
func MinutosDaMissao(m Missao) int {
	s := 0
	for n, e := range m.Etapas {
		if e.Tipo == "entregar" && n > 0 && m.Etapas[n-1].Tipo == "fabricar" && m.Etapas[n-1].Alvo == e.Alvo {
			continue
		}
		if mp := MinutosPara(e.Tipo, e.Alvo, e.Quantidade); mp != nil {
			s += *mp
		}
	}
	return s
}

func redondo(n float64) int {
	if n >= 100 {
		return jsRound(n/10) * 10
	}
	if n >= 20 {
		return jsRound(n/5) * 5
	}
	v := jsRound(n)
	if v < 1 {
		return 1
	}
	return v
}

// valor é o ouro por unidade: entregar paga um pouco mais que a mercadora com a
// demanda cheia, e sem o preço cair a cada unidade.
func valor(tipo, alvo string) float64 {
	if tipo == "entregar" {
		return float64(ITENS[alvo].Preco) * 1.1
	}
	c := CRIATURAS[alvo]
	if c.Chefe {
		return float64(c.Ouro[1] * 2)
	}
	return float64(c.Nivel)*1.5 + 3
}

func pedidoDaEtapa(e Etapa) (Pedido, bool) {
	if e.Tipo == "visitar" || e.Tipo == TipoDesafio || e.Tipo == TipoEscutar {
		return Pedido{}, false
	}
	t := "entregar"
	if e.Tipo == "cacar" || e.Tipo == TipoDizer { // dizer pede e paga o mesmo que vencer: quem erra tem de lutar
		t = "cacar"
	}
	return Pedido{Tipo: t, Alvo: e.Alvo, Texto: ""}, true
}

// PremioDaMissao devolve o que a missão paga e exige, calculado das etapas.
func PremioDaMissao(m Missao) Premio {
	ouro := 0.0
	xp := map[Pericia]int{}
	for _, e := range m.Etapas {
		if e.Tipo == TipoDesafio {
			v := DESAFIOS[e.Alvo].Valor()
			ouro += float64(v.Ouro)
			xp[PericiaCombate] += v.XP
			continue
		}
		q, ok := pedidoDaEtapa(e)
		if !ok {
			ouro += 40
			continue
		}
		f := mustFonte(q.Tipo, q.Alvo)
		if e.Tipo != "fabricar" { // fabricar já é seguido da entrega: paga uma vez só
			ouro += float64(e.Quantidade) * valor(q.Tipo, q.Alvo)
		}
		if e.Tipo != "entregar" || f.Pericia != PericiaOficio {
			xp[f.Pericia] = jsRound(float64(xp[f.Pericia]) + float64(e.Quantidade)*float64(f.XP)*0.5)
		}
	}
	return Premio{Ouro: int64(jsRound(ouro/10) * 10), XP: xp}
}

// exigenciasOrdenadas mantém a ordem de inserção do TS: primeiro m.exige, depois as etapas.
func exigenciasOrdenadas(m Missao) []Exigencia {
	out := []Exigencia{}
	idx := map[Pericia]int{}
	set := func(p Pericia, n int) {
		if i, ok := idx[p]; ok {
			if n > out[i].Nivel {
				out[i].Nivel = n
			}
			return
		}
		idx[p] = len(out)
		out = append(out, Exigencia{Pericia: p, Nivel: n})
	}
	if len(m.Exige) > 0 {
		chaves := make([]string, 0, len(m.Exige))
		for k := range m.Exige {
			chaves = append(chaves, k)
		}
		sort.Strings(chaves)
		for _, k := range chaves {
			set(Pericia(k), m.Exige[k])
		}
	}
	for _, e := range m.Etapas {
		if e.Tipo == TipoDesafio {
			set(PericiaCombate, DESAFIOS[e.Alvo].CombateMinimo())
			continue
		}
		q, ok := pedidoDaEtapa(e)
		if !ok {
			continue
		}
		f := mustFonte(q.Tipo, q.Alvo)
		n := f.Nivel
		if f.Pericia == PericiaCombate {
			n -= 2
		}
		atual := 1
		if i, ok := idx[f.Pericia]; ok {
			atual = out[i].Nivel
		}
		if n > atual {
			atual = n
		}
		set(f.Pericia, atual)
	}
	return out
}

// ExigenciaDaMissao devolve o nível mínimo de cada perícia exigido pela missão.
func ExigenciaDaMissao(m Missao) map[Pericia]int {
	r := map[Pericia]int{}
	for _, e := range exigenciasOrdenadas(m) {
		r[e.Pericia] = e.Nivel
	}
	return r
}

// GrauDe é o índice em CONFIANCA do grau alcançado com aqueles pontos, ou -1.
func GrauDe(pontos int) int {
	for i := len(CONFIANCA) - 1; i >= 0; i-- {
		if pontos >= CONFIANCA[i].Pontos {
			return i
		}
	}
	return -1
}

// ConfiancaDoContrato é quanto rende de confiança: contratos pelo tamanho.
func ConfiancaDoContrato(tamanho int) int {
	return []int{1, 2, 4}[tamanho]
}

// ConfiancaDaMissao é quanto rende de confiança: capítulos pela posição na história.
func ConfiancaDaMissao(n int) int {
	return 3 + 2*n
}

// Contratos são os quadros de contratos e as histórias de cada personagem.
type Contratos struct {
	mundo *Mundo
	sorte func() float64
}

// NewContratos monta os contratos sobre um mundo e uma fonte de sorte.
func NewContratos(mundo *Mundo, sorte func() float64) *Contratos {
	return &Contratos{mundo: mundo, sorte: sorte}
}

// Ciclo é o número do ciclo atual de contratos.
func (c *Contratos) Ciclo() int {
	return int(math.Floor(float64(c.mundo.Agora-HORA_DOS_QUADROS) / float64(CICLO_CONTRATOS)))
}

// RenovaEm são os milissegundos até os quadros trocarem.
func (c *Contratos) RenovaEm() int64 {
	return int64(c.Ciclo()+1)*CICLO_CONTRATOS + HORA_DOS_QUADROS - c.mundo.Agora
}

// Quadro devolve o quadro do personagem num povoado, criando-o se ainda não existe.
func (c *Contratos) Quadro(p *Jogador, id string) *Quadro {
	if p.D.Quadros == nil {
		p.D.Quadros = map[string]*Quadro{}
	}
	q := p.D.Quadros[id]
	if q == nil {
		q = &Quadro{Ciclo: -1, Postos: 0, Confianca: 0, Missao: 0, Etapa: nil}
		p.D.Quadros[id] = q
	}
	q.converterOrdem(id)
	return q
}

// Renovar troca as ofertas quando vira o dia. Cada quadro põe no máximo três por
// dia: cumprir, desistir ou subir de nível não traz outras no lugar. Só completa
// vagas que ficaram em branco porque nenhum pedido cabia no nível.
func (c *Contratos) Renovar(p *Jogador) {
	c.sincronizarCota(p)
	if p.D.Quadros == nil {
		p.D.Contratos = []Contrato{} // contratos do sistema antigo: curtos demais para valer aqui
	}
	for _, id := range QUADROS {
		q := c.Quadro(p, id)
		if q.Ciclo != c.Ciclo() {
			novos := make([]Contrato, 0, len(p.D.Contratos))
			for _, x := range p.D.Contratos {
				if x.Quadro != id || x.Aceito {
					novos = append(novos, x)
				}
			}
			p.D.Contratos = novos
			q.Ciclo = c.Ciclo()
			q.Postos = 0
			MarcarEuSujo(p, EuContratos|EuQuadros)
		}
		for q.Postos < CONTRATOS_POR_QUADRO {
			ct := c.sortear(p, id, q.Postos)
			if ct == nil {
				break
			}
			p.D.Contratos = append(p.D.Contratos, *ct)
			q.Postos++
			MarcarEuSujo(p, EuContratos|EuQuadros)
		}
	}
}

func (c *Contratos) daConta(p *Jogador, q Pedido) bool {
	f := mustFonte(q.Tipo, q.Alvo)
	n := c.mundo.Nivel(p, f.Pericia)
	if f.Pericia == PericiaCombate {
		n += 2
	}
	return n >= f.Nivel
}

// pedidos: na vila cabe de tudo um pouco; os vilarejos têm lista própria.
// Ficam os seis pedidos mais avançados que o personagem alcança.
func (c *Contratos) pedidos(p *Jogador, id string) []Pedido {
	var tudo []Pedido
	for _, v := range VILAREJOS {
		if v.ID == id {
			tudo = v.Pedidos
			break
		}
	}
	if tudo == nil {
		for _, k := range ordemCriaturas {
			if CRIATURAS[k].Chefe {
				continue
			}
			tudo = append(tudo, Pedido{Tipo: "cacar", Alvo: k, Texto: ""})
		}
		for _, k := range ordemRecursos {
			tudo = append(tudo, Pedido{Tipo: "entregar", Alvo: RECURSOS[k].Item, Texto: ""})
		}
		for _, k := range ordemReceitas {
			if ITENS[k].Tipo == "material" {
				tudo = append(tudo, Pedido{Tipo: "entregar", Alvo: k, Texto: ""})
			}
		}
	}
	pode := make([]Pedido, 0, len(tudo))
	for _, q := range tudo {
		if c.daConta(p, q) {
			pode = append(pode, q)
		}
	}
	sort.SliceStable(pode, func(i, j int) bool {
		return mustFonte(pode[j].Tipo, pode[j].Alvo).Nivel < mustFonte(pode[i].Tipo, pode[i].Alvo).Nivel
	})
	if id != "vila" {
		if len(pode) > 6 {
			pode = pode[:6]
		}
		return pode
	}
	cacar := []Pedido{}
	entregar := []Pedido{}
	for _, q := range pode {
		if q.Tipo == "cacar" {
			if len(cacar) < 2 {
				cacar = append(cacar, q)
			}
		} else if len(entregar) < 6 {
			entregar = append(entregar, q)
		}
	}
	return append(cacar, entregar...)
}

func (c *Contratos) sortear(p *Jogador, id string, tamanho int) *Contrato {
	usados := map[string]bool{}
	for _, x := range p.D.Contratos {
		if x.Quadro == id {
			usados[x.Tipo+x.Alvo] = true
		}
	}
	ops := make([]Pedido, 0)
	for _, q := range c.pedidos(p, id) {
		if !usados[q.Tipo+q.Alvo] {
			ops = append(ops, q)
		}
	}
	if len(ops) == 0 {
		return nil
	}
	op := ops[int(c.sorte()*float64(len(ops)))]
	f := mustFonte(op.Tipo, op.Alvo)
	quantidade := redondo(float64(MINUTOS_TAMANHO[tamanho]) * 60 * (0.85 + c.sorte()*0.3) / Esforco(op.Tipo, op.Alvo))
	bonus := BONUS_TAMANHO[tamanho] * (1 + CONFIANCA[GrauDe(c.Quadro(p, id).Confianca)].Bonus)
	idc := p.D.ProximoContrato
	p.D.ProximoContrato++
	return &Contrato{
		ID:         idc,
		Quadro:     id,
		Tamanho:    tamanho,
		Tipo:       op.Tipo,
		Alvo:       op.Alvo,
		Quantidade: quantidade,
		Feito:      0,
		Ouro:       int64(jsRound(float64(quantidade) * valor(op.Tipo, op.Alvo) * bonus)),
		XP:         jsRound(float64(quantidade) * float64(f.XP) * 0.35 * bonus),
		Pericia:    f.Pericia,
	}
}

// ===== cota diária global ================================================

func (c *Contratos) sincronizarCota(p *Jogador) {
	ciclo := c.Ciclo()
	if p.D.ContratosCiclo != ciclo {
		mudou := p.D.ContratosHoje != 0 || p.D.ContratosGrandesHoje != 0
		p.D.ContratosCiclo = ciclo
		p.D.ContratosHoje = 0
		p.D.ContratosGrandesHoje = 0
		if mudou {
			MarcarEuSujo(p, EuContratos)
		}
	}
}

// ConcluidosHoje devolve quantos contratos (total e grandes) o personagem já concluiu no ciclo atual.
func (c *Contratos) ConcluidosHoje(p *Jogador) (total, grandes int) {
	c.sincronizarCota(p)
	return p.D.ContratosHoje, p.D.ContratosGrandesHoje
}

// RestamHoje devolve quantos contratos (total e grandes) ainda podem ser concluídos no ciclo atual.
func (c *Contratos) RestamHoje(p *Jogador) (total, grandes int) {
	t, g := c.ConcluidosHoje(p)
	return maxInt(0, CONTRATOS_POR_DIA-t), maxInt(0, CONTRATOS_GRANDES_POR_DIA-g)
}

// travaCota explica por que este contrato não pode ser aceito ou concluído hoje, ou devolve "".
func (c *Contratos) travaCota(p *Jogador, tamanho int, concluindo bool) string {
	total, grandes := c.ConcluidosHoje(p)
	if total >= CONTRATOS_POR_DIA {
		if concluindo {
			return fmt.Sprintf("Você já concluiu os %d contratos de hoje. Este contrato fica guardado para entregar amanhã, após as 3 h de Brasília.", CONTRATOS_POR_DIA)
		}
		return fmt.Sprintf("Você já concluiu os %d contratos de hoje. Novos contratos abrem às 3 h de Brasília.", CONTRATOS_POR_DIA)
	}
	if tamanho == 2 && grandes >= CONTRATOS_GRANDES_POR_DIA {
		if concluindo {
			return fmt.Sprintf("Você já concluiu os %d contratos de Trabalho de fôlego de hoje. Este contrato fica guardado para entregar amanhã, após as 3 h de Brasília.", CONTRATOS_GRANDES_POR_DIA)
		}
		return fmt.Sprintf("Você já concluiu os %d contratos de Trabalho de fôlego de hoje. Você ainda pode aceitar contratos menores ou esperar até as 3 h de Brasília.", CONTRATOS_GRANDES_POR_DIA)
	}
	return ""
}

// ===== escolhas do jogador ===============================================

// Aceitar aceita um contrato do quadro.
func (c *Contratos) Aceitar(p *Jogador, id int64) Resultado {
	if p.RenasceEm != 0 {
		return Falha("Você está caído.")
	}
	for i := range p.D.Contratos {
		x := &p.D.Contratos[i]
		if x.ID != id {
			continue
		}
		if x.Aceito {
			return Falha("Você já aceitou esse contrato.")
		}
		if trava := c.travaCota(p, x.Tamanho, false); trava != "" {
			return Falha(trava)
		}
		ativos := 0
		for _, q := range p.D.Contratos {
			if q.Aceito {
				ativos++
			}
		}
		if ativos >= CONTRATOS_ACEITOS {
			return Falha(fmt.Sprintf("Você já tem %d contratos em andamento. Entregue um ou desista dele.", CONTRATOS_ACEITOS))
		}
		x.Aceito = true
		MarcarEuSujo(p, EuContratos)
		c.mundo.Primeiro(p, "contrato")
		return Resultado{Ok: true, Valor: fmt.Sprintf("Contrato aceito: %s. Entregue em %s.", DescreverPedido(PedidoVisto{Tipo: x.Tipo, Alvo: x.Alvo, Quantidade: x.Quantidade}), nomeDo(x.Quadro))}
	}
	return Falha("Esse contrato não está mais no quadro.")
}

// Desistir devolve um contrato aceito.
func (c *Contratos) Desistir(p *Jogador, id int64) Resultado {
	if p.RenasceEm != 0 {
		return Falha("Você está caído.")
	}
	n := -1
	for i := range p.D.Contratos {
		if p.D.Contratos[i].ID == id && p.D.Contratos[i].Aceito {
			n = i
			break
		}
	}
	if n < 0 {
		return Falha("Você não tem esse contrato em andamento.")
	}
	x := p.D.Contratos[n]
	p.D.Contratos = append(p.D.Contratos[:n], p.D.Contratos[n+1:]...)
	MarcarEuSujo(p, EuContratos)
	if x.Entregue > 0 { // devolver o material faria do quadro um cofre sem limite
		return Resultado{Ok: true, Valor: fmt.Sprintf("Contrato devolvido. As %d× %s já entregues ficaram com o quadro, sem pagamento, e o pedido não volta hoje.", x.Entregue, ITENS[x.Alvo].Nome)}
	}
	return Resultado{Ok: true, Valor: "Contrato devolvido. Nada do que você juntou se perde, mas o pedido não volta hoje."}
}

// Trava diz por que o capítulo atual ainda não pode começar, ou "" se pode.
func (c *Contratos) Trava(p *Jogador, id string) string {
	q := c.Quadro(p, id)
	h := Historias[id]
	if q.Missao >= len(h.Missoes) || q.Missao < 0 || q.Etapa != nil {
		return ""
	}
	m := h.Missoes[q.Missao]
	grau := q.Missao
	if grau > len(CONFIANCA)-1 {
		grau = len(CONFIANCA) - 1
	}
	if GrauDe(q.Confianca) < grau {
		return fmt.Sprintf("Confiança “%s” (%d de %d): cumpra contratos daqui.", CONFIANCA[grau].Nome, q.Confianca, CONFIANCA[grau].Pontos)
	}
	falta := []Exigencia{}
	for _, e := range exigenciasOrdenadas(m) {
		if c.mundo.Nivel(p, e.Pericia) < e.Nivel {
			falta = append(falta, e)
		}
	}
	if len(falta) == 0 {
		return ""
	}
	partes := make([]string, 0, len(falta))
	for _, e := range falta {
		partes = append(partes, fmt.Sprintf("%s %d", PERICIAS[string(e.Pericia)], e.Nivel))
	}
	texto := partes[0]
	for _, t := range partes[1:] {
		texto += " e " + t
	}
	return fmt.Sprintf("Exige %s.", texto)
}

// Encarregado devolve quem conta a história deste quadro.
func (c *Contratos) Encarregado(id string) *Estrutura {
	for i := range c.mundo.Mapa.Estruturas {
		e := &c.mundo.Mapa.Estruturas[i]
		if e.Tipo == "encarregado" && e.Quadro == id {
			return e
		}
	}
	return nil
}

// AceitarMissao começa o capítulo atual do quadro.
func (c *Contratos) AceitarMissao(p *Jogador, id string) Resultado {
	h, ok := Historias[id]
	if !ok {
		return Falha(fmt.Sprintf("Não há quadro em \"%s\". Opções: %s.", id, juntar(QUADROS, ", ")))
	}
	q := c.Quadro(p, id)
	if q.Missao >= len(h.Missoes) || q.Missao < 0 {
		return Falha("Você já concluiu essa história.")
	}
	m := h.Missoes[q.Missao]
	if q.Etapa != nil {
		return Falha("Você já está nessa missão.")
	}
	if t := c.Trava(p, id); t != "" {
		return Falha(t)
	}
	if p.RenasceEm > 0 {
		return Falha("Você está caído.")
	}
	if e := c.Encarregado(id); e != nil {
		if maxInt(absInt(p.X-e.X), absInt(p.Y-e.Y)) > AlcanceConversa {
			return Falha(fmt.Sprintf("Para aceitar esta missão é preciso falar com %s, em %s. Vá até lá (passo ir com x %d e y %d) e aceite quando chegar.", e.Nome, nomeDo(id), e.X, e.Y))
		}
	}
	q.Etapa = &EtapaQuadro{N: 0, Feito: 0, Regra: REGRA_DESAFIOS}
	MarcarEuSujo(p, EuQuadros)
	return Resultado{Ok: true, Valor: fmt.Sprintf("Missão aceita: %s. Primeira etapa: %s.", m.Nome, DescreverPedido(PedidoVisto{Tipo: m.Etapas[0].Tipo, Alvo: m.Etapas[0].Alvo, Quantidade: m.Etapas[0].Quantidade}))}
}

func juntar(ps []string, sep string) string {
	out := ""
	for i, p := range ps {
		if i > 0 {
			out += sep
		}
		out += p
	}
	return out
}

// ===== progresso =========================================================

func (c *Contratos) tem(p *Jogador, item string) int {
	return p.D.Mochila[item] + p.D.Cofre[item]
}

// Falta é o que o quadro ainda tem a receber de um contrato de entrega.
func (x Contrato) Falta() int { return maxInt(0, x.Quantidade-x.Entregue) }

// Disponivel é o que está na mochila e no cofre e serve para o que falta. Ainda é do personagem: nada foi entregue.
func (c *Contratos) Disponivel(p *Jogador, x Contrato) int {
	if x.Tipo != TipoEntregar {
		return 0
	}
	return minInt(c.tem(p, x.Alvo), x.Falta())
}

// Feito é o quanto do contrato já está ao alcance: os abates ou, numa entrega, o entregue mais o disponível.
func (c *Contratos) Feito(p *Jogador, x Contrato) int {
	if x.Tipo == "cacar" {
		return x.Feito
	}
	return x.Entregue + c.Disponivel(p, x)
}

// Pronto diz se um contrato aceito já pode ser entregue.
func (c *Contratos) Pronto(p *Jogador, x Contrato) bool {
	return x.Aceito && c.Feito(p, x) >= x.Quantidade
}

// EtapaEmCurso é a etapa em curso, já com o quanto foi feito; false se não há
// missão ou se falta só voltar ao quadro.
func (c *Contratos) EtapaEmCurso(p *Jogador, id string) (Etapa, int, bool) {
	q := c.Quadro(p, id)
	if q.Etapa == nil {
		return Etapa{}, 0, false
	}
	m, ok := MissaoAtual(id, q)
	if !ok {
		return Etapa{}, 0, false
	}
	if q.Etapa.N >= len(m.Etapas) || q.Etapa.N < 0 {
		return Etapa{}, 0, false
	}
	e := m.Etapas[q.Etapa.N]
	if e.Tipo == "entregar" {
		n := c.tem(p, e.Alvo)
		if n > e.Quantidade {
			n = e.Quantidade
		}
		return e, n, true
	}
	return e, q.Etapa.Feito, true
}

// MissaoPronta diz se há algo a fazer no quadro: entregar a etapa ou concluir o capítulo.
func (c *Contratos) MissaoPronta(p *Jogador, id string) bool {
	if c.Quadro(p, id).Etapa == nil {
		return false
	}
	e, feito, ok := c.EtapaEmCurso(p, id)
	if !ok {
		return true
	}
	return e.Tipo == "entregar" && feito >= e.Quantidade
}

// Registrar conta um abate, uma peça feita ou um lugar visitado para o que estiver aceito.
func (c *Contratos) Registrar(p *Jogador, tipo, alvo string) {
	if tipo == "cacar" {
		for i := range p.D.Contratos {
			x := &p.D.Contratos[i]
			if !x.Aceito || x.Tipo != "cacar" || x.Alvo != alvo || x.Feito >= x.Quantidade {
				continue
			}
			MarcarEuSujo(p, EuContratos)
			x.Feito++
			if x.Feito == x.Quantidade {
				c.mundo.Evento(p, "contrato_pronto", fmt.Sprintf("Contrato pronto: %s. Volte a %s.", DescreverPedido(PedidoVisto{Tipo: x.Tipo, Alvo: x.Alvo, Quantidade: x.Quantidade}), nomeDo(x.Quadro)))
			}
		}
	}
	for _, id := range QUADROS {
		q := c.Quadro(p, id)
		if q.Etapa == nil {
			continue
		}
		m, ok := MissaoAtual(id, q)
		if !ok {
			continue
		}
		if q.Etapa.N >= len(m.Etapas) || q.Etapa.N < 0 {
			continue
		}
		e := m.Etapas[q.Etapa.N]
		if e.Tipo != tipo || e.Alvo != alvo {
			continue
		}
		MarcarEuSujo(p, EuQuadros)
		q.Etapa.Feito++
		if q.Etapa.Feito >= e.Quantidade {
			c.avancar(p, id)
		}
	}
}

func (c *Contratos) avancar(p *Jogador, id string) {
	q := c.Quadro(p, id)
	m, _ := MissaoAtual(id, q)
	q.Etapa = &EtapaQuadro{N: q.Etapa.N + 1, Feito: 0, Regra: q.Etapa.Regra}
	MarcarEuSujo(p, EuQuadros)
	h := Historias[id]
	if q.Etapa.N < len(m.Etapas) {
		e := m.Etapas[q.Etapa.N]
		c.mundo.Evento(p, "missao", fmt.Sprintf("%s: etapa cumprida. Agora: %s.", m.Nome, DescreverPedido(PedidoVisto{Tipo: e.Tipo, Alvo: e.Alvo, Quantidade: e.Quantidade})))
	} else {
		c.mundo.Evento(p, "missao", fmt.Sprintf("%s: tudo feito. Volte a %s e fale com %s.", m.Nome, nomeDo(id), h.Quem))
	}
}

// Entregar, no quadro: conclui o que estiver pronto, contratos e missão.
// Devolve quantas coisas foram resolvidas.
func (c *Contratos) Entregar(p *Jogador, id string) int {
	w := c.mundo
	n := 0
	copia := append([]Contrato{}, p.D.Contratos...)
	for _, x := range copia {
		if x.Quadro != id || !c.Pronto(p, x) {
			continue
		}
		if trava := c.travaCota(p, x.Tamanho, true); trava != "" {
			w.Evento(p, "aviso", trava)
			continue
		}
		if x.Tipo == "entregar" {
			c.tomar(p, x.Alvo, x.Falta())
		}
		if c.concluir(p, x) {
			n++
		}
	}
	for c.MissaoPronta(p, id) {
		n++
		if e, feito, ok := c.EtapaEmCurso(p, id); ok && e.Tipo == "entregar" && feito >= e.Quantidade {
			c.tomar(p, e.Alvo, e.Quantidade)
			c.avancar(p, id)
			continue
		}
		q := c.Quadro(p, id)
		h := Historias[id]
		m, _ := MissaoAtual(id, q)
		g := PremioDaMissao(m)
		q.Etapa = nil
		q.Missao++
		if p.D.Historia != nil {
			p.D.Historia.Missoes++
		}
		w.GanharOuro(p, g.Ouro, "missoes")
		for k, xp := range g.XP {
			w.GanharXp(p, k, xp)
		}
		for _, k := range ordemItens {
			x, ok := m.Itens[k]
			if !ok {
				continue
			}
			// prêmio vai direto ao cofre, mesmo cheio: não pode se perder
			p.D.Cofre[k] = p.D.Cofre[k] + x
			w.naSessao(p, func(s *Sessao) { mais(&s.Conseguidos, k, x) })
		}
		w.Evento(p, "missao", fmt.Sprintf("%s: “%s”", h.Quem, m.Fim))
		premios := []string{}
		for _, k := range ordemItens {
			if x, ok := m.Itens[k]; ok {
				premios = append(premios, fmt.Sprintf("%d× %s", x, ITENS[k].Nome))
			}
		}
		w.Evento(p, "missao", fmt.Sprintf("Missão concluída: %s. +%d de ouro e, no cofre, %s.", m.Nome, g.Ouro, juntar(premios, ", ")))
		if w.Feitos != nil {
			w.Feitos.Capitulo(p)
		}
		c.confiar(p, id, ConfiancaDaMissao(q.Missao-1))
	}
	return n
}

// concluir tira o contrato da lista e paga por ele. Quem já saiu da lista não recebe de novo.
func (c *Contratos) concluir(p *Jogador, x Contrato) bool {
	if c.travaCota(p, x.Tamanho, true) != "" {
		return false
	}
	idx := -1
	for i := range p.D.Contratos {
		if p.D.Contratos[i].ID == x.ID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return false
	}
	p.D.Contratos = append(p.D.Contratos[:idx], p.D.Contratos[idx+1:]...)
	c.sincronizarCota(p)
	p.D.ContratosHoje++
	if x.Tamanho == 2 {
		p.D.ContratosGrandesHoje++
	}
	MarcarEuSujo(p, EuContratos)
	w := c.mundo
	ouro, xp := x.Ouro, x.XP
	fator := 1.0
	if f := w.folego(p); f != nil {
		// Ouro e experiência acompanham o fôlego do momento, sem bônus de descanso.
		fator = f.rende()
	}
	if fator < 1 {
		ouro = int64(w.parcial(float64(x.Ouro), fator))
		xp = w.parcial(float64(x.XP), fator)
	}
	w.GanharOuro(p, ouro, "contratos")
	w.GanharXp(p, x.Pericia, xp)
	if p.D.Historia != nil {
		p.D.Historia.Contratos++
	}
	if fator < 1 {
		w.Evento(p, "contrato", fmt.Sprintf("Contrato cumprido (fôlego em %d%%): +%d de ouro e +%d de experiência em %s.", jsRound(fator*100), ouro, xp, PERICIAS[string(x.Pericia)]))
	} else {
		w.Evento(p, "contrato", fmt.Sprintf("Contrato cumprido: +%d de ouro e +%d de experiência em %s.", ouro, xp, PERICIAS[string(x.Pericia)]))
	}
	if w.Feitos != nil {
		w.Feitos.Contrato(p, x.Tamanho)
	}
	c.confiar(p, x.Quadro, ConfiancaDoContrato(x.Tamanho))
	return true
}

// aceitoDeEntrega acha um contrato de entrega em andamento, ou diz por que ele não aceita entrega em partes.
func aceitoDeEntrega(l []Contrato, id int64) (*Contrato, string) {
	x := contratoAceito(l, id)
	if x == nil {
		return nil, fmt.Sprintf("você não tem o contrato #%d em andamento.", id)
	}
	if x.Tipo != TipoEntregar {
		return nil, fmt.Sprintf("o contrato #%d é de caça: só contratos de entrega aceitam uma parte.", id)
	}
	return x, ""
}

// EntregarParcial leva ao quadro tudo o que há para um contrato, mesmo que não o complete. O material sai da mochila
// e do cofre na hora; o pagamento sai inteiro, uma vez só, quando a última unidade chega. Repetir só leva o que
// apareceu desde a última vez. Quem chama garante que o personagem está no quadro.
func (c *Contratos) EntregarParcial(p *Jogador, id int64) (levou int, completo bool, erro string) {
	x, erro := aceitoDeEntrega(p.D.Contratos, id)
	if erro != "" {
		return 0, false, erro
	}
	levou = c.Disponivel(p, *x)
	if levou >= x.Falta() {
		if trava := c.travaCota(p, x.Tamanho, true); trava != "" {
			return 0, false, trava
		}
	}
	if levou > 0 {
		c.tomar(p, x.Alvo, levou)
		x.Entregue += levou
		MarcarEuSujo(p, EuContratos)
	}
	if x.Falta() > 0 {
		return levou, false, ""
	}
	return levou, c.concluir(p, *x), ""
}

// emAberto descreve o que está aceito num quadro e ainda não pode ser concluído, ou "" se não há nada.
func (c *Contratos) emAberto(p *Jogador, id string) string {
	partes := []string{}
	for _, x := range p.D.Contratos {
		if x.Quadro != id || !x.Aceito || c.Pronto(p, x) {
			continue
		}
		partes = append(partes, c.situacao(p, x))
	}
	if len(partes) == 0 {
		return ""
	}
	return juntar(partes, ", ") + "."
}

// situacao diz em que ponto está um contrato aceito. O "contrato #N" daqui e de parcialEmAberto é o que
// pendenciasAoFim lê de volta, inclusive em plano salvo por versão anterior.
func (c *Contratos) situacao(p *Jogador, x Contrato) string {
	s := fmt.Sprintf("contrato #%d em %d de %d", x.ID, c.Feito(p, x), x.Quantidade)
	if n := c.Disponivel(p, x); n > 0 {
		s += fmt.Sprintf(" (%d seus, que o passo entregar_parcial pode levar já)", n)
	}
	return s
}

func parcialEmAberto(x Contrato) string {
	return fmt.Sprintf("contrato #%d em aberto, com %d de %d entregues e sem pagamento até completar", x.ID, x.Entregue, x.Quantidade)
}

// contratoAceito acha um contrato em andamento pelo número, ou nil se ele já foi pago ou devolvido.
func contratoAceito(l []Contrato, id int64) *Contrato {
	for i := range l {
		if l[i].ID == id && l[i].Aceito {
			return &l[i]
		}
	}
	return nil
}

func (c *Contratos) tomar(p *Jogador, item string, n int) {
	daMochila := p.D.Mochila[item]
	if daMochila > n {
		daMochila = n
	}
	if daMochila > 0 {
		c.mundo.TirarDe(p.D.Mochila, item, daMochila)
	}
	if n > daMochila {
		c.mundo.TirarDe(p.D.Cofre, item, n-daMochila)
	}
	c.mundo.naSessao(p, func(s *Sessao) { mais(&s.Entregues, item, n) })
	MarcarEuSujo(p, EuInv|EuCofre)
}

func (c *Contratos) confiar(p *Jogador, id string, n int) {
	q := c.Quadro(p, id)
	antes := GrauDe(q.Confianca)
	q.Confianca += n
	if c.mundo.Feitos != nil {
		c.mundo.Feitos.Confianca(p, q.Confianca-n, q.Confianca)
	}
	g := GrauDe(q.Confianca)
	MarcarEuSujo(p, EuQuadros|EuContratos)
	if g > antes {
		c.mundo.Evento(p, "missao", fmt.Sprintf("%s: agora você é “%s”. Contratos novos daqui pagam %d%% a mais.", nomeDo(id), CONFIANCA[g].Nome, jsRound(CONFIANCA[g].Bonus*100)))
	}
}

// DescreverPedido é o texto curto de um pedido ("Caçar 3× Lobo", "Ir até Minas Altas").
func DescreverPedido(q PedidoVisto) string {
	if q.Tipo == "visitar" {
		return fmt.Sprintf("Ir até %s", nomeDo(q.Alvo))
	}
	if q.Tipo == TipoEscutar {
		return fmt.Sprintf("Ficar parado em %s, escutando, por %d segundos", nomeDo(q.Alvo), q.Quantidade)
	}
	if q.Tipo == TipoDizer {
		return fmt.Sprintf("Dizer o recado, pelo chat, a até %d casas do %s", ALCANCE_RECADO, CRIATURAS[q.Alvo].Nome)
	}
	if q.Tipo == TipoDesafio {
		d := DESAFIOS[q.Alvo]
		return fmt.Sprintf("Enfrentar %s, em %s", d.Nome, nomeDo(d.Lugar))
	}
	verbo := map[string]string{"cacar": "Caçar", "entregar": "Entregar", "fabricar": "Fabricar"}[q.Tipo]
	nome := ITENS[q.Alvo].Nome
	if q.Tipo == "cacar" {
		nome = CRIATURAS[q.Alvo].Nome
	}
	return fmt.Sprintf("%s %d× %s", verbo, q.Quantidade, nome)
}

// NomeDoTamanho é o nome do tamanho de um contrato.
func NomeDoTamanho(c Contrato) string {
	return TAMANHOS[c.Tamanho]
}
