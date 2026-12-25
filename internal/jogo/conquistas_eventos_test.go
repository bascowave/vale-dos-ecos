package jogo

import (
	"errors"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
)

func prepararPessoasEvento(w *ambiente, n, nivel int) []*Jogador {
	out := make([]*Jogador, n)
	const letras = "abcdefgh"
	for i := 0; i < n; i++ {
		p := w.jogador("Pessoa" + string(letras[i]))
		prepararJogadorEvento(w.mundo, p, nivel)
		out[i] = p
	}
	return out
}

func linhasEventoConq(b *Banco) [][]any {
	rows, err := b.DB.Query(`SELECT conta, id, modo FROM conquistas WHERE id LIKE 'evento_%' ORDER BY conta, id`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out [][]any
	for rows.Next() {
		var conta int64
		var id, modo string
		if rows.Scan(&conta, &id, &modo) == nil {
			out = append(out, []any{conta, id, modo})
		}
	}
	return out
}

func idsTodasConq(b *Banco) []string {
	rows, err := b.DB.Query(`SELECT id FROM conquistas ORDER BY id`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			out = append(out, id)
		}
	}
	return out
}

func vitoriasEvento(w *ambiente, p *Jogador, modelo string) int {
	return w.mundo.Feitos.Progresso(p.D, POR_ID["evento_"+modelo+"_2"]).Valores[0]
}

func TestConquistasEventosLoboAlfaJogando(t *testing.T) {
	w := novoMundoFeitos(t, nil, 21, FaseMostrar, true)
	gs := prepararPessoasEvento(w, 3, 12)
	a, b, fora := gs[0], gs[1], gs[2]
	o := abrirEvento(w, ModeloLoboAlfa)
	porEntidade(w.mundo, a, 33, 60)
	porEntidade(w.mundo, b, 34, 60)
	porEntidade(w.mundo, fora, 30, 61)
	if r := w.mundo.IniciarPlano(a, plano([]Passo{{Acao: "evento", Alvo: ptrStr("lobo_alfa")}}), "humano"); !r.Ok {
		t.Fatalf("plano a: %s", r.Erro)
	}
	if r := w.mundo.IniciarPlano(b, plano([]Passo{{Acao: "evento", Alvo: ptrStr("lobo_alfa")}}), "agente"); !r.Ok {
		t.Fatalf("plano b: %s", r.Erro)
	}
	if r := w.mundo.Eventos.Inscrever(fora, o.ID); !r.Ok {
		t.Fatalf("inscrever fora: %s", r.Erro)
	}
	w.avancar(500, func() bool { return o.Fim != nil })
	if o.Estado != EstadoEventoConcluida {
		t.Fatalf("lobo alfa estado=%s", o.Estado)
	}
	w.avancar(5)
	ls := linhasEventoConq(w.banco)
	var modoA, modoB string
	var temFora bool
	for _, row := range ls {
		conta := row[0].(int64)
		if conta == a.D.ID {
			modoA = row[2].(string)
		}
		if conta == b.D.ID {
			modoB = row[2].(string)
		}
		if conta == fora.D.ID {
			temFora = true
		}
	}
	if modoA != "r" || modoB != "a" || temFora {
		t.Fatalf("resultados inesperados: modoA=%s modoB=%s temFora=%v linhas=%v", modoA, modoB, temFora, ls)
	}
	if vitoriasEvento(w, fora, "lobo_alfa") != 0 || vitoriasEvento(w, a, "lobo_alfa") != 1 || vitoriasEvento(w, b, "lobo_alfa") != 1 {
		t.Fatal("contagem de vitórias inesperada")
	}
	for _, p := range []*Jogador{a, b} {
		for k := range p.D.Feitos.N {
			if strings.Contains(k, "lobo_alfa") {
				t.Fatalf("criatura de evento entrou em feitos.n: %s", k)
			}
		}
	}
}

