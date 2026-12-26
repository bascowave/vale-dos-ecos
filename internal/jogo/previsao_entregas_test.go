package jogo

import (
	"encoding/json"
	"strings"
	"testing"
)

// Issue 35: a conferência segue o que cada entrega consome, em vez de tratar toda entrega como desconhecida.

func aceito(quadro, tipo, alvo string, n, feito int) Contrato {
	return Contrato{ID: 35, Quadro: quadro, Tipo: tipo, Alvo: alvo, Quantidade: n, Feito: feito, Aceito: true, Pericia: PericiaMineracao}
}

func passoN(acao, nome string, n int) Passo {
	p := Passo{Acao: acao}
	switch acao {
	case "fabricar", "retirar", "depositar":
		p.Item = ptrStr(nome)
	default:
		p.Alvo = ptrStr(nome)
	}
	if n > 0 {
		p.Quantidade = ptrInt(n)
	}
	return p
}

func partidaDeEntrega(cofre map[string]int, contratos ...Contrato) Partida {
	d := partidaBase()
	d.Capacidade = 120
	d.Cofre = cofre
	d.Contratos = contratos
	d.XP[PericiaMineracao], d.XP[PericiaOficio], d.XP[PericiaCombate] = XpDoNivel(30), XpDoNivel(30), XpDoNivel(30)
	return d
}

func textos(l []Conferido) string {
	s := []string{}
	for _, c := range l {
		s = append(s, string(c.Tipo)+": "+c.Texto)
	}
	return strings.Join(s, "\n")
}

func TestPrevisaoContaOEspacoQueAEntregaLibera(t *testing.T) {
	// 1350 já ocupados: 320 + 700 não cabem em 2000 + 120. Cabem depois de entregar 320, mas não só 175.
	passos := []Passo{passoN("coletar", "cobre", 320), passoN("entregar_contratos", "ladeira", 0), passoN("coletar", "cobre", 700), passoN("depositar", "minerio_cobre", 0)}
	const enche = "a mochila e o cofre enchem"
	missao := func(id string, n int) map[string]*Quadro {
		return map[string]*Quadro{id: {Etapa: &EtapaQuadro{N: n, Regra: REGRA_DESAFIOS}}}
	}
	for _, c := range []struct {
		nome      string
		contratos []Contrato
		quadros   map[string]*Quadro
		avisa     bool
	}{
		{"sem contrato", nil, nil, true},
		{"contrato pronto", []Contrato{aceito("ladeira", "entregar", "minerio_cobre", 320, 0)}, nil, false},
		{"contrato de outro quadro", []Contrato{aceito("moinho", "entregar", "minerio_cobre", 320, 0)}, nil, true},
		{"material não alcança", []Contrato{aceito("ladeira", "entregar", "minerio_cobre", 321, 0)}, nil, true},
		{"contrato só oferecido", []Contrato{{Quadro: "ladeira", Tipo: "entregar", Alvo: "minerio_cobre", Quantidade: 320}}, nil, true},
		{"contrato e missão no mesmo quadro", []Contrato{aceito("ladeira", "entregar", "minerio_cobre", 175, 0)}, missao("ladeira", 1), false},
		{"missão em outro quadro não entra", []Contrato{aceito("ladeira", "entregar", "minerio_cobre", 175, 0)}, missao("vila", 0), true},
	} {
		t.Run(c.nome, func(t *testing.T) {
			d := partidaDeEntrega(map[string]int{"madeira_pinho": 1350}, c.contratos...)
			d.Quadros = c.quadros
			antes, _ := json.Marshal(d)
			r := textos(conferirEspaco(plano(passos), d))
			ConferirSequencia(plano(passos), d)
			if strings.Contains(r, enche) != c.avisa {
				t.Errorf("aviso=%v, esperado %v:\n%s", !c.avisa, c.avisa, r)
			}
			if strings.Contains(r, "não inclui") {
				t.Errorf("ressalva sem incerteza:\n%s", r)
			}
			if depois, _ := json.Marshal(d); string(depois) != string(antes) {
				t.Error("a conferência mexeu no estado")
			}
		})
	}
}

func TestPrevisaoRessalvaEntregaIncerta(t *testing.T) {
	// A entrega de ferro só vale depois de visitar o acampamento, o que a conta não garante.
	d := partidaDeEntrega(map[string]int{"minerio_ferro": 1900})
	d.Quadros = map[string]*Quadro{"ladeira": {Missao: 1, Etapa: &EtapaQuadro{N: 1, Regra: REGRA_DESAFIOS}}}
	r := textos(conferirEspaco(plano([]Passo{passoN("entregar_contratos", "ladeira", 0), passoN("coletar", "cobre", 300)}), d))
	if !strings.Contains(r, "enchem com 220 de 300") || !strings.Contains(r, "não inclui o que a entrega do passo 1") {
		t.Errorf("esperava o aviso com ressalva:\n%s", r)
	}
}

