package jogo

// #145: a rota não pode sugerir uma segunda entrega no quadro quando a primeira já leva tudo.

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func passosDaRota(r Rota) string {
	l := make([]string, 0, len(r.Passos))
	for _, s := range r.Passos {
		x := s.Acao
		if s.Alvo != nil {
			x += " " + *s.Alvo
		}
		if s.Item != nil {
			x += " " + *s.Item
		}
		if s.Quantidade != nil {
			x += fmt.Sprintf(" %d", *s.Quantidade)
		}
		l = append(l, x)
	}
	return strings.Join(l, "; ")
}

// cenarioDeRota deixa um personagem capaz de tudo, só com os quadros pedidos em andamento.
func cenarioDeRota(w *ambiente, nome string) *Jogador {
	p := w.jogador(nome)
	for per := range p.D.XP {
		p.D.XP[per] = XpDoNivel(60)
	}
	p.D.Vida = float64(w.mundo.VidaMaxima(p))
	for _, id := range QUADROS {
		q := w.mundo.Contratos.Quadro(p, id)
		q.Missao, q.Etapa, q.Ordem = len(Historias[id].Missoes), nil, ORDEM_CAPITULOS
	}
	p.D.Contratos = []Contrato{}
	p.D.Mochila, p.D.Cofre = map[string]int{}, map[string]int{}
	return p
}

func emMissao(w *ambiente, p *Jogador, quadro, nome string, etapa int) {
	q := w.mundo.Contratos.Quadro(p, quadro)
	for i, m := range Historias[quadro].Missoes {
		if m.Nome == nome {
			q.Missao, q.Etapa = i, &EtapaQuadro{N: etapa, Regra: REGRA_DESAFIOS}
			return
		}
	}
	panic("sem a missão " + nome)
}

func rotaDe(w *ambiente, p *Jogador) Rota {
	var objs []Objetivo
	for _, o := range ListarObjetivos(w.mundo, p) {
		if o.Tipo == "missao" && (o.Estado == "aceito" || o.Estado == "pronto") || o.Tipo == "contrato" {
			objs = append(objs, o)
		}
	}
	return MontarRota(w.mundo, p, objs)
}

// executarPlanoDaRota roda a rota de verdade e confere que nenhuma entrega saiu em vão.
func executarPlanoDaRota(t *testing.T, w *ambiente, p *Jogador, r Rota) {
	t.Helper()
	p.AgenteEm = w.mundo.Agora
	if res := w.mundo.IniciarPlano(p, Plano{Passos: r.Passos, Repetir: 1}, "agente"); !res.Ok {
		t.Fatalf("plano não começou: %s", res.Erro)
	}
	vaos := 0
	ouvinte := &Ouvinte{F: func(e Evento) {
		if strings.Contains(e.Texto, "Nada pronto") {
			vaos++
		}
	}}
	p.Ouvintes = append(p.Ouvintes, ouvinte)
	w.avancar(3600, func() bool { return p.D.Plano == nil })
	if p.D.Plano != nil {
		t.Fatalf("o plano não terminou: %s (passo %d)", passosDaRota(r), p.D.Plano.Indice)
	}
	if vaos != 0 {
		t.Fatalf("%d entrega(s) sem nada pronto na rota %s", vaos, passosDaRota(r))
	}
}

func TestRotaPedraPicadaEntregaUmaVez(t *testing.T) {
	for _, c := range []struct {
		nome string
		seda int
		rota string
	}{
		{"com tudo", 60, "entregar_contratos moinho"},
		{"falta uma seda", 59, "entregar_contratos moinho; cacar aranha 3; entregar_contratos moinho"},
	} {
		t.Run(c.nome, func(t *testing.T) {
			w := novoMundo(t)
			p := cenarioDeRota(w, "Pedra")
			emMissao(w, p, "moinho", "Pedra picada", 2)
			p.D.Cofre["barra_aco"], p.D.Cofre["seda"] = 60, c.seda
			q := w.mundo.Contratos.Quadro(p, "moinho")
			capitulo, ouro := q.Missao, p.D.Ouro
			r := rotaDe(w, p)
			// a caçada é uma média: só o desenho da rota importa aqui
			got := passosDaRota(r)
			if c.seda < 60 {
				got = passosSemQuantidade(got)
			}
			if got != passosSemQuantidadeSe(c.rota, c.seda < 60) {
				t.Fatalf("rota = %s", passosDaRota(r))
			}
			executarPlanoDaRota(t, w, p, r)
			if q.Missao != capitulo+1 || p.D.Cofre["picareta_aco"] != 1 {
				t.Fatalf("capítulo %d→%d, picaretas %d", capitulo, q.Missao, p.D.Cofre["picareta_aco"])
			}
			premio := PremioDaMissao(Historias["moinho"].Missoes[capitulo])
			if ganho := p.D.Ouro - ouro; ganho < int64(premio.Ouro) || ganho >= 2*int64(premio.Ouro) {
				t.Fatalf("prêmio pago %d, esperado uma vez %d", ganho, premio.Ouro)
			}
		})
	}
}

