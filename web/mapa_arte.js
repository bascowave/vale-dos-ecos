// Arte cartográfica do vale: mapa base (4px/casa, ex. 768×768 em 192×192), minimapa HUD, ícones pixel-art e sobreposição.
// 100% fiel ao terreno, recursos, cenários, estruturas e construções reais do mundo. Contorno sempre em tinta (#2a1b33).

import { chaoSobObras, OBRAS } from './construcoes.js';
import { espalharEnfeites, GRANDES } from './cenario.js';

const TI = '#2a1b33', TR = [42, 27, 51], EC = '#7fe3c4', OU = '#ffd27a', CL = '#fff6e0';
const GR = '#9cc9ff', EV = '#ff9a76', MS = '#ffd84a', LT = '#b97a26', AM = '#a492f0';

const rgb = h => [parseInt(h.slice(1, 3), 16), parseInt(h.slice(3, 5), 16), parseInt(h.slice(5, 7), 16)];
const ra = a => `rgba(42,27,51,${a})`;
const cv = (l, a) => { const c = document.createElement('canvas'); c.width = l; c.height = a; return c; };
const R = (g, x, y, w, h, c) => { g.fillStyle = c; g.fillRect(x, y, w, h); };
const Rs = (g, l, ox = 0, oy = 0) => { for (const [x, y, w, h, c] of l) R(g, ox + x, oy + y, w, h, c); };
const A = (g, x, y, r, c, w = 0) => { g.beginPath(); g.arc(x, y, r, 0, 6.2832); w ? (g.strokeStyle = c, g.lineWidth = w, g.stroke()) : (g.fillStyle = c, g.fill()); };
const P = (g, q, c) => { g.fillStyle = c; g.beginPath(); g.moveTo(q[0], q[1]); for (let i = 2; i < q.length; i += 2) g.lineTo(q[i], q[i + 1]); g.closePath(); g.fill(); };
const L = (g, a, b, c, d, co, w, da) => { g.save(); da && g.setLineDash(da); g.strokeStyle = co; g.lineWidth = w; g.lineCap = 'round'; g.beginPath(); g.moveTo(a, b); g.lineTo(c, d); g.stroke(); g.restore(); };
const F = z => `700 ${z}px Texto,sans-serif`;
const mr = Math.round, mh = Math.hypot, mm = (v, a, b) => Math.max(a, Math.min(b, v));
const T0 = (g, a, b) => { g.textAlign = a; g.textBaseline = b; };
const T2 = (g, s, x, y, f, c, w = 4) => { g.font = f; g.lineWidth = w; g.lineJoin = 'round'; g.strokeStyle = TI; g.strokeText(s, x, y); g.fillStyle = c; g.fillText(s, x, y); };
const B0 = (g, x, y, w, h, bg, bc, lw = 1.5) => { R(g, x, y, w, h, bg); g.strokeStyle = bc; g.lineWidth = lw; g.strokeRect(x + 0.5, y + 0.5, w - 1, h - 1); };
const clampByte = v => (v < 0 ? 0 : v > 255 ? 255 : v | 0);
const sc = (c, f) => [clampByte(c[0] * f), clampByte(c[1] * f), clampByte(c[2] * f)];

// Mesmas funções determinísticas azar e ruido e mesma paleta CHAO de web/pintura.js
const azar = (x, y, s = 0) => {
  let n = Math.imul(x, 374761393) ^ Math.imul(y, 668265263) ^ Math.imul(s + 1, 1442695041);
  n = Math.imul(n ^ (n >>> 13), 1274126177);
  return ((n ^ (n >>> 16)) >>> 0) / 4294967296;
};
const suave = t => t * t * (3 - 2 * t);
function ruido(x, y, s) {
  const xi = Math.floor(x), yi = Math.floor(y), u = suave(x - xi), v = suave(y - yi);
  return (azar(xi, yi, s) * (1 - u) + azar(xi + 1, yi, s) * u) * (1 - v) + (azar(xi, yi + 1, s) * (1 - u) + azar(xi + 1, yi + 1, s) * u) * v;
}

const CHAO = [ // [sombra, base, luz] — 15 tipos reais do terreno (alinhados à paleta remasterizada de pintura.js)
  ['#6c9252', '#7ca45c', '#90b666'], // 0 Relva
  ['#447052', '#50805a', '#629262'], // 1 Mata
  ['#a87c52', '#bc8e5e', '#d0a26e'], // 2 Terra
  ['#ceb47c', '#e0c68e', '#eed8a6'], // 3 Areia
  ['#2e6c8a', '#3e88a2', '#56a6b8'], // 4 Água
  ['#7c7486', '#8c8494', '#9e96a4'], // 5 Rocha
  ['#5c526a', '#72667e', '#8a7e94'], // 6 Penhasco
  ['#5c5258', '#6c6064', '#7e7272'], // 7 Ruína
  ['#443848', '#544656', '#685866'], // 8 Muro
  ['#4e624c', '#5e7254', '#70845e'], // 9 Brejo
  ['#b09a82', '#c2ae94', '#d4c2a8'], // 10 Praça
  ['#7ca45c', '#7ca45c', '#7ca45c'], // 11 Casa (chão sob casa comum = relva base)
  ['#825436', '#986642', '#ac7850'], // 12 Tábua
  ['#bccee0', '#d6e2ee', '#eef6fc'], // 13 Neve
  ['#342642', '#403050', '#523e64'], // 14 Fenda (basalto obsidiana calmo)
].map(l => l.map(rgb));

const TELHADOS = [
  ['#cf5f49', '#a7443f', '#7d3138'],
  ['#4f8f93', '#3a6d78', '#2b5060'],
  ['#d39a45', '#ab7336', '#7d5029'],
];
const OBRA_CORES = {
  taverna: ['#c9573f', '#96383c', '#6b2836'],
  ferraria: ['#76708a', '#575169', '#3d374d'],
  capela: ['#8f7be8', '#6553b8', '#453886'],
  moinho: ['#a8713f', '#855530', '#5b3424'],
  casa_pescador: ['#e8c874', '#c99f4c', '#8f6a35'],
  torre: ['#a7443f', '#7d3138', '#5c5167'],
  casa_aberta: ['#c98a4e', '#9a6238', '#6e4128'],
  boca_mina: ['#8b8390', '#6f6579', '#3d374d'],
  galpao: ['#b98a56', '#8d5c39', '#6e4128'],
  estalagem: ['#cf5f49', '#96383c', '#6b2836'],
};

const duro = t => t === 6 || t === 8 || t === 10 || t === 11 || t === 12;
const LARGAS = new Set(Object.entries(GRANDES).filter(([, [, , , l, a]]) => l === 32 && a !== 40).map(([k]) => k));

export const INFO_LUGARES = Object.fromEntries([
  ['vila', ['escudo'], 'Praça central com cofre, forja, bancada, mercado e fogueira.'],
  ['prado', ['erva'], 'Campos abertos com erva-do-sol, ratos e gosmas.'],
  ['pinheiral', ['madeira'], 'Mata de pinheiros e alguns ratos a oeste da vila.'],
  ['pedreira', ['minerio'], 'Paredões com veios de cobre e gosmas.'],
  ['lago', ['pesca'], 'Águas rasas com cardumes de lambari nas margens.'],
  ['bosque', ['madeira'], 'Carvalhos fechados e lobos que caçam em bando.'],
  ['brejo', ['pesca', 'erva'], 'Lagoas com dourados, flor-noturna e gosmas.'],
  ['acampamento', ['combate', 'madeira'], 'Goblins, arqueiros e pau-brasa nos arredores.'],
  ['grota', ['madeira', 'minerio'], 'Passagem enevoada com pau-brasa, ferro, prata-lua e ursos.', null, { id: 'covil_raizes', nome: 'Covil das Raízes', chefe: 'Escora Viva', nivel: 16, pessoas: '1-5' }],
  ['minas', ['minerio'], 'Ferro, prata-lua e golens de pedra pacíficos.', null, { id: 'mina_congelada', nome: 'Mina Congelada', chefe: 'Lanterneira de Gelo', nivel: 16, pessoas: '1-5' }],
  ['ruinas', ['combate'], 'Anéis de muralha com esqueletos e o Guardião de Cinzas.', { tipo: 'guardiao', nome: 'Guardião de Cinzas', nivel: 24, pessoas: 3 }, { id: 'cofre_cinzas', nome: 'Cofre das Cinzas', chefe: 'Contadora de Cinzas', nivel: 16, pessoas: '1-5' }],
  ['costa', ['pesca', 'erva'], 'Peixe-lua, lírio-de-sal e caranguejos-couraça.'],
  ['picos', ['minerio', 'combate'], 'Cedro-branco, estelita, gelo e o Soberano do Inverno.', { tipo: 'soberano', nome: 'Soberano do Inverno', nivel: 36, pessoas: 4 }],
  ['fenda', ['minerio', 'combate'], 'Basalto vitrificado, pau-sino, ecolita, peixe-eco, flor-de-eco e o Eco do Sino.', { tipo: 'eco_sino', nome: 'Eco do Sino', nivel: 46, pessoas: 4 }],
  ['moinho', ['vilarejo'], 'Roças e moinho parado a caminho do acampamento.'],
  ['porteira', ['vilarejo'], 'Casas de lenhadores entre o Pinheiral e o Bosque Antigo.'],
  ['ladeira', ['vilarejo'], 'Povoado de mineiros na subida para as Minas Altas.'],
  ['atalaia', ['vilarejo'], 'Posto de vigia na estrada que leva às ruínas.'],
  ['pouso', ['vilarejo'], 'Parada de tropeiros entre o brejo e as ruínas.'],
  ['salina', ['vilarejo'], 'Povoado salineiro ao sul da Costa Partida.'],
  ['abrigo', ['vilarejo'], 'Último teto seguro antes dos Picos do Inverno.'],
  ['fundicao_velha', ['vilarejo'], 'Antigo galpão de moldagem a leste das ruínas, base segura para a Fenda do Sino.'],
].map(([id, icones, resumo, chefe, masmorra]) => [id, { icones, resumo, ...(chefe ? { chefe } : {}), ...(masmorra ? { masmorra } : {}) }]));

