// A Lanterneira de Gelo, chefe da Mina Congelada. Quadros de 128x128, sola a 24 px da borda de baixo, virada para a direita.
// 0-3 parado, 4-9 andar, 10-15 bater, 16 levar dano (a mesma ordem das outras criaturas) e os golpes próprios:
// 17-18 apagão, 19-20 lanterna rachada, 21 crava a vara no gelo, 22-23 queda.
import { criarFolha, azar } from '../cenario/folha.mjs';

const f = criarFolha(768, 512, { 9: '#e6f6fb', E: '#a8d3e6', H: '#6b9fc4', A: '#46709f', Q: '#2b4470', P: '#1c2747', O: '#ffcf6a' });
const L = 128, X = 64, Y = 104, GELO = '9EHA', PANO = 'HAQP';

function lanterneira(d, o) {
  const { p, ret, elipse } = d, baixo = o.baixo || 0, inc = o.inclina || 0, sobe = o.sobe || 0, passo = o.passo || 0, acesa = o.luz ?? 1;
  const ombroY = Y - 58 + baixo + sobe, cx = y => X + inc * (Y - y) / 58;
  const tom = (luz, cs) => cs[luz > 0.42 ? 0 : luz > -0.05 ? 1 : luz > -0.55 ? 2 : 3];
  const faixa = (a, b, r1, r2, cs, s = 0) => {
    const n = Math.ceil(Math.hypot(b[0] - a[0], b[1] - a[1])) * 2 || 1;
    for (let i = 0; i <= n; i++) { const t = i / n, r = r1 + (r2 - r1) * t; elipse(a[0] + (b[0] - a[0]) * t, a[1] + (b[1] - a[1]) * t, r, r, (q, w, u, v) => tom(-u * 0.6 - v * 0.6 + (azar(q >> 1, w >> 1, s) - 0.5) * 0.3, cs)); }
  };
  const caco = (x, y, h, l, ang = 0) => { // lasca de gelo: ponta para cima, girada
    const c = Math.cos(ang), s = Math.sin(ang);
    for (let v = 0; v <= h; v += 0.5) { const w = l * (1 - v / h); for (let u = -w; u <= w; u += 0.5) p(x + u * c + v * s, y - v * c + u * s, u < -w * 0.35 ? '9' : u < w * 0.3 ? 'E' : 'H'); }
  };
  // a vara e o lampião pendurado: a mão segura no meio
  const vara = ([mx, my], ang) => {
    const c = Math.cos(ang), s = Math.sin(ang), em = (u, v) => [mx + u * s + v * c, my - u * c + v * s];
    for (let u = -30; u <= 34; u += 0.5) for (const [v, q] of [[-1, 'a'], [0, 'b'], [1, 'B']]) p(...em(u, v), q);
    for (let u = 0; u <= 9; u += 0.5) { p(...em(34 - u * 0.1, u), 'y'); p(...em(33 - u * 0.1, u), 'Y'); }
    const [lx, ly] = em(33, 9).map(Math.round), b = o.balanca || 0, x = lx + b;
    d.linha(lx, ly, x, ly + 4, 'Y');
    if (acesa) for (let i = 0; i < 18; i++) { const a = i * 0.349, r = 12 + (i % 2) * 2; ret(x + Math.cos(a) * r, ly + 13 + Math.sin(a) * r, 1, 1, acesa === 2 ? 'h' : 'O'); }
    ret(x - 3, ly + 4, 7, 2, 'y'); ret(x - 5, ly + 6, 11, 2, 'Y'); ret(x - 5, ly + 18, 11, 2, 'Y'); ret(x - 4, ly + 20, 9, 1, 'B');
    for (let j = 0; j < 10; j++) for (let i = -4; i <= 4; i++) {
      const q = Math.hypot(i / 4, (j - 5.5) / 5); let k = !acesa ? (i < -1 ? 'Q' : 'P') : q < 0.45 ? 'w' : q < 0.8 ? 'h' : 'O';
      if (acesa === 2 && (i + j === 5 || i - j === -4 || j === 7 && i > 0)) k = 'P'; // vidro rachado
      p(x + i, ly + 8 + j, k);
    }
    ret(x - 5, ly + 8, 1, 10, 'y'); ret(x + 5, ly + 8, 1, 10, 'Y');
    if (acesa === 2) for (const [i, j, k] of [[-9, 6, 'h'], [9, 3, 'w'], [11, 12, 'O'], [-11, 16, 'n'], [7, 24, 'h'], [-6, 26, 'O']]) ret(x + i, ly + j, 2, 2, k);
  };
  const luva = ([x, y]) => elipse(x, y, 4, 4, (a, b, u, v) => (u + v < -0.4 ? '9' : u + v < 0.6 ? 'E' : 'H'));
  const oe = [cx(ombroY) - 13, ombroY + 6], od = [cx(ombroY) + 13, ombroY + 6], me = o.maoE || [X - 26, Y - 27 + sobe], md = o.maoD || [X + 27, Y - 34 + sobe];
  const manga = (a, m, cs, s) => { const c = [(a[0] + m[0]) / 2 + (m[0] > a[0] ? 2 : -2), (a[1] + m[1]) / 2 + 3]; faixa(a, c, 6, 6, cs, s); faixa(c, m, 6, 6.5, cs, s + 1); };

  manga(oe, me, 'AQQP', 3); luva(me);
  // casaco comprido, aberto na frente, com barra de sincelos
  for (let y = Math.round(ombroY); y <= Y; y++) {
    const t = (y - ombroY) / (Y - ombroY), w = 14 + 11 * t ** 1.2 + baixo * 0.18 * t, m = cx(y) + Math.sin(t * 2.6) * passo * t;
    for (let x = Math.round(m - w); x <= m + w; x++) {
      const u = (x - m) / w, ponta = (azar(x >> 2, 5, 9) * 7) * (1 - Math.abs(((x & 3) - 1.5) / 3));
      if (y > Y - 6 + ponta) continue;
      let c = tom(-u * 0.75 + Math.sin(u * 7 + t * 1.5) * 0.25 * (0.3 + t) + (azar(x, y >> 1, 4) - 0.5) * 0.18, PANO);
      if (Math.abs(u - 0.08) < 0.1 + t * 0.16) c = u < 0.06 ? 'Q' : 'P'; // a abertura
      if (Math.abs(u - 0.08) > 0.1 + t * 0.16 && Math.abs(u - 0.08) < 0.2 + t * 0.16) c = u < 0.08 ? '9' : 'E'; // gola de pele que desce
      const geada = Y - 11 - azar(x >> 1, 3, 2) * 7; if (y > geada) c = tom(-u * 0.7 + (azar(x, y, 7) - 0.4) * 0.5, GELO);
      p(x, y, c);
    }
  }
  // cinto com ferramentas
  const by = Math.round(ombroY + 25), bm = Math.round(cx(by)); for (let x = bm - 16; x <= bm + 16; x++) { p(x, by, 'b'); p(x, by + 1, 'b'); p(x, by + 2, 'B'); } ret(bm - 1, by - 1, 5, 5, 'y'); ret(bm, by, 3, 3, 'Y'); ret(bm - 12, by + 3, 3, 7, 'b'); ret(bm - 14, by + 9, 7, 2, 'l'); ret(bm + 10, by + 3, 4, 6, 'Y');
  // gola de pele e cristais nos ombros
  for (const [x, y, h, l, a] of [[oe[0] - 1, oe[1] - 2, 19, 3.6, -0.5], [oe[0] - 5, oe[1] + 1, 13, 3, -0.95], [oe[0] + 4, oe[1] - 4, 13, 2.8, -0.15], [od[0] + 1, od[1] - 2, 15, 3.2, 0.5], [od[0] + 5, od[1] + 1, 10, 2.6, 0.95]]) caco(x, y, h, l, a);
  elipse(cx(ombroY), ombroY + 2, 15, 6, (x, y, u, v) => tom(-u * 0.4 - v * 0.6 + (azar(x, y, 1) - 0.5) * 0.7, '99EH'));
  // cabeça: rosto de gelo, cabelo comprido e chapéu de aba com vela
  const hx = Math.round(cx(ombroY - 9) + 2 + (o.cabeca?.[0] || 0)), hy = Math.round(ombroY - 8 + (o.cabeca?.[1] || 0));
  faixa([hx - 7, hy - 2], [hx - 11, hy + 20], 4, 2.5, '9EEH', 6);
  elipse(hx + 1, hy, 8, 9.5, (x, y, u, v) => tom(-u * 0.5 - v * 0.4, '9EEH'));
  ret(hx - 6, hy - 6, 3, 13, 'E'); ret(hx - 7, hy - 5, 1, 14, '9');
  for (const x of [hx - 1, hx + 5]) { ret(x, hy, 3, 2, 'P'); if (o.olhos !== 0) ret(x + 1, hy, 2, o.olhos === 2 ? 2 : 1, acesa ? 'O' : 'e'); }
  ret(hx + 1, hy + 6, 5, 1, 'A'); p(hx + 4, hy + 3, 'H');
  elipse(hx, hy - 6, 17, 3.6, (x, y, u, v) => (v < -0.2 ? (u < 0 ? 'l' : 'g') : u < -0.3 ? 'g' : 'G')); // aba
  elipse(hx - 1, hy - 11, 9, 6.5, (x, y, u, v) => tom(-u * 0.6 - v * 0.6, 'LlgG')); ret(hx - 9, hy - 8, 17, 2, 'B');
  for (let i = -14; i <= 13; i += 3) ret(hx + i, hy - 3, 1, 2 + Math.floor(azar(i + 20, 2, 5) * 4), i % 2 ? '9' : 'E'); // sincelos da aba
  ret(hx + 3, hy - 21, 4, 6, 'w'); ret(hx + 6, hy - 21, 1, 6, 's'); ret(hx + 2, hy - 16, 6, 2, 'Y');
  if (acesa) { ret(hx + 4, hy - 25, 2, 4, 'O'); p(hx + 4 + (o.pulso || 0) % 2, hy - 26, 'n'); p(hx + 4, hy - 23, 'w'); } else { p(hx + 4, hy - 23, 'L'); p(hx + 5, hy - 25, 'g'); p(hx + 4, hy - 27, 'g'); }
  if (o.solta) vara([X + 12, Y - 9], 1.35); else vara(md, o.vara ?? 0.08);
  manga(od, md, PANO, 5); luva(md);
  if (o.frente) for (const [a, b, h] of o.frente) caco(X + a, Y + b, h, h * 0.24);
}

