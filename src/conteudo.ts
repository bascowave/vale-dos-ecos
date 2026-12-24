// Todo o conteúdo do jogo (itens, recursos, criaturas, receitas) fica aqui.
// Para expandir o mundo, comece por este arquivo.

export type Pericia = 'combate' | 'corte' | 'mineracao' | 'pesca' | 'coleta' | 'oficio';
export type Slot = 'arma' | 'armadura' | 'machado' | 'picareta';
export type Estacao = 'forja' | 'bancada' | 'fogueira';

export const PERICIAS: Record<Pericia, string> = {
  combate: 'Combate', corte: 'Corte', mineracao: 'Mineração',
  pesca: 'Pesca', coleta: 'Coleta', oficio: 'Ofício',
};

export interface Item {
  nome: string;
  tipo: 'recurso' | 'material' | 'comida' | 'equipamento' | 'trofeu';
  preco: number;            // quanto a mercadora paga com a demanda cheia
  cura?: number;
  slot?: Slot;
  ataque?: number;
  defesa?: number;
  rapidez?: number;         // 0.2 = 20% mais rápido ao coletar
  nivel?: number;           // nível exigido na perícia do slot
  loja?: number;            // preço de compra na mercadora (se ela vender)
}

export const ITENS: Record<string, Item> = {
  madeira_pinho: { nome: 'Madeira de pinho', tipo: 'recurso', preco: 3 },
  madeira_carvalho: { nome: 'Madeira de carvalho', tipo: 'recurso', preco: 8 },
  madeira_brasa: { nome: 'Pau-brasa', tipo: 'recurso', preco: 18 },
  minerio_cobre: { nome: 'Minério de cobre', tipo: 'recurso', preco: 4 },
  minerio_ferro: { nome: 'Minério de ferro', tipo: 'recurso', preco: 10 },
  minerio_lua: { nome: 'Prata-lua bruta', tipo: 'recurso', preco: 24 },
  lambari: { nome: 'Lambari', tipo: 'recurso', preco: 3 },
  dourado: { nome: 'Dourado', tipo: 'recurso', preco: 11 },
  erva_sol: { nome: 'Erva-do-sol', tipo: 'recurso', preco: 4 },
  flor_noturna: { nome: 'Flor-noturna', tipo: 'recurso', preco: 14 },

  couro: { nome: 'Couro', tipo: 'material', preco: 6 },
  gosma: { nome: 'Gosma', tipo: 'material', preco: 4 },
  presa: { nome: 'Presa de lobo', tipo: 'material', preco: 9 },
  osso: { nome: 'Osso antigo', tipo: 'material', preco: 13 },
  nucleo: { nome: 'Núcleo de golem', tipo: 'material', preco: 45 },
  barra_cobre: { nome: 'Barra de cobre', tipo: 'material', preco: 11 },
  barra_ferro: { nome: 'Barra de ferro', tipo: 'material', preco: 27 },
  barra_lua: { nome: 'Barra de prata-lua', tipo: 'material', preco: 66 },

  pao: { nome: 'Pão da vila', tipo: 'comida', preco: 2, cura: 18, loja: 7 },
  lambari_assado: { nome: 'Lambari assado', tipo: 'comida', preco: 6, cura: 28 },
  dourado_assado: { nome: 'Dourado assado', tipo: 'comida', preco: 18, cura: 75 },
  pocao_vida: { nome: 'Poção de vida', tipo: 'comida', preco: 24, cura: 130 },

  espada_treino: { nome: 'Espada de treino', tipo: 'equipamento', preco: 3, slot: 'arma', ataque: 3, loja: 20 },
  espada_cobre: { nome: 'Espada de cobre', tipo: 'equipamento', preco: 48, slot: 'arma', ataque: 8, nivel: 4 },
  espada_ferro: { nome: 'Espada de ferro', tipo: 'equipamento', preco: 130, slot: 'arma', ataque: 16, nivel: 11 },
  espada_lua: { nome: 'Lâmina de prata-lua', tipo: 'equipamento', preco: 340, slot: 'arma', ataque: 28, nivel: 21 },
  gibao_couro: { nome: 'Gibão de couro', tipo: 'equipamento', preco: 40, slot: 'armadura', defesa: 4, nivel: 3 },
  cota_ferro: { nome: 'Cota de ferro', tipo: 'equipamento', preco: 160, slot: 'armadura', defesa: 11, nivel: 12 },
  cota_lua: { nome: 'Cota de prata-lua', tipo: 'equipamento', preco: 420, slot: 'armadura', defesa: 20, nivel: 22 },
  machado_tosco: { nome: 'Machado tosco', tipo: 'equipamento', preco: 3, slot: 'machado', rapidez: 0.1, loja: 25 },
  machado_ferro: { nome: 'Machado de ferro', tipo: 'equipamento', preco: 90, slot: 'machado', rapidez: 0.3, nivel: 9 },
  machado_lua: { nome: 'Machado de prata-lua', tipo: 'equipamento', preco: 240, slot: 'machado', rapidez: 0.45, nivel: 19 },
  picareta_tosca: { nome: 'Picareta tosca', tipo: 'equipamento', preco: 3, slot: 'picareta', rapidez: 0.1, loja: 25 },
  picareta_ferro: { nome: 'Picareta de ferro', tipo: 'equipamento', preco: 90, slot: 'picareta', rapidez: 0.3, nivel: 9 },
  picareta_lua: { nome: 'Picareta de prata-lua', tipo: 'equipamento', preco: 240, slot: 'picareta', rapidez: 0.45, nivel: 19 },

  coroa: { nome: 'Coroa de cinzas', tipo: 'trofeu', preco: 600 },
};

