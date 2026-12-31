package jogo

import (
	"encoding/base32"
	"encoding/base64"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func cofreMFATeste(t *testing.T, kid string, b byte) *Cofre {
	t.Helper()
	c, err := NovoCofre(map[string][]byte{kid: chaveTeste(b)}, kid)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestHOTPVetoresOficiaisRFC4226(t *testing.T) {
	// RFC 4226 Apêndice D — segredo ASCII "12345678901234567890".
	chave := []byte("12345678901234567890")
	esperados := []string{
		"755224", "287082", "359152", "969429", "338314",
		"254676", "287922", "162583", "399871", "520489",
	}
	for c, quer := range esperados {
		if got := CodigoHOTP(chave, uint64(c)); got != quer {
			t.Errorf("HOTP(%d) = %s, esperado %s", c, got, quer)
		}
	}
}

func TestTOTPVetoresOficiaisRFC6238EJanela(t *testing.T) {
	// RFC 6238 Apêndice B (SHA-1, passo 30 s, últimos 6 dígitos da tabela oficial de 8 dígitos).
	segredo := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString([]byte("12345678901234567890"))
	casos := []struct {
		unix int64
		quer string
	}{
		{59, "287082"},
		{1111111109, "081804"},
		{1111111111, "050471"},
		{1234567890, "005924"},
		{2000000000, "279037"},
		{20000000000, "353130"},
	}
	for _, c := range casos {
		got, err := CodigoTOTP(segredo, time.Unix(c.unix, 0))
		if err != nil || got != c.quer {
			t.Errorf("TOTP(%d) = %q (err=%v), esperado %s", c.unix, got, err, c.quer)
		}
	}

	// Janela ±1 passo (±30 s) aceita, ±2 passos rejeitada.
	t0 := time.Unix(1_700_000_010, 0) // passo = 56666667
	passoBase := t0.Unix() / TOTPPeriodoSeg
	for _, delta := range []int64{-2, -1, 0, 1, 2} {
		cod, err := CodigoTOTP(segredo, time.Unix(t0.Unix()+delta*TOTPPeriodoSeg, 0))
		if err != nil {
			t.Fatal(err)
		}
		// Testa também normalização de espaço e hífen.
		formatado := cod[:3] + " " + cod[3:]
		passo, ok := ValidarCodigoTOTP(segredo, formatado, t0)
		deveria := delta >= -1 && delta <= 1
		if ok != deveria {
			t.Errorf("delta=%d: ok=%v, esperado %v", delta, ok, deveria)
		}
		if ok && passo != passoBase+delta {
			t.Errorf("delta=%d: passo=%d, esperado %d", delta, passo, passoBase+delta)
		}
	}

	// Entradas malformadas e timestamp negativo.
	for _, ruim := range []string{"", "12345", "1234567", "12a456", "abcdef"} {
		if _, ok := ValidarCodigoTOTP(segredo, ruim, t0); ok {
			t.Errorf("código inválido aceito: %q", ruim)
		}
	}
	if _, ok := ValidarCodigoTOTP(segredo, "287082", time.Unix(-1, 0)); ok {
		t.Fatal("instante negativo não deveria validar")
	}

	uri := URITOTP("", "Liana", segredo)
	if !strings.HasPrefix(uri, "otpauth://totp/Vale%20dos%20Ecos:Liana?") ||
		!strings.Contains(uri, "secret="+segredo) ||
		!strings.Contains(uri, "algorithm=SHA1") ||
		!strings.Contains(uri, "digits=6") ||
		!strings.Contains(uri, "period=30") {
		t.Fatalf("URI TOTP inesperada: %s", uri)
	}
}

func TestCodigosRecuperacaoFormatoENormalizacao(t *testing.T) {
	codigos, err := GerarCodigosRecuperacao(0)
	if err != nil {
		t.Fatal(err)
	}
	if len(codigos) != MFACodigosRecuperacaoQtd {
		t.Fatalf("qtd = %d, esperado %d", len(codigos), MFACodigosRecuperacaoQtd)
	}
	vistos := map[string]bool{}
	for _, c := range codigos {
		if len(c) != 14 || c[4] != '-' || c[9] != '-' {
			t.Fatalf("formato inesperado: %q", c)
		}
		if vistos[c] {
			t.Fatalf("código duplicado: %q", c)
		}
		vistos[c] = true
		norm, ok := NormalizarCodigoRecuperacao(strings.ToLower(strings.ReplaceAll(c, "-", " ")))
		if !ok || len(norm) != MFACodigoRecuperacaoChars {
			t.Fatalf("normalização falhou para %q -> %q %v", c, norm, ok)
		}
		for _, proibido := range []byte{'0', '1', 'I', 'O'} {
			if strings.IndexByte(norm, proibido) >= 0 {
				t.Fatalf("caractere ambíguo %q em %q", proibido, norm)
			}
		}
	}
	for _, ruim := range []string{"", "AAAA-BBBB-CCC", "AAAA-BBBB-CCCC-D", "AAAA-BBBB-0000", "AAAA-BBBB-IIII"} {
		if _, ok := NormalizarCodigoRecuperacao(ruim); ok {
			t.Errorf("código de recuperação inválido aceito: %q", ruim)
		}
	}
}

func TestCofreMFADoAmbienteERotacaoHelpers(t *testing.T) {
	// Ambas vazias -> MFA desligado sem erro.
	if c, err := CofreMFADoAmbiente(func(string) string { return "" }); err != nil || c != nil {
		t.Fatalf("ambiente vazio: c=%v err=%v", c, err)
	}
	k1 := base64.RawURLEncoding.EncodeToString(chaveTeste(1))
	k2 := base64.RawURLEncoding.EncodeToString(chaveTeste(2))

	// Configuração parcial ou malformada -> erro.
	for _, par := range [][2]string{
		{"v1:" + k1, ""},
		{"", "v1"},
		{"v1:" + k1, "v2"},
		{"v1:invalido", "v1"},
	} {
		env := map[string]string{"MFA_ENCRYPTION_KEYS": par[0], "MFA_ENCRYPTION_ACTIVE": par[1]}
		if _, err := CofreMFADoAmbiente(func(k string) string { return env[k] }); err == nil {
			t.Errorf("configuração inválida aceita: %v", par)
		}
	}

	env := map[string]string{
		"MFA_ENCRYPTION_KEYS":   "v1:" + k1 + ",v2:" + k2,
		"MFA_ENCRYPTION_ACTIVE": "v2",
	}
	c, err := CofreMFADoAmbiente(func(k string) string { return env[k] })
	if err != nil || c == nil || c.Ativa() != "v2" {
		t.Fatalf("CofreMFADoAmbiente: c=%v err=%v", c, err)
	}
	if !c.PrecisaRotacao("v1.v1.a.b") || c.PrecisaRotacao("v1.v2.a.b") {
		t.Fatal("PrecisaRotacao devolveu resultado inesperado")
	}
}

func TestControladorMFALimitesExpiracaoEConcorrencia(t *testing.T) {
	var relogio atomic.Int64
	relogio.Store(1_700_000_000_000)
	ctrl := NewControladorMFA(func() int64 { return relogio.Load() })

	// 1. TTL de 5 minutos.
	tokExp, err := ctrl.CriarDesafio(DesafioMFA{Conta: 1, Finalidade: "login", Cookie: true})
	if err != nil {
		t.Fatal(err)
	}
	if d, err := ctrl.ConsultarDesafio(tokExp); err != nil || d.Conta != 1 || !d.Cookie {
		t.Fatalf("ConsultarDesafio: %+v %v", d, err)
	}
	relogio.Add(MFATTLDesafioMs)
	if _, err := ctrl.ConsultarDesafio(tokExp); !errors.Is(err, ErrMFADesafioInvalido) {
		t.Fatalf("desafio vencido deveria retornar ErrMFADesafioInvalido, veio %v", err)
	}

	// 2. Máximo de 5 tentativas por desafio (queima na 5ª falha).
	tok5, err := ctrl.CriarDesafio(DesafioMFA{Conta: 2, Finalidade: "login"})
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 4; i++ {
		if _, err := ctrl.ExecutarDesafio(tok5, func(DesafioMFA) error { return ErrMFACodigoInvalido }); !errors.Is(err, ErrMFACodigoInvalido) {
			t.Fatalf("tentativa %d: esperado ErrMFACodigoInvalido, veio %v", i, err)
		}
	}
	if _, err := ctrl.ExecutarDesafio(tok5, func(DesafioMFA) error { return ErrMFACodigoInvalido }); !errors.Is(err, ErrMFAMuitasTentativas) {
		t.Fatalf("5ª tentativa deveria queimar com ErrMFAMuitasTentativas, veio %v", err)
	}
	if _, err := ctrl.ExecutarDesafio(tok5, func(DesafioMFA) error { return nil }); !errors.Is(err, ErrMFADesafioInvalido) {
		t.Fatalf("desafio já queimado deveria retornar ErrMFADesafioInvalido, veio %v", err)
	}

	// 3. Máximo de 10 falhas por conta a cada 10 minutos (já temos 5 da conta 2).
	tok5b, err := ctrl.CriarDesafio(DesafioMFA{Conta: 2, Finalidade: "login"})
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 5; i++ {
		_, _ = ctrl.ExecutarDesafio(tok5b, func(DesafioMFA) error { return ErrMFACodigoInvalido })
	}
	if !ctrl.ContaBloqueada(2) {
		t.Fatal("conta 2 deveria estar bloqueada após 10 falhas em 10 min")
	}
	if _, err := ctrl.CriarDesafio(DesafioMFA{Conta: 2, Finalidade: "login"}); !errors.Is(err, ErrMFAMuitasTentativas) {
		t.Fatalf("conta bloqueada não deveria emitir novo desafio: %v", err)
	}
	// Após 10 min a janela libera.
	relogio.Add(MFAJanelaFalhasMs)
	if ctrl.ContaBloqueada(2) {
		t.Fatal("bloqueio deveria expirar após 10 min")
	}

	// 4. Concorrência: 20 goroutines com código inválido executam validar no máximo 5 vezes.
	tokConcFail, err := ctrl.CriarDesafio(DesafioMFA{Conta: 3, Finalidade: "login"})
	if err != nil {
		t.Fatal(err)
	}
	var chamadas atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = ctrl.ExecutarDesafio(tokConcFail, func(DesafioMFA) error {
				chamadas.Add(1)
				return ErrMFACodigoInvalido
			})
		}()
	}
	wg.Wait()
	// MFAMaxEmCursoConta limita validações simultâneas por conta, então a rajada
	// concorrente pode rejeitar parte das goroutines antes de validar (1..MFAMaxTentativasDesafio).
	if got := chamadas.Load(); got < 1 || got > MFAMaxTentativasDesafio {
		t.Fatalf("validar chamado %d vezes, esperado entre 1 e %d", got, MFAMaxTentativasDesafio)
	}

	// 5. Concorrência: 20 goroutines disputando o mesmo desafio com 1 vitória -> exatamente 1 conclui e conta não acumula falhas.
	tokConcOK, err := ctrl.CriarDesafio(DesafioMFA{Conta: 4, Finalidade: "oauth", PedidoOAuth: "ped1"})
	if err != nil {
		t.Fatal(err)
	}
	var venceu, ganhou atomic.Int32
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d, err := ctrl.ExecutarDesafio(tokConcOK, func(DesafioMFA) error {
				if venceu.CompareAndSwap(0, 1) {
					return nil
				}
				return ErrMFACodigoReutilizado
			})
			if err == nil && d.PedidoOAuth == "ped1" {
				ganhou.Add(1)
			}
		}()
	}
	wg.Wait()
	if ganhou.Load() != 1 {
		t.Fatalf("exatamente 1 goroutine deveria concluir o desafio, concluíram %d", ganhou.Load())
	}
	if ctrl.ContaBloqueada(4) {
		t.Fatal("conta 4 não deveria ficar bloqueada após conclusão bem-sucedida")
	}
}

