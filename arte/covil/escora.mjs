// A Escora Viva v2 — chefe do Covil das Raízes.
// Evolução do design 3/4 aprovado usando Codixel (P.ik + P.solid + placas longitudinais limpas).
// Locomoção v2 (q4-9): Passada Sísmica Assimétrica de Colosso-Ent (ombros, nós quase no chão, gavinhas, overlapping lag, pêndulo).
// Ataque v2 (q10-15): Mergulho Subterrâneo & Mandíbula de Raízes de Pau-Brasa (submersão do braço + túnel estufando + chicote + mandíbula viva).
// Grade: arte/covil/escora.png (768x512, 6x4) | Folha do jogo: web/arte/escora_viva.png (3072x128, 24q 128x128, sola: 24).
// 0-3 parado, 4-9 andar, 10-15 bater, 16 dano, 17-19 escorar (fornalha aberta), 20-21 prender, 22-23 queda.
import { createRequire } from 'node:module';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const require = createRequire(import.meta.url);
const P = require('/home/gabedsam01/meus_projetos/vale-dos-ecos/.agents/plugins/vale-gamedev/skills/codixel/core/pixel.js');

const AQUI = path.dirname(fileURLToPath(import.meta.url));
const RAIZ = path.resolve(AQUI, '../..');
const W = 128, H = 128, Y_SOLA = 103; // anatomia interna ate y=103; contorno inferior em y=104 (sola: 24)

// Paleta estrita e coesa (24 cores aprovadas; zero cor < #2a1b33; zero #000000/#ffffff/#7fe0c0/#7fe3c4).
const hex = (h) => {
  const n = parseInt(h.slice(1), 16);
  return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
};
const C = {
  ink: hex('#2a1b33'),
  // Casca viva (tronco, braços, pernas, cabeça, raízes)
  b0: hex('#4e2e34'),
  b1: hex('#74453a'),
  b2: hex('#a26a48'),
  b3: hex('#d19a68'),
  b4: hex('#ebc18d'),
  // Viga de mina (madeira seca mais dourada para separar dos ombros)
  w0: hex('#6e4128'),
  w1: hex('#9a6238'),
  w2: hex('#c98a4e'),
  w3: hex('#f0dcb8'),
  // Ferro rebitado (braçadeiras, corrente, lampião)
  m0: hex('#4a4152'),
  m1: hex('#8b8494'),
  m2: hex('#c9c3cf'),
  // Musgo, samambaias e broto vivo
  g0: hex('#2f5d52'),
  g1: hex('#467f5a'),
  g2: hex('#6fa866'),
  g3: hex('#a9c45c'),
  // Fornalha / Brasa / Pau-Brasa / Lampião / Olhos
  f0: hex('#a33a35'),
  f1: hex('#ff6a2c'),
  f2: hex('#ff8a3c'),
  f3: hex('#ffd84a'),
  f4: hex('#ffe08a'),
  f5: hex('#fff6e0'),
  // Cinzas apagados / pedregulhos (escorar / queda q23)
  d0: hex('#5f4d5e'),
  d1: hex('#8d7a86'),
  d2: hex('#645d73'),
};

const RAMP_BARK = [C.b0, C.b1, C.b2, C.b3, C.b4];
const RAMP_BARK_BACK = [C.b0, C.b0, C.b1, C.b2, C.b3];
const RAMP_BARK_DARK = [C.b0, C.b1, C.b1, C.b2, C.b3];
const RAMP_PAU_BRASA = [C.b0, C.f0, C.b2, C.f2, C.f3];
const RAMP_BEAM = [C.b0, C.w0, C.w1, C.w2, C.b4];
const RAMP_IRON = [C.m0, C.d2, C.m1, C.m2];
const RAMP_MOSS = [C.g0, C.g1, C.g2, C.g3];
const RAMP_ROCK = [C.m0, C.d2, C.d1, C.m2];

const INK_U32 = P.col(C.ink);
const LIGHT = [-0.55, -0.66, 0.51];

function makeBuf() { return new P.Buf(W, H); }

// Copia src -> dst adicionando uma linha fina de oclusão (B0) onde a peça frontal toca uma já existente.
function composite(dst, src, ocl = true, oclCol = C.b0) {
  const oc = P.col(oclCol);
  for (let y = 1; y < H - 1; y++) {
    for (let x = 1; x < W - 1; x++) {
      const i = y * W + x;
      const sc = src.px[i];
      if (!(sc >>> 24)) continue;
      if (ocl) {
        const isEdge =
          !(src.px[i - 1] >>> 24) ||
          !(src.px[i + 1] >>> 24) ||
          !(src.px[i - W] >>> 24) ||
          !(src.px[i + W] >>> 24);
        if (isEdge) {
          const under =
            (dst.px[i - 1] >>> 24) ||
            (dst.px[i + 1] >>> 24) ||
            (dst.px[i - W] >>> 24) ||
            (dst.px[i + W] >>> 24) ||
            (dst.px[i] >>> 24);
          if (under) {
            dst.px[i] = oc;
            continue;
          }
        }
      }
      dst.px[i] = sc;
    }
  }
}

function blitOver(dst, src) { composite(dst, src, false); }

// Placas longitudinais de casca determinísticas (ZERO ruído aleatório por pixel!)
function barkShade(cx, cy, freq = 0.62, tilt = 0.1, seed = 0) {
  return (x, y) => {
    const dx = x - cx;
    const dy = y - cy;
    const warp = Math.sin(dy * 0.16 + seed) * 1.15;
    const s = Math.sin((dx + dy * tilt + warp) * freq + seed * 1.7);
    if (s < -0.78) return 0.6;
    if (s < -0.45) return 0.84;
    if (s > 0.6) return 1.18;
    return 1.0;
  };
}

// Restringe estritamente a área útil segura (evita clips na borda e trava chão em Y_SOLA)
function clampSafe(buf, maxY = Y_SOLA) {
  for (let y = 0; y < H; y++) {
    for (let x = 0; x < W; x++) {
      if (y > maxY || y < 3 || x < 3 || x > W - 4) buf.px[y * W + x] = 0;
    }
  }
}
function clampGround(buf, maxY = Y_SOLA) { clampSafe(buf, maxY); }

// Helper para desenhar curva cúbica de cápsulas (usada em raízes trançadas e chicote!)
function bezierPt(p0, p1, p2, t) {
  const mt = 1 - t;
  return [
    mt * mt * p0[0] + 2 * mt * t * p1[0] + t * t * p2[0],
    mt * mt * p0[1] + 2 * mt * t * p1[1] + t * t * p2[1],
  ];
}

function bezierPrims(p0, p1, p2, r0, r1, steps = 10) {
  const prims = [];
  let prev = p0;
  for (let i = 1; i <= steps; i++) {
    const t = i / steps;
    const cur = bezierPt(p0, p1, p2, t);
    const ra = P.lerp(r0, r1, (i - 1) / steps);
    const rb = P.lerp(r0, r1, t);
    prims.push(P.cap(prev[0], prev[1], cur[0], cur[1], ra, rb));
    prev = cur;
  }
  return prims;
}

// Aplica manto fofo de musgo/folhagem em relevo 3D
function drawMossCluster(buf, clumps, light = LIGHT, ocl = true) {
  const prims = clumps.map(([x, y, rx, ry, rot = 0]) => P.ell(x, y, rx, ry, rot));
  const m = makeBuf();
  P.solid(m, prims, RAMP_MOSS, { k: 1.25, ambient: 0.3, light, dark: 1.1 });
  composite(buf, m, ocl, C.g0);
}

// Folha/samambaia limpa e espessa (lê em 1x!)
function drawFern(buf, x0, y0, angle, len, curl = 0.25) {
  const steps = Math.max(4, Math.round(len));
  let ang = angle;
  for (let i = 0; i <= steps; i++) {
    const t = i / steps;
    const px = x0 + Math.cos(ang) * (i * 0.95);
    const py = y0 + Math.sin(ang) * (i * 0.95);
    ang += curl / steps;
    const col = t > 0.72 ? C.g3 : t > 0.36 ? C.g2 : t > 0.1 ? C.g1 : C.g0;
    const nx = -Math.sin(ang), ny = Math.cos(ang);
    buf.pset(px, py, col);
    if (t < 0.78) {
      buf.pset(px + nx * 1.1, py + ny * 1.1, t > 0.45 ? C.g3 : C.g2);
      buf.pset(px - nx * 1.1, py - ny * 1.1, t > 0.35 ? C.g1 : C.g0);
    }
    if (i % 2 === 1 && t < 0.75 && t > 0.15) {
      buf.pset(px + nx * 2.1, py + ny * 2.1, C.g2);
      buf.pset(px - nx * 2.1, py - ny * 2.1, C.g0);
    }
  }
}

// Broto vivo no topo (compacto para manter idle em 80-88 px)
function drawSprout(buf, x, y, tilt = 0) {
  const m = makeBuf();
  const tx = x + tilt * 3.0, ty = y - 4.5;
  P.solid(m, [
    P.cap(x, y, tx, ty, 1.25, 0.95),
    P.ell(tx - 3.6, ty - 1.2, 3.6, 2.0, -0.5 + tilt * 0.2),
    P.ell(tx + 3.8, ty - 1.8, 3.8, 2.1, 0.45 + tilt * 0.2),
    P.ell(tx + 0.2, ty - 4.0, 1.9, 2.6, tilt * 0.35),
  ], RAMP_MOSS, { k: 0.85, ambient: 0.36, light: LIGHT, dark: 1.16 });
  composite(buf, m, true, C.g0);
}

// Folha solta 3x2/4x3 (sempre cluster limpo, ZERO speckle 1px!)
function drawLeaf(buf, x, y, flip = 0) {
  const ix = Math.round(x), iy = Math.round(y);
  if (ix < 5 || ix > W - 9 || iy < 5 || iy > Y_SOLA - 4) return;
  if (flip) {
    buf.rect(ix, iy, ix + 3, iy + 2, C.g1);
    buf.rect(ix, iy, ix + 2, iy + 1, C.g3);
    buf.rect(ix + 2, iy + 1, ix + 4, iy + 2, C.g2);
  } else {
    buf.rect(ix, iy, ix + 3, iy + 2, C.g1);
    buf.rect(ix + 1, iy, ix + 3, iy + 1, C.g3);
    buf.rect(ix - 1, iy + 1, ix + 1, iy + 2, C.g0);
  }
}

// Torrão sólido de terra/casca (cluster 3x2..5x4 sem virar ruído)
function drawClod(buf, x, y, w = 4, h = 3, warm = false) {
  const ix = Math.round(x), iy = Math.round(y);
  if (ix < 5 || ix + w > W - 5 || iy < 5 || iy + h > Y_SOLA) return;
  buf.rect(ix, iy, ix + w, iy + h, C.b0);
  buf.rect(ix, iy, ix + Math.max(2, w - 1), iy + Math.max(1, h - 1), warm ? C.b2 : C.b1);
  if (w >= 3 && h >= 2) buf.rect(ix, iy, ix + 2, iy + 1, warm ? C.f2 : C.b3);
}

// Fagulha de brasa 2x2 ou cruz 3x3 limpa
function drawSpark(buf, x, y, hot = false) {
  const ix = Math.round(x), iy = Math.round(y);
  if (ix < 5 || ix > W - 7 || iy < 5 || iy > Y_SOLA - 3) return;
  if (hot) {
    buf.rect(ix, iy, ix + 2, iy + 2, C.f3);
    buf.rect(ix, iy, ix + 1, iy + 1, C.f5);
  } else {
    buf.rect(ix, iy, ix + 2, iy + 2, C.f1);
    buf.pset(ix, iy, C.f4);
  }
}

