// Ícones de itens com silhueta própria. Folha de 80×64: cinco colunas e quatro linhas de 16×16.
// Cada ícone é desenhado sem contorno, em 14×14 no meio da casa; a tinta do jogo é passada no fim.
import { criarFolha } from '../cenario/folha.mjs';

const folha = criarFolha(80, 64, {
  A: '#cdeaf6', d: '#86b6d6', E: '#5f86b8', // prata-lua
  H: '#8a4430', k: '#1b1222', // cobre escuro, olho
  N: '#9fc6d6', O: '#5f8ba8', // lambari
  p: '#d9954f', Q: '#a85f33', T: '#6b3826', // assado
  W: '#c9c2f2', 9: '#8b80c8', 0: '#efe4f5', P: '#b79cc8', // peixe-lua e seda
});
let vez = 0;
const item = (nome, desenhar) => { const n = vez++; folha.peca(nome, 'Itens', [n % 5 * 16, Math.floor(n / 5) * 16, 16, 16], desenhar); };
const ler = (s, l) => s.trim().split('\n').map(x => { x = x.trim(); if (x.length !== l) throw new Error(`linha com ${x.length}, e não ${l}: ${x}`); return x; });
const quadro = s => ({ txt }) => txt(1, 1, ler(s, 14).join('\n'));
const espelho = (s, extra) => f => { f.txt(1, 1, ler(s, 7).map(l => l + [...l].reverse().join('')).join('\n')); extra?.(f); };
/** Peça na diagonal: t anda do cabo (-14) à ponta (14); d é a distância do eixo, negativa do lado da luz. */
const diagonal = cor => ({ p }) => { for (let y = 1; y < 15; y++) for (let x = 1; x < 15; x++) { const c = cor(x - y, x + y - 15); if (c) p(x, y, c); } };
const lado = (d, claro, meio, escuro) => (d < 0 ? claro : d > 0 ? escuro : meio);

// ---------- espadas ----------
item('espada_treino', diagonal((t, d) => { // tábua sem fio, ponta redonda e corda no cabo
  const a = Math.abs(d);
  if (t >= -4) return a <= 1 && t + a <= 11 ? (t === 3 || t === 4 ? 'B' : lado(d, 'a', 't', 'b')) : null;
  if (t >= -6) return a <= 4 ? lado(d, 't', 'b', 'B') : null;
  return a <= 1 && t >= -12 ? (((t + 20) >> 1) % 2 ? 's' : 'S') : null;
}));
item('espada_cobre', diagonal((t, d) => { // curta, em forma de folha, com pomo redondo
  const a = Math.abs(d);
  if (t >= -4) { const l = t < 0 ? 1 : t < 7 ? 2 : t < 10 ? 1 : 0; return a <= l && t <= 11 ? (d === 0 ? 'a' : d < 0 ? 'c' : 'q') : null; }
  if (t >= -6) return a <= 5 ? lado(d, 'q', 'H', 'H') : null;
  if (t >= -10) return a <= 1 ? lado(d, 't', 'b', 'B') : null;
  return a <= 1 ? lado(d, 'c', 'q', 'H') : null;
}));
item('espada_ferro', diagonal((t, d) => { // longa e reta, com sulco e guarda dourada
  const a = Math.abs(d);
  if (t >= -4) return a <= 1 && t + a <= 13 ? (t < 9 && d === 0 ? 'g' : lado(d, 'w', 'L', 'l')) : null;
  if (t >= -6) return a <= 5 ? (a >= 4 ? 'h' : lado(d, 'h', 'y', 'Y')) : null;
  if (t >= -11) return a <= 1 ? ((t + 20) % 3 ? 'r' : 'R') : null;
  return a <= 1 ? lado(d, 'h', 'y', 'Y') : null;
}));
item('espada_lua', diagonal((t, d) => { // sabre curvo, guarda dourada pequena
  if (t >= -4) { const e = d + Math.round(2.4 - (t - 3) ** 2 / 22), l = t > 10 ? 0 : 1; return Math.abs(e) <= l ? lado(e, 'i', 'A', 'd') : null; }
  if (t >= -6) return Math.abs(d) <= 3 ? lado(d, 'h', 'y', 'Y') : null;
  if (t >= -11) return Math.abs(d) <= 1 ? lado(d, 'd', 'E', 'E') : null;
  return Math.abs(d) <= 1 ? 'h' : null;
}));
item('espada_estelar', diagonal((t, d) => { // lâmina larga de cristal, dentada, com o Eco no meio
  const a = Math.abs(d);
  if (t >= -3) { const l = t >= 11 ? 1 : t >= 8 ? 2 : (t + 3) % 5 < 2 ? 4 : 3; return a <= l && t + a <= 14 ? (d === 0 && t < 10 ? 'e' : d < 0 ? (a === l ? 'w' : 'x') : (a === l ? 'z' : 'X')) : null; }
  if (t >= -6) return a <= 5 - (t === -6 ? 2 : 0) ? (a <= 1 ? 'e' : lado(d, 'z', 'z', 'Z')) : null;
  if (t >= -11) return a <= 1 ? lado(d, 'v', 'v', 'V') : null;
  return a <= 1 ? 'X' : null;
}));

