// Teste de regressão de personagens:
// 1. Paridade exata de cores (0/255) contra a fórmula da main.
// 2. Visibilidade da espada em combate_parado e comemorar (todas as 6 espadas × 13 cabelos × 2 corpos).
// 3. Janela do arco procedural sem rastro fantasma no recuo nem nos últimos ms.
import assert from 'node:assert/strict';
import fs from 'node:fs';
import zlib from 'node:zlib';

const binRaw = zlib.gunzipSync(fs.readFileSync(new URL('../web/arte/pessoa.bin', import.meta.url)));

// Stub mínimo de document/fetch para importar pintura.js/personagem.js em Node e Bun sem navegador.
const fakeCtx2d = {
  fillStyle: '',
  globalAlpha: 1,
  fillRect() {},
  clearRect() {},
  drawImage() {},
  save() {},
  restore() {},
  translate() {},
  scale() {},
  rotate() {},
  beginPath() {},
  closePath() {},
  moveTo() {},
  lineTo() {},
  arc() {},
  ellipse() {},
  rect() {},
  fill() {},
  stroke() {},
  putImageData() {},
  createImageData: (w, h) => ({ width: w, height: h, data: new Uint8ClampedArray(w * h * 4) }),
  getImageData: (x, y, w, h) => ({ width: w, height: h, data: new Uint8ClampedArray(w * h * 4) }),
  toDataURL: () => '',
};
const makeFakeCanvas = () => ({
  width: 0,
  height: 0,
  getContext: (tipo) => (tipo === '2d' ? fakeCtx2d : null),
  toDataURL: () => '',
  addEventListener() {},
  removeEventListener() {},
});
globalThis.document = {
  createElement: (tag) => (tag === 'canvas' ? makeFakeCanvas() : {}),
};
globalThis.fetch = async (url) => {
  if (String(url).includes('/arte/pessoa.bin')) {
    const gz = fs.readFileSync(new URL('../web/arte/pessoa.bin', import.meta.url));
    return new Response(gz, { status: 200 });
  }
  throw new Error(`fetch inesperado: ${url}`);
};

const { OPCOES } = await import('../web/aparencia.js');
const { carregar, desenharArmaGrandeProcedural, montar } = await import('../web/corpo.js');
const { poseDe } = await import('../web/personagem.js');

const D = carregar(binRaw.buffer.slice(binRaw.byteOffset, binRaw.byteOffset + binRaw.byteLength));
assert.ok(D && D.quadros.length > 0, 'pessoa.bin deve carregar');

// ---------- 1. Paridade exata (0/255) das rampas de cor vs fórmula da main ----------
const TINTA = [0x2a, 0x1b, 0x33];
const OURO = '#f2b63d';
const ARMADURAS_MAIN = {
  gibao_couro: ['#a8713f', '#7d4f2c', '#e0b050'],
  manto_seda: ['#e9dcf0', '#9a6fb8', OURO],
  cota_ferro: ['#8b97a6', '#5f6a7c', '#d9a441'],
  cota_lua: ['#c4dcea', '#5f86b8', '#f7e6a4'],
  cota_estelar: ['#7f6bd8', '#463a86', '#9df0ff'],
  cota_eco: ['#c86ee8', '#5c2c8a', '#ffd46c', 'cota_estelar'],
};
const ARMAS_MAIN = {
  espada_treino: ['#b98350', '#8a5a3a'],
  espada_cobre: ['#d98a4e', '#8a5a3a'],
  espada_ferro: ['#b7c0ca', OURO],
  espada_lua: ['#cfe6f2', '#5f86b8'],
  espada_estelar: ['#a998f5', '#9df0ff'],
  espada_eco: ['#de9ef8', '#ffd46c', 'espada_estelar'],
  machado: ['#b7c0ca', OURO],
  picareta: ['#b7c0ca', OURO],
};
const FERRAMENTA_MAIN = { bater: null, pescar: 'vara', oficio: 'martelo', coleta: 'foice', queda: '' };
const rgb = h => [1, 3, 5].map(i => parseInt(h.slice(i, i + 2), 16));
const mis = (a, b, f) => a.map((x, i) => Math.round(x * (1 - f) + b[i] * f));
const rampaMain = (c, brilho = 0.28) => [mis(c, TINTA, 0.55), mis(c, [0x4a, 0x25, 0x4a], 0.3), c, mis(c, [255, 246, 220], brilho)];
const claro = c => c[0] + c[1] + c[2] > 330;

