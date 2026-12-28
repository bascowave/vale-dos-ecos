package jogo

import (
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func abrirTeste(t *testing.T) *Banco {
	t.Helper()
	b, err := Abrir(filepath.Join(t.TempDir(), "vale.db"))
	if err != nil {
		t.Fatalf("Abrir: %v", err)
	}
	t.Cleanup(func() { b.Fechar() })
	return b
}

func TestPragmasEsquema(t *testing.T) {
	b := abrirTeste(t)
	var modo string
	if err := b.DB.QueryRow(`PRAGMA journal_mode`).Scan(&modo); err != nil || modo != "wal" {
		t.Fatalf("journal_mode = %q, err=%v", modo, err)
	}
	var sinc int
	if err := b.DB.QueryRow(`PRAGMA synchronous`).Scan(&sinc); err != nil || sinc != 1 {
		t.Fatalf("synchronous = %d (esperado 1 = NORMAL), err=%v", sinc, err)
	}
	var fk int
	if err := b.DB.QueryRow(`PRAGMA foreign_keys`).Scan(&fk); err != nil || fk != 1 {
		t.Fatalf("foreign_keys = %d, err=%v", fk, err)
	}
}

func TestMedicaoETransacao(t *testing.T) {
	b := abrirTeste(t)
	id, ok, err := b.CriarConta("Ana", "senha-de-teste")
	if err != nil || !ok || id == 0 {
		t.Fatalf("CriarConta: id=%d ok=%v err=%v", id, ok, err)
	}
	antes := b.MSGravando
	if err := b.Transacao(func() error { return b.Salvar(id, map[string]any{"id": id, "nome": "Ana"}) }); err != nil {
		t.Fatalf("Transacao: %v", err)
	}
	if b.MSGravando <= antes {
		t.Fatalf("MSGravando não subiu: antes=%v depois=%v", antes, b.MSGravando)
	}
	if b.TempoGravando() <= 0 {
		t.Fatal("TempoGravando deveria ser > 0")
	}
	medido := b.MSGravando
	erro := b.Transacao(func() error {
		if err := b.Salvar(id, map[string]any{"id": id, "nome": "Outra"}); err != nil {
			return err
		}
		return errors.New("desfaz")
	})
	if erro == nil {
		t.Fatal("Transacao deveria devolver o erro de fn")
	}
	if b.MSGravando <= medido {
		t.Fatalf("deveria medir também quando falha: medido=%v depois=%v", medido, b.MSGravando)
	}
	// O rollback precisa ter desfeito a gravação.
	var dados map[string]any
	if !b.Carregar(id, &dados) || dados["nome"] != "Ana" {
		t.Fatalf("rollback não desfez: %v", dados)
	}
	// Transação aninhada participa da externa.
	if err := b.Transacao(func() error {
		return b.Transacao(func() error { return b.Salvar(id, map[string]any{"id": id, "nome": "Aninha"}) })
	}); err != nil {
		t.Fatalf("transação aninhada: %v", err)
	}
	if !b.Carregar(id, &dados) || dados["nome"] != "Aninha" {
		t.Fatalf("aninhada não gravou: %v", dados)
	}
	// Erro dentro da aninhada desfaz tudo.
	if err := b.Transacao(func() error {
		if err := b.Transacao(func() error { return errors.New("desfaz tudo") }); err != nil {
			return err
		}
		return nil
	}); err == nil {
		t.Fatal("erro aninhado deveria propagar")
	}
}

func TestScryptIgualAoNode(t *testing.T) {
	// Valores gerados por node:crypto.scryptSync('senha-de-teste','sal-de-teste',32).
	hash, err := ScryptAntigo("senha-de-teste", "sal-de-teste")
	if err != nil {
		t.Fatal(err)
	}
	if hash != "46d0af2d148a49796a2f7dc28b2f3c2db95ca338ccfe78c5f846450c521f5b33" {
		t.Fatalf("hash scrypt diferente do Node: %s", hash)
	}
}

func TestContasESessoes(t *testing.T) {
	b := abrirTeste(t)
	id, ok, err := b.CriarConta("Ana", "segredo")
	if err != nil || !ok {
		t.Fatalf("CriarConta: id=%d ok=%v err=%v", id, ok, err)
	}
	if _, ok, _ := b.CriarConta("ana", "outra"); ok {
		t.Fatal("nome com maiúscula diferente não deveria criar outra conta")
	}
	if _, ok, err := b.ConferirSenha("Ana", "errada"); err != nil || ok {
		t.Fatalf("senha errada aceita: ok=%v err=%v", ok, err)
	}
	if _, ok := b.Login("ANA", "segredo"); !ok {
		t.Fatal("Login deveria aceitar nome sem diferenciar maiúsculas")
	}
	if ver, ok, err := b.ConferirSenha("Ana", "segredo"); err != nil || !ok || ver != id {
		t.Fatalf("ConferirSenha: %d %v %v", ver, ok, err)
	}
	if _, ok, err := b.ConferirSenha("Ninguem", "segredo"); err != nil || ok {
		t.Fatalf("conta inexistente aceita: ok=%v err=%v", ok, err)
	}
	if cid, ok := b.ContaPorNome("ana"); !ok || cid != id {
		t.Fatalf("ContaPorNome: %d %v", cid, ok)
	}
	if nome, ok := b.NomeDaConta(id); !ok || nome != "Ana" {
		t.Fatalf("NomeDaConta: %q %v", nome, ok)
	}

	token, err := b.CriarSessao(id)
	if err != nil || token == "" {
		t.Fatalf("CriarSessao: %q %v", token, err)
	}
	if c, ok := b.ContaDaSessao(token); !ok || c != id {
		t.Fatalf("ContaDaSessao: %d %v", c, ok)
	}
	if _, ok := b.ContaDaSessao("token-inexistente"); ok {
		t.Fatal("token inválido aceito")
	}
	var expira, agoraMs int64
	if err := b.DB.QueryRow(`SELECT expira FROM sessoes`).Scan(&expira); err != nil {
		t.Fatal(err)
	}
	agoraMs = time.Now().UnixMilli()
	if d := expira - agoraMs; d < 29*86_400_000 || d > 30*86_400_000+5000 {
		t.Fatalf("validade da sessão fora de 30 dias: %d ms", d)
	}
	if err := b.EncerrarSessao(token); err != nil {
		t.Fatal(err)
	}
	if _, ok := b.ContaDaSessao(token); ok {
		t.Fatal("sessão encerrada ainda vale")
	}
}

func TestChaves(t *testing.T) {
	b := abrirTeste(t)
	id, _, _ := b.CriarConta("Bia", "s")
	if b.TemChave(id) {
		t.Fatal("conta nova não deveria ter chave")
	}
	c1, err := b.GerarChave(id)
	if err != nil || len(c1) < 8 || c1[:4] != "eco_" {
		t.Fatalf("GerarChave: %q %v", c1, err)
	}
	if !b.TemChave(id) {
		t.Fatal("deveria ter chave")
	}
	if c, ok := b.ContaDaChave(c1); !ok || c != id {
		t.Fatalf("ContaDaChave: %d %v", c, ok)
	}
	c2, _ := b.GerarChave(id)
	if _, ok := b.ContaDaChave(c1); ok {
		t.Fatal("chave antiga deveria ter sido revogada")
	}
	if _, ok := b.ContaDaChave(c2); !ok {
		t.Fatal("chave nova não vale")
	}
	if err := b.RevogarChave(id); err != nil || b.TemChave(id) {
		t.Fatalf("RevogarChave: %v tem=%v", err, b.TemChave(id))
	}
}

func TestPersonagens(t *testing.T) {
	b := abrirTeste(t)
	id, _, _ := b.CriarConta("Caio", "s")
	outro, _, _ := b.CriarConta("Dora", "s")
	if b.Carregar(id, &struct{}{}) {
		t.Fatal("personagem inexistente")
	}
	if err := b.Salvar(id, map[string]any{"id": id, "nome": "Caio"}); err != nil {
		t.Fatal(err)
	}
	if err := b.Salvar(outro, map[string]any{"id": outro, "nome": "Dora", "plano": map[string]any{"x": 1}}); err != nil {
		t.Fatal(err)
	}
	var d struct {
		Nome string `json:"nome"`
	}
	if !b.Carregar(id, &d) || d.Nome != "Caio" {
		t.Fatalf("Carregar: %+v", d)
	}
	if !b.Carregar(id, nil) || b.Carregar(9999, nil) {
		t.Fatal("Carregar com destino nil")
	}
	comPlano, err := b.ComPlanoAtivo()
	if err != nil || len(comPlano) != 1 || comPlano[0] != outro {
		t.Fatalf("ComPlanoAtivo: %v %v", comPlano, err)
	}
	rank, err := b.Ranking()
	if err != nil || len(rank) != 2 {
		t.Fatalf("Ranking: %v %v", rank, err)
	}
	// O JSON guardado volta decodificável, com os mesmos campos.
	var bruto map[string]any
	if err := json.Unmarshal(rank[0].Dados, &bruto); err != nil {
		t.Fatal(err)
	}
}

func TestOfertasENegocios(t *testing.T) {
	b := abrirTeste(t)
	ana, _, _ := b.CriarConta("Ana", "s")
	bia, _, _ := b.CriarConta("Bia", "s")
	agoraMs := time.Now().UnixMilli()
	vence := agoraMs + 86_400_000

	// Ana vende trigo a 10 e a 8; Bia compra trigo a 12.
	id1, err := b.CriarOferta(LadoVenda, ana, "trigo", 5, 10, agoraMs, vence)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.CriarOferta(LadoVenda, ana, "trigo", 3, 8, agoraMs, vence); err != nil {
		t.Fatal(err)
	}
	if _, err := b.CriarOferta(LadoCompra, bia, "trigo", 4, 12, agoraMs, vence); err != nil {
		t.Fatal(err)
	}
	if _, err := b.CriarOferta(LadoVenda, bia, "pedra", 1, 5, agoraMs, vence); err != nil {
		t.Fatal(err)
	}

	// Ofertas: melhores por item e lado, venda primeiro (lado DESC).
	todas, err := b.Ofertas("", 0)
	if err != nil || len(todas) != 4 {
		t.Fatalf("Ofertas todas: %d %v", len(todas), err)
	}
	trigo, err := b.Ofertas("trigo", 1)
	if err != nil || len(trigo) != 2 {
		t.Fatalf("Ofertas trigo porLado=1: %d %v", len(trigo), err)
	}
	if trigo[0].Lado != LadoVenda || trigo[0].Preco != 8 || trigo[1].Lado != LadoCompra || trigo[1].Preco != 12 {
		t.Fatalf("melhores ofertas erradas: %+v", trigo)
	}
	if trigo[0].DonoNome != "Ana" || trigo[0].Em != agoraMs || trigo[0].Vence != vence {
		t.Fatalf("campos da oferta: %+v", trigo[0])
	}

	if o, ok := b.Oferta(id1); !ok || o.Quantidade != 5 {
		t.Fatalf("Oferta(id): %+v %v", o, ok)
	}
	if _, ok := b.Oferta(9999); ok {
		t.Fatal("Oferta inexistente")
	}
	deAna, err := b.OfertasDe(ana)
	if err != nil || len(deAna) != 2 {
		t.Fatalf("OfertasDe: %d %v", len(deAna), err)
	}
	if venc, err := b.Vencidas(vence - 1); err != nil || len(venc) != 0 {
		t.Fatalf("Vencidas antes do prazo: %d %v", len(venc), err)
	}
	if venc, err := b.Vencidas(vence); err != nil || len(venc) != 4 {
		t.Fatalf("Vencidas no prazo: %d %v", len(venc), err)
	}
	// Quem quer vender (menos = Ana, que não tem encomendas) enxerga a
	// encomenda da Bia, que paga 12 >= 9.
	cp, err := b.Contrapartes(LadoVenda, "trigo", 9, ana)
	if err != nil || len(cp) != 1 || cp[0].Dono != bia || cp[0].Lado != LadoCompra {
		t.Fatalf("Contrapartes venda: %+v %v", cp, err)
	}
	// Ana quer comprar pedra: contrapartes são as vendas de outros com preço <= 12.
	cp, err = b.Contrapartes(LadoCompra, "pedra", 12, ana)
	if err != nil || len(cp) != 1 || cp[0].Dono != bia || cp[0].Preco != 5 {
		t.Fatalf("Contrapartes compra: %+v %v", cp, err)
	}
	// Preço baixo demais não fecha.
	if cp, _ := b.Contrapartes(LadoCompra, "pedra", 4, ana); len(cp) != 0 {
		t.Fatalf("contrapartes acima do preço: %+v", cp)
	}
	// Ninguém contra si mesmo.
	if cp, _ := b.Contrapartes(LadoCompra, "pedra", 100, bia); len(cp) != 0 {
		t.Fatalf("deveria ignorar as próprias ofertas: %+v", cp)
	}
	if _, err := b.Contrapartes("lado-ruim", "trigo", 1, ana); err == nil {
		t.Fatal("lado inválido deveria dar erro")
	}

	precos, err := b.MelhoresPrecos()
	if err != nil || len(precos) != 3 {
		t.Fatalf("MelhoresPrecos: %+v %v", precos, err)
	}
	for _, p := range precos {
		if p.Item == "trigo" && p.Lado == LadoVenda && p.Preco != 8 {
			t.Fatalf("menor venda de trigo deveria ser 8: %+v", p)
		}
		if p.Item == "trigo" && p.Lado == LadoCompra && p.Preco != 12 {
			t.Fatalf("maior compra de trigo deveria ser 12: %+v", p)
		}
	}

	// BaixarOferta: tira parte e depois apaga quando acaba.
	if err := b.BaixarOferta(id1, 2); err != nil {
		t.Fatal(err)
	}
	if o, _ := b.Oferta(id1); o.Quantidade != 3 {
		t.Fatalf("quantidade após baixar: %d", o.Quantidade)
	}
	if err := b.BaixarOferta(id1, 3); err != nil {
		t.Fatal(err)
	}
	if _, ok := b.Oferta(id1); ok {
		t.Fatal("oferta deveria ter sido apagada")
	}

	// Negócios.
	if err := b.RegistrarNegocio("trigo", 2, 10, bia, agoraMs); err != nil {
		t.Fatal(err)
	}
	if err := b.RegistrarNegocio("trigo", 2, 14, bia, agoraMs+1); err != nil {
		t.Fatal(err)
	}
	if err := b.RegistrarNegocio("trigo", 1, 99, bia, agoraMs-1000); err != nil {
		t.Fatal(err)
	}
	// CompradoDesde conta só o que veio estritamente depois (em > desde).
	if n, err := b.CompradoDesde(bia, "trigo", agoraMs); err != nil || n != 2 {
		t.Fatalf("CompradoDesde: %d %v", n, err)
	}
	if n, err := b.CompradoDesde(ana, "trigo", 0); err != nil || n != 0 {
		t.Fatalf("CompradoDesde vazio: %d %v", n, err)
	}
	hist, err := b.Historico(agoraMs - 1)
	if err != nil || len(hist) != 1 {
		t.Fatalf("Historico: %+v %v", hist, err)
	}
	// Como no TS, "ultimo" é o preço do último negócio do item gravado no banco
	// (a subconsulta não filtra por "desde"), e a média só considera em > desde.
	if hist[0].Volume != 4 || hist[0].Media != 12 || hist[0].Ultimo != 99 {
		t.Fatalf("Historico errado: %+v", hist[0])
	}
	if err := b.EsquecerNegocios(agoraMs); err != nil {
		t.Fatal(err)
	}
	if hist, err := b.Historico(0); err != nil || len(hist) != 1 || hist[0].Volume != 4 {
		t.Fatalf("Historico após esquecer: %+v %v", hist, err)
	}
	if err := b.EsquecerNegocios(agoraMs + 10_000); err != nil {
		t.Fatal(err)
	}
	if hist, _ := b.Historico(0); len(hist) != 0 {
		t.Fatalf("Historico deveria estar vazio: %+v", hist)
	}
}

func TestMundoLerGravar(t *testing.T) {
	b := abrirTeste(t)
	var v struct {
		Ouro int      `json:"ouro"`
		Tags []string `json:"tags"`
	}
	if b.Ler("mundo", &v) {
		t.Fatal("chave inexistente não deveria ler")
	}
	if b.Ler("mundo", nil) {
		t.Fatal("chave inexistente não deveria ler (nil)")
	}
	if err := b.Gravar("mundo", map[string]any{"ouro": 42, "tags": []string{"a", "b"}}); err != nil {
		t.Fatal(err)
	}
	if !b.Ler("mundo", &v) || v.Ouro != 42 || len(v.Tags) != 2 {
		t.Fatalf("Ler: %+v", v)
	}
	if !b.Ler("mundo", nil) {
		t.Fatal("chave existente deveria ler (nil)")
	}
	if err := b.Gravar("mundo", "novo"); err != nil {
		t.Fatal(err)
	}
	var s string
	if !b.Ler("mundo", &s) || s != "novo" {
		t.Fatalf("Ler após regravar: %q", s)
	}
	if b.MSGravando <= 0 {
		t.Fatal("Gravar deveria ter contado o tempo")
	}
}

func TestPersistenciaEMigracao(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "vale.db")
	b, err := Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	id, _, _ := b.CriarConta("Ana", "s")
	if err := b.Salvar(id, map[string]any{"id": id, "nome": "Ana"}); err != nil {
		t.Fatal(err)
	}
	if err := b.Gravar("mundo", map[string]any{"dia": 3}); err != nil {
		t.Fatal(err)
	}
	if err := b.Fechar(); err != nil {
		t.Fatal(err)
	}

	b, err = Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	var d struct {
		Nome string `json:"nome"`
	}
	if !b.Carregar(id, &d) || d.Nome != "Ana" {
		t.Fatalf("não sobreviveu ao fechar: %+v", d)
	}
	var m struct {
		Dia int `json:"dia"`
	}
	if !b.Ler("mundo", &m) || m.Dia != 3 {
		t.Fatalf("mundo não sobreviveu: %+v", m)
	}
	b.Fechar()

	// Banco antigo: ofertas sem as colunas lado/vence.
	antigo := filepath.Join(t.TempDir(), "antigo.db")
	raw, err := sql.Open("sqlite", antigo)
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		`CREATE TABLE contas (id INTEGER PRIMARY KEY, nome TEXT NOT NULL UNIQUE COLLATE NOCASE, senha TEXT NOT NULL, sal TEXT NOT NULL, criado INTEGER NOT NULL)`,
		`CREATE TABLE ofertas (id INTEGER PRIMARY KEY, vendedor INTEGER NOT NULL REFERENCES contas(id) ON DELETE CASCADE, item TEXT NOT NULL, quantidade INTEGER NOT NULL CHECK (quantidade > 0), preco INTEGER NOT NULL CHECK (preco > 0), criado INTEGER NOT NULL)`,
		`INSERT INTO contas (id, nome, senha, sal, criado) VALUES (1, 'Ana', 'x', 'y', 0)`,
		`INSERT INTO ofertas (vendedor, item, quantidade, preco, criado) VALUES (1, 'trigo', 2, 7, 1000)`,
	} {
		if _, err := raw.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	raw.Close()

	b2, err := Abrir(antigo)
	if err != nil {
		t.Fatalf("migração falhou: %v", err)
	}
	defer b2.Fechar()
	ofertas, err := b2.OfertasDe(1)
	if err != nil || len(ofertas) != 1 {
		t.Fatalf("ofertas migradas: %+v %v", ofertas, err)
	}
	if ofertas[0].Lado != LadoVenda {
		t.Fatalf("lado padrão deveria ser venda: %q", ofertas[0].Lado)
	}
	if d := ofertas[0].Vence - time.Now().UnixMilli(); d < 6*86_400_000 || d > 7*86_400_000+5000 {
		t.Fatalf("vence migrado deveria ser ~7 dias: %d ms", d)
	}
}

