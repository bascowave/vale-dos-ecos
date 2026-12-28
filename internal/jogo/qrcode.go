// qrcode.go — gerador local de QR Code ISO/IEC 18004 (modo byte, correção M, versões 1..10) em Go stdlib pura.
// Usado na ativação do autenticador TOTP sem depender de serviços externos nem relaxar a CSP (img-src 'self' data: blob:).

package jogo

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrQRConteudoInvalido indica conteúdo vazio ou acima da capacidade suportada (213 bytes).
var ErrQRConteudoInvalido = errors.New("qrcode: conteúdo vazio ou grande demais")

// QRCode representa uma matriz quadrada de módulos escuros (true) e claros (false).
type QRCode struct {
	Versao  int
	Tamanho int
	Mascara int
	modulos []bool
}

// Escuro informa se o módulo (linha, coluna) está preenchido.
func (q *QRCode) Escuro(linha, coluna int) bool {
	if q == nil || linha < 0 || coluna < 0 || linha >= q.Tamanho || coluna >= q.Tamanho {
		return false
	}
	return q.modulos[linha*q.Tamanho+coluna]
}

// SVG devolve um SVG vetorial compacto com margem silenciosa de 4 módulos (especificação ISO/IEC 18004).
func (q *QRCode) SVG() string {
	if q == nil || q.Tamanho <= 0 {
		return ""
	}
	const margem = 4
	total := q.Tamanho + 2*margem
	var sb strings.Builder
	sb.Grow(q.Tamanho * q.Tamanho * 4)
	sb.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 `)
	sb.WriteString(strconv.Itoa(total))
	sb.WriteByte(' ')
	sb.WriteString(strconv.Itoa(total))
	sb.WriteString(`" width="240" height="240" shape-rendering="crispEdges"><rect width="100%" height="100%" fill="#ffffff"/><path fill="#000000" d="`)
	for y := 0; y < q.Tamanho; y++ {
		x := 0
		for x < q.Tamanho {
			if !q.Escuro(y, x) {
				x++
				continue
			}
			ini := x
			for x < q.Tamanho && q.Escuro(y, x) {
				x++
			}
			larg := x - ini
			sb.WriteByte('M')
			sb.WriteString(strconv.Itoa(ini + margem))
			sb.WriteByte(' ')
			sb.WriteString(strconv.Itoa(y + margem))
			sb.WriteByte('h')
			sb.WriteString(strconv.Itoa(larg))
			sb.WriteString("v1h-")
			sb.WriteString(strconv.Itoa(larg))
			sb.WriteByte('z')
		}
	}
	sb.WriteString(`"/></svg>`)
	return sb.String()
}

// DataURI devolve o QR Code em data:image/svg+xml;base64,... pronto para <img src>.
func (q *QRCode) DataURI() string {
	svg := q.SVG()
	if svg == "" {
		return ""
	}
	return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg))
}

// GerarQRSVG gera o SVG local de um QR Code (nível M) para o texto informado.
func GerarQRSVG(texto string) (string, error) {
	qr, err := CodificarQR(texto)
	if err != nil {
		return "", err
	}
	return qr.SVG(), nil
}

// GerarQRDataURI gera o data URI SVG local de um QR Code (nível M) para o texto informado.
func GerarQRDataURI(texto string) (string, error) {
	qr, err := CodificarQR(texto)
	if err != nil {
		return "", err
	}
	return qr.DataURI(), nil
}

// Parâmetros ISO/IEC 18004 para nível de correção M (15%), versões 1..10.
type qrSpecM struct {
	versao      int
	capBytes    int // capacidade em modo Byte
	totalDados  int // total de codewords de dados
	ecPorBloco  int // codewords de correção por bloco
	blocos1     int // quantidade de blocos do grupo 1
	dadosBloco1 int // codewords de dados por bloco do grupo 1
	blocos2     int // quantidade de blocos do grupo 2
	dadosBloco2 int // codewords de dados por bloco do grupo 2
	bitsSobra   int // bits de sobra ao final do fluxo
	alinhamento []int
}

