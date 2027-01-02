package jogo

import (
	"testing"
)

func abrirMundoGuarda(t *testing.T, dsn string, agora int64) *Mundo {
	t.Helper()
	b, err := Abrir(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Fechar() })
	return NewMundo(b, &OpcoesMundo{Agora: agora, Sorte: CriarSorteio(7), Masmorras: true})
}

func reiniciarMundoGuarda(t *testing.T, m *Mundo, dsn string) *Mundo {
	t.Helper()
	m.Fechar()
	if err := m.Banco.Fechar(); err != nil {
		t.Fatal(err)
	}
	return abrirMundoGuarda(t, dsn, m.Agora+30_000)
}

func criarEcoGuarda(t *testing.T, m *Mundo, nome string) (int64, *Jogador) {
	t.Helper()
	id, ok, err := m.Banco.CriarConta(nome, "senha-de-teste")
	if err != nil || !ok {
		t.Fatalf("criar conta %s: ok=%v err=%v", nome, ok, err)
	}
	p := m.Entrar(id)
	p.D.AgentePermitido = true
	p.D.XP[PericiaCombate] = XpDoNivel(26)
	p.D.Mochila = map[string]int{"dourado_assado": 10}
	p.D.Instintos = InstintosPadrao
	p.AgenteEm = m.Agora
	return id, p
}

func posicionarForaDaVila(t *testing.T, m *Mundo, p *Jogador) (int, int) {
	t.Helper()
	n := m.Mapa.Nascimento
	for r := 1; r < m.Mapa.Lado; r++ {
		for dx := -r; dx <= r; dx++ {
			for dy := -r; dy <= r; dy++ {
				if dx != -r && dx != r && dy != -r && dy != r {
					continue
				}
				x, y := n.X+dx, n.Y+dy
				if m.Mapa.Livre(x, y) && !m.Mapa.Seguro(x, y) && m.Mapa.Livre(x+1, y) && !m.Mapa.Seguro(x+1, y) {
					porEntidade(m, p, x, y)
					return x, y
				}
			}
		}
	}
	t.Fatal("sem casa livre fora da vila")
	return 0, 0
}

func criaturaDoTipo(t *testing.T, m *Mundo, tipo string) *CriaturaViva {
	t.Helper()
	for _, c := range m.Criaturas {
		if c.Tipo == tipo {
			return c
		}
	}
	t.Fatalf("criatura %s ausente no mapa", tipo)
	return nil
}

func atacarDePerto(m *Mundo, p *Jogador, c *CriaturaViva) {
	porEntidade(m, c, p.X+1, p.Y)
	c.OrigemX, c.OrigemY = p.X, p.Y
	c.Vida, c.RenasceEm, c.Alvo = c.VidaMax, 0, p
	p.Agressor, p.Foco, p.ComerEm, p.LivreEm = c, nil, 0, 0
}

