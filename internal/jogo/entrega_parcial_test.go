package jogo

import (
	"encoding/json"
	"strings"
	"testing"
)

// O caso relatado: contrato #120 da Porteira, 450 de carvalho, com 110 em mãos.
func contrato120() Contrato {
	return Contrato{ID: 120, Quadro: "porteira", Tamanho: 2, Tipo: TipoEntregar, Alvo: "madeira_carvalho", Quantidade: 450, Ouro: 900, XP: 700, Pericia: PericiaCorte, Aceito: true}
}

func parcial(id int64) Passo { return Passo{Acao: "entregar_parcial", Contrato: &id} }

// jogarAteOFim executa um plano até o fim, pelo mesmo caminho do jogador, e devolve o que ele leu.
func jogarAteOFim(t *testing.T, w *ambiente, p *Jogador, passos ...Passo) string {
	t.Helper()
	p.Eventos = nil
	r := w.mundo.IniciarPlano(p, plano(passos), "agente")
	exigir(t, r.Ok, r.Erro)
	w.avancar(400, func() bool { return p.D.Plano == nil })
	exigir(t, p.D.Plano == nil, "o plano não terminou")
	s := []string{}
	for _, e := range p.Eventos {
		s = append(s, e.Texto)
	}
	return strings.Join(s, "\n")
}

func comContrato120(w *ambiente, p *Jogador) {
	mestrePericias(p)
	p.Conexoes = 1 // sem plano e sem conexão, o personagem sai do mundo
	p.D.Vida = float64(w.mundo.VidaMaxima(p))
	p.D.Contratos = []Contrato{contrato120()}
	p.D.Mochila = map[string]int{"madeira_carvalho": 70, "pao": 10}
	p.D.Cofre = map[string]int{"madeira_carvalho": 40, "minerio_cobre": 5}
	enc := w.mundo.Contratos.Encarregado("porteira")
	porEntidade(w.mundo, p, enc.X, enc.Y)
}

func mestrePericias(p *Jogador) {
	for k := range p.D.XP {
		p.D.XP[k] = XpDoNivel(30)
	}
}