var qrSpecsM = []qrSpecM{
	{1, 14, 16, 10, 1, 16, 0, 0, 0, nil},
	{2, 26, 28, 16, 1, 28, 0, 0, 7, []int{6, 18}},
	{3, 42, 44, 26, 1, 44, 0, 0, 7, []int{6, 22}},
	{4, 62, 64, 18, 2, 32, 0, 0, 7, []int{6, 26}},
	{5, 84, 86, 24, 2, 43, 0, 0, 7, []int{6, 30}},
	{6, 106, 108, 16, 4, 27, 0, 0, 7, []int{6, 34}},
	{7, 122, 124, 18, 4, 31, 0, 0, 0, []int{6, 22, 38}},
	{8, 152, 154, 22, 2, 38, 2, 39, 0, []int{6, 24, 42}},
	{9, 180, 182, 22, 3, 36, 2, 37, 0, []int{6, 26, 46}},
	{10, 213, 216, 26, 4, 43, 1, 44, 0, []int{6, 28, 50}},
}

// CodificarQR gera um QR Code ISO/IEC 18004 (modo Byte, correção M, versões 1..10).
func CodificarQR(texto string) (*QRCode, error) {
	dados := []byte(texto)
	if len(dados) == 0 {
		return nil, ErrQRConteudoInvalido
	}
	var spec *qrSpecM
	for i := range qrSpecsM {
		if len(dados) <= qrSpecsM[i].capBytes {
			spec = &qrSpecsM[i]
			break
		}
	}
	if spec == nil {
		return nil, fmt.Errorf("%w (%d bytes)", ErrQRConteudoInvalido, len(dados))
	}

	codewords := qrMontarCodewords(dados, spec)
	fluxo := qrIntercalar(codewords, spec)
	tamanho := 17 + 4*spec.versao

	base := make([]bool, tamanho*tamanho)
	reservado := make([]bool, tamanho*tamanho)
	qrDesenharFuncoes(base, reservado, tamanho, spec)
	qrPreencherDados(base, reservado, tamanho, fluxo)

	melhorMasc := 0
	melhorPenalidade := -1
	var melhorMatriz []bool

	for masc := 0; masc < 8; masc++ {
		cand := make([]bool, len(base))
		copy(cand, base)
		qrAplicarMascara(cand, reservado, tamanho, masc)
		qrEscreverFormato(cand, tamanho, masc)
		pen := qrPenalidade(cand, tamanho)
		if melhorPenalidade < 0 || pen < melhorPenalidade {
			melhorPenalidade = pen
			melhorMasc = masc
			melhorMatriz = cand
		}
	}

	return &QRCode{
		Versao:  spec.versao,
		Tamanho: tamanho,
		Mascara: melhorMasc,
		modulos: melhorMatriz,
	}, nil
}

func qrMontarCodewords(dados []byte, spec *qrSpecM) []byte {
	var bits []byte
	addBits := func(val, n int) {
		for i := n - 1; i >= 0; i-- {
			bits = append(bits, byte((val>>i)&1))
		}
	}

	// Indicador de modo Byte (0100).
	addBits(0x4, 4)
	// Indicador de comprimento: 8 bits nas versões 1..9, 16 bits na versão 10.
	bitsTam := 8
	if spec.versao >= 10 {
		bitsTam = 16
	}
	addBits(len(dados), bitsTam)
	for _, b := range dados {
		addBits(int(b), 8)
	}

	totalBits := spec.totalDados * 8
	// Terminador (até 4 zeros).
	term := totalBits - len(bits)
	if term > 4 {
		term = 4
	}
	addBits(0, term)
	// Alinha ao limite de byte.
	if rem := len(bits) % 8; rem != 0 {
		addBits(0, 8-rem)
	}

	out := make([]byte, 0, spec.totalDados)
	for i := 0; i < len(bits); i += 8 {
		var b byte
		for j := 0; j < 8; j++ {
			b = (b << 1) | bits[i+j]
		}
		out = append(out, b)
	}
	pad := [2]byte{0xEC, 0x11}
	for i := 0; len(out) < spec.totalDados; i++ {
		out = append(out, pad[i&1])
	}
	return out
}