func TestGuardaReinicioAposPararOuFimDoPlano(t *testing.T) {
	for _, tc := range []struct {
		nome string
		acao func(m *Mundo, p *Jogador)
	}{
		{"parar_agente", func(m *Mundo, p *Jogador) { m.PararPeloAgente(p) }},
		{"fim_concluido", func(m *Mundo, p *Jogador) { m.EncerrarPlano(p, "concluido", "Fim.") }},
		{"fim_falhou", func(m *Mundo, p *Jogador) { m.EncerrarPlano(p, "falhou", "Fim.") }},
	} {
		t.Run(tc.nome, func(t *testing.T) {
			emCadaBanco(t, func(t *testing.T, dsn string) {
				m := abrirMundoGuarda(t, dsn, 1_800_000_000_000)
				id, p := criarEcoGuarda(t, m, "Guarda_"+tc.nome)
				posicionarForaDaVila(t, m, p)
				if r := m.IniciarPlano(p, plano([]Passo{passoDe("cacar", "lobo", 5)}), "agente"); !r.Ok {
					t.Fatal(r.Erro)
				}
				lobo := criaturaDoTipo(t, m, "lobo")
				atacarDePerto(m, p, lobo)
				p.D.Vida = float64(m.VidaMaxima(p)) * 0.4
				tc.acao(m, p)
				if !p.D.EmGuarda || p.D.Plano != nil {
					t.Fatalf("antes do reinício: guarda=%v plano=%+v", p.D.EmGuarda, p.D.Plano)
				}

				m2 := reiniciarMundoGuarda(t, m, dsn)
				if m2.Jogadores[id] != nil {
					t.Fatal("conta sem plano não deveria entrar automaticamente no boot")
				}
				p2 := m2.Entrar(id)
				m2.AgenteAgiu(p2)
				if !p2.D.EmGuarda {
					t.Fatal("guarda perdida após reinício")
				}
				if p2.ultimasFlags&FlagGuarda == 0 {
					t.Error("FlagGuarda ausente em ultimasFlags após Entrar")
				}
				if p2.Agressor != nil || p2.Foco != nil || p2.Rota != nil {
					t.Fatalf("combate antigo restaurado: agressor=%v foco=%v rota=%d", p2.Agressor, p2.Foco, len(p2.Rota))
				}

				vidaAntes := p2.D.Vida
				lobo2 := criaturaDoTipo(t, m2, "lobo")
				atacarDePerto(m2, p2, lobo2)
				m2.Tick(m2.Agora + TICK)
				if p2.D.Mochila["dourado_assado"] != 9 || p2.D.Vida <= vidaAntes {
					t.Errorf("não curou pós-reinício: vida %.0f -> %.0f comida=%d", vidaAntes, p2.D.Vida, p2.D.Mochila["dourado_assado"])
				}
				if p2.D.Fuga || p2.Foco == nil || p2.Foco.Tipo != "atacar" {
					t.Errorf("não revidou novo lobo pós-reinício: fuga=%v foco=%+v", p2.D.Fuga, p2.Foco)
				}

				// Sem comida e vida baixa após novo reinício: deve recuar.
				p2.D.Mochila = map[string]int{}
				p2.D.Vida = float64(m2.VidaMaxima(p2)) * 0.1
				m3 := reiniciarMundoGuarda(t, m2, dsn)
				p3 := m3.Entrar(id)
				m3.AgenteAgiu(p3)
				m3.Tick(m3.Agora + TICK)
				if !p3.D.Fuga {
					t.Error("mochila vazia com vida baixa não disparou fuga pós-reinício")
				}
			})
		})
	}
}

