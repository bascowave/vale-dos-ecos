package jogo

import (
	"math"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestMapa192PreservaOriginalEExpandeLesteSul(t *testing.T) {
	m := NewMapa()
	if m.Lado != 192 || MAPA_LADO != 192 {
		t.Fatalf("esperado mapa 192×192, veio %d (MAPA_LADO=%d)", m.Lado, MAPA_LADO)
	}
	if GradeLado != 24 || GradeCelulas != 576 {
		t.Fatalf("grade espacial esperada 24×24 (576), veio %d×%d (%d)", GradeLado, GradeLado, GradeCelulas)
	}
	if m.Nascimento != (Ponto{X: 80, Y: 82}) {
		t.Fatalf("nascimento deslocado: %+v", m.Nascimento)
	}
	vila := m.LugarEm(80, 80)
	if vila == nil || vila.ID != "vila" || vila.X != 80 || vila.Y != 80 {
		t.Fatalf("Vila do Eco deslocada: %+v", vila)
	}

	// Todos os lugares existentes continuam alcançáveis por A* a partir de (80, 82).
	for _, l := range LUGARES {
		if m.Caminho(m.Nascimento.X, m.Nascimento.Y, l.X, l.Y, 3) == nil {
			t.Errorf("lugar %s (%d,%d) ficou inalcançável", l.ID, l.X, l.Y)
		}
	}

	// Os pontos da faixa expandida Leste/Sul (incluindo áreas futuras da Fenda do Sino e Fundição Velha)
	// são alcançáveis por A* sem bloqueios na fronteira antiga de 160.
	for _, alvo := range []Ponto{{168, 122}, {166, 162}, {172, 80}, {80, 172}} {
		if !m.Dentro(alvo.X, alvo.Y) {
			t.Fatalf("ponto expandido %+v fora do mapa", alvo)
		}
		if m.Caminho(m.Nascimento.X, m.Nascimento.Y, alvo.X, alvo.Y, 3) == nil {
			t.Errorf("ponto expandido %+v inalcançável a partir da vila", alvo)
		}
	}

	// Preservação da população original em 0..159 (453 recursos, 174 criaturas, 26 casas, 28 estruturas, 218 cenários)
	// e presença do campo aberto expandido (faixa 4, dist >= 88) em x >= 160 ou y >= 160.
	recOrig, recExp := 0, 0
	recFaixa4 := map[string]int{}
	for _, r := range m.Recursos {
		if r.X < mapaLadoOriginal && r.Y < mapaLadoOriginal {
			recOrig++
		} else {
			recExp++
			if math.Hypot(float64(r.X-80), float64(r.Y-80)) >= 88 {
				recFaixa4[r.Tipo]++
			}
		}
	}
	criaOrig, criaExp := 0, 0
	criaFaixa4 := map[string]int{}
	for _, c := range m.Criaturas {
		if c.X < mapaLadoOriginal && c.Y < mapaLadoOriginal {
			criaOrig++
		} else {
			criaExp++
			if math.Hypot(float64(c.X-80), float64(c.Y-80)) >= 88 {
				criaFaixa4[c.Tipo]++
			}
		}
	}
	// Preservação da população original em 0..159 (453 recursos e 174 criaturas intactos),
	// 29 casas (26 originais + 3 da Fundição Velha), 30 estruturas (28 + quadro/Belchior),
	// 234 cenários (218 + 4 da Fundição Velha + 12 da Fenda do Sino) e campo aberto expandido.
	if recOrig != 453 || criaOrig != 174 || len(m.Casas) != 29 || len(m.Estruturas) != 30 || len(m.Cenario) != 234 {
		t.Fatalf("quadrante original 0..159 ou contagem de estruturas alterados: recOrig=%d criaOrig=%d casas=%d estruturas=%d cenario=%d",
			recOrig, criaOrig, len(m.Casas), len(m.Estruturas), len(m.Cenario))
	}
	if criaExp < 20 || recExp < 28 {
		t.Fatalf("campo aberto expandido insuficiente: criaExp=%d recExp=%d", criaExp, recExp)
	}
	for _, tipo := range []string{"esqueleto", "rondante", "caranguejo"} {
		if criaFaixa4[tipo] == 0 {
			t.Errorf("criatura da 4ª faixa (%s) ausente no quadrante expandido", tipo)
		}
	}
	for _, tipo := range []string{"arvore_brasa", "prata_lua", "flor_noturna"} {
		if recFaixa4[tipo] == 0 {
			t.Errorf("recurso da 4ª faixa (%s) ausente no quadrante expandido", tipo)
		}
	}

	// Grade espacial 24×24 (Mundo e QuadroSnap) enxerga entidades além de 159.
	w := novoMundo(t)
	a := w.jogador("ExploradorA")
	b := w.jogador("ExploradorB")
	for _, pt := range []Ponto{{175, 175}, {180, 50}, {50, 180}} {
		porEntidade(w.mundo, a, pt.X, pt.Y)
		porEntidade(w.mundo, b, pt.X+2, pt.Y-1)
		viz := w.mundo.Vizinhos(pt.X, pt.Y, 5, 5)
		achou := false
		for _, e := range viz {
			if e.GetCorpo().ID == b.ID {
				achou = true
				break
			}
		}
		if !achou {
			t.Fatalf("Mundo.Vizinhos não encontrou %s em %+v", b.ID, pt)
		}
		var snap QuadroSnap
		w.mundo.CapturarQuadro(&snap)
		idxs := snap.VizinhosNoBuffer(pt.X, pt.Y, 5, 5, nil)
		achouSnap := false
		for _, idx := range idxs {
			if snap.Entidades[idx].ID == b.ID {
				achouSnap = true
				break
			}
		}
		if !achouSnap {
			t.Fatalf("QuadroSnap.VizinhosNoBuffer não encontrou %s em %+v", b.ID, pt)
		}
	}
}

func TestFeitosRemapeiaQuadrantes160Para192(t *testing.T) {
	// Monta um bitset hexadecimal 20×20 (100 nibbles) como salvo antes da expansão 192×192.
	const ladoAntigo = 20
	const nHexAntigo = 100
	nibbles := make([]byte, nHexAntigo)
	pontosAntigos := [][2]int{{0, 0}, {10, 10}, {19, 0}, {0, 19}, {19, 19}}
	for _, pt := range pontosAntigos {
		q := pt[1]*ladoAntigo + pt[0]
		nibbles[q>>2] |= 1 << (q & 3)
	}
	const hexChars = "0123456789abcdef"
	var sb strings.Builder
	for _, n := range nibbles {
		sb.WriteByte(hexChars[n&0x0f])
	}
	velho := sb.String()

	remapeado, mudou := remaparQuadrantes(velho, 24)
	if !mudou {
		t.Fatal("esperava remapeamento de 20×20 para 24×24")
	}
	if len(remapeado) != 144 {
		t.Fatalf("tamanho esperado 144 nibbles (24×24), veio %d", len(remapeado))
	}
	// Idempotente após remapear.
	if _, deNovo := remaparQuadrantes(remapeado, 24); deNovo {
		t.Fatal("remapeamento não deveria rodar uma segunda vez")
	}
	// Cada (qx, qy) original está no bit exato qy*24+qx, e nenhum outro bit foi ligado.
	esperados := map[int]bool{}
	for _, pt := range pontosAntigos {
		esperados[pt[1]*24+pt[0]] = true
	}
	for q := 0; q < 24*24; q++ {
		dig, _ := strconv.ParseInt(remapeado[q>>2:(q>>2)+1], 16, 64)
		ligado := int(dig)&(1<<(q&3)) != 0
		if ligado != esperados[q] {
			t.Fatalf("bit %d (%d,%d): ligado=%v, esperado=%v", q, q%24, q/24, ligado, esperados[q])
		}
	}

	// Integração no mundo com Feitos ativo: revisitar (80,80) -> (10,10) não duplica contagem;
	// pisar na faixa expandida (168,168) -> (21,21) soma 1.
	w := novoMundoFeitos(t, nil, 1, FaseMostrar, false)
	p := w.jogador("Cartografa")
	p.D.Feitos = IniciarFeitos(p.D, w.mundo.Agora)
	p.D.Feitos.Quadrantes = velho
	p.D.Feitos.N["quadrante"] = Contador{len(pontosAntigos), 0, 0, 0}
	w.mundo.Feitos.Entrou(p)
	if len(p.D.Feitos.Quadrantes) != 144 {
		t.Fatalf("Entrou deveria remapear Quadrantes para 144 nibbles, veio %d", len(p.D.Feitos.Quadrantes))
	}
	porEntidade(w.mundo, p, 80, 80)
	w.mundo.Feitos.Pisou(p)
	if got := totalContador(p.D.Feitos.N["quadrante"]); got != len(pontosAntigos) {
		t.Fatalf("revisitar quadrante antigo (10,10) não deveria somar: got=%d want=%d", got, len(pontosAntigos))
	}
	porEntidade(w.mundo, p, 168, 168)
	w.mundo.Feitos.Pisou(p)
	if got := totalContador(p.D.Feitos.N["quadrante"]); got != len(pontosAntigos)+1 {
		t.Fatalf("pisar em quadrante novo (21,21) deveria somar 1: got=%d want=%d", got, len(pontosAntigos)+1)
	}
}

func TestTetoNivel50PatenteERanking(t *testing.T) {
	if NIVEL_MAXIMO != 50 {
		t.Fatalf("NIVEL_MAXIMO esperado 50, veio %d", NIVEL_MAXIMO)
	}
	if got := xpDeSempre(50); got != 4_705_960 {
		t.Fatalf("xpDeSempre(50) esperado 4705960, veio %d", got)
	}
	if got := encarecer(xpDeSempre(50)); got != 7_044_360 {
		t.Fatalf("xp de fôlego no nível 50 esperado 7044360, veio %d", got)
	}
	if NivelDoXp(xpDeSempre(50)) != 50 || NivelDoXp(xpDeSempre(50)-1) != 49 {
		t.Fatalf("fronteira do nível 50 incorreta: %d / %d", NivelDoXp(xpDeSempre(50)-1), NivelDoXp(xpDeSempre(50)))
	}

	// Patentes: mantém Lenda do Vale em 240 e adiciona Voz do Vale em 300.
	if idx := PatenteDaSoma(240); idx < 0 || PATENTES[idx].Nome != "Lenda do Vale" {
		t.Fatalf("patente da soma 240: idx=%d", idx)
	}
	if idx := PatenteDaSoma(299); idx < 0 || PATENTES[idx].Nome != "Lenda do Vale" {
		t.Fatalf("patente da soma 299 deveria continuar Lenda do Vale: idx=%d", idx)
	}
	if idx := PatenteDaSoma(300); idx < 0 || PATENTES[idx].Nome != "Voz do Vale" {
		t.Fatalf("patente da soma 300 deveria ser Voz do Vale: idx=%d", idx)
	}

	// Vida máxima no nível 50, contratos e ranking até soma 300.
	arq := filepath.Join(t.TempDir(), "nivel50.db")
	w := novoMundoArquivo(t, arq, 1, 1_800_000_000_000, false)
	t.Cleanup(func() { _ = w.banco.Fechar() })
	p := w.jogador("Veterana50")
	for _, k := range ordemPericias {
		p.D.XP[Pericia(k)] = XpDoNivel(50)
	}
	if soma := SomaDosNiveis(p.D.XP); soma != 300 {
		t.Fatalf("soma dos níveis esperada 300, veio %d", soma)
	}
	if vida := w.mundo.VidaMaxima(p); vida != 440 {
		t.Fatalf("VidaMaxima no nível 50 esperada 440, veio %d", vida)
	}
	if pat := w.mundo.Patente(p.D); pat == nil || PATENTES[*pat].Nome != "Voz do Vale" {
		t.Fatalf("patente esperada Voz do Vale, veio %v", pat)
	}
	w.mundo.Contratos.Renovar(p)
	if len(p.D.Contratos) == 0 {
		t.Fatal("contratos não foram gerados no nível 50")
	}

	// Salva personagem e simula ranking_resumo legado com soma_niveis=240 (teto antigo 40).
	if err := w.banco.Salvar(p.D.ID, p.D); err != nil {
		t.Fatal(err)
	}
	if _, err := w.banco.exec(`UPDATE ranking_resumo SET soma_niveis = 240 WHERE conta = ?`, p.D.ID); err != nil {
		t.Fatal(err)
	}
	// UsarCurva(false) não converte a curva (n == 0), mas atualiza soma_niveis em ranking_resumo para 300.
	n, err := w.banco.UsarCurva(false)
	if err != nil || n != 0 {
		t.Fatalf("UsarCurva(false) retornou n=%d err=%v", n, err)
	}
	var somaSalva int
	if err := w.banco.queryRow(`SELECT soma_niveis FROM ranking_resumo WHERE conta = ?`, p.D.ID).Scan(&somaSalva); err != nil {
		t.Fatal(err)
	}
	if somaSalva != 300 {
		t.Fatalf("ranking_resumo.soma_niveis deveria ter sido atualizado para 300, veio %d", somaSalva)
	}
	concs, err := w.banco.ConcorrentesRapido()
	if err != nil {
		t.Fatal(err)
	}
	pos := Classificar(concs, "geral")
	if len(pos) != 1 || pos[0].Valor != 300 {
		t.Fatalf("ranking geral inesperado: %+v", pos)
	}
}

func TestAlforjes5E6Ate180Espacos(t *testing.T) {
	esperados := []int{150, 500, 1500, 4000, 10000, 25000}
	if len(PRECO_ALFORJES) != len(esperados) {
		t.Fatalf("PRECO_ALFORJES len=%d, want %d (%v)", len(PRECO_ALFORJES), len(esperados), PRECO_ALFORJES)
	}
	totalOuro := int64(0)
	for i, preco := range esperados {
		if PRECO_ALFORJES[i] != preco {
			t.Fatalf("alforje %d: preço %d, want %d", i+1, PRECO_ALFORJES[i], preco)
		}
		totalOuro += int64(preco)
	}
	if totalOuro != 41_150 {
		t.Fatalf("soma dos 6 alforjes esperada 41150, veio %d", totalOuro)
	}

	w := novoMundo(t)
	p := w.jogador("Mercador")
	w.mundo.Conectar(p)
	p.D.Ouro = totalOuro + 100

	for i, preco := range esperados {
		if c := w.mundo.PrecoAlforje(p); c == nil || *c != preco {
			t.Fatalf("antes do alforje %d: preço %v, want %d", i+1, c, preco)
		}
		r := w.mundo.IniciarPlano(p, plano([]Passo{{Acao: "ampliar_mochila"}}), "agente")
		if !r.Ok {
			t.Fatalf("alforje %d recusado: %s", i+1, r.Erro)
		}
		w.avancar(40, func() bool { return p.D.Plano == nil })
		espEsperado := ESPACOS_MOCHILA + (i+1)*ESPACOS_POR_ALFORJE
		if got := w.mundo.Capacidade(p); got != espEsperado {
			t.Fatalf("após alforje %d: capacidade %d, want %d", i+1, got, espEsperado)
		}
	}
	if p.D.Ouro != 100 {
		t.Fatalf("ouro restante esperado 100, veio %d", p.D.Ouro)
	}
	if w.mundo.Capacidade(p) != 180 {
		t.Fatalf("capacidade máxima esperada 180, veio %d", w.mundo.Capacidade(p))
	}
	if w.mundo.PrecoAlforje(p) != nil {
		t.Fatalf("após 6º alforje PrecoAlforje deveria ser nil, veio %d", *w.mundo.PrecoAlforje(p))
	}
	// Tentar um 7º alforje falha com aviso de mochila no máximo.
	p.D.Ouro = 100_000
	w.mundo.IniciarPlano(p, plano([]Passo{{Acao: "ampliar_mochila"}}), "agente")
	w.avancar(20, func() bool { return p.D.Plano == nil })
	if w.mundo.Capacidade(p) != 180 {
		t.Fatalf("capacidade passou de 180: %d", w.mundo.Capacidade(p))
	}
}