export const PERICIA_DO_SLOT: Record<Slot, Pericia> = {
  arma: 'combate', armadura: 'combate', machado: 'corte', picareta: 'mineracao',
};

export interface Recurso {
  nome: string; pericia: Pericia; nivel: number; item: string;
  xp: number; tempo: number; cargas: number; renasce: number;
}

export const RECURSOS: Record<string, Recurso> = {
  pinheiro: { nome: 'Pinheiro', pericia: 'corte', nivel: 1, item: 'madeira_pinho', xp: 10, tempo: 2400, cargas: 6, renasce: 35_000 },
  carvalho: { nome: 'Carvalho', pericia: 'corte', nivel: 9, item: 'madeira_carvalho', xp: 26, tempo: 3200, cargas: 6, renasce: 50_000 },
  arvore_brasa: { nome: 'Árvore de pau-brasa', pericia: 'corte', nivel: 19, item: 'madeira_brasa', xp: 58, tempo: 4200, cargas: 5, renasce: 80_000 },
  cobre: { nome: 'Veio de cobre', pericia: 'mineracao', nivel: 1, item: 'minerio_cobre', xp: 11, tempo: 2600, cargas: 5, renasce: 35_000 },
  ferro: { nome: 'Veio de ferro', pericia: 'mineracao', nivel: 10, item: 'minerio_ferro', xp: 30, tempo: 3500, cargas: 5, renasce: 55_000 },
  prata_lua: { nome: 'Veio de prata-lua', pericia: 'mineracao', nivel: 20, item: 'minerio_lua', xp: 66, tempo: 4600, cargas: 4, renasce: 90_000 },
  cardume_lambari: { nome: 'Cardume de lambari', pericia: 'pesca', nivel: 1, item: 'lambari', xp: 10, tempo: 2500, cargas: 8, renasce: 30_000 },
  cardume_dourado: { nome: 'Cardume de dourado', pericia: 'pesca', nivel: 12, item: 'dourado', xp: 36, tempo: 3800, cargas: 6, renasce: 50_000 },
  erva_sol: { nome: 'Erva-do-sol', pericia: 'coleta', nivel: 1, item: 'erva_sol', xp: 9, tempo: 1700, cargas: 2, renasce: 28_000 },
  flor_noturna: { nome: 'Flor-noturna', pericia: 'coleta', nivel: 12, item: 'flor_noturna', xp: 34, tempo: 2600, cargas: 2, renasce: 50_000 },
};

export interface Criatura {
  nome: string; nivel: number; vida: number; ataque: number; defesa: number; xp: number;
  passo: number; agressivo: boolean; ouro: [number, number]; renasce: number;
  chefe?: boolean; saque: { item: string; chance: number; min: number; max: number }[];
}

export const CRIATURAS: Record<string, Criatura> = {
  rato: { nome: 'Rato-do-campo', nivel: 1, vida: 14, ataque: 3, defesa: 0, xp: 12, passo: 420, agressivo: false, ouro: [0, 2], renasce: 14_000, saque: [{ item: 'couro', chance: 0.35, min: 1, max: 1 }] },
  gosma: { nome: 'Gosma', nivel: 3, vida: 28, ataque: 5, defesa: 0, xp: 25, passo: 520, agressivo: false, ouro: [1, 3], renasce: 16_000, saque: [{ item: 'gosma', chance: 0.7, min: 1, max: 2 }] },
  lobo: { nome: 'Lobo', nivel: 7, vida: 58, ataque: 9, defesa: 2, xp: 58, passo: 300, agressivo: true, ouro: [0, 3], renasce: 22_000, saque: [{ item: 'couro', chance: 0.8, min: 1, max: 2 }, { item: 'presa', chance: 0.4, min: 1, max: 1 }] },
  goblin: { nome: 'Goblin', nivel: 11, vida: 90, ataque: 13, defesa: 4, xp: 100, passo: 320, agressivo: true, ouro: [5, 14], renasce: 26_000, saque: [{ item: 'minerio_ferro', chance: 0.3, min: 1, max: 2 }, { item: 'pao', chance: 0.25, min: 1, max: 1 }] },
  esqueleto: { nome: 'Esqueleto', nivel: 16, vida: 140, ataque: 18, defesa: 7, xp: 170, passo: 360, agressivo: true, ouro: [8, 20], renasce: 30_000, saque: [{ item: 'osso', chance: 0.75, min: 1, max: 2 }] },
  golem: { nome: 'Golem de pedra', nivel: 22, vida: 240, ataque: 25, defesa: 13, xp: 310, passo: 560, agressivo: false, ouro: [10, 26], renasce: 40_000, saque: [{ item: 'nucleo', chance: 0.4, min: 1, max: 1 }, { item: 'minerio_lua', chance: 0.5, min: 1, max: 3 }] },
  guardiao: { nome: 'Guardião de Cinzas', nivel: 28, vida: 1500, ataque: 40, defesa: 16, xp: 2400, passo: 380, agressivo: true, ouro: [180, 320], renasce: 300_000, chefe: true, saque: [{ item: 'nucleo', chance: 1, min: 1, max: 3 }, { item: 'coroa', chance: 0.25, min: 1, max: 1 }] },
};