func TestMigracaoArgon2idEScrypt(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "argon.db")
	b, err := AbrirOpcoes(arq, true)
	if err != nil {
		t.Fatal(err)
	}
	velhoHash, err := ScryptAntigo("antiga123", "sal-fixo-1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.DB.Exec(`INSERT INTO contas (nome, senha, sal, argon, criado) VALUES ('Velho', ?, 'sal-fixo-1', NULL, 0)`, velhoHash); err != nil {
		t.Fatal(err)
	}
	if n := b.SenhasAntigas(); n != 1 {
		t.Fatalf("SenhasAntigas = %d, esperado 1", n)
	}
	id, ok, err := b.ConferirSenha("Velho", "antiga123")
	if err != nil || !ok || id == 0 {
		t.Fatalf("login legado falhou: id=%d ok=%v err=%v", id, ok, err)
	}
	if n := b.SenhasAntigas(); n != 0 {
		t.Fatalf("deveria ter migrado para Argon2id: %d", n)
	}
	var senha, sal string
	var argon sql.NullString
	if err := b.DB.QueryRow(`SELECT senha, sal, argon FROM contas WHERE id = ?`, id).Scan(&senha, &sal, &argon); err != nil {
		t.Fatal(err)
	}
	if !argon.Valid || !strings.HasPrefix(argon.String, "$argon2id$") {
		t.Fatalf("argon inválido: %+v", argon)
	}
	if sal != "sal-fixo-1" || senha != velhoHash {
		t.Fatalf("manterScrypt=true deveria preservar scrypt: sal=%q", sal)
	}
	if err := b.Fechar(); err != nil {
		t.Fatal(err)
	}

	b2, err := AbrirOpcoes(arq, false)
	if err != nil {
		t.Fatal(err)
	}
	defer b2.Fechar()
	if err := b2.DB.QueryRow(`SELECT senha, sal FROM contas WHERE id = ?`, id).Scan(&senha, &sal); err != nil {
		t.Fatal(err)
	}
	if sal != "" || senha == velhoHash {
		t.Fatalf("manterScrypt=false deveria aposentar scrypt ao abrir: sal=%q", sal)
	}
	// Login de nova conta legada com manterScrypt=false aposenta na hora.
	velhoHash2, err := ScryptAntigo("outra123", "sal-fixo-2")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b2.DB.Exec(`INSERT INTO contas (nome, senha, sal, argon, criado) VALUES ('Velho2', ?, 'sal-fixo-2', NULL, 0)`, velhoHash2); err != nil {
		t.Fatal(err)
	}
	id2, ok, err := b2.ConferirSenha("Velho2", "outra123")
	if err != nil || !ok {
		t.Fatalf("login legado 2 falhou: ok=%v err=%v", ok, err)
	}
	if err := b2.DB.QueryRow(`SELECT senha, sal FROM contas WHERE id = ?`, id2).Scan(&senha, &sal); err != nil {
		t.Fatal(err)
	}
	if sal != "" || senha == velhoHash2 {
		t.Fatalf("manterScrypt=false deveria aposentar scrypt ao migrar: sal=%q", sal)
	}
	id3, ok, err := b2.CriarConta("Nova", "frase-bem-forte")
	if err != nil || !ok {
		t.Fatalf("CriarConta Nova: ok=%v err=%v", ok, err)
	}
	if err := b2.DB.QueryRow(`SELECT sal FROM contas WHERE id = ?`, id3).Scan(&sal); err != nil {
		t.Fatal(err)
	}
	if sal != "" {
		t.Fatalf("conta nova com manterScrypt=false não deveria guardar sal scrypt: %q", sal)
	}
}

