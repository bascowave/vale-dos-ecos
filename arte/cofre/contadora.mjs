// A Contadora de Cinzas, chefe do Cofre das Cinzas. Quadros de 128x128, sola a 24 px da borda de baixo, virada para a direita.
// 0-3 parado, 4-9 andar, 10-15 bater, 16 levar dano (a mesma ordem das outras criaturas) e os golpes próprios:
// 17-18 fechada, 19-20 porta aberta, 21 ergue a chave, 22-23 queda.
import { criarFolha, azar } from '../cenario/folha.mjs';

const f = criarFolha(768, 512, { A: '#a59cae', E: '#756c85', H: '#524a63', J: '#372f47', P: '#ff6a2c', k: '#7d4a1e', Q: '#231b30' });
const L = 128, X = 64, Y = 104, MANTO = 'AEHJ';

function contadora(d, o) {
  const { p, ret, elipse } = d, baixo = o.baixo || 0, inc = o.inclina || 0, sobe = o.sobe || 0, passo = o.passo || 0;
  const ombroY = Y - 61 + baixo + sobe, cx = y => X + inc * (Y - y) / 61; // o tronco pende a partir do chão
  const tom = (luz, cs) => cs[luz > 0.42 ? 0 : luz > -0.05 ? 1 : luz > -0.55 ? 2 : 3];
  const faixa = (a, b, r1, r2, cs, s = 0) => { // manga ou haste: grossa em r1, fina em r2
    const n = Math.ceil(Math.hypot(b[0] - a[0], b[1] - a[1])) * 2 || 1;
    for (let i = 0; i <= n; i++) { const t = i / n, r = r1 + (r2 - r1) * t, x = a[0] + (b[0] - a[0]) * t, y = a[1] + (b[1] - a[1]) * t; elipse(x, y, r, r, (q, w, u, v) => tom(-u * 0.6 - v * 0.6 + (azar(q >> 1, w >> 2, s) - 0.5) * 0.25, cs)); }
  };
  const chave = ([mx, my], ang) => { // argola em cima, dentes embaixo; a mão segura no meio
    const c = Math.cos(ang), s = Math.sin(ang), em = (u, v) => [mx + u * s + v * c, my - u * c + v * s];
    for (let u = -26; u <= 24; u += 0.5) for (const [v, q] of [[-1, 'h'], [0, 'y'], [1, 'Y']]) p(...em(u, v), q);
    for (let a = 0; a < 6.29; a += 0.06) for (const r of [6, 7, 8]) p(...em(32 + Math.cos(a) * r, Math.sin(a) * r), r === 8 ? 'Y' : Math.sin(a) < 0 ? 'h' : 'y');
    for (const [u, n] of [[-24, 8], [-19, 5], [-14, 8]]) for (let v = 1; v <= n; v += 0.5) for (const e of [0, 1, 2]) p(...em(u + e, v), e === 2 ? 'h' : v > n - 1.5 ? 'Y' : 'y');
    if (o.fogo) for (let i = 0; i < 26; i++) { const a = azar(i, o.fogo, 1) * 6.28, r = 9 + azar(i, o.fogo, 2) * 7, q = em(32 + Math.cos(a) * r, Math.sin(a) * r); ret(q[0], q[1] - 2, 2, 3, r < 12 ? 'h' : r < 14 ? 'n' : 'P'); }
  };
  const balanca = ([mx, my], g) => { // travessão com dois pratos; g desequilibra
    ret(mx, my - 9, 2, 10, 'y'); p(mx, my - 10, 'h');
    d.linha(mx - 12, my - 8 - g, mx + 13, my - 8 + g, 'y'); d.linha(mx - 12, my - 7 - g, mx + 13, my - 7 + g, 'Y');
    for (const [k, h] of [[-12, -g], [13, g]]) { const x = mx + k, y = my - 7 + h; d.linha(x, y, x - 5, y + 9, 'Y'); d.linha(x, y, x + 5, y + 9, 'Y'); ret(x - 6, y + 10, 13, 1, 'h'); ret(x - 5, y + 11, 11, 1, 'y'); ret(x - 3, y + 12, 7, 1, 'Y'); if (k < 0) { ret(x - 3, y + 8, 6, 2, 'y'); p(x - 2, y + 7, 'h'); p(x + 1, y + 7, 'h'); } else ret(x - 2, y + 7, 5, 3, 'E'); }
  };
  const mao = ([x, y]) => { elipse(x, y, 3.6, 3.6, (a, b, u, v) => (u + v < -0.5 ? 'h' : u + v < 0.6 ? 'y' : 'Y')); };
  const oe = [cx(ombroY) - 13, ombroY + 5], od = [cx(ombroY) + 13, ombroY + 5], me = o.maoE || [X - 31, Y - 33 + sobe], md = o.maoD || [X + 29, Y - 33 + sobe];
  const manga = (a, m, cs, s) => { const c = [(a[0] + m[0]) / 2 + (m[0] > a[0] ? 2 : -2), (a[1] + m[1]) / 2 + 3]; faixa(a, c, 5.5, 6.5, cs, s); faixa(c, m, 6.5, 7, cs, s + 1); elipse(m[0], m[1] + 1, 5, 4.4, 'Q'); };

  if (!o.solta) balanca(me, o.pende || 0);
  manga(oe, me, 'EHJJ', 3); mao(me);
  // manto: sino de cinza com pregas, barra dourada e brasa viva embaixo
  for (let y = Math.round(ombroY); y <= Y; y++) {
    const t = (y - ombroY) / (Y - ombroY), w = 13 + 15 * t ** 1.4 + baixo * 0.16 * t, m = cx(y) + Math.sin(t * 2.6) * passo * t;
    for (let x = Math.round(m - w); x <= m + w; x++) {
      const u = (x - m) / w, prega = Math.sin(u * 9 + Math.sin(t * 3 + passo * 0.3) * 1.2) * 0.38 * (0.3 + t), franja = azar(x >> 1, 7, 9) * 4;
      if (y > Y - franja + 1) continue;
      let c = tom(-u * 0.75 + prega + (azar(x, y >> 2, 4) - 0.5) * 0.18, MANTO);
      const barra = Y - 9 + Math.abs(u) * -2; if (y >= barra && y < barra + 3) c = u < -0.3 ? 'h' : u < 0.4 ? 'y' : 'Y';
      if (y > Y - 4 && azar(x, y, o.pulso || 0) > 0.55) c = azar(x, y, 8) > 0.6 ? 'h' : 'P';
      p(x, y, c);
    }
  }
  // gola e corrente
  for (const [r, c] of [[16, 'Y'], [15, 'y'], [14, 'h']]) for (let a = 0.25; a < 2.9; a += 0.03) p(cx(ombroY) + Math.cos(a) * r, ombroY + 1 + Math.sin(a) * r * 0.42, c);
  elipse(oe[0] + 1, oe[1] - 3, 7, 5, (x, y, u, v) => tom(-u * 0.5 - v * 0.7, 'hyYk')); elipse(od[0] - 1, od[1] - 3, 7, 5, (x, y, u, v) => tom(-u * 0.5 - v * 0.7, 'hyYk'));
  // porta de cofre no peito
  const px = Math.round(cx(ombroY + 24)) + 1, py = Math.round(ombroY + 25), r = 12;
  elipse(px, py, r + 1.5, r + 1.5, 'Q'); elipse(px, py, r, r, (x, y, u, v) => tom(-u * 0.6 - v * 0.7, 'hyYk'));
  if (o.porta === 2) {
    elipse(px, py, r - 2.5, r - 2.5, (x, y, u, v) => { const q = u * u + v * v + (azar(x, y, o.pulso || 0) - 0.5) * 0.3; return q < 0.3 ? 'w' : q < 0.62 ? 'h' : q < 0.85 ? 'n' : 'P'; });
    elipse(px - r - 6, py, 4, r, (x, y, u, v) => tom(-u * 0.8 - v * 0.4, 'gGHJ')); ret(px - r - 2, py - 7, 2, 3, 'Y'); ret(px - r - 2, py + 5, 2, 3, 'Y'); // a folha, aberta de lado
  } else {
    elipse(px, py, r - 2.5, r - 2.5, (x, y, u, v) => tom(-u * 0.6 - v * 0.7 + (azar(x, y, 6) - 0.5) * 0.2, 'gGHJ'));
    for (let a = 0; a < 6.28; a += 0.785) p(px + Math.cos(a) * 7.6, py + Math.sin(a) * 7.6, 'L');
    const g = o.gira || 0; for (let k = 0; k < 4; k++) { const a = g + k * 1.571; d.linha(px, py, px + Math.cos(a) * 5, py + Math.sin(a) * 5, k % 2 ? 'Y' : 'y'); p(px + Math.cos(a) * 5.4, py + Math.sin(a) * 5.4, 'h'); }
    elipse(px, py, 1.6, 1.6, 'h');
    if (o.porta === 1) for (let a = 0; a < 6.28; a += 0.12) p(px + Math.cos(a) * 9.7, py + Math.sin(a) * 9.7, azar(Math.round(a * 9), o.pulso || 0, 3) > 0.4 ? 'P' : 'n');
  }
  // cabeça: capuz fundo, máscara de moeda e dois olhos de brasa
  const hx = Math.round(cx(ombroY - 9) + 2 + (o.cabeca?.[0] || 0)), hy = Math.round(ombroY - 9 + (o.cabeca?.[1] || 0));
  elipse(hx - 1, hy - 1, 11.5, 13, (x, y, u, v) => tom(-u * 0.6 - v * 0.6 + (azar(x >> 1, y >> 1, 2) - 0.5) * 0.2, MANTO));
  for (let i = 0; i < 7; i++) ret(hx - 6 + i * 0.6 - i, hy - 13 - i * 0.7, 9 - i, 2, i < 2 ? 'E' : 'A'); // ponta do capuz, caída para trás
  elipse(hx + 2, hy + 1, 8, 9.5, 'Q'); elipse(hx + 2.5, hy + 1.5, 6.4, 7.6, (x, y, u, v) => tom(-u * 0.6 - v * 0.6, 'hyYk'));
  ret(hx + 2, hy - 1, 2, 6, 'Y'); ret(hx - 1, hy + 6, 8, 1, 'k'); // nariz e boca de cunho
  for (const x of [hx - 2, hx + 5]) { ret(x, hy - 1, 3, 3, 'Q'); if (o.olhos !== 0) { ret(x, hy, 3, 1, o.olhos === 2 ? 'w' : 'h'); ret(x, hy + 1, 3, 1, 'P'); } }
  if (!o.solta) chave(md, o.chave ?? 0.12); manga(od, md, MANTO, 5); mao(md);
  if (o.solta) { chave([X + 20, Y - 1], 1.45); balanca([X - 34, Y - 5], 4); }
  if (o.frente) for (const [a, b, c] of o.frente) ret(X + a, Y + b, 2, 2, c);
}

