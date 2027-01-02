"use strict";
// Forja procedural de pixel art (zero dependências) para as criaturas da Fenda do Sino:
// - web/arte/cao_cinza.png     (1088×64, 17 quadros de 64×64, sola 12)
// - web/arte/colosso_sino.png  (1088×64, 17 quadros de 64×64, sola 12)
// - web/arte/eco_sino.png      (2176×128, 17 quadros de 128×128, sola 24)
// Paleta roxo-âmbar / basalto vitrificado / bronze do Sino partido.
// Contorno universal #2a1b33, zero #000000, zero #ffffff, zero verde-água do Eco.

import fs from "node:fs";
import path from "node:path";
import zlib from "node:zlib";
import { fileURLToPath } from "node:url";

const RAIZ = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "../..");

// ─── Paleta coesa da Fenda do Sino ───
const C = {
  INK: [42, 27, 51],   // #2a1b33 contorno universal
  // Basalto vitrificado (roxo-fumaça profundo)
  BS0: [54, 41, 66],   // #362942
  BS1: [71, 53, 88],   // #473558
  BS2: [96, 74, 114],  // #604a72
  BS3: [128, 106, 144],// #806a90
  BS4: [164, 144, 178],// #a490b2
  // Cinza vulcânica / pelagem do Cão-de-cinza
  AS0: [62, 50, 72],   // #3e3248
  AS1: [88, 74, 98],   // #584a62
  AS2: [122, 108, 132],// #7a6c84
  AS3: [160, 146, 168],// #a092a8
  AS4: [198, 186, 202],// #c6baca
  // Bronze antigo do Sino partido (com contraste mais profundo no lado da sombra)
  BR0: [76, 42, 38],   // #4c2a26 bronze-ameixa fundo
  BR1: [118, 66, 44],  // #76422c bronze escuro
  BR2: [164, 98, 48],  // #a46230 bronze médio
  BR3: [208, 142, 62], // #d08e3e bronze quente
  BR4: [236, 188, 96], // #ecbc60 ouro-bronze luz
  BR5: [252, 224, 152],// #fce098 especular nítido
  // Ecolita cristalina (ametista real mais profunda)
  EC0: [78, 34, 128],  // #4e2280
  EC1: [118, 52, 178], // #7634b2
  EC2: [168, 86, 226], // #a856e2
  EC3: [210, 142, 250],// #d28efa
  EC4: [240, 202, 255],// #f0caff
  // Brasa / âmbar ressonante
  EM0: [176, 62, 48],  // #b03e30
  EM1: [224, 98, 52],  // #e06234
  EM2: [246, 154, 58], // #f69a3a
  EM3: [255, 212, 108],// #ffd46c
  EM4: [255, 244, 204],// #fff4cc
  // Manto carmesim-ameixa do Eco do Sino
  MN0: [72, 34, 66],   // #482242
  MN1: [108, 46, 82],  // #6c2e52
  MN2: [148, 66, 98],  // #944262
};

// ─── Codificador PNG (RGBA 8-bit, zero dependências) ───
const CRC_TABLE = new Uint32Array(256);
for (let n = 0; n < 256; n++) {
  let c = n;
  for (let k = 0; k < 8; k++) c = (c & 1) ? (0xedb88320 ^ (c >>> 1)) : (c >>> 1);
  CRC_TABLE[n] = c >>> 0;
}
function crc32(buf) {
  let c = 0xffffffff;
  for (let i = 0; i < buf.length; i++) c = CRC_TABLE[(c ^ buf[i]) & 0xff] ^ (c >>> 8);
  return (c ^ 0xffffffff) >>> 0;
}
function pngChunk(type, data) {
  const b = Buffer.alloc(12 + data.length);
  b.writeUInt32BE(data.length, 0);
  b.write(type, 4, 4, "ascii");
  data.copy(b, 8);
  b.writeUInt32BE(crc32(b.subarray(4, 8 + data.length)), 8 + data.length);
  return b;
}
function encodePNG(w, h, rgba) {
  const raw = Buffer.alloc((w * 4 + 1) * h);
  for (let y = 0; y < h; y++) {
    raw[y * (w * 4 + 1)] = 0;
    rgba.copy(raw, y * (w * 4 + 1) + 1, y * w * 4, (y + 1) * w * 4);
  }
  const ihdr = Buffer.alloc(13);
  ihdr.writeUInt32BE(w, 0);
  ihdr.writeUInt32BE(h, 4);
  ihdr[8] = 8;
  ihdr[9] = 6;
  return Buffer.concat([
    Buffer.from([137, 80, 78, 71, 13, 10, 26, 10]),
    pngChunk("IHDR", ihdr),
    pngChunk("IDAT", zlib.deflateSync(raw, { level: 9 })),
    pngChunk("IEND", Buffer.alloc(0)),
  ]);
}

