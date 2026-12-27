// Construções da vila e dos vilarejos. Folha de 704×160: as dez construções em cima, alinhadas pela base; embaixo, os quadros das pás do moinho, o sino da capela, o fogo da casa aberta e a seda da estalagem.
// Cada uma ocupa o chão de uma casa que já existe: 5×4, 4×4 ou 4×3 casas de 16 pixels. O que passa disso sobe, sem ocupar chão.
import { azar, criarFolha } from '../cenario/folha.mjs';

const folha = criarFolha(704, 160, {
  t1: '#c9573f', t2: '#96383c', t3: '#6b2836', // telha da taverna
  a1: '#76708a', a2: '#575169', a3: '#3d374d', // ardósia da ferraria
  e1: '#8f7be8', e2: '#6553b8', e3: '#453886', // telha da capela
  p1: '#e8c874', p2: '#c99f4c', p3: '#8f6a35', // palha do pescador
  m1: '#a8713f', m2: '#855530', m3: '#5b3424', // madeira do moinho
  re: '#efdcb4', rs: '#cbb084', ri: '#fff0cd', // reboco
  vg: '#8a5a3a', vG: '#6a4029', // vigas
  p5: '#b7b0bf', p6: '#978fa1', p7: '#736b80', p8: '#544c62', // pedra
  j1: '#ffd98a', j2: '#ffb95c', po: '#7c4a30', pO: '#5b3424', // janela acesa e porta
  z1: '#8fb3bd', z2: '#6d929f', z3: '#4e7080', // tábua pintada
  br: '#3b2433', f1: '#ffe9a0', f2: '#ffb03c', f3: '#e8602c', // forja
  c1: '#fff8ea', c2: '#e6dccf', c3: '#c4b7b4', // cal
});
let vez = 0;
const onde = [[0, 80, 80], [80, 80, 80], [160, 64, 96], [224, 64, 96], [288, 64, 64], [352, 64, 96], [416, 64, 72], [480, 64, 72], [544, 64, 64], [608, 96, 72]];
const obra = (nome, regiao, desenhar) => { const [x, l, a] = onde[vez++]; folha.peca(nome, regiao, [x, 96 - a, l, a], f => desenhar(pinceis(f))); };

function pinceis(f) {
  const { p, ret } = f;
  const caixa = (x, y, w, h, c) => { ret(x - 1, y - 1, w + 2, h + 2, 'o'); ret(x, y, w, h, c); };
  /** Telhas em filas de 5, como as das casas. borda(y) devolve [início, fim]; o contorno acompanha. */
  const telhado = (y0, y1, borda, [a, b, c], s) => {
    for (let y = y0; y <= y1; y++) {
      const [i, j] = borda(y).map(Math.round), fila = Math.floor((y - y0) / 5);
      p(i - 1, y, 'o'); p(j + 1, y, 'o');
      for (let x = i; x <= j; x++) {
        const dx = (x + fila % 2 * 4) % 8, k = y - y0;
        p(x, y, k < 2 ? a : k % 5 === 4 || dx === 0 ? c : azar(Math.floor((x + fila % 2 * 4) / 8), fila, s) > 0.6 ? a : b);
      }
    }
    const [i, j] = borda(y1).map(Math.round); ret(i - 1, y1 + 1, j - i + 3, 1, 'o');
  };
  const pedras = (x0, y0, w, h, s, [a, b, c, d] = ['p5', 'p6', 'p7', 'p8']) => {
    for (let y = y0; y < y0 + h; y++) for (let x = x0; x < x0 + w; x++) {
      const fila = Math.floor((y - y0) / 5), u = x - x0 + fila % 2 * 4, r = azar(Math.floor(u / 8), fila, s);
      p(x, y, (y - y0) % 5 === 4 || u % 8 === 7 ? d : (y - y0) % 5 === 0 && r > 0.3 ? a : r > 0.55 ? b : r > 0.25 ? 'p6' : c);
    }
  };
  const janela = (x, y, w, h) => { caixa(x, y, w, h, 'j1'); ret(x, y + h - 2, w, 2, 'j2'); ret(x + (w >> 1), y, 1, h, 'vg'); ret(x, y + (h >> 1), w, 1, 'vg'); };
  const porta = (x, y, w, h, arco = 0) => {
    caixa(x, y, w, h, 'po'); for (let i = 3; i < w; i += 4) ret(x + i, y, 1, h, 'pO');
    for (let k = 0; k < arco; k++) for (const q of [x + k, x + w - 1 - k]) ret(q, y, 1, arco - k, 'o');
    p(x + w - 3, y + (h >> 1) + 1, 'y'); p(x + w - 3, y + (h >> 1) + 2, 'Y');
  };
  const barril = (x, y) => { caixa(x, y, 8, 10, 't'); ret(x, y, 2, 10, 'a'); ret(x + 5, y, 3, 10, 'B'); ret(x, y + 2, 8, 1, 'G'); ret(x, y + 7, 8, 1, 'G'); ret(x + 1, y, 6, 1, 'b'); };
  return { ...f, caixa, telhado, pedras, janela, porta, barril };
}

