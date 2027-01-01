package jogo

import (
	"errors"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func novoMundoEmBanco(t *testing.T, banco *Banco) *ambiente {
	t.Helper()
	mundo := NewMundo(banco, &OpcoesMundo{Agora: 1_800_000_000_000, Sorte: CriarSorteio(7)})
	a := &ambiente{banco: banco, mundo: mundo}
	a.jogador = func(nome string) *Jogador {
		id, ok, err := banco.CriarConta(nome, "senha-de-teste")
		if err != nil || !ok {
			t.Fatalf("criar conta %q: ok=%v err=%v", nome, ok, err)
		}
		p := mundo.Entrar(id)
		if p == nil {
			t.Fatalf("entrar %q", nome)
		}
		return p
	}
	return a
}

func contarEventosTipo(p *Jogador, tipo string) int {
	n := 0
	for _, ev := range p.Eventos {
		if ev.Tipo == tipo {
			n++
		}
	}
	return n
}

func TestFeitosReconectaDuranteBackoffSemVazarNemPerder(t *testing.T) {
	b := abrirTeste(t)
	a := novoMundoFeitos(t, b, 7, FaseMostrar, false)
	p1 := a.jogador("Reconecta")
	id := p1.D.ID
	a.mundo.Conectar(p1)
	a.avancar(1)

	quaseFeito(p1, "coleta:cobre", 2999, 0)
	emOriginal := a.mundo.Agora
	// Bloqueia apenas a tabela conquistas para que Desconectar salve a ficha enquanto Fechar() falha.
	if _, err := b.DB.Exec(`ALTER TABLE conquistas RENAME TO conquistas_indisponivel`); err != nil {
		t.Fatalf("ocultar conquistas: %v", err)
	}
	restaurou := false
	defer func() {
		if !restaurou {
			_, _ = b.DB.Exec(`ALTER TABLE conquistas_indisponivel RENAME TO conquistas`)
		}
	}()

	a.mundo.Feitos.Coletou(p1, "cobre", 1, p1.X, p1.Y)
	a.mundo.Tick(a.mundo.Agora + TICK) // Fechar() falha e agenda tentarEm = Agora + 5000
	if !a.mundo.Feitos.aGravar[p1] || a.mundo.Feitos.tentarEm <= a.mundo.Agora {
		t.Fatalf("esperava aGravar[p1]=true e backoff ativo: aGravar=%v tentarEm=%d agora=%d",
			a.mundo.Feitos.aGravar[p1], a.mundo.Feitos.tentarEm, a.mundo.Agora)
	}

	// Jogador sai com a conquista pendente em backoff e reconecta como nova instância p2 antes de tentarEm.
	p1.D.Plano = nil
	a.mundo.Desconectar(p1)
	a.mundo.Tick(a.mundo.Agora + TICK)
	if a.mundo.Jogadores[id] != nil {
		t.Fatal("esperava saída de p1")
	}

	p2 := a.mundo.Entrar(id)
	if p2 == nil || p2 == p1 {
		t.Fatalf("esperava nova instância p2 diferente de p1: p2=%p p1=%p", p2, p1)
	}
	a.mundo.Conectar(p2)
	a.mundo.Tick(a.mundo.Agora + TICK) // ainda antes de tentarEm

	if a.mundo.Feitos.vivos[p1] != nil || a.mundo.Feitos.aGravar[p1] {
		t.Fatalf("vazamento/pendência obsoleta de p1 após reconexão: vivo=%v aGravar=%v",
			a.mundo.Feitos.vivos[p1] != nil, a.mundo.Feitos.aGravar[p1])
	}
	v2 := a.mundo.Feitos.vivos[p2]
	if v2 == nil {
		t.Fatal("esperava p2 em Feitos.vivos com a pendência migrada")
	}
	pend, ok := v2.pendentes["coleta_cobre_1"]
	if !ok || pend.em != emOriginal || pend.retro {
		t.Fatalf("pendência em p2 não preservou em/retro originais: ok=%v pend=%+v emOriginal=%d", ok, pend, emOriginal)
	}

	// Banco de conquistas volta e o backoff vence: grava exatamente uma vez e anuncia em p2.
	if _, err := b.DB.Exec(`ALTER TABLE conquistas_indisponivel RENAME TO conquistas`); err != nil {
		t.Fatalf("restaurar conquistas: %v", err)
	}
	restaurou = true
	a.mundo.Tick(a.mundo.Feitos.tentarEm)

	if a.mundo.Feitos.vivos[p1] != nil || a.mundo.Feitos.aGravar[p1] || a.mundo.Feitos.aGravar[p2] {
		t.Fatalf("estado residual após gravar: vivos[p1]=%v aGravar[p1]=%v aGravar[p2]=%v",
			a.mundo.Feitos.vivos[p1] != nil, a.mundo.Feitos.aGravar[p1], a.mundo.Feitos.aGravar[p2])
	}
	grav := a.mundo.Feitos.gravadas(id)
	linha, ok := grav["coleta_cobre_1"]
	if !ok || linha.Em != emOriginal || linha.Origem != "jogo" {
		t.Fatalf("conquista gravada inesperada: ok=%v linha=%+v emOriginal=%d", ok, linha, emOriginal)
	}
	if n := contarEventosTipo(p2, "conquista"); n != 1 {
		t.Fatalf("esperava 1 notificação de conquista em p2, obteve %d", n)
	}
	if _, ok := a.mundo.Feitos.vivos[p2].tem["coleta_cobre_1"]; !ok {
		t.Fatal("vivos[p2].tem não foi atualizado após gravar")
	}
}

func TestFeitosRetirarEEntrarNoMesmoTickPreservaRetroativa(t *testing.T) {
	b := abrirTeste(t)
	a := novoMundoFeitos(t, b, 7, FaseMostrar, false)
	pub := *a.mundo.Feitos.Inicio.Publicado

	id, ok, err := b.CriarConta("Retro", "senha-de-teste")
	if err != nil || !ok {
		t.Fatalf("criar conta: ok=%v err=%v", ok, err)
	}
	p1 := a.mundo.Entrar(id)
	a.mundo.Conectar(p1)
	// Simula conta com base já concluída antes da publicação, mas ainda sem conferência.
	df := IniciarFeitos(p1.D, pub-1000)
	df.Conferido = nil
	df.Base["coleta:cobre"] = 3000
	df.N["coleta:cobre"] = Contador{3000, 0, 0, 0}
	MarcarDBSujo(p1)

	a.mundo.Feitos.conferirTudo(p1)
	if !a.mundo.Feitos.aGravar[p1] {
		t.Fatal("esperava conquista retroativa pendente em aGravar[p1]")
	}
	a.mundo.Retirar(id)
	p2 := a.mundo.Entrar(id)
	if p2 == nil || p2 == p1 {
		t.Fatalf("esperava p2 != p1 após Retirar+Entrar: p2=%p p1=%p", p2, p1)
	}
	a.mundo.Conectar(p2)
	a.mundo.Tick(a.mundo.Agora + TICK)

	if a.mundo.Feitos.vivos[p1] != nil || a.mundo.Feitos.aGravar[p1] {
		t.Fatalf("p1 não foi limpo após Retirar+Entrar no mesmo tick: vivo=%v aGravar=%v",
			a.mundo.Feitos.vivos[p1] != nil, a.mundo.Feitos.aGravar[p1])
	}
	grav := a.mundo.Feitos.gravadas(id)
	linha, ok := grav["coleta_cobre_1"]
	if !ok || linha.Em != pub || linha.Origem != "retroativa" {
		t.Fatalf("conquista retroativa inesperada: ok=%v linha=%+v pub=%d", ok, linha, pub)
	}
	if n := contarEventosTipo(p2, "conquista"); n != 1 {
		t.Fatalf("esperava 1 notificação de conquista em p2, obteve %d", n)
	}
}

func TestFeitosMultiplasReconexoesDuranteFalhaTransitoria(t *testing.T) {
	b := abrirTeste(t)
	a := novoMundoFeitos(t, b, 7, FaseMostrar, false)
	p1 := a.jogador("Cadeia")
	id := p1.D.ID
	a.mundo.Conectar(p1)
	a.avancar(1)

	quaseFeito(p1, "coleta:cobre", 2999, 0)
	emOriginal := a.mundo.Agora
	if _, err := b.DB.Exec(`ALTER TABLE conquistas RENAME TO conquistas_indisponivel`); err != nil {
		t.Fatalf("ocultar conquistas: %v", err)
	}
	restaurou := false
	defer func() {
		if !restaurou {
			_, _ = b.DB.Exec(`ALTER TABLE conquistas_indisponivel RENAME TO conquistas`)
		}
	}()

	a.mundo.Feitos.Coletou(p1, "cobre", 1, p1.X, p1.Y)
	a.mundo.Tick(a.mundo.Agora + TICK)

	p1.D.Plano = nil
	a.mundo.Desconectar(p1)
	a.mundo.Tick(a.mundo.Agora + TICK)
	p2 := a.mundo.Entrar(id)
	a.mundo.Conectar(p2)
	a.mundo.Tick(a.mundo.Agora + TICK)

	p2.D.Plano = nil
	a.mundo.Desconectar(p2)
	a.mundo.Tick(a.mundo.Agora + TICK)
	p3 := a.mundo.Entrar(id)
	a.mundo.Conectar(p3)
	a.mundo.Tick(a.mundo.Agora + TICK)

	if a.mundo.Feitos.vivos[p1] != nil || a.mundo.Feitos.vivos[p2] != nil || len(a.mundo.Feitos.vivos) != 1 {
		t.Fatalf("vivos acumulou ponteiros obsoletos: p1=%v p2=%v len=%d",
			a.mundo.Feitos.vivos[p1] != nil, a.mundo.Feitos.vivos[p2] != nil, len(a.mundo.Feitos.vivos))
	}

	if _, err := b.DB.Exec(`ALTER TABLE conquistas_indisponivel RENAME TO conquistas`); err != nil {
		t.Fatalf("restaurar conquistas: %v", err)
	}
	restaurou = true
	a.mundo.Tick(a.mundo.Feitos.tentarEm)

	if !slices.Equal(idsConq(b, p3), []string{"coleta_cobre_1"}) {
		t.Fatalf("conquista perdida após cadeia p1->p2->p3: %v", idsConq(b, p3))
	}
	if linha := a.mundo.Feitos.gravadas(id)["coleta_cobre_1"]; linha.Em != emOriginal {
		t.Fatalf("data original perdida: got=%d want=%d", linha.Em, emOriginal)
	}
	if n := contarEventosTipo(p3, "conquista"); n != 1 {
		t.Fatalf("esperava 1 notificação em p3, obteve %d", n)
	}
}

func TestFeitosObsoletoSemPendenciasNaoMarcaNovoJogador(t *testing.T) {
	b := abrirTeste(t)
	a := novoMundoFeitos(t, b, 7, FaseMostrar, false)
	p1 := a.jogador("Vazio")
	id := p1.D.ID
	a.mundo.Conectar(p1)
	_ = a.mundo.Feitos.vivo(p1)
	a.mundo.Feitos.aGravar[p1] = true

	a.mundo.Retirar(id)
	p2 := a.mundo.Entrar(id)
	a.mundo.Conectar(p2)
	a.mundo.Feitos.Fechar()

	if a.mundo.Feitos.vivos[p1] != nil || a.mundo.Feitos.aGravar[p1] {
		t.Fatalf("p1 obsoleto não foi limpo: vivo=%v aGravar=%v",
			a.mundo.Feitos.vivos[p1] != nil, a.mundo.Feitos.aGravar[p1])
	}
	if a.mundo.Feitos.aGravar[p2] {
		t.Fatal("p2 não deveria ser marcado em aGravar quando p1 não tinha pendências")
	}
}

func TestPodeSairComFalhaSalvoPreviaSQLite(t *testing.T) {
	a := novoMundo(t)
	p := a.jogador("FalhaPrevia")
	id := p.D.ID
	p.D.Plano = nil
	p.D.Ouro = 777
	p.AgenteEm = a.mundo.Agora
	MarcarDBSujo(p)

	a.banco.setAntesSalvar(func(_ int64) error {
		return errors.New("falha simulada no lote")
	})
	a.mundo.Travar()
	a.mundo.SalvarTudoAssincrono()
	a.mundo.Destravar()
	a.mundo.AguardarSalvamento()

	if p.DBSujo {
		t.Fatal("pré-condição: montarLoteSalvamento deveria ter limpado DBSujo")
	}
	a.mundo.saveMu.Lock()
	marcado := a.mundo.falhaSalvoIDs[id]
	a.mundo.saveMu.Unlock()
	if !marcado {
		t.Fatal("pré-condição: falhaSalvoIDs deveria conter id após falha no lote")
	}

	// Banco volta e a presença do agente expira: podeSair deve gravar antes de remover p.
	a.banco.setAntesSalvar(nil)
	a.mundo.Tick(a.mundo.Agora + AGENTE_PRESENTE + TICK)
	if a.mundo.Jogadores[id] != nil {
		t.Fatal("esperava saída do jogador após persistir pendência")
	}
	d, err := a.banco.CarregarPersonagem(id)
	if err != nil || d == nil || d.Ouro != 777 {
		t.Fatalf("progresso perdido após falha prévia em falhaSalvoIDs: d=%+v err=%v", d, err)
	}
}

func TestPodeSairAutosaveEmVooPostgres(t *testing.T) {
	b, _ := abrirPostgresTeste(t, false)
	a := novoMundoEmBanco(t, b)
	p := a.jogador("VooPG")
	id := p.D.ID
	// Salva ficha inicial com ouro=15 no PG17.
	p.D.Ouro = 15
	p.D.Plano = nil
	if err := b.Salvar(id, p.D); err != nil {
		t.Fatalf("salvar inicial: %v", err)
	}
	p.DBSujo = false

	// Evolui ouro para 777 e segura o autosave assíncrono em voo.
	p.D.Ouro = 777
	MarcarDBSujo(p)
	entrou := make(chan struct{}, 1)
	liberar := make(chan struct{})
	var bloqueou atomic.Bool
	var salvamentos atomic.Int64
	b.setAntesSalvar(func(conta int64) error {
		if conta != id {
			return nil
		}
		salvamentos.Add(1)
		if bloqueou.CompareAndSwap(false, true) {
			entrou <- struct{}{}
			<-liberar
		}
		return nil
	})
	defer b.setAntesSalvar(nil)

	a.mundo.Travar()
	a.mundo.SalvarTudoAssincrono()
	a.mundo.Destravar()

	select {
	case <-entrou:
	case <-time.After(3 * time.Second):
		t.Fatal("autosave assíncrono não entrou em SalvarLote")
	}

	// Enquanto o autosave está em voo, podeSair NÃO pode remover p (nem permitir recarregar ficha antiga).
	a.mundo.Travar()
	a.mundo.Tick(a.mundo.Agora + TICK)
	ainda := a.mundo.Jogadores[id]
	reconectado := a.mundo.Entrar(id)
	a.mundo.Destravar()
	if ainda != p {
		close(liberar)
		a.mundo.AguardarSalvamento()
		t.Fatal("podeSair removeu o jogador enquanto autosave estava em voo")
	}
	if reconectado != p || reconectado.D.Ouro != 777 {
		close(liberar)
		a.mundo.AguardarSalvamento()
		t.Fatalf("Entrar recarregou ficha antiga durante autosave: mesmo=%v ouro=%d", reconectado == p, reconectado.D.Ouro)
	}

	// Libera o commit assíncrono; no próximo tick p sai sem gravação dupla.
	close(liberar)
	a.mundo.AguardarSalvamento()

	a.mundo.Travar()
	a.mundo.Tick(a.mundo.Agora + TICK)
	a.mundo.Destravar()
	if a.mundo.Jogadores[id] != nil {
		t.Fatal("esperava saída do jogador após conclusão do autosave")
	}
	if got := salvamentos.Load(); got != 1 {
		t.Fatalf("esperava 1 gravação (apenas o autosave), obteve %d", got)
	}
	d, err := b.CarregarPersonagem(id)
	if err != nil || d == nil || d.Ouro != 777 {
		t.Fatalf("ouro inesperado no PG17 após saída: d=%+v err=%v", d, err)
	}

	// Reconexão posterior enxerga 777 e novo salvamento nunca regride para 15.
	pNovo := a.mundo.Entrar(id)
	if pNovo == nil || pNovo.D.Ouro != 777 {
		t.Fatalf("ouro inesperado na reconexão PG17: %+v", pNovo)
	}
	if err := b.Salvar(id, pNovo.D); err != nil {
		t.Fatalf("salvar pós-reconexão: %v", err)
	}
	d2, err := b.CarregarPersonagem(id)
	if err != nil || d2 == nil || d2.Ouro != 777 {
		t.Fatalf("ouro regrediu no PG17: d=%+v err=%v", d2, err)
	}
}

func TestPodeSairAutosaveEmVooNaoEncerraPlanoAntesDoCommit(t *testing.T) {
	a := novoMundo(t)
	p := a.jogador("PlanoVoo")
	id := p.D.ID
	seg := 60
	p.D.Plano = &EstadoPlano{
		Plano:    Plano{Passos: []Passo{{Acao: "esperar", Segundos: &seg}}},
		Situacao: "rodando",
		Origem:   "humano",
	}
	p.D.UltimaPresenca = a.mundo.Agora - limiteAusencia - 10_000
	p.D.Ouro = 444
	MarcarDBSujo(p)
	// Evita que o 1º tick de Mercado.Tick() dispute a conexão única do SQLite :memory: enquanto o lote segura a transação.
	a.mundo.Mercado.vencerEm = a.mundo.Agora + 60_000

	entrou := make(chan struct{}, 1)
	liberar := make(chan struct{})
	var bloqueou atomic.Bool
	a.banco.setAntesSalvar(func(conta int64) error {
		if conta == id && bloqueou.CompareAndSwap(false, true) {
			entrou <- struct{}{}
			<-liberar
		}
		return nil
	})
	defer a.banco.setAntesSalvar(nil)

	a.mundo.Travar()
	a.mundo.SalvarTudoAssincrono()
	a.mundo.Destravar()
	select {
	case <-entrou:
	case <-time.After(2 * time.Second):
		t.Fatal("autosave não iniciou")
	}

	a.mundo.Travar()
	a.mundo.Tick(a.mundo.Agora + TICK)
	plano := p.D.Plano
	online := a.mundo.Jogadores[id] == p
	a.mundo.Destravar()
	close(liberar)
	a.mundo.AguardarSalvamento()

	if !online || plano == nil {
		t.Fatalf("plano não deveria ser encerrado nem jogador removido durante autosave em voo: online=%v plano=%+v", online, plano)
	}
}

func testarPodeSairAutosaveEmVooFalhaDividindo(t *testing.T, a *ambiente) {
	t.Helper()
	p1 := a.jogador("DivP1")
	p2 := a.jogador("DivP2")
	id1, id2 := p1.D.ID, p2.D.ID
	p1.D.Plano = nil
	p1.D.Ouro = 777
	p2.D.Ouro = 888
	a.mundo.Conectar(p2)
	MarcarDBSujo(p1)
	MarcarDBSujo(p2)

	entrou := make(chan struct{}, 1)
	liberar := make(chan struct{})
	var mu sync.Mutex
	falharP1 := true
	jaBloqueou := false
	a.banco.setAntesSalvar(func(conta int64) error {
		mu.Lock()
		bloqueia := !jaBloqueou
		if bloqueia {
			jaBloqueou = true
		}
		errP1 := falharP1
		mu.Unlock()
		if bloqueia {
			entrou <- struct{}{}
			<-liberar
		}
		if conta == id1 && errP1 {
			return errors.New("falha simulada para p1")
		}
		return nil
	})
	defer a.banco.setAntesSalvar(nil)

	a.mundo.Travar()
	a.mundo.SalvarTudoAssincrono()
	a.mundo.Destravar()

	select {
	case <-entrou:
	case <-time.After(3 * time.Second):
		t.Fatal("autosave não entrou em SalvarLote")
	}

	// Durante o voo, p1 não pode sair mesmo com DBSujo=false.
	a.mundo.Travar()
	a.mundo.Tick(a.mundo.Agora + TICK)
	ainda := a.mundo.Jogadores[id1]
	a.mundo.Destravar()
	if ainda != p1 {
		close(liberar)
		a.mundo.AguardarSalvamento()
		t.Fatal("p1 saiu enquanto o autosave estava em voo")
	}

	// Libera o lote: a transação falha e salvarDividindo isola apenas p1 (p2 passa).
	close(liberar)
	a.mundo.AguardarSalvamento()

	a.mundo.saveMu.Lock()
	f1 := a.mundo.falhaSalvoIDs[id1]
	f2 := a.mundo.falhaSalvoIDs[id2]
	a.mundo.saveMu.Unlock()
	if !f1 || f2 {
		t.Fatalf("estado pós-lote inesperado: f1=%v f2=%v", f1, f2)
	}

	// Mesmo com p1 falhando ainda no síncrono, p1 deve permanecer online até o banco voltar.
	a.mundo.Travar()
	a.mundo.Tick(a.mundo.Agora + TICK)
	aindaFalhando := a.mundo.Jogadores[id1]
	a.mundo.Destravar()
	if aindaFalhando != p1 {
		t.Fatal("p1 saiu mesmo com falha no salvarDividindo e no Salvar síncrono")
	}

	// Restaura o banco para p1 e avança além do backoff de saída: p1 grava 777 e sai.
	mu.Lock()
	falharP1 = false
	mu.Unlock()
	a.mundo.Travar()
	a.mundo.Tick(a.mundo.Agora + 5_000)
	saiu := a.mundo.Jogadores[id1] == nil
	a.mundo.Destravar()
	if !saiu {
		t.Fatal("p1 deveria sair após o banco voltar e vencer o backoff")
	}

	d1, err := a.banco.CarregarPersonagem(id1)
	if err != nil || d1 == nil || d1.Ouro != 777 {
		t.Fatalf("p1 perdeu dados após salvarDividindo: d=%+v err=%v", d1, err)
	}
	d2, err := a.banco.CarregarPersonagem(id2)
	if err != nil || d2 == nil || d2.Ouro != 888 {
		t.Fatalf("p2 não foi preservado no salvarDividindo: d=%+v err=%v", d2, err)
	}
}

func TestPodeSairAutosaveEmVooFalhaDividindoSQLite(t *testing.T) {
	a := novoMundo(t)
	// Evita que o 1º tick de Mercado.Tick() dispute a conexão única do SQLite :memory: enquanto o lote segura a transação.
	a.mundo.Mercado.vencerEm = a.mundo.Agora + 60_000
	testarPodeSairAutosaveEmVooFalhaDividindo(t, a)
}

func TestPodeSairAutosaveEmVooFalhaDividindoPostgres(t *testing.T) {
	b, _ := abrirPostgresTeste(t, false)
	testarPodeSairAutosaveEmVooFalhaDividindo(t, novoMundoEmBanco(t, b))
}

func TestPodeSairFalhaSincronaSemLoop20Hz(t *testing.T) {
	a := novoMundo(t)
	p := a.jogador("SemLoop")
	id := p.D.ID
	a.mundo.Conectar(p)
	p.D.Plano = nil
	p.D.Ouro = 999

	var mu sync.Mutex
	falhar := true
	salvamentos := 0
	a.banco.setAntesSalvar(func(conta int64) error {
		if conta != id {
			return nil
		}
		mu.Lock()
		defer mu.Unlock()
		salvamentos++
		if falhar {
			return errors.New("banco indisponível")
		}
		return nil
	})
	defer a.banco.setAntesSalvar(nil)

	a.mundo.Desconectar(p)
	if salvamentos != 1 || !p.DBSujo {
		t.Fatalf("pós-Desconectar inesperado: salvamentos=%d sujo=%v", salvamentos, p.DBSujo)
	}

	// 1º Tick após falha em Desconectar tenta 1 vez, falha, e mantém p online em backoff.
	a.mundo.Tick(a.mundo.Agora + TICK)
	if a.mundo.Jogadores[id] != p {
		t.Fatal("podeSair removeu o jogador mesmo após falha no Salvar síncrono")
	}
	if salvamentos != 2 || !p.DBSujo {
		t.Fatalf("pós-1º Tick inesperado: salvamentos=%d sujo=%v", salvamentos, p.DBSujo)
	}

	// Nos próximos 99 ticks (4950 ms), não pode martelar o banco a 20 Hz.
	for i := 0; i < 99; i++ {
		a.mundo.Tick(a.mundo.Agora + TICK)
		if a.mundo.Jogadores[id] != p {
			t.Fatalf("p saiu durante backoff no tick %d", i)
		}
	}
	if salvamentos != 2 {
		t.Fatalf("podeSair entrou em loop de gravação síncrona: salvamentos=%d (esperado 2)", salvamentos)
	}

	// Ao completar o backoff ainda com o banco fora, faz exatamente 1 nova tentativa e segue online.
	a.mundo.Tick(a.mundo.Agora + TICK)
	if salvamentos != 3 || a.mundo.Jogadores[id] != p {
		t.Fatalf("após backoff falhando: salvamentos=%d online=%v", salvamentos, a.mundo.Jogadores[id] == p)
	}

	// Banco volta: ao vencer o próximo backoff, grava 999 e remove p.
	mu.Lock()
	falhar = false
	mu.Unlock()
	a.mundo.Tick(a.mundo.Agora + 5_000)
	if salvamentos != 4 || a.mundo.Jogadores[id] != nil {
		t.Fatalf("após recuperação do banco: salvamentos=%d online=%v", salvamentos, a.mundo.Jogadores[id] == p)
	}
	d, err := a.banco.CarregarPersonagem(id)
	if err != nil || d == nil || d.Ouro != 999 {
		t.Fatalf("ouro perdido após recuperação: d=%+v err=%v", d, err)
	}
}

func TestPodeSairSalvoPorAutosaveDuranteBackoff(t *testing.T) {
	a := novoMundo(t)
	p := a.jogador("RecuperaAsync")
	id := p.D.ID
	a.mundo.Conectar(p)
	p.D.Plano = nil
	p.D.Ouro = 654

	var mu sync.Mutex
	falhar := true
	salvamentos := 0
	a.banco.setAntesSalvar(func(conta int64) error {
		if conta != id {
			return nil
		}
		mu.Lock()
		defer mu.Unlock()
		salvamentos++
		if falhar {
			return errors.New("falha temporária")
		}
		return nil
	})
	defer a.banco.setAntesSalvar(nil)

	a.mundo.Desconectar(p)
	a.mundo.Tick(a.mundo.Agora + TICK)
	if a.mundo.Jogadores[id] != p {
		t.Fatal("esperava p online após falha na saída")
	}

	// Banco volta e autosave assíncrono grava p com sucesso antes do fim do backoff.
	mu.Lock()
	falhar = false
	mu.Unlock()
	a.mundo.Travar()
	a.mundo.SalvarTudoAssincrono()
	a.mundo.Destravar()
	a.mundo.AguardarSalvamento()

	antes := salvamentos
	a.mundo.Tick(a.mundo.Agora + TICK) // ainda dentro da janela de backoff
	if a.mundo.Jogadores[id] != nil {
		t.Fatal("p deveria sair limpo após autosave bem-sucedido durante o backoff")
	}
	if salvamentos != antes {
		t.Fatalf("não deveria regravar após autosave bem-sucedido: %d -> %d", antes, salvamentos)
	}
	d, err := a.banco.CarregarPersonagem(id)
	if err != nil || d == nil || d.Ouro != 654 {
		t.Fatalf("dados inesperados: d=%+v err=%v", d, err)
	}
}

func TestPodeSairLimpoAposAutosaveSemGravacaoDupla(t *testing.T) {
	a := novoMundo(t)
	p := a.jogador("LimpoAsync")
	id := p.D.ID
	p.D.Plano = nil
	p.D.Ouro = 555
	p.AgenteEm = a.mundo.Agora
	MarcarDBSujo(p)

	salvamentos := 0
	a.banco.setAntesSalvar(func(conta int64) error {
		if conta == id {
			salvamentos++
		}
		return nil
	})
	defer a.banco.setAntesSalvar(nil)

	a.mundo.Travar()
	a.mundo.SalvarTudoAssincrono()
	a.mundo.Destravar()
	a.mundo.AguardarSalvamento()
	if salvamentos != 1 {
		t.Fatalf("esperava 1 gravação no autosave, obteve %d", salvamentos)
	}

	a.mundo.Tick(a.mundo.Agora + AGENTE_PRESENTE + TICK)
	if a.mundo.Jogadores[id] != nil {
		t.Fatal("esperava saída do jogador limpo")
	}
	if salvamentos != 1 {
		t.Fatalf("podeSair não deveria regravar ficha limpa após autosave (esperado 1, obteve %d)", salvamentos)
	}
}
