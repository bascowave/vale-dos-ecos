package jogo

import (
	"path/filepath"
	"testing"
)

// Uma consulta que leu a credencial antes da revogação não pode devolvê-la ao cache depois dela.
func TestRevogacaoDuranteLeituraNaoFicaNoCache(t *testing.T) {
	b, err := Abrir(filepath.Join(t.TempDir(), "revogacao.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	conta, ok, err := b.CriarConta("AnaRevoga", "senha forte de revogar")
	if err != nil || !ok {
		t.Fatalf("CriarConta: %v %v", ok, err)
	}
	// noMeio roda a revogação entre a leitura do banco e a gravação no cache da próxima consulta.
	noMeio := func(revogar func()) {
		b.aposLerAcesso = func() {
			b.aposLerAcesso = nil
			revogar()
		}
	}

	t.Run("chave revogada", func(t *testing.T) {
		chave, err := b.GerarChave(conta)
		if err != nil {
			t.Fatal(err)
		}
		noMeio(func() {
			if err := b.RevogarChave(conta); err != nil {
				t.Error(err)
			}
		})
		b.ContaDaChave(chave)
		if _, ok := b.ContaDaChave(chave); ok {
			t.Fatal("a chave revogada continuou valendo pelo cache")
		}
	})

	t.Run("chave trocada", func(t *testing.T) {
		velha, err := b.GerarChave(conta)
		if err != nil {
			t.Fatal(err)
		}
		var nova string
		noMeio(func() { nova, err = b.GerarChave(conta) })
		b.ContaDaChave(velha)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := b.ContaDaChave(velha); ok {
			t.Fatal("a chave substituída continuou valendo pelo cache")
		}
		if c, ok := b.ContaDaChave(nova); !ok || c != conta {
			t.Fatalf("a chave nova não vale: %d %v", c, ok)
		}
	})

	t.Run("token OAuth", func(t *testing.T) {
		agoraMs := agora()
		if _, err := b.DB.Exec(`INSERT INTO oauth_clientes (id, nome, redirects, usado) VALUES ('cli', 'App', '[]', ?)`, agoraMs); err != nil {
			t.Fatal(err)
		}
		aut, err := b.CriarAutorizacao(conta, "cli", "jogar", "", agoraMs)
		if err != nil {
			t.Fatal(err)
		}
		if err := b.GuardarTokenOAuth("tok-acesso", "acesso", aut, "jogar", agoraMs+60_000); err != nil {
			t.Fatal(err)
		}
		noMeio(func() { b.ApagarAutorizacao(aut) })
		if _, ok := b.TokenOAuth("tok-acesso", "acesso"); !ok {
			t.Fatal("o token deveria ter sido lido antes da revogação")
		}
		if _, ok := b.TokenOAuth("tok-acesso", "acesso"); ok {
			t.Fatal("o token revogado continuou valendo pelo cache")
		}
	})

	t.Run("sessão encerrada", func(t *testing.T) {
		token, err := b.CriarSessao(conta)
		if err != nil {
			t.Fatal(err)
		}
		b.sessoesCache.Delete(resumo(token))
		noMeio(func() {
			if err := b.EncerrarSessao(token); err != nil {
				t.Error(err)
			}
		})
		b.ContaDaSessao(token)
		if _, ok := b.ContaDaSessao(token); ok {
			t.Fatal("a sessão encerrada continuou valendo pelo cache")
		}
	})

	t.Run("sessão criada durante o encerramento de todas", func(t *testing.T) {
		noMeio(func() {
			if err := b.EncerrarSessoesDaConta(conta); err != nil {
				t.Error(err)
			}
		})
		token, err := b.CriarSessao(conta)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := b.ContaDaSessao(token); ok {
			t.Fatal("a sessão apagada continuou valendo pelo cache")
		}
	})

	t.Run("sessão revogada por id público", func(t *testing.T) {
		token, err := b.CriarSessaoDetalhada(conta, 0, "Chrome · Linux", 0)
		if err != nil {
			t.Fatal(err)
		}
		sessoes, err := b.ListarSessoesAtivas(conta, token, 0)
		if err != nil || len(sessoes) == 0 {
			t.Fatalf("ListarSessoesAtivas: %v len=%d", err, len(sessoes))
		}
		var idPub string
		for _, s := range sessoes {
			if s.Atual {
				idPub = s.ID
				break
			}
		}
		if idPub == "" {
			t.Fatal("sessão atual sem id público")
		}
		b.sessoesCache.Delete(resumo(token))
		noMeio(func() {
			if _, _, ok, err := b.RevogarSessaoPorID(conta, idPub); err != nil || !ok {
				t.Errorf("RevogarSessaoPorID: ok=%v err=%v", ok, err)
			}
		})
		b.ContaDaSessao(token)
		if _, ok := b.ContaDaSessao(token); ok {
			t.Fatal("a sessão revogada por id público continuou valendo pelo cache")
		}
	})

	t.Run("outras sessões revogadas durante leitura", func(t *testing.T) {
		atual, err := b.CriarSessaoDetalhada(conta, 0, "Firefox · Linux", 0)
		if err != nil {
			t.Fatal(err)
		}
		outra, err := b.CriarSessaoDetalhada(conta, 0, "Safari · iPhone", 0)
		if err != nil {
			t.Fatal(err)
		}
		b.sessoesCache.Delete(resumo(outra))
		noMeio(func() {
			if _, err := b.RevogarOutrasSessoes(conta, atual); err != nil {
				t.Error(err)
			}
		})
		b.ContaDaSessao(outra)
		if _, ok := b.ContaDaSessao(outra); ok {
			t.Fatal("a outra sessão revogada continuou valendo pelo cache")
		}
		if c, ok := b.ContaDaSessao(atual); !ok || c != conta {
			t.Fatalf("a sessão atual deveria continuar válida: %d %v", c, ok)
		}
	})
}