func TestBancoOAuth(t *testing.T) {
	b := abrirTeste(t)
	conta, ok, err := b.CriarConta("Ana", "frase-bem-forte")
	if err != nil || !ok {
		t.Fatalf("CriarConta: ok=%v err=%v", ok, err)
	}
	now := time.Now().UnixMilli()
	if !b.CriarClienteOAuth("vc_1", "App", []string{"http://127.0.0.1/cb"}, now-100*msPorDia) {
		t.Fatal("CriarClienteOAuth falhou")
	}
	cli, ok := b.ClienteOAuth("vc_1")
	if !ok || cli.Nome != "App" || len(cli.Redirects) != 1 {
		t.Fatalf("ClienteOAuth: %+v %v", cli, ok)
	}
	authID, err := b.CriarAutorizacao(conta, "vc_1", "vale:ler vale:jogar", "https://vale.exemplo/mcp", now)
	if err != nil {
		t.Fatalf("CriarAutorizacao: %v", err)
	}
	lista := b.Autorizacoes(conta)
	if len(lista) != 1 || lista[0].ID != authID {
		t.Fatalf("Autorizacoes: %+v", lista)
	}
	if err := b.GuardarTokenOAuth("vat_x", "acesso", authID, "vale:ler", now+60_000); err != nil {
		t.Fatal(err)
	}
	if err := b.GuardarTokenOAuth("vrt_x", "renovacao", authID, "vale:ler vale:jogar", now+120_000); err != nil {
		t.Fatal(err)
	}
	row, ok := b.TokenOAuth("vrt_x", "renovacao")
	if !ok || row.Usado != 0 || row.Conta != conta || row.Cliente != "vc_1" {
		t.Fatalf("TokenOAuth: %+v %v", row, ok)
	}
	if gastou, err := b.GastarTokenOAuth("vat_x"); err != nil || gastou {
		t.Fatalf("GastarTokenOAuth não deveria gastar access token: gastou=%v err=%v", gastou, err)
	}
	if gastou, err := b.GastarTokenOAuth("vrt_x"); err != nil || !gastou {
		t.Fatalf("GastarTokenOAuth primeira chamada: gastou=%v err=%v", gastou, err)
	}
	if gastou, err := b.GastarTokenOAuth("vrt_x"); err != nil || gastou {
		t.Fatalf("GastarTokenOAuth segunda chamada deveria devolver false: gastou=%v err=%v", gastou, err)
	}
	if gastou, err := b.GastarTokenOAuth("vrt_inexistente"); err != nil || gastou {
		t.Fatalf("GastarTokenOAuth inexistente deveria devolver false: gastou=%v err=%v", gastou, err)
	}
	if row2, ok := b.TokenOAuth("vrt_x", "renovacao"); !ok || row2.Usado != 1 {
		t.Fatalf("GastarTokenOAuth: %+v %v", row2, ok)
	}
	b.LimparOAuth(now + 90_000)
	if _, ok := b.TokenOAuth("vat_x", "acesso"); ok {
		t.Fatal("token vencido deveria ter sido limpo")
	}
	if _, ok := b.TokenOAuth("vrt_x", "renovacao"); !ok {
		t.Fatal("token ainda válido não deveria ter sido limpo")
	}
	if gotConta, ok := b.ApagarAutorizacao(authID); !ok || gotConta != conta {
		t.Fatalf("ApagarAutorizacao: %d %v", gotConta, ok)
	}
	if len(b.Autorizacoes(conta)) != 0 {
		t.Fatal("autorização deveria ter sido apagada")
	}
	if _, ok := b.TokenOAuth("vrt_x", "renovacao"); ok {
		t.Fatal("tokens deveriam ter sido removidos em cascata")
	}
	if err := b.GuardarTokenOAuth("vat_orfao", "acesso", authID, "vale:ler", now+60_000); !errors.Is(err, ErrAutorizacaoInvalida) {
		t.Fatalf("GuardarTokenOAuth em autorização revogada deveria devolver ErrAutorizacaoInvalida, veio %v", err)
	}
	// Autorização recém-criada sem token ainda não deve ser apagada por LimparOAuth antes da janela de carência (60 s).
	authNova, err := b.CriarAutorizacao(conta, "vc_1", "vale:ler", "https://vale.exemplo/mcp", now)
	if err != nil {
		t.Fatal(err)
	}
	b.LimparOAuth(now + 10_000)
	if len(b.Autorizacoes(conta)) != 1 || b.Autorizacoes(conta)[0].ID != authNova {
		t.Fatalf("LimparOAuth não deveria remover autorização recém-criada antes de 60 s: %+v", b.Autorizacoes(conta))
	}
	b.LimparOAuth(now + 61_000)
	if len(b.Autorizacoes(conta)) != 0 {
		t.Fatalf("LimparOAuth deveria remover autorização órfã após 60 s: %+v", b.Autorizacoes(conta))
	}
	b.LimparOAuth(now + 200*msPorDia)
	if _, ok := b.ClienteOAuth("vc_1"); ok {
		t.Fatal("cliente inativo há >90 dias deveria ter sido limpo")
	}
}

