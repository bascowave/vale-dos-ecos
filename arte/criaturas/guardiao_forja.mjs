import fs from "node:fs";
import path from "node:path";
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const P = require("/home/gabedsam01/meus_projetos/vale-dos-ecos/.agents/plugins/vale-gamedev/skills/codixel/core/pixel.js");

const W = 128;
const H = 128;
const FRAMES = 17;
const Y_SOLA = 104; // outline inferior pousa exatamente em y=104 (sola: 24 -> 128 - 104 = 24)
const Y_FOOT = 103; // sola interna (nenhum pixel interno abaixo de y=103 -> contorno em y=104)

const BRAIN_DIR = "/home/gabedsam01/.gemini/antigravity/brain/ad73f07c-0878-4767-a546-75c2a4d8078f";
const ANTES_PATH = "/home/gabedsam01/.gemini/antigravity/brain/b11084b4-0801-4ea8-a21a-6ca9f4ceb7be/scratch/antes_guardiao.png";
const OUT_SHEET = "web/arte/guardiao.png";
const OUT_PREVIA = "arte/criaturas/guardiao-previa.png";
const OUT_GIF = "arte/criaturas/guardiao.gif";
const OUT_VITRINE = path.join(BRAIN_DIR, "guardiao_vitrine.png");
const OUT_BRAIN_GIF = path.join(BRAIN_DIR, "guardiao_anim.gif");
const OUT_ATK_GIF = path.join(BRAIN_DIR, "guardiao_ataque.gif");

// Paleta estrita Forja — todas as cores estritamente mais claras que #2a1b33 (luma 31.9)
const hex = (s) => {
  const n = parseInt(s.slice(1), 16);
  return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
};
const C = {
  tinta: P.col(hex("#2a1b33")),
  // Basalto / cinza (frente)
  b0: P.col(hex("#3d3347")),
  b1: P.col(hex("#594d66")),
  b2: P.col(hex("#7b6e8a")),
  b3: P.col(hex("#a89bb5")),
  b4: P.col(hex("#c7bdd1")), // brilho metálico nítido (ombreiras/grevas)
  // Sombra profunda para membros de fundo / fenda do elmo (mais clara que tinta!)
  bd: P.col(hex("#34293d")),
  // Bronze antigo
  br0: P.col(hex("#6e4128")),
  br1: P.col(hex("#b97a26")),
  br2: P.col(hex("#f2b63d")),
  // Manto carmesim queimado
  m0: P.col(hex("#4a222b")),
  m1: P.col(hex("#6e2f38")),
  m2: P.col(hex("#9c4349")),
  // Coroa real de ouro (4 tons)
  g0: P.col(hex("#8f5e1e")),
  g1: P.col(hex("#d9a441")),
  g2: P.col(hex("#ffd84a")),
  g3: P.col(hex("#fff6e0")),
  // Magma / chamas / brasas (4 tons, branco quente #fff6e0)
  f0: P.col(hex("#a33a35")),
  f1: P.col(hex("#ff6a2c")),
  f2: P.col(hex("#ffd84a")),
  f3: P.col(hex("#fff6e0")),
  // Fundos vitrine
  bg1: P.col(hex("#160d1c")),
  bg2: P.col(hex("#22152b")),
  bg3: P.col(hex("#342342")),
};

const RAMP_BASALTO = [C.b0, C.b1, C.b2, C.b3];
const RAMP_BASALTO_FUNDO = [C.bd, C.b0, C.b1, C.b2];
const RAMP_BRONZE = [C.br0, C.br1, C.br2];
const RAMP_GOLD = [C.g0, C.g1, C.g2, C.g3];
const RAMP_FOGO = [C.f0, C.f1, C.f2, C.f3];
const LIGHT_MAIN = [-0.6, -0.7, 0.55];

const newBuf = () => new P.Buf(W, H);

const hardenAlpha = (buf) => {
  for (let i = 0; i < buf.px.length; i++) {
    const a = buf.px[i] >>> 24;
    if (a === 0) continue;
    if (a >= 128) buf.px[i] = (buf.px[i] | 0xff000000) >>> 0;
    else buf.px[i] = 0;
  }
};

// Compõe src sobre dst com vinco interno 1px em #2a1b33 onde src sobrepõe pixels opacos de dst
const stampLayer = (dst, src, opts = {}) => {
  const { crease = false, creaseColor = C.tinta } = opts;
  hardenAlpha(src);
  if (crease) {
    const mask = new Uint8Array(W * H);
    for (let i = 0; i < W * H; i++) if (src.px[i] >>> 24) mask[i] = 1;
    for (let y = 0; y < H; y++) {
      for (let x = 0; x < W; x++) {
        const i = y * W + x;
        if (!mask[i]) continue;
        const onEdge =
          x === 0 || x === W - 1 || y === 0 || y === H - 1 ||
          !mask[i - 1] || !mask[i + 1] || !mask[i - W] || !mask[i + W];
        if (onEdge && (dst.px[i] >>> 24)) {
          dst.px[i] = creaseColor;
        } else {
          dst.px[i] = src.px[i];
        }
      }
    }
    return;
  }
  for (let i = 0; i < W * H; i++) {
    if (src.px[i] >>> 24) dst.px[i] = src.px[i];
  }
};

// Aplica N passes de despeckle 4-vizinhos em pixels internos (elimina ruído 1px isolado sem apagar contornos!)
// Um pixel é considerado speckle_4 se for interior (4 vizinhos opacos) e nenhum vizinho ortogonal tem a mesma cor.
const despeckle4 = (buf, passes = 4) => {
  for (let p = 0; p < passes; p++) {
    const src = new Uint32Array(buf.px);
    let changed = 0;
    for (let y = 1; y < H - 1; y++) {
      for (let x = 1; x < W - 1; x++) {
        const i = y * W + x;
        const c = src[i];
        if (!(c >>> 24)) continue;
        const n0 = src[i - 1], n1 = src[i + 1], n2 = src[i - W], n3 = src[i + W];
        // Só atua em pixels interiores (4 vizinhos opacos)
        if (!(n0 >>> 24) || !(n1 >>> 24) || !(n2 >>> 24) || !(n3 >>> 24)) continue;
        if (n0 === c || n1 === c || n2 === c || n3 === c) continue;
        // Prefere vizinho que NÃO seja tinta (preserva preenchimentos limpos) salvo se todos forem tinta
        const ns = [n0, n1, n2, n3];
        const counts = new Map();
        for (const nc of ns) {
          if (nc === C.tinta) continue;
          counts.set(nc, (counts.get(nc) || 0) + 1);
        }
        let best = c;
        let bestCnt = 0;
        if (counts.size > 0) {
          for (const [nc, cnt] of counts.entries()) {
            if (cnt > bestCnt) { best = nc; bestCnt = cnt; }
          }
        } else {
          best = C.tinta;
        }
        // Fallback: se empatar entre cores diferentes, mantém mais próxima em luma para preservar luz/sombra!
        if (bestCnt === 1 && counts.size > 1) {
          const lumaOf = (col) => 0.2126 * (col & 255) + 0.7152 * ((col >> 8) & 255) + 0.0722 * ((col >> 16) & 255);
          const cl = lumaOf(c);
          let minD = 1e9;
          for (const nc of counts.keys()) {
            const d = Math.abs(lumaOf(nc) - cl);
            if (d < minD) { minD = d; best = nc; }
          }
        }
        if (best !== c) {
          buf.px[i] = best;
          changed++;
        }
      }
    }
    if (!changed) break;
  }
};

// Contorno externo 4-vizinhos IN-PLACE dentro de 128x128
const applyOutlineInPlace = (buf, color = C.tinta) => {
  hardenAlpha(buf);
  const src = new Uint32Array(buf.px);
  for (let y = 0; y < H; y++) {
    for (let x = 0; x < W; x++) {
      const i = y * W + x;
      if (src[i] >>> 24) continue;
      if (
        (x > 0 && src[i - 1] >>> 24) ||
        (x < W - 1 && src[i + 1] >>> 24) ||
        (y > 0 && src[i - W] >>> 24) ||
        (y < H - 1 && src[i + W] >>> 24)
      ) {
        buf.px[i] = color;
      }
    }
  }
};

const drawSolid = (buf, prims, ramp, o = {}) => {
  P.solid(buf, prims, ramp, { light: LIGHT_MAIN, k: 0.65, ambient: 0.22, ...o });
};

const drawThickLine = (buf, x0, y0, x1, y1, r, c) => {
  const n = Math.max(1, Math.ceil(Math.hypot(x1 - x0, y1 - y0) * 1.6));
  for (let i = 0; i <= n; i++) {
    const t = i / n;
    const x = x0 + (x1 - x0) * t;
    const y = y0 + (y1 - y0) * t;
    if (r <= 0.6) {
      buf.pset(x, y, c);
    } else {
      const ir = Math.ceil(r);
      for (let dy = -ir; dy <= ir; dy++) {
        for (let dx = -ir; dx <= ir; dx++) {
          if (dx * dx + dy * dy <= r * r + 0.15) buf.pset(x + dx, y + dy, c);
        }
      }
    }
  }
};

// Língua de fogo orgânica determinística; base mais escura (f0/f1) para destacar a coroa dourada na frente!
const drawFlameTongue = (buf, bx, by, tx, ty, wBase, curve, phase, ramp = RAMP_FOGO, scale = 1, hotTips = false) => {
  const dx = tx - bx;
  const dy = ty - by;
  const len = Math.hypot(dx, dy) || 1;
  const nx = -dy / len;
  const ny = dx / len;
  const steps = Math.max(10, Math.ceil(len * 2));
  const layers = hotTips
    ? [
        { wm: 1.0, u0: 0.0, u1: 1.0, c: ramp[0] },
        { wm: 0.72, u0: 0.05, u1: 0.88, c: ramp[1] },
        { wm: 0.45, u0: 0.35, u1: 0.76, c: ramp[2] },
        { wm: 0.22, u0: 0.5, u1: 0.68, c: ramp[3] },
      ]
    : [
        { wm: 1.0, u0: 0.0, u1: 1.0, c: ramp[0] },
        { wm: 0.74, u0: 0.06, u1: 0.84, c: ramp[1] },
        { wm: 0.46, u0: 0.12, u1: 0.64, c: ramp[2] },
        { wm: 0.22, u0: 0.16, u1: 0.42, c: ramp[3] },
      ];
  for (const L of layers) {
    for (let i = 0; i <= steps; i++) {
      const u = L.u0 + (i / steps) * (L.u1 - L.u0);
      const sway = Math.sin(u * Math.PI * 1.45 + phase) * curve * u;
      const cx = bx + dx * u + nx * sway;
      const cy = by + dy * u + ny * sway;
      const frac = P.clamp(u / L.u1);
      const rad = Math.max(0.4, wBase * scale * L.wm * Math.pow(1 - frac, 0.7));
      const ir = Math.ceil(rad);
      for (let oy = -ir; oy <= ir; oy++) {
        for (let ox = -ir; ox <= ir; ox++) {
          if (ox * ox + oy * oy <= rad * rad + 0.1) {
            const px = Math.round(cx + ox);
            const py = Math.round(cy + oy);
            if (px >= 5 && px <= W - 6 && py >= 5 && py <= Y_FOOT) buf.pset(px, py, L.c);
          }
        }
      }
    }
  }
};

// Fagulha/brasa limpa em cluster 2x1 ou 2x2 (zero pontos 1px soltos!)
const drawEmber = (buf, x, y, size = 1, hot = false) => {
  const rx = Math.round(x);
  const ry = Math.round(y);
  if (rx < 6 || rx > W - 8 || ry < 6 || ry > Y_FOOT - 2) return;
  if (size <= 1) {
    // Cluster 2x2 compacto com destaque quente em cima
    const cTop = hot ? C.f3 : C.f2;
    const cBot = hot ? C.f2 : C.f1;
    buf.pset(rx, ry - 1, cTop);
    buf.pset(rx + 1, ry - 1, cTop);
    buf.pset(rx, ry, cBot);
    buf.pset(rx + 1, ry, cBot);
  } else {
    // Brasa maior 3x3 em cruz cheia (clusters 2x2 sólidos!)
    buf.rect(rx - 1, ry - 1, rx + 2, ry + 1, C.f1);
    buf.rect(rx, ry - 2, rx + 2, ry + 2, C.f1);
    buf.rect(rx, ry - 1, rx + 2, ry + 1, hot ? C.f3 : C.f2);
  }
};

