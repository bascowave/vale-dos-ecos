package jogo

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

func TestFendaDoSinoEFundicaoVelhaNoMapa(t *testing.T) {
	m := NewMapa()

	// 1. Terreno T.Fenda (14) presente em volta da Fenda do Sino (166, 162) com lagoas minerais internas.
	if T.Fenda != 14 {
		t.Fatalf("T.Fenda esperado 14, veio %d", T.Fenda)
	}
	if bloqueiaChao(T.Fenda) {
		t.Fatal("T.Fenda não deve bloquear caminhada")
	}
	var fenda, fundicao *Lugar
	for i := range LUGARES {
		switch LUGARES[i].ID {
		case "fenda":
			fenda = &LUGARES[i]
		case "fundicao_velha":
			fundicao = &LUGARES[i]
		}
	}
	if fenda == nil || fenda.X != 166 || fenda.Y != 162 || fenda.Raio != 18 || fenda.Nivel != "40-50" {
		t.Fatalf("Fenda do Sino inesperada: %+v", fenda)
	}
	if fundicao == nil || !fundicao.Vilarejo || fundicao.X != 168 || fundicao.Y != 122 || fundicao.Raio != 6 || fundicao.Quem != "Belchior" {
		t.Fatalf("Fundição Velha inesperada: %+v", fundicao)
	}
	if !m.Seguro(fundicao.X, fundicao.Y) {
		t.Fatal("Fundição Velha deveria ser zona segura")
	}
	if m.Seguro(fenda.X, fenda.Y) {
		t.Fatal("Fenda do Sino não pode ser zona segura")
	}

	tilesFenda, tilesAguaFenda := 0, 0
	for y := fenda.Y - fenda.Raio; y <= fenda.Y+fenda.Raio; y++ {
		for x := fenda.X - fenda.Raio; x <= fenda.X+fenda.Raio; x++ {
			if !m.Dentro(x, y) || math.Hypot(float64(x-fenda.X), float64(y-fenda.Y)) > float64(fenda.Raio) {
				continue
			}
			switch m.Chao[m.I(x, y)] {
			case T.Fenda:
				tilesFenda++
			case T.Agua:
				tilesAguaFenda++
			}
		}
	}
	if tilesFenda < 500 {
		t.Fatalf("poucas casas de terreno fenda: %d", tilesFenda)
	}
	if tilesAguaFenda < 25 {
		t.Fatalf("lagoa mineral ausente ou pequena na Fenda: %d casas de água", tilesAguaFenda)
	}

	// 2. Estruturas de Fundição Velha (quadro e Belchior) e alcançabilidade por A*.
	var temQuadro, temBelchior bool
	for _, e := range m.Estruturas {
		if e.ID == "e_quadro_fundicao_velha" && e.Quadro == "fundicao_velha" {
			temQuadro = true
		}
		if e.ID == "e_encarregado_fundicao_velha" && e.Nome == "Belchior" && e.Quadro == "fundicao_velha" {
			temBelchior = true
		}
	}
	if !temQuadro || !temBelchior {
		t.Fatalf("estruturas de Fundição Velha incompletas: quadro=%v belchior=%v", temQuadro, temBelchior)
	}
	if m.Caminho(m.Nascimento.X, m.Nascimento.Y, fenda.X, fenda.Y, 2) == nil {
		t.Fatal("Fenda do Sino inalcançável por A* a partir da vila")
	}
	if m.Caminho(m.Nascimento.X, m.Nascimento.Y, fundicao.X, fundicao.Y, 2) == nil {
		t.Fatal("Fundição Velha inalcançável por A* a partir da vila")
	}

	// 3. Recursos Tier 5 na borda segura (dist > 13 do centro) e todos alcançáveis.
	esperadosRec := map[string]int{"arvore_sino": 16, "ecolita": 13, "cardume_eco": 8, "flor_eco": 16}
	achadosRec := map[string]int{}
	for _, r := range m.Recursos {
		if _, ok := esperadosRec[r.Tipo]; !ok {
			continue
		}
		achadosRec[r.Tipo]++
		d := math.Hypot(float64(r.X-fenda.X), float64(r.Y-fenda.Y))
		if d <= 13 {
			t.Errorf("recurso %s em (%d,%d) está dentro da área central (dist=%.2f <= 13)", r.Tipo, r.X, r.Y, d)
		}
		if m.Caminho(m.Nascimento.X, m.Nascimento.Y, r.X, r.Y, 1) == nil {
			t.Errorf("recurso %s em (%d,%d) inalcançável por A*", r.Tipo, r.X, r.Y)
		}
	}
	for tipo, want := range esperadosRec {
		if achadosRec[tipo] != want {
			t.Errorf("recurso %s: got %d, want %d", tipo, achadosRec[tipo], want)
		}
	}

	// 4. Criaturas da Fenda (7 Cães-de-cinza, 6 Colossos do Sino, 1 Eco do Sino), todas alcançáveis
	// e Cães-de-cinza dentro do raio de invocação do Eco do Sino (cheb < COLEIRA-1).
	var eco PontoCriatura
	var caes, colossos []PontoCriatura
	for _, c := range m.Criaturas {
		switch c.Tipo {
		case "cao_cinza":
			caes = append(caes, c)
		case "colosso_sino":
			colossos = append(colossos, c)
		case "eco_sino":
			eco = c
		default:
			continue
		}
		if m.Caminho(m.Nascimento.X, m.Nascimento.Y, c.X, c.Y, 1) == nil {
			t.Errorf("criatura %s em (%d,%d) inalcançável por A*", c.Tipo, c.X, c.Y)
		}
	}
	if len(caes) != 7 || len(colossos) != 6 || eco.Tipo != "eco_sino" {
		t.Fatalf("povoamento da Fenda inesperado: cao_cinza=%d colosso_sino=%d eco_sino=%+v", len(caes), len(colossos), eco)
	}
	noAlcanceInvoca := 0
	for _, c := range caes {
		if maxInt(absInt(c.X-eco.X), absInt(c.Y-eco.Y)) < COLEIRA-1 {
			noAlcanceInvoca++
		}
	}
	if noAlcanceInvoca < 6 {
		t.Fatalf("poucos Cães-de-cinza no alcance de invocação do Eco do Sino: %d/7", noAlcanceInvoca)
	}
}

