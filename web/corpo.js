// Junta e pinta as camadas dos personagens (corpo, roupa, cabelo, arma...). Só faz contas de geometria e delega cor à gpu_paleta.js.
// As camadas nascem no Blender e ficam em arte/pessoa.bin; o formato está em arte/pessoa/camadas.py.
import { CAMPOS, OPCOES } from './aparencia.js';
import { FLAG_NORMAL, FLAG_RASTRO_BORDA, FLAG_RASTRO_MIOLO, FLAG_TINTA, criarPaleta32x32, recolorirCPU, recolorirGPU } from './gpu_paleta.js';

const TINTA = [0x2a, 0x1b, 0x33], OURO = '#f2b63d';
const ARMADURAS = { // placa, segunda cor, detalhe[, camada base em pessoa.bin]
  gibao_couro: ['#a8713f', '#7d4f2c', '#e0b050'], manto_seda: ['#e9dcf0', '#9a6fb8', OURO], cota_ferro: ['#8b97a6', '#5f6a7c', '#d9a441'],
  cota_lua: ['#c4dcea', '#5f86b8', '#f7e6a4'], cota_estelar: ['#7f6bd8', '#463a86', '#9df0ff'],
  cota_eco: ['#c86ee8', '#5c2c8a', '#ffd46c', 'cota_estelar'],
};
const ARMAS = { // lâmina, detalhe[, camada base em pessoa.bin]
  espada_treino: ['#b98350', '#8a5a3a'], espada_cobre: ['#d98a4e', '#8a5a3a'], espada_ferro: ['#b7c0ca', OURO], espada_lua: ['#cfe6f2', '#5f86b8'], espada_estelar: ['#a998f5', '#9df0ff'],
  espada_eco: ['#de9ef8', '#ffd46c', 'espada_estelar'],
  machado: ['#b7c0ca', OURO], foice: ['#b7c0ca', OURO], picareta: ['#b7c0ca', OURO], martelo: ['#8b97a6', OURO], vara: ['#b7c0ca', '#c8503f'],
};
/** Qual ferramenta aparece em cada quadro. Nos outros, a arma equipada. */
const FERRAMENTA = { bater: null, pescar: 'vara', oficio: 'martelo', coleta: 'foice', queda: '' };
const TOM_PARA_32 = [0, 10, 21, 31];
const MAT_IRIS = 24, MAT_CILIOS = 25, MAT_BOCA = 26, MAT_SOBRANCELHA = 27;
const MAT_ARMA_DETALHE = 28, MAT_AR_METAL = 29, MAT_AR_METAL2 = 30, MAT_AR_DETALHE = 31;
const MAX_CACHE_GEO = 600;

const rgb = h => [1, 3, 5].map(i => parseInt(h.slice(i, i + 2), 16));
const mis = (a, b, f) => a.map((x, i) => Math.round(x * (1 - f) + b[i] * f));
const rampa = (c, brilho = 0.28) => [
  mis(c, TINTA, 0.55),
  mis(c, [0x4a, 0x25, 0x4a], 0.3),
  c,
  mis(c, [255, 246, 220], brilho),
];
const rampaRica = (c, brilho = 0.28, sobra = [0x4a, 0x25, 0x4a], fTinta = 0.55, fSobra = 0.3) => {
  const e0 = mis(c, TINTA, fTinta);
  const e1 = mis(c, sobra, fSobra);
  const e2 = c;
  const e3 = mis(c, [255, 246, 220], brilho);
  return [e0, mis(e0, e1, 0.5), e1, mis(e1, e2, 0.5), e2, mis(e2, e3, 0.45), mis(e2, e3, 0.78), e3];
};
const claro = c => c[0] + c[1] + c[2] > 330;

