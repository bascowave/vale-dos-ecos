package jogo

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

// ambiente é o que novoMundo devolve (porte de test/ajuda.ts).
type ambiente struct {
	banco   *Banco
	mundo   *Mundo
	jogador func(nome string) *Jogador
	avancar func(segundos float64, ate ...func() bool) float64
}

func novoMundo(t *testing.T, semente ...uint32) *ambiente {
	t.Helper()
	banco, err := Abrir(":memory:")
	if err != nil {
		t.Fatalf("Abrir: %v", err)
	}
	t.Cleanup(func() { banco.Fechar() })
	return novoMundoEm(t, banco, semente...)
}

// novoMundoEm é o novoMundo sobre um banco já aberto, como o PostgreSQL de teste.
func novoMundoEm(t *testing.T, banco *Banco, semente ...uint32) *ambiente {
	t.Helper()
	seed := uint32(7)
	if len(semente) > 0 {
		seed = semente[0]
	}
	mundo := NewMundo(banco, &OpcoesMundo{Agora: 1_800_000_000_000, Sorte: CriarSorteio(seed)})
	a := &ambiente{banco: banco, mundo: mundo}
	a.jogador = func(nome string) *Jogador {
		id, ok, err := banco.CriarConta(nome, "senha-de-teste")
		if err != nil || !ok {
			t.Fatalf("criar conta %q: ok=%v err=%v", nome, ok, err)
		}
		p := mundo.Entrar(id)
		if p == nil {
			t.Fatalf("entrar %q", nome)
		}
		return p
	}
	a.avancar = func(segundos float64, ate ...func() bool) float64 {
		ini := mundo.Agora
		fim := ini + int64(segundos*1000)
		var parar func() bool
		if len(ate) > 0 {
			parar = ate[0]
		}
		for mundo.Agora < fim {
			mundo.Tick(mundo.Agora + TICK)
			mundo.Efeitos = nil
			if parar != nil && parar() {
				break
			}
		}
		return float64(mundo.Agora-ini) / 1000
	}
	return a
}

// plano monta o Plano que esquemaPlano.parse devolveria: passos crus e
// repetir 1 por padrão (o IniciarPlano roda prepararPlano por dentro).
func plano(passos []Passo, repetir ...int) Plano {
	r := 1
	if len(repetir) > 0 {
		r = repetir[0]
	}
	return Plano{Passos: passos, Repetir: r}
}

func planoNome(nome string, passos []Passo, repetir ...int) Plano {
	p := plano(passos, repetir...)
	p.Nome = ptrStr(nome)
	return p
}

// ultimo é o texto do último evento que começa com o tipo pedido ("" se não há).
func ultimo(p *Jogador, tipo string) string {
	for i := len(p.Eventos) - 1; i >= 0; i-- {
		if strings.HasPrefix(p.Eventos[i].Tipo, tipo) {
			return p.Eventos[i].Texto
		}
	}
	return ""
}

// matchRE é o assert.match do Node: o texto precisa casar com a expressão.
func matchRE(t *testing.T, texto, padrao string) {
	t.Helper()
	if !regexp.MustCompile(padrao).MatchString(texto) {
		t.Errorf("esperava /%s/ em %q", padrao, texto)
	}
}

// exigir é o assert.ok: a condição precisa ser verdadeira.
func exigir(t *testing.T, cond bool, msg ...any) {
	t.Helper()
	if !cond {
		if len(msg) == 0 {
			t.Error("condição falsa")
			return
		}
		t.Error(msg...)
	}
}

// esquemaPlanoValido reproduz o safeParse de esquemaPlano (src/plano.ts).
func esquemaPlanoValido(p Plano) bool {
	if len(p.Passos) < 1 || len(p.Passos) > 30 {
		return false
	}
	if p.Repetir < 0 || p.Repetir > 1000 {
		return false
	}
	runas := func(s *string) int {
		if s == nil {
			return 0
		}
		return utf8.RuneCountInString(*s)
	}
	if runas(p.Nome) > 40 || runas(p.Intencao) > 200 {
		return false
	}
	for _, s := range p.Passos {
		valida := false
		for _, acao := range ACOES {
			if s.Acao == acao {
				valida = true
				break
			}
		}
		if !valida || runas(s.Alvo) > 40 || runas(s.Item) > 40 {
			return false
		}
		if s.Quantidade != nil && (*s.Quantidade < 1 || *s.Quantidade > 5000) {
			return false
		}
		if s.Preco != nil && (*s.Preco < 1 || *s.Preco > 1_000_000) {
			return false
		}
		if s.X != nil && (*s.X < 0 || *s.X >= MAPA_LADO) {
			return false
		}
		if s.Y != nil && (*s.Y < 0 || *s.Y >= MAPA_LADO) {
			return false
		}
		if s.Segundos != nil && (*s.Segundos < 1 || *s.Segundos > 43_200) {
			return false
		}
	}
	return true
}

// carregarDados lê o personagem salvo (como banco.carregar no TS).
func carregarDados(b *Banco, id int64) *DadosPersonagem {
	var d *DadosPersonagem
	if !b.Carregar(id, &d) || d == nil {
		return nil
	}
	return d
}

// clonarDados é o structuredClone dos testes: cópia independente via JSON.
func clonarDados(t *testing.T, d *DadosPersonagem) *DadosPersonagem {
	t.Helper()
	bruto, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	var out DadosPersonagem
	if err := json.Unmarshal(bruto, &out); err != nil {
		t.Fatal(err)
	}
	return &out
}

// porEntidade teleporta uma entidade (jogador ou criatura) e atualiza os índices do mundo.
func porEntidade(m *Mundo, e Entidade, x, y int) {
	c := e.GetCorpo()
	c.X, c.Y = x, y
	if j, ok := e.(*Jogador); ok {
		j.D.X, j.D.Y = x, y
	}
	m.reposicionar(e)
}

// efeitosDe coleta os efeitos de um tipo "k" (como o filtro e.f.k === k do TS).
func efeitosDe(m *Mundo, k string) []Efeito {
	var out []Efeito
	for _, e := range m.Efeitos {
		if e.F["k"] == k {
			out = append(out, e)
		}
	}
	return out
}
