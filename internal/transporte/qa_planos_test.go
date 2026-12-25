package transporte

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

// agenteQA joga pelo MCP local, com um personagem sintético e o relógio do mundo nas mãos do teste.
type agenteQA struct {
	t     *testing.T
	st    *servidorTeste
	chave string
	id    int64
}

func novoAgenteQA(t *testing.T, st *servidorTeste, nome string) *agenteQA {
	t.Helper()
	id, ok, err := st.srv.banco.CriarConta(nome, "senha-de-teste")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	chave, err := st.srv.banco.GerarChave(id)
	if err != nil {
		t.Fatal(err)
	}
	a := &agenteQA{t: t, st: st, chave: chave, id: id}
	a.mexer(func(m *jogo.Mundo, p *jogo.Jogador) {
		p.D.Alforjes = 4
		p.D.XP[jogo.PericiaCombate] = jogo.XpDoNivel(23)
		p.D.XP[jogo.PericiaMineracao] = jogo.XpDoNivel(15)
		p.D.XP[jogo.PericiaColeta] = jogo.XpDoNivel(6)
		p.D.Vida = float64(m.VidaMaxima(p))
	})
	return a
}

func (a *agenteQA) mexer(f func(*jogo.Mundo, *jogo.Jogador)) {
	a.st.srv.mundo.Travar()
	defer a.st.srv.mundo.Destravar()
	f(a.st.srv.mundo, a.st.srv.mundo.Entrar(a.id))
}

func (a *agenteQA) usar(nome string, args map[string]any) string {
	a.t.Helper()
	b, _ := json.Marshal(mcpCall(a.t, a.st.http, a.chave, "tools/call", map[string]any{"name": nome, "arguments": args}))
	return string(b)
}

// terminar acompanha o plano pela ferramenta aguardar, em tempo real, e devolve tudo o que o agente leu.
func (a *agenteQA) terminar() string {
	a.t.Helper()
	tudo := ""
	for fim := time.Now().Add(40 * time.Second); time.Now().Before(fim); {
		tudo += a.usar("aguardar", map[string]any{"segundos": 10})
		acabou := false
		a.mexer(func(_ *jogo.Mundo, p *jogo.Jogador) { acabou = p.D.Plano == nil })
		if acabou {
			return tudo
		}
	}
	a.t.Fatal("o plano não terminou:", tudo)
	return ""
}

func passosQA(passos ...map[string]any) map[string]any {
	return map[string]any{"intencao": "QA", "passos": passos}
}

func contemQA(t *testing.T, onde, texto string, partes ...string) {
	t.Helper()
	for _, q := range partes {
		if !strings.Contains(texto, q) {
			t.Errorf("%s: faltou %q em %s", onde, q, texto)
		}
	}
}

func TestMcpTransferenciaParcialNaoConclui(t *testing.T) {
	st := novoServidorTeste(t)

	t.Run("retirar", func(t *testing.T) {
		a := novoAgenteQA(t, st, "RetiraQA")
		a.mexer(func(_ *jogo.Mundo, p *jogo.Jogador) {
			p.D.Mochila = map[string]int{"pao": 27}
			p.D.Cofre = map[string]int{"minerio_ferro": 565}
		})
		pl := passosQA(map[string]any{"acao": "retirar", "item": "minerio_ferro", "quantidade": 114}, map[string]any{"acao": "vender", "item": "minerio_ferro"})
		contemQA(t, "conferir", a.usar("conferir_plano", pl), `"tipo":"interrompe"`, "113 de 114")
		a.usar("executar_plano", pl)
		s := a.terminar()
		contemQA(t, "aguardar", s, "Passo 1 falhou", "113 de 114")
		if strings.Contains(s, "Plano concluído") {
			t.Error("concluiu:", s)
		}
		a.mexer(func(_ *jogo.Mundo, p *jogo.Jogador) {
			if p.D.Mochila["minerio_ferro"] != 113 || p.D.Cofre["minerio_ferro"] != 452 {
				t.Error("mochila", p.D.Mochila, "cofre", p.D.Cofre)
			}
		})
	})

	t.Run("depositar", func(t *testing.T) {
		a := novoAgenteQA(t, st, "DepositaQA")
		a.mexer(func(_ *jogo.Mundo, p *jogo.Jogador) {
			p.D.Mochila = map[string]int{"pao": 27, "erva_sol": 55}
			p.D.Cofre = map[string]int{"minerio_ferro": 1943, "erva_sol": 10}
		})
		pl := passosQA(map[string]any{"acao": "depositar", "item": "erva_sol", "quantidade": 55}, map[string]any{"acao": "esperar", "segundos": 1})
		contemQA(t, "conferir", a.usar("conferir_plano", pl), `"tipo":"interrompe"`, "47 de 55")
		a.usar("executar_plano", pl)
		s := a.terminar()
		contemQA(t, "aguardar", s, "Passo 1 falhou", "47 de 55", "8")
		a.mexer(func(_ *jogo.Mundo, p *jogo.Jogador) {
			if p.D.Mochila["erva_sol"] != 8 || p.D.Cofre["erva_sol"] != 57 {
				t.Error("mochila", p.D.Mochila, "cofre", p.D.Cofre)
			}
		})
	})
}

