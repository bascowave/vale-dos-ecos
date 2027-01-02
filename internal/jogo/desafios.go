package jogo

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Desafios: o miniboss que fecha um capítulo de missão. Só aparece para quem está nesta etapa, e só quem está
// nela luta: colegas de grupo na mesma etapa entram juntos, e ninguém vence no lugar dos outros. Cair ou se
// afastar tira a pessoa da luta, e a próxima tentativa começa do zero.
const (
	EVENTO_DESAFIO = "desafio:"

	DESAFIO_RAIO          = 14      // casas até onde a luta vale
	DESAFIO_CHEGADA       = 3       // casas do lugar em que ele aparece
	DESAFIO_POR_EXTRA     = 0.85    // vida somada por colega que entra
	DESAFIO_PARADO        = 45_000  // sem levar golpe por este tempo, ele vai embora
	DESAFIO_MINUTOS       = 15      // quanto de caça no nível dele a vitória soma ao prêmio do capítulo
	DESAFIO_GOLPES        = 46.0    // golpes para vencer, com o equipamento mínimo
	DESAFIO_FORCA         = 0.15    // fração da vida que um golpe comum tira, com o equipamento mínimo
	DESAFIO_FURIA         = 100_000 // depois disso ele bate muito mais forte
	REVANCHE_MINUTOS      = 4.0     // minutos de caça equivalentes em ouro e experiência na revanche diária
	REVANCHE_EQUIP_CHANCE = 0.12    // chance de equipamento ou ferramenta da faixa na revanche
	REVANCHES_POR_DIA     = 3       // limite diário de revanches premiadas somando todos os desafios
)

// Desafio é o miniboss de um capítulo: um bicho conhecido do vale, com nome, lugar e nível próprios.
type Desafio struct {
	ID     string
	Nome   string
	Base   string // criatura de CRIATURAS que empresta o corpo e os truques
	Lugar  string
	Nivel  int
	Inicio string
	Furia  string
	Queda  string
}

// ordemDesafios segue os quadros: primeiro os dos capítulos 2 e 3, depois os do 4. O id vai no progresso salvo só pela posição da etapa: pode mudar de texto, não de sentido.
var ordemDesafios = []Desafio{
	{"rebenta_forno", "Rebenta-Forno", "goblin", "acampamento", 12, "Forno teu, brasa minha!", "Queima! Queima tudo!", "Tá... bom... era só carvão."},
	{"surdo", "O Surdo", "golem", "minas", 22, "TOC. TOC. TOC.", "TOC TOC TOC TOC TOC!", "Toc... silêncio."},
	{"gosma_mae", "Gosma-Mãe", "gosma", "brejo", 8, "Blob. Blob. Blob.", "BLOBLOBLOB!", "Plof."},
	{"tres_patas", "Três-Patas", "lobo", "bosque", 13, "Rrrrr.", "Auuuuuuu!", "Uuh..."},
	{"papa_farinha", "Papa-Farinha", "urso", "bosque", 17, "Hrrm. Snif. Snif.", "HRRROOO!", "Hrm... burp."},
	{"orelha_rasgada", "Orelha-Rasgada", "lobo", "bosque", 10, "Grrrr.", "GRRRAU!", "Ainh..."},
	{"fiandeira", "A Fiandeira", "aranha", "bosque", 13, "Tic. Tic. Tic.", "Tictictictic!", "Tic..."},
	{"desgarrado", "O Desgarrado", "lobo_branco", "bosque", 18, "Rrrr... rrr?", "AUUUUUUU!", "Uuh... uuh."},
	{"capataz", "O Capataz", "goblin", "acampamento", 14, "Minha mina. Meu turno. Fora!", "Todo mundo cavando! AGORA!", "Então... cava você."},
	{"primeiro_turno", "Primeiro Turno", "golem", "minas", 24, "Expediente aberto.", "Hora extra.", "Posso... parar?"},
	{"olho_so", "Olho-Só", "arqueiro", "acampamento", 15, "Contei teus passos. Eram poucos.", "Não erro duas vezes!", "Errei a conta."},
	{"porta_estandarte", "Porta-Estandarte", "esqueleto", "ruinas", 20, "O segundo anel não recua.", "Pela cidade!", "Recolham... a bandeira."},
	{"tecela_do_oeste", "Tecelã do Oeste", "aranha", "brejo", 14, "Durma. Durma virado para cá.", "Acordou? Que pena.", "Shhh..."},
	{"mensageiro", "O Mensageiro", "rondante", "grota", 21, "A estrada ainda arde.", "Vou pelo sul. SAIA DA FRENTE!", "Entregue... por mim."},
	{"escavador", "O Escavador", "golem", "costa", 24, "Está aqui embaixo.", "Está aqui! ESTÁ AQUI!", "Mais... fundo."},
	{"velha_couraca", "Velha Couraça", "caranguejo", "costa", 30, "Clac.", "Clac clac clac!", "Cl..."},
	{"dono_da_trilha", "Dono da Trilha", "urso", "grota", 24, "Hrrrm.", "RRROOOAR!", "Hrm..."},
	{"vigia_da_neve", "Vigia da Neve", "golem_gelo", "picos", 34, "Ninguém passa. Ninguém volta.", "O frio também é uma porta!", "Pode... passar."},
	{"sineiro", "O Sineiro", "esqueleto", "ruinas", 31, "Está na hora.", "Toquem! TOQUEM ATÉ ALGUÉM VIR!", "Já... tocou?"},
	{"moedor", "O Moedor", "golem", "pedreira", 28, "Rrroc. Rrroc. Rrroc.", "RRROC RRROC RRROC!", "Rrr... pó."},
	{"sem_coleira", "Sem-Coleira", "lobo_branco", "picos", 32, "Grrrrr.", "AUUUUUUU!", "Uuuh..."},
	{"quebra_escora", "Quebra-Escora", "goblin", "minas", 29, "Escora tua, teto meu!", "Cai! Cai! CAI!", "Essa... até que é boa."},
	{"voz_da_lama", "Voz da Lama", "gosma", "brejo", 30, "...sul... arde... vou...", "NÃO ESQUECER! NÃO ESQUECER!", "...pode..."},
	{"carregador", "O Carregador", "golem_gelo", "costa", 35, "Onde... ponho?", "PESADO. PESADO. PESADO!", "Posso... largar."},
	{"brasa_velha", "Brasa-Velha", "cao_cinza", "ruinas", 43, "Rrrr... ainda queima.", "CINZA! FOGO NA ROCHA!", "Apagou..."},
	{"badalo_rachado", "Badalo-Rachado", "colosso_sino", "picos", 46, "BONG. BONG.", "BONG! BONG! BONG!", "Bong... calou."},
}

