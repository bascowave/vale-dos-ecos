"use strict";

import fs from "node:fs";
import path from "node:path";
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const P = require("/home/gabedsam01/meus_projetos/vale-dos-ecos/.agents/plugins/vale-gamedev/skills/codixel/core/pixel.js");

const W = 128;
const H = 128;
const Y_SOLA = 104; // contorno inferior em y=104 (sola: 24 -> 128 - 24 = 104)
const Y_FOOT = 103; // sola interna em y=103

const OUT_SHEET = "/home/gabedsam01/meus_projetos/vale-dos-ecos/web/arte/soberano.png";
const OUT_PREVIA = "/home/gabedsam01/meus_projetos/vale-dos-ecos/arte/criaturas/soberano-previa.png";
const OUT_GIF = "/home/gabedsam01/meus_projetos/vale-dos-ecos/arte/criaturas/soberano.gif";
const BRAIN_DIR = "/home/gabedsam01/.gemini/antigravity/brain/76b3474b-c272-4fec-bd52-afd064042cf4";
const OUT_VITRINE = path.join(BRAIN_DIR, "soberano_vitrine.png");
const OUT_ATAQUE = path.join(BRAIN_DIR, "soberano_ataque.gif");
const OUT_ANIM = path.join(BRAIN_DIR, "soberano_anim.gif");

// ─── Paleta glacial coesa (zero #000000, zero #ffffff, zero #7fe0c0/#7fe3c4, nada mais escuro que #2a1b33) ───
const C = {
  INK: [42, 27, 51],       // #2a1b33 contorno universal (luma ~31.9)

  // Manto / sobretudo azul-abissal (profundo para destacar armadura espelhada, barba e prismas)
  CL0: [43, 61, 99],       // #2b3d63 sombra fria profunda / refração escura
  CL1: [52, 74, 118],      // #344a76
  CL2: [66, 97, 143],      // #42618f
  CL3: [86, 122, 170],     // #567aaa
  CL4: [107, 150, 194],    // #6b96c2
  CL5: [164, 204, 232],    // #a4cce8 rim light ártico

  // Rosto esculpido em sombra fria (alto contraste com a gola nevada e olhos ciano)
  FC0: [43, 61, 99],       // #2b3d63 cavidade / sombra profunda (= CL0)
  FC1: [52, 73, 110],      // #34496e base do rosto
  FC2: [72, 98, 138],      // #48628a osso do nariz / maçã sutil

  // Armadura de cristal glacial / Coroa / Prismas / Icebergs espelhados
  IC0: [62, 98, 146],      // #3e6292 faceta de sombra profunda
  IC1: [91, 136, 184],     // #5b88b8 faceta translúcida média
  IC2: [114, 166, 209],    // #72a6d1
  IC3: [140, 196, 232],    // #8cc4e8 refração celeste
  IC4: [176, 222, 246],    // #b0def6
  IC5: [205, 238, 255],    // #cdeeff brilho glacial
  IC6: [230, 246, 251],    // #e6f6fb branco gelo suave
  IC7: [246, 250, 252],    // #f6fafc branco frio especular

  // Energia glacial ciano-gelo (olhos, runas, orbe, lente, feixe)
  CY0: [72, 164, 208],     // #48a4d0
  CY1: [127, 216, 240],    // #7fd8f0
  CY2: [184, 240, 252],    // #b8f0fc

  // Pele nevada da gola & Barba trançada de geada
  FR0: [96, 122, 148],     // #607a94 sombra de tufo
  FR1: [143, 168, 191],    // #8fa8bf
  FR2: [197, 215, 230],    // #c5d7e6
  FR3: [230, 246, 251],    // #e6f6fb (= IC6)
  FR4: [246, 250, 252],    // #f6fafc (= IC7)

  // Prata-ferro gélida (haste, anéis de trança, fivela, aro coroa)
  SL0: [58, 72, 102],      // #3a4866
  SL1: [94, 114, 148],     // #5e7294
  SL2: [146, 170, 200],    // #92aac8
  SL3: [206, 224, 242],    // #cee0f2

  // Engaste safira fria (profundidade régia)
  SP0: [60, 62, 122],      // #3c3e7a
  SP1: [94, 108, 184],     // #5e6cb8
};

const COL_INK = P.col(C.INK);
const RAMP_CLOAK_BG = [C.CL0, C.CL1, C.CL2];
const RAMP_CLOAK_FG = [C.CL0, C.CL1, C.CL2, C.CL3, C.CL4];
const RAMP_ARMOR_BG = [C.CL0, C.IC0, C.IC1, C.IC2];
const RAMP_ARMOR_FG = [C.IC0, C.IC1, C.IC2, C.IC3, C.IC4, C.IC5];
const RAMP_FUR = [C.FR0, C.FR1, C.FR2, C.FR3, C.FR4];

const hexOf = (c) =>
  "#" + [(c & 255), (c >>> 8) & 255, (c >>> 16) & 255].map((v) => v.toString(16).padStart(2, "0")).join("");
const lumaOf = (rgb) => 0.2126 * rgb[0] + 0.7152 * rgb[1] + 0.0722 * rgb[2];

// ─── Utilitários ───
const newLayer = () => new P.Buf(W, H);

function blit(dst, src) {
  for (let i = 0; i < dst.px.length; i++) {
    const c = src.px[i];
    if (c >>> 24) dst.px[i] = c;
  }
}

function clampX(x) {
  return Math.max(7, Math.min(120, x));
}

function harden(buf) {
  for (let y = 0; y < H; y++) {
    for (let x = 0; x < W; x++) {
      const i = y * W + x;
      const c = buf.px[i];
      const a = c >>> 24;
      if (a < 128 || x < 4 || x > 123 || y < 4 || y > Y_FOOT) {
        buf.px[i] = 0;
      } else {
        buf.px[i] = (c | 0xff000000) >>> 0;
      }
    }
  }
}

// Contorno 4-vizinhos #2a1b33 in-place dentro de 128x128
function outlineInPlace(buf, col = COL_INK) {
  const src = buf.px.slice();
  for (let y = 1; y < H - 1; y++) {
    for (let x = 1; x < W - 1; x++) {
      const i = y * W + x;
      if (src[i] >>> 24) continue;
      if (
        (src[i - 1] >>> 24) ||
        (src[i + 1] >>> 24) ||
        (src[i - W] >>> 24) ||
        (src[i + W] >>> 24)
      ) {
        buf.px[i] = col;
      }
    }
  }
}

const drawLine = (buf, x0, y0, x1, y1, color, w = 1) => buf.line(x0, y0, x1, y1, color, w);

// Aplica uma faixa diagonal limpa e marcante de refração/reflexo espelhado (#2b3d63 <-> #8cc4e8 <-> #f6fafc)
// somente sobre pixels já preenchidos dentro do retângulo alvo (sem efeito zebra!).
function applyMirrorRefraction(buf, x0, y0, x1, y1, targetSet, shift = 0, bandWidth = 5.5, slope = 0.72) {
  const colDeep = P.col(C.CL0);
  const colSky = P.col(C.IC3);
  const colIce = P.col(C.IC5);
  const colSpec = P.col(C.IC7);
  const bx0 = Math.max(5, Math.floor(x0));
  const bx1 = Math.min(122, Math.ceil(x1));
  const by0 = Math.max(5, Math.floor(y0));
  const by1 = Math.min(Y_FOOT, Math.ceil(y1));
  const cx = (bx0 + bx1) * 0.5;
  const cy = (by0 + by1) * 0.5;
  const centerProj = cx + cy * slope + shift;

  for (let y = by0; y <= by1; y++) {
    for (let x = bx0; x <= bx1; x++) {
      const i = y * W + x;
      const c = buf.px[i];
      if (!(c >>> 24) || !targetSet.has(c)) continue;
      const d = (x + y * slope) - centerProj;
      if (d >= -bandWidth * 0.22 && d < bandWidth * 0.16) {
        buf.px[i] = colSpec;
      } else if (d >= bandWidth * 0.16 && d < bandWidth * 0.42) {
        buf.px[i] = colIce;
      } else if (d >= bandWidth * 0.42 && d < bandWidth * 0.72) {
        buf.px[i] = colSky;
      } else if (d >= -bandWidth * 0.56 && d < -bandWidth * 0.22) {
        buf.px[i] = colDeep;
      }
    }
  }
}

const CRYSTAL_COLS = new Set([
  C.CL0, C.IC0, C.IC1, C.IC2, C.IC3, C.IC4, C.IC5, C.IC6, C.IC7,
].map(P.col));

// Cristal facetado nítido com vinco interno opcional e faixa diagonal opcional de refração
function drawCrystal(buf, bx, by, tx, ty, halfW, opts = {}) {
  const dx = tx - bx;
  const dy = ty - by;
  const len = Math.hypot(dx, dy) || 1;
  const ux = dx / len;
  const uy = dy / len;
  const nx = -uy;
  const ny = ux;
  const ridgeShift = opts.ridge ?? -0.18;
  const dark = opts.dark ?? false;
  const shoulder = opts.shoulder ?? 0.28;
  const midX = bx + dx * shoulder;
  const midY = by + dy * shoulder;

  const pL0 = [bx - nx * halfW * 0.72, by - ny * halfW * 0.72];
  const pR0 = [bx + nx * halfW * 0.72, by + ny * halfW * 0.72];
  const pL1 = [midX - nx * halfW, midY - ny * halfW];
  const pR1 = [midX + nx * halfW, midY + ny * halfW];
  const pRdgB = [bx + nx * halfW * ridgeShift, by + ny * halfW * ridgeShift];
  const pRdgM = [midX + nx * halfW * ridgeShift, midY + ny * halfW * ridgeShift];
  const pTip = [tx, ty];

  const colLit = dark ? C.IC1 : (opts.lit ?? C.IC4);
  const colLitHi = dark ? C.IC3 : (opts.litHi ?? C.IC6);
  const colMid = dark ? C.IC0 : (opts.mid ?? C.IC3);
  const colSh = dark ? C.CL1 : (opts.sh ?? C.IC1);
  const colDeep = opts.deep ?? (dark ? C.CL0 : C.IC0);
  const colSpec = opts.spec ?? (dark ? C.IC4 : C.IC7);

  if (opts.crease) {
    const pad = 0.9;
    buf.poly([
      [pL0[0] - nx * pad, pL0[1] - ny * pad],
      [pL1[0] - nx * pad, pL1[1] - ny * pad],
      [pTip[0] + ux * pad, pTip[1] + uy * pad],
      [pR1[0] + nx * pad, pR1[1] + ny * pad],
      [pR0[0] + nx * pad, pR0[1] + ny * pad],
    ], C.INK);
  }

  buf.poly([pL0, pL1, pTip, pRdgM, pRdgB], colLit);
  buf.poly([pRdgB, pRdgM, pTip, pR1, pR0], colSh);
  buf.poly([pL0, pL1, pRdgM, pRdgB], colMid);
  buf.poly([pRdgB, pRdgM, pR1, pR0], colDeep);

  if (len > 6 && halfW >= 2.0) {
    const pInnerL = [
      pL1[0] + (pTip[0] - pL1[0]) * 0.45,
      pL1[1] + (pTip[1] - pL1[1]) * 0.45,
    ];
    buf.poly([pL1, pInnerL, pTip, pRdgM], colLitHi);
  }

  // Faixa espelhada diagonal única em cristais maiores (coroa, ombreiras, icebergs)
  if (opts.refract) {
    const minX = Math.min(pL0[0], pL1[0], pR0[0], pR1[0], tx);
    const maxX = Math.max(pL0[0], pL1[0], pR0[0], pR1[0], tx);
    const minY = Math.min(pL0[1], pL1[1], pR0[1], pR1[1], ty);
    const maxY = Math.max(pL0[1], pL1[1], pR0[1], pR1[1], ty);
    applyMirrorRefraction(buf, minX, minY, maxX, maxY, CRYSTAL_COLS, opts.refractShift ?? 0, opts.refractWidth ?? 5.5, 0.72);
  }

  drawLine(buf, pRdgB[0], pRdgB[1], pRdgM[0], pRdgM[1], colLitHi);
  drawLine(buf, pRdgM[0], pRdgM[1], pTip[0], pTip[1], colSpec);
  drawLine(buf, pL1[0], pL1[1], pTip[0], pTip[1], dark ? C.IC3 : C.IC6);
}

