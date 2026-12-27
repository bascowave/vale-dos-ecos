// Lanterneira de Gelo (Luzia) — chefe da Mina Congelada (v2).
// Quadros: 24 × (128×128), virada para a direita, sola em y=103 (bbox bottom=104, sola=24 no jogo).
// 0-3 parado, 4-9 ronda pesada (pendulo real na neve), 10-15 chicote pendular + choque termico xadrez,
// 16 dano, 17-18 apagão, 19-20 lanterna rachada, 21 crava, 22-23 queda.
// Execução: node arte/mina/lanterneira.mjs [--sheet p] [--grid p] [--gif p] [--previa p] [--brain dir]

import { createRequire } from 'node:module';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const require = createRequire(import.meta.url);
const __dirname = path.dirname(fileURLToPath(import.meta.url));
const ROOT = path.resolve(__dirname, '..', '..');
const P = require(path.join(ROOT, '.agents/plugins/vale-gamedev/skills/codixel/core/pixel.js'));

const L = 128;
const N_FRAMES = 24;
const Y_SOLA_OUT = 103; // linha do contorno inferior (#2a1b33) -> bbox[3]=104 -> sola = 128-104 = 24
const Y_SOLA_IN = 102;  // linha interna mais baixa da sola/base
const SAFE_MIN_X = 4;
const SAFE_MAX_X = 123;
const SAFE_MIN_Y = 4;
const SAFE_MAX_Y = Y_SOLA_IN;

const hx = (s) => {
  const n = parseInt(s.slice(1), 16);
  return P.rgb((n >> 16) & 255, (n >> 8) & 255, n & 255);
};
const toCol = (c) => (typeof c === 'number' ? c : hx(c));

const TINTA = '#2a1b33';
const TINTA_U32 = hx(TINTA);

// Paleta mestre ENXUTA (27 cores <= 28; todas >= lum #2a1b33; zero #000000, #ffffff, #1c2747, #7fe0c0, #7fe3c4)
const MASTER_HEX = [
  '#2a1b33', // 0 tinta/contorno universal
  // Casaco / gelo sombra / vidro apagado (4)
  '#2f4468', '#466896', '#6b96c4', '#a3cbe3',
  // Gola / pele fria / gelo claro / neve / trança (4)
  '#8fb3cc', '#c3dfee', '#e6f6fb', '#f6fafc',
  // Rim-light glacial / olhos apagados (1)
  '#cdeeff',
  // Choque térmico / xadrez glacial saturado (2)
  '#3f8cb8', '#6bd6ec',
  // Chapéu / metal / fumaça (4)
  '#4d465e', '#645d73', '#8b8494', '#b4aebd',
  // Couro / madeira / corda / sola (4)
  '#4f3023', '#6e4128', '#9a6238', '#c98a4e',
  // Latão (3)
  '#9c6522', '#b97a26', '#f2b63d',
  // Luz quente / fogo / vela / olhos acesos (3)
  '#f08a3c', '#ffe08a', '#fff6e0',
  // Rosto quente / cera (1)
  '#f0dcb8',
];
const MASTER_RGB = MASTER_HEX.map((s) => {
  const n = parseInt(s.slice(1), 16);
  return [(n >> 16) & 255, (n >> 8) & 255, n & 255, hx(s)];
});

const HEX_PAL = {
  coat: ['#2f4468', '#466896', '#6b96c4', '#a3cbe3'],
  coatBack: ['#2f4468', '#466896', '#6b96c4'],
  tunic: ['#2f4468', '#466896', '#6b96c4'],
  fur: ['#8fb3cc', '#c3dfee', '#e6f6fb', '#f6fafc'],
  hair: ['#6b96c4', '#8fb3cc', '#c3dfee', '#e6f6fb'],
  skin: ['#8fb3cc', '#c3dfee', '#e6f6fb', '#f6fafc'],
  skinWarm: ['#c3dfee', '#e6f6fb', '#f0dcb8', '#fff6e0'],
  iceDark: '#466896',
  iceDeep: '#3f8cb8',
  iceMid: '#6b96c4',
  iceCyan: '#6bd6ec',
  iceLight: '#a3cbe3',
  iceRim: '#cdeeff',
  iceBright: '#e6f6fb',
  iceSpec: '#f6fafc',
  hat: ['#4d465e', '#645d73', '#8b8494', '#b4aebd'],
  leather: ['#4f3023', '#6e4128', '#9a6238', '#c98a4e'],
  bootSole: '#4d465e',
  wood: ['#4f3023', '#6e4128', '#9a6238', '#c98a4e'],
  metal: ['#4d465e', '#645d73', '#8b8494', '#b4aebd'],
  brass: ['#6e4128', '#9c6522', '#b97a26', '#f2b63d', '#ffe08a'],
  fire: ['#b97a26', '#f08a3c', '#f2b63d', '#ffe08a', '#fff6e0'],
  glassOff: ['#2f4468', '#466896', '#6b96c4', '#8fb3cc'],
  smoke: ['#645d73', '#8b8494', '#b4aebd', '#cdeeff'],
  rope: ['#6e4128', '#9a6238', '#c98a4e'],
  rim: '#cdeeff',
  rimSoft: '#8fb3cc',
  rimWarm: '#ffe08a',
  rimAmber: '#f08a3c',
  eyeLit: '#ffe08a',
  eyeLitCore: '#fff6e0',
  eyeOff: '#cdeeff',
  eyeOffCore: '#e6f6fb',
  wax: ['#c98a4e', '#f0dcb8', '#fff6e0'],
};

const PAL = Object.fromEntries(
  Object.entries(HEX_PAL).map(([k, v]) => [k, Array.isArray(v) ? v.map(hx) : hx(v)])
);

const { clamp, lerp } = P;
const ri = Math.round;

function putSafe(buf, x, y, colU32) {
  const ix = ri(x), iy = ri(y);
  if (ix < SAFE_MIN_X || ix > SAFE_MAX_X || iy < SAFE_MIN_Y || iy > SAFE_MAX_Y) return;
  buf.px[iy * buf.w + ix] = toCol(colU32);
}

function drawPolySafe(buf, pts, hex) {
  const c = toCol(hex);
  let y0 = 1e9, y1 = -1e9;
  for (const [, y] of pts) {
    if (y < y0) y0 = y;
    if (y > y1) y1 = y;
  }
  y0 = Math.max(SAFE_MIN_Y, Math.floor(y0));
  y1 = Math.min(SAFE_MAX_Y, Math.ceil(y1));
  const xs = [];
  for (let y = y0; y <= y1; y++) {
    const sy = y + 0.5;
    xs.length = 0;
    for (let i = 0; i < pts.length; i++) {
      const a = pts[i], b = pts[(i + 1) % pts.length];
      if ((a[1] <= sy && b[1] > sy) || (b[1] <= sy && a[1] > sy)) {
        xs.push(a[0] + ((sy - a[1]) / (b[1] - a[1])) * (b[0] - a[0]));
      }
    }
    xs.sort((a, b) => a - b);
    for (let i = 0; i + 1 < xs.length; i += 2) {
      const x0 = Math.max(SAFE_MIN_X, Math.round(xs[i]));
      const x1 = Math.min(SAFE_MAX_X, Math.round(xs[i + 1]));
      for (let x = x0; x <= x1; x++) buf.px[y * buf.w + x] = c;
    }
  }
}

function drawLineSafe(buf, x0, y0, x1, y1, hex, thick = 1) {
  const c = toCol(hex);
  const steps = Math.max(1, Math.ceil(Math.hypot(x1 - x0, y1 - y0) * 2));
  const r = Math.max(0, (thick - 1) / 2);
  for (let i = 0; i <= steps; i++) {
    const t = i / steps;
    const cx = lerp(x0, x1, t), cy = lerp(y0, y1, t);
    if (thick <= 1) {
      putSafe(buf, cx, cy, c);
    } else {
      for (let dy = -Math.ceil(r); dy <= Math.ceil(r); dy++) {
        for (let dx = -Math.ceil(r); dx <= Math.ceil(r); dx++) {
          if (dx * dx + dy * dy <= r * r + 0.15) putSafe(buf, cx + dx, cy + dy, c);
        }
      }
    }
  }
}

function drawCapsuleSolid(buf, x0, y0, x1, y1, r0, r1, cols, opts = {}) {
  P.solid(buf, [P.cap(x0, y0, x1, y1, r0, r1)], cols, opts);
}

function drawDisk(buf, cx, cy, rx, ry, hex) {
  const c = toCol(hex);
  for (let y = Math.floor(cy - ry); y <= Math.ceil(cy + ry); y++) {
    for (let x = Math.floor(cx - rx); x <= Math.ceil(cx + rx); x++) {
      const u = (x - cx) / Math.max(0.5, rx);
      const v = (y - cy) / Math.max(0.5, ry);
      if (u * u + v * v <= 1) putSafe(buf, x, y, c);
    }
  }
}

// Cristal de gelo facetado (ombro / geada)
function drawCrystal(buf, bx, by, len, baseW, ang, litRight = false) {
  const dx = Math.sin(ang), dy = -Math.cos(ang);
  const nx = Math.cos(ang), ny = Math.sin(ang);
  const tipX = bx + dx * len, tipY = by + dy * len;
  const shX = bx + dx * len * 0.42, shY = by + dy * len * 0.42;
  const leftBase = [bx - nx * baseW, by - ny * baseW];
  const rightBase = [bx + nx * baseW, by + ny * baseW];
  const leftMid = [shX - nx * baseW * 0.82, shY - ny * baseW * 0.82];
  const rightMid = [shX + nx * baseW * 0.72, shY + ny * baseW * 0.72];
  const ridgeBase = [bx + nx * baseW * (litRight ? -0.15 : 0.12), by + ny * baseW * (litRight ? -0.15 : 0.12)];
  const ridgeMid = [shX + nx * baseW * (litRight ? -0.08 : 0.08), shY + ny * baseW * (litRight ? -0.08 : 0.08)];
  const tip = [tipX, tipY];

  drawPolySafe(buf, [leftBase, leftMid, tip, ridgeMid, ridgeBase], litRight ? PAL.iceMid : PAL.iceBright);
  drawPolySafe(buf, [ridgeBase, ridgeMid, tip, rightMid, rightBase], litRight ? PAL.iceBright : PAL.iceDark);
  const midPts = litRight
    ? [ridgeBase, ridgeMid, tip, [shX + nx * baseW * 0.35, shY + ny * baseW * 0.35], [bx + nx * baseW * 0.35, by + ny * baseW * 0.35]]
    : [leftBase, leftMid, tip, [shX - nx * baseW * 0.25, shY - ny * baseW * 0.25], [bx - nx * baseW * 0.25, by - ny * baseW * 0.25]];
  drawPolySafe(buf, midPts, PAL.iceLight);
  drawLineSafe(buf, ridgeBase[0], ridgeBase[1], tipX, tipY, PAL.iceSpec, 1);
  if (len >= 12) {
    drawLineSafe(buf, bx - nx * baseW * 0.2, by - ny * baseW * 0.2, tipX, tipY, litRight ? PAL.iceLight : PAL.iceSpec, 1);
  }
}

// Estalagmite facetada no chão (base sempre em Y_SOLA_IN)
function drawStalagmite(buf, cx, h, w, lean = 0, litFromLeft = true) {
  const by = Y_SOLA_IN;
  const tipX = cx + lean;
  const tipY = Math.max(SAFE_MIN_Y + 4, by - h);
  const midY = by - h * 0.56;
  const lBase = [cx - w, by];
  const rBase = [cx + w, by];
  const lMid = [cx - w * 0.68 + lean * 0.42, midY];
  const rMid = [cx + w * 0.64 + lean * 0.42, midY];
  const rdgBase = [cx + (litFromLeft ? -w * 0.1 : w * 0.1), by];
  const rdgMid = [cx + lean * 0.48 + (litFromLeft ? -w * 0.06 : w * 0.06), midY];
  const tip = [tipX, tipY];

  drawPolySafe(buf, [lBase, lMid, tip, rdgMid, rdgBase], litFromLeft ? PAL.iceBright : PAL.iceMid);
  drawPolySafe(buf, [rdgBase, rdgMid, tip, rMid, rBase], litFromLeft ? PAL.iceDark : PAL.iceLight);
  drawPolySafe(buf, [rdgBase, rdgMid, tip, [cx + w * 0.28 + lean * 0.42, midY], [cx + w * 0.35, by]], litFromLeft ? PAL.iceDeep : PAL.iceBright);
  drawLineSafe(buf, rdgBase[0], rdgBase[1], tipX, tipY, PAL.iceSpec, 1);
  drawPolySafe(buf, [[cx - w - 2, by], [cx - w + 1, by - 3], [cx + w - 1, by - 2], [cx + w + 2, by]], PAL.fur[3]);
  drawLineSafe(buf, cx - w - 2, by, cx + w + 2, by, PAL.fur[1], 1);
}

// Estrela/losango de faísca limpa em clusters 2×2 (zero speckle!)
function drawSpark(buf, x, y, size, colMain, colCore) {
  const ix = ri(x), iy = ri(y);
  const c = toCol(colMain), cc = toCol(colCore);
  if (size <= 1) {
    putSafe(buf, ix, iy, cc);
    putSafe(buf, ix + 1, iy, c);
    putSafe(buf, ix, iy + 1, c);
    putSafe(buf, ix + 1, iy + 1, cc);
  } else {
    putSafe(buf, ix, iy, cc);
    putSafe(buf, ix + 1, iy, cc);
    putSafe(buf, ix, iy + 1, cc);
    putSafe(buf, ix + 1, iy + 1, cc);
    putSafe(buf, ix - 1, iy, c);
    putSafe(buf, ix - 1, iy + 1, c);
    putSafe(buf, ix + 2, iy, c);
    putSafe(buf, ix + 2, iy + 1, c);
    putSafe(buf, ix, iy - 1, c);
    putSafe(buf, ix + 1, iy - 1, c);
    putSafe(buf, ix, iy + 2, c);
    putSafe(buf, ix + 1, iy + 2, c);
  }
}

