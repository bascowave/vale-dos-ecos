// mfa.go — autenticação em dois fatores (TOTP RFC 6238/4226, cofre cifrado por conta,
// códigos de recuperação de uso único, dispositivos confiáveis e controle de desafios/tentativas).

package jogo

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"database/sql"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// TOTPIssuerPadrao é o emissor exibido no aplicativo autenticador.
	TOTPIssuerPadrao = "Vale dos Ecos"
	// TOTPSegredoBytes é o tamanho do segredo aleatório TOTP (160 bits, RFC 4226/6238).
	TOTPSegredoBytes = 20
	// TOTPDigitos é o tamanho do código TOTP.
	TOTPDigitos = 6
	// TOTPPeriodoSeg é a duração de cada passo TOTP, em segundos.
	TOTPPeriodoSeg int64 = 30
	// TOTPJanelaPassos é a tolerância de atraso/adiantamento (±1 passo = ±30 s).
	TOTPJanelaPassos int64 = 1

	// MFACodigosRecuperacaoQtd é a quantidade de códigos de recuperação gerados por ativação.
	MFACodigosRecuperacaoQtd = 8
	// MFACodigoRecuperacaoChars é o tamanho de cada código de recuperação (12 × 5 bits = 60 bits).
	MFACodigoRecuperacaoChars = 12
	// MFADiasDispositivo é a validade do cookie de navegador confiável, em dias.
	MFADiasDispositivo = 30
	// MFATTLDesafioMs é a validade de um desafio temporário de MFA (5 min).
	MFATTLDesafioMs int64 = 5 * 60_000
	// MFATTLPendenteMs é o prazo máximo para concluir um cadastro pendente de autenticador (30 min).
	MFATTLPendenteMs int64 = 30 * 60_000
	// MFAMaxTentativasDesafio é o máximo de tentativas antes de invalidar o desafio.
	MFAMaxTentativasDesafio = 5
	// MFAMaxFalhasConta é o máximo de falhas de MFA por conta dentro da janela.
	MFAMaxFalhasConta = 10
	// MFAJanelaFalhasMs é a janela de limite de falhas de MFA por conta (10 min).
	MFAJanelaFalhasMs int64 = 10 * 60_000
	// MFAJanelaStepUpMs é a janela de confirmação recente de MFA para ações sensíveis (5 min).
	MFAJanelaStepUpMs int64 = 5 * 60_000
)

var (
	// ErrMFASemCofre indica que o servidor não tem chaves MFA configuradas.
	ErrMFASemCofre = errors.New("mfa: cofre de criptografia não configurado")
	// ErrMFAJaAtivo indica tentativa de iniciar ou confirmar MFA numa conta que já o tem ativo.
	ErrMFAJaAtivo = errors.New("mfa: autenticação em dois fatores já está ativa")
	// ErrMFANaoAtivo indica operação que exige MFA ativo numa conta sem MFA.
	ErrMFANaoAtivo = errors.New("mfa: autenticação em dois fatores não está ativa")
	// ErrMFACadastroPendenteAusente indica tentativa de confirmar sem cadastro pendente.
	ErrMFACadastroPendenteAusente = errors.New("mfa: nenhum cadastro pendente de autenticador")
	// ErrMFACodigoInvalido indica código TOTP ou de recuperação incorreto ou malformado.
	ErrMFACodigoInvalido = errors.New("mfa: código inválido")
	// ErrMFACodigoReutilizado indica tentativa de reutilizar um passo TOTP já aceito.
	ErrMFACodigoReutilizado = errors.New("mfa: código já utilizado; aguarde o próximo")
	// ErrMFADesafioInvalido indica desafio ausente, expirado ou já consumido.
	ErrMFADesafioInvalido = errors.New("mfa: desafio expirado ou inválido")
	// ErrMFAMuitasTentativas indica limite de tentativas atingido no desafio ou na conta.
	ErrMFAMuitasTentativas = errors.New("mfa: muitas tentativas; aguarde alguns minutos")
)

var base32SemPad = base32.StdEncoding.WithPadding(base32.NoPadding)

// Alfabeto de 32 caracteres sem ambiguidade visual (sem 0, 1, I, O): 5 bits exatos por caractere.
const alfabetoRecuperacao = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// ===== TOTP (RFC 4226 / RFC 6238) ===========================================

// GerarSegredoTOTP sorteia 20 bytes (160 bits) e devolve em Base32 RFC 4648 sem padding.
func GerarSegredoTOTP() (string, error) {
	b := make([]byte, TOTPSegredoBytes)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("mfa: gerar segredo: %w", err)
	}
	return base32SemPad.EncodeToString(b), nil
}

// DecodificarSegredoTOTP valida e converte um segredo Base32 (sem padding) em bytes.
func DecodificarSegredoTOTP(segredo string) ([]byte, error) {
	limpo := strings.ToUpper(strings.TrimSpace(segredo))
	limpo = strings.NewReplacer(" ", "", "-", "", "=", "").Replace(limpo)
	if limpo == "" {
		return nil, ErrMFACodigoInvalido
	}
	b, err := base32SemPad.DecodeString(limpo)
	if err != nil || len(b) < 16 || len(b) > 64 {
		return nil, ErrMFACodigoInvalido
	}
	return b, nil
}

// CodigoHOTP calcula o código HOTP de 6 dígitos (RFC 4226, HMAC-SHA1) para chave e contador.
func CodigoHOTP(chave []byte, contador uint64) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], contador)
	mac := hmac.New(sha1.New, chave)
	_, _ = mac.Write(msg[:])
	sum := mac.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	bin := (uint32(sum[off]&0x7f) << 24) |
		(uint32(sum[off+1]) << 16) |
		(uint32(sum[off+2]) << 8) |
		uint32(sum[off+3])
	return fmt.Sprintf("%06d", bin%1_000_000)
}

