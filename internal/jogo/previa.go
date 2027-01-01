// Prévia: o que um plano exige, quanto demora e o que deve render, antes de começar. É a mesma conferência de
// IniciarPlano; aqui ela só não começa nada. E a pausa segura: levar o personagem a um lugar seguro e aí parar.
package jogo

import (
	"fmt"
	"sort"
	"strings"
)

// AvisoPrevia é um achado da conferência ligado ao passo.
type AvisoPrevia struct {
	Passo int       `json:"passo"` // a partir de 1; 0 se vale para o plano todo
	Tipo  TipoAviso `json:"tipo"`
	Texto string    `json:"texto"`
}

// PassoPrevia é um passo já preparado, em texto, com o tempo previsto.
type PassoPrevia struct {
	Texto    string `json:"texto"`
	Segundos *int   `json:"segundos"`
	Tempo    string `json:"tempo"`
}

// PreviaPlano é o que a pessoa confere antes de confirmar.
type PreviaPlano struct {
	Pode       bool          `json:"pode"`
	Avisos     []AvisoPrevia `json:"avisos"`
	Passos     []PassoPrevia `json:"passos"`
	Volta      string        `json:"volta"`
	Total      string        `json:"total"`
	Ganho      Ganho         `json:"ganho"`
	Escopo     string        `json:"escopo"` // "plano" | "volta"
	Premissas  []string      `json:"premissas"`
	Plano      *Plano        `json:"plano"`      // com nomes resolvidos, pronto para começar
	Substitui  string        `json:"substitui"`  // o plano que sairia de cena, ou ""
	Interrompe string        `json:"interrompe"` // o que ele estava fazendo: "rodando" | "pausado" | ""
}

// PreverPlano confere e estima um plano. Não muda nada no personagem.
func (m *Mundo) PreverPlano(p *Jogador, bruto Plano) PreviaPlano {
	abertas, _ := m.Banco.OfertasDe(p.D.ID)
	return m.PreverPlanoComOfertas(p, bruto, abertas)
}

// PreverPlanoComOfertas faz o mesmo que PreverPlano usando ofertas já lidas fora de m.mu.
func (m *Mundo) PreverPlanoComOfertas(p *Jogador, bruto Plano, abertas []Oferta) PreviaPlano {
	plano, erros, avisos, conf := m.conferirPlanoComOfertasCom(p, bruto, p.D.Instintos, abertas, true)
	v := PreviaPlano{Pode: len(erros) == 0, Avisos: []AvisoPrevia{}, Passos: []PassoPrevia{}, Ganho: novoGanho(), Premissas: []string{}}
	doPasso := map[string]AvisoPrevia{}
	for _, c := range conf {
		doPasso[c.Texto] = AvisoPrevia{Passo: c.Passo, Tipo: c.Tipo, Texto: c.Texto}
	}
	juntar := func(l []string, tipo TipoAviso) {
		for _, t := range l {
			a, ok := doPasso[t]
			if !ok {
				a = AvisoPrevia{Tipo: tipo, Texto: t}
			}
			v.Avisos = append(v.Avisos, a)
		}
	}
	juntar(erros, AvisoImpossivel)
	juntar(avisos, AvisoCondicional)
	if e := p.D.Plano; e != nil {
		v.Substitui, v.Interrompe = "sem nome", e.Situacao
		if e.Plano.Nome != nil && *e.Plano.Nome != "" {
			v.Substitui = *e.Plano.Nome
		}
	}
	if len(erros) > 0 && len(conf) == 0 {
		return v // nem chegou a ser um plano válido: não há passo a estimar
	}
	e := &EstadoPlano{Plano: plano, Situacao: "rodando"}
	rel := novoRelogio(m, p)
	voltas := maxInt(1, plano.Repetir)
	uma := func() Previsao {
		l := make([]Previsao, len(plano.Passos))
		for i := range plano.Passos {
			l[i] = prevDoPasso(m, p, e, i, rel)
			if len(v.Passos) == i {
				v.Passos = append(v.Passos, PassoPrevia{Texto: DescreverPasso(plano.Passos[i]), Segundos: l[i].Segundos, Tempo: dizerTempoDoPasso(l[i])})
			}
		}
		return somarPrevisoes(l)
	}
	volta := uma()
	total := volta
	switch {
	case plano.Repetir == 0:
		total = prevNada("rotina sem fim: roda até alguém parar")
	case voltas > 1:
		if c := uma(); c.Segundos == nil {
			total = c
		} else {
			n := *c.Segundos * (voltas - 1)
			c.Segundos = &n
			total = somarPrevisoes([]Previsao{volta, c})
		}
	}
	v.Volta, v.Total = dizerTempoDoPasso(volta), dizerTempoDoPasso(total)
	for _, s := range plano.Passos {
		if acoesQueRendem[s.Acao] && s.Quantidade != nil {
			acumularRenda(&v.Ganho, s, *s.Quantidade*voltas)
			if s.Acao == "fabricar" { // o que vira peça não sobra: saldo negativo sai do que a pessoa já tem
				for k, n := range RECEITAS[itemTextoID(s)].Ingredientes {
					v.Ganho.Itens[k] -= float64(n * *s.Quantidade * voltas)
				}
			}
		}
	}
	v.Ganho = arredondarGanho(v.Ganho)
	v.Escopo = "plano"
	if plano.Repetir == 0 {
		v.Escopo = "volta"
	}
	// A última premissa fala do ganho real, que ainda não existe.
	v.Premissas = append(v.Premissas, Premissas[:len(Premissas)-1]...)
	if m.folego(p) != nil {
		v.Premissas = append(v.Premissas, premissaFolego)
	}
	// Plano que se repete e gasta material que não repõe: quantas voltas o estoque atual sustenta.
	if len(erros) == 0 && plano.Repetir != 1 {
		if n := m.voltasDeMaterial(p, plano); n >= 0 && (plano.Repetir == 0 || n < plano.Repetir) {
			texto := "O material não dá nem para uma volta. O plano para antes disso."
			if n == 1 {
				texto = "O material dá para 1 volta. Depois disso, o plano para."
			} else if n > 1 {
				texto = fmt.Sprintf("O material dá para %d voltas. Depois disso, o plano para.", n)
			}
			v.Avisos = append(v.Avisos, AvisoPrevia{Tipo: AvisoCondicional, Texto: texto})
		}
	}
	v.Plano = &plano
	return v
}

