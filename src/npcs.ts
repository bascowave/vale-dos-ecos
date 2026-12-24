// Quem atende em cada serviço da vila. Cada pessoa cuida de uma coisa só; quem cuida dos quadros dos vilarejos está em src/vilarejos.ts.
// O serviço continua sendo a estrutura ao lado: planos e agentes vão até ela, e a pessoa é a porta de entrada de quem joga na tela.
import type { Aparencia } from './aparencia.ts';
import type { Servico } from './mapa.ts';

export interface Npc { id: string; nome: string; papel: string; servico: Servico; x: number; y: number; aparencia: Aparencia; saudacao: string }

/** A quantas casas alguém ouve o outro: é a distância para aceitar uma missão. */
export const ALCANCE_CONVERSA = 3;

export const NPCS: Npc[] = [
  { id: 'evaristo', nome: 'Evaristo', papel: 'Guarda do cofre', servico: 'cofre', x: 77, y: 76, aparencia: [0, 1, 1, 7, 0, 4, 1, 6, 5], saudacao: 'O que entra aqui, sai igual. Nem mais novo, nem mais velho.' },
  { id: 'rufina', nome: 'Rufina', papel: 'Ferreira', servico: 'forja', x: 74, y: 79, aparencia: [1, 3, 7, 3, 1, 0, 0, 9, 1], saudacao: 'Este forno só fica aceso comigo do lado. Fale o que precisa.' },
  { id: 'cosme', nome: 'Cosme', papel: 'Artesão', servico: 'bancada', x: 76, y: 84, aparencia: [0, 4, 12, 1, 0, 1, 1, 2, 3], saudacao: 'Couro, cabo e costura. O que é de bater no ferro é com a Rufina.' },
  { id: 'zulmira', nome: 'Zulmira', papel: 'Cozinheira', servico: 'fogueira', x: 81, y: 79, aparencia: [1, 5, 10, 0, 0, 0, 2, 4, 1], saudacao: 'Peixe ou poção? A panela é outra, o fogo é o mesmo.' },
  { id: 'leocadio', nome: 'Leocádio', papel: 'Leiloeiro', servico: 'mercado', x: 86, y: 79, aparencia: [0, 2, 4, 2, 2, 2, 1, 3, 5], saudacao: 'Eu não compro nem vendo. Só apresento quem tem a quem procura.' },
  { id: 'benedito', nome: 'Benedito', papel: 'Cuida do quadro', servico: 'quadro', x: 81, y: 75, aparencia: [0, 6, 1, 0, 0, 3, 0, 1, 1], saudacao: 'O quadro é da praça toda. O sino é ideia minha.' },
];
