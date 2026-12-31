package jogo

import (
	"math"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
)

func conquistasPrimeira() []*Conquista {
	var out []*Conquista
	for _, c := range CONQUISTAS {
		if c.Requer == "" {
			out = append(out, c)
		}
	}
	return out
}

func TestConquistasCatalogoTotais(t *testing.T) {
	primeira := conquistasPrimeira()
	if len(primeira) != 170 {
		t.Fatalf("esperava 170 conquistas, got %d", len(primeira))
	}
	porRar := map[Raridade]int{}
	porFam := map[Familia]int{}
	pontos := 0
	for _, c := range primeira {
		if c.Raridade != nil {
			porRar[*c.Raridade]++
		}
		porFam[c.Familia]++
		pontos += PontosDeConquista(c)
	}
	if porRar[RaridadeComum] != 54 || porRar[RaridadeRara] != 57 || porRar[RaridadeEpica] != 59 {
		t.Fatalf("raridades inesperadas: %+v", porRar)
	}
	esperadoFam := map[Familia]int{
		FamiliaColeta: 42, FamiliaCaca: 39, FamiliaChefes: 8, FamiliaOficio: 39,
		FamiliaPericias: 21, FamiliaContratos: 12, FamiliaExploracao: 3, FamiliaColecoes: 6,
	}
	for k, v := range esperadoFam {
		if porFam[k] != v {
			t.Fatalf("família %s: esperado %d, got %d", k, v, porFam[k])
		}
	}
	if len(porFam) != len(esperadoFam) {
		t.Fatalf("famílias extras: %+v", porFam)
	}
	if pontos != 8435 {
		t.Fatalf("pontos totais: esperado 8435, got %d", pontos)
	}
}

func TestConquistasIdsNomesEMetas(t *testing.T) {
	ids := map[string]bool{}
	nomes := map[string]bool{}
	reID := regexp.MustCompile(`^[a-z0-9_]+$`)
	prefixos := regexp.MustCompile(`^(coleta|abate|vitoria|de_pe|feito|lugar|regiao):`)
	for _, c := range CONQUISTAS {
		if ids[c.ID] {
			t.Fatalf("id duplicado: %s", c.ID)
		}
		ids[c.ID] = true
		if nomes[c.Nome] {
			t.Fatalf("nome duplicado: %s", c.Nome)
		}
		nomes[c.Nome] = true
		if !reID.MatchString(c.ID) {
			t.Fatalf("id inválido: %s", c.ID)
		}
		if len(c.Partes) == 0 {
			t.Fatalf("%s sem partes", c.ID)
		}
		ehEpica := c.Raridade != nil && *c.Raridade == RaridadeEpica
		if (c.Titulo != nil) != ehEpica {
			t.Fatalf("%s titulo=%v epica=%v", c.ID, c.Titulo, ehEpica)
		}
		for _, p := range c.Partes {
			if p.Meta <= 0 || len(p.Chaves) == 0 {
				t.Fatalf("%s parte inválida: %+v", c.ID, p)
			}
			for _, k := range p.Chaves {
				if prefixos.MatchString(k) {
					_, sufixo, _ := strings.Cut(k, ":")
					if RotuloConquista(k) == sufixo {
						t.Fatalf("%s: %s não existe no jogo", c.ID, k)
					}
				}
			}
		}
	}
	totalMissoes := 0
	for _, h := range Historias {
		totalMissoes += len(h.Missoes)
	}
	// a meta da primeira edição não muda; capítulo novo só precisa não deixá-la fora de alcance
	if m := POR_ID["capitulos_3"].Partes[0].Meta; m != 26 || m > totalMissoes {
		t.Fatalf("capitulos_3 meta=%d, total missoes=%d", POR_ID["capitulos_3"].Partes[0].Meta, totalMissoes)
	}
	if m := POR_ID["casa_3"].Partes[0].Meta; m != 8 || m > len(QUADROS) {
		t.Fatalf("casa_3 meta=%d, quadros=%d", POR_ID["casa_3"].Partes[0].Meta, len(QUADROS))
	}
}