// Estrela dramática de 4 pontas (q12 aviso do lampião + núcleo solar q14)
function drawFourPointStar(buf, cx, cy, rx, ry, w, colOuter, colMid, colCore) {
  // Halo losango
  drawPolySafe(buf, [
    [cx, cy - ry],
    [cx + w * 1.4, cy - w * 1.4],
    [cx + rx, cy],
    [cx + w * 1.4, cy + w * 1.4],
    [cx, cy + ry],
    [cx - w * 1.4, cy + w * 1.4],
    [cx - rx, cy],
    [cx - w * 1.4, cy - w * 1.4],
  ], colOuter);
  // Estrela intermediária
  drawPolySafe(buf, [
    [cx, cy - ry * 0.78],
    [cx + w, cy - w],
    [cx + rx * 0.78, cy],
    [cx + w, cy + w],
    [cx, cy + ry * 0.78],
    [cx - w, cy + w],
    [cx - rx * 0.78, cy],
    [cx - w, cy - w],
  ], colMid);
  // Núcleo branco-quente
  drawPolySafe(buf, [
    [cx, cy - ry * 0.50],
    [cx + w * 0.68, cy - w * 0.68],
    [cx + rx * 0.50, cy],
    [cx + w * 0.68, cy + w * 0.68],
    [cx, cy + ry * 0.50],
    [cx - w * 0.68, cy + w * 0.68],
    [cx - rx * 0.50, cy],
    [cx - w * 0.68, cy - w * 0.68],
  ], colCore);
}

// Caco voador (vidro ou gelo ou luz)
function drawShard(buf, cx, cy, len, wid, ang, cLight, cDark) {
  const dx = Math.cos(ang), dy = Math.sin(ang);
  const nx = -dy, ny = dx;
  const p0 = [cx - dx * len * 0.4, cy - dy * len * 0.4];
  const p1 = [cx + nx * wid, cy + ny * wid];
  const p2 = [cx + dx * len, cy + dy * len];
  const p3 = [cx - nx * wid * 0.75, cy - ny * wid * 0.75];
  drawPolySafe(buf, [p0, p1, p2], cLight);
  drawPolySafe(buf, [p0, p2, p3], cDark);
}

// Fio de fumaça fria curvo (para apagão / queda)
function drawSmokeTrail(buf, x, y, h, phase = 0, width = 1.6) {
  const steps = Math.max(8, h * 2);
  for (let i = 0; i <= steps; i++) {
    const t = i / steps;
    const sx = x + Math.sin(t * 4.6 + phase) * (2.2 + t * 2.8) + t * 2.4;
    const sy = y - t * h;
    const r = width * (0.7 + 0.55 * Math.sin(t * Math.PI));
    const col = t < 0.35 ? PAL.smoke[3] : t < 0.7 ? PAL.smoke[2] : PAL.smoke[1];
    drawDisk(buf, sx, sy, r, r * 0.85, col);
  }
}

// Neve chutada na barra (Y_SOLA_IN) para locomoção pesada q4-9 (ancorada firme no chão!)
function drawSnowKick(buf, kick) {
  if (!kick) return;
  const { x, dir = -1, power = 1 } = kick;
  // Base colada na sola Y_SOLA_IN sem parecer bloco flutuante
  drawDisk(buf, x, Y_SOLA_IN - 0.5, 4.0 + power * 1.5, 1.5, PAL.fur[2]);
  drawDisk(buf, x + dir * 2, Y_SOLA_IN - 1.4, 2.6 + power * 0.8, 1.2, PAL.fur[3]);
  // Respingos pequenos erguidos logo atrás
  drawDisk(buf, x + dir * 5.2, Y_SOLA_IN - 2.6, 1.8 + power * 0.4, 1.4, PAL.fur[3]);
  drawDisk(buf, x + dir * 8.0, Y_SOLA_IN - 3.8, 1.2, 1.1, PAL.iceRim);
}

// Placa geométrica de piso de gelo em xadrez (para q14 choque térmico e q15 assentamento)
function drawCheckeredIcePlate(buf, cx, cy, w, h, rot, lightA, lightB, edgeCol, thick = 3) {
  const ca = Math.cos(rot), sa = Math.sin(rot);
  const tr = (ux, uy) => [cx + ux * ca - uy * sa, cy + ux * sa + uy * ca];
  const corners = [tr(-w, -h), tr(w, -h), tr(w, h), tr(-w, h)];
  const midT = tr(0, -h), midB = tr(0, h), midL = tr(-w, 0), midR = tr(w, 0), midC = tr(0, 0);

  // Espessura lateral (efeito 3D de placa arrancada do piso)
  if (thick > 0) {
    const off = [0, thick];
    const b0 = [corners[2][0] + off[0], corners[2][1] + off[1]];
    const b1 = [corners[3][0] + off[0], corners[3][1] + off[1]];
    const b2 = [corners[1][0] + off[0], corners[1][1] + off[1]];
    drawPolySafe(buf, [corners[3], corners[2], b0, b1], PAL.iceDark);
    drawPolySafe(buf, [corners[1], corners[2], b0, b2], PAL.iceDeep);
  }

  // 4 quadrantes alternando claro / azul-gelo (leitura instantânea de XADREZ!)
  drawPolySafe(buf, [corners[0], midT, midC, midL], lightA);
  drawPolySafe(buf, [midT, corners[1], midR, midC], lightB);
  drawPolySafe(buf, [midL, midC, midB, corners[3]], lightB);
  drawPolySafe(buf, [midC, midR, corners[2], midB], lightA);

  // Arestas cristalinas nítidas (sem misturar)
  drawLineSafe(buf, corners[0][0], corners[0][1], corners[1][0], corners[1][1], edgeCol, 1);
  drawLineSafe(buf, corners[0][0], corners[0][1], corners[3][0], corners[3][1], edgeCol, 1);
  drawLineSafe(buf, midT[0], midT[1], midB[0], midB[1], PAL.iceDark, 1);
  drawLineSafe(buf, midL[0], midL[1], midR[0], midR[1], PAL.iceDark, 1);
}

// Linhas azuis de rachadura em xadrez no piso à frente (q12 aviso!)
function drawFloorCheckCracks(buf, x0, x1) {
  for (let i = 0; i < 6; i++) {
    const px = lerp(x0, x1, i / 5.2);
    const nextX = lerp(x0, x1, (i + 1) / 5.2);
    drawPolySafe(buf, [
      [px, 95],
      [nextX, 95],
      [nextX - 2, 102],
      [px - 2, 102],
    ], i % 2 === 0 ? PAL.iceCyan : PAL.iceDeep);
  }
  // Linhas nítidas cruzadas em perspectiva
  drawLineSafe(buf, x0, 95, x1, 95, PAL.iceSpec, 1);
  drawLineSafe(buf, x0 - 1, 98, x1 - 1, 98, PAL.iceBright, 1);
  drawLineSafe(buf, x0 - 2, 101, x1 - 2, 101, PAL.iceCyan, 1);
  for (let i = 0; i <= 5; i++) {
    const px = lerp(x0, x1, i / 5);
    drawLineSafe(buf, px + 1, 94, px - 3, 102, PAL.iceSpec, 1);
  }
  drawSpark(buf, (x0 + x1) / 2, 92, 1, PAL.iceCyan, PAL.iceSpec);
  drawSpark(buf, x1 - 8, 93, 0, PAL.iceCyan, PAL.iceSpec);
}

// Geada subindo pela haste de madeira da vara (q10 recolhe)
function drawFrostOnStaff(buf, x0, y0, x1, y1) {
  for (let i = 0; i <= 4; i++) {
    const t = 0.14 + i * 0.15;
    const fx = lerp(x0, x1, t), fy = lerp(y0, y1, t);
    drawCrystal(buf, fx, fy, 4.5 + (i % 2) * 2.5, 1.8, (i % 2 === 0 ? -0.95 : 0.85), i % 2 === 1);
  }
  drawLineSafe(buf, lerp(x0, x1, 0.08), lerp(y0, y1, 0.08), lerp(x0, x1, 0.72), lerp(y0, y1, 0.72), PAL.iceCyan, 1);
}

// Trilha curva de brasas douradas atrás do arco pendular (q11 carrega)
function drawEmberArc(buf, pts) {
  if (!pts || pts.length < 2) return;
  for (let i = 0; i < pts.length - 1; i++) {
    const a = pts[i], b = pts[i + 1];
    const t = i / (pts.length - 1);
    const col = t > 0.65 ? PAL.fire[4] : t > 0.35 ? PAL.fire[3] : PAL.fire[1];
    drawLineSafe(buf, a[0], a[1], b[0], b[1], col, t > 0.55 ? 3.2 : 2.2);
  }
  for (let i = 0; i < pts.length; i++) {
    drawSpark(buf, pts[i][0] + (i % 2 === 0 ? -3 : 2), pts[i][1] + (i < 2 ? 3 : -2), i >= pts.length - 2 ? 1 : 0, PAL.fire[1], PAL.fire[4]);
  }
}

// Chicoteada horizontal centrífuga: faixa/smear atrás do corpo + ponta ciano à frente (q13)
// NÃO cobre rosto nem peito dela, nem o lampião hexagonal!
function drawThermalWhipSmearBack(buf, xStart, xEnd, yMid) {
  const segs = 10;
  const yPtsTop = [];
  const yPtsBot = [];
  for (let i = 0; i <= segs; i++) {
    const t = i / segs;
    const x = lerp(xStart, xEnd, t);
    const yOff = -Math.sin(t * Math.PI) * 5 + (1 - t) * 3;
    const halfH = lerp(1.5, 6.2, Math.sin(t * Math.PI * 0.85));
    yPtsTop.push([x, yMid + yOff - halfH]);
    yPtsBot.push([x, yMid + yOff + halfH]);
  }
  for (let i = 0; i < segs; i++) {
    const t = i / (segs - 1);
    const quad = [yPtsTop[i], yPtsTop[i + 1], yPtsBot[i + 1], yPtsBot[i]];
    const colOut = t < 0.52 ? PAL.fire[1] : t < 0.78 ? PAL.fire[3] : PAL.iceCyan;
    drawPolySafe(buf, quad, colOut);

    const mTopA = lerp(yPtsTop[i][1], yPtsBot[i][1], 0.30);
    const mBotA = lerp(yPtsTop[i][1], yPtsBot[i][1], 0.70);
    const mTopB = lerp(yPtsTop[i + 1][1], yPtsBot[i + 1][1], 0.30);
    const mBotB = lerp(yPtsTop[i + 1][1], yPtsBot[i + 1][1], 0.70);
    const colCore = t < 0.35 ? PAL.fire[3] : t < 0.75 ? PAL.fire[4] : PAL.iceBright;
    drawPolySafe(buf, [
      [yPtsTop[i][0], mTopA],
      [yPtsTop[i + 1][0], mTopB],
      [yPtsBot[i + 1][0], mBotB],
      [yPtsBot[i][0], mBotA],
    ], colCore);
  }
  // Linhas horizontais de chicote no ar atrás
  drawLineSafe(buf, xStart + 4, yMid - 10, xEnd - 10, yMid - 11, PAL.fire[3], 1.5);
  drawLineSafe(buf, xStart + 10, yMid + 11, xEnd - 8, yMid + 9, PAL.fire[1], 1.5);
  drawSpark(buf, xStart + 10, yMid - 7, 1, PAL.fire[1], PAL.fire[4]);
}

function drawThermalWhipSmearFront(buf, xLantern, yMid) {
  // Cone/ponta ciano glacial rasgando o ar à frente e abaixo/acima do lampião (sem tampar o vidro!)
  drawLineSafe(buf, xLantern - 16, yMid + 12, xLantern + 10, yMid + 10, PAL.fire[3], 2);
  drawLineSafe(buf, xLantern - 12, yMid - 12, xLantern + 14, yMid - 11, PAL.iceCyan, 2);
  // Estilhaço horizontal de choque térmico à direita do lampião (x=108..122)
  drawPolySafe(buf, [
    [xLantern + 9, yMid - 8],
    [xLantern + 22, yMid - 1],
    [xLantern + 9, yMid + 6],
    [xLantern + 13, yMid - 1],
  ], PAL.iceCyan);
  drawPolySafe(buf, [
    [xLantern + 11, yMid - 4],
    [xLantern + 19, yMid - 1],
    [xLantern + 11, yMid + 2],
  ], PAL.iceSpec);
  drawSpark(buf, xLantern + 12, yMid + 11, 1, PAL.iceCyan, PAL.iceSpec);
  drawSpark(buf, xLantern - 8, yMid - 15, 0, PAL.fire[3], PAL.fire[4]);
}

// Choque térmico da Mina (q14): clarão solar + placas geométricas de gelo em xadrez + estilhaços radiais!
function drawThermalCheckBurst(buf, lanternX, lanternY) {
  // 1) Base de gelo rachado no piso (x=68..122, y=97..102)
  drawPolySafe(buf, [
    [68, 102], [74, 97], [116, 97], [122, 102],
  ], PAL.iceDeep);
  for (let i = 0; i < 6; i++) {
    const px = 71 + i * 8;
    drawPolySafe(buf, [
      [px, 98], [px + 7, 98], [px + 5, 102], [px - 2, 102],
    ], i % 2 === 0 ? PAL.iceBright : PAL.iceCyan);
  }
  drawLineSafe(buf, 68, 102, 122, 102, PAL.fur[3], 1);

  // 2) Estilhaços radiais saindo do ponto de choque (x=96, y=72) — contraste ouro vs ciano!
  const burstX = 95, burstY = 72;
  const shards = [
    [76, 40, 12, 3.2, -2.15, PAL.iceSpec, PAL.iceCyan],
    [88, 30, 14, 3.4, -1.78, PAL.iceBright, PAL.iceDeep],
    [104, 31, 13, 3.2, -1.25, PAL.iceSpec, PAL.iceCyan],
    [116, 44, 12, 3.0, -0.78, PAL.iceBright, PAL.iceDeep],
    [117, 68, 11, 2.8, -0.18, PAL.iceSpec, PAL.iceCyan],
    [74, 66, 9, 2.4, -2.65, PAL.fire[4], PAL.fire[1]],
    [109, 83, 10, 2.6, 0.35, PAL.iceCyan, PAL.iceDark],
  ];
  for (const [sx, sy, sl, sw, sa, cl, cd] of shards) {
    drawShard(buf, sx, sy, sl, sw, sa, cl, cd);
  }

  // 3) Placas geométricas de piso de gelo em XADREZ explodindo para o alto (x=72..120, y=34..98)!
  drawCheckeredIcePlate(buf, 110, 44, 8.5, 7.5, 0.42, PAL.iceSpec, PAL.iceDeep, PAL.iceCyan, 2);
  drawCheckeredIcePlate(buf, 83, 76, 8.5, 7.5, -0.35, PAL.iceBright, PAL.iceDeep, PAL.iceCyan, 3);
  drawCheckeredIcePlate(buf, 108, 82, 10.5, 8.5, 0.28, PAL.iceSpec, PAL.iceDeep, PAL.iceCyan, 3);
  drawCheckeredIcePlate(buf, 94, 93, 9.5, 6.5, -0.06, PAL.iceBright, PAL.iceDark, PAL.iceCyan, 2);

  // 4) Clarão solar quente detonando no lampião (contraste térmico máximo ouro vs gelo!)
  drawFourPointStar(buf, lanternX, lanternY, 20, 18, 3.0, PAL.fire[1], PAL.fire[3], PAL.fire[4]);
  drawSpark(buf, 80, 52, 1, PAL.fire[1], PAL.fire[4]);
  drawSpark(buf, 114, 60, 1, PAL.iceCyan, PAL.iceSpec);
}