func verParcialEmBanco(t *testing.T, banco *Banco) {
	w := novoMundoEm(t, banco)
	p := w.jogador("Basco")
	comContrato120(w, p)
	k := w.mundo.Contratos
	ouro, xp, conf := p.D.Ouro, p.D.XP[PericiaCorte], k.Quadro(p, "porteira").Confianca
	exigir(t, k.Disponivel(p, p.D.Contratos[0]) == 110 && k.Feito(p, p.D.Contratos[0]) == 110 && p.D.Contratos[0].Entregue == 0, "antes")
	intacto := func(p *Jogador, onde string) {
		t.Helper()
		exigir(t, p.D.Ouro == ouro && p.D.XP[PericiaCorte] == xp && k.Quadro(p, "porteira").Confianca == conf, onde, "pagou antes de completar")
	}

	// A entrega em massa segue como era: não leva o que está pela metade, e agora diz isso.
	s := jogarAteOFim(t, w, p, Passo{Acao: "entregar_contratos", Alvo: ptrStr("porteira")})
	exigir(t, p.D.Mochila["madeira_carvalho"] == 70 && p.D.Cofre["madeira_carvalho"] == 40 && p.D.Contratos[0].Entregue == 0, "o bulk mexeu")
	exigir(t, strings.Contains(s, "Nada pronto") && strings.Contains(s, "nada foi entregue: contrato #120 em 110 de 450"), s)

	antes := w.mundo.Capacidade(p)
	s = jogarAteOFim(t, w, p, parcial(120))
	x := &p.D.Contratos[0]
	exigir(t, x.Entregue == 110 && x.Falta() == 340 && k.Disponivel(p, *x) == 0 && k.Feito(p, *x) == 110, x)
	exigir(t, p.D.Mochila["madeira_carvalho"] == 0 && p.D.Cofre["madeira_carvalho"] == 0 && p.D.Mochila["pao"] == 10 && p.D.Cofre["minerio_cobre"] == 5, p.D.Mochila, p.D.Cofre)
	exigir(t, Contar(p.D.Mochila) == 10 && w.mundo.Capacidade(p) == antes, "espaço liberado")
	exigir(t, strings.Contains(s, "Entrega parcial: 110×") && strings.Contains(s, "contrato #120 em aberto, com 110 de 450"), s)
	intacto(p, "parcial")

	// Repetir sem material não debita nem credita.
	s = jogarAteOFim(t, w, p, parcial(120), parcial(120))
	exigir(t, p.D.Contratos[0].Entregue == 110 && strings.Contains(s, "segue com 110 de 450"), s)
	intacto(p, "repetição")

	// Reinício do servidor: tudo volta do banco.
	w.mundo.SalvarTudo()
	w2 := novoMundoEm(t, banco)
	p = w2.mundo.Entrar(p.D.ID)
	p.Conexoes = 1
	k = w2.mundo.Contratos
	exigir(t, p.D.Contratos[0].ID == 120 && p.D.Contratos[0].Entregue == 110 && p.D.Mochila["madeira_carvalho"] == 0, p.D.Contratos)
	intacto(p, "reinício")

	// As últimas 340, com sobra: só sai o que falta, e o pagamento é um só.
	p.D.Mochila["madeira_carvalho"], p.D.Cofre["madeira_carvalho"] = 90, 300
	s = jogarAteOFim(t, w2, p, parcial(120))
	exigir(t, contratoPorID(p, 120) == nil && p.D.Mochila["madeira_carvalho"]+p.D.Cofre["madeira_carvalho"] == 50, p.D.Mochila, p.D.Cofre)
	exigir(t, strings.Count(s, "Contrato cumprido: +900 de ouro") == 1 && !strings.Contains(s, "em aberto"), s)
	pago := func(p *Jogador, onde string) {
		t.Helper()
		exigir(t, p.D.Ouro == ouro+900 && p.D.XP[PericiaCorte] > xp && k.Quadro(p, "porteira").Confianca == conf+ConfiancaDoContrato(2), onde, p.D.Ouro)
	}
	pago(p, "ao completar")

	// Concluído, o número não vale mais, nem agora nem depois de outro reinício.
	levou, completo, erro := k.EntregarParcial(p, 120)
	exigir(t, levou == 0 && !completo && erro != "" && k.Entregar(p, "porteira") == 0, erro)
	w2.mundo.SalvarTudo()
	w3 := novoMundoEm(t, banco)
	p = w3.mundo.Entrar(p.D.ID)
	k = w3.mundo.Contratos
	_, _, erro = k.EntregarParcial(p, 120)
	exigir(t, erro != "" && p.D.Mochila["madeira_carvalho"]+p.D.Cofre["madeira_carvalho"] == 50, erro)
	pago(p, "depois do reinício")
}

func TestEntregaParcialDoRelato(t *testing.T) {
	banco, err := Abrir(":memory:")
	exigir(t, err == nil, err)
	defer banco.Fechar()
	verParcialEmBanco(t, banco)
}

func TestPostgresEntregaParcialDoRelato(t *testing.T) {
	banco, _ := abrirPostgresTeste(t, false)
	verParcialEmBanco(t, banco)
}

// O que falta também sai pelo passo de sempre, que cobra só a diferença.
func TestEntregaEmMassaCompletaOParcial(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Lia")
	comContrato120(w, p)
	k := w.mundo.Contratos
	k.EntregarParcial(p, 120)
	p.D.Cofre["madeira_carvalho"] = 339
	exigir(t, !k.Pronto(p, p.D.Contratos[0]) && k.Entregar(p, "porteira") == 0 && p.D.Cofre["madeira_carvalho"] == 339, "faltava uma")
	p.D.Cofre["madeira_carvalho"] = 345
	ouro := p.D.Ouro
	exigir(t, k.Pronto(p, p.D.Contratos[0]) && k.Entregar(p, "porteira") == 1, "completo")
	exigir(t, p.D.Cofre["madeira_carvalho"] == 5 && p.D.Ouro == ouro+900 && k.Entregar(p, "porteira") == 0 && p.D.Ouro == ouro+900, p.D.Cofre, p.D.Ouro)
}

