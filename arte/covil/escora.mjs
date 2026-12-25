// A Escora Viva, chefe do Covil das Raízes. Quadros de 128x128, sola a 24 px da borda de baixo, virada para a direita.
// 0-3 parado, 4-9 andar, 10-15 bater, 16 levar dano (a mesma ordem das outras criaturas) e os golpes próprios:
// 17-19 escorar o teto (peito aberto), 20-21 prender com raízes, 22-23 queda.
import { criarFolha, azar } from '../cenario/folha.mjs';

const f = criarFolha(768, 512, { A: '#d19a68', E: '#a26a48', H: '#74453a', J: '#4c2c33', P: '#ff6a2c', Q: '#4a4152' });
const L = 128, CASCA = 'AEHJ', FUNDO = 'EHJJ', VIGA = 'abBJ', BROTO = '1234';

const curva = (pts, n = 40) => { // Bézier de 2 a 4 pontos
  const o = []; for (let k = 0; k <= n; k++) { let q = pts.map(p => [...p]); const t = k / n; while (q.length > 1) q = q.slice(1).map((b, i) => [q[i][0] + (b[0] - q[i][0]) * t, q[i][1] + (b[1] - q[i][1]) * t]); o.push([...q[0], t]); } return o;
};

function escora(d, o) {
  const { p, elipse } = d;
  // Raiz: grossa em `a`, fina em `b`, com fibras ao longo e uma borda escura que a separa do que está atrás.
  const raiz = (pts, a, b, cs = CASCA, s = 0) => {
    const c = curva(pts), xs = c.map(q => q[0]), ys = c.map(q => q[1]), R = Math.max(a, b) + 2;
    for (let y = Math.floor(Math.min(...ys) - R); y <= Math.max(...ys) + R; y++) for (let x = Math.floor(Math.min(...xs) - R); x <= Math.max(...xs) + R; x++) {
      let m = 1e9, w; for (const q of c) { const r = a + (b - a) * q[2], e = Math.hypot(x - q[0], y - q[1]) - r; if (e < m) { m = e; w = [q, r]; } }
      if (m > 0.9) continue; if (m > 0) { p(x, y, 'J'); continue; }
      const [q, r] = w, u = (x - q[0]) / r, v = (y - q[1]) / r;
      const fibra = r > 2 ? (azar(Math.round((u - v) * r * 0.7), Math.floor(q[2] * 5), s) - 0.5) * 0.55 : 0, luz = -u * 0.5 - v * 0.75 + fibra;
      p(x, y, cs[luz > 0.45 ? 0 : luz > -0.1 ? 1 : luz > -0.6 ? 2 : 3]);
    }
  };
  const X = 64 + (o.x || 0), Y = 104, b = o.sobe || 0, inc = o.inclina || 0;
  const quadril = [X - 2, Y - 21 + b], peito = [X + inc, Y - 39 + b], ombroE = [peito[0] - 14, peito[1] - 4], ombroD = [peito[0] + 14, peito[1] - 4];
  const [me, md] = [o.maoE, o.maoD].map((m, i) => m || [X + (i ? 24 : -25), Y - 3]);
  const cotovelo = (a, m, lado) => [(a[0] + m[0]) / 2 + lado * (o.abre ?? 9), (a[1] + m[1]) / 2 - 3];
  const mao = (m, cima, s) => { // punho de raízes, com dedos
    const k = cima ? -1 : 1; elipse(m[0], m[1] - 2 * k, 5, 4.4, 'J');
    for (const [i, dx] of [[0, -5], [1, -1.5], [2, 2], [3, 5]]) raiz([[m[0] + dx * 0.5, m[1] - 3 * k], [m[0] + dx, m[1] - k], [m[0] + dx * 1.15, m[1] + 2 * k]], 2, 1, CASCA, s + i);
  };
  const braco = (a, m, lado, cs, s) => { const c = cotovelo(a, m, lado); raiz([a, c, m], 5.4, 4.2, cs, s); raiz([[a[0] - 2, a[1] + 2], [c[0] - lado * 3, c[1] + 2], [m[0] + 2, m[1] - 2]], 1.4, 0.9, 'AAEH', s + 1); mao(m, o.cima, s); };

  // costas: viga antiga atravessada nos ombros, com a lanterna de mina na ponta
  const viga = () => {
    const g = o.viga || 0, cx = peito[0], cy = o.vigaY ?? peito[1] - 11, e = [cx - 27, cy + 1 - g], r = [cx + 27, cy + 1 + g];
    for (let x = e[0]; x <= r[0]; x++) { const y = Math.round(e[1] + (r[1] - e[1]) * (x - e[0]) / 54); [...'abbBBJ'].forEach((c, i) => p(x, y - 3 + i, i > 0 && i < 5 && azar(Math.round(x - cx) >> 2, i, 3) > 0.72 ? (i < 3 ? 'B' : 'J') : c)); }
    for (const x of [e[0], e[0] + 1]) for (let i = 0; i < 6; i++) p(x, Math.round(e[1]) - 3 + i, i % 3 ? 's' : 'a');
    for (const dx of [-17, 17]) { const y = Math.round(e[1] + (r[1] - e[1]) * (27 + dx) / 54); for (let i = -4; i < 4; i++) { p(cx + dx, y + i, 'g'); p(cx + dx + 1, y + i, 'Q'); } p(cx + dx, y - 2, 'L'); }
    const lx = Math.round(r[0] - 3 + (o.balanco || 0)), ly = Math.round(r[1] + 5); // lanterna
    p(r[0] - 3, r[1] + 3, 'Q'); p((r[0] - 3 + lx) / 2, r[1] + 4, 'Q');
    d.txt(lx - 3, ly, o.apagada ? '.QQQQ.\nQGGGGQ\nQGQQGQ\nQGQQGQ\nQGGGGQ\n.QQQQ.' : '.QggQ.\nQyhhyQ\nQhwwhQ\nQyhhyQ\nQnyynQ\n.QQQQ.');
  };

  // pernas: feixes que se espalham no chão
  const pe = (px, lado, s, cs) => { const [fx, fy] = px; raiz([[quadril[0] + lado * 5, quadril[1]], [fx - lado, fy - 13], [fx, fy - 3]], 7, 4.5, cs, s); for (const [i, dx] of [[0, -7], [1, -2], [2, 4], [3, 8]]) raiz([[fx, fy - 5], [fx + dx * 0.7, fy - 3], [fx + dx, fy - 1]], 2.6, 1, cs, s + i); };
  const pes = o.pes || [[X - 12, Y], [X + 11, Y]];

  if (o.cima && o.vigaY == null) viga();
  if (o.tras) o.tras(raiz, X, Y);
  braco(ombroE, me, -1, FUNDO, 11);
  pe(pes[0], -1, 21, FUNDO); pe(pes[1], 1, 31, CASCA);
  // tronco trançado
  raiz([quadril, [quadril[0] - 1, (quadril[1] + peito[1]) / 2], peito], 10, 15, CASCA, 41);
  for (const [i, k] of [[0, -11], [1, -6], [2, 7], [3, 12]]) raiz([[peito[0] + k, peito[1] - 9], [peito[0] + k * 1.25, peito[1] + 7], [quadril[0] + k * 0.55, quadril[1] + 7]], 2.8, 1.8, i % 2 ? CASCA : FUNDO, 50 + i);
  // brasa no peito: fechada por raízes ou aberta
  const br = o.brasa ?? 1, bx = Math.round(peito[0] + 2), by = Math.round(peito[1] + 6);
  if (br >= 2) {
    const r = br === 3 ? 8 : 7; elipse(bx, by, r + 1.6, r + 2.6, 'J');
    elipse(bx, by, r - 0.5, r + 0.5, (x, y, u, v) => { const q = u * u + v * v + (azar(x, y, br) - 0.5) * 0.25; return q < 0.16 ? 'w' : q < 0.38 ? 'h' : q < 0.66 ? 'n' : 'P'; });
    for (const k of [-1, 1]) for (const dy of [-6, 0, 6]) raiz([[bx + k * 12, by + dy * 1.1], [bx + k * 10, by + dy * 1.4 - 2], [bx + k * 7.5, by + dy * 1.3]], 1.8, 0.7, CASCA, 60 + dy);
  } else {
    elipse(bx, by, 7, 8, 'J');
    elipse(bx, by, 5.8, 6.8, (x, y, u, v) => { const q = u * u + v * v; return br === 0 ? (q < 0.4 ? 'M' : 'J') : q < 0.3 ? (o.pulso ? 'h' : 'n') : q < 0.7 ? 'P' : 'R'; });
    raiz([[bx - 8, by - 5], [bx, by - 4], [bx + 8, by + 1]], 1, 0.8, CASCA, 71); raiz([[bx + 8, by - 7], [bx - 1, by + 1], [bx - 7, by + 6]], 1, 0.8, CASCA, 72);
  }
  if (br) for (const [dx, dy] of [[-8, 9], [-9, 10], [8, 12], [9, 13], [4, 14], [4, 15], [-5, -7], [-6, -8]]) p(bx + dx, by + dy, 'P'); // rachaduras quentes
  if (!o.cima && o.vigaY == null) viga();
  // cabeça baixa, sob a viga: nó de madeira com barba de raízes finas
  const hx = Math.round(peito[0] + 4 + (o.cabeca?.[0] || 0)), hy = Math.round(peito[1] - 9 + (o.cabeca?.[1] || 0));
  for (const [i, k] of [[0, -5], [1, -2], [2, 1], [3, 4], [4, 7]]) raiz([[hx + k * 0.8, hy + 3], [hx + k, hy + 7], [hx + k * 0.9 + 1, hy + 9 + (i % 2) * 3]], 1.5, 0.6, i % 2 ? CASCA : FUNDO, 80 + i);
  raiz([[hx - 1, hy - 4], [hx + 1, hy + 3]], 7, 6, CASCA, 90);
  for (const [k, h] of [[-6, 6], [-2, 9], [3, 7], [7, 9]]) raiz([[hx + k * 0.7, hy - 7], [hx + k, hy - 9], [hx + k * 1.35, hy - 7 - h]], 1.7, 0.6, CASCA, 95 + k); // galhos
  d.ret(hx - 4, hy - 2, 11, 1, 'J'); d.ret(hx - 4, hy - 1, 5, 3, 'J'); d.ret(hx + 3, hy - 1, 5, 3, 'J');
  if (o.olhos !== 0) { const c = o.olhos === 2 ? 'w' : 'h', c2 = o.olhos === 2 ? 'h' : 'n'; for (const x of [hx - 3, hx + 4]) { d.ret(x, hy - 1, 3, 1, c); d.ret(x, hy, 3, 1, c2); } }
  if (o.boca) { d.ret(hx - 1, hy + 4, 6, 3, 'J'); d.ret(hx, hy + 5, 4, 1, br ? 'P' : 'J'); }
  // broto e musgo: ainda está viva
  const tufo = (x, y, r) => elipse(x, y, r * 1.5, r, (a, c, u, v) => BROTO[-v * 0.8 - u * 0.4 + azar(a, c, 5) * 0.6 > 0.7 ? 0 : v < 0 ? 1 : v < 0.6 ? 2 : 3]);
  tufo(ombroE[0] - 2, ombroE[1] - 3, 2.8); tufo(ombroD[0] + 3, ombroD[1] - 3, 2.2);
  d.txt(Math.round(hx + 8), hy - 20, '1..1.\n21.12\n.212.\n..3..');
  braco(ombroD, md, 1, CASCA, 12);
  if (o.vigaY != null) { viga(); for (const [m, s] of [[me, 1], [md, 2]]) for (const dx of [-3, 0, 3]) raiz([[m[0] + dx, m[1] + 2], [m[0] + dx, m[1] - 3]], 1.4, 1, CASCA, s + dx); } // dedos por cima da viga
  if (o.frente) o.frente(raiz, X, Y, d);
}

