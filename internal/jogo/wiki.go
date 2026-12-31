// Dados da wiki. Os números vêm do próprio jogo; aqui só se escrevem os textos.
// Ao criar um item, criatura, recurso ou estrutura, escreva a descrição abaixo (há um teste que cobra).

package jogo

import (
	"encoding/base64"
	"strconv"
)

func itoa(n int) string { return strconv.Itoa(n) }

// Bicho é o que se conta de uma criatura. Classe separa os bichos do vale (fauna)
// do que não nasceu bicho (monstro). Chefes têm seção própria.
type Bicho struct {
	Classe string `json:"classe"`
	Texto  string `json:"texto"`
}

var BICHOS = map[string]Bicho{
	"rato":        {Classe: "fauna", Texto: "Vive de restos nas beiradas da vila e só morde quando apanha. É a primeira caça de quase todo mundo, e o couro dele vira o primeiro gibão."},
	"gosma":       {Classe: "monstro", Texto: "Um bocado de brejo que decorou o ritmo de uns passos e aprendeu a pular. Não procura briga, mas quem encosta pode sair com a pele ardendo."},
	"lobo":        {Classe: "fauna", Texto: "Dono do Bosque Antigo, neto de uma matilha que já teve casa. Um lobo ferido uiva, e quem estiver por perto vem ajudar: conte quantos há em volta antes do primeiro golpe."},
	"aranha":      {Classe: "fauna", Texto: "Tece no campo aberto, longe da vila, e corre mais do que parece. A picada é fraca; o que derruba é o veneno que fica."},
	"goblin":      {Classe: "monstro", Texto: "Para a vila, saqueia as minas. Na versão dele, ninguém rouba a própria casa. Anda com minério e pão no bolso, e raramente está sozinho."},
	"arqueiro":    {Classe: "monstro", Texto: "Goblin com paciência. Fica no lugar e atira, a menos que haja uma parede ou uma árvore no caminho."},
	"esqueleto":   {Classe: "monstro", Texto: "Resto da guarda de Toada, ainda de plantão. Ergue a arma bem alto antes do golpe pesado, como quem derruba uma viga em chamas, e é nessa hora que se sai da frente."},
	"urso":        {Classe: "fauna", Texto: "Tomou as tocas da Grota da Bruma depois que os tropeiros abandonaram a passagem. Deixa passar quem passa longe; provocado, ergue-se nas patas traseiras e desaba com o peso todo."},
	"rondante":    {Classe: "monstro", Texto: "Eco de antigos batedores que ainda patrulham a neblina da Grota. Ataca sem aviso e carrega lâminas sujas de veneno, além de seda, ossos e lascas de prata-lua."},
	"golem":       {Classe: "monstro", Texto: "Pedra das Minas Altas em volta de um núcleo que ainda pulsa. Foi feito para cavar e nunca lhe disseram para parar. Ignora quem passa. Provocado, bate no chão com o corpo inteiro."},
	"guardiao":    {Classe: "monstro", Texto: "Comandava a guarda da cidade e ainda cumpre a última ordem que recebeu. A coroa que carrega não é dele. Chama os esqueletos quando se vê em apuros e não perdoa luta demorada."},
	"caranguejo":  {Classe: "fauna", Texto: "Come lírio-de-sal e carrega nas costas a melhor armadura da Costa Partida. Pacífico até alguém tentar levá-la."},
	"lobo_branco": {Classe: "fauna", Texto: "Parente maior do lobo do bosque, da metade da matilha que subiu e ficou. Caça em grupo em volta do Soberano, e brigar com um é brigar com a matilha."},
	"golem_gelo":  {Classe: "monstro", Texto: "Anda devagar pelos picos, como quem esqueceu o recado que levava, e deixa em paz quem o deixa em paz. O golpe no chão alcança o dobro da distância do golem de pedra."},
	"soberano":     {Classe: "monstro", Texto: "O inverno dos picos tem dono, e o dono pede silêncio. Três vezes durante a luta ele chama os lobos-brancos, cada vez por um nome, e quem chega com o grupo incompleto não volta com a coroa."},
	"cao_cinza":    {Classe: "fauna", Texto: "Ronda o anel da Fenda do Sino com o pelo salpicado de brasa viva. Caça em bando e responde na hora quando o Eco do Sino badala no centro."},
	"colosso_sino": {Classe: "monstro", Texto: "Massa de basalto vitrificado crescida em volta de fragmentos do Sino de Toada. Ignora quem passa; provocado, desfere uma pancada pesada em volta de si."},
	"eco_sino":     {Classe: "monstro", Texto: "O som do Sino partido que nunca se calou. No centro da Fenda, chama os cães-de-cinza a cada badalada e se enfurece se a luta passar de 220 segundos. Pede grupo de quatro ou cinco em ecolita."},
}

