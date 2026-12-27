// A Contadora de Cinzas, chefe do Cofre das Cinzas (tesoureira de Toada).
// Padrão Forja v2 (Codixel): quadros 128×128, virada para a direita, sola a 24 px da borda inferior (y=104).
// 0-3 parado, 4-9 planar litúrgico, 10-15 sentença da tesoureira (selo aéreo + moeda colossal),
// 16 dano, 17-18 fechada, 19-20 aberta, 21 ergue a chave, 22-23 queda.
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { createRequire } from 'node:module';

const require = createRequire(import.meta.url);
const __dirname = path.dirname(fileURLToPath(import.meta.url));
const RAIZ = path.resolve(__dirname, '../..');
const BRAIN_DIR = '/home/gabedsam01/.gemini/antigravity/brain/e9652531-ad94-4493-aa22-d8ef139a354e';
const P = require(path.join(RAIZ, '.agents/plugins/vale-gamedev/skills/codixel/core/pixel.js'));

const L = 128;
const X_BASE = 64;
const Y_SOLA = 104; // contorno inferior em y=104 -> sola: 24 (128 - 104)
const Y_BASE = Y_SOLA - 1; // y=103 é a última linha de preenchimento interno

// Paleta aprovada (18 cores opacas exatas). Nenhuma cor mais escura que #2a1b33.
// Zero #000000, zero #ffffff, zero #231b30, zero #7fe0c0/#7fe3c4, branco quente #fff6e0.
const HEX = {
  tinta: '#2a1b33',
  m0: '#3a304a', m1: '#564b69', m2: '#7b708f', m3: '#aba0bd', // veludo-cinza
  g0: '#7d4a1e', g1: '#b97a26', g2: '#f2b63d', g3: '#ffe08a', // ouro/brocado
  f0: '#433c52', f1: '#655f78', f2: '#958fa8', f3: '#c9c3cf', // ferro da porta
  b0: '#a33a35', b1: '#ff6a2c', b2: '#ff8a3c', b3: '#ffd84a', // brasa/fogo
  w0: '#fff6e0', // branco quente
};
const hexRgb = (h) => [parseInt(h.slice(1, 3), 16), parseInt(h.slice(3, 5), 16), parseInt(h.slice(5, 7), 16)];
const C = Object.fromEntries(Object.entries(HEX).map(([k, v]) => [k, P.col(hexRgb(v))]));
const RAMPA = {
  manto: [C.m0, C.m1, C.m2, C.m3],
  ouro: [C.g0, C.g1, C.g2, C.g3],
  ferro: [C.f0, C.f1, C.f2, C.f3],
};
const M_RGB = {
  manto: [hexRgb(HEX.m0), hexRgb(HEX.m1), hexRgb(HEX.m2), hexRgb(HEX.m3)],
  mantoEsc: [hexRgb(HEX.m0), hexRgb(HEX.m0), hexRgb(HEX.m1), hexRgb(HEX.m2)],
  ouro: [hexRgb(HEX.g0), hexRgb(HEX.g1), hexRgb(HEX.g2), hexRgb(HEX.g3)],
  ferro: [hexRgb(HEX.f0), hexRgb(HEX.f1), hexRgb(HEX.f2), hexRgb(HEX.f3)],
};

const novoBuf = () => new P.Buf(L, L);
const pick = (v, arr) => arr[P.clamp(Math.floor(v * arr.length), 0, arr.length - 1)];

function endurecer(buf) {
  for (let i = 0; i < buf.px.length; i++) {
    const a = buf.px[i] >>> 24;
    if (a >= 128) buf.px[i] = (buf.px[i] | 0xff000000) >>> 0;
    else buf.px[i] = 0;
  }
}

function contornarInPlace(buf, cor = C.tinta) {
  endurecer(buf);
  const src = buf.px.slice();
  for (let y = 0; y < L; y++) {
    for (let x = 0; x < L; x++) {
      const i = y * L + x;
      if (src[i] >>> 24) continue;
      if (
        (x > 0 && (src[i - 1] >>> 24)) ||
        (x < L - 1 && (src[i + 1] >>> 24)) ||
        (y > 0 && (src[i - L] >>> 24)) ||
        (y < L - 1 && (src[i + L] >>> 24))
      ) {
        buf.px[i] = cor;
      }
    }
  }
  return buf;
}

// Compõe sub-camada: como cada sub-camada recebe seu contorno #2a1b33 de 1px,
// não contornamos o quadro final outra vez (zero borda dupla 2px!).
function compor(dst, src, comContorno = true) {
  if (comContorno) contornarInPlace(src, C.tinta);
  else endurecer(src);
  for (let i = 0; i < dst.px.length; i++) {
    if (src.px[i] >>> 24) dst.px[i] = src.px[i];
  }
}

// Remove speckles isolados 1px em 4-vizinhos dentro de áreas sólidas preservando olhos e brilho quente
function limparSpeckles(buf) {
  const protegidas = new Set([C.w0]);
  for (let pass = 0; pass < 2; pass++) {
    const src = buf.px.slice();
    for (let y = 2; y < L - 2; y++) {
      for (let x = 2; x < L - 2; x++) {
        const i = y * L + x;
        const c = src[i];
        if (!(c >>> 24) || protegidas.has(c)) continue;
        const n4 = [src[i - 1], src[i + 1], src[i - L], src[i + L]];
        if (n4.some((v) => !(v >>> 24))) continue;
        if (n4.includes(c)) continue;
        if (c === C.tinta && n4.some((v) => v === C.w0 || v === C.b3 || v === C.b1)) continue;
        const votos = new Map();
        for (const v of n4) votos.set(v, (votos.get(v) || 0) + 1);
        let melhor = null, max = -1;
        for (const [k, qtd] of votos) {
          const peso = k === C.tinta ? qtd - 0.5 : qtd;
          if (peso > max) { max = peso; melhor = k; }
        }
        if (melhor != null) buf.px[i] = melhor;
      }
    }
  }
}

function elipsePreenchida(buf, cx, cy, rx, ry, fn) {
  const x0 = Math.max(4, Math.floor(cx - rx - 1));
  const x1 = Math.min(122, Math.ceil(cx + rx + 1));
  const y0 = Math.max(4, Math.floor(cy - ry - 1));
  const y1 = Math.min(Y_BASE, Math.ceil(cy + ry + 1));
  for (let y = y0; y <= y1; y++) {
    for (let x = x0; x <= x1; x++) {
      const u = (x - cx) / (rx || 1);
      const v = (y - cy) / (ry || 1);
      const q = u * u + v * v;
      if (q <= 1) {
        const c = typeof fn === 'function' ? fn(x, y, u, v, q) : fn;
        if (c) buf.px[y * L + x] = c;
      }
    }
  }
}

function linhaEspessa(buf, x0, y0, x1, y1, r, fn) {
  const dx = x1 - x0;
  const dy = y1 - y0;
  const X0 = Math.max(4, Math.floor(Math.min(x0, x1) - r - 1));
  const X1 = Math.min(122, Math.ceil(Math.max(x0, x1) + r + 1));
  const Y0 = Math.max(4, Math.floor(Math.min(y0, y1) - r - 1));
  const Y1 = Math.min(Y_BASE, Math.ceil(Math.max(y0, y1) + r + 1));
  const l2 = dx * dx + dy * dy || 1;
  for (let y = Y0; y <= Y1; y++) {
    for (let x = X0; x <= X1; x++) {
      const t = P.clamp(((x - x0) * dx + (y - y0) * dy) / l2);
      const px = x0 + dx * t;
      const py = y0 + dy * t;
      const d = Math.hypot(x - px, y - py);
      if (d <= r) {
        const nx = (x - px) / (r || 1);
        const ny = (y - py) / (r || 1);
        const c = typeof fn === 'function' ? fn(x, y, t, nx, ny, d / r) : fn;
        if (c) buf.px[y * L + x] = c;
      }
    }
  }
}

function pxSet(buf, x, y, c) {
  const xi = Math.round(x), yi = Math.round(y);
  if (xi >= 4 && xi <= 122 && yi >= 4 && yi <= Y_BASE) buf.px[yi * L + xi] = c;
}

// Estrela cruciforme limpa (zero speckle, alto impacto dourado)
function desenharEstrelaCruz(buf, cx, cy, raio, corNuc = C.w0, corRaio = C.b3, corPonta = C.g2) {
  const x = Math.round(cx), y = Math.round(cy);
  for (let d = 1; d <= raio; d++) {
    const c = d <= Math.ceil(raio * 0.45) ? corNuc : d <= Math.ceil(raio * 0.78) ? corRaio : corPonta;
    pxSet(buf, x + d, y, c);
    pxSet(buf, x - d, y, c);
    pxSet(buf, x, y + d, c);
    pxSet(buf, x, y - d, c);
  }
  // núcleo 3x3 firme em cruz/diamante
  pxSet(buf, x, y, corNuc);
  if (raio >= 3) {
    pxSet(buf, x + 1, y + 1, corRaio);
    pxSet(buf, x - 1, y + 1, corRaio);
    pxSet(buf, x + 1, y - 1, corRaio);
    pxSet(buf, x - 1, y - 1, corRaio);
  }
}

// Pequena moeda dourada girando/inclinada (rx, ry controlam perspectiva!)
function desenharMoedaPeq(buf, cx, cy, rx, ry, quente = false) {
  elipsePreenchida(buf, cx, cy, rx + 0.5, ry + 0.5, (x, y, u, v, q) => {
    if (q > 0.72) return quente ? (v < 0 ? C.b3 : C.b0) : (u + v < 0 ? C.g2 : C.g0);
    if (quente) return u + v < -0.2 ? C.w0 : v < 0.35 ? C.b3 : C.b1;
    return u + v < -0.35 ? C.w0 : u + v < 0.2 ? C.g3 : C.g2;
  });
}

// ------------------------------------------------------------
// Sub-desenhadores semânticos
// ------------------------------------------------------------

function desenharManopla(buf, mx, my, ang = 0, aberta = false) {
  const c = Math.cos(ang), s = Math.sin(ang);
  const em = (u, v) => [mx + u * c - v * s, my + u * s + v * c];
  const palma = P.ell(mx, my, 4.0, 3.5, ang);
  const dedos = aberta
    ? [P.ell(...em(3.4, -1.8), 2.0, 1.3, ang - 0.3), P.ell(...em(3.7, 0.2), 2.1, 1.3, ang), P.ell(...em(3.0, 2.0), 1.8, 1.2, ang + 0.3)]
    : [P.ell(...em(1.7, -1.8), 2.1, 1.7, ang), P.ell(...em(1.9, 0.2), 2.1, 1.8, ang), P.ell(...em(1.5, 2.0), 1.9, 1.6, ang)];
  P.solid(buf, [palma, ...dedos], M_RGB.ouro, { light: [-0.6, -0.7, 0.45], ambient: 0.25, gloss: 0.35, shine: 8 });
  const [tx, ty] = em(-0.4, -2.9);
  elipsePreenchida(buf, tx, ty, 1.7, 1.3, (x, y, u, v) => (u + v < -0.2 ? C.g3 : u + v < 0.7 ? C.g2 : C.g0));
}