func TestBancoOAuthGastarConcorrente(t *testing.T) {
	b := abrirTeste(t)
	conta, ok, err := b.CriarConta("AnaConc", "frase-bem-forte")
	if err != nil || !ok {
		t.Fatalf("CriarConta: ok=%v err=%v", ok, err)
	}
	now := time.Now().UnixMilli()
	if !b.CriarClienteOAuth("vc_conc", "AppConc", []string{"http://127.0.0.1/cb"}, now) {
		t.Fatal("CriarClienteOAuth falhou")
	}
	authID, err := b.CriarAutorizacao(conta, "vc_conc", "vale:ler", "https://vale.exemplo/mcp", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.GuardarTokenOAuth("vrt_conc", "renovacao", authID, "vale:ler", now+120_000); err != nil {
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
			gastou, err := b.GastarTokenOAuth("vrt_conc")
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
		t.Fatalf("GastarTokenOAuth concorrente retornou erro: %v", err)
	}
	if got := vencedores.Load(); got != 1 {
		t.Fatalf("esperava exatamente 1 vencedor ao gastar refresh token concorrentemente, veio %d", got)
	}
}

func TestPragmasVPSPoolROERankingResumo(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "vps.db")
	b, err := Abrir(arq)
	if err != nil {
		t.Fatalf("Abrir: %v", err)
	}
	defer b.Fechar()

	var cacheSize, tempStore, journalLimit, walAuto int
	if err := b.DB.QueryRow(`PRAGMA cache_size`).Scan(&cacheSize); err != nil || cacheSize != -64000 {
		t.Fatalf("cache_size = %d, err=%v", cacheSize, err)
	}
	if err := b.DB.QueryRow(`PRAGMA temp_store`).Scan(&tempStore); err != nil || tempStore != 2 {
		t.Fatalf("temp_store = %d (esperado 2=MEMORY), err=%v", tempStore, err)
	}
	if err := b.DB.QueryRow(`PRAGMA journal_size_limit`).Scan(&journalLimit); err != nil || journalLimit != 67108864 {
		t.Fatalf("journal_size_limit = %d, err=%v", journalLimit, err)
	}
	if err := b.DB.QueryRow(`PRAGMA wal_autocheckpoint`).Scan(&walAuto); err != nil || walAuto != 1000 {
		t.Fatalf("wal_autocheckpoint = %d, err=%v", walAuto, err)
	}

	// Pool RO deve ser separado em banco em arquivo e recusar escrita (query_only=ON, mode=ro).
	if b.DBLeitura() == nil || b.DBLeitura() == b.DB {
		t.Fatal("banco em arquivo deveria abrir pool dbLeitura separado")
	}
	if _, err := b.DBLeitura().Exec(`INSERT INTO mundo (chave, valor) VALUES ('x', '1')`); err == nil {
		t.Fatal("pool somente leitura aceitou escrita")
	}

	// :memory: deve reutilizar b.DB.
	mem, err := Abrir(":memory:")
	if err != nil {
		t.Fatalf("Abrir :memory:: %v", err)
	}
	defer mem.Fechar()
	if mem.DBLeitura() != mem.DB {
		t.Fatal(":memory: deveria reutilizar b.DB em dbLeitura")
	}

	// Índices obrigatórios.
	for _, idx := range []string{"idx_personagens_salvo", "idx_personagens_plano_ativo", "idx_ranking_resumo_soma"} {
		var nome string
		if err := b.DB.QueryRow(`SELECT name FROM sqlite_master WHERE type='index' AND name=?`, idx).Scan(&nome); err != nil || nome != idx {
			t.Fatalf("índice %s ausente: err=%v", idx, err)
		}
	}

	// SalvarPersonagem e SalvarLote mantêm ranking_resumo compacto e preciso.
	ana, _, _ := b.CriarConta("Ana", "senha-forte")
	bia, _, _ := b.CriarConta("Bia", "senha-forte")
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
		XP:   map[Pericia]int{PericiaCombate: XpDoNivel(20)},
	}
	if err := b.SalvarLote([]*DadosPersonagem{dAna, dBia}); err != nil {
		t.Fatalf("SalvarLote: %v", err)
	}
	concs, err := b.ConcorrentesRapido()
	if err != nil || len(concs) != 2 {
		t.Fatalf("ConcorrentesRapido: %+v err=%v", concs, err)
	}
	if concs[0].ID != bia || concs[1].ID != ana {
		t.Fatalf("ordem por soma_niveis esperada [bia, ana], veio [%d, %d]", concs[0].ID, concs[1].ID)
	}
	if concs[1].Historia == nil || concs[1].Historia.Abates["guardiao"] != 3 || concs[1].Historia.Abates["rato"] != 0 {
		t.Fatalf("ranking_resumo deveria filtrar abates só de chefes: %+v", concs[1].Historia)
	}

	// Backfill preguiçoso: limpar ranking_resumo e reabrir banco deve repopular automaticamente.
	if _, err := b.DB.Exec(`DELETE FROM ranking_resumo`); err != nil {
		t.Fatal(err)
	}
	if err := b.Fechar(); err != nil {
		t.Fatal(err)
	}
	b2, err := Abrir(arq)
	if err != nil {
		t.Fatalf("reabrir para backfill: %v", err)
	}
	defer b2.Fechar()
	concs2, err := b2.RankingResumo()
	if err != nil || len(concs2) != 2 {
		t.Fatalf("backfill ranking_resumo falhou: len=%d err=%v", len(concs2), err)
	}
}