func passosSemQuantidade(s string) string {
	l := strings.Split(s, "; ")
	for i, x := range l {
		if strings.HasPrefix(x, "cacar ") {
			l[i] = x[:strings.LastIndex(x, " ")]
		}
	}
	return strings.Join(l, "; ")
}

func passosSemQuantidadeSe(s string, sim bool) string {
	if sim {
		return passosSemQuantidade(s)
	}
	return s
}

// A sequência observada em produção, com os três contratos aceitos.
func TestRotaDoRelato145(t *testing.T) {
	w := novoMundo(t)
	p := cenarioDeRota(w, "Relato")
	emMissao(w, p, "moinho", "Pedra picada", 0)
	p.D.Cofre["hulha"], p.D.Cofre["barra_ferro"], p.D.Cofre["seda"] = 190, 80, 315
	p.D.Contratos = []Contrato{
		{ID: 169, Quadro: "pouso", Tamanho: 1, Tipo: TipoEntregar, Alvo: "hulha", Quantidade: 65, Ouro: 10, Pericia: PericiaMineracao, Aceito: true},
		{ID: 181, Quadro: "vila", Tamanho: 1, Tipo: "cacar", Alvo: "goblin", Quantidade: 25, Ouro: 10, Pericia: PericiaCombate, Aceito: true},
		{ID: 186, Quadro: "atalaia", Tamanho: 1, Tipo: TipoEntregar, Alvo: "seda", Quantidade: 160, Ouro: 10, Pericia: PericiaCombate, Aceito: true},
	}
	q := w.mundo.Contratos.Quadro(p, "moinho")
	capitulo := q.Missao
	r := rotaDe(w, p)
	if n := strings.Count(passosDaRota(r), "entregar_contratos moinho"); n != 2 {
		t.Fatalf("esperava 2 entregas no Moinho, veio %d: %s", n, passosDaRota(r))
	}
	p.D.Equipado[SlotArma] = "espada_aco"
	executarPlanoDaRota(t, w, p, r)
	if q.Missao != capitulo+1 || p.D.Cofre["picareta_aco"] != 1 || len(p.D.Contratos) != 0 {
		t.Fatalf("capítulo %d→%d, picaretas %d, contratos abertos %d", capitulo, q.Missao, p.D.Cofre["picareta_aco"], len(p.D.Contratos))
	}
}

// seguirRota aplica o efeito de cada passo sem andar pelo mapa e devolve quantas entregas saíram em vão.
func seguirRota(t *testing.T, w *ambiente, p *Jogador, r Rota) (vaos int) {
	t.Helper()
	k := w.mundo.Contratos
	vezes := func(tipo, alvo string, n int) {
		for i := 0; i < n; i++ {
			k.Registrar(p, tipo, alvo)
		}
	}
	for _, s := range r.Passos {
		switch s.Acao {
		case "coletar":
			p.D.Mochila[RECURSOS[*s.Alvo].Item] += *s.Quantidade
		case "fabricar":
			for i, n := range RECEITAS[*s.Item].Ingredientes {
				if k.tem(p, i) < n**s.Quantidade {
					t.Fatalf("falta %s para o passo: %s", i, passosDaRota(r))
				}
				k.tomar(p, i, n**s.Quantidade)
			}
			p.D.Mochila[*s.Item] += *s.Quantidade
			vezes("fabricar", *s.Item, *s.Quantidade)
		case "cacar":
			for _, x := range CRIATURAS[*s.Alvo].Saque {
				p.D.Mochila[x.Item] += int(math.Floor(float64(*s.Quantidade) * x.Chance * float64(x.Min+x.Max) / 2))
			}
			vezes("cacar", *s.Alvo, *s.Quantidade)
		case "ir":
			vezes("visitar", *s.Alvo, 1)
		case "desafio":
			vezes(TipoDesafio, *s.Alvo, 1)
		case "entregar_contratos":
			quadro := "vila"
			if s.Alvo != nil {
				quadro = *s.Alvo
			}
			if k.Entregar(p, quadro) == 0 {
				vaos++
			}
		}
	}
	return vaos
}

