// Segunda folha de cenário, 256×88: oito árvores 32×40, oito objetos 32×32 e dezesseis 16×16.
import { criarFolha, azar } from './folha.mjs';

const folha = criarFolha(256, 88);
const arvore = (nome, regiao, col, f) => folha.peca(nome, regiao, [col * 32, 0, 32, 40], f);
const grande = (nome, regiao, col, f) => folha.peca(nome, regiao, [col * 32, 40, 32, 32], f);
const pequena = (nome, regiao, col, f) => folha.peca(nome, regiao, [col * 16, 72, 16, 16], f);

// ---------- árvores ----------
const raiz = ({ ret, p }, x, l) => { ret(x - 1, 37, l + 2, 1, 'b'); p(x - 1, 38, 'b'); p(x + l, 38, 'B'); ret(x + 1, 38, l - 2, 1, 'B'); };
arvore('macieira', 'Prado das Ervas', 0, d => {
  const { poste, tufo, txt } = d;
  poste(14, 24, 14, 'tbbB'); raiz(d, 14, 4);
  for (const [x, y, r] of [[16, 9, 8], [8, 15, 7], [23, 15, 7], [16, 18, 8], [10, 21, 6], [22, 21, 6]]) tufo(x, y, r, '1234');
  for (const [x, y] of [[9, 12], [17, 7], [23, 14], [14, 17], [8, 21], [20, 21], [26, 19]]) txt(x, y, `
    wr
    rR`);
});
arvore('betula', 'Bosque Antigo', 1, d => {
  const { poste, tufo, ret } = d;
  poste(14, 14, 25, 'iwsS');
  for (const [x, y, l] of [[14, 25, 2], [16, 28, 2], [14, 31, 1], [15, 34, 3], [14, 37, 2]]) ret(x, y, l, 1, 'o');
  for (const [x, y, r] of [[16, 7, 6], [11, 12, 6], [21, 13, 6], [15, 17, 7], [10, 20, 4.5], [21, 20, 5]]) tufo(x, y, r, 'hy23');
});
arvore('salgueiro', 'Brejo Sussurrante', 2, d => {
  const { poste, tufo, ret, p } = d;
  poste(13, 16, 22, 'tbbBB'); raiz(d, 13, 5);
  for (const [x, y, r] of [[16, 10, 9], [8, 13, 6.5], [23, 13, 6.5]]) tufo(x, y, r, 'j23J');
  for (let x = 2; x < 29; x++) { // ramos caídos
    if (x % 4 === 1) continue;
    const meio = Math.abs(x - 15.5), fim = 20 + Math.round(meio * 0.75 + azar(x >> 1, 4, 2) * 5);
    for (let y = 14; y < fim; y++) p(x, y, x % 4 === 2 ? 'j' : x % 4 === 3 ? '3' : 'J');
  }
});
arvore('carvalho_anciao', 'Bosque Antigo', 3, d => {
  const { poste, tufo, linha, elipse, p } = d;
  poste(11, 20, 18, 'tbbbbbbbBB');
  linha(8, 38, 12, 34, 'tb'); linha(22, 38, 19, 34, 'BB'); linha(12, 24, 6, 18, 'tb'); linha(19, 24, 25, 18, 'bB');
  for (const [x, y] of [[13, 27], [13, 28], [14, 33], [18, 31], [18, 32], [13, 35]]) p(x, y, 'B');
  for (const [x, y, r] of [[16, 8, 8], [8, 11, 7], [23, 11, 7], [6, 17, 5], [25, 17, 5], [16, 16, 8]]) tufo(x, y, r, 'f3FD');
  elipse(16, 30, 2, 3, 'o'); p(15, 29, 'h'); p(17, 29, 'h');
});
arvore('arvore_seca', 'Ruínas de Cinza', 4, d => {
  const { poste, linha, ret } = d;
  poste(14, 18, 20, 'LmmM'); ret(13, 37, 6, 1, 'm'); ret(12, 38, 8, 1, 'M');
  linha(14, 24, 6, 15, 'mM'); linha(6, 15, 5, 8, 'm'); linha(9, 18, 3, 17, 'm');
  linha(16, 21, 24, 12, 'mM'); linha(24, 12, 25, 5, 'm'); linha(21, 15, 28, 13, 'm');
  linha(14, 18, 12, 9, 'mM'); linha(12, 9, 9, 4, 'm'); linha(13, 12, 17, 5, 'm'); linha(17, 28, 22, 25, 'M');
});
arvore('ipe_rosa', 'Vila do Eco', 5, d => {
  const { poste, tufo, linha, p } = d;
  poste(14, 22, 16, 'tbbB'); raiz(d, 14, 4); linha(14, 26, 9, 20, 'tb'); linha(16, 26, 22, 20, 'bB');
  for (const [x, y, r] of [[16, 8, 7.5], [8, 13, 6.5], [24, 13, 6.5], [16, 16, 7], [6, 18, 4], [26, 18, 4]]) tufo(x, y, r, '5678');
  for (const [x, y] of [[7, 37], [10, 34], [22, 36], [25, 38], [20, 32]]) { p(x, y, '6'); p(x + 1, y, '5'); }
});
arvore('pinheiro_alto', 'Pinheiral', 6, d => {
  const { poste, p } = d;
  poste(14, 32, 7, 'tbbB');
  for (const [topo, fim, meia] of [[21, 34, 12], [14, 26, 10], [7, 18, 8], [1, 10, 5]]) for (let y = topo; y <= fim; y++) {
    const k = Math.max(1, Math.round((y - topo + 1) / (fim - topo + 1) * meia) - (y % 3 === 0 ? 1 : 0));
    for (let x = 16 - k; x < 16 + k; x++) {
      if (y === fim && (x & 3) === 1) continue;
      const q = (x - 16) / k + (azar(x, y, topo) - 0.5) * 0.5;
      p(x, y, y >= fim - 1 ? (x < 12 ? 'F' : 'D') : q < -0.3 ? 'f' : q < 0.35 ? 'F' : 'D');
    }
    if (y === topo && topo > 1) for (let x = 16 - meia + 5; x < 16 + meia - 5; x++) p(x, y, 'D');
  }
});
arvore('coqueiro', 'Costa Partida', 7, d => {
  const { p, ret, elipse } = d;
  for (let y = 13; y <= 37; y++) { const x = Math.round(13 + ((y - 13) / 24 - 1) ** 2 * 4), e = y > 34 ? 1 : 0; ret(x - e, y, 1 + e, 1, 't'); ret(x + 1, y, 2, 1, y % 4 === 0 ? 'B' : 'b'); ret(x + 3, y, 1 + e, 1, 'B'); }
  ret(9, 38, 13, 1, 'S'); ret(7, 37, 4, 1, 's');
  const palma = (dx, alt, queda, claro) => { for (let k = 0; k <= 13; k++) { const u = k / 13, x = 18 + dx * u, y = 11 - alt * Math.sin(u * 2.2) + queda * u * u, g = Math.max(1, Math.round(Math.sin(u * 2.7 + 0.35) * 3)); for (let j = 0; j < g; j++) p(x, y + j, j === 0 ? claro : k % 3 === 0 ? 'D' : 'F'); } };
  palma(-15, 7, 13, 'f'); palma(12, 7, 14, 'f'); palma(-9, 9, 3, 'f'); palma(9, 10, 5, 'f'); palma(-13, 3, 16, 'F'); palma(9, 2, 17, 'F');
  for (const [x, y] of [[16, 14], [20, 14], [18, 16]]) { elipse(x, y, 1.6, 1.6, 'B'); p(x - 1, y - 1, 't'); p(x, y - 1, 'b'); }
});