func TestPlanoAtivoIndiceMigracaoEAtualizacao(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "plano_mig.db")
	b, err := Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	ana, _, _ := b.CriarConta("PlanoAna", "senha-1")
	bia, _, _ := b.CriarConta("PlanoBia", "senha-2")
	caio, _, _ := b.CriarConta("PlanoCaio", "senha-3")

	// Salvar + SalvarLote alternam plano_ativo atomicamente.
	dAna := &DadosPersonagem{ID: ana, Nome: "PlanoAna", Plano: &EstadoPlano{Situacao: "rodando"}}
	dBia := &DadosPersonagem{ID: bia, Nome: "PlanoBia"}
	if err := b.SalvarLote([]*DadosPersonagem{dAna, dBia}); err != nil {
		t.Fatal(err)
	}
	ids, err := b.ComPlanoAtivo()
	if err != nil || len(ids) != 1 || ids[0] != ana {
		t.Fatalf("ComPlanoAtivo após SalvarLote = %v err=%v", ids, err)
	}
	// Desativa o plano da Ana e ativa o da Bia.
	dAna.Plano = nil
	dBia.Plano = &EstadoPlano{Situacao: "rodando"}
	if err := b.SalvarLote([]*DadosPersonagem{dAna, dBia}); err != nil {
		t.Fatal(err)
	}
	ids, err = b.ComPlanoAtivo()
	if err != nil || len(ids) != 1 || ids[0] != bia {
		t.Fatalf("ComPlanoAtivo após troca = %v err=%v", ids, err)
	}

	// Simula banco antigo sem a coluna plano_ativo (e com uma linha JSON corrompida).
	if _, err := b.DB.Exec(`DROP INDEX IF EXISTS idx_personagens_plano_ativo`); err != nil {
		t.Fatal(err)
	}
	if _, err := b.DB.Exec(`ALTER TABLE personagens DROP COLUMN plano_ativo`); err != nil {
		t.Fatal(err)
	}
	if _, err := b.DB.Exec(`INSERT INTO personagens (id, dados, salvo) VALUES (?, '{corrompido', 0)`, caio); err != nil {
		t.Fatal(err)
	}
	if err := b.Fechar(); err != nil {
		t.Fatal(err)
	}

	b2, err := Abrir(arq)
	if err != nil {
		t.Fatalf("reabrir banco migrando plano_ativo: %v", err)
	}
	defer b2.Fechar()
	ids2, err := b2.ComPlanoAtivo()
	if err != nil || len(ids2) != 1 || ids2[0] != bia {
		t.Fatalf("ComPlanoAtivo após migração backfill = %v err=%v", ids2, err)
	}
	var idxNome string
	if err := b2.DB.QueryRow(`SELECT name FROM sqlite_master WHERE type='index' AND name='idx_personagens_plano_ativo'`).Scan(&idxNome); err != nil || idxNome != "idx_personagens_plano_ativo" {
		t.Fatalf("idx_personagens_plano_ativo ausente após migração: %v", err)
	}
}

