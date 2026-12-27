// Marcas que a história deixa nos vilarejos, 256×80. Em cima, peças de 16×16 que cada pessoa vê conforme o próprio progresso.
// No meio, a porteira de Gaspar, em quadros de 64×48; embaixo, a cerca e as presas.
import { criarFolha, azar } from './folha.mjs';

const folha = criarFolha(256, 80, { z1: '#8fb3bd', z2: '#6d929f', q1: '#b56a4a', q2: '#8c4a38', q3: '#5f302b', k1: '#8d8798', k2: '#6b6478', k3: '#4c4658', p5: '#b7b0bf', p6: '#978fa1', p7: '#736b80', p8: '#544c62', br: '#241a2c', j1: '#ffe9a0', j2: '#ffb03c' });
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
peca('muda', 'Porteira', 5, ({ txt }) => txt(3, 3, `
  ...ff....
  ..fff.1..
  ...F.111.
  .f..b1...
  fff.b..ff
  ..F.b.ff.
  ...Fb.F..
  ....b....
  ..tBbBt..
  .BBBBBBB.`));
const lobo = ([a, b, c]) => ({ p, ret, elipse }, sentado) => {
  if (sentado) {
    elipse(7, 11, 4, 4, b); ret(4, 8, 2, 7, a); ret(7, 9, 2, 6, b); elipse(12, 13, 2.5, 1.5, c); // corpo, patas e cauda
    elipse(6, 6, 3.5, 3, a); ret(8, 6, 2, 3, b); ret(1, 7, 3, 2, a); p(1, 7, 'o'); p(4, 6, 'y'); // cabeça virada para a cerca
    for (const x of [4, 8]) { ret(x, 2, 2, 2, b); p(x, 1, c); }
  } else {
    elipse(9, 12, 5, 2.4, b); ret(5, 10, 7, 1, a); elipse(13, 13, 2.4, 1.3, c); ret(1, 14, 7, 1, a); // corpo no chão, cauda enrolada, patas à frente
    elipse(5, 8, 2.8, 2.3, b); ret(3, 7, 3, 4, a); ret(5, 10, 3, 3, b); ret(0, 9, 4, 2, a); p(0, 9, 'o'); p(1, 11, c); p(4, 8, 'y'); for (const x of [3, 6]) { ret(x, 5, 2, 1, b); p(x + (x > 4 ? 1 : 0), 4, c); }
  }
};
peca('lobo_sentado', 'Porteira', 6, d => lobo(['k1', 'k2', 'k3'])(d, true));
peca('lobo_deitado', 'Porteira', 7, d => lobo(['k1', 'k2', 'k3'])(d, false));
peca('branco_deitado', 'Porteira', 8, d => lobo(['i', 'I', 'K'])(d, false));