// ---------- 32×32 ----------
const rocha = (d, cx, cy, rx, ry) => d.elipse(cx, cy, rx, ry, (x, y, u, v) => { const luz = -u * 0.6 - v * 0.8 + (azar(x >> 2, y >> 1, 6) - 0.5) * 0.35; return luz > 0.6 ? 'L' : luz > 0.2 ? 'l' : luz > -0.35 ? 'g' : 'G'; });
grande('pedregulho', 'Pedreira', 0, d => {
  const { ret, linha, elipse, p } = d;
  rocha(d, 19, 17, 11, 12); rocha(d, 9, 23, 7, 7); ret(3, 28, 26, 2, 'G');
  linha(20, 9, 18, 14, 'o'); linha(18, 14, 21, 18, 'o'); linha(9, 21, 11, 25, 'o');
  elipse(17, 7, 6, 2, (x, y) => (azar(x, y, 1) > 0.3 ? 'f' : 'F')); for (const [x, y] of [[13, 9], [14, 10], [20, 9], [22, 9], [22, 10]]) p(x, y, 'F');
  for (let x = 3; x < 29; x += 3) { p(x, 29, 'f'); p(x, 28, 'j'); p(x + 1, 29, 'F'); }
});
grande('tronco_caido', 'Bosque Antigo', 1, d => {
  const { ret, elipse, p, txt, linha } = d;
  ret(6, 15, 21, 2, 't'); ret(6, 17, 22, 5, 'b'); ret(6, 22, 21, 3, 'B');
  for (const [x, y, l] of [[12, 18, 6], [20, 20, 5], [14, 22, 4], [21, 17, 4]]) ret(x, y, l, 1, 'B');
  elipse(6, 20, 4, 5.4, (x, y, u, v) => { const r = Math.hypot(u, v); return r > 0.8 ? 'b' : r > 0.55 ? 'a' : r > 0.35 ? 't' : 'a'; });
  linha(22, 15, 25, 10, 'tB');
  ret(12, 14, 7, 1, 'f'); ret(11, 15, 9, 1, 'F'); for (const x of [12, 15, 18]) p(x, 16, 'F');
  txt(18, 23, `
    .rr..
    rwrR.
    .sS..`);
  for (let x = 3; x < 29; x += 4) { p(x, 25, 'f'); p(x + 1, 26, 'F'); p(x, 26, 'f'); }
});
grande('poco', 'Vila do Eco', 2, d => {
  const { ret, poste, elipse, p } = d;
  poste(6, 9, 13, 'tbB'); poste(23, 9, 13, 'tbB');
  for (let y = 0; y < 8; y++) { const k = 6 + y; for (let x = 16 - k; x < 16 + k; x++) p(x, y + 2, y === 7 ? 'R' : (x + (y >> 1) * 3) % 6 === 0 ? 'R' : x < 16 ? 'r' : y % 2 ? 'R' : 'r'); }
  ret(9, 12, 14, 1, 't'); ret(9, 13, 14, 1, 'B'); ret(15, 14, 1, 4, 's');
  elipse(16, 21, 11, 4, 'L'); elipse(16, 21, 8.5, 2.6, 'o'); elipse(16, 22, 6, 1.2, 'U');
  for (let x = 5; x <= 27; x++) for (let y = 21; y <= 29; y++) { const v = (x - 16) / 11, topo = 21 + 4 * Math.sqrt(Math.max(0, 1 - v * v)), fim = 26 + 4 * Math.sqrt(Math.max(0, 1 - v * v)); if (y > topo && y <= fim) { const f = y / 3 | 0; p(x, y, y % 3 === 0 || (x + f * 3) % 6 === 0 ? 'G' : x < 12 ? 'l' : 'g'); } }
  ret(13, 17, 5, 1, 'g'); ret(13, 18, 5, 3, 'b'); ret(13, 18, 1, 3, 't'); ret(17, 18, 1, 3, 'B');
});
grande('barraca', 'Pinheiral', 3, ({ p, ret, linha }) => {
  for (let y = 5; y <= 28; y++) { const k = Math.round((y - 4) * 0.56); for (let x = 16 - k; x <= 16 + k; x++) { const faixa = Math.abs(x - 16) > k * 0.62; p(x, y, x < 16 ? (faixa ? 'w' : 's') : (faixa ? 's' : 'S')); } }
  for (let y = 11; y <= 28; y++) { const k = Math.round((y - 10) * 0.3); for (let x = 16 - k; x <= 16 + k; x++) p(x, y, Math.abs(x - 16) === k ? 'B' : 'o'); }
  linha(16, 5, 14, 1, 't'); linha(16, 5, 18, 1, 'b');
  for (let y = 25; y <= 26; y++) { const k = Math.round((y - 4) * 0.56), v = Math.round((y - 10) * 0.3); for (let x = 16 - k; x <= 16 + k; x++) if (Math.abs(x - 16) > v) p(x, y, x < 16 ? 'r' : 'R'); }
  ret(1, 28, 1, 2, 't'); ret(30, 28, 1, 2, 'b'); ret(13, 28, 7, 1, 'q');
});
grande('barco', 'Costa Partida', 4, ({ p, ret, linha }) => {
  // Bote de lado: proa alta à esquerda, popa baixa à direita, remo apoiado.
  const borda = x => Math.round(17 - Math.max(0, 10 - x) ** 2 * 0.09 - Math.max(0, x - 22) ** 2 * 0.06);
  linha(12, 17, 25, 6, 'ab'); ret(25, 3, 4, 4, 't'); ret(25, 3, 3, 2, 'a');
  for (let x = 1; x <= 30; x++) {
    const b = borda(x), fundo = Math.min(26, 26 - Math.round(Math.max(0, 8 - x) * 1.35) - Math.round(Math.max(0, x - 24) * 0.9));
    for (let y = b; y <= fundo; y++) { const k = y - b; p(x, y, k === 0 ? 'a' : k === 1 ? 't' : k === 4 || k === 7 ? 'B' : y > 24 ? 'B' : x < 22 ? 'b' : 'q'); }
  }
  ret(14, 19, 4, 3, 'o'); p(14, 19, 'B'); p(17, 21, 'B');
  ret(4, 27, 24, 1, 's'); ret(2, 28, 28, 1, 's'); ret(3, 29, 26, 1, 'S');
});
grande('arco_ruina', 'Ruínas de Cinza', 5, ({ p, elipse }) => {
  const dentro = (x, y) => (y >= 15 ? Math.abs(x - 15.5) < 7 : Math.hypot(x - 15.5, y - 15) < 7), fora = (x, y) => (y >= 15 ? Math.abs(x - 15.5) < 13 : Math.hypot(x - 15.5, y - 15) < 13);
  for (let y = 2; y < 31; y++) for (let x = 2; x < 30; x++) {
    if (!fora(x, y) || dentro(x, y)) continue;
    if (x > 20 && y < 12 + ((x * 3) % 5) - (x > 25 ? -4 : 0)) continue; // parte caída
    const ang = y < 15 ? Math.floor(Math.atan2(15 - y, x - 15.5) * 3.8) : 0, junta = y >= 15 ? (y - 15) % 5 === 4 || (x === (((y - 15) / 5 | 0) % 2 ? 5 : 6) || x === (((y - 15) / 5 | 0) % 2 ? 25 : 26)) : Math.floor(Math.atan2(15 - y, x - 14.5) * 3.8) !== ang;
    p(x, y, junta ? 'G' : (y < 15 ? y < 6 || x < 6 : x === 3 || x === 23) ? 'L' : azar(x >> 1, y >> 1, 8) > 0.75 ? 'g' : x > 15 ? 'g' : 'l');
  }
  elipse(18, 29, 2.4, 1.6, 'g'); p(17, 28, 'L');
  for (const [x, y] of [[4, 11], [3, 12], [4, 13], [3, 14], [3, 15], [4, 16], [3, 17], [5, 10], [24, 29], [26, 28], [27, 29], [25, 30]]) p(x, y, x % 2 ? 'F' : 'f');
});
grande('cristais_estelita', 'Minas Altas', 6, d => {
  const { p, ret } = d;
  const cristal = (cx, topo, fim, r, inclina) => { for (let y = topo; y <= fim; y++) { const k = Math.min(r, (y - topo) * 0.7), c = cx + (fim - y) * inclina; for (let x = Math.round(c - k); x <= Math.round(c + k); x++) { const u = (x - c) / (r + 0.01); p(x, y, y - topo < r * 1.3 && u < 0.2 ? 'x' : u < -0.35 ? 'x' : u < 0.25 ? 'X' : u < 0.7 ? 'z' : 'Z'); } } };
  const tinta = (cx, topo, fim, r, inc) => { for (let y = topo - 1; y <= fim; y++) { const k = Math.min(r, Math.max(0, (y - topo) * 0.7)) + 1, c = cx + (fim - y) * inc; for (let x = Math.round(c - k); x <= Math.round(c + k); x++) p(x, y, 'o'); } };
  for (const a of [[16, 3, 27, 4, 0], [9, 11, 27, 3, -0.18], [23, 9, 27, 3, 0.2], [13, 19, 28, 2, -0.1], [20, 20, 28, 2, 0.1]]) { tinta(...a); cristal(...a); }
  rocha(d, 16, 28, 13, 2.6); ret(6, 30, 20, 1, 'G');
});
grande('monte_feno', 'Prado das Ervas', 7, ({ elipse, p, ret, linha }) => {
  elipse(16, 28, 13, 23, (x, y, u) => { if (y > 28) return null; const q = azar(x, y >> 2, 3) - u * 0.45; return q > 0.85 ? 'h' : q > 0.32 ? 'y' : 'Y'; });
  ret(4, 28, 24, 1, 'Y'); for (const x of [2, 5, 9, 14, 20, 25, 29]) { p(x, 29, 'y'); p(x + 1, 29, 'Y'); }
  linha(27, 28, 22, 6, 'tB'); ret(20, 6, 6, 1, 'g'); for (const x of [20, 22, 25]) ret(x, 2, 1, 4, 'l');
});

