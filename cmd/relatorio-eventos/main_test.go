package main

import (
	"path/filepath"
	"testing"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

func TestRelatorioEventos(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "rel.db")
	b, err := jogo.Abrir(arq)
	if err != nil {
		t.Fatal(err)
	}
	agora := int64(1_800_000_000_000)
	dia := jogo.InicioDoDia(agora)
	sem := jogo.SemanaDe(agora)
	c1, _, _ := b.CriarConta("Ana", "frase-forte-1")
	c2, _, _ := b.CriarConta("Bia", "frase-forte-2")

	// 5 ocorrências pequenas com o mesmo par (Ana + Bia) e 100% participação/vitória.
	for i := 0; i < 5; i++ {
		id := "lobo_alfa:" + string(rune('1'+i))
		fim := agora - int64(i)*3_600_000 + 180_000
		ini := fim - 180_000
		_ = b.GravarOcorrencia(jogo.LinhaOcorrencia{
			ID: id, Modelo: "lobo_alfa", Categoria: "minichefe",
			Inicio: ini, Fim: &fim, Estado: "concluida", Fase: 2, Semana: sem, Dados: "{}", Salvo: fim,
		})
		_ = b.RegistrarParticipacao(jogo.LinhaParticipacao{
			Ocorrencia: id, Conta: c1, Nivel: 10, Contribuicao: 1, Desempenho: 1, Modo: "h", Modos: `{"h":1}`, Elegivel: 1, Pontos: 24,
		})
		_ = b.RegistrarParticipacao(jogo.LinhaParticipacao{
			Ocorrencia: id, Conta: c2, Nivel: 10, Contribuicao: 1, Desempenho: 1, Modo: "a", Modos: `{"a":1}`, Elegivel: 1, Pontos: 24,
		})
		_, _ = b.CriarRecompensa(id, c1, `{}`, `{}`, fim)
		_ = b.MarcarPaga(id, c1, fim)
	}
	_ = b.SomarEconomia(dia, "eventos", false, 100, 0)
	_ = b.SomarEconomia(dia, "caca", false, 5000, 0)
	_ = b.Fechar()

	r, err := Relatorio(arq, 14, agora+10_000)
	if err != nil {
		t.Fatalf("Relatorio: %v", err)
	}
	if len(r.Modelos) != 1 || r.Modelos[0].Vitorias != 5 || r.Modos["h"] != 5 || r.Modos["a"] != 5 {
		t.Fatalf("resumo inesperado: %+v", r)
	}
	if len(r.Pares) != 1 || r.Pares[0].Juntos != 5 {
		t.Fatalf("par frequente não detectado: %+v", r.Pares)
	}
	if r.SemLinha != 0 || !r.Portao.Passa {
		t.Fatalf("portão deveria passar: semLinha=%d portao=%+v", r.SemLinha, r.Portao)
	}
}
