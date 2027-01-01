// Moradores: personagens do próprio servidor que mantêm o vale vivo e o mercado abastecido.
// Usam a mesma linguagem de planos e o mesmo mercado dos jogadores, só com o ouro que ganham.
// Porte de src/moradores.ts.
//
// Divergências conhecidas do TS:
//   - iteração de mapas Go é alfabética onde o TS usava ordem de inserção
//     (cofre/mochila em vender/doar, ingredientes de receitas em pedir);
//   - a ordem dos ids em pensar/conversar é ordenada por id (o TS usa ordem de inserção
//     dos Sets/Maps), o que torna a escolha por sorteio determinística.
package jogo

import (
	crand "crypto/rand"
	"encoding/hex"
	"math"
	"math/rand"
	"sort"
)

var nomesMoradores = []string{"Tobias", "Marina", "Zeca", "Jurema", "Anselmo", "Dalva", "Raimundo", "Lindalva", "Osvaldo", "Rosalina"}

var mulheres = map[string]bool{"Marina": true, "Jurema": true, "Dalva": true, "Lindalva": true, "Rosalina": true}

var oficiosMorador = []Pericia{PericiaCorte, PericiaMineracao, PericiaPesca, PericiaColeta}

const (
	coletoresMorador   = 4  // os primeiros só coletam; do quinto em diante, também fabricam
	loteMorador        = 10 // quantas peças um fabricante faz por vez
	parteDoOuroMorador = 0.4
	paciênciaMorador   = 3_600_000 // oferta parada por este tempo cede um pouco no preço
	estoqueMorador     = 500       // o que passa disso num item é doado à vila
	pertoFala          = 7         // casas até onde um comentário faz sentido
	silencioMorador    = 20_000    // entre um comentário e outro, de quem quer que seja
)

// receitaMorador é uma linha de RECEITAS com a chave (par[T] do conteúdo).
type receitaMorador = par[Receita]

// proximaFala é o próximo índice de fala e o instante a partir do qual pode falar.
// em é float como no TS (entre devolve fração de ms).
type proximaFala struct {
	n  int
	em float64
}

// Moradores mantém os personagens-bot do servidor.
type Moradores struct {
	mundo       *Mundo
	banco       *Banco
	ids         map[int64]bool // a mesma referência de mundo.Moradores
	aposentados map[int64]bool // já foram moradores: continuam fora dos rankings, mas não andam mais pelo vale
	oficinas    map[int64][]Estacao
	sorte       func() float64
	proxima     map[int64]proximaFala
	calados     int64
}

// NewMoradores cria (ou recupera) as contas dos moradores e os registra no mundo.
// sorte é opcional; sem ela usa math/rand, como o Math.random do TS.
func NewMoradores(mundo *Mundo, banco *Banco, quantos int, sorte ...func() float64) *Moradores {
	s := rand.Float64
	if len(sorte) > 0 && sorte[0] != nil {
		s = sorte[0]
	}
	m := &Moradores{
		mundo:       mundo,
		banco:       banco,
		ids:         mundo.Moradores,
		aposentados: map[int64]bool{},
		oficinas:    map[int64][]Estacao{},
		sorte:       s,
		proxima:     map[int64]proximaFala{},
	}
	var conhecidos map[string]int64
	if !banco.Ler("moradores", &conhecidos) || conhecidos == nil {
		conhecidos = map[string]int64{}
	}
	if quantos < 0 {
		quantos = 0
	}
	if quantos > len(nomesMoradores) {
		quantos = len(nomesMoradores)
	}
	for n := 0; n < quantos; n++ {
		nome := nomesMoradores[n]
		id, existe := conhecidos[nome]
		if !existe {
			segredo, ok := segredoMorador()
			if !ok {
				continue
			}
			novo, criado, err := banco.CriarConta(nome, segredo)
			if err != nil || !criado {
				continue // se um jogador já usa o nome, o morador simplesmente não aparece
			}
			id = novo
			conhecidos[nome] = id
		}
		m.ids[id] = true
		if n >= coletoresMorador {
			if n%2 != 0 {
				m.oficinas[id] = []Estacao{EstacaoFogueira, EstacaoBancada}
			} else {
				m.oficinas[id] = []Estacao{EstacaoForja}
			}
		}
	}
	_ = banco.Gravar("moradores", conhecidos)
	ativos := map[string]bool{}
	for _, n := range nomesMoradores[:quantos] {
		ativos[n] = true
	}
	for nome, id := range conhecidos {
		m.ids[id] = true
		if !ativos[nome] {
			m.aposentados[id] = true
			mundo.Retirar(id)
		}
	}
	return m
}

