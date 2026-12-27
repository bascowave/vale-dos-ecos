// Mochila e cofre: as contas de quanto cabe, usadas por quem executa o plano e por quem o confere.
package jogo

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

func tirarDe(mapa map[string]int, item string, n int) {
	mapa[item] -= n
	if mapa[item] <= 0 {
		delete(mapa, item)
	}
}

// moverAoCofre leva até n de um item, ou de cada recurso e material se item for "", e devolve quanto coube.
func moverAoCofre(mochila, cofre map[string]int, item string, n int) int {
	itens := []string{item}
	if item == "" {
		itens = guardaveisDe(mochila)
	}
	total := 0
	for _, k := range itens {
		q := minInt(minInt(n, mochila[k]), ESPACOS_COFRE-Contar(cofre))
		if q <= 0 {
			continue
		}
		tirarDe(mochila, k, q)
		cofre[k] += q
		total += q
	}
	return total
}

func copiarItens(itens map[string]int) map[string]int {
	c := make(map[string]int, len(itens))
	for k, n := range itens {
		c[k] = n
	}
	return c
}

// anotarGuardados soma em guardados o que entrou no cofre desde `antes` e desconta o que saiu.
func anotarGuardados(guardados, antes, cofre map[string]int) {
	for k, n := range cofre {
		if n > antes[k] {
			guardados[k] += n - antes[k]
		}
	}
	for k, n := range antes {
		if n > cofre[k] && guardados[k] > 0 {
			tirarDe(guardados, k, n-cofre[k])
		}
	}
}

// anotarGuardados registra no plano em curso o que foi ao cofre, ou saiu dele, sem ser por um passo depositar.
func (m *Mundo) anotarGuardados(p *Jogador, antes map[string]int) {
	e := p.D.Plano
	if e == nil {
		return
	}
	if e.Guardados == nil {
		e.Guardados = map[string]int{}
	}
	anotarGuardados(e.Guardados, antes, p.D.Cofre)
}

// guardarNoCaminho esvazia a mochila no cofre sem um passo pedir.
func (m *Mundo) guardarNoCaminho(p *Jogador) {
	antes := copiarItens(p.D.Cofre)
	m.depositar(p, "", math.MaxInt32)
	m.anotarGuardados(p, antes)
}

func guardaveisDe(mochila map[string]int) []string {
	itens := []string{}
	for k, n := range mochila {
		if n > 0 && guardavel(k) {
			itens = append(itens, k)
		}
	}
	sort.Strings(itens)
	return itens
}

// sobraDe lista o que um depósito sem quantidade deixou na mochila, ou "" se levou tudo.
func sobraDe(mochila map[string]int, item string) string {
	itens := []string{item}
	if item == "" {
		itens = guardaveisDe(mochila)
	}
	partes := []string{}
	for _, k := range itens {
		if mochila[k] > 0 {
			partes = append(partes, fmt.Sprintf("%d× %s", mochila[k], ITENS[k].Nome))
		}
	}
	return strings.Join(partes, ", ")
}

// buscarMateriais troca o que está na mochila pelos ingredientes de até `quer` peças, tantas quantas couberem.
// Devolve false se nem uma cabe.
func buscarMateriais(mochila, cofre map[string]int, capacidade int, ing map[string]int, quer int) bool {
	chaves := chavesOrdenadas(ing)
	for _, k := range guardaveisDe(mochila) {
		if _, ok := ing[k]; !ok {
			moverAoCofre(mochila, cofre, k, math.MaxInt32)
		}
	}
	porConjunto, naMochila := 0, 0
	for k, n := range ing {
		porConjunto += n
		naMochila += mochila[k]
	}
	conjuntos := minInt(quer, (capacidade-Contar(mochila)+naMochila)/porConjunto)
	if conjuntos < 1 {
		return false
	}
	for _, k := range chaves {
		if sobra := mochila[k] - ing[k]*conjuntos; sobra > 0 {
			moverAoCofre(mochila, cofre, k, sobra)
		}
	}
	// Com o cofre cheio, a sobra fica na mochila e ocupa o lugar dos outros ingredientes: faz menos peças por vez.
	falta := func() int {
		s := 0
		for _, k := range chaves {
			s += maxInt(0, ing[k]*conjuntos-mochila[k])
		}
		return s
	}
	for conjuntos > 0 && falta() > capacidade-Contar(mochila) {
		conjuntos--
	}
	if conjuntos < 1 {
		return false
	}
	for _, k := range chaves {
		if q := minInt(ing[k]*conjuntos-mochila[k], cofre[k]); q > 0 {
			tirarDe(cofre, k, q)
			mochila[k] += q
		}
	}
	return true
}