// Placas/estilhaços de gelo xadrez assentando na neve (q15 volta)
function drawSettlingCheckShards(buf) {
  drawCheckeredIcePlate(buf, 87, 97, 6.5, 4.0, -0.18, PAL.iceBright, PAL.iceDeep, PAL.iceCyan, 2);
  drawCheckeredIcePlate(buf, 106, 98, 7.0, 3.6, 0.22, PAL.iceSpec, PAL.iceDark, PAL.iceCyan, 2);
  drawShard(buf, 98, 91, 6, 2.0, -1.2, PAL.iceSpec, PAL.iceCyan);
  drawShard(buf, 114, 88, 5, 1.8, -0.6, PAL.iceBright, PAL.iceDeep);
  drawDisk(buf, 96, Y_SOLA_IN - 0.5, 12, 1.8, PAL.fur[2]);
}

// Corrente curta de latão conectando a ponta do gancho ao topo do lampião
function drawChain(buf, x0, y0, x1, y1, slack = 0) {
  const dist = Math.hypot(x1 - x0, y1 - y0);
  if (dist < 1.5) {
    drawDisk(buf, x1, y1, 1.6, 1.6, PAL.brass[3]);
    return;
  }
  const mx = (x0 + x1) / 2;
  const my = (y0 + y1) / 2 + slack;
  const steps = Math.max(2, Math.ceil(dist / 2.8));
  let prevX = x0, prevY = y0;
  for (let i = 1; i <= steps; i++) {
    const t = i / steps;
    const inv = 1 - t;
    const px = inv * inv * x0 + 2 * inv * t * mx + t * t * x1;
    const py = inv * inv * y0 + 2 * inv * t * my + t * t * y1;
    drawLineSafe(buf, prevX, prevY, px, py, i % 2 === 0 ? PAL.brass[4] : PAL.brass[2], 2);
    prevX = px;
    prevY = py;
  }
}

// Lampião hexagonal grande de mina (~16×22 px)
// Modo: 'lit' | 'dim' | 'burst' | 'off' | 'crack'
function drawLantern(buf, cx, topY, sway, mode, phase, fxBuf, lightOriginOut) {
  const gx = ri(cx + sway * 0.35);
  const gy = ri(topY);
  const lx = clamp(ri(cx + sway), SAFE_MIN_X + 10, SAFE_MAX_X - 10);
  const ly = clamp(ri(topY + 4), SAFE_MIN_Y + 2, Y_SOLA_IN - 22);
  drawLineSafe(buf, gx, gy, lx, ly, PAL.brass[3], 2);
  // Alça circular
  drawLineSafe(buf, lx - 3, ly, lx + 3, ly, PAL.brass[4], 1);
  drawLineSafe(buf, lx - 3, ly, lx - 4, ly + 2, PAL.brass[3], 1);
  drawLineSafe(buf, lx + 3, ly, lx + 4, ly + 2, PAL.brass[3], 1);

  const capY = ly + 2;
  drawPolySafe(buf, [[lx - 3, capY], [lx + 3, capY], [lx + 4, capY + 2], [lx - 4, capY + 2]], PAL.brass[2]);
  drawLineSafe(buf, lx - 2, capY, lx + 1, capY, PAL.brass[4], 1);
  drawPolySafe(buf, [[lx - 4, capY + 2], [lx + 4, capY + 2], [lx + 8, capY + 5], [lx - 8, capY + 5]], PAL.brass[3]);
  drawPolySafe(buf, [[lx + 1, capY + 2], [lx + 4, capY + 2], [lx + 8, capY + 5], [lx + 3, capY + 5]], PAL.brass[1]);
  drawLineSafe(buf, lx - 8, capY + 5, lx + 8, capY + 5, PAL.brass[0], 1);

  const gTop = capY + 6;
  const gBot = gTop + 11;
  const centerY = (gTop + gBot) / 2;
  if (lightOriginOut) {
    lightOriginOut[0] = lx;
    lightOriginOut[1] = centerY;
  }

  for (let y = gTop; y <= gBot; y++) {
    const v = (y - centerY) / 6;
    const hw = v < -0.55 || v > 0.55 ? 6 : 7;
    for (let x = lx - hw; x <= lx + hw; x++) {
      const u = (x - lx) / hw;
      if (mode === 'off') {
        const shade = u < -0.45 ? PAL.glassOff[3] : u < 0.05 ? PAL.glassOff[2] : u < 0.5 ? PAL.glassOff[1] : PAL.glassOff[0];
        putSafe(buf, x, y, shade);
      } else if (mode === 'dim') {
        // Luz encolhendo/escurecendo num ponto branco concentrado (aviso visual clássico em q10!)
        const d = Math.hypot(u * 1.15, v * 1.1);
        const c = d < 0.28 ? PAL.fire[4] : d < 0.52 ? PAL.fire[3] : d < 0.78 ? PAL.glassOff[1] : PAL.glassOff[0];
        putSafe(buf, x, y, c);
      } else if (mode === 'burst') {
        const d = Math.hypot(u * 0.85, v * 0.85);
        const c = d < 0.58 ? PAL.fire[4] : d < 0.88 ? PAL.fire[3] : PAL.fire[2];
        putSafe(buf, x, y, c);
      } else if (mode === 'crack') {
        const d = Math.hypot(u * 0.92, v * 0.85);
        const c = d < 0.52 ? PAL.fire[4] : d < 0.82 ? PAL.fire[3] : PAL.fire[2];
        putSafe(buf, x, y, c);
      } else {
        const d = Math.hypot(u * 0.92, v * 0.85);
        const c = d < 0.36 ? PAL.fire[4] : d < 0.65 ? PAL.fire[3] : d < 0.88 ? PAL.fire[2] : PAL.fire[1];
        putSafe(buf, x, y, c);
      }
    }
  }

  if (mode === 'lit') {
    const fOff = phase % 2 === 0 ? 0 : 1;
    drawPolySafe(buf, [[lx, gTop + 2], [lx + 2 + fOff * 0.5, gTop + 6], [lx, gBot - 2], [lx - 2, gTop + 6]], PAL.fire[4]);
    putSafe(buf, lx, gTop + 3, PAL.fire[4]);
  } else if (mode === 'dim') {
    // Núcleo branco minúsculo e intenso
    drawDisk(buf, lx, centerY, 1.8, 2.0, PAL.fire[4]);
  } else if (mode === 'crack') {
    drawDisk(buf, lx, centerY, 4.5, 4.8, PAL.fire[4]);
    const star = [
      [lx - 6, gTop + 1],
      [lx + 5, gTop + 2],
      [lx + 6, gBot - 2],
      [lx - 5, gBot - 1],
      [lx - 6, centerY + 1],
    ];
    for (const [tx, ty] of star) {
      drawLineSafe(buf, lx, centerY, tx, ty, PAL.fire[4], 2);
      drawLineSafe(buf, lx, centerY, tx, ty, TINTA_U32, 1);
    }
    drawDisk(buf, lx, centerY, 2.3, 2.3, PAL.fire[4]);
  }

  // Hastes verticais da gaiola hexagonal
  for (let y = gTop; y <= gBot; y++) {
    putSafe(buf, lx - 7, y, PAL.brass[3]);
    putSafe(buf, lx - 6, y, PAL.brass[2]);
    putSafe(buf, lx + 6, y, PAL.brass[2]);
    putSafe(buf, lx + 7, y, PAL.brass[0]);
    if (mode !== 'crack' && mode !== 'burst') {
      putSafe(buf, lx - 3, y, mode === 'off' || mode === 'dim' ? PAL.brass[1] : PAL.brass[3]);
      putSafe(buf, lx + 3, y, mode === 'off' || mode === 'dim' ? PAL.brass[0] : PAL.brass[2]);
    }
  }
  const bY = gBot + 1;
  drawPolySafe(buf, [[lx - 8, bY], [lx + 8, bY], [lx + 7, bY + 2], [lx - 7, bY + 2]], PAL.brass[2]);
  drawLineSafe(buf, lx - 8, bY, lx + 2, bY, PAL.brass[4], 1);
  drawLineSafe(buf, lx - 6, bY + 2, lx + 6, bY + 2, PAL.brass[0], 1);
  drawLineSafe(buf, lx - 5, bY + 3, lx + 5, bY + 3, PAL.brass[0], 1);

  if (mode === 'lit' && fxBuf) {
    const sp = [
      [-11, -1 + (phase % 2), 1],
      [11, -4 + ((phase + 1) % 2), 1],
      [13, 6 - (phase % 2), 0],
      [-11, 10 - (phase % 2), 0],
    ];
    for (const [ox, oy, sz] of sp) {
      drawSpark(fxBuf, lx + ox, centerY + oy, sz, PAL.fire[2], PAL.fire[4]);
    }
  } else if (mode === 'burst' && fxBuf) {
    // q12: explosão dourada em estrela de 4 pontas!
    drawFourPointStar(fxBuf, lx, centerY, 21, 19, 3.0, PAL.fire[1], PAL.fire[3], PAL.fire[4]);
    drawSpark(fxBuf, lx + 14, centerY - 12, 1, PAL.fire[1], PAL.fire[4]);
    drawSpark(fxBuf, lx - 12, centerY + 11, 0, PAL.fire[2], PAL.fire[4]);
  } else if (mode === 'dim' && fxBuf) {
    // Fio sutil de geada/ar puxado para dentro
    drawSpark(fxBuf, lx - 8, centerY - 6, 0, PAL.iceCyan, PAL.iceSpec);
    drawSpark(fxBuf, lx + 8, centerY + 6, 0, PAL.iceCyan, PAL.iceSpec);
  } else if (mode === 'off' && fxBuf) {
    drawSmokeTrail(fxBuf, lx, capY - 1, 13 + (phase % 2) * 3, phase * 1.4, 1.4);
  } else if (mode === 'crack' && fxBuf) {
    const rays = phase % 2 === 0
      ? [
        { ang: -0.58, len: 29, w0: 2.2, w1: 6.4 },
        { ang: 0.04, len: 25, w0: 2.4, w1: 6.8 },
        { ang: 0.66, len: 26, w0: 2.0, w1: 5.8 },
        { ang: -1.18, len: 18, w0: 1.6, w1: 4.2 },
      ]
      : [
        { ang: -0.44, len: 27, w0: 2.2, w1: 6.0 },
        { ang: 0.18, len: 24, w0: 2.4, w1: 6.6 },
        { ang: 0.80, len: 24, w0: 1.9, w1: 5.4 },
        { ang: -1.04, len: 17, w0: 1.6, w1: 4.0 },
      ];
    for (const r of rays) {
      const dx = Math.cos(r.ang), dy = Math.sin(r.ang);
      const nx = -dy, ny = dx;
      const sx = lx + dx * 6, sy = centerY + dy * 6;
      const ex = clamp(lx + dx * r.len, SAFE_MIN_X + 2, SAFE_MAX_X - 1);
      const ey = clamp(centerY + dy * r.len, SAFE_MIN_Y + 2, SAFE_MAX_Y - 2);
      drawPolySafe(fxBuf, [
        [sx + nx * r.w0, sy + ny * r.w0],
        [ex + nx * r.w1, ey + ny * r.w1],
        [ex - nx * r.w1, ey - ny * r.w1],
        [sx - nx * r.w0, sy - ny * r.w0],
      ], PAL.fire[2]);
      drawPolySafe(fxBuf, [
        [sx + nx * r.w0 * 0.56, sy + ny * r.w0 * 0.56],
        [ex + nx * r.w1 * 0.48, ey + ny * r.w1 * 0.48],
        [ex - nx * r.w1 * 0.48, ey - ny * r.w1 * 0.48],
        [sx - nx * r.w0 * 0.56, sy - ny * r.w0 * 0.56],
      ], PAL.fire[4]);
    }
    const shards = phase % 2 === 0
      ? [[-12, -10, 6, 2.2, -2.3], [14, -14, 6, 2.2, -0.5], [16, 14, 6, 2.4, 0.7], [-11, 16, 5, 2.0, 2.4], [8, -19, 5, 1.8, -1.2]]
      : [[-14, -7, 6, 2.2, -2.5], [16, -11, 6, 2.0, -0.3], [13, 18, 5, 2.2, 0.9], [-13, 12, 6, 2.0, 2.1], [10, -17, 5, 1.8, -1.0]];
    for (const [ox, oy, sl, sw, sa] of shards) {
      drawShard(fxBuf, lx + ox, centerY + oy, sl, sw, sa, PAL.fire[4], PAL.fire[1]);
    }
    drawSpark(fxBuf, lx - 9, centerY - 2, 2, PAL.fire[3], PAL.fire[4]);
    drawSpark(fxBuf, lx + 11, centerY + 3, 2, PAL.fire[3], PAL.fire[4]);
  }
}