func (d Desafio) GetNome() string { return d.Nome }

// DESAFIOS são os minibosses por id, e CRIATURAS_DESAFIO as fichas deles. Ficam fora de CRIATURAS para não
// virar contrato, caça comum, ranking ou conquista.
var DESAFIOS, CRIATURAS_DESAFIO = montarDesafios()

func montarDesafios() (map[string]Desafio, map[string]Criatura) {
	ds, cs := map[string]Desafio{}, map[string]Criatura{}
	for _, d := range ordemDesafios {
		ds[d.ID] = d
		cs[d.ID] = d.ficha()
	}
	return ds, cs
}

// CombateMinimo é o nível de Combate que o capítulo exige por causa dele.
func (d Desafio) CombateMinimo() int { return d.Nivel - 2 }

// EquipamentoMinimo é a melhor arma e a melhor armadura que o nível exigido já deixa vestir. Vale qualquer
// peça do mesmo nível ou acima.
func (d Desafio) EquipamentoMinimo() (arma, armadura string) {
	return melhorEquipamento(d.CombateMinimo())
}

// ficha calcula vida e ataque para quem chega com o mínimo exigido: assim o desafio acompanha qualquer
// mudança nas armas e armaduras.
func (d Desafio) ficha() Criatura {
	c := CRIATURAS[d.Base]
	arma, armadura := d.EquipamentoMinimo()
	n := float64(d.CombateMinimo())
	golpe := func(ataque, defesa float64) float64 { return ataque * 100 / (100 + defesa*4) }
	c.Nome, c.Nivel = d.Nome, d.Nivel
	c.Defesa = jsRound(0.6 * float64(d.Nivel))
	c.Vida = jsRound(DESAFIO_GOLPES * golpe(4+1.1*n+float64(ITENS[arma].Ataque), float64(c.Defesa)))
	c.Ataque = jsRound(DESAFIO_FORCA * (40 + 8*n) / golpe(1, 0.5*n+float64(ITENS[armadura].Defesa)))
	c.Agressivo, c.Chefe, c.Bando, c.Invoca = true, false, 0, nil
	c.XP, c.Ouro, c.Renasce, c.Saque = 0, [2]int{}, 0, []Saque{}
	if c.Pancada == nil {
		c.Pancada = &Pancada{Cada: 8000, Aviso: 1200, Raio: 1, Forca: 2.2, Onde: "alvo"}
	}
	c.Furia = &Furia{Apos: DESAFIO_FURIA, Forca: 1.8}
	c.Troca = 7000
	c.Falas = &Falas{Inicio: d.Inicio, Ajuda: []string{}, Furia: d.Furia, Queda: d.Queda}
	return c
}

// Valor é o que a vitória soma ao prêmio do capítulo, com o mesmo teto da vitória cheia: um nível.
func (d Desafio) Valor() ValorDaVitoria {
	horas := DESAFIO_MINUTOS / 60.0
	return ValorDaVitoria{
		XP:   minInt(jsRound(horas*CACA_XP_POR_HORA*float64(d.Nivel)), XpDoNivel(d.Nivel+1)-XpDoNivel(d.Nivel)),
		Ouro: int64(jsRound(horas * CACA_OURO_POR_HORA * float64(d.Nivel))),
	}
}

// ComidaRecomendada indica a comida ou poção da faixa deste desafio, sem antecipar itens nem enfraquecer o chefe.
func (d Desafio) ComidaRecomendada() string {
	temVeneno := CRIATURAS[d.Base].Veneno != nil
	switch {
	case d.Nivel >= 39:
		if temVeneno {
			return "Elixir do Eco (corta veneno) ou Peixe-eco assado"
		}
		return "Peixe-eco assado ou Elixir do Eco"
	case d.Nivel >= 26:
		if temVeneno {
			return "Elixir do sal (corta veneno) ou Peixe-lua assado"
		}
		return "Peixe-lua assado ou Elixir do sal"
	case d.Nivel >= 20:
		if temVeneno {
			return "Tônico de arnica (corta veneno) ou Tucunaré assado"
		}
		return "Tucunaré assado ou Tônico de arnica"
	case d.Nivel >= 12:
		if temVeneno {
			return "Poção de vida (corta veneno) ou Dourado assado"
		}
		return "Dourado assado ou Poção de vida"
	default:
		return "Lambari assado ou melhor"
	}
}

// Exigencia escreve o equipamento que a luta pede.
func (d Desafio) Exigencia() string {
	arma, armadura := d.EquipamentoMinimo()
	return fmt.Sprintf("arma de nível %d (%s) e armadura de nível %d (%s), ou melhores", ITENS[arma].Nivel, ITENS[arma].Nome, ITENS[armadura].Nivel, ITENS[armadura].Nome)
}

// FaltaEquipamento diz o que falta vestir para este desafio, ou "" se está pronto.
func (d Desafio) FaltaEquipamento(vestido map[Slot]string) string {
	arma, armadura := d.EquipamentoMinimo()
	falta := []string{}
	if k := vestido[SlotArma]; k == "" || ITENS[k].Nivel < ITENS[arma].Nivel {
		falta = append(falta, fmt.Sprintf("arma de nível %d ou mais (%s)", ITENS[arma].Nivel, ITENS[arma].Nome))
	}
	if k := vestido[SlotArmadura]; k == "" || ITENS[k].Nivel < ITENS[armadura].Nivel {
		falta = append(falta, fmt.Sprintf("armadura de nível %d ou mais (%s)", ITENS[armadura].Nivel, ITENS[armadura].Nome))
	}
	if len(falta) == 0 {
		return ""
	}
	return fmt.Sprintf("Para enfrentar %s, vista %s.", d.Nome, strings.Join(falta, " e "))
}

