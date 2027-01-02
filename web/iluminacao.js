// Motor de iluminação em 3 climas, sombras volumétricas procedurais acompanhando o Sol,
// nuvens em movimento e luzes regionais coloridas. Zero dependências, zero BigInt.
import { azar, tela as novaTela } from './pintura.js';

export const CICLO_DIA_MS = 1_200_000; // 20 minutos: 0h meia-noite, 6h amanhecer, 12h meio-dia, 18h fim de tarde

const smooth = (a, b, x) => {
  const t = Math.max(0, Math.min(1, (x - a) / (b - a)));
  return t * t * (3 - 2 * t);
};
const lerp = (a, b, t) => a + (b - a) * t;
const clamp = (v, a, b) => (v < a ? a : v > b ? b : v);

/**
 * Parâmetros físicos contínuos do Sol/Lua para qualquer hora do vale (0..24).
 * sx, sy: vetor de projeção de sombra no chão por pixel de altura.
 */
export function parametrosSol(agoraMs = Date.now(), horaFixa = null) {
  const ms = Number.isFinite(agoraMs) ? agoraMs : Date.now();
  const h = Number.isFinite(horaFixa)
    ? ((horaFixa % 24) + 24) % 24
    : (((ms / CICLO_DIA_MS) % 1) + 1) % 1 * 24;

  let sx, sy, shadowAlpha, ambR, ambG, ambB, shR, shG, shB;
  let nightFactor, goldenFactor, windowOn, cloudStrength, rotulo;

  if (h >= 3.0 && h <= 21.0) {
    const u = (h - 3.0) / 18; // 0 amanhecer (Leste) -> 0.5 meio-dia -> 1 pôr do sol (Oeste)
    const elevRad = (15 + 52 * Math.sin(u * Math.PI)) * (Math.PI / 180);
    const az = (u - 0.42) * Math.PI * 0.96;
    const lenScale = Math.min(1.85, 0.72 / Math.max(0.32, Math.tan(elevRad)));
    sx = Math.sin(az) * lenScale * 1.25;
    sy = (0.34 + 0.24 * Math.abs(Math.sin(az))) * Math.min(1.25, lenScale * 0.78 + 0.35);

    const twilight = Math.max(0, (0.075 - u) / 0.075) ** 1.5 + Math.max(0, (u - 0.925) / 0.075) ** 1.5;
    nightFactor = Math.min(1, twilight);

    // Sombra e dourado chegam exatamente a 0 no horizonte para a troca Sol <-> Lua nunca saltar
    const horizonte = smooth(0, 0.06, u) * smooth(0, 0.06, 1 - u);

    const sunsetG = Math.exp(-(((u - 0.833) / 0.095) ** 2));
    const sunriseG = Math.exp(-(((u - 0.14) / 0.08) ** 2)) * 0.65;
    goldenFactor = Math.min(1, sunsetG + sunriseG) * (1 - nightFactor) * horizonte;

    const dr = 255, dg = lerp(253, 214, goldenFactor), db = lerp(248, 174, goldenFactor);
    ambR = lerp(dr, 142, nightFactor);
    ambG = lerp(dg, 144, nightFactor);
    ambB = lerp(db, 196, nightFactor);

    shR = lerp(0.46, 0.34, goldenFactor);
    shG = lerp(0.42, 0.24, goldenFactor);
    shB = lerp(0.65, 0.54, goldenFactor);
    shadowAlpha = (0.50 + 0.14 * goldenFactor) * (1 - nightFactor * 0.48) * horizonte;

    windowOn = Math.min(1, Math.max(nightFactor, sunsetG * 0.76 + sunriseG * 0.35));
    cloudStrength = (0.85 - 0.35 * goldenFactor) * (1 - nightFactor);
    rotulo = h < 9.5 ? 'Manhã' : h < 16.0 ? 'Dia' : h < 19.6 ? 'Fim de tarde' : 'Anoitecer';
  } else {
    const nh = ((h - 21.0) % 24 + 24) % 24;
    const nu = nh / 6;
    const luaFade = smooth(0, 0.10, nu) * smooth(0, 0.10, 1 - nu);
    const moonAz = (nu - 0.5) * 1.1;
    sx = -Math.sin(moonAz) * 0.55 - 0.28;
    sy = 0.36;

    nightFactor = 1;
    goldenFactor = 0;
    ambR = 142; ambG = 144; ambB = 196;
    shR = 0.42; shG = 0.36; shB = 0.58;
    shadowAlpha = 0.22 * luaFade;
    windowOn = 1;
    cloudStrength = 0;
    rotulo = 'Noite';
  }

  const mag = Math.max(1e-4, Math.hypot(sx, sy));
  const tintR = Math.round(clamp(shR * 255, 0, 255));
  const tintG = Math.round(clamp(shG * 255, 0, 255));
  const tintB = Math.round(clamp(shB * 255, 0, 255));

  return {
    hora: h,
    sx,
    sy,
    sunDirX: -sx / mag,
    sunDirY: -sy / mag,
    shadowAlpha,
    shadowTintCss: `rgb(${tintR},${tintG},${tintB})`,
    ambient: [ambR, ambG, ambB],
    nightFactor,
    goldenFactor,
    windowOn,
    cloudStrength,
    rotulo,
  };
}

