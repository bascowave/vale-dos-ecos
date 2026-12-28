package jogo

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

func TestQRVetoresBCHFormatoEVersao(t *testing.T) {
	// ISO/IEC 18004 Tabela C.1 (nível M = 00).
	esperadoFmt := map[int]int{
		0: 0x5412,
		1: 0x5125,
		2: 0x5E7C,
		3: 0x5B4B,
		4: 0x45F9,
		5: 0x40CE,
		6: 0x4F97,
		7: 0x4AA0,
	}
	for masc, quer := range esperadoFmt {
		if got := qrBitsFormato(masc); got != quer {
			t.Errorf("formato M/máscara %d = 0x%04X, esperado 0x%04X", masc, got, quer)
		}
	}

	// ISO/IEC 18004 Anexo D Tabela D.1.
	esperadoVer := map[int]int{
		7:  0x07C94,
		8:  0x085BC,
		9:  0x09A99,
		10: 0x0A4D3,
	}
	for ver, quer := range esperadoVer {
		if got := qrBitsVersao(ver); got != quer {
			t.Errorf("versão %d = 0x%05X, esperado 0x%05X", ver, got, quer)
		}
	}
}

// decodificarQRTeste valida independentemente a estrutura ISO/IEC 18004 da matriz,
// confere as duas cópias de formato/versão, desmascara, verifica síndrome Reed-Solomon = 0
// em todos os blocos e devolve o conteúdo em modo Byte decodificado.
func decodificarQRTeste(t *testing.T, q *QRCode) string {
	t.Helper()
	tam := q.Tamanho
	if tam != 17+4*q.Versao {
		t.Fatalf("tamanho %d incompatível com versão %d", tam, q.Versao)
	}
	spec := &qrSpecsM[q.Versao-1]

	// 1. Confere os 3 localizadores (7x7) e separadores brancos.
	checarLoc := func(r0, c0 int) {
		for dr := -1; dr <= 7; dr++ {
			for dc := -1; dc <= 7; dc++ {
				r, c := r0+dr, c0+dc
				if r < 0 || c < 0 || r >= tam || c >= tam {
					continue
				}
				quer := false
				if dr >= 0 && dr <= 6 && dc >= 0 && dc <= 6 {
					dist := max(absIntQR(dr-3), absIntQR(dc-3))
					quer = dist != 2
				}
				if q.Escuro(r, c) != quer {
					t.Fatalf("v%d localizador (%d,%d) em (%d,%d) = %v, esperado %v", q.Versao, r0, c0, r, c, q.Escuro(r, c), quer)
				}
			}
		}
	}
	checarLoc(0, 0)
	checarLoc(0, tam-7)
	checarLoc(tam-7, 0)

	// 2. Temporização e módulo escuro fixo.
	for i := 8; i < tam-8; i++ {
		if q.Escuro(6, i) != (i%2 == 0) || q.Escuro(i, 6) != (i%2 == 0) {
			t.Fatalf("v%d temporização falhou em %d", q.Versao, i)
		}
	}
	if !q.Escuro(tam-8, 8) {
		t.Fatalf("v%d módulo escuro fixo ausente", q.Versao)
	}

	// 3. Confere as duas cópias dos 15 bits de formato.
	lerBit := func(r, c int) int {
		if q.Escuro(r, c) {
			return 1
		}
		return 0
	}
	fmt1 := 0
	for i := 0; i <= 5; i++ {
		fmt1 = (fmt1 << 1) | lerBit(8, i)
	}
	fmt1 = (fmt1 << 1) | lerBit(8, 7)
	fmt1 = (fmt1 << 1) | lerBit(8, 8)
	fmt1 = (fmt1 << 1) | lerBit(7, 8)
	for i := 5; i >= 0; i-- {
		fmt1 = (fmt1 << 1) | lerBit(i, 8)
	}
	fmt2 := 0
	for i := 0; i < 7; i++ {
		fmt2 = (fmt2 << 1) | lerBit(tam-1-i, 8)
	}
	for i := 0; i < 8; i++ {
		fmt2 = (fmt2 << 1) | lerBit(8, tam-8+i)
	}
	if fmt1 != fmt2 {
		t.Fatalf("v%d cópias de formato divergem: 0x%04X vs 0x%04X", q.Versao, fmt1, fmt2)
	}
	desmasc := fmt1 ^ 0x5412
	ecLevel := (desmasc >> 13) & 3
	masc := (desmasc >> 10) & 7
	if ecLevel != 0 {
		t.Fatalf("v%d nível EC = %d, esperado 0 (M)", q.Versao, ecLevel)
	}
	if masc != q.Mascara || qrBitsFormato(masc) != fmt1 {
		t.Fatalf("v%d formato BCH inválido: 0x%04X (máscara %d)", q.Versao, fmt1, masc)
	}

	// 4. Confere as duas cópias da informação de versão (V >= 7).
	if q.Versao >= 7 {
		v1, v2 := 0, 0
		for i := 0; i < 18; i++ {
			a := tam - 11 + i%3
			b := i / 3
			v1 |= lerBit(a, b) << i
			v2 |= lerBit(b, a) << i
		}
		if v1 != v2 || v1 != qrBitsVersao(q.Versao) {
			t.Fatalf("v%d bits de versão inválidos: 0x%05X / 0x%05X (esperado 0x%05X)", q.Versao, v1, v2, qrBitsVersao(q.Versao))
		}
	}

	// 5. Reconstrói máscara de áreas reservadas e lê o fluxo desmascarado.
	base := make([]bool, tam*tam)
	res := make([]bool, tam*tam)
	qrDesenharFuncoes(base, res, tam, spec)
	copia := append([]bool(nil), q.modulos...)
	qrAplicarMascara(copia, res, tam, masc)

	var bits []byte
	subindo := true
	for dir := tam - 1; dir >= 1; dir -= 2 {
		if dir == 6 {
			dir = 5
		}
		for passo := 0; passo < tam; passo++ {
			r := passo
			if subindo {
				r = tam - 1 - passo
			}
			for dx := 0; dx < 2; dx++ {
				c := dir - dx
				if res[r*tam+c] {
					continue
				}
				if copia[r*tam+c] {
					bits = append(bits, 1)
				} else {
					bits = append(bits, 0)
				}
			}
		}
		subindo = !subindo
	}

	totalBlocos := spec.blocos1 + spec.blocos2
	totalCW := spec.totalDados + totalBlocos*spec.ecPorBloco
	if len(bits) != totalCW*8+spec.bitsSobra {
		t.Fatalf("v%d total de bits %d, esperado %d", q.Versao, len(bits), totalCW*8+spec.bitsSobra)
	}
	cw := make([]byte, totalCW)
	for i := 0; i < totalCW; i++ {
		var b byte
		for j := 0; j < 8; j++ {
			b = (b << 1) | bits[i*8+j]
		}
		cw[i] = b
	}

	// 6. Desintercala blocos de dados e EC e verifica síndrome Reed-Solomon = 0 em todas as raízes α^0..α^(ec-1).
	blocosDados := make([][]byte, totalBlocos)
	blocosEC := make([][]byte, totalBlocos)
	for i := 0; i < spec.blocos1; i++ {
		blocosDados[i] = make([]byte, spec.dadosBloco1)
		blocosEC[i] = make([]byte, spec.ecPorBloco)
	}
	for i := 0; i < spec.blocos2; i++ {
		blocosDados[spec.blocos1+i] = make([]byte, spec.dadosBloco2)
		blocosEC[spec.blocos1+i] = make([]byte, spec.ecPorBloco)
	}
	maxDados := max(spec.dadosBloco1, spec.dadosBloco2)
	pos := 0
	for i := 0; i < maxDados; i++ {
		for b := 0; b < totalBlocos; b++ {
			if i < len(blocosDados[b]) {
				blocosDados[b][i] = cw[pos]
				pos++
			}
		}
	}
	for i := 0; i < spec.ecPorBloco; i++ {
		for b := 0; b < totalBlocos; b++ {
			blocosEC[b][i] = cw[pos]
			pos++
		}
	}
	for b := 0; b < totalBlocos; b++ {
		palavra := append(append([]byte(nil), blocosDados[b]...), blocosEC[b]...)
		var raiz byte = 1
		for j := 0; j < spec.ecPorBloco; j++ {
			var sindrome byte
			for _, coef := range palavra {
				sindrome = qrGFMul(sindrome, raiz) ^ coef
			}
			if sindrome != 0 {
				t.Fatalf("v%d bloco %d síndrome[%d] = 0x%02X (esperado 0)", q.Versao, b, j, sindrome)
			}
			raiz = qrGFMul(raiz, 2)
		}
	}

	// 7. Concatena dados e decodifica modo Byte.
	var dataBits []byte
	for _, bloco := range blocosDados {
		for _, by := range bloco {
			for k := 7; k >= 0; k-- {
				dataBits = append(dataBits, (by>>k)&1)
			}
		}
	}
	lerInt := func(ini, n int) int {
		v := 0
		for i := 0; i < n; i++ {
			v = (v << 1) | int(dataBits[ini+i])
		}
		return v
	}
	if modo := lerInt(0, 4); modo != 0x4 {
		t.Fatalf("v%d modo = %d, esperado 4 (Byte)", q.Versao, modo)
	}
	bitsTam := 8
	if q.Versao >= 10 {
		bitsTam = 16
	}
	nBytes := lerInt(4, bitsTam)
	out := make([]byte, nBytes)
	off := 4 + bitsTam
	for i := 0; i < nBytes; i++ {
		out[i] = byte(lerInt(off+i*8, 8))
	}
	return string(out)
}

