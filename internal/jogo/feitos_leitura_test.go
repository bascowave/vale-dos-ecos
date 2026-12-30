package jogo

import "testing"

// Consultar as conquistas de quem está fora do vale não pode deixar registro na memória.
func TestConquistasLeituraForaDoValeNaoAcumula(t *testing.T) {
	b, err := Abrir(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	m := NewMundo(b, &OpcoesMundo{Agora: 1_700_000_000_000, Sorte: CriarSorteio(7), Conquistas: FaseMostrar})
	defer m.Fechar()
	conta, ok, err := b.CriarConta("LeitorFeitos", "senha forte de leitura")
	if err != nil || !ok {
		t.Fatalf("CriarConta: %v %v", ok, err)
	}
	if m.Feitos == nil {
		t.Fatal("conquistas desligadas no mundo de teste")
	}
	antes := len(m.Feitos.vivos)
	for i := 0; i < 500; i++ {
		p, online := m.JogadorLeitura(conta)
		if p == nil || online {
			t.Fatalf("JogadorLeitura: p=%v online=%v", p, online)
		}
		m.Feitos.Pessoal(p)
	}
	if n := len(m.Feitos.vivos) - antes; n != 0 {
		t.Fatalf("500 leituras deixaram %d registros na memória", n)
	}
	// Quem está no vale continua com o estado guardado.
	p := m.Entrar(conta)
	m.Feitos.Pessoal(p)
	if m.Feitos.vivos[p] == nil {
		t.Fatal("o jogador no vale perdeu o registro")
	}
}
