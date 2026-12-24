// Todo o conteúdo do jogo (itens, recursos, criaturas, receitas) fica aqui.
// Para expandir o mundo, comece por este arquivo.

export type Pericia = 'combate' | 'corte' | 'mineracao' | 'pesca' | 'coleta' | 'oficio';
export type Slot = 'arma' | 'armadura' | 'machado' | 'picareta' | 'vara' | 'foice';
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
  antidoto?: boolean;       // também corta o veneno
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
  madeira_brasa: { nome: 'Pau-brasa', tipo: 'recurso', preco: 14 },
  minerio_cobre: { nome: 'Minério de cobre', tipo: 'recurso', preco: 4 },
  minerio_ferro: { nome: 'Minério de ferro', tipo: 'recurso', preco: 8 },
  minerio_lua: { nome: 'Prata-lua bruta', tipo: 'recurso', preco: 15 },
  lambari: { nome: 'Lambari', tipo: 'recurso', preco: 3 },
  dourado: { nome: 'Dourado', tipo: 'recurso', preco: 8 },
  erva_sol: { nome: 'Erva-do-sol', tipo: 'recurso', preco: 4 },
  flor_noturna: { nome: 'Flor-noturna', tipo: 'recurso', preco: 9 },
  madeira_cedro: { nome: 'Cedro-branco', tipo: 'recurso', preco: 26 },
  minerio_estelar: { nome: 'Estelita bruta', tipo: 'recurso', preco: 32 },
  peixe_lua: { nome: 'Peixe-lua', tipo: 'recurso', preco: 20 },
  lirio_sal: { nome: 'Lírio-de-sal', tipo: 'recurso', preco: 20 },

  couro: { nome: 'Couro', tipo: 'material', preco: 6 },
  gosma: { nome: 'Gosma', tipo: 'material', preco: 4 },
  presa: { nome: 'Presa de lobo', tipo: 'material', preco: 9 },
  osso: { nome: 'Osso antigo', tipo: 'material', preco: 13 },
  nucleo: { nome: 'Núcleo de golem', tipo: 'material', preco: 45 },
  seda: { nome: 'Seda de aranha', tipo: 'material', preco: 11 },
  carapaca: { nome: 'Carapaça', tipo: 'material', preco: 40 },
  pele_branca: { nome: 'Pele branca', tipo: 'material', preco: 46 },
  nucleo_gelo: { nome: 'Núcleo de gelo', tipo: 'material', preco: 95 },
  barra_cobre: { nome: 'Barra de cobre', tipo: 'material', preco: 11 },
  barra_ferro: { nome: 'Barra de ferro', tipo: 'material', preco: 22 },
  barra_lua: { nome: 'Barra de prata-lua', tipo: 'material', preco: 44 },
  barra_estelar: { nome: 'Barra de estelita', tipo: 'material', preco: 95 },

  pao: { nome: 'Pão da vila', tipo: 'comida', preco: 2, cura: 18, loja: 7 },
  lambari_assado: { nome: 'Lambari assado', tipo: 'comida', preco: 6, cura: 28 },
  dourado_assado: { nome: 'Dourado assado', tipo: 'comida', preco: 14, cura: 75 },
  pocao_vida: { nome: 'Poção de vida', tipo: 'comida', preco: 24, cura: 130, antidoto: true },
  peixe_lua_assado: { nome: 'Peixe-lua assado', tipo: 'comida', preco: 30, cura: 170 },
  elixir: { nome: 'Elixir do sal', tipo: 'comida', preco: 62, cura: 280, antidoto: true },

  espada_treino: { nome: 'Espada de treino', tipo: 'equipamento', preco: 3, slot: 'arma', ataque: 3, loja: 20 },
  espada_cobre: { nome: 'Espada de cobre', tipo: 'equipamento', preco: 48, slot: 'arma', ataque: 8, nivel: 4 },
  espada_ferro: { nome: 'Espada de ferro', tipo: 'equipamento', preco: 130, slot: 'arma', ataque: 16, nivel: 11 },
  espada_lua: { nome: 'Lâmina de prata-lua', tipo: 'equipamento', preco: 340, slot: 'arma', ataque: 28, nivel: 21 },
  espada_estelar: { nome: 'Lâmina de estelita', tipo: 'equipamento', preco: 900, slot: 'arma', ataque: 42, nivel: 31 },
  gibao_couro: { nome: 'Gibão de couro', tipo: 'equipamento', preco: 40, slot: 'armadura', defesa: 4, nivel: 3 },
  manto_seda: { nome: 'Manto de seda', tipo: 'equipamento', preco: 85, slot: 'armadura', defesa: 7, nivel: 8 },
  cota_ferro: { nome: 'Cota de ferro', tipo: 'equipamento', preco: 160, slot: 'armadura', defesa: 11, nivel: 12 },
  cota_lua: { nome: 'Cota de prata-lua', tipo: 'equipamento', preco: 420, slot: 'armadura', defesa: 20, nivel: 22 },
  cota_estelar: { nome: 'Cota de estelita', tipo: 'equipamento', preco: 1100, slot: 'armadura', defesa: 31, nivel: 32 },
  machado_tosco: { nome: 'Machado tosco', tipo: 'equipamento', preco: 3, slot: 'machado', rapidez: 0.1, loja: 25 },
  machado_ferro: { nome: 'Machado de ferro', tipo: 'equipamento', preco: 90, slot: 'machado', rapidez: 0.3, nivel: 9 },
  machado_lua: { nome: 'Machado de prata-lua', tipo: 'equipamento', preco: 240, slot: 'machado', rapidez: 0.45, nivel: 19 },
  machado_estelar: { nome: 'Machado de estelita', tipo: 'equipamento', preco: 650, slot: 'machado', rapidez: 0.55, nivel: 29 },
  picareta_tosca: { nome: 'Picareta tosca', tipo: 'equipamento', preco: 3, slot: 'picareta', rapidez: 0.1, loja: 25 },
  picareta_ferro: { nome: 'Picareta de ferro', tipo: 'equipamento', preco: 90, slot: 'picareta', rapidez: 0.3, nivel: 9 },
  picareta_lua: { nome: 'Picareta de prata-lua', tipo: 'equipamento', preco: 240, slot: 'picareta', rapidez: 0.45, nivel: 19 },
  picareta_estelar: { nome: 'Picareta de estelita', tipo: 'equipamento', preco: 650, slot: 'picareta', rapidez: 0.55, nivel: 29 },
  vara_tosca: { nome: 'Vara tosca', tipo: 'equipamento', preco: 3, slot: 'vara', rapidez: 0.1, loja: 25 },
  vara_ferro: { nome: 'Vara de ferro', tipo: 'equipamento', preco: 85, slot: 'vara', rapidez: 0.3, nivel: 9 },
  vara_lua: { nome: 'Vara de prata-lua', tipo: 'equipamento', preco: 230, slot: 'vara', rapidez: 0.45, nivel: 19 },
  vara_estelar: { nome: 'Vara de estelita', tipo: 'equipamento', preco: 620, slot: 'vara', rapidez: 0.55, nivel: 29 },
  foice_tosca: { nome: 'Foice tosca', tipo: 'equipamento', preco: 3, slot: 'foice', rapidez: 0.1, loja: 25 },
  foice_ferro: { nome: 'Foice de ferro', tipo: 'equipamento', preco: 85, slot: 'foice', rapidez: 0.3, nivel: 9 },
  foice_lua: { nome: 'Foice de prata-lua', tipo: 'equipamento', preco: 230, slot: 'foice', rapidez: 0.45, nivel: 19 },
  foice_estelar: { nome: 'Foice de estelita', tipo: 'equipamento', preco: 620, slot: 'foice', rapidez: 0.55, nivel: 29 },

  coroa: { nome: 'Coroa de cinzas', tipo: 'trofeu', preco: 600 },
  coroa_gelo: { nome: 'Coroa do inverno', tipo: 'trofeu', preco: 2500 },
};