// Viga pesada de mina com braçadeiras de ferro rebitado e lampião grande (10x14 px)
function drawBeam(buf, cx, cy, halfLen, tiltRad, {
  straps = [-19, 19],
  lantern = true,
  lit = true,
  lanternSway = 0,
  strapDown = 9,
  strapAnchorY = null,
} = {}) {
  const ca = Math.cos(tiltRad), sa = Math.sin(tiltRad);
  const pt = (s, n = 0) => [cx + s * ca - n * sa, cy + s * sa + n * ca];
  const pL = pt(-halfLen), pR = pt(halfLen);

  const b = makeBuf();
  P.solid(b, [
    P.cap(pL[0], pL[1], pR[0], pR[1], 4.6, 4.6),
    P.cap(pL[0], pL[1] - 1.4, pR[0], pR[1] - 1.4, 3.0, 3.0),
    P.cap(pL[0], pL[1] + 1.4, pR[0], pR[1] + 1.4, 3.0, 3.0),
  ], RAMP_BEAM, {
    k: 0.7,
    ambient: 0.28,
    light: LIGHT,
    dark: 1.06,
    shade: (x, y) => {
      const s = (x - cx) * ca + (y - cy) * sa;
      const n = -(x - cx) * sa + (y - cy) * ca;
      const grain = Math.sin((n + Math.sin(s * 0.08) * 0.8) * 1.15);
      if (grain < -0.78) return 0.72;
      if (grain > 0.7) return 1.14;
      return 1.0;
    },
  });

  // Ponta esquerda cortada com anéis claros de madeira seca
  const endL = makeBuf();
  P.solid(endL, [P.ell(pL[0] - ca * 0.6, pL[1] - sa * 0.6, 3.2, 4.7, tiltRad)], [C.w0, C.w1, C.w2, C.w3], { k: 0.5, ambient: 0.38, light: LIGHT, dark: 1.1 });
  endL.pset(pL[0] - ca * 0.8, pL[1] - sa * 0.8, C.w0);
  composite(b, endL, true, C.w0);

  // Ponta direita marcada
  const rCap = pt(halfLen - 0.4);
  b.rect(Math.round(rCap[0]), Math.round(rCap[1]) - 1, Math.round(rCap[0]) + 1, Math.round(rCap[1]) + 1, C.w0);
  b.pset(rCap[0], rCap[1] - 1, C.w2);

  // Braçadeiras grossas de ferro rebitado
  for (const sOff of straps) {
    const cTop = pt(sOff, -5.0);
    const cBot = pt(sOff, 5.0);
    const st = makeBuf();
    P.solid(st, [P.cap(cTop[0], cTop[1], cBot[0], cBot[1], 2.8, 2.8)], RAMP_IRON, {
      k: 0.6, ambient: 0.25, light: LIGHT, gloss: 0.35, shine: 8, dark: 1.05,
    });
    if (strapDown > 0) {
      const a0 = pt(sOff, 3.8);
      const ay = strapAnchorY != null ? strapAnchorY : a0[1] + strapDown;
      P.solid(st, [P.cap(a0[0], a0[1], a0[0] + (sOff > 0 ? -1.5 : 1.5), ay, 2.0, 1.8)], RAMP_IRON, {
        k: 0.6, ambient: 0.22, light: LIGHT, dark: 0.96,
      });
    }
    const r1 = pt(sOff - 0.3, -2.4), r2 = pt(sOff - 0.3, 2.3);
    st.rect(Math.round(r1[0]), Math.round(r1[1]), Math.round(r1[0]) + 2, Math.round(r1[1]) + 1, C.m2);
    st.rect(Math.round(r2[0]), Math.round(r2[1]), Math.round(r2[0]) + 2, Math.round(r2[1]) + 1, C.m2);
    composite(b, st, true, C.m0);
  }

  composite(buf, b, true, C.b0);

  if (lantern) {
    drawLanternOnly(buf, cx, cy, halfLen, tiltRad, { lit, lanternSway });
  }
}

// Lampião de mina (10x14 px) com corrente em arco de pêndulo pesado!
function drawLanternOnly(buf, cx, cy, halfLen, tiltRad, { lit = true, lanternSway = 0, chainLen = 6 } = {}) {
  const ca = Math.cos(tiltRad), sa = Math.sin(tiltRad);
  const hook = [cx + (halfLen - 4) * ca - 4.2 * sa, cy + (halfLen - 4) * sa + 4.2 * ca];
  const dx = lanternSway * 1.45;
  const lift = Math.min(2.5, Math.abs(lanternSway) * 0.35);
  const lx = Math.max(10, Math.min(W - 10, Math.round(hook[0] + dx)));
  const ly = Math.min(Y_SOLA - 14, Math.max(14, Math.round(hook[1] + chainLen - lift)));
  const ln = makeBuf();

  ln.rect(Math.round(hook[0]) - 1, Math.round(hook[1]) - 1, Math.round(hook[0]) + 2, Math.round(hook[1]) + 2, C.m0);
  ln.pset(hook[0], hook[1], C.m2);
  const nLinks = Math.max(2, Math.round(Math.hypot(lx - hook[0], ly - hook[1]) / 2.2));
  for (let i = 1; i <= nLinks; i++) {
    const t = i / nLinks;
    const curve = Math.sin(t * Math.PI) * (lanternSway * -0.45);
    const cx2 = P.lerp(hook[0], lx, t) + curve;
    const cy2 = P.lerp(hook[1] + 1, ly, t);
    ln.rect(Math.round(cx2) - 1, Math.round(cy2), Math.round(cx2) + 1, Math.round(cy2) + 2, i % 2 ? C.m1 : C.m0);
    if (i % 2) ln.pset(cx2, cy2, C.m2);
  }

  const tx = lx - 5, ty = ly;
  // Alça e chapéu
  ln.rect(tx + 2, ty, tx + 8, ty + 2, C.m0);
  ln.rect(tx + 3, ty, tx + 7, ty + 1, C.m2);
  ln.rect(tx + 1, ty + 2, tx + 9, ty + 4, C.m0);
  ln.rect(tx + 2, ty + 2, tx + 8, ty + 3, C.m1);
  ln.rect(tx + 2, ty + 2, tx + 5, ty + 3, C.m2);

  // Vidro largo aceso / apagado
  if (lit) {
    ln.rect(tx + 1, ty + 4, tx + 9, ty + 11, C.f0);
    ln.rect(tx + 2, ty + 4, tx + 8, ty + 11, C.f1);
    ln.rect(tx + 2, ty + 5, tx + 8, ty + 10, C.f2);
    ln.rect(tx + 3, ty + 5, tx + 7, ty + 9, C.f3);
    ln.rect(tx + 3, ty + 6, tx + 7, ty + 9, C.f4);
    ln.rect(tx + 4, ty + 6, tx + 6, ty + 8, C.f5);
  } else {
    ln.rect(tx + 1, ty + 4, tx + 9, ty + 11, C.m0);
    ln.rect(tx + 2, ty + 5, tx + 8, ty + 10, C.d0);
    ln.rect(tx + 3, ty + 6, tx + 6, ty + 8, C.d2);
  }

  // Gaiola de ferro
  ln.rect(tx, ty + 4, tx + 1, ty + 11, C.m0);
  ln.rect(tx + 9, ty + 4, tx + 10, ty + 11, C.m0);
  ln.rect(tx + 2, ty + 4, tx + 3, ty + 11, C.m0);
  ln.rect(tx + 7, ty + 4, tx + 8, ty + 11, C.m0);
  ln.rect(tx + 2, ty + 6, tx + 3, ty + 8, C.m1);
  ln.rect(tx + 7, ty + 6, tx + 8, ty + 8, C.m1);

  // Base de ferro
  ln.rect(tx + 1, ty + 11, tx + 9, ty + 13, C.m0);
  ln.rect(tx + 2, ty + 11, tx + 8, ty + 12, C.m1);
  ln.rect(tx + 2, ty + 13, tx + 8, ty + 14, C.m0);

  clampGround(ln, Y_SOLA);
  composite(buf, ln, false);
}

// ---------- Veio de seiva/brasa limpa sobre segmento (fino p/ preservar massa da madeira!) ----------
function drawSapVein(buf, p0, p1, glow = 1, thick = 1.0) {
  if (glow <= 0) return;
  const steps = Math.max(4, Math.round(Math.hypot(p1[0] - p0[0], p1[1] - p0[1]) / 1.4));
  const dx = p1[0] - p0[0], dy = p1[1] - p0[1];
  const len = Math.max(1, Math.hypot(dx, dy));
  const nx = -dy / len, ny = dx / len;

  for (let i = 0; i <= steps; i++) {
    const t = i / steps;
    const wob = Math.sin(t * Math.PI * 2.5) * 0.9;
    const px = P.lerp(p0[0], p1[0], t) + nx * wob;
    const py = P.lerp(p0[1], p1[1], t) + ny * wob;
    const colOut = glow >= 3 ? C.f2 : C.f1;
    const colIn = glow >= 3 ? C.f5 : glow === 2 ? C.f4 : C.f3;
    const ix = Math.round(px), iy = Math.round(py);
    const tx = Math.max(1, Math.round(thick));
    buf.rect(ix, iy, ix + tx + 1, iy + 2, colOut);
    if (i > 0 && i < steps) {
      buf.rect(ix, iy, ix + 1, iy + 1, colIn);
    }
  }
}