// Bota pesada coberta de neve
function drawBoot(buf, ankleX, ankleY, toeY, isFront, light) {
  const leather = isFront ? PAL.leather : [PAL.leather[0], PAL.leather[0], PAL.leather[1], PAL.leather[2]];
  const soleY = Math.min(Y_SOLA_IN, ri(toeY));
  drawPolySafe(buf, [
    [ankleX - 4, ankleY - 6],
    [ankleX + 4, ankleY - 6],
    [ankleX + 5, soleY - 4],
    [ankleX + 10, soleY - 3],
    [ankleX + 11, soleY - 1],
    [ankleX - 5, soleY - 1],
  ], leather[2]);
  drawPolySafe(buf, [
    [ankleX - 4, ankleY - 6],
    [ankleX, ankleY - 6],
    [ankleX + 1, soleY - 1],
    [ankleX - 5, soleY - 1],
  ], leather[0]);
  drawPolySafe(buf, [
    [ankleX + 5, soleY - 4],
    [ankleX + 10, soleY - 3],
    [ankleX + 11, soleY - 1],
    [ankleX + 5, soleY - 1],
  ], isFront ? leather[3] : leather[2]);
  drawLineSafe(buf, ankleX - 5, soleY - 1, ankleX + 11, soleY - 1, PAL.bootSole, 1);
  drawLineSafe(buf, ankleX - 5, soleY, ankleX + 11, soleY, PAL.bootSole, 1);
  drawDisk(buf, ankleX + 0.5, ankleY - 6, 5.2, 2.2, isFront ? PAL.fur[2] : PAL.fur[1]);
  drawLineSafe(buf, ankleX - 3, ankleY - 7, ankleX + 4, ankleY - 7, PAL.fur[3], 1);
  drawDisk(buf, ankleX + 7.5, soleY - 3.6, 2.8, 1.3, PAL.fur[3]);
  if (light && isFront) {
    putSafe(buf, ankleX + 9, soleY - 3, PAL.fire[3]);
  }
}

// Vara ferrada + gancho de latão + corrente pendular + lampião hexagonal
function drawStaffAndLantern(buf, fxBuf, pose, gripX, gripY, staffAng, lanternMode, phase, lightOriginOut) {
  const sx = Math.sin(staffAng), sy = -Math.cos(staffAng);
  const backLen = pose.staffBack ?? 30;
  const fwdLen = pose.staffFwd ?? 33;
  const x0 = clamp(gripX - sx * backLen, SAFE_MIN_X + 2, SAFE_MAX_X - 2);
  const y0 = clamp(gripY - sy * backLen, SAFE_MIN_Y + 4, SAFE_MAX_Y);
  const x1 = clamp(gripX + sx * fwdLen, SAFE_MIN_X + 2, SAFE_MAX_X - 2);
  const y1 = clamp(gripY + sy * fwdLen, SAFE_MIN_Y + 4, SAFE_MAX_Y);

  // Cabo de madeira
  drawCapsuleSolid(buf, x0, y0, x1, y1, 2.0, 2.0, PAL.wood, { k: 0.7, ambient: 0.25, light: [-0.6, -0.5, 0.6] });

  // Geada subindo pela haste (q10)
  if (pose.frostStaff) {
    drawFrostOnStaff(fxBuf, x0, y0, x1, y1);
  }

  // Virola inferior de ferro
  const f0x = lerp(x0, x1, 0.08), f0y = lerp(y0, y1, 0.08);
  drawLineSafe(buf, x0, y0, f0x, f0y, PAL.metal[3], 3);
  drawLineSafe(buf, x0, y0, f0x, f0y, PAL.metal[1], 1);

  // Anéis de latão
  for (const t of [0.36, 0.66, 0.90]) {
    const rx = lerp(x0, x1, t), ry = lerp(y0, y1, t);
    const nx = -sy, ny = sx;
    drawLineSafe(buf, rx - nx * 2.2, ry - ny * 2.2, rx + nx * 2.2, ry + ny * 2.2, PAL.brass[3], 2);
  }

  // Queda (f22-23): vara ligada diretamente ao lampião apoiado no chão (Y_SOLA_IN)
  if (pose.groundedLantern) {
    const lTopY = Y_SOLA_IN - 27;
    const lx = pose.groundedLantern.x;
    drawLineSafe(buf, x1, y1, lx, lTopY + 2, PAL.brass[3], 3);
    drawLineSafe(buf, x1, y1, lx, lTopY + 2, PAL.brass[4], 1);
    drawDisk(buf, lx, lTopY + 2, 2, 2, PAL.brass[4]);
    drawLantern(buf, lx, lTopY, 0, lanternMode, phase, fxBuf, lightOriginOut);
    return;
  }

  // Gancho curvo de latão na ponta da vara
  const hLen = pose.hookLen ?? 12;
  const hDirX = pose.hookDir ? pose.hookDir[0] : Math.cos(staffAng * 0.45);
  const hDirY = pose.hookDir ? pose.hookDir[1] : Math.sin(staffAng * 0.45) * 0.35 - 0.12;
  const hx1 = clamp(x1 + hDirX * hLen * 0.55, SAFE_MIN_X + 6, SAFE_MAX_X - 10);
  const hy1 = clamp(y1 + hDirY * hLen - 3, SAFE_MIN_Y + 2, SAFE_MAX_Y - 26);
  const hx2 = clamp(x1 + hDirX * hLen, SAFE_MIN_X + 8, SAFE_MAX_X - 10);
  const hy2 = clamp(y1 + hDirY * hLen + 2, SAFE_MIN_Y + 4, SAFE_MAX_Y - 24);
  drawLineSafe(buf, x1, y1, hx1, hy1, PAL.brass[4], 3);
  drawLineSafe(buf, hx1, hy1, hx2, hy2, PAL.brass[3], 3);
  drawLineSafe(buf, x1, y1, hx1, hy1, PAL.brass[2], 1);
  drawDisk(buf, hx2, hy2, 2, 2, PAL.brass[4]);

  // Posição física do lampião: explícita (ataque q10-14) OU pêndulo real por ângulo+corrente!
  let lantX, lantTopY;
  const chainSlack = pose.chainSlack ?? 0;
  if (pose.lanternPos) {
    lantX = clamp(pose.lanternPos[0], SAFE_MIN_X + 10, SAFE_MAX_X - 10);
    lantTopY = clamp(pose.lanternPos[1] - 15, SAFE_MIN_Y + 2, Y_SOLA_IN - 25);
    drawChain(buf, hx2, hy2, lantX, lantTopY + 3, chainSlack);
  } else {
    const chainLen = pose.chainLen ?? 5;
    const pendAng = pose.pendAng ?? 0;
    const rawX = hx2 + Math.sin(pendAng) * chainLen;
    const rawY = hy2 + Math.cos(pendAng) * chainLen;
    lantX = clamp(rawX, SAFE_MIN_X + 11, SAFE_MAX_X - 10);
    lantTopY = clamp(rawY, SAFE_MIN_Y + 2, Y_SOLA_IN - 25);
    if (chainLen > 2 || Math.abs(pendAng) > 0.08) {
      drawChain(buf, hx2, hy2, lantX, lantTopY + 3, chainSlack);
    }
  }

  drawLantern(buf, lantX, lantTopY, pose.sway ?? 0, lanternMode, phase, fxBuf, lightOriginOut);
}

// Iluminação dupla dinâmica (quente/ouro do lado voltado p/ lampião + frio #cdeeff nas costas!)
function applyDualDynamicLighting(buf, lightPos, power, isOff, isSeated) {
  const W = buf.w, H = buf.h;
  const src = buf.px.slice();
  const filled = (x, y) => x >= 0 && x < W && y >= 0 && y < H && (src[y * W + x] >>> 24) > 0;

  if (isOff) {
    // Apagão: rim-light glacial forte em toda silhueta (100% nítida sobre #0b1030!)
    for (let y = SAFE_MIN_Y; y <= SAFE_MAX_Y; y++) {
      for (let x = SAFE_MIN_X; x <= SAFE_MAX_X; x++) {
        const idx = y * W + x;
        if (!(src[idx] >>> 24)) continue;
        if (y >= Y_SOLA_IN - 1) continue;
        const top = !filled(x, y - 1);
        const left = !filled(x - 1, y);
        const right = !filled(x + 1, y);
        const bot = !filled(x, y + 1);
        if (top || left || right) {
          buf.px[idx] = PAL.rim;
        } else if (!isSeated && (!filled(x - 1, y - 1) || !filled(x + 1, y - 1) || !filled(x, y - 2))) {
          buf.px[idx] = PAL.rimSoft;
        } else if (bot && y < Y_SOLA_IN - 3) {
          buf.px[idx] = PAL.rimSoft;
        }
      }
    }
    return;
  }

  if (power <= 0.05) return;

  const [lx, ly] = lightPos;
  const warmRadius = power >= 1.35 ? 88 : power >= 0.9 ? 62 : 34;

  // Aplicar apenas em pixels de borda (evita pixels isolados!)
  for (let y = SAFE_MIN_Y; y <= SAFE_MAX_Y; y++) {
    for (let x = SAFE_MIN_X; x <= SAFE_MAX_X; x++) {
      const idx = y * W + x;
      if (!(src[idx] >>> 24)) continue;
      if (y >= Y_SOLA_IN) continue;
      // Pular contorno de olhos / tinta interna se houver
      if (src[idx] === TINTA_U32) continue;

      const emptyL = !filled(x - 1, y);
      const emptyR = !filled(x + 1, y);
      const emptyT = !filled(x, y - 1);
      const emptyB = !filled(x, y + 1);
      if (!emptyL && !emptyR && !emptyT && !emptyB) continue;

      // Vetor normal da borda apontando para fora
      let nx = (emptyR ? 1 : 0) - (emptyL ? 1 : 0);
      let ny = (emptyB ? 1 : 0) - (emptyT ? 1 : 0);
      const nl = Math.hypot(nx, ny) || 1;
      nx /= nl; ny /= nl;

      // Vetor do pixel até o lampião
      const dx = lx - x, dy = ly - y;
      const dist = Math.hypot(dx, dy) || 1;
      const dot = (nx * dx + ny * dy) / dist;

      if (dot > 0.32 && dist < warmRadius) {
        // Face voltada para o lampião: rim-light quente ouro/âmbar!
        const col = (power >= 1.25 || dist < warmRadius * 0.56) ? PAL.rimWarm : PAL.rimAmber;
        buf.px[idx] = col;
        // No chicote/impacto (power >= 1.35), alargar rim dourado para 2px na face bem exposta
        if (power >= 1.35 && dist < warmRadius * 0.72) {
          const ix = ri(x - nx), iy = ri(y - ny);
          if (ix >= SAFE_MIN_X && ix <= SAFE_MAX_X && iy >= SAFE_MIN_Y && iy <= SAFE_MAX_Y) {
            const j = iy * W + ix;
            if ((src[j] >>> 24) > 0 && src[j] !== TINTA_U32 && iy < Y_SOLA_IN - 1) {
              buf.px[j] = PAL.rimAmber;
            }
          }
        }
      } else if (dot < -0.45 && y < Y_SOLA_IN - 4 && (src[idx] === PAL.coat[0] || src[idx] === PAL.coat[1] || src[idx] === PAL.hat[0] || src[idx] === PAL.hat[1] || src[idx] === PAL.hair[0])) {
        // Costas / lado oposto ao lampião: rim-light frio #cdeeff só nas áreas escuras!
        buf.px[idx] = PAL.rim;
      }
    }
  }
}

function compositeOver(dst, src) {
  for (let i = 0; i < dst.px.length; i++) {
    if ((src.px[i] >>> 24) >= 128) dst.px[i] = src.px[i] | 0xff000000;
  }
}

function quantizeToMaster(buf) {
  for (let i = 0; i < buf.px.length; i++) {
    const c = buf.px[i];
    if ((c >>> 24) < 128) { buf.px[i] = 0; continue; }
    const r = c & 255, g = (c >> 8) & 255, b = (c >> 16) & 255;
    let best = MASTER_RGB[0][3], bestD = 1e9;
    for (let k = 0; k < MASTER_RGB.length; k++) {
      const m = MASTER_RGB[k];
      const d = (r - m[0]) * (r - m[0]) + (g - m[1]) * (g - m[1]) + (b - m[2]) * (b - m[2]);
      if (d < bestD) { bestD = d; best = m[3]; if (d === 0) break; }
    }
    buf.px[i] = best;
  }
}

function despeckle4(buf, passes = 3, protectRect = null) {
  const W = buf.w, H = buf.h;
  for (let p = 0; p < passes; p++) {
    const src = buf.px.slice();
    let changed = 0;
    for (let y = 1; y < H - 1; y++) {
      for (let x = 1; x < W - 1; x++) {
        if (protectRect && x >= protectRect[0] && x <= protectRect[2] && y >= protectRect[1] && y <= protectRect[3]) continue;
        const i = y * W + x;
        const c = src[i];
        if ((c >>> 24) === 0) continue;
        const n0 = src[i - 1], n1 = src[i + 1], n2 = src[i - W], n3 = src[i + W];
        if ((n0 >>> 24) === 0 || (n1 >>> 24) === 0 || (n2 >>> 24) === 0 || (n3 >>> 24) === 0) continue;
        if (n0 === c || n1 === c || n2 === c || n3 === c) continue;
        const ns = [n0, n1, n2, n3];
        let best = n0, bestCnt = 0;
        for (let a = 0; a < 4; a++) {
          let cnt = 0;
          for (let b = 0; b < 4; b++) if (ns[a] === ns[b]) cnt++;
          if (cnt > bestCnt || (cnt === bestCnt && ns[a] !== TINTA_U32 && best === TINTA_U32)) { bestCnt = cnt; best = ns[a]; }
        }
        buf.px[i] = best;
        changed++;
      }
    }
    if (changed === 0) break;
  }
}

function applyOutlineInPlace(buf) {
  const W = buf.w, H = buf.h;
  for (let y = 0; y < H; y++) {
    for (let x = 0; x < W; x++) {
      if (x < SAFE_MIN_X || x > SAFE_MAX_X || y < SAFE_MIN_Y || y > SAFE_MAX_Y) {
        buf.px[y * W + x] = 0;
      }
    }
  }
  for (let i = 0; i < buf.px.length; i++) {
    buf.px[i] = (buf.px[i] >>> 24) >= 128 ? (buf.px[i] | 0xff000000) : 0;
  }
  const src = buf.px.slice();
  const has = (x, y) => x >= 0 && x < W && y >= 0 && y < H && (src[y * W + x] >>> 24) > 0;
  for (let y = 0; y < H; y++) {
    for (let x = 0; x < W; x++) {
      if (has(x, y)) continue;
      if (has(x - 1, y) || has(x + 1, y) || has(x, y - 1) || has(x, y + 1)) {
        buf.px[y * W + x] = TINTA_U32;
      }
    }
  }
}

