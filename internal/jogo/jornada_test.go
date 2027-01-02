package jogo

import (
	"encoding/json"
	"fmt"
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

// prepararPlanoNaLuta deixa o personagem no campo, lutando por um plano de caça, como quem já saiu da vila.
func prepararPlanoNaLuta(t *testing.T, w *ambiente, nome, origem string) *Jogador {
	t.Helper()
	p := w.jogador(nome)
	p.D.AgentePermitido = true
	if r := w.mundo.IniciarPlano(p, plano([]Passo{passoDe("cacar", "rato", 400)}, 0), origem); !r.Ok {
		t.Fatal(r.Erro)
	}
	w.avancar(300, func() bool { return !w.mundo.Mapa.Seguro(p.X, p.Y) && w.mundo.Atividade(p) == AtividadeLutando })
	if p.D.Plano == nil || p.D.Plano.Situacao != "rodando" {
		t.Fatalf("%s: plano não ficou rodando na luta", nome)
	}
	return p
}

// Quem cai da conexão enquanto o personagem caminha para pausar não pode ficar pausado para sempre: o Eco retoma
// cerca de 1 minuto depois, como quem caiu já em pausa. Vale para plano humano e de agente.
func TestPausaQuedaAntesOuDepoisDeChegar(t *testing.T) {
	for _, antes := range []bool{true, false} {
		for _, origem := range []string{"humano", "agente"} {
			t.Run(fmt.Sprintf("antes=%v/%s", antes, origem), func(t *testing.T) {
				w := novoMundo(t)
				p := prepararPlanoNaLuta(t, w, "Queda", origem)
				w.mundo.Conectar(p)
				if r := w.mundo.PausarEmSeguranca(p); !r.Ok {
					t.Fatal(r.Erro)
				}
				if antes {
					w.mundo.Desconectar(p)
				}
				w.avancar(180, func() bool { return p.D.Plano.Situacao == "pausado" })
				if p.D.Plano.Situacao != "pausado" {
					t.Fatalf("não pausou: %+v", p.D.Plano)
				}
				if !antes {
					w.mundo.Desconectar(p)
				}
				caiuEm := w.mundo.Agora
				if antes {
					caiuEm = p.SoltaEm - voltaDoHumano // a queda armou a retomada na hora de cair
				}
				if p.SoltaEm != caiuEm+voltaDoHumano {
					t.Fatalf("retomada não armada para ~1 min após a queda: SoltaEm=%d agora=%d caiuEm=%d", p.SoltaEm, w.mundo.Agora, caiuEm)
				}
				// Antes do prazo, continua em pausa.
				if resta := caiuEm + voltaDoHumano - w.mundo.Agora - 500; resta > 0 {
					w.avancar(float64(resta) / 1000)
				}
				if p.D.Plano.Situacao != "pausado" {
					t.Fatalf("retomou antes do prazo: %+v", p.D.Plano)
				}
				w.avancar(2)
				if p.D.Plano.Situacao != "rodando" || p.D.Plano.Pausar || p.Assumido {
					t.Fatalf("não retomou depois do prazo: situação=%s pausar=%v assumido=%v soltaEm=%d", p.D.Plano.Situacao, p.D.Plano.Pausar, p.Assumido, p.SoltaEm)
				}
				if origem == "agente" && w.mundo.AgentePode(p) != "" {
					t.Fatalf("plano de agente ficou trancado: %s", w.mundo.AgentePode(p))
				}
			})
		}
	}
}

// Reconectar antes do prazo cancela a retomada automática: o plano segue em pausa esperando a pessoa.
func TestPausaQuedaReconectarCancelaRetomada(t *testing.T) {
	w := novoMundo(t)
	p := prepararPlanoNaLuta(t, w, "Volta", "humano")
	w.mundo.Conectar(p)
	w.mundo.PausarEmSeguranca(p)
	w.mundo.Desconectar(p)
	w.avancar(180, func() bool { return p.D.Plano.Situacao == "pausado" })
	if p.SoltaEm == 0 {
		t.Fatal("queda não armou a retomada")
	}
	w.avancar(20)
	w.mundo.Conectar(p)
	if p.SoltaEm != 0 {
		t.Fatal("reconectar não cancelou a retomada")
	}
	w.avancar(120)
	if p.D.Plano.Situacao != "pausado" || p.D.Plano.Pausar {
		t.Fatalf("plano não ficou em pausa: %+v", p.D.Plano)
	}
}

// Servidor reiniciado com a pausa pedida e ninguém conectado também não fica parado para sempre.
func TestPausaServidorReiniciadoComPausar(t *testing.T) {
	for _, origem := range []string{"humano", "agente"} {
		t.Run(origem, func(t *testing.T) {
			banco, _ := Abrir(":memory:")
			t.Cleanup(func() { banco.Fechar() })
			w := novoMundoEm(t, banco)
			p := prepararPlanoNaLuta(t, w, "Reinicio", origem)
			w.mundo.Conectar(p)
			if r := w.mundo.PausarEmSeguranca(p); !r.Ok {
				t.Fatal(r.Erro)
			}
			if !p.D.Plano.Pausar || p.D.Plano.Situacao != "rodando" {
				t.Fatalf("pausa não ficou pedida: %+v", p.D.Plano)
			}
			if err := banco.Salvar(p.D.ID, p.D); err != nil {
				t.Fatal(err)
			}
			w2 := novoMundoEm(t, banco)
			p2 := w2.mundo.Entrar(p.D.ID)
			if p2 == nil || p2.D.Plano == nil {
				t.Fatal("não entrou com o plano salvo")
			}
			if p2.SoltaEm == 0 {
				t.Fatalf("reinício não armou a retomada: pausar=%v pausado=%v", p2.D.Plano.Pausar, p2.D.Plano.Situacao == "pausado")
			}
			w2.avancar(30)
			if p2.D.Plano.Situacao == "rodando" {
				t.Fatalf("retomou antes do prazo: %+v", p2.D.Plano)
			}
			w2.avancar(40)
			if p2.D.Plano.Situacao != "rodando" || p2.D.Plano.Pausar || p2.Assumido {
				t.Fatalf("não retomou depois do prazo: situação=%s pausar=%v assumido=%v soltaEm=%d", p2.D.Plano.Situacao, p2.D.Plano.Pausar, p2.Assumido, p2.SoltaEm)
			}
			if origem == "agente" && w2.mundo.AgentePode(p2) != "" {
				t.Fatalf("plano de agente ficou trancado depois do reinício: %s", w2.mundo.AgentePode(p2))
			}
		})
	}
}

// Pausar em luta com Revidar ligado larga a luta e vai ao lugar seguro; o recuo por vida baixa e a cura continuam.
func TestPausaEmLutaNaoRevidar(t *testing.T) {
	for _, revidar := range []bool{true, false} {
		t.Run(fmt.Sprintf("revidar=%v", revidar), func(t *testing.T) {
			w := novoMundo(t)
			p := prepararPlanoNaLuta(t, w, "Luta", "humano")
			p.D.Instintos.Revidar = revidar
			var c *CriaturaViva
			for _, q := range w.mundo.Criaturas {
				if p.Foco != nil && q.ID == p.Foco.ID {
					c = q
				}
			}
			if c == nil {
				t.Fatal("sem criatura no foco")
			}
			c.Vida = 100000
			w.avancar(10, func() bool { return p.Agressor != nil })
			x, y, v := p.X, p.Y, p.D.Vida
			if r := w.mundo.PausarEmSeguranca(p); !r.Ok {
				t.Fatal(r.Erro)
			}
			w.avancar(20, func() bool { return p.D.Plano.Situacao == "pausado" })
			if p.D.Plano.Situacao != "pausado" || !w.mundo.Mapa.Seguro(p.X, p.Y) {
				t.Fatalf("não pausou em segurança: situação=%s andou=%d vida %.0f -> %.0f foco=%+v", p.D.Plano.Situacao, cheb(x, y, p.X, p.Y), v, p.D.Vida, p.Foco)
			}
			if p.Foco != nil {
				t.Fatalf("continuou com alvo na pausa: %+v", p.Foco)
			}
		})
	}
}

// Durante a ida para pausar, o recuo por vida baixa e a cura continuam valendo mesmo com Revidar ligado.
func TestPausaEmLutaMantemRecuoECura(t *testing.T) {
	w := novoMundo(t)
	p := prepararPlanoNaLuta(t, w, "Recuo", "humano")
	p.D.Instintos.Revidar = true
	p.D.Instintos.Esquivar = false
	p.D.Instintos.CurarAbaixo, p.D.Instintos.FugirAbaixo = 99, 95
	p.D.Mochila["lambari_assado"] = 1
	p.ComerEm = 0
	if r := w.mundo.PausarEmSeguranca(p); !r.Ok {
		t.Fatal(r.Erro)
	}
	p.D.Vida = float64(w.mundo.VidaMaxima(p)) * 0.3
	antes := p.D.Mochila["lambari_assado"]
	p.LivreEm = 0 // sem a recarga do golpe, para o instinto responder já no próximo tique
	w.avancar(float64(TICK) / 1000)
	if !p.D.Fuga {
		t.Fatalf("recuo por vida baixa não disparou durante a pausa: vida=%.0f fuga=%v", p.D.Vida, p.D.Fuga)
	}
	if p.D.Mochila["lambari_assado"] >= antes {
		t.Fatalf("cura não aconteceu durante a pausa: %d -> %d", antes, p.D.Mochila["lambari_assado"])
	}
}

// A prévia do jogador não manda usar a guarda do plano (que não existe nessa tela); o MCP mantém o texto.
func TestPreviaAvisoCriaturasFortes(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Aviso")
	escolhido := ""
	for _, k := range ordemRecursos {
		pl := plano([]Passo{passoDe("coletar", k, 1)})
		_, erros, avisos, _ := w.mundo.ConferirPlano(p, pl)
		if len(erros) == 0 && strings.Contains(strings.Join(avisos, " "), "use a guarda do plano") {
			escolhido = k
			break
		}
	}
	if escolhido == "" {
		t.Fatal("nenhum recurso disparou o aviso de criaturas fortes para a conferência")
	}
	pl := plano([]Passo{passoDe("coletar", escolhido, 1)})
	_, _, avisos, _ := w.mundo.ConferirPlano(p, pl)
	if !strings.Contains(strings.Join(avisos, " "), "use a guarda do plano") {
		t.Fatalf("ConferirPlano (MCP) deveria manter o texto da guarda: %v", avisos)
	}
	v := w.mundo.PreverPlano(p, pl)
	esperado := fmt.Sprintf("Há criaturas fortes perto de alguns pontos de %s. Fique de olho na vida.", RECURSOS[escolhido].Nome)
	achou := false
	for _, a := range v.Avisos {
		if strings.Contains(a.Texto, "guarda do plano") {
			t.Errorf("prévia do jogador ainda manda usar a guarda: %s", a.Texto)
		}
		if strings.Contains(a.Texto, esperado) {
			achou = true
			if a.Passo != 1 {
				t.Errorf("aviso sem o passo: %+v", a)
			}
		}
	}
	if !achou {
		t.Fatalf("prévia sem o aviso esperado %q: %+v", esperado, v.Avisos)
	}
}

// Plano que se repete e gasta material que ele mesmo não repõe avisa para quantas voltas o estoque dá.
func TestPreviaMaterialQueAcabaNasVoltas(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Material")
	p.D.Mochila["minerio_cobre"] = 13
	fabrica := func(repetir int) Plano {
		return plano([]Passo{passoItem("fabricar", "barra_cobre", 6)}, repetir)
	}
	avisosDe := func(pl Plano) []AvisoPrevia {
		v := w.mundo.PreverPlano(p, pl)
		if !v.Pode {
			t.Fatalf("o aviso não deveria impedir começar: %+v", v.Avisos)
		}
		return v.Avisos
	}
	tem := func(l []AvisoPrevia, texto string) *AvisoPrevia {
		for i := range l {
			if strings.Contains(l[i].Texto, texto) {
				return &l[i]
			}
		}
		return nil
	}
	if a := tem(avisosDe(fabrica(0)), "O material dá para 1 volta. Depois disso, o plano para."); a == nil {
		t.Fatal("plano sem fim com 13 minérios e 12 por volta deveria avisar que dá para 1 volta")
	} else if a.Tipo == AvisoImpossivel || a.Passo != 0 {
		t.Fatalf("aviso do material deveria ser condicional e do plano todo: %+v", a)
	}
	if a := tem(avisosDe(fabrica(5)), "O material dá para 1 volta. Depois disso, o plano para."); a == nil {
		t.Fatal("plano de 5 voltas com estoque para 1 deveria avisar")
	}
	p.D.Cofre["minerio_cobre"] = 12 // 25 no total: dá para 2 voltas
	if a := tem(avisosDe(fabrica(5)), "O material dá para 2 voltas. Depois disso, o plano para."); a == nil {
		t.Fatal("plano de 5 voltas com estoque para 2 deveria avisar que dá para 2")
	}
	if a := tem(avisosDe(fabrica(2)), "O material"); a != nil {
		t.Fatalf("estoque para todas as voltas pedidas não deveria avisar: %q", a.Texto)
	}
	// Repõe o que gasta: coleta o minério antes de fabricar.
	repõe := plano([]Passo{passoDe("coletar", "cobre", 12), passoItem("fabricar", "barra_cobre", 6)}, 0)
	if a := tem(avisosDe(repõe), "O material"); a != nil {
		t.Fatalf("plano que repõe o material não deveria avisar: %q", a.Texto)
	}
}

// Plano que depende da venda para pagar uma compra: avisa quando a venda pode não cobrir; não deixa começar pela
// prévia quando dá para ter certeza de que não cobre. ConferirPlano (MCP) continua aceitando.
func TestPreviaVendaParaPagarCompra(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Ouro")
	p.D.Ouro = 15
	p.D.Mochila = map[string]int{}
	venderComprar := plano([]Passo{{Acao: "vender"}, passoItem("comprar", "vara_tosca", 1)})
	if _, erros, _, _ := w.mundo.ConferirPlano(p, venderComprar); len(erros) != 0 {
		t.Fatalf("ConferirPlano (MCP) não deveria mudar o que aceita: %v", erros)
	}
	v := w.mundo.PreverPlano(p, venderComprar)
	if v.Pode {
		t.Fatalf("sem nada vendável e com 15 de ouro, não deveria poder começar: %+v", v.Avisos)
	}
	achou := false
	for _, a := range v.Avisos {
		if a.Tipo == AvisoImpossivel && strings.Contains(a.Texto, "venda") && strings.Contains(a.Texto, "25") {
			achou = true
		}
	}
	if !achou {
		t.Fatalf("faltou aviso impossível dizendo que a venda não cobre a compra: %+v", v.Avisos)
	}
	// Cofre não conta para a venda: a venda é da mochila.
	p.D.Cofre["minerio_cobre"] = 100
	if v := w.mundo.PreverPlano(p, venderComprar); v.Pode {
		t.Fatalf("cofre não é vendido diretamente; não deveria poder começar: %+v", v.Avisos)
	}
	// Venda incerta (saque de caça) pode cobrir: avisa, mas deixa começar.
	incerto := plano([]Passo{passoDe("cacar", "rato", 5), {Acao: "vender"}, passoItem("comprar", "vara_tosca", 1)})
	vi := w.mundo.PreverPlano(p, incerto)
	if !vi.Pode {
		t.Fatalf("venda incerta deveria continuar podendo começar: %+v", vi.Avisos)
	}
	achou = false
	for _, a := range vi.Avisos {
		if a.Tipo == AvisoCondicional && strings.Contains(strings.ToLower(a.Texto), "venda") && strings.Contains(strings.ToLower(a.Texto), "pode não cobrir") {
			achou = true
		}
	}
	if !achou {
		t.Fatalf("faltou aviso de que a venda pode não cobrir a compra: %+v", vi.Avisos)
	}
	// Venda garantida que cobre: pode começar, sem aviso de venda.
	p.D.Mochila["minerio_cobre"] = 10
	vc := w.mundo.PreverPlano(p, venderComprar)
	if !vc.Pode {
		t.Fatalf("venda garantida que cobre deveria poder começar: %+v", vc.Avisos)
	}
	for _, a := range vc.Avisos {
		if strings.Contains(strings.ToLower(a.Texto), "venda") {
			t.Fatalf("venda garantida que cobre não deveria avisar: %+v", a)
		}
	}
}

// O próximo objetivo de um contrato aceito mostra quanto ele paga, sem mudar o tamanho nem o prêmio.
func TestObjetivoDeContratoAceitoMostraPremio(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Contrato")
	p.D.Primeiros = nil
	p.D.Mochila = map[string]int{}
	p.D.Cofre = map[string]int{}
	var aceito *Contrato
	for i := range p.D.Contratos {
		c := &p.D.Contratos[i]
		if c.Aceito || w.mundo.Contratos.travaCota(p, c.Tamanho, false) != "" {
			continue
		}
		if r := w.mundo.Contratos.Aceitar(p, c.ID); r.Ok {
			aceito = c
			break
		}
	}
	if aceito == nil {
		t.Fatal("nenhum contrato pôde ser aceito")
	}
	antes := *aceito
	o := DadosJornada(w.mundo, p).Objetivo
	if o == nil || o.Tipo != "contrato" || o.Estado != "aceito" {
		t.Fatalf("próximo objetivo deveria ser o contrato aceito: %+v", o)
	}
	esperado := fmt.Sprintf("Paga %d de ouro.", antes.Ouro)
	if !strings.Contains(o.Texto, esperado) {
		t.Fatalf("objetivo sem o prêmio %q: %+v", esperado, o)
	}
	if aceito.Ouro != antes.Ouro || aceito.Quantidade != antes.Quantidade || aceito.XP != antes.XP {
		t.Fatalf("aceitar mudou o contrato: antes=%+v depois=%+v", antes, *aceito)
	}
}

// Depois de vender muito, o preço de agora fica baixo, mas se recupera enquanto o Eco trabalha: a prévia não pode
// bloquear o plano que conclui de verdade. O teto para impedir é o preço cheio, sem a queda da demanda.
func TestPreviaVendaComPrecoBaixoNaoBloqueia(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Feira")
	p.D.Mochila["madeira_pinho"] = 60
	w.mundo.venderNpc(p, "madeira_pinho", 60) // derruba o preço da madeira
	p.D.Ouro = 0
	pl := plano([]Passo{passoDe("coletar", "pinheiro", 40), {Acao: "vender"}, passoItem("comprar", "pao", 8)}, 1)
	v := w.mundo.PreverPlano(p, pl)
	if !v.Pode {
		t.Fatalf("a prévia bloqueou um plano que funciona: %+v", v.Avisos)
	}
	for _, a := range v.Avisos {
		if a.Tipo == AvisoImpossivel {
			t.Fatalf("aviso impossível indevido: %s", a.Texto)
		}
	}
	if r := w.mundo.IniciarPlano(p, pl, "humano"); !r.Ok {
		t.Fatalf("iniciar: %s", r.Erro)
	}
	w.avancar(900, func() bool { return p.D.Plano == nil })
	if p.D.Plano != nil {
		t.Fatalf("o plano não terminou em 15 min simulados: passo %d, ouro %d", p.D.Plano.Indice, p.D.Ouro)
	}
	if p.D.Mochila["pao"] < 8 {
		t.Fatalf("não comprou os pães: mochila %v, ouro %d", p.D.Mochila, p.D.Ouro)
	}
	if p.D.Ouro <= 0 {
		t.Fatalf("o plano deveria sobrar ouro, sobrou %d", p.D.Ouro)
	}
}

// Material que o plano pode obter pela caça não leva o aviso de estoque por voltas: a caça repõe o couro e o passo
// de fabricar já avisa o que não é garantido. O aviso continua valendo para material sem fonte incerta (minério).
func TestPreviaMaterialDeCacaNaoAvisaFalta(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Couro")
	p.D.XP[PericiaOficio] = XpDoNivel(2)
	p.D.Mochila["lambari_assado"] = 10
	pl := plano([]Passo{passoDe("cacar", "rato", 38), passoItem("fabricar", "gibao_couro", 1)}, 0)
	v := w.mundo.PreverPlano(p, pl)
	if !v.Pode {
		t.Fatalf("a prévia bloqueou o plano de caça e fabrico: %+v", v.Avisos)
	}
	for _, a := range v.Avisos {
		if strings.Contains(a.Texto, "O material") {
			t.Fatalf("aviso falso de material que a caça repõe: %s", a.Texto)
		}
	}
	if r := w.mundo.IniciarPlano(p, pl, "humano"); !r.Ok {
		t.Fatalf("iniciar: %s", r.Erro)
	}
	w.avancar(1800, func() bool { return p.D.Mochila["gibao_couro"] >= 1 || p.D.Plano == nil })
	if p.D.Plano == nil {
		t.Fatalf("o plano parou antes de fabricar: %s", ultimo(p, "plano"))
	}
	if p.D.Mochila["gibao_couro"] < 1 {
		t.Fatalf("não fabricou nenhum gibão em 30 min simulados (couro %d)", p.D.Mochila["couro"])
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