// ---------- ícones de interface e pinos de sobreposição ----------
const PAL = {
  o: TI, w: CL, h: '#d6fff2', y: OU, Y: LT, g: '#f2b63d', e: EC, E: '#3f9f85',
  r: '#cf5f49', R: '#96383c', x: '#e0506a', X: '#a33a35', b: '#5ba9bd', B: '#3f86a3',
  c: '#cdeaf6', i: '#e2ecf3', p: '#c9c3cf', P: '#645d73', n: '#968c9c', N: '#5c5167',
  f: '#6fa866', F: '#467f5a', m: '#9a6238', M: '#6e4128', k: '#ee9a62', K: '#b8623c',
  s: EV, d: '#ffe08a', z: GR, Z: '#5c86bd', q: '#e8f3ff', v: AM, V: '#573f86', u: '#1b1222', t: '#f08a3c',
};
const GM = '..ooooo../.o11111o./o1123111o/o1113111o/o1333111o/.o33333o./..ooooo..';
const CR = '.o..o..o./o1oo1o11o/o1231231o/.o44444o./.o45w54o./.o44444o./..o111o../...ooo...';
const IC = {
  escudo: ['..ooooo../.oehheeo./oeheeeEeo/oeeeeEEeo/oeEEEeeeo/.oEEEEeo./..oEEeo../...ooo...'],
  vilarejo: ['....o..../...oro.../..orRro../.orRRRro./oowwwoowo/owwmmwwwo/owwmMwowo/owwmMwwwo/ooooooooo'],
  chefe: [CR, { 1: 'y', 2: 'Y', 3: 'g', 4: 'X', 5: 'x' }],
  chefe_luta: [CR, { 1: 'y', 2: 'w', 3: 'y', 4: 'X', 5: 'd' }],
  chefe_renascendo: [CR, { 1: 'P', 2: 'p', 3: 'p', 4: 'N', 5: 'p' }],
  masmorra: ['..ooooo../.opnnppo./opnuuuppo/opuvVvupo/oPuVtvuPo/oPuuuuuPo/ooPoooPoo'],
  pesca: ['...oooo../o.obbcco./oobobccbo/obbbbbbbo/oobBBBBoo/o.ooBBoo./...ooo...'],
  minerio: ['...ooo.../..oPPko../.oPPkKPo./oPppkKPpo/opPppkPPo/oPPPPPPPo/.ooooooo.'],
  madeira: ['....o..../...ofo.../..offfo../.ofFFffo./..oFFfo../.oFFffFo./oFFFFfFFo/..ooMoo../...ooo...'],
  erva: ['...o.o.../..ofodo../.ofFdYYo./..oFddo../.oFYoFo../..oMoFo../...oMo.../...ooo...'],
  combate: ['.o.....o./oio...oio/.oio.oio./..oioio../.oYoooYo./ogYoooYgo/.o.o.o.o.'],
  desafio: ['....o..../...oxo.../..oxwxo../.oxwsxwo./..oxsxo../...oxo.../....o....'],
  evento: ['....o..../...oso.../..odwdo../oosswssoo/..owswo../...oso.../....o....'],
  voce: [GM, { 1: 'y', 2: 'w', 3: 'g' }],
  eco: [GM, { 1: 'e', 2: 'w', 3: 'E' }],
  grupo: [GM, { 1: 'z', 2: 'q', 3: 'Z' }],
  destino: ['..ooooo../.oy...yo./oy..o..yo/o..oyo..o/oy..o..yo/.oy...yo./..ooooo..'],
};
const cIc = {}, cUr = {};
const icCv = t => {
  if (cIc[t]) return cIc[t];
  const [s, m] = IC[t] ?? IC.combate, ls = s.split('/'), c = cv(Math.max(...ls.map(l => l.length)), ls.length), g = c.getContext('2d');
  ls.forEach((l, y) => { for (let x = 0; x < l.length; x++) { const k = m?.[l[x]] ?? l[x]; PAL[k] && R(g, x, y, 1, 1, PAL[k]); } });
  return (cIc[t] = c);
};
export const iconeMapaUrl = t => {
  if (cUr[t]) return cUr[t];
  const i = icCv(t), c = cv(i.width * 2, i.height * 2), g = c.getContext('2d');
  g.imageSmoothingEnabled = false; g.drawImage(i, 0, 0, c.width, c.height);
  return (cUr[t] = c.toDataURL());
};
const dI = (g, t, x, y, z) => {
  const i = icCv(t), e = z / Math.max(i.width, i.height), w = mr(i.width * e), h = mr(i.height * e);
  g.imageSmoothingEnabled = false; g.drawImage(i, mr(x - w / 2), mr(y - h / 2), w, h);
};

function distAgua(ch, n) {
  const N = n * n, d = new Uint8Array(N), q = new Int32Array(N); let a = 0, b = 0;
  for (let i = 0; i < N; i++) ch[i] !== 4 ? (q[b++] = i) : (d[i] = 255);
  while (a < b) {
    const k = q[a++], nd = d[k] + 1; if (nd > 5) continue;
    const x = k % n, y = (k / n) | 0;
    for (const [dx, dy] of [[-1, 0], [1, 0], [0, -1], [0, 1]]) {
      const nx = x + dx, ny = y + dy;
      if (nx >= 0 && ny >= 0 && nx < n && ny < n) { const j = ny * n + nx; if (d[j] > nd) { d[j] = nd; q[b++] = j; } }
    }
  }
  return d;
}

// ---------- minimapa (1px/casa) ----------
const MINI_OBJ = {
  pinheiro: [56, 105, 74, 0.72], pinheiro_alto: [47, 93, 68, 0.75],
  carvalho: [73, 109, 56, 0.72], carvalho_anciao: [59, 92, 54, 0.78], macieira: [85, 120, 58, 0.72],
  betula: [168, 162, 72, 0.65], salgueiro: [84, 107, 73, 0.68], juncos: [86, 107, 76, 0.55],
  ipe_rosa: [188, 106, 142, 0.68], arvore_brasa: [158, 78, 62, 0.68],
  arvore_cedro: [132, 162, 178, 0.68], pinheiro_nevado: [118, 152, 168, 0.7],
  coqueiro: [78, 130, 85, 0.72], arvore_seca: [115, 98, 110, 0.6],
  tronco_caido: [125, 86, 56, 0.6], mastro_partido: [138, 102, 68, 0.6], barco: [154, 98, 56, 0.7],
  barraca: [216, 196, 162, 0.65], monte_feno: [210, 166, 68, 0.68],
  pedregulho: [115, 107, 128, 0.68], poco: [130, 122, 140, 0.72],
  arco_ruina: [138, 130, 148, 0.72], coluna: [148, 142, 158, 0.68], coluna_quebrada: [136, 130, 146, 0.62],
  estandarte: [114, 86, 168, 0.7], cristais_estelita: [142, 122, 224, 0.75],
  tocha: [218, 152, 78, 0.65], lampiao: [224, 176, 96, 0.62],
  cobre: [176, 110, 76, 0.68], ferro: [148, 126, 120, 0.68], prata_lua: [156, 194, 218, 0.72], estelita: [142, 122, 220, 0.72], ecolita: [204, 122, 234, 0.76],
  arvore_aroeira: [95, 154, 120, 0.72], arvore_sino: [212, 148, 86, 0.74], hulha: [56, 54, 82, 0.75], arnica: [224, 134, 68, 0.5],
  erva_sol: [176, 178, 76, 0.48], flor_noturna: [138, 124, 176, 0.48], lirio: [214, 206, 212, 0.5], flor_eco: [224, 166, 240, 0.58],
  cardume_lambari: [132, 200, 203, 0.45], cardume_dourado: [168, 184, 126, 0.45], cardume_tucunare: [143, 220, 106, 0.45], cardume_lua: [148, 168, 208, 0.45], cardume_eco: [244, 196, 108, 0.55],
  carroca: [154, 98, 56, 0.68], carroca_lona: [216, 196, 162, 0.7], mula: [140, 106, 78, 0.68],
  escora: [138, 92, 56, 0.7], escora_brotada: [110, 148, 86, 0.72], lampiao_apagado: [120, 112, 126, 0.62],
  tenda_couro: [168, 108, 66, 0.72], tenda_lona: [210, 188, 148, 0.7], tenda_barco: [136, 98, 66, 0.72], tenda_ossos: [214, 206, 196, 0.72], tenda_galhos: [94, 122, 68, 0.72],
  galeria_reta: [128, 118, 136, 0.72], galeria_torta: [122, 92, 68, 0.72], galeria_remendada: [132, 104, 82, 0.72],
  galeria_torta_acesa: [176, 128, 72, 0.75], galeria_remendada_acesa: [176, 132, 78, 0.75],
  cerca: [146, 98, 62, 0.6], cerca_aroeira: [124, 92, 78, 0.6],
  fachada_queimada: [108, 96, 108, 0.78], fachada_caida: [118, 108, 120, 0.75],
};

export function renderizarMinimapa(chao, n, casas = [], op = {}) {
  const { cenario = [], ondeRecursos = {} } = op;
  const ch = chaoSobObras(chao, n, casas);
  const c = cv(n, n), g = c.getContext('2d'), im = g.createImageData(n, n), d = im.data;
  const da = distAgua(ch, n), em = (x, y) => (x < 0 || y < 0 || x >= n || y >= n ? 4 : ch[y * n + x]);
  const mix = (x, y, co, a) => {
    if (x < 0 || y < 0 || x >= n || y >= n) return;
    const p = (y * n + x) * 4, v = 1 - a;
    d[p] = (d[p] * v + co[0] * a) | 0; d[p + 1] = (d[p + 1] * v + co[1] * a) | 0; d[p + 2] = (d[p + 2] * v + co[2] * a) | 0;
  };
  for (let y = 0; y < n; y++) for (let x = 0; x < n; x++) {
    const i = y * n + x, p = i * 4; let t = ch[i]; if (t === 11) t = 0;
    const m = ruido(x * 0.72, y * 0.72, 5), k = m > 0.66 ? 2 : m < 0.32 ? 0 : 1, pal = CHAO[t] ?? CHAO[0];
    let r;
    if (t === 4) {
      if (da[i] === 1) {
        const secos = (em(x - 1, y) !== 4) + (em(x + 1, y) !== 4) + (em(x, y - 1) !== 4) + (em(x, y + 1) !== 4);
        r = secos > 1 ? [132, 200, 203] : [104, 180, 191];
      } else if (da[i] === 2) r = CHAO[4][2];
      else r = pal[1].map((q, z) => clampByte(q + (pal[k][z] - q) * 0.55));
    } else if (t === 6 || t === 8) {
      r = em(x, y + 1) !== t ? sc(pal[0], 0.82) : em(x, y - 1) !== t ? pal[2] : pal[1];
    } else {
      r = pal[1].map((q, z) => clampByte(q + (pal[k][z] - q) * 0.45));
    }
    if (t !== 6 && t !== 8 && t !== 4) {
      const sN = em(x, y - 1) === 6 || em(x, y - 1) === 8, sO = em(x - 1, y) === 6 || em(x - 1, y) === 8;
      if (sN || sO) r = sc(r, sN ? 0.76 : 0.86);
    }
    d[p] = r[0]; d[p + 1] = r[1]; d[p + 2] = r[2]; d[p + 3] = 255;
  }
  for (const [tipo, pts] of Object.entries(ondeRecursos ?? {})) {
    const co = MINI_OBJ[tipo]; if (!co || !Array.isArray(pts)) continue;
    for (const pt of pts) mix(pt[0], pt[1], co, co[3]);
  }
  for (const q of cenario ?? []) {
    const co = MINI_OBJ[q.p]; if (!co) continue;
    mix(q.x, q.y, co, co[3]);
    if (LARGAS.has(q.p)) mix(q.x + 1, q.y, co, co[3]);
  }
  g.putImageData(im, 0, 0);

  for (const k of casas) {
    const p = (k.obra && OBRA_CORES[k.obra]) || TELHADOS[k.cor % 3], h = Math.max(1, k.a - 1);
    if (k.obra === 'capela') {
      Rs(g, [[k.x, k.y + 1, k.l, k.a - 2, p[1]], [k.x, k.y + k.a - 1, k.l, 1, '#e6dccf'], [k.x + 1, k.y - 1, 2, k.a, p[0]], [k.x + 1, k.y + k.a - 1, 2, 1, p[2]]]);
    } else if (k.obra === 'moinho') {
      Rs(g, [[k.x + 1, k.y - 1, 2, 1, p[1]], [k.x + 1, k.y, 2, k.a, '#e6dccf'], [k.x, k.y + k.a - 1, k.l, 1, p[2]], [k.x, k.y - 1, 1, 1, CL], [k.x + 3, k.y - 1, 1, 1, CL]]);
    } else if (k.obra === 'casa_pescador') {
      Rs(g, [[k.x, k.y, k.l, h, p[1]], [k.x, k.y + h, k.l, 1, '#6d929f']]);
    } else {
      Rs(g, [[k.x, k.y, k.l, h, p[1]], [k.x, k.y, k.l, 1, p[0]], [k.x, k.y + h, k.l, 1, p[2]]]);
      if (k.obra === 'ferraria') R(g, k.x + k.l - 2, k.y + h, 1, 1, '#ffb03c');
    }
  }
  return c;
}

