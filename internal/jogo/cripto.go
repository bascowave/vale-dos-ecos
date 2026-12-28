// Toda a criptografia do servidor passa por aqui, só com biblioteca padrão e golang.org/x/crypto.
// As escolhas estão em docs/ADR-001-LOGIN-E-CRIPTOGRAFIA.md.
package jogo

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/scrypt"
	"golang.org/x/text/unicode/norm"
)

// ===== tokens: aleatórios, e no banco só o resumo =========================

// NovoToken gera um token aleatório em base64url sem padding, com prefixo opcional.
func NovoToken(prefixo string, nBytes int) string {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		panic("cripto: aleatório: " + err.Error())
	}
	return prefixo + base64.RawURLEncoding.EncodeToString(b)
}

// Resumo é o SHA-256 em hex de s.
func Resumo(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// DesafioPKCE calcula o desafio S256 (RFC 7636) em base64url sem padding.
func DesafioPKCE(prova string) string {
	h := sha256.Sum256([]byte(prova))
	return base64.RawURLEncoding.EncodeToString(h[:])
}

// Iguais compara duas fatias de bytes em tempo constante.
func Iguais(a, b []byte) bool {
	return len(a) == len(b) && subtle.ConstantTimeCompare(a, b) == 1
}

// ===== senhas =============================================================

// Parâmetros do Argon2id (acima do mínimo da OWASP; uma via para não disputar CPU com o tick).
const (
	ArgonMemory      uint32 = 47_104
	ArgonPasses      uint32 = 2
	ArgonParallelism uint8  = 1
	ArgonTagLen      uint32 = 32
)

const (
	argonAoMesmoTempoPadrao = 1
	argonAoMesmoTempoMax    = 4
	argonMaxEsperando       = 40
)

// ArgonConcorrencia devolve o limite de hashes Argon2id simultâneos (ARGON_CONCORRENCIA, 1..4, padrão 1).
func ArgonConcorrencia() int {
	v := strings.TrimSpace(os.Getenv("ARGON_CONCORRENCIA"))
	if v == "" {
		return argonAoMesmoTempoPadrao
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return argonAoMesmoTempoPadrao
	}
	if n < 1 {
		return 1
	}
	if n > argonAoMesmoTempoMax {
		return argonAoMesmoTempoMax
	}
	return n
}

// ErrOcupado indica que a fila de tentativas de senha está cheia.
var ErrOcupado = errors.New("muita gente entrando agora")

var (
	argonMu        sync.Mutex
	argonRodando   int
	argonEsperando []chan struct{}
)

// NaVez limita o número de hashes simultâneos de senha (padrão 1 rodando, máx. 4 via ARGON_CONCORRENCIA, 40 esperando).
func NaVez[R any](f func() (R, error)) (R, error) {
	argonMu.Lock()
	limite := ArgonConcorrencia()
	if argonRodando < limite {
		argonRodando++
		argonMu.Unlock()
	} else {
		if len(argonEsperando) >= argonMaxEsperando {
			argonMu.Unlock()
			var zero R
			return zero, ErrOcupado
		}
		ch := make(chan struct{})
		argonEsperando = append(argonEsperando, ch)
		argonMu.Unlock()
		<-ch
	}
	defer func() {
		argonMu.Lock()
		limite := ArgonConcorrencia()
		if len(argonEsperando) > 0 && argonRodando <= limite {
			prox := argonEsperando[0]
			argonEsperando = argonEsperando[1:]
			close(prox) // transfere a vaga diretamente para o próximo da fila
		} else {
			argonRodando--
		}
		argonMu.Unlock()
	}()
	return f()
}

var reArgonPHC = regexp.MustCompile(`^\$argon2id\$v=19\$m=(\d{1,6}),t=(\d{1,2}),p=(\d)\$([A-Za-z0-9+/]{22})\$([A-Za-z0-9+/]{43})$`)

type argonParams struct {
	memory      uint32
	passes      uint32
	parallelism uint8
	sal         []byte
	hash        []byte
}

func lerArgon(texto string) (*argonParams, bool) {
	m := reArgonPHC.FindStringSubmatch(texto)
	if m == nil {
		return nil, false
	}
	mem, err1 := strconv.ParseUint(m[1], 10, 32)
	passes, err2 := strconv.ParseUint(m[2], 10, 32)
	par, err3 := strconv.ParseUint(m[3], 10, 8)
	if err1 != nil || err2 != nil || err3 != nil {
		return nil, false
	}
	if par == 0 || mem < 8*par || mem > 262_144 || passes == 0 || passes > 10 {
		return nil, false
	}
	sal, err := base64.RawStdEncoding.Strict().DecodeString(m[4])
	if err != nil || len(sal) != 16 {
		return nil, false
	}
	hash, err := base64.RawStdEncoding.Strict().DecodeString(m[5])
	if err != nil || len(hash) != int(ArgonTagLen) {
		return nil, false
	}
	return &argonParams{memory: uint32(mem), passes: uint32(passes), parallelism: uint8(par), sal: sal, hash: hash}, true
}

func derivarArgon(senha string, sal []byte, mem, passes uint32, par uint8) []byte {
	msg := norm.NFC.Bytes([]byte(senha))
	return argon2.IDKey(msg, sal, passes, mem, par, ArgonTagLen)
}

func escreverArgon(sal, hash []byte) string {
	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		ArgonMemory, ArgonPasses, ArgonParallelism,
		base64.RawStdEncoding.EncodeToString(sal),
		base64.RawStdEncoding.EncodeToString(hash))
}

