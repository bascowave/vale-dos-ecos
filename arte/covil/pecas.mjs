// Peças da luta no Covil das Raízes: casulo (inteiro, pulsando, rachado, aberto) e a raiz que prende (aviso, brota, fecha, solta).
import { criarFolha, azar } from '../cenario/folha.mjs';
const f = criarFolha(192, 96, { A: '#d19a68', E: '#a26a48', H: '#74453a', J: '#4c2c33', P: '#ff6a2c' });
const fio = (d, pts, a, b, cs) => { for (let k = 0; k <= 30; k++) { const t = k / 30, q = i => (1 - t) ** 2 * pts[0][i] + 2 * t * (1 - t) * pts[1][i] + t * t * pts[2][i], r = a + (b - a) * t; d.elipse(q(0), q(1), Math.max(r, 0.6), Math.max(r, 0.6), (x, y, u, v) => cs[-u - v > 0.5 ? 0 : -u - v > -0.4 ? 1 : 2]); } };

['inteiro', 'pulsa', 'rachado', 'aberto'].forEach((n, i) => f.peca(`casulo_${n}`, 'covil', [i * 48, 0, 48, 48], d => {
  const r = n === 'pulsa' ? 1 : 0, cy = 25;
  for (const [a, b] of [[-17, 45], [-9, 46], [9, 46], [17, 45]]) fio(d, [[24 + a * 0.4, 36], [24 + a * 0.8, 39], [24 + a, b]], 2.4, 0.7, 'EHJ');
  if (n === 'aberto') {
    d.elipse(24, 37, 12, 6, 'J'); d.elipse(24, 37, 9, 3.5, 'H');
    for (const [x, tx, ty] of [[13, 7, 20], [18, 14, 26], [31, 36, 24], [36, 42, 19]]) fio(d, [[x, 38], [x + (tx - x) * 0.2, 30], [tx, ty]], 3, 0.7, 'AEH');
    d.txt(21, 33, '1.1\n212\n.3.'); return;
  }
  d.elipse(24, cy, 12 + r, 16 + r, (x, y, u, v) => { const fibra = Math.sin((x + Math.sin(y / 5) * 3) * 1.25) * 0.3, l = -u * 0.55 - v * 0.6 + fibra; return 'AEHJ'[l > 0.5 ? 0 : l > -0.05 ? 1 : l > -0.55 ? 2 : 3]; });
  for (const [y, s, k] of [[14, 1, 8], [35, -1, 9]]) fio(d, [[24 - k, y + 2 * s], [24, y - 3 * s], [24 + k, y + 2 * s]], 1.4, 1.1, 'AEJ');
  d.elipse(24, cy, 5 + r, 8 + r, (x, y, u, v) => (u * u + v * v < 0.6 ? (r ? 'w' : 'h') : r ? 'h' : 'n')); // alguém guardado lá dentro
  d.elipse(24, cy - 3, 1.6, 1.8, 'J'); d.elipse(24, cy + 3, 2.6, 3.4, 'J'); // silhueta encolhida
  if (n === 'rachado') { [[17, 11], [19, 14], [17, 17], [20, 20], [18, 23], [21, 27], [30, 14], [28, 17], [31, 20], [29, 30], [31, 33]].forEach(([x, y], k, l) => { d.ret(x, y, 2, 3, 'P'); d.p(x, y + 1, 'h'); }); d.ret(9, 41, 3, 2, 'E'); d.ret(37, 42, 2, 2, 'H'); }
  d.txt(28, 8, '1.1\n212\n.3.');
}));
['aviso', 'brota', 'fecha', 'solta'].forEach((n, i) => f.peca(`raiz_${n}`, 'covil', [i * 48, 48, 48, 48], d => {
  if (n === 'aviso') { for (let k = 0; k < 7; k++) { const a = k / 7 * 6.283, x = 24 + Math.cos(a) * 13, y = 36 + Math.sin(a) * 6; d.linha(24 + Math.cos(a) * 4, 36 + Math.sin(a) * 2, x, y, k % 2 ? 'P' : 'n'); d.elipse(x, y, 2, 1.4, k % 2 ? 'H' : 'E'); } return; }
  const h = { brota: 13, fecha: 25, solta: 9 }[n], tras = [[12, 1], [36, -1], [24, 0]], frente = [[9, 1], [18, 1], [30, -1], [39, -1]];
  const volta = n === 'fecha' ? 0.85 : n === 'brota' ? 0.25 : -0.4;
  for (const [x, s] of tras) fio(d, [[x, 34], [x - s * 5, 34 - h * 0.7], [x + s * 11 * volta, 33 - h]], 2.6, 0.6, 'EHJ');
  for (const [x, s] of frente) fio(d, [[x, 41], [x - s * 5, 41 - h * 0.7], [x + s * 13 * volta, 39 - h]], 3.1, 0.7, 'AEH');
  if (n === 'fecha') for (const y of [24, 31]) fio(d, [[11, y + 1], [24, y + 6], [37, y]], 1.7, 1.4, 'AEH');
}));
export default f;