func TestGuardaReinicioRecuoAtivoEInterrompido(t *testing.T) {
	emCadaBanco(t, func(t *testing.T, dsn string) {
		m := abrirMundoGuarda(t, dsn, 1_800_000_000_000)
		id, p := criarEcoGuarda(t, m, "Recuo")
		posicionarForaDaVila(t, m, p)
		if r := m.IniciarPlano(p, plano([]Passo{passoDe("cacar", "lobo", 5)}), "agente"); !r.Ok {
			t.Fatal(r.Erro)
		}
		p.D.Vida = float64(m.VidaMaxima(p)) * 0.6
		m.definirFuga(p, true)
		m.PararPeloAgente(p)
		if !p.D.EmGuarda || !p.D.Fuga {
			t.Fatalf("esperava guarda e fuga antes do reinício: guarda=%v fuga=%v", p.D.EmGuarda, p.D.Fuga)
		}

		m2 := reiniciarMundoGuarda(t, m, dsn)
		p2 := m2.Entrar(id)
		m2.AgenteAgiu(p2)
		if !p2.D.EmGuarda || !p2.D.Fuga {
			t.Fatalf("fuga perdida após reinício: guarda=%v fuga=%v", p2.D.EmGuarda, p2.D.Fuga)
		}
		if p2.ultimasFlags&FlagFuga == 0 || p2.ultimasFlags&FlagGuarda == 0 {
			t.Errorf("flags ausentes após Entrar: %08b", p2.ultimasFlags)
		}
		p2.D.Vida = float64(m2.VidaMaxima(p2))
		p2.DBSujo = false
		if !avancarMundo(m2, 300, func() bool {
			p2.AgenteEm = m2.Agora
			return !p2.D.Fuga
		}) {
			t.Fatalf("não completou recuo até a vila: pos=%d,%d fuga=%v", p2.X, p2.Y, p2.D.Fuga)
		}
		if !m2.Mapa.Seguro(p2.X, p2.Y) {
			t.Errorf("fuga terminou fora de zona segura: %d,%d", p2.X, p2.Y)
		}
		if !p2.DBSujo {
			t.Error("limpar fuga na vila precisa marcar DBSujo")
		}

		// PararPeloAgente em plano breve com Interrompido rodando deve preservar Fuga.
		posicionarForaDaVila(t, m2, p2)
		if r := m2.IniciarPlano(p2, plano([]Passo{passoDe("cacar", "lobo", 5)}), "agente"); !r.Ok {
			t.Fatal(r.Erro)
		}
		p2.D.Interrompido = clonarEstadoPlano(p2.D.Plano)
		p2.D.Plano.Breve = true
		p2.D.Vida = float64(m2.VidaMaxima(p2)) * 0.6
		m2.definirFuga(p2, true)
		m2.PararPeloAgente(p2)
		if p2.D.Plano == nil || p2.D.Plano.Situacao != "rodando" {
			t.Fatalf("esperava Interrompido rodando: %+v", p2.D.Plano)
		}
		if !p2.D.Fuga || p2.D.EmGuarda {
			t.Errorf("esperava fuga=true guarda=false ao retomar Interrompido rodando: fuga=%v guarda=%v", p2.D.Fuga, p2.D.EmGuarda)
		}
	})
}

func TestGuardaReinicioParadaManualEOrdem(t *testing.T) {
	emCadaBanco(t, func(t *testing.T, dsn string) {
		m := abrirMundoGuarda(t, dsn, 1_800_000_000_000)
		// Parada manual, Tomar e ordem aceita.
		for _, tc := range []struct {
			nome string
			acao func(m *Mundo, p *Jogador)
		}{
			{"parar_humano", func(m *Mundo, p *Jogador) { m.Parar(p) }},
			{"tomar_apos_agente", func(m *Mundo, p *Jogador) { m.PararPeloAgente(p); m.Tomar(p) }},
			{"ordem_aceita", func(m *Mundo, p *Jogador) { m.PararPeloAgente(p); m.IrPara(p, m.Mapa.Nascimento.X, m.Mapa.Nascimento.Y) }},
		} {
			id, p := criarEcoGuarda(t, m, "Manual_"+tc.nome)
			posicionarForaDaVila(t, m, p)
			if r := m.IniciarPlano(p, plano([]Passo{passoDe("cacar", "lobo", 5)}), "agente"); !r.Ok {
				t.Fatal(r.Erro)
			}
			p.D.Vida = float64(m.VidaMaxima(p)) * 0.4
			tc.acao(m, p)
			m2 := reiniciarMundoGuarda(t, m, dsn)
			m = m2
			p2 := m.Entrar(id)
			m.AgenteAgiu(p2)
			m.Tick(m.Agora + TICK)
			if p2.D.EmGuarda || p2.D.Fuga || p2.D.Mochila["dourado_assado"] != 10 {
				t.Errorf("%s: guarda=%v fuga=%v comida=%d", tc.nome, p2.D.EmGuarda, p2.D.Fuga, p2.D.Mochila["dourado_assado"])
			}
		}

		// Ordem recusada preserva EmGuarda e Fuga após reinício.
		idRec, pRec := criarEcoGuarda(t, m, "Recusada")
		posicionarForaDaVila(t, m, pRec)
		m.PararPeloAgente(pRec)
		m.definirFuga(pRec, true)
		m.IrPara(pRec, pRec.X, pRec.Y) // mesma casa -> recusada
		if !pRec.D.EmGuarda || !pRec.D.Fuga {
			t.Fatalf("ordem recusada alterou estado: guarda=%v fuga=%v", pRec.D.EmGuarda, pRec.D.Fuga)
		}
		m = reiniciarMundoGuarda(t, m, dsn)
		pRec2 := m.Entrar(idRec)
		if !pRec2.D.EmGuarda || !pRec2.D.Fuga {
			t.Errorf("ordem recusada não persistiu: guarda=%v fuga=%v", pRec2.D.EmGuarda, pRec2.D.Fuga)
		}

		// Zona segura sem veneno mantém SeDefende==false e não gasta comida.
		idVila, pVila := criarEcoGuarda(t, m, "Vila")
		m.PararPeloAgente(pVila)
		pVila.D.Vida = float64(m.VidaMaxima(pVila)) * 0.35
		m = reiniciarMundoGuarda(t, m, dsn)
		pVila2 := m.Entrar(idVila)
		m.AgenteAgiu(pVila2)
		if !pVila2.D.EmGuarda || m.SeDefende(pVila2) || m.flagsDe(pVila2)&FlagGuarda != 0 {
			t.Errorf("zona segura incorreta: emGuarda=%v seDefende=%v flags=%08b", pVila2.D.EmGuarda, m.SeDefende(pVila2), m.flagsDe(pVila2))
		}
		avancarMundo(m, 5, func() bool { pVila2.AgenteEm = m.Agora; return false })
		if pVila2.D.Mochila["dourado_assado"] != 10 {
			t.Errorf("gastou comida em zona segura: %d", pVila2.D.Mochila["dourado_assado"])
		}
	})
}