// ─── Canvas de pixel art por quadro ───
class Tela {
  constructor(w, h) {
    this.w = w;
    this.h = h;
    this.d = new Uint8Array(w * h * 4);
  }
  px(x, y, col) {
    x = Math.round(x);
    y = Math.round(y);
    if (x < 0 || y < 0 || x >= this.w || y >= this.h) return;
    const i = (y * this.w + x) * 4;
    this.d[i] = col[0];
    this.d[i + 1] = col[1];
    this.d[i + 2] = col[2];
    this.d[i + 3] = 255;
  }
  opaco(x, y) {
    if (x < 0 || y < 0 || x >= this.w || y >= this.h) return false;
    return this.d[(y * this.w + x) * 4 + 3] > 0;
  }
  ret(x, y, w, h, col) {
    const x0 = Math.round(x), y0 = Math.round(y), x1 = Math.round(x + w), y1 = Math.round(y + h);
    for (let j = y0; j < y1; j++) for (let i = x0; i < x1; i++) this.px(i, j, col);
  }
  elipse(cx, cy, rx, ry, corFn) {
    const x0 = Math.floor(cx - rx - 1), x1 = Math.ceil(cx + rx + 1);
    const y0 = Math.floor(cy - ry - 1), y1 = Math.ceil(cy + ry + 1);
    for (let y = y0; y <= y1; y++) {
      for (let x = x0; x <= x1; x++) {
        const u = (x - cx) / rx, v = (y - cy) / ry;
        if (u * u + v * v <= 1) {
          const col = typeof corFn === "function" ? corFn(x, y, u, v) : corFn;
          if (col) this.px(x, y, col);
        }
      }
    }
  }
  linha(x0, y0, x1, y1, col, esp = 1) {
    const n = Math.max(Math.abs(x1 - x0), Math.abs(y1 - y0), 1) * 2;
    const r = (esp - 1) * 0.5;
    for (let k = 0; k <= n; k++) {
      const t = k / n;
      const x = x0 + (x1 - x0) * t, y = y0 + (y1 - y0) * t;
      if (esp <= 1) this.px(x, y, col);
      else this.elipse(x, y, r + 0.5, r + 0.5, col);
    }
  }
  poli(pts, colFn) {
    let minX = this.w, minY = this.h, maxX = 0, maxY = 0;
    for (const [x, y] of pts) {
      if (x < minX) minX = x; if (x > maxX) maxX = x;
      if (y < minY) minY = y; if (y > maxY) maxY = y;
    }
    minX = Math.max(0, Math.floor(minX));
    minY = Math.max(0, Math.floor(minY));
    maxX = Math.min(this.w - 1, Math.ceil(maxX));
    maxY = Math.min(this.h - 1, Math.ceil(maxY));
    for (let y = minY; y <= maxY; y++) {
      for (let x = minX; x <= maxX; x++) {
        let dentro = false;
        for (let i = 0, j = pts.length - 1; i < pts.length; j = i++) {
          const [xi, yi] = pts[i], [xj, yj] = pts[j];
          if (((yi > y) !== (yj > y)) && (x < (xj - xi) * (y - yi) / ((yj - yi) || 1e-6) + xi)) dentro = !dentro;
        }
        if (dentro) {
          const col = typeof colFn === "function" ? colFn(x, y, minX, minY, maxX, maxY) : colFn;
          if (col) this.px(x, y, col);
        }
      }
    }
  }
  anel(cx, cy, rx, ry, grossura, col) {
    const x0 = Math.floor(cx - rx - grossura), x1 = Math.ceil(cx + rx + grossura);
    const y0 = Math.floor(cy - ry - grossura), y1 = Math.ceil(cy + ry + grossura);
    for (let y = y0; y <= y1; y++) {
      for (let x = x0; x <= x1; x++) {
        const d = Math.hypot((x - cx) / rx, (y - cy) / ry);
        const dr = Math.abs(d - 1) * Math.min(rx, ry);
        if (dr <= grossura * 0.65) this.px(x, y, col);
      }
    }
  }
  limparFora(margem, maxY) {
    for (let y = 0; y < this.h; y++) {
      for (let x = 0; x < this.w; x++) {
        if (x < margem || x >= this.w - margem || y < margem || y > maxY) {
          const i = (y * this.w + x) * 4;
          this.d[i] = this.d[i + 1] = this.d[i + 2] = this.d[i + 3] = 0;
        }
      }
    }
  }
  contornar(col = C.INK) {
    const copia = new Uint8Array(this.d);
    const op = (x, y) => x >= 0 && y >= 0 && x < this.w && y < this.h && copia[(y * this.w + x) * 4 + 3] > 0;
    for (let y = 1; y < this.h - 1; y++) {
      for (let x = 1; x < this.w - 1; x++) {
        if (op(x, y)) continue;
        if (op(x - 1, y) || op(x + 1, y) || op(x, y - 1) || op(x, y + 1)) this.px(x, y, col);
      }
    }
  }
}

