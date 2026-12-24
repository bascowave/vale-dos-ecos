// As missões do vale: cada quadro tem uma história em capítulos, feita uma única vez por personagem.
// Para escrever um capítulo novo, acrescente-o ao fim da lista (o progresso salvo é a posição nela).
// As etapas são feitas em ordem. Nível exigido, ouro e experiência saem delas (veja `src/contratos.ts`); `itens` é o prêmio extra.
import type { Pericia } from './conteudo.ts';

export interface Etapa {
  tipo: 'cacar' | 'entregar' | 'fabricar' | 'visitar';
  alvo: string;        // criatura, item ou lugar
  quantidade: number;
  texto: string;       // o que a pessoa diz ao pedir
}
export interface Missao { nome: string; abertura: string; etapas: Etapa[]; fim: string; itens: Record<string, number>; exige?: Partial<Record<Pericia, number>> }
export interface Historia { nome: string; quem: string; missoes: Missao[] }

const etapa = (tipo: Etapa['tipo']) => (alvo: string, quantidade: number, texto: string): Etapa => ({ tipo, alvo, quantidade, texto });
const caca = etapa('cacar'), traz = etapa('entregar'), faz = etapa('fabricar');
const vai = (alvo: string, texto: string): Etapa => ({ tipo: 'visitar', alvo, quantidade: 1, texto });