// Manto carmesim queimado atrás do corpo com dobras esculpidas, barra em brasa e chicote p/ frente na inércia (q14)
const drawCape = (buf, sx, sy, sway, flare, billow, emberPhase, whipFwd = 0) => {
  if (whipFwd > 0.5) {
    // Chicote DRAMÁTICO de inércia para a FRENTE (q14): capa estreita no ombro que arca p/ frente-direita com ponta afiada!
    const topL = [sx - 10, sy + 1];
    const topR = [sx + 8, sy + 3];
    const waistBack = [sx - 18, sy + 18];
    const botY = Math.min(Y_FOOT - 16, sy + 28);
    const tipX = Math.min(82, sx + 28 + flare * 4);
    const botPts = [
      [sx - 12, botY - 1],
      [sx + 2, botY + 3 + billow],
      [sx + 16, botY],
      [tipX, botY - 8 - billow],
      [tipX - 6, botY - 10],
      [sx + 14, sy + 19],
    ];
    buf.poly([topL, waistBack, ...botPts, topR], C.m0);
    // Dobras finas fluindo para a frente!
    buf.poly([
      [sx - 9, sy + 7], [sx + 2, sy + 9], [sx + 16, botY - 1], [sx - 6, botY - 1],
    ], C.m1);
    buf.poly([
      [sx + 2, sy + 12], [sx + 13, sy + 16], [tipX - 3, botY - 9], [sx + 12, botY - 1],
    ], C.m1);
    buf.poly([
      [sx - 5, sy + 10], [sx + 1, sy + 11], [sx + 17, botY - 4], [sx + 8, botY - 3],
    ], C.m2);
    buf.line(sx - 4, sy + 12, sx + 18, botY - 2, C.tinta, 1);
    // Barra inferior em brasa fluindo para a ponta direita
    for (let i = 0; i < 4; i++) {
      const a = botPts[i];
      const b = botPts[i + 1];
      buf.line(a[0], a[1] - 1, b[0], b[1] - 1, C.f0, 2);
      buf.line(a[0], a[1], b[0], b[1], i >= 2 ? C.f2 : C.f1, 1);
    }
    return;
  }

  const topL = [sx - 13, sy + 1];
  const topR = [sx + 8, sy + 2];
  const bottomY = Math.min(Y_FOOT - 7, sy + 37 - flare * 2);
  const tailX = Math.max(10, sx - 28 - sway - flare * 6);
  const midL = [sx - 20 - sway * 0.45 - flare * 2, sy + 19];
  const midR = [sx + 2 - sway * 0.1, sy + 24];

  const botPts = [
    [tailX, bottomY - 4 + billow * 2],
    [tailX + 5, bottomY + 1 + billow],
    [tailX + 10, bottomY - 3 - billow],
    [tailX + 16, bottomY + 2 + billow * 1.4],
    [tailX + 21, bottomY - 2],
    [tailX + 27, bottomY + 1 - billow],
    [sx - 1, bottomY - 5],
  ];

  buf.poly([topL, topR, midR, ...botPts.slice().reverse(), midL], C.m0);

  // Dobras médias esculpidas
  const folds = [
    { offTop: -10, offBot: 3, w: 4, c: C.m1 },
    { offTop: -4, offBot: 11, w: 5, c: C.m1 },
    { offTop: 2, offBot: 20, w: 4, c: C.m1 },
  ];
  for (const f of folds) {
    const x0 = sx + f.offTop;
    const y0 = sy + 4;
    const x1 = tailX + f.offBot + sway * 0.22;
    const y1 = bottomY - 3;
    buf.poly([
      [x0 - 1, y0],
      [x0 + f.w, y0 + 2],
      [x1 + f.w * 0.85, y1],
      [x1 - 1, y1 + 1],
    ], f.c);
  }
  // Cristas de luz m2
  buf.poly([[sx - 11, sy + 4], [sx - 8, sy + 4], [tailX + 6, bottomY - 10], [tailX + 3, bottomY - 10]], C.m2);
  buf.poly([[sx - 3, sy + 6], [sx, sy + 6], [tailX + 15, bottomY - 8], [tailX + 12, bottomY - 8]], C.m2);

  // Vincos escuros
  buf.line(sx - 6, sy + 6, tailX + 9, bottomY - 4, C.tinta, 1);
  buf.line(sx + 1, sy + 7, tailX + 19, bottomY - 5, C.tinta, 1);

  // Barra em brasa queimada
  for (let i = 0; i < botPts.length - 1; i++) {
    const a = botPts[i];
    const b = botPts[i + 1];
    buf.line(a[0], a[1] - 2, b[0], b[1] - 2, C.f0, 2);
    buf.line(a[0], a[1] - 1, b[0], b[1] - 1, C.f1, 1);
    if ((i + Math.round(emberPhase)) % 2 === 0) {
      buf.rect(Math.round((a[0] + b[0]) * 0.5), Math.round((a[1] + b[1]) * 0.5) - 2, Math.round((a[0] + b[0]) * 0.5) + 2, Math.round((a[1] + b[1]) * 0.5), C.f2);
    }
  }
};

// Perna blindada pesada com IK — sola travada estritamente em <= fy (Y_FOOT = 103)
const drawLeg = (buf, hx, hy, fx, fy, isFront) => {
  const ramp = isFront ? RAMP_BASALTO : RAMP_BASALTO_FUNDO;
  const trim = isFront ? RAMP_BRONZE : [C.br0, C.br0, C.br1];
  const knee = P.ik(hx, hy, fx, fy, 14.5, 13.5, 1);

  // Coxa e greva pesada (proporção mais atarracada/colosso!)
  drawSolid(buf, [
    P.cap(hx, hy, knee[0], knee[1], 5.6, 4.9),
    P.cap(knee[0], knee[1], fx, fy - 4, 5.2, 6.0),
  ], ramp, { k: 0.65, ambient: isFront ? 0.24 : 0.16 });

  // Sabaton (bota blindada pesada — base rigorosamente <= fy!)
  const footBack = Math.round(fx - 5);
  const footFront = Math.round(fx + 9);
  const footY = Math.round(Math.min(Y_FOOT, fy));
  drawSolid(buf, [
    P.cap(footBack + 2, footY - 3, footFront - 3, footY - 2.5, 2.8, 2.4),
    P.ell(footFront - 3, footY - 2, 4.2, 1.9),
  ], ramp, { k: 0.5, ambient: isFront ? 0.25 : 0.16 });

  // Corta qualquer vazamento abaixo da sola da bota e nivela a base plana!
  for (let y = footY + 1; y < H; y++) {
    for (let x = footBack - 5; x <= footFront + 6; x++) {
      if (x >= 0 && x < W) buf.px[y * W + x] = 0;
    }
  }
  for (let x = footBack; x <= footFront; x++) {
    buf.pset(x, footY, ramp[0]);
    buf.pset(x, footY - 1, ramp[isFront ? 1 : 0]);
  }
  buf.line(footFront - 4, footY - 2, footFront, footY - 1, trim[1], 1);
  buf.pset(footFront - 2, footY - 3, trim[2]);

  // Joelheira (poleyn) em bronze e basalto
  const kX = Math.round(knee[0]);
  const kY = Math.round(knee[1]);
  buf.line(kX - 4, kY + 3, kX + 4, kY + 3, C.tinta, 1);
  buf.line(kX - 4, kY - 3, kX + 4, kY - 3, C.tinta, 1);
  buf.poly([
    [kX - 3, kY - 3],
    [kX + 5, kY - 4],
    [kX + 6, kY],
    [kX + 4, kY + 3],
    [kX - 3, kY + 3],
  ], ramp[isFront ? 2 : 1]);
  buf.line(kX - 3, kY - 3, kX + 5, kY - 4, trim[2], 1);
  buf.line(kX - 3, kY + 3, kX + 4, kY + 3, trim[0], 1);
  buf.pset(kX + 5, kY, trim[2]);

  if (isFront) {
    // Reflexo metálico nítido na greva (b3 + glint b4!)
    buf.line(kX + 1, kY + 4, Math.round(fx) + 1, footY - 5, C.b3, 2);
    buf.line(kX + 1, kY + 4, Math.round(fx) + 1, Math.min(footY - 7, kY + 9), C.b4, 1);
    buf.line(kX + 3, kY + 4, Math.round(fx) + 3, footY - 5, C.b2, 1);
    buf.line(Math.round(fx) - 5, footY - 5, Math.round(fx) + 5, footY - 5, trim[1], 1);
    buf.line(kX, kY - 2, kX + 4, kY - 2, C.b4, 1);
    buf.rect(kX - 2, kY - 1, kX, kY + 1, C.br2);
    buf.line(footFront - 5, footY - 3, footFront - 1, footY - 3, C.b4, 1);
  } else {
    buf.line(Math.round(fx) - 4, footY - 5, Math.round(fx) + 4, footY - 5, trim[0], 1);
    buf.line(kX + 1, kY + 4, Math.round(fx) + 1, footY - 6, C.b2, 1);
  }
};

// Broquel partido de cinza (mão esquerda) — friso bronze contínuo 2px + entalhe/rachadura de quebra bem nítidos!
const drawBroquel = (buf, cx, cy, tilt = 0) => {
  const ct = Math.cos(tilt);
  const st = Math.sin(tilt);
  const tr = (px, py) => [cx + px * ct - py * st, cy + px * st + py * ct];

  // Silhueta com mordida funda de quebra no topo-direito!
  const outer = [
    tr(-8, -11), tr(5, -10), tr(10, -5), tr(6, -2), tr(3, 1), // entalhe partido profundo!
    tr(9, 4), tr(6, 10), tr(-1, 13), tr(-8, 8), tr(-10, -3),
  ];
  buf.poly(outer, C.b0);
  const inner = [
    tr(-5, -8), tr(3, -7), tr(6, -4), tr(3, -1), tr(1, 2),
    tr(6, 4), tr(3, 8), tr(-1, 10), tr(-5, 6), tr(-7, -2),
  ];
  buf.poly(inner, C.b1);
  buf.poly([tr(-5, -8), tr(3, -7), tr(0, 1), tr(-6, -2)], C.b2);
  buf.line(...tr(-5, -8), ...tr(3, -7), C.b3, 2);

  // Friso bronze contínuo 2px na borda intacta (zero diagonal 1px quebrada!)
  for (let i = 0; i < outer.length; i++) {
    const a = outer[i];
    const b = outer[(i + 1) % outer.length];
    if (i === 2 || i === 3 || i === 4) {
      // Face partida exposta em basalto claro/chanfrado (não bronze!)
      drawThickLine(buf, a[0], a[1], b[0], b[1], 0.9, i === 3 ? C.b3 : C.b2);
    } else {
      drawThickLine(buf, a[0], a[1], b[0], b[1], 1.0, i < 2 ? C.br2 : i < 7 ? C.br1 : C.br0);
    }
  }
  // Rachadura em brasa saindo direto do vértice da quebra em direção ao centro/baixo
  const c1 = tr(3, 1), c2 = tr(0, 4), c3 = tr(-4, 7);
  drawThickLine(buf, c1[0], c1[1], c2[0], c2[1], 1.15, C.f0);
  drawThickLine(buf, c2[0], c2[1], c3[0], c3[1], 0.95, C.f0);
  drawThickLine(buf, c1[0], c1[1], c2[0], c2[1], 0.7, C.f2);
  drawThickLine(buf, c2[0], c2[1], c3[0], c3[1], 0.6, C.f1);
  buf.rect(Math.round(c1[0]) - 1, Math.round(c1[1]) - 1, Math.round(c1[0]) + 1, Math.round(c1[1]) + 1, C.f3);

  // Bossa central de bronze maciça (clusters 2x2)
  drawSolid(buf, [P.ell(...tr(-2, -1), 3.3, 3.4)], RAMP_BRONZE, { k: 0.45 });
  const bx = Math.round(tr(-2, -1)[0]), by = Math.round(tr(-2, -1)[1]);
  buf.rect(bx - 1, by - 1, bx + 1, by + 1, C.f2);
  buf.rect(bx - 1, by - 1, bx, by, C.f3);
  // Parafusos em clusters 2x1
  const riv = [tr(-5, -5), tr(2, -5), tr(-4, 5)];
  for (const r of riv) buf.rect(Math.round(r[0]), Math.round(r[1]), Math.round(r[0]) + 2, Math.round(r[1]) + 1, C.br2);
};

// Braço traseiro (esquerda do Guardião, 1 degrau mais escuro)
const drawBackArm = (buf, sx, sy, hx, hy) => {
  const elbow = P.ik(sx, sy, hx, hy, 11, 11, 1);
  drawSolid(buf, [
    P.cap(sx, sy, elbow[0], elbow[1], 4.6, 4.0),
    P.cap(elbow[0], elbow[1], hx, hy, 4.2, 3.8),
  ], RAMP_BASALTO_FUNDO, { k: 0.6, ambient: 0.16 });
  drawSolid(buf, [P.ell(sx + 1, sy - 1, 7.6, 5.8, 0.25)], RAMP_BASALTO_FUNDO, { k: 0.55, ambient: 0.18 });
  buf.line(sx - 4, sy + 2, sx + 7, sy + 1, C.br0, 1);
  buf.line(sx - 3, sy - 5, sx + 5, sy - 4, C.br1, 1);
  buf.pset(sx + 3, sy - 6, C.b2);
  drawSolid(buf, [P.ell(hx, hy, 3.4, 3.2)], RAMP_BASALTO_FUNDO, { k: 0.4 });
  buf.pset(hx + 1, hy - 1, C.br1);
};

// Cinturão e tassetas abertas com vão livre entre as grevas!
const drawPelvisAndTassets = (buf, cx, py, sway, frontOpen = 0) => {
  drawSolid(buf, [P.ell(cx, py, 10.5, 4.6)], RAMP_BASALTO, { k: 0.6, ambient: 0.18 });
  buf.rect(cx - 10, py - 4, cx + 11, py, C.br0);
  buf.line(cx - 10, py - 4, cx + 10, py - 4, C.br2, 1);
  buf.line(cx - 10, py - 2, cx + 10, py - 2, C.br1, 1);
  buf.poly([[cx + 1, py - 5], [cx + 5, py - 2], [cx + 1, py + 1], [cx - 3, py - 2]], C.br2);
  buf.pset(cx + 1, py - 2, C.f1);
  buf.pset(cx + 1, py - 3, C.f3);

  // Tassetas ABERTAS laterais
  const lt = [
    [cx - 11, py], [cx - 5, py],
    [cx - 6 - sway * 0.2 - frontOpen, py + 10],
    [cx - 14 - sway * 0.35 - frontOpen, py + 9],
  ];
  buf.poly(lt, C.b0);
  buf.poly([[cx - 10, py + 1], [cx - 6, py + 1], [cx - 7 - sway * 0.15 - frontOpen, py + 8], [cx - 12 - sway * 0.25 - frontOpen, py + 7]], C.b1);
  buf.line(lt[0][0], lt[0][1] + 4, lt[1][0], lt[1][1] + 4, C.tinta, 1);
  buf.line(lt[2][0], lt[2][1], lt[3][0], lt[3][1], C.br1, 1);
  buf.line(lt[0][0], lt[0][1], lt[3][0], lt[3][1], C.b2, 1);
  buf.pset(cx - 9, py + 2, C.br2);

  const rt = [
    [cx + 6, py], [cx + 12, py],
    [cx + 14 + frontOpen, py + 9],
    [cx + 8 + frontOpen * 0.5, py + 10],
  ];
  buf.poly(rt, C.b0);
  buf.poly([[cx + 7, py + 1], [cx + 11, py + 1], [cx + 12 + frontOpen, py + 7], [cx + 9 + frontOpen * 0.4, py + 8]], C.b2);
  buf.line(rt[0][0], rt[0][1] + 4, rt[1][0], rt[1][1] + 4, C.tinta, 1);
  buf.line(rt[2][0], rt[2][1], rt[3][0], rt[3][1], C.br1, 1);
  buf.line(rt[1][0], rt[1][1], rt[2][0], rt[2][1], C.br2, 1);
  buf.pset(cx + 9, py + 2, C.br2);

  // Tabardo central carmesim curto para preservar o vão entre as pernas
  const tabPts = [
    [cx - 2, py + 1], [cx + 4, py + 1],
    [cx + 4 + sway * 0.14, py + 8],
    [cx + 1 + sway * 0.14, py + 10],
    [cx - 2 + sway * 0.14, py + 8],
  ];
  buf.poly(tabPts, C.m0);
  buf.poly([[cx - 1, py + 2], [cx + 3, py + 2], [cx + 3 + sway * 0.1, py + 7], [cx - 1 + sway * 0.1, py + 6]], C.m1);
  buf.line(cx - 1, py + 8, cx + 1 + sway * 0.14, py + 9, C.f1, 1);
  buf.line(cx + 1 + sway * 0.14, py + 9, cx + 4 + sway * 0.14, py + 8, C.f0, 1);
};