const quadros = [
  { pende: 0 }, { sobe: -1, pende: 1, pulso: 1 }, { sobe: -1, pende: 0, pulso: 2 }, { pende: -1, pulso: 3 },
  ...[0, 1, 2, 3, 4, 5].map(i => ({ inclina: 3, sobe: i % 3 === 1 ? -2 : 0, passo: [4, 2, -2, -4, -2, 2][i], pende: [2, 1, -1, -2, -1, 1][i], pulso: i, maoD: [X + 29, Y - 34 - (i % 3)], chave: 0.12 + [0.06, 0, -0.05, -0.06, 0, 0.05][i] })),
  // bater: recolhe, ergue, segura no alto, desce, impacto, volta
  { inclina: -4, maoD: [X + 20, Y - 44], chave: -0.4, pende: -1, pulso: 1 },
  { inclina: -6, maoD: [X + 20, Y - 64], chave: -0.85, pende: -2, olhos: 2, pulso: 2 },
  { inclina: -7, sobe: -1, maoD: [X + 18, Y - 67], chave: -1, pende: -2, olhos: 2, pulso: 3 },
  { inclina: 6, maoD: [X + 26, Y - 48], chave: 1, pende: 3, olhos: 2, pulso: 1 },
  { inclina: 9, sobe: 3, maoD: [X + 21, Y - 22], chave: 1.75, pende: 4, olhos: 2, pulso: 2, frente: [[52, -10, 'n'], [57, -3, 'h'], [49, 3, 'P'], [36, 5, 'n'], [59, -14, 'P'], [44, -16, 'h']] },
  { inclina: 5, sobe: 1, maoD: [X + 31, Y - 28], chave: 0.9, pende: 1 },
  { inclina: -7, sobe: 1, maoE: [X - 35, Y - 40], maoD: [X + 25, Y - 40], chave: -0.3, cabeca: [-3, -1], pende: -4, olhos: 2 },
  // fechada: encolhe, tranca a porta com a chave e ergue a balança
  { baixo: 6, porta: 1, gira: 0.4, maoE: [X - 27, Y - 66], maoD: [X + 24, Y - 30], chave: 0, pende: 3, olhos: 0, pulso: 1 },
  { baixo: 6, porta: 1, gira: 1, maoE: [X - 27, Y - 66], maoD: [X + 24, Y - 30], chave: 0, pende: -3, olhos: 0, pulso: 2 },
  // aberta: a porta escancara
  { inclina: -4, porta: 2, maoE: [X - 36, Y - 44], maoD: [X + 34, Y - 42], chave: 0.45, cabeca: [-1, -2], pende: -3, olhos: 2, pulso: 1 },
  { inclina: -3, porta: 2, maoE: [X - 36, Y - 43], maoD: [X + 34, Y - 41], chave: 0.4, cabeca: [-1, -1], pende: 3, olhos: 2, pulso: 2 },
  // ergue a chave em chamas
  { sobe: -2, inclina: -2, maoD: [X + 25, Y - 55], chave: 0.05, fogo: 3, olhos: 2, pende: 2, pulso: 2, porta: 1 },
  // queda: larga tudo, e o manto assenta como cinza
  { baixo: 16, inclina: 5, maoE: [X - 26, Y - 14], maoD: [X + 26, Y - 12], solta: 1, cabeca: [2, 2], porta: 1, pulso: 1 },
  { baixo: 31, inclina: 9, maoE: [X - 28, Y - 6], maoD: [X + 28, Y - 5], solta: 1, cabeca: [4, 4], olhos: 0, porta: 0, pulso: 3 },
];
const nomes = [...Array(4).fill('parado'), ...Array(6).fill('andar'), ...Array(6).fill('bater'), 'dano', 'fechada', 'fechada', 'aberta', 'aberta', 'chave', 'queda', 'queda'];
quadros.forEach((q, i) => f.peca(`${String(i).padStart(2, '0')}_${nomes[i]}`, 'cofre', [i % 6 * L, Math.floor(i / 6) * L, L, L], d => contadora(d, q)));
export default f;
