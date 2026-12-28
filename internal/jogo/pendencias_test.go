package jogo

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// O caso relatado: contrato #114, 450 de ferro, em sete idas ao quadro.
func contrato114() Contrato {
	return Contrato{ID: 114, Quadro: "vila", Tamanho: 2, Tipo: TipoEntregar, Alvo: "minerio_ferro", Quantidade: 450, Ouro: 900, XP: 700, Pericia: PericiaMineracao, Aceito: true}
}

func comContratos(w *ambiente, p *Jogador, l ...Contrato) {
	mestrePericias(p)
	p.Conexoes = 1
	p.D.Vida = float64(w.mundo.VidaMaxima(p))
	p.D.Contratos = l
	p.D.Mochila = map[string]int{}
	p.D.Cofre = map[string]int{}
	enc := w.mundo.Contratos.Encarregado("vila")
	porEntidade(w.mundo, p, enc.X, enc.Y)
}

func bulk() Passo { return Passo{Acao: "entregar_contratos"} }

func esperar1() Passo { return Passo{Acao: "esperar", Segundos: ptrInt(1)} }

// jogarComChegadas roda o plano e põe material na mochila quando cada passo começa: faz o papel da coleta.
func jogarComChegadas(t *testing.T, w *ambiente, p *Jogador, pl Plano, chegadas map[int]map[string]int) string {
	t.Helper()
	p.Eventos = nil
	for k, n := range chegadas[0] {
		p.D.Mochila[k] += n
	}
	r := w.mundo.IniciarPlano(p, pl, "agente")
	exigir(t, r.Ok, r.Erro)
	return seguirComChegadas(t, w, p, chegadas)
}

func seguirComChegadas(t *testing.T, w *ambiente, p *Jogador, chegadas map[int]map[string]int) string {
	t.Helper()
	visto := 0
	w.avancar(600, func() bool {
		if p.D.Plano == nil {
			return true
		}
		if i := p.D.Plano.Volta*len(p.D.Plano.Plano.Passos) + p.D.Plano.Indice; i != visto {
			visto = i
			for k, n := range chegadas[i] {
				p.D.Mochila[k] += n
			}
		}
		return false
	})
	exigir(t, p.D.Plano == nil, "o plano não terminou")
	return ultimo(p, "plano")
}

func textoDosEventos(p *Jogador) string {
	s := []string{}
	for _, e := range p.Eventos {
		s = append(s, e.Texto)
	}
	return strings.Join(s, "\n")
}

// seteParciais intercala uma espera (onde o material chega) e uma entrega, como coleta e entrega no relato.
func seteParciais(quantos ...int) (Plano, map[int]map[string]int) {
	passos, chegadas := []Passo{}, map[int]map[string]int{}
	for _, n := range quantos {
		chegadas[len(passos)] = map[string]int{"minerio_ferro": n}
		passos = append(passos, esperar1(), parcial(114))
	}
	return plano(passos), chegadas
}

func TestSeteParciaisQueCompletamNaoDeixamPendencia(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Sete")
	comContratos(w, p, contrato114())
	ouro := p.D.Ouro
	pl, chegadas := seteParciais(47, 68, 68, 68, 68, 68, 63)
	fim := jogarComChegadas(t, w, p, pl, chegadas)
	exigir(t, fim == "Plano concluído.", fim)
	s := textoDosEventos(p)
	exigir(t, strings.Count(s, "Contrato cumprido: +900 de ouro") == 1 && p.D.Ouro == ouro+900, s, p.D.Ouro)
	// O diário do que aconteceu em cada entrega fica como estava.
	for _, n := range []int{47, 115, 183, 251, 319, 387} {
		exigir(t, strings.Contains(s, fmt.Sprintf("Contrato #114 com %d de 450", n)), n, s)
	}
	exigir(t, contratoPorID(p, 114) == nil && p.D.Mochila["minerio_ferro"] == 0, p.D.Mochila)
}

func TestSeteParciaisEmAbertoMostramSoOFinal(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Falta")
	comContratos(w, p, contrato114())
	ouro := p.D.Ouro
	pl, chegadas := seteParciais(47, 68, 68, 68, 68, 68, 0) // a última ida chega sem nada
	fim := jogarComChegadas(t, w, p, pl, chegadas)
	exigir(t, fim == "Plano concluído. Ficou pendente: passo 14, contrato #114 em aberto, com 387 de 450 entregues e sem pagamento até completar.", fim)
	exigir(t, strings.Contains(textoDosEventos(p), "ele segue com 387 de 450"), textoDosEventos(p))
	exigir(t, p.D.Ouro == ouro && contratoPorID(p, 114).Entregue == 387, p.D.Ouro)
}

