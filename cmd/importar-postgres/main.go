// Leva um banco SQLite para um PostgreSQL vazio. Rode com o jogo parado: o que for jogado depois da cópia não vai junto.
//
//	DATABASE_URL="postgres://..." go run ./cmd/importar-postgres dados/vale.db
//
// O endereço vem só do ambiente, porque tem a senha e um argumento apareceria na lista de processos.
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func main() {
	dsn := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if len(os.Args) != 2 || dsn == "" {
		fmt.Fprintln(os.Stderr, `Uso: DATABASE_URL="postgres://usuario:senha@host:5432/banco" importar-postgres <arquivo.db>`)
		os.Exit(2)
	}
	fmt.Printf("De %s para %s\n", os.Args[1], jogo.MascararDSN(dsn))
	tabelas, err := jogo.ImportarSQLite(os.Args[1], dsn)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, t := range tabelas {
		fmt.Printf("  %-20s %d\n", t.Nome, t.Linhas)
	}
	fmt.Println("Pronto: todas as linhas foram copiadas e conferidas. Guarde o arquivo SQLite até validar o jogo no PostgreSQL.")
}