func TestTier5EcolitaConteudoReceitasEElixir(t *testing.T) {
	// Ralo de ouro das 6 peças Ecolita (4 ferramentas + Lâmina + Cota) = 69.000 ouro.
	pecas := []struct {
		id      string
		slot    Slot
		nivel   int
		taxa    int
		rapidez float64
		atk     int
		def     int
	}{
		{"machado_eco", SlotMachado, 39, 9000, 0.62, 0, 0},
		{"picareta_eco", SlotPicareta, 39, 9000, 0.62, 0, 0},
		{"vara_eco", SlotVara, 39, 9000, 0.62, 0, 0},
		{"foice_eco", SlotFoice, 39, 9000, 0.62, 0, 0},
		{"espada_eco", SlotArma, 41, 15000, 0, 58, 0},
		{"cota_eco", SlotArmadura, 42, 18000, 0, 0, 44},
	}
	somaTaxas := 0
	for _, p := range pecas {
		it, ok := ITENS[p.id]
		if !ok {
			t.Fatalf("item %s ausente", p.id)
		}
		if it.Slot != p.slot || it.Nivel != p.nivel || it.Rapidez != p.rapidez || it.Ataque != p.atk || it.Defesa != p.def {
			t.Errorf("%s atributos inesperados: %+v", p.id, it)
		}
		rec, ok := RECEITAS[p.id]
		if !ok || rec.Ouro != p.taxa {
			t.Errorf("%s receita inesperada: ok=%v %+v", p.id, ok, rec)
		}
		somaTaxas += rec.Ouro
	}
	if somaTaxas != 69_000 {
		t.Fatalf("soma das taxas Tier 5 esperada 69000, veio %d", somaTaxas)
	}
	if trof := ITENS["badalo_sino"]; trof.Tipo != "trofeu" || trof.Preco != 5000 {
		t.Fatalf("badalo_sino inesperado: %+v", trof)
	}
	if pe := ITENS["peixe_eco_assado"]; pe.Cura != 240 || pe.Antidoto {
		t.Fatalf("peixe_eco_assado inesperado: %+v", pe)
	}
	if el := ITENS["elixir_eco"]; el.Cura != 400 || !el.Antidoto {
		t.Fatalf("elixir_eco inesperado: %+v", el)
	}

	// Elixir do Eco cura 400 e corta veneno em combate real.
	w := novoMundo(t)
	p := w.jogador("Alquimista")
	p.D.XP[PericiaCombate] = XpDoNivel(50) // 440 vida máx
	p.D.Vida = 20
	p.Veneno = &VenenoAtivo{Dano: 5, Restam: 10, Em: w.mundo.Agora + 1000, De: "aranha"}
	p.D.Mochila["elixir_eco"] = 1
	if r := w.mundo.Comer(p, "elixir_eco"); !r.Ok {
		t.Fatalf("comer elixir_eco falhou: %+v", r)
	}
	if p.D.Vida != 420 || p.Veneno != nil {
		t.Fatalf("elixir_eco deveria curar 400 e cortar veneno: vida=%v veneno=%+v", p.D.Vida, p.Veneno)
	}
}

