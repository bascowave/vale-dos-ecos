// Os vilarejos do vale: onde ficam, quem cuida do quadro e o que se pede em cada um.
// Para criar um pedido novo, acrescente uma linha. Quantidade, pagamento e nível exigido saem do próprio alvo (veja `Mundo.contratoDe`).
// Só se pedem recursos e materiais: a entrega sai sozinha da mochila ou do cofre, e não deve levar a comida nem a espada de ninguém.

package jogo

type Pedido struct {
	Tipo  string `json:"tipo"`
	Alvo  string `json:"alvo"`
	Texto string `json:"texto"`
}

type Vilarejo struct {
	Lugar
	Quem     string   `json:"quem"`
	Corpo    int      `json:"corpo,omitempty"`
	Saudacao string   `json:"saudacao"`
	Pedidos  []Pedido `json:"pedidos"`
}

func quer(alvo, texto string) Pedido { return Pedido{Tipo: "entregar", Alvo: alvo, Texto: texto} }
func caca(alvo, texto string) Pedido { return Pedido{Tipo: "cacar", Alvo: alvo, Texto: texto} }

func lugarVilarejo(id, nome string, x, y int, nivel, descricao string) Lugar {
	return Lugar{
		ID: id, Nome: nome, X: x, Y: y, Raio: 6, Nivel: nivel,
		Descricao: descricao + " Quadro de contratos próprio. Zona segura.",
		Vilarejo:  true,
	}
}

