// Os eventos em palavras e dados para os agentes. A tela recebe os mesmos fatos por rede.go.
package jogo

import (
	"fmt"
	"strings"
)

func formatarItensMapa(l map[string]int) string {
	partes := make([]string, 0, len(l))
	for _, k := range chavesOrdenadas(l) {
		partes = append(partes, fmt.Sprintf("%d× %s", l[k], ITENS[k].Nome))
	}
	return strings.Join(partes, ", ")
}

func formatarFaixa(f [2]int) string {
	if f[0] == f[1] {
		return fmt.Sprintf("%d", f[0])
	}
	return fmt.Sprintf("%d a %d", f[0], f[1])
}

func estadoTextoEvento(m *Mundo, v VistaOcorrencia) string {
	c := MODELOS[v.Modelo]
	if v.Estado == EstadoEventoAtiva {
		ate := int64(0)
		if v.Ate != nil {
			ate = *v.Ate - m.Agora
		}
		fech := ""
		if v.Fechada {
			fech = ", inscrição fechada"
		}
		return fmt.Sprintf("em luta, fase %d de %d (%s), resta %s%s", v.Fase+1, len(c.Fases), c.Fases[v.Fase].Nome, TempoCurto(ate), fech)
	}
	if v.Estado == EstadoEventoAberta {
		if v.Comeca != nil {
			return fmt.Sprintf("aberto, reunindo gente: a luta começa em %s e ninguém ataca antes", TempoCurto(max64i(0, *v.Comeca-m.Agora)))
		}
		return "aberto, esperando gente na área"
	}
	return fmt.Sprintf("abre em %s", TempoCurto(v.Inicio-m.Agora))
}

// LinhaDeEventos gera o resumo de uma linha incluído no fim de observar.
func LinhaDeEventos(m *Mundo, p *Jogador) string {
	partes := []string{}
	for _, v := range m.Eventos.Vista() {
		c := MODELOS[v.Modelo]
		ins := ""
		if m.Eventos.Inscrito(v.ID, p.D.ID) {
			ins = " (você está inscrito)"
		}
		partes = append(partes, fmt.Sprintf("%s %s%s", c.Nome, estadoTextoEvento(m, v), ins))
	}
	return "Eventos (ferramenta eventos): " + strings.Join(partes, "; ") + "."
}

// DadosCalendario devolve o calendário estruturado para agentes.
func DadosCalendario(m *Mundo, p *Jogador) map[string]any {
	nivel := m.Nivel(p, PericiaCombate)
	eventos := []map[string]any{}
	for _, v := range m.Eventos.Vista() {
		c := MODELOS[v.Modelo]
		abreSeg := jsRound(float64(v.Inicio-m.Agora) / 1000)
		if abreSeg < 0 {
			abreSeg = 0
		}
		var fase, objetivo, restaSeg, comecaSeg any
		if v.Comeca != nil {
			comecaSeg = max(0, jsRound(float64(*v.Comeca-m.Agora)/1000))
		}
		inscrito := m.Eventos.Inscrito(v.ID, p.D.ID)
		if v.Estado == EstadoEventoAtiva {
			fase = c.Fases[v.Fase].Nome
			objetivo = c.Fases[v.Fase].Objetivo
			if v.Ate != nil {
				rs := jsRound(float64(*v.Ate-m.Agora) / 1000)
				if rs < 0 {
					rs = 0
				}
				restaSeg = rs
			}
		}
		eventos = append(eventos, map[string]any{
			"evento":              v.Modelo,
			"nome":                c.Nome,
			"categoria":           c.Categoria,
			"lugar":               c.Lugar,
			"x":                   c.X,
			"y":                   c.Y,
			"estado":              v.Estado,
			"abre_em":             v.Inicio,
			"abre_em_segundos":    abreSeg,
			"fase":                fase,
			"objetivo":            objetivo,
			"resta_segundos":      restaSeg,
			"luta_em_segundos":    comecaSeg,
			"entrada_fechada":     v.Fechada,
			"inscritos":           v.Inscritos,
			"combate_minimo":      c.Minimo,
			"combate_recomendado": c.Recomendado,
			"pode_entrar":         nivel >= c.Minimo && (!v.Fechada || inscrito),
			"inscrito":            inscrito,
		})
	}
	return map[string]any{"agora": m.Agora, "eventos": eventos}
}

