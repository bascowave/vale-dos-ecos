// Objetos de cenário do vale, por região. A folha tem 128×48: oito peças 16×16 em cima e oito 16×32 embaixo.
// Cada peça é desenhada sem contorno; a tinta do jogo é passada no fim, em volta de tudo.
import { criarFolha } from './folha.mjs';

const folha = criarFolha(128, 48);
const peca = (nome, regiao, col, alta, desenhar, contorno) => folha.peca(nome, regiao, [col * 16, alta ? 16 : 0, 16, alta ? 32 : 16], desenhar, contorno);

// ---------- 16×16 ----------
peca('cerca_quebrada', 'Prado das Ervas', 0, false, ({ p, ret, poste }) => {
  ret(5, 5, 6, 1, 't'); ret(5, 6, 6, 1, 'B');
  ret(5, 10, 2, 1, 't'); p(5, 11, 'B'); p(10, 10, 't'); p(10, 11, 'B');
  poste(2, 3, 11, 'tbB'); p(2, 2, 't'); p(3, 2, 'b');
  poste(11, 4, 10, 'tbB'); p(12, 3, 'b');
});
peca('feixe_trigo', 'Prado das Ervas', 1, false, ({ txt }) => txt(2, 2, `
  ..h..h..h...
  .hyh.yhhyh..
  .yYyhyYyYyh.
  .hyYyyYyYyY.
  ..yYyYyYyY..
  ...yYyYyY...
  ....rrrR....
  ....RrRR....
  ...yyYyYY...
  ..hyYyYyYY..
  .hyYyYyYyYY.
  .y.yY.yY.YY.`));
peca('pilha_lenha', 'Pinheiral', 2, false, ({ txt }) => {
  const tora = `
    .aa.
    atab
    aatb
    .bB.`;
  for (const [x, y] of [[1, 10], [6, 10], [11, 10], [3, 5], [8, 5]]) txt(x, y, tora);
});
peca('cogumelos', 'Bosque Antigo', 3, false, ({ txt }) => {
  txt(1, 2, `
    ..rrrr..
    .rwrrrr.
    rrrrrwrR
    rwrrrrRR
    RRRwRRRR
    ..SsSS..
    ..wssS..
    ..wssS..
    ..wssS..
    ..sssS..`);
  txt(10, 7, `
    .rr.
    rwrR
    RRRR
    .sS.
    .sS.`);
  txt(0, 12, `
    .f...F....f...F.
    ..fFfFfFFfFfFF..`);
});
peca('carrinho_mina', 'Minas Altas', 4, false, ({ ret, txt }) => {
  txt(3, 3, `
    ...cl.....
    .lcqgcl.c.
    lgGcqggcqG`);
  txt(2, 6, `
    LLLLLLLLLLLl
    glllgllgllgG
    .gllgllgllG.
    .gggGggGggG.
    ..GGGGGGGG..`);
  for (const x of [4, 9]) txt(x, 12, `
    LlG
    loG
    gGG`);
});
peca('trilho_mina', 'Minas Altas', 5, false, ({ ret }) => { // repete na horizontal
  for (const x of [2, 10]) { ret(x, 2, 4, 12, 'o'); ret(x + 1, 3, 2, 10, 'b'); ret(x + 2, 3, 1, 10, 'B'); }
  for (const y of [4, 10]) { ret(0, y, 16, 1, 'L'); ret(0, y + 1, 16, 1, 'G'); }
}, false);
peca('ancora', 'Costa Partida', 6, false, ({ txt }) => txt(2, 1, `
  .....lg.....
  ....l..G....
  .....lg.....
  ...tttbbB...
  .....lg.....
  .....lg.....
  .....lg.....
  .l...lg...g.
  llg..lg..ggG
  .lg..lg..gG.
  .llgglgggGG.
  ..lgggggGG..
  ....ggGG....`));
peca('arbusto_nevado', 'Picos do Inverno', 7, false, ({ txt }) => txt(1, 4, `
  ....iiiii.....
  ..iiiiiiiiI...
  .iiiIiiiIiiiI.
  .iIFfIiIFfIII.
  iIfFfFIfFrFIIK
  IfFrFfFfFfFDFK
  fFfFfFDfFDFrFD
  FfFDFrFfFFDFDD
  .FFfFDFFDFDDD.
  ..DFDDDFDDDD..`));