// CodigoTOTP calcula o código TOTP de 6 dígitos (RFC 6238, passo 30 s) no instante informado.
func CodigoTOTP(segredo string, instante time.Time) (string, error) {
	if instante.Unix() < 0 {
		return "", ErrMFACodigoInvalido
	}
	chave, err := DecodificarSegredoTOTP(segredo)
	if err != nil {
		return "", err
	}
	return CodigoHOTP(chave, uint64(instante.Unix()/TOTPPeriodoSeg)), nil
}

// NormalizarCodigoTOTP remove espaços e hífens e exige exatamente 6 dígitos ASCII.
func NormalizarCodigoTOTP(codigo string) (string, bool) {
	var buf [TOTPDigitos]byte
	n := 0
	for i := 0; i < len(codigo); i++ {
		c := codigo[i]
		if c == ' ' || c == '-' || c == '\t' || c == '\n' || c == '\r' {
			continue
		}
		if c < '0' || c > '9' || n >= TOTPDigitos {
			return "", false
		}
		buf[n] = c
		n++
	}
	if n != TOTPDigitos {
		return "", false
	}
	return string(buf[:]), true
}

// ValidarCodigoTOTP verifica o código TOTP aceitando janela ±1 passo (±30 s) em tempo constante.
// Devolve o número do passo que casou e true quando válido.
func ValidarCodigoTOTP(segredo, codigo string, instante time.Time) (int64, bool) {
	if instante.Unix() < 0 {
		return 0, false
	}
	norm, ok := NormalizarCodigoTOTP(codigo)
	if !ok {
		return 0, false
	}
	chave, err := DecodificarSegredoTOTP(segredo)
	if err != nil {
		return 0, false
	}
	passoBase := instante.Unix() / TOTPPeriodoSeg
	normBytes := []byte(norm)
	var achadoPasso int64
	achou := false
	// Avalia todos os passos da janela sem curto-circuito para não vazar deslocamento pelo tempo.
	for delta := -TOTPJanelaPassos; delta <= TOTPJanelaPassos; delta++ {
		passo := passoBase + delta
		if passo < 0 {
			continue
		}
		esperado := CodigoHOTP(chave, uint64(passo))
		if subtle.ConstantTimeCompare(normBytes, []byte(esperado)) == 1 {
			achadoPasso = passo
			achou = true
		}
	}
	return achadoPasso, achou
}

// URITOTP monta a URI padrão otpauth://totp/... compatível com aplicativos autenticadores.
func URITOTP(issuer, nomeConta, segredo string) string {
	emissor := strings.TrimSpace(issuer)
	if emissor == "" {
		emissor = TOTPIssuerPadrao
	}
	conta := strings.TrimSpace(nomeConta)
	rotulo := url.PathEscape(emissor) + ":" + url.PathEscape(conta)
	q := url.Values{}
	q.Set("secret", segredo)
	q.Set("issuer", emissor)
	q.Set("algorithm", "SHA1")
	q.Set("digits", strconv.Itoa(TOTPDigitos))
	q.Set("period", strconv.FormatInt(TOTPPeriodoSeg, 10))
	return "otpauth://totp/" + rotulo + "?" + q.Encode()
}

// ===== Códigos de recuperação ===============================================

// GerarCodigosRecuperacao cria n códigos de recuperação únicos de 60 bits no formato XXXX-XXXX-XXXX.
func GerarCodigosRecuperacao(n int) ([]string, error) {
	if n <= 0 {
		n = MFACodigosRecuperacaoQtd
	}
	vistos := make(map[string]struct{}, n)
	codigos := make([]string, 0, n)
	for len(codigos) < n {
		var bruto [MFACodigoRecuperacaoChars]byte
		if _, err := rand.Read(bruto[:]); err != nil {
			return nil, fmt.Errorf("mfa: gerar códigos de recuperação: %w", err)
		}
		var chars [MFACodigoRecuperacaoChars]byte
		for i, b := range bruto {
			// 32 divide 256 exatamente (8×32): zero viés de módulo.
			chars[i] = alfabetoRecuperacao[b&31]
		}
		formatado := string(chars[0:4]) + "-" + string(chars[4:8]) + "-" + string(chars[8:12])
		if _, dup := vistos[formatado]; dup {
			continue
		}
		vistos[formatado] = struct{}{}
		codigos = append(codigos, formatado)
	}
	return codigos, nil
}

// NormalizarCodigoRecuperacao remove espaços/hífens, converte para maiúsculas e valida o alfabeto.
func NormalizarCodigoRecuperacao(codigo string) (string, bool) {
	var buf [MFACodigoRecuperacaoChars]byte
	n := 0
	for i := 0; i < len(codigo); i++ {
		c := codigo[i]
		if c == ' ' || c == '-' || c == '\t' || c == '\n' || c == '\r' {
			continue
		}
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		if n >= MFACodigoRecuperacaoChars || strings.IndexByte(alfabetoRecuperacao, c) < 0 {
			return "", false
		}
		buf[n] = c
		n++
	}
	if n != MFACodigoRecuperacaoChars {
		return "", false
	}
	return string(buf[:]), true
}

// HashCodigoRecuperacao calcula o SHA-256 com separação de domínio para guardar no banco.
func HashCodigoRecuperacao(normalizado string) string {
	return Resumo("mfa-rec:" + normalizado)
}

// ===== Persistência MFA no Banco (SQLite + PostgreSQL 17) ===================

func mfaAAD(conta int64) []byte {
	return []byte("totp:conta:" + strconv.FormatInt(conta, 10))
}

func mfaPendenteExpirado(criado, agoraMs int64) bool {
	return agoraMs-criado >= MFATTLPendenteMs
}

// garantirMFA adiciona sessoes.mfa_em em bancos anteriores à Sprint 2 de autenticação.
func (b *Banco) garantirMFA(ctx context.Context) error {
	tem, err := b.temColuna(ctx, "sessoes", "mfa_em")
	if err != nil || tem {
		return err
	}
	if _, err := b.exec(`ALTER TABLE sessoes ADD COLUMN mfa_em BIGINT`); err != nil {
		return fmt.Errorf("banco: migração de sessoes.mfa_em: %w", err)
	}
	return nil
}

