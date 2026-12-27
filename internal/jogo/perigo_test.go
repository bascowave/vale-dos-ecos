package jogo

// Porte de test/perigo.test.ts (casos principais de combate, veneno, desgaste).

import (
	"math"
	"strings"
	"testing"
)

type dueloCena struct {
	*ambiente
	p *Jogador
	c *CriaturaViva
}

func dueloCriatura(t *testing.T, tipo string, nivel int, dist ...int) dueloCena {
	t.Helper()
	d := 1
	if len(dist) > 0 {
		d = dist[0]
	}
	w := novoMundo(t)
	p := w.jogador("Ana")
	var c *CriaturaViva
	for _, q := range w.mundo.Criaturas {
		if q.Tipo == tipo {
			c = q
			break
		}
	}
	if c == nil {
		t.Fatalf("criatura %q não existe", tipo)
	}
	c.LivreEm = 0
	w.mundo.Conectar(p)
	p.D.XP[PericiaCombate] = XpDoNivel(nivel)
	p.D.Vida = float64(w.mundo.VidaMaxima(p))
	for _, o := range w.mundo.Criaturas {
		if o != c {
			o.RenasceEm = w.mundo.Agora + 9_000_000
		}
	}
	vagas := [][2]int{{d, 0}, {-d, 0}, {0, d}, {0, -d}}
	var vaga [2]int
	achou := false
	for _, v := range vagas {
		if w.mundo.Mapa.Livre(c.X+v[0], c.Y+v[1]) && w.mundo.Mapa.LinhaLivre(c.X, c.Y, c.X+v[0], c.Y+v[1]) {
			vaga = v
			achou = true
			break
		}
	}
	if !achou {
		t.Fatalf("sem vaga ao lado de %s", tipo)
	}
	porEntidade(w.mundo, p, c.X+vaga[0], c.Y+vaga[1])
	return dueloCena{ambiente: w, p: p, c: c}
}

func TestPerigoVeneno(t *testing.T) {
	d := dueloCriatura(t, "aranha", 9)
	d.c.RenasceEm = d.mundo.Agora + 9_000_000
	d.p.Veneno = &VenenoAtivo{Dano: 3, Restam: 5, Em: d.mundo.Agora, De: "aranha"}
	antes := d.p.D.Vida
	d.avancar(6, func() bool { return d.p.Veneno == nil })
	if d.p.Veneno != nil {
		t.Fatal("veneno deveria acabar")
	}
	if int(antes-d.p.D.Vida) != 15 {
		t.Fatalf("dano do veneno: %v", antes-d.p.D.Vida)
	}

	// A poção corta o veneno.
	d.p.Veneno = &VenenoAtivo{Dano: 3, Restam: 50, Em: d.mundo.Agora + 1000, De: "aranha"}
	d.p.D.Mochila = map[string]int{"pocao_vida": 1}
	if r := d.mundo.Comer(d.p, "pocao_vida"); !r.Ok {
		t.Fatalf("comer poção: %+v", r)
	}
	if d.p.Veneno != nil {
		t.Fatal("poção deveria cortar o veneno")
	}

	// Veneno forte mata e a mensagem diz quem derrubou.
	d.p.Veneno = &VenenoAtivo{Dano: 500, Restam: 5, Em: d.mundo.Agora, De: "aranha"}
	d.p.D.Vida = 10
	d.avancar(1)
	matchRE(t, ultimo(d.p, "morte"), "Aranha-tecelã")
	if d.p.Veneno != nil {
		t.Fatal("veneno deveria acabar na morte")
	}

	// Na zona segura, o veneno continua batendo até acabar o tempo (só poção corta).
	d.avancar(10, func() bool { return d.p.RenasceEm == 0 })
	d.p.X, d.p.Y = 80, 80
	d.p.D.X, d.p.D.Y = 80, 80
	if !d.mundo.Mapa.Seguro(d.p.X, d.p.Y) {
		t.Fatal("esperava (80,80) seguro")
	}
	d.p.D.Vida = 50
	d.p.Veneno = &VenenoAtivo{Dano: 3, Restam: 4, Em: d.mundo.Agora + 1000, De: "aranha"}
	d.avancar(5, func() bool { return d.p.Veneno == nil })
	if d.p.Veneno != nil {
		t.Fatal("veneno deveria acabar após os 4s")
	}
	if int(50-d.p.D.Vida) != 12 {
		t.Fatalf("dano esperado na vila=12, veio %v", 50-d.p.D.Vida)
	}
}