func qrIntercalar(dados []byte, spec *qrSpecM) []byte {
	totalBlocos := spec.blocos1 + spec.blocos2
	blocosDados := make([][]byte, 0, totalBlocos)
	blocosEC := make([][]byte, 0, totalBlocos)
	gen := qrPolinomioGerador(spec.ecPorBloco)

	pos := 0
	maxDados := spec.dadosBloco1
	for i := 0; i < spec.blocos1; i++ {
		bloco := dados[pos : pos+spec.dadosBloco1]
		pos += spec.dadosBloco1
		blocosDados = append(blocosDados, bloco)
		blocosEC = append(blocosEC, qrReedSolomon(bloco, gen))
	}
	for i := 0; i < spec.blocos2; i++ {
		bloco := dados[pos : pos+spec.dadosBloco2]
		pos += spec.dadosBloco2
		if spec.dadosBloco2 > maxDados {
			maxDados = spec.dadosBloco2
		}
		blocosDados = append(blocosDados, bloco)
		blocosEC = append(blocosEC, qrReedSolomon(bloco, gen))
	}

	totalBytes := spec.totalDados + totalBlocos*spec.ecPorBloco
	bits := make([]byte, 0, totalBytes*8+spec.bitsSobra)
	emitByte := func(b byte) {
		for i := 7; i >= 0; i-- {
			bits = append(bits, (b>>i)&1)
		}
	}
	for i := 0; i < maxDados; i++ {
		for _, bloco := range blocosDados {
			if i < len(bloco) {
				emitByte(bloco[i])
			}
		}
	}
	for i := 0; i < spec.ecPorBloco; i++ {
		for _, ec := range blocosEC {
			emitByte(ec[i])
		}
	}
	for i := 0; i < spec.bitsSobra; i++ {
		bits = append(bits, 0)
	}
	return bits
}

func qrGFMul(a, b byte) byte {
	var r byte
	for i := 0; i < 8; i++ {
		if b&1 != 0 {
			r ^= a
		}
		hi := a & 0x80
		a <<= 1
		if hi != 0 {
			a ^= 0x1d // polinômio primitivo x^8 + x^4 + x^3 + x^2 + 1 (0x11d)
		}
		b >>= 1
	}
	return r
}

func qrPolinomioGerador(grau int) []byte {
	g := []byte{1}
	var raiz byte = 1
	for i := 0; i < grau; i++ {
		prox := make([]byte, len(g)+1)
		for j := range g {
			prox[j] ^= g[j]
			prox[j+1] ^= qrGFMul(g[j], raiz)
		}
		g = prox
		raiz = qrGFMul(raiz, 2)
	}
	return g
}

func qrReedSolomon(dados, gen []byte) []byte {
	ecLen := len(gen) - 1
	rem := make([]byte, ecLen)
	for _, d := range dados {
		fator := d ^ rem[0]
		copy(rem, rem[1:])
		rem[ecLen-1] = 0
		for j := 0; j < ecLen; j++ {
			rem[j] ^= qrGFMul(gen[j+1], fator)
		}
	}
	return rem
}

