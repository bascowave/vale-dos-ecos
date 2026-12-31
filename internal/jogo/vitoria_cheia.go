package jogo

import "fmt"

// Vitória cheia: as primeiras vitórias do dia contra um chefe do mapa ou num evento pagam o que a pessoa
// ganharia caçando por um bom tempo no nível dela. O limite é um só, somando chefes e eventos: sem ele, quem
// joga o dia inteiro ganharia muito mais do que quem joga uma hora. Faz parte do ritmo do fôlego e só vale
// com ele ligado.
const (
	VITORIAS_CHEIAS = 2

	// O que a melhor caça de cada nível rende por hora, por nível de Combate. Medido no motor, com a melhor
	// arma e armadura do nível, do 3 ao 39: fica perto de uma reta.
	CACA_XP_POR_HORA   = 3400
	CACA_OURO_POR_HORA = 240
)

// MINUTOS_DA_VITORIA é quanto de caça cada vitória cheia vale.
var MINUTOS_DA_VITORIA = map[string]int{
	string(ModeloLoboAlfa):     30,
	string(ModeloInvasaoPrado): 45,
	"guardiao":                 30,
	"soberano":                 60,
	"eco_sino":                 60,
}

// ValorDaVitoria é a experiência e o ouro de uma vitória cheia.
type ValorDaVitoria struct {
	XP   int   `json:"xp"`
	Ouro int64 `json:"ouro"`
}

// valorDaVitoria dá o prêmio no nível pedido. Uma vitória nunca vale mais do que um nível inteiro: no
// começo, em que os níveis passam rápido, ela pularia vários.
func valorDaVitoria(id string, nivel int) ValorDaVitoria {
	horas := float64(MINUTOS_DA_VITORIA[id]) / 60
	n := minInt(nivel, NIVEL_MAXIMO-1)
	return ValorDaVitoria{
		XP:   minInt(jsRound(horas*CACA_XP_POR_HORA*float64(nivel)), XpDoNivel(n+1)-XpDoNivel(n)),
		Ouro: int64(jsRound(horas * CACA_OURO_POR_HORA * float64(nivel))),
	}
}

func (m *Mundo) temVitoriaCheia(p *Jogador) bool {
	f := m.folego(p)
	return f != nil && f.Vitorias < VITORIAS_CHEIAS
}

func (m *Mundo) temVitoriaCheiaOffline(conta int64) bool {
	ok, err := m.temVitoriaCheiaComErro(conta)
	return err == nil && ok
}

func (m *Mundo) temVitoriaCheiaComErro(conta int64) (bool, error) {
	if !m.Folego || m.Moradores[conta] {
		return false, nil
	}
	if p := m.Jogadores[conta]; p != nil {
		return m.temVitoriaCheia(p), nil
	}
	d, err := m.Banco.CarregarPersonagem(conta)
	if err != nil {
		return false, err
	}
	if d == nil {
		return false, nil
	}
	dia := InicioDoDia(m.Agora)
	if d.Folego == nil || dia > d.Folego.Dia {
		return true, nil
	}
	return d.Folego.Vitorias < VITORIAS_CHEIAS, nil
}

func (m *Mundo) usarVitoriaCheia(p *Jogador) {
	if f := m.folego(p); f != nil {
		f.Vitorias++
		MarcarEuSujo(p, EuFolego)
	}
}

// consumirVitoriaCheiaNaTx incrementa e persiste Folego.Vitorias dentro da mesma transação que grava a recompensa,
// tanto para jogadores online quanto para quem saiu do mundo antes do encerramento ou de uma retentativa.
func (m *Mundo) consumirVitoriaCheiaNaTx(conta int64) error {
	if !m.Folego || m.Moradores[conta] {
		return nil
	}
	if p := m.Jogadores[conta]; p != nil {
		if f := m.folego(p); f != nil {
			f.Vitorias++
			MarcarEuSujo(p, EuFolego)
			return m.Banco.Salvar(p.D.ID, p.D)
		}
		return nil
	}
	d, err := m.Banco.CarregarPersonagem(conta)
	if err != nil {
		return err
	}
	if d == nil {
		return nil
	}
	dia := InicioDoDia(m.Agora)
	if d.Folego == nil {
		d.Folego = &Folego{Dia: dia}
	} else {
		d.Folego.virar(dia)
	}
	d.Folego.Vitorias++
	return m.Banco.Salvar(conta, d)
}

// encher troca o prêmio comum do evento pelo da vitória cheia, sem nunca pagar menos.
func (pr *PremioEvento) encher(id ModeloId, nivel int) {
	v := valorDaVitoria(string(id), nivel)
	pr.Cheia = true
	pr.XP = maxInt(pr.XP, v.XP)
	pr.Ouro = max64i(pr.Ouro, v.Ouro)
}

// vitoriasRestantes escreve quantas vitórias cheias sobram no dia.
func vitoriasRestantes(f *Folego) string {
	switch n := maxInt(0, VITORIAS_CHEIAS-f.Vitorias); n {
	case 0:
		return "foi a última vitória cheia de hoje"
	case 1:
		return "resta 1 vitória cheia hoje"
	default:
		return fmt.Sprintf("restam %d vitórias cheias hoje", n)
	}
}

// LinhaDaVitoria diz ao agente quanto vale vencer este evento agora, ou "" sem fôlego.
func LinhaDaVitoria(m *Mundo, p *Jogador, id string) string {
	f := m.folego(p)
	if f == nil || MINUTOS_DA_VITORIA[id] == 0 {
		return ""
	}
	if f.Vitorias >= VITORIAS_CHEIAS {
		return "As vitórias cheias de hoje já foram: até as 3 h de Brasília, vencer paga o prêmio comum acima."
	}
	v := valorDaVitoria(id, m.Nivel(p, PericiaCombate))
	return fmt.Sprintf("Vitória cheia, no seu nível: %d de experiência e %d de ouro, no lugar da experiência e do ouro acima. São %d por dia, somando eventos e chefes, e restam %d hoje.", v.XP, v.Ouro, VITORIAS_CHEIAS, VITORIAS_CHEIAS-f.Vitorias)
}

// valoresDaVitoria reúne os prêmios de todos no nível da pessoa, para a tela.
func (m *Mundo) valoresDaVitoria(p *Jogador) map[string]ValorDaVitoria {
	n := m.Nivel(p, PericiaCombate)
	r := make(map[string]ValorDaVitoria, len(MINUTOS_DA_VITORIA))
	for id := range MINUTOS_DA_VITORIA {
		r[id] = valorDaVitoria(id, n)
	}
	return r
}