// Tronco colossal mais largo e imponente + fissuras de magma pulsante + fendas de ventilação no peitoral!
const drawTorso = (buf, cx, cy, lean, pulse, chestVent = 0) => {
  const shL = [cx - 12 + lean * 0.4, cy - 7];
  const shR = [cx + 12 + lean * 0.4, cy - 7];
  const wL = [cx - 7.5, cy + 10];
  const wR = [cx + 7.5, cy + 10];

  drawSolid(buf, [
    P.ell(cx + lean * 0.3, cy - 3.5, 16.2, 9.8),
    P.cap(cx + lean * 0.3, cy - 5.5, cx, cy + 10, 12.6, 9.6),
    P.ell(shL[0], shL[1] + 1, 6.8, 5.2),
    P.ell(shR[0], shR[1] + 1, 6.4, 5.0),
  ], RAMP_BASALTO, { k: 0.7, ambient: 0.22 });

  const plateTop = cy - 10;
  const plateMid = cy - 1;
  const chestX = cx + 2 + lean * 0.35;
  buf.line(chestX - 12, plateTop + 3, chestX + 11, plateTop + 3, C.tinta, 1);
  buf.line(chestX - 9, plateMid + 5, chestX + 8, plateMid + 5, C.tinta, 1);
  buf.line(chestX - 11, plateTop + 4, chestX + 2, plateTop + 5, C.b4, 1);
  buf.line(chestX - 12, plateTop + 5, chestX - 5, plateMid + 4, C.b3, 1);
  buf.line(chestX + 2, plateTop + 4, chestX + 11, plateTop + 5, C.b2, 1);
  buf.line(chestX + 2, plateTop + 4, chestX + 1, plateMid + 9, C.tinta, 1);

  // Gorget (gola blindada alta com bronze antigo)
  buf.poly([
    [cx - 9 + lean * 0.45, cy - 12],
    [cx + 9 + lean * 0.45, cy - 12],
    [cx + 11 + lean * 0.4, cy - 8],
    [cx - 10 + lean * 0.4, cy - 8],
  ], C.b0);
  buf.line(cx - 9 + lean * 0.45, cy - 12, cx + 9 + lean * 0.45, cy - 12, C.br2, 1);
  buf.line(cx - 10 + lean * 0.4, cy - 9, cx + 10 + lean * 0.4, cy - 9, C.br1, 1);
  buf.rect(Math.round(cx - 5 + lean * 0.4), Math.round(cy - 11), Math.round(cx - 3 + lean * 0.4), Math.round(cy - 9), C.br2);
  buf.rect(Math.round(cx + 4 + lean * 0.4), Math.round(cy - 11), Math.round(cx + 6 + lean * 0.4), Math.round(cy - 9), C.br2);

  // Boldric diagonal de bronze
  buf.line(cx - 9 + lean * 0.3, cy - 6, cx + 6 + lean * 0.15, cy + 8, C.br0, 2);
  buf.line(cx - 9 + lean * 0.3, cy - 6, cx + 6 + lean * 0.15, cy + 8, C.br1, 1);

  // Fissuras de magma pulsante no peitoral
  const hot = pulse > 0.55;
  const fCore = hot ? C.f3 : C.f2;
  const fMid = hot ? C.f2 : C.f1;
  const fx = chestX + 1;
  const fy = plateMid - 1;
  const cracks = [
    [[fx - 1, fy - 4], [fx + 1, fy - 1], [fx - 1, fy + 2], [fx + 1, fy + 5], [fx, fy + 7]],
    [[fx + 1, fy - 1], [fx + 5, fy - 3], [fx + 8, fy - 1]],
    [[fx - 1, fy + 2], [fx - 5, fy + 1], [fx - 8, fy + 3]],
    [[fx + 1, fy - 1], [fx + 5, fy + 2], [fx + 7, fy + 4]],
    [[fx - 1, fy - 4], [fx - 4, fy - 6]],
  ];
  for (const cr of cracks) {
    for (let i = 0; i < cr.length - 1; i++) buf.line(cr[i][0], cr[i][1], cr[i + 1][0], cr[i + 1][1], C.f0, 2);
  }
  for (const cr of cracks) {
    for (let i = 0; i < cr.length - 1; i++) buf.line(cr[i][0], cr[i][1], cr[i + 1][0], cr[i + 1][1], i === 0 ? fMid : C.f1, 1);
  }
  buf.rect(Math.round(fx) - 1, Math.round(fy) - 2, Math.round(fx) + 2, Math.round(fy), fMid);
  buf.rect(Math.round(fx), Math.round(fy) - 2, Math.round(fx) + 2, Math.round(fy), C.f3);

  // FENDAS DE VENTILAÇÃO NO PEITORAL (abrem na carga soltando brasa branca #fff6e0 e vapor!)
  const vxL = Math.round(chestX - 10);
  const vxR = Math.round(chestX + 6);
  const vyTop = Math.round(plateTop + 6);
  const ventOpen = chestVent > 0.25;
  // Escudo/moldura das 2 grelhas laterais
  buf.rect(vxL - 1, vyTop, vxL + 4, vyTop + 5, C.tinta);
  buf.rect(vxR - 1, vyTop, vxR + 4, vyTop + 5, C.tinta);
  if (ventOpen) {
    const vCol = chestVent > 0.7 ? C.f3 : C.f2;
    const vEdge = chestVent > 0.7 ? C.f2 : C.f1;
    // Fendas escancaradas em brasa branca!
    buf.rect(vxL, vyTop + 1, vxL + 3, vyTop + 4, vEdge);
    buf.rect(vxL, vyTop + 1, vxL + 2, vyTop + 3, vCol);
    buf.rect(vxR, vyTop + 1, vxR + 3, vyTop + 4, vEdge);
    buf.rect(vxR + 1, vyTop + 1, vxR + 3, vyTop + 3, vCol);
    // Abas abertas em metal iluminado
    buf.line(vxL - 2, vyTop, vxL + 3, vyTop - 1, C.b4, 1);
    buf.line(vxR - 1, vyTop - 1, vxR + 4, vyTop, C.b4, 1);
  } else {
    // Grelhas fechadas com leve brasa interna
    buf.rect(vxL, vyTop + 1, vxL + 3, vyTop + 2, C.bd);
    buf.rect(vxL, vyTop + 3, vxL + 3, vyTop + 4, C.f0);
    buf.rect(vxR, vyTop + 1, vxR + 3, vyTop + 2, C.bd);
    buf.rect(vxR, vyTop + 3, vxR + 3, vyTop + 4, C.f0);
    buf.line(vxL - 1, vyTop, vxL + 4, vyTop, C.br1, 1);
    buf.line(vxR - 1, vyTop, vxR + 4, vyTop, C.br1, 1);
  }

  buf.rect(Math.round(shR[0]) - 2, Math.round(shR[1]) + 5, Math.round(shR[0]), Math.round(shR[1]) + 7, C.br2);
  buf.rect(Math.round(wR[0]) - 1, Math.round(wR[1]) - 3, Math.round(wR[0]) + 1, Math.round(wR[1]) - 2, C.br2);
  buf.rect(Math.round(wL[0]), Math.round(wL[1]) - 3, Math.round(wL[0]) + 2, Math.round(wL[1]) - 2, C.br1);
};

// Grande elmo escuro + fenda ardente + COROA REAL DE OURO 5 PONTAS (destacada na frente das chamas!)
const drawHeadAndCrown = (buf, hx, hy, tilt = 0, flamePulse = 0) => {
  const cx = Math.round(hx);
  const cy = Math.round(hy);

  drawSolid(buf, [
    P.ell(cx, cy, 8.0, 8.0),
    P.cap(cx - 2, cy + 1.5, cx + 3, cy + 3, 5.8, 4.8),
  ], RAMP_BASALTO, { k: 0.55, ambient: 0.2 });

  // Viseira angular com grades de respiração
  buf.poly([
    [cx - 4, cy + 1], [cx + 8, cy + 1],
    [cx + 7, cy + 6], [cx + 2, cy + 7], [cx - 4, cy + 5],
  ], C.b0);
  buf.poly([
    [cx - 3, cy + 2], [cx + 7, cy + 2],
    [cx + 6, cy + 5], [cx + 2, cy + 6], [cx - 3, cy + 4],
  ], C.b1);
  buf.line(cx - 3, cy + 2, cx + 7, cy + 2, C.b3, 1);
  buf.pset(cx + 1, cy + 4, C.tinta);
  buf.pset(cx + 1, cy + 5, C.tinta);
  buf.pset(cx + 4, cy + 4, C.tinta);
  buf.pset(cx + 4, cy + 5, C.tinta);

  // Fenda ardente (em bd, nunca #1f1626!)
  buf.rect(cx - 3, cy - 2, cx + 8, cy + 2, C.bd);
  buf.line(cx - 3, cy - 2, cx + 8, cy - 2, C.tinta, 1);
  buf.line(cx - 2, cy + 2, cx + 8, cy + 2, C.br1, 1);

  const eyeCore = flamePulse > 0.5 ? C.f3 : C.f2;
  // Olhos ardentes em clusters 2x1 sólidos (nunca speckle, leitura máxima em 1x!)
  buf.pset(cx + 1, cy - 1, C.f2);
  buf.pset(cx + 2, cy - 1, C.f2);
  buf.pset(cx + 1, cy, eyeCore);
  buf.pset(cx + 2, cy, eyeCore);
  buf.pset(cx + 5, cy - 1, C.f2);
  buf.pset(cx + 6, cy - 1, C.f2);
  buf.pset(cx + 5, cy, eyeCore);
  buf.pset(cx + 6, cy, eyeCore);

  buf.line(cx - 6, cy + 2, cx - 4, cy + 5, C.br1, 1);
  buf.pset(cx - 5, cy - 1, C.b2);

  // COROA REAL DE OURO 5 PONTAS (desenhada em camada separada para contorno fino em tinta separando das chamas!)
  const ct = Math.cos(tilt);
  const st = Math.sin(tilt);
  const cr = (dx, dy) => [Math.round(cx + dx * ct - dy * st), Math.round(cy - 5 + dx * st + dy * ct)];

  // Aro curvo real
  buf.poly([cr(-9, 1), cr(9, 1), cr(10, -2), cr(-10, -2)], C.g0);
  buf.line(...cr(-9, 2), ...cr(9, 2), C.tinta, 1);
  buf.line(...cr(-9, -1), ...cr(8, -1), C.g1, 2);
  buf.line(...cr(-9, -1.5), ...cr(5, -1.5), C.g2, 1);

  // 5 pontas nítidas e altas (central majestosa!)
  const spikes = [
    { x0: -10, x1: -7, tipX: -12, tipY: -9, bright: 1 },
    { x0: -6, x1: -2, tipX: -5, tipY: -12, bright: 2 },
    { x0: -2, x1: 3, tipX: 0.5, tipY: -15, bright: 3 },
    { x0: 3, x1: 7, tipX: 6, tipY: -12, bright: 2 },
    { x0: 7, x1: 10, tipX: 11, tipY: -9, bright: 1 },
  ];
  for (const s of spikes) {
    const pL = cr(s.x0, -2);
    const pR = cr(s.x1, -2);
    const pT = cr(s.tipX, s.tipY);
    const pM = cr((s.x0 + s.x1) * 0.5, -2);
    buf.poly([pL, pR, pT], C.g0);
    buf.poly([pL, pM, pT], s.bright >= 2 ? C.g2 : C.g1);
    buf.line(pL[0], pL[1], pT[0], pT[1], s.bright === 3 ? C.g3 : C.g2, 1);
    buf.pset(pT[0], pT[1], C.g3);
    buf.line(pM[0], pM[1], pT[0], pT[1], C.g1, 1);
  }
  const gem = cr(1, -1);
  buf.pset(gem[0], gem[1], C.f1);
  buf.pset(gem[0], gem[1] - 1, C.f3);
  buf.pset(gem[0] - 1, gem[1], C.f0);
  buf.pset(gem[0] + 1, gem[1], C.f0);
  buf.pset(...cr(-5, -1), C.f2);
  buf.pset(...cr(6, -1), C.f1);
};