func TestGuardaReinicioPlanoPausadoNoBoot(t *testing.T) {
	emCadaBanco(t, func(t *testing.T, dsn string) {
		m := abrirMundoGuarda(t, dsn, 1_800_000_000_000)
		id, p := criarEcoGuarda(t, m, "PausadoBoot")
		posicionarForaDaVila(t, m, p)
		m.Conectar(p)
		if r := m.IniciarPlano(p, plano([]Passo{passoDe("cacar", "lobo", 5)}), "agente"); !r.Ok {
			t.Fatal(r.Erro)
		}
		p.D.Interrompido = clonarEstadoPlano(p.D.Plano)
		p.D.Plano.Breve = true
		m.PararPeloAgente(p)
		if p.D.Plano == nil || p.D.Plano.Situacao != "pausado" || !p.D.EmGuarda {
			t.Fatalf("estado antes do boot inválido: plano=%+v guarda=%v", p.D.Plano, p.D.EmGuarda)
		}

		m2 := reiniciarMundoGuarda(t, m, dsn)
		p2 := m2.Jogadores[id]
		if p2 == nil {
			t.Fatal("plano pausado não carregou no boot via ComPlanoAtivo()")
		}
		if !p2.D.EmGuarda || p2.SoltaEm == 0 {
			t.Fatalf("estado pós-boot inválido: guarda=%v soltaEm=%d", p2.D.EmGuarda, p2.SoltaEm)
		}
		m2.Retomar(p2)
		if p2.D.EmGuarda {
			t.Error("Retomar com plano deve desligar EmGuarda")
		}
	})
}