// lutaDesafio é um desafio em curso.
type lutaDesafio struct {
	id       string // o que vai em CriaturaViva.Evento
	d        Desafio
	c        *CriaturaViva
	ponto    Ponto
	revanche bool           // true se a luta começou como revanche (escala para veteranos; aceita colegas que já venceram o capítulo)
	premiada map[int64]bool // quem está lutando por prêmio de revanche hoje (e gasta fôlego)
	gente    map[int64]bool // quem está de pé na luta
	fora     map[int64]bool // quem caiu ou se afastou: não volta a esta luta
	golpeEm  int64          // último golpe que ele levou
}

// Desafios conduz os minibosses das missões.
type Desafios struct {
	mundo   *Mundo
	lutas   map[string]*lutaDesafio
	seq     int
	pontos  map[string]Ponto
	avisado map[int64]string // quem já leu, neste lugar, por que não pode lutar
	olharEm int64
}

// NewDesafios monta os desafios sobre um mundo.
func NewDesafios(m *Mundo) *Desafios {
	return &Desafios{mundo: m, lutas: map[string]*lutaDesafio{}, pontos: map[string]Ponto{}, avisado: map[int64]string{}}
}

// Ponto é onde o miniboss aparece: um canto aberto do lugar, longe das criaturas agressivas e com o caminho
// mais calmo desde a vila.
func (ds *Desafios) Ponto(d Desafio) Ponto {
	if q, ok := ds.pontos[d.ID]; ok {
		return q
	}
	m := ds.mundo
	l := lugarPorID(d.Lugar)
	type cand struct {
		p    Ponto
		nota float64
	}
	cs := []cand{}
	for y := l.Y - l.Raio; y <= l.Y+l.Raio; y++ {
	casas:
		for x := l.X - l.Raio; x <= l.X+l.Raio; x++ {
			if m.Mapa.Seguro(x, y) {
				continue
			}
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					if !m.Mapa.Livre(x+dx, y+dy) {
						continue casas
					}
				}
			}
			longe := 12
			for _, c := range m.Criaturas {
				if CRIATURAS[c.Tipo].Agressivo {
					longe = minInt(longe, cheb(x, y, c.OrigemX, c.OrigemY))
				}
			}
			cs = append(cs, cand{Ponto{X: x, Y: y}, float64(longe) - 0.1*float64(cheb(x, y, l.X, l.Y))})
		}
	}
	sort.SliceStable(cs, func(a, b int) bool { return cs[a].nota > cs[b].nota })
	q, melhor := Ponto{X: l.X, Y: l.Y}, math.Inf(-1)
	olhados, recusados := []Ponto{}, []Ponto{}
	for _, c := range cs {
		repetido := false
		for _, o := range olhados {
			repetido = repetido || cheb(o.X, o.Y, c.p.X, c.p.Y) < 5
		}
		for _, o := range recusados {
			repetido = repetido || cheb(o.X, o.Y, c.p.X, c.p.Y) < 3
		}
		if repetido {
			continue
		}
		if len(olhados) == 10 {
			break
		}
		rota := m.Mapa.Caminho(m.Mapa.Nascimento.X, m.Mapa.Nascimento.Y, c.p.X, c.p.Y, 1)
		if len(rota) == 0 || m.passaPorChefe(rota) {
			recusados = append(recusados, c.p)
			continue
		}
		olhados = append(olhados, c.p)
		if nota := c.nota - float64(m.agressivasNaRota(rota)); nota > melhor {
			q, melhor = c.p, nota
		}
	}
	ds.pontos[d.ID] = q
	return q
}

// passaPorChefe diz se um chefe enxergaria quem fizesse este caminho. Ele passeia até 4 casas de onde nasceu.
func (m *Mundo) passaPorChefe(rota []int) bool {
	for _, c := range m.chefes {
		for _, k := range rota {
			if cheb(k%m.Mapa.Lado, k/m.Mapa.Lado, c.OrigemX, c.OrigemY) <= VISAO_CRIATURA+4 {
				return true
			}
		}
	}
	return false
}

// agressivasNaRota conta quantas criaturas enxergariam quem fizesse este caminho.
func (m *Mundo) agressivasNaRota(rota []int) int {
	n := 0
	for _, c := range m.Criaturas {
		if !CRIATURAS[c.Tipo].Agressivo {
			continue
		}
		for _, k := range rota {
			if cheb(k%m.Mapa.Lado, k/m.Mapa.Lado, c.OrigemX, c.OrigemY) <= VISAO_CRIATURA {
				n++
				break
			}
		}
	}
	return n
}

// NaEtapa diz se este desafio é a etapa atual de alguma missão do personagem.
func (ds *Desafios) NaEtapa(p *Jogador, id string) bool {
	for _, quadro := range QUADROS {
		if e, _, ok := ds.mundo.Contratos.EtapaEmCurso(p, quadro); ok && e.Tipo == TipoDesafio && e.Alvo == id {
			return true
		}
	}
	return false
}

func origemDoDesafio(id string) (quadro string, cap int, ok bool) {
	for _, q := range QUADROS {
		h, tem := Historias[q]
		if !tem {
			continue
		}
		for n, mi := range h.Missoes {
			for _, e := range mi.Etapas {
				if e.Tipo == TipoDesafio && e.Alvo == id {
					return q, n, true
				}
			}
		}
	}
	return "", 0, false
}

// CapituloVencido diz se o personagem já concluiu o capítulo de missão deste desafio.
func (ds *Desafios) CapituloVencido(p *Jogador, id string) bool {
	q, cap, ok := origemDoDesafio(id)
	return ok && ds.mundo.Contratos.Quadro(p, q).Missao > cap
}

// RevancheVencidaHoje diz se a revanche deste desafio já foi vencida no ciclo atual.
func (ds *Desafios) RevancheVencidaHoje(p *Jogador, id string) bool {
	return p.D.Revanches != nil && p.D.Revanches[id] == ds.mundo.Contratos.Ciclo()
}

// RevanchesHoje conta quantas revanches premiadas o personagem já venceu no ciclo atual.
func (ds *Desafios) RevanchesHoje(p *Jogador) int {
	if p.D.Revanches == nil {
		return 0
	}
	ciclo := ds.mundo.Contratos.Ciclo()
	n := 0
	for _, c := range p.D.Revanches {
		if c == ciclo {
			n++
		}
	}
	return n
}