// ---------- armaduras ----------
item('gibao_couro', espelho(`
  ..tb...
  ..atbB.
  ..atbbB
  ..atbbh
  ..tbbBh
  ..tbbhB
  ..tbbBh
  ..tbbhB
  ..tbbBB
  ..BBByy
  ..BBBYY
  ..atbbB
  ..tbb.B
  ..bB...`));
item('manto_seda', espelho(`
  ....w00
  ...w0PP
  ..w0PVV
  ..w00Pv
  .w00P0h
  .w0P00y
  .00P00P
  .00P00P
  w00P00P
  w0P000P
  w0P00PP
  00P00PP
  vyvvyvv
  .yy.yyy`));
item('cota_ferro', espelho(`
  .gLL...
  gLlLlg.
  LlgLglL
  lgLglLg
  gG.LglL
  GG.glLg
  ...LglL
  ...glLg
  ...LglL
  ...yYyh
  ...glLg
  ..LglLg
  ..glLgl
  ..gG.Gg`));
item('cota_lua', espelho(`
  .iiA...
  iAAAd..
  iAdEAAi
  dEEAAAA
  .E.AAAA
  ...iAAA
  ...dAAA
  ...dAAA
  ...EddA
  ...EEEd
  ..iAEAd
  ..AdEAd
  ..dE.dE
  ..E...E`, ({ txt }) => txt(6, 4, `
  .hy.
  hy..
  hy..
  .hhy`)));
item('cota_estelar', espelho(`
  x......
  xX.....
  wXXzx..
  xXzzXx.
  zzZXXXx
  .Z.zXXX
  ...zXxe
  ...zXee
  ...ZzXe
  ...ZZzX
  ...yYyh
  ..xzZXz
  ..Xz.Zz
  ..Z...Z`));

// ---------- peixes ----------
item('lambari', quadro(`
  ..............
  ..............
  ..............
  ......OO......
  ...OOOOOOO...h
  .OONNNNNNNOOhy
  OkNNNNNNNNNOhy
  ONNwNwNwNNNOhy
  .iIiiiiiiIIIhy
  ...iiiiii....h
  ....y..y......
  ..............
  ..............
  ..............`));
item('dourado', quadro(`
  ..............
  .....YYYY.....
  ....YyyyyY....
  ..YYyhhyyyY..n
  .YyhhyyyyyyYnn
  YkyyYyYyYyyynr
  YyyhyhyhyhyyR.
  YwyyYyYyYyyynr
  .hhhyyyyyyyYnn
  ..whhhhyyyY..n
  ....nwwhn.....
  .....n..n.....
  ..............
  ..............`));
item('peixe_lua', quadro(`
  ......99......
  .....9999.....
  ....9WWWW9....
  ..9WWWWWWWW9..
  .9WWWWWxWWWW9.
  .9WkWWWWWxWW9.
  9WWWWWWxWWWW99
  9wwWWWWWWxWW9W
  9wwwWWWxWWWW99
  .9wwwWWWWWWW9.
  .9wwwwwWWWWW9.
  ..9wwwwwwWW9..
  ....9wwww9....
  .....9999.....`));