func TestCacheSessoesEEviccaoSincrona(t *testing.T) {
	b := abrirTeste(t)
	ana, _, _ := b.CriarConta("Ana", "senha-1")
	bia, _, _ := b.CriarConta("Bia", "senha-2")

	tokA1, err := b.CriarSessao(ana)
	if err != nil {
		t.Fatal(err)
	}
	tokA2, err := b.CriarSessao(ana)
	if err != nil {
		t.Fatal(err)
	}
	tokB, err := b.CriarSessao(bia)
	if err != nil {
		t.Fatal(err)
	}

	if c, ok := b.ContaDaSessaoRapida(tokA1); !ok || c != ana {
		t.Fatalf("ContaDaSessaoRapida(tokA1) = %d %v", c, ok)
	}

	// Evicção síncrona de um único token.
	if err := b.EncerrarSessao(tokA1); err != nil {
		t.Fatal(err)
	}
	if _, ok := b.ContaDaSessaoRapida(tokA1); ok {
		t.Fatal("tokA1 deveria ter sido evictado imediatamente")
	}
	if c, ok := b.ContaDaSessaoRapida(tokA2); !ok || c != ana {
		t.Fatalf("tokA2 deveria continuar válido: %d %v", c, ok)
	}

	// Evicção síncrona de todas as sessões da conta.
	if err := b.EncerrarSessoesDaConta(ana); err != nil {
		t.Fatal(err)
	}
	if _, ok := b.ContaDaSessaoRapida(tokA2); ok {
		t.Fatal("tokA2 deveria ter sido evictado por EncerrarSessoesDaConta")
	}

	// AlterarSenha deve invalidar sessões em cache.
	tokA3, _ := b.CriarSessao(ana)
	if err := b.AlterarSenha(ana, "senha-nova"); err != nil {
		t.Fatal(err)
	}
	if _, ok := b.ContaDaSessaoRapida(tokA3); ok {
		t.Fatal("AlterarSenha deveria invalidar tokA3")
	}
	if id, ok, err := b.ConferirSenha("Ana", "senha-nova"); err != nil || !ok || id != ana {
		t.Fatalf("nova senha não funcionou: id=%d ok=%v err=%v", id, ok, err)
	}

	// RemoverConta deve invalidar sessões em cache.
	if err := b.RemoverConta(bia); err != nil {
		t.Fatal(err)
	}
	if _, ok := b.ContaDaSessaoRapida(tokB); ok {
		t.Fatal("RemoverConta deveria invalidar tokB")
	}

	// Cache miss (após limpeza manual do sync.Map) recarrega do pool RO.
	tokA4, _ := b.CriarSessao(ana)
	b.sessoesCache.Delete(resumo(tokA4))
	if c, ok := b.ContaDaSessaoRapida(tokA4); !ok || c != ana {
		t.Fatalf("fallback RO em cache miss falhou: %d %v", c, ok)
	}
}

