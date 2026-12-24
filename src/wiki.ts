// Dados da wiki. Os números vêm do próprio jogo; aqui só se escrevem os textos.
// Ao criar um item, criatura, recurso ou estrutura, escreva a descrição abaixo (há um teste que cobra).
import * as conteudo from './conteudo.ts';
import { LUGARES, type Estrutura, type Mapa } from './mapa.ts';

/** `classe` separa os bichos do vale (fauna) do que não nasceu bicho (monstro). Chefes têm seção própria. */
export const BICHOS: Record<string, { classe: 'fauna' | 'monstro'; texto: string }> = {
  rato: { classe: 'fauna', texto: 'Vive de restos nas beiradas da vila e só morde quando apanha. É a primeira caça de quase todo mundo, e o couro dele vira o primeiro gibão.' },
  gosma: { classe: 'monstro', texto: 'Um bocado de brejo que aprendeu a pular. Não procura briga, mas quem encosta pode sair com a pele ardendo.' },
  lobo: { classe: 'fauna', texto: 'Dono do Bosque Antigo. Um lobo ferido uiva, e quem estiver por perto vem ajudar: conte quantos há em volta antes do primeiro golpe.' },
  aranha: { classe: 'fauna', texto: 'Tece no campo aberto, longe da vila, e corre mais do que parece. A picada é fraca; o que derruba é o veneno que fica.' },
  goblin: { classe: 'monstro', texto: 'Saqueia as minas e guarda o que rouba, por isso anda com minério e pão no bolso. Raramente está sozinho.' },
  arqueiro: { classe: 'monstro', texto: 'Goblin com paciência. Fica no lugar e atira, a menos que haja uma parede ou uma árvore no caminho.' },
  esqueleto: { classe: 'monstro', texto: 'Resto da guarda das Ruínas de Cinza, ainda de plantão. Ergue a arma bem alto antes do golpe pesado, e é nessa hora que se sai da frente.' },
  golem: { classe: 'monstro', texto: 'Pedra das Minas Altas em volta de um núcleo que ainda pulsa. Ignora quem passa. Provocado, bate no chão com o corpo inteiro.' },
  guardiao: { classe: 'monstro', texto: 'Comandava a guarda das ruínas e não aceitou a queda delas. Chama os esqueletos quando se vê em apuros e não perdoa luta demorada.' },
  caranguejo: { classe: 'fauna', texto: 'Come lírio-de-sal e carrega nas costas a melhor armadura da Costa Partida. Pacífico até alguém tentar levá-la.' },
  lobo_branco: { classe: 'fauna', texto: 'Parente maior do lobo do bosque, criado na neve. Caça em grupo em volta do Soberano, e brigar com um é brigar com a matilha.' },
  golem_gelo: { classe: 'monstro', texto: 'Anda devagar pelos picos e deixa em paz quem o deixa em paz. O golpe no chão alcança o dobro da distância do golem de pedra.' },
  soberano: { classe: 'monstro', texto: 'O inverno dos picos tem dono. Três vezes durante a luta ele chama os lobos-brancos, e quem chega com o grupo incompleto não volta com a coroa.' },
};

export const NATUREZA: Record<string, string> = {
  pinheiro: 'A madeira de todo dia. Enche o Pinheiral, a oeste da vila, e volta rápido depois do corte.',
  carvalho: 'Copa larga e madeira firme, boa para cabos e punhos. Muitos ficam onde os lobos caçam.',
  arvore_brasa: 'Folhas cor de fogo o ano todo. A madeira queima devagar e aguenta a forja da prata-lua.',
  arvore_cedro: 'Só cresce na neve. A madeira clara é leve, e as peças de estelita dependem dela.',
  cobre: 'O primeiro minério do vale, à mostra na Pedreira Velha.',
  ferro: 'Veios avermelhados nas Minas Altas. Duas pedras e um pouco de pinho dão uma barra.',
  prata_lua: 'Brilha no escuro das minas. Dá trabalho para quebrar e se esgota depressa.',
  estelita: 'Pedra roxa que dizem ter caído do céu sobre os picos. É o minério mais duro que se conhece.',
  cardume_lambari: 'Peixe miúdo e numeroso do Lago Espelho. Assado, é a comida mais barata que se faz em casa.',
  cardume_dourado: 'Briga na linha e gosta da água parada do brejo.',
  cardume_lua: 'Pálido como a lua, sobe à superfície só nas lagoas da Costa Partida.',
  erva_sol: 'Flor amarela do Prado das Ervas. Entra na poção de vida.',
  flor_noturna: 'Nasce na lama do brejo e tem miolo claro. É a base das poções.',
  lirio: 'Flor branca que bebe água salgada. Dela se faz o elixir mais forte do vale.',
};