// Paleta semântica das luzes noturnas e de fim de tarde: [núcleo, borda]
export const CORES_LUZ = {
  fogo_vila:       [[255, 206, 128], [248, 128, 56]],
  janela:          [[255, 212, 134], [242, 140, 64]],
  forja:           [[255, 178, 92],  [232, 86, 44]],
  fogo_goblin:     [[255, 186, 98],  [236, 96, 46]],
  lampiao_estrada: [[255, 214, 142], [236, 146, 72]],
  cristal_violeta: [[218, 188, 255], [138, 96, 236]],
  fenda_violeta:   [[208, 152, 246], [126, 74, 198]],
  fenda_chefe:     [[236, 178, 255], [164, 96, 224]],
  gelo:            [[186, 234, 255], [86, 162, 232]],
  gelo_chefe:      [[196, 240, 255], [92, 174, 242]],
  cinzas_chefe:    [[255, 172, 102], [208, 78, 58]],
  vagalume:        [[232, 242, 128], [148, 206, 98]],
  jogador:         [[255, 214, 152], [216, 152, 92]],
};

/** Escolhe a família de cor da luz de cenário conforme a peça e a região do vale. */
export function corLuzCenario(x, y, peca) {
  if (peca === 'cristais_estelita') return Math.hypot(x - 166, y - 162) < 28 ? 'fenda_violeta' : 'cristal_violeta';
  if (peca === 'fogueira_goblin' || peca === 'fogueira_goblin_alta') return 'fogo_goblin';
  if (Math.hypot(x - 31, y - 23) < 22) return 'gelo';
  if (Math.hypot(x - 116, y - 24) < 20) return peca === 'escora_brotada' ? 'cristal_violeta' : 'forja';
  if (Math.hypot(x - 166, y - 162) < 24) return 'fenda_violeta';
  if (Math.hypot(x - 80, y - 128) < 19) return 'vagalume';
  if (peca === 'lamparina') return 'lampiao_estrada';
  return 'fogo_vila';
}

/** Intensidade (0..1) de uma luz conforme sua categoria, horário e atmosfera da região. */
function forcaLuz(corKey, janela, sol, arBrilho) {
  if (janela || corKey === 'lampiao_estrada') return Math.max(sol.windowOn, arBrilho * 0.45);
  if (corKey === 'fogo_vila' || corKey === 'forja') return Math.max(sol.windowOn, arBrilho * 0.65, 0.24);
  if (corKey === 'fogo_goblin') return Math.max(sol.windowOn, arBrilho * 0.6, 0.2);
  if (corKey === 'cristal_violeta' || corKey === 'fenda_violeta' || corKey === 'fenda_chefe') {
    return Math.max(sol.nightFactor, arBrilho, 0.42);
  }
  if (corKey === 'gelo' || corKey === 'gelo_chefe') return Math.max(sol.nightFactor, arBrilho * 0.85, 0.34);
  if (corKey === 'cinzas_chefe') return Math.max(sol.nightFactor, arBrilho * 0.85, 0.36);
  if (corKey === 'vagalume') return Math.max(sol.nightFactor * 0.95, sol.goldenFactor * 0.45, arBrilho * 0.3);
  return Math.max(sol.nightFactor, arBrilho * 0.4);
}