const rampa = (r, v) => r[Math.max(0, Math.min(r.length - 1, Math.floor(v * r.length)))];
const sombraLuz = (r) => (_x, _y, u, v) => rampa(r, 0.55 - u * 0.35 - v * 0.55);

// ─── 1. Cão-de-cinza (64×64, sola=12 -> pé em y=51) ───
function quadroCaoCinza(q) {
  const t = new Tela(64, 64);
  const foot = 51;
  let bx = 31, by = 38, pitch = 0, lunge = 0, jaw = 0, hurt = false, slash = 0;
  let fl = 0, fr = 0, hl = 0, hr = 0, tailUp = 0;

  if (q <= 3) { // parado
    by = 38 + (q === 1 || q === 2 ? 1 : 0);
    tailUp = q === 2 ? -2 : q === 1 ? -1 : 0;
  } else if (q <= 9) { // andar (6 quadros)
    const p = (q - 4) / 6 * Math.PI * 2;
    by = 37 - Math.abs(Math.sin(p)) * 2.5;
    fl = Math.sin(p) * 5;
    fr = Math.sin(p + Math.PI) * 5;
    hl = Math.sin(p + Math.PI * 0.7) * 5;
    hr = Math.sin(p - Math.PI * 0.3) * 5;
    tailUp = Math.sin(p) * 2;
  } else if (q <= 15) { // bater (recolhe, ergue, segura, desce, impacto, volta)
    const k = q - 10;
    if (k === 0) { bx = 26; by = 41; fl = -3; hl = -2; jaw = 1; }
    else if (k === 1) { bx = 28; by = 35; pitch = -3; fl = 4; fr = 2; hl = -4; jaw = 2; }
    else if (k === 2) { bx = 30; by = 33; pitch = -2; fl = 6; fr = 4; hl = -5; jaw = 3; }
    else if (k === 3) { bx = 33; by = 36; pitch = 2; fl = 7; hl = -5; jaw = 3; slash = 1; }
    else if (k === 4) { bx = 34; by = 39; pitch = 1; fl = 5; hl = -3; jaw = 2; slash = 2; }
    else { bx = 32; by = 39; fl = 2; hl = -1; jaw = 0; }
  } else { // dano
    bx = 26; by = 37; pitch = -2; hurt = true; fl = 3; hl = -3; jaw = 2;
  }

  const R_BG = [C.BS0, C.AS0, C.AS1];
  const R_FG = hurt ? [C.AS1, C.EM2, C.EM3, C.EM4] : [C.AS0, C.AS1, C.AS2, C.AS3];

  // Cauda fumegante com brasas
  t.linha(bx - 12, by - 1, bx - 19, by - 7 + tailUp, C.AS0, 3);
  t.linha(bx - 13, by - 2, bx - 20, by - 8 + tailUp, C.AS2, 2);
  t.px(bx - 21, by - 9 + tailUp, C.EM2);
  t.px(bx - 18, by - 10 + tailUp - (q % 2), C.EM1);
  if (q % 2 === 0) t.px(bx - 22, by - 12 + tailUp, C.EM3);

  // Pernas de trás (fundo)
  const perna = (ox, oy, dx, fundo) => {
    const col = fundo ? C.AS0 : C.AS2;
    const colS = fundo ? C.BS0 : C.AS1;
    const peY = Math.min(foot, oy + 12);
    t.linha(ox, oy, ox + dx * 0.5, (oy + peY) * 0.5, colS, 3);
    t.linha(ox + dx * 0.5, (oy + peY) * 0.5, ox + dx, peY - 1, col, 2.5);
    t.ret(ox + dx - 1, peY - 1, 4, 2, fundo ? C.BS0 : C.AS3);
  };
  perna(bx - 8, by + 3, hr, true);
  perna(bx + 6, by + 3, fr, true);

  // Tronco musculoso de basalto/cinza
  t.elipse(bx - 1, by, 12, 6.2, sombraLuz(R_FG));
  t.elipse(bx + 5, by - 1, 6.5, 5.5, sombraLuz(R_FG));
  // Barriga mais escura
  t.elipse(bx - 2, by + 3.5, 8.5, 2.6, C.AS0);

  // Crista dorsal de brasa viva (identidade do Cão-de-cinza)
  for (let i = -9; i <= 7; i += 2) {
    const h = 2 + ((i + 10) % 4 === 0 ? 2 : 1) + (slash ? 1 : 0);
    const px = bx + i, py = by - 5 + (i > 2 ? -1 : 0);
    t.linha(px, py, px - 2, py - h, i % 4 === 0 ? C.EM1 : C.EM2, 2);
    t.px(px - 1, py - h, C.EM3);
  }

  // Pernas da frente
  perna(bx - 10, by + 3, hl, false);
  perna(bx + 8, by + 3, fl, false);

  // Cabeça e focinho lupino
  const hx = bx + 13, hy = by - 5 + pitch;
  t.elipse(hx, hy, 5.8, 4.8, sombraLuz(R_FG));
  // Orelhas pontudas
  t.poli([[hx - 3, hy - 3], [hx - 5, hy - 10], [hx, hy - 5]], C.AS2);
  t.poli([[hx, hy - 4], [hx + 1, hy - 10], [hx + 4, hy - 4]], C.AS3);
  t.px(hx - 3, hy - 7, C.EM1);
  // Focinho e mandíbula
  t.poli([[hx + 3, hy - 2], [hx + 11, hy - 1], [hx + 10, hy + 2], [hx + 3, hy + 2]], C.AS2);
  t.poli([[hx + 3, hy + 2], [hx + 9, hy + 2 + jaw], [hx + 8, hy + 4 + jaw], [hx + 2, hy + 4]], C.AS1);
  if (jaw > 0) {
    t.px(hx + 8, hy + 1, C.EM4);
    t.px(hx + 6, hy + 1, C.EM4);
    t.px(hx + 7, hy + 2 + jaw, C.EM2);
  }
  // Olho de brasa
  t.ret(hx + 2, hy - 2, 2, 2, C.EM3);
  t.px(hx + 3, hy - 2, C.EM4);

  // Efeito de mordida flamejante nos quadros 13–14
  if (slash === 1) {
    t.anel(hx + 11, hy + 2, 5, 7, 1.8, C.EM2);
    t.anel(hx + 12, hy + 2, 3, 5, 1.2, C.EM4);
  } else if (slash === 2) {
    t.linha(hx + 9, hy - 6, hx + 16, hy + 8, C.EM1, 3);
    t.linha(hx + 10, hy - 5, hx + 15, hy + 7, C.EM3, 1.5);
    t.px(hx + 14, hy - 3, C.EM4);
    t.px(hx + 17, hy + 3, C.EM2);
  }

  t.limparFora(2, foot);
  t.contornar(C.INK);
  return t;
}

