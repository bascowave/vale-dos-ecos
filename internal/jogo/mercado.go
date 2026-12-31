// Mercado entre personagens: anúncios de venda e encomendas se cruzam sozinhos, pelo preço de quem chegou primeiro.
// O item anunciado e o ouro da encomenda ficam retidos aqui até o negócio, o cancelamento ou o vencimento.
//
// Porte fiel de src/mercado.ts.
package jogo

import (
	"errors"
	"fmt"
	"math"
	"sync"
)

// Fechado é o que aconteceu ao anunciar ou encomendar: quanto já fechou na hora e o que ficou aberto.
type Fechado struct {
	ID     *int64 `json:"id"`
	Aberto int    `json:"aberto"`
	Feito  int    `json:"feito"`
	Ouro   int64  `json:"ouro"`
	Texto  string `json:"texto"`
}

// ResumoItem é o resumo do mercado de um item: melhor preço de cada lado agora e o que foi negociado em 7 dias.
type ResumoItem struct {
	Venda  *int64   `json:"venda"`
	Compra *int64   `json:"compra"`
	Ultimo *int64   `json:"ultimo"`
	Media  *float64 `json:"media"`
	Volume int64    `json:"volume"`
}

const LONGE = `Só dá para negociar estando na vila (passo {"acao":"ir","alvo":"vila"}).`

func inteiroOk(n, max int) bool { return n >= 1 && n <= max }

// Mercado guarda anúncios de venda e encomendas de todos os personagens.
type Mercado struct {
	mundo *Mundo
	banco *Banco

	resumoMu   sync.Mutex
	resumoGen  uint64
	guardadoEm int64
	guardado   map[string]ResumoItem
	vencerEm   int64
}

func (m *Mercado) invalidarResumo() {
	m.resumoMu.Lock()
	m.resumoGen++
	m.guardado = nil
	m.resumoMu.Unlock()
}

// NewMercado monta o mercado sobre um mundo e um banco.
func NewMercado(mundo *Mundo, banco *Banco) *Mercado {
	return &Mercado{mundo: mundo, banco: banco}
}

func (m *Mercado) abertoErr(p *Jogador, lado Lado, item string) (int64, error) {
	ofertas, err := m.banco.OfertasDe(p.D.ID)
	if err != nil {
		return 0, err
	}
	var s int64
	for _, o := range ofertas {
		if o.Lado == lado && o.Item == item {
			s += o.Quantidade
		}
	}
	return s, nil
}

// Aberto é quanto o personagem já tem aberto deste item, de um dos lados.
func (m *Mercado) Aberto(p *Jogador, lado Lado, item string) int64 {
	s, err := m.abertoErr(p, lado, item)
	if err != nil {
		return 0
	}
	return s
}

func (m *Mercado) podeComprarErr(p *Jogador, item string) (int, error) {
	aberto, err := m.abertoErr(p, LadoCompra, item)
	if err != nil {
		return 0, err
	}
	comprado4h, err := m.banco.CompradoDesde(p.D.ID, item, m.mundo.Agora-JANELA_COMPRA)
	if err != nil {
		return 0, err
	}
	v4h := int64(LimiteDeCompra(item)) - comprado4h - aberto
	compradoDia, err := m.banco.CompradoDesde(p.D.ID, item, InicioDoDia(m.mundo.Agora)-1)
	if err != nil {
		return 0, err
	}
	vDia := int64(LimiteDeCompraDiario(item)) - compradoDia - aberto
	v := v4h
	if vDia < v {
		v = vDia
	}
	if v < 0 {
		return 0, nil
	}
	return int(v), nil
}

// PodeComprar é quanto ainda pode comprar deste item agora: respeita tanto a janela de 4 h
// quanto o teto diário (desde 06:00 UTC), contando as encomendas abertas.
func (m *Mercado) PodeComprar(p *Jogador, item string) int {
	v, err := m.podeComprarErr(p, item)
	if err != nil {
		return 0
	}
	return v
}