// segredoMorador é o randomBytes(24).toString('hex') do TS: a senha da conta do morador.
func segredoMorador() (string, bool) {
	b := make([]byte, 24)
	if _, err := crand.Read(b); err != nil {
		return "", false
	}
	return hex.EncodeToString(b), true
}

// Pensar chama de tempos em tempos: quem está sem plano escolhe o próximo afazer.
func (m *Moradores) Pensar() {
	m.conversar()
	ids := make([]int64, 0, len(m.ids))
	for id := range m.ids {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		if m.aposentados[id] {
			continue
		}
		p := m.mundo.Entrar(id)
		if p == nil {
			continue
		}
		corpo := 0
		if mulheres[p.D.Nome] {
			corpo = 1
		}
		visual := AparenciaDe(uint32(id), corpo)
		if !aparenciaIgual(p.D.Aparencia, visual) {
			m.mundo.Personalizar(p, Personalizacao{Aparencia: &visual})
		}
		if p.D.Plano != nil || p.RenasceEm != 0 {
			continue
		}
		if m.mundo.Mapa.NaVila(p.X, p.Y) {
			m.doar(p)
			m.ceder(p)
			m.vender(p)
		}
		passos := m.fabricar(p)
		if passos == nil {
			passos = m.escolher(p)
		}
		m.mundo.IniciarPlano(p, Plano{Passos: passos, Repetir: 1}, "humano")
	}
}

// aparenciaIgual é o String(a) !== String(b) do TS para listas de inteiros.
func aparenciaIgual(a, b Aparencia) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// conversar: quem tem gente por perto comenta alguma coisa. Um de cada vez,
// e cada um passa por todas as falas antes de repetir.
func (m *Moradores) conversar() {
	mundo := m.mundo
	t := mundo.Agora
	if t < m.calados {
		return
	}
	gente := []*Jogador{}
	idsGente := make([]int64, 0, len(mundo.Jogadores))
	for id := range mundo.Jogadores {
		idsGente = append(idsGente, id)
	}
	sort.Slice(idsGente, func(i, j int) bool { return idsGente[i] < idsGente[j] })
	for _, id := range idsGente {
		q := mundo.Jogadores[id]
		if q.Conexoes > 0 && !m.ids[q.D.ID] {
			gente = append(gente, q)
		}
	}
	pertoDe := func(p *Jogador) bool {
		for _, q := range gente {
			if maxInt(absInt(q.X-p.X), absInt(q.Y-p.Y)) <= pertoFala {
				return true
			}
		}
		return false
	}
	idsMoradores := make([]int64, 0, len(m.ids))
	for id := range m.ids {
		idsMoradores = append(idsMoradores, id)
	}
	sort.Slice(idsMoradores, func(i, j int) bool { return idsMoradores[i] < idsMoradores[j] })
	prontos := []*Jogador{}
	for _, id := range idsMoradores {
		p := mundo.Jogadores[id]
		if p == nil {
			continue
		}
		if len(FalasMoradores[p.D.Nome]) == 0 || p.RenasceEm != 0 {
			continue
		}
		if float64(t) < m.proxima[p.D.ID].em {
			continue
		}
		if t-p.CombateEm <= 5000 {
			continue
		}
		if !pertoDe(p) {
			continue
		}
		prontos = append(prontos, p)
	}
	if len(prontos) == 0 {
		return
	}
	p := prontos[int(m.sorte()*float64(len(prontos)))]
	falas := FalasMoradores[p.D.Nome]
	n := 0
	if pf, ok := m.proxima[p.D.ID]; ok {
		n = pf.n
	} else {
		n = int(m.sorte() * float64(len(falas)))
	}
	mundo.Comentar(p, falas[n%len(falas)])
	m.proxima[p.D.ID] = proximaFala{n: n + 1, em: float64(t) + m.entre(60_000, 120_000)}
	m.calados = t + silencioMorador
}