// ---------- Braço 100% conectado (com engrossamento e veios de seiva!) ----------
function drawArm(buf, sh, hand, elbowDir, ramp, {
  l1 = 20, l2 = 20,
  rSh = 8.0, rEl = 6.2, rWr = 7.0,
  palm = 8.4,
  thick = 1.0,
  sapGlow = 0,
  openUp = false,
  gripBeam = false,
  submergeY = null,
  seed = 1,
} = {}) {
  const el = P.ik(sh[0], sh[1], hand[0], hand[1], l1, l2, elbowDir);
  const a = makeBuf();
  const s = thick;
  const prims = [
    P.ell(sh[0], sh[1], (rSh + 1.0) * s, rSh * 0.9 * s, 0),
    P.cap(sh[0], sh[1], el[0], el[1], rSh * 0.9 * s, rEl * s),
    P.ell(el[0], el[1], (rEl + 0.7) * s, (rEl + 0.4) * s, 0),
    P.cap(el[0], el[1], hand[0], hand[1], rEl * 0.96 * s, rWr * s),
    P.ell(hand[0], hand[1], palm * s, palm * 0.85 * s, 0),
  ];

  const ang = Math.atan2(hand[1] - el[1], hand[0] - el[0]);
  const nx = -Math.sin(ang), ny = Math.cos(ang);
  if (gripBeam) {
    for (const k of [-5.0, -1.7, 1.7, 5.0]) {
      prims.push(P.cap(hand[0] + k, hand[1] + 2, hand[0] + k, hand[1] - 5.2, 2.2, 1.6));
    }
  } else if (openUp) {
    for (const k of [-4.4, -1.4, 1.4, 4.4]) {
      prims.push(P.cap(hand[0] + k * 0.9, hand[1], hand[0] + k * 1.1, hand[1] - 5.2, 2.2, 1.5));
    }
  } else {
    for (const k of [-4.3, 0, 4.3]) {
      const fx = hand[0] + nx * k * 0.95 + Math.cos(ang) * 3.8;
      const fy = hand[1] + ny * k * 0.95 + Math.sin(ang) * 3.8;
      prims.push(P.ell(fx, fy, 3.0 * s, 2.7 * s, ang));
    }
  }

  // Ombreira / placa de raiz externa no antebraço
  const midX = P.lerp(el[0], hand[0], 0.5), midY = P.lerp(el[1], hand[1], 0.5);
  prims.push(P.ell(midX + nx * 2.8 * (sh[0] < el[0] ? -1 : 1), midY + ny * 2.8 * (sh[0] < el[0] ? -1 : 1), 3.1 * s, 2.0 * s, ang));

  P.solid(a, prims, ramp, {
    k: 0.9,
    ambient: 0.24,
    light: LIGHT,
    dark: 1.05,
    shade: barkShade(hand[0], hand[1], 0.55, 0.14, seed),
  });

  if (sapGlow > 0) {
    const vStart = [P.lerp(sh[0], el[0], 0.35), P.lerp(sh[1], el[1], 0.35)];
    const vEnd = [P.lerp(el[0], hand[0], 0.78), P.lerp(el[1], hand[1], 0.78)];
    const vBuf = makeBuf();
    drawSapVein(vBuf, vStart, el, sapGlow, 0.7);
    drawSapVein(vBuf, el, vEnd, sapGlow, 0.8);
    if (sapGlow >= 3) {
      drawSapVein(vBuf, [el[0] - nx * 2.8, el[1] - ny * 2.8], [hand[0] - nx * 2.8, hand[1] - ny * 2.8], 2, 0.6);
    }
    for (let i = 0; i < W * H; i++) {
      if ((a.px[i] >>> 24) && (vBuf.px[i] >>> 24)) a.px[i] = vBuf.px[i];
    }
  }

  if (!gripBeam && !openUp) {
    const knX = hand[0] + Math.cos(ang) * 2.2, knY = hand[1] + Math.sin(ang) * 2.2;
    a.rect(Math.round(knX - nx * 4), Math.round(knY - ny * 4), Math.round(knX - nx * 4) + 2, Math.round(knY - ny * 4) + 1, ramp[4]);
    a.rect(Math.round(knX), Math.round(knY), Math.round(knX) + 1, Math.round(knY) + 1, ramp[3]);
  }

  clampGround(a, submergeY != null ? submergeY : Y_SOLA);
  composite(buf, a, true, C.b0);
  return el;
}

// ---------- Perna-pilar 100% conectada com garras/raízes planas + gavinhas de passo ----------
function drawLeg(buf, hip, foot, kneeDir, ramp, { seed = 10, l1 = 15, l2 = 15, tendril = 0 } = {}) {
  const kn = P.ik(hip[0], hip[1], foot[0], foot[1] - 3, l1, l2, kneeDir);
  const lg = makeBuf();
  const prims = [
    P.ell(hip[0], hip[1], 7.8, 6.8, 0),
    P.cap(hip[0], hip[1], kn[0], kn[1], 7.6, 6.8),
    P.ell(kn[0], kn[1], 7.0, 5.6, 0),
    P.cap(kn[0], kn[1], foot[0], foot[1] - 3, 6.8, 7.6),
    P.ell(foot[0], foot[1] - 2.4, 9.4, 4.0, 0),
    // Raízes/garras robustas apoiadas planas no chão
    P.cap(foot[0] - 2, foot[1] - 3, foot[0] - 9, foot[1] - 1.1, 3.2, 1.8),
    P.cap(foot[0] + 1, foot[1] - 3, foot[0] + 10.5, foot[1] - 0.9, 3.5, 1.9),
    P.cap(foot[0] + 4, foot[1] - 2, foot[0] + 13, foot[1] - 0.7, 2.6, 1.5),
  ];

  // Gavinhas de raiz que prendem e soltam do chão durante a passada sísmica
  if (tendril !== 0) {
    const dir = tendril > 0 ? 1 : -1;
    const len = Math.abs(tendril);
    prims.push(...bezierPrims(
      [foot[0] + dir * 4, foot[1] - 2],
      [foot[0] + dir * (6 + len * 0.6), Math.min(Y_SOLA - 1, foot[1] + 2)],
      [foot[0] + dir * (10 + len), Y_SOLA - 1],
      2.3, 1.0, 5
    ));
  }

  P.solid(lg, prims, ramp, {
    k: 0.85,
    ambient: 0.24,
    light: LIGHT,
    dark: 1.03,
    shade: barkShade(foot[0], hip[1], 0.62, 0.06, seed),
  });
  clampGround(lg, Y_SOLA);
  composite(buf, lg, true, C.b0);
}

// ---------- Tronco massivo + Fibras entrelaçadas de ombro/peito + Fornalha ----------
function drawTorso(buf, hip, chest, {
  brasa = 1,
  pulse = 0,
  cracks = true,
  sapGlow = 0,
} = {}) {
  const cx = chest[0], cy = chest[1];
  const t = makeBuf();
  const torsoPrims = [
    P.ell(hip[0], hip[1], 15.8, 8.8, 0),
    P.cap(hip[0], hip[1] - 2, cx, cy, 14.8, 19.6),
    P.ell(cx, cy - 2, 20.6, 12.6, 0),
    // Trapézios largos conectando pescoço e ombros
    P.ell(cx - 17, cy - 9, 10.2, 7.6, -0.25),
    P.ell(cx + 17, cy - 9, 10.2, 7.6, 0.25),
    // Fibras musculares entrelaçadas de ombro -> esterno (polimento v2!)
    P.cap(cx - 18, cy - 8, cx - 5, cy + 4, 4.4, 3.2),
    P.cap(cx + 18, cy - 8, cx + 6, cy + 4, 4.4, 3.2),
    P.cap(cx - 14, cy - 12, cx - 1, cy - 3, 3.4, 2.5),
    P.cap(cx + 14, cy - 12, cx + 2, cy - 3, 3.4, 2.5),
    // Colar grosso de raízes para a cabeça
    P.cap(cx, cy - 8, cx + 2, cy - 19, 10.6, 8.8),
    // Placas laterais de flanco
    P.cap(cx - 15, cy - 8, hip[0] - 11, hip[1] + 2, 5.4, 4.2),
    P.cap(cx + 15, cy - 8, hip[0] + 11, hip[1] + 2, 5.4, 4.2),
  ];

  if (brasa >= 2) {
    const spread = brasa === 3 ? 5 : 3;
    torsoPrims.push(
      P.cap(cx - 12 - spread, cy - 5, cx - 9 - spread, cy + 11, 4.0, 3.0),
      P.cap(cx + 12 + spread, cy - 5, cx + 9 + spread, cy + 11, 4.0, 3.0)
    );
  }

  P.solid(t, torsoPrims, RAMP_BARK, {
    k: 1.0,
    ambient: 0.24,
    light: LIGHT,
    dark: 1.05,
    shade: barkShade(cx, cy, 0.56, 0.08, 3),
  });

  // Veios de brasa subindo das fibras do ombro direito (ou ambos em escorar!)
  if (sapGlow > 0) {
    const vBuf = makeBuf();
    drawSapVein(vBuf, [cx + 6, cy + 2], [cx + 19, cy - 7], sapGlow, sapGlow >= 3 ? 1.5 : 1.0);
    if (brasa >= 2) {
      drawSapVein(vBuf, [cx - 6, cy + 2], [cx - 19, cy - 7], sapGlow, 1.0);
    }
    for (let i = 0; i < W * H; i++) {
      if ((t.px[i] >>> 24) && (vBuf.px[i] >>> 24)) t.px[i] = vBuf.px[i];
    }
  }

  // Fornalha / esterno deslocado +4px p/ direita (leitura 3/4 direita!)
  const fx = Math.round(cx + 4), fy = Math.round(cy + 3);
  const fBuf = makeBuf();
  if (brasa === 0) {
    P.solid(fBuf, [P.ell(fx, fy, 8.0, 8.8, 0)], [C.b0, C.d0, C.d2], { k: 0.5, ambient: 0.35, light: LIGHT });
    P.solid(fBuf, [
      P.cap(fx - 10, fy - 4, fx - 2, fy - 3, 2.4, 1.9),
      P.cap(fx + 10, fy - 4, fx + 2, fy - 3, 2.4, 1.9),
      P.cap(fx - 10, fy + 2, fx - 2, fy + 3, 2.3, 1.9),
      P.cap(fx + 10, fy + 2, fx + 2, fy + 3, 2.3, 1.9),
    ], RAMP_BARK_DARK, { k: 0.6, ambient: 0.2, light: LIGHT });
  } else if (brasa === 1) {
    const rx = 8.2 + pulse * 0.5, ry = 8.8 + pulse * 0.6;
    fBuf.blob(fx, fy, Math.max(rx, ry) + 1.4, C.b0, 1, 0, ry / rx);
    for (let y = fy - 11; y <= fy + 11; y++) {
      for (let x = fx - 10; x <= fx + 10; x++) {
        const u = (x - fx) / rx, v = (y - fy) / ry;
        const d = u * u + v * v;
        if (d > 1) continue;
        const q = d + Math.sin(x * 0.7 - y * 0.5) * 0.08;
        const col = q < (pulse ? 0.22 : 0.14) ? C.f5 : q < (pulse ? 0.42 : 0.34) ? C.f4 : q < 0.58 ? C.f3 : q < 0.78 ? C.f2 : q < 0.92 ? C.f1 : C.f0;
        fBuf.pset(x, y, col);
      }
    }
    const ribs = makeBuf();
    P.solid(ribs, [
      P.cap(fx - 12, fy - 6.5, fx - 3.6, fy - 4.5, 2.6, 1.8),
      P.cap(fx + 12, fy - 6.5, fx + 3.6, fy - 4.5, 2.6, 1.8),
      P.cap(fx - 12, fy + 0.5, fx - 3.8, fy + 1.5, 2.7, 1.9),
      P.cap(fx + 12, fy + 0.5, fx + 3.8, fy + 1.5, 2.7, 1.9),
      P.cap(fx - 10, fy + 7.5, fx - 2.6, fy + 7.5, 2.3, 1.6),
      P.cap(fx + 10, fy + 7.5, fx + 2.6, fy + 7.5, 2.3, 1.6),
    ], RAMP_BARK, { k: 0.5, ambient: 0.26, light: LIGHT, dark: 1.04 });
    composite(fBuf, ribs, true, C.b0);
  } else {
    // Escancarada pulsante! (escorar q18-19 / pico de ataque)
    const rx = brasa === 3 ? 11.4 : 10.0, ry = brasa === 3 ? 12.4 : 11.0;
    fBuf.blob(fx, fy, Math.max(rx, ry) + 2, C.b0, 1, 0, ry / rx);
    for (let y = Math.floor(fy - ry); y <= Math.ceil(fy + ry); y++) {
      for (let x = Math.floor(fx - rx); x <= Math.ceil(fx + rx); x++) {
        const u = (x - fx) / rx, v = (y - fy) / ry;
        const d = u * u + v * v;
        if (d > 1) continue;
        const q = d + Math.sin(x * 0.55) * 0.08 - v * 0.14;
        const col = q < (brasa === 3 ? 0.30 : 0.2) ? C.f5 : q < 0.48 ? C.f4 : q < 0.66 ? C.f3 : q < 0.80 ? C.f2 : q < 0.93 ? C.f1 : C.f0;
        fBuf.pset(x, y, col);
      }
    }
    const ribs = makeBuf();
    for (const side of [-1, 1]) {
      for (const dy of [-7, 0, 7]) {
        P.solid(ribs, [
          P.cap(fx + side * (rx + 5.5), fy + dy, fx + side * (rx - 0.5), fy + dy - 1.5, 2.7, 1.8),
          P.cap(fx + side * (rx - 0.5), fy + dy - 1.5, fx + side * (rx + 1.5), fy + dy - 4.2, 1.8, 1.2),
        ], RAMP_BARK, { k: 0.5, ambient: 0.26, light: LIGHT, dark: 1.08 });
      }
    }
    composite(fBuf, ribs, true, C.b0);
    fBuf.rect(fx - 4, fy - 5, fx - 2, fy - 3, C.f5);
    fBuf.rect(fx + 3, fy - 3, fx + 5, fy - 1, C.f5);
    if (brasa === 3) {
      fBuf.rect(fx, fy - 9, fx + 2, fy - 7, C.f4);
      fBuf.rect(fx - 7, fy, fx - 5, fy + 2, C.f4);
    }
  }
  blitOver(t, fBuf);

  if (cracks && brasa > 0) {
    const colC = brasa >= 2 ? C.f3 : C.f1;
    t.rect(fx - 11, fy + 10, fx - 9, fy + 11, C.f0);
    t.rect(fx - 12, fy + 11, fx - 10, fy + 12, colC);
    t.rect(fx + 9, fy + 9, fx + 11, fy + 10, C.f0);
    t.rect(fx + 10, fy + 10, fx + 12, fy + 12, colC);
  }

  clampGround(t, Y_SOLA);
  composite(buf, t, true, C.b0);
}