export const PERICIA_DO_SLOT: Record<Slot, Pericia> = {
  arma: 'combate', armadura: 'combate', machado: 'corte', picareta: 'mineracao', vara: 'pesca', foice: 'coleta',
};

export interface Recurso {
  nome: string; pericia: Pericia; nivel: number; item: string;
  xp: number; tempo: number; cargas: number; renasce: number;
}

export const RECURSOS: Record<string, Recurso> = {
  pinheiro: { nome: 'Pinheiro', pericia: 'corte', nivel: 1, item: 'madeira_pinho', xp: 10, tempo: 2400, cargas: 6, renasce: 35_000 },
  carvalho: { nome: 'Carvalho', pericia: 'corte', nivel: 9, item: 'madeira_carvalho', xp: 22, tempo: 3200, cargas: 6, renasce: 50_000 },
  arvore_brasa: { nome: 'Árvore de pau-brasa', pericia: 'corte', nivel: 19, item: 'madeira_brasa', xp: 42, tempo: 4200, cargas: 5, renasce: 80_000 },
  arvore_cedro: { nome: 'Cedro-branco', pericia: 'corte', nivel: 28, item: 'madeira_cedro', xp: 72, tempo: 5000, cargas: 5, renasce: 100_000 },
  cobre: { nome: 'Veio de cobre', pericia: 'mineracao', nivel: 1, item: 'minerio_cobre', xp: 11, tempo: 2600, cargas: 5, renasce: 35_000 },
  ferro: { nome: 'Veio de ferro', pericia: 'mineracao', nivel: 10, item: 'minerio_ferro', xp: 23, tempo: 3500, cargas: 5, renasce: 55_000 },
  prata_lua: { nome: 'Veio de prata-lua', pericia: 'mineracao', nivel: 20, item: 'minerio_lua', xp: 47, tempo: 4600, cargas: 4, renasce: 90_000 },
  estelita: { nome: 'Veio de estelita', pericia: 'mineracao', nivel: 29, item: 'minerio_estelar', xp: 82, tempo: 5600, cargas: 4, renasce: 110_000 },
  cardume_lambari: { nome: 'Cardume de lambari', pericia: 'pesca', nivel: 1, item: 'lambari', xp: 10, tempo: 2500, cargas: 8, renasce: 30_000 },
  cardume_dourado: { nome: 'Cardume de dourado', pericia: 'pesca', nivel: 12, item: 'dourado', xp: 30, tempo: 3800, cargas: 6, renasce: 50_000 },
  cardume_lua: { nome: 'Cardume de peixe-lua', pericia: 'pesca', nivel: 26, item: 'peixe_lua', xp: 58, tempo: 4600, cargas: 6, renasce: 70_000 },
  erva_sol: { nome: 'Erva-do-sol', pericia: 'coleta', nivel: 1, item: 'erva_sol', xp: 9, tempo: 1700, cargas: 2, renasce: 28_000 },
  flor_noturna: { nome: 'Flor-noturna', pericia: 'coleta', nivel: 12, item: 'flor_noturna', xp: 29, tempo: 2600, cargas: 2, renasce: 50_000 },
  lirio: { nome: 'Lírio-de-sal', pericia: 'coleta', nivel: 26, item: 'lirio_sal', xp: 56, tempo: 3400, cargas: 2, renasce: 65_000 },
};

