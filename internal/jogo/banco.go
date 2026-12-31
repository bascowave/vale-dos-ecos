// banco.go — porte fiel de src/banco.ts para Go.
//
// A persistência continua em SQLite, agora pelo driver puro Go
// modernc.org/sqlite: mesmo schema, mesmos PRAGMAs (WAL, synchronous NORMAL,
// foreign_keys ON), mesmo hash de senha (scrypt + sha256), mesma sessão de 30
// dias e mesmas regras de mercado. Nenhuma dependência de Node.
//
// Diferenças de forma em relação ao TS (todas documentadas nas funções):
//   - não há exceções: operações de escrita devolvem error; consultas que
//     podem "não achar nada" devolvem (valor, bool);
//   - o banco usa UMA conexão só (como o DatabaseSync do Node), então tudo é
//     serializado e transações podem chamar os métodos do próprio Banco;
//   - Transacao recebe func() error: erro cancela (ROLLBACK) e é devolvido.

package jogo

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	_ "modernc.org/sqlite"
	"golang.org/x/text/unicode/norm"
)

// Lado é o lado de uma oferta no mercado: venda (alguém vende) ou compra
// (encomenda: alguém quer comprar).
type Lado string

const (
	// LadoVenda é um anúncio de venda.
	LadoVenda Lado = "venda"
	// LadoCompra é uma encomenda (oferta de compra).
	LadoCompra Lado = "compra"
)

const (
	// DiasSessao é a validade de uma sessão de login, em dias (DIAS_SESSAO no TS).
	DiasSessao = 30
	// prazoAnuncio é o prazo de vida de um anúncio ou encomenda, em ms.
	prazoAnuncio int64 = 7 * 86_400_000
	// msPorDia é um dia em milissegundos.
	msPorDia int64 = 86_400_000
)

// Parâmetros do scrypt, iguais aos padrões de node:crypto.scryptSync
// (N=16384, r=8, p=1): hashes gravados pelo servidor TS continuam válidos.
const (
	scryptN     = 1 << 14
	scryptR     = 8
	scryptP     = 1
	scryptChave = 32
)

// Oferta é um anúncio de venda ou uma encomenda (lado Compra).
//
// Em é o instante de criação em ms desde a época (coluna "criado" da tabela,
// campo "criado" no JSON, como no TS).
type Oferta struct {
	ID         int64  `json:"id"`
	Lado       Lado   `json:"lado"`
	Dono       int64  `json:"dono"`
	DonoNome   string `json:"dono_nome"`
	Item       string `json:"item"`
	Quantidade int64  `json:"quantidade"`
	Preco      int64  `json:"preco"`
	Em         int64  `json:"criado"`
	Vence      int64  `json:"vence"`
}

// Preco é o melhor preço de um item num dos lados do mercado.
type Preco struct {
	Item  string `json:"item"`
	Lado  Lado   `json:"lado"`
	Preco int64  `json:"preco"`
}

// ResumoNegocio é uma linha do histórico de negócios de um item.
type ResumoNegocio struct {
	Item   string  `json:"item"`
	Volume int64   `json:"volume"`
	Media  float64 `json:"media"`
	Ultimo int64   `json:"ultimo"`
}

// EntradaRanking é um personagem bruto como está gravado no banco.
type EntradaRanking struct {
	Nome  string          `json:"nome"`
	Dados json.RawMessage `json:"dados"`
}

type sessaoCacheEntry struct {
	conta    int64
	expiraEm int64
	mfaEm    int64
}

// Banco é a persistência do mundo. Use Abrir para criar.
type Banco struct {
	// DB é a conexão do SQLite (uma só, como o DatabaseSync do Node). Os
	// métodos do Banco já a usam; não abra outra conexão nem rode BEGIN por
	// fora deles.
	DB *sql.DB
	// dbLeitura é um pool separado somente leitura (MaxOpenConns=2) para bancos
	// em arquivo; para :memory: aponta para DB.
	dbLeitura *sql.DB
	// MSGravando é o tempo total gasto gravando, em ms (como msGravando no TS).
	// O laço do jogo usa para explicar os ticks lentos. Leia com TempoGravando
	// quando houver mais de uma goroutine.
	MSGravando float64

	pg               bool
	mu               sync.Mutex // protege medindo, MSGravando, emTx, antesSalvarFn e aoFechar
	medindo          bool
	emTx             bool
	tx               *sql.Tx       // transação ativa no PostgreSQL (acessada só pela goroutine txOwner)
	txOwner          atomic.Uint64 // goroutine dona da transação ativa (0 fora de Transacao)
	txMu             sync.Mutex    // serializa transações (e acessos à conexão única no SQLite)
	sessoesCache     sync.Map      // hash(token) -> sessaoCacheEntry
	sessoesToque     sync.Map      // hash(token) -> int64 último toque de ultimo_uso (throttle 5 min)
	chavesCache      sync.Map      // hash(chave) -> int64 (conta)
	oauthAcessoCache sync.Map      // hash(token) -> TokenOAuthRow (somente tipo "acesso")
	revogacoes       atomic.Uint64 // sobe a cada revogação; ver guardarNoCache
	aposLerAcesso    func()        // gancho de teste: roda entre ler a credencial no banco e guardá-la no cache
	manterScrypt     bool
	antesSalvarFn    func(id int64) error // gancho de teste para simular falha de disco (protegido por mu)
	antesCotaFn      func() error         // gancho de teste para simular falha transitória em consultas de cota (protegido por mu)
	gravSeq          atomic.Uint64        // sequência monotônica de gravações de personagens
	gravPorID        map[int64]uint64     // última sequência gravada por conta (protegido por txMu)
	txGravPend       map[int64]uint64     // sequências pendentes na transação atual, aplicadas só após Commit (txMu)
	aoFechar         []func()             // ganchos chamados em Fechar() antes de fechar b.DB (protegido por mu)
	redefMu          sync.Mutex           // protege redefEmCurso
	redefEmCurso     map[string]struct{}  // hashes de token recuperar_senha em voo (antes de NaVez)
}

func ehBancoMemoria(arquivo string) bool {
	if arquivo == "" || arquivo == ":memory:" {
		return true
	}
	low := strings.ToLower(arquivo)
	return strings.Contains(low, ":memory:") || strings.Contains(low, "mode=memory")
}

func dsnSomenteLeitura(arquivo string) string {
	const params = "_pragma=busy_timeout(5000)&_pragma=query_only(ON)&mode=ro"
	if strings.HasPrefix(arquivo, "file:") {
		sep := "?"
		if strings.Contains(arquivo, "?") {
			sep = "&"
		}
		return arquivo + sep + params
	}
	p := filepath.ToSlash(arquivo)
	p = strings.ReplaceAll(p, "%", "%25")
	p = strings.ReplaceAll(p, "?", "%3F")
	p = strings.ReplaceAll(p, "#", "%23")
	return "file:" + p + "?" + params
}

// Abrir abre (ou cria) o banco mantendo hashes scrypt legados para permitir volta de versão.
func Abrir(arquivo string) (*Banco, error) {
	return AbrirOpcoes(arquivo, true)
}