func TestMcpGuardaEmCampoAberto(t *testing.T) {
	st := novoServidorTeste(t)
	a := novoAgenteQA(t, st, "GuardaQA")
	pl := func(regioes ...string) map[string]any {
		return map[string]any{
			"passos": []any{map[string]any{"acao": "cacar", "alvo": "aranha", "quantidade": 5}},
			"guarda": map[string]any{"regioes": regioes},
		}
	}
	contemQA(t, "prado", a.usar("conferir_plano", pl("prado")), "nenhum ponto de Aranha-tecelã", "campo_aberto")
	for _, r := range []string{"campo aberto", "campo_aberto", "Campo Aberto"} {
		contemQA(t, r, a.usar("conferir_plano", pl(r)), `"pode_comecar":true`)
	}
	contemQA(t, "vazia", a.usar("conferir_plano", pl([]string{}...)), "1 a 6 lugares")
	contemQA(t, "guia", a.usar("guia", map[string]any{"tema": "lugares"}), "campo_aberto")
}

func TestMcpPrevisaoDizOQueSabe(t *testing.T) {
	st := novoServidorTeste(t)
	a := novoAgenteQA(t, st, "PrevisaoQA")
	a.mexer(func(_ *jogo.Mundo, p *jogo.Jogador) { p.D.Equipado[jogo.SlotPicareta] = "picareta_ferro" })
	s := a.usar("executar_plano", passosQA(map[string]any{"acao": "coletar", "alvo": "ferro", "quantidade": 600}))
	contemQA(t, "executar", s, `"iniciado":true`, "Falta neste passo: cerca de 28 min pela tabela, sem a viagem", `"piso":false`)
	if strings.Contains(s, "elo menos") {
		t.Error("prometeu um mínimo:", s)
	}
	a.usar("parar", nil)

	a.mexer(func(_ *jogo.Mundo, p *jogo.Jogador) {
		p.D.XP[jogo.PericiaOficio] = jogo.XpDoNivel(10)
		p.D.Cofre = map[string]int{"minerio_ferro": 60, "madeira_pinho": 30}
	})
	s = a.usar("executar_plano", passosQA(map[string]any{"acao": "fabricar", "item": "barra_ferro", "quantidade": 30}))
	contemQA(t, "fabricar", s, "Falta neste passo: pelo menos 90 s pela tabela")
	a.usar("parar", nil)
}

// Comprar segue a regra de retirar: ou vem tudo, ou o plano para e diz quanto faltou.
func TestMcpCompraParcialNaoConclui(t *testing.T) {
	st := novoServidorTeste(t)
	casos := []struct {
		nome       string
		ervas      int // ocupam a mochila de 140
		ouro       int64
		quantidade any // nil é a compra sem quantidade, que vale 1
		conferir   []string
		aguardar   []string
		comprou    int
		seguiu     bool
	}{
		{"EspacoQA", 135, 1000, 10, []string{`"tipo":"interrompe"`, "5 de 10× Pão da vila por 35 de ouro"},
			[]string{"Passo 1 falhou", "comprou 5 de 10× Pão da vila por 35 de ouro", "Faltam 5"}, 5, false},
		{"CheiaQA", 140, 1000, 10, []string{`"tipo":"interrompe"`, "0 de 10× Pão da vila"},
			[]string{"Passo 1 falhou", "a mochila está cheia", "Comprou 0 de 10×", "Faltam 10"}, 0, false},
		{"OuroQA", 10, 69, 10, []string{`"tipo":"condicional"`, "custa 70 de ouro"},
			[]string{"Passo 1 falhou", "custa 70 de ouro e você tem 69", "Comprou 0 de 10×", "Faltam 10"}, 0, false},
		{"TotalQA", 130, 70, 10, []string{`"avisos":[]`}, []string{"Plano concluído"}, 10, true},
		{"ImplicitaQA", 139, 7, nil, []string{`"avisos":[]`}, []string{"Plano concluído"}, 1, true},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			a := novoAgenteQA(t, st, c.nome)
			a.mexer(func(_ *jogo.Mundo, p *jogo.Jogador) {
				p.D.Mochila = map[string]int{"erva_sol": c.ervas}
				p.D.Cofre = map[string]int{}
				p.D.Ouro = c.ouro
			})
			compra := map[string]any{"acao": "comprar", "item": "pao"}
			if c.quantidade != nil {
				compra["quantidade"] = c.quantidade
			}
			pl := passosQA(compra, map[string]any{"acao": "largar", "item": "erva_sol", "quantidade": 1})
			contemQA(t, "conferir", a.usar("conferir_plano", pl), c.conferir...)
			a.usar("executar_plano", pl)
			s := a.terminar()
			contemQA(t, "aguardar", s, c.aguardar...)
			if !c.seguiu && strings.Contains(s, "Plano concluído") {
				t.Error("concluiu:", s)
			}
			ervas := c.ervas
			if c.seguiu {
				ervas--
			}
			a.mexer(func(_ *jogo.Mundo, p *jogo.Jogador) {
				if p.D.Mochila["pao"] != c.comprou || p.D.Mochila["erva_sol"] != ervas || p.D.Ouro != c.ouro-int64(7*c.comprou) {
					t.Error("mochila", p.D.Mochila, "ouro", p.D.Ouro)
				}
			})
		})
	}
}
