package jogo

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func prepararJogadorEvento(m *Mundo, p *Jogador, nivel int) {
	p.D.XP[PericiaCombate] = XpDoNivel(nivel)
	p.D.Vida = float64(m.VidaMaxima(p))
	p.D.Equipado = map[Slot]string{SlotArma: "espada_cobre", SlotArmadura: "gibao_couro"}
	p.D.Mochila = map[string]int{"lambari_assado": 30}
	p.Conexoes = 1
}

func abrirEvento(w *ambiente, id ModeloId) *Ocorrencia {
	w.avancar(1)
	o := w.mundo.Eventos.Atual(id)
	w.mundo.Tick(o.Inicio - 1000)
	w.avancar(3)
	return o
}

func TestEventosAgendaUTCEDuplicata(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "ag.db")
	w := novoMundoArquivo(t, arq, 7, 1_800_000_000_000, true)
	defer w.banco.Fechar()
	w.avancar(1)
	inv := w.mundo.Eventos.Atual(ModeloInvasaoPrado)
	alfa := w.mundo.Eventos.Atual(ModeloLoboAlfa)
	if inv == nil || alfa == nil {
		t.Fatalf("agenda incompleta: inv=%v alfa=%v", inv, alfa)
	}
	h := time.UnixMilli(inv.Inicio).UTC().Hour()
	if (h != 16 && h != 22) || inv.Inicio%3_600_000 != 0 {
		t.Fatalf("invasao fora do horário UTC: h=%d inicio=%d", h, inv.Inicio)
	}
	if _, err := w.banco.DB.Exec(`INSERT INTO ocorrencias SELECT * FROM ocorrencias WHERE id = ?`, inv.ID); err == nil {
		t.Fatal("ocorrência duplicada deveria falhar por PRIMARY KEY")
	}
}

func TestEventosLoboAlfaVitoriaEscalaEPassante(t *testing.T) {
	for _, tc := range []struct {
		n     int
		misto bool
	}{{1, false}, {3, true}} {
		arq := filepath.Join(t.TempDir(), "alfa.db")
		w := novoMundoArquivo(t, arq, uint32(11+tc.n), 1_800_000_000_000, true)
		o := abrirEvento(w, ModeloLoboAlfa)
		if o.Estado != EstadoEventoAberta {
			t.Fatalf("n=%d: estado = %s", tc.n, o.Estado)
		}
		nomes := []string{"PessoaA", "PessoaB", "PessoaC"}
		g := make([]*Jogador, tc.n)
		for i := 0; i < tc.n; i++ {
			p := w.jogador(nomes[i])
			prepararJogadorEvento(w.mundo, p, 10)
			porEntidade(w.mundo, p, 34+i%3, 60+i%2)
			orig := "humano"
			if tc.misto && i%2 == 1 {
				orig = "agente"
			}
			r := w.mundo.IniciarPlano(p, plano([]Passo{{Acao: "evento", Alvo: ptrStr("lobo_alfa")}}), orig)
			if !r.Ok {
				t.Fatalf("IniciarPlano: %s", r.Erro)
			}
			g[i] = p
		}
		passante := w.jogador("Passante")
		prepararJogadorEvento(w.mundo, passante, 12)
		porEntidade(w.mundo, passante, 30, 61)
		vidaPassante := passante.D.Vida

		w.avancar(45, func() bool { return o.Estado == EstadoEventoAtiva })
		if o.N != tc.n {
			t.Fatalf("o.N = %d, esperado %d", o.N, tc.n)
		}
		espVida := 2900.0 + 2750.0*float64(tc.n-1)
		if o.Chefe == nil || o.Chefe.VidaMax != espVida {
			t.Fatalf("VidaMax = %v, esperado %v", o.Chefe, espVida)
		}
		w.avancar(450, func() bool {
			if o.Chefe != nil && o.Fim == nil {
				porEntidade(w.mundo, passante, o.Chefe.X, o.Chefe.Y)
			}
			return o.Fim != nil
		})
		if o.Estado != EstadoEventoConcluida {
			t.Fatalf("n=%d: estado final = %s", tc.n, o.Estado)
		}
		if passante.D.Vida != vidaPassante || passante.D.Fragmentos != 0 {
			t.Fatalf("passante não deveria apanhar nem ganhar: vida=%v/%v frag=%d", passante.D.Vida, vidaPassante, passante.D.Fragmentos)
		}
		w.avancar(90, func() bool {
			for _, p := range g {
				if p.D.Plano != nil {
					return false
				}
			}
			return true
		})
		ouroAntes := make([]int64, tc.n)
		for i, p := range g {
			if p.D.Fragmentos != 1 {
				t.Fatalf("n=%d i=%d: fragmentos=%d", tc.n, i, p.D.Fragmentos)
			}
			if p.D.Cofre["couro"] < 12 || p.D.Cofre["presa"] < 6 {
				t.Fatalf("cofre sem prêmio esperado: %+v", p.D.Cofre)
			}
			if p.D.Historia != nil && p.D.Historia.Abates["lobo_alfa"] != 0 {
				t.Fatal("lobo_alfa não pode contar no ranking de abates")
			}
			ouroAntes[i] = p.D.Ouro
			w.mundo.Premios.Pagar(p)
			if p.D.Ouro != ouroAntes[i] {
				t.Fatalf("pagar de novo mudou ouro: %d -> %d", ouroAntes[i], p.D.Ouro)
			}
		}
		// Com o mundo andando, o ouro pode subir pela caça a um lobo comum; fragmento só vem do prêmio.
		w.avancar(5)
		for i, p := range g {
			if p.D.Fragmentos != 1 {
				t.Fatalf("n=%d i=%d: prêmio pago de novo, fragmentos=%d", tc.n, i, p.D.Fragmentos)
			}
		}
		_ = w.banco.Fechar()
	}
}