// entre é o a + sorte() * (b - a) do TS.
func (m *Moradores) entre(a, b float64) float64 {
	return a + m.sorte()*(b-a)
}

// tem é o total do item na mochila mais o cofre.
func (m *Moradores) tem(p *Jogador, item string) int {
	return p.D.Mochila[item] + p.D.Cofre[item]
}

// fim é o rabo de todo plano de morador: entrega o que der, conserta, guarda e descansa.
func (m *Moradores) fim(quadro string) []Passo {
	entregar := Passo{Acao: "entregar_contratos"}
	if quadro != "" {
		entregar.Alvo = ptrStr(quadro)
	}
	return []Passo{
		entregar,
		{Acao: "consertar"},
		{Acao: "depositar"},
		{Acao: "esperar", Segundos: ptrInt(jsRound(m.entre(5, 25)))},
	}
}

// escolher decide a próxima rotina de quem não fabrica.
func (m *Moradores) escolher(p *Jogador) []Passo {
	mundo := m.mundo
	fim := m.fim("")
	if custo := mundo.PrecoAlforje(p); custo != nil && float64(p.D.Ouro) > float64(*custo)*1.5 {
		return append([]Passo{{Acao: "ampliar_mochila"}}, fim...)
	}
	// Quem fabrica não colhe o próprio material: depende dos coletores e dos jogadores.
	oficio := PericiaColeta
	if estacoes, ok := m.oficinas[p.D.ID]; ok {
		if contemEstacao(estacoes, EstacaoForja) {
			oficio = PericiaCorte
		} else {
			oficio = PericiaColeta
		}
	} else {
		oficio = oficiosMorador[int(p.D.ID)%len(oficiosMorador)]
	}
	if m.sorte() < 0.25 {
		nv := mundo.Nivel(p, PericiaCombate)
		alvo := "lobo"
		if nv < 4 {
			alvo = "rato"
		} else if nv < 9 {
			alvo = "gosma"
		}
		passos := m.lanche(p)
		passos = append(passos, Passo{Acao: "cacar", Alvo: ptrStr(alvo), Quantidade: ptrInt(6)})
		return append(passos, fim...)
	}
	// Um pedido qualquer, da vila ou dos vilarejos: é o que põe gente nas estradas.
	servico := mundo.Contratos
	var contrato *Contrato
	for i := range p.D.Contratos {
		if servico.Pronto(p, p.D.Contratos[i]) {
			contrato = &p.D.Contratos[i]
			break
		}
	}
	if contrato != nil {
		quadro := ""
		if contrato.Quadro != "vila" {
			quadro = contrato.Quadro
		}
		return m.fim(quadro)
	}
	pedidos := []*Contrato{}
	for i := range p.D.Contratos {
		c := &p.D.Contratos[i]
		if c.Tipo != "entregar" {
			continue
		}
		for _, rid := range ordemRecursos {
			if RECURSOS[rid].Item == c.Alvo {
				pedidos = append(pedidos, c)
				break
			}
		}
	}
	aceitos := []*Contrato{}
	menores := []*Contrato{}
	for _, c := range pedidos {
		if c.Aceito {
			aceitos = append(aceitos, c)
		}
		if c.Tamanho == 0 {
			menores = append(menores, c)
		}
	}
	if len(aceitos) > 0 {
		contrato = aceitos[0]
	} else {
		// O TS sorteia mesmo com a lista vazia (o ?? avalia o sorteio sempre que
		// não há aceito): consumir o sorteio aqui mantém a sequência do TS.
		sorteio := m.sorte()
		if len(menores) > 0 {
			contrato = menores[int(sorteio*float64(len(menores)))]
		}
	}
	if contrato != nil && !contrato.Aceito {
		servico.Aceitar(p, contrato.ID)
	}
	var doContrato string
	if contrato != nil {
		for _, rid := range ordemRecursos {
			if RECURSOS[rid].Item == contrato.Alvo {
				doContrato = rid
				break
			}
		}
	}
	possiveis := []string{}
	for _, rid := range ordemRecursos {
		r := RECURSOS[rid]
		if r.Pericia == oficio && r.Nivel <= mundo.Nivel(p, oficio) {
			possiveis = append(possiveis, rid)
		}
	}
	alvo := ""
	if doContrato != "" && m.sorte() < 0.5 {
		alvo = doContrato
	} else if len(possiveis) > 0 {
		alvo = possiveis[len(possiveis)-1]
	}
	coletar := Passo{Acao: "coletar", Quantidade: ptrInt(jsRound(m.entre(12, 27)))}
	if alvo != "" {
		coletar.Alvo = ptrStr(alvo)
	}
	return append([]Passo{coletar}, fim...)
}