func (m *Mercado) espacoNoCofreErr(p *Jogador) (int64, error) {
	s := int64(ESPACOS_COFRE - Contar(p.D.Cofre))
	ofertas, err := m.banco.OfertasDe(p.D.ID)
	if err != nil {
		return 0, err
	}
	for _, o := range ofertas {
		if o.Lado == LadoCompra {
			s -= o.Quantidade
		}
	}
	return s, nil
}

// EspacoNoCofre é quanto ainda cabe no cofre, descontadas as compras abertas.
func (m *Mercado) EspacoNoCofre(p *Jogador) int64 {
	s, err := m.espacoNoCofreErr(p)
	if err != nil {
		return 0
	}
	return s
}

func (m *Mercado) podeNegociar(p *Jogador) string {
	if m.mundo.Moradores[p.D.ID] {
		return ""
	}
	if soma := SomaDosNiveis(p.D.XP); soma < MERCADO_SOMA_MINIMA {
		return fmt.Sprintf("O mercado entre jogadores libera a partir de %d níveis somados (você está em %d). Até lá, negocie com a Iara.", MERCADO_SOMA_MINIMA, soma)
	}
	return ""
}

func (m *Mercado) conferir(p *Jogador, item string, quantidade, preco int) string {
	if p.RenasceEm != 0 {
		return "Você está caído."
	}
	if !m.mundo.Mapa.NaVila(p.X, p.Y) {
		return LONGE
	}
	if e := m.podeNegociar(p); e != "" {
		return e
	}
	if _, ok := ITENS[item]; !ok {
		return fmt.Sprintf("Item \"%s\" não existe.", item)
	}
	if !inteiroOk(quantidade, 2000) || !inteiroOk(preco, 1_000_000) {
		return "Quantidade e preço precisam ser inteiros positivos."
	}
	minP, maxP := FaixaDePreco(item)
	if preco < minP || preco > maxP {
		return fmt.Sprintf("O preço de %s precisa ficar entre %d e %d de ouro.", ITENS[item].Nome, minP, maxP)
	}
	return ""
}

func (m *Mercado) barrarCompra(p *Jogador, item string, n int) string {
	pode, err := m.podeComprarErr(p, item)
	if err != nil {
		return "Erro ao consultar o mercado no banco."
	}
	if int64(n) > int64(pode) {
		return fmt.Sprintf("O limite é de %d× %s a cada 4 horas (e %d por dia), contando as encomendas abertas; agora você pode comprar %d.", LimiteDeCompra(item), ITENS[item].Nome, LimiteDeCompraDiario(item), pode)
	}
	espaco, err := m.espacoNoCofreErr(p)
	if err != nil {
		return "Erro ao consultar o mercado no banco."
	}
	if int64(n) > espaco {
		return "Seu cofre está cheio."
	}
	return ""
}

func itemDesgastado(p *Jogador, item string) string {
	if g := p.D.Desgaste[item]; g > 0 {
		return fmt.Sprintf("%s está desgastado (%d%%). Conserte na forja antes de vender no mercado.", ITENS[item].Nome, int(math.Ceil(g)))
	}
	return ""
}

type erroLimiteAgente struct{ msg string }

func (e erroLimiteAgente) Error() string { return e.msg }

// Anunciar põe à venda. Vende na hora para as encomendas que pagam o preço pedido ou mais.
func (m *Mercado) Anunciar(p *Jogador, item string, quantidade, preco int) Resultado {
	return m.AnunciarComo(p, item, quantidade, preco, false)
}

// AnunciarComo é Anunciar respeitando os limites econômicos quando chamado por um agente.
func (m *Mercado) AnunciarComo(p *Jogador, item string, quantidade, preco int, porAgente bool) Resultado {
	if porAgente {
		if msg := m.mundo.AgentePodeUsarMercado(p); msg != "" {
			return Falha(msg)
		}
	}
	if e := m.conferir(p, item, quantidade, preco); e != "" {
		return Falha(e)
	}
	if e := itemDesgastado(p, item); e != "" {
		return Falha(e)
	}
	tem := m.posse(p, item)
	if tem < quantidade {
		return Falha(fmt.Sprintf("Você tem %d× %s, não %d.", tem, ITENS[item].Nome, quantidade))
	}
	return m.cruzar(p, LadoVenda, item, quantidade, preco, porAgente)
}