function desenharManga(buf, ombro, mao, dirCot, cores, largOmbro, largBoca, comAbaSino = true, rimLuz = 0) {
  const [ox, oy] = ombro;
  const [mx, my] = mao;
  const dist = Math.hypot(mx - ox, my - oy);
  const l1 = Math.max(11, dist * 0.54);
  const l2 = Math.max(11, dist * 0.56);
  // Escolhe sempre a solução de cotovelo mais BAIXA quando dirCot === 'baixo' (nunca cobre o rosto!)
  let cot;
  if (dirCot === 'baixo') {
    const c1 = P.ik(ox, oy, mx, my, l1, l2, 1);
    const c2 = P.ik(ox, oy, mx, my, l1, l2, -1);
    cot = c1[1] >= c2[1] ? c1 : c2;
  } else {
    cot = P.ik(ox, oy, mx, my, l1, l2, dirCot);
  }

  const prims = [
    P.cap(ox, oy, cot[0], cot[1], largOmbro, largOmbro + 1.0),
    P.cap(cot[0], cot[1], mx, my, largOmbro + 1.0, largBoca),
  ];
  if (comAbaSino) {
    prims.push(P.cap(cot[0] + (mx - cot[0]) * 0.42, cot[1] + (my - cot[1]) * 0.42, mx - (mx - ox > 0 ? 2 : -2), my + 8.0, largBoca * 0.90, largBoca * 0.50));
  }

  P.solid(buf, prims, cores, {
    light: rimLuz ? [0.25, -0.65, 0.45] : [-0.58, -0.68, 0.45],
    ambient: 0.22,
    k: 0.9,
    shade: (x, y) => {
      const dCot = Math.hypot(x - cot[0], y - cot[1]);
      if (dCot < 3.4 && Math.abs((x - cot[0]) * 0.5 + (y - cot[1]) * 0.85) < 1.1) return 0.7;
      return 1;
    },
  });

  // Tarja de brocado dourado perto da boca da manga
  const dx = mx - cot[0];
  const dy = my - cot[1];
  const dl = Math.hypot(dx, dy) || 1;
  const ux = dx / dl, uy = dy / dl;
  const px = -uy, py = ux;
  const fx = mx - ux * 2.8;
  const fy = my - uy * 2.8;
  for (let s = -largBoca + 0.5; s <= largBoca - 0.5; s += 0.5) {
    for (let t = -1.2; t <= 1.2; t += 0.5) {
      const bx = Math.round(fx + px * s + ux * t);
      const by = Math.round(fy + py * s + uy * t);
      if (bx < 4 || by < 4 || bx > 122 || by > Y_BASE) continue;
      if (!(buf.px[by * L + bx] >>> 24)) continue;
      const lit = (-s / largBoca) * 0.55 - t * 0.2;
      buf.px[by * L + bx] = lit > 0.3 ? C.g3 : lit > -0.15 ? C.g2 : lit > -0.5 ? C.g1 : C.g0;
    }
  }

  // Rim-light dourado na borda direita da manga direita em quadros de selo/explosão
  if (rimLuz > 0 && mx >= ox) {
    for (let y = Math.max(4, Math.floor(Math.min(oy, my) - 6)); y <= Math.min(Y_BASE, Math.ceil(Math.max(oy, my) + 12)); y++) {
      for (let x = 122; x >= 4; x--) {
        const i = y * L + x;
        if (buf.px[i] >>> 24) {
          buf.px[i] = rimLuz === 2 ? C.b3 : C.g3;
          if (rimLuz === 2 && x > 4 && (buf.px[i - 1] >>> 24)) buf.px[i - 1] = C.g2;
          break;
        }
      }
    }
  }

  elipsePreenchida(buf, mx + ux * 0.4, my + uy * 0.4, largBoca * 0.56, largBoca * 0.56, (x, y, u, v) =>
    u * u + v * v < 0.42 ? C.tinta : C.m0
  );
}

// Balança com inércia real: pende controla o travessão, swayOuro/swayCinza balançam os pratos fora de fase!
function desenharBalanca(buf, mx, my, opt = {}) {
  const deitada = !!opt.deitada;
  const pende = opt.pende || 0;
  const swayOuro = opt.swayOuro || 0;
  const swayCinza = opt.swayCinza || 0;
  const dropCinza = opt.dropCinza || 0; // alonga corrente quando o prato de cinzas despenca pesado
  const brilhoOuro = !!opt.brilhoOuro;

  if (deitada) {
    const bx = Math.max(24, mx), by = Y_BASE - 2;
    linhaEspessa(buf, bx - 5, by - 4, bx + 11, by - 2, 1.1, (x, y, t, nx, ny) => (ny < -0.2 ? C.g3 : ny < 0.4 ? C.g2 : C.g0));
    elipsePreenchida(buf, bx + 12, by - 2, 2.3, 2.3, (x, y, u, v, q) => (q < 0.3 ? 0 : v < 0 ? C.g3 : C.g1));
    linhaEspessa(buf, bx - 15, by + 1, bx + 4, by - 8, 1.2, (x, y, t, nx, ny) => (ny < 0 ? C.g3 : C.g1));
    buf.line(bx - 14, by + 1, bx - 16, by, C.g1);
    buf.line(bx + 4, by - 8, bx + 5, by - 2, C.g1);
    elipsePreenchida(buf, bx - 15, by, 6.4, 2.0, (x, y, u, v) => (v < 0 ? C.g2 : C.g0));
    elipsePreenchida(buf, bx - 16, by - 1.5, 3.6, 1.6, (x, y, u, v) => (v < 0 ? C.g3 : C.g2));
    pxSet(buf, bx - 17, by - 2, C.w0);
    elipsePreenchida(buf, bx + 6, by, 6.0, 2.0, (x, y, u, v) => (v < 0 ? C.g1 : C.g0));
    elipsePreenchida(buf, bx + 6, by - 1.8, 4.2, 1.8, (x, y, u, v) => (u + v < -0.3 ? C.m3 : u < 0.3 ? C.m2 : C.m1));
    return { ouroPos: [bx - 15, by - 2], cinzaPos: [bx + 6, by - 2] };
  }

  const eixoY = my + 6;
  // Argola de empunhadura com brilho metálico
  elipsePreenchida(buf, mx, my + 2.5, 2.7, 2.9, (x, y, u, v, q) => (q < 0.25 ? 0 : u + v < -0.45 ? C.w0 : u + v < -0.1 ? C.g3 : C.g1));
  // Haste vertical ornamentada
  linhaEspessa(buf, mx, my + 4.5, mx, eixoY + 1, 1.25, (x, y, t, nx) => (nx < -0.25 ? C.g3 : nx < 0.3 ? C.g2 : C.g0));

  // Travessão largo (26 px), garantindo x >= 11
  const meia = 13.0;
  const ex = Math.max(12, mx - meia), ey = eixoY + 1 - pende;
  const dx = Math.min(115, mx + meia), dy = eixoY + 1 + pende;
  linhaEspessa(buf, ex, ey, dx, dy, 1.3, (x, y, t, nx, ny) => (ny < -0.25 ? C.g3 : ny < 0.4 ? C.g2 : C.g0));
  // Florão central em relevo
  elipsePreenchida(buf, mx, eixoY + 1, 2.8, 2.5, (x, y, u, v) => (u + v < -0.45 ? C.w0 : u + v < -0.05 ? C.g3 : u + v < 0.55 ? C.g2 : C.g0));
  // Pontas recurvadas
  pxSet(buf, ex, ey - 1, C.w0); pxSet(buf, ex - 1, ey - 1, C.g2);
  pxSet(buf, dx, dy - 1, C.g3); pxSet(buf, dx + 1, dy - 1, C.g2);

  let ouroPos = [ex, ey + 12];
  let cinzaPos = [dx, dy + 12];

  // Pratos com sway e inércia independentes
  const pratos = [
    { px: ex, py: ey, temOuro: true, sway: swayOuro, len: 12 },
    { px: dx, py: dy, temOuro: false, sway: swayCinza, len: 12 + dropCinza },
  ];
  for (const pr of pratos) {
    const bx = Math.max(11, Math.min(116, pr.px + pr.sway));
    const pratoY = Math.min(Y_BASE - 4, pr.py + pr.len);
    if (pr.temOuro) ouroPos = [bx, pratoY - 2];
    else cinzaPos = [bx, pratoY - 2];

    // Correntes limpas contínuas
    buf.line(Math.round(pr.px), Math.round(pr.py + 1), Math.round(bx - 5), Math.round(pratoY), C.g2);
    buf.line(Math.round(pr.px), Math.round(pr.py + 1), Math.round(bx + 5), Math.round(pratoY), C.g0);
    if (pr.len >= 13) {
      // corrente central reforçada quando despenca
      buf.line(Math.round(pr.px), Math.round(pr.py + 2), Math.round(bx), Math.round(pratoY), C.g1);
    }

    if (pr.temOuro) {
      elipsePreenchida(buf, bx, pratoY - 1.8, 4.9, 2.9, (x, y, u, v) => {
        if (v > 0.25) return C.g1;
        return u + v < -0.45 ? C.w0 : u + v < 0.15 ? C.g3 : u < 0.5 ? C.g2 : C.g0;
      });
      // moedas empilhadas visíveis
      pxSet(buf, bx - 2, pratoY - 3, C.w0);
      pxSet(buf, bx - 1, pratoY - 3, C.g3);
      pxSet(buf, bx + 1, pratoY - 3, C.g3);
      if (brilhoOuro) {
        desenharEstrelaCruz(buf, bx - 2, pratoY - 6, 3, C.w0, C.b3, C.g2);
        desenharEstrelaCruz(buf, bx + 3, pratoY - 4, 2, C.w0, C.g3, C.g2);
      }
    } else {
      elipsePreenchida(buf, bx, pratoY - 1.8, 5.0, 3.0, (x, y, u, v) => {
        if (Math.abs(u) + Math.max(0, -v) * 0.9 > 1.15) return 0;
        return u + v < -0.35 ? C.m3 : u < 0.2 ? C.m2 : C.m1;
      });
      // brasa viva mais forte se o prato despenca na sentença!
      const bCor = dropCinza > 1 ? C.b3 : C.b2;
      pxSet(buf, bx, pratoY - 2, bCor);
      pxSet(buf, bx + 1, pratoY - 2, C.b1);
      pxSet(buf, bx - 1, pratoY - 1, C.b1);
      pxSet(buf, bx, pratoY - 1, C.b0);
    }

    // Taça metálica em perspectiva com especular
    for (let x = -6; x <= 6; x++) {
      const ax = Math.abs(x) / 6;
      const rim = Math.round(pratoY);
      const bot = Math.round(pratoY + 2.8 * (1 - ax * ax * 0.85));
      pxSet(buf, bx + x, rim, x === -3 ? C.w0 : x < -1 ? C.g3 : x < 3 ? C.g2 : C.g1);
      for (let y = rim + 1; y <= bot; y++) {
        pxSet(buf, bx + x, y, y === bot ? C.g0 : x < -1 ? C.g2 : x < 3 ? C.g1 : C.g0);
      }
    }
  }
  return { ouroPos, cinzaPos };
}