// dizerTempoDoPasso cala quando a tabela não tem o que dizer: um passo, ou um plano, que é só viagem não leva "0 s".
func dizerTempoDoPasso(x Previsao) string {
	if x.Segundos != nil && *x.Segundos == 0 {
		return "só a viagem"
	}
	return DizerPrevisao(x)
}

// PausarEmSeguranca faz o plano ir a um lugar seguro e só então pausar. Já em segurança, pausa na hora.
func (m *Mundo) PausarEmSeguranca(p *Jogador) Resultado {
	e := p.D.Plano
	if e == nil || e.Situacao != "rodando" {
		return Falha("Não há plano rodando para pausar.")
	}
	if p.SalaID != SalaMundo {
		return Falha("Dentro da masmorra não há lugar seguro. Assuma o controle ou saia da sala.")
	}
	if m.Mapa.Seguro(p.X, p.Y) {
		m.pausarAqui(p)
		return Resultado{Ok: true}
	}
	if e.Pausar {
		return Resultado{Ok: true}
	}
	e.Pausar = true
	p.Foco, p.Rota, p.Guardando = nil, nil, false
	m.largar(p)
	m.Evento(p, "plano", "O plano vai pausar assim que você chegar a um lugar seguro.")
	MarcarEuSujo(p, EuPlano|EuAlvo)
	return Resultado{Ok: true}
}

