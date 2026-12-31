// Junta e pinta as camadas dos personagens (corpo, roupa, cabelo, arma...). Só faz contas: não depende da página.
// As camadas nascem no Blender e ficam em arte/pessoa.bin; o formato está em arte/pessoa/camadas.py.
import { CAMPOS, OPCOES } from './aparencia.js';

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

const rgb = h => [1, 3, 5].map(i => parseInt(h.slice(i, i + 2), 16));
const mis = (a, b, f) => a.map((x, i) => Math.round(x * (1 - f) + b[i] * f));
const rampa = (c, brilho = 0.28) => [mis(c, TINTA, 0.55), mis(c, [0x4a, 0x25, 0x4a], 0.3), c, mis(c, [255, 246, 220], brilho)];
const claro = c => c[0] + c[1] + c[2] > 330;

let D = null, bytes = null;
export const pronto = () => !!D;
/** Quadros de cada movimento: { parado: [0, 1, 2, 3], andar: [...], ... }. */
export const QUADROS = {};
/** Lê o arquivo de camadas já descompactado. */
export function carregar(buf) {
  const n = new DataView(buf.buffer ?? buf, buf.byteOffset ?? 0).getUint32(0, true), b = new Uint8Array(buf.buffer ?? buf, buf.byteOffset ?? 0);
  D = JSON.parse(new TextDecoder().decode(b.subarray(4, 4 + n))); bytes = b.subarray(4 + n);
  D.quadros.forEach((nome, i) => (QUADROS[nome] ??= []).push(i));
  return D;
}
export const LADO = 48, SOLA = 12;
/** De onde sai a linha de pesca, em pixels do quadro. */
export const pontaDaVara = q => D?.vara[q] ?? null;

