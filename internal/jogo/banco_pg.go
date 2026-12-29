// banco_pg.go — backend PostgreSQL 17 para o Banco (mesma API pública do SQLite).
//
// Ativado automaticamente quando o caminho/DSN começa com "postgres://" ou
// "postgresql://" (tipicamente via variável de ambiente DATABASE_URL).
// Mantém compatibilidade total com SQLite para testes unitários (:memory:/.db)
// e bancos legados.

package jogo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
)

// EhPostgres informa se o destino informado é uma URL PostgreSQL.
func EhPostgres(dsn string) bool {
	low := strings.ToLower(strings.TrimSpace(dsn))
	return strings.HasPrefix(low, "postgres://") || strings.HasPrefix(low, "postgresql://")
}

// EhPostgres informa se esta instância do Banco está usando PostgreSQL.
func (b *Banco) EhPostgres() bool {
	return b != nil && b.pg
}

// ehDBPostgres identifica se um *sql.DB usa o driver PostgreSQL (pgx/stdlib).
func ehDBPostgres(db *sql.DB) bool {
	if db == nil {
		return false
	}
	_, ok := db.Driver().(*stdlib.Driver)
	return ok
}

// MascararDSN devolve uma representação segura do DSN PostgreSQL para logs e erros,
// omitindo senha e query string.
func MascararDSN(dsn string) string {
	trim := strings.TrimSpace(dsn)
	if !EhPostgres(trim) {
		return trim
	}
	u, err := url.Parse(trim)
	if err != nil || u.Host == "" {
		return "postgres://<dsn-oculto>"
	}
	scheme := strings.ToLower(u.Scheme)
	user := ""
	if u.User != nil {
		if nome := u.User.Username(); nome != "" {
			user = nome + "@"
		}
	}
	return scheme + "://" + user + u.Host + u.Path
}

// ErrAutorizacaoInvalida indica que a autorização OAuth deixou de existir (ex.: revogada concorrentemente).
var ErrAutorizacaoInvalida = errors.New("banco: autorização OAuth inexistente")

// ehErroUnique detecta violação de unicidade no PostgreSQL (SQLSTATE 23505) ou SQLite.
func ehErroUnique(err error) bool {
	if err == nil {
		return false
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return true
	}
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE constraint failed") || strings.Contains(msg, "SQLSTATE 23505")
}

// ehErroFK detecta violação de chave estrangeira no PostgreSQL (SQLSTATE 23503) ou SQLite.
func ehErroFK(err error) bool {
	if err == nil {
		return false
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return true
	}
	msg := err.Error()
	return strings.Contains(msg, "FOREIGN KEY constraint failed") || strings.Contains(msg, "SQLSTATE 23503")
}

