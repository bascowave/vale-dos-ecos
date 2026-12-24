// Os vilarejos do vale: onde ficam, quem cuida do quadro e o que se pede em cada um.
// Para criar um pedido novo, acrescente uma linha. Quantidade, pagamento e nível exigido saem do próprio alvo (veja `Mundo.contratoDe`).
// Só se pedem recursos e materiais: a entrega sai sozinha da mochila ou do cofre, e não deve levar a comida nem a espada de ninguém.
import type { Lugar } from './mapa.ts';

export interface Pedido { tipo: 'entregar' | 'cacar'; alvo: string; texto: string }
export interface Vilarejo extends Lugar { vilarejo: true; quem: string; corpo: 0 | 1; saudacao: string; pedidos: Pedido[] }

const quer = (alvo: string, texto: string): Pedido => ({ tipo: 'entregar', alvo, texto });
const caca = (alvo: string, texto: string): Pedido => ({ tipo: 'cacar', alvo, texto });
const lugar = (id: string, nome: string, x: number, y: number, nivel: string, descricao: string) => ({ id, nome, x, y, raio: 6, nivel, descricao: `${descricao} Quadro de contratos próprio. Zona segura.`, vilarejo: true as const });

export const VILAREJOS: Vilarejo[] = [
  {
    ...lugar('moinho', 'Moinho Velho', 56, 108, '1-12', 'Roças e um moinho parado, a caminho do acampamento.'), quem: 'Filomena', corpo: 1,
    saudacao: 'Aqui se mói à mão. Dá trabalho, e é por isso que tem serviço.',
    pedidos: [
      caca('rato', 'Entraram no paiol outra vez. Desta vez levaram até o saco.'),
      caca('gosma', 'Tem uma pulando no canteiro no mesmo compasso desde ontem. Ninguém dorme.'),
      caca('lobo', 'Rondam o cercado das cabras quando a lua sobe.'),
      caca('aranha', 'Teceram de um lado a outro da estrada. A carroça não passa.'),
      quer('erva_sol', 'Para o chá de quem trabalha na roça.'),
      quer('madeira_pinho', 'A cerca do lado norte caiu com o vento.'),
      quer('lambari', 'A panela é grande e o rio fica longe.'),
      quer('couro', 'As correias do moinho estão por um fio.'),
      quer('gosma', 'Veda telhado melhor que barro. Não pergunte quem descobriu.'),
      quer('barra_cobre', 'O tacho furou, e tacho aqui é de todo mundo.'),
    ],
  },
  {
    ...lugar('porteira', 'Porteira', 56, 55, '1-14', 'Casas de lenhadores entre o Pinheiral e o Bosque Antigo.'), quem: 'Gaspar', corpo: 0,
    saudacao: 'Feche a porteira quando sair. Os lobos já aprenderam a empurrar.',
    pedidos: [
      caca('rato', 'Roem o cabo dos machados. Deve ser o sal da mão.'),
      caca('gosma', 'Grudou no eixo da serra. Tirei uma, vieram três.'),
      caca('lobo', 'O bando chegou perto demais das crianças.'),
      caca('aranha', 'Fizeram teia na pilha de lenha seca.'),
      quer('madeira_pinho', 'Encomenda da vila: vigas para um telhado novo.'),
      quer('madeira_carvalho', 'Cabo de carvalho não quebra na mão da gente.'),
      quer('presa', 'Penduramos na porteira. Os outros lobos entendem o recado.'),
      quer('couro', 'Luvas. O inverno desce dos picos sem avisar.'),
      quer('minerio_cobre', 'O ferreiro daqui faz prego, se tiver com o quê.'),
      quer('seda', 'Corda de seda segura tora que corda comum não segura.'),
    ],
  },
  {
    ...lugar('ladeira', 'Ladeira', 112, 50, '1-24', 'Povoado de mineiros, na subida para as Minas Altas.'), quem: 'Eulália', corpo: 1,
    saudacao: 'Quem desce da mina com as duas mãos ganha sopa. Quem traz minério ganha ouro.',
    pedidos: [
      caca('gosma', 'Escorrem pela galeria velha e apagam as lamparinas.'),
      caca('aranha', 'O túnel de baixo virou tear.'),
      caca('goblin', 'Dizem que a mina é deles. Pode ser. A picareta que levaram é minha.'),
      caca('golem', 'Um deles cava na direção das casas, e não há quem o convença a parar.'),
      quer('minerio_cobre', 'O primeiro minério que se aprende a pedir.'),
      quer('minerio_ferro', 'Trilho novo, para a carroça não descer sozinha.'),
      quer('minerio_lua', 'Vamos guardar um pouco. Metal de sino não se vende todo.'),
      quer('barra_cobre', 'Lamparinas. Muitas lamparinas.'),
      quer('barra_ferro', 'Escoras de madeira já não bastam.'),
      quer('nucleo', 'Quero ouvir um de perto, para saber quando os outros se aproximam.'),
      quer('madeira_pinho', 'Escora de pinho range antes de quebrar. É aviso.'),
    ],
  },
  {
    ...lugar('atalaia', 'Atalaia', 122, 96, '1-24', 'Posto de vigia na estrada das ruínas.'), quem: 'Venâncio', corpo: 0,
    saudacao: 'Daqui se vê a estrada inteira. Não se vê quem volta por ela sem fazer barulho.',
    pedidos: [
      caca('rato', 'Comeram a corda do sino de alarme.'),
      caca('gosma', 'Uma patrulha escorregou numa delas. Ainda rimos disso, mas precisa parar.'),
      caca('aranha', 'Gostam da torre tanto quanto nós.'),
      caca('goblin', 'Passam de noite, cada noite por um caminho.'),
      caca('arqueiro', 'Acertou o meu chapéu. Não vou esperar o segundo tiro.'),
      caca('esqueleto', 'Alguns saíram do segundo anel e marcham para cá. Faça com respeito.'),
      quer('erva_sol', 'Mantém acordado quem está de vigia.'),
      quer('madeira_carvalho', 'Estacas para a paliçada.'),
      quer('barra_ferro', 'Pontas de lança. Espero não precisar.'),
      quer('osso', 'Trazemos de volta o que dá, e enterramos aqui, com nome quando há nome.'),
    ],
  },
  {
    ...lugar('pouso', 'Pouso Seco', 107, 130, '1-22', 'Parada de tropeiros entre o brejo e as ruínas.'), quem: 'Anastácia', corpo: 1,
    saudacao: 'Sente longe da janela do oeste. O brejo fala, e a gente acaba prestando atenção.',
    pedidos: [
      caca('gosma', 'Seguem o passo das mulas até a porta.'),
      caca('goblin', 'Aliviaram a carga de um tropeiro. Ele jura que eram vinte.'),
      caca('arqueiro', 'Atiram nas lanternas da estrada.'),
      caca('esqueleto', 'Um deles bate à porta toda noite, na mesma hora.'),
      quer('erva_sol', 'O estoque da casa não chega ao fim da semana.'),
      quer('lambari', 'Mula não come peixe, mas tropeiro come por três.'),
      quer('dourado', 'Prato da casa. A casa está sem prato.'),
      quer('flor_noturna', 'Perto da cama, abafa o sussurro. Ou a gente acredita que abafa.'),
      quer('gosma', 'Para impermeabilizar as lonas.'),
      quer('seda', 'Mosquiteiro. Você já dormiu do lado de um brejo?'),
    ],
  },
  {
    ...lugar('salina', 'Salina', 142, 88, '9-32', 'Gente que vive do sal, ao sul da Costa Partida.'), quem: 'Honorato', corpo: 0,
    saudacao: 'O sal guarda tudo: peixe, madeira, mágoa. Cuidado onde pisa.',
    pedidos: [
      caca('aranha', 'Teia com sal vira vidro. As crianças se cortam.'),
      caca('goblin', 'Trocaram o nosso sal por areia. Bem feito, até, mas é areia.'),
      caca('golem', 'Desceu das minas e está cavando a nossa salina.'),
      caca('caranguejo', 'Um grande entupiu o canal, e os outros vieram ver.'),
      quer('dourado', 'Para salgar antes que a chuva chegue.'),
      quer('peixe_lua', 'Só se deixa pescar por quem não tem pressa.'),
      quer('lirio_sal', 'Nasce onde a lasca caiu. Colha pela haste.'),
      quer('carapaca', 'Dá um telhado que dura mais que a casa.'),
      quer('madeira_carvalho', 'Os tanques antigos apodreceram.'),
      quer('madeira_brasa', 'Ferve a salmoura sem fazer fumaça.'),
    ],
  },
  {
    ...lugar('abrigo', 'Abrigo da Neve', 68, 20, '9-40', 'O último teto antes dos Picos do Inverno.'), quem: 'Quirina', corpo: 1,
    saudacao: 'Fale baixo. Não é medo, é costume de quem mora perto dos picos.',
    pedidos: [
      caca('lobo', 'Desceram com fome. É eles ou as ovelhas.'),
      caca('aranha', 'Buscam calor dentro de casa. Do lado de cá, não.'),
      caca('golem', 'Bloqueou a trilha de baixo e não entende que é trilha.'),
      caca('lobo_branco', 'Estes não têm fome. Vêm só olhar, e isso me preocupa mais.'),
      caca('golem_gelo', 'Pararam em volta do abrigo, virados para o norte.'),
      quer('couro', 'Botas. Aqui um dedo custa caro.'),
      quer('madeira_carvalho', 'Fogo que passe da meia-noite.'),
      quer('madeira_brasa', 'Uma acha basta para uma noite inteira.'),
      quer('madeira_cedro', 'Porta de cedro não congela na dobradiça.'),
      quer('minerio_estelar', 'Encoste na parede e ouça. Avisa quando a neve vai descer.'),
      quer('pele_branca', 'Uma manta para quem chegar sem nenhuma.'),
      quer('barra_lua', 'Para um sino pequeno, de achar gente perdida.'),
    ],
  },
];