export interface Criatura {
  nome: string; nivel: number; vida: number; ataque: number; defesa: number; xp: number;
  passo: number; agressivo: boolean; ouro: [number, number]; renasce: number;
  chefe?: boolean;
  veneno?: { chance: number; dano: number; vezes: number };       // dano por segundo, depois do golpe
  alcance?: number;                                               // ataca de longe, se houver linha livre
  bando?: number;                                                 // ao apanhar, chama iguais a até N casas
  pancada?: { cada: number; aviso: number; raio: number; forca: number; onde: 'si' | 'alvo' }; // golpe em área, anunciado no chão
  invoca?: { tipo: string; quantos: number; em: number[] };       // chama ajuda ao cair a estas frações da vida
  furia?: { apos: number; forca: number };                        // luta longa demais: passa a bater muito mais forte
  troca?: number;                                                 // muda de alvo a cada N ms, se houver mais de um
  falas?: { inicio: string; ajuda: string[]; furia: string; queda: string }; // o que um chefe diz durante a luta
  saque: { item: string; chance: number; min: number; max: number }[];
}

// Em ordem de nível.
export const CRIATURAS: Record<string, Criatura> = {
  rato: { nome: 'Rato-do-campo', nivel: 1, vida: 18, ataque: 3, defesa: 0, xp: 12, passo: 420, agressivo: false, ouro: [0, 1], renasce: 14_000, saque: [{ item: 'couro', chance: 0.3, min: 1, max: 1 }] },
  gosma: { nome: 'Gosma', nivel: 3, vida: 42, ataque: 5, defesa: 0, xp: 38, passo: 520, agressivo: false, ouro: [0, 3], renasce: 16_000, veneno: { chance: 0.25, dano: 1, vezes: 4 }, saque: [{ item: 'gosma', chance: 0.6, min: 1, max: 2 }] },
  lobo: { nome: 'Lobo', nivel: 7, vida: 80, ataque: 7, defesa: 2, xp: 66, passo: 300, agressivo: true, ouro: [2, 6], renasce: 24_000, bando: 5, saque: [{ item: 'couro', chance: 0.7, min: 1, max: 2 }, { item: 'presa', chance: 0.35, min: 1, max: 1 }] },
  aranha: { nome: 'Aranha-tecelã', nivel: 9, vida: 120, ataque: 8, defesa: 3, xp: 92, passo: 280, agressivo: true, ouro: [1, 5], renasce: 26_000, veneno: { chance: 0.35, dano: 2, vezes: 5 }, saque: [{ item: 'seda', chance: 0.8, min: 1, max: 2 }] },
  goblin: { nome: 'Goblin', nivel: 11, vida: 120, ataque: 8, defesa: 5, xp: 130, passo: 320, agressivo: true, ouro: [8, 18], renasce: 28_000, bando: 2, saque: [{ item: 'minerio_ferro', chance: 0.3, min: 1, max: 2 }, { item: 'pao', chance: 0.25, min: 1, max: 1 }] },
  arqueiro: { nome: 'Goblin arqueiro', nivel: 13, vida: 105, ataque: 8, defesa: 3, xp: 135, passo: 340, agressivo: true, ouro: [8, 18], renasce: 30_000, alcance: 5, saque: [{ item: 'madeira_carvalho', chance: 0.4, min: 1, max: 2 }] },
  esqueleto: { nome: 'Esqueleto', nivel: 16, vida: 270, ataque: 15, defesa: 8, xp: 270, passo: 360, agressivo: true, ouro: [14, 28], renasce: 32_000, pancada: { cada: 9000, aviso: 1100, raio: 1, forca: 2.2, onde: 'alvo' }, saque: [{ item: 'osso', chance: 0.7, min: 1, max: 2 }] },
  urso: { nome: 'Urso-da-grota', nivel: 18, vida: 340, ataque: 19, defesa: 11, xp: 390, passo: 440, agressivo: false, ouro: [18, 35], renasce: 34_000, pancada: { cada: 8500, aviso: 1100, raio: 1, forca: 2.1, onde: 'si' }, saque: [{ item: 'couro', chance: 0.9, min: 2, max: 3 }, { item: 'presa', chance: 0.45, min: 1, max: 2 }] },
  rondante: { nome: 'Rondante da Bruma', nivel: 20, vida: 410, ataque: 22, defesa: 13, xp: 510, passo: 340, agressivo: true, ouro: [22, 44], renasce: 36_000, veneno: { chance: 0.3, dano: 3, vezes: 5 }, saque: [{ item: 'seda', chance: 0.6, min: 1, max: 2 }, { item: 'osso', chance: 0.5, min: 1, max: 2 }, { item: 'minerio_lua', chance: 0.25, min: 1, max: 1 }] },
  golem: { nome: 'Golem de pedra', nivel: 22, vida: 480, ataque: 27, defesa: 15, xp: 620, passo: 560, agressivo: false, ouro: [28, 55], renasce: 42_000, pancada: { cada: 8000, aviso: 1200, raio: 1, forca: 2.4, onde: 'si' }, saque: [{ item: 'nucleo', chance: 0.3, min: 1, max: 1 }, { item: 'minerio_lua', chance: 0.4, min: 1, max: 2 }] },
  guardiao: { nome: 'Guardião de Cinzas', nivel: 26, vida: 8000, ataque: 55, defesa: 16, xp: 9000, passo: 380, agressivo: true, ouro: [350, 600], renasce: 600_000, chefe: true, pancada: { cada: 7000, aviso: 1300, raio: 2, forca: 2.2, onde: 'alvo' }, invoca: { tipo: 'esqueleto', quantos: 2, em: [0.66, 0.33] }, furia: { apos: 150_000, forca: 2.5 }, troca: 8000,
    falas: { inicio: 'Alto. A cidade está fechada até o rei voltar.', ajuda: ['Aos postos! O fogo não passa daqui!', 'Quem ainda estiver de pé, comigo!'], furia: 'Outra vez, não. OUTRA VEZ, NÃO.', queda: 'Rendido... quem assume o turno?' },
    saque: [{ item: 'nucleo', chance: 1, min: 2, max: 4 }, { item: 'coroa', chance: 0.25, min: 1, max: 1 }] },
  caranguejo: { nome: 'Caranguejo-couraça', nivel: 28, vida: 600, ataque: 30, defesa: 26, xp: 1000, passo: 460, agressivo: false, ouro: [50, 95], renasce: 44_000, pancada: { cada: 7500, aviso: 1000, raio: 1, forca: 2.2, onde: 'alvo' }, saque: [{ item: 'carapaca', chance: 0.6, min: 1, max: 1 }] },
  lobo_branco: { nome: 'Lobo-branco', nivel: 32, vida: 640, ataque: 32, defesa: 18, xp: 880, passo: 270, agressivo: true, ouro: [30, 60], renasce: 44_000, bando: 4, saque: [{ item: 'pele_branca', chance: 0.65, min: 1, max: 1 }] },
  golem_gelo: { nome: 'Golem de gelo', nivel: 36, vida: 820, ataque: 36, defesa: 24, xp: 1700, passo: 540, agressivo: false, ouro: [50, 95], renasce: 55_000, pancada: { cada: 7000, aviso: 1300, raio: 2, forca: 2.2, onde: 'si' }, saque: [{ item: 'nucleo_gelo', chance: 0.4, min: 1, max: 1 }, { item: 'minerio_estelar', chance: 0.4, min: 1, max: 2 }] },
  soberano: { nome: 'Soberano do Inverno', nivel: 38, vida: 21000, ataque: 80, defesa: 26, xp: 32000, passo: 360, agressivo: true, ouro: [1200, 2000], renasce: 900_000, chefe: true, pancada: { cada: 6000, aviso: 1300, raio: 2, forca: 2.2, onde: 'alvo' }, invoca: { tipo: 'lobo_branco', quantos: 3, em: [0.75, 0.5, 0.25] }, furia: { apos: 200_000, forca: 2.5 }, troca: 7000,
    falas: { inicio: 'Fale baixo.', ajuda: ['Guia.', 'Neblina.', 'Fiel... ainda está aí?'], furia: 'Vocês não sabem o que estão acordando.', queda: 'Escutem. Começou de novo.' },
    saque: [{ item: 'nucleo_gelo', chance: 1, min: 2, max: 4 }, { item: 'coroa_gelo', chance: 0.25, min: 1, max: 1 }] },
};