func TestQRRoundTripTodasAsVersoesEOTPAuth(t *testing.T) {
	segredo, err := GerarSegredoTOTP()
	if err != nil {
		t.Fatal(err)
	}
	uriTOTP := URITOTP("Vale dos Ecos", "Aventureiro16Chr", segredo)

	casos := []struct {
		nome     string
		conteudo string
		versao   int
	}{
		{"v1_min", "a", 1},
		{"v1_max", strings.Repeat("A", 14), 1},
		{"v2_max", strings.Repeat("B", 26), 2},
		{"v3_max", strings.Repeat("C", 42), 3},
		{"v4_max", strings.Repeat("D", 62), 4},
		{"v5_max", strings.Repeat("E", 84), 5},
		{"v6_max", strings.Repeat("F", 106), 6},
		{"v7_max", strings.Repeat("G", 122), 7},
		{"v8_otpauth", uriTOTP, 8},
		{"v8_max", strings.Repeat("H", 152), 8},
		{"v9_max", strings.Repeat("I", 180), 9},
		{"v10_max", strings.Repeat("J", 213), 10},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			qr, err := CodificarQR(c.conteudo)
			if err != nil {
				t.Fatalf("CodificarQR(%s): %v", c.nome, err)
			}
			if c.nome != "v8_otpauth" && qr.Versao != c.versao {
				t.Fatalf("versão = %d, esperado %d", qr.Versao, c.versao)
			}
			dec := decodificarQRTeste(t, qr)
			if dec != c.conteudo {
				t.Fatalf("decodificado difere do original:\ngot:  %q\nwant: %q", dec, c.conteudo)
			}
		})
	}
}

