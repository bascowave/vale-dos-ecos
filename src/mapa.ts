// Geração determinística do vale: mesmo seed, mesmo mapa.
import { VILAREJOS } from './vilarejos.ts';
import { NPCS } from './npcs.ts';
import { aparenciaDe, type Aparencia } from './aparencia.ts';

export const T = {
  relva: 0, mata: 1, terra: 2, areia: 3, agua: 4, rocha: 5, penhasco: 6,
  ruina: 7, muro: 8, brejo: 9, praca: 10, casa: 11, tabua: 12, neve: 13,
} as const;
const BLOQUEIA = new Set<number>([T.agua, T.penhasco, T.muro, T.casa]);

export interface Lugar { id: string; nome: string; x: number; y: number; raio: number; nivel: string; descricao: string; vilarejo?: true }
export type Servico = 'cofre' | 'mercadora' | 'forja' | 'bancada' | 'fogueira' | 'quadro' | 'mercado';
/** `quadro`: id do lugar a que o quadro ou o encarregado pertence (a vila só marca o encarregado). `servico`: o que a pessoa atende. */
export interface Estrutura { id: string; tipo: Servico | 'npc' | 'encarregado' | 'placa'; nome: string; x: number; y: number; quadro?: string; aparencia?: Aparencia; servico?: Servico; papel?: string; saudacao?: string }
export interface PontoRecurso { tipo: string; x: number; y: number }
export interface PontoCriatura { tipo: string; x: number; y: number }
export interface Casa { x: number; y: number; l: number; a: number; cor: number }

/** As regiões que dão forma ao terreno. Os vilarejos entram depois, nos vãos entre elas. */
const REGIOES: Lugar[] = [
  { id: 'vila', nome: 'Vila do Eco', x: 80, y: 80, raio: 13, nivel: '1+', descricao: 'Cofre, mercadora, forja, bancada, fogueira, quadro de contratos e mercado. Zona segura.' },
  { id: 'prado', nome: 'Prado das Ervas', x: 101, y: 99, raio: 15, nivel: '1-4', descricao: 'Ratos-do-campo, gosmas e erva-do-sol.' },
  { id: 'pinheiral', nome: 'Pinheiral', x: 50, y: 78, raio: 17, nivel: '1-6', descricao: 'Pinheiros por toda parte; alguns ratos.' },
  { id: 'pedreira', nome: 'Pedreira Velha', x: 84, y: 45, raio: 15, nivel: '1-6', descricao: 'Veios de cobre e gosmas.' },
  { id: 'lago', nome: 'Lago Espelho', x: 109, y: 76, raio: 17, nivel: '1-8', descricao: 'Cardumes de lambari nas margens.' },
  { id: 'bosque', nome: 'Bosque Antigo', x: 24, y: 56, raio: 16, nivel: '7-14', descricao: 'Carvalhos e lobos que caçam em bando.' },
  { id: 'brejo', nome: 'Brejo Sussurrante', x: 80, y: 128, raio: 17, nivel: '9-15', descricao: 'Flor-noturna, dourados e gosmas.' },
  { id: 'acampamento', nome: 'Acampamento Goblin', x: 38, y: 126, raio: 15, nivel: '11-20', descricao: 'Goblins em bando e arqueiros; pau-brasa nos arredores.' },
  { id: 'grota', nome: 'Grota da Bruma', x: 22, y: 95, raio: 13, nivel: '15-25', descricao: 'Passagem enevoada a oeste com pau-brasa, ferro, prata-lua, ursos-da-grota e rondantes da bruma.' },
  { id: 'minas', nome: 'Minas Altas', x: 116, y: 24, raio: 17, nivel: '10-24', descricao: 'Ferro, prata-lua e golens de pedra (pacíficos até serem atacados).' },
  { id: 'ruinas', nome: 'Ruínas de Cinza', x: 134, y: 130, raio: 17, nivel: '16-30', descricao: 'Esqueletos e o Guardião de Cinzas, um chefe para 3 ou mais.' },
  { id: 'costa', nome: 'Costa Partida', x: 142, y: 60, raio: 13, nivel: '26-32', descricao: 'Peixe-lua, lírio-de-sal e caranguejos-couraça.' },
  { id: 'picos', nome: 'Picos do Inverno', x: 31, y: 23, raio: 15, nivel: '28-40', descricao: 'Cedro-branco, estelita, lobos-brancos, golens de gelo e o Soberano do Inverno, chefe para um grupo cheio.' },
];
export const LUGARES: Lugar[] = [...REGIOES, ...VILAREJOS];