export interface Receita {
  estacao: Estacao; nivel: number; xp: number; tempo: number;
  ingredientes: Record<string, number>;
}

export const RECEITAS: Record<string, Receita> = {
  lambari_assado: { estacao: 'fogueira', nivel: 1, xp: 8, tempo: 1500, ingredientes: { lambari: 1 } },
  dourado_assado: { estacao: 'fogueira', nivel: 12, xp: 30, tempo: 2200, ingredientes: { dourado: 1 } },
  pocao_vida: { estacao: 'fogueira', nivel: 10, xp: 40, tempo: 3000, ingredientes: { flor_noturna: 1, erva_sol: 2, gosma: 1 } },
  barra_cobre: { estacao: 'forja', nivel: 1, xp: 14, tempo: 2200, ingredientes: { minerio_cobre: 2 } },
  barra_ferro: { estacao: 'forja', nivel: 9, xp: 34, tempo: 3000, ingredientes: { minerio_ferro: 2, madeira_pinho: 1 } },
  barra_lua: { estacao: 'forja', nivel: 19, xp: 76, tempo: 4200, ingredientes: { minerio_lua: 2, madeira_carvalho: 1 } },
  espada_cobre: { estacao: 'forja', nivel: 3, xp: 50, tempo: 4000, ingredientes: { barra_cobre: 3, madeira_pinho: 2 } },
  espada_ferro: { estacao: 'forja', nivel: 11, xp: 120, tempo: 5000, ingredientes: { barra_ferro: 3, madeira_carvalho: 2, presa: 1 } },
  espada_lua: { estacao: 'forja', nivel: 21, xp: 300, tempo: 7000, ingredientes: { barra_lua: 3, madeira_brasa: 2, nucleo: 1 } },
  gibao_couro: { estacao: 'bancada', nivel: 2, xp: 40, tempo: 4000, ingredientes: { couro: 5 } },
  cota_ferro: { estacao: 'forja', nivel: 13, xp: 150, tempo: 6000, ingredientes: { barra_ferro: 4, couro: 4 } },
  cota_lua: { estacao: 'forja', nivel: 23, xp: 380, tempo: 8000, ingredientes: { barra_lua: 4, osso: 6, nucleo: 1 } },
  machado_ferro: { estacao: 'bancada', nivel: 10, xp: 90, tempo: 5000, ingredientes: { barra_ferro: 2, madeira_carvalho: 2 } },
  machado_lua: { estacao: 'bancada', nivel: 20, xp: 220, tempo: 7000, ingredientes: { barra_lua: 2, madeira_brasa: 2 } },
  picareta_ferro: { estacao: 'bancada', nivel: 10, xp: 90, tempo: 5000, ingredientes: { barra_ferro: 2, madeira_carvalho: 2 } },
  picareta_lua: { estacao: 'bancada', nivel: 20, xp: 220, tempo: 7000, ingredientes: { barra_lua: 2, madeira_brasa: 2 } },
};

export const NIVEL_MAXIMO = 40;
export const xpDoNivel = (n: number) => (n <= 1 ? 0 : Math.round(40 * (n - 1) ** 2.1));
export function nivelDoXp(xp: number) {
  let n = 1;
  while (n < NIVEL_MAXIMO && xp >= xpDoNivel(n + 1)) n++;
  return n;
}

export const ESPACOS_MOCHILA = 60;      // unidades carregadas, antes das ampliações
export const ESPACOS_POR_ALFORJE = 20;
export const PRECO_ALFORJES = [150, 500, 1500, 4000]; // cada ampliação custa mais: é o principal ralo de ouro
export const RENOVA_CONTRATO = 240_000; // espera por um contrato novo; limita o ouro criado por quem joga sem parar
export const ESPACOS_COFRE = 2000;
export const TAXA_MERCADO = 0.05;       // destruída a cada venda entre jogadores
export const PERDA_MORTE = 0.08;        // fração do ouro perdida ao cair
