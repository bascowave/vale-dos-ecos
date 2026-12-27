// Peças da luta no Covil das Raízes:
// - covil_casulo.png (192x48, 4q 48x48, sola: 4 -> contorno inferior em y=44, ZERO clipping!)
// - covil_raiz.png   (192x48, 4q 48x48, sola: 5 -> contorno inferior em y=43, ZERO clipping!)
// - arte/covil/pecas.png (192x96, 4x2) + arte/covil/pecas.json
import { createRequire } from 'node:module';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const require = createRequire(import.meta.url);
const P = require('/home/gabedsam01/meus_projetos/vale-dos-ecos/.agents/plugins/vale-gamedev/skills/codixel/core/pixel.js');

const AQUI = path.dirname(fileURLToPath(import.meta.url));
const RAIZ = path.resolve(AQUI, '../..');
const S = 48;

const hex = (h) => {
  const n = parseInt(h.slice(1), 16);
  return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
};
const C = {
  ink: hex('#2a1b33'),
  b0: hex('#4e2e34'),
  b1: hex('#74453a'),
  b2: hex('#a26a48'),
  b3: hex('#d19a68'),
  b4: hex('#ebc18d'),
  g0: hex('#2f5d52'),
  g1: hex('#467f5a'),
  g2: hex('#6fa866'),
  g3: hex('#a9c45c'),
  f0: hex('#a33a35'),
  f1: hex('#ff6a2c'),
  f2: hex('#ff8a3c'),
  f3: hex('#ffd84a'),
  f4: hex('#ffe08a'),
  f5: hex('#fff6e0'),
};
const RAMP_BARK = [C.b0, C.b1, C.b2, C.b3, C.b4];
const RAMP_BACK = [C.b0, C.b0, C.b1, C.b2, C.b3];
const RAMP_MOSS = [C.g0, C.g1, C.g2, C.g3];
const INK_U32 = P.col(C.ink);
const LIGHT = [-0.52, -0.68, 0.52];

function composite(dst, src, ocl = true, oclCol = C.b0) {
  const oc = P.col(oclCol);
  for (let y = 1; y < S - 1; y++) {
    for (let x = 1; x < S - 1; x++) {
      const i = y * S + x;
      if (!(src.px[i] >>> 24)) continue;
      if (ocl) {
        const edge =
          !(src.px[i - 1] >>> 24) || !(src.px[i + 1] >>> 24) ||
          !(src.px[i - S] >>> 24) || !(src.px[i + S] >>> 24);
        if (edge && (
          (dst.px[i - 1] >>> 24) || (dst.px[i + 1] >>> 24) ||
          (dst.px[i - S] >>> 24) || (dst.px[i + S] >>> 24) || (dst.px[i] >>> 24)
        )) { dst.px[i] = oc; continue; }
      }
      dst.px[i] = src.px[i];
    }
  }
}

function despeckle4(buf, passes = 4) {
  for (let pass = 0; pass < passes; pass++) {
    const src = new Uint32Array(buf.px);
    let changed = 0;
    for (let y = 1; y < S - 1; y++) {
      for (let x = 1; x < S - 1; x++) {
        const i = y * S + x, c = src[i];
        if (!(c >>> 24)) continue;
        const n4 = [src[i - 1], src[i + 1], src[i - S], src[i + S]];
        if (!n4.every((v) => v >>> 24) || n4.includes(c)) continue;
        const cnt = new Map();
        for (const v of n4) cnt.set(v, (cnt.get(v) || 0) + 1);
        let best = n4[0], bestN = 0;
        for (const [v, k] of cnt) if (k > bestN) { bestN = k; best = v; }
        buf.px[i] = best;
        changed++;
      }
    }
    if (!changed) break;
  }
}

function finalize(src, maxY) {
  const out = new P.Buf(S, S);
  for (let y = 2; y < Math.min(S - 2, maxY); y++) {
    for (let x = 2; x < S - 2; x++) {
      const c = src.px[y * S + x];
      if ((c >>> 24) >= 128) out.px[y * S + x] = (c | 0xff000000) >>> 0;
    }
  }
  // Remove micro-ilhas soltas
  const cp = new Uint32Array(out.px);
  for (let y = 2; y < maxY; y++) {
    for (let x = 2; x < S - 2; x++) {
      const i = y * S + x;
      if (!(cp[i] >>> 24)) continue;
      if (!(cp[i - 1] >>> 24) && !(cp[i + 1] >>> 24) && !(cp[i - S] >>> 24) && !(cp[i + S] >>> 24)) out.px[i] = 0;
    }
  }
  // Contorno 1px #2a1b33 in-place (limite inferior exato em maxY!)
  const mask = new Uint32Array(out.px);
  for (let y = 1; y <= maxY; y++) {
    for (let x = 1; x < S - 1; x++) {
      const i = y * S + x;
      if (mask[i] >>> 24) continue;
      if ((mask[i - 1] >>> 24) || (mask[i + 1] >>> 24) || (mask[i - S] >>> 24) || (mask[i + S] >>> 24)) {
        out.px[i] = INK_U32;
      }
    }
  }
  despeckle4(out, 4);
  return out;
}