// Iceberg/pilar glacial facetado translúcido de múltiplas faces com refração interna espelhada
function drawIcebergPillar(buf, bx, by, apexX, apexY, baseW, opts = {}) {
  const leanTopX = apexX;
  const h = by - apexY;
  const lean = opts.lean ?? 0;

  // Silhueta poligonal angular de geleira (base larga, ombros assimétricos facetados, crista cortante)
  const pBL = [bx - baseW, by];
  const pBR = [bx + baseW, by];
  const pML = [bx - baseW * 0.86 + lean * 0.32, by - h * 0.42];
  const pUL = [bx - baseW * 0.42 + lean * 0.68, by - h * 0.76];
  const pApex = [leanTopX, apexY];
  const pUR = [bx + baseW * 0.56 + lean * 0.52, by - h * 0.64];
  const pMR = [bx + baseW * 0.88 + lean * 0.24, by - h * 0.30];

  // Aresta principal quebrada (dá volume 3D monumental!)
  const rdg1 = [bx - baseW * 0.14 + lean * 0.18, by - h * 0.24];
  const rdg2 = [bx + baseW * 0.08 + lean * 0.44, by - h * 0.56];
  const rdg3 = [bx - baseW * 0.06 + lean * 0.78, by - h * 0.82];

  // Contorno interno escuro para separar os 3 icebergs sobrepostos na muralha
  buf.poly([
    [pBL[0] - 1, pBL[1]],
    [pML[0] - 1.1, pML[1]],
    [pUL[0] - 1.0, pUL[1] - 0.5],
    [pApex[0], pApex[1] - 1.2],
    [pUR[0] + 1.0, pUR[1] - 0.5],
    [pMR[0] + 1.1, pMR[1]],
    [pBR[0] + 1, pBR[1]],
  ], C.INK);

  // Faces iluminadas à esquerda (planos grandes, limpos e translúcidos!)
  buf.poly([pBL, pML, pUL, rdg2, rdg1], C.IC2);
  buf.poly([pBL, pML, rdg1], C.IC1);
  buf.poly([pML, pUL, rdg2, rdg1], C.IC3);
  buf.poly([pUL, pApex, rdg3, rdg2], C.IC5);
  buf.poly([pML, pUL, rdg2], C.IC4);

  // Faces em sombra profunda à direita (#2b3d63 -> #3e6292 -> #5b88b8)
  buf.poly([rdg1, rdg2, rdg3, pApex, pUR, pMR, pBR], C.IC0);
  buf.poly([rdg2, rdg3, pApex, pUR], C.IC1);
  buf.poly([rdg1, pBR, pMR, rdg2], C.CL0);

  // **Reflexo interno translúcido angular na face sombreada (efeito espelho profundo!)**
  buf.poly([
    [rdg2[0] + 1, rdg2[1] + 2],
    [pUR[0] - 1, pUR[1] + 3],
    [pMR[0] - 2, pMR[1] - 2],
    [rdg1[0] + 2, rdg1[1] - 3],
  ], C.IC2);

  // **UMA faixa diagonal espelhada larga, limpa e cortante atravessando o iceberg!**
  const bY = by - h * (opts.bandH ?? 0.50);
  const minX = Math.min(pBL[0], pML[0], apexX);
  const maxX = Math.max(pBR[0], pMR[0], apexX);
  applyMirrorRefraction(buf, minX, apexY + 4, maxX, by - 4, CRYSTAL_COLS, opts.shift ?? 0, 9.5, -0.62);

  // Segunda banda limpa especular superior cruzando a face iluminada
  buf.poly([
    [bx - baseW * 0.68 + lean * 0.42, bY + 5],
    [bx - baseW * 0.55 + lean * 0.50, bY - 1],
    [bx + baseW * 0.36 + lean * 0.44, bY - 9],
    [bx + baseW * 0.44 + lean * 0.36, bY - 5],
  ], C.IC7);
  buf.poly([
    [bx - baseW * 0.60 + lean * 0.36, bY + 8],
    [bx - baseW * 0.68 + lean * 0.42, bY + 5],
    [bx + baseW * 0.44 + lean * 0.36, bY - 5],
    [bx + baseW * 0.50 + lean * 0.30, bY - 2],
  ], C.IC5);

  // Re-esculpe quina principal escura/clara e fio cortante de luz
  drawLine(buf, pBL[0] + 1, pBL[1] - 1, pML[0] + 1, pML[1], C.IC5);
  drawLine(buf, pML[0] + 1, pML[1], pUL[0] + 1, pUL[1], C.IC6);
  drawLine(buf, pUL[0] + 1, pUL[1], pApex[0], pApex[1] + 1, C.IC7);

  drawLine(buf, rdg1[0], rdg1[1], rdg2[0], rdg2[1], C.IC6);
  drawLine(buf, rdg2[0], rdg2[1], rdg3[0], rdg3[1], C.IC7);
  drawLine(buf, rdg3[0], rdg3[1], pApex[0], pApex[1], C.IC7);

  // Vinco sutil interno + reflexo ciano profundo na base rachada
  drawLine(buf, pBL[0] + 2, by - 1, rdg1[0], by - 7, C.CY1);
  drawLine(buf, rdg1[0], rdg1[1] + 1, rdg1[0] + 1, by - 1, C.CL0);
  drawLine(buf, pUR[0], pUR[1], rdg2[0], rdg2[1], C.IC3);
}

// Prisma / espelho hexagonal de gelo flutuante com reflexo diagonal único limpo (zero zebra!)
function drawHexPrism(buf, cx, cy, rx, ry, rot = 0, bright = 1.0) {
  const pts = [];
  for (let i = 0; i < 6; i++) {
    const a = rot + (i / 6) * Math.PI * 2;
    pts.push([cx + Math.cos(a) * rx, cy + Math.sin(a) * ry]);
  }
  const outPts = pts.map(([x, y]) => {
    const dx = x - cx, dy = y - cy;
    const len = Math.hypot(dx, dy) || 1;
    return [x + (dx / len) * 1.1, y + (dy / len) * 1.1];
  });
  buf.poly(outPts, C.INK);

  // Divisão limpa de espelho: topo-esquerda luminoso, base-direita azul-abissal
  buf.poly([pts[0], pts[1], pts[2], [cx, cy]], C.IC1);
  buf.poly([pts[2], pts[3], pts[4], [cx, cy]], C.IC4);
  buf.poly([pts[4], pts[5], pts[0], [cx, cy]], C.CL0);

  // UMA faixa diagonal espelhada larga cortando o hexágono
  applyMirrorRefraction(buf, cx - rx - 1, cy - ry - 1, cx + rx + 1, cy + ry + 1, CRYSTAL_COLS, 0.5, Math.max(4.5, rx * 0.8), -0.68);

  // Aro externo cristalino nítido
  for (let i = 0; i < 6; i++) {
    const a = pts[i], b = pts[(i + 1) % 6];
    const col = i === 3 || i === 4 ? C.IC7 : (i === 2 || i === 5 ? C.CY1 : C.IC4);
    drawLine(buf, a[0], a[1], b[0], b[1], bright > 1.2 ? C.IC7 : col);
  }
  // Núcleo facetado interno limpo
  buf.rect(Math.round(cx - 1), Math.round(cy - 1), Math.round(cx + 2), Math.round(cy + 2), bright >= 1.2 ? C.IC7 : C.CY2);
}

// Floco/estilhaço de gelo compacto em clusters 2x1/2x2 (zero speckle 1px!)
function drawShard(buf, x, y, size, type = 0, bright = true) {
  const rx = Math.round(x);
  const ry = Math.round(y);
  if (rx < 7 || rx > 119 || ry < 7 || ry > 100) return;
  const core = bright ? C.IC7 : C.CY2;
  const mid = bright ? C.CY1 : C.IC3;

  if (size >= 2) {
    buf.rect(rx - 1, ry - 1, rx + 2, ry + 2, mid);
    buf.rect(rx - 1, ry - 1, rx + 1, ry + 1, core);
  } else if (type % 2 === 0) {
    buf.rect(rx, ry, rx + 2, ry + 2, mid);
    buf.rect(rx, ry, rx + 2, ry + 1, core);
  } else {
    buf.rect(rx, ry - 1, rx + 2, ry + 2, mid);
    buf.rect(rx, ry - 1, rx + 2, ry + 1, core);
  }
}

// Névoa congelante orgânica em ondas suaves (sem ruído por pixel)
function drawFrostMistRibbon(buf, pts, widths, cols, phase) {
  for (let i = 0; i < pts.length - 1; i++) {
    const a = pts[i];
    const b = pts[i + 1];
    const steps = Math.max(4, Math.ceil(Math.hypot(b[0] - a[0], b[1] - a[1]) * 1.5));
    for (let s = 0; s <= steps; s++) {
      const u = s / steps;
      const g = (i + u) / (pts.length - 1);
      const x = a[0] + (b[0] - a[0]) * u;
      const y = a[1] + (b[1] - a[1]) * u + Math.sin(g * Math.PI * 2.5 + phase) * 1.2;
      const r = widths[i] + (widths[i + 1] - widths[i]) * u;
      const cIdx = Math.min(cols.length - 1, Math.floor(g * cols.length));
      const x0 = Math.floor(x - r), x1 = Math.ceil(x + r);
      const y0 = Math.floor(y - r * 0.55), y1 = Math.ceil(y + r * 0.55);
      for (let py = y0; py <= y1; py++) {
        for (let px = x0; px <= x1; px++) {
          if (px < 7 || px > 120 || py < 7 || py > Y_FOOT) continue;
          const dx = (px - x) / Math.max(0.5, r);
          const dy = (py - y) / Math.max(0.5, r * 0.55);
          if (dx * dx + dy * dy <= 1.0) {
            const top = dy < -0.25 ? Math.min(cols.length - 1, cIdx + 1) : cIdx;
            buf.pset(px, py, cols[top]);
          }
        }
      }
    }
  }
}

// ─── Definição das 17 poses ───
// q0-3 : PARADO (respiração régia, orbe vivo, alabarda vertical ao lado esquerdo)
// q4-9 : DESLIZE SOBRE TRILHA DE GEADA (tronco altivo imóvel, placas cristalinas formando e rachando)
// q10-15: DECRETO DA GELEIRA (alabarda cravada em pé! prismas -> lente -> feixe -> muralha de 3 icebergs -> pó de diamante)
// q16  : DANO
function getPose(f) {
  const p = {
    frame: f,
    phase: (f / 17) * Math.PI * 2,
    cx: 58,
    bob: 0,
    lean: 0,
    headX: 0,
    headY: 0,
    legBack: [51, 102],
    legFront: [66, 102],
    liftBack: 0,
    liftFront: 0,
    capeSwing: 0,
    capeLift: 0,
    orbOff: [0, 0],
    orbPulse: 0,
    handL: [83, 59],      // mão esquerda (no lado direito do sprite, conjuração!)
    handR: [35, 63],      // mão direita (empunha alabarda à esquerda!)
    openPalm: false,
    wpnAngle: -1.64,
    wpnLenBack: 35,
    wpnLenFront: 36,
    wpnBehindCrown: true,
    halberdPlanted: false,
    plantedX: 25,
    beardSwing: 0,
    glidePhase: -1,       // 0..5 durante q4..q9
    spellPhase: 0,        // 1=q10, 2=q11, 3=q12, 4=q13, 5=q14, 6=q15
    crownBlaze: 0,
    hit: false,
    frontMistBoost: 0,
    showOrb: true,
    refractShift: 0,
  };

  if (f <= 3) {
    // PARADO (4 quadros distintos: respiração régia + manto e névoa vivos)
    const cyc = f;
    const ang = (cyc / 4) * Math.PI * 2;
    p.bob = [0, -1, 0, 1][cyc];
    p.headY = [0, -1, -1, 0][cyc];
    p.lean = [0, 0, 1, 0][cyc];
    p.capeSwing = [0, 3, 5, 2][cyc];
    p.capeLift = [0, 1, 2, 0][cyc];
    p.beardSwing = [0, 0.8, 1.6, 0.4][cyc];
    p.orbOff = [Math.round(Math.sin(ang) * 1.4), [0, -2, -1, 1][cyc]];
    p.orbPulse = [0.25, 0.85, 1.05, 0.45][cyc];
    p.handL = [82 + p.orbOff[0], 60 + p.bob + [0, -1, 0, 1][cyc]];
    p.handR = [35, 63 + p.bob];
    p.wpnAngle = [-1.64, -1.68, -1.65, -1.61][cyc];
    p.refractShift = [0, 1.5, 3, 1.5][cyc];
  } else if (f <= 9) {
    // DESLIZE IMPERIOSO SOBRE TRILHA DE GEADA (q4-q9)
    // Tronco quase imóvel e altivo, pernas compostas sobre placas de gelo que se formam e racham!
    const k = f - 4;
    const t = (k / 6) * Math.PI * 2;
    p.glidePhase = k;
    p.cx = 56;
    p.bob = [0, -1, -1, 0, -1, 0][k];
    p.lean = 2;
    p.headX = 1;
    p.headY = p.bob;
    // Postura de patinação/deslize nobre (sem passo de caminhada!)
    p.legBack = [45, 100];
    p.legFront = [66, 101];
    p.liftBack = 0;
    p.liftFront = 0;
    p.capeSwing = [10, 14, 17, 15, 11, 8][k];
    p.capeLift = [3, 6, 7, 5, 3, 2][k];
    p.beardSwing = 2.8 + Math.sin(t - 0.6) * 1.4;
    p.handL = [81 + Math.round(Math.cos(t) * 1.2), 58 + p.bob + Math.round(Math.sin(t) * 1.0)];
    p.orbOff = [Math.round(Math.sin(t) * 1.8), Math.round(Math.cos(t * 2) * 1.2) - 1];
    p.orbPulse = 0.65 + 0.35 * Math.sin(t);
    p.handR = [34, 62 + p.bob];
    p.wpnAngle = -1.68 + Math.sin(t) * 0.035; // quase vertical imóvel como cetro real!
    p.wpnLenBack = 34;
    p.wpnLenFront = 36;
    p.frontMistBoost = 0.9;
    p.refractShift = [-4, -1.5, 1, 3.5, 1, -2][k];
  } else if (f === 10) {
    // Q10 RECOLHE: crava base da alabarda-cetro VERTICALMENTE em pé no chão como estandarte real
    p.spellPhase = 1;
    p.cx = 46;
    p.bob = 1;
    p.lean = -1;
    p.headX = 0;
    p.headY = 0;
    p.legBack = [39, 102];
    p.legFront = [54, 102];
    p.capeSwing = 2;
    p.capeLift = 3;
    p.beardSwing = 0.2;
    p.halberdPlanted = true;
    p.plantedX = 20;
    p.handR = [22, 62];
    p.handL = [64, 64];
    p.openPalm = true;
    p.orbOff = [2, -4];
    p.orbPulse = 0.85;
    p.crownBlaze = 0.25;
    p.frontMistBoost = 0.55;
    p.refractShift = -2;
  } else if (f === 11) {
    // Q11 CARREGA: ergue mão esquerda aberta, orbe glacial + 3 prismas hexagonais surgem flutuando!
    p.spellPhase = 2;
    p.cx = 46;
    p.bob = 0;
    p.lean = 0;
    p.headX = 0;
    p.headY = -1;
    p.legBack = [39, 102];
    p.legFront = [54, 102];
    p.capeSwing = 8;
    p.capeLift = 4;
    p.beardSwing = 1.6;
    p.halberdPlanted = true;
    p.plantedX = 20;
    p.handR = [22, 61];
    p.handL = [65, 52];
    p.openPalm = true;
    p.orbOff = [4, -1];
    p.orbPulse = 1.25;
    p.crownBlaze = 0.6;
    p.frontMistBoost = 0.7;
    p.refractShift = 0.5;
  } else if (f === 12) {
    // Q12 AVISO/SEGURA: postura ereta régia, nevasca sopra manto p/ trás, olhos/coroa #f6fafc,
    // prismas formam GRANDE brasão/lente geométrica de refração glacial diante da mão!
    p.spellPhase = 3;
    p.cx = 45;
    p.bob = -2;
    p.lean = -1;
    p.headX = 0;
    p.headY = -2;
    p.legBack = [38, 102];
    p.legFront = [53, 102];
    p.capeSwing = 16;
    p.capeLift = 7;
    p.beardSwing = 3.2;
    p.halberdPlanted = true;
    p.plantedX = 20;
    p.handR = [22, 60];
    p.handL = [63, 50];
    p.openPalm = true;
    p.showOrb = false; // orbe absorvido para o núcleo da grande lente prismática!
    p.crownBlaze = 1.0;
    p.frontMistBoost = 0.95;
    p.refractShift = 2.5;
  } else if (f === 13) {
    // Q13 GOLPE/SMEAR: palma dispara feixe cortante de luz ártica pela lente (alabarda CRAVADA EM PÉ!)
    p.spellPhase = 4;
    p.cx = 46;
    p.bob = 1;
    p.lean = 2;
    p.headX = 2;
    p.headY = 0;
    p.legBack = [38, 102];
    p.legFront = [56, 102];
    p.capeSwing = 17;
    p.capeLift = 7;
    p.beardSwing = 3.4;
    p.halberdPlanted = true;
    p.plantedX = 20;
    p.handR = [22, 61];
    p.handL = [68, 52];
    p.openPalm = true;
    p.showOrb = false;
    p.crownBlaze = 0.9;
    p.frontMistBoost = 1.0;
    p.refractShift = 4;
  } else if (f === 14) {
    // Q14 IMPACTO: ruptura colossal — muralha escalonada de 3 icebergs facetados translúcidos!
    p.spellPhase = 5;
    p.cx = 45;
    p.bob = 0;
    p.lean = 1;
    p.headX = 1;
    p.headY = 0;
    p.legBack = [38, 102];
    p.legFront = [55, 102];
    p.capeSwing = 18;
    p.capeLift = 7;
    p.beardSwing = 3.5;
    p.halberdPlanted = true;
    p.plantedX = 20;
    p.handR = [22, 61];
    p.handL = [66, 51];
    p.openPalm = true;
    p.showOrb = false;
    p.crownBlaze = 0.85;
    p.frontMistBoost = 1.0;
    p.refractShift = 5;
  } else if (f === 15) {
    // Q15 VOLTA: recolhe a mão com frieza real enquanto a geleira vira pó de diamante e névoa rasteira
    p.spellPhase = 6;
    p.cx = 50;
    p.bob = 0;
    p.lean = 0;
    p.headX = 0;
    p.headY = 0;
    p.legBack = [43, 102];
    p.legFront = [59, 102];
    p.capeSwing = 8;
    p.capeLift = 3;
    p.beardSwing = 1.1;
    p.halberdPlanted = true;
    p.plantedX = 26;
    p.handR = [28, 63];
    p.handL = [72, 60];
    p.openPalm = false;
    p.orbOff = [0, -2];
    p.orbPulse = 0.45;
    p.crownBlaze = 0.2;
    p.frontMistBoost = 0.6;
    p.refractShift = 1;
  } else if (f === 16) {
    // Q16 DANO (recuo violento, guarda aberta, faíscas de gelo quebrado)
    p.cx = 54;
    p.bob = 3;
    p.lean = -4;
    p.headX = -3;
    p.headY = 2;
    p.legBack = [44, 102];
    p.legFront = [64, 102];
    p.capeSwing = -6;
    p.capeLift = 5;
    p.beardSwing = 3.0;
    p.handL = [77, 65];
    p.orbOff = [3, 2];
    p.orbPulse = 0.45;
    p.handR = [36, 66];
    p.wpnAngle = -2.38;
    p.wpnLenBack = 22;
    p.wpnLenFront = 36;
    p.hit = true;
    p.frontMistBoost = 0.35;
    p.refractShift = 7;
  }

  return p;
}

