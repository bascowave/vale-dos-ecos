package jogo

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

// comNome troca o nome do recado por um de mentira: o verdadeiro não se escreve aqui.
func comNome(t *testing.T, nome string) {
	t.Helper()
	antes := resumoDoNome
	s := sha256.Sum256([]byte(nome))
	resumoDoNome = hex.EncodeToString(s[:])
	t.Cleanup(func() { resumoDoNome = antes })
}

func TestRecadoCerto(t *testing.T) {
	comNome(t, "fulano")
	for texto, certo := range map[string]bool{
		"Fulano, pode descansar.":                true,
		"pode descansar, FULÂNO!":                true,
		"fulano o rei mandou dizer: descanse":    true,
		"pode descansar":                         false,
		"Fulano":                                 false,
		"Fulano, não pode descansar":             false,
		"Beltrano, pode descansar":               false,
		"":                                       false,
		"a b c d e f g h i j k fulano descansar": false,
		"fulanos podem descansar":                false,
	} {
		if recadoCerto(texto) != certo {
			t.Errorf("%q: esperado %v", texto, certo)
		}
	}
	if len(resumoDoNome) != 64 {
		t.Error("o resumo do nome não é um SHA-256")
	}
}

// diante põe o personagem no capítulo do recado, na etapa n, perto do Guardião.
func diante(t *testing.T, w *ambiente, p *Jogador, n int) (*CriaturaViva, *Quadro) {
	t.Helper()
	p.Conexoes = 1 // sem ninguém conectado, o personagem sai do mundo
	g := acharCriatura(w.mundo, "guardiao")
	q := w.mundo.Contratos.Quadro(p, "pouso")
	q.Missao, q.Etapa = len(Historias["pouso"].Missoes)-1, &EtapaQuadro{N: n, Regra: REGRA_DESAFIOS}
	for _, c := range w.mundo.Criaturas {
		if c != g { // só ele interessa aqui
			c.RenasceEm = w.mundo.Agora + 1e9
		}
	}
	for _, d := range [][2]int{{2, 0}, {-2, 0}, {0, 2}, {0, -2}, {2, 2}, {-2, -2}, {2, -2}, {-2, 2}} {
		if w.mundo.Mapa.Livre(g.X+d[0], g.Y+d[1]) {
			porEntidade(w.mundo, p, g.X+d[0], g.Y+d[1])
			return g, q
		}
	}
	t.Fatal("sem chão livre perto do Guardião")
	return nil, nil
}

func TestRecadoEntregueNaoViraLutaNemVaiAoChat(t *testing.T) {
	comNome(t, "fulano")
	w := novoMundo(t)
	p := w.jogador("Hugo")
	mestreContratos(t, p)
	g, q := diante(t, w, p, 2)
	x, y := g.X, g.Y
	w.avancar(20)
	if g.Alvo != nil || g.X != x || g.Y != y {
		t.Fatal("o Guardião tem de esperar parado por quem traz o recado")
	}
	falas := len(w.mundo.Falas)
	if r := w.mundo.Falar(p, "Fulano, pode descansar.", false, false); !r.Ok {
		t.Fatal(r.Erro)
	}
	if q.Etapa.N != 3 || g.Alvo != nil || g.RenasceEm != 0 || g.Vida != g.VidaMax {
		t.Errorf("etapa %d, alvo %v, renasce %d, vida %v", q.Etapa.N, g.Alvo, g.RenasceEm, g.Vida)
	}
	if len(w.mundo.Falas) != falas {
		t.Error("o recado foi parar no chat")
	}
	w.avancar(20, func() bool { return g.Alvo != nil })
	if g.Alvo != p {
		t.Error("entregue o recado, o chefe deveria voltar a guardar a cidade")
	}
}

func TestRecadoErradoComecaALuta(t *testing.T) {
	comNome(t, "fulano")
	w := novoMundo(t)
	p := w.jogador("Hugo")
	mestreContratos(t, p)
	g, q := diante(t, w, p, 2)
	falas := len(w.mundo.Falas)
	w.mundo.Falar(p, "Beltrano, pode descansar.", true, false)
	if g.Alvo != p || q.Etapa.N != 2 || len(w.mundo.Falas) != falas {
		t.Errorf("alvo %v, etapa %d, falas %d", g.Alvo, q.Etapa.N, len(w.mundo.Falas)-falas)
	}
}

