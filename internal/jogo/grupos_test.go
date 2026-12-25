package jogo

// Porte de test/grupos.test.ts.

import (
	"strings"
	"testing"
)

func TestGruposConvidarAceitarSair(t *testing.T) {
	w := novoMundo(t)
	ana := w.jogador("Ana")
	bia := w.jogador("Bia")
	caio := w.jogador("Caio")
	w.mundo.Travar()
	defer w.mundo.Destravar()

	// Ana convida Bia.
	r := w.mundo.Grupos.Convidar(ana, "Bia")
	if !r.Ok {
		t.Fatalf("convidar: %+v", r)
	}
	if w.mundo.Grupos.De(bia) != nil {
		t.Fatal("Bia ainda não deveria estar no grupo")
	}
	convites := w.mundo.Grupos.ConvitesPara(bia)
	if len(convites) != 1 {
		t.Fatalf("convites de Bia: %+v", convites)
	}
	// Bia aceita.
	if r := w.mundo.Grupos.Responder(bia, true); !r.Ok {
		t.Fatalf("aceitar: %+v", r)
	}
	g := w.mundo.Grupos.De(ana)
	if g == nil || w.mundo.Grupos.De(bia) != g {
		t.Fatal("Bia e Ana deveriam dividir o mesmo grupo")
	}
	if len(w.mundo.Grupos.Presentes(g)) != 2 {
		t.Fatalf("presentes: %+v", w.mundo.Grupos.Presentes(g))
	}

	// Recusar convite.
	if r := w.mundo.Grupos.Convidar(ana, "Caio"); !r.Ok {
		t.Fatalf("convidar Caio: %+v", r)
	}
	if r := w.mundo.Grupos.Responder(caio, false); !r.Ok {
		t.Fatalf("recusar: %+v", r)
	}
	if w.mundo.Grupos.De(caio) != nil {
		t.Fatal("Caio recusou e não deveria estar no grupo")
	}

	// Ana sai: grupo fica com Bia.
	if r := w.mundo.Grupos.Sair(ana); !r.Ok {
		t.Fatalf("sair: %+v", r)
	}
	if w.mundo.Grupos.De(ana) != nil || w.mundo.Grupos.De(bia) != nil {
		t.Fatal("quando sobra uma só pessoa, o grupo se desfaz")
	}
	if r := w.mundo.Grupos.Sair(bia); r.Ok {
		t.Fatalf("Bia saiu junto com o grupo: %+v", r)
	}
	if w.mundo.Grupos.De(bia) != nil {
		t.Fatal("grupo desfeito não deixa ninguém dentro")
	}
}

func TestGruposExpulsarEChat(t *testing.T) {
	w := novoMundo(t)
	ana := w.jogador("Ana")
	bia := w.jogador("Bia")
	w.mundo.Travar()
	defer w.mundo.Destravar()

	_ = w.mundo.Grupos.Convidar(ana, "Bia")
	_ = w.mundo.Grupos.Responder(bia, true)

	// Fala do grupo fica registrada para os membros.
	f := Fala{De: ana.D.Nome, ID: ana.D.ID, Texto: "vamos ao norte", T: w.mundo.Agora}
	g := w.mundo.Grupos.De(ana)
	w.mundo.Grupos.RegistrarFala(g, f)
	if falas := w.mundo.Grupos.FalasDe(ana); len(falas) == 0 || falas[len(falas)-1].Texto != "vamos ao norte" {
		t.Fatalf("falas: %+v", w.mundo.Grupos.FalasDe(ana))
	}

	// Quem não é líder não expulsa; líder expulsa.
	if r := w.mundo.Grupos.Expulsar(bia, "Ana"); r.Ok {
		t.Fatal("Bia não é líder, não pode expulsar Ana")
	}
	if r := w.mundo.Grupos.Expulsar(ana, "Bia"); !r.Ok {
		t.Fatalf("expulsar: %+v", r)
	}
	if w.mundo.Grupos.De(bia) != nil {
		t.Fatal("Bia expulsa deveria sair do grupo")
	}
	if r := w.mundo.Grupos.Expulsar(ana, "Bia"); r.Ok {
		t.Fatal("expulsar quem não está no grupo deveria falhar")
	}
}

