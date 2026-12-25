package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func TestAuditoriaSaldosLimpoEAchados(t *testing.T) {
	dir := t.TempDir()
	limpo := filepath.Join(dir, "limpo.db")
	b, err := jogo.Abrir(limpo)
	if err != nil {
		t.Fatal(err)
	}
	c1, _, _ := b.CriarConta("Ana", "frase-forte-1")
	_ = b.Salvar(c1, map[string]any{
		"id": c1, "nome": "Ana", "criado": 1000, "ouro": 20,
		"mochila": map[string]int{"madeira_pinho": 2}, "cofre": map[string]int{},
	})
	_ = b.Fechar()

	r, err := Auditar(limpo)
	if err != nil {
		t.Fatalf("Auditar limpo: %v", err)
	}
	if r.Contas != 1 || len(r.Achados) != 0 {
		t.Fatalf("esperava 0 achados no banco limpo: %+v", r)
	}

	sujo := filepath.Join(dir, "sujo.db")
	b2, err := jogo.Abrir(sujo)
	if err != nil {
		t.Fatal(err)
	}
	u1, _, _ := b2.CriarConta("Um", "frase-forte-1")
	u2, _, _ := b2.CriarConta("Dois", "frase-forte-2")
	u3, _, _ := b2.CriarConta("Tres", "frase-forte-3")
	_ = b2.Salvar(u1, map[string]any{
		"id": u1, "nome": "Um", "criado": 1000, "ouro": -10,
		"mochila": map[string]any{"fantasma": 1, "madeira_pinho": 0}, "cofre": map[string]any{},
		"chao": []map[string]any{{"item": "madeira_pinho", "n": -2}},
	})
	_ = b2.Salvar(u2, map[string]any{
		"id": u2, "nome": "Dois", "criado": 1000, "ouro": 100,
		"mochila": map[string]any{}, "cofre": map[string]any{},
	})
	_ = b2.Salvar(u3, map[string]any{
		"id": u3, "nome": "Tres", "criado": 1000, "ouro": 50_000,
		"mochila": map[string]any{}, "cofre": map[string]any{},
		"historia": map[string]any{"desde": 2000, "ouro": 0},
	})
	now := time.Now().UnixMilli()
	_ = b2.RegistrarNegocio("madeira_pinho", 1, 5000, u3, now)
	_, _ = b2.CriarOferta(jogo.LadoVenda, u2, "madeira_pinho", 1, 5000, now, now+86_400_000)
	_ = b2.Fechar()

	infoAntes, err := os.Stat(sujo)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := Auditar(sujo)
	if err != nil {
		t.Fatalf("Auditar sujo: %v", err)
	}
	infoDepois, err := os.Stat(sujo)
	if err != nil {
		t.Fatal(err)
	}
	if !infoAntes.ModTime().Equal(infoDepois.ModTime()) {
		t.Fatal("auditoria modificou o arquivo")
	}
	niveis := map[string]int{}
	for _, a := range r2.Achados {
		niveis[a.Nivel]++
	}
	if niveis["invalido"] < 3 || niveis["alto"] < 1 || niveis["conferir"] < 2 {
		t.Fatalf("achados incompletos (%+v): %+v", niveis, r2.Achados)
	}
}
