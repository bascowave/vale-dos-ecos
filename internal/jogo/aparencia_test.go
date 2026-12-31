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

// aparenciaValida reproduz esquemaAparencia: 10 números, cada um dentro do limite do campo.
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

func TestAparenciaCorDetalheApelidosECodigo(t *testing.T) {
	legado := LerAparencia([]any{1, 2, 3, 4, 5, 0, 1, 2, 3})
	esperadoLegado := Aparencia{1, 2, 3, 4, 5, 0, 1, 2, 3, 0}
	if !igualStringsAparencia(legado, esperadoLegado) {
		t.Fatalf("legado 9->10: obteve %v, quero %v", legado, esperadoLegado)
	}

	deMapa := LerAparenciaMapa(map[string]any{
		"detalhe":   "ouro",
		"cor_roupa": 4,
		"roupa":     "Túnica",
		"invalido":  3,
		"corCalca":  99,
		"olhos":     "inexistente",
		"barba":     float64(2),
	})
	esperadoMapa := Aparencia{0, 0, 0, 0, 0, 2, 0, 4, 0, 0}
	if !igualStringsAparencia(deMapa, esperadoMapa) {
		t.Fatalf("LerAparenciaMapa com detalhe=ouro: obteve %v, quero %v", deMapa, esperadoMapa)
	}
	deMapaTurquesa := LerAparenciaMapa(map[string]any{
		"cor_detalhe": "Turquesa",
		"cor_roupa":   7,
		"roupa":       "vestido",
	})
	if deMapaTurquesa[9] != 9 || deMapaTurquesa[7] != 7 || deMapaTurquesa[6] != 2 {
		t.Fatalf("LerAparenciaMapa turquesa/vestido: %v", deMapaTurquesa)
	}
	deMapaCanon := LerAparenciaMapa(map[string]any{
		"cor_detalhe": "turquesa",
		"corDetalhe":  3,
	})
	if deMapaCanon[9] != 3 {
		t.Fatalf("chave canônica deveria vencer apelido: %v", deMapaCanon)
	}

	orig := Aparencia{1, 2, 12, 11, 5, 4, 2, 9, 3, 7}
	cod := CodificarVisualCodigo(orig)
	if cod != "v1-1.2.12.11.5.4.2.9.3.7" {
		t.Fatalf("CodificarVisualCodigo: %q", cod)
	}
	dec, ok := DecodificarVisualCodigo(cod)
	if !ok || !igualStringsAparencia(dec, orig) {
		t.Fatalf("DecodificarVisualCodigo(%q): ok=%v val=%v", cod, ok, dec)
	}

	if codNil := CodificarVisualCodigo(nil); codNil != "v1-0.0.0.0.0.0.0.0.0.0" {
		t.Fatalf("CodificarVisualCodigo(nil): %q", codNil)
	}

	dec9, ok := DecodificarVisualCodigo("v1-0.2.1.2.0.0.0.0.0")
	if !ok || !igualStringsAparencia(dec9, Aparencia{0, 2, 1, 2, 0, 0, 0, 0, 0, 0}) {
		t.Fatalf("DecodificarVisualCodigo legado 9: ok=%v val=%v", ok, dec9)
	}

	decKV, ok := DecodificarVisualCodigo("?corpo=1&roupa=T%C3%BAnica&cor_detalhe=turquesa&cor_roupa=5")
	esperadoKV := Aparencia{1, 0, 0, 0, 0, 0, 0, 5, 0, 9}
	if !ok || !igualStringsAparencia(decKV, esperadoKV) {
		t.Fatalf("DecodificarVisualCodigo chave=valor: ok=%v val=%v", ok, decKV)
	}

	decHash, ok := DecodificarVisualCodigo("#visual=" + cod)
	if !ok || !igualStringsAparencia(decHash, orig) {
		t.Fatalf("DecodificarVisualCodigo(#visual=...): ok=%v val=%v", ok, decHash)
	}
	if _, ok := ValidarAparenciaMapa(map[string]any{"-cor-detalhe-": "turquesa"}); ok {
		t.Fatalf("ValidarAparenciaMapa deveria rejeitar -cor-detalhe-")
	}
	if ap, ok := ValidarAparenciaMapa(map[string]any{"traje": "tu\u0301nica", "cor_detalhe": "turquesa"}); !ok || ap[6] != 0 || ap[9] != 9 {
		t.Fatalf("ValidarAparenciaMapa NFD falhou: ok=%v ap=%v", ok, ap)
	}
	if _, ok := ValidarAparenciaMapa(map[string]any{"corDetalhe": 1e30}); ok {
		t.Fatalf("ValidarAparenciaMapa deveria rejeitar 1e30")
	}

	invalidos := []string{
		"",
		"   ",
		"v2-0.2.1.2.0.0.0.0.0.0",
		"v1-0.2.1.2.0.0.0.0",
		"v1-0.2.1.2.0.0.0.0.0.0.0",
		"v1-0.2.1.2.0.0.0.0.0.10",
		"v1-0.2.1.2.0.0.0.0.0.-1",
		"v1-0.2.1.2.0.0.0.0.0.",
		"v1-0.2.1.2.0.0.0.0.0.+1",
		"sem-igual",
		"desconhecido=1",
		"cor_detalhe=inexistente",
		"cor_detalhe=10",
		"cor_detalhe=-1",
		"cor_detalhe=1&",
		"detalhe=1&corDetalhe=2",
		"corpo=0&pele=0&cabelo=0&corCabelo=0&olhos=0&barba=0&traje=0&corRoupa=0&corCalca=0&corDetalhe=0&detalhe=1",
		"v1-" + strings.Repeat("0.", 300),
	}
	for _, s := range invalidos {
		if got, ok := DecodificarVisualCodigo(s); ok {
			t.Errorf("DecodificarVisualCodigo(%q) deveria falhar, obteve %v", s, got)
		}
	}
}