// RevanchesRestantes informa quantas revanches premiadas ainda restam hoje.
func (ds *Desafios) RevanchesRestantes(p *Jogador) int {
	return maxInt(0, REVANCHES_POR_DIA-ds.RevanchesHoje(p))
}

// RevancheDisponivel diz se o desafio pode ser enfrentado como revanche diária premiada agora.
func (ds *Desafios) RevancheDisponivel(p *Jogador, id string) bool {
	return ds.CapituloVencido(p, id) && !ds.RevancheVencidaHoje(p, id) && ds.RevanchesHoje(p) < REVANCHES_POR_DIA
}

// PodeEnfrentar diz se o desafio é a etapa atual da missão ou uma revanche disponível hoje.
func (ds *Desafios) PodeEnfrentar(p *Jogador, id string) bool {
	return ds.NaEtapa(p, id) || ds.RevancheDisponivel(p, id)
}

// EhRevanche diz se a luta ativa desta entidade conta como revanche premiada para a pessoa (gasta fôlego).
func (ds *Desafios) EhRevanche(eventoID string, p *Jogador) bool {
	l := ds.lutas[eventoID]
	return l != nil && l.gente[p.D.ID] && l.premiada[p.D.ID]
}

// escalaVidaRevanche faz a vida da revanche acompanhar o dano de veteranos acima do nível do desafio.
func escalaVidaRevanche(d Desafio, nivel int) float64 {
	if nivel <= d.Nivel {
		return 1
	}
	return ataqueDeReferencia(nivel) / ataqueDeReferencia(d.Nivel)
}

// escalaForcaRevanche faz o golpe recebido na revanche acompanhar a resistência de veteranos acima do nível do desafio.
func escalaForcaRevanche(d Desafio, nivel int) float64 {
	if nivel <= d.Nivel {
		return 1
	}
	return aguentaDeReferencia(nivel) / aguentaDeReferencia(d.Nivel)
}

// AlternarRevanche marca ou desmarca uma revanche liberada para aparecer no mapa ao jogar à mão.
func (ds *Desafios) AlternarRevanche(p *Jogador, alvo string) Resultado {
	id, ok := Resolver(DESAFIOS, alvo)
	if !ok {
		return Falha("Esse desafio não existe.")
	}
	d := DESAFIOS[id]
	if !ds.CapituloVencido(p, id) {
		return Falha("Conclua primeiro o capítulo dessa missão para liberar a revanche.")
	}
	if ds.RevancheVencidaHoje(p, id) {
		if p.D.RevanchesAtivas != nil && p.D.RevanchesAtivas[id] {
			delete(p.D.RevanchesAtivas, id)
			MarcarEuSujo(p, EuQuadros)
			ds.mundo.mudou(p)
		}
		return Falha(fmt.Sprintf("Você já venceu a revanche de %s hoje. Ela volta na próxima virada do quadro.", d.Nome))
	}
	if p.D.RevanchesAtivas == nil {
		p.D.RevanchesAtivas = map[string]bool{}
	}
	var texto string
	if p.D.RevanchesAtivas[id] {
		delete(p.D.RevanchesAtivas, id)
		texto = fmt.Sprintf("Revanche desmarcada: %s.", d.Nome)
	} else {
		if ds.RevanchesHoje(p) >= REVANCHES_POR_DIA {
			return Falha(fmt.Sprintf("Você já venceu %d revanches premiadas hoje. Elas voltam na próxima virada do quadro.", REVANCHES_POR_DIA))
		}
		p.D.RevanchesAtivas[id] = true
		q := ds.Ponto(d)
		texto = fmt.Sprintf("Revanche marcada no mapa: %s em %s (x %d, y %d).", d.Nome, nomeDo(d.Lugar), q.X, q.Y)
	}
	MarcarEuSujo(p, EuQuadros)
	ds.mundo.mudou(p)
	return Resultado{Ok: true, Valor: texto}
}

// RevanchesDoQuadro lista as revanches já liberadas para o quadro informado.
func (ds *Desafios) RevanchesDoQuadro(p *Jogador, quadro string) []map[string]any {
	h, ok := Historias[quadro]
	if !ok {
		return []map[string]any{}
	}
	limite := ds.mundo.Contratos.Quadro(p, quadro).Missao
	restam := ds.RevanchesRestantes(p)
	out := []map[string]any{}
	for n, mi := range h.Missoes {
		if n >= limite {
			break
		}
		for _, e := range mi.Etapas {
			if e.Tipo != TipoDesafio {
				continue
			}
			vencida := ds.RevancheVencidaHoje(p, e.Alvo)
			out = append(out, map[string]any{
				"id":      e.Alvo,
				"vencida": vencida,
				"ativa":   !vencida && restam > 0 && p.D.RevanchesAtivas[e.Alvo],
			})
		}
	}
	return out
}

func (ds *Desafios) atuais(p *Jogador) []Desafio {
	out := []Desafio{}
	vistos := map[string]bool{}
	for _, quadro := range QUADROS {
		if e, _, ok := ds.mundo.Contratos.EtapaEmCurso(p, quadro); ok && e.Tipo == TipoDesafio {
			out = append(out, DESAFIOS[e.Alvo])
			vistos[e.Alvo] = true
		}
	}
	for _, d := range ordemDesafios {
		if !vistos[d.ID] && p.D.RevanchesAtivas[d.ID] && ds.RevancheDisponivel(p, d.ID) {
			out = append(out, d)
		}
	}
	return out
}

func (ds *Desafios) doGrupo(l *lutaDesafio, p *Jogador) bool {
	g := ds.mundo.Grupos.De(p)
	if g == nil {
		return false
	}
	for _, q := range ds.gente(l) {
		if o := ds.mundo.Grupos.De(q); o != nil && o.ID == g.ID {
			return true
		}
	}
	return false
}

// recusa diz por que a pessoa não pode entrar nesta luta, ou "".
// Em etapa de missão (!l.revanche), só entra quem está na mesma etapa (ninguém carrega capítulo de outro).
// Em revanche (l.revanche), colegas de grupo que já concluíram o capítulo podem ajudar mesmo sem cota premiada.
func (ds *Desafios) recusa(l *lutaDesafio, p *Jogador) string {
	switch {
	case l.gente[p.D.ID]:
		return ""
	case !l.revanche && !ds.NaEtapa(p, l.d.ID):
		return fmt.Sprintf("%s é a missão de outra pessoa.", l.d.Nome)
	case l.revanche && !ds.CapituloVencido(p, l.d.ID):
		return fmt.Sprintf("%s é a revanche de outra pessoa.", l.d.Nome)
	case l.fora[p.D.ID]:
		return "Você já saiu desta luta. Espere ela terminar para tentar de novo."
	case !ds.doGrupo(l, p):
		return "Essa luta é de outro grupo. Quando ela terminar, volte aqui para fazer a sua."
	}
	return l.d.FaltaEquipamento(p.D.Equipado)
}

