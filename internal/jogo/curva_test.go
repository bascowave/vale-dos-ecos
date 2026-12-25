package jogo

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// comCurva liga a curva do fôlego só durante o teste.
func comCurva(t *testing.T) {
	curva.Store(CURVA_DO_FOLEGO)
	t.Cleanup(func() { curva.Store(CURVA_DE_SEMPRE) })
}

func TestCurvaCustoDosNiveis(t *testing.T) {
	comCurva(t)
	for n := 1; n < NIVEL_MAXIMO; n++ {
		antes, agora := xpDeSempre(n+1)-xpDeSempre(n), XpDoNivel(n+1)-XpDoNivel(n)
		if n < NIVEL_DO_CUSTO {
			exigir(t, agora == antes, n, antes, agora)
		} else {
			exigir(t, 2*agora == 3*antes, n, antes, agora)
		}
	}
	exigir(t, XpDoNivel(40) == 3_544_560, XpDoNivel(40))
}

func TestCurvaConverteSemMudarDeNivel(t *testing.T) {
	nivelEm := func(c int32, xp int) int { curva.Store(c); return NivelDoXp(xp) }
	t.Cleanup(func() { curva.Store(CURVA_DE_SEMPRE) })
	conferir := func(xp int) {
		novo := encarecer(xp)
		if a, b := nivelEm(CURVA_DE_SEMPRE, xp), nivelEm(CURVA_DO_FOLEGO, novo); a != b {
			t.Fatalf("%d de experiência: nível %d virou %d", xp, a, b)
		}
		if v := baratear(novo); v != xp {
			t.Fatalf("ida e volta: %d virou %d", xp, v)
		}
	}
	for n := 1; n <= NIVEL_MAXIMO; n++ {
		for d := -3; d <= 3; d++ {
			if xp := xpDeSempre(n) + d; xp >= 0 {
				conferir(xp)
			}
		}
	}
	for xp := 0; xp < 5_000_000; xp += 977 {
		conferir(xp)
	}
	// o que foi ganho já na curva nova também não perde nível se o fôlego for desligado
	for n := 2; n <= NIVEL_MAXIMO; n++ {
		for d := -3; d <= 3; d++ {
			xp := encarecer(xpDeSempre(n)) + d
			exigir(t, nivelEm(CURVA_DO_FOLEGO, xp) == nivelEm(CURVA_DE_SEMPRE, baratear(xp)), n, d)
		}
	}
}

func TestCurvaConverteOBancoUmaVezEVolta(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "curva.db")
	t.Cleanup(func() { curva.Store(CURVA_DE_SEMPRE) })
	w := novoMundoArquivo(t, arq, 5, 1_800_000_000_000, false)
	p, novato := w.jogador("Antiga"), w.jogador("Novato")
	xp := xpDeSempre(23) + 5000
	p.D.XP[PericiaCombate], p.D.XP[PericiaPesca] = xp, 700
	p.D.XpModo = XpPorModo{"h": {PericiaCombate: xp / 2, PericiaPesca: 700}, "a": {PericiaCombate: xp - xp/2}}
	p.D.Ouro = 9_007_199_254_740_990
	for _, j := range []*Jogador{p, novato} {
		exigir(t, w.banco.Salvar(j.D.ID, j.D) == nil)
	}
	id := p.D.ID
	// um campo de outra versão e uma ficha quebrada: nada disso pode se perder nem impedir a partida
	if _, err := w.banco.exec(`UPDATE personagens SET dados = json_set(dados, '$.doFuturo', 'a<b') WHERE id = ?`, id); err != nil {
		t.Fatal(err)
	}
	quebrada, _, err := w.banco.CriarConta("Quebrada", "senha-de-teste")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.banco.exec(`INSERT INTO personagens (id, dados, salvo) VALUES (?, '{ruim', 0)`, quebrada); err != nil {
		t.Fatal(err)
	}
	ler := func() (d DadosPersonagem, texto string) {
		t.Helper()
		if err := w.banco.queryRow(`SELECT dados FROM personagens WHERE id = ?`, id).Scan(&texto); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(texto), &d); err != nil {
			t.Fatal(err)
		}
		return d, texto
	}
	usar := func(folego bool, espera int) {
		t.Helper()
		if n, err := w.banco.UsarCurva(folego); err != nil || n != espera {
			t.Fatalf("UsarCurva(%v) mudou %d fichas, esperado %d: %v", folego, n, espera, err)
		}
	}
	usar(false, 0)
	usar(true, 2)
	usar(true, 0) // reiniciar não converte de novo
	d, texto := ler()
	exigir(t, d.XP[PericiaCombate] == encarecer(xp) && NivelDoXp(d.XP[PericiaCombate]) == 23, d.XP)
	exigir(t, d.XP[PericiaPesca] == 700 && d.XpModo["h"][PericiaPesca] == 700, "abaixo do nível 10 nada muda")
	exigir(t, d.Ouro == p.D.Ouro, "ouro", d.Ouro)
	var solto map[string]any
	exigir(t, json.Unmarshal([]byte(texto), &solto) == nil && solto["doFuturo"] == "a<b", "campo desconhecido")
	if sobra := d.XP[PericiaCombate] - d.XpModo["h"][PericiaCombate] - d.XpModo["a"][PericiaCombate]; sobra < -1 || sobra > 1 {
		t.Fatalf("a parte de cada modo mudou: sobra %d", sobra)
	}

	// Pelo jogo: entra no mesmo nível, ganha, salva e reinicia sem converter outra vez.
	m := NewMundo(w.banco, &OpcoesMundo{Agora: 1_800_000_000_000, Folego: true})
	j := m.Entrar(id)
	exigir(t, m.Nivel(j, PericiaCombate) == 23, m.Nivel(j, PericiaCombate))
	m.GanharXp(j, PericiaCombate, 1000)
	exigir(t, w.banco.Salvar(id, j.D) == nil)
	usar(true, 0)
	d, _ = ler()
	exigir(t, d.XP[PericiaCombate] == encarecer(xp)+1000, d.XP)

	usar(false, 2)
	d, texto = ler()
	exigir(t, d.XP[PericiaCombate] >= xp+666 && d.XP[PericiaCombate] <= xp+667 && NivelDoXp(d.XP[PericiaCombate]) == 23, d.XP)
	exigir(t, strings.Contains(texto, `"curva":0`))
	_ = w.banco.Fechar()
}

func TestCurvaFichaNovaOuRestauradaEntraCerta(t *testing.T) {
	a := novoMundo(t)
	velho := a.jogador("Restaurado")
	velho.D.XP[PericiaCombate] = xpDeSempre(30)
	exigir(t, a.banco.Salvar(velho.D.ID, velho.D) == nil)
	delete(a.mundo.Jogadores, velho.D.ID)
	comCurva(t)
	// ficha antiga que chegou depois da conversão, por exemplo de uma cópia
	j := a.mundo.Entrar(velho.D.ID)
	exigir(t, j.D.Curva == CURVA_DO_FOLEGO && a.mundo.Nivel(j, PericiaCombate) == 30, j.D.Curva, a.mundo.Nivel(j, PericiaCombate))
	novo := a.jogador("Recente")
	exigir(t, novo.D.Curva == CURVA_DO_FOLEGO, "ficha nova sem a marca seria convertida de novo")
	a.mundo.GanharXp(novo, PericiaCombate, XpDoNivel(15))
	exigir(t, a.mundo.Nivel(novo, PericiaCombate) == 15)
}