// testarMFANoBanco valida todas as operações de persistência MFA no SQLite e no PostgreSQL 17.
func testarMFANoBanco(t *testing.T, b *Banco, dsnReabrir string) {
	t.Helper()
	ana, ok, err := b.CriarConta("Ana", "senha-forte-ana")
	if err != nil || !ok {
		t.Fatalf("CriarConta Ana: %v", err)
	}
	bia, ok, err := b.CriarConta("Bia", "senha-forte-bia")
	if err != nil || !ok {
		t.Fatalf("CriarConta Bia: %v", err)
	}
	cofre1 := cofreMFATeste(t, "v1", 11)

	// 1. Iniciar cadastro sem cofre falha; com cofre grava envelope cifrado e gera QR decodificável.
	if _, err := b.IniciarCadastroMFA(ana, "Ana", "", nil); !errors.Is(err, ErrMFASemCofre) {
		t.Fatalf("sem cofre deveria retornar ErrMFASemCofre, veio %v", err)
	}
	cad1, err := b.IniciarCadastroMFA(ana, "Ana", "", cofre1)
	if err != nil {
		t.Fatalf("IniciarCadastroMFA: %v", err)
	}
	if cad1.Segredo == "" || !strings.HasPrefix(cad1.URI, "otpauth://totp/") || !strings.HasPrefix(cad1.QRDataURI, "data:image/svg+xml;base64,") {
		t.Fatalf("CadastroMFA incompleto: %+v", cad1)
	}
	qr, err := CodificarQR(cad1.URI)
	if err != nil || decodificarQRTeste(t, qr) != cad1.URI {
		t.Fatalf("QR gerado para URI TOTP inválido: %v", err)
	}

	// Confirma que o banco guarda apenas o envelope cifrado, nunca o segredo em claro.
	var segredoBD string
	if err := b.queryRow(`SELECT segredo FROM mfa_totp WHERE conta = ?`, ana).Scan(&segredoBD); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(segredoBD, "v1.v1.") || strings.Contains(segredoBD, cad1.Segredo) {
		t.Fatalf("segredo no banco não está cifrado com v1: %q", segredoBD)
	}

	// Reiniciar cadastro pendente gera novo segredo sem erro.
	cad, err := b.IniciarCadastroMFA(ana, "Ana", "", cofre1)
	if err != nil || cad.Segredo == cad1.Segredo {
		t.Fatalf("reiniciar cadastro pendente: err=%v mesmoSegredo=%v", err, cad != nil && cad.Segredo == cad1.Segredo)
	}
	stPend, err := b.StatusMFA(ana, 1_700_000_000_000)
	if err != nil || stPend.Ativo || !stPend.Pendente {
		t.Fatalf("StatusMFA pendente inesperado: %+v err=%v", stPend, err)
	}

	// 2. Confirmar cadastro com código errado falha; com código válido ativa e devolve 8 códigos de recuperação.
	inst0 := time.Unix(1_700_000_010, 0)
	if _, err := b.ConfirmarCadastroMFA(ana, "000000", cofre1, inst0); !errors.Is(err, ErrMFACodigoInvalido) {
		// Caso 1-em-1M de 000000 bater de verdade, tenta outro código.
		if _, err2 := b.ConfirmarCadastroMFA(ana, "999999", cofre1, inst0); !errors.Is(err2, ErrMFACodigoInvalido) {
			t.Fatalf("código inválido aceito na confirmação: %v / %v", err, err2)
		}
	}
	cod0, err := CodigoTOTP(cad.Segredo, inst0)
	if err != nil {
		t.Fatal(err)
	}
	codigosRec, err := b.ConfirmarCadastroMFA(ana, cod0, cofre1, inst0)
	if err != nil {
		t.Fatalf("ConfirmarCadastroMFA: %v", err)
	}
	if len(codigosRec) != MFACodigosRecuperacaoQtd {
		t.Fatalf("retornou %d códigos, esperado %d", len(codigosRec), MFACodigosRecuperacaoQtd)
	}
	if ativo, err := b.TemMFAAtivo(ana); err != nil || !ativo {
		t.Fatalf("TemMFAAtivo(ana) = (%v, %v), esperado (true, nil)", ativo, err)
	}
	if ativos, err := b.ContasComMFAAtivo(); err != nil || ativos != 1 {
		t.Fatalf("ContasComMFAAtivo() = (%d, %v), esperado (1, nil)", ativos, err)
	}
	if ativoBia, err := b.TemMFAAtivo(bia); err != nil || ativoBia {
		t.Fatalf("TemMFAAtivo(bia sem linha) = (%v, %v), esperado (false, nil)", ativoBia, err)
	}
	// Não pode reiniciar nem reconfirmar enquanto ativo.
	if _, err := b.IniciarCadastroMFA(ana, "Ana", "", cofre1); !errors.Is(err, ErrMFAJaAtivo) {
		t.Fatalf("IniciarCadastroMFA já ativo: %v", err)
	}
	if _, err := b.ConfirmarCadastroMFA(ana, cod0, cofre1, inst0); !errors.Is(err, ErrMFAJaAtivo) {
		t.Fatalf("ConfirmarCadastroMFA já ativo: %v", err)
	}
	// Confirma que os códigos de recuperação no banco são apenas hashes (nenhum em claro).
	var hashRec string
	if err := b.queryRow(`SELECT codigo FROM mfa_codigos WHERE conta = ? LIMIT 1`, ana).Scan(&hashRec); err != nil {
		t.Fatal(err)
	}
	if len(hashRec) != 64 || strings.Contains(hashRec, "-") {
		t.Fatalf("código no banco não parece SHA-256 hex: %q", hashRec)
	}

	// 3. AAD por conta: copiar o envelope de Ana para Bia tem de falhar na decifração!
	if err := b.queryRow(`SELECT segredo FROM mfa_totp WHERE conta = ?`, ana).Scan(&segredoBD); err != nil {
		t.Fatal(err)
	}
	if _, err := b.exec(`INSERT INTO mfa_totp (conta, segredo, ativo, ultimo_passo, criado, ativado_em) VALUES (?, ?, ?, -1, 1, 1)`,
		bia, segredoBD, b.boolVal(true)); err != nil {
		t.Fatal(err)
	}
	inst1 := inst0.Add(30 * time.Second)
	cod1, _ := CodigoTOTP(cad.Segredo, inst1)
	if ok, err := b.VerificarTOTP(bia, cod1, cofre1, inst1); ok || err == nil {
		t.Fatalf("envelope copiado de outra conta deveria falhar AAD: ok=%v err=%v", ok, err)
	}
	if err := b.DesativarMFA(bia); err != nil {
		t.Fatal(err)
	}

	// 4. Anti-replay: o código da confirmação (inst0) não pode ser reusado no mesmo passo.
	if ok, err := b.VerificarTOTP(ana, cod0, cofre1, inst0); ok || !errors.Is(err, ErrMFACodigoReutilizado) {
		t.Fatalf("replay do passo da confirmação deveria falhar com ErrMFACodigoReutilizado: ok=%v err=%v", ok, err)
	}

	// Concorrência anti-replay: 12 goroutines submetendo o mesmo código válido do passo inst1.
	var totpVenceu, totpReplay atomic.Int32
	var wg sync.WaitGroup
	for range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, err := b.VerificarTOTP(ana, cod1, cofre1, inst1)
			if ok && err == nil {
				totpVenceu.Add(1)
			} else if errors.Is(err, ErrMFACodigoReutilizado) {
				totpReplay.Add(1)
			} else {
				t.Errorf("erro inesperado em VerificarTOTP concorrente: ok=%v err=%v", ok, err)
			}
		}()
	}
	wg.Wait()
	if totpVenceu.Load() != 1 || totpReplay.Load() != 11 {
		t.Fatalf("anti-replay concorrente: venceu=%d replay=%d (esperado 1 e 11)", totpVenceu.Load(), totpReplay.Load())
	}

	// 5. Consumo atômico concorrente de código de recuperação (12 goroutines no mesmo código).
	alvoRec := codigosRec[0]
	var recVenceu, recInvalido atomic.Int32
	for i := range 12 {
		wg.Add(1)
		variante := alvoRec
		if i%2 == 1 {
			variante = strings.ToLower(strings.ReplaceAll(alvoRec, "-", " "))
		}
		go func(v string) {
			defer wg.Done()
			ok, err := b.ConsumirCodigoRecuperacao(ana, v, inst1.UnixMilli())
			if ok && err == nil {
				recVenceu.Add(1)
			} else if errors.Is(err, ErrMFACodigoInvalido) {
				recInvalido.Add(1)
			} else {
				t.Errorf("erro inesperado em ConsumirCodigoRecuperacao concorrente: ok=%v err=%v", ok, err)
			}
		}(variante)
	}
	wg.Wait()
	if recVenceu.Load() != 1 || recInvalido.Load() != 11 {
		t.Fatalf("recuperação concorrente: venceu=%d invalido=%d (esperado 1 e 11)", recVenceu.Load(), recInvalido.Load())
	}
	st, err := b.StatusMFA(ana, inst1.UnixMilli())
	if err != nil || !st.Ativo || st.CodigosRestantes != MFACodigosRecuperacaoQtd-1 {
		t.Fatalf("StatusMFA após 1 uso: %+v err=%v", st, err)
	}

	// 6. Regeneração de códigos invalida os antigos (inclusive os ainda não usados).
	novosRec, err := b.RegenerarCodigosRecuperacao(ana, inst1.UnixMilli()+1000)
	if err != nil || len(novosRec) != MFACodigosRecuperacaoQtd {
		t.Fatalf("RegenerarCodigosRecuperacao: len=%d err=%v", len(novosRec), err)
	}
	if ok, err := b.ConsumirCodigoRecuperacao(ana, codigosRec[1], inst1.UnixMilli()+2000); ok || !errors.Is(err, ErrMFACodigoInvalido) {
		t.Fatalf("código antigo não foi invalidado na regeneração: ok=%v err=%v", ok, err)
	}
	if ok, err := b.ConsumirCodigoRecuperacao(ana, novosRec[0], inst1.UnixMilli()+2000); !ok || err != nil {
		t.Fatalf("novo código regenerado deveria valer: ok=%v err=%v", ok, err)
	}

	// 7. Rotação do cofre MFA (v1 -> v2) e verificação posterior só com v2.
	cofre12, err := NovoCofre(map[string][]byte{"v1": chaveTeste(11), "v2": chaveTeste(22)}, "v2")
	if err != nil {
		t.Fatal(err)
	}
	nRot, err := b.RotacionarCofreMFA(cofre12)
	if err != nil || nRot != 1 {
		t.Fatalf("RotacionarCofreMFA(v1->v2): n=%d err=%v", nRot, err)
	}
	// Segunda rotação é no-op (0 registros).
	if nRot2, err := b.RotacionarCofreMFA(cofre12); err != nil || nRot2 != 0 {
		t.Fatalf("segunda rotação deveria ser no-op: n=%d err=%v", nRot2, err)
	}
	cofreSo2 := cofreMFATeste(t, "v2", 22)
	inst2 := inst1.Add(30 * time.Second)
	cod2, _ := CodigoTOTP(cad.Segredo, inst2)
	if ok, err := b.VerificarTOTP(ana, cod2, cofreSo2, inst2); !ok || err != nil {
		t.Fatalf("VerificarTOTP só com v2 após rotação falhou: ok=%v err=%v", ok, err)
	}

	// 8. Dispositivos confiáveis (30 dias, só hash, revogados por AlterarSenha e AgendarExclusao).
	nowMs := inst2.UnixMilli()
	dispTok, expiraDisp, err := b.CriarDispositivoConfiavel(ana, nowMs)
	if err != nil || dispTok == "" || expiraDisp != nowMs+MFADiasDispositivo*msPorDia {
		t.Fatalf("CriarDispositivoConfiavel: tok=%q exp=%d err=%v", dispTok, expiraDisp, err)
	}
	if ok, err := b.ValidarDispositivoConfiavel(ana, dispTok, nowMs+1000); !ok || err != nil {
		t.Fatalf("dispositivo válido recusado: ok=%v err=%v", ok, err)
	}
	if ok, err := b.ValidarDispositivoConfiavel(bia, dispTok, nowMs+1000); ok || err != nil {
		t.Fatalf("dispositivo de Ana aceito para Bia: ok=%v err=%v", ok, err)
	}
	if ok, err := b.ValidarDispositivoConfiavel(ana, dispTok, expiraDisp+1); ok || err != nil {
		t.Fatalf("dispositivo expirado aceito: ok=%v err=%v", ok, err)
	}
	// Trocar senha revoga dispositivos confiáveis.
	if err := b.AlterarSenha(ana, "nova-senha-mfa-123"); err != nil {
		t.Fatal(err)
	}
	if ok, err := b.ValidarDispositivoConfiavel(ana, dispTok, nowMs+2000); ok || err != nil {
		t.Fatalf("AlterarSenha deveria revogar dispositivos confiáveis: ok=%v err=%v", ok, err)
	}
	// AgendarExclusao revoga dispositivos confiáveis mantendo mfa_totp intacto caso desista.
	dispTok2, _, err := b.CriarDispositivoConfiavel(ana, nowMs)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.AgendarExclusao(ana, nowMs+PrazoExclusao); err != nil {
		t.Fatal(err)
	}
	if ok, err := b.ValidarDispositivoConfiavel(ana, dispTok2, nowMs+1000); ok || err != nil {
		t.Fatalf("AgendarExclusao deveria revogar dispositivos confiáveis: ok=%v err=%v", ok, err)
	}
	if ativo, err := b.TemMFAAtivo(ana); err != nil || !ativo {
		t.Fatalf("AgendarExclusao não deveria desligar MFA (quem cancela ainda precisa do 2º fator): ativo=%v err=%v", ativo, err)
	}
	if _, err := b.CancelarExclusao(ana); err != nil {
		t.Fatal(err)
	}

	// 9. Marcação sessoes.mfa_em, cache e step-up 5 min.
	sess, err := b.CriarSessao(ana)
	if err != nil {
		t.Fatal(err)
	}
	if _, tem := b.SessaoMFAEm(sess); tem {
		t.Fatal("sessão recém-criada sem MFA não deveria ter mfa_em")
	}
	agoraReal := time.Now().UnixMilli()
	if mudou, err := b.MarcarSessaoMFA(sess, agoraReal); err != nil || !mudou {
		t.Fatalf("MarcarSessaoMFA: mudou=%v err=%v", mudou, err)
	}
	if em, tem := b.SessaoMFAEm(sess); !tem || em != agoraReal {
		t.Fatalf("SessaoMFAEm = %d %v, esperado %d", em, tem, agoraReal)
	}
	// Cache miss precisa reler mfa_em do banco.
	b.sessoesCache.Delete(resumo(sess))
	if !b.SessaoMFARecente(sess, agoraReal+MFAJanelaStepUpMs-1000, MFAJanelaStepUpMs) {
		t.Fatal("SessaoMFARecente deveria ser true dentro de 5 min")
	}
	if b.SessaoMFARecente(sess, agoraReal+MFAJanelaStepUpMs+1000, MFAJanelaStepUpMs) {
		t.Fatal("SessaoMFARecente deveria ser false após 5 min")
	}
	sessComMFA, err := b.CriarSessaoComMFA(ana, agoraReal)
	if err != nil {
		t.Fatal(err)
	}
	if em, tem := b.SessaoMFAEm(sessComMFA); !tem || em != agoraReal {
		t.Fatalf("CriarSessaoComMFA não manteve mfa_em: %d %v", em, tem)
	}

	// 10. DesativarMFA limpa tabelas MFA e sessoes.mfa_em sem derrubar sessão nem chave eco_.
	chaveEco, err := b.GerarChave(ana)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.DesativarMFA(ana); err != nil {
		t.Fatal(err)
	}
	if ativo, err := b.TemMFAAtivo(ana); err != nil || ativo {
		t.Fatalf("MFA deveria estar desativado: ativo=%v err=%v", ativo, err)
	}
	if ativos, err := b.ContasComMFAAtivo(); err != nil || ativos != 0 {
		t.Fatalf("ContasComMFAAtivo deveria ser 0: ativos=%d err=%v", ativos, err)
	}
	if c, ok := b.ContaDaSessao(sess); !ok || c != ana {
		t.Fatal("DesativarMFA não deveria derrubar a sessão ativa")
	}
	if _, tem := b.SessaoMFAEm(sess); tem {
		t.Fatal("DesativarMFA deveria limpar sessoes.mfa_em")
	}
	if c, ok := b.ContaDaChave(chaveEco); !ok || c != ana {
		t.Fatal("DesativarMFA não deveria revogar a chave de agente")
	}

	// 11. Reabrir banco (e migração idempotente de sessoes sem coluna mfa_em).
	if dsnReabrir != "" {
		if _, err := b.DB.Exec(`ALTER TABLE sessoes DROP COLUMN mfa_em`); err != nil {
			t.Fatalf("simular banco sem sessoes.mfa_em: %v", err)
		}
		b2, err := Abrir(dsnReabrir)
		if err != nil {
			t.Fatalf("reabrir banco migrando sessoes.mfa_em: %v", err)
		}
		defer b2.Fechar()
		if c, ok := b2.ContaDaSessao(sess); !ok || c != ana {
			t.Fatalf("sessão existente deveria sobreviver à migração de mfa_em: %d %v", c, ok)
		}
		if mudou, err := b2.MarcarSessaoMFA(sess, time.Now().UnixMilli()); err != nil || !mudou {
			t.Fatalf("MarcarSessaoMFA pós-migração: %v %v", mudou, err)
		}
	}

	// 12. Cascata ao remover conta limpa registros MFA.
	cadBia, err := b.IniciarCadastroMFA(bia, "Bia", "", cofreSo2)
	if err != nil {
		t.Fatal(err)
	}
	codBia, _ := CodigoTOTP(cadBia.Segredo, inst2)
	if _, err := b.ConfirmarCadastroMFA(bia, codBia, cofreSo2, inst2); err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.CriarDispositivoConfiavel(bia, nowMs); err != nil {
		t.Fatal(err)
	}
	if err := b.RemoverConta(bia); err != nil {
		t.Fatal(err)
	}
	for _, tab := range []string{"mfa_totp", "mfa_codigos", "mfa_dispositivos"} {
		var n int
		if err := b.queryRow(`SELECT COUNT(*) FROM `+tab+` WHERE conta = ?`, bia).Scan(&n); err != nil || n != 0 {
			t.Errorf("cascata em %s deixou %d linhas (err=%v)", tab, n, err)
		}
	}
}