// Espadão colossal de cinza e brasa (~52-55 px) — suporta estado normal, magma líquido (q11-14) e ferro rubro esfriando (q15)!
const drawGreatsword = (buf, gx, gy, angle, length = 55, heat = 0.65, opts = {}) => {
  const { molten = 0, cooling = false } = opts;
  const ca = Math.cos(angle);
  const sa = Math.sin(angle);
  const nx = -sa;
  const ny = ca;
  const pt = (u, v) => [gx + ca * u + nx * v, gy + sa * u + ny * v];

  drawSolid(buf, [P.ell(...pt(-10, 0), 2.8, 2.8)], RAMP_BRONZE, { k: 0.4 });
  buf.rect(Math.round(pt(-11, -1)[0]), Math.round(pt(-11, -1)[1]), Math.round(pt(-11, -1)[0]) + 2, Math.round(pt(-11, -1)[1]) + 1, C.g3);
  drawThickLine(buf, ...pt(-8, 0), ...pt(2, 0), 1.5, C.m0);
  for (let u = -7; u <= 0; u += 3) buf.line(...pt(u, -1.5), ...pt(u + 1, 1.5), C.br1, 1);

  const bladeLen = length - 11;
  const shoulder = 4;
  const tipStart = bladeLen - 9;

  if (molten > 0.4) {
    // Lâmina derretendo em MAGMA LÍQUIDO branco-dourado!
    const outerCol = molten > 0.8 ? C.f1 : C.f0;
    const midCol = molten > 0.8 ? C.f2 : C.f1;
    buf.poly([
      pt(shoulder, -4.8), pt(tipStart, -3.9), pt(bladeLen, 0), pt(tipStart, 3.9), pt(shoulder, 4.8),
    ], C.f0);
    buf.poly([
      pt(shoulder + 1, -3.7), pt(tipStart, -2.9), pt(bladeLen - 1, 0), pt(tipStart, 2.9), pt(shoulder + 1, 3.7),
    ], outerCol);
    buf.poly([
      pt(shoulder + 2, -2.6), pt(tipStart - 1, -2.0), pt(bladeLen - 2, 0), pt(tipStart - 1, 2.0), pt(shoulder + 2, 2.6),
    ], midCol);
    drawThickLine(buf, ...pt(shoulder + 2, 0), ...pt(bladeLen - 3, 0), molten > 0.8 ? 1.5 : 1.0, C.f3);
    if (molten > 0.8) {
      buf.line(...pt(shoulder + 2, -4.4), ...pt(tipStart, -3.5), C.f2, 1);
      buf.line(...pt(tipStart, -3.5), ...pt(bladeLen, 0), C.f3, 1);
    }
  } else if (cooling) {
    // Ferro rubro esfriando (q15): corpo basalto escuro + veios rubros apagando!
    buf.poly([
      pt(shoulder, -4.3), pt(tipStart, -3.5), pt(bladeLen, 0), pt(tipStart, 3.5), pt(shoulder, 4.3),
    ], C.b0);
    buf.poly([pt(shoulder, -4.3), pt(tipStart, -3.5), pt(bladeLen, 0), pt(shoulder, 0)], C.b1);
    buf.line(...pt(shoulder, -4.1), ...pt(tipStart, -3.3), C.b2, 1);
    buf.line(...pt(tipStart, -3.3), ...pt(bladeLen, 0), C.f0, 1);
    const fullerEnd = bladeLen - 6;
    drawThickLine(buf, ...pt(shoulder + 2, 0), ...pt(fullerEnd, 0), 1.25, C.f0);
    drawThickLine(buf, ...pt(shoulder + 3, 0), ...pt(fullerEnd - 10, 0), 0.65, C.f1);
  } else {
    // Padrão aprovado: basalto afiado + sulco central incandescente
    buf.poly([
      pt(shoulder, -4.3), pt(tipStart, -3.5), pt(bladeLen, 0), pt(tipStart, 3.5), pt(shoulder, 4.3),
    ], C.b0);
    buf.poly([pt(shoulder, -4.3), pt(tipStart, -3.5), pt(bladeLen, 0), pt(shoulder, 0)], C.b2);
    buf.line(...pt(shoulder, -4.1), ...pt(tipStart, -3.3), C.b4, 1);
    buf.line(...pt(tipStart, -3.3), ...pt(bladeLen, 0), C.f3, 1);
    buf.poly([pt(shoulder, 0), pt(bladeLen, 0), pt(tipStart, 3.5), pt(shoulder, 4.3)], C.b1);
    buf.line(...pt(shoulder, 4.1), ...pt(tipStart, 3.3), C.b0, 1);
    buf.line(...pt(tipStart, 3.3), ...pt(bladeLen, 0), C.b2, 1);

    const fullerEnd = bladeLen - 6;
    drawThickLine(buf, ...pt(shoulder + 2, 0), ...pt(fullerEnd, 0), 1.35, C.f0);
    drawThickLine(buf, ...pt(shoulder + 2, 0), ...pt(fullerEnd - 2, 0), 0.75, C.f1);
    drawThickLine(buf, ...pt(shoulder + 3, 0), ...pt(fullerEnd - 7, 0), 0.5, heat > 0.75 ? C.f3 : C.f2);
    if (heat > 0.88) drawThickLine(buf, ...pt(shoulder + 2, 0), ...pt(fullerEnd - 2, 0), 0.6, C.f3);

    for (let u = shoulder + 10; u < fullerEnd - 5; u += 10) {
      buf.line(...pt(u, 0), ...pt(u + 2, -2.5), heat > 0.7 ? C.f2 : C.f1, 1);
      buf.line(...pt(u, 0), ...pt(u + 2, 2.5), C.f0, 1);
    }
  }

  // Guarda-cruzada chifruda em bronze antigo
  buf.poly([
    pt(2, -9.5), pt(5.5, -10.5), pt(6.5, -6), pt(5.5, 0),
    pt(6.5, 6), pt(5.5, 10.5), pt(2, 9.5), pt(2.5, 0),
  ], C.br0);
  buf.poly([pt(2.5, -9), pt(5, -9.5), pt(5.5, -1), pt(2.5, -1)], C.br1);
  buf.line(...pt(2.5, -9), ...pt(5.5, -10), C.br2, 1);
  buf.line(...pt(5.5, -10), ...pt(5.5, 10), C.br2, 1);
  buf.line(...pt(2.5, -9), ...pt(2.5, 9), C.tinta, 1);
  buf.rect(Math.round(pt(4, -1)[0]), Math.round(pt(4, -1)[1]), Math.round(pt(4, -1)[0]) + 2, Math.round(pt(4, -1)[1]) + 2, C.f1);
  buf.pset(...pt(4.2, 0), C.f3);
};

// Braço dianteiro (direito) + ombreira monumental em 2 camadas
const drawFrontArmAndPauldron = (buf, sx, sy, hx, hy, pTilt = 0, elbowDir = -1) => {
  const elbow = P.ik(sx, sy, hx, hy, 12.0, 12.0, elbowDir);
  drawSolid(buf, [
    P.cap(sx, sy, elbow[0], elbow[1], 5.0, 4.4),
    P.cap(elbow[0], elbow[1], hx, hy, 4.7, 4.2),
  ], RAMP_BASALTO, { k: 0.65, ambient: 0.24 });
  buf.line(elbow[0] - 3, elbow[1] - 2, elbow[0] + 3, elbow[1] + 2, C.tinta, 1);
  buf.line(elbow[0] - 2, elbow[1] - 2, elbow[0] + 2, elbow[1] - 2, C.br2, 1);

  drawSolid(buf, [P.ell(hx, hy, 4.0, 3.7)], RAMP_BASALTO, { k: 0.45, ambient: 0.25 });
  buf.line(hx - 3, hy - 2, hx + 2, hy - 2, C.b3, 1);
  buf.pset(hx + 2, hy, C.br2);
  buf.pset(hx + 2, hy + 1, C.br1);
  buf.pset(hx - 1, hy + 2, C.tinta);

  const px = Math.round(sx - 2);
  const py = Math.round(sy - 3 + pTilt * 2);
  drawSolid(buf, [P.ell(px - 1, py + 4, 8.8, 5.0, -0.2)], RAMP_BASALTO, { k: 0.55, ambient: 0.2 });
  buf.line(px - 9, py + 6, px + 6, py + 8, C.br1, 1);
  buf.line(px - 8, py + 1, px + 6, py + 2, C.tinta, 1);

  drawSolid(buf, [P.ell(px, py - 1, 10.2, 6.4, -0.22)], RAMP_BASALTO, { k: 0.6, ambient: 0.26 });
  buf.line(px - 9, py + 2, px + 8, py + 3, C.br1, 1);
  buf.line(px - 9, py + 3, px + 8, py + 4, C.br0, 1);
  // Reflexos metálicos nítidos na crista da ombreira (b3 + glint b4!)
  buf.line(px - 7, py - 6, px + 5, py - 5, C.b3, 2);
  buf.line(px - 6, py - 6, px + 2, py - 5, C.b4, 1);
  buf.poly([[px - 8, py - 4], [px - 12, py - 8], [px - 5, py - 7]], C.b2);
  buf.line(px - 12, py - 8, px - 8, py - 4, C.b4, 1);
  buf.rect(px - 12, py - 8, px - 10, py - 6, C.br2);
  buf.poly([[px - 3, py - 7], [px - 4, py - 11], [px + 1, py - 7]], C.b1);
  buf.line(px - 4, py - 11, px - 2, py - 8, C.br2, 1);
  buf.rect(px - 6, py + 1, px - 4, py + 2, C.br2);
  buf.rect(px - 1, py + 2, px + 1, py + 3, C.br2);
  buf.rect(px + 4, py + 1, px + 6, py + 2, C.br2);
  buf.line(px - 7, py + 4, px + 6, py + 5, C.tinta, 1);
};

// Aura de línguas de fogo atrás da coroa — compacta em q0..q3 (q0.h in [76..86]!) e crescendo em q11..q14!
const drawCrownFlameAura = (buf, hx, hy, intensity, phase) => {
  const baseY = hy - 7;
  // Escala enxuta em idle para que topo total (outline) fique em y~19..23 (altura 82..86px!)
  const hScale = 0.56 + intensity * 0.95;
  const minY = intensity > 0.3 ? 6 : 21; // idle fica abaixo de y=21 -> q0.h <= 84px!
  const tongues = [
    { ox: -10, dx: -6, dy: -11 * hScale, w: 2.9, c: 2.0, p: 0.2 },
    { ox: -5, dx: -3, dy: -14 * hScale, w: 3.4, c: 1.5, p: 1.5 },
    { ox: 0, dx: 0.5, dy: -16.5 * hScale, w: 3.8, c: 1.4, p: 2.8 },
    { ox: 5, dx: 3, dy: -13.5 * hScale, w: 3.3, c: -1.6, p: 4.0 },
    { ox: 10, dx: 6, dy: -10 * hScale, w: 2.7, c: -1.8, p: 5.1 },
  ];
  for (const t of tongues) {
    const wobX = Math.sin(phase + t.p) * (1.8 + intensity * 1.6);
    const wobY = Math.cos(phase * 1.2 + t.p) * (1.2 + intensity * 1.5);
    const ty = Math.max(minY, baseY + t.dy + wobY);
    drawFlameTongue(
      buf, hx + t.ox, baseY, hx + t.ox + t.dx + wobX, ty,
      t.w, t.c, phase + t.p, RAMP_FOGO, 0.8 + intensity * 0.28,
      true // base mais escura (f0/f1) para destacar a coroa dourada!
    );
  }
  // Fagulhas laterais e ascendentes (em idle mantidas abaixo da coroa/chama principal!)
  const sparks = intensity > 0.35
    ? [[-14, -18, 1], [-5, -24, 2], [5, -23, 1], [14, -17, 0], [0, -28, 0]]
    : [[-15, -4, 1], [15, -5, 1], [-12, -10, 0], [13, -11, 0]];
  for (let i = 0; i < sparks.length; i++) {
    const [sx, sy, sz] = sparks[i];
    const py = Math.max(minY, baseY + sy - (Math.sin(phase + i * 1.7) * 2.5));
    const px = hx + sx + Math.cos(phase + i * 1.9) * 2.5;
    drawEmber(buf, px, py, sz, i % 2 === 0);
  }
};

// Fagulhas e cinzas no arraste do espadão no chão (q4..q9 e raspagem q10!)
const drawDragSparks = (buf, tx, ty, intensity = 0.6, phase = 0) => {
  const gy = Math.min(Y_FOOT, Math.round(ty));
  const gx = Math.max(8, Math.round(tx));
  // Rastro horizontal quente no solo atrás da ponta
  const len = Math.round(7 + intensity * 14);
  const sx0 = Math.max(6, gx - 2);
  const sx1 = Math.min(gx + len, 62);
  buf.line(sx0, gy, sx1, gy, C.f0, 2);
  buf.line(sx0, gy, Math.min(sx1, sx0 + Math.round(len * 0.7)), gy, C.f1, 1);
  if (intensity >= 0.75) {
    buf.rect(sx0, gy - 1, Math.min(sx0 + 6, sx1), gy + 1, C.f2);
    buf.rect(sx0, gy - 1, Math.min(sx0 + 3, sx1), gy, C.f3);
  }
  // Cinzas escuras + línguas curtas de faísca nos apoios pesados (q5, q8, q10)
  if (intensity >= 0.75) {
    const ox = Math.sin(phase) * 2;
    buf.rect(Math.max(6, gx - 5 + Math.round(ox)), gy - 4, gx + 1, gy - 1, C.b0);
    buf.rect(Math.max(6, gx - 4 + Math.round(ox)), gy - 5, gx, gy - 2, C.b1);
    buf.rect(Math.min(120, gx + 7), gy - 3, Math.min(122, gx + 12), gy - 1, C.b0);
    drawEmber(buf, Math.max(7, gx - 4), gy - 7, 1, true);
    drawEmber(buf, Math.min(120, gx + 6), gy - 8, 2, true);
    drawEmber(buf, Math.min(120, gx + 13), gy - 5, 1, false);
  } else {
    drawEmber(buf, Math.min(120, gx + 4), gy - 5, 1, phase > 1);
  }
};

// Plumas orgânicas curvas de vapor/brasa branca saindo das fendas de ventilação do peitoral (q11..q14, vapor frio em q15)
const drawChestVentPlume = (buf, cx, cy, lean, vent, cooling = false) => {
  if (vent <= 0.25) return;
  const chestX = cx + 2 + lean * 0.35;
  const vxL = Math.round(chestX - 10);
  const vxR = Math.round(chestX + 7);
  const vy = Math.round(cy - 3);
  if (cooling) {
    drawFlameTongue(buf, vxL, vy - 1, vxL - 6, vy - 10, 2.2, -1.8, 0.8, [C.b0, C.b1, C.b2, C.b3], 0.8, false);
    drawFlameTongue(buf, vxR + 2, vy - 1, vxR + 8, vy - 9, 2.0, 1.6, 2.1, [C.b0, C.b1, C.b2, C.b3], 0.75, false);
    return;
  }
  const h = 6 + vent * 9;
  const w = 1.9 + vent * 1.1;
  drawFlameTongue(buf, vxL, vy, vxL - 5 - vent * 4, vy - h, w, -2.5, 1.2, RAMP_FOGO, 0.9, false);
  drawFlameTongue(buf, vxR + 2, vy, vxR + 6 + vent * 4, vy - h * 0.9, w, 2.4, 2.7, RAMP_FOGO, 0.88, false);
  buf.rect(vxL - 2, vy - 2, vxL + 2, vy + 1, C.f3);
  buf.rect(vxR, vy - 2, vxR + 4, vy + 1, C.f3);
  if (vent > 0.8) {
    drawEmber(buf, vxL - 9, vy - h - 1, 1, true);
    drawEmber(buf, vxR + 10, vy - h, 1, true);
  }
};