let D = null, bytes = null;
const cacheGeo = new Map();
export const pronto = () => !!D;
/** Quadros de cada movimento: { parado: [0, 1, 2, 3], andar: [...], ... }. */
export const QUADROS = {};
/** Lê o arquivo de camadas já descompactado. */
export function carregar(buf) {
  const n = new DataView(buf.buffer ?? buf, buf.byteOffset ?? 0).getUint32(0, true), b = new Uint8Array(buf.buffer ?? buf, buf.byteOffset ?? 0);
  D = JSON.parse(new TextDecoder().decode(b.subarray(4, 4 + n))); bytes = b.subarray(4 + n);
  for (const k of Object.keys(QUADROS)) delete QUADROS[k];
  D.quadros.forEach((nome, i) => (QUADROS[nome] ??= []).push(i));
  cacheGeo.clear();
  return D;
}
export const LADO = 48, SOLA = 12;
/** De onde sai a linha de pesca, em pixels do quadro. */
export const pontaDaVara = q => D?.vara[q] ?? null;

function lerAparenciaObj(aparencia) {
  return Object.fromEntries(CAMPOS.map((n, i) => [n, aparencia[i] ?? 0]));
}

function resolverEquip(eq, nome) {
  const ar = Object.hasOwn(ARMADURAS, eq?.armadura ?? '') && eq.armadura;
  const f = nome in FERRAMENTA ? FERRAMENTA[nome] ?? eq?.ferramenta : eq?.arma;
  const arma = Object.hasOwn(ARMAS, f ?? '') && f;
  return { ar: ar || '', arma: arma || '' };
}

