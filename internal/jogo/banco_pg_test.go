package jogo

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

var pgSchemaSeq atomic.Uint64

func TestEhPostgresEMascararDSN(t *testing.T) {
	casosPG := []string{
		"postgres://vale:segredo@127.0.0.1:5432/vale?sslmode=disable",
		"postgresql://vale:segredo@postgres:5432/vale",
		"  POSTGRES://u:p@host/db  ",
		"PostgreSQL://host/db",
	}
	for _, c := range casosPG {
		if !EhPostgres(c) {
			t.Fatalf("EhPostgres(%q) = false, esperado true", c)
		}
	}
	casosSQLite := []string{
		"",
		":memory:",
		"dados/vale.db",
		"file:dados/vale.db?mode=ro",
	}
	for _, c := range casosSQLite {
		if EhPostgres(c) {
			t.Fatalf("EhPostgres(%q) = true, esperado false", c)
		}
	}

	mascarado := MascararDSN("postgres://vale:SuperSegredo123@db.local:5432/vale?sslmode=require&password=vazou")
	if strings.Contains(mascarado, "SuperSegredo123") || strings.Contains(mascarado, "vazou") {
		t.Fatalf("MascararDSN vazou senha: %q", mascarado)
	}
	if mascarado != "postgres://vale@db.local:5432/vale" {
		t.Fatalf("MascararDSN inesperado: %q", mascarado)
	}

	malformado := MascararDSN("postgres://vale:s#en@ha@invalida")
	if strings.Contains(malformado, "en@ha") || strings.Contains(malformado, "vale:") {
		t.Fatalf("MascararDSN vazou DSN malformado: %q", malformado)
	}
}

func TestTraduzirQueryPG(t *testing.T) {
	got := traduzirQueryPG(`SELECT id FROM t WHERE a = ? AND b = '?' AND c = 'it''s ?' -- ? comentario` + "\n" + `AND d = ?`)
	want := `SELECT id FROM t WHERE a = $1 AND b = '?' AND c = 'it''s ?' -- ? comentario` + "\n" + `AND d = $2`
	if got != want {
		t.Fatalf("traduzirQueryPG:\ngot:  %s\nwant: %s", got, want)
	}

	ign := traduzirQueryPG(`INSERT OR IGNORE INTO conquistas (conta, id) VALUES (?, ?)`)
	wantIgn := `INSERT INTO conquistas (conta, id) VALUES ($1, $2) ON CONFLICT DO NOTHING`
	if ign != wantIgn {
		t.Fatalf("INSERT OR IGNORE:\ngot:  %s\nwant: %s", ign, wantIgn)
	}

	wo := traduzirQueryPG(`CREATE TABLE IF NOT EXISTS x (a INTEGER PRIMARY KEY) WITHOUT ROWID`)
	if strings.Contains(strings.ToUpper(wo), "WITHOUT ROWID") {
		t.Fatalf("WITHOUT ROWID não removido: %s", wo)
	}
}

func TestEhErroUnique(t *testing.T) {
	if !ehErroUnique(&pgconn.PgError{Code: "23505"}) {
		t.Fatal("deveria reconhecer SQLSTATE 23505")
	}
	if ehErroUnique(&pgconn.PgError{Code: "23503"}) {
		t.Fatal("não deveria tratar FK 23503 como UNIQUE")
	}
	if !ehErroUnique(errors.New("constraint failed: UNIQUE constraint failed: contas.nome")) {
		t.Fatal("deveria reconhecer erro UNIQUE do SQLite")
	}
	if ehErroUnique(nil) || ehErroUnique(errors.New("erro qualquer")) {
		t.Fatal("falso positivo em ehErroUnique")
	}
	if !ehErroFK(&pgconn.PgError{Code: "23503"}) {
		t.Fatal("deveria reconhecer SQLSTATE 23503 em ehErroFK")
	}
	if ehErroFK(&pgconn.PgError{Code: "23505"}) {
		t.Fatal("não deveria tratar UNIQUE 23505 como FK")
	}
	if !ehErroFK(errors.New("constraint failed: FOREIGN KEY constraint failed (787)")) {
		t.Fatal("deveria reconhecer erro FK do SQLite")
	}
	if ehErroFK(nil) || ehErroFK(errors.New("erro qualquer")) {
		t.Fatal("falso positivo em ehErroFK")
	}
}

func dsnPostgresTeste(t *testing.T) string {
	t.Helper()
	if dsn := strings.TrimSpace(os.Getenv("TEST_DATABASE_URL")); EhPostgres(dsn) {
		return dsn
	}
	if dsn := strings.TrimSpace(os.Getenv("DATABASE_URL")); EhPostgres(dsn) {
		return dsn
	}
	t.Skip("TEST_DATABASE_URL (ou DATABASE_URL postgres://) não definido; pulando testes PostgreSQL")
	return ""
}