// Renderiza 1 quadro completo da Lanterneira de Gelo v2
function renderFrame(o) {
  const buf = new P.Buf(L, L);
  const fxBuf = new P.Buf(L, L);
  const bodyBuf = new P.Buf(L, L); // camada só da personagem p/ iluminação dupla precisa!
  const staffBuf = new P.Buf(L, L); // camada da vara + corrente + lampião

  const mode = o.mode ?? 'lit'; // 'lit' | 'dim' | 'burst' | 'off' | 'crack'
  const isLit = mode !== 'off';
  const phase = o.phase ?? 0;

  const bx = o.bx ?? 58;
  const hipDrop = o.hipDrop ?? 0;
  const lean = o.lean ?? 0;
  const breath = o.breath ?? 0;

  const hipX = bx + lean * 0.25;
  const hipY = (o.hipY ?? 74) + hipDrop + breath * 0.5;
  const shX = bx + lean;
  const shY = (o.shY ?? 53) + hipDrop + breath;
  const headX = shX + (o.headDx ?? 2);
  const headY = shY - 10 + (o.headDy ?? 0);

  const fL = o.footL ?? [bx - 7, Y_SOLA_IN];
  const fR = o.footR ?? [bx + 8, Y_SOLA_IN];
  const hipL = [hipX - 4, hipY];
  const hipR = [hipX + 5, hipY];
  const kneeL = P.ik(hipL[0], hipL[1], fL[0], fL[1] - 4, 15, 15, 1);
  const kneeR = P.ik(hipR[0], hipR[1], fR[0], fR[1] - 4, 15, 15, 1);

  const shL = [shX - 10, shY + 3];
  const shR = [shX + 9, shY + 3];
  const handL = o.handL ?? [bx - 16, shY + 22];
  const handR = o.handR ?? [bx + 21, shY + 14];
  const elbowL = o.elbowL ?? P.ik(shL[0], shL[1], handL[0], handL[1], 13, 13, o.elbowLDir ?? 1);
  const elbowR = o.elbowR ?? P.ik(shR[0], shR[1], handR[0], handR[1], 13, 13, o.elbowRDir ?? -1);

  // --- CAMADA 1: trança longa congelada ---
  const braidSwing = o.braidSwing ?? 0;
  const braidPts = [
    [headX - 6, headY - 2],
    [headX - 11 + braidSwing * 0.4, headY + 9],
    [headX - 13 + braidSwing, headY + 22],
    [headX - 10 + braidSwing * 1.2, headY + 30],
  ];
  for (let i = 0; i < braidPts.length - 1; i++) {
    const a = braidPts[i], b = braidPts[i + 1];
    drawCapsuleSolid(bodyBuf, a[0], a[1], b[0], b[1], 3.8 - i * 0.55, 3.2 - i * 0.65, PAL.hair, { k: 0.7, ambient: 0.28 });
  }
  drawLineSafe(bodyBuf, braidPts[3][0] - 2, braidPts[3][1] - 3, braidPts[3][0] + 2, braidPts[3][1] - 3, PAL.brass[3], 2);

  // --- CAMADA 2: perna fundo + bota fundo ---
  drawCapsuleSolid(bodyBuf, hipL[0], hipL[1], kneeL[0], kneeL[1], 4.2, 3.8, PAL.tunic, { k: 0.65, ambient: 0.22 });
  drawCapsuleSolid(bodyBuf, kneeL[0], kneeL[1], fL[0], fL[1] - 4, 3.6, 3.2, PAL.tunic, { k: 0.65, ambient: 0.22 });
  drawBoot(bodyBuf, fL[0], fL[1] - 1, fL[1], false, isLit);

  // --- CAMADA 3: braço fundo + luva (se atrás do corpo) ---
  if (!o.leftArmFront) {
    drawCapsuleSolid(bodyBuf, shL[0], shL[1], elbowL[0], elbowL[1], 4.6, 4.3, PAL.coatBack, { k: 0.75, ambient: 0.24 });
    drawCapsuleSolid(bodyBuf, elbowL[0], elbowL[1], handL[0], handL[1], 4.3, 4.5, PAL.coatBack, { k: 0.75, ambient: 0.24 });
    drawDisk(bodyBuf, handL[0], handL[1], 4.0, 3.6, PAL.fur[2]);
    drawDisk(bodyBuf, handL[0] + 0.5, handL[1] + 1, 3.4, 3.0, PAL.leather[2]);
  }

  // --- CAMADA 4: perna frente + bota frente ---
  if (!o.seated) {
    drawCapsuleSolid(bodyBuf, hipR[0], hipR[1], kneeR[0], kneeR[1], 4.4, 4.0, PAL.tunic, { k: 0.7, ambient: 0.28 });
    drawCapsuleSolid(bodyBuf, kneeR[0], kneeR[1], fR[0], fR[1] - 4, 3.8, 3.4, PAL.tunic, { k: 0.7, ambient: 0.28 });
    drawBoot(bodyBuf, fR[0], fR[1] - 1, fR[1], true, isLit);
  }

  // --- CAMADA 5: casaco longo azul-ardósia ---
  const coatTop = shY;
  const coatBot = Math.min(Y_SOLA_IN - (o.seated ? 1 : 11), ri(o.coatBot ?? (hipY + 17)));
  const swayCoat = o.coatSway ?? 0;

  drawPolySafe(bodyBuf, [
    [shX - 11, coatTop + 1],
    [shX - 2, coatTop + 1],
    [hipX - 1, hipY],
    [hipX - 2 + swayCoat * 0.4, coatBot - 4],
    [hipX - 12 + swayCoat, coatBot],
    [hipX - 19 + swayCoat, coatBot - 1],
    [hipX - 14 + swayCoat * 0.5, hipY + 3],
  ], PAL.coat[2]);
  drawPolySafe(bodyBuf, [
    [shX - 11, coatTop + 1],
    [shX - 7, coatTop + 1],
    [hipX - 9, hipY],
    [hipX - 15 + swayCoat, coatBot],
    [hipX - 19 + swayCoat, coatBot - 1],
    [hipX - 14 + swayCoat * 0.5, hipY + 3],
  ], PAL.coat[0]);
  drawLineSafe(bodyBuf, hipX - 1, hipY - 1, hipX - 2 + swayCoat * 0.4, coatBot - 3, PAL.fur[2], 2);

  drawPolySafe(bodyBuf, [
    [shX + 3, coatTop + 1],
    [shX + 12, coatTop + 1],
    [hipX + 14 + swayCoat * 0.4, hipY + 3],
    [hipX + 18 + swayCoat, coatBot - 2],
    [hipX + 11 + swayCoat, coatBot],
    [hipX + 6 + swayCoat * 0.4, coatBot - 5],
    [hipX + 3, hipY],
  ], PAL.coat[2]);
  drawLineSafe(bodyBuf, shX + 11, coatTop + 4, hipX + 16 + swayCoat, coatBot - 4, isLit ? PAL.coat[3] : PAL.coat[2], 2);
  drawLineSafe(bodyBuf, hipX + 3, hipY - 1, hipX + 6 + swayCoat * 0.4, coatBot - 4, PAL.fur[3], 2);

  P.solid(bodyBuf, [
    P.ell(shX, shY + 9, 11.5, 11.0, 0),
    P.ell(hipX + 0.5, hipY - 5, 10.5, 8.0, 0),
  ], PAL.coat, { k: 1.2, ambient: 0.25, light: isLit ? [0.45, -0.55, 0.7] : [-0.45, -0.65, 0.6] });

  drawLineSafe(bodyBuf, shX + 1, shY + 3, hipX + 1, hipY - 2, PAL.fur[3], 3);
  drawLineSafe(bodyBuf, shX - 1, shY + 3, hipX - 1, hipY - 2, PAL.fur[1], 1);

  drawPolySafe(bodyBuf, [
    [hipX - 19 + swayCoat, coatBot - 2],
    [hipX - 12 + swayCoat, coatBot - 2],
    [hipX - 2 + swayCoat * 0.4, coatBot - 4],
    [hipX - 2 + swayCoat * 0.4, coatBot - 2],
    [hipX - 8 + swayCoat, coatBot + 1],
    [hipX - 12 + swayCoat, coatBot - 1],
    [hipX - 16 + swayCoat, coatBot + 1],
    [hipX - 19 + swayCoat, coatBot],
  ], PAL.fur[1]);
  drawLineSafe(bodyBuf, hipX - 18 + swayCoat, coatBot - 2, hipX - 3 + swayCoat * 0.4, coatBot - 3, PAL.fur[3], 1);
  drawPolySafe(bodyBuf, [
    [hipX + 6 + swayCoat * 0.4, coatBot - 4],
    [hipX + 13 + swayCoat * 0.4, coatBot - 2],
    [hipX + 18 + swayCoat, coatBot - 2],
    [hipX + 18 + swayCoat, coatBot],
    [hipX + 14 + swayCoat, coatBot + 1],
    [hipX + 10 + swayCoat, coatBot - 1],
    [hipX + 6 + swayCoat * 0.4, coatBot - 2],
  ], PAL.fur[1]);
  drawLineSafe(bodyBuf, hipX + 7 + swayCoat * 0.4, coatBot - 3, hipX + 17 + swayCoat, coatBot - 2, PAL.fur[3], 1);

  // Cinto largo de couro com fivela, corda e picareta curta
  const beltY = ri(hipY - 3);
  drawPolySafe(bodyBuf, [[hipX - 12, beltY - 1], [hipX + 12, beltY - 1], [hipX + 12, beltY + 3], [hipX - 12, beltY + 3]], PAL.leather[1]);
  drawLineSafe(bodyBuf, hipX - 12, beltY - 1, hipX + 12, beltY - 1, PAL.leather[2], 1);
  drawLineSafe(bodyBuf, hipX - 12, beltY + 3, hipX + 12, beltY + 3, PAL.leather[0], 1);
  drawPolySafe(bodyBuf, [[hipX - 1, beltY - 2], [hipX + 5, beltY - 2], [hipX + 5, beltY + 4], [hipX - 1, beltY + 4]], PAL.brass[3]);
  drawPolySafe(bodyBuf, [[hipX + 1, beltY], [hipX + 3, beltY], [hipX + 3, beltY + 2], [hipX + 1, beltY + 2]], PAL.leather[0]);
  putSafe(bodyBuf, hipX, beltY - 1, PAL.brass[4]);
  drawDisk(bodyBuf, hipX - 8, beltY + 5, 3.6, 4.2, PAL.rope[1]);
  drawDisk(bodyBuf, hipX - 8, beltY + 5, 1.8, 2.2, PAL.coat[1]);
  drawLineSafe(bodyBuf, hipX - 11, beltY + 3, hipX - 6, beltY + 3, PAL.rope[2], 1);
  drawLineSafe(bodyBuf, hipX - 11, beltY + 6, hipX - 6, beltY + 6, PAL.rope[2], 1);
  drawLineSafe(bodyBuf, hipX + 9, beltY + 2, hipX + 11, beltY + 12, PAL.wood[2], 2);
  drawLineSafe(bodyBuf, hipX + 6, beltY + 10, hipX + 15, beltY + 12, PAL.metal[2], 2);
  putSafe(bodyBuf, hipX + 15, beltY + 13, PAL.metal[3]);

  if (o.seated) {
    drawPolySafe(bodyBuf, [
      [hipX - 17, beltY + 3],
      [hipX + 15, beltY + 3],
      [hipX + 20, Y_SOLA_IN - 2],
      [hipX - 20, Y_SOLA_IN - 2],
    ], PAL.coat[1]);
    drawLineSafe(bodyBuf, hipX - 19, Y_SOLA_IN - 2, hipX + 19, Y_SOLA_IN - 2, PAL.fur[2], 2);
    drawCapsuleSolid(bodyBuf, hipR[0] + 2, beltY + 5, hipR[0] + 12, Y_SOLA_IN - 6, 4.2, 3.6, PAL.coat, { k: 0.7, ambient: 0.25 });
    drawBoot(bodyBuf, hipR[0] + 15, Y_SOLA_IN - 2, Y_SOLA_IN, true, false);
    drawLineSafe(bodyBuf, hipX - 12, beltY, hipX + 12, beltY, PAL.leather[1], 3);
    drawPolySafe(bodyBuf, [[hipX - 1, beltY - 2], [hipX + 5, beltY - 2], [hipX + 5, beltY + 3], [hipX - 1, beltY + 3]], PAL.brass[3]);
    drawPolySafe(bodyBuf, [[hipX + 1, beltY], [hipX + 3, beltY], [hipX + 3, beltY + 1], [hipX + 1, beltY + 1]], PAL.leather[0]);
  }

  // --- CAMADA 6: cristais nos ombros + gola de pele + rosto + chapéu + vela ---
  drawCrystal(bodyBuf, shX - 10, shY + 1, 17, 3.8, -0.58, false);
  drawCrystal(bodyBuf, shX - 13, shY + 4, 12, 3.2, -1.02, false);
  drawCrystal(bodyBuf, shX - 6, shY - 1, 12, 3.0, -0.22, false);
  drawCrystal(bodyBuf, shX + 10, shY + 1, 13, 3.2, 0.56, true);
  drawCrystal(bodyBuf, shX + 13, shY + 4, 9, 2.7, 0.96, true);

  P.solid(bodyBuf, [
    P.ell(shX - 9, shY + 1, 7.5, 5.2, -0.2),
    P.ell(shX - 2, shY + 3, 8.2, 5.4, 0),
    P.ell(shX + 5, shY + 3, 7.8, 5.0, 0.1),
    P.ell(shX + 10, shY + 1, 6.2, 4.4, 0.25),
  ], PAL.fur, { k: 1.0, ambient: 0.30, light: isLit ? [0.4, -0.6, 0.65] : [-0.4, -0.65, 0.6] });

  const skinPal = isLit ? PAL.skinWarm : PAL.skin;
  P.solid(bodyBuf, [P.ell(headX + 0.5, headY + 0.5, 7.2, 8.4, 0)], skinPal, { k: 1.0, ambient: 0.30, light: isLit ? [0.6, -0.35, 0.7] : [-0.4, -0.5, 0.7] });

  drawPolySafe(bodyBuf, [
    [headX - 7, headY - 6],
    [headX - 3, headY - 6],
    [headX - 3, headY + 8],
    [headX - 6, headY + 10],
    [headX - 8, headY + 4],
  ], PAL.hair[2]);
  drawLineSafe(bodyBuf, headX - 7, headY - 5, headX - 7, headY + 7, PAL.hair[3], 1);

  // Olhos (acesos âmbar; apagão: prata-lua #cdeeff super nítido sob #0b1030!)
  const eyeY = ri(headY + 0.5);
  const eyeState = o.eyes ?? 'normal';
  const protectRect = [ri(headX - 4), eyeY - 3, ri(headX + 8), eyeY + 6];
  if (eyeState === 'closed') {
    drawLineSafe(bodyBuf, headX - 1, eyeY + 1, headX + 1, eyeY + 1, TINTA_U32, 1);
    drawLineSafe(bodyBuf, headX + 4, eyeY + 1, headX + 6, eyeY + 1, TINTA_U32, 1);
  } else {
    const eh = eyeState === 'wide' ? 2 : 1;
    drawLineSafe(bodyBuf, headX - 2, eyeY - 2, headX + 1, eyeY - 2 + (o.browAngry ? 1 : 0), PAL.hair[0], 1);
    drawLineSafe(bodyBuf, headX + 4, eyeY - 2 + (o.browAngry ? 1 : 0), headX + 7, eyeY - 2, PAL.hair[0], 1);
    for (const ex of [headX - 1, headX + 4]) {
      if (!isLit) {
        // Cavidade mais contrastada para olhos prata-lua gritarem no escuro (2x2 luminoso!)
        putSafe(bodyBuf, ex - 1, eyeY, TINTA_U32);
        putSafe(bodyBuf, ex - 1, eyeY + 1, TINTA_U32);
        putSafe(bodyBuf, ex, eyeY - 1, TINTA_U32);
        putSafe(bodyBuf, ex + 1, eyeY - 1, TINTA_U32);
        putSafe(bodyBuf, ex + 2, eyeY - 1, TINTA_U32);
        putSafe(bodyBuf, ex, eyeY, TINTA_U32);
        putSafe(bodyBuf, ex, eyeY + 1, TINTA_U32);
        putSafe(bodyBuf, ex + 1, eyeY, PAL.eyeOffCore);
        putSafe(bodyBuf, ex + 2, eyeY, PAL.eyeOffCore);
        putSafe(bodyBuf, ex + 1, eyeY + 1, PAL.eyeOff);
        putSafe(bodyBuf, ex + 2, eyeY + 1, PAL.eyeOffCore);
      } else {
        for (let dy = 0; dy < eh; dy++) {
          putSafe(bodyBuf, ex, eyeY + dy, TINTA_U32);
          putSafe(bodyBuf, ex + 1, eyeY + dy, PAL.eyeLit);
          putSafe(bodyBuf, ex + 2, eyeY + dy, PAL.eyeLitCore);
        }
      }
    }
  }
  putSafe(bodyBuf, headX + 4, eyeY + 3, isLit ? PAL.skinWarm[0] : PAL.skin[0]);
  drawLineSafe(bodyBuf, headX + 1, eyeY + 5, headX + 4, eyeY + 5, isLit ? PAL.skinWarm[1] : PAL.skin[0], 1);

  // Chapéu largo + banda latão + sincelos
  const hatY = headY - 6;
  P.solid(bodyBuf, [P.ell(headX - 0.5, hatY - 3, 8.2, 5.8, -0.05)], PAL.hat, { k: 1.0, ambient: 0.25, light: [-0.45, -0.65, 0.6] });
  drawPolySafe(bodyBuf, [[headX - 8, hatY - 1], [headX + 7, hatY - 1], [headX + 7, hatY + 1], [headX - 8, hatY + 1]], PAL.brass[2]);
  drawLineSafe(bodyBuf, headX - 6, hatY - 1, headX + 4, hatY - 1, PAL.brass[4], 1);
  P.solid(bodyBuf, [P.ell(headX + 0.5, hatY + 1, 15.8, 3.2, -0.04)], PAL.hat, { k: 0.85, ambient: 0.26, light: [-0.4, -0.7, 0.58] });
  const icicles = [[-13, 3], [-8, 5], [-4, 2], [9, 3], [13, 4]];
  for (const [ix, ih] of icicles) {
    drawLineSafe(bodyBuf, headX + ix, hatY + 3, headX + ix, hatY + 3 + ih, ix < 0 ? PAL.iceBright : PAL.iceLight, 1);
    putSafe(bodyBuf, headX + ix, hatY + 3 + ih, PAL.iceSpec);
  }

  // Vela no topo do chapéu (inclina contra o vento/velocidade e cresce no aviso q12!)
  const candleX = ri(headX + 3);
  const candleBaseY = ri(hatY - 8);
  drawPolySafe(bodyBuf, [[candleX - 3, candleBaseY], [candleX + 3, candleBaseY], [candleX + 4, candleBaseY + 2], [candleX - 4, candleBaseY + 2]], PAL.brass[3]);
  drawPolySafe(bodyBuf, [[candleX - 2, candleBaseY - 4], [candleX + 2, candleBaseY - 4], [candleX + 2, candleBaseY], [candleX - 2, candleBaseY]], PAL.wax[2]);
  drawLineSafe(bodyBuf, candleX + 1, candleBaseY - 4, candleX + 1, candleBaseY, PAL.wax[0], 1);
  putSafe(bodyBuf, candleX - 2, candleBaseY - 2, PAL.wax[1]);
  if (isLit) {
    const tilt = o.candleTilt ?? (phase % 2 === 0 ? 0 : 0.6);
    const ch = o.candleH ?? 5;
    drawPolySafe(bodyBuf, [
      [candleX + tilt, candleBaseY - 4 - ch],
      [candleX + 2 + tilt * 0.4, candleBaseY - 5],
      [candleX, candleBaseY - 4],
      [candleX - 2 + tilt * 0.3, candleBaseY - 5],
    ], PAL.fire[2]);
    putSafe(bodyBuf, candleX + tilt * 1.1, candleBaseY - 4 - ch - 1, PAL.fire[1]);
    putSafe(bodyBuf, candleX + tilt * 0.3, candleBaseY - 6, PAL.fire[4]);
    putSafe(bodyBuf, candleX, candleBaseY - 5, PAL.fire[4]);
    if (ch >= 7) {
      drawLineSafe(bodyBuf, candleX + tilt * 0.4, candleBaseY - 5, candleX + tilt * 0.8, candleBaseY - 4 - ch + 2, PAL.fire[4], 1);
    }
  } else {
    putSafe(bodyBuf, candleX, candleBaseY - 5, TINTA_U32);
    drawSmokeTrail(fxBuf, candleX, candleBaseY - 6, 10 + (phase % 2) * 2, phase * 1.1 + 0.5, 1.2);
  }

  // --- CAMADA 7: FX atrás + vara + corrente + lampião hexagonal ---
  if (o.snowKick) drawSnowKick(fxBuf, o.snowKick);
  if (o.whipSmear) drawThermalWhipSmearBack(buf, o.whipSmear[0], o.whipSmear[1], o.whipSmear[2]);

  const staffGrip = o.staffGrip ?? handR;
  const lightPos = [staffGrip[0] + 10, staffGrip[1] - 12];
  drawStaffAndLantern(staffBuf, fxBuf, o, staffGrip[0], staffGrip[1], o.staffAng ?? 0.06, mode, phase, lightPos);

  // Braço frente (ou ambos na frente quando empunha com duas mãos!)
  const drawFrontArm = () => {
    drawCapsuleSolid(bodyBuf, shR[0], shR[1], elbowR[0], elbowR[1], 4.6, 4.2, PAL.coat, { k: 0.85, ambient: 0.25, light: isLit ? [0.55, -0.5, 0.65] : [-0.4, -0.6, 0.6] });
    drawCapsuleSolid(bodyBuf, elbowR[0], elbowR[1], handR[0], handR[1], 4.2, 4.4, PAL.coat, { k: 0.85, ambient: 0.25, light: isLit ? [0.55, -0.5, 0.65] : [-0.4, -0.6, 0.6] });
    drawDisk(bodyBuf, handR[0] - 1, handR[1] - 0.5, 4.0, 3.6, PAL.fur[3]);
    drawDisk(bodyBuf, handR[0] + 0.5, handR[1] + 0.5, 3.5, 3.1, PAL.leather[2]);
    drawLineSafe(bodyBuf, handR[0] - 1, handR[1] - 1, handR[0] + 2, handR[1] - 1, PAL.leather[3], 1);
  };
  const drawFrontLeftArm = () => {
    drawCapsuleSolid(bodyBuf, shL[0], shL[1], elbowL[0], elbowL[1], 4.6, 4.2, PAL.coatBack, { k: 0.78, ambient: 0.26 });
    drawCapsuleSolid(bodyBuf, elbowL[0], elbowL[1], handL[0], handL[1], 4.2, 4.4, PAL.coatBack, { k: 0.78, ambient: 0.26 });
    drawDisk(bodyBuf, handL[0], handL[1], 3.9, 3.5, PAL.fur[2]);
    drawDisk(bodyBuf, handL[0] + 0.5, handL[1] + 0.8, 3.4, 3.0, PAL.leather[2]);
  };

  // --- APLICAR ILUMINAÇÃO DUPLA DINÂMICA NA PERSONAGEM (antes de compor vara/FX!) ---
  const lightPower = o.lightPower ?? (mode === 'off' ? 0 : mode === 'dim' ? 0.45 : mode === 'burst' ? 1.45 : mode === 'crack' ? 1.35 : 1.0);
  // Se o lampião vai estar na frente/atrás do corpo, usamos sempre sua posição real lightPos!
  if (o.leftArmFront) drawFrontLeftArm();
  drawFrontArm();
  applyDualDynamicLighting(bodyBuf, lightPos, lightPower, mode === 'off', !!o.seated);

  // --- CAMADA 8: compor ordem correta (vara atrás ou na frente da personagem) ---
  if (o.staffBehindBody) {
    compositeOver(buf, staffBuf);
    compositeOver(buf, bodyBuf);
  } else {
    compositeOver(buf, bodyBuf);
    compositeOver(buf, staffBuf);
  }

  // --- CAMADA 9: FX principais (smear ponta q13, brasas q11, rachaduras q12, choque q14, assentamento q15, crava q21) ---
  if (o.emberArc) drawEmberArc(fxBuf, o.emberArc);
  if (o.floorCheckCracks) drawFloorCheckCracks(fxBuf, o.floorCheckCracks[0], o.floorCheckCracks[1]);
  if (o.whipSmear) drawThermalWhipSmearFront(fxBuf, lightPos[0], o.whipSmear[2]);
  if (o.thermalCheckBurst) drawThermalCheckBurst(fxBuf, lightPos[0], lightPos[1]);
  if (o.settlingCheckShards) drawSettlingCheckShards(fxBuf);
  if (o.groundFlash) {
    const [gx, kind] = o.groundFlash;
    if (kind === 'ice') {
      drawDisk(fxBuf, gx, Y_SOLA_IN - 1, 11, 2.2, PAL.iceCyan);
      drawDisk(fxBuf, gx, Y_SOLA_IN - 2, 6, 1.5, PAL.iceSpec);
      drawShard(fxBuf, gx - 8, Y_SOLA_IN - 5, 4, 1.6, -2.5, PAL.iceSpec, PAL.iceCyan);
      drawShard(fxBuf, gx + 8, Y_SOLA_IN - 5, 4, 1.6, -0.6, PAL.iceSpec, PAL.iceCyan);
    } else {
      drawDisk(fxBuf, gx, Y_SOLA_IN - 2, 8, 2.4, PAL.fire[3]);
      drawDisk(fxBuf, gx, Y_SOLA_IN - 2, 4, 1.4, PAL.fire[4]);
    }
  }
  if (o.stalagmites) {
    for (const st of o.stalagmites) {
      drawStalagmite(fxBuf, st[0], st[1], st[2], st[3] ?? 0, st[4] ?? true);
    }
  }

  // Compor FX sobre tudo, quantizar, aplicar contorno #2a1b33 IN-PLACE e despeckle4
  compositeOver(buf, fxBuf);
  for (let y = 0; y < L; y++) {
    for (let x = 0; x < L; x++) {
      if (x < SAFE_MIN_X || x > SAFE_MAX_X || y < SAFE_MIN_Y || y > SAFE_MAX_Y) {
        buf.px[y * L + x] = 0;
      }
    }
  }
  quantizeToMaster(buf);
  applyOutlineInPlace(buf);
  despeckle4(buf, 3, protectRect);

  return buf;
}