// ---------- 16×16 ----------
pequena('barril', 'Vila do Eco', 0, ({ txt }) => txt(3, 2, `
  .aaaaaaaa.
  atttbtttbB
  .bbbbbbbB.
  LlllggggGG
  ttbttbbbBB
  ttbttbbbBB
  ttbttbbbBB
  ttbttbbbBB
  LlllggggGG
  .tbttbbBB.
  .tbttbbBB.
  ..bbbbBB..`));
pequena('caixote', 'Vila do Eco', 1, ({ txt }) => txt(2, 3, `
  aaaaaaaaaaaa
  atttttttttbB
  atBBBBBBBtbB
  atbtbbbbtBbB
  atbbtbbtbBbB
  atbbbttbbBbB
  atbbbttbbBbB
  atbbtbbtbBbB
  atbtbbbbtBbB
  attttttttbbB
  bBBBBBBBBBBB`));
pequena('saco_graos', 'Vila do Eco', 2, ({ txt }) => txt(3, 2, `
  ..s..s.S..
  ..wssssS..
  ...rrrR...
  ..wssssS..
  .wsssssSS.
  wssssssSSS
  wssyhyssSS
  wsshyyssSS
  wsssyhssSS
  wssssssSSS
  .ssssssSS.`));
pequena('placa', 'Vila do Eco', 3, ({ txt, poste }) => { poste(7, 9, 6, 'tB'); txt(1, 2, `
  aaaaaaaaaaaa..
  tttttttttttttt
  tBBtBBBtBBttbb
  ttttttttttttbB
  tBBBtBBtttttb.
  bbbbbbbbbbbB..`); });
