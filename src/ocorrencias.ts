// Eventos em dados: o que são, onde e quando acontecem, quanto exigem e quanto pagam. O motor fica em eventos.ts.
// As criaturas daqui ficam fora de CRIATURAS de propósito: assim não viram contrato, caça comum, saque nem ranking de abates.
import { CRIATURAS, type Criatura } from './conteudo.ts';

export type ModeloId = 'lobo_alfa' | 'invasao_prado';
export type Categoria = 'minichefe' | 'evento';

export const CRIATURAS_EVENTO: Record<string, Criatura> = {
  lobo_alfa: { nome: 'Lobo Alfa', nivel: 11, vida: 2900, ataque: 8, defesa: 4, xp: 0, passo: 300, agressivo: false, ouro: [0, 0], renasce: 0, saque: [],
    pancada: { cada: 7500, aviso: 1300, raio: 1, forca: 2, onde: 'alvo' }, furia: { apos: 0, forca: 1.4 }, troca: 8000,
    falas: { inicio: 'Rrrrr...', ajuda: ['Auuuuuuu!'], furia: 'GRRRAAAU!', queda: 'Auuu...' } },
  espantalho: { nome: 'Espantalho Oco', nivel: 8, vida: 900, ataque: 9, defesa: 2, xp: 0, passo: 420, agressivo: false, ouro: [0, 0], renasce: 0, saque: [],
    pancada: { cada: 8000, aviso: 1400, raio: 1, forca: 1.9, onde: 'alvo' }, furia: { apos: 0, forca: 1 }, troca: 8000,
    falas: { inicio: 'Quem plantou, plantou. Agora eu colho.', ajuda: [], furia: '', queda: 'Só... palha...' } },
};
/** Ficha de qualquer criatura do vale, comum ou de evento. */
export const ficha = (tipo: string): Criatura => CRIATURAS[tipo] ?? CRIATURAS_EVENTO[tipo];

/** Faixas [mínimo, máximo] sorteadas para cada pessoa. */
export interface TabelaPremio { xp: number; ouro: [number, number]; fragmentos: number; itens: Record<string, [number, number]>; raros: { item: string; chance: number }[] }
export interface Modelo {
  id: ModeloId; nome: string; categoria: Categoria; lugar: string; resumo: string;
  x: number; y: number; raio: number;            // área da luta: só nela se conta, se fere e se é ferido
  minimo: number; recomendado: [number, number]; // níveis de combate
  anuncio: number; limite: number;               // antecedência do aviso e duração máxima, em ms
  fases: { nome: string; objetivo: string }[];
  pontos: number; premio: TabelaPremio;
}

const MIN = 60_000;
export const MODELOS: Record<ModeloId, Modelo> = {
  lobo_alfa: {
    id: 'lobo_alfa', nome: 'Lobo Alfa', categoria: 'minichefe', lugar: 'bosque', resumo: 'O chefe da matilha do Bosque Antigo. Investe, chama os lobos e se enfurece no fim.',
    x: 29, y: 60, raio: 9, minimo: 7, recomendado: [9, 12], anuncio: 3 * MIN, limite: 10 * MIN,
    fases: [{ nome: 'A caçada', objetivo: 'Derrote o Lobo Alfa. Saia do chão marcado antes da investida.' }, { nome: 'O uivo', objetivo: 'Os lobos vieram ajudar. Derrube-os ou siga no Alfa.' }, { nome: 'Fúria', objetivo: 'O Alfa bate mais forte. Termine a luta.' }],
    pontos: 20, premio: { xp: 2000, ouro: [100, 140], fragmentos: 1, itens: { couro: [12, 16], presa: [6, 10] }, raros: [{ item: 'pocao_vida', chance: 0.15 }, { item: 'machado_ferro', chance: 0.04 }] },
  },
  invasao_prado: {
    id: 'invasao_prado', nome: 'Invasão do Prado', categoria: 'evento', lugar: 'prado', resumo: 'Três ondas contra os mourões do Prado e, no fim, quem as mandou. Defender o ponto vale tanto quanto derrubar.',
    x: 101, y: 95, raio: 13, minimo: 3, recomendado: [3, 8], anuncio: 15 * MIN, limite: 10 * MIN,
    fases: [{ nome: 'Primeira onda', objetivo: 'Defenda os três mourões.' }, { nome: 'Segunda onda', objetivo: 'Defenda os mourões. Vêm gosmas e lobos.' }, { nome: 'Terceira onda', objetivo: 'Última onda: não deixe chegarem ao Seu Nico.' }, { nome: 'O Espantalho Oco', objetivo: 'Derrote o Espantalho Oco antes que ele alcance o Seu Nico.' }],
    pontos: 50, premio: { xp: 1800, ouro: [40, 60], fragmentos: 1, itens: { couro: [6, 10], gosma: [6, 10], lambari_assado: [3, 5] }, raros: [{ item: 'pocao_vida', chance: 0.1 }] },
  },
};
export const IDS_MODELOS = Object.keys(MODELOS) as ModeloId[];