// ---------- taverna: dois andares, placa com caneca e barris ----------
obra('taverna', 'Vila do Eco', ({ p, ret, txt, linha, caixa, telhado, pedras, janela, porta, barril }) => {
  // térreo
  ret(4, 54, 72, 25, 'o'); ret(5, 54, 70, 24, 're'); ret(5, 54, 70, 3, 'rs'); pedras(5, 71, 70, 7, 3);
  for (const x of [5, 26, 52, 73]) ret(x, 55, 2, 16, 'vg');
  porta(31, 59, 18, 19, 2); ret(39, 59, 2, 19, 'o'); p(37, 69, 'y'); p(42, 69, 'y'); p(46, 69, 'po'); p(46, 70, 'po');
  janela(11, 58, 11, 9); janela(55, 58, 11, 9);
  // andar de cima, avançado
  ret(1, 32, 78, 21, 'o'); ret(2, 33, 76, 18, 're'); ret(2, 33, 76, 3, 'rs'); ret(2, 50, 76, 2, 'vg'); ret(2, 52, 76, 1, 'vG');
  for (const x of [2, 22, 40, 56, 76]) ret(x, 33, 2, 17, 'vg');
  linha(4, 48, 10, 37, ['vg']); linha(75, 48, 69, 37, ['vg']);
  janela(11, 38, 9, 9); janela(27, 38, 10, 9); janela(45, 38, 9, 9); janela(60, 38, 9, 9);
  // floreira
  for (const x of [27, 45]) { ret(x - 1, 48, 11, 2, 'vG'); for (let i = 0; i < 10; i++) p(x + i, 47, ['F', 'r', 'f', 'y', 'F'][i % 5]); }
  // telhado, água-furtada e chaminé
  caixa(63, 1, 9, 14, 'p6'); pedras(63, 1, 9, 14, 5); ret(62, 1, 11, 2, 'p5'); ret(62, 3, 11, 1, 'o');
  telhado(8, 30, () => [1, 78], ['t1', 't2', 't3'], 2);
  caixa(64, 2, 7, 10, 'p6'); pedras(64, 2, 7, 10, 5); ret(63, 1, 9, 2, 'p5');
  for (let k = 0; k <= 12; k++) { ret(39 - k, 9 + k, 2 + k * 2, 1, 're'); ret(38 - k, 9 + k, 2, 1, 't1'); ret(40 + k, 9 + k, 2, 1, 't2'); p(37 - k, 9 + k, 'o'); p(42 + k, 9 + k, 'o'); }
  ret(28, 22, 24, 8, 're'); ret(27, 22, 1, 9, 'o'); ret(52, 22, 1, 9, 'o'); ret(28, 22, 2, 8, 'vg'); ret(50, 22, 2, 8, 'vg'); janela(35, 19, 10, 9);
  // placa
  ret(70, 55, 9, 1, 'vG'); p(71, 56, 'G'); p(78, 56, 'G'); caixa(69, 58, 10, 11, 't'); ret(69, 67, 10, 2, 'b');
  txt(70, 59, `
    .www...
    wwwww..
    yhyyyww
    yhyyy.w
    yhyyyww
    yhyyY..
    YYYYY..`);
  barril(6, 68); barril(15, 68);
});

// ---------- ferraria: pedra e ardósia, fornalha aberta à direita ----------
obra('ferraria', 'Vila do Eco', ({ p, ret, txt, elipse, caixa, telhado, pedras, janela, porta }) => {
  ret(3, 48, 74, 31, 'o'); pedras(4, 48, 72, 30, 7); ret(4, 48, 72, 2, 'p8');
  porta(9, 58, 13, 20, 2); ret(8, 55, 15, 2, 'vg');
  // oficina aberta
  ret(31, 51, 43, 27, 'o'); ret(32, 52, 41, 26, 'br'); ret(32, 74, 41, 4, 'p8'); ret(32, 74, 41, 1, 'p7');
  for (const x of [30, 72]) { ret(x, 49, 4, 29, 'vg'); ret(x, 49, 1, 29, 't'); ret(x + 3, 49, 1, 29, 'vG'); }
  ret(29, 48, 48, 3, 'vg'); ret(29, 48, 48, 1, 't'); ret(29, 51, 48, 1, 'o');
  // fornalha
  caixa(36, 54, 17, 22, 'p6'); pedras(36, 54, 17, 22, 9); elipse(44, 67, 6, 7, 'o'); ret(38, 67, 13, 8, 'o'); elipse(44, 68, 5, 5.5, 'f3'); ret(39, 68, 11, 6, 'f3'); elipse(44, 70, 4, 4.5, 'f2'); elipse(44, 72, 2.5, 3, 'f1');
  ret(38, 74, 13, 1, 'p5');
  for (const [x, y] of [[55, 60], [57, 56], [54, 66]]) p(x, y, 'f2');
  // ferramentas na parede
  ret(57, 55, 14, 1, 'vg'); txt(58, 56, `
    l..LLL..L
    l..GGG..l
    l...t...l
    L...t..LlL
    L...t..l.l`);
  // bigorna sobre o toco
  ret(58, 71, 10, 7, 'o'); ret(59, 72, 8, 6, 'b'); ret(59, 72, 2, 6, 't'); ret(65, 72, 2, 6, 'B');
  txt(54, 64, `
    ooooooooooooooo.
    oLLLLLLLLLLLLLlo
    .olllllllllGGGo.
    ..ooolllGGooo...
    ....ollGGo......
    ...ollllGGo.....
    ...oooooooo.....`);
  // telhado e chaminé
  telhado(14, 45, () => [1, 78], ['a1', 'a2', 'a3'], 4); ret(1, 46, 78, 1, 'o');
  caixa(37, 1, 15, 33, 'p6'); pedras(37, 1, 15, 33, 11); ret(35, 1, 19, 4, 'o'); ret(36, 1, 17, 3, 'p5'); ret(36, 3, 17, 1, 'p7'); ret(40, 1, 9, 1, 'f3'); ret(42, 1, 5, 1, 'f2'); ret(36, 34, 17, 1, 'o');
  // placa com martelo
  caixa(8, 38, 15, 13, 't'); ret(8, 49, 15, 2, 'b'); ret(8, 38, 15, 1, 'a');
  txt(10, 40, `
    .oooooooo..
    oLLLLLLLLo.
    olllllllGo.
    olGGGGGGGo.
    .ooooBooo..
    ....oBo....
    ....oBo....
    ....oBo....
    ....ooo....`);
  // balde e carvão
  caixa(24, 72, 5, 6, 'u'); ret(24, 73, 5, 5, 'vg'); ret(24, 75, 5, 1, 'G');
});

