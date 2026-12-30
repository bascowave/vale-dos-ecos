package jogo

import (
	"slices"
	"sort"
	"testing"
)

const DIA int64 = 24 * 3_600_000

func doQuadro(p *Jogador, id string) []*Contrato {
	var out []*Contrato
	for i := range p.D.Contratos {
		if p.D.Contratos[i].Quadro == id {
			out = append(out, &p.D.Contratos[i])
		}
	}
	return out
}

func contratoPorID(p *Jogador, id int64) *Contrato {
	for i := range p.D.Contratos {
		if p.D.Contratos[i].ID == id {
			return &p.D.Contratos[i]
		}
	}
	return nil
}

func contratoTeste(mudar ...func(*Contrato)) Contrato {
	c := Contrato{ID: 99, Quadro: "vila", Tamanho: 0, Tipo: "entregar", Alvo: "lambari", Quantidade: 5, Feito: 0, Ouro: 40, XP: 20, Pericia: PericiaPesca, Aceito: true}
	for _, f := range mudar {
		f(&c)
	}
	return c
}

func mestreContratos(t *testing.T, p *Jogador) {
	t.Helper()
	for k := range p.D.XP {
		p.D.XP[k] = XpDoNivel(NIVEL_MAXIMO)
	}
}

func TestContratosTresPorQuadroUmDeCadaTamanho(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Ana")
	if got := len(doQuadro(p, "vila")); got != 3 {
		t.Errorf("vila: %d contratos", got)
	}
	if got := len(doQuadro(p, "moinho")); got != 3 {
		t.Errorf("moinho: %d contratos", got)
	}
	if got := len(doQuadro(p, "salina")); got != 0 {
		t.Errorf("salina: %d contratos", got)
	}
	for i := range p.D.Contratos {
		c := &p.D.Contratos[i]
		f, err := FonteDoPedido(c.Tipo, c.Alvo)
		if err != nil {
			t.Fatalf("fonte do pedido %s/%s: %v", c.Tipo, c.Alvo, err)
		}
		min := float64(c.Quantidade) * Esforco(c.Tipo, c.Alvo) / 60
		if f.Nivel > w.mundo.Nivel(p, f.Pericia)+2 {
			t.Errorf("%s exige nível %d e o jogador tem %d", c.Alvo, f.Nivel, w.mundo.Nivel(p, f.Pericia))
		}
		if c.Ouro <= 0 || c.XP <= 0 {
			t.Errorf("%s sem pagamento: ouro %d xp %d", c.Alvo, c.Ouro, c.XP)
		}
		mt := float64(MINUTOS_TAMANHO[c.Tamanho])
		if !(min > mt*0.75 && min < mt*1.25) {
			t.Errorf("%s ×%d: %.1f min fora do tamanho %d", c.Alvo, c.Quantidade, min, c.Tamanho)
		}
	}
	mestreContratos(t, p)
	w.mundo.Contratos.Renovar(p)
	for _, id := range QUADROS {
		l := doQuadro(p, id)
		tamanhos := make([]int, 0, len(l))
		tipos := map[string]bool{}
		for _, c := range l {
			tamanhos = append(tamanhos, c.Tamanho)
			tipos[c.Tipo+c.Alvo] = true
		}
		sort.Ints(tamanhos)
		if !slices.Equal(tamanhos, []int{0, 1, 2}) {
			t.Errorf("%s: tamanhos %v", id, tamanhos)
		}
		if len(tipos) != 3 {
			t.Errorf("%s: pedidos repetidos", id)
		}
	}
}

