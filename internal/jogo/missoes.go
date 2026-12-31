// As missões do vale: cada quadro tem uma história em capítulos, feita uma única vez por personagem.
// Para escrever um capítulo novo, acrescente-o ao fim da lista (o progresso salvo é a posição nela). No meio,
// só com uma conversão do progresso, como a de Quadro.converterOrdem.
// As etapas são feitas em ordem. Nível exigido, ouro e experiência saem delas (veja contratos.go);
// Itens é o prêmio extra.
package jogo

// Tipos de etapa de uma missão.
const (
	TipoCacar    = "cacar"    // abater criaturas
	TipoEntregar = "entregar" // levar itens
	TipoFabricar = "fabricar" // produzir itens
	TipoVisitar  = "visitar"  // conhecer um lugar
	TipoDesafio  = "desafio"  // vencer, sem cair, o miniboss do capítulo (veja desafios.go)
	TipoEscutar  = "escutar"  // ficar parado num lugar, por tantos segundos seguidos (veja recado.go)
	TipoDizer    = "dizer"    // dizer a um chefe, pelo chat, o que ele espera ouvir (veja recado.go)
)

// REGRA_DESAFIOS marca quem aceitou o capítulo já com as etapas novas no fim. Quem estava no meio dele antes
// termina pelo combinado antigo, com o prêmio antigo.
const REGRA_DESAFIOS = 1

// ORDEM_CAPITULOS marca o quadro cujo progresso já conta os dois capítulos dos níveis 14 a 17, que entraram no
// Moinho Velho e na Porteira antes do capítulo que era o quarto.
const ORDEM_CAPITULOS = 1

// converterOrdem leva, uma vez só, o progresso antigo para a ordem nova: quem já tinha aceitado ou terminado o
// antigo quarto capítulo continua nele, sem voltar aos dois que entraram antes.
func (q *Quadro) converterOrdem(id string) {
	if q.Ordem >= ORDEM_CAPITULOS {
		return
	}
	q.Ordem = ORDEM_CAPITULOS
	if (id == "moinho" || id == "porteira") && (q.Missao > 3 || q.Missao == 3 && q.Etapa != nil) {
		q.Missao += 2
	}
}

// Etapa é um passo de uma missão, feito na ordem em que aparece.
type Etapa struct {
	Tipo       string   `json:"tipo"`
	Alvo       string   `json:"alvo"` // criatura, item ou lugar
	Quantidade int      `json:"quantidade"`
	Texto      string   `json:"texto"` // o que a pessoa diz ao pedir
	Ouve       []string `json:"-"`     // só em escutar: o que se ouve, aos poucos, enquanto se espera
	Nova       bool     `json:"-"`     // entrou depois, no fim do capítulo: não vale para quem já o tinha aceito
}

// Missao é um capítulo da história de um quadro.
type Missao struct {
	Nome     string         `json:"nome"`
	Abertura string         `json:"abertura"`
	Etapas   []Etapa        `json:"etapas"`
	Fim      string         `json:"fim"`
	Itens    map[string]int `json:"itens"`
	Exige    map[string]int `json:"exige,omitempty"` // perícia -> nível mínimo
}

// Historia é a sequência de missões de um quadro, na ordem em que são feitas.
type Historia struct {
	Nome    string   `json:"nome"`
	Quem    string   `json:"quem"`
	Depois  string   `json:"depois"` // a saudação de quem conta, quando a história dele acabou
	Missoes []Missao `json:"missoes"`
}

// MissaoAtual é o capítulo em que o quadro está, só com as etapas que valem para o personagem.
func MissaoAtual(id string, q *Quadro) (Missao, bool) {
	h, ok := Historias[id]
	if !ok || q.Missao < 0 || q.Missao >= len(h.Missoes) {
		return Missao{}, false
	}
	m := h.Missoes[q.Missao]
	if q.Etapa != nil && q.Etapa.Regra < REGRA_DESAFIOS {
		for i, e := range m.Etapas {
			if e.Nova {
				m.Etapas = m.Etapas[:i]
				break
			}
		}
	}
	return m, true
}