// ---------- capela: torre à espera de um sino, rosácea e vitrais ----------
obra('capela', 'Vila do Eco', ({ p, ret, txt, elipse, caixa, telhado, pedras, porta }) => {
  // nave
  ret(3, 68, 58, 27, 'o'); ret(4, 68, 56, 26, 'c1'); ret(4, 68, 56, 3, 'c3'); ret(4, 71, 2, 18, 'c2'); ret(57, 71, 3, 18, 'c2'); pedras(4, 88, 56, 6, 13);
  const vitral = x => { for (let j = 0; j < 14; j++) { const r = j < 3 ? j : 3; ret(x + 3 - r - 1, 73 + j, r * 2 + 3, 1, 'o'); } ret(x - 1, 87, 9, 1, 'o');
    for (let j = 1; j < 14; j++) { const r = j < 3 ? j - 1 : 2; for (let i = -r; i <= r; i++) p(x + 3 + i, 73 + j, i === 0 || j % 5 === 4 ? 'e3' : ['e', 'x', 'y', 'e1'][(Math.floor(j / 5) + (i > 0 ? 1 : 0)) % 4]); } };
  vitral(10); vitral(47);
  telhado(42, 66, y => [1 + Math.max(0, 48 - y), 62 - Math.max(0, 48 - y)], ['e1', 'e2', 'e3'], 6);
  // torre
  ret(20, 22, 24, 73, 'o'); ret(21, 22, 22, 72, 'c1'); ret(21, 22, 2, 72, 'ri'); ret(39, 22, 4, 72, 'c2'); ret(42, 22, 1, 72, 'c3'); pedras(21, 88, 22, 6, 17);
  ret(20, 38, 24, 1, 'o'); ret(20, 36, 24, 2, 'c3');
  // vão do sino, vazio: ele só aparece para quem ajudou a fundi-lo
  ret(26, 25, 12, 11, 'o'); ret(27, 24, 10, 1, 'o'); ret(27, 25, 10, 11, 'br'); ret(27, 25, 10, 1, 'vG');
  // rosácea do Eco
  elipse(31.5, 49.5, 8, 8, 'o'); elipse(31.5, 49.5, 7, 7, 'p5'); elipse(31.5, 49.5, 5.6, 5.6, (x, y, u, v) => (Math.abs(u) < 0.12 || Math.abs(v) < 0.12 ? 'e3' : u * v > 0 ? 'e' : 'x')); elipse(31.5, 49.5, 1.8, 1.8, 'h');
  // porta em arco
  elipse(31.5, 75, 8, 8, 'o'); ret(24, 75, 16, 19, 'o'); elipse(31.5, 75, 7, 7, 'p6'); ret(25, 75, 14, 19, 'p6'); elipse(31.5, 76, 5.5, 5.5, 'po'); ret(26, 76, 12, 18, 'po'); ret(31, 71, 2, 23, 'pO'); ret(26, 80, 12, 1, 'G'); ret(26, 88, 12, 1, 'G'); p(29, 84, 'y'); p(34, 84, 'y');
  // agulha
  telhado(6, 20, y => [31 - (y - 6) * 0.86, 32 + (y - 6) * 0.86], ['e1', 'e2', 'e3'], 8);
  txt(29, 0, `
    ..oo..
    .owxo.
    oweexo
    oeeeFo
    .oeFo.
    ..yY..`); // gema do Eco
});

// ---------- moinho: torre redonda; as pás são desenhadas por cima, com o eixo em (32, 32) ----------
obra('moinho', 'Prado das Ervas', ({ p, ret, txt, elipse, caixa, telhado, pedras, janela, porta }) => {
  const meia = y => 13 + (y - 34) * 0.15;
  for (let y = 34; y < 95; y++) { const m = Math.round(meia(y)); p(31 - m - 1, y, 'o'); p(32 + m + 1, y, 'o'); for (let x = 31 - m; x <= 32 + m; x++) { const u = (x - 31.5) / m; p(x, y, u < -0.8 ? 'c2' : u < 0.35 ? 'c1' : u < 0.72 ? 'c2' : 'c3'); } }
  for (const [x, y, w] of [[22, 58, 4], [37, 63, 5], [24, 70, 3], [40, 76, 4], [35, 50, 3], [21, 80, 4]]) { ret(x, y, w, 1, 'c3'); ret(x + 1, y + 1, w, 1, 'c3'); }
  const m = Math.round(meia(94)); pedras(31 - m, 86, m * 2 + 2, 9, 19); ret(31 - m, 85, m * 2 + 2, 1, 'o');
  // varanda
  ret(13, 66, 38, 1, 'o'); ret(13, 67, 38, 2, 'm1'); ret(13, 69, 38, 1, 'm3'); ret(13, 70, 38, 1, 'o'); ret(13, 59, 38, 1, 'm1'); for (let x = 13; x < 51; x += 6) ret(x, 60, 1, 6, 'm2'); ret(50, 59, 1, 8, 'm2');
  janela(27, 50, 9, 8);
  porta(26, 75, 12, 19, 2);
  telhado(14, 33, y => { const r = Math.sqrt(Math.max(0, 1 - ((34 - y) / 21) ** 2)) * 16; return [31.5 - r, 31.5 + r]; }, ['m1', 'm2', 'm3'], 9);
  elipse(31.5, 31.5, 4, 4, 'o'); elipse(31.5, 31.5, 3, 3, 'm1');
  // sacos de farinha e mó
  txt(42, 82, `
    ..oo..oo...
    ..osooSo...
    ...oRRo....
    ..osssSo...
    .osswssSo..
    osswsssSSo.
    ossssssSSo.
    ossVVVsSSo.
    ossVssVSSo.
    ossVVVsSSo.
    osssssSSSo.
    .oooooooo..`);
  elipse(14, 88, 6, 6, 'o'); elipse(14, 88, 5, 5, 'p6'); elipse(13.5, 87.5, 3.6, 3.6, 'p5'); elipse(14, 88, 1.4, 1.4, 'o'); 
});