func TestDesistirDoParcialNaoDevolveNemPaga(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Rui")
	comContrato120(w, p)
	k := w.mundo.Contratos
	k.EntregarParcial(p, 120)
	ouro := p.D.Ouro
	r := k.Desistir(p, 120)
	exigir(t, r.Ok && strings.Contains(r.Valor.(string), "110×") && strings.Contains(r.Valor.(string), "sem pagamento"), r)
	exigir(t, p.D.Ouro == ouro && p.D.Mochila["madeira_carvalho"]+p.D.Cofre["madeira_carvalho"] == 0 && !k.Desistir(p, 120).Ok, "desistir")
}

// Um contrato aceito não vence na virada do dia, e a parte entregue fica com ele.
func TestParcialAtravessaAViradaDoDia(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Nina")
	comContrato120(w, p)
	k := w.mundo.Contratos
	k.EntregarParcial(p, 120)
	w.mundo.Agora += 2 * DIA
	k.Renovar(p)
	x := contratoPorID(p, 120)
	exigir(t, x != nil && x.Entregue == 110 && len(p.D.Contratos) > 1, p.D.Contratos)
}

// Contrato gravado antes desta versão não tem o campo: vale zero e nada mais muda.
func TestContratoAntigoSemEntregue(t *testing.T) {
	b, _ := json.Marshal(contrato120())
	exigir(t, !strings.Contains(string(b), "entregue"), string(b))
	var x Contrato
	exigir(t, json.Unmarshal(b, &x) == nil && x.Entregue == 0 && x.Falta() == 450 && x.Aceito, x)
}

func TestEntregaParcialRecusas(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Teo")
	comContrato120(w, p)
	caca := contratoTeste(func(c *Contrato) { c.ID, c.Tipo, c.Alvo = 7, "cacar", "rato" })
	oferta := contrato120()
	oferta.ID, oferta.Aceito = 8, false
	p.D.Contratos = append(p.D.Contratos, caca, oferta)
	for id, quer := range map[int64]string{7: "de caça", 8: "não tem o contrato #8", 99: "não tem o contrato #99"} {
		levou, completo, erro := w.mundo.Contratos.EntregarParcial(p, id)
		exigir(t, levou == 0 && !completo && strings.Contains(erro, quer), id, erro)
		s := ""
		if _, erros, _, _ := w.mundo.ConferirPlano(p, plano([]Passo{parcial(id)})); len(erros) == 1 {
			s = erros[0]
		}
		exigir(t, strings.Contains(s, quer), id, s)
	}
	exigir(t, p.D.Mochila["madeira_carvalho"] == 70, p.D.Mochila)
	sem := parcial(1)
	sem.Contrato = nil
	com := parcial(120)
	com.Quantidade = ptrInt(50)
	for _, passo := range []Passo{sem, com} {
		_, erros, _ := PrepararPlano(plano([]Passo{passo}), func(Pericia) int { return 30 })
		exigir(t, len(erros) == 1, erros)
	}
}

// A conferência conhece o que o passo tira e o que falta depois dele.
func TestPrevisaoDaEntregaParcial(t *testing.T) {
	x := aceito("ladeira", "entregar", "minerio_cobre", 450, 0)
	depois := func(n int, passos ...Passo) string {
		return textos(ConferirSequencia(plano(append([]Passo{parcial(35)}, passos...)), partidaDeEntrega(map[string]int{"minerio_cobre": n}, x)))
	}
	retirar := passoN("retirar", "minerio_cobre", 5)
	exigir(t, depois(110) == "", depois(110))
	exigir(t, strings.Contains(depois(0), "não terá"), depois(0))
	exigir(t, depois(110, retirar) != "", "as 110 já saíram")
	exigir(t, depois(460, retirar) == "", depois(460, retirar))
	exigir(t, strings.Contains(depois(450, parcial(35)), "já deve concluir"), depois(450, parcial(35)))
}