// Encomendar pede para comprar. Compra na hora o que estiver à venda por esse preço ou menos e retém o ouro do resto.
func (m *Mercado) Encomendar(p *Jogador, item string, quantidade, preco int) Resultado {
	return m.EncomendarComo(p, item, quantidade, preco, false)
}

// EncomendarComo é Encomendar respeitando os limites econômicos quando chamado por um agente.
func (m *Mercado) EncomendarComo(p *Jogador, item string, quantidade, preco int, porAgente bool) Resultado {
	if porAgente {
		if msg := m.mundo.AgentePodeUsarMercado(p); msg != "" {
			return Falha(msg)
		}
	}
	e := m.conferir(p, item, quantidade, preco)
	if e == "" {
		e = m.barrarCompra(p, item, quantidade)
	}
	if e != "" {
		return Falha(e)
	}
	if p.D.Ouro < int64(quantidade*preco) {
		return Falha(fmt.Sprintf("A encomenda retém %d de ouro e você tem %d.", quantidade*preco, p.D.Ouro))
	}
	return m.cruzar(p, LadoCompra, item, quantidade, preco, porAgente)
}

func (m *Mercado) cruzar(p *Jogador, lado Lado, item string, quantidade, preco int, porAgente bool) Resultado {
	outrosBruto, err := m.banco.Contrapartes(lado, item, int64(preco), p.D.ID, m.mundo.Agora)
	if err != nil {
		return Falha("Erro ao consultar o mercado no banco.")
	}
	outros := make([]Oferta, 0, len(outrosBruto))
	for _, o := range outrosBruto {
		if o.Vence > m.mundo.Agora {
			outros = append(outros, o)
		}
	}
	nome := ITENS[item].Nome
	var soma int64
	for _, o := range outros {
		soma += o.Quantidade
	}
	minhas, err := m.banco.OfertasDe(p.D.ID)
	if err != nil {
		return Falha("Erro ao consultar o mercado no banco.")
	}
	if soma < int64(quantidade) && len(minhas) >= MAX_ANUNCIOS {
		return Falha(fmt.Sprintf("Limite de %d anúncios e encomendas abertos por personagem.", MAX_ANUNCIOS))
	}
	f := Fechado{ID: nil, Aberto: quantidade, Feito: 0, Ouro: 0, Texto: ""}
	contas := make([]int64, 0, len(outros)+1)
	contas = append(contas, p.D.ID)
	for _, o := range outros {
		contas = append(contas, o.Dono)
	}
	err = m.atomico(contas, func() error {
		var gastoCompra int64
		for _, o := range outros {
			n := int64(f.Aberto)
			if o.Quantidade < n {
				n = o.Quantidade
			}
			if n == 0 {
				break
			}
			ouroNeg, err := m.negociar(p, o, int(n))
			if err != nil {
				return err
			}
			f.Ouro += ouroNeg
			if lado == LadoCompra {
				gastoCompra += ouroNeg
			}
			f.Feito += int(n)
			f.Aberto -= int(n)
		}
		if f.Aberto == 0 {
			if porAgente && lado == LadoCompra && gastoCompra > 0 {
				if msg := m.mundo.AgentePodeGastar(p, gastoCompra); msg != "" {
					return erroLimiteAgente{msg: msg}
				}
				m.mundo.RegistrarGastoAgente(p, gastoCompra)
				return m.banco.Salvar(p.D.ID, p.D)
			}
			return nil
		}
		if lado == LadoVenda {
			m.entregarDe(p, item, f.Aberto)
		} else {
			fica := int64(f.Aberto) * int64(preco)
			gastoTotal := gastoCompra + fica
			if porAgente && gastoTotal > 0 {
				if msg := m.mundo.AgentePodeGastar(p, gastoTotal); msg != "" {
					return erroLimiteAgente{msg: msg}
				}
				m.mundo.RegistrarGastoAgente(p, gastoTotal)
			}
			if err := m.mundo.Lancar(p.D.ID, Lancamento{Ouro: -fica, Retem: fica}); err != nil {
				return err
			}
		}
		id, err := m.banco.CriarOferta(lado, p.D.ID, item, int64(f.Aberto), int64(preco), m.mundo.Agora, m.mundo.Agora+PRAZO_ANUNCIO)
		if err != nil {
			return err
		}
		f.ID = &id
		return m.banco.Salvar(p.D.ID, p.D)
	})
	if err != nil {
		var errLim erroLimiteAgente
		if errors.As(err, &errLim) {
			return Falha(errLim.msg)
		}
		return Falha("Erro ao registrar a oferta no banco.")
	}
	m.invalidarResumo()
	partes := ""
	if f.Feito > 0 {
		if lado == LadoVenda {
			partes = fmt.Sprintf("Vendeu %d× %s na hora: +%d de ouro.", f.Feito, nome, f.Ouro)
		} else {
			partes = fmt.Sprintf("Comprou %d× %s na hora por %d de ouro; está no cofre.", f.Feito, nome, f.Ouro)
		}
	}
	if f.Aberto > 0 {
		if partes != "" {
			partes += " "
		}
		if lado == LadoVenda {
			partes += fmt.Sprintf("Anunciou %d× %s a %d cada.", f.Aberto, nome, preco)
		} else {
			partes += fmt.Sprintf("Encomendou %d× %s a %d cada; %d de ouro ficam retidos.", f.Aberto, nome, preco, f.Aberto*preco)
		}
	}
	f.Texto = partes
	return Resultado{Ok: true, Valor: f}
}