func TestContratosCumprirDesistirOuSubirNaoTrazOutroNoDia(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Caio")
	k := w.mundo.Contratos
	vila := doQuadro(p, "vila")
	if len(vila) != 3 {
		t.Fatalf("vila: %d contratos", len(vila))
	}
	ida, idb, idc := vila[0].ID, vila[1].ID, vila[2].ID
	if !k.Aceitar(p, ida).Ok {
		t.Error("aceitar a")
	}
	if !k.Aceitar(p, idb).Ok {
		t.Error("aceitar b")
	}
	if !k.Desistir(p, idb).Ok {
		t.Error("desistir b")
	}
	ca := contratoPorID(p, ida)
	ca.Feito = ca.Quantidade
	p.D.Mochila = map[string]int{ca.Alvo: ca.Quantidade}
	if n := k.Entregar(p, "vila"); n != 1 {
		t.Errorf("entregar: %d", n)
	}
	w.mundo.GanharXp(p, PericiaCombate, XpDoNivel(8))
	k.Renovar(p)
	ids := []int64{}
	for _, q := range doQuadro(p, "vila") {
		ids = append(ids, q.ID)
	}
	if !slices.Equal(ids, []int64{idc}) {
		t.Errorf("depois de cumprir e subir, restam %v (esperava [%d])", ids, idc)
	}
	if !k.Aceitar(p, idc).Ok {
		t.Error("aceitar c")
	}
	w.mundo.Agora += DIA
	k.Renovar(p)
	if got := len(doQuadro(p, "vila")); got != 4 {
		t.Errorf("no dia seguinte: %d contratos", got)
	}
	if contratoPorID(p, idc) == nil {
		t.Error("o aceito fica")
	}
}

func TestContratosSoTresAceitosESoValeDepoisDeAceitar(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Davi")
	k := w.mundo.Contratos
	l := append([]Contrato{}, p.D.Contratos...)
	p.D.Mochila = map[string]int{l[0].Alvo: 9999}
	if k.Entregar(p, l[0].Quadro) != 0 {
		t.Error("sem aceitar não entrega")
	}
	for _, c := range l[:3] {
		if !k.Aceitar(p, c.ID).Ok {
			t.Errorf("aceitar %d", c.ID)
		}
	}
	if k.Aceitar(p, l[0].ID).Ok {
		t.Error("já aceito não aceita de novo")
	}
	if k.Aceitar(p, l[3].ID).Ok {
		t.Error("quarto contrato não cabe")
	}
	if k.Desistir(p, l[3].ID).Ok {
		t.Error("não aceito não desiste")
	}
	x := contratoTeste(func(c *Contrato) {
		c.ID = 500
		c.Tipo = "cacar"
		c.Alvo = "rato"
		c.Quantidade = 2
		c.Aceito = false
	})
	p.D.Contratos = append(p.D.Contratos, x)
	xp := &p.D.Contratos[len(p.D.Contratos)-1]
	k.Registrar(p, "cacar", "rato")
	if xp.Feito != 0 {
		t.Errorf("sem aceitar feito=%d", xp.Feito)
	}
	xp.Aceito = true
	for n := 0; n < 5; n++ {
		k.Registrar(p, "cacar", "rato")
	}
	if xp.Feito != 2 {
		t.Errorf("feito deveria parar em 2: %d", xp.Feito)
	}
}