function montarMainRef(aparencia, eq, q) {
  const L = 48;
  const nome = D.quadros[q];
  const corpo = aparencia[0] ? 'm' : 'h';
  const pele = rgb(OPCOES.pele[aparencia[1]][1]);
  const cabelo = rgb(OPCOES.corCabelo[aparencia[3]][1]);
  const iris = rgb(OPCOES.olhos[aparencia[4]][1]);
  const corRoupa = rgb(OPCOES.corRoupa[aparencia[7]][1]);
  const corCalca = rgb(OPCOES.corCalca[aparencia[8]][1]);
  const M = Object.fromEntries(D.materiais.map((n, i) => [n, i]));
  const base = [];
  const poe = (n, r) => { base[M[n]] = r; };
  poe('PELE', [mis(pele, TINTA, 0.5), mis(pele, [0x7a, 0x2f, 0x3a], 0.24), pele, mis(pele, [255, 246, 220], 0.2)]);
  poe('CABELO', claro(cabelo) ? rampaMain(cabelo, 0.4) : [mis(cabelo, TINTA, 0.6), mis(cabelo, TINTA, 0.25), mis(cabelo, [255, 226, 192], 0.06), mis(cabelo, [255, 226, 192], 0.24)]);
  poe('RALO', rampaMain(mis(pele, cabelo, 0.55), 0.12));
  poe('ROUPA', rampaMain(corRoupa));
  poe('CALCA', rampaMain(corCalca));
  poe('BOTA', rampaMain(rgb('#6e4128')));
  poe('LINHO', rampaMain(rgb('#e6dcc8'), 0.5));
  poe('CABO', rampaMain(rgb('#8a5a3a')));
  poe('FITA', rampaMain(aparencia[7] === 0 ? rgb(OURO) : rgb('#c8503f')));
  poe('DETALHE', rampaMain(rgb(OURO), 0.5));
  poe('METAL', rampaMain(rgb('#8b97a6'), 0.42));
  poe('RASTRO', Array(4).fill([255, 246, 224]));

  const usar = [[`base-${corpo}`, base]];
  const ar = Object.hasOwn(ARMADURAS_MAIN, eq.armadura ?? '') && ARMADURAS_MAIN[eq.armadura];
  if (ar) {
    const p = [...base];
    p[M.METAL] = rampaMain(rgb(ar[0]), 0.42);
    p[M.METAL2] = rampaMain(rgb(ar[1]));
    p[M.DETALHE] = rampaMain(rgb(ar[2]), 0.5);
    usar.push([`${ar[3] ?? eq.armadura}-${corpo}`, p]);
  } else {
    usar.push([`traje${aparencia[6]}-${corpo}`, base]);
  }
  if (aparencia[2]) usar.push([`cabelo${aparencia[2]}`, base]);
  if (aparencia[5]) usar.push([`barba${aparencia[5]}`, base]);
  const f = nome in FERRAMENTA_MAIN ? FERRAMENTA_MAIN[nome] ?? eq.ferramenta : eq.arma;
  const arma = Object.hasOwn(ARMAS_MAIN, f ?? '') && ARMAS_MAIN[f];
  if (arma) {
    const p = [...base];
    p[M.LAMINA] = rampaMain(rgb(arma[0]), 0.7);
    p[M.DETALHE] = rampaMain(rgb(arma[1]), 0.5);
    usar.push([arma[2] ?? f, p]);
    if (nome === 'golpe') usar.push(['rastro1', base], ['rastro2', base]);
  }

  const bytes = binRaw.subarray(4 + binRaw.readUInt32LE(0));
  const SAIA = (aparencia[6] === 2 && !ar) || eq.armadura === 'manto_seda';
  const perna = v => (v - 1) >> 2 === M.CALCA || (v - 1) >> 2 === M.BOTA;
  const risco = v => (v - 1) >> 2 === M.RASTRO;
  const val = new Uint8Array(L * L), prof = new Uint8Array(L * L).fill(255), dono = new Uint8Array(L * L);
  usar.forEach(([n], k) => {
    const c = D.camadas[n]?.[q]; if (!c) return;
    const [x0, y0, l, h, i] = c;
    for (let y = 0; y < h; y++) for (let x = 0; x < l; x++) {
      const v = bytes[i + y * l + x], z = bytes[i + l * h + y * l + x], p = (y0 + y) * L + x0 + x;
      if (v && (!val[p] || risco(v) || (!risco(val[p]) && (z < prof[p] || (SAIA && k === 1 && perna(val[p])))))) {
        val[p] = v; prof[p] = z; dono[p] = k;
      }
    }
  });
  const VIZ = [1, -1, L, -L], mat = p => (val[p] - 1) >> 2, fino = m => m === M.LAMINA || m === M.CABO || m === M.RASTRO;
  for (let p = L; p < L * L - L; p++) {
    const v = VIZ.filter(d => val[p + d] && mat(p + d) !== M.RASTRO);
    if (!val[p] && v.length === 4) {
      const o = p + v.reduce((m, d) => (prof[p + d] > prof[p + m] ? d : m), v[0]);
      val[p] = val[o]; prof[p] = prof[o]; dono[p] = dono[o];
    } else if (val[p] && v.length < 2 && !fino(mat(p))) {
      val[p] = 0;
    }
  }
  const o = new Uint8ClampedArray(L * L * 4);
  const pinta = (p, c) => { o[p * 4] = c[0]; o[p * 4 + 1] = c[1]; o[p * 4 + 2] = c[2]; o[p * 4 + 3] = 255; };
  for (let p = L; p < L * L - L; p++) {
    if (!val[p]) { if (VIZ.some(d => val[p + d] && mat(p + d) !== M.RASTRO)) pinta(p, TINTA); continue; }
    const m = mat(p); let t = (val[p] - 1) & 3;
    if (m === M.RASTRO) { pinta(p, VIZ.some(d => !val[p + d]) ? [190, 226, 232] : [255, 246, 224]); continue; }
    if (VIZ.some(d => val[p + d] && dono[p + d] !== dono[p] && mat(p + d) !== M.RASTRO && prof[p] - prof[p + d] > 5)) {
      t = Math.min(t, m === M.PELE || m === M.LAMINA ? 1 : 0);
    }
    pinta(p, usar[dono[p]][1][m][t]);
  }
  const olho = D.olhos[`base-${corpo}`]?.[q];
  if (olho) {
    const [y, z, ...xs] = olho, fechado = nome === 'dano' || nome === 'queda', livre = p => val[p] && prof[p] >= z - 3;
    const noEscuro = pele[0] + pele[1] + pele[2] < 400;
    for (const x of xs) {
      const p = y * L + x; if (!livre(p + L)) continue;
      if (fechado) { pinta(p + L, TINTA); if (livre(p + L + 1)) pinta(p + L + 1, TINTA); continue; }
      if (livre(p)) pinta(p, TINTA);
      pinta(p + L, noEscuro ? mis(iris, [255, 246, 224], 0.35) : mis(iris, TINTA, 0.15));
    }
    const rosto = p => mat(p) === M.PELE && livre(p), meio = (y + 3) * L + Math.round((xs[0] + (xs[1] ?? xs[0] + 3)) / 2);
    if (aparencia[0] && !fechado) {
      if (rosto(y * L + xs[0] - 1)) pinta(y * L + xs[0] - 1, mis(pele, TINTA, 0.65));
      if (xs[1] && rosto(y * L + xs[1] + 1)) pinta(y * L + xs[1] + 1, mis(pele, TINTA, 0.65));
      if (xs[1] && rosto(meio)) pinta(meio, mis(pele, [0xc0, 0x30, 0x4a], 0.6));
    } else if (!aparencia[0] && xs[1]) {
      for (const x of xs) if (rosto((y - 1) * L + x)) pinta((y - 1) * L + x, mis(pele, cabelo[0] + cabelo[1] + cabelo[2] > 500 ? [0x8a, 0x5a, 0x3a] : cabelo, 0.65));
    }
  }
  return o;
}