export const COISAS: Record<string, string> = {
  madeira_pinho: 'Leve e fácil de achar. Serve de cabo e também de lenha para fundir ferro.',
  madeira_carvalho: 'Madeira densa para armas e ferramentas de ferro, e lenha para fundir prata-lua.',
  madeira_brasa: 'Vermelha por dentro. Mantém o calor que a prata-lua e a estelita pedem.',
  madeira_cedro: 'Madeira branca dos picos, usada nas armas e ferramentas de estelita.',
  minerio_cobre: 'Pedra alaranjada. Duas viram uma barra.',
  minerio_ferro: 'Mais pesado que o cobre. Os goblins também andam atrás dele.',
  minerio_lua: 'Prata-lua ainda com pedra grudada. Golens de pedra às vezes carregam um pedaço.',
  minerio_estelar: 'Estelita como sai do veio. Também se acha dentro dos golens de gelo.',
  lambari: 'Peixe pequeno. Cru não cura nada: leve à fogueira.',
  dourado: 'Peixe de brejo, melhor assado.',
  peixe_lua: 'Peixe da Costa Partida. Assado, cura mais que uma poção de vida.',
  erva_sol: 'Ervas amarelas, ingrediente da poção de vida.',
  flor_noturna: 'Flor roxa do brejo, ingrediente da poção e do elixir.',
  lirio_sal: 'Flor da costa, ingrediente do elixir do sal.',
  couro: 'De rato ou de lobo, dá no mesmo na bancada.',
  gosma: 'Gruda em tudo. Nas poções, é o que dá liga.',
  presa: 'Presa de lobo, usada no punho da espada de ferro.',
  osso: 'Osso da guarda das ruínas. Reforça a cota de prata-lua.',
  nucleo: 'O coração de um golem de pedra. O Guardião guarda alguns.',
  seda: 'Fio de aranha, mais resistente que couro quando bem tecido.',
  carapaca: 'Placa de caranguejo-couraça. Forma o peito da cota de estelita.',
  pele_branca: 'Pele de lobo-branco, forro da cota de estelita.',
  nucleo_gelo: 'Frio que não derrete. Dá o fio da lâmina de estelita.',
  barra_cobre: 'O começo de toda ferraria.', barra_ferro: 'Base das espadas, cotas e ferramentas de ferro.',
  barra_lua: 'Metal claro e resistente, para quem já conhece as minas.', barra_estelar: 'A barra mais cara da forja.',
  pao: 'Iara vende na vila a qualquer hora. Goblins costumam roubar alguns.',
  lambari_assado: 'O prato do iniciante: um peixe, uma fogueira e pronto.',
  dourado_assado: 'Refeição de quem vai enfrentar as ruínas.',
  pocao_vida: 'Cura e corta o veneno na mesma hora.',
  peixe_lua_assado: 'Prato farto da costa. Não corta veneno.',
  elixir: 'O remédio mais forte do vale, e também corta o veneno. Leve alguns para o Soberano.',
  espada_treino: 'De madeira. Já acompanha quem chega à vila.', espada_cobre: 'A primeira lâmina de verdade.',
  espada_ferro: 'Corta goblin e osso sem reclamar.', espada_lua: 'Lâmina clara, pronta para o Guardião de Cinzas.',
  espada_estelar: 'A melhor espada do vale.',
  gibao_couro: 'Cinco couros e já não se apanha tanto.', manto_seda: 'Leve e mais forte que o couro. Vista antes de visitar os goblins.',
  cota_ferro: 'Pesada, barulhenta e confiável.', cota_lua: 'Feita para as ruínas, com osso das próprias ruínas.',
  cota_estelar: 'Estelita, carapaça e pele branca: a melhor armadura do vale.',
  machado_tosco: 'Pedra amarrada num cabo. Já ajuda.', machado_ferro: 'Derruba carvalho com menos golpes.',
  machado_lua: 'Para quem vive de pau-brasa.', machado_estelar: 'O machado mais rápido do vale.',
  picareta_tosca: 'Pedra contra pedra. Já ajuda.', picareta_ferro: 'Abre os veios das Minas Altas mais depressa.',
  picareta_lua: 'Para quem vive de prata-lua.', picareta_estelar: 'A picareta mais rápida do vale.',
  coroa: 'Troféu do Guardião de Cinzas. Não se veste, mas Iara paga bem.',
  coroa_gelo: 'Troféu do Soberano do Inverno, o objeto mais valioso do vale.',
};

export const SERVICOS: Record<Estrutura['tipo'], string> = {
  cofre: 'Guarda o que não cabe na mochila. O que está aqui não se perde.',
  mercadora: 'Compra quase tudo e vende pão e ferramentas simples. Paga menos quando todo mundo vende a mesma coisa.',
  forja: 'Funde barras, faz espadas e cotas e conserta equipamento gasto.',
  bancada: 'Onde se fazem o gibão, o manto, os machados e as picaretas.',
  fogueira: 'Assa peixe e ferve poções.',
  quadro: 'Pedidos de caça e de entrega, pagos em ouro e experiência.',
  mercado: 'Compra e venda entre jogadores. Anuncie o que sobra ou encomende o que falta: ofertas compatíveis se cruzam sozinhas, e o que ninguém quiser volta em 7 dias.',
};

export function dadosDaWiki(mapa: Mapa) {
  // Cada ponto leva o índice do lugar onde está, ou -1 no campo aberto.
  const onde = (l: readonly { tipo: string; x: number; y: number }[]) => {
    const r: Record<string, [number, number, number][]> = {};
    for (const p of l) (r[p.tipo] ??= []).push([p.x, p.y, LUGARES.findIndex(q => q === mapa.lugarEm(p.x, p.y))]);
    return r;
  };
  return {
    lado: mapa.lado, chao: Buffer.from(mapa.chao).toString('base64'), casas: mapa.casas, estruturas: mapa.estruturas, lugares: LUGARES,
    itens: conteudo.ITENS, recursos: conteudo.RECURSOS, criaturas: conteudo.CRIATURAS, receitas: conteudo.RECEITAS, pericias: conteudo.PERICIAS,
    ondeCriaturas: onde(mapa.criaturas), ondeRecursos: onde(mapa.recursos),
    textos: { bichos: BICHOS, natureza: NATUREZA, coisas: COISAS, servicos: SERVICOS },
  };
}