// ---------- sprites pixel-art em escala 1:4 com contorno #2a1b33 ----------
const SP_PAL = {
  o: TI, w: '#fff6e0', s: '#f0dcb8', S: '#cfb48c', k: '#a58a72',
  a: '#e8bd7c', t: '#c98a4e', b: '#9a6238', B: '#6e4128',
  m: '#8d7a86', M: '#5f4d5e',
  L: '#c9c3cf', l: '#aaa3b2', g: '#8b8494', G: '#645d73',
  h: '#ffe08a', y: '#f2b63d', Y: '#b97a26', n: '#f08a3c',
  r: '#d9553f', R: '#a33a35',
  f: '#6fa866', F: '#467f5a', D: '#2f5d52',
  1: '#a9c45c', 2: '#7d9f45', 3: '#55783c', 4: '#3b5a38',
  5: '#ffc9d3', 6: '#f08fae', 7: '#c45d8c', 8: '#873f6f',
  j: '#8aa36a', J: '#566b4c',
  i: '#f6fafc', I: '#cddbe6', K: '#a3b7c6', C: '#5f8794',
  p: '#ffd36b', c: '#ec8a48', q: '#c4503e', Q: '#86333f',
  x: '#dcd0ff', X: '#a996f0', z: '#7a66d8', Z: '#4f3f9c',
  v: '#7a5bb0', V: '#573f86', e: '#7fe0c0',
  u: '#5ba9bd', U: '#3f86a3',
};

const cacheSp = new Map();
function criarSp(chave, linhas, extra = {}, contornar = true) {
  let c = cacheSp.get(chave); if (c) return c;
  const pal = { ...SP_PAL, ...extra }, ls = linhas.split('/'), w0 = Math.max(...ls.map(l => l.length)), h0 = ls.length;
  const pad = contornar ? 1 : 0, W = w0 + pad * 2, H = h0 + pad * 2;
  const m = Array.from({ length: H }, () => Array(W).fill(null));
  for (let y = 0; y < h0; y++) for (let x = 0; x < ls[y].length; x++) {
    const ch = ls[y][x]; if (ch !== '.' && ch !== ' ' && pal[ch]) m[y + pad][x + pad] = pal[ch];
  }
  c = cv(W, H); const g = c.getContext('2d');
  for (let y = 0; y < H; y++) for (let x = 0; x < W; x++) {
    if (m[y][x]) R(g, x, y, 1, 1, m[y][x]);
    else if (contornar && (m[y - 1]?.[x] || m[y + 1]?.[x] || m[y]?.[x - 1] || m[y]?.[x + 1])) R(g, x, y, 1, 1, TI);
  }
  cacheSp.set(chave, c);
  return c;
}

const MINERIO_LIN = '.l1l./l1g2G/g2g1G/GGGGG';
const PLANTA_LIN = '.12./2fF1/.FF.';
const SP_DEF = {
  // 14 recursos reais
  pinheiro: ['...f.../..fFf../.fFFDF./..fFD../.fFFDF./fFFFDFD/..fFD../.fFFDF./FFFDDFD/...b...'],
  arvore_cedro: ['...i.../..iIi../.iIIKI./..iIK../.iIIKC./iIIIKCK/..iIK../.iIIKC./IIIKCCK/...s...'],
  carvalho: ['..112../.11223./1122334/1223344/.23344./..tbB../..bBB../..bBB..', { 1: '#a9b84c', 2: '#748f3e', 3: '#4d6a38' }],
  arvore_aroeira: ['..112../.1r223./11223r4/122r344/.23344./..tbB../..bBB../..bBB..', { 1: '#5f9a78', 2: '#3f6f66', 3: '#2c4a52', 4: '#243a42', r: '#e58a86' }],
  arvore_brasa: ['..pcc../.ccpcq./ccqqqQQ/cpqqQQQ/.qqQQQ./..bBB../..bBB../..BBB..'],
  arvore_sino: ['..pyy../.yypvq./yvqqvQQ/ypvvQQQ/.vvQQQ./..bBB../..bBB../..BBB..', { p: '#ffe49c', y: '#e4a448', v: '#9e528c', q: '#6b3868', Q: '#472852', b: '#5c4166', B: '#3d2a4a' }],
  cobre: [MINERIO_LIN, { 1: '#ee9a62', 2: '#b8623c' }],
  ferro: [MINERIO_LIN, { 1: '#e6cbb8', 2: '#b08a78' }],
  hulha: [MINERIO_LIN, { 1: '#4c5f8f', 2: '#2d3752', L: '#645d73', l: '#4c4658', g: '#332c3d', G: '#1f1826' }],
  prata_lua: [MINERIO_LIN, { 1: '#dff4fc', 2: '#86c2e2' }],
  estelita: ['..x../.lXl./lXgzG/gzgXG/GGGGG'],
  ecolita: ['..y../.lXl./lXgzG/gzgYG/GGGGG', { y: '#ffe49c', Y: '#f2a83b', X: '#de9ef8', z: '#8640b8', l: '#6d5377', g: '#544162', G: '#3b2b4a' }],
  arnica: [PLANTA_LIN, { 1: '#ffe08a', 2: '#f0743c', f: '#7cc46a', F: '#4d9457' }],
  erva_sol: [PLANTA_LIN, { 1: '#f7cf4e', 2: '#e07a35', f: '#7cc46a', F: '#4d9457' }],
  flor_noturna: [PLANTA_LIN, { 1: '#f3e6a2', 2: '#a98bee', f: '#7cc46a', F: '#4d9457' }],
  lirio: [PLANTA_LIN, { 1: '#fff6e0', 2: '#ff9db0', f: '#7cc46a', F: '#4d9457' }],
  flor_eco: [PLANTA_LIN, { 1: '#ffd46c', 2: '#de9ef8', f: '#8e528c', F: '#4b2a58' }],
  // 24 peças grandes reais de cenário
  macieira: ['..112../.1r223./11223r4/1r23344/.23344./..tbB../..bBB../..bBB..'],
  ipe_rosa: ['..556../.55667./5566778/5667788/.67788./..tbB../..bBB../.6bBB5.'],
  betula: ['.hhy../hhyy2./hyy223/.yy23./..iw../..wo../..iw../..ow../..ws..'],
  salgueiro: ['..jj223../.jj2233J./jj2333JJJ/j.2tbB3.J/j.j.bB.jJ/j...bB..J/....bB.../...bBB...'],
  carvalho_anciao: ['..ff33F../.ff33FFD./ff33FFDDD/f33FFFDDD/.3FFFDDD./..ttbbB../..tbobB../..tbbbB../.tbbbbbB.'],
  arvore_seca: ['L....m./.L..m../.mL.mM./..mmM../...mM../..LmM../...mM../..mMMm.'],
  pinheiro_alto: ['...f.../..fFf../..fFD../.fFFDF./..fFD../.fFFDF./fFFFDFD/.fFFDF./fFFFDFD/FFFDDFD/...b...'],
  pinheiro_nevado: ['..i../.iIi./.fFD./.iIK./iIFKD/.iIK./iFFDD/..b..'],
  coqueiro: ['.ff.f.ff./fF.fff.FD/F..Btb..D/....tb.../...tb..../...tb..../..tb...../..tbB..../..bBB....'],
  poco: ['.rrrr./rrrRRR/t....B/t.ss.B/LLUUgG/llgggG/ggggGG'],
  monte_feno: ['..hy.../.hhyy.l/hhyyyYt/hyyyyYb/yyyyYYB/YYYYYYB'],
  barraca: ['...t.../..wsS../.wwsSS./.wosSS./wroosSR/wroosSR'],
  pedregulho: ['...ffF../..LLllg./.lLllggG/llggggGG/gGGGGGGG'],
  tronco_caido: ['atttfFtb/atbbbbBB/.BBBBBBB'],
  barco: ['a.....t./attttttb/.bbbbbbB/..BBBBB.'],
  arco_ruina: ['.LLllg../LLl..gG./Ll....G./fL....lG/Ll....gG/lg....gG/GG....GG'],
  coluna: ['LLll/.lg./.lg./.lg./.lg./.jG./LggG'],
  coluna_quebrada: ['.L../.lg./.lg./.lj./LggG'],
  estandarte: ['.ty./vvvv/veev/veev/yyyy/v..V/.tB.'],
  cristais_estelita: ['...x.../.x.X.x./.X.X.Xz/xXzXzZz/.XzZzZ./.llggG./.gGGGG.'],
  tocha: ['.r./nhn/hwh/.g./.t./.B.'],
  lampiao: ['t.../tttg/t.hw/t.yh/t.../t.../lg..'],
  juncos: ['.t../.B.t/j.jB/jjjj/jJjJ/.JJ.'],
  mastro_partido: ['..t.../tttttb/wwstss/ws.t.S/...t../..tb../.ssSS.'],
  // Peças grandes adicionais de origin/main
  carroca: ['.t..t../attttbB/tBBBBBt/.G...G.'],
  carroca_lona: ['.wwwwS./wwsSSSb/attttbB/.G...G.'],
  mula: ['.g.g./gLLLg/ggggG/.G.G.'],
  escora: ['t..t/tBBt/gBBg/GGGG'],
  escora_brotada: ['tf.t/tBBf/gBBg/GGGG'],
  lampiao_apagado: ['t../ttg/t.g/t../t../lg.'],
  tenda_couro: ['...t.../..atB../.atbBB./atbbBBB/abB.bBB'],
  tenda_lona: ['...t.../..wsS../.wwsSS./wwoSSSw/ws...Sw'],
  tenda_barco: ['..tB../.atbB./atbbBB/ab..BB'],
  tenda_ossos: ['...w.../..wsw../.wLslw./wLs.slw/wG...Gw'],
  tenda_galhos: ['...f.../..fFf../.fFFbB./fFbbBBf/fF...Ff'],
  galeria_reta: ['LLLLLL/LggggL/Lg..gL/Lg..gL/GG..GG'],
  galeria_torta: ['..tt../.tbBB./tb..BB/gB..Bg/G....G'],
  galeria_remendada: ['.LttL./tbBBgl/tb..Bg/gB..Bg/G....G'],
  galeria_torta_acesa: ['..tt../.tbBB./tb.hBB/gB..Bg/G....G'],
  galeria_remendada_acesa: ['.LttL./tbBBgl/tb.hBg/gB..Bg/G....G'],
  cerca: ['t..t/tttt/B..B'],
  cerca_aroeira: ['b..b/bbbb/B..B'],
  fachada_queimada: ['L....l./LL..ll./lg..gG./lg..gG./gGM.MG./GG...G.'],
  fachada_caida: ['...l.../..lgg../.lggG../lGg.gG./GG..GG.'],
  // 7 estruturas físicas reais
  est_fogueira: ['..r../.rnr./nhwhn/btBtb/.BBB.'],
  est_forja: ['.lgg./lgggG/grnyG/gnhyG/GGGGG'],
  est_cofre: ['bbbbb/yyyyy/bbybb/BBBBB'],
  est_bancada: ['.Lw.y./tttttb/BBBBBB/b....B'],
  est_mercado: ['rrwwrr/rrwwrr/b....b/tttttb/byrgyB/BBBBBB'],
  est_quadro: ['bbbbb/bwkwb/bwwwb/BBBBB/..b../..B..'],
  est_placa: ['.Ll./lggG/lgGG/lggG/GGGG'],
};

const CARDUME_COR = { cardume_lambari: '#dff2f4', cardume_dourado: '#f2c14d', cardume_tucunare: '#8fdc6a', cardume_lua: '#b9adf5', cardume_eco: '#ffd46c' };