var esquemaPostgres = []string{
	`CREATE TABLE IF NOT EXISTS contas (
		id BIGSERIAL PRIMARY KEY,
		nome TEXT NOT NULL,
		senha TEXT NOT NULL,
		sal TEXT NOT NULL,
		argon TEXT,
		criado BIGINT NOT NULL
	)`,
	`CREATE UNIQUE INDEX IF NOT EXISTS idx_contas_nome_lower ON contas (LOWER(nome))`,
	`CREATE TABLE IF NOT EXISTS sessoes (
		token TEXT PRIMARY KEY,
		conta BIGINT NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
		expira BIGINT NOT NULL,
		mfa_em BIGINT,
		id_publico TEXT NOT NULL DEFAULT '',
		rotulo TEXT NOT NULL DEFAULT '',
		criado BIGINT NOT NULL DEFAULT 0,
		ultimo_uso BIGINT NOT NULL DEFAULT 0
	)`,
	`CREATE INDEX IF NOT EXISTS idx_sessoes_conta ON sessoes (conta)`,
	`CREATE INDEX IF NOT EXISTS idx_sessoes_expira ON sessoes (expira)`,
	`CREATE TABLE IF NOT EXISTS mfa_totp (
		conta BIGINT PRIMARY KEY REFERENCES contas(id) ON DELETE CASCADE,
		segredo TEXT NOT NULL,
		ativo BOOLEAN NOT NULL DEFAULT FALSE,
		ultimo_passo BIGINT NOT NULL DEFAULT -1,
		criado BIGINT NOT NULL,
		ativado_em BIGINT
	)`,
	`CREATE TABLE IF NOT EXISTS mfa_codigos (
		id BIGSERIAL PRIMARY KEY,
		conta BIGINT NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
		codigo TEXT NOT NULL,
		usado_em BIGINT,
		criado BIGINT NOT NULL,
		UNIQUE (conta, codigo)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_mfa_codigos_conta ON mfa_codigos (conta)`,
	`CREATE TABLE IF NOT EXISTS mfa_dispositivos (
		token TEXT PRIMARY KEY,
		conta BIGINT NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
		criado BIGINT NOT NULL,
		expira BIGINT NOT NULL,
		usado_em BIGINT NOT NULL,
		id_publico TEXT NOT NULL DEFAULT '',
		rotulo TEXT NOT NULL DEFAULT ''
	)`,
	`CREATE INDEX IF NOT EXISTS idx_mfa_dispositivos_conta ON mfa_dispositivos (conta)`,
	`CREATE INDEX IF NOT EXISTS idx_mfa_dispositivos_expira ON mfa_dispositivos (expira)`,
	`CREATE TABLE IF NOT EXISTS eventos_seguranca (
		id BIGSERIAL PRIMARY KEY,
		conta BIGINT NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
		tipo TEXT NOT NULL,
		detalhe TEXT NOT NULL DEFAULT '',
		criado BIGINT NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS idx_eventos_seguranca_conta ON eventos_seguranca (conta, criado DESC, id DESC)`,
	`CREATE TABLE IF NOT EXISTS chaves (
		conta BIGINT PRIMARY KEY REFERENCES contas(id) ON DELETE CASCADE,
		chave TEXT NOT NULL UNIQUE,
		criado BIGINT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS oauth_clientes (
		id TEXT PRIMARY KEY,
		nome TEXT NOT NULL,
		redirects TEXT NOT NULL,
		usado BIGINT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS oauth_autorizacoes (
		id BIGSERIAL PRIMARY KEY,
		conta BIGINT NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
		cliente TEXT NOT NULL REFERENCES oauth_clientes(id) ON DELETE CASCADE,
		escopos TEXT NOT NULL,
		recurso TEXT NOT NULL,
		criado BIGINT NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS idx_oauth_autorizacoes_conta ON oauth_autorizacoes (conta)`,
	`CREATE TABLE IF NOT EXISTS oauth_tokens (
		token TEXT PRIMARY KEY,
		tipo TEXT NOT NULL,
		autorizacao BIGINT NOT NULL REFERENCES oauth_autorizacoes(id) ON DELETE CASCADE,
		escopos TEXT NOT NULL,
		expira BIGINT NOT NULL,
		usado INTEGER NOT NULL DEFAULT 0
	)`,
	`CREATE INDEX IF NOT EXISTS oauth_tokens_da_autorizacao ON oauth_tokens (autorizacao)`,
	`CREATE TABLE IF NOT EXISTS personagens (
		id BIGINT PRIMARY KEY REFERENCES contas(id) ON DELETE CASCADE,
		dados TEXT NOT NULL,
		salvo BIGINT NOT NULL,
		plano_ativo BOOLEAN NOT NULL DEFAULT FALSE
	)`,
	`CREATE INDEX IF NOT EXISTS idx_personagens_salvo ON personagens (salvo)`,
	`CREATE TABLE IF NOT EXISTS ranking_resumo (
		conta BIGINT PRIMARY KEY REFERENCES contas(id) ON DELETE CASCADE,
		nome TEXT NOT NULL,
		soma_niveis INTEGER NOT NULL,
		dados_ranking TEXT NOT NULL,
		salvo BIGINT NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS idx_ranking_resumo_soma ON ranking_resumo (soma_niveis DESC, conta ASC)`,
	`CREATE TABLE IF NOT EXISTS ofertas (
		id BIGSERIAL PRIMARY KEY,
		vendedor BIGINT NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
		item TEXT NOT NULL,
		quantidade BIGINT NOT NULL CHECK (quantidade > 0),
		preco BIGINT NOT NULL CHECK (preco > 0),
		criado BIGINT NOT NULL,
		lado TEXT NOT NULL DEFAULT 'venda',
		vence BIGINT NOT NULL DEFAULT 0
	)`,
	`CREATE INDEX IF NOT EXISTS ofertas_item ON ofertas (item, lado, preco)`,
	`CREATE INDEX IF NOT EXISTS ofertas_dono ON ofertas (vendedor)`,
	`CREATE INDEX IF NOT EXISTS idx_ofertas_vence ON ofertas (vence)`,
	`CREATE TABLE IF NOT EXISTS negocios (
		id BIGSERIAL PRIMARY KEY,
		item TEXT NOT NULL,
		quantidade BIGINT NOT NULL,
		preco BIGINT NOT NULL,
		comprador BIGINT NOT NULL,
		em BIGINT NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS negocios_item ON negocios (item, em)`,
	`CREATE INDEX IF NOT EXISTS negocios_comprador ON negocios (comprador, item, em)`,
	`CREATE TABLE IF NOT EXISTS mundo (
		chave TEXT PRIMARY KEY,
		valor TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS conquistas (
		conta BIGINT NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
		id TEXT NOT NULL,
		em BIGINT NOT NULL,
		modo TEXT NOT NULL,
		modos TEXT NOT NULL,
		origem TEXT NOT NULL CHECK (origem IN ('jogo', 'retroativa')),
		visto_em BIGINT,
		PRIMARY KEY (conta, id)
	)`,
	`CREATE TABLE IF NOT EXISTS economia (
		dia BIGINT NOT NULL,
		origem TEXT NOT NULL,
		morador INTEGER NOT NULL,
		criado BIGINT NOT NULL DEFAULT 0,
		destruido BIGINT NOT NULL DEFAULT 0,
		PRIMARY KEY (dia, origem, morador)
	)`,
	`CREATE TABLE IF NOT EXISTS ocorrencias (
		id TEXT PRIMARY KEY,
		modelo TEXT NOT NULL,
		categoria TEXT NOT NULL,
		inicio BIGINT NOT NULL,
		fim BIGINT,
		estado TEXT NOT NULL,
		fase INTEGER NOT NULL DEFAULT 0,
		semana INTEGER NOT NULL,
		dados TEXT NOT NULL,
		salvo BIGINT NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS ocorrencias_modelo ON ocorrencias (modelo, inicio)`,
	`CREATE INDEX IF NOT EXISTS ocorrencias_abertas ON ocorrencias (inicio) WHERE fim IS NULL`,
	`CREATE INDEX IF NOT EXISTS ocorrencias_semana ON ocorrencias (semana)`,
	`CREATE TABLE IF NOT EXISTS participacoes (
		ocorrencia TEXT NOT NULL REFERENCES ocorrencias(id) ON DELETE CASCADE,
		conta BIGINT NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
		nivel INTEGER NOT NULL,
		contribuicao DOUBLE PRECISION NOT NULL,
		desempenho DOUBLE PRECISION NOT NULL,
		modo TEXT NOT NULL,
		modos TEXT NOT NULL,
		mortes INTEGER NOT NULL,
		elegivel INTEGER NOT NULL,
		pontos INTEGER NOT NULL,
		PRIMARY KEY (ocorrencia, conta)
	)`,
	`CREATE INDEX IF NOT EXISTS participacoes_conta ON participacoes (conta)`,
	`CREATE TABLE IF NOT EXISTS recompensas (
		origem TEXT NOT NULL,
		conta BIGINT NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
		premio TEXT NOT NULL,
		resta TEXT NOT NULL,
		criado BIGINT NOT NULL,
		pago_em BIGINT,
		entregue_em BIGINT,
		PRIMARY KEY (origem, conta)
	)`,
	`CREATE INDEX IF NOT EXISTS recompensas_pendentes ON recompensas (conta) WHERE entregue_em IS NULL`,
	`CREATE TABLE IF NOT EXISTS relatos (
		id BIGSERIAL PRIMARY KEY,
		autor BIGINT NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
		jogador BIGINT REFERENCES contas(id) ON DELETE CASCADE,
		tipo TEXT NOT NULL,
		gravidade TEXT NOT NULL,
		texto TEXT NOT NULL,
		contexto TEXT NOT NULL,
		criado BIGINT NOT NULL,
		resolvido BIGINT
	)`,
	`CREATE TABLE IF NOT EXISTS identidades_sociais (
		provedor TEXT NOT NULL,
		sujeito TEXT NOT NULL,
		conta BIGINT NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
		email TEXT NOT NULL DEFAULT '',
		criado BIGINT NOT NULL,
		ultimo_uso BIGINT NOT NULL,
		PRIMARY KEY (provedor, sujeito)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_identidades_sociais_conta ON identidades_sociais (conta)`,
	`CREATE UNIQUE INDEX IF NOT EXISTS idx_identidades_sociais_conta_provedor ON identidades_sociais (conta, provedor)`,
	`CREATE TABLE IF NOT EXISTS tokens_recuperacao (
		token TEXT PRIMARY KEY,
		conta BIGINT NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
		tipo TEXT NOT NULL CHECK (tipo IN ('recuperar_senha', 'verificar_email')),
		email TEXT NOT NULL,
		criado BIGINT NOT NULL,
		expira BIGINT NOT NULL,
		usado_em BIGINT
	)`,
	`CREATE INDEX IF NOT EXISTS idx_tokens_recuperacao_conta ON tokens_recuperacao (conta, tipo)`,
	`CREATE INDEX IF NOT EXISTS idx_tokens_recuperacao_expira ON tokens_recuperacao (expira)`,
}