export interface Receita {
  estacao: Estacao; nivel: number; xp: number; tempo: number;
  ouro?: number;            // taxa da oficina por peça: um ralo de ouro que cresce com o nível
  ingredientes: Record<string, number>;
}

export const RECEITAS: Record<string, Receita> = {
  lambari_assado: { estacao: 'fogueira', nivel: 1, xp: 24, tempo: 1500, ingredientes: { lambari: 1 } },
  dourado_assado: { estacao: 'fogueira', nivel: 12, xp: 90, tempo: 2200, ingredientes: { dourado: 1 } },
  pocao_vida: { estacao: 'fogueira', nivel: 10, xp: 120, tempo: 3000, ingredientes: { flor_noturna: 1, erva_sol: 2, gosma: 1 } },
  barra_cobre: { estacao: 'forja', nivel: 1, xp: 42, tempo: 2200, ingredientes: { minerio_cobre: 2 } },
  barra_ferro: { estacao: 'forja', nivel: 9, xp: 102, tempo: 3000, ingredientes: { minerio_ferro: 2, madeira_pinho: 1 } },
  barra_lua: { estacao: 'forja', nivel: 19, xp: 228, tempo: 4200, ingredientes: { minerio_lua: 2, madeira_carvalho: 1 } },
  espada_cobre: { estacao: 'forja', nivel: 3, xp: 150, tempo: 4000, ingredientes: { barra_cobre: 3, madeira_pinho: 2 } },
  espada_ferro: { estacao: 'forja', nivel: 11, xp: 360, tempo: 5000, ouro: 80, ingredientes: { barra_ferro: 3, madeira_carvalho: 2, presa: 1 } },
  espada_lua: { estacao: 'forja', nivel: 21, xp: 900, tempo: 7000, ouro: 900, ingredientes: { barra_lua: 3, madeira_brasa: 2, nucleo: 1 } },
  gibao_couro: { estacao: 'bancada', nivel: 2, xp: 120, tempo: 4000, ingredientes: { couro: 5 } },
  cota_ferro: { estacao: 'forja', nivel: 13, xp: 450, tempo: 6000, ouro: 100, ingredientes: { barra_ferro: 4, couro: 4 } },
  cota_lua: { estacao: 'forja', nivel: 23, xp: 1140, tempo: 8000, ouro: 1100, ingredientes: { barra_lua: 4, osso: 6, nucleo: 1 } },
  machado_ferro: { estacao: 'bancada', nivel: 10, xp: 270, tempo: 5000, ouro: 60, ingredientes: { barra_ferro: 2, madeira_carvalho: 2 } },
  machado_lua: { estacao: 'bancada', nivel: 20, xp: 660, tempo: 7000, ouro: 600, ingredientes: { barra_lua: 2, madeira_brasa: 2 } },
  picareta_ferro: { estacao: 'bancada', nivel: 10, xp: 270, tempo: 5000, ouro: 60, ingredientes: { barra_ferro: 2, madeira_carvalho: 2 } },
  picareta_lua: { estacao: 'bancada', nivel: 20, xp: 660, tempo: 7000, ouro: 600, ingredientes: { barra_lua: 2, madeira_brasa: 2 } },
  manto_seda: { estacao: 'bancada', nivel: 7, xp: 240, tempo: 4500, ouro: 30, ingredientes: { seda: 6, couro: 3 } },
  peixe_lua_assado: { estacao: 'fogueira', nivel: 26, xp: 170, tempo: 2600, ingredientes: { peixe_lua: 1 } },
  elixir: { estacao: 'fogueira', nivel: 27, xp: 260, tempo: 3400, ingredientes: { lirio_sal: 1, flor_noturna: 2, gosma: 1 } },
  barra_estelar: { estacao: 'forja', nivel: 28, xp: 420, tempo: 5000, ingredientes: { minerio_estelar: 2, madeira_brasa: 1 } },
  espada_estelar: { estacao: 'forja', nivel: 30, xp: 2000, tempo: 9000, ouro: 5000, ingredientes: { barra_estelar: 4, madeira_cedro: 3, nucleo_gelo: 1 } },
  cota_estelar: { estacao: 'forja', nivel: 31, xp: 2400, tempo: 10000, ouro: 6000, ingredientes: { barra_estelar: 5, carapaca: 6, pele_branca: 4 } },
  machado_estelar: { estacao: 'bancada', nivel: 29, xp: 1400, tempo: 8000, ouro: 3000, ingredientes: { barra_estelar: 3, madeira_cedro: 2 } },
  picareta_estelar: { estacao: 'bancada', nivel: 29, xp: 1400, tempo: 8000, ouro: 3000, ingredientes: { barra_estelar: 3, madeira_cedro: 2 } },
  vara_ferro: { estacao: 'bancada', nivel: 10, xp: 270, tempo: 5000, ouro: 50, ingredientes: { barra_ferro: 1, madeira_carvalho: 2, seda: 2 } },
  vara_lua: { estacao: 'bancada', nivel: 20, xp: 660, tempo: 7000, ouro: 500, ingredientes: { barra_lua: 1, madeira_brasa: 2, seda: 4 } },
  vara_estelar: { estacao: 'bancada', nivel: 29, xp: 1400, tempo: 8000, ouro: 2600, ingredientes: { barra_estelar: 2, madeira_cedro: 2, seda: 6 } },
  foice_ferro: { estacao: 'bancada', nivel: 10, xp: 270, tempo: 5000, ouro: 50, ingredientes: { barra_ferro: 2, madeira_carvalho: 1, couro: 2 } },
  foice_lua: { estacao: 'bancada', nivel: 20, xp: 660, tempo: 7000, ouro: 500, ingredientes: { barra_lua: 2, madeira_brasa: 1, osso: 2 } },
  foice_estelar: { estacao: 'bancada', nivel: 29, xp: 1400, tempo: 8000, ouro: 2600, ingredientes: { barra_estelar: 2, madeira_cedro: 2, carapaca: 2 } },
};