// Brasas e arcos curvos sendo PUXADOS PARA DENTRO da lâmina rente ao chão atrás do Guardião (q11/q12)
const drawPullInEmbers = (buf, tx, ty, bx, by, strength = 1.0) => {
  const mx = (tx + bx) * 0.5;
  const my = (ty + by) * 0.5;
  const gy = Math.min(Y_FOOT, Math.round(ty));
  buf.rect(Math.max(8, Math.round(tx) - 3), gy - 2, Math.min(58, Math.round(bx) + 4), gy + 1, C.f0);
  buf.rect(Math.max(9, Math.round(tx)), gy - 1, Math.min(52, Math.round(mx) + 8), gy + 1, C.f1);
  buf.rect(Math.max(11, Math.round(tx) + 2), gy - 1, Math.min(44, Math.round(mx) + 2), gy, C.f2);

  const arcs = [
    { p0: [Math.max(8, tx - 3), Math.max(54, ty - 28)], p1: [Math.max(8, tx + 2), ty - 10], p2: [tx + 8, ty - 2], c: C.f2 },
    { p0: [Math.max(9, mx - 18), Math.max(60, my - 24)], p1: [mx - 6, my - 16], p2: [mx + 1, my - 1], c: C.f1 },
    { p0: [Math.max(10, mx - 4), Math.max(52, my - 26)], p1: [mx + 6, my - 12], p2: [mx + 4, my - 2], c: C.f3 },
  ];
  const n = strength >= 0.9 ? arcs.length : 2;
  for (let i = 0; i < n; i++) {
    const a = arcs[i];
    for (let s = 0; s <= 18; s++) {
      const t = s / 18;
      const u = 1 - t;
      const x = u * u * a.p0[0] + 2 * u * t * a.p1[0] + t * t * a.p2[0];
      const y = u * u * a.p0[1] + 2 * u * t * a.p1[1] + t * t * a.p2[1];
      const rad = 0.6 + t * 0.9;
      const col = t > 0.7 ? C.f3 : t > 0.35 ? a.c : C.f0;
      const ir = Math.ceil(rad);
      for (let oy = -ir; oy <= ir; oy++) for (let ox = -ir; ox <= ir; ox++) {
        if (ox * ox + oy * oy <= rad * rad + 0.1) buf.pset(x + ox, y + oy, col);
      }
    }
    drawEmber(buf, a.p0[0], a.p0[1], i === 0 ? 2 : 1, i !== 1);
  }
};

// UPPERCUT VULCÂNICO EM "S" LARGO E FEROZ (q13): rasga de BAIXO (y=103) PARA CIMA (y=10) c/ ponta afiada e línguas de fogo!
const drawVolcanicUppercutSmear = (buf) => {
  const bez = (t, p0, p1, p2, p3) => {
    const u = 1 - t;
    return [
      u * u * u * p0[0] + 3 * u * u * t * p1[0] + 3 * u * t * t * p2[0] + t * t * t * p3[0],
      u * u * u * p0[1] + 3 * u * u * t * p1[1] + 3 * u * t * t * p2[1] + t * t * t * p3[1],
    ];
  };
  const p0 = [20, 101];
  const p1 = [72, 102];
  const p2 = [120, 62];
  const p3 = [104, 10];

  const steps = 72;
  const layers = [
    { scale: 1.0, c: C.f0, t0: 0.0, t1: 1.0 },
    { scale: 0.72, c: C.f1, t0: 0.06, t1: 0.99 },
    { scale: 0.46, c: C.f2, t0: 0.16, t1: 0.98 },
    { scale: 0.24, c: C.f3, t0: 0.28, t1: 0.96 },
  ];
  for (const L of layers) {
    for (let i = 0; i <= steps; i++) {
      const t = L.t0 + (i / steps) * (L.t1 - L.t0);
      const [cx, cy] = bez(t, p0, p1, p2, p3);
      const envelope = Math.sin(Math.pow(t, 0.8) * Math.PI);
      const flare = Math.pow(t, 1.3) * (1 - t) * 4.2;
      const widthBase = 1.4 + envelope * 7.8 + flare * 5.2;
      const rad = Math.max(0.65, widthBase * L.scale);
      const ir = Math.ceil(rad);
      for (let oy = -ir; oy <= ir; oy++) {
        for (let ox = -ir; ox <= ir; ox++) {
          if (ox * ox + oy * oy <= rad * rad + 0.1) {
            const px = Math.round(cx + ox);
            const py = Math.round(cy + oy);
            if (px >= 5 && px <= W - 6 && py >= 6 && py <= Y_FOOT) buf.pset(px, py, L.c);
          }
        }
      }
    }
  }
  drawFlameTongue(buf, 88, 86, 108, 76, 3.6, -2.0, 0.7, RAMP_FOGO, 0.85, false);
  drawFlameTongue(buf, 104, 68, 120, 56, 4.0, -2.2, 2.0, RAMP_FOGO, 0.9, false);
  drawFlameTongue(buf, 106, 42, 118, 28, 3.4, 2.0, 3.4, RAMP_FOGO, 0.85, false);

  buf.rect(18, Y_FOOT - 2, 74, Y_FOOT + 1, C.f0);
  buf.rect(26, Y_FOOT - 1, 66, Y_FOOT + 1, C.f1);
  buf.rect(38, Y_FOOT - 1, 56, Y_FOOT, C.f2);
  drawEmber(buf, 116, 46, 2, true);
  drawEmber(buf, 113, 21, 2, true);
  drawEmber(buf, 96, 12, 2, true);
  drawEmber(buf, 58, 92, 2, true);
  drawEmber(buf, 34, 96, 1, false);
};

// GÊISER / COLUNA VULCÂNICA FEROZ E ASSIMÉTRICA + BLOCOS DE BASALTO EM BRASA (q14: x=72..123, y=16..104!)
const drawVolcanicGeyser = (buf, stage = 1) => {
  const gy = Y_FOOT;
  if (stage === 1) {
    // 1. Cratera/fenda incandescente rasgada no solo (x=72..122)
    buf.poly([
      [72, gy], [79, gy - 8], [90, gy - 5], [100, gy - 12], [111, gy - 7], [122, gy],
    ], C.f0);
    buf.poly([
      [77, gy], [86, gy - 6], [99, gy - 9], [111, gy - 5], [119, gy],
    ], C.f1);
    buf.rect(84, gy - 3, 114, gy + 1, C.f2);
    buf.rect(91, gy - 2, 108, gy, C.f3);

    // 2. Pluma vulcânica SERRILHADA em jatos diagonais explosivos (zero cogumelo liso!)
    drawFlameTongue(buf, 94, gy - 3, 81, 44, 6.2, -5.5, 0.9, RAMP_FOGO, 1.0, false);
    drawFlameTongue(buf, 104, gy - 3, 121, 38, 6.5, 4.8, 2.3, RAMP_FOGO, 1.05, false);
    drawFlameTongue(buf, 99, gy - 4, 101, 17, 11.2, 4.2, 1.5, RAMP_FOGO, 1.15, false);
    drawFlameTongue(buf, 96, 48, 86, 20, 5.6, -4.0, 2.9, RAMP_FOGO, 0.95, false);
    drawFlameTongue(buf, 102, 44, 116, 18, 5.8, 3.6, 4.1, RAMP_FOGO, 0.95, false);

    // Veio sinuoso de magma branco-ouro rasgando da fenda ao ápice
    buf.poly([
      [92, gy - 2], [107, gy - 2], [105, 76], [108, 56], [102, 34], [99, 20], [95, 36], [93, 58], [94, 78],
    ], C.f2);
    buf.poly([
      [96, gy - 2], [103, gy - 2], [102, 66], [100, 42], [97, 68],
    ], C.f3);

    // Volutas de cinza/fumaça vulcânica escura flanqueando a explosão
    buf.poly([[82, 30], [87, 23], [92, 26], [89, 34], [83, 35]], C.b0);
    buf.poly([[111, 28], [118, 22], [122, 29], [118, 35], [111, 33]], C.b0);
    buf.line(83, 28, 87, 24, C.b1, 1);
    buf.line(112, 27, 117, 23, C.b1, 1);

    // 3. Blocos angulares de basalto vulcânico arremessados com face inferior em brasa!
    const shards = [
      [[75, 42], [81, 39], [84, 45], [79, 48], [74, 45]],
      [[114, 44], [121, 41], [122, 49], [116, 51]],
      [[76, 68], [82, 65], [84, 71], [78, 73]],
      [[114, 66], [121, 63], [122, 70], [117, 72]],
      [[94, 15], [99, 13], [102, 18], [96, 20]],
    ];
    for (const sh of shards) {
      buf.poly(sh, C.b0);
      buf.line(sh[0][0], sh[0][1], sh[1][0], sh[1][1], C.b3, 1);
      buf.line(sh[1][0], sh[1][1], sh[2][0], sh[2][1], C.b2, 1);
      buf.line(sh[2][0], sh[2][1], sh[3][0], sh[3][1], C.f2, 2);
      if (sh[4]) buf.line(sh[3][0], sh[3][1], sh[4][0], sh[4][1], C.f1, 1);
    }

    drawEmber(buf, 83, 16, 2, true);
    drawEmber(buf, 114, 15, 2, true);
    drawEmber(buf, 121, 56, 2, true);
    drawEmber(buf, 75, 56, 1, true);
  } else {
    buf.rect(78, gy - 2, 112, gy + 1, C.f0);
    buf.rect(86, gy - 1, 104, gy + 1, C.f1);
    buf.rect(92, gy - 1, 98, gy, C.f2);
    drawEmber(buf, 86, gy - 8, 1, false);
    drawEmber(buf, 103, gy - 11, 1, true);
  }
};

// Volutas SUTILMENTE AFUNILADAS de fumaça escura (#3d3347 / #594d66) subindo do espadão esfriando (q15!)
const drawCoolingSmoke = (buf, gx, gy, angle, length = 53) => {
  const ca = Math.cos(angle);
  const sa = Math.sin(angle);
  const baseX = gx + ca * 26;
  const baseY = gy + sa * 26 - 3;
  const steps = 26;
  for (let i = 0; i <= steps; i++) {
    const t = i / steps;
    const x = baseX + Math.sin(t * Math.PI * 2.2) * (3.5 + t * 2.5) + t * 3;
    const y = Math.max(15, baseY - t * 38);
    // Afina na saída da lâmina, alarga suave e dissolve no topo (sem tubo grosso!)
    const r = (1.3 + Math.sin(t * Math.PI * 0.85) * 3.2) * (1 - Math.max(0, t - 0.72) * 1.4);
    const ir = Math.ceil(r);
    for (let oy = -ir; oy <= ir; oy++) for (let ox = -ir; ox <= ir; ox++) {
      if (ox * ox + oy * oy <= r * r) {
        const px = Math.round(x + ox), py = Math.round(y + oy);
        if (px >= 6 && px <= W - 7 && py >= 10 && py <= Y_FOOT - 2) {
          buf.pset(px, py, (oy < 0 && ox < 0) || t > 0.65 ? C.b1 : C.b0);
        }
      }
    }
  }
  const b2x = gx + ca * 39;
  const b2y = gy + sa * 39 - 3;
  for (let i = 0; i <= 14; i++) {
    const t = i / 14;
    const x = b2x + Math.cos(t * Math.PI * 1.7) * 3.0 + t * 2;
    const y = Math.max(24, b2y - t * 22);
    const r = (1.1 + Math.sin(t * Math.PI) * 1.9);
    const ir = Math.ceil(r);
    for (let oy = -ir; oy <= ir; oy++) for (let ox = -ir; ox <= ir; ox++) {
      if (ox * ox + oy * oy <= r * r) buf.pset(Math.round(x + ox), Math.round(y + oy), oy < 0 ? C.b1 : C.b0);
    }
  }
  drawEmber(buf, baseX + 5, baseY - 12, 0, false);
  drawEmber(buf, b2x - 2, b2y - 16, 1, true);
};

