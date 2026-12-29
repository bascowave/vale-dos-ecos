package jogo

import (
	"crypto/rand"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestHardeningO1_MFAControladorSemTOCTOU(t *testing.T) {
	t.Run("ExecutarDesafio_atomico", func(t *testing.T) {
		var relogio atomic.Int64
		relogio.Store(1000)
		ctrl := NewControladorMFA(func() int64 { return relogio.Load() })
		desID, err := ctrl.CriarDesafio(DesafioMFA{Conta: 101})
		if err != nil {
			t.Fatalf("CriarDesafio: %v", err)
		}

		const n = 25
		var emCurso, picoEmCurso, execucoes atomic.Int32
		var bloqueados atomic.Int32
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				_, err := ctrl.ExecutarDesafio(desID, func(_ DesafioMFA) error {
					cur := emCurso.Add(1)
					for {
						prev := picoEmCurso.Load()
						if cur <= prev || picoEmCurso.CompareAndSwap(prev, cur) {
							break
						}
					}
					execucoes.Add(1)
					time.Sleep(10 * time.Millisecond)
					emCurso.Add(-1)
					return ErrMFACodigoInvalido
				})
				if errors.Is(err, ErrMFAMuitasTentativas) || errors.Is(err, ErrMFADesafioInvalido) {
					bloqueados.Add(1)
				}
			}()
		}
		close(start)
		wg.Wait()

		if execucoes.Load() > int32(MFAMaxTentativasDesafio) {
			t.Fatalf("TOCTOU em ExecutarDesafio: executou %d validações (teto=%d)", execucoes.Load(), MFAMaxTentativasDesafio)
		}
		if picoEmCurso.Load() > int32(MFAMaxEmCursoConta) {
			t.Fatalf("excedeu concorrência por conta em ExecutarDesafio: pico=%d (teto=%d)", picoEmCurso.Load(), MFAMaxEmCursoConta)
		}
		if bloqueados.Load() == 0 {
			t.Fatalf("esperava rejeições sob rajada concorrente (bloqueados=%d)", bloqueados.Load())
		}
	})

	t.Run("ExecutarValidacaoConta_atomico", func(t *testing.T) {
		var relogio atomic.Int64
		relogio.Store(2000)
		ctrl := NewControladorMFA(func() int64 { return relogio.Load() })
		const n = 25
		var emCurso, picoEmCurso, execucoes atomic.Int32
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				_ = ctrl.ExecutarValidacaoConta(202, func() error {
					cur := emCurso.Add(1)
					for {
						prev := picoEmCurso.Load()
						if cur <= prev || picoEmCurso.CompareAndSwap(prev, cur) {
							break
						}
					}
					execucoes.Add(1)
					time.Sleep(10 * time.Millisecond)
					emCurso.Add(-1)
					return ErrMFACodigoInvalido
				})
			}()
		}
		close(start)
		wg.Wait()

		if execucoes.Load() > int32(MFAMaxFalhasConta) {
			t.Fatalf("TOCTOU em ExecutarValidacaoConta: executou %d validações (teto=%d)", execucoes.Load(), MFAMaxFalhasConta)
		}
		if picoEmCurso.Load() > int32(MFAMaxEmCursoConta) {
			t.Fatalf("excedeu concorrência por conta em ExecutarValidacaoConta: pico=%d (teto=%d)", picoEmCurso.Load(), MFAMaxEmCursoConta)
		}
	})
}

func TestHardeningO1_MFAControladorLimitesDesafiosERevogacao(t *testing.T) {
	var relogio atomic.Int64
	relogio.Store(1000)
	ctrl := NewControladorMFA(func() int64 { return relogio.Load() })

	// Limite por conta (MFAMaxDesafiosPorConta = 3): o 4º despeja o 1º.
	var ids []string
	for i := 0; i < MFAMaxDesafiosPorConta+2; i++ {
		relogio.Add(10)
		id, err := ctrl.CriarDesafio(DesafioMFA{Conta: 10})
		if err != nil {
			t.Fatalf("CriarDesafio %d: %v", i, err)
		}
		ids = append(ids, id)
	}
	if _, err := ctrl.ConsultarDesafio(ids[0]); err == nil {
		t.Fatal("desafio mais antigo da conta deveria ter sido despejado pelo teto por conta")
	}
	if _, err := ctrl.ConsultarDesafio(ids[len(ids)-1]); err != nil {
		t.Fatalf("desafio mais recente da conta deveria continuar válido: %v", err)
	}

	// RevogarDesafiosDaConta limpa apenas a conta alvo e mantém outras intactas.
	outroID, err := ctrl.CriarDesafio(DesafioMFA{Conta: 20})
	if err != nil {
		t.Fatalf("CriarDesafio conta 20: %v", err)
	}
	ctrl.RevogarDesafiosDaConta(10)
	for _, id := range ids {
		if _, err := ctrl.ConsultarDesafio(id); err == nil {
			t.Fatalf("desafio %s da conta 10 não foi revogado", id)
		}
	}
	if _, err := ctrl.ConsultarDesafio(outroID); err != nil {
		t.Fatalf("desafio da conta 20 não deveria ser afetado por RevogarDesafiosDaConta(10): %v", err)
	}
}