const X = 64, Y = 104, passo = [[-7, 0], [-2, -4], [5, -2], [7, 0], [3, 0], [-3, 0]];
const quadros = [
  { balanco: 0 }, { sobe: -1, balanco: 1, pulso: 1 }, { sobe: -1, balanco: 0, pulso: 1 }, { balanco: -1 },
  ...passo.map(([a, h], i) => { const [c, j] = passo[(i + 3) % 6]; return { sobe: i % 3 === 1 ? -2 : 0, inclina: 2, balanco: [2, 1, -1, -2, -1, 1][i], pes: [[X - 11 + a, Y + h], [X + 11 + c, Y + j]], maoE: [X - 24 + c, Y - 4 + j], maoD: [X + 25 + a, Y - 4 + h], pulso: i % 2 }; }),
  // bater: recolhe, ergue, segura no alto, desce, impacto, volta
  { inclina: -4, sobe: 2, maoD: [X + 17, Y - 22], maoE: [X - 26, Y - 10], balanco: -2, pulso: 1 },
  { inclina: -5, sobe: -1, cima: 1, maoD: [X + 14, Y - 74], maoE: [X - 24, Y - 66], balanco: -2, olhos: 2, pulso: 1 },
  { inclina: -5, sobe: -2, cima: 1, maoD: [X + 12, Y - 79], maoE: [X - 22, Y - 72], balanco: -1, olhos: 2, pulso: 1, boca: 1 },
  { inclina: 6, sobe: 1, maoD: [X + 38, Y - 32], maoE: [X + 16, Y - 28], balanco: 3, olhos: 2, boca: 1, viga: 2 },
  { inclina: 9, sobe: 5, maoD: [X + 38, Y - 1], maoE: [X + 20, Y + 1], balanco: 3, olhos: 2, boca: 1, viga: 4, frente: (r, x, y, d) => { for (const [a, b, c] of [[26, -4, 'E'], [48, -9, 'A'], [52, -2, 'E'], [30, 6, 'H'], [46, 6, 'E'], [14, 6, 'H'], [55, -13, 'n']]) d.ret(x + a, y + b, 2, 2, c); } },
  { inclina: 5, sobe: 2, maoD: [X + 31, Y - 4], maoE: [X - 12, Y - 3], balanco: 1, viga: 2 },
  { inclina: -6, sobe: 1, maoD: [X + 24, Y - 14], maoE: [X - 32, Y - 12], cabeca: [-3, -2], balanco: 3, boca: 1, viga: -3, olhos: 2 },
  // escorar: ergue os braços para segurar o teto e o peito se abre
  { sobe: 1, cima: 1, maoD: [X + 22, Y - 60], maoE: [X - 23, Y - 60], vigaY: Y - 62, brasa: 1, pulso: 1, boca: 1 },
  { sobe: -3, cima: 1, maoD: [X + 21, Y - 82], maoE: [X - 22, Y - 82], vigaY: Y - 84, brasa: 2, olhos: 1, cabeca: [-1, -1], boca: 1, abre: 7 },
  { sobe: -2, cima: 1, maoD: [X + 21, Y - 81], maoE: [X - 22, Y - 81], vigaY: Y - 83, brasa: 3, olhos: 2, cabeca: [-1, 0], boca: 1, abre: 8 },
  // prender: enterra as mãos e as raízes saem mais longe
  { sobe: 6, inclina: 4, maoD: [X + 27, Y], maoE: [X - 22, Y + 1], pulso: 1, olhos: 2, viga: 1 },
  { sobe: 8, inclina: 5, maoD: [X + 28, Y + 3], maoE: [X - 22, Y + 3], pulso: 1, olhos: 2, boca: 1, viga: 1, frente: r => { r([[X + 40, Y + 4], [X + 45, Y - 8], [X + 39, Y - 17]], 3, 0.7, CASCA, 7); r([[X + 50, Y + 5], [X + 55, Y - 3], [X + 51, Y - 11]], 2.4, 0.6, FUNDO, 8); r([[X - 38, Y + 4], [X - 44, Y - 6], [X - 39, Y - 13]], 2.6, 0.6, FUNDO, 9); } },
  // queda: ajoelha, a brasa apaga e o broto continua verde
  { sobe: 9, inclina: 3, maoD: [X + 24, Y], maoE: [X - 24, Y], brasa: 1, olhos: 1, cabeca: [2, 4], viga: 4, balanco: 1 },
  { sobe: 20, inclina: 9, maoD: [X + 34, Y + 1], maoE: [X - 22, Y + 2], brasa: 0, olhos: 0, cabeca: [5, 9], viga: 11, apagada: 1, pes: [[X - 17, Y + 1], [X + 13, Y + 2]] },
];
const nomes = ['parado', 'parado', 'parado', 'parado', ...Array(6).fill('andar'), ...Array(6).fill('bater'), 'dano', ...Array(3).fill('escorar'), 'prender', 'prender', 'queda', 'queda'];
quadros.forEach((q, i) => f.peca(`${String(i).padStart(2, '0')}_${nomes[i]}`, 'covil', [i % 6 * L, Math.floor(i / 6) * L, L, L], d => escora(d, q)));
export default f;