export const NIVEL_MAXIMO = 40;
/** Curva cúbica: o nível 10 sai em cerca de 2 h, o 20 em cerca de 10 h e o 40 leva dias de rotina. */
export const xpDoNivel = (n: number) => (n <= 1 ? 0 : Math.round(40 * (n - 1) ** 3));
export function nivelDoXp(xp: number) {
  let n = 1;
  while (n < NIVEL_MAXIMO && xp >= xpDoNivel(n + 1)) n++;
  return n;
}
/** Perícia sem experiência conta como nível 1, então a soma começa em 6. */
export const somaDosNiveis = (xp: Partial<Record<Pericia, number>>) => (Object.keys(PERICIAS) as Pericia[]).reduce((s, k) => s + nivelDoXp(xp[k] ?? 0), 0);

/** Título de cada jogador, pela soma dos níveis. A experiência nunca diminui, então patente conquistada não se perde. */
export const PATENTES = [
  { nome: 'Forasteiro', soma: 6 }, { nome: 'Aprendiz', soma: 30 }, { nome: 'Andarilho', soma: 60 },
  { nome: 'Veterano', soma: 110 }, { nome: 'Mestre', soma: 170 }, { nome: 'Lenda do Vale', soma: 240 },
];
export const patenteDaSoma = (soma: number) => PATENTES.findLastIndex(p => soma >= p.soma);

