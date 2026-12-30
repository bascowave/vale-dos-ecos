package jogo

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Os bancos testdata/node-*.sqlite foram gravados pelo servidor Node (veja testdata/gerar-banco-node.ts).
var bancosNode = []string{"node-262ff08.sqlite", "node-dd0a442.sqlite"}

const agoraNode = 1_800_000_182_000

func copiaDoNode(t *testing.T, nome string) string {
	t.Helper()
	dados, err := os.ReadFile(filepath.Join("testdata", nome))
	if err != nil {
		t.Fatal(err)
	}
	arq := filepath.Join(t.TempDir(), "vale.db")
	if err := os.WriteFile(arq, dados, 0o600); err != nil {
		t.Fatal(err)
	}
	return arq
}

func fichaCrua(t *testing.T, b *Banco, id int64) string {
	t.Helper()
	var s string
	if err := b.DB.QueryRow(`SELECT dados FROM personagens WHERE id = ?`, id).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

func contaDe(t *testing.T, b *Banco, nome string) int64 {
	t.Helper()
	id, ok := b.ContaPorNome(nome)
	if !ok {
		t.Fatalf("conta %s não encontrada", nome)
	}
	return id
}

func vazioJSON(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case bool:
		return !x
	case float64:
		return x == 0
	case string:
		return x == ""
	case []any:
		return len(x) == 0
	case map[string]any:
		return len(x) == 0
	}
	return false
}

// diferencas lista o que mudou de a para b. Campo ausente e campo vazio valem o mesmo (omitempty).
func diferencas(a, b any, onde string) []string {
	if vazioJSON(a) && vazioJSON(b) {
		return nil
	}
	if ma, ok := a.(map[string]any); ok {
		if mb, ok := b.(map[string]any); ok {
			var l []string
			for k, v := range ma {
				l = append(l, diferencas(v, mb[k], onde+"."+k)...)
			}
			for k, v := range mb {
				if _, tem := ma[k]; !tem && !vazioJSON(v) {
					l = append(l, fmt.Sprintf("%s.%s surgiu: %v", onde, k, v))
				}
			}
			return l
		}
	}
	if la, ok := a.([]any); ok {
		if lb, ok := b.([]any); ok && len(la) == len(lb) {
			var l []string
			for i := range la {
				l = append(l, diferencas(la[i], lb[i], fmt.Sprintf("%s[%d]", onde, i))...)
			}
			return l
		}
	}
	if !reflect.DeepEqual(a, b) {
		return []string{fmt.Sprintf("%s: %v virou %v", onde, a, b)}
	}
	return nil
}

func TestBancoDoNodeFichasIntactas(t *testing.T) {
	for _, nome := range bancosNode {
		t.Run(nome, func(t *testing.T) {
			b, err := Abrir(copiaDoNode(t, nome))
			if err != nil {
				t.Fatal(err)
			}
			defer b.Fechar()
			for _, quem := range []string{"Ana", "Bia", "Caio"} {
				id := contaDe(t, b, quem)
				d, err := b.CarregarPersonagem(id)
				if err != nil || d == nil {
					t.Fatalf("%s não carregou: %v", quem, err)
				}
				texto, err := json.Marshal(d)
				if err != nil {
					t.Fatal(err)
				}
				var antes, depois any
				if err := json.Unmarshal([]byte(fichaCrua(t, b, id)), &antes); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(texto, &depois); err != nil {
					t.Fatal(err)
				}
				for _, x := range diferencas(antes, depois, quem) {
					t.Error(x)
				}
			}
		})
	}
}

func TestBancoDoNodeContinuaNoGo(t *testing.T) {
	for _, nome := range bancosNode {
		t.Run(nome, func(t *testing.T) {
			arq := copiaDoNode(t, nome)
			a := novoMundoArquivo(t, arq, 7, agoraNode, false)
			ana, bia := contaDe(t, a.banco, "Ana"), contaDe(t, a.banco, "Bia")
			for _, quem := range []string{"Ana", "Bia", "Caio"} {
				if id, ok, err := a.banco.ConferirSenha(quem, "senha-de-teste"); err != nil || !ok || id != contaDe(t, a.banco, quem) {
					t.Fatalf("senha de %s: ok=%v err=%v", quem, ok, err)
				}
			}
			p := a.mundo.Jogadores[ana]
			if p == nil || a.mundo.Jogadores[bia] == nil {
				t.Fatal("quem tinha plano deveria voltar sozinho")
			}
			if p.D.Ouro != 4271 || p.D.Cofre["madeira_pinho"] != 250 || p.D.Desgaste["espada_cobre"] != 42.5 || p.D.Alforjes != 2 || p.D.Frase != `Olá, "vale"!` {
				t.Fatalf("ficha da Ana mudou: %+v", p.D)
			}
			if len(p.D.Grimorio["Lenha"].Passos) != 2 || p.D.Plano == nil || !p.D.Plano.Breve || p.D.Interrompido == nil || p.D.Interrompido.Feito == 0 || p.D.Interrompido.Origem != "agente" {
				t.Fatalf("planos da Ana mudaram: %+v / %+v", p.D.Plano, p.D.Interrompido)
			}
			if o, err := a.banco.OfertasDe(ana); err != nil || len(o) != 1 || o[0].Lado != LadoCompra || o[0].Quantidade != 10 || o[0].Preco != 5 {
				t.Fatalf("encomenda da Ana: %+v %v", o, err)
			}
			a.mundo.SalvarTudo()
			if err := a.banco.Fechar(); err != nil {
				t.Fatal(err)
			}
			b := novoMundoArquivo(t, arq, 8, agoraNode+1000, false)
			defer b.banco.Fechar()
			if q := b.mundo.Jogadores[ana]; q == nil || q.D.Ouro != 4271 || q.D.Cofre["madeira_pinho"] != 250 {
				t.Fatal("a ficha gravada pelo Go não voltou igual")
			}
		})
	}
}

