package jogo

import "testing"

// "parar" do agente no meio de uma luta (issue #147).

// pararNaLuta põe um agressor ao lado de quem caçava e manda parar.
func pararNaLuta(t *testing.T, tipo string, vida float64, parar func(*Mundo, *Jogador)) (*ambiente, *Jogador) {
	t.Helper()
	w := novoMundo(t)
	p := prepararPlanoNaLuta(t, w, "Parado", "agente")
	p.D.XP[PericiaCombate] = XpDoNivel(26)
	p.D.Mochila = map[string]int{"dourado_assado": 10}
	p.D.Instintos = InstintosPadrao
	x, y := p.X, p.Y
	var c *CriaturaViva
	for _, q := range w.mundo.Criaturas {
		if q.Tipo == tipo {
			c = q
			break
		}
	}
	if c == nil {
		t.Fatalf("não há %s no mapa", tipo)
	}
	porEntidade(w.mundo, p, x, y)
	porEntidade(w.mundo, c, x+1, y)
	c.OrigemX, c.OrigemY = x, y
	c.Vida, c.RenasceEm, c.Alvo = c.VidaMax, 0, p
	p.Agressor, p.Foco, p.ComerEm, p.LivreEm = c, nil, 0, 0
	p.D.Vida = float64(w.mundo.VidaMaxima(p)) * vida
	p.AgenteEm = w.mundo.Agora
	parar(w.mundo, p)
	if p.D.Plano != nil {
		t.Fatal("o plano não parou")
	}
	return w, p
}

func pararAgente(m *Mundo, p *Jogador) { m.PararPeloAgente(p) }

func TestPararPeloAgenteMantemCuraEDefesa(t *testing.T) {
	w, p := pararNaLuta(t, "lobo", 0.4, pararAgente)
	vida := p.D.Vida
	w.avancar(float64(TICK) / 1000)
	if p.D.Mochila["dourado_assado"] != 9 || p.D.Vida <= vida {
		t.Errorf("não se curou: vida %.0f -> %.0f, comida %d", vida, p.D.Vida, p.D.Mochila["dourado_assado"])
	}
	if p.D.Fuga || p.Foco == nil || p.Foco.Tipo != "atacar" {
		t.Errorf("deveria se defender de um lobo: fuga=%v foco=%+v", p.D.Fuga, p.Foco)
	}
}

func TestPararPeloAgenteRecuaComVidaBaixa(t *testing.T) {
	w, p := pararNaLuta(t, "lobo", 0.1, func(m *Mundo, p *Jogador) {
		p.D.Mochila = map[string]int{}
		m.PararPeloAgente(p)
	})
	w.avancar(float64(TICK) / 1000)
	if !p.D.Fuga {
		t.Fatal("não recuou com a vida baixa")
	}
}

func TestPararPeloAgenteRecuaDeQuemNaoEnfrenta(t *testing.T) {
	for _, revidar := range []bool{true, false} {
		w, p := pararNaLuta(t, "guardiao", 1, func(m *Mundo, p *Jogador) {
			p.D.Instintos.Revidar = revidar
			if revidar {
				p.D.XP[PericiaCombate] = 0 // nível 1: longe demais do agressor
			}
			m.PararPeloAgente(p)
		})
		w.avancar(float64(TICK) / 1000)
		if !p.D.Fuga || p.Foco != nil {
			t.Errorf("revidar=%v: deveria recuar, fuga=%v foco=%+v", revidar, p.D.Fuga, p.Foco)
		}
	}
}