// GuardarSenha gera o hash Argon2id no formato PHC com sal aleatório de 16 bytes.
func GuardarSenha(senha string) string {
	sal := make([]byte, 16)
	if _, err := rand.Read(sal); err != nil {
		panic("cripto: aleatório: " + err.Error())
	}
	h := derivarArgon(senha, sal, ArgonMemory, ArgonPasses, ArgonParallelism)
	return escreverArgon(sal, h)
}

// ConferirArgon verifica senha contra hash PHC. Sem hash válido, faz o cálculo mesmo assim para evitar canal lateral de tempo.
func ConferirArgon(senha, guardado string) bool {
	g, ok := lerArgon(guardado)
	if !ok {
		_ = derivarArgon(senha, make([]byte, 16), ArgonMemory, ArgonPasses, ArgonParallelism)
		return false
	}
	h := derivarArgon(senha, g.sal, g.memory, g.passes, g.parallelism)
	return subtle.ConstantTimeCompare(h, g.hash) == 1
}

// ArgonVelho indica se o hash foi gerado com parâmetros diferentes dos atuais.
func ArgonVelho(guardado string) bool {
	prefixo := fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$", ArgonMemory, ArgonPasses, ArgonParallelism)
	return !strings.HasPrefix(guardado, prefixo)
}

// ScryptAntigo calcula o hash legado compatível com node:crypto.scryptSync(senha, sal, 32).
func ScryptAntigo(senha, sal string) (string, error) {
	h, err := scrypt.Key([]byte(senha), []byte(sal), scryptN, scryptR, scryptP, scryptChave)
	if err != nil {
		return "", fmt.Errorf("banco: scrypt: %w", err)
	}
	return hex.EncodeToString(h), nil
}

// NovoSal gera 16 bytes aleatórios em hex (formato legado).
func NovoSal() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic("cripto: aleatório: " + err.Error())
	}
	return hex.EncodeToString(b)
}

// ===== envelope AES-256-GCM (cópias do banco) ==============================

// ErrCripto indica token, chave ou configuração inválidos. Nunca carrega o valor recebido.
type ErrCripto struct{ Msg string }

func (e ErrCripto) Error() string { return e.Msg }

const (
	envVersao  = "v1"
	envInfoKEK = "vale-dos-ecos/kek/"
	envChave   = 32
	envNonce   = 12
	envTag     = 16
)

var reKid = regexp.MustCompile(`^[A-Za-z0-9_-]{1,32}$`)

func deB64url(s string) ([]byte, error) {
	if s == "" {
		return nil, ErrCripto{Msg: "Envelope malformado."}
	}
	b, err := base64.RawURLEncoding.Strict().DecodeString(s)
	if err != nil || base64.RawURLEncoding.EncodeToString(b) != s {
		return nil, ErrCripto{Msg: "Envelope malformado."}
	}
	return b, nil
}