// Fechar fecha negócio direto com um anúncio (compra) ou com uma encomenda (vende).
// Exige fechar sempre pelo melhor preço ativo de outro dono no livro (evita pular ofertas para transferir ouro).
func (m *Mercado) Fechar(p *Jogador, id int64, quantidade int) Resultado {
	return m.FecharComo(p, id, quantidade, false)
}

// FecharComo é Fechar respeitando os limites econômicos quando chamado por um agente.
func (m *Mercado) FecharComo(p *Jogador, id int64, quantidade int, porAgente bool) Resultado {
	if porAgente {
		if msg := m.mundo.AgentePodeUsarMercado(p); msg != "" {
			return Falha(msg)
		}
	}
	if p.RenasceEm != 0 {
		return Falha("Você está caído.")
	}
	if !m.mundo.Mapa.NaVila(p.X, p.Y) {
		return Falha(LONGE)
	}
	if e := m.podeNegociar(p); e != "" {
		return Falha(e)
	}
	o, ok := m.banco.Oferta(id)
	if !ok || o.Vence <= m.mundo.Agora {
		return Falha("Essa oferta não existe mais.")
	}
	if !inteiroOk(quantidade, 2000) {
		return Falha("Quantidade inválida.")
	}
	if o.Dono == p.D.ID {
		return Falha("A oferta é sua; use cancelar.")
	}
	melhor, temMelhor, err := m.banco.MelhorPrecoOutro(o.Lado, o.Item, p.D.ID, m.mundo.Agora)
	if err != nil {
		return Falha("Erro ao consultar as ofertas do mercado.")
	}
	if temMelhor {
		if o.Lado == LadoVenda && melhor < o.Preco {
			return Falha(fmt.Sprintf("Há %s à venda mais barato (%d de ouro). Feche pelo menor preço disponível ou faça uma encomenda.", ITENS[o.Item].Nome, melhor))
		}
		if o.Lado == LadoCompra && melhor > o.Preco {
			return Falha(fmt.Sprintf("Há encomenda pagando mais por %s (%d de ouro). Feche pelo maior preço disponível ou anuncie a venda.", ITENS[o.Item].Nome, melhor))
		}
	}
	n := int64(quantidade)
	if o.Quantidade < n {
		n = o.Quantidade
	}
	nome := ITENS[o.Item].Nome
	if o.Lado == LadoCompra {
		if e := itemDesgastado(p, o.Item); e != "" {
			return Falha(e)
		}
		tem := m.posse(p, o.Item)
		if tem < int(n) {
			return Falha(fmt.Sprintf("Você tem %d× %s, não %d.", tem, nome, n))
		}
	} else {
		if e := m.barrarCompra(p, o.Item, int(n)); e != "" {
			return Falha(e)
		}
		if p.D.Ouro < n*o.Preco {
			return Falha(fmt.Sprintf("Custa %d de ouro e você tem %d.", n*o.Preco, p.D.Ouro))
		}
		if porAgente {
			if msg := m.mundo.AgentePodeGastar(p, n*o.Preco); msg != "" {
				return Falha(msg)
			}
		}
	}
	var ouro int64
	if err := m.atomico([]int64{p.D.ID, o.Dono}, func() error {
		if porAgente && o.Lado == LadoVenda {
			m.mundo.RegistrarGastoAgente(p, n*o.Preco)
		}
		var err error
		ouro, err = m.negociar(p, o, int(n))
		return err
	}); err != nil {
		return Falha("Erro ao concluir o negócio no banco.")
	}
	m.invalidarResumo()
	if o.Lado == LadoCompra {
		return Resultado{Ok: true, Valor: fmt.Sprintf("Vendeu %d× %s: +%d de ouro.", n, nome, ouro)}
	}
	return Resultado{Ok: true, Valor: fmt.Sprintf("Comprou %d× %s por %d de ouro; está no seu cofre.", n, nome, ouro)}
}