var NATUREZA = map[string]string{
	"pinheiro":        "A madeira de todo dia. Enche o Pinheiral, a oeste da vila, e volta rápido depois do corte.",
	"carvalho":        "Copa larga e madeira firme, boa para cabos e punhos. Muitos ficam onde os lobos caçam.",
	"arvore_aroeira":  "Cresce devagar entre os carvalhos do Bosque Antigo, e um poste dela dura mais que a cerca. Os lobos dormem embaixo.",
	"arvore_brasa":    "Folhas cor de fogo o ano todo. Os goblins dizem que brotou de brasas que o vento trouxe. A madeira queima devagar e aguenta a forja da prata-lua.",
	"arvore_cedro":    "Só cresce na neve, e a neve não esteve sempre aqui. A madeira clara é leve, e as peças de estelita dependem dela.",
	"arvore_sino":     "Árvore escura da borda da Fenda do Sino, com folhas cor de bronze que tinem quando o vento sobe da rachadura.",
	"cobre":           "O primeiro minério do vale, à mostra na Pedreira Velha.",
	"ferro":           "Veios avermelhados nas Minas Altas. Duas pedras e um pouco de pinho dão uma barra.",
	"hulha":           "Pedra preta das Minas Altas, que suja a mão e pega fogo. Junto do ferro, faz o aço.",
	"prata_lua":       "Brilha no escuro das minas. Era o metal dos sinos. Dá trabalho para quebrar e se esgota depressa.",
	"estelita":        "Pedra roxa que dizem ter caído do céu sobre os picos. Batida uma vez, vibra por muito tempo.",
	"ecolita":         "Rocha vitrificada onde o metal do Sino partido cristalizou o subsolo da Fenda. Ressoa quando a picareta encosta.",
	"cardume_lambari": "Peixe miúdo e numeroso do Lago Espelho. Assado, é a comida mais barata que se faz em casa.",
	"cardume_dourado": "Briga na linha e gosta da água parada do brejo.",
	"cardume_tucunare": "Caça os peixes miúdos do brejo e tem um olho pintado na cauda, para enganar quem vem por trás.",
	"cardume_lua":     "Pálido como a lua, só existe nas lagoas da Costa Partida, onde caiu a lasca da estrela.",
	"cardume_eco":     "Peixe dourado-violáceo que vive nas lagoas minerais da Fenda do Sino, atraído pelo tremor lento da água.",
	"erva_sol":        "Flor amarela do Prado das Ervas. Já foi erva daninha das lavouras. Entra na poção de vida.",
	"flor_noturna":    "Nasce na lama do brejo, mais cerrada onde ele sussurra. É a base das poções.",
	"arnica":          "Flor alaranjada que nasce entre as pedras das Minas Altas. Os mineiros passam nos roxos desde sempre.",
	"lirio":           "Flor branca que bebe água salgada. Entra nos elixires mais fortes do vale.",
	"flor_eco":        "Flor âmbar e roxa que brota nas frestas do basalto vitrificado, abrindo as pétalas no compasso da Fenda.",
}