func juntarAAD(prefixo string, aad []byte) []byte {
	out := make([]byte, len(prefixo)+len(aad))
	copy(out, prefixo)
	copy(out[len(prefixo):], aad)
	return out
}

func fecharGCM(chave, dados, aad []byte) ([]byte, error) {
	bloco, err := aes.NewCipher(chave)
	if err != nil {
		return nil, ErrCripto{Msg: "Chave inválida."}
	}
	gcm, err := cipher.NewGCM(bloco)
	if err != nil {
		return nil, ErrCripto{Msg: "Chave inválida."}
	}
	nonce := make([]byte, envNonce)
	if _, err := rand.Read(nonce); err != nil {
		return nil, ErrCripto{Msg: "Falha ao gerar nonce."}
	}
	return gcm.Seal(nonce, nonce, dados, aad), nil
}

func abrirGCM(chave, blob, aad []byte) ([]byte, error) {
	if len(blob) < envNonce+envTag {
		return nil, ErrCripto{Msg: "Envelope malformado."}
	}
	bloco, err := aes.NewCipher(chave)
	if err != nil {
		return nil, ErrCripto{Msg: "Envelope inválido ou adulterado."}
	}
	gcm, err := cipher.NewGCM(bloco)
	if err != nil {
		return nil, ErrCripto{Msg: "Envelope inválido ou adulterado."}
	}
	claro, err := gcm.Open(nil, blob[:envNonce], blob[envNonce:], aad)
	if err != nil {
		return nil, ErrCripto{Msg: "Envelope inválido ou adulterado."}
	}
	if claro == nil {
		return []byte{}, nil
	}
	return claro, nil
}

