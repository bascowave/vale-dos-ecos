package jogo

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// contarOpcoesJS conta os itens do primeiro array depois de "chave:" num trecho de JS.
func contarOpcoesJS(bloco, chave string) int {
	i := strings.Index(bloco, "\n  "+chave+":")
	if i < 0 {
		i = strings.Index(bloco, chave+":")
	}
	if i < 0 {
		return -1
	}
	j := strings.Index(bloco[i:], "[")
	k := i + j + 1
	depth := 1
	virgulas := 0
	for ; k < len(bloco) && depth > 0; k++ {
		c := bloco[k]
		switch c {
		case '\'':
			k++
			for k < len(bloco) && bloco[k] != '\'' {
				k++
			}
		case '[':
			depth++
		case ']':
			depth--
		case ',':
			if depth == 1 {
				virgulas++
			}
		}
	}
	return virgulas + 1
}

// aparenciaValida reproduz esquemaAparencia: 9 números, cada um dentro do limite do campo.
func aparenciaValida(a Aparencia) bool {
	if len(a) != len(limites) {
		return false
	}
	for i, v := range a {
		if v < 0 || v >= limites[i] {
			return false
		}
	}
	return true
}

func TestAparenciaClienteEServidorMesmosCampos(t *testing.T) {
	bruto, err := os.ReadFile("../../web/aparencia.js")
	if err != nil {
		t.Fatalf("web/aparencia.js: %v", err)
	}
	texto := string(bruto)
	ini := strings.Index(texto, "export const OPCOES = {")
	if ini < 0 {
		t.Fatal("OPCOES não achado")
	}
	fim := strings.Index(texto[ini:], "\n};")
	if fim < 0 {
		t.Fatal("fim de OPCOES não achado")
	}
	bloco := texto[ini : ini+fim]

	re := regexp.MustCompile(`(?m)^  ([A-Za-z]+):`)
	achados := re.FindAllStringSubmatch(bloco, -1)
	chavesJS := make([]string, 0, len(achados))
	for _, a := range achados {
		chavesJS = append(chavesJS, a[1])
	}
	chavesGo := make([]string, 0, len(CAMPOS))
	for _, c := range CAMPOS {
		chavesGo = append(chavesGo, c.Chave)
	}
	if !igualStrings(chavesJS, chavesGo) {
		t.Fatalf("campos do cliente %v != servidor %v", chavesJS, chavesGo)
	}
	for _, c := range CAMPOS {
		if n := contarOpcoesJS(bloco, c.Chave); n != c.Opcoes {
			t.Errorf("%s: cliente tem %d opções, servidor espera %d", c.Chave, n, c.Opcoes)
		}
	}
}

func TestAparenciaContasAntigasDadosIncompletosESorteio(t *testing.T) {
	for _, a := range []any{0, 5, 11, nil, []any{1}, []any{1, 99, -1, "x"}} {
		if ap := LerAparencia(a); !aparenciaValida(ap) {
			t.Errorf("LerAparencia(%v) inválida: %v", a, ap)
		}
	}
	if LerAparencia([]any{1, 2})[1] != 2 {
		t.Error("LerAparencia([1,2])[1] deveria ser 2")
	}
	for id := 0; id < 300; id++ {
		if ap := AparenciaDe(uint32(id)); !aparenciaValida(ap) {
			t.Fatalf("AparenciaDe(%d) inválida: %v", id, ap)
		}
	}
	for c := 0; c < len(CAMPOS); c++ {
		if c == 5 || c == 6 {
			continue // barba e traje não variam no sorteio
		}
		vistos := map[int]bool{}
		for id := 0; id < 300; id++ {
			vistos[AparenciaDe(uint32(id))[c]] = true
		}
		if len(vistos) != CAMPOS[c].Opcoes {
			t.Errorf("campo %d não varia: %d valores", c, len(vistos))
		}
	}
	if !igualStringsAparencia(AparenciaDe(7), AparenciaDe(7)) {
		t.Error("AparenciaDe(7) deveria ser estável")
	}
	if AparenciaDe(7, 1)[0] != 1 {
		t.Error("AparenciaDe(7,1)[0] deveria ser 1")
	}
}

func igualStringsAparencia(a, b Aparencia) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestAparenciaPerfilHistoriaEControle(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Nina")
	p.D.Historia.Abates["rato"] = 3
	p.D.Historia.Contratos = 2
	w.mundo.Personalizar(p, Personalizacao{Frase: ptrStr(strings.Repeat("x", 200))})
	if len([]rune(p.D.Frase)) != 80 {
		t.Errorf("frase: %d caracteres", len([]rune(p.D.Frase)))
	}
	if !p.DBSujo {
		t.Error("Personalizar deveria marcar DBSujo para persistência assíncrona")
	}
	w.mundo.SalvarTudo()
	delete(w.mundo.Jogadores, p.D.ID)
	f := w.mundo.Perfil("nina")
	if f == nil {
		t.Fatal("perfil de nina")
	}
	if f.Controle != nil {
		t.Errorf("controle: %v", *f.Controle)
	}
	if len(f.Historia.Abates) != 1 || f.Historia.Abates["rato"] != 3 {
		t.Errorf("abates: %v", f.Historia.Abates)
	}
	if f.Historia.Contratos != 2 {
		t.Errorf("contratos: %d", f.Historia.Contratos)
	}
	if f.VidaMaxima != 48 {
		t.Errorf("vida máxima: %d", f.VidaMaxima)
	}
	if w.mundo.Perfil("Fulano") != nil {
		t.Error("perfil de Fulano")
	}
}