func TestEcoDoSinoMecanicasFalasInvocacoesEFuria(t *testing.T) {
	cDef := CRIATURAS["eco_sino"]
	if !cDef.Chefe || cDef.Nivel != 48 || cDef.Vida != 28000 || cDef.Ataque != 108 || cDef.Defesa != 32 || cDef.XP != 52000 || cDef.Renasce != 1_200_000 {
		t.Fatalf("definição de eco_sino diverge da especificação: %+v", cDef)
	}
	if cDef.Furia == nil || cDef.Furia.Apos != 220_000 || cDef.Furia.Forca != 2.5 {
		t.Fatalf("fúria de eco_sino inesperada: %+v", cDef.Furia)
	}
	if cDef.Invoca == nil || cDef.Invoca.Tipo != "cao_cinza" || cDef.Invoca.Quantos != 3 || len(cDef.Invoca.Em) != 3 {
		t.Fatalf("invocação de eco_sino inesperada: %+v", cDef.Invoca)
	}
	if cDef.Falas == nil || cDef.Falas.Inicio != "O sino partiu. O som, não." || cDef.Falas.Furia != "SETENTA NOITES! O FOGO NÃO APAGA!" || cDef.Falas.Queda != "Silêncio... enfim, silêncio." {
		t.Fatalf("falas de eco_sino inesperadas: %+v", cDef.Falas)
	}

	// Verifica na simulação: fala de início, 3 invocações (75%/50%/25%) com Cão-de-cinza, fúria aos 220s e fala de queda.
	w := novoMundo(t)
	eco := acharCriatura(w.mundo, "eco_sino")
	if eco == nil {
		t.Fatal("eco_sino não encontrado no mapa")
	}
	p := w.jogador("Sentinela")
	p.D.XP[PericiaCombate] = XpDoNivel(50)
	p.D.Vida = float64(w.mundo.VidaMaxima(p))
	p.D.Equipado = map[Slot]string{SlotArma: "espada_eco", SlotArmadura: "cota_eco"}
	porEntidade(w.mundo, p, eco.X+1, eco.Y)

	falasVistas := map[string]bool{}
	avancarColetandoFalas := func(seg float64) {
		fim := w.mundo.Agora + int64(seg*1000)
		for w.mundo.Agora < fim {
			w.mundo.Tick(w.mundo.Agora + TICK)
			for _, ef := range w.mundo.Efeitos {
				if ef.F["k"] == "fala" && ef.F["i"] == eco.ID {
					if s, ok := ef.F["s"].(string); ok {
						falasVistas[s] = true
					}
				}
			}
			w.mundo.Efeitos = nil
		}
	}

	// Inicia luta
	w.mundo.Mirar(p, eco.ID)
	avancarColetandoFalas(2)
	if !falasVistas[cDef.Falas.Inicio] {
		t.Fatalf("fala de início não saiu: %v", falasVistas)
	}

	// Dispara os 3 marcos de invocação (75%, 50%, 25%) e verifica chamada de Cães-de-cinza.
	for i, frac := range []float64{0.74, 0.49, 0.24} {
		p.D.Vida = float64(w.mundo.VidaMaxima(p))
		eco.Vida = eco.VidaMax * frac
		avancarColetandoFalas(0.5)
		if eco.Invocou != i+1 {
			t.Fatalf("marco %d (%.0f%%): Invocou=%d, want %d", i+1, frac*100, eco.Invocou, i+1)
		}
		if !falasVistas[cDef.Falas.Ajuda[i]] {
			t.Fatalf("fala de ajuda %d ausente: %v", i+1, falasVistas)
		}
	}
	caesAtivos := 0
	for _, c := range w.mundo.Criaturas {
		if c.Tipo == "cao_cinza" && c.Alvo != nil {
			caesAtivos++
		}
	}
	if caesAtivos < 3 {
		t.Fatalf("esperava ao menos 3 Cães-de-cinza invocados em combate, vieram %d", caesAtivos)
	}

	// Fúria aos 220s (avança 2s para concluir eventual pancada em aviso antes de manhas rodar)
	eco.LutaDesde = w.mundo.Agora - 221_000
	p.D.Vida = float64(w.mundo.VidaMaxima(p))
	avancarColetandoFalas(2.0)
	if !eco.Furioso || !falasVistas[cDef.Falas.Furia] {
		t.Fatalf("fúria aos 220s falhou: furioso=%v falas=%v", eco.Furioso, falasVistas)
	}

	// Queda
	eco.Vida = 1
	p.D.Vida = float64(w.mundo.VidaMaxima(p))
	w.mundo.Mirar(p, eco.ID)
	avancarColetandoFalas(3)
	if eco.RenasceEm == 0 || !falasVistas[cDef.Falas.Queda] {
		t.Fatalf("queda de eco_sino falhou: renasce=%d falas=%v", eco.RenasceEm, falasVistas)
	}
}