// Cancelar desfaz um anúncio ou encomenda do próprio personagem.
func (m *Mercado) Cancelar(p *Jogador, id int64) Resultado {
	return m.CancelarComo(p, id, false)
}

// CancelarComo é Cancelar respeitando os limites econômicos quando chamado por um agente.
func (m *Mercado) CancelarComo(p *Jogador, id int64, porAgente bool) Resultado {
	if porAgente {
		if msg := m.mundo.AgentePodeUsarMercado(p); msg != "" {
			return Falha(msg)
		}
	}
	if p.RenasceEm != 0 {
		return Falha("Você está caído.")
	}
	if !m.mundo.Mapa.NaVila(p.X, p.Y) {
		return Falha(LONGE)
	}
	o, ok := m.banco.Oferta(id)
	if !ok || o.Dono != p.D.ID {
		return Falha("Essa oferta não é sua ou não existe mais.")
	}
	if o.Lado == LadoVenda {
		qtd := int(o.Quantidade)
		livreCofre := maxInt(0, ESPACOS_COFRE-Contar(p.D.Cofre))
		livreMochila := maxInt(0, m.mundo.Espaco(p))
		if livreCofre+livreMochila < qtd {
			return Falha("Seu cofre e sua mochila não têm espaço suficiente para receber de volta os itens deste anúncio.")
		}
		noCofre := minInt(qtd, livreCofre)
		naMochila := qtd - noCofre
		if err := m.atomico([]int64{o.Dono}, func() error {
			if err := m.banco.BaixarOferta(o.ID, o.Quantidade); err != nil {
				return err
			}
			return m.mundo.Lancar(o.Dono, Lancamento{Item: o.Item, N: noCofre, NaMochila: naMochila, Devolucao: true})
		}); err != nil {
			return Falha("Erro ao cancelar a oferta no banco.")
		}
		m.invalidarResumo()
		if naMochila == 0 {
			return Resultado{Ok: true, Valor: "Anúncio cancelado; os itens voltaram para o cofre."}
		}
		if noCofre == 0 {
			return Resultado{Ok: true, Valor: "Anúncio cancelado; os itens voltaram para a mochila."}
		}
		return Resultado{Ok: true, Valor: fmt.Sprintf("Anúncio cancelado; %d voltaram para o cofre e %d para a mochila.", noCofre, naMochila)}
	}
	if err := m.atomico([]int64{o.Dono}, func() error {
		return m.devolver(o, "")
	}); err != nil {
		return Falha("Erro ao cancelar a oferta no banco.")
	}
	m.invalidarResumo()
	return Resultado{Ok: true, Valor: fmt.Sprintf("Encomenda cancelada; %d de ouro voltaram para você.", o.Quantidade*o.Preco)}
}

