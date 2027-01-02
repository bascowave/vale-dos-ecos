// Personagens na tela: qual quadro mostrar, o desenho no mapa, as miniaturas e o retrato. Quem junta e pinta as peças é corpo.js.
import { OPCOES } from './aparencia.js';
import { LADO, QUADROS, SOLA, carregar, desenharArmaGrandeProcedural, montarParaCanvas, pontaDaVara, pronto } from './corpo.js';
import { getStatsGPU } from './gpu_paleta.js';
import { tela } from './pintura.js';

// As peças chegam antes da primeira tela. Sem elas o jogo ainda abre, com um boneco simples no lugar.
try {
  const r = await fetch('/arte/pessoa.bin'); if (!r.ok) throw new Error(`HTTP ${r.status}`);
  carregar(await new Response(r.body.pipeThrough(new DecompressionStream('gzip'))).arrayBuffer());
} catch (e) { console.warn('Personagens simplificados:', e.message); }

/** Quanto o personagem passa do topo da casa, em pixels, sem contar penteados altos. */
export const ACIMA = 9;
// Cache LRU em duas gerações: suporta ImageBitmap ocioso e fecha bitmaps descartados para não vazar VRAM.
const LIMITE_CACHE = typeof navigator !== 'undefined' && navigator.deviceMemory && navigator.deviceMemory <= 2 ? 2500 : 4000;
const MEIO_CACHE = LIMITE_CACHE >> 1;
const MAX_NOVOS_POR_QUADRO = 3;
const temBitmap = typeof createImageBitmap === 'function' && typeof ImageBitmap === 'function';
const agendarOcioso = typeof requestIdleCallback === 'function'
  ? fn => requestIdleCallback(fn, { timeout: 120 })
  : fn => setTimeout(() => fn({ timeRemaining: () => 4 }), 16);

let quente = new Map(), morno = new Map(), bonecoSimples = null, tmpImg = null;
let cacheHits = 0, cacheMisses = 0, bitmapsAtivos = 0;
let emQuadroRender = false, montagensNoQuadro = 0;
const filaBg = [], chavesNaFila = new Set(), filaBitmap = [], chavesBitmap = new Set();
let idleBgAgendado = false, idleBitmapAgendado = false;

const fecharEntrada = v => {
  if (temBitmap && v instanceof ImageBitmap) {
    try { v.close(); } catch { /* já fechado */ }
    bitmapsAtivos = Math.max(0, bitmapsAtivos - 1);
  }
};
const chaveDe = (aparencia, eq, q) => `${aparencia}|${eq?.armadura || ''}|${eq?.arma || ''}|${eq?.ferramenta || ''}|${q}`;
const buscarCache = k => {
  let c = quente.get(k);
  if (c) { cacheHits++; return c; }
  c = morno.get(k);
  if (c) { cacheHits++; morno.delete(k); guardarCache(k, c); return c; }
  return null;
};
const temEmCache = k => quente.has(k) || morno.has(k);

function guardarCache(k, c) {
  const prev = quente.get(k);
  if (prev && prev !== c) fecharEntrada(prev);
  if (quente.size >= MEIO_CACHE) {
    for (const v of morno.values()) fecharEntrada(v);
    morno = quente;
    quente = new Map();
  }
  quente.set(k, c);
}

function agendarConversaoBitmap(k, canvas) {
  if (!temBitmap || chavesBitmap.has(k)) return;
  chavesBitmap.add(k);
  filaBitmap.push({ k, canvas });
  if (idleBitmapAgendado) return;
  idleBitmapAgendado = true;
  agendarOcioso(processarFilaBitmap);
}

function processarFilaBitmap(deadline) {
  idleBitmapAgendado = false;
  let feitos = 0;
  while (filaBitmap.length && feitos < 4 && (!deadline || deadline.didTimeout || deadline.timeRemaining() > 1)) {
    const item = filaBitmap.shift();
    chavesBitmap.delete(item.k);
    if (quente.get(item.k) !== item.canvas && morno.get(item.k) !== item.canvas) continue;
    feitos++;
    createImageBitmap(item.canvas).then(bmp => {
      if (quente.get(item.k) === item.canvas) {
        quente.set(item.k, bmp);
        bitmapsAtivos++;
      } else if (morno.get(item.k) === item.canvas) {
        morno.set(item.k, bmp);
        bitmapsAtivos++;
      } else {
        try { bmp.close(); } catch { /* noop */ }
      }
    }).catch(() => { /* mantém canvas */ });
  }
  if (filaBitmap.length) {
    idleBitmapAgendado = true;
    agendarOcioso(processarFilaBitmap);
  }
}