var COISAS = map[string]string{
	"madeira_pinho":    "Leve e fácil de achar. Serve de cabo e também de lenha para fundir ferro.",
	"madeira_carvalho": "Madeira densa para armas e ferramentas de ferro, e lenha para fundir prata-lua.",
	"madeira_aroeira":  "Dura de cortar e mais dura de gastar. Dá cabo às ferramentas de aço.",
	"madeira_brasa":    "Vermelha por dentro. Mantém o calor que a prata-lua e a estelita pedem.",
	"madeira_cedro":    "Madeira branca dos picos, usada nas armas e ferramentas de estelita e como lenha para fundir ecolita.",
	"madeira_sino":     "Madeira densa da Fenda do Sino, com veios cor de bronze. Dá cabo firme às peças de ecolita.",
	"minerio_cobre":    "Pedra alaranjada. Duas viram uma barra.",
	"minerio_ferro":    "Mais pesado que o cobre. Os goblins também andam atrás dele.",
	"hulha":            "Pedra que queima. Uma dela e duas de ferro dão uma barra de aço.",
	"minerio_lua":      "Prata-lua ainda com pedra grudada. Golens de pedra às vezes carregam um pedaço.",
	"minerio_estelar":  "Estelita como sai do veio. Também se acha dentro dos golens de gelo.",
	"minerio_eco":      "Ecolita bruta, roxa por fora e âmbar por dentro. Também cai dos colossos do sino.",
	"lambari":          "Peixe pequeno. Cru não cura nada: leve à fogueira.",
	"dourado":          "Peixe de brejo, melhor assado.",
	"tucunare":         "Peixe briguento do brejo. Cru não cura nada: leve à fogueira.",
	"peixe_lua":        "Peixe da Costa Partida. Assado, cura mais que uma poção de vida.",
	"peixe_eco":        "Peixe da lagoa mineral da Fenda. Assado, sustenta quem enfrenta o anel de basalto.",
	"erva_sol":         "Ervas amarelas, ingrediente da poção de vida.",
	"flor_noturna":     "Flor roxa do brejo, ingrediente da poção e do elixir.",
	"arnica":           "Flor da serra, ingrediente do tônico.",
	"lirio_sal":        "Flor da costa, ingrediente do elixir do sal e do elixir do Eco.",
	"flor_eco":         "Flor luminosa da Fenda do Sino, base do Elixir do Eco.",
	"couro":            "De rato ou de lobo, dá no mesmo na bancada.",
	"gosma":            "Gruda em tudo. Nas poções, é o que dá liga.",
	"presa":            "Presa de lobo, usada no punho da espada de ferro.",
	"osso":             "Osso da guarda das ruínas. Reforça a cota de prata-lua: é o último plantão de alguém.",
	"nucleo":           "O coração de um golem de pedra. Encostado no ouvido, tem ritmo de picareta. O Guardião guarda alguns.",
	"seda":             "Fio de aranha, mais resistente que couro quando bem tecido.",
	"carapaca":         "Placa de caranguejo-couraça. Forma o peito da cota de estelita.",
	"pele_branca":      "Pele de lobo-branco, forro da cota de estelita.",
	"nucleo_gelo":      "Um núcleo de golem que se calou. Frio que não derrete. Dá o fio da lâmina de estelita.",
	"cinza_viva":       "Cinza que nunca esfria, trazida pelos cães-de-cinza. Entra na cota, na foice de ecolita e no Elixir do Eco.",
	"nucleo_eco":       "Núcleo vibrante tirado dos colossos ou do próprio Eco do Sino. Bate em compasso firme nas armas e cotas de ecolita.",
	"barra_cobre":      "O começo de toda ferraria.",
	"barra_ferro":      "Base das espadas, cotas e ferramentas de ferro.",
	"barra_aco":        "Ferro que passou pela hulha. Segura o fio por mais tempo.",
	"barra_lua":        "Metal claro e resistente, que soa quando se bate nele. Para quem já conhece as minas.",
	"barra_estelar":    "Metal estelar fundido, base das peças dos picos.",
	"barra_eco":        "A barra mais difícil da forja: ecolita fundida com cedro-branco, que guarda o som sem perder o fio.",
	"pao":              "Iara vende na vila a qualquer hora. Goblins costumam roubar alguns, e ela nunca deu queixa.",
	"lambari_assado":   "O prato do iniciante: um peixe, uma fogueira e pronto.",
	"dourado_assado":   "Refeição de quem vai enfrentar as ruínas.",
	"tucunare_assado":  "Sustenta mais que o dourado, para quem ainda não chegou à costa.",
	"pocao_vida":       "Cura e corta o veneno na mesma hora.",
	"peixe_lua_assado": "Prato farto da costa. Não corta veneno.",
	"tonico":           "Amargo de fazer careta. Cura mais que a poção e também corta o veneno.",
	"elixir":           "Remédio forte feito com lírio-de-sal, que também corta o veneno. Leve alguns para o Soberano.",
	"peixe_eco_assado": "Refeição farta da Fenda do Sino. Não corta veneno, mas segura lutas longas.",
	"elixir_eco":       "O remédio mais forte do vale: restaura muita vida e corta o veneno na hora. Indispensável contra o Eco do Sino.",
	"espada_treino":    "De madeira. Já acompanha quem chega à vila.",
	"espada_cobre":     "A primeira lâmina de verdade.",
	"espada_ferro":     "Corta goblin e osso sem reclamar.",
	"espada_lua":       "Lâmina clara, pronta para o Guardião de Cinzas.",
	"espada_estelar":   "Lâmina de estelita dos picos. Quem usa jura que ela aprende o braço do dono.",
	"espada_eco":       "A lâmina mais forte do vale, forjada em ecolita e núcleos de eco. Zune baixo quando corta o ar.",
	"gibao_couro":      "Cinco couros e já não se apanha tanto.",
	"manto_seda":       "Leve e mais forte que o couro. Vista antes de visitar os goblins.",
	"cota_ferro":       "Pesada, barulhenta e confiável.",
	"cota_lua":         "Feita para as ruínas, com osso das próprias ruínas.",
	"cota_estelar":     "Estelita, carapaça e pele branca: armadura feita para enfrentar o Soberano.",
	"cota_eco":         "Ecolita, cinza viva e núcleos de eco: a armadura mais resistente do vale, preparada para a Fenda do Sino.",
	"machado_tosco":    "Pedra amarrada num cabo. Já ajuda.",
	"machado_ferro":    "Derruba carvalho com menos golpes.",
	"machado_aco":      "Entra na aroeira sem perder o fio.",
	"machado_lua":      "Para quem vive de pau-brasa.",
	"machado_estelar":  "Machado de estelita, rápido até no cedro-branco.",
	"machado_eco":      "O machado mais rápido do vale, capaz de cortar pau-sino sem cegar o gume.",
	"picareta_tosca":   "Pedra contra pedra. Já ajuda.",
	"picareta_ferro":   "Abre os veios das Minas Altas mais depressa.",
	"picareta_aco":     "Ponta de aço para os veios mais fundos.",
	"picareta_lua":     "Para quem vive de prata-lua.",
	"picareta_estelar": "Picareta de estelita, firme contra a rocha congelada.",
	"picareta_eco":     "A picareta mais rápida do vale, feita para abrir veios de ecolita no compasso certo.",
	"vara_tosca":       "Galho torto e linha de fibra. Já tira o lambari mais depressa.",
	"vara_ferro":       "Linha de seda e anzol de ferro, firme para o dourado do brejo.",
	"vara_aco":         "Anzol de aço, que o tucunaré não entorta.",
	"vara_lua":         "Leve e equilibrada, feita para pescar o dia inteiro.",
	"vara_estelar":     "Vara de estelita, pronta para o peixe-lua da costa.",
	"vara_eco":         "A vara mais rápida do vale, com oito voltas de seda e ponta de ecolita para o peixe-eco.",
	"foice_tosca":      "Lâmina lascada num cabo curto. Poupa os dedos no mato.",
	"foice_ferro":      "Corta flor-noturna sem machucar a raiz.",
	"foice_aco":        "Curta e firme, boa de usar entre as pedras.",
	"foice_lua":        "Fio fino que colhe num só gesto.",
	"foice_estelar":    "Foice de estelita, leve para os lírios da costa.",
	"foice_eco":        "A foice mais rápida do vale, temperada com cinza viva para colher a flor-de-eco.",
	"coroa":            "Troféu do Guardião de Cinzas, que a guardava para alguém. Não se veste, mas Iara paga bem e nunca disse por quê.",
	"coroa_gelo":       "Troféu do Soberano do Inverno. Não foi feita por ourives: o gelo cresceu assim.",
	"badalo_sino":      "Troféu do Eco do Sino. Pedaço do badalo original de Toada que ainda zumbe de leve na mão. É o objeto mais valioso do vale.",
}