// Tick é chamado a cada tick; de tempos em tempos devolve o que venceu.
func (m *Mercado) Tick() {
	if m.mundo.Agora < m.vencerEm {
		return
	}
	m.vencerEm = m.mundo.Agora + 30_000
	vencidas, err := m.banco.Vencidas(m.mundo.Agora)
	if err != nil {
		return
	}
	for _, o := range vencidas {
		oQue := fmt.Sprintf("%d× %s", o.Quantidade, ITENS[o.Item].Nome)
		aviso := fmt.Sprintf("Seu anúncio de %s venceu; os itens voltaram para o cofre.", oQue)
		if o.Lado == LadoCompra {
			aviso = fmt.Sprintf("Sua encomenda de %s venceu; %d de ouro voltaram para você.", oQue, o.Quantidade*o.Preco)
		}
		_ = m.atomico([]int64{o.Dono}, func() error {
			return m.devolver(o, aviso)
		})
	}
	if len(vencidas) > 0 {
		m.invalidarResumo()
	}
	_ = m.banco.EsquecerNegocios(m.mundo.Agora - PRAZO_ANUNCIO)
}

// Resumo é, por item: melhor preço de cada lado agora e o que foi negociado em 7 dias.
// Só entram itens com movimento.
func (m *Mercado) Resumo() map[string]ResumoItem {
	agora := m.mundo.Agora
	return m.resumoCom(agora, func() ([]Preco, error) { return m.banco.MelhoresPrecos(agora) }, m.banco.Historico)
}

// ResumoSemTrava devolve o resumo cacheado de 60 s usando o pool somente leitura (fora de m.mu).
func (m *Mercado) ResumoSemTrava(agora int64) map[string]ResumoItem {
	return m.resumoCom(agora, func() ([]Preco, error) { return m.banco.MelhoresPrecosRapido(agora) }, m.banco.HistoricoRapido)
}

func (m *Mercado) resumoCom(
	agora int64,
	lerPrecos func() ([]Preco, error),
	lerHistorico func(desde int64) ([]ResumoNegocio, error),
) map[string]ResumoItem {
	m.resumoMu.Lock()
	if m.guardado != nil && agora-m.guardadoEm < 60_000 {
		g := m.guardado
		m.resumoMu.Unlock()
		return g
	}
	gen := m.resumoGen
	m.resumoMu.Unlock()
	r := map[string]ResumoItem{}
	put := func(k string, f func(x *ResumoItem)) {
		x, ok := r[k]
		if !ok {
			x = ResumoItem{Venda: nil, Compra: nil, Ultimo: nil, Media: nil, Volume: 0}
		}
		f(&x)
		r[k] = x
	}
	precos, _ := lerPrecos()
	for _, x := range precos {
		preco := x.Preco
		lado := x.Lado
		if lado == LadoVenda {
			put(x.Item, func(v *ResumoItem) { v.Venda = &preco })
		} else {
			put(x.Item, func(v *ResumoItem) { v.Compra = &preco })
		}
	}
	historico, _ := lerHistorico(agora - PRAZO_ANUNCIO)
	for _, x := range historico {
		ultimo := x.Ultimo
		media := float64(jsRound(x.Media*10)) / 10
		volume := x.Volume
		put(x.Item, func(v *ResumoItem) {
			v.Ultimo = &ultimo
			v.Media = &media
			v.Volume = volume
		})
	}
	m.resumoMu.Lock()
	if m.resumoGen == gen {
		m.guardado = r
		m.guardadoEm = agora
	}
	m.resumoMu.Unlock()
	return r
}

// --- por dentro ----------------------------------------------------------

type retratoMercado struct {
	p        *Jogador
	ouro     int64
	mochila  map[string]int
	cofre    map[string]int
	ausencia *Balanco
	historia *HistoriaDeVida
	balanco  *Balanco
}

func clonarMapaInt(m map[string]int) map[string]int {
	if m == nil {
		return nil
	}
	c := make(map[string]int, len(m))
	for k, v := range m {
		c[k] = v
	}
	return c
}

func clonarBalanco(b *Balanco) *Balanco {
	if b == nil {
		return nil
	}
	xp := make(map[Pericia]int, len(b.XP))
	for k, v := range b.XP {
		xp[k] = v
	}
	var av []string
	if b.Avisos != nil {
		av = append([]string(nil), b.Avisos...)
	}
	return &Balanco{
		Desde:  b.Desde,
		Itens:  clonarMapaInt(b.Itens),
		XP:     xp,
		Ouro:   b.Ouro,
		Abates: clonarMapaInt(b.Abates),
		Mortes: b.Mortes,
		Avisos: av,

		Comidos: clonarMapaInt(b.Comidos),
	}
}