// ─── Sub-camadas ───

// 1) Manto traseiro azul-abissal & névoa de fundo (com clamp seguro >= 7 para zero clip!)
function drawBackCapeAndAura(p) {
  const b = newLayer();
  const sx = p.cx + p.lean;
  const sy = 48 + p.bob;
  const sw = p.capeSwing;
  const lift = p.capeLift;

  // Névoa congelante atrás da barra
  drawFrostMistRibbon(
    b,
    [
      [clampX(sx - 24 - sw * 0.45), 98],
      [clampX(sx - 10 - sw * 0.25), 96 - lift * 0.3],
      [clampX(sx + 6), 97],
      [clampX(sx + 18), 96 - p.frontMistBoost * 2],
    ],
    [3.6, 4.2, 3.4, 3.0],
    [C.CL1, C.CL3, C.IC2],
    p.phase
  );

  // Fluxo extra de nevasca traseira durante o deslize (q4-q9) ou decreto (q12-q14)
  if (p.glidePhase >= 0 || p.spellPhase === 3 || p.spellPhase === 4 || p.spellPhase === 5) {
    const kPhase = p.glidePhase >= 0 ? (p.glidePhase / 6) * Math.PI * 2 : p.phase * 2;
    const wy = 56 + p.bob + Math.sin(kPhase) * 2.5;
    drawFrostMistRibbon(
      b,
      [
        [clampX(sx - 29 - sw * 0.45), wy + 12],
        [clampX(sx - 21 - sw * 0.25), wy + 3],
        [clampX(sx - 13), wy - 5],
      ],
      [3.0, 2.5, 1.7],
      [C.CL2, C.IC3, C.IC5],
      kPhase
    );
  } else {
    const swirlY = 58 + p.bob + Math.sin(p.phase * 2) * 3;
    drawFrostMistRibbon(
      b,
      [
        [clampX(sx - 20 - sw * 0.3), swirlY + 12],
        [clampX(sx - 17 - sw * 0.2), swirlY + 2],
        [clampX(sx - 12), swirlY - 8],
      ],
      [3.0, 2.5, 1.8],
      [C.CL2, C.IC2, C.IC4],
      p.phase + 1.2
    );
  }

  // Manto longo azul-abissal com bordas esquerda clampadas em >= 7 (nunca clipa em q12/q14!)
  const topL = [clampX(sx - 13), sy - 2];
  const topR = [sx + 10, sy - 1];
  const midL = [clampX(sx - 21 - sw * 0.42), 72 + p.bob * 0.5 - lift * 0.4];
  const midR = [sx + 11, 74 + p.bob * 0.5];
  const bot1 = [clampX(sx - 28 - sw * 0.78), 94 - lift];
  const bot2 = [clampX(sx - 23 - sw * 0.65), 100 - lift * 0.6];
  const bot3 = [clampX(sx - 17 - sw * 0.55), 95 - lift * 0.3];
  const bot4 = [clampX(sx - 11 - sw * 0.40), 101 - lift * 0.2];
  const bot5 = [clampX(sx - 4 - sw * 0.22), 95];
  const bot6 = [sx + 5, 100];
  const bot7 = [sx + 14, 94];

  b.poly([topL, topR, midR, bot7, bot6, bot5, bot4, bot3, bot2, bot1, midL], C.CL0);

  // Dobras escultóricas ricas
  b.poly([topL, [sx - 7, sy], [clampX(sx - 14 - sw * 0.35), 73], bot1, midL], C.CL2);
  b.poly([[sx - 8, sy], [sx - 1, sy + 2], [clampX(sx - 8 - sw * 0.3), 95], bot3, bot2, [clampX(sx - 15 - sw * 0.35), 75]], C.CL0);
  b.poly([[sx - 2, sy + 2], [sx + 5, sy + 2], [clampX(sx - 2 - sw * 0.18), 96], bot4, bot3], C.CL1);
  b.poly([[sx + 4, sy + 2], [sx + 10, sy + 2], bot6, bot5, [clampX(sx - 1 - sw * 0.14), 78]], C.CL0);

  // Rim light ártico na borda esquerda da capa
  drawLine(b, topL[0] + 1, topL[1] + 2, midL[0] + 2, midL[1], C.CL4);
  drawLine(b, midL[0] + 2, midL[1], bot1[0] + 3, bot1[1] - 2, C.CL3);
  drawLine(b, midL[0] + 1, midL[1], bot1[0] + 2, bot1[1] - 3, C.CL5);

  // Barra congelada com pingentes discretos
  const hemPts = [bot1, bot2, bot3, bot4, bot5, bot6, bot7];
  for (let i = 0; i < hemPts.length - 1; i++) {
    drawLine(b, hemPts[i][0], hemPts[i][1] - 1, hemPts[i + 1][0], hemPts[i + 1][1] - 1, C.CL3);
    if (i % 2 === 0) {
      b.pset(Math.round(hemPts[i][0]), Math.round(hemPts[i][1]), C.IC4);
      b.pset(Math.round(hemPts[i][0] + 1), Math.round(hemPts[i][1] - 1), C.IC5);
    }
  }
  drawLine(b, clampX(sx - 13 - sw * 0.3), 74, bot3[0], bot3[1] - 1, C.INK);

  // Flocos compactos atrás
  for (let i = 0; i < 2; i++) {
    const a = p.phase * (i % 2 ? 1 : -1) + i * 2.4;
    const fx = clampX(sx - 20 + Math.cos(a) * 5 - sw * 0.25);
    const fy = 42 + i * 24 + Math.sin(a * 1.5) * 3;
    drawShard(b, fx, fy, 1, 0, i === 0);
  }

  return b;
}

// 1b) Placas de geada cristalina atrás/sob as botas (Deslize Imperioso q4-9 e anel q10-15)
function drawGroundFrostLayer(p) {
  const b = newLayer();

  if (p.glidePhase >= 0) {
    // Ciclo contínuo de placas de geada que se formam sob a proa e racham para trás!
    const k = p.glidePhase;
    const scroll = (k / 6) * 18;

    // Fita de névoa gelada rasteira atrás da trilha
    drawFrostMistRibbon(
      b,
      [[14, 101], [30, 102], [48, 102], [68, 102], [80, 101]],
      [2.0, 2.5, 2.2, 2.2, 1.4],
      [C.CL2, C.IC2, C.IC4, C.IC5],
      (k / 6) * Math.PI * 2
    );

    // 4 placas hexagonais facetadas deslizantes: formam na frente, firmam sob botas, racham atrás
    for (let i = 0; i < 4; i++) {
      const px = 83 - ((i * 18 + scroll) % 72);
      const pw = i === 0 ? 8.5 : 9.5;
      const cracked = px < 39;
      const topY = cracked ? 99 : 98;

      if (!cracked) {
        // Placa íntegra brilhante com bisel azul-abissal e fio #f6fafc
        b.poly([
          [clampX(px - pw), Y_FOOT],
          [clampX(px - pw * 0.72), topY],
          [clampX(px + pw * 0.72), topY],
          [clampX(px + pw), Y_FOOT],
        ], C.IC1);
        b.poly([
          [clampX(px - pw * 0.72), topY],
          [clampX(px + pw * 0.72), topY],
          [clampX(px + pw * 0.48), Y_FOOT - 1],
          [clampX(px - pw * 0.48), Y_FOOT - 1],
        ], C.IC5);
        drawLine(b, clampX(px - pw * 0.68), topY, clampX(px + pw * 0.68), topY, C.IC7);
        drawLine(b, clampX(px - pw * 0.18), topY, clampX(px + pw * 0.16), Y_FOOT, C.CL0);
      } else {
        // Placa traseira rachando em duas cunhas inclinadas + fenda escura
        const gap = (39 - px) * 0.18;
        b.poly([
          [clampX(px - pw - gap), Y_FOOT],
          [clampX(px - pw * 0.52 - gap), topY - 2],
          [clampX(px - 1 - gap), topY + 1],
          [clampX(px - 2 - gap), Y_FOOT],
        ], C.IC3);
        drawLine(b, clampX(px - pw * 0.52 - gap), topY - 2, clampX(px - 1 - gap), topY + 1, C.IC7);

        b.poly([
          [clampX(px + 1 + gap), Y_FOOT],
          [clampX(px + 2 + gap), topY],
          [clampX(px + pw * 0.68 + gap), topY + 1],
          [clampX(px + pw + gap), Y_FOOT],
        ], C.IC1);
        drawLine(b, clampX(px + 2 + gap), topY, clampX(px + pw * 0.68 + gap), topY + 1, C.IC5);
      }
    }

    // Estilhaços de geada saltando da cauda (mais fortes em q5 e q8!)
    if (k === 1 || k === 4) {
      drawShard(b, 18, 93, 2, 0, true);
      drawShard(b, 31, 91, 1, 1, false);
      drawShard(b, 77, 94, 1, 0, true);
    } else {
      drawShard(b, 24 + (k % 3) * 3, 94 - (k % 2) * 2, 1, k % 2, k % 2 === 0);
      drawShard(b, 14 + (k % 2) * 4, 96, 1, 1, false);
    }
  } else if (p.spellPhase === 1) {
    // Q10: anel concêntrico de geada mais amplo se espalhando da sola & base da alabarda cravada
    b.poly([
      [9, Y_FOOT],
      [14, 99],
      [46, 98],
      [81, 99],
      [86, Y_FOOT],
    ], C.IC2);
    b.poly([
      [14, 99],
      [46, 98],
      [81, 99],
      [75, Y_FOOT - 1],
      [18, Y_FOOT - 1],
    ], C.IC5);
    drawLine(b, 14, 99, 80, 99, C.IC7);
    drawLine(b, 17, 102, 76, 102, C.CL0);
    // Coroa de pequenos dentes no ponto onde a haste perfura o chão
    drawCrystal(b, p.plantedX - 4, Y_FOOT, p.plantedX - 9, 93, 2.1, { lit: C.IC6, sh: C.IC1 });
    drawCrystal(b, p.plantedX + 4, Y_FOOT, p.plantedX + 9, 94, 2.1, { lit: C.IC5, sh: C.IC1 });
  } else if (p.spellPhase === 2 || p.spellPhase === 3) {
    // Q11-Q12: placas rúnicas sob a alabarda cravada + selo geométrico no piso sob os prismas
    const len = p.spellPhase === 3 ? 116 : 104;
    b.poly([
      [15, Y_FOOT],
      [19, 100],
      [len - 4, 100],
      [len, Y_FOOT],
    ], C.IC1);
    drawLine(b, 19, 100, len - 4, 100, p.spellPhase === 3 ? C.IC7 : C.CY1);
    for (let x = 58; x < len - 6; x += 12) {
      drawLine(b, x, 100, x + 5, Y_FOOT, C.CL0);
    }
    if (p.spellPhase === 3) {
      drawLine(b, 62, 101, 106, 101, C.IC7);
      drawCrystal(b, p.plantedX - 4, Y_FOOT, p.plantedX - 9, 94, 2.0, { lit: C.IC6, sh: C.IC1 });
      drawCrystal(b, p.plantedX + 4, Y_FOOT, p.plantedX + 9, 94, 2.0, { lit: C.IC5, sh: C.IC1 });
    }
  } else if (p.spellPhase === 4) {
    // Q13: TODO o chão à frente congela instantaneamente em crosta serrilhada brilhante!
    b.poly([
      [16, Y_FOOT],
      [20, 100],
      [50, 99],
      [62, 97],
      [121, 97],
      [122, Y_FOOT],
    ], C.IC2);
    b.poly([
      [54, 99],
      [62, 97],
      [120, 97],
      [118, 100],
      [52, 101],
    ], C.IC6);
    drawLine(b, 58, 97, 120, 97, C.IC7);
    drawLine(b, 52, 101, 120, 101, C.CL0);
    for (let x = 60; x <= 116; x += 9) {
      drawLine(b, x, 97, x + 3, Y_FOOT, C.CL0);
    }
  } else if (p.spellPhase === 5) {
    // Q14: base sólida de geleira rachada prendendo os 3 icebergs monumentais
    b.poly([
      [15, Y_FOOT],
      [19, 100],
      [58, 98],
      [121, 98],
      [122, Y_FOOT],
    ], C.CL0);
    drawLine(b, 19, 100, 58, 98, C.IC5);
    drawLine(b, 58, 98, 120, 98, C.IC7);
  } else if (p.spellPhase === 6) {
    // Q15: gelo residual rachando e derretendo em névoa
    b.poly([
      [20, Y_FOOT],
      [24, 101],
      [114, 100],
      [118, Y_FOOT],
    ], C.IC1);
    drawLine(b, 26, 101, 112, 100, C.IC5);
  }

  return b;
}

