// Prévia: o que um plano exige, quanto demora e o que deve render, antes de começar. É a mesma conferência de
// IniciarPlano; aqui ela só não começa nada. E a pausa segura: levar o personagem a um lugar seguro e aí parar.
package jogo

import (
	"fmt"
	"sort"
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
	plano, erros, avisos, conf := m.conferirPlanoParaPrevia(p, bruto)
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
		if n := voltasDeMaterial(p, plano); n >= 0 && (plano.Repetir == 0 || n < plano.Repetir) {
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
// material que o plano consome e não repõe. Devolve -1 quando o plano repõe tudo o que gasta.
func voltasDeMaterial(p *Jogador, plano Plano) int {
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
	for k, gasta := range consome {
		falta := gasta - repoe[k]
		if falta <= 0 {
			continue
		}
		da := (p.D.Mochila[k] + p.D.Cofre[k]) / falta
		if limite < 0 || da < limite {
			limite = da
		}
	}
	return limite
}

// conferirVendaNaPrevia entra só na prévia mostrada ao jogador: confere se as vendas do plano cobrem as compras que
// vêm depois. ConferirSequencia trata toda venda como renda ilimitada; aqui a venda rende o que a mochila (e o que o
// plano garante produzir) pode render. Se dá para ter certeza de que não cobre, vira impedimento; se pode não cobrir,
// fica só o aviso.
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
				if incerto || ouroMax >= custo {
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
			for _, item := range itens {
				vMin, vMax := bolsaMin[item], bolsaMax[item]
				if limite > 0 {
					vMin, vMax = min(vMin, limite), min(vMax, limite)
				}
				if vMin > 0 {
					o, _ := m.Orcar(item, int(vMin))
					ouroMin += o
				}
				if !incerto && vMax > 0 {
					o, _ := m.Orcar(item, int(vMax))
					ouroMax += o
				}
				tirar(bolsaMin, item, vMin)
				tirar(bolsaMax, item, vMax)
				tirar(totalMin, item, vMin)
				tirar(totalMax, item, vMax)
				if s.Quantidade == nil { // sem quantidade, a venda leva tudo o que há do item
					bolsaMin[item], bolsaMax[item], totalMin[item], totalMax[item] = 0, 0, 0, 0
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