func TestEventosCaixaTrocaReinicioEClassificarEco(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "caixa.db")
	w := novoMundoArquivo(t, arq, 23, 1_800_000_000_000, true)
	p := w.jogador("Colecionador")
	prepararJogadorEvento(w.mundo, p, 10)
	p.D.Cofre["tora"] = ESPACOS_COFRE // cofre cheio!
	p.D.Ouro = 200
	p.D.Fragmentos = 8

	// Prêmio criado vai direto para a caixa quando o cofre está cheio.
	_ = w.banco.Transacao(func() error {
		w.mundo.Premios.Criar("ev_caixa", p.D.ID, PremioEvento{
			Nome: "Teste Caixa", XP: 100, Modo: "h", Ouro: 50, Fragmentos: 1, Itens: map[string]int{"couro": 4},
		})
		return nil
	})
	w.mundo.Premios.Avisar(p.D.ID)
	w.mundo.Premios.Pagar(p)
	if p.D.Fragmentos != 9 || p.D.Ouro != 250 {
		t.Fatalf("ouro/fragmentos não pagaram na hora: ouro=%d frag=%d", p.D.Ouro, p.D.Fragmentos)
	}
	if len(w.mundo.Premios.Caixa(p.D.ID)) != 1 {
		t.Fatalf("esperava itens aguardando na caixa: %+v", w.mundo.Premios.Caixa(p.D.ID))
	}
	// Abre espaço e entrega automaticamente.
	p.D.Cofre["tora"] = ESPACOS_COFRE - 10
	w.mundo.Premios.Pagar(p)
	if p.D.Cofre["couro"] != 4 || len(w.mundo.Premios.Caixa(p.D.ID)) != 0 {
		t.Fatalf("caixa não drenou: cofre=%d caixa=%+v", p.D.Cofre["couro"], w.mundo.Premios.Caixa(p.D.ID))
	}

	// Troca de título e machado_ferro.
	if r := w.mundo.Premios.Trocar(p, "titulo_voz"); !r.Ok || p.D.Titulo != "Voz do Vale" {
		t.Fatalf("troca título falhou: %+v titulo=%q", r, p.D.Titulo)
	}
	p.D.Fragmentos = 5
	p.D.Mochila["barra_ferro"] = 1
	p.D.Mochila["madeira_carvalho"] = 2
	if r := w.mundo.Premios.Trocar(p, "machado_ferro"); !r.Ok || p.D.Cofre["machado_ferro"] != 1 {
		t.Fatalf("troca machado falhou: %+v cofre=%+v", r, p.D.Cofre)
	}

	// Reinício no meio de luta retoma fase com GRACA.
	o := abrirEvento(w, ModeloLoboAlfa)
	porEntidade(w.mundo, p, 34, 60)
	_ = w.mundo.Eventos.Inscrever(p, o.ID)
	w.avancar(45, func() bool { return o.Estado == EstadoEventoAtiva })
	o.Fase = 1
	w.mundo.SalvarTudo()
	salvoEm := w.mundo.Agora
	_ = w.banco.Fechar()

	w2 := novoMundoArquivo(t, arq, 24, salvoEm+10_000, true)
	defer w2.banco.Fechar()
	o2 := w2.mundo.Eventos.Atual(ModeloLoboAlfa)
	if o2 == nil || o2.Estado != EstadoEventoAtiva || o2.Fase != 1 || o2.GracaAte <= w2.mundo.Agora {
		t.Fatalf("reinício não retomou fase com graça: %+v", o2)
	}

	// ClassificarEco: top-3 por categoria, limiar 90% do ModoDe, empate divide posição.
	if got := ModoDe(map[string]float64{"h": 90, "a": 10}); got != "h" {
		t.Fatalf("90%% deveria ser h: %s", got)
	}
	if got := ModoDe(map[string]float64{"h": 89, "a": 11}); got != "misto" {
		t.Fatalf("89%% deveria ser misto: %s", got)
	}
	linhas := []LinhaParticipacao{
		{Conta: 1, Nome: "Ana", Categoria: "minichefe", Pontos: 24, Nivel: 10, Modo: "h", Inicio: 1},
		{Conta: 1, Nome: "Ana", Categoria: "minichefe", Pontos: 22, Nivel: 10, Modo: "h", Inicio: 2},
		{Conta: 1, Nome: "Ana", Categoria: "minichefe", Pontos: 20, Nivel: 10, Modo: "h", Inicio: 3},
		{Conta: 1, Nome: "Ana", Categoria: "minichefe", Pontos: 18, Nivel: 10, Modo: "h", Inicio: 4}, // 4ª não soma!
		{Conta: 2, Nome: "Bia", Categoria: "minichefe", Pontos: 24, Nivel: 10, Modo: "a", Inicio: 1},
		{Conta: 2, Nome: "Bia", Categoria: "minichefe", Pontos: 22, Nivel: 10, Modo: "a", Inicio: 2},
		{Conta: 2, Nome: "Bia", Categoria: "minichefe", Pontos: 20, Nivel: 10, Modo: "a", Inicio: 3},
	}
	rank := ClassificarEco(linhas, FiltroEco{})
	if len(rank) != 2 || rank[0].Pontos != 66 || rank[1].Pontos != 66 || rank[0].Posicao != 1 || rank[1].Posicao != 1 {
		t.Fatalf("ranking inesperado: %+v", rank)
	}
	if !strings.Contains(ResumirDetalhe(ModeloInvasaoPrado), "Espantalho Oco") {
		t.Fatal("detalhe da invasão sem Espantalho Oco")
	}
}
