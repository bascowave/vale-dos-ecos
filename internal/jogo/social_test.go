package jogo

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

func TestNormalizarEmail(t *testing.T) {
	validos := map[string]string{
		"Jogador@Exemplo.COM":        "jogador@exemplo.com",
		"  ana.silva+vale@gmail.com ": "ana.silva+vale@gmail.com",
		"eco_1@sub.dominio.com.br":   "eco_1@sub.dominio.com.br",
	}
	for in, quer := range validos {
		got, ok := NormalizarEmail(in)
		if !ok || got != quer {
			t.Fatalf("NormalizarEmail(%q) = (%q, %v), queria (%q, true)", in, got, ok, quer)
		}
	}
	invalidos := []string{
		"", "sem-arroba", "a@localhost", "a@.com", "a@b.", "a@b..com",
		"Nome <a@b.com>", "a b@c.com", "a@b.com\r\nBcc: x@y.com", "@b.com",
	}
	for _, in := range invalidos {
		if got, ok := NormalizarEmail(in); ok {
			t.Fatalf("NormalizarEmail(%q) deveria falhar, devolveu %q", in, got)
		}
	}
}

func testarSocialEEmailNoBanco(t *testing.T, b *Banco) {
	t.Helper()

	// 1. Cadastro social sem senha local.
	idSocial, ok, err := b.CadastrarSocial("LiaGoogle", "google", "sub-lia-1", "Lia@Gmail.COM")
	if err != nil || !ok || idSocial <= 0 {
		t.Fatalf("CadastrarSocial: id=%d ok=%v err=%v", idSocial, ok, err)
	}
	if tem, err := b.ContaTemSenha(idSocial); err != nil || tem {
		t.Fatalf("conta social nova não deveria ter senha local: tem=%v err=%v", tem, err)
	}
	if b.SenhasAntigas() != 0 {
		t.Fatalf("conta social não deveria contar em SenhasAntigas(): %d", b.SenhasAntigas())
	}
	if _, loginOK, err := b.ConferirSenha("LiaGoogle", "qualquer-coisa"); err != nil || loginOK {
		t.Fatalf("login por senha em conta sem senha deveria falhar: ok=%v err=%v", loginOK, err)
	}

	// Nome duplicado não consome nem cria outra conta.
	if _, okDup, err := b.CadastrarSocial("liagoogle", "google", "sub-outro", "x@y.com"); err != nil || okDup {
		t.Fatalf("nome duplicado: ok=%v err=%v", okDup, err)
	}
	// Mesmo sujeito não pode criar segunda conta.
	if _, okDup, err := b.CadastrarSocial("OutroNome", "google", "sub-lia-1", "lia@gmail.com"); !errors.Is(err, ErrIdentidadeJaVinculada) || okDup {
		t.Fatalf("sujeito duplicado: ok=%v err=%v", okDup, err)
	}

	// Busca social e estado de acesso.
	achada, tem, err := b.BuscarContaSocial("google", "sub-lia-1")
	if err != nil || !tem || achada != idSocial {
		t.Fatalf("BuscarContaSocial: id=%d tem=%v err=%v", achada, tem, err)
	}
	est, err := b.EstadoAcesso(idSocial)
	if err != nil || est.TemSenha || len(est.Identidades) != 1 || est.Identidades[0].Email != "lia@gmail.com" {
		t.Fatalf("EstadoAcesso inicial inesperado: %+v err=%v", est, err)
	}

	// Proteção contra lockout: não pode desvincular único método sem senha.
	if rem, err := b.DesvincularIdentidadeSocial(idSocial, "google"); !errors.Is(err, ErrUltimoMetodoAcesso) || rem {
		t.Fatalf("deveria bloquear desvínculo do único método: rem=%v err=%v", rem, err)
	}

	// Definir senha local libera login por senha e desvínculo do Google.
	if err := b.AlterarSenha(idSocial, "minha frase local forte"); err != nil {
		t.Fatalf("AlterarSenha em conta social: %v", err)
	}
	if tem, err := b.ContaTemSenha(idSocial); err != nil || !tem {
		t.Fatalf("após AlterarSenha, ContaTemSenha deveria ser true: tem=%v err=%v", tem, err)
	}
	if cid, loginOK, err := b.ConferirSenha("LiaGoogle", "minha frase local forte"); err != nil || !loginOK || cid != idSocial {
		t.Fatalf("login com nova senha local falhou: id=%d ok=%v err=%v", cid, loginOK, err)
	}
	if rem, err := b.DesvincularIdentidadeSocial(idSocial, "google"); err != nil || !rem {
		t.Fatalf("desvincular após criar senha: rem=%v err=%v", rem, err)
	}
	if _, tem, err := b.BuscarContaSocial("google", "sub-lia-1"); err != nil || tem {
		t.Fatalf("identidade não deveria mais existir: tem=%v err=%v", tem, err)
	}

	// Vínculo a conta tradicional + proteção contra roubo por outra conta.
	idTrad, ok, err := b.CriarConta("BetoTrad", "frase antiga segura")
	if err != nil || !ok {
		t.Fatalf("CriarConta: ok=%v err=%v", ok, err)
	}
	if err := b.VincularIdentidadeSocial(idTrad, "google", "sub-beto", "beto@gmail.com"); err != nil {
		t.Fatalf("VincularIdentidadeSocial: %v", err)
	}
	if err := b.VincularIdentidadeSocial(idSocial, "google", "sub-beto", "beto@gmail.com"); !errors.Is(err, ErrIdentidadeJaVinculada) {
		t.Fatalf("deveria recusar vincular sujeito já pertencente a outra conta: %v", err)
	}
	// Mesma conta pode atualizar último uso/email de forma idempotente.
	if err := b.VincularIdentidadeSocial(idTrad, "google", "sub-beto", "beto.novo@gmail.com"); err != nil {
		t.Fatalf("re-vincular mesma conta deveria atualizar: %v", err)
	}
	if err := b.AtualizarUsoSocial("google", "sub-beto", "beto.final@gmail.com"); err != nil {
		t.Fatalf("AtualizarUsoSocial: %v", err)
	}

	// 2. Verificação opcional de e-mail e unicidade.
	tokVer, err := b.CriarTokenRecuperacao(idTrad, TipoVerificarEmail, "Beto@Exemplo.com", 30*60_000)
	if err != nil || tokVer == "" {
		t.Fatalf("CriarTokenRecuperacao verificar_email: %v", err)
	}
	// Reuso ou token novo invalida o anterior.
	tokVer2, err := b.CriarTokenRecuperacao(idTrad, TipoVerificarEmail, "Beto@Exemplo.com", 30*60_000)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.ConfirmarVerificacaoEmail(tokVer); !errors.Is(err, ErrTokenRecuperacaoInvalid) {
		t.Fatalf("token antigo deveria ter sido invalidado: %v", err)
	}
	cVer, emVer, err := b.ConfirmarVerificacaoEmail(tokVer2)
	if err != nil || cVer != idTrad || emVer != "beto@exemplo.com" {
		t.Fatalf("ConfirmarVerificacaoEmail: conta=%d email=%q err=%v", cVer, emVer, err)
	}
	// Consumo é único.
	if _, _, err := b.ConfirmarVerificacaoEmail(tokVer2); !errors.Is(err, ErrTokenRecuperacaoInvalid) {
		t.Fatalf("reuso de token verificar_email deveria falhar: %v", err)
	}
	// Busca por e-mail verificado.
	if cid, nome, achou := b.ContaPorEmailVerificado("BETO@exemplo.com"); !achou || cid != idTrad || nome != "BetoTrad" {
		t.Fatalf("ContaPorEmailVerificado: id=%d nome=%q achou=%v", cid, nome, achou)
	}
	// Outra conta não consegue verificar o mesmo e-mail.
	tokDup, err := b.CriarTokenRecuperacao(idSocial, TipoVerificarEmail, "beto@exemplo.com", 30*60_000)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.ConfirmarVerificacaoEmail(tokDup); !errors.Is(err, ErrEmailEmUso) {
		t.Fatalf("deveria retornar ErrEmailEmUso: %v", err)
	}

	// 3. Recuperação de senha: consumo atômico concorrente e derrubada de sessões e navegadores confiáveis.
	sess, err := b.CriarSessao(idTrad)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := b.ContaDaSessao(sess); !ok {
		t.Fatal("sessão deveria estar ativa")
	}
	dispTok, _, err := b.CriarDispositivoConfiavel(idTrad, agora())
	if err != nil {
		t.Fatal(err)
	}
	if okDisp, err := b.ValidarDispositivoConfiavel(idTrad, dispTok, agora()); err != nil || !okDisp {
		t.Fatalf("dispositivo confiável deveria estar válido antes da recuperação: ok=%v err=%v", okDisp, err)
	}
	tokRec, err := b.CriarTokenRecuperacao(idTrad, TipoRecuperarSenha, "beto@exemplo.com", 15*60_000)
	if err != nil {
		t.Fatal(err)
	}
	// Concorrência: 4 goroutines tentando consumir o mesmo token de recuperação ao mesmo tempo.
	var sucessos atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if c, nome, err := b.RedefinirSenhaComToken(tokRec, "nova senha recuperada 99"); err == nil && c == idTrad && nome == "BetoTrad" {
				sucessos.Add(1)
			}
		}()
	}
	wg.Wait()
	if sucessos.Load() != 1 {
		t.Fatalf("esperado exatamente 1 consumo atômico do token, obteve %d", sucessos.Load())
	}
	if _, ok := b.ContaDaSessao(sess); ok {
		t.Fatal("sessão antiga deveria ter sido invalidada após redefinição")
	}
	if okDisp, err := b.ValidarDispositivoConfiavel(idTrad, dispTok, agora()); err != nil || okDisp {
		t.Fatalf("dispositivo confiável antigo deveria ter sido revogado após redefinição: ok=%v err=%v", okDisp, err)
	}
	if cid, ok, err := b.ConferirSenha("BetoTrad", "nova senha recuperada 99"); err != nil || !ok || cid != idTrad {
		t.Fatalf("nova senha após recuperação falhou: id=%d ok=%v err=%v", cid, ok, err)
	}

	// Remoção de e-mail.
	if err := b.RemoverEmailVerificado(idTrad); err != nil {
		t.Fatalf("RemoverEmailVerificado: %v", err)
	}
	if _, _, achou := b.ContaPorEmailVerificado("beto@exemplo.com"); achou {
		t.Fatal("e-mail removido não deveria ser encontrado")
	}
	b.LimparTokensRecuperacao(agora() + 2*3_600_000)
}

func TestSocialEEmailSQLite(t *testing.T) {
	b, err := Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	testarSocialEEmailNoBanco(t, b)
}

func TestPostgresSocialEEmail(t *testing.T) {
	b, _ := abrirPostgresTeste(t, true)
	testarSocialEEmailNoBanco(t, b)
}
