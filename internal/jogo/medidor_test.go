package jogo

import (
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestMedidorLeContadores(t *testing.T) {
	m := Interpretar("cpu  100 0 50 800 10 0 5 35 7 0\ncpu0 1 2 3 4 5 6 7 8\n", "usage_usec 9\nnr_throttled 3\nthrottled_usec 2500\n")
	if m == nil || m.Total != 1000 || m.Roubado != 35 || m.Barrado != 2.5 {
		t.Fatalf("interpretar: %+v", m)
	}
	b := Interpretar("cpu  1 1 1 1 1 1 1 1", "")
	if b == nil || b.Barrado != 0 {
		t.Fatalf("barrado: %+v", b)
	}
	if Interpretar("", "") != nil {
		t.Fatal("vazio deveria ser nil")
	}
}

func TestMedidorAvisaTicksLentos(t *testing.T) {
	var avisos []string
	canal := make(chan string, 4)
	m := NewMedidor(50, func(t string) { canal <- t })
	base := float64(time.Now().UnixNano()) / 1e6
	m.Tick(AmostraTick{Inicio: base, Simulado: base + 10, Fim: base + 20, Gravacao: 0, CPU: 20})
	m.Tick(AmostraTick{Inicio: base, Simulado: base + 70, Fim: base + 100, Gravacao: 30, CPU: 5})
	m.Tick(AmostraTick{Inicio: base + 5000, Simulado: base + 5080, Fim: base + 5080, Gravacao: 0, CPU: 5})
	m.Tick(AmostraTick{Inicio: base + 20000, Simulado: base + 20080, Fim: base + 20080, Gravacao: 0, CPU: 5})
	prazo := time.After(2 * time.Second)
	for len(avisos) < 2 {
		select {
		case a := <-canal:
			avisos = append(avisos, a)
		case <-prazo:
			t.Fatalf("avisos=%d: %v", len(avisos), avisos)
		}
	}
	if len(avisos) != 2 {
		t.Fatalf("avisos=%d: %v", len(avisos), avisos)
	}
	if !regexp.MustCompile(`^Tick lento: 100 ms \(gravação 30, envio 30, simulação 40; CPU 5, memória \d+\); 1 desde`).MatchString(avisos[0]) {
		t.Fatalf("aviso 0: %s", avisos[0])
	}
	if !strings.Contains(avisos[1], "; 2 desde o último aviso") {
		t.Fatalf("aviso 1: %s", avisos[1])
	}
}

func TestSondaCausaDaPausa(t *testing.T) {
	if CausaDaPausa(60, 1, 0) != CausaCongelada || CausaDaPausa(60, 55, 0) != CausaFila || CausaDaPausa(60, 55, 58) != CausaLimite {
		t.Fatal("causas erradas")
	}
	s := NovaSonda(func(string) {})
	s.Olhar()
	s.Olhar()
	if !regexp.MustCompile(`^Sonda de pausas: 2 amostras, .*máquina congelada \d+.*fila da CPU \d+.*limite do contêiner \d+`).MatchString(s.Resumo()) {
		t.Fatalf("resumo: %s", s.Resumo())
	}
}