// GerarChaveB64 sorteia uma chave de 32 bytes em base64url sem padding.
func GerarChaveB64() string {
	b := make([]byte, envChave)
	if _, err := rand.Read(b); err != nil {
		panic("cripto: aleatório: " + err.Error())
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// Cofre cifra e decifra envelopes versionados v1.<kid>.<nonce+DEK cifrada>.<nonce+dados>.
type Cofre struct {
	chaves map[string][]byte
	ativa  string
}

// NovoCofre valida o mapa de chaves e cria o Cofre.
func NovoCofre(chaves map[string][]byte, ativa string) (*Cofre, error) {
	if ativa == "" {
		return nil, ErrCripto{Msg: "Chave ativa ausente."}
	}
	if _, ok := chaves[ativa]; !ok {
		return nil, ErrCripto{Msg: "Chave ativa ausente."}
	}
	copia := make(map[string][]byte, len(chaves))
	for k, v := range chaves {
		if !reKid.MatchString(k) || len(v) != envChave {
			return nil, ErrCripto{Msg: "Cada chave precisa de um nome simples e 32 bytes."}
		}
		buf := make([]byte, len(v))
		copy(buf, v)
		copia[k] = buf
	}
	return &Cofre{chaves: copia, ativa: ativa}, nil
}

func (c *Cofre) kek(kid string) ([]byte, error) {
	k, err := hkdf.Key(sha256.New, c.chaves[kid], nil, envInfoKEK+kid, envChave)
	if err != nil {
		return nil, ErrCripto{Msg: "Falha ao derivar chave."}
	}
	return k, nil
}

// Cifrar envolve dados com uma DEK aleatória cifrada pela KEK ativa, preso ao aad.
func (c *Cofre) Cifrar(dados, aad []byte) (string, error) {
	dek := make([]byte, envChave)
	if _, err := rand.Read(dek); err != nil {
		return "", ErrCripto{Msg: "Falha ao gerar chave de dados."}
	}
	kek, err := c.kek(c.ativa)
	if err != nil {
		return "", err
	}
	dekCif, err := fecharGCM(kek, dek, juntarAAD("dek:", aad))
	if err != nil {
		return "", err
	}
	dadosCif, err := fecharGCM(dek, dados, juntarAAD("dados:", aad))
	if err != nil {
		return "", err
	}
	return strings.Join([]string{
		envVersao,
		c.ativa,
		base64.RawURLEncoding.EncodeToString(dekCif),
		base64.RawURLEncoding.EncodeToString(dadosCif),
	}, "."), nil
}

// Decifrar valida o formato, a versão, o kid e o aad antes de devolver o conteúdo em claro.
func (c *Cofre) Decifrar(token string, aad []byte) ([]byte, error) {
	p := strings.Split(token, ".")
	if len(p) != 4 {
		return nil, ErrCripto{Msg: "Envelope malformado."}
	}
	if p[0] != envVersao {
		return nil, ErrCripto{Msg: "Envelope desconhecido."}
	}
	if _, ok := c.chaves[p[1]]; !ok {
		return nil, ErrCripto{Msg: "Envelope desconhecido."}
	}
	dekBlob, err := deB64url(p[2])
	if err != nil {
		return nil, err
	}
	dadosBlob, err := deB64url(p[3])
	if err != nil {
		return nil, err
	}
	if len(dekBlob) != envNonce+envChave+envTag || len(dadosBlob) < envNonce+envTag {
		return nil, ErrCripto{Msg: "Envelope malformado."}
	}
	kek, err := c.kek(p[1])
	if err != nil {
		return nil, err
	}
	dek, err := abrirGCM(kek, dekBlob, juntarAAD("dek:", aad))
	if err != nil {
		return nil, ErrCripto{Msg: "Envelope inválido ou adulterado."}
	}
	claro, err := abrirGCM(dek, dadosBlob, juntarAAD("dados:", aad))
	if err != nil {
		return nil, ErrCripto{Msg: "Envelope inválido ou adulterado."}
	}
	return claro, nil
}

// CofreDoAmbiente lê NOME_KEYS="v1:<base64url>,v2:<base64url>" e NOME_ACTIVE="v2".
func CofreDoAmbiente(nome string, getenv func(string) string) (*Cofre, error) {
	chaves := map[string][]byte{}
	bruto := getenv(nome + "_KEYS")
	for _, item := range strings.Split(bruto, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		partes := strings.Split(item, ":")
		if len(partes) != 2 || partes[0] == "" || partes[1] == "" {
			return nil, ErrCripto{Msg: nome + "_KEYS: use nome:chave, separados por vírgula e sem repetir nome."}
		}
		kid := partes[0]
		if _, dup := chaves[kid]; dup {
			return nil, ErrCripto{Msg: nome + "_KEYS: use nome:chave, separados por vírgula e sem repetir nome."}
		}
		chaveStr := strings.TrimRight(partes[1], "=")
		k, err := deB64url(chaveStr)
		if err != nil {
			return nil, ErrCripto{Msg: nome + "_KEYS: há uma chave que não é base64url."}
		}
		chaves[kid] = k
	}
	return NovoCofre(chaves, getenv(nome+"_ACTIVE"))
}

// Ativa devolve o identificador (kid) da chave atualmente usada para cifrar novos envelopes.
func (c *Cofre) Ativa() string {
	if c == nil {
		return ""
	}
	return c.ativa
}

// PrecisaRotacao indica se o envelope foi cifrado com uma chave diferente da ativa atual.
func (c *Cofre) PrecisaRotacao(token string) bool {
	if c == nil || c.ativa == "" {
		return false
	}
	return !strings.HasPrefix(token, envVersao+"."+c.ativa+".")
}

// CofreMFADoAmbiente carrega MFA_ENCRYPTION_KEYS e MFA_ENCRYPTION_ACTIVE.
// Quando ambas estão vazias, devolve (nil, nil) indicando que o cofre MFA está desligado.
// Se apenas uma estiver preenchida ou malformada, devolve erro para falhar rápido na subida.
func CofreMFADoAmbiente(getenv func(string) string) (*Cofre, error) {
	keys := strings.TrimSpace(getenv("MFA_ENCRYPTION_KEYS"))
	active := strings.TrimSpace(getenv("MFA_ENCRYPTION_ACTIVE"))
	if keys == "" && active == "" {
		return nil, nil
	}
	return CofreDoAmbiente("MFA_ENCRYPTION", func(k string) string {
		switch k {
		case "MFA_ENCRYPTION_KEYS":
			return keys
		case "MFA_ENCRYPTION_ACTIVE":
			return active
		default:
			return getenv(k)
		}
	})
}
