package jogo

import (
	"strings"
	"testing"
)

// cenaRevanche deixa o personagem com os capítulos dos desafios já vencidos.
func cenaRevanche(t *testing.T) (*ambiente, *Jogador) {
	a := novoMundo(t)
	p := a.jogador("Revanchista")
	p.Conexoes = 1 // continua no vale depois que o plano termina
	for _, id := range []string{"gosma_mae", "rebenta_forno", "orelha_rasgada", "capataz"} {
		q, cap, ok := origemDoDesafio(id)
		exigir(t, ok, id)
		a.mundo.Contratos.Quadro(p, q).Missao = cap + 1
	}
	p.D.XP[PericiaCombate] = XpDoNivel(40)
	p.D.Equipado = map[Slot]string{SlotArma: "espada_estelar", SlotArmadura: "cota_estelar"}
	p.D.Vida = float64(a.mundo.VidaMaxima(p))
	p.D.Mochila = map[string]int{"pao": 3}
	return a, p
}

func passoRevanche(alvo string) Passo { return Passo{Acao: "desafio", Alvo: ptrStr(alvo)} }

func conferir(a *ambiente, p *Jogador, passos ...Passo) (erros, avisos string) {
	_, e, v, _ := a.mundo.ConferirPlano(p, plano(passos))
	return strings.Join(e, " | "), strings.Join(v, " | ")
}

func venceuHoje(a *ambiente, p *Jogador, ids ...string) {
	p.D.Revanches = map[string]int{}
	for _, id := range ids {
		p.D.Revanches[id] = a.mundo.Contratos.Ciclo()
	}
}

func TestRevancheIndisponivelNaConferencia(t *testing.T) {
	a, p := cenaRevanche(t)

	if e, v := conferir(a, p, passoRevanche("gosma_mae")); strings.Contains(e+v, "(desafio)") {
		t.Fatalf("revanche disponível não pede aviso: %q %q", e, v)
	}
	venceuHoje(a, p, "gosma_mae")
	if e, _ := conferir(a, p, passoRevanche("gosma_mae")); !strings.Contains(e, "já venceu a revanche") {
		t.Fatalf("já vencida hoje: %q", e)
	}
	venceuHoje(a, p, "rebenta_forno", "orelha_rasgada", "capataz")
	if e, _ := conferir(a, p, passoRevanche("gosma_mae")); !strings.Contains(e, "3 revanches premiadas") {
		t.Fatalf("cota 3/3: %q", e)
	}
	novo := a.jogador("Sem missao")
	if e, _ := conferir(a, novo, passoRevanche("gosma_mae")); !strings.Contains(e, "não é a etapa atual") {
		t.Fatalf("fora da etapa: %q", e)
	}
	// Com outro passo útil o plano é aceito, só com aviso.
	coletar := Passo{Acao: "esperar", Segundos: ptrInt(1)}
	e, v := conferir(a, p, passoRevanche("gosma_mae"), coletar)
	if e != "" || !strings.Contains(v, "O passo será pulado") {
		t.Fatalf("plano com outros passos: erros=%q avisos=%q", e, v)
	}
	venceuHoje(a, p)
	if e, v := conferir(a, p, passoRevanche("gosma_mae"), passoRevanche("gosma_mae")); e != "" || !strings.Contains(v, "já enfrenta") {
		t.Fatalf("alvo repetido: %q %q", e, v)
	}
	venceuHoje(a, p, "rebenta_forno", "orelha_rasgada")
	if e, v := conferir(a, p, passoRevanche("gosma_mae"), passoRevanche("capataz")); e != "" || !strings.Contains(v, "passa das 3 revanches") {
		t.Fatalf("cota somando o plano: %q %q", e, v)
	}
	// Na virada do quadro, volta a valer.
	venceuHoje(a, p, "gosma_mae")
	a.mundo.Agora += CICLO_CONTRATOS
	if e, v := conferir(a, p, passoRevanche("gosma_mae")); strings.Contains(e+v, "(desafio)") {
		t.Fatalf("depois da virada: %q %q", e, v)
	}
}

// executarSemConferir liga o plano como se a revanche tivesse ficado indisponível no caminho.
func executarSemConferir(t *testing.T, a *ambiente, p *Jogador, passos ...Passo) (texto, como string) {
	exigir(t, a.mundo.IniciarPlano(p, plano(passos), "agente").Ok, "iniciar")
	venceuHoje(a, p, "gosma_mae")
	a.avancar(120, func() bool { return p.D.Plano == nil })
	for _, ev := range p.Eventos {
		if ev.Tipo == "plano_concluido" || ev.Tipo == "plano_falhou" {
			texto, como = ev.Texto, ev.Tipo
		}
	}
	return
}

func TestRevancheIndisponivelNaExecucao(t *testing.T) {
	a, p := cenaRevanche(t)
	a.mundo.Moderacao, _ = NewModeracao(a.mundo, nil)
	p.Eventos = nil
	ouro, vida, pao := p.D.Ouro, p.D.Vida, p.D.Mochila["pao"]
	texto, como := executarSemConferir(t, a, p, passoRevanche("gosma_mae"))
	if como != "plano_falhou" || !strings.Contains(texto, "Nenhuma luta aconteceu. Passo 1, sem luta: Você já venceu a revanche") {
		t.Fatalf("plano só de desafio: %s %q", como, texto)
	}
	if p.D.Ouro != ouro || p.D.Vida != vida || p.D.Mochila["pao"] != pao {
		t.Fatalf("sem luta não pode mexer em ouro, vida e mochila")
	}
	if n := len(a.mundo.Moderacao.falhas[p.D.ID]); n != 0 {
		t.Fatalf("revanche indisponível contou para alerta de defeito: %d", n)
	}

	venceuHoje(a, p)
	p.Eventos = nil
	texto, como = executarSemConferir(t, a, p, passoRevanche("gosma_mae"), Passo{Acao: "esperar", Segundos: ptrInt(1)})
	if como != "plano_concluido" || !strings.Contains(texto, "Ficou pendente: passo 1, sem luta:") {
		t.Fatalf("plano com outros passos: %s %q", como, texto)
	}
}

// Venceu na primeira volta e pulou a segunda: a rotina cumpriu o que dava, sem pendência.
func TestRevancheVencidaNoPlanoNaoViraPendencia(t *testing.T) {
	a, p := cenaRevanche(t)
	p.D.Mochila = map[string]int{"pao": 40}
	exigir(t, a.mundo.IniciarPlano(p, plano([]Passo{passoRevanche("gosma_mae")}, 2), "agente").Ok, "iniciar")
	a.avancar(900, func() bool { return a.mundo.Desafios.lutaDe(p) != nil })
	l := a.mundo.Desafios.lutaDe(p)
	exigir(t, l != nil, "a luta deveria ter começado")
	l.c.Danos[p.D.ID] = l.c.VidaMax
	a.mundo.Desafios.AoAbater(l.c)
	a.avancar(120, func() bool { return p.D.Plano == nil })
	exigir(t, a.mundo.Desafios.RevancheVencidaHoje(p, "gosma_mae"), "a luta deveria ter sido vencida")
	for _, ev := range p.Eventos {
		if ev.Tipo == "plano_falhou" || ev.Tipo == "plano_concluido" {
			if ev.Tipo != "plano_concluido" || strings.Contains(ev.Texto, "pendente") {
				t.Fatalf("fim do plano: %s %q", ev.Tipo, ev.Texto)
			}
			return
		}
	}
	t.Fatalf("o plano não terminou: %+v", p.D.Plano)
}
