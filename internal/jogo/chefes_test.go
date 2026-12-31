package jogo

import (
	"path/filepath"
	"strings"
	"testing"
)

func novoMundoArquivo(t *testing.T, arq string, seed uint32, agora int64, eventos bool) *ambiente {
	t.Helper()
	banco, err := Abrir(arq)
	if err != nil {
		t.Fatalf("Abrir: %v", err)
	}
	mundo := NewMundo(banco, &OpcoesMundo{Agora: agora, Sorte: CriarSorteio(seed), Eventos: eventos})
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
			mundo.Efeitos = nil
			if parar != nil && parar() {
				break
			}
		}
		return float64(mundo.Agora-ini) / 1000
	}
	return a
}

func acharCriatura(m *Mundo, tipo string) *CriaturaViva {
	for _, c := range m.Criaturas {
		if c.Tipo == tipo {
			return c
		}
	}
	return nil
}

func TestChefeAbatidoSobreviveReinicio(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "vale.db")
	a := novoMundoArquivo(t, arq, 7, 1_800_000_000_000, false)
	p := a.jogador("Ana")
	c := acharCriatura(a.mundo, "guardiao")
	if c == nil {
		t.Fatal("guardiao não encontrado")
	}
	p.D.XP[PericiaCombate] = XpDoNivel(40)
	p.D.Vida = float64(a.mundo.VidaMaxima(p))
	porEntidade(a.mundo, p, c.X+1, c.Y)
	c.Danos[p.D.ID] = c.VidaMax - 1
	c.Vida = 1
	a.mundo.Mirar(p, c.ID)
	a.avancar(5, func() bool { return c.RenasceEm != 0 })
	if c.RenasceEm == 0 {
		t.Fatal("guardiao deveria ter caído")
	}
	volta := c.RenasceEm
	ouro := p.D.Ouro
	morreu := a.mundo.Agora
	_ = a.banco.Fechar()

	b := novoMundoArquivo(t, arq, 8, morreu+5000, false)
	g := acharCriatura(b.mundo, "guardiao")
	if g.RenasceEm != volta || g.Vida != 0 {
		t.Fatalf("guardiao deveria continuar abatido: renasce=%d/%d vida=%v", g.RenasceEm, volta, g.Vida)
	}
	if s := acharCriatura(b.mundo, "soberano"); s.Vida != float64(CRIATURAS["soberano"].Vida) {
		t.Fatalf("soberano não deveria mudar: %v", s.Vida)
	}
	pb := b.mundo.Entrar(p.D.ID)
	if pb.D.Ouro != ouro {
		t.Fatalf("saque não foi gravado junto: %d != %d", pb.D.Ouro, ouro)
	}
	if pb.D.Historia == nil || pb.D.Historia.Abates["guardiao"] != 1 {
		t.Fatalf("abate não gravado: %+v", pb.D.Historia)
	}
	b.mundo.Tick(volta - 50)
	if g.RenasceEm == 0 {
		t.Fatal("guardiao renasceu cedo demais")
	}
	b.mundo.Tick(volta + 50)
	if g.RenasceEm != 0 || g.Vida != float64(CRIATURAS["guardiao"].Vida) {
		t.Fatalf("guardiao deveria ter renascido: renasce=%d vida=%v", g.RenasceEm, g.Vida)
	}
	_ = b.banco.Fechar()

	d := novoMundoArquivo(t, arq, 9, volta+60_000, false)
	defer d.banco.Fechar()
	if gd := acharCriatura(d.mundo, "guardiao"); gd.Vida != float64(CRIATURAS["guardiao"].Vida) {
		t.Fatalf("venceu com servidor desligado: %v", gd.Vida)
	}
}

func TestChefeEmLutaContinuaERecupera(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "vale.db")
	a := novoMundoArquivo(t, arq, 7, 1_800_000_000_000, false)
	p := a.jogador("Ana")
	c := acharCriatura(a.mundo, "soberano")
	c.Vida = 9000
	c.Danos[p.D.ID] = 12_000
	c.LutaDesde = a.mundo.Agora - 90_000
	c.Invocou = 2
	a.mundo.SalvarTudo()
	_ = a.banco.Fechar()

	b := novoMundoArquivo(t, arq, 8, 1_800_000_010_000, false)
	defer b.banco.Fechar()
	s := acharCriatura(b.mundo, "soberano")
	if s.Vida != 9000 || s.Danos[p.D.ID] != 12_000 || s.Invocou != 2 || b.mundo.Agora-s.LutaDesde != 90_000 {
		t.Fatalf("estado do chefe não voltou igual: vida=%v dano=%v inv=%d luta=%d", s.Vida, s.Danos[p.D.ID], s.Invocou, b.mundo.Agora-s.LutaDesde)
	}
	b.avancar(55)
	if s.Vida != 9000 {
		t.Fatalf("recuperou cedo demais: %v", s.Vida)
	}
	b.avancar(30)
	if s.Vida != float64(CRIATURAS["soberano"].Vida) || len(s.Danos) != 0 {
		t.Fatalf("deveria ter recuperado: vida=%v danos=%d", s.Vida, len(s.Danos))
	}
}

