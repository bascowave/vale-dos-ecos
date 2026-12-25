package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func TestCalibrarConquistasSomenteLeitura(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "copia.db")
	banco, err := jogo.Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	w := jogo.NewMundo(banco, &jogo.OpcoesMundo{
		Agora: 1_800_000_000_000, Sorte: jogo.CriarSorteio(7), Conquistas: jogo.FaseContar,
	})
	id, _, err := banco.CriarConta("Ana", "senha-de-teste")
	if err != nil {
		t.Fatal(err)
	}
	p := w.Entrar(id)
	w.Conectar(p)
	w.Tick(w.Agora + jogo.TICK)
	p.D.Feitos.Ritmo = map[string][2]float64{
		"coleta:pinheiro": {6000, 10800},
		"coleta:cobre":    {1000, 10800},
		"abate:rato":      {10, 60},
	}
	w.MarcarDBSujo(p)
	w.SalvarTudo()
	if err := banco.Fechar(); err != nil {
		t.Fatal(err)
	}

	antes, err := os.ReadFile(arq)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := calibrar(arq, 2, &buf); err != nil {
		t.Fatalf("calibrar: %v", err)
	}
	out := buf.String()
	for _, pat := range []string{
		`coleta_pinheiro_1 \| 3000 \| 1,5 \| 1,5 .*dentro da faixa`,
		`coleta_cobre_1 \| 3000 \| 9 \| 1,5 .*puxada`,
	} {
		if !regexp.MustCompile(pat).MatchString(out) {
			t.Fatalf("esperava /%s/ em:\n%s", pat, out)
		}
	}
	if strings.Contains(out, "caca_rato_1") || strings.Contains(out, "Ana") {
		t.Fatalf("não deveria conter caca_rato_1 nem Ana:\n%s", out)
	}
	depois, err := os.ReadFile(arq)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(antes, depois) {
		t.Fatal("calibrar alterou o arquivo do banco")
	}
}