function estamparSp(g, chave, cx, by, sombraL = 3) {
  const def = SP_DEF[chave]; if (!def) return;
  const sp = criarSp(chave, def[0], def[1]);
  if (sombraL > 0) R(g, mr(cx - sombraL), by - 1, sombraL * 2, 2, ra(0.3));
  g.drawImage(sp, mr(cx - sp.width / 2), by + 1 - sp.height);
}

function brilhoQuente(g, x, y, r0, a0, a1) {
  const q = g.createRadialGradient(x, y, 1, x, y, r0);
  q.addColorStop(0, a0); q.addColorStop(0.55, a1); q.addColorStop(1, 'rgba(240,138,60,0)');
  R(g, x - r0 - 2, y - r0 - 2, r0 * 2 + 4, r0 * 2 + 4, q);
}

function drCardumeMapa(g, tipo, x, y) {
  const co = CARDUME_COR[tipo] ?? '#dff2f4', bx = x * 4, by = y * 4;
  Rs(g, [[0, 2, 3, 1, '#2b607d'], [2, 0, 2, 1, '#2b607d'], [0, 1, 2, 1, co], [2, 3, 2, 1, co], [3, 1, 1, 1, '#d8f3f0']], bx, by);
}

// Micro-detalhes reais de espalharEnfeites (cenario.js)
function drEnfeiteMicro(g, nome, x, y) {
  const bx = x * 4, by = y * 4;
  if (nome === 'vitoria_regia') Rs(g, [[0, 1, 3, 2, '#2f5d52'], [1, 1, 2, 2, '#467f5a'], [1, 1, 1, 1, '#6fa866'], ...(azar(x, y, 51) > 0.72 ? [[2, 1, 1, 1, '#ffc9d3']] : [])], bx, by);
  else if (nome === 'estrela_mar') Rs(g, [[1, 1, 2, 2, '#a33a35'], [1, 1, 1, 1, '#d9553f']], bx, by);
  else if (nome === 'trilho_mina') Rs(g, [[1, 0, 1, 4, '#6e4128'], [3, 0, 1, 4, '#6e4128'], [0, 1, 4, 1, '#aaa3b2'], [0, 3, 4, 1, '#8b8494']], bx, by);
  else if (nome === 'moita_flores') Rs(g, [[1, 1, 3, 2, '#3b5a38'], [1, 1, 2, 1, '#6fa866'], [2, 1, 1, 1, azar(x, y, 53) > 0.5 ? CL : OU]], bx, by);
  else if (nome === 'cogumelos') Rs(g, [[1, 1, 2, 2, TI], [1, 1, 2, 1, '#d9553f'], [1, 2, 1, 1, '#f0dcb8']], bx, by);
  else if (nome === 'samambaia') Rs(g, [[1, 1, 3, 2, '#2f5d52'], [1, 1, 2, 1, '#6fa866']], bx, by);
  else if (nome === 'feixe_trigo' || nome === 'colmeia') Rs(g, [[1, 0, 3, 3, TI], [2, 1, 1, 2, '#f2b63d'], [1, 1, 1, 1, '#ffe08a']], bx, by);
  else if (nome === 'abobora') Rs(g, [[1, 1, 3, 3, TI], [2, 2, 1, 1, '#f08a3c']], bx, by);
  else if (nome === 'arbusto_nevado' || nome === 'boneco_neve') Rs(g, [[1, 1, 3, 3, TI], [2, 1, 1, 1, '#f6fafc'], [2, 2, 1, 1, nome === 'boneco_neve' ? '#cddbe6' : '#467f5a']], bx, by);
  else if (nome === 'barril' || nome === 'caixote' || nome === 'pilha_lenha' || nome === 'toco_machado' || nome === 'cerca_quebrada') Rs(g, [[1, 1, 3, 3, TI], [2, 2, 1, 1, '#c98a4e']], bx, by);
  else if (nome === 'saco_graos') Rs(g, [[1, 1, 3, 3, TI], [2, 2, 1, 1, '#f0dcb8']], bx, by);
  else if (nome === 'vaso_quebrado') Rs(g, [[1, 1, 3, 2, TI], [2, 1, 1, 1, '#ee9a62']], bx, by);
  else if (nome === 'lapide' || nome === 'carrinho_mina' || nome === 'ancora' || nome === 'balde' || nome === 'fogueira_apagada') Rs(g, [[1, 1, 3, 3, TI], [2, 2, 1, 1, '#aaa3b2']], bx, by);
}

// ---------- construções reais (5 OBRAS de web/construcoes.js + casas comuns) ----------
function contornarCanvas(c) {
  const W = c.width, H = c.height, g = c.getContext('2d'), im = g.getImageData(0, 0, W, H), d = im.data;
  const op = (x, y) => x >= 0 && y >= 0 && x < W && y < H && d[(y * W + x) * 4 + 3] > 0;
  const pts = [];
  for (let y = 0; y < H; y++) for (let x = 0; x < W; x++) {
    if (!op(x, y) && (op(x - 1, y) || op(x + 1, y) || op(x, y - 1) || op(x, y + 1))) pts.push([x, y]);
  }
  g.fillStyle = TI; for (const [x, y] of pts) g.fillRect(x, y, 1, 1);
  return c;
}

const cacheObra = new Map();
function spriteObra(nome) {
  let c = cacheObra.get(nome); if (c) return c;
  if (nome === 'taverna') { // 20×20 (chão 5×4 = 20×16, sobe 4px)
    c = cv(20, 20); const g = c.getContext('2d');
    Rs(g, [
      [15, 1, 2, 4, '#978fa1'], [15, 1, 2, 1, '#b7b0bf'], // chaminé
      [2, 4, 16, 6, '#96383c'], [1, 5, 18, 5, '#96383c'], [2, 4, 16, 2, '#c9573f'], [1, 9, 18, 1, '#6b2836'], // telhado
      [8, 4, 4, 2, '#c9573f'], [7, 6, 6, 4, '#efdcb4'], [7, 6, 1, 4, '#8a5a3a'], [12, 6, 1, 4, '#8a5a3a'], [9, 7, 2, 2, '#ffd98a'], // água-furtada
      [1, 10, 18, 4, '#efdcb4'], [1, 10, 18, 1, '#cbb084'], [1, 13, 18, 1, '#8a5a3a'], // 2º andar
      [1, 10, 1, 4, '#8a5a3a'], [6, 10, 1, 4, '#8a5a3a'], [13, 10, 1, 4, '#8a5a3a'], [18, 10, 1, 4, '#8a5a3a'],
      [3, 11, 2, 2, '#ffd98a'], [9, 11, 2, 2, '#ffd98a'], [15, 11, 2, 2, '#ffd98a'],
      [2, 14, 16, 5, '#efdcb4'], [2, 17, 16, 2, '#736b80'], [2, 14, 1, 4, '#8a5a3a'], [17, 14, 1, 4, '#8a5a3a'], // térreo
      [9, 15, 2, 4, '#7c4a30'], [5, 15, 2, 2, '#ffd98a'], [13, 15, 2, 2, '#ffd98a'],
      [2, 16, 2, 3, '#c98a4e'], [2, 17, 2, 1, '#6e4128'], [17, 15, 2, 2, '#f2b63d'], // barris e placa
    ]);
    contornarCanvas(c);
  } else if (nome === 'ferraria') { // 20×20 (chão 5×4 = 20×16, sobe 4px)
    c = cv(20, 20); const g = c.getContext('2d');
    Rs(g, [
      [9, 1, 4, 8, '#978fa1'], [9, 1, 4, 1, '#b7b0bf'], [10, 1, 2, 1, '#e8602c'], [10, 1, 1, 1, '#ffe9a0'], // chaminé acesa
      [2, 5, 16, 6, '#575169'], [1, 6, 18, 5, '#575169'], [2, 5, 16, 2, '#76708a'], [1, 10, 18, 1, '#3d374d'], // ardósia
      [9, 2, 4, 7, '#978fa1'], [11, 2, 2, 7, '#736b80'], [10, 1, 2, 1, '#ffb03c'],
      [3, 9, 3, 3, '#c98a4e'], [4, 10, 1, 1, '#c9c3cf'], // placa martelo
      [2, 11, 16, 8, '#978fa1'], [2, 11, 16, 1, '#544c62'], [2, 17, 6, 2, '#736b80'],
      [3, 14, 3, 5, '#7c4a30'], // porta
      [8, 12, 10, 7, '#3b2433'], [8, 12, 10, 1, '#8a5a3a'], [8, 12, 1, 7, '#8a5a3a'], [17, 12, 1, 7, '#8a5a3a'], [8, 18, 10, 1, '#544c62'], // oficina aberta
      [9, 13, 5, 5, '#736b80'], [10, 15, 3, 3, '#e8602c'], [10, 16, 2, 2, '#ffb03c'], [11, 16, 1, 1, '#ffe9a0'], // fornalha
      [14, 16, 3, 1, '#c9c3cf'], [15, 17, 2, 1, '#9a6238'], // bigorna
    ]);
    contornarCanvas(c);
  } else if (nome === 'capela') { // 16×24 (chão 4×4 = 16×16, sobe 8px)
    c = cv(16, 24); const g = c.getContext('2d');
    Rs(g, [
      [7, 1, 2, 2, '#7fe0c0'], [7, 1, 1, 1, CL], // gema do Eco
      [7, 3, 2, 2, '#8f7be8'], [6, 5, 4, 2, '#6553b8'], [5, 7, 6, 1, '#453886'], // agulha
      [1, 12, 14, 5, '#6553b8'], [2, 11, 12, 2, '#8f7be8'], [1, 16, 14, 1, '#453886'], // telhado da nave
      [2, 17, 12, 6, '#fff8ea'], [2, 17, 12, 1, '#c4b7b4'], [2, 21, 12, 2, '#978fa1'], // nave
      [3, 18, 2, 3, '#453886'], [3, 18, 1, 2, '#7fe0c0'], [4, 19, 1, 2, '#dcd0ff'], // vitral esq
      [11, 18, 2, 3, '#453886'], [11, 18, 1, 2, '#ffd98a'], [12, 19, 1, 2, '#7fe0c0'], // vitral dir
      [5, 8, 6, 15, '#fff8ea'], [9, 8, 2, 15, '#e6dccf'], [5, 21, 6, 2, '#978fa1'], // torre
      [6, 9, 4, 3, '#3b2433'], [7, 9, 2, 2, '#f2b63d'], [7, 10, 1, 1, '#ffe08a'], // sino
      [6, 13, 4, 3, '#453886'], [7, 13, 2, 3, '#7fe0c0'], [6, 14, 4, 1, '#dcd0ff'], // rosácea do Eco
      [7, 18, 2, 5, '#7c4a30'], [8, 18, 1, 5, '#5b3424'], // porta
    ]);
    contornarCanvas(c);
  } else if (nome === 'moinho') { // 16×24 (chão 4×3 = 16×12, sobe 12px)
    c = cv(16, 24); const g = c.getContext('2d');
    Rs(g, [
      [6, 5, 4, 2, '#a8713f'], [5, 7, 6, 2, '#855530'], [4, 9, 8, 1, '#5b3424'], // cúpula
      [4, 10, 8, 13, '#fff8ea'], [9, 10, 3, 13, '#e6dccf'], [11, 10, 1, 13, '#c4b7b4'], // torre redonda
      [3, 17, 10, 6, '#fff8ea'], [10, 17, 3, 6, '#e6dccf'], [3, 20, 10, 3, '#978fa1'],
      [7, 12, 2, 2, '#ffd98a'], [2, 15, 12, 1, '#a8713f'], [2, 16, 12, 1, '#5b3424'], // janela e varanda
      [7, 19, 2, 4, '#7c4a30'], [2, 21, 2, 2, '#b7b0bf'], [12, 21, 2, 2, '#f0dcb8'], // porta, mó e saco
    ]);
    // 4 pás diagonais paradas
    for (let k = 1; k <= 6; k++) {
      Rs(g, [[7 - k, 8 - k, 1, 1, '#855530'], [8 + k, 8 - k, 1, 1, '#855530'], [7 - k, 9 + k, 1, 1, '#855530'], [8 + k, 9 + k, 1, 1, '#855530']]);
      if (k >= 2) Rs(g, [[8 - k, 8 - k, 1, 1, CL], [8 + k, 9 - k, 1, 1, CL], [7 - k, 8 + k, 1, 1, '#f0dcb8'], [7 + k, 9 + k, 1, 1, '#f0dcb8']]);
    }
    Rs(g, [[7, 8, 2, 2, '#f2b63d']]);
    contornarCanvas(c);
  } else if (nome === 'casa_pescador') { // 16×16 (chão 4×3 = 16×12, sobe 4px)
    c = cv(16, 16); const g = c.getContext('2d');
    Rs(g, [
      [3, 1, 10, 2, '#e8c874'], [2, 3, 12, 2, '#e8c874'], [1, 5, 14, 3, '#c99f4c'], [1, 7, 14, 1, '#8f6a35'], // palha
      [2, 8, 2, 1, '#c99f4c'], [6, 8, 3, 1, '#c99f4c'], [11, 8, 3, 1, '#c99f4c'],
      [2, 9, 12, 6, '#6d929f'], [2, 9, 12, 1, '#4e7080'], [4, 10, 1, 5, '#8fb3bd'], [9, 10, 1, 5, '#8fb3bd'], // tábua pintada
      [3, 11, 2, 2, '#ffd98a'], [7, 11, 2, 4, '#7c4a30'], // escotilha e porta
      [10, 10, 3, 3, '#f0dcb8'], [11, 11, 1, 1, '#6d929f'], [10, 12, 1, 1, '#d9553f'], [12, 12, 1, 1, '#d9553f'], // rede e boias
      [12, 13, 2, 2, '#c98a4e'],
    ]);
    contornarCanvas(c);
  } else if (nome === 'torre') { // 16×24
    c = cv(16, 24); const g = c.getContext('2d');
    Rs(g, [
      [6, 1, 4, 2, '#cf5f49'], [4, 3, 8, 2, '#a7443f'], [3, 5, 10, 2, '#7d3138'],
      [3, 7, 10, 16, '#978fa1'], [9, 7, 4, 16, '#736b80'], [3, 7, 10, 1, '#544c62'],
      [4, 9, 2, 2, '#ffd98a'], [10, 9, 2, 2, '#ffd98a'], [7, 14, 2, 3, '#3b2433'], [7, 19, 2, 4, '#7c4a30'],
    ]);
    contornarCanvas(c);
  } else if (nome === 'casa_aberta') { // 16×18
    c = cv(16, 18); const g = c.getContext('2d');
    Rs(g, [
      [2, 2, 12, 2, '#c98a4e'], [1, 4, 14, 4, '#9a6238'], [1, 7, 14, 1, '#6e4128'],
      [2, 8, 12, 9, '#efdcb4'], [2, 8, 12, 1, '#cbb084'], [2, 15, 12, 2, '#736b80'],
      [6, 11, 4, 6, '#3b2433'], [7, 12, 2, 3, '#ffd98a'],
    ]);
    contornarCanvas(c);
  } else if (nome === 'boca_mina') { // 16×18
    c = cv(16, 18); const g = c.getContext('2d');
    Rs(g, [
      [2, 2, 12, 15, '#81778a'], [1, 5, 14, 12, '#6f6579'], [3, 2, 10, 2, '#968c9c'],
      [4, 7, 8, 10, '#2a1b33'], [4, 7, 1, 10, '#9a6238'], [11, 7, 1, 10, '#9a6238'], [4, 7, 8, 1, '#9a6238'],
      [6, 13, 4, 4, '#aaa3b2'], [5, 8, 2, 2, '#ffb03c'],
    ]);
    contornarCanvas(c);
  } else if (nome === 'galpao') { // 16×16
    c = cv(16, 16); const g = c.getContext('2d');
    Rs(g, [
      [1, 2, 14, 2, '#b98a56'], [1, 4, 14, 3, '#8d5c39'], [1, 6, 14, 1, '#6e4128'],
      [2, 7, 12, 8, '#cb9c62'], [2, 13, 12, 2, '#6e4128'], [5, 9, 6, 6, '#3b2433'],
    ]);
    contornarCanvas(c);
  } else if (nome === 'estalagem') { // 24×18
    c = cv(24, 18); const g = c.getContext('2d');
    Rs(g, [
      [2, 1, 20, 2, '#cf5f49'], [1, 3, 22, 4, '#96383c'], [1, 6, 22, 1, '#6b2836'],
      [2, 7, 20, 10, '#efdcb4'], [2, 7, 20, 1, '#cbb084'], [2, 15, 20, 2, '#736b80'],
      [4, 9, 2, 2, '#ffd98a'], [9, 9, 2, 2, '#ffd98a'], [14, 9, 2, 2, '#ffd98a'], [19, 9, 2, 2, '#ffd98a'],
      [11, 12, 3, 5, '#7c4a30'], [6, 12, 2, 2, '#ffd98a'], [16, 12, 2, 2, '#ffd98a'],
    ]);
    contornarCanvas(c);
  }
  cacheObra.set(nome, c);
  return c;
}