// ---------- casa de pescador: tábua pintada, palha, rede, remos e peixe secando ----------
obra('casa_pescador', 'Costa', ({ p, ret, txt, linha, elipse, caixa, telhado, porta }) => {
  ret(4, 34, 56, 29, 'o'); for (let x = 5; x < 59; x++) { const k = (x - 5) % 5; ret(x, 35, 1, 27, k === 4 ? 'z3' : azar((x - 5) / 5 | 0, 3) > 0.55 ? 'z1' : 'z2'); } ret(5, 35, 54, 3, 'z3');
  for (const [x, y] of [[8, 45], [21, 57], [44, 41], [55, 52]]) ret(x, y, 2, 1, 'z3');
  ret(5, 60, 54, 2, 'vG'); ret(5, 60, 54, 1, 'vg');
  porta(27, 43, 11, 19, 0); ret(26, 40, 13, 2, 'c1');
  // escotilha
  elipse(12, 48, 6, 6, 'o'); elipse(12, 48, 5, 5, 'c1'); elipse(12, 48, 3.5, 3.5, 'j1'); ret(9, 49, 7, 2, 'j2'); ret(12, 45, 1, 7, 'vg'); ret(9, 48, 7, 1, 'vg');
  // rede com boias
  for (let y = 37; y < 57; y++) for (let x = 41; x < 58; x++) { const fundo = 53 + Math.round(Math.sin((x - 41) / 16 * Math.PI) * 3); if (y <= fundo && ((x + y) % 5 === 0 || (x - y + 100) % 5 === 0)) p(x, y, 's'); }
  ret(40, 37, 19, 1, 'vG'); for (const [x, y] of [[42, 54], [49, 57], [56, 54]]) { ret(x - 1, y - 1, 4, 4, 'o'); ret(x, y, 2, 2, 'r'); p(x, y, 'n'); }
  // palha
  for (let y = 5; y < 34; y++) { const s = y < 9 ? 9 - y : 0; for (let x = 1 + s; x < 63 - s; x++) { const f = y + Math.round(azar(x, 0) * 2), k = f % 7; p(x, y, y < 8 ? 'p1' : k === 6 ? 'p3' : azar(x, f / 7 | 0, 2) > 0.62 ? 'p1' : azar(x, f / 7 | 0, 5) > 0.75 ? 'p3' : 'p2'); } p(s, y, 'o'); p(63 - s, y, 'o'); }
  for (let x = 1; x < 63; x++) { const d = azar(x >> 1, 9) > 0.5 ? 2 : 1; ret(x, 34, 1, d, 'p2'); p(x, 34 + d, 'o'); }
  ret(6, 4, 52, 1, 'o'); for (let x = 9; x < 50; x += 9) { linha(x, 5, x + 4, 9, ['p3']); linha(x + 4, 9, x + 8, 5, ['p3']); }
  // peixe secando no beiral
  txt(20, 36, `
    ..BB..
    .oIIo.
    oIoIKo
    oIIIKo
    oIIIKo
    oiIIKo
    oiIIKo
    .oIKo.
    ..oo..
    .oKKo.
    oKooKo`);
  // remo e caixote
  ret(39, 39, 3, 23, 'o'); ret(40, 46, 1, 16, 'a'); ret(39, 37, 3, 9, 'o'); ret(39, 38, 2, 7, 't'); ret(41, 38, 1, 7, 'b');
  caixa(50, 54, 10, 8, 't'); ret(50, 54, 10, 1, 'a'); ret(50, 58, 10, 1, 'B'); ret(50, 61, 10, 1, 'b'); ret(54, 54, 1, 8, 'b'); ret(52, 52, 6, 1, 'I'); p(52, 52, 'K'); p(57, 51, 'I'); ret(51, 51, 6, 1, 'o');
});

// ---------- torre da Atalaia: madeira de várias mãos, com remendos e estacas ----------
obra('torre', 'Atalaia', ({ p, ret, linha, caixa, pedras }) => {
  // pernas e travessas
  const perna = (x0, x1) => { for (let y = 44; y < 92; y++) { const x = Math.round(x0 + (x1 - x0) * (y - 44) / 48); ret(x - 1, y, 6, 1, 'o'); p(x, y, 't'); ret(x + 1, y, 2, 1, 'vg'); p(x + 3, y, 'vG'); } };
  const trava = (x0, y0, x1, y1) => { linha(x0, y0 - 1, x1, y1 - 1, ['o']); linha(x0, y0, x1, y1, ['m1']); linha(x0, y0 + 1, x1, y1 + 1, ['m2']); linha(x0, y0 + 2, x1, y1 + 2, ['o']); };
  trava(17, 52, 46, 66); trava(46, 51, 16, 67); trava(14, 70, 49, 86); trava(49, 71, 13, 85);
  perna(15, 9); perna(45, 51);
  ret(11, 67, 43, 5, 'o'); ret(12, 68, 41, 1, 't'); ret(12, 69, 41, 2, 'm2');
  // escada, com um degrau de outra madeira
  for (const x of [28, 36]) { ret(x - 1, 45, 4, 48, 'o'); ret(x, 45, 1, 48, 'a'); ret(x + 1, 45, 1, 48, 'b'); }
  for (let y = 49; y < 92; y += 5) { ret(30, y - 1, 6, 4, 'o'); ret(30, y, 6, 2, y === 64 ? 'z1' : 't'); }
  // cabine
  ret(9, 24, 46, 21, 'o'); for (let x = 10; x < 54; x++) { const k = (x - 10) % 6, q = azar((x - 10) / 6 | 0, 2); ret(x, 25, 1, 19, k === 5 ? 'm3' : q > 0.6 ? 'm1' : q > 0.25 ? 'vg' : 'm2'); }
  ret(14, 26, 36, 10, 'o'); ret(15, 27, 34, 9, 'br'); // vão de onde se vigia
  ret(30, 26, 3, 10, 'vg'); ret(30, 26, 1, 10, 't');
  ret(7, 36, 50, 4, 'o'); ret(8, 37, 48, 1, 'a'); ret(8, 38, 48, 1, 'vg');
  caixa(12, 40, 7, 4, 'z2'); ret(12, 40, 7, 1, 'z1'); p(13, 42, 'o'); p(17, 42, 'o'); // remendo
  ret(6, 44, 52, 4, 'o'); ret(7, 45, 50, 1, 't'); ret(7, 46, 50, 1, 'vG');
  // lampião aceso
  ret(39, 27, 1, 2, 'G'); caixa(37, 29, 5, 6, 'f2'); ret(38, 30, 3, 3, 'f1'); ret(37, 29, 5, 1, 'G'); ret(37, 34, 5, 1, 'G');
  // telhado de palha, mais caído de um lado
  for (let x = 4; x < 60; x++) { const y0 = Math.round(5 + Math.abs(x - 30) * 0.42), fim = Math.round(22 + (x - 30) * 0.05 + azar(x >> 1, 6) * 2); for (let y = y0; y <= fim; y++) { const f = (y - y0 + Math.round(azar(x, 0) * 2)) % 6; p(x, y, y - y0 < 2 ? 'p1' : f === 5 ? 'p3' : azar(x, f, 2) > 0.7 ? 'p1' : 'p2'); } p(x, y0 - 1, 'o'); p(x, fim + 1, 'o'); }
  for (const x of [4, 59]) ret(x, 17, 1, 7, 'o');
  ret(26, 3, 9, 4, 'o'); ret(27, 4, 7, 2, 'm1');
  // estacas: cada uma de uma altura
  for (let k = 0; k < 10; k++) { const x = 1 + k * 6 + (k > 4 ? 3 : 0), h = 74 + Math.round(azar(k, 4) * 5); if (x > 26 && x < 38) continue;
    p(x + 2, h - 2, 'o'); ret(x + 1, h - 1, 3, 1, 'o'); p(x + 2, h - 1, 'a'); ret(x, h, 5, 95 - h, 'o'); ret(x + 1, h, 1, 94 - h, 't'); ret(x + 2, h, 1, 94 - h, 'vg'); ret(x + 3, h, 1, 94 - h, 'vG'); }
  for (const [x, w] of [[1, 25], [39, 24]]) { ret(x, 83, w, 4, 'o'); ret(x, 84, w, 1, 's'); ret(x, 85, w, 1, 'S'); }
  pedras(27, 91, 12, 4, 21); ret(26, 90, 14, 1, 'o');
});

