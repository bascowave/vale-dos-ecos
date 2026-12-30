// Prévia: o que um plano exige, quanto demora e o que deve render, antes de começar. É a mesma conferência de
// IniciarPlano; aqui ela só não começa nada. E a pausa segura: levar o personagem a um lugar seguro e aí parar.
package jogo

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
	plano, erros, avisos, conf := m.ConferirPlano(p, bruto)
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