func TestPendenciasDeContratosIndependentes(t *testing.T) {
	outro := contrato114()
	outro.ID, outro.Alvo, outro.Quantidade, outro.Ouro = 115, "minerio_cobre", 100, 50
	passos := []Passo{parcial(114), parcial(115), esperar1(), parcial(114), parcial(115)}
	inicio := map[string]int{"minerio_ferro": 50, "minerio_cobre": 10}
	for nome, c := range map[string]struct {
		chegou map[string]int
		quer   string
	}{
		"um completa e o outro fica": {map[string]int{"minerio_ferro": 400, "minerio_cobre": 5},
			" Ficou pendente: passo 5, contrato #115 em aberto, com 15 de 100 entregues e sem pagamento até completar."},
		"os dois ficam": {map[string]int{"minerio_ferro": 1, "minerio_cobre": 5},
			" Ficou pendente: passo 4, contrato #114 em aberto, com 51 de 450 entregues e sem pagamento até completar. passo 5, contrato #115 em aberto, com 15 de 100 entregues e sem pagamento até completar."},
		"os dois completam": {map[string]int{"minerio_ferro": 400, "minerio_cobre": 90}, ""},
	} {
		t.Run(nome, func(t *testing.T) {
			w := novoMundo(t)
			p := w.jogador("Duo")
			comContratos(w, p, contrato114(), outro)
			fim := jogarComChegadas(t, w, p, plano(passos), map[int]map[string]int{0: inicio, 2: c.chegou})
			exigir(t, fim == "Plano concluído."+c.quer, fim)
		})
	}
}

func TestEntregarContratosQuitaPendenciasAnteriores(t *testing.T) {
	outro := contrato114()
	outro.ID, outro.Alvo = 115, "minerio_cobre"
	w := novoMundo(t)
	p := w.jogador("Massa")
	comContratos(w, p, contrato114(), outro)
	ouro := p.D.Ouro
	// O passo 1 cita os dois contratos numa anotação só; o 4 completa apenas o #114.
	fim := jogarComChegadas(t, w, p, plano([]Passo{bulk(), parcial(114), esperar1(), bulk()}),
		map[int]map[string]int{1: {"minerio_ferro": 47}, 2: {"minerio_ferro": 403, "minerio_cobre": 3}})
	exigir(t, fim == "Plano concluído. Ficou pendente: passo 1, nada foi entregue: contrato #115 em 3 de 450 (3 seus, que o passo entregar_parcial pode levar já).", fim)
	exigir(t, p.D.Ouro == ouro+900 && contratoPorID(p, 114) == nil && contratoPorID(p, 115) != nil, p.D.Ouro)
}

// O passo em massa sem nada pronto e o parcial falam do mesmo contrato: sai uma linha só.
func TestMassaEParcialDoMesmoContratoSaemUmaVez(t *testing.T) {
	for _, passos := range [][]Passo{{bulk(), parcial(114), bulk()}, {parcial(114), bulk()}, {bulk(), parcial(114)}} {
		w := novoMundo(t)
		p := w.jogador("Uma")
		comContratos(w, p, contrato114())
		fim := jogarComChegadas(t, w, p, plano(passos), map[int]map[string]int{0: {"minerio_ferro": 47}})
		exigir(t, strings.Count(fim, "#114") == 1 && strings.Contains(fim, "com 47 de 450 entregues"), fim)
	}
}

func TestPendenciaNaRepeticao(t *testing.T) {
	outro, terceiro := contrato114(), contrato114()
	outro.ID, outro.Alvo = 115, "minerio_cobre"
	terceiro.ID, terceiro.Alvo = 116, "madeira_carvalho"
	w := novoMundo(t)
	p := w.jogador("Volta")
	comContratos(w, p, contrato114(), outro, terceiro)
	ouro := p.D.Ouro
	pl := plano([]Passo{parcial(116), bulk()})
	pl.Repetir = 2
	// A segunda volta paga o #114; o #115 segue aberto, mas "nada foi entregue" já não vale.
	fim := jogarComChegadas(t, w, p, pl, map[int]map[string]int{0: {"madeira_carvalho": 4}, 2: {"minerio_ferro": 450, "madeira_carvalho": 6}})
	exigir(t, fim == "Plano concluído. Ficou pendente: passo 1, contrato #116 em aberto, com 10 de 450 entregues e sem pagamento até completar. passo 2, contrato #115 em 0 de 450.", fim)
	exigir(t, p.D.Ouro == ouro+900, p.D.Ouro)
}