// abrirPostgres abre o pool PostgreSQL ajustado para a mesma VPS (2 vCPU / 12 GB RAM).
func abrirPostgres(dsn string, manterScrypt bool) (*Banco, error) {
	dsnLimpo := strings.TrimSpace(dsn)
	db, err := sql.Open("pgx", dsnLimpo)
	if err != nil {
		return nil, fmt.Errorf("banco: abrir %s: %w", MascararDSN(dsnLimpo), err)
	}
	db.SetMaxOpenConns(16)
	db.SetMaxIdleConns(6)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	ctx, cancelar := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelar()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("banco: ping %s: %w", MascararDSN(dsnLimpo), err)
	}

	b := &Banco{
		DB:           db,
		dbLeitura:    db, // PostgreSQL atende leituras concorrentes nativamente pelo mesmo pool
		pg:           true,
		manterScrypt: manterScrypt,
	}
	if err := b.prepararPostgres(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("banco: preparar %s: %w", MascararDSN(dsnLimpo), err)
	}
	return b, nil
}

// prepararPostgres aplica DDL idempotente, migrações de coluna pendentes e backfill do ranking.
func (b *Banco) prepararPostgres(ctx context.Context) error {
	for _, stmt := range esquemaPostgres {
		if _, err := b.DB.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("esquema postgres: %w", err)
		}
	}

	temLado, err := b.temColuna(ctx, "ofertas", "lado")
	if err != nil {
		return err
	}
	if !temLado {
		err := b.Transacao(func() error {
			if _, err := b.exec(`ALTER TABLE ofertas ADD COLUMN lado TEXT NOT NULL DEFAULT 'venda'`); err != nil {
				return err
			}
			if _, err := b.exec(`ALTER TABLE ofertas ADD COLUMN vence BIGINT NOT NULL DEFAULT 0`); err != nil {
				return err
			}
			_, err := b.exec(`UPDATE ofertas SET vence = ?`, agora()+prazoAnuncio)
			return err
		})
		if err != nil {
			return fmt.Errorf("migração de ofertas: %w", err)
		}
	}

	temArgon, err := b.temColuna(ctx, "contas", "argon")
	if err != nil {
		return err
	}
	if !temArgon {
		if _, err := b.exec(`ALTER TABLE contas ADD COLUMN argon TEXT`); err != nil {
			return fmt.Errorf("migração de contas.argon: %w", err)
		}
	}
	if err := b.garantirExclusao(ctx); err != nil {
		return err
	}
	if err := b.garantirMFA(ctx); err != nil {
		return err
	}
	if err := b.garantirAcessoSocialEEmail(ctx); err != nil {
		return err
	}
	if err := b.garantirDispositivosESeguranca(ctx); err != nil {
		return err
	}

	if !b.manterScrypt {
		if err := b.aposentarScryptPendentes(); err != nil {
			return err
		}
	}

	for _, stmt := range indicesOfertas {
		if _, err := b.DB.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("índices ofertas: %w", err)
		}
	}
	if err := b.garantirPlanoAtivo(ctx); err != nil {
		return err
	}
	return b.popularRankingResumo(ctx)
}