// O Node gravava o horário de volta do chefe com fração.
func TestChefeAbatidoNoNodeContinuaAbatido(t *testing.T) {
	a := novoMundoArquivo(t, copiaDoNode(t, "node-dd0a442.sqlite"), 7, agoraNode, false)
	defer a.banco.Fechar()
	var valor string
	if err := a.banco.DB.QueryRow(`SELECT valor FROM mundo WHERE chave = 'chefes'`).Scan(&valor); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(valor, `"renasceEm":1800000737513.7053`) {
		t.Fatalf("o banco de teste precisa ter o horário com fração: %s", valor)
	}
	if g := acharCriatura(a.mundo, "guardiao"); g.Vida != 0 || g.RenasceEm != 1_800_000_737_513 {
		t.Fatalf("guardião deveria seguir abatido: vida=%v renasce=%d", g.Vida, g.RenasceEm)
	}
	if s := acharCriatura(a.mundo, "soberano"); s.RenasceEm != 0 || s.Vida != float64(CRIATURAS["soberano"].Vida) {
		t.Fatalf("soberano não deveria mudar: vida=%v renasce=%d", s.Vida, s.RenasceEm)
	}
}

// Ficha ilegível nunca vira personagem novo nem é gravada por cima.
func TestFichaIlegivelNaoEApagada(t *testing.T) {
	arq := copiaDoNode(t, "node-dd0a442.sqlite")
	b, err := Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	ana := contaDe(t, b, "Ana")
	ruim := strings.Replace(fichaCrua(t, b, ana), `"ouro":4271,`, `"ouro":4271.5,`, 1)
	if !strings.Contains(ruim, "4271.5") {
		t.Fatal("não consegui estragar a ficha")
	}
	if _, err := b.DB.Exec(`UPDATE personagens SET dados = ? WHERE id = ?`, ruim, ana); err != nil {
		t.Fatal(err)
	}
	if err := b.Fechar(); err != nil {
		t.Fatal(err)
	}

	a := novoMundoArquivo(t, arq, 7, agoraNode, false)
	bia := a.mundo.Jogadores[contaDe(t, a.banco, "Bia")]
	if bia == nil {
		t.Fatal("uma ficha ruim não pode impedir os outros de voltar")
	}
	if p := a.mundo.Entrar(ana); p != nil {
		t.Fatalf("ficha ilegível virou personagem: ouro=%d", p.D.Ouro)
	}
	if a.mundo.Perfil("Ana") != nil {
		t.Fatal("perfil de ficha ilegível deveria ficar vazio")
	}

	// Pagar a quem está ilegível desfaz tudo, e o banco continua gravando depois.
	ouro := bia.D.Ouro
	if err := a.mundo.Atomico([]int64{bia.D.ID, ana}, func() error {
		if err := a.mundo.Lancar(bia.D.ID, Lancamento{Ouro: 5}); err != nil {
			return err
		}
		return a.mundo.Lancar(ana, Lancamento{Ouro: 5})
	}); err == nil {
		t.Fatal("deveria falhar")
	}
	if bia.D.Ouro != ouro {
		t.Fatalf("ouro da Bia não foi desfeito: %d, era %d", bia.D.Ouro, ouro)
	}
	bia.D.Ouro = ouro + 7
	a.mundo.SalvarTudo()
	if err := a.banco.Fechar(); err != nil {
		t.Fatal(err)
	}

	c, err := Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Fechar()
	if fichaCrua(t, c, ana) != ruim {
		t.Fatal("a ficha ilegível foi alterada")
	}
	if d, err := c.CarregarPersonagem(bia.D.ID); err != nil || d.Ouro != ouro+7 {
		t.Fatalf("a gravação depois da falha se perdeu: %+v %v", d, err)
	}
	if d, err := c.CarregarPersonagem(9999); d != nil || err != nil {
		t.Fatalf("conta sem ficha: %v %v", d, err)
	}
}

func TestTransacaoComPanicoDesfaz(t *testing.T) {
	b := abrirTeste(t)
	if err := b.Transacao(func() error {
		_ = b.Gravar("x", 1)
		panic("falha")
	}); err == nil {
		t.Fatal("deveria devolver erro")
	}
	if b.Ler("x", nil) {
		t.Fatal("a gravação deveria ter sido desfeita")
	}
	if err := b.Transacao(func() error { return b.Gravar("y", 2) }); err != nil || !b.Ler("y", nil) {
		t.Fatalf("a transação seguinte deveria funcionar: %v", err)
	}
}
