package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestPonteValidarURL(t *testing.T) {
	casosOK := []struct {
		url          string
		permitirHTTP bool
	}{
		{"https://valedosecos.com/mcp", false},
		{"http://localhost:3737/mcp", false},
		{"http://127.0.0.1:3737/mcp", false},
		{"http://[::1]:3737/mcp", false},
		{"http://192.168.1.50:3737/mcp", true},
	}
	for _, tc := range casosOK {
		if _, err := validarURLPonte(tc.url, tc.permitirHTTP); err != nil {
			t.Errorf("validarURLPonte(%q, %v) falhou: %v", tc.url, tc.permitirHTTP, err)
		}
	}

	casosErro := []string{
		"http://valedosecos.com/mcp",
		"http://192.168.1.50:3737/mcp",
		"ftp://valedosecos.com/mcp",
		"javascript:alert(1)",
		"://invalida",
	}
	for _, u := range casosErro {
		if _, err := validarURLPonte(u, false); err == nil {
			t.Errorf("validarURLPonte(%q, false) deveria recusar", u)
		}
	}
}

func TestPonteLerCorpoLimitado(t *testing.T) {
	ok, err := lerCorpoLimitado(strings.NewReader("{\"ok\":true}"), 64)
	if err != nil || string(ok) != "{\"ok\":true}" {
		t.Fatalf("esperava leitura válida: err=%v out=%q", err, string(ok))
	}
	if _, err := lerCorpoLimitado(bytes.NewReader(bytes.Repeat([]byte("a"), 100)), 64); err == nil {
		t.Fatal("deveria recusar resposta acima do limite")
	}
}