export const HISTORIAS: Record<string, Historia> = {
  vila: {
    nome: 'Um sino pequeno', quem: 'Benedito',
    missoes: [
      {
        nome: 'Mãos na massa', abertura: 'Quero fundir um sino. Pequeno. Não faça essa cara: primeiro preciso saber se a gente ainda sabe acender um forno sem ajuda.',
        etapas: [
          traz('minerio_cobre', 110, 'Cobre serve para errar. E eu vou errar bastante.'),
          faz('barra_cobre', 40, 'Agora você. Um sineiro que não sabe fundir só sabe bater.'),
          traz('barra_cobre', 40, 'Deixe na bancada. Quero ver onde a sua mão tremeu.'),
        ],
        fim: 'Tortas, mas são nossas. Foi alguém que fez, e dá para saber quem.', itens: { lambari_assado: 8 },
      },
      {
        nome: 'Molde e fogo', abertura: 'O molde racha se o fogo for impaciente. Preciso de lenha que queime devagar e de ferro para a armação.',
        etapas: [
          traz('madeira_carvalho', 185, 'Carvalho. Pinho estala, e susto entorta molde.'),
          faz('barra_ferro', 70, 'A armação tem de aguentar o peso sem reclamar.'),
          traz('barra_ferro', 70, 'Agora, sim, tem jeito de coisa séria.'),
        ],
        fim: 'Anselmo passou a noite ao lado do forno. Ninguém pediu. Ele disse que forno sem dono assa a casa.', itens: { picareta_ferro: 1 },
      },
      {
        nome: 'O metal que soa', abertura: 'Sino de cobre faz barulho. Para soar, tem de ser prata-lua. Vá até as minas e escute antes de quebrar qualquer coisa.',
        etapas: [
          vai('minas', 'Encoste a mão na parede. Se tremer no ritmo de picareta, é golem. Se não tremer, é veio.'),
          faz('barra_lua', 115, 'Bata uma na outra, de leve. Ouviu? É por isso.'),
          traz('barra_lua', 115, 'Devagar. Não quero que soe antes da hora.'),
        ],
        fim: 'Está pronto e cabe numa mão. Pendurei sem corda: quem quiser tocar vai ter de subir até lá. Todas as vezes.', itens: { elixir: 5 },
      },
    ],
  },
  moinho: {
    nome: 'A roda travada', quem: 'Filomena',
    missoes: [
      {
        nome: 'Paiol aberto', abertura: 'Antes da colheita eu preciso de um paiol que feche. Hoje quem manda nele são os ratos.',
        etapas: [
          caca('rato', 60, 'Primeiro os ratos. Os de fora, que são os que chamam os outros.'),
          traz('madeira_pinho', 155, 'Agora tábua. Buraco tapado com conversa eles roem.'),
        ],
        fim: 'Fechou. Escute que beleza: nada.', itens: { pao: 12 },
      },
      {
        nome: 'No mesmo compasso', abertura: 'Reparou que as gosmas pulam todas igual? Minha avó dizia que é passo de gente. De gente correndo.',
        etapas: [
          caca('gosma', 135, 'Tire essas do canteiro. E conte o compasso, se conseguir.'),
          traz('erva_sol', 255, 'Chá para a roça inteira. Ninguém dormiu direito.'),
          vai('brejo', 'Dizem que elas vêm de lá. Vá ver, e volte para me contar. Não precisa entrar fundo.'),
        ],
        fim: 'O brejo também tem compasso, então. Bom, já sei de onde vem. Quem corria, e para onde, é outra pergunta.', itens: { pocao_vida: 3 },
      },
      {
        nome: 'Que continue travada', abertura: 'A trava da roda está gasta. Teve quem dissesse: “deixa rodar, Filomena, mói sozinha”. Moía mesmo. É por isso que está travada.',
        etapas: [
          caca('lobo', 140, 'O ferreiro não vem enquanto os lobos estiverem na estrada.'),
          faz('barra_ferro', 65, 'Trava nova, de ferro. A de madeira aguentou mais de cem anos.'),
          traz('barra_ferro', 65, 'Segure a roda enquanto eu bato. Sentiu o puxão? Ela ainda quer ir.'),
        ],
        fim: 'Pronto. Amanhã a gente mói à mão, e depois de amanhã também.', itens: { manto_seda: 1 },
      },
    ],
  },
  porteira: {
    nome: 'Metade da matilha', quem: 'Gaspar',
    missoes: [
      {
        nome: 'Lenha antes do frio', abertura: 'O inverno desce dos picos sem avisar. Ajude a encher o galpão, e depois a gente fala dos lobos.',
        etapas: [
          traz('madeira_pinho', 170, 'Para cada árvore que cair, eu planto outra. Trato meu com o Pinheiral.'),
          caca('rato', 55, 'Agora os ratos, que já estão morando na lenha nova.'),
        ],
        fim: 'Galpão cheio. Pode ficar com um machado, você já sabe para que lado ele corta.', itens: { machado_tosco: 1, pao: 6 },
      },
      {
        nome: 'Os que ficaram', abertura: 'Esses lobos já tiveram casa, sabia? Uns subiram atrás do dono. Os daqui não quiseram.',
        etapas: [
          vai('bosque', 'Vá olhar de perto. Conte quantos são antes de levantar a espada.'),
          caca('lobo', 75, 'Só os que descem até a porteira. O bosque é deles.'),
          traz('presa', 30, 'Penduro na entrada. Lobo entende recado.'),
        ],
        fim: 'Ontem um deles sentou do outro lado da cerca e ficou olhando. Não empurrou. Já é alguma coisa.', itens: { machado_ferro: 1 },
      },
      {
        nome: 'Uma porteira nova', abertura: 'A porteira é mais velha que a cerca, e agora cedeu. Vou fazer outra, igual, no mesmo lugar. Igual não: com a minha mão.',
        etapas: [
          caca('aranha', 75, 'A pilha de carvalho virou ninho. Limpe para mim.'),
          traz('madeira_carvalho', 225, 'Carvalho do bom. É para os meus netos reclamarem dela.'),
          traz('couro', 60, 'Dobradiça de couro não range. Quem chega de noite agradece.'),
        ],
        fim: 'Feche quando sair. E abra quando voltar, que é a parte que o povo esquece.', itens: { cota_ferro: 1 },
      },
    ],
  },
  ladeira: {
    nome: 'Vizinhos de pedra', quem: 'Eulália',
    missoes: [
      {
        nome: 'Lamparinas', abertura: 'Mina escura é mina que engole gente. Vamos começar pela luz.',
        etapas: [
          caca('gosma', 50, 'Elas apagam as lamparinas quando escorrem. Limpe a galeria.'),
          traz('minerio_cobre', 145, 'Agora o cobre. Uma lamparina para cada curva.'),
        ],
        fim: 'Dá para ver o fundo. É mais longe do que eu pensava.', itens: { picareta_tosca: 1, lambari_assado: 8 },
      },
      {
        nome: 'De quem é a mina', abertura: 'Os goblins dizem que moravam aqui antes. Meu avô dizia que era mentira. Ele dizia rápido demais.',
        etapas: [
          caca('goblin', 70, 'Os que descem armados eu não posso deixar passar.'),
          vai('acampamento', 'Vá ver como vivem. Repare nas fogueiras: nunca no mesmo lugar.'),
          traz('minerio_ferro', 135, 'Ferro para as escoras. Deixe a galeria do norte como está. Essa não é nossa.'),
        ],
        fim: 'Deixei uma picareta na boca da galeria do norte. De manhã não estava mais lá. Tinha um pão no lugar.', itens: { picareta_ferro: 1 },
      },
      {
        nome: 'Fim do expediente', abertura: 'Tem golem cavando para o lado das casas. Não é maldade. Ninguém nunca disse a eles que podiam parar.',
        etapas: [
          caca('golem', 60, 'Pare os que estão na nossa direção. Só esses.'),
          traz('nucleo', 12, 'Quero os núcleos. Encoste um no ouvido: ainda está batendo ponto.'),
          traz('barra_ferro', 45, 'E agora uma parede, para o próximo ter de dar a volta.'),
        ],
        fim: 'Guardei os núcleos num pano, longe da pedra. Pararam de bater hoje cedo. Eu disse a eles que podiam.', itens: { picareta_lua: 1 },
      },
    ],
  },
  atalaia: {
    nome: 'Nomes na pedra', quem: 'Venâncio',
    missoes: [
      {
        nome: 'Torre em pé', abertura: 'Um posto de vigia que balança com o vento vigia pouco. Dê uma mão antes que anoiteça.',
        etapas: [
          caca('aranha', 35, 'A torre está toda tecida. Bonito, até. Limpe.'),
          traz('madeira_carvalho', 70, 'Estacas para a paliçada.'),
        ],
        fim: 'Agora dá para subir sem rezar.', itens: { dourado_assado: 5 },
      },
      {
        nome: 'Olhos na estrada', abertura: 'Alguém conta as nossas rondas. Quando a gente muda a hora, eles mudam também.',
        etapas: [
          caca('goblin', 55, 'Os batedores, primeiro.'),
          caca('arqueiro', 55, 'Agora os que atiram das pedras. Use as árvores.'),
          traz('barra_ferro', 35, 'Pontas de lança. Continuo esperando não precisar.'),
        ],
        fim: 'Aprendi com eles: agora cada ronda sai por um caminho.', itens: { espada_ferro: 1 },
      },
      {
        nome: 'O segundo anel', abertura: 'Os que marcham das ruínas eram a guarda de uma cidade. Trago de volta quem consigo. Precisa de respeito, e de alguém que bata forte.',
        etapas: [
          caca('esqueleto', 90, 'Eles erguem a arma bem alto. Saia da frente e termine depressa.'),
          traz('osso', 70, 'Traga o que puder. Cada um ganha uma pedra.'),
          vai('ruinas', 'Vá até lá e leia os nomes no muro de dentro. Os que ainda der para ler.'),
        ],
        fim: 'Uma fileira inteira de pedras novas. Em onze delas já tem nome.', itens: { elixir: 4 },
      },
      {
        nome: 'Troca de turno', abertura: 'Falta um. O que comanda. Não vai sozinho quem tem juízo: chame gente.',
        etapas: [caca('guardiao', 1, 'Ele vai perguntar quem assume o turno. Alguém devia responder.')],
        fim: 'Deixei uma pedra sem nome ao lado das outras. Um dia alguém descobre qual é. Até lá, a vigia desta noite é minha.', itens: { cota_lua: 1, pocao_vida: 10 },
      },
    ],
  },
  pouso: {
    nome: 'O que o brejo diz', quem: 'Anastácia',
    missoes: [
      {
        nome: 'Casa cheia', abertura: 'Três caravanas numa noite e a despensa vazia. Se ajudar, a sopa é por conta da casa.',
        etapas: [
          traz('lambari', 160, 'Peixe. Muito. Tropeiro come por três.'),
          caca('gosma', 55, 'E tire as gosmas da porta, que as mulas empacaram.'),
        ],
        fim: 'Dormiram todos. Quer dizer, quase todos. Um acordou falando.', itens: { lambari_assado: 15 },
      },
      {
        nome: 'Sono pesado', abertura: 'Quem dorme virado para o oeste acorda dizendo coisas. Sempre as mesmas. Quero saber se é a casa ou se é o brejo.',
        etapas: [
          vai('brejo', 'Fique um pouco por lá, em silêncio. Não responda, se ouvir.'),
          traz('flor_noturna', 180, 'Traga da lama onde o som é mais claro. Lá ela nasce mais cerrada.'),
          traz('seda', 90, 'Vou forrar a parede do oeste.'),
        ],
        fim: 'Com a parede forrada, dormiram. Mas uma criança anotou o que ouviu antes. “A estrada ainda arde, vou pelo sul.” Que estrada?', itens: { pocao_vida: 8 },
      },
      {
        nome: 'Recado sem dono', abertura: 'Juntei os papéis de quem acordou falando. Não são sonhos. É um recado, e foi decorado por alguém que tinha medo de esquecer.',
        etapas: [
          caca('esqueleto', 100, 'Um deles bate à porta toda noite. Abra caminho até a estrada.'),
          vai('ruinas', 'O recado é para lá, disso tenho certeza. Veja se ainda há quem receba.'),
          traz('flor_noturna', 250, 'Quero ouvir a noite inteira, sem dormir e sem medo. Para isso preciso de muito chá.'),
        ],
        fim: 'Falta um pedaço, e o que falta é o nome. Guardei tudo numa lata. Recado não estraga.', itens: { elixir: 5 },
      },
    ],
  },
  salina: {
    nome: 'A lasca', quem: 'Honorato',
    missoes: [
      {
        nome: 'Sal da terra', abertura: 'A chuva vem aí e metade do peixe está sem sal. Corra comigo.',
        etapas: [
          caca('aranha', 45, 'Teia com sal vira vidro. Limpe os tanques.'),
          traz('dourado', 90, 'Dourado fresco. Quanto mais gordo, melhor segura o sal.'),
        ],
        fim: 'Tudo coberto, e os primeiros pingos agora. Isso é que é hora.', itens: { dourado_assado: 10 },
      },
      {
        nome: 'Água fervida', abertura: 'Um golem desceu das minas e fica cavando no mesmo ponto da salina. Sempre no mesmo. Quero saber o que ele acha que tem ali.',
        etapas: [
          caca('golem', 55, 'Tire os que desceram, antes que o mar entre pelo buraco.'),
          traz('madeira_brasa', 135, 'Agora ferver o que alagou. Pau-brasa não faz fumaça.'),
        ],
        fim: 'No fundo do buraco tinha uma pedra roxa, do tamanho de uma unha. Vibrava. Tapei de novo.', itens: { machado_lua: 1 },
      },
      {
        nome: 'O fundo da lagoa', abertura: 'Os caranguejos se juntam em volta de uma lagoa e não saem. Tem mais pedra lá embaixo, aposto.',
        etapas: [
          caca('caranguejo', 80, 'Abra passagem. Devagar, que eles não começaram a briga.'),
          traz('peixe_lua', 115, 'Os peixes de lá brilham de noite. Traga alguns, para eu ver de perto.'),
          traz('lirio_sal', 115, 'E lírios da beira. Vou plantar por cima. Raiz segura melhor que pedra.'),
        ],
        fim: 'Plantado. Quem passar vai ver só flor. O que tem embaixo fica entre nós e quem perguntar direito.', itens: { elixir: 10 },
      },
    ],
  },
  abrigo: {
    nome: 'Porta aberta', quem: 'Quirina',
    missoes: [
      {
        nome: 'Botas e lenha', abertura: 'A porta daqui não tem tranca. Tem é que ter fogo do lado de dentro.',
        etapas: [
          caca('lobo', 40, 'Afaste os que estão rondando as ovelhas.'),
          traz('couro', 50, 'Botas. Sempre chega alguém descalço.'),
          traz('madeira_carvalho', 95, 'E lenha para passar da meia-noite.'),
        ],
        fim: 'Sobrou um par. Deixei perto da porta, do lado de fora.', itens: { pocao_vida: 5 },
      },
      {
        nome: 'A trilha de baixo', abertura: 'Não chega ninguém há dias. Ou não tem quem suba, ou não tem trilha.',
        etapas: [
          caca('golem', 70, 'Eles param bem no meio do caminho. Tire-os de lá.'),
          traz('madeira_brasa', 135, 'Uma tocha a cada cem passos.'),
          traz('barra_lua', 35, 'E um sino em cada curva, para achar quem se perdeu.'),
        ],
        fim: 'Chegaram dois ontem, seguindo o som. Um deles calçou as botas.', itens: { espada_lua: 1 },
      },
      {
        nome: 'Quem vem olhar', abertura: 'Os lobos-brancos sentam em volta da casa e olham para a porta. Não querem entrar. Acho que esperam alguém sair.',
        etapas: [
          caca('lobo_branco', 60, 'Só enquanto eu conserto o telhado. Depois deixe que voltem.'),
          traz('pele_branca', 25, 'Mantas. Que sirvam para aquecer alguém, ao menos.'),
          traz('madeira_cedro', 90, 'Porta nova, de cedro. Ele só nasce na neve, então não estranha o frio.'),
        ],
        fim: 'De noite chamei pela porta, só para ver. Um deles levantou as orelhas. Cachorro nenhum esquece isso.', itens: { elixir: 10 },
      },
      {
        nome: 'Fale baixo', abertura: 'Lá em cima tem alguém que não desce. Faz tanto tempo que ninguém lembra se ele não quer ou se não pode. Leve gente. E leve uma manta.',
        etapas: [
          vai('picos', 'Suba, e escute. É tão quieto que dá para ouvir o próprio sangue.'),
          caca('soberano', 1, 'Não sei o que dizer dele. Vá, e volte para ver.'),
        ],
        fim: 'O vento parou um instante, eu senti daqui. Depois ouvi uma coisa, bem baixinho, como metal. Você também ouviu?', itens: { espada_estelar: 1 },
      },
    ],
  },
};