func TestAlterarSenhaRespeitaNaVez(t *testing.T) {
	b, err := Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()

	ana, ok, err := b.CriarConta("AnaNaVez", "senha inicial ok")
	if err != nil || !ok {
		t.Fatalf("CriarConta: %d %v %v", ana, ok, err)
	}
	tok, err := b.CriarSessao(ana)
	if err != nil {
		t.Fatal(err)
	}

	soltar := make(chan struct{})
	lotou := make(chan struct{}, 1)
	var wg sync.WaitGroup
	total := ArgonConcorrencia() + argonMaxEsperando + 4
	for i := 0; i < total; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, nerr := NaVez(func() (struct{}, error) {
				<-soltar
				return struct{}{}, nil
			})
			if errors.Is(nerr, ErrOcupado) {
				select {
				case lotou <- struct{}{}:
				default:
				}
			}
		}()
	}
	select {
	case <-lotou:
	case <-time.After(5 * time.Second):
		close(soltar)
		wg.Wait()
		t.Fatal("não conseguiu encher a fila NaVez")
	}

	err = b.AlterarSenha(ana, "outra senha forte")
	close(soltar)
	wg.Wait()

	if !errors.Is(err, ErrOcupado) {
		t.Fatalf("AlterarSenha com NaVez cheia = %v, esperado ErrOcupado", err)
	}
	if _, ok := b.ContaDaSessaoRapida(tok); !ok {
		t.Fatal("sessão não deveria ter sido invalidada quando AlterarSenha devolve ErrOcupado")
	}
	if id, ok, err := b.ConferirSenha("AnaNaVez", "senha inicial ok"); err != nil || !ok || id != ana {
		t.Fatalf("senha antiga deveria continuar válida: id=%d ok=%v err=%v", id, ok, err)
	}
}

