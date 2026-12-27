// Construções com desenho próprio, no lugar da casa comum. A folha nasce em arte/construcoes; quem é o quê vem do servidor, no campo `obra` de cada casa.

/** Lugar na folha: [x, y, largura, altura], em pixels. A base encosta na base da casa, e a sobra sobe. */
export const OBRAS = { taverna: [0, 16, 80, 80], ferraria: [80, 16, 80, 80], capela: [160, 0, 64, 96], moinho: [224, 0, 64, 96], casa_pescador: [288, 32, 64, 64], torre: [352, 0, 64, 96] };
/** O sino da capela: de onde sai na folha e onde fica na torre. Só aparece para quem ajudou a fundi-lo. */
const SINO = { x: 256, y: 96, l: 16, dx: 28, dy: 25 };
/** As pás do moinho têm quatro quadros de 64 × 64 nesta linha da folha. O do vale está parado, como conta a história. */
const PAS = { y: 96, parado: 1 };

let folha = null;
/** Carrega a folha no navegador. Enquanto não chega, ou se falhar, aparece a casa comum. */
export function carregarObras() { const img = new Image(); img.src = '/arte/construcoes.png'; return img.decode().then(() => { folha = img; }, () => { /* casa comum */ }); }

/** Desenha a casa `k`, com o canto do chão dela em (x, y). */
export function desenharCasa(g, k, x, y, Z, comSino = false) {
  const o = folha && OBRAS[k.obra]; if (!o) return g.drawImage(k.img, x, y - 10 * Z, k.img.width * Z, k.img.height * Z);
  const [sx, sy, l, a] = o, px = x + (k.l * 16 - l) / 2 * Z, py = y + (k.a * 16 - a) * Z;
  g.drawImage(folha, sx, sy, l, a, px, py, l * Z, a * Z);
  if (k.obra === 'capela' && comSino) g.drawImage(folha, SINO.x, SINO.y, SINO.l, SINO.l, px + SINO.dx * Z, py + SINO.dy * Z, SINO.l * Z, SINO.l * Z);
  if (k.obra === 'moinho') g.drawImage(folha, PAS.parado * 64, PAS.y, 64, 64, px, py, 64 * Z, 64 * Z);
}
const NATURAL = new Set([0, 1, 3, 7, 9, 13]); // relva, mata, areia, ruína, brejo e neve
/** Cópia do chão só para pintar: sob as construções, que não tapam a casa toda, continua o chão dos lados. */
export function chaoSobObras(chao, lado, casas) {
  const c = chao.slice();
  for (const k of casas) if (OBRAS[k.obra]) for (let y = k.y; y < k.y + k.a; y++) {
    const [e, d] = [chao[y * lado + k.x - 1], chao[y * lado + k.x + k.l]].map(t => (NATURAL.has(t) ? t : null));
    for (let i = 0; i < k.l; i++) c[y * lado + k.x + i] = (i < k.l / 2 ? e ?? d : d ?? e) ?? 0;
  }
  return c;
}
/** A construção esconde quem está em (x, y)? Só as que têm desenho próprio, que são mais altas. */
export function encobre(k, x, y) { const o = OBRAS[k.obra]; return !!o && x > k.x - 0.8 && x < k.x + k.l - 0.2 && y < k.y && y > k.y + k.a - o[3] / 16 - 0.6; }
