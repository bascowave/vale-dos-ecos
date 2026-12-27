// Folha das ruínas, da Atalaia e do Abrigo da Neve, 128×64: duas fachadas 32×48 em cima e sete peças 16×16 embaixo.
// As fachadas são todas iguais de propósito: a cidade fazia tudo reto e repetido. O que a vila faz é torto e remendado.
import { criarFolha, azar } from './folha.mjs';

const folha = criarFolha(128, 64, {
  1: '#a3958c', 2: '#857770', 3: '#665a58', 4: '#4a3f43', // reboco, do limpo ao chamuscado
  5: '#5e4238', 6: '#443031', 7: '#35262d', // viga carbonizada
  8: '#c7beb8', 9: '#aaa09b', 0: '#8a807e', // cinza fria
});
const fachada = (nome, col, f) => folha.peca(nome, 'Ruínas de Cinza', [col * 32, 0, 32, 48], f);
const pequena = (nome, regiao, col, f) => folha.peca(nome, regiao, [col * 16, 48, 16, 16], f);

// ---------- fachadas ----------
/** A mesma casa sempre. topo(x) diz até onde a parede ficou de pé. */
function casa({ p, ret }, topo) {
  const fuligem = (x, y) => { // sobe das janelas e da porta
    for (const [cx, y0, l, forca] of [[8, 19, 5, 13], [23, 19, 5, 13], [16, 34, 5, 7]]) { const d = y0 - y; if (d >= 0 && d < forca && Math.abs(x - cx) <= l - d * 0.12) return 1 - d / forca; }
    return 0;
  };
  for (let x = 0; x < 32; x++) for (let y = Math.max(0, Math.round(topo(x))); y < 48; y++) {
    const q = fuligem(x, y) + (azar(x >> 1, y >> 1, 3) - 0.5) * 0.35, junta = y > 41 && (y === 44 || (x + (y > 44 ? 4 : 0)) % 8 === 0);
    p(x, y, y > 41 ? (junta ? '4' : x % 8 < 3 ? '2' : '3') : q > 0.55 ? '4' : q > 0.2 ? '3' : x < 2 || azar(x, y, 9) > 0.93 ? '1' : '2');
  }
  const viga = (x, y, w, h) => { for (let j = 0; j < h; j++) for (let i = 0; i < w; i++) if (y + j >= topo(x + i)) p(x + i, y + j, j === 0 && w > h || i === 0 && h > w ? '5' : azar(x + i >> 1, y + j >> 1, 5) > 0.6 ? '7' : '6'); };
  viga(0, 31, 32, 3); viga(0, 14, 2, 28); viga(30, 14, 2, 28); viga(0, 41, 32, 1);
  const vao = (x, y, w, h) => { for (let j = 0; j < h; j++) for (let i = 0; i < w; i++) p(x + i, y + j, null); for (let i = -1; i <= w; i++) if (y - 1 >= topo(x + i)) p(x + i, y - 1, '7'); };
  vao(5, 19, 7, 9); vao(20, 19, 7, 9); vao(12, 35, 9, 13);
  for (const x of [5, 20]) if (topo(x + 3) < 26) { ret(x + 3, 19, 1, 9, '7'); ret(x - 1, 28, 9, 1, '1'); }
}
fachada('fachada_queimada', 0, d => {
  const { linha, p } = d, topo = x => 12 + [0, 1, 1, 0, 2, 3, 2, 1, 1, 0, 0, 1, 3, 4, 3, 2][x >> 1];
  casa(d, topo);
  // o que sobrou do telhado: duas pernas e um pedaço da cumeeira
  linha(1, 13, 13, 1, ['5', '6', '7']); linha(28, 13, 19, 4, ['5', '6', '7']); linha(8, 7, 8, 13, ['6']);
  for (const [x, y] of [[13, 1], [20, 4], [8, 14], [23, 15], [17, 33]]) p(x, y, 'r');
  for (const [x, y] of [[14, 2], [19, 5]]) p(x, y, 'n');
});
fachada('fachada_caida', 1, d => {
  const { p, elipse } = d, topo = x => (x < 6 ? 14 + (x >> 1) : x < 14 ? 22 + (x - 6) * 1.3 : x < 26 ? 33 + ((x >> 1) % 3) : 27 - (x - 26) * 1.5);
  casa(d, topo);
  for (const [x, y, rx, ry] of [[16, 45, 8, 3], [24, 44, 5, 4], [9, 46, 5, 2]]) elipse(x, y, rx, ry, (a, b, u, v) => (v < -0.3 ? '2' : azar(a >> 1, b >> 1, 7) > 0.5 ? '3' : '4'));
  d.linha(10, 45, 25, 36, ['6', '7']); p(25, 36, 'n'); p(24, 37, 'r');
});

// ---------- peças pequenas ----------
pequena('monte_cinza', 'Ruínas de Cinza', 0, ({ txt }) => txt(1, 7, `
  .....89.......
  ...888990.....
  ..8899990089..
  .889999900990.
  88999n9990r900
  .990099900000.`));
pequena('viga_queimada', 'Ruínas de Cinza', 1, ({ txt }) => txt(1, 5, `
  ..........56..
  ........5567..
  .....55667n...
  ...556677..56.
  .5566r77.5567.
  56667.5566r7..
  .77.5566677...
  ....67777.....`));
const pedra = ({ txt }) => txt(3, 3, `
  ..LLll...
  .LLlllg..
  .LlllllgG
  LLlllllgG
  LlllllggG
  LlllllggG
  .LllllggG
  .LlllgggG
  .LllllggG
  FlllgggGF
  .FfFFfFF.`);
const nome = ({ ret }) => { ret(5, 6, 5, 1, 'G'); ret(5, 8, 3, 1, 'G'); };
pequena('pedra_lisa', 'Atalaia', 2, pedra);
pequena('pedra_nome', 'Atalaia', 3, d => { pedra(d); nome(d); });
pequena('pedra_flores', 'Atalaia', 4, d => { pedra(d); nome(d); d.txt(3, 10, `
  ..X.....
  .XxX.X..
  ..Xf.xX.
  ..f.f.f.`); });
// Um par que sobrou, gasto, um pé meio caído. E o sino que se ouve na curva, num galho torto preso com pedras.
pequena('botas', 'Abrigo da Neve', 5, ({ txt }) => txt(2, 6, `
  .aaa........
  .tbb..aaa...
  .tbB..tbb...
  .tbB..tbB...
  .tbbb.tbB...
  tbbbbBtbbbB.
  BBBBBBbbbbbB
  ......BBBBBB`));
pequena('sino_trilha', 'Abrigo da Neve', 6, ({ ret, txt, linha }) => {
  ret(3, 2, 1, 13, 't'); ret(4, 1, 1, 14, 'b'); ret(5, 2, 1, 13, 'B'); linha(5, 1, 12, 2, ['t']); linha(5, 2, 12, 3, ['B']);
  txt(9, 4, `
    ..s..
    .iLl.
    .iLg.
    iLLlg
    iLLlg
    ooooo
    ..s..`);
  txt(1, 13, `
    ..Ll....
    LlglggG.`);
});

export default folha;
