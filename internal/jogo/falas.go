// O que se ouve pelo vale. O que todo mundo sabe da história está em docs/HISTORIA-PUBLICA.md.
package jogo

// Trato são as quatro regras que a vila segue desde a fundação. Estão na placa da praça e na wiki.
var Trato = []string{
	"Todo eco tem dono.",
	"O dono vê o que o eco faz.",
	"O dono pode tomar o lugar do eco a qualquer hora.",
	"Eco que ninguém visita descansa.",
}

// Sussurros são pedaços de um recado antigo. O brejo os repete fora de ordem, e o recado inteiro nunca aparece.
var Sussurros = []string{
	"...mino, pode...",
	"...descansar, ele disse...",
	"...não esquecer, não esquecer...",
	"...a estrada ainda arde, vou pelo sul...",
	"...diga a ele que pode...",
	"...foi o rei quem mandou...",
}

// FalasMoradores são as falas de cada morador da vila, sorteadas quando ele comenta perto de gente.
var FalasMoradores = map[string][]string{
	"Tobias": {
		"Ontem foram duzentos e doze passos até o pinheiral. Hoje dou um a mais.",
		"Caminho igual todo dia? Eu, não. A terra decora.",
		"Se eu voltar pelo mesmo lugar, me avisa.",
		"Volta para ver. É assim que se despede aqui.",
	},
	"Marina": {
		"Do lago eu quero o peixe. O reflexo pode ficar.",
		"Uma vez eu parei de andar e a água, não.",
		"Já olhou o Lago Espelho por muito tempo? Então não olhe.",
		"Peixe a gente pesca de costas para a água, se puder.",
	},
	"Zeca": {
		"O brejo falou um nome. Eu ouvi. Ninguém acredita.",
		"Não é vento. Vento não pede para não esquecer.",
		"Terminava em “mino”. Ou começava. Era de noite.",
		"Se passar pelo brejo, fica parado e escuta.",
	},
	"Jurema": {
		"Nunca colho duas vezes no mesmo canto. Costume de família.",
		"O prado era lavoura, sabia? A erva-do-sol era praga.",
		"Minha avó dizia: forno sem dono assa a casa.",
		"Planta não tem pressa. Quem tem é a mercadora.",
	},
	"Anselmo": {
		"Podem ir. Eu fico até o fogo apagar.",
		"Minha família era da fundição. A gente não gosta de falar disso.",
		"Forja acesa e ninguém perto: é assim que começa.",
		"Já olhei a chaminé hoje. Vou olhar de novo.",
	},
	"Dalva": {
		"Todo eco tem dono. É a primeira regra, não a segunda.",
		"“Eco que ninguém visita descansa.” Descansa. Não morre.",
		"O Trato tem quatro regras. Já me juraram que eram cinco.",
		"Seu Eco andou trabalhando? Então vá ver o que ele fez.",
	},
	"Benedito": {
		"Um sino pequeno. Só para a hora do almoço. Que mal faz?",
		"Prata-lua bem fundida canta. Bate com o nó do dedo para ver.",
		"Pedi licença para fundir um sino. A praça inteira ficou quieta.",
		"Debaixo desta praça tem metal que daria gosto de derreter.",
	},
	"Lindalva": {
		"Aprendi a fazer pão com a Iara. Ela nunca prova a massa.",
		"Cheguei antes do sol e a Iara já estava na banca. Sempre está.",
		"Sumiram uns pães de novo. A Iara só deu de ombros.",
		"Minha mãe também comprava pão da Iara. Da mesma Iara.",
	},
	"Osvaldo": {
		"Goblin é goblin. Não me pergunte mais que isso.",
		"As minas já tiveram outros donos. Foi o que me contaram.",
		"Meu avô mudava a fogueira de lugar toda noite. Nunca disse por quê.",
		"Caminho repetido é... esquece. Coisa de velho.",
	},
	"Rosalina": {
		"Se um Eco responde, por que não pode assinar o Trato?",
		"Perguntei a um Eco se ele estava cansado. Ele pensou antes de responder.",
		"Dizem que a guarda das ruínas também só cumpre ordem. De quem?",
		"Antes os Ecos só repetiam. Alguma coisa mudou lá em cima.",
	},
}