function montarImediato(aparencia, eq, q, k) {
  cacheMisses++;
  const c = tela(LADO, LADO), g = c.getContext('2d');
  const out = montarParaCanvas(aparencia, eq || {}, q);
  if (out.modo === 'webgl' && out.origem) {
    g.drawImage(out.origem, 0, 0);
  } else if (out.pixels?.length === LADO * LADO * 4) {
    tmpImg ??= g.createImageData(LADO, LADO);
    tmpImg.data.set(out.pixels);
    g.putImageData(tmpImg, 0, 0);
  }
  guardarCache(k, c);
  agendarConversaoBitmap(k, c);
  return c;
}

function processarFilaBg(deadline) {
  idleBgAgendado = false;
  if (!pronto()) { filaBg.length = 0; chavesNaFila.clear(); return; }
  const inicio = performance.now();
  while (filaBg.length && performance.now() - inicio < 3 && (!deadline || deadline.didTimeout || deadline.timeRemaining() > 1)) {
    const item = filaBg.shift();
    chavesNaFila.delete(item.k);
    if (temEmCache(item.k)) continue;
    montarImediato(item.a, item.eq, item.q, item.k);
  }
  if (filaBg.length) {
    idleBgAgendado = true;
    agendarOcioso(processarFilaBg);
  }
}

function enfileirarUnico(aparencia, eq, q) {
  if (!pronto() || !aparencia) return;
  const k = chaveDe(aparencia, eq, q);
  if (temEmCache(k) || chavesNaFila.has(k) || filaBg.length >= 256) return;
  chavesNaFila.add(k);
  filaBg.push({ k, a: aparencia, eq: eq ? { armadura: eq.armadura, arma: eq.arma, ferramenta: eq.ferramenta } : {}, q });
  if (!idleBgAgendado) {
    idleBgAgendado = true;
    agendarOcioso(processarFilaBg);
  }
}

/** Agenda montagem de quadros de um personagem recém-chegado em segundo plano (sem travar a tela). */
export function enfileirarPreAquecimento(aparencia, eq = {}, quadros) {
  if (!pronto() || !aparencia) return;
  const lista = quadros ?? [
    ...(QUADROS.parado?.slice(0, 2) ?? [0]),
    ...(QUADROS.andar?.slice(0, 2) ?? []),
  ];
  for (const q of lista) enfileirarUnico(aparencia, eq, q);
}

/** Limita montagens inéditas síncronas durante o quadro principal (excedentes vão para segundo plano). */
export function iniciarQuadroRender() {
  emQuadroRender = true;
  montagensNoQuadro = 0;
}
export function encerrarQuadroRender() {
  emQuadroRender = false;
}

/** Fecha todos os ImageBitmap em cache e limpa filas (ex.: ao alternar GPU/CPU). */
export function limparCacheRender() {
  for (const v of quente.values()) fecharEntrada(v);
  for (const v of morno.values()) fecharEntrada(v);
  quente.clear();
  morno.clear();
  filaBg.length = 0;
  chavesNaFila.clear();
  filaBitmap.length = 0;
  chavesBitmap.clear();
}

export const statsCache = () => ({
  quente: quente.size,
  morno: morno.size,
  limite: LIMITE_CACHE,
  hits: cacheHits,
  misses: cacheMisses,
  bitmaps: bitmapsAtivos,
  filaPendente: filaBg.length,
  gpu: getStatsGPU(),
});

function obterBonecoSimples() {
  if (!bonecoSimples) {
    bonecoSimples = tela(LADO, LADO); const g = bonecoSimples.getContext('2d');
    for (const [cor, x, y, l, a] of [['#2a1b33', 18, 14, 12, 22], ['#d79a6a', 19, 15, 10, 9], ['#7a5aa8', 19, 24, 10, 7], ['#4a4a78', 19, 31, 10, 4]]) { g.fillStyle = cor; g.fillRect(x, y, l, a); }
  }
  return bonecoSimples;
}