// Issue 26: o aviso de "nada pronto" só sai quando nada foi entregue, e a recompensa é única.
func TestEntregarContratosAvisaSoQuandoNadaFoiEntregue(t *testing.T) {
	const aviso = "Nada pronto para entregar neste quadro."
	for _, c := range []struct {
		nome, quadro string
		alvo         *string
		pronto       bool
		etapa        bool
	}{
		{"quadro explícito", "moinho", ptrStr("moinho"), true, false},
		{"quadro padrão", "vila", nil, true, false},
		{"vila explícita", "vila", ptrStr("vila"), true, false},
		{"nada pronto", "moinho", ptrStr("moinho"), false, false},
		{"etapa intermediária de missão", "porteira", ptrStr("porteira"), false, true},
	} {
		t.Run(c.nome, func(t *testing.T) {
			w := novoMundo(t)
			p := w.jogador("Olga")
			w.mundo.Conectar(p)
			mestreContratos(t, p)
			p.D.Contratos = nil
			if c.pronto {
				p.D.Contratos = []Contrato{contratoTeste(func(x *Contrato) { x.Quadro = c.quadro })}
				p.D.Mochila = map[string]int{"lambari": 10}
			}
			var q *Quadro
			if c.etapa {
				q = w.mundo.Contratos.Quadro(p, c.quadro)
				achou := false
				for i, mi := range Historias[c.quadro].Missoes {
					if len(mi.Etapas) > 1 && mi.Etapas[0].Tipo == "entregar" {
						q.Missao, q.Confianca, achou = i, 99, true
						p.D.Mochila = map[string]int{mi.Etapas[0].Alvo: mi.Etapas[0].Quantidade}
						break
					}
				}
				if !achou {
					t.Fatal("sem missão de várias etapas começando por entrega")
				}
				enc := w.mundo.Contratos.Encarregado(c.quadro)
				porEntidade(w.mundo, p, enc.X, enc.Y)
				if r := w.mundo.Contratos.AceitarMissao(p, c.quadro); !r.Ok {
					t.Fatal(r.Erro)
				}
			}
			ouro := p.D.Ouro
			w.mundo.IniciarPlano(p, plano([]Passo{{Acao: "entregar_contratos", Alvo: c.alvo}}), "agente")
			w.avancar(300, func() bool { return p.D.Plano == nil })
			if p.D.Plano != nil {
				t.Fatal("o plano não terminou")
			}
			avisos := 0
			for _, e := range p.Eventos {
				if e.Texto == aviso {
					avisos++
				}
			}
			querAvisos, querOuro := 1, ouro
			if c.pronto {
				querAvisos, querOuro = 0, ouro+40
				if p.D.Mochila["lambari"] != 5 {
					t.Errorf("lambari na mochila: %d", p.D.Mochila["lambari"])
				}
			}
			if c.etapa {
				querAvisos = 0
				if q.Etapa == nil || q.Etapa.N != 1 {
					t.Errorf("a etapa não avançou: %+v", q.Etapa)
				}
			}
			if avisos != querAvisos {
				t.Errorf("avisos: %d, esperado %d", avisos, querAvisos)
			}
			if p.D.Ouro != querOuro {
				t.Errorf("ouro: %d, esperado %d", p.D.Ouro, querOuro)
			}
		})
	}
}

func TestContratosRotinaJuntaEntregaRecebeEConfia(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Olga")
	w.mundo.Conectar(p)
	p.D.Contratos = append(p.D.Contratos, contratoTeste(func(c *Contrato) { c.Quadro = "moinho" }))
	w.mundo.IniciarPlano(p, plano([]Passo{
		{Acao: "coletar", Alvo: ptrStr("lambari"), Quantidade: ptrInt(5)},
		{Acao: "entregar_contratos"},
	}), "agente")
	w.avancar(300, func() bool { return p.D.Plano == nil })
	if p.D.Mochila["lambari"] != 5 {
		t.Errorf("a vila não recebe o que é do moinho: %d", p.D.Mochila["lambari"])
	}
	w.mundo.IniciarPlano(p, plano([]Passo{
		{Acao: "entregar_contratos", Alvo: ptrStr("Moinho Velho")},
	}), "agente")
	w.avancar(120, func() bool { return p.D.Plano == nil })
	matchRE(t, ultimo(p, "plano"), "concluído")
	if p.D.Ouro < 55 {
		t.Errorf("ouro: %d", p.D.Ouro)
	}
	if _, ok := p.D.Mochila["lambari"]; ok {
		t.Error("lambari deveria ter sido entregue")
	}
	encontrou := false
	for _, c := range p.D.Contratos {
		if c.ID == 99 {
			encontrou = true
		}
	}
	if encontrou {
		t.Error("contrato 99 deveria ter sido entregue")
	}
	q := p.D.Quadros["moinho"]
	if q == nil || q.Confianca != ConfiancaDoContrato(0) {
		t.Errorf("confiança do moinho: %+v", q)
	}
	if p.D.Historia == nil || p.D.Historia.Contratos != 1 {
		t.Errorf("história.contratos: %+v", p.D.Historia)
	}
}

