// Confere um plano passo a passo, na ordem em que será executado, com o que os passos anteriores garantem ou podem trazer.
// Cada conta tem piso (garantido) e teto (possível). Só é impossível o que nem o teto alcança; o que depende de sorte ou de outros vira aviso.
// Vale para a primeira volta, sem ajuda de fora: se o humano intervier no meio, o que era impossível pode deixar de ser.
package jogo

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// TipoAviso classifica um achado da conferência de plano.
// "impossivel" recusa o plano; "interrompe" para depois de fazer parte; "condicional" depende de sorte/ouro/outros; "risco" é perigo.
type TipoAviso string

const (
	AvisoImpossivel  TipoAviso = "impossivel"
	AvisoInterrompe  TipoAviso = "interrompe"
	AvisoCondicional TipoAviso = "condicional"
	AvisoRisco       TipoAviso = "risco"
)

// Conferido é um aviso ou erro encontrado num passo do plano.
type Conferido struct {
	Passo int       `json:"passo"`
	Tipo  TipoAviso `json:"tipo"`
	Texto string    `json:"texto"`
	Menor bool      `json:"-"`
}

// Partida é o retrato do personagem no início da simulação do plano.
type Partida struct {
	XP            map[Pericia]int
	Mochila       map[string]int
	Cofre         map[string]int
	Chao          map[string]int
	Equipado      map[Slot]string
	Ouro          int64
	Capacidade    int
	Instintos     Instintos
	Contratos     []Contrato
	Quadros       map[string]*Quadro
	Encomendas    map[string]bool
	VendasAbertas bool
	EmPerigo      bool
}

type faixa struct {
	min float64
	max float64
}

var passosViagem = map[string]bool{
	"coletar": true, "cacar": true, "ir": true, "seguir": true, "entregar_contratos": true, "entregar_parcial": true, "evento": true, "desafio": true, "masmorra": true,
}

var itensDeCriatura = func() map[string]bool {
	m := map[string]bool{}
	for _, c := range CRIATURAS {
		for _, s := range c.Saque {
			m[s.Item] = true
		}
	}
	return m
}()

// Guardavel diz se um item vai automaticamente para o cofre quando se deposita/vende tudo.
func Guardavel(id string) bool {
	it, ok := ITENS[id]
	return ok && (it.Tipo == "recurso" || it.Tipo == "material")
}

