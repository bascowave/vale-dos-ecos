package jogo

import (
	"strings"
	"sync"
	"testing"
	"time"
)

func alertaDe(l []Alerta, tipo, jogador, trecho string) bool {
	for _, a := range l {
		if a.Tipo == tipo && a.Jogador == jogador && strings.Contains(a.Texto, trecho) {
			return true
		}
	}
	return false
}

func comModeracao(t *testing.T) (*ambiente, *Moderacao, *Jogador) {
	t.Helper()
	w := novoMundo(t)
	basco := w.jogador("Basco")
	md, faltam := NewModeracao(w.mundo, []string{" basco ", "Ninguem", ""})
	w.mundo.Moderacao = md
	if !md.Tem(basco.D.ID) || len(faltam) != 1 || faltam[0] != "Ninguem" {
		t.Fatalf("cargo: %v, faltam %v", md.contas, faltam)
	}
	return w, md, basco
}

// Tem é chamado do HTTP e do MCP fora de m.mu enquanto uma exclusão pode tirar a conta do mapa.
func TestModeracaoTemERemoverContaEmParalelo(t *testing.T) {
	_, md, basco := comModeracao(t)
	id := basco.D.ID
	var wg, lendo sync.WaitGroup
	parar := make(chan struct{})
	for i := 0; i < 4; i++ {
		wg.Add(1)
		lendo.Add(1)
		go func() {
			defer wg.Done()
			_ = md.Tem(id)
			lendo.Done()
			for {
				select {
				case <-parar:
					return
				default:
					_ = md.Tem(id)
				}
			}
		}()
	}
	// Só remove com os leitores já rodando, e aos poucos: tudo de uma vez acabaria antes de eles lerem.
	lendo.Wait()
	for i := 0; i < 200; i++ {
		md.removerConta(id)
		time.Sleep(100 * time.Microsecond)
	}
	close(parar)
	wg.Wait()
	if md.Tem(id) {
		t.Fatal("conta excluída continuou com cargo de moderadora")
	}
}

func TestModeracaoNilNaoTemCargoNemQuebra(t *testing.T) {
	var md *Moderacao
	if md.Tem(1) {
		t.Fatal("servidor sem moderadores deu o cargo a alguém")
	}
	md.Tick()
	md.RegistrarErro("x", "y")
}

func TestModeracaoFalas(t *testing.T) {
	w, md, _ := comModeracao(t)
	ana := w.jogador("Ana")
	if md.Tem(ana.D.ID) {
		t.Fatal("Ana não é moderadora")
	}
	for i := 0; i < 3; i++ {
		w.mundo.Agora += 2000
		if r := w.mundo.Falar(ana, "Compro  OURO", false, false); !r.Ok {
			t.Fatal(r.Erro)
		}
	}
	g := int64(9)
	md.ouvir(Fala{T: w.mundo.Agora, De: "Ana", ID: ana.D.ID, Texto: "segredo", Grupo: &g})
	l := md.Falas(0, 10)
	if len(l) != 3 {
		t.Fatalf("a conversa de grupo não entra: %+v", l)
	}
	if novas := md.Falas(l[1].Seq, 10); len(novas) != 1 || novas[0].Seq != l[2].Seq {
		t.Fatalf("só a última é nova: %+v", novas)
	}
	if !alertaDe(md.Alertas(), "conduta", "Ana", "Repetiu") {
		t.Fatalf("faltou o alerta de repetição: %+v", md.Alertas())
	}
	w.mundo.Agora += modPrazoFalas + 1
	md.ouvir(Fala{T: w.mundo.Agora, De: "Ana", ID: ana.D.ID, Texto: "oi"})
	if l := md.Falas(0, 10); len(l) != 1 {
		t.Fatalf("falas de ontem deveriam ter saído: %+v", l)
	}
}

