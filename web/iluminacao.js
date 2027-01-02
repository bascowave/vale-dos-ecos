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
  const h = Number.isFinite(horaFixa)
    ? ((horaFixa % 24) + 24) % 24
    : (((agoraMs / CICLO_DIA_MS) % 1) + 1) % 1 * 24;

  let sx, sy, shadowAlpha, ambR, ambG, ambB, shR, shG, shB;
  let nightFactor, goldenFactor, windowOn, cloudStrength, rotulo;

  if (h >= 5.5 && h <= 19.5) {
    const u = (h - 5.5) / 14; // 0 amanhecer (Leste) -> 0.5 meio-dia -> 1 pôr do sol (Oeste)
    const elevRad = (15 + 52 * Math.sin(u * Math.PI)) * (Math.PI / 180);
    const az = (u - 0.42) * Math.PI * 0.96;
    const lenScale = Math.min(1.85, 0.72 / Math.max(0.32, Math.tan(elevRad)));
    sx = Math.sin(az) * lenScale * 1.25;
    sy = (0.34 + 0.24 * Math.abs(Math.sin(az))) * Math.min(1.25, lenScale * 0.78 + 0.35);

    const sunsetG = Math.exp(-(((u - 0.87) / 0.11) ** 2));
    const sunriseG = Math.exp(-(((u - 0.11) / 0.09) ** 2)) * 0.65;
    goldenFactor = Math.min(1, sunsetG + sunriseG);

    const twilight = Math.max(0, (0.10 - u) / 0.10) ** 1.4 + Math.max(0, (u - 0.90) / 0.10) ** 1.4;
    nightFactor = Math.min(1, twilight * 0.72);

    // Suaviza entrada/saída no horizonte para não dar salto às 05:30 / 19:30
    const horizonte = smooth(0, 0.07, u) * smooth(0, 0.07, 1 - u);

    const dr = lerp(255, 255, goldenFactor), dg = lerp(253, 214, goldenFactor), db = lerp(248, 174, goldenFactor);
    ambR = lerp(dr, 108, nightFactor);
    ambG = lerp(dg, 112, nightFactor);
    ambB = lerp(db, 172, nightFactor);

    shR = lerp(0.46, 0.34, goldenFactor);
    shG = lerp(0.42, 0.24, goldenFactor);
    shB = lerp(0.65, 0.54, goldenFactor);
    shadowAlpha = (0.50 + 0.14 * goldenFactor) * (1 - nightFactor * 0.48) * (0.32 + 0.68 * horizonte);

    windowOn = Math.min(1, Math.max(nightFactor, sunsetG * 0.76 + sunriseG * 0.35));
    cloudStrength = (0.85 - 0.35 * goldenFactor) * (1 - nightFactor);
    rotulo = h < 10.5 ? 'Manhã' : h < 15.8 ? 'Dia' : h < 19.0 ? 'Fim de tarde' : 'Anoitecer';
  } else {
    const nh = ((h - 19.5) % 24 + 24) % 24;
    const nu = nh / 10;
    const luaFade = smooth(0, 0.08, nu) * smooth(0, 0.08, 1 - nu);
    const moonAz = (nu - 0.5) * 1.1;
    sx = -Math.sin(moonAz) * 0.55 - 0.28;
    sy = 0.36;

    nightFactor = 1;
    goldenFactor = 0;
    ambR = 106; ambG = 112; ambB = 168;
    shR = 0.42; shG = 0.36; shB = 0.58;
    shadowAlpha = 0.26 * (0.5 + 0.5 * luaFade);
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

// Cache WeakMap de silhuetas tintadas (coleta lixo automática com ImageBitmap/Canvas).
const cacheSilhuetas = new WeakMap();
function obterSilhueta(img) {
  if (!img) return null;
  const cached = cacheSilhuetas.get(img);
  if (cached) return cached;
  const w = img.naturalWidth || img.width || 0;
  const h = img.naturalHeight || img.height || 0;
  if (!(w > 0 && h > 0)) return null;
  const c = novaTela(w, h), g = c.getContext('2d');
  g.drawImage(img, 0, 0);
  g.globalCompositeOperation = 'source-in';
  g.fillStyle = '#2a1b33';
  g.fillRect(0, 0, w, h);
  g.globalCompositeOperation = 'source-over';
  cacheSilhuetas.set(img, c);
  return c;
}

// Tile periódico de sombras de nuvens (256×256 sem emendas), gerado uma única vez.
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

// Qualidade visual inicial conforme hardware (permite override em __VALE_RENDER__)
function qualidadeInicial() {
  if (typeof navigator !== 'undefined' && navigator.deviceMemory && navigator.deviceMemory <= 2) return 'media';
  return 'alta';
}

export function criarMotorIluminacao() {
  // Buffer de sombras em escala 1× pixel-art (W/Z × H/Z)
  const sc = novaTela(1, 1), gs = sc.getContext('2d');
  // Lightmap em baixa resolução (W/6 × H/6) e bloom emissivo (W/8 × H/8)
  const lc = novaTela(1, 1), gl = lc.getContext('2d');
  const bc = novaTela(1, 1), gb = bc.getContext('2d');

  let qualidade = qualidadeInicial(); // 'alta' | 'media' | 'baixa'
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
    const em = (x, y) => (x < 0 || y < 0 || x >= lado || y >= lado ? 4 : chao[y * lado + x]);
    const ehAlto = t => t === 6 || t === 8;
    const ax0 = Math.max(0, Math.floor(x0) - 3), ay0 = Math.max(0, Math.floor(y0) - 3);
    const ax1 = Math.min(lado - 1, Math.ceil(x1) + 3), ay1 = Math.min(lado - 1, Math.ceil(y1) + 3);
    const sx = curSol.sx, sy = curSol.sy;

    // 1) Extrusão direcional dos penhascos/muros de borda
    const passos = 5;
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

    // 2) Recorta os topos dos próprios penhascos/muros para não se auto-escurecerem
    gs.globalCompositeOperation = 'destination-out';
    for (let ty = ay0; ty <= ay1; ty++) {
      for (let tx = ax0; tx <= ax1; tx++) {
        const t = chao[ty * lado + tx];
        if (ehAlto(t)) gs.fillRect(Math.round(oxW + tx * 16), Math.round(oyW + ty * 16), 16, 16);
      }
    }
    gs.globalCompositeOperation = 'source-over';
  }

  /** Sombra de contato AO oval no chão (em pixels de tela do jogo 1×, já somados a oxW/oyW). */
  function sombrearContato(cx, cy, rx, ry = rx * 0.36) {
    if (cx + rx < -8 || cx - rx > sw + 8 || cy + ry < -8 || cy - ry > sh + 8) return;
    gs.beginPath();
    gs.ellipse(cx, cy, rx, Math.max(1.8, ry), 0, 0, Math.PI * 2);
    gs.fill();
    desenhouSombra = true;
  }

  /**
   * Projeta a silhueta real de um sprite acompanhando o vetor solar (sx, sy).
   * destX, destY, baseY em pixels de mundo 1× relativos à tela (oxW + wx, oyW + wy).
   */
  function sombrearSprite(img, sx, sy, w, h, destX, destY, baseY, vira = false, escalaH = 1.0, contatoRx = 0) {
    if (contatoRx > 0) sombrearContato(destX + w * 0.5, baseY, contatoRx, Math.min(6.5, contatoRx * 0.34));
    if (curMasmorra || qualidade === 'baixa' || !curSol) return;
    const sil = obterSilhueta(img);
    if (!sil) return;

    const vBase = Math.max(1, Math.min(h, Math.round(baseY - destY)));
    const projX = curSol.sx * escalaH, projY = curSol.sy * escalaH;
    const alcX = Math.abs(projX) * vBase + w + 8;
    const alcY = Math.abs(projY) * vBase + h + 8;
    if (destX + alcX < 0 || destX - alcX > sw || baseY + alcY < 0 || baseY - alcY > sh) return;

    gs.save();
    gs.translate(destX + w * 0.5, baseY);
    gs.transform(1, 0, -projX, -projY, 0, 0);
    if (vira) gs.scale(-1, 1);
    gs.drawImage(sil, sx, sy, w, vBase, -w * 0.5, -vBase, w, vBase);
    gs.restore();
    desenhouSombra = true;
  }

  /** Aplica o buffer unificado de sombras sobre o terreno usando multiply roxo-ameixa (sem sobreposição dupla). */
  function finalizarSombras(g, W, H) {
    if (!desenhouSombra || !curSol) return;
    const alfa = curMasmorra ? 0.32 : curSol.shadowAlpha;
    if (alfa <= 0.01) return;
    gs.globalCompositeOperation = 'source-in';
    gs.fillStyle = curMasmorra ? 'rgb(96,82,134)' : curSol.shadowTintCss;
    gs.fillRect(0, 0, sw, sh);
    gs.globalCompositeOperation = 'source-over';

    g.save();
    g.globalCompositeOperation = 'multiply';
    g.globalAlpha = alfa;
    g.imageSmoothingEnabled = false;
    g.drawImage(sc, 0, 0, sw, sh, 0, 0, sw * curZ, sh * curZ);
    g.restore();
  }

  /** Sombras suaves de nuvens cruzando os campos abertos durante o dia. */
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
  function desenharRaiosSolares(g, t, W, H, sol, calmo) {
    if (curMasmorra || qualidade !== 'alta' || calmo || sol.goldenFactor <= 0.15) return;
    const alfa = 0.075 * sol.goldenFactor;
    const ang = Math.atan2(sol.sy, sol.sx);
    const diag = Math.hypot(W, H);
    const desl = Math.sin(t / 7000) * 32;
    g.save();
    g.globalCompositeOperation = 'lighter';
    g.translate(W * 0.5, H * 0.5);
    g.rotate(ang);
    for (let i = -2; i <= 2; i++) {
      const y = i * (diag * 0.19) + desl;
      const larg = diag * (i % 2 === 0 ? 0.085 : 0.055);
      const grad = g.createLinearGradient(0, y - larg, 0, y + larg);
      grad.addColorStop(0, 'rgba(255,198,124,0)');
      grad.addColorStop(0.5, `rgba(255,198,124,${alfa.toFixed(3)})`);
      grad.addColorStop(1, 'rgba(255,198,124,0)');
      g.fillStyle = grad;
      g.fillRect(-diag * 0.6, y - larg, diag * 1.2, larg * 2);
    }
    g.restore();
  }

  /**
   * Iluminação atmosférica em 3 climas + luzes regionais coloridas + bloom emissivo sutil.
   * Mantém o dourado do jogador e o verde-água do Eco livres (desenhados depois desta etapa).
   */
  function desenharLuz(g, { t, W, H, Z, X, Y, ar, sol, mundo, casas, galerias, marcasVistas, luzesEnfeites = [], ent, pecaDaHistoria, luzesCenario, quadros, emMasmorra, calmo }) {
    const forca = ar?.forca ?? 0;
    const arBrilho = (ar?.brilho ?? 0) * forca;
    const precisaClima = sol.nightFactor > 0.02 || sol.goldenFactor > 0.04 || forca > 0.02 || sol.windowOn > 0.05;
    if (!precisaClima && emMasmorra) return;

    const k = 6, w = Math.max(1, Math.ceil(W / k)), h = Math.max(1, Math.ceil(H / k));
    if (lc.width !== w || lc.height !== h) { lc.width = w; lc.height = h; }
    const usaBloom = qualidade === 'alta';
    const kb = 8, wb = Math.max(1, Math.ceil(W / kb)), hb = Math.max(1, Math.ceil(H / kb));
    if (usaBloom && (bc.width !== wb || bc.height !== hb)) { bc.width = wb; bc.height = hb; }

    // Cor ambiente do momento (Dia / Fim de Tarde / Noite) combinada ao ar da região
    const amb = emMasmorra ? [232, 224, 240] : sol.ambient;
    const mr = Math.round(clamp(amb[0] * (1 + ((ar?.luz[0] ?? 255) / 255 - 1) * forca * 0.85), 0, 255));
    const mg = Math.round(clamp(amb[1] * (1 + ((ar?.luz[1] ?? 255) / 255 - 1) * forca * 0.85), 0, 255));
    const mb = Math.round(clamp(amb[2] * (1 + ((ar?.luz[2] ?? 255) / 255 - 1) * forca * 0.85), 0, 255));

    gl.globalCompositeOperation = 'source-over';
    gl.fillStyle = `rgb(${mr},${mg},${mb})`;
    gl.fillRect(0, 0, w, h);
    gl.globalCompositeOperation = 'lighter';

    let temBloom = false;
    if (usaBloom) {
      gb.globalCompositeOperation = 'source-over';
      gb.clearRect(0, 0, wb, hb);
      gb.globalCompositeOperation = 'lighter';
    }

    const foco = (x, y, r, a, corKey = 'fogo_vila', janela = false) => {
      const ac = emMasmorra ? (corKey === 'jogador' ? 0.25 : 0.65) : forcaLuz(corKey, janela, sol, arBrilho);
      if (ac <= 0.02) return;
      const sx = X(x), sy = Y(y), R = r * 16 * Z;
      if (sx + R < 0 || sy + R < 0 || sx - R > W || sy - R > H) return;
      const [cIn, cOut] = CORES_LUZ[corKey] ?? CORES_LUZ.fogo_vila;
      const cx = sx / k, cy = sy / k, rl = R / k;
      const ql = gl.createRadialGradient(cx, cy, 0, cx, cy, rl);
      const aIn = Math.min(1, a * ac * 0.92);
      ql.addColorStop(0, `rgba(${cIn[0]},${cIn[1]},${cIn[2]},${aIn.toFixed(3)})`);
      ql.addColorStop(0.55, `rgba(${cOut[0]},${cOut[1]},${cOut[2]},${(aIn * 0.42).toFixed(3)})`);
      ql.addColorStop(1, `rgba(${cOut[0]},${cOut[1]},${cOut[2]},0)`);
      gl.fillStyle = ql;
      gl.fillRect(cx - rl, cy - rl, rl * 2, rl * 2);

      // Bloom emissivo sutil nos núcleos mais brilhantes (sem lavar armaduras nem o combate)
      if (usaBloom && corKey !== 'jogador' && a * ac > 0.18) {
        const bMult = corKey === 'gelo_chefe' ? 0.11 : corKey === 'janela' ? 0.15 : 0.19;
        const ab = Math.min(0.28, a * ac * bMult);
        const bx = sx / kb, by = sy / kb, rb = (R * 0.52) / kb;
        const qb = gb.createRadialGradient(bx, by, 0, bx, by, rb);
        qb.addColorStop(0, `rgba(${cIn[0]},${cIn[1]},${cIn[2]},${ab.toFixed(3)})`);
        qb.addColorStop(1, `rgba(${cOut[0]},${cOut[1]},${cOut[2]},0)`);
        gb.fillStyle = qb;
        gb.fillRect(bx - rb, by - rb, rb * 2, rb * 2);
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

    // Aplica lightmap (multiply) e bloom emissivo (lighter)
    g.save();
    g.globalCompositeOperation = 'multiply';
    g.imageSmoothingEnabled = true;
    g.drawImage(lc, 0, 0, W, H);
    if (temBloom) {
      g.globalCompositeOperation = 'lighter';
      g.drawImage(bc, 0, 0, W, H);
    }
    g.restore();

    desenharRaiosSolares(g, t, W, H, sol, calmo);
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
    getQualidade: () => qualidade,
    setQualidade: q => { if (q === 'alta' || q === 'media' || q === 'baixa') qualidade = q; return qualidade; },
    fixarHora: h => { horaFixa = h === null || h === undefined ? null : Number(h); return horaFixa; },
    getHoraFixa: () => horaFixa,
  };
}