func TestHardeningO1_RedefinirSenhaComTokenDeduplicacaoERevogacaoAgentes(t *testing.T) {
	b, err := Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()

	conta, ok, err := b.CadastrarSocial("ResetDedup", "google", "sub-reset-dedup", "dedup@ex.com")
	if err != nil || !ok {
		t.Fatalf("CadastrarSocial: ok=%v err=%v", ok, err)
	}
	sess, err := b.CriarSessao(conta)
	if err != nil {
		t.Fatal(err)
	}
	chave, err := b.GerarChave(conta)
	if err != nil {
		t.Fatal(err)
	}
	agora := time.Now().UnixMilli()
	if !b.CriarClienteOAuth("cli-reset", "App Reset", []string{"https://cliente.ex/cb"}, agora) {
		t.Fatal("CriarClienteOAuth falhou")
	}
	autID, err := b.CriarAutorizacao(conta, "cli-reset", "vale:ler vale:jogar", "https://vale.ex/mcp", agora)
	if err != nil {
		t.Fatal(err)
	}
	tokAcesso := "vat_reset_acesso_1234567890"
	tokRefresh := "vrt_reset_refresh_1234567890"
	if err := b.GuardarTokenOAuth(tokAcesso, "acesso", autID, "vale:ler vale:jogar", agora+3600_000); err != nil {
		t.Fatal(err)
	}
	if err := b.GuardarTokenOAuth(tokRefresh, "renovacao", autID, "vale:ler vale:jogar", agora+86400_000); err != nil {
		t.Fatal(err)
	}
	// Aquece os caches em memória antes da recuperação.
	if _, ok := b.ContaDaSessaoRapida(sess); !ok {
		t.Fatal("esperava sessão válida antes da recuperação")
	}
	if _, ok := b.ContaDaChave(chave); !ok {
		t.Fatal("esperava chave válida antes da recuperação")
	}
	if _, ok := b.TokenOAuth(tokAcesso, "acesso"); !ok {
		t.Fatal("esperava token OAuth válido antes da recuperação")
	}

	// Cria um token de recuperação e um de verificação pendente; redefinir a senha deve invalidar ambos.
	tok1, err := b.CriarTokenRecuperacao(conta, TipoRecuperarSenha, "dedup@ex.com", 600_000)
	if err != nil {
		t.Fatal(err)
	}
	tok2, err := b.CriarTokenRecuperacao(conta, TipoVerificarEmail, "dedup@ex.com", 600_000)
	if err != nil {
		t.Fatal(err)
	}

	// 20 chamadas paralelas com o mesmo token: apenas 1 executa Argon2id e vence; 19 falham imediatamente.
	const n = 20
	var aceitos, rejeitados atomic.Int32
	start := make(chan struct{})
	var wg sync.WaitGroup
	inicio := time.Now()
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			cid, _, err := b.RedefinirSenhaComToken(tok1, "NovaSenhaForte#2026")
			if err == nil && cid == conta {
				aceitos.Add(1)
			} else if errors.Is(err, ErrTokenRecuperacaoInvalid) {
				rejeitados.Add(1)
			} else {
				t.Errorf("erro inesperado em RedefinirSenhaComToken: cid=%d err=%v", cid, err)
			}
		}()
	}
	close(start)
	wg.Wait()
	dur := time.Since(inicio)

	if aceitos.Load() != 1 || rejeitados.Load() != n-1 {
		t.Fatalf("replay 20x RedefinirSenhaComToken: aceitos=%d rejeitados=%d (dur=%v)", aceitos.Load(), rejeitados.Load(), dur)
	}
	// 20 hashes Argon2id sequenciais levariam dezenas de segundos; 1 hash termina rápido.
	if dur > 12*time.Second {
		t.Fatalf("replay 20x demorou %v — suspeita de regressão na deduplicação pré-Argon2id", dur)
	}

	// Sessão, chave eco_, OAuth access/refresh e o segundo token de recuperação devem estar revogados.
	if _, ok := b.ContaDaSessaoRapida(sess); ok {
		t.Fatal("sessão deveria ter sido revogada na recuperação de senha")
	}
	if _, ok := b.ContaDaChave(chave); ok {
		t.Fatal("chave eco_ deveria ter sido revogada na recuperação de senha")
	}
	if _, ok := b.TokenOAuth(tokAcesso, "acesso"); ok {
		t.Fatal("token OAuth de acesso deveria ter sido revogado na recuperação de senha")
	}
	if _, ok := b.TokenOAuth(tokRefresh, "renovacao"); ok {
		t.Fatal("token OAuth de renovação deveria ter sido revogado na recuperação de senha")
	}
	if len(b.Autorizacoes(conta)) != 0 {
		t.Fatalf("esperava 0 autorizações OAuth restantes, obteve %d", len(b.Autorizacoes(conta)))
	}
	if _, ok := b.ConsultarTokenRecuperacao(tok2, TipoVerificarEmail); ok {
		t.Fatal("token de verificação pendente deveria estar invalidado após recuperação")
	}
}