// Tabela de poses dos 17 quadros (q0..3 aprovado; q4..9 MARCHA ARRASTANDO; q10..15 CORTE VULCÂNICO ASCENDENTE!)
const getPose = (q) => {
  const base = {
    bodyX: 59,
    bodyY: 62,
    lean: 0,
    headDX: 2,
    headDY: -19,
    headTilt: 0,
    hipDX: 0,
    hipDY: 12,
    backFootX: 68,
    backFootY: Y_FOOT,
    frontFootX: 50,
    frontFootY: Y_FOOT,
    frontOpen: 0,
    backHandX: 81,
    backHandY: 61,
    broquelTilt: 0.08,
    frontHandX: 52,
    frontHandY: 72,
    elbowDir: -1,
    swordAngle: 0.36,
    swordLen: 55,
    swordLayer: "over_front",
    swordHeat: 0.65,
    swordMolten: 0,
    swordCooling: false,
    capeSway: 0,
    capeFlare: 0,
    capeBillow: 0,
    capeWhipFwd: 0,
    emberPhase: 0,
    magmaPulse: 0.45,
    chestVent: 0,
    flameIntensity: 0.0,
    flamePhase: 0,
    pauldronTilt: 0,
    dragSparks: 0,
    pullEmbers: 0,
    uppercutSmear: false,
    geyser: 0,
    smoke: false,
    hitSparks: false,
  };

  if (q <= 3) {
    const bob = [0, 1.0, 1.8, 0.7][q];
    const phase = q * 1.57;
    return {
      ...base,
      bodyY: 62 + bob,
      headDY: -19 + Math.sin(phase) * 0.45,
      frontHandY: 72 + bob,
      backHandY: 61 + bob * 0.9,
      backHandX: 81 + Math.sin(phase) * 0.8,
      swordAngle: 0.35 + Math.sin(phase) * 0.025,
      capeSway: [0, 3, 5, 2][q],
      capeBillow: [0, 1, 0, -1][q],
      emberPhase: q,
      magmaPulse: [0.35, 0.65, 0.9, 0.55][q],
      flamePhase: phase,
      flameIntensity: [0.06, 0.14, 0.2, 0.1][q],
      pauldronTilt: [0, 0.3, 0.6, 0.25][q],
    };
  }

  // MARCHA PESADA ARRASTANDO O ESPADÃO (q4..q9): ponta raspando o chão atrás/ao lado, faíscas/cinzas nos apoios q5 e q8, atraso de 1 quadro na capa!
  if (q >= 4 && q <= 9) {
    const i = q - 4;
    const t = (i / 6) * Math.PI * 2;
    const prevT = (((i + 5) % 6) / 6) * Math.PI * 2;
    const stride = Math.sin(t);
    const liftF = Math.max(0, Math.cos(t));
    const liftB = Math.max(0, -Math.cos(t));
    const bob = Math.abs(Math.sin(t)) * 3.0;
    const isHeavyPlant = q === 5 || q === 8;
    const handX = 50 + stride * 2.2;
    const handY = 75.5 + bob * 0.7;
    const bladeLen = 44;
    const sinA = P.clamp((Y_FOOT - 0.5 - handY) / bladeLen, 0.3, 0.92);
    const dragAngle = Math.PI - Math.asin(sinA);
    return {
      ...base,
      bodyX: 60 + stride * 1.4,
      bodyY: 61.5 + bob,
      lean: 3.0 + (isHeavyPlant ? 1.0 : 0),
      headDX: 4.5,
      headDY: -18.5 + bob * 0.35,
      headTilt: 0.08,
      frontFootX: 50 - stride * 10.5,
      frontFootY: isHeavyPlant ? Y_FOOT : Y_FOOT - liftB * 3.5,
      backFootX: 69 + stride * 10.5,
      backFootY: isHeavyPlant ? Y_FOOT : Y_FOOT - liftF * 3.5,
      frontOpen: Math.abs(stride) * 2.5,
      backHandX: 82 - stride * 3.2,
      backHandY: 61 + bob * 0.65,
      broquelTilt: 0.14 + stride * 0.06,
      frontHandX: handX,
      frontHandY: handY,
      elbowDir: -1,
      swordAngle: dragAngle,
      swordLen: 55,
      swordLayer: "over_front",
      swordHeat: isHeavyPlant ? 0.92 : 0.72,
      capeSway: 9 + Math.sin(prevT + 0.6) * 4.5,
      capeFlare: 0.45 + (Math.sin(prevT) * 0.15),
      capeBillow: Math.cos(prevT) * 1.9,
      emberPhase: i,
      magmaPulse: isHeavyPlant ? 0.85 : 0.52,
      chestVent: 0.0,
      flameIntensity: isHeavyPlant ? 0.28 : 0.16,
      flamePhase: t,
      pauldronTilt: -stride * 0.5,
      dragSparks: isHeavyPlant ? 0.95 : 0.42,
    };
  }

  // ATAQUE EXCLUSIVO (q10..q15): CORTE VULCÂNICO ASCENDENTE DO CHÃO AO CÉU + GÊISER DE MAGMA!
  if (q === 10) {
    return {
      ...base,
      bodyX: 56,
      bodyY: 69,
      lean: -3.5,
      headDX: 2,
      headDY: -18,
      headTilt: -0.04,
      frontFootX: 46,
      backFootX: 69,
      frontOpen: 2.8,
      backHandX: 83,
      backHandY: 65,
      broquelTilt: 0.0,
      frontHandX: 50,
      frontHandY: 84,
      elbowDir: -1,
      swordAngle: 2.66,
      swordLen: 52,
      swordLayer: "over_front",
      swordHeat: 0.85,
      capeSway: 2,
      capeFlare: 0.6,
      capeBillow: -1.4,
      emberPhase: 1,
      magmaPulse: 0.78,
      chestVent: 0.2,
      flameIntensity: 0.38,
      flamePhase: 0.8,
      pauldronTilt: -0.45,
      dragSparks: 1.0,
    };
  }
  if (q === 11) {
    return {
      ...base,
      bodyX: 55,
      bodyY: 71,
      lean: -4.5,
      headDX: 1.5,
      headDY: -18,
      headTilt: -0.07,
      frontFootX: 45,
      backFootX: 70,
      frontOpen: 3.0,
      backHandX: 85,
      backHandY: 66,
      broquelTilt: -0.05,
      frontHandX: 50,
      frontHandY: 86,
      elbowDir: -1,
      swordAngle: 2.72,
      swordLen: 52,
      swordLayer: "over_front",
      swordHeat: 1.0,
      swordMolten: 0.68,
      capeSway: 5,
      capeFlare: 0.85,
      capeBillow: 1.0,
      emberPhase: 2,
      magmaPulse: 0.96,
      chestVent: 0.85,
      flameIntensity: 0.72,
      flamePhase: 2.0,
      pauldronTilt: -0.65,
      pullEmbers: 0.65,
    };
  }
  if (q === 12) {
    return {
      ...base,
      bodyX: 55,
      bodyY: 72,
      lean: -5.5,
      headDX: 1.0,
      headDY: -18.5,
      headTilt: -0.1,
      frontFootX: 44,
      backFootX: 71,
      frontOpen: 3.3,
      backHandX: 87,
      backHandY: 67,
      broquelTilt: -0.08,
      frontHandX: 51,
      frontHandY: 87,
      elbowDir: -1,
      swordAngle: 2.75,
      swordLen: 52,
      swordLayer: "over_front",
      swordHeat: 1.0,
      swordMolten: 1.0,
      capeSway: 9,
      capeFlare: 1.0,
      capeBillow: 1.6,
      emberPhase: 3,
      magmaPulse: 1.0,
      chestVent: 1.0,
      flameIntensity: 1.0,
      flamePhase: 3.2,
      pauldronTilt: -0.75,
      pullEmbers: 1.0,
    };
  }
  if (q === 13) {
    return {
      ...base,
      bodyX: 59,
      bodyY: 57,
      lean: 5.5,
      headDX: 2,
      headDY: -19,
      headTilt: -0.1,
      frontFootX: 46,
      frontFootY: Y_FOOT,
      backFootX: 72,
      backFootY: Y_FOOT - 3,
      frontOpen: 3.4,
      backHandX: 70,
      backHandY: 63,
      broquelTilt: 0.25,
      frontHandX: 79,
      frontHandY: 51,
      elbowDir: 1,
      swordAngle: -0.92,
      swordLen: 50,
      swordLayer: "over_front",
      swordHeat: 1.0,
      swordMolten: 1.0,
      capeSway: 14,
      capeFlare: 1.0,
      capeBillow: 2.0,
      emberPhase: 4,
      magmaPulse: 1.0,
      chestVent: 0.52,
      flameIntensity: 0.9,
      flamePhase: 4.4,
      pauldronTilt: -0.65,
      uppercutSmear: true,
    };
  }
  if (q === 14) {
    return {
      ...base,
      bodyX: 48,
      bodyY: 58,
      lean: 4.5,
      headDX: 1.5,
      headDY: -19,
      headTilt: -0.06,
      frontFootX: 38,
      backFootX: 60,
      frontOpen: 2.8,
      backHandX: 59,
      backHandY: 65,
      broquelTilt: 0.22,
      frontHandX: 64,
      frontHandY: 42,
      elbowDir: 1,
      swordAngle: -0.94,
      swordLen: 46,
      swordLayer: "over_front",
      swordHeat: 1.0,
      swordMolten: 0.85,
      capeSway: 12,
      capeFlare: 0.85,
      capeBillow: 1.5,
      capeWhipFwd: 1.0,
      emberPhase: 5,
      magmaPulse: 0.95,
      chestVent: 0.45,
      flameIntensity: 0.86,
      flamePhase: 5.5,
      pauldronTilt: -0.5,
      geyser: 1,
    };
  }
  if (q === 15) {
    return {
      ...base,
      bodyX: 56,
      bodyY: 65,
      lean: 4.2,
      headDX: 3.5,
      headDY: -17.5,
      headTilt: 0.16,
      frontFootX: 47,
      backFootX: 68,
      frontOpen: 2.0,
      backHandX: 77,
      backHandY: 65,
      broquelTilt: 0.22,
      frontHandX: 61,
      frontHandY: 69,
      elbowDir: -1,
      swordAngle: -0.08,
      swordLen: 53,
      swordLayer: "over_front",
      swordHeat: 0.4,
      swordCooling: true,
      capeSway: 7,
      capeFlare: 0.35,
      capeBillow: 0.4,
      emberPhase: 6,
      magmaPulse: 0.5,
      chestVent: 0.32,
      flameIntensity: 0.24,
      flamePhase: 6.2,
      pauldronTilt: 0.5,
      geyser: 2,
      smoke: true,
    };
  }

  // q16: DANO
  return {
    ...base,
    bodyX: 54,
    bodyY: 61,
    lean: -6.0,
    headDX: -1.5,
    headDY: -19,
    headTilt: -0.24,
    frontFootX: 46,
    frontFootY: Y_FOOT - 1,
    backFootX: 67,
    backFootY: Y_FOOT,
    frontOpen: 2.5,
    backHandX: 77,
    backHandY: 54,
    broquelTilt: -0.35,
    frontHandX: 42,
    frontHandY: 69,
    swordAngle: 0.78,
    swordLen: 50,
    swordLayer: "over_front",
    swordHeat: 0.9,
    capeSway: 12,
    capeFlare: 0.8,
    capeBillow: -2,
    emberPhase: 7,
    magmaPulse: 1.0,
    chestVent: 0.55,
    flameIntensity: 0.52,
    flamePhase: 2.7,
    pauldronTilt: -1.0,
    hitSparks: true,
  };
};

// Renderiza 1 quadro completo 128x128 com sub-camadas e contorno #2a1b33 in-place
const renderFrame = (q) => {
  const p = getPose(q);
  const bx = p.bodyX;
  const by = p.bodyY;
  const hx = bx + p.headDX + p.lean * 0.45;
  const hy = by + p.headDY;
  const hipX = bx + p.hipDX;
  const hipY = by + p.hipDY;
  const bShX = bx + 11 + p.lean * 0.4;
  const bShY = by - 7;
  const fShX = bx - 10 + p.lean * 0.35;
  const fShY = by - 7;

  const bladeLen = p.swordLen - 11;
  const tipX = p.frontHandX + Math.cos(p.swordAngle) * bladeLen;
  const tipY = p.frontHandY + Math.sin(p.swordAngle) * bladeLen;

  const out = newBuf();

  // 1. Aura de fogo atrás da coroa
  const auraFundo = newBuf();
  drawCrownFlameAura(auraFundo, hx, hy, p.flameIntensity, p.flamePhase);
  stampLayer(out, auraFundo);

  // 2. Capa / manto carmesim queimado (se q14 whipFwd, desenha depois das pernas p/ chicotear pela frente!)
  if (p.capeWhipFwd <= 0.5) {
    const capa = newBuf();
    drawCape(capa, bx + p.lean * 0.3, by - 9, p.capeSway, p.capeFlare, p.capeBillow, p.emberPhase, 0);
    stampLayer(out, capa, { crease: true });
  }

  // 3. Fumaça escura atrás do espadão esfriando (q15)
  if (p.smoke) {
    const smk = newBuf();
    drawCoolingSmoke(smk, p.frontHandX, p.frontHandY, p.swordAngle, p.swordLen);
    stampLayer(out, smk);
  }

  // 4. Braço de fundo + broquel partido
  const bracoFundo = newBuf();
  drawBackArm(bracoFundo, bShX, bShY, p.backHandX, p.backHandY);
  stampLayer(out, bracoFundo, { crease: true });

  const broquel = newBuf();
  drawBroquel(broquel, p.backHandX + 3, p.backHandY + 1, p.broquelTilt);
  stampLayer(out, broquel, { crease: true });

  // 5. Perna de fundo (IK)
  const pernaFundo = newBuf();
  drawLeg(pernaFundo, hipX + 6.5, hipY, p.backFootX, p.backFootY, false);
  stampLayer(out, pernaFundo, { crease: true });

  // 6. Perna da frente (IK)
  const pernaFrente = newBuf();
  drawLeg(pernaFrente, hipX - 6.5, hipY, p.frontFootX, p.frontFootY, true);
  stampLayer(out, pernaFrente, { crease: true });

  // 7. Quadril, cinturão e tassetas abertas
  const quadril = newBuf();
  drawPelvisAndTassets(quadril, hipX, hipY - 2, p.capeSway * 0.4, p.frontOpen);
  stampLayer(out, quadril, { crease: true });

  // 7b. Capa chicoteando PARA FRENTE na inércia (q14)!
  if (p.capeWhipFwd > 0.5) {
    const capaFwd = newBuf();
    drawCape(capaFwd, bx + p.lean * 0.3, by - 9, p.capeSway, p.capeFlare, p.capeBillow, p.emberPhase, p.capeWhipFwd);
    stampLayer(out, capaFwd, { crease: true });
  }

  // 8. Tronco + peitoral com fissuras de magma pulsante + fendas de ventilação!
  const tronco = newBuf();
  drawTorso(tronco, bx, by, p.lean, p.magmaPulse, p.chestVent);
  stampLayer(out, tronco, { crease: true });

  // 9. Elmo + coroa real de ouro 5 pontas (sempre na frente das chamas!)
  const cabeca = newBuf();
  drawHeadAndCrown(cabeca, hx, hy, p.headTilt, p.magmaPulse);
  stampLayer(out, cabeca, { crease: true });

  // 10. Uppercut vulcânico em "S" atrás da espada (q13)
  if (p.uppercutSmear) {
    const smear = newBuf();
    drawVolcanicUppercutSmear(smear);
    stampLayer(out, smear);
  }

  // 11. Espadão em frente ao corpo
  const sw = newBuf();
  drawGreatsword(sw, p.frontHandX, p.frontHandY, p.swordAngle, p.swordLen, p.swordHeat, {
    molten: p.swordMolten,
    cooling: p.swordCooling,
  });
  stampLayer(out, sw, { crease: true });

  // 12. Braço da frente (IK) + ombreira monumental em camadas
  const bracoFrente = newBuf();
  drawFrontArmAndPauldron(bracoFrente, fShX, fShY, p.frontHandX, p.frontHandY, p.pauldronTilt, p.elbowDir);
  stampLayer(out, bracoFrente, { crease: true });

  // 13. FX de frente
  const fx = newBuf();
  if (p.dragSparks > 0) {
    drawDragSparks(fx, tipX, tipY, p.dragSparks, p.emberPhase);
  }
  if (p.pullEmbers > 0) {
    drawPullInEmbers(fx, tipX, tipY, p.frontHandX, p.frontHandY, p.pullEmbers);
  }
  if (p.chestVent > 0.25) {
    drawChestVentPlume(fx, bx, by, p.lean, p.chestVent, p.swordCooling);
  }
  if (p.geyser > 0) {
    drawVolcanicGeyser(fx, p.geyser);
  }
  if (p.hitSparks) {
    const sx = p.backHandX + 10;
    const sy = p.backHandY - 2;
    fx.poly([[sx - 2, sy], [sx + 3, sy - 6], [sx + 2, sy - 1], [sx + 7, sy - 2], [sx + 2, sy + 2], [sx + 5, sy + 7], [sx, sy + 3], [sx - 3, sy + 5]], C.f1);
    fx.poly([[sx - 1, sy], [sx + 2, sy - 3], [sx + 4, sy - 1], [sx + 2, sy + 1], [sx + 3, sy + 4], [sx, sy + 2]], C.f2);
    fx.rect(sx + 1, sy - 1, sx + 3, sy + 1, C.f3);
    drawEmber(fx, sx + 12, sy - 9, 2, true);
    drawEmber(fx, sx + 15, sy + 2, 1, true);
    drawEmber(fx, sx + 10, sy + 12, 1, false);
  }
  if (q <= 3) {
    const ex = 98 - (q % 4) * 3;
    const ey = 86 - q * 5;
    drawEmber(fx, ex, Math.max(46, ey), q % 2 === 0 ? 1 : 0, q % 3 === 0);
  }
  stampLayer(out, fx);

  for (let y = Y_FOOT + 1; y < H; y++) {
    for (let x = 0; x < W; x++) out.px[y * W + x] = 0;
  }

  despeckle4(out, 2);
  applyOutlineInPlace(out, C.tinta);
  despeckle4(out, 4);
  return out;
};

