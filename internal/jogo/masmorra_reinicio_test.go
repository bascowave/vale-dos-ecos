package jogo

import (
	"path/filepath"
	"testing"
)

// Reinício do servidor com um plano no passo "masmorra" (issue #146).

func abrirMundoMasmorra(t *testing.T, dsn string, agora int64) *Mundo {
	t.Helper()
	b, err := Abrir(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { b.Fechar() })
	return NewMundo(b, &OpcoesMundo{Agora: agora, Sorte: CriarSorteio(7), Masmorras: true})
}

func reiniciarMundoMasmorra(t *testing.T, m *Mundo, dsn string) *Mundo {
	t.Helper()
	m.Fechar()
	if err := m.Banco.Fechar(); err != nil {
		t.Fatal(err)
	}
	return abrirMundoMasmorra(t, dsn, m.Agora+30_000)
}

func avancarMundo(m *Mundo, segundos int, ate func() bool) bool {
	for i := 0; i < segundos*1000/TICK; i++ {
		m.Tick(m.Agora + TICK)
		m.Efeitos = nil
		if ate() {
			return true
		}
	}
	return false
}

func ecoNaPorta(t *testing.T, m *Mundo, nome, masmorra string) *Jogador {
	t.Helper()
	id, ok, err := m.Banco.CriarConta(nome, "senha-de-teste")
	if err != nil || !ok {
		t.Fatalf("criar conta: %v %v", ok, err)
	}
	p := m.Entrar(id)
	m.Masmorra.emprestar(p, 30)
	p.D.Mochila["pocao_vida"] = 20
	e := m.Masmorra.portaPorID(masmorra).Entrada
	porEntidade(m, p, e.X, e.Y)
	return p
}

func irParaMasmorra(t *testing.T, m *Mundo, p *Jogador, passos ...string) {
	t.Helper()
	pl := []Passo{}
	for _, q := range passos {
		pl = append(pl, Passo{Acao: "masmorra", Alvo: ptrStr(q)})
	}
	if r := m.IniciarPlano(p, plano(pl), "agente"); !r.Ok {
		t.Fatal(r.Erro)
	}
}

func naSalaEm(m *Mundo, p *Jogador, estado EstadoCovil) func() bool {
	return func() bool {
		cv := m.salaDe(p)
		return cv != nil && cv.Estado == estado
	}
}

