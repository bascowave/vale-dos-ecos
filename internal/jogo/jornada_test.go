package jogo

import (
	"encoding/json"
	"strings"
	"testing"
)

// executavel exige que um plano sugerido passe na conferência que a pessoa vai enfrentar ao confirmar.
func executavel(t *testing.T, w *ambiente, p *Jogador, pl *Plano, onde string) {
	t.Helper()
	if pl == nil {
		return
	}
	if v := w.mundo.PreverPlano(p, *pl); !v.Pode {
		t.Errorf("%s: plano sugerido não passa: %+v", onde, v.Avisos)
	}
}

func TestJornadaContaNovaPercorreAsLicoes(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Novata")
	w.mundo.Conectar(p)
	j := DadosJornada(w.mundo, p)
	if !j.Primeiros || len(j.Feitas) != 0 || j.Objetivo == nil || j.Objetivo.ID != "licao:andar" {
		t.Fatalf("começo: %+v", j)
	}
	if licoes := w.mundo.Licoes(p); len(licoes) != len(PrimeirosLista)+1 {
		t.Fatalf("lições: %d", len(licoes))
	}
	for _, l := range w.mundo.Licoes(p) {
		executavel(t, w, p, l.Plano, l.ID)
		if l.Destravar != nil {
			executavel(t, w, p, l.Destravar.Plano, l.ID+" destravar")
		}
	}
	// Segue o que o cartão manda até acabar, como faria quem só aperta o botão.
	w.mundo.IrPara(p, p.X+2, p.Y)
	w.avancar(5)
	vistas := map[string]bool{}
	for i := 0; i < 20 && p.D.Primeiros != nil; i++ {
		o := DadosJornada(w.mundo, p).Objetivo
		if o == nil {
			t.Fatal("sem objetivo com lições em aberto")
		}
		vistas[o.ID] = true
		pl := o.Plano
		if pl == nil && o.Destravar != nil {
			pl = o.Destravar.Plano
		}
		switch {
		case o.ID == "licao:cura" && pl == nil:
			for k := range p.D.Mochila {
				if ITENS[k].Cura > 0 {
					w.mundo.Comer(p, k)
					break
				}
			}
		case o.Contrato != nil:
			if r := w.mundo.Contratos.Aceitar(p, *o.Contrato); !r.Ok {
				t.Fatal(r.Erro)
			}
		case pl != nil:
			x := *pl
			if x.Repetir == 0 {
				x.Repetir = 1
			}
			if r := w.mundo.IniciarPlano(p, x, "humano"); !r.Ok {
				t.Fatalf("%s: %s", o.ID, r.Erro)
			}
			w.avancar(1200, func() bool { return p.D.Plano == nil })
			if f := p.D.Sessao.Fins; len(f) > 0 && f[len(f)-1].Como != "concluido" {
				t.Fatalf("%s: %+v", o.ID, f[len(f)-1])
			}
		default:
			t.Fatalf("lição sem saída: %+v", o)
		}
	}
	if p.D.Primeiros != nil {
		t.Fatalf("não terminou: %v (vistas %v)", *p.D.Primeiros, vistas)
	}
	o := DadosJornada(w.mundo, p)
	if o.Primeiros || o.Objetivo == nil || strings.HasPrefix(o.Objetivo.ID, "licao:") {
		t.Fatalf("depois das lições deveria vir um objetivo do jogo: %+v", o.Objetivo)
	}
}

func TestJornadaRespeitaQuemJaJogava(t *testing.T) {
	d := &DadosPersonagem{
		XP:        map[Pericia]int{PericiaCombate: 50, PericiaCorte: 10, PericiaOficio: 5},
		Primeiros: &[]string{"andar", "coletar"}, Equipado: map[Slot]string{SlotArma: "espada_treino"},
	}
	acertarPrimeiros(d)
	if got := strings.Join(*d.Primeiros, ","); got != "andar,combate,coletar,fabricar" {
		t.Fatalf("evidência: %s", got)
	}
	d.Primeiros = nil // terminou ou dispensou: nada reabre sozinho
	acertarPrimeiros(d)
	if d.Primeiros != nil {
		t.Fatal("reabriu os primeiros passos de quem já tinha terminado")
	}
	w := novoMundo(t)
	p := w.jogador("Antiga")
	w.mundo.DispensarPrimeiros(p)
	if DadosJornada(w.mundo, p).Primeiros {
		t.Fatal("dispensar não fechou")
	}
	if r := w.mundo.RetomarPrimeiros(p); !r.Ok || p.D.Primeiros == nil {
		t.Fatal("retomar não reabriu")
	}
}

func TestJornadaObjetivoEmTodosOsNiveis(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Escada")
	p.D.Primeiros = nil
	for nivel := 1; nivel <= NIVEL_MAXIMO; nivel += 3 {
		for per := range PERICIAS {
			p.D.XP[Pericia(per)] = XpDoNivel(nivel)
		}
		for _, o := range ListarObjetivos(w.mundo, p) {
			g := w.mundo.guiar(p, o)
			executavel(t, w, p, g.Plano, g.ID)
			if g.Destravar != nil {
				executavel(t, w, p, g.Destravar.Plano, g.ID+" destravar")
			}
			if g.Estado == "bloqueado" && g.Destravar == nil {
				t.Errorf("nível %d: %s bloqueado sem dizer como destravar: %+v", nivel, g.ID, g.Requisitos)
			}
		}
	}
}