// Chave monumental de cofre.
// opt.giroEixo = true desenha a chave girada 90° em torno da própria haste (q12 — destrancando o selo!).
// opt.seguraU controla qual ponto 'u' da chave está na mão (default 0 = meio da haste; +15 = colo logo abaixo da argola!).
function desenharChave(buf, mx, my, ang, opt = {}) {
  const esc = opt.escala ?? 0.90;
  const giroEixo = !!opt.giroEixo;
  const seguraU = opt.seguraU ?? 0;
  const c = Math.cos(ang), s = Math.sin(ang);
  const em = (u, v) => {
    const uu = u - seguraU;
    return [mx + (uu * s + v * c) * esc, my + (-uu * c + v * s) * esc];
  };
  const inv = (x, y) => {
    const dx = (x - mx) / esc, dy = (y - my) / esc;
    return [dx * s - dy * c + seguraU, dx * c + dy * s];
  };
  const luzCor = (v) => (v < -0.5 ? C.w0 : v < -0.2 ? C.g3 : v < 0.2 ? C.g2 : v < 0.6 ? C.g1 : C.g0);

  const pts = [em(-31, -13), em(-31, 13), em(39, 13), em(39, -13)];
  const x0 = Math.max(4, Math.floor(Math.min(...pts.map((p) => p[0])) - 2));
  const x1 = Math.min(122, Math.ceil(Math.max(...pts.map((p) => p[0])) + 2));
  const y0 = Math.max(5, Math.floor(Math.min(...pts.map((p) => p[1])) - 2));
  const y1 = Math.min(Y_BASE, Math.ceil(Math.max(...pts.map((p) => p[1])) + 2));

  for (let y = y0; y <= y1; y++) {
    for (let x = x0; x <= x1; x++) {
      const [u, v] = inv(x, y);
      let cor = 0;

      // Haste canelada robusta com filete especular
      if (u >= -26 && u <= 18 && Math.abs(v) <= 2.15) {
        if (opt.brasa && u <= -12 && Math.abs(v) <= 1.2) cor = C.w0;
        else cor = v < -0.85 ? C.w0 : v < -0.25 ? C.g3 : v < 0.7 ? C.g2 : C.g0;
        if (Math.abs(v) < 0.42 && u > -10 && u < 14) cor = opt.brasa ? C.b3 : C.g1;
      }

      // Colares / nós ornamentais
      for (const [nu, nw, nh] of [[-10, 1.9, 3.4], [5, 1.8, 3.3], [16.5, 2.4, 4.7]]) {
        if (Math.abs(u - nu) <= nw && Math.abs(v) <= nh) {
          cor = v < -1.1 ? C.w0 : v < -0.3 ? C.g3 : v < 1.3 ? C.g2 : C.g0;
        }
      }

      // Pomel traseiro sob o palhetão
      if (Math.hypot(u + 26.5, v) <= 2.8) {
        cor = opt.brasa ? (v < 0 ? C.w0 : C.b3) : (v < -0.5 ? C.g3 : v < 0.8 ? C.g2 : C.g0);
      }

      // Palhetão monumental de 3 dentes em escada (escorço quando girada 90° em torno do eixo!)
      if (giroEixo) {
        if (u >= -24 && u <= -11.5 && Math.abs(v) <= 4.3) {
          const dent = Math.abs(v) <= 3.1 && (u < -20.8 || (u > -18.8 && u < -15.8) || u > -14.2);
          if (Math.abs(v) <= 2.1 || dent) {
            cor = Math.abs(v) < 1.0 ? C.w0 : opt.brasa ? C.b3 : C.g2;
          }
        }
      } else {
        if (u >= -24 && u <= -12 && v >= 1.5) {
          const naBarra = v <= 4.3;
          const d1 = u >= -24 && u <= -20.8 && v <= 10.6;
          const d2 = u >= -19.4 && u <= -16.5 && v <= 8.5;
          const d3 = u >= -15.1 && u <= -12.0 && v <= 11.4;
          if (naBarra || d1 || d2 || d3) {
            const borda = v > 9.7 || u < -23.0 || (u > -16.4 && u < -15.2);
            cor = borda ? C.g0 : opt.brasa && v > 6.5 ? C.b3 : (u < -18.5 ? C.g2 : v < 5.5 ? C.g3 : C.g2);
            if (naBarra && v < 2.6) cor = C.g3;
          }
        }
      }

      // Argola monumental com 4 florões (em escorço elíptico estreito quando giroEixo=true!)
      const ru = u - 26.5;
      const rv = giroEixo ? v * 2.25 : v;
      const ra = Math.hypot(ru, rv);
      if (ra >= 4.8 && ra <= 9.2) {
        cor = ra < 6.1 ? C.g0 : luzCor(rv / 9.2);
        if (ru < -1.2 && rv < -1.2 && ra > 6.4 && ra < 8.4) cor = C.w0;
      }
      if (giroEixo) {
        // Florões em perfil superior/inferior + barra central da argola girada
        for (const au of [-1, 1]) {
          const dF = Math.hypot(ru - au * 9.4, v);
          if (dF <= 2.4) cor = v < -0.5 ? C.w0 : C.g2;
        }
        if (Math.hypot(ru, v) <= 2.3 && opt.brasa) cor = C.w0;
      } else {
        for (const [au, av] of [[0, 1], [0, -1], [1, 0], [-1, 0]]) {
          const dF = Math.hypot(ru - au * 9.3, rv - av * 9.3);
          if (dF <= 2.4) cor = rv + ru * 0.2 < -2 ? C.w0 : dF < 1.3 ? C.g2 : C.g1;
        }
      }
      if (opt.brasa && ra < 4.8) {
        cor = ra < 2.0 ? C.w0 : ra < 3.4 ? C.b3 : C.b1;
      }

      if (cor) buf.px[y * L + x] = cor;
    }
  }
  return { argola: em(26.5, 0), ponta: em(-25.5, 0) };
}

function desenharPortaCofre(buf, px, py, estado, gira, pulso, brasaPorta = 0) {
  const r = 13;

  // Aro externo pesado de bronze/ouro com especular limpo
  elipsePreenchida(buf, px, py, r + 0.5, r + 0.5, (x, y, u, v, q) => {
    if (q > 0.88) return C.g0;
    const luz = -u * 0.65 - v * 0.65;
    if (q < 0.62) return luz > 0.1 ? C.g1 : C.g0;
    return luz > 0.55 ? C.w0 : luz > 0.25 ? C.g3 : luz > -0.2 ? C.g2 : C.g1;
  });

  const desenharDobradicas = (aberta) => {
    for (const dy of [-6.5, 5.5]) {
      const xStart = aberta ? px - r - 4.4 : px - r - 1.6;
      const xEnd = px - r + 2.2;
      for (let yy = Math.round(py + dy - 1.5); yy <= Math.round(py + dy + 1.5); yy++) {
        for (let xx = Math.round(xStart); xx <= Math.round(xEnd); xx++) {
          const isTop = yy <= Math.round(py + dy - 1);
          const isBot = yy >= Math.round(py + dy + 1);
          pxSet(buf, xx, yy, isTop ? C.g3 : isBot ? C.g0 : C.g2);
        }
      }
      const pinoX = Math.round(px - r - 0.4);
      for (let yy = Math.round(py + dy - 2.2); yy <= Math.round(py + dy + 2.2); yy++) {
        pxSet(buf, pinoX, yy, C.f3);
      }
    }
  };

  if (estado === 2) {
    // ABERTA: fornalha profunda + moedas incandescentes distintas + folha em 3/4
    const ri = r - 2.6;
    elipsePreenchida(buf, px, py, ri, ri, (x, y, u, v, q) => {
      if (q > 0.72 && u + v < 0.25) return C.tinta;
      if (q > 0.78) return C.b0;
      const onda = Math.sin(u * 4 + pulso * 1.3) * 0.08 + Math.cos(v * 3.5 - pulso * 1.0) * 0.08;
      const calor = (u * 0.85) ** 2 + ((v - 0.15) * 0.9) ** 2 + onda;
      if (calor < 0.18) return C.b3;
      if (calor < 0.45) return C.b2;
      if (calor < 0.75) return C.b1;
      return C.b0;
    });
    const moedas = pulso % 2 === 0
      ? [[-4.2, 3.6], [1.8, 4.8], [4.0, -0.8], [-1.8, -2.0]]
      : [[-4.4, 2.8], [0.8, 5.0], [4.2, 0.2], [-0.8, -2.4]];
    for (const [mx, my] of moedas) {
      elipsePreenchida(buf, px + mx, py + my, 2.5, 1.9, C.b0);
      elipsePreenchida(buf, px + mx, py + my, 1.9, 1.4, (x, y, u, v) => (v < -0.1 ? C.w0 : C.b3));
    }

    const fx = px - r - 5.2;
    const fRx = 4.6, fRy = r - 0.8;
    elipsePreenchida(buf, fx + 2.5, py, fRx, fRy, (x, y, u, v) => (v > 0.55 ? C.f0 : u < 0 ? C.f1 : C.f2));
    elipsePreenchida(buf, fx, py, fRx - 0.4, fRy - 0.6, (x, y, u, v, q) => {
      if (q > 0.8) return C.g1;
      if (q > 0.68) return C.g0;
      return -u * 0.55 - v * 0.6 > 0.15 ? C.f2 : -u * 0.55 - v * 0.6 > -0.35 ? C.f1 : C.f0;
    });
    for (let k = 0; k < 6; k++) {
      const a = (k / 6) * Math.PI * 2 + 0.3;
      pxSet(buf, fx + Math.cos(a) * 2.4, py + Math.sin(a) * 7.6, C.f3);
    }
    linhaEspessa(buf, fx - 1.5, py, fx - 4.4, py, 1.1, C.g1);
    elipsePreenchida(buf, fx - 5.0, py, 1.6, 4.6, (x, y, u, v) => (v < -0.2 ? C.g3 : v < 0.4 ? C.g2 : C.g0));

    desenharDobradicas(true);
    return;
  }

  // FECHADA / NORMAL: folha circular de ferro + frestas em brasa quando carregando selo!
  const ri = r - 2.6;
  elipsePreenchida(buf, px, py, ri, ri, (x, y, u, v, q) => {
    if (q > 0.84) return brasaPorta >= 2 ? C.w0 : brasaPorta === 1 ? C.b2 : C.tinta;
    const luz = -u * 0.65 - v * 0.65;
    if (q > 0.66) return brasaPorta >= 2 ? C.b3 : brasaPorta === 1 ? C.b1 : (luz > 0.1 ? C.f2 : C.f0);
    return luz > 0.35 ? C.f2 : luz > -0.2 ? C.f1 : C.f0;
  });

  for (let k = 0; k < 8; k++) {
    const a = (k / 8) * Math.PI * 2;
    const rx = Math.round(px + Math.cos(a) * 7.8);
    const ry = Math.round(py + Math.sin(a) * 7.8);
    pxSet(buf, rx, ry, C.f3);
    pxSet(buf, rx + 1, ry, C.f3);
    pxSet(buf, rx, ry + 1, C.f0);
    pxSet(buf, rx + 1, ry + 1, C.f0);
  }

  const g = gira || 0;
  for (let k = 0; k < 4; k++) {
    const a = g + (k * Math.PI) / 2;
    const raioCor = brasaPorta >= 2 ? (k % 2 === 0 ? C.b3 : C.b2) : (k % 2 === 0 ? C.g2 : C.g1);
    linhaEspessa(buf, px, py, px + Math.cos(a) * 5.6, py + Math.sin(a) * 5.6, 1.05, raioCor);
    pxSet(buf, px + Math.cos(a) * 5.8, py + Math.sin(a) * 5.8, brasaPorta >= 2 ? C.w0 : C.g3);
    pxSet(buf, px + Math.cos(a) * 5.8 + 1, py + Math.sin(a) * 5.8, C.g3);
  }
  elipsePreenchida(buf, px, py, 5.1, 5.1, (x, y, u, v, q) => {
    if (q < 0.56 || q > 0.96) return 0;
    return brasaPorta >= 2 ? C.b3 : (-u - v > 0.1 ? C.g3 : C.g1);
  });
  elipsePreenchida(buf, px, py, 2.2, 2.2, (x, y, u, v) =>
    brasaPorta >= 2 ? C.w0 : (u + v < -0.2 ? C.w0 : u + v < 0.5 ? C.g3 : C.g0)
  );

  desenharDobradicas(false);
}

// Manto com dobras sinuosas da cauda, onda senoidal no planar e rim-light dourado em magia!
function desenharManto(buf, baseX, cx, ombroY, baixo, passo, pulso, queda = 0, o = {}) {
  const yStart = Math.round(ombroY);
  const flutua = o.flutua || 0; // sobe a barra do manto em 1-3px no planar sobre o tapete de cinzas
  const yEnd = Math.min(Y_BASE, Y_BASE + flutua);
  const alt = Math.max(12, yEnd - yStart);
  const ondaManto = o.ondaManto || 0;
  const ondaFase = o.ondaFase || 0;
  const rimLuz = o.rimLuz || 0;
  const caudaDir = o.caudaDir || 0; // arrasta cauda sinuosa para trás no planar

  for (let y = yStart; y <= yEnd; y++) {
    const t = (y - yStart) / alt;
    const abertura = queda === 2 ? 33 : queda === 1 ? 28 : 29.5;
    const wBase = 14.5 + (abertura - 14.5) * Math.pow(t, 1.32) + baixo * 0.14 * t;
    const cintura = queda ? 0 : Math.sin(t * Math.PI) * 1.8;
    const w = wBase - cintura;

    // Cauda sinuosa + onda senoidal de veludo flutuando
    const onda = ondaManto * Math.sin(t * 5.2 - ondaFase) * t * t;
    const cauda = caudaDir * Math.pow(t, 1.9);
    const m = cx(y) + Math.sin(t * 2.5) * passo * t + onda + cauda;
    const xL = Math.round(Math.max(4, m - w - (caudaDir < 0 ? Math.abs(caudaDir) * 0.45 * t : 0)));
    const xR = Math.round(Math.min(122, m + w));

    for (let x = xL; x <= xR; x++) {
      const u = (x - m) / Math.max(1, w);
      const freq = queda === 2 ? 5 : 4;
      const fase = u * Math.PI * freq + Math.sin(t * 2.8 - ondaFase * 0.7) * (0.28 + Math.abs(passo) * 0.08 + ondaManto * 0.06);
      const crista = Math.cos(fase);
      let lum = 0.56 - u * 0.34 + crista * 0.24 * (0.25 + 0.75 * t);
      if (t < 0.12) lum += 0.08;
      if (t > 0.88) lum -= 0.10;
      let cor = pick(lum, RAMPA.manto);

      // Estola dourada bordada (limpa em losangos, zero speckle)
      const estolaX = queda === 2 ? 0.48 : 0.42;
      const distE = Math.abs(Math.abs(u) - estolaX);
      if (distE < 0.095 && t > 0.12 && t < 0.83) {
        if (distE > 0.07) cor = C.g0;
        else if (distE < 0.032 && Math.floor((y + 2) / 5) % 2 === 0 && (y + 2) % 5 <= 2) cor = C.g3;
        else cor = u < 0 ? C.g2 : C.g1;
      }

      // Barra dourada inferior em perspectiva elíptica com onda viva no planar
      const curvaBarra = (1 - u * u) * 3.0 + (ondaManto > 0 ? Math.sin(u * 4.5 + ondaFase) * 1.1 : 0);
      const yBarra = yEnd - 8.5 + curvaBarra;
      if (y >= yBarra - 1 && y <= yBarra + 4.0) {
        if (y < yBarra) cor = C.g0;
        else if (y < yBarra + 1.2) cor = u < 0.25 ? C.g3 : C.g2;
        else if (y < yBarra + 3.0) {
          const bloco = Math.floor((x - m + 40) / 4) % 2 === 0;
          cor = bloco ? (u < 0.2 ? C.g2 : C.g1) : C.g0;
        } else cor = C.g0;
      }

      // Festões chamuscados elegantes + brasa viva embaixo
      if (y > yBarra + 4.0) {
        const festao = Math.sin((x - m) * 0.38 + pulso * 1.1 + ondaFase) * 1.45;
        const linhaBrasa = yEnd - 2.6 + festao * 0.6;
        if (queda === 2) {
          cor = y >= yEnd - 1 && Math.sin(x * 0.35) > 0.55 ? C.b0 : C.m0;
        } else if (y >= linhaBrasa) {
          cor = y >= yEnd - 0.9 ? (festao > 0.45 ? C.b3 : C.b2) : festao > 0 ? C.b1 : C.b0;
        } else {
          cor = C.m0;
        }
      }

      // Rim-light dourado/ígneo na frente direita do manto durante magia/detonação!
      if (rimLuz > 0 && x >= xR - (rimLuz === 2 ? 3 : 2)) {
        if (x >= xR - 1) cor = rimLuz === 2 ? C.w0 : C.b3;
        else if (x >= xR - 2) cor = rimLuz === 2 ? C.b3 : C.g2;
        else cor = C.g1;
      }
      // Reflexo quente inferior vindo da porta aberta em q19-20
      if (o.porta === 2 && t > 0.55 && Math.abs(u) < 0.32 && y <= yBarra - 2) {
        if (Math.abs(u) < 0.16 && t < 0.72) cor = C.b2;
        else cor = C.g1;
      }

      buf.px[y * L + x] = cor;
    }
  }
}

