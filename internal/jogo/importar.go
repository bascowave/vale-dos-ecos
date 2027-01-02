// importar.go — leva um banco SQLite inteiro para um PostgreSQL vazio (cmd/importar-postgres).

package jogo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// TabelaImportada diz quantas linhas de uma tabela foram copiadas.
type TabelaImportada struct {
	Nome   string
	Linhas int64
}

type tabelaImportar struct {
	nome      string
	colunas   string
	sequencia bool // a coluna id sai de um BIGSERIAL, que precisa continuar de onde os ids copiados pararam
}

// Na ordem das chaves estrangeiras: quem é citado vem antes de quem cita.
// schema_migrations fica de fora de propósito: o destino já é inicializado por Abrir(dsn),
// que popula o histórico de migrações antes da cópia.
var tabelasImportar = []tabelaImportar{
	{"contas", "id, nome, senha, sal, argon, criado, apagar_em, tem_senha, email, email_verificado_em", true},
	{"identidades_sociais", "provedor, sujeito, conta, email, criado, ultimo_uso", false},
	{"tokens_recuperacao", "token, conta, tipo, email, criado, expira, usado_em", false},
	{"sessoes", "token, conta, expira, mfa_em, id_publico, rotulo, criado, ultimo_uso", false},
	{"mfa_totp", "conta, segredo, ativo, ultimo_passo, criado, ativado_em", false},
	{"mfa_codigos", "id, conta, codigo, usado_em, criado", true},
	{"mfa_dispositivos", "token, conta, criado, expira, usado_em, id_publico, rotulo", false},
	{"eventos_seguranca", "id, conta, tipo, detalhe, criado", true},
	{"chaves", "conta, chave, criado", false},
	{"oauth_clientes", "id, nome, redirects, usado", false},
	{"oauth_autorizacoes", "id, conta, cliente, escopos, recurso, criado", true},
	{"oauth_tokens", "token, tipo, autorizacao, escopos, expira, usado", false},
	{"personagens", "id, dados, salvo, plano_ativo", false},
	{"ranking_resumo", "conta, nome, soma_niveis, dados_ranking, salvo", false},
	{"ofertas", "id, vendedor, item, quantidade, preco, criado, lado, vence", true},
	{"negocios", "id, item, quantidade, preco, comprador, em", true},
	{"mundo", "chave, valor", false},
	{"conquistas", "conta, id, em, modo, modos, origem, visto_em", false},
	{"economia", "dia, origem, morador, criado, destruido", false},
	{"ocorrencias", "id, modelo, categoria, inicio, fim, estado, fase, semana, dados, salvo", false},
	{"participacoes", "ocorrencia, conta, nivel, contribuicao, desempenho, modo, modos, mortes, elegivel, pontos", false},
	{"recompensas", "origem, conta, premio, resta, criado, pago_em, entregue_em", false},
	{"relatos", "id, autor, jogador, tipo, gravidade, texto, contexto, criado, resolvido", true},
}

const importarBloco = 200 // linhas por INSERT: longe do limite de 65535 parâmetros do PostgreSQL

