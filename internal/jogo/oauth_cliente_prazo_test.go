package jogo

import (
	"path/filepath"
	"testing"
)

// O app que já foi autorizado precisa continuar registrado depois de perder a
// autorização (teto de 90 dias), senão reconectar dá invalid_client. O que nunca
// foi autorizado continua saindo em 24 h.
func TestClienteOAuthAutorizadoSobreviveALimpeza(t *testing.T) {
	t.Run("sqlite", func(t *testing.T) {
		b, err := Abrir(filepath.Join(t.TempDir(), "cliente.db"))
		if err != nil {
			t.Fatal(err)
		}
		defer b.Fechar()
		provarPrazoClienteOAuth(t, b)
	})
	t.Run("postgres", func(t *testing.T) {
		b, _ := abrirPostgresTeste(t, false)
		provarPrazoClienteOAuth(t, b)
	})
}

func provarPrazoClienteOAuth(t *testing.T, b *Banco) {
	t.Helper()
	conta, ok, err := b.CriarConta("AnaCliente", "senha forte do cliente")
	if err != nil || !ok {
		t.Fatalf("CriarConta: %v %v", ok, err)
	}
	t0 := agora()
	existe := func(id string) bool { _, ok := b.ClienteOAuth(id); return ok }
	criar := func(id string) {
		if !b.CriarClienteOAuth(id, "App", []string{"https://app.exemplo.test/cb"}, t0) {
			t.Fatalf("CriarClienteOAuth %s", id)
		}
	}
	autorizar := func(id string, quando int64) {
		if _, err := b.CriarAutorizacao(conta, id, "vale:ler", "", quando); err != nil {
			t.Fatalf("CriarAutorizacao %s: %v", id, err)
		}
	}

	criar("autorizado")
	autorizar("autorizado", t0)
	// Conectado antes desta regra: usado ainda é a data da autorização.
	criar("antigo")
	autorizar("antigo", t0)
	if _, err := b.exec(`UPDATE oauth_clientes SET usado = ? WHERE id = ?`, t0, "antigo"); err != nil {
		t.Fatal(err)
	}
	criar("nunca")

	b.LimparOAuth(t0 + msPorDia + 3_600_000)
	if existe("nunca") {
		t.Fatal("o app nunca autorizado deveria sumir em 24 h")
	}

	dia91 := t0 + 91*msPorDia
	b.LimparOAuth(dia91) // sem tokens: a autorização cai, o app fica
	if n := len(b.Autorizacoes(conta)); n != 0 {
		t.Fatalf("autorizações vencidas: %d", n)
	}
	b.LimparOAuth(dia91 + 60_000)
	for _, id := range []string{"autorizado", "antigo"} {
		if !existe(id) {
			t.Fatalf("no dia 91 o app %q sumiu: reconectar daria invalid_client", id)
		}
		autorizar(id, dia91+120_000)
	}

	// Sem autorização por mais de 90 dias, o registro sai.
	b.LimparOAuth(dia91 + 200_000)
	b.LimparOAuth(dia91 + 93*msPorDia)
	if existe("autorizado") || existe("antigo") {
		t.Fatal("o app sem autorização há mais de 90 dias deveria sair")
	}
}