// Leitor PNG minimalista (RGBA/RGB/indexed) para carregar ANTES na vitrine
const decodePngSimple = (filePath) => {
  const zlib = require("node:zlib");
  const data = fs.readFileSync(filePath);
  let pos = 8, w = 0, h = 0, bitDepth = 0, colorType = 0, plte = null, trns = null;
  const idat = [];
  while (pos < data.length) {
    const len = data.readUInt32BE(pos);
    const type = data.toString("ascii", pos + 4, pos + 8);
    const body = data.subarray(pos + 8, pos + 8 + len);
    pos += 12 + len;
    if (type === "IHDR") { w = body.readUInt32BE(0); h = body.readUInt32BE(4); bitDepth = body[8]; colorType = body[9]; }
    else if (type === "PLTE") plte = body;
    else if (type === "tRNS") trns = body;
    else if (type === "IDAT") idat.push(body);
    else if (type === "IEND") break;
  }
  const raw = zlib.inflateSync(Buffer.concat(idat));
  const bpp = colorType === 6 ? 4 : colorType === 2 ? 3 : colorType === 3 ? 1 : 0;
  if (!bpp || bitDepth !== 8) throw new Error(`Formato PNG não suportado: ct=${colorType} bd=${bitDepth}`);
  const stride = w * bpp;
  const recon = Buffer.alloc(h * stride);
  const paeth = (a, b, c) => {
    const p = a + b - c, pa = Math.abs(p - a), pb = Math.abs(p - b), pc = Math.abs(p - c);
    return pa <= pb && pa <= pc ? a : pb <= pc ? b : c;
  };
  for (let y = 0; y < h; y++) {
    const f = raw[y * (stride + 1)], rowOff = y * (stride + 1) + 1, dstOff = y * stride;
    for (let x = 0; x < stride; x++) {
      const v = raw[rowOff + x];
      const a = x >= bpp ? recon[dstOff + x - bpp] : 0;
      const b = y > 0 ? recon[dstOff - stride + x] : 0;
      const c = y > 0 && x >= bpp ? recon[dstOff - stride + x - bpp] : 0;
      let o = v;
      if (f === 1) o = (v + a) & 255;
      else if (f === 2) o = (v + b) & 255;
      else if (f === 3) o = (v + ((a + b) >> 1)) & 255;
      else if (f === 4) o = (v + paeth(a, b, c)) & 255;
      recon[dstOff + x] = o;
    }
  }
  const buf = new P.Buf(w, h);
  for (let i = 0; i < w * h; i++) {
    if (colorType === 6) buf.px[i] = ((recon[i * 4 + 3] << 24) | (recon[i * 4 + 2] << 16) | (recon[i * 4 + 1] << 8) | recon[i * 4]) >>> 0;
    else if (colorType === 2) buf.px[i] = ((255 << 24) | (recon[i * 3 + 2] << 16) | (recon[i * 3 + 1] << 8) | recon[i * 3]) >>> 0;
    else if (colorType === 3) {
      const idx = recon[i], a = trns && idx < trns.length ? trns[idx] : 255;
      buf.px[i] = a ? ((a << 24) | (plte[idx * 3 + 2] << 16) | (plte[idx * 3 + 1] << 8) | plte[idx * 3]) >>> 0 : 0;
    }
  }
  return buf;
};

const FONT = {
  A: ["01110","10001","10001","11111","10001","10001","10001"], B: ["11110","10001","10001","11110","10001","10001","11110"],
  C: ["01110","10001","10000","10000","10000","10001","01110"], D: ["11100","10010","10001","10001","10001","10010","11100"],
  E: ["11111","10000","10000","11110","10000","10000","11111"], F: ["11111","10000","10000","11110","10000","10000","10000"],
  G: ["01110","10001","10000","10111","10001","10001","01110"], H: ["10001","10001","10001","11111","10001","10001","10001"],
  I: ["01110","00100","00100","00100","00100","00100","01110"], J: ["00111","00010","00010","00010","10010","10010","01100"],
  K: ["10001","10010","10100","11000","10100","10010","10001"], L: ["10000","10000","10000","10000","10000","10000","11111"],
  M: ["10001","11011","10101","10101","10001","10001","10001"], N: ["10001","11001","10101","10011","10001","10001","10001"],
  O: ["01110","10001","10001","10001","10001","10001","01110"], P: ["11110","10001","10001","11110","10000","10000","10000"],
  Q: ["01110","10001","10001","10001","10101","10010","01101"], R: ["11110","10001","10001","11110","10100","10010","10001"],
  S: ["01111","10000","10000","01110","00001","00001","11110"], T: ["11111","00100","00100","00100","00100","00100","00100"],
  U: ["10001","10001","10001","10001","10001","10001","01110"], V: ["10001","10001","10001","10001","10001","01010","00100"],
  W: ["10001","10001","10001","10101","10101","11011","10001"], X: ["10001","10001","01010","00100","01010","10001","10001"],
  Y: ["10001","10001","01010","00100","00100","00100","00100"], Z: ["11111","00001","00010","00100","01000","10000","11111"],
  "0": ["01110","10001","10011","10101","11001","10001","01110"], "1": ["00100","01100","00100","00100","00100","00100","01110"],
  "2": ["01110","10001","00001","00110","01000","10000","11111"], "3": ["11110","00001","00001","01110","00001","00001","11110"],
  "4": ["00010","00110","01010","10010","11111","00010","00010"], "5": ["11111","10000","10000","11110","00001","00001","11110"],
  "6": ["01110","10000","10000","11110","10001","10001","01110"], "7": ["11111","00001","00010","00100","01000","01000","01000"],
  "8": ["01110","10001","10001","01110","10001","10001","01110"], "9": ["01110","10001","10001","01111","00001","00001","01110"],
  "-": ["00000","00000","00000","11111","00000","00000","00000"], ":": ["00000","00100","00100","00000","00100","00100","00000"],
  ".": ["00000","00000","00000","00000","00000","00100","00100"], " ": ["00000","00000","00000","00000","00000","00000","00000"],
};
const drawText = (buf, text, x, y, color, scale = 2) => {
  let cx = x;
  for (const ch of text.toUpperCase()) {
    const g = FONT[ch] || FONT[" "];
    for (let r = 0; r < 7; r++) for (let c = 0; c < 5; c++)
      if (g[r][c] === "1") buf.rect(cx + c * scale, y + r * scale, cx + (c + 1) * scale, y + (r + 1) * scale, color);
    cx += 6 * scale;
  }
};
const blitAlpha = (dst, src, dx, dy, scale = 1) => {
  for (let y = 0; y < src.h; y++) for (let x = 0; x < src.w; x++) {
    const c = src.px[y * src.w + x];
    if (!(c >>> 24)) continue;
    if (scale === 1) dst.pset(dx + x, dy + y, c);
    else dst.rect(dx + x * scale, dy + y * scale, dx + (x + 1) * scale, dy + (y + 1) * scale, c);
  }
};
const cropFrame = (sheet, q) => {
  const f = newBuf();
  for (let y = 0; y < H; y++) for (let x = 0; x < W; x++) f.px[y * W + x] = sheet.px[y * sheet.w + q * W + x];
  return f;
};

const auditSheet = (frames) => {
  const colors = new Map();
  let partialAlpha = 0, badOutline = 0, outlineTotal = 0;
  let interiorTotal = 0, speckle4 = 0, speckle8 = 0;
  const edgeClips = [], hashes = new Map(), exactDups = [], stats = [];

  for (let q = 0; q < frames.length; q++) {
    const f = frames[q];
    let x0 = W, y0 = H, x1 = -1, y1 = -1, clip = "";
    const sig = Buffer.from(f.px.buffer).toString("base64");
    if (hashes.has(sig)) exactDups.push([hashes.get(sig), q]);
    else hashes.set(sig, q);

    for (let y = 0; y < H; y++) {
      for (let x = 0; x < W; x++) {
        const i = y * W + x, c = f.px[i], a = c >>> 24;
        if (a === 0) continue;
        if (a !== 255) partialAlpha++;
        const rgb = c & 0xffffff;
        colors.set(rgb, (colors.get(rgb) || 0) + 1);
        if (x < x0) x0 = x; if (x > x1) x1 = x;
        if (y < y0) y0 = y; if (y > y1) y1 = y;

        const isBorder =
          x === 0 || x === W - 1 || y === 0 || y === H - 1 ||
          !(f.px[i - 1] >>> 24) || !(f.px[i + 1] >>> 24) ||
          !(f.px[i - W] >>> 24) || !(f.px[i + W] >>> 24);
        if (isBorder) {
          outlineTotal++;
          if (c !== C.tinta) badOutline++;
        } else {
          interiorTotal++;
          const same4 = f.px[i - 1] === c || f.px[i + 1] === c || f.px[i - W] === c || f.px[i + W] === c;
          if (!same4) {
            speckle4++;
            const same8 =
              f.px[i - W - 1] === c || f.px[i - W + 1] === c ||
              f.px[i + W - 1] === c || f.px[i + W + 1] === c;
            if (!same8) speckle8++;
          }
        }
      }
    }
    if (x0 === 0) clip += "L"; if (x1 === W - 1) clip += "R";
    if (y0 === 0) clip += "T"; if (y1 === H - 1) clip += "B";
    if (clip) edgeClips.push(`q${q}:${clip}`);
    stats.push({ q, x0, y0, x1, y1, w: x1 - x0 + 1, h: y1 - y0 + 1, sola: H - 1 - y1 });
  }

  const luma = (rgb) => 0.2126 * (rgb & 255) + 0.7152 * ((rgb >> 8) & 255) + 0.0722 * ((rgb >> 16) & 255);
  const toHex = (rgb) => "#" + [rgb & 255, (rgb >> 8) & 255, (rgb >> 16) & 255].map((v) => v.toString(16).padStart(2, "0")).join("");
  const tintaLuma = luma(C.tinta & 0xffffff);
  const darkerThanTinta = [], forbidden = [];
  for (const [rgb, cnt] of colors.entries()) {
    const hx = toHex(rgb);
    if (["#000000", "#ffffff", "#7fe0c0", "#7fe3c4", "#1f1626"].includes(hx)) forbidden.push(`${hx}(${cnt})`);
    if (rgb !== (C.tinta & 0xffffff) && luma(rgb) <= tintaLuma) darkerThanTinta.push(`${hx}(${cnt}, L=${luma(rgb).toFixed(1)})`);
  }

  return {
    dim: `${W * frames.length}x${H}`,
    frames: frames.length,
    colors: colors.size,
    partialAlpha,
    outlinePct: ((outlineTotal - badOutline) / outlineTotal * 100).toFixed(2),
    badOutline,
    speckle4Pct: (speckle4 / Math.max(1, interiorTotal) * 100).toFixed(2),
    speckle8Pct: (speckle8 / Math.max(1, interiorTotal) * 100).toFixed(2),
    edgeClips,
    exactDups,
    forbidden,
    darkerThanTinta,
    q0: stats[0],
    palette: [...colors.entries()].sort((a, b) => b[1] - a[1]).map(([rgb, cnt]) => `${toHex(rgb)}:${cnt}`),
    stats,
  };
};