func TestGuardaAutosaveEPodeSair(t *testing.T) {
	emCadaBanco(t, func(t *testing.T, dsn string) {
		m := abrirMundoGuarda(t, dsn, 1_800_000_000_000)
		id, p := criarEcoGuarda(t, m, "Autosave")
		posicionarForaDaVila(t, m, p)
		p.DBSujo = false
		m.PararPeloAgente(p)
		if !p.DBSujo {
			t.Fatal("PararPeloAgente com Plano==nil deve marcar DBSujo")
		}
		// Idempotência: chamar de novo já em guarda e sem plano não suja DBSujo.
		m.SalvarTudo()
		p.DBSujo = false
		m.PararPeloAgente(p)
		if p.DBSujo {
			t.Error("PararPeloAgente idempotente não deve marcar DBSujo")
		}

		// Fuga + EmGuarda persistem via SalvarTudo (dirty-only) e sobrevive à descarga por podeSair.
		m.definirFuga(p, true)
		m.SalvarTudo()
		p.AgenteEm = m.Agora - AGENTE_PRESENTE - 1
		p.CombateEm = m.Agora - 20_000
		if !m.podeSair(p) {
			t.Fatal("esperava podeSair=true sem plano/WS/agente/combate")
		}
		m.tirar(p)
		delete(m.Jogadores, id)

		p2 := m.Entrar(id)
		if !p2.D.EmGuarda || !p2.D.Fuga {
			t.Fatalf("podeSair + Entrar perdeu estado: guarda=%v fuga=%v", p2.D.EmGuarda, p2.D.Fuga)
		}

		// Parar humano com Plano==nil também marca DBSujo e persiste via SalvarTudo.
		m.SalvarTudo()
		p2.DBSujo = false
		m.Parar(p2)
		if !p2.DBSujo {
			t.Fatal("Parar humano com Plano==nil deve marcar DBSujo")
		}
		m.SalvarTudo()
		var carregado DadosPersonagem
		if !m.Banco.Carregar(id, &carregado) {
			t.Fatal("falha ao carregar ficha")
		}
		if carregado.EmGuarda || carregado.Fuga {
			t.Errorf("Parar não persistiu false/false: guarda=%v fuga=%v", carregado.EmGuarda, carregado.Fuga)
		}
	})
}

