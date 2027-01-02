// O ar de cada região: a luz que tinge a cena e o que flutua nela. Uma região sem entrada aqui fica com a luz comum do vale.
// É só aparência: nada aqui pode esconder um inimigo ou um golpe anunciado.
import { azar } from './pintura.js';

/** `luz` multiplica as cores da cena, em 0 a 255. `brilho` é quanto das luzes da noite aparece de dia. */
const AR = {
  ruinas: { luz: [236, 220, 216], brilho: 0.34, ar: cinzas },
  ladeira: { luz: [248, 234, 208], brilho: 0.38, ar: poeira, raio: 9 },
  porteira: { luz: [244, 244, 216], brilho: 0.22, ar: folhas, raio: 10 },
  // A bruma vem do brejo e some para quem entregou o recado: o brejo continua lá, só que agora é brejo.
  pouso: { luz: [228, 234, 224], brilho: 0.4, ar: bruma, raio: 10, depois: q => ((q?.pouso?.missao ?? 0) >= 5 ? { luz: [248, 238, 216], brilho: 0.3, ar: poeira } : null) },
  grota: { luz: [208, 224, 228], brilho: 0.56, ar: brumaNasBordas },
  acampamento: { luz: [252, 230, 208], brilho: 0.35, ar: fagulhas },
  minas: { luz: [204, 198, 222], brilho: 0.72, ar: poeira },
  prado: { luz: [255, 248, 228], ar: polen },
  // O lago é claro e parado: nada flutua. O que se mexe nele é o reflexo, em reflexo.js.
  lago: { luz: [242, 252, 255], ar: () => {} },
  // O brejo é abafado e baixo. Para quem entregou o recado, a névoa abre e ficam só os vaga-lumes.
  brejo: { luz: [206, 224, 198], brilho: 0.58, ar: abafado, depois: q => ((q?.pouso?.missao ?? 0) >= 5 ? { luz: [226, 236, 212], ar: vagalumes } : null) },
  // O vento dos picos amansa para quem subiu, a pedido de Quirina, e voltou para contar.
  picos: { luz: [206, 222, 248], brilho: 0.55, ar: nevasca, depois: q => ((q?.abrigo?.missao ?? 0) >= 4 ? { luz: [216, 228, 248], ar: neve } : null) },
  abrigo: { luz: [218, 230, 248], brilho: 0.5, ar: neve, raio: 10 }, // o raio da neve no chão, maior que o do lugar
  fenda: { luz: [222, 198, 234], brilho: 0.68, ar: ressonancia },
  fundicao_velha: { luz: [248, 226, 204], brilho: 0.48, ar: fagulhas, raio: 9 },
};

/** O ar em (x, y), com a força de 0 a 1: cresce aos poucos, da borda do lugar até 30% para dentro. */
export function arDe(lugares, x, y, quadros) {
  let melhor = null, forca = 0;
  for (const l of lugares ?? []) {
    if (!AR[l.id]) continue;
    const f = Math.min(1, Math.max(0, (1.05 - Math.hypot(l.x - x, l.y - y) / (AR[l.id].raio ?? l.raio)) / 0.35)), suave = f * f * (3 - 2 * f);
    if (suave > forca) { forca = suave; melhor = AR[l.id]; }
  }
  return melhor && { ...melhor, ...melhor.depois?.(quadros), forca };
}