// textoRetirada e textoDeposito dizem o que faltou, com o verbo de quem já fez ("retirou") ou de quem confere ("só vai retirar").
func textoRetirada(verbo, item string, n, quer int, faltouNoCofre bool) string {
	motivo := "não cabe mais na mochila"
	if faltouNoCofre {
		motivo = "é tudo o que há no cofre"
	}
	return fmt.Sprintf("%s %d de %d× %s; %s. Faltam %d.", verbo, n, quer, ITENS[item].Nome, motivo, quer-n)
}

func textoDeposito(verbo, item string, n, quer, resto int) string {
	nome := ITENS[item].Nome
	if item == "" {
		nome = "recursos e materiais"
	}
	return fmt.Sprintf("%s %d de %d× %s; o cofre guarda no máximo %d. Ficam %d na mochila.", verbo, n, quer, nome, ESPACOS_COFRE, resto)
}

// textoSemItem é o depósito que parou porque a mochila tinha menos do que o passo pede.
func textoSemItem(verbo, item string, n, quer int) string {
	if n < 1 {
		return fmt.Sprintf("não há %s na mochila; o passo pede %d.", ITENS[item].Nome, quer)
	}
	return fmt.Sprintf("%s %d de %d× %s; é tudo o que havia na mochila. Faltam %d.", verbo, n, quer, ITENS[item].Nome, quer-n)
}

// textoCompra diz quanto veio, por quanto e o que faltou; motivo vazio é de quem já o disse antes.
func textoCompra(verbo, item string, n, quer int, motivo string) string {
	s := fmt.Sprintf("%s %d de %d× %s", verbo, n, quer, ITENS[item].Nome)
	if n > 0 {
		s += fmt.Sprintf(" por %d de ouro", int64(n)*int64(ITENS[item].Loja))
	}
	if motivo != "" {
		s += "; " + motivo
	}
	return fmt.Sprintf("%s. Faltam %d.", s, quer-n)
}