func TestPreviaNaoMudaNada(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Previa")
	atual := planoNome("Lenha", []Passo{passoDe("coletar", "pinheiro", 50)}, 0)
	if r := w.mundo.IniciarPlano(p, atual, "humano"); !r.Ok {
		t.Fatal(r.Erro)
	}
	antes, _ := json.Marshal(p.D)
	nEventos := len(p.Eventos)
	v := w.mundo.PreverPlano(p, planoNome("Ratos", []Passo{passoDe("cacar", "rato", 5), passoItem("fabricar", "lambari_assado", 3)}, 2))
	if v.Pode || len(v.Avisos) == 0 || v.Avisos[0].Passo != 2 {
		t.Fatalf("sem lambari não dá para assar: %+v", v)
	}
	v = w.mundo.PreverPlano(p, planoNome("Ratos", []Passo{passoDe("cacar", "Rato", 5)}, 2))
	if !v.Pode || v.Substitui != "Lenha" || v.Interrompe != "rodando" || len(v.Passos) != 1 || v.Ganho.XP["combate"] != 10*CRIATURAS["rato"].XP {
		t.Fatalf("prévia: %+v", v)
	}
	if *v.Plano.Passos[0].Alvo != "rato" {
		t.Fatalf("plano devolvido sem o nome resolvido: %s", *v.Plano.Passos[0].Alvo)
	}
	if v = w.mundo.PreverPlano(p, atual); v.Escopo != "volta" || !strings.Contains(v.Total, "sem fim") {
		t.Fatalf("rotina sem fim: %+v", v)
	}
	if v = w.mundo.PreverPlano(p, plano([]Passo{passoDe("cacar", "unicornio", 1)})); v.Pode || len(v.Avisos) == 0 {
		t.Fatalf("alvo inexistente: %+v", v)
	}
	if depois, _ := json.Marshal(p.D); string(depois) != string(antes) || len(p.Eventos) != nEventos {
		t.Fatal("a prévia mudou o personagem")
	}
}

func TestPausaSegura(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Pausa")
	if r := w.mundo.PausarEmSeguranca(p); r.Ok {
		t.Fatal("não há o que pausar")
	}
	p.D.AgentePermitido = true
	if r := w.mundo.IniciarPlano(p, plano([]Passo{passoDe("cacar", "rato", 40)}, 0), "agente"); !r.Ok {
		t.Fatal(r.Erro)
	}
	w.avancar(300, func() bool { return !w.mundo.Mapa.Seguro(p.X, p.Y) && w.mundo.Atividade(p) == AtividadeLutando })
	if r := w.mundo.PausarEmSeguranca(p); !r.Ok {
		t.Fatal(r.Erro)
	}
	if p.D.Plano.Situacao != "rodando" || w.mundo.AgentePode(p) == "" {
		t.Fatal("a pausa pedida deveria segurar o agente e continuar andando")
	}
	w.avancar(180, func() bool { return p.D.Plano.Situacao == "pausado" })
	if p.D.Plano.Situacao != "pausado" || !w.mundo.Mapa.Seguro(p.X, p.Y) || p.D.Plano.Pausar || !p.Assumido {
		t.Fatalf("pausa: %+v em %d,%d", p.D.Plano, p.X, p.Y)
	}
	w.mundo.Retomar(p)
	if p.D.Plano.Situacao != "rodando" || w.mundo.AgentePode(p) != "" {
		t.Fatal("devolver deveria soltar o plano")
	}
}

func BenchmarkJornada(b *testing.B) {
	banco, _ := Abrir(":memory:")
	defer banco.Fechar()
	m := NewMundo(banco, &OpcoesMundo{Agora: 1_800_000_000_000, Sorte: CriarSorteio(1)})
	id, _, _ := banco.CriarConta("Medida", "senha-de-teste")
	p := m.Entrar(id)
	p.D.Primeiros = nil
	for i := range p.D.Contratos {
		p.D.Contratos[i].Aceito = i < CONTRATOS_ACEITOS
	}
	b.ReportAllocs()
	for b.Loop() {
		DadosJornada(m, p)
	}
}

// O material que vira peça não conta como ganho: só o que sobra, e o que sai do estoque aparece negativo.
func TestPreviaDescontaOMaterialDaReceita(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Assador")
	p.D.Cofre["lambari"] = 2
	v := w.mundo.PreverPlano(p, planoNome("Peixe", []Passo{passoDe("coletar", "cardume_lambari", 3), passoItem("fabricar", "lambari_assado", 5)}, 1))
	if !v.Pode || v.Ganho.Itens["lambari"] != -2 || v.Ganho.Itens["lambari_assado"] != 5 {
		t.Fatalf("ganho sem o saldo do material: %+v", v)
	}
}
