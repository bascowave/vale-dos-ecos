// Base das folhas de cenário: paleta, pincéis e o contorno que o jogo usa em tudo.
export const TINTA = '#2a1b33';
export const C = {
  t: '#c98a4e', b: '#9a6238', B: '#6e4128', a: '#e8bd7c', // madeira
  l: '#aaa3b2', g: '#8b8494', G: '#645d73', L: '#c9c3cf', // pedra e metal
  y: '#f2b63d', Y: '#b97a26', h: '#ffe08a', n: '#f08a3c', // palha e fogo
  r: '#d9553f', R: '#a33a35', w: '#fff6e0', s: '#f0dcb8', S: '#cfb48c',
  v: '#7a5bb0', V: '#573f86', e: '#7fe0c0', // roxo e verde do Eco
  f: '#6fa866', F: '#467f5a', D: '#2f5d52', // folhas
  j: '#8aa36a', J: '#566b4c', // brejo
  i: '#f6fafc', I: '#cddbe6', K: '#a3b7c6', // neve
  c: '#ee9a62', q: '#b8623c', // cobre
  1: '#a9c45c', 2: '#7d9f45', 3: '#55783c', 4: '#3b5a38', // copa quente
  5: '#ffc9d3', 6: '#f08fae', 7: '#c45d8c', 8: '#873f6f', // copa florida
  x: '#dcd0ff', X: '#a996f0', z: '#7a66d8', Z: '#4f3f9c', // estelita
  m: '#8d7a86', M: '#5f4d5e', // madeira morta
  u: '#5ba9bd', U: '#3f86a3', // água
  o: TINTA,
};
export const azar = (x, y, s = 0) => { let n = Math.imul(x, 374761393) ^ Math.imul(y, 668265263) ^ Math.imul(s + 1, 1442695041); n = Math.imul(n ^ (n >>> 13), 1274126177); return ((n ^ (n >>> 16)) >>> 0) / 4294967296; };

/** `extras`: cores a mais, só desta folha. */
export function criarFolha(largura, altura, extras = {}) {
  const cores = { ...C, ...extras };
  const pecas = {}, tinta = new Map();
  function peca(nome, regiao, [X, Y, l, a], desenhar, contorno = true) {
    const m = Array.from({ length: a }, () => Array(l).fill(null));
    const p = (x, y, c) => { x = Math.round(x); y = Math.round(y); if (x >= 0 && x < l && y >= 0 && y < a) m[y][x] = c ? cores[c] : null; };
    const ret = (x, y, w, h, c) => { for (let j = 0; j < h; j++) for (let i = 0; i < w; i++) p(x + i, y + j, c); };
    const txt = (x, y, s) => s.trim().split('\n').forEach((ln, j) => [...ln.trim()].forEach((c, i) => { if (c !== '.') p(x + i, y + j, c); }));
    const poste = (x, y, h, cs) => [...cs].forEach((c, i) => ret(x + i, y, 1, h, c)); // luz à esquerda, sombra à direita
    const linha = (x0, y0, x1, y1, cs) => { const n = Math.max(Math.abs(x1 - x0), Math.abs(y1 - y0), 1); for (let k = 0; k <= n; k++) [...cs].forEach((c, i) => p(x0 + (x1 - x0) * k / n + i, y0 + (y1 - y0) * k / n, c)); };
    const elipse = (cx, cy, rx, ry, cor) => { for (let y = Math.floor(cy - ry); y <= cy + ry; y++) for (let x = Math.floor(cx - rx); x <= cx + rx; x++) { const u = (x - cx) / rx, v = (y - cy) / ry; if (u * u + v * v <= 1) { const c = typeof cor === 'function' ? cor(x, y, u, v) : cor; if (c) p(x, y, c); } } };
    // Tufo de copa: cs vai do claro ao mais escuro. Tufos sobrepostos dão o volume.
    const tufo = (cx, cy, r, cs, ry = r * 0.88) => elipse(cx, cy, r, ry, (x, y, u, v) => { const luz = -u * 0.45 - v * 0.8 + (azar(x >> 1, y >> 1, cx) - 0.5) * 0.45; return luz > 0.42 ? cs[0] : luz > -0.12 ? cs[1] : luz > -0.62 ? cs[2] : cs[3]; });
    desenhar({ p, ret, txt, poste, linha, elipse, tufo, tem: (x, y) => m[y]?.[x] != null });
    const cheio = (x, y) => m[y]?.[x] != null;
    for (let y = 0; y < a; y++) for (let x = 0; x < l; x++) {
      if (cheio(x, y)) tinta.set(`${X + x},${Y + y}`, m[y][x]);
      else if (contorno && (cheio(x - 1, y) || cheio(x + 1, y) || cheio(x, y - 1) || cheio(x, y + 1))) tinta.set(`${X + x},${Y + y}`, TINTA);
    }
    pecas[nome] = { x: X, y: Y, l, a, regiao };
  }
  return { largura, altura, pecas, peca, pixels: () => [...tinta].map(([k, cor]) => { const [x, y] = k.split(',').map(Number); return [x, y, cor]; }) };
}