// Definição exata dos 24 quadros v2
const FRAMES_SPEC = [
  // 0-3 PARADO: respiração calma, leve pêndulo no lampião, chama oscilando (altura 82-88 px)
  { breath: 0, pendAng: 0.00, chainLen: 5, phase: 0, braidSwing: 0, staffAng: 0.05, candleTilt: 0.2 },
  { breath: -1, pendAng: 0.20, chainLen: 5, phase: 1, braidSwing: 1, staffAng: 0.06, handR: [79, 61], staffGrip: [79, 61], candleTilt: 0.9 },
  { breath: -1, pendAng: 0.08, chainLen: 5, phase: 2, braidSwing: 0.5, staffAng: 0.04, handR: [79, 61], staffGrip: [79, 61], candleTilt: 0.3 },
  { breath: 0, pendAng: -0.18, chainLen: 5, phase: 3, braidSwing: -1, staffAng: 0.05, handR: [78, 62], staffGrip: [78, 62], candleTilt: -0.5 },

  // 4-9 RONDA PESADA NA NEVE + FÍSICA REAL DE PÊNDULO NO LAMPIÃO (arco real de 28+ px!)
  // q4: impacto largo bota direita à frente -> lampião ATRASA p/ trás (pendAng -0.84) + neve chutada!
  { lean: 4.0, bx: 55, breath: 0.5, hipDrop: 2.0, footL: [39, 102], footR: [74, 102], handL: [42, 72], handR: [75, 62], staffGrip: [75, 62], staffAng: 0.14, pendAng: -0.84, chainLen: 16, chainSlack: 1, coatSway: -4.5, braidSwing: -3.2, candleTilt: -2.2, candleH: 5, snowKick: { x: 67, dir: -1, power: 1.0 }, phase: 0 },
  // q5: passagem alta (bota esquerda levanta da neve) -> lampião desce em arco (-0.44), rastro na bota plantada
  { lean: 3.5, bx: 56, breath: -1.5, hipDrop: -1.5, footL: [48, 94], footR: [64, 102], handL: [39, 74], handR: [73, 59], staffGrip: [73, 59], staffAng: 0.12, pendAng: -0.44, chainLen: 15, coatSway: -2.0, braidSwing: -1.8, candleTilt: -1.8, candleH: 6, phase: 1 },
  // q6: desacelera -> lampião PASSA DA VERTICAL pra frente (+0.58 overshoot!)
  { lean: 2.0, bx: 56, breath: 0, hipDrop: 0.5, footL: [61, 99], footR: [52, 102], handL: [35, 74], handR: [72, 61], staffGrip: [72, 61], staffAng: 0.08, pendAng: 0.58, chainLen: 16, coatSway: 1.2, braidSwing: 0.8, candleTilt: -0.6, candleH: 5, phase: 2 },
  // q7: contato largo oposto (bota esquerda à frente) -> lampião máximo à frente (+0.88) + neve chutada!
  { lean: 4.0, bx: 54, breath: 0.5, hipDrop: 2.5, footL: [72, 102], footR: [40, 102], handL: [33, 72], handR: [72, 62], staffGrip: [72, 62], staffAng: 0.05, pendAng: 0.88, chainLen: 17, coatSway: 3.5, braidSwing: 2.4, candleTilt: 1.4, candleH: 5, snowKick: { x: 64, dir: -1, power: 1.0 }, phase: 3 },
  // q8: passagem alta oposta (bota direita levanta da neve) -> lampião retorna em arco (+0.36)
  { lean: 3.5, bx: 55, breath: -1.5, hipDrop: -1.5, footL: [64, 102], footR: [53, 94], handL: [37, 73], handR: [74, 59], staffGrip: [74, 59], staffAng: 0.11, pendAng: 0.36, chainLen: 15, coatSway: 1.6, braidSwing: 1.0, candleTilt: -1.5, candleH: 6, phase: 4 },
  // q9: impulso p/ próximo ciclo -> lampião volta pra trás (-0.56)
  { lean: 2.5, bx: 56, breath: 0, hipDrop: 0.5, footL: [51, 102], footR: [65, 98], handL: [41, 72], handR: [75, 61], staffGrip: [75, 61], staffAng: 0.14, pendAng: -0.56, chainLen: 16, coatSway: -2.2, braidSwing: -1.5, candleTilt: -2.0, candleH: 5, phase: 5 },

  // 10-15 CHICOTE PENDULAR CENTRÍFUGO & CHOQUE TÉRMICO EM XADREZ DE GELO (ZERO marretada vertical!)
  // q10 Recolhe: recua bota traseira, puxa vara cruzada ao peito, lampião perto (x=48, y=54) em 'dim' (ponto branco!) + geada na haste!
  { mode: 'dim', bx: 57, lean: -2.5, hipDrop: 1.5, footL: [40, 102], footR: [65, 102], handL: [56, 62], leftArmFront: true, handR: [65, 65], staffGrip: [61, 63], staffAng: -0.95, staffBack: 24, staffFwd: 24, hookLen: 8, hookDir: [-0.9, -0.3], lanternPos: [48, 54], chainSlack: 2, frostStaff: true, coatSway: 2, braidSwing: 2, candleTilt: 1.0, candleH: 4, eyes: 'normal', browAngry: true, lightPower: 0.55, phase: 0 },
  // q11 Carrega: empunha c/ DUAS MÃOS, gira tronco p/ trás, lampião sobe em arco atrás do ombro + trilha curva de brasas douradas!
  { mode: 'lit', bx: 56, lean: -5.5, hipDrop: 1.0, footL: [37, 102], footR: [67, 102], handL: [48, 57], leftArmFront: true, handR: [56, 61], staffGrip: [52, 59], staffAng: -0.82, staffBack: 20, staffFwd: 26, hookLen: 10, hookDir: [-0.95, -0.25], lanternPos: [25, 35], emberArc: [[50, 62], [38, 60], [28, 52], [23, 41]], coatSway: 4.5, braidSwing: 4.5, candleTilt: 2.0, candleH: 6, eyes: 'wide', browAngry: true, lightPower: 1.25, phase: 1 },
  // q12 Aviso/Segura: base larga travada, vela alta, lampião no ápice traseiro EXPLODINDO em estrela dourada 4 pontas + rachaduras xadrez no piso à frente!
  { mode: 'burst', bx: 56, lean: -7.5, hipDrop: 3.0, footL: [34, 102], footR: [71, 102], handL: [45, 55], leftArmFront: true, handR: [54, 59], staffGrip: [50, 57], staffAng: -0.78, staffBack: 20, staffFwd: 26, hookLen: 10, hookDir: [-0.95, -0.2], lanternPos: [24, 29], floorCheckCracks: [70, 121], coatSway: 5.5, braidSwing: 5.5, candleTilt: 0.4, candleH: 9, eyes: 'wide', browAngry: true, lightPower: 1.48, phase: 2 },
  // q13 Golpe/Smear: CHICOTEADA HORIZONTAL CENTRÍFUGA! Smear atrás do corpo + lampião nítido à frente (x=96, y=54) + ponta ciano!
  { mode: 'lit', bx: 51, lean: 9.0, hipDrop: 2.5, footL: [30, 102], footR: [71, 102], handL: [43, 66], handR: [73, 57], staffGrip: [73, 57], staffAng: 1.48, staffBack: 25, staffFwd: 23, hookLen: 8, hookDir: [1.0, -0.08], lanternPos: [96, 54], whipSmear: [16, 94, 54], coatSway: -6.5, braidSwing: -6.0, candleTilt: -3.2, candleH: 6, eyes: 'wide', browAngry: true, lightPower: 1.6, phase: 3 },
  // q14 Impacto: CHOQUE TÉRMICO DA MINA! Clarão solar + placas geométricas de gelo em XADREZ + estilhaços radiais (x=72..122, y=24..102)!
  { mode: 'lit', bx: 50, lean: 6.5, hipDrop: 3.0, footL: [30, 102], footR: [68, 102], handL: [40, 69], handR: [70, 58], staffGrip: [70, 58], staffAng: 1.42, staffBack: 22, staffFwd: 20, hookLen: 8, hookDir: [0.98, -0.1], lanternPos: [93, 54], thermalCheckBurst: true, coatSway: -5.5, braidSwing: -5.0, candleTilt: -2.0, candleH: 7, eyes: 'wide', browAngry: true, lightPower: 1.6, phase: 0 },
  // q15 Volta: recolhe vara p/ guarda, lampião PASSA P/ DENTRO pela inércia da corrente (overshoot real de pêndulo!), placas assentando!
  { mode: 'lit', bx: 56, lean: 2.0, hipDrop: 1.0, footL: [42, 102], footR: [67, 102], handL: [40, 72], handR: [75, 58], staffGrip: [75, 58], staffAng: 0.28, staffBack: 28, staffFwd: 30, hookLen: 10, pendAng: -0.96, chainLen: 21, chainSlack: 4, settlingCheckShards: true, coatSway: 2.5, braidSwing: 2.2, candleTilt: 1.2, candleH: 5, eyes: 'normal', lightPower: 1.1, phase: 1 },

  // 16 DANO: recuo rápido, braço esquerdo sobe defendendo rosto, lampião chicoteado p/ trás
  { lean: -6, bx: 54, hipDrop: 1, headDx: -2, headDy: -1, handL: [49, 51], leftArmFront: true, elbowLDir: -1, handR: [74, 61], staffGrip: [74, 61], staffAng: -0.25, pendAng: -0.58, chainLen: 10, coatSway: 4, braidSwing: 4, candleTilt: 2.2, eyes: 'wide', phase: 2 },

  // 17-18 APAGÃO: vela & lampião apagados, fumaça fria, olhos prata-lua #cdeeff nítidos sob #0b1030, rim-light glacial forte!
  { mode: 'off', bx: 57, hipDrop: 3, lean: 1, headDx: 1, headDy: 2, handL: [42, 76], handR: [77, 67], staffGrip: [77, 67], staffAng: 0.06, pendAng: 0.08, chainLen: 6, braidSwing: 0, eyes: 'normal', phase: 0 },
  { mode: 'off', bx: 57, hipDrop: 4, lean: 2, headDx: 1, headDy: 3, handL: [43, 77], handR: [77, 68], staffGrip: [77, 68], staffAng: 0.08, pendAng: 0.18, chainLen: 6, braidSwing: 0.8, eyes: 'wide', phase: 1 },

  // 19-20 LANTERNA RACHADA: vidro estilhaçado + feixes largos + cacos dourados + rim-light quente!
  { mode: 'crack', bx: 54, lean: -4, headDx: -1, headDy: -1, handL: [35, 73], handR: [76, 61], staffGrip: [76, 61], staffAng: 0.16, staffFwd: 30, hookLen: 12, pendAng: 0.22, chainLen: 6, coatSway: 2.5, braidSwing: 3, candleTilt: 1.4, eyes: 'wide', browAngry: true, lightPower: 1.35, phase: 0 },
  { mode: 'crack', bx: 54, lean: -3, headDx: 0, headDy: 0, handL: [36, 74], handR: [76, 62], staffGrip: [76, 62], staffAng: 0.12, staffFwd: 30, hookLen: 12, pendAng: -0.15, chainLen: 6, coatSway: 1.5, braidSwing: 1.5, candleTilt: -0.8, eyes: 'wide', browAngry: true, lightPower: 1.35, phase: 1 },

  // 21 CRAVA: ambas as mãos na vara vertical cravando no gelo, estalagmites + onda de gelo!
  { bx: 56, lean: 3, hipDrop: 2, handL: [72, 57], leftArmFront: true, elbowLDir: -1, handR: [72, 66], staffGrip: [72, 62], staffAng: 0.0, staffBack: 40, staffFwd: 31, hookLen: 12, pendAng: 0, chainLen: 4, eyes: 'wide', browAngry: true, candleH: 6, phase: 1, groundFlash: [72, 'ice'], stalagmites: [[30, 17, 5, -2, true], [90, 20, 5.5, 0, true], [102, 30, 7, 1.5, true], [114, 18, 5, 2.5, false]] },

  // 22-23 QUEDA: ajoelha (f22) e senta caída (f23) com vara ligada ao lampião no chão em Y=102 (sola=24!)
  { bx: 54, hipDrop: 13, hipY: 75, shY: 51, lean: 5, headDx: 2, headDy: 2, coatBot: 97, footL: [41, 102], footR: [62, 102], handL: [44, 88], handR: [71, 80], staffGrip: [71, 80], staffAng: 0.72, staffBack: 22, staffFwd: 20, groundedLantern: { x: 96 }, mode: 'lit', eyes: 'normal', phase: 0 },
  { bx: 52, hipDrop: 19, hipY: 76, shY: 55, lean: 6, headDx: 4, headDy: 5, coatBot: 100, seated: true, footL: [40, 102], footR: [67, 102], handL: [36, 98], elbowLDir: 1, handR: [70, 88], elbowR: [64, 83], staffGrip: [70, 88], staffAng: 1.08, staffBack: 18, staffFwd: 21, groundedLantern: { x: 99 }, mode: 'off', eyes: 'closed', phase: 2 },
];