// voltasDeMaterial diz quantas voltas completas o estoque atual (mochila + cofre) sustenta antes de faltar algum
// material que o plano consome e não repõe de forma garantida. Devolve -1 quando o plano repõe tudo o que gasta ou
// quando todo material em falta pode vir de caça ou de outra fonte incerta (o aviso do passo já cuida disso).
func (m *Mundo) voltasDeMaterial(p *Jogador, plano Plano) int {
	consome, repoe := map[string]int{}, map[string]int{}
	for _, s := range plano.Passos {
		q := 1
		if s.Quantidade != nil {
			q = *s.Quantidade
		}
		switch s.Acao {
		case "fabricar":
			k := itemTextoID(s)
			r, ok := RECEITAS[k]
			if !ok {
				continue
			}
			for ing, n := range r.Ingredientes {
				consome[ing] += n * q
			}
			repoe[k] += q
		case "comer":
			if k := itemTextoID(s); k != "" {
				consome[k] += q
			}
		case "coletar":
			if r, ok := RECURSOS[alvoTexto(s)]; ok && r.Item != "" {
				repoe[r.Item] += q
			}
		case "comprar":
			if k := itemTextoID(s); k != "" {
				repoe[k] += q
			}
		}
	}
	limite := -1
	var partida Partida
	temPartida := false
	for k, gasta := range consome {
		falta := gasta - repoe[k]
		if falta <= 0 {
			continue
		}
		if !temPartida {
			partida = m.partidaDaPrevia(p)
			temPartida = true
		}
		if materialPodeVirDeFora(p, partida, plano, k) {
			continue
		}
		da := (p.D.Mochila[k] + p.D.Cofre[k]) / falta
		if limite < 0 || da < limite {
			limite = da
		}
	}
	return limite
}

// materialPodeVirDeFora diz se o material pode ser obtido na volta por uma fonte não garantida que ConferirSequencia
// também considera possível: saque de criatura em viagem ou lugar de perigo, desafio, encomenda, item no chão ou
// prêmio de missão entregue pelo plano.
func materialPodeVirDeFora(p *Jogador, partida Partida, plano Plano, k string) bool {
	if partida.Encomendas[k] {
		return true
	}
	perigo := partida.EmPerigo
	for _, s := range plano.Passos {
		switch s.Acao {
		case "desafio":
			return true // desafio pode render qualquer item
		case "encomendar":
			if itemTextoID(s) == k {
				return true
			}
		case "pegar":
			if partida.Chao[k] > 0 {
				return true
			}
		case "entregar_contratos", "entregar_parcial":
			if m := p.D.Quadros[quadroDaEntrega(p, s)]; m != nil {
				if mi, ok := MissaoAtual(quadroDaEntrega(p, s), m); ok && mi.Itens[k] > 0 {
					return true
				}
			}
		}
		if passosViagem[s.Acao] {
			perigo = true
		}
	}
	return perigo && itensDeCriatura[k]
}

// quadroDaEntrega é o quadro que o passo de entrega movimenta.
func quadroDaEntrega(p *Jogador, s Passo) string {
	if s.Acao == "entregar_contratos" {
		return quadroDoPasso(s)
	}
	id := contratoDoPasso(s)
	for _, c := range p.D.Contratos {
		if c.ID == id {
			return c.Quadro
		}
	}
	return ""
}

// partidaDaPrevia monta o retrato do personagem para reaproveitar ConferirSequencia na prévia, com ouro zero (o que
// a própria compra vai pagar é medido à parte).
func (m *Mundo) partidaDaPrevia(p *Jogador) Partida {
	abertas, _ := m.Banco.OfertasDe(p.D.ID)
	encomendas := map[string]bool{}
	vendasAbertas := false
	for _, o := range abertas {
		if o.Lado == LadoCompra {
			encomendas[o.Item] = true
		} else {
			vendasAbertas = true
		}
	}
	chao := map[string]int{}
	for _, s := range p.D.Chao {
		chao[s.Item] += s.N
	}
	d := p.D
	return Partida{
		XP: d.XP, Mochila: d.Mochila, Cofre: d.Cofre, Chao: chao, Equipado: d.Equipado,
		Ouro: 0, Capacidade: m.Capacidade(p), Instintos: d.Instintos,
		Contratos: d.Contratos, Quadros: d.Quadros, Encomendas: encomendas,
		VendasAbertas: vendasAbertas, EmPerigo: !m.Mapa.Seguro(p.X, p.Y),
	}
}

// outraFonteDeOuro diz se, antes desta compra, ConferirSequencia já considera possível outra renda além da venda
// medida aqui (caça, viagem, lugar de perigo, vendas abertas, anúncio, contrato, evento...). Roda a própria
// ConferirSequencia com os passos até a compra, sem os "vender" que a prévia está medindo e partindo de zero de ouro:
// se ela ainda avisa que faltará ouro para esta compra, então não há outra fonte.
func outraFonteDeOuro(partida Partida, plano Plano, ate int) bool {
	if partida.EmPerigo {
		return true // em lugar de perigo, a conferência já solta o teto de ouro em cada passo
	}
	passos := make([]Passo, 0, ate+1)
	for i := 0; i < ate && i < len(plano.Passos); i++ {
		if plano.Passos[i].Acao == "vender" {
			continue
		}
		passos = append(passos, plano.Passos[i])
	}
	passos = append(passos, plano.Passos[ate])
	conf := ConferirSequencia(Plano{Passos: passos, Repetir: 1}, partida)
	for _, c := range conf {
		if c.Passo == len(passos) && strings.Contains(c.Texto, "sem ganhar mais no caminho") {
			return false
		}
	}
	return true
}

