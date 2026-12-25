package jogo

import (
	"path/filepath"
	"sync"
	"testing"
)

func TestDBSujoESalvarTudoApenasSujos(t *testing.T) {
	w := novoMundo(t)
	ana := w.jogador("Ana")
	bia := w.jogador("Bia")
	if !ana.DBSujo || !bia.DBSujo {
		t.Fatal("jogadores recém-carregados devem iniciar com DBSujo=true")
	}

	salvos := map[int64]int{}
	w.banco.antesSalvar = func(id int64) error {
		salvos[id]++
		return nil
	}
	w.mundo.SalvarTudo()
	if salvos[ana.D.ID] != 1 || salvos[bia.D.ID] != 1 {
		t.Fatalf("primeiro SalvarTudo deveria gravar ambos: %v", salvos)
	}
	if ana.DBSujo || bia.DBSujo {
		t.Fatal("SalvarTudo deveria limpar DBSujo após commit")
	}

	// Sem mutações: nenhum jogador deve ser regravado.
	w.mundo.SalvarTudo()
	if salvos[ana.D.ID] != 1 || salvos[bia.D.ID] != 1 {
		t.Fatalf("SalvarTudo gravou jogador limpo: %v", salvos)
	}

	// Mutação apenas em Ana: apenas Ana é gravada.
	w.mundo.GanharOuro(ana, 10, "teste")
	if !ana.DBSujo || bia.DBSujo {
		t.Fatalf("DBSujo esperado ana=true bia=false, veio ana=%v bia=%v", ana.DBSujo, bia.DBSujo)
	}
	w.mundo.SalvarTudo()
	if salvos[ana.D.ID] != 2 || salvos[bia.D.ID] != 1 {
		t.Fatalf("esperado ana=2 bia=1, veio %v", salvos)
	}

	// SalvarAgora força gravação de todos mesmo limpos.
	w.mundo.SalvarAgora()
	if salvos[ana.D.ID] != 3 || salvos[bia.D.ID] != 2 {
		t.Fatalf("SalvarAgora deveria gravar todos: %v", salvos)
	}
}

func TestGradeFixaEVizinhosNoBuffer(t *testing.T) {
	w := novoMundo(t)
	p := w.jogador("Ana")
	porEntidade(w.mundo, p, 2, 2)

	buf := make([]Entidade, 0, 64)
	res := w.mundo.VizinhosNoBuffer(2, 2, 10, 10, buf)
	achou := false
	for _, e := range res {
		if e.GetCorpo().ID == p.ID {
			achou = true
			break
		}
	}
	if !achou {
		t.Fatal("VizinhosNoBuffer não encontrou Ana em (2,2)")
	}

	// Mover para canto extremo (testa swap-remove entre células e clamp seguro).
	porEntidade(w.mundo, p, 155, 155)
	if p.Bloco != w.mundo.blocoDe(155, 155) {
		t.Fatalf("bloco desatualizado: %d", p.Bloco)
	}
	resLonge := w.mundo.VizinhosNoBuffer(2, 2, 10, 10, buf)
	for _, e := range resLonge {
		if e.GetCorpo().ID == p.ID {
			t.Fatal("Ana não deveria mais aparecer na célula antiga (2,2)")
		}
	}
	// Consulta fora dos limites não pode dar panic.
	_ = w.mundo.VizinhosNoBuffer(-50, -50, 5, 5, buf)
	_ = w.mundo.VizinhosNoBuffer(500, 500, 5, 5, buf)
}

