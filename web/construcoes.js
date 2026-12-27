// Construções com desenho próprio, no lugar da casa comum. A folha nasce em arte/construcoes; quem é o quê vem do servidor, no campo `obra` de cada casa.

/** Lugar na folha: [x, y, largura, altura], em pixels. A base encosta na base da casa, e a sobra sobe. */
export const OBRAS = { taverna: [0, 16, 80, 80], ferraria: [80, 16, 80, 80], capela: [160, 0, 64, 96], moinho: [224, 0, 64, 96], casa_pescador: [288, 32, 64, 64], torre: [352, 0, 64, 96], casa_aberta: [416, 24, 64, 72], boca_mina: [480, 24, 64, 72], galpao: [544, 32, 64, 64] };
/** O sino da capela: de onde sai na folha e onde fica na torre. Só aparece para quem ajudou a fundi-lo. */
const SINO = { x: 256, y: 96, l: 16, dx: 28, dy: 25 };
/** As pás do moinho têm quatro quadros de 64 × 64 nesta linha da folha. O do vale está parado, como conta a história. */
const PAS = { y: 96, parado: 1 };

/** O fogo da casa de porta aberta: quatro quadros na folha, e onde fica nela. Da chaminé sai fumaça. */
const FOGO = { x: 272, y: 96, l: 16, dx: 24, dy: 49, ms: 130, chamine: [49, 1] };

let folha = null;
/** Carrega a folha no navegador. Enquanto não chega, ou se falhar, aparece a casa comum. */
export function carregarObras() { const img = new Image(); img.src = '/arte/construcoes.png'; return img.decode().then(() => { folha = img; }, () => { /* casa comum */ }); }

/** Desenha a casa `k`, com o canto do chão dela em (x, y). `t` move o fogo e a fumaça; com 0, ficam parados. */
export function desenharCasa(g, k, x, y, Z, comSino = false, t = 0) {
  const o = folha && OBRAS[k.obra]; if (!o) return g.drawImage(k.img, x, y - 10 * Z, k.img.width * Z, k.img.height * Z);
  const [sx, sy, l, a] = o, px = x + (k.l * 16 - l) / 2 * Z, py = y + (k.a * 16 - a) * Z;
  g.drawImage(folha, sx, sy, l, a, px, py, l * Z, a * Z);
  if (k.obra === 'capela' && comSino) g.drawImage(folha, SINO.x, SINO.y, SINO.l, SINO.l, px + SINO.dx * Z, py + SINO.dy * Z, SINO.l * Z, SINO.l * Z);
  if (k.obra === 'casa_aberta') {
    g.drawImage(folha, FOGO.x + Math.floor(t / FOGO.ms) % 4 * FOGO.l, FOGO.y, FOGO.l, FOGO.l, px + FOGO.dx * Z, py + FOGO.dy * Z, FOGO.l * Z, FOGO.l * Z);
    const antes = g.globalAlpha; g.fillStyle = '#8f88a3';
    for (let n = 0; t && n < 4; n++) { const f = (t / 3600 + n / 4) % 1, s = 2 + Math.floor(f * 3); g.globalAlpha = antes * 0.8 * (1 - f); g.fillRect(px + Math.round(FOGO.chamine[0] + Math.sin(f * 5 + n) * 2 + f * 5) * Z, py + Math.round(FOGO.chamine[1] - f * 18 - s) * Z, s * Z, s * Z); }
    g.globalAlpha = antes;
  }
  if (k.obra === 'moinho') g.drawImage(folha, PAS.parado * 64, PAS.y, 64, 64, px, py, 64 * Z, 64 * Z);
}
const NATURAL = new Set([0, 1, 3, 5, 7, 9, 13]); // relva, mata, areia, rocha, ruína, brejo e neve
/** A casa encosta no chão `tipo`? Basta um pedaço de um dos lados dela. */
const encosta = (chao, lado, k, tipo) => { for (let y = k.y; y < k.y + k.a; y++) if (chao[y * lado + k.x - 1] === tipo || chao[y * lado + k.x + k.l] === tipo) return true; return false; };
export const naNeve = (chao, lado, k) => encosta(chao, lado, k, 13);
/** Cópia do chão só para pintar: sob as construções, que não tapam a casa toda, continua o chão dos lados. */
export function chaoSobObras(chao, lado, casas) {
  const c = chao.slice();
  for (const k of casas) if (OBRAS[k.obra] || naNeve(chao, lado, k) || encosta(chao, lado, k, 5)) for (let y = k.y; y < k.y + k.a; y++) {
    const [e, d] = [chao[y * lado + k.x - 1], chao[y * lado + k.x + k.l]].map(t => (NATURAL.has(t) ? t : null));
    for (let i = 0; i < k.l; i++) c[y * lado + k.x + i] = (i < k.l / 2 ? e ?? d : d ?? e) ?? 0;
  }
  return c;
}
/** A construção esconde quem está em (x, y)? Só as que têm desenho próprio, que são mais altas. */
export function encobre(k, x, y) { const o = OBRAS[k.obra]; return !!o && x > k.x - 0.8 && x < k.x + k.l - 0.2 && y < k.y && y > k.y + k.a - o[3] / 16 - 0.6; }