func TestPerigoArqueiroAtacaDeLonge(t *testing.T) {
	d := dueloCriatura(t, "arqueiro", 13, 4)
	d.c.Alvo = d.p
	antes := d.p.D.Vida
	x, y := d.c.X, d.c.Y
	d.avancar(0.2)
	if !(d.p.D.Vida < antes) {
		t.Fatalf("arqueiro deveria acertar de longe: vida %v -> %v", antes, d.p.D.Vida)
	}
	if d.c.X != x || d.c.Y != y {
		t.Fatal("arqueiro não precisa chegar perto")
	}
}

func TestPerigoBandoChamaVizinhos(t *testing.T) {
	d := dueloCriatura(t, "lobo", 7)
	var outro *CriaturaViva
	for _, q := range d.mundo.Criaturas {
		if q.Tipo == "lobo" && q != d.c {
			outro = q
			break
		}
	}
	if outro == nil {
		t.Fatal("precisa de outro lobo")
	}
	outro.RenasceEm = 0
	outro.Vida = 80
	vagas := [][2]int{{2, 0}, {-2, 0}, {0, 2}, {0, -2}, {2, 2}}
	for _, v := range vagas {
		x, y := d.c.X+v[0], d.c.Y+v[1]
		if d.mundo.Mapa.Livre(x, y) && (x != d.p.X || y != d.p.Y) {
			porEntidade(d.mundo, outro, x, y)
			break
		}
	}
	d.mundo.Mirar(d.p, d.c.ID)
	d.avancar(0.2)
	if outro.Alvo != d.p {
		t.Fatalf("lobo vizinho deveria mirar Ana: %+v", outro.Alvo)
	}
}

func TestPerigoPancadaAnunciada(t *testing.T) {
	dano := func(esquivar bool) float64 {
		d := dueloCriatura(t, "golem", 22)
		d.p.D.Instintos.Esquivar = esquivar
		d.p.D.Instintos.CurarAbaixo = 0
		r := d.mundo.IniciarPlano(d.p, plano([]Passo{{Acao: "cacar", Alvo: ptrStr("golem"), Quantidade: ptrInt(1)}}), "humano")
		if !r.Ok {
			t.Fatalf("iniciar plano: %+v", r)
		}
		d.avancar(5, func() bool { return d.c.Aviso != nil })
		if d.c.Aviso == nil {
			t.Fatal("golem deveria anunciar a pancada")
		}
		vida := d.p.D.Vida
		d.avancar(1.3, func() bool { return d.c.Aviso == nil })
		return vida - d.p.D.Vida
	}
	if dano(true) != 0 {
		t.Fatalf("quem esquiva deveria sair a tempo, levou %v", dano(true))
	}
	if dano(false) <= 25 {
		t.Fatalf("quem fica deveria apanhar forte, levou %v", dano(false))
	}
}

func TestPerigoDesgasteEConserto(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Ana")
	w.mundo.Conectar(p)
	w.mundo.Travar()
	defer w.mundo.Destravar()

	p.D.XP[PericiaCombate] = XpDoNivel(12)
	p.D.Equipado = map[Slot]string{SlotArma: "espada_ferro"}
	p.D.Mochila = map[string]int{"espada_ferro": 1}
	cheio := w.mundo.Ataque(p)
	if p.D.Desgaste == nil {
		p.D.Desgaste = map[string]float64{}
	}
	p.D.Desgaste["espada_ferro"] = 60
	if math.Abs(cheio-w.mundo.Ataque(p)) > 0.01 {
		t.Fatal("até 55% de desgaste a peça ainda rende inteira")
	}
	p.D.Desgaste["espada_ferro"] = 80
	if math.Abs(cheio-w.mundo.Ataque(p)-float64(ITENS["espada_ferro"].Ataque)/4) > 0.01 {
		t.Fatalf("em 80%% deveria perder um quarto: cheio=%v agora=%v", cheio, w.mundo.Ataque(p))
	}

	custo := w.mundo.CustoConserto(p)
	esperado := int64(math.Ceil(float64(ITENS["espada_ferro"].Preco) * 80 / 100))
	if custo != esperado {
		t.Fatalf("custo de conserto: %d, esperado %d", custo, esperado)
	}

	// Outra cópia do mesmo item herdada o desgaste pela chave do item.
	p.D.Mochila["espada_ferro"] = 1
	if r := w.mundo.Equipar(p, "espada_ferro"); !r.Ok {
		t.Fatalf("equipar: %+v", r)
	}
	if w.mundo.Ataque(p) >= cheio {
		t.Fatalf("trocar de cópia não deveria esconder o desgaste: %v vs %v", w.mundo.Ataque(p), cheio)
	}

	// Equipamento inicial não se gasta.
	p.D.Equipado = map[Slot]string{SlotArma: "espada_treino"}
	if c := w.mundo.CustoConserto(p); c != 0 {
		t.Fatalf("equipamento inicial não deveria ter conserto: %d", c)
	}
	_ = strings.TrimSpace("")
}