// ResumirCalendario formata o calendário de eventos em texto.
func ResumirCalendario(m *Mundo, p *Jogador) string {
	linhas := []string{}
	for _, v := range m.Eventos.Vista() {
		c := MODELOS[v.Modelo]
		ins := ""
		if m.Eventos.Inscrito(v.ID, p.D.ID) {
			ins = ", você entre eles"
		}
		obj := ""
		if v.Estado == EstadoEventoAtiva {
			obj = " Objetivo: " + c.Fases[v.Fase].Objetivo
		}
		linhas = append(linhas, fmt.Sprintf("%s: %s, %s (%d,%d), %s. Combate %d+, recomendado %d a %d. %d inscrito(s)%s.%s",
			v.Modelo, c.Nome, c.Lugar, c.X, c.Y, estadoTextoEvento(m, v), c.Minimo, c.Recomendado[0], c.Recomendado[1], v.Inscritos, ins, obj))
	}
	linhas = append(linhas, `Para participar: executar_plano com {"acao":"evento","alvo":"<id>","segundos":<quanto esperar abrir>}. O passo inscreve, espera, vai até lá e luta. Leve comida e prefira guardar o que for valioso antes.`)
	return strings.Join(linhas, "\n")
}

// DadosDetalhe devolve os dados completos de um modelo de evento.
func DadosDetalhe(id ModeloId) map[string]any {
	cat := CatalogoEventos()[id]
	return map[string]any{
		"evento":      id,
		"nome":        cat.Nome,
		"categoria":   cat.Categoria,
		"lugar":       cat.Lugar,
		"resumo":      cat.Resumo,
		"x":           cat.X,
		"y":           cat.Y,
		"raio":        cat.Raio,
		"minimo":      cat.Minimo,
		"recomendado": cat.Recomendado,
		"limite":      cat.Limite,
		"fases":       cat.Fases,
		"pontos":      cat.Pontos,
		"premio":      cat.Premio,
	}
}

// ResumirDetalhe explica fases, objetivos e prêmios de um evento.
func ResumirDetalhe(id ModeloId) string {
	c := MODELOS[id]
	t := c.Premio
	itensTxt := []string{}
	for _, k := range chavesOrdenadas(t.Itens) {
		itensTxt = append(itensTxt, fmt.Sprintf("%s× %s", formatarFaixa(t.Itens[k]), ITENS[k].Nome))
	}
	rarosTxt := []string{}
	for _, r := range t.Raros {
		rarosTxt = append(rarosTxt, fmt.Sprintf("%s (%d%%)", ITENS[r.Item].Nome, jsRound(r.Chance*100)))
	}
	linhas := []string{
		fmt.Sprintf("%s: %s", c.Nome, c.Resumo),
		fmt.Sprintf("Área: %d casas em volta de (%d,%d). Dura no máximo %s. Combate %d+, recomendado %d a %d; acima disso, os inimigos crescem com o nível do time.", c.Raio, c.X, c.Y, TempoCurto(c.Limite), c.Minimo, c.Recomendado[0], c.Recomendado[1]),
		fmt.Sprintf("Entrada: a luta só começa %s depois que a primeira pessoa inscrita chega à área; até lá, ninguém ataca. Inscrição nova fecha quando o chefe passa da metade da vida; quem se inscreveu antes pode chegar até o fim.", TempoCurto(c.Reunir)),
		"Fases:",
	}
	for i, f := range c.Fases {
		linhas = append(linhas, fmt.Sprintf("%d. %s: %s", i+1, f.Nome, f.Objetivo))
	}
	linhas = append(linhas,
		fmt.Sprintf("Prêmio de cada participante: %d de experiência, %s de ouro, %d fragmento(s) de eco, %s; chance de %s. Paga até %d vitórias por dia (depois disso, você ainda pode participar para ajudar e melhorar seus pontos na semana); a experiência diminui para quem está muito acima do nível.",
			t.XP, formatarFaixa(t.Ouro), t.Fragmentos, strings.Join(itensTxt, ", "), strings.Join(rarosTxt, ", "), VITORIAS_INTEIRAS),
		fmt.Sprintf("Vale %d pontos de eco, até 20%% a mais pela contribuição; contam as 3 melhores participações de cada tipo por semana.", c.Pontos),
		"Prêmio e pontos pedem contribuição de pelo menos um quarto da parte justa e presença em boa parte da luta. O prêmio é seu: ninguém disputa saque.",
	)
	return strings.Join(linhas, "\n")
}

// DadosRankingEventos prepara o ranking de eventos estruturado (sem expor o id da conta).
func DadosRankingEventos(m *Mundo, p *Jogador, f FiltroEco) map[string]any {
	return FormatarDadosRankingEventos(m.Eventos.Ranking(f, nil), p.D.ID, f)
}

// FormatarDadosRankingEventos formata uma lista já classificada (ex.: vinda do cache) sem tocar no mundo.
func FormatarDadosRankingEventos(l []Colocado, contaID int64, f FiltroEco) map[string]any {
	publica := func(c Colocado) map[string]any {
		return map[string]any{
			"nome":          c.Nome,
			"pontos":        c.Pontos,
			"participacoes": c.Participacoes,
			"nivel":         c.Nivel,
			"faixa":         c.Faixa,
			"posicao":       c.Posicao,
			"modo":          MODOS_ECO[c.Modo],
		}
	}
	linhas := make([]map[string]any, 0, 20)
	var voce any
	for i, c := range l {
		if i < 20 {
			linhas = append(linhas, publica(c))
		}
		if c.Conta == contaID {
			voce = publica(c)
		}
	}
	modoTxt := "todos"
	if f.Modo != "" {
		modoTxt = MODOS_ECO[f.Modo]
	}
	faixaTxt := "todas"
	if f.Faixa != "" {
		faixaTxt = FAIXAS[f.Faixa].Nome
	}
	return map[string]any{
		"modo":   modoTxt,
		"faixa":  faixaTxt,
		"total":  len(l),
		"linhas": linhas,
		"voce":   voce,
	}
}