function desenharGolaEOmbreiras(buf, cxOmbro, ombroY, rimLuz = 0) {
  for (const lado of [-1, 1]) {
    const ox = cxOmbro + lado * 13.5;
    const oy = ombroY + 2.5;
    elipsePreenchida(buf, ox, oy, 8.2, 5.2, (x, y, u, v, q) => {
      if (q > 0.82) return rimLuz && lado === 1 && u > 0.35 ? C.b3 : C.g0;
      const luz = (rimLuz && lado === 1 ? 0.55 * u : -0.55 * u) - v * 0.72;
      if (Math.abs(v - 0.25) < 0.22 && q < 0.75) return C.m0;
      return luz > 0.45 ? C.w0 : luz > 0.2 ? C.g3 : luz > -0.2 ? C.g2 : luz > -0.55 ? C.g1 : C.g0;
    });
    pxSet(buf, ox - lado * 2, oy - 2, C.w0);
  }
  for (let a = 0.22; a <= Math.PI - 0.22; a += 0.04) {
    const gx = cxOmbro + Math.cos(a) * 14.5;
    const gy = ombroY + 1.5 + Math.sin(a) * 6.5;
    pxSet(buf, gx, gy - 1, C.g3);
    pxSet(buf, gx, gy, C.g2);
    pxSet(buf, gx, gy + 1, C.g0);
  }
}

function desenharCabeca(buf, hx, hy, olhos = 1, rimLuz = 0) {
  // Capuz fundo pontiagudo de veludo-cinza
  const capuzPrims = [
    P.ell(hx - 1.5, hy - 0.5, 11.4, 12.2, -0.06),
    P.cap(hx - 2.0, hy - 8.5, hx - 12.5, hy - 12.2, 6.2, 2.2),
    P.cap(hx - 12.5, hy - 12.2, hx - 16.0, hy - 8.0, 2.2, 1.0),
  ];
  P.solid(buf, capuzPrims, M_RGB.manto, {
    light: rimLuz ? [0.2, -0.65, 0.4] : [-0.62, -0.7, 0.4],
    ambient: 0.22,
    k: 0.9,
    shade: (x, y) => (x < hx - 5 && y > hy - 10 && y < hy - 5 ? 0.74 : 1),
  });

  // Friso dourado contínuo (2 px) na borda do capuz com rim-light na magia
  for (let a = -1.32; a <= 1.32; a += 0.04) {
    const bx = hx + 1.5 + Math.cos(a) * 9.0;
    const by = hy + 0.5 + Math.sin(a) * 10.2;
    const fc = rimLuz >= 2 && a > -0.7 && a < 0.8 ? C.w0 : rimLuz >= 1 && a > -0.4 ? C.g3 : a < -0.15 ? C.g2 : C.g1;
    pxSet(buf, bx, by, fc);
    pxSet(buf, bx + 1, by, fc);
  }

  // Cavidade funda #2a1b33
  elipsePreenchida(buf, hx + 2.0, hy + 1.0, 8.2, 9.5, C.tinta);

  // Máscara de moeda funerária refinada (relevo cunhado + entalhes cardeais no aro!)
  const mx = hx + 2.6, my = hy + 1.4;
  elipsePreenchida(buf, mx, my, 7.0, 8.4, (x, y, u, v, q) => {
    if (q > 0.78) {
      const ang = Math.atan2(v, u);
      const serrilha = Math.sin(ang * 8) > 0.55;
      if (serrilha && rimLuz) return C.w0;
      const luzAro = (rimLuz ? 0.5 * u : -0.6 * u) - 0.7 * v;
      return luzAro > 0.3 ? C.w0 : luzAro > -0.1 ? C.g3 : luzAro > -0.45 ? C.g2 : C.g0;
    }
    if (q > 0.65) return C.g0; // sulco limpo da moeda cunhada
    const luz = (rimLuz ? 0.45 * u : -0.5 * u) - v * 0.62;
    return luz > 0.52 ? C.w0 : luz > 0.25 ? C.g3 : luz > -0.18 ? C.g2 : luz > -0.58 ? C.g1 : C.g0;
  });

  // Marca de cunhagem sutil na testa (losango de tesoureira)
  pxSet(buf, mx + 0.5, my - 4.7, rimLuz ? C.w0 : C.g3);
  pxSet(buf, mx + 0.5, my - 3.7, C.g0);

  // Sobrancelhas severas limpas
  linhaEspessa(buf, mx - 4.0, my - 2.9, mx - 1.0, my - 1.9, 0.75, C.g0);
  linhaEspessa(buf, mx + 1.5, my - 1.9, mx + 4.3, my - 2.9, 0.75, C.g0);

  // Ponte nasal fina em relevo com especular
  for (let dy = -2; dy <= 2; dy++) {
    pxSet(buf, mx + 0.4, my + dy, dy === -1 ? C.w0 : C.g3);
    pxSet(buf, mx + 1.4, my + dy, C.g1);
  }
  pxSet(buf, mx + 0.4, my + 2.5, C.g2);

  // Boca reta solene
  linhaEspessa(buf, mx - 2.0, my + 4.6, mx + 2.6, my + 4.6, 0.6, C.g0);

  // Fendas dos olhos inclinadas em brasa
  for (const [ex, dyL, dyR] of [[mx - 2.6, -0.4, 0.2], [mx + 3.0, 0.2, -0.4]]) {
    for (let dx = -1; dx <= 1; dx++) {
      for (let dy = -1; dy <= 1; dy++) pxSet(buf, ex + dx, my - 0.3 + dy, C.tinta);
    }
    if (olhos > 0) {
      const cBr = olhos === 2 ? C.w0 : C.b3;
      const cL = olhos === 2 ? C.b3 : C.b1;
      pxSet(buf, ex - 0.5, my - 0.3 + dyL, cBr);
      pxSet(buf, ex + 0.5, my - 0.3 + dyR, C.w0);
      pxSet(buf, ex - 0.5, my + 0.6 + dyL, cL);
      pxSet(buf, ex + 0.5, my + 0.6 + dyR, cL);
    }
  }
}

// Tapete de cinzas e moedas levitando rente ao chão para o Planar Litúrgico (q4-9)
function desenharTapetePlanar(buf, fase, baseX) {
  // Base contínua de cinzas incandescentes assentada em y=100..103 (contorno em y=104 -> sola: 24!)
  for (let x = Math.max(10, Math.round(baseX - 40)); x <= Math.min(116, Math.round(baseX + 38)); x++) {
    const u = (x - baseX) / 39;
    if (Math.abs(u) > 1) continue;
    const onda = Math.sin((x * 0.24) + fase * 2.0);
    const espessura = (1 - u * u * 0.85) * (3.0 + onda * 0.7);
    if (espessura < 0.8) continue;
    const top = Math.round(Y_BASE - espessura + 1);
    for (let y = top; y <= Y_BASE; y++) {
      if (y === Y_BASE) {
        buf.px[y * L + x] = onda > 0.3 ? C.b2 : onda > -0.3 ? C.b1 : C.m0;
      } else if (y === Y_BASE - 1) {
        buf.px[y * L + x] = onda > 0.45 ? C.b3 : onda > -0.05 ? C.b2 : C.m1;
      } else {
        buf.px[y * L + x] = onda > 0.15 ? C.m3 : C.m2;
      }
    }
  }
  // 4 moedas douradas levitando claramente na frente da barra/laterais!
  for (let k = 0; k < 4; k++) {
    const t = ((fase / (Math.PI * 2)) + k / 4) % 1;
    const mx = baseX + 38 - t * 76;
    const my = Y_BASE - 2.6 - Math.sin(t * Math.PI) * 5.0;
    const rx = 2.2 + Math.abs(Math.cos(t * Math.PI * 2)) * 1.1;
    const ry = 1.7;
    if (mx >= 9 && mx <= 117) {
      desenharMoedaPeq(buf, mx, my, rx, ry, k % 2 === 0);
    }
  }
}

function desenharAnelSelo(buf, px, py, r, pulso) {
  const x0 = Math.max(4, Math.floor(px - r - 6));
  const x1 = Math.min(122, Math.ceil(px + r + 6));
  const y0 = Math.max(4, Math.floor(py - r - 6));
  const y1 = Math.min(Y_BASE, Math.ceil(py + r + 6));
  for (let y = y0; y <= y1; y++) {
    for (let x = x0; x <= x1; x++) {
      const d = Math.hypot(x - px, y - py);
      if (d < r + 0.4 || d > r + 2.8) continue;
      const a = Math.atan2(y - py, x - px) + pulso * 0.5;
      const onda = Math.sin(a * 4);
      if (onda < -0.55) continue;
      buf.px[y * L + x] = onda > 0.65 ? C.w0 : onda > 0.1 ? C.b3 : C.b1;
    }
  }
  for (let k = 0; k < 4; k++) {
    const a = (k * Math.PI) / 2 + pulso * 0.35;
    elipsePreenchida(buf, px + Math.cos(a) * (r + 2.2), py + Math.sin(a) * (r + 2.2), 1.9, 1.9, (x, y, u, v) =>
      u * u + v * v < 0.35 ? C.w0 : C.b2
    );
  }
}

function desenharCoroaChamas(buf, cx, cy, pulso) {
  const linguas = 9;
  for (let i = 0; i < linguas; i++) {
    const a = -Math.PI + (i / (linguas - 1)) * Math.PI * 1.4 - 0.65;
    const alt = 7 + ((i * 3 + pulso) % 3) * 2.2;
    const steps = Math.ceil(alt);
    for (let s = 0; s <= steps; s++) {
      const t = s / steps;
      const sway = Math.sin(t * 3 + i) * 1.2;
      const x = cx + Math.cos(a) * (7.2 + s * 0.85) + sway;
      const y = cy + Math.sin(a) * (5.6 + s * 0.5) - t * 2.0;
      const xx = Math.max(6, Math.min(120, Math.round(x)));
      const yy = Math.max(6, Math.min(Y_BASE - 2, Math.round(y)));
      const rad = Math.max(0.9, (1 - t * 0.7) * 2.5);
      elipsePreenchida(buf, xx, yy, rad, rad, t < 0.28 ? C.w0 : t < 0.55 ? C.b3 : t < 0.8 ? C.b2 : C.b1);
    }
  }
}