/** Consulta pura do cache de personagem: nunca dispara montagem síncrona nem rouba o orçamento do quadro. */
export function pessoaEmCache(aparencia, eq = {}, q = 0) {
  if (!pronto() || !aparencia) return null;
  return buscarCache(chaveDe(aparencia, eq, q)) ?? (q !== 0 ? buscarCache(chaveDe(aparencia, eq, 0)) : null);
}

/** Um quadro de 48×48. `eq`: { armadura, arma, ferramenta }. O resultado é guardado: não desenhe por cima dele. */
export function pessoa(aparencia, eq = {}, q = 0) {
  if (!pronto()) return obterBonecoSimples();
  const k = chaveDe(aparencia, eq, q);
  const c = buscarCache(k);
  if (c) return c;
  if (emQuadroRender && montagensNoQuadro >= MAX_NOVOS_POR_QUADRO) {
    enfileirarUnico(aparencia, eq, q);
    const k0 = q !== 0 ? chaveDe(aparencia, eq, 0) : '';
    const reserva = k0 && buscarCache(k0);
    return reserva || obterBonecoSimples();
  }
  if (emQuadroRender) montagensNoQuadro++;
  return montarImediato(aparencia, eq, q, k);
}

export const ATRASO_GOLPE_PESSOA = 50;
export const CICLO_BATIDA = 950;
export const CONTATO_BATIDA = 410;
export const CICLO_COLETA = 950;
export const CONTATO_COLETA = 520;

/** Tabela declarativa de ciclos de animação (reaproveita quadros e frame holds sem inflar pessoa.bin). */
export const CICLOS = {
  parado: { base: 'parado', seq: [0, 0, 1, 2, 2, 3], ms: 220 },
  combate_parado: { base: 'parado', seq: [0, 1, 2, 3], ms: 150 },
  andar: { base: 'andar', seq: [0, 1, 2, 3, 4, 5], ms: 90 },
  golpe: { base: 'golpe', seq: [1, 2, 2, 3, 4], dur: 360 },
  golpe_reverso: { base: 'golpe', seq: [4, 3, 2, 2, 1], dur: 360 },
  bater: { base: 'bater', tempos: [[0, 0], [220, 1], [410, 2], [580, 3]] },
  comemorar: { base: 'parado', seq: [0, 1, 2, 3], ms: 120 },
};

const ACOES = { corte: ['bater', 'machado'], mineracao: ['bater', 'picareta'], pesca: ['pescar'], oficio: ['oficio'], coleta: ['coleta'] };

function quadroDoCiclo(nome, t, { fase = 0, calmo = false } = {}) {
  const c = CICLOS[nome], frames = QUADROS[c.base];
  if (!frames?.length) return 0;
  if (calmo) return frames[c.seq[0]] ?? frames[0];
  const n = c.seq.length;
  const idx = c.seq[((Math.floor(t / c.ms + fase) % n) + n) % n];
  return frames[idx] ?? frames[0];
}

/**
 * Quadro, ferramenta, movimento e progresso do golpe no momento. `golpe` e `ferido`: ms desde que deu e levou o último golpe.
 * `acao`: a perícia em uso. `fase` desencontra a respiração de quem está lado a lado. `tAcao`: ms desde o início determinístico da ação.
 */