const volta = (v, n) => ((v % n) + n) % n;
/** Cinza que desce de lado e, entre ela, umas poucas brasas que sobem e apagam. (ox, oy) prende os grãos ao mundo: andar não os arrasta. */
function cinzas(g, t, ox, oy, W, H, Z, forca) {
  const L = W + 40 * Z, A = H + 40 * Z, quantos = Math.round(W * H / (Z * Z) / 480);
  for (let i = 0; i < quantos; i++) {
    const a = azar(i, 1, 61), b = azar(i, 2, 61), c = azar(i, 3, 61), brasa = i % 7 === 0, s = t / 1000;
    const x = volta(ox + a * L + s * (4 + c * 5) * Z + Math.sin(s * (0.5 + c) + i) * 3 * Z, L) - 20 * Z;
    const y = volta(oy + b * A + s * (brasa ? -9 - c * 6 : 5 + c * 6) * Z, A) - 20 * Z;
    const vida = brasa ? Math.sin(volta(s / (3 + c * 2) + a, 1) * Math.PI) : 1;
    g.globalAlpha = forca * vida * (brasa ? 0.95 : 0.5 + c * 0.4); g.fillStyle = brasa ? (c > 0.5 ? '#f08a3c' : '#d9553f') : c > 0.6 ? '#c7beb8' : '#aaa09b';
    g.fillRect(Math.round(x / Z) * Z, Math.round(y / Z) * Z, (c > 0.85 && !brasa ? 2 : 1) * Z, Z);
  }
  g.globalAlpha = 1;
}
/** Neve mansa, que desce devagar e um pouco de lado. */
function neve(g, t, ox, oy, W, H, Z, forca) {
  const L = W + 40 * Z, A = H + 40 * Z, quantos = Math.round(W * H / (Z * Z) / 420), s = t / 1000;
  for (let i = 0; i < quantos; i++) {
    const c = azar(i, 3, 67), l = (c > 0.7 ? 2 : 1) * Z;
    const x = volta(ox + azar(i, 1, 67) * L + s * (3 + c * 4) * Z + Math.sin(s * (0.4 + c) + i) * 4 * Z, L) - 20 * Z;
    const y = volta(oy + azar(i, 2, 67) * A + s * (8 + c * 9) * Z, A) - 20 * Z;
    g.globalAlpha = forca * (0.55 + c * 0.4); g.fillStyle = i % 4 ? '#ffffff' : '#a9c3dc'; g.fillRect(Math.round(x / Z) * Z, Math.round(y / Z) * Z, l, l);
  }
  g.globalAlpha = 1;
}
/** Neve de lado, com vento: riscos curtos e compridos que cruzam a tela. */
function nevasca(g, t, ox, oy, W, H, Z, forca) {
  const L = W + 60 * Z, A = H + 40 * Z, quantos = Math.round(W * H / (Z * Z) / 420), s = t / 1000;
  for (let i = 0; i < quantos; i++) {
    const c = azar(i, 3, 89), x = volta(ox + azar(i, 1, 89) * L - s * (42 + c * 38) * Z, L) - 30 * Z, y = volta(oy + azar(i, 2, 89) * A + (s * (12 + c * 8) + Math.sin(s * 0.8 + i) * 3) * Z, A) - 20 * Z;
    g.globalAlpha = forca * (0.4 + c * 0.45); g.fillStyle = i % 4 ? '#ffffff' : '#a9c3dc'; g.fillRect(Math.round(x / Z) * Z, Math.round(y / Z) * Z, (c > 0.8 ? 4 : c > 0.4 ? 2 : 1) * Z, Z);
  }
  g.globalAlpha = 1;
}
/** Pó de pedra: poucos grãos, quase parados, que acendem e apagam na luz. */
function poeira(g, t, ox, oy, W, H, Z, forca) {
  const L = W + 40 * Z, A = H + 40 * Z, quantos = Math.round(W * H / (Z * Z) / 700), s = t / 1000;
  for (let i = 0; i < quantos; i++) {
    const c = azar(i, 3, 71), x = volta(ox + azar(i, 1, 71) * L + s * (1.5 + c * 2) * Z, L) - 20 * Z, y = volta(oy + azar(i, 2, 71) * A + (Math.sin(s * 0.5 + i) * 4 - s * c) * Z, A) - 20 * Z;
    g.globalAlpha = forca * (0.25 + 0.5 * (0.5 + 0.5 * Math.sin(s * (0.6 + c) + i))); g.fillStyle = i % 3 ? '#fff0c8' : '#d9b98a'; g.fillRect(Math.round(x / Z) * Z, Math.round(y / Z) * Z, Z, Z);
  }
  g.globalAlpha = 1;
}
/** Folhas do Pinheiral: poucas, que descem balançando. */
function folhas(g, t, ox, oy, W, H, Z, forca) {
  const L = W + 40 * Z, A = H + 40 * Z, quantos = Math.round(W * H / (Z * Z) / 3600), s = t / 1000;
  for (let i = 0; i < quantos; i++) {
    const c = azar(i, 3, 73), giro = Math.sin(s * (1 + c) + i * 2);
    const x = volta(ox + azar(i, 1, 73) * L + (s * (5 + c * 4) + giro * 6) * Z, L) - 20 * Z, y = volta(oy + azar(i, 2, 73) * A + s * (7 + c * 5) * Z, A) - 20 * Z;
    g.globalAlpha = forca * 0.9; g.fillStyle = ['#a9c45c', '#e3b04a', '#6fa866'][i % 3];
    const px = Math.round(x / Z) * Z, py = Math.round(y / Z) * Z; g.fillRect(px, py, (giro > 0 ? 2 : 1) * Z, (giro > 0 ? 1 : 2) * Z);
  }
  g.globalAlpha = 1;
}
/** Bruma rala que vem do brejo, a oeste, e se desfaz antes da praça. Fraca de propósito: não pode esconder ninguém. */
function bruma(g, t, ox, oy, W, H, Z, forca) {
  const s = t / 1000, casa = 16 * Z, A = H + 40 * Z; g.fillStyle = '#e4ede4';
  for (let i = 0; i < 22; i++) {
    const c = azar(i, 3, 79), wx = 86 + volta(azar(i, 1, 79) * 26 + s * (0.12 + c * 0.16), 26), x = ox + wx * casa, y = volta(oy + azar(i, 2, 79) * A, A) - 20 * Z;
    const some = Math.min(1, (wx - 86) / 4) * Math.min(1, Math.max(0, (112 - wx) / 14)); if (some <= 0) continue;
    g.globalAlpha = forca * some * (0.1 + 0.05 * Math.sin(s * 0.4 + i));
    for (const [dx, dy, l, a] of [[0, 0, 60, 3], [8, -3, 40, 3], [14, 3, 52, 2], [22, -5, 14, 2]]) g.fillRect(Math.round(x / Z + dx - 30) * Z, Math.round(y / Z + dy) * Z, Math.round(l * (0.7 + c * 0.6)) * Z, a * Z);
  }
  g.globalAlpha = 1;
}
/** Bruma da Grota: faixas que passam devagar, presas ao mundo, e só aparecem perto da borda da tela. O meio, onde se luta, fica limpo. */
function brumaNasBordas(g, t, ox, oy, W, H, Z, forca) {
  const L = W + 160 * Z, A = H + 40 * Z, quantos = Math.round(W * H / (Z * Z) / 1500), s = t / 1000; g.fillStyle = '#dfe9ea';
  for (let i = 0; i < quantos; i++) {
    const c = azar(i, 3, 83), x = volta(ox + azar(i, 1, 83) * L + s * (2 + c * 3) * Z, L) - 80 * Z, y = volta(oy + azar(i, 2, 83) * A, A) - 20 * Z;
    const longe = Math.hypot((x - W / 2) / (W / 2), (y - H / 2) / (H / 2)), some = Math.min(1, Math.max(0, (longe - 0.55) / 0.5)) * Math.min(1, (x + 80 * Z) / (40 * Z), (L - 80 * Z - x) / (40 * Z));
    if (some <= 0) continue;
    g.globalAlpha = forca * some * (0.13 + 0.05 * Math.sin(s * 0.4 + i));
    for (const [dx, dy, l, a] of [[0, 0, 78, 4], [10, -4, 52, 4], [18, 4, 62, 3], [30, -7, 20, 3]]) g.fillRect(Math.round(x / Z + dx - 39) * Z, Math.round(y / Z + dy) * Z, Math.round(l * (0.7 + c * 0.6)) * Z, a * Z);
  }
  g.globalAlpha = 1;
}
/** Vaga-lumes: poucos, amarelos, que vagam em volta de um ponto e piscam devagar. */
function vagalumes(g, t, ox, oy, W, H, Z, forca) {
  const L = W + 40 * Z, A = H + 40 * Z, quantos = Math.round(W * H / (Z * Z) / 2600), s = t / 1000;
  for (let i = 0; i < quantos; i++) {
    const c = azar(i, 3, 97), x = volta(ox + azar(i, 1, 97) * L + Math.sin(s * (0.3 + c * 0.3) + i) * 14 * Z, L) - 20 * Z, y = volta(oy + azar(i, 2, 97) * A + Math.sin(s * (0.5 + c * 0.4) + i * 2) * 8 * Z, A) - 20 * Z;
    const luz = Math.max(0, Math.sin(s * (0.7 + c) + i * 3)), px = Math.round(x / Z) * Z, py = Math.round(y / Z) * Z; if (!luz) continue;
    g.fillStyle = '#e6e27a'; g.globalAlpha = forca * luz * 0.25; g.fillRect(px - Z, py, 3 * Z, Z); g.fillRect(px, py - Z, Z, 3 * Z); g.globalAlpha = forca * luz; g.fillRect(px, py, Z, Z);
  }
  g.globalAlpha = 1;
}
/** Ar do brejo: a bruma das bordas, mais fraca, e os vaga-lumes. */
function abafado(g, t, ox, oy, W, H, Z, forca) { brumaNasBordas(g, t, ox, oy, W, H, Z, forca * 0.7); vagalumes(g, t, ox, oy, W, H, Z, forca); }
/** Fagulhas de fogueira: poucas, que sobem ziguezagueando e apagam no caminho. */
function fagulhas(g, t, ox, oy, W, H, Z, forca) {
  const L = W + 40 * Z, A = H + 40 * Z, quantos = Math.round(W * H / (Z * Z) / 2200), s = t / 1000;
  for (let i = 0; i < quantos; i++) {
    const c = azar(i, 3, 101), x = volta(ox + azar(i, 1, 101) * L + (Math.sin(s * (1.2 + c) + i) * 5 + s * 3) * Z, L) - 20 * Z, y = volta(oy + azar(i, 2, 101) * A - s * (9 + c * 9) * Z, A) - 20 * Z;
    g.globalAlpha = forca * Math.sin(volta(s / (3 + c * 2) + c, 1) * Math.PI) * 0.9; g.fillStyle = c > 0.5 ? '#ffb03c' : '#e8794a'; g.fillRect(Math.round(x / Z) * Z, Math.round(y / Z) * Z, Z, Z);
  }
  g.globalAlpha = 1;
}
/** Pólen no sol: poucos grãos claros, que o vento leva todos para o mesmo lado, em ondas. */
function polen(g, t, ox, oy, W, H, Z, forca) {
  const L = W + 40 * Z, A = H + 40 * Z, quantos = Math.round(W * H / (Z * Z) / 1500), s = t / 1000;
  for (let i = 0; i < quantos; i++) {
    const c = azar(i, 3, 107), x = volta(ox + azar(i, 1, 107) * L + (s * (6 + c * 5) + Math.sin(s * 0.7) * 6) * Z, L) - 20 * Z, y = volta(oy + azar(i, 2, 107) * A + Math.sin(s * (0.8 + c) + i) * 5 * Z, A) - 20 * Z;
    g.globalAlpha = forca * (0.45 + 0.4 * Math.sin(s * (0.9 + c) + i)); g.fillStyle = i % 3 ? '#fff6c8' : '#ffd84a'; g.fillRect(Math.round(x / Z) * Z, Math.round(y / Z) * Z, Z, Z);
  }
  g.globalAlpha = 1;
}
/** Centelhas roxo-âmbar que sobem devagar do basalto vitrificado da Fenda do Sino, sem nunca tapar a luta. */
function ressonancia(g, t, ox, oy, W, H, Z, forca) {
  const L = W + 40 * Z, A = H + 40 * Z, quantos = Math.round(W * H / (Z * Z) / 1700), s = t / 1000;
  for (let i = 0; i < quantos; i++) {
    const c = azar(i, 3, 109), x = volta(ox + azar(i, 1, 109) * L + Math.sin(s * (0.9 + c) + i) * 6 * Z, L) - 20 * Z;
    const y = volta(oy + azar(i, 2, 109) * A - s * (7 + c * 8) * Z, A) - 20 * Z;
    g.globalAlpha = forca * Math.sin(volta(s / (3.2 + c * 2) + c, 1) * Math.PI) * 0.82;
    g.fillStyle = i % 3 === 0 ? '#ffd46c' : i % 3 === 1 ? '#de9ef8' : '#f08a3c';
    g.fillRect(Math.round(x / Z) * Z, Math.round(y / Z) * Z, Z, Z);
  }
  g.globalAlpha = 1;
}
