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
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"golang.org/x/crypto/scrypt"
	_ "modernc.org/sqlite"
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
	// diasSessao é a validade de uma sessão de login, em dias (DIAS_SESSAO no TS).
	diasSessao = 30
	// prazoAnuncio é o prazo de vida de um anúncio ou encomenda, em ms
	// (PRAZO_ANUNCIO de src/conteudo.ts: 7 dias). Mantido aqui como não
	// exportado para não colidir com o porte de conteudo.go; quando o módulo de
	// conteúdo existir, troque por essa constante.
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

// Banco é a persistência do mundo. Use Abrir para criar.
type Banco struct {
	// DB é a conexão do SQLite (uma só, como o DatabaseSync do Node). Os
	// métodos do Banco já a usam; não abra outra conexão nem rode BEGIN por
	// fora deles.
	DB *sql.DB
	// MSGravando é o tempo total gasto gravando, em ms (como msGravando no TS).
	// O laço do jogo usa para explicar os ticks lentos. Leia com TempoGravando
	// quando houver mais de uma goroutine.
	MSGravando float64

	mu      sync.Mutex // protege medindo, MSGravando e emTx
	medindo bool
	emTx    bool
	txMu    sync.Mutex // serializa transações de fora
}

// Abrir abre (ou cria) o banco em arquivo e aplica PRAGMAs, schema e migrações.
// Use ":memory:" para um banco em memória (testes).
func Abrir(arquivo string) (*Banco, error) {
	db, err := sql.Open("sqlite", arquivo)
	if err != nil {
		return nil, fmt.Errorf("banco: abrir %s: %w", arquivo, err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	b := &Banco{DB: db}
	if err := b.preparar(context.Background()); err != nil {
		db.Close()
		return nil, err
	}
	return b, nil
}

// Fechar fecha o banco.
func (b *Banco) Fechar() error {
	if b.DB == nil {
		return nil
	}
	return b.DB.Close()
}

func (b *Banco) exec(query string, args ...any) (sql.Result, error) {
	return b.DB.ExecContext(context.Background(), query, args...)
}

func (b *Banco) query(query string, args ...any) (*sql.Rows, error) {
	return b.DB.QueryContext(context.Background(), query, args...)
}

func (b *Banco) queryRow(query string, args ...any) *sql.Row {
	return b.DB.QueryRowContext(context.Background(), query, args...)
}

var esquema = []string{
	`PRAGMA journal_mode = WAL`,
	// Não espera o disco a cada gravação: numa queda de energia perde os
	// últimos instantes, sem corromper o banco.
	`PRAGMA synchronous = NORMAL`,
	`PRAGMA foreign_keys = ON`,
	`PRAGMA busy_timeout = 5000`,
	`CREATE TABLE IF NOT EXISTS contas (
		id INTEGER PRIMARY KEY, nome TEXT NOT NULL UNIQUE COLLATE NOCASE,
		senha TEXT NOT NULL, sal TEXT NOT NULL, criado INTEGER NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS sessoes (
		token TEXT PRIMARY KEY, conta INTEGER NOT NULL REFERENCES contas(id) ON DELETE CASCADE, expira INTEGER NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS chaves (
		conta INTEGER PRIMARY KEY REFERENCES contas(id) ON DELETE CASCADE, chave TEXT NOT NULL UNIQUE, criado INTEGER NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS personagens (
		id INTEGER PRIMARY KEY REFERENCES contas(id) ON DELETE CASCADE, dados TEXT NOT NULL, salvo INTEGER NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS ofertas (
		id INTEGER PRIMARY KEY, vendedor INTEGER NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
		item TEXT NOT NULL, quantidade INTEGER NOT NULL CHECK (quantidade > 0),
		preco INTEGER NOT NULL CHECK (preco > 0), criado INTEGER NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS negocios (
		id INTEGER PRIMARY KEY, item TEXT NOT NULL, quantidade INTEGER NOT NULL, preco INTEGER NOT NULL, comprador INTEGER NOT NULL, em INTEGER NOT NULL)`,
	`CREATE INDEX IF NOT EXISTS negocios_item ON negocios (item, em)`,
	`CREATE INDEX IF NOT EXISTS negocios_comprador ON negocios (comprador, item, em)`,
	`CREATE TABLE IF NOT EXISTS mundo (chave TEXT PRIMARY KEY, valor TEXT NOT NULL)`,
}

var indicesOfertas = []string{
	`CREATE INDEX IF NOT EXISTS ofertas_item ON ofertas (item, lado, preco)`,
	`CREATE INDEX IF NOT EXISTS ofertas_dono ON ofertas (vendedor)`,
}

// preparar aplica PRAGMAs, schema, a migração de bancos antigos e os índices.
func (b *Banco) preparar(ctx context.Context) error {
	for i, stmt := range esquema {
		if i == 0 { // PRAGMA journal_mode devolve uma linha ("wal")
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

	for _, stmt := range indicesOfertas {
		if _, err := b.DB.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("banco: índices: %w", err)
		}
	}
	return nil
}

// temColuna diz se a tabela já tem a coluna. Lê PRAGMA table_info e fecha as
// linhas antes de devolver (a conexão é única).
func (b *Banco) temColuna(ctx context.Context, tabela, coluna string) (bool, error) {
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

	b.mu.Lock()
	if b.emTx {
		b.mu.Unlock()
		return b.medir(fn) // já estamos dentro de uma transação: participa dela
	}
	b.mu.Unlock()

	b.txMu.Lock()
	defer b.txMu.Unlock()

	// Outra goroutine pode ter aberto a transação enquanto esperávamos o mutex.
	b.mu.Lock()
	if b.emTx {
		b.mu.Unlock()
		return b.medir(fn)
	}
	b.emTx = true
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		b.emTx = false
		b.mu.Unlock()
	}()

	return b.medir(func() error {
		if _, err := b.exec(`BEGIN`); err != nil {
			return fmt.Errorf("banco: BEGIN: %w", err)
		}
		if err := fn(); err != nil {
			_, _ = b.exec(`ROLLBACK`)
			return err
		}
		if _, err := b.exec(`COMMIT`); err != nil {
			_, _ = b.exec(`ROLLBACK`)
			return fmt.Errorf("banco: COMMIT: %w", err)
		}
		return nil
	})
}

// +======+ utilidades +========================================================

func agora() int64 { return time.Now().UnixMilli() }

// resumo é o sha256 em hex de s (tokens e chaves nunca são guardados em claro).
func resumo(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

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

func gerarSal() (string, error) {
	b, err := aleatorio(16)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// hashSenha deriva a senha com scrypt; o sal é usado como texto (os bytes do
// hex), exatamente como node:crypto.scryptSync(senha, sal, 32).
func hashSenha(senha, sal string) (string, error) {
	h, err := scrypt.Key([]byte(senha), []byte(sal), scryptN, scryptR, scryptP, scryptChave)
	if err != nil {
		return "", fmt.Errorf("banco: scrypt: %w", err)
	}
	return hex.EncodeToString(h), nil
}

func ladoValido(l Lado) bool { return l == LadoVenda || l == LadoCompra }

// +======+ contas +============================================================

// CriarConta cria a conta e devolve (id, true, nil). Se o nome já existir
// (sem diferenciar maiúsculas), devolve (0, false, nil).
func (b *Banco) CriarConta(nome, senha string) (int64, bool, error) {
	sal, err := gerarSal()
	if err != nil {
		return 0, false, err
	}
	hash, err := hashSenha(senha, sal)
	if err != nil {
		return 0, false, err
	}
	res, err := b.exec(`INSERT OR IGNORE INTO contas (nome, senha, sal, criado) VALUES (?, ?, ?, ?)`,
		nome, hash, sal, agora())
	if err != nil {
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

// ConferirSenha devolve (id, true) se nome/senha conferem; (0, false) caso
// contrário. Calcula o hash mesmo sem conta, para o tempo de resposta não
// revelar quais nomes existem.
func (b *Banco) ConferirSenha(nome, senha string) (int64, bool) {
	var id int64
	var guardado, sal string
	err := b.queryRow(`SELECT id, senha, sal FROM contas WHERE nome = ?`, nome).Scan(&id, &guardado, &sal)
	if err != nil {
		_, _ = hashSenha(senha, "sal-inexistente")
		return 0, false
	}
	hash, err := hashSenha(senha, sal)
	if err != nil {
		return 0, false
	}
	if subtle.ConstantTimeCompare([]byte(hash), []byte(guardado)) != 1 {
		return 0, false
	}
	return id, true
}

// Login é sinônimo de ConferirSenha (nome do método pedido no porte).
func (b *Banco) Login(nome, senha string) (int64, bool) { return b.ConferirSenha(nome, senha) }

// ContaPorNome devolve o id da conta com esse nome.
func (b *Banco) ContaPorNome(nome string) (int64, bool) {
	var id int64
	if err := b.queryRow(`SELECT id FROM contas WHERE nome = ?`, nome).Scan(&id); err != nil {
		return 0, false
	}
	return id, true
}

// NomeDaConta devolve o nome da conta.
func (b *Banco) NomeDaConta(id int64) (string, bool) {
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
	token, err := tokenAleatorio(32)
	if err != nil {
		return "", err
	}
	now := agora()
	err = b.Transacao(func() error {
		if _, err := b.exec(`DELETE FROM sessoes WHERE expira < ?`, now); err != nil {
			return err
		}
		_, err := b.exec(`INSERT INTO sessoes (token, conta, expira) VALUES (?, ?, ?)`,
			resumo(token), conta, now+diasSessao*msPorDia)
		return err
	})
	if err != nil {
		return "", fmt.Errorf("banco: criar sessão: %w", err)
	}
	return token, nil
}

// ContaDaSessao devolve a conta do token, se a sessão existir e não estiver vencida.
func (b *Banco) ContaDaSessao(token string) (int64, bool) {
	var conta int64
	err := b.queryRow(`SELECT conta FROM sessoes WHERE token = ? AND expira > ?`, resumo(token), agora()).Scan(&conta)
	if err != nil {
		return 0, false
	}
	return conta, true
}

// EncerrarSessao apaga a sessão do token.
func (b *Banco) EncerrarSessao(token string) error {
	_, err := b.exec(`DELETE FROM sessoes WHERE token = ?`, resumo(token))
	return err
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
	_, err = b.exec(`INSERT OR REPLACE INTO chaves (conta, chave, criado) VALUES (?, ?, ?)`,
		conta, resumo(chave), agora())
	if err != nil {
		return "", fmt.Errorf("banco: gerar chave: %w", err)
	}
	return chave, nil
}

// RevogarChave apaga a chave de agente da conta.
func (b *Banco) RevogarChave(conta int64) error {
	_, err := b.exec(`DELETE FROM chaves WHERE conta = ?`, conta)
	return err
}

// TemChave diz se a conta tem chave de agente.
func (b *Banco) TemChave(conta int64) bool {
	var um int
	if err := b.queryRow(`SELECT 1 FROM chaves WHERE conta = ?`, conta).Scan(&um); err != nil {
		return false
	}
	return true
}

// ContaDaChave devolve a conta dona da chave, se existir.
func (b *Banco) ContaDaChave(chave string) (int64, bool) {
	var conta int64
	if err := b.queryRow(`SELECT conta FROM chaves WHERE chave = ?`, resumo(chave)).Scan(&conta); err != nil {
		return 0, false
	}
	return conta, true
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

// Salvar grava o personagem (id e o objeto inteiro em JSON) e conta o tempo
// gasto na gravação.
func (b *Banco) Salvar(id int64, dados any) error {
	texto, err := json.Marshal(dados)
	if err != nil {
		return fmt.Errorf("banco: salvar personagem %d: %w", id, err)
	}
	return b.medir(func() error {
		_, err := b.exec(`INSERT OR REPLACE INTO personagens (id, dados, salvo) VALUES (?, ?, ?)`,
			id, string(texto), agora())
		if err != nil {
			return fmt.Errorf("banco: salvar personagem %d: %w", id, err)
		}
		return nil
	})
}

// ComPlanoAtivo devolve os ids dos personagens que têm plano ativo
// (json "plano" não nulo).
func (b *Banco) ComPlanoAtivo() ([]int64, error) {
	linhas, err := b.query(`SELECT id FROM personagens WHERE json_extract(dados, '$.plano') IS NOT NULL`)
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

// Ranking devolve todos os personagens: o nome e os dados brutos em JSON.
func (b *Banco) Ranking() ([]EntradaRanking, error) {
	linhas, err := b.query(`SELECT dados FROM personagens`)
	if err != nil {
		return nil, fmt.Errorf("banco: ranking: %w", err)
	}
	defer linhas.Close()
	entradas := []EntradaRanking{}
	for linhas.Next() {
		var dados string
		if err := linhas.Scan(&dados); err != nil {
			return nil, err
		}
		var soNome struct {
			Nome string `json:"nome"`
		}
		if err := json.Unmarshal([]byte(dados), &soNome); err != nil {
			continue // personagem com JSON quebrado não entra no ranking
		}
		entradas = append(entradas, EntradaRanking{Nome: soNome.Nome, Dados: json.RawMessage(dados)})
	}
	return entradas, linhas.Err()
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

// Ofertas devolve as melhores ofertas de cada item, dos dois lados: vendas da
// mais barata, encomendas da que paga mais. item vazio traz todos os itens;
// porLado <= 0 usa 8.
func (b *Banco) Ofertas(item string, porLado int) ([]Oferta, error) {
	if porLado <= 0 {
		porLado = 8
	}
	var filtro any // nil vira NULL, e "? IS NULL" casa com tudo
	if item != "" {
		filtro = item
	}
	ofertas, err := b.lerOfertas(`SELECT id, lado, dono, dono_nome, item, quantidade, preco, criado, vence FROM (
			SELECT `+colunasOferta+`, ROW_NUMBER() OVER (PARTITION BY o.item, o.lado ORDER BY CASE o.lado WHEN 'venda' THEN o.preco ELSE -o.preco END, o.id) AS ordem
			FROM ofertas o JOIN contas c ON c.id = o.vendedor WHERE ? IS NULL OR o.item = ?) 
		WHERE ordem <= ? ORDER BY item, lado DESC, ordem`, filtro, filtro, porLado)
	if err != nil {
		return nil, fmt.Errorf("banco: ofertas: %w", err)
	}
	return ofertas, nil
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

// Vencidas devolve as ofertas cujo prazo já passou (vence <= agora).
func (b *Banco) Vencidas(agora int64) ([]Oferta, error) {
	ofertas, err := b.lerOfertas(`SELECT `+colunasOferta+` FROM ofertas o JOIN contas c ON c.id = o.vendedor WHERE o.vence <= ?`, agora)
	if err != nil {
		return nil, fmt.Errorf("banco: vencidas: %w", err)
	}
	return ofertas, nil
}

// Contrapartes devolve com quem dá para fechar agora, do melhor preço para o
// pior e, no empate, de quem chegou primeiro. lado é o lado de quem consulta
// (quem anuncia venda enxerga as encomendas que pagam >= preco; quem encomenda
// enxerga as vendas que pedem <= preco); menos é a conta que fica de fora.
func (b *Banco) Contrapartes(lado Lado, item string, preco, menos int64) ([]Oferta, error) {
	if !ladoValido(lado) {
		return nil, fmt.Errorf("banco: lado inválido %q", lado)
	}
	var query string
	if lado == LadoVenda {
		query = `SELECT ` + colunasOferta + ` FROM ofertas o JOIN contas c ON c.id = o.vendedor
			WHERE o.item = ? AND o.vendedor <> ? AND o.lado = 'compra' AND o.preco >= ? ORDER BY o.preco DESC, o.id`
	} else {
		query = `SELECT ` + colunasOferta + ` FROM ofertas o JOIN contas c ON c.id = o.vendedor
			WHERE o.item = ? AND o.vendedor <> ? AND o.lado = 'venda' AND o.preco <= ? ORDER BY o.preco, o.id`
	}
	ofertas, err := b.lerOfertas(query, item, menos, preco)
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
	res, err := b.exec(`INSERT INTO ofertas (lado, vendedor, item, quantidade, preco, criado, vence) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		string(lado), dono, item, quantidade, preco, criado, vence)
	if err != nil {
		return 0, fmt.Errorf("banco: criar oferta: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

// BaixarOferta tira quantidade da oferta; se a oferta acabar (quantidade <=
// quantidade pedida), apaga a linha.
func (b *Banco) BaixarOferta(id, quantidade int64) error {
	if _, err := b.exec(`DELETE FROM ofertas WHERE id = ? AND quantidade <= ?`, id, quantidade); err != nil {
		return fmt.Errorf("banco: baixar oferta: %w", err)
	}
	if _, err := b.exec(`UPDATE ofertas SET quantidade = quantidade - ? WHERE id = ?`, quantidade, id); err != nil {
		return fmt.Errorf("banco: baixar oferta: %w", err)
	}
	return nil
}

// MelhoresPrecos devolve, por item e lado, o menor preço de venda e o maior
// preço de compra.
func (b *Banco) MelhoresPrecos() ([]Preco, error) {
	linhas, err := b.query(`SELECT item, lado, CASE lado WHEN 'venda' THEN MIN(preco) ELSE MAX(preco) END AS preco
		FROM ofertas GROUP BY item, lado ORDER BY item, lado DESC`)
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
	err := b.queryRow(`SELECT COALESCE(SUM(quantidade), 0) FROM negocios WHERE comprador = ? AND item = ? AND em > ?`,
		conta, item, desde).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("banco: comprado desde: %w", err)
	}
	return n, nil
}

// Historico resume, por item, os negócios desde um instante: volume total,
// preço médio ponderado e o preço do último negócio.
func (b *Banco) Historico(desde int64) ([]ResumoNegocio, error) {
	linhas, err := b.query(`SELECT item, SUM(quantidade) AS volume, 1.0 * SUM(quantidade * preco) / SUM(quantidade) AS media,
			(SELECT preco FROM negocios u WHERE u.item = n.item ORDER BY u.id DESC LIMIT 1) AS ultimo
		FROM negocios n WHERE em > ? GROUP BY item ORDER BY item`, desde)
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

// EsquecerNegocios apaga os negócios anteriores a antesDe (limpeza do histórico).
func (b *Banco) EsquecerNegocios(antesDe int64) error {
	if _, err := b.exec(`DELETE FROM negocios WHERE em < ?`, antesDe); err != nil {
		return fmt.Errorf("banco: esquecer negócios: %w", err)
	}
	return nil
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
		if _, err := b.exec(`INSERT OR REPLACE INTO mundo (chave, valor) VALUES (?, ?)`, chave, string(texto)); err != nil {
			return fmt.Errorf("banco: gravar %q: %w", chave, err)
		}
		return nil
	})
}