// Quem já recuava não pode parar no meio do caminho. Chegando, fica parado de verdade.
func TestPararPeloAgenteNaoInterrompeORecuo(t *testing.T) {
	w, p := pararNaLuta(t, "lobo", 0.6, func(m *Mundo, p *Jogador) {
		p.D.Fuga = true
		m.PararPeloAgente(p)
	})
	p.Agressor.Alvo = nil
	p.Agressor = nil
	w.avancar(300, func() bool {
		p.AgenteEm = w.mundo.Agora // o agente continua por perto
		return !p.D.Fuga
	})
	if p.D.Fuga || !w.mundo.Mapa.Seguro(p.X, p.Y) {
		t.Fatalf("não chegou a lugar seguro: %d,%d fuga=%v", p.X, p.Y, p.D.Fuga)
	}
	x, y := p.X, p.Y
	w.avancar(30)
	if p.X != x || p.Y != y || p.D.Plano != nil {
		t.Error("deveria ficar parado depois de chegar")
	}
}

// Quem está no comando decide: parar pela tela, ou assumir depois, não liga os instintos.
func TestPararPeloHumanoContinuaIgual(t *testing.T) {
	for nome, parar := range map[string]func(*Mundo, *Jogador){
		"parar": func(m *Mundo, p *Jogador) { m.Parar(p) },
		"assumir depois": func(m *Mundo, p *Jogador) {
			m.PararPeloAgente(p)
			m.Tomar(p)
		},
	} {
		w, p := pararNaLuta(t, "lobo", 0.4, parar)
		w.avancar(float64(TICK) / 1000)
		if p.D.EmGuarda || p.D.Fuga || p.D.Mochila["dourado_assado"] != 10 {
			t.Errorf("%s: instintos agiram sem plano (guarda=%v fuga=%v comida=%d)", nome, p.D.EmGuarda, p.D.Fuga, p.D.Mochila["dourado_assado"])
		}
	}
}

func TestPararPeloAgenteSemPerigoFicaParado(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Quieto")
	w.mundo.IniciarPlano(p, plano([]Passo{{Acao: "esperar", Segundos: ptrInt(60)}}), "agente")
	if w.mundo.PararPeloAgente(p) {
		t.Error("não havia perigo")
	}
	x, y := p.X, p.Y
	w.avancar(20)
	if p.X != x || p.Y != y || p.Foco != nil {
		t.Error("saiu do lugar sem motivo")
	}
	w.mundo.IniciarPlano(p, plano([]Passo{{Acao: "esperar", Segundos: ptrInt(1)}}), "agente")
	if p.D.EmGuarda {
		t.Error("um plano novo encerra a guarda")
	}
}

// O caso do relato: nível 26 contra o Guardião de Cinzas, com 13 poções. Parado sem instintos, morria com elas na mochila.
func TestPararPeloAgenteDianteDoGuardiao(t *testing.T) {
	lutar := func(parar func(*Mundo, *Jogador)) (*ambiente, *Jogador, bool) {
		w, p := pararNaLuta(t, "guardiao", 0.6, func(m *Mundo, p *Jogador) {
			vestir(p.D, 26)
			p.D.Mochila = map[string]int{"pocao_vida": 13}
			parar(m, p)
		})
		caiu := false
		w.avancar(120, func() bool {
			p.AgenteEm = w.mundo.Agora
			caiu = caiu || p.RenasceEm != 0
			return caiu || p.Agressor == nil && w.mundo.Mapa.Seguro(p.X, p.Y)
		})
		return w, p, caiu
	}
	if _, p, caiu := lutar(func(m *Mundo, p *Jogador) { m.Parar(p) }); !caiu || p.D.Mochila["pocao_vida"] != 13 {
		t.Errorf("sem instintos deveria cair com as poções na mochila: caiu=%v poções=%d", caiu, p.D.Mochila["pocao_vida"])
	}
	if _, p, caiu := lutar(pararAgente); caiu {
		t.Errorf("caiu mesmo com os instintos: poções=%d", p.D.Mochila["pocao_vida"])
	}
}

