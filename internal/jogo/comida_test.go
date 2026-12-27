package jogo

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func cacadorSemComida(w *ambiente, nome string, combate int) *Jogador {
	p := w.jogador(nome)
	p.Conexoes = 1
	p.D.XP[PericiaCombate] = XpDoNivel(combate)
	p.D.Mochila = map[string]int{}
	p.D.Cofre = map[string]int{}
	p.D.Vida = float64(w.mundo.VidaMaxima(p))
	return p
}

func cacando(t *testing.T, w *ambiente, p *Jogador, alvo string, n int, segundos float64) {
	t.Helper()
	pl := plano([]Passo{{Acao: "cacar", Alvo: ptrStr(alvo), Quantidade: ptrInt(n)}})
	if r := w.mundo.IniciarPlano(p, pl, "agente"); !r.Ok {
		t.Fatal(r.Erro)
	}
	w.avancar(segundos, func() bool { return p.D.Plano == nil })
}

// Sem comida e sem vencer nada, o plano para num lugar seguro e diz por quê, em vez de ir e voltar sem fim.
func TestPlanoParaQuandoAComidaAcaba(t *testing.T) {
	for _, comCofre := range []bool{false, true} {
		w := novoMundo(t)
		p := cacadorSemComida(w, "Faminto", 28)
		if comCofre {
			p.D.Cofre["pao"] = 10
		}
		cacando(t, w, p, "caranguejo", 50, 3600)
		if p.D.Plano != nil {
			t.Fatalf("depois de uma hora o plano ainda vai e volta: %+v", p.D.Plano)
		}
		fim := fimDe(p)
		if !strings.Contains(fim, "a comida acabou") || strings.Contains(fim, "pela guarda") {
			t.Fatalf("fim: %q", fim)
		}
		if strings.Contains(fim, "do cofre") != comCofre {
			t.Fatalf("cofre com comida = %v, mas o fim diz %q", comCofre, fim)
		}
		// A tela corta avisos com mais de 120 letras, e com guarda o começo é mais longo.
		if n := utf8.RuneCountInString(fim) + len(" pela guarda"); n > 120 {
			t.Fatalf("o aviso tem %d letras e sairia cortado: %q", n, fim)
		}
		if !w.mundo.Mapa.Seguro(p.X, p.Y) || p.RenasceEm != 0 {
			t.Fatalf("parou fora de lugar seguro, em (%d,%d)", p.X, p.Y)
		}
	}
}

// Quem vence sem comida não é interrompido.
func TestSemComidaMasVencendoSegue(t *testing.T) {
	w := novoMundo(t)
	p := cacadorSemComida(w, "Forte", 28)
	cacando(t, w, p, "rato", 40, 3600)
	if fim := fimDe(p); !strings.HasPrefix(fim, "plano_concluido") {
		t.Fatalf("fim: %q", fim)
	}
}

// Quem come o último pedaço no meio da caçada é avisado uma vez.
func TestAvisaQuandoAComidaAcaba(t *testing.T) {
	w := novoMundo(t)
	p := cacadorSemComida(w, "Avisado", 28)
	p.D.Mochila["pao"] = 2
	avisos := 0
	pl := plano([]Passo{{Acao: "cacar", Alvo: ptrStr("caranguejo"), Quantidade: ptrInt(50)}})
	if r := w.mundo.IniciarPlano(p, pl, "agente"); !r.Ok {
		t.Fatal(r.Erro)
	}
	var visto int64
	w.avancar(3600, func() bool {
		for _, e := range p.Eventos {
			if e.Seq > visto {
				visto = e.Seq
				if strings.HasPrefix(e.Texto, "A comida da mochila acabou") {
					avisos++
				}
			}
		}
		return p.D.Plano == nil
	})
	if avisos != 1 {
		t.Fatalf("esperava 1 aviso, vieram %d", avisos)
	}
}