func abrirPostgresTeste(t *testing.T, manterScrypt bool) (*Banco, string) {
	t.Helper()
	baseDSN := dsnPostgresTeste(t)

	adminDB, err := sql.Open("pgx", baseDSN)
	if err != nil {
		t.Fatalf("abrir admin postgres: %v", err)
	}
	seq := pgSchemaSeq.Add(1)
	schema := fmt.Sprintf("vale_test_%d_%d", time.Now().UnixNano(), seq)
	if _, err := adminDB.Exec("CREATE SCHEMA " + schema); err != nil {
		adminDB.Close()
		t.Fatalf("CREATE SCHEMA %s: %v", schema, err)
	}
	t.Cleanup(func() {
		_, _ = adminDB.Exec("DROP SCHEMA IF EXISTS " + schema + " CASCADE")
		_ = adminDB.Close()
	})

	u, err := url.Parse(baseDSN)
	if err != nil {
		t.Fatalf("parse DSN: %v", err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	dsnSchema := u.String()

	b, err := AbrirOpcoes(dsnSchema, manterScrypt)
	if err != nil {
		t.Fatalf("AbrirOpcoes(%s): %v", MascararDSN(dsnSchema), err)
	}
	t.Cleanup(func() { _ = b.Fechar() })
	return b, dsnSchema
}

func TestPostgresEsquemaEIdempotencia(t *testing.T) {
	b, dsn := abrirPostgresTeste(t, true)
	if !b.EhPostgres() {
		t.Fatal("EhPostgres() deveria ser true")
	}
	if b.DBLeitura() != b.DB {
		t.Fatal("PostgreSQL deve reutilizar b.DB em DBLeitura()")
	}

	tabelas := []string{
		"contas", "sessoes", "mfa_totp", "mfa_codigos", "mfa_dispositivos", "eventos_seguranca", "chaves",
		"oauth_clientes", "oauth_autorizacoes", "oauth_tokens",
		"identidades_sociais", "tokens_recuperacao",
		"personagens", "ranking_resumo",
		"ofertas", "negocios", "mundo",
		"conquistas", "economia", "ocorrencias", "participacoes", "recompensas", "relatos",
		"schema_migrations",
	}
	for _, tab := range tabelas {
		var existe int
		if err := b.DB.QueryRow(
			`SELECT 1 FROM information_schema.tables WHERE table_schema = current_schema() AND table_name = $1`,
			tab,
		).Scan(&existe); err != nil {
			t.Fatalf("tabela %s ausente no PostgreSQL: %v", tab, err)
		}
	}

	indices := []string{
		"idx_contas_nome_lower",
		"idx_contas_email",
		"idx_identidades_sociais_conta",
		"idx_identidades_sociais_conta_provedor",
		"idx_tokens_recuperacao_conta",
		"idx_tokens_recuperacao_expira",
		"idx_sessoes_conta_id_publico",
		"idx_mfa_codigos_conta",
		"idx_mfa_dispositivos_conta",
		"idx_mfa_dispositivos_expira",
		"idx_mfa_dispositivos_conta_id_publico",
		"idx_eventos_seguranca_conta",
		"idx_personagens_salvo",
		"idx_personagens_plano_ativo",
		"idx_ranking_resumo_soma",
		"ofertas_item",
		"ofertas_dono",
		"idx_ofertas_vence",
		"negocios_item",
		"negocios_comprador",
		"idx_negocios_em",
		"oauth_tokens_da_autorizacao",
		"idx_oauth_tokens_expira",
		"idx_contas_apagar_em",
		"ocorrencias_modelo",
		"ocorrencias_abertas",
		"ocorrencias_semana",
		"participacoes_conta",
		"recompensas_pendentes",
	}
	for _, idx := range indices {
		var nome string
		if err := b.DB.QueryRow(
			`SELECT indexname FROM pg_indexes WHERE schemaname = current_schema() AND indexname = $1`,
			idx,
		).Scan(&nome); err != nil || nome != idx {
			t.Fatalf("índice %s ausente no PostgreSQL: err=%v", idx, err)
		}
	}

	// Reabrir o mesmo schema deve ser 100% idempotente.
	b2, err := Abrir(dsn)
	if err != nil {
		t.Fatalf("reabrir schema PostgreSQL: %v", err)
	}
	defer b2.Fechar()
}

func TestPostgresContasLoginSessoesCacheEChaves(t *testing.T) {
	b, dsn := abrirPostgresTeste(t, true)

	ana, ok, err := b.CriarConta("Ana", "segredo-forte")
	if err != nil || !ok || ana <= 0 {
		t.Fatalf("CriarConta Ana: id=%d ok=%v err=%v", ana, ok, err)
	}
	if _, ok, err := b.CriarConta("ana", "outra"); err != nil || ok {
		t.Fatalf("nome duplicado case-insensitive deveria ser recusado: ok=%v err=%v", ok, err)
	}
	if _, ok, err := b.ConferirSenha("Ana", "errada"); err != nil || ok {
		t.Fatalf("senha errada aceita: ok=%v err=%v", ok, err)
	}
	if gotID, ok := b.Login("ANA", "segredo-forte"); !ok || gotID != ana {
		t.Fatalf("Login case-insensitive falhou: id=%d ok=%v", gotID, ok)
	}
	if gotID, ok := b.ContaPorNome("aNa"); !ok || gotID != ana {
		t.Fatalf("ContaPorNome case-insensitive falhou: id=%d ok=%v", gotID, ok)
	}
	if nome, ok := b.NomeDaConta(ana); !ok || nome != "Ana" {
		t.Fatalf("NomeDaConta = %q %v, esperado Ana", nome, ok)
	}

	// Migração de conta legada (scrypt sem argon) -> Argon2id e aposentadoria de scrypt.
	velhoHash, err := ScryptAntigo("legada123", "sal-pg-1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.DB.Exec(
		`INSERT INTO contas (nome, senha, sal, argon, criado) VALUES ('Legada', $1, 'sal-pg-1', NULL, 0)`,
		velhoHash,
	); err != nil {
		t.Fatalf("inserir conta legada: %v", err)
	}
	if n := b.SenhasAntigas(); n != 1 {
		t.Fatalf("SenhasAntigas = %d, esperado 1", n)
	}
	legID, ok, err := b.ConferirSenha("legada", "legada123")
	if err != nil || !ok || legID == 0 {
		t.Fatalf("login legado falhou: id=%d ok=%v err=%v", legID, ok, err)
	}
	if n := b.SenhasAntigas(); n != 0 {
		t.Fatalf("SenhasAntigas pós-migração = %d, esperado 0", n)
	}
	bNoScrypt, err := AbrirOpcoes(dsn, false)
	if err != nil {
		t.Fatalf("reabrir manterScrypt=false: %v", err)
	}
	var sal string
	if err := bNoScrypt.DB.QueryRow(`SELECT sal FROM contas WHERE id = $1`, legID).Scan(&sal); err != nil {
		bNoScrypt.Fechar()
		t.Fatal(err)
	}
	bNoScrypt.Fechar()
	if sal != "" {
		t.Fatalf("manterScrypt=false deveria aposentar sal scrypt: %q", sal)
	}

	// Sessões, cache miss e evicção síncrona.
	bia, ok, err := b.CriarConta("Bia", "senha-bia")
	if err != nil || !ok {
		t.Fatalf("CriarConta Bia: ok=%v err=%v", ok, err)
	}
	tok1, err := b.CriarSessao(ana)
	if err != nil || tok1 == "" {
		t.Fatalf("CriarSessao tok1: %v", err)
	}
	tok2, err := b.CriarSessao(ana)
	if err != nil {
		t.Fatalf("CriarSessao tok2: %v", err)
	}
	tokB, err := b.CriarSessao(bia)
	if err != nil {
		t.Fatalf("CriarSessao tokB: %v", err)
	}

	if c, ok := b.ContaDaSessaoRapida(tok1); !ok || c != ana {
		t.Fatalf("ContaDaSessaoRapida(tok1) = %d %v", c, ok)
	}
	// Cache miss recarrega do PostgreSQL.
	b.sessoesCache.Delete(resumo(tok1))
	if c, ok := b.ContaDaSessaoRapida(tok1); !ok || c != ana {
		t.Fatalf("cache miss tok1 falhou: %d %v", c, ok)
	}

	if err := b.EncerrarSessao(tok1); err != nil {
		t.Fatal(err)
	}
	if _, ok := b.ContaDaSessaoRapida(tok1); ok {
		t.Fatal("tok1 deveria ter sido evictado")
	}
	if c, ok := b.ContaDaSessaoRapida(tok2); !ok || c != ana {
		t.Fatalf("tok2 deveria continuar válido: %d %v", c, ok)
	}
	if err := b.EncerrarSessoesDaConta(ana); err != nil {
		t.Fatal(err)
	}
	if _, ok := b.ContaDaSessaoRapida(tok2); ok {
		t.Fatal("tok2 deveria ter sido evictado por EncerrarSessoesDaConta")
	}

	tok3, _ := b.CriarSessao(ana)
	if err := b.AlterarSenha(ana, "nova-senha-pg"); err != nil {
		t.Fatal(err)
	}
	if _, ok := b.ContaDaSessaoRapida(tok3); ok {
		t.Fatal("AlterarSenha deveria invalidar tok3")
	}
	if id, ok, err := b.ConferirSenha("Ana", "nova-senha-pg"); err != nil || !ok || id != ana {
		t.Fatalf("login com nova senha falhou: id=%d ok=%v err=%v", id, ok, err)
	}

	// Chaves de agente (upsert ON CONFLICT).
	if b.TemChave(ana) {
		t.Fatal("não deveria ter chave antes de gerar")
	}
	c1, err := b.GerarChave(ana)
	if err != nil || !strings.HasPrefix(c1, "eco_") {
		t.Fatalf("GerarChave: %q %v", c1, err)
	}
	if !b.TemChave(ana) {
		t.Fatal("TemChave deveria ser true")
	}
	if got, ok := b.ContaDaChave(c1); !ok || got != ana {
		t.Fatalf("ContaDaChave(c1) = %d %v", got, ok)
	}
	c2, err := b.GerarChave(ana)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := b.ContaDaChave(c1); ok {
		t.Fatal("chave antiga deveria ter sido substituída")
	}
	if got, ok := b.ContaDaChave(c2); !ok || got != ana {
		t.Fatalf("ContaDaChave(c2) = %d %v", got, ok)
	}
	if err := b.RevogarChave(ana); err != nil || b.TemChave(ana) {
		t.Fatalf("RevogarChave: err=%v tem=%v", err, b.TemChave(ana))
	}

	// RemoverConta limpa cache e cascata no DB.
	if err := b.RemoverConta(bia); err != nil {
		t.Fatal(err)
	}
	if _, ok := b.ContaDaSessaoRapida(tokB); ok {
		t.Fatal("RemoverConta deveria invalidar tokB")
	}
}

func TestPostgresPersonagensSalvarLoteRankingETransacao(t *testing.T) {
	b, dsn := abrirPostgresTeste(t, true)
	ana, _, err := b.CriarConta("Ana", "s1")
	if err != nil {
		t.Fatal(err)
	}
	bia, _, err := b.CriarConta("Bia", "s2")
	if err != nil {
		t.Fatal(err)
	}
	caio, _, err := b.CriarConta("Caio", "s3")
	if err != nil {
		t.Fatal(err)
	}

	if d, err := b.CarregarPersonagem(ana); err != nil || d != nil {
		t.Fatalf("personagem inexistente deveria retornar (nil, nil): %+v %v", d, err)
	}

	// Salvar + ComPlanoAtivo (sem plano, plano: null, plano: objeto).
	if err := b.Salvar(ana, map[string]any{"id": ana, "nome": "Ana"}); err != nil {
		t.Fatal(err)
	}
	if err := b.Salvar(bia, map[string]any{"id": bia, "nome": "Bia", "plano": nil}); err != nil {
		t.Fatal(err)
	}
	if err := b.Salvar(caio, map[string]any{"id": caio, "nome": "Caio", "plano": map[string]any{"indice": 0}}); err != nil {
		t.Fatal(err)
	}
	comPlano, err := b.ComPlanoAtivo()
	if err != nil || len(comPlano) != 1 || comPlano[0] != caio {
		t.Fatalf("ComPlanoAtivo = %v, err=%v (esperado [%d])", comPlano, err, caio)
	}

	// SalvarLote + RankingResumo + ConcorrentesRapido.
	dAna := &DadosPersonagem{
		ID:       ana,
		Nome:     "Ana",
		XP:       map[Pericia]int{PericiaCombate: XpDoNivel(12), PericiaCorte: XpDoNivel(8)},
		XpModo:   XpPorModo{"h": {PericiaCombate: XpDoNivel(12)}},
		Historia: &HistoriaDeVida{Balanco: Balanco{Abates: map[string]int{"guardiao": 3, "rato": 999}}},
		Mochila:  map[string]int{"pao": 5},
	}
	dBia := &DadosPersonagem{
		ID:   bia,
		Nome: "Bia",
		XP:   map[Pericia]int{PericiaCombate: XpDoNivel(25)},
	}
	if err := b.SalvarLote([]*DadosPersonagem{dAna, dBia}); err != nil {
		t.Fatalf("SalvarLote: %v", err)
	}
	carregada, err := b.CarregarPersonagem(ana)
	if err != nil || carregada == nil || carregada.Nome != "Ana" {
		t.Fatalf("CarregarPersonagem: %+v err=%v", carregada, err)
	}

	concs, err := b.ConcorrentesRapido()
	if err != nil || len(concs) != 3 {
		t.Fatalf("ConcorrentesRapido: len=%d err=%v", len(concs), err)
	}
	if concs[0].ID != bia || concs[1].ID != ana {
		t.Fatalf("ordem ranking esperada [bia, ana, ...], veio [%d, %d]", concs[0].ID, concs[1].ID)
	}
	if concs[1].Historia == nil || concs[1].Historia.Abates["guardiao"] != 3 || concs[1].Historia.Abates["rato"] != 0 {
		t.Fatalf("abates no ranking_resumo deveriam filtrar só chefes: %+v", concs[1].Historia)
	}

	rankRaw, err := b.Ranking()
	if err != nil || len(rankRaw) != 3 {
		t.Fatalf("Ranking: len=%d err=%v", len(rankRaw), err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(rankRaw[0].Dados, &parsed); err != nil {
		t.Fatalf("Ranking JSON inválido: %v", err)
	}

	// Backfill preguiçoso de ranking_resumo ao reabrir.
	if _, err := b.DB.Exec(`DELETE FROM ranking_resumo`); err != nil {
		t.Fatal(err)
	}
	b2, err := Abrir(dsn)
	if err != nil {
		t.Fatalf("reabrir backfill: %v", err)
	}
	defer b2.Fechar()
	concs2, err := b2.RankingResumo()
	if err != nil || len(concs2) != 3 {
		t.Fatalf("backfill ranking_resumo: len=%d err=%v", len(concs2), err)
	}

	// Transacao: rollback por erro, aninhada e rollback por pânico.
	errRollback := b.Transacao(func() error {
		if err := b.Gravar("chave_desfazer", "valor_ruim"); err != nil {
			return err
		}
		return errors.New("forçar rollback")
	})
	if errRollback == nil {
		t.Fatal("esperava erro na transação")
	}
	if b.Ler("chave_desfazer", nil) {
		t.Fatal("rollback por erro não desfez gravação no PostgreSQL")
	}

	if err := b.Transacao(func() error {
		return b.Transacao(func() error {
			return b.Gravar("chave_aninhada", 42)
		})
	}); err != nil {
		t.Fatalf("transação aninhada: %v", err)
	}
	var val int
	if !b.Ler("chave_aninhada", &val) || val != 42 {
		t.Fatalf("transação aninhada não persistiu: %d", val)
	}

	if err := b.Transacao(func() error {
		_ = b.Gravar("chave_panico", 99)
		panic("falha simulada")
	}); err == nil {
		t.Fatal("pânico em Transacao deveria retornar erro")
	}
	if b.Ler("chave_panico", nil) {
		t.Fatal("rollback por pânico não desfez gravação")
	}
}

func TestPostgresMercadoOfertasENegocios(t *testing.T) {
	b, _ := abrirPostgresTeste(t, true)
	ana, _, _ := b.CriarConta("Ana", "s")
	bia, _, _ := b.CriarConta("Bia", "s")
	now := time.Now().UnixMilli()
	vence := now + msPorDia

	id1, err := b.CriarOferta(LadoVenda, ana, "trigo", 5, 10, now, vence)
	if err != nil || id1 <= 0 {
		t.Fatalf("CriarOferta 1: id=%d err=%v", id1, err)
	}
	if _, err := b.CriarOferta(LadoVenda, ana, "trigo", 3, 8, now, vence); err != nil {
		t.Fatal(err)
	}
	if _, err := b.CriarOferta(LadoCompra, bia, "trigo", 4, 12, now, vence); err != nil {
		t.Fatal(err)
	}
	if _, err := b.CriarOferta(LadoVenda, bia, "pedra", 1, 5, now, vence); err != nil {
		t.Fatal(err)
	}

	todas, err := b.Ofertas("", 0)
	if err != nil || len(todas) != 4 {
		t.Fatalf("Ofertas todas: len=%d err=%v", len(todas), err)
	}
	trigo, err := b.Ofertas("trigo", 1)
	if err != nil || len(trigo) != 2 || trigo[0].Lado != LadoVenda || trigo[0].Preco != 8 || trigo[1].Lado != LadoCompra || trigo[1].Preco != 12 {
		t.Fatalf("Ofertas trigo: %+v err=%v", trigo, err)
	}
	if o, ok := b.Oferta(id1); !ok || o.Quantidade != 5 {
		t.Fatalf("Oferta(id1): %+v %v", o, ok)
	}
	if deAna, err := b.OfertasDe(ana); err != nil || len(deAna) != 2 {
		t.Fatalf("OfertasDe: len=%d err=%v", len(deAna), err)
	}
	if venc, err := b.Vencidas(vence); err != nil || len(venc) != 4 {
		t.Fatalf("Vencidas: len=%d err=%v", len(venc), err)
	}
	if cp, err := b.Contrapartes(LadoVenda, "trigo", 9, ana); err != nil || len(cp) != 1 || cp[0].Dono != bia {
		t.Fatalf("Contrapartes venda: %+v err=%v", cp, err)
	}
	if cp, err := b.Contrapartes(LadoCompra, "pedra", 12, ana); err != nil || len(cp) != 1 || cp[0].Preco != 5 {
		t.Fatalf("Contrapartes compra: %+v err=%v", cp, err)
	}
	if precos, err := b.MelhoresPrecos(); err != nil || len(precos) != 3 {
		t.Fatalf("MelhoresPrecos: %+v err=%v", precos, err)
	}

	if err := b.BaixarOferta(id1, 2); err != nil {
		t.Fatal(err)
	}
	if o, ok := b.Oferta(id1); !ok || o.Quantidade != 3 {
		t.Fatalf("BaixarOferta parcial: %+v %v", o, ok)
	}
	if err := b.BaixarOferta(id1, 3); err != nil {
		t.Fatal(err)
	}
	if _, ok := b.Oferta(id1); ok {
		t.Fatal("BaixarOferta total deveria apagar oferta")
	}

	if err := b.RegistrarNegocio("trigo", 2, 10, bia, now); err != nil {
		t.Fatal(err)
	}
	if err := b.RegistrarNegocio("trigo", 2, 14, bia, now+1); err != nil {
		t.Fatal(err)
	}
	if err := b.RegistrarNegocio("trigo", 1, 99, bia, now-1000); err != nil {
		t.Fatal(err)
	}
	if n, err := b.CompradoDesde(bia, "trigo", now); err != nil || n != 2 {
		t.Fatalf("CompradoDesde = %d, err=%v", n, err)
	}
	hist, err := b.Historico(now - 1)
	if err != nil || len(hist) != 1 || hist[0].Volume != 4 || hist[0].Media != 12 || hist[0].Ultimo != 99 {
		t.Fatalf("Historico: %+v err=%v", hist, err)
	}
	if err := b.EsquecerNegocios(now + 10_000); err != nil {
		t.Fatal(err)
	}
	if hist, err := b.Historico(0); err != nil || len(hist) != 0 {
		t.Fatalf("Historico pós-limpeza: %+v err=%v", hist, err)
	}
}

func TestPostgresConquistasEventosEconomiaERecompensas(t *testing.T) {
	b, _ := abrirPostgresTeste(t, true)
	ana, _, _ := b.CriarConta("Ana", "s")
	morador, _, _ := b.CriarConta("Morador1", "s")
	now := time.Now().UnixMilli()

	// Personagens + conquistas (exercitando também normalização INSERT OR IGNORE usada por feitos.go).
	if err := b.Salvar(ana, &DadosPersonagem{ID: ana, Nome: "Ana"}); err != nil {
		t.Fatal(err)
	}
	if err := b.Salvar(morador, &DadosPersonagem{ID: morador, Nome: "Morador1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.exec(`INSERT OR IGNORE INTO conquistas (conta, id, em, modo, modos, origem) VALUES (?, ?, ?, ?, ?, ?)`,
		ana, "coleta_1", now, "h", "[1,0,0,0,0]", "jogo"); err != nil {
		t.Fatalf("inserir conquista: %v", err)
	}
	// Duplicata ignorada sem erro.
	resDup, err := b.exec(`INSERT OR IGNORE INTO conquistas (conta, id, em, modo, modos, origem) VALUES (?, ?, ?, ?, ?, ?)`,
		ana, "coleta_1", now, "h", "[1,0,0,0,0]", "jogo")
	if err != nil {
		t.Fatalf("duplicata conquista: %v", err)
	}
	if n, _ := resDup.RowsAffected(); n != 0 {
		t.Fatalf("duplicata conquista afetou %d linhas, esperado 0", n)
	}

	todos, nomes, ativos, porId, err := b.ContagemFeitos(now-60_000, map[int64]bool{morador: true})
	if err != nil {
		t.Fatalf("ContagemFeitos: %v", err)
	}
	if len(todos) != 1 || todos[0].Conta != ana || todos[0].ID != "coleta_1" || todos[0].Modo != ModoConquista("h") {
		t.Fatalf("ContagemFeitos todos: %+v", todos)
	}
	if nomes[ana] != "Ana" || ativos != 1 || porId["coleta_1"] != 1 {
		t.Fatalf("ContagemFeitos resumo: nomes=%v ativos=%d porId=%v", nomes, ativos, porId)
	}

	// Economia (acumulação em ON CONFLICT).
	if err := b.SomarEconomia(20260101, "venda", false, 100, 10); err != nil {
		t.Fatal(err)
	}
	if err := b.SomarEconomia(20260101, "venda", false, 50, 5); err != nil {
		t.Fatal(err)
	}
	econ, err := b.Economia(20260101)
	if err != nil || len(econ) != 1 || econ[0].Criado != 150 || econ[0].Destruido != 15 {
		t.Fatalf("Economia: %+v err=%v", econ, err)
	}

	// Ocorrências e participações.
	oc := LinhaOcorrencia{
		ID: "oc_1", Modelo: "invasao", Categoria: "mundo",
		Inicio: now, Estado: "ativa", Fase: 1, Semana: 12, Dados: "{}", Salvo: now,
	}
	if err := b.GravarOcorrencia(oc); err != nil {
		t.Fatalf("GravarOcorrencia aberta: %v", err)
	}
	if !b.ExisteOcorrencia("oc_1") {
		t.Fatal("ExisteOcorrencia deveria ser true")
	}
	abertas, err := b.OcorrenciasAbertas()
	if err != nil || len(abertas) != 1 {
		t.Fatalf("OcorrenciasAbertas: %+v err=%v", abertas, err)
	}
	fim := now + 5000
	oc.Fim = &fim
	oc.Estado = "concluida"
	oc.Fase = 2
	if err := b.GravarOcorrencia(oc); err != nil {
		t.Fatalf("GravarOcorrencia fechar: %v", err)
	}
	// Nova tentativa após fechada NÃO pode sobrescrever estado (WHERE ocorrencias.fim IS NULL).
	oc.Estado = "cancelada"
	if err := b.GravarOcorrencia(oc); err != nil {
		t.Fatalf("GravarOcorrencia pós-fechada: %v", err)
	}
	ult, ok := b.UltimaOcorrencia("invasao")
	if !ok || ult.Estado != "concluida" || ult.Fim == nil || *ult.Fim != fim {
		t.Fatalf("UltimaOcorrencia: %+v %v", ult, ok)
	}

	if err := b.RegistrarParticipacao(LinhaParticipacao{
		Ocorrencia: "oc_1", Conta: ana, Nivel: 15, Contribuicao: 0.75, Desempenho: 1.25,
		Modo: "h", Modos: `{"h":1}`, Mortes: 0, Elegivel: 1, Pontos: 120,
	}); err != nil {
		t.Fatalf("RegistrarParticipacao: %v", err)
	}
	if parts, err := b.ParticipacoesDaSemana(12, nil); err != nil || len(parts) != 1 {
		t.Fatalf("ParticipacoesDaSemana(nil): %+v err=%v", parts, err)
	}
	if parts, err := b.ParticipacoesDaSemana(12, &ana); err != nil || len(parts) != 1 || parts[0].Nome != "Ana" {
		t.Fatalf("ParticipacoesDaSemana(&ana): %+v err=%v", parts, err)
	}
	if ults, err := b.UltimasParticipacoes(ana, 5); err != nil || len(ults) != 1 {
		t.Fatalf("UltimasParticipacoes: %+v err=%v", ults, err)
	}
	if vits, err := b.VitoriasDesde(ana, "invasao", now); err != nil || vits != 1 {
		t.Fatalf("VitoriasDesde = %d (err=%v), esperado 1", vits, err)
	}

	// Recompensas.
	criada, err := b.CriarRecompensa("oc_1", ana, `{"ouro":50}`, `{"pao":2}`, now)
	if err != nil || !criada {
		t.Fatalf("CriarRecompensa 1: criada=%v err=%v", criada, err)
	}
	criadaDup, err := b.CriarRecompensa("oc_1", ana, `{"ouro":50}`, `{"pao":2}`, now)
	if err != nil || criadaDup {
		t.Fatalf("CriarRecompensa duplicata: criada=%v err=%v", criadaDup, err)
	}
	if rec, ok := b.Recompensa("oc_1", ana); !ok || rec.Premio != `{"ouro":50}` {
		t.Fatalf("Recompensa: %+v %v", rec, ok)
	}
	if pends, err := b.RecompensasPendentes(ana); err != nil || len(pends) != 1 {
		t.Fatalf("RecompensasPendentes: %+v err=%v", pends, err)
	}
	if contasPend, err := b.ContasComPendencia(); err != nil || len(contasPend) != 1 || contasPend[0] != ana {
		t.Fatalf("ContasComPendencia: %v err=%v", contasPend, err)
	}
	if !b.MarcarPaga("oc_1", ana, now+10) || b.MarcarPaga("oc_1", ana, now+20) {
		t.Fatal("MarcarPaga deveria retornar true só na primeira vez")
	}
	if err := b.BaixarRecompensa("oc_1", ana, `{"pao":1}`, nil); err != nil {
		t.Fatal(err)
	}
	entr := now + 30
	if err := b.BaixarRecompensa("oc_1", ana, `{}`, &entr); err != nil {
		t.Fatal(err)
	}
	if pends, err := b.RecompensasPendentes(ana); err != nil || len(pends) != 0 {
		t.Fatalf("RecompensasPendentes pós-entrega: %+v err=%v", pends, err)
	}
}

func TestPostgresOAuth(t *testing.T) {
	b, _ := abrirPostgresTeste(t, true)
	conta, ok, err := b.CriarConta("AnaOAuth", "senha-forte-oauth")
	if err != nil || !ok {
		t.Fatalf("CriarConta: ok=%v err=%v", ok, err)
	}
	now := time.Now().UnixMilli()
	if !b.CriarClienteOAuth("vc_pg", "AppPG", []string{"http://127.0.0.1/cb"}, now-100*msPorDia) {
		t.Fatal("CriarClienteOAuth falhou")
	}
	cli, ok := b.ClienteOAuth("vc_pg")
	if !ok || cli.Nome != "AppPG" || len(cli.Redirects) != 1 {
		t.Fatalf("ClienteOAuth: %+v %v", cli, ok)
	}
	authID, err := b.CriarAutorizacao(conta, "vc_pg", "vale:ler vale:jogar", "https://vale.exemplo/mcp", now)
	if err != nil || authID <= 0 {
		t.Fatalf("CriarAutorizacao: id=%d err=%v", authID, err)
	}
	if lista := b.Autorizacoes(conta); len(lista) != 1 || lista[0].ID != authID {
		t.Fatalf("Autorizacoes: %+v", lista)
	}
	if err := b.GuardarTokenOAuth("vat_pg", "acesso", authID, "vale:ler", now+60_000); err != nil {
		t.Fatal(err)
	}
	if err := b.GuardarTokenOAuth("vrt_pg", "renovacao", authID, "vale:ler vale:jogar", now+120_000); err != nil {
		t.Fatal(err)
	}
	row, ok := b.TokenOAuth("vrt_pg", "renovacao")
	if !ok || row.Usado != 0 || row.Conta != conta || row.Cliente != "vc_pg" {
		t.Fatalf("TokenOAuth: %+v %v", row, ok)
	}
	if gastou, err := b.GastarTokenOAuth("vat_pg"); err != nil || gastou {
		t.Fatalf("GastarTokenOAuth não deveria gastar access token: gastou=%v err=%v", gastou, err)
	}
	if gastou, err := b.GastarTokenOAuth("vrt_pg"); err != nil || !gastou {
		t.Fatalf("GastarTokenOAuth primeira chamada: gastou=%v err=%v", gastou, err)
	}
	if gastou, err := b.GastarTokenOAuth("vrt_pg"); err != nil || gastou {
		t.Fatalf("GastarTokenOAuth segunda chamada deveria devolver false: gastou=%v err=%v", gastou, err)
	}
	if row2, ok := b.TokenOAuth("vrt_pg", "renovacao"); !ok || row2.Usado != 1 {
		t.Fatalf("GastarTokenOAuth: %+v %v", row2, ok)
	}
	b.LimparOAuth(now + 90_000)
	if _, ok := b.TokenOAuth("vat_pg", "acesso"); ok {
		t.Fatal("token vencido deveria ter sido limpo")
	}
	if _, ok := b.TokenOAuth("vrt_pg", "renovacao"); !ok {
		t.Fatal("token ainda válido não deveria ter sido limpo")
	}
	if gotConta, ok := b.ApagarAutorizacao(authID); !ok || gotConta != conta {
		t.Fatalf("ApagarAutorizacao: conta=%d ok=%v", gotConta, ok)
	}
	if _, ok := b.TokenOAuth("vrt_pg", "renovacao"); ok {
		t.Fatal("tokens deveriam ter sido apagados em cascata")
	}
	if err := b.GuardarTokenOAuth("vat_pg_orfao", "acesso", authID, "vale:ler", now+60_000); !errors.Is(err, ErrAutorizacaoInvalida) {
		t.Fatalf("GuardarTokenOAuth em autorização apagada deveria devolver ErrAutorizacaoInvalida, veio %v", err)
	}
	b.LimparOAuth(now + 200*msPorDia)
	if _, ok := b.ClienteOAuth("vc_pg"); ok {
		t.Fatal("cliente inativo há >90 dias deveria ter sido limpo")
	}
}

func TestPostgresOAuthGastarConcorrente(t *testing.T) {
	b, _ := abrirPostgresTeste(t, true)
	conta, ok, err := b.CriarConta("AnaOAuthConc", "senha-forte-oauth")
	if err != nil || !ok {
		t.Fatalf("CriarConta: ok=%v err=%v", ok, err)
	}
	now := time.Now().UnixMilli()
	if !b.CriarClienteOAuth("vc_pg_conc", "AppPGConc", []string{"http://127.0.0.1/cb"}, now) {
		t.Fatal("CriarClienteOAuth falhou")
	}
	authID, err := b.CriarAutorizacao(conta, "vc_pg_conc", "vale:ler", "https://vale.exemplo/mcp", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.GuardarTokenOAuth("vrt_pg_conc", "renovacao", authID, "vale:ler", now+120_000); err != nil {
		t.Fatal(err)
	}

	const n = 16
	largada := make(chan struct{})
	var wg sync.WaitGroup
	var vencedores atomic.Int32
	errCh := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-largada
			gastou, err := b.GastarTokenOAuth("vrt_pg_conc")
			if err != nil {
				errCh <- err
				return
			}
			if gastou {
				vencedores.Add(1)
			}
		}()
	}
	close(largada)
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("GastarTokenOAuth concorrente PG retornou erro: %v", err)
	}
	if got := vencedores.Load(); got != 1 {
		t.Fatalf("PostgreSQL: esperava exatamente 1 vencedor ao gastar refresh token, veio %d", got)
	}
}

func TestPostgresConcorrenciaRace(t *testing.T) {
	b, _ := abrirPostgresTeste(t, true)
	const nContas = 6
	ids := make([]int64, nContas)
	for i := 0; i < nContas; i++ {
		id, ok, err := b.CriarConta(fmt.Sprintf("Jog%d", i), "senha-concorrente")
		if err != nil || !ok {
			t.Fatalf("CriarConta Jog%d: ok=%v err=%v", i, ok, err)
		}
		ids[i] = id
		if err := b.SalvarPersonagem(id, &DadosPersonagem{
			ID:   id,
			Nome: fmt.Sprintf("Jog%d", i),
			XP:   map[Pericia]int{PericiaCombate: XpDoNivel(5 + i)},
		}); err != nil {
			t.Fatal(err)
		}
	}

	var wg sync.WaitGroup
	errCh := make(chan error, 64)
	report := func(err error) {
		if err != nil {
			select {
			case errCh <- err:
			default:
			}
		}
	}

	// Escritores de SalvarLote concorrentes com leitores de ranking/sessões/mercado.
	for g := 0; g < 2; g++ {
		g := g
		wg.Add(1)
		go func() {
			defer wg.Done()
			for iter := 0; iter < 15; iter++ {
				lote := make([]*DadosPersonagem, 0, 3)
				for j := 0; j < 3; j++ {
					idx := g*3 + j
					lote = append(lote, &DadosPersonagem{
						ID:   ids[idx],
						Nome: fmt.Sprintf("Jog%d", idx),
						XP:   map[Pericia]int{PericiaCombate: XpDoNivel(6 + idx + (iter % 4))},
					})
				}
				report(b.SalvarLote(lote))
			}
		}()
	}

	// Leitores de ranking e conquistas sem trava global.
	for g := 0; g < 2; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for iter := 0; iter < 25; iter++ {
				if _, err := b.ConcorrentesRapido(); err != nil {
					report(err)
					return
				}
				if _, _, _, _, err := b.ContagemFeitos(0, nil); err != nil {
					report(err)
					return
				}
			}
		}()
	}

	// Ciclo de sessões + cache sync.Map concorrente.
	for g := 0; g < 2; g++ {
		id := ids[g]
		wg.Add(1)
		go func() {
			defer wg.Done()
			for iter := 0; iter < 20; iter++ {
				tok, err := b.CriarSessao(id)
				if err != nil {
					report(err)
					return
				}
				if got, ok := b.ContaDaSessaoRapida(tok); !ok || got != id {
					report(fmt.Errorf("sessão inválida: got=%d ok=%v want=%d", got, ok, id))
					return
				}
				if err := b.EncerrarSessao(tok); err != nil {
					report(err)
					return
				}
			}
		}()
	}

	// Mercado + economia + mundo concorrentes.
	wg.Add(1)
	go func() {
		defer wg.Done()
		now := time.Now().UnixMilli()
		for iter := 0; iter < 15; iter++ {
			oid, err := b.CriarOferta(LadoVenda, ids[0], "trigo", 2, int64(10+iter), now, now+msPorDia)
			if err != nil {
				report(err)
				return
			}
			if _, err := b.Ofertas("trigo", 5); err != nil {
				report(err)
				return
			}
			if err := b.BaixarOferta(oid, 2); err != nil {
				report(err)
				return
			}
			if err := b.SomarEconomia(20260202, "mercado", false, 5, 1); err != nil {
				report(err)
				return
			}
			if err := b.Gravar("concorrencia_mundo", iter); err != nil {
				report(err)
				return
			}
			var lido int
			if !b.Ler("concorrencia_mundo", &lido) {
				report(errors.New("Ler(concorrencia_mundo) retornou false"))
				return
			}
		}
	}()

	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("erro em concorrência PostgreSQL: %v", err)
	}
}