// conferirVendaNaPrevia entra só na prévia mostrada ao jogador: confere se as vendas do plano cobrem as compras que
// vêm depois. ConferirSequencia trata toda venda como renda ilimitada; aqui a venda rende, no mínimo, o que a mochila
// (e o que o plano garante produzir) pode render pelo preço de agora, e no máximo pelo preço cheio, sem a queda da
// demanda. Só vira impedimento quando nem o preço cheio cobre e não há outra fonte possível de ouro; na dúvida, avisa.
func (m *Mundo) conferirVendaNaPrevia(p *Jogador, plano Plano) []Conferido {
	vendeEmAlgum := false
	for _, s := range plano.Passos {
		if s.Acao == "vender" {
			vendeEmAlgum = true
			break
		}
	}
	if !vendeEmAlgum {
		return nil
	}
	partida := m.partidaDaPrevia(p)
	totalMin, totalMax := map[string]int64{}, map[string]int64{}
	bolsaMin, bolsaMax := map[string]int64{}, map[string]int64{}
	for k, n := range p.D.Mochila {
		v := int64(n)
		totalMin[k] += v
		totalMax[k] += v
		bolsaMin[k] += v
		bolsaMax[k] += v
	}
	for k, n := range p.D.Cofre {
		totalMin[k] += int64(n)
		totalMax[k] += int64(n)
	}
	ouroMin, ouroMax := p.D.Ouro, p.D.Ouro
	incerto, vendeu := false, false
	r := []Conferido{}
	tirar := func(mp map[string]int64, k string, n int64) {
		mp[k] = max(int64(0), mp[k]-n)
	}
	for n, s := range plano.Passos {
		q := int64(1)
		if s.Quantidade != nil {
			q = int64(*s.Quantidade)
		}
		k := itemTextoID(s)
		nome := ITENS[k].Nome
		anota := func(tipo TipoAviso, texto string) {
			r = append(r, Conferido{Passo: n + 1, Tipo: tipo, Texto: fmt.Sprintf("Passo %d (%s): %s", n+1, s.Acao, texto)})
		}
		pagar := func(custo int64, oQue string) {
			if vendeu && ouroMin < custo {
				if incerto || ouroMax >= custo || outraFonteDeOuro(partida, plano, n) {
					anota(AvisoCondicional, fmt.Sprintf("%s custa %d de ouro e a venda pode não cobrir a compra: você terá no mínimo %d.", oQue, custo, ouroMin))
				} else {
					anota(AvisoImpossivel, fmt.Sprintf("%s custa %d de ouro e a venda não cobre a compra: você terá no máximo %d.", oQue, custo, ouroMax))
				}
			}
			ouroMin = max(int64(0), ouroMin-custo)
			ouroMax = max(int64(0), ouroMax-custo)
		}
		switch s.Acao {
		case "coletar":
			if rec, ok := RECURSOS[alvoTexto(s)]; ok && rec.Item != "" {
				totalMin[rec.Item] += q
				totalMax[rec.Item] += q
				bolsaMin[rec.Item] += q
				bolsaMax[rec.Item] += q
			}
		case "cacar", "entregar_contratos", "entregar_parcial", "desafio", "masmorra", "evento", "pegar":
			incerto = true
		case "fabricar":
			if rec, ok := RECEITAS[k]; ok {
				for ing, need := range rec.Ingredientes {
					v := int64(need) * q
					tirar(totalMin, ing, v)
					tirar(totalMax, ing, v)
					tirar(bolsaMin, ing, v)
					tirar(bolsaMax, ing, v)
				}
				if rec.Ouro > 0 {
					pagar(int64(rec.Ouro)*q, fmt.Sprintf("a taxa da oficina por %d× %s", q, nome))
				}
			}
			totalMin[k] += q
			totalMax[k] += q
			bolsaMin[k] += q
			bolsaMax[k] += q
		case "comer":
			tirar(totalMin, k, q)
			tirar(totalMax, k, q)
			tirar(bolsaMin, k, q)
			tirar(bolsaMax, k, q)
		case "comprar":
			pagar(int64(ITENS[k].Loja)*q, fmt.Sprintf("%d× %s", q, nome))
			totalMin[k] += q
			totalMax[k] += q
			bolsaMin[k] += q
			bolsaMax[k] += q
		case "ampliar_mochila":
			if c := m.PrecoAlforje(p); c != nil {
				pagar(int64(*c), "a ampliação da mochila")
			}
		case "encomendar":
			if s.Preco != nil {
				pagar(int64(*s.Preco), "a encomenda de "+nome)
			}
		case "retirar":
			noCofre := max(int64(0), totalMin[k]-bolsaMin[k])
			v := min(q, noCofre)
			bolsaMin[k] += v
			bolsaMax[k] += v
		case "depositar":
			if s.Item == nil || *s.Item == "" {
				for item := range bolsaMin {
					if Guardavel(item) {
						bolsaMin[item], bolsaMax[item] = 0, 0
					}
				}
			} else {
				vMin, vMax := bolsaMin[k], bolsaMax[k]
				if s.Quantidade != nil {
					vMin, vMax = min(vMin, q), min(vMax, q)
				}
				tirar(bolsaMin, k, vMin)
				tirar(bolsaMax, k, vMax)
			}
		case "vender":
			itens := []string{}
			limite := int64(0)
			if s.Item != nil && *s.Item != "" {
				itens = []string{*s.Item}
				if s.Quantidade != nil {
					limite = q
				}
			} else {
				for item := range bolsaMax {
					if Guardavel(item) && (bolsaMin[item] > 0 || bolsaMax[item] > 0) {
						itens = append(itens, item)
					}
				}
				sort.Strings(itens)
				if s.Quantidade != nil {
					limite = q
				}
			}
			var ganhoPasso, recusadosMin, qtdRecusada int64
			itemRecusado := ""
			for _, item := range itens {
				vMin, vMax := bolsaMin[item], bolsaMax[item]
				if limite > 0 {
					vMin, vMax = min(vMin, limite), min(vMax, limite)
				}
				var o int64
				if vMin > 0 {
					o, _ = m.Orcar(item, int(vMin))
					ouroMin += o
					ganhoPasso += o
					if o == 0 {
						recusadosMin += vMin
						if itemRecusado == "" {
							itemRecusado, qtdRecusada = item, vMin
						}
					}
				}
				if vMax > 0 { // teto: preço cheio, sem a queda da demanda de agora
					ouroMax += int64(ITENS[item].Preco) * vMax
				}
				if vMin == 0 || o > 0 {
					tirar(bolsaMin, item, vMin)
					tirar(totalMin, item, vMin)
				}
				tirar(bolsaMax, item, vMax)
				tirar(totalMax, item, vMax)
				if s.Quantidade == nil { // sem quantidade, a venda leva tudo o que há do item
					if vMin == 0 || o > 0 {
						bolsaMin[item], totalMin[item] = 0, 0
					}
					bolsaMax[item], totalMax[item] = 0, 0
				}
			}
			if ganhoPasso == 0 && recusadosMin > 0 {
				if s.Item != nil && *s.Item != "" {
					anota(AvisoCondicional, fmt.Sprintf("a mercadora paga 0 de ouro por %d× %s agora e vai recusar a venda até o preço subir ou você vender mais unidades juntas.", qtdRecusada, ITENS[itemRecusado].Nome))
				} else {
					anota(AvisoCondicional, "a mercadora paga 0 de ouro por esses itens agora e vai recusar a venda até o preço subir ou você juntar mais unidades.")
				}
			}
			vendeu = true
		}
	}
	return r
}

func (m *Mundo) pausarAqui(p *Jogador) {
	texto := "Plano em pausa. Você está em segurança."
	if !m.Mapa.Seguro(p.X, p.Y) {
		texto = "Plano em pausa. Não achei caminho até um lugar seguro: cuide da vida."
	}
	m.assumir(p)
	if p.Conexoes == 0 && p.SoltaEm == 0 {
		p.SoltaEm = m.Agora + voltaDoHumano
	}
	m.Evento(p, "plano", texto)
}