func TestContratosSistemaAntigoSaiSemMexerNoResto(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Eva")
	id := p.D.ID
	p.D.Contratos = []Contrato{{
		ID: 99, Tipo: "entregar", Alvo: "lambari", Quantidade: 5,
		Ouro: 40, XP: 20, Pericia: PericiaPesca,
	}}
	p.D.Quadros = nil
	p.D.Ouro = 77
	if err := w.banco.Salvar(p.D.ID, p.D); err != nil {
		t.Fatal(err)
	}
	delete(w.mundo.Jogadores, id)
	q := w.mundo.Entrar(id)
	if q == nil {
		t.Fatal("reentrar")
	}
	for _, c := range q.D.Contratos {
		if c.ID == 99 {
			t.Error("contrato do sistema antigo ficou")
		}
	}
	if q.D.Ouro != 77 {
		t.Errorf("ouro: %d", q.D.Ouro)
	}
	if got := len(doQuadro(q, "vila")); got != 3 {
		t.Errorf("vila: %d contratos", got)
	}
}

func TestMissoesTodoQuadroTemHistoriaValida(t *testing.T) {
	idsH := make([]string, 0, len(Historias))
	for id := range Historias {
		idsH = append(idsH, id)
	}
	idsQ := append([]string{}, QUADROS...)
	sort.Strings(idsH)
	sort.Strings(idsQ)
	if !igualStrings(idsH, idsQ) {
		t.Errorf("quadros com história %v != quadros %v", idsH, idsQ)
	}
	vilarejoPorID := map[string]Vilarejo{}
	for _, v := range VILAREJOS {
		vilarejoPorID[v.ID] = v
	}
	for _, v := range VILAREJOS {
		if Historias[v.ID].Quem != v.Quem {
			t.Errorf("%s: quem %q != %q", v.ID, Historias[v.ID].Quem, v.Quem)
		}
	}
	for id, h := range Historias {
		for _, m := range h.Missoes {
			onde := id + ": " + m.Nome
			for n, e := range m.Etapas {
				if e.Tipo == TipoFabricar {
					if n+1 >= len(m.Etapas) || m.Etapas[n+1].Quantidade != e.Quantidade {
						t.Errorf("%s: fabricar sem entregar da mesma quantidade depois", onde)
					}
				}
			}
			if m.Abertura == "" || m.Fim == "" || len(m.Etapas) == 0 {
				t.Errorf("%s: missão incompleta", onde)
			}
			for _, e := range m.Etapas {
				if e.Texto == "" || e.Quantidade <= 0 {
					t.Errorf("%s: etapa sem texto ou quantidade", onde)
				}
				ok := false
				switch e.Tipo {
				case TipoCacar:
					_, ok = CRIATURAS[e.Alvo]
				case TipoDizer:
					ok = CRIATURAS[e.Alvo].Chefe
				case TipoVisitar, TipoEscutar:
					for _, l := range LUGARES {
						if l.ID == e.Alvo {
							ok = true
						}
					}
				case TipoFabricar:
					_, ok = RECEITAS[e.Alvo]
				case TipoDesafio:
					_, ok = DESAFIOS[e.Alvo]
				default:
					it := ITENS[e.Alvo]
					ok = it.Tipo == "recurso" || it.Tipo == "material"
				}
				if !ok {
					t.Errorf("%s: etapa %s de %q não existe", onde, e.Tipo, e.Alvo)
				}
			}
			for k := range m.Itens {
				if _, ok := ITENS[k]; !ok {
					t.Errorf("%s: prêmio inexistente %s", onde, k)
				}
			}
			if PremioDaMissao(m).Ouro <= 0 {
				t.Errorf("%s: missão sem ouro", onde)
			}
			for _, n := range ExigenciaDaMissao(m) {
				if n > NIVEL_MAXIMO {
					t.Errorf("%s: exigência acima do nível máximo: %d", onde, n)
				}
			}
		}
	}
}