func TestMFABancoSQLite(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "vale-mfa.db")
	b, err := Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Fechar() })
	testarMFANoBanco(t, b, arq)
}

func TestPostgresMFABanco(t *testing.T) {
	b, dsn := abrirPostgresTeste(t, true)
	testarMFANoBanco(t, b, dsn)
}

// testarMFAErroNoBanco valida que falhas de consulta no banco nunca são tratadas como ausência de MFA.
func testarMFAErroNoBanco(t *testing.T, b *Banco) {
	t.Helper()
	ana, ok, err := b.CriarConta("ErroAna", "senha-forte-erro-ana")
	if err != nil || !ok {
		t.Fatalf("CriarConta ErroAna: %v", err)
	}
	sem, ok, err := b.CriarConta("ErroSem", "senha-forte-erro-sem")
	if err != nil || !ok {
		t.Fatalf("CriarConta ErroSem: %v", err)
	}
	cofre := cofreMFATeste(t, "v1", 31)
	inst := time.Unix(1_700_000_010, 0)
	cad, err := b.IniciarCadastroMFAEm(ana, "ErroAna", "", cofre, inst.UnixMilli())
	if err != nil {
		t.Fatalf("IniciarCadastroMFAEm: %v", err)
	}
	cod, err := CodigoTOTP(cad.Segredo, inst)
	if err != nil {
		t.Fatal(err)
	}
	codigosRec, err := b.ConfirmarCadastroMFA(ana, cod, cofre, inst)
	if err != nil {
		t.Fatalf("ConfirmarCadastroMFA: %v", err)
	}

	// Confirma linha de base antes da falha: conta com MFA = (true, nil), sem linha = (false, nil).
	if ativo, err := b.TemMFAAtivo(ana); err != nil || !ativo {
		t.Fatalf("base TemMFAAtivo(ana) = (%v, %v)", ativo, err)
	}
	if ativo, err := b.TemMFAAtivo(sem); err != nil || ativo {
		t.Fatalf("base TemMFAAtivo(sem) = (%v, %v)", ativo, err)
	}
	if n, err := b.ContasComMFAAtivo(); err != nil || n != 1 {
		t.Fatalf("base ContasComMFAAtivo = (%d, %v)", n, err)
	}

	// Induz erro real de consulta na tabela mfa_totp com o pool ainda vivo (reproduz erro em SQLite e PostgreSQL 17).
	if _, err := b.exec(`DROP TABLE mfa_totp`); err != nil {
		t.Fatalf("DROP TABLE mfa_totp: %v", err)
	}
	if ativo, err := b.TemMFAAtivo(ana); err == nil || ativo {
		t.Fatalf("TemMFAAtivo(ana) diante de erro de banco deveria falhar: ativo=%v err=%v", ativo, err)
	}
	if ativo, err := b.TemMFAAtivo(sem); err == nil || ativo {
		t.Fatalf("TemMFAAtivo(sem) diante de erro de banco deveria falhar: ativo=%v err=%v", ativo, err)
	}
	if n, err := b.ContasComMFAAtivo(); err == nil || n != 0 {
		t.Fatalf("ContasComMFAAtivo diante de erro de banco deveria falhar: n=%d err=%v", n, err)
	}
	if ok, err := b.VerificarTOTP(ana, cod, cofre, inst.Add(30*time.Second)); ok || err == nil || errors.Is(err, ErrMFANaoAtivo) {
		t.Fatalf("VerificarTOTP diante de erro de banco não pode devolver ErrMFANaoAtivo: ok=%v err=%v", ok, err)
	}
	if ok, err := b.ConsumirCodigoRecuperacao(ana, "invalido", inst.UnixMilli()); ok || err == nil || errors.Is(err, ErrMFANaoAtivo) {
		t.Fatalf("ConsumirCodigoRecuperacao (malformado) diante de erro de banco não pode devolver ErrMFANaoAtivo: ok=%v err=%v", ok, err)
	}
	if ok, err := b.ConsumirCodigoRecuperacao(ana, codigosRec[0], inst.UnixMilli()); ok || err == nil || errors.Is(err, ErrMFANaoAtivo) {
		t.Fatalf("ConsumirCodigoRecuperacao (válido) diante de erro de banco não pode devolver ErrMFANaoAtivo: ok=%v err=%v", ok, err)
	}
}