var SERVICOS = map[string]string{
	"cofre":       "Guarda o que não cabe na mochila. O que está aqui não se perde.",
	"mercadora":   "Compra quase tudo e vende pão e ferramentas simples. Paga menos quando todo mundo vende a mesma coisa.",
	"forja":       "Funde barras, faz espadas e cotas e conserta equipamento gasto. Nunca fica acesa sem alguém por perto.",
	"bancada":     "Onde se fazem o gibão, o manto, machados, picaretas, varas e foices.",
	"fogueira":    "Assa peixe e ferve poções.",
	"quadro":      "Pedidos de caça e de entrega, pagos em ouro e experiência. Todo trabalho tem quem o pediu, e um fim.",
	"npc":         "Atende em um dos serviços da vila.",
	"encarregado": "Cuida do quadro do lugar, entrega as missões e responde por cada pedido que está nele.",
	"placa":       "As quatro regras que a vila segue desde a fundação, gravadas em pedra da Pedreira Velha.",
	"mercado":     "Compra e venda entre jogadores. Anuncie o que sobra ou encomende o que falta: ofertas compatíveis se cruzam sozinhas, e o que ninguém quiser volta em 7 dias.",
}

// O que se conta de cada lugar. O texto corrido da história está em docs/HISTORIA-PUBLICA.md.
var LENDAS = map[string]string{
	"vila":        "Fundada por quem saiu vivo de Toada. Os pedaços do velho Sino estão enterrados sob a praça, e nenhuma criatura chega perto do som que ainda fazem. Quem sai para trabalhar ouve sempre a mesma despedida: “Volta para ver.”",
	"prado":       "Eram as lavouras de Toada. A erva-do-sol nascia entre as fileiras, como praga. As fileiras sumiram e ela ficou.",
	"pinheiral":   "A primeira coisa que a vila plantou à mão, para reaprender como se faz.",
	"pedreira":    "Daqui saíram os dois anéis de muralha de Toada. O cobre ficou à mostra no corte.",
	"lago":        "Dizem que o reflexo se mexe um instante depois de você. Há moradores que preferem não olhar.",
	"bosque":      "Mais velho que a queda da estrela. Os lobos daqui descendem da matilha do rei, dos que não quiseram segui-lo.",
	"brejo":       "Sussurra de dia e de noite, sempre a mesma coisa, baixo demais para se entender. Há quem jure ter ouvido um nome.",
	"acampamento": "Os goblins viviam nas minas antes de Toada pôr golens no lugar deles. Mudam as trilhas e as fogueiras de lugar e nunca fazem nada duas vezes do mesmo jeito. Têm um ditado: “Caminho repetido é coleira.”",
	"grota":       "Passagem baixa e enevoada usada antes das Sete Noites pelos tropeiros que levavam carvão e ferro das matas do oeste para Toada. Os ursos tomaram as tocas, e ecos de antigos batedores ainda patrulham a neblina.",
	"minas":       "Casa dos goblins, depois mina da cidade, hoje de ninguém. Os golens continuam no expediente.",
	"ruinas":      "O que resta de Toada, a cidade que queimou sete noites seguidas. Os dois anéis de muralha ainda se reconhecem, e a guarda ainda faz a ronda.",
	"costa":       "Uma lasca da estrela rachou o litoral. As lagoas são as marcas que ela deixou.",
	"picos":          "Aqui caiu a estrela, e para cá subiu o último rei de Toada. O inverno começou naquele ano e não acabou mais.",
	"fenda":          "Quando Quitéria partiu o Sino de Toada a marretadas, o badalo e os maiores fragmentos rolaram pela encosta a sudeste das ruínas, rachando a pedra. O metal nunca parou de vibrar e cristalizou o subsolo na ecolita.",
	"moinho":         "O moinho moía sozinho no tempo de Toada. Os primeiros que voltaram para cá travaram a roda, e ela continua travada.",
	"porteira":       "Os lenhadores que plantaram o Pinheiral ficaram para cuidar dele. A porteira é mais velha que a cerca.",
	"ladeira":        "Quem mora aqui cava à mão, a poucos passos de golens que cavam sem ninguém. Uns e outros já se acostumaram.",
	"atalaia":        "Construída para vigiar as ruínas. Quem guarda a estrada diz que a guarda de lá também vigia a de cá.",
	"pouso":          "Os tropeiros dormem aqui porque o chão é firme. Alguns acordam dizendo um nome que não conhecem.",
	"salina":         "O mar entrou pela rachadura que a lasca abriu e deixou o sal. Foi a primeira coisa boa que veio dela.",
	"abrigo":         "Começou com uma porta aberta para quem descia dos picos. Continua aberta, embora quase ninguém desça.",
	"fundicao_velha": "Antigo galpão de moldagem a leste das ruínas onde alguns ferreiros reabriram pousada para quem desce à Fenda. Belchior mantém o quadro de contratos e alerta quem passa depois do entardecer.",
}