func TestGruposConviteInvalido(t *testing.T) {
	w := novoMundo(t)
	ana := w.jogador("Ana")
	w.mundo.Travar()
	defer w.mundo.Destravar()

	if r := w.mundo.Grupos.Convidar(ana, "Ninguem"); r.Ok {
		t.Fatal("convidar nome inexistente deveria falhar")
	}
	if r := w.mundo.Grupos.Convidar(ana, "Ana"); r.Ok {
		t.Fatal("convidar a si mesma deveria falhar")
	}
	if r := w.mundo.Grupos.Convidar(ana, "Bia"); r.Ok {
		t.Fatal("convidar Bia sem conta deveria falhar")
	}
	if r := w.mundo.Grupos.Responder(ana, true); r.Ok {
		t.Fatal("aceitar sem convite deveria falhar")
	}
	_ = strings.TrimSpace("")
	_ = ResumirGrupo
}

func formarGrupo(t *testing.T, w *ambiente, lider *Jogador, outros ...*Jogador) *Grupo {
	t.Helper()
	for _, o := range outros {
		if r := w.mundo.Grupos.Convidar(lider, o.D.Nome); !r.Ok {
			t.Fatalf("convidar: %+v", r)
		}
		if r := w.mundo.Grupos.Responder(o, true); !r.Ok {
			t.Fatalf("aceitar: %+v", r)
		}
	}
	return w.mundo.Grupos.De(lider)
}

// O número do grupo pode ser igual ao da conta de quem luta por fora: os prêmios não podem se misturar.
func TestGruposNaoSeMisturamComQuemEstaDeFora(t *testing.T) {
	premios := func(mesmoNumero bool) [4]int {
		w := novoMundo(t)
		ana, bia, caio, duda := w.jogador("Ana"), w.jogador("Bia"), w.jogador("Caio"), w.jogador("Duda")
		w.mundo.Grupos.Proximo = 1000
		if mesmoNumero {
			w.mundo.Grupos.Proximo = ana.D.ID
		}
		formarGrupo(t, w, bia, caio, duda)
		c := acharCriatura(w.mundo, "guardiao")
		todos := [4]*Jogador{ana, bia, caio, duda}
		for i, p := range todos {
			p.D.XP[PericiaCombate] = XpDoNivel(26)
			porEntidade(w.mundo, p, c.X+1+i%2, c.Y+i/2)
		}
		c.Danos[ana.D.ID], c.Danos[bia.D.ID], c.Danos[caio.D.ID] = c.VidaMax*0.1, c.VidaMax*0.6, c.VidaMax*0.3
		w.mundo.abater(c)
		var out [4]int
		for i, p := range todos {
			out[i] = p.D.XP[PericiaCombate] - XpDoNivel(26)
		}
		return out
	}
	igual, diferente := premios(true), premios(false)
	if igual != diferente {
		t.Fatalf("o número do grupo mudou os prêmios: %v, e deveria ser %v", igual, diferente)
	}
	if igual[0] >= igual[1] || igual[3] != igual[1] {
		t.Fatalf("quem está de fora recebe só a sua parte, e o grupo divide por igual: %v", igual)
	}
}

func TestGruposLiderancaPassaQuandoOLiderSome(t *testing.T) {
	w := novoMundo(t)
	ana, bia, caio := w.jogador("Ana"), w.jogador("Bia"), w.jogador("Caio")
	w.jogador("Duda")
	for _, p := range w.mundo.Jogadores {
		p.Conexoes = 1
	}
	g := formarGrupo(t, w, ana, bia, caio)
	fora := func() bool { return w.mundo.Jogadores[ana.D.ID] == nil }

	// Uma queda curta não tira a liderança.
	w.mundo.Desconectar(ana)
	w.avancar(120, fora)
	if !fora() {
		t.Fatal("Ana deveria ter saído do vale")
	}
	w.avancar(40)
	ana = w.mundo.Entrar(ana.D.ID)
	ana.Conexoes = 1
	w.avancar(90)
	if g.Lider != ana.D.ID {
		t.Fatal("Ana voltou a tempo e deveria continuar liderando")
	}

	w.mundo.Desconectar(ana)
	w.avancar(120, fora)
	w.avancar(62)
	if g.Lider != bia.D.ID {
		t.Fatalf("Bia deveria liderar, e quem lidera é %d", g.Lider)
	}
	matchRE(t, ultimo(caio, "grupo"), "quem lidera é Bia")
	if len(g.Membros) != 3 {
		t.Fatalf("Ana continua no grupo: %+v", g.Membros)
	}
	if r := w.mundo.Grupos.Convidar(bia, "Duda"); !r.Ok {
		t.Fatalf("quem passou a liderar pode convidar: %+v", r)
	}
	if NewGrupos(w.mundo, w.banco).Todos[g.ID].Lider != bia.D.ID {
		t.Fatal("a nova liderança deveria estar gravada")
	}
}
