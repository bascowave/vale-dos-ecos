package jogo

import "testing"

// Um pânico dentro da validação não pode deixar a vaga presa: com duas presas,
// a conta ficaria sem conseguir validar o segundo fator até reiniciar o servidor.
func TestMFAPanicoNaValidacaoDevolveAVaga(t *testing.T) {
	c := NewControladorMFA(func() int64 { return 1_700_000_000_000 })
	const conta = 7
	panico := func(f func()) {
		defer func() {
			if recover() == nil {
				t.Fatal("esperava o pânico da validação")
			}
		}()
		f()
	}

	for i := 0; i < MFAMaxEmCursoConta; i++ {
		panico(func() { _ = c.ExecutarValidacaoConta(conta, func() error { panic("falha") }) })
	}
	if err := c.ExecutarValidacaoConta(conta, func() error { return nil }); err != nil {
		t.Fatalf("validação por conta depois do pânico: %v", err)
	}

	token, err := c.CriarDesafio(DesafioMFA{Conta: conta})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < MFAMaxEmCursoConta; i++ {
		panico(func() { _, _ = c.ExecutarDesafio(token, func(DesafioMFA) error { panic("falha") }) })
	}
	if _, err := c.ExecutarDesafio(token, func(DesafioMFA) error { return nil }); err != nil {
		t.Fatalf("desafio depois do pânico: %v", err)
	}
}
