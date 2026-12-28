package main

import (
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