func TestEntregaSoTiraAGarantiaDoQuePede(t *testing.T) {
	const falta = "material não garantido"
	barras := aceito("ladeira", "entregar", "barra_cobre", 140, 0)
	for _, c := range []struct {
		nome    string
		cofre   map[string]int
		contr   []Contrato
		quadros map[string]*Quadro
		passos  []Passo
		quer    string // trecho esperado, ou "" se não pode haver aviso de material
	}{
		// O relato: 700 minérios, 38 barras, contrato de 140 barras e mais 80 barras depois.
		{"relato", map[string]int{"minerio_cobre": 700, "barra_cobre": 38}, []Contrato{barras}, nil,
			[]Passo{passoN("fabricar", "barra_cobre", 102), passoN("entregar_contratos", "ladeira", 0), passoN("fabricar", "barra_cobre", 80)}, ""},
		{"a entrega leva o próprio minério", map[string]int{"minerio_cobre": 200}, []Contrato{aceito("ladeira", "entregar", "minerio_cobre", 150, 0)}, nil,
			[]Passo{passoN("entregar_contratos", "ladeira", 0), passoN("fabricar", "barra_cobre", 80)}, "só dá para 25 de 80"},
		{"entrega que não alcança não leva nada", map[string]int{"minerio_cobre": 200}, []Contrato{aceito("ladeira", "entregar", "minerio_cobre", 201, 0)}, nil,
			[]Passo{passoN("entregar_contratos", "ladeira", 0), passoN("fabricar", "barra_cobre", 80)}, ""},
		{"segunda entrega não cobra de novo", map[string]int{"minerio_cobre": 310}, []Contrato{aceito("ladeira", "entregar", "minerio_cobre", 150, 0)}, nil,
			[]Passo{passoN("entregar_contratos", "ladeira", 0), passoN("entregar_contratos", "ladeira", 0), passoN("fabricar", "barra_cobre", 80)}, ""},
		// Vila, capítulo 1: 110 minérios, fabricar 40 barras, entregar 40 barras.
		{"etapas em cadeia", map[string]int{"minerio_cobre": 350}, nil, map[string]*Quadro{"vila": {Etapa: &EtapaQuadro{Regra: REGRA_DESAFIOS}}},
			[]Passo{{Acao: "entregar_contratos"}, passoN("fabricar", "barra_cobre", 40), {Acao: "entregar_contratos"}, passoN("fabricar", "barra_cobre", 80)}, ""},
		// Ladeira, capítulo 1: caçar 50 gosmas e então entregar 145 minérios. Os abates podem vir no caminho.
		{"etapa que depende de caça", map[string]int{"minerio_cobre": 200}, nil, map[string]*Quadro{"ladeira": {Etapa: &EtapaQuadro{Regra: REGRA_DESAFIOS}}},
			[]Passo{passoN("entregar_contratos", "ladeira", 0), passoN("fabricar", "barra_cobre", 80)}, falta},
	} {
		t.Run(c.nome, func(t *testing.T) {
			d := partidaDeEntrega(c.cofre, c.contr...)
			d.Quadros = c.quadros
			r := textos(ConferirSequencia(plano(c.passos), d))
			if c.quer == "" && (strings.Contains(r, falta) || strings.Contains(r, "só dá para") || strings.Contains(r, "não haverá")) || !strings.Contains(r, c.quer) {
				t.Errorf("esperava %q:\n%s", c.quer, r)
			}
		})
	}
}

// O modelo da conferência tem de dar o mesmo resultado que a entrega de verdade.
func TestPrevisaoDeEntregaIgualAoJogo(t *testing.T) {
	for id, h := range Historias {
		for i, m := range h.Missoes {
			w := novoMundo(t)
			p := w.jogador("Par")
			k := w.mundo.Contratos
			p.D.Contratos = nil
			q := k.Quadro(p, id)
			q.Missao, q.Etapa = i, &EtapaQuadro{Regra: REGRA_DESAFIOS}
			p.D.Cofre = map[string]int{}
			for _, e := range m.Etapas {
				if e.Tipo == TipoEntregar {
					p.D.Cofre[e.Alvo] += e.Quantidade + 7
				}
			}
			tr := novoTrabalho(Partida{Quadros: p.D.Quadros})
			cofre := map[string]int{}
			for k, n := range p.D.Cofre {
				cofre[k] = n
			}
			tem := func(i string, n int) bool { return cofre[i] >= n }
			s := estoque{certo: tem, talvez: tem,
				tirar: func(i string, n int, certo bool) {
					if certo {
						tirarDe(cofre, i, n)
					}
				},
				premiar: func(itens map[string]int, certo bool) {
					if certo {
						for i, n := range itens {
							cofre[i] += n
						}
					}
				}}
			for _, e := range m.Etapas {
				if e.Tipo != TipoEntregar {
					for range e.Quantidade {
						k.Registrar(p, e.Tipo, e.Alvo)
					}
					tr.registrar(e.Tipo, e.Alvo, e.Quantidade)
				}
				k.Entregar(p, id)
				tr.entregar(id, s)
			}
			real, _ := json.Marshal(p.D.Cofre)
			prev, _ := json.Marshal(cofre)
			if string(real) != string(prev) || q.Etapa != nil || tr.tem() {
				t.Errorf("%s %d: jogo %s, conferência %s", id, i+1, real, prev)
			}
		}
	}
}

// A rotina do relato, jogada até o fim: a conferência não prevê a parada e ela não acontece.
func TestRotinaDoRelatoTerminaSemAvisoFalso(t *testing.T) {
	w := novoMundo(t)
	p := comoNoRelato(w, "Relato")
	p.D.Contratos = []Contrato{aceito("ladeira", "entregar", "minerio_cobre", 60, 0)}
	p.D.Cofre["madeira_pinho"] = ESPACOS_COFRE - 60
	conf := rodar(t, w, p, 7200, plano([]Passo{
		passoN("coletar", "cobre", 60), passoN("entregar_contratos", "ladeira", 0), passoN("coletar", "cobre", 180),
	}))
	if strings.Contains(textos(conf), "enchem") {
		t.Errorf("aviso falso:\n%s", textos(conf))
	}
	if n := p.D.Mochila["minerio_cobre"] + p.D.Cofre["minerio_cobre"]; n != 180 {
		t.Errorf("minério: %d; %s", n, fimDe(p))
	}
	matchRE(t, fimDe(p), "plano_concluido")
}