// Cedro, peixe-lua e lírio são o mesmo degrau: com o cedro dois níveis acima, a história parava à espera de Corte.
func TestCedroNoMesmoDegrauDaPescaEDaColeta(t *testing.T) {
	cedro, peixe, lirio := RECURSOS["arvore_cedro"].Nivel, RECURSOS["cardume_lua"].Nivel, RECURSOS["lirio"].Nivel
	if cedro != peixe || cedro != lirio {
		t.Errorf("cedro %d, peixe-lua %d, lírio %d", cedro, peixe, lirio)
	}
}

// A Farinha para longe pede Pesca e Coleta 19 de uma vez. A Galeria do norte, que vem antes, já pede a Coleta:
// assim há um capítulo entre um treino e o outro.
func TestGaleriaDoNorteDivideOTreinoDaFarinhaParaLonge(t *testing.T) {
	galeria, farinha := ExigenciaDaMissao(Historias["ladeira"].Missoes[3]), ExigenciaDaMissao(Historias["moinho"].Missoes[5])
	if galeria[PericiaColeta] != farinha[PericiaColeta] || galeria[PericiaPesca] != 0 || farinha[PericiaPesca] == 0 {
		t.Errorf("galeria %v, farinha %v", galeria, farinha)
	}
}

// Entre a Pesca 19 da Farinha para longe e a 26 da lagoa não há peixe novo: Os que subiram fica no meio do treino.
func TestOsQueSubiramFicaNoMeioDoTreinoDePesca(t *testing.T) {
	pesca := func(id string, n int) int { return ExigenciaDaMissao(Historias[id].Missoes[n])[PericiaPesca] }
	antes, meio, depois := pesca("moinho", 5), pesca("porteira", 5), pesca("salina", 2)
	if antes >= meio || meio >= depois {
		t.Errorf("Pesca %d, %d, %d", antes, meio, depois)
	}
}

// Os dois lados da cerca já pede treino de Corte. O de Ofício, para o aço, fica com a Pedra picada.
func TestOsDoisLadosDaCercaNaoPedeOTreinoDoAco(t *testing.T) {
	cerca, pedra := ExigenciaDaMissao(Historias["porteira"].Missoes[4]), ExigenciaDaMissao(Historias["moinho"].Missoes[3])
	if cerca[PericiaOficio] >= pedra[PericiaOficio] {
		t.Errorf("cerca %v, pedra picada %v", cerca, pedra)
	}
}

func TestMissoesEtapasEmOrdemPremioUmaVezEProximoCapitulo(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Fábio")
	k := w.mundo.Contratos
	q := p.D.Quadros["moinho"]
	k.Registrar(p, "cacar", "rato")
	if q.Etapa != nil {
		t.Error("sem missão aceita não há etapa")
	}
	if enc := k.Encarregado("moinho"); enc != nil {
		porEntidade(w.mundo, p, enc.X, enc.Y)
	}
	if !k.AceitarMissao(p, "moinho").Ok {
		t.Error("aceitar missão")
	}
	if k.AceitarMissao(p, "moinho").Ok {
		t.Error("missão repetida")
	}
	if k.AceitarMissao(p, "nada").Ok {
		t.Error("quadro inexistente")
	}
	etapas := Historias["moinho"].Missoes[0].Etapas
	ratos, madeira := etapas[0].Quantidade, etapas[1].Quantidade
	p.D.Cofre["madeira_pinho"] = madeira
	if k.Entregar(p, "moinho") != 0 {
		t.Error("a madeira é a segunda etapa")
	}
	for n := 0; n < ratos; n++ {
		k.Registrar(p, "cacar", "rato")
	}
	if q.Etapa == nil || q.Etapa.N != 1 {
		t.Errorf("etapa: %+v", q.Etapa)
	}
	matchRE(t, Observar(w.mundo, p), "PRONTA")
	ouro := p.D.Ouro
	k.Entregar(p, "moinho")
	if q.Missao != 1 {
		t.Errorf("missão: %d", q.Missao)
	}
	if q.Etapa != nil {
		t.Error("etapa deveria ter fechado")
	}
	if p.D.Cofre["madeira_pinho"] != 0 {
		t.Error("madeira entregue")
	}
	if p.D.Cofre["pao"] != 12 {
		t.Errorf("prêmio pao: %d", p.D.Cofre["pao"])
	}
	if p.D.Ouro != ouro+PremioDaMissao(Historias["moinho"].Missoes[0]).Ouro {
		t.Errorf("ouro: %d", p.D.Ouro)
	}
	if p.D.Historia == nil || p.D.Historia.Missoes != 1 {
		t.Errorf("história.missoes: %+v", p.D.Historia)
	}
	mestreContratos(t, p)
	matchRE(t, k.Trava(p, "moinho"), "Confiança")
	q.Confianca = CONFIANCA[1].Pontos
	if k.Trava(p, "moinho") != "" {
		t.Errorf("trava: %s", k.Trava(p, "moinho"))
	}
	matchRE(t, VerQuadros(w.mundo, p), "No mesmo compasso")
}