func TestPostgresFeitosEFonteOcorrencias(t *testing.T) {
	b, _ := abrirPostgresTeste(t, true)
	ana, ok, err := b.CriarConta("AnaFeitos", "senha-feitos-pg")
	if err != nil || !ok {
		t.Fatalf("CriarConta: ok=%v err=%v", ok, err)
	}
	now := time.Now().UnixMilli()
	fim := now + 5_000

	// Ocorrência concluída + participação elegível e ocorrência aberta (não deve ser retornada).
	if err := b.GravarOcorrencia(LinhaOcorrencia{
		ID: "oc_inv_pg", Modelo: "invasao", Categoria: "mundo",
		Inicio: now, Fim: &fim, Estado: "concluida", Fase: 2, Semana: 1, Dados: "{}", Salvo: fim,
	}); err != nil {
		t.Fatalf("GravarOcorrencia concluida: %v", err)
	}
	if err := b.GravarOcorrencia(LinhaOcorrencia{
		ID: "oc_aberta_pg", Modelo: "invasao", Categoria: "mundo",
		Inicio: now + 10_000, Estado: "ativa", Fase: 1, Semana: 1, Dados: "{}", Salvo: now + 10_000,
	}); err != nil {
		t.Fatalf("GravarOcorrencia aberta: %v", err)
	}
	if err := b.RegistrarParticipacao(LinhaParticipacao{
		Ocorrencia: "oc_inv_pg", Conta: ana, Nivel: 10, Contribuicao: 1.0, Desempenho: 1.0,
		Modo: "h", Modos: `{"h":1}`, Mortes: 0, Elegivel: 1, Pontos: 100,
	}); err != nil {
		t.Fatalf("RegistrarParticipacao concluida: %v", err)
	}
	if err := b.RegistrarParticipacao(LinhaParticipacao{
		Ocorrencia: "oc_aberta_pg", Conta: ana, Nivel: 10, Contribuicao: 0.5, Desempenho: 0.5,
		Modo: "h", Modos: `{"h":1}`, Mortes: 0, Elegivel: 1, Pontos: 50,
	}); err != nil {
		t.Fatalf("RegistrarParticipacao aberta: %v", err)
	}

	// Exercita FonteDoBanco no PostgreSQL (information_schema.tables + placeholder $1).
	fonte := FonteDoBanco(b.DB)
	res := fonte.De(ana)
	if len(res) != 1 || res[0].Ocorrencia != "oc_inv_pg" || res[0].Conta != ana || !res[0].Elegivel || !res[0].Venceu {
		t.Fatalf("FonteDoBanco(PG).De(ana) = %+v", res)
	}

	// Exercita NewMundo + Feitos (gravadas, inserir, MarcarVistas e RankingSemTrava) no PostgreSQL.
	m := NewMundo(b, &OpcoesMundo{
		Agora:      now + 20_000,
		Sorte:      CriarSorteio(7),
		Eventos:    true,
		Conquistas: FaseMostrar,
	})
	p := m.Entrar(ana)
	if p == nil {
		t.Fatal("Entrar(ana) retornou nil")
	}
	m.Conectar(p)
	m.Tick(m.Agora + TICK)

	quaseFeito(p, "coleta:pinheiro", 2999, 0)
	m.Feitos.Coletou(p, "pinheiro", 2, p.D.X, p.D.Y)
	m.Feitos.Fechar()

	grav := m.Feitos.gravadas(ana)
	if len(grav) == 0 {
		t.Fatal("esperava ao menos 1 conquista gravada no PostgreSQL")
	}
	for id, l := range grav {
		if l.VistoEm != nil {
			t.Fatalf("conquista %s já deveria começar não vista: %+v", id, l)
		}
	}

	m.Feitos.MarcarVistas(p)
	gravDepois := m.Feitos.gravadas(ana)
	if len(gravDepois) != len(grav) {
		t.Fatalf("quantidade de conquistas mudou após MarcarVistas: %d != %d", len(gravDepois), len(grav))
	}
	for id, l := range gravDepois {
		if l.VistoEm == nil {
			t.Fatalf("MarcarVistas não atualizou visto_em da conquista %s no PostgreSQL", id)
		}
	}

	rk := m.Feitos.RankingSemTrava(m.Agora, nil, FiltroRankingConquistas{}, &ana)
	if rk.Total == 0 || rk.Voce == nil || rk.Voce.Total == 0 {
		t.Fatalf("RankingSemTrava no PostgreSQL inesperado: %+v", rk)
	}
}