func TestModeracaoAlertaDeRotinaTravadaEFalhas(t *testing.T) {
	w, md, basco := comModeracao(t)
	acao := func(a string) {
		basco.D.Plano = &EstadoPlano{Plano: Plano{Passos: []Passo{{Acao: a}}}, Situacao: "rodando"}
	}
	medir := func(n int) {
		for i := 0; i < n; i++ {
			w.mundo.Agora += modCadaAmostra
			md.Tick()
		}
	}
	acao("coletar")
	medir(modParado - 1)
	if alertaDe(md.Alertas(), "bug", "Basco", "Rotina") {
		t.Fatal("cedo demais para dizer que travou")
	}
	medir(1)
	if !alertaDe(md.Alertas(), "bug", "Basco", "Rotina") {
		t.Fatal("faltou o alerta de rotina travada")
	}
	basco.D.Plano.Feito++ // rendeu
	medir(1)
	if alertaDe(md.Alertas(), "bug", "Basco", "Rotina") {
		t.Fatal("voltou a render: não está travada")
	}
	acao("esperar")
	medir(modParado)
	if alertaDe(md.Alertas(), "bug", "Basco", "Rotina") {
		t.Fatal("esperar parado é normal")
	}
	for i := 0; i < modFalhas; i++ {
		acao("coletar")
		w.mundo.EncerrarPlano(basco, "falhou", "Sem caminho.")
	}
	if !alertaDe(md.Alertas(), "bug", "Basco", "Sem caminho.") {
		t.Fatal("faltou o alerta de planos que falham")
	}
	w.mundo.isolar("teste", func() { panic("quebrou") })
	if e := md.Erros(); len(e) != 1 || e[0].Texto != "quebrou" {
		t.Fatalf("erro do servidor: %+v", e)
	}
}

func TestModeracaoAlertaDeGanho(t *testing.T) {
	w, md, basco := comModeracao(t)
	todos := []*Jogador{basco}
	for _, n := range []string{"Ana", "Bia", "Caio", "Davi", "Eva"} {
		todos = append(todos, w.jogador(n))
	}
	md.Tick()
	w.mundo.Agora += modCadaAmostra
	for _, p := range todos {
		p.D.Ouro += 100
	}
	if a := md.Alertas(); len(a) != 0 {
		t.Fatalf("ganhos iguais não são alerta: %+v", a)
	}
	todos[1].D.Ouro += 50_000
	todos[2].D.Mochila["pinho"] = -1
	a := md.Alertas()
	if !alertaDe(a, "economia", "Ana", "Ganhou 50100 de ouro") || !alertaDe(a, "economia", "Bia", "negativa") || len(a) != 2 {
		t.Fatalf("alertas: %+v", a)
	}
}

func testarRelatos(t *testing.T, w *ambiente) {
	basco, ana := w.jogador("Basco"), w.jogador("Ana")
	md, _ := NewModeracao(w.mundo, []string{"Basco"})
	w.mundo.Falar(ana, "fala de prova", false, false)
	for _, ruim := range [][4]string{{"outro", "alta", "", "texto bom"}, {"bug", "enorme", "", "texto bom"}, {"bug", "", "", "oi"}, {"bug", "", "Fantasma", "texto bom"}} {
		if _, err := md.Relatar(basco.D.ID, ruim[0], ruim[1], ruim[2], ruim[3]); err == nil {
			t.Errorf("deveria recusar %v", ruim)
		}
	}
	bug, err := md.Relatar(basco.D.ID, "bug", "", "", "A porta da forja não abre")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := md.Relatar(basco.D.ID, "conduta", "alta", "ana", "Ofendeu no chat"); err != nil {
		t.Fatal(err)
	}
	l, err := w.banco.Relatos(false)
	if err != nil || len(l) != 2 || l[0].Jogador != "Ana" || l[0].Autor != "Basco" || !strings.Contains(l[0].Contexto, "fala de prova") || l[1].Gravidade != "media" || l[1].Jogador != "" {
		t.Fatalf("relatos: %+v %v", l, err)
	}
	if ok, err := w.banco.ResolverRelato(bug, 5); !ok || err != nil {
		t.Fatalf("resolver: %v %v", ok, err)
	}
	if ok, _ := w.banco.ResolverRelato(bug, 6); ok {
		t.Fatal("já estava resolvido")
	}
	if l, _ := w.banco.Relatos(true); len(l) != 1 || l[0].ID != bug || l[0].Resolvido != 5 {
		t.Fatalf("resolvidos: %+v", l)
	}
	if err := w.banco.RemoverConta(ana.D.ID); err != nil {
		t.Fatal(err)
	}
	if l, _ := w.banco.Relatos(false); len(l) != 0 {
		t.Fatalf("o relato some com a conta de quem ele cita: %+v", l)
	}
}

func TestRelatos(t *testing.T) { testarRelatos(t, novoMundo(t)) }

func TestPostgresRelatos(t *testing.T) {
	pg, _ := abrirPostgresTeste(t, true)
	testarRelatos(t, novoMundoEm(t, pg))
}
