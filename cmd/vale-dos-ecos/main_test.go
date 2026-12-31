package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func TestEnvBoolPadrao(t *testing.T) {
	t.Setenv("HIBP_ATIVO", "")
	if !envBoolPadrao("HIBP_ATIVO", true) {
		t.Fatal("vazio deveria usar padrão true")
	}
	if envBoolPadrao("HIBP_ATIVO", false) {
		t.Fatal("vazio deveria usar padrão false")
	}
	for _, v := range []string{"0", "false", "FALSE", "nao", "não", "off"} {
		t.Setenv("HIBP_ATIVO", v)
		if envBoolPadrao("HIBP_ATIVO", true) {
			t.Fatalf("%q deveria retornar false", v)
		}
	}
	for _, v := range []string{"1", "true", "TRUE", "sim", "on"} {
		t.Setenv("HIBP_ATIVO", v)
		if !envBoolPadrao("HIBP_ATIVO", false) {
			t.Fatalf("%q deveria retornar true", v)
		}
	}
	t.Setenv("HIBP_ATIVO", "talvez")
	if !envBoolPadrao("HIBP_ATIVO", true) {
		t.Fatal("valor desconhecido deveria cair no padrão")
	}
}

func TestPrepararCofreMFA(t *testing.T) {
	banco, err := jogo.Abrir(filepath.Join(t.TempDir(), "vale.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer banco.Fechar()

	vazio := func(string) string { return "" }
	// Sem chaves e sem contas MFA -> sobe desligado sem erro.
	if c, n, err := prepararCofreMFA(banco, vazio); err != nil || c != nil || n != 0 {
		t.Fatalf("vazio sem MFA ativo: c=%v n=%d err=%v", c, n, err)
	}

	k1 := jogo.GerarChaveB64()
	k2 := jogo.GerarChaveB64()
	env1 := func(k string) string {
		switch k {
		case "MFA_ENCRYPTION_KEYS":
			return "v1:" + k1
		case "MFA_ENCRYPTION_ACTIVE":
			return "v1"
		default:
			return ""
		}
	}
	cofre1, n, err := prepararCofreMFA(banco, env1)
	if err != nil || cofre1 == nil || n != 0 {
		t.Fatalf("env1: c=%v n=%d err=%v", cofre1, n, err)
	}

	// Ativa MFA numa conta usando v1.
	id, _, err := banco.CriarConta("Liana", "senha-forte-123")
	if err != nil {
		t.Fatal(err)
	}
	cad, err := banco.IniciarCadastroMFA(id, "Liana", "", cofre1)
	if err != nil {
		t.Fatal(err)
	}
	agora := time.Unix(1_700_000_010, 0)
	cod, err := jogo.CodigoTOTP(cad.Segredo, agora)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := banco.ConfirmarCadastroMFA(id, cod, cofre1, agora); err != nil {
		t.Fatal(err)
	}

	// Agora sem chaves no ambiente tem de falhar na partida.
	if _, _, err := prepararCofreMFA(banco, vazio); err == nil || !strings.Contains(err.Error(), "MFA_ENCRYPTION_KEYS") {
		t.Fatalf("deveria exigir MFA_ENCRYPTION_KEYS com conta ativa: %v", err)
	}

	// Chave incompatível tem de falhar na partida.
	envErrado := func(k string) string {
		switch k {
		case "MFA_ENCRYPTION_KEYS":
			return "v2:" + k2
		case "MFA_ENCRYPTION_ACTIVE":
			return "v2"
		default:
			return ""
		}
	}
	if _, _, err := prepararCofreMFA(banco, envErrado); err == nil {
		t.Fatal("chave incompatível deveria falhar na partida")
	}

	// Rotação v1 -> v2 recifra automaticamente na partida.
	envRot := func(k string) string {
		switch k {
		case "MFA_ENCRYPTION_KEYS":
			return "v1:" + k1 + ",v2:" + k2
		case "MFA_ENCRYPTION_ACTIVE":
			return "v2"
		default:
			return ""
		}
	}
	cofre2, recifrados, err := prepararCofreMFA(banco, envRot)
	if err != nil || cofre2 == nil || recifrados != 1 {
		t.Fatalf("rotação v1->v2: c=%v n=%d err=%v", cofre2, recifrados, err)
	}
	// Depois da rotação, subir apenas com v2 funciona sem recifrar nada.
	if cSo2, rec2, err := prepararCofreMFA(banco, envErrado); err != nil || cSo2 == nil || rec2 != 0 {
		t.Fatalf("subida só com v2 após rotação: c=%v n=%d err=%v", cSo2, rec2, err)
	}
}

func TestPrepararCofreMFAPendenteAbandonadoEErroBanco(t *testing.T) {
	banco, err := jogo.Abrir(filepath.Join(t.TempDir(), "vale-pendente.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer banco.Fechar()

	k1 := jogo.GerarChaveB64()
	k2 := jogo.GerarChaveB64()
	envCom := func(keys, active string) func(string) string {
		return func(k string) string {
			switch k {
			case "MFA_ENCRYPTION_KEYS":
				return keys
			case "MFA_ENCRYPTION_ACTIVE":
				return active
			default:
				return ""
			}
		}
	}

	cofre1, _, err := prepararCofreMFA(banco, envCom("v1:"+k1, "v1"))
	if err != nil || cofre1 == nil {
		t.Fatalf("preparar v1: %v", err)
	}
	id, _, err := banco.CriarConta("PendBoot", "senha-forte-pend-boot")
	if err != nil {
		t.Fatal(err)
	}
	// Cria apenas um cadastro pendente (zero contas com MFA ativo) sob v1.
	if _, err := banco.IniciarCadastroMFA(id, "PendBoot", "", cofre1); err != nil {
		t.Fatal(err)
	}

	// Trocar para v2 sem v1 NÃO pode impedir o servidor de subir: pendência irrecuperável é descartada.
	cofre2, rec, err := prepararCofreMFA(banco, envCom("v2:"+k2, "v2"))
	if err != nil || cofre2 == nil || rec != 0 {
		t.Fatalf("cadastro pendente abandonado bloqueou inicialização após troca de chave: c=%v rec=%d err=%v", cofre2, rec, err)
	}
	st, err := banco.StatusMFA(id, time.Now().UnixMilli())
	if err != nil || st.Pendente || st.Ativo {
		t.Fatalf("pendência irrecuperável deveria ter sido descartada: %+v err=%v", st, err)
	}

	// Pendência expirada com MFA desligado (sem chaves no ambiente) também é limpa na subida.
	if _, err := banco.IniciarCadastroMFAEm(id, "PendBoot", "", cofre2, time.Now().UnixMilli()-jogo.MFATTLPendenteMs-60_000); err != nil {
		t.Fatal(err)
	}
	vazio := func(string) string { return "" }
	if c, rec, err := prepararCofreMFA(banco, vazio); err != nil || c != nil || rec != 0 {
		t.Fatalf("subida sem chaves com pendência expirada: c=%v rec=%d err=%v", c, rec, err)
	}
	var nRestante int
	if err := banco.DB.QueryRow(`SELECT COUNT(*) FROM mfa_totp WHERE conta = ?`, id).Scan(&nRestante); err != nil || nRestante != 0 {
		t.Fatalf("pendência expirada deveria ter sido limpa na subida sem chaves: n=%d err=%v", nRestante, err)
	}

	// Falha de banco ao consultar contas MFA ativas impede partida insegura sem chaves.
	if _, err := banco.DB.Exec(`DROP TABLE mfa_totp`); err != nil {
		t.Fatal(err)
	}
	if _, _, err := prepararCofreMFA(banco, vazio); err == nil {
		t.Fatal("prepararCofreMFA sem chaves deveria falhar quando consulta ao banco falha")
	}
}

func TestLerProxySegredo(t *testing.T) {
	vazio := func(string) string { return "" }
	if s, err := lerProxySegredo(vazio); err != nil || s != "" {
		t.Fatalf("vazio: s=%q err=%v", s, err)
	}
	for _, ruim := range []string{"1", "curto", "123456789012345", "segredo-com-quebra\nde-linha-12345"} {
		env := func(k string) string {
			if k == "PROXY_SEGREDO" {
				return ruim
			}
			return ""
		}
		if _, err := lerProxySegredo(env); err == nil {
			t.Fatalf("PROXY_SEGREDO %q deveria ser recusado", ruim)
		}
	}
	bom := jogo.GerarChaveB64()
	envBom := func(k string) string {
		if k == "PROXY_SEGREDO" {
			return "  " + bom + "  "
		}
		return ""
	}
	if got, err := lerProxySegredo(envBom); err != nil || got != bom {
		t.Fatalf("PROXY_SEGREDO válido: got=%q err=%v", got, err)
	}
}

func TestExecutarHealthcheck(t *testing.T) {
	okSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer okSrv.Close()
	if err := executarHealthcheck(okSrv.URL); err != nil {
		t.Fatalf("esperava healthcheck OK: %v", err)
	}

	erroSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer erroSrv.Close()
	if err := executarHealthcheck(erroSrv.URL); err == nil {
		t.Fatal("esperava falha para HTTP 503")
	}
}

func TestLerConfigEmail(t *testing.T) {
	// Fallback para BREVO_API_KEY quando EMAIL_BREVO_API_KEY está vazia.
	cfg1 := lerConfigEmail(func(k string) string {
		switch k {
		case "EMAIL_REMETENTE":
			return "Vale dos Ecos <nao-responder@valedosecos.com>"
		case "BREVO_API_KEY":
			return "  xkeysib-cofre  "
		default:
			return ""
		}
	})
	if cfg1.BrevoAPIKey != "xkeysib-cofre" || cfg1.SMTPPort != 587 {
		t.Fatalf("fallback BREVO_API_KEY inesperado: %+v", cfg1)
	}

	// EMAIL_BREVO_API_KEY tem precedência sobre BREVO_API_KEY e lê demais campos.
	cfg2 := lerConfigEmail(func(k string) string {
		switch k {
		case "EMAIL_REMETENTE":
			return "Vale dos Ecos <nao-responder@valedosecos.com>"
		case "EMAIL_PROVEDOR":
			return "brevo,smtp"
		case "EMAIL_BREVO_API_KEY":
			return "xkeysib-especifica"
		case "BREVO_API_KEY":
			return "xkeysib-generica"
		case "EMAIL_BREVO_URL":
			return "https://api.brevo.com/v3/smtp/email"
		case "EMAIL_SMTP_HOST":
			return "smtp-relay.brevo.com"
		case "EMAIL_SMTP_PORT":
			return "465"
		case "EMAIL_SMTP_TLS":
			return "tls"
		default:
			return ""
		}
	})
	if cfg2.BrevoAPIKey != "xkeysib-especifica" || cfg2.Provedor != "brevo,smtp" || cfg2.SMTPPort != 465 || cfg2.SMTPTLS != "tls" {
		t.Fatalf("precedência EMAIL_BREVO_API_KEY inesperada: %+v", cfg2)
	}
}
