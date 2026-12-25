package jogo

import (
	"strings"
	"testing"
)

func TestObjetivosERotaCompartilhada(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Planejador")

	// Lista inicial traz as missões dos quadros e contratos do dia.
	objs := ListarObjetivos(w.mundo, p)
	if len(objs) == 0 {
		t.Fatal("esperava objetivos iniciais")
	}

	// Dois contratos aceitos de caçar a mesma criatura devem gerar caçada compartilhada.
	// Fecha as missões iniciais para isolar os dois contratos de rato no cálculo.
	for id, q := range p.D.Quadros {
		if h, ok := Historias[id]; ok {
			q.Missao = len(h.Missoes)
			q.Etapa = nil
		}
	}
	c1 := Contrato{
		ID: 901, Quadro: "vila", Tamanho: 1, Tipo: "cacar", Alvo: "rato", Quantidade: 3, Feito: 0,
		Ouro: 20, XP: 15, Pericia: PericiaCombate, Aceito: true,
	}
	c2 := Contrato{
		ID: 902, Quadro: "pinheiral", Tamanho: 1, Tipo: "cacar", Alvo: "rato", Quantidade: 5, Feito: 0,
		Ouro: 35, XP: 25, Pericia: PericiaCombate, Aceito: true,
	}
	p.D.Contratos = []Contrato{c1, c2}

	objs = ListarObjetivos(w.mundo, p)
	rota := MontarRota(w.mundo, p, objs)
	if len(rota.Passos) == 0 {
		t.Fatalf("rota vazia com 2 contratos aceitos: %+v", rota)
	}
	achouCompart := false
	for _, cp := range rota.Compartilhados {
		if cp.Alvo == "rato" && cp.Abates == 5 && cp.SemJuntar == 8 && len(cp.ContaPara) == 2 {
			achouCompart = true
		}
	}
	if !achouCompart {
		t.Fatalf("esperava caçada compartilhada de rato (5 em vez de 8): %+v", rota.Compartilhados)
	}

	// Contrato disponível compatível com rato (volume suficiente para poupar > 0,5 min) aparece em Aceitar e RotaSeAceitar.
	c1.Quantidade = 30
	c2.Quantidade = 50
	p.D.Contratos = []Contrato{c1, c2}
	c3 := Contrato{
		ID: 903, Quadro: "costa", Tamanho: 1, Tipo: "cacar", Alvo: "rato", Quantidade: 40, Feito: 0,
		Ouro: 25, XP: 20, Pericia: PericiaCombate, Aceito: false,
	}
	p.D.Contratos = append(p.D.Contratos, c3)
	pl := Planejar(w.mundo, p)
	if pl.Vagas != CONTRATOS_ACEITOS-2 {
		t.Fatalf("vagas = %d, esperado %d", pl.Vagas, CONTRATOS_ACEITOS-2)
	}
	if len(pl.Aceitar) == 0 {
		t.Fatalf("esperava sugestão em Aceitar: %+v", pl)
	}
	if pl.RotaSeAceitar == nil {
		t.Fatalf("esperava RotaSeAceitar preenchida: %+v", pl)
	}
	txt := ResumirPlanejamento(pl)
	if !strings.Contains(txt, "rato") && !strings.Contains(txt, "Rato") {
		t.Fatalf("resumo não menciona alvo: %s", txt)
	}
}