pequena('balde', 'Vila do Eco', 4, ({ txt }) => txt(3, 2, `
  ...gggg...
  ..g....g..
  .g......g.
  aattttttbB
  aUuuuuuUUB
  tttbttbbBB
  LllllgggGG
  .ttbttbBB.
  .ttbttbBB.
  .llllggGG.
  ..tbttbB..`));
pequena('vaso_quebrado', 'Ruínas de Cinza', 5, ({ txt }) => txt(1, 1, `
  ...cccqqR.....
  ...coooo......
  ....ccq.......
  ...cccqq......
  ..cccqqq......
  .ccccqqqq.....
  .wrwrwrwrwR...
  .ccccqqqqqR...
  .ccccqqqqqR...
  .ccccqqqqqR.c.
  ..cccqqqqR.cqR
  ...ccqqqR.cqqR
  ...cqqqqR.....`));
pequena('abobora', 'Prado das Ervas', 6, ({ txt }) => txt(1, 3, `
  ......3F......
  .....33...ff..
  ..nnn33nnn.fF.
  .nhnnqnnqnnF..
  nhnnqnnnnqnnq.
  nnnnqnnnnqnnqq
  nnnnqnnnnqnnqq
  nnnnqnnnnqnnqq
  nnnnqnnnnqnqqq
  .nnnnqnnqnnqq.
  ..nqqqqqqqqq..`));