// ---------- Cabeça entalhada de cerne ----------
function drawHead(buf, cx, cy, {
  eyes = 1,
  mouth = false,
  brasa = 1,
  sproutTilt = 0,
  roarWide = false,
} = {}) {
  const h = makeBuf();
  const beard = makeBuf();
  P.solid(beard, [
    P.cap(cx - 7, cy + 4, cx - 5, cy + 12, 2.9, 1.5),
    P.cap(cx - 2, cy + 5, cx - 1, cy + 15, 3.2, 1.4),
    P.cap(cx + 3, cy + 5, cx + 4, cy + 15, 3.2, 1.4),
    P.cap(cx + 7, cy + 4, cx + 8, cy + 11, 2.7, 1.4),
  ], RAMP_BARK_DARK, { k: 0.7, ambient: 0.22, light: LIGHT });
  composite(h, beard, true, C.b0);

  const skull = makeBuf();
  const prims = [
    P.ell(cx, cy - 1, 10.2, 8.2, 0),
    P.ell(cx + 1, cy - 3, 11.4, 5.4, 0),
    P.ell(cx + 1, cy + (roarWide ? 5.2 : 4.0), 7.6, roarWide ? 5.4 : 4.8, 0),
    P.cap(cx - 7, cy - 5, cx - 13, cy - 12, 3.1, 1.4),
    P.cap(cx - 13, cy - 12, cx - 16, cy - 14, 1.4, 0.9),
    P.cap(cx - 2, cy - 7, cx - 4, cy - 14, 2.8, 1.3),
    P.cap(cx + 5, cy - 7, cx + 8, cy - 14, 3.0, 1.3),
    P.cap(cx + 9, cy - 4, cx + 15, cy - 10, 2.6, 1.3),
    P.cap(cx - 9, cy - 4, cx + 1, cy - 1.0, 2.8, 2.3),
    P.cap(cx + 10, cy - 4, cx + 2, cy - 1.0, 2.8, 2.3),
  ];
  P.solid(skull, prims, RAMP_BARK, {
    k: 0.72,
    ambient: 0.28,
    light: LIGHT,
    dark: 1.08,
    shade: barkShade(cx, cy, 0.65, 0.1, 7),
  });

  skull.rect(cx - 5, cy - 1, cx + 1, cy + 3, C.b0);
  skull.rect(cx + 4, cy - 1, cx + 10, cy + 3, C.b0);
  if (eyes > 0) {
    const cTop = eyes === 2 ? C.f5 : C.f4;
    const cMid = eyes === 2 ? C.f4 : C.f2;
    for (const ex of [cx - 4, cx + 5]) {
      skull.rect(ex, cy, ex + 4, cy + 2, C.f1);
      skull.rect(ex + 1, cy, ex + 3, cy + 2, cMid);
      skull.rect(ex + 1, cy, ex + 3, cy + 1, cTop);
    }
  } else {
    skull.rect(cx - 4, cy + 1, cx + 1, cy + 2, C.ink);
    skull.rect(cx + 5, cy + 1, cx + 10, cy + 2, C.ink);
  }

  if (mouth) {
    const mh = roarWide ? 9 : 7;
    skull.rect(cx - 1, cy + 4, cx + 9, cy + mh, C.b0);
    if (brasa > 0) {
      skull.rect(cx, cy + 4, cx + 8, cy + mh - 1, C.f1);
      skull.rect(cx + 1, cy + 5, cx + 7, cy + mh - 1, C.f3);
      skull.rect(cx + 2, cy + 5, cx + 6, cy + mh - 2, C.f5);
    }
  }

  drawMossCluster(skull, [
    [cx - 7, cy - 6.5, 4.6, 2.7, -0.3],
    [cx, cy - 8, 4.4, 2.7, 0.05],
    [cx + 6.5, cy - 6.5, 3.8, 2.5, 0.3],
  ], LIGHT, false);
  drawSprout(skull, cx + 8, cy - 13, sproutTilt);

  composite(h, skull, true, C.b0);
  clampGround(h, Y_SOLA);
  composite(buf, h, true, C.b0);
}

// ---------- Manto abundante de musgo e samambaias com OVERLAPPING LAG ----------
function drawShoulderMantle(buf, shL, shR, hip, chest, {
  beamLift = false, beamCx = 60, beamCy = 30,
  fernLag = 0, mossBounce = 0, raiseRight = false,
} = {}) {
  const m = makeBuf();
  const dy = mossBounce;
  drawMossCluster(m, [
    [shL[0] - 4, shL[1] - 5 + dy, 8.2, 4.8, -0.3],
    [shL[0] + 4, shL[1] - 6 + dy, 6.2, 3.8, -0.15],
    [shL[0] - 8, shL[1] - 1 + dy * 1.2, 5.2, 3.6, -0.5],
    [shL[0] + 2, shL[1] - 1 + dy, 4.0, 2.6, 0.2],
  ], LIGHT, false);
  drawFern(m, shL[0] - 6, shL[1] - 5 + dy, -2.5 + fernLag * 0.65, 9, -0.45 + fernLag * 0.3);
  drawFern(m, shL[0] - 2, shL[1] - 7 + dy, -1.9 + fernLag * 0.5, 8, -0.3 + fernLag * 0.25);
  drawFern(m, shL[0] - 9, shL[1] + 1 + dy * 1.3, 2.2 - fernLag * 0.7, 8, 0.4 + fernLag * 0.35);

  const ry = raiseRight ? -4 : 0;
  drawMossCluster(m, [
    [shR[0] + 2, shR[1] - 5 + dy + ry, 6.8, 4.0, 0.22],
    [shR[0] - 4, shR[1] - 6 + dy + ry, 5.0, 3.2, 0.12],
    [shR[0] + 7, shR[1] - 1 + dy * 1.2 + ry, 4.2, 2.8, 0.35],
  ], LIGHT, false);
  if (raiseRight) {
    // Aponta pra cima/atrás sem cruzar na frente da boca/rosto em q13-q14!
    drawFern(m, shR[0] + 3, shR[1] - 6 + dy + ry, -1.1 + fernLag * 0.35, 7, 0.25);
    drawFern(m, shR[0] + 7, shR[1] - 3 + dy + ry, -0.75 + fernLag * 0.35, 6, 0.2);
  } else {
    drawFern(m, shR[0] + 6, shR[1] - 4 + dy, -0.5 + fernLag * 0.45, 7, 0.35 + fernLag * 0.2);
    drawFern(m, shR[0] + 9, shR[1] + 2 + dy * 1.3, 0.9 - fernLag * 0.5, 7, -0.35 + fernLag * 0.25);
  }

  drawMossCluster(m, [
    [hip[0] - 13, hip[1] - 3 + dy * 0.6, 5.2, 3.2, 0.2],
    [hip[0] - 8, hip[1] - 1 + dy * 0.6, 3.6, 2.4, 0.4],
    [hip[0] + 12, hip[1] - 2 + dy * 0.6, 3.8, 2.5, -0.25],
  ], LIGHT, false);

  if (beamLift) {
    drawMossCluster(m, [
      [beamCx - 12, beamCy - 5.2 + dy * 0.5, 5.8, 2.8, 0],
      [beamCx + 12, beamCy - 5.0 + dy * 0.5, 5.0, 2.6, 0.1],
    ], LIGHT, false);
    drawFern(m, beamCx - 16, beamCy - 4 + dy * 0.5, 2.5 - fernLag * 0.4, 6, 0.35);
  } else {
    drawMossCluster(m, [
      [chest[0] - 16, chest[1] - 14 + dy * 0.7, 5.4, 3.0, -0.15],
      [chest[0] + 16, chest[1] - 13 + dy * 0.7, 4.6, 2.6, 0.2],
    ], LIGHT, false);
  }

  clampGround(m, Y_SOLA);
  composite(buf, m, true, C.g0);
}

// ---------- POEIRA E TORRÕES DE PASSADA SÍSMICA (q5, q8) ----------
function drawStepDust(buf, x, y, side = 1) {
  const d = makeBuf();
  drawClod(d, x + side * 3, y - 4, 6, 4, false);
  drawClod(d, x + side * 10, y - 8, 4, 3, false);
  drawClod(d, x - side * 6, y - 5, 5, 3, false);
  drawClod(d, x + side * 6, y - 12, 3, 2, false);
  drawLeaf(d, x + side * 13, y - 13, side > 0 ? 1 : 0);
  // Nuvem sutil de terra/cinza batida no contato
  d.rect(x - 4, y - 2, x + 9, y, C.b0);
  d.rect(x - 2, y - 3, x + 6, y - 1, C.b2);
  d.rect(x, y - 3, x + 4, y - 2, C.b3);
  clampGround(d, Y_SOLA);
  composite(buf, d, false);
}

// ---------- CRATERA DO BRAÇO AFUNDADO NO CHÃO (q11, q12) ----------
function drawBurrowPocket(buf, bx, intense = false) {
  const p = makeBuf();
  // Colar de terra estilhaçada engolindo o antebraço até o cotovelo
  const prims = [
    P.ell(bx, Y_SOLA - 1.5, 13.5, 4.6, 0),
    P.ell(bx - 10, Y_SOLA - 4.0, 4.6, 3.4, -0.35),
    P.ell(bx + 10, Y_SOLA - 4.2, 5.2, 3.8, 0.4),
    P.ell(bx - 4, Y_SOLA - 5.5, 4.2, 3.0, -0.15),
    P.ell(bx + 5, Y_SOLA - 5.8, 4.4, 3.2, 0.2),
  ];
  P.solid(p, prims, RAMP_BARK, { k: 0.75, ambient: 0.24, light: LIGHT });

  // Fenda de brasa fervendo dentro do buraco do braço
  p.rect(bx - 9, Y_SOLA - 2, bx + 9, Y_SOLA + 1, C.f0);
  p.rect(bx - 7, Y_SOLA - 2, bx + 7, Y_SOLA, intense ? C.f2 : C.f1);
  p.rect(bx - 4, Y_SOLA - 1, bx + 4, Y_SOLA, intense ? C.f5 : C.f3);

  // Torrões voando do buraco
  drawClod(p, bx - 15, Y_SOLA - 12, 4, 3, intense);
  drawClod(p, bx + 12, Y_SOLA - 14, 4, 3, intense);
  drawSpark(p, bx - 8, Y_SOLA - 10, intense);
  drawSpark(p, bx + 9, Y_SOLA - 11, intense);

  clampGround(p, Y_SOLA);
  composite(buf, p, true, C.b0);
}