// ---------- casa do Abrigo: troncos, neve no telhado e a porta que não fecha ----------
obra('casa_aberta', 'Abrigo da Neve', ({ p, ret, txt, caixa, pedras, janela }) => {
  // parede de troncos sobre pedra
  ret(3, 34, 58, 37, 'o');
  for (let y = 35; y < 70; y++) for (let x = 4; x < 60; x++) { const f = (y - 35) % 6, q = azar((y - 35) / 6 | 0, 1); p(x, y, f === 5 ? 'm3' : f === 0 ? 'm1' : f < 3 && q > 0.4 ? 'm1' : azar(x >> 3, y, 4) > 0.86 ? 'm3' : 'm2'); }
  for (const x of [4, 57]) for (let y = 35; y < 65; y += 6) { ret(x - 2, y, 6, 5, 'o'); ret(x - 1, y, 4, 4, 'a'); ret(x, y + 1, 2, 2, 'b'); } // pontas dos troncos
  pedras(4, 65, 56, 5, 23); ret(4, 64, 56, 1, 'o');
  // vão da porta: dentro, a lareira acesa
  ret(20, 40, 24, 31, 'o'); ret(21, 41, 22, 29, 'br'); ret(21, 65, 22, 5, 'vG'); ret(21, 65, 22, 1, 'vg');
  pedras(23, 44, 18, 21, 25); ret(22, 47, 20, 2, 'o'); ret(22, 46, 20, 1, 'p5'); ret(25, 50, 14, 15, 'o'); ret(26, 51, 12, 14, 'br'); ret(26, 63, 12, 2, 'f3');
  p(24, 45, 'y'); ret(35, 43, 3, 3, 'z2'); p(35, 43, 'z1'); // caneca na lareira
  ret(24, 67, 16, 2, 'f3'); ret(27, 67, 10, 1, 'f2'); // clarão no assoalho
  for (const x of [18, 43]) { ret(x, 39, 3, 32, 'o'); ret(x + 1, 40, 1, 31, 't'); } ret(17, 37, 30, 4, 'o'); ret(18, 38, 28, 1, 'a'); ret(18, 39, 28, 1, 't');
  // a folha da porta, aberta para fora e presa por uma pedra
  ret(46, 41, 10, 30, 'o'); for (let i = 0; i < 8; i++) ret(47 + i, 42 + (i >> 2), 1, 28 - (i >> 2), i % 4 === 3 ? 'pO' : i < 4 ? 't' : 'vg'); ret(47, 47, 8, 1, 'G'); ret(47, 62, 8, 1, 'G');
  txt(53, 65, `
    .ooo..
    oLlgo.
    ollgGo
    olgGGo
    oooooo`);
  // janela, e embaixo dela as botas de quem está dentro
  janela(8, 44, 8, 9);
  ret(5, 62, 14, 1, 'o'); ret(5, 63, 14, 1, 't'); ret(5, 64, 14, 1, 'o');
  for (const [x, a, b] of [[5, 't', 'B'], [10, 'l', 'G'], [15, 'q', 'B']]) { ret(x, 57, 4, 5, 'o'); ret(x, 57, 2, 4, a); ret(x + 2, 60, 1, 1, a); ret(x, 61, 4, 1, b); }
  // telhado de tábuas quase todo sob a neve, mais alta de um lado
  for (let x = 0; x < 64; x++) {
    const y0 = Math.round(9 + Math.abs(x - 30) * 0.3), fim = 35 + Math.round(azar(x >> 2, 6)), branco = 22 + Math.round(Math.sin(x / 6) * 3 + azar(x >> 2, 2) * 5);
    for (let y = y0; y <= fim; y++) p(x, y, y < branco ? (y - y0 < 2 || azar(x >> 2, y >> 2, 5) > 0.35 ? 'i' : 'I') : y < branco + 2 ? 'K' : (x + 2) % 7 === 0 ? 'm3' : azar(x / 7 | 0, 3) > 0.5 ? 'vg' : 'm2');
    p(x, y0 - 1, 'o'); p(x, fim + 1, 'o');
    if (azar(x >> 3, 9) > 0.35) { p(x, fim, 'i'); p(x, fim - 1, 'i'); if (x % 5 === 2 && (x < 17 || x > 47)) ret(x, fim + 1, 1, 2 + Math.round(azar(x, 4) * 3), 'I'); }
  }
  for (const x of [0, 63]) ret(x, 19, 1, 18, 'o');
  // chaminé
  caixa(46, 3, 9, 14, 'p6'); pedras(46, 3, 9, 14, 27); ret(45, 2, 11, 3, 'i'); ret(45, 5, 11, 1, 'I'); ret(48, 2, 5, 1, 'br');
});