// Num bando, o último agressor pode estar a 3 casas, sem vaga para chegar, enquanto os outros batem de perto.
func TestPararPeloAgenteCercadoRevidaQuemEstaPerto(t *testing.T) {
	w, p := pararNaLuta(t, "lobo", 0.6, func(m *Mundo, p *Jogador) {
		longe := p.Agressor
		porEntidade(m, longe, p.X+3, p.Y)
		for _, c := range m.Criaturas {
			if c.Tipo == "lobo" && c != longe {
				porEntidade(m, c, p.X+1, p.Y)
				c.Vida, c.RenasceEm, c.Alvo = c.VidaMax, 0, p
				break
			}
		}
		m.PararPeloAgente(p)
	})
	w.avancar(float64(TICK) / 1000)
	if p.Foco == nil || p.Foco.Tipo != "atacar" {
		t.Fatalf("não revidou quem estava ao lado: foco=%+v fuga=%v", p.Foco, p.D.Fuga)
	}
	alvo := w.mundo.Entidades[p.Foco.ID].GetCorpo()
	if d := cheb(p.X, p.Y, alvo.X, alvo.Y); d > 1 {
		t.Errorf("mirou quem está a %d casas", d)
	}
}

// Parar um pedido breve devolve o plano que esperava, mas em pausa quando há uma aba aberta: a guarda vale do mesmo jeito.
func TestPararPeloAgenteComPlanoEmPausa(t *testing.T) {
	w := novoMundo(t)
	p := prepararPlanoNaLuta(t, w, "Breve", "agente")
	w.mundo.Conectar(p)
	p.D.Interrompido = clonarEstadoPlano(p.D.Plano)
	p.D.Plano.Breve = true
	p.D.Instintos = InstintosPadrao
	p.D.Mochila = map[string]int{"dourado_assado": 5}
	p.D.Vida = float64(w.mundo.VidaMaxima(p)) * 0.4
	p.ComerEm, p.LivreEm = 0, 0
	w.mundo.PararPeloAgente(p)
	if p.D.Plano == nil || p.D.Plano.Situacao != "pausado" || !p.D.EmGuarda {
		t.Fatalf("esperava o plano em pausa e a guarda ligada: %+v guarda=%v", p.D.Plano, p.D.EmGuarda)
	}
	w.avancar(float64(TICK) / 1000)
	if p.D.Mochila["dourado_assado"] != 4 {
		t.Error("não se curou com o plano em pausa")
	}
	w.mundo.Tomar(p)
	if p.D.EmGuarda {
		t.Error("assumir encerra a guarda")
	}
}

// Parar pela tela durante um recuo não deixa a fuga marcada.
func TestPararPeloHumanoLimpaARetirada(t *testing.T) {
	w, p := pararNaLuta(t, "lobo", 0.6, pararAgente)
	p.D.Fuga = true
	w.mundo.Parar(p)
	if p.D.Fuga || p.D.EmGuarda {
		t.Errorf("fuga=%v guarda=%v", p.D.Fuga, p.D.EmGuarda)
	}
}

// Parado num bando de lobos, ele luta ou vai embora: não fica comendo sem revidar.
func TestPararPeloAgenteNoBandoNaoSoCome(t *testing.T) {
	w, p := pararNaLuta(t, "lobo", 1, func(m *Mundo, p *Jogador) {
		p.D.XP[PericiaCombate] = XpDoNivel(9)
		p.D.Mochila = map[string]int{"dourado_assado": 100}
		n := 0
		for _, c := range m.Criaturas {
			if c.Tipo != "lobo" || n == 6 {
				continue
			}
			d := [][2]int{{2, 0}, {-2, 0}, {0, 2}, {0, -2}, {2, 2}, {-2, -2}}[n]
			n++
			if x, y := p.X+d[0], p.Y+d[1]; m.Mapa.Livre(x, y) {
				porEntidade(m, c, x, y)
				c.OrigemX, c.OrigemY = x, y
				c.Vida, c.RenasceEm, c.Alvo = c.VidaMax, 0, p
			}
		}
		m.PararPeloAgente(p)
	})
	xp := p.D.XP[PericiaCombate]
	w.avancar(180, func() bool { p.AgenteEm = w.mundo.Agora; return p.RenasceEm != 0 })
	if p.D.XP[PericiaCombate] == xp && !w.mundo.Mapa.Seguro(p.X, p.Y) && p.RenasceEm == 0 {
		t.Errorf("nem lutou nem saiu: comida %d", p.D.Mochila["dourado_assado"])
	}
	t.Logf("comida %d, XP +%d, seguro=%v, caiu=%v", p.D.Mochila["dourado_assado"], p.D.XP[PericiaCombate]-xp, w.mundo.Mapa.Seguro(p.X, p.Y), p.RenasceEm != 0)
}