// ConferirSequencia simula os pré-requisitos do plano passo a passo, na ordem.
func ConferirSequencia(plano Plano, d Partida) []Conferido {
	r := []Conferido{}
	xp := make(map[Pericia]*faixa, len(PERICIAS))
	for k := range PERICIAS {
		per := Pericia(k)
		v := float64(d.XP[per])
		xp[per] = &faixa{min: v, max: v}
	}
	total := map[string]*faixa{}
	bolsa := map[string]*faixa{}
	de := func(m map[string]*faixa, k string) *faixa {
		f := m[k]
		if f == nil {
			f = &faixa{}
			m[k] = f
		}
		return f
	}
	entraram := 0
	// certos: materiais que com certeza estão na mochila e já contam em entraram. Só eles
	// liberam espaço quando a fabricação os consome; o que vem do cofre entra e sai.
	certos := map[string]int{}
	for k, n := range d.Mochila {
		if Guardavel(k) {
			certos[k] = n
		}
		t := de(total, k)
		t.min += float64(n)
		t.max += float64(n)
		if !Guardavel(k) {
			bolsa[k] = &faixa{min: float64(n), max: float64(n)}
		}
		entraram += n
	}
	for k, n := range d.Cofre {
		t := de(total, k)
		t.min += float64(n)
		t.max += float64(n)
	}
	for k := range d.Encomendas {
		de(total, k).max = math.Inf(1)
	}
	vestido := make(map[Slot]string, len(d.Equipado))
	for s, it := range d.Equipado {
		vestido[s] = it
	}
	ouroMax := float64(d.Ouro)
	if d.VendasAbertas {
		ouroMax = math.Inf(1)
	}
	cap := d.Capacidade
	perigo := false
	trab := novoTrabalho(d)

	somar := func(k string, minV, maxV float64) {
		t := de(total, k)
		t.min += minV
		t.max += maxV
		if !Guardavel(k) {
			b := de(bolsa, k)
			b.min += minV
			b.max += maxV
		}
	}
	tirar := func(k string, n float64, certo bool) {
		certos[k] = int(math.Max(0, float64(certos[k])-n))
		alvo := []*map[string]*faixa{&total}
		if !Guardavel(k) {
			alvo = append(alvo, &bolsa)
		}
		for _, mp := range alvo {
			f := de(*mp, k)
			f.min = math.Max(0, f.min-n)
			if certo {
				f.max = math.Max(0, f.max-n)
			}
		}
	}
	presos := func() float64 {
		s := 0.0
		for _, f := range bolsa {
			s += f.min
		}
		return s
	}
	maxDe := func(m map[string]*faixa, k string) float64 {
		if perigo && itensDeCriatura[k] {
			return math.Inf(1)
		}
		if f := m[k]; f != nil {
			return f.max
		}
		return 0
	}
	minDe := func(m map[string]*faixa, k string) float64 {
		if f := m[k]; f != nil {
			return f.min
		}
		return 0
	}
	numFmt := func(v float64) string {
		if math.IsInf(v, 1) {
			return "Infinity"
		}
		if v == math.Trunc(v) {
			return fmt.Sprintf("%.0f", v)
		}
		return fmt.Sprintf("%g", v)
	}

	for n, p := range plano.Passos {
		anota := func(tipo TipoAviso, texto string) {
			r = append(r, Conferido{Passo: n + 1, Tipo: tipo, Texto: fmt.Sprintf("Passo %d (%s): %s", n+1, p.Acao, texto)})
		}
		exigir := func(per Pericia, nivel int, oQue string) {
			agora := NivelDoXp(d.XP[per])
			certo := NivelDoXp(int(xp[per].min))
			maxXP := xp[per].max
			if math.IsInf(maxXP, 1) {
				maxXP = 1e12
			}
			talvez := NivelDoXp(int(maxXP))
			if certo >= nivel {
				return
			}
			if talvez >= nivel {
				anota(AvisoCondicional, fmt.Sprintf("%s exige %s nível %d; o seu é %d e os passos anteriores garantem %d. Só funciona se a caça ou as entregas no caminho renderem o resto.", oQue, per, nivel, agora, certo))
			} else {
				extra := ""
				if certo > agora {
					extra = fmt.Sprintf(" e os passos anteriores só levam a %d", certo)
				}
				anota(AvisoImpossivel, fmt.Sprintf("%s exige %s nível %d; o seu é %d%s.", oQue, per, nivel, agora, extra))
			}
		}
		q := 1
		if p.Quantidade != nil {
			q = *p.Quantidade
		}
		k := ""
		if p.Item != nil {
			k = *p.Item
		}
		nome := ITENS[k].Nome
		pagar := func(custo float64, oQue string) {
			if ouroMax < custo {
				anota(AvisoCondicional, fmt.Sprintf("%s custa %s de ouro e, sem ganhar mais no caminho, você terá no máximo %s.", oQue, numFmt(custo), numFmt(ouroMax)))
			}
			ouroMax = math.Max(0, ouroMax-custo)
		}

		switch p.Acao {
		case "coletar":
			f := RECURSOS[alvoTexto(p)]
			exigir(f.Pericia, f.Nivel, f.Nome)
			entraram += q
			enche := entraram > cap
			if enche && d.Instintos.MochilaCheia == "parar" {
				anota(AvisoCondicional, fmt.Sprintf("a mochila leva %d e o instinto está em \"parar\": o plano pode parar antes de juntar %d.", cap, q))
			} else if presos() >= float64(cap) {
				anota(AvisoCondicional, "a mochila está cheia de comida e equipamento; libere espaço antes.")
			}
			somar(f.Item, float64(q), float64(q))
			xp[f.Pericia].min += float64(q * f.XP)
			xp[f.Pericia].max += float64(q * f.XP)
			if enche && d.Instintos.MochilaCheia == "vender" {
				clear(certos)
			} else {
				certos[f.Item] += q
			}
			if enche && d.Instintos.MochilaCheia == "vender" {
				for i, tf := range total {
					if Guardavel(i) {
						tf.min = 0
					}
				}
			}
			guardado := 0.0
			for i, tf := range total {
				if Guardavel(i) {
					guardado += tf.min
				}
			}
			if guardado > float64(ESPACOS_COFRE+cap) {
				anota(AvisoCondicional, fmt.Sprintf("o cofre guarda %d unidades e já não caberá tudo.", ESPACOS_COFRE))
			}
		case "cacar":
			entraram += q
			if entraram > cap && d.Instintos.MochilaCheia == "vender" {
				clear(certos)
			}
			xp[PericiaCombate].max = math.Inf(1)
			ouroMax = math.Inf(1)
		case "fabricar":
			c := RECEITAS[k]
			exigir(PericiaOficio, c.Nivel, nome)
			if c.Ouro != 0 {
				pagar(float64(c.Ouro*q), fmt.Sprintf("a taxa da oficina por %d× %s", q, nome))
			}
			ings := make([]string, 0, len(c.Ingredientes))
			for i := range c.Ingredientes {
				ings = append(ings, i)
			}
			sort.Strings(ings)
			faz := func(maxLado bool) float64 {
				melhor := math.Inf(1)
				for _, i := range ings {
					need := float64(c.Ingredientes[i])
					tem := minDe(total, i)
					if maxLado {
						tem = maxDe(total, i)
					}
					v := math.Floor(tem / need)
					if v < melhor {
						melhor = v
					}
				}
				return melhor
			}
			falta := func(maxLado bool) string {
				partes := []string{}
				for _, i := range ings {
					need := float64(c.Ingredientes[i] * q)
					tem := minDe(total, i)
					if maxLado {
						tem = maxDe(total, i)
					}
					if tem < need {
						mostra := minDe(total, i)
						if maxLado && total[i] != nil {
							mostra = total[i].max
						} else if maxLado {
							mostra = 0
						}
						partes = append(partes, fmt.Sprintf("%s %s/%s", ITENS[i].Nome, numFmt(mostra), numFmt(need)))
					}
				}
				return strings.Join(partes, ", ")
			}
			if faz(true) < 1 {
				anota(AvisoImpossivel, fmt.Sprintf("não haverá material para %s (%s). Colete, retire ou encomende antes.", nome, falta(true)))
			} else if faz(true) < float64(q) {
				anota(AvisoInterrompe, fmt.Sprintf("o material só dá para %s de %d× %s (%s); o plano para aí.", numFmt(faz(true)), q, nome, falta(true)))
			} else if faz(false) < float64(q) {
				anota(AvisoCondicional, fmt.Sprintf("%s depende de material não garantido (%s): saque, compra ou o que não for vendido antes.", nome, falta(false)))
			}
			somaIng := 0.0
			for _, need := range c.Ingredientes {
				somaIng += float64(need)
			}
			if somaIng > float64(cap)-presos() {
				anota(AvisoCondicional, fmt.Sprintf("a mochila precisa de espaço para os materiais de %s.", nome))
			}
			certo := faz(false) >= float64(q)
			liberou := 0
			for _, i := range ings {
				need := c.Ingredientes[i] * q
				liberou += min(certos[i], need)
				tirar(i, float64(need), true)
			}
			// Fabricar nunca aumenta a conta: o que veio do cofre não se sabe se fica na mochila.
			contado := min(q, liberou)
			entraram -= liberou - contado
			if certo && Guardavel(k) {
				certos[k] += contado
			}
			somar(k, float64(q), float64(q))
			xp[PericiaOficio].min += float64(q * c.XP)
			xp[PericiaOficio].max += float64(q * c.XP)
		case "equipar":
			s := ITENS[k].Slot
			if s == "" {
				anota(AvisoImpossivel, fmt.Sprintf("%s não é equipamento.", nome))
				break
			}
			if vestido[s] == k {
				break
			}
			nv := ITENS[k].Nivel
			if nv < 1 {
				nv = 1
			}
			exigir(PERICIA_DO_SLOT[s], nv, nome)
			if maxDe(bolsa, k) < 1 {
				if maxDe(total, k) >= 1 {
					anota(AvisoImpossivel, fmt.Sprintf("%s estará no cofre; ponha retirar antes.", nome))
				} else {
					anota(AvisoImpossivel, fmt.Sprintf("você não terá %s. Fabrique, compre ou retire antes.", nome))
				}
			} else if minDe(bolsa, k) < 1 {
				anota(AvisoCondicional, fmt.Sprintf("não é certo que %s esteja na mochila.", nome))
			}
			tirar(k, 1, true)
			if ant := vestido[s]; ant != "" {
				somar(ant, 1, 1)
			}
			vestido[s] = k
		case "comer":
			if ITENS[k].Cura == 0 {
				anota(AvisoImpossivel, fmt.Sprintf("%s não se come.", nome))
				break
			}
			if maxDe(bolsa, k) < 1 {
				if maxDe(total, k) >= 1 {
					anota(AvisoImpossivel, fmt.Sprintf("%s estará no cofre; ponha retirar antes.", nome))
				} else {
					anota(AvisoImpossivel, fmt.Sprintf("você não terá %s.", nome))
				}
			} else if minDe(bolsa, k) < 1 {
				anota(AvisoCondicional, fmt.Sprintf("%s pode acabar antes: o personagem come sozinho quando se fere.", nome))
			}
			tirar(k, 1, true)
		case "comprar":
			pagar(float64(ITENS[k].Loja*q), fmt.Sprintf("%d× %s", q, nome))
			somar(k, 1, float64(q))
			if total[k].max-1 >= float64(q) && entraram+q <= cap {
				total[k].min += float64(q - 1)
				if b := bolsa[k]; b != nil {
					b.min += float64(q - 1)
				}
			}
			entraram += q
		case "vender", "anunciar":
			if p.Acao == "vender" && k == "" {
				for i, tf := range total {
					if Guardavel(i) {
						tf.min = 0
					}
				}
				clear(certos)
			} else if p.Quantidade != nil {
				tirar(k, float64(q), false)
			} else {
				tf := de(total, k)
				if Guardavel(k) {
					tf.min = 0
				} else {
					bMax := 0.0
					if b := bolsa[k]; b != nil {
						bMax = b.max
					}
					tf.min = math.Max(0, tf.min-bMax)
				}
				delete(certos, k)
				if _, ok := bolsa[k]; ok {
					bolsa[k] = &faixa{}
				}
			}
			ouroMax = math.Inf(1)
		case "depositar":
			if k != "" && !Guardavel(k) {
				b := de(bolsa, k)
				s := math.Inf(1)
				if p.Quantidade != nil {
					s = float64(*p.Quantidade)
				}
				b.min = math.Max(0, b.min-s)
				if math.IsInf(s, 1) {
					b.max = 0
				} else {
					b.max = math.Max(0, b.max-s)
				}
			}
			delete(certos, k)
			if pr := int(presos()); pr < entraram {
				entraram = pr
				clear(certos)
			}
		case "retirar":
			noCofre := maxDe(total, k)
			if !Guardavel(k) {
				tMax := 0.0
				if tf := total[k]; tf != nil {
					tMax = tf.max
				}
				noCofre = tMax - minDe(bolsa, k)
			}
			if noCofre < 1 {
				anota(AvisoImpossivel, fmt.Sprintf("não haverá %s no cofre.", nome))
				break
			}
			if !Guardavel(k) {
				b := de(bolsa, k)
				certo := math.Max(0, minDe(total, k)-b.max)
				b.min += math.Min(float64(q), certo)
				b.max += float64(q)
			} else {
				noCofreCerto := int(minDe(total, k)) - certos[k]
				certos[k] += max(0, min(q, noCofreCerto))
			}
			entraram += q
		case "largar":
			disp := maxDe(bolsa, k)
			if Guardavel(k) {
				disp = maxDe(total, k)
			}
			if disp < 1 {
				anota(AvisoImpossivel, fmt.Sprintf("você não terá %s na mochila.", nome))
				break
			}
			s := math.Inf(1)
			if p.Quantidade != nil {
				s = float64(*p.Quantidade)
			}
			tirar(k, s, false)
		case "pegar":
			for i, cnt := range d.Chao {
				somar(i, 0, float64(cnt))
			}
		case "encomendar":
			preco := 0.0
			if p.Preco != nil {
				preco = float64(*p.Preco)
			}
			pagar(preco, fmt.Sprintf("uma unidade de %s", nome))
			de(total, k).max = math.Inf(1)
		case "ampliar_mochila":
			cap += ESPACOS_POR_ALFORJE
		case "desafio":
			if nao := DESAFIOS[alvoTexto(p)].FaltaEquipamento(vestido); nao != "" {
				anota(AvisoImpossivel, nao)
			}
			for _, i := range ordemItens {
				de(total, i).max = math.Inf(1)
			}
		case "masmorra":
			if q := masmorraDe(alvoTexto(p)); q != nil {
				difIdx := 0
				if p.Dificuldade != nil {
					if idx, ok := resolverDificuldadeMasmorra(q, *p.Dificuldade); ok {
						difIdx = idx
					}
				}
				df := q.Dificuldades[difIdx]
				exigir(PericiaCombate, df.Nivel, fmt.Sprintf("%s (%s)", q.Nome, df.Nome))
			}
			xp[PericiaCombate].max = math.Inf(1)
			ouroMax = math.Inf(1)
		case "entregar_contratos":
			if trab.tem() {
				ouroMax = math.Inf(1)
				for _, f := range xp {
					f.max = math.Inf(1)
				}
			}
			// Só perde a garantia o que este quadro pede, e só ganha teto o que a missão dele dá.
			trab.entregar(quadroDoPasso(p), estoque{
				certo:  func(i string, n int) bool { return minDe(total, i) >= float64(n) },
				talvez: func(i string, n int) bool { return maxDe(total, i) >= float64(n) },
				tirar:  func(i string, n int, certo bool) { tirar(i, float64(n), certo) },
				premiar: func(itens map[string]int, certo bool) {
					for i, n := range itens { // o prêmio vai para o cofre
						t := de(total, i)
						t.max += float64(n)
						if certo {
							t.min += float64(n)
						}
					}
				},
			})
		}
		if p.Acao == "entregar_parcial" {
			id := contratoDoPasso(p)
			if _, erro := aceitoDeEntrega(d.Contratos, id); erro != "" {
				anota(AvisoImpossivel, erro)
			} else if x, _ := aceitoDeEntrega(trab.contratos, id); x == nil {
				anota(AvisoCondicional, fmt.Sprintf("um passo anterior já deve concluir o contrato #%d; se concluir, o plano para aqui.", id))
			} else {
				falta := x.Falta()
				certo, talvez := minDe(total, x.Alvo), math.Min(maxDe(total, x.Alvo), float64(falta))
				if talvez < 1 {
					anota(AvisoCondicional, fmt.Sprintf("na primeira volta você não terá %s para o contrato #%d.", ITENS[x.Alvo].Nome, id))
				}
				if talvez >= float64(falta) { // pode completar e pagar
					ouroMax = math.Inf(1)
					for _, f := range xp {
						f.max = math.Inf(1)
					}
				}
				// O que fica é o que passar da falta, no mínimo e no máximo. Se a falta já era incerta, o teto não desce.
				tirar(x.Alvo, float64(falta), !trab.incertos[id])
				trab.parcial(id, int(math.Min(certo, float64(falta))), int(talvez))
			}
		}
		trab.registrarPasso(p)

		if passosViagem[p.Acao] || d.EmPerigo {
			perigo = true
			xp[PericiaCombate].max = math.Inf(1)
			ouroMax = math.Inf(1)
			for i, f := range bolsa {
				if ITENS[i].Cura != 0 {
					f.min = 0
				}
			}
			for i, f := range total {
				if ITENS[i].Cura != 0 {
					f.min = math.Min(f.min, float64(d.Cofre[i]))
				}
			}
		}
	}
	return r
}