// Mandala/fechadura de moeda em chamas flutuando no ar (q11 e q12!)
function desenharMandalaAerea(buf, cx, cy, r, estado, rot = 0) {
  // estado: 1 = surgindo/encaixe (q11), 2 = girando/brasa máxima + clarão cruciforme (q12), 3 = estilhaçando (q13), 4 = dissipando (q15)
  if (estado === 4) {
    // resquícios suaves se apagando
    for (let k = 0; k < 4; k++) {
      const a = rot + (k * Math.PI) / 2;
      const rx = cx + Math.cos(a) * (r * 0.65);
      const ry = cy + Math.sin(a) * (r * 0.65);
      elipsePreenchida(buf, rx, ry, 1.5, 1.5, k % 2 === 0 ? C.b3 : C.g2);
    }
    desenharEstrelaCruz(buf, cx, cy, 3, C.g3, C.b2, C.b0);
    return;
  }

  if (estado === 3) {
    // Anéis partidos se abrindo com força
    for (let k = 0; k < 6; k++) {
      const a0 = rot + (k * Math.PI) / 3;
      const a1 = a0 + 0.52;
      for (let a = a0; a <= a1; a += 0.08) {
        const px = cx + Math.cos(a) * (r + 3.5);
        const py = cy + Math.sin(a) * (r + 3.5);
        elipsePreenchida(buf, px, py, 1.4, 1.4, k % 2 === 0 ? C.w0 : C.b3);
      }
    }
    return;
  }

  // Halo externo com entalhes de moeda rúnica
  const x0 = Math.max(4, Math.floor(cx - r - 5));
  const x1 = Math.min(122, Math.ceil(cx + r + 5));
  const y0 = Math.max(4, Math.floor(cy - r - 5));
  const y1 = Math.min(Y_BASE - 2, Math.ceil(cy + r + 5));
  for (let y = y0; y <= y1; y++) {
    for (let x = x0; x <= x1; x++) {
      const dx = x - cx, dy = y - cy;
      const d = Math.hypot(dx, dy);
      const a = Math.atan2(dy, dx) + rot;
      // Anel externo principal
      if (d >= r - 2.3 && d <= r + 0.6) {
        const entalhe = Math.sin(a * 8) > 0.35;
        if (estado === 2) buf.px[y * L + x] = entalhe ? C.w0 : d > r - 1.1 ? C.b3 : C.b1;
        else buf.px[y * L + x] = entalhe ? C.g3 : d > r - 1.1 ? C.b2 : C.b0;
      }
      // Anel interno fino
      else if (d >= r - 5.7 && d <= r - 4.3) {
        buf.px[y * L + x] = estado === 2 ? C.b3 : C.g2;
      }
      // Fundo ígneo translúcido (cluster limpo)
      else if (d < r - 5.7) {
        buf.px[y * L + x] = estado === 2 ? (d < 4.5 ? C.w0 : d < 6.8 ? C.b3 : C.b2) : (d < 5.2 ? C.b1 : C.b0);
      }
    }
  }

  // 4 ponteiros/cruzetas ornamentais girando no anel
  for (let k = 0; k < 4; k++) {
    const a = rot + (k * Math.PI) / 2;
    const xA = cx + Math.cos(a) * (r - 2.0), yA = cy + Math.sin(a) * (r - 2.0);
    const xB = cx + Math.cos(a) * (r + 3.2), yB = cy + Math.sin(a) * (r + 3.2);
    linhaEspessa(buf, xA, yA, xB, yB, 1.1, estado === 2 ? C.w0 : C.g3);
  }

  // Fechadura escura nítida no centro (encaixe físico da ponta da chave!)
  elipsePreenchida(buf, cx, cy - 1.4, 2.3, 2.3, estado === 2 ? C.b0 : C.tinta);
  for (let y = Math.round(cy); y <= Math.round(cy + 4.4); y++) {
    const half = 1.2 + (y - cy) * 0.25;
    for (let x = Math.round(cx - half); x <= Math.round(cx + half); x++) {
      pxSet(buf, x, y, estado === 2 ? C.b0 : C.tinta);
    }
  }

  // Q12: Clarão cruciforme gigante #fff6e0 + anel de 6 moedas douradas em órbita!
  if (estado === 2) {
    desenharEstrelaCruz(buf, cx, cy, 17, C.w0, C.b3, C.g2);
    // raios diagonais mais curtos
    for (let d = 2; d <= 10; d++) {
      const c = d <= 4 ? C.w0 : d <= 7 ? C.b3 : C.b2;
      pxSet(buf, cx + d, cy + d, c);
      pxSet(buf, cx - d, cy + d, c);
      pxSet(buf, cx + d, cy - d, c);
      pxSet(buf, cx - d, cy - d, c);
    }
    // 6 moedas orbitando o selo aéreo
    for (let k = 0; k < 6; k++) {
      const a = rot * 1.4 + (k * Math.PI * 2) / 6;
      const mx = Math.max(8, Math.min(118, cx + Math.cos(a) * (r + 7.2)));
      const my = Math.max(8, Math.min(Y_BASE - 8, cy + Math.sin(a) * (r + 7.2)));
      desenharMoedaPeq(buf, mx, my, 2.6, 2.0, k % 2 === 0);
    }
  }
}

// Q13: Jato/arco parabólico veloz e LISO de ouro derretido, fitas de fogo e moedas!
function desenharJatoOuroParabolico(buf, x0, y0) {
  // Calcula distância até a curva parabólica central para pintar faixas contínuas SEM efeito escama!
  const pts = [];
  for (let i = 0; i <= 48; i++) {
    const t = i / 48;
    const px = x0 + 28 * t + Math.sin(t * Math.PI) * 6.5;
    const py = y0 + 50 * t * t - 16 * Math.sin(t * Math.PI) * (1 - t * 0.55);
    const r = 3.2 + 5.8 * Math.sin(Math.pow(t, 0.72) * Math.PI * 0.92);
    pts.push([px, py, r, t]);
  }
  for (let y = 32; y <= Y_BASE; y++) {
    for (let x = Math.max(70, Math.floor(x0 - 8)); x <= 121; x++) {
      let bestD = 999, bestT = 0, bestR = 1;
      for (const [px, py, r, t] of pts) {
        const d = Math.hypot(x - px, y - py) / r;
        if (d < bestD) { bestD = d; bestT = t; bestR = r; }
      }
      if (bestD > 1.0) continue;
      // Fita lisa estratificada + leve turbulência de chama nas bordas
      const rib = Math.sin(bestT * 10 - bestD * 2.2) * 0.08;
      const v = bestD + rib;
      if (v < 0.28) buf.px[y * L + x] = C.w0;
      else if (v < 0.56) buf.px[y * L + x] = bestT > 0.2 ? C.b3 : C.g3;
      else if (v < 0.80) buf.px[y * L + x] = bestT > 0.4 ? C.b2 : C.g2;
      else buf.px[y * L + x] = C.b0;
    }
  }
  // Fita fina dourada externa (smear de velocidade)
  for (let i = 0; i <= 32; i++) {
    const t = i / 32;
    const px = x0 + 33 * t + Math.sin(t * Math.PI) * 9.5;
    const py = y0 - 8 + 56 * t * t - 14 * Math.sin(t * Math.PI) * (1 - t * 0.4);
    if (px <= 119 && py >= 30 && py <= Y_BASE - 4) {
      elipsePreenchida(buf, px, py, 1.3, 1.3, t > 0.5 ? C.b3 : C.g3);
    }
  }
  // Moedas douradas nítidas voando separadas ao longo do arco
  const moedas = [
    [x0 + 9, y0 - 11, 2.8, 2.1, false],
    [x0 + 25, y0 - 1, 3.0, 2.2, true],
    [x0 + 34, y0 + 20, 2.8, 2.1, true],
    [x0 + 8, y0 + 22, 2.6, 1.9, false],
    [x0 + 18, y0 + 38, 2.9, 2.2, true],
  ];
  for (const [mx, my, rx, ry, q] of moedas) {
    if (mx <= 119 && my <= Y_BASE - 3 && my >= 28) desenharMoedaPeq(buf, mx, my, rx, ry, q);
  }
  // Onda de impacto nascente no chão
  elipsePreenchida(buf, Math.min(110, x0 + 26), Y_BASE - 2, 11.5, 4.0, (x, y, u, v, q) =>
    q < 0.28 ? C.w0 : q < 0.65 ? C.b3 : C.b1
  );
  desenharEstrelaCruz(buf, Math.min(114, x0 + 26), Y_BASE - 10, 6, C.w0, C.b3, C.g2);
}

// Q14: Detonação da Moeda Colossal do Julgamento (~24x24 px) em brasa cravando no chão!
function desenharMoedaColossalImpacto(buf, cx, cy) {
  // 1) Gêiser orgânico assimétrico de fogo/ouro derretido e fumaça atrás da moeda
  const arcos = [
    { x0: cx - 10, y0: Y_BASE - 4, x1: cx - 19, y1: 60, c1: -8, r0: 6.2, r1: 1.8, fum: true },
    { x0: cx - 4, y0: Y_BASE - 6, x1: cx - 9, y1: 44, c1: -7, r0: 7.8, r1: 2.0, fum: true },
    { x0: cx + 1, y0: Y_BASE - 7, x1: cx + 4, y1: 31, c1: 5, r0: 9.8, r1: 2.1, fum: false },
    { x0: cx + 6, y0: Y_BASE - 6, x1: cx + 15, y1: 42, c1: 9, r0: 8.2, r1: 1.9, fum: true },
    { x0: cx + 10, y0: Y_BASE - 4, x1: cx + 21, y1: 64, c1: 7, r0: 6.4, r1: 1.7, fum: false },
  ];
  // Núcleo baixo flamejante unificando a explosão na base da moeda
  elipsePreenchida(buf, cx, Y_BASE - 10, 17.5, 13.0, (x, y, u, v, q) => {
    if (q > 0.85) return C.b0;
    if (q > 0.52) return C.b1;
    if (q > 0.25) return C.b2;
    return C.b3;
  });
  for (const camada of [0, 1, 2]) {
    for (const a of arcos) {
      const passos = 22;
      for (let i = 0; i <= passos; i++) {
        const t = i / passos;
        const px = a.x0 + (a.x1 - a.x0) * t + Math.sin(t * Math.PI * 1.15) * a.c1 * 0.55;
        const py = a.y0 + (a.y1 - a.y0) * t - Math.sin(t * Math.PI) * 4;
        const baseR = (a.r0 + (a.r1 - a.r0) * Math.pow(t, 0.85));
        const r = camada === 0 ? baseR : camada === 1 ? baseR * 0.72 : baseR * 0.42;
        if (r < 0.85 || px < 72 || px > 120 || py < 28 || py > Y_BASE) continue;
        let cor;
        if (camada === 0) cor = t > 0.74 && a.fum ? C.m1 : t > 0.48 ? C.b0 : C.b1;
        else if (camada === 1) cor = t > 0.68 ? C.b1 : t > 0.28 ? C.b2 : C.b3;
        else cor = t > 0.48 ? C.b3 : C.w0;
        elipsePreenchida(buf, px, py, r, r, cor);
      }
    }
  }

  // 2) Anel de choque raso e quente no chão
  elipsePreenchida(buf, cx, Y_BASE - 1.5, 23.0, 5.6, (x, y, u, v, q) => {
    if (q > 0.80) return C.b0;
    if (q > 0.50) return v < 0 ? C.b2 : C.b1;
    return q < 0.24 ? C.w0 : C.b3;
  });

  // 3) MOEDA COLOSSAL CUNHADA EM BRASA (~24x24 px!)
  const rM = 12.0;
  elipsePreenchida(buf, cx, cy, rM + 0.6, rM + 0.6, (x, y, u, v, q) => {
    if (q > 0.89) return C.g0;
    if (q > 0.71) {
      const a = Math.atan2(v, u);
      const dente = Math.sin(a * 12) > 0.25;
      const luz = -u * 0.55 - v * 0.65;
      if (dente && luz > 0) return C.w0;
      return luz > 0.35 ? C.g3 : luz > -0.15 ? C.g2 : C.g1;
    }
    if (q > 0.60) return C.b0;
    const luz = -u * 0.42 - v * 0.52;
    if (luz > 0.40) return C.g3;
    if (luz > -0.10) return C.g2;
    return C.g1;
  });

  // Cunhagem central: balança sagrada nítida
  linhaEspessa(buf, cx - 6.0, cy - 1.2, cx + 6.0, cy - 1.2, 0.75, C.g0);
  linhaEspessa(buf, cx, cy - 5.8, cx, cy + 5.2, 0.75, C.g0);
  elipsePreenchida(buf, cx - 5.2, cy + 2.0, 2.2, 1.4, C.g0);
  elipsePreenchida(buf, cx + 5.2, cy + 2.0, 2.2, 1.4, C.g0);

  // Fissura incandescente dramática rachando a moeda!
  linhaEspessa(buf, cx - 3.0, cy - 10.0, cx + 1.4, cy - 1.2, 1.2, C.w0);
  linhaEspessa(buf, cx + 1.4, cy - 1.2, cx - 2.0, cy + 9.2, 1.15, C.w0);
  pxSet(buf, cx + 2.5, cy - 2.5, C.b3);
  pxSet(buf, cx - 3.2, cy + 2.5, C.b3);

  // 4) Gêiser de moedas menores arremessadas em arco bem espaçadas
  const moedasGeyser = [
    [cx - 20, 62, 2.8, 2.1, false],
    [cx - 16, 44, 2.6, 2.0, true],
    [cx - 3, 33, 3.1, 2.3, true],
    [cx + 12, 37, 2.8, 2.1, false],
    [cx + 19, 53, 2.8, 2.1, true],
    [cx + 21, 70, 2.6, 1.9, false],
    [cx - 21, 88, 2.5, 1.8, true],
  ];
  for (const [mx, my, rx, ry, q] of moedasGeyser) {
    if (mx >= 72 && mx <= 120 && my >= 28) desenharMoedaPeq(buf, mx, my, rx, ry, q);
  }

  // 5) Centelhas em cruz douradas #fff6e0!
  desenharEstrelaCruz(buf, cx - 12, 33, 5, C.w0, C.b3, C.g2);
  desenharEstrelaCruz(buf, cx + 15, 31, 6, C.w0, C.b3, C.g2);
  desenharEstrelaCruz(buf, cx + 20, 62, 4, C.w0, C.g3, C.g2);
  desenharEstrelaCruz(buf, cx - 21, 52, 4, C.w0, C.b3, C.g2);
}