func TestDirtyBitsLookVerGrupoVerECapturarQuadroConcorrente(t *testing.T) {
	w := novoMundo(t)
	ana := w.jogador("Ana")
	bia := w.jogador("Bia")
	w.mundo.Conectar(ana)
	w.mundo.Conectar(bia)

	if ana.GrupoID() != 0 || bia.GrupoID() != 0 {
		t.Fatal("jogadores solo devem ter GrupoID()==0")
	}

	var snapA, snapB QuadroSnap
	w.mundo.CapturarQuadro(&snapA)
	if snapA.Quadro != w.mundo.Quadros || len(snapA.Entidades) == 0 {
		t.Fatalf("snapshot inicial inválido: quadro=%d ent=%d", snapA.Quadro, len(snapA.Entidades))
	}
	if ana.Mudou != 0 || ana.EuSujo != 0 {
		t.Fatalf("CapturarQuadro deveria zerar Mudou/EuSujo: mudou=%d eu=%d", ana.Mudou, ana.EuSujo)
	}

	// Alteração visual incrementa LookVer e marca MudLook + EuAparencia.
	lvAntes := ana.LookVer
	ap := AparenciaDe(999)
	w.mundo.Personalizar(ana, Personalizacao{Aparencia: &ap})
	if ana.LookVer == lvAntes || ana.Mudou&MudLook == 0 || ana.EuSujo&EuAparencia == 0 {
		t.Fatalf("Personalizar: LookVer=%d->%d Mudou=%d EuSujo=%d", lvAntes, ana.LookVer, ana.Mudou, ana.EuSujo)
	}

	// Formar grupo atualiza GrupoVer e GrupoID em ambos.
	gvAntes := w.mundo.GrupoVer
	if r := w.mundo.Grupos.Convidar(ana, "Bia"); !r.Ok {
		t.Fatalf("Convidar: %s", r.Erro)
	}
	if r := w.mundo.Grupos.Responder(bia, true); !r.Ok {
		t.Fatalf("Responder: %s", r.Erro)
	}
	if w.mundo.GrupoVer <= gvAntes || ana.GrupoID() == 0 || ana.GrupoID() != bia.GrupoID() {
		t.Fatalf("grupo não atualizado: gv=%d->%d ana=%d bia=%d", gvAntes, w.mundo.GrupoVer, ana.GrupoID(), bia.GrupoID())
	}

	// Ouro + XP marcam bits exatos em EuSujo.
	w.mundo.GanharOuro(ana, 25, "teste")
	w.mundo.GanharXp(ana, PericiaCorte, 10)
	if ana.EuSujo&(EuOuro|EuXP) != (EuOuro | EuXP) {
		t.Fatalf("EuSujo esperado EuOuro|EuXP, veio %b", ana.EuSujo)
	}

	w.mundo.Tick(w.mundo.Agora + TICK)
	w.mundo.CapturarQuadro(&snapA)

	// Leitura concorrente de snapA em 2 goroutines enquanto o mundo avança para snapB (-race).
	anaID := ana.D.ID
	var wg sync.WaitGroup
	for g := 0; g < 2; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			buf := make([]int32, 0, 64)
			for i := 0; i < 20; i++ {
				e, ok := snapA.EntidadePorConta(anaID)
				if !ok || snapA.LookDe(e) == nil {
					t.Errorf("EntidadePorConta/LookDe falhou")
					return
				}
				_ = snapA.VizinhosNoBuffer(e.X, e.Y, ALCANCE_X, ALCANCE_Y, buf)
				if js, ok := snapA.JogadorDe(anaID); !ok || js.GrupoID == 0 || len(snapA.Grupos[js.GrupoID]) != 2 {
					t.Errorf("JogadorDe/Grupos inválido: ok=%v", ok)
					return
				}
			}
		}()
	}
	w.mundo.Tick(w.mundo.Agora + TICK)
	w.mundo.CapturarQuadro(&snapB)
	wg.Wait()
	if snapB.Quadro != snapA.Quadro+1 {
		t.Fatalf("Quadro deveria incrementar: A=%d B=%d", snapA.Quadro, snapB.Quadro)
	}
}

func TestCovilSalaIDBatchPedrasEHelpers(t *testing.T) {
	s := novaSala(t, 7, 1, 22)
	p := s.p[0]
	if p.SalaID != SalaCovil {
		t.Fatalf("SalaID na sala deveria ser SalaCovil (%d), veio %d", SalaCovil, p.SalaID)
	}
	if !s.m.TemGenteNoCovil() || len(s.m.CovilParticipantes()) != 1 || s.m.CovilParticipantes()[0] != p.D.ID {
		t.Fatalf("CovilParticipantes inesperado: %v", s.m.CovilParticipantes())
	}
	if len(CovilFases()) != len(FASES_COVIL) || len(s.cv.VistaCompacta(p).Fases) != 0 || len(s.cv.Vista(p).Fases) == 0 {
		t.Fatal("Vista/VistaCompacta/CovilFases inconsistentes")
	}

	// Forçar salva de pedras e verificar efeito único pedra_batch.
	s.cv.Comecar(p)
	s.cv.escorar()
	s.m.Efeitos = nil
	s.m.Agora = s.cv.pedraEm
	s.cv.soltarPedras()
	if len(s.m.Efeitos) != 1 {
		t.Fatalf("esperado 1 efeito pedra_batch, veio %d", len(s.m.Efeitos))
	}
	ef := s.m.Efeitos[0]
	if ef.F["k"] != "pedra_batch" {
		t.Fatalf("k esperado pedra_batch, veio %v", ef.F["k"])
	}
	pedras, ok := ef.F["pedras"].([][2]int)
	if !ok || len(pedras) == 0 {
		t.Fatalf("pedras vazio ou tipo inválido: %T", ef.F["pedras"])
	}

	var snap QuadroSnap
	s.m.CapturarQuadro(&snap)
	if len(snap.Efeitos) != 1 || snap.Efeitos[0].K != "pedra_batch" || snap.Efeitos[0].SalaID != SalaCovil || len(snap.Efeitos[0].Pedras) != len(pedras) {
		t.Fatalf("EfeitoSnap pedra_batch inválido: %+v", snap.Efeitos)
	}

	// Ao sair, SalaID volta para SalaMundo e TemGenteNoCovil vira false.
	if r := s.cv.Sair(p); !r.Ok {
		t.Fatalf("Sair: %s", r.Erro)
	}
	if p.SalaID != SalaMundo || s.m.TemGenteNoCovil() {
		t.Fatalf("após sair: SalaID=%d TemGente=%v", p.SalaID, s.m.TemGenteNoCovil())
	}
}

func TestFeitosRankingSemTravaPoolRO(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "feitos_ro.db")
	b, err := Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	w := novoMundoFeitos(t, b, 7, FaseMostrar, false)
	p := w.jogador("Ana")
	w.mundo.Conectar(p)
	w.avancar(1)
	quaseFeito(p, "coleta:cobre", 2999, 0)
	w.mundo.Feitos.Coletou(p, "cobre", 1, p.X, p.Y)
	w.avancar(1)

	agora, moradores := w.mundo.SnapshotMoradores()
	r := w.mundo.Feitos.RankingSemTrava(agora, moradores, FiltroRankingConquistas{}, &p.D.ID)
	if r.Total != 1 || r.Voce == nil || r.Voce.Conta != p.D.ID {
		t.Fatalf("RankingSemTrava inesperado: %+v", r)
	}
}