func contemEstacao(estacoes []Estacao, e Estacao) bool {
	for _, x := range estacoes {
		if x == e {
			return true
		}
	}
	return false
}

// lanche arranja comida para a caça: peixe assado encomendado, ou pão da mercadora.
func (m *Moradores) lanche(p *Jogador) []Passo {
	if m.tem(p, "lambari_assado") < 4 && !m.fabrica(p, "lambari_assado") {
		m.pedir(p, "lambari_assado", 8)
	}
	n := minInt(3, m.mundo.Espaco(p)) // pedir mais do que cabe pararia a rotina
	if n < 1 {
		return []Passo{}
	}
	if p.D.Cofre["lambari_assado"] >= 3 {
		return []Passo{{Acao: "retirar", Item: ptrStr("lambari_assado"), Quantidade: ptrInt(n)}}
	}
	if p.D.Ouro > 30 {
		return []Passo{{Acao: "comprar", Item: ptrStr("pao"), Quantidade: ptrInt(n)}}
	}
	return []Passo{}
}

// receitas são as receitas que as estações do morador e o ofício dele permitem.
func (m *Moradores) receitas(p *Jogador) []receitaMorador {
	estacoes := m.oficinas[p.D.ID]
	nv := m.mundo.Nivel(p, PericiaOficio)
	out := []receitaMorador{}
	for _, k := range ordemReceitas {
		r := RECEITAS[k]
		if contemEstacao(estacoes, r.Estacao) && r.Nivel <= nv {
			out = append(out, receitaMorador{Chave: k, Valor: r})
		}
	}
	return out
}