// ------------------------------------------------------------
// Montagem de um quadro completo (sub-camadas em profundidade)
// ------------------------------------------------------------
function desenharQuadro(o) {
  const frame = novoBuf();
  const X = X_BASE + (o.shiftX || 0);
  const baixo = o.baixo || 0;
  const inc = o.inclina || 0;
  const sobe = o.sobe || 0;
  const passo = o.passo || 0;
  const queda = o.queda || 0;
  const rimLuz = o.rimLuz || 0;
  const ombroY = Y_BASE - 56 + baixo + sobe;
  const cx = (y) => X + (inc * (Y_BASE - y)) / 56;
  const cxOmbro = cx(ombroY);

  const ombroE = [cxOmbro - 13.5, ombroY + 4.5];
  const ombroD = [cxOmbro + 13.5, ombroY + 4.5];
  const maoE = o.maoE ? [X + o.maoE[0], Y_BASE + o.maoE[1]] : [X - 31, Y_BASE - 44 + sobe];
  const maoD = o.maoD ? [X + o.maoD[0], Y_BASE + o.maoD[1]] : [X + 27, Y_BASE - 32 + sobe];

  // 0) Tapete de cinzas e moedas (no planar q4-9)
  const lTapete = novoBuf();
  if (o.planar) {
    desenharTapetePlanar(lTapete, o.ondaFase || 0, X);
  }

  // 1) Balança
  const lBalanca = novoBuf();
  if (queda === 2) {
    desenharBalanca(lBalanca, X - 32, Y_BASE - 2, { deitada: true });
  } else {
    desenharBalanca(lBalanca, maoE[0] - (o.balancaOffX ?? 2), maoE[1], {
      pende: o.pende || 0,
      swayOuro: o.swayOuro || 0,
      swayCinza: o.swayCinza || 0,
      dropCinza: o.dropCinza || 0,
      brilhoOuro: !!o.brilhoOuro,
    });
  }

  // 2) Manga esquerda + manopla
  const lMangaE = novoBuf();
  desenharManga(lMangaE, ombroE, maoE, o.dirCotE ?? 1, M_RGB.mantoEsc, 4.6, 5.7, queda === 0, 0);
  desenharManopla(lMangaE, maoE[0], maoE[1], -0.25, queda === 2);

  // 3) Manto
  const lManto = novoBuf();
  desenharManto(lManto, X, cx, ombroY, baixo, passo, o.pulso || 0, queda, o);

  // 4) Gola e ombreiras
  const lGola = novoBuf();
  desenharGolaEOmbreiras(lGola, cxOmbro, ombroY, rimLuz);

  // 5) Porta de cofre
  const lPorta = novoBuf();
  const px = Math.round(cx(ombroY + 23)) + 1;
  const py = queda === 2 ? Y_BASE - 16 : Math.round(ombroY + 23);
  desenharPortaCofre(lPorta, px, py, o.porta || 0, o.gira || 0, o.pulso || 0, o.brasaPorta || 0);

  // 6) Cabeça
  const lCabeca = novoBuf();
  const hx = Math.round(cx(ombroY - 10) + 1 + (o.cabeca?.[0] || 0));
  const hy = queda === 2 ? Y_BASE - 37 : Math.round(ombroY - 10 + (o.cabeca?.[1] || 0));
  desenharCabeca(lCabeca, hx, hy, o.olhos ?? 1, rimLuz);

  // 7) Chave monumental (pode flutuar livremente com chaveOff!)
  const lChave = novoBuf();
  const chavePos = o.chaveOff ? [maoD[0] + o.chaveOff[0], maoD[1] + o.chaveOff[1]] : [maoD[0], maoD[1]];
  let chaveInfo = { argola: [0, 0], ponta: [0, 0] };
  if (queda === 2) {
    chaveInfo = desenharChave(lChave, X + 28, Y_BASE - 8, 1.54, { brasa: false, escala: 0.84 });
  } else {
    chaveInfo = desenharChave(lChave, chavePos[0], chavePos[1], o.chave ?? 0.08, {
      brasa: !!o.fogo || !!o.brasaChave,
      escala: o.escalaChave ?? 0.90,
      giroEixo: !!o.giroEixo,
      seguraU: o.seguraU ?? 0,
    });
  }

  // 8) Manga direita + manopla
  const lMangaD = novoBuf();
  desenharManga(lMangaD, ombroD, maoD, o.dirCotD ?? 'baixo', M_RGB.manto, 4.7, 5.9, o.abaSinoD ?? (queda === 0), rimLuz);
  desenharManopla(lMangaD, maoD[0], maoD[1], o.chave ?? 0.08, !!o.maoDAberta || queda === 2);

  // 9) FX frente (mandala aérea, jato de ouro, moeda colossal, coroa de chamas, fumaça)
  const lFx = novoBuf();
  if (o.porta === 1 && !queda) {
    desenharAnelSelo(lFx, px, py, 13.5, o.pulso || 0);
  }
  if (o.porta === 2) {
    const off = o.pulso || 0;
    for (const [fx, fy, fc] of [[px - 2, py - 15 - off, C.b3], [px + 5, py - 13 - (off % 2), C.w0], [px + 8, py - 9, C.b1], [px - 6, py - 10, C.b2]]) {
      elipsePreenchida(lFx, fx, fy, 1.2, 1.2, fc);
    }
  }
  if (o.fogo) {
    desenharCoroaChamas(lFx, chaveInfo.argola[0], chaveInfo.argola[1], o.fogo);
  }
  if (o.mandala) {
    const [mcx, mcy, mr, mest, mrot] = o.mandala;
    desenharMandalaAerea(lFx, mcx, mcy, mr, mest, mrot);
  }
  if (o.jatoOuro) {
    desenharJatoOuroParabolico(lFx, o.jatoOuro[0], o.jatoOuro[1]);
  }
  if (o.moedaColossal) {
    desenharMoedaColossalImpacto(lFx, o.moedaColossal[0], o.moedaColossal[1]);
  }
  if (o.chaveFumega) {
    // Fios suaves de fumaça/cinza e fagulhas subindo da ARGOLA/topo da chave (q15)
    const [ax, ay] = chaveInfo.argola;
    elipsePreenchida(lFx, ax + 1, ay - 7, 2.2, 2.1, C.m2);
    elipsePreenchida(lFx, ax + 4, ay - 12, 2.7, 2.3, C.m3);
    elipsePreenchida(lFx, ax + 2, ay - 17, 1.8, 1.8, C.m2);
    desenharEstrelaCruz(lFx, ax + 5, ay - 8, 2, C.w0, C.b3, C.g2);
    // Restos incandescentes e moedas apagando no chão à frente
    elipsePreenchida(lFx, 98, Y_BASE - 1.5, 11.5, 2.4, (x, y, u, v, q) => (q < 0.35 ? C.b2 : q < 0.7 ? C.b0 : C.m0));
    desenharMoedaPeq(lFx, 94, Y_BASE - 2.6, 2.5, 1.6, false);
    desenharMoedaPeq(lFx, 104, Y_BASE - 2.1, 2.1, 1.4, true);
  }
  if (o.planar) {
    // Fagulha sutil dourada flutuando perto da chave em levitação
    const [ax, ay] = chaveInfo.argola;
    if (ax >= 8 && ax <= 118 && ay >= 10) {
      elipsePreenchida(lFx, ax + 5, ay - 3 - (o.pulso % 2), 1.2, 1.2, C.g3);
    }
  }
  if (o.danoFx) {
    for (const [sx, sy, sc] of [[px - 18, py - 13, C.w0], [px - 22, py - 6, C.b3], [px + 18, py - 14, C.b2]]) {
      elipsePreenchida(lFx, sx, sy, 1.6, 1.6, sc);
    }
  }

  // Composição em profundidade
  if (queda === 2) {
    compor(frame, lManto, true);
    compor(frame, lGola, true);
    compor(frame, lPorta, true);
    compor(frame, lCabeca, true);
    compor(frame, lBalanca, true);
    compor(frame, lChave, true);
    compor(frame, lMangaE, true);
    compor(frame, lMangaD, true);
  } else {
    compor(frame, lManto, true);
    if (o.planar) compor(frame, lTapete, true);
    if (!o.balancaFrente) {
      compor(frame, lMangaE, true);
      compor(frame, lBalanca, true);
    }
    compor(frame, lGola, true);
    compor(frame, lPorta, true);
    compor(frame, lCabeca, true);
    // Quando chave encaixa na mandala (q11/q12), mandala fica atrás da ponta da chave/mão!
    if (o.mandalaAtras) compor(frame, lFx, true);
    compor(frame, lChave, true);
    compor(frame, lMangaD, true);
    if (o.balancaFrente) {
      compor(frame, lMangaE, true);
      compor(frame, lBalanca, true);
    }
  }
  if (!o.mandalaAtras) compor(frame, lFx, true);

  limparSpeckles(frame);
  return frame;
}

