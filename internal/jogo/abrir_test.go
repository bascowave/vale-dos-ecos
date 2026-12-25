package jogo

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"
)

// Ao reiniciar, o servidor anterior pode ainda estar fechando o arquivo: abrir espera, em vez de falhar.
func TestAbrirEsperaOutraConexaoSoltar(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "vale.db")
	b, err := Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	b.Fechar()
	outra, err := sql.Open("sqlite", arq)
	if err != nil {
		t.Fatal(err)
	}
	outra.SetMaxOpenConns(1)
	for _, s := range []string{`PRAGMA locking_mode = EXCLUSIVE`, `INSERT INTO mundo VALUES ('x', '1')`} {
		if _, err := outra.Exec(s); err != nil {
			t.Fatal(err)
		}
	}
	solta := time.AfterFunc(400*time.Millisecond, func() { outra.Close() })
	defer solta.Stop()
	c, err := Abrir(arq)
	if err != nil {
		t.Fatalf("deveria esperar a outra conexão: %v", err)
	}
	c.Fechar()
}