// fabricar monta o plano de produção; nil quando não há o que fazer agora.
func (m *Moradores) fabricar(p *Jogador) []Passo {
	minhas := m.receitas(p)
	// das mais difíceis para as mais simples
	for i, j := 0, len(minhas)-1; i < j; i, j = i+1, j-1 {
		minhas[i], minhas[j] = minhas[j], minhas[i]
	}
	if len(minhas) == 0 {
		return nil
	}
	vendaAberta := m.vendasAbertas(p)
	fim := m.fim("")
	for _, rec := range minhas {
		k, r := rec.Chave, rec.Valor
		peca := ITENS[k].Slot != ""
		da := int(^uint(0) >> 1) // MAX_INT
		for _, ig := range chavesOrdenadasInt(r.Ingredientes) {
			n := r.Ingredientes[ig]
			da = minInt(da, m.tem(p, ig)/n)
		}
		limite := int64(3 * loteMorador)
		if peca {
			limite = 1
		}
		if int64(m.tem(p, k))+vendaAberta[k] >= limite {
			continue // já tem o bastante para vender
		}
		minDa := loteMorador / 2
		if peca {
			minDa = 1
		}
		if da < minDa || float64(r.Ouro) > float64(p.D.Ouro)*parteDoOuroMorador {
			continue
		}
		quantidade := da
		if peca {
			quantidade = 1
		} else if da > loteMorador {
			quantidade = loteMorador
		}
		return append([]Passo{{Acao: "fabricar", Item: ptrStr(k), Quantidade: ptrInt(quantidade)}}, fim...)
	}
	// Encalhou: um lote vai para a mercadora, e só com o preço cheio.
	for _, rec := range minhas {
		k := rec.Chave
		if ITENS[k].Slot != "" {
			continue
		}
		if m.tem(p, k) >= loteMorador &&
			int64(m.tem(p, k))+vendaAberta[k] >= int64(3*loteMorador) &&
			float64(m.mundo.PrecoDeVenda(k)) >= float64(ITENS[k].Preco)*0.95 {
			passos := []Passo{{Acao: "vender", Item: ptrStr(k)}}
			if n := minInt(loteMorador, p.D.Cofre[k]); n > 0 { // o resto do lote já está na mochila
				passos = append([]Passo{{Acao: "retirar", Item: ptrStr(k), Quantidade: ptrInt(n)}}, passos...)
			}
			return append(passos, fim...)
		}
	}
	if m.mundo.Mapa.NaVila(p.X, p.Y) {
		rec := minhas[int(m.sorte()*float64(len(minhas)))]
		k, r := rec.Chave, rec.Valor
		lotes := loteMorador
		if ITENS[k].Slot != "" {
			lotes = 1
		}
		for _, ig := range chavesOrdenadasInt(r.Ingredientes) {
			n := r.Ingredientes[ig]
			if falta := n*lotes - m.tem(p, ig); falta > 0 {
				m.pedir(p, ig, falta)
			}
		}
	}
	return nil
}

// chavesOrdenadasInt ordena as chaves de um mapa de inteiros (determinístico; ver nota do arquivo).
func chavesOrdenadasInt[V int | int64](m map[string]V) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// pedir encomenda um item, se ainda não encomendou, arriscando só parte do ouro.
func (m *Moradores) pedir(p *Jogador, item string, n int) {
	mercado := m.mundo.Mercado
	if !m.mundo.Mapa.NaVila(p.X, p.Y) || mercado.Aberto(p, LadoCompra, item) != 0 || Contar(p.D.Cofre) > 1500 {
		return
	}
	preco := maxInt(2, jsRound(float64(ITENS[item].Preco)*m.entre(1.15, 1.5)))
	q := int64(n)
	if cabe := int64(math.Floor(float64(p.D.Ouro) * parteDoOuroMorador / float64(preco))); cabe < q {
		q = cabe
	}
	if q > 0 {
		mercado.Encomendar(p, item, int(q), int(preco))
	}
}

// doar manda ao cofre da vila o que passou do estoque.
func (m *Moradores) doar(p *Jogador) {
	for k, v := range p.D.Cofre {
		if v > estoqueMorador {
			m.mundo.TirarDe(p.D.Cofre, k, v-estoqueMorador)
			MarcarEuSujo(p, EuCofre)
		}
	}
}

// ceder: oferta parada há muito tempo muda de preço, até um limite.
func (m *Moradores) ceder(p *Jogador) {
	mercado := m.mundo.Mercado
	cheio := func(item string) int64 { return int64(ITENS[item].Preco) }
	ofertas, err := m.banco.OfertasDe(p.D.ID)
	if err != nil {
		return
	}
	for _, o := range ofertas {
		if m.mundo.Agora-o.Em < paciênciaMorador {
			continue
		}
		var preco int64
		if o.Lado == LadoVenda {
			preco = max64i(int64(math.Ceil(float64(cheio(o.Item))*1.1)), min64(o.Preco-1, int64(math.Floor(float64(o.Preco)*0.93))))
		} else {
			preco = min64(int64(math.Floor(float64(cheio(o.Item))*1.6)), max64i(o.Preco+1, int64(math.Ceil(float64(o.Preco)*1.07))))
		}
		if (o.Lado == LadoVenda && preco >= o.Preco) || (o.Lado != LadoVenda && preco <= o.Preco) {
			continue // já chegou ao limite
		}
		if mercado.Cancelar(p, o.ID).Ok {
			if o.Lado == LadoVenda {
				mercado.Anunciar(p, o.Item, int(o.Quantidade), int(preco))
			} else {
				q := min64(o.Quantidade, max64i(1, int64(math.Floor(float64(p.D.Ouro)/float64(preco)))))
				mercado.Encomendar(p, o.Item, int(q), int(preco))
			}
		}
	}
}