// Capitulo é um capítulo da história da vila. Só o Trato tem regras.
type Capitulo struct {
	Titulo string   `json:"titulo"`
	Texto  []string `json:"texto"`
	Regras []string `json:"regras,omitempty"`
}

// HISTORIA é a versão que todos na vila conhecem.
var HISTORIA = []Capitulo{
	{Titulo: "O que se repete fica", Texto: []string{
		"Há muito tempo, uma estrela se partiu no céu. O corpo caiu sobre os picos e uma lasca rachou o litoral. A pedra roxa que restou, a estelita, guarda movimento como um sino guarda a batida: continua vibrando depois que a mão se afasta.",
		"Desde então, um gesto feito muitas vezes no mesmo lugar marca a terra, e a terra passa a fazê-lo sozinha. Isso é um eco. É por eco que o veio quebrado se fecha e que o pinheiro cortado volta.",
	}},
	{Titulo: "Toada, a cidade dos sineiros", Texto: []string{
		"Durante trezentos anos, Toada viveu de ecos. No centro da cidade havia um Sino, e o que se fazia ali ficava gravado quando ele soava. O pão assava sem padeiro acordado. Nas minas, golens de pedra cavavam sem descanso, no lugar dos goblins que moravam lá.",
		"Com o tempo, havia fornos que nunca paravam e quase ninguém que soubesse acender um.",
	}},
	{Titulo: "As Sete Noites", Texto: []string{
		"Uma noite, um eco alimentou a fornalha da fundição, como sempre fazia. A chaminé estava entupida. Qualquer pessoa teria visto, e não havia pessoa nenhuma lá.",
		"O rei mandou tocar o Sino para chamar ajuda. O Sino soou a noite toda, e gravou a noite toda. Na noite seguinte o incêndio voltou, nas mesmas ruas, na mesma hora. Foram sete noites, até a fundidora Quitéria subir à torre e partir o Sino a marretadas.",
		"O rei subiu aos picos e nunca mais desceu. Naquele ano começou o inverno que ainda está lá.",
	}},
	{Titulo: "O Trato", Texto: []string{
		"Quitéria levou os sobreviventes para o meio do vale e fundou a Vila do Eco. Muitos queriam proibir os ecos. Ela dizia que a culpa não era da fornalha que trabalhava sozinha, era de não haver ninguém que respondesse por ela. Escreveu quatro regras, que valem até hoje:",
	}, Regras: Trato},
	{Titulo: "Você e o seu Eco", Texto: []string{
		"Você chega de fora, com uma espada de madeira e sem profecia nenhuma. Ao pisar na praça, o vale grava o seu primeiro passo, e você passa a ter um Eco. Se cair em luta, a terra lembra de você de pé e o devolve à praça. O ouro que rolou da bolsa fica onde caiu.",
		"A maioria dos Ecos repete o que o dono ensinou. De uns tempos para cá, alguns começaram a responder: escolhem, explicam, mudam de ideia. Ninguém na vila sabe dizer por que acordaram agora.",
	}},
}