// Historias são as histórias dos quadros do vale, por chave do quadro.
var Historias = map[string]Historia{
	"vila": {
		Nome:   "Um sino pequeno",
		Quem:   "Benedito",
		Depois: "Já tocaram hoje. Não fui eu, e é disso que eu gosto.",
		Missoes: []Missao{
			{
				Nome:     "Mãos na massa",
				Abertura: "Quero fundir um sino. Pequeno. Não faça essa cara: primeiro preciso saber se a gente ainda sabe acender um forno sem ajuda.",
				Etapas: []Etapa{
					{Tipo: TipoEntregar, Alvo: "minerio_cobre", Quantidade: 110, Texto: "Cobre serve para errar. E eu vou errar bastante."},
					{Tipo: TipoFabricar, Alvo: "barra_cobre", Quantidade: 40, Texto: "Agora você. Um sineiro que não sabe fundir só sabe bater."},
					{Tipo: TipoEntregar, Alvo: "barra_cobre", Quantidade: 40, Texto: "Deixe na bancada. Quero ver onde a sua mão tremeu."},
				},
				Fim:   "Tortas, mas são nossas. Foi alguém que fez, e dá para saber quem.",
				Itens: map[string]int{"lambari_assado": 8},
			},
			{
				Nome:     "Molde e fogo",
				Abertura: "O molde racha se o fogo for impaciente. Preciso de lenha que queime devagar e de ferro para a armação.",
				Etapas: []Etapa{
					{Tipo: TipoEntregar, Alvo: "madeira_carvalho", Quantidade: 185, Texto: "Carvalho. Pinho estala, e susto entorta molde."},
					{Tipo: TipoFabricar, Alvo: "barra_ferro", Quantidade: 70, Texto: "A armação tem de aguentar o peso sem reclamar."},
					{Tipo: TipoEntregar, Alvo: "barra_ferro", Quantidade: 70, Texto: "Agora, sim, tem jeito de coisa séria."},
					{Tipo: TipoDesafio, Alvo: "rebenta_forno", Quantidade: 1, Texto: "Um goblin anda quebrando forno para levar a brasa. O nosso é o próximo. Vá até ele antes, e volte de pé.", Nova: true},
				},
				Fim:   "Anselmo passou a noite ao lado do forno. Ninguém pediu. Ele disse que forno sem dono assa a casa.",
				Itens: map[string]int{"picareta_ferro": 1},
			},
			{
				Nome:     "O metal que soa",
				Abertura: "Sino de cobre faz barulho. Para soar, tem de ser prata-lua. Vá até as minas e escute antes de quebrar qualquer coisa.",
				Etapas: []Etapa{
					{Tipo: TipoVisitar, Alvo: "minas", Quantidade: 1, Texto: "Encoste a mão na parede. Se tremer no ritmo de picareta, é golem. Se não tremer, é veio."},
					{Tipo: TipoFabricar, Alvo: "barra_lua", Quantidade: 115, Texto: "Bata uma na outra, de leve. Ouviu? É por isso."},
					{Tipo: TipoEntregar, Alvo: "barra_lua", Quantidade: 115, Texto: "Devagar. Não quero que soe antes da hora."},
					{Tipo: TipoEntregar, Alvo: "flor_noturna", Quantidade: 70, Texto: "Flor do brejo, para o banho do metal. Sem ela a prata-lua escurece.", Nova: true},
					{Tipo: TipoDesafio, Alvo: "surdo", Quantidade: 1, Texto: "Tem um golem nas minas que bate sem parar e não ouve ninguém. Com ele batendo, sino nenhum afina.", Nova: true},
				},
				Fim:   "Está pronto e cabe numa mão. Pendurei sem corda: quem quiser tocar vai ter de subir até lá. Todas as vezes.",
				Itens: map[string]int{"elixir": 5},
			},
			{
				Nome:     "Quem sobe para tocar",
				Abertura: "O sino toca porque alguém sobe. Só que a torre foi feita para olhar, não para tocar, e balança a cada batida.",
				Etapas: []Etapa{
					{Tipo: TipoEntregar, Alvo: "madeira_cedro", Quantidade: 80, Texto: "Cedro dos picos para a escada. É madeira que não conheceu Toada, não tem costume nenhum."},
					{Tipo: TipoEntregar, Alvo: "carapaca", Quantidade: 30, Texto: "Carapaça da costa, para o badalo. Pedra roxa eu não ponho dentro de sino. Nem uma lasca."},
					{Tipo: TipoFabricar, Alvo: "barra_lua", Quantidade: 40, Texto: "Prata-lua para o corrimão. Se alguém escorregar lá em cima, eu quero ouvir daqui."},
					{Tipo: TipoEntregar, Alvo: "barra_lua", Quantidade: 40, Texto: "Um palmo de corrimão em cada degrau. Assim ninguém tem desculpa para não subir."},
					{Tipo: TipoDesafio, Alvo: "sineiro", Quantidade: 1, Texto: "Nas ruínas tem um que ouviu o nosso e começou a tocar junto. Só que a torre dele não existe mais. Vá dizer que a hora já passou."},
				},
				Fim:   "Subi hoje de tarde, toquei uma vez e desci. Amanhã alguém vai ter de lembrar de subir. Era isso que eu queria.",
				Itens: map[string]int{"barra_estelar": 4, "nucleo_gelo": 1},
			},
		},
	},
	"moinho": {
		Nome:   "A roda travada",
		Quem:   "Filomena",
		Depois: "A mesa está posta, pode se servir. A farinha continua um pouco grossa, e eu continuo orgulhosa.",
		Missoes: []Missao{
			{
				Nome:     "Paiol aberto",
				Abertura: "Antes da colheita eu preciso de um paiol que feche. Hoje quem manda nele são os ratos.",
				Etapas: []Etapa{
					{Tipo: TipoCacar, Alvo: "rato", Quantidade: 60, Texto: "Primeiro os ratos. Os de fora, que são os que chamam os outros."},
					{Tipo: TipoEntregar, Alvo: "madeira_pinho", Quantidade: 155, Texto: "Agora tábua. Buraco tapado com conversa eles roem."},
				},
				Fim:   "Fechou. Escute que beleza: nada.",
				Itens: map[string]int{"pao": 12},
			},
			{
				Nome:     "No mesmo compasso",
				Abertura: "Reparou que as gosmas pulam todas igual? Minha avó dizia que é passo de gente. De gente correndo.",
				Etapas: []Etapa{
					{Tipo: TipoCacar, Alvo: "gosma", Quantidade: 135, Texto: "Tire essas do canteiro. E conte o compasso, se conseguir."},
					{Tipo: TipoEntregar, Alvo: "erva_sol", Quantidade: 255, Texto: "Chá para a roça inteira. Ninguém dormiu direito."},
					{Tipo: TipoVisitar, Alvo: "brejo", Quantidade: 1, Texto: "Dizem que elas vêm de lá. Vá ver, e volte para me contar. Não precisa entrar fundo."},
					{Tipo: TipoDesafio, Alvo: "gosma_mae", Quantidade: 1, Texto: "Então é ela que marca o passo. Uma gosma do tamanho de uma mesa. Pare o compasso.", Nova: true},
				},
				Fim:   "O brejo também tem compasso, então. Bom, já sei de onde vem. Quem corria, e para onde, é outra pergunta.",
				Itens: map[string]int{"pocao_vida": 3},
			},
			{
				Nome:     "Que continue travada",
				Abertura: "A trava da roda está gasta. Teve quem dissesse: “deixa rodar, Filomena, mói sozinha”. Moía mesmo. É por isso que está travada.",
				Etapas: []Etapa{
					{Tipo: TipoCacar, Alvo: "lobo", Quantidade: 140, Texto: "O ferreiro não vem enquanto os lobos estiverem na estrada."},
					{Tipo: TipoFabricar, Alvo: "barra_ferro", Quantidade: 65, Texto: "Trava nova, de ferro. A de madeira aguentou mais de cem anos."},
					{Tipo: TipoEntregar, Alvo: "barra_ferro", Quantidade: 65, Texto: "Segure a roda enquanto eu bato. Sentiu o puxão? Ela ainda quer ir."},
					{Tipo: TipoEntregar, Alvo: "dourado", Quantidade: 60, Texto: "Dourado do brejo. Lobo velho não larga da estrada sem um agrado, e você vai precisar que ele venha.", Nova: true},
					{Tipo: TipoDesafio, Alvo: "tres_patas", Quantidade: 1, Texto: "O mais velho deles veio até a roda ontem. Três patas e nenhum medo. Resolva isso com ele, longe daqui.", Nova: true},
				},
				Fim:   "Pronto. Amanhã a gente mói à mão, e depois de amanhã também.",
				Itens: map[string]int{"manto_seda": 1},
			},
			{
				Nome:     "Pedra picada",
				Abertura: "A mó gastou. Pedra de moinho se pica à mão, sulco por sulco, e o ferro que eu tenho só faz cócega nela.",
				Etapas: []Etapa{
					{Tipo: TipoEntregar, Alvo: "hulha", Quantidade: 130, Texto: "Hulha das minas. Lenha não esquenta o bastante para fazer aço."},
					{Tipo: TipoFabricar, Alvo: "barra_aco", Quantidade: 60, Texto: "Agora o aço, para os picões. Cada sulco cega um."},
					{Tipo: TipoEntregar, Alvo: "barra_aco", Quantidade: 60, Texto: "Escute a pedra enquanto eu bato. Quando ela para de reclamar, o sulco está fundo."},
					{Tipo: TipoEntregar, Alvo: "seda", Quantidade: 60, Texto: "E seda para a peneira. Farinha com pedra dentro ninguém perdoa."},
				},
				Fim:   "Está torta de um lado. Fui eu que fiz, então eu sei qual. No tempo em que moía sozinha, ninguém sabia nem que a pedra gastava.",
				Itens: map[string]int{"picareta_aco": 1},
			},
			{
				Nome:     "Mesa na estrada",
				Abertura: "Fico pensando em quem corria por aqui. Correu no meio da minha roça e ninguém lhe deu nem um pão. Quero uma mesa na beira da estrada.",
				Etapas: []Etapa{
					{Tipo: TipoEntregar, Alvo: "madeira_aroeira", Quantidade: 110, Texto: "Aroeira, que pega chuva e não apodrece. A mesa vai ficar do lado de fora."},
					{Tipo: TipoEntregar, Alvo: "hulha", Quantidade: 190, Texto: "Forno aceso a noite inteira. Eu fico junto, não se preocupe."},
					{Tipo: TipoDesafio, Alvo: "papa_farinha", Quantidade: 1, Texto: "Um urso sentiu o cheiro e já levou duas fornadas. Está no bosque, de barriga cheia. Ensine a ele que a mesa é de quem passa."},
				},
				Fim:   "De manhã faltavam três pães, e tinha uma flor em cima da toalha. Não sei quem foi. Amanhã eu ponho a mesa de novo.",
				Itens: map[string]int{"tucunare_assado": 15, "pocao_vida": 5},
				Exige: map[string]int{string(PericiaMineracao): 17},
			},
			{
				Nome:     "Farinha para longe",
				Abertura: "Mói-se devagar, mas sobrou. A primeira carroça de farinha feita à mão sai esta semana, e o caminho não ajuda.",
				Etapas: []Etapa{
					{Tipo: TipoCacar, Alvo: "rondante", Quantidade: 80, Texto: "A bruma da grota fica com quem passa. Abra caminho para a carroça."},
					{Tipo: TipoEntregar, Alvo: "arnica", Quantidade: 90, Texto: "Arnica, para o ombro de quem mói. Agora a gente sente o que a roda sentia."},
					{Tipo: TipoEntregar, Alvo: "tucunare", Quantidade: 80, Texto: "E peixe para o carroceiro. Viagem com fome vira viagem de volta."},
					{Tipo: TipoDesafio, Alvo: "moedor", Quantidade: 1, Texto: "De noite ainda ouço moer, e não é aqui. Vem da Pedreira Velha: um golem, fazendo pó de pedra desde que a nossa roda parou. Trave esse também."},
				},
				Fim:   "A carroça voltou vazia e com um bilhete: “veio um pouco grossa”. Grossa! Guardei o bilhete. Reclamação é sinal de que alguém provou.",
				Itens: map[string]int{"foice_lua": 1, "elixir": 4},
			},
		},
	},
	"porteira": {
		Nome:   "Metade da matilha",
		Quem:   "Gaspar",
		Depois: "A porteira está fechada, mas sem tranca. Eles já sabem esperar.",
		Missoes: []Missao{
			{
				Nome:     "Lenha antes do frio",
				Abertura: "O inverno desce dos picos sem avisar. Ajude a encher o galpão, e depois a gente fala dos lobos.",
				Etapas: []Etapa{
					{Tipo: TipoEntregar, Alvo: "madeira_pinho", Quantidade: 170, Texto: "Para cada árvore que cair, eu planto outra. Trato meu com o Pinheiral."},
					{Tipo: TipoCacar, Alvo: "rato", Quantidade: 55, Texto: "Agora os ratos, que já estão morando na lenha nova."},
				},
				Fim:   "Galpão cheio. Pode ficar com um machado, você já sabe para que lado ele corta.",
				Itens: map[string]int{"machado_tosco": 1, "pao": 6},
			},
			{
				Nome:     "Os que ficaram",
				Abertura: "Esses lobos já tiveram casa, sabia? Uns subiram atrás do dono. Os daqui não quiseram.",
				Etapas: []Etapa{
					{Tipo: TipoVisitar, Alvo: "bosque", Quantidade: 1, Texto: "Vá olhar de perto. Conte quantos são antes de levantar a espada."},
					{Tipo: TipoCacar, Alvo: "lobo", Quantidade: 75, Texto: "São muitos descendo até a porteira, e toda noite vêm mais. Se precisar, vá buscar no bosque, mas não passe da conta."},
					{Tipo: TipoEntregar, Alvo: "presa", Quantidade: 30, Texto: "Penduro na entrada. Lobo entende recado."},
					{Tipo: TipoDesafio, Alvo: "orelha_rasgada", Quantidade: 1, Texto: "Esse não entendeu o recado. É o da orelha rasgada. Olhe nos olhos dele e não caia.", Nova: true},
				},
				Fim:   "Ontem um deles sentou do outro lado da cerca e ficou olhando. Não empurrou. Já é alguma coisa.",
				Itens: map[string]int{"machado_ferro": 1},
			},
			{
				Nome:     "Uma porteira nova",
				Abertura: "A porteira é mais velha que a cerca, e agora cedeu. Vou fazer outra, igual, no mesmo lugar. Igual não: com a minha mão.",
				Etapas: []Etapa{
					{Tipo: TipoCacar, Alvo: "aranha", Quantidade: 75, Texto: "A pilha de carvalho virou ninho. Limpe para mim."},
					{Tipo: TipoEntregar, Alvo: "madeira_carvalho", Quantidade: 225, Texto: "Carvalho do bom. É para os meus netos reclamarem dela."},
					{Tipo: TipoEntregar, Alvo: "couro", Quantidade: 60, Texto: "Dobradiça de couro não range. Quem chega de noite agradece."},
					{Tipo: TipoEntregar, Alvo: "minerio_ferro", Quantidade: 70, Texto: "Ferro das minas, para os cravos. Madeira segura madeira, mas não segura teimoso.", Nova: true},
					{Tipo: TipoDesafio, Alvo: "fiandeira", Quantidade: 1, Texto: "A mãe do ninho voltou para o bosque e está tecendo entre os carvalhos novos. Vá você, que já conhece as filhas.", Nova: true},
				},
				Fim:   "Feche quando sair. E abra quando voltar, que é a parte que o povo esquece.",
				Itens: map[string]int{"cota_ferro": 1},
			},
			{
				Nome:     "Mourão de aroeira",
				Abertura: "A porteira ficou boa. A cerca é que não acompanhou. Mourão tem de ser de aroeira: dura mais do que quem finca.",
				Etapas: []Etapa{
					{Tipo: TipoVisitar, Alvo: "bosque", Quantidade: 1, Texto: "Antes de derrubar, ande por lá. A mais velha, deixe em pé. Você vai saber qual é."},
					{Tipo: TipoEntregar, Alvo: "madeira_aroeira", Quantidade: 170, Texto: "Um mourão a cada seis passos. Para cada um, eu já separei uma muda."},
					{Tipo: TipoCacar, Alvo: "goblin", Quantidade: 55, Texto: "Os goblins arrancam as mudas de noite. Dizem que árvore em fila é coleira. Afaste-os até elas pegarem."},
				},
				Fim:   "Plantei as mudas fora de fila, de propósito. Não arrancaram mais nenhuma. Era só perguntar, pelo jeito.",
				Itens: map[string]int{"machado_aco": 1},
			},
			{
				Nome:     "Os dois lados da cerca",
				Abertura: "Desceu um lobo dos picos. Branco. Os daqui não atacam e não fogem: ficam olhando, como quem tenta lembrar de um parente.",
				Etapas: []Etapa{
					{Tipo: TipoEntregar, Alvo: "madeira_aroeira", Quantidade: 210, Texto: "Primeiro a cerca do norte. Se a briga vier, que não venha para cima das casas."},
					{Tipo: TipoFabricar, Alvo: "barra_ferro", Quantidade: 60, Texto: "E ferro para as trancas. Não é para prender ninguém, é para eu poder dormir."},
					{Tipo: TipoEntregar, Alvo: "barra_ferro", Quantidade: 60, Texto: "Isso. Tranca boa é a que abre fácil do lado certo."},
					{Tipo: TipoDesafio, Alvo: "desgarrado", Quantidade: 1, Texto: "Ele está no bosque, e está com medo. Lobo com medo é pior do que lobo com fome. Canse-o, e não caia."},
				},
				Fim:   "Voltou mancando e deitou do lado de lá. O da cerca deitou do lado de cá. Tirei a tranca. Metade com metade, eles que se entendam.",
				Itens: map[string]int{"foice_aco": 1, "elixir": 3},
				Exige: map[string]int{string(PericiaCorte): 17},
			},
			{
				Nome:     "Os que subiram",
				Abertura: "Lembra dos lobos que foram atrás do dono? O da cerca agora uiva virado para os picos. E, de uns dias para cá, respondem.",
				Etapas: []Etapa{
					{Tipo: TipoVisitar, Alvo: "picos", Quantidade: 1, Texto: "Suba e escute. Quero saber se é resposta ou se é só o vento."},
					{Tipo: TipoCacar, Alvo: "lobo_branco", Quantidade: 75, Texto: "Os mais bravos não deixam os outros descerem, e não são poucos. Vá tirando do caminho até sobrar passagem."},
					{Tipo: TipoEntregar, Alvo: "tucunare", Quantidade: 110, Texto: "Tucunaré, que lobo fareja de longe. Vou deixar um rastro até aqui embaixo."},
					{Tipo: TipoDesafio, Alvo: "sem_coleira", Quantidade: 1, Texto: "Falta a que manda ficar. Tem marca de coleira no pescoço, mas a coleira ela mesma roeu. Não precisa odiar. Precisa ficar de pé."},
				},
				Fim:   "Desceram três. Os da cerca foram cheirar, e ninguém brigou. Deixei a porteira aberta esta noite. Uma vez só.",
				Itens: map[string]int{"madeira_cedro": 25},
				Exige: map[string]int{string(PericiaPesca): 22},
			},
		},
	},
	"ladeira": {
		Nome:   "Vizinhos de pedra",
		Quem:   "Eulália",
		Depois: "As escoras estão firmes, as nossas e as de lá. Hoje foi a vez deles de deixar o pão.",
		Missoes: []Missao{
			{
				Nome:     "Lamparinas",
				Abertura: "Mina escura é mina que engole gente. Vamos começar pela luz.",
				Etapas: []Etapa{
					{Tipo: TipoCacar, Alvo: "gosma", Quantidade: 50, Texto: "Elas apagam as lamparinas quando escorrem. Limpe a galeria."},
					{Tipo: TipoEntregar, Alvo: "minerio_cobre", Quantidade: 145, Texto: "Agora o cobre. Uma lamparina para cada curva."},
				},
				Fim:   "Dá para ver o fundo. É mais longe do que eu pensava.",
				Itens: map[string]int{"picareta_tosca": 1, "lambari_assado": 8},
			},
			{
				Nome:     "De quem é a mina",
				Abertura: "Os goblins dizem que moravam aqui antes. Meu avô dizia que era mentira. Ele dizia rápido demais.",
				Etapas: []Etapa{
					{Tipo: TipoCacar, Alvo: "goblin", Quantidade: 70, Texto: "Os que descem armados eu não posso deixar passar."},
					{Tipo: TipoVisitar, Alvo: "acampamento", Quantidade: 1, Texto: "Vá ver como vivem. Repare nas fogueiras: nunca no mesmo lugar."},
					{Tipo: TipoEntregar, Alvo: "minerio_ferro", Quantidade: 135, Texto: "Ferro para as escoras. Deixe a galeria do norte como está. Essa não é nossa."},
					{Tipo: TipoDesafio, Alvo: "capataz", Quantidade: 1, Texto: "Um deles manda nos outros e não quer conversa. Se ele cair, os outros param para ouvir.", Nova: true},
				},
				Fim:   "Deixei uma picareta na boca da galeria do norte. De manhã não estava mais lá. Tinha um pão no lugar.",
				Itens: map[string]int{"picareta_ferro": 1},
			},
			{
				Nome:     "Fim do expediente",
				Abertura: "Tem golem cavando para o lado das casas. Não é maldade. Ninguém nunca disse a eles que podiam parar.",
				Etapas: []Etapa{
					{Tipo: TipoCacar, Alvo: "golem", Quantidade: 60, Texto: "Pare os que vêm na nossa direção. São muitos, e não param sozinhos."},
					{Tipo: TipoEntregar, Alvo: "nucleo", Quantidade: 12, Texto: "Quero os núcleos. Encoste um no ouvido: ainda está batendo ponto."},
					{Tipo: TipoEntregar, Alvo: "barra_ferro", Quantidade: 45, Texto: "E agora uma parede, para o próximo ter de dar a volta."},
					{Tipo: TipoEntregar, Alvo: "madeira_brasa", Quantidade: 60, Texto: "Pau-brasa, para um fogo que não faça fumaça lá embaixo. Você vai precisar enxergar.", Nova: true},
					{Tipo: TipoDesafio, Alvo: "primeiro_turno", Quantidade: 1, Texto: "Falta o primeiro que começou a cavar. Os outros só copiam. Diga a ele que acabou.", Nova: true},
				},
				Fim:   "Guardei os núcleos num pano, longe da pedra. Pararam de bater hoje cedo. Eu disse a eles que podiam.",
				Itens: map[string]int{"picareta_lua": 1},
			},
			{
				Nome:     "Galeria do norte",
				Abertura: "Continuo deixando coisas na boca da galeria do norte, e continuam sumindo. Ontem deixaram um recado: as nossas escoras não prestam. Têm razão.",
				Etapas: []Etapa{
					{Tipo: TipoFabricar, Alvo: "barra_aco", Quantidade: 55, Texto: "Aço, desta vez. Ferro avisa antes de ceder, mas avisa tarde."},
					{Tipo: TipoEntregar, Alvo: "barra_aco", Quantidade: 55, Texto: "Metade é para nós. A outra metade eu esqueço na galeria do norte."},
					{Tipo: TipoEntregar, Alvo: "arnica", Quantidade: 90, Texto: "Arnica, que nasce aqui mesmo entre as pedras. Escorar acaba com o ombro. Separe um punhado para o norte: ombro eles também têm."},
					{Tipo: TipoDesafio, Alvo: "quebra_escora", Quantidade: 1, Texto: "Tem um goblin que não aceita escora nenhuma, nem a deles. Diz que teto alheio tem mais é que cair. Pare esse antes que ele acerte."},
				},
				Fim:   "De manhã a galeria do norte estava escorada. Cada viga de um jeito, nenhuma igual à outra. Não caiu nenhuma.",
				Itens: map[string]int{"barra_lua": 15},
			},
		},
	},
	"atalaia": {
		Nome:   "Nomes na pedra",
		Quem:   "Venâncio",
		Depois: "Esta noite a vigia já tem quem assuma, e amanhã será outra pessoa. É assim que se guarda uma estrada.",
		Missoes: []Missao{
			{
				Nome:     "Torre em pé",
				Abertura: "Um posto de vigia que balança com o vento vigia pouco. Dê uma mão antes que anoiteça.",
				Etapas: []Etapa{
					{Tipo: TipoCacar, Alvo: "aranha", Quantidade: 35, Texto: "A torre está toda tecida. Bonito, até. Limpe."},
					{Tipo: TipoEntregar, Alvo: "madeira_carvalho", Quantidade: 70, Texto: "Estacas para a paliçada."},
				},
				Fim:   "Agora dá para subir sem rezar.",
				Itens: map[string]int{"dourado_assado": 5},
			},
			{
				Nome:     "Olhos na estrada",
				Abertura: "Alguém conta as nossas rondas. Quando a gente muda a hora, eles mudam também.",
				Etapas: []Etapa{
					{Tipo: TipoCacar, Alvo: "goblin", Quantidade: 55, Texto: "Os batedores, primeiro."},
					{Tipo: TipoCacar, Alvo: "arqueiro", Quantidade: 55, Texto: "Agora os que atiram das pedras. Use as árvores."},
					{Tipo: TipoEntregar, Alvo: "barra_ferro", Quantidade: 35, Texto: "Pontas de lança. Continuo esperando não precisar."},
					{Tipo: TipoDesafio, Alvo: "olho_so", Quantidade: 1, Texto: "Quem conta as rondas é um só. Um olho só. Ele nunca mudou de pedra: nunca precisou.", Nova: true},
				},
				Fim:   "Aprendi com eles: agora cada ronda sai por um caminho.",
				Itens: map[string]int{"espada_ferro": 1},
			},
			{
				Nome:     "O segundo anel",
				Abertura: "Os que marcham das ruínas eram a guarda de uma cidade. Trago de volta quem consigo. Precisa de respeito, e de alguém que bata forte.",
				Etapas: []Etapa{
					{Tipo: TipoCacar, Alvo: "esqueleto", Quantidade: 90, Texto: "Eles erguem a arma bem alto. Saia da frente e termine depressa."},
					{Tipo: TipoEntregar, Alvo: "osso", Quantidade: 70, Texto: "Traga o que puder. Cada um ganha uma pedra."},
					{Tipo: TipoVisitar, Alvo: "ruinas", Quantidade: 1, Texto: "Vá até lá e leia os nomes no muro de dentro. Os que ainda der para ler."},
					{Tipo: TipoEntregar, Alvo: "flor_noturna", Quantidade: 80, Texto: "Flores do brejo para as pedras. É o que se fazia, no tempo deles.", Nova: true},
					{Tipo: TipoDesafio, Alvo: "porta_estandarte", Quantidade: 1, Texto: "Um ainda carrega a bandeira. Enquanto ela estiver de pé, o resto não descansa.", Nova: true},
				},
				Fim:   "Uma fileira inteira de pedras novas. Em onze delas já tem nome.",
				Itens: map[string]int{"elixir": 4},
			},
			{
				Nome:     "Troca de turno",
				Abertura: "Falta um. O que comanda. Não vai sozinho quem tem juízo: chame gente.",
				Etapas: []Etapa{
					{Tipo: TipoCacar, Alvo: "guardiao", Quantidade: 1, Texto: "Ele vai perguntar quem assume o turno. Alguém devia responder."},
				},
				Fim:   "Deixei uma pedra sem nome ao lado das outras. Um dia alguém descobre qual é. Até lá, a vigia desta noite é minha.",
				Itens: map[string]int{"cota_lua": 1, "pocao_vida": 10},
			},
		},
	},
	"pouso": {
		Nome:   "O que o brejo diz",
		Quem:   "Anastácia",
		Depois: "Sente onde quiser, até na janela do oeste. De lá, agora, só se ouve sapo.",
		Missoes: []Missao{
			{
				Nome:     "Casa cheia",
				Abertura: "Três caravanas numa noite e a despensa vazia. Se ajudar, a sopa é por conta da casa.",
				Etapas: []Etapa{
					{Tipo: TipoEntregar, Alvo: "lambari", Quantidade: 160, Texto: "Peixe. Muito. Tropeiro come por três."},
					{Tipo: TipoCacar, Alvo: "gosma", Quantidade: 55, Texto: "E tire as gosmas da porta, que as mulas empacaram."},
				},
				Fim:   "Dormiram todos. Quer dizer, quase todos. Um acordou falando.",
				Itens: map[string]int{"lambari_assado": 15},
			},
			{
				Nome:     "Sono pesado",
				Abertura: "Quem dorme virado para o oeste acorda dizendo coisas. Sempre as mesmas. Quero saber se é a casa ou se é o brejo.",
				Etapas: []Etapa{
					{Tipo: TipoVisitar, Alvo: "brejo", Quantidade: 1, Texto: "Fique um pouco por lá, em silêncio. Não responda, se ouvir."},
					{Tipo: TipoEntregar, Alvo: "flor_noturna", Quantidade: 180, Texto: "Traga da lama onde o som é mais claro. Lá ela nasce mais cerrada."},
					{Tipo: TipoEntregar, Alvo: "seda", Quantidade: 90, Texto: "Vou forrar a parede do oeste."},
					{Tipo: TipoDesafio, Alvo: "tecela_do_oeste", Quantidade: 1, Texto: "A seda que você trouxe não era só teia. Alguém tece virado para cá. Vá ao brejo e acorde essa aranha.", Nova: true},
				},
				Fim:   "Com a parede forrada, dormiram. Mas uma criança anotou o que ouviu antes. “A estrada ainda arde, vou pelo sul.” Que estrada?",
				Itens: map[string]int{"pocao_vida": 8},
			},
			{
				Nome:     "Recado sem dono",
				Abertura: "Juntei os papéis de quem acordou falando. Não são sonhos. É um recado, e foi decorado por alguém que tinha medo de esquecer.",
				Etapas: []Etapa{
					{Tipo: TipoCacar, Alvo: "esqueleto", Quantidade: 100, Texto: "Um deles bate à porta toda noite. Abra caminho até a estrada."},
					{Tipo: TipoVisitar, Alvo: "ruinas", Quantidade: 1, Texto: "O recado é para lá, disso tenho certeza. Veja se ainda há quem receba."},
					{Tipo: TipoEntregar, Alvo: "flor_noturna", Quantidade: 250, Texto: "Quero ouvir a noite inteira, sem dormir e sem medo. Para isso preciso de muito chá."},
					{Tipo: TipoEntregar, Alvo: "minerio_lua", Quantidade: 50, Texto: "Prata-lua, para forrar a lata. Recado desses atravessa ferro.", Nova: true},
					{Tipo: TipoDesafio, Alvo: "mensageiro", Quantidade: 1, Texto: "Achei quem decorou o recado. Ainda anda pela grota, tentando chegar. Não vai parar por bem.", Nova: true},
				},
				Fim:   "Falta um pedaço, e o que falta é o nome. Guardei tudo numa lata. Recado não estraga.",
				Itens: map[string]int{"elixir": 5},
			},
			{
				Nome:     "A volta pelo sul",
				Abertura: "O recado diz: “vou pelo sul”. Fui ver no mapa. Quem sai das ruínas pelo sul vai dar no brejo. Quero saber se passou mais alguém.",
				Etapas: []Etapa{
					{Tipo: TipoVisitar, Alvo: "costa", Quantidade: 1, Texto: "Comece pela costa. Quem foge do fogo procura água."},
					{Tipo: TipoCacar, Alvo: "caranguejo", Quantidade: 75, Texto: "Eles se juntam onde a areia guarda pegada velha. Afaste os que puder."},
					{Tipo: TipoEntregar, Alvo: "lirio_sal", Quantidade: 100, Texto: "Lírio-de-sal, para o chá de quem dorme virado para o oeste. A flor-noturna já não basta."},
					{Tipo: TipoDesafio, Alvo: "voz_da_lama", Quantidade: 1, Texto: "No brejo, uma gosma aprendeu o recado e repete tudo trocado. Enquanto ela falar, não escuto o resto."},
				},
				Fim:   "Agora dá para ouvir melhor. Era uma pessoa só, e ia com pressa. Continua faltando o nome, mas já sei onde ele parou.",
				Itens: map[string]int{"vara_lua": 1, "elixir": 6},
			},
			{
				Nome:     "Recado entregue",
				Abertura: "A lata está cheia e não serve de nada em cima da minha prateleira. Leve o recado. O nome você vai ter de achar, porque eu não achei.",
				Etapas: []Etapa{
					{Tipo: TipoEscutar, Alvo: "brejo", Quantidade: 60, Texto: "Volte ao brejo e fique parado. Parado mesmo. Ele fala baixo e não repete para quem anda.", Ouve: Sussurros},
					{Tipo: TipoEscutar, Alvo: "ruinas", Quantidade: 12, Texto: "Agora o muro de dentro, nas ruínas. Leia devagar: o que o fogo deixou é pouco.", Ouve: []string{"No muro, uma linha ainda se lê: “Fir...”. O resto é fuligem. Embaixo: “capitão da guarda”."}},
					{Tipo: TipoDizer, Alvo: "guardiao", Quantidade: 1, Texto: "Chegue perto, espada baixa, e diga o recado inteiro, com o nome. Se errar, ele vai fazer o que sempre fez."},
					{Tipo: TipoVisitar, Alvo: "atalaia", Quantidade: 1, Texto: "Venâncio guarda uma pedra sem nome. Passe lá antes de voltar. Ele vai querer saber o que gravar."},
				},
				Fim:   "Ontem ninguém acordou falando. Lavei a lata e pus flor dentro. O brejo continua lá, só que agora é brejo.",
				Itens: map[string]int{"elixir": 10},
			},
		},
	},
	"salina": {
		Nome:   "A lasca",
		Quem:   "Honorato",
		Depois: "O sal continua guardando tudo. Mas repare nos lírios: este ano vieram mais.",
		Missoes: []Missao{
			{
				Nome:     "Sal da terra",
				Abertura: "A chuva vem aí e metade do peixe está sem sal. Corra comigo.",
				Etapas: []Etapa{
					{Tipo: TipoCacar, Alvo: "aranha", Quantidade: 45, Texto: "Teia com sal vira vidro. Limpe os tanques."},
					{Tipo: TipoEntregar, Alvo: "dourado", Quantidade: 90, Texto: "Dourado fresco. Quanto mais gordo, melhor segura o sal."},
				},
				Fim:   "Tudo coberto, e os primeiros pingos agora. Isso é que é hora.",
				Itens: map[string]int{"dourado_assado": 10},
			},
			{
				Nome:     "Água fervida",
				Abertura: "Um golem desceu das minas e fica cavando no mesmo ponto da salina. Sempre no mesmo. Quero saber o que ele acha que tem ali.",
				Etapas: []Etapa{
					{Tipo: TipoCacar, Alvo: "golem", Quantidade: 55, Texto: "Tire os que desceram, antes que o mar entre pelo buraco."},
					{Tipo: TipoEntregar, Alvo: "madeira_brasa", Quantidade: 135, Texto: "Agora ferver o que alagou. Pau-brasa não faz fumaça."},
					{Tipo: TipoDesafio, Alvo: "escavador", Quantidade: 1, Texto: "O que cavava voltou, maior e com mais pressa. Está na costa. Antes que o mar ache o caminho, por favor.", Nova: true},
				},
				Fim:   "No fundo do buraco tinha uma pedra roxa, do tamanho de uma unha. Vibrava. Tapei de novo.",
				Itens: map[string]int{"machado_lua": 1},
			},
			{
				Nome:     "O fundo da lagoa",
				Abertura: "Os caranguejos se juntam em volta de uma lagoa e não saem. Tem mais pedra lá embaixo, aposto.",
				Etapas: []Etapa{
					{Tipo: TipoCacar, Alvo: "caranguejo", Quantidade: 80, Texto: "Abra passagem. Devagar, que eles não começaram a briga."},
					{Tipo: TipoEntregar, Alvo: "peixe_lua", Quantidade: 115, Texto: "Os peixes de lá brilham de noite. Traga alguns, para eu ver de perto."},
					{Tipo: TipoEntregar, Alvo: "lirio_sal", Quantidade: 115, Texto: "E lírios da beira. Vou plantar por cima. Raiz segura melhor que pedra."},
					{Tipo: TipoEntregar, Alvo: "madeira_brasa", Quantidade: 90, Texto: "Pau-brasa, para cercar os lírios. Qualquer outra madeira o sal come antes do inverno.", Nova: true},
					{Tipo: TipoDesafio, Alvo: "velha_couraca", Quantidade: 1, Texto: "E a dona da lagoa, claro. A mais velha. Ela não sai de cima da pedra, e nós precisamos que saia.", Nova: true},
				},
				Fim:   "Plantado. Quem passar vai ver só flor. O que tem embaixo fica entre nós e quem perguntar direito.",
				Itens: map[string]int{"elixir": 10},
			},
			{
				Nome:     "O que desceu com o gelo",
				Abertura: "Apareceu gelo na praia. No verão. E, em cima dele, pegadas que vêm dos picos até a água.",
				Etapas: []Etapa{
					{Tipo: TipoEntregar, Alvo: "madeira_aroeira", Quantidade: 90, Texto: "Aroeira, para os mourões. Apodrece por último."},
					{Tipo: TipoCacar, Alvo: "golem_gelo", Quantidade: 50, Texto: "Vêm lá de cima, um atrás do outro. Pare os que puder nos picos, antes que cheguem à salina."},
					{Tipo: TipoEntregar, Alvo: "nucleo_gelo", Quantidade: 15, Texto: "Traga os núcleos. Quero ver se batem, como os das minas."},
					{Tipo: TipoDesafio, Alvo: "carregador", Quantidade: 1, Texto: "Um passou. Está na beira da água, de braços abertos, como quem carrega uma coisa pesada. Só que não tem nada ali."},
				},
				Fim:   "Não batem. Encostei todos no ouvido, e nada: é silêncio de quem esqueceu. Pus perto dos lírios, na sombra.",
				Itens: map[string]int{"elixir": 20},
			},
		},
	},
	"abrigo": {
		Nome:   "Porta aberta",
		Quem:   "Quirina",
		Depois: "Fale como quiser. Eu é que ainda baixo a voz, por costume. A porta está aberta.",
		Missoes: []Missao{
			{
				Nome:     "Botas e lenha",
				Abertura: "A porta daqui não tem tranca. Tem é que ter fogo do lado de dentro.",
				Etapas: []Etapa{
					{Tipo: TipoCacar, Alvo: "lobo", Quantidade: 40, Texto: "Afaste os que estão rondando as ovelhas."},
					{Tipo: TipoEntregar, Alvo: "couro", Quantidade: 50, Texto: "Botas. Sempre chega alguém descalço."},
					{Tipo: TipoEntregar, Alvo: "madeira_carvalho", Quantidade: 95, Texto: "E lenha para passar da meia-noite."},
				},
				Fim:   "Sobrou um par. Deixei perto da porta, do lado de fora.",
				Itens: map[string]int{"pocao_vida": 5},
			},
			{
				Nome:     "A trilha de baixo",
				Abertura: "Não chega ninguém há dias. Ou não tem quem suba, ou não tem trilha.",
				Etapas: []Etapa{
					{Tipo: TipoCacar, Alvo: "golem", Quantidade: 70, Texto: "Eles param bem no meio do caminho. Tire-os de lá."},
					{Tipo: TipoEntregar, Alvo: "madeira_brasa", Quantidade: 135, Texto: "Uma tocha a cada cem passos."},
					{Tipo: TipoEntregar, Alvo: "barra_lua", Quantidade: 35, Texto: "E um sino em cada curva, para achar quem se perdeu."},
					{Tipo: TipoDesafio, Alvo: "dono_da_trilha", Quantidade: 1, Texto: "Falta o urso da grota. Ele acha que a trilha é dele. Quem sobe à noite descobre que é mesmo.", Nova: true},
				},
				Fim:   "Chegaram dois ontem, seguindo o som. Um deles calçou as botas.",
				Itens: map[string]int{"espada_lua": 1},
			},
			{
				Nome:     "Quem vem olhar",
				Abertura: "Os lobos-brancos sentam em volta da casa e olham para a porta. Não querem entrar. Acho que esperam alguém sair.",
				Etapas: []Etapa{
					{Tipo: TipoCacar, Alvo: "lobo_branco", Quantidade: 60, Texto: "Só enquanto eu conserto o telhado. Depois deixe que voltem."},
					{Tipo: TipoEntregar, Alvo: "pele_branca", Quantidade: 25, Texto: "Mantas. Que sirvam para aquecer alguém, ao menos."},
					{Tipo: TipoEntregar, Alvo: "madeira_cedro", Quantidade: 90, Texto: "Porta nova, de cedro. Ele só nasce na neve, então não estranha o frio."},
					{Tipo: TipoEntregar, Alvo: "lirio_sal", Quantidade: 60, Texto: "Lírios da costa, para o unguento. A dobradiça congela, e a mão também.", Nova: true},
					{Tipo: TipoDesafio, Alvo: "vigia_da_neve", Quantidade: 1, Texto: "Não eram os lobos que seguravam a porta. É o de gelo, parado na subida. Peça passagem do jeito que ele entende.", Nova: true},
				},
				Fim:   "De noite chamei pela porta, só para ver. Um deles levantou as orelhas. Cachorro nenhum esquece isso.",
				Itens: map[string]int{"elixir": 10},
			},
			{
				Nome:     "Fale baixo",
				Abertura: "Lá em cima tem alguém que não desce. Faz tanto tempo que ninguém lembra se ele não quer ou se não pode. Leve gente. E leve uma manta.",
				Etapas: []Etapa{
					{Tipo: TipoVisitar, Alvo: "picos", Quantidade: 1, Texto: "Suba, e escute. É tão quieto que dá para ouvir o próprio sangue."},
					{Tipo: TipoCacar, Alvo: "soberano", Quantidade: 1, Texto: "Não sei o que dizer dele. Vá, e volte para ver."},
				},
				Fim:   "O vento parou um instante, eu senti daqui. Depois ouvi uma coisa, bem baixinho, como metal. Você também ouviu?",
				Itens: map[string]int{"espada_estelar": 1},
			},
		},
	},
	"fundicao_velha": {
		Nome:   "O compasso sob a pedra",
		Quem:   "Belchior",
		Depois: "O chão calou, ao menos por enquanto. Se voltar a bater, você já sabe o caminho.",
		Missoes: []Missao{
			{
				Nome:     "O que rolou da torre",
				Abertura: "Quando Quitéria partiu o Sino de Toada, o badalo e os maiores pedaços rolaram para o sudeste e racharam a pedra. O chão lá nunca parou de vibrar. Quero ver o que saiu dele.",
				Etapas: []Etapa{
					{Tipo: TipoVisitar, Alvo: "fenda", Quantidade: 1, Texto: "Desça pela estrada das ruínas até a Fenda do Sino. Fique na borda antes de escutar o miolo."},
					{Tipo: TipoEntregar, Alvo: "madeira_sino", Quantidade: 60, Texto: "Pau-sino da borda. É a única madeira que aguenta a bigorna quando o metal canta."},
					{Tipo: TipoEntregar, Alvo: "minerio_eco", Quantidade: 50, Texto: "Ecolita bruta, como sai da rocha vitrificada. Não deixe encostar em ferro frio."},
				},
				Fim:   "Ainda vibra na mão. O metal do sino cristalizou a rocha inteira em volta dele.",
				Itens: map[string]int{"peixe_eco_assado": 8},
			},
			{
				Nome:     "Cinza que ainda arde",
				Abertura: "Toda noite os cães-de-cinza saem da fenda atrás do calor das fornalhas. Sem limpar a descida e fundir ecolita limpa, ninguém aguenta o passo até o centro.",
				Etapas: []Etapa{
					{Tipo: TipoCacar, Alvo: "cao_cinza", Quantidade: 40, Texto: "Caçam em bando no anel da fenda. Não deixe que cerquem você."},
					{Tipo: TipoEntregar, Alvo: "cinza_viva", Quantidade: 25, Texto: "A cinza que eles largam não apaga sozinha. Serve para segurar a tempera da forja."},
					{Tipo: TipoFabricar, Alvo: "barra_eco", Quantidade: 25, Texto: "Funda vinte e cinco barras de ecolita com cedro-branco. O metal precisa parar de chiar no molde."},
					{Tipo: TipoEntregar, Alvo: "barra_eco", Quantidade: 25, Texto: "Deixe esfriar aqui fora. Se bater em compasso, ainda está vivo."},
					{Tipo: TipoDesafio, Alvo: "brasa_velha", Quantidade: 1, Texto: "Um cão maior subiu da fenda até a borda das ruínas atrás do calor das fornalhas. Enquanto ele rondar a estrada, ninguém trabalha em paz.", Nova: true},
				},
				Fim:   "Caladas, enfim. Com esse metal no braço já dá para encarar o que ficou lá embaixo.",
				Itens: map[string]int{"elixir_eco": 8},
			},
			{
				Nome:     "O molde que responde",
				Abertura: "Os colossos guardam o anel carregando pedaços do sino no peito. Sem travar os moldes velhos e calar quem dita o passo no anel, ninguém chega inteiro ao centro.",
				Etapas: []Etapa{
					{Tipo: TipoCacar, Alvo: "colosso_sino", Quantidade: 35, Texto: "Saia de perto quando erguerem os braços: a pancada deles estremece a rocha toda."},
					{Tipo: TipoEntregar, Alvo: "nucleo_eco", Quantidade: 10, Texto: "Traga dez núcleos de eco para travarmos os moldes velhos antes que ressoem juntos."},
					{Tipo: TipoEntregar, Alvo: "minerio_estelar", Quantidade: 45, Texto: "Estelita bruta dos picos, para calçar o aro da forma antes que o bronze do sino rache o molde.", Nova: true},
					{Tipo: TipoDesafio, Alvo: "badalo_rachado", Quantidade: 1, Texto: "Um colosso carregou a lasca maior do sino até a encosta dos picos, onde a estelita responde ao compasso. Derrube esse primeiro ou o anel inteiro entra no ritmo dele.", Nova: true},
				},
				Fim:   "O anel calou, mas o centro ainda pulsa. Agora só falta o próprio Eco.",
				Itens: map[string]int{"elixir_eco": 10},
			},
			{
				Nome:     "O último compasso",
				Abertura: "No centro da Fenda o som do Sino ainda não acabou. Ninguém desce lá sozinho e volta inteiro: junte quatro ou cinco em ecolita.",
				Etapas: []Etapa{
					{Tipo: TipoVisitar, Alvo: "fenda", Quantidade: 1, Texto: "Desça até o miolo da Fenda do Sino e escute o compasso antes de chamar o grupo."},
					{Tipo: TipoCacar, Alvo: "eco_sino", Quantidade: 1, Texto: "Desça ao centro da Fenda com o grupo cheio e cale o Eco do Sino antes que a fúria tome conta."},
				},
				Fim:   "Ouviu? Nada. Pela primeira vez desde as Sete Noites, o chão da fundição ficou quieto.",
				Itens: map[string]int{"elixir_eco": 15},
			},
		},
	},
}