// ─── 2. Colosso do Sino (64×64, sola=12 -> pé em y=51) ───
function quadroColossoSino(q) {
  const t = new Tela(64, 64);
  const foot = 51;
  let cx = 32, cy = 30, armL = 0, armR = 0, legL = 0, legR = 0, raise = 0, slam = 0, hurt = false;

  if (q <= 3) { // parado
    cy = 30 + (q === 1 || q === 2 ? 1 : 0);
    armL = q === 2 ? 1 : 0; armR = -armL;
  } else if (q <= 9) { // andar pesado
    const p = (q - 4) / 6 * Math.PI * 2;
    cy = 29.5 + Math.abs(Math.cos(p)) * 1.6;
    legL = Math.sin(p) * 4;
    legR = -legL;
    armL = -legL * 0.7;
    armR = legL * 0.7;
  } else if (q <= 15) { // pancada pesada no chão
    const k = q - 10;
    if (k === 0) { cy = 32; raise = -2; }
    else if (k === 1) { cy = 28; raise = -11; }
    else if (k === 2) { cy = 27; raise = -14; }
    else if (k === 3) { cy = 32; raise = 4; slam = 1; }
    else if (k === 4) { cy = 33; raise = 6; slam = 2; }
    else { cy = 31; raise = 1; }
  } else {
    cx = 28; cy = 30; hurt = true; raise = -4;
  }

  const R_ST = hurt ? [C.BS1, C.EC2, C.EM3] : [C.BS0, C.BS1, C.BS2, C.BS3];
  const R_BR = [C.BR0, C.BR1, C.BR2, C.BR3, C.BR4];

  // Pernas de basalto grosso
  t.ret(cx - 10 + legL, cy + 11, 7, foot - (cy + 11) + 1, C.BS0);
  t.ret(cx - 9 + legL, cy + 11, 4, foot - (cy + 12), C.BS2);
  t.ret(cx + 3 + legR, cy + 11, 7, foot - (cy + 11) + 1, C.BS1);
  t.ret(cx + 4 + legR, cy + 11, 4, foot - (cy + 12), C.BS3);

  // Braço esquerdo (fundo)
  const lx = cx - 14 + armL, ly = cy + 3 + raise;
  t.elipse(lx, ly - 3, 5, 5, sombraLuz(R_ST));
  t.ret(lx - 4, ly, 8, 11, C.BS1);
  t.ret(lx - 3, ly + 8, 7, 5, C.BR2);

  // Torso monolítico de basalto vitrificado
  t.poli([
    [cx - 13, cy - 8], [cx + 13, cy - 8],
    [cx + 11, cy + 12], [cx - 11, cy + 12],
  ], (x, y) => rampa(R_ST, 0.65 - (x - cx) * 0.03 - (y - cy) * 0.025));

  // Ombreiras de fragmento de sino de bronze
  t.poli([[cx - 15, cy - 6], [cx - 12, cy - 13], [cx - 4, cy - 10], [cx - 6, cy - 4]], sombraLuz(R_BR));
  t.poli([[cx + 4, cy - 10], [cx + 12, cy - 13], [cx + 15, cy - 6], [cx + 6, cy - 4]], sombraLuz(R_BR));
  // Frisos dourados nas ombreiras
  t.linha(cx - 12, cy - 11, cx - 5, cy - 9, C.BR4, 1);
  t.linha(cx + 5, cy - 9, cx + 12, cy - 11, C.BR4, 1);

  // Elmo / cabeça encaixada em arco de sino
  t.elipse(cx, cy - 12, 6.5, 5.5, sombraLuz(R_BR));
  t.ret(cx - 4, cy - 13, 8, 3, C.BS0);
  t.ret(cx - 3, cy - 12, 2, 2, C.EM3);
  t.ret(cx + 2, cy - 12, 2, 2, C.EM3);

  // Núcleo de Eco (roxo-âmbar pulsante no peito)
  const pulso = (q % 4 === 1 || q % 4 === 2 || slam > 0) ? 1 : 0;
  t.elipse(cx, cy + 1, 5.2 + pulso * 0.5, 5.2 + pulso * 0.5, C.EC0);
  t.elipse(cx, cy + 1, 3.6, 3.6, C.EC2);
  t.elipse(cx, cy + 1, 2.0, 2.0, pulso ? C.EM4 : C.EM3);
  // Veios de ecolita saindo do núcleo
  t.linha(cx - 4, cy - 2, cx - 9, cy - 5, C.EC3, 1);
  t.linha(cx + 4, cy - 2, cx + 9, cy - 5, C.EC2, 1);
  t.linha(cx - 3, cy + 5, cx - 7, cy + 9, C.EM2, 1);
  t.linha(cx + 3, cy + 5, cx + 7, cy + 9, C.EC3, 1);

  // Braço direito (frente) com manopla de sino
  const rx = cx + 15 + armR, ry = cy + 3 + raise;
  t.elipse(rx, ry - 3, 5.5, 5.5, sombraLuz(R_ST));
  t.ret(rx - 4, ry, 9, 11, C.BS2);
  t.ret(rx - 4, ry + 7, 9, 6, C.BR3);
  t.ret(rx - 3, ry + 8, 7, 2, C.BR4);
  t.px(rx, ry + 10, C.EC3);

  // Onda de choque da pancada no chão (quadros 13–14)
  if (slam === 1) {
    t.anel(cx + 2, foot - 2, 16, 4, 2, C.EC2);
    t.anel(cx + 2, foot - 2, 11, 2.5, 1.4, C.EM3);
  } else if (slam === 2) {
    t.anel(cx + 2, foot - 2, 23, 5.5, 2.2, C.EC3);
    t.anel(cx + 2, foot - 2, 16, 3.5, 1.6, C.EM3);
    for (const dx of [-18, -10, 12, 20]) {
      t.linha(cx + dx, foot - 1, cx + dx + (dx > 0 ? 2 : -2), foot - 9, C.EM2, 2);
      t.px(cx + dx + (dx > 0 ? 2 : -2), foot - 10, C.EM4);
    }
  }

  t.limparFora(2, foot);
  t.contornar(C.INK);
  return t;
}