// Quem atira de longe não chega a 2 casas: parado, o Eco só apanharia.
func TestPararPeloAgenteRecuaDoArqueiro(t *testing.T) {
	w, p := pararNaLuta(t, "arqueiro", 1, func(m *Mundo, p *Jogador) {
		a := p.Agressor
		for _, d := range [][2]int{{4, 0}, {-4, 0}, {0, 4}, {0, -4}} {
			if m.Mapa.Livre(p.X+d[0], p.Y+d[1]) && m.Mapa.LinhaLivre(p.X+d[0], p.Y+d[1], p.X, p.Y) {
				porEntidade(m, a, p.X+d[0], p.Y+d[1])
				break
			}
		}
		if cheb(p.X, p.Y, a.X, a.Y) != 4 {
			t.Fatal("sem linha livre para o arqueiro")
		}
		m.PararPeloAgente(p)
	})
	w.avancar(float64(TICK) / 1000)
	if !p.D.Fuga {
		t.Error("ficou parado levando flecha")
	}
}

func TestPararPeloAgenteEmLugarSeguroNaoGastaComida(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Vila")
	w.mundo.IniciarPlano(p, plano([]Passo{{Acao: "esperar", Segundos: ptrInt(60)}}), "agente")
	p.D.Mochila = map[string]int{"dourado_assado": 5}
	w.mundo.PararPeloAgente(p)
	p.D.Vida = float64(w.mundo.VidaMaxima(p)) * 0.35
	vida := p.D.Vida
	p.AgenteEm = w.mundo.Agora // sem agente por perto ele sairia do vale
	w.avancar(20)
	if p.D.Mochila["dourado_assado"] != 5 || p.D.Vida <= vida || p.D.Fuga {
		t.Errorf("comida %d, vida %.0f -> %.0f, fuga=%v", p.D.Mochila["dourado_assado"], vida, p.D.Vida, p.D.Fuga)
	}
	p.D.Vida = float64(w.mundo.VidaMaxima(p)) * 0.35
	p.Veneno = &VenenoAtivo{Em: w.mundo.Agora + 60_000, Restam: 5, Dano: 5}
	w.avancar(1)
	if p.D.Mochila["dourado_assado"] != 4 {
		t.Error("com veneno a vida não volta sozinha: deveria comer")
	}
}

// A pessoa pausa e fecha a aba; o agente para antes de o Eco retomar sozinho. Esse prazo não pode desligar a guarda.
func TestPararPeloAgenteGuardaSobreviveAoPrazoDaPausa(t *testing.T) {
	w := novoMundo(t)
	p := prepararPlanoNaLuta(t, w, "Prazo", "humano")
	w.mundo.Conectar(p)
	w.mundo.Tomar(p)
	w.mundo.Desconectar(p)
	if p.SoltaEm == 0 {
		t.Fatal("o prazo não foi armado")
	}
	w.mundo.PararPeloAgente(p)
	w.mundo.soltar(p)
	if !p.D.EmGuarda {
		t.Error("a guarda se desligou sozinha")
	}
	w.mundo.IniciarPlano(p, plano([]Passo{{Acao: "esperar", Segundos: ptrInt(5)}}), "agente")
	p.D.EmGuarda = true
	w.mundo.Retomar(p)
	if p.D.EmGuarda {
		t.Error("devolver com um plano encerra a guarda")
	}
}
