package jogo

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/mlkem"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"golang.org/x/text/unicode/norm"
)

func TestArgon2idGuardarEConferir(t *testing.T) {
	h := GuardarSenha("ação secreta")
	re := regexp.MustCompile(`^\$argon2id\$v=19\$m=47104,t=2,p=1\$[^$]{22}\$[^$]{43}$`)
	if !re.MatchString(h) {
		t.Fatalf("PHC inválido: %s", h)
	}
	if h2 := GuardarSenha("ação secreta"); h2 == h {
		t.Fatal("cada senha precisa do próprio sal")
	}
	if !ConferirArgon("ação secreta", h) {
		t.Fatal("senha correta recusada")
	}
	nfd := norm.NFD.String("ação secreta")
	if !ConferirArgon(nfd, h) {
		t.Fatal("acento em NFD deveria ser aceito como a mesma senha")
	}
	if ConferirArgon("Ação secreta", h) {
		t.Fatal("diferença de maiúscula deveria falhar")
	}
	if ArgonVelho(h) {
		t.Fatal("hash atual marcado como velho")
	}
	if !ArgonVelho(strings.Replace(h, "t=2", "t=1", 1)) {
		t.Fatal("hash com t=1 deveria ser velho")
	}
	ruins := []string{
		"",
		strings.Repeat("ab", 32),
		h[:len(h)-1],
		strings.Replace(h, "argon2id", "argon2i", 1),
		strings.Replace(h, "m=47104", "m=999999", 1),
		strings.Replace(h, "t=2", "t=0", 1),
	}
	for _, r := range ruins {
		if ConferirArgon("ação secreta", r) {
			t.Errorf("hash torto aceito: %q", r)
		}
	}
}

// Ninguém termina antes de o teste mandar, e synctest.Wait só volta com todos rodando, na fila ou recusados.
// Assim as contas não dependem de quão rápido a máquina põe as 50 tentativas para correr.
func TestNaVezLimiteERecuperacao(t *testing.T) {
	rodar := func(t *testing.T, limite, esperadoOcupados int) {
		t.Helper()
		synctest.Test(t, func(t *testing.T) {
			var juntos, pico, feitos, ocupados atomic.Int32
			terminar := make(chan struct{})
			soltar := func() {
				select {
				case <-terminar:
				default:
					close(terminar)
				}
			}
			defer soltar() // se uma conta falhar, ninguém fica preso
			tentar := func() {
				_, err := NaVez(func() (int, error) {
					n := juntos.Add(1)
					for p := pico.Load(); n > p && !pico.CompareAndSwap(p, n); p = pico.Load() {
					}
					<-terminar
					juntos.Add(-1)
					return 1, nil
				})
				switch {
				case err == nil:
					feitos.Add(1)
				case errors.Is(err, ErrOcupado):
					ocupados.Add(1)
				default:
					t.Errorf("erro inesperado: %v", err)
				}
			}
			conferir := func(onde string, rodando, fila, fez, recusou int) {
				t.Helper()
				synctest.Wait()
				argonMu.Lock()
				vagas, esperando := argonRodando, len(argonEsperando)
				argonMu.Unlock()
				if int(juntos.Load()) != rodando || vagas != rodando || esperando != fila || int(feitos.Load()) != fez || int(ocupados.Load()) != recusou {
					t.Fatalf("%s: rodando %d (vagas %d), fila %d, feitos %d, ocupados %d; esperado %d, %d, %d, %d",
						onde, juntos.Load(), vagas, esperando, feitos.Load(), ocupados.Load(), rodando, fila, fez, recusou)
				}
			}

			for range 50 {
				go tentar()
			}
			conferir("cinquenta de uma vez", limite, argonMaxEsperando, 0, esperadoOcupados)

			// Quem termina passa a vaga ao próximo, e o lugar que abre na fila serve a um só.
			terminar <- struct{}{}
			conferir("um terminou", limite, argonMaxEsperando-1, 1, esperadoOcupados)
			go tentar()
			conferir("entrou na fila", limite, argonMaxEsperando, 1, esperadoOcupados)
			go tentar()
			conferir("fila cheia de novo", limite, argonMaxEsperando, 1, esperadoOcupados+1)

			soltar()
			total := limite + argonMaxEsperando + 1
			conferir("todos terminaram", 0, 0, total, esperadoOcupados+1)

			if _, err := NaVez(func() (int, error) { return 0, errors.New("falha") }); err == nil || errors.Is(err, ErrOcupado) {
				t.Fatalf("deveria propagar o erro: %v", err)
			}
			conferir("depois da falha", 0, 0, total, esperadoOcupados+1)

			terminar = make(chan struct{})
			for range limite + 2 {
				go tentar()
			}
			conferir("de volta ao normal", limite, 2, total, esperadoOcupados+1)
			soltar()
			conferir("vazio", 0, 0, total+limite+2, esperadoOcupados+1)
			if int(pico.Load()) != limite {
				t.Fatalf("pico = %d, esperado %d", pico.Load(), limite)
			}
		})
	}

	t.Setenv("ARGON_CONCORRENCIA", "")
	rodar(t, 1, 9)

	t.Run("env_2", func(t *testing.T) {
		t.Setenv("ARGON_CONCORRENCIA", "2")
		rodar(t, 2, 8)
	})
	t.Run("clamp", func(t *testing.T) {
		t.Setenv("ARGON_CONCORRENCIA", "0")
		if got := ArgonConcorrencia(); got != 1 {
			t.Fatalf("clamp min = %d, esperado 1", got)
		}
		t.Setenv("ARGON_CONCORRENCIA", "99")
		if got := ArgonConcorrencia(); got != 4 {
			t.Fatalf("clamp max = %d, esperado 4", got)
		}
		t.Setenv("ARGON_CONCORRENCIA", "invalido")
		if got := ArgonConcorrencia(); got != 1 {
			t.Fatalf("invalido = %d, esperado 1", got)
		}
	})
}