// ---------- Casulo (sola: 4 -> contorno inferior em y=44, anatomia <= 43) ----------
function drawCasulo(mode) {
  const buf = new P.Buf(S, S);
  const Y = 43;

  // Raízes-âncora firmes no chão
  const anc = new P.Buf(S, S);
  P.solid(anc, [
    P.cap(16, 36, 7, Y - 1, 3.8, 1.8),
    P.cap(20, 38, 14, Y - 1, 3.4, 1.9),
    P.cap(28, 38, 34, Y - 1, 3.4, 1.9),
    P.cap(32, 36, 41, Y - 1, 3.8, 1.8),
  ], RAMP_BACK, { k: 0.7, ambient: 0.24, light: LIGHT });
  composite(buf, anc, false);

  if (mode === 'aberto') {
    const cr = new P.Buf(S, S);
    P.solid(cr, [
      P.ell(24, 38, 11, 5.2, 0),
      P.cap(13, 38, 7, 21, 3.8, 1.5),
      P.cap(18, 38, 13, 25, 3.2, 1.3),
      P.cap(30, 38, 35, 25, 3.2, 1.3),
      P.cap(35, 38, 41, 20, 3.8, 1.5),
    ], RAMP_BARK, { k: 0.8, ambient: 0.25, light: LIGHT });
    // Interior escuro vazio
    cr.blob(24, 36, 7.5, C.b0, 1, 0, 0.45);
    // Broto verde intacto renascendo dentro
    const sp = new P.Buf(S, S);
    P.solid(sp, [
      P.cap(24, 37, 24, 31, 1.2, 0.9),
      P.ell(21, 30, 3.2, 1.8, -0.5),
      P.ell(27, 30, 3.2, 1.8, 0.5),
    ], RAMP_MOSS, { k: 0.8, ambient: 0.34, light: LIGHT });
    composite(cr, sp, false);
    composite(buf, cr, true, C.b0);
    return finalize(buf, 44);
  }

  const r = mode === 'pulsa' ? 1.1 : 0;
  const cy = 24;
  const body = new P.Buf(S, S);
  P.solid(body, [
    P.ell(24, cy, 12.2 + r, 15.8 + r, 0),
    P.ell(24, cy - 11, 7.2 + r * 0.5, 6.2, 0),
    P.ell(24, cy + 12, 10.2 + r * 0.5, 5.8, 0),
  ], RAMP_BARK, {
    k: 0.9,
    ambient: 0.24,
    light: LIGHT,
    shade: (x, y) => {
      const s = Math.sin((x - 24 + Math.sin(y * 0.24) * 2.1) * 0.72);
      if (s < -0.72) return 0.65;
      if (s > 0.62) return 1.16;
      return 1.0;
    },
  });

  // Faixas trançadas diagonais unindo as placas
  const bands = new P.Buf(S, S);
  P.solid(bands, [
    P.cap(13, 17, 35, 20, 1.9, 1.9),
    P.cap(13, 21, 35, 17, 1.5, 1.5),
    P.cap(12, 32, 36, 35, 2.0, 2.0),
    P.cap(13, 35, 35, 31, 1.6, 1.6),
  ], RAMP_BARK, { k: 0.5, ambient: 0.28, light: LIGHT });
  composite(body, bands, true, C.b0);

  // Janela/fenda interna acesa com silhueta encolhida clara de alguém preso!
  const rx = 5.4 + r * 0.7, ry = 8.4 + r * 0.7;
  body.blob(24, cy, Math.max(rx, ry) + 1.2, C.b0, 1, 0, ry / rx);
  for (let y = Math.floor(cy - ry); y <= Math.ceil(cy + ry); y++) {
    for (let x = Math.floor(24 - rx); x <= Math.ceil(24 + rx); x++) {
      const u = (x - 24) / rx, v = (y - cy) / ry;
      const d = u * u + v * v;
      if (d > 1) continue;
      const col =
        mode === 'pulsa'
          ? (d < 0.45 ? C.f5 : d < 0.78 ? C.f4 : C.f2)
          : (d < 0.3 ? C.f5 : d < 0.65 ? C.f3 : C.f1);
      body.pset(x, y, col);
    }
  }
  // Silhueta encolhida
  body.blob(24, cy - 3.2, 2.1, C.b0, 1, 0, 1.05);
  body.blob(24, cy + 2.8, 3.0, C.b0, 1, 0, 1.2);

  // Rachaduras orgânicas e quentes no estado 'rachado'
  if (mode === 'rachado') {
    const segs = [
      [14, 15, 17, 20], [17, 20, 19, 27], [19, 27, 16, 33],
      [32, 13, 30, 19], [30, 19, 34, 24], [34, 24, 31, 31],
      [21, 32, 23, 37],
    ];
    for (const [x0, y0, x1, y1] of segs) {
      body.line(x0, y0, x1, y1, C.f1, 2);
      body.line(x0, y0, x1, y1, C.f4, 1);
    }
    body.rect(10, 35, 13, 38, C.b3);
    body.rect(35, 36, 38, 39, C.b2);
  }

  // Musgo fofo + brotinho no topo e toque na base
  const moss = new P.Buf(S, S);
  P.solid(moss, [
    P.ell(28, 9, 4.4, 2.7, 0.25),
    P.ell(32, 12, 3.0, 2.0, 0.45),
    P.ell(19, 10, 3.2, 2.0, -0.35),
    P.ell(14, 37, 2.8, 1.7, -0.2),
    P.ell(33, 38, 2.5, 1.5, 0.25),
  ], RAMP_MOSS, { k: 0.9, ambient: 0.34, light: LIGHT });
  composite(body, moss, false);

  composite(buf, body, true, C.b0);
  return finalize(buf, 44);
}