const lotePGChunk = 200

// salvarLotePostgres grava um lote de personagens e ranking_resumo usando multi-row UPSERT
// (em blocos de 200 linhas) e SET LOCAL synchronous_commit = off para eliminar stalls de COMMIT
// nos autosaves periódicos de 15s sem comprometer a integridade do WAL nem afetar auth/mercado.
func (b *Banco) salvarLotePostgres(ctx context.Context, itens []itemLoteBanco, now int64) error {
	execPG := func(query string, args ...any) error {
		if tx := b.txAtual(); tx != nil {
			_, err := tx.ExecContext(ctx, query, args...)
			return err
		}
		_, err := b.DB.ExecContext(ctx, query, args...)
		return err
	}

	if err := execPG(`SET LOCAL synchronous_commit = off`); err != nil {
		return fmt.Errorf("banco: synchronous_commit off: %w", err)
	}

	var sb strings.Builder
	args := make([]any, 0, lotePGChunk*5)

	for ini := 0; ini < len(itens); ini += lotePGChunk {
		fim := ini + lotePGChunk
		if fim > len(itens) {
			fim = len(itens)
		}
		bloco := itens[ini:fim]

		sb.Reset()
		args = args[:0]
		sb.WriteString(`INSERT INTO personagens (id, dados, salvo, plano_ativo) VALUES `)
		for i, it := range bloco {
			if i > 0 {
				sb.WriteByte(',')
			}
			base := i * 4
			sb.WriteString(`($`)
			sb.WriteString(strconv.Itoa(base + 1))
			sb.WriteString(`,$`)
			sb.WriteString(strconv.Itoa(base + 2))
			sb.WriteString(`,$`)
			sb.WriteString(strconv.Itoa(base + 3))
			sb.WriteString(`,$`)
			sb.WriteString(strconv.Itoa(base + 4))
			sb.WriteByte(')')
			args = append(args, it.id, it.texto, now, it.planoAtivo)
		}
		sb.WriteString(` ON CONFLICT (id) DO UPDATE SET dados = excluded.dados, salvo = excluded.salvo, plano_ativo = excluded.plano_ativo`)
		if err := execPG(sb.String(), args...); err != nil {
			return fmt.Errorf("banco: salvar lote personagens pg: %w", err)
		}

		sb.Reset()
		args = args[:0]
		nRes := 0
		for _, it := range bloco {
			if !it.okResumo {
				continue
			}
			if nRes == 0 {
				sb.WriteString(`INSERT INTO ranking_resumo (conta, nome, soma_niveis, dados_ranking, salvo) VALUES `)
			} else {
				sb.WriteByte(',')
			}
			base := nRes * 5
			sb.WriteString(`($`)
			sb.WriteString(strconv.Itoa(base + 1))
			sb.WriteString(`,$`)
			sb.WriteString(strconv.Itoa(base + 2))
			sb.WriteString(`,$`)
			sb.WriteString(strconv.Itoa(base + 3))
			sb.WriteString(`,$`)
			sb.WriteString(strconv.Itoa(base + 4))
			sb.WriteString(`,$`)
			sb.WriteString(strconv.Itoa(base + 5))
			sb.WriteByte(')')
			args = append(args, it.id, it.nome, it.soma, it.compacto, now)
			nRes++
		}
		if nRes > 0 {
			sb.WriteString(` ON CONFLICT (conta) DO UPDATE SET nome = excluded.nome, soma_niveis = excluded.soma_niveis, dados_ranking = excluded.dados_ranking, salvo = excluded.salvo`)
			if err := execPG(sb.String(), args...); err != nil {
				return fmt.Errorf("banco: salvar lote ranking pg: %w", err)
			}
		}
	}
	return nil
}