// LugarWiki é o lugar como a wiki o publica. Corpo é ponteiro para o 0 do vilarejo não sumir no JSON.
type LugarWiki struct {
	ID        string   `json:"id"`
	Nome      string   `json:"nome"`
	X         int      `json:"x"`
	Y         int      `json:"y"`
	Raio      int      `json:"raio"`
	Nivel     string   `json:"nivel"`
	Descricao string   `json:"descricao"`
	Vilarejo  bool     `json:"vilarejo,omitempty"`
	Quem      string   `json:"quem,omitempty"`
	Corpo     *int     `json:"corpo,omitempty"`
	Saudacao  string   `json:"saudacao,omitempty"`
	Pedidos   []Pedido `json:"pedidos,omitempty"`
}

// VilarejoWiki é o que a wiki mostra de cada vilarejo: quem cuida do quadro, o que diz e o que pede.
type VilarejoWiki struct {
	Quem     string   `json:"quem"`
	Saudacao string   `json:"saudacao"`
	Pedidos  []Pedido `json:"pedidos"`
}

// SecaoGuia é uma seção do guia "Como jogar".
type SecaoGuia struct {
	ID     string   `json:"id"`
	Titulo string   `json:"titulo"`
	Texto  []string `json:"texto"`
}

// COMO_JOGAR é o que quem chega precisa saber. Os números vêm das regras do jogo.
var COMO_JOGAR = []SecaoGuia{
	{ID: "comeco", Titulo: "Os primeiros minutos", Texto: []string{
		"Você começa na praça da Vila do Eco, com uma espada de treino e três pães. Ande com as setas, com WASD ou tocando no chão. Para coletar ou atacar, clique no alvo ou aperte Espaço para agir no mais próximo.",
		"Um bom começo é cortar pinheiros no Pinheiral ou minerar cobre na Pedreira Velha. Cada ação dá experiência na perícia usada, e níveis maiores abrem recursos, receitas e lugares novos.",
		"O cartão no canto da tela mostra o próximo objetivo, o que falta para ele e um botão para ir ou fazer o plano. Quem pula os primeiros passos os encontra em Eco, na aba Guia.",
	}},
	{ID: "rotinas", Titulo: "Rotinas: o seu Eco trabalha por você", Texto: []string{
		"No painel Eco, escolha uma atividade, um alvo e o que fazer depois, e aperte Conferir. A prévia mostra os passos, o tempo, o que rende e o que impede. Mude a ordem ou as quantidades se quiser, e aperte Começar: o personagem repete tudo sozinho, mesmo com o jogo fechado.",
		"Andar pausa a rotina na hora. Pausar leva o personagem a um lugar seguro antes de parar, e Retomar continua de onde parou. Em Perícias, a aba Sessão mostra quanto você ganhou, gastou e lutou.",
		"Pedidos curtos, como vender ou guardar, passam na frente da rotina, que volta em seguida. Os Instintos dizem quando comer, quando recuar e o que fazer com a mochila cheia.",
	}},
	{ID: "agente", Titulo: "Agente de IA", Texto: []string{
		"Um agente de inteligência artificial pode jogar o seu personagem. Em Eco, na aba Agente de IA, gere uma chave e siga as instruções para conectar um programa compatível com MCP, como o Claude Code.",
		"Você vê a intenção do agente na tela. Assumir faz o agente parar e esperar; Devolver deixa que ele continue. Quem tem a chave joga com o seu personagem, então não a mostre a ninguém. Dá para revogar a qualquer hora.",
	}},
	{ID: "missoes", Titulo: "Contratos e missões", Texto: []string{
		"Cada quadro da vila e dos vilarejos oferece até " + itoa(CONTRATOS_POR_QUADRO) + " contratos por dia: juntar, fabricar ou caçar algo em troca de ouro e experiência. Você pode ter " + itoa(CONTRATOS_ACEITOS) + " aceitos ao mesmo tempo e concluir até " + itoa(CONTRATOS_POR_DIA) + " por dia somando os nove quadros (no máximo " + itoa(CONTRATOS_GRANDES_POR_DIA) + " de Trabalho de fôlego); “Mandar o Eco” cumpre um contrato sozinho.",
		"Contrato grande pode ser entregue em partes: “Entregar parte” leva o que você tem agora, da mochila e do cofre, e abre espaço. O pagamento sai inteiro quando a última unidade chega. Se você desistir, o que já foi entregue fica com o quadro.",
		"Missões contam a história de cada lugar, em capítulos. Para aceitar uma, vá falar com quem a conta. Entregar contratos aumenta a confiança do lugar, que passa a pagar mais.",
		"A partir do segundo, quase todo capítulo termina num desafio: um inimigo com nome próprio, que só aparece para quem está nessa etapa. Ele pede uma arma e uma armadura mínimas, e quem cai ou se afasta recomeça a luta do zero. Colegas de grupo que estejam na mesma etapa lutam juntos, e ele fica mais resistente a cada um que entra. Depois de vencer o capítulo, você pode fazer até " + itoa(REVANCHES_POR_DIA) + " revanches premiadas por dia entre todos os desafios (no máximo uma vez por desafio).",
	}},
	{ID: "luta", Titulo: "Luta, veneno e quedas", Texto: []string{
		"O personagem come sozinho quando a vida baixa, desde que haja comida na mochila. Para comer na hora, aperte Q ou toque no alimento ao lado da vida. Áreas vermelhas no chão anunciam um golpe forte: saia de cima. Algumas criaturas envenenam, e só as poções cortam o veneno.",
		"Quem cai volta à vila e perde " + itoa(jsRound(PERDA_MORTE*100)) + "% do ouro que carrega, mas nenhum item. O número ao lado do nome da criatura é o nível dela: compare com o seu combate antes de atacar.",
	}},
	{ID: "mochila", Titulo: "Mochila, cofre e conserto", Texto: []string{
		"A mochila começa com " + itoa(ESPACOS_MOCHILA) + " espaços e pode ser ampliada com Iara. O cofre guarda o resto, na vila. O que não couber fica no chão por alguns minutos, e só você pode pegar.",
		"Equipamento fabricado se gasta com o uso. Conserte na forja antes que quebre: uma peça quebrada se perde.",
	}},
	{ID: "mercado", Titulo: "Dinheiro e mercado", Texto: []string{
		"Iara, a mercadora, compra quase tudo, mas paga menos a cada unidade do mesmo item. O preço volta em alguns minutos.",
		"No mercado, os jogadores vendem e encomendam entre si a partir da soma de níveis " + itoa(MERCADO_SOMA_MINIMA) + ". A taxa é de " + itoa(jsRound(TAXA_MERCADO*100)) + "% e já vem descontada na venda. Cada item tem faixa de preço ligada ao seu valor de referência, e fechar oferta direta exige o melhor preço disponível no livro. Anúncios continuam valendo com o jogo fechado.",
	}},
	{ID: "grupo", Titulo: "Jogar em grupo", Texto: []string{
		"Até cinco personagens, de pessoas ou de agentes, podem formar um grupo. Perto uns dos outros, dividem a experiência das lutas. Os chefes pedem grupo: sozinho não dá.",
	}},
}

