package transporte

// #135: a presença do agente precisa sobreviver ao reinício do servidor, sem prolongar o plano de quem sumiu.

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bascowave/vale-dos-ecos/internal/jogo"
)

const (
	umaHora       = int64(3_600_000)
	t0Presenca    = int64(1_800_000_000_000)
	avisoAusencia = "limite de tempo sem ninguém por perto"
)

// valeReinicio é um servidor sobre um banco que sobrevive a ele, com o relógio na mão do teste.
type valeReinicio struct {
	*servidorTeste
	dsn    string
	banco  *jogo.Banco
	mundo  *jogo.Mundo
	aberto bool
}

func abrirVale(t *testing.T, dsn string, agora int64) *valeReinicio {
	t.Helper()
	banco, err := jogo.AbrirOpcoes(dsn, false)
	if err != nil {
		t.Fatal(err)
	}
	mundo := jogo.NewMundo(banco, &jogo.OpcoesMundo{
		Agora: agora, Sorte: jogo.CriarSorteio(13), Conquistas: jogo.FaseMostrar, Eventos: true, Folego: true,
	})
	srv := NewServidor(mundo, banco, jogo.NewMoradores(mundo, banco, 0), Config{
		Host: "127.0.0.1", LimiteContas: 100, URLPublica: "https://vale.exemplo.com",
		OAuthHosts: []string{"cliente.exemplo.com"},
	})
	h := httptest.NewServer(http.HandlerFunc(srv.handler))
	v := &valeReinicio{
		servidorTeste: &servidorTeste{t: t, srv: srv, http: h},
		dsn:           dsn, banco: banco, mundo: mundo, aberto: true,
	}
	t.Cleanup(func() { v.fechar(true) })
	return v
}

// fechar com ordenado=false imita a queda do processo: nada é salvo além do que já foi para o banco.
func (v *valeReinicio) fechar(ordenado bool) {
	if !v.aberto {
		return
	}
	v.aberto = false
	v.http.Close()
	v.srv.Parar()
	v.srv.rede.Fechar()
	if ordenado {
		v.mundo.Fechar()
	}
	_ = v.banco.Fechar()
}

func (v *valeReinicio) reiniciar(ordenado bool, agora int64) *valeReinicio {
	v.t.Helper()
	v.fechar(ordenado)
	return abrirVale(v.t, v.dsn, agora)
}

func (v *valeReinicio) travado(f func()) {
	v.mundo.Travar()
	defer v.mundo.Destravar()
	f()
}

// andar avança a simulação por até seg segundos, parando quando ate disser.
func (v *valeReinicio) andar(seg int, ate func() bool) {
	v.travado(func() {
		for i := 0; i < seg*20; i++ {
			v.mundo.Tick(v.mundo.Agora + jogo.TICK)
			v.mundo.Efeitos = nil
			if ate != nil && ate() {
				return
			}
		}
	})
}

// saltar passa o tempo de uma vez, como quem deixou o relógio correr sem chamar o servidor.
func (v *valeReinicio) saltar(ate int64) {
	v.travado(func() { v.mundo.Tick(ate) })
}

func (v *valeReinicio) conta(nome string) (int64, string) {
	v.t.Helper()
	id, ok, err := v.banco.CriarConta(nome, "SenhaForte#2026")
	if err != nil || !ok {
		v.t.Fatalf("criar conta: ok=%v err=%v", ok, err)
	}
	chave, err := v.banco.GerarChave(id)
	if err != nil {
		v.t.Fatal(err)
	}
	return id, chave
}

func (v *valeReinicio) ferramenta(token, nome string, args map[string]any) string {
	v.t.Helper()
	cod, out, err := mcpRaw(v.http, token, "tools/call", map[string]any{"name": nome, "arguments": args})
	if err != nil || cod != 200 {
		v.t.Fatalf("%s: HTTP %d %v", nome, cod, err)
	}
	res, _ := out["result"].(map[string]any)
	b, _ := json.Marshal(res)
	if res == nil || res["isError"] == true {
		v.t.Fatalf("%s: %v %s", nome, out, b)
	}
	return string(b)
}

var passosLongos = map[string]any{
	"intencao": "teste",
	"passos":   []any{map[string]any{"acao": "coletar", "alvo": "pinheiro", "quantidade": 8}},
	"repetir":  0,
}

// envelhecer põe na ficha um último humano de horas atrás.
func (v *valeReinicio) envelhecer(id, haQuanto int64) {
	v.travado(func() {
		p := v.mundo.Entrar(id)
		p.D.UltimaPresenca = v.mundo.Agora - haQuanto
		jogo.MarcarDBSujo(p)
	})
}

