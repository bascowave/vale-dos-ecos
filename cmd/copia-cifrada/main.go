// Cifra uma cópia do banco para guardar fora do servidor, e abre de volta para conferir ou restaurar. Rode na sua máquina, nunca no servidor:
//   go run ./cmd/copia-cifrada chave                          sorteia uma chave
//   go run ./cmd/copia-cifrada fechar copia.db pasta          gera pasta/vale-<data>.cofre
//   go run ./cmd/copia-cifrada abrir vale-<data>.cofre novo.db
// As chaves vêm de BACKUP_ENCRYPTION_KEYS="v1:<chave>" e BACKUP_ENCRYPTION_ACTIVE="v1". Sem elas, a cópia não abre mais.
package main

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	_ "modernc.org/sqlite"
)

var reNomeCofre = regexp.MustCompile(`^vale-(\d{4}-\d\d-\d\dT\d\d-\d\d-\d\dZ)\.cofre$`)

// lugar inclui a data no AAD: uma cópia velha não passa por nova só trocando o nome.
func lugar(data string) []byte {
	return []byte("backup:vale-dos-ecos:" + data)
}

func conferir(arq string) (int, error) {
	abs, err := filepath.Abs(arq)
	if err != nil {
		return 0, err
	}
	u := url.URL{
		Scheme:   "file",
		Path:     abs,
		RawQuery: "mode=ro&_pragma=query_only(1)",
	}
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return 0, err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	var status string
	if err := db.QueryRow(`PRAGMA integrity_check`).Scan(&status); err != nil {
		return 0, err
	}
	if status != "ok" {
		return 0, errors.New("O banco está danificado.")
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM contas`).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

func gravarExclusivo(caminho string, dados []byte) error {
	f, err := os.OpenFile(caminho, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(dados); err != nil {
		_ = f.Close()
		_ = os.Remove(caminho)
		return err
	}
	return f.Close()
}

func fechar(arq, pasta string, getenv func(string) string, agora time.Time) (string, error) {
	if _, err := conferir(arq); err != nil {
		return "", err
	}
	data := agora.UTC().Format("2006-01-02T15-04-05Z")
	saida := filepath.Join(pasta, "vale-"+data+".cofre")
	cofre, err := jogo.CofreDoAmbiente("BACKUP_ENCRYPTION", getenv)
	if err != nil {
		return "", err
	}
	claro, err := os.ReadFile(arq)
	if err != nil {
		return "", err
	}
	token, err := cofre.Cifrar(claro, lugar(data))
	if err != nil {
		return "", err
	}
	prova, err := cofre.Decifrar(token, lugar(data))
	if err != nil || !bytes.Equal(prova, claro) {
		return "", errors.New("A cópia não abriu igual.")
	}
	if err := gravarExclusivo(saida, []byte(token)); err != nil {
		return "", err
	}
	return saida, nil
}

func abrir(arq, destino string, getenv func(string) string) (int, error) {
	m := reNomeCofre.FindStringSubmatch(filepath.Base(arq))
	if m == nil {
		return 0, errors.New("O nome precisa ser o original: vale-<data>.cofre.")
	}
	data := m[1]
	cofre, err := jogo.CofreDoAmbiente("BACKUP_ENCRYPTION", getenv)
	if err != nil {
		return 0, err
	}
	token, err := os.ReadFile(arq)
	if err != nil {
		return 0, err
	}
	claro, err := cofre.Decifrar(strings.TrimSpace(string(token)), lugar(data))
	if err != nil {
		return 0, err
	}
	if err := gravarExclusivo(destino, claro); err != nil {
		return 0, err
	}
	n, err := conferir(destino)
	if err != nil {
		_ = os.Remove(destino)
		return 0, err
	}
	return n, nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Uso: chave | fechar <banco> <pasta> | abrir <cópia> <destino>")
		os.Exit(1)
	}
	op := os.Args[1]
	switch op {
	case "chave":
		fmt.Println(jogo.GerarChaveB64())
	case "fechar":
		if len(os.Args) < 4 {
			fmt.Fprintln(os.Stderr, "Uso: chave | fechar <banco> <pasta> | abrir <cópia> <destino>")
			os.Exit(1)
		}
		saida, err := fechar(os.Args[2], os.Args[3], os.Getenv, time.Now())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(saida)
	case "abrir":
		if len(os.Args) < 4 {
			fmt.Fprintln(os.Stderr, "Uso: chave | fechar <banco> <pasta> | abrir <cópia> <destino>")
			os.Exit(1)
		}
		n, err := abrir(os.Args[2], os.Args[3], os.Getenv)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("Aberto e íntegro: %d conta(s).\n", n)
	default:
		fmt.Fprintln(os.Stderr, "Uso: chave | fechar <banco> <pasta> | abrir <cópia> <destino>")
		os.Exit(1)
	}
}