const amostrasCor = [
  { ap: [0, 0, 1, 0, 0, 0, 0, 0, 0], eq: { arma: 'espada_treino' }, q: 0 },
  { ap: [1, 7, 7, 5, 2, 0, 2, 1, 2], eq: { armadura: 'cota_eco', arma: 'espada_eco' }, q: 1 },
  { ap: [0, 4, 8, 8, 3, 2, 1, 3, 4], eq: { armadura: 'manto_seda', arma: 'espada_lua' }, q: 12 },
  { ap: [1, 2, 10, 1, 4, 0, 0, 6, 0], eq: { armadura: 'gibao_couro', ferramenta: 'machado' }, q: 19 },
  { ap: [0, 6, 12, 11, 5, 4, 1, 9, 5], eq: { armadura: 'cota_estelar', ferramenta: 'picareta' }, q: 18 },
];

for (const { ap, eq, q } of amostrasCor) {
  const got = montar(ap, eq, q);
  const exp = montarMainRef(ap, eq, q);
  let maxDiff = 0;
  for (let i = 0; i < exp.length; i++) {
    const d = Math.abs(got[i] - exp[i]);
    if (d > maxDiff) maxDiff = d;
  }
  assert.equal(maxDiff, 0, `paridade de cor quebrou (maxDiff=${maxDiff}) em ap=${ap} eq=${JSON.stringify(eq)} q=${q}`);
}