export function poseDe(t, { anda = false, golpe = Infinity, ferido = Infinity, acao = '', morto = false, fase = 0, calmo = false, tAcao = null, emCombate = false, comemorando = false, combo = 0 } = {}) {
  if (!pronto()) return { q: 0, ferramenta: undefined, mov: 'parado', progressoGolpe: 0 };
  const Q = QUADROS;
  if (morto) return { q: Q.queda[0], ferramenta: undefined, mov: 'queda', progressoGolpe: 0 };
  if (golpe < CICLOS.golpe.dur) {
    const mov = combo
      ? ((combo & 1) ? 'golpe_reverso' : 'golpe')
      : ((Math.floor(Math.max(0, t - golpe) / CICLOS.golpe.dur) & 1) ? 'golpe_reverso' : 'golpe');
    const c = CICLOS[mov];
    let idxSeq = 0;
    if (golpe >= ATRASO_GOLPE_PESSOA) {
      const rest = c.seq.length - 1;
      const frac = (golpe - ATRASO_GOLPE_PESSOA) / Math.max(1, c.dur - ATRASO_GOLPE_PESSOA);
      idxSeq = 1 + Math.min(rest - 1, Math.floor(frac * rest));
    }
    const progressoGolpe = Math.max(0, Math.min(1, golpe / c.dur));
    return { q: Q[c.base][c.seq[idxSeq]], ferramenta: undefined, mov, progressoGolpe };
  }
  if (ferido < 260) return { q: Q.dano[ferido < 130 ? 0 : 1], ferramenta: undefined, mov: 'dano', progressoGolpe: 0 };
  if (anda) return { q: quadroDoCiclo('andar', t), ferramenta: undefined, mov: 'andar', progressoGolpe: 0 };
  if (comemorando) return { q: quadroDoCiclo('comemorar', t, { fase, calmo }), ferramenta: undefined, mov: 'comemorar', progressoGolpe: 0, calmo, tPose: t };
  const a = ACOES[acao];
  if (a) {
    const [mov, ferramenta] = a;
    if (calmo) return { q: Q[mov][0], ferramenta, mov, progressoGolpe: 0 };
    if (mov === 'bater') {
      const u = tAcao != null ? ((tAcao % CICLO_BATIDA) + CICLO_BATIDA) % CICLO_BATIDA : (t + fase * 170) % CICLO_BATIDA;
      const idx = CICLOS.bater.tempos.findLast(([de]) => u >= de)[1];
      return { q: Q[CICLOS.bater.base][idx], ferramenta, mov: 'bater', progressoGolpe: u / CICLO_BATIDA };
    }
    if (mov === 'pescar') return { q: Q[mov][Math.floor((tAcao != null ? tAcao : t) / 700 + (tAcao != null ? 0 : fase)) % 2], ferramenta, mov, progressoGolpe: 0 };
    const u = tAcao != null ? ((tAcao % CICLO_COLETA) + CICLO_COLETA) % CICLO_COLETA : (t + fase * 170) % CICLO_COLETA;
    return { q: Q[mov][u < CONTATO_COLETA ? 0 : 1], ferramenta, mov, progressoGolpe: 0 };
  }
  const mov = emCombate ? 'combate_parado' : 'parado';
  return { q: quadroDoCiclo(mov, t, { fase, calmo }), ferramenta: undefined, mov, progressoGolpe: 0 };
}

/** Desenha com a sola no pé da casa em (x, y), na escala Z. */
export function desenharPessoa(g, aparencia, eq, pose, x, y, Z, vira = false) {
  const l = LADO * Z, uso = pose.ferramenta ? { armadura: eq?.armadura, arma: eq?.arma, ferramenta: pose.ferramenta } : eq;
  const img = pessoa(aparencia, uso, pose.q), vara = pontaDaVara(pose.q);
  const pulo = pose.mov === 'comemorar' && !pose.calmo ? Math.round(Math.abs(Math.sin((pose.tPose ?? 0) / 150)) * 2) * Z : 0;
  g.save(); g.translate(x + (vira ? 8 + LADO / 2 : 8 - LADO / 2) * Z, y + (16 - LADO + SOLA) * Z - pulo); if (vira) g.scale(-1, 1);
  g.drawImage(img, 0, 0, l, l);
  if (vara) { const [vx, vy] = vara; g.strokeStyle = '#fff6e0b0'; g.lineWidth = Math.max(1, Z / 3); g.beginPath(); g.moveTo(vx * Z, vy * Z); g.lineTo((vx + 2) * Z, (LADO - SOLA - 2) * Z); g.stroke(); }
  g.restore();
  if (pose.mov === 'golpe' || pose.mov === 'golpe_reverso') {
    const corDetalheHex = aparencia?.[9] > 0 ? (OPCOES.corDetalhe[aparencia[9]]?.[1] || '') : '';
    desenharArmaGrandeProcedural(g, eq?.arma, pose, x, y, Z, vira, corDetalheHex);
  }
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