export const ESPACOS_MOCHILA = 60;      // unidades carregadas, antes das ampliações
export const ESPACOS_POR_ALFORJE = 20;
export const PRECO_ALFORJES = [150, 500, 1500, 4000]; // cada ampliação custa mais: é o principal ralo de ouro
// Contratos: as ofertas trocam uma vez por dia, em todos os quadros ao mesmo tempo. Limita o ouro criado e dá peso à escolha.
export const CICLO_CONTRATOS = 24 * 3_600_000;
export const HORA_DOS_QUADROS = 6 * 3_600_000; // 6 h em UTC, 3 h da manhã em Brasília
export const CONTRATOS_POR_QUADRO = 3;  // um de cada tamanho
export const CONTRATOS_ACEITOS = 3;     // em andamento ao mesmo tempo; aceito, não vence
export const TAMANHOS = ['Serviço', 'Empreitada', 'Trabalho de fôlego'];
export const MINUTOS_TAMANHO = [6, 15, 30]; // tempo de rotina no nível do pedido, sem contar a viagem até o quadro
export const BONUS_TAMANHO = [1, 1.15, 1.35];
/** Quanto cada povoado confia no personagem: abre capítulos da história de lá e melhora o pagamento. */
export const CONFIANCA = [
  { nome: 'Desconhecido', pontos: 0, bonus: 0 }, { nome: 'Conhecido', pontos: 4, bonus: 0.05 },
  { nome: 'De confiança', pontos: 14, bonus: 0.1 }, { nome: 'Da casa', pontos: 32, bonus: 0.15 },
];
export const DURA_NO_CHAO = 10 * 60_000; // o que não coube na mochila, ou foi largado, espera o dono este tempo
export const MAX_NO_CHAO = 20;          // montes no chão por personagem
export const ESPACOS_COFRE = 2000;
export const TAXA_MERCADO = 0.05;       // destruída a cada venda entre jogadores
export const PRAZO_ANUNCIO = 7 * 86_400_000; // anúncios e encomendas vencem em 7 dias; o histórico de preços cobre o mesmo período
export const MAX_ANUNCIOS = 12;         // abertos por personagem, somando vendas e encomendas
export const JANELA_COMPRA = 4 * 3_600_000;
/** Quanto cada um pode comprar de um item a cada 4 h: ninguém esvazia o mercado sozinho. */
export const limiteDeCompra = (item: string) => (['equipamento', 'trofeu'].includes(ITENS[item].tipo) ? 10 : 400);
export const CONSERTO = 1;              // consertar uma peça toda gasta custa esta fração do preço dela
export const DURA_GOLPES = 3000;        // golpes dados, recebidos ou coletas até a peça quebrar
export const DESGASTE_PESA = 60;        // % de desgaste a partir da qual a peça rende cada vez menos (metade, perto de quebrar)
export const DESGASTE_CRITICO = 90;     // % em que a peça está para quebrar: rotinas com o passo consertar largam tudo e vão à forja
export const PERDA_MORTE = 0.08;        // fração do ouro perdida ao cair
