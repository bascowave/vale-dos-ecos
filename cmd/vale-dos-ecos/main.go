// Vale dos Ecos — ponto de entrada do servidor.
// Uso: go run ./cmd/vale-dos-ecos   (ou o binário vale-dos-ecos)
//
// Ambiente: PORT (3737), HOST (127.0.0.1), BANCO (dados/vale.db, ":memory:" em memória),
// MORADORES (10), LIMITE_CONTAS (20), PROXY=1 (confia em X-Forwarded-For),
// CODIGO_FONTE (endereço para /codigo, exigido pela AGPL).
package main

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
	"github.com/bascowave/vale-dos-ecos/internal/transporte"
)

func envInt(nome string, padrao int) int {
	if v := os.Getenv(nome); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return padrao
}

func main() {
	porta := envInt("PORT", 3737)
	host := os.Getenv("HOST")
	if host == "" {
		host = "127.0.0.1"
	}
	arquivo := os.Getenv("BANCO")
	if arquivo == "" {
		arquivo = filepath.Join("dados", "vale.db")
	}
	moradores := envInt("MORADORES", 10)
	limiteContas := envInt("LIMITE_CONTAS", 20)
	codigoFonte := os.Getenv("CODIGO_FONTE")
	if codigoFonte == "" {
		codigoFonte = "https://github.com/bascowave/vale-dos-ecos"
	}
	u, err := url.Parse(codigoFonte)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		fmt.Fprintln(os.Stderr, "CODIGO_FONTE precisa ser um endereço http ou https.")
		os.Exit(1)
	}

	if arquivo != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(arquivo), 0o755); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	banco, err := jogo.Abrir(arquivo)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{Agora: time.Now().UnixMilli()})
	povo := jogo.NewMoradores(mundo, banco, moradores)

	cfg := transporte.Config{
		Host:         host,
		Porta:        porta,
		CodigoFonte:  codigoFonte,
		Proxy:        os.Getenv("PROXY") == "1",
		LimiteContas: limiteContas,
	}
	srv := transporte.NewServidor(mundo, banco, povo, cfg)
	if err := srv.RodarSinais(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
