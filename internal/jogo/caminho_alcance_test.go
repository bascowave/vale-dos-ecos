package jogo

import "testing"

// alcancaDe é a referência sem A*: busca em largura com as mesmas regras de passo e de perigo.
func alcancaDe(mp *Mapa, ax, ay int, perigo []uint8) []bool {
	visto := make([]bool, mp.Lado*mp.Lado)
	ini := mp.I(ax, ay)
	proibe := len(perigo) > ini && perigo[ini] == 0
	visto[ini] = true
	fila := []int{ini}
	for len(fila) > 0 {
		k := fila[0]
		fila = fila[1:]
		x, y := k%mp.Lado, k/mp.Lado
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if (dx == 0 && dy == 0) || !mp.PodePasso(x, y, dx, dy) {
					continue
				}
				q := mp.I(x+dx, y+dy)
				if visto[q] || (proibe && perigo[q] != 0) {
					continue
				}
				visto[q] = true
				fila = append(fila, q)
			}
		}
	}
	return visto
}

func conferirRota(t *testing.T, mp *Mapa, alcanca []bool, perigo []uint8, bx, by, dist int) {
	t.Helper()
	ax, ay := mp.Nascimento.X, mp.Nascimento.Y
	existe := false
	for y := by - dist; y <= by+dist; y++ {
		for x := bx - dist; x <= bx+dist; x++ {
			if mp.Dentro(x, y) && alcanca[mp.I(x, y)] {
				existe = true
			}
		}
	}
	achou := mp.CaminhoComPerigo(ax, ay, bx, by, dist, perigo, perigo != nil) != nil
	if achou != existe {
		t.Fatalf("destino (%d,%d) a %d casas, guarda=%v: rota=%v, alcançável=%v", bx, by, dist, perigo != nil, achou, existe)
	}
}

func TestCaminhoNuncaRecusaDestinoAlcancavel(t *testing.T) {
	_, m := novoMundoOnda2(t, false)
	mp := m.Mapa
	ax, ay := mp.Nascimento.X, mp.Nascimento.Y
	for _, teto := range []int{0, 10, 20, 30, 40} {
		var perigo []uint8
		if teto > 0 {
			perigo = m.mascara(teto)
		}
		alcanca := alcancaDe(mp, ax, ay, perigo)
		for _, l := range LUGARES {
			conferirRota(t, mp, alcanca, perigo, l.X, l.Y, 3)
		}
		for y := 1; y < mp.Lado; y += 12 {
			for x := 1; x < mp.Lado; x += 12 {
				conferirRota(t, mp, alcanca, perigo, x, y, 1)
			}
		}
	}
}

func TestCaminhoDaVilaAosPicosERuinasComGuarda(t *testing.T) {
	_, m := novoMundoOnda2(t, false)
	mp := m.Mapa
	ax, ay := mp.Nascimento.X, mp.Nascimento.Y
	for nivel := 1; nivel <= 40; nivel++ {
		perigo := m.mascara(nivel)
		alcanca := alcancaDe(mp, ax, ay, perigo)
		for _, id := range []string{"picos", "ruinas"} {
			l := lugarPorID(id)
			conferirRota(t, mp, alcanca, perigo, l.X, l.Y, 3)
			if mp.Caminho(ax, ay, l.X, l.Y, 3) == nil {
				t.Fatalf("sem rota sem guarda até %s", id)
			}
		}
	}
}

// Um clique longe tem de pôr o personagem a andar.
func TestCliqueLongeAnda(t *testing.T) {
	b, m := novoMundoOnda2(t, false)
	p := criarJogadorOnda2(t, b, m, "Andarilho", 10)
	mp := m.Mapa
	alcanca := alcancaDe(mp, mp.Nascimento.X, mp.Nascimento.Y, nil)
	longe := func(cx, cy int) (int, int) {
		bx, by, melhor := 0, 0, 1<<30
		for y := 0; y < mp.Lado; y++ {
			for x := 0; x < mp.Lado; x++ {
				if d := absInt(x-cx) + absInt(y-cy); alcanca[mp.I(x, y)] && d < melhor {
					bx, by, melhor = x, y, d
				}
			}
		}
		return bx, by
	}
	fim := mp.Lado - 1
	for _, c := range [][2]int{{0, 0}, {fim, 0}, {0, fim}, {fim, fim}} {
		x, y := longe(c[0], c[1])
		p.X, p.Y, p.Rota = mp.Nascimento.X, mp.Nascimento.Y, nil
		m.IrPara(p, x, y)
		if len(p.Rota) == 0 {
			t.Fatalf("clique em (%d,%d) não gerou rota", x, y)
		}
	}
}