// 2) Perna (fundo ou frente) com sabaton pesado bem legível em Y=103
function drawLeg(p, isFront) {
  const b = newLayer();
  const hipX = p.cx + (isFront ? 3 : -4) + Math.round(p.lean * 0.2);
  const hipY = 73 + p.bob;
  const foot = isFront ? p.legFront : p.legBack;
  const ankleX = foot[0];
  const ankleY = foot[1] - 4;
  const knee = P.ik(hipX, hipY, ankleX, ankleY, 13.5, 13.5, 1);

  const ramp = isFront ? RAMP_ARMOR_FG : RAMP_ARMOR_BG;

  P.solid(b, [
    P.cap(hipX, hipY, knee[0], knee[1], 5.6, 4.7),
    P.cap(knee[0], knee[1], ankleX, ankleY, 4.5, 3.8),
  ], ramp, { k: 0.9, ambient: 0.28, light: [-0.55, -0.65, 0.55] });

  // Sabaton pesado de cristal plantado em Y_FOOT (103) ou sobre placa de geada no deslize
  const lift = isFront ? p.liftFront : p.liftBack;
  const fy = Math.min(Y_FOOT, foot[1] + 1 - lift);
  const fx = ankleX;

  b.poly([
    [fx - 4, fy - 6],
    [fx + 3, fy - 6],
    [fx + 9, fy - 1],
    [fx + 10, fy],
    [fx - 5, fy],
  ], isFront ? C.IC1 : C.CL1);
  b.poly([
    [fx - 2, fy - 6],
    [fx + 3, fy - 6],
    [fx + 8, fy - 1],
    [fx - 1, fy - 2],
  ], isFront ? C.IC4 : C.IC2);
  drawLine(b, fx + 2, fy - 5, fx + 8, fy - 1, isFront ? C.IC7 : C.IC3);
  drawLine(b, fx - 5, fy, fx + 9, fy, isFront ? C.SL0 : C.INK);
  drawLine(b, fx - 4, fy - 5, fx + 4, fy - 5, C.INK);

  // Joelheira facetada
  if (isFront) {
    drawCrystal(b, knee[0] + 1, knee[1] + 1, knee[0] + 6, knee[1] - 4, 2.8, { lit: C.IC5, litHi: C.IC7, sh: C.IC1, crease: true });
  } else {
    drawCrystal(b, knee[0], knee[1] + 1, knee[0] + 4, knee[1] - 3, 2.4, { dark: true });
  }

  // Vinco frontal da greva
  drawLine(b, knee[0] + 2, knee[1] + 2, ankleX + 2, ankleY - 1, isFront ? C.CY1 : C.IC2);
  drawLine(b, knee[0] - 2, knee[1] + 1, ankleX - 2, ankleY - 1, C.INK);

  return b;
}

// 3) Braço de fundo (estende mão esquerda canalizando orbe ou comandando o feitiço)
function drawBackArm(p) {
  const b = newLayer();
  const shX = p.cx + p.lean + 9;
  const shY = 51 + p.bob;
  const handX = p.handL[0];
  const handY = p.handL[1];
  const elb = P.ik(shX, shY, handX, handY, 13, 12, -1);

  P.solid(b, [
    P.cap(shX, shY, elb[0], elb[1], 4.5, 3.8),
    P.cap(elb[0], elb[1], handX, handY, 3.6, 3.0),
  ], RAMP_CLOAK_BG, { k: 0.9, ambient: 0.28, light: [-0.55, -0.65, 0.55] });

  // Manopla/bracelete de cristal
  P.solid(b, [
    P.cap(
      P.lerp(elb[0], handX, 0.42),
      P.lerp(elb[1], handY, 0.42),
      P.lerp(elb[0], handX, 0.92),
      P.lerp(elb[1], handY, 0.92),
      4.1, 3.6
    ),
  ], RAMP_ARMOR_BG, { k: 0.7, ambient: 0.3 });

  if (p.openPalm) {
    // Mão aberta imperiosa espalmada comandando prismas/feixe!
    b.poly([
      [handX - 2, handY - 2],
      [handX + 2, handY - 5],
      [handX + 3, handY - 3],
      [handX + 5, handY - 3],
      [handX + 5, handY + 1],
      [handX + 2, handY + 3],
      [handX - 2, handY + 2],
    ], C.IC3);
    drawLine(b, handX + 1, handY - 4, handX + 4, handY - 2, C.IC7);
    drawLine(b, handX + 2, handY - 1, handX + 5, handY, C.CY2);
    b.pset(Math.round(handX + 2), Math.round(handY + 1), C.IC6);
  } else {
    P.solid(b, [P.ell(handX, handY, 3.2, 2.6, -0.2)], [C.CL0, C.IC0, C.IC1, C.IC3], { ambient: 0.3 });
    b.pset(Math.round(handX + 2), Math.round(handY - 1), C.CY1);
  }

  return b;
}

// 4) Tronco, sobretudo frontal, couraça facetada COM REFRAÇÃO ESPELHADA DIAGONAL e cinto
function drawTorsoAndArmor(p) {
  const b = newLayer();
  const cx = p.cx + p.lean;
  const by = 49 + p.bob;
  const hipY = 71 + p.bob;
  const skirtSway = Math.round(p.capeSwing * 0.22);

  // Aba esquerda do sobretudo (azul-abissal profundo)
  b.poly([
    [cx - 11, hipY - 1],
    [cx - 3, hipY],
    [clampX(cx - 5 - skirtSway), 95],
    [clampX(cx - 14 - skirtSway), 92],
  ], C.CL1);
  b.poly([
    [cx - 11, hipY - 1],
    [cx - 7, hipY],
    [clampX(cx - 10 - skirtSway), 92],
    [clampX(cx - 14 - skirtSway), 92],
  ], C.CL2);
  drawLine(b, cx - 11, hipY, clampX(cx - 13 - skirtSway), 91, C.CL4);

  // Aba direita
  b.poly([
    [cx + 4, hipY],
    [cx + 12, hipY - 1],
    [cx + 13 - skirtSway * 0.4, 93],
    [cx + 5 - skirtSway * 0.4, 95],
  ], C.CL1);
  b.poly([
    [cx + 8, hipY],
    [cx + 12, hipY - 1],
    [cx + 13 - skirtSway * 0.4, 92],
    [cx + 9 - skirtSway * 0.4, 93],
  ], C.CL2);

  // Tabardo central longo com bordado rúnico glacial
  const tabL = cx - 4;
  const tabR = cx + 6;
  const tabBotX = cx + 1 - Math.round(skirtSway * 0.5);
  b.poly([
    [tabL, hipY],
    [tabR, hipY],
    [tabBotX + 5, 93],
    [tabBotX, 97],
    [tabBotX - 5, 93],
  ], C.CL0);
  b.poly([
    [tabL + 1, hipY + 1],
    [tabR - 1, hipY + 1],
    [tabBotX + 3, 91],
    [tabBotX, 94],
    [tabBotX - 3, 91],
  ], C.CL1);
  drawLine(b, tabL + 1, hipY + 2, tabBotX - 3, 91, C.SL2);
  drawLine(b, tabR - 1, hipY + 2, tabBotX + 3, 91, C.SL2);
  for (let ry = hipY + 5; ry <= 86; ry += 7) {
    const rx = Math.round(P.lerp(cx + 1, tabBotX, (ry - hipY) / 27));
    b.rect(rx - 1, ry, rx + 1, ry + 2, C.CY1);
    b.rect(rx - 1, ry + 2, rx + 1, ry + 3, C.CY0);
  }
  drawLine(b, tabL, hipY + 1, tabBotX - 5, 93, C.INK);
  drawLine(b, tabR, hipY + 1, tabBotX + 5, 93, C.INK);

  // Tórax orgânico com P.solid
  P.solid(b, [
    P.cap(cx, by + 2, cx, hipY - 2, 13.5, 10.5),
    P.ell(cx + 2, by + 6, 13, 8, -0.05),
  ], RAMP_CLOAK_FG, { k: 1.0, ambient: 0.25, light: [-0.55, -0.65, 0.55] });

  // Couraça de cristal glacial em placas facetadas
  b.poly([
    [cx - 10, by + 1],
    [cx + 12, by + 1],
    [cx + 10, by + 14],
    [cx + 1, by + 19],
    [cx - 9, by + 14],
  ], C.IC1);
  b.poly([
    [cx - 10, by + 2],
    [cx + 1, by + 2],
    [cx + 1, by + 18],
    [cx - 8, by + 13],
  ], C.IC3);
  b.poly([
    [cx - 9, by + 3],
    [cx - 1, by + 3],
    [cx, by + 10],
    [cx - 7, by + 9],
  ], C.IC5);
  b.poly([
    [cx + 2, by + 2],
    [cx + 12, by + 2],
    [cx + 10, by + 13],
    [cx + 2, by + 18],
  ], C.IC0);
  b.poly([
    [cx + 3, by + 4],
    [cx + 10, by + 4],
    [cx + 9, by + 10],
    [cx + 3, by + 12],
  ], C.IC2);

  // **Polimento v2: Faixa diagonal limpa de refração espelhada na couraça (#2b3d63 <-> #8cc4e8 <-> #f6fafc)!**
  applyMirrorRefraction(b, cx - 9, by + 2, cx + 11, by + 17, CRYSTAL_COLS, p.refractShift, 6.2, 0.72);

  drawLine(b, cx + 1, by + 2, cx + 1, by + 18, C.INK);
  drawLine(b, cx, by + 2, cx, by + 17, C.IC6);
  drawLine(b, cx - 8, by + 13, cx + 1, by + 18, C.INK);
  drawLine(b, cx + 1, by + 18, cx + 10, by + 13, C.INK);

  // Broche / núcleo glacial safira no esterno
  b.poly([
    [cx + 1, by + 5],
    [cx + 5, by + 9],
    [cx + 1, by + 13],
    [cx - 3, by + 9],
  ], C.INK);
  b.poly([
    [cx + 1, by + 6],
    [cx + 4, by + 9],
    [cx + 1, by + 12],
    [cx - 2, by + 9],
  ], C.SP1);
  b.pset(cx + 1, by + 8, C.IC7);
  b.pset(cx + 1, by + 9, p.crownBlaze >= 0.8 ? C.IC7 : C.CY1);
  b.pset(cx, by + 9, C.CY2);
  b.pset(cx + 2, by + 9, C.CY0);

  // Escarcelas laterais facetadas
  drawCrystal(b, cx - 10, hipY - 1, cx - 15, hipY + 13, 3.6, { lit: C.IC4, sh: C.IC0, crease: true, refract: true, refractShift: p.refractShift });
  drawCrystal(b, cx + 10, hipY - 1, cx + 15, hipY + 12, 3.6, { lit: C.IC3, sh: C.IC0, crease: true, refract: true, refractShift: p.refractShift + 3 });

  // Cinto metálico + fivela octagonal
  b.rect(cx - 10, hipY - 4, cx + 12, hipY, C.SL0);
  drawLine(b, cx - 10, hipY - 4, cx + 11, hipY - 4, C.INK);
  drawLine(b, cx - 10, hipY - 3, cx + 11, hipY - 3, C.SL2);
  drawLine(b, cx - 10, hipY, cx + 11, hipY, C.INK);
  b.rect(cx - 2, hipY - 5, cx + 5, hipY + 1, C.INK);
  b.rect(cx - 1, hipY - 4, cx + 4, hipY, C.SL3);
  b.rect(cx, hipY - 3, cx + 3, hipY - 1, C.SP1);
  b.pset(cx + 1, hipY - 2, C.CY2);

  // Ombreira traseira (lado direito, +X) com refração espelhada limpa
  drawCrystal(b, cx + 11, by + 3, cx + 22, by - 9, 4.2, { dark: true, crease: true, refract: true, refractShift: p.refractShift + 2, refractWidth: 4.5 });
  drawCrystal(b, cx + 13, by + 6, cx + 24, by + 1, 3.0, { dark: true, crease: true });
  P.solid(b, [P.ell(cx + 11, by + 3, 6.2, 4.6, 0.25)], RAMP_ARMOR_BG, { k: 0.7, ambient: 0.28 });
  applyMirrorRefraction(b, cx + 6, by - 1, cx + 16, by + 6, CRYSTAL_COLS, p.refractShift + 1.5, 4.8, 0.72);
  drawLine(b, cx + 7, by + 6, cx + 16, by + 5, C.INK);

  // Flash frio de impacto no dano (q16)
  if (p.hit) {
    b.poly([[cx - 4, by + 4], [cx + 6, by + 8], [cx + 2, by + 13], [cx - 6, by + 9]], C.IC7);
    b.pset(cx - 5, by + 3, C.CY2);
    b.pset(cx + 7, by + 7, C.CY2);
  }

  return b;
}