// ---------- boca de mina da Ladeira: rocha, escoras de várias madeiras, trilho e a sopa de quem desce ----------
obra('boca_mina', 'Ladeira', ({ p, ret, linha, elipse, tufo, caixa, barril }) => {
  // o morro
  const pedra = ['p5', 'p6', 'p7', 'p8'];
  for (const [x, y, r, ry] of [[32, 17, 15, 13], [16, 27, 13, 14], [48, 26, 14, 15], [30, 28, 16, 16], [9, 44, 9, 15], [55, 43, 9, 16], [8, 60, 8, 11], [56, 60, 8, 11]]) tufo(x, y, r, pedra, ry);
  ret(1, 60, 62, 11, 'p8'); for (let x = 1; x < 63; x++) for (let y = 60; y < 71; y++) if (azar(x >> 2, y >> 1, 8) > 0.45) p(x, y, 'p7');
  for (const [x, y, w] of [[12, 22, 6], [44, 16, 5], [50, 35, 6], [5, 40, 5], [26, 10, 7], [55, 52, 4], [4, 54, 5]]) { ret(x, y, w, 1, 'p8'); p(x + w, y + 1, 'p8'); ret(x + 1, y - 1, w - 2, 1, 'p5'); }
  for (const [x, y] of [[20, 7], [41, 9], [6, 31], [57, 29]]) { ret(x, y, 5, 2, 'f'); ret(x + 1, y - 1, 3, 1, 'f'); ret(x + 1, y + 2, 2, 1, 'F'); } // mato que pega na pedra
  for (const [x, y] of [[14, 32], [51, 22], [36, 14]]) { ret(x, y, 2, 2, 'c'); p(x + 1, y + 1, 'q'); p(x + 3, y + 2, 'c'); } // cobre à vista
  // túnel, com as escoras sumindo no escuro
  ret(17, 34, 30, 37, 'o'); ret(18, 35, 28, 36, 'br'); ret(22, 39, 20, 30, 'o'); ret(24, 41, 16, 26, 'br');
  for (const [m, c] of [[21, 'm3'], [25, 'vG']]) { ret(m, m + 17, 2, 72 - m - 17, c); ret(62 - m, m + 17, 2, 72 - m - 17, c); ret(m, m + 17, 64 - m * 2, 2, c); }
  // trilho
  for (let y = 62; y < 71; y += 3) ret(24 - (y - 62) / 3, y, 16 + (y - 62) / 1.5, 2, 'vG'); linha(28, 60, 25, 70, ['l', 'G']); linha(35, 60, 38, 70, ['l', 'G']);
  // carrinho com cobre
  ret(25, 49, 14, 13, 'o'); ret(26, 53, 12, 7, 'g'); ret(26, 53, 12, 1, 'L'); ret(26, 53, 2, 7, 'l'); ret(36, 54, 2, 6, 'G'); ret(26, 57, 12, 1, 'G');
  for (const [x, y, c] of [[27, 51, 'c'], [30, 50, 'p6'], [33, 51, 'c'], [35, 51, 'q'], [29, 51, 'q'], [32, 50, 'c']]) ret(x, y, 2, 2, c); for (const x of [27, 34]) { ret(x, 60, 3, 3, 'o'); p(x + 1, 61, 'L'); }
  // escoras da frente: um poste de cada madeira, e uma emenda
  ret(13, 34, 6, 37, 'o'); ret(14, 35, 1, 36, 'a'); ret(15, 35, 2, 36, 't'); ret(17, 35, 1, 36, 'b');
  ret(45, 34, 6, 37, 'o'); ret(46, 35, 1, 36, 'm1'); ret(47, 35, 2, 36, 'm2'); ret(49, 35, 1, 36, 'm3'); ret(44, 52, 8, 5, 'o'); ret(45, 53, 6, 3, 'z2'); ret(45, 53, 6, 1, 'z1'); p(46, 54, 'o'); p(49, 54, 'o');
  for (let k = 0; k < 44; k++) { const y = 29 + Math.round(k * 0.05); ret(10 + k, y, 1, 7, 'o'); p(10 + k, y + 1, 'a'); ret(10 + k, y + 2, 1, 2, 'vg'); ret(10 + k, y + 4, 1, 2, 'vG'); }
  linha(18, 42, 24, 36, ['m1', 'm2']); linha(45, 43, 40, 37, ['t', 'b']);
  for (const x of [12, 50]) { p(x, 32, 'L'); p(x, 34, 'G'); }
  // picaretas cruzadas na viga
  linha(27, 20, 37, 30, ['t', 'b']); linha(37, 20, 27, 30, ['t', 'b']); linha(32, 15, 40, 23, ['o', 'L', 'g', 'o']); linha(23, 23, 31, 15, ['o', 'L', 'g', 'o']);
  // lamparinas de cobre
  for (const x of [8, 53]) { ret(x + 1, 38, 1, 4, 'G'); caixa(x - 1, 42, 5, 7, 'c'); ret(x - 1, 44, 5, 4, 'j2'); ret(x, 44, 3, 3, 'f1'); ret(x + 2, 42, 2, 1, 'q'); ret(x - 1, 48, 5, 1, 'q'); }
  // a sopa
  ret(2, 58, 11, 1, 'o'); ret(1, 59, 13, 8, 'o'); ret(2, 60, 11, 6, 'G'); ret(3, 60, 2, 5, 'g'); ret(3, 59, 9, 1, 'n'); p(5, 59, 'f'); p(9, 59, 'y'); ret(3, 67, 9, 2, 'f3'); ret(5, 67, 5, 2, 'f2'); ret(2, 69, 11, 2, 'b'); linha(10, 55, 8, 59, ['a']);
  barril(53, 60);
});

