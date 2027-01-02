package jogo

import "testing"

// O plano acaba sozinho no meio de uma luta: o Eco continua se curando, revidando e recuando.

func fimDoPlano(como string) func(*Mundo, *Jogador) {
	return func(m *Mundo, p *Jogador) { m.EncerrarPlano(p, como, "Fim.") }
}

func TestFimDoPlanoMantemCuraEDefesa(t *testing.T) {
	for _, como := range []string{"concluido", "falhou"} {
		w, p := pararNaLuta(t, "lobo", 0.4, fimDoPlano(como))
		vida := p.D.Vida
		w.avancar(float64(TICK) / 1000)
		if p.D.Mochila["dourado_assado"] != 9 || p.D.Vida <= vida {
			t.Errorf("%s: não se curou: vida %.0f -> %.0f, comida %d", como, vida, p.D.Vida, p.D.Mochila["dourado_assado"])
		}
		if p.D.Fuga || p.Foco == nil || p.Foco.Tipo != "atacar" {
			t.Errorf("%s: deveria se defender de um lobo: fuga=%v foco=%+v", como, p.D.Fuga, p.Foco)
		}
	}
}

// O fim de verdade, pela última volta do plano, diante de quem mata um Eco parado.
func TestFimDoPlanoDianteDoGuardiao(t *testing.T) {
	w, p := pararNaLuta(t, "guardiao", 0.6, func(m *Mundo, p *Jogador) {
		vestir(p.D, 26)
		p.D.Mochila = map[string]int{"pocao_vida": 13}
		e := p.D.Plano
		e.Plano.Repetir, e.Indice, e.Avancou = 1, len(e.Plano.Passos), true
		m.conduzir(p)
	})
	caiu := false
	w.avancar(120, func() bool {
		p.AgenteEm = w.mundo.Agora
		caiu = caiu || p.RenasceEm != 0
		return caiu || p.Agressor == nil && w.mundo.Mapa.Seguro(p.X, p.Y)
	})
	if caiu {
		t.Errorf("caiu com %d poções na mochila", p.D.Mochila["pocao_vida"])
	}
}

// Quem está no comando decide: o fim de um plano que ele pausou, ou assumir depois do fim, não liga os instintos.
func TestFimDoPlanoComHumanoNoComando(t *testing.T) {
	for nome, fim := range map[string]func(*Mundo, *Jogador){
		"pausado": func(m *Mundo, p *Jogador) {
			m.Tomar(p)
			m.EncerrarPlano(p, "falhou", "Fim.")
		},
		"assumir depois": func(m *Mundo, p *Jogador) {
			m.EncerrarPlano(p, "falhou", "Fim.")
			m.Tomar(p)
		},
	} {
		w, p := pararNaLuta(t, "lobo", 0.4, fim)
		w.avancar(float64(TICK) / 1000)
		if p.D.EmGuarda || p.D.Mochila["dourado_assado"] != 10 {
			t.Errorf("%s: instintos agiram: guarda=%v comida=%d", nome, p.D.EmGuarda, p.D.Mochila["dourado_assado"])
		}
	}
}

// Um pedido breve que termina devolve o plano que esperava. Rodando, quem cuida é ele; em pausa, vale a guarda.
func TestFimDoPedidoBreve(t *testing.T) {
	for _, emPausa := range []bool{false, true} {
		w := novoMundo(t)
		p := prepararPlanoNaLuta(t, w, "Breve", "agente")
		p.D.Interrompido = clonarEstadoPlano(p.D.Plano)
		if emPausa {
			p.D.Interrompido.Situacao = "pausado"
		}
		p.D.Plano.Breve = true
		w.mundo.EncerrarPlano(p, "concluido", "Fim.")
		if p.D.Plano == nil || p.D.EmGuarda != (p.D.Plano.Situacao != "rodando") || p.D.EmGuarda != emPausa {
			t.Errorf("pausa=%v: plano %+v guarda=%v", emPausa, p.D.Plano, p.D.EmGuarda)
		}
	}
}

// Assumir e depois mandar um plano deixa o Eco conduzindo de novo: o fim desse plano também liga a guarda.
func TestFimDoPlanoDepoisDeAssumir(t *testing.T) {
	for _, breve := range []bool{false, true} {
		w := novoMundo(t)
		p := prepararPlanoNaLuta(t, w, "Assumido", "agente")
		w.mundo.Conectar(p)
		if breve {
			p.D.Interrompido = clonarEstadoPlano(p.D.Plano) // o plano do agente espera o pedido breve da pessoa
			p.D.Plano.Origem, p.D.Plano.Breve = "humano", true
			p.Assumido = true
		} else {
			w.mundo.Tomar(p)
			if r := w.mundo.IniciarPlano(p, plano([]Passo{passoDe("cacar", "rato", 5)}), "humano"); !r.Ok {
				t.Fatal(r.Erro)
			}
		}
		if !p.Assumido {
			t.Fatal("a pessoa deveria estar no comando")
		}
		p.D.Instintos = InstintosPadrao
		p.D.Mochila = map[string]int{"dourado_assado": 5}
		p.D.Vida = float64(w.mundo.VidaMaxima(p)) * 0.4
		p.ComerEm, p.LivreEm = 0, 0
		w.mundo.EncerrarPlano(p, "concluido", "Fim.")
		w.avancar(float64(TICK) / 1000)
		if !p.D.EmGuarda || p.D.Mochila["dourado_assado"] != 4 {
			t.Errorf("breve=%v: guarda=%v comida=%d", breve, p.D.EmGuarda, p.D.Mochila["dourado_assado"])
		}
	}
}