// ------------------------------------------------------------
// Os 24 quadros (contrato web/covil.js)
// ------------------------------------------------------------
const quadrosSpec = [
  // 0-3 parado
  { pende: 0.0, sobe: 0, pulso: 0, chave: 0.06 },
  { pende: 1.1, swayOuro: 0.6, swayCinza: -0.6, sobe: -1, pulso: 1, chave: 0.03, maoD: [27, -33] },
  { pende: 0.4, swayOuro: 1.0, swayCinza: -1.0, sobe: -2, pulso: 2, chave: 0.01, maoD: [26, -34] },
  { pende: -1.0, swayOuro: -0.5, swayCinza: 0.5, sobe: -1, pulso: 3, chave: 0.09, maoD: [28, -32] },

  // 4-9 PLANAR LITURGICO sobre tapete de cinzas & oscilação fora de fase da balança
  ...[0, 1, 2, 3, 4, 5].map((i) => {
    const f = (i / 6) * Math.PI * 2;
    return {
      planar: true,
      ondaManto: 3.0,
      ondaFase: f,
      caudaDir: -6.0,
      flutua: -2 - (Math.sin(f) > 0.25 ? 1 : 0),
      sobe: Math.round(-2 - Math.sin(f) * 1.6),
      inclina: 3.8 + Math.cos(f) * 1.2,
      passo: Math.sin(f) * 2.4,
      pende: Math.sin(f) * 3.0,
      swayOuro: Math.sin(f - 0.8) * 3.0,
      swayCinza: Math.sin(f + 1.2) * 3.2,
      pulso: i % 4,
      maoE: [-32 + Math.cos(f) * 1.8, -46 + Math.round(-2 - Math.sin(f) * 1.6)],
      maoD: [26 + Math.sin(f) * 1.8, -35 + Math.round(-2 + Math.cos(f) * 1.6)],
      maoDAberta: true,
      chaveOff: [5 + Math.cos(f) * 2.0, -5 + Math.sin(f + 1.5) * 3.0],
      chave: 0.14 + Math.sin(f + 0.9) * 0.16,
      brasaChave: i % 3 === 1,
    };
  }),

  // 10-15 SENTENCA DA TESOUREIRA: Destrancar Selo Ígneo no Ar & Moeda Colossal em Brasa!
  // q10 Recolhe: ergue a balança à esquerda (rosto 100% livre!), prato de cinzas despencando pesado e prato de ouro subindo em cruzes!
  {
    shiftX: -2,
    inclina: -2.0,
    sobe: -1,
    maoE: [-28, -56],
    dirCotE: 'baixo',
    pende: 6.0,
    dropCinza: 6,
    swayOuro: -1.5,
    swayCinza: 1.5,
    brilhoOuro: true,
    balancaFrente: true,
    balancaOffX: 2,
    maoD: [27, -38],
    chave: -0.35,
    escalaChave: 0.86,
    cabeca: [0, -1],
    olhos: 2,
    pulso: 1,
  },
  // q11 Carrega: estende chave horizontalmente segurando logo abaixo da argola -> ponta entra na fechadura da mandala!
  {
    shiftX: -12,
    inclina: 2.5,
    maoE: [-30, -46],
    pende: 2.4,
    swayOuro: -1.0,
    swayCinza: 1.2,
    maoD: [20, -49],
    chave: -1.57,
    seguraU: 15, // mão segura o colo da chave; ponta se estende até x=106 dentro da mandala (98,54)!
    escalaChave: 0.86,
    abaSinoD: false,
    brasaChave: true,
    brasaPorta: 1,
    mandala: [98, 54, 12.2, 1, 0.0],
    mandalaAtras: true,
    rimLuz: 1,
    olhos: 2,
    pulso: 2,
  },
  // q12 Aviso/Segura: gira chave 90° no eixo dentro da mandala -> clarão cruciforme #fff6e0 + 6 moedas em órbita!
  {
    shiftX: -12,
    inclina: 3.0,
    sobe: -1,
    maoE: [-30, -48],
    pende: -1.2,
    swayOuro: 1.2,
    swayCinza: -1.5,
    maoD: [21, -49],
    chave: -1.57,
    seguraU: 15,
    giroEixo: true,
    escalaChave: 0.86,
    abaSinoD: false,
    brasaChave: true,
    brasaPorta: 2,
    porta: 1,
    mandala: [98, 54, 12.8, 2, 0.78],
    mandalaAtras: true,
    rimLuz: 2,
    olhos: 2,
    pulso: 3,
  },
  // q13 Golpe/Smear: selo aéreo se rompe em jato/arco parabólico liso e veloz de ouro derretido e moedas!
  {
    shiftX: -14,
    inclina: 5.5,
    sobe: 1,
    maoE: [-32, -44],
    pende: 3.0,
    swayOuro: -2.2,
    swayCinza: 2.5,
    maoD: [19, -46],
    chave: -1.35,
    seguraU: 15,
    escalaChave: 0.84,
    abaSinoD: false,
    brasaChave: true,
    brasaPorta: 2,
    mandala: [96, 52, 13.0, 3, 0.45],
    jatoOuro: [84, 50],
    rimLuz: 2,
    olhos: 2,
    pulso: 1,
  },
  // q14 Impacto: detonação da Moeda Colossal do Julgamento (~24x24 px) em brasa cravando no chão!
  {
    shiftX: -14,
    inclina: 7.0,
    sobe: 2,
    maoE: [-31, -42],
    pende: 3.8,
    swayOuro: -2.8,
    swayCinza: 3.2,
    maoD: [21, -42],
    chave: -1.05,
    seguraU: 15,
    escalaChave: 0.84,
    abaSinoD: false,
    brasaChave: true,
    brasaPorta: 1,
    moedaColossal: [97, 85],
    rimLuz: 2,
    olhos: 2,
    pulso: 2,
  },
  // q15 Volta: puxa chave fumegante de volta à vertical, selo se apaga ao lado, balança equilibra
  {
    shiftX: -6,
    inclina: 2.0,
    sobe: 1,
    maoE: [-30, -44],
    pende: 0.6,
    swayOuro: 0.8,
    swayCinza: -0.6,
    maoD: [28, -36],
    chave: 0.08,
    escalaChave: 0.88,
    mandala: [104, 52, 9.0, 4, 1.1],
    chaveFumega: true,
    olhos: 1,
    pulso: 3,
  },

  // 16 dano
  { inclina: -7.0, sobe: 1, maoE: [-34, -48], maoD: [24, -38], chave: -0.24, cabeca: [-3, -1], pende: -3.6, swayOuro: -2.6, swayCinza: 2.4, olhos: 2, danoFx: true, pulso: 2 },

  // 17-18 fechada (contrato web/covil.js)
  { baixo: 6, porta: 1, gira: 0.35, maoE: [-31, -50], maoD: [25, -32], chave: 0.02, pende: 2.6, swayOuro: 1.5, swayCinza: -1.2, olhos: 0, pulso: 1 },
  { baixo: 6, porta: 1, gira: 1.15, maoE: [-31, -50], maoD: [25, -32], chave: 0.02, pende: -2.6, swayOuro: -1.5, swayCinza: 1.2, olhos: 0, pulso: 2 },

  // 19-20 aberta (contrato web/covil.js)
  { inclina: -3.5, porta: 2, maoE: [-34, -46], maoD: [34, -39], chave: 0.42, cabeca: [-1, -1], pende: -2.6, swayOuro: -1.4, swayCinza: 1.8, olhos: 2, pulso: 1 },
  { inclina: -2.5, porta: 2, maoE: [-34, -45], maoD: [34, -38], chave: 0.36, cabeca: [-1, 0], pende: 2.6, swayOuro: 1.4, swayCinza: -1.8, olhos: 2, pulso: 2 },

  // 21 ergue a chave em chamas (topo seguro em y>=4!)
  { sobe: -2, inclina: -2.0, maoD: [29, -50], chave: 0.04, escalaChave: 0.84, fogo: 1, olhos: 2, pende: 1.8, pulso: 2, porta: 1, brasaPorta: 1, rimLuz: 1 },

  // 22-23 queda física real (tudo apoiado dentro de y<=104 e x<=123!)
  { queda: 1, baixo: 17, inclina: 4.0, maoE: [-32, -30], maoD: [24, -17], chave: 1.38, pende: 3.8, cabeca: [2, 2], porta: 1, pulso: 1, escalaChave: 0.82 },
  { queda: 2, baixo: 32, inclina: 6.5, maoE: [-24, -8], maoD: [22, -8], cabeca: [3, 2], olhos: 0, porta: 0, pulso: 3 },
];

const nomes = [
  ...Array(4).fill('parado'),
  ...Array(6).fill('planar'),
  ...Array(6).fill('sentenca'),
  'dano',
  'fechada',
  'fechada',
  'aberta',
  'aberta',
  'chave',
  'queda',
  'queda',
];

const frames = quadrosSpec.map((spec) => desenharQuadro(spec));

// ------------------------------------------------------------
// Auto-checagem de invariantes Forja
// ------------------------------------------------------------
function lum(c) {
  const [r, g, b] = P.unpack(c);
  return 0.299 * r + 0.587 * g + 0.114 * b;
}
const LUM_TINTA = lum(C.tinta);
const proibidas = new Set([0x231b30, 0x000000, 0xffffff, 0x7fe0c0, 0x7fe3c4]);
let partialAlpha = 0, darkerThanTinta = 0, hasProibida = 0, nonTintaEdge = 0;
const clips = [], cores = new Set(), hashes = new Map(), dups = [];
let interior = 0, speckle = 0;
let solasRuins = [];

frames.forEach((f, idx) => {
  let x0 = L, y0 = L, x1 = -1, y1 = -1;
  const hParts = [];
  for (let y = 0; y < L; y++) {
    for (let x = 0; x < L; x++) {
      const i = y * L + x;
      const c = f.px[i];
      const a = c >>> 24;
      if (a > 0 && a < 255) partialAlpha++;
      if (!a) { hParts.push('0'); continue; }
      hParts.push(c.toString(16));
      if (x < x0) x0 = x;
      if (x > x1) x1 = x;
      if (y < y0) y0 = y;
      if (y > y1) y1 = y;
      const [r, g, b] = P.unpack(c);
      const hex24 = (r << 16) | (g << 8) | b;
      cores.add('#' + hex24.toString(16).padStart(6, '0'));
      if (proibidas.has(hex24)) hasProibida++;
      if (lum(c) < LUM_TINTA - 0.01) darkerThanTinta++;

      const adjTransp =
        x === 0 || !(f.px[i - 1] >>> 24) ||
        x === L - 1 || !(f.px[i + 1] >>> 24) ||
        y === 0 || !(f.px[i - L] >>> 24) ||
        y === L - 1 || !(f.px[i + L] >>> 24);
      if (adjTransp) {
        if (c !== C.tinta) nonTintaEdge++;
      } else {
        interior++;
        if (f.px[i - 1] !== c && f.px[i + 1] !== c && f.px[i - L] !== c && f.px[i + L] !== c) speckle++;
      }
    }
  }
  if (x0 <= 2 || y0 <= 2 || x1 >= L - 3 || y1 >= L - 3) {
    clips.push(`q${idx}(${x0},${y0})-(${x1},${y1})`);
  }
  if (y1 !== Y_SOLA) solasRuins.push(`q${idx}:yMax=${y1}`);
  const sig = hParts.join('');
  if (hashes.has(sig)) dups.push([hashes.get(sig), idx]);
  else hashes.set(sig, idx);
  if ([0, 4, 5, 8, 10, 11, 12, 13, 14, 15, 17, 19, 21, 23].includes(idx)) {
    console.log(`q${String(idx).padStart(2, '0')}_${nomes[idx]}: bbox=(${x0},${y0})..(${x1},${y1}) w=${x1 - x0 + 1} h=${y1 - y0 + 1} yMax=${y1} sola=${L - y1}`);
  }
});

const sp4Pct = ((speckle / Math.max(1, interior)) * 100).toFixed(2);
console.log('--- INVARIANTES ---');
console.log(`cores=${cores.size} ${[...cores].sort().join(' ')}`);
console.log(`partial_alpha=${partialAlpha} darker_than_tinta=${darkerThanTinta} proibidas=${hasProibida} non_tinta_edge=${nonTintaEdge}`);
console.log(`edge_clips=${JSON.stringify(clips)} exact_dups=${JSON.stringify(dups)} sola_err=${JSON.stringify(solasRuins)}`);
console.log(`speckle_4=${speckle}/${interior} (${sp4Pct}%)`);

// ------------------------------------------------------------
// Exporta arte/cofre + web/arte
// ------------------------------------------------------------
const grade = P.pack(frames, { cols: 6 });
fs.writeFileSync(path.join(__dirname, 'contadora.png'), P.png(grade));

const linha = P.pack(frames, { cols: 24 });
fs.writeFileSync(path.join(RAIZ, 'web/arte/contadora_cinzas.png'), P.png(linha));

const previaIndices = [0, 5, 12, 14, 17, 19, 21, 23];
const previa = new P.Buf(L * 4, L * 2);
previa.clear(hexRgb('#160d1c'));
previaIndices.forEach((n, k) => previa.sprite(frames[n], (k % 4) * L, Math.floor(k / 4) * L));
fs.writeFileSync(path.join(__dirname, 'contadora-previa.png'), P.png(previa.scaled(3)));

const gifBuf = P.gif(frames.map((fr) => {
  const b = novoBuf();
  b.clear(hexRgb('#160d1c'));
  b.sprite(fr, 0, 0);
  return b;
}), { delay: 180, scale: 2, loop: 0 });
fs.writeFileSync(path.join(__dirname, 'contadora.gif'), gifBuf);