// ---------- Q12: TÚNEL SUBTERRÂNEO ESTUFANDO NO CHÃO (x=82..120, y=82..103) ----------
function drawSubterraneanMound(buf, xStart = 82, xEnd = 120) {
  const m = makeBuf();
  const cx = Math.round((xStart + xEnd) / 2);
  const s = makeBuf();
  P.solid(s, [
    // Domo de terra estufando alto e brutal!
    P.ell(cx, Y_SOLA - 2, (xEnd - xStart) * 0.52, 7.6, 0),
    P.ell(cx - 8, Y_SOLA - 6.0, 8.8, 6.2, -0.18),
    P.ell(cx + 6, Y_SOLA - 6.8, 9.2, 6.5, 0.2),
    // Pontas de raízes-presas furando a casca da terra (telegraph perfeito!)
    P.cap(cx - 11, Y_SOLA - 5, cx - 15, Y_SOLA - 18, 3.8, 1.1),
    P.cap(cx + 1, Y_SOLA - 7, cx + 5, Y_SOLA - 22, 4.4, 1.2),
    P.cap(cx + 12, Y_SOLA - 5, cx + 17, Y_SOLA - 16, 3.5, 1.0),
  ], RAMP_PAU_BRASA, { k: 0.72, ambient: 0.28, light: LIGHT });

  // Fendas laranja-ouro rasgando o topo do domo + túnel ligando do braço (x=76)!
  s.line(74, Y_SOLA - 2, xStart + 4, Y_SOLA - 4, C.f2, 3);
  s.line(xStart + 3, Y_SOLA - 2, cx - 8, Y_SOLA - 8, C.f2, 3);
  s.line(cx - 8, Y_SOLA - 8, cx + 4, Y_SOLA - 10, C.f3, 3);
  s.line(cx + 4, Y_SOLA - 10, xEnd - 4, Y_SOLA - 2, C.f2, 3);
  s.line(cx - 7, Y_SOLA - 7, cx + 4, Y_SOLA - 9, C.f5, 2);
  s.rect(74, Y_SOLA - 2, xEnd - 2, Y_SOLA, C.f1);
  s.rect(cx - 9, Y_SOLA - 2, cx + 11, Y_SOLA - 1, C.f4);
  s.rect(cx - 3, Y_SOLA - 2, cx + 5, Y_SOLA - 1, C.f5);

  // Torrões e fagulhas de aviso saltando para cima
  drawClod(m, cx - 18, Y_SOLA - 22, 4, 3, true);
  drawClod(m, cx + 11, Y_SOLA - 25, 5, 3, true);
  drawSpark(m, cx - 5, Y_SOLA - 26, true);
  drawSpark(m, cx + 16, Y_SOLA - 21, true);
  drawSpark(m, xStart + 2, Y_SOLA - 14, false);

  // Folhas verdes se soltando dos ombros durante o esforço máximo
  drawLeaf(m, 26, 48, 0);
  drawLeaf(m, 76, 34, 1);
  drawLeaf(m, 34, 68, 1);
  drawLeaf(m, 68, 44, 0);

  composite(m, s, true, C.b0);
  clampGround(m, Y_SOLA);
  composite(buf, m, false);
}

// ---------- Q13: CHICOTE/GARRA COLOSSAL DE RAÍZES TRANÇADAS EM ARCO "C/S" (SMEAR!) ----------
function drawRootWhipSmear(buf) {
  const w = makeBuf();

  // Fita smear laranja-ouro larga rasgando o ar de baixo -> direita -> cima-esquerda!
  const smear = makeBuf();
  const smPrims = [
    ...bezierPrims([82, Y_SOLA - 1], [128, 78], [88, 22], 7.4, 2.2, 14),
    ...bezierPrims([90, Y_SOLA - 1], [124, 68], [98, 20], 4.8, 1.6, 12),
  ];
  P.solid(smear, smPrims, [C.f0, C.f1, C.f2, C.f4, C.f5], { k: 0.6, ambient: 0.45, light: LIGHT });
  composite(w, smear, false);

  // Chicote colossal de raízes trançadas (2 ramos helicoidais curvos em garra!)
  const roots = makeBuf();
  const rPrims = [
    P.ell(92, Y_SOLA - 2, 17, 6.2, 0),
    ...bezierPrims([86, Y_SOLA - 1], [124, 72], [86, 22], 8.6, 2.0, 14),
    ...bezierPrims([98, Y_SOLA - 1], [116, 70], [78, 34], 6.4, 1.7, 12),
    // Espinhos agressivos saindo do arco
    P.cap(112, 64, 122, 54, 3.2, 1.0),
    P.cap(110, 46, 120, 36, 2.8, 0.9),
    P.cap(95, 36, 86, 24, 2.6, 0.9),
    P.cap(106, 78, 118, 70, 3.4, 1.1),
  ];
  P.solid(roots, rPrims, RAMP_BARK, {
    k: 0.78,
    ambient: 0.28,
    light: LIGHT,
    shade: barkShade(100, 62, 0.62, -0.25, 19),
  });
  drawSapVein(roots, [88, Y_SOLA - 4], [112, 60], 3, 1.6);
  drawSapVein(roots, [112, 60], [92, 26], 3, 1.2);
  composite(w, roots, true, C.b0);

  // Fenda aberta no chão
  w.rect(74, Y_SOLA - 2, 118, Y_SOLA + 1, C.f0);
  w.rect(78, Y_SOLA - 2, 114, Y_SOLA, C.f2);
  w.rect(86, Y_SOLA - 1, 105, Y_SOLA, C.f5);

  // Torrões, lascas e folhas voando alto com a erupção!
  drawClod(w, 114, 26, 5, 4, true);
  drawClod(w, 76, 44, 4, 3, false);
  drawClod(w, 114, 78, 5, 3, true);
  drawLeaf(w, 74, 22, 0);
  drawLeaf(w, 108, 16, 1);
  drawLeaf(w, 84, 58, 1);
  drawSpark(w, 104, 18, true);
  drawSpark(w, 116, 48, true);
  drawSpark(w, 84, 30, true);

  clampGround(w, Y_SOLA);
  composite(buf, w, false);
}

// ---------- Q14: MANDÍBULA BRUTAL DE PRESAS DE RAIZ E ESPINHOS DE PAU-BRASA ----------
function drawRootMaw(buf) {
  const mw = makeBuf();

  // Base rachada incandescente unindo as duas presas gigantes no chão!
  mw.blob(97, Y_SOLA - 1, 24, C.b0, 1, 0, 0.28);

  // 1) Presa/Mandíbula traseira (direita -> mais alta, arqueando brutal para esquerda!)
  const backJaw = makeBuf();
  P.solid(backJaw, [
    P.ell(112, Y_SOLA - 2, 10.5, 5.4, 0),
    ...bezierPrims([111, Y_SOLA - 1], [128, 52], [90, 16], 9.4, 2.2, 14),
    // 4 dentes/espinhos grossos voltados para dentro da armadilha!
    P.cap(116, 78, 102, 73, 4.0, 1.1),
    P.cap(116, 59, 100, 56, 3.8, 1.1),
    P.cap(112, 41, 96, 42, 3.4, 1.0),
    P.cap(104, 27, 92, 31, 2.8, 0.9),
    // Contra-espinhos externos de pau-brasa
    P.cap(116, 66, 123, 56, 3.0, 0.9),
    P.cap(114, 44, 121, 35, 2.8, 0.9),
  ], RAMP_PAU_BRASA, {
    k: 0.72, ambient: 0.26, light: LIGHT,
    shade: barkShade(110, 62, 0.65, 0.18, 29),
  });
  drawSapVein(backJaw, [111, Y_SOLA - 6], [116, 50], 3, 1.3);
  drawSapVein(backJaw, [116, 50], [98, 22], 2, 1.0);
  composite(mw, backJaw, true, C.b0);

  // 2) Erupção irregular de brasas e fagulhas DENTRO da boca (assimétrica, sem "abacaxi" liso!)
  const fire = makeBuf();
  const fPrims = [
    P.cap(96, Y_SOLA - 1, 90, 74, 4.4, 1.0),
    P.cap(98, Y_SOLA - 1, 105, 82, 4.2, 1.1),
    P.cap(91, Y_SOLA - 1, 86, 89, 3.6, 1.0),
    P.cap(101, Y_SOLA - 1, 99, 68, 3.4, 0.9),
  ];
  P.solid(fire, fPrims, [C.f0, C.f1, C.f2, C.f3, C.f4], { k: 0.58, ambient: 0.42, light: LIGHT });
  // Lascas escuras no meio das chamas p/ quebrar o bloco amarelo
  drawClod(fire, 95, 82, 4, 3, false);
  drawClod(fire, 100, 91, 3, 3, false);
  composite(mw, fire, false);

  // 3) Presa/Mandíbula frontal enorme (casca mais escura p/ contrastar c/ presa pau-brasa traseira!)
  const frontJaw = makeBuf();
  P.solid(frontJaw, [
    P.ell(82, Y_SOLA - 2, 10.5, 5.2, 0),
    ...bezierPrims([82, Y_SOLA - 1], [66, 58], [97, 26], 9.8, 2.5, 14),
    // 4 dentes/espinhos grossos apontando para a presa direita!
    P.cap(78, 80, 93, 76, 4.2, 1.2),
    P.cap(76, 60, 92, 58, 4.0, 1.1),
    P.cap(80, 44, 95, 45, 3.4, 1.0),
    P.cap(88, 33, 98, 36, 2.8, 0.9),
    // Contra-espinhos externos
    P.cap(73, 66, 66, 58, 2.8, 0.9),
    P.cap(73, 46, 67, 39, 2.4, 0.9),
  ], RAMP_BARK, {
    k: 0.78, ambient: 0.25, light: LIGHT,
    shade: barkShade(84, 58, 0.58, -0.15, 37),
  });
  drawSapVein(frontJaw, [82, Y_SOLA - 6], [76, 56], 2, 0.8);
  drawSapVein(frontJaw, [76, 56], [92, 31], 2, 0.7);
  composite(mw, frontJaw, true, C.b0);

  // Folhas verdes, lascas de pau-brasa e fagulhas no choque das presas!
  drawLeaf(mw, 102, 12, 1);
  drawLeaf(mw, 68, 30, 0);
  drawLeaf(mw, 114, 22, 1);
  drawLeaf(mw, 91, 64, 0);
  drawLeaf(mw, 100, 48, 1);
  drawClod(mw, 105, 44, 4, 3, true);
  drawClod(mw, 68, 86, 4, 3, false);
  drawClod(mw, 117, 82, 4, 3, true);
  drawSpark(mw, 94, 18, true);
  drawSpark(mw, 97, 30, true);
  drawSpark(mw, 95, 52, true);
  drawSpark(mw, 106, 63, true);
  drawSpark(mw, 84, 65, false);

  // Fenda rachada brilhante no chão conectando toda a mandíbula
  mw.rect(72, Y_SOLA - 2, 121, Y_SOLA + 1, C.f0);
  mw.rect(76, Y_SOLA - 2, 118, Y_SOLA, C.f2);
  mw.rect(82, Y_SOLA - 1, 112, Y_SOLA, C.f4);
  mw.rect(91, Y_SOLA - 1, 103, Y_SOLA, C.f5);

  clampGround(mw, Y_SOLA);
  composite(buf, mw, false);
}