// ---------- Raiz (sola: 5 -> contorno inferior em y=43, anatomia <= 42) ----------
function drawRaiz(mode) {
  const buf = new P.Buf(S, S);
  const Y = 42;

  if (mode === 'aviso') {
    // Fenda rachada incandescente clara no chão (elipse em perspectiva)
    const cx = 24, cy = 34;
    buf.blob(cx, cy, 15, C.b0, 1, 0, 0.48);
    buf.blob(cx, cy, 13, C.b1, 1, 0, 0.44);
    buf.blob(cx, cy, 10.5, C.f0, 1, 0, 0.4);
    buf.blob(cx, cy, 8, C.f1, 1, 0, 0.36);
    buf.blob(cx, cy, 5.2, C.f3, 1, 0, 0.32);
    buf.blob(cx, cy, 2.8, C.f5, 1, 0, 0.28);
    // Rachaduras quentes irradiando em estrela irregular
    const rays = [[-17, -2], [17, -1], [-14, 4], [13, 5], [-7, -7], [8, -6]];
    for (const [dx, dy] of rays) {
      buf.line(cx + dx * 0.4, cy + dy * 0.4, cx + dx, cy + dy, C.b0, 2);
      buf.line(cx + dx * 0.3, cy + dy * 0.3, cx + dx * 0.85, cy + dy * 0.85, C.f2, 1);
    }
    // Lascas de terra levantando
    buf.rect(11, 27, 13, 29, C.b2);
    buf.rect(35, 26, 37, 28, C.b3);
    buf.rect(22, 24, 24, 26, C.b2);
    return finalize(buf, 43);
  }

  // Base de terra/fenda unificando todas as raízes no chão
  const base = new P.Buf(S, S);
  base.blob(24, Y - 1, 17, C.b0, 1, 0, 0.28);
  if (mode === 'brota') base.blob(24, Y - 1, 10, C.f1, 1, 0, 0.25);
  composite(buf, base, false);

  const h = { brota: 19, fecha: 30, solta: 13 }[mode];
  const curve = { brota: 0.3, fecha: 0.9, solta: -0.45 }[mode];

  // Raízes traseiras
  const back = new P.Buf(S, S);
  const backDefs = [[14, 1, 0.9], [24, 0, 1.15], [34, -1, 0.95]];
  const bPrims = [];
  for (const [bx, s, hm] of backDefs) {
    const tx = bx + s * 10 * curve;
    const ty = Y - h * hm + 1;
    const mx = bx - s * 4.5;
    const my = Y - h * hm * 0.58;
    bPrims.push(P.cap(bx, Y - 1, mx, my, 2.9, 1.9), P.cap(mx, my, tx, ty, 1.9, 0.7));
  }
  P.solid(back, bPrims, RAMP_BACK, { k: 0.7, ambient: 0.22, light: LIGHT });
  composite(buf, back, false);

  // Raízes frontais afiadas (variando alturas para leitura natural!)
  const fr = new P.Buf(S, S);
  const frontDefs = [[9, 1, 0.88], [18, 1, 1.05], [30, -1, 1.02], [39, -1, 0.85]];
  const fPrims = [];
  for (const [bx, s, hm] of frontDefs) {
    const tx = bx + s * 13 * curve;
    const ty = Y - h * hm;
    const mx = bx - s * 4.8;
    const my = Y - h * hm * 0.6;
    fPrims.push(
      P.ell(bx, Y - 1.5, 3.5, 2.1, 0),
      P.cap(bx, Y - 1, mx, my, 3.3, 2.0),
      P.cap(mx, my, tx, ty, 2.0, 0.75)
    );
    if (mode !== 'solta') fPrims.push(P.cap(mx, my, mx - s * 4.2, my - 3.2, 1.5, 0.7));
  }
  // Anéis horizontais entrelaçando a gaiola no estado 'fecha'
  if (mode === 'fecha') {
    fPrims.push(
      P.cap(11, 24, 37, 24, 1.8, 1.8),
      P.cap(10, 32, 38, 32, 2.0, 2.0)
    );
  }
  P.solid(fr, fPrims, RAMP_BARK, { k: 0.75, ambient: 0.25, light: LIGHT });
  composite(buf, fr, true, C.b0);

  // Brotinho de musgo discreto nas raízes em 'fecha'
  if (mode === 'fecha') {
    const ms = new P.Buf(S, S);
    P.solid(ms, [P.ell(14, 23, 2.2, 1.5, 0), P.ell(34, 31, 2.0, 1.4, 0)], RAMP_MOSS, { k: 0.8, ambient: 0.34, light: LIGHT });
    composite(buf, ms, false);
  }

  return finalize(buf, 43);
}