// Uma ordem breve completa o contrato com o plano interrompido: ao voltar, ele não repete a pendência.
func TestOrdemBreveQuitaPendenciaDoPlanoInterrompido(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Breve")
	comContratos(w, p, contrato114())
	p.D.Mochila["minerio_ferro"] = 47
	r := w.mundo.IniciarPlano(p, plano([]Passo{parcial(114), {Acao: "esperar", Segundos: ptrInt(20)}}), "agente")
	exigir(t, r.Ok, r.Erro)
	w.avancar(100, func() bool { return p.D.Plano.Indice == 1 })
	exigir(t, p.D.Plano.Pendencias[0] != "", p.D.Plano)
	p.D.Mochila["minerio_ferro"] = 403
	r = w.mundo.IniciarPlano(p, plano([]Passo{parcial(114)}), "agente", true)
	exigir(t, r.Ok, r.Erro)
	fim := seguirComChegadas(t, w, p, nil)
	exigir(t, fim == "Plano concluído." && contratoPorID(p, 114) == nil, fim)
}

func TestAvisoDoCofreConviveComContratoPago(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Cofre")
	comContratos(w, p, contrato114())
	p.D.Cofre["tora"] = ESPACOS_COFRE
	fim := jogarComChegadas(t, w, p, plano([]Passo{parcial(114), {Acao: "depositar"}, esperar1(), parcial(114)}),
		map[int]map[string]int{0: {"minerio_ferro": 47}, 1: {"minerio_cobre": 5}, 2: {"minerio_ferro": 403}})
	exigir(t, strings.HasPrefix(fim, "Plano concluído. Ficou pendente: passo 2, o cofre lotou (2000) e ficou na mochila: 5") && !strings.Contains(fim, "contrato"), fim)
}

// Plano salvo pela versão anterior, no meio do caminho: só tem o mapa por passo. O reinício não traz a pendência de volta.
func TestPendenciaSalvaPelaVersaoAnterior(t *testing.T) {
	banco, err := Abrir(":memory:")
	exigir(t, err == nil, err)
	defer banco.Fechar()
	verPendenciaSalva(t, banco)
}

func TestPostgresPendenciaSalvaPelaVersaoAnterior(t *testing.T) {
	banco, _ := abrirPostgresTeste(t, false)
	verPendenciaSalva(t, banco)
}

func verPendenciaSalva(t *testing.T, banco *Banco) {
	w := novoMundoEm(t, banco)
	p := w.jogador("Antiga")
	x := contrato114()
	x.Entregue = 115
	comContratos(w, p, x)
	p.D.Mochila["minerio_ferro"] = 335
	r := w.mundo.IniciarPlano(p, plano([]Passo{bulk(), parcial(114), parcial(114), esperar1(), parcial(114)}), "agente")
	exigir(t, r.Ok, r.Erro)
	p.D.Plano.Indice = 3
	exigir(t, json.Unmarshal([]byte(`{
		"0":"nada foi entregue: contrato #114 em 0 de 450.",
		"1":"contrato #114 em aberto, com 47 de 450 entregues e sem pagamento até completar.",
		"2":"contrato #114 em aberto, com 115 de 450 entregues e sem pagamento até completar."}`), &p.D.Plano.Pendencias) == nil, "json")
	MarcarDBSujo(p)
	w.mundo.SalvarTudo()
	ouro := p.D.Ouro

	w2 := novoMundoEm(t, banco)
	p = w2.mundo.Entrar(p.D.ID)
	p.Conexoes = 1
	exigir(t, p.D.Plano != nil && len(p.D.Plano.Pendencias) == 3 && p.D.Plano.Indice == 3, p.D.Plano)
	p.D.Plano.Situacao = "rodando"
	fim := seguirComChegadas(t, w2, p, nil)
	exigir(t, fim == "Plano concluído." && p.D.Ouro == ouro+900, fim, p.D.Ouro)
}