// Vitrine v2 (3x, fundo #160d1c): TODOS 6 quadros Q10->Q15 passo a passo + Q0, Q5, Q8, Q16 + folha 1x REAL completa (17q sem corte!)
const buildVitrine = (frames) => {
  const scale = 3;
  const cellW = W * scale;
  const cellH = H * scale + 30;
  const cols = 3;
  const vw = cols * cellW;

  const atkRow = [
    { label: "Q10 RECOLHE - RASPA CHAO", buf: frames[10], bg: C.bg1, col: C.f2 },
    { label: "Q11 CARREGA - VENTILA BRASA", buf: frames[11], bg: C.bg2, col: C.f2 },
    { label: "Q12 SEGURA - PUXA MAGMA", buf: frames[12], bg: C.bg1, col: C.f3 },
    { label: "Q13 UPPERCUT EM S", buf: frames[13], bg: C.bg2, col: C.f3 },
    { label: "Q14 IMPACTO - GEISER", buf: frames[14], bg: C.bg1, col: C.f3 },
    { label: "Q15 VOLTA - FUMACA", buf: frames[15], bg: C.bg2, col: C.b4 },
  ];
  const refRow = [
    { label: "Q0 PARADO", buf: frames[0], bg: C.bg1, col: C.b4 },
    { label: "Q5 MARCHA APOIO 1", buf: frames[5], bg: C.bg2, col: C.g2 },
    { label: "Q8 MARCHA APOIO 2", buf: frames[8], bg: C.bg1, col: C.g2 },
  ];
  const q16Y = 56 + 3 * cellH;
  const stripY = q16Y + 26;
  const strip1xY = stripY + H * 2 + 34;
  const vh = strip1xY + 2 * H + 12;
  const vit = new P.Buf(vw, vh);
  vit.clear(C.bg1);

  drawText(vit, "GUARDIAO DE CINZAS V2 - CORTE VULCANICO ASCENDENTE 3X", 20, 16, C.g2, 2);
  drawText(vit, "Q10-Q15 PASSO A PASSO + MARCHA ARRASTANDO Q5/Q8 + Q0/Q16 + ESCALA 1X", 20, 36, C.b3, 1);
  vit.line(0, 52, vw, 52, C.br1, 2);

  const drawCell = (item, col, row) => {
    const ox = col * cellW;
    const oy = 56 + row * cellH;
    vit.rect(ox, oy, ox + cellW, oy + cellH, item.bg);
    const sy = oy + 30 + Y_SOLA * scale;
    vit.line(ox + 12, sy, ox + cellW - 12, sy, C.bg3, 2);
    blitAlpha(vit, item.buf, ox, oy + 30, scale);
    vit.rect(ox, oy, ox + cellW, oy + 28, C.tinta);
    drawText(vit, item.label, ox + 10, oy + 8, item.col, 2);
    vit.line(ox, oy, ox + cellW - 1, oy, C.tinta, 2);
    vit.line(ox, oy, ox, oy + cellH - 1, C.tinta, 2);
  };

  atkRow.forEach((it, idx) => drawCell(it, idx % 3, Math.floor(idx / 3)));
  refRow.forEach((it, idx) => drawCell(it, idx, 2));

  vit.rect(0, q16Y, vw, vh, C.tinta);
  drawText(vit, "Q16 DANO 2X", 16, q16Y + 8, C.f1, 2);
  vit.rect(12, stripY, 12 + W * 2, stripY + H * 2, C.bg1);
  vit.line(18, stripY + Y_SOLA * 2, 12 + W * 2 - 6, stripY + Y_SOLA * 2, C.bg3, 1);
  blitAlpha(vit, frames[16], 12, stripY, 2);

  const infoX = 12 + W * 2 + 24;
  drawText(vit, "COMPARACAO 1X - MARCHA E ATAQUE", infoX, q16Y + 8, C.g2, 2);
  const keyPick = [0, 5, 8, 10, 11, 12, 13, 14, 15, 16];
  keyPick.forEach((q, i) => {
    const r = Math.floor(i / 6);
    const c = i % 6;
    const ox = infoX + c * W;
    const oy = stripY + r * H;
    vit.rect(ox, oy, ox + W, oy + H, (q + r) % 2 === 0 ? C.bg1 : C.bg2);
    vit.line(ox, oy + Y_SOLA, ox + W - 1, oy + Y_SOLA, C.bg3, 1);
    blitAlpha(vit, frames[q], ox, oy, 1);
    drawText(vit, `Q${q}`, ox + 3, oy + 3, C.f2, 1);
  });

  drawText(vit, "FOLHA COMPLETA 1X REAL - 17 QUADROS (SOLA 24)", 16, strip1xY - 20, C.b4, 2);
  for (let q = 0; q < FRAMES; q++) {
    const r = q < 9 ? 0 : 1;
    const c = q < 9 ? q : q - 9;
    const ox = c * W;
    const oy = strip1xY + r * H;
    vit.rect(ox, oy, ox + W, oy + H, (q + r) % 2 === 0 ? C.bg1 : C.bg2);
    vit.line(ox, oy + Y_SOLA, ox + W - 1, oy + Y_SOLA, C.bg3, 1);
    blitAlpha(vit, frames[q], ox, oy, 1);
    drawText(vit, `Q${q}`, ox + 3, oy + 3, C.b2, 1);
  }
  return vit;
};

// Monta GIF nítido 3x no palco 420x440 (#160d1c + linha chão + HUD superior c/ P.text!)
const buildStageGif = (frames, entries) => {
  const SW = 420;
  const SH = 440;
  const SPR_SCALE = 3;
  const SPR_X = Math.floor((SW - W * SPR_SCALE) / 2);
  const SPR_Y = 48;
  const FLOOR_Y = SPR_Y + Y_SOLA * SPR_SCALE;

  const gifFrames = [];
  const delays = [];
  for (const e of entries) {
    const buf = new P.Buf(SW, SH);
    buf.clear(C.bg1);
    buf.rect(0, 0, SW, 44, C.tinta);
    buf.line(0, 44, SW, 44, e.accent || C.br1, 2);
    P.text(buf, 12, 8, e.phase, e.col || C.g2, 2);
    P.text(buf, 12, 26, `Q${String(e.q).padStart(2, "0")} ${e.sub || ""}`.trim(), C.b4, 2);
    if (e.badge) {
      const bw = P.textWidth(e.badge, 2);
      buf.rect(SW - bw - 20, 7, SW - 8, 23, C.f0);
      P.text(buf, SW - bw - 14, 10, e.badge, C.f3, 2);
    }
    buf.line(18, FLOOR_Y, SW - 18, FLOOR_Y, C.bg3, 2);
    buf.line(18, FLOOR_Y + 2, SW - 18, FLOOR_Y + 2, C.bg2, 1);
    blitAlpha(buf, frames[e.q], SPR_X, SPR_Y, SPR_SCALE);
    gifFrames.push(buf);
    delays.push(e.ms);
  }
  const totalMs = delays.reduce((a, b) => a + b, 0);
  return { gif: P.gif(gifFrames, { delay: delays, scale: 1, loop: 0 }), totalMs };
};

const main = () => {
  const frames = [];
  for (let q = 0; q < FRAMES; q++) frames.push(renderFrame(q));

  const sheet = new P.Buf(W * FRAMES, H);
  for (let q = 0; q < FRAMES; q++) blitAlpha(sheet, frames[q], q * W, 0, 1);

  const rep = auditSheet(frames);
  console.log("=== AUDITORIA FORJA V2: GUARDIAO DE CINZAS ===");
  console.log(`dim: ${rep.dim} | frames: ${rep.frames} | colors: ${rep.colors}`);
  console.log(`q0 bbox: x=${rep.q0.x0}..${rep.q0.x1} y=${rep.q0.y0}..${rep.q0.y1} -> ${rep.q0.w}x${rep.q0.h}px (sola=${rep.q0.sola})`);
  console.log(`outline #2a1b33: ${rep.outlinePct}% (bad=${rep.badOutline})`);
  console.log(`speckle_4: ${rep.speckle4Pct}% | speckle_8: ${rep.speckle8Pct}%`);
  console.log(`partial_alpha: ${rep.partialAlpha}`);
  console.log(`edge_clips: ${JSON.stringify(rep.edgeClips)}`);
  console.log(`exact_dups: ${JSON.stringify(rep.exactDups)}`);
  console.log(`forbidden: ${JSON.stringify(rep.forbidden)}`);
  console.log(`darker_than_tinta: ${JSON.stringify(rep.darkerThanTinta)}`);
  console.log("palette:", rep.palette.join(", "));
  for (const s of rep.stats) {
    console.log(`  q${String(s.q).padStart(2,"0")}: x=${String(s.x0).padStart(3)}..${String(s.x1).padStart(3)} y=${String(s.y0).padStart(3)}..${String(s.y1).padStart(3)} (${s.w}x${s.h}) sola=${s.sola}`);
  }

  fs.writeFileSync(OUT_SHEET, P.png(sheet));

  const vitPng = P.png(buildVitrine(frames));
  fs.writeFileSync(OUT_VITRINE, vitPng);
  fs.writeFileSync(OUT_PREVIA, vitPng);

  const atkEntries = [
    { q: 0, ms: 300, phase: "PARADO", sub: "GUARDA", col: C.b4, accent: C.br1 },
    { q: 1, ms: 300, phase: "PARADO", sub: "RESPIRA", col: C.b4, accent: C.br1 },
    { q: 10, ms: 340, phase: "CORTE VULCANICO", sub: "RECOLHE", col: C.f2, accent: C.f1 },
    { q: 11, ms: 340, phase: "CORTE VULCANICO", sub: "CARREGA", col: C.f2, accent: C.f1 },
    { q: 12, ms: 650, phase: "CORTE VULCANICO", sub: "AVISO/MAGMA", col: C.f3, accent: C.f1 },
    { q: 13, ms: 180, phase: "CORTE VULCANICO", sub: "UPPERCUT", col: C.f3, accent: C.f2 },
    { q: 14, ms: 620, phase: "CORTE VULCANICO", sub: "GEISER!", col: C.f3, accent: C.f2 },
    { q: 15, ms: 420, phase: "CORTE VULCANICO", sub: "VOLTA/FUMACA", col: C.b4, accent: C.f0 },
    { q: 10, ms: 520, phase: "CORTE VULCANICO", sub: "RECOLHE", col: C.f2, accent: C.f0, badge: "0.5X LENTO" },
    { q: 11, ms: 520, phase: "CORTE VULCANICO", sub: "CARREGA", col: C.f2, accent: C.f0, badge: "0.5X LENTO" },
    { q: 12, ms: 800, phase: "CORTE VULCANICO", sub: "AVISO/MAGMA", col: C.f3, accent: C.f0, badge: "0.5X LENTO" },
    { q: 13, ms: 420, phase: "CORTE VULCANICO", sub: "UPPERCUT", col: C.f3, accent: C.f0, badge: "0.5X LENTO" },
    { q: 14, ms: 800, phase: "CORTE VULCANICO", sub: "GEISER!", col: C.f3, accent: C.f0, badge: "0.5X LENTO" },
    { q: 15, ms: 560, phase: "CORTE VULCANICO", sub: "VOLTA/FUMACA", col: C.b4, accent: C.f0, badge: "0.5X LENTO" },
    { q: 0, ms: 300, phase: "PARADO", sub: "GUARDA", col: C.b4, accent: C.br1 },
    { q: 1, ms: 300, phase: "PARADO", sub: "RESPIRA", col: C.b4, accent: C.br1 },
  ];
  const atkRes = buildStageGif(frames, atkEntries);
  fs.writeFileSync(OUT_ATK_GIF, atkRes.gif);

  const walkCycle = [4, 5, 6, 7, 8, 9];
  const animEntries = [
    ...[0, 1, 2, 3, 0, 1, 2, 3].map((q) => ({ q, ms: 280, phase: "1. PARADO", sub: "IDLE", col: C.b4, accent: C.br1 })),
    ...[...walkCycle, ...walkCycle].map((q) => ({
      q, ms: 180, phase: "2. MARCHA ARRASTANDO",
      sub: (q === 5 || q === 8) ? "APOIO + FAISCAS" : "ARRASTE",
      col: C.g2, accent: C.br2,
    })),
    { q: 10, ms: 340, phase: "3. CORTE VULCANICO", sub: "RECOLHE", col: C.f2, accent: C.f1 },
    { q: 11, ms: 340, phase: "3. CORTE VULCANICO", sub: "CARREGA", col: C.f2, accent: C.f1 },
    { q: 12, ms: 620, phase: "3. CORTE VULCANICO", sub: "AVISO/MAGMA", col: C.f3, accent: C.f1 },
    { q: 13, ms: 180, phase: "3. CORTE VULCANICO", sub: "UPPERCUT", col: C.f3, accent: C.f2 },
    { q: 14, ms: 620, phase: "3. CORTE VULCANICO", sub: "GEISER!", col: C.f3, accent: C.f2 },
    { q: 15, ms: 420, phase: "3. CORTE VULCANICO", sub: "VOLTA/FUMACA", col: C.b4, accent: C.f0 },
    { q: 0, ms: 300, phase: "1. PARADO", sub: "PAUSA", col: C.b4, accent: C.br1 },
    { q: 10, ms: 340, phase: "3. CORTE VULCANICO", sub: "RECOLHE", col: C.f2, accent: C.f0, badge: "REPLAY" },
    { q: 11, ms: 340, phase: "3. CORTE VULCANICO", sub: "CARREGA", col: C.f2, accent: C.f0, badge: "REPLAY" },
    { q: 12, ms: 620, phase: "3. CORTE VULCANICO", sub: "AVISO/MAGMA", col: C.f3, accent: C.f0, badge: "REPLAY" },
    { q: 13, ms: 180, phase: "3. CORTE VULCANICO", sub: "UPPERCUT", col: C.f3, accent: C.f0, badge: "REPLAY" },
    { q: 14, ms: 620, phase: "3. CORTE VULCANICO", sub: "GEISER!", col: C.f3, accent: C.f0, badge: "REPLAY" },
    { q: 15, ms: 420, phase: "3. CORTE VULCANICO", sub: "VOLTA/FUMACA", col: C.b4, accent: C.f0, badge: "REPLAY" },
    { q: 16, ms: 950, phase: "4. DANO", sub: "IMPACTO", col: C.f1, accent: C.f0 },
    { q: 0, ms: 450, phase: "1. PARADO", sub: "RECUPERA", col: C.b4, accent: C.br1 },
  ];
  const animRes = buildStageGif(frames, animEntries);
  fs.writeFileSync(OUT_BRAIN_GIF, animRes.gif);
  fs.writeFileSync(OUT_GIF, animRes.gif);

  console.log(`gif_atk: ${atkRes.totalMs}ms (${OUT_ATK_GIF})`);
  console.log(`gif_anim: ${animRes.totalMs}ms (${OUT_BRAIN_GIF} -> ${OUT_GIF})`);

  const fails = [];
  if (rep.colors > 28) fails.push(`colors=${rep.colors} > 28`);
  if (rep.badOutline > 0) fails.push(`badOutline=${rep.badOutline}`);
  if (rep.partialAlpha > 0) fails.push(`partialAlpha=${rep.partialAlpha}`);
  if (rep.edgeClips.length > 0) fails.push(`edgeClips=${rep.edgeClips.join(",")}`);
  if (rep.exactDups.length > 0) fails.push(`exactDups=${JSON.stringify(rep.exactDups)}`);
  if (rep.forbidden.length > 0) fails.push(`forbidden=${rep.forbidden.join(",")}`);
  if (rep.darkerThanTinta.length > 0) fails.push(`darkerThanTinta=${rep.darkerThanTinta.join(",")}`);
  if (rep.q0.h < 76 || rep.q0.h > 86) fails.push(`q0.h=${rep.q0.h} fora de [76..86]`);
  if (rep.q0.sola < 23 || rep.q0.sola > 24) fails.push(`q0.sola=${rep.q0.sola} != 23..24`);
  if (parseFloat(rep.speckle4Pct) >= 1.5) fails.push(`speckle4=${rep.speckle4Pct}% >= 1.5%`);
  if (atkRes.totalMs < 4500) fails.push(`gif_atk=${atkRes.totalMs}ms < 4500ms`);
  if (animRes.totalMs < 9500) fails.push(`gif_anim=${animRes.totalMs}ms < 9500ms`);
  if (fails.length > 0) {
    console.error("INVARIANTES FALHARAM:", fails.join(" | "));
    process.exitCode = 1;
  } else {
    console.log("TODAS AS INVARIANTES PASSARAM 100%!");
  }
};

main();