// 5) Gola larga de pele nevada, Rosto SOMBRIO com olhos ciano penetrantes, Barba trançada, Coroa assimétrica espelhada
function drawHeadCrownAndBeard(p) {
  const b = newLayer();
  const cx = p.cx + p.lean + p.headX;
  const collarY = 47 + p.bob;
  const headY = 40 + p.bob + p.headY;

  // ── Gola larga de pele nevada ──
  const furBlobs = [
    [-14, 1, 5.0, 4.2],
    [-10, -2, 4.8, 4.0],
    [-5, -3, 4.6, 3.6],
    [1, -3, 4.8, 3.6],
    [7, -2, 4.6, 3.8],
    [12, 0, 4.8, 4.2],
    [15, 2, 4.2, 3.8],
    [-10, 3, 5.2, 3.6],
    [10, 3, 5.2, 3.6],
    [0, 3, 6.5, 3.4],
  ];
  P.solid(b, furBlobs.map(([dx, dy, rx, ry]) => P.ell(cx + dx, collarY + dy, rx, ry)), RAMP_FUR, {
    k: 0.75,
    ambient: 0.34,
    light: [-0.5, -0.7, 0.55],
  });
  for (const [dx, dy] of [[-14, 4], [-9, 5], [-4, 6], [2, 6], [8, 5], [13, 4]]) {
    b.pset(cx + dx, collarY + dy, C.FR0);
    b.pset(cx + dx, collarY + dy - 1, C.FR2);
  }
  for (const [dx, dy] of [[-13, -1], [-7, -2], [-1, -2], [6, -1], [11, 0]]) {
    b.pset(cx + dx, collarY + dy, C.FR4);
  }
  // Sombra fria profunda e vinco separando gola da cabeça/barba
  b.poly([
    [cx - 10, collarY - 4],
    [cx + 11, collarY - 4],
    [cx + 9, collarY + 2],
    [cx - 8, collarY + 2],
  ], C.CL0);
  drawLine(b, cx - 12, collarY - 2, cx + 12, collarY - 2, C.INK);

  // ── Cabeça em sombra profunda virada para a direita 3/4 ──
  b.poly([
    [cx - 5, headY - 6],
    [cx + 7, headY - 5],
    [cx + 8, headY + 1],
    [cx + 6, headY + 5],
    [cx - 2, headY + 6],
    [cx - 6, headY + 3],
  ], C.INK);
  b.poly([
    [cx - 4, headY - 5],
    [cx + 6, headY - 4],
    [cx + 7, headY + 1],
    [cx + 5, headY + 4],
    [cx - 2, headY + 5],
    [cx - 5, headY + 2],
  ], C.FC0);

  // Cabelo nevado lateral esquerda
  P.solid(b, [
    P.cap(cx - 5, headY - 2, cx - 7, headY + 5, 2.5, 2.0),
  ], [C.FR0, C.FR1, C.FR2, C.FR3], { k: 0.6, ambient: 0.35 });
  drawLine(b, cx - 6, headY - 2, cx - 7, headY + 5, C.FR4);

  // Planos sutis de escultura facial em sombra fria
  b.poly([
    [cx - 3, headY - 4],
    [cx + 7, headY - 3],
    [cx + 7, headY + 3],
    [cx + 1, headY + 4],
    [cx - 3, headY + 2],
  ], C.FC1);
  drawLine(b, cx - 2, headY - 2, cx + 7, headY - 2, C.FC0);
  b.rect(cx - 1, headY - 3, cx + 3, headY - 2, C.FC2);
  b.rect(cx + 3, headY + 1, cx + 5, headY + 2, C.FC2);

  // Olhos ciano-gelo penetrantes (intensificam para #f6fafc durante o decreto q12-q14!)
  b.rect(cx - 1, headY - 1, cx + 2, headY + 2, C.FC0);
  b.rect(cx + 4, headY - 1, cx + 7, headY + 2, C.FC0);
  if (p.crownBlaze >= 0.8) {
    // Brilho soberano máximo #f6fafc!
    b.rect(cx - 1, headY, cx + 2, headY + 1, C.IC7);
    b.rect(cx - 1, headY + 1, cx + 2, headY + 2, C.CY2);
    b.rect(cx + 4, headY, cx + 7, headY + 1, C.IC7);
    b.rect(cx + 4, headY + 1, cx + 7, headY + 2, C.CY2);
  } else {
    b.rect(cx - 1, headY, cx + 1, headY + 1, C.IC7);
    b.rect(cx - 1, headY + 1, cx + 1, headY + 2, C.CY1);
    b.rect(cx + 4, headY, cx + 6, headY + 1, C.IC7);
    b.rect(cx + 4, headY + 1, cx + 6, headY + 2, C.CY1);
  }

  // ── Barba trançada de geada AFUNILADA EM V orgânica ──
  const bsw = p.beardSwing;
  const tipX = Math.round(cx + 2 - bsw * 0.85);
  const tipY = headY + 23;
  b.poly([
    [cx - 3, headY + 3],
    [cx + 6, headY + 2],
    [cx + 8, headY + 5],
    [cx + 5, headY + 6],
    [cx + 1, headY + 4],
    [cx - 4, headY + 6],
  ], C.INK);
  b.poly([
    [cx - 2, headY + 3],
    [cx + 5, headY + 3],
    [cx + 7, headY + 5],
    [cx + 5, headY + 5],
    [cx + 1, headY + 3],
    [cx - 3, headY + 5],
  ], C.FR3);
  drawLine(b, cx - 1, headY + 3, cx + 6, headY + 3, C.FR4);

  b.poly([
    [cx - 4, headY + 5],
    [cx + 8, headY + 5],
    [cx + 5, headY + 12],
    [tipX + 2, headY + 18],
    [tipX, tipY + 1],
    [tipX - 2, headY + 18],
    [cx - 1, headY + 12],
  ], C.INK);
  b.poly([
    [cx - 3, headY + 5],
    [cx + 7, headY + 5],
    [cx + 4, headY + 12],
    [tipX + 1, headY + 18],
    [tipX, tipY],
    [tipX - 1, headY + 18],
    [cx + 0, headY + 12],
  ], C.FR1);
  b.poly([
    [cx - 3, headY + 5],
    [cx + 3, headY + 5],
    [tipX + 1, headY + 17],
    [tipX, tipY],
    [tipX - 1, headY + 18],
    [cx + 0, headY + 12],
  ], C.FR2);
  b.poly([
    [cx - 2, headY + 6],
    [cx + 2, headY + 6],
    [tipX, tipY - 4],
    [tipX - 1, headY + 13],
  ], C.FR3);
  b.poly([
    [cx - 1, headY + 6],
    [cx + 2, headY + 6],
    [tipX, headY + 12],
  ], C.FR4);
  b.rect(cx - 1, headY + 9, cx + 2, headY + 10, C.FR0);
  b.rect(cx + 2, headY + 11, cx + 4, headY + 12, C.FR0);
  const ry = headY + 16;
  b.rect(tipX - 1, ry, tipX + 2, ry + 1, C.SL3);
  b.rect(tipX - 1, ry + 1, tipX + 2, ry + 2, C.SL0);
  b.poly([[tipX - 1, ry + 2], [tipX + 1, ry + 2], [tipX, tipY]], C.FR3);

  // ── Coroa alta assimétrica de 6 cristais com refração espelhada ──
  const crY = headY - 4;
  b.poly([
    [cx - 7, crY + 1],
    [cx + 8, crY + 1],
    [cx + 9, crY - 2],
    [cx - 8, crY - 2],
  ], C.SL1);
  drawLine(b, cx - 7, crY + 1, cx + 8, crY + 1, C.INK);
  drawLine(b, cx - 8, crY - 2, cx + 9, crY - 2, C.SL3);
  b.pset(cx + 2, crY - 1, C.SP0);
  b.pset(cx + 3, crY - 1, p.crownBlaze >= 0.8 ? C.IC7 : C.CY1);
  b.pset(cx + 3, crY, C.IC7);

  const blaze = p.crownBlaze >= 0.85;
  drawCrystal(b, cx - 5, crY - 1, cx - 10, crY - 10, 2.3, {
    dark: !blaze, lit: blaze ? C.IC6 : undefined, litHi: blaze ? C.IC7 : undefined, ridge: 0.1, crease: true, refract: true, refractShift: p.refractShift,
  });
  drawCrystal(b, cx + 6, crY - 1, cx + 11, crY - 9, 2.2, {
    dark: !blaze, lit: blaze ? C.IC6 : undefined, litHi: blaze ? C.IC7 : undefined, ridge: -0.1, crease: true, refract: true, refractShift: p.refractShift + 2,
  });
  drawCrystal(b, cx - 2, crY - 1, cx - 5, crY - 13, 2.6, {
    lit: blaze ? C.IC7 : C.IC5, litHi: C.IC7, sh: blaze ? C.IC4 : C.IC1, crease: true, refract: true, refractShift: p.refractShift + 1,
  });
  drawCrystal(b, cx + 4, crY - 1, cx + 7, crY - 11, 2.5, {
    lit: blaze ? C.IC7 : C.IC4, litHi: C.IC7, sh: blaze ? C.IC3 : C.IC1, crease: true, refract: true, refractShift: p.refractShift + 3,
  });
  drawCrystal(b, cx - 7, crY, cx - 12, crY - 5, 1.9, {
    lit: blaze ? C.IC6 : C.IC4, litHi: C.IC7, sh: C.IC0, crease: true,
  });
  drawCrystal(b, cx + 1, crY - 1, cx + 2, crY - 15, 3.0, {
    lit: blaze ? C.IC7 : C.IC5, litHi: C.IC7, sh: blaze ? C.IC4 : C.IC2, spec: C.IC7, crease: true, refract: !blaze, refractShift: p.refractShift + 2,
  });

  // Destaque luminoso limpo na coroa em q12 (segura o decreto!)
  if (p.spellPhase === 3) {
    const tx = cx + 2, ty = crY - 15;
    b.rect(tx - 1, ty - 2, tx + 2, ty + 2, C.IC7);
    b.rect(tx - 2, ty - 1, tx + 3, ty + 1, C.CY2);
  }

  return b;
}

// 6) Orbe / Selo cristalino de geada
function drawFrostOrb(p) {
  const b = newLayer();
  if (!p.showOrb) return b;
  const ox = Math.round(p.handL[0] + 3 + p.orbOff[0]);
  const oy = Math.round(p.handL[1] - 8 + p.orbOff[1]);
  const r = 4.2 + p.orbPulse * 1.1;

  for (let i = 0; i < 4; i++) {
    const a = (i / 4) * Math.PI * 2 + p.phase * 2;
    const rx = Math.round(ox + Math.cos(a) * (r + 2.6));
    const ry = Math.round(oy + Math.sin(a) * (r + 2.6));
    b.rect(rx, ry, rx + 2, ry + 1, i % 2 === 0 ? C.IC7 : C.CY1);
  }

  b.poly([
    [ox, oy - r],
    [ox + r * 0.78, oy],
    [ox, oy + r],
    [ox - r * 0.78, oy],
  ], C.CY0);
  b.poly([
    [ox, oy - r],
    [ox, oy + r],
    [ox - r * 0.78, oy],
  ], C.CY1);
  b.poly([
    [ox, oy - r + 1],
    [ox + r * 0.42, oy],
    [ox - r * 0.42, oy],
  ], C.IC7);
  b.pset(ox, oy, C.IC7);
  b.pset(ox, oy - Math.round(r - 1), C.CY2);

  drawLine(b, p.handL[0], p.handL[1] - 1, ox, oy + Math.round(r), C.CY1);
  b.pset(Math.round((p.handL[0] + ox) / 2), Math.round((p.handL[1] + oy + r) / 2), C.IC7);

  return b;
}