// ImportarSQLite copia o arquivo SQLite para o PostgreSQL de dsn, que precisa estar sem contas. O arquivo
// não é alterado: a leitura é de uma cópia temporária, que também passa pelas migrações de versões antigas.
// Tudo entra numa transação só, então uma falha no meio deixa o destino vazio como estava.
func ImportarSQLite(arquivo, dsn string) ([]TabelaImportada, error) {
	if !EhPostgres(dsn) {
		return nil, errors.New("importar: o destino precisa ser uma URL postgres://")
	}
	pasta, err := os.MkdirTemp("", "vale-importar-")
	if err != nil {
		return nil, fmt.Errorf("importar: pasta temporária: %w", err)
	}
	defer os.RemoveAll(pasta) // a cópia tem hashes de senha: não pode ficar para trás
	copia := filepath.Join(pasta, "copia.db")
	if err := copiarSQLite(arquivo, copia); err != nil {
		return nil, err
	}
	de, err := Abrir(copia)
	if err != nil {
		return nil, fmt.Errorf("importar: migrar a cópia: %w", err)
	}
	defer de.Fechar()
	para, err := Abrir(dsn)
	if err != nil {
		return nil, err
	}
	defer para.Fechar()

	var feitas []TabelaImportada
	err = para.Transacao(func() error {
		// Segura quem tentar criar conta ou importar ao mesmo tempo, até o COMMIT.
		if _, err := para.exec(`LOCK TABLE contas, mundo IN EXCLUSIVE MODE`); err != nil {
			return err
		}
		for _, t := range tabelasImportar {
			var temLinha bool
			if err := para.queryRow(`SELECT EXISTS (SELECT 1 FROM ` + t.nome + `)`).Scan(&temLinha); err != nil {
				return err
			}
			if temLinha {
				return fmt.Errorf("importar: o destino já tem dados (tabela %s). Nada foi alterado. Importe num banco vazio, antes de ligar o jogo nele", t.nome)
			}
		}
		for _, t := range tabelasImportar {
			n, err := copiarTabela(de, para, t)
			if err != nil {
				if t.nome == "contas" && ehErroUnique(err) {
					if iguais := nomesQueColidem(de); len(iguais) > 0 {
						return fmt.Errorf("importar: o PostgreSQL não separa maiúsculas de minúsculas em letras com acento, e estas contas ficariam com o mesmo nome: %s. Nada foi importado", strings.Join(iguais, "; "))
					}
				}
				return fmt.Errorf("importar: tabela %s: %w", t.nome, err)
			}
			feitas = append(feitas, TabelaImportada{t.nome, n})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return feitas, nil
}

// copiarSQLite tira uma cópia íntegra do arquivo, incluindo o que ainda está no WAL.
func copiarSQLite(arquivo, copia string) error {
	info, err := os.Stat(arquivo)
	if err != nil {
		return fmt.Errorf("importar: %w", err)
	}
	if info.IsDir() {
		return fmt.Errorf("importar: %s é uma pasta", arquivo)
	}
	abs, err := filepath.Abs(arquivo)
	if err != nil {
		return err
	}
	caminho := filepath.ToSlash(abs)
	if !strings.HasPrefix(caminho, "/") {
		caminho = "/" + caminho // C:/... vira file:///C:/...
	}
	u := url.URL{Scheme: "file", Path: caminho, RawQuery: "mode=ro&_pragma=busy_timeout(5000)"}
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`VACUUM INTO ?`, copia); err != nil {
		return fmt.Errorf("importar: ler %s: %w", arquivo, err)
	}
	c, err := sql.Open("sqlite", copia)
	if err != nil {
		return err
	}
	defer c.Close()
	var estado string
	if err := c.QueryRow(`PRAGMA integrity_check`).Scan(&estado); err != nil {
		return err
	}
	if estado != "ok" {
		return fmt.Errorf("importar: o SQLite está danificado: %s", estado)
	}
	// Sem esta tabela não é o banco do jogo, e abrir a cópia criaria um esquema vazio por cima do engano.
	var um int
	if err := c.QueryRow(`SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = 'contas'`).Scan(&um); err != nil {
		return fmt.Errorf("importar: %s não é um banco do Vale dos Ecos", arquivo)
	}
	return nil
}

func copiarTabela(de, para *Banco, t tabelaImportar) (int64, error) {
	ctx := context.Background()
	// Conquistas só existe no SQLite de quem já abriu o mundo numa versão que as tem.
	var um int
	err := de.DB.QueryRowContext(ctx, `SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ?`, t.nome).Scan(&um)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	linhas, err := de.DB.QueryContext(ctx, `SELECT `+t.colunas+` FROM `+t.nome)
	if err != nil {
		return 0, err
	}
	defer linhas.Close()

	colunas := strings.Split(t.colunas, ", ")
	marca := "(" + strings.TrimSuffix(strings.Repeat("?,", len(colunas)), ",") + ")"
	args := make([]any, 0, importarBloco*len(colunas))
	var total int64
	gravar := func() error {
		n := len(args) / len(colunas)
		if n == 0 {
			return nil
		}
		_, err := para.exec(`INSERT INTO `+t.nome+` (`+t.colunas+`) VALUES `+strings.TrimSuffix(strings.Repeat(marca+",", n), ","), args...)
		args = args[:0]
		total += int64(n)
		return err
	}
	for linhas.Next() {
		valores := make([]any, len(colunas))
		destinos := make([]any, len(colunas))
		for i := range valores {
			destinos[i] = &valores[i]
		}
		if err := linhas.Scan(destinos...); err != nil {
			return 0, err
		}
		for i, v := range valores {
			if b, ok := v.([]byte); ok {
				v = string(b)
			}
			if (t.nome == "personagens" && colunas[i] == "plano_ativo") || (t.nome == "contas" && colunas[i] == "tem_senha") || (t.nome == "mfa_totp" && colunas[i] == "ativo") {
				v = v != int64(0)
			}
			args = append(args, v)
		}
		if len(args) == cap(args) {
			if err := gravar(); err != nil {
				return 0, err
			}
		}
	}
	if err := linhas.Err(); err != nil {
		return 0, err
	}
	if err := gravar(); err != nil {
		return 0, err
	}

	var gravadas int64
	if err := para.queryRow(`SELECT COUNT(*) FROM ` + t.nome).Scan(&gravadas); err != nil {
		return 0, err
	}
	if gravadas != total {
		return 0, fmt.Errorf("foram lidas %d linhas e gravadas %d", total, gravadas)
	}
	if t.sequencia && total > 0 {
		if _, err := para.exec(`SELECT setval(pg_get_serial_sequence('` + t.nome + `', 'id'), (SELECT MAX(id) FROM ` + t.nome + `))`); err != nil {
			return 0, err
		}
	}
	return total, nil
}

// nomesQueColidem lista os nomes que só diferem em maiúsculas: o SQLite só iguala as letras sem acento.
func nomesQueColidem(b *Banco) []string {
	linhas, err := b.DB.Query(`SELECT nome FROM contas ORDER BY id`)
	if err != nil {
		return nil
	}
	defer linhas.Close()
	primeiro := map[string]string{}
	var out []string
	for linhas.Next() {
		var nome string
		if linhas.Scan(&nome) != nil {
			return out
		}
		k := strings.ToLower(nome)
		if outro, tem := primeiro[k]; tem {
			out = append(out, outro+" e "+nome)
			continue
		}
		primeiro[k] = nome
	}
	return out
}