func TestMissoesIrAoLugarEFabricarContamPelaRotina(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Gil")
	w.mundo.Conectar(p)
	mestreContratos(t, p)
	q := p.D.Quadros["vila"]
	barras := Historias["vila"].Missoes[2].Etapas[1].Quantidade
	q.Missao = 2
	q.Confianca = 99
	if enc := w.mundo.Contratos.Encarregado("vila"); enc != nil {
		porEntidade(w.mundo, p, enc.X, enc.Y)
	}
	if !w.mundo.Contratos.AceitarMissao(p, "vila").Ok {
		t.Error("aceitar missão")
	}
	p.D.Vida = float64(w.mundo.VidaMaxima(p))
	p.D.Cofre = map[string]int{"minerio_lua": 2 * barras, "madeira_carvalho": barras, "flor_noturna": 70}
	p.D.Equipado = map[Slot]string{SlotArma: "espada_lua", SlotArmadura: "cota_lua"}
	p.D.Mochila = map[string]int{"dourado_assado": 20}
	w.mundo.IniciarPlano(p, plano([]Passo{
		{Acao: "ir", Alvo: ptrStr("minas")},
		{Acao: "fabricar", Item: ptrStr("barra_lua"), Quantidade: ptrInt(barras)},
		{Acao: "entregar_contratos"},
		{Acao: "desafio", Alvo: ptrStr("surdo")},
		{Acao: "entregar_contratos"},
	}), "agente")
	w.avancar(1500, func() bool { return p.D.Plano == nil })
	matchRE(t, ultimo(p, "plano"), "concluído")
	if q.Missao != 3 {
		t.Errorf("missão: %d", q.Missao)
	}
	if p.D.Cofre["elixir"] != 5 {
		t.Errorf("elixir: %d", p.D.Cofre["elixir"])
	}
	q.Missao = len(Historias["vila"].Missoes)
	if w.mundo.Contratos.AceitarMissao(p, "vila").Ok {
		t.Error("a história acabou")
	}
}

func TestMissoesTodaHistoriaPodeSerTerminadaEmOrdem(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Hugo")
	k := w.mundo.Contratos
	mestreContratos(t, p)
	for _, id := range QUADROS {
		q := p.D.Quadros[id]
		if q == nil {
			t.Fatalf("%s sem quadro", id)
		}
		q.Confianca = 99
		if enc := k.Encarregado(id); enc != nil {
			porEntidade(w.mundo, p, enc.X, enc.Y)
		}
		for _, m := range Historias[id].Missoes {
			if !k.AceitarMissao(p, id).Ok {
				t.Errorf("%s: aceitar %s", id, m.Nome)
			}
			for _, e := range m.Etapas {
				if e.Tipo == TipoEntregar {
					p.D.Cofre[e.Alvo] += e.Quantidade
					k.Entregar(p, id)
				} else {
					for n := 0; n < e.Quantidade; n++ {
						k.Registrar(p, e.Tipo, e.Alvo)
					}
				}
			}
			k.Entregar(p, id)
		}
		if p.D.Quadros[id].Missao != len(Historias[id].Missoes) {
			t.Errorf("%s: missão %d de %d", id, p.D.Quadros[id].Missao, len(Historias[id].Missoes))
		}
	}
}