func TestHardeningO1_AlterarSenhaLimpaTokensRecuperacaoERevogarAgentes(t *testing.T) {
	b, err := Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()

	conta, ok, err := b.CadastrarSocial("AlterarTok", "google", "sub-alt-tok", "alt@ex.com")
	if err != nil || !ok {
		t.Fatalf("CadastrarSocial: ok=%v err=%v", ok, err)
	}
	tokRec, err := b.CriarTokenRecuperacao(conta, TipoRecuperarSenha, "alt@ex.com", 600_000)
	if err != nil {
		t.Fatal(err)
	}
	chave, err := b.GerarChave(conta)
	if err != nil {
		t.Fatal(err)
	}
	agora := time.Now().UnixMilli()
	_ = b.CriarClienteOAuth("cli-alt", "App Alt", []string{"https://cliente.ex/cb"}, agora)
	autID, err := b.CriarAutorizacao(conta, "cli-alt", "vale:ler", "https://vale.ex/mcp", agora)
	if err != nil {
		t.Fatal(err)
	}
	tokAcesso := "vat_alt_acesso_1234567890"
	_ = b.GuardarTokenOAuth(tokAcesso, "acesso", autID, "vale:ler", agora+3600_000)
	_, _ = b.ContaDaChave(chave)
	_, _ = b.TokenOAuth(tokAcesso, "acesso")

	if err := b.AlterarSenha(conta, "SenhaNovaForte#2026"); err != nil {
		t.Fatalf("AlterarSenha: %v", err)
	}
	if _, ok := b.ConsultarTokenRecuperacao(tokRec, TipoRecuperarSenha); ok {
		t.Fatal("AlterarSenha deveria invalidar tokens de recuperação pendentes")
	}
	// Por padrão AlterarSenha preserva agentes; RevogarAgentesDaConta limpa ambos e caches.
	if _, ok := b.ContaDaChave(chave); !ok {
		t.Fatal("chave eco_ deveria continuar válida após AlterarSenha padrão")
	}
	if err := b.RevogarAgentesDaConta(conta); err != nil {
		t.Fatalf("RevogarAgentesDaConta: %v", err)
	}
	if _, ok := b.ContaDaChave(chave); ok {
		t.Fatal("chave eco_ deveria estar revogada após RevogarAgentesDaConta")
	}
	if _, ok := b.TokenOAuth(tokAcesso, "acesso"); ok {
		t.Fatal("token OAuth deveria estar revogado após RevogarAgentesDaConta")
	}
}

func TestHardeningO1_JogadorLeituraNaoMaterializaOffline(t *testing.T) {
	b, err := Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()

	m := NewMundo(b, &OpcoesMundo{Agora: 1_700_000_000_000, Sorte: CriarSorteio(7)})
	defer m.Fechar()

	conta, ok, err := b.CadastrarSocial("LeitorOff", "google", "sub-leitor-off", "leitor@ex.com")
	if err != nil || !ok {
		t.Fatalf("CadastrarSocial: ok=%v err=%v", ok, err)
	}
	// Confirma que personagem não está em m.Jogadores (offline).
	if m.Jogadores[conta] != nil {
		t.Fatal("personagem não deveria começar online em m.Jogadores")
	}

	pSnap, online := m.JogadorLeitura(conta)
	if pSnap == nil || online {
		t.Fatalf("JogadorLeitura offline: p=%v online=%v", pSnap, online)
	}
	if pSnap.D.Nome != "LeitorOff" {
		t.Fatalf("nome inesperado: %q", pSnap.D.Nome)
	}
	if m.Jogadores[conta] != nil {
		t.Fatal("JogadorLeitura materializou personagem offline em m.Jogadores!")
	}

	// Quando o personagem entra, JogadorLeitura devolve a instância viva sem tocar em AgenteEm.
	pVivo := m.Entrar(conta)
	if pVivo == nil {
		t.Fatal("Entrar retornou nil")
	}
	pVivo.AgenteEm = 0
	pRead, online2 := m.JogadorLeitura(conta)
	if pRead != pVivo || !online2 {
		t.Fatalf("JogadorLeitura online: pRead==pVivo=%v online=%v", pRead == pVivo, online2)
	}
	if pVivo.AgenteEm != 0 {
		t.Fatalf("JogadorLeitura alterou AgenteEm para %d", pVivo.AgenteEm)
	}

	// Conferência rápida de criação de cofre MFA só para manter rand usado caso precisemos.
	var k [32]byte
	_, _ = rand.Read(k[:])
	if _, err := NovoCofre(map[string][]byte{"k1": k[:]}, "k1"); err != nil {
		t.Fatal(err)
	}
}