// --- Lobo Alfa -------------------------------------------------------------
export const VIDA_POR_EXTRA = 2750;             // a cada participante além do primeiro
export const ESCALA_MAXIMA = 5;                 // acima disto a vida não cresce mais
export const LOBOS_DO_UIVO = [1, 2, 3, 4, 5];   // por tamanho da luta
export const FASE_DO_ALFA = [1, 0.6, 0.3];      // fração da vida em que cada fase começa
export const VOLTA_DO_ALFA: [number, number] = [45 * MIN, 75 * MIN];
export const FOLGA_DO_ALFA = 15 * MIN;          // não surge a menos disto da Invasão, para não dividir quem está no vale
// --- Invasão do Prado ------------------------------------------------------
export const HORAS_DA_INVASAO = [16, 22];       // UTC: o relógio do evento não muda com horário de verão; cada tela converte
export const VIDA_DO_MOURAO = 40, VIDA_DO_MORADOR = 30; // golpes que aguentam numa luta de uma pessoa
export const VIDA_POR_LIDER_EXTRA = 800;
/** Por onda: quantos vêm de base, quantos a mais por participante e o que são. */
export const ONDAS: { base: number; porPessoa: number; tipos: string[]; vida: number }[] = [
  { base: 2, porPessoa: 5, tipos: ['rato', 'rato', 'gosma'], vida: 80 },
  { base: 3, porPessoa: 6, tipos: ['gosma', 'lobo'], vida: 100 },
  { base: 3, porPessoa: 8, tipos: ['gosma', 'lobo', 'lobo'], vida: 110 },
];
export const NIVEL_INVASOR = 0.75;              // os invasores batem um pouco menos que os do mapa: o perigo é a quantidade
export const TETO_DO_GOLPE = 0.25;              // nenhum golpe tira mais que isto da vida de um invasor: sobra luta para quem é novo
export const CREDITO_MINIMO = 0.1;              // fração da vida de um invasor que já dá o crédito inteiro dele
export const PESO_DO_LIDER = 6;                 // o líder vale isto em invasores

// --- regras de todos -------------------------------------------------------
export const SEM_NINGUEM = 5 * MIN;             // aberta e vazia por este tempo: cancela
export const ABANDONO = 30_000;                 // luta sem nenhum inscrito na área: recomeça do zero
export const FORA_DO_AR = 10 * MIN;             // servidor parado por mais que isto: a ocorrência é cancelada
export const GRACA = 60_000;                    // para voltar à área depois de um reinício
export const REUNIR = 10_000;                   // da chegada do primeiro até a luta começar sozinha
export const JANELA = 20_000;
export const MINIMO_DA_PARTE = 0.25, MINIMO_DE_JANELAS = 0.4, TETO_DA_PARTE = 1.5;

/** Trocas por fragmentos, com a mercadora. Título não é item: fica no personagem e aparece no perfil. */
export const TROCAS: Record<string, { nome: string; fragmentos: number; ouro: number; itens: Record<string, number>; item?: string; titulo?: string }> = {
  machado_ferro: { nome: 'Machado de ferro', fragmentos: 5, ouro: 60, itens: { barra_ferro: 1, madeira_carvalho: 2 }, item: 'machado_ferro' },
  titulo_voz: { nome: 'Título “Voz do Vale”', fragmentos: 8, ouro: 0, itens: {}, titulo: 'Voz do Vale' },
};
