import fs from "node:fs";
import path from "node:path";
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const P = require("/home/gabedsam01/meus_projetos/vale-dos-ecos/.agents/plugins/vale-gamedev/skills/codixel/core/pixel.js");

const W = 128;
const H = 128;
const FRAMES = 17;
const Y_SOLA = 104; // contorno inferior pousa exatamente em y=104 (sola: 24 -> 128 - 104 = 24)
const Y_FOOT = 103; // sola interna (outline fecha em y=104)

const BRAIN_DIR = "/home/gabedsam01/.gemini/antigravity/brain/da160afe-a720-4ed8-a754-4bfa276c751a";
const SCRATCH_DIR = "/home/gabedsam01/.gemini/antigravity/brain/b11084b4-0801-4ea8-a21a-6ca9f4ceb7be/scratch";
const ANTES_PATH = path.join(SCRATCH_DIR, "antes_lobo_alfa.png");
const OUT_SHEET = path.join(SCRATCH_DIR, "lobo_alfa_candidato.png");
const OUT_VITRINE = path.join(BRAIN_DIR, "lobo_alfa_vitrine.png");
const OUT_ATK_GIF = path.join(BRAIN_DIR, "lobo_alfa_ataque.gif");
const OUT_ANIM_GIF = path.join(BRAIN_DIR, "lobo_alfa_anim.gif");

const hex = (s) => {
  const n = parseInt(s.slice(1), 16);
  return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
};

// Paleta estrita Lobo Alfa (26 cores, zero #000000, zero #ffffff, zero #7fe0c0/#7fe3c4, todas > luma #2a1b33 = 31.9)
const C = {
  tinta: P.col(hex("#2a1b33")),   // contorno universal & vincos internos (L=31.9)
  // Pelagem roxo-carvão sombria (fundo + corpo)
  f0: P.col(hex("#322942")),      // sombra pernas/cauda fundo (L=44.6)
  f1: P.col(hex("#39344f")),      // pelagem escura (L=54.5)
  f2: P.col(hex("#474160")),      // sombra média (L=67.7)
  f3: P.col(hex("#565072")),      // pelagem base (L=82.2)
  f4: P.col(hex("#6a6285")),      // meio-tom iluminado (L=101.2)
  f5: P.col(hex("#7d7494")),      // luz pelagem corpo (L=119.5)
  // Juba grisalha espessa & ponta da cauda
  m0: P.col(hex("#8d86a3")),      // sombra juba (L=137.0)
  m1: P.col(hex("#b2abc4")),      // meio juba (L=174.1)
  m2: P.col(hex("#d7d2e2")),      // topo juba (L=212.5)
  // Cicatriz pálida marcante no focinho/olho
  sc0: P.col(hex("#c79f87")),     // borda cicatriz (L=164.6)
  sc1: P.col(hex("#d9b59e")),     // cicatriz meio (L=186.6)
  sc2: P.col(hex("#e8c9b4")),     // cicatriz clara (L=206.5)
  // Boca / gengiva / interior orelha
  mw0: P.col(hex("#5c3549")),     // interior boca escuro (L=62.1)
  mw1: P.col(hex("#8a4152")),     // gengiva / orelha interna (L=81.7)
  mw2: P.col(hex("#c46268")),     // língua (L=119.0)
  // Presas e garras marfim
  iv0: P.col(hex("#c8b8a0")),     // sombra presa/garra (L=185.7)
  iv1: P.col(hex("#e8dcc4")),     // marfim (L=221.3)
  hot: P.col(hex("#fff6e0")),     // branco quente (núcleo olho, glint, garras, flash) (L=246.4)
  // Fúria âmbar-laranja (olhos, anéis sônicos, rasgos de garras)
  am0: P.col(hex("#c44729")),     // brasa profunda (L=95.3)
  am1: P.col(hex("#ff6a2c")),     // laranja vivo (L=133.5)
  am2: P.col(hex("#ff9c3c")),     // âmbar (L=171.6)
  am3: P.col(hex("#ffd84a")),     // ouro alerta (L=213.6)
  // Terra / poeira / torrões
  e0: P.col(hex("#4a3531")),      // terra escura (L=56.9)
  e1: P.col(hex("#735346")),      // terra média (L=88.5)
  e2: P.col(hex("#9e7b64")),      // poeira clara (L=128.4)
  // Fundos somente para vitrine/GIF (fora da folha)
  bg1: P.col(hex("#160d1c")),
  bg2: P.col(hex("#22152b")),
  bg3: P.col(hex("#342342")),
};

const RAMP_FUR_BG = [C.f0, C.f1, C.f2, C.f3];
const RAMP_FUR_FG = [C.f1, C.f2, C.f3, C.f4, C.f5];
const RAMP_MANE_BG = [C.f3, C.f5, C.m0, C.m1];
const RAMP_MANE_FG = [C.f5, C.m0, C.m1, C.m2];
const LIGHT_MAIN = [-0.45, -0.78, 0.45];

const newBuf = () => new P.Buf(W, H);

const hardenAlpha = (buf) => {
  for (let i = 0; i < buf.px.length; i++) {
    const a = buf.px[i] >>> 24;
    if (a === 0) continue;
    buf.px[i] = a >= 128 ? (buf.px[i] | 0xff000000) >>> 0 : 0;
  }
};

// Compõe camada com opção de vinco seletivo (só nas bordas inferiores/laterais — nunca cria anéis de "boneco articulado" no topo!)
const stampLayer = (dst, src, opts = {}) => {
  const { crease = false, creaseColor = C.tinta, minCreaseY = -1, onlyLeftEdge = false } = opts;
  hardenAlpha(src);
  if (crease) {
    const mask = new Uint8Array(W * H);
    for (let i = 0; i < W * H; i++) if (src.px[i] >>> 24) mask[i] = 1;
    for (let y = 0; y < H; y++) {
      for (let x = 0; x < W; x++) {
        const i = y * W + x;
        if (!mask[i]) continue;
        const onLeft = x === 0 || !mask[i - 1];
        const onRight = x === W - 1 || !mask[i + 1];
        const onTop = y === 0 || !mask[i - W];
        const onBot = y === H - 1 || !mask[i + W];
        const onEdge = onlyLeftEdge ? (onLeft || onBot) : (onLeft || onRight || onTop || onBot);
        const doCrease = onEdge && y >= minCreaseY && (dst.px[i] >>> 24);
        dst.px[i] = doCrease ? creaseColor : src.px[i];
      }
    }
    return;
  }
  for (let i = 0; i < W * H; i++) {
    if (src.px[i] >>> 24) dst.px[i] = src.px[i];
  }
};

