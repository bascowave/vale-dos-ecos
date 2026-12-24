package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func criarBancoTeste(t *testing.T, caminho string) {
	t.Helper()
	b, err := jogo.Abrir(caminho)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.CriarConta("Ana", "frase-secreta-1"); err != nil {
		t.Fatal(err)
	}
	if err := b.Fechar(); err != nil {
		t.Fatal(err)
	}
}

func TestCopiaCifradaIdaEVoltaERecusas(t *testing.T) {
	dir := t.TempDir()
	origem := filepath.Join(dir, "vale.db")
	criarBancoTeste(t, origem)

	k1 := jogo.GerarChaveB64()
	env := func(k string) string {
		switch k {
		case "BACKUP_ENCRYPTION_KEYS":
			return "v1:" + k1
		case "BACKUP_ENCRYPTION_ACTIVE":
			return "v1"
		default:
			return ""
		}
	}
	agora := time.Date(2026, 12, 24, 15, 30, 0, 0, time.UTC)
	cofreArq, err := fechar(origem, dir, env, agora)
	if err != nil {
		t.Fatalf("fechar: %v", err)
	}
	if !strings.HasSuffix(cofreArq, "vale-2026-12-24T15-30-00Z.cofre") {
		t.Fatalf("nome inesperado: %s", cofreArq)
	}

	destino := filepath.Join(dir, "restaurado.db")
	n, err := abrir(cofreArq, destino, env)
	if err != nil || n != 1 {
		t.Fatalf("abrir: n=%d err=%v", n, err)
	}

	// Destino já existente deve ser recusado (O_EXCL).
	if _, err := abrir(cofreArq, destino, env); err == nil {
		t.Fatal("deveria recusar sobrescrever destino existente")
	}

	// Renomear arquivo com outra data quebra o AAD.
	renomeado := filepath.Join(dir, "vale-2026-12-25T15-30-00Z.cofre")
	if err := os.Rename(cofreArq, renomeado); err != nil {
		t.Fatal(err)
	}
	if _, err := abrir(renomeado, filepath.Join(dir, "outro.db"), env); err == nil {
		t.Fatal("arquivo renomeado deveria ser recusado")
	}

	// Chave errada deve falhar (usando o arquivo existente após o rename).
	k2 := jogo.GerarChaveB64()
	envErrado := func(k string) string {
		if k == "BACKUP_ENCRYPTION_KEYS" {
			return "v1:" + k2
		}
		if k == "BACKUP_ENCRYPTION_ACTIVE" {
			return "v1"
		}
		return ""
	}
	if err := os.Rename(renomeado, cofreArq); err != nil {
		t.Fatal(err)
	}
	if _, err := abrir(cofreArq, filepath.Join(dir, "x.db"), envErrado); err == nil {
		t.Fatal("chave errada deveria falhar")
	}

	// Banco corrompido falha na verificação de integridade.
	lixo := filepath.Join(dir, "corrompido.db")
	if err := os.WriteFile(lixo, []byte("isto nao e sqlite"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := fechar(lixo, dir, env, agora); err == nil {
		t.Fatal("banco corrompido deveria ser recusado")
	}
}