function argVal(flag) {
  const idx = process.argv.indexOf(flag);
  return idx >= 0 && idx + 1 < process.argv.length ? process.argv[idx + 1] : null;
}

function drawBlitScaled(dst, src, ox, oy, scale) {
  for (let y = 0; y < src.h * scale; y++) {
    const sy = (y / scale) | 0;
    const dy = oy + y;
    if (dy < 0 || dy >= dst.h) continue;
    for (let x = 0; x < src.w * scale; x++) {
      const sx = (x / scale) | 0;
      const dx = ox + x;
      if (dx < 0 || dx >= dst.w) continue;
      const c = src.px[sy * src.w + sx];
      if ((c >>> 24) >= 128) dst.px[dy * dst.w + dx] = c;
    }
  }
}

// Palco 420×440 (sprite 3× = 384×384 embaixo + barra HUD topo com P.text(..., 2))
function makeStageFrame(frameBuf, fi, title, subtitle, bgHex, accentHex) {
  const W = 420, H = 440;
  const stage = new P.Buf(W, H);
  stage.clear(hx(bgHex));
  // Barra HUD superior
  stage.rect(0, 0, W, 44, hx('#22172c'));
  stage.rect(0, 44, W, 46, hx(accentHex));
  P.text(stage, 12, 8, title, hx('#fff6e0'), 2);
  P.text(stage, 12, 26, subtitle, hx(accentHex), 2);
  const qTag = `Q${fi}`;
  const qw = P.textWidth(qTag, 2);
  P.text(stage, W - qw - 12, 16, qTag, hx('#cdeeff'), 2);

  // Linha chão sutil em y_sprite = 104 -> oy = 48, 48 + 104*3 = 360
  const oy = 48;
  const ox = 18;
  const floorY = oy + 104 * 3;
  stage.rect(18, floorY, W - 18, floorY + 2, hx('#3f8cb8'));
  stage.rect(18, floorY + 2, W - 18, floorY + 4, hx('#2f4468'));

  drawBlitScaled(stage, frameBuf, ox, oy, 3);
  return stage;
}