func TestPostgresUsarCurvaERankingResumo(t *testing.T) {
	b, _ := abrirPostgresTeste(t, true)
	t.Cleanup(func() { curva.Store(CURVA_DE_SEMPRE) })
	curva.Store(CURVA_DE_SEMPRE)

	ana, _, err := b.CriarConta("CurvaAna", "senha-curva-1")
	if err != nil {
		t.Fatal(err)
	}
	bia, _, err := b.CriarConta("CurvaBia", "senha-curva-2")
	if err != nil {
		t.Fatal(err)
	}
	quebrada, _, err := b.CriarConta("CurvaQuebrada", "senha-curva-3")
	if err != nil {
		t.Fatal(err)
	}

	xpOrig := xpDeSempre(23) + 5000
	dAna := &DadosPersonagem{
		ID:     ana,
		Nome:   "CurvaAna",
		Ouro:   9_007_199_254_740_990,
		XP:     map[Pericia]int{PericiaCombate: xpOrig, PericiaPesca: 700},
		XpModo: XpPorModo{"h": {PericiaCombate: xpOrig / 2, PericiaPesca: 700}, "a": {PericiaCombate: xpOrig - xpOrig/2}},
	}
	dBia := &DadosPersonagem{
		ID:   bia,
		Nome: "CurvaBia",
		XP:   map[Pericia]int{PericiaCombate: xpDeSempre(15)},
	}
	if err := b.SalvarLote([]*DadosPersonagem{dAna, dBia}); err != nil {
		t.Fatalf("SalvarLote: %v", err)
	}
	// Injeta campo desconhecido na ficha da Ana e uma ficha corrompida em outra conta.
	if _, err := b.DB.Exec(`UPDATE personagens SET dados = (dados::jsonb || '{"doFuturo":"a<b"}'::jsonb)::text WHERE id = $1`, ana); err != nil {
		t.Fatalf("injetar campo desconhecido: %v", err)
	}
	if _, err := b.DB.Exec(`INSERT INTO personagens (id, dados, salvo) VALUES ($1, '{ruim', 0)`, quebrada); err != nil {
		t.Fatalf("inserir ficha quebrada: %v", err)
	}

	// Já na curva de sempre -> 0 fichas alteradas.
	if n, err := b.UsarCurva(false); err != nil || n != 0 {
		t.Fatalf("UsarCurva(false) inicial = (%d, %v), esperado (0, nil)", n, err)
	}
	// Converte para a curva do fôlego.
	if n, err := b.UsarCurva(true); err != nil || n != 2 {
		t.Fatalf("UsarCurva(true) = (%d, %v), esperado (2, nil)", n, err)
	}
	// Idempotente na segunda chamada.
	if n, err := b.UsarCurva(true); err != nil || n != 0 {
		t.Fatalf("UsarCurva(true) repetida = (%d, %v), esperado (0, nil)", n, err)
	}

	var rawAna string
	if err := b.DB.QueryRow(`SELECT dados FROM personagens WHERE id = $1`, ana).Scan(&rawAna); err != nil {
		t.Fatal(err)
	}
	var lida DadosPersonagem
	if err := json.Unmarshal([]byte(rawAna), &lida); err != nil {
		t.Fatal(err)
	}
	if lida.Curva != CURVA_DO_FOLEGO || lida.XP[PericiaCombate] != encarecer(xpOrig) || NivelDoXp(lida.XP[PericiaCombate]) != 23 {
		t.Fatalf("ficha Ana após UsarCurva(true): curva=%d xp=%+v", lida.Curva, lida.XP)
	}
	if lida.XP[PericiaPesca] != 700 || lida.Ouro != dAna.Ouro {
		t.Fatalf("campos inalterados divergiram: xp=%+v ouro=%d", lida.XP, lida.Ouro)
	}
	var solto map[string]any
	if err := json.Unmarshal([]byte(rawAna), &solto); err != nil || solto["doFuturo"] != "a<b" {
		t.Fatalf("campo desconhecido perdido: %+v %v", solto, err)
	}

	// ranking_resumo deve refletir imediatamente a experiência convertida e o mesmo nível.
	concs, err := b.RankingResumo()
	if err != nil {
		t.Fatalf("RankingResumo: %v", err)
	}
	achouAna := false
	for _, c := range concs {
		if c.ID == ana {
			achouAna = true
			if c.XP[PericiaCombate] != encarecer(xpOrig) || NivelDoXp(c.XP[PericiaCombate]) != 23 {
				t.Fatalf("ranking_resumo desatualizado após UsarCurva(true): %+v", c.XP)
			}
		}
	}
	if !achouAna {
		t.Fatal("Ana ausente em RankingResumo após UsarCurva(true)")
	}

	// Volta exata para a curva de sempre.
	if n, err := b.UsarCurva(false); err != nil || n != 2 {
		t.Fatalf("UsarCurva(false) volta = (%d, %v), esperado (2, nil)", n, err)
	}
	dVolta, err := b.CarregarPersonagem(ana)
	if err != nil || dVolta == nil || dVolta.Curva != CURVA_DE_SEMPRE || dVolta.XP[PericiaCombate] != xpOrig {
		t.Fatalf("volta para curva de sempre falhou: %+v err=%v", dVolta, err)
	}
	concsVolta, err := b.RankingResumo()
	if err != nil {
		t.Fatalf("RankingResumo volta: %v", err)
	}
	for _, c := range concsVolta {
		if c.ID == ana && c.XP[PericiaCombate] != xpOrig {
			t.Fatalf("ranking_resumo após volta = %d, esperado %d", c.XP[PericiaCombate], xpOrig)
		}
	}
}