func TestConquistasEventosInvasaoPradoJogando(t *testing.T) {
	w := novoMundoFeitos(t, nil, 31, FaseMostrar, true)
	g := prepararPessoasEvento(w, 3, 7)
	o := abrirEvento(w, ModeloInvasaoPrado)
	for i, p := range g {
		porEntidade(w.mundo, p, 100+i, 95)
		if r := w.mundo.IniciarPlano(p, plano([]Passo{{Acao: "evento", Alvo: ptrStr("invasao_prado")}}), "humano"); !r.Ok {
			t.Fatalf("plano %d: %s", i, r.Erro)
		}
	}
	w.avancar(900, func() bool { return o.Fim != nil })
	w.avancar(5)
	if o.Estado != EstadoEventoConcluida {
		t.Fatalf("invasao estado=%s", o.Estado)
	}
	var esperados []int64
	for _, p := range g {
		if w.mundo.Eventos.Contou(o.ID, p.D.ID) {
			esperados = append(esperados, p.D.ID)
		}
	}
	if len(esperados) == 0 {
		t.Fatal("nenhum elegível na invasão")
	}
	sort.Slice(esperados, func(i, j int) bool { return esperados[i] < esperados[j] })
	ls := linhasEventoConq(w.banco)
	if len(ls) != len(esperados) {
		t.Fatalf("linhas=%v esperados=%v", ls, esperados)
	}
	for i, row := range ls {
		if row[0].(int64) != esperados[i] || row[1].(string) != "evento_invasao_prado_1" {
			t.Fatalf("linha %d inesperada: %v", i, row)
		}
	}
}

func TestConquistasEventosFechamentoDerrotaEMisto(t *testing.T) {
	w := novoMundoFeitos(t, nil, 5, FaseMostrar, true)
	gs := prepararPessoasEvento(w, 2, 12)
	a, b := gs[0], gs[1]
	rodada := func(estado EstadoEvento, h, r, ag float64, janelas int) {
		o := abrirEvento(w, ModeloLoboAlfa)
		for _, p := range gs {
			p.D.Vida = float64(w.mundo.VidaMaxima(p))
			porEntidade(w.mundo, p, 33, 60)
			w.mundo.Eventos.Inscrever(p, o.ID)
		}
		w.avancar(12, func() bool { return o.Estado == EstadoEventoAtiva })
		ins := o.Inscritos[a.D.ID]
		if !ins.Contado {
			t.Fatal("participante deveria estar contado")
		}
		ins.Dano["h"] = h
		ins.Dano["r"] = r
		ins.Dano["a"] = ag
		ins.Janelas = janelas
		w.mundo.Eventos.terminar(o, estado, "ok")
		w.avancar(3)
	}
	rodada(EstadoEventoFracassada, 100, 0, 0, 9)
	if len(linhasEventoConq(w.banco)) != 0 {
		t.Fatal("derrota não deveria contar")
	}
	rodada(EstadoEventoConcluida, 100, 0, 0, 0)
	if len(linhasEventoConq(w.banco)) != 0 || vitoriasEvento(w, a, "lobo_alfa") != 0 {
		t.Fatal("participação abaixo do mínimo não deveria contar")
	}
	rodada(EstadoEventoConcluida, 50, 0, 50, 9)
	ls := linhasEventoConq(w.banco)
	if len(ls) != 1 || ls[0][0].(int64) != a.D.ID || ls[0][1].(string) != "evento_lobo_alfa_1" || ls[0][2].(string) != "x" {
		t.Fatalf("vitória mista inesperada: %v", ls)
	}
	if vitoriasEvento(w, a, "lobo_alfa") != 1 || vitoriasEvento(w, b, "lobo_alfa") != 0 {
		t.Fatal("contagem final errada")
	}
}

func TestConquistasEventosReinicioAvisoRepetidoEChaves(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "vale.db")
	ba, err := Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	wa := novoMundoFeitos(t, ba, 9, FaseMostrar, true)
	p := prepararPessoasEvento(wa, 1, 12)[0]
	conta := p.D.ID
	o := abrirEvento(wa, ModeloLoboAlfa)
	porEntidade(wa.mundo, p, 33, 60)
	wa.mundo.IniciarPlano(p, plano([]Passo{{Acao: "evento", Alvo: ptrStr("lobo_alfa")}}), "humano")
	wa.avancar(500, func() bool { return o.Fim != nil })
	if o.Estado != EstadoEventoConcluida {
		t.Fatalf("estado=%s", o.Estado)
	}
	_ = ba.Fechar()

	bb, err := Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	wb := &ambiente{banco: bb, mundo: NewMundo(bb, &OpcoesMundo{Agora: wa.mundo.Agora + 5000, Sorte: CriarSorteio(10), Eventos: true, Conquistas: FaseMostrar})}
	wb.avancar = func(seg float64, ate ...func() bool) float64 {
		fim := wb.mundo.Agora + int64(seg*1000)
		for wb.mundo.Agora < fim {
			wb.mundo.Tick(wb.mundo.Agora + TICK)
		}
		return seg
	}
	q := wb.mundo.Entrar(conta)
	q.Conexoes = 1
	for i := 0; i < 3; i++ {
		wb.mundo.Feitos.AoConcluir(conta)
		wb.avancar(3)
	}
	if len(linhasEventoConq(bb)) != 1 || vitoriasEvento(wb, q, "lobo_alfa") != 1 {
		t.Fatalf("duplicou após reinício: %v", linhasEventoConq(bb))
	}
	wb.mundo.SalvarTudo()
	_ = bb.Fechar()

	bc, err := Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	wc := novoMundoFeitos(t, bc, 11, FaseMostrar, false)
	r := wc.mundo.Entrar(conta)
	wc.mundo.Conectar(r)
	wc.avancar(2)
	for _, c := range wc.mundo.Feitos.Catalogo().Conquistas {
		if c.Familia == FamiliaEventos {
			t.Fatal("EVENTOS=0 deveria ocultar família eventos do catálogo")
		}
	}
	if wc.mundo.Feitos.Pessoal(r).Itens["evento_lobo_alfa_1"].Fracao != 1 || len(linhasEventoConq(bc)) != 1 {
		t.Fatal("conquista de evento obtida deveria permanecer")
	}
	wc.mundo.SalvarTudo()
	_ = bc.Fechar()

	bd, err := Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	defer bd.Fechar()
	wd := novoMundoFeitos(t, bd, 12, FaseDesligada, true)
	if wd.mundo.Feitos != nil {
		t.Fatal("CONQUISTAS=0 não deveria ligar Feitos")
	}
	wd.mundo.Entrar(conta)
	wd.avancar(2)
	if len(linhasEventoConq(bd)) != 1 {
		t.Fatal("CONQUISTAS=0 apagou conquistas")
	}
}