func lutasGravadas(t *testing.T, m *Mundo, conta int64) (vitorias, derrotas, premios int) {
	t.Helper()
	conta1 := func(sql string) (n int) {
		if err := m.Banco.queryRow(sql, conta).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	const base = `SELECT COUNT(*) FROM participacoes p JOIN ocorrencias o ON o.id = p.ocorrencia WHERE p.conta = ? AND o.categoria = 'masmorra' AND o.estado `
	return conta1(base + `= 'concluida'`), conta1(base + `<> 'concluida'`), conta1(`SELECT COUNT(*) FROM recompensas WHERE conta = ?`)
}

func eventosCom(p *Jogador, tipo string) (n int) {
	for _, e := range p.Eventos {
		if e.Tipo == tipo {
			n++
		}
	}
	return n
}

func emCadaBanco(t *testing.T, f func(t *testing.T, dsn string)) {
	t.Run("sqlite", func(t *testing.T) { f(t, filepath.Join(t.TempDir(), "vale.db")) })
	t.Run("postgres", func(t *testing.T) {
		_, dsn := abrirPostgresTeste(t, false)
		f(t, dsn)
	})
}

func conferirUmaVitoria(t *testing.T, m *Mundo, p *Jogador) {
	t.Helper()
	fim := func() bool { return p.D.Plano == nil }
	if !avancarMundo(m, 900, fim) {
		t.Fatal("o plano não terminou")
	}
	matchRE(t, ultimo(p, "plano"), "concluído")
	avancarMundo(m, 10, func() bool { return false })
	if v, d, pr := lutasGravadas(t, m, p.D.ID); v != 1 || d != 0 || pr != 1 {
		t.Errorf("vitórias %d, derrotas %d, prêmios %d; esperava 1, 0 e 1", v, d, pr)
	}
	if n := m.Masmorra.Restam(p.D.ID); n != PREMIOS_DE_MASMORRA-1 {
		t.Errorf("restam %d prêmios hoje", n)
	}
}

func TestMasmorraReinicioTentaDeNovo(t *testing.T) {
	emCadaBanco(t, func(t *testing.T, dsn string) {
		m := abrirMundoMasmorra(t, dsn, 1_800_000_000_000)
		n := 0
		for _, q := range []string{MASMORRA_COVIL, MASMORRA_COFRE, MASMORRA_MINA} {
			for _, estado := range []EstadoCovil{CovilEspera, CovilLuta} {
				n++
				p := ecoNaPorta(t, m, "Eco"+string(rune('a'+n)), q)
				irParaMasmorra(t, m, p, q)
				if !avancarMundo(m, 60, naSalaEm(m, p, estado)) {
					t.Fatalf("%s: não chegou a %v", q, estado)
				}
				if estado == CovilLuta {
					avancarMundo(m, 20, func() bool { return false })
				}
				id, xp, ouro := p.D.ID, p.D.XP[PericiaCombate], p.D.Ouro
				m = reiniciarMundoMasmorra(t, m, dsn)
				p = m.Jogadores[id]
				if p == nil || p.D.Plano == nil || p.D.Plano.SalaMasmorra != salaPerdida {
					t.Fatalf("%s: o plano não voltou marcado", q)
				}
				if p.D.XP[PericiaCombate] != xp || p.D.Ouro != ouro {
					t.Errorf("%s: XP ou ouro mudou no reinício", q)
				}
				conferirUmaVitoria(t, m, p)
				if a := eventosCom(p, "aviso"); a == 0 {
					t.Errorf("%s: faltou avisar do reinício", q)
				}
			}
		}
	})
}

// A vitória é gravada na hora; a ficha, só no salvamento seguinte. Se o servidor cai entre os dois, o plano volta
// ainda "na sala": lutar de novo daria outro prêmio.
func TestMasmorraReinicioDepoisDaVitoriaNaoRepete(t *testing.T) {
	emCadaBanco(t, func(t *testing.T, dsn string) {
		m := abrirMundoMasmorra(t, dsn, 1_800_000_000_000)
		p := ecoNaPorta(t, m, "Vitoria", MASMORRA_COVIL)
		irParaMasmorra(t, m, p, MASMORRA_COVIL)
		if !avancarMundo(m, 60, naSalaEm(m, p, CovilLuta)) {
			t.Fatal("a luta não começou")
		}
		id, velho := p.D.ID, clonarDados(t, p.D)
		conferirUmaVitoria(t, m, p)
		m.Fechar()
		if err := m.Banco.Salvar(id, velho); err != nil {
			t.Fatal(err)
		}
		m.Banco.Fechar()
		m = abrirMundoMasmorra(t, dsn, m.Agora+30_000)
		p = m.Jogadores[id]
		conferirUmaVitoria(t, m, p)
		if eventosCom(p, "aviso") != 0 {
			t.Error("não havia o que tentar de novo")
		}
	})
}

// Só vale a vitória da visita interrompida: a do passo anterior não conta por ela.
func TestMasmorraReinicioNoSegundoPassoIgual(t *testing.T) {
	dsn := filepath.Join(t.TempDir(), "vale.db")
	m := abrirMundoMasmorra(t, dsn, 1_800_000_000_000)
	p := ecoNaPorta(t, m, "Dupla", MASMORRA_COVIL)
	irParaMasmorra(t, m, p, MASMORRA_COVIL, MASMORRA_COVIL)
	if !avancarMundo(m, 1200, func() bool {
		return p.D.Plano == nil || p.D.Plano.Indice == 1 && naSalaEm(m, p, CovilLuta)()
	}) || p.D.Plano == nil {
		t.Fatal("não chegou à segunda luta: ", ultimo(p, "plano"))
	}
	id := p.D.ID
	m = reiniciarMundoMasmorra(t, m, dsn)
	p = m.Jogadores[id]
	avancarMundo(m, 900, func() bool { return p.D.Plano == nil })
	matchRE(t, ultimo(p, "plano"), "concluído")
	if v, d, pr := lutasGravadas(t, m, id); v != 2 || d != 0 || pr != 2 {
		t.Errorf("vitórias %d, derrotas %d, prêmios %d; esperava 2, 0 e 2", v, d, pr)
	}
}

// Plano salvo por versão anterior, sem a hora da entrada: tenta de novo.
func TestMasmorraReinicioFichaAntiga(t *testing.T) {
	dsn := filepath.Join(t.TempDir(), "vale.db")
	m := abrirMundoMasmorra(t, dsn, 1_800_000_000_000)
	p := ecoNaPorta(t, m, "Antiga", MASMORRA_COFRE)
	irParaMasmorra(t, m, p, MASMORRA_COFRE)
	if !avancarMundo(m, 60, naSalaEm(m, p, CovilLuta)) {
		t.Fatal("a luta não começou")
	}
	p.D.Plano.SalaEm = 0
	id := p.D.ID
	m = reiniciarMundoMasmorra(t, m, dsn)
	conferirUmaVitoria(t, m, m.Jogadores[id])
}