var VILAREJOS = []Vilarejo{
	{
		Lugar: lugarVilarejo("moinho", "Moinho Velho", 56, 108, "1-12", "Roças e um moinho parado, a caminho do acampamento."), Quem: "Filomena", Corpo: 1,
		Saudacao: "Aqui se mói à mão. Dá trabalho, e é por isso que tem serviço.",
		Pedidos: []Pedido{
			caca("rato", "Entraram no paiol outra vez. Desta vez levaram até o saco."),
			caca("gosma", "Tem uma pulando no canteiro no mesmo compasso desde ontem. Ninguém dorme."),
			caca("lobo", "Rondam o cercado das cabras quando a lua sobe."),
			caca("aranha", "Teceram de um lado a outro da estrada. A carroça não passa."),
			quer("erva_sol", "Para o chá de quem trabalha na roça."),
			quer("madeira_pinho", "A cerca do lado norte caiu com o vento."),
			quer("lambari", "A panela é grande e o rio fica longe."),
			quer("couro", "As correias do moinho estão por um fio."),
			quer("gosma", "Veda telhado melhor que barro. Não pergunte quem descobriu."),
			quer("barra_cobre", "O tacho furou, e tacho aqui é de todo mundo."),
		},
	},
	{
		Lugar: lugarVilarejo("porteira", "Porteira", 56, 55, "1-14", "Casas de lenhadores entre o Pinheiral e o Bosque Antigo."), Quem: "Gaspar", Corpo: 0,
		Saudacao: "Feche a porteira quando sair. Os lobos já aprenderam a empurrar.",
		Pedidos: []Pedido{
			caca("rato", "Roem o cabo dos machados. Deve ser o sal da mão."),
			caca("gosma", "Grudou no eixo da serra. Tirei uma, vieram três."),
			caca("lobo", "O bando chegou perto demais das crianças."),
			caca("aranha", "Fizeram teia na pilha de lenha seca."),
			quer("madeira_pinho", "Encomenda da vila: vigas para um telhado novo."),
			quer("madeira_carvalho", "Cabo de carvalho não quebra na mão da gente."),
			quer("presa", "Penduramos na porteira. Os outros lobos entendem o recado."),
			quer("couro", "Luvas. O inverno desce dos picos sem avisar."),
			quer("minerio_cobre", "O ferreiro daqui faz prego, se tiver com o quê."),
			quer("seda", "Corda de seda segura tora que corda comum não segura."),
		},
	},
	{
		Lugar: lugarVilarejo("ladeira", "Ladeira", 112, 50, "1-24", "Povoado de mineiros, na subida para as Minas Altas."), Quem: "Eulália", Corpo: 1,
		Saudacao: "Quem desce da mina com as duas mãos ganha sopa. Quem traz minério ganha ouro.",
		Pedidos: []Pedido{
			caca("gosma", "Escorrem pela galeria velha e apagam as lamparinas."),
			caca("aranha", "O túnel de baixo virou tear."),
			caca("goblin", "Dizem que a mina é deles. Pode ser. A picareta que levaram é minha."),
			caca("golem", "Um deles cava na direção das casas, e não há quem o convença a parar."),
			quer("minerio_cobre", "O primeiro minério que se aprende a pedir."),
			quer("minerio_ferro", "Trilho novo, para a carroça não descer sozinha."),
			quer("minerio_lua", "Vamos guardar um pouco. Metal de sino não se vende todo."),
			quer("hulha", "Esquenta a galeria inteira. Só não deixe perto das lamparinas."),
			quer("barra_cobre", "Lamparinas. Muitas lamparinas."),
			quer("barra_ferro", "Escoras de madeira já não bastam."),
			quer("nucleo", "Quero ouvir um de perto, para saber quando os outros se aproximam."),
			quer("madeira_pinho", "Escora de pinho range antes de quebrar. É aviso."),
		},
	},
	{
		Lugar: lugarVilarejo("atalaia", "Atalaia", 122, 96, "1-24", "Posto de vigia na estrada das ruínas."), Quem: "Venâncio", Corpo: 0,
		Saudacao: "Daqui se vê a estrada inteira. Não se vê quem volta por ela sem fazer barulho.",
		Pedidos: []Pedido{
			caca("rato", "Comeram a corda do sino de alarme."),
			caca("gosma", "Uma patrulha escorregou numa delas. Ainda rimos disso, mas precisa parar."),
			caca("aranha", "Gostam da torre tanto quanto nós."),
			caca("goblin", "Passam de noite, cada noite por um caminho."),
			caca("arqueiro", "Acertou o meu chapéu. Não vou esperar o segundo tiro."),
			caca("esqueleto", "Alguns saíram do segundo anel e marcham para cá. Faça com respeito."),
			quer("erva_sol", "Mantém acordado quem está de vigia."),
			quer("madeira_carvalho", "Estacas para a paliçada."),
			quer("arnica", "Vigia que cai da torre volta para a torre. Mas volta roxo."),
			quer("barra_aco", "A tranca antiga entortou. Pelo lado de fora."),
			quer("barra_ferro", "Pontas de lança. Espero não precisar."),
			quer("osso", "Trazemos de volta o que dá, e enterramos aqui, com nome quando há nome."),
		},
	},
	{
		Lugar: lugarVilarejo("pouso", "Pouso Seco", 107, 130, "1-22", "Parada de tropeiros entre o brejo e as ruínas."), Quem: "Anastácia", Corpo: 1,
		Saudacao: "Sente longe da janela do oeste. O brejo fala, e a gente acaba prestando atenção.",
		Pedidos: []Pedido{
			caca("gosma", "Seguem o passo das mulas até a porta."),
			caca("goblin", "Aliviaram a carga de um tropeiro. Ele jura que eram vinte."),
			caca("arqueiro", "Atiram nas lanternas da estrada."),
			caca("esqueleto", "Um deles bate à porta toda noite, na mesma hora."),
			quer("erva_sol", "O estoque da casa não chega ao fim da semana."),
			quer("lambari", "Mula não come peixe, mas tropeiro come por três."),
			quer("dourado", "Prato da casa. A casa está sem prato."),
			quer("flor_noturna", "Perto da cama, abafa o sussurro. Ou a gente acredita que abafa."),
			quer("gosma", "Para impermeabilizar as lonas."),
			quer("seda", "Mosquiteiro. Você já dormiu do lado de um brejo?"),
		},
	},
	{
		Lugar: lugarVilarejo("salina", "Salina", 142, 88, "9-32", "Gente que vive do sal, ao sul da Costa Partida."), Quem: "Honorato", Corpo: 0,
		Saudacao: "O sal guarda tudo: peixe, madeira, mágoa. Cuidado onde pisa.",
		Pedidos: []Pedido{
			caca("aranha", "Teia com sal vira vidro. As crianças se cortam."),
			caca("goblin", "Trocaram o nosso sal por areia. Bem feito, até, mas é areia."),
			caca("golem", "Desceu das minas e está cavando a nossa salina."),
			caca("caranguejo", "Um grande entupiu o canal, e os outros vieram ver."),
			quer("dourado", "Para salgar antes que a chuva chegue."),
			quer("tucunare", "Um barril dele vale dois dos outros. Não conte isso lá no brejo."),
			quer("peixe_lua", "Só se deixa pescar por quem não tem pressa."),
			quer("lirio_sal", "Nasce onde a lasca caiu. Colha pela haste."),
			quer("carapaca", "Dá um telhado que dura mais que a casa."),
			quer("madeira_carvalho", "Os tanques antigos apodreceram."),
			quer("madeira_brasa", "Ferve a salmoura sem fazer fumaça."),
		},
	},
	{
		Lugar: lugarVilarejo("abrigo", "Abrigo da Neve", 68, 20, "9-40", "O último teto antes dos Picos do Inverno."), Quem: "Quirina", Corpo: 1,
		Saudacao: "Fale baixo. Não é medo, é costume de quem mora perto dos picos.",
		Pedidos: []Pedido{
			caca("lobo", "Desceram com fome. É eles ou as ovelhas."),
			caca("aranha", "Buscam calor dentro de casa. Do lado de cá, não."),
			caca("golem", "Bloqueou a trilha de baixo e não entende que é trilha."),
			caca("lobo_branco", "Estes não têm fome. Vêm só olhar, e isso me preocupa mais."),
			caca("golem_gelo", "Pararam em volta do abrigo, virados para o norte."),
			quer("couro", "Botas. Aqui um dedo custa caro."),
			quer("madeira_carvalho", "Fogo que passe da meia-noite."),
			quer("madeira_aroeira", "Esteios. A neve pesa mais do que parece."),
			quer("madeira_brasa", "Uma acha basta para uma noite inteira."),
			quer("madeira_cedro", "Porta de cedro não congela na dobradiça."),
			quer("minerio_estelar", "Encoste na parede e ouça. Avisa quando a neve vai descer."),
			quer("pele_branca", "Uma manta para quem chegar sem nenhuma."),
			quer("barra_lua", "Para um sino pequeno, de achar gente perdida."),
		},
	},
	{
		Lugar: lugarVilarejo("fundicao_velha", "Fundição Velha", 168, 122, "28-50", "Antigo galpão de moldagem a leste das ruínas, reaberto por ferreiros para quem desce à Fenda do Sino."), Quem: "Belchior", Corpo: 0,
		Saudacao: "Não encoste o ouvido no chão depois do entardecer. Se você ouvir compasso, volte para cá.",
		Pedidos: []Pedido{
			caca("caranguejo", "Subiram pela encosta seca e estão entupindo o canal de resfriamento."),
			caca("lobo_branco", "Dois desceram até a estrada de cinzas. Não rosnaram, só ficaram escutando o chão."),
			caca("golem_gelo", "Chegou perto da fornalha sem derreter. Isso não é bom sinal."),
			caca("cao_cinza", "Saem da fenda quando o chão vibra. Em bando, não deixam ninguém descer."),
			caca("colosso_sino", "Carregam pedaços do sino no peito e batem no basalto até a janela tremer."),
			quer("madeira_cedro", "Lenha seca que aguenta o calor da ecolita sem estalar."),
			quer("minerio_estelar", "Para calçar os moldes novos antes que o metal comece a vibrar."),
			quer("barra_estelar", "Aro de estelita segura a vibração do forno quando o vento vira do sul."),
			quer("madeira_sino", "Cabo de pau-sino não racha nem quando a bigorna canta."),
			quer("minerio_eco", "Ecolita bruta da borda da fenda. Traga antes que esfrie."),
			quer("peixe_eco", "Peixe da lagoa mineral. Sustenta quem passa o dia diante da fornalha."),
			quer("flor_eco", "Flor-de-eco para os elixires de quem desce ao fundo da fenda."),
			quer("barra_eco", "Barras de ecolita prontas para a fundição dos moldes fundos."),
			quer("cinza_viva", "Cinza que nunca esfria: mantém a brasa acesa até de madrugada."),
			quer("nucleo_eco", "Núcleo de eco. Encoste num molde e ele responde no mesmo compasso."),
		},
	},
}