func (ds *Desafios) entrar(l *lutaDesafio, p *Jogador) {
	if l.gente[p.D.ID] {
		return
	}
	if len(l.gente)+len(l.fora) > 0 {
		escala := 1.0
		if l.revanche {
			escala = escalaVidaRevanche(l.d, ds.mundo.Nivel(p, PericiaCombate))
		}
		mais := math.Round(float64(CRIATURAS_DESAFIO[l.d.ID].Vida) * escala * DESAFIO_POR_EXTRA)
		l.c.VidaMax += mais
		l.c.Vida += mais
		l.c.Mudou |= MudVida | MudMaxVidaLv
		ds.mundo.mudou(l.c)
	}
	l.gente[p.D.ID] = true
	if l.revanche && ds.RevancheDisponivel(p, l.d.ID) {
		l.premiada[p.D.ID] = true
	}
}

// Comecar faz o miniboss aparecer para a pessoa, ou a põe na luta que o grupo já começou ali.
func (ds *Desafios) Comecar(p *Jogador, d Desafio) Resultado {
	m := ds.mundo
	if l := ds.lutaDe(p); l != nil {
		if l.d.ID != d.ID {
			return Falha(fmt.Sprintf("Termine primeiro a luta com %s.", l.d.Nome))
		}
		return Resultado{Ok: true}
	}
	for _, l := range ds.emOrdem() {
		if l.d.ID == d.ID && ds.recusa(l, p) == "" {
			ds.entrar(l, p)
			return Resultado{Ok: true}
		}
	}
	if motivo := ds.motivoSemLuta(p, d); motivo != "" {
		return Falha(motivo)
	}
	if nao := d.FaltaEquipamento(p.D.Equipado); nao != "" {
		return Falha(nao)
	}
	revanche := !ds.NaEtapa(p, d.ID)
	escala := 1.0
	if revanche {
		escala = escalaVidaRevanche(d, m.Nivel(p, PericiaCombate))
	}
	ds.seq++
	q := ds.Ponto(d)
	l := &lutaDesafio{
		id: EVENTO_DESAFIO + strconv.Itoa(ds.seq), d: d, ponto: q, revanche: revanche,
		premiada: map[int64]bool{}, gente: map[int64]bool{}, fora: map[int64]bool{}, golpeEm: m.Agora,
	}
	l.c = m.Surgir(d.ID, q.X, q.Y, l.id, math.Round(float64(CRIATURAS_DESAFIO[d.ID].Vida)*escala))
	ds.lutas[l.id] = l
	ds.entrar(l, p)
	m.Evento(p, "luta", fmt.Sprintf("%s apareceu. Vença sem cair e sem se afastar.", d.Nome))
	return Resultado{Ok: true}
}

func (ds *Desafios) emOrdem() []*lutaDesafio {
	out := make([]*lutaDesafio, 0, len(ds.lutas))
	for _, l := range ds.lutas {
		out = append(out, l)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].c.ID < out[b].c.ID })
	return out
}

func (ds *Desafios) lutaDe(p *Jogador) *lutaDesafio {
	for _, l := range ds.lutas {
		if l.gente[p.D.ID] {
			return l
		}
	}
	return nil
}

func (ds *Desafios) gente(l *lutaDesafio) []*Jogador {
	ids := make([]int64, 0, len(l.gente))
	for id := range l.gente {
		ids = append(ids, id)
	}
	sortIDs(ids)
	out := []*Jogador{}
	for _, id := range ids {
		if p := ds.mundo.Jogadores[id]; p != nil {
			out = append(out, p)
		}
	}
	return out
}

// ===== palco =============================================================

// EntrarNaLuta: mirar no miniboss põe a pessoa na luta, se ela puder estar nela.
func (ds *Desafios) EntrarNaLuta(p *Jogador, id string) Resultado {
	l := ds.lutas[id]
	if l == nil {
		return Falha("Essa luta já acabou.")
	}
	if nao := ds.recusa(l, p); nao != "" {
		return Falha(nao)
	}
	ds.entrar(l, p)
	return Resultado{Ok: true}
}

// Luta diz se a pessoa pode golpear o miniboss.
func (ds *Desafios) Luta(id string, p *Jogador) bool {
	l := ds.lutas[id]
	return l != nil && ds.recusa(l, p) == ""
}

// NaLuta diz se os golpes dele alcançam a pessoa.
func (ds *Desafios) NaLuta(id string, p *Jogador) bool {
	l := ds.lutas[id]
	return l != nil && l.gente[p.D.ID]
}

// AjustarGolpe não muda o golpe de quem luta.
func (ds *Desafios) AjustarGolpe(_ *CriaturaViva, _ *Jogador, dano float64) float64 { return dano }

// Forca cresce na fúria e, em revanches, acompanha a resistência de veteranos acima do nível do desafio.
func (ds *Desafios) Forca(c *CriaturaViva, p *Jogador) float64 {
	f := 1.0
	if c.Furioso {
		f = CRIATURAS_DESAFIO[c.Tipo].Furia.Forca
	}
	if l := ds.lutas[c.Evento]; l != nil && l.revanche && p != nil {
		f *= escalaForcaRevanche(l.d, ds.mundo.Nivel(p, PericiaCombate))
	}
	return f
}

// AoFerir registra o golpe e põe na luta quem veio seguindo o grupo.
func (ds *Desafios) AoFerir(c *CriaturaViva, p *Jogador, _ float64) {
	if l := ds.lutas[c.Evento]; l != nil {
		l.golpeEm = ds.mundo.Agora
		if c.Vida > 0 {
			ds.entrar(l, p)
		}
	}
}

// AoSofrer não é usado.
func (ds *Desafios) AoSofrer(*CriaturaViva, *Jogador, float64) {}