pequena('colmeia', 'Prado das Ervas', 7, ({ txt }) => txt(2, 1, `
  ....hhyY....
  ...hyyyyY...
  ..YYYYYYYY..
  ..hyyyyyyY..
  .hyyyyyyyyY.
  .YYYYYYYYYY.
  .hyyyooyyyY.
  hyyyyooyyyyY
  YYYYYYYYYYYY
  .hyyyyyyyyY.
  tttttttttttB
  .bB......bB.
  .bB......bB.`));
pequena('samambaia', 'Bosque Antigo', 8, ({ txt }) => txt(1, 3, `
  ...ff....ff...
  .fFfFf..fFfFf.
  fF..fFffFf..Ff
  f..ffFfFFff..f
  .ffFfFFfFfFff.
  fFf.fFfFFf.fFF
  f..fFfFFfFf..F
  ..fF.fFFf.Ff..
  ..f..DFFD..F..
  .....DDDD.....`));
pequena('moita_flores', 'Prado das Ervas', 9, ({ txt }) => txt(1, 4, `
  ...w....6.....
  .fwyw.f676.f..
  ffFwFffF6FfffF
  f6FfFfwFfFfwFF
  676fFwywFfwywD
  F6fFfFwFfFFwFD
  fFfFfFfF6FfFDD
  FfFDFfF676FDDD
  .FFDFFFF6FDDD.
  ..DDDDDDDDDD..`));