type fotoPlano struct {
	Vivo                 bool
	Indice, Feito, Volta int
}

func (v *valeReinicio) foto(id int64) (f fotoPlano) {
	v.travado(func() {
		if p := v.mundo.Jogadores[id]; p != nil && p.D.Plano != nil {
			e := p.D.Plano
			f = fotoPlano{true, e.Indice, e.Feito, e.Volta}
		}
	})
	return f
}

// encerradoPorAusencia olha o fim registrado na sessão, que vai para a ficha: o personagem já saiu do vale.
func (v *valeReinicio) encerradoPorAusencia(id int64) (achou bool) {
	v.travado(func() {
		p, _ := v.mundo.JogadorLeitura(id)
		if p.D.Plano != nil || p.D.Sessao == nil {
			return
		}
		for _, f := range p.D.Sessao.Fins {
			achou = achou || strings.Contains(f.Texto, avisoAusencia)
		}
	})
	return achou
}

// emCadaBanco roda o teste no SQLite e, com TEST_DATABASE_URL, também no PostgreSQL.
func emCadaBanco(t *testing.T, f func(t *testing.T, dsn func(t *testing.T) string)) {
	t.Run("sqlite", func(t *testing.T) {
		f(t, func(t *testing.T) string { return filepath.Join(t.TempDir(), "vale.db") })
	})
	base := strings.TrimSpace(os.Getenv("TEST_DATABASE_URL"))
	if !jogo.EhPostgres(base) {
		return
	}
	t.Run("postgres", func(t *testing.T) {
		f(t, func(t *testing.T) string {
			admin, err := sql.Open("pgx", base)
			if err != nil {
				t.Fatal(err)
			}
			esquema := fmt.Sprintf("vale_135_%d", time.Now().UnixNano())
			if _, err := admin.Exec("CREATE SCHEMA " + esquema); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				_, _ = admin.Exec("DROP SCHEMA IF EXISTS " + esquema + " CASCADE")
				_ = admin.Close()
			})
			u, err := url.Parse(base)
			if err != nil {
				t.Fatal(err)
			}
			q := u.Query()
			q.Set("search_path", esquema)
			u.RawQuery = q.Encode()
			return u.String()
		})
	})
}

func TestPresencaDoAgenteSobreviveAoReinicio(t *testing.T) {
	emCadaBanco(t, func(t *testing.T, dsn func(*testing.T) string) {
		// Plano antigo, dono sumido há 13 h e agente ativo: só a presença gravada dele segura o plano.
		t.Run("agente ativo", func(t *testing.T) {
			v := abrirVale(t, dsn(t), t0Presenca)
			id, chave := v.conta("Ativo")
			v.ferramenta(chave, "executar_plano", passosLongos)
			v.andar(600, func() bool { p := v.mundo.Jogadores[id]; return p.D.Plano.Feito >= 3 })
			v.envelhecer(id, 13*umaHora)
			v.travado(func() { v.mundo.Jogadores[id].D.Plano.Inicio = v.mundo.Agora - 13*umaHora })
			v.ferramenta(chave, "observar", map[string]any{})
			antes := v.foto(id)
			v = v.reiniciar(true, v.mundo.Agora+30_000)
			v.andar(1, nil)
			if depois := v.foto(id); depois != antes || !depois.Vivo {
				t.Fatalf("o plano mudou no reinício: antes %+v, depois %+v", antes, depois)
			}
		})

		// A troca para este código: o servidor anterior salvou sem a presença do agente.
		t.Run("plano recente com presenca velha", func(t *testing.T) {
			v := abrirVale(t, dsn(t), t0Presenca)
			id, chave := v.conta("Recente")
			v.ferramenta(chave, "executar_plano", passosLongos)
			v.andar(2, nil)
			v.envelhecer(id, 13*umaHora)
			v = v.reiniciar(true, v.mundo.Agora+30_000)
			v.andar(1, nil)
			if !v.foto(id).Vivo {
				t.Fatal("o plano iniciado há pouco foi encerrado no reinício")
			}
		})

		for _, reinicia := range []bool{false, true} {
			t.Run(fmt.Sprintf("ausencia real vencida reinicio=%v", reinicia), func(t *testing.T) {
				v := abrirVale(t, dsn(t), t0Presenca)
				id, chave := v.conta("Sumido")
				v.ferramenta(chave, "executar_plano", passosLongos)
				if reinicia {
					v = v.reiniciar(true, t0Presenca+12*umaHora+60_000)
					v.andar(1, nil)
				} else {
					v.saltar(t0Presenca + 12*umaHora + 60_000)
				}
				if !v.encerradoPorAusencia(id) {
					t.Fatalf("o plano deveria ter encerrado por ausência: %+v", v.foto(id))
				}
			})
		}

		t.Run("reinicios seguidos nao prolongam", func(t *testing.T) {
			v := abrirVale(t, dsn(t), t0Presenca)
			id, chave := v.conta("Seguidos")
			v.ferramenta(chave, "executar_plano", passosLongos)
			for _, h := range []int64{4, 8, 11} {
				v = v.reiniciar(true, t0Presenca+h*umaHora)
				v.andar(1, nil)
				if !v.foto(id).Vivo {
					t.Fatalf("o plano encerrou cedo, com %d h", h)
				}
			}
			v = v.reiniciar(true, t0Presenca+12*umaHora+60_000)
			v.andar(1, nil)
			if !v.encerradoPorAusencia(id) {
				t.Fatal("reiniciar zerou o prazo")
			}
		})

		t.Run("token so de leitura nao prolonga", func(t *testing.T) {
			v := abrirVale(t, dsn(t), t0Presenca)
			id, chave := v.conta("Leitor")
			sess, err := v.banco.CriarSessao(id)
			if err != nil {
				t.Fatal(err)
			}
			ler, _, _ := emitirTokenOAuthTeste(t, v.servidorTeste, sess, "vale:ler")
			v.ferramenta(chave, "executar_plano", passosLongos)
			v.saltar(t0Presenca + 12*umaHora - 60_000)
			var antes, depois int64
			v.travado(func() { antes = v.mundo.Jogadores[id].D.UltimaPresenca })
			v.ferramenta(ler, "observar", map[string]any{})
			v.ferramenta(ler, "aguardar", map[string]any{"segundos": 1})
			v.travado(func() { depois = v.mundo.Jogadores[id].D.UltimaPresenca })
			if antes != depois {
				t.Fatalf("vale:ler mexeu na presença: %d → %d", antes, depois)
			}
			v = v.reiniciar(true, t0Presenca+12*umaHora+60_000)
			v.andar(1, nil)
			if !v.encerradoPorAusencia(id) {
				t.Fatal("vale:ler prolongou o plano")
			}
		})
	})
}