func TestConquistasDegraus(t *testing.T) {
	for _, tabela := range []map[string]LinhaConquistaDef{COLETA, CACA, PRODUTOS} {
		for k, l := range tabela {
			a, b, c := l.Metas[0], l.Metas[1], l.Metas[2]
			if !(a < b && b < c) {
				t.Fatalf("%s: metas fora de ordem %v", k, l.Metas)
			}
			if b != 5*a || c != 20*a {
				t.Fatalf("%s: proporção inesperada %v", k, l.Metas)
			}
		}
	}
}

func TestConquistasCoberturaConteudo(t *testing.T) {
	chaves := map[string]bool{}
	for _, c := range conquistasPrimeira() {
		for _, p := range c.Partes {
			for _, k := range p.Chaves {
				chaves[k] = true
			}
		}
	}
	lugaresSet := map[string]bool{}
	regioesSet := map[string]bool{}
	for _, l := range LUGARES {
		lugaresSet[l.ID] = true
		if !l.Vilarejo && l.ID != "vila" {
			regioesSet[l.ID] = true
		}
	}
	for k := range DEPOIS_DA_1 {
		tipo, id, _ := strings.Cut(k, ":")
		_, recurso := RECURSOS[id]
		_, receita := RECEITAS[id]
		cri, criatura := CRIATURAS[id]
		valido := (tipo == "coleta" && recurso) ||
			(tipo == "feito" && receita) ||
			(tipo == "abate" && criatura && !cri.Chefe) ||
			(tipo == "vitoria" && criatura && cri.Chefe) ||
			(tipo == "lugar" && lugaresSet[id]) ||
			(tipo == "regiao" && regioesSet[id])
		if chaves[k] || !valido {
			t.Fatalf("DEPOIS_DA_1 com chave da primeira edição ou que não existe: %s", k)
		}
	}
	for k := range RECURSOS {
		if !chaves["coleta:"+k] && !DEPOIS_DA_1["coleta:"+k] {
			t.Fatalf("recurso sem meta: %s", k)
		}
	}
	for k, c := range CRIATURAS {
		pref := "abate:"
		if c.Chefe {
			pref = "vitoria:"
		}
		if !chaves[pref+k] && !DEPOIS_DA_1[pref+k] {
			t.Fatalf("criatura sem meta: %s", k)
		}
	}
	for k := range RECEITAS {
		if !chaves["feito:"+k] && !DEPOIS_DA_1["feito:"+k] {
			t.Fatalf("receita sem meta: %s", k)
		}
	}
	var livroFlat []string
	for _, l := range LIVRO {
		livroFlat = append(livroFlat, l...)
	}
	sort.Strings(livroFlat)
	recKeys := slices.DeleteFunc(OrdemReceitas(), func(k string) bool { return DEPOIS_DA_1["feito:"+k] })
	sort.Strings(recKeys)
	if !slices.Equal(livroFlat, recKeys) {
		t.Fatalf("LIVRO diverge de RECEITAS: %v vs %v", livroFlat, recKeys)
	}
	if len(LIVRO[0]) != 14 || len(LIVRO[1]) != 7 || len(LIVRO[2]) != 9 {
		t.Fatalf("tamanhos de LIVRO inesperados: %d/%d/%d", len(LIVRO[0]), len(LIVRO[1]), len(LIVRO[2]))
	}
	for _, k := range LIVRO[0] {
		if RECEITAS[k].Nivel > 13 {
			t.Fatalf("LIVRO[0] nivel>13: %s", k)
		}
	}
	for _, k := range LIVRO[1] {
		if RECEITAS[k].Nivel <= 13 || RECEITAS[k].Nivel > 23 {
			t.Fatalf("LIVRO[1] nivel fora (13,23]: %s", k)
		}
	}
	for _, k := range LIVRO[2] {
		if RECEITAS[k].Nivel <= 23 {
			t.Fatalf("LIVRO[2] nivel<=23: %s", k)
		}
	}
	for _, j := range JOGOS {
		for _, k := range j.Pecas {
			if _, ok := RECEITAS[k]; !ok || ITENS[k].Tipo != "equipamento" {
				t.Fatalf("peça inválida em jogo %s: %s", j.Nome, k)
			}
		}
	}
	if len(NIVEIS) != 6 {
		t.Fatalf("len(NIVEIS)=%d", len(NIVEIS))
	}
}

