package transporte

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

// O contrato #120 do relato, jogado pelo MCP: conferir, entregar 110, repetir e completar com 340.
func TestMcpEntregaParcialDeContrato(t *testing.T) {
	st := novoServidorTeste(t)
	a := novoAgenteQA(t, st, "ParcialQA")
	var ouro int64
	a.mexer(func(m *jogo.Mundo, p *jogo.Jogador) {
		p.D.Contratos = []jogo.Contrato{{ID: 120, Quadro: "vila", Tamanho: 2, Tipo: jogo.TipoEntregar, Alvo: "madeira_carvalho", Quantidade: 450, Ouro: 900, XP: 700, Pericia: jogo.PericiaCorte, Aceito: true}}
		p.D.Mochila = map[string]int{"madeira_carvalho": 70, "pao": 5}
		p.D.Cofre = map[string]int{"madeira_carvalho": 40}
		ouro = p.D.Ouro
	})
	pl := passosQA(map[string]any{"acao": "entregar_parcial", "contrato": 120})

	// O JSON que a interface web recebe pelo WebSocket.
	naTela := func() (r contratoRespJSON) {
		a.mexer(func(_ *jogo.Mundo, p *jogo.Jogador) {
			for _, x := range st.srv.rede.contratosDe(p) {
				if x.ID == 120 {
					r = x
				}
			}
		})
		return r
	}
	if r := naTela(); r.Entregue != 0 || r.Disponivel != 110 || r.Feito != 110 || r.Pronto {
		t.Error("antes:", r)
	}
	contemQA(t, "ver", a.usar("contratos", map[string]any{"operacao": "ver"}), "entregue 0 de 450", "disponível 110")
	contemQA(t, "conferir", a.usar("conferir_plano", pl), `"pode_comecar":true`)
	contemQA(t, "número errado", a.usar("conferir_plano", passosQA(map[string]any{"acao": "entregar_parcial", "contrato": 999})), "#999", `"pode_comecar":false`)
	contemQA(t, "sem número", a.usar("conferir_plano", passosQA(map[string]any{"acao": "entregar_parcial"})), "contrato")

	a.usar("executar_plano", pl)
	contemQA(t, "parcial", a.terminar(), "Entrega parcial: 110×", "em aberto, com 110 de 450")
	if r := naTela(); r.Entregue != 110 || r.Disponivel != 0 || r.Feito != 110 || r.Pronto {
		t.Error("parcial:", r)
	}
	a.usar("executar_plano", pl)
	contemQA(t, "repetição", a.terminar(), "segue com 110 de 450")
	a.mexer(func(_ *jogo.Mundo, p *jogo.Jogador) {
		if p.D.Ouro != ouro {
			t.Error("pagou antes de completar")
		}
		p.D.Cofre["madeira_carvalho"] = 340
	})
	if r := naTela(); !r.Pronto || r.Disponivel != 340 {
		t.Error("pronto:", r)
	}
	a.usar("executar_plano", pl)
	contemQA(t, "pagamento", a.terminar(), "Contrato cumprido: +900 de ouro", "Plano concluído.")
	a.mexer(func(_ *jogo.Mundo, p *jogo.Jogador) {
		if p.D.Ouro != ouro+900 || p.D.Cofre["madeira_carvalho"] != 0 {
			t.Error("ouro", p.D.Ouro, "cofre", p.D.Cofre)
		}
	})
	contemQA(t, "de novo", a.usar("executar_plano", pl), "#120")
}

func TestPassoDoClienteComContrato(t *testing.T) {
	for corpo, quer := range map[string]bool{
		`{"acao":"entregar_parcial","contrato":120}`: true,
		`{"acao":"entregar_parcial","contrato":0}`:   false,
		`{"acao":"entregar_parcial","contrato":-3}`:  false,
	} {
		var p jogo.Passo
		if err := json.Unmarshal([]byte(corpo), &p); err != nil || validarPassoJSON(p) != quer {
			t.Error(corpo, err, validarPassoJSON(p))
		}
	}
}

// Relato #2, pelo MCP: a entrega que completa não deixa as parciais anteriores como pendentes no fim nem no diário.
func TestMcpParciaisCompletasNaoFicamPendentes(t *testing.T) {
	st := novoServidorTeste(t)
	a := novoAgenteQA(t, st, "FimQA")
	var ouro int64
	a.mexer(func(_ *jogo.Mundo, p *jogo.Jogador) {
		p.D.Contratos = []jogo.Contrato{{ID: 114, Quadro: "vila", Tamanho: 2, Tipo: jogo.TipoEntregar, Alvo: "minerio_ferro", Quantidade: 450, Ouro: 900, XP: 700, Pericia: jogo.PericiaMineracao, Aceito: true}}
		p.D.Mochila = map[string]int{"minerio_ferro": 47, "pao": 5}
		p.D.Cofre = map[string]int{}
		ouro = p.D.Ouro
	})
	parcial := map[string]any{"acao": "entregar_parcial", "contrato": 114}
	a.usar("executar_plano", passosQA(parcial, map[string]any{"acao": "esperar", "segundos": 3}, parcial))
	chegou := false
	for fim := time.Now().Add(30 * time.Second); !chegou && time.Now().Before(fim); time.Sleep(20 * time.Millisecond) {
		a.mexer(func(_ *jogo.Mundo, p *jogo.Jogador) {
			if p.D.Plano != nil && p.D.Plano.Indice == 1 {
				p.D.Mochila["minerio_ferro"], chegou = 403, true
			}
		})
	}
	if !chegou {
		t.Fatal("a primeira entrega não aconteceu")
	}
	s := a.terminar()
	contemQA(t, "aguardar", s, "com 47 de 450", "Contrato cumprido: +900 de ouro", "Plano concluído.")
	diario := ""
	a.mexer(func(_ *jogo.Mundo, p *jogo.Jogador) {
		for _, e := range p.Eventos {
			diario += e.Texto + "\n"
		}
	})
	contemQA(t, "diário", diario, "com 47 de 450", "Contrato cumprido: +900 de ouro", "Plano concluído.")
	if strings.Contains(s+diario, "Ficou pendente") {
		t.Error("pendência falsa:", s, diario)
	}
	a.mexer(func(_ *jogo.Mundo, p *jogo.Jogador) {
		if p.D.Ouro != ouro+900 {
			t.Error("ouro", p.D.Ouro)
		}
	})
}