func TestPostgresPlanoAtivoIndiceMigracaoELoteMultiRow(t *testing.T) {
	b, dsn := abrirPostgresTeste(t, true)

	// Cria 230 personagens (> lotePGChunk=200) para exercitar multi-row UPSERT em múltiplos blocos,
	// deduplicação de IDs repetidos no mesmo lote e coluna indexada plano_ativo.
	lote := make([]*DadosPersonagem, 0, 232)
	esperadosPlano := map[int64]bool{}
	var primeiroID int64
	for i := 0; i < 230; i++ {
		id, ok, err := b.CriarConta(fmt.Sprintf("LotePG_%03d", i), "senha-lote-pg")
		if err != nil || !ok {
			t.Fatalf("CriarConta %d: ok=%v err=%v", i, ok, err)
		}
		if i == 0 {
			primeiroID = id
		}
		d := &DadosPersonagem{
			ID:   id,
			Nome: fmt.Sprintf("LotePG_%03d", i),
			Ouro: int64(i * 10),
			XP:   map[Pericia]int{PericiaCombate: XpDoNivel(1 + (i % 15))},
		}
		if i%10 == 0 {
			d.Plano = &EstadoPlano{Situacao: "rodando"}
			esperadosPlano[id] = true
		}
		lote = append(lote, d)
	}
	// Inclui ID duplicado no mesmo lote (a última entrada deve prevalecer sem erro 21000 do PG).
	lote = append(lote, &DadosPersonagem{
		ID:    primeiroID,
		Nome:  "LotePG_000",
		Ouro:  9999,
		XP:    map[Pericia]int{PericiaCombate: XpDoNivel(20)},
		Plano: nil, // desativa o plano da primeira conta
	})
	delete(esperadosPlano, primeiroID)

	if err := b.SalvarLote(lote); err != nil {
		t.Fatalf("SalvarLote 230+dup PG: %v", err)
	}
	d0, err := b.CarregarPersonagem(primeiroID)
	if err != nil || d0 == nil || d0.Ouro != 9999 || d0.Plano != nil {
		t.Fatalf("última entrada duplicada não prevaleceu: %+v err=%v", d0, err)
	}

	ativos, err := b.ComPlanoAtivo()
	if err != nil || len(ativos) != len(esperadosPlano) {
		t.Fatalf("ComPlanoAtivo = %d ids (esperado %d): err=%v", len(ativos), len(esperadosPlano), err)
	}
	for _, id := range ativos {
		if !esperadosPlano[id] {
			t.Fatalf("conta inesperada em ComPlanoAtivo: %d", id)
		}
	}

	// Sequência antiga não pode sobrescrever gravação mais recente.
	seqVelha := b.ProxSeqGravacao()
	d0.Ouro = 12345
	if err := b.Salvar(primeiroID, d0); err != nil {
		t.Fatal(err)
	}
	dStale := &DadosPersonagem{ID: primeiroID, Nome: "LotePG_000", Ouro: 1}
	if err := b.SalvarLoteComSeq([]*DadosPersonagem{dStale}, seqVelha); err != nil {
		t.Fatal(err)
	}
	dDepois, err := b.CarregarPersonagem(primeiroID)
	if err != nil || dDepois == nil || dDepois.Ouro != 12345 {
		t.Fatalf("lote atrasado sobrescreveu gravação mais nova: %+v err=%v", dDepois, err)
	}

	// Simula banco PG legado sem a coluna plano_ativo e confirma migração + backfill + índice parcial.
	if _, err := b.DB.Exec(`DROP INDEX IF EXISTS idx_personagens_plano_ativo`); err != nil {
		t.Fatal(err)
	}
	if _, err := b.DB.Exec(`ALTER TABLE personagens DROP COLUMN plano_ativo`); err != nil {
		t.Fatal(err)
	}
	b2, err := Abrir(dsn)
	if err != nil {
		t.Fatalf("reabrir PG migrando plano_ativo: %v", err)
	}
	defer b2.Fechar()
	ativos2, err := b2.ComPlanoAtivo()
	if err != nil || len(ativos2) != len(esperadosPlano) {
		t.Fatalf("ComPlanoAtivo pós-migração PG = %d (esperado %d): err=%v", len(ativos2), len(esperadosPlano), err)
	}
	var idxPG string
	if err := b2.DB.QueryRow(`SELECT indexname FROM pg_indexes WHERE schemaname = current_schema() AND indexname = 'idx_personagens_plano_ativo'`).Scan(&idxPG); err != nil || idxPG != "idx_personagens_plano_ativo" {
		t.Fatalf("idx_personagens_plano_ativo ausente pós-migração PG: %v", err)
	}
}
