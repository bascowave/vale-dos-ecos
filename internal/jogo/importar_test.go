package jogo

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// linhasDe lê a tabela inteira como texto, em ordem, para comparar os dois bancos.
func linhasDe(t *testing.T, b *Banco, tab tabelaImportar) []string {
	t.Helper()
	n := len(strings.Split(tab.colunas, ", "))
	linhas, err := b.query(`SELECT ` + tab.colunas + ` FROM ` + tab.nome + ` ORDER BY 1, 2`)
	if err != nil {
		t.Fatalf("%s: %v", tab.nome, err)
	}
	defer linhas.Close()
	var out []string
	for linhas.Next() {
		v, d := make([]any, n), make([]any, n)
		for i := range v {
			d[i] = &v[i]
		}
		if err := linhas.Scan(d...); err != nil {
			t.Fatal(err)
		}
		for i := range v {
			switch x := v[i].(type) {
			case []byte:
				v[i] = string(x)
			case bool:
				v[i] = map[bool]int64{true: 1}[x]
			}
		}
		out = append(out, fmt.Sprintf("%#v", v))
	}
	return out
}

func sqliteCheio(t *testing.T, arq string) (ana, bia int64) {
	t.Helper()
	b, err := Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	NewMundo(b, &OpcoesMundo{Agora: 1_800_000_000_000, Sorte: CriarSorteio(7), Conquistas: FaseMostrar})
	ids := []int64{}
	for _, nome := range []string{"Ana", "Bia", "Érica"} {
		id, ok, err := b.CriarConta(nome, "senha-de-teste")
		if err != nil || !ok {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	for _, s := range []string{
		`UPDATE contas SET email = 'ana@exemplo.com', email_verificado_em = 15 WHERE id = 1`,
		`UPDATE contas SET tem_senha = 0, argon = '!sem-senha!', sal = '' WHERE id = 2`,
		`INSERT INTO identidades_sociais (provedor, sujeito, conta, email, criado, ultimo_uso) VALUES ('google', 'sub-google-bia', 2, 'bia@gmail.com', 16, 17)`,
		`INSERT INTO tokens_recuperacao (token, conta, tipo, email, criado, expira, usado_em) VALUES ('hash-tok-rec', 1, 'recuperar_senha', 'ana@exemplo.com', 18, 9000000000000, NULL)`,
		`INSERT INTO sessoes (token, conta, expira, mfa_em, id_publico, rotulo, criado, ultimo_uso) VALUES ('tok', 1, 9000000000000, 1800000000000, 'ses_ana_1', 'Chrome · Linux', 1799999000000, 1800000000000)`,
		`INSERT INTO mfa_totp (conta, segredo, ativo, ultimo_passo, criado, ativado_em) VALUES (1, 'v1.v1.dek.dados', 1, 60000000, 10, 20), (2, 'v1.v1.dek2.dados2', 0, -1, 11, NULL)`,
		`INSERT INTO mfa_codigos (id, conta, codigo, usado_em, criado) VALUES (55, 1, 'hash-rec-1', NULL, 20), (54, 1, 'hash-rec-2', 30, 20)`,
		`INSERT INTO mfa_dispositivos (token, conta, criado, expira, usado_em, id_publico, rotulo) VALUES ('disp-hash-1', 1, 20, 9000000000000, 25, 'dsp_ana_1', 'Chrome · Linux')`,
		`INSERT INTO eventos_seguranca (id, conta, tipo, detalhe, criado) VALUES (33, 1, 'mfa_ativado', 'Chrome · Linux', 1800000000000)`,
		`INSERT INTO chaves VALUES (2, 'hash-da-chave', 5)`,
		`INSERT INTO oauth_clientes VALUES ('cli', 'Cliente', '["https://x"]', 6)`,
		`INSERT INTO oauth_autorizacoes (id, conta, cliente, escopos, recurso, criado) VALUES (41, 1, 'cli', 'jogar', 'r', 7)`,
		`INSERT INTO oauth_tokens (token, tipo, autorizacao, escopos, expira, usado) VALUES ('ot', 'acesso', 41, 'jogar', 8, 1)`,
		`INSERT INTO personagens (id, dados, salvo, plano_ativo) VALUES (1, '{"id":1,"nome":"Ana","ouro":12,"xp":{"corte":90000},"curva":1,"plano":{"x":"é ?"}}', 9, 1), (2, '{"id":2,"nome":"Bia","ouro":3}', 10, 0)`,
		`INSERT INTO ranking_resumo VALUES (1, 'Ana', 20, '{"id":1}', 9)`,
		`INSERT INTO ofertas (id, vendedor, item, quantidade, preco, criado, lado, vence) VALUES (70, 1, 'cobre', 3, 4, 5, 'compra', 6)`,
		`INSERT INTO negocios (id, item, quantidade, preco, comprador, em) VALUES (90, 'cobre', 1, 2, 2, 3)`,
		`INSERT OR REPLACE INTO mundo VALUES ('prova', '{"a":1}')`,
		`INSERT INTO conquistas VALUES (1, 'c1', 11, 'humano', '{}', 'jogo', NULL), (1, 'c2', 11, 'humano', '{}', 'retroativa', 12)`,
		`INSERT INTO economia VALUES (1800000000000, 'teste', 1, 5000000000, 6)`,
		`INSERT INTO ocorrencias VALUES ('o1', 'lobo', 'chefe', 1, NULL, 'aberta', 2, 3, '{}', 4), ('o2', 'lobo', 'chefe', 1, 8, 'fim', 2, 3, '{}', 4)`,
		`INSERT INTO participacoes VALUES ('o1', 1, 5, 0.125, 1.5, 'humano', '{}', 0, 1, 9)`,
		`INSERT INTO recompensas VALUES ('o1', 1, '{}', '{}', 1, 2, NULL)`,
		`INSERT INTO relatos VALUES (12, 1, NULL, 'bug', 'alta', 'texto', '', 5, NULL)`,
	} {
		if _, err := b.exec(s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
	// Mais de um bloco, com sobra.
	for i := 0; i < importarBloco*2+7; i++ {
		if _, err := b.exec(`INSERT INTO sessoes (token, conta, expira) VALUES (?, 2, ?)`, fmt.Sprintf("s%04d", i), i); err != nil {
			t.Fatal(err)
		}
	}
	return ids[0], ids[1]
}

func TestPostgresImportarSQLite(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "vale com espaço.db")
	ana, _ := sqliteCheio(t, arq)
	antes, err := os.ReadFile(arq)
	if err != nil {
		t.Fatal(err)
	}
	pg, dsn := abrirPostgresTeste(t, true)
	if _, err := ImportarSQLite(arq, dsn); err != nil {
		t.Fatal(err)
	}
	if depois, _ := os.ReadFile(arq); !bytes.Equal(antes, depois) {
		t.Error("o arquivo de origem foi alterado")
	}

	de, err := Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	defer de.Fechar()
	for _, tab := range tabelasImportar {
		quer, veio := linhasDe(t, de, tab), linhasDe(t, pg, tab)
		if len(quer) == 0 {
			t.Errorf("%s: o teste precisa de linhas nesta tabela", tab.nome)
		}
		if strings.Join(quer, "\n") != strings.Join(veio, "\n") {
			t.Errorf("%s diferente:\nSQLite %v\nPostgres %v", tab.nome, quer, veio)
		}
	}
	if id, ok := pg.ContaPorNome("ANA"); !ok || id != ana {
		t.Errorf("a conta da Ana não foi achada: %d %v", id, ok)
	}

	// Os ids novos continuam depois dos copiados, em todas as tabelas que os sorteiam em sequência.
	if id, ok, err := pg.CriarConta("Nova", "senha-de-teste"); err != nil || !ok || id != 4 {
		t.Errorf("conta nova: id=%d ok=%v err=%v", id, ok, err)
	}
	for tab, quer := range map[string]int64{"mfa_codigos": 56, "eventos_seguranca": 34, "oauth_autorizacoes": 42, "ofertas": 71, "negocios": 91, "relatos": 13} {
		var id int64
		if err := pg.queryRow(`SELECT nextval(pg_get_serial_sequence('` + tab + `', 'id'))`).Scan(&id); err != nil || id != quer {
			t.Errorf("%s: próximo id %d, e deveria ser %d (%v)", tab, id, quer, err)
		}
	}

	// Segunda vez: recusa e não mexe em nada.
	if _, err := ImportarSQLite(arq, dsn); err == nil || !strings.Contains(err.Error(), "já tem dados") {
		t.Errorf("deveria recusar um destino com dados: %v", err)
	}
	if _, ok := pg.ContaPorNome("Nova"); !ok {
		t.Error("a recusa mexeu no destino")
	}
}

// Todas as tabelas do PostgreSQL têm de estar na lista, com todas as colunas: uma nova esquecida aqui seria perdida.
func TestPostgresImportarConheceTodasAsColunas(t *testing.T) {
	pg, _ := abrirPostgresTeste(t, true)
	sabe := map[string]bool{}
	for _, tab := range tabelasImportar {
		for _, c := range strings.Split(tab.colunas, ", ") {
			sabe[tab.nome+"."+c] = true
		}
	}
	// schema_migrations é inicializada por Abrir(dsn) no destino e fica de fora de tabelasImportar de propósito.
	linhas, err := pg.query(`SELECT table_name || '.' || column_name FROM information_schema.columns WHERE table_schema = current_schema() AND table_name <> 'schema_migrations'`)
	if err != nil {
		t.Fatal(err)
	}
	defer linhas.Close()
	n := 0
	for linhas.Next() {
		var c string
		if err := linhas.Scan(&c); err != nil {
			t.Fatal(err)
		}
		n++
		if !sabe[c] {
			t.Errorf("tabelasImportar não copia %s", c)
		}
	}
	if n != len(sabe) {
		t.Errorf("o banco tem %d colunas e a lista, %d", n, len(sabe))
	}
}

func TestPostgresImportarFalhaNaoDeixaNada(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "vale.db")
	sqliteCheio(t, arq)
	b, err := Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.CriarConta("érica", "senha-de-teste"); err != nil {
		t.Fatal(err)
	}
	b.Fechar()
	pg, dsn := abrirPostgresTeste(t, true)
	if _, err := ImportarSQLite(arq, dsn); err == nil || !strings.Contains(err.Error(), "Érica e érica") {
		t.Errorf("deveria apontar os nomes repetidos: %v", err)
	}
	var n int
	if err := pg.queryRow(`SELECT COUNT(*) FROM contas`).Scan(&n); err != nil || n != 0 {
		t.Errorf("sobraram %d contas (%v)", n, err)
	}
}

func TestCopiarSQLiteRecusaOQueNaoEDoJogo(t *testing.T) {
	dir := t.TempDir()
	lixo := filepath.Join(dir, "lixo.db")
	if err := os.WriteFile(lixo, []byte("isto não é um banco, é só um texto qualquer"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, arq := range []string{filepath.Join(dir, "nao-existe.db"), dir, lixo} {
		if err := copiarSQLite(arq, filepath.Join(dir, "copia.db")); err == nil {
			t.Errorf("deveria recusar %s", arq)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "nao-existe.db")); err == nil {
		t.Error("criou um banco vazio no lugar do que faltava")
	}
}

// O resumo do ranking nasce antes de o servidor escolher a curva: cada ficha vale pela curva em que está.
func TestRankingResumoUsaACurvaDaFicha(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "vale.db")
	b, err := Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	id, _, err := b.CriarConta("Ana", "senha-de-teste")
	if err != nil {
		t.Fatal(err)
	}
	xp := xpDoNivelNaCurva(20, CURVA_DO_FOLEGO)
	if _, err := b.exec(`INSERT INTO personagens (id, dados, salvo) VALUES (?, ?, 1)`, id, fmt.Sprintf(`{"id":%d,"nome":"Ana","xp":{"corte":%d},"curva":1}`, id, xp)); err != nil {
		t.Fatal(err)
	}
	b.Fechar()
	if b, err = Abrir(arq); err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	var soma int
	if err := b.queryRow(`SELECT soma_niveis FROM ranking_resumo WHERE conta = ?`, id).Scan(&soma); err != nil {
		t.Fatal(err)
	}
	if quer := somaDosNiveisNaCurva(map[Pericia]int{PericiaCorte: xp}, CURVA_DO_FOLEGO); soma != quer {
		t.Errorf("soma dos níveis %d, e deveria ser %d", soma, quer)
	}
}