pequena('vitoria_regia', 'Brejo Sussurrante', 10, ({ txt }) => txt(1, 4, `
  ......5.......
  ....65756.....
  ...6575756ff..
  .fff67h76ffFf.
  fffffFhFfffffF
  ffFfffFfffFffF
  Ffffff.FfffffF
  .FFfff..FffFF.
  ...FFF...FF...`));
pequena('estrela_mar', 'Costa Partida', 11, ({ txt }) => txt(2, 2, `
  .....cc.....
  .....cn.....
  ....cwnq....
  ....cnnq....
  cccccwnnqqqq
  .ccwnnwnnwq.
  ..ccnwnnqq..
  ...cnnnwq...
  ..cnwnqnnq..
  ..cnnq.qnnq.
  .cnq.....qq.`));
pequena('lapide', 'Ruínas de Cinza', 12, ({ txt }) => txt(2, 1, `
  ...LLLLll...
  ..LlllllgG..
  .LlllllllgG.
  .LlGGGGGlgG.
  .LlllllllgG.
  .LlGGGlGlgG.
  .LlllllllgG.
  .LllGGGllgG.
  .Lllllllogg.
  .Lllllloogg.
  .lggggggggG.
  fFfgggggGfFf
  .FfFfFfFfFF.`));
pequena('boneco_neve', 'Picos do Inverno', 13, ({ txt }) => txt(1, 1, `
  .....GGGG.....
  ....GGGGGG....
  .....iiII.....
  ....ioiIoI....
  ....iinnII....
  ....rrrrRR....
  .B.iiirRIIK.B.
  ..biiiiRIIKb..
  ...iiioiIIK...
  ..iiiiiiIIKK..
  ..iiiioiIIKK..
  ..iiiiiiIIKK..
  ...IIIIIIKK...`));
pequena('fogueira_apagada', 'Pinheiral', 14, ({ txt }) => txt(1, 5, `
  .....L........
  ......L.......
  .Mm..l...mM...
  ..mMMm.mMMm...
  .Ll.MmMmM.lg..
  LlgGMnMMGGLlg.
  lgGMMMnMMGlgG.
  .GLlgMMLlgGG..
  ..lgG.LlgG....`));
pequena('toco_machado', 'Pinheiral', 15, ({ txt }) => txt(1, 1, `
  .........Ll...
  ........Lllg..
  ......ttLllgG.
  .....tb..lgG..
  ....tb....G...
  ...tb.........
  ..aobaaaaa....
  .aatttttaat...
  .atttattttab..
  .taattttaabB..
  .tbtttttbbbB..
  .tbbtbbbbBbB..
  .tbbtbbBbBbB..
  tbb.bbB..bbBB.`));

export default folha;
