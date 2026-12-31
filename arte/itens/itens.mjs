// Ícones de itens com silhueta própria. Folha de 80×224: cinco colunas e catorze linhas de 16×16.
// Cada ícone é desenhado sem contorno, em 14×14 no meio da casa; a tinta do jogo é passada no fim.
import { criarFolha } from '../cenario/folha.mjs';

const folha = criarFolha(80, 224, {
  A: '#cdeaf6', d: '#86b6d6', E: '#5f86b8', // prata-lua
  H: '#8a4430', k: '#1b1222', // cobre escuro, olho
  N: '#9fc6d6', O: '#5f8ba8', // lambari
  p: '#d9954f', Q: '#a85f33', T: '#6b3826', // assado
  $: '#c3d3ea', '%': '#8499bd', '&': '#50648c', '(': '#e3a58a', ')': '#8a5f52', '=': '#5f3d3c', // aço e aroeira
  W: '#c9c2f2', 9: '#8b80c8', 0: '#efe4f5', P: '#b79cc8', // peixe-lua e seda
  '@': '#f0c4ff', '#': '#c86ee8', '^': '#7c38a8', '~': '#4b2a66', // ecolita (roxo-âmbar)
  '!': '#ffe49c', '?': '#f2a83b', '+': '#9e5b2c', ';': '#ff783c', ':': '#64546e', // âmbar, bronze e cinza viva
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

// ---------- picaretas ----------
/** Cabeça em arco: `meia` é o alcance de cada ponta; `curva`, quanto elas caem para o lado do cabo. */
const arco = (t, d, meia, curva, grossura) => { const a = Math.abs(d), q = t - (7 - d * d / curva); return a <= meia && Math.abs(q) <= grossura * (1 - a / (meia + 3)) + 0.35 ? q : null; };
item('picareta_tosca', diagonal((t, d) => { // duas lascas de pedra amarradas com corda
  if (Math.abs(d) <= 2 && t >= 4 && t <= 9) return (t + d + 20) % 4 < 2 ? 's' : 'S';
  const q = arco(t, d, 7, 24, 2.6); if (q !== null) return (t * 3 + d * 5 + 90) % 7 < 2 ? 'G' : q > 0.6 ? 'L' : q > -1 ? 'l' : 'g';
  return cabo(t, d, ['t', 'b', 'B']);
}));
item('picareta_ferro', diagonal((t, d) => { // pontas finas e compridas
  if (Math.abs(d) <= 1 && t >= 4 && t <= 9) return d > 0 ? 'G' : 'g';
  const q = arco(t, d, 9, 17, 2); if (q !== null) return Math.abs(d) >= 8 ? 'w' : q > 0.5 ? 'L' : q > -0.8 ? 'l' : 'G';
  return t < -9 ? cabo(t, d, ['r', 'r', 'R']) : cabo(t, d, ['a', 't', 'b']);
}));
item('picareta_lua', diagonal((t, d) => { // um bico em crescente e um martelo do outro lado
  if (Math.abs(d) <= 1 && t >= 4 && t <= 9) return 'hy'[+(d > 0)];
  if (d > 1 && d <= 5 && Math.abs(t - 6) <= (d >= 4 ? 2 : 1)) return d >= 5 ? 'E' : t > 6 ? 'A' : 'd';
  const q = d < 0 ? arco(t, d, 8, 14, 2.4) : null; if (q !== null) return q > 0.5 ? 'i' : q > -0.8 ? 'A' : 'd';
  return t < -9 ? cabo(t, d, ['h', 'y', 'Y']) : t <= 8 ? cabo(t, d, ['d', 'E', 'E']) : null;
}));
item('picareta_estelar', diagonal((t, d) => { // cristais em leque, com o Eco no encaixe
  const a = Math.abs(d); if (a <= 1 && t >= 5 && t <= 8) return 'e';
  const q = arco(t, d, 9, 15, a % 4 < 2 ? 3.2 : 2); if (q !== null) return q > 1 ? 'w' : q > 0 ? 'x' : q > -1.2 ? 'X' : 'z';
  return t <= 4 ? cabo(t, d, ['v', 'v', 'V']) : null;
}));

// ---------- varas: caniço na diagonal, linha caindo da ponta ----------
const canico = (cs, punho, curva = 0) => ({ p }) => { for (let y = 1; y < 15; y++) for (let x = 1; x < 15; x++) { const t = x - y, d = x + y - 15 + (curva && t > 0 ? Math.round(t * t / curva) : 0); if (t <= 11 && (d === 0 || d === 1)) p(x, y, (t < -7 ? punho : cs)[d]); } };
const fio = ({ p }, x, de, ate, c) => { for (let y = de; y <= ate; y++) p(x, y, c); };
item('vara_tosca', f => { // galho torto, com broto e boia de cortiça
  canico('tB', 'bB')(f); f.p(7, 6, 'b'); f.p(6, 5, 'f'); f.p(6, 6, 'F'); f.p(10, 7, 'B');
  fio(f, 13, 3, 11, 's'); f.ret(12, 7, 3, 1, 'r'); f.ret(12, 8, 3, 1, 'w');
});
item('vara_ferro', f => { // molinete e anzol de ferro
  canico('ab', 'rR')(f); f.p(9, 6, 'L'); f.p(12, 3, 'L');
  f.ret(6, 10, 3, 3, 'l'); f.p(7, 11, 'G'); f.p(6, 10, 'w'); f.p(9, 12, 'g');
  fio(f, 13, 3, 11, 'I'); f.p(13, 12, 'L'); f.p(12, 13, 'l'); f.p(11, 12, 'l');
});
item('vara_lua', f => { // prata, anéis dourados e isca em lua
  canico('AE', 'yY')(f); for (const [x, y] of [[6, 9], [9, 6], [11, 4]]) { f.p(x, y, 'h'); f.p(x + 1, y, 'Y'); }
  fio(f, 13, 3, 9, 'i'); f.txt(11, 10, `
    .hh.
    hy..
    hy..
    .hh.`);
});
item('vara_estelar', f => { // cristal na ponta e isca de estelita
  canico('Xz', 'vV')(f); f.p(5, 10, 'e'); f.p(9, 6, 'e'); f.p(4, 8, 'x'); f.p(8, 4, 'x'); f.p(8, 5, 'X'); f.p(5, 8, 'X');
  f.ret(12, 1, 2, 2, 'x'); f.p(13, 1, 'w'); fio(f, 13, 3, 8, 'e'); f.txt(12, 9, `
    .w.
    wxX
    xXz
    .z.`);
});

// ---------- foices: lâmina entre dois círculos, cabo embaixo ----------
const lamina = (R, r, dx, dy, cor) => ({ p }) => { for (let y = 1; y < 15; y++) for (let x = 1; x < 15; x++) { const fora = Math.hypot(x - 8, y - 7), dentro = Math.hypot(x - 8 - dx, y - 7 - dy); if (fora <= R && dentro > r && !(x < 5 && y > 3)) { const c = cor(fora, dentro - r, x, y); if (c) p(x, y, c); } } };
const punho = (f, a, b, c) => { for (let k = 0; k < 5; k++) { f.p(5 - k, 10 + k, a); f.p(6 - k, 10 + k, b); if (k < 4) f.p(6 - k, 11 + k, c); } };
item('foice_tosca', f => { // lasca de pedra dentada
  lamina(6, 4, -1, -0.8, (o, i, x, y) => ((x * 5 + y * 3) % 7 === 0 ? 'G' : i < 0.9 ? ((x + y) % 2 || x < 9 ? 'L' : null) : o > 5 ? 'g' : 'l'))(f); punho(f, 't', 'b', 'B'); f.ret(4, 10, 3, 2, 's'); f.p(5, 11, 'S'); f.p(4, 10, 'S');
});
item('foice_ferro', f => { lamina(6.4, 4.7, -1.1, -1, (o, i) => (i < 0.9 ? 'w' : o > 5.4 ? 'g' : 'L'))(f); punho(f, 'a', 't', 'b'); f.p(5, 10, 'G'); f.p(6, 10, 'G'); f.p(6, 11, 'G'); });
item('foice_lua', f => { lamina(6.7, 5, -1.8, -1.2, (o, i) => (i < 0.9 ? 'i' : o > 5.7 ? 'd' : 'A'))(f); punho(f, 'd', 'E', 'E'); f.p(5, 10, 'h'); f.p(6, 10, 'y'); f.p(6, 11, 'Y'); f.p(1, 14, 'h'); });
item('foice_estelar', f => { // dorso em pontas de cristal
  lamina(6.2, 4.4, -1.3, -1, (o, i) => (i < 0.9 ? 'w' : o > 5.3 ? 'z' : 'X'))(f); for (const [x, y] of [[14, 3], [14, 8], [12, 12], [8, 14]]) f.p(x, y, 'x'); punho(f, 'v', 'v', 'V'); f.ret(5, 10, 2, 2, 'e');
});

// ---------- materiais ----------
item('couro', espelho(`
  tb.....
  att..bt
  .attttt
  ..attat
  ..tttaa
  ..btttt
  ..btttt
  ..btttt
  ..bttta
  .bttttt
  attttbt
  atbbttb
  .b..btb
  .....BB`));
item('seda', f => { // carretel, com um fio solto
  f.ret(3, 2, 9, 2, 't'); f.ret(3, 2, 9, 1, 'a'); f.ret(3, 12, 9, 2, 'b'); f.ret(3, 12, 9, 1, 't');
  for (let y = 4; y < 12; y++) for (let x = 4; x < 11; x++) f.p(x, y, x === 10 ? 'P' : (x + y * 2) % 5 === 0 ? 'P' : x < 6 ? 'w' : '0');
  for (const [x, y] of [[11, 6], [12, 7], [13, 8], [13, 9], [12, 10], [13, 11]]) f.p(x, y, 'w');
});
item('carapaca', f => { // casco em gomos, com espinhos na borda
  f.elipse(7.5, 10, 6.4, 7.4, (x, y, u, v) => (y > 10 ? null : v < -0.95 ? 'n' : (Math.abs(u) / Math.sqrt(1 - Math.min(0.95, v * v)) * 3 + 0.5) % 1.5 < 0.3 ? 'R' : -u * 0.6 - v > 0.75 ? 'n' : u > 0.55 ? 'R' : 'r'));
  f.ret(1, 11, 14, 1, 'R'); f.ret(2, 12, 12, 1, 'c'); for (const x of [2, 5, 9, 12]) f.ret(x, 13, 2, 1, 's'); f.p(5, 5, 'h'); f.p(4, 6, 'h');
});
item('pele_branca', f => { // rolo de pele, preso com tiras
  for (let y = 4; y < 12; y++) for (let x = 2; x < 14; x++) f.p(x, y, y < 6 ? 'i' : y < 9 ? ((x + y) % 4 ? 'I' : 'i') : (x + y) % 3 ? 'K' : 'I');
  for (const x of [3, 6, 8, 11, 13]) f.p(x, 3, 'i'); for (const x of [6, 9, 12]) f.p(x, 12, 'K');
  f.elipse(4, 8, 2.9, 4, (x, y, u, v) => { const r = Math.hypot(u, v); return r > 0.72 ? 'i' : r > 0.4 ? 'K' : 'I'; });
  for (const x of [8, 11]) { f.ret(x, 4, 1, 4, 't'); f.ret(x, 8, 1, 4, 'B'); }
});
item('nucleo', f => { // pedra rachada com o brilho dentro
  f.elipse(7.5, 7.5, 6.4, 6.4, (x, y, u, v) => (-u - v > 0.75 ? 'L' : u + v > 0.7 ? 'G' : 'g'));
  f.elipse(7.5, 7.5, 3.2, 3.2, (x, y, u, v) => (Math.hypot(u, v) < 0.5 ? 'w' : -u - v > 0 ? 'e' : 'u'));
  for (const [x, y] of [[4, 4], [3, 3], [11, 4], [12, 5], [11, 11], [10, 12], [4, 11], [3, 10]]) f.p(x, y, 'e');
});
item('nucleo_gelo', f => { // floco sólido de seis pontas
  const c = { x: 7.5, y: 7.5 }; for (let k = 0; k < 6; k++) { const a = k * Math.PI / 3 + Math.PI / 6; for (let r = 2; r <= 6.4; r += 0.5) { const x = c.x + Math.cos(a) * r, y = c.y + Math.sin(a) * r; f.p(x, y, r > 5 ? 'i' : 'A'); if (r > 3.4 && r < 4.6) for (const s of [-1, 1]) f.p(x + Math.cos(a + s * 1.05) * 1.6, y + Math.sin(a + s * 1.05) * 1.6, 'd'); } }
  f.elipse(7.5, 7.5, 3, 3, (x, y, u, v) => (Math.hypot(u, v) < 0.45 ? 'i' : -u - v > 0 ? 'A' : 'E'));
});

// ---------- flores ----------
item('erva_sol', quadro(`
  ......h.......
  ..h..hh..h....
  ...hyhhyh.....
  ...yhnnhy.....
  .hhhnRRnhhh...
  ..hynRRnyh....
  ...yhnnhy.....
  ...hyhhyh.....
  ..h..2h..h....
  .11..2...11...
  .2112..112....
  ..222.122.....
  .....22.......
  .....2........`));
item('flor_noturna', quadro(`
  ......FF......
  ....FFf.FF....
  ...Ff.....F...
  ...F.....vXv..
  ..vXv...vXXzv.
  .vXXzv..vXzzv.
  .vXzzv..XXzzv.
  .XXzzv.vXzzvvV
  vXzzvvVV.hh.V.
  V.hh.V...h....
  ...h..FF......
  ......Ff..f...
  .......FFf....
  .......F......`));
item('lirio_sal', quadro(`
  ......i.......
  .....iiI......
  ..i..iwI..I...
  .iiI.iwI.iIK..
  .iwwIiwIiwIK..
  ..iwwi5iwIK...
  ...iw565wK....
  .iiiw656wIIK..
  iwwwI5h5IwwIK.
  .IIK.IhK.KIK..
  ......j.......
  ..jj..j..jj...
  ...jJ.jjJJ....
  ......J.......`));

// ---------- poções ----------
item('pocao_vida', f => { // bojo redondo, rolha e rótulo
  f.ret(6, 1, 3, 2, 't'); f.p(8, 1, 'b'); f.p(8, 2, 'b'); f.ret(5, 3, 5, 1, 'I'); f.ret(6, 4, 3, 2, 'K'); f.p(6, 4, 'i'); f.p(6, 5, 'i');
  f.elipse(7.5, 10, 5.4, 4.6, (x, y, u, v) => (y < 8 ? (u < 0 ? 'i' : 'K') : y === 8 ? '6' : -u - v * 0.3 > 0.6 ? '6' : u + v > 0.75 ? 'R' : 'r'));
  f.txt(6, 9, `
    w.w
    www
    .w.`); f.p(4, 7, 'w'); f.p(3, 9, 'w');
});
item('elixir', f => { // frasco facetado e alto, com sal no fundo e uma estrela
  f.ret(6, 1, 4, 1, 'h'); f.ret(6, 2, 4, 1, 'Y'); f.ret(7, 3, 2, 2, 'I');
  f.txt(3, 5, `
    ..iIIK..
    .iIIIIK.
    iXXXXXzK
    iXxXXzzK
    iXxXXzzK
    iXXXXzZK
    iXXXzzZK
    .iwwswK.
    ..IIKK..`);
  f.p(7, 8, 'w'); f.p(6, 9, 'w'); f.p(7, 9, 'w'); f.p(8, 9, 'w'); f.p(7, 10, 'w');
});

// ---------- coroas dos chefes ----------
item('coroa', espelho(`
  .......
  ......n
  n.....h
  h.....n
  G...n.G
  GG..h.g
  gG..GGg
  gGG.Ggg
  gGGGGgn
  gGgGgnr
  gggggnr
  GMGMGMG
  LlLlLlL
  GGGGGGG`));
item('coroa_gelo', espelho(`
  ......i
  ......i
  i.....A
  i...i.A
  A...i.A
  Ai..AiA
  AA..AAd
  dA.iAdd
  dAAiAdx
  dAAAdxX
  EdAddXz
  iIiIiIi
  dddEddE
  EEEEEEE`));

// ---------- meio do caminho: aço, tucunaré e arnica ----------
item('machado_aco', diagonal((t, d) => { // gume largo, com contrapeso atrás
  if (d <= -2 && d >= -8 && Math.abs(t - 4) <= 1.8 + (-d - 2) * 0.55) return d <= -7 ? 'w' : d <= -5 ? '$' : t > 4 ? '%' : '&';
  if (d > 1 && d <= 5 && Math.abs(t - 4) <= 1.2) return d >= 4 ? '&' : '%';
  if (Math.abs(d) <= 1 && t >= 2 && t <= 6) return '&';
  return t < -9 ? cabo(t, d, ['l', 'g', 'G']) : cabo(t, d, ['(', ')', '=']);
}));
item('picareta_aco', diagonal((t, d) => { // pontas grossas, encaixe dourado
  if (Math.abs(d) <= 1 && t >= 4 && t <= 9) return d > 0 ? 'Y' : 'y';
  const q = arco(t, d, 8, 17, 2.7); if (q !== null) return Math.abs(d) >= 7 ? 'w' : q > 0.7 ? '$' : q > -0.9 ? '%' : '&';
  return t < -9 ? cabo(t, d, ['l', 'g', 'G']) : cabo(t, d, ['(', ')', '=']);
}));
item('vara_aco', f => { // carretel azulado e isca vermelha
  canico('(=', 'lG')(f); f.p(9, 6, '$'); f.p(12, 3, '$');
  f.ret(6, 10, 3, 3, '%'); f.p(7, 11, '&'); f.p(6, 10, '$'); f.p(9, 12, '&');
  fio(f, 13, 3, 10, 'I'); f.ret(12, 10, 2, 2, 'r'); f.p(12, 10, 'w'); f.p(13, 12, '%'); f.p(12, 13, '&');
});
item('foice_aco', f => { lamina(6.5, 4.6, -1.4, -1.1, (o, i) => (i < 0.9 ? '$' : o > 5.4 ? '&' : '%'))(f); punho(f, '(', ')', '='); f.p(5, 10, 'y'); f.p(6, 10, 'y'); f.p(6, 11, 'Y'); });
item('tucunare', quadro(`
  .....33.......
  ....3223.33...
  ...322223223.1
  ..3122131132.1
  .31122131131n3
  3k112213113111
  31112213113kh1
  3w112213113111
  .3wn12131131n3
  ..wwwwn1w132.1
  ...nwwwnww...1
  ....nn...n....
  ..............
  ..............`));
item('tucunare_assado', quadro(`
  ..............
  .....QQQQ.....
  ....QppppQ....
  ..QQpTppTpQQ..
  .QpppTppTppTQ.
  QkpphTphTphTQQ
  QpppTppTppTpQQ
  .QppTppTppTQ..
  f1QQppppQQQ1f.
  Lff1yyhhyy1ffL
  wLLfhhwhhff1Ll
  .LLwwhwwLLLLl.
  ...llwwllll...
  ..............`));
item('arnica', quadro(`
  .....nn.nn....
  ....nhnnnhn...
  ..nn.nyyn.nn..
  ..nhnyYYynhn..
  ...nnyYYynn...
  ..nhnnyynnhn..
  ..nn.nhhn.nn..
  .....n.Fnn....
  .FF....F......
  .fFF...F..FF..
  ..fFF..F.FFf..
  ...fFF.FFFf...
  .....FFFF.....
  .......F......`));
item('tonico', f => { // garrafa baixa e quadrada, com a flor no rótulo
  f.ret(6, 1, 4, 2, 't'); f.p(9, 1, 'b'); f.p(9, 2, 'b'); f.ret(6, 3, 4, 2, 'I'); f.p(9, 3, 'K'); f.p(9, 4, 'K');
  f.txt(3, 5, `
    .iIIIIIK.
    iInnnnnqK
    innnnnqqK
    inwwwwwqK
    inwnynwqK
    inwynywqK
    inwnynwqK
    inwwwwwqK
    .InnnqqK.`);
});

// ---------- Tier 5: Fenda do Sino e Ecolita ----------
item('espada_eco', diagonal((t, d) => { // lâmina ressonante roxo-âmbar com sulco dourado e guarda de sino
  const a = Math.abs(d);
  if (t >= -3) { const l = t >= 11 ? 1 : t >= 8 ? 2 : (t + 2) % 4 === 0 ? 4 : 3; return a <= l && t + a <= 14 ? (d === 0 && t < 10 ? (t % 3 === 0 ? '!' : '?') : d < 0 ? (a === l ? '!' : '@') : (a === l ? '^' : '#')) : null; }
  if (t >= -6) return a <= 5 - (t === -6 ? 1 : 0) ? (a <= 1 ? '!' : lado(d, '?', '+', '+')) : null;
  if (t >= -11) return a <= 1 ? lado(d, '^', '~', '~') : null;
  return a <= 1 ? '?' : null;
}));
item('cota_eco', espelho(`
  !......
  !?.....
  !@#?@..
  @#^^#@.
  ^^~###@
  .~.^###
  ...^#@!
  ...^#@?
  ...~^#?
  ...~~^#
  ...?!+?
  ..@^~^#
  ..#^.~^
  ..~...~`));
item('machado_eco', diagonal((t, d) => { // dois gumes de ecolita com núcleo âmbar
  const a = Math.abs(d), c = Math.abs(t - 4);
  if (a <= 1 && c <= 1.5) return c < 0.6 ? '!' : '?';
  if (a >= 2 && a <= 8 && c <= 1.2 + (a - 2) * 0.72) return d < 0 ? (a >= 7 ? '!' : a >= 5 ? '@' : '#') : (a >= 7 ? '@' : a >= 5 ? '#' : '^');
  if (t >= 9 && t <= 12 && a <= 1) return '?';
  return t < -9 ? cabo(t, d, ['!', '?', '+']) : cabo(t, d, ['^', '~', '~']);
}));
item('picareta_eco', diagonal((t, d) => { // pontas ressonantes roxo-âmbar com encaixe de sino
  const a = Math.abs(d); if (a <= 1 && t >= 5 && t <= 8) return t === 6 ? '!' : '?';
  const q = arco(t, d, 9, 15, a % 4 < 2 ? 3.2 : 2.1); if (q !== null) return Math.abs(d) >= 8 ? '!' : q > 0.9 ? '@' : q > -0.2 ? '#' : '^';
  return t <= 4 ? (t < -9 ? cabo(t, d, ['!', '?', '+']) : cabo(t, d, ['^', '~', '~'])) : null;
}));
item('vara_eco', f => { // caniço de pau-sino e ecolita, anéis âmbar e isca ressonante
  canico('#^', '+~')(f); f.p(5, 10, '?'); f.p(9, 6, '?'); f.p(4, 8, '@'); f.p(8, 4, '@'); f.p(8, 5, '#'); f.p(5, 8, '#');
  f.ret(12, 1, 2, 2, '?'); f.p(13, 1, '!'); fio(f, 13, 3, 8, '!'); f.txt(12, 9, `
    .!.
    !@#
    @#^
    .^.`);
});
item('foice_eco', f => { // lâmina curva de ecolita com dorso âmbar e cabo escuro
  lamina(6.4, 4.5, -1.3, -1, (o, i) => (i < 0.9 ? '!' : o > 5.4 ? '^' : '#'))(f);
  for (const [x, y] of [[14, 3], [14, 8], [12, 12], [8, 14]]) f.p(x, y, '?');
  punho(f, '^', '~', '~'); f.ret(5, 10, 2, 2, '?'); f.p(5, 10, '!');
});
item('peixe_eco', quadro(`
  ......^?......
  .....^##?.....
  ....^####?...!
  ..^##@@##@?..+
  .^##@@@##@##?!
  ^k#@@@@@##@#?+
  ^##@!@@#@@###!
  ^!!@@@@#@@##?+
  .^!!@@###@##?!
  ..^!!!###@?..+
  ....^!!!!?...!
  .....^##?.....
  ......^^......
  ..............`));
item('peixe_eco_assado', quadro(`
  ..............
  .....QQQQ.....
  ....Q!?ppQ....
  ..QQpTppTpQQ..
  .QpppTppTppTQ.
  Qkp!pTppTp!pQQ
  QpppTppTppTpQQ
  .QppTppTppTQ..
  @#QQppppQQQ#@.
  ^@@#!?!!?!#@@^
  !^^@#!!!!#@^^~
  .^^!!?!!?^^^^.
  ...~~?!!?~~...
  ..............`));
item('flor_eco', quadro(`
  ......@.......
  ....@@#@@.....
  ...@@!?!@@....
  ..@#?!;!?#@...
  ..@#^?!?^#@...
  ..^##!?!##^...
  ...^#####^....
  ....^#^#^.....
  ..^..+F+..^...
  .^^..+F+..^^..
  ..~..~F~..~...
  .....~F~......
  ......F.......
  ......D.......`));
item('elixir_eco', f => { // frasco alto de gargalo de sino com líquido roxo-âmbar
  f.ret(6, 1, 4, 1, '!'); f.ret(6, 2, 4, 1, '?'); f.ret(7, 3, 2, 2, '+');
  f.txt(3, 5, `
    ..i@@^..
    .i@@@@^.
    i@#!!##^
    i@#!?!#^
    i@#!?!#^
    i@##?##^
    i^####~^
    .i?!!?~.
    ..^~~^..`);
  f.p(7, 8, '!'); f.p(6, 9, '!'); f.p(7, 9, ';'); f.p(8, 9, '!'); f.p(7, 10, '?');
});
item('cinza_viva', quadro(`
  ..............
  ......;.......
  ....!....;....
  .....;..!...:.
  ....:::;::::..
  ...::;!?::;:..
  ..:::!;;!::::.
  ..::~:;!:~:::~
  .::~::;;::::~~
  .:::;~::~;:::~
  ::!::::::!::~:
  ~:::~:::~::::~
  .~~~~~~~~~~~~.
  ..............`));
item('nucleo_eco', f => { // núcleo de basalto partido pulsando em roxo e âmbar
  f.elipse(7.5, 7.5, 6.4, 6.4, (x, y, u, v) => (-u - v > 0.75 ? ':' : u + v > 0.7 ? '~' : '^'));
  f.elipse(7.5, 7.5, 3.4, 3.4, (x, y, u, v) => (Math.hypot(u, v) < 0.45 ? '!' : -u - v > 0 ? '?' : '#'));
  for (const [x, y] of [[4, 4], [3, 3], [11, 4], [12, 5], [11, 11], [10, 12], [4, 11], [3, 10]]) f.p(x, y, '?');
  for (const [x, y] of [[5, 3], [12, 6], [10, 11], [3, 9]]) f.p(x, y, '@');
});
item('badalo_sino', espelho(`
  .....+?
  ....+?!
  .....+?
  ......?
  .....+?
  ....+?!
  ....+?!
  ...++?!
  ..~@+?!
  ..~@#?!
  ..^@#?!
  ...~^?!
  ....~+?
  .....~~`));

export default folha;