const casuloFrames = ['inteiro', 'pulsa', 'rachado', 'aberto'].map(drawCasulo);
const raizFrames = ['aviso', 'brota', 'fecha', 'solta'].map(drawRaiz);

const casuloStrip = P.pack(casuloFrames, { cols: 4 });
const raizStrip = P.pack(raizFrames, { cols: 4 });
const grade = P.pack([...casuloFrames, ...raizFrames], { cols: 4 });

fs.writeFileSync(path.join(RAIZ, 'web/arte/covil_casulo.png'), P.png(casuloStrip));
fs.writeFileSync(path.join(RAIZ, 'web/arte/covil_raiz.png'), P.png(raizStrip));
fs.writeFileSync(path.join(AQUI, 'pecas.png'), P.png(grade));

const meta = {};
['inteiro', 'pulsa', 'rachado', 'aberto'].forEach((n, i) => { meta[`casulo_${n}`] = { x: i * S, y: 0, l: S, a: S, regiao: 'covil' }; });
['aviso', 'brota', 'fecha', 'solta'].forEach((n, i) => { meta[`raiz_${n}`] = { x: i * S, y: S, l: S, a: S, regiao: 'covil' }; });
fs.writeFileSync(path.join(AQUI, 'pecas.json'), JSON.stringify(meta, null, 1) + '\n');

// Auto-checagem
const inkCol = P.col(C.ink);
for (const [nome, frs] of [['covil_casulo', casuloFrames], ['covil_raiz', raizFrames]]) {
  let badOutline = 0, partial = 0, interior = 0, sp4 = 0, total = 0, sp8 = 0;
  const cols = new Set();
  const bbs = frs.map((fr) => {
    for (let y = 0; y < S; y++) for (let x = 0; x < S; x++) {
      const c = fr.px[y * S + x], a = c >>> 24;
      if (!a) continue;
      if (a !== 255) partial++;
      total++;
      cols.add(c);
      const n4 = [x > 0 ? fr.px[y * S + x - 1] : 0, x < S - 1 ? fr.px[y * S + x + 1] : 0, y > 0 ? fr.px[(y - 1) * S + x] : 0, y < S - 1 ? fr.px[(y + 1) * S + x] : 0];
      if (n4.some((v) => !(v >>> 24)) && c !== inkCol) badOutline++;
      if (n4.every((v) => v >>> 24)) { interior++; if (!n4.includes(c)) sp4++; }
      if (!n4.includes(c)) {
        const n8 = [...n4, x > 0 && y > 0 ? fr.px[(y - 1) * S + x - 1] : 0, x < S - 1 && y > 0 ? fr.px[(y - 1) * S + x + 1] : 0, x > 0 && y < S - 1 ? fr.px[(y + 1) * S + x - 1] : 0, x < S - 1 && y < S - 1 ? fr.px[(y + 1) * S + x + 1] : 0];
        if (!n8.includes(c)) sp8++;
      }
    }
    const b = P.bounds(fr);
    return `y=${b.y}..${b.y + b.h - 1}(botGap=${S - (b.y + b.h)})`;
  });
  console.log(`${nome}: ${S * 4}x${S} cores=${cols.size} partial=${partial} badOutline=${badOutline} speckle4=${((sp4 / interior) * 100).toFixed(2)}% sp8=${((sp8 / total) * 100).toFixed(2)}% ${bbs.join(' | ')}`);
}