item('lambari_assado', quadro(`
  ......at......
  .....QppQ.....
  ....QphppQ....
  ....QkppkQ....
  ....QTTppQ....
  ....QppTTQ....
  ....QTTppQ....
  ....QppTTQ....
  .....QppQ.....
  ......QQ......
  ....QppppQ....
  ....QT.tTQ....
  ......at......
  ......at......`));
item('dourado_assado', quadro(`
  ..............
  ..............
  .....QQQQ.....
  ...QQphhpQQ..Q
  .QQphhppppppQp
  QkppTppTppTppQ
  QpppTppTppTpQ.
  .QppTppTppTppQ
  f1QQppppppQQQp
  Lff1QQQQQQ1ffL
  wLLfhhyfff1LLl
  .LLhwhwyLLLLl.
  ...llhyhllll..
  ..............`));
item('peixe_lua_assado', quadro(`
  ......QQ......
  .....QQQQ.....
  ....QphppQ....
  ..QQphhppTQQ..
  .QppppppTTppQ.
  .QpkpppTTpppQ.
  QppppTppppTpQQ
  QpppTTpppTTpQp
  QppTTpppTTppQQ
  .QpppppTTpppQ.
  .f1pppTTpppfF.
  .ff1QppppQ1ff.
  ..FFf1QQ1fFF..
  .....FFFF.....`));

// ---------- machados ----------
const cabo = (t, d, cs) => (Math.abs(d) <= 1 && t >= -13 && t <= 10 ? lado(d, ...cs) : null);
item('machado_tosco', diagonal((t, d) => { // pedra lascada, amarrada com corda
  if (t >= 2 && t <= 7 && Math.abs(d) <= 2) return (t + d + 20) % 4 < 2 ? 's' : 'S';
  if (d < 0 && d >= -8 && Math.abs(t - 4.5) <= 3.6 - (d === -8 ? 2 : 0)) return d < -6 ? 'L' : (t * 3 + d * 5 + 90) % 7 < 2 ? 'G' : t > 5 ? 'l' : 'g';
  if (d > 2 && d <= 4 && Math.abs(t - 4.5) <= 2) return 'G';
  return cabo(t, d, ['t', 'b', 'B']);
}));
item('machado_ferro', diagonal((t, d) => { // um gume aberto
  if (d <= -2 && d >= -8 && Math.abs(t - 5) <= 1.5 + (-d - 2) * 0.62) return d <= -7 ? 'w' : d <= -5 ? 'L' : t > 5 ? 'l' : 'g';
  if (Math.abs(d) <= 3 && t >= 3 && t <= 7) return d > 1 ? 'G' : 'g';
  return t < -9 ? cabo(t, d, ['r', 'r', 'R']) : cabo(t, d, ['a', 't', 'b']);
}));
item('machado_lua', diagonal((t, d) => { // gume em lua crescente
  const c = Math.abs(t - 3), de = { '-8': 0, '-7': 0, '-6': 0, '-5': 3, '-4': 4 }[d], ate = { '-8': 2, '-7': 4, '-6': 5, '-5': 6, '-4': 6 }[d];
  if (c >= de && c <= ate) return d <= -7 ? 'i' : d === -6 ? 'A' : 'd';
  if (d <= 2 && d >= -5 && c <= 1) return d > 0 ? 'E' : 'h';
  if (t >= 8 && t <= 9 && Math.abs(d) <= 1) return 'h';
  return t < -9 ? cabo(t, d, ['h', 'y', 'Y']) : t <= 9 ? cabo(t, d, ['d', 'E', 'E']) : null;
}));
item('machado_estelar', diagonal((t, d) => { // dois gumes de cristal
  const a = Math.abs(d), c = Math.abs(t - 4);
  if (a <= 1 && c <= 1.5) return 'e';
  if (a >= 2 && a <= 8 && c <= 1 + (a - 2) * 0.75) return d < 0 ? (a >= 7 ? 'w' : a >= 5 ? 'x' : 'X') : (a >= 7 ? 'x' : a >= 5 ? 'X' : 'z');
  if (t >= 9 && t <= 12 && a <= 1) return 'X';
  return cabo(t, d, ['v', 'v', 'V']);
}));

export default folha;
