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