func TestGuardaJsonLegadoSaneamentoECurva(t *testing.T) {
	t.Cleanup(func() { curva.Store(CURVA_DE_SEMPRE) })
	emCadaBanco(t, func(t *testing.T, dsn string) {
		curva.Store(CURVA_DE_SEMPRE)
		m := abrirMundoGuarda(t, dsn, 1_800_000_000_000)

		// 1. JSON legado sem emGuarda/fuga -> false/false.
		idLeg, ok, err := m.Banco.CriarConta("Legado", "senha-de-teste")
		if err != nil || !ok {
			t.Fatalf("criar legado: ok=%v err=%v", ok, err)
		}
		if err := m.Banco.Salvar(idLeg, map[string]any{
			"id": idLeg, "nome": "Legado", "x": m.Mapa.Nascimento.X, "y": m.Mapa.Nascimento.Y,
			"vida": 100, "xp": map[string]int{"combate": XpDoNivel(20)}, "mochila": map[string]int{}, "cofre": map[string]int{},
			"equipado": map[string]string{}, "grimorio": map[string]any{}, "instintos": InstintosPadrao,
		}); err != nil {
			t.Fatal(err)
		}
		pLeg := m.Entrar(idLeg)
		if pLeg.D.EmGuarda || pLeg.D.Fuga {
			t.Fatalf("JSON legado deveria carregar false/false: guarda=%v fuga=%v", pLeg.D.EmGuarda, pLeg.D.Fuga)
		}

		// 2. Saneamento em JogadorLeitura e Entrar: fuga órfã, vida<=0, masmorra e plano rodando.
		idSan, pSan := criarEcoGuarda(t, m, "Saneamento")
		px, py := posicionarForaDaVila(t, m, pSan)
		dOrfa := *pSan.D
		dOrfa.X, dOrfa.Y = px, py
		dOrfa.EmGuarda, dOrfa.Fuga, dOrfa.Plano = false, true, nil
		if err := m.Banco.Salvar(idSan, &dOrfa); err != nil {
			t.Fatal(err)
		}
		m.tirar(pSan)
		delete(m.Jogadores, idSan)

		pl, online := m.JogadorLeitura(idSan)
		if pl == nil || online || pl.D.Fuga || pl.DBSujo {
			t.Fatalf("JogadorLeitura não saneou fuga órfã sem sujar DB: pl=%v online=%v fuga=%v sujo=%v", pl != nil, online, pl != nil && pl.D.Fuga, pl != nil && pl.DBSujo)
		}
		var salvo DadosPersonagem
		if !m.Banco.Carregar(idSan, &salvo) || !salvo.Fuga {
			t.Fatal("JogadorLeitura não deve gravar no banco")
		}
		pSan2 := m.Entrar(idSan)
		if pSan2.D.Fuga {
			t.Error("Entrar não saneou fuga órfã")
		}
		m.tirar(pSan2)
		delete(m.Jogadores, idSan)

		// Vida <= 0 -> Fuga limpa, EmGuarda mantido.
		dMorto := dOrfa
		dMorto.Vida, dMorto.EmGuarda, dMorto.Fuga, dMorto.Plano = 0, true, true, nil
		if err := m.Banco.Salvar(idSan, &dMorto); err != nil {
			t.Fatal(err)
		}
		pMorto := m.Entrar(idSan)
		if pMorto.D.Fuga || !pMorto.D.EmGuarda {
			t.Errorf("vida<=0 deveria limpar fuga e manter guarda: guarda=%v fuga=%v", pMorto.D.EmGuarda, pMorto.D.Fuga)
		}
		m.tirar(pMorto)
		delete(m.Jogadores, idSan)

		// Plano rodando -> EmGuarda limpo.
		dRod := dOrfa
		dRod.EmGuarda, dRod.Fuga = true, false
		dRod.Plano = &EstadoPlano{Plano: plano([]Passo{passoDe("cacar", "lobo", 5)}), Situacao: "rodando", Origem: "agente"}
		if err := m.Banco.Salvar(idSan, &dRod); err != nil {
			t.Fatal(err)
		}
		pRod := m.Entrar(idSan)
		if pRod.D.EmGuarda {
			t.Error("plano rodando deveria limpar EmGuarda no Entrar")
		}
		m.tirar(pRod)
		delete(m.Jogadores, idSan)

		// Dentro de sala de masmorra -> Fuga limpa, EmGuarda mantido.
		po := m.Masmorra.portaPorID(MASMORRA_COVIL)
		dMas := dOrfa
		dMas.X, dMas.Y = po.Sala.X+1, po.Sala.Y+1
		dMas.EmGuarda, dMas.Fuga, dMas.Plano = true, true, nil
		if err := m.Banco.Salvar(idSan, &dMas); err != nil {
			t.Fatal(err)
		}
		pMas := m.Entrar(idSan)
		if pMas.D.Fuga || !pMas.D.EmGuarda {
			t.Errorf("masmorra deveria limpar fuga e manter guarda: guarda=%v fuga=%v", pMas.D.EmGuarda, pMas.D.Fuga)
		}
		m.tirar(pMas)
		delete(m.Jogadores, idSan)

		// Plano rodando -> EmGuarda limpo; UsarCurva preserva emGuarda/fuga.
		idCurva, pCurva := criarEcoGuarda(t, m, "CurvaGuarda")
		posicionarForaDaVila(t, m, pCurva)
		pCurva.D.EmGuarda, pCurva.D.Fuga = true, true
		pCurva.D.Curva = CURVA_DE_SEMPRE
		m.Fechar()
		if _, err := m.Banco.UsarCurva(true); err != nil {
			t.Fatal(err)
		}
		var aposCurva DadosPersonagem
		if !m.Banco.Carregar(idCurva, &aposCurva) {
			t.Fatal("falha ao carregar ficha pós UsarCurva")
		}
		if !aposCurva.EmGuarda || !aposCurva.Fuga {
			t.Errorf("UsarCurva não preservou guarda/fuga: guarda=%v fuga=%v", aposCurva.EmGuarda, aposCurva.Fuga)
		}
		curva.Store(CURVA_DE_SEMPRE)
	})
}