// simularLutaEcoSino monta um grupo de `n` jogadores Nv 46 em Ecolita (Lâmina + Cota)
// na arena da Fenda do Sino e executa a luta real no laço Tick do servidor.
func simularLutaEcoSino(t *testing.T, n int, seed uint32) (venceu, enfureceu bool, segundos float64, mortes int, vidaRestante float64) {
	t.Helper()
	w := novoMundo(t, seed)
	eco := acharCriatura(w.mundo, "eco_sino")
	if eco == nil {
		t.Fatal("eco_sino não encontrado")
	}
	// Silencia colossos externos para medir a luta limpa contra o chefe + Cães-de-cinza invocados.
	for _, c := range w.mundo.Criaturas {
		if c.Tipo != "eco_sino" && c.Tipo != "cao_cinza" {
			c.RenasceEm = w.mundo.Agora + 99_000_000
		}
	}

	// Posições livres ao redor do chefe para começar o combate simultaneamente.
	vagas := make([][2]int, 0, n)
	for r := 1; r <= 4 && len(vagas) < n; r++ {
		for dy := -r; dy <= r && len(vagas) < n; dy++ {
			for dx := -r; dx <= r && len(vagas) < n; dx++ {
				if dx == 0 && dy == 0 {
					continue
				}
				x, y := eco.X+dx, eco.Y+dy
				if w.mundo.Mapa.Livre(x, y) {
					vagas = append(vagas, [2]int{x, y})
				}
			}
		}
	}
	if len(vagas) < n {
		t.Fatalf("poucas vagas ao redor do Eco do Sino: %d < %d", len(vagas), n)
	}

	time := make([]*Jogador, 0, n)
	for i := 0; i < n; i++ {
		p := w.jogador(fmt.Sprintf("Eco%d", i+1))
		p.D.XP[PericiaCombate] = XpDoNivel(46)
		p.D.Vida = float64(w.mundo.VidaMaxima(p))
		p.D.Equipado = map[Slot]string{SlotArma: "espada_eco", SlotArmadura: "cota_eco"}
		p.D.Mochila = map[string]int{"peixe_eco_assado": 15, "elixir_eco": 5}
		p.D.Instintos.CurarAbaixo = 60
		p.D.Instintos.FugirAbaixo = 20
		p.D.Instintos.Esquivar = true
		porEntidade(w.mundo, p, vagas[i][0], vagas[i][1])
		time = append(time, p)
	}
	if n > 1 {
		for _, m := range time[1:] {
			if r := w.mundo.Grupos.Convidar(time[0], m.D.Nome); !r.Ok {
				t.Fatalf("convidar %s: %s", m.D.Nome, r.Erro)
			}
			if r := w.mundo.Grupos.Responder(m, true, time[0].D.Nome); !r.Ok {
				t.Fatalf("aceitar %s: %s", m.D.Nome, r.Erro)
			}
		}
	}

	// Todos iniciam plano de caçar o Eco do Sino; em grupo, ficam na arena e esquivam das pancadas.
	for _, p := range time {
		r := w.mundo.IniciarPlano(p, plano([]Passo{
			{Acao: "cacar", Alvo: ptrStr("eco_sino"), Quantidade: ptrInt(1)},
		}), "agente")
		if !r.Ok {
			t.Fatalf("iniciar plano %s: %s", p.D.Nome, r.Erro)
		}
	}

	// Simula até 360 s: se o chefe cair, vitória; se todos morrerem na arena (voltarem à vila), derrota.
	ini := w.mundo.Agora
	fim := ini + 360_000
	for w.mundo.Agora < fim {
		w.mundo.Tick(w.mundo.Agora + TICK)
		w.mundo.Efeitos = nil
		if eco.Furioso {
			enfureceu = true
		}
		if eco.RenasceEm != 0 {
			venceu = true
			break
		}
		// Se todos já caíram pelo menos uma vez e ninguém está mais na Fenda lutando, a tentativa fracassou.
		ativosNaArena := 0
		for _, p := range time {
			if p.RenasceEm == 0 && maxInt(absInt(p.X-eco.X), absInt(p.Y-eco.Y)) <= 16 && p.Balanco.Mortes == 0 {
				ativosNaArena++
			}
		}
		if ativosNaArena == 0 {
			break
		}
	}
	segundos = float64(w.mundo.Agora-ini) / 1000
	vidaRestante = eco.Vida
	for _, p := range time {
		mortes += p.Balanco.Mortes
		_ = strings.TrimSpace(p.D.Nome)
	}
	return
}