// Despeckle 4-vizinhos em pixels internos (elimina ruído isolado preservando clusters)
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
        if (!(n0 >>> 24) || !(n1 >>> 24) || !(n2 >>> 24) || !(n3 >>> 24)) continue;
        if (n0 === c || n1 === c || n2 === c || n3 === c) continue;
        const counts = new Map();
        for (const nc of [n0, n1, n2, n3]) {
          if (nc === C.tinta) continue;
          counts.set(nc, (counts.get(nc) || 0) + 1);
        }
        let best = C.tinta;
        let bestCnt = 0;
        for (const [nc, cnt] of counts.entries()) {
          if (cnt > bestCnt) { best = nc; bestCnt = cnt; }
        }
        if (bestCnt === 1 && counts.size > 1) {
          const luma = (col) => 0.2126 * (col & 255) + 0.7152 * ((col >> 8) & 255) + 0.0722 * ((col >> 16) & 255);
          const cl = luma(c);
          let minD = 1e9;
          for (const nc of counts.keys()) {
            const d = Math.abs(luma(nc) - cl);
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

// Sólido com bandas cel-shaded limpas (heightfield Codixel P.shapeHeight, sem Bayer ruído!)
const drawSolid = (buf, prims, ramp, o = {}) => {
  const L = o.light || LIGHT_MAIN;
  const ll = Math.hypot(...L);
  const lx = L[0] / ll, ly = L[1] / ll, lz = L[2] / ll;
  const pal = ramp.map(P.col);
  const k = o.k ?? 0.55;
  const amb = o.ambient ?? 0.22;
  const dark = o.dark ?? 1.0;
  const cut = o.cut ?? 0.14;
  let X0 = 1e9, X1 = -1e9, Y0 = 1e9, Y1 = -1e9;
  for (const q of prims) {
    const r = q.e ? Math.max(q.rx, q.ry) : Math.max(q.ra, q.rb);
    X0 = Math.min(X0, (q.e ? q.x : Math.min(q.ax, q.bx)) - r);
    X1 = Math.max(X1, (q.e ? q.x : Math.max(q.ax, q.bx)) + r);
    Y0 = Math.min(Y0, (q.e ? q.y : Math.min(q.ay, q.by)) - r);
    Y1 = Math.max(Y1, (q.e ? q.y : Math.max(q.ay, q.by)) + r);
  }
  const Hf = (x, y) => {
    let s = 0, any = false;
    for (const q of prims) {
      const h = P.shapeHeight(q, x, y);
      if (h > 0) { s += Math.exp(h / k); any = true; }
    }
    return any ? k * Math.log(s) : 0;
  };
  for (let y = Math.max(2, Math.floor(Y0)); y <= Math.min(H - 3, Math.ceil(Y1)); y++) {
    for (let x = Math.max(2, Math.floor(X0)); x <= Math.min(W - 3, Math.ceil(X1)); x++) {
      const h = Hf(x, y);
      if (h <= cut) continue;
      const nx = -(Hf(x + 0.6, y) - Hf(x - 0.6, y)) / 1.2;
      const ny = -(Hf(x, y + 0.6) - Hf(x, y - 0.6)) / 1.2;
      const nl = Math.hypot(nx, ny, 1);
      let v = (amb + (1 - amb) * Math.max(0, (nx * lx + ny * ly + lz) / nl)) * dark;
      if (o.shade) v *= o.shade(x, y, nx / nl, ny / nl);
      const idx = Math.min(pal.length - 1, Math.max(0, Math.floor(P.clamp(v, 0, 0.999) * pal.length)));
      buf.pset(x, y, pal[idx]);
    }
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

// Auxiliares geométricos pixel-art
const psetSafe = (buf, x, y, c) => {
  const rx = Math.round(x);
  const ry = Math.round(y);
  if (rx >= 4 && rx <= W - 5 && ry >= 4 && ry <= Y_FOOT) buf.pset(rx, ry, c);
};

const drawTri = (buf, ax, ay, bx, by, cx, cy, c) => {
  const minX = Math.max(4, Math.floor(Math.min(ax, bx, cx)));
  const maxX = Math.min(W - 5, Math.ceil(Math.max(ax, bx, cx)));
  const minY = Math.max(4, Math.floor(Math.min(ay, by, cy)));
  const maxY = Math.min(Y_FOOT, Math.ceil(Math.max(ay, by, cy)));
  const area = (bx - ax) * (cy - ay) - (cx - ax) * (by - ay);
  if (Math.abs(area) < 0.01) return;
  const sgn = area > 0 ? 1 : -1;
  for (let y = minY; y <= maxY; y++) {
    for (let x = minX; x <= maxX; x++) {
      const w0 = ((bx - ax) * (y - ay) - (by - ay) * (x - ax)) * sgn;
      const w1 = ((cx - bx) * (y - by) - (cy - by) * (x - bx)) * sgn;
      const w2 = ((ax - cx) * (y - cy) - (ay - cy) * (x - cx)) * sgn;
      if (w0 >= -0.05 && w1 >= -0.05 && w2 >= -0.05) buf.pset(x, y, c);
    }
  }
};

const drawPoly = (buf, pts, c) => {
  let minX = W, maxX = 0, minY = H, maxY = 0;
  for (const [x, y] of pts) {
    if (x < minX) minX = x; if (x > maxX) maxX = x;
    if (y < minY) minY = y; if (y > maxY) maxY = y;
  }
  minX = Math.max(4, Math.floor(minX));
  maxX = Math.min(W - 5, Math.ceil(maxX));
  minY = Math.max(4, Math.floor(minY));
  maxY = Math.min(Y_FOOT, Math.ceil(maxY));
  for (let y = minY; y <= maxY; y++) {
    for (let x = minX; x <= maxX; x++) {
      let inside = false;
      for (let i = 0, j = pts.length - 1; i < pts.length; j = i++) {
        const xi = pts[i][0], yi = pts[i][1];
        const xj = pts[j][0], yj = pts[j][1];
        const inter = (yi > y) !== (yj > y) && x < ((xj - xi) * (y - yi)) / (yj - yi + 1e-9) + xi;
        if (inter) inside = !inside;
      }
      if (inside) buf.pset(x, y, c);
    }
  }
};

// Tufo pontiagudo de pelagem / juba com sombreamento 2-3 tons
const drawFurTuft = (buf, bx, by, ang, len, halfW, colBase, colHi, colSh) => {
  const dx = Math.cos(ang), dy = Math.sin(ang);
  const nx = -dy, ny = dx;
  const tx = bx + dx * len, ty = by + dy * len;
  const lx = bx + nx * halfW, ly = by + ny * halfW;
  const rx = bx - nx * halfW, ry = by - ny * halfW;
  if (colSh) drawTri(buf, bx, by, tx, ty, rx, ry, colSh);
  drawTri(buf, bx, by, tx, ty, lx, ly, colBase);
  if (colHi) {
    const hx = bx + dx * (len * 0.62) + nx * (halfW * 0.25);
    const hy = by + dy * (len * 0.62) + ny * (halfW * 0.25);
    drawTri(buf, lx * 0.72 + bx * 0.28, ly * 0.72 + by * 0.28, hx, hy, bx + dx * (len * 0.12), by + dy * (len * 0.12), colHi);
  }
};

const drawThickLine = (buf, x0, y0, x1, y1, r, c) => {
  const n = Math.max(1, Math.ceil(Math.hypot(x1 - x0, y1 - y0) * 1.8));
  const ir = Math.ceil(r);
  for (let i = 0; i <= n; i++) {
    const t = i / n;
    const cx = x0 + (x1 - x0) * t;
    const cy = y0 + (y1 - y0) * t;
    for (let dy = -ir; dy <= ir; dy++) {
      for (let dx = -ir; dx <= ir; dx++) {
        if (dx * dx + dy * dy <= r * r + 0.18) psetSafe(buf, cx + dx, cy + dy, c);
      }
    }
  }
};

const drawDisc = (buf, cx, cy, r, c) => {
  const ir = Math.ceil(r);
  for (let dy = -ir; dy <= ir; dy++) {
    for (let dx = -ir; dx <= ir; dx++) {
      if (dx * dx + dy * dy <= r * r + 0.2) psetSafe(buf, cx + dx, cy + dy, c);
    }
  }
};

const drawGlintStar = (buf, cx, cy, armX, armY, cCore = C.hot, cMid = C.am3, cOut = C.am2) => {
  drawThickLine(buf, cx - armX, cy, cx + armX, cy, 0.7, cOut);
  drawThickLine(buf, cx, cy - armY, cx, cy + armY, 0.7, cOut);
  drawThickLine(buf, cx - Math.round(armX * 0.65), cy, cx + Math.round(armX * 0.65), cy, 0.65, cMid);
  drawThickLine(buf, cx, cy - Math.round(armY * 0.65), cx, cy + Math.round(armY * 0.65), 0.65, cMid);
  drawDisc(buf, cx, cy, 1.5, cCore);
  const d = Math.max(2, Math.round(Math.min(armX, armY) * 0.42));
  psetSafe(buf, cx - d, cy - d, cMid);
  psetSafe(buf, cx + d, cy - d, cMid);
  psetSafe(buf, cx - d, cy + d, cMid);
  psetSafe(buf, cx + d, cy + d, cMid);
};

const xform = (ox, oy, ang, dx, dy) => {
  const c = Math.cos(ang), s = Math.sin(ang);
  return [ox + dx * c - dy * s, oy + dx * s + dy * c];
};

// Sola exata: centro da pata y = 101.8 com rx=4.8, ry=2.2 -> bottom interno = 103 -> contorno em y = 104!
const G = Y_FOOT - 1; // 102 (pata pousada garante pixel opaco em y=103 -> outline em y=104!)

// ─── Poses do Lobo Alfa (17 quadros) ───
// Target Q0: ~84px largo × ~58px alto, coluna baixa e maciça, peito largo, pescoço poderoso!
const getPose = (q) => {
  const base = {
    hip: [43, 69],
    waist: [56, 70],
    chest: [68, 66],
    shldr: [71, 64],
    neck: [78, 59],
    head: [85, 57],
    headAng: 0.14,     // rad (+ = focinho levemente p/ baixo em espreita)
    earPin: 0.15,      // 0=alerta, 1=colada p/ trás
    jawOpen: 0.14,     // 0=fechada, 1=escancarada
    maneFlare: 0.12,   // 0=normal, 1=eriçada vertical
    tailPts: [
      [37, 68],
      [30, 71],
      [23, 76],
      [17, 80],
    ],
    // Patas: [fx, fy, clawExt] — quando fy=G, outline pousa em Y=104 exato!
    bh: [32, G, 0.0],
    nh: [44, G, 0.0],
    bf: [65, G, 0.0],
    nf: [77, G, 0.0],
    // Offset opcional do jarrete / postura de galope estendido
    hindMode: "stand", // stand | crouch | extend
    vfx: null,
  };

  switch (q) {
    // 1. ESPREITA (q0-q3) — respiração pesada predatória
    case 0:
      return base;
    case 1:
      return {
        ...base,
        hip: [43, 68],
        waist: [56, 68.5],
        chest: [68, 64.5],
        shldr: [71, 62.5],
        neck: [78.5, 57],
        head: [85.5, 55],
        headAng: 0.09,
        earPin: 0.10,
        jawOpen: 0.22,
        maneFlare: 0.28,
        tailPts: [[37, 67], [29, 69], [21, 74], [14, 78]],
      };
    case 2:
      return {
        ...base,
        hip: [42, 71],
        waist: [55, 72],
        chest: [68, 68],
        shldr: [71, 66.5],
        neck: [78, 61.5],
        head: [85.5, 59.5],
        headAng: 0.20,
        earPin: 0.30,
        jawOpen: 0.26,
        maneFlare: 0.22,
        tailPts: [[36, 70], [28, 72], [20, 75], [14, 77]],
        bh: [30, G, 0.12],
        nh: [42, G, 0.12],
        bf: [66, G, 0.12],
        nf: [78, G, 0.12],
        hindMode: "crouch",
      };
    case 3:
      return {
        ...base,
        hip: [43, 70],
        waist: [56, 71],
        chest: [68, 67],
        shldr: [71, 65],
        neck: [77.5, 60],
        head: [84, 58],
        headAng: 0.18,
        earPin: 0.18,
        jawOpen: 0.10,
        maneFlare: 0.08,
        tailPts: [[37, 69], [29, 73], [22, 79], [16, 84]],
      };

    // 2. GALOPE PREDATÓRIO (q4-q9) — flexão de coluna + extensão aérea horizontal!
    case 4: // Arqueada comprimida, 4 patas juntas sob o ventre
      return {
        ...base,
        hip: [46, 68],
        waist: [58, 62], // dorso arqueia p/ cima!
        chest: [68, 66],
        shldr: [71, 65],
        neck: [78, 60.5],
        head: [85, 59],
        headAng: 0.15,
        earPin: 0.50,
        jawOpen: 0.28,
        maneFlare: 0.32,
        tailPts: [[40, 67], [31, 70], [23, 74], [15, 76]],
        bh: [46, G, 0.25],
        nh: [56, G, 0.28],
        bf: [63, 94, 0.45],
        nf: [69, 90, 0.5],
        hindMode: "crouch",
      };
    case 5: // Impulso traseiro explosivo
      return {
        ...base,
        hip: [42, 66],
        waist: [57, 64],
        chest: [70, 63],
        shldr: [73, 62],
        neck: [80, 57],
        head: [87, 55],
        headAng: 0.08,
        earPin: 0.60,
        jawOpen: 0.36,
        maneFlare: 0.42,
        tailPts: [[36, 65], [27, 64], [19, 65], [12, 67]],
        bh: [26, G, 0.4],
        nh: [36, G, 0.45],
        bf: [87, 88, 0.65],
        nf: [94, 83, 0.7],
        hindMode: "extend",
        vfx: "gallopKick",
      };
    case 6: // AÉREO 1 — Extensão horizontal flecha (~9-10px acima do chão!)
      return {
        ...base,
        hip: [42, 71],
        waist: [57, 71],
        chest: [72, 69],
        shldr: [75, 68],
        neck: [83, 64],
        head: [90, 62],
        headAng: 0.05,
        earPin: 0.72,
        jawOpen: 0.46,
        maneFlare: 0.55,
        tailPts: [[36, 70], [26, 69], [17, 68], [10, 69]],
        bh: [12, 87, 0.65],
        nh: [19, 92, 0.65],
        bf: [96, 86, 0.85],
        nf: [104, 81, 0.9],
        hindMode: "extend",
        vfx: "airLines",
      };
    case 7: // AÉREO 2 — Ápice flutuando horizontal (~9-10px acima do chão!)
      return {
        ...base,
        hip: [43, 63],
        waist: [58, 64],
        chest: [72, 63],
        shldr: [75, 62],
        neck: [83, 59],
        head: [90, 57.5],
        headAng: 0.14,
        earPin: 0.68,
        jawOpen: 0.50,
        maneFlare: 0.48,
        tailPts: [[37, 62], [27, 60], [18, 58], [11, 57]],
        bh: [14, 79, 0.55],
        nh: [21, 84, 0.55],
        bf: [94, 87, 0.8],
        nf: [101, 92, 0.85],
        hindMode: "extend",
        vfx: "airLinesHigh",
      };
    case 8: // Pouso dianteiro pesado — juba e cauda atrasam no alto!
      return {
        ...base,
        hip: [41, 66],
        waist: [55, 70],
        chest: [68, 69],
        shldr: [71, 68],
        neck: [78.5, 62.5],
        head: [85, 60],
        headAng: 0.22,
        earPin: 0.48,
        jawOpen: 0.34,
        maneFlare: 0.62,
        tailPts: [[35, 65], [27, 60], [19, 56], [12, 54]],
        bh: [22, 86, 0.2],
        nh: [33, 91, 0.25],
        bf: [76, G, 0.45],
        nf: [86, G, 0.5],
        hindMode: "extend",
        vfx: "landDust",
      };
    case 9: // Recuperação (fecha loop c/ q4)
      return {
        ...base,
        hip: [44, 68],
        waist: [57, 66],
        chest: [68, 65],
        shldr: [71, 64],
        neck: [78.5, 59],
        head: [85, 57],
        headAng: 0.16,
        earPin: 0.38,
        jawOpen: 0.24,
        maneFlare: 0.32,
        tailPts: [[38, 67], [29, 68], [21, 71], [14, 73]],
        bh: [36, 94, 0.15],
        nh: [47, 98, 0.2],
        bf: [68, G, 0.3],
        nf: [77, G, 0.3],
        hindMode: "crouch",
      };

    // 3. ATAQUE EXCLUSIVO: BOTE DO ALFA (q10-q15)
    case 10: // Recolhe — mola baixa comprimida, orelhas coladas, garras riscam solo
      return {
        ...base,
        hip: [39, 71],
        waist: [52, 76],
        chest: [65, 75],
        shldr: [68, 74],
        neck: [76, 70],
        head: [83, 68],
        headAng: 0.20,
        earPin: 0.94,
        jawOpen: 0.30,
        maneFlare: 0.48,
        tailPts: [[33, 70], [24, 70], [15, 71], [8, 73]],
        bh: [24, G, 0.72],
        nh: [37, G, 0.78],
        bf: [63, G, 0.68],
        nf: [76, G, 0.72],
        hindMode: "crouch",
        vfx: "crouchScratch",
      };
    case 11: // Carrega — UIVO ALFA! Pescoço contínuo até nuca/mandíbula + 2 arcos sônicos finos!
      return {
        ...base,
        hip: [39, 72],
        waist: [51, 69],
        chest: [61, 61],
        shldr: [64, 58],
        neck: [68, 48],
        head: [73, 40],
        headAng: -0.94,
        earPin: 0.85,
        jawOpen: 1.08,
        maneFlare: 1.0,
        tailPts: [[33, 72], [25, 77], [18, 82], [11, 88]],
        bh: [24, G, 0.3],
        nh: [39, G, 0.3],
        bf: [61, G, 0.45],
        nf: [73, G, 0.5],
        hindMode: "stand",
        vfx: "howlRings",
      };
    case 12: // Aviso/Segura — tensão máxima + glint âmbar-ouro no olho cicatrizado & presas!
      return {
        ...base,
        hip: [37, 70],
        waist: [51, 74],
        chest: [64, 71],
        shldr: [68, 70],
        neck: [76, 66],
        head: [84, 64],
        headAng: 0.14,
        earPin: 0.95,
        jawOpen: 0.58,
        maneFlare: 0.92,
        tailPts: [[31, 69], [22, 68], [13, 68], [6, 70]],
        bh: [22, G, 0.85],
        nh: [35, G, 0.9],
        bf: [63, G, 0.9],
        nf: [78, G, 0.95],
        hindMode: "crouch",
        vfx: "telegraphGlint",
      };
    case 13: // Golpe/Smear — BOTE AÉREO (~9-11px acima do chão) + 3 garras finas separadas!
      return {
        ...base,
        hip: [34, 70],
        waist: [49, 70],
        chest: [64, 68],
        shldr: [68, 67],
        neck: [76, 63],
        head: [83, 61],
        headAng: 0.06,
        earPin: 0.88,
        jawOpen: 0.95,
        maneFlare: 0.80,
        tailPts: [[28, 69], [19, 68], [12, 67], [6, 68]],
        bh: [9, 85, 0.9],
        nh: [15, 90, 0.9],
        bf: [87, 88, 1.0],
        nf: [101, 80, 1.0],
        hindMode: "extend",
        vfx: "pounceSmear",
      };
    case 14: // Impacto — DILACERAÇÃO CRUZADA (peito comprimido pesado + 3 lâminas afiadas ///)
      return {
        ...base,
        hip: [34, 68],
        waist: [48, 74],
        chest: [61, 73],
        shldr: [65, 72],
        neck: [74, 66],
        head: [81, 64],
        headAng: 0.16,
        earPin: 0.78,
        jawOpen: 0.90,
        maneFlare: 0.95,
        tailPts: [[28, 67], [19, 62], [11, 58], [6, 57]],
        bh: [19, G, 0.5],
        nh: [33, G, 0.55],
        bf: [66, G, 0.88],
        nf: [80, G, 0.95],
        hindMode: "extend",
        vfx: "crossSlashImpact",
      };
    case 15: // Volta — travada feroz com baforada quente!
      return {
        ...base,
        hip: [39, 69],
        waist: [52, 71],
        chest: [65, 67],
        shldr: [69, 66],
        neck: [76, 62],
        head: [83, 60],
        headAng: 0.22,
        earPin: 0.55,
        jawOpen: 0.42,
        maneFlare: 0.45,
        tailPts: [[33, 68], [24, 68], [16, 70], [9, 74]],
        bh: [25, G, 0.45],
        nh: [39, G, 0.5],
        bf: [69, G, 0.6],
        nf: [82, G, 0.7],
        hindMode: "crouch",
        vfx: "brakeBreath",
      };

    // 4. DANO (q16) — recuo nas traseiras, pata recolhida, estrela no ombro cicatrizado!
    case 16:
    default:
      return {
        ...base,
        hip: [37, 72],
        waist: [48, 70],
        chest: [58, 63],
        shldr: [61, 61],
        neck: [66, 54],
        head: [70, 50],
        headAng: -0.34,
        earPin: 0.98,
        jawOpen: 0.76,
        maneFlare: 0.75,
        tailPts: [[31, 73], [24, 80], [20, 88], [21, 95]],
        bh: [22, G, 0.2],
        nh: [36, G, 0.25],
        bf: [55, G, 0.35],
        nf: [68, 86, 0.45],
        hindMode: "crouch",
        vfx: "hurtImpact",
      };
  }
};

// ─── Sub-camadas anatômicas ───

// Cauda de lobo cheia, fluida e afunilada com ponta grisalha plumada (zero cone duro!)
const drawTail = (buf, pts) => {
  const prims = [
    P.cap(pts[0][0], pts[0][1], pts[1][0], pts[1][1], 4.0, 5.4),
    P.cap(pts[1][0], pts[1][1], pts[2][0], pts[2][1], 5.4, 5.0),
    P.cap(pts[2][0], pts[2][1], pts[3][0], pts[3][1], 4.8, 2.2),
  ];
  drawSolid(buf, prims, RAMP_FUR_FG, { k: 0.45, ambient: 0.24 });

  const ang = Math.atan2(pts[3][1] - pts[2][1], pts[3][0] - pts[2][0]);
  // Tufos orgânicos quebrando o contorno da cauda
  drawFurTuft(buf, pts[1][0] + 1, pts[1][1] + 2, ang + 0.52, 7.0, 2.6, C.f2, C.f4, C.f1);
  drawFurTuft(buf, pts[1][0], pts[1][1] - 1, ang - 0.35, 5.5, 2.2, C.f4, C.f5, C.f2);
  // Pluma grisalha na ponta
  drawFurTuft(buf, pts[2][0], pts[2][1] - 1, ang - 0.14, 10.5, 3.3, C.m1, C.m2, C.m0);
  drawFurTuft(buf, pts[2][0] + 1, pts[2][1] + 2, ang + 0.32, 8.8, 2.8, C.m0, C.m1, C.f4);
  drawFurTuft(buf, pts[3][0], pts[3][1], ang, 6.2, 2.0, C.m2, C.m2, C.m0);
};

// Pata dianteira REAL c/ IK (dir=-1 curva COTOVELO P/ TRÁS [-X] como um verdadeiro lobo!)
const drawFrontLeg = (buf, shldr, foot, isFar, clawExt = 0) => {
  const [sx, sy] = shldr;
  const [fx, fy] = foot;
  const dist = Math.hypot(fx - sx, fy - sy);
  // Se a pata está bem à frente (bote/galope aéreo), reduz o arco do cotovelo p/ estender como lança!
  const reachRatio = fx > sx + 12 ? 0.505 : 0.525;
  const l1 = Math.max(18.5, dist * reachRatio);
  const l2 = Math.max(18.5, dist * reachRatio);
  // dir = -1 em patas dianteiras p/ baixo empurra o cotovelo p/ -X (trás!)!
  const [ex, ey] = P.ik(sx, sy, fx, fy, l1, l2, -1);

  const ramp = isFar ? RAMP_FUR_BG : RAMP_FUR_FG;
  const prims = [
    P.ell(sx, sy + 2, isFar ? 6.2 : 7.4, isFar ? 7.6 : 9.0, 0.2), // deltoide maciço
    P.cap(sx, sy + 1, ex, ey, isFar ? 5.0 : 5.9, isFar ? 3.8 : 4.6), // úmero musculoso
    P.cap(ex, ey, fx - 1.0, fy - 1.6, isFar ? 3.6 : 4.3, isFar ? 3.0 : 3.5), // antebraço firme
    P.ell(fx + 2.4, fy - 0.8, 4.9, 2.3, 0), // pata dianteira larga assentada
  ];
  drawSolid(buf, prims, ramp, { k: 0.52, ambient: isFar ? 0.16 : 0.24 });

  // Tufo de pelagem no cotovelo p/ trás (icônico em lobos!)
  drawFurTuft(buf, ex - 1, ey, Math.PI * 0.92, 5.2, 2.1, isFar ? C.f2 : C.f4, isFar ? C.f3 : C.f5, isFar ? C.f0 : C.f2);

  // Calçamento grisalho na pata
  const pawCol = isFar ? C.f4 : C.m0;
  const pawHi = isFar ? C.f5 : C.m1;
  drawDisc(buf, fx + 1.8, fy - 1.8, 2.2, pawCol);
  psetSafe(buf, fx + 2.6, fy - 2.6, pawHi);
  psetSafe(buf, fx + 3.6, fy - 1.6, pawHi);

  // 3 garras marfim afiadas
  const ext = 2.6 + clawExt * 3.0;
  const cTop = isFar ? C.iv0 : C.iv1;
  const cHi = isFar ? C.iv1 : C.hot;
  drawThickLine(buf, fx + 5.0, fy - 1.7, fx + 5.0 + ext, fy - 1.0 + clawExt * 0.6, 0.7, cHi);
  drawThickLine(buf, fx + 5.4, fy - 0.5, fx + 5.4 + ext * 1.05, fy + 0.1, 0.7, cTop);
  drawThickLine(buf, fx + 4.5, fy + 0.4, fx + 4.5 + ext * 0.82, fy + 0.6, 0.6, C.iv0);
};

// Pata traseira digitígrada REAL (coxa -> JOELHO p/ FRENTE (+X) -> jarrete p/ TRÁS (-X) -> pata!)
const drawHindLeg = (buf, hip, foot, isFar, clawExt = 0, mode = "stand") => {
  const [hx, hy] = hip;
  const [fx, fy] = foot;
  const ramp = isFar ? RAMP_FUR_BG : RAMP_FUR_FG;

  let kx, ky, hockX, hockY;
  if (mode === "extend") {
    // Extensão traseira atlética (galope aéreo / bote / impacto)!
    kx = P.lerp(hx, fx, 0.30) + 2.5;
    ky = P.lerp(hy, fy, 0.40) + 2.0;
    hockX = P.lerp(hx, fx, 0.66) - 3.5;
    hockY = P.lerp(hy, fy, 0.62) - 1.5;
  } else {
    // Postura em pé ou agachada — jarrete nítido atrás, joelho suave à frente!
    const backPull = mode === "crouch" ? 9.5 : 7.8;
    hockX = P.lerp(hx, fx, 0.32) - backPull;
    hockY = P.lerp(hy, fy, mode === "crouch" ? 0.50 : 0.56);
    const d = Math.hypot(hockX - hx, hockY - hy);
    const seg = Math.max(12.2, d * 0.55);
    // dir = +1 empurra o JOELHO p/ +X (FRENTE!) corretamente!
    [kx, ky] = P.ik(hx, hy, hockX, hockY, seg, seg, 1);
  }

  const prims = [
    P.ell(hx, hy + 2.5, isFar ? 7.4 : 8.8, isFar ? 8.8 : 10.4, -0.22), // coxa forte
    P.cap(hx, hy + 1.5, kx, ky, isFar ? 5.8 : 7.0, isFar ? 4.4 : 5.2), // fêmur
    P.cap(kx, ky, hockX, hockY, isFar ? 4.2 : 4.9, isFar ? 3.1 : 3.6), // tíbia
    P.cap(hockX, hockY, fx - 1.0, fy - 1.6, isFar ? 3.0 : 3.5, isFar ? 2.6 : 3.1), // metatarso
    P.ell(fx + 2.2, fy - 0.8, 4.7, 2.3, 0), // pata traseira
  ];
  drawSolid(buf, prims, ramp, { k: 0.52, ambient: isFar ? 0.16 : 0.24 });

  // Tufo no jarrete traseiro
  drawFurTuft(buf, hockX - 1, hockY, Math.PI * 0.94, 4.4, 1.9, isFar ? C.f2 : C.f4, isFar ? C.f3 : C.f5, isFar ? C.f0 : C.f1);

  // Calçamento claro + garras traseiras
  const pawCol = isFar ? C.f4 : C.m0;
  drawDisc(buf, fx + 1.5, fy - 1.8, 2.0, pawCol);
  const ext = 2.2 + clawExt * 2.4;
  drawThickLine(buf, fx + 4.5, fy - 1.2, fx + 4.5 + ext, fy - 0.4, 0.65, isFar ? C.iv0 : C.iv1);
  drawThickLine(buf, fx + 4.7, fy + 0.0, fx + 4.7 + ext * 0.9, fy + 0.4, 0.6, C.iv0);
};

// Torso musculoso profundo e encorpado (peito gigante + lombo firme + cintura lupina natural!)
const drawTorso = (buf, pose) => {
  const { hip, waist, chest, shldr, neck } = pose;
  const prims = [
    P.ell(hip[0], hip[1] + 1.0, 10.6, 9.6, -0.10),      // garupa poderosa
    P.cap(hip[0], hip[1] + 1.2, waist[0], waist[1] + 0.2, 9.4, 8.2), // lombo encorpado (zero aparência magra!)
    P.cap(waist[0], waist[1] + 0.5, chest[0], chest[1] + 0.5, 8.6, 12.2), // caixa torácica ampla!
    P.ell(chest[0], chest[1] + 2.8, 12.4, 12.0, 0.22),  // peito profundo de minichefe!
    P.cap(chest[0], chest[1], shldr[0], shldr[1], 11.2, 9.8),
    P.cap(shldr[0], shldr[1] - 0.5, neck[0], neck[1], 9.4, 7.6), // pescoço grosso lupino
  ];
  drawSolid(buf, prims, RAMP_FUR_FG, {
    k: 0.62,
    ambient: 0.23,
    shade: (x, y) => {
      const bellyLine = P.lerp(hip[1] + 5, chest[1] + 11, P.clamp((x - hip[0]) / Math.max(1, chest[0] - hip[0])));
      return y > bellyLine ? 0.80 : 1.05;
    },
  });

  // Pelagem serrilhada no dorso/costas
  const spineAng = Math.atan2(shldr[1] - hip[1], shldr[0] - hip[0]);
  for (let i = 0; i < 4; i++) {
    const t = 0.14 + i * 0.22;
    const sx = P.lerp(hip[0], chest[0], t);
    const sy = P.lerp(hip[1], chest[1], t) - 8.4;
    const tuftLen = 6.2 + i * 1.4 + pose.maneFlare * 2.2;
    drawFurTuft(buf, sx, sy + 1.8, Math.PI + spineAng + 0.18 - pose.maneFlare * 0.30, tuftLen, 2.8, C.m0, C.m1, C.f3);
  }
  // Tufos de flanco/ventre mais encorpados
  drawFurTuft(buf, waist[0] + 1, waist[1] + 6.5, Math.PI * 0.86, 6.8, 2.4, C.f2, C.f4, C.f1);
  drawFurTuft(buf, waist[0] - 4, waist[1] + 6.0, Math.PI * 0.90, 5.5, 2.2, C.f3, C.f4, C.f1);
  drawFurTuft(buf, chest[0] - 2, chest[1] + 12.2, Math.PI * 0.82, 7.2, 2.6, C.f3, C.f5, C.f1);
  // Realce limpo nas costelas superiores
  drawThickLine(buf, hip[0] + 5, hip[1] - 4.5, chest[0] - 3, chest[1] - 6, 0.95, C.f5);
};

// Juba grisalha MASSIVA de Alfa (coroa eriçada dorsal + cascata volumosa no peitoral!)
const drawManeLayer = (buf, pose, isFront) => {
  const { shldr, chest, neck } = pose;
  const f = pose.maneFlare;
  const baseAng = Math.atan2(neck[1] - shldr[1], neck[0] - shldr[0]);
  if (!isFront) {
    // Camada traseira da juba + volume no pescoço/cernelha
    drawSolid(buf, [
      P.ell(shldr[0] - 1, shldr[1] - 4, 12.8, 10.6, baseAng),
      P.cap(shldr[0] - 4, shldr[1] - 5, neck[0] - 1, neck[1] - 5, 8.8, 6.6),
      P.ell(chest[0] + 4, chest[1] + 5, 10.5, 10.2, 0.15), // base do peitoral felpudo!
    ], RAMP_MANE_BG, { k: 0.48, ambient: 0.28 });

    // Pontas eriçadas selvagens acima da cernelha/ombro
    const spikes = [
      { bx: shldr[0] - 10, by: shldr[1] - 7, da: -2.42 - f * 0.30, len: 11.5 + f * 4.5, w: 3.6 },
      { bx: shldr[0] - 5, by: shldr[1] - 10, da: -2.25 - f * 0.36, len: 13.5 + f * 5.0, w: 4.0 },
      { bx: shldr[0] + 1, by: shldr[1] - 11, da: -2.06 - f * 0.40, len: 12.5 + f * 4.8, w: 3.8 },
      { bx: neck[0] - 3, by: neck[1] - 7, da: -1.90 - f * 0.42, len: 11.0 + f * 4.4, w: 3.4 },
      { bx: neck[0] + 2, by: neck[1] - 6, da: -1.72 - f * 0.36, len: 9.0 + f * 3.5, w: 2.9 },
    ];
    for (const s of spikes) {
      drawFurTuft(buf, s.bx, s.by, baseAng + s.da, s.len, s.w, C.m1, C.m2, C.m0);
    }
  } else {
    // Camada frontal da juba: juba-leão caindo espessa sobre ombros e peito!
    const ruff = [
      { bx: shldr[0] - 2, by: shldr[1] - 2, da: 2.75, len: 12.5, w: 3.9, c: C.m1, h: C.m2, s: C.f5 },
      { bx: shldr[0] + 2, by: shldr[1] + 2, da: 2.48, len: 12.5, w: 3.8, c: C.m0, h: C.m1, s: C.f4 },
      { bx: chest[0] + 5, by: chest[1] + 4, da: 2.18, len: 13.0, w: 3.8, c: C.m1, h: C.m2, s: C.f5 },
      { bx: chest[0] + 8, by: chest[1] + 8, da: 1.88, len: 11.8, w: 3.5, c: C.m1, h: C.m2, s: C.m0 },
      { bx: chest[0] + 9, by: chest[1] + 10, da: 1.56, len: 9.8, w: 3.0, c: C.m0, h: C.m1, s: C.f4 },
      { bx: neck[0] + 2, by: neck[1] + 2, da: 1.98, len: 11.2, w: 3.5, c: C.m1, h: C.m2, s: C.m0 },
      { bx: neck[0] - 2, by: neck[1] - 3, da: -2.42 - f * 0.25, len: 10.5 + f * 3.0, w: 3.3, c: C.m1, h: C.m2, s: C.m0 },
    ];
    // Tufos espessos ligando o pescoço erguido no uivo (sem corte escuro na garganta!)
    if (pose.vfx === "howlRings") {
      drawSolid(buf, [
        P.cap(shldr[0], shldr[1] - 1, neck[0] + 1, neck[1] - 1, 8.2, 6.8),
        P.cap(neck[0], neck[1] - 1, pose.head[0] - 2, pose.head[1] + 2, 6.6, 5.8),
      ], RAMP_FUR_FG, { k: 0.5, ambient: 0.25 });
      drawFurTuft(buf, neck[0] - 5, neck[1] + 4, -2.55, 11.5, 4.2, C.m1, C.m2, C.m0);
      drawFurTuft(buf, neck[0] - 2, neck[1] - 2, -2.28, 10.5, 3.9, C.m0, C.m2, C.f4);
      drawFurTuft(buf, neck[0] + 4, neck[1] + 5, 1.35, 9.0, 3.4, C.m1, C.m2, C.m0);
    }
    for (const t of ruff) {
      drawFurTuft(buf, t.bx, t.by, baseAng + t.da, t.len, t.w, t.c, t.h, t.s);
    }
  }
};

// Cabeça lupina feroz, ampliada (~18% maior!), cicatriz pálida marcante, presas & olhos incandescentes!
const drawHead = (buf, pose, isFarEarOnly = false) => {
  const [hx, hy] = pose.head;
  const ang = pose.headAng;
  const pin = pose.earPin;
  const jaw = pose.jawOpen;

  const P_ = (dx, dy) => xform(hx, hy, ang, dx, dy);

  if (isFarEarOnly) {
    const eb = P_(-3.8, -6.2);
    const eAng = ang - 1.55 - pin * 0.90;
    drawFurTuft(buf, eb[0], eb[1], eAng, 11.2, 3.8, C.f2, C.f3, C.f0);
    return;
  }

  // Crânio largo angular + conexão forte c/ pescoço
  const np = P_(-8, 2.5);
  drawSolid(buf, [
    P.cap(pose.neck[0] - 2, pose.neck[1] + 1, np[0], np[1], 7.8, 7.0),
    P.ell(...P_(0, -1), 8.6, 7.2, ang),
    P.ell(...P_(2.2, 2.0), 6.8, 4.9, ang + 0.08),
  ], RAMP_FUR_FG, { k: 0.46, ambient: 0.24 });

  // Tufos espessos na bochecha (moldura selvagem de lobo alfa!)
  drawFurTuft(buf, ...P_(-3.5, 2.2), ang + 2.65, 11.0, 3.4, C.m1, C.m2, C.m0);
  drawFurTuft(buf, ...P_(-4.2, 5.5), ang + 2.38, 9.2, 2.9, C.m0, C.m1, C.f4);

  // Boca / mandíbula inferior
  const jawRot = ang + 0.08 + jaw * 0.72;
  const jawPivot = P_(1.5, 3.0);
  const JP_ = (dx, dy) => xform(jawPivot[0], jawPivot[1], jawRot, dx, dy);

  if (jaw > 0.14) {
    drawPoly(buf, [P_(2.5, 1.8), P_(16.2, 1.8), JP_(13.8, 0.0), JP_(0.5, 0.2)], C.mw0);
    drawThickLine(buf, ...P_(4.5, 1.9), ...P_(15.2, 1.7), 0.85, C.mw1);
    if (jaw > 0.30) {
      drawPoly(buf, [JP_(2.5, -0.3), JP_(11.2, -0.6 - jaw * 1.2), JP_(8.2, -2.1 - jaw * 0.6)], C.mw2);
      drawThickLine(buf, ...JP_(2.8, -0.6), ...JP_(9.8, -0.9 - jaw * 0.8), 0.6, C.mw1);
    }
  }

  // Focinho superior longo e em cunha agressiva
  const snoutPts = [
    P_(0.5, -5.4),
    P_(8.0, -3.7),
    P_(17.8, -1.7),
    P_(18.6, 0.2),
    P_(16.6, 2.2),
    P_(6.8, 2.7),
    P_(0.5, 3.2),
  ];
  drawPoly(buf, snoutPts, C.f3);
  drawPoly(buf, [P_(0.5, -5.4), P_(8.0, -3.7), P_(17.8, -1.7), P_(15.2, -0.4), P_(5.8, -1.8), P_(0.2, -2.8)], C.f5);
  drawThickLine(buf, ...P_(2.5, 1.9), ...P_(15.5, 1.4), 0.85, C.f1);
  if (jaw > 0.2) {
    drawThickLine(buf, ...P_(8.0, -1.1), ...P_(12.0, -0.3), 0.6, C.f1);
    drawThickLine(buf, ...P_(9.5, -2.0), ...P_(13.5, -1.1), 0.6, C.f1);
  }

  // Trufa (nariz triangular escuro #2a1b33 c/ brilho sutil)
  drawPoly(buf, [P_(16.0, -1.8), P_(19.0, -0.8), P_(18.4, 1.0), P_(16.2, 0.9)], C.tinta);
  psetSafe(buf, ...P_(16.8, -1.2), C.f4);

  // Mandíbula inferior esculpida
  drawPoly(buf, [JP_(0.0, 0.0), JP_(15.0, 0.0), JP_(15.4, 1.6), JP_(12.6, 3.2), JP_(4.0, 3.4), JP_(-1.6, 2.2)], C.f2);
  drawPoly(buf, [JP_(0.0, 0.2), JP_(14.6, 0.2), JP_(13.0, 1.6), JP_(1.0, 1.7)], C.f3);
  drawFurTuft(buf, ...JP_(5.8, 3.1), jawRot + 2.52, 4.8, 1.8, C.m0, C.m1, C.f3);

  // Presas marfim longas e letais
  const ufBase = P_(14.2, 1.6);
  const ufTip = P_(13.6, 4.8 + jaw * 1.5);
  drawTri(buf, ufBase[0] - 1.3, ufBase[1] - 0.5, ufBase[0] + 1.3, ufBase[1] - 0.5, ufTip[0], ufTip[1], C.hot);
  drawTri(buf, ufBase[0] - 1.3, ufBase[1] - 0.5, ufBase[0], ufBase[1] - 0.5, ufTip[0], ufTip[1], C.iv1);
  const uf2 = P_(9.6, 2.0);
  drawTri(buf, uf2[0] - 0.9, uf2[1] - 0.4, uf2[0] + 0.9, uf2[1] - 0.4, ...P_(9.3, 4.0 + jaw * 0.8), C.iv1);
  if (jaw > 0.18) {
    const lfBase = JP_(12.4, 0.2);
    const lfTip = JP_(12.9, -2.8 - jaw * 1.0);
    drawTri(buf, lfBase[0] - 1.1, lfBase[1] + 0.4, lfBase[0] + 1.1, lfBase[1] + 0.4, lfTip[0], lfTip[1], C.hot);
    const lf2 = JP_(8.2, 0.2);
    drawTri(buf, lf2[0] - 0.8, lf2[1] + 0.3, lf2[0] + 0.8, lf2[1] + 0.3, ...JP_(8.6, -1.8), C.iv1);
  }

  // Orelha próxima (alta, pontuda, gira agressivamente p/ trás c/ pin!)
  const eBase = P_(-1.0, -5.6);
  const eAng = ang - 1.44 - pin * 1.02;
  drawFurTuft(buf, eBase[0], eBase[1], eAng, 12.6, 4.4, C.f3, C.f5, C.f1);
  const inTip = [eBase[0] + Math.cos(eAng) * 8.4, eBase[1] + Math.sin(eAng) * 8.4];
  const inN = [-Math.sin(eAng), Math.cos(eAng)];
  drawTri(buf, eBase[0] + inN[0] * 1.7, eBase[1] + inN[1] * 1.7, eBase[0] - inN[0] * 1.0, eBase[1] - inN[1] * 1.0, inTip[0], inTip[1], C.mw1);

  // CICATRIZ PÁLIDA fina em corte diagonal nítido (1-2px '\' sobre olho/bochecha, separada das presas!)
  const scStart = P_(1.8, -5.6);
  const scEnd = P_(6.8, -0.2);
  const scSteps = Math.max(8, Math.ceil(Math.hypot(scEnd[0] - scStart[0], scEnd[1] - scStart[1]) * 2.2));
  for (let i = 0; i <= scSteps; i++) {
    const t = i / scSteps;
    const sx = P.lerp(scStart[0], scEnd[0], t);
    const sy = P.lerp(scStart[1], scEnd[1], t);
    // Borda escura/avermelhada sutil p/ parecer corte cicatrizado real
    psetSafe(buf, sx - 0.8, sy + 0.6, C.mw0);
    psetSafe(buf, sx, sy, t > 0.25 && t < 0.8 ? C.sc2 : C.sc1);
    if (t > 0.2 && t < 0.72) psetSafe(buf, sx + 0.7, sy - 0.4, C.mw1);
  }

  // Olho âmbar-laranja feroz em fenda predatória sob sobrancelha franzida
  const eyeC = P_(4.5, -2.4);
  drawPoly(buf, [P_(1.5, -3.7), P_(7.4, -2.8), P_(6.6, -1.2), P_(1.8, -1.8)], C.tinta);
  const hotMode = pose.vfx === "howlRings" || pose.vfx === "telegraphGlint" || pose.vfx === "pounceSmear" || pose.vfx === "crossSlashImpact";
  drawThickLine(buf, eyeC[0] - 1.7, eyeC[1] - 0.3, eyeC[0] + 2.0, eyeC[1] + 0.2, 0.8, hotMode ? C.am2 : C.am1);
  psetSafe(buf, eyeC[0] - 0.4, eyeC[1] - 0.1, hotMode ? C.am3 : C.am2);
  psetSafe(buf, eyeC[0] + 0.7, eyeC[1], C.hot);
  if (hotMode) psetSafe(buf, eyeC[0] + 1.6, eyeC[1] + 0.1, C.am3);
  drawThickLine(buf, ...P_(1.0, -4.1), ...P_(7.5, -2.9), 0.8, C.m0);
};

// ─── VFX exclusivos ───

const drawDustCloud = (buf, cx, cy, r, col1, col2, col3) => {
  drawDisc(buf, cx, cy, r, col1);
  drawDisc(buf, cx - r * 0.62, cy + r * 0.22, r * 0.7, col1);
  drawDisc(buf, cx + r * 0.55, cy + r * 0.2, r * 0.65, col2);
  drawDisc(buf, cx - r * 0.15, cy - r * 0.35, r * 0.6, col3);
};

const drawEarthClod = (buf, x, y, s = 1.6) => {
  drawDisc(buf, x, y, s, C.e0);
  psetSafe(buf, x - 0.5, y - 0.5, C.e1);
};

const drawVfx = (target, pose) => {
  switch (pose.vfx) {
    case "gallopKick": {
      drawDustCloud(target, 18, 100, 3.6, C.e1, C.e2, C.m0);
      drawEarthClod(target, 12, 95, 1.7);
      drawEarthClod(target, 17, 90, 1.3);
      break;
    }
    case "airLines": {
      drawThickLine(target, 6, 75, 20, 75, 0.7, C.m1);
      drawThickLine(target, 11, 83, 24, 83, 0.65, C.m0);
      drawThickLine(target, 6, 60, 17, 60, 0.6, C.m2);
      break;
    }
    case "airLinesHigh": {
      drawThickLine(target, 6, 64, 19, 66, 0.65, C.m1);
      drawThickLine(target, 9, 76, 22, 76, 0.65, C.m0);
      break;
    }
    case "landDust": {
      drawDustCloud(target, 74, 100, 3.6, C.e1, C.e2, C.m0);
      drawDustCloud(target, 92, 99, 4.0, C.e1, C.e2, C.m1);
      drawEarthClod(target, 99, 91, 1.6);
      drawEarthClod(target, 67, 93, 1.4);
      break;
    }
    case "crouchScratch": {
      drawThickLine(target, 13, 102, 23, 98, 0.85, C.e2);
      drawThickLine(target, 9, 100, 18, 96, 0.7, C.e1);
      drawEarthClod(target, 12, 92, 1.6);
      drawEarthClod(target, 17, 89, 1.3);
      break;
    }
    case "howlRings": {
      // 2 anéis sônicos finos e elegantes (1-2px, arcos mais abertos sem parecer Wi-Fi grosso!)
      const ox = 86, oy = 25;
      const drawThinArc = (rx, ry, a0, a1, cOuter, cCore, skipCenter = false) => {
        const steps = 48;
        for (let i = 0; i <= steps; i++) {
          const u = i / steps;
          if (skipCenter && u > 0.45 && u < 0.55) continue;
          const a = P.lerp(a0, a1, u);
          const px = ox + Math.cos(a) * rx;
          const py = oy + Math.sin(a) * ry;
          const thick = Math.sin(u * Math.PI);
          if (thick > 0.25) {
            psetSafe(target, px + 0.5, py, cOuter);
            psetSafe(target, px - 0.5, py, cOuter);
          }
          psetSafe(target, px, py, thick > 0.42 ? cCore : cOuter);
        }
      };
      // Interno âmbar-ouro fino
      drawThinArc(13, 10, -2.05, 0.90, C.am2, C.hot);
      // Externo prata-gelo amplo e leve
      drawThinArc(24, 17, -2.15, 0.96, C.m1, C.m2);
      // Micro-fagulhas harmônicas
      psetSafe(target, 104, 12, C.am3);
      psetSafe(target, 105, 11, C.hot);
      psetSafe(target, 112, 23, C.m2);
      psetSafe(target, 113, 23, C.hot);
      break;
    }
    case "telegraphGlint": {
      const eye = xform(pose.head[0], pose.head[1], pose.headAng, 4.5, -2.4);
      drawGlintStar(target, Math.round(eye[0]), Math.round(eye[1]), 10, 9, C.hot, C.am3, C.am1);
      const fang = xform(pose.head[0], pose.head[1], pose.headAng, 13.8, 5.2);
      drawGlintStar(target, Math.round(fang[0]), Math.round(fang[1]), 4, 4, C.hot, C.iv1, C.am2);
      // Risco de tensão rasteiro sob as garras (sem bolota marrom!)
      drawThickLine(target, 81, 102, 93, 99, 0.9, C.e2);
      drawThickLine(target, 74, 101, 86, 100, 0.75, C.e1);
      drawEarthClod(target, 96, 95, 1.3);
      drawEarthClod(target, 16, 95, 1.3);
      break;
    }
    case "pounceSmear": {
      // 3 arcos curvos finos e BEM SEPARADOS (zero banana laranja!) com fio frontal #fff6e0/#ffd84a
      const drawClawRibbon = (cx, cy, r, a0, a1, cRim, cMid, cEdge) => {
        const steps = 40;
        for (let i = 0; i <= steps; i++) {
          const u = i / steps;
          const a = P.lerp(a0, a1, u);
          const taper = Math.pow(Math.sin(u * Math.PI), 0.85);
          const nx = Math.cos(a), ny = Math.sin(a);
          const bx = cx + nx * r;
          const by = cy + ny * r;
          // Corpo fino atrás
          if (taper > 0.35) psetSafe(target, bx - nx * 1.4, by - ny * 1.4, cRim);
          if (taper > 0.20) psetSafe(target, bx - nx * 0.7, by - ny * 0.7, cMid);
          // Fio frontal luminoso contínuo
          psetSafe(target, bx, by, taper > 0.28 ? cEdge : cMid);
        }
      };
      drawClawRibbon(89, 73, 18, -1.10, 0.62, C.am0, C.am2, C.hot);
      drawClawRibbon(93, 75, 22, -1.04, 0.58, C.am1, C.am3, C.hot);
      drawClawRibbon(97, 77, 25, -0.94, 0.54, C.am0, C.am2, C.am3);
      // Linhas de velocidade alinhadas ao bote mais baixo
      drawThickLine(target, 6, 62, 20, 62, 0.8, C.m1);
      drawThickLine(target, 8, 72, 22, 72, 0.7, C.m2);
      drawThickLine(target, 11, 81, 24, 81, 0.6, C.m0);
      break;
    }
    case "crossSlashImpact": {
      // 3 LÂMINAS DE GARRA afiadas nas pontas (curva Bezier crescente!) c/ núcleo contínuo #fff6e0->#ffd84a->#ff9c3c->#ff6a2c->#c44729
      const drawBlade = (p0, p1, p2, maxHalfW) => {
        const steps = 64;
        const bez = (t) => {
          const mt = 1 - t;
          return [
            mt * mt * p0[0] + 2 * mt * t * p1[0] + t * t * p2[0],
            mt * mt * p0[1] + 2 * mt * t * p1[1] + t * t * p2[1],
          ];
        };
        const tan = (t) => [
          2 * (1 - t) * (p1[0] - p0[0]) + 2 * t * (p2[0] - p1[0]),
          2 * (1 - t) * (p1[1] - p0[1]) + 2 * t * (p2[1] - p1[1]),
        ];
        // Camadas contínuas em fita poligonal (zero bolinhas!)
        const layers = [
          { wm: 1.00, col: C.am0 },
          { wm: 0.74, col: C.am1 },
          { wm: 0.50, col: C.am2 },
          { wm: 0.30, col: C.am3 },
          { wm: 0.14, col: C.hot },
        ];
        for (const L of layers) {
          const left = [], right = [];
          for (let i = 0; i <= steps; i++) {
            const u = i / steps;
            const [px, py] = bez(u);
            const [tx, ty] = tan(u);
            const tl = Math.hypot(tx, ty) || 1;
            const nx = -ty / tl, ny = tx / tl;
            // Taper afiado até 0 nas duas pontas!
            const hw = maxHalfW * L.wm * Math.pow(Math.sin(u * Math.PI), 1.15);
            left.push([px + nx * hw, py + ny * hw]);
            right.push([px - nx * hw, py - ny * hw]);
          }
          drawPoly(target, [...left, ...right.reverse()], L.col);
        }
        // Fio incandescente central contínuo de ponta a ponta
        for (let i = 1; i < steps; i++) {
          const u = i / steps;
          const [px, py] = bez(u);
          psetSafe(target, px, py, u > 0.12 && u < 0.88 ? C.hot : C.am3);
        }
      };

      // 3 rasgos curvos diagonais paralelos e bem separados!
      drawBlade([115, 34], [102, 56], [85, 79], 3.1);
      drawBlade([122, 43], [107, 68], [91, 93], 3.6);
      drawBlade([123, 62], [113, 80], [101, 97], 2.7);

      // Torrões irregulares saltando em diagonal (zero trapézio reto no chão!)
      drawPoly(target, [[89, 102], [91, 99], [94, 100], [93, 103]], C.e1);
      drawPoly(target, [[98, 96], [101, 94], [102, 97], [99, 98]], C.e0);
      drawPoly(target, [[106, 90], [109, 89], [110, 92], [107, 92]], C.e2);
      drawPoly(target, [[113, 85], [116, 84], [117, 87], [114, 87]], C.e1);
      drawPoly(target, [[70, 101], [72, 98], [75, 99], [74, 102]], C.e2);
      drawPoly(target, [[116, 99], [119, 97], [120, 100], [117, 101]], C.e0);
      // Fagulhas afiadas escapando das pontas das garras
      psetSafe(target, 118, 36, C.hot);
      psetSafe(target, 119, 37, C.am3);
      psetSafe(target, 96, 46, C.am3);
      psetSafe(target, 97, 45, C.hot);
      break;
    }
    case "brakeBreath": {
      // Pedrinhas irregulares saltando atrás da freada (sem barra marrom reta!)
      drawPoly(target, [[86, 102], [88, 99], [90, 100], [89, 103]], C.e1);
      drawPoly(target, [[92, 98], [94, 96], [96, 97], [95, 99]], C.e2);
      drawPoly(target, [[98, 94], [100, 93], [101, 95], [99, 96]], C.e0);
      drawPoly(target, [[72, 102], [74, 100], [76, 101], [75, 103]], C.e1);
      // 2 pequenas volutas orgânicas de vapor dissipando perto das narinas (zero peixe sólido!)
      const m = xform(pose.head[0], pose.head[1], pose.headAng, 17.5, 1.0);
      const bx = m[0], by = m[1];
      // Voluta 1 (mais próxima, pequena espiral)
      drawDisc(target, bx + 4, by + 1, 1.4, C.m1);
      drawDisc(target, bx + 6, by + 0, 1.0, C.m2);
      psetSafe(target, bx + 3, by + 2, C.m0);
      psetSafe(target, bx + 8, by - 1, C.m2);
      // Voluta 2 (menor, subindo/dissipando)
      drawDisc(target, bx + 11, by - 3, 1.1, C.m0);
      psetSafe(target, bx + 12, by - 4, C.m1);
      psetSafe(target, bx + 13, by - 5, C.m2);
      break;
    }
    case "hurtImpact": {
      drawGlintStar(target, 64, 62, 11, 9, C.hot, C.am3, C.am1);
      drawThickLine(target, 57, 56, 52, 50, 0.85, C.am2);
      drawThickLine(target, 70, 56, 76, 49, 0.85, C.am2);
      drawDustCloud(target, 29, 100, 3.0, C.e1, C.e2, C.m0);
      break;
    }
    default:
      break;
  }
};

// ─── Renderizador de quadro ───
const renderFrame = (q) => {
  const pose = getPose(q);
  const frame = newBuf();

  // Camada 0: cauda fluida atrás da garupa
  const tail = newBuf();
  drawTail(tail, pose.tailPts);
  stampLayer(frame, tail);

  // Camada 1: patas de fundo (1 degrau mais escuras, sem anel de junta!)
  const farHind = newBuf();
  drawHindLeg(farHind, [pose.hip[0] - 2, pose.hip[1] + 2], [pose.bh[0], pose.bh[1]], true, pose.bh[2], pose.hindMode);
  stampLayer(frame, farHind, { crease: true, minCreaseY: pose.hip[1] + 9 });

  const farFront = newBuf();
  drawFrontLeg(farFront, [pose.shldr[0] - 1, pose.shldr[1] + 3], [pose.bf[0], pose.bf[1]], true, pose.bf[2]);
  stampLayer(frame, farFront, { crease: true, minCreaseY: pose.shldr[1] + 11 });

  // Camada 2: juba de trás (silhueta eriçada + volume peitoral!)
  const maneBack = newBuf();
  drawManeLayer(maneBack, pose, false);
  stampLayer(frame, maneBack);

  // Camada 3: orelha de fundo
  const farEar = newBuf();
  drawHead(farEar, pose, true);
  stampLayer(frame, farEar);

  // Camada 4: torso musculoso profundo (funde suavemente!)
  const torso = newBuf();
  drawTorso(torso, pose);
  stampLayer(frame, torso, { crease: false });

  // Camada 5: patas próximas — sem anel preto no topo da coxa/ombro! Só vinco sutil abaixo da linha do peito/barriga!
  const nearHind = newBuf();
  drawHindLeg(nearHind, [pose.hip[0] + 1, pose.hip[1] + 1], [pose.nh[0], pose.nh[1]], false, pose.nh[2], pose.hindMode);
  stampLayer(frame, nearHind, { crease: true, minCreaseY: pose.hip[1] + 8, onlyLeftEdge: true });

  const nearFront = newBuf();
  drawFrontLeg(nearFront, [pose.shldr[0] + 1, pose.shldr[1] + 2], [pose.nf[0], pose.nf[1]], false, pose.nf[2]);
  stampLayer(frame, nearFront, { crease: true, minCreaseY: pose.shldr[1] + 10, onlyLeftEdge: true });

  // Camada 6: juba frontal em cascata (abraça ombro/peitoral suavizando a junta do membro dianteiro!)
  const maneFront = newBuf();
  drawManeLayer(maneFront, pose, true);
  stampLayer(frame, maneFront, { crease: false });

  // Camada 7: cabeça lupina detalhada (sem crease cortando a garganta no uivo Q11!)
  const head = newBuf();
  drawHead(head, pose, false);
  stampLayer(frame, head, { crease: pose.vfx !== "howlRings", minCreaseY: pose.head[1] + 2, onlyLeftEdge: true });

  // Camada 8: VFX exclusivos
  const vfx = newBuf();
  drawVfx(vfx, pose);
  stampLayer(frame, vfx);

  // Polimento final: despeckle + contorno #2a1b33 in-place
  despeckle4(frame, 4);
  applyOutlineInPlace(frame, C.tinta);
  despeckle4(frame, 2);

  return frame;
};

// ─── Blit / Vitrine / GIF / Auditoria ───
const blitAlpha = (dst, src, ox, oy, scale = 1) => {
  for (let y = 0; y < src.h; y++) {
    for (let x = 0; x < src.w; x++) {
      const c = src.px[y * src.w + x];
      if (!(c >>> 24)) continue;
      if (scale === 1) {
        const dx = ox + x, dy = oy + y;
        if (dx >= 0 && dx < dst.w && dy >= 0 && dy < dst.h) dst.px[dy * dst.w + dx] = c;
      } else {
        for (let sy = 0; sy < scale; sy++) {
          const dy = oy + y * scale + sy;
          if (dy < 0 || dy >= dst.h) continue;
          for (let sx = 0; sx < scale; sx++) {
            const dx = ox + x * scale + sx;
            if (dx >= 0 && dx < dst.w) dst.px[dy * dst.w + dx] = c;
          }
        }
      }
    }
  }
};

const loadOldFrame0 = () => {
  const { execFileSync } = require("node:child_process");
  const py = `
import sys
from PIL import Image
im = Image.open(sys.argv[1]).convert('RGBA').crop((0,0,80,80))
sys.stdout.buffer.write(im.tobytes())
`;
  const raw = execFileSync("/home/gabedsam01/.local/bin/uv", ["run", "--with", "pillow", "python3", "-c", py, ANTES_PATH], {
    maxBuffer: 4 * 1024 * 1024,
  });
  const buf = new P.Buf(80, 80);
  for (let i = 0; i < 80 * 80; i++) {
    const r = raw[i * 4], g = raw[i * 4 + 1], b = raw[i * 4 + 2], a = raw[i * 4 + 3];
    buf.px[i] = a > 127 ? ((0xff000000 | (b << 16) | (g << 8) | r) >>> 0) : 0;
  }
  return buf;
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
    stats.push({ q, x0, y0, x1, y1, w: x1 - x0 + 1, h: y1 - y0 + 1, ymax: y1, sola: H - y1 });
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

const buildVitrine = (frames, oldF0, q0Stat) => {
  const scale = 3;
  const cellW = W * scale;
  const cellH = H * scale + 30;
  const cols = 3;
  const vw = cols * cellW;

  const headerH = 56;
  const rowCompareY = headerH;
  const rowAtk1Y = rowCompareY + cellH;
  const rowAtk2Y = rowAtk1Y + cellH;
  const rowGalY = rowAtk2Y + cellH;
  const row1xY = rowGalY + cellH;
  const vh = row1xY + 34 + H * 2 + 16;

  const vit = new P.Buf(vw, vh);
  vit.clear(C.bg1);

  P.text(vit, 20, 14, "LOBO ALFA - PREVIEW FORJA V4 (MINICHEFE QUADRUPEDE 128X128 3X)", C.am3, 2);
  P.text(vit, 20, 34, "ANTES 33X24 VS DEPOIS Q0 + BOTE DO ALFA Q10-Q15 + GALOPE Q4/Q6/Q8 + Q16 + 1X REAL", C.m1, 1);
  vit.line(0, 52, vw, 52, C.am2, 2);

  const drawCell = (label, buf, col, y, bg, colTxt, note = "") => {
    const ox = col * cellW;
    vit.rect(ox, y, ox + cellW, y + cellH, bg);
    const sy = y + 30 + Y_SOLA * scale;
    vit.line(ox + 12, sy, ox + cellW - 12, sy, C.bg3, 2);
    blitAlpha(vit, buf, ox, y + 30, scale);
    vit.rect(ox, y, ox + cellW, y + 28, C.tinta);
    P.text(vit, ox + 10, y + 8, label, colTxt, 2);
    if (note) P.text(vit, ox + cellW - P.textWidth(note, 1) - 10, y + cellH - 12, note, C.m0, 1);
    vit.line(ox, y, ox + cellW - 1, y, C.tinta, 2);
    vit.line(ox, y, ox, y + cellH - 1, C.tinta, 2);
  };

  const ox0 = 0;
  vit.rect(ox0, rowCompareY, ox0 + cellW, rowCompareY + cellH, C.bg2);
  const sy0 = rowCompareY + 30 + Y_SOLA * scale;
  vit.line(ox0 + 12, sy0, ox0 + cellW - 12, sy0, C.bg3, 2);
  blitAlpha(vit, oldF0, ox0 + Math.floor((cellW - 80 * scale) / 2), sy0 - 70 * scale, scale);
  vit.rect(ox0, rowCompareY, ox0 + cellW, rowCompareY + 28, C.tinta);
  P.text(vit, ox0 + 10, rowCompareY + 8, "ANTES (33X24 EM 80X80)", C.m0, 2);
  vit.line(ox0, rowCompareY, ox0, rowCompareY + cellH - 1, C.tinta, 2);

  drawCell("DEPOIS Q0 ESPREITA (3X)", frames[0], 1, rowCompareY, C.bg1, C.hot, `${q0Stat.w}X${q0Stat.h}PX / YMAX=${q0Stat.ymax}`);
  drawCell("Q16 DANO - RECUO", frames[16], 2, rowCompareY, C.bg2, C.am1, "SOLA 24");

  drawCell("Q10 RECOLHE - MOLA", frames[10], 0, rowAtk1Y, C.bg1, C.am2);
  drawCell("Q11 CARREGA - UIVO ALFA", frames[11], 1, rowAtk1Y, C.bg2, C.am3);
  drawCell("Q12 AVISO - GLINT OURO", frames[12], 2, rowAtk1Y, C.bg1, C.hot);
  drawCell("Q13 BOTE AEREO - SMEAR", frames[13], 0, rowAtk2Y, C.bg2, C.hot, "AEREO");
  drawCell("Q14 IMPACTO - 3 GARRAS", frames[14], 1, rowAtk2Y, C.bg1, C.am3);
  drawCell("Q15 VOLTA - BAFORADA", frames[15], 2, rowAtk2Y, C.bg2, C.m2);

  drawCell("Q4 GALOPE - ARCO", frames[4], 0, rowGalY, C.bg1, C.m2);
  drawCell("Q6 GALOPE - AEREO", frames[6], 1, rowGalY, C.bg2, C.am2, "AEREO");
  drawCell("Q8 GALOPE - POUSO", frames[8], 2, rowGalY, C.bg1, C.m2);

  vit.rect(0, row1xY, vw, vh, C.tinta);
  P.text(vit, 16, row1xY + 10, "FOLHA COMPLETA 1X REAL - 17 QUADROS 128X128 (SOLA 24 / LINHA Y=104)", C.am3, 2);
  for (let q = 0; q < FRAMES; q++) {
    const r = q < 9 ? 0 : 1;
    const c = q < 9 ? q : q - 9;
    const ox = c * W;
    const oy = row1xY + 34 + r * H;
    vit.rect(ox, oy, ox + W, oy + H, (q + r) % 2 === 0 ? C.bg1 : C.bg2);
    vit.line(ox, oy + Y_SOLA, ox + W - 1, oy + Y_SOLA, C.bg3, 1);
    blitAlpha(vit, frames[q], ox, oy, 1);
    P.text(vit, ox + 3, oy + 3, `Q${q}`, q >= 10 && q <= 15 ? C.am2 : C.m1, 1);
  }
  return vit;
};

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
    buf.line(0, 44, SW, 44, e.accent || C.am2, 2);
    P.text(buf, 12, 8, e.phase, e.col || C.am3, 2);
    P.text(buf, 12, 26, `Q${String(e.q).padStart(2, "0")} ${e.sub || ""}`.trim(), C.m2, 2);
    if (e.badge) {
      const bw = P.textWidth(e.badge, 2);
      buf.rect(SW - bw - 20, 7, SW - 8, 23, C.am0);
      P.text(buf, SW - bw - 14, 10, e.badge, C.hot, 2);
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
  console.log("=== AUDITORIA FORJA V2: LOBO ALFA (CANDIDATO) ===");
  console.log(`dim: ${rep.dim} | frames: ${rep.frames} | colors: ${rep.colors}`);
  console.log(`q0 bbox: x=${rep.q0.x0}..${rep.q0.x1} y=${rep.q0.y0}..${rep.q0.y1} -> ${rep.q0.w}x${rep.q0.h}px (ymax=${rep.q0.ymax}, sola=${rep.q0.sola})`);
  console.log(`outline #2a1b33: ${rep.outlinePct}% (bad=${rep.badOutline})`);
  console.log(`speckle_4: ${rep.speckle4Pct}% | speckle_8: ${rep.speckle8Pct}%`);
  console.log(`partial_alpha: ${rep.partialAlpha}`);
  console.log(`edge_clips: ${JSON.stringify(rep.edgeClips)}`);
  console.log(`exact_dups: ${JSON.stringify(rep.exactDups)}`);
  console.log(`forbidden: ${JSON.stringify(rep.forbidden)}`);
  console.log(`darker_than_tinta: ${JSON.stringify(rep.darkerThanTinta)}`);
  console.log("palette:", rep.palette.join(", "));
  for (const s of rep.stats) {
    console.log(`  q${String(s.q).padStart(2, "0")}: x=${String(s.x0).padStart(3)}..${String(s.x1).padStart(3)} y=${String(s.y0).padStart(3)}..${String(s.y1).padStart(3)} (${s.w}x${s.h}) ymax=${s.ymax}`);
  }

  fs.writeFileSync(OUT_SHEET, P.png(sheet));

  const oldF0 = loadOldFrame0();
  fs.writeFileSync(OUT_VITRINE, P.png(buildVitrine(frames, oldF0, rep.q0)));

  const atkEntries = [
    { q: 0, ms: 300, phase: "ESPREITA", sub: "GUARDA", col: C.m2, accent: C.am2 },
    { q: 1, ms: 300, phase: "ESPREITA", sub: "RESPIRA", col: C.m2, accent: C.am2 },
    { q: 10, ms: 340, phase: "BOTE DO ALFA", sub: "RECOLHE", col: C.am2, accent: C.am1 },
    { q: 11, ms: 340, phase: "BOTE DO ALFA", sub: "UIVO ALFA", col: C.am3, accent: C.am1 },
    { q: 12, ms: 650, phase: "BOTE DO ALFA", sub: "AVISO/GLINT", col: C.hot, accent: C.am2 },
    { q: 13, ms: 180, phase: "BOTE DO ALFA", sub: "BOTE AEREO", col: C.hot, accent: C.am3 },
    { q: 14, ms: 620, phase: "BOTE DO ALFA", sub: "DILACERACAO", col: C.am3, accent: C.am2 },
    { q: 15, ms: 420, phase: "BOTE DO ALFA", sub: "BAFORADA", col: C.m2, accent: C.am0 },
    { q: 10, ms: 520, phase: "BOTE DO ALFA", sub: "RECOLHE", col: C.am2, accent: C.am0, badge: "0.5X LENTO" },
    { q: 11, ms: 520, phase: "BOTE DO ALFA", sub: "UIVO ALFA", col: C.am3, accent: C.am0, badge: "0.5X LENTO" },
    { q: 12, ms: 800, phase: "BOTE DO ALFA", sub: "AVISO/GLINT", col: C.hot, accent: C.am0, badge: "0.5X LENTO" },
    { q: 13, ms: 420, phase: "BOTE DO ALFA", sub: "BOTE AEREO", col: C.hot, accent: C.am0, badge: "0.5X LENTO" },
    { q: 14, ms: 800, phase: "BOTE DO ALFA", sub: "DILACERACAO", col: C.am3, accent: C.am0, badge: "0.5X LENTO" },
    { q: 15, ms: 560, phase: "BOTE DO ALFA", sub: "BAFORADA", col: C.m2, accent: C.am0, badge: "0.5X LENTO" },
  ];
  const atkRes = buildStageGif(frames, atkEntries);
  fs.writeFileSync(OUT_ATK_GIF, atkRes.gif);

  const gallop = [4, 5, 6, 7, 8, 9];
  const animEntries = [
    ...[0, 1, 2, 3, 0, 1, 2, 3].map((q) => ({ q, ms: 280, phase: "1. ESPREITA", sub: "IDLE", col: C.m2, accent: C.am2 })),
    ...[...gallop, ...gallop].map((q) => ({
      q, ms: 180, phase: "2. GALOPE",
      sub: (q === 6 || q === 7) ? "AEREO" : q === 8 ? "POUSO" : "FLEXAO",
      col: C.am2, accent: C.am1,
    })),
    { q: 10, ms: 340, phase: "3. BOTE DO ALFA", sub: "RECOLHE", col: C.am2, accent: C.am1 },
    { q: 11, ms: 340, phase: "3. BOTE DO ALFA", sub: "UIVO ALFA", col: C.am3, accent: C.am1 },
    { q: 12, ms: 620, phase: "3. BOTE DO ALFA", sub: "AVISO/GLINT", col: C.hot, accent: C.am2 },
    { q: 13, ms: 180, phase: "3. BOTE DO ALFA", sub: "BOTE AEREO", col: C.hot, accent: C.am3 },
    { q: 14, ms: 620, phase: "3. BOTE DO ALFA", sub: "DILACERACAO", col: C.am3, accent: C.am2 },
    { q: 15, ms: 420, phase: "3. BOTE DO ALFA", sub: "BAFORADA", col: C.m2, accent: C.am0 },
    { q: 0, ms: 300, phase: "1. ESPREITA", sub: "PAUSA", col: C.m2, accent: C.am2 },
    { q: 10, ms: 340, phase: "3. BOTE DO ALFA", sub: "RECOLHE", col: C.am2, accent: C.am0, badge: "REPLAY" },
    { q: 11, ms: 340, phase: "3. BOTE DO ALFA", sub: "UIVO ALFA", col: C.am3, accent: C.am0, badge: "REPLAY" },
    { q: 12, ms: 620, phase: "3. BOTE DO ALFA", sub: "AVISO/GLINT", col: C.hot, accent: C.am0, badge: "REPLAY" },
    { q: 13, ms: 180, phase: "3. BOTE DO ALFA", sub: "BOTE AEREO", col: C.hot, accent: C.am0, badge: "REPLAY" },
    { q: 14, ms: 620, phase: "3. BOTE DO ALFA", sub: "DILACERACAO", col: C.am3, accent: C.am0, badge: "REPLAY" },
    { q: 15, ms: 420, phase: "3. BOTE DO ALFA", sub: "BAFORADA", col: C.m2, accent: C.am0, badge: "REPLAY" },
    { q: 16, ms: 950, phase: "4. DANO", sub: "RECUO", col: C.am1, accent: C.am0 },
    { q: 0, ms: 450, phase: "1. ESPREITA", sub: "RECUPERA", col: C.m2, accent: C.am2 },
  ];
  const animRes = buildStageGif(frames, animEntries);
  fs.writeFileSync(OUT_ANIM_GIF, animRes.gif);

  console.log(`gif_atk: ${atkRes.totalMs}ms (${OUT_ATK_GIF})`);
  console.log(`gif_anim: ${animRes.totalMs}ms (${OUT_ANIM_GIF})`);

  const airborne = new Set([6, 7, 13]);
  const fails = [];
  if (rep.colors > 28) fails.push(`colors=${rep.colors} > 28`);
  if (rep.badOutline > 0) fails.push(`badOutline=${rep.badOutline}`);
  if (rep.partialAlpha > 0) fails.push(`partialAlpha=${rep.partialAlpha}`);
  if (rep.edgeClips.length > 0) fails.push(`edgeClips=${rep.edgeClips.join(",")}`);
  if (rep.exactDups.length > 0) fails.push(`exactDups=${JSON.stringify(rep.exactDups)}`);
  if (rep.forbidden.length > 0) fails.push(`forbidden=${rep.forbidden.join(",")}`);
  if (rep.darkerThanTinta.length > 0) fails.push(`darkerThanTinta=${rep.darkerThanTinta.join(",")}`);
  if (parseFloat(rep.speckle4Pct) >= 1.5) fails.push(`speckle4=${rep.speckle4Pct}% >= 1.5%`);
  if (atkRes.totalMs < 4500) fails.push(`gif_atk=${atkRes.totalMs}ms < 4500ms`);
  if (animRes.totalMs < 9500) fails.push(`gif_anim=${animRes.totalMs}ms < 9500ms`);
  for (const s of rep.stats) {
    if (!airborne.has(s.q) && s.ymax !== Y_SOLA) fails.push(`q${s.q}.ymax=${s.ymax} != ${Y_SOLA}`);
    if (airborne.has(s.q) && s.ymax >= Y_SOLA) fails.push(`q${s.q}.ymax=${s.ymax} deveria ser aereo (<${Y_SOLA})`);
  }
  if (fails.length > 0) {
    console.error("INVARIANTES FALHARAM:", fails.join(" | "));
    process.exitCode = 1;
  } else {
    console.log("TODAS AS INVARIANTES PASSARAM 100%!");
  }
};

main();