func TestConquistasLugaresRegioesEQuadrantes(t *testing.T) {
	lug1 := append([]string(nil), LUGARES_1...)
	sort.Strings(lug1)
	lugMapa := make([]string, 0, len(LUGARES))
	for _, l := range LUGARES {
		if !DEPOIS_DA_1["lugar:"+l.ID] {
			lugMapa = append(lugMapa, l.ID)
		}
	}
	sort.Strings(lugMapa)
	if len(LUGARES_1) != 20 || !slices.Equal(lug1, lugMapa) {
		t.Fatalf("LUGARES_1 diverge do mapa: %v vs %v", lug1, lugMapa)
	}
	reg1 := append([]string(nil), REGIOES_1...)
	sort.Strings(reg1)
	var regMapa []string
	for _, l := range LUGARES {
		if !l.Vilarejo && l.ID != "vila" && !DEPOIS_DA_1["regiao:"+l.ID] {
			regMapa = append(regMapa, l.ID)
		}
	}
	sort.Strings(regMapa)
	if !slices.Equal(reg1, regMapa) {
		t.Fatalf("REGIOES_1 diverge do mapa: %v vs %v", reg1, regMapa)
	}
	m := NewMapa()
	ini := m.I(m.Nascimento.X, m.Nascimento.Y)
	visitados := map[int]bool{ini: true}
	fila := []int{ini}
	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for len(fila) > 0 {
		k := fila[len(fila)-1]
		fila = fila[:len(fila)-1]
		x, y := k%m.Lado, k/m.Lado
		for _, d := range dirs {
			nx, ny := x+d[0], y+d[1]
			if m.Livre(nx, ny) {
				q := m.I(nx, ny)
				if !visitados[q] {
					visitados[q] = true
					fila = append(fila, q)
				}
			}
		}
	}
	quadrantes := map[int]bool{}
	for k := range visitados {
		x, y := k%m.Lado, k/m.Lado
		quadrantes[(y>>3)*1000+(x>>3)] = true
	}
	if len(quadrantes) < 390 {
		t.Fatalf("só %d quadrantes alcançáveis", len(quadrantes))
	}
	for _, r := range REGIOES_1 {
		var l Lugar
		for _, q := range LUGARES {
			if q.ID == r {
				l = q
				break
			}
		}
		achou := false
		for _, p := range m.Recursos {
			if math.Hypot(float64(p.X-l.X), float64(p.Y-l.Y)) <= float64(l.Raio) {
				achou = true
				break
			}
		}
		if !achou {
			for _, p := range m.Criaturas {
				if math.Hypot(float64(p.X-l.X), float64(p.Y-l.Y)) <= float64(l.Raio) {
					achou = true
					break
				}
			}
		}
		if !achou {
			t.Fatalf("%s não tem o que coletar nem caçar", r)
		}
	}
}

func TestConquistasEdicaoEFuturas(t *testing.T) {
	if sig := AssinaturaConquista(POR_ID["chefes_edicao_1"]); sig != "vitoria:guardiao>=1 & vitoria:soberano>=1" {
		t.Fatalf("assinatura inesperada: %s", sig)
	}
	type par struct {
		req Requisito
		rar string
	}
	esperado := []par{
		{ReqEventos, "comum"}, {ReqEventos, "rara"}, {ReqEventos, "epica"},
		{ReqEventos, "comum"}, {ReqEventos, "rara"}, {ReqEventos, "epica"},
		{ReqMasmorras, ""}, {ReqMasmorras, "rara"}, {ReqMasmorras, "rara"}, {ReqMasmorras, "epica"},
		{ReqMasmorras, ""}, {ReqMasmorras, "rara"}, {ReqMasmorras, "rara"}, {ReqMasmorras, "epica"},
		{ReqMasmorras, ""}, {ReqMasmorras, "rara"}, {ReqMasmorras, "rara"}, {ReqMasmorras, "epica"},
	}
	var got []par
	for _, c := range CONQUISTAS {
		if c.Requer == "" {
			continue
		}
		rar := ""
		if c.Raridade != nil {
			rar = string(*c.Raridade)
		}
		got = append(got, par{c.Requer, rar})
	}
	if !slices.Equal(got, esperado) {
		t.Fatalf("futuras inesperadas: %+v vs %+v", got, esperado)
	}
}

