package main

import "testing"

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
