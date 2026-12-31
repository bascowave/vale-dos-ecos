package jogo

import (
	"encoding/json"
	"errors"
	"math"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
)

func novoMundoFeitos(t *testing.T, banco *Banco, seed uint32, fase FaseConquistas, eventos bool) *ambiente {
	t.Helper()
	if banco == nil {
		var err error
		banco, err = Abrir(":memory:")
		if err != nil {
			t.Fatalf("Abrir: %v", err)
		}
		t.Cleanup(func() { _ = banco.Fechar() })
	}
	mundo := NewMundo(banco, &OpcoesMundo{
		Agora: 1_800_000_000_000, Sorte: CriarSorteio(seed), Eventos: eventos, Conquistas: fase,
	})
	a := &ambiente{banco: banco, mundo: mundo}
	a.jogador = func(nome string) *Jogador {
		id, ok, err := banco.CriarConta(nome, "senha-de-teste")
		if err != nil || !ok {
			t.Fatalf("criar conta %q: ok=%v err=%v", nome, ok, err)
		}
		p := mundo.Entrar(id)
		if p == nil {
			t.Fatalf("entrar %q", nome)
		}
		return p
	}
	a.avancar = func(segundos float64, ate ...func() bool) float64 {
		ini := mundo.Agora
		fim := ini + int64(segundos*1000)
		var parar func() bool
		if len(ate) > 0 {
			parar = ate[0]
		}
		for mundo.Agora < fim {
			mundo.Tick(mundo.Agora + TICK)
			if parar != nil && parar() {
				break
			}
		}
		return float64(mundo.Agora-ini) / 1000
	}
	return a
}

func totalFeito(p *Jogador, k string) int {
	if p.D.Feitos == nil {
		return 0
	}
	return totalContador(p.D.Feitos.N[k])
}