func TestConquistasEventosQuedaDuranteEventoEFalhaDisco(t *testing.T) {
	w := novoMundoFeitos(t, nil, 5, FaseMostrar, true)
	p := prepararPessoasEvento(w, 1, 12)[0]
	o := abrirEvento(w, ModeloLoboAlfa)
	porEntidade(w.mundo, p, 33, 60)
	w.mundo.IniciarPlano(p, plano([]Passo{{Acao: "evento", Alvo: ptrStr("lobo_alfa")}}), "humano")
	w.avancar(60, func() bool { return o.Estado == EstadoEventoAtiva && o.Chefe != nil })
	if len(w.mundo.CriaturasEvento) == 0 {
		t.Fatal("sem criatura de evento")
	}
	porEntidade(w.mundo, p, o.Chefe.X+1, o.Chefe.Y)
	w.mundo.atingir(o.Chefe, p, 999)
	w.avancar(3)
	if w.mundo.Falhas != 0 {
		t.Fatalf("falhas=%d", w.mundo.Falhas)
	}
	for k := range p.D.Feitos.N {
		if strings.HasPrefix(k, "vitoria:") || strings.HasPrefix(k, "de_pe:") {
			t.Fatalf("queda em evento não deveria gerar chave de chefe comum: %s", k)
		}
	}

	// Falha de disco ao pagar prêmio: nada conta nem avisa até o retry ter sucesso.
	w2 := novoMundoFeitos(t, nil, 5, FaseMostrar, true)
	p2 := prepararPessoasEvento(w2, 1, 9)[0]
	w2.mundo.Conectar(p2)
	w2.avancar(2)
	alvo := POR_ID["nivel_combate_1"]
	p2.D.XP[PericiaCombate] = XpDoNivel(alvo.Partes[0].Meta) - 10
	w2.avancar(2)
	base := idsTodasConq(w2.banco)
	if slices.Contains(base, alvo.ID) {
		t.Fatal("alvo já não deveria existir")
	}
	avisosAntes := 0
	for _, e := range p2.Eventos {
		if e.Tipo == "conquista" {
			avisosAntes++
		}
	}
	_ = w2.banco.Transacao(func() error {
		w2.mundo.Premios.Criar("teste:1", p2.D.ID, PremioEvento{
			Nome: "Teste", XP: 100, Modo: "h", Ouro: 10, Fragmentos: 1, Itens: map[string]int{"couro": 2},
		})
		return nil
	})
	w2.mundo.AguardarSalvamento()
	var quebras atomic.Int64
	var falhar atomic.Bool
	falhar.Store(true)
	w2.banco.setAntesSalvar(func(int64) error {
		if falhar.Load() {
			quebras.Add(1)
			return errors.New("disco")
		}
		return nil
	})
	w2.mundo.Premios.Pagar(p2)
	if quebras.Load() != 1 || p2.D.Fragmentos != 0 || len(w2.mundo.Feitos.aGravar) != 0 || len(w2.mundo.Feitos.vivo(p2).pendentes) != 0 {
		t.Fatalf("rollback do prêmio falhou: quebras=%d frag=%d", quebras.Load(), p2.D.Fragmentos)
	}
	w2.mundo.Premios.Avisar(p2.D.ID)
	for i := 0; i < 100; i++ {
		w2.mundo.Tick(w2.mundo.Agora + TICK)
	}
	w2.mundo.AguardarSalvamento()
	if quebras.Load() <= 1 || !slices.Equal(idsTodasConq(w2.banco), base) {
		t.Fatalf("retry com falha falhou: quebras=%d ids=%v", quebras.Load(), idsTodasConq(w2.banco))
	}
	falhar.Store(false)
	for i := 0; i < 200; i++ {
		w2.mundo.Tick(w2.mundo.Agora + TICK)
	}
	w2.mundo.AguardarSalvamento()
	w2.banco.setAntesSalvar(nil)
	w2.mundo.Falhas = 0
	cntAlvo := 0
	for _, id := range idsTodasConq(w2.banco) {
		if id == alvo.ID {
			cntAlvo++
		}
	}
	avisosDepois := 0
	for _, e := range p2.Eventos {
		if e.Tipo == "conquista" {
			avisosDepois++
		}
	}
	if p2.D.Fragmentos != 1 || cntAlvo != 1 || avisosDepois != avisosAntes+1 {
		t.Fatalf("pós-retry inesperado: frag=%d cntAlvo=%d avisos=%d->%d", p2.D.Fragmentos, cntAlvo, avisosAntes, avisosDepois)
	}
}