// estadoDaRota resume o que as entregas produziram.
func estadoDaRota(w *ambiente, p *Jogador) string {
	var b strings.Builder
	for _, id := range QUADROS {
		q := w.mundo.Contratos.Quadro(p, id)
		if q.Missao >= len(Historias[id].Missoes) {
			continue
		}
		fmt.Fprintf(&b, "%s=%d/", id, q.Missao)
		if q.Etapa != nil {
			fmt.Fprintf(&b, "%d ", q.Etapa.N)
		}
	}
	itens := []string{}
	for k := range ITENS {
		if n := p.D.Mochila[k] + p.D.Cofre[k]; n != 0 {
			itens = append(itens, fmt.Sprintf("%s:%d", k, n))
		}
	}
	sort.Strings(itens)
	fmt.Fprintf(&b, "ouro=%d contratos=%d %s", p.D.Ouro, len(p.D.Contratos), strings.Join(itens, ","))
	return b.String()
}

// Todas as missões, de cada etapa, com estoques variados e contratos disputando o mesmo material.
func TestRotaNuncaRepeteEntrega(t *testing.T) {
	w := novoMundo(t)
	p := cenarioDeRota(w, "Varredura")
	casos, falhas := 0, 0
	estoques := []string{"nada", "tudo", "falta um no fim", "so a primeira", "metade", "dobro"}
	contratos := []string{"nenhum", "mesmo quadro", "outro quadro", "cacada"}
	for qi, quadro := range QUADROS {
		for mi, missao := range Historias[quadro].Missoes {
			for etapa := 0; etapa <= len(missao.Etapas); etapa++ {
				for _, estoque := range estoques {
					for _, contrato := range contratos {
						cenario := fmt.Sprintf("%s/%s etapa %d, estoque %s, contrato %s", quadro, missao.Nome, etapa, estoque, contrato)
						preparar := func() {
							for _, id := range QUADROS {
								q := w.mundo.Contratos.Quadro(p, id)
								q.Missao, q.Etapa, q.Confianca = len(Historias[id].Missoes), nil, 0
							}
							q := w.mundo.Contratos.Quadro(p, quadro)
							q.Missao, q.Etapa = mi, &EtapaQuadro{N: etapa, Regra: REGRA_DESAFIOS}
							p.D.Ouro, p.D.Contratos = 0, []Contrato{}
							p.D.ContratosHoje, p.D.ContratosGrandesHoje = 0, 0
							p.D.Mochila, p.D.Cofre = map[string]int{}, map[string]int{}
							entregas := []Etapa{}
							for i := etapa; i < len(missao.Etapas); i++ {
								if missao.Etapas[i].Tipo == TipoEntregar {
									entregas = append(entregas, missao.Etapas[i])
								}
							}
							for i, e := range entregas {
								n := 0
								switch estoque {
								case "tudo":
									n = e.Quantidade
								case "falta um no fim":
									n = e.Quantidade
									if i == len(entregas)-1 {
										n--
									}
								case "so a primeira":
									if i == 0 {
										n = e.Quantidade
									}
								case "metade":
									n = e.Quantidade / 2
								case "dobro":
									n = 2 * e.Quantidade
								}
								p.D.Cofre[e.Alvo] += n
							}
							c := Contrato{ID: 1, Quadro: quadro, Tamanho: 1, Tipo: TipoEntregar, Quantidade: 7, Ouro: 10, Pericia: PericiaColeta, Aceito: true}
							if len(entregas) > 0 {
								c.Alvo = entregas[len(entregas)-1].Alvo
							} else {
								c.Alvo = "seda"
							}
							switch contrato {
							case "nenhum":
								return
							case "outro quadro":
								c.Quadro = QUADROS[(qi+1)%len(QUADROS)]
							case "cacada":
								c.Tipo, c.Alvo, c.Quantidade = "cacar", "rato", 2
							}
							p.D.Contratos = []Contrato{c}
						}
						preparar()
						r := rotaDe(w, p)
						for i := 1; i < len(r.Passos); i++ {
							a := r.Passos[i]
							if a.Acao == "entregar_contratos" && reflect.DeepEqual(a, r.Passos[i-1]) {
								falhas++
								if falhas <= 5 {
									t.Errorf("%s: entrega repetida: %s", cenario, passosDaRota(r))
								}
								break
							}
						}
						// Um contrato em outro quadro que pede o mesmo material é caso à parte: a rota o reserva, mas
						// quem entrega primeiro leva. Ali só vale a regra de não repetir a entrega em seguida.
						if vaos := seguirRota(t, w, p, r); vaos > 0 && contrato != "outro quadro" {
							falhas++
							if falhas <= 5 {
								t.Errorf("%s: %d entrega(s) em vão: %s", cenario, vaos, passosDaRota(r))
							}
						}
						t.Logf("RESULTADO %s => %s", cenario, estadoDaRota(w, p))
						casos++
					}
				}
			}
		}
	}
	if falhas > 0 {
		t.Errorf("%d falhas em %d casos", falhas, casos)
	}
	t.Logf("%d casos", casos)
}