// AoAbater cumpre a etapa de quem chegou de pé ao fim e lutou de verdade.
func (ds *Desafios) AoAbater(c *CriaturaViva) {
	m := ds.mundo
	l := ds.lutas[c.Evento]
	if l == nil {
		return
	}
	venceram := []*Jogador{}
	for _, p := range ds.gente(l) {
		if c.Danos[p.D.ID]/c.VidaMax >= danoDeQuemLutou {
			venceram = append(venceram, p)
		} else {
			m.Evento(p, "aviso", fmt.Sprintf("%s caiu, mas você quase não lutou: a etapa continua.", l.d.Nome))
		}
	}
	m.efeito(c.X, c.Y, map[string]any{"k": "morte", "i": c.ID, "t": c.Tipo})
	m.dizer(c, l.d.Queda)
	ds.fechar(l)
	for _, p := range venceram {
		if ds.NaEtapa(p, l.d.ID) {
			m.Evento(p, "chefe", fmt.Sprintf("Você venceu %s!", l.d.Nome))
			m.Contratos.Registrar(p, TipoDesafio, l.d.ID)
		} else if l.premiada[p.D.ID] && ds.RevancheDisponivel(p, l.d.ID) {
			ds.premiarRevanche(p, l.d, c.X, c.Y)
		} else if l.revanche {
			m.Evento(p, "chefe", fmt.Sprintf("Você ajudou a vencer %s (sem prêmio: limite de %d revanches premiadas por dia ou já vencida hoje).", l.d.Nome, REVANCHES_POR_DIA))
		}
		if e := p.D.Plano; ds.noPasso(p, l.d.ID) {
			e.Avancou = true
			e.anotarPendencia("") // lutou: apaga o "sem luta" de uma volta anterior
			m.proximoPasso(p)
		}
	}
}

func (ds *Desafios) sortearSaqueRevanche(d Desafio, fator float64) (string, int) {
	m := ds.mundo
	if fator <= 0 {
		return "", 0
	}
	if m.sorte() < REVANCHE_EQUIP_CHANCE*fator {
		minNv := maxInt(3, d.CombateMinimo()-7)
		cands := []string{}
		for _, k := range ordemItens {
			it := ITENS[k]
			if it.Tipo == "equipamento" && it.Nivel >= minNv && it.Nivel <= d.Nivel {
				cands = append(cands, k)
			}
		}
		if len(cands) > 0 {
			return cands[int(m.sorte()*float64(len(cands)))], 1
		}
	}
	if m.sorte() < 0.5 {
		saques := CRIATURAS[d.Base].Saque
		if len(saques) > 0 {
			item := saques[int(m.sorte()*float64(len(saques)))].Item
			q := 3 + int(m.sorte()*3) // 3..5
			if ITENS[item].Preco >= 40 {
				q = 1 + int(m.sorte()*2) // 1..2
			}
			return item, m.parcial(float64(q), fator)
		}
	}
	var item string
	var q int
	switch {
	case d.Nivel >= 26:
		if m.sorte() < 0.5 {
			item, q = "peixe_lua_assado", 2+int(m.sorte()*3) // 2..4
		} else {
			item, q = "elixir", 2+int(m.sorte()*2) // 2..3
		}
	case d.Nivel >= 20:
		if m.sorte() < 0.5 {
			item, q = "tucunare_assado", 2+int(m.sorte()*3) // 2..4
		} else {
			item, q = "tonico", 2+int(m.sorte()*2) // 2..3
		}
	case d.Nivel >= 12:
		if m.sorte() < 0.5 {
			item, q = "dourado_assado", 2+int(m.sorte()*3) // 2..4
		} else {
			item, q = "pocao_vida", 2+int(m.sorte()*2) // 2..3
		}
	default:
		item, q = "lambari_assado", 3+int(m.sorte()*3) // 3..5
	}
	return item, m.parcial(float64(q), fator)
}

func (ds *Desafios) premiarRevanche(p *Jogador, d Desafio, x, y int) {
	m := ds.mundo
	if p.D.Revanches == nil {
		p.D.Revanches = map[string]int{}
	}
	p.D.Revanches[d.ID] = m.Contratos.Ciclo()
	delete(p.D.RevanchesAtivas, d.ID)
	rende := m.rendimento(p)
	horas := REVANCHE_MINUTOS / 60.0
	nTeto := minInt(d.Nivel, NIVEL_MAXIMO-1)
	xpBase := minInt(jsRound(horas*CACA_XP_POR_HORA*float64(d.Nivel)), XpDoNivel(nTeto+1)-XpDoNivel(nTeto))
	ouroBase := horas * CACA_OURO_POR_HORA * float64(d.Nivel)
	xp := m.parcial(float64(xpBase), rende.XP)
	ouro := int64(m.parcial(ouroBase, rende.Saque))
	partes := []string{}
	if ouro > 0 {
		m.GanharOuro(p, ouro, "desafios")
		partes = append(partes, fmt.Sprintf("%d de ouro", ouro))
	}
	if xp > 0 {
		m.GanharXp(p, PericiaCombate, xp)
		partes = append(partes, fmt.Sprintf("%d xp de combate", xp))
	}
	if item, qtd := ds.sortearSaqueRevanche(d, rende.Saque); item != "" && qtd > 0 {
		r := m.receberOuDeixar(p, item, qtd, x, y)
		if r > 0 {
			m.efeito(p.X, p.Y, map[string]any{"k": "item", "i": p.ID, "t": item, "q": r})
		}
		suf := ""
		if r < qtd {
			suf = " (ficou no chão)"
		}
		partes = append(partes, fmt.Sprintf("%d× %s%s", qtd, ITENS[item].Nome, suf))
	}
	resumo := "sem saque extra"
	if len(partes) > 0 {
		resumo = strings.Join(partes, ", ")
	}
	m.Evento(p, "premio", fmt.Sprintf("Revanche contra %s: %s.", d.Nome, resumo))
	MarcarEuSujo(p, EuQuadros)
	m.mudou(p)
}

// AoCair tira da luta quem caiu.
func (ds *Desafios) AoCair(p *Jogador) {
	if l := ds.lutaDe(p); l != nil {
		ds.sair(l, p, fmt.Sprintf("Você caiu e %s continua de pé. A próxima tentativa começa do zero: leve %s e confira o equipamento.", l.d.Nome, l.d.ComidaRecomendada()))
	}
}