function drCasaComum(g, c) {
  const x = c.x * 4, y = c.y * 4 - 2, w = c.l * 4, h = c.a * 4 + 2, [t1, t2, t3] = TELHADOS[c.cor % 3], th = h - 5;
  R(g, x + 2, y + 3, w, h, ra(0.32));
  R(g, x - 1, y - 1, w + 2, h + 2, TI);
  // Chaminé pequena no topo direito
  Rs(g, [[w - 5, -2, 4, 3, TI], [w - 4, -1, 2, 2, '#a49aa8'], [w - 4, -1, 2, 1, '#c9c0c9']], x, y);
  // Telhado em fiadas
  R(g, x, y, w, th, t2);
  R(g, x, y, w, 2, t1);
  for (let py = 3; py < th - 1; py += 2) R(g, x, y + py, w, 1, py % 4 === 3 ? t3 : t1);
  R(g, x, y + th - 1, w, 1, t3);
  R(g, x, y + th, w, 1, TI);
  // Fachada sul com reboco, vigas, porta e janelas acesas
  const fy = y + th + 1;
  Rs(g, [
    [0, 0, w, 4, '#efdcb4'], [0, 0, w, 1, '#cbb084'], [0, 0, 1, 4, '#8a5a3a'], [w - 1, 0, 1, 4, '#8a5a3a'],
    [(w >> 1) - 1, 1, 2, 3, '#7c4a30'],
    [2, 1, 2, 2, '#ffd98a'], [w - 4, 1, 2, 2, '#ffd98a'],
  ], x, fy);
}

function drCasa(g, c) {
  if (c.obra && OBRAS[c.obra]) {
    const sp = spriteObra(c.obra);
    if (sp) {
      const bx = c.x * 4 + ((c.l * 4 - sp.width) >> 1), by = (c.y + c.a) * 4 - sp.height;
      if (c.obra === 'ferraria') brilhoQuente(g, bx + 11, by + 15, 11, 'rgba(255,210,122,.34)', 'rgba(240,138,60,.14)');
      R(g, c.x * 4 + 2, (c.y + c.a) * 4 - 3, c.l * 4 - 2, 4, ra(0.32));
      g.drawImage(sp, bx, by);
      return;
    }
  }
  drCasaComum(g, c);
}

function drRosa(g, x, y) {
  A(g, x, y, 18, 'rgba(42,27,51,.8)'); A(g, x, y, 18, TI, 3); A(g, x, y, 16, LT, 1.5); A(g, x, y, 12, '#5ba9bd', 1);
  for (const [a, b] of [[1, -1], [1, 1], [-1, 1], [-1, -1]]) {
    P(g, [x, y, x + a * 9, y + b * 9, x + b * 3, y - a * 3], '#9a6238');
    P(g, [x, y, x + a * 9, y + b * 9, x - b * 3, y + a * 3], '#6e4128');
  }
  for (const [a, b, l, z, s] of [[0, -1, 14, CL, LT], [1, 0, 11, OU, '#9a6238'], [0, 1, 11, '#e8bd7c', '#6e4128'], [-1, 0, 11, OU, '#9a6238']]) {
    const p = -b * 4, q = a * 4;
    g.strokeStyle = TI; g.lineWidth = 2; g.lineJoin = 'round';
    g.beginPath(); g.moveTo(x + p, y + q); g.lineTo(x + a * l, y + b * l); g.lineTo(x - p, y - q); g.closePath(); g.stroke();
    P(g, [x, y, x + a * l, y + b * l, x + p, y + q], z);
    P(g, [x, y, x + a * l, y + b * l, x - p, y - q], s);
  }
  Rs(g, [[-2, -2, 4, 4, TI], [-1, -1, 2, 2, OU]], x, y);
  T0(g, 'center', 'middle');
  for (const [s, a, b, co, z] of [['N', 0, -23, OU, 12], ['S', 0, 24, CL, 11], ['L', 24, 0, CL, 11], ['O', -24, 0, CL, 11]]) T2(g, s, x + a, y + b, F(z), co, 3.5);
  g.textBaseline = 'alphabetic';
}

