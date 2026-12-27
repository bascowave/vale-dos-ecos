// Marcas que a história deixa nos vilarejos, 128×16: peças de 16×16 que cada pessoa vê conforme o próprio progresso.
import { criarFolha, azar } from './folha.mjs';

const folha = criarFolha(128, 16, { p5: '#b7b0bf', p6: '#978fa1', p7: '#736b80', p8: '#544c62', br: '#241a2c', j1: '#ffe9a0', j2: '#ffb03c' });
const peca = (nome, regiao, col, f) => folha.peca(nome, regiao, [col * 16, 0, 16, 16], f);

peca('lamparina', 'Ladeira', 0, ({ ret, p }) => {
  ret(5, 13, 7, 2, 'p7'); ret(5, 13, 6, 1, 'p5'); ret(7, 3, 3, 1, 'c'); p(6, 4, 'c'); p(10, 4, 'q');
  ret(5, 5, 7, 2, 'c'); ret(9, 5, 3, 2, 'q'); ret(6, 7, 5, 4, 'j2'); ret(7, 7, 3, 4, 'j1'); ret(8, 8, 1, 2, 'w'); ret(5, 11, 7, 2, 'c'); ret(9, 11, 3, 2, 'q');
});
/** A galeria que não é da Ladeira: um buraco baixo na pedra. */
const galeria = ({ p, ret, elipse }) => {
  for (let x = 1; x < 15; x++) for (let y = Math.round(2 + ((x - 7.5) / 3.6) ** 2 * 1.1 + azar(x >> 1, 1) * 1.5); y < 15; y++) { const q = azar(x >> 1, y >> 1, 4) - x * 0.03 - y * 0.02; p(x, y, q > 0.45 ? 'p5' : q > 0.05 ? 'p6' : q > -0.2 ? 'p7' : 'p8'); }
  elipse(7.5, 10, 4, 5, 'br'); ret(4, 10, 8, 5, 'br');
};
peca('galeria', 'Ladeira', 1, d => { galeria(d); for (const [x, y] of [[4, 14], [5, 14], [11, 14], [10, 13]]) d.p(x, y, 'p6'); });
peca('galeria_escorada', 'Ladeira', 2, d => { // cada viga de um jeito
  galeria(d); const { ret, linha, p } = d;
  ret(3, 7, 2, 8, 't'); ret(4, 7, 1, 8, 'B'); linha(12, 7, 11, 14, ['m', 'M']); linha(2, 5, 13, 7, ['a']); linha(2, 6, 13, 8, ['B']); ret(7, 8, 1, 7, 'q'); p(4, 5, 'L'); p(11, 7, 'L');
});
peca('pao', 'Ladeira', 3, ({ txt }) => txt(2, 7, `
  ...taaat....
  ..taBaBatb..
  .taaBaBaatb.
  .tttttttttB.
  wwwbbbbbbwww
  SwwwswwwswwS
  .SSswwwssS..`));
peca('nucleos', 'Ladeira', 4, ({ txt }) => txt(1, 6, `
  ..wwwwwwwww...
  .wsGGswwwwsw..
  wwGgLGsGGwwsw.
  wsGggGGgLGwwww
  SwsGGsGggGsGGw
  .SwwwwsGGsGLGS
  ..SSwwwwwwsGSS
  ....SSSSSSSS..`));

export default folha;