/** Pixels RGBA de um personagem de 48×48. `eq`: { armadura, arma, ferramenta }. */
export function montar(aparencia, eq, q) {
  const a = Object.fromEntries(CAMPOS.map((n, i) => [n, aparencia[i] ?? 0])), cor = n => rgb(OPCOES[n][a[n]][1]), L = LADO, corpo = a.corpo ? 'm' : 'h', nome = D.quadros[q];
  const pele = cor('pele'), cabelo = cor('corCabelo'), M = Object.fromEntries(D.materiais.map((n, i) => [n, i]));
  const base = []; const poe = (n, r) => { base[M[n]] = r; };
  poe('PELE', [mis(pele, TINTA, 0.5), mis(pele, [0x7a, 0x2f, 0x3a], 0.24), pele, mis(pele, [255, 246, 220], 0.2)]);
  poe('CABELO', claro(cabelo) ? rampa(cabelo, 0.4) : [mis(cabelo, TINTA, 0.6), mis(cabelo, TINTA, 0.25), mis(cabelo, [255, 226, 192], 0.06), mis(cabelo, [255, 226, 192], 0.24)]);
  poe('RALO', rampa(mis(pele, cabelo, 0.55), 0.12)); poe('ROUPA', rampa(cor('corRoupa'))); poe('CALCA', rampa(cor('corCalca'))); poe('BOTA', rampa(rgb('#6e4128')));
  poe('LINHO', rampa(rgb('#e6dcc8'), 0.5)); poe('CABO', rampa(rgb('#8a5a3a'))); poe('FITA', rampa(a.corRoupa === 0 ? rgb(OURO) : rgb('#c8503f'))); poe('DETALHE', rampa(rgb(OURO), 0.5)); poe('METAL', rampa(rgb('#8b97a6'), 0.42));
  poe('RASTRO', Array(4).fill([255, 246, 224]));
  const usar = [[`base-${corpo}`, base]], ar = Object.hasOwn(ARMADURAS, eq.armadura ?? '') && ARMADURAS[eq.armadura];
  if (ar) { const p = [...base]; p[M.METAL] = rampa(rgb(ar[0]), 0.42); p[M.METAL2] = rampa(rgb(ar[1])); p[M.DETALHE] = rampa(rgb(ar[2]), 0.5); usar.push([`${ar[3] ?? eq.armadura}-${corpo}`, p]); } else usar.push([`traje${a.traje}-${corpo}`, base]);
  if (a.cabelo) usar.push([`cabelo${a.cabelo}`, base]); if (a.barba) usar.push([`barba${a.barba}`, base]);
  const f = nome in FERRAMENTA ? FERRAMENTA[nome] ?? eq.ferramenta : eq.arma, arma = Object.hasOwn(ARMAS, f ?? '') && ARMAS[f];
  if (arma) { const p = [...base]; p[M.LAMINA] = rampa(rgb(arma[0]), 0.7); p[M.DETALHE] = rampa(rgb(arma[1]), 0.5); usar.push([arma[2] ?? f, p]); if (nome === 'golpe') usar.push(['rastro1', base], ['rastro2', base]); }

  // o mais perto da câmera ganha cada pixel
  const SAIA = a.traje === 2 && !ar || eq.armadura === 'manto_seda', perna = v => (v - 1) >> 2 === M.CALCA || (v - 1) >> 2 === M.BOTA, risco = v => (v - 1) >> 2 === M.RASTRO;
  const val = new Uint8Array(L * L), prof = new Uint8Array(L * L).fill(255), dono = new Uint8Array(L * L);
  usar.forEach(([n], k) => {
    const c = D.camadas[n]?.[q]; if (!c) return; const [x0, y0, l, h, i] = c;
    for (let y = 0; y < h; y++) for (let x = 0; x < l; x++) { const v = bytes[i + y * l + x], z = bytes[i + l * h + y * l + x], p = (y0 + y) * L + x0 + x; if (v && (!val[p] || risco(v) || (!risco(val[p]) && (z < prof[p] || (SAIA && k === 1 && perna(val[p])))))) { val[p] = v; prof[p] = z; dono[p] = k; } }
  });
  const VIZ = [1, -1, L, -L], mat = p => (val[p] - 1) >> 2, fino = m => m === M.LAMINA || m === M.CABO || m === M.RASTRO;
  for (let p = L; p < L * L - L; p++) { // tapa furos entre duas camadas e tira pixels soltos
    const v = VIZ.filter(d => val[p + d] && mat(p + d) !== M.RASTRO);
    if (!val[p] && v.length === 4) { const o = p + v.reduce((m, d) => (prof[p + d] > prof[p + m] ? d : m), v[0]); val[p] = val[o]; prof[p] = prof[o]; dono[p] = dono[o]; } else if (val[p] && v.length < 2 && !fino(mat(p))) val[p] = 0;
  }
  const o = new Uint8ClampedArray(L * L * 4), pinta = (p, c) => { o[p * 4] = c[0]; o[p * 4 + 1] = c[1]; o[p * 4 + 2] = c[2]; o[p * 4 + 3] = 255; };
  for (let p = L; p < L * L - L; p++) {
    if (!val[p]) { if (VIZ.some(d => val[p + d] && mat(p + d) !== M.RASTRO)) pinta(p, TINTA); continue; }
    const m = mat(p); let t = (val[p] - 1) & 3;
    if (m === M.RASTRO) { pinta(p, VIZ.some(d => !val[p + d]) ? [190, 226, 232] : [255, 246, 224]); continue; }
    if (VIZ.some(d => val[p + d] && dono[p + d] !== dono[p] && mat(p + d) !== M.RASTRO && prof[p] - prof[p + d] > 5)) t = Math.min(t, m === M.PELE || m === M.LAMINA ? 1 : 0); // sombra da camada da frente
    pinta(p, usar[dono[p]][1][m][t]);
  }
  const olho = D.olhos[`base-${corpo}`]?.[q];
  if (olho) {
    const [y, z, ...xs] = olho, fechado = nome === 'dano' || nome === 'queda', iris = cor('olhos'), livre = p => val[p] && prof[p] >= z - 3;
    const noEscuro = pele[0] + pele[1] + pele[2] < 400;
    for (const x of xs) {
      const p = y * L + x; if (!livre(p + L)) continue;
      if (fechado) { pinta(p + L, TINTA); if (livre(p + L + 1)) pinta(p + L + 1, TINTA); continue; }
      if (livre(p)) pinta(p, TINTA); pinta(p + L, noEscuro ? mis(iris, [255, 246, 224], 0.35) : mis(iris, TINTA, 0.15));
    }
    const rosto = p => mat(p) === M.PELE && livre(p), meio = (y + 3) * L + Math.round((xs[0] + (xs[1] ?? xs[0] + 3)) / 2);
    if (a.corpo && !fechado) { // cílios e boca
      if (rosto(y * L + xs[0] - 1)) pinta(y * L + xs[0] - 1, mis(pele, TINTA, 0.65));
      if (xs[1] && rosto(y * L + xs[1] + 1)) pinta(y * L + xs[1] + 1, mis(pele, TINTA, 0.65));
      if (xs[1] && rosto(meio)) pinta(meio, mis(pele, [0xc0, 0x30, 0x4a], 0.6));
    } else if (!a.corpo && xs[1]) for (const x of xs) if (rosto((y - 1) * L + x)) pinta((y - 1) * L + x, mis(pele, cabelo[0] + cabelo[1] + cabelo[2] > 500 ? [0x8a, 0x5a, 0x3a] : cabelo, 0.65)); // sobrancelhas
  }
  return o;
}