func TestEcoDoSinoCalibracaoCombate(t *testing.T) {
	// 1, 2 e 3 jogadores Nv 46 em Ecolita perdem (3 jogadores estouram a fúria aos 220s).
	for _, n := range []int{1, 2, 3} {
		venceu, enfureceu, seg, mortes, vida := simularLutaEcoSino(t, n, 17+uint32(n))
		t.Logf("grupo=%d: venceu=%v enfureceu=%v seg=%.1f mortes=%d vidaChefe=%.0f", n, venceu, enfureceu, seg, mortes, vida)
		if venceu {
			t.Errorf("grupo de %d jogador(es) Nv 46 em Ecolita não deveria vencer o Eco do Sino (caiu em %.1fs, furioso=%v)", n, seg, enfureceu)
		}
		if n == 3 && !enfureceu {
			t.Errorf("grupo de 3 jogadores deveria chegar à fúria de 220s do Eco do Sino antes de falhar (seg=%.1f)", seg)
		}
	}

	// 4 e 5 jogadores Nv 46 em Ecolita vencem antes da fúria aos 220s.
	for _, n := range []int{4, 5} {
		venceu, enfureceu, seg, mortes, vida := simularLutaEcoSino(t, n, 17+uint32(n))
		t.Logf("grupo=%d: venceu=%v enfureceu=%v seg=%.1f mortes=%d vidaChefe=%.0f", n, venceu, enfureceu, seg, mortes, vida)
		if !venceu {
			t.Errorf("grupo de %d jogadores Nv 46 em Ecolita deveria vencer o Eco do Sino (seg=%.1f, furioso=%v, mortes=%d, vidaRest=%.0f)", n, seg, enfureceu, mortes, vida)
		}
		if enfureceu {
			t.Errorf("grupo de %d jogadores deveria derrubar o Eco do Sino antes da fúria aos 220s (levou %.1fs)", n, seg)
		}
	}
}