/** Constrói (ou reaproveita) a geometria indexada independente de cor: 1 Z-buffer por silhueta/pose. */
function obterGeometria(a, eq, q) {
  const L = LADO, corpo = a.corpo ? 'm' : 'h', nome = D.quadros[q];
  const { ar, arma } = resolverEquip(eq, nome);
  const arCamada = ar ? (ARMADURAS[ar][3] ?? ar) : '';
  const armaCamada = arma ? (ARMAS[arma][2] ?? arma) : '';
  const fechado = nome === 'dano' || nome === 'queda';
  const chave = `${corpo}|${arCamada || `t${a.traje}`}|${a.cabelo}|${a.barba}|${armaCamada}|${q}|${fechado ? 1 : 0}`;
  const emCache = cacheGeo.get(chave);
  if (emCache) {
    cacheGeo.delete(chave);
    cacheGeo.set(chave, emCache);
    return emCache;
  }

  const M = Object.fromEntries(D.materiais.map((n, i) => [n, i]));
  const usar = [`base-${corpo}`, ar ? `${arCamada}-${corpo}` : `traje${a.traje}-${corpo}`];
  if (a.cabelo) usar.push(`cabelo${a.cabelo}`);
  if (a.barba) usar.push(`barba${a.barba}`);
  let kArma = -1;
  if (arma) {
    kArma = usar.length;
    usar.push(armaCamada);
    if (nome === 'golpe') usar.push('rastro1', 'rastro2');
  }

  // o mais perto da câmera ganha cada pixel
  const SAIA = (a.traje === 2 && !ar) || ar === 'manto_seda';
  const perna = v => (v - 1) >> 2 === M.CALCA || (v - 1) >> 2 === M.BOTA;
  const risco = v => (v - 1) >> 2 === M.RASTRO;
  const val = new Uint8Array(L * L), prof = new Uint8Array(L * L).fill(255), dono = new Uint8Array(L * L);
  usar.forEach((n, k) => {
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
  for (let p = L; p < L * L - L; p++) { // tapa furos entre duas camadas e tira pixels soltos
    const v = VIZ.filter(d => val[p + d] && mat(p + d) !== M.RASTRO);
    if (!val[p] && v.length === 4) {
      const o = p + v.reduce((m, d) => (prof[p + d] > prof[p + m] ? d : m), v[0]);
      val[p] = val[o]; prof[p] = prof[o]; dono[p] = dono[o];
    } else if (val[p] && v.length < 2 && !fino(mat(p))) {
      val[p] = 0;
    }
  }

  // Codifica textura RGBA de índices: R=matId (0..31), G=tom32 (0..31), B=flag, A=0|255
  const indiceRGBA = new Uint8Array(L * L * 4);
  const porPixel = (p, m, tom32, flag) => {
    const o = p * 4;
    indiceRGBA[o] = m;
    indiceRGBA[o + 1] = tom32;
    indiceRGBA[o + 2] = flag;
    indiceRGBA[o + 3] = 255;
  };
  for (let p = L; p < L * L - L; p++) {
    if (!val[p]) {
      if (VIZ.some(d => val[p + d] && mat(p + d) !== M.RASTRO)) porPixel(p, 0, 0, FLAG_TINTA);
      continue;
    }
    let m = mat(p);
    if (m === M.RASTRO) {
      porPixel(p, 0, 0, VIZ.some(d => !val[p + d]) ? FLAG_RASTRO_BORDA : FLAG_RASTRO_MIOLO);
      continue;
    }
    let t = (val[p] - 1) & 3;
    if (VIZ.some(d => val[p + d] && dono[p + d] !== dono[p] && mat(p + d) !== M.RASTRO && prof[p] - prof[p + d] > 5)) {
      t = Math.min(t, m === M.PELE || m === M.LAMINA ? 1 : 0); // sombra da camada da frente
    }
    if (ar && dono[p] === 1) {
      if (m === M.METAL) m = MAT_AR_METAL;
      else if (m === M.METAL2) m = MAT_AR_METAL2;
      else if (m === M.DETALHE) m = MAT_AR_DETALHE;
    } else if (dono[p] === kArma && m === M.DETALHE) {
      m = MAT_ARMA_DETALHE;
    }
    porPixel(p, m, TOM_PARA_32[t], FLAG_NORMAL);
  }

  const olho = D.olhos[`base-${corpo}`]?.[q];
  if (olho) {
    const [y, z, ...xs] = olho, livre = p => val[p] && prof[p] >= z - 3;
    for (const x of xs) {
      const p = y * L + x; if (!livre(p + L)) continue;
      if (fechado) {
        porPixel(p + L, 0, 0, FLAG_TINTA);
        if (livre(p + L + 1)) porPixel(p + L + 1, 0, 0, FLAG_TINTA);
        continue;
      }
      if (livre(p)) porPixel(p, 0, 0, FLAG_TINTA);
      porPixel(p + L, MAT_IRIS, 16, FLAG_NORMAL);
    }
    const rosto = p => mat(p) === M.PELE && livre(p), meio = (y + 3) * L + Math.round((xs[0] + (xs[1] ?? xs[0] + 3)) / 2);
    if (a.corpo && !fechado) { // cílios e boca
      if (rosto(y * L + xs[0] - 1)) porPixel(y * L + xs[0] - 1, MAT_CILIOS, 16, FLAG_NORMAL);
      if (xs[1] && rosto(y * L + xs[1] + 1)) porPixel(y * L + xs[1] + 1, MAT_CILIOS, 16, FLAG_NORMAL);
      if (xs[1] && rosto(meio)) porPixel(meio, MAT_BOCA, 16, FLAG_NORMAL);
    } else if (!a.corpo && xs[1]) { // sobrancelhas
      for (const x of xs) if (rosto((y - 1) * L + x)) porPixel((y - 1) * L + x, MAT_SOBRANCELHA, 16, FLAG_NORMAL);
    }
  }

  const res = { indiceRGBA, lado: L };
  cacheGeo.set(chave, res);
  if (cacheGeo.size > MAX_CACHE_GEO) cacheGeo.delete(cacheGeo.keys().next().value);
  return res;
}

/** Constrói a textura de paleta 32×32 (32 materiais × 32 tons interpolados) para esta aparência/equipamento. */
export function montarPaleta(aparencia, eq = {}, nomeQuadro = '') {
  const a = lerAparenciaObj(aparencia), cor = n => rgb(OPCOES[n][a[n]][1]);
  const pele = cor('pele'), cabelo = cor('corCabelo'), iris = cor('olhos');
  const M = Object.fromEntries(D.materiais.map((n, i) => [n, i]));
  const rampas = [];
  const poe = (n, r) => { rampas[M[n]] = r; };

  poe('PELE', rampaRica(pele, 0.2, [0x7a, 0x2f, 0x3a], 0.5, 0.24));
  poe('CABELO', claro(cabelo)
    ? rampaRica(cabelo, 0.4)
    : rampaRica(mis(cabelo, [255, 226, 192], 0.06), 0.24, TINTA, 0.6, 0.25));
  poe('RALO', rampaRica(mis(pele, cabelo, 0.55), 0.12));
  poe('ROUPA', rampaRica(cor('corRoupa')));
  poe('CALCA', rampaRica(cor('corCalca')));
  poe('BOTA', rampaRica(rgb('#6e4128')));
  poe('LINHO', rampaRica(rgb('#e6dcc8'), 0.5));
  poe('CABO', rampaRica(rgb('#8a5a3a')));
  poe('FITA', rampaRica(a.corRoupa === 0 ? rgb(OURO) : rgb('#c8503f')));
  poe('DETALHE', rampaRica(rgb(OURO), 0.5));
  poe('METAL', rampaRica(rgb('#8b97a6'), 0.42));
  poe('RASTRO', [[255, 246, 224]]);

  const { ar, arma } = resolverEquip(eq, nomeQuadro);
  if (ar) {
    const pAr = ARMADURAS[ar];
    rampas[MAT_AR_METAL] = rampaRica(rgb(pAr[0]), 0.42);
    rampas[MAT_AR_METAL2] = rampaRica(rgb(pAr[1]));
    rampas[MAT_AR_DETALHE] = rampaRica(rgb(pAr[2]), 0.5);
  }
  if (arma) {
    const pArma = ARMAS[arma];
    rampas[M.LAMINA] = rampaRica(rgb(pArma[0]), 0.7);
    rampas[MAT_ARMA_DETALHE] = rampaRica(rgb(pArma[1]), 0.5);
  }

  const noEscuro = pele[0] + pele[1] + pele[2] < 400;
  rampas[MAT_IRIS] = [noEscuro ? mis(iris, [255, 246, 224], 0.35) : mis(iris, TINTA, 0.15)];
  rampas[MAT_CILIOS] = [mis(pele, TINTA, 0.65)];
  rampas[MAT_BOCA] = [mis(pele, [0xc0, 0x30, 0x4a], 0.6)];
  rampas[MAT_SOBRANCELHA] = [mis(pele, cabelo[0] + cabelo[1] + cabelo[2] > 500 ? [0x8a, 0x5a, 0x3a] : cabelo, 0.65)];

  return criarPaleta32x32(rampas, TINTA);
}

/** Pinta usando GPU (WebGL 32×32 O(1)) com fallback automático para CPU. */
export function montarParaCanvas(aparencia, eq, q) {
  const a = lerAparenciaObj(aparencia), nome = D.quadros[q];
  const geo = obterGeometria(a, eq, q);
  const paleta = montarPaleta(aparencia, eq, nome);
  return recolorirGPU(geo.indiceRGBA, geo.lado, paleta, TINTA);
}

/** Pixels RGBA de um personagem de 48×48 (sempre via CPU, compatível com chamadores sem canvas). `eq`: { armadura, arma, ferramenta }. */
export function montar(aparencia, eq, q) {
  const a = lerAparenciaObj(aparencia), nome = D.quadros[q];
  const geo = obterGeometria(a, eq, q);
  const paleta = montarPaleta(aparencia, eq, nome);
  return recolorirCPU(geo.indiceRGBA, geo.lado, paleta, TINTA);
}
