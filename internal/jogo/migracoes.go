// migracoes.go — histórico versionado de migrações do schema (SQLite e PostgreSQL 17).
//
// Cada migração estrutural é registrada na tabela schema_migrations com versão,
// nome e instante de aplicação (ms). As migrações legadas (1..8) mantêm sempre=true
// para continuar idempotentes inclusive quando bancos antigos ou testes removem
// uma coluna e reabrem o banco. Novas migrações devem usar sempre=false.
package jogo

import (
	"context"
	"fmt"
)

// MigracaoAplicada representa um registro gravado em schema_migrations.
type MigracaoAplicada struct {
	Versao     int    `json:"versao"`
	Nome       string `json:"nome"`
	AplicadaEm int64  `json:"aplicada_em"`
}

type migracaoBanco struct {
	versao  int
	nome    string
	sempre  bool
	aplicar func(b *Banco, ctx context.Context) error
}

var migracoesBanco = []migracaoBanco{
	{
		versao: 1,
		nome:   "esquema_base",
		sempre: true,
	},
	{
		versao: 2,
		nome:   "ofertas_lado_e_vence",
		sempre: true,
		aplicar: func(b *Banco, ctx context.Context) error {
			// Bancos antigos só tinham anúncios de venda, sem prazo: ganham o prazo
			// cheio a partir de agora. A coluna "vendedor" guarda o dono, dos dois lados.
			temLado, err := b.temColuna(ctx, "ofertas", "lado")
			if err != nil {
				return err
			}
			if !temLado {
				tipoInt := "INTEGER"
				if b.pg {
					tipoInt = "BIGINT"
				}
				err := b.Transacao(func() error {
					if _, err := b.exec(`ALTER TABLE ofertas ADD COLUMN lado TEXT NOT NULL DEFAULT 'venda'`); err != nil {
						return err
					}
					if _, err := b.exec(`ALTER TABLE ofertas ADD COLUMN vence ` + tipoInt + ` NOT NULL DEFAULT 0`); err != nil {
						return err
					}
					_, err := b.exec(`UPDATE ofertas SET vence = ?`, agora()+prazoAnuncio)
					return err
				})
				if err != nil {
					return err
				}
			}
			for _, stmt := range indicesOfertas {
				if _, err := b.DB.ExecContext(ctx, stmt); err != nil {
					return err
				}
			}
			return nil
		},
	},
	{
		versao: 3,
		nome:   "contas_argon",
		sempre: true,
		aplicar: func(b *Banco, ctx context.Context) error {
			temArgon, err := b.temColuna(ctx, "contas", "argon")
			if err != nil {
				return err
			}
			if !temArgon {
				if _, err := b.exec(`ALTER TABLE contas ADD COLUMN argon TEXT`); err != nil {
					return err
				}
			}
			return nil
		},
	},
	{
		versao:  4,
		nome:    "contas_exclusao",
		sempre:  true,
		aplicar: func(b *Banco, ctx context.Context) error { return b.garantirExclusao(ctx) },
	},
	{
		versao:  5,
		nome:    "mfa_totp_e_codigos",
		sempre:  true,
		aplicar: func(b *Banco, ctx context.Context) error { return b.garantirMFA(ctx) },
	},
	{
		versao:  6,
		nome:    "identidades_sociais_e_email",
		sempre:  true,
		aplicar: func(b *Banco, ctx context.Context) error { return b.garantirAcessoSocialEEmail(ctx) },
	},
	{
		versao:  7,
		nome:    "dispositivos_e_seguranca",
		sempre:  true,
		aplicar: func(b *Banco, ctx context.Context) error { return b.garantirDispositivosESeguranca(ctx) },
	},
	{
		versao: 8,
		nome:   "personagens_plano_ativo_e_ranking_resumo",
		sempre: true,
		aplicar: func(b *Banco, ctx context.Context) error {
			if err := b.garantirPlanoAtivo(ctx); err != nil {
				return err
			}
			return b.popularRankingResumo(ctx)
		},
	},
}

func (b *Banco) garantirTabelaMigracoes(ctx context.Context) error {
	tipoInt := "INTEGER"
	if b.pg {
		tipoInt = "BIGINT"
	}
	ddl := `CREATE TABLE IF NOT EXISTS schema_migrations (
		versao INTEGER PRIMARY KEY,
		nome TEXT NOT NULL,
		aplicada_em ` + tipoInt + ` NOT NULL
	)`
	if _, err := b.DB.ExecContext(ctx, ddl); err != nil {
		return fmt.Errorf("banco: criar schema_migrations: %w", err)
	}
	return nil
}

func (b *Banco) aplicarMigracoes(ctx context.Context) error {
	if err := b.garantirTabelaMigracoes(ctx); err != nil {
		return err
	}
	linhas, err := b.query(`SELECT versao FROM schema_migrations`)
	if err != nil {
		return fmt.Errorf("banco: ler schema_migrations: %w", err)
	}
	aplicadas := map[int]bool{}
	for linhas.Next() {
		var v int
		if err := linhas.Scan(&v); err != nil {
			_ = linhas.Close()
			return fmt.Errorf("banco: ler linha de schema_migrations: %w", err)
		}
		aplicadas[v] = true
	}
	if err := linhas.Err(); err != nil {
		_ = linhas.Close()
		return fmt.Errorf("banco: iterar schema_migrations: %w", err)
	}
	if err := linhas.Close(); err != nil {
		return fmt.Errorf("banco: fechar cursor schema_migrations: %w", err)
	}
	for _, m := range migracoesBanco {
		if !m.sempre && aplicadas[m.versao] {
			continue
		}
		if m.aplicar != nil {
			if err := m.aplicar(b, ctx); err != nil {
				return fmt.Errorf("banco: migração %04d_%s: %w", m.versao, m.nome, err)
			}
		}
		if !aplicadas[m.versao] {
			if _, err := b.exec(
				`INSERT INTO schema_migrations (versao, nome, aplicada_em) VALUES (?, ?, ?) ON CONFLICT (versao) DO NOTHING`,
				m.versao, m.nome, agora(),
			); err != nil {
				return fmt.Errorf("banco: registrar migração %04d_%s: %w", m.versao, m.nome, err)
			}
			aplicadas[m.versao] = true
		}
	}
	return nil
}

// MigracoesAplicadas devolve o histórico de migrações gravado em schema_migrations, em ordem de versão.
func (b *Banco) MigracoesAplicadas() ([]MigracaoAplicada, error) {
	linhas, err := b.query(`SELECT versao, nome, aplicada_em FROM schema_migrations ORDER BY versao ASC`)
	if err != nil {
		return nil, fmt.Errorf("banco: listar schema_migrations: %w", err)
	}
	defer linhas.Close()
	out := []MigracaoAplicada{}
	for linhas.Next() {
		var m MigracaoAplicada
		if err := linhas.Scan(&m.Versao, &m.Nome, &m.AplicadaEm); err != nil {
			return nil, fmt.Errorf("banco: ler migração aplicada: %w", err)
		}
		out = append(out, m)
	}
	if err := linhas.Err(); err != nil {
		return nil, fmt.Errorf("banco: iterar migrações aplicadas: %w", err)
	}
	return out, nil
}