// ---------- 1b. Fita vermelha preservada com corDetalhe=0 e tingida com corDetalhe>0 ----------
for (const cab of [7, 8, 10]) {
  const ap0 = [1, 3, cab, 2, 0, 0, 0, 1, 0, 0];
  const ap5 = [1, 3, cab, 2, 0, 0, 0, 1, 0, 5];
  const got0 = montar(ap0, {}, 0);
  const exp0 = montarMainRef(ap0, {}, 0);
  for (let i = 0; i < exp0.length; i++) {
    assert.equal(got0[i], exp0[i], `cabelo ${cab} com corDetalhe=0 deveria ser idêntico à main (idx=${i})`);
  }
  const got5 = montar(ap5, {}, 0);
  let mudou = 0;
  for (let i = 0; i < got0.length; i += 4) {
    if (got0[i] !== got5[i] || got0[i + 1] !== got5[i + 1] || got0[i + 2] !== got5[i + 2]) mudou++;
  }
  assert.ok(mudou > 0, `cabelo ${cab} com corDetalhe=5 deveria mudar a fita`);
}

// ---------- 2. Visibilidade da espada em combate_parado e comemorar ----------
const espadas = ['espada_treino', 'espada_cobre', 'espada_ferro', 'espada_lua', 'espada_estelar', 'espada_eco'];
const contarDiff = (a, b) => {
  let n = 0;
  for (let i = 0; i < a.length; i += 4) {
    if (a[i] !== b[i] || a[i + 1] !== b[i + 1] || a[i + 2] !== b[i + 2] || a[i + 3] !== b[i + 3]) n++;
  }
  return n;
};
const temposPose = [0, 120, 150, 240, 300, 450, 600, 750];
for (const [cicloNome, opts] of [['combate_parado', { emCombate: true }], ['comemorar', { comemorando: true }]]) {
  const quadrosUnicos = new Set();
  for (const t of temposPose) {
    const pose = poseDe(t, opts);
    assert.equal(pose.mov, cicloNome, `poseDe(${t}, ${JSON.stringify(opts)}) deveria retornar mov=${cicloNome}`);
    quadrosUnicos.add(pose.q);
  }
  assert.ok(quadrosUnicos.size >= 1, `${cicloNome}: poseDe não retornou quadros`);
  for (const corpo of [0, 1]) {
    for (let cabelo = 0; cabelo < OPCOES.cabelo.length; cabelo++) {
      const ap = [corpo, 3, cabelo, 2, 0, 0, 0, 1, 0];
      for (const q of quadrosUnicos) {
        const semArma = montar(ap, {}, q);
        for (const arma of espadas) {
          const comArma = montar(ap, { arma }, q);
          const visiveis = contarDiff(semArma, comArma);
          assert.ok(visiveis >= 15, `${cicloNome} corpo=${corpo} cabelo=${cabelo} arma=${arma} q=${q}: só ${visiveis} px visíveis`);
        }
      }
    }
  }
}

// ---------- 3. Janela do arco procedural ----------
let desenhou = 0;
const fakeCtx = {
  globalAlpha: 1,
  save() {},
  restore() {},
  translate() {},
  scale() {},
  drawImage() { desenhou++; },
};
for (const p of [0.05, 0.13, 0.70, 0.78, 0.95]) {
  desenhou = 0;
  desenharArmaGrandeProcedural(fakeCtx, 'espada_estelar', { mov: 'golpe', progressoGolpe: p }, 0, 0, 2);
  assert.equal(desenhou, 0, `arco não deveria desenhar em p=${p}`);
}
// Em p=0.45 deve desenhar exatamente 1 sprite cacheado via drawImage.
desenhou = 0;
desenharArmaGrandeProcedural(fakeCtx, 'espada_estelar', { mov: 'golpe', progressoGolpe: 0.45 }, 0, 0, 2);
assert.equal(desenhou, 1, 'arco deveria desenhar em p=0.45 via 1 drawImage cacheado');

// Verifica diretamente via poseDe(1000, { golpe: ms }).
for (const ms of [20, 260, 280, 320]) {
  desenhou = 0;
  desenharArmaGrandeProcedural(fakeCtx, 'espada_estelar', poseDe(1000, { golpe: ms }), 0, 0, 2);
  assert.equal(desenhou, 0, `arco não deveria desenhar em golpe=${ms}ms`);
}
desenhou = 0;
desenharArmaGrandeProcedural(fakeCtx, 'espada_estelar', poseDe(1000, { golpe: 120 }), 0, 0, 2);
assert.equal(desenhou, 1, 'arco deveria desenhar em golpe=120ms via 1 drawImage cacheado');

console.log('test_personagem.mjs: OK (paridade 0/255, espadas >= 15 px em poseDe combate_parado/comemorar, janela do arco <= 252ms)');