// ---------- 16×32 ----------
peca('juncos', 'Brejo Sussurrante', 0, true, ({ p, ret }) => {
  for (const [x, topo, cor] of [[3, 12, 'j'], [7, 5, 'j'], [12, 9, 'J']]) {
    ret(x, topo, 1, 30 - topo, cor); p(x, topo - 1, 'a');
    ret(x, topo + 1, 1, 6, 't'); ret(x + 1, topo + 1, 1, 6, 'B');
  }
  for (const [x, y, c] of [[1, 23, 'j'], [5, 21, 'J'], [9, 20, 'j'], [10, 24, 'J'], [14, 22, 'j']]) ret(x, y, 1, 30 - y, c);
  ret(2, 26, 12, 3, 'J'); for (const x of [2, 4, 6, 8, 11, 13]) p(x, 26, 'j');
  ret(1, 29, 14, 1, 'j'); ret(3, 30, 10, 1, 'J');
});
const fuste = ({ ret, poste }, y, h) => poste(4, y, h, 'LlGlgGgG');
const base = ({ ret }) => { ret(3, 26, 10, 1, 'L'); ret(3, 27, 10, 1, 'g'); ret(2, 28, 12, 1, 'L'); ret(2, 29, 12, 1, 'g'); ret(2, 30, 12, 1, 'G'); };
peca('coluna', 'Ruínas de Cinza', 1, true, d => {
  const { p, ret } = d;
  ret(2, 1, 12, 1, 'L'); ret(2, 2, 12, 1, 'l'); ret(2, 3, 12, 1, 'g'); ret(3, 4, 10, 1, 'G');
  fuste(d, 5, 21); base(d);
  for (const [x, y] of [[6, 11], [7, 12], [7, 13], [8, 14], [9, 20], [8, 21]]) p(x, y, 'o');
  for (const [x, y] of [[2, 29], [3, 28], [4, 27], [4, 26], [4, 25], [5, 24]]) p(x, y, 'j');
});
peca('coluna_quebrada', 'Ruínas de Cinza', 2, true, d => {
  const { p, ret, txt } = d;
  fuste(d, 16, 10); base(d);
  txt(4, 12, `
    ..L.....
    .LlL....
    LllLL.L.
    LlGlLLlL`);
  for (const [x, y] of [[9, 19], [8, 20], [8, 21], [7, 22]]) p(x, y, 'o');
  for (const [x, y] of [[11, 24], [11, 25], [12, 26], [12, 27], [13, 28], [10, 25]]) p(x, y, 'j');
});
peca('estandarte', 'Ruínas de Cinza', 3, true, ({ p, ret, poste, txt }) => {
  poste(7, 2, 29, 'tB'); p(7, 1, 'h'); p(8, 1, 'y');
  ret(2, 4, 12, 1, 't'); p(1, 4, 'y'); p(14, 4, 'Y');
  txt(3, 5, `
    VVVVVVVVVV
    vvvvvvvvvV
    vvvveevvvV
    vvvevvevvV
    vveveevevV
    vvevewevvV
    vvevvvvevV
    vvveeeevvV
    vvvvvvvvvV
    yyyyyyyyyY
    vvvvvvvvvV
    vvvv.vvvvV
    vvv..vvv.V
    .vv...vv..
    .v.....v..`);
});
peca('tocha', 'Minas Altas', 4, true, ({ ret, poste, txt }) => {
  poste(7, 14, 17, 'tB');
  txt(5, 11, `
    lllllG
    .gGgG.
    ..gG..`);
  txt(4, 1, `
    ...r....
    ...rr...
    .r.rnr..
    .rrnnr..
    .rnnhnr.
    rrnhhnr.
    rnnhhhnr
    rnhhwhnr
    rnhwwhnr
    .rnhhnr.`);
  ret(6, 18, 4, 1, 'g'); ret(6, 28, 4, 1, 'b'); ret(5, 29, 6, 2, 'B');
});
peca('lampiao', 'Vila do Eco', 5, true, ({ p, ret, poste, txt }) => {
  poste(3, 3, 28, 'tB'); p(3, 2, 't'); p(4, 2, 'b');
  ret(5, 5, 8, 1, 't'); p(5, 8, 'b'); p(6, 7, 'b'); p(7, 6, 'b');
  p(11, 6, 'g'); p(11, 7, 'g');
  txt(9, 8, `
    .lgG.
    lgggG
    YhhnY
    YwhhY
    YhhnY
    lgggG
    ..G..`);
  ret(2, 29, 4, 1, 'l'); ret(1, 30, 6, 1, 'g');
});
peca('mastro_partido', 'Costa Partida', 6, true, ({ p, ret, poste, txt }) => {
  poste(7, 5, 25, 'tbB'); p(7, 4, 't'); p(8, 4, 'b'); p(7, 3, 't');
  ret(1, 8, 14, 1, 't'); ret(1, 9, 14, 1, 'B');
  txt(2, 10, `
    wwwssswwwssS
    wwssswwwsssS
    wwsssww.sssS
    wwssw...ssS.
    .wss.....sS.
    .ws......s..
    ..s.........`);
  ret(7, 10, 1, 8, 't'); ret(8, 10, 1, 8, 'b'); ret(9, 10, 1, 8, 'B');
  ret(6, 21, 5, 1, 'a'); ret(6, 22, 5, 1, 'S');
  ret(4, 28, 9, 1, 's'); ret(2, 29, 12, 1, 's'); ret(1, 30, 14, 1, 'S');
});
peca('pinheiro_nevado', 'Picos do Inverno', 7, true, ({ p, ret, poste }) => {
  poste(7, 26, 5, 'bB');
  for (const [topo, fim, meia] of [[15, 26, 7], [8, 18, 5], [1, 10, 4]]) for (let y = topo; y <= fim; y++) {
    const k = Math.max(1, Math.round((y - topo + 1) / (fim - topo + 1) * meia));
    for (let x = 8 - k; x < 8 + k; x++) {
      const neve = y - topo < (fim - topo) * 0.45 + ((x * 5 + topo) % 3) - (x > 8 ? 2 : 0);
      p(x, y, neve ? (x < 8 ? 'i' : x < 10 ? 'I' : 'K') : y === fim ? 'D' : x < 6 ? 'f' : x < 10 ? 'F' : 'D');
    }
    if (y === fim) for (let x = 8 - k; x < 8 + k; x += 3) p(x, y, null);
  }
});

export default folha;