// oferecido é quanto dos itens já está à venda por outros.
func (m *Moradores) oferecido(item string) int64 {
	ofertas, err := m.banco.Ofertas(item, 0, m.mundo.Agora)
	if err != nil {
		return 0
	}
	var s int64
	for _, o := range ofertas {
		if o.Lado == LadoVenda {
			s += o.Quantidade
		}
	}
	return s
}

// vendasAbertas soma as quantidades anunciadas à venda por item em uma única consulta ao banco.
func (m *Moradores) vendasAbertas(p *Jogador) map[string]int64 {
	abertas := map[string]int64{}
	ofertas, err := m.banco.OfertasDe(p.D.ID)
	if err != nil {
		return abertas
	}
	for _, o := range ofertas {
		if o.Lado == LadoVenda {
			abertas[o.Item] += o.Quantidade
		}
	}
	return abertas
}

// vender anuncia o que fabricou e as sobras da coleta, um item por vez.
func (m *Moradores) vender(p *Jogador) {
	vendaAberta := map[string]int64{}
	if ofertas, err := m.banco.OfertasDe(p.D.ID); err == nil {
		vendas := 0
		for _, o := range ofertas {
			if o.Lado == LadoVenda {
				vendas++
				vendaAberta[o.Item] += o.Quantidade
			}
		}
		if vendas >= 3 {
			return
		}
	}
	uso := map[string]bool{}
	for _, rec := range m.receitas(p) {
		for ig := range rec.Valor.Ingredientes {
			uso[ig] = true
		}
	}
	k := ""
	for _, item := range chavesOrdenadas(p.D.Cofre) {
		i, ok := ITENS[item]
		if !ok {
			continue
		}
		_, temReceita := RECEITAS[item]
		fab := m.fabrica(p, item)
		limite := 40
		if fab {
			limite = 5
		}
		if uso[item] && !fab {
			continue
		}
		if vendaAberta[item] != 0 {
			continue
		}
		// slot: exige que o item tenha receita em algum lugar; o resto: quantidade mínima
		if i.Slot != "" {
			if !temReceita {
				continue
			}
		} else if p.D.Cofre[item] < limite {
			continue
		}
		if m.oferecido(item) < 40 {
			k = item
			break
		}
	}
	if k == "" {
		for _, item := range chavesOrdenadas(p.D.Mochila) {
			if m.fabrica(p, item) && vendaAberta[item] == 0 {
				k = item
				break
			}
		}
	}
	if k == "" {
		return
	}
	feito := m.fabrica(p, k)
	var preco int
	if feito {
		preco = maxInt(2, jsRound(float64(ITENS[k].Preco)*m.entre(1.35, 1.65)))
	} else {
		preco = maxInt(2, jsRound(float64(ITENS[k].Preco)*m.entre(1.1, 1.7)))
	}
	quantidade := int64(m.tem(p, k))
	limite := int64(20)
	if ITENS[k].Slot != "" {
		limite = 1
	} else if feito {
		limite = loteMorador
	}
	if limite < quantidade {
		quantidade = limite
	}
	m.mundo.Mercado.Anunciar(p, k, int(quantidade), int(preco))
}

// fabrica diz se o item sai de alguma das receitas do morador.
func (m *Moradores) fabrica(p *Jogador, item string) bool {
	for _, rec := range m.receitas(p) {
		if rec.Chave == item {
			return true
		}
	}
	return false
}