func TestQRSVGEDataURIEErros(t *testing.T) {
	if _, err := CodificarQR(""); !errors.Is(err, ErrQRConteudoInvalido) {
		t.Fatalf("vazio deveria falhar com ErrQRConteudoInvalido, veio %v", err)
	}
	if _, err := CodificarQR(strings.Repeat("x", 214)); !errors.Is(err, ErrQRConteudoInvalido) {
		t.Fatalf("214 bytes deveria falhar com ErrQRConteudoInvalido, veio %v", err)
	}

	uri := URITOTP("Vale dos Ecos", "Liana", "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP")
	svg, err := GerarQRSVG(uri)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(svg, `<svg xmlns="http://www.w3.org/2000/svg"`) || !strings.HasSuffix(svg, `</svg>`) {
		t.Fatalf("SVG inválido: %s", svg[:min(len(svg), 80)])
	}
	if !strings.Contains(svg, `fill="#ffffff"`) || !strings.Contains(svg, `fill="#000000"`) {
		t.Fatalf("SVG sem fundo/módulos esperados")
	}

	dataURI, err := GerarQRDataURI(uri)
	if err != nil {
		t.Fatal(err)
	}
	const pref = "data:image/svg+xml;base64,"
	if !strings.HasPrefix(dataURI, pref) {
		t.Fatalf("DataURI sem prefixo esperado: %q", dataURI[:min(len(dataURI), 40)])
	}
	bruto, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(dataURI, pref))
	if err != nil || string(bruto) != svg {
		t.Fatalf("DataURI não decodificou para o mesmo SVG: err=%v", err)
	}
}