// conferirEspaco segue o que entra e sai da mochila e do cofre na primeira volta e avisa o que não vai caber.
// Só é certo enquanto nada depende de sorte ou de outros; depois de uma viagem, o aviso vira condicional.
func conferirEspaco(plano Plano, d Partida) []Conferido {
	r := []Conferido{}
	mochila, cofre := map[string]int{}, map[string]int{}
	for k, n := range d.Mochila {
		mochila[k] = n
	}
	for k, n := range d.Cofre {
		cofre[k] = n
	}
	vestido := map[Slot]string{}
	for s, k := range d.Equipado {
		vestido[s] = k
	}
	capacidade := d.Capacidade
	livre := func() int { return maxInt(0, capacidade-Contar(mochila)) }
	certo := !d.EmPerigo && len(d.Encomendas) == 0
	guardados, coletou := map[string]int{}, map[string]bool{}
	// O ouro só é seguido enquanto nada no caminho o faz subir ou descer sem dar para contar.
	ouro, contaOuro, viajou := d.Ouro, !d.VendasAbertas, false
	trab, ressalva := novoTrabalho(d), ""

	for n, p := range plano.Passos {
		anota := func(tipo TipoAviso, texto string) {
			if tipo == AvisoCondicional {
				texto += ressalva
			}
			r = append(r, Conferido{Passo: n + 1, Tipo: tipo, Texto: fmt.Sprintf("Passo %d (%s): %s", n+1, p.Acao, texto)})
		}
		para := func(texto string) {
			if certo {
				anota(AvisoInterrompe, texto+" O plano para aí.")
			} else {
				anota(AvisoCondicional, "pela conta de agora, "+texto+" Se for assim, o plano para aí.")
			}
		}
		k, q := itemTextoID(p), 1
		if p.Quantidade != nil {
			q = *p.Quantidade
		}
		switch p.Acao {
		case "coletar":
			item := RECURSOS[alvoTexto(p)].Item
			coletou[item] = true
			for falta := q; falta > 0; {
				if livre() < 1 {
					if d.Instintos.MochilaCheia == "parar" {
						return r // a conferência dos materiais já avisa
					}
					if d.Instintos.MochilaCheia == "vender" {
						contaOuro = false
						for _, i := range guardaveisDe(mochila) {
							delete(mochila, i)
						}
					} else {
						antes := copiarItens(cofre)
						moverAoCofre(mochila, cofre, "", math.MaxInt32)
						anotarGuardados(guardados, antes, cofre)
					}
					if livre() < 1 {
						anota(AvisoCondicional, fmt.Sprintf("pela conta de agora, a mochila e o cofre enchem com %d de %d× %s, e o plano para aí.", q-falta, q, ITENS[item].Nome))
						return r
					}
				}
				leva := minInt(falta, livre())
				mochila[item] += leva
				falta -= leva
			}
		case "fabricar":
			ing := RECEITAS[k].Ingredientes
			for falta := q; falta > 0; {
				da := falta
				for i, m := range ing {
					da = minInt(da, mochila[i]/m)
				}
				if da < 1 {
					for i, m := range ing {
						if mochila[i]+cofre[i] < m {
							return r // falta material: a outra conferência avisa
						}
					}
					antes := copiarItens(cofre)
					if !buscarMateriais(mochila, cofre, capacidade, ing, falta) {
						para("não há espaço na mochila para os materiais.")
						return r
					}
					anotarGuardados(guardados, antes, cofre)
					continue
				}
				for i, m := range ing {
					tirarDe(mochila, i, m*da)
				}
				mochila[k] += da
				falta -= da
				ouro -= int64(RECEITAS[k].Ouro * da)
			}
		case "comprar":
			leva := minInt(q, livre())
			custo := int64(leva) * int64(ITENS[k].Loja)
			if leva > 0 && contaOuro && ouro < custo {
				if viajou { // antes da viagem, a conferência do ouro já avisa
					para(fmt.Sprintf("custa %d de ouro e você terá %d; não vai comprar nada.", int64(q)*int64(ITENS[k].Loja), max(0, ouro)))
				}
				return r
			}
			if leva < q {
				para(textoCompra("só vai comprar", k, leva, q, "não cabe mais na mochila"))
				return r
			}
			mochila[k] += leva
			ouro -= custo
		case "vender", "largar":
			if p.Acao == "vender" {
				contaOuro = false
			}
			itens := []string{k}
			if k == "" {
				itens = guardaveisDe(mochila)
			}
			for _, i := range itens {
				if p.Quantidade == nil {
					delete(mochila, i)
				} else {
					tirarDe(mochila, i, q)
				}
			}
		case "equipar":
			if s := ITENS[k].Slot; s != "" && vestido[s] != k {
				tirarDe(mochila, k, 1)
				if ant := vestido[s]; ant != "" {
					mochila[ant]++
				}
				vestido[s] = k
			}
		case "comer":
			tirarDe(mochila, k, 1)
		case "ampliar_mochila":
			capacidade += ESPACOS_POR_ALFORJE
			contaOuro = false
		case "depositar":
			if p.Quantidade == nil || k == "" {
				limite := math.MaxInt32
				if p.Quantidade != nil {
					limite = q
				}
				quer := aDepositar(mochila, k, limite)
				if foi := moverAoCofre(mochila, cofre, k, limite); foi < quer {
					if p.Quantidade != nil {
						para(textoDeposito("só vai depositar", k, foi, quer, aDepositar(mochila, k, math.MaxInt32)))
						return r
					}
					anota(AvisoCondicional, fmt.Sprintf("pela conta de agora, só cabem %d de %d no cofre, que guarda %d; o resto fica na mochila e o plano segue.", foi, quer, ESPACOS_COFRE))
				}
				break
			}
			quer := minInt(q, mochila[k])
			ja := minInt(q-quer, minInt(guardados[k], cofre[k]))
			foi := moverAoCofre(mochila, cofre, k, quer)
			if foi < quer {
				para(textoDeposito("só vai depositar", k, foi+ja, q, mochila[k]))
				return r
			}
			// Depois de uma viagem, só a coleta diz quanto virá: o saque da caça e o mercado não entram na conta.
			if foi+ja < q && (certo || coletou[k] && !itensDeCriatura[k]) {
				para(textoSemItem("só vai depositar", k, foi+ja, q))
				return r
			}
			if ja > 0 {
				tirarDe(guardados, k, ja)
			}
		case "retirar":
			tem := cofre[k]
			leva := minInt(minInt(q, tem), livre())
			if leva < q {
				if leva < 1 && tem < 1 {
					return r // a outra conferência diz que não há
				}
				para(textoRetirada("só vai retirar", k, leva, q, tem < q && leva == tem))
				return r
			}
			antes := copiarItens(cofre)
			tirarDe(cofre, k, leva)
			mochila[k] += leva
			anotarGuardados(guardados, antes, cofre)
		case "anunciar":
			certo, contaOuro = false, false
			falta := minInt(q, mochila[k]+cofre[k])
			leva := minInt(falta, mochila[k])
			tirarDe(mochila, k, leva)
			tirarDe(cofre, k, falta-leva)
		case "entregar_contratos":
			contaOuro = false
			tenho := func(i string) int { return mochila[i] + cofre[i] }
			incerta := trab.entregar(quadroDoPasso(p), estoque{
				certo: func(i string, n int) bool { return tenho(i) >= n },
				// O saque da caça não entra nesta conta, então pode haver mais do que ela mostra.
				talvez: func(i string, n int) bool { return tenho(i) >= n || itensDeCriatura[i] },
				tirar: func(i string, n int, certo bool) {
					if certo {
						daMochila := minInt(n, mochila[i])
						tirarDe(mochila, i, daMochila)
						tirarDe(cofre, i, n-daMochila)
					}
				},
				premiar: func(itens map[string]int, certo bool) {
					if certo {
						for i, n := range itens {
							cofre[i] += n
						}
					}
				},
			})
			if incerta {
				ressalva = fmt.Sprintf(" A conta não inclui o que a entrega do passo %d pode liberar, porque ela depende do que acontecer no caminho.", n+1)
			}
		case "entregar_parcial":
			contaOuro = false
			x, _ := aceitoDeEntrega(trab.contratos, contratoDoPasso(p))
			if x == nil {
				return r // a outra conferência diz o que há com o contrato
			}
			item, id, quantidade := x.Alvo, x.ID, x.Quantidade
			leva := minInt(mochila[item]+cofre[item], x.Falta())
			ficou := x.Entregue + leva
			daMochila := minInt(leva, mochila[item])
			tirarDe(mochila, item, daMochila)
			tirarDe(cofre, item, leva-daMochila)
			if itensDeCriatura[item] { // o saque da caça não entra nesta conta: pode ir mais do que ela mostra
				trab.parcial(id, leva, quantidade)
				ressalva = fmt.Sprintf(" A conta não inclui o que a caça render para a entrega do passo %d.", n+1)
			} else {
				trab.parcial(id, leva, leva)
			}
			if ficou < quantidade {
				anota(AvisoCondicional, fmt.Sprintf("pela conta de agora, leva %d× %s e o contrato #%d fica com %d de %d entregues; o pagamento só sai ao completar.", leva, ITENS[item].Nome, id, ficou, quantidade))
			}
		default: // caça, eventos, mercado e chão: o que entra e sai não dá para contar
			if p.Acao != "ir" && p.Acao != "consertar" && p.Acao != "esperar" {
				certo = false
			}
			if p.Acao != "ir" && p.Acao != "esperar" {
				contaOuro = false
			}
		}
		if passosViagem[p.Acao] {
			certo, viajou = false, true
		}
		trab.registrarPasso(p)
	}
	return r
}

// aDepositar conta quanto um depósito levaria se coubesse tudo.
func aDepositar(mochila map[string]int, item string, limite int) int {
	if item != "" {
		return minInt(limite, mochila[item])
	}
	s := 0
	for _, k := range guardaveisDe(mochila) {
		s += minInt(limite, mochila[k])
	}
	return s
}