// ---------- Q15: RETRAÇÃO DAS RAÍZES + LASCAS & FOLHAS CAINDO ----------
function drawRootRetract(buf) {
  const rr = makeBuf();
  const stumps = makeBuf();
  P.solid(stumps, [
    P.ell(96, Y_SOLA - 1.5, 16, 4.0, 0),
    ...bezierPrims([85, Y_SOLA - 1], [82, 88], [89, 77], 4.8, 1.5, 6),
    ...bezierPrims([108, Y_SOLA - 1], [112, 90], [103, 79], 4.5, 1.5, 6),
    ...bezierPrims([96, Y_SOLA - 1], [94, 92], [99, 84], 3.4, 1.2, 5),
  ], RAMP_BARK_DARK, { k: 0.72, ambient: 0.24, light: LIGHT });
  composite(rr, stumps, true, C.b0);

  // Fenda esfriando
  rr.rect(80, Y_SOLA - 1, 112, Y_SOLA + 1, C.f0);
  rr.rect(86, Y_SOLA - 1, 106, Y_SOLA, C.f1);

  // Lascas e folhas caindo suavemente
  drawLeaf(rr, 86, 56, 0);
  drawLeaf(rr, 108, 48, 1);
  drawLeaf(rr, 98, 66, 0);
  drawClod(rr, 82, 68, 4, 3, false);
  drawClod(rr, 112, 74, 3, 2, false);
  drawSpark(rr, 94, 72, false);
  drawSpark(rr, 104, 62, false);

  clampGround(rr, Y_SOLA);
  composite(buf, rr, false);
}

  // ---------- Raízes espinhosas no chão (prender q21) ----------
function drawGroundRoots(buf, cx) {
  const r = makeBuf();
  const defs = [
    { bx: cx - 42, tx: cx - 48, ty: Y_SOLA - 34, w0: 5.6, ramp: RAMP_BARK_BACK },
    { bx: cx - 34, tx: cx - 37, ty: Y_SOLA - 23, w0: 4.5, ramp: RAMP_BARK },
    { bx: cx + 41, tx: cx + 49, ty: Y_SOLA - 36, w0: 6.0, ramp: RAMP_PAU_BRASA },
    { bx: cx + 50, tx: cx + 56, ty: Y_SOLA - 22, w0: 4.5, ramp: RAMP_BARK_DARK },
    { bx: cx + 33, tx: cx + 38, ty: Y_SOLA - 24, w0: 4.3, ramp: RAMP_BARK },
  ];
  for (const d of defs) {
    const mx = (d.bx + d.tx) / 2 + (d.bx > cx ? 7 : -7);
    const my = P.lerp(Y_SOLA, d.ty, 0.56);
    const s = makeBuf();
    P.solid(s, [
      P.ell(d.bx, Y_SOLA - 1.5, d.w0 + 2.8, 3.8, 0),
      P.cap(d.bx, Y_SOLA - 1, mx, my, d.w0, d.w0 * 0.58),
      P.cap(mx, my, d.tx, d.ty, d.w0 * 0.58, 1.2),
      P.cap(mx, my, mx + (d.bx > cx ? 6.8 : -6.8), my - 5, 2.3, 0.9),
    ], d.ramp, { k: 0.72, ambient: 0.25, light: LIGHT });
    s.rect(Math.round(d.bx), Y_SOLA - 2, Math.round(d.bx) + 2, Y_SOLA, C.f2);
    composite(r, s, true, C.b0);
  }
  r.rect(cx + 22, Y_SOLA - 2, cx + 56, Y_SOLA + 1, C.f0);
  r.rect(cx + 25, Y_SOLA - 2, cx + 52, Y_SOLA, C.f2);
  r.rect(cx + 30, Y_SOLA - 1, cx + 44, Y_SOLA, C.f4);
  r.rect(cx - 48, Y_SOLA - 2, cx - 22, Y_SOLA + 1, C.f0);
  r.rect(cx - 44, Y_SOLA - 2, cx - 25, Y_SOLA, C.f2);
  clampGround(r, Y_SOLA);
  composite(buf, r, false);
}

// ---------- Pedregulhos desviados pela viga (escorar q17-19) ----------
function drawDeflectedRocks(buf, beamCx, beamCy, phase = 0) {
  const rk = makeBuf();
  const defs = phase === 0
    ? [[beamCx - 28, beamCy - 12, 4.2, 3.4], [beamCx + 24, beamCy - 10, 3.8, 3.0]]
    : phase === 1
      ? [[beamCx - 38, beamCy + 6, 4.6, 3.8], [beamCx + 36, beamCy + 2, 4.2, 3.6], [beamCx - 12, beamCy - 11, 3.2, 2.8]]
      : [[beamCx - 44, beamCy + 20, 4.4, 3.4], [beamCx + 42, beamCy + 16, 4.0, 3.2], [beamCx + 14, beamCy - 11, 3.4, 2.6]];
  const prims = defs.map(([x, y, rx, ry]) => P.ell(x, y, rx, ry, phase * 0.5));
  P.solid(rk, prims, RAMP_ROCK, { k: 0.65, ambient: 0.3, light: LIGHT });
  // Poeira cinza-clara no topo da viga onde o pedregulho bateu
  rk.rect(Math.round(beamCx - 14), Math.round(beamCy - 6), Math.round(beamCx - 8), Math.round(beamCy - 4), C.d1);
  rk.rect(Math.round(beamCx + 6), Math.round(beamCy - 6), Math.round(beamCx + 12), Math.round(beamCy - 4), C.m2);
  clampGround(rk, Y_SOLA);
  composite(buf, rk, false);
}

// ---------- Montador completo de um quadro 128x128 ----------
function renderEscora(o) {
  const buf = makeBuf();
  const X = 60 + (o.x || 0);
  const Y = Y_SOLA;
  const sobe = o.sobe || 0;
  const inc = o.inclina || 0;

  const hip = [X + (o.hipX || 0) + inc * 0.2, Y - 26 + sobe];
  const chest = [X + inc, Y - 43 + sobe];
  const head = [chest[0] + 4 + (o.cabeca?.[0] || 0), chest[1] - 17 + (o.cabeca?.[1] || 0)];

  const shL = [chest[0] - 20, chest[1] - 6];
  const shR = [chest[0] + 20, chest[1] - 6];

  const footL = o.pes?.[0] || [X - 13, Y];
  const footR = o.pes?.[1] || [X + 13, Y];
  const handL = o.maoE || [X - 35, Y - 14];
  const handR = o.maoD || [X + 34, Y - 16];

  const beamLift = o.vigaY != null;
  const beamCx = beamLift ? chest[0] + (o.vigaX || 0) : chest[0] + 4 + (o.vigaX || 0);
  const beamCy = beamLift ? o.vigaY : chest[1] - 10 + (o.vigaDy || 0);
  const beamTilt = ((o.vigaAng || 0) * Math.PI) / 180;
  const beamHalf = o.vigaHalf ?? (beamLift ? 38 : 44);

  // 1) Viga descansando atrás dos ombros (exceto quando erguida em escorar)
  if (!beamLift && !o.beamFront) {
    drawBeam(buf, beamCx, beamCy, beamHalf, beamTilt, {
      straps: [-19, 19],
      lantern: false,
      lit: !o.apagada,
      lanternSway: o.balanco || 0,
      strapDown: 9,
      strapAnchorY: shL[1] + 5,
    });
  }

  // 2) Raízes de fundo em prender q21
  if (o.rootsBack) drawGroundRoots(buf, X);

  // 3) Pernas-pilares firmes + gavinhas de passo
  drawLeg(buf, [hip[0] + 10, hip[1] + 1], footR, o.kneeDirR ?? 1, RAMP_BARK_BACK, { seed: 22, tendril: o.tendrilR || 0 });
  drawLeg(buf, [hip[0] - 10, hip[1] + 1], footL, o.kneeDirL ?? -1, RAMP_BARK, { seed: 11, tendril: o.tendrilL || 0 });

  // 4) Tronco massivo + Fibras entrelaçadas + Fornalha
  drawTorso(buf, hip, chest, {
    brasa: o.brasa ?? 1,
    pulse: o.pulso || 0,
    cracks: o.brasa !== 0,
    sapGlow: o.sapTorso || 0,
  });

  // 5) Cabeça entalhada de cerne
  drawHead(buf, head[0], head[1], {
    eyes: o.olhos ?? 1,
    mouth: !!o.boca,
    brasa: o.brasa ?? 1,
    sproutTilt: o.sproutTilt || 0,
    roarWide: !!o.roarWide,
  });

  // 6) Braços 100% conectados (com engrossamento, veios de seiva e submersão no chão!)
  drawArm(buf, shR, handR, o.elR ?? 1, RAMP_BARK_BACK, {
    openUp: !!o.openHands || !!o.openHandR,
    gripBeam: !!o.gripBeam || !!o.gripBeamR,
    l1: o.armR1 ?? 20, l2: o.armR2 ?? 20,
    thick: o.armThickR ?? 1.0,
    sapGlow: o.sapGlowR ?? 0,
    submergeY: o.submergeR ?? null,
    seed: 43,
  });
  drawArm(buf, shL, handL, o.elL ?? -1, RAMP_BARK, {
    openUp: !!o.openHands || !!o.openHandL,
    gripBeam: !!o.gripBeam || !!o.gripBeamL,
    l1: o.armL1 ?? 20, l2: o.armL2 ?? 20,
    thick: o.armThickL ?? 1.0,
    sapGlow: o.sapGlowL ?? 0,
    seed: 33,
  });

  // 7) Viga erguida (escorar q17-19) POR CIMA dos punhos + dedos agarram!
  if (beamLift || o.beamFront) {
    drawBeam(buf, beamCx, beamCy, beamHalf, beamTilt, {
      straps: [-19, 19],
      lantern: o.lantern !== false,
      lit: !o.apagada,
      lanternSway: o.balanco || 0,
      strapDown: 0,
    });
    if (o.gripBeam) {
      for (const m of [handL, handR]) {
        const fg = makeBuf();
        P.solid(fg, [
          P.cap(m[0] - 5, m[1] - 1, m[0] - 5, m[1] - 6, 2.0, 1.5),
          P.cap(m[0] - 1.5, m[1] - 1, m[0] - 1.5, m[1] - 6.5, 2.1, 1.6),
          P.cap(m[0] + 2, m[1] - 1, m[0] + 2, m[1] - 6.5, 2.1, 1.6),
          P.cap(m[0] + 5.5, m[1] - 1, m[0] + 5.5, m[1] - 5.5, 1.9, 1.4),
        ], RAMP_BARK, { k: 0.5, ambient: 0.28, light: LIGHT, dark: 1.06 });
        composite(buf, fg, true, C.b0);
      }
    }
  }

  // 8) Manto de musgo e samambaias com overlapping lag
  if (!o.noMantle) {
    drawShoulderMantle(buf, shL, shR, hip, chest, {
      beamLift: !!beamLift,
      beamCx,
      beamCy,
      fernLag: o.fernLag || 0,
      mossBounce: o.mossBounce || 0,
      raiseRight: !!o.raiseRightMantle,
    });
  }

  // 8b) Lampião pendurado na ponta direita (por fora dos braços quando viga nos ombros!)
  if (!beamLift && !o.beamFront && o.lantern !== false) {
    drawLanternOnly(buf, beamCx, beamCy, beamHalf, beamTilt, {
      lit: !o.apagada,
      lanternSway: o.balanco || 0,
    });
  }

  // 9) Efeitos exclusivos de cada fase!
  if (o.stepDust) drawStepDust(buf, o.stepDust[0], o.stepDust[1], o.stepDust[2]);
  if (o.burrow != null) drawBurrowPocket(buf, o.burrow, !!o.burrowIntense);
  if (o.mound) drawSubterraneanMound(buf, o.mound[0], o.mound[1]);
  if (o.whipSmear) drawRootWhipSmear(buf);
  if (o.rootMaw) drawRootMaw(buf);
  if (o.rootRetract) drawRootRetract(buf);
  if (o.deflect != null) drawDeflectedRocks(buf, beamCx, beamCy, o.deflect);
  if (o.damageSparks) {
    drawSpark(buf, chest[0] + 15, chest[1] - 14, true);
    drawSpark(buf, chest[0] + 20, chest[1] - 7, false);
    drawClod(buf, chest[0] + 22, chest[1] - 16, 4, 3, true);
    drawLeaf(buf, chest[0] - 24, chest[1] - 16, 0);
  }
  if (o.fallenLeaves) {
    drawLeaf(buf, head[0] - 9, head[1] - 8, 1);
    drawLeaf(buf, chest[0] - 18, chest[1] - 12, 0);
    drawLeaf(buf, X + 22, Y_SOLA - 4, 1);
  }

  clampGround(buf, Y_SOLA);
  return finalizeOutline(buf);
}