// Cada ferramenta que marca o agente presente grava a presença, sem reescrever a ficha mais de uma vez por minuto.
func TestPresencaDoAgenteEmCadaFerramenta(t *testing.T) {
	v := abrirVale(t, filepath.Join(t.TempDir(), "vale.db"), t0Presenca)
	id, chave := v.conta("Ferramentas")
	chamadas := []struct {
		nome string
		args map[string]any
	}{
		{"observar", map[string]any{}},
		{"conquistas", map[string]any{"operacao": "ranking"}},
		{"eventos", map[string]any{"operacao": "ranking"}},
		{"eventos", map[string]any{"operacao": "resultados"}},
		{"mercado", map[string]any{"operacao": "minhas"}},
		{"aguardar", map[string]any{"segundos": 1}},
	}
	for _, c := range chamadas {
		v.envelhecer(id, 2*umaHora)
		v.travado(func() { v.mundo.Jogadores[id].DBSujo = false })
		v.ferramenta(chave, c.nome, c.args)
		v.travado(func() {
			p := v.mundo.Jogadores[id]
			if p.D.UltimaPresenca != v.mundo.Agora || !p.DBSujo {
				t.Errorf("%s %v: presença %d (agora %d), DBSujo=%v", c.nome, c.args, p.D.UltimaPresenca, v.mundo.Agora, p.DBSujo)
			}
		})
	}

	v.envelhecer(id, 59_000)
	var salva int64
	v.travado(func() {
		p := v.mundo.Jogadores[id]
		p.DBSujo, salva = false, p.D.UltimaPresenca
	})
	v.ferramenta(chave, "observar", map[string]any{})
	v.travado(func() {
		if p := v.mundo.Jogadores[id]; p.D.UltimaPresenca != salva || p.DBSujo {
			t.Errorf("regravou a presença antes de 1 min: DBSujo=%v", p.DBSujo)
		}
	})
}

type fotoBens struct {
	Ouro          int64
	Mochila       map[string]int
	Cofre         map[string]int
	XP            map[jogo.Pericia]int
	Folego        *jogo.Folego
	Indice, Feito int
}

func bensDe(d *jogo.DadosPersonagem) string {
	f := fotoBens{Ouro: d.Ouro, Mochila: d.Mochila, Cofre: d.Cofre, XP: d.XP, Folego: d.Folego}
	if e := d.Plano; e != nil {
		f.Indice, f.Feito = e.Indice, e.Feito
	}
	b, _ := json.Marshal(f)
	return string(b)
}