// Vitrine estática (3×, fundo #160d1c e #0b1030 no apagão: Q10..Q15 + Q0, Q5, Q8, Q17, Q19, Q21, Q23 + escala 1× real!)
function buildVitrine(frames) {
  const cell = L * 3; // 384
  const pad = 16;
  const hdr = 30;
  const cols = 6;
  // Linha 1: Q10 -> Q11 -> Q12 -> Q13 -> Q14 -> Q15 (tira passo a passo do ataque!)
  // Linha 2: Q0, Q5, Q8, Q17(apagão), Q19(rachada), Q21(crava)
  // Rodapé: Q23 (queda 3×) + escala 1× real de Q0, Q5, Q12, Q13, Q14, Q17, Q21, Q23
  const row1 = [
    [10, 'Q10 RECOLHE (DIM)', '#160d1c'],
    [11, 'Q11 CARREGA (ARCO)', '#160d1c'],
    [12, 'Q12 AVISO (ESTRELA)', '#160d1c'],
    [13, 'Q13 CHICOTE (SMEAR)', '#160d1c'],
    [14, 'Q14 CHOQUE (XADREZ)', '#160d1c'],
    [15, 'Q15 VOLTA (INERCIA)', '#160d1c'],
  ];
  const row2 = [
    [0, 'Q0 PARADO', '#160d1c'],
    [5, 'Q5 RONDA NEVE', '#160d1c'],
    [8, 'Q8 RONDA PENDULO', '#160d1c'],
    [17, 'Q17 APAGAO', '#0b1030'],
    [19, 'Q19 RACHADA', '#160d1c'],
    [21, 'Q21 CRAVA', '#160d1c'],
  ];
  const W = pad + cols * (cell + pad);
  const titleH = 44;
  const rowH = hdr + cell;
  const footH = 228;
  const H = titleH + rowH + pad + rowH + pad + footH + pad;
  const out = new P.Buf(W, H);
  out.clear(hx('#160d1c'));

  P.text(out, pad, 14, 'LANTERNEIRA DE GELO V2 - CHICOTE PENDULAR E CHOQUE TERMICO XADREZ (3X)', hx('#ffe08a'), 2);

  const drawRow = (items, y0) => {
    items.forEach(([fi, lbl, bg], i) => {
      const x0 = pad + i * (cell + pad);
      out.rect(x0, y0, x0 + cell, y0 + hdr - 4, hx('#22172c'));
      P.text(out, x0 + 8, y0 + 8, lbl, fi === 17 ? hx('#cdeeff') : hx('#fff6e0'), 2);
      out.rect(x0, y0 + hdr, x0 + cell, y0 + hdr + cell, hx(bg));
      out.rect(x0, y0 + hdr + 104 * 3, x0 + cell, y0 + hdr + 104 * 3 + 2, hx('#3f8cb8'));
      drawBlitScaled(out, frames[fi], x0, y0 + hdr, 3);
    });
  };
  drawRow(row1, titleH);
  drawRow(row2, titleH + rowH + pad);

  // Rodapé: Q23 queda (2× completo com fumaça inteira!) + fila 1× real
  const fy = titleH + rowH * 2 + pad * 2;
  out.rect(pad, fy, pad + 320, fy + footH, hx('#160d1c'));
  out.rect(pad, fy, pad + 320, fy + 24, hx('#22172c'));
  P.text(out, pad + 8, fy + 7, 'Q23 QUEDA (2X)', hx('#cdeeff'), 2);
  const q23Crop = new P.Buf(L, 96);
  for (let y = 0; y < 96; y++) {
    for (let x = 0; x < L; x++) q23Crop.px[y * L + x] = frames[23].px[(y + 12) * L + x];
  }
  out.rect(pad, fy + 26, pad + 256, fy + 26 + 192, hx('#160d1c'));
  out.rect(pad, fy + 26 + 92 * 2 - 2, pad + 256, fy + 26 + 92 * 2, hx('#3f8cb8'));
  drawBlitScaled(out, q23Crop, pad, fy + 26, 2);

  // Escala 1× real de poses-chave
  const sx0 = pad + 340;
  const sKeys = [0, 5, 10, 11, 12, 13, 14, 15, 17, 19, 21, 23];
  out.rect(sx0, fy, W - pad, fy + 24, hx('#22172c'));
  P.text(out, sx0 + 10, fy + 7, 'ESCALA 1X REAL (Q0 Q5 Q10 Q11 Q12 Q13 Q14 Q15 Q17 Q19 Q21 Q23)', hx('#ffe08a'), 2);
  sKeys.forEach((fi, idx) => {
    const cx = sx0 + 16 + idx * 144;
    const cy = fy + 40;
    out.rect(cx, cy, cx + L, cy + L, hx(fi === 17 ? '#0b1030' : '#160d1c'));
    out.rect(cx, cy + 104, cx + L, cy + 105, hx('#3f8cb8'));
    drawBlitScaled(out, frames[fi], cx, cy, 1);
    P.text(out, cx + 4, cy + 4, `Q${fi}`, fi === 17 ? hx('#cdeeff') : hx('#ffe08a'), 1);
  });

  return out;
}

function buildAll() {
  const frames = FRAMES_SPEC.map((spec) => renderFrame(spec));
  const grade = new P.Buf(L * 6, L * 4);
  const strip = new P.Buf(L * N_FRAMES, L);

  for (let i = 0; i < N_FRAMES; i++) {
    const f = frames[i];
    const gx = (i % 6) * L;
    const gy = Math.floor(i / 6) * L;
    for (let y = 0; y < L; y++) {
      for (let x = 0; x < L; x++) {
        const c = f.px[y * L + x];
        grade.px[(gy + y) * grade.w + (gx + x)] = c;
        strip.px[y * strip.w + (i * L + x)] = c;
      }
    }
  }

  // Prévia 4×2 poses-chave (zoom 3× sobre #4a4152)
  const keys = [0, 5, 12, 13, 14, 17, 19, 23];
  const prevBase = new P.Buf(L * 4, L * 2);
  prevBase.clear(hx('#4a4152'));
  keys.forEach((fi, k) => {
    const f = frames[fi];
    const ox = (k % 4) * L;
    const oy = Math.floor(k / 4) * L;
    for (let y = 0; y < L; y++) {
      for (let x = 0; x < L; x++) {
        const c = f.px[y * L + x];
        if ((c >>> 24) >= 128) prevBase.px[(oy + y) * prevBase.w + (ox + x)] = c;
      }
    }
  });
  const previa = prevBase.scaled(3);

  const outSheet = argVal('--sheet') ?? path.join(ROOT, 'web/arte/lanterneira_gelo.png');
  const outGrid = argVal('--grid') ?? path.join(__dirname, 'lanterneira.png');
  const outPrevia = argVal('--previa') ?? path.join(__dirname, 'lanterneira-previa.png');
  const outGif = argVal('--gif') ?? path.join(__dirname, 'lanterneira.gif');
  const outBrain = argVal('--brain');

  fs.mkdirSync(path.dirname(outSheet), { recursive: true });
  fs.mkdirSync(path.dirname(outGrid), { recursive: true });
  fs.writeFileSync(outSheet, P.png(strip));
  fs.writeFileSync(outGrid, P.png(grade));
  fs.writeFileSync(outPrevia, P.png(previa));

  // GIF geral em arte/mina/lanterneira.gif (scale 2, timing decente em MS!)
  const gifSeq = Array.from({ length: N_FRAMES }, (_, i) => i);
  const gifDelays = gifSeq.map((fi) => (fi === 12 || fi === 14 ? 540 : fi === 23 ? 850 : fi === 13 ? 200 : 240));
  const gifFrames = gifSeq.map((fi) => {
    const bg = new P.Buf(L, L);
    bg.clear(hx(fi === 17 || fi === 18 ? '#0b1030' : '#160d1c'));
    compositeOver(bg, frames[fi]);
    return bg;
  });
  fs.writeFileSync(outGif, P.gif(gifFrames, { delay: gifDelays, scale: 2, loop: 0 }));

  let atkMs = 0, animMs = 0;
  if (outBrain) {
    fs.mkdirSync(outBrain, { recursive: true });
    // 1) Vitrine 3x + 1x real
    const vit = buildVitrine(frames);
    fs.writeFileSync(path.join(outBrain, 'lanterneira_vitrine.png'), P.png(vit));

    // 2) GIF ataque (3x palco 420x440, normal + replay CAMERA LENTA 0.5X)
    const atkPlan = [
      [0, 320, 'CHICOTE TERMICO', 'PREPARO', '#160d1c', '#f2b63d'],
      [1, 320, 'CHICOTE TERMICO', 'PREPARO', '#160d1c', '#f2b63d'],
      [10, 340, 'CHICOTE TERMICO', 'RECOLHE (DIM)', '#160d1c', '#f08a3c'],
      [11, 340, 'CHICOTE TERMICO', 'CARREGA ARCO', '#160d1c', '#f08a3c'],
      [12, 650, 'CHICOTE TERMICO', 'AVISO ESTRELA', '#160d1c', '#ffe08a'],
      [13, 180, 'CHICOTE TERMICO', 'GOLPE SMEAR', '#160d1c', '#6bd6ec'],
      [14, 620, 'CHICOTE TERMICO', 'CHOQUE XADREZ', '#160d1c', '#6bd6ec'],
      [15, 420, 'CHICOTE TERMICO', 'VOLTA INERCIA', '#160d1c', '#f2b63d'],
      // Replay imediato em câmera lenta 0.5x!
      [10, 520, 'CAMERA LENTA 0.5X', 'RECOLHE (DIM)', '#160d1c', '#6bd6ec'],
      [11, 520, 'CAMERA LENTA 0.5X', 'CARREGA ARCO', '#160d1c', '#6bd6ec'],
      [12, 800, 'CAMERA LENTA 0.5X', 'AVISO ESTRELA', '#160d1c', '#ffe08a'],
      [13, 420, 'CAMERA LENTA 0.5X', 'GOLPE SMEAR', '#160d1c', '#6bd6ec'],
      [14, 800, 'CAMERA LENTA 0.5X', 'CHOQUE XADREZ', '#160d1c', '#6bd6ec'],
      [15, 560, 'CAMERA LENTA 0.5X', 'VOLTA INERCIA', '#160d1c', '#6bd6ec'],
      [0, 420, 'CHICOTE TERMICO', 'FIM DO GOLPE', '#160d1c', '#f2b63d'],
    ];
    const atkFrames = atkPlan.map(([fi, , t, s, bg, ac]) => makeStageFrame(frames[fi], fi, t, s, bg, ac));
    const atkDelays = atkPlan.map((x) => x[1]);
    atkMs = atkDelays.reduce((a, b) => a + b, 0);
    fs.writeFileSync(path.join(outBrain, 'lanterneira_ataque.gif'), P.gif(atkFrames, { delay: atkDelays, scale: 1, loop: 0 }));

    // 3) GIF ciclo completo rotulado (total ~13.3s >= 9500ms!)
    const animPlan = [
      // 1. PARADO (2 ciclos × 4 × 280ms = 2240ms)
      ...[0, 1, 2, 3, 0, 1, 2, 3].map((fi) => [fi, 280, '1. PARADO', 'RESPIRACAO CALMA', '#160d1c', '#f2b63d']),
      // 2. RONDA PENDULO (2 ciclos × 6 × 180ms = 2160ms)
      ...[4, 5, 6, 7, 8, 9, 4, 5, 6, 7, 8, 9].map((fi) => [fi, 180, '2. RONDA PENDULO', 'PASSADA NA NEVE', '#160d1c', '#a3cbe3']),
      // 3. CHICOTE TERMICO (hold 620ms em q12 e q14!)
      [10, 340, '3. CHICOTE TERMICO', 'RECOLHE (DIM)', '#160d1c', '#f08a3c'],
      [11, 340, '3. CHICOTE TERMICO', 'CARREGA ARCO', '#160d1c', '#f08a3c'],
      [12, 620, '3. CHICOTE TERMICO', 'AVISO ESTRELA', '#160d1c', '#ffe08a'],
      [13, 220, '3. CHICOTE TERMICO', 'CHICOTE SMEAR', '#160d1c', '#6bd6ec'],
      [14, 620, '3. CHICOTE TERMICO', 'CHOQUE XADREZ', '#160d1c', '#6bd6ec'],
      [15, 440, '3. CHICOTE TERMICO', 'VOLTA INERCIA', '#160d1c', '#f2b63d'],
      // Segundo ataque rápido p/ leitura gostosa (~13s total)
      [10, 340, '3. CHICOTE TERMICO', 'RECOLHE (DIM)', '#160d1c', '#f08a3c'],
      [11, 340, '3. CHICOTE TERMICO', 'CARREGA ARCO', '#160d1c', '#f08a3c'],
      [12, 620, '3. CHICOTE TERMICO', 'AVISO ESTRELA', '#160d1c', '#ffe08a'],
      [13, 220, '3. CHICOTE TERMICO', 'CHICOTE SMEAR', '#160d1c', '#6bd6ec'],
      [14, 620, '3. CHICOTE TERMICO', 'CHOQUE XADREZ', '#160d1c', '#6bd6ec'],
      [15, 440, '3. CHICOTE TERMICO', 'VOLTA INERCIA', '#160d1c', '#f2b63d'],
      // 4. APAGAO / RACHADA / CRAVA (500ms/q, fundo #0b1030 no apagão!)
      [17, 500, '4. APAGAO/RACHADA/CRAVA', 'APAGAO LUNAR', '#0b1030', '#cdeeff'],
      [18, 500, '4. APAGAO/RACHADA/CRAVA', 'APAGAO LUNAR', '#0b1030', '#cdeeff'],
      [19, 500, '4. APAGAO/RACHADA/CRAVA', 'LANTERNA RACHADA', '#160d1c', '#ffe08a'],
      [20, 500, '4. APAGAO/RACHADA/CRAVA', 'LANTERNA RACHADA', '#160d1c', '#ffe08a'],
      [21, 560, '4. APAGAO/RACHADA/CRAVA', 'CRAVA NO GELO', '#160d1c', '#6bd6ec'],
      // 5. DANO E QUEDA (segurando 950ms em q23!)
      [16, 420, '5. DANO E QUEDA', 'DANO RECUO', '#160d1c', '#f08a3c'],
      [22, 540, '5. DANO E QUEDA', 'AJOELHA', '#160d1c', '#a3cbe3'],
      [23, 950, '5. DANO E QUEDA', 'QUEDA APAGADA', '#160d1c', '#cdeeff'],
    ];
    const animFrames = animPlan.map(([fi, , t, s, bg, ac]) => makeStageFrame(frames[fi], fi, t, s, bg, ac));
    const animDelays = animPlan.map((x) => x[1]);
    animMs = animDelays.reduce((a, b) => a + b, 0);
    fs.writeFileSync(path.join(outBrain, 'lanterneira_anim.gif'), P.gif(animFrames, { delay: animDelays, scale: 1, loop: 0 }));
  }

  console.log(`OK sheet=${strip.w}x${strip.h} grid=${grade.w}x${grade.h} previa=${previa.w}x${previa.h} gif=${gifFrames.length}f pal=${MASTER_HEX.length}c atkMs=${atkMs} animMs=${animMs}`);
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  buildAll();
}

export { framesSpecLength, renderFrame, FRAMES_SPEC };
function framesSpecLength() { return N_FRAMES; }