func chaveTeste(n byte) []byte {
	b := make([]byte, 32)
	for i := range b {
		b[i] = n
	}
	return b
}

func TestCofreEnvelopeEAdulteracao(t *testing.T) {
	aad := []byte("backup:vale-dos-ecos:2026-12-24T00-00-00Z")
	cofre, err := NovoCofre(map[string][]byte{"v1": chaveTeste(1)}, "v1")
	if err != nil {
		t.Fatal(err)
	}
	tok, err := cofre.Cifrar([]byte("dados do vale"), aad)
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^v1\.v1\.[\w-]+\.[\w-]+$`).MatchString(tok) {
		t.Fatalf("formato inesperado: %s", tok)
	}
	claro, err := cofre.Decifrar(tok, aad)
	if err != nil || string(claro) != "dados do vale" {
		t.Fatalf("Decifrar: %q %v", claro, err)
	}
	if tok2, _ := cofre.Cifrar([]byte("dados do vale"), aad); tok2 == tok {
		t.Fatal("cifragens repetidas deveriam variar nonce e DEK")
	}
	vazio, err := cofre.Cifrar([]byte{}, aad)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := cofre.Decifrar(vazio, aad); err != nil || len(out) != 0 {
		t.Fatalf("payload vazio: %q %v", out, err)
	}
	if _, err := cofre.Decifrar(tok, []byte("backup:outro")); err == nil {
		t.Fatal("AAD trocado aceito")
	}
	if _, err := cofre.Decifrar(tok, nil); err == nil {
		t.Fatal("AAD vazio aceito")
	}
	outro, _ := NovoCofre(map[string][]byte{"v1": chaveTeste(2)}, "v1")
	if _, err := outro.Decifrar(tok, aad); err == nil {
		t.Fatal("chave errada aceita")
	}
	p := strings.Split(tok, ".")
	for _, i := range []int{2, 3} {
		b, err := base64.RawURLEncoding.DecodeString(p[i])
		if err != nil {
			t.Fatal(err)
		}
		for _, k := range []int{0, 12, len(b) - 1} {
			q := append([]byte(nil), b...)
			q[k] ^= 1
			copia := append([]string(nil), p...)
			copia[i] = base64.RawURLEncoding.EncodeToString(q)
			if _, err := cofre.Decifrar(strings.Join(copia, "."), aad); err == nil {
				t.Errorf("byte adulterado aceito: parte=%d idx=%d", i, k)
			}
		}
	}
	ruins := []string{
		"",
		"v1",
		strings.Join(p[:3], "."),
		tok + ".x",
		tok + "=",
		tok + "\n",
		"v2." + strings.Join(p[1:], "."),
		p[0] + ".v9." + p[2] + "." + p[3],
		p[0] + ".__proto__." + p[2] + "." + p[3],
		p[0] + "." + p[1] + ".." + p[3],
		p[0] + "." + p[1] + "." + p[2] + ".AA",
		p[0] + "." + p[1] + "." + p[2] + "." + p[3][:5] + "*",
		p[0] + "." + p[1] + "." + p[3] + "." + p[3],
	}
	for _, r := range ruins {
		if _, err := cofre.Decifrar(r, aad); err == nil {
			t.Errorf("token malformado aceito: %q", r)
		}
	}
	if _, err := cofre.Decifrar("v1.v1.segredo!.x", aad); err == nil || strings.Contains(err.Error(), "segredo") {
		t.Fatalf("erro não deveria vazar entrada: %v", err)
	}
}

func TestCofreRotacaoEAmbiente(t *testing.T) {
	aad := []byte("backup:vale-dos-ecos:2026-12-24T00-00-00Z")
	c1, _ := NovoCofre(map[string][]byte{"v1": chaveTeste(1)}, "v1")
	velho, err := c1.Cifrar([]byte("x"), aad)
	if err != nil {
		t.Fatal(err)
	}
	k1 := base64.RawURLEncoding.EncodeToString(chaveTeste(1))
	k2 := GerarChaveB64()
	ler := func(keys, active string) (*Cofre, error) {
		m := map[string]string{"BACKUP_ENCRYPTION_KEYS": keys, "BACKUP_ENCRYPTION_ACTIVE": active}
		return CofreDoAmbiente("BACKUP_ENCRYPTION", func(k string) string { return m[k] })
	}
	c2, err := ler("v1:"+k1+", v2:"+k2+"=", "v2")
	if err != nil {
		t.Fatal(err)
	}
	if out, err := c2.Decifrar(velho, aad); err != nil || string(out) != "x" {
		t.Fatalf("rotação não leu antigo: %q %v", out, err)
	}
	if novo, err := c2.Cifrar([]byte("y"), aad); err != nil || !strings.HasPrefix(novo, "v1.v2.") {
		t.Fatalf("rotação não usou v2: %q %v", novo, err)
	}
	casos := [][2]string{
		{"", ""},
		{"", "v1"},
		{"v1:" + k1, "v2"},
		{"v1:" + k1, ""},
		{"v1:" + k1[4:], "v1"},
		{"v1", "v1"},
		{"v1:@@@", "v1"},
		{"v1:" + k1 + ",v1:" + k2, "v1"},
		{"a b:" + k1, "a b"},
	}
	for _, c := range casos {
		if _, err := ler(c[0], c[1]); err == nil {
			t.Errorf("configuração inválida aceita: %q / %q", c[0], c[1])
		}
	}
}

func TestVetoresOficiaisHKDFEGCM(t *testing.T) {
	mustHex := func(s string) []byte {
		b, err := hex.DecodeString(s)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	// RFC 5869 HKDF-SHA256 caso 1.
	ikm := bytes.Repeat([]byte{0x0b}, 22)
	okm, err := hkdf.Key(sha256.New, ikm, mustHex("000102030405060708090a0b0c"), string(mustHex("f0f1f2f3f4f5f6f7f8f9")), 42)
	if err != nil {
		t.Fatal(err)
	}
	if got := hex.EncodeToString(okm); got != "3cb25f25faacd57a90434f64d0362f2a2d2d0a90cf1a5a4c5db02d56ecc4c5bf34007208d5b887185865" {
		t.Fatalf("HKDF diferente: %s", got)
	}
	// AES-256-GCM caso 16.
	chave := mustHex(strings.Repeat("feffe9928665731c6d6a8f9467308308", 2))
	bloco, err := aes.NewCipher(chave)
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipher.NewGCM(bloco)
	if err != nil {
		t.Fatal(err)
	}
	nonce := mustHex("cafebabefacedbaddecaf888")
	aad := mustHex("feedfacedeadbeeffeedfacedeadbeefabaddad2")
	pt := mustHex("d9313225f88406e5a55909c5aff5269a86a7a9531534f7da2e4c303d8a318a721c3c0c95956809532fcf0e2449a6b525b16aedf5aa0de657ba637b39")
	ctTag := gcm.Seal(nil, nonce, pt, aad)
	ct, tag := ctTag[:len(ctTag)-16], ctTag[len(ctTag)-16:]
	if got := hex.EncodeToString(ct); got != "522dc1f099567d07f47f37a32a84427d643a8cdcbfe5c0c97598a2bd2555d1aa8cb08e48590dbb3da7b08b1056828838c5f61e6393ba7a0abcc9f662" {
		t.Fatalf("GCM ct diferente: %s", got)
	}
	if got := hex.EncodeToString(tag); got != "76fc6ece0f4e1768cddf8853bb2d551b" {
		t.Fatalf("GCM tag diferente: %s", got)
	}
}

func TestMLKEM768ACVP(t *testing.T) {
	raw, err := os.ReadFile("testdata/acvp.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		MLKEM768 struct {
			KeyGen []struct {
				TcID int    `json:"tcId"`
				D    string `json:"d"`
				Z    string `json:"z"`
				EK   string `json:"ek"`
			} `json:"keyGen"`
		} `json:"mlkem768"`
	}
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatal(err)
	}
	if len(v.MLKEM768.KeyGen) == 0 {
		t.Fatal("sem vetores keyGen")
	}
	for _, tc := range v.MLKEM768.KeyGen {
		seed, err := hex.DecodeString(tc.D + tc.Z)
		if err != nil {
			t.Fatal(err)
		}
		dk, err := mlkem.NewDecapsulationKey768(seed)
		if err != nil {
			t.Fatalf("tcId %d: %v", tc.TcID, err)
		}
		got := strings.ToUpper(hex.EncodeToString(dk.EncapsulationKey().Bytes()))
		if got != tc.EK {
			t.Fatalf("tcId %d: ek diferente", tc.TcID)
		}
	}
	// Ida e volta ao vivo.
	dk, err := mlkem.GenerateKey768()
	if err != nil {
		t.Fatal(err)
	}
	sharedEnc, ct := dk.EncapsulationKey().Encapsulate()
	if len(sharedEnc) != 32 || len(ct) != 1088 {
		t.Fatalf("tamanhos inesperados: shared=%d ct=%d", len(sharedEnc), len(ct))
	}
	sharedDec, err := dk.Decapsulate(ct)
	if err != nil || !bytes.Equal(sharedEnc, sharedDec) {
		t.Fatalf("decaps falhou: %v", err)
	}
}