// ---------- mapa base (4px/casa) ----------
export function renderizarMapaBase(chao, n, casas = [], estruturas = [], lugares = [], op = {}) {
  const { cenario = [], ondeRecursos = {}, moldura = true, rosa = true } = op;
  const ch = chaoSobObras(chao, n, casas);
  const W = n * 4, c = cv(W, W), g = c.getContext('2d'), im = g.createImageData(W, W), d = im.data;
  g.imageSmoothingEnabled = false;
  const em = (x, y) => (x < 0 || y < 0 || x >= n || y >= n ? 4 : ch[y * n + x]);

  // 1) Tipo de terreno amostrado pixel a pixel com a mesma deformação orgânica de pintarBloco (web/pintura.js)
  const T640 = new Uint8Array(W * W);
  for (let py = 0; py < W; py++) for (let px = 0; px < W; px++) {
    const X = px * 4 + 2, Y = py * 4 + 2, tx = px >> 2, ty = py >> 2;
    let t = em(tx, ty);
    if (!duro(t)) {
      const q = em(
        Math.floor((X + (ruido(X / 5, Y / 5, 1) - 0.5) * 11) / 16),
        Math.floor((Y + (ruido(X / 5, Y / 5, 2) - 0.5) * 11) / 16),
      );
      if (!duro(q)) t = q;
    }
    if (t === 11) t = 0;
    T640[py * W + px] = t;
  }
  const tPx = (x, y) => (x < 0 || y < 0 || x >= W || y >= W ? 4 : T640[y * W + x]);
  const da = distAgua(ch, n);

const OFF_RASO = [[2, 0], [-2, 0], [0, 2], [0, -3], [3, 0], [-3, 0], [0, 3]];

  // 2) Pintura fiel dos 14 tipos reais da paleta CHAO
  for (let py = 0; py < W; py++) for (let px = 0; px < W; px++) {
    const idx = py * W + px, p = idx * 4, t = T640[idx];
    const X = px * 4 + 2, Y = py * 4 + 2, tx = px >> 2, ty = py >> 2, sx = px & 3, sy = py & 3;
    const mancha = ruido(X / 22, Y / 22, 5), grao = azar(X, Y, 7);
    const pontilha = ((px + py) & 1) * 0.045, k = mancha + pontilha > 0.66 ? 2 : mancha - pontilha < 0.3 ? 0 : 1;
    const mescla = k === 1 ? 0 : t === 4 ? 0.6 : 0.52, pal = CHAO[t] ?? CHAO[0];
    let r = pal[1][0] + (pal[k][0] - pal[1][0]) * mescla;
    let v = pal[1][1] + (pal[k][1] - pal[1][1]) * mescla;
    let b = pal[1][2] + (pal[k][2] - pal[1][2]) * mescla;
    let luz = grao > 0.98 ? 9 : grao < 0.02 ? -9 : 0;

    if (t === 4) { // Água em camadas de profundidade + espuma + tom jade no Brejo
      if (tPx(px - 1, py) !== 4 || tPx(px + 1, py) !== 4 || tPx(px, py - 1) !== 4 || tPx(px, py + 1) !== 4) {
        d[p] = TR[0]; d[p + 1] = TR[1]; d[p + 2] = TR[2]; d[p + 3] = 255; continue;
      }
      const dB = mh(tx - 80, ty - 128), wB = dB < 26 ? mm((26 - dB) / 10, 0, 1) : 0;
      let raso = 0;
      for (let oi = 0; oi < OFF_RASO.length; oi++) if (tPx(px + OFF_RASO[oi][0], py + OFF_RASO[oi][1]) !== 4) raso++;
      if (raso) [r, v, b] = raso > 2 || grao > 0.58 ? [186, 228, 232] : [92, 180, 194];
      else {
        const dA = da[ty * n + tx];
        [r, v, b] = dA <= 2 ? [60, 134, 164] : dA <= 4 ? [42, 92, 132] : [34, 68, 108];
      }
      if (wB > 0) {
        const [br, bv, bb] = raso ? [116, 164, 140] : [48, 86, 84];
        r = r * (1 - wB) + br * wB; v = v * (1 - wB) + bv * wB; b = b * (1 - wB) + bb * wB;
      }
      if (tPx(px, py - 2) !== 4) { r *= 0.76; v *= 0.74; b *= 0.85; }
    } else if (t === 2) { // Terra: leve debrum para estradas/trilhas nítidas
      const bdr = [tPx(px - 1, py), tPx(px + 1, py), tPx(px, py - 1), tPx(px, py + 1)].some(q => q !== 2 && q !== 10 && q !== 12 && q !== 4);
      if (bdr) { [r, v, b] = CHAO[2][0]; luz -= 8; }
    } else if (t === 10) { // Praça: lajotas
      const f = ty * 2 + (sy >> 1), dx = (px + (f & 1) * 2) % 4, dy = py & 1;
      if (dx === 0 || dy === 0) luz = -16; else luz = 7;
      luz += (azar((px + (f & 1) * 2) >> 2, py >> 1, 17) - 0.5) * 14;
    } else if (t === 12) { // Tábua: pontes reais com ripas e borda #2a1b33 sobre água/brejo
      const ag = q => q === 4 || q === 9;
      const naAgua = (ag(em(tx, ty - 1)) && sy === 0) || (ag(em(tx, ty + 1)) && sy === 3) || (ag(em(tx - 1, ty)) && sx === 0) || (ag(em(tx + 1, ty)) && sx === 3);
      if (naAgua) { d[p] = TR[0]; d[p + 1] = TR[1]; d[p + 2] = TR[2]; d[p + 3] = 255; continue; }
      if (sx % 2 === 0) luz -= 18;
    } else if (t === 7) { // Ruína: juntas suaves de lajes antigas
      if ((sx === 0 || sy === 0) && grao > 0.42) luz -= 12;
    } else if (t === 14) { // Fenda: basalto obsidiana mais calmo com veios violeta/âmbar contidos
      const dSino = mh(tx - 165, ty - 161.5), calma = mm((dSino - 3.5) / 9, 0.25, 1);
      const veio = Math.abs(ruido(X / 15 + 7, Y / 15 - 3, 23) - 0.5);
      if (veio < 0.015 && dSino > 5) { const w = 0.5 * calma; r = r * (1 - w) + 186 * w; v = v * (1 - w) + 132 * w; b = b * (1 - w) + 92 * w; }
      else if (veio < 0.036) { const w = 0.45 * calma; r = r * (1 - w) + 116 * w; v = v * (1 - w) + 76 * w; b = b * (1 - w) + 152 * w; }
    } else if (t === 6 || t === 8) { // Penhasco com topo por bioma e Muro: face sul escura + contorno #2a1b33
      const bN = em(tx, ty - 1) !== t, bS = em(tx, ty + 1) !== t, bO = em(tx - 1, ty) !== t, bL = em(tx + 1, ty) !== t;
      if ((bS && sy === 3) || (bN && sy === 0) || (bO && sx === 0) || (bL && sx === 3)) {
        d[p] = TR[0]; d[p + 1] = TR[1]; d[p + 2] = TR[2]; d[p + 3] = 255; continue;
      }
      if (bS && sy === 2) {
        [r, v, b] = pal[0];
        luz = -20 + (ruido(X / 4, Y / 8, 19) - 0.5) * 18;
        if (t === 8 && ((px + ty * 2) % 3 === 0)) luz -= 14;
      } else {
        if (t === 6) {
          const neveZ = (tx < 78 && ty < 44) || (tx > 110 && tx < 144 && ty > 168);
          const fendaZ = tx > 142 && ty > 136;
          const ruinaZ = tx > 116 && ty > 95 && !fendaZ && !neveZ;
          const rochaZ = tx > 68 && tx < 138 && ty < 60;
          [r, v, b] = neveZ ? [220, 232, 242] : fendaZ ? [86, 66, 104] : ruinaZ ? [116, 104, 108] : rochaZ ? [136, 128, 144] : [106, 140, 88];
        } else if (bS && sy === 1) {
          [r, v, b] = pal[2];
        }
        if (bS && sy === 1) luz = bN ? 12 : 18;
        else if (bN && sy === 1) luz += 12;
        if (t === 8 && (sy === 2 || (px + sy * 2) % 4 === 0)) luz -= 10;
      }
    }

    // Sombra projetada sul e leste de Penhasco (6) e Muro (8)
    if (t !== 6 && t !== 8 && t !== 4) {
      const sN = em(tx, ty - 1) === 6 || em(tx, ty - 1) === 8;
      const sO = em(tx - 1, ty) === 6 || em(tx - 1, ty) === 8;
      const a = Math.max(sN && sy < 3 ? (sy === 0 ? 0.36 : sy === 1 ? 0.22 : 0.1) : 0, sO && sx < 2 ? (sx === 0 ? 0.25 : 0.12) : 0);
      if (a) { r = r * (1 - a) + TR[0] * a; v = v * (1 - a) + TR[1] * a; b = b * (1 - a) + TR[2] * a; }
    }

    d[p] = clampByte(r + luz); d[p + 1] = clampByte(v + luz); d[p + 2] = clampByte(b + luz); d[p + 3] = 255;
  }

  // Brilhos esparsos na água aberta e micro-grãos sutis compatíveis com DETALHES de pintura.js
  const sp = (x, y, co) => { if (x < 0 || y < 0 || x >= W || y >= W) return; const p = (y * W + x) * 4; d[p] = co[0]; d[p + 1] = co[1]; d[p + 2] = co[2]; d[p + 3] = 255; };
  for (let ty = 1; ty < n - 1; ty++) for (let tx = 1; tx < n - 1; tx++) {
    const i = ty * n + tx, t = ch[i];
    if (t === 4 && da[i] >= 2 && azar(tx, ty, 29) > 0.85) {
      const ox = tx * 4 + (azar(tx, ty, 22) > 0.5 ? 1 : 0), oy = ty * 4 + 2;
      sp(ox, oy, [216, 243, 240]); sp(ox + 1, oy, [216, 243, 240]);
    } else if ((t === 0 || t === 1 || t === 9) && azar(tx, ty, 31) < 0.14 && em(tx + 1, ty) === t && em(tx - 1, ty) === t && em(tx, ty + 1) === t && em(tx, ty - 1) === t) {
      const q = azar(tx, ty, 32), ox = tx * 4 + ((azar(tx, ty, 33) * 3) | 0), oy = ty * 4 + ((azar(tx, ty, 34) * 3) | 0);
      sp(ox, oy, t === 0 ? (q > 0.82 ? [255, 246, 224] : q > 0.68 ? [243, 167, 160] : [116, 162, 77]) : t === 1 ? [71, 122, 78] : [138, 163, 106]);
    }
  }
  g.putImageData(im, 0, 0);

  // 3) Enfeites pequenos reais de espalharEnfeites (cenario.js) e cardumes na água
  const comRecurso = new Set();
  for (const pts of Object.values(ondeRecursos ?? {})) if (Array.isArray(pts)) for (const pt of pts) comRecurso.add(pt[1] * n + pt[0]);
  const enfeites = lugares.length ? espalharEnfeites({ lado: n, lugares, estruturas, cenario }, chao, azar) : new Map();

  for (const [k, nome] of enfeites) {
    if (comRecurso.has(k)) continue;
    if (nome === 'vitoria_regia' || nome === 'estrela_mar' || nome === 'trilho_mina') drEnfeiteMicro(g, nome, k % n, (k / n) | 0);
  }
  for (const [tipo, pts] of Object.entries(ondeRecursos ?? {})) {
    if (!tipo.startsWith('cardume') || !Array.isArray(pts)) continue;
    for (const pt of pts) drCardumeMapa(g, tipo, pt[0], pt[1]);
  }

  // 4) Objetos verticais 100% reais ordenados por Y (profundidade 2.5D idêntica ao jogo)
  const cena = [];
  for (const [k, nome] of enfeites) {
    if (comRecurso.has(k) || nome === 'vitoria_regia' || nome === 'estrela_mar' || nome === 'trilho_mina') continue;
    const x = k % n, y = (k / n) | 0;
    cena.push({ z: y - 0.5, x, f: () => drEnfeiteMicro(g, nome, x, y) });
  }
  for (const [tipo, pts] of Object.entries(ondeRecursos ?? {})) {
    if (tipo.startsWith('cardume') || !SP_DEF[tipo] || !Array.isArray(pts)) continue;
    const sL = /pinheiro|carvalho|arvore/.test(tipo) ? 3 : 2;
    for (const pt of pts) {
      const x = pt[0], y = pt[1];
      cena.push({ z: y, x, f: () => estamparSp(g, tipo, x * 4 + 2, y * 4 + 3, sL) });
    }
  }
  for (const q of cenario ?? []) {
    if (!SP_DEF[q.p]) continue;
    const larga = LARGAS.has(q.p), cx = q.x * 4 + (larga ? 4 : 2), by = q.y * 4 + 3;
    cena.push({
      z: q.y, x: q.x, f: () => {
        if (q.p === 'tocha' || q.p === 'lampiao') brilhoQuente(g, cx, by - 4, 8, 'rgba(255,210,122,.28)', 'rgba(240,138,60,.1)');
        estamparSp(g, q.p, cx, by, larga ? 4 : 3);
      },
    });
  }
  for (const s of estruturas ?? []) {
    const chave = 'est_' + s.tipo; if (!SP_DEF[chave]) continue;
    const cx = s.x * 4 + 2, by = s.y * 4 + 3;
    cena.push({
      z: s.y, x: s.x, f: () => {
        if (s.tipo === 'fogueira') brilhoQuente(g, cx, by - 2, 16, 'rgba(255,210,122,.46)', 'rgba(240,138,60,.18)');
        else if (s.tipo === 'forja') brilhoQuente(g, cx, by - 2, 10, 'rgba(255,190,110,.3)', 'rgba(240,138,60,.12)');
        estamparSp(g, chave, cx, by, 3);
      },
    });
  }
  for (const k of casas ?? []) cena.push({ z: k.y + k.a - 0.6, x: k.x, f: () => drCasa(g, k) });

  cena.sort((a, b) => a.z - b.z || a.x - b.x);
  for (const item of cena) item.f();

  return estamparDecoracaoMapa(c, { moldura, rosa });
}