// 7) Alabarda-lança glacial facetada longa (no q10-15 CRAVADA VERTICALMENTE EM PÉ no chão!)
function drawHalberd(p) {
  const b = newLayer();
  let tailX, tailY, neckX, neckY, tipX, tipY, ca, sa, nx, ny;

  if (p.halberdPlanted) {
    // Rigorosamente vertical (-PI/2) fincada como estandarte real!
    ca = 0; sa = -1; nx = 1; ny = 0;
    const x = p.plantedX;
    tailX = x; tailY = Y_FOOT - 1;
    neckX = x; neckY = 39;
    tipX = x; tipY = 17;
  } else {
    const hx = p.handR[0];
    const hy = p.handR[1];
    ca = Math.cos(p.wpnAngle);
    sa = Math.sin(p.wpnAngle);
    nx = -sa;
    ny = ca;
    tailX = hx - ca * p.wpnLenBack;
    tailY = hy - sa * p.wpnLenBack;
    neckX = hx + ca * (p.wpnLenFront - 16);
    neckY = hy + sa * (p.wpnLenFront - 16);
    tipX = hx + ca * (p.wpnLenFront + 6);
    tipY = hy + sa * (p.wpnLenFront + 6);
  }

  // Haste metálica com volume
  drawLine(b, tailX - nx * 0.9, tailY - ny * 0.9, neckX - nx * 0.9, neckY - ny * 0.9, C.SL0, 2);
  drawLine(b, tailX, tailY, neckX, neckY, C.SL2, 1.5);
  drawLine(b, tailX + nx * 0.9, tailY + ny * 0.9, neckX + nx * 0.9, neckY + ny * 0.9, C.SL3, 1);

  for (const frac of [0.22, 0.55, 0.78]) {
    const bx = P.lerp(tailX, neckX, frac);
    const by = P.lerp(tailY, neckY, frac);
    drawLine(b, bx - nx * 1.8, by - ny * 1.8, bx + nx * 1.8, by + ny * 1.8, p.crownBlaze >= 0.6 ? C.IC7 : C.CY1, 1);
  }

  if (!p.halberdPlanted) {
    drawCrystal(b, tailX, tailY, tailX - ca * 7, tailY - sa * 7, 2.2, { lit: C.IC4, sh: C.IC0 });
  } else {
    // Base fincada sólida + colar metálico na geada do chão
    b.rect(Math.round(tailX - 2), Math.round(tailY - 2), Math.round(tailX + 3), Math.round(tailY + 1), C.SL1);
    b.rect(Math.round(tailX - 1), Math.round(tailY - 2), Math.round(tailX + 2), Math.round(tailY - 1), C.IC7);
  }

  // Colar rúnico safira-prata
  b.poly([
    [neckX - nx * 3.8, neckY - ny * 3.8],
    [neckX + nx * 3.8, neckY + ny * 3.8],
    [neckX + ca * 4 + nx * 3.0, neckY + sa * 4 + ny * 3.0],
    [neckX + ca * 4 - nx * 3.0, neckY + sa * 4 - ny * 3.0],
  ], C.SL1);
  drawLine(b, neckX + ca * 2 - nx * 3, neckY + sa * 2 - ny * 3, neckX + ca * 2 + nx * 3, neckY + sa * 2 + ny * 3, C.SL3);
  b.pset(Math.round(neckX + ca * 2), Math.round(neckY + sa * 2), p.crownBlaze >= 0.6 ? C.IC7 : C.CY1);

  // Meia-lua cortante de cristal glacial (quando cravada, voltada para a esquerda -X emoldurando o rei)
  const dirAxe = p.halberdPlanted ? -1 : 1;
  const axeScale = p.halberdPlanted ? 0.85 : 1.0;
  const axeBase = [neckX + ca * 2 + nx * 2.5 * dirAxe * axeScale, neckY + sa * 2 + ny * 2.5 * dirAxe * axeScale];
  const axeMid1 = [neckX + ca * 7 + nx * 10.5 * dirAxe * axeScale, neckY + sa * 7 + ny * 10.5 * dirAxe * axeScale];
  const axePeak = [neckX + ca * 14 + nx * 12.2 * dirAxe * axeScale, neckY + sa * 14 + ny * 12.2 * dirAxe * axeScale];
  const axeMid2 = [neckX + ca * 19 + nx * 7.8 * dirAxe * axeScale, neckY + sa * 19 + ny * 7.8 * dirAxe * axeScale];
  const axeTop = [neckX + ca * 16 + nx * 2.0 * dirAxe * axeScale, neckY + sa * 16 + ny * 2.0 * dirAxe * axeScale];

  b.poly([axeBase, axeMid1, axePeak, axeMid2, axeTop], C.IC2);
  b.poly([axeBase, [neckX + ca * 8 + nx * 7 * dirAxe * axeScale, neckY + sa * 8 + ny * 7 * dirAxe * axeScale], axePeak, axeMid2, axeTop], C.IC4);
  applyMirrorRefraction(
    b,
    Math.min(axeBase[0], axePeak[0], axeTop[0]),
    Math.min(axeBase[1], axePeak[1], axeTop[1]),
    Math.max(axeBase[0], axePeak[0], axeTop[0]),
    Math.max(axeBase[1], axePeak[1], axeTop[1]),
    CRYSTAL_COLS, p.refractShift, 5.0, 0.72
  );
  drawLine(b, axeMid1[0], axeMid1[1], axePeak[0], axePeak[1], C.IC7, 1.5);
  drawLine(b, axePeak[0], axePeak[1], axeMid2[0], axeMid2[1], C.IC7, 1.5);
  drawLine(b, axeBase[0], axeBase[1], axeMid1[0], axeMid1[1], C.CY1);

  // Esporão traseiro curvo
  const spB = [neckX + ca * 5 - nx * 2.2 * dirAxe, neckY + sa * 5 - ny * 2.2 * dirAxe];
  const spT = [neckX + ca * 8 - nx * 8.0 * dirAxe, neckY + sa * 8 - ny * 8.0 * dirAxe];
  drawCrystal(b, spB[0], spB[1], spT[0], spT[1], 2.4, { lit: C.IC3, sh: C.IC0 });

  // Ponta principal de lança glacial
  drawCrystal(b, neckX + ca * 3, neckY + sa * 3, tipX, tipY, 3.8, {
    lit: C.IC5, litHi: C.IC7, mid: C.IC3, sh: C.IC1, deep: C.IC0, spec: C.IC7, refract: true, refractShift: p.refractShift + 1,
  });

  // Pulso discreto na ponta da alabarda cravada em q12
  if (p.spellPhase === 3) {
    const tx = Math.round(tipX), ty = Math.round(tipY);
    b.rect(tx - 1, ty - 2, tx + 2, ty + 2, C.IC7);
    b.rect(tx - 2, ty - 1, tx + 3, ty + 1, C.CY1);
  }

  return b;
}

// 8) Braço da frente (ombreira colossal com refração espelhada + manopla segurando a alabarda)
function drawFrontArm(p) {
  const b = newLayer();
  const shX = p.cx + p.lean - 9;
  const shY = 51 + p.bob;
  const handX = p.handR[0];
  const handY = p.handR[1];
  const elb = P.ik(shX, shY, handX, handY, 13, 12, -1);

  P.solid(b, [
    P.cap(shX, shY, elb[0], elb[1], 5.0, 4.1),
    P.cap(elb[0], elb[1], handX, handY, 3.8, 3.2),
  ], RAMP_CLOAK_FG, { k: 0.9, ambient: 0.26, light: [-0.55, -0.65, 0.55] });

  const wx0 = P.lerp(elb[0], handX, 0.35);
  const wy0 = P.lerp(elb[1], handY, 0.35);
  P.solid(b, [
    P.cap(wx0, wy0, handX, handY, 4.2, 3.7),
    P.ell(handX, handY, 3.5, 3.2),
  ], RAMP_ARMOR_FG, { k: 0.7, ambient: 0.3, light: [-0.55, -0.65, 0.55] });

  b.pset(Math.round(handX + 2), Math.round(handY - 1), C.IC6);
  b.pset(Math.round(handX + 2), Math.round(handY + 1), C.IC4);
  b.pset(Math.round(handX), Math.round(handY + 2), C.INK);

  // Ombreira colossal da frente (com 2 cristais crescidos e refração espelhada limpa!)
  drawCrystal(b, shX - 4, shY + 1, shX - 15, shY - 10, 4.1, { lit: C.IC5, litHi: C.IC7, sh: C.IC1, crease: true, refract: true, refractShift: p.refractShift, refractWidth: 4.5 });
  drawCrystal(b, shX - 6, shY + 4, shX - 18, shY - 1, 3.0, { lit: C.IC4, litHi: C.IC6, sh: C.IC0, crease: true, refract: true, refractShift: p.refractShift + 2, refractWidth: 4.0 });
  P.solid(b, [P.ell(shX - 2, shY + 1, 7.0, 5.0, -0.2)], RAMP_ARMOR_FG, { k: 0.75, ambient: 0.3, light: [-0.55, -0.65, 0.55] });
  applyMirrorRefraction(b, shX - 10, shY - 5, shX + 6, shY + 5, CRYSTAL_COLS, p.refractShift + 1.0, 5.2, 0.72);
  drawLine(b, shX - 7, shY + 4, shX + 3, shY + 3, C.INK);
  drawLine(b, shX - 6, shY + 3, shX + 2, shY + 2, C.IC6);
  b.pset(shX - 2, shY - 1, C.CY1);

  return b;
}