// bens é o que o servidor tem na memória; gravado, o que está no banco.
func (v *valeReinicio) bens(id int64) (s string) {
	v.travado(func() {
		p, _ := v.mundo.JogadorLeitura(id)
		s = bensDe(p.D)
	})
	return s
}

func (v *valeReinicio) gravado(id int64) string {
	v.t.Helper()
	v.mundo.AguardarSalvamento()
	d, err := v.banco.CarregarPersonagem(id)
	if err != nil || d == nil {
		v.t.Fatalf("carregar: %v", err)
	}
	return bensDe(d)
}

// Venda feita, coleta pela metade e depósito pendente: reiniciar não repete nem perde nada.
func TestPlanoNoMeioAtravessaReinicioSemDobrarNemPerder(t *testing.T) {
	plano := map[string]any{"intencao": "teste", "passos": []any{
		map[string]any{"acao": "vender", "item": "madeira_pinho", "quantidade": 5},
		map[string]any{"acao": "coletar", "alvo": "pinheiro", "quantidade": 8},
		map[string]any{"acao": "depositar", "item": "madeira_pinho"},
	}}
	preparar := func(t *testing.T, dsn string) (*valeReinicio, int64) {
		v := abrirVale(t, dsn, t0Presenca)
		id, chave := v.conta("Meio")
		v.travado(func() {
			p := v.mundo.Entrar(id)
			p.D.Mochila["madeira_pinho"] = 5
			jogo.MarcarDBSujo(p)
		})
		v.ferramenta(chave, "executar_plano", plano)
		v.envelhecer(id, 13*umaHora)
		return v, id
	}
	noMeio := func(v *valeReinicio, id int64) func() bool {
		return func() bool {
			e := v.mundo.Jogadores[id].D.Plano
			return e.Indice == 1 && e.Feito >= 3
		}
	}
	terminar := func(v *valeReinicio, id int64) string {
		v.andar(900, func() bool { return v.mundo.Jogadores[id] == nil || v.mundo.Jogadores[id].D.Plano == nil })
		if f := v.foto(id); f.Vivo {
			v.t.Fatalf("o plano não terminou: %+v", f)
		}
		return v.bens(id)
	}

	emCadaBanco(t, func(t *testing.T, dsn func(*testing.T) string) {
		c, id := preparar(t, dsn(t))
		esperado := terminar(c, id)

		t.Run("parada ordenada", func(t *testing.T) {
			v, id := preparar(t, dsn(t))
			v.andar(600, noMeio(v, id))
			antes := v.bens(id)
			v = v.reiniciar(true, v.mundo.Agora+30_000)
			if depois := v.bens(id); depois != antes {
				t.Fatalf("estado mudou no reinício:\nantes  %s\ndepois %s", antes, depois)
			}
			if fim := terminar(v, id); fim != esperado {
				t.Fatalf("fim diferente:\nsem reinício %s\ncom reinício %s", esperado, fim)
			}
		})

		// Queda sem Fechar: só existe o que o último autosave levou ao banco.
		for nome, ponto := range map[string]func(*valeReinicio, int64) func() bool{
			"queda antes da venda": func(*valeReinicio, int64) func() bool { return func() bool { return true } },
			"queda no meio":        noMeio,
		} {
			t.Run(nome, func(t *testing.T) {
				v, id := preparar(t, dsn(t))
				v.travado(v.mundo.SalvarTudoAssincrono)
				v.mundo.AguardarSalvamento()
				v.andar(600, ponto(v, id))
				v.travado(v.mundo.SalvarTudoAssincrono)
				v.mundo.AguardarSalvamento()
				v.andar(8, nil) // trabalho que a queda pode levar
				salvo := v.gravado(id)
				v = v.reiniciar(false, v.mundo.Agora+30_000)
				if depois := v.bens(id); depois != salvo {
					t.Fatalf("não voltou ao que estava gravado:\nbanco   %s\nvoltou  %s", salvo, depois)
				}
				// O golpe que estava pela metade é refeito e gasta fôlego de novo; o resto não pode mudar.
				var quer, veio fotoBens
				_ = json.Unmarshal([]byte(esperado), &quer)
				fim := terminar(v, id)
				_ = json.Unmarshal([]byte(fim), &veio)
				refeito := veio.Folego.Gasto - quer.Folego.Gasto
				veio.Folego, quer.Folego = nil, nil
				if !reflect.DeepEqual(veio, quer) || refeito < 0 || refeito > 10_000 {
					t.Fatalf("fim diferente (fôlego refeito %d ms):\nsem queda %s\ncom queda %s", refeito, esperado, fim)
				}
			})
		}
	})
}