// AbrirOpcoes abre (ou cria) o banco com controle de retenção dos hashes scrypt antigos.
// Quando arquivo começa com "postgres://" ou "postgresql://", conecta no PostgreSQL.
func AbrirOpcoes(arquivo string, manterScrypt bool) (*Banco, error) {
	if EhPostgres(arquivo) {
		return abrirPostgres(arquivo, manterScrypt)
	}
	db, err := sql.Open("sqlite", arquivo)
	if err != nil {
		return nil, fmt.Errorf("banco: abrir %s: %w", arquivo, err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	ctx := context.Background()
	b := &Banco{DB: db, manterScrypt: manterScrypt}
	if err := b.preparar(ctx); err != nil {
		db.Close()
		return nil, err
	}
	if ehBancoMemoria(arquivo) {
		b.dbLeitura = db
	} else {
		dbRO, err := sql.Open("sqlite", dsnSomenteLeitura(arquivo))
		if err != nil {
			db.Close()
			return nil, fmt.Errorf("banco: abrir leitura %s: %w", arquivo, err)
		}
		dbRO.SetMaxOpenConns(2)
		dbRO.SetMaxIdleConns(2)
		dbRO.SetConnMaxLifetime(0)
		if err := dbRO.PingContext(ctx); err != nil {
			dbRO.Close()
			db.Close()
			return nil, fmt.Errorf("banco: ping leitura %s: %w", arquivo, err)
		}
		b.dbLeitura = dbRO
	}
	return b, nil
}

// DBLeitura devolve o pool somente leitura (ou DB em bancos :memory:).
func (b *Banco) DBLeitura() *sql.DB {
	if b.dbLeitura != nil {
		return b.dbLeitura
	}
	return b.DB
}

// comLeitura executa fn no pool de leitura sem txMu (PostgreSQL ou pool RO do SQLite em disco),
// ou sob txMu para SQLite :memory:.
func (b *Banco) comLeitura(fn func(db *sql.DB) error) error {
	if b.pg {
		return fn(b.DB)
	}
	if b.dbLeitura != nil && b.dbLeitura != b.DB {
		return fn(b.dbLeitura)
	}
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	return fn(b.DB)
}

// ProxSeqGravacao gera um identificador monotônico para ordenar gravações assíncronas e síncronas.
func (b *Banco) ProxSeqGravacao() uint64 {
	if b == nil {
		return 0
	}
	return b.gravSeq.Add(1)
}

func (b *Banco) gravAtual(id int64) uint64 {
	v := b.gravPorID[id]
	if p := b.txGravPend[id]; p > v {
		return p
	}
	return v
}

func (b *Banco) marcarGravacao(id int64, seq uint64) {
	if seq == 0 {
		return
	}
	if b.tx != nil {
		if b.txGravPend == nil {
			b.txGravPend = make(map[int64]uint64, 8)
		}
		if seq > b.txGravPend[id] {
			b.txGravPend[id] = seq
		}
		return
	}
	if b.gravPorID == nil {
		b.gravPorID = make(map[int64]uint64, 64)
	}
	if seq > b.gravPorID[id] {
		b.gravPorID[id] = seq
	}
}

// AoFechar registra um gancho a executar antes de fechar as conexões do banco (ex.: drenar autosave assíncrono).
func (b *Banco) AoFechar(fn func()) {
	if b == nil || fn == nil {
		return
	}
	b.mu.Lock()
	b.aoFechar = append(b.aoFechar, fn)
	b.mu.Unlock()
}

// Fechar fecha o banco (incluindo o pool somente leitura, se separado).
func (b *Banco) Fechar() error {
	b.mu.Lock()
	ganchos := b.aoFechar
	b.aoFechar = nil
	b.mu.Unlock()
	for _, fn := range ganchos {
		fn()
	}
	var errRO error
	if b.dbLeitura != nil && b.dbLeitura != b.DB {
		errRO = b.dbLeitura.Close()
	}
	if b.DB == nil {
		return errRO
	}
	if err := b.DB.Close(); err != nil {
		return err
	}
	return errRO
}

func (b *Banco) exec(query string, args ...any) (sql.Result, error) {
	q := b.q(query)
	if tx := b.txAtual(); tx != nil {
		return tx.ExecContext(context.Background(), q, args...)
	}
	return b.DB.ExecContext(context.Background(), q, args...)
}

func (b *Banco) query(query string, args ...any) (*sql.Rows, error) {
	q := b.q(query)
	if tx := b.txAtual(); tx != nil {
		return tx.QueryContext(context.Background(), q, args...)
	}
	return b.DB.QueryContext(context.Background(), q, args...)
}

func (b *Banco) queryRow(query string, args ...any) *sql.Row {
	q := b.q(query)
	if tx := b.txAtual(); tx != nil {
		return tx.QueryRowContext(context.Background(), q, args...)
	}
	return b.DB.QueryRowContext(context.Background(), q, args...)
}

func (b *Banco) prepare(ctx context.Context, query string) (*sql.Stmt, error) {
	q := b.q(query)
	if tx := b.txAtual(); tx != nil {
		return tx.PrepareContext(ctx, q)
	}
	return b.DB.PrepareContext(ctx, q)
}

var esquema = []string{
	// Vem antes de tudo: sem ele, abrir enquanto outra conexão termina de fechar falha na hora em vez de esperar.
	`PRAGMA busy_timeout = 5000`,
	`PRAGMA journal_mode = WAL`,
	// Não espera o disco a cada gravação: numa queda de energia perde os
	// últimos instantes, sem corromper o banco.
	`PRAGMA synchronous = NORMAL`,
	`PRAGMA foreign_keys = ON`,
	`PRAGMA cache_size = -64000`,
	`PRAGMA temp_store = MEMORY`,
	`PRAGMA journal_size_limit = 67108864`,
	`PRAGMA wal_autocheckpoint = 1000`,
	`CREATE TABLE IF NOT EXISTS contas (
		id INTEGER PRIMARY KEY, nome TEXT NOT NULL UNIQUE COLLATE NOCASE,
		senha TEXT NOT NULL, sal TEXT NOT NULL, criado INTEGER NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS sessoes (
		token TEXT PRIMARY KEY, conta INTEGER NOT NULL REFERENCES contas(id) ON DELETE CASCADE, expira INTEGER NOT NULL, mfa_em INTEGER, id_publico TEXT NOT NULL DEFAULT '', rotulo TEXT NOT NULL DEFAULT '', criado INTEGER NOT NULL DEFAULT 0, ultimo_uso INTEGER NOT NULL DEFAULT 0)`,
	`CREATE TABLE IF NOT EXISTS mfa_totp (
		conta INTEGER PRIMARY KEY REFERENCES contas(id) ON DELETE CASCADE,
		segredo TEXT NOT NULL, ativo INTEGER NOT NULL DEFAULT 0, ultimo_passo INTEGER NOT NULL DEFAULT -1,
		criado INTEGER NOT NULL, ativado_em INTEGER)`,
	`CREATE TABLE IF NOT EXISTS mfa_codigos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		conta INTEGER NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
		codigo TEXT NOT NULL, usado_em INTEGER, criado INTEGER NOT NULL,
		UNIQUE (conta, codigo))`,
	`CREATE INDEX IF NOT EXISTS idx_mfa_codigos_conta ON mfa_codigos (conta)`,
	`CREATE TABLE IF NOT EXISTS mfa_dispositivos (
		token TEXT PRIMARY KEY,
		conta INTEGER NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
		criado INTEGER NOT NULL, expira INTEGER NOT NULL, usado_em INTEGER NOT NULL,
		id_publico TEXT NOT NULL DEFAULT '', rotulo TEXT NOT NULL DEFAULT '')`,
	`CREATE INDEX IF NOT EXISTS idx_mfa_dispositivos_conta ON mfa_dispositivos (conta)`,
	`CREATE INDEX IF NOT EXISTS idx_mfa_dispositivos_expira ON mfa_dispositivos (expira)`,
	`CREATE TABLE IF NOT EXISTS eventos_seguranca (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		conta INTEGER NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
		tipo TEXT NOT NULL, detalhe TEXT NOT NULL DEFAULT '', criado INTEGER NOT NULL)`,
	`CREATE INDEX IF NOT EXISTS idx_eventos_seguranca_conta ON eventos_seguranca (conta, criado DESC, id DESC)`,
	`CREATE TABLE IF NOT EXISTS chaves (
		conta INTEGER PRIMARY KEY REFERENCES contas(id) ON DELETE CASCADE, chave TEXT NOT NULL UNIQUE, criado INTEGER NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS oauth_clientes (
		id TEXT PRIMARY KEY, nome TEXT NOT NULL, redirects TEXT NOT NULL, usado INTEGER NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS oauth_autorizacoes (
		id INTEGER PRIMARY KEY AUTOINCREMENT, conta INTEGER NOT NULL REFERENCES contas(id) ON DELETE CASCADE, cliente TEXT NOT NULL REFERENCES oauth_clientes(id) ON DELETE CASCADE,
		escopos TEXT NOT NULL, recurso TEXT NOT NULL, criado INTEGER NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS oauth_tokens (
		token TEXT PRIMARY KEY, tipo TEXT NOT NULL, autorizacao INTEGER NOT NULL REFERENCES oauth_autorizacoes(id) ON DELETE CASCADE,
		escopos TEXT NOT NULL, expira INTEGER NOT NULL, usado INTEGER NOT NULL DEFAULT 0)`,
	`CREATE INDEX IF NOT EXISTS oauth_tokens_da_autorizacao ON oauth_tokens(autorizacao)`,
	`CREATE TABLE IF NOT EXISTS personagens (
		id INTEGER PRIMARY KEY REFERENCES contas(id) ON DELETE CASCADE, dados TEXT NOT NULL, salvo INTEGER NOT NULL, plano_ativo INTEGER NOT NULL DEFAULT 0)`,
	`CREATE INDEX IF NOT EXISTS idx_personagens_salvo ON personagens(salvo)`,
	`CREATE TABLE IF NOT EXISTS ranking_resumo (
		conta INTEGER PRIMARY KEY REFERENCES contas(id) ON DELETE CASCADE,
		nome TEXT NOT NULL, soma_niveis INTEGER NOT NULL, dados_ranking TEXT NOT NULL, salvo INTEGER NOT NULL)`,
	`CREATE INDEX IF NOT EXISTS idx_ranking_resumo_soma ON ranking_resumo(soma_niveis DESC)`,
	`CREATE TABLE IF NOT EXISTS ofertas (
		id INTEGER PRIMARY KEY, vendedor INTEGER NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
		item TEXT NOT NULL, quantidade INTEGER NOT NULL CHECK (quantidade > 0),
		preco INTEGER NOT NULL CHECK (preco > 0), criado INTEGER NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS negocios (
		id INTEGER PRIMARY KEY, item TEXT NOT NULL, quantidade INTEGER NOT NULL, preco INTEGER NOT NULL, comprador INTEGER NOT NULL, em INTEGER NOT NULL)`,
	`CREATE INDEX IF NOT EXISTS negocios_item ON negocios (item, em)`,
	`CREATE INDEX IF NOT EXISTS negocios_comprador ON negocios (comprador, item, em)`,
	`CREATE TABLE IF NOT EXISTS mundo (chave TEXT PRIMARY KEY, valor TEXT NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS economia (
		dia INTEGER NOT NULL, origem TEXT NOT NULL, morador INTEGER NOT NULL, criado INTEGER NOT NULL DEFAULT 0, destruido INTEGER NOT NULL DEFAULT 0, PRIMARY KEY (dia, origem, morador)) WITHOUT ROWID`,
	`CREATE TABLE IF NOT EXISTS ocorrencias (
		id TEXT PRIMARY KEY, modelo TEXT NOT NULL, categoria TEXT NOT NULL, inicio INTEGER NOT NULL, fim INTEGER, estado TEXT NOT NULL, fase INTEGER NOT NULL DEFAULT 0, semana INTEGER NOT NULL, dados TEXT NOT NULL, salvo INTEGER NOT NULL)`,
	`CREATE INDEX IF NOT EXISTS ocorrencias_modelo ON ocorrencias (modelo, inicio)`,
	`CREATE INDEX IF NOT EXISTS ocorrencias_abertas ON ocorrencias (inicio) WHERE fim IS NULL`,
	`CREATE INDEX IF NOT EXISTS ocorrencias_semana ON ocorrencias (semana)`,
	`CREATE TABLE IF NOT EXISTS participacoes (
		ocorrencia TEXT NOT NULL REFERENCES ocorrencias(id) ON DELETE CASCADE, conta INTEGER NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
		nivel INTEGER NOT NULL, contribuicao REAL NOT NULL, desempenho REAL NOT NULL, modo TEXT NOT NULL, modos TEXT NOT NULL, mortes INTEGER NOT NULL, elegivel INTEGER NOT NULL, pontos INTEGER NOT NULL,
		PRIMARY KEY (ocorrencia, conta)) WITHOUT ROWID`,
	`CREATE INDEX IF NOT EXISTS participacoes_conta ON participacoes (conta)`,
	`CREATE TABLE IF NOT EXISTS recompensas (
		origem TEXT NOT NULL, conta INTEGER NOT NULL REFERENCES contas(id) ON DELETE CASCADE, premio TEXT NOT NULL, resta TEXT NOT NULL,
		criado INTEGER NOT NULL, pago_em INTEGER, entregue_em INTEGER, PRIMARY KEY (origem, conta)) WITHOUT ROWID`,
	`CREATE INDEX IF NOT EXISTS recompensas_pendentes ON recompensas (conta) WHERE entregue_em IS NULL`,
	`CREATE TABLE IF NOT EXISTS relatos (
		id INTEGER PRIMARY KEY, autor INTEGER NOT NULL REFERENCES contas(id) ON DELETE CASCADE, jogador INTEGER REFERENCES contas(id) ON DELETE CASCADE,
		tipo TEXT NOT NULL, gravidade TEXT NOT NULL, texto TEXT NOT NULL, contexto TEXT NOT NULL, criado INTEGER NOT NULL, resolvido INTEGER)`,
	`CREATE TABLE IF NOT EXISTS identidades_sociais (
		provedor TEXT NOT NULL, sujeito TEXT NOT NULL, conta INTEGER NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
		email TEXT NOT NULL DEFAULT '', criado INTEGER NOT NULL, ultimo_uso INTEGER NOT NULL, PRIMARY KEY (provedor, sujeito))`,
	`CREATE INDEX IF NOT EXISTS idx_identidades_sociais_conta ON identidades_sociais (conta)`,
	`CREATE UNIQUE INDEX IF NOT EXISTS idx_identidades_sociais_conta_provedor ON identidades_sociais (conta, provedor)`,
	`CREATE TABLE IF NOT EXISTS tokens_recuperacao (
		token TEXT PRIMARY KEY, conta INTEGER NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
		tipo TEXT NOT NULL CHECK (tipo IN ('recuperar_senha', 'verificar_email')),
		email TEXT NOT NULL, criado INTEGER NOT NULL, expira INTEGER NOT NULL, usado_em INTEGER)`,
	`CREATE INDEX IF NOT EXISTS idx_tokens_recuperacao_conta ON tokens_recuperacao (conta, tipo)`,
	`CREATE INDEX IF NOT EXISTS idx_tokens_recuperacao_expira ON tokens_recuperacao (expira)`,
}

var indicesOfertas = []string{
	`CREATE INDEX IF NOT EXISTS ofertas_item ON ofertas (item, lado, preco)`,
	`CREATE INDEX IF NOT EXISTS ofertas_dono ON ofertas (vendedor)`,
}

// preparar aplica PRAGMAs, schema, a migração de bancos antigos e os índices.
func (b *Banco) preparar(ctx context.Context) error {
	for _, stmt := range esquema {
		if stmt == `PRAGMA journal_mode = WAL` { // devolve uma linha ("wal")
			var modo string
			if err := b.DB.QueryRowContext(ctx, stmt).Scan(&modo); err != nil {
				return fmt.Errorf("banco: %s: %w", stmt, err)
			}
			continue
		}
		if _, err := b.DB.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("banco: esquema: %w", err)
		}
	}

	// Bancos antigos só tinham anúncios de venda, sem prazo: ganham o prazo
	// cheio a partir de agora. A coluna "vendedor" guarda o dono, dos dois lados.
	temLado, err := b.temColuna(ctx, "ofertas", "lado")
	if err != nil {
		return err
	}
	if !temLado {
		err := b.Transacao(func() error {
			if _, err := b.exec(`ALTER TABLE ofertas ADD COLUMN lado TEXT NOT NULL DEFAULT 'venda'`); err != nil {
				return err
			}
			if _, err := b.exec(`ALTER TABLE ofertas ADD COLUMN vence INTEGER NOT NULL DEFAULT 0`); err != nil {
				return err
			}
			_, err := b.exec(`UPDATE ofertas SET vence = ?`, agora()+prazoAnuncio)
			return err
		})
		if err != nil {
			return fmt.Errorf("banco: migração de ofertas: %w", err)
		}
	}

	temArgon, err := b.temColuna(ctx, "contas", "argon")
	if err != nil {
		return err
	}
	if !temArgon {
		if _, err := b.exec(`ALTER TABLE contas ADD COLUMN argon TEXT`); err != nil {
			return fmt.Errorf("banco: migração de contas.argon: %w", err)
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
			return fmt.Errorf("banco: índices: %w", err)
		}
	}
	if err := b.garantirPlanoAtivo(ctx); err != nil {
		return err
	}
	if err := b.popularRankingResumo(ctx); err != nil {
		return err
	}
	return nil
}

func (b *Banco) aposentarScryptPendentes() error {
	err := b.Transacao(func() error {
		linhas, err := b.query(`SELECT id FROM contas WHERE argon IS NOT NULL AND sal <> ''`)
		if err != nil {
			return err
		}
		ids := []int64{}
		for linhas.Next() {
			var id int64
			if err := linhas.Scan(&id); err != nil {
				linhas.Close()
				return err
			}
			ids = append(ids, id)
		}
		if err := linhas.Close(); err != nil {
			return err
		}
		if err := linhas.Err(); err != nil {
			return err
		}
		for _, id := range ids {
			if err := b.aposentar(id); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("banco: aposentar scrypt: %w", err)
	}
	return nil
}

func (b *Banco) boolVal(v bool) any {
	if b.pg {
		return v
	}
	if v {
		return 1
	}
	return 0
}

func extrairPlanoAtivo(dados any, texto []byte) bool {
	switch d := dados.(type) {
	case *DadosPersonagem:
		return d != nil && d.Plano != nil
	case DadosPersonagem:
		return d.Plano != nil
	default:
		var bruto struct {
			Plano json.RawMessage `json:"plano"`
		}
		if err := json.Unmarshal(texto, &bruto); err != nil {
			return false
		}
		raw := bytes.TrimSpace(bruto.Plano)
		return len(raw) > 0 && !bytes.Equal(raw, []byte("null"))
	}
}

// garantirPlanoAtivo migra a coluna plano_ativo em bancos existentes (com backfill seguro contra JSON inválido)
// e garante o índice parcial idx_personagens_plano_ativo para boot O(planos ativos).
func (b *Banco) garantirPlanoAtivo(ctx context.Context) error {
	temCol, err := b.temColuna(ctx, "personagens", "plano_ativo")
	if err != nil {
		return err
	}
	if !temCol {
		err := b.Transacao(func() error {
			ddl := `ALTER TABLE personagens ADD COLUMN plano_ativo INTEGER NOT NULL DEFAULT 0`
			if b.pg {
				ddl = `ALTER TABLE personagens ADD COLUMN plano_ativo BOOLEAN NOT NULL DEFAULT FALSE`
			}
			if _, err := b.exec(ddl); err != nil {
				return err
			}
			linhas, err := b.query(`SELECT id, dados FROM personagens`)
			if err != nil {
				return err
			}
			var comPlano []int64
			for linhas.Next() {
				var id int64
				var dados string
				if err := linhas.Scan(&id, &dados); err != nil {
					_ = linhas.Close()
					return err
				}
				if extrairPlanoAtivo(nil, []byte(dados)) {
					comPlano = append(comPlano, id)
				}
			}
			if err := linhas.Err(); err != nil {
				_ = linhas.Close()
				return err
			}
			if err := linhas.Close(); err != nil {
				return err
			}
			if len(comPlano) == 0 {
				return nil
			}
			stmt, err := b.prepare(ctx, `UPDATE personagens SET plano_ativo = ? WHERE id = ?`)
			if err != nil {
				return err
			}
			defer stmt.Close()
			vTrue := b.boolVal(true)
			for _, id := range comPlano {
				if _, err := stmt.ExecContext(ctx, vTrue, id); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("banco: migração de personagens.plano_ativo: %w", err)
		}
	}
	idxSQL := `CREATE INDEX IF NOT EXISTS idx_personagens_plano_ativo ON personagens (id) WHERE plano_ativo = 1`
	if b.pg {
		idxSQL = `CREATE INDEX IF NOT EXISTS idx_personagens_plano_ativo ON personagens (id) WHERE plano_ativo = TRUE`
	}
	if _, err := b.DB.ExecContext(ctx, idxSQL); err != nil {
		return fmt.Errorf("banco: índice plano_ativo: %w", err)
	}
	return nil
}

func (b *Banco) popularRankingResumo(ctx context.Context) error {
	var um int
	if err := b.DB.QueryRowContext(ctx, `SELECT 1 FROM ranking_resumo LIMIT 1`).Scan(&um); err == nil {
		return nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("banco: verificar ranking_resumo: %w", err)
	}
	if err := b.DB.QueryRowContext(ctx, `SELECT 1 FROM personagens LIMIT 1`).Scan(&um); errors.Is(err, sql.ErrNoRows) {
		return nil
	} else if err != nil {
		return fmt.Errorf("banco: verificar personagens: %w", err)
	}
	type linha struct {
		id    int64
		nome  string
		soma  int
		dados string
		salvo int64
	}
	linhas, err := b.DB.QueryContext(ctx, `SELECT id, dados, salvo FROM personagens`)
	if err != nil {
		return fmt.Errorf("banco: ler personagens para ranking_resumo: %w", err)
	}
	var itens []linha
	for linhas.Next() {
		var id, salvo int64
		var dados string
		if err := linhas.Scan(&id, &dados, &salvo); err != nil {
			linhas.Close()
			return err
		}
		// A curva do servidor só é escolhida depois (UsarCurva), e ela não refaz o resumo da ficha que já está certa.
		var ficha struct {
			Curva int `json:"curva"`
		}
		_ = json.Unmarshal([]byte(dados), &ficha)
		if nome, soma, compacto, ok := extrairResumoRankingNaCurva(id, nil, []byte(dados), ficha.Curva); ok {
			itens = append(itens, linha{id: id, nome: nome, soma: soma, dados: compacto, salvo: salvo})
		}
	}
	if err := linhas.Close(); err != nil {
		return err
	}
	if err := linhas.Err(); err != nil {
		return err
	}
	if len(itens) == 0 {
		return nil
	}
	return b.Transacao(func() error {
		stmt, err := b.prepare(ctx, `INSERT INTO ranking_resumo (conta, nome, soma_niveis, dados_ranking, salvo) VALUES (?, ?, ?, ?, ?)
			ON CONFLICT (conta) DO UPDATE SET nome = excluded.nome, soma_niveis = excluded.soma_niveis, dados_ranking = excluded.dados_ranking, salvo = excluded.salvo`)
		if err != nil {
			return err
		}
		defer stmt.Close()
		for _, it := range itens {
			if _, err := stmt.ExecContext(ctx, it.id, it.nome, it.soma, it.dados, it.salvo); err != nil {
				return err
			}
		}
		return nil
	})
}

// temColuna diz se a tabela já tem a coluna (usa information_schema no PostgreSQL e pragma_table_info no SQLite).
func (b *Banco) temColuna(ctx context.Context, tabela, coluna string) (bool, error) {
	if b.pg {
		var um int
		err := b.DB.QueryRowContext(ctx,
			`SELECT 1 FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = $1 AND column_name = $2 LIMIT 1`,
			tabela, coluna).Scan(&um)
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		if err != nil {
			return false, fmt.Errorf("banco: information_schema(%s.%s): %w", tabela, coluna, err)
		}
		return true, nil
	}
	linhas, err := b.DB.QueryContext(ctx, `SELECT name FROM pragma_table_info(?)`, tabela)
	if err != nil {
		return false, fmt.Errorf("banco: table_info(%s): %w", tabela, err)
	}
	defer linhas.Close()
	for linhas.Next() {
		var nome string
		if err := linhas.Scan(&nome); err != nil {
			return false, fmt.Errorf("banco: table_info(%s): %w", tabela, err)
		}
		if nome == coluna {
			return true, nil
		}
	}
	return false, linhas.Err()
}

// +======+ tempo de gravação +================================================

// medir soma o tempo de uma gravação; as que acontecem dentro de outra não
// contam duas vezes.
func (b *Banco) medir(fn func() error) error {
	b.mu.Lock()
	if b.medindo {
		b.mu.Unlock()
		return fn()
	}
	b.medindo = true
	b.mu.Unlock()

	// O tempo é contado mesmo quando fn falha (como no TS).
	t0 := time.Now()
	err := fn()
	gasto := float64(time.Since(t0)) / float64(time.Millisecond)

	b.mu.Lock()
	b.medindo = false
	b.MSGravando += gasto
	b.mu.Unlock()
	return err
}

// TempoGravando devolve o tempo total gasto gravando (leitura segura).
func (b *Banco) TempoGravando() time.Duration {
	b.mu.Lock()
	defer b.mu.Unlock()
	return time.Duration(b.MSGravando * float64(time.Millisecond))
}

// Transacao executa fn dentro de BEGIN/COMMIT; se fn devolver erro, faz
// ROLLBACK e devolve o erro. Chamadas aninhadas (fn usando outro método que
// abre transação) participam da transação externa em vez de abrir outra.
// Não é para usar de duas goroutines ao mesmo tempo: o banco tem uma conexão só.
func (b *Banco) Transacao(fn func() error) error {
	if fn == nil {
		return errors.New("banco: Transacao exige uma função")
	}

	gid := goroutineID()
	if gid != 0 && b.txOwner.Load() == gid {
		return b.medir(fn) // já estamos dentro de uma transação nesta goroutine: participa dela
	}

	b.txMu.Lock()
	defer b.txMu.Unlock()

	b.mu.Lock()
	b.emTx = true
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		b.emTx = false
		b.mu.Unlock()
	}()

	return b.medir(func() error {
		tx, err := b.DB.BeginTx(context.Background(), nil)
		if err != nil {
			return fmt.Errorf("banco: BEGIN: %w", err)
		}
		b.tx = tx
		b.txGravPend = nil
		b.txOwner.Store(gid)
		defer func() {
			b.txOwner.Store(0)
			b.tx = nil
			b.txGravPend = nil
		}()
		if err := semPanico(fn); err != nil {
			_ = tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("banco: COMMIT: %w", err)
		}
		if len(b.txGravPend) > 0 {
			if b.gravPorID == nil {
				b.gravPorID = make(map[int64]uint64, len(b.txGravPend))
			}
			for id, seq := range b.txGravPend {
				if seq > b.gravPorID[id] {
					b.gravPorID[id] = seq
				}
			}
		}
		return nil
	})
}

// semPanico troca um panic de fn por erro. Sem isso o BEGIN ficaria aberto na
// única conexão, e tudo que fosse gravado depois se perderia ao desligar.
func semPanico(fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("banco: transação interrompida: %v", r)
			fmt.Fprintln(os.Stderr, err)
		}
	}()
	return fn()
}

// +======+ utilidades +========================================================

func agora() int64 { return time.Now().UnixMilli() }

// resumo é o sha256 em hex de s (tokens e chaves nunca são guardados em claro).
func resumo(s string) string { return Resumo(s) }

func aleatorio(n int) ([]byte, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return nil, fmt.Errorf("banco: aleatório: %w", err)
	}
	return b, nil
}

// tokenAleatorio devolve n bytes em base64url sem padding (como base64url do Node).
func tokenAleatorio(n int) (string, error) {
	b, err := aleatorio(n)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func semScrypt() string { return Resumo(NovoToken("", 32)) }

type senhasConta struct {
	argon  string
	antiga string
	sal    string
}

func ladoValido(l Lado) bool { return l == LadoVenda || l == LadoCompra }

// +======+ contas +============================================================

func (b *Banco) gravarConta(nome string, s senhasConta) (int64, bool, error) {
	if b.pg {
		var id int64
		err := b.queryRow(`INSERT INTO contas (nome, senha, sal, argon, criado) VALUES (?, ?, ?, ?, ?) ON CONFLICT DO NOTHING RETURNING id`,
			nome, s.antiga, s.sal, s.argon, agora()).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) || ehErroUnique(err) {
			return 0, false, nil
		}
		if err != nil {
			return 0, false, fmt.Errorf("banco: criar conta: %w", err)
		}
		return id, true, nil
	}
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	res, err := b.exec(`INSERT INTO contas (nome, senha, sal, argon, criado) VALUES (?, ?, ?, ?, ?) ON CONFLICT DO NOTHING`,
		nome, s.antiga, s.sal, s.argon, agora())
	if err != nil {
		if ehErroUnique(err) {
			return 0, false, nil
		}
		return 0, false, fmt.Errorf("banco: criar conta: %w", err)
	}
	mudou, err := res.RowsAffected()
	if err != nil {
		return 0, false, err
	}
	if mudou == 0 {
		return 0, false, nil
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, false, err
	}
	return id, true, nil
}

func (b *Banco) gerarSenhas(senha string) (senhasConta, error) {
	sal := ""
	antiga := semScrypt()
	if b.manterScrypt {
		sal = NovoSal()
		var err error
		antiga, err = ScryptAntigo(senha, sal)
		if err != nil {
			return senhasConta{}, err
		}
	}
	return senhasConta{argon: GuardarSenha(senha), antiga: antiga, sal: sal}, nil
}

// CriarConta cria a conta imediatamente (para testes e moradores).
func (b *Banco) CriarConta(nome, senha string) (int64, bool, error) {
	s, err := b.gerarSenhas(senha)
	if err != nil {
		return 0, false, err
	}
	return b.gravarConta(nome, s)
}

// Cadastrar cria a conta respeitando a fila de concorrência NaVez (para HTTP).
func (b *Banco) Cadastrar(nome, senha string) (int64, bool, error) {
	if _, existe := b.ContaPorNome(nome); existe {
		return 0, false, nil
	}
	s, err := NaVez(func() (senhasConta, error) {
		return b.gerarSenhas(senha)
	})
	if err != nil {
		return 0, false, err
	}
	return b.gravarConta(nome, s)
}

// SenhasAntigas conta quantas contas ainda não migraram para Argon2id.
func (b *Banco) SenhasAntigas() int {
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	var n int
	_ = b.queryRow(`SELECT COUNT(*) FROM contas WHERE argon IS NULL`).Scan(&n)
	return n
}

func (b *Banco) migrarArgon(id int64, de sql.NullString, para string) error {
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	var res sql.Result
	var err error
	if de.Valid {
		res, err = b.exec(`UPDATE contas SET argon = ? WHERE id = ? AND argon = ?`, para, id, de.String)
	} else {
		res, err = b.exec(`UPDATE contas SET argon = ? WHERE id = ? AND argon IS NULL`, para, id)
	}
	if err != nil {
		return err
	}
	mudou, _ := res.RowsAffected()
	if mudou > 0 && !b.manterScrypt {
		return b.aposentar(id)
	}
	return nil
}

func (b *Banco) aposentar(id int64) error {
	_, err := b.exec(`UPDATE contas SET senha = ?, sal = '' WHERE id = ?`, semScrypt(), id)
	return err
}

// ConferirSenha verifica nome/senha (em NaVez), migra contas antigas para Argon2id
// e devolve ErrOcupado se a fila estiver cheia.
func (b *Banco) ConferirSenha(nome, senha string) (int64, bool, error) {
	type resultadoLogin struct {
		id int64
		ok bool
	}
	r, err := NaVez(func() (resultadoLogin, error) {
		var id int64
		var guardado, sal string
		var argon sql.NullString
		var temSenha bool
		var antigas int
		nomeNFC := norm.NFC.String(nome)
		travou := b.travaSQLite()
		var qErr error
		if nomeNFC == nome {
			qConta := `SELECT id, senha, sal, argon, tem_senha FROM contas WHERE nome = ?`
			if b.pg {
				qConta = `SELECT id, senha, sal, argon, tem_senha FROM contas WHERE LOWER(nome) = LOWER(?)`
			}
			qErr = b.queryRow(qConta, nome).Scan(&id, &guardado, &sal, &argon, &temSenha)
		} else {
			qConta := `SELECT id, senha, sal, argon, tem_senha FROM contas WHERE nome = ? OR nome = ? ORDER BY CASE WHEN nome = ? THEN 0 ELSE 1 END LIMIT 1`
			if b.pg {
				qConta = `SELECT id, senha, sal, argon, tem_senha FROM contas WHERE LOWER(nome) = LOWER(?) OR LOWER(nome) = LOWER(?) ORDER BY CASE WHEN LOWER(nome) = LOWER(?) THEN 0 ELSE 1 END LIMIT 1`
			}
			qErr = b.queryRow(qConta, nome, nomeNFC, nome).Scan(&id, &guardado, &sal, &argon, &temSenha)
		}
		_ = b.queryRow(`SELECT COUNT(*) FROM contas WHERE argon IS NULL`).Scan(&antigas)
		b.destravaSQLite(travou)
		existe := qErr == nil && temSenha
		antiga := existe && !argon.Valid

		velho := ""
		if antiga || antigas > 0 {
			salUsado := "sal-inexistente"
			if antiga {
				salUsado = sal
			}
			var sErr error
			velho, sErr = ScryptAntigo(senha, salUsado)
			if sErr != nil {
				return resultadoLogin{}, sErr
			}
		}
		argonGuardado := ""
		if argon.Valid {
			argonGuardado = argon.String
		}
		novoOk := ConferirArgon(senha, argonGuardado)
		ok := false
		if existe {
			if antiga {
				ok = subtle.ConstantTimeCompare([]byte(velho), []byte(guardado)) == 1
			} else {
				ok = novoOk
			}
		}
		if !ok {
			return resultadoLogin{}, nil
		}
		if antiga || ArgonVelho(argonGuardado) {
			_ = b.migrarArgon(id, argon, GuardarSenha(senha))
		}
		return resultadoLogin{id: id, ok: true}, nil
	})
	return r.id, r.ok, err
}

// Login é sinônimo de ConferirSenha.
func (b *Banco) Login(nome, senha string) (int64, bool) {
	id, ok, err := b.ConferirSenha(nome, senha)
	if err != nil {
		return 0, false
	}
	return id, ok
}

// ContaPorNome devolve o id da conta com esse nome (tenta correspondência exata e, se diferente, NFC).
func (b *Banco) ContaPorNome(nome string) (int64, bool) {
	nomeNFC := norm.NFC.String(nome)
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	var id int64
	if nomeNFC == nome {
		q := `SELECT id FROM contas WHERE nome = ?`
		if b.pg {
			q = `SELECT id FROM contas WHERE LOWER(nome) = LOWER(?)`
		}
		if err := b.queryRow(q, nome).Scan(&id); err != nil {
			return 0, false
		}
		return id, true
	}
	q := `SELECT id FROM contas WHERE nome = ? OR nome = ? ORDER BY CASE WHEN nome = ? THEN 0 ELSE 1 END LIMIT 1`
	if b.pg {
		q = `SELECT id FROM contas WHERE LOWER(nome) = LOWER(?) OR LOWER(nome) = LOWER(?) ORDER BY CASE WHEN LOWER(nome) = LOWER(?) THEN 0 ELSE 1 END LIMIT 1`
	}
	if err := b.queryRow(q, nome, nomeNFC, nome).Scan(&id); err != nil {
		return 0, false
	}
	return id, true
}

// ContaPorNomeRapido busca o id da conta pelo nome no pool somente leitura (fora de m.mu).
func (b *Banco) ContaPorNomeRapido(nome string) (int64, bool) {
	q := `SELECT id FROM contas WHERE nome = ?`
	if b.pg {
		q = `SELECT id FROM contas WHERE LOWER(nome) = LOWER(?)`
	}
	var id int64
	var ok bool
	_ = b.comLeitura(func(db *sql.DB) error {
		if err := db.QueryRow(b.q(q), nome).Scan(&id); err == nil {
			ok = true
		}
		return nil
	})
	return id, ok
}

// NomeDaConta devolve o nome da conta.
func (b *Banco) NomeDaConta(id int64) (string, bool) {
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	var nome string
	if err := b.queryRow(`SELECT nome FROM contas WHERE id = ?`, id).Scan(&nome); err != nil {
		return "", false
	}
	return nome, true
}

// +======+ sessões +===========================================================

// CriarSessao cria uma sessão de 30 dias para a conta e devolve o token em
// claro (o banco só guarda o sha256 dele). Tokens vencidos são limpos aqui.
func (b *Banco) CriarSessao(conta int64) (string, error) {
	return b.CriarSessaoComMFA(conta, 0)
}

// CriarSessaoComMFA cria uma sessão de 30 dias registrando opcionalmente o instante (ms)
// em que o segundo fator foi verificado (mfaEm <= 0 grava NULL).
func (b *Banco) CriarSessaoComMFA(conta, mfaEm int64) (string, error) {
	return b.CriarSessaoDetalhada(conta, mfaEm, "", 0)
}

// guardarNoCache guarda no cache de autenticação algo lido do banco quando b.revogacoes valia versao.
// Se houve revogação desde então, a leitura pode ser de antes dela: a entrada sai, e a próxima consulta
// volta ao banco. Quem revoga apaga no banco, sobe o contador e só então limpa o cache; assim, ou a
// limpeza encontra esta entrada, ou a conferência daqui enxerga o contador novo.
func (b *Banco) guardarNoCache(cache *sync.Map, hash string, valor any, versao uint64) {
	if b.aposLerAcesso != nil {
		b.aposLerAcesso()
	}
	cache.Store(hash, valor)
	if b.revogacoes.Load() != versao {
		cache.Delete(hash)
	}
}

func (b *Banco) evictSessao(hash string) {
	b.revogacoes.Add(1)
	b.sessoesCache.Delete(hash)
	b.sessoesToque.Delete(hash)
}

func (b *Banco) lerSessaoAtiva(token string, now int64) (sessaoCacheEntry, bool) {
	if token == "" {
		return sessaoCacheEntry{}, false
	}
	hash := resumo(token)
	if v, ok := b.sessoesCache.Load(hash); ok {
		e := v.(sessaoCacheEntry)
		if e.expiraEm > now {
			return e, true
		}
		b.sessoesCache.Delete(hash)
		return sessaoCacheEntry{}, false
	}
	versao := b.revogacoes.Load()
	var conta, expira, mfaEm int64
	err := b.comLeitura(func(db *sql.DB) error {
		return db.QueryRowContext(context.Background(), b.q(`SELECT conta, expira, COALESCE(mfa_em, 0) FROM sessoes WHERE token = ? AND expira > ?`), hash, now).Scan(&conta, &expira, &mfaEm)
	})
	if err != nil {
		return sessaoCacheEntry{}, false
	}
	entry := sessaoCacheEntry{conta: conta, expiraEm: expira, mfaEm: mfaEm}
	b.guardarNoCache(&b.sessoesCache, hash, entry, versao)
	return entry, true
}

// ContaDaSessao devolve a conta do token, se a sessão existir e não estiver vencida.
// Usa cache em memória (sessoesCache) com fallback no pool somente leitura.
func (b *Banco) ContaDaSessao(token string) (int64, bool) {
	e, ok := b.lerSessaoAtiva(token, agora())
	if !ok {
		return 0, false
	}
	return e.conta, true
}

// MarcarSessaoMFA registra na sessão ativa o instante (ms) da última verificação de segundo fator.
func (b *Banco) MarcarSessaoMFA(token string, em int64) (bool, error) {
	if token == "" || em <= 0 {
		return false, nil
	}
	hash := resumo(token)
	now := agora()
	b.evictSessao(hash)
	travou := b.travaSQLite()
	res, err := b.exec(`UPDATE sessoes SET mfa_em = ? WHERE token = ? AND expira > ?`, em, hash, now)
	b.evictSessao(hash)
	b.destravaSQLite(travou)
	if err != nil {
		return false, fmt.Errorf("banco: marcar mfa na sessão: %w", err)
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// SessaoMFAEm devolve o instante (ms) da última confirmação MFA da sessão ativa.
func (b *Banco) SessaoMFAEm(token string) (int64, bool) {
	e, ok := b.lerSessaoAtiva(token, agora())
	if !ok || e.mfaEm <= 0 {
		return 0, false
	}
	return e.mfaEm, true
}

// SessaoMFARecente indica se a sessão passou por confirmação MFA dentro da janela informada (ex.: 5 min).
func (b *Banco) SessaoMFARecente(token string, agoraMs, janelaMs int64) bool {
	if janelaMs <= 0 {
		return false
	}
	e, ok := b.lerSessaoAtiva(token, agoraMs)
	if !ok || e.mfaEm <= 0 {
		return false
	}
	return agoraMs-e.mfaEm <= janelaMs && e.mfaEm <= agoraMs+60_000
}

// ContaDaSessaoRapida valida a sessão sem travar m.mu nem tocar no SQLite quando em cache.
func (b *Banco) ContaDaSessaoRapida(token string) (int64, bool) {
	return b.ContaDaSessao(token)
}

func (b *Banco) evictSessoesDaConta(conta int64) {
	b.revogacoes.Add(1)
	b.sessoesCache.Range(func(k, v any) bool {
		if e, ok := v.(sessaoCacheEntry); ok && e.conta == conta {
			b.sessoesCache.Delete(k)
			b.sessoesToque.Delete(k)
		}
		return true
	})
}

// EncerrarSessao apaga a sessão do token e a remove sincronamente do cache em memória.
func (b *Banco) EncerrarSessao(token string) error {
	hash := resumo(token)
	b.evictSessao(hash)
	travou := b.travaSQLite()
	_, err := b.exec(`DELETE FROM sessoes WHERE token = ?`, hash)
	b.evictSessao(hash)
	b.destravaSQLite(travou)
	return err
}

// EncerrarSessoesDaConta apaga todas as sessões de uma conta e limpa o cache em memória.
func (b *Banco) EncerrarSessoesDaConta(conta int64) error {
	b.evictSessoesDaConta(conta)
	travou := b.travaSQLite()
	_, err := b.exec(`DELETE FROM sessoes WHERE conta = ?`, conta)
	b.evictSessoesDaConta(conta)
	b.destravaSQLite(travou)
	return err
}

// AlterarSenha troca a senha da conta (respeitando a fila NaVez) e invalida
// sincronamente todas as sessões ativas.
func (b *Banco) AlterarSenha(conta int64, novaSenha string) error {
	s, err := NaVez(func() (senhasConta, error) {
		return b.gerarSenhas(novaSenha)
	})
	if err != nil {
		return err
	}
	b.evictSessoesDaConta(conta)
	err = b.Transacao(func() error {
		if b.pg {
			var existe int64
			_ = b.queryRow(`SELECT id FROM contas WHERE id = ? FOR UPDATE`, conta).Scan(&existe)
		}
		if _, err := b.exec(`UPDATE contas SET senha = ?, sal = ?, argon = ?, tem_senha = ? WHERE id = ?`, s.antiga, s.sal, s.argon, b.boolVal(true), conta); err != nil {
			return fmt.Errorf("banco: alterar senha: %w", err)
		}
		if _, err := b.exec(`DELETE FROM sessoes WHERE conta = ?`, conta); err != nil {
			return fmt.Errorf("banco: alterar senha: %w", err)
		}
		if _, err := b.exec(`DELETE FROM mfa_dispositivos WHERE conta = ?`, conta); err != nil {
			return fmt.Errorf("banco: alterar senha: %w", err)
		}
		if _, err := b.exec(`DELETE FROM tokens_recuperacao WHERE conta = ? AND usado_em IS NULL`, conta); err != nil {
			return fmt.Errorf("banco: alterar senha: %w", err)
		}
		return nil
	})
	b.evictSessoesDaConta(conta)
	return err
}

// RevogarAgentesDaConta remove a chave de agente (eco_) e todas as autorizações/tokens OAuth da conta,
// invalidando os caches em memória sincronamente.
func (b *Banco) RevogarAgentesDaConta(conta int64) error {
	b.evictChaveDaConta(conta)
	b.evictOAuthDaConta(conta)
	err := b.Transacao(func() error {
		if _, err := b.exec(`DELETE FROM chaves WHERE conta = ?`, conta); err != nil {
			return fmt.Errorf("banco: revogar agentes (chave): %w", err)
		}
		if _, err := b.exec(`DELETE FROM oauth_autorizacoes WHERE conta = ?`, conta); err != nil {
			return fmt.Errorf("banco: revogar agentes (oauth): %w", err)
		}
		return nil
	})
	b.evictChaveDaConta(conta)
	b.evictOAuthDaConta(conta)
	return err
}

// RemoverConta apaga a conta (e dados em cascata) e limpa sincronamente suas sessões,
// chave MCP e tokens OAuth em cache.
func (b *Banco) RemoverConta(conta int64) error {
	b.evictSessoesDaConta(conta)
	b.evictChaveDaConta(conta)
	b.evictOAuthDaConta(conta)
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	_, err := b.exec(`DELETE FROM contas WHERE id = ?`, conta)
	b.evictSessoesDaConta(conta)
	b.evictChaveDaConta(conta)
	b.evictOAuthDaConta(conta)
	return err
}

func (b *Banco) evictChaveDaConta(conta int64) {
	b.revogacoes.Add(1)
	b.chavesCache.Range(func(k, v any) bool {
		if id, ok := v.(int64); ok && id == conta {
			b.chavesCache.Delete(k)
		}
		return true
	})
}

func (b *Banco) evictOAuthDaAutorizacao(autorizacao int64) {
	b.revogacoes.Add(1)
	b.oauthAcessoCache.Range(func(k, v any) bool {
		if r, ok := v.(TokenOAuthRow); ok && r.Autorizacao == autorizacao {
			b.oauthAcessoCache.Delete(k)
		}
		return true
	})
}

func (b *Banco) evictOAuthDaConta(conta int64) {
	b.revogacoes.Add(1)
	b.oauthAcessoCache.Range(func(k, v any) bool {
		if r, ok := v.(TokenOAuthRow); ok && r.Conta == conta {
			b.oauthAcessoCache.Delete(k)
		}
		return true
	})
}

func (b *Banco) evictOAuthExpirados(agoraMs int64) {
	b.oauthAcessoCache.Range(func(k, v any) bool {
		if r, ok := v.(TokenOAuthRow); ok && r.Expira < agoraMs {
			b.oauthAcessoCache.Delete(k)
		}
		return true
	})
}

// +======+ chave do agente (uma por conta; gerar outra revoga a anterior) =====

// GerarChave cria (ou substitui) a chave de agente da conta e devolve a chave
// em claro, no formato "eco_<base64url>". O banco guarda só o sha256.
func (b *Banco) GerarChave(conta int64) (string, error) {
	sufixo, err := tokenAleatorio(24)
	if err != nil {
		return "", err
	}
	chave := "eco_" + sufixo
	hash := resumo(chave)
	b.evictChaveDaConta(conta)
	travou := b.travaSQLite()
	_, err = b.exec(`INSERT INTO chaves (conta, chave, criado) VALUES (?, ?, ?)
		ON CONFLICT (conta) DO UPDATE SET chave = excluded.chave, criado = excluded.criado`,
		conta, hash, agora())
	b.destravaSQLite(travou)
	if err != nil {
		b.evictChaveDaConta(conta)
		return "", fmt.Errorf("banco: gerar chave: %w", err)
	}
	// A chave nova entra no cache só no primeiro uso, lida do banco: guardar aqui deixaria valendo a chave
	// que perdeu, se duas gerações da mesma conta se cruzassem.
	b.evictChaveDaConta(conta)
	return chave, nil
}

// RevogarChave apaga a chave de agente da conta.
func (b *Banco) RevogarChave(conta int64) error {
	b.evictChaveDaConta(conta)
	travou := b.travaSQLite()
	_, err := b.exec(`DELETE FROM chaves WHERE conta = ?`, conta)
	b.destravaSQLite(travou)
	b.evictChaveDaConta(conta)
	return err
}

// TemChave diz se a conta tem chave de agente.
func (b *Banco) TemChave(conta int64) bool {
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	var um int
	if err := b.queryRow(`SELECT 1 FROM chaves WHERE conta = ?`, conta).Scan(&um); err != nil {
		return false
	}
	return true
}

// TemChaveRapido consulta no pool somente leitura se a conta tem chave de agente (fora de m.mu).
func (b *Banco) TemChaveRapido(conta int64) bool {
	var tem bool
	_ = b.comLeitura(func(db *sql.DB) error {
		var um int
		if err := db.QueryRow(b.q(`SELECT 1 FROM chaves WHERE conta = ?`), conta).Scan(&um); err == nil {
			tem = true
		}
		return nil
	})
	return tem
}

// ContaDaChave devolve a conta dona da chave, se existir.
// Usa cache em memória (chavesCache) com fallback no pool somente leitura.
func (b *Banco) ContaDaChave(chave string) (int64, bool) {
	if chave == "" {
		return 0, false
	}
	hash := resumo(chave)
	if v, ok := b.chavesCache.Load(hash); ok {
		return v.(int64), true
	}
	versao := b.revogacoes.Load()
	var conta int64
	err := b.comLeitura(func(db *sql.DB) error {
		return db.QueryRowContext(context.Background(), b.q(`SELECT conta FROM chaves WHERE chave = ?`), hash).Scan(&conta)
	})
	if err != nil {
		return 0, false
	}
	b.guardarNoCache(&b.chavesCache, hash, conta, versao)
	return conta, true
}

// +======+ OAuth: os tokens ficam só como hash ================================

// ClienteOAuth guarda os dados de um aplicativo registrado por OAuth.
type ClienteOAuth struct {
	ID        string   `json:"id"`
	Nome      string   `json:"nome"`
	Redirects []string `json:"redirects"`
}

// AutorizacaoOAuth é uma ligação ativa entre uma conta e um aplicativo OAuth.
type AutorizacaoOAuth struct {
	ID      int64  `json:"id"`
	Nome    string `json:"nome"`
	Escopos string `json:"escopos"`
	Criado  int64  `json:"criado"`
}

// TokenOAuthRow é o registro de um token de acesso ou renovação no banco.
type TokenOAuthRow struct {
	Autorizacao       int64
	AutorizacaoCriada int64
	Escopos           string
	Expira            int64
	Usado             int
	Conta             int64
	Cliente           string
	Recurso           string
}

// CriarClienteOAuth registra um aplicativo público se não atingir o teto de 20.000.
func (b *Banco) CriarClienteOAuth(id, nome string, redirects []string, agoraMs int64) bool {
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	var n int
	if err := b.queryRow(`SELECT COUNT(*) FROM oauth_clientes`).Scan(&n); err != nil || n >= 20_000 {
		return false
	}
	raw, err := json.Marshal(redirects)
	if err != nil {
		return false
	}
	_, err = b.exec(`INSERT INTO oauth_clientes (id, nome, redirects, usado) VALUES (?, ?, ?, ?)`, id, nome, string(raw), agoraMs)
	return err == nil
}

// ClienteOAuth busca um cliente registrado pelo id.
func (b *Banco) ClienteOAuth(id string) (*ClienteOAuth, bool) {
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	var c ClienteOAuth
	var raw string
	if err := b.queryRow(`SELECT id, nome, redirects FROM oauth_clientes WHERE id = ?`, id).Scan(&c.ID, &c.Nome, &raw); err != nil {
		return nil, false
	}
	if err := json.Unmarshal([]byte(raw), &c.Redirects); err != nil {
		return nil, false
	}
	return &c, true
}

// Em oauth_clientes, usado quer dizer "guardar a partir de": LimparOAuth apaga o
// aplicativo sem autorização um dia depois dessa data. Quem já teve autorização a
// recebe folgaClienteMs à frente, para ainda conseguir reconectar depois de perdê-la.
const folgaClienteMs = 90 * msPorDia

// CriarAutorizacao cria uma nova autorização para a conta e adia a limpeza do aplicativo.
func (b *Banco) CriarAutorizacao(conta int64, cliente, escopos, recurso string, agoraMs int64) (int64, error) {
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	if _, err := b.exec(`UPDATE oauth_clientes SET usado = ? WHERE id = ?`, agoraMs+folgaClienteMs, cliente); err != nil {
		return 0, err
	}
	return b.inserirRetornandoID(`INSERT INTO oauth_autorizacoes (conta, cliente, escopos, recurso, criado) VALUES (?, ?, ?, ?, ?)`,
		conta, cliente, escopos, recurso, agoraMs)
}

// ApagarAutorizacao remove a autorização (e seus tokens em cascata) e devolve a conta afetada.
func (b *Banco) ApagarAutorizacao(id int64) (int64, bool) {
	b.evictOAuthDaAutorizacao(id)
	travou := b.travaSQLite()
	var conta int64
	err := b.queryRow(`DELETE FROM oauth_autorizacoes WHERE id = ? RETURNING conta`, id).Scan(&conta)
	b.destravaSQLite(travou)
	b.evictOAuthDaAutorizacao(id)
	if err != nil {
		return 0, false
	}
	return conta, true
}

// Autorizacoes lista as autorizações ativas de uma conta.
func (b *Banco) Autorizacoes(conta int64) []AutorizacaoOAuth {
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	linhas, err := b.query(`SELECT a.id, c.nome, a.escopos, a.criado FROM oauth_autorizacoes a JOIN oauth_clientes c ON c.id = a.cliente WHERE a.conta = ? ORDER BY a.id DESC`, conta)
	if err != nil {
		return []AutorizacaoOAuth{}
	}
	defer linhas.Close()
	out := []AutorizacaoOAuth{}
	for linhas.Next() {
		var a AutorizacaoOAuth
		if err := linhas.Scan(&a.ID, &a.Nome, &a.Escopos, &a.Criado); err == nil {
			out = append(out, a)
		}
	}
	return out
}

// GuardarTokenOAuth salva o hash de um token de acesso ou renovação.
func (b *Banco) GuardarTokenOAuth(token, tipo string, autorizacao int64, escopos string, expira int64) error {
	hash := resumo(token)
	travou := b.travaSQLite()
	_, err := b.exec(`INSERT INTO oauth_tokens (token, tipo, autorizacao, escopos, expira) VALUES (?, ?, ?, ?, ?)`,
		hash, tipo, autorizacao, escopos, expira)
	b.destravaSQLite(travou)
	if ehErroFK(err) {
		return ErrAutorizacaoInvalida
	}
	return err
}

// TokenOAuth busca um token de acesso ou renovação pelo valor em claro.
// Tokens de acesso usam cache em memória (oauthAcessoCache) com fallback no pool somente leitura;
// tokens de renovação sempre consultam o banco principal por causa do estado atômico "usado".
func (b *Banco) TokenOAuth(token, tipo string) (*TokenOAuthRow, bool) {
	if token == "" {
		return nil, false
	}
	hash := resumo(token)
	if tipo == "acesso" {
		if v, ok := b.oauthAcessoCache.Load(hash); ok {
			r := v.(TokenOAuthRow)
			return &r, true
		}
		versao := b.revogacoes.Load()
		var r TokenOAuthRow
		err := b.comLeitura(func(db *sql.DB) error {
			return db.QueryRowContext(context.Background(), b.q(`SELECT t.autorizacao, a.criado, t.escopos, t.expira, t.usado, a.conta, a.cliente, a.recurso FROM oauth_tokens t JOIN oauth_autorizacoes a ON a.id = t.autorizacao WHERE t.token = ? AND t.tipo = ?`),
				hash, tipo).Scan(&r.Autorizacao, &r.AutorizacaoCriada, &r.Escopos, &r.Expira, &r.Usado, &r.Conta, &r.Cliente, &r.Recurso)
		})
		if err != nil {
			return nil, false
		}
		b.guardarNoCache(&b.oauthAcessoCache, hash, r, versao)
		cp := r
		return &cp, true
	}
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	var r TokenOAuthRow
	err := b.queryRow(`SELECT t.autorizacao, a.criado, t.escopos, t.expira, t.usado, a.conta, a.cliente, a.recurso FROM oauth_tokens t JOIN oauth_autorizacoes a ON a.id = t.autorizacao WHERE t.token = ? AND t.tipo = ?`,
		hash, tipo).Scan(&r.Autorizacao, &r.AutorizacaoCriada, &r.Escopos, &r.Expira, &r.Usado, &r.Conta, &r.Cliente, &r.Recurso)
	if err != nil {
		return nil, false
	}
	return &r, true
}

// GastarTokenOAuth marca um refresh token como já utilizado de forma atômica.
// Devolve true somente quando este chamado consumiu o token pela primeira vez.
func (b *Banco) GastarTokenOAuth(token string) (bool, error) {
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	res, err := b.exec(`UPDATE oauth_tokens SET usado = 1 WHERE token = ? AND tipo = 'renovacao' AND usado = 0`, resumo(token))
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n == 1, nil
}

func (b *Banco) evictSessoesExpiradas(agoraMs int64) {
	b.sessoesCache.Range(func(k, v any) bool {
		if e, ok := v.(sessaoCacheEntry); ok && e.expiraEm <= agoraMs {
			b.sessoesCache.Delete(k)
		}
		return true
	})
}

// LimparOAuth apaga tokens vencidos, autorizações órfãs e clientes sem autorização há mais de 24 h.
func (b *Banco) LimparOAuth(agoraMs int64) {
	b.evictOAuthExpirados(agoraMs)
	b.evictSessoesExpiradas(agoraMs)
	travou := b.travaSQLite()
	// Renova o prazo de quem está conectado (inclusive os anteriores a esta regra); uma vez por dia basta.
	_, _ = b.exec(`UPDATE oauth_clientes SET usado = ? WHERE id IN (SELECT cliente FROM oauth_autorizacoes) AND usado < ?`,
		agoraMs+folgaClienteMs, agoraMs+folgaClienteMs-msPorDia)
	_, _ = b.exec(`DELETE FROM oauth_tokens WHERE expira < ?`, agoraMs)
	_, _ = b.exec(`DELETE FROM oauth_autorizacoes WHERE criado < ? AND id NOT IN (SELECT autorizacao FROM oauth_tokens)`, agoraMs-60_000)
	_, _ = b.exec(`DELETE FROM oauth_clientes WHERE usado < ? AND id NOT IN (SELECT cliente FROM oauth_autorizacoes)`, agoraMs-msPorDia)
	b.destravaSQLite(travou)
	b.evictOAuthExpirados(agoraMs)
}

// +======+ personagens +=======================================================

// Carregar lê o personagem guardado e faz json.Unmarshal em destino (um
// ponteiro). Devolve false se não há personagem, se destino é nil e veio algo,
// ou se o JSON não decodifica. Com destino nil, devolve true só para dizer que
// existe.
func (b *Banco) Carregar(id int64, destino any) bool {
	var dados string
	if err := b.queryRow(`SELECT dados FROM personagens WHERE id = ?`, id).Scan(&dados); err != nil {
		return false
	}
	if destino == nil {
		return true
	}
	return json.Unmarshal([]byte(dados), destino) == nil
}

// CarregarPersonagem lê a ficha guardada. (nil, nil) é só para quem não tem
// ficha; se ela existe e não dá para ler, devolve erro. Quem chama nunca pode
// tratar esse erro como "personagem novo": gravaria por cima do antigo.
func (b *Banco) CarregarPersonagem(id int64) (*DadosPersonagem, error) {
	var dados string
	err := b.queryRow(`SELECT dados FROM personagens WHERE id = ?`, id).Scan(&dados)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("banco: carregar personagem %d: %w", id, err)
	}
	var d *DadosPersonagem
	if err := json.Unmarshal([]byte(dados), &d); err != nil {
		return nil, fmt.Errorf("banco: ficha do personagem %d ilegível: %w", id, err)
	}
	return d, nil
}

// CarregarPersonagemRapido lê e desserializa a ficha no pool somente leitura (fora de m.mu).
func (b *Banco) CarregarPersonagemRapido(id int64) (*DadosPersonagem, error) {
	var dados string
	var naoAchou bool
	err := b.comLeitura(func(db *sql.DB) error {
		e := db.QueryRow(b.q(`SELECT dados FROM personagens WHERE id = ?`), id).Scan(&dados)
		if errors.Is(e, sql.ErrNoRows) {
			naoAchou = true
			return nil
		}
		return e
	})
	if err != nil {
		return nil, fmt.Errorf("banco: carregar personagem %d: %w", id, err)
	}
	if naoAchou {
		return nil, nil
	}
	var d *DadosPersonagem
	if err := json.Unmarshal([]byte(dados), &d); err != nil {
		return nil, fmt.Errorf("banco: ficha do personagem %d ilegível: %w", id, err)
	}
	return d, nil
}

type resumoRankingHistoria struct {
	Abates map[string]int `json:"abates,omitempty"`
}

type resumoRankingJSON struct {
	ID         int64                  `json:"id"`
	Nome       string                 `json:"nome"`
	XP         map[Pericia]int        `json:"xp,omitempty"`
	XpModo     XpPorModo              `json:"xpModo,omitempty"`
	Historia   *resumoRankingHistoria `json:"historia,omitempty"`
	SomaNiveis int                    `json:"somaNiveis"`
}

func filtrarAbatesChefe(abates map[string]int) *resumoRankingHistoria {
	if len(abates) == 0 {
		return nil
	}
	var filtrado map[string]int
	for _, chefe := range CHEFES {
		if n := abates[chefe]; n > 0 {
			if filtrado == nil {
				filtrado = make(map[string]int, len(CHEFES))
			}
			filtrado[chefe] = n
		}
	}
	if filtrado == nil {
		return nil
	}
	return &resumoRankingHistoria{Abates: filtrado}
}

func extrairResumoRanking(id int64, dados any, texto []byte) (string, int, string, bool) {
	return extrairResumoRankingNaCurva(id, dados, texto, int(curva.Load()))
}

func extrairResumoRankingNaCurva(id int64, dados any, texto []byte, curvaID int) (string, int, string, bool) {
	var r resumoRankingJSON
	switch d := dados.(type) {
	case *DadosPersonagem:
		if d == nil {
			return "", 0, "", false
		}
		r.ID = d.ID
		if r.ID == 0 {
			r.ID = id
		}
		r.Nome = d.Nome
		r.XP = d.XP
		r.XpModo = d.XpModo
		if d.Historia != nil {
			r.Historia = filtrarAbatesChefe(d.Historia.Abates)
		}
	case DadosPersonagem:
		r.ID = d.ID
		if r.ID == 0 {
			r.ID = id
		}
		r.Nome = d.Nome
		r.XP = d.XP
		r.XpModo = d.XpModo
		if d.Historia != nil {
			r.Historia = filtrarAbatesChefe(d.Historia.Abates)
		}
	default:
		var bruto struct {
			ID       int64           `json:"id"`
			Nome     string          `json:"nome"`
			XP       map[Pericia]int `json:"xp"`
			XpModo   XpPorModo       `json:"xpModo"`
			Historia *struct {
				Abates map[string]int `json:"abates"`
			} `json:"historia"`
		}
		if err := json.Unmarshal(texto, &bruto); err != nil {
			return "", 0, "", false
		}
		r.ID = bruto.ID
		if r.ID == 0 {
			r.ID = id
		}
		r.Nome = bruto.Nome
		r.XP = bruto.XP
		r.XpModo = bruto.XpModo
		if bruto.Historia != nil {
			r.Historia = filtrarAbatesChefe(bruto.Historia.Abates)
		}
	}
	r.SomaNiveis = somaDosNiveisNaCurva(r.XP, curvaID)
	b, err := json.Marshal(r)
	if err != nil {
		return "", 0, "", false
	}
	return r.Nome, r.SomaNiveis, string(b), true
}

type itemLoteBanco struct {
	id         int64
	texto      string
	planoAtivo bool
	nome       string
	soma       int
	compacto   string
	okResumo   bool
}

func (b *Banco) setAntesSalvar(fn func(id int64) error) {
	b.mu.Lock()
	b.antesSalvarFn = fn
	b.mu.Unlock()
}

func (b *Banco) chamarAntesSalvar(id int64) error {
	b.mu.Lock()
	fn := b.antesSalvarFn
	b.mu.Unlock()
	if fn != nil {
		return fn(id)
	}
	return nil
}

// Salvar grava o personagem (id e o objeto inteiro em JSON), atualiza plano_ativo e
// ranking_resumo atomicamente na mesma transação e conta o tempo gasto na gravação.
func (b *Banco) Salvar(id int64, dados any) error {
	if err := b.chamarAntesSalvar(id); err != nil {
		return err
	}
	texto, err := json.Marshal(dados)
	if err != nil {
		return fmt.Errorf("banco: salvar personagem %d: %w", id, err)
	}
	nome, soma, compacto, okResumo := extrairResumoRanking(id, dados, texto)
	planoAtivo := extrairPlanoAtivo(dados, texto)
	now := agora()
	seq := b.ProxSeqGravacao()
	return b.Transacao(func() error {
		if seq > 0 && b.gravAtual(id) > seq {
			return nil
		}
		if _, err := b.exec(`INSERT INTO personagens (id, dados, salvo, plano_ativo) VALUES (?, ?, ?, ?)
			ON CONFLICT (id) DO UPDATE SET dados = excluded.dados, salvo = excluded.salvo, plano_ativo = excluded.plano_ativo`,
			id, string(texto), now, b.boolVal(planoAtivo)); err != nil {
			return fmt.Errorf("banco: salvar personagem %d: %w", id, err)
		}
		if okResumo {
			if _, err := b.exec(`INSERT INTO ranking_resumo (conta, nome, soma_niveis, dados_ranking, salvo) VALUES (?, ?, ?, ?, ?)
				ON CONFLICT (conta) DO UPDATE SET nome = excluded.nome, soma_niveis = excluded.soma_niveis, dados_ranking = excluded.dados_ranking, salvo = excluded.salvo`,
				id, nome, soma, compacto, now); err != nil {
				return fmt.Errorf("banco: salvar ranking_resumo %d: %w", id, err)
			}
		}
		b.marcarGravacao(id, seq)
		return nil
	})
}

// SalvarPersonagem grava um DadosPersonagem e atualiza plano_ativo e ranking_resumo atomicamente.
func (b *Banco) SalvarPersonagem(id int64, d *DadosPersonagem) error {
	return b.Salvar(id, d)
}

// SalvarLote grava vários personagens e atualiza plano_ativo e ranking_resumo numa única transação.
func (b *Banco) SalvarLote(lista []*DadosPersonagem) error {
	return b.SalvarLoteComSeq(lista, b.ProxSeqGravacao())
}

// SalvarLoteComSeq grava um lote ignorando entradas ultrapassadas por gravações mais recentes (seq maior).
// No PostgreSQL usa SET LOCAL synchronous_commit = off e multi-row UPSERT em blocos de 200 linhas.
func (b *Banco) SalvarLoteComSeq(lista []*DadosPersonagem, seq uint64) error {
	if len(lista) == 0 {
		return nil
	}
	// Deduplica por ID mantendo a entrada mais recente (obrigatório para multi-row ON CONFLICT no PG).
	posPorID := make(map[int64]int, len(lista))
	unicos := make([]*DadosPersonagem, 0, len(lista))
	for _, d := range lista {
		if d == nil {
			continue
		}
		if idx, ok := posPorID[d.ID]; ok {
			unicos[idx] = d
		} else {
			posPorID[d.ID] = len(unicos)
			unicos = append(unicos, d)
		}
	}
	itens := make([]itemLoteBanco, 0, len(unicos))
	for _, d := range unicos {
		if err := b.chamarAntesSalvar(d.ID); err != nil {
			return err
		}
		texto, err := json.Marshal(d)
		if err != nil {
			return fmt.Errorf("banco: salvar lote %d: %w", d.ID, err)
		}
		nome, soma, compacto, okResumo := extrairResumoRanking(d.ID, d, texto)
		itens = append(itens, itemLoteBanco{
			id: d.ID, texto: string(texto), planoAtivo: d.Plano != nil,
			nome: nome, soma: soma, compacto: compacto, okResumo: okResumo,
		})
	}
	if len(itens) == 0 {
		return nil
	}
	now := agora()
	return b.Transacao(func() error {
		filtrados := itens
		if seq > 0 && (len(b.gravPorID) > 0 || len(b.txGravPend) > 0) {
			filtrados = make([]itemLoteBanco, 0, len(itens))
			for _, it := range itens {
				if b.gravAtual(it.id) > seq {
					continue
				}
				filtrados = append(filtrados, it)
			}
		}
		if len(filtrados) == 0 {
			return nil
		}
		ctx := context.Background()
		if b.pg {
			if err := b.salvarLotePostgres(ctx, filtrados, now); err != nil {
				return err
			}
			for _, it := range filtrados {
				b.marcarGravacao(it.id, seq)
			}
			return nil
		}
		stmtP, err := b.prepare(ctx, `INSERT INTO personagens (id, dados, salvo, plano_ativo) VALUES (?, ?, ?, ?)
			ON CONFLICT (id) DO UPDATE SET dados = excluded.dados, salvo = excluded.salvo, plano_ativo = excluded.plano_ativo`)
		if err != nil {
			return err
		}
		defer stmtP.Close()
		stmtR, err := b.prepare(ctx, `INSERT INTO ranking_resumo (conta, nome, soma_niveis, dados_ranking, salvo) VALUES (?, ?, ?, ?, ?)
			ON CONFLICT (conta) DO UPDATE SET nome = excluded.nome, soma_niveis = excluded.soma_niveis, dados_ranking = excluded.dados_ranking, salvo = excluded.salvo`)
		if err != nil {
			return err
		}
		defer stmtR.Close()
		for _, it := range filtrados {
			if _, err := stmtP.ExecContext(ctx, it.id, it.texto, now, b.boolVal(it.planoAtivo)); err != nil {
				return fmt.Errorf("banco: salvar lote personagem %d: %w", it.id, err)
			}
			if it.okResumo {
				if _, err := stmtR.ExecContext(ctx, it.id, it.nome, it.soma, it.compacto, now); err != nil {
					return fmt.Errorf("banco: salvar lote ranking %d: %w", it.id, err)
				}
			}
			b.marcarGravacao(it.id, seq)
		}
		return nil
	})
}

// ComPlanoAtivo devolve os ids dos personagens com plano ativo usando o índice parcial idx_personagens_plano_ativo.
func (b *Banco) ComPlanoAtivo() ([]int64, error) {
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	q := `SELECT id FROM personagens WHERE plano_ativo = 1`
	if b.pg {
		q = `SELECT id FROM personagens WHERE plano_ativo = TRUE`
	}
	linhas, err := b.query(q)
	if err != nil {
		return nil, fmt.Errorf("banco: plano ativo: %w", err)
	}
	defer linhas.Close()
	ids := []int64{}
	for linhas.Next() {
		var id int64
		if err := linhas.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, linhas.Err()
}

// Ranking devolve todos os personagens com resumo compacto de ranking (lido de ranking_resumo via pool RO).
func (b *Banco) Ranking() ([]EntradaRanking, error) {
	entradas := []EntradaRanking{}
	err := b.comLeitura(func(db *sql.DB) error {
		linhas, err := db.QueryContext(context.Background(), `SELECT nome, dados_ranking FROM ranking_resumo ORDER BY soma_niveis DESC, conta ASC`)
		if err != nil {
			return fmt.Errorf("banco: ranking: %w", err)
		}
		defer linhas.Close()
		for linhas.Next() {
			var nome, dados string
			if err := linhas.Scan(&nome, &dados); err != nil {
				return err
			}
			entradas = append(entradas, EntradaRanking{Nome: nome, Dados: json.RawMessage(dados)})
		}
		return linhas.Err()
	})
	return entradas, err
}

// RankingResumo lê diretamente a tabela denormalizada ranking_resumo via pool RO,
// evitando desserializar o JSON completo de 11 KB da tabela personagens.
func (b *Banco) RankingResumo() ([]Concorrente, error) {
	lista := []Concorrente{}
	err := b.comLeitura(func(db *sql.DB) error {
		linhas, err := db.QueryContext(context.Background(), `SELECT conta, nome, dados_ranking FROM ranking_resumo WHERE conta NOT IN (SELECT id FROM contas WHERE apagar_em IS NOT NULL) ORDER BY soma_niveis DESC, conta ASC`)
		if err != nil {
			return fmt.Errorf("banco: ranking_resumo: %w", err)
		}
		defer linhas.Close()
		for linhas.Next() {
			var conta int64
			var nome, raw string
			if err := linhas.Scan(&conta, &nome, &raw); err != nil {
				return err
			}
			var r resumoRankingJSON
			if err := json.Unmarshal([]byte(raw), &r); err != nil {
				continue
			}
			c := Concorrente{
				ID:     conta,
				Nome:   nome,
				XP:     r.XP,
				XpModo: r.XpModo,
			}
			if r.Nome != "" {
				c.Nome = r.Nome
			}
			if r.Historia != nil && len(r.Historia.Abates) > 0 {
				c.Historia = &HistoriaDeVida{Balanco: Balanco{Abates: r.Historia.Abates}}
			}
			lista = append(lista, c)
		}
		return linhas.Err()
	})
	return lista, err
}

// ConcorrentesRapido é um atalho para RankingResumo (sem duplo unmarshal e fora de m.mu).
func (b *Banco) ConcorrentesRapido() ([]Concorrente, error) {
	return b.RankingResumo()
}

// ContagemFeitos lê conquistas, nomes e contas ativas (usando idx_personagens_salvo) pelo pool RO.
func (b *Banco) ContagemFeitos(desde int64, moradores map[int64]bool) (todos []Desbloqueio, nomes map[int64]string, ativos int, porId map[string]int, err error) {
	nomes = map[int64]string{}
	porId = map[string]int{}
	err = b.comLeitura(func(db *sql.DB) error {
		ctx := context.Background()
		if rows, qErr := db.QueryContext(ctx, `SELECT conta, id, em, modo FROM conquistas WHERE conta NOT IN (SELECT id FROM contas WHERE apagar_em IS NOT NULL)`); qErr == nil {
			for rows.Next() {
				var d Desbloqueio
				var modo string
				if err := rows.Scan(&d.Conta, &d.ID, &d.Em, &modo); err != nil {
					continue
				}
				if moradores[d.Conta] {
					continue
				}
				d.Modo = ModoConquista(modo)
				todos = append(todos, d)
			}
			rows.Close()
		}
		if rows, qErr := db.QueryContext(ctx, `SELECT id, nome FROM contas`); qErr == nil {
			for rows.Next() {
				var id int64
				var nome string
				if err := rows.Scan(&id, &nome); err == nil {
					nomes[id] = nome
				}
			}
			rows.Close()
		}
		ativosMap := map[int64]bool{}
		if rows, qErr := db.QueryContext(ctx, b.q(`SELECT id FROM personagens WHERE salvo > ?`), desde); qErr == nil {
			for rows.Next() {
				var id int64
				if err := rows.Scan(&id); err == nil && !moradores[id] {
					ativosMap[id] = true
				}
			}
			rows.Close()
		}
		ativos = len(ativosMap)
		for _, l := range todos {
			if ativosMap[l.Conta] {
				porId[l.ID]++
			}
		}
		return nil
	})
	return todos, nomes, ativos, porId, err
}

// +======+ mercado ============================================================

// colunasOferta são as colunas lidas em toda consulta de ofertas; o JOIN com
// contas dá o nome do dono.
const colunasOferta = `o.id, o.lado, o.vendedor AS dono, c.nome AS dono_nome, o.item, o.quantidade, o.preco, o.criado, o.vence`

type scanner interface {
	Scan(dest ...any) error
}

func lerOferta(s scanner) (Oferta, error) {
	var o Oferta
	var lado string
	err := s.Scan(&o.ID, &lado, &o.Dono, &o.DonoNome, &o.Item, &o.Quantidade, &o.Preco, &o.Em, &o.Vence)
	o.Lado = Lado(lado)
	return o, err
}

func (b *Banco) lerOfertas(query string, args ...any) ([]Oferta, error) {
	linhas, err := b.query(query, args...)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	ofertas := []Oferta{}
	for linhas.Next() {
		o, err := lerOferta(linhas)
		if err != nil {
			return nil, err
		}
		ofertas = append(ofertas, o)
	}
	return ofertas, linhas.Err()
}

func agoraOfertas(agora []int64) int64 {
	if len(agora) > 0 {
		return agora[0]
	}
	return time.Now().UnixMilli()
}

// Ofertas devolve as melhores ofertas ativas (vence > agora) de cada item, dos dois lados:
// vendas da mais barata, encomendas da que paga mais. item vazio traz todos os itens; porLado <= 0 usa 8.
func (b *Banco) Ofertas(item string, porLado int, agora ...int64) ([]Oferta, error) {
	if porLado <= 0 {
		porLado = 8
	}
	now := agoraOfertas(agora)
	var ofertas []Oferta
	var err error
	if item == "" {
		ofertas, err = b.lerOfertas(`SELECT id, lado, dono, dono_nome, item, quantidade, preco, criado, vence FROM (
			SELECT `+colunasOferta+`, ROW_NUMBER() OVER (PARTITION BY o.item, o.lado ORDER BY CASE o.lado WHEN 'venda' THEN o.preco ELSE -o.preco END, o.id) AS ordem
			FROM ofertas o JOIN contas c ON c.id = o.vendedor WHERE o.vence > ?) AS sub
		WHERE ordem <= ? ORDER BY item, lado DESC, ordem`, now, porLado)
	} else {
		ofertas, err = b.lerOfertas(`SELECT id, lado, dono, dono_nome, item, quantidade, preco, criado, vence FROM (
			SELECT `+colunasOferta+`, ROW_NUMBER() OVER (PARTITION BY o.item, o.lado ORDER BY CASE o.lado WHEN 'venda' THEN o.preco ELSE -o.preco END, o.id) AS ordem
			FROM ofertas o JOIN contas c ON c.id = o.vendedor WHERE o.item = ? AND o.vence > ?) AS sub
		WHERE ordem <= ? ORDER BY item, lado DESC, ordem`, item, now, porLado)
	}
	if err != nil {
		return nil, fmt.Errorf("banco: ofertas: %w", err)
	}
	return ofertas, nil
}

// OfertasRapido devolve as melhores ofertas ativas usando o pool somente leitura (fora de m.mu).
func (b *Banco) OfertasRapido(item string, porLado int, agora ...int64) ([]Oferta, error) {
	if porLado <= 0 {
		porLado = 8
	}
	now := agoraOfertas(agora)
	var out []Oferta
	err := b.comLeitura(func(db *sql.DB) error {
		var rows *sql.Rows
		var err error
		if item == "" {
			rows, err = db.QueryContext(context.Background(), b.q(`SELECT id, lado, dono, dono_nome, item, quantidade, preco, criado, vence FROM (
				SELECT `+colunasOferta+`, ROW_NUMBER() OVER (PARTITION BY o.item, o.lado ORDER BY CASE o.lado WHEN 'venda' THEN o.preco ELSE -o.preco END, o.id) AS ordem
				FROM ofertas o JOIN contas c ON c.id = o.vendedor WHERE o.vence > ?) AS sub
			WHERE ordem <= ? ORDER BY item, lado DESC, ordem`), now, porLado)
		} else {
			rows, err = db.QueryContext(context.Background(), b.q(`SELECT id, lado, dono, dono_nome, item, quantidade, preco, criado, vence FROM (
				SELECT `+colunasOferta+`, ROW_NUMBER() OVER (PARTITION BY o.item, o.lado ORDER BY CASE o.lado WHEN 'venda' THEN o.preco ELSE -o.preco END, o.id) AS ordem
				FROM ofertas o JOIN contas c ON c.id = o.vendedor WHERE o.item = ? AND o.vence > ?) AS sub
			WHERE ordem <= ? ORDER BY item, lado DESC, ordem`), item, now, porLado)
		}
		if err != nil {
			return err
		}
		defer rows.Close()
		out = []Oferta{}
		for rows.Next() {
			o, err := lerOferta(rows)
			if err != nil {
				return err
			}
			out = append(out, o)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("banco: ofertas: %w", err)
	}
	return out, nil
}

// Oferta devolve uma oferta pelo id.
func (b *Banco) Oferta(id int64) (Oferta, bool) {
	o, err := lerOferta(b.queryRow(`SELECT `+colunasOferta+` FROM ofertas o JOIN contas c ON c.id = o.vendedor WHERE o.id = ?`, id))
	if err != nil {
		return Oferta{}, false
	}
	return o, true
}

// OfertasDe devolve todas as ofertas abertas por uma conta, por id.
func (b *Banco) OfertasDe(conta int64) ([]Oferta, error) {
	ofertas, err := b.lerOfertas(`SELECT `+colunasOferta+` FROM ofertas o JOIN contas c ON c.id = o.vendedor WHERE o.vendedor = ? ORDER BY o.id`, conta)
	if err != nil {
		return nil, fmt.Errorf("banco: ofertas de %d: %w", conta, err)
	}
	return ofertas, nil
}

// OfertasDeRapido devolve as ofertas abertas por uma conta usando o pool somente leitura (fora de m.mu).
func (b *Banco) OfertasDeRapido(conta int64) ([]Oferta, error) {
	var out []Oferta
	err := b.comLeitura(func(db *sql.DB) error {
		rows, err := db.QueryContext(context.Background(), b.q(`SELECT `+colunasOferta+` FROM ofertas o JOIN contas c ON c.id = o.vendedor WHERE o.vendedor = ? ORDER BY o.id`), conta)
		if err != nil {
			return err
		}
		defer rows.Close()
		out = []Oferta{}
		for rows.Next() {
			o, err := lerOferta(rows)
			if err != nil {
				return err
			}
			out = append(out, o)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("banco: ofertas de %d: %w", conta, err)
	}
	return out, nil
}

// Vencidas devolve as ofertas cujo prazo já passou (vence <= agora).
func (b *Banco) Vencidas(agora int64) ([]Oferta, error) {
	ofertas, err := b.lerOfertas(`SELECT `+colunasOferta+` FROM ofertas o JOIN contas c ON c.id = o.vendedor WHERE o.vence <= ?`, agora)
	if err != nil {
		return nil, fmt.Errorf("banco: vencidas: %w", err)
	}
	return ofertas, nil
}

// Contrapartes devolve com quem dá para fechar agora (ignorando vencidas), do melhor preço para o
// pior e, no empate, de quem chegou primeiro. lado é o lado de quem consulta
// (quem anuncia venda enxerga as encomendas que pagam >= preco; quem encomenda
// enxerga as vendas que pedem <= preco); menos é a conta que fica de fora.
func (b *Banco) Contrapartes(lado Lado, item string, preco, menos int64, agora ...int64) ([]Oferta, error) {
	if !ladoValido(lado) {
		return nil, fmt.Errorf("banco: lado inválido %q", lado)
	}
	now := agoraOfertas(agora)
	var query string
	if lado == LadoVenda {
		query = `SELECT ` + colunasOferta + ` FROM ofertas o JOIN contas c ON c.id = o.vendedor
			WHERE o.item = ? AND o.vendedor <> ? AND o.lado = 'compra' AND o.preco >= ? AND o.vence > ? ORDER BY o.preco DESC, o.id`
	} else {
		query = `SELECT ` + colunasOferta + ` FROM ofertas o JOIN contas c ON c.id = o.vendedor
			WHERE o.item = ? AND o.vendedor <> ? AND o.lado = 'venda' AND o.preco <= ? AND o.vence > ? ORDER BY o.preco, o.id`
	}
	ofertas, err := b.lerOfertas(query, item, menos, preco, now)
	if err != nil {
		return nil, fmt.Errorf("banco: contrapartes: %w", err)
	}
	return ofertas, nil
}

// CriarOferta grava um anúncio (lado venda) ou encomenda (lado compra) e
// devolve o id. criado e vence são instantes em ms.
func (b *Banco) CriarOferta(lado Lado, dono int64, item string, quantidade, preco, criado, vence int64) (int64, error) {
	if !ladoValido(lado) {
		return 0, fmt.Errorf("banco: lado inválido %q", lado)
	}
	id, err := b.inserirRetornandoID(`INSERT INTO ofertas (lado, vendedor, item, quantidade, preco, criado, vence) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		string(lado), dono, item, quantidade, preco, criado, vence)
	if err != nil {
		return 0, fmt.Errorf("banco: criar oferta: %w", err)
	}
	return id, nil
}

// BaixarOferta tira exatamente quantidade da oferta; se zerar, apaga a linha.
// Falha se a oferta não existir ou não tiver saldo suficiente.
func (b *Banco) BaixarOferta(id, quantidade int64) error {
	if quantidade <= 0 {
		return fmt.Errorf("banco: baixar oferta %d: quantidade inválida %d", id, quantidade)
	}
	resDel, err := b.exec(`DELETE FROM ofertas WHERE id = ? AND quantidade = ?`, id, quantidade)
	if err != nil {
		return fmt.Errorf("banco: baixar oferta: %w", err)
	}
	apagadas, err := resDel.RowsAffected()
	if err != nil {
		return fmt.Errorf("banco: baixar oferta: %w", err)
	}
	if apagadas == 1 {
		return nil
	}
	if apagadas > 1 {
		return fmt.Errorf("banco: baixar oferta %d: %d linhas apagadas", id, apagadas)
	}
	resUpd, err := b.exec(`UPDATE ofertas SET quantidade = quantidade - ? WHERE id = ? AND quantidade > ?`, quantidade, id, quantidade)
	if err != nil {
		return fmt.Errorf("banco: baixar oferta: %w", err)
	}
	atualizadas, err := resUpd.RowsAffected()
	if err != nil {
		return fmt.Errorf("banco: baixar oferta: %w", err)
	}
	if atualizadas != 1 {
		return fmt.Errorf("banco: baixar oferta %d: oferta inexistente ou saldo insuficiente para %d", id, quantidade)
	}
	return nil
}

// MelhorPrecoOutro devolve o melhor preço ativo de outro dono no lado informado
// (menor preço em LadoVenda; maior preço em LadoCompra), ignorando ofertas vencidas.
func (b *Banco) MelhorPrecoOutro(lado Lado, item string, menos, agora int64) (int64, bool, error) {
	if !ladoValido(lado) {
		return 0, false, fmt.Errorf("banco: lado inválido %q", lado)
	}
	var query string
	if lado == LadoVenda {
		query = `SELECT MIN(preco) FROM ofertas WHERE lado = 'venda' AND item = ? AND vendedor <> ? AND vence > ?`
	} else {
		query = `SELECT MAX(preco) FROM ofertas WHERE lado = 'compra' AND item = ? AND vendedor <> ? AND vence > ?`
	}
	var preco sql.NullInt64
	if err := b.queryRow(query, item, menos, agora).Scan(&preco); err != nil {
		return 0, false, fmt.Errorf("banco: melhor preço outro: %w", err)
	}
	if !preco.Valid {
		return 0, false, nil
	}
	return preco.Int64, true, nil
}

// MelhoresPrecos devolve, por item e lado, o menor preço de venda e o maior
// preço de compra entre ofertas ativas (vence > agora).
func (b *Banco) MelhoresPrecos(agora ...int64) ([]Preco, error) {
	now := agoraOfertas(agora)
	linhas, err := b.query(`SELECT item, lado, CASE lado WHEN 'venda' THEN MIN(preco) ELSE MAX(preco) END AS preco
		FROM ofertas WHERE vence > ? GROUP BY item, lado ORDER BY item, lado DESC`, now)
	if err != nil {
		return nil, fmt.Errorf("banco: melhores preços: %w", err)
	}
	defer linhas.Close()
	precos := []Preco{}
	for linhas.Next() {
		var p Preco
		var lado string
		if err := linhas.Scan(&p.Item, &lado, &p.Preco); err != nil {
			return nil, err
		}
		p.Lado = Lado(lado)
		precos = append(precos, p)
	}
	return precos, linhas.Err()
}

// MelhoresPrecosRapido devolve o menor preço de venda e o maior de compra ativos usando o pool somente leitura.
func (b *Banco) MelhoresPrecosRapido(agora ...int64) ([]Preco, error) {
	now := agoraOfertas(agora)
	var precos []Preco
	err := b.comLeitura(func(db *sql.DB) error {
		linhas, err := db.QueryContext(context.Background(), b.q(`SELECT item, lado, CASE lado WHEN 'venda' THEN MIN(preco) ELSE MAX(preco) END AS preco
			FROM ofertas WHERE vence > ? GROUP BY item, lado ORDER BY item, lado DESC`), now)
		if err != nil {
			return err
		}
		defer linhas.Close()
		precos = []Preco{}
		for linhas.Next() {
			var p Preco
			var lado string
			if err := linhas.Scan(&p.Item, &lado, &p.Preco); err != nil {
				return err
			}
			p.Lado = Lado(lado)
			precos = append(precos, p)
		}
		return linhas.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("banco: melhores preços: %w", err)
	}
	return precos, nil
}

// RegistrarNegocio anota uma venda fechada (para o histórico de preços).
func (b *Banco) RegistrarNegocio(item string, quantidade, preco, comprador, em int64) error {
	_, err := b.exec(`INSERT INTO negocios (item, quantidade, preco, comprador, em) VALUES (?, ?, ?, ?, ?)`,
		item, quantidade, preco, comprador, em)
	if err != nil {
		return fmt.Errorf("banco: registrar negócio: %w", err)
	}
	return nil
}

// CompradoDesde devolve quanto a conta comprou de um item desde um instante
// (em ms, estritamente depois).
func (b *Banco) CompradoDesde(conta int64, item string, desde int64) (int64, error) {
	var n int64
	err := b.queryRow(`SELECT CAST(COALESCE(SUM(quantidade), 0) AS BIGINT) FROM negocios WHERE comprador = ? AND item = ? AND em > ?`,
		conta, item, desde).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("banco: comprado desde: %w", err)
	}
	return n, nil
}

// Historico resume, por item, os negócios desde um instante: volume total,
// preço médio ponderado e o preço do último negócio.
func (b *Banco) Historico(desde int64) ([]ResumoNegocio, error) {
	linhas, err := b.query(`SELECT n.item, CAST(SUM(n.quantidade) AS BIGINT) AS volume,
			CAST(SUM(n.quantidade * n.preco) AS DOUBLE PRECISION) / CAST(SUM(n.quantidade) AS DOUBLE PRECISION) AS media,
			(SELECT preco FROM negocios u WHERE u.item = n.item ORDER BY u.id DESC LIMIT 1) AS ultimo
		FROM negocios n WHERE n.em > ? GROUP BY n.item ORDER BY n.item`, desde)
	if err != nil {
		return nil, fmt.Errorf("banco: histórico: %w", err)
	}
	defer linhas.Close()
	resumos := []ResumoNegocio{}
	for linhas.Next() {
		var r ResumoNegocio
		if err := linhas.Scan(&r.Item, &r.Volume, &r.Media, &r.Ultimo); err != nil {
			return nil, err
		}
		resumos = append(resumos, r)
	}
	return resumos, linhas.Err()
}

// HistoricoRapido resume os negócios desde um instante usando o pool somente leitura.
func (b *Banco) HistoricoRapido(desde int64) ([]ResumoNegocio, error) {
	var resumos []ResumoNegocio
	err := b.comLeitura(func(db *sql.DB) error {
		linhas, err := db.QueryContext(context.Background(), b.q(`SELECT n.item, CAST(SUM(n.quantidade) AS BIGINT) AS volume,
				CAST(SUM(n.quantidade * n.preco) AS DOUBLE PRECISION) / CAST(SUM(n.quantidade) AS DOUBLE PRECISION) AS media,
				(SELECT preco FROM negocios u WHERE u.item = n.item ORDER BY u.id DESC LIMIT 1) AS ultimo
			FROM negocios n WHERE n.em > ? GROUP BY n.item ORDER BY n.item`), desde)
		if err != nil {
			return err
		}
		defer linhas.Close()
		resumos = []ResumoNegocio{}
		for linhas.Next() {
			var r ResumoNegocio
			if err := linhas.Scan(&r.Item, &r.Volume, &r.Media, &r.Ultimo); err != nil {
				return err
			}
			resumos = append(resumos, r)
		}
		return linhas.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("banco: histórico: %w", err)
	}
	return resumos, nil
}

// EsquecerNegocios apaga os negócios anteriores a antesDe (limpeza do histórico).
func (b *Banco) EsquecerNegocios(antesDe int64) error {
	if _, err := b.exec(`DELETE FROM negocios WHERE em < ?`, antesDe); err != nil {
		return fmt.Errorf("banco: esquecer negócios: %w", err)
	}
	return nil
}

// +======+ economia e eventos =================================================

// LinhaEconomia é uma linha agregada de ouro criado e destruído por dia/origem/morador.
type LinhaEconomia struct {
	Origem    string `json:"origem"`
	Morador   int    `json:"morador"`
	Criado    int64  `json:"criado"`
	Destruido int64  `json:"destruido"`
}

// LinhaOcorrencia representa uma ocorrência de evento gravada no SQLite.
type LinhaOcorrencia struct {
	ID        string `json:"id"`
	Modelo    string `json:"modelo"`
	Categoria string `json:"categoria"`
	Inicio    int64  `json:"inicio"`
	Fim       *int64 `json:"fim"`
	Estado    string `json:"estado"`
	Fase      int    `json:"fase"`
	Semana    int    `json:"semana"`
	Dados     string `json:"dados"`
	Salvo     int64  `json:"salvo"`
}

// LinhaParticipacao reúne a participação de uma conta numa ocorrência e os metadados da ocorrência.
type LinhaParticipacao struct {
	Ocorrencia   string  `json:"ocorrencia"`
	Conta        int64   `json:"conta"`
	Nivel        int     `json:"nivel"`
	Contribuicao float64 `json:"contribuicao"`
	Desempenho   float64 `json:"desempenho"`
	Modo         string  `json:"modo"`
	Modos        string  `json:"modos"`
	Mortes       int     `json:"mortes"`
	Elegivel     int     `json:"elegivel"`
	Pontos       int     `json:"pontos"`
	Categoria    string  `json:"categoria"`
	Modelo       string  `json:"modelo"`
	Inicio       int64   `json:"inicio"`
	Estado       string  `json:"estado"`
	Nome         string  `json:"nome"`
}

// LinhaRecompensa é um prêmio de evento pendente ou já entregue.
type LinhaRecompensa struct {
	Origem     string `json:"origem"`
	Conta      int64  `json:"conta"`
	Premio     string `json:"premio"`
	Resta      string `json:"resta"`
	Criado     int64  `json:"criado"`
	PagoEm     *int64 `json:"pago_em"`
	EntregueEm *int64 `json:"entregue_em"`
}

// SomarEconomia acumula ouro criado e destruído no dia/origem/morador.
func (b *Banco) SomarEconomia(dia int64, origem string, morador bool, criado, destruido int64) error {
	m := 0
	if morador {
		m = 1
	}
	_, err := b.exec(`INSERT INTO economia (dia, origem, morador, criado, destruido) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (dia, origem, morador) DO UPDATE SET criado = economia.criado + excluded.criado, destruido = economia.destruido + excluded.destruido`,
		dia, origem, m, criado, destruido)
	return err
}

// Economia lista os fluxos de ouro de um dia, ordenados por volume.
func (b *Banco) Economia(dia int64) ([]LinhaEconomia, error) {
	linhas, err := b.query(`SELECT origem, morador, criado, destruido FROM economia WHERE dia = ? ORDER BY criado + destruido DESC`, dia)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	out := []LinhaEconomia{}
	for linhas.Next() {
		var l LinhaEconomia
		if err := linhas.Scan(&l.Origem, &l.Morador, &l.Criado, &l.Destruido); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, linhas.Err()
}

// GravarOcorrencia insere ou atualiza uma ocorrência ainda aberta.
func (b *Banco) GravarOcorrencia(o LinhaOcorrencia) error {
	var fim any
	if o.Fim != nil {
		fim = *o.Fim
	}
	return b.medir(func() error {
		_, err := b.exec(`INSERT INTO ocorrencias (id, modelo, categoria, inicio, fim, estado, fase, semana, dados, salvo)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (id) DO UPDATE SET fim = excluded.fim, estado = excluded.estado, fase = excluded.fase, dados = excluded.dados, salvo = excluded.salvo WHERE ocorrencias.fim IS NULL`,
			o.ID, o.Modelo, o.Categoria, o.Inicio, fim, o.Estado, o.Fase, o.Semana, o.Dados, o.Salvo)
		return err
	})
}

func scanOcorrencia(scan func(dest ...any) error) (LinhaOcorrencia, error) {
	var o LinhaOcorrencia
	var fim sql.NullInt64
	if err := scan(&o.ID, &o.Modelo, &o.Categoria, &o.Inicio, &fim, &o.Estado, &o.Fase, &o.Semana, &o.Dados, &o.Salvo); err != nil {
		return o, err
	}
	if fim.Valid {
		v := fim.Int64
		o.Fim = &v
	}
	return o, nil
}

// OcorrenciasAbertas devolve todas as ocorrências sem fim registrado.
func (b *Banco) OcorrenciasAbertas() ([]LinhaOcorrencia, error) {
	linhas, err := b.query(`SELECT id, modelo, categoria, inicio, fim, estado, fase, semana, dados, salvo FROM ocorrencias WHERE fim IS NULL ORDER BY inicio`)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	out := []LinhaOcorrencia{}
	for linhas.Next() {
		o, err := scanOcorrencia(linhas.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, linhas.Err()
}

// UltimaOcorrencia devolve a ocorrência mais recente de um modelo.
func (b *Banco) UltimaOcorrencia(modelo string) (*LinhaOcorrencia, bool) {
	o, err := scanOcorrencia(b.queryRow(`SELECT id, modelo, categoria, inicio, fim, estado, fase, semana, dados, salvo FROM ocorrencias WHERE modelo = ? ORDER BY inicio DESC LIMIT 1`, modelo).Scan)
	if err != nil {
		return nil, false
	}
	return &o, true
}

// ExisteOcorrencia diz se já existe registro com o id informado.
func (b *Banco) ExisteOcorrencia(id string) bool {
	var um int
	return b.queryRow(`SELECT 1 FROM ocorrencias WHERE id = ?`, id).Scan(&um) == nil
}

// ExisteConta diz se a conta ainda existe.
func (b *Banco) ExisteConta(conta int64) (bool, error) {
	var um int
	err := b.queryRow(`SELECT 1 FROM contas WHERE id = ?`, conta).Scan(&um)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// RegistrarParticipacao grava o resultado de uma conta numa ocorrência.
func (b *Banco) RegistrarParticipacao(p LinhaParticipacao) error {
	_, err := b.exec(`INSERT INTO participacoes (ocorrencia, conta, nivel, contribuicao, desempenho, modo, modos, mortes, elegivel, pontos)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.Ocorrencia, p.Conta, p.Nivel, p.Contribuicao, p.Desempenho, p.Modo, p.Modos, p.Mortes, p.Elegivel, p.Pontos)
	return err
}

const selectParticipacao = `SELECT p.ocorrencia, p.conta, p.nivel, p.contribuicao, p.desempenho, p.modo, p.modos, p.mortes, p.elegivel, p.pontos, o.categoria, o.modelo, o.inicio, o.estado, c.nome
	FROM participacoes p JOIN ocorrencias o ON o.id = p.ocorrencia JOIN contas c ON c.id = p.conta`

func lerParticipacoes(linhas *sql.Rows) ([]LinhaParticipacao, error) {
	defer linhas.Close()
	out := []LinhaParticipacao{}
	for linhas.Next() {
		var p LinhaParticipacao
		if err := linhas.Scan(&p.Ocorrencia, &p.Conta, &p.Nivel, &p.Contribuicao, &p.Desempenho, &p.Modo, &p.Modos, &p.Mortes, &p.Elegivel, &p.Pontos, &p.Categoria, &p.Modelo, &p.Inicio, &p.Estado, &p.Nome); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, linhas.Err()
}

// ParticipacoesDaSemana devolve as participações da semana (opcionalmente filtradas por conta).
func (b *Banco) ParticipacoesDaSemana(semana int, conta *int64) ([]LinhaParticipacao, error) {
	var linhas *sql.Rows
	var err error
	if conta == nil {
		linhas, err = b.query(selectParticipacao+` WHERE o.semana = ? AND c.apagar_em IS NULL ORDER BY o.inicio`, semana)
	} else {
		linhas, err = b.query(selectParticipacao+` WHERE o.semana = ? AND p.conta = ? ORDER BY o.inicio`, semana, *conta)
	}
	if err != nil {
		return nil, err
	}
	return lerParticipacoes(linhas)
}

// ParticipacoesDaSemanaRapido lê as participações da semana pelo pool somente leitura (fora de m.mu).
func (b *Banco) ParticipacoesDaSemanaRapido(semana int, conta *int64) ([]LinhaParticipacao, error) {
	var out []LinhaParticipacao
	err := b.comLeitura(func(db *sql.DB) error {
		var linhas *sql.Rows
		var err error
		if conta == nil {
			linhas, err = db.QueryContext(context.Background(), b.q(selectParticipacao+` WHERE o.semana = ? AND c.apagar_em IS NULL ORDER BY o.inicio`), semana)
		} else {
			linhas, err = db.QueryContext(context.Background(), b.q(selectParticipacao+` WHERE o.semana = ? AND p.conta = ? ORDER BY o.inicio`), semana, *conta)
		}
		if err != nil {
			return err
		}
		out, err = lerParticipacoes(linhas)
		return err
	})
	return out, err
}

// UltimasParticipacoes devolve as n participações mais recentes de uma conta.
func (b *Banco) UltimasParticipacoes(conta int64, n int) ([]LinhaParticipacao, error) {
	if n <= 0 {
		n = 8
	}
	linhas, err := b.query(selectParticipacao+` WHERE p.conta = ? ORDER BY o.inicio DESC LIMIT ?`, conta, n)
	if err != nil {
		return nil, err
	}
	return lerParticipacoes(linhas)
}

// UltimasParticipacoesRapido lê as últimas n participações de uma conta pelo pool somente leitura.
func (b *Banco) UltimasParticipacoesRapido(conta int64, n int) ([]LinhaParticipacao, error) {
	if n <= 0 {
		n = 8
	}
	var out []LinhaParticipacao
	err := b.comLeitura(func(db *sql.DB) error {
		linhas, err := db.QueryContext(context.Background(), b.q(selectParticipacao+` WHERE p.conta = ? ORDER BY o.inicio DESC LIMIT ?`), conta, n)
		if err != nil {
			return err
		}
		out, err = lerParticipacoes(linhas)
		return err
	})
	return out, err
}

// MotivosDosEventos devolve, por ocorrência, o que encerrou as n últimas de que a conta participou.
func (b *Banco) MotivosDosEventos(conta int64, n int) (map[string]string, error) {
	linhas, err := b.query(`SELECT o.id, o.dados FROM participacoes p JOIN ocorrencias o ON o.id = p.ocorrencia
		WHERE p.conta = ? ORDER BY o.inicio DESC LIMIT ?`, conta, n)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	out := map[string]string{}
	for linhas.Next() {
		var id, dados string
		if err := linhas.Scan(&id, &dados); err != nil {
			return nil, err
		}
		var d struct {
			Motivo string `json:"motivo"`
		}
		if json.Unmarshal([]byte(dados), &d) == nil && d.Motivo != "" { // masmorras não gravam motivo
			out[id] = d.Motivo
		}
	}
	return out, linhas.Err()
}

// MotivosDosEventosRapido lê os motivos das últimas n ocorrências pelo pool somente leitura.
func (b *Banco) MotivosDosEventosRapido(conta int64, n int) (map[string]string, error) {
	out := map[string]string{}
	err := b.comLeitura(func(db *sql.DB) error {
		linhas, err := db.QueryContext(context.Background(), b.q(`SELECT o.id, o.dados FROM participacoes p JOIN ocorrencias o ON o.id = p.ocorrencia
			WHERE p.conta = ? ORDER BY o.inicio DESC LIMIT ?`), conta, n)
		if err != nil {
			return err
		}
		defer linhas.Close()
		for linhas.Next() {
			var id, dados string
			if err := linhas.Scan(&id, &dados); err != nil {
				return err
			}
			var d struct {
				Motivo string `json:"motivo"`
			}
			if json.Unmarshal([]byte(dados), &d) == nil && d.Motivo != "" {
				out[id] = d.Motivo
			}
		}
		return linhas.Err()
	})
	return out, err
}

func (b *Banco) checarGanchoCota() error {
	b.mu.Lock()
	fn := b.antesCotaFn
	b.mu.Unlock()
	if fn != nil {
		return fn()
	}
	return nil
}

// VitoriasDesde conta vitórias elegíveis de uma conta no modelo desde o instante informado.
// Retorna erro em caso de falha de leitura para permitir tratamento fail-closed nas cotas.
func (b *Banco) VitoriasDesde(conta int64, modelo string, desde int64) (int, error) {
	if err := b.checarGanchoCota(); err != nil {
		return 0, err
	}
	var n int
	err := b.queryRow(`SELECT COUNT(*) FROM participacoes p JOIN ocorrencias o ON o.id = p.ocorrencia
		WHERE p.conta = ? AND o.modelo = ? AND o.fim >= ? AND o.estado = 'concluida' AND p.elegivel = 1`, conta, modelo, desde).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("banco: vitórias desde: %w", err)
	}
	return n, nil
}

// MasmorrasVencidasDesde conta as vitórias em masmorras que deram direito a prêmio.
// Retorna erro em caso de falha de leitura para permitir tratamento fail-closed nas cotas.
func (b *Banco) MasmorrasVencidasDesde(conta, desde int64) (int, error) {
	if err := b.checarGanchoCota(); err != nil {
		return 0, err
	}
	var n int
	err := b.queryRow(`SELECT COUNT(*) FROM participacoes p JOIN ocorrencias o ON o.id = p.ocorrencia
		WHERE p.conta = ? AND o.categoria = 'masmorra' AND o.fim >= ? AND o.estado = 'concluida' AND p.elegivel = 1`, conta, desde).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("banco: masmorras vencidas desde: %w", err)
	}
	return n, nil
}

// VenceuMasmorraDesde diz se a conta tem, desde o momento dado, uma vitória gravada nesta masmorra, com ou sem prêmio.
func (b *Banco) VenceuMasmorraDesde(conta int64, modelo string, desde int64) (bool, error) {
	var n int
	err := b.queryRow(`SELECT COUNT(*) FROM participacoes p JOIN ocorrencias o ON o.id = p.ocorrencia
		WHERE p.conta = ? AND o.modelo = ? AND o.categoria = 'masmorra' AND o.fim >= ? AND o.estado = 'concluida'`, conta, modelo, desde).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("banco: vitória em masmorra: %w", err)
	}
	return n > 0, nil
}

func scanRecompensa(scan func(dest ...any) error) (LinhaRecompensa, error) {
	var r LinhaRecompensa
	var pago, entr sql.NullInt64
	if err := scan(&r.Origem, &r.Conta, &r.Premio, &r.Resta, &r.Criado, &pago, &entr); err != nil {
		return r, err
	}
	if pago.Valid {
		v := pago.Int64
		r.PagoEm = &v
	}
	if entr.Valid {
		v := entr.Int64
		r.EntregueEm = &v
	}
	return r, nil
}

// CriarRecompensa insere uma recompensa única por (origem, conta). Devolve false, sem erro, se já existia.
func (b *Banco) CriarRecompensa(origem string, conta int64, premio, itens string, agoraMs int64) (bool, error) {
	res, err := b.exec(`INSERT INTO recompensas (origem, conta, premio, resta, criado) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (origem, conta) DO NOTHING`,
		origem, conta, premio, itens, agoraMs)
	if err != nil {
		if ehErroUnique(err) {
			return false, nil
		}
		return false, err
	}
	n, err := res.RowsAffected()
	return err == nil && n > 0, err
}

// Recompensa busca a recompensa de uma conta para uma origem.
func (b *Banco) Recompensa(origem string, conta int64) (*LinhaRecompensa, bool) {
	r, err := scanRecompensa(b.queryRow(`SELECT origem, conta, premio, resta, criado, pago_em, entregue_em FROM recompensas WHERE origem = ? AND conta = ?`, origem, conta).Scan)
	if err != nil {
		return nil, false
	}
	return &r, true
}

// RecompensaRapido busca a recompensa de uma conta para uma origem pelo pool somente leitura.
func (b *Banco) RecompensaRapido(origem string, conta int64) (*LinhaRecompensa, bool) {
	var r LinhaRecompensa
	err := b.comLeitura(func(db *sql.DB) error {
		var sErr error
		r, sErr = scanRecompensa(db.QueryRowContext(context.Background(), b.q(`SELECT origem, conta, premio, resta, criado, pago_em, entregue_em FROM recompensas WHERE origem = ? AND conta = ?`), origem, conta).Scan)
		return sErr
	})
	if err != nil {
		return nil, false
	}
	return &r, true
}

// RecompensasPendentes lista prêmios ainda não completamente entregues de uma conta.
func (b *Banco) RecompensasPendentes(conta int64) ([]LinhaRecompensa, error) {
	linhas, err := b.query(`SELECT origem, conta, premio, resta, criado, pago_em, entregue_em FROM recompensas WHERE conta = ? AND entregue_em IS NULL ORDER BY criado, origem`, conta)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	out := []LinhaRecompensa{}
	for linhas.Next() {
		r, err := scanRecompensa(linhas.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, linhas.Err()
}

// RecompensasPendentesRapido lista prêmios pendentes de uma conta pelo pool somente leitura.
func (b *Banco) RecompensasPendentesRapido(conta int64) ([]LinhaRecompensa, error) {
	var out []LinhaRecompensa
	err := b.comLeitura(func(db *sql.DB) error {
		linhas, err := db.QueryContext(context.Background(), b.q(`SELECT origem, conta, premio, resta, criado, pago_em, entregue_em FROM recompensas WHERE conta = ? AND entregue_em IS NULL ORDER BY criado, origem`), conta)
		if err != nil {
			return err
		}
		defer linhas.Close()
		out = []LinhaRecompensa{}
		for linhas.Next() {
			r, err := scanRecompensa(linhas.Scan)
			if err != nil {
				return err
			}
			out = append(out, r)
		}
		return linhas.Err()
	})
	return out, err
}

// ContasComPendencia devolve as contas que têm alguma recompensa pendente.
func (b *Banco) ContasComPendencia() ([]int64, error) {
	linhas, err := b.query(`SELECT DISTINCT conta FROM recompensas WHERE entregue_em IS NULL`)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	out := []int64{}
	for linhas.Next() {
		var id int64
		if err := linhas.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, linhas.Err()
}

// MarcarPaga marca pago_em uma única vez. Só a primeira chamada devolve true.
func (b *Banco) MarcarPaga(origem string, conta, agoraMs int64) bool {
	res, err := b.exec(`UPDATE recompensas SET pago_em = ? WHERE origem = ? AND conta = ? AND pago_em IS NULL`, agoraMs, origem, conta)
	if err != nil {
		return false
	}
	n, err := res.RowsAffected()
	return err == nil && n > 0
}

// BaixarRecompensa atualiza os itens restantes na caixa e, quando acabar, marca entregue_em.
func (b *Banco) BaixarRecompensa(origem string, conta int64, resta string, entregue *int64) error {
	var e any
	if entregue != nil {
		e = *entregue
	}
	_, err := b.exec(`UPDATE recompensas SET resta = ?, entregue_em = ? WHERE origem = ? AND conta = ? AND entregue_em IS NULL`, resta, e, origem, conta)
	return err
}

// +======+ estado global ======================================================

// Ler decodifica o valor gravado sob chave (JSON) em destino, um ponteiro.
// Devolve false se a chave não existe ou se o JSON não decodifica. Com destino
// nil, devolve true só para dizer que a chave existe.
func (b *Banco) Ler(chave string, destino any) bool {
	var valor string
	if err := b.queryRow(`SELECT valor FROM mundo WHERE chave = ?`, chave).Scan(&valor); err != nil {
		return false
	}
	if destino == nil {
		return true
	}
	return json.Unmarshal([]byte(valor), destino) == nil
}

// Gravar guarda valor como JSON sob chave e conta o tempo gasto na gravação.
func (b *Banco) Gravar(chave string, valor any) error {
	texto, err := json.Marshal(valor)
	if err != nil {
		return fmt.Errorf("banco: gravar %q: %w", chave, err)
	}
	return b.medir(func() error {
		if _, err := b.exec(`INSERT INTO mundo (chave, valor) VALUES (?, ?)
			ON CONFLICT (chave) DO UPDATE SET valor = excluded.valor`, chave, string(texto)); err != nil {
			return fmt.Errorf("banco: gravar %q: %w", chave, err)
		}
		return nil
	})
}