// CadastroMFA traz os dados exibidos uma única vez durante o pareamento do aplicativo autenticador.
type CadastroMFA struct {
	Segredo   string `json:"segredo"`
	URI       string `json:"uri"`
	QRSVG     string `json:"qrSvg"`
	QRDataURI string `json:"qrDataUri"`
}

// StatusMFA resume a situação do segundo fator de uma conta.
type StatusMFA struct {
	Ativo              bool  `json:"ativo"`
	Pendente           bool  `json:"pendente"`
	AtivadoEm          int64 `json:"ativadoEm,omitempty"`
	CodigosRestantes   int   `json:"codigosRestantes"`
	DispositivosAtivos int   `json:"dispositivosAtivos"`
	SessoesAtivas      int   `json:"sessoesAtivas"`
}

// IniciarCadastroMFA sorteia um segredo TOTP, cifra com o cofre vinculado ao ID da conta
// (AAD "totp:conta:<id>") e grava como pendente. Recusa se o MFA já estiver ativo.
func (b *Banco) IniciarCadastroMFA(conta int64, nomeConta, issuer string, cofre *Cofre) (*CadastroMFA, error) {
	return b.IniciarCadastroMFAEm(conta, nomeConta, issuer, cofre, agora())
}

// IniciarCadastroMFAEm é a variante com relógio explícito de IniciarCadastroMFA.
func (b *Banco) IniciarCadastroMFAEm(conta int64, nomeConta, issuer string, cofre *Cofre, agoraMs int64) (*CadastroMFA, error) {
	if cofre == nil {
		return nil, ErrMFASemCofre
	}
	if agoraMs <= 0 {
		agoraMs = agora()
	}
	segredo, err := GerarSegredoTOTP()
	if err != nil {
		return nil, err
	}
	cifrado, err := cofre.Cifrar([]byte(segredo), mfaAAD(conta))
	if err != nil {
		return nil, fmt.Errorf("mfa: cifrar segredo: %w", err)
	}
	uri := URITOTP(issuer, nomeConta, segredo)
	qr, err := CodificarQR(uri)
	if err != nil {
		return nil, fmt.Errorf("mfa: gerar qr: %w", err)
	}

	now := agoraMs
	err = b.Transacao(func() error {
		var ativo bool
		qErr := b.queryRow(`SELECT ativo FROM mfa_totp WHERE conta = ?`, conta).Scan(&ativo)
		if qErr == nil && ativo {
			return ErrMFAJaAtivo
		}
		if qErr != nil && !errors.Is(qErr, sql.ErrNoRows) {
			return fmt.Errorf("mfa: consultar estado: %w", qErr)
		}
		_, err := b.exec(`INSERT INTO mfa_totp (conta, segredo, ativo, ultimo_passo, criado, ativado_em)
			VALUES (?, ?, ?, -1, ?, NULL)
			ON CONFLICT (conta) DO UPDATE SET segredo = excluded.segredo, ativo = excluded.ativo,
			ultimo_passo = -1, criado = excluded.criado, ativado_em = NULL`,
			conta, cifrado, b.boolVal(false), now)
		if err != nil {
			return fmt.Errorf("mfa: salvar cadastro pendente: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &CadastroMFA{
		Segredo:   segredo,
		URI:       uri,
		QRSVG:     qr.SVG(),
		QRDataURI: qr.DataURI(),
	}, nil
}

// ConfirmarCadastroMFA valida o primeiro código TOTP contra o segredo pendente, ativa o MFA,
// registra ultimo_passo para evitar reuso e gera 8 códigos de recuperação (devolvidos uma única vez).
func (b *Banco) ConfirmarCadastroMFA(conta int64, codigo string, cofre *Cofre, instante time.Time) ([]string, error) {
	if cofre == nil {
		return nil, ErrMFASemCofre
	}
	if instante.IsZero() {
		instante = time.Now()
	}
	codigos, err := GerarCodigosRecuperacao(MFACodigosRecuperacaoQtd)
	if err != nil {
		return nil, err
	}
	hashes := make([]string, len(codigos))
	for i, c := range codigos {
		norm, _ := NormalizarCodigoRecuperacao(c)
		hashes[i] = HashCodigoRecuperacao(norm)
	}

	now := instante.UnixMilli()
	expirado := false
	err = b.Transacao(func() error {
		var cifrado string
		var ativo bool
		var criado int64
		qErr := b.queryRow(`SELECT segredo, ativo, criado FROM mfa_totp WHERE conta = ?`, conta).Scan(&cifrado, &ativo, &criado)
		if errors.Is(qErr, sql.ErrNoRows) {
			return ErrMFACadastroPendenteAusente
		}
		if qErr != nil {
			return fmt.Errorf("mfa: ler cadastro pendente: %w", qErr)
		}
		if ativo {
			return ErrMFAJaAtivo
		}
		if mfaPendenteExpirado(criado, now) {
			if _, err := b.exec(`DELETE FROM mfa_totp WHERE conta = ? AND ativo = ?`, conta, b.boolVal(false)); err != nil {
				return fmt.Errorf("mfa: descartar cadastro pendente expirado: %w", err)
			}
			expirado = true
			return nil
		}
		claro, err := cofre.Decifrar(cifrado, mfaAAD(conta))
		if err != nil {
			return fmt.Errorf("mfa: decifrar segredo: %w", err)
		}
		passo, ok := ValidarCodigoTOTP(string(claro), codigo, instante)
		if !ok {
			return ErrMFACodigoInvalido
		}
		res, err := b.exec(`UPDATE mfa_totp SET ativo = ?, ultimo_passo = ?, ativado_em = ? WHERE conta = ? AND ativo = ?`,
			b.boolVal(true), passo, now, conta, b.boolVal(false))
		if err != nil {
			return fmt.Errorf("mfa: ativar: %w", err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrMFAJaAtivo
		}
		if _, err := b.exec(`DELETE FROM mfa_codigos WHERE conta = ?`, conta); err != nil {
			return fmt.Errorf("mfa: limpar códigos antigos: %w", err)
		}
		for _, h := range hashes {
			if _, err := b.exec(`INSERT INTO mfa_codigos (conta, codigo, usado_em, criado) VALUES (?, ?, NULL, ?)`,
				conta, h, now); err != nil {
				return fmt.Errorf("mfa: gravar código de recuperação: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if expirado {
		return nil, ErrMFACadastroPendenteAusente
	}
	return codigos, nil
}

// VerificarTOTP valida um código TOTP numa conta com MFA ativo, aplicando proteção anti-replay
// atômica (UPDATE condicional WHERE ultimo_passo < ?).
func (b *Banco) VerificarTOTP(conta int64, codigo string, cofre *Cofre, instante time.Time) (bool, error) {
	if cofre == nil {
		return false, ErrMFASemCofre
	}
	if instante.IsZero() {
		instante = time.Now()
	}
	var cifrado string
	var ativo bool
	var ultimoPasso int64

	travou := b.travaSQLite()
	qErr := b.queryRow(`SELECT segredo, ativo, ultimo_passo FROM mfa_totp WHERE conta = ?`, conta).Scan(&cifrado, &ativo, &ultimoPasso)
	b.destravaSQLite(travou)
	if errors.Is(qErr, sql.ErrNoRows) || (qErr == nil && !ativo) {
		return false, ErrMFANaoAtivo
	}
	if qErr != nil {
		return false, fmt.Errorf("mfa: consultar totp: %w", qErr)
	}
	claro, err := cofre.Decifrar(cifrado, mfaAAD(conta))
	if err != nil {
		return false, fmt.Errorf("mfa: decifrar segredo: %w", err)
	}
	passo, ok := ValidarCodigoTOTP(string(claro), codigo, instante)
	if !ok {
		return false, ErrMFACodigoInvalido
	}
	if passo <= ultimoPasso {
		return false, ErrMFACodigoReutilizado
	}

	travou = b.travaSQLite()
	res, err := b.exec(`UPDATE mfa_totp SET ultimo_passo = ? WHERE conta = ? AND ativo = ? AND ultimo_passo < ?`,
		passo, conta, b.boolVal(true), passo)
	b.destravaSQLite(travou)
	if err != nil {
		return false, fmt.Errorf("mfa: atualizar ultimo_passo: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	if n == 0 {
		ativo, err := b.TemMFAAtivo(conta)
		if err != nil {
			return false, err
		}
		if !ativo {
			return false, ErrMFANaoAtivo
		}
		return false, ErrMFACodigoReutilizado
	}
	return true, nil
}

// ConsumirCodigoRecuperacao consome atomicamente um código de recuperação ainda não usado.
func (b *Banco) ConsumirCodigoRecuperacao(conta int64, codigo string, agoraMs int64) (bool, error) {
	if agoraMs <= 0 {
		agoraMs = agora()
	}
	norm, ok := NormalizarCodigoRecuperacao(codigo)
	if !ok {
		ativo, err := b.TemMFAAtivo(conta)
		if err != nil {
			return false, err
		}
		if !ativo {
			return false, ErrMFANaoAtivo
		}
		return false, ErrMFACodigoInvalido
	}
	hash := HashCodigoRecuperacao(norm)

	travou := b.travaSQLite()
	res, err := b.exec(`UPDATE mfa_codigos SET usado_em = ?
		WHERE conta = ? AND codigo = ? AND usado_em IS NULL
		AND EXISTS (SELECT 1 FROM mfa_totp WHERE conta = ? AND ativo = ?)`,
		agoraMs, conta, hash, conta, b.boolVal(true))
	b.destravaSQLite(travou)
	if err != nil {
		return false, fmt.Errorf("mfa: consumir código de recuperação: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	if n == 1 {
		return true, nil
	}
	ativo, err := b.TemMFAAtivo(conta)
	if err != nil {
		return false, err
	}
	if !ativo {
		return false, ErrMFANaoAtivo
	}
	return false, ErrMFACodigoInvalido
}

// RegenerarCodigosRecuperacao substitui os códigos de recuperação de uma conta com MFA ativo
// por 8 novos códigos e os devolve em claro uma única vez.
func (b *Banco) RegenerarCodigosRecuperacao(conta, agoraMs int64) ([]string, error) {
	if agoraMs <= 0 {
		agoraMs = agora()
	}
	codigos, err := GerarCodigosRecuperacao(MFACodigosRecuperacaoQtd)
	if err != nil {
		return nil, err
	}
	hashes := make([]string, len(codigos))
	for i, c := range codigos {
		norm, _ := NormalizarCodigoRecuperacao(c)
		hashes[i] = HashCodigoRecuperacao(norm)
	}

	err = b.Transacao(func() error {
		var ativo bool
		qErr := b.queryRow(`SELECT ativo FROM mfa_totp WHERE conta = ?`, conta).Scan(&ativo)
		if errors.Is(qErr, sql.ErrNoRows) || (qErr == nil && !ativo) {
			return ErrMFANaoAtivo
		}
		if qErr != nil {
			return fmt.Errorf("mfa: consultar para regenerar: %w", qErr)
		}
		if _, err := b.exec(`DELETE FROM mfa_codigos WHERE conta = ?`, conta); err != nil {
			return fmt.Errorf("mfa: limpar códigos antigos: %w", err)
		}
		for _, h := range hashes {
			if _, err := b.exec(`INSERT INTO mfa_codigos (conta, codigo, usado_em, criado) VALUES (?, ?, NULL, ?)`,
				conta, h, agoraMs); err != nil {
				return fmt.Errorf("mfa: gravar novo código: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return codigos, nil
}

// DesativarMFA remove o segredo TOTP, códigos de recuperação, dispositivos confiáveis
// e limpa a marcação mfa_em das sessões da conta (sem derrubar sessões nem chaves de agentes).
func (b *Banco) DesativarMFA(conta int64) error {
	b.evictSessoesDaConta(conta)
	err := b.Transacao(func() error {
		for _, q := range []string{
			`DELETE FROM mfa_totp WHERE conta = ?`,
			`DELETE FROM mfa_codigos WHERE conta = ?`,
			`DELETE FROM mfa_dispositivos WHERE conta = ?`,
			`UPDATE sessoes SET mfa_em = NULL WHERE conta = ?`,
		} {
			if _, err := b.exec(q, conta); err != nil {
				return fmt.Errorf("mfa: desativar: %w", err)
			}
		}
		return nil
	})
	b.evictSessoesDaConta(conta)
	return err
}

// TemMFAAtivo indica se a conta possui MFA TOTP confirmado e ativo.
// Apenas sql.ErrNoRows indica ausência de MFA; qualquer outra falha de consulta retorna erro.
func (b *Banco) TemMFAAtivo(conta int64) (bool, error) {
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	var ativo bool
	err := b.queryRow(`SELECT ativo FROM mfa_totp WHERE conta = ?`, conta).Scan(&ativo)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("mfa: consultar ativo: %w", err)
	}
	return ativo, nil
}

// ContasComMFAAtivo conta quantas contas têm MFA ativo no banco.
func (b *Banco) ContasComMFAAtivo() (int, error) {
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	var n int
	if err := b.queryRow(`SELECT COUNT(*) FROM mfa_totp WHERE ativo = ?`, b.boolVal(true)).Scan(&n); err != nil {
		return 0, fmt.Errorf("mfa: contar contas ativas: %w", err)
	}
	return n, nil
}

// StatusMFA devolve o estado consolidado de MFA da conta (ativo, pendente, códigos restantes e navegadores confiáveis).
func (b *Banco) StatusMFA(conta, agoraMs int64) (StatusMFA, error) {
	if agoraMs <= 0 {
		agoraMs = agora()
	}
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)

	var st StatusMFA
	var ativo bool
	var criado int64
	var ativadoEm sql.NullInt64
	err := b.queryRow(`SELECT ativo, criado, ativado_em FROM mfa_totp WHERE conta = ?`, conta).Scan(&ativo, &criado, &ativadoEm)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return st, fmt.Errorf("mfa: status: %w", err)
	}
	if err == nil {
		st.Ativo = ativo
		st.Pendente = !ativo && !mfaPendenteExpirado(criado, agoraMs)
		if ativadoEm.Valid {
			st.AtivadoEm = ativadoEm.Int64
		}
	}
	if err := b.queryRow(`SELECT COUNT(*) FROM mfa_codigos WHERE conta = ? AND usado_em IS NULL`, conta).Scan(&st.CodigosRestantes); err != nil {
		return st, fmt.Errorf("mfa: contar códigos: %w", err)
	}
	if err := b.queryRow(`SELECT COUNT(*) FROM mfa_dispositivos WHERE conta = ? AND expira > ?`, conta, agoraMs).Scan(&st.DispositivosAtivos); err != nil {
		return st, fmt.Errorf("mfa: contar dispositivos: %w", err)
	}
	if err := b.queryRow(`SELECT COUNT(*) FROM sessoes WHERE conta = ? AND expira > ?`, conta, agoraMs).Scan(&st.SessoesAtivas); err != nil {
		return st, fmt.Errorf("mfa: contar sessões: %w", err)
	}
	return st, nil
}

// LimparMFAPendentesExpirados remove cadastros MFA não concluídos cujo prazo (MFATTLPendenteMs) já venceu.
func (b *Banco) LimparMFAPendentesExpirados(agoraMs int64) (int, error) {
	if agoraMs <= 0 {
		agoraMs = agora()
	}
	limite := agoraMs - MFATTLPendenteMs
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	res, err := b.exec(`DELETE FROM mfa_totp WHERE ativo = ? AND criado <= ?`, b.boolVal(false), limite)
	if err != nil {
		return 0, fmt.Errorf("mfa: limpar cadastros pendentes expirados: %w", err)
	}
	n, err := res.RowsAffected()
	return int(n), err
}

// RotacionarCofreMFA recifra todos os segredos de mfa_totp que ainda estejam sob uma chave antiga
// para a chave ativa do cofre, preservando o AAD de cada conta.
// Cadastros pendentes (ativo = false) expirados ou irrecuperáveis são descartados sem impedir a partida.
// Qualquer segredo de conta com MFA ativo (ativo = true) que não abra com o conjunto de chaves atual
// interrompe a partida com erro.
func (b *Banco) RotacionarCofreMFA(cofre *Cofre) (int, error) {
	return b.rotacionarCofreMFA(cofre, agora())
}

func (b *Banco) rotacionarCofreMFA(cofre *Cofre, agoraMs int64) (int, error) {
	if cofre == nil {
		return 0, ErrMFASemCofre
	}
	if agoraMs <= 0 {
		agoraMs = agora()
	}
	type linhaMFA struct {
		conta   int64
		segredo string
		ativo   bool
		criado  int64
	}
	var todas []linhaMFA
	travou := b.travaSQLite()
	linhas, err := b.query(`SELECT conta, segredo, ativo, criado FROM mfa_totp ORDER BY conta`)
	if err != nil {
		b.destravaSQLite(travou)
		return 0, fmt.Errorf("mfa: listar para rotação: %w", err)
	}
	for linhas.Next() {
		var l linhaMFA
		if err := linhas.Scan(&l.conta, &l.segredo, &l.ativo, &l.criado); err != nil {
			_ = linhas.Close()
			b.destravaSQLite(travou)
			return 0, err
		}
		todas = append(todas, l)
	}
	if err := linhas.Close(); err != nil {
		b.destravaSQLite(travou)
		return 0, err
	}
	if err := linhas.Err(); err != nil {
		b.destravaSQLite(travou)
		return 0, err
	}
	b.destravaSQLite(travou)

	type itemRecifrar struct {
		conta   int64
		segredo string
		novo    string
	}
	var recifrar []itemRecifrar
	var descartar []linhaMFA

	// Fase 1: valida todas as contas com MFA ativo antes de descartar ou recifrar qualquer linha.
	// Se qualquer segredo ativo falhar na decifração, interrompe a inicialização sem alterar o banco.
	for _, l := range todas {
		if !l.ativo {
			continue
		}
		aad := mfaAAD(l.conta)
		claro, err := cofre.Decifrar(l.segredo, aad)
		if err != nil {
			return 0, fmt.Errorf("mfa: conta %d com MFA ativo não abre com MFA_ENCRYPTION_KEYS: %w", l.conta, err)
		}
		if !cofre.PrecisaRotacao(l.segredo) {
			continue
		}
		novo, err := cofre.Cifrar(claro, aad)
		if err != nil {
			return 0, fmt.Errorf("mfa: recifrar conta %d: %w", l.conta, err)
		}
		if prova, err := cofre.Decifrar(novo, aad); err != nil || string(prova) != string(claro) {
			return 0, fmt.Errorf("mfa: verificação pós-rotação falhou na conta %d", l.conta)
		}
		recifrar = append(recifrar, itemRecifrar{conta: l.conta, segredo: l.segredo, novo: novo})
	}

	// Fase 2: trata cadastros pendentes (ativo = false).
	// Pendências antigas (> MFATTLPendenteMs) ou irrecuperáveis com o cofre atual são descartadas;
	// pendências recentes e decifráveis em chave antiga são recifradas para a chave ativa.
	for _, l := range todas {
		if l.ativo {
			continue
		}
		if mfaPendenteExpirado(l.criado, agoraMs) {
			descartar = append(descartar, l)
			continue
		}
		aad := mfaAAD(l.conta)
		claro, err := cofre.Decifrar(l.segredo, aad)
		if err != nil {
			descartar = append(descartar, l)
			continue
		}
		if !cofre.PrecisaRotacao(l.segredo) {
			continue
		}
		novo, err := cofre.Cifrar(claro, aad)
		if err != nil {
			descartar = append(descartar, l)
			continue
		}
		if prova, err := cofre.Decifrar(novo, aad); err != nil || string(prova) != string(claro) {
			descartar = append(descartar, l)
			continue
		}
		recifrar = append(recifrar, itemRecifrar{conta: l.conta, segredo: l.segredo, novo: novo})
	}

	for _, l := range descartar {
		travou := b.travaSQLite()
		_, err := b.exec(`DELETE FROM mfa_totp WHERE conta = ? AND ativo = ? AND segredo = ?`,
			l.conta, b.boolVal(false), l.segredo)
		b.destravaSQLite(travou)
		if err != nil {
			return 0, fmt.Errorf("mfa: descartar cadastro pendente conta %d: %w", l.conta, err)
		}
	}

	recifrados := 0
	for _, item := range recifrar {
		travou := b.travaSQLite()
		res, err := b.exec(`UPDATE mfa_totp SET segredo = ? WHERE conta = ? AND segredo = ?`,
			item.novo, item.conta, item.segredo)
		b.destravaSQLite(travou)
		if err != nil {
			return recifrados, fmt.Errorf("mfa: gravar rotação conta %d: %w", item.conta, err)
		}
		if n, _ := res.RowsAffected(); n > 0 {
			recifrados++
		}
	}
	return recifrados, nil
}

// ===== Dispositivos confiáveis (30 dias, só hash SHA-256 no banco) ==========

// CriarDispositivoConfiavel emite um token de navegador confiável válido por 30 dias
// (salvo apenas como SHA-256) e limpa dispositivos vencidos da conta.
func (b *Banco) CriarDispositivoConfiavel(conta, agoraMs int64) (string, int64, error) {
	return b.CriarDispositivoConfiavelComRotulo(conta, "", agoraMs)
}

// ValidarDispositivoConfiavel confirma que o token pertence à conta e está dentro da validade,
// atualizando usado_em quando aceito.
func (b *Banco) ValidarDispositivoConfiavel(conta int64, token string, agoraMs int64) (bool, error) {
	if token == "" {
		return false, nil
	}
	if agoraMs <= 0 {
		agoraMs = agora()
	}
	hash := resumo(token)
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	res, err := b.exec(`UPDATE mfa_dispositivos SET usado_em = ? WHERE token = ? AND conta = ? AND expira > ?`,
		agoraMs, hash, conta, agoraMs)
	if err != nil {
		return false, fmt.Errorf("mfa: validar dispositivo confiável: %w", err)
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// RevogarDispositivosConfiaveis remove todos os navegadores confiáveis da conta.
func (b *Banco) RevogarDispositivosConfiaveis(conta int64) error {
	_, err := b.RevogarTodosDispositivosConfiaveis(conta)
	return err
}

// LimparDispositivosMFAExpirados apaga registros de navegadores confiáveis já vencidos.
func (b *Banco) LimparDispositivosMFAExpirados(agoraMs int64) error {
	if agoraMs <= 0 {
		agoraMs = agora()
	}
	travou := b.travaSQLite()
	defer b.destravaSQLite(travou)
	_, err := b.exec(`DELETE FROM mfa_dispositivos WHERE expira <= ?`, agoraMs)
	return err
}

// ===== Controlador de desafios e limite de tentativas MFA ===================

// DesafioMFA guarda o estado efêmero de uma etapa pendente de verificação de segundo fator.
type DesafioMFA struct {
	Conta       int64
	Finalidade  string // ex.: "login", "oauth", "stepup"
	Cookie      bool
	Temporaria  bool
	Voltou      bool
	PedidoOAuth string
	CriadoEm    int64
	ExpiraEm    int64
	Tentativas  int

	emCurso   int
	concluido bool
}

const (
	MFAMaxDesafiosPorConta = 3
	MFAMaxDesafiosGlobal   = 5000
	MFAMaxEmCursoConta     = 2
)

type falhasContaMFA struct {
	n       int
	em      int64
	emCurso int
}

// ControladorMFA gerencia desafios temporários (5 min, máx. 5 tentativas por desafio)
// e limite de falhas por conta (máx. 10 falhas a cada 10 min), com segurança para concorrência.
type ControladorMFA struct {
	mu       sync.Mutex
	desafios map[string]*DesafioMFA // sha256(token) -> desafio
	falhas   map[int64]*falhasContaMFA
	agora    func() int64
}

// NewControladorMFA cria um ControladorMFA com relógio opcional (padrão time.Now().UnixMilli).
func NewControladorMFA(agoraFn func() int64) *ControladorMFA {
	if agoraFn == nil {
		agoraFn = agora
	}
	return &ControladorMFA{
		desafios: map[string]*DesafioMFA{},
		falhas:   map[int64]*falhasContaMFA{},
		agora:    agoraFn,
	}
}

func (c *ControladorMFA) limparTravado(now int64) {
	for h, d := range c.desafios {
		if d.emCurso == 0 && (d.concluido || d.ExpiraEm <= now || d.Tentativas >= MFAMaxTentativasDesafio) {
			delete(c.desafios, h)
		}
	}
	for conta, f := range c.falhas {
		if now-f.em >= MFAJanelaFalhasMs {
			if f.emCurso == 0 {
				delete(c.falhas, conta)
			} else {
				f.n = 0
				f.em = now
			}
		}
	}
}

// Limpar remove desafios expirados e janelas de falhas vencidas.
func (c *ControladorMFA) Limpar() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.limparTravado(c.agora())
}

// RevogarDesafiosDaConta invalida todos os desafios MFA pendentes de uma conta.
func (c *ControladorMFA) RevogarDesafiosDaConta(conta int64) {
	if c == nil || conta == 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for h, d := range c.desafios {
		if d.Conta == conta {
			d.concluido = true
			if d.emCurso == 0 {
				delete(c.desafios, h)
			}
		}
	}
}

// ContaBloqueada indica se a conta atingiu o limite de 10 falhas de MFA nos últimos 10 minutos.
func (c *ControladorMFA) ContaBloqueada(conta int64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.contaBloqueadaTravado(conta, c.agora())
}

func (c *ControladorMFA) contaBloqueadaTravado(conta, now int64) bool {
	f := c.falhas[conta]
	if f == nil {
		return false
	}
	if now-f.em >= MFAJanelaFalhasMs {
		if f.emCurso == 0 {
			delete(c.falhas, conta)
			return false
		}
		f.n = 0
		f.em = now
	}
	return f.n+f.emCurso >= MFAMaxFalhasConta
}

func (c *ControladorMFA) obterFalhasTravado(conta, now int64) *falhasContaMFA {
	f := c.falhas[conta]
	if f == nil {
		f = &falhasContaMFA{n: 0, em: now}
		c.falhas[conta] = f
		return f
	}
	if now-f.em >= MFAJanelaFalhasMs {
		f.n = 0
		f.em = now
	}
	return f
}

// RegistrarFalhaConta soma uma falha para a conta e informa se ela passou a ficar bloqueada.
func (c *ControladorMFA) RegistrarFalhaConta(conta int64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.registrarFalhaContaTravado(conta, c.agora())
}

func (c *ControladorMFA) registrarFalhaContaTravado(conta, now int64) bool {
	f := c.obterFalhasTravado(conta, now)
	f.n++
	return f.n >= MFAMaxFalhasConta
}

// LimparFalhasConta zera o contador de falhas de MFA da conta após verificação bem-sucedida.
func (c *ControladorMFA) LimparFalhasConta(conta int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if f := c.falhas[conta]; f != nil {
		f.n = 0
		if f.emCurso == 0 {
			delete(c.falhas, conta)
		}
	}
}

// ExecutarValidacaoConta reserva atomicamente uma vaga de validação MFA para a conta
// (fechando TOCTOU de MFAMaxFalhasConta e limitando concorrência em voo), executa validar
// fora do lock e atualiza o contador de falhas conforme o resultado.
func (c *ControladorMFA) ExecutarValidacaoConta(conta int64, validar func() error) error {
	if conta == 0 || validar == nil {
		return ErrMFACodigoInvalido
	}
	c.mu.Lock()
	now := c.agora()
	c.limparTravado(now)
	f := c.obterFalhasTravado(conta, now)
	if f.n+f.emCurso >= MFAMaxFalhasConta || f.emCurso >= MFAMaxEmCursoConta {
		if f.n == 0 && f.emCurso == 0 {
			delete(c.falhas, conta)
		}
		c.mu.Unlock()
		return ErrMFAMuitasTentativas
	}
	f.emCurso++
	c.mu.Unlock()

	// Se validar entrar em pânico, a vaga volta mesmo assim.
	devolvida := false
	defer func() {
		if devolvida {
			return
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		f.emCurso--
		if f.n == 0 && f.emCurso == 0 {
			delete(c.falhas, conta)
		}
	}()
	err := validar()
	devolvida = true

	c.mu.Lock()
	defer c.mu.Unlock()
	nowFim := c.agora()
	f.emCurso--
	if err == nil {
		f.n = 0
		if f.emCurso == 0 {
			delete(c.falhas, conta)
		}
		return nil
	}
	if errors.Is(err, ErrMFACodigoInvalido) || errors.Is(err, ErrMFACodigoReutilizado) {
		if c.registrarFalhaContaTravado(conta, nowFim) {
			return ErrMFAMuitasTentativas
		}
		return err
	}
	if f.n == 0 && f.emCurso == 0 {
		delete(c.falhas, conta)
	}
	return err
}

// CriarDesafio emite um token opaco (32 bytes base64url) válido por 5 minutos para o desafio informado.
// Respeita o teto de desafios por conta (despejando o mais antigo inativo) e o teto global.
func (c *ControladorMFA) CriarDesafio(d DesafioMFA) (string, error) {
	token, err := tokenAleatorio(32)
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.agora()
	c.limparTravado(now)
	if c.contaBloqueadaTravado(d.Conta, now) {
		return "", ErrMFAMuitasTentativas
	}
	// Teto por conta: mantém no máximo MFAMaxDesafiosPorConta ativos, despejando o mais antigo sem emCurso.
	qtdConta := 0
	var maisAntigoConta string
	var criadoAntigoConta int64
	for h, ex := range c.desafios {
		if ex.Conta != d.Conta {
			continue
		}
		qtdConta++
		if ex.emCurso == 0 && (maisAntigoConta == "" || ex.CriadoEm < criadoAntigoConta) {
			maisAntigoConta = h
			criadoAntigoConta = ex.CriadoEm
		}
	}
	if qtdConta >= MFAMaxDesafiosPorConta {
		if maisAntigoConta == "" {
			return "", ErrMFAMuitasTentativas
		}
		delete(c.desafios, maisAntigoConta)
	}
	// Teto global: evita crescimento ilimitado de memória.
	if len(c.desafios) >= MFAMaxDesafiosGlobal {
		var maisAntigo string
		var criadoAntigo int64
		for h, ex := range c.desafios {
			if ex.emCurso == 0 && (maisAntigo == "" || ex.CriadoEm < criadoAntigo) {
				maisAntigo = h
				criadoAntigo = ex.CriadoEm
			}
		}
		if maisAntigo == "" {
			return "", ErrMFAMuitasTentativas
		}
		delete(c.desafios, maisAntigo)
	}
	copia := d
	copia.CriadoEm = now
	copia.ExpiraEm = now + MFATTLDesafioMs
	copia.Tentativas = 0
	copia.emCurso = 0
	copia.concluido = false
	c.desafios[resumo(token)] = &copia
	return token, nil
}

// ConsultarDesafio lê os metadados de um desafio ativo sem consumir tentativa.
func (c *ControladorMFA) ConsultarDesafio(token string) (DesafioMFA, error) {
	if token == "" {
		return DesafioMFA{}, ErrMFADesafioInvalido
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.agora()
	h := resumo(token)
	d := c.desafios[h]
	if d == nil || d.concluido || d.ExpiraEm <= now {
		if d != nil && d.emCurso == 0 {
			delete(c.desafios, h)
		}
		return DesafioMFA{}, ErrMFADesafioInvalido
	}
	if c.contaBloqueadaTravado(d.Conta, now) || d.Tentativas >= MFAMaxTentativasDesafio {
		return DesafioMFA{}, ErrMFAMuitasTentativas
	}
	return *d, nil
}

// ExecutarDesafio reserva atomicamente uma tentativa do desafio (máx. 5 por desafio, 10 falhas/10 min por conta),
// executa validar fora do lock do controlador e conclui (ou contabiliza falha / queima) o desafio conforme o resultado.
func (c *ControladorMFA) ExecutarDesafio(token string, validar func(DesafioMFA) error) (DesafioMFA, error) {
	if token == "" || validar == nil {
		return DesafioMFA{}, ErrMFADesafioInvalido
	}
	h := resumo(token)

	c.mu.Lock()
	now := c.agora()
	c.limparTravado(now)
	d := c.desafios[h]
	if d == nil || d.concluido || d.ExpiraEm <= now {
		if d != nil && d.emCurso == 0 {
			delete(c.desafios, h)
		}
		c.mu.Unlock()
		return DesafioMFA{}, ErrMFADesafioInvalido
	}
	f := c.obterFalhasTravado(d.Conta, now)
	if f.n+f.emCurso >= MFAMaxFalhasConta || f.emCurso >= MFAMaxEmCursoConta {
		if f.n == 0 && f.emCurso == 0 {
			delete(c.falhas, d.Conta)
		}
		c.mu.Unlock()
		return DesafioMFA{}, ErrMFAMuitasTentativas
	}
	if d.Tentativas >= MFAMaxTentativasDesafio {
		if d.emCurso == 0 {
			delete(c.desafios, h)
		}
		if f.n == 0 && f.emCurso == 0 {
			delete(c.falhas, d.Conta)
		}
		c.mu.Unlock()
		return DesafioMFA{}, ErrMFAMuitasTentativas
	}
	d.Tentativas++
	d.emCurso++
	f.emCurso++
	esgotou := d.Tentativas >= MFAMaxTentativasDesafio
	copia := *d
	c.mu.Unlock()

	// Se validar entrar em pânico, as vagas voltam mesmo assim.
	devolvida := false
	defer func() {
		if devolvida {
			return
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		d.emCurso--
		f.emCurso--
		if d.emCurso == 0 && (d.concluido || d.Tentativas >= MFAMaxTentativasDesafio) {
			delete(c.desafios, h)
		}
		if f.n == 0 && f.emCurso == 0 {
			delete(c.falhas, copia.Conta)
		}
	}()
	err := validar(copia)
	devolvida = true

	c.mu.Lock()
	defer c.mu.Unlock()
	nowFim := c.agora()
	d.emCurso--
	f.emCurso--
	if err == nil {
		if d.concluido {
			if d.emCurso == 0 {
				delete(c.desafios, h)
			}
			if f.n == 0 && f.emCurso == 0 {
				delete(c.falhas, copia.Conta)
			}
			return DesafioMFA{}, ErrMFADesafioInvalido
		}
		d.concluido = true
		f.n = 0
		if f.emCurso == 0 {
			delete(c.falhas, copia.Conta)
		}
		if d.emCurso == 0 {
			delete(c.desafios, h)
		}
		return copia, nil
	}
	if d.concluido {
		if d.emCurso == 0 {
			delete(c.desafios, h)
		}
		if f.n == 0 && f.emCurso == 0 {
			delete(c.falhas, copia.Conta)
		}
		return DesafioMFA{}, ErrMFADesafioInvalido
	}
	bloqueouConta := c.registrarFalhaContaTravado(copia.Conta, nowFim)
	if esgotou || d.Tentativas >= MFAMaxTentativasDesafio {
		if d.emCurso == 0 {
			delete(c.desafios, h)
		}
		return DesafioMFA{}, ErrMFAMuitasTentativas
	}
	if bloqueouConta {
		return DesafioMFA{}, ErrMFAMuitasTentativas
	}
	return DesafioMFA{}, err
}
