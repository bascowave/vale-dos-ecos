// O que as entregas de um plano consomem e devolvem, seguido passo a passo sem tocar no personagem.
// As regras são as de Contratos.Entregar e Contratos.Registrar; aqui só entra o que o plano garante.
package jogo

// trabalho é a cópia dos contratos aceitos e das missões em curso que a conferência faz avançar.
type trabalho struct {
	contratos []Contrato
	quadros   map[string]*Quadro
	incertos  map[int64]bool // contratos que receberam uma parte que a conferência não sabe medir
}

func novoTrabalho(d Partida) *trabalho {
	t := &trabalho{quadros: map[string]*Quadro{}, incertos: map[int64]bool{}}
	for _, c := range d.Contratos {
		if c.Aceito {
			t.contratos = append(t.contratos, c)
		}
	}
	for id, q := range d.Quadros {
		if q == nil || q.Etapa == nil {
			continue
		}
		copia, etapa := *q, *q.Etapa
		copia.Etapa = &etapa
		t.quadros[id] = &copia
	}
	return t
}

// tem diz se há algum contrato aceito ou missão em curso.
func (t *trabalho) tem() bool {
	return len(t.contratos) > 0 || len(t.quadros) > 0
}

// etapa é a etapa em curso num quadro; false se falta só concluir, ou se não há missão.
func (t *trabalho) etapa(id string) (Etapa, bool) {
	q := t.quadros[id]
	if q == nil {
		return Etapa{}, false
	}
	m, ok := MissaoAtual(id, q)
	if !ok || q.Etapa.N < 0 || q.Etapa.N >= len(m.Etapas) {
		return Etapa{}, false
	}
	return m.Etapas[q.Etapa.N], true
}

func (t *trabalho) avancar(id string) {
	e := t.quadros[id].Etapa
	e.N, e.Feito = e.N+1, 0
}

// registrar conta o que um passo do plano faz por si: abates pedidos, peças feitas e desafios.
func (t *trabalho) registrar(tipo, alvo string, n int) {
	if tipo == TipoCacar {
		for i := range t.contratos {
			if x := &t.contratos[i]; x.Tipo == TipoCacar && x.Alvo == alvo {
				x.Feito = minInt(x.Quantidade, x.Feito+n)
			}
		}
	}
	for id, q := range t.quadros {
		for resta := n; resta > 0; {
			e, ok := t.etapa(id)
			if !ok || e.Tipo != tipo || e.Alvo != alvo {
				break
			}
			leva := minInt(resta, e.Quantidade-q.Etapa.Feito)
			q.Etapa.Feito += leva
			resta -= leva
			if q.Etapa.Feito >= e.Quantidade {
				t.avancar(id)
			}
		}
	}
}

// registrarPasso conta o que um passo rende para o que está aceito, supondo que ele termine: se não terminar, o plano para.
func (t *trabalho) registrarPasso(p Passo) {
	n := 1
	if p.Quantidade != nil {
		n = *p.Quantidade
	}
	switch p.Acao {
	case "cacar":
		t.registrar(TipoCacar, alvoTexto(p), n)
	case "fabricar":
		t.registrar(TipoFabricar, itemTextoID(p), n)
	case "desafio":
		t.registrar(TipoDesafio, alvoTexto(p), 1)
	}
}

// estoque é como cada conferência conta os itens na hora de entregar.
type estoque struct {
	certo   func(item string, n int) bool // já há n com certeza
	talvez  func(item string, n int) bool // pode haver n, com sorte ou ajuda
	tirar   func(item string, n int, certo bool)
	premiar func(itens map[string]int, certo bool)
}

// entregar faz a entrega num quadro. Devolve true se alguma coisa ali depende do que acontecer no caminho.
func (t *trabalho) entregar(id string, s estoque) bool {
	incerta := false
	ficam := make([]Contrato, 0, len(t.contratos))
	for _, x := range t.contratos {
		switch {
		case x.Quadro != id:
			ficam = append(ficam, x)
		case x.Tipo != TipoEntregar:
			if x.Feito < x.Quantidade {
				ficam = append(ficam, x)
			}
		case !t.incertos[x.ID] && s.certo(x.Alvo, x.Falta()):
			s.tirar(x.Alvo, x.Falta(), true)
		default:
			if t.incertos[x.ID] || s.talvez(x.Alvo, x.Falta()) {
				s.tirar(x.Alvo, x.Falta(), false)
				incerta = true
			}
			ficam = append(ficam, x)
		}
	}
	t.contratos = ficam

	q := t.quadros[id]
	if q == nil {
		return incerta
	}
	m, ok := MissaoAtual(id, q)
	if !ok {
		return incerta
	}
	// Enquanto for certo, a missão avança de verdade. Depois da primeira etapa incerta, só se marca o que ela pode levar.
	certo := true
	for n := maxInt(0, q.Etapa.N); n < len(m.Etapas); n++ {
		e := m.Etapas[n]
		if e.Tipo == TipoEntregar {
			if certo && s.certo(e.Alvo, e.Quantidade) {
				s.tirar(e.Alvo, e.Quantidade, true)
				t.avancar(id)
				continue
			}
			if !s.talvez(e.Alvo, e.Quantidade) {
				return incerta
			}
			s.tirar(e.Alvo, e.Quantidade, false)
			certo, incerta = false, true
			continue
		}
		// Peça e desafio só saem de um passo do plano: se nada antes era incerto, a conta deles é exata.
		if certo && (e.Tipo == TipoFabricar || e.Tipo == TipoDesafio) {
			return incerta
		}
		if e.Tipo == TipoDizer { // só o jogador diz: nada depois disso sai de um plano
			return incerta
		}
		certo = false // abates e visitas também acontecem no caminho
	}
	s.premiar(m.Itens, certo)
	if certo {
		delete(t.quadros, id)
		return incerta
	}
	return true
}

// parcial leva ao contrato entre min e max unidades, até completar. Quem completou com certeza sai da lista.
func (t *trabalho) parcial(id int64, min, max int) {
	for i := range t.contratos {
		x := &t.contratos[i]
		if x.ID != id {
			continue
		}
		falta := x.Falta()
		min, max = minInt(min, falta), minInt(max, falta)
		x.Entregue += min
		if min < max {
			t.incertos[id] = true
		}
		if x.Falta() == 0 {
			t.contratos = append(t.contratos[:i], t.contratos[i+1:]...)
		}
		return
	}
}

func quadroDoPasso(p Passo) string {
	if a := alvoTexto(p); a != "" {
		return a
	}
	return "vila"
}