func qrDesenharFuncoes(mod, res []bool, tam int, spec *qrSpecM) {
	set := func(r, c int, escuro bool) {
		if r < 0 || c < 0 || r >= tam || c >= tam {
			return
		}
		idx := r*tam + c
		mod[idx] = escuro
		res[idx] = true
	}

	// Três padrões localizadores (7x7) + separadores brancos de 1 módulo.
	desenharLocalizador := func(r0, c0 int) {
		for dr := -1; dr <= 7; dr++ {
			for dc := -1; dc <= 7; dc++ {
				r, c := r0+dr, c0+dc
				if r < 0 || c < 0 || r >= tam || c >= tam {
					continue
				}
				escuro := false
				if dr >= 0 && dr <= 6 && dc >= 0 && dc <= 6 {
					dist := max(absIntQR(dr-3), absIntQR(dc-3))
					escuro = dist != 2
				}
				set(r, c, escuro)
			}
		}
	}
	desenharLocalizador(0, 0)
	desenharLocalizador(0, tam-7)
	desenharLocalizador(tam-7, 0)

	// Padrões de temporização (linha 6 e coluna 6).
	for i := 8; i < tam-8; i++ {
		esc := i%2 == 0
		set(6, i, esc)
		set(i, 6, esc)
	}

	// Padrões de alinhamento (5x5), pulando sobreposição com os 3 localizadores.
	for _, ar := range spec.alinhamento {
		for _, ac := range spec.alinhamento {
			if (ar < 9 && ac < 9) || (ar < 9 && ac >= tam-8) || (ar >= tam-8 && ac < 9) {
				continue
			}
			for dr := -2; dr <= 2; dr++ {
				for dc := -2; dc <= 2; dc++ {
					dist := max(absIntQR(dr), absIntQR(dc))
					set(ar+dr, ac+dc, dist != 1)
				}
			}
		}
	}

	// Reserva os módulos de informação de formato (ambas as cópias) e grava o módulo escuro fixo.
	for i := 0; i <= 8; i++ {
		if i != 6 {
			res[8*tam+i] = true
			res[i*tam+8] = true
		}
	}
	for i := tam - 8; i < tam; i++ {
		res[8*tam+i] = true
		res[i*tam+8] = true
	}
	set(tam-8, 8, true)

	// Informação de versão (18 bits BCH(18,6)) para versões >= 7.
	if spec.versao >= 7 {
		vBits := qrBitsVersao(spec.versao)
		for i := 0; i < 18; i++ {
			esc := (vBits>>i)&1 != 0
			a := tam - 11 + i%3
			b := i / 3
			set(a, b, esc)
			set(b, a, esc)
		}
	}
}

func qrPreencherDados(mod, res []bool, tam int, fluxo []byte) {
	bitIdx := 0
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
				idx := r*tam + c
				if res[idx] {
					continue
				}
				if bitIdx < len(fluxo) {
					mod[idx] = fluxo[bitIdx] == 1
					bitIdx++
				}
			}
		}
		subindo = !subindo
	}
}

func qrAplicarMascara(mod, res []bool, tam, masc int) {
	for r := 0; r < tam; r++ {
		for c := 0; c < tam; c++ {
			idx := r*tam + c
			if res[idx] {
				continue
			}
			var inv bool
			switch masc {
			case 0:
				inv = (r+c)%2 == 0
			case 1:
				inv = r%2 == 0
			case 2:
				inv = c%3 == 0
			case 3:
				inv = (r+c)%3 == 0
			case 4:
				inv = (r/2+c/3)%2 == 0
			case 5:
				inv = (r*c)%2+(r*c)%3 == 0
			case 6:
				inv = ((r*c)%2+(r*c)%3)%2 == 0
			case 7:
				inv = ((r+c)%2+(r*c)%3)%2 == 0
			}
			if inv {
				mod[idx] = !mod[idx]
			}
		}
	}
}

// qrBitsFormato calcula os 15 bits de formato BCH(15,5) mascarados com 0x5412 para nível M (00).
func qrBitsFormato(masc int) int {
	// Nível M na ISO/IEC 18004 Tabela 12 = 00.
	dados := (0 << 3) | (masc & 7)
	rem := dados << 10
	for i := 14; i >= 10; i-- {
		if (rem>>i)&1 != 0 {
			rem ^= 0x537 << (i - 10)
		}
	}
	return ((dados << 10) | rem) ^ 0x5412
}

