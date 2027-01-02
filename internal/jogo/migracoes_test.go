package jogo

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

var indicesEsperadosMigracao = []string{
	"idx_ofertas_vence",
	"idx_negocios_em",
	"idx_oauth_tokens_expira",
	"idx_contas_apagar_em",
}

func conferirIndicesSQLite(t *testing.T, b *Banco, indices []string) {
	t.Helper()
	for _, idx := range indices {
		var nome string
		if err := b.DB.QueryRow(`SELECT name FROM sqlite_master WHERE type='index' AND name=?`, idx).Scan(&nome); err != nil || nome != idx {
			t.Fatalf("índice SQLite %s ausente: err=%v", idx, err)
		}
	}
}

func conferirIndicesPostgres(t *testing.T, b *Banco, indices []string) {
	t.Helper()
	for _, idx := range indices {
		var nome string
		if err := b.DB.QueryRow(
			`SELECT indexname FROM pg_indexes WHERE schemaname = current_schema() AND indexname = $1`,
			idx,
		).Scan(&nome); err != nil || nome != idx {
			t.Fatalf("índice PG %s ausente: err=%v", idx, err)
		}
	}
}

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
	conferirIndicesSQLite(t, b, indicesEsperadosMigracao)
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

func TestMigracoesLegadoEUmaVezSoSQLite(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "legado.db")
	b, err := Abrir(arq)
	if err != nil {
		t.Fatalf("Abrir SQLite: %v", err)
	}
	// Simula banco anterior ao versionamento e sem os novos índices.
	for _, stmt := range []string{
		`DROP TABLE schema_migrations`,
		`DROP INDEX IF EXISTS idx_ofertas_vence`,
		`DROP INDEX IF EXISTS idx_negocios_em`,
		`DROP INDEX IF EXISTS idx_oauth_tokens_expira`,
		`DROP INDEX IF EXISTS idx_contas_apagar_em`,
	} {
		if _, err := b.DB.Exec(stmt); err != nil {
			_ = b.Fechar()
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	if err := b.Fechar(); err != nil {
		t.Fatalf("Fechar legado: %v", err)
	}

	b2, err := Abrir(arq)
	if err != nil {
		t.Fatalf("reabrir legado: %v", err)
	}
	defer b2.Fechar()
	migs, err := b2.MigracoesAplicadas()
	if err != nil {
		t.Fatalf("MigracoesAplicadas legado: %v", err)
	}
	if len(migs) != len(migracoesBanco) {
		t.Fatalf("esperava %d migrações após upgrade legado, obteve %d", len(migracoesBanco), len(migs))
	}
	conferirIndicesSQLite(t, b2, indicesEsperadosMigracao)

	// Testa migração sempre=false com rollback em erro e execução única em sucesso.
	const versaoTeste = 9001
	calls := 0
	listaErro := []migracaoBanco{
		{
			versao: versaoTeste,
			nome:   "teste_rollback",
			sempre: false,
			aplicar: func(b *Banco, _ context.Context) error {
				calls++
				if _, err := b.exec(`CREATE TABLE IF NOT EXISTS _mig_teste (id INTEGER PRIMARY KEY)`); err != nil {
					return err
				}
				return errors.New("falha simulada")
			},
		},
	}
	if err := b2.aplicarListaMigracoes(context.Background(), listaErro); err == nil {
		t.Fatal("esperava erro na migração com falha")
	}
	if calls != 1 {
		t.Fatalf("esperava 1 tentativa, obteve %d", calls)
	}
	var existeTabela int
	_ = b2.DB.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='_mig_teste'`).Scan(&existeTabela)
	if existeTabela != 0 {
		t.Fatal("rollback não desfez tabela criada pela migração que falhou")
	}
	var existeVersao int
	_ = b2.DB.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE versao = ?`, versaoTeste).Scan(&existeVersao)
	if existeVersao != 0 {
		t.Fatal("migração que falhou foi gravada em schema_migrations")
	}

	calls = 0
	listaOk := []migracaoBanco{
		{
			versao: versaoTeste,
			nome:   "teste_uma_vez",
			sempre: false,
			aplicar: func(b *Banco, _ context.Context) error {
				calls++
				_, err := b.exec(`CREATE TABLE IF NOT EXISTS _mig_teste_ok (id INTEGER PRIMARY KEY)`)
				return err
			},
		},
	}
	if err := b2.aplicarListaMigracoes(context.Background(), listaOk); err != nil {
		t.Fatalf("migração ok falhou: %v", err)
	}
	if err := b2.aplicarListaMigracoes(context.Background(), listaOk); err != nil {
		t.Fatalf("segunda chamada da migração ok falhou: %v", err)
	}
	if calls != 1 {
		t.Fatalf("migração sempre=false deveria rodar 1 vez, rodou %d", calls)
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
	conferirIndicesPostgres(t, b, indicesEsperadosMigracao)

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
