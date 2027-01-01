package jogo

import (
	"path/filepath"
	"testing"
)

func TestMigracoesHistoricoSQLite(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "migracoes.db")
	b, err := Abrir(arq)
	if err != nil {
		t.Fatalf("Abrir SQLite: %v", err)
	}
	primeira, err := b.MigracoesAplicadas()
	if err != nil {
		_ = b.Fechar()
		t.Fatalf("MigracoesAplicadas: %v", err)
	}
	if len(primeira) != len(migracoesBanco) {
		_ = b.Fechar()
		t.Fatalf("esperava %d migrações, obteve %d: %+v", len(migracoesBanco), len(primeira), primeira)
	}
	for i, esp := range migracoesBanco {
		got := primeira[i]
		if got.Versao != esp.versao || got.Nome != esp.nome || got.AplicadaEm <= 0 {
			_ = b.Fechar()
			t.Fatalf("migração[%d] = %+v, esperado versao=%d nome=%q aplicada_em>0", i, got, esp.versao, esp.nome)
		}
	}
	if err := b.Fechar(); err != nil {
		t.Fatalf("Fechar: %v", err)
	}

	b2, err := Abrir(arq)
	if err != nil {
		t.Fatalf("reabrir SQLite: %v", err)
	}
	defer b2.Fechar()
	segunda, err := b2.MigracoesAplicadas()
	if err != nil {
		t.Fatalf("MigracoesAplicadas após reabrir: %v", err)
	}
	if len(segunda) != len(primeira) {
		t.Fatalf("quantidade mudou após reabrir: %d -> %d", len(primeira), len(segunda))
	}
	for i := range primeira {
		if segunda[i] != primeira[i] {
			t.Fatalf("histórico mudou após reabrir na posição %d: %+v -> %+v", i, primeira[i], segunda[i])
		}
	}
}

func TestMigracoesHistoricoPostgres(t *testing.T) {
	b, dsn := abrirPostgresTeste(t, true)
	primeira, err := b.MigracoesAplicadas()
	if err != nil {
		t.Fatalf("MigracoesAplicadas PG: %v", err)
	}
	if len(primeira) != len(migracoesBanco) {
		t.Fatalf("esperava %d migrações no PG, obteve %d: %+v", len(migracoesBanco), len(primeira), primeira)
	}
	for i, esp := range migracoesBanco {
		got := primeira[i]
		if got.Versao != esp.versao || got.Nome != esp.nome || got.AplicadaEm <= 0 {
			t.Fatalf("migração PG[%d] = %+v, esperado versao=%d nome=%q aplicada_em>0", i, got, esp.versao, esp.nome)
		}
	}

	b2, err := Abrir(dsn)
	if err != nil {
		t.Fatalf("reabrir PG: %v", err)
	}
	defer b2.Fechar()
	segunda, err := b2.MigracoesAplicadas()
	if err != nil {
		t.Fatalf("MigracoesAplicadas PG após reabrir: %v", err)
	}
	if len(segunda) != len(primeira) {
		t.Fatalf("quantidade mudou no PG após reabrir: %d -> %d", len(primeira), len(segunda))
	}
	for i := range primeira {
		if segunda[i] != primeira[i] {
			t.Fatalf("histórico PG mudou após reabrir na posição %d: %+v -> %+v", i, primeira[i], segunda[i])
		}
	}
}