const quadros = [
  { }, { sobe: -1, balanca: 1, pulso: 1 }, { sobe: -1, pulso: 2 }, { balanca: -1, pulso: 3 },
  ...[0, 1, 2, 3, 4, 5].map(i => ({ inclina: 3, sobe: i % 3 === 1 ? -2 : 0, passo: [4, 2, -2, -4, -2, 2][i], balanca: [2, 1, -1, -2, -1, 1][i], pulso: i, maoD: [X + 27, Y - 35 - (i % 3)], maoE: [X - 25 + [3, 1, -2, -4, -2, 1][i], Y - 27], vara: 0.1 })),
  { inclina: -4, maoD: [X + 27, Y - 44], vara: -0.1, balanca: -1, pulso: 1 },
  { inclina: -6, maoD: [X + 29, Y - 58], vara: -0.2, balanca: -3, olhos: 2, pulso: 2 },
  { inclina: -7, sobe: -1, maoD: [X + 28, Y - 60], vara: -0.25, balanca: -3, olhos: 2, pulso: 3 },
  { inclina: 6, maoD: [X + 25, Y - 42], vara: 0.7, balanca: 3, olhos: 2, pulso: 1 },
  { inclina: 9, sobe: 3, maoD: [X + 20, Y - 28], vara: 1.25, balanca: 1, olhos: 2, pulso: 2, frente: [[34, 2, 12], [44, 3, 16], [54, 2, 10]] },
  { inclina: 5, sobe: 1, maoD: [X + 25, Y - 31], vara: 0.6, pulso: 3 },
  { inclina: -7, sobe: 1, maoE: [X - 31, Y - 36], maoD: [X + 23, Y - 38], vara: -0.25, cabeca: [-3, -1], balanca: -3, olhos: 2 },
  // apagão: a luz morre, só os olhos ficam
  { luz: 0, baixo: 4, maoE: [X - 12, Y - 30], maoD: [X + 24, Y - 32], cabeca: [0, 2], pulso: 1 },
  { luz: 0, baixo: 5, maoE: [X - 12, Y - 29], maoD: [X + 24, Y - 31], cabeca: [1, 3], balanca: 1, olhos: 2, pulso: 2 },
  // lanterna rachada: ela tenta segurar a luz
  { luz: 2, inclina: -5, maoE: [X - 32, Y - 46], maoD: [X + 25, Y - 40], vara: 0.3, cabeca: [-2, -2], balanca: 2, olhos: 2, pulso: 1 },
  { luz: 2, inclina: -4, maoE: [X - 32, Y - 44], maoD: [X + 25, Y - 39], vara: 0.25, cabeca: [-1, -1], balanca: -2, olhos: 2, pulso: 2 },
  // crava a vara no gelo
  { inclina: 2, sobe: 1, maoE: [X + 16, Y - 38], maoD: [X + 25, Y - 30], vara: 0, olhos: 2, pulso: 1, frente: [[14, 3, 9], [38, 3, 13], [47, 2, 8]] },
  // queda: a luz assenta no chão, e ela se senta ao lado
  { baixo: 15, inclina: 4, maoE: [X - 24, Y - 12], maoD: [X + 20, Y - 12], solta: 1, cabeca: [1, 2], pulso: 1 },
  { baixo: 29, inclina: 7, maoE: [X - 26, Y - 6], maoD: [X + 22, Y - 5], solta: 1, luz: 0, cabeca: [3, 4], olhos: 0, pulso: 3 },
];
const nomes = [...Array(4).fill('parado'), ...Array(6).fill('andar'), ...Array(6).fill('bater'), 'dano', 'apagao', 'apagao', 'rachada', 'rachada', 'crava', 'queda', 'queda'];
quadros.forEach((q, i) => f.peca(`${String(i).padStart(2, '0')}_${nomes[i]}`, 'mina', [i % 6 * L, Math.floor(i / 6) * L, L, L], d => lanterneira(d, q)));
export default f;