// 9) FX frontais EXCLUSIVOS:
//    - q10: onda concêntrica de geada na sola + flocos despertando
//    - q11: 3 prismas/espelhos hexagonais de gelo flutuando com raios diagonais de luz fria
//    - q12: GRANDE brasão/lente geométrica de refração glacial diante da mão estendida!
//    - q13: feixe cortante refratado de luz ártica e vento congelante rasgando a direita!
//    - q14: MURALHA ESCALONADA DE 3 GRANDES ICEBERGS FACETADOS TRANSLÚCIDOS ESPELHADOS!
//    - q15: geleira se desfazendo em pó de diamante e névoa rasteira!
function drawFrontFX(p) {
  const b = newLayer();
  const sx = p.cx + p.lean;

  // ── Q10: anel vertical sutil subindo da sola cravada ──
  if (p.spellPhase === 1) {
    drawFrostMistRibbon(
      b,
      [[15, 98], [32, 99], [52, 98], [72, 99]],
      [1.8, 2.2, 2.0, 1.5],
      [C.IC3, C.IC5, C.IC7],
      0.5
    );
    drawShard(b, 74, 88, 1, 0, true);
    drawShard(b, 80, 74, 1, 1, false);
  }

  // ── Q11: 3 prismas/espelhos hexagonais flutuando refletindo feixes diagonais ──
  if (p.spellPhase === 2) {
    const ox = Math.round(p.handL[0] + 7);
    const oy = Math.round(p.handL[1] - 9);
    const prisms = [
      { x: 85, y: 31, rx: 6.5, ry: 9.0, rot: -0.25 },
      { x: 99, y: 50, rx: 7.5, ry: 10.5, rot: 0.15 },
      { x: 86, y: 71, rx: 6.5, ry: 9.0, rot: 0.30 },
    ];
    // Feixes diagonais conectando orbe <-> prismas <-> triângulo de luz fria
    drawLine(b, ox + 2, oy, prisms[0].x, prisms[0].y, C.CY1, 1);
    drawLine(b, ox + 3, oy, prisms[1].x, prisms[1].y, C.IC7, 1.2);
    drawLine(b, ox + 2, oy, prisms[2].x, prisms[2].y, C.CY1, 1);
    drawLine(b, prisms[0].x, prisms[0].y, prisms[1].x, prisms[1].y, C.IC5, 1);
    drawLine(b, prisms[1].x, prisms[1].y, prisms[2].x, prisms[2].y, C.IC5, 1);
    drawLine(b, prisms[2].x, prisms[2].y, prisms[0].x, prisms[0].y, C.CY0, 1);

    for (const pr of prisms) {
      drawHexPrism(b, pr.x, pr.y, pr.rx, pr.ry, pr.rot, 1.0);
    }
    // Estilhaços cristalinos despertando ao redor
    drawShard(b, 108, 36, 1, 0, true);
    drawShard(b, 111, 63, 1, 1, false);
    drawShard(b, 77, 86, 1, 0, true);
  }

  // ── Q12: GRANDE brasão / lente geométrica de refração glacial diante da mão! ──
  if (p.spellPhase === 3) {
    const lx = 90;
    const ly = 51;

    // Raios divergentes apontando para onde o feixe cortará
    drawLine(b, lx + 12, ly, 119, ly - 17, C.CY1, 1);
    drawLine(b, lx + 14, ly, 121, ly, C.IC6, 1.4);
    drawLine(b, lx + 12, ly, 119, ly + 17, C.CY1, 1);

    // Anel hexagonal externo do brasão prismático
    const outerPts = [];
    for (let i = 0; i < 6; i++) {
      const a = (i / 6) * Math.PI * 2 + Math.PI / 6;
      outerPts.push([lx + Math.cos(a) * 18, ly + Math.sin(a) * 22]);
    }
    for (let i = 0; i < 6; i++) {
      const a = outerPts[i], b2 = outerPts[(i + 1) % 6];
      drawLine(b, a[0], a[1], b2[0], b2[1], C.INK, 3.2);
    }
    for (let i = 0; i < 6; i++) {
      const a = outerPts[i], b2 = outerPts[(i + 1) % 6];
      drawLine(b, a[0], a[1], b2[0], b2[1], i % 2 === 0 ? C.IC5 : C.CY1, 1.8);
    }

    // Triângulo invertido interno + 3 espelhos encaixados formando a lente real
    const triA = [lx, ly - 18];
    const triB = [lx + 15, ly + 10];
    const triC = [lx - 15, ly + 10];
    drawLine(b, triA[0], triA[1], triB[0], triB[1], C.IC7, 1.2);
    drawLine(b, triB[0], triB[1], triC[0], triC[1], C.IC7, 1.2);
    drawLine(b, triC[0], triC[1], triA[0], triA[1], C.IC7, 1.2);

    // 3 pequenos prismas cravados nas pontas do brasão
    drawHexPrism(b, lx, ly - 19, 4.4, 5.0, 0.2, 1.3);
    drawHexPrism(b, lx + 15, ly + 10, 4.4, 5.0, -0.3, 1.3);
    drawHexPrism(b, lx - 14, ly + 10, 4.4, 5.0, 0.1, 1.3);

    // Núcleo central: grande lente prismática espelhada limpa em incandescência ártica!
    drawHexPrism(b, lx, ly, 9.0, 11.0, Math.PI / 6, 1.5);

    // Ligação direta da palma da mão esquerda ao centro da lente
    drawLine(b, p.handL[0] + 4, p.handL[1], lx - 8, ly, C.CY2, 2.2);
    drawLine(b, p.handL[0] + 4, p.handL[1], lx - 8, ly, C.IC7, 1.0);

    // Cruz cristalina central pura (limpa sobre o miolo!)
    b.rect(lx - 2, ly - 6, lx + 2, ly + 6, C.IC7);
    b.rect(lx - 6, ly - 2, lx + 6, ly + 2, C.IC7);
    b.rect(lx - 1, ly - 4, lx + 1, ly + 4, C.CY2);
    b.rect(lx - 4, ly - 1, lx + 4, ly + 1, C.CY2);
    b.rect(lx - 1, ly - 1, lx + 2, ly + 2, C.IC7);

    // Estilhaços puxados para a lente
    drawShard(b, 67, 30, 1, 0, true);
    drawShard(b, 111, 30, 1, 1, true);
    drawShard(b, 112, 74, 1, 0, false);
  }

  // ── Q13: FEIXE CORTANTE REFRATADO + ESTOURO DA LENTE (alabarda segue cravada!) ──
  if (p.spellPhase === 4) {
    const lx = 75;
    const ly = 51;

    // Lente prismática estourando para a frente (vertical esbelta em choque!)
    drawHexPrism(b, lx, ly, 7.5, 20.0, 0.0, 1.5);

    // Cone / feixe cortante de luz ártica rasgando em lâminas pontiagudas (sem corte reto!)
    b.poly([
      [lx + 4, ly - 9],
      [113, ly - 24],
      [120, ly - 18],
      [115, ly - 10],
      [122, ly],
      [116, ly + 11],
      [120, ly + 19],
      [113, ly + 25],
      [lx + 4, ly + 9],
    ], C.CY0);
    b.poly([
      [lx + 4, ly - 6],
      [116, ly - 16],
      [119, ly - 8],
      [122, ly],
      [118, ly + 8],
      [115, ly + 16],
      [lx + 4, ly + 6],
    ], C.CY1);
    b.poly([
      [lx + 3, ly - 4],
      [117, ly - 9],
      [122, ly],
      [117, ly + 9],
      [lx + 3, ly + 4],
    ], C.IC5);
    // Núcleo cortante branco-frio refratado em flecha
    b.poly([
      [lx + 2, ly - 2],
      [114, ly - 4],
      [122, ly],
      [114, ly + 4],
      [lx + 2, ly + 2],
    ], C.IC7);

    // Faixas diagonais de vento/prisma rasgando para baixo e congelando o solo
    drawLine(b, lx + 6, ly + 5, 117, 96, C.IC5, 3);
    drawLine(b, lx + 7, ly + 5, 117, 96, C.IC7, 1.4);
    drawLine(b, lx + 8, ly - 5, 113, 22, C.CY2, 2);
    drawLine(b, lx + 8, ly - 5, 113, 22, C.IC7, 1);
    drawLine(b, lx + 12, ly + 10, 94, 96, C.CY2, 2);

    // Fragmentos de cristal voando na frente do feixe
    drawShard(b, 98, 25, 2, 0, true);
    drawShard(b, 114, 33, 2, 1, true);
    drawShard(b, 107, 74, 2, 0, true);
    drawShard(b, 90, 86, 2, 1, false);
    drawShard(b, 117, 89, 2, 0, true);

    // Pequenas estalagmites nascentes no chão congelado anunciando q14!
    drawCrystal(b, 74, Y_FOOT, 70, 86, 3.2, { lit: C.IC5, sh: C.IC1, crease: true });
    drawCrystal(b, 92, Y_FOOT, 91, 80, 4.0, { lit: C.IC6, sh: C.IC1, crease: true });
    drawCrystal(b, 110, Y_FOOT, 114, 84, 3.4, { lit: C.IC5, sh: C.IC1, crease: true });
  }

  // ── Q14: MURALHA ESCALONADA DE 3 GRANDES ICEBERGS FACETADOS TRANSLÚCIDOS ESPELHADOS! ──
  if (p.spellPhase === 5) {
    // Aura luminosa sutil saindo da mão que selou o decreto
    drawLine(b, p.handL[0] + 4, p.handL[1], 73, 49, C.CY2, 2);
    drawHexPrism(b, 67, 51, 3.8, 5.2, 0.25, 1.4);

    // Iceberg 3 (fundo-direito, alto e inclinado p/ direita)
    drawIcebergPillar(b, 108, Y_FOOT, 114, 25, 12, { lean: 7, shift: 4, bandH: 0.44 });
    // Iceberg 2 (CENTRAL, COLOSSAL, o pico mais alto da muralha em y=16!)
    drawIcebergPillar(b, 89, Y_FOOT, 88, 16, 15, { lean: 1, shift: 1, bandH: 0.54 });
    // Iceberg 1 (frente-esquerda, inclinado contra a força da erupção)
    drawIcebergPillar(b, 73, Y_FOOT, 68, 41, 10, { lean: -5, shift: 5, bandH: 0.48 });

    // Contrafortes cristalinos na base selando os 3 icebergs numa ruptura única de geleira
    drawCrystal(b, 64, Y_FOOT, 60, 81, 3.6, { lit: C.IC5, sh: C.IC1, crease: true, refract: true, refractShift: 1, refractWidth: 4.5 });
    drawCrystal(b, 81, Y_FOOT, 78, 73, 4.6, { lit: C.IC6, sh: C.IC1, crease: true, refract: true, refractShift: 2, refractWidth: 5.0 });
    drawCrystal(b, 100, Y_FOOT, 103, 75, 4.4, { lit: C.IC5, sh: C.IC1, crease: true, refract: true, refractShift: 3, refractWidth: 5.0 });
    drawCrystal(b, 117, Y_FOOT, 120, 77, 3.4, { lit: C.IC4, sh: C.IC0, crease: true });

    // Névoa explosiva baixa (sem arco branco atravessando o meio da base!) e spray de cristais em cascata
    drawFrostMistRibbon(
      b,
      [[61, 101], [79, 99], [97, 99], [118, 101]],
      [2.2, 2.8, 2.8, 2.1],
      [C.IC3, C.IC5, C.IC7],
      0.8
    );
    drawShard(b, 67, 29, 2, 0, true);
    drawShard(b, 76, 18, 2, 1, true);
    drawShard(b, 104, 18, 2, 0, true);
    drawShard(b, 119, 44, 2, 1, true);
    drawShard(b, 61, 66, 2, 0, false);
    drawShard(b, 119, 65, 2, 1, true);
    drawShard(b, 73, 86, 1, 0, true);
    drawShard(b, 115, 86, 1, 1, false);
    drawShard(b, 101, 31, 1, 0, true);
    drawShard(b, 78, 49, 1, 1, true);
  }

  // ── Q15: VOLTA — geleira desfazendo-se em pó de diamante e névoa rasteira ──
  if (p.spellPhase === 6) {
    // Toco/base dos 3 icebergs quebrando e derretendo no solo
    drawCrystal(b, 76, Y_FOOT, 73, 87, 4.0, { lit: C.IC4, sh: C.IC1, crease: true, refract: true, refractShift: 3 });
    drawCrystal(b, 92, Y_FOOT, 91, 82, 5.2, { lit: C.IC5, sh: C.IC1, crease: true, refract: true, refractShift: 6 });
    drawCrystal(b, 108, Y_FOOT, 111, 88, 3.8, { lit: C.IC3, sh: C.IC0, crease: true });

    // Névoa rasteira pesada varrendo a base em dispersão
    drawFrostMistRibbon(
      b,
      [[64, 100], [84, 96], [104, 97], [118, 100]],
      [2.4, 3.6, 3.2, 2.2],
      [C.CL3, C.IC3, C.IC5, C.IC6],
      1.7
    );

    // Pó de diamante flutuando em clusters 2x1/2x2 subindo e dispersando
    const dusts = [
      [75, 65, 2, true], [86, 52, 2, true], [99, 44, 2, false],
      [110, 56, 1, true], [82, 39, 1, true], [95, 68, 2, true],
      [105, 73, 1, false], [70, 77, 1, true], [115, 69, 1, true],
    ];
    for (let i = 0; i < dusts.length; i++) {
      const [dx, dy, sz, br] = dusts[i];
      drawShard(b, dx, dy, sz, i % 2, br);
    }
  }

  // ── Névoa congelante lateral na barra do manto ──
  const lowMistY = 97 + Math.round(Math.sin(p.phase * 3) * 1.0);
  drawFrostMistRibbon(
    b,
    [
      [clampX(sx - 24 - p.capeSwing * 0.3), lowMistY],
      [clampX(sx - 14 - p.capeSwing * 0.15), lowMistY + 1],
    ],
    [2.3, 2.1 + p.frontMistBoost * 0.7],
    [C.CL3, C.IC3],
    p.phase * 2.1
  );

  // ── Flocos frontais compactos em repouso/deslize/dano ──
  if (p.spellPhase === 0) {
    const count = p.hit ? 4 : (p.glidePhase >= 0 ? 3 : 3);
    for (let i = 0; i < count; i++) {
      const a = p.phase * (i % 2 === 0 ? 1 : -1) + i * 1.9;
      const fx = sx + 10 + Math.cos(a) * (18 + (i % 2) * 6);
      const fy = 40 + i * 17 + Math.sin(a * 1.5) * 4;
      drawShard(b, fx, fy, 1, i % 2, i % 2 === 0);
    }
  }

  if (p.hit) {
    drawShard(b, sx + 13, 47, 2, 1, true);
    drawShard(b, sx + 17, 60, 1, 0, true);
    drawShard(b, sx - 16, 50, 1, 0, false);
  }

  return b;
}

// ─── Composição de quadro completo ───
function renderFrame(f) {
  const p = getPose(f);
  const frame = newLayer();

  const lBack = drawBackCapeAndAura(p);
  const lFrost = drawGroundFrostLayer(p);
  const lLegB = drawLeg(p, false);
  const lArmB = drawBackArm(p);
  const lTorso = drawTorsoAndArmor(p);
  const lHead = drawHeadCrownAndBeard(p);
  const lLegF = drawLeg(p, true);
  const lOrb = drawFrostOrb(p);
  const lWpn = drawHalberd(p);
  const lArmF = drawFrontArm(p);
  const lFx = drawFrontFX(p);

  // Quando cravada, a alabarda fica na frente da capa/gelo para leitura 100% clara como estandarte vertical!
  const layers = p.halberdPlanted
    ? [lBack, lFrost, lLegB, lArmB, lTorso, lHead, lLegF, lOrb, lWpn, lArmF, lFx]
    : [lBack, lFrost, lWpn, lLegB, lArmB, lTorso, lHead, lLegF, lOrb, lArmF, lFx];

  for (const l of layers) blit(frame, l);

  harden(frame);
  despeckle4(frame, 6);
  outlineInPlace(frame, COL_INK);
  return frame;
}

function despeckle4(buf, passes = 6) {
  for (let pass = 0; pass < passes; pass++) {
    const src = buf.px.slice();
    let changed = 0;
    for (let y = 1; y < H - 1; y++) {
      for (let x = 1; x < W - 1; x++) {
        const i = y * W + x;
        const c = src[i];
        if (!(c >>> 24)) continue;
        const l = src[i - 1], r = src[i + 1], u = src[i - W], d = src[i + W];
        if (!(l >>> 24) || !(r >>> 24) || !(u >>> 24) || !(d >>> 24)) continue;
        if (l === c || r === c || u === c || d === c) continue;
        const counts = new Map();
        for (const nc of [l, r, u, d]) counts.set(nc, (counts.get(nc) || 0) + 1);
        let best = l, bestScore = -1;
        for (const [nc, cnt] of counts) {
          const score = cnt * 10 + (nc !== COL_INK ? 1 : 0);
          if (score > bestScore) { bestScore = score; best = nc; }
        }
        buf.px[i] = best;
        changed++;
      }
    }
    if (changed === 0) break;
  }
}