// Sprites pré-assados para as 13 famílias de luz (elimina createRadialGradient por quadro).
const TAM_LUZ = 64;
const spritesLuz = Object.create(null);
const spritesBloom = Object.create(null);
function obterSpriteLuz(corKey) {
  const cached = spritesLuz[corKey];
  if (cached) return cached;
  const [cIn, cOut] = CORES_LUZ[corKey] ?? CORES_LUZ.fogo_vila;
  const c = novaTela(TAM_LUZ, TAM_LUZ), ctx = c.getContext('2d');
  const r = TAM_LUZ * 0.5;
  const grad = ctx.createRadialGradient(r, r, 0, r, r, r);
  grad.addColorStop(0, `rgba(${cIn[0]},${cIn[1]},${cIn[2]},1)`);
  grad.addColorStop(0.55, `rgba(${cOut[0]},${cOut[1]},${cOut[2]},0.42)`);
  grad.addColorStop(1, `rgba(${cOut[0]},${cOut[1]},${cOut[2]},0)`);
  ctx.fillStyle = grad;
  ctx.fillRect(0, 0, TAM_LUZ, TAM_LUZ);
  spritesLuz[corKey] = c;
  return c;
}
function obterSpriteBloom(corKey) {
  const cached = spritesBloom[corKey];
  if (cached) return cached;
  const [cIn, cOut] = CORES_LUZ[corKey] ?? CORES_LUZ.fogo_vila;
  const c = novaTela(TAM_LUZ, TAM_LUZ), ctx = c.getContext('2d');
  const r = TAM_LUZ * 0.5;
  const grad = ctx.createRadialGradient(r, r, 0, r, r, r);
  grad.addColorStop(0, `rgba(${cIn[0]},${cIn[1]},${cIn[2]},1)`);
  grad.addColorStop(1, `rgba(${cOut[0]},${cOut[1]},${cOut[2]},0)`);
  ctx.fillStyle = grad;
  ctx.fillRect(0, 0, TAM_LUZ, TAM_LUZ);
  spritesBloom[corKey] = c;
  return c;
}

// Faixa vertical 1×64 pré-assada para raios solares no fim de tarde (zero createLinearGradient por quadro).
let spriteRaio = null;
function obterSpriteRaio() {
  if (spriteRaio) return spriteRaio;
  const c = novaTela(1, 64), ctx = c.getContext('2d');
  const grad = ctx.createLinearGradient(0, 0, 0, 64);
  grad.addColorStop(0, 'rgba(255,198,124,0)');
  grad.addColorStop(0.5, 'rgba(255,198,124,1)');
  grad.addColorStop(1, 'rgba(255,198,124,0)');
  ctx.fillStyle = grad;
  ctx.fillRect(0, 0, 1, 64);
  spriteRaio = c;
  return c;
}

// Tile periódico de sombras de nuvens (128×128 sem emendas), gerado uma única vez.
let tileNuvens = null;
function obterTileNuvens() {
  if (tileNuvens) return tileNuvens;
  const N = 128, c = novaTela(N, N), g = c.getContext('2d'), im = g.createImageData(N, N), d = im.data;
  const ruidoPer = (x, y, freq, seed) => {
    const fx = (x / N) * freq, fy = (y / N) * freq;
    const x0 = Math.floor(fx), y0 = Math.floor(fy);
    const u = fx - x0, v = fy - y0;
    const su = u * u * (3 - 2 * u), sv = v * v * (3 - 2 * v);
    const x1 = (x0 + 1) % freq, y1 = (y0 + 1) % freq;
    const a = azar(x0 % freq, y0 % freq, seed), b = azar(x1, y0 % freq, seed);
    const e = azar(x0 % freq, y1, seed), f = azar(x1, y1, seed);
    return (a * (1 - su) + b * su) * (1 - sv) + (e * (1 - su) + f * su) * sv;
  };
  for (let y = 0; y < N; y++) for (let x = 0; x < N; x++) {
    const cl = ruidoPer(x, y, 4, 88) * 0.68 + ruidoPer(x, y, 8, 89) * 0.32;
    const m = clamp((cl - 0.54) / 0.24, 0, 1);
    const s = m * m * (3 - 2 * m);
    const p = (y * N + x) * 4;
    // Tintado em azul-ameixa suave para multiply
    d[p] = 186; d[p + 1] = 192; d[p + 2] = 234; d[p + 3] = Math.round(s * 255);
  }
  g.putImageData(im, 0, 0);
  tileNuvens = c;
  return c;
}

// Pontos suaves de brilho de vaga-lumes no Brejo Sussurrante (idênticos ao preview)
const VAGALUMES_BREJO = Array.from({ length: 12 }, (_, i) => {
  const ang = i * 2.39996, rad = 4.5 + (i % 4) * 3.8;
  return { x: 80 + Math.cos(ang) * rad, y: 128 + Math.sin(ang) * rad * 0.8, fase: i * 1.7 };
});

// Qualidade visual inicial conforme hardware/navegador (Chrome, Edge, Firefox, Safari, Samsung, Brave).
function qualidadeInicial() {
  if (typeof navigator === 'undefined') return 'alta';
  const mem = navigator.deviceMemory || 0;
  const cores = navigator.hardwareConcurrency || 0;
  if (mem > 0 && mem <= 2 && cores > 0 && cores <= 2) return 'baixa';
  const calmo = typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches;
  const toque = typeof matchMedia === 'function' && matchMedia('(hover: none)').matches;
  const telaPequena = typeof innerWidth === 'number' && innerWidth <= 900;
  const mobile = toque || (navigator.maxTouchPoints > 0 && telaPequena);
  if ((mem > 0 && mem <= 4) || (cores > 0 && cores <= 4) || mobile || calmo) return 'media';
  return 'alta';
}