// TextosWiki são os textos fixos da wiki.
type TextosWiki struct {
	Bichos   map[string]Bicho  `json:"bichos"`
	Natureza map[string]string `json:"natureza"`
	Coisas   map[string]string `json:"coisas"`
	Servicos map[string]string `json:"servicos"`
	Lugares  map[string]string `json:"lugares"`
	Historia []Capitulo        `json:"historia"`
	Jogar    []SecaoGuia       `json:"jogar"`
}

// DadosWiki é o JSON servido em /wiki.json.
type DadosWiki struct {
	Lado          int                     `json:"lado"`
	Chao          string                  `json:"chao"`
	Casas         []Casa                  `json:"casas"`
	Estruturas    []Estrutura             `json:"estruturas"`
	Cenario       []Enfeite               `json:"cenario"`
	Lugares       []LugarWiki             `json:"lugares"`
	Itens         map[string]Item         `json:"itens"`
	Recursos      map[string]Recurso      `json:"recursos"`
	Criaturas     map[string]Criatura     `json:"criaturas"`
	Receitas      map[string]Receita      `json:"receitas"`
	Pericias      map[string]string       `json:"pericias"`
	OndeCriaturas map[string][][3]int     `json:"ondeCriaturas"`
	OndeRecursos  map[string][][3]int     `json:"ondeRecursos"`
	Vilarejos     map[string]VilarejoWiki `json:"vilarejos"`
	Textos        TextosWiki              `json:"textos"`
}