// ---------- galpão da Porteira: aberto na frente, com a lenha empilhada até onde dá ----------
obra('galpao', 'Porteira', ({ p, ret, linha, elipse, caixa }) => {
  ret(3, 24, 58, 39, 'o'); for (let x = 4; x < 60; x++) ret(x, 25, 1, 37, (x - 4) % 7 === 6 ? 'o' : 'br');
  // a lenha: toras de ponta, cada fila com um pouco de cada madeira
  for (let f = 0; f < 5; f++) for (let k = 0; k < 6 - (f > 3 ? 2 : 0); k++) {
    const x = 9 + k * 6 + f % 2 * 2, y = 58 - f * 6, [a, b] = [['a', 't'], ['s', 'a'], ['q', 'B'], ['a', 'b']][Math.floor(azar(k, f, 5) * 4)];
    elipse(x, y, 3.6, 3.6, 'o'); elipse(x, y, 2.7, 2.7, a); p(x, y, b); p(x + 1, y, b); p(x - 1, y - 1, b); p(x + 1, y + 2, b);
  }
  // o cavalete e a serra
  linha(47, 60, 51, 50, ['t', 'b']); linha(55, 60, 51, 50, ['t', 'b']); ret(45, 48, 13, 5, 'o'); ret(46, 49, 11, 2, 't'); ret(46, 51, 11, 1, 'b'); elipse(46.5, 50, 1.5, 1.6, 'a');
  ret(47, 38, 11, 1, 'vg'); for (let x = 47; x < 57; x++) { p(x, 40, 'L'); p(x, 41, x % 2 ? 'g' : 'l'); } ret(56, 39, 2, 4, 'r'); // serra na parede
  // postes, um deles trocado
  for (const [x, a, b, c] of [[3, 'a', 't', 'b'], [42, 'm1', 'm2', 'm3'], [57, 't', 'vg', 'vG']]) { ret(x - 1, 22, 6, 41, 'o'); ret(x, 23, 1, 39, a); ret(x + 1, 23, 2, 39, b); ret(x + 3, 23, 1, 39, c); }
  // lampião
  ret(52, 25, 1, 2, 'G'); caixa(50, 27, 5, 6, 'f2'); ret(51, 28, 3, 3, 'f1'); ret(50, 27, 5, 1, 'G'); ret(50, 32, 5, 1, 'G');
  // telhado de tábuas, com musgo e um remendo
  for (let x = 0; x < 64; x++) { const y0 = Math.round(6 + x * 0.06), fim = 23 + (azar(x >> 2, 3) > 0.6 ? 1 : 0); for (let y = y0; y <= fim; y++) { const f = Math.floor((y - y0) / 6), d = (x + f * 5) % 11; p(x, y, y - y0 < 1 ? 'a' : (y - y0) % 6 === 5 || d === 0 ? 'm3' : azar((x + f * 5) / 11 | 0, f, 4) > 0.5 ? 'm1' : 'm2'); } p(x, y0 - 1, 'o'); p(x, fim + 1, 'o'); }
  for (const x of [0, 63]) ret(x, 6, 1, 18, 'o');
  for (const [x, y, w] of [[3, 7, 9], [20, 13, 6], [48, 10, 8], [36, 19, 7]]) { ret(x, y, w, 2, 'f'); ret(x + 1, y + 2, w - 3, 1, 'F'); }
  caixa(27, 11, 9, 6, 'z2'); ret(27, 11, 9, 1, 'z1'); p(28, 13, 'o'); p(34, 13, 'o');
});