// q traduz a query para o dialeto PostgreSQL quando b.pg está ativo; no SQLite devolve inalterada.
func (b *Banco) q(query string) string {
	if !b.pg {
		return query
	}
	return traduzirQueryPG(query)
}

// traduzirQueryPG converte placeholders ? -> $1..$N (fora de literais '...' e comentários --)
// e normaliza construções SQLite pontuais (ex.: INSERT OR IGNORE, WITHOUT ROWID) usadas por chamadores internos.
func traduzirQueryPG(query string) string {
	trimmed := strings.TrimSpace(query)
	upper := strings.ToUpper(trimmed)

	// Normalização defensiva para chamadas internas legadas (ex.: feitos.go).
	if strings.HasSuffix(upper, "WITHOUT ROWID") {
		trimmed = strings.TrimSpace(trimmed[:len(trimmed)-len("WITHOUT ROWID")])
		upper = strings.ToUpper(trimmed)
	}
	const prefIgnore = "INSERT OR IGNORE INTO "
	if strings.HasPrefix(upper, prefIgnore) {
		trimmed = "INSERT INTO " + trimmed[len(prefIgnore):]
		if !strings.Contains(strings.ToUpper(trimmed), "ON CONFLICT") {
			trimmed += " ON CONFLICT DO NOTHING"
		}
	}

	if !strings.ContainsRune(trimmed, '?') {
		return trimmed
	}

	var out strings.Builder
	out.Grow(len(trimmed) + 16)
	inQuote := false
	inLineComment := false
	idx := 0
	for i := 0; i < len(trimmed); i++ {
		c := trimmed[i]
		if inLineComment {
			out.WriteByte(c)
			if c == '\n' {
				inLineComment = false
			}
			continue
		}
		if inQuote {
			out.WriteByte(c)
			if c == '\'' {
				if i+1 < len(trimmed) && trimmed[i+1] == '\'' {
					out.WriteByte('\'')
					i++
				} else {
					inQuote = false
				}
			}
			continue
		}
		if c == '-' && i+1 < len(trimmed) && trimmed[i+1] == '-' {
			out.WriteString("--")
			i++
			inLineComment = true
			continue
		}
		if c == '\'' {
			inQuote = true
			out.WriteByte(c)
			continue
		}
		if c == '?' {
			idx++
			out.WriteByte('$')
			out.WriteString(strconv.Itoa(idx))
			continue
		}
		out.WriteByte(c)
	}
	return out.String()
}