func TestRecadoLongeNaoVazaNemConfirma(t *testing.T) {
	comNome(t, "fulano")
	w := novoMundo(t)
	p := w.jogador("Hugo")
	mestreContratos(t, p)
	_, q := diante(t, w, p, 2)
	porEntidade(w.mundo, p, 64, 88)
	certa := w.mundo.Falar(p, "Fulano, pode descansar", false, false)
	w.mundo.Agora += 2000
	errada := w.mundo.Falar(p, "Beltrano, pode descansar", false, false)
	if certa.Ok || certa.Erro != errada.Erro || len(w.mundo.Falas) != 0 || q.Etapa.N != 2 {
		t.Errorf("certa %+v, errada %+v, falas %d", certa, errada, len(w.mundo.Falas))
	}
	w.mundo.Agora += 2000
	if r := w.mundo.Falar(p, "bom dia", false, false); !r.Ok || len(w.mundo.Falas) != 1 {
		t.Error("conversa comum tem de ir ao chat")
	}
}

func TestChefeAtacaQuemNaoTrazORecado(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Hugo")
	mestreContratos(t, p)
	g, q := diante(t, w, p, 2)
	q.Etapa = nil
	w.avancar(20, func() bool { return g.Alvo != nil })
	if g.Alvo != p {
		t.Error("o Guardião deixou passar quem não traz nada")
	}
}

func TestEscutarPedeFicarParado(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Hugo")
	mestreContratos(t, p)
	_, q := diante(t, w, p, 1) // as ruínas pedem 12 segundos
	q.Etapa.N = 1
	acharCriatura(w.mundo, "guardiao").RenasceEm = w.mundo.Agora + 1e9
	w.avancar(8)
	if q.Etapa.N != 1 || q.Etapa.Feito < 5 {
		t.Fatalf("etapa %d, feito %d", q.Etapa.N, q.Etapa.Feito)
	}
	x, y := p.X, p.Y
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		if w.mundo.Mapa.Livre(x+d[0], y+d[1]) {
			porEntidade(w.mundo, p, x+d[0], y+d[1])
			break
		}
	}
	w.avancar(1.2)
	if q.Etapa.Feito > 1 {
		t.Errorf("andou e continuou contando: %d", q.Etapa.Feito)
	}
	w.avancar(15, func() bool { return q.Etapa.N == 2 })
	if q.Etapa.N != 2 {
		t.Errorf("etapa %d, feito %d", q.Etapa.N, q.Etapa.Feito)
	}
	ouviu := false
	for _, e := range p.Eventos {
		ouviu = ouviu || strings.HasPrefix(e.Texto, "No muro")
	}
	if !ouviu {
		t.Error("não leu o muro")
	}
}

func TestEscutarOuveTudoUmaVez(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Hugo")
	mestreContratos(t, p)
	q := w.mundo.Contratos.Quadro(p, "pouso")
	q.Missao, q.Etapa = 4, &EtapaQuadro{Regra: REGRA_DESAFIOS}
	p.Eventos = nil
	for range 61 { // o primeiro segundo só marca onde se está
		w.mundo.Contratos.escutar(p, lugarPorID("brejo"))
	}
	vistos := map[string]int{}
	for _, e := range p.Eventos {
		vistos[e.Texto]++
	}
	for _, s := range Sussurros {
		if vistos[s] != 1 {
			t.Errorf("%q ouvido %d vezes", s, vistos[s])
		}
	}
	if q.Etapa.N != 1 {
		t.Errorf("etapa %d", q.Etapa.N)
	}
}

// O brejo sussurra para quem ainda procura o recado e se cala para quem já o entregou.
func TestBrejoSeCalaDepoisDoRecado(t *testing.T) {
	w := novoMundo(t)
	brejo := lugarPorID("brejo")
	entra := func(nome string, missao, dx int) *Jogador {
		p := w.jogador(nome)
		p.Conexoes = 1
		p.X, p.Y = brejo.X+dx, brejo.Y
		w.mundo.Contratos.Quadro(p, "pouso").Missao = missao
		return p
	}
	sussurros := func() (l []Efeito) {
		w.mundo.Efeitos = nil
		for range 20 {
			w.mundo.sussurrar()
		}
		for _, e := range w.mundo.Efeitos {
			if e.F["k"] == "sussurro" {
				l = append(l, e)
			}
		}
		return l
	}
	fim := len(Historias["pouso"].Missoes)
	entra("Entregou", fim, -8)
	if n := len(sussurros()); n != 0 {
		t.Fatalf("o brejo ainda sussurrou %d vezes para quem entregou o recado", n)
	}
	procura := entra("Procura", fim-1, 8)
	l := sussurros()
	if len(l) != 20 {
		t.Fatalf("esperava 20 sussurros para quem procura, vieram %d", len(l))
	}
	for _, e := range l {
		if absInt(e.X-procura.X) > 5 {
			t.Fatalf("sussurro em (%d,%d), longe de quem procura", e.X, e.Y)
		}
	}
}