// ------------------------------------------------------------
// Artefatos de validação no brain dir (vitrine 3x + GIFs palco 420x440)
// ------------------------------------------------------------
fs.mkdirSync(BRAIN_DIR, { recursive: true });

const BG = hexRgb('#160d1c');
const HUD_BG = hexRgb('#22142b');
const HUD_LINHA = hexRgb('#4c385a');
const CHAO_LINHA = hexRgb('#3a2748');
const TXT_OURO = hexRgb('#ffe08a');
const TXT_BRANCO = hexRgb('#fff6e0');
const TXT_LENTO = hexRgb('#ff8a3c');
const TXT_SUB = hexRgb('#aba0bd');

// 1) Vitrine 3x: Linha 1 = TODOS 6 quadros do ataque (Q10->Q15),
//    Linha 2 = Q0, Q5, Q8, Q17, Q19, Q21, Q23 + escala 1x real!
const S = 3;
const CELL = L * S; // 384
const PAD = 16;
const LBL_H = 30;
const cols1 = 6;
const vitW = cols1 * CELL + (cols1 + 1) * PAD;
const vitH = 2 * (CELL + LBL_H) + 3 * PAD + 56;
const vitrine = new P.Buf(vitW, vitH);
vitrine.clear(BG);

// Cabeçalho
P.text(vitrine, PAD, 14, 'CONTADORA DE CINZAS V2 - ATAQUE EXCLUSIVO (Q10 A Q15)', TXT_OURO, 3);
P.text(vitrine, PAD, 38, 'SENTENCA DA TESOUREIRA: DESTRANCAR SELO AEREO E MOEDA COLOSSAL EM BRASA', TXT_SUB, 2);

const offY1 = 56 + PAD;
const atkSpecs = [
  [10, 'Q10 RECOLHE'],
  [11, 'Q11 ENCAIXA SELO'],
  [12, 'Q12 GIRA 90 + ORBITA'],
  [13, 'Q13 JATO PARABOLICO'],
  [14, 'Q14 MOEDA COLOSSAL'],
  [15, 'Q15 FUMEGA / VOLTA'],
];
atkSpecs.forEach(([idx, lbl], k) => {
  const ox = PAD + k * (CELL + PAD);
  vitrine.rect(ox, offY1 + LBL_H + Y_SOLA * S, ox + CELL, offY1 + LBL_H + Y_SOLA * S + 2, P.col(CHAO_LINHA));
  vitrine.sprite(frames[idx].scaled(S), ox, offY1 + LBL_H);
  P.text(vitrine, ox + 6, offY1 + 8, lbl, idx === 12 || idx === 14 ? TXT_LENTO : TXT_OURO, 2);
});

const offY2 = offY1 + CELL + LBL_H + PAD;
const subSpecs = [
  [0, 'Q0 PARADO'],
  [5, 'Q5 PLANAR'],
  [8, 'Q8 PLANAR'],
  [17, 'Q17 FECHADA'],
  [19, 'Q19 ABERTA'],
  [21, 'Q21 CHAVE'],
  [23, 'Q23 QUEDA'],
];
const cell2W = Math.floor((vitW - PAD * 8 - 276) / 7);
subSpecs.forEach(([idx, lbl], k) => {
  const ox = PAD + k * (cell2W + PAD);
  const sc = 2; // 256x256
  const dy = offY2 + LBL_H + 64;
  vitrine.rect(ox, dy + Y_SOLA * sc, ox + L * sc, dy + Y_SOLA * sc + 2, P.col(CHAO_LINHA));
  vitrine.sprite(frames[idx].scaled(sc), ox, dy);
  P.text(vitrine, ox + 4, offY2 + 8, lbl, TXT_OURO, 2);
});

// Bloco escala 1x real à direita da linha 2
const x1x = PAD + 7 * (cell2W + PAD);
vitrine.rect(x1x, offY2 + LBL_H + 54, x1x + 266, offY2 + LBL_H + 54 + 168, P.col(HUD_BG));
P.text(vitrine, x1x + 12, offY2 + 8, 'ESCALA 1X REAL', TXT_BRANCO, 2);
vitrine.sprite(frames[0], x1x + 4, offY2 + LBL_H + 74);
vitrine.sprite(frames[14], x1x + 132, offY2 + LBL_H + 74);
P.text(vitrine, x1x + 48, offY2 + LBL_H + 204, 'Q0', TXT_SUB, 2);
P.text(vitrine, x1x + 174, offY2 + LBL_H + 204, 'Q14', TXT_LENTO, 2);

fs.writeFileSync(path.join(BRAIN_DIR, 'contadora_vitrine.png'), P.png(vitrine));

// Helper de palco 420x440 para GIFs com HUD topo + linha de chão sutil + sprite 3x (384x384)
const STAGE_W = 420;
const STAGE_H = 440;
const SPRITE_X = Math.floor((STAGE_W - 128 * 3) / 2); // 18
const SPRITE_Y = STAGE_H - 128 * 3 - 4; // 52
function montarPalco(idx, titulo, subtitulo, corTitulo = TXT_OURO) {
  const b = new P.Buf(STAGE_W, STAGE_H);
  b.clear(BG);
  // Barra HUD topo
  b.rect(0, 0, STAGE_W, 48, P.col(HUD_BG));
  b.rect(0, 48, STAGE_W, 50, P.col(HUD_LINHA));
  P.text(b, 12, 10, titulo, corTitulo, 2);
  P.text(b, 12, 28, subtitulo, TXT_SUB, 2);
  // Linha de chão sutil em y=104*3
  const chaoY = SPRITE_Y + Y_SOLA * 3;
  b.rect(18, chaoY, STAGE_W - 18, chaoY + 2, P.col(CHAO_LINHA));
  b.sprite(frames[idx].scaled(3), SPRITE_X, SPRITE_Y);
  return b;
}

// 2) contadora_ataque.gif (~7.4s >= 4500ms)
const atkSeq = [
  [0, 300, 'PARADO', 'Q00 - GUARDA', TXT_OURO],
  [1, 300, 'PARADO', 'Q01 - GUARDA', TXT_OURO],
  [10, 340, 'SENTENCA TESOUREIRA', 'Q10 - RECOLHE BALANCA', TXT_OURO],
  [11, 340, 'SENTENCA TESOUREIRA', 'Q11 - ENCAIXA SELO AEREO', TXT_OURO],
  [12, 650, 'SENTENCA TESOUREIRA', 'Q12 - GIRA 90 + ORBITA', TXT_BRANCO],
  [13, 180, 'SENTENCA TESOUREIRA', 'Q13 - JATO PARABOLICO', TXT_BRANCO],
  [14, 620, 'SENTENCA TESOUREIRA', 'Q14 - MOEDA COLOSSAL', TXT_BRANCO],
  [15, 420, 'SENTENCA TESOUREIRA', 'Q15 - CHAVE FUMEGANTE', TXT_OURO],
  [10, 520, 'CAMERA LENTA 0.5X', 'Q10 - RECOLHE BALANCA', TXT_LENTO],
  [11, 520, 'CAMERA LENTA 0.5X', 'Q11 - ENCAIXA SELO AEREO', TXT_LENTO],
  [12, 800, 'CAMERA LENTA 0.5X', 'Q12 - GIRA 90 + ORBITA', TXT_LENTO],
  [13, 420, 'CAMERA LENTA 0.5X', 'Q13 - JATO PARABOLICO', TXT_LENTO],
  [14, 800, 'CAMERA LENTA 0.5X', 'Q14 - MOEDA COLOSSAL', TXT_LENTO],
  [15, 560, 'CAMERA LENTA 0.5X', 'Q15 - CHAVE FUMEGANTE', TXT_LENTO],
  [0, 300, 'PARADO', 'Q00 - RETORNO', TXT_OURO],
  [1, 300, 'PARADO', 'Q01 - RETORNO', TXT_OURO],
];
const atkFrames = atkSeq.map(([idx, , t, s, c]) => montarPalco(idx, t, s, c));
const atkDelays = atkSeq.map(([, d]) => d);
const atkTotal = atkDelays.reduce((a, b) => a + b, 0);
fs.writeFileSync(path.join(BRAIN_DIR, 'contadora_ataque.gif'), P.gif(atkFrames, { delay: atkDelays, scale: 1, loop: 0 }));

// 3) contadora_anim.gif (~13.8s >= 9500ms)
const animSeq = [
  // 1. PARADO (280ms/q)
  ...[0, 1, 2, 3, 0, 1, 2, 3].map((i) => [i, 280, '1. PARADO', `Q${String(i).padStart(2, '0')} - RESPIRACAO`, TXT_OURO]),
  // 2. PLANAR LITURGICO (180ms/q x 2 ciclos)
  ...[4, 5, 6, 7, 8, 9, 4, 5, 6, 7, 8, 9].map((i) => [i, 180, '2. PLANAR LITURGICO', `Q${String(i).padStart(2, '0')} - TAPETE DE CINZAS`, TXT_OURO]),
  // 3. SENTENCA TESOUREIRA (holds 620ms em q12/q14)
  [10, 360, '3. SENTENCA TESOUREIRA', 'Q10 - BALANCA DESPENCA', TXT_BRANCO],
  [11, 360, '3. SENTENCA TESOUREIRA', 'Q11 - ENCAIXA SELO AEREO', TXT_BRANCO],
  [12, 620, '3. SENTENCA TESOUREIRA', 'Q12 - GIRA 90 + ORBITA', TXT_BRANCO],
  [13, 200, '3. SENTENCA TESOUREIRA', 'Q13 - JATO PARABOLICO', TXT_BRANCO],
  [14, 620, '3. SENTENCA TESOUREIRA', 'Q14 - MOEDA COLOSSAL', TXT_BRANCO],
  [15, 420, '3. SENTENCA TESOUREIRA', 'Q15 - CHAVE FUMEGANTE', TXT_BRANCO],
  // replay rápido de apoio
  [10, 420, '3. SENTENCA (REPLAY)', 'Q10 - BALANCA DESPENCA', TXT_LENTO],
  [11, 420, '3. SENTENCA (REPLAY)', 'Q11 - ENCAIXA SELO AEREO', TXT_LENTO],
  [12, 620, '3. SENTENCA (REPLAY)', 'Q12 - GIRA 90 + ORBITA', TXT_LENTO],
  [13, 240, '3. SENTENCA (REPLAY)', 'Q13 - JATO PARABOLICO', TXT_LENTO],
  [14, 620, '3. SENTENCA (REPLAY)', 'Q14 - MOEDA COLOSSAL', TXT_LENTO],
  [15, 420, '3. SENTENCA (REPLAY)', 'Q15 - CHAVE FUMEGANTE', TXT_LENTO],
  // 4. COFRE/CHAVE (500ms/q)
  [17, 500, '4. COFRE / CHAVE', 'Q17 - PORTA FECHADA', TXT_OURO],
  [18, 500, '4. COFRE / CHAVE', 'Q18 - TRAVA SELO', TXT_OURO],
  [19, 500, '4. COFRE / CHAVE', 'Q19 - FORNALHA ABERTA', TXT_BRANCO],
  [20, 500, '4. COFRE / CHAVE', 'Q20 - OURO INCANDESCENTE', TXT_BRANCO],
  [21, 500, '4. COFRE / CHAVE', 'Q21 - ERGUE A CHAVE', TXT_LENTO],
  // 5. DANO E QUEDA (hold 950ms em q23)
  [16, 400, '5. DANO E QUEDA', 'Q16 - IMPACTO', TXT_LENTO],
  [22, 480, '5. DANO E QUEDA', 'Q22 - TOMBA', TXT_SUB],
  [23, 950, '5. DANO E QUEDA', 'Q23 - QUEDA FINAL', TXT_SUB],
];
const animFrames = animSeq.map(([idx, , t, s, c]) => montarPalco(idx, t, s, c));
const animDelays = animSeq.map(([, d]) => d);
const animTotal = animDelays.reduce((a, b) => a + b, 0);
fs.writeFileSync(path.join(BRAIN_DIR, 'contadora_anim.gif'), P.gif(animFrames, { delay: animDelays, scale: 1, loop: 0 }));

console.log(`Salvo: grade ${grade.w}x${grade.h}, linha ${linha.w}x${linha.h}, gif ${gifBuf.length}B`);
console.log(`Brain dir: vitrine ${vitW}x${vitH}, atk=${atkTotal}ms, anim=${animTotal}ms`);