// ---------- a porteira ----------
/** Dois postes, a travessa e as duas folhas. A velha tem poste torto, tábua faltando e remendo; a nova é outra igual, feita à mão. */
const porteira = (nome, n, nova, aberta) => folha.peca(nome, 'Porteira', [n * 64, 16, 64, 48], ({ p, ret, linha }) => {
  const [a, b, c] = nova ? ['a', 't', 'b'] : ['m', 'b', 'B'];
  const tabua = (x0, x1, y0, y1) => { for (let x = x0; x <= x1; x++) { const y = Math.round(y0 + (y1 - y0) * (x - x0) / Math.max(1, x1 - x0)); p(x, y - 1, 'o'); p(x, y, a); p(x, y + 1, b); p(x, y + 2, c); p(x, y + 3, 'o'); } };
  if (!aberta) for (const lado of [0, 1]) { // folhas fechadas
    const x0 = lado ? 33 : 15, x1 = lado ? 48 : 30, cai = nova ? 0 : lado ? 2 : 3;
    linha(lado ? x1 - 1 : x0 + 1, 44, lado ? x0 + 1 : x1 - 2, 27 + cai, [b, c]);
    [26, 32, 38, 43].forEach((y, i) => { if (!nova && lado && i === 1) return; tabua(x0, x1, lado ? y + cai : y, lado ? y : y + cai); });
    const e = lado ? 33 : 28; ret(e - 1, 24 + cai, 5, 23 - cai, 'o'); ret(e, 25 + cai, 1, 21 - cai, a); ret(e + 1, 25 + cai, 2, 21 - cai, b);
    if (!nova && !lado) { ret(18, 38, 7, 5, 'o'); ret(19, 39, 5, 3, 'z2'); ret(19, 39, 5, 1, 'z1'); }
  } else for (const x of [15, 44]) { // abertas, vistas quase de perfil
    ret(x, 25, 5, 22, 'o'); ret(x + 1, 26, 1, 20, a); ret(x + 2, 26, 1, 20, b); ret(x + 3, 26, 1, 20, c); for (const y of [30, 36, 42]) ret(x + 1, y, 3, 1, 'o');
  }
  // postes: na velha, um deles já inclinou
  for (const [x, torto] of [[5, 0], [52, nova ? 0 : 3]]) for (let y = 6; y < 47; y++) { const k = x + Math.round(torto * (46 - y) / 40); ret(k - 1, y, 9, 1, 'o'); p(k, y, a); ret(k + 1, y, 3, 1, b); ret(k + 4, y, 2, 1, c); p(k + 6, y, 'B'); if (y % 9 === 4) ret(k + 1, y, 2, 1, c); }
  for (let x = 1; x < 63; x++) { const y = (nova ? 3 : Math.round(3 + (x - 1) * 0.05)) + (Math.abs(x - 32) > 27 ? 1 : 0); p(x, y - 1, 'o'); p(x, y, a); ret(x, y + 1, 1, 2, b); ret(x, y + 3, 1, 2, c); p(x, y + 5, 'o'); }
  if (nova) { for (const y of [28, 40]) for (const x of [11, 47]) { ret(x, y - 1, 6, 4, 'o'); ret(x + 1, y, 4, 2, 'q'); } for (const x of [8, 55]) { p(x, 5, 'L'); p(x, 6, 'G'); } } // dobradiça de couro e cravo de ferro
  else { linha(53, 9, 59, 13, ['S']); linha(53, 12, 60, 9, ['S']); } // amarrada com corda
  ret(2, 46, 13, 1, 'F'); ret(50, 46, 12, 1, 'F');
});
porteira('porteira_velha', 0, false, false); porteira('porteira_velha_aberta', 1, false, true);
porteira('porteira_nova', 2, true, false); porteira('porteira_nova_aberta', 3, true, true);

// ---------- a cerca, que emenda com a vizinha dos dois lados, e as presas ----------
const cerca = (nome, x0, desenhar) => folha.peca(nome, 'Porteira', [x0, 64, 16, 16], desenhar, false);
cerca('cerca', 0, ({ p, ret }) => {
  for (const [y0, cai] of [[5, 1], [10, -1]]) for (let x = 0; x < 16; x++) { const y = y0 + (x > 7 ? cai : 0) * (x < 12 ? 1 : 0); p(x, y - 1, 'o'); p(x, y, 'm'); p(x, y + 1, 'M'); p(x, y + 2, 'o'); }
  ret(5, 1, 5, 15, 'o'); ret(6, 2, 1, 13, 'm'); ret(7, 3, 2, 12, 'M'); p(8, 2, null); p(9, 1, null); p(8, 1, null); ret(4, 14, 7, 1, 'F');
});
cerca('cerca_aroeira', 16, ({ p, ret }) => {
  for (const y of [5, 10]) { ret(0, y - 1, 16, 4, 'o'); ret(0, y, 16, 1, 'q1'); ret(0, y + 1, 16, 1, 'q2'); }
  ret(4, 0, 7, 16, 'o'); ret(5, 1, 1, 14, 'q1'); ret(6, 1, 2, 14, 'q2'); ret(8, 1, 2, 14, 'q3'); ret(5, 1, 5, 1, 'c'); p(7, 6, 'L'); p(7, 11, 'L'); ret(3, 15, 9, 1, 'F');
});
folha.peca('presas', 'Porteira', [32, 64, 32, 16], ({ p, ret }) => {
  for (let x = 1; x < 31; x++) p(x, 1 + Math.round(Math.sin(x / 31 * Math.PI) * 3), 'S');
  for (const x of [5, 10, 15, 20, 25]) { const y = 2 + Math.round(Math.sin(x / 31 * Math.PI) * 3); ret(x, y, 2, 2, 'w'); p(x, y + 2, 's'); p(x + 1, y + 2, 'w'); p(x + 1, y + 3, 's'); }
});

export default folha;