// indiceDoLugar devolve o índice do lugar em LUGARES, ou -1 no campo aberto.
func indiceDoLugar(l *Lugar) int {
	if l == nil {
		return -1
	}
	for i := range LUGARES {
		if &LUGARES[i] == l {
			return i
		}
	}
	return -1
}

func ondeCriaturas(m *Mapa) map[string][][3]int {
	r := map[string][][3]int{}
	for _, p := range m.Criaturas {
		r[p.Tipo] = append(r[p.Tipo], [3]int{p.X, p.Y, indiceDoLugar(m.LugarEm(p.X, p.Y))})
	}
	return r
}

func ondeRecursos(m *Mapa) map[string][][3]int {
	r := map[string][][3]int{}
	for _, p := range m.Recursos {
		r[p.Tipo] = append(r[p.Tipo], [3]int{p.X, p.Y, indiceDoLugar(m.LugarEm(p.X, p.Y))})
	}
	return r
}

// DadosDaWiki monta o conteúdo da wiki a partir do mapa. Cada ponto leva o índice do lugar onde está, ou -1 no campo aberto.
func DadosDaWiki(m *Mapa) DadosWiki {
	lugares := make([]LugarWiki, len(LUGARES))
	for i, l := range LUGARES {
		lw := LugarWiki{ID: l.ID, Nome: l.Nome, X: l.X, Y: l.Y, Raio: l.Raio, Nivel: l.Nivel, Descricao: l.Descricao, Vilarejo: l.Vilarejo, Quem: l.Quem, Saudacao: l.Saudacao, Pedidos: l.Pedidos}
		if l.Vilarejo {
			corpo := l.Corpo
			lw.Corpo = &corpo
		}
		lugares[i] = lw
	}
	vilarejos := make(map[string]VilarejoWiki, len(VILAREJOS))
	for _, v := range VILAREJOS {
		vilarejos[v.ID] = VilarejoWiki{Quem: v.Quem, Saudacao: v.Saudacao, Pedidos: v.Pedidos}
	}
	return DadosWiki{
		Lado:          m.Lado,
		Chao:          base64.StdEncoding.EncodeToString(m.Chao),
		Casas:         m.Casas,
		Estruturas:    m.Estruturas,
		Cenario:       m.Cenario,
		Lugares:       lugares,
		Itens:         ITENS,
		Recursos:      RECURSOS,
		Criaturas:     CRIATURAS,
		Receitas:      RECEITAS,
		Pericias:      PERICIAS,
		OndeCriaturas: ondeCriaturas(m),
		OndeRecursos:  ondeRecursos(m),
		Vilarejos:     vilarejos,
		Textos: TextosWiki{
			Bichos:   BICHOS,
			Natureza: NATUREZA,
			Coisas:   COISAS,
			Servicos: SERVICOS,
			Lugares:  LENDAS,
			Historia: HISTORIA,
			Jogar:    COMO_JOGAR,
		},
	}
}