func TestAtomicoRollbackEEconomia(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Ana")
	antesOuro := p.D.Ouro
	antesEv := len(p.Eventos)
	antesFrag := p.D.Fragmentos
	err := w.mundo.Atomico([]int64{p.D.ID}, func() error {
		w.mundo.GanharXp(p, PericiaCombate, 50_000)
		w.mundo.GanharOuro(p, 99, "teste")
		w.mundo.Guardar(p, "couro", 5)
		p.D.Fragmentos = 3
		w.mundo.Evento(p, "x", "não pode sair")
		return errFalhaDisco
	})
	if err == nil {
		t.Fatal("esperava erro do Atomico")
	}
	if p.D.Ouro != antesOuro || p.D.Fragmentos != antesFrag || len(p.Eventos) != antesEv || p.D.Cofre["couro"] != 0 {
		t.Fatalf("Atomico deixou rastro: ouro=%d frag=%d ev=%d couro=%d", p.D.Ouro, p.D.Fragmentos, len(p.Eventos), p.D.Cofre["couro"])
	}
	dia := InicioDoDia(w.mundo.Agora)
	w.mundo.SalvarTudo()
	if eco, _ := w.banco.Economia(dia); len(eco) != 0 {
		t.Fatalf("economia deveria estar vazia após rollback: %+v", eco)
	}

	_ = w.mundo.Atomico([]int64{p.D.ID}, func() error {
		w.mundo.Evento(p, "x", "agora sim")
		return nil
	})
	if len(p.Eventos) == 0 || p.Eventos[len(p.Eventos)-1].Texto != "agora sim" {
		t.Fatal("aviso retido não saiu no commit")
	}

	w.mundo.GanharOuro(p, 100, "contratos")
	w.mundo.SalvarTudo()
	w.mundo.GanharOuro(p, 50, "contratos")
	w.mundo.GastarOuro(p, 30, "mercadora")
	w.mundo.SalvarTudo()
	w.mundo.SalvarTudo()
	eco, err := w.banco.Economia(dia)
	if err != nil || len(eco) != 2 {
		t.Fatalf("economia inesperada: %+v %v", eco, err)
	}
	if eco[0].Origem != "contratos" || eco[0].Criado != 150 || eco[0].Destruido != 0 {
		t.Fatalf("contratos errado: %+v", eco[0])
	}
	if eco[1].Origem != "mercadora" || eco[1].Criado != 0 || eco[1].Destruido != 30 {
		t.Fatalf("mercadora errado: %+v", eco[1])
	}
}

var errFalhaDisco = errDiscoSimulado("disco")

type errDiscoSimulado string

func (e errDiscoSimulado) Error() string { return string(e) }

func TestCriaturaEventoIsoladaEDesligado(t *testing.T) {
	// Eventos ligados: criatura de evento fica fora das listas e do bando.
	arq := filepath.Join(t.TempDir(), "ev.db")
	w := novoMundoArquivo(t, arq, 7, 1_800_000_000_000, true)
	defer w.banco.Fechar()
	p := w.jogador("Ana")
	p.D.XP[PericiaCombate] = XpDoNivel(12)
	p.D.Vida = float64(w.mundo.VidaMaxima(p))
	l := acharCriatura(w.mundo, "lobo")
	antesPts := len(w.mundo.Pontos("cacar", "lobo"))
	e := w.mundo.Surgir("lobo", l.X+1, l.Y, "outro", 80)
	if len(w.mundo.Pontos("cacar", "lobo")) != antesPts {
		t.Fatal("criatura de evento entrou em Pontos(cacar)")
	}
	porEntidade(w.mundo, p, l.X, l.Y-1)
	w.mundo.Mirar(p, l.ID)
	w.avancar(3)
	if e.Alvo != nil {
		t.Fatal("bando do mapa não deveria chamar criatura de evento")
	}
	w.mundo.Mirar(p, e.ID)
	if p.Foco != nil {
		t.Fatal("evento inexistente não deveria aceitar ataque")
	}
	w.mundo.Remover(e)
	if _, ok := w.mundo.Entidades[e.ID]; ok || len(w.mundo.CriaturasEvento) != 0 {
		t.Fatal("Remover não limpou criatura de evento")
	}

	// Eventos desligados: recusa plano evento e limpa plano salvo antigo.
	wOff := novoMundo(t)
	pOff := wOff.jogador("Bia")
	pOff.Conexoes = 1
	pOff.D.XP[PericiaCombate] = XpDoNivel(12)
	wOff.avancar(5)
	if wOff.mundo.Eventos != nil || len(wOff.mundo.CriaturasEvento) != 0 {
		t.Fatal("eventos deveriam estar desligados")
	}
	r := wOff.mundo.IniciarPlano(pOff, plano([]Passo{{Acao: "evento", Alvo: ptrStr("lobo_alfa")}}), "agente")
	if r.Ok || !strings.Contains(r.Erro, "desligados") {
		t.Fatalf("esperava erro desligados: %+v", r)
	}
	pOff.D.Plano = &EstadoPlano{
		Plano: plano([]Passo{{Acao: "evento", Alvo: ptrStr("lobo_alfa"), Segundos: ptrInt(60)}}),
		Situacao: "rodando", Origem: "agente",
	}
	wOff.avancar(1)
	if pOff.D.Plano != nil {
		t.Fatal("plano salvo de evento deveria ter sido encerrado com eventos desligados")
	}
}