// ===== andamento =========================================================

func (ds *Desafios) noPasso(p *Jogador, id string) bool {
	e := p.D.Plano
	if e == nil || e.Situacao != "rodando" || e.Indice >= len(e.Plano.Passos) {
		return false
	}
	s := e.Plano.Passos[e.Indice]
	return s.Acao == TipoDesafio && alvoTexto(s) == id
}

// sair tira alguém da luta. Uma tentativa perdida encerra a rotina que a pediu: insistir igual daria no mesmo.
func (ds *Desafios) sair(l *lutaDesafio, p *Jogador, texto string) {
	delete(l.gente, p.D.ID)
	l.fora[p.D.ID] = true
	if p.Agressor == l.c {
		p.Agressor = nil
	}
	if l.c.Alvo == p {
		l.c.Alvo = nil
	}
	if ds.noPasso(p, l.d.ID) {
		fuga := p.D.Fuga
		ds.mundo.EncerrarPlano(p, "falhou", texto)
		ds.mundo.definirFuga(p, fuga) // quem recuava com pouca vida continua recuando
	} else {
		ds.mundo.Evento(p, "luta", texto)
	}
	if len(l.gente) == 0 {
		ds.fechar(l)
	}
}

func (ds *Desafios) fechar(l *lutaDesafio) {
	if ds.lutas[l.id] == nil {
		return
	}
	delete(ds.lutas, l.id)
	for _, p := range ds.mundo.Jogadores {
		if p.Agressor == l.c {
			p.Agressor = nil
		}
	}
	ds.mundo.Remover(l.c)
}

// Tick conduz as lutas em curso e chama o miniboss para quem chega ao lugar jogando à mão.
func (ds *Desafios) Tick() {
	m := ds.mundo
	for _, l := range ds.emOrdem() {
		m.isolar(l.c.ID, func() { ds.passo(l) })
	}
	if m.Agora < ds.olharEm {
		return
	}
	ds.olharEm = m.Agora + 500
	for _, p := range m.Jogadores {
		ds.chegou(p)
	}
}

func (ds *Desafios) chegou(p *Jogador) {
	m := ds.mundo
	if p.RenasceEm != 0 || p.D.Fuga || p.Conexoes == 0 || (p.D.Plano != nil && p.D.Plano.Situacao == "rodando") {
		return
	}
	for _, d := range ds.atuais(p) {
		q := ds.Ponto(d)
		if longe := cheb(p.X, p.Y, q.X, q.Y); longe > DESAFIO_CHEGADA {
			if ds.avisado[p.D.ID] == d.ID && longe > DESAFIO_RAIO {
				delete(ds.avisado, p.D.ID)
			}
			continue
		}
		if ds.lutaDe(p) != nil {
			return
		}
		if r := ds.Comecar(p, d); !r.Ok && ds.avisado[p.D.ID] != d.ID {
			ds.avisado[p.D.ID] = d.ID
			m.Evento(p, "aviso", r.Erro)
		}
		return
	}
}

func (ds *Desafios) passo(l *lutaDesafio) {
	m, c, t := ds.mundo, l.c, ds.mundo.Agora
	for id := range l.gente {
		if m.Jogadores[id] == nil {
			delete(l.gente, id)
			l.fora[id] = true
		}
	}
	for _, p := range ds.gente(l) {
		if p.RenasceEm != 0 || cheb(p.X, p.Y, l.ponto.X, l.ponto.Y) > DESAFIO_RAIO || m.Mapa.Seguro(p.X, p.Y) {
			ds.sair(l, p, fmt.Sprintf("Você se afastou e %s foi embora. A próxima tentativa começa do zero.", l.d.Nome))
		}
	}
	if len(l.gente) == 0 {
		ds.fechar(l)
		return
	}
	if t-l.golpeEm > DESAFIO_PARADO {
		for _, p := range ds.gente(l) {
			ds.sair(l, p, fmt.Sprintf("%s cansou de esperar e foi embora.", l.d.Nome))
		}
		return
	}
	if t < c.LivreEm {
		return
	}
	if c.Aviso != nil {
		m.soltarPancada(c)
		return
	}
	def := CRIATURAS_DESAFIO[l.d.ID]
	if c.LutaDesde != 0 && !c.Furioso && t-c.LutaDesde > int64(def.Furia.Apos) {
		c.Furioso = true
		m.dizer(c, def.Falas.Furia)
		for _, p := range ds.gente(l) {
			m.Evento(p, "luta", def.Nome+" se enfureceu!")
		}
	}
	p := ds.escolher(l)
	if p.Agressor == nil {
		p.Agressor = c
	}
	m.abrirLuta(c)
	m.lutar(c, p)
}

// escolher fica com o alvo por alguns segundos e depois passa para outro, se houver.
func (ds *Desafios) escolher(l *lutaDesafio) *Jogador {
	m, c, gente := ds.mundo, l.c, ds.gente(l)
	if c.Alvo != nil && l.gente[c.Alvo.D.ID] && m.Agora < c.TrocaEm {
		return c.Alvo
	}
	c.TrocaEm = m.Agora + int64(CRIATURAS_DESAFIO[l.d.ID].Troca)
	outros := []*Jogador{}
	for _, p := range gente {
		if p != c.Alvo {
			outros = append(outros, p)
		}
	}
	if len(outros) == 0 {
		outros = gente
	}
	c.Alvo = outros[int(m.sorte()*float64(len(outros)))]
	return c.Alvo
}

// semLuta abre a anotação de um passo de desafio que o plano pulou.
const semLuta = "sem luta: "

// semLutaNoPlano abre o fim de um plano só de desafios em que nenhuma luta aconteceu.
const semLutaNoPlano = "Nenhuma luta aconteceu. "

// motivoSemLuta diz por que o personagem não pode enfrentar o desafio agora, ou "" se pode.
func (ds *Desafios) motivoSemLuta(p *Jogador, d Desafio) string {
	switch {
	case ds.PodeEnfrentar(p, d.ID):
		return ""
	case ds.RevancheVencidaHoje(p, d.ID):
		return fmt.Sprintf("Você já venceu a revanche de %s hoje. Ela volta na próxima virada do quadro.", d.Nome)
	case ds.CapituloVencido(p, d.ID) && ds.RevanchesHoje(p) >= REVANCHES_POR_DIA:
		return fmt.Sprintf("Você já venceu %d revanches premiadas hoje. Elas voltam na próxima virada do quadro.", REVANCHES_POR_DIA)
	}
	return fmt.Sprintf("Enfrentar %s não é a etapa atual de nenhuma missão sua.", d.Nome)
}