func clonarHistoria(h *HistoriaDeVida) *HistoriaDeVida {
	if h == nil {
		return nil
	}
	return &HistoriaDeVida{
		Balanco:   *clonarBalanco(&h.Balanco),
		Contratos: h.Contratos,
		Missoes:   h.Missoes,
	}
}

// atomico delega à transação atômica do Mundo (desfaz memória, efeitos e avisos se o banco falhar).
func (m *Mercado) atomico(contas []int64, f func() error) error {
	return m.mundo.Atomico(contas, f)
}

func (m *Mercado) posse(p *Jogador, item string) int {
	return p.D.Mochila[item] + p.D.Cofre[item]
}

// entregarDe tira da mochila primeiro e do cofre depois.
func (m *Mercado) entregarDe(p *Jogador, item string, n int) {
	daMochila := p.D.Mochila[item]
	if daMochila > n {
		daMochila = n
	}
	if daMochila > 0 {
		m.mundo.TirarDe(p.D.Mochila, item, daMochila)
	}
	if n > daMochila {
		m.mundo.TirarDe(p.D.Cofre, item, n-daMochila)
	}
	MarcarEuSujo(p, EuInv|EuCofre)
}

func (m *Mercado) devolver(o Oferta, aviso string) error {
	if err := m.banco.BaixarOferta(o.ID, o.Quantidade); err != nil {
		return err
	}
	if o.Lado == LadoVenda {
		return m.mundo.Lancar(o.Dono, Lancamento{Item: o.Item, N: int(o.Quantidade), Devolucao: true, Aviso: aviso})
	}
	return m.mundo.Lancar(o.Dono, Lancamento{Ouro: o.Quantidade * o.Preco, Retem: -o.Quantidade * o.Preco, Aviso: aviso})
}

// negociar é um negócio de n unidades entre p e a oferta o. Devolve o ouro que p
// pagou ou recebeu. Só dentro de uma transação.
func (m *Mercado) negociar(p *Jogador, o Oferta, n int) (int64, error) {
	total := int64(n) * o.Preco
	recebe := total - int64(math.Ceil(float64(total)*TAXA_MERCADO))
	m.mundo.MedirOuro(nil, "taxa_mercado", recebe-total)
	oQue := fmt.Sprintf("%d× %s", n, ITENS[o.Item].Nome)
	vendi := o.Lado == LadoCompra
	if err := m.banco.BaixarOferta(o.ID, int64(n)); err != nil {
		return 0, err
	}
	comprador := p.D.ID
	if vendi {
		comprador = o.Dono
	}
	if err := m.banco.RegistrarNegocio(o.Item, int64(n), o.Preco, comprador, m.mundo.Agora); err != nil {
		return 0, err
	}
	if vendi {
		m.entregarDe(p, o.Item, n)
		m.mundo.naSessao(p, func(s *Sessao) { mais(&s.Vendidos, o.Item, n) })
		if err := m.mundo.Lancar(p.D.ID, Lancamento{Ouro: recebe}); err != nil {
			return 0, err
		}
		if err := m.mundo.Lancar(o.Dono, Lancamento{Item: o.Item, N: n, Retem: -total, Aviso: fmt.Sprintf("Encomenda atendida por %s: %s a %d cada, no seu cofre.", p.D.Nome, oQue, o.Preco)}); err != nil {
			return 0, err
		}
		return recebe, nil
	}
	if err := m.mundo.Lancar(p.D.ID, Lancamento{Ouro: -total, Item: o.Item, N: n}); err != nil {
		return 0, err
	}
	if err := m.mundo.Lancar(o.Dono, Lancamento{Ouro: recebe, Vendeu: o.Item, Vendidos: n, Aviso: fmt.Sprintf("%s comprou %s: +%d de ouro (taxa já descontada).", p.D.Nome, oQue, recebe)}); err != nil {
		return 0, err
	}
	return total, nil
}