func TestConquistasEventosAtomicoEChavesIndependentes(t *testing.T) {
	w := novoMundoFeitos(t, nil, 5, FaseMostrar, false)
	p := w.jogador("Ana")
	w.mundo.Conectar(p)
	w.avancar(2)
	f := w.mundo.Feitos
	quaseFeito(p, "contrato:folego", 1, 0)
	quaseFeito(p, "coleta:cobre", 2999, 0)
	f.Fechar()
	faz := func() error {
		f.Contrato(p, 2)
		f.Capitulo(p)
		f.Coletou(p, "cobre", 1, p.X, p.Y)
		f.AoConcluir(p.D.ID)
		return nil
	}
	if err := w.mundo.Atomico([]int64{p.D.ID}, func() error {
		_ = faz()
		if !f.aGravar[p] {
			t.Fatal("esperava p em aGravar")
		}
		return errors.New("disco")
	}); err == nil {
		t.Fatal("esperava erro")
	}
	if f.aGravar[p] || totalFeito(p, "coleta:cobre") != 2999 || totalFeito(p, "contrato:folego") != 1 {
		t.Fatal("rollback não desfez feitos")
	}
	w.avancar(8)
	if len(idsTodasConq(w.banco)) != 0 {
		t.Fatal("não deveria gravar conquista desfeita")
	}
	_ = w.mundo.Atomico([]int64{p.D.ID}, faz)
	w.avancar(2)
	if !slices.Equal(idsTodasConq(w.banco), []string{"coleta_cobre_1"}) {
		t.Fatalf("esperava coleta_cobre_1: %v", idsTodasConq(w.banco))
	}
	// O que já esperava gravação antes continua na fila.
	quaseFeito(p, "coleta:pinheiro", 2999, 0)
	f.Coletou(p, "pinheiro", 1, p.X, p.Y)
	_ = w.mundo.Atomico([]int64{p.D.ID}, func() error { return errors.New("disco") })
	if !f.aGravar[p] {
		t.Fatal("pendência anterior deveria continuar na fila")
	}
	w.avancar(2)
	if !slices.Equal(idsTodasConq(w.banco), []string{"coleta_cobre_1", "coleta_pinheiro_1"}) {
		t.Fatalf("esperava as duas conquistas: %v", idsTodasConq(w.banco))
	}

	// Chaves independentes e masmorra oculta.
	n := novoMundo(t)
	if n.mundo.Feitos != nil || n.mundo.Eventos != nil {
		t.Fatal("padrão deve ser desligado")
	}
	e := novoMundoFeitos(t, nil, 7, FaseDesligada, true)
	if e.mundo.Feitos != nil || len(e.mundo.Eventos.aoTerminar) != 0 {
		t.Fatal("só eventos não deve ligar feitos")
	}
	if novoMundoFeitos(t, nil, 7, FaseMostrar, false).mundo.Feitos.Catalogo().Total != 170 {
		t.Fatal("só conquistas deveria ter 170")
	}
	c := novoMundoFeitos(t, nil, 7, FaseMostrar, true).mundo.Feitos.Catalogo()
	if c.Total != 176 {
		t.Fatalf("conquistas+eventos deveria ter 176, got %d", c.Total)
	}
	for _, q := range c.Conquistas {
		if q.Familia == FamiliaMasmorras {
			t.Fatal("masmorra deveria continuar oculta")
		}
	}
}