function despeckle4(buf, passes = 3) {
  for (let pass = 0; pass < passes; pass++) {
    const src = new Uint32Array(buf.px);
    let changed = 0;
    for (let y = 1; y < H - 1; y++) {
      for (let x = 1; x < W - 1; x++) {
        const i = y * W + x;
        const c = src[i];
        if (!(c >>> 24)) continue;
        const n4 = [src[i - 1], src[i + 1], src[i - W], src[i + W]];
        if (!n4.every((v) => v >>> 24)) continue;
        if (n4.includes(c)) continue;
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

function finalizeOutline(src) {
  const out = new P.Buf(W, H);
  for (let y = 3; y <= Y_SOLA; y++) {
    for (let x = 3; x < W - 3; x++) {
      const c = src.px[y * W + x];
      if ((c >>> 24) >= 128) out.px[y * W + x] = (c | 0xff000000) >>> 0;
    }
  }
  const clean = new Uint32Array(out.px);
  for (let y = 3; y <= Y_SOLA; y++) {
    for (let x = 3; x < W - 3; x++) {
      const i = y * W + x;
      if (!(clean[i] >>> 24)) continue;
      if (!(clean[i - 1] >>> 24) && !(clean[i + 1] >>> 24) && !(clean[i - W] >>> 24) && !(clean[i + W] >>> 24)) {
        out.px[i] = 0;
      }
    }
  }
  const mask = new Uint32Array(out.px);
  for (let y = 2; y <= Y_SOLA + 1; y++) {
    for (let x = 2; x < W - 2; x++) {
      const i = y * W + x;
      if (mask[i] >>> 24) continue;
      if ((mask[i - 1] >>> 24) || (mask[i + 1] >>> 24) || (mask[i - W] >>> 24) || (mask[i + W] >>> 24)) {
        out.px[i] = INK_U32;
      }
    }
  }
  despeckle4(out, 4);
  return out;
}

// ---------- Definição exata dos 24 quadros (web/covil.js) ----------
const X0 = 60, Y0 = Y_SOLA;

// q4-q9: Passada Sísmica Assimétrica de Colosso-Ent
// Ginga pesada de ombros/quadril, nós dos dedos quase tocando/empurrando a terra (q5/q8),
// gavinhas de raiz prendendo/soltando, samambaias com 1q de atraso e lampião em pêndulo pesado!
const walkPoses = [
  // q4: peso recua p/ esquerda, braço direito varre alto, gavinha solta pé dir
  {
    sobe: 1, hipX: -4, inclina: -2, vigaAng: -3.2, balanco: 3, fernLag: -0.35, mossBounce: 1, sproutTilt: -0.3, pulso: 0,
    pes: [[X0 - 17, Y0], [X0 + 16, Y0 - 3]], tendrilR: -5,
    maoE: [X0 - 41, Y0 - 13], maoD: [X0 + 40, Y0 - 21],
  },
  // q5: CONTATO SÍSMICO DIREITO! Tronco despeja peso p/ direita, nós dos dedos quase raspam/empurram a terra!
  {
    sobe: 4, hipX: 3, inclina: 6, vigaAng: 3.5, balanco: 5, fernLag: -0.5, mossBounce: 2, sproutTilt: -0.45, pulso: 1, sapTorso: 1,
    pes: [[X0 - 15, Y0 - 1], [X0 + 19, Y0]], tendrilR: 5,
    maoE: [X0 - 38, Y0 - 21], maoD: [X0 + 44, Y0 - 6],
    stepDust: [X0 + 40, Y0, 1],
  },
  // q6: impulso/elevação sobre o pé direito, corpo estende, samambaias despencam com atraso!
  {
    sobe: -2, hipX: 4, inclina: 4, vigaAng: 1.8, balanco: 1, fernLag: 0.45, mossBounce: -1, sproutTilt: 0.35, pulso: 1,
    pes: [[X0 - 9, Y0 - 5], [X0 + 14, Y0]], tendrilL: -4,
    maoE: [X0 - 36, Y0 - 26], maoD: [X0 + 42, Y0 - 14],
  },
  // q7: transição p/ esquerda, tronco inclina p/ esquerda, lampião chicoteia p/ esquerda!
  {
    sobe: 1, hipX: 1, inclina: 1, vigaAng: 2.8, balanco: -3, fernLag: 0.35, mossBounce: 1, sproutTilt: 0.25, pulso: 0,
    pes: [[X0 - 16, Y0 - 3], [X0 + 11, Y0]], tendrilL: 4,
    maoE: [X0 - 42, Y0 - 18], maoD: [X0 + 40, Y0 - 19],
  },
  // q8: CONTATO SÍSMICO ESQUERDO! Nó enorme esquerdo empurra a terra levantando torrões!
  {
    sobe: 4, hipX: -5, inclina: -4, vigaAng: -4.0, balanco: -5, fernLag: 0.5, mossBounce: 2, sproutTilt: 0.45, pulso: 1, sapTorso: 1,
    pes: [[X0 - 19, Y0], [X0 + 15, Y0 - 2]], tendrilL: -5,
    maoE: [X0 - 44, Y0 - 6], maoD: [X0 + 38, Y0 - 22],
    stepDust: [X0 - 40, Y0, -1],
  },
  // q9: impulso de volta pro centro fechando o ciclo!
  {
    sobe: -1, hipX: -2, inclina: 0, vigaAng: -1.5, balanco: -1, fernLag: -0.4, mossBounce: -1, sproutTilt: -0.25, pulso: 0,
    pes: [[X0 - 14, Y0], [X0 + 12, Y0 - 4]], tendrilR: 4,
    maoE: [X0 - 39, Y0 - 15], maoD: [X0 + 38, Y0 - 24],
  },
];

// Deslocamento do corpo no ataque q10-15 para dar palco generoso à direita (mandíbula em x=72..123!)
const AX = -9;

const poses = [
  // 0-3 parado: micro-respiração viva, samambaias e lampião oscilam com atraso suave
  { balanco: 0,  sobe: 0,  pulso: 0, vigaAng: 0,    maoE: [X0 - 35, Y0 - 15], maoD: [X0 + 35, Y0 - 15], fernLag: 0,     mossBounce: 0 },
  { balanco: 1.5, sobe: -1, pulso: 1, vigaAng: 0.7,  maoE: [X0 - 36, Y0 - 16], maoD: [X0 + 36, Y0 - 16], fernLag: 0.15,  mossBounce: 1, sproutTilt: 0.2 },
  { balanco: 0,  sobe: -2, pulso: 1, vigaAng: 0,    maoE: [X0 - 36, Y0 - 17], maoD: [X0 + 36, Y0 - 17], fernLag: -0.1,  mossBounce: 0, sproutTilt: 0.35 },
  { balanco: -1.5, sobe: -1, pulso: 0, vigaAng: -0.7, maoE: [X0 - 35, Y0 - 16], maoD: [X0 + 35, Y0 - 16], fernLag: -0.2,  mossBounce: -1, sproutTilt: 0.1 },

  // 4-9 andar: Passada Sísmica Assimétrica de Colosso-Ent
  ...walkPoses,

  // 10-15 bater: Mergulho Subterrâneo & Mandíbula de Raízes de Pau-Brasa (ZERO bater 2 braços!)
  // q10 (Recolhe): alavanca da viga levanta o lampião alto e livre; braço dir engrossa com seiva laranja-ouro!
  {
    x: -4, inclina: -6, hipX: -4, sobe: 1, vigaAng: -13, vigaHalf: 39, vigaX: -2, balanco: -3,
    pes: [[X0 - 19, Y0], [X0 + 16, Y0]],
    maoE: [X0 - 34, Y0 - 44], gripBeamL: true,
    maoD: [X0 + 26, Y0 - 24], armThickR: 1.28, sapGlowR: 2, sapTorso: 2, elL: 1, elR: 1,
    armL1: 20, armL2: 20, armR1: 21, armR2: 21,
    pulso: 1, olhos: 2, fernLag: 0.4, mossBounce: 1, sproutTilt: -0.4,
  },
  // q11 (Carrega): AFUNDA o braço direito grosso DENTRO DA TERRA até o cotovelo; viga inclina erguendo o lampião!
  {
    x: AX, inclina: 4, hipX: 0, sobe: 6, vigaAng: -11, vigaHalf: 35, vigaX: -6, balanco: 2, lantern: true,
    pes: [[X0 + AX - 17, Y0], [X0 + AX + 10, Y0]],
    maoE: [X0 + AX - 25, Y0 - 46], gripBeamL: true,
    maoD: [79, Y0 + 14], submergeR: 98, armThickR: 1.32, sapGlowR: 2, sapTorso: 2, elL: 1, elR: 1,
    armL1: 20, armL2: 20, armR1: 24, armR2: 24,
    burrow: 78, burrowIntense: false,
    cabeca: [2, 3], olhos: 2, pulso: 1, fernLag: -0.45, mossBounce: 2, sproutTilt: 0.4,
  },
  // q12 (Aviso/Segura): comprimido baixo forçando raízes sob a terra; chão à frente (x=82..120) ESTUFA e brilha!
  {
    x: AX - 1, inclina: 6, hipX: 1, sobe: 9, vigaAng: -9, vigaHalf: 34, vigaX: -6, balanco: 3, lantern: true,
    pes: [[X0 + AX - 18, Y0], [X0 + AX + 8, Y0]],
    maoE: [X0 + AX - 24, Y0 - 43], gripBeamL: true,
    maoD: [78, Y0 + 14], submergeR: 98, armThickR: 1.35, sapGlowR: 2, sapTorso: 3, brasa: 2, elL: 1, elR: 1,
    armL1: 20, armL2: 20, armR1: 24, armR2: 24,
    burrow: 77, burrowIntense: true,
    mound: [82, 120],
    cabeca: [3, 4], olhos: 2, boca: true, pulso: 1, fernLag: -0.55, mossBounce: 2, sproutTilt: 0.5,
  },
  // q13 (Golpe/Smear): arranca braço para cima enquanto chicote colossal de raízes trançadas rasga o solo!
  {
    x: AX - 3, inclina: 2, hipX: -1, sobe: -2, vigaAng: -7, vigaHalf: 33, vigaX: -7, balanco: -3, lantern: false,
    pes: [[X0 + AX - 17, Y0], [X0 + AX + 11, Y0]],
    maoE: [X0 + AX - 27, Y0 - 52], gripBeamL: true,
    maoD: [73, Y0 - 54], openHandR: true, armThickR: 1.24, sapGlowR: 2, sapTorso: 2, elL: 1, elR: -1,
    armL1: 20, armL2: 20, armR1: 22, armR2: 22,
    whipSmear: true, raiseRightMantle: true,
    cabeca: [3, -2], olhos: 2, boca: true, roarWide: true, pulso: 1, fernLag: 0.35, mossBounce: -2, sproutTilt: -0.45,
  },
  // q14 (Impacto): rugido + MANDÍBULA BRUTAL DE PRESAS DE PAU-BRASA fechando à frente!
  {
    x: AX - 4, inclina: 4, hipX: 0, sobe: 1, vigaAng: -4, vigaHalf: 32, vigaX: -7, balanco: 4, lantern: false,
    pes: [[X0 + AX - 18, Y0], [X0 + AX + 10, Y0]],
    maoE: [X0 + AX - 27, Y0 - 50], gripBeamL: true,
    maoD: [69, Y0 - 53], openHandR: true, armThickR: 1.22, sapGlowR: 2, sapTorso: 3, brasa: 2, elL: 1, elR: -1,
    armL1: 20, armL2: 20, armR1: 22, armR2: 22,
    rootMaw: true, raiseRightMantle: true,
    cabeca: [4, -3], olhos: 2, boca: true, roarWide: true, pulso: 1, fernLag: 0.25, mossBounce: -1, sproutTilt: 0.4,
  },
  // q15 (Volta): raízes retraem/desmoronam em lascas e folhas caindo; braço pesado sai da terra e volta à guarda
  {
    x: -4, inclina: 3, hipX: 0, sobe: 3, vigaAng: 2, vigaHalf: 38, balanco: 1,
    pes: [[X0 - 17, Y0], [X0 + 11, Y0]],
    maoE: [X0 - 36, Y0 - 18],
    maoD: [X0 + 25, Y0 - 20], armThickR: 1.12, sapGlowR: 1, elL: -1, elR: 1,
    rootRetract: true,
    pulso: 0, fernLag: -0.45, mossBounce: 1, sproutTilt: -0.2,
  },

  // 16 dano: recuo aberto e assimétrico com lascas, folhas soltas e faíscas
  { inclina: -7, sobe: 2, vigaAng: -8, balanco: 5, cabeca: [-3, -2], maoE: [X0 - 40, Y0 - 42], maoD: [X0 + 36, Y0 - 24], elL: -1, elR: 1, olhos: 2, boca: true, damageSparks: true, fernLag: 0.55, sproutTilt: -0.55, armL1: 21, armL2: 21, armR1: 21, armR2: 21 },

  // 17-19 escorar: ergue viga no alto + pedregulhos/poeira desviados + fornalha pulsante!
  { sobe: 0,  vigaY: Y0 - 66, beamFront: true, gripBeam: true, maoE: [X0 - 25, Y0 - 65], maoD: [X0 + 25, Y0 - 65], elL: 1, elR: -1, brasa: 1, pulso: 1, boca: true, olhos: 1, deflect: 0, sapTorso: 1, armL1: 19, armL2: 19, armR1: 19, armR2: 19 },
  { sobe: -2, vigaY: Y0 - 80, beamFront: true, gripBeam: true, maoE: [X0 - 25, Y0 - 79], maoD: [X0 + 25, Y0 - 79], elL: 1, elR: -1, brasa: 2, pulso: 1, boca: true, olhos: 2, deflect: 1, sapTorso: 2, fernLag: -0.25, armL1: 21, armL2: 21, armR1: 21, armR2: 21 },
  { sobe: -1, vigaY: Y0 - 78, beamFront: true, gripBeam: true, maoE: [X0 - 25, Y0 - 77], maoD: [X0 + 25, Y0 - 77], elL: 1, elR: -1, brasa: 3, pulso: 1, boca: true, olhos: 2, deflect: 2, sapTorso: 3, roarWide: true, fernLag: 0.2, mossBounce: 1, armL1: 21, armL2: 21, armR1: 21, armR2: 21 },

  // 20-21 prender: agacha bem e crava punhos no chão + raízes espinhosas altas de pau-brasa!
  { inclina: 4, sobe: 9,  vigaAng: 2, balanco: 1, maoE: [X0 - 31, Y0 - 5], maoD: [X0 + 32, Y0 - 5], elL: -1, elR: 1, olhos: 2, pulso: 1, sapGlowL: 1, sapGlowR: 1, fernLag: -0.35 },
  { inclina: 5, sobe: 11, vigaAng: 3, balanco: 2, maoE: [X0 - 31, Y0 - 4], maoD: [X0 + 32, Y0 - 4], elL: -1, elR: 1, olhos: 2, boca: true, roarWide: true, pulso: 1, sapGlowL: 2, sapGlowR: 2, rootsBack: true, fernLag: 0.3 },

  // 22-23 queda: ajoelha em q22 e arria apoiada no solo em q23 (Y=104)
  { inclina: 4,  sobe: 13, vigaAng: 5,  balanco: 2, cabeca: [2, 4], maoE: [X0 - 33, Y0 - 5], maoD: [X0 + 33, Y0 - 5], elL: -1, elR: 1, brasa: 1, olhos: 1, pes: [[X0 - 15, Y0], [X0 + 15, Y0]], fernLag: -0.4 },
  { inclina: 10, sobe: 17, vigaAng: 11, balanco: 0, cabeca: [5, 7], maoE: [X0 - 30, Y0 - 4], maoD: [X0 + 38, Y0 - 4], elL: -1, elR: 1, brasa: 0, olhos: 0, apagada: true, pes: [[X0 - 18, Y0], [X0 + 14, Y0]], vigaDy: 2, sproutTilt: 0.3, fallenLeaves: true },
];

const nomes = [
  'parado', 'parado', 'parado', 'parado',
  ...Array(6).fill('andar'),
  ...Array(6).fill('bater'),
  'dano',
  ...Array(3).fill('escorar'),
  'prender', 'prender',
  'queda', 'queda',
];

const frames = poses.map((p) => renderEscora(p));

const strip = P.pack(frames, { cols: 24 });
const grid = P.pack(frames, { cols: 6 });

fs.writeFileSync(path.join(RAIZ, 'web/arte/escora_viva.png'), P.png(strip));
fs.writeFileSync(path.join(AQUI, 'escora.png'), P.png(grid));

const prev = P.sheet(
  frames.map((fr, i) => ({ buf: fr, label: `${i} ${nomes[i].toUpperCase()}` })),
  { cols: 6, gap: 6, bg: [22, 13, 28], check: [[22, 13, 28], [28, 17, 36]], ink: [240, 220, 184], labelScale: 1 }
);
fs.writeFileSync(path.join(AQUI, 'escora-previa.png'), P.png(prev));

const delays = poses.map((_, i) => (
  i < 4 ? 260
    : i < 10 ? 170
      : i === 10 ? 320 : i === 11 ? 320 : i === 12 ? 620 : i === 13 ? 180 : i === 14 ? 620 : i === 15 ? 400
        : i === 16 ? 340
          : i < 20 ? 360
            : i < 22 ? 360
              : i === 22 ? 420 : 800
));
fs.writeFileSync(path.join(AQUI, 'escora.gif'), P.gif(frames, { delay: delays, scale: 2, loop: 0 }));

const meta = {};
nomes.forEach((n, i) => {
  meta[`${String(i).padStart(2, '0')}_${n}`] = { x: (i % 6) * W, y: Math.floor(i / 6) * H, l: W, a: H, regiao: 'covil' };
});
fs.writeFileSync(path.join(AQUI, 'escora.json'), JSON.stringify(meta, null, 1) + '\n');

// ---------- Auto-checagem de invariantes ----------
const inkCol = P.col(C.ink);
const luma = (c) => { const [r, g, b] = P.unpack(c); return 0.2126 * r + 0.7152 * g + 0.0722 * b; };
const inkLuma = luma(inkCol);
const allCols = new Set();
let partialAlpha = 0, black = 0, white = 0, badTeal = 0, darker = 0, badOutline = 0, totalPx = 0, interiorPx = 0, sp4 = 0, sp8 = 0;
const edgeClips = [];
const hashes = new Map();
const exactDups = [];

frames.forEach((fr, i) => {
  const h = Buffer.from(fr.px.buffer).toString('base64');
  if (hashes.has(h)) exactDups.push([hashes.get(h), i]);
  else hashes.set(h, i);

  const bb = P.bounds(fr);
  if (bb.x < 1 || bb.y < 1 || bb.x + bb.w > W - 1 || bb.y + bb.h > H - 1) edgeClips.push([i, bb]);

  for (let y = 0; y < H; y++) {
    for (let x = 0; x < W; x++) {
      const c = fr.px[y * W + x];
      const a = c >>> 24;
      if (a === 0) continue;
      if (a !== 255) partialAlpha++;
      totalPx++;
      allCols.add(c);
      const [r, g, b] = P.unpack(c);
      if (r === 0 && g === 0 && b === 0) black++;
      if (r === 255 && g === 255 && b === 255) white++;
      if ((r === 0x7f && g === 0xe0 && b === 0xc0) || (r === 0x7f && g === 0xe3 && b === 0xc4)) badTeal++;
      if (c !== inkCol && luma(c) < inkLuma - 0.1) darker++;

      const n4 = [
        x > 0 ? fr.px[y * W + x - 1] : 0,
        x < W - 1 ? fr.px[y * W + x + 1] : 0,
        y > 0 ? fr.px[(y - 1) * W + x] : 0,
        y < H - 1 ? fr.px[(y + 1) * W + x] : 0,
      ];
      if (n4.some((v) => !(v >>> 24)) && c !== inkCol) badOutline++;
      const isInt = n4.every((v) => v >>> 24);
      if (isInt) {
        interiorPx++;
        if (!n4.includes(c)) sp4++;
      }
      if (!n4.includes(c)) {
        const n8 = [
          ...n4,
          x > 0 && y > 0 ? fr.px[(y - 1) * W + x - 1] : 0,
          x < W - 1 && y > 0 ? fr.px[(y - 1) * W + x + 1] : 0,
          x > 0 && y < H - 1 ? fr.px[(y + 1) * W + x - 1] : 0,
          x < W - 1 && y < H - 1 ? fr.px[(y + 1) * W + x + 1] : 0,
        ];
        if (!n8.includes(c)) sp8++;
      }
    }
  }
});

const b0 = P.bounds(frames[0]);
console.log('escora_viva:', strip.w + 'x' + strip.h, 'cores:', allCols.size);
console.log(`q0: x=${b0.x}..${b0.x + b0.w - 1} y=${b0.y}..${b0.y + b0.h - 1} (w=${b0.w} h=${b0.h}) solaBottom=${b0.y + b0.h - 1}`);
console.log(`partial_alpha=${partialAlpha} #000=${black} #fff=${white} teal=${badTeal} darker=${darker} badOutline=${badOutline} speckle4=${((sp4 / interiorPx) * 100).toFixed(2)}% sp8=${((sp8 / totalPx) * 100).toFixed(2)}%`);
console.log('edge_clips=', JSON.stringify(edgeClips), 'exact_dups=', JSON.stringify(exactDups));
for (const k of [4, 5, 8, 10, 11, 12, 13, 14, 15, 16, 18, 21, 22, 23]) {
  const bk = P.bounds(frames[k]);
  console.log(`  q${k}: x=${bk.x}..${bk.x + bk.w - 1} y=${bk.y}..${bk.y + bk.h - 1} w=${bk.w} h=${bk.h} bot=${bk.y + bk.h - 1}`);
}