export function criarSorteio(seed: number) {
  let a = seed >>> 0;
  return () => {
    a = (a + 0x6d2b79f5) | 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

function criarRuido(seed: number) {
  const h = (x: number, y: number) => {
    let n = Math.imul(x, 374761393) ^ Math.imul(y, 668265263) ^ seed;
    n = Math.imul(n ^ (n >>> 13), 1274126177);
    return ((n ^ (n >>> 16)) >>> 0) / 4294967296;
  };
  const s = (t: number) => t * t * (3 - 2 * t);
  return (x: number, y: number) => {
    const xi = Math.floor(x), yi = Math.floor(y), u = s(x - xi), v = s(y - yi);
    const a = h(xi, yi) * (1 - u) + h(xi + 1, yi) * u;
    const b = h(xi, yi + 1) * (1 - u) + h(xi + 1, yi + 1) * u;
    return a * (1 - v) + b * v;
  };
}

export class Mapa {
  readonly lado = 160;
  readonly chao: Uint8Array;
  readonly bloqueado: Uint8Array;
  readonly estruturas: Estrutura[] = [];
  recursos: PontoRecurso[] = [];
  criaturas: PontoCriatura[] = [];
  readonly casas: Casa[] = [];
  readonly nascimento = { x: 80, y: 82 };
  // Memória reaproveitada pelo A*, para não alocar a cada busca.
  private readonly custo: Float32Array;
  private readonly veio: Int32Array;
  private readonly visto: Uint32Array;
  private rodada = 0;
  private alcance: Uint8Array | null = null; // até onde se chega a pé; só existe com o mapa pronto

  constructor(seed = 20261224) {
    const n = this.lado * this.lado;
    this.chao = new Uint8Array(n);
    this.bloqueado = new Uint8Array(n);
    this.custo = new Float32Array(n);
    this.veio = new Int32Array(n);
    this.visto = new Uint32Array(n);
    this.gerar(seed); this.alcance = this.alcancaveis();
  }

  i(x: number, y: number) { return y * this.lado + x; }
  dentro(x: number, y: number) { return x >= 0 && y >= 0 && x < this.lado && y < this.lado; }
  livre(x: number, y: number) { return this.dentro(x, y) && this.bloqueado[this.i(x, y)] === 0; }

  lugarEm(x: number, y: number): Lugar | undefined {
    let melhor: Lugar | undefined, d = Infinity;
    for (const l of LUGARES) {
      const q = Math.hypot(l.x - x, l.y - y) / l.raio;
      if (q < 1.15 && q < d) { d = q; melhor = l; }
    }
    return melhor;
  }
  naVila(x: number, y: number) { return Math.hypot(x - 80, y - 80) <= 13; }
  /** A vila e os vilarejos: ali nada ataca e a vida volta depressa. */
  seguro(x: number, y: number) { return this.naVila(x, y) || VILAREJOS.some(v => Math.hypot(x - v.x, y - v.y) <= v.raio + 0.5); }

  private gerar(seed: number) {
    const { lado, chao } = this;
    let sorte = criarSorteio(seed); const ruido = criarRuido(seed), ruido2 = criarRuido(seed ^ 0x5bd1);
    const lugar = (id: string) => REGIOES.find(l => l.id === id)!;
    const originais = REGIOES.filter(l => l.id !== 'grota');
    const chaoDo: Record<string, number> = {
      vila: T.relva, prado: T.relva, pinheiral: T.mata, pedreira: T.rocha, lago: T.relva,
      bosque: T.mata, brejo: T.brejo, acampamento: T.terra, minas: T.rocha, ruinas: T.ruina, costa: T.areia, picos: T.neve,
    };

    for (let y = 0; y < lado; y++) for (let x = 0; x < lado; x++) {
      const r = ruido(x / 7, y / 7), r2 = ruido2(x / 15, y / 15);
      let t: number = r2 > 0.62 ? T.mata : T.relva;
      for (const l of originais) {
        const d = Math.hypot(l.x - x, l.y - y) + (r - 0.5) * 9;
        if (d < l.raio) t = chaoDo[l.id];
      }
      // Cristas de penhasco entre as regiões, sempre fora dos lugares.
      const fora = originais.every(l => Math.hypot(l.x - x, l.y - y) > l.raio + 2);
      if (fora && Math.abs(ruido(x / 11 + 40, y / 11 + 40) - 0.5) < 0.045) t = T.penhasco;
      const borda = Math.min(x, y, lado - 1 - x, lado - 1 - y) + r * 5;
      if (borda < 6) t = T.agua; else if (borda < 8) t = T.areia;
      chao[this.i(x, y)] = t;
    }

    const lagoa = (cx: number, cy: number, rx: number, ry: number) => {
      for (let y = cy - ry - 3; y <= cy + ry + 3; y++) for (let x = cx - rx - 3; x <= cx + rx + 3; x++) {
        if (!this.dentro(x, y)) continue;
        const d = Math.hypot((x - cx) / rx, (y - cy) / ry) + (ruido(x / 4, y / 4) - 0.5) * 0.35;
        if (d < 1) chao[this.i(x, y)] = T.agua;
        else if (d < 1.22) chao[this.i(x, y)] = T.areia;
      }
    };
    lagoa(121, 74, 10, 8);
    lagoa(147, 55, 5, 4); lagoa(138, 66, 4, 3);
    lagoa(74, 133, 6, 4); lagoa(89, 126, 5, 4);

    // Paredes internas dão forma às áreas de rocha e às ruínas.
    for (const id of ['pedreira', 'minas', 'picos']) {
      const l = lugar(id);
      for (let y = l.y - l.raio; y <= l.y + l.raio; y++) for (let x = l.x - l.raio; x <= l.x + l.raio; x++) {
        if (this.dentro(x, y) && (chao[this.i(x, y)] === T.rocha || chao[this.i(x, y)] === T.neve) && ruido2(x / 4.5, y / 4.5) > 0.7) chao[this.i(x, y)] = T.penhasco;
      }
    }
    const ru = lugar('ruinas');
    for (const raio of [7, 13]) {
      for (let g = 0; g < 360; g++) {
        const a = (g * Math.PI) / 180;
        const x = Math.round(ru.x + Math.cos(a) * raio), y = Math.round(ru.y + Math.sin(a) * raio);
        if (this.dentro(x, y) && ruido(x / 3, y / 3) > 0.34 && g % 90 > 14) chao[this.i(x, y)] = T.muro;
      }
    }

    // Vila: praça, casas e estruturas.
    for (let y = 70; y <= 90; y++) for (let x = 69; x <= 91; x++) {
      const d = Math.hypot((x - 80) / 1.15, y - 80);
      if (d < 8) chao[this.i(x, y)] = T.praca; else if (d < 12.5) chao[this.i(x, y)] = T.relva;
    }

    // Estradas: linhas tortas da vila até cada lugar; garantem que tudo é alcançável.
    const estrada = (ax: number, ay: number, bx: number, by: number, piso: number) => {
      let x = ax, y = ay; const fase = sorte() * 9;
      const total = Math.hypot(bx - ax, by - ay);
      for (let passo = 0; passo < 600 && Math.hypot(bx - x, by - y) > 1.2; passo++) {
        const resta = Math.hypot(bx - x, by - y);
        const ang = Math.atan2(by - y, bx - x) + Math.sin(passo / 7 + fase) * 0.65 * Math.min(1, resta / (total * 0.3));
        x += Math.cos(ang) * 0.8; y += Math.sin(ang) * 0.8;
        for (let dy = 0; dy <= 1; dy++) for (let dx = 0; dx <= 1; dx++) {
          const px = Math.round(x) + dx, py = Math.round(y) + dy;
          if (!this.dentro(px, py)) continue;
          const c = chao[this.i(px, py)];
          if (c === T.praca) continue;
          chao[this.i(px, py)] = c === T.agua ? T.tabua : piso;
        }
      }
    };
    const ligar = (a: string, b: string, ox = 0, oy = 0) => {
      const p = lugar(a), q = lugar(b); estrada(p.x, p.y, q.x + ox, q.y + oy, T.terra);
    };
    ligar('vila', 'prado'); ligar('vila', 'pinheiral'); ligar('vila', 'pedreira');
    ligar('vila', 'lago');
    ligar('pinheiral', 'bosque'); ligar('vila', 'brejo', 0, -8); ligar('brejo', 'acampamento');
    ligar('pinheiral', 'acampamento'); ligar('pedreira', 'minas'); ligar('prado', 'ruinas');
    ligar('minas', 'costa'); ligar('bosque', 'picos');

    const casa = (x: number, y: number, l: number, a: number, cor: number) => {
      this.casas.push({ x, y, l, a, cor });
      for (let j = y; j < y + a; j++) for (let i = x; i < x + l; i++) chao[this.i(i, j)] = T.casa;
    };
    casa(70, 71, 5, 4, 0); casa(85, 70, 5, 4, 1); casa(69, 85, 4, 4, 2); casa(87, 85, 5, 4, 0); casa(77, 69, 4, 3, 2);

    for (let k = 0; k < chao.length; k++) this.bloqueado[k] = BLOQUEIA.has(chao[k]) ? 1 : 0;

    const estrutura = (id: string, tipo: Estrutura['tipo'], nome: string, x: number, y: number) => {
      this.estruturas.push({ id, tipo, nome, x, y }); this.bloqueado[this.i(x, y)] = 1;
    };
    estrutura('e_cofre', 'cofre', 'Cofre', 76, 76);
    estrutura('e_mercadora', 'mercadora', 'Iara', 84, 76);
    Object.assign(this.estruturas.at(-1)!, { servico: 'mercadora', papel: 'Mercadora', saudacao: 'Hoje pago isto. Amanhã, talvez outra coisa. Leva um pão?', aparencia: [1, 4, 6, 0, 0, 0, 2, 1, 1] });
    estrutura('e_forja', 'forja', 'Forja', 74, 80);
    estrutura('e_bancada', 'bancada', 'Bancada', 75, 84);
    estrutura('e_fogueira', 'fogueira', 'Fogueira', 80, 79);
    estrutura('e_quadro', 'quadro', 'Quadro de contratos', 80, 75);
    estrutura('e_mercado', 'mercado', 'Banca do mercado', 86, 80);
    estrutura('e_placa', 'placa', 'A placa do Trato', 77, 82);
    for (const n of NPCS) {
      estrutura(`e_npc_${n.id}`, n.servico === 'quadro' ? 'encarregado' : 'npc', n.nome, n.x, n.y);
      Object.assign(this.estruturas.at(-1)!, { servico: n.servico, papel: n.papel, saudacao: n.saudacao, aparencia: n.aparencia, ...(n.servico === 'quadro' ? { quadro: 'vila' } : {}) });
    }

    // Só se espalha conteúdo onde se chega a pé.
    let alcance = this.alcancaveis();
    const vago = (x: number, y: number) => this.livre(x, y) && alcance[this.i(x, y)] === 1;
    const podeBloquear = (x: number, y: number) => {
      // Evita que um recurso feche passagens: exige vizinhança aberta e fora da estrada.
      const c = chao[this.i(x, y)];
      if (!vago(x, y) || c === T.terra || c === T.tabua || c === T.praca) return false;
      for (let dy = -1; dy <= 1; dy++) for (let dx = -1; dx <= 1; dx++) if (!this.livre(x + dx, y + dy)) return false;
      return true;
    };
    const espalhar = (id: string, tipo: string, quantos: number, ok = podeBloquear, bloqueia = true) => {
      const l = lugar(id); let postos = 0;
      for (let k = 0; k < quantos * 60 && postos < quantos; k++) {
        const a = sorte() * Math.PI * 2, d = Math.sqrt(sorte()) * l.raio;
        const x = Math.round(l.x + Math.cos(a) * d), y = Math.round(l.y + Math.sin(a) * d);
        if (!this.dentro(x, y) || this.naVila(x, y) || !ok(x, y)) continue;
        this.recursos.push({ tipo, x, y }); postos++;
        if (bloqueia) this.bloqueado[this.i(x, y)] = 1;
      }
    };
    const margem = (x: number, y: number) => {
      if (chao[this.i(x, y)] !== T.agua || this.recursos.some(r => Math.abs(r.x - x) + Math.abs(r.y - y) < 3)) return false;
      return [[1, 0], [-1, 0], [0, 1], [0, -1]].some(([dx, dy]) => this.dentro(x + dx, y + dy) && vago(x + dx, y + dy));
    };
    espalhar('pinheiral', 'pinheiro', 62); espalhar('bosque', 'carvalho', 34); espalhar('acampamento', 'arvore_brasa', 14);
    espalhar('pedreira', 'cobre', 30); espalhar('minas', 'ferro', 22); espalhar('minas', 'prata_lua', 11);
    espalhar('lago', 'cardume_lambari', 12, margem, false); espalhar('brejo', 'cardume_dourado', 9, margem, false);
    espalhar('prado', 'erva_sol', 26); espalhar('brejo', 'flor_noturna', 18);
    espalhar('costa', 'cardume_lua', 8, margem, false); espalhar('costa', 'lirio', 16);
    const povoar = (id: string, tipo: string, quantos: number, dentroDe = 1, longeDoCentro = 0) => {
      const l = lugar(id); let postos = 0;
      for (let k = 0; k < quantos * 60 && postos < quantos; k++) {
        const a = sorte() * Math.PI * 2, d = Math.max(longeDoCentro, Math.sqrt(sorte()) * l.raio * dentroDe);
        const x = Math.round(l.x + Math.cos(a) * d), y = Math.round(l.y + Math.sin(a) * d);
        if (!this.dentro(x, y) || !vago(x, y) || Math.hypot(x - 80, y - 80) < 17) continue;
        this.criaturas.push({ tipo, x, y }); postos++;
      }
    };
    povoar('prado', 'rato', 14); povoar('pinheiral', 'rato', 5); povoar('prado', 'gosma', 7); povoar('pedreira', 'gosma', 7);
    povoar('bosque', 'lobo', 9); povoar('brejo', 'gosma', 7); povoar('acampamento', 'goblin', 10);
    povoar('ruinas', 'esqueleto', 14); povoar('minas', 'golem', 8); povoar('ruinas', 'guardiao', 1, 0.12);
    povoar('acampamento', 'arqueiro', 5); povoar('costa', 'caranguejo', 9);

    // Campo aberto: quanto mais longe da vila, mais perigoso e mais rico. Perto dela nada ataca primeiro.
    const FAIXAS: [number, string[], string[]][] = [
      [42, ['rato', 'gosma', 'gosma'], ['pinheiro', 'erva_sol', 'cobre', 'carvalho']],
      [62, ['aranha', 'aranha', 'lobo'], ['carvalho']],
      [999, ['aranha', 'goblin', 'lobo'], ['arvore_brasa', 'arvore_brasa', 'carvalho']],
    ];
    let bichos = 0, plantas = 0;
    for (let k = 0; k < 9000 && (bichos < 70 || plantas < 110); k++) {
      const x = (sorte() * lado) | 0, y = (sorte() * lado) | 0, qual = sorte(), d = Math.hypot(x - 80, y - 80);
      if (d < 22 || !vago(x, y) || REGIOES.some(l => Math.hypot(l.x - x, l.y - y) < l.raio * 1.15)) continue;
      const [, feras, coisas] = FAIXAS.find(f => d < f[0])!;
      if (k % 2 && bichos < 70) { this.criaturas.push({ tipo: feras[(qual * feras.length) | 0], x, y }); bichos++; }
      else if (plantas < 110 && podeBloquear(x, y)) { this.recursos.push({ tipo: coisas[(qual * coisas.length) | 0], x, y }); this.bloqueado[this.i(x, y)] = 1; plantas++; }
    }

    // Os picos têm sorteio próprio: mexer neles não muda o resto do vale. Cedro e estelita ficam na borda, longe do chefe e dos lobos.
    sorte = criarSorteio(seed ^ 0x91c05);
    const naBorda = (x: number, y: number) => podeBloquear(x, y) && Math.hypot(x - 31, y - 23) > 12;
    espalhar('picos', 'arvore_cedro', 16, naBorda); espalhar('picos', 'estelita', 13, naBorda);
    povoar('picos', 'lobo_branco', 6, 0.6, 8); povoar('picos', 'golem_gelo', 5, 1, 9); povoar('picos', 'soberano', 1, 0.15);

    // Grota da Bruma: sorteio próprio ao final da geração, sem deslocar recursos nem criaturas das 12 regiões originais.
    {
      const g = lugar('grota');
      const naGrota = (p: { x: number; y: number }) => Math.hypot(p.x - g.x, p.y - g.y) <= g.raio;
      this.recursos = this.recursos.filter(r => { if (!naGrota(r)) return true; this.bloqueado[this.i(r.x, r.y)] = BLOQUEIA.has(chao[this.i(r.x, r.y)]) ? 1 : 0; return false; });
      this.criaturas = this.criaturas.filter(c => !naGrota(c));
      const ocupados = new Set(this.recursos.map(r => this.i(r.x, r.y)));
      for (let y = g.y - g.raio - 4; y <= g.y + g.raio + 4; y++) for (let x = g.x - g.raio - 4; x <= g.x + g.raio + 4; x++) {
        if (!this.dentro(x, y)) continue;
        const k = this.i(x, y), c = chao[k];
        if (ocupados.has(k) || c === T.agua || c === T.areia || c === T.terra || c === T.tabua || c === T.praca) continue;
        const dist = Math.hypot(x - g.x, y - g.y);
        if (dist + (ruido(x / 7, y / 7) - 0.5) * 7 >= g.raio) continue;
        let t: number = ruido2(x / 6, y / 6) > 0.55 ? T.rocha : T.mata;
        if (t === T.rocha && dist > 3 && ruido2(x / 4.5, y / 4.5) > 0.72) t = T.penhasco;
        chao[k] = t;
        this.bloqueado[k] = BLOQUEIA.has(t) ? 1 : 0;
      }
      const trilha = (destinoId: string) => {
        const dest = lugar(destinoId);
        for (const k of this.caminho(g.x, g.y, dest.x, dest.y, 2) ?? []) {
          const x = k % lado, y = (k / lado) | 0;
          if (chao[k] === T.terra || chao[k] === T.tabua) break;
          for (const [i, j] of [[x, y], [x + 1, y]]) if (this.livre(i, j) && chao[this.i(i, j)] !== T.praca) chao[this.i(i, j)] = T.terra;
        }
      };
      trilha('pinheiral');
      trilha('acampamento');
      alcance = this.alcancaveis();
      sorte = criarSorteio(seed ^ 0x6707a);
      espalhar('grota', 'arvore_brasa', 8);
      espalhar('grota', 'ferro', 8);
      espalhar('grota', 'prata_lua', 5);
      povoar('grota', 'urso', 8);
      povoar('grota', 'rondante', 7);
    }

    VILAREJOS.forEach((v, n) => this.erguer(v.id, v.nome, v.quem, v.saudacao, aparenciaDe(900 + n, v.corpo), v.x, v.y, n));

    // Um recurso posto depois pode ter cercado alguém: ninguém nasce onde não se chega.
    const fim = this.alcancaveis(); this.criaturas = this.criaturas.filter(c => fim[this.i(c.x, c.y)] === 1);
  }

  /** Abre uma clareira para o vilarejo, com casas, quadro e uma trilha até a estrada mais próxima no rumo da vila. Não usa sorteio: o resto do vale fica como está. */
  private erguer(id: string, nome: string, quem: string, saudacao: string, aparencia: Aparencia, cx: number, cy: number, n: number) {
    const { chao, bloqueado } = this, longe = (p: { x: number; y: number }) => Math.hypot(p.x - cx, p.y - cy);
    this.recursos = this.recursos.filter(r => { if (longe(r) > 8) return true; bloqueado[this.i(r.x, r.y)] = BLOQUEIA.has(chao[this.i(r.x, r.y)]) ? 1 : 0; return false; });
    this.criaturas = this.criaturas.filter(c => longe(c) > 11);
    for (let y = cy - 8; y <= cy + 8; y++) for (let x = cx - 8; x <= cx + 8; x++) {
      const d = Math.hypot(x - cx, y - cy), k = this.i(x, y); if (d > 7.5) continue;
      if (Math.hypot((x - cx) / 1.3, y - cy) < 2.6) chao[k] = T.praca; else if (BLOQUEIA.has(chao[k])) chao[k] = T.relva;
      bloqueado[k] = 0;
    }
    const casa = (x: number, y: number, l: number, a: number, cor: number) => {
      this.casas.push({ x, y, l, a, cor: cor % 3 });
      for (let j = y; j < y + a; j++) for (let i = x; i < x + l; i++) { chao[this.i(i, j)] = T.casa; bloqueado[this.i(i, j)] = 1; }
    };
    casa(cx - 6, cy - 4, 4, 3, n); casa(cx + 3, cy - 4, 4, 3, n + 1); casa(n % 2 ? cx - 6 : cx + 3, cy + 2, 4, 3, n + 2);
    for (const k of this.caminho(cx, cy + 1, this.nascimento.x, this.nascimento.y, 3) ?? []) {
      const x = k % this.lado, y = (k / this.lado) | 0; if (chao[k] === T.terra || chao[k] === T.tabua) break;
      for (const [i, j] of [[x, y], [x + 1, y]]) if (this.livre(i, j) && chao[this.i(i, j)] !== T.praca) chao[this.i(i, j)] = T.terra;
    }
    const por = (e: Estrutura) => { this.estruturas.push(e); bloqueado[this.i(e.x, e.y)] = 1; };
    por({ id: `e_quadro_${id}`, tipo: 'quadro', nome: `Contratos: ${nome}`, x: cx, y: cy - 2, quadro: id });
    por({ id: `e_encarregado_${id}`, tipo: 'encarregado', nome: quem, x: cx + 1, y: cy - 2, quadro: id, aparencia, servico: 'quadro', papel: 'Cuida do quadro', saudacao });
  }

  private alcancaveis() {
    const v = new Uint8Array(this.lado * this.lado);
    const fila = [this.i(this.nascimento.x, this.nascimento.y)]; v[fila[0]] = 1;
    while (fila.length) {
      const k = fila.pop()!, x = k % this.lado, y = (k / this.lado) | 0;
      for (const [dx, dy] of [[1, 0], [-1, 0], [0, 1], [0, -1]]) {
        const q = this.i(x + dx, y + dy);
        if (this.livre(x + dx, y + dy) && !v[q]) { v[q] = 1; fila.push(q); }
      }
    }
    return v;
  }

  /** Há linha de visão entre duas casas? Paredes, árvores e pedras barram; água não. */
  linhaLivre(ax: number, ay: number, bx: number, by: number) {
    const n = Math.max(Math.abs(bx - ax), Math.abs(by - ay));
    for (let k = 1; k < n; k++) {
      const i = this.i(Math.round(ax + ((bx - ax) * k) / n), Math.round(ay + ((by - ay) * k) / n));
      if (this.bloqueado[i] && this.chao[i] !== T.agua) return false;
    }
    return true;
  }

  /** Um passo é válido se o destino é livre e a diagonal não corta quina. */
  podePasso(x: number, y: number, dx: number, dy: number) {
    if (!this.livre(x + dx, y + dy)) return false;
    return dx === 0 || dy === 0 || (this.livre(x + dx, y) && this.livre(x, y + dy));
  }

  /** Destino que não se alcança a pé: responde na hora, em vez de percorrer o mapa inteiro à procura. */
  private semSaida(ax: number, ay: number, bx: number, by: number, dist: number) {
    if (!this.alcance?.[this.i(ax, ay)]) return false; // mapa ainda em construção, ou partida fora da parte que se percorre a pé
    for (let y = by - dist; y <= by + dist; y++) for (let x = bx - dist; x <= bx + dist; x++) if (this.dentro(x, y) && this.alcance[this.i(x, y)]) return false;
    return true;
  }

  /** A* em 8 direções. Para quando chega a `dist` casas do alvo. Devolve índices, ou null. `perigo` marca casas a evitar: com `rigido`, não se entra nelas; sem ele, só se não houver volta razoável. */
  caminho(ax: number, ay: number, bx: number, by: number, dist = 0, perigo?: Uint8Array | null, rigido = false): number[] | null {
    const perto = (x: number, y: number) => Math.max(Math.abs(x - bx), Math.abs(y - by)) <= dist;
    if (perto(ax, ay)) return [];
    if (this.semSaida(ax, ay, bx, by, dist)) return null;
    const { lado, custo, veio, visto } = this;
    const r = ++this.rodada;
    const h = (x: number, y: number) => {
      const dx = Math.abs(x - bx), dy = Math.abs(y - by);
      return Math.max(dx, dy) + 0.414 * Math.min(dx, dy);
    };
    const nos: number[] = [], pri: number[] = [];
    const por = (k: number, p: number) => {
      let i = nos.length; nos.push(k); pri.push(p);
      while (i > 0) {
        const j = (i - 1) >> 1; if (pri[j] <= p) break;
        nos[i] = nos[j]; pri[i] = pri[j]; i = j;
      }
      nos[i] = k; pri[i] = p;
    };
    const tirar = () => {
      const topo = nos[0], k = nos.pop()!, p = pri.pop()!, n = nos.length;
      if (n) {
        let i = 0;
        for (;;) {
          let f = 2 * i + 1; if (f >= n) break;
          if (f + 1 < n && pri[f + 1] < pri[f]) f++;
          if (pri[f] >= p) break;
          nos[i] = nos[f]; pri[i] = pri[f]; i = f;
        }
        nos[i] = k; pri[i] = p;
      }
      return topo;
    };
    const ini = this.i(ax, ay), proibe = rigido && !perigo?.[ini]; // quem já está no perigo precisa poder sair
    custo[ini] = 0; visto[ini] = r; veio[ini] = -1; por(ini, h(ax, ay));
    while (nos.length) {
      const k = tirar(), x = k % lado, y = (k / lado) | 0;
      if (perto(x, y)) {
        const c: number[] = [];
        for (let q = k; q !== ini; q = veio[q]) c.push(q);
        return c.reverse();
      }
      for (let dy = -1; dy <= 1; dy++) for (let dx = -1; dx <= 1; dx++) {
        if ((!dx && !dy) || !this.podePasso(x, y, dx, dy)) continue;
        const q = this.i(x + dx, y + dy), ruim = perigo?.[q]; if (ruim && proibe) continue;
        const g = custo[k] + (dx && dy ? 1.414 : 1) + (ruim ? 8 : 0);
        if (visto[q] === r && custo[q] <= g + 1e-4) continue;
        visto[q] = r; custo[q] = g; veio[q] = k; por(q, g + h(x + dx, y + dy));
      }
    }
    return null;
  }
}