func TestMFAErroBancoSQLite(t *testing.T) {
	b, err := Abrir(filepath.Join(t.TempDir(), "vale-mfa-erro.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Fechar() })
	testarMFAErroNoBanco(t, b)

	// Banco fechado também devolve erro explícito.
	bFechado, err := Abrir(filepath.Join(t.TempDir(), "vale-mfa-fechado.db"))
	if err != nil {
		t.Fatal(err)
	}
	_ = bFechado.Fechar()
	if _, err := bFechado.TemMFAAtivo(1); err == nil {
		t.Fatal("TemMFAAtivo em banco fechado deveria retornar erro")
	}
	if _, err := bFechado.ContasComMFAAtivo(); err == nil {
		t.Fatal("ContasComMFAAtivo em banco fechado deveria retornar erro")
	}
}

func TestPostgresMFAErroBanco(t *testing.T) {
	b, _ := abrirPostgresTeste(t, true)
	testarMFAErroNoBanco(t, b)
}

// testarMFARotacaoEPendencias valida descarte de pendências irrecuperáveis, expiração de pendências antigas
// e interrupção segura da inicialização quando uma conta com MFA ativo não pode ser descriptografada.
func testarMFARotacaoEPendencias(t *testing.T, b *Banco) {
	t.Helper()
	pendAband, ok, err := b.CriarConta("PendAband", "senha-forte-pend-1")
	if err != nil || !ok {
		t.Fatalf("CriarConta PendAband: %v", err)
	}
	pendExp, ok, err := b.CriarConta("PendExp", "senha-forte-pend-2")
	if err != nil || !ok {
		t.Fatalf("CriarConta PendExp: %v", err)
	}
	ativa, ok, err := b.CriarConta("AtivaRot", "senha-forte-ativa-3")
	if err != nil || !ok {
		t.Fatalf("CriarConta AtivaRot: %v", err)
	}
	pendRec, ok, err := b.CriarConta("PendRec", "senha-forte-pend-4")
	if err != nil || !ok {
		t.Fatalf("CriarConta PendRec: %v", err)
	}
	pendOrfa, ok, err := b.CriarConta("PendOrfa", "senha-forte-pend-5")
	if err != nil || !ok {
		t.Fatalf("CriarConta PendOrfa: %v", err)
	}

	cofre1 := cofreMFATeste(t, "v1", 41)
	cofre2 := cofreMFATeste(t, "v2", 42)
	cofre3 := cofreMFATeste(t, "v3", 43)
	cofre9 := cofreMFATeste(t, "v9", 49)
	cofre12, err := NovoCofre(map[string][]byte{"v1": chaveTeste(41), "v2": chaveTeste(42)}, "v2")
	if err != nil {
		t.Fatal(err)
	}

	contarLinha := func(conta int64) int {
		t.Helper()
		var n int
		if err := b.queryRow(`SELECT COUNT(*) FROM mfa_totp WHERE conta = ?`, conta).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	t0 := time.Unix(1_700_000_000, 0)
	t0Ms := t0.UnixMilli()

	// 1. Reprodução do bloqueador: zero contas MFA ativas + 1 cadastro pendente sob v1 + troca direta para v2.
	if _, err := b.IniciarCadastroMFAEm(pendAband, "PendAband", "", cofre1, t0Ms); err != nil {
		t.Fatalf("IniciarCadastroMFAEm pendAband: %v", err)
	}
	if ativos, err := b.ContasComMFAAtivo(); err != nil || ativos != 0 {
		t.Fatalf("esperava 0 contas ativas, veio %d err=%v", ativos, err)
	}
	if ativo, err := b.TemMFAAtivo(pendAband); err != nil || ativo {
		t.Fatalf("cadastro pendente não pode contar como MFA ativo: ativo=%v err=%v", ativo, err)
	}
	if nRot, err := b.rotacionarCofreMFA(cofre2, t0Ms+60_000); err != nil || nRot != 0 {
		t.Fatalf("RotacionarCofreMFA com zero ativas e pendente irrecuperável deveria iniciar sem erro: n=%d err=%v", nRot, err)
	}
	if contarLinha(pendAband) != 0 {
		t.Fatal("cadastro pendente irrecuperável deveria ter sido descartado")
	}

	// 2. Expiração de pendências antigas: StatusMFA, ConfirmarCadastroMFA e LimparMFAPendentesExpirados.
	cadExp, err := b.IniciarCadastroMFAEm(pendExp, "PendExp", "", cofre1, t0Ms)
	if err != nil {
		t.Fatalf("IniciarCadastroMFAEm pendExp: %v", err)
	}
	if st, err := b.StatusMFA(pendExp, t0Ms+MFATTLPendenteMs-1000); err != nil || !st.Pendente || st.Ativo {
		t.Fatalf("StatusMFA antes de expirar: %+v err=%v", st, err)
	}
	instExp := time.UnixMilli(t0Ms + MFATTLPendenteMs)
	if st, err := b.StatusMFA(pendExp, instExp.UnixMilli()); err != nil || st.Pendente || st.Ativo {
		t.Fatalf("StatusMFA após expirar deveria marcar pendente=false: %+v err=%v", st, err)
	}
	codExp, err := CodigoTOTP(cadExp.Segredo, instExp)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.ConfirmarCadastroMFA(pendExp, codExp, cofre1, instExp); !errors.Is(err, ErrMFACadastroPendenteAusente) {
		t.Fatalf("ConfirmarCadastroMFA após expiração deveria retornar ErrMFACadastroPendenteAusente, veio %v", err)
	}
	if contarLinha(pendExp) != 0 {
		t.Fatal("ConfirmarCadastroMFA deveria apagar o cadastro pendente expirado")
	}

	// LimparMFAPendentesExpirados remove pendência vencida, mas preserva conta ativa antiga e pendência recente.
	cadAtiva, err := b.IniciarCadastroMFAEm(ativa, "AtivaRot", "", cofre1, t0Ms)
	if err != nil {
		t.Fatal(err)
	}
	codAtiva, err := CodigoTOTP(cadAtiva.Segredo, t0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.ConfirmarCadastroMFA(ativa, codAtiva, cofre1, t0); err != nil {
		t.Fatal(err)
	}
	if _, err := b.IniciarCadastroMFAEm(pendExp, "PendExp", "", cofre1, t0Ms); err != nil {
		t.Fatal(err)
	}
	t1Ms := t0Ms + MFATTLPendenteMs + 60_000
	cadRec, err := b.IniciarCadastroMFAEm(pendRec, "PendRec", "", cofre1, t1Ms-5*60_000)
	if err != nil {
		t.Fatal(err)
	}
	nLimpas, err := b.LimparMFAPendentesExpirados(t1Ms)
	if err != nil || nLimpas != 1 {
		t.Fatalf("LimparMFAPendentesExpirados = (%d, %v), esperado (1, nil)", nLimpas, err)
	}
	if contarLinha(pendExp) != 0 || contarLinha(ativa) != 1 || contarLinha(pendRec) != 1 {
		t.Fatalf("estado inesperado pós-limpeza: pendExp=%d ativa=%d pendRec=%d", contarLinha(pendExp), contarLinha(ativa), contarLinha(pendRec))
	}

	// 3. Rotação planejada v1->v2 com mistura de: ativa antiga, pendente antiga, pendente recente e pendente órfã (v9).
	if _, err := b.IniciarCadastroMFAEm(pendExp, "PendExp", "", cofre1, t0Ms); err != nil {
		t.Fatal(err)
	}
	if _, err := b.IniciarCadastroMFAEm(pendOrfa, "PendOrfa", "", cofre9, t1Ms-60_000); err != nil {
		t.Fatal(err)
	}
	nRot, err := b.rotacionarCofreMFA(cofre12, t1Ms)
	if err != nil || nRot != 2 {
		t.Fatalf("rotacionarCofreMFA(v1->v2) misto = (%d, %v), esperado (2, nil)", nRot, err)
	}
	if contarLinha(pendExp) != 0 || contarLinha(pendOrfa) != 0 {
		t.Fatalf("pendências expiradas/irrecuperáveis deveriam ser descartadas: pendExp=%d pendOrfa=%d", contarLinha(pendExp), contarLinha(pendOrfa))
	}
	// Conta ativa continua validando só com v2.
	t1 := time.UnixMilli(t1Ms)
	codAtivaV2, _ := CodigoTOTP(cadAtiva.Segredo, t1)
	if ok, err := b.VerificarTOTP(ativa, codAtivaV2, cofre2, t1); !ok || err != nil {
		t.Fatalf("VerificarTOTP da conta ativa só com v2 falhou: ok=%v err=%v", ok, err)
	}
	// Pendência recente foi recifrada para v2 e conclui confirmação com v2.
	codRecV2, _ := CodigoTOTP(cadRec.Segredo, t1)
	if _, err := b.ConfirmarCadastroMFA(pendRec, codRecV2, cofre2, t1); err != nil {
		t.Fatalf("ConfirmarCadastroMFA da pendência recente recifrada falhou: %v", err)
	}

	// 4. Segurança mantida: conta com MFA ativo ilegível com chave errada (v3) DEVE abortar inicialização
	// sem apagar uma pendência recente válida.
	if _, err := b.IniciarCadastroMFAEm(pendOrfa, "PendOrfa", "", cofre2, t1Ms); err != nil {
		t.Fatal(err)
	}
	if _, err := b.rotacionarCofreMFA(cofre3, t1Ms+1000); err == nil {
		t.Fatal("RotacionarCofreMFA deveria falhar quando conta com MFA ativo não abre com o cofre")
	}
	if contarLinha(pendOrfa) != 1 {
		t.Fatal("falha de chave em conta ativa não deveria descartar pendência antes de abortar")
	}
}

func TestMFARotacaoEPendenciasSQLite(t *testing.T) {
	b, err := Abrir(filepath.Join(t.TempDir(), "vale-mfa-rot.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Fechar() })
	testarMFARotacaoEPendencias(t, b)
}

func TestPostgresMFARotacaoEPendencias(t *testing.T) {
	b, _ := abrirPostgresTeste(t, true)
	testarMFARotacaoEPendencias(t, b)
}