function estamparDecoracaoMapa(c, { moldura = true, rosa = true } = {}) {
  const g = c.getContext('2d'), W = c.width;
  if (moldura) {
    g.strokeStyle = TI; g.lineWidth = 4; g.strokeRect(2, 2, W - 4, W - 4);
    g.strokeStyle = LT; g.lineWidth = 2; g.strokeRect(5, 5, W - 10, W - 10);
    g.strokeStyle = TI; g.lineWidth = 1; g.strokeRect(6.5, 6.5, W - 13, W - 13);
    for (const [x, y, a, b] of [[6, 6, 1, 1], [W - 6, 6, -1, 1], [6, W - 6, 1, -1], [W - 6, W - 6, -1, -1]]) {
      Rs(g, [
        [Math.min(x, x + a * 12), Math.min(y, y + b * 3), 12, 3, TI],
        [Math.min(x, x + a * 3), Math.min(y, y + b * 12), 3, 12, TI],
        [Math.min(x, x + a * 10), Math.min(y, y + b * 1), 10, 1, LT],
        [Math.min(x, x + a * 1), Math.min(y, y + b * 10), 1, 10, LT],
        [x + (a > 0 ? 1 : -3), y + (b > 0 ? 1 : -3), 2, 2, OU],
      ]);
    }
  }
  if (rosa) drRosa(g, 44, W - 44);
  return c;
}

export function decorarMapaBase(limpo) {
  if (!limpo) return null;
  const copia = cv(limpo.width, limpo.height), g = copia.getContext('2d');
  g.imageSmoothingEnabled = false;
  g.drawImage(limpo, 0, 0);
  return estamparDecoracaoMapa(copia, { moldura: true, rosa: true });
}

export function desenharMinimapaHud(g, base, e = {}) {
  if (!base) return;
  const {
    lado = 192, criaturas = {}, lugares = [], estruturas = [], masmorras = [],
    ent = new Map(), eu = null, destino = null, ecoAtivo = false, doGrupo = new Set(),
    grupo = [], ocorrencias = [], desafios = [], montes = [],
    sinalDe = () => '', modeloEvento = o => o, eventoInscrito = () => false,
  } = e;
  const W = g.canvas?.width || 160, CX = W / 2, CY = W / 2, S = base.width / lado;
  const c = eu ?? { px: lado / 2, py: lado / 2 };
  const ox = mr(CX - (c.px * S + S / 2)), oy = mr(CY - (c.py * S + S / 2));
  const tx = x => mr(ox + x * S + S / 2), ty = y => mr(oy + y * S + S / 2);
  const vis = (x, y, m = 6) => x >= m && x <= W - m && y >= m && y <= W - m;
  const clampBorda = (x, y, m = 10) => {
    if (vis(x, y, m)) return [x, y];
    const dx = x - CX, dy = y - CY, lim = CX - m;
    const esc = Math.max(Math.abs(dx), Math.abs(dy)) || 1;
    return [mr(CX + (dx / esc) * lim), mr(CY + (dy / esc) * lim)];
  };
  const ponto = (x, y, cor, l = 3) => {
    if (!vis(x, y, 2)) return;
    R(g, mr(x - l / 2 - 1), mr(y - l / 2 - 1), l + 2, l + 2, TI);
    R(g, mr(x - l / 2), mr(y - l / 2), l, l, cor);
  };

  g.imageSmoothingEnabled = false;
  R(g, 0, 0, W, W, '#3f86a3');
  g.drawImage(base, ox, oy);

  // 1) Zona segura da Vila
  const vl = lugares.find(l => l.id === 'vila');
  if (vl) {
    const vx = tx(vl.x), vy = ty(vl.y), vr = vl.raio * S;
    if (vx + vr >= 0 && vx - vr <= W && vy + vr >= 0 && vy - vr <= W) {
      g.save(); g.setLineDash([4, 3]); A(g, vx, vy, vr, 'rgba(127,227,196,.48)', 1.5); g.restore();
    }
  }

  // 2) Área de eventos ativos/abertos
  const evs = ocorrencias.filter(o => o.estado !== 'agendada').map(o => ({ o, m: modeloEvento(o) })).filter(q => q.m);
  for (const { o, m } of evs) {
    const l = (m.raio * 2 + 1) * S, x = mr(ox + (m.x - m.raio) * S), y = mr(oy + (m.y - m.raio) * S);
    if (x + l < 0 || y + l < 0 || x > W || y > W) continue;
    const cor = o.estado === 'ativa' ? EV : '#e9c9a0';
    B0(g, x, y, l, l, o.estado === 'ativa' ? 'rgba(255,154,118,.14)' : 'rgba(233,201,160,.1)', TI, 3);
    g.strokeStyle = cor; g.lineWidth = 1.5; g.strokeRect(x, y, l, l);
  }

  // 3) Rota e destino (projetado na borda se distante)
  if (destino) {
    const dx = tx(destino.x), dy = ty(destino.y), [px, py] = clampBorda(dx, dy, 9);
    if (eu) {
      L(g, CX, CY, px, py, TI, 3.5, [4, 3]);
      L(g, CX, CY, px, py, ecoAtivo ? EC : OU, 1.5, [4, 3]);
    }
    A(g, px, py, 5, TI, 3); A(g, px, py, 5, OU, 1.5);
    R(g, px - 1, py - 1, 2, 2, OU);
  }

  // 4) Vilarejos, entradas de masmorras e sinais de missão (! / ?)
  for (const l of lugares) if (l.vilarejo) {
    const lx = tx(l.x), ly = ty(l.y);
    if (vis(lx, ly, 8)) dI(g, 'vilarejo', lx, ly, 10);
  }
  for (const po of masmorras) {
    const ex = po.entrada?.x ?? po.entrada?.X, ey = po.entrada?.y ?? po.entrada?.Y;
    const sx = po.sala?.X ?? po.sala?.x, sy = po.sala?.Y ?? po.sala?.y;
    const sl = po.sala?.L ?? po.sala?.l ?? 0, sa = po.sala?.A ?? po.sala?.a ?? 0;
    const mx = ex !== undefined && ey !== undefined ? tx(ex) : sx !== undefined && sy !== undefined ? mr(ox + (sx + sl / 2) * S) : null;
    const my = ex !== undefined && ey !== undefined ? ty(ey) : sx !== undefined && sy !== undefined ? mr(oy + (sy + sa / 2) * S) : null;
    if (mx !== null && my !== null && vis(mx, my, 9)) {
      A(g, mx, my, 7, 'rgba(164,146,240,.35)'); A(g, mx, my, 7, AM, 1.2);
      dI(g, 'masmorra', mx, my, 11);
    }
  }
  for (const s of estruturas) {
    const q = sinalDe(s); if (!q) continue;
    const sx = tx(s.x), sy = ty(s.y) - 7;
    if (!vis(sx, sy, 8)) continue;
    const co = q === '?' ? EC : MS;
    A(g, sx, sy, 4.4, TI); A(g, sx, sy, 3.7, co, 1);
    T0(g, 'center', 'middle'); g.font = F(8); g.fillStyle = co; g.fillText(q, sx, sy + 0.5);
  }

  // 5) Radar vivo (saques, criaturas e outros jogadores)
  for (const s of montes) ponto(tx(s.x), ty(s.y), OU, 3);
  for (const q of ent.values()) {
    if (q.k === 'c' && q.v > 0) {
      const ex = tx(q.px), ey = ty(q.py);
      if (!vis(ex, ey, 7)) continue;
      const meta = criaturas[q.t];
      if (meta?.chefe) dI(g, 'chefe_luta', ex, ey, 12);
      else if (q.ev === 2) dI(g, 'desafio', ex, ey, 11);
      else ponto(ex, ey, q.ev ? OU : meta?.agressivo ? '#ff6b7a' : '#a8e07c', 3);
    } else if (q.k === 'j' && q !== eu && !doGrupo.has(q.i)) {
      ponto(tx(q.px), ty(q.py), q.c === 'a' ? EC : CL, 3);
    }
  }

  // 6) Pinos direcionais (eventos, desafios, grupo) e jogador no centro
  for (const { o, m } of evs) {
    const ex = tx(m.x), ey = ty(m.y);
    if (eventoInscrito(o)) {
      const [px, py] = clampBorda(ex, ey, 10);
      dI(g, 'evento', px, py, 11);
    } else if (vis(ex, ey, 9)) dI(g, 'evento', ex, ey, 11);
  }
  if (eu) for (const d of desafios) {
    const [px, py] = clampBorda(tx(d.x), ty(d.y), 10);
    dI(g, 'desafio', px, py, 11);
  }
  if (eu) for (const m of grupo) if (m.i !== eu.i && m.x !== undefined && m.y !== undefined) {
    const [px, py] = clampBorda(tx(m.x), ty(m.y), 9);
    dI(g, 'grupo', px, py, 10);
  }
  if (eu) {
    A(g, CX, CY, 8.5, TI);
    A(g, CX, CY, 7.5, ecoAtivo ? EC : OU, 1.5);
    dI(g, ecoAtivo ? 'eco' : 'voce', CX, CY, 13);
  }

  // 7) Moldura cartográfica interna e selo Norte (N) com fundo de alto contraste
  g.strokeStyle = TI; g.lineWidth = 2; g.strokeRect(1, 1, W - 2, W - 2);
  g.strokeStyle = LT; g.lineWidth = 1; g.strokeRect(2.5, 2.5, W - 5, W - 5);
  for (const [x, y, a, b] of [[3, 3, 1, 1], [W - 3, 3, -1, 1], [3, W - 3, 1, -1], [W - 3, W - 3, -1, -1]]) {
    Rs(g, [
      [Math.min(x, x + a * 6), Math.min(y, y + b * 2), 6, 2, TI],
      [Math.min(x, x + a * 2), Math.min(y, y + b * 6), 2, 6, TI],
      [x + (a > 0 ? 0 : -1), y + (b > 0 ? 0 : -1), 2, 2, OU],
    ]);
  }
  B0(g, CX - 6, 2, 12, 11, TI, LT, 1);
  T0(g, 'center', 'middle'); g.font = F(8.5); g.fillStyle = OU; g.fillText('N', CX, 8);
  g.textBaseline = 'alphabetic';
}

export function faixaNivel(l, nv = 1) {
  if (l.id === 'vila' || l.vilarejo) return { classe: 'seguro', texto: 'Seguro', cor: EC };
  const m = String(l.nivel).match(/(\d+)(?:\s*-\s*(\d+))?/), a = m ? +m[1] : 1, b = m && m[2] ? +m[2] : a, t = `Nv. ${l.nivel}`;
  return nv >= b + 2 ? { classe: 'facil', texto: t, cor: '#a8e07c' } : nv + 3 >= a ? { classe: 'equilibrado', texto: t, cor: OU } : { classe: 'perigoso', texto: t, cor: '#ff8a73' };
}