// ─── 3. Chefe Eco do Sino (128×128, sola=24 -> pé em y=103) ───
function quadroEcoSino(q) {
  const t = new Tela(128, 128);
  const foot = 103;
  let cx = 58, cy = 62, stepL = 0, stepR = 0, maulAng = -0.35, maulLift = 0, cast = 0, impact = 0, hurt = false;

  if (q <= 3) { // parado (respiração majestosa e ressonância)
    cy = 62 + Math.round(Math.sin(q * Math.PI / 2) * 1.5);
    maulAng = -0.35 + Math.sin(q * Math.PI / 2) * 0.06;
  } else if (q <= 9) { // marcha soberana (6 quadros)
    const p = (q - 4) / 6 * Math.PI * 2;
    cy = 61 - Math.abs(Math.sin(p)) * 2.5;
    stepL = Math.sin(p) * 8;
    stepR = -stepL;
    maulAng = -0.32 + Math.sin(p) * 0.14;
  } else if (q <= 15) { // ataque do Badalo do Sino (recolhe, ergue, segura, desce, impacto, volta)
    const k = q - 10;
    if (k === 0) { cx = 54; cy = 64; maulAng = -1.1; maulLift = 4; cast = 1; }
    else if (k === 1) { cx = 56; cy = 59; maulAng = -1.85; maulLift = -14; cast = 2; }
    else if (k === 2) { cx = 57; cy = 58; maulAng = -2.05; maulLift = -18; cast = 3; }
    else if (k === 3) { cx = 63; cy = 62; maulAng = 0.25; maulLift = 2; impact = 1; }
    else if (k === 4) { cx = 64; cy = 64; maulAng = 0.52; maulLift = 8; impact = 2; }
    else { cx = 60; cy = 63; maulAng = -0.1; maulLift = 2; impact = 3; }
  } else { // dano
    cx = 51; cy = 61; hurt = true; maulAng = -0.7; maulLift = -6;
  }

  const R_BELL = hurt ? [C.BR1, C.EC2, C.EM3, C.EM4] : [C.BR0, C.BR1, C.BR2, C.BR3, C.BR4, C.BR5];
  const R_BS = [C.BS0, C.BS1, C.BS2, C.BS3, C.BS4];
  const R_EC = [C.EC0, C.EC1, C.EC2, C.EC3, C.EC4];

  // Manto rasgado ameixa-brasa esvoaçando atrás
  const sway = Math.sin(q * 0.9) * 3;
  t.poli([
    [cx - 12, cy - 12], [cx - 32 + sway, cy + 16], [cx - 36 + sway, cy + 36],
    [cx - 22, cy + 34], [cx - 16, cy + 39], [cx - 6, cy + 28],
  ], (x, y) => (y > cy + 28 ? C.EM0 : x < cx - 24 ? C.MN2 : C.MN1));
  t.linha(cx - 33 + sway, cy + 35, cx - 18, cy + 37, C.BR3, 1.5);

  // Pernas de basalto blindado
  const perna = (px, py, dx, frente) => {
    const col = frente ? C.BS2 : C.BS0;
    const luz = frente ? C.BS3 : C.BS1;
    t.poli([[px - 5, py], [px + 5, py], [px + 6 + dx, foot], [px - 6 + dx, foot]], col);
    t.ret(px - 3 + dx * 0.5, py + 4, 4, foot - py - 8, luz);
    // Joelheira de bronze
    t.elipse(px + dx * 0.4, py + 11, 5, 4, frente ? C.BR3 : C.BR1);
    // Bota pesada com borda dourada
    t.ret(px - 6 + dx, foot - 5, 14, 5, frente ? C.BR2 : C.BR0);
    t.ret(px - 5 + dx, foot - 5, 12, 2, frente ? C.BR4 : C.BR2);
  };
  perna(cx - 10, cy + 16, stepL, false);
  perna(cx + 10, cy + 16, stepR, true);

  // Saia / túnica de basalto com placas de sino
  t.poli([
    [cx - 16, cy + 8], [cx + 16, cy + 8], [cx + 21, cy + 27], [cx - 20, cy + 27],
  ], (x, y) => rampa(R_BS, 0.5 - (x - cx) * 0.015 - (y - cy - 16) * 0.02));
  t.ret(cx - 18, cy + 24, 37, 3, C.BR3);
  t.ret(cx - 6, cy + 10, 12, 16, C.EC0);
  t.ret(cx - 4, cy + 12, 8, 12, C.EC2);
  t.ret(cx - 2, cy + 14, 4, 8, C.EM3);

  // Carapaça monumental do SINO PARTIDO (torso + ombros)
  // Forma trapezoidal/campanular clássica de um grande sino de bronze rachado, com frisos horizontais martelados
  t.poli([
    [cx - 15, cy - 22], [cx + 15, cy - 22],
    [cx + 24, cy + 4], [cx + 27, cy + 11],
    [cx - 27, cy + 11], [cx - 24, cy + 4],
  ], (x, y) => {
    const nx = (x - cx) / 26, ny = (y - (cy - 6)) / 18;
    const friso = (y % 6 === 0) ? -0.14 : (y % 6 === 1) ? 0.08 : 0;
    const brilho = 0.54 - nx * 0.46 - ny * 0.24 + Math.cos(nx * 4.5) * 0.11 + friso;
    return rampa(R_BELL, brilho);
  });
  // Aro reforçado na boca do sino (cintura) com sombreamento direcional
  t.ret(cx - 26, cy + 6, 30, 4, C.BR4);
  t.ret(cx + 4, cy + 6, 22, 4, C.BR2);
  t.ret(cx - 27, cy + 10, 54, 2, C.BR0);
  t.ret(cx - 21, cy - 14, 26, 2, C.BR4);
  t.ret(cx + 5, cy - 14, 16, 2, C.BR1);

  // RACHADURA ICÔNICA DO SINO (fenda brilhante roxo-âmbar cortando o peito!)
  const fendaPts = [
    [cx - 2, cy - 21], [cx + 4, cy - 13], [cx - 5, cy - 5],
    [cx + 5, cy + 2], [cx - 1, cy + 10],
  ];
  for (let i = 0; i < fendaPts.length - 1; i++) {
    t.linha(fendaPts[i][0], fendaPts[i][1], fendaPts[i + 1][0], fendaPts[i + 1][1], C.EC1, 5);
    t.linha(fendaPts[i][0], fendaPts[i][1], fendaPts[i + 1][0], fendaPts[i + 1][1], C.EC3, 3);
    t.linha(fendaPts[i][0], fendaPts[i][1], fendaPts[i + 1][0], fendaPts[i + 1][1], cast > 0 || impact > 0 ? C.EM4 : C.EM3, 1.5);
  }

  // Cabeça espectral encapuzada sob o jugo do Sino + coroa de cristais de ecolita
  t.poli([
    [cx - 13, cy - 21], [cx - 9, cy - 35], [cx + 9, cy - 35], [cx + 13, cy - 21],
  ], sombraLuz(R_BS));
  // Jugo/coroa quebrada de bronze no topo
  t.poli([[cx - 14, cy - 30], [cx - 18, cy - 41], [cx - 8, cy - 34]], C.BR3);
  t.poli([[cx + 14, cy - 30], [cx + 18, cy - 41], [cx + 8, cy - 34]], C.BR2);
  // Cristais de ecolita irrompendo da coroa partida
  t.poli([[cx - 6, cy - 34], [cx - 8, cy - 46], [cx - 1, cy - 35]], C.EC3);
  t.poli([[cx - 2, cy - 35], [cx, cy - 50], [cx + 4, cy - 35]], C.EM3);
  t.poli([[cx + 3, cy - 34], [cx + 9, cy - 45], [cx + 7, cy - 33]], C.EC2);
  // Rosto em cavidade sombria com olhos âmbar ardentes
  t.elipse(cx + 1, cy - 26, 7, 5, C.BS0);
  t.ret(cx - 3, cy - 27, 3, 2, C.EM3);
  t.ret(cx + 3, cy - 27, 3, 2, C.EM3);
  t.px(cx - 2, cy - 27, C.EM4);
  t.px(cx + 4, cy - 27, C.EM4);

  // Braço esquerdo (canaliza anéis de ressonância do Sino)
  const sxL = cx - 22, syL = cy - 11;
  t.elipse(sxL, syL, 8, 7, sombraLuz(R_BELL));
  t.linha(sxL, syL + 4, sxL - 10, syL + 16 - (cast ? 8 : 0), C.BS2, 6);
  t.elipse(sxL - 11, syL + 17 - (cast ? 8 : 0), 5, 5, C.BR3);
  if (cast >= 2) {
    t.anel(sxL - 12, syL + 8, 9 + cast * 2, 9 + cast * 2, 1.8, C.EC3);
    t.anel(sxL - 12, syL + 8, 5 + cast, 5 + cast, 1.4, C.EM3);
  }

  // Braço direito + COLOSSAL BADALO DO SINO (arma principal)
  const sxR = cx + 22, syR = cy - 10 + maulLift * 0.35;
  t.elipse(sxR, syR, 8.5, 7.5, sombraLuz(R_BELL));
  const handX = sxR + Math.cos(maulAng + 0.5) * 14;
  const handY = syR + 10 + maulLift * 0.65 + Math.sin(maulAng + 0.5) * 8;
  t.linha(sxR, syR + 2, handX, handY, C.BS2, 6);
  t.elipse(handX, handY, 5, 5, C.BR3);

  // Haste e cabeça do Badalo do Sino
  const len = 38;
  const tipX = handX + Math.cos(maulAng) * len;
  const tipY = handY + Math.sin(maulAng) * len;
  const pomX = handX - Math.cos(maulAng) * 12;
  const pomY = handY - Math.sin(maulAng) * 12;
  t.linha(pomX, pomY, tipX, tipY, C.BR1, 5);
  t.linha(pomX, pomY, tipX, tipY, C.BR4, 2);
  // Cabeça pesada de Badalo (pera de bronze com faixa de ecolita luminosa)
  t.elipse(tipX, tipY, 10, 10, sombraLuz(R_BELL));
  t.elipse(tipX, tipY, 6, 6, sombraLuz(R_EC));
  t.elipse(tipX, tipY, 3, 3, cast || impact ? C.EM4 : C.EM3);

  // VFX de Badalada / Ressonância nos quadros de ataque (12–15)
  if (cast === 3) {
    t.anel(cx, cy - 38, 18, 7, 1.8, C.EC3);
    t.anel(tipX, tipY, 15, 15, 2, C.EM3);
  }
  if (impact === 1) { // Arco descendente ressonante
    for (let a = -1.6; a <= 0.6; a += 0.08) {
      const rx = handX + Math.cos(a) * 42, ry = handY + Math.sin(a) * 42;
      t.elipse(rx, ry, 4, 4, a > -0.3 ? C.EM3 : C.EC2);
      t.elipse(rx - 2, ry - 1, 2, 2, C.EM4);
    }
  } else if (impact === 2) { // Impacto: pilares sonoros roxo-âmbar e anéis no chão
    const ix = Math.min(104, Math.max(76, Math.round(tipX)));
    t.anel(ix, foot - 4, 28, 7, 2.5, C.EC2);
    t.anel(ix, foot - 4, 19, 4.5, 2, C.EM3);
    // Coluna de ressonância
    t.poli([[ix - 10, foot - 3], [ix - 5, 26], [ix + 5, 26], [ix + 10, foot - 3]], C.EC1);
    t.poli([[ix - 6, foot - 3], [ix - 2, 32], [ix + 2, 32], [ix + 6, foot - 3]], C.EM2);
    t.poli([[ix - 3, foot - 3], [ix - 1, 40], [ix + 1, 40], [ix + 3, foot - 3]], C.EM4);
    // Anéis horizontais subindo pelo pilar
    t.anel(ix, 76, 16, 4, 1.8, C.EC4);
    t.anel(ix, 54, 12, 3.5, 1.6, C.EM3);
  } else if (impact === 3) { // Reverberação decaindo
    t.anel(cx + 30, foot - 4, 22, 5, 1.5, C.EC2);
    t.anel(cx + 30, foot - 4, 12, 3, 1.2, C.EM2);
  }

  // Partículas sutis de ecolita/brasa pairando
  for (let p = 0; p < 4; p++) {
    const px = cx - 26 + ((p * 19 + q * 3) % 52);
    const py = cy - 42 + ((p * 13 - q * 2 + 40) % 36);
    if (!t.opaco(px, py)) t.px(px, py, p % 2 ? C.EC3 : C.EM3);
  }

  t.limparFora(3, foot);
  t.contornar(C.INK);
  return t;
}

// ─── Montagem da folha horizontal (17 quadros) ───
function montarFolha(lado, fnQuadro, destinoRel) {
  const N = 17;
  const W = lado * N, H = lado;
  const rgba = Buffer.alloc(W * H * 4);
  for (let q = 0; q < N; q++) {
    const frame = fnQuadro(q);
    for (let y = 0; y < lado; y++) {
      for (let x = 0; x < lado; x++) {
        const s = (y * lado + x) * 4;
        const d = (y * W + q * lado + x) * 4;
        rgba[d] = frame.d[s];
        rgba[d + 1] = frame.d[s + 1];
        rgba[d + 2] = frame.d[s + 2];
        rgba[d + 3] = frame.d[s + 3];
      }
    }
  }
  const dest = path.join(RAIZ, destinoRel);
  fs.writeFileSync(dest, encodePNG(W, H, rgba));
  console.log(`Gerado ${destinoRel} (${W}×${H})`);
}

montarFolha(64, quadroCaoCinza, "web/arte/cao_cinza.png");
montarFolha(64, quadroColossoSino, "web/arte/colosso_sino.png");
montarFolha(128, quadroEcoSino, "web/arte/eco_sino.png");