// ---------- estalagem do Pouso Seco: três partes, de três épocas, sob um telhado que foi emendando ----------
obra('estalagem', 'Pouso Seco', ({ p, ret, txt, linha, caixa, pedras, janela, porta, barril }) => {
  ret(2, 36, 92, 35, 'o'); ret(3, 36, 90, 34, 're'); ret(3, 36, 90, 4, 'rs');
  for (const [x, y, w] of [[24, 60, 5], [60, 48, 4], [86, 58, 4]]) { ret(x, y, w, 1, 'rs'); ret(x + 1, y + 1, w, 1, 'rs'); }
  for (let x = 63; x < 93; x++) ret(x, 40, 1, 24, (x - 63) % 6 === 5 ? 'm3' : azar((x - 63) / 6 | 0, 7) > 0.5 ? 'm1' : 'm2'); // a parte de tábuas
  pedras(3, 64, 90, 6, 31); ret(3, 63, 90, 1, 'vG');
  for (const x of [3, 27, 61, 91]) { ret(x, 38, 2, 32, 'vg'); ret(x + 1, 38, 1, 32, 'vG'); }
  // janelas: a do oeste é a primeira
  janela(7, 45, 12, 12); janela(69, 46, 8, 9); janela(81, 46, 8, 9);
  // porta larga, para passar gente com carga
  ret(35, 41, 20, 2, 'vg'); caixa(36, 44, 18, 26, 'po'); for (let x = 39; x < 54; x += 4) ret(x, 44, 1, 26, 'pO'); ret(44, 43, 2, 27, 'o'); ret(36, 49, 18, 1, 'G'); ret(36, 63, 18, 1, 'G'); p(42, 57, 'y'); p(47, 57, 'y');
  // telhado: palha, telha e tábua
  for (let x = 0; x < 96; x++) {
    const parte = x < 28 ? 0 : x < 62 ? 1 : 2, y0 = [12, 7, 11][parte] + Math.round(azar(x >> 3, parte) * 0.8), fim = 36 + (parte ? 0 : Math.round(azar(x >> 1, 6) * 2));
    for (let y = y0; y <= fim; y++) {
      const k = y - y0, fila = Math.floor(k / 5), dx = (x + fila % 2 * 4) % 8;
      p(x, y, parte === 0 ? (k < 2 ? 'p1' : (k + Math.round(azar(x, 0) * 2)) % 7 === 6 ? 'p3' : azar(x, k / 7 | 0, 2) > 0.65 ? 'p1' : 'p2')
        : parte === 1 ? (k < 2 ? 't1' : k % 5 === 4 || dx === 0 ? 't3' : azar(x + fila % 2 * 4 >> 3, fila, 4) > 0.6 ? 't1' : 't2')
          : (k < 1 ? 'a' : k % 6 === 5 || (x + Math.floor(k / 6) * 5) % 11 === 0 ? 'm3' : azar((x + Math.floor(k / 6) * 5) / 11 | 0, k / 6 | 0, 3) > 0.5 ? 'm1' : 'm2'));
    }
    p(x, y0 - 1, 'o'); p(x, fim + 1, 'o');
  }
  for (const [x, y] of [[0, 12], [95, 11]]) ret(x, y, 1, 26, 'o'); for (const x of [27, 62]) ret(x, 7, 1, 29, 'o');
  caixa(68, 16, 8, 6, 'z2'); ret(68, 16, 8, 1, 'z1'); p(69, 18, 'o'); p(74, 18, 'o');
  // água-furtada, com alguém ainda acordado
  for (let k = 0; k <= 9; k++) { ret(44 - k, 12 + k, 2 + k * 2, 1, 're'); ret(43 - k, 12 + k, 2, 1, 't1'); ret(45 + k, 12 + k, 2, 1, 't2'); p(42 - k, 12 + k, 'o'); p(47 + k, 12 + k, 'o'); }
  ret(36, 22, 18, 9, 're'); ret(35, 22, 1, 10, 'o'); ret(54, 22, 1, 10, 'o'); janela(41, 20, 8, 9);
  caixa(18, 2, 9, 15, 'p6'); pedras(18, 2, 9, 15, 33); ret(17, 1, 11, 2, 'p5');
  // placa: uma lua, para quem procura cama
  ret(56, 42, 9, 1, 'vG'); p(57, 43, 'G'); p(63, 43, 'G'); caixa(55, 45, 11, 11, 'Z'); txt(57, 46, `
    ..hhh..
    .hh...y
    hh.....
    hh..y..
    hh.....
    .hh...h
    ..hhhh.`);
  // cocho e barril
  barril(21, 60); ret(66, 61, 22, 9, 'o'); ret(67, 62, 20, 2, 'u'); ret(67, 62, 20, 1, 'U'); ret(67, 64, 20, 4, 't'); ret(67, 66, 20, 1, 'b'); for (const x of [69, 83]) ret(x, 64, 2, 6, 'B');
});

// ---------- a seda na janela do oeste, desenhada por cima da estalagem com o canto em (5, 43) ----------
folha.peca('estalagem_seda', 'Pouso Seco', [336, 96, 16, 16], ({ p, ret }) => {
  ret(0, 0, 16, 16, 'o'); for (let y = 1; y < 15; y++) for (let x = 1; x < 15; x++) p(x, y, (x + (y > 8 ? 1 : 0)) % 4 === 0 ? 's' : azar(x, y >> 2, 3) > 0.75 ? 'S' : 'w');
  ret(1, 1, 14, 1, 'S'); for (const [x, y] of [[1, 2], [14, 2], [1, 14], [14, 14], [7, 2]]) p(x, y, 'G'); ret(1, 8, 14, 1, 's');
}, false);

// ---------- o fogo dentro da casa aberta, desenhado por cima dela com o canto em (24, 49) ----------
for (let n = 0; n < 4; n++) folha.peca(`casa_aberta_fogo_${n}`, 'Abrigo da Neve', [272 + n * 16, 96, 16, 16], ({ p, ret }) => {
  for (const [meia, alto, cor] of [[5, 11, 'f3'], [4, 8, 'f2'], [2, 5, 'f1']]) for (let x = -meia; x <= meia; x++) { const h = Math.max(1, Math.round((alto - Math.abs(x) * 1.6) * (0.75 + 0.25 * Math.sin(n * Math.PI / 2 + x * 2.1 + alto)))); ret(8 + x, 14 - h, 1, h, cor); }
  ret(3, 14, 11, 1, 'b'); ret(4, 13, 3, 1, 'B'); ret(9, 13, 4, 1, 't'); p([5, 10, 7, 11][n], [2, 4, 1, 3][n], 'f2');
}, false);

// ---------- o sino de Benedito, desenhado por cima da capela, com o canto em (28, 25) ----------
folha.peca('capela_sino', 'Vila do Eco', [256, 96, 16, 16], ({ txt }) => txt(0, 0, `
  ...GG...
  ..iLLg..
  ..iLlg..
  ..iLlg..
  .iLLllg.
  .iLLllg.
  iLLLlllg
  oooooooo
  ...sS...`), false);

// ---------- pás do moinho: um quarto de volta em quatro quadros ----------
for (let n = 0; n < 4; n++) folha.peca(`moinho_pas_${n}`, 'Prado das Ervas', [n * 64, 96, 64, 64], ({ p, elipse }) => {
  const ang = n * Math.PI / 8 + 0.18;
  for (let y = 0; y < 64; y++) for (let x = 0; x < 64; x++) for (let k = 0; k < 4; k++) {
    const a = ang + k * Math.PI / 2, dx = x - 31.5, dy = y - 31.5, r = dx * Math.cos(a) + dy * Math.sin(a), d = -dx * Math.sin(a) + dy * Math.cos(a);
    if (r < 2 || r > 29.5) continue;
    if (Math.abs(d) <= 1) p(x, y, 'm2');
    else if (r > 8 && d > 1 && d <= 8) p(x, y, d > 7 || r > 28.5 || r < 9 ? 'm1' : Math.floor(r) % 6 === 0 ? 'S' : 'w');
  }
  elipse(31.5, 31.5, 3.5, 3.5, 'o'); elipse(31.5, 31.5, 2.5, 2.5, 'y');
});

export default folha;
