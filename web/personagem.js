// Personagens na tela: qual quadro mostrar, o desenho no mapa, as miniaturas e o retrato. Quem junta e pinta as peças é corpo.js.
import { LADO, QUADROS, SOLA, carregar, montar, pontaDaVara, pronto } from './corpo.js';
import { tela } from './pintura.js';

// As peças chegam antes da primeira tela. Sem elas o jogo ainda abre, com um boneco simples no lugar.
try {
  const r = await fetch('/arte/pessoa.bin'); if (!r.ok) throw new Error(`HTTP ${r.status}`);
  carregar(await new Response(r.body.pipeThrough(new DecompressionStream('gzip'))).arrayBuffer());
} catch (e) { console.warn('Personagens simplificados:', e.message); }

/** Quanto o personagem passa do topo da casa, em pixels, sem contar penteados altos. */
export const ACIMA = 9;
// Cache LRU em duas gerações: acertos frequentes não mutam o Map e cenas com 150+ jogadores evitam thrashing de montar().
const LIMITE_CACHE = typeof navigator !== 'undefined' && navigator.deviceMemory && navigator.deviceMemory <= 2 ? 2500 : 4000;
const MEIO_CACHE = LIMITE_CACHE >> 1;
let quente = new Map(), morno = new Map(), bonecoSimples = null, tmpImg = null;
let cacheHits = 0, cacheMisses = 0;

function guardarCache(k, c) {
  if (quente.size >= MEIO_CACHE) { morno = quente; quente = new Map(); }
  quente.set(k, c);
}
export const statsCache = () => ({ quente: quente.size, morno: morno.size, limite: LIMITE_CACHE, hits: cacheHits, misses: cacheMisses });

/** Um quadro de 48×48. `eq`: { armadura, arma, ferramenta }. O resultado é guardado: não desenhe por cima dele. */
export function pessoa(aparencia, eq = {}, q = 0) {
  if (!pronto()) {
    if (!bonecoSimples) {
      bonecoSimples = tela(LADO, LADO); const g = bonecoSimples.getContext('2d');
      for (const [cor, x, y, l, a] of [['#2a1b33', 18, 14, 12, 22], ['#d79a6a', 19, 15, 10, 9], ['#7a5aa8', 19, 24, 10, 7], ['#4a4a78', 19, 31, 10, 4]]) { g.fillStyle = cor; g.fillRect(x, y, l, a); }
    }
    return bonecoSimples;
  }
  const k = `${aparencia}|${eq?.armadura || ''}|${eq?.arma || ''}|${eq?.ferramenta || ''}|${q}`;
  let c = quente.get(k);
  if (c) { cacheHits++; return c; }
  c = morno.get(k);
  if (c) { cacheHits++; morno.delete(k); guardarCache(k, c); return c; }
  cacheMisses++;
  c = tela(LADO, LADO); const g = c.getContext('2d');
  tmpImg ??= g.createImageData(LADO, LADO);
  tmpImg.data.set(montar(aparencia, eq || {}, q));
  g.putImageData(tmpImg, 0, 0);
  guardarCache(k, c);
  return c;
}

export const ATRASO_GOLPE_PESSOA = 50;
export const CICLO_BATIDA = 950;
export const CONTATO_BATIDA = 410;
export const CICLO_COLETA = 950;
export const CONTATO_COLETA = 520;

const ACOES = { corte: ['bater', 'machado'], mineracao: ['bater', 'picareta'], pesca: ['pescar'], oficio: ['oficio'], coleta: ['coleta'] };
const BATIDA = [[0, 0], [220, 1], [410, 2], [580, 3]]; // 0..220 prepara, 220..410 ergue, 410..580 contato Q19, 580..950 recolhe
/**
 * Quadro e ferramenta do momento. `golpe` e `ferido`: ms desde que deu e levou o último golpe. `acao`: a perícia em uso.
 * `fase` desencontra a respiração de quem está lado a lado. `tAcao`: ms desde o início determinístico da ação.
 */