// qrBitsVersao calcula os 18 bits de versão BCH(18,6) para versões >= 7.
func qrBitsVersao(versao int) int {
	rem := versao << 12
	for i := 17; i >= 12; i-- {
		if (rem>>i)&1 != 0 {
			rem ^= 0x1F25 << (i - 12)
		}
	}
	return (versao << 12) | rem
}

func qrEscreverFormato(mod []bool, tam, masc int) {
	bits := qrBitsFormato(masc)
	bit := func(pos int) bool { return (bits>>pos)&1 != 0 }

	// Cópia 1 ao redor do localizador superior esquerdo (bits 14..0).
	for i := 0; i <= 5; i++ {
		mod[8*tam+i] = bit(14 - i)
	}
	mod[8*tam+7] = bit(8)
	mod[8*tam+8] = bit(7)
	mod[7*tam+8] = bit(6)
	for i := 0; i <= 5; i++ {
		mod[(5-i)*tam+8] = bit(5 - i)
	}

	// Cópia 2 no localizador inferior esquerdo (14..8) e superior direito (7..0).
	for i := 0; i < 7; i++ {
		mod[(tam-1-i)*tam+8] = bit(14 - i)
	}
	for i := 0; i < 8; i++ {
		mod[8*tam+(tam-8+i)] = bit(7 - i)
	}
}

// qrPenalidade implementa as 4 regras de avaliação de máscara da ISO/IEC 18004.
func qrPenalidade(mod []bool, tam int) int {
	pen := 0

	// Regra 1: 5+ módulos consecutivos da mesma cor em linhas ou colunas.
	for r := 0; r < tam; r++ {
		runL, corL := 0, false
		runC, corC := 0, false
		for c := 0; c < tam; c++ {
			vL := mod[r*tam+c]
			if c == 0 || vL != corL {
				if runL >= 5 {
					pen += 3 + (runL - 5)
				}
				corL = vL
				runL = 1
			} else {
				runL++
			}
			vC := mod[c*tam+r]
			if c == 0 || vC != corC {
				if runC >= 5 {
					pen += 3 + (runC - 5)
				}
				corC = vC
				runC = 1
			} else {
				runC++
			}
		}
		if runL >= 5 {
			pen += 3 + (runL - 5)
		}
		if runC >= 5 {
			pen += 3 + (runC - 5)
		}
	}

	// Regra 2: blocos 2x2 da mesma cor.
	for r := 0; r < tam-1; r++ {
		for c := 0; c < tam-1; c++ {
			v := mod[r*tam+c]
			if v == mod[r*tam+c+1] && v == mod[(r+1)*tam+c] && v == mod[(r+1)*tam+c+1] {
				pen += 3
			}
		}
	}

	// Regra 3: padrões semelhantes ao localizador (10111010000 ou 00001011101).
	padrao := func(get func(i int) bool) {
		for i := 0; i <= tam-11; i++ {
			a := get(i) && !get(i+1) && get(i+2) && get(i+3) && get(i+4) && !get(i+5) && get(i+6) && !get(i+7) && !get(i+8) && !get(i+9) && !get(i+10)
			b := !get(i) && !get(i+1) && !get(i+2) && !get(i+3) && get(i+4) && !get(i+5) && get(i+6) && get(i+7) && get(i+8) && !get(i+9) && get(i+10)
			if a || b {
				pen += 40
			}
		}
	}
	for r := 0; r < tam; r++ {
		row := r
		padrao(func(i int) bool { return mod[row*tam+i] })
		padrao(func(i int) bool { return mod[i*tam+row] })
	}

	// Regra 4: proporção de módulos escuros longe de 50%.
	escuros := 0
	for _, v := range mod {
		if v {
			escuros++
		}
	}
	total := tam * tam
	k := absIntQR(escuros*20-total*10) / total
	pen += k * 10
	return pen
}

func absIntQR(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