// inserirRetornandoID executa um INSERT e devolve a coluna id recém-gerada.
// No PostgreSQL anexa RETURNING id e usa QueryRow; no SQLite usa Exec + LastInsertId.
func (b *Banco) inserirRetornandoID(query string, args ...any) (int64, error) {
	if b.pg {
		var id int64
		err := b.queryRow(query+" RETURNING id", args...).Scan(&id)
		return id, err
	}
	res, err := b.exec(query, args...)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// travaSQLite serializa acessos à conexão única no SQLite de forma reentrante
// (se a goroutine atual já detém a Transacao, não trava de novo); no PostgreSQL é no-op.
func (b *Banco) travaSQLite() bool {
	if b.pg {
		return false
	}
	if owner := b.txOwner.Load(); owner != 0 && owner == goroutineID() {
		return false
	}
	b.txMu.Lock()
	return true
}

// destravaSQLite libera o lock adquirido por travaSQLite.
func (b *Banco) destravaSQLite(travou bool) {
	if travou {
		b.txMu.Unlock()
	}
}

// txAtual devolve a *sql.Tx ativa se (e somente se) a goroutine atual for dona da Transacao (PG e SQLite).
func (b *Banco) txAtual() *sql.Tx {
	owner := b.txOwner.Load()
	if owner == 0 || owner != goroutineID() {
		return nil
	}
	return b.tx
}

// goroutineID extrai o identificador numérico da goroutine atual sem alocar no heap.
func goroutineID() uint64 {
	var buf [64]byte
	n := runtime.Stack(buf[:], false)
	s := buf[:n]
	const pref = "goroutine "
	if len(s) <= len(pref) {
		return 0
	}
	var id uint64
	for i := len(pref); i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			break
		}
		id = id*10 + uint64(c-'0')
	}
	return id
}