export function poseDe(t, { anda = false, golpe = Infinity, ferido = Infinity, acao = '', morto = false, fase = 0, calmo = false, tAcao = null } = {}) {
  if (!pronto()) return { q: 0 };
  const Q = QUADROS;
  if (morto) return { q: Q.queda[0] };
  if (golpe < 360) return { q: Q.golpe[golpe < ATRASO_GOLPE_PESSOA ? 1 : golpe < 150 ? 2 : golpe < 250 ? 3 : 4] };
  if (ferido < 260) return { q: Q.dano[ferido < 130 ? 0 : 1] };
  if (anda) return { q: Q.andar[Math.floor(t / 90) % 6] };
  const a = ACOES[acao];
  if (a) {
    const [mov, ferramenta] = a;
    if (calmo) return { q: Q[mov][0], ferramenta };
    if (mov === 'bater') {
      const u = tAcao != null ? ((tAcao % CICLO_BATIDA) + CICLO_BATIDA) % CICLO_BATIDA : (t + fase * 170) % CICLO_BATIDA;
      return { q: Q[mov][BATIDA.findLast(([de]) => u >= de)[1]], ferramenta };
    }
    if (mov === 'pescar') return { q: Q[mov][Math.floor((tAcao != null ? tAcao : t) / 700 + (tAcao != null ? 0 : fase)) % 2], ferramenta };
    const u = tAcao != null ? ((tAcao % CICLO_COLETA) + CICLO_COLETA) % CICLO_COLETA : (t + fase * 170) % CICLO_COLETA;
    return { q: Q[mov][u < CONTATO_COLETA ? 0 : 1], ferramenta };
  }
  return { q: Q.parado[calmo ? 0 : Math.floor(t / 260 + fase) % 4] };
}

/** Desenha com a sola no pé da casa em (x, y), na escala Z. */
export function desenharPessoa(g, aparencia, eq, pose, x, y, Z, vira = false) {
  const l = LADO * Z, uso = pose.ferramenta ? { armadura: eq?.armadura, arma: eq?.arma, ferramenta: pose.ferramenta } : eq;
  const img = pessoa(aparencia, uso, pose.q), vara = pontaDaVara(pose.q);
  g.save(); g.translate(x + (vira ? 8 + LADO / 2 : 8 - LADO / 2) * Z, y + (16 - LADO + SOLA) * Z); if (vira) g.scale(-1, 1);
  g.drawImage(img, 0, 0, l, l);
  if (vara) { const [vx, vy] = vara; g.strokeStyle = '#fff6e0b0'; g.lineWidth = Math.max(1, Z / 3); g.beginPath(); g.moveTo(vx * Z, vy * Z); g.lineTo((vx + 2) * Z, (LADO - SOLA - 2) * Z); g.stroke(); }
  g.restore();
}

/** Cabeça e ombros, para miniaturas ampliadas pelo CSS. `lado`: 24 mostra o penteado inteiro; 18 e 16, só o rosto. */
export function busto(aparencia, armadura, lado = 24) {
  const c = tela(lado, lado); c.getContext('2d').drawImage(pessoa(aparencia, { armadura }), lado / 2 - 24, lado === 24 ? -8 : lado === 18 ? -11 : -13); return c;
}

/** Retrato de corpo inteiro com paisagem, em pixels de jogo: 48×44, ampliado pelo CSS. */
export function pintarRetrato(c, aparencia, equipado = {}, t = 0, andar = false) {
  c.width = 48; c.height = 44; const g = c.getContext('2d'), px = (x, y, l, a, cor) => { g.fillStyle = cor; g.fillRect(x, y, l, a); };
  ['#7fb4cf', '#93c2d3', '#aed2d6', '#cbe0d3'].forEach((cor, i) => px(0, i * 7, 48, 7, cor));
  for (let x = 0; x < 48; x++) { const m = Math.round(20 + Math.sin(x / 7) * 3 + Math.sin(x / 3 + 1)); px(x, m, 1, 20, '#7ba58c'); const n = Math.round(25 + Math.sin(x / 9 + 2) * 2); px(x, n, 1, 20, '#5f9159'); }
  px(0, 31, 48, 13, '#79ad52'); for (const [x, y] of [[4, 34], [11, 40], [38, 35], [43, 41], [31, 42], [7, 42]]) { px(x, y, 1, 2, '#5d9142'); px(x + 1, y + 1, 1, 1, '#a5cf6b'); }
  px(17, 37, 14, 3, '#5d9142'); px(19, 40, 10, 1, '#5d9142');
  desenharPessoa(g, aparencia, equipado, poseDe(t, { anda: andar, calmo: !t }), 16, 23, 1);
  return c;
}