func TestBancoCacheChaveEOAuthComInvalidacao(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "cache-auth.db")
	b, err := Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()

	ana, ok, err := b.CriarConta("AnaCacheMCP", "senha forte cache mcp")
	if err != nil || !ok {
		t.Fatalf("CriarConta ana: %d %v %v", ana, ok, err)
	}
	bia, ok, err := b.CriarConta("BiaCacheMCP", "senha forte cache mcp 2")
	if err != nil || !ok {
		t.Fatalf("CriarConta bia: %d %v %v", bia, ok, err)
	}

	// 1. Cache da chave MCP e invalidação ao rotacionar/revogar.
	chave1, err := b.GerarChave(ana)
	if err != nil {
		t.Fatal(err)
	}
	if c, ok := b.ContaDaChave(chave1); !ok || c != ana {
		t.Fatalf("ContaDaChave(chave1) = %d %v", c, ok)
	}
	// Cache miss (após limpar entrada) recarrega do pool RO.
	b.chavesCache.Delete(resumo(chave1))
	if c, ok := b.ContaDaChave(chave1); !ok || c != ana {
		t.Fatalf("ContaDaChave fallback RO falhou: %d %v", c, ok)
	}
	// Rotacionar chave invalida a antiga imediatamente e cacheia a nova.
	chave2, err := b.GerarChave(ana)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := b.ContaDaChave(chave1); ok {
		t.Fatal("chave antiga deveria ter sido evictada ao gerar nova")
	}
	if c, ok := b.ContaDaChave(chave2); !ok || c != ana {
		t.Fatalf("chave nova deveria estar válida: %d %v", c, ok)
	}
	// Revogar chave invalida imediatamente.
	if err := b.RevogarChave(ana); err != nil {
		t.Fatal(err)
	}
	if _, ok := b.ContaDaChave(chave2); ok {
		t.Fatal("RevogarChave deveria invalidar cache da chave")
	}

	// 2. Cache de token de acesso OAuth + invalidação em ApagarAutorizacao e LimparOAuth.
	now := agora()
	if !b.CriarClienteOAuth("vc_cache", "AppCache", []string{"http://localhost/cb"}, now) {
		t.Fatal("CriarClienteOAuth falhou")
	}
	authA, err := b.CriarAutorizacao(ana, "vc_cache", "vale:ler vale:jogar", "https://vale.exemplo/mcp", now)
	if err != nil {
		t.Fatal(err)
	}
	atA := NovoToken("vat_", 32)
	rtA := NovoToken("vrt_", 32)
	if err := b.GuardarTokenOAuth(atA, "acesso", authA, "vale:ler vale:jogar", now+3_600_000); err != nil {
		t.Fatal(err)
	}
	if err := b.GuardarTokenOAuth(rtA, "renovacao", authA, "vale:ler vale:jogar", now+30*msPorDia); err != nil {
		t.Fatal(err)
	}
	// Popula cache do access token e confirma hit.
	if r, ok := b.TokenOAuth(atA, "acesso"); !ok || r.Conta != ana || r.Autorizacao != authA {
		t.Fatalf("TokenOAuth(acesso) = %+v %v", r, ok)
	}
	// Refresh token não fica em cache: gastar reflete na hora.
	gastou, err := b.GastarTokenOAuth(rtA)
	if err != nil || !gastou {
		t.Fatalf("GastarTokenOAuth = %v %v", gastou, err)
	}
	if r, ok := b.TokenOAuth(rtA, "renovacao"); !ok || r.Usado != 1 {
		t.Fatalf("refresh token deveria refletir usado=1: %+v %v", r, ok)
	}
	// ApagarAutorizacao invalida access token em cache.
	if c, ok := b.ApagarAutorizacao(authA); !ok || c != ana {
		t.Fatalf("ApagarAutorizacao = %d %v", c, ok)
	}
	if _, ok := b.TokenOAuth(atA, "acesso"); ok {
		t.Fatal("ApagarAutorizacao deveria invalidar cache do token de acesso")
	}

	// 3. AgendarExclusao e RemoverConta invalidam chave MCP e tokens OAuth em cache.
	chaveB, err := b.GerarChave(bia)
	if err != nil {
		t.Fatal(err)
	}
	authB, err := b.CriarAutorizacao(bia, "vc_cache", "vale:ler", "https://vale.exemplo/mcp", now)
	if err != nil {
		t.Fatal(err)
	}
	atB := NovoToken("vat_", 32)
	if err := b.GuardarTokenOAuth(atB, "acesso", authB, "vale:ler", now+3_600_000); err != nil {
		t.Fatal(err)
	}
	if _, ok := b.ContaDaChave(chaveB); !ok {
		t.Fatal("chaveB deveria estar válida")
	}
	if _, ok := b.TokenOAuth(atB, "acesso"); !ok {
		t.Fatal("atB deveria estar válido")
	}
	if _, err := b.AgendarExclusao(bia, now+PrazoExclusao); err != nil {
		t.Fatal(err)
	}
	if _, ok := b.ContaDaChave(chaveB); ok {
		t.Fatal("AgendarExclusao deveria invalidar chaveB em cache")
	}
	if _, ok := b.TokenOAuth(atB, "acesso"); ok {
		t.Fatal("AgendarExclusao deveria invalidar atB em cache")
	}

	// LimparOAuth remove tokens vencidos do cache.
	authA2, err := b.CriarAutorizacao(ana, "vc_cache", "vale:ler", "https://vale.exemplo/mcp", now)
	if err != nil {
		t.Fatal(err)
	}
	atExp := NovoToken("vat_", 32)
	if err := b.GuardarTokenOAuth(atExp, "acesso", authA2, "vale:ler", now+1000); err != nil {
		t.Fatal(err)
	}
	if _, ok := b.TokenOAuth(atExp, "acesso"); !ok {
		t.Fatal("atExp deveria popular cache")
	}
	b.LimparOAuth(now + 2000)
	if _, ok := b.TokenOAuth(atExp, "acesso"); ok {
		t.Fatal("LimparOAuth deveria limpar token expirado do banco e do cache")
	}
}