export function desenharSobreposicaoMapa(g, e) {
  const {
    lado = 192, lugares = [], estruturas = [], eu = null, destino = null, ecoAtivo = false,
    grupo = [], ocorrencias = [], chefes = [], desafios = [], covilSala = null, masmorras = [],
    sinalDe = () => '', nivelCombate = 1, selecionado = null, hover = null, escalaCss = 1,
    modeloEvento = o => o, eventoEmCurso = () => false, eventoInscrito = () => false,
  } = e;
  const W = g.canvas?.width || lado * 4, S = W / lado, meio = S / 2, k = Math.max(1, escalaCss), px = (b, p) => mr(Math.max(b, p * k));
  const pos = [[10, 78, W - 78, W - 10]], res = (a, b, c, d) => pos.push([a, b, c, d]);
  const pin = (t, x, y, z, p = 0) => { dI(g, t, x, y, z); res(x - z / 2 - p, x + z / 2 + p, y - z / 2 - p, y + z / 2 + p); };
  const al = (cx, cy, w, h, pref = [[0, 0]]) => {
    const hw = w / 2, put = (ox, oy) => {
      const x = mm(cx + ox, 12 + hw, W - 12 - hw), y = mm(cy + oy, 12, W - 12 - h);
      return !pos.some(q => x - hw < q[1] + 2 && x + hw > q[0] - 2 && y < q[3] + 2 && y + h > q[2] - 2) ? (res(x - hw, x + hw, y, y + h), [x, y]) : null;
    };
    for (const [ox, oy] of pref) { const r = put(ox, oy); if (r) return r; }
    for (let n = 1; n <= 22; n++) for (const [a, b] of [[0, -5], [0, 5], [-12, 0], [12, 0], [-8, -4], [8, -4], [-8, 4], [8, 4]]) { const r = put(a * n, b * n); if (r) return r; }
    const x = mm(cx, 12 + hw, W - 12 - hw), y = mm(cy, 12, W - 12 - h); res(x - hw, x + hw, y, y + h); return [x, y];
  };

  const evs = ocorrencias.filter(o => o.estado !== 'agendada').map(o => ({ o, m: modeloEvento(o), cor: eventoEmCurso(o) ? EV : '#e9c9a0' }));
  for (const { o, m, cor } of evs) {
    const l = (m.raio * 2 + 1) * S, x = (m.x - m.raio) * S, y = (m.y - m.raio) * S;
    B0(g, x, y, l, l, eventoEmCurso(o) ? 'rgba(255,154,118,.14)' : 'rgba(233,201,160,.1)', TI, 6);
    g.strokeStyle = cor; g.lineWidth = 2.5; g.strokeRect(x, y, l, l);
  }
  const vl = lugares.find(l => l.id === 'vila');
  if (vl) { g.save(); g.setLineDash([6, 4]); A(g, vl.x * S + meio, vl.y * S + meio, vl.raio * S, 'rgba(127,227,196,.42)', 2); g.restore(); }
  for (const [id, a, da] of [[selecionado, 0.72, [7, 5]], [hover, 0.55, [4, 4]]]) {
    const l = id && lugares.find(q => q.id === id); if (!l) continue;
    const r = (l.vilarejo ? l.raio + 1.5 : Math.min(l.raio * 0.7, 10.5)) * S;
    g.save(); g.setLineDash(da);
    A(g, l.x * S + meio, l.y * S + meio, r, ra(0.65), 4.5);
    A(g, l.x * S + meio, l.y * S + meio, r, l.id === 'vila' || l.vilarejo ? `rgba(127,227,196,${a})` : `rgba(255,210,122,${a})`, 2);
    g.restore();
  }
  if (eu && destino) {
    L(g, eu.px * S + meio, eu.py * S + meio, destino.x * S + meio, destino.y * S + meio, TI, 6, [8, 6]);
    L(g, eu.px * S + meio, eu.py * S + meio, destino.x * S + meio, destino.y * S + meio, ecoAtivo ? EC : OU, 2.5, [8, 6]);
  }
  if (destino) {
    const x = destino.x * S + meio, y = destino.y * S + meio, r = px(10, 8);
    A(g, x, y, r, TI, 6); A(g, x, y, r, OU, 2.5);
    Rs(g, [[-2, -2, 4, 4, TI], [-1, -1, 2, 2, OU]], x, y); res(x - r, x + r, y - r, y + r);
  }
  for (const d of desafios) pin('desafio', d.x * S + meio, d.y * S + meio, px(18, 12));
  const mc = new Map(chefes.map(c => [c.tipo, c]));
  for (const l of lugares) {
    const mt = INFO_LUGARES[l.id]?.chefe;
    if (mt) {
      const v = mc.get(mt.tipo), rn = !!v?.volta, lu = !rn && !!v?.luta, bx = (v?.x ?? l.x) * S + meio, by = (v?.y ?? l.y) * S + meio, t = px(20, 14);
      lu ? A(g, bx, by, t * 0.78, 'rgba(255,154,118,.85)', 3) : !rn && A(g, bx, by, t * 0.68, 'rgba(217,85,63,.28)');
      pin(rn ? 'chefe_renascendo' : lu ? 'chefe_luta' : 'chefe', bx, by, t);
    }
  }
  if (masmorras?.length) {
    for (const po of masmorras) {
      const ex = po.entrada?.x ?? po.entrada?.X, ey = po.entrada?.y ?? po.entrada?.Y;
      const sx = po.sala?.X ?? po.sala?.x, sy = po.sala?.Y ?? po.sala?.y;
      const sl = po.sala?.L ?? po.sala?.l ?? 0, sa = po.sala?.A ?? po.sala?.a ?? 0;
      const mx = ex !== undefined && ey !== undefined ? ex * S + meio : sx !== undefined && sy !== undefined ? (sx + sl / 2) * S : null;
      const my = ex !== undefined && ey !== undefined ? ey * S + meio : sx !== undefined && sy !== undefined ? (sy + sa / 2) * S : null;
      if (mx === null || my === null) continue;
      const t = px(19, 13);
      A(g, mx, my, t * 0.78, 'rgba(164,146,240,.35)'); A(g, mx, my, t * 0.78, AM, 2);
      pin('masmorra', mx, my, t, 2);
    }
  } else if (covilSala) {
    const sx = covilSala.X ?? covilSala.x, sy = covilSala.Y ?? covilSala.y;
    const sl = covilSala.L ?? covilSala.l ?? 0, sa = covilSala.A ?? covilSala.a ?? 0;
    if (sx !== undefined && sy !== undefined) {
      const mx = (sx + sl / 2) * S, my = (sy + sa / 2) * S, t = px(19, 13);
      A(g, mx, my, t * 0.78, 'rgba(164,146,240,.35)'); A(g, mx, my, t * 0.78, AM, 2);
      pin('masmorra', mx, my, t, 2);
    }
  }
  for (const l of lugares) l.vilarejo && pin('vilarejo', l.x * S + meio, l.y * S + meio, px(15, 11));
  for (const m of grupo) m.x !== undefined && m.y !== undefined && pin('grupo', m.x * S + meio, m.y * S + meio, px(12, 9));
  if (eu) {
    const x = eu.px * S + meio, y = eu.py * S + meio, t = px(15, 11);
    ecoAtivo && (A(g, x, y, t * 0.72, TI, 6), A(g, x, y, t * 0.72, EC, 2.5));
    pin(ecoAtivo ? 'eco' : 'voce', x, y, t, 3);
  }
  for (const { o, m, cor } of evs) {
    const t = px(19, 13), x = m.x * S + meio, y = m.y * S + meio;
    pin('evento', x, y, t); eventoEmCurso(o) && A(g, x, y, t * 0.72, cor, 1.5);
  }

  const fR = px(15, 10.5), fP = px(11, 8.8), iT = px(12, 9.5), pH = Math.max(iT + 4, fP + 5), fV = px(12, 8.5), fS = px(18, 12.5), fE = px(12, 9.5), gf = g.measureText.bind(g);
  const pf = {
    vila: [[0, 34], [0, -38]], prado: [[10, -22], [0, 14]], pinheiral: [[-8, -14], [0, 14]],
    pedreira: [[0, 20], [0, -48]], lago: [[0, 12], [0, -24]], bosque: [[24, -18], [16, 18]],
    brejo: [[0, 16], [0, -18]], acampamento: [[8, -18], [8, 16]], grota: [[18, 16], [22, 30]],
    minas: [[0, 34], [-14, -54]], ruinas: [[-24, 22], [-22, -44]], costa: [[-34, -12], [-28, 18]], picos: [[28, 18], [28, -32]],
  };
  const rK = q => (q.id === 'vila' ? 0 : INFO_LUGARES[q.id]?.chefe ? 1 : 2);
  const regs = lugares.filter(l => !l.vilarejo).sort((a, b) => rK(a) - rK(b) || mh(a.x - 80, a.y - 80) - mh(b.x - 80, b.y - 80));
  for (const l of regs) {
    const ic = INFO_LUGARES[l.id]?.icones ?? [], fx = faixaNivel(l, nivelCombate);
    g.font = F(fR); const wN = gf(l.nome).width + 6; g.font = F(fP);
    const wP = mr(ic.length * (iT + 2) + (ic.length ? 3 : 0) + gf(fx.texto).width + 10);
    const [rx, ry] = al(l.x * S + meio, l.y * S + meio, Math.max(wN, wP), fR + 2 + pH, pf[l.id] ?? [[0, -12], [0, 14]]);
    T0(g, 'center', 'top'); T2(g, l.nome, rx, ry, F(fR), l.id === 'vila' ? EC : OU, k > 1.3 ? 5 : 4);
    const x0 = mr(rx - wP / 2), y0 = mr(ry + fR + 2); B0(g, x0, y0, wP, pH, ra(0.9), fx.cor);
    let ix = x0 + 5; for (const t of ic) { dI(g, t, ix + iT / 2, y0 + pH / 2, iT); ix += iT + 2; } if (ic.length) ix += 2;
    T0(g, 'left', 'middle'); g.font = F(fP); g.fillStyle = fx.cor; g.fillText(fx.texto, ix, y0 + pH / 2 + 0.5);
  }
  for (const l of lugares) if (l.vilarejo) {
    g.font = F(fV); const w = gf(l.nome).width + 6, h = fV + 3;
    const [rx, ry] = al(l.x * S + meio, l.y * S + meio, w, h, [[0, 9], [0, -9 - h], [-w / 2 - 8, -h / 2], [w / 2 + 8, -h / 2]]);
    T0(g, 'center', 'top'); T2(g, l.nome, rx, ry + 1, F(fV), CL);
  }
  for (const s of estruturas) {
    const q = sinalDe(s); if (!q) continue;
    const h = fS + 2, co = q === '?' ? EC : MS;
    const [rx, ry] = al(s.x * S + meio, s.y * S + meio, Math.max(14, fS), h, [[10, -h - 2], [-10, -h - 2], [0, -h - 8], [12, 4]]);
    A(g, rx, ry + h / 2, h * 0.5, TI); A(g, rx, ry + h / 2, h * 0.44, co, 1.5);
    T0(g, 'center', 'middle'); g.font = F(fS); g.fillStyle = co; g.fillText(q, rx, ry + h / 2 + 1);
  }
  if (k < 1.5) for (const m of grupo) if (m.x !== undefined && m.y !== undefined && m.nome) {
    const fG = px(12, 10); g.font = F(fG);
    const [rx, ry] = al(m.x * S + meio, m.y * S + meio, gf(m.nome).width + 6, fG + 2, [[0, -fG - 8], [0, 10]]);
    T0(g, 'center', 'top'); T2(g, m.nome, rx, ry, F(fG), GR);
  }
  for (const { o, m, cor } of evs) {
    if (k >= 1.6 && !eventoInscrito(o)) continue;
    g.font = F(fE); const w = gf(m.nome).width + 8;
    const [rx, ry] = al(m.x * S + meio, (m.y + m.raio) * S + S, w, fE + 4, [[0, 2], [0, -(m.raio * 2 * S + fE + 12)]]);
    B0(g, rx - w / 2, ry, w, fE + 3, ra(0.88), cor);
    T0(g, 'center', 'middle'); g.fillStyle = cor; g.fillText(m.nome, rx, ry + (fE + 3) / 2 + 0.5);
  }
}