// ─── Auto-checagem rigorosa das invariantes ───
function verifyFrames(frames) {
  const stats = {
    frames: frames.length,
    dim: `${frames.length * W}x${H}`,
    q0Bounds: P.bounds(frames[0]),
    colors: 0,
    blackPx: 0,
    whitePx: 0,
    partialAlpha: 0,
    darkerThanInk: [],
    forbiddenEco: [],
    badOutline: 0,
    edgeClips: [],
    exactDups: [],
    yMaxAll: 0,
    speckle4Pct: 0,
    speckle8Pct: 0,
  };

  const inkLuma = lumaOf(C.INK);
  const colorSet = new Set();
  const seenHashes = new Map();
  let interiorTotal = 0;
  let sp4Count = 0;
  let sp8Count = 0;

  for (let f = 0; f < frames.length; f++) {
    const fr = frames[f];
    const key = Buffer.from(fr.px.buffer).toString("base64");
    if (seenHashes.has(key)) stats.exactDups.push([seenHashes.get(key), f]);
    else seenHashes.set(key, f);

    for (let y = 0; y < H; y++) {
      for (let x = 0; x < W; x++) {
        const i = y * W + x;
        const c = fr.px[i];
        const a = c >>> 24;
        if (a === 0) continue;
        if (y > stats.yMaxAll) stats.yMaxAll = y;
        if (a !== 255) stats.partialAlpha++;

        const rgb = [c & 255, (c >>> 8) & 255, (c >>> 16) & 255];
        const hex = hexOf(c);
        colorSet.add(hex);

        if (hex === "#000000") stats.blackPx++;
        if (hex === "#ffffff") stats.whitePx++;
        if (hex === "#7fe0c0" || hex === "#7fe3c4") stats.forbiddenEco.push(`${hex}@q${f}`);
        if (lumaOf(rgb) < inkLuma - 0.01) stats.darkerThanInk.push(`${hex}(${lumaOf(rgb).toFixed(1)})`);
        if (x === 0 || x === W - 1 || y === 0 || y === H - 1) stats.edgeClips.push(`q${f}(${x},${y})`);

        const touchesBg =
          x === 0 || x === W - 1 || y === 0 || y === H - 1 ||
          (fr.px[i - 1] >>> 24) === 0 ||
          (fr.px[i + 1] >>> 24) === 0 ||
          (fr.px[i - W] >>> 24) === 0 ||
          (fr.px[i + W] >>> 24) === 0;
        if (touchesBg && c !== COL_INK) stats.badOutline++;
        if (!touchesBg) {
          interiorTotal++;
          const n4 = [fr.px[i - 1], fr.px[i + 1], fr.px[i - W], fr.px[i + W]];
          if (!n4.includes(c)) {
            sp4Count++;
            const n8 = [...n4, fr.px[i - W - 1], fr.px[i - W + 1], fr.px[i + W - 1], fr.px[i + W + 1]];
            if (!n8.includes(c)) sp8Count++;
          }
        }
      }
    }
  }

  stats.colors = colorSet.size;
  stats.speckle4Pct = Number(((sp4Count / Math.max(1, interiorTotal)) * 100).toFixed(2));
  stats.speckle8Pct = Number(((sp8Count / Math.max(1, interiorTotal)) * 100).toFixed(2));
  stats.darkerThanInk = [...new Set(stats.darkerThanInk)];
  stats.forbiddenEco = [...new Set(stats.forbiddenEco)];
  stats.edgeClips = [...new Set(stats.edgeClips)];
  return stats;
}

// ─── Palco 420×440 p/ GIFs (sprite 3× = 384×384 embaixo + HUD topo com P.text(..., 2)) ───
function stageGifFrame(frameBuf, title, subtitle, accentCol = C.CY1) {
  const SW = 420;
  const SH = 440;
  const out = new P.Buf(SW, SH);
  out.clear([22, 13, 28]); // #160d1c

  // Barra HUD topo sutil
  out.rect(0, 0, SW, 44, [30, 19, 38]);
  drawLine(out, 0, 44, SW - 1, 44, accentCol, 1);
  P.text(out, 12, 8, title, accentCol, 2);
  P.text(out, 12, 26, subtitle, C.IC6, 2);

  // Sprite 3x centralizado (128*3 = 384 -> x=18, y=50..434)
  const ox = 18;
  const oy = 50;
  // Linha de chão sutil em sola y=104 -> oy + 104*3 = 362
  const floorY = oy + Y_SOLA * 3;
  drawLine(out, 12, floorY, SW - 12, floorY, [66, 97, 143], 1);

  const sc = frameBuf.scaled(3);
  out.sprite(sc, ox, oy);
  return out;
}

// ─── Vitrine v2: Tira passo a passo TODOS Q10→Q15 + Q0, Q5, Q8, Q16 + 1× real ───
function buildVitrine(frames) {
  const scale = 3;
  const cellW = W * scale;
  const cellH = H * scale;
  const pad = 12;
  const labelH = 26;

  const row1 = [
    { idx: 10, label: "Q10 CRAVA ALABARDA" },
    { idx: 11, label: "Q11 3 PRISMAS" },
    { idx: 12, label: "Q12 LENTE REFRACAO" },
    { idx: 13, label: "Q13 FEIXE ARTICO" },
    { idx: 14, label: "Q14 3 ICEBERGS" },
    { idx: 15, label: "Q15 PO DE DIAMANTE" },
  ];
  const row2 = [
    { idx: 0, label: "Q0 PARADO" },
    { idx: 5, label: "Q5 DESLIZE GEADA" },
    { idx: 8, label: "Q8 DESLIZE GEADA" },
    { idx: 16, label: "Q16 DANO" },
  ];

  const cols = 6;
  const outW = pad + cols * (cellW + pad);
  const stripY = 50 + 2 * (cellH + labelH + pad) + 28;
  const outH = stripY + 258;
  const out = new P.Buf(outW, outH);
  out.clear([22, 13, 28]); // #160d1c

  P.text(out, pad, 14, "SOBERANO DO INVERNO V2 - DECRETO DA GELEIRA (3X / SOLA Y=104)", C.IC6, 2);

  const drawCell = (it, col, row, accent) => {
    const x0 = pad + col * (cellW + pad);
    const y0 = 48 + row * (cellH + labelH + pad);
    out.rect(x0, y0 + labelH, x0 + cellW, y0 + labelH + cellH, [22, 13, 28]);
    // Grade sutil apenas nas bordas do quadro
    drawLine(out, x0, y0 + labelH, x0 + cellW - 1, y0 + labelH, [42, 27, 51]);
    drawLine(out, x0, y0 + labelH + cellH - 1, x0 + cellW - 1, y0 + labelH + cellH - 1, [42, 27, 51]);
    const solaY = y0 + labelH + Y_SOLA * scale;
    drawLine(out, x0, solaY, x0 + cellW - 1, solaY, [66, 97, 143]);

    const sc = frames[it.idx].scaled(scale);
    out.sprite(sc, x0, y0 + labelH);
    P.text(out, x0 + 2, y0 + 6, it.label, accent, 2);
  };

  row1.forEach((it, col) => drawCell(it, col, 0, C.CY1));
  row2.forEach((it, col) => drawCell(it, col, 1, C.IC5));

  // Bloco de legenda resumida nos 2 slots livres da linha 2
  const lx = pad + 4 * (cellW + pad) + 12;
  const ly = 48 + 1 * (cellH + labelH + pad) + 46;
  P.text(out, lx, ly, "NOVIDADES V2:", C.CY1, 2);
  P.text(out, lx, ly + 28, "- REFLEXO ESPELHADO", C.IC6, 2);
  P.text(out, lx, ly + 50, "  COURACA/OMBRO/COROA", C.IC4, 2);
  P.text(out, lx, ly + 82, "- Q4-Q9: DESLIZE", C.IC6, 2);
  P.text(out, lx, ly + 104, "  SOBRE PLACAS DE GEADA", C.IC4, 2);
  P.text(out, lx, ly + 136, "- Q10-Q15: ZERO GOLPE", C.IC6, 2);
  P.text(out, lx, ly + 158, "  ALABARDA CRAVADA EM PE", C.IC4, 2);
  P.text(out, lx, ly + 180, "  PRISMAS -> LENTE ->", C.IC4, 2);
  P.text(out, lx, ly + 202, "  FEIXE -> 3 ICEBERGS!", C.IC7, 2);

  // Miniaturas 1X REAIS de todos os 17 quadros
  P.text(out, pad, stripY - 20, "TODOS OS 17 QUADROS (1X REAL):", C.IC5, 2);
  const stripCols = 9;
  for (let i = 0; i < frames.length; i++) {
    const r = Math.floor(i / stripCols);
    const c = i % stripCols;
    const mx = pad + c * 136;
    const my = stripY + r * 124;
    const crop = P.crop(frames[i], 0, 4, W, 108);
    out.rect(mx, my, mx + W, my + 108, [30, 19, 38]);
    drawLine(out, mx, my + 100, mx + W - 1, my + 100, [66, 97, 143]);
    out.sprite(crop, mx, my);
    P.text(out, mx + 2, my + 110, `Q${i}`, C.FR2, 1);
  }

  return out;
}

// ─── GIFs 420×440 com palco 3×, linha chão e HUD topo ───
function buildAtaqueGif(frames) {
  const seq = [
    { f: 0, d: 300, t: "PARADO", s: "Q0", c: C.IC5 },
    { f: 1, d: 300, t: "PARADO", s: "Q1", c: C.IC5 },
    { f: 10, d: 340, t: "DECRETO GELEIRA", s: "Q10 CRAVA", c: C.CY1 },
    { f: 11, d: 340, t: "DECRETO GELEIRA", s: "Q11 PRISMAS", c: C.CY1 },
    { f: 12, d: 650, t: "DECRETO GELEIRA", s: "Q12 LENTE", c: C.IC7 },
    { f: 13, d: 180, t: "DECRETO GELEIRA", s: "Q13 FEIXE", c: C.IC7 },
    { f: 14, d: 620, t: "DECRETO GELEIRA", s: "Q14 ICEBERGS", c: C.IC7 },
    { f: 15, d: 420, t: "DECRETO GELEIRA", s: "Q15 DISPERSA", c: C.CY1 },
    // Replay imediato CAMERA LENTA 0.5X
    { f: 10, d: 520, t: "CAMERA LENTA 0.5X", s: "Q10 CRAVA", c: C.CY2 },
    { f: 11, d: 520, t: "CAMERA LENTA 0.5X", s: "Q11 PRISMAS", c: C.CY2 },
    { f: 12, d: 800, t: "CAMERA LENTA 0.5X", s: "Q12 LENTE", c: C.IC7 },
    { f: 13, d: 420, t: "CAMERA LENTA 0.5X", s: "Q13 FEIXE", c: C.IC7 },
    { f: 14, d: 800, t: "CAMERA LENTA 0.5X", s: "Q14 ICEBERGS", c: C.IC7 },
    { f: 15, d: 560, t: "CAMERA LENTA 0.5X", s: "Q15 DISPERSA", c: C.CY2 },
  ];
  const gifFrames = seq.map((it) => stageGifFrame(frames[it.f], it.t, it.s, it.c));
  const delays = seq.map((it) => it.d);
  const totalMs = delays.reduce((a, b) => a + b, 0);
  return { buf: P.gif(gifFrames, { delay: delays, scale: 1, loop: 0 }), totalMs };
}

function buildAnimGif(frames) {
  const seq = [];
  // 1. PARADO (2 ciclos x 4q x 280ms = 2240ms)
  for (let loop = 0; loop < 2; loop++) {
    for (let f = 0; f <= 3; f++) seq.push({ f, d: 280, t: "1. PARADO", s: `Q${f}`, c: C.IC5 });
  }
  // 2. DESLIZE GEADA (3 ciclos x 6q x 180ms = 3240ms)
  for (let loop = 0; loop < 3; loop++) {
    for (let f = 4; f <= 9; f++) seq.push({ f, d: 180, t: "2. DESLIZE GEADA", s: `Q${f}`, c: C.CY1 });
  }
  // 3. DECRETO GELEIRA (2 ciclos com holds 620ms em q12/q14 = 5200ms)
  for (let loop = 0; loop < 2; loop++) {
    seq.push({ f: 10, d: 360, t: "3. DECRETO GELEIRA", s: "Q10 CRAVA", c: C.CY1 });
    seq.push({ f: 11, d: 360, t: "3. DECRETO GELEIRA", s: "Q11 PRISMAS", c: C.CY1 });
    seq.push({ f: 12, d: 620, t: "3. DECRETO GELEIRA", s: "Q12 LENTE", c: C.IC7 });
    seq.push({ f: 13, d: 200, t: "3. DECRETO GELEIRA", s: "Q13 FEIXE", c: C.IC7 });
    seq.push({ f: 14, d: 620, t: "3. DECRETO GELEIRA", s: "Q14 ICEBERGS", c: C.IC7 });
    seq.push({ f: 15, d: 440, t: "3. DECRETO GELEIRA", s: "Q15 DISPERSA", c: C.CY1 });
  }
  // 4. DANO (hold 950ms)
  seq.push({ f: 16, d: 950, t: "4. DANO", s: "Q16", c: C.IC6 });

  const gifFrames = seq.map((it) => stageGifFrame(frames[it.f], it.t, it.s, it.c));
  const delays = seq.map((it) => it.d);
  const totalMs = delays.reduce((a, b) => a + b, 0);
  return { buf: P.gif(gifFrames, { delay: delays, scale: 1, loop: 0 }), totalMs };
}

// ─── Main ───
const frames = [];
for (let f = 0; f < 17; f++) frames.push(renderFrame(f));

const stats = verifyFrames(frames);
console.log("STATS:", JSON.stringify(stats, null, 2));

const sheet = P.pack(frames);
fs.mkdirSync(path.dirname(OUT_SHEET), { recursive: true });
fs.mkdirSync(BRAIN_DIR, { recursive: true });
P.save(sheet, OUT_SHEET);

const vitrine = buildVitrine(frames);
P.save(vitrine, OUT_VITRINE);
P.save(vitrine, OUT_PREVIA);

const atk = buildAtaqueGif(frames);
const anim = buildAnimGif(frames);
fs.writeFileSync(OUT_ATAQUE, atk.buf);
fs.writeFileSync(OUT_ANIM, anim.buf);
fs.writeFileSync(OUT_GIF, anim.buf);

console.log(`GIF_ATK_MS=${atk.totalMs} GIF_ANIM_MS=${anim.totalMs}`);
console.log("SAVED:", OUT_SHEET, OUT_PREVIA, OUT_GIF, OUT_VITRINE, OUT_ATAQUE, OUT_ANIM);

if (
  stats.blackPx > 0 ||
  stats.whitePx > 0 ||
  stats.partialAlpha > 0 ||
  stats.darkerThanInk.length > 0 ||
  stats.forbiddenEco.length > 0 ||
  stats.badOutline > 0 ||
  stats.edgeClips.length > 0 ||
  stats.exactDups.length > 0 ||
  stats.speckle4Pct >= 1.5 ||
  stats.colors > 28 ||
  stats.yMaxAll !== Y_SOLA ||
  stats.q0Bounds.h < 80 ||
  stats.q0Bounds.h > 88
) {
  console.error("INVARIANT FAILED!");
  process.exitCode = 1;
}