func TestConquistasModoDas(t *testing.T) {
	casos := []struct {
		p    Parcelas
		want ModoConquista
	}{
		{Parcelas{90, 10, 0, 0, 0}, ModoConqH},
		{Parcelas{89, 11, 0, 0, 0}, ModoConqX},
		{Parcelas{0, 100, 0, 0, 0}, ModoConqR},
		{Parcelas{5, 0, 95, 0, 0}, ModoConqA},
		{Parcelas{0, 0, 0, 5, 0}, ModoConqX},
		{Parcelas{50, 0, 0, 0, 50}, ModoConqS},
		{Parcelas{95, 0, 0, 0, 5}, ModoConqH},
		{Parcelas{0, 0, 0, 0, 0}, ModoConqS},
	}
	for _, tc := range casos {
		if got := ModoDas(tc.p); got != tc.want {
			t.Fatalf("ModoDas(%v) = %s, want %s", tc.p, got, tc.want)
		}
	}
}

func TestConquistasRanking(t *testing.T) {
	nomes := map[int64]string{1: "Ana", 2: "Bia", 3: "Caio", 4: "Davi"}
	d := func(c int64, id string, em int64, modo ModoConquista) Desbloqueio {
		return Desbloqueio{Conta: c, ID: id, Em: em, Modo: modo}
	}
	lista := []Desbloqueio{
		d(1, "coleta_pinheiro_1", 1, ModoConqH),
		d(1, "coleta_cobre_1", 1, ModoConqH),
		d(1, "caca_rato_1", 5, ModoConqR),
		d(2, "coleta_pinheiro_3", 2, ModoConqA),
		d(3, "caca_lobo_1", 9, ModoConqH),
		d(4, "caca_lobo_1", 9, ModoConqH),
		d(4, "masmorra_covil_raizes_tentativa", 1, ModoConqH),
		d(4, "conquista_de_outra_versao", 1, ModoConqH),
		d(99, "caca_lobo_1", 1, ModoConqH),
	}
	rk := ClassificarConquistas(lista, nomes, FiltroRankingConquistas{})
	if len(rk) != 4 || rk[0].Pos != 1 || rk[0].Nome != "Ana" || rk[0].Total != 3 || rk[0].Pontos != 30 ||
		rk[1].Pos != 2 || rk[1].Nome != "Bia" || rk[1].Total != 1 || rk[1].Pontos != 100 ||
		rk[2].Pos != 3 || rk[2].Nome != "Caio" || rk[3].Pos != 3 || rk[3].Nome != "Davi" {
		t.Fatalf("ranking total inesperado: %+v", rk)
	}
	rkPts := ClassificarConquistas(lista, nomes, FiltroRankingConquistas{Ordem: "pontos"})
	if rkPts[0].Nome != "Bia" || rkPts[1].Nome != "Ana" {
		t.Fatalf("ranking pontos inesperado: %+v", rkPts)
	}
	rkH := ClassificarConquistas(lista, nomes, FiltroRankingConquistas{Modo: ModoConqH})
	if rkH[0].Nome != "Ana" || rkH[0].Total != 2 || rkH[1].Nome != "Caio" || rkH[2].Nome != "Davi" {
		t.Fatalf("ranking modo h inesperado: %+v", rkH)
	}
	rkFam := ClassificarConquistas(lista, nomes, FiltroRankingConquistas{Familia: FamiliaCaca, Raridade: RaridadeComum})
	if len(rkFam) != 3 || rkFam[0].Nome != "Ana" {
		t.Fatalf("ranking familia/raridade inesperado: %+v", rkFam)
	}
	emp := ClassificarConquistas([]Desbloqueio{
		d(1, "caca_lobo_1", 9, ModoConqH),
		d(2, "caca_lobo_1", 3, ModoConqH),
	}, nomes, FiltroRankingConquistas{})
	if emp[0].Nome != "Bia" || emp[1].Nome != "Ana" {
		t.Fatalf("desempate por chegada falhou: %+v", emp)
	}
	if RARIDADES[RaridadeComum].Pontos != 10 || RARIDADES[RaridadeRara].Pontos != 35 || RARIDADES[RaridadeEpica].Pontos != 100 {
		t.Fatalf("pesos de raridade alterados: %+v", RARIDADES)
	}
}