export function criarMotorIluminacao() {
  // Buffer de sombras em escala 1× pixel-art (W/Z × H/Z)
  const sc = novaTela(1, 1), gs = sc.getContext('2d');
  // Lightmap opaco em baixa resolução (W/6 × H/6) e bloom emissivo (W/8 × H/8)
  const lc = novaTela(1, 1), gl = lc.getContext('2d', { alpha: false }) || lc.getContext('2d');
  const bc = novaTela(1, 1), gb = bc.getContext('2d');

  const qualidadePadrao = qualidadeInicial(); // 'alta' | 'media' | 'baixa'
  let qualidade = qualidadePadrao;
  let horaFixa = null;
  let sw = 1, sh = 1, oxW = 0, oyW = 0, curZ = 3, curSol = null, curMasmorra = false, desenhouSombra = false;

  const lerHoraUrl = () => {
    if (typeof location === 'undefined') return null;
    try {
      const h = new URLSearchParams(location.search).get('hora');
      if (h !== null && h !== '') { const n = Number(h); if (Number.isFinite(n)) return n; }
    } catch { /* sem URL */ }
    return null;
  };
  horaFixa = lerHoraUrl();

  function solAtual(agoraMs = Date.now()) {
    return parametrosSol(agoraMs, horaFixa);
  }

  function iniciarSombras(W, H, Z, ox, oy, sol, emMasmorra) {
    curZ = Z; curSol = sol; curMasmorra = emMasmorra; desenhouSombra = false;
    oxW = ox / Z; oyW = oy / Z;
    if (qualidade === 'baixa' || emMasmorra) {
      if (sc.width > 1 || sc.height > 1) { sc.width = 1; sc.height = 1; }
      sw = 1; sh = 1;
      return;
    }
    const nw = Math.max(1, Math.ceil(W / Z)), nh = Math.max(1, Math.ceil(H / Z));
    if (sc.width !== nw || sc.height !== nh) { sc.width = nw; sc.height = nh; }
    sw = nw; sh = nh;
    gs.setTransform(1, 0, 0, 1, 0, 0);
    gs.globalCompositeOperation = 'source-over';
    gs.globalAlpha = 1;
    gs.imageSmoothingEnabled = false;
    gs.clearRect(0, 0, sw, sh);
    gs.fillStyle = '#2a1b33';
  }

  /** Projeta sombras de penhascos (6) e muros (8) visíveis na direção do Sol, sem escurecer o topo de outros penhascos. */
  function sombrearPenhascos(chao, lado, x0, y0, x1, y1, blocoCarregado) {
    if (curMasmorra || qualidade === 'baixa' || !chao || !curSol) return;
    if (curSol.shadowAlpha <= 0.01) return;
    const em = (x, y) => (x < 0 || y < 0 || x >= lado || y >= lado ? 4 : chao[y * lado + x]);
    const ehAlto = t => t === 6 || t === 8;
    const ax0 = Math.max(0, Math.floor(x0) - 3), ay0 = Math.max(0, Math.floor(y0) - 3);
    const ax1 = Math.min(lado - 1, Math.ceil(x1) + 3), ay1 = Math.min(lado - 1, Math.ceil(y1) + 3);
    const sx = curSol.sx, sy = curSol.sy;

    // 1) Extrusão direcional adaptativa dos penhascos/muros de borda
    const passos = Math.max(2, Math.min(4, Math.ceil(Math.hypot(sx, sy) * 2.4)));
    let algum = false;
    for (let ty = ay0; ty <= ay1; ty++) {
      for (let tx = ax0; tx <= ax1; tx++) {
        if (blocoCarregado && !blocoCarregado(tx >> 4, ty >> 4)) continue;
        const t = chao[ty * lado + tx];
        if (!ehAlto(t)) continue;
        if (ehAlto(em(tx - 1, ty)) && ehAlto(em(tx + 1, ty)) && ehAlto(em(tx, ty - 1)) && ehAlto(em(tx, ty + 1))) continue;
        const alt = t === 6 ? 15 : 12;
        const bx = oxW + tx * 16, by = oyW + ty * 16;
        for (let k = 1; k <= passos; k++) {
          const f = (k / passos) * alt;
          gs.fillRect(Math.round(bx + sx * f), Math.round(by + sy * f), 16, 16);
        }
        algum = true;
      }
    }
    if (!algum) return;
    desenhouSombra = true;

    // 2) Recorta os topos dos próprios penhascos/muros agrupando corridas horizontais
    gs.globalCompositeOperation = 'destination-out';
    for (let ty = ay0; ty <= ay1; ty++) {
      const py = Math.round(oyW + ty * 16);
      const row = ty * lado;
      let runStart = -1;
      for (let tx = ax0; tx <= ax1; tx++) {
        if (ehAlto(chao[row + tx])) {
          if (runStart < 0) runStart = tx;
        } else if (runStart >= 0) {
          gs.fillRect(Math.round(oxW + runStart * 16), py, (tx - runStart) * 16, 16);
          runStart = -1;
        }
      }
      if (runStart >= 0) {
        gs.fillRect(Math.round(oxW + runStart * 16), py, (ax1 - runStart + 1) * 16, 16);
      }
    }
    gs.globalCompositeOperation = 'source-over';
  }

  /** Sombra de contato AO oval no chão (em pixels de tela do jogo 1×, já somados a oxW/oyW). */
  function sombrearContato(cx, cy, rx, ry = rx * 0.36) {
    if (curMasmorra || qualidade === 'baixa' || !curSol || curSol.shadowAlpha <= 0.01) return;
    if (cx + rx < -8 || cx - rx > sw + 8 || cy + ry < -8 || cy - ry > sh + 8) return;
    gs.beginPath();
    gs.ellipse(cx, cy, rx, Math.max(1.8, ry), 0, 0, Math.PI * 2);
    gs.fill();
    desenhouSombra = true;
  }

  /**
   * Projeta a silhueta real de um sprite acompanhando o vetor solar (sx, sy).
   * Desenha img direto no buffer sc (finalizarSombras faz source-in em lote): zero canvas extra e zero WeakMap.
   */
  function sombrearSprite(img, sx, sy, w, h, destX, destY, baseY, vira = false, escalaH = 1.0, contatoRx = 0) {
    if (curMasmorra || qualidade === 'baixa') return;
    if (contatoRx > 0) sombrearContato(destX + w * 0.5, baseY, contatoRx, Math.min(6.5, contatoRx * 0.34));
    if (!curSol || curSol.shadowAlpha <= 0.01) return;
    if (!img || img.complete === false) return;
    const iw = img.naturalWidth || img.width || 0;
    const ih = img.naturalHeight || img.height || 0;
    if (!(iw > 0 && ih > 0)) return;
    const sxC = Math.max(0, Math.min(iw - 1, sx));
    const syC = Math.max(0, Math.min(ih - 1, sy));
    const wC = Math.min(w, iw - sxC);
    const vBase = Math.max(1, Math.min(h, ih - syC, Math.round(baseY - destY)));
    if (!(wC > 0 && vBase > 0)) return;

    const projX = curSol.sx * escalaH, projY = curSol.sy * escalaH;
    const alcX = Math.abs(projX) * vBase + w + 8;
    const alcY = Math.abs(projY) * vBase + h + 8;
    if (destX + alcX < 0 || destX - alcX > sw || baseY + alcY < 0 || baseY - alcY > sh) return;

    gs.save();
    gs.translate(destX + w * 0.5, baseY);
    gs.transform(1, 0, -projX, -projY, 0, 0);
    if (vira) gs.scale(-1, 1);
    gs.drawImage(img, sxC, syC, wC, vBase, -w * 0.5, -vBase, wC, vBase);
    gs.restore();
    desenhouSombra = true;
  }

  /** Aplica o buffer unificado de sombras sobre o terreno usando multiply roxo-ameixa (sem sobreposição dupla). */
  function finalizarSombras(g, W, H) {
    if (curMasmorra || qualidade === 'baixa' || !desenhouSombra || !curSol) return;
    const alfa = curSol.shadowAlpha;
    if (alfa <= 0.01) return;
    gs.globalCompositeOperation = 'source-in';
    gs.fillStyle = curSol.shadowTintCss;
    gs.fillRect(0, 0, sw, sh);
    gs.globalCompositeOperation = 'source-over';

    g.save();
    g.globalCompositeOperation = 'multiply';
    g.globalAlpha = alfa;
    g.imageSmoothingEnabled = false;
    g.drawImage(sc, 0, 0, sw, sh, 0, 0, sw * curZ, sh * curZ);
    g.restore();
  }

  /** Sombras suaves de nuvens cruzando os campos abertos durante o dia (API mantida para compatibilidade). */
  function desenharNuvens(g, t, ox, oy, W, H, Z, sol, calmo) {
    if (curMasmorra || qualidade === 'baixa' || sol.cloudStrength <= 0.02) return;
    const tile = obterTileNuvens();
    const esc = Math.max(2, Math.round(Z * 3.4));
    const step = tile.width * esc;
    const drift = calmo ? 0 : (t / 1000);
    const px = (((ox + drift * 7 * Z) % step) + step) % step - step;
    const py = (((oy + drift * 2.5 * Z) % step) + step) % step - step;

    g.save();
    g.globalCompositeOperation = 'multiply';
    g.globalAlpha = Math.min(0.22, 0.19 * sol.cloudStrength);
    g.imageSmoothingEnabled = true;
    for (let y = py; y < H; y += step) {
      for (let x = px; x < W; x += step) g.drawImage(tile, x, y, step, step);
    }
    g.restore();
  }

  /** Raios solares diagonais discretos no Fim de Tarde, alinhados ao vetor do Sol. */
  function desenharRaiosSolares(g, t, W, H, sol, calmo, emMasmorra = curMasmorra) {
    if (emMasmorra || curMasmorra || qualidade !== 'alta' || calmo || sol.goldenFactor <= 0.15) return;
    const alfa = 0.075 * sol.goldenFactor;
    const ang = Math.atan2(sol.sy, sol.sx);
    const diag = Math.hypot(W, H);
    const desl = Math.sin(t / 7000) * 32;
    const raioImg = obterSpriteRaio();
    g.save();
    g.imageSmoothingEnabled = true;
    g.globalCompositeOperation = 'lighter';
    g.globalAlpha = alfa;
    g.translate(W * 0.5, H * 0.5);
    g.rotate(ang);
    for (let i = -2; i <= 2; i++) {
      const y = i * (diag * 0.19) + desl;
      const larg = diag * (i % 2 === 0 ? 0.085 : 0.055);
      g.drawImage(raioImg, -diag * 0.6, y - larg, diag * 1.2, larg * 2);
    }
    g.restore();
  }

  /**
   * Iluminação atmosférica em 3 climas + nuvens fundidas + luzes regionais coloridas + bloom emissivo sutil.
   * Mantém o dourado do jogador e o verde-água do Eco livres (desenhados depois desta etapa).
   */
  function desenharLuz(g, { t, W, H, Z, ox = 0, oy = 0, X, Y, ar, sol, mundo, casas, galerias, marcasVistas, luzesEnfeites = [], ent, pecaDaHistoria, luzesCenario, quadros, emMasmorra, calmo }) {
    const forca = ar?.forca ?? 0;
    const arBrilho = (ar?.brilho ?? 0) * forca;
    const temNuvens = !emMasmorra && qualidade !== 'baixa' && sol.cloudStrength > 0.02;

    const k = 6, w = Math.max(1, Math.ceil(W / k)), h = Math.max(1, Math.ceil(H / k));
    if (lc.width !== w || lc.height !== h) { lc.width = w; lc.height = h; }
    const usaBloom = qualidade === 'alta' && (emMasmorra || sol.nightFactor > 0.05 || sol.goldenFactor > 0.08 || arBrilho > 0.25);
    const kb = 8, wb = Math.max(1, Math.ceil(W / kb)), hb = Math.max(1, Math.ceil(H / kb));
    if (usaBloom) {
      if (bc.width !== wb || bc.height !== hb) { bc.width = wb; bc.height = hb; }
    } else if (bc.width > 1 || bc.height > 1) {
      bc.width = 1; bc.height = 1;
    }

    // Cor ambiente do momento (Dia / Fim de Tarde / Noite) combinada ao ar da região
    const amb = emMasmorra ? [232, 224, 240] : sol.ambient;
    const mr = Math.round(clamp(amb[0] * (1 + ((ar?.luz[0] ?? 255) / 255 - 1) * forca * 0.85), 0, 255));
    const mg = Math.round(clamp(amb[1] * (1 + ((ar?.luz[1] ?? 255) / 255 - 1) * forca * 0.85), 0, 255));
    const mb = Math.round(clamp(amb[2] * (1 + ((ar?.luz[2] ?? 255) / 255 - 1) * forca * 0.85), 0, 255));

    gl.globalCompositeOperation = 'source-over';
    gl.globalAlpha = 1;
    gl.fillStyle = `rgb(${mr},${mg},${mb})`;
    gl.fillRect(0, 0, w, h);

    // Sombras de nuvens fundidas no lightmap 1/36 px (elimina 1 passe multiply em tela cheia)
    if (temNuvens) {
      const tile = obterTileNuvens();
      const esc = Math.max(2, Math.round(Z * 3.4));
      const step = (tile.width * esc) / k;
      const drift = calmo ? 0 : (t / 1000);
      const px = ((((ox + drift * 7 * Z) / k) % step) + step) % step - step;
      const py = ((((oy + drift * 2.5 * Z) / k) % step) + step) % step - step;
      gl.globalCompositeOperation = 'multiply';
      gl.globalAlpha = Math.min(0.22, 0.19 * sol.cloudStrength);
      gl.imageSmoothingEnabled = true;
      for (let y = py; y < h; y += step) {
        for (let x = px; x < w; x += step) gl.drawImage(tile, x, y, step, step);
      }
      gl.globalAlpha = 1;
    }

    gl.globalCompositeOperation = 'lighter';

    let temLuz = false;
    let temBloom = false;
    if (usaBloom) {
      gb.globalCompositeOperation = 'source-over';
      gb.globalAlpha = 1;
      gb.clearRect(0, 0, wb, hb);
      gb.globalCompositeOperation = 'lighter';
    }

    const foco = (x, y, r, a, corKey = 'fogo_vila', janela = false) => {
      const ac = emMasmorra ? (corKey === 'jogador' ? 0.25 : 0.65) : forcaLuz(corKey, janela, sol, arBrilho);
      if (ac <= 0.02) return;
      const sx = X(x), sy = Y(y), R = r * 16 * Z;
      if (sx + R < 0 || sy + R < 0 || sx - R > W || sy - R > H) return;
      const aIn = Math.min(1, a * ac * 0.92);
      const cx = sx / k, cy = sy / k, rl = R / k;
      gl.globalAlpha = aIn;
      gl.drawImage(obterSpriteLuz(corKey), cx - rl, cy - rl, rl * 2, rl * 2);
      temLuz = true;

      // Bloom emissivo sutil nos núcleos mais brilhantes (sem lavar armaduras nem o combate)
      if (usaBloom && corKey !== 'jogador' && a * ac > 0.18) {
        const bMult = corKey === 'gelo_chefe' ? 0.11 : corKey === 'janela' ? 0.15 : 0.19;
        const ab = Math.min(0.28, a * ac * bMult);
        const bx = sx / kb, by = sy / kb, rb = (R * 0.52) / kb;
        gb.globalAlpha = ab;
        gb.drawImage(obterSpriteBloom(corKey), bx - rb, by - rb, rb * 2, rb * 2);
        temBloom = true;
      }
    };

    const pulso = (vel, fase = 0, amp = 0.14) => (calmo ? 0 : Math.sin(t / vel + fase) * amp);

    // 1) Estruturas (fogueiras e forjas)
    for (const s of mundo.estruturas) {
      if (s.tipo === 'fogueira') foco(s.x + 0.5, s.y + 0.5, 7.6 + pulso(140, s.x, 0.16), 0.88, 'fogo_vila');
      else if (s.tipo === 'forja') foco(s.x + 0.5, s.y + 0.5, 5.0 + pulso(160, s.y, 0.1), 0.82, 'forja');
    }

    // 2) Cenário fixo (tochas, lampiões, cristais de estelita, escoras brotadas)
    for (const q of mundo.cenario ?? []) {
      const l = luzesCenario[q.p];
      if (!l) continue;
      const cor = corLuzCenario(q.x + l[0], q.y + l[1], q.p);
      const flick = (q.p === 'tocha' || q.p === 'cristais_estelita') ? pulso(130, q.x * 1.7 + q.y, 0.12) : 0;
      foco(q.x + l[0], q.y + l[1], l[2] + flick, q.p === 'cristais_estelita' ? 0.78 : 0.72, cor);
    }

    // 3) Galerias acesas das Minas
    if (!emMasmorra) {
      for (const q of galerias) {
        const p = pecaDaHistoria(q.p, quadros);
        const l = luzesCenario[p];
        if (l) foco(q.x + l[0], q.y + l[1], l[2] + 0.6, 0.74, 'forja');
      }
    }

    // 4) Marcas da história e lamparinas de estrada (inclui fogueira goblin e lamparinas)
    const lado = mundo.lado;
    for (const [idx, p] of marcasVistas) {
      const l = luzesCenario[p];
      if (!l) continue;
      const mx = idx % lado, my = Math.floor(idx / lado);
      const cor = corLuzCenario(mx + l[0], my + l[1], p);
      const flick = p === 'fogueira_goblin' || p === 'fogueira_goblin_alta' ? pulso(120, mx, 0.18) : 0;
      foco(mx + l[0], my + l[1], l[2] + flick, p.startsWith('fogueira') ? 0.85 : 0.7, cor, p === 'lamparina');
    }
    if (!emMasmorra) {
      for (let i = 0; i < luzesEnfeites.length; i++) {
        const [idx, p] = luzesEnfeites[i];
        if (marcasVistas.has(idx)) continue;
        const l = luzesCenario[p];
        if (!l) continue;
        const mx = idx % lado, my = Math.floor(idx / lado);
        const cor = corLuzCenario(mx + l[0], my + l[1], p);
        foco(mx + l[0], my + l[1], l[2] + 0.9, 0.7, cor, true);
      }
    }

    // 5) Casas e obras (janelas acendem cedo no Fim de Tarde!)
    for (const c of casas) {
      if (c.obra === 'boca_mina') {
        foco(c.x + 1, c.y + c.a - 1.5, 3.8, 0.76, 'forja', true);
        foco(c.x + 3, c.y + c.a - 1.5, 3.8, 0.76, 'forja', true);
      } else if (c.obra === 'estalagem') {
        for (const f of [0.8, 2, 4.1, 5.2]) foco(c.x + f, c.y + c.a - 0.7, 3.1, 0.68, 'janela', true);
      } else if (c.obra === 'galpao') {
        foco(c.x + 3.4, c.y + c.a - 1.5, 3.8, 0.74, 'janela', true);
      } else if (c.obra === 'torre') {
        foco(c.x + 2.45, c.y + c.a - 3.8, 4.6, 0.8, 'fogo_vila', true);
      } else if (c.obra === 'casa_aberta') {
        foco(c.x + 2, c.y + c.a + 0.1, 5.8 + pulso(150, c.x, 0.15), 0.88, 'fogo_vila', true);
      } else {
        foco(c.x + 1, c.y + c.a - 0.5, 3.1, 0.68, 'janela', true);
        foco(c.x + c.l - 1, c.y + c.a - 0.5, 3.1, 0.68, 'janela', true);
        if (c.obra === 'ferraria') foco(c.x + 2.6, c.y + c.a - 0.5, 4.4 + pulso(160, c.x, 0.12), 0.85, 'forja', true);
        else if (c.obra === 'taverna') foco(c.x + 2.5, c.y + c.a - 0.3, 4.8, 0.78, 'janela', true);
        else if (c.obra === 'capela') foco(c.x + 2, c.y + c.a - 1.4, 4.0, 0.72, 'janela', true);
      }
    }

    // 6) Vaga-lumes sutis do Brejo à tarde/noite
    if (!emMasmorra && (sol.nightFactor > 0.1 || sol.goldenFactor > 0.2)) {
      for (const v of VAGALUMES_BREJO) {
        const p = calmo ? 0.8 : 0.55 + 0.45 * Math.sin(t / 1100 + v.fase);
        foco(v.x, v.y, 3.1, 0.48 * p, 'vagalume');
      }
    }

    // 7) Entidades: jogadores (luz suave) e chefes (aura própria por chefe!)
    for (const e of ent.values()) {
      if (e.k === 'j') {
        foco(e.px + 0.5, e.py + 0.5, 3.4, 0.28, 'jogador');
      } else if (e.k === 'c' && mundo.criaturas[e.t]?.chefe) {
        const cor = e.t === 'soberano' || e.t === 'lanterneira_gelo'
          ? 'gelo_chefe'
          : e.t === 'eco_sino'
            ? 'fenda_chefe'
            : e.t === 'escora_viva'
              ? 'vagalume'
              : 'cinzas_chefe';
        foco(e.px + 0.5, e.py - 0.3, e.t === 'soberano' ? 7.6 : 6.8, e.t === 'soberano' ? 0.66 : 0.72, cor);
      }
    }

    gl.globalAlpha = 1;
    if (usaBloom) gb.globalAlpha = 1;

    // Pula passe multiply em tela cheia quando ambiente é neutro e não há nuvens nem luzes
    const precisaMultiply = temNuvens || temLuz || mr < 254 || mg < 254 || mb < 254;
    if (precisaMultiply || temBloom) {
      g.save();
      if (precisaMultiply) {
        g.globalCompositeOperation = 'multiply';
        g.imageSmoothingEnabled = true;
        g.drawImage(lc, 0, 0, W, H);
      }
      if (temBloom) {
        g.globalCompositeOperation = 'lighter';
        g.drawImage(bc, 0, 0, W, H);
      }
      g.restore();
    }

    desenharRaiosSolares(g, t, W, H, sol, calmo, !!emMasmorra);
  }

  return {
    solAtual,
    iniciarSombras,
    sombrearPenhascos,
    sombrearContato,
    sombrearSprite,
    finalizarSombras,
    desenharNuvens,
    desenharLuz,
    usaSombrasVolumetricas: () => !curMasmorra && qualidade !== 'baixa',
    usaBufferSombras: () => qualidade !== 'baixa',
    getQualidade: () => qualidade,
    getQualidadePadrao: () => qualidadePadrao,
    setQualidade: q => {
      if (q === 'alta' || q === 'media' || q === 'baixa') {
        qualidade = q;
        if (qualidade === 'baixa' && (sc.width > 1 || sc.height > 1)) {
          sc.width = 1; sc.height = 1; sw = 1; sh = 1;
        }
        if (qualidade !== 'alta' && (bc.width > 1 || bc.height > 1)) {
          bc.width = 1; bc.height = 1;
        }
      }
      return qualidade;
    },
    fixarHora: h => {
      if (h === null || h === undefined || h === '') { horaFixa = null; return horaFixa; }
      const n = Number(h);
      horaFixa = Number.isFinite(n) ? n : null;
      return horaFixa;
    },
    getHoraFixa: () => horaFixa,
  };
}