func linhasConq(b *Banco, conta *int64) []LinhaConquista {
	q := `SELECT conta, id, em, modo, modos, origem, visto_em FROM conquistas`
	var args []any
	if conta != nil {
		q += ` WHERE conta = ?`
		args = append(args, *conta)
	}
	q += ` ORDER BY id`
	rows, err := b.DB.Query(q, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []LinhaConquista
	for rows.Next() {
		var l LinhaConquista
		var modo string
		if err := rows.Scan(&l.Conta, &l.ID, &l.Em, &modo, &l.Modos, &l.Origem, &l.VistoEm); err != nil {
			continue
		}
		l.Modo = ModoConquista(modo)
		out = append(out, l)
	}
	return out
}

func idsConq(b *Banco, p *Jogador) []string {
	c := p.D.ID
	ls := linhasConq(b, &c)
	out := make([]string, len(ls))
	for i, l := range ls {
		out[i] = l.ID
	}
	return out
}

func quaseFeito(p *Jogador, chave string, n, modo int) {
	var c Contador
	c[modo] = n
	p.D.Feitos.N[chave] = c
	p.DBSujo = true
}

func forteFeito(m *Mundo, p *Jogador, nv int) {
	p.D.XP[PericiaCombate] = XpDoNivel(nv)
	p.D.Equipado = map[Slot]string{SlotArma: "espada_estelar", SlotArmadura: "cota_estelar"}
	p.D.Vida = float64(m.VidaMaxima(p))
	p.DBSujo = true
}

func golpeFeito(m *Mundo, p *Jogador, c *CriaturaViva, dano float64) {
	c.Vida -= dano
	if c.Danos == nil {
		c.Danos = map[int64]float64{}
	}
	c.Danos[p.D.ID] += dano
	m.abrirLuta(c)
	m.Feitos.Feriu(p, c, dano)
	if c.Vida <= 0 {
		m.abater(c)
	}
}

func criaturaViva(t *testing.T, m *Mundo, tipo string) *CriaturaViva {
	t.Helper()
	for _, c := range m.Criaturas {
		if c.Tipo == tipo && c.RenasceEm == 0 {
			return c
		}
	}
	t.Fatalf("criatura não achada: %s", tipo)
	return nil
}

type fonteSliceFeitos struct {
	lista []ResultadoOcorrencia
}

func (s *fonteSliceFeitos) De(_ int64) []ResultadoOcorrencia { return s.lista }

func TestFeitosChaveAtivacao(t *testing.T) {
	if f, err := LerFase(""); err != nil || f != FaseDesligada {
		t.Fatalf("vazio: %v %v", f, err)
	}
	if f, err := LerFase("0"); err != nil || f != FaseDesligada {
		t.Fatalf("0: %v %v", f, err)
	}
	if f, err := LerFase("contar"); err != nil || f != FaseContar {
		t.Fatalf("contar: %v %v", f, err)
	}
	if f, err := LerFase("1"); err != nil || f != FaseMostrar {
		t.Fatalf("1: %v %v", f, err)
	}
	if _, err := LerFase("sim"); err == nil || !strings.Contains(err.Error(), "CONQUISTAS") {
		t.Fatalf("esperava erro para 'sim': %v", err)
	}
}

func TestFeitosDesligado(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Ana")
	w.mundo.Conectar(p)
	w.mundo.IniciarPlano(p, plano([]Passo{{Acao: "coletar", Alvo: ptrStr("pinheiro"), Quantidade: ptrInt(2)}}), "humano")
	w.avancar(90, func() bool { return p.D.Plano == nil })
	if w.mundo.Feitos != nil || p.D.Feitos != nil {
		t.Fatal("desligado não deveria criar feitos")
	}
	if w.mundo.Perfil("Ana").Conquistas != nil {
		t.Fatal("perfil desligado não deveria ter conquistas")
	}
	var n int
	_ = w.banco.DB.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE name = 'conquistas'`).Scan(&n)
	if n != 0 || w.banco.Ler("conquistas", nil) {
		t.Fatalf("tabela ou chave não deveria existir: n=%d", n)
	}
}

func TestFeitosContagemSilenciosaEPublicacao(t *testing.T) {
	a := novoMundoFeitos(t, nil, 7, FaseContar, false)
	p := a.jogador("Ana")
	a.mundo.Conectar(p)
	a.avancar(1)
	quaseFeito(p, "coleta:pinheiro", 2999, 0)
	a.mundo.IniciarPlano(p, plano([]Passo{{Acao: "coletar", Alvo: ptrStr("pinheiro"), Quantidade: ptrInt(4)}}), "agente")
	a.avancar(120, func() bool { return p.D.Plano == nil })
	if totalFeito(p, "coleta:pinheiro") != 3003 || totalFeito(p, "acao:pinheiro") != 4 {
		t.Fatalf("contadores errados: coleta=%d acao=%d", totalFeito(p, "coleta:pinheiro"), totalFeito(p, "acao:pinheiro"))
	}
	if len(linhasConq(a.banco, nil)) != 0 || a.mundo.Perfil("Ana").Conquistas != nil {
		t.Fatal("silencioso não deveria gravar nem mostrar")
	}
	r := p.D.Feitos.Ritmo["coleta:pinheiro"]
	if r[0] != 3 || !(r[1] > 3 && r[1] < 60) {
		t.Fatalf("ritmo inesperado: %v", r)
	}
	if a.mundo.Feitos.Inicio.Publicado != nil {
		t.Fatal("publicado deveria ser nil em contar")
	}
	quaseFeito(p, "coleta:pinheiro", 15000, 2)
	a.mundo.SalvarTudo()

	b := novoMundoFeitos(t, a.banco, 7, FaseMostrar, false)
	q := b.mundo.Entrar(p.D.ID)
	b.mundo.Conectar(q)
	b.avancar(5)
	ls := linhasConq(a.banco, nil)
	if len(ls) != 2 || ls[0].ID != "coleta_pinheiro_1" || ls[0].Modo != ModoConqA || ls[0].Origem != "jogo" || ls[0].Em != *b.mundo.Feitos.Inicio.Publicado {
		t.Fatalf("publicação inesperada: %+v", ls)
	}
	if ls[1].ID != "coleta_pinheiro_2" {
		t.Fatalf("segunda conquista inesperada: %+v", ls[1])
	}
	avisos := 0
	for _, ev := range q.Eventos {
		if ev.Tipo == "conquista" {
			avisos++
			matchRE(t, ev.Texto, "2 conquistas novas")
		}
	}
	if avisos != 1 {
		t.Fatalf("esperava 1 aviso, got %d", avisos)
	}
}

func TestFeitosColetaMochilaCheiaEOficio(t *testing.T) {
	w := novoMundoFeitos(t, nil, 7, FaseMostrar, false)
	a, b := w.jogador("Ana"), w.jogador("Bia")
	w.mundo.Conectar(a)
	w.mundo.Conectar(b)
	w.avancar(1)
	quaseFeito(a, "coleta:pinheiro", 2998, 0)
	quaseFeito(b, "coleta:pinheiro", 2999, 0)
	w.mundo.IniciarPlano(a, plano([]Passo{{Acao: "coletar", Alvo: ptrStr("pinheiro"), Quantidade: ptrInt(2)}}), "humano")
	w.avancar(90, func() bool { return a.D.Plano == nil })
	if totalFeito(a, "coleta:pinheiro") != 3000 || !slices.Equal(idsConq(w.banco, a), []string{"coleta_pinheiro_1"}) {
		t.Fatalf("coleta ana falhou: %d %v", totalFeito(a, "coleta:pinheiro"), idsConq(w.banco, a))
	}
	matchRE(t, ultimo(a, "conquista"), "Conquista comum: Cheiro de resina")
	a.D.Mochila["madeira_pinho"] = 50
	b.D.Ouro = 9999
	liberarMercado(a, b)
	porEntidade(w.mundo, a, w.mundo.Mapa.Nascimento.X, w.mundo.Mapa.Nascimento.Y)
	porEntidade(w.mundo, b, w.mundo.Mapa.Nascimento.X, w.mundo.Mapa.Nascimento.Y)
	o := w.mundo.Mercado.Anunciar(a, "madeira_pinho", 20, 10)
	if !o.Ok {
		t.Fatalf("anunciar: %s", o.Erro)
	}
	idOf := *o.Valor.(Fechado).ID
	if f := w.mundo.Mercado.Fechar(b, idOf, 20); !f.Ok {
		t.Fatalf("fechar: %s", f.Erro)
	}
	b.D.Mochila["madeira_pinho"] = 20
	q10 := 10
	if !w.mundo.LargarItem(b, "madeira_pinho", &q10).Ok {
		t.Fatal("largar falhou")
	}
	w.avancar(2)
	w.mundo.recolher(b, true)
	w.avancar(1)
	if totalFeito(b, "coleta:pinheiro") != 2999 || len(idsConq(w.banco, b)) != 0 {
		t.Fatalf("compra/chão não deveria contar para Bia: %d %v", totalFeito(b, "coleta:pinheiro"), idsConq(w.banco, b))
	}

	// Mochila cheia: conta uma vez na coleta e não de novo ao recolher.
	c := w.jogador("Caio")
	w.mundo.Conectar(c)
	var rec *NoRecurso
	for _, r := range w.mundo.Recursos {
		if r.Tipo == "pinheiro" {
			rec = r
			break
		}
	}
	w.mundo.Feitos.Coletou(c, "pinheiro", 1, rec.X, rec.Y)
	w.mundo.receberOuDeixar(c, "madeira_pinho", 1, c.X, c.Y)
	w.avancar(1)
	w.mundo.recolher(c, true)
	w.avancar(1)
	if totalFeito(c, "coleta:pinheiro") != 1 {
		t.Fatalf("coleta cheia contou errado: %d", totalFeito(c, "coleta:pinheiro"))
	}

	// Ofício: conta quem fabrica, não quem compra.
	quaseFeito(a, "feito:lambari_assado", 1198, 0)
	quaseFeito(b, "feito:lambari_assado", 1199, 0)
	a.D.Mochila = map[string]int{}
	for k, n := range RECEITAS["lambari_assado"].Ingredientes {
		a.D.Mochila[k] = n * 2
	}
	a.D.Ouro = 500
	w.mundo.IniciarPlano(a, plano([]Passo{{Acao: "fabricar", Item: ptrStr("lambari_assado"), Quantidade: ptrInt(2)}}), "agente")
	w.avancar(120, func() bool { return a.D.Plano == nil })
	if totalFeito(a, "feito:lambari_assado") != 1200 {
		t.Fatalf("fabricou errado: %d (%s)", totalFeito(a, "feito:lambari_assado"), ultimo(a, "plano"))
	}
	cid := a.D.ID
	var achou bool
	for _, l := range linhasConq(w.banco, &cid) {
		if l.ID == "oficio_lambari_assado_1" && l.Modo == ModoConqH {
			achou = true
		}
	}
	if !achou {
		t.Fatal("oficio_lambari_assado_1 deveria vir como manual (1198/1200)")
	}
	of := w.mundo.Mercado.Anunciar(a, "lambari_assado", 2, 9)
	if !of.Ok {
		t.Fatalf("anunciar lambari: %s", of.Erro)
	}
	w.mundo.Mercado.Fechar(b, *of.Valor.(Fechado).ID, 2)
	w.avancar(1)
	if totalFeito(b, "feito:lambari_assado") != 1199 {
		t.Fatalf("compra de lambari não deveria contar: %d", totalFeito(b, "feito:lambari_assado"))
	}
}

func TestFeitosLivroDeReceitas(t *testing.T) {
	w := novoMundoFeitos(t, nil, 7, FaseMostrar, false)
	p := w.jogador("Ana")
	w.mundo.Conectar(p)
	w.avancar(1)
	partes := POR_ID["oficio_livro_1"].Partes
	for _, pt := range partes[1:] {
		item := strings.TrimPrefix(pt.Chaves[0], "feito:")
		for i := 0; i < 3; i++ {
			w.mundo.Feitos.Fabricou(p, item)
		}
	}
	w.avancar(1)
	if slices.Contains(idsConq(w.banco, p), "oficio_livro_1") {
		t.Fatal("faltando uma receita não deveria vir")
	}
	w.mundo.Feitos.Fabricou(p, strings.TrimPrefix(partes[0].Chaves[0], "feito:"))
	w.avancar(1)
	if !slices.Contains(idsConq(w.banco, p), "oficio_livro_1") {
		t.Fatal("livro completo deveria vir")
	}
}

func TestFeitosCacaCaronaGrupoEChefes(t *testing.T) {
	w := novoMundoFeitos(t, nil, 7, FaseMostrar, false)
	a, b, c, d := w.jogador("Ana"), w.jogador("Bia"), w.jogador("Caio"), w.jogador("Davi")
	for _, p := range []*Jogador{a, b, c, d} {
		w.mundo.Conectar(p)
	}
	w.avancar(1)
	forteFeito(w.mundo, a, 40)
	quaseFeito(a, "abate:rato", 1998, 1)
	w.mundo.IniciarPlano(a, plano([]Passo{{Acao: "cacar", Alvo: ptrStr("rato"), Quantidade: ptrInt(2)}}), "humano")
	w.avancar(120, func() bool { return a.D.Plano == nil })
	if a.D.Feitos.N["abate:rato"] != (Contador{0, 2000, 0, 0}) {
		t.Fatalf("abate:rato inesperado: %v", a.D.Feitos.N["abate:rato"])
	}
	cid := a.D.ID
	var modoR bool
	for _, l := range linhasConq(w.banco, &cid) {
		if l.ID == "caca_rato_1" && l.Modo == ModoConqR {
			modoR = true
		}
	}
	if !modoR {
		t.Fatal("caca_rato_1 deveria ter modo r")
	}

	// Carona: <10% não conta mesmo no grupo; 10% exato conta fora.
	if !w.mundo.Grupos.Convidar(a, "Bia").Ok || !w.mundo.Grupos.Responder(b, true).Ok {
		t.Fatal("grupo falhou")
	}
	u := criaturaViva(t, w.mundo, "urso")
	v := float64(CRIATURAS["urso"].Vida)
	for _, p := range []*Jogador{a, b, c, d} {
		porEntidade(w.mundo, p, u.X, u.Y)
	}
	golpeFeito(w.mundo, b, u, v/10-1)
	golpeFeito(w.mundo, c, u, v/10)
	golpeFeito(w.mundo, a, u, u.Vida)
	if totalFeito(a, "abate:urso") != 1 || totalFeito(b, "abate:urso") != 0 || totalFeito(c, "abate:urso") != 1 || totalFeito(d, "abate:urso") != 0 {
		t.Fatalf("carona errada: a=%d b=%d c=%d d=%d", totalFeito(a, "abate:urso"), totalFeito(b, "abate:urso"), totalFeito(c, "abate:urso"), totalFeito(d, "abate:urso"))
	}
	if b.Balanco.Abates["urso"] != 1 {
		t.Fatalf("balanço do grupo deveria continuar 1: %+v", b.Balanco.Abates)
	}

	// Grupo de três com parte igual.
	g := criaturaViva(t, w.mundo, "golem")
	gv := float64(CRIATURAS["golem"].Vida)
	golpeFeito(w.mundo, b, g, math.Floor(gv/3))
	golpeFeito(w.mundo, c, g, math.Floor(gv/3))
	golpeFeito(w.mundo, a, g, g.Vida)
	for _, p := range []*Jogador{a, b, c} {
		if totalFeito(p, "abate:golem") != 1 {
			t.Fatalf("golem %s=%d", p.D.Nome, totalFeito(p, "abate:golem"))
		}
	}

	// Chefe: 5% mínimo e "de_pe".
	e := w.jogador("Eva")
	f := w.jogador("Fia")
	w.mundo.Conectar(e)
	w.mundo.Conectar(f)
	guard := criaturaViva(t, w.mundo, "guardiao")
	gdv := float64(CRIATURAS["guardiao"].Vida)
	for _, p := range []*Jogador{d, e, f} {
		porEntidade(w.mundo, p, guard.X, guard.Y)
	}
	golpeFeito(w.mundo, e, guard, math.Ceil(gdv*0.2))
	w.mundo.derrubar(e, "guardiao")
	golpeFeito(w.mundo, f, guard, math.Ceil(gdv*0.05)-1)
	golpeFeito(w.mundo, d, guard, guard.Vida)
	w.avancar(1)
	if !slices.Equal(idsConq(w.banco, d), []string{"chefe_guardiao_1", "chefe_guardiao_de_pe"}) ||
		!slices.Equal(idsConq(w.banco, e), []string{"chefe_guardiao_1"}) ||
		len(idsConq(w.banco, f)) != 0 {
		t.Fatalf("chefes errados: d=%v e=%v f=%v", idsConq(w.banco, d), idsConq(w.banco, e), idsConq(w.banco, f))
	}

	// Luta partida (sem registro completo de golpes) não dá "de_pe".
	sob := criaturaViva(t, w.mundo, "soberano")
	sob.Danos = map[int64]float64{d.D.ID: 100}
	sob.Vida -= 100
	golpeFeito(w.mundo, d, sob, sob.Vida)
	if totalFeito(d, "vitoria:soberano") != 1 || totalFeito(d, "de_pe:soberano") != 0 {
		t.Fatalf("luta partida não deveria dar de_pe: v=%d dp=%d", totalFeito(d, "vitoria:soberano"), totalFeito(d, "de_pe:soberano"))
	}

	// Queda anterior não pesa na luta seguinte.
	guard.RenasceEm = 0
	guard.Vida = gdv
	guard.Danos = map[int64]float64{}
	w.mundo.acalmar(guard)
	w.mundo.Agora += 1000
	e.RenasceEm = 0
	porEntidade(w.mundo, e, guard.X, guard.Y)
	golpeFeito(w.mundo, e, guard, gdv)
	if totalFeito(e, "de_pe:guardiao") != 1 {
		t.Fatalf("nova luta sem cair deveria dar de_pe: %d", totalFeito(e, "de_pe:guardiao"))
	}
}

func TestFeitosLutaAposSairEModoMisto(t *testing.T) {
	w := novoMundoFeitos(t, nil, 7, FaseMostrar, false)
	a, b := w.jogador("Ana"), w.jogador("Bia")
	w.mundo.Conectar(a)
	w.mundo.Conectar(b)
	w.avancar(1)
	quaseFeito(b, "abate:urso", 299, 0)
	_ = w.banco.Salvar(b.D.ID, b.D)
	u := criaturaViva(t, w.mundo, "urso")
	v := float64(CRIATURAS["urso"].Vida)
	porEntidade(w.mundo, a, u.X, u.Y)
	golpeFeito(w.mundo, b, u, math.Ceil(v/2))
	_ = w.banco.Salvar(b.D.ID, b.D)
	w.mundo.tirar(b)
	delete(w.mundo.Jogadores, b.D.ID)
	golpeFeito(w.mundo, a, u, u.Vida)
	w.avancar(1)
	var db *DadosPersonagem
	w.banco.Carregar(b.D.ID, &db)
	if totalContador(db.Feitos.N["abate:urso"]) != 300 || !slices.Contains(idsConq(w.banco, b), "caca_urso_1") {
		t.Fatalf("ausente não recebeu abate: n=%v ids=%v", db.Feitos.N["abate:urso"], idsConq(w.banco, b))
	}

	// Modo misto ao trocar controle no meio da luta.
	delete(a.D.Feitos.N, "abate:urso")
	u2 := criaturaViva(t, w.mundo, "urso")
	golpeFeito(w.mundo, a, u2, math.Ceil(v/2))
	w.mundo.IniciarPlano(a, plano([]Passo{{Acao: "esperar", Segundos: ptrInt(60)}}), "agente")
	golpeFeito(w.mundo, a, u2, u2.Vida)
	if a.D.Feitos.N["abate:urso"] != (Contador{0, 0, 0, 1}) {
		t.Fatalf("esperava modo misto [0,0,0,1]: %v", a.D.Feitos.N["abate:urso"])
	}
}

func TestFeitosExploracaoLugaresQuadrantesRaizes(t *testing.T) {
	w := novoMundoFeitos(t, nil, 7, FaseMostrar, false)
	p := w.jogador("Ana")
	w.mundo.Conectar(p)
	w.avancar(1)
	for i := 0; i < 300; i++ {
		w.mundo.Feitos.Permaneceu(p)
	}
	if totalFeito(p, "lugar:vila") != 120 {
		t.Fatalf("permanência deveria travar em 120: %d", totalFeito(p, "lugar:vila"))
	}
	porID := map[string]Lugar{}
	for _, l := range LUGARES {
		porID[l.ID] = l
	}
	var outros []Lugar
	for _, id := range LUGARES_1 {
		if id != "vila" {
			outros = append(outros, porID[id])
		}
	}
	ultimoLugar := outros[len(outros)-1]
	for idx, l := range outros {
		porEntidade(w.mundo, p, l.X, l.Y)
		seg := 125
		if idx == len(outros)-1 {
			seg = 119
		}
		for i := 0; i < seg; i++ {
			w.mundo.Feitos.Permaneceu(p)
		}
	}
	w.avancar(0.1)
	if slices.Contains(idsConq(w.banco, p), "lugares_1") {
		t.Fatal("119s no último lugar não bastam")
	}
	porEntidade(w.mundo, p, ultimoLugar.X, ultimoLugar.Y)
	w.mundo.Feitos.Permaneceu(p)
	w.avancar(0.1)
	if !slices.Contains(idsConq(w.banco, p), "lugares_1") {
		t.Fatal("lugares_1 deveria ter saído")
	}

	// Caído não acumula permanência.
	b := w.jogador("Bia")
	w.mundo.Conectar(b)
	w.avancar(5)
	antes := totalFeito(b, "lugar:vila")
	w.mundo.derrubar(b, "rato")
	w.avancar(3)
	if totalFeito(b, "lugar:vila") != antes {
		t.Fatalf("caído acumulou permanência: %d -> %d", antes, totalFeito(b, "lugar:vila"))
	}

	// Quadrantes.
	for i := 0; i < 10; i++ {
		porEntidade(w.mundo, b, 80, 80)
		w.mundo.Feitos.Pisou(b)
		porEntidade(w.mundo, b, 90, 80)
		w.mundo.Feitos.Pisou(b)
	}
	if totalFeito(b, "quadrante") != 2 {
		t.Fatalf("quadrante deveria ser 2: %d", totalFeito(b, "quadrante"))
	}
	_ = w.banco.Salvar(b.D.ID, b.D)
	var rec *DadosPersonagem
	w.banco.Carregar(b.D.ID, &rec)
	if rec.Feitos.Quadrantes != b.D.Feitos.Quadrantes {
		t.Fatal("quadrantes não sobreviveram ao salvar")
	}

	// Raízes.
	var prado Lugar
	for _, l := range LUGARES {
		if l.ID == "prado" {
			prado = l
			break
		}
	}
	w.mundo.Feitos.Coletou(b, "erva_sol", 1, prado.X, prado.Y)
	w.mundo.Feitos.Coletou(b, "erva_sol", 1, w.mundo.Mapa.Nascimento.X, w.mundo.Mapa.Nascimento.Y)
	if totalFeito(b, "regiao:prado") != 1 {
		t.Fatalf("regiao:prado=%d", totalFeito(b, "regiao:prado"))
	}
}

func TestFeitosRetroativoContratosENivel(t *testing.T) {
	a := novoMundo(t)
	p := a.jogador("Ana")
	for _, k := range ordemPericias {
		p.D.XP[Pericia(k)] = XpDoNivel(25)
	}
	p.D.Historia.Contratos = 80
	p.D.Historia.Itens = map[string]int{"madeira": 99999}
	p.D.Historia.Abates = map[string]int{"rato": 99999, "guardiao": 50}
	p.D.Quadros["vila"].Missao = 3
	p.D.Quadros["vila"].Confianca = CONFIANCA[len(CONFIANCA)-1].Pontos
	a.mundo.SalvarTudo()

	b := novoMundoFeitos(t, a.banco, 7, FaseMostrar, false)
	q := b.mundo.Entrar(p.D.ID)
	b.mundo.Conectar(q)
	b.avancar(1)
	esperado := []string{"casa_1", "contratos_1", "contratos_2", "patente_1"}
	for _, k := range []string{"coleta", "combate", "corte", "mineracao", "oficio", "pesca"} {
		esperado = append(esperado, "nivel_"+k+"_1", "nivel_"+k+"_2")
	}
	sort.Strings(esperado)
	got := idsConq(a.banco, q)
	if !slices.Equal(got, esperado) {
		t.Fatalf("retroativo errado:\ngot:  %v\nwant: %v", got, esperado)
	}
	cid := q.D.ID
	for _, l := range linhasConq(a.banco, &cid) {
		if l.Origem != "retroativa" || l.Modo != ModoConqS || l.Em != *b.mundo.Feitos.Inicio.Publicado {
			t.Fatalf("linha retroativa inválida: %+v", l)
		}
	}
	if totalFeito(q, "abate:rato") != 0 || q.D.Historia.Abates["rato"] != 99999 {
		t.Fatal("abates antigos não deveriam virar feitos mas história deve ficar intacta")
	}

	// Contratos e nível ao vivo.
	c := b.jogador("Caio")
	b.mundo.Conectar(c)
	b.avancar(1)
	antesC := c.D.Historia.Contratos
	c.D.Contratos = append(c.D.Contratos,
		Contrato{ID: 900, Quadro: "vila", Tamanho: 2, Tipo: "entregar", Alvo: "lambari", Quantidade: 5, Ouro: 40, XP: 20, Pericia: PericiaPesca, Aceito: true},
		Contrato{ID: 901, Quadro: "vila", Tamanho: 0, Tipo: "entregar", Alvo: "lambari", Quantidade: 5, Ouro: 40, XP: 20, Pericia: PericiaPesca, Aceito: true},
	)
	c.D.Mochila = map[string]int{"lambari": 10}
	if b.mundo.Contratos.Entregar(c, "vila") != 2 || b.mundo.Contratos.Entregar(c, "vila") != 0 {
		t.Fatal("entrega de contratos falhou")
	}
	if totalFeito(c, "contrato") != 2 || totalFeito(c, "contrato:folego") != 1 || c.D.Historia.Contratos != antesC+2 {
		t.Fatalf("contratos errados: %d %d %d", totalFeito(c, "contrato"), totalFeito(c, "contrato:folego"), c.D.Historia.Contratos)
	}
	b.mundo.IniciarPlano(c, plano([]Passo{{Acao: "esperar", Segundos: ptrInt(60)}}), "agente")
	b.mundo.GanharXp(c, PericiaPesca, XpDoNivel(15))
	b.avancar(0.1)
	ccid := c.D.ID
	var achouNivel bool
	for _, l := range linhasConq(a.banco, &ccid) {
		if l.ID == "nivel_pesca_1" && l.Modo == ModoConqA && l.Origem == "jogo" {
			achouNivel = true
		}
	}
	if !achouNivel {
		t.Fatalf("nivel_pesca_1 modo a não encontrado: %+v", linhasConq(a.banco, &ccid))
	}
}

func TestFeitosIdempotenciaFalhaDiscoQuedaEHistorico(t *testing.T) {
	// Falha ao gravar: jogo segue e retry grava na próxima tentativa.
	w := novoMundoFeitos(t, nil, 7, FaseMostrar, false)
	p := w.jogador("Ana")
	w.mundo.Conectar(p)
	w.avancar(1)
	quaseFeito(p, "coleta:cobre", 2999, 0)
	w.mundo.AguardarSalvamento()
	var falhar atomic.Bool
	falhar.Store(true)
	w.banco.setAntesSalvar(func(int64) error {
		if falhar.Load() {
			return errors.New("disco cheio")
		}
		return nil
	})
	w.mundo.Feitos.Coletou(p, "cobre", 1, p.X, p.Y)
	w.avancar(2)
	if w.mundo.Falhas != 0 || len(linhasConq(w.banco, nil)) != 0 {
		t.Fatalf("falha não deveria quebrar tick nem gravar parcial: falhas=%d linhas=%d", w.mundo.Falhas, len(linhasConq(w.banco, nil)))
	}
	falhar.Store(false)
	w.avancar(6)
	w.mundo.AguardarSalvamento()
	w.banco.setAntesSalvar(nil)
	if !slices.Equal(idsConq(w.banco, p), []string{"coleta_cobre_1"}) {
		t.Fatalf("retry não gravou: %v", idsConq(w.banco, p))
	}

	// Queda + desligar/religar preserva tudo.
	arq := filepath.Join(t.TempDir(), "vale.db")
	b1, err := Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	m1 := novoMundoFeitos(t, b1, 7, FaseMostrar, false)
	pa := m1.jogador("Ana")
	m1.mundo.Conectar(pa)
	m1.avancar(1)
	quaseFeito(pa, "coleta:cobre", 2998, 0)
	m1.mundo.SalvarTudo()
	m1.mundo.Feitos.Coletou(pa, "cobre", 1, pa.X, pa.Y)
	_ = b1.Fechar()

	b2, err := Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	m2 := novoMundoFeitos(t, b2, 7, FaseMostrar, false)
	pb := m2.mundo.Entrar(pa.D.ID)
	m2.mundo.Conectar(pb)
	m2.avancar(1)
	if totalFeito(pb, "coleta:cobre") != 2998 || len(linhasConq(b2, nil)) != 0 {
		t.Fatalf("após queda: %d %v", totalFeito(pb, "coleta:cobre"), linhasConq(b2, nil))
	}
	m2.mundo.Feitos.Coletou(pb, "cobre", 2, pb.X, pb.Y)
	_ = b2.Salvar(pb.D.ID, pb.D)
	_ = b2.Fechar()

	b3, err := Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	defer b3.Fechar()
	m3 := novoMundoFeitos(t, b3, 7, FaseMostrar, false)
	pc := m3.mundo.Entrar(pa.D.ID)
	m3.mundo.Conectar(pc)
	m3.avancar(1)
	if !slices.Equal(idsConq(b3, pc), []string{"coleta_cobre_1"}) || totalFeito(pc, "coleta:cobre") != 3000 {
		t.Fatalf("recuperação falhou: %v %d", idsConq(b3, pc), totalFeito(pc, "coleta:cobre"))
	}

	// Passa por versão desligada sem apagar nada.
	mOff := novoMundoFeitos(t, b3, 7, FaseDesligada, false)
	pd := mOff.mundo.Entrar(pa.D.ID)
	mOff.mundo.Conectar(pd)
	mOff.avancar(2)
	mOff.mundo.SalvarTudo()
	if totalFeito(pd, "coleta:cobre") != 3000 || len(linhasConq(b3, nil)) != 1 {
		t.Fatal("desligar apagou histórico")
	}
}

func TestFeitosCorrompidoMetaTrocadaAposentadaEMoradores(t *testing.T) {
	w := novoMundoFeitos(t, nil, 7, FaseMostrar, false)
	p := w.jogador("Ana")
	raw := []byte(`{"v":1,"desde":1,"base":{},"n":{"coleta:cobre":[5,0,0,0],"coleta:ferro":[1.5,0,0,0],"abate:rato":[-1,0,0,0],"abate:lobo":"x"}}`)
	var df DadosFeitos
	if err := json.Unmarshal(raw, &df); err != nil {
		t.Fatal(err)
	}
	delete(w.mundo.Jogadores, p.D.ID)
	p.D.Feitos = &df
	_ = w.banco.Salvar(p.D.ID, p.D)
	p2 := w.mundo.Entrar(p.D.ID)
	if len(p2.D.Feitos.N) != 1 || totalFeito(p2, "coleta:cobre") != 5 {
		t.Fatalf("saneamento falhou: %+v", p2.D.Feitos.N)
	}
	delete(w.mundo.Jogadores, p.D.ID)
	p2.D.Feitos = &DadosFeitos{V: 9}
	_ = w.banco.Salvar(p2.D.ID, p2.D)
	p3 := w.mundo.Entrar(p2.D.ID)
	if p3.D.Feitos.V != 1 || len(p3.D.Feitos.N) != 0 {
		t.Fatalf("v:9 não recomeçou: %+v", p3.D.Feitos)
	}

	// Meta trocada suspende novos e preserva quem tem.
	a := novoMundoFeitos(t, nil, 7, FaseMostrar, false)
	pa, pb := a.jogador("Ana"), a.jogador("Bia")
	a.mundo.Conectar(pa)
	a.mundo.Conectar(pb)
	a.avancar(1)
	quaseFeito(pa, "coleta:cobre", 3000, 0)
	a.mundo.Feitos.Coletou(pa, "cobre", 1, pa.X, pa.Y)
	a.avancar(1)
	a.mundo.SalvarTudo()
	c := POR_ID["coleta_cobre_1"]
	origMeta := c.Partes[0].Meta
	c.Partes[0].Meta = 10
	defer func() { c.Partes[0].Meta = origMeta }()
	b := novoMundoFeitos(t, a.banco, 7, FaseMostrar, false)
	qb := b.mundo.Entrar(pb.D.ID)
	b.mundo.Conectar(qb)
	b.avancar(1)
	b.mundo.Feitos.Coletou(qb, "cobre", 50, qb.X, qb.Y)
	b.avancar(1)
	if len(idsConq(a.banco, qb)) != 0 || len(idsConq(a.banco, pa)) != 1 {
		t.Fatalf("meta trocada falhou: bia=%v ana=%v", idsConq(a.banco, qb), idsConq(a.banco, pa))
	}

	// Aposentada mantém para quem tem e impede novos.
	c.Partes[0].Meta = origMeta
	c.Situacao = "aposentada"
	defer func() { c.Situacao = "ativa" }()
	b2 := novoMundoFeitos(t, a.banco, 7, FaseMostrar, false)
	qa2, qb2 := b2.mundo.Entrar(pa.D.ID), b2.mundo.Entrar(pb.D.ID)
	b2.mundo.Conectar(qa2)
	b2.mundo.Conectar(qb2)
	b2.avancar(1)
	quaseFeito(qb2, "coleta:cobre", 3000, 0)
	b2.mundo.Feitos.Coletou(qb2, "cobre", 1, qb2.X, qb2.Y)
	b2.avancar(1)
	if len(idsConq(a.banco, qb2)) != 0 || b2.mundo.Feitos.Pessoal(qa2).Total != 1 || b2.mundo.Feitos.Catalogo().Total != 169 {
		t.Fatalf("aposentada falhou: bia=%v ana=%d cat=%d", idsConq(a.banco, qb2), b2.mundo.Feitos.Pessoal(qa2).Total, b2.mundo.Feitos.Catalogo().Total)
	}

	// Moradores não contam nem aparecem.
	m := novoMundoFeitos(t, nil, 7, FaseMostrar, false)
	povo := NewMoradores(m.mundo, m.banco, 3)
	for i := 0; i < 45; i++ {
		povo.Pensar()
		m.avancar(2)
	}
	povo.Pensar()
	for id, pl := range m.mundo.Jogadores {
		if m.mundo.Moradores[id] {
			m.mundo.Feitos.Coletou(pl, "cobre", 99999, pl.X, pl.Y)
			golpeFeito(m.mundo, pl, criaturaViva(t, m.mundo, "urso"), float64(CRIATURAS["urso"].Vida))
		}
	}
	m.avancar(1)
	if len(linhasConq(m.banco, nil)) != 0 || m.mundo.Feitos.Ranking(FiltroRankingConquistas{}, nil).Total != 0 {
		t.Fatal("moradores não deveriam entrar em conquistas")
	}
}

func TestFeitosMasmorraEnfeitesProgresso170ECriaturaEvento(t *testing.T) {
	// Masmorra: marca sem pontos + limite diário de 2.
	dia := int64(86_400_000)
	mk := func(o string, em int64, venceu, elegivel bool) ResultadoOcorrencia {
		return ResultadoOcorrencia{Ocorrencia: o, Modelo: "covil_raizes", Categoria: "masmorra", Conta: 1, Em: em, Elegivel: elegivel, Venceu: venceu, Modos: ModosResultadoOcorrencia{R: 10}}
	}
	cnt := ContarOcorrencias([]ResultadoOcorrencia{
		mk("a", 1, true, true), mk("a", 1, true, true), mk("b", 2, true, true),
		mk("c", 3, true, true), mk("d", dia+1, true, true), mk("e", dia+2, false, true), mk("f", dia+3, true, false),
	})
	if cnt["masmorra:covil_raizes"] != (Contador{0, 3, 0, 0}) || cnt["tentativa:covil_raizes"] != (Contador{0, 5, 0, 0}) {
		t.Fatalf("contagem masmorra errada: %+v", cnt)
	}
	w := novoMundoFeitos(t, nil, 7, FaseMostrar, false)
	p := w.jogador("Ana")
	w.mundo.Conectar(p)
	fonte := &fonteSliceFeitos{lista: []ResultadoOcorrencia{mk("x", 1, false, true)}}
	w.mundo.Feitos.LigarOcorrencias(fonte, []Requisito{ReqMasmorras})
	w.avancar(1)
	if !slices.Equal(idsConq(w.banco, p), []string{"masmorra_covil_raizes_tentativa"}) || w.mundo.Feitos.Pessoal(p).Pontos != 0 {
		t.Fatalf("marca falhou: %v pts=%d", idsConq(w.banco, p), w.mundo.Feitos.Pessoal(p).Pontos)
	}
	fonte.lista = append(fonte.lista, mk("y", 2, true, true))
	w.mundo.Feitos.AoConcluir(p.D.ID)
	w.avancar(6)
	if w.mundo.Feitos.Pessoal(p).Pontos != 35 {
		t.Fatalf("esperava 35 pontos: %d", w.mundo.Feitos.Pessoal(p).Pontos)
	}

	// Enfeites, vistas e progresso 50%/90%.
	w2 := novoMundoFeitos(t, nil, 7, FaseMostrar, false)
	pa := w2.jogador("Ana")
	w2.mundo.Conectar(pa)
	w2.avancar(1)
	for i := 0; i < 150; i++ {
		w2.mundo.Feitos.Coletou(pa, "cobre", 100, pa.X, pa.Y)
	}
	w2.avancar(1)
	var marcos []string
	for _, ev := range pa.Eventos {
		if ev.Tipo == "conquista_progresso" {
			marcos = append(marcos, ev.Texto)
		}
	}
	if !slices.Equal(marcos, []string{"Veio aberto: 50% do caminho.", "Veio aberto: 90% do caminho."}) {
		t.Fatalf("marcos errados: %v", marcos)
	}
	quaseFeito(pa, "coleta:cobre", 60000, 0)
	w2.mundo.Feitos.Coletou(pa, "cobre", 1, pa.X, pa.Y)
	w2.mundo.Tick(w2.mundo.Agora + 50)
	efeitos := 0
	for _, e := range w2.mundo.Efeitos {
		if e.F["k"] == "conquista" {
			efeitos++
		}
	}
	if efeitos != 1 {
		t.Fatalf("esperava 1 efeito épico, got %d", efeitos)
	}
	if w2.mundo.Feitos.Enfeitar(pa, EnfeiteConquistas{TemDestaque: true, Destaque: []string{"coleta_ferro_1"}}).Ok {
		t.Fatal("não deveria destacar o que não tem")
	}
	tit := "coleta_cobre_3"
	if !w2.mundo.Feitos.Enfeitar(pa, EnfeiteConquistas{TemDestaque: true, Destaque: []string{"coleta_cobre_3"}, TemTitulo: true, Titulo: &tit}).Ok {
		t.Fatal("enfeite válido falhou")
	}
	fc := w2.mundo.Perfil("Ana").Conquistas
	if fc == nil || fc.Titulo == nil || *fc.Titulo != "Pedreira acordada" || fc.Total != 3 || fc.Pontos != 145 {
		t.Fatalf("ficha inesperada: %+v", fc)
	}
	w2.mundo.Feitos.MarcarVistas(pa)
	if w2.mundo.Feitos.Pessoal(pa).Novas != 0 {
		t.Fatal("marcar vistas não zerou novas")
	}
	if !w2.mundo.Feitos.Enfeitar(pa, EnfeiteConquistas{TemTitulo: true, Titulo: nil}).Ok || w2.mundo.Perfil("Ana").Conquistas.Titulo != nil {
		t.Fatal("limpar título falhou")
	}

	// Todas as 170 são alcançáveis.
	w3 := novoMundoFeitos(t, nil, 7, FaseMostrar, false)
	all := w3.jogador("Ana")
	w3.mundo.Conectar(all)
	w3.avancar(1)
	for _, c := range conquistasPrimeira() {
		for _, pt := range c.Partes {
			for _, k := range pt.Chaves {
				if _, ok := provado(all.D, k); ok {
					continue
				}
				if pt.Meta > totalFeito(all, k) {
					quaseFeito(all, k, pt.Meta, 0)
				}
			}
		}
	}
	for _, k := range ordemPericias {
		all.D.XP[Pericia(k)] = XpDoNivel(40)
	}
	all.D.Historia.Contratos = 300
	for id, q := range all.D.Quadros {
		if id == "vila" {
			q.Missao = 26
		} else {
			q.Missao = 0
		}
		q.Confianca = CONFIANCA[len(CONFIANCA)-1].Pontos
	}
	for _, id := range []string{"moinho", "porteira", "ladeira", "atalaia", "pouso", "salina", "abrigo"} {
		w3.mundo.Contratos.Quadro(all, id).Confianca = CONFIANCA[len(CONFIANCA)-1].Pontos
	}
	w3.mundo.Feitos.Entrou(all)
	w3.avancar(0.1)
	if len(idsConq(w3.banco, all)) != 170 || w3.mundo.Feitos.Pessoal(all).Pontos != 8435 {
		t.Fatalf("esperava 170/8435, got %d/%d", len(idsConq(w3.banco, all)), w3.mundo.Feitos.Pessoal(all).Pontos)
	}

	// Criatura fora da tabela comum (ex.: lobo_alfa) não quebra Feriu, Caiu nem Abateu.
	base := *criaturaViva(t, w3.mundo, "lobo")
	base.ID = "e1"
	base.Tipo = "lobo_alfa"
	base.Evento = "lobo_alfa:1"
	base.LutaDesde = w3.mundo.Agora
	base.Danos = map[int64]float64{all.D.ID: 50}
	w3.mundo.Criaturas = append(w3.mundo.Criaturas, &base)
	w3.mundo.Feitos.Feriu(all, &base, 50)
	w3.mundo.Feitos.Caiu(all)
	w3.mundo.Feitos.Abateu(&base)
	w3.mundo.Criaturas = w3.mundo.Criaturas[:len(w3.mundo.Criaturas)-1]
	if totalFeito(all, "abate:lobo_alfa") != 0 {
		t.Fatal("lobo_alfa não deveria contar como abate comum")
	}
}