// ResumirRankingEventos formata o ranking semanal em texto.
func ResumirRankingEventos(d map[string]any) string {
	linhas := []string{fmt.Sprintf("Contribuição da semana (modo: %s; faixa: %s):", d["modo"], d["faixa"])}
	lista, _ := d["linhas"].([]map[string]any)
	if len(lista) == 0 {
		linhas = append(linhas, "Ninguém pontuou ainda.")
	} else {
		for _, l := range lista {
			linhas = append(linhas, fmt.Sprintf("%v. %v: %v pontos, %v participação(ões), %v", l["posicao"], l["nome"], l["pontos"], l["participacoes"], l["modo"]))
		}
	}
	if v, ok := d["voce"].(map[string]any); ok && v != nil {
		linhas = append(linhas, fmt.Sprintf("Você: %vº, %v pontos.", v["posicao"], v["pontos"]))
	} else {
		linhas = append(linhas, "Você ainda não pontuou nesta lista.")
	}
	return strings.Join(linhas, "\n")
}

// ResumirResultadosEventos formata o resumo pessoal de eventos do jogador.
func ResumirResultadosEventos(m *Mundo, p *Jogador) string {
	return ResumirPessoalEventos(m.Eventos.Pessoal(p), m.Agora)
}

// ResumirPessoalEventos formata um PessoalEventos já coletado (ex.: fora de m.mu).
func ResumirPessoalEventos(r PessoalEventos, agora int64) string {
	pontosMetas := make([]string, len(METAS))
	for i, mt := range METAS {
		pontosMetas[i] = fmt.Sprintf("%d", mt.Pontos)
	}
	linhas := []string{
		fmt.Sprintf("Semana: %d pontos de eco; metas em %s. Vira em %s.", r.Semana.Pontos, strings.Join(pontosMetas, ", "), TempoCurto(r.Semana.Termina-agora)),
	}
	for _, mt := range r.Semana.Metas {
		feita := ""
		if mt.Feita {
			feita = " (alcançada)"
		}
		linhas = append(linhas, fmt.Sprintf("- %d pontos: %s%s", mt.Pontos, mt.Premio, feita))
	}
	linhas = append(linhas, fmt.Sprintf("Fragmentos de eco: %d. Trocas, com o passo {\"acao\":\"trocar\",\"alvo\":\"<id>\"}:", r.Fragmentos))
	for _, t := range r.Trocas {
		extra := ""
		if t.Ouro > 0 {
			extra += fmt.Sprintf(", %d de ouro", t.Ouro)
		}
		if len(t.Itens) > 0 {
			extra += ", " + formatarItensMapa(t.Itens)
		}
		status := " (pode trocar)"
		if t.Trava != "" {
			status = " (" + t.Trava + ")"
		}
		linhas = append(linhas, fmt.Sprintf("- %s: %s, %d fragmentos%s%s", t.ID, t.Nome, t.Fragmentos, extra, status))
	}
	if len(r.Caixa) > 0 {
		linhas = append(linhas, "Esperando espaço no cofre:")
		for _, c := range r.Caixa {
			linhas = append(linhas, fmt.Sprintf("- %s: %s", c.Nome, formatarItensMapa(c.Itens)))
		}
	}
	linhas = append(linhas, "Últimos eventos:")
	if len(r.Resultados) == 0 {
		linhas = append(linhas, "- nenhum ainda")
	} else {
		for _, x := range r.Resultados {
			premio := ""
			if x.Premio != "" {
				premio = ". Prêmio: " + x.Premio
			}
			min := ""
			if !x.Elegivel {
				min = ". Abaixo do mínimo para prêmio"
			}
			motivo := ""
			if x.Motivo != "" {
				motivo = " (" + strings.TrimSuffix(x.Motivo, ".") + ")"
			}
			if x.Estado == string(EstadoEventoCancelada) {
				linhas = append(linhas, fmt.Sprintf("- %s, cancelada%s: sem pontos nem prêmio, %d queda(s). Id %s", x.Nome, motivo, x.Mortes, x.ID))
				continue
			}
			linhas = append(linhas, fmt.Sprintf("- %s, %s%s: contribuição %d%% da parte justa, %d pontos, %s, %d queda(s)%s%s",
				x.Nome, x.Estado, motivo, x.Contribuicao, x.Pontos, x.Modo, x.Mortes, premio, min))
		}
	}
	return strings.Join(linhas, "\n")
}