// semLutaEmTudo devolve as anotações de um plano em que todos os passos são desafios pulados, ou "".
func (m *Mundo) semLutaEmTudo(p *Jogador, e *EstadoPlano) string {
	for i, passo := range e.Plano.Passos {
		if passo.Acao != "desafio" || !strings.HasPrefix(e.Pendencias[i], semLuta) {
			return ""
		}
	}
	frases := m.pendenciasAoFim(p, e)
	for i, s := range frases {
		frases[i] = "P" + strings.TrimPrefix(s, "p") // cada uma vem depois de um ponto: "Passo 1, ..."
	}
	return strings.Join(frases, " ")
}

// conferirDesafios avisa dos passos de desafio que a execução pularia.
func (m *Mundo) conferirDesafios(p *Jogador, plano Plano, r *[]Conferido) {
	ds := m.Desafios
	if ds == nil {
		return
	}
	emLuta := ds.lutaDe(p)
	revanches := ds.RevanchesHoje(p)
	vistos := map[string]bool{}
	pulados := []Conferido{}
	for n, s := range plano.Passos {
		if s.Acao != "desafio" {
			continue
		}
		d, ok := DESAFIOS[alvoTexto(s)]
		if !ok {
			continue
		}
		anota := func(l *[]Conferido, texto string) {
			*l = append(*l, Conferido{Passo: n + 1, Tipo: AvisoCondicional, Texto: fmt.Sprintf("Passo %d (desafio): %s", n+1, texto)})
		}
		repetido := vistos[d.ID]
		vistos[d.ID] = true
		revanche := repetido || !ds.NaEtapa(p, d.ID)
		if !repetido && emLuta != nil && emLuta.d.ID == d.ID {
			if revanche {
				revanches++
			}
			continue
		}
		if motivo := ds.motivoSemLuta(p, d); motivo != "" {
			anota(&pulados, motivo)
			continue
		}
		switch {
		case repetido:
			anota(r, fmt.Sprintf("o plano já enfrenta %s antes. Se vencer, este passo pode ser pulado.", d.Nome))
		case revanche && revanches >= REVANCHES_POR_DIA:
			anota(r, fmt.Sprintf("com as lutas anteriores do plano, você passa das %d revanches premiadas de hoje, e este passo será pulado.", REVANCHES_POR_DIA))
		case revanche:
			revanches++
		}
	}
	// Só recusa o plano que não faria nada: passos anteriores ou a virada do quadro podem liberar a luta.
	recusar := len(pulados) == len(plano.Passos)
	for _, c := range pulados {
		if recusar {
			c.Tipo = AvisoImpossivel
		} else {
			c.Texto += " O passo será pulado se nada mudar até lá."
		}
		*r = append(*r, c)
	}
}

// passoDesafio é o passo de rotina "desafio": vai ao lugar, chama o miniboss e luta até o fim.
func (m *Mundo) passoDesafio(p *Jogador, e *EstadoPlano, falhar func(string)) {
	ds := m.Desafios
	d, ok := DESAFIOS[alvoTexto(e.Plano.Passos[e.Indice])]
	if !ok {
		falhar("esse desafio não existe.")
		return
	}
	if l := ds.lutaDe(p); l != nil && l.d.ID == d.ID {
		p.Foco = &Foco{Tipo: "atacar", ID: l.c.ID}
		return
	}
	if motivo := ds.motivoSemLuta(p, d); motivo != "" {
		m.Evento(p, "aviso", motivo)
		// Anotação vazia: este passo já lutou numa volta anterior, e pular agora não é pendência.
		if antes, tem := e.Pendencias[e.Indice]; !tem || antes != "" {
			e.anotarPendencia(semLuta + motivo)
		}
		m.proximoPasso(p)
		return
	}
	if nao := d.FaltaEquipamento(p.D.Equipado); nao != "" {
		falhar(nao)
		return
	}
	q := ds.Ponto(d)
	switch m.aproximar(p, q.X, q.Y, DESAFIO_CHEGADA) {
	case "impossivel":
		falhar("não há caminho até lá.")
	case "chegou":
		if p.Agressor == nil && p.D.Vida < 0.95*float64(m.VidaMaxima(p)) {
			p.EsperaAte = m.Agora + 500 // chega inteiro à luta
			return
		}
		if !temComida(p) {
			falhar(fmt.Sprintf("sem comida na mochila, a luta com %s não tem como dar certo.", d.Nome))
			return
		}
		if r := ds.Comecar(p, d); !r.Ok {
			falhar(r.Erro)
		}
	}
}

func temComida(p *Jogador) bool {
	for k, n := range p.D.Mochila {
		if n > 0 && ITENS[k].Cura > 0 {
			return true
		}
	}
	return false
}

// ComoVencer é a linha que explica a luta ao agente.
func (ds *Desafios) ComoVencer(p *Jogador, d Desafio) string {
	q := ds.Ponto(d)
	s := fmt.Sprintf(`%s (nível %d) espera em %s, x %d, y %d. Use o passo {"acao":"desafio","alvo":"%s"} com comida na mochila (recomendado: %s). Exige vestir %s. Cair ou se afastar perde a tentativa`, d.Nome, d.Nivel, nomeDo(d.Lugar), q.X, q.Y, d.ID, d.ComidaRecomendada(), d.Exigencia())
	if nao := d.FaltaEquipamento(p.D.Equipado); nao != "" {
		s += ". Falta: " + strings.TrimSuffix(nao, ".")
	}
	return s
}

// CatalogoDesafios é o que a tela precisa saber de cada miniboss.
func (ds *Desafios) CatalogoDesafios() map[string]any {
	out := map[string]any{}
	for _, d := range ordemDesafios {
		q := ds.Ponto(d)
		out[d.ID] = map[string]any{"base": d.Base, "ficha": CRIATURAS_DESAFIO[d.ID], "lugar": d.Lugar, "x": q.X, "y": q.Y, "exige": d.Exigencia(), "comida": d.ComidaRecomendada()}
	}
	return out
}
