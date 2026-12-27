// Marcas que a história deixa nos vilarejos e nas regiões, 256×176. Em cima, peças de 16×16 que cada pessoa vê conforme o próprio progresso.
// No meio, a porteira de Gaspar, em quadros de 64×48; embaixo, a cerca, as presas, a tropa do Pouso Seco as escoras da Grota os lampiões dos Picos a passarela do Brejo as tendas dos goblins e as galerias das Minas.
import { criarFolha, azar } from './folha.mjs';

const folha = criarFolha(256, 176, { z1: '#8fb3bd', z2: '#6d929f', q1: '#b56a4a', q2: '#8c4a38', q3: '#5f302b', k1: '#8d8798', k2: '#6b6478', k3: '#4c4658', p5: '#b7b0bf', p6: '#978fa1', p7: '#736b80', p8: '#544c62', br: '#241a2c', j1: '#ffe9a0', j2: '#ffb03c', e0: '#e8794a', e1: '#b8483a', e2: '#87303a', e3: '#591f33', a1: '#6fa7a0', a2: '#5b8f90', a3: '#4b7880' });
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
// ---------- Pouso Seco: a lata do recado e a tropa ----------
const lata = ({ ret, p }) => {
  ret(3, 10, 10, 2, 't'); ret(3, 10, 10, 1, 'a'); ret(4, 12, 2, 3, 'b'); ret(10, 12, 2, 3, 'B'); // banquinho
  ret(5, 5, 6, 5, 'g'); ret(5, 5, 2, 5, 'L'); ret(9, 5, 2, 5, 'G'); ret(5, 7, 6, 1, 'l');
};
peca('lata', 'Pouso Seco', 9, d => { lata(d); d.ret(5, 4, 6, 1, 'l'); d.ret(7, 6, 3, 2, 's'); d.ret(6, 3, 4, 1, 'w'); d.p(10, 2, 'w'); });
peca('lata_flor', 'Pouso Seco', 10, d => { lata(d); for (const [x, y, h] of [[6, 2, 3], [8, 1, 4], [10, 2, 3]]) d.ret(x, y, 1, h, 'f'); for (const [x, y, c] of [[5, 1, 'X'], [7, 0, 'x'], [10, 1, 'X']]) { d.ret(x, y, 2, 2, c); d.p(x + 1, y + 1, 'y'); } d.p(5, 4, 'f'); d.p(11, 4, 'F'); });

const larga = (nome, x0, desenhar) => folha.peca(nome, 'Pouso Seco', [x0, 64, 32, 32], desenhar);
const roda = ({ elipse, p }, cx, cy) => { elipse(cx, cy, 5, 5, 'o'); elipse(cx, cy, 4, 4, 'b'); elipse(cx, cy, 2.8, 2.8, 'o'); for (let k = -3; k <= 3; k++) { p(cx + k, cy, 't'); p(cx, cy + k, 't'); } elipse(cx, cy, 1, 1, 'G'); };
const leito = d => { const { ret, linha } = d; ret(3, 18, 24, 6, 'o'); ret(4, 18, 22, 5, 't'); ret(4, 18, 22, 1, 'a'); ret(4, 21, 22, 1, 'B'); for (const x of [9, 15, 21]) ret(x, 18, 1, 5, 'B'); linha(27, 22, 31, 26, ['b']); roda(d, 9, 25); roda(d, 22, 25); };
larga('carroca', 64, d => { const { ret, elipse } = d; // aberta, com sacos e um barril
  elipse(9, 15, 4, 4, 's'); elipse(8, 14, 2, 2, 'w'); elipse(16, 14, 4, 5, 'S'); elipse(15, 13, 2, 3, 's'); ret(20, 9, 6, 9, 't'); ret(20, 9, 1, 9, 'a'); ret(24, 9, 2, 9, 'B'); ret(20, 11, 6, 1, 'G'); ret(20, 15, 6, 1, 'G'); leito(d); });
larga('carroca_lona', 96, d => { const { p } = d; // coberta, com um remendo na lona
  for (let x = 3; x < 28; x++) { const topo = Math.round(4 + ((x - 15) / 12.5) ** 4 * 5); for (let y = topo; y < 18; y++) p(x, y, x % 6 === 3 ? 'S' : y - topo < 3 ? 'w' : x > 21 || y > 15 ? 'S' : 's'); }
  d.ret(17, 9, 5, 5, 'u'); d.ret(17, 9, 5, 1, 'U'); for (const [x, y] of [[16, 9], [22, 12], [18, 14]]) p(x, y, 'B');
  d.elipse(27, 12, 1.5, 4, 'br'); leito(d); });
larga('mula', 128, d => { const { p, ret, elipse, linha } = d;
  for (const [x, c] of [[8, 'B'], [11, 'b'], [20, 'B'], [23, 'b']]) { ret(x, 20, 2, 9, c); ret(x, 28, 2, 2, 'o'); }
  elipse(16, 17, 9, 5, 'b'); elipse(15, 15, 8, 2.5, 't'); elipse(17, 20, 6, 1.6, 'B'); linha(25, 15, 27, 23, ['B']); ret(26, 22, 2, 3, 'o');
  linha(9, 16, 5, 9, ['t', 't', 'b', 'b', 'b']); elipse(5, 9, 3, 3, 't'); ret(1, 10, 4, 4, 't'); ret(0, 12, 3, 3, 's'); p(0, 13, 'o'); p(4, 9, 'o'); // pescoço, cabeça baixa e focinho claro
  for (const x of [5, 8]) { ret(x, 2, 2, 5, 'b'); p(x, 3, 'q'); } linha(9, 7, 12, 13, ['B', 'B']);
  ret(12, 11, 9, 7, 'r'); ret(12, 11, 9, 1, 'c'); ret(12, 17, 9, 1, 'R'); ret(14, 12, 1, 5, 'y'); ret(18, 12, 1, 5, 'y'); // manta
  ret(10, 9, 4, 5, 's'); ret(10, 13, 4, 1, 'S'); ret(19, 9, 4, 5, 's'); ret(19, 13, 4, 1, 'S'); });

// ---------- Grota da Bruma: pórticos de pau-brasa que os tropeiros ergueram, cada um torto de um jeito ----------
peca('raiz_brasa', 'Grota da Bruma', 11, ({ linha, p }) => {
  linha(1, 12, 6, 9, ['e2', 'e3']); linha(6, 9, 10, 10, ['e1', 'e3']); linha(10, 10, 14, 6, ['e2']); linha(6, 9, 8, 4, ['e2']); linha(9, 10, 11, 14, ['e3']); p(8, 4, 'e0'); p(14, 6, 'e0');
});
/** Dois esteios e uma viga, amarrados com corda. `cai` é quanto a viga desceu do lado direito. */
const portico = ({ p, ret, linha }, cai) => {
  for (const [x, dx] of [[4, 1], [24, -1]]) for (let y = 7; y < 31; y++) { const k = x + Math.round(dx * (31 - y) / 12); for (let i = 0; i < 4; i++) p(k + i, y, ['e1', 'e1', 'e2', 'e3'][i]); if (y % 6 === 1) p(k + 1, y, 'e2'); }
  for (let x = 1; x < 31; x++) { const y = 5 + Math.round(cai * x / 30); p(x, y, 'e0'); p(x, y + 1, 'e1'); p(x, y + 2, 'e1'); p(x, y + 3, 'e2'); p(x, y + 4, 'e3'); if (x % 7 === 3) p(x, y + 2, 'e2'); }
  linha(9, 18, 14, 11, ['e2', 'e3']); // mão-francesa, só de um lado
  for (const [x, y] of [[5, 5], [23, 5 + cai]]) { ret(x, y, 1, 5, 'S'); ret(x + 2, y, 1, 5, 's'); }
  ret(2, 29, 7, 2, 'p7'); ret(3, 28, 4, 1, 'p6'); ret(22, 29, 8, 2, 'p7'); ret(24, 28, 4, 1, 'p6');
};
larga('escora', 160, d => { portico(d, 2); d.ret(12, 1, 8, 5, 'p6'); d.ret(12, 1, 7, 2, 'p5'); d.ret(18, 3, 2, 3, 'p7'); }); // ainda segura uma pedra
larga('escora_brotada', 192, d => {
  portico(d, 1); const { linha, p, ret } = d;
  linha(4, 28, 0, 30, ['e2']); linha(8, 29, 13, 30, ['e2']); linha(24, 29, 18, 30, ['e2']); linha(28, 28, 31, 30, ['e3']);
  for (const [x, y] of [[8, 4], [16, 4], [26, 5]]) { linha(x, y, x + 1, y - 3, ['e2']); ret(x - 2, y - 3, 3, 2, 'f'); ret(x + 1, y - 4, 3, 2, 'j'); p(x, y - 3, 'j'); }
  for (const [x, y] of [[6, 13], [6, 19], [7, 25], [25, 12], [26, 18], [25, 24], [13, 8], [20, 8]]) { p(x, y, 'j2'); p(x, y + 1, 'e0'); } // brasa por dentro
});

// ---------- Picos do Inverno: a manta e os lampiões, retos e iguais, que ninguém voltou para acender ----------
peca('manta', 'Picos do Inverno', 12, ({ txt }) => txt(1, 6, `
  .rrrryrrrrr...
  rcrrryrrrrrR..
  rrrrryrrrrrRRw
  rrrrryrrrrrRRS
  RRRRRYRRRRRRRw
  .wSwSwSwSwSwS.`));
folha.peca('lampiao_apagado', 'Picos do Inverno', [224, 64, 16, 32], ({ p, ret }) => {
  ret(7, 13, 3, 16, 'k2'); ret(7, 13, 1, 16, 'k1'); ret(9, 13, 1, 16, 'k3'); ret(6, 20, 5, 1, 'k1'); // poste de ferro, no prumo
  ret(5, 28, 7, 3, 'k2'); ret(5, 28, 7, 1, 'k1'); ret(4, 30, 9, 1, 'I'); ret(5, 29, 2, 1, 'i');
  ret(4, 4, 9, 9, 'k2'); ret(5, 5, 7, 7, 'br'); ret(8, 5, 1, 7, 'k3'); ret(5, 5, 1, 7, 'K'); ret(6, 5, 1, 3, 'I'); p(11, 11, 'K'); p(10, 11, 'K'); // vidro escuro, com geada
  ret(3, 3, 11, 2, 'k1'); ret(4, 1, 9, 2, 'i'); ret(5, 0, 6, 1, 'i'); ret(3, 3, 5, 1, 'I'); // neve no chapéu
  for (const [x, l] of [[4, 3], [6, 2], [10, 4], [12, 2]]) ret(x, 13, 1, l, 'I');
});

// ---------- Brejo Sussurrante: a passarela que afundou. As tábuas são tortas, cada uma de um tamanho ----------
const tabua = (nome, col, f) => folha.peca(nome, 'Brejo Sussurrante', [col * 16, 96, 16, 16], f, false);
const pranchas = ({ ret, p }, quais, cores = ['a', 't', 'b', 'B'], y0 = 0) => {
  for (const i of quais) { const x = i * 4, cima = 2 + Math.round(azar(i, 1, 9) * 2) + y0, baixo = 13 - Math.round(azar(i, 2, 9) * 2) + y0;
    if (cores[0] === 'a') ret(x, cima - 1, 4, baixo - cima + 3, 'o');
    ret(x, cima, 3, baixo - cima + 1, cores[1 + (i % 2)]); ret(x, cima, 3, 1, cores[0]); ret(x + 3, cima, 1, baixo - cima + 1, cores[3]); p(x + 1, cima + 2, cores[3]); p(x + 1, baixo - 1, cores[3]); }
};
tabua('passarela', 0, d => { pranchas(d, [0, 1, 2, 3]); d.p(6, 8, 'j'); d.p(5, 9, 'J'); });
tabua('passarela_partida', 1, d => { pranchas(d, [2, 3], ['a1', 'a2', 'a2', 'a3'], 1); pranchas(d, [0]); d.ret(4, 4, 3, 6, 'o'); d.ret(4, 5, 2, 4, 't'); d.p(6, 6, 't'); d.ret(8, 3, 6, 1, 'i'); });
tabua('passarela_afundada', 2, d => { pranchas(d, [0, 1, 3], ['a1', 'a2', 'a3', 'a3'], 1); d.ret(2, 7, 4, 1, 'a1'); });
tabua('passarela_estacas', 3, ({ ret, p }) => { for (const [x, y, h] of [[3, 2, 5], [10, 7, 6]]) { ret(x - 1, y - 1, 5, h + 2, 'o'); ret(x, y, 1, h, 't'); ret(x + 1, y, 2, h, 'b'); ret(x, y, 3, 1, 'a'); ret(x - 2, y + h, 7, 1, 'a1'); p(x + 1, y + 2, 'j'); } });
tabua('passarela_flores', 4, d => { pranchas(d, [0, 1, 2, 3]); d.linha(4, 11, 11, 6, ['f', 'F']); d.linha(5, 12, 11, 9, ['F']); for (const [x, y, c] of [[10, 4, 'w'], [12, 6, 'x'], [10, 7, 'w'], [12, 9, 'w'], [8, 5, 'x']]) { d.ret(x, y, 2, 2, c); d.p(x + 1, y + 1, 'y'); } d.ret(5, 10, 2, 2, 'r'); });

// ---------- Acampamento Goblin: nada aqui é igual a nada ----------
const goblin = (nome, col, f) => folha.peca(nome, 'Acampamento Goblin', [col * 16, 96, 16, 16], f);
const fogo = ({ ret, p, linha }, alto) => {
  linha(2, 14, 12, 11, ['t', 'B']); linha(3, 11, 13, 14, ['b', 'B']); for (const [x, y] of [[1, 13], [6, 14], [12, 13]]) ret(x, y, 3, 2, 'g');
  for (let y = alto ? 1 : 3; y < 13; y++) { const l = Math.round((y - (alto ? 0 : 2)) * (alto ? 0.42 : 0.5)), dx = Math.round(Math.sin(y * 0.9 + (alto ? 2 : 0))); ret(7 - l + dx, y, l * 2 + 1, 1, y < 5 ? 'e0' : 'n'); if (l > 1) ret(8 - l + dx, y, l * 2 - 1, 1, 'j2'); if (l > 2) ret(9 - l, y, l * 2 - 3, 1, 'j1'); }
};
goblin('fogueira_goblin', 5, d => fogo(d, false)); goblin('fogueira_goblin_alta', 6, d => fogo(d, true));
goblin('picareta', 7, ({ ret, linha, p }) => { linha(4, 13, 11, 4, ['t', 'b']); linha(5, 13, 12, 4, ['B']); linha(5, 2, 10, 3, ['L']); linha(10, 3, 14, 8, ['L']); linha(5, 3, 10, 4, ['g']); linha(9, 4, 13, 8, ['G']); ret(2, 13, 6, 2, 'b'); ret(3, 13, 4, 1, 't'); p(12, 11, 'r'); p(12, 12, 'R'); p(11, 10, 'r'); });
goblin('tralha_goblin', 8, ({ ret, elipse, p }) => { ret(1, 9, 6, 5, 'z2'); ret(1, 9, 6, 1, 'z1'); ret(2, 8, 4, 1, 'z1'); elipse(10, 11, 4, 3, 'S'); elipse(9, 10, 2, 1.5, 's'); ret(8, 5, 2, 4, 'w'); ret(7, 4, 1, 2, 'w'); ret(10, 4, 1, 2, 'w'); p(3, 11, 'o'); });
const tenda = (nome, col, f) => folha.peca(nome, 'Acampamento Goblin', [col * 32, 112, 32, 32], f);
const boca = ({ ret, p }, cx, topo, base, l) => { for (let y = topo; y <= base; y++) { const k = Math.round((y - topo) / (base - topo) * l); ret(cx - k, y, k * 2 + 1, 1, 'br'); } };
tenda('tenda_couro', 0, d => { const { p, linha } = d; // couros costurados, um de cada bicho
  for (let y = 6; y < 30; y++) { const k = Math.round((y - 5) * 0.55); for (let x = 15 - k; x <= 17 + k; x++) { const m = azar(Math.floor((x + y * 0.4) / 7), y >> 3, 5); p(x, y, m > 0.7 ? 'w' : m > 0.4 ? 't' : m > 0.2 ? 'b' : 'B'); if (y % 8 === 0 && x % 2) p(x, y, 'o'); } }
  boca(d, 18, 17, 29, 4); linha(14, 6, 11, 0, ['t', 'b']); linha(17, 6, 21, 1, ['b', 'B']); linha(16, 6, 16, 1, ['t']); });
tenda('tenda_lona', 1, d => { const { p, ret, linha } = d; // a lona de alguma carroça, com remendo de outra
  for (let x = 1; x < 31; x++) { const y0 = Math.round(9 + Math.abs(x - 11) * 0.42 + Math.sin(x) * 0.6); for (let y = y0; y < 29; y++) p(x, y, y - y0 < 2 ? 'w' : (x + (y >> 2)) % 7 === 0 ? 'S' : x > 21 ? 'S' : 's'); }
  ret(3, 19, 6, 6, 'v'); ret(3, 19, 6, 1, 'X'); ret(23, 18, 5, 5, 'r'); ret(23, 18, 5, 1, 'c'); for (const [x, y] of [[2, 19], [9, 22], [22, 19], [28, 21]]) p(x, y, 'B');
  boca(d, 15, 16, 28, 4); ret(11, 3, 1, 7, 't'); ret(12, 3, 1, 7, 'B'); linha(12, 3, 18, 5, ['e1', 'e2']); linha(12, 5, 17, 6, ['e2']); });
tenda('tenda_barco', 2, d => { const { p, ret } = d; // meio barco virado, longe de qualquer água
  for (let x = 1; x < 31; x++) { const y0 = Math.round(6 + ((x - 16) / 15) ** 2 * 12); for (let y = y0; y < 27; y++) p(x, y, y === y0 ? 'a' : (y - y0) % 5 === 4 ? 'B' : (y - y0) < 9 ? 't' : 'b'); }
  ret(15, 4, 3, 5, 'B'); ret(15, 4, 1, 5, 'b'); ret(4, 17, 24, 2, 'U'); ret(4, 17, 24, 1, 'u'); boca(d, 11, 15, 28, 5); for (const x of [3, 21, 27]) { ret(x, 26, 3, 4, 'g'); ret(x, 26, 3, 1, 'L'); } });
tenda('tenda_ossos', 3, d => { const { p, ret, linha } = d; // costelas de um bicho grande, com pele por cima
  for (let x = 3; x < 29; x++) { const y0 = Math.round(8 + ((x - 16) / 13) ** 2 * 11); for (let y = y0; y < 29; y++) p(x, y, y - y0 < 2 ? 'q' : azar(x >> 2, y >> 2, 7) > 0.6 ? 'q2' : 'q3'); }
  boca(d, 16, 14, 29, 6); for (const [x, y] of [[4, 17], [9, 10], [23, 10], [28, 17]]) { const s = x < 16 ? 1 : -1; for (let k = 0; k < 14 && y + k < 30; k++) { const q = x - s * Math.round(Math.sin(k / 13 * Math.PI) * 2); ret(q, y + k, 2, 1, 'w'); p(q + 1, y + k, 'S'); } linha(x, y, x + s * 3, y - 3, ['w']); }
  ret(13, 3, 7, 5, 'w'); ret(14, 8, 5, 2, 's'); p(14, 5, 'o'); p(15, 5, 'o'); p(18, 5, 'o'); p(17, 5, 'o'); ret(16, 7, 1, 1, 'o'); });
tenda('tenda_galhos', 4, d => { const { p, linha, tufo, ret } = d; // meia-água de galho e folha de pau-brasa
  for (let x = 2; x < 30; x++) { const y0 = Math.round(22 - x * 0.55); for (let y = y0; y < Math.min(29, y0 + 13 + (x >> 2)); y++) p(x, y, azar(x >> 1, y >> 1, 3) > 0.7 ? 'e0' : azar(x >> 1, y >> 1, 3) > 0.35 ? 'e1' : 'e2'); }
  for (const [x, y, r] of [[8, 19, 4], [16, 14, 5], [25, 9, 4]]) tufo(x, y, r, ['j2', 'e0', 'e1', 'e2']);
  boca(d, 21, 18, 29, 5); ret(28, 6, 2, 24, 'b'); ret(28, 6, 1, 24, 't'); linha(29, 7, 31, 3, ['t']); linha(13, 29, 15, 20, ['t', 'B']); });

// ---------- Minas Altas: a galeria do golem, sempre a mesma, e as dos goblins, nunca a mesma ----------
folha.peca('blocos', 'Minas Altas', [144, 96, 16, 16], ({ ret }) => { for (const [x, y] of [[2, 9], [8, 9], [5, 4]]) { ret(x, y, 6, 5, 'k3'); ret(x, y, 5, 4, 'k2'); ret(x, y, 5, 1, 'k1'); } });
folha.peca('golem_parado', 'Minas Altas', [160, 96, 16, 16], ({ ret, elipse, p }) => {
  elipse(8, 10, 5, 4, 'p7'); ret(4, 7, 8, 2, 'p6'); ret(1, 10, 3, 5, 'p7'); ret(1, 10, 2, 1, 'p5'); ret(12, 11, 3, 4, 'p8'); ret(5, 3, 6, 5, 'p6'); ret(5, 3, 6, 1, 'p5'); ret(6, 5, 2, 1, 'p8'); ret(9, 5, 1, 1, 'p8'); // sentado, de olhos fechados
  ret(3, 13, 4, 2, 'p6'); ret(9, 13, 4, 2, 'p7'); ret(6, 2, 4, 1, 'f'); p(5, 3, 'f'); p(8, 1, 'x'); p(12, 10, 'f'); p(7, 10, 'k3'); p(8, 9, 'k3'); p(8, 11, 'k3'); });
const galeriaGrande = (nome, x, y, f) => folha.peca(nome, 'Minas Altas', [x, y, 32, 32], f);
galeriaGrande('galeria_reta', 160, 112, ({ ret, p }) => { // pedra cortada, no esquadro
  ret(3, 6, 26, 26, 'k3'); ret(3, 6, 26, 6, 'k2'); ret(3, 6, 26, 1, 'k1'); for (const x of [9, 15, 21]) ret(x, 7, 1, 5, 'k3');
  for (const x of [3, 24]) for (let y = 12; y < 32; y += 5) { ret(x, y, 5, 4, 'k2'); ret(x, y, 5, 1, 'k1'); }
  ret(8, 12, 16, 20, 'br'); ret(8, 12, 16, 1, 'o'); for (const x of [12, 19]) ret(x, 22, 1, 10, 'k3'); for (const y of [24, 27, 30]) ret(11, y, 10, 1, 'k3'); // trilho reto, para dentro
  p(15, 9, 'x'); p(16, 9, 'x'); });
const buraco = ({ p }, cx, topo, l) => { for (let y = topo; y < 32; y++) { const k = Math.min(l, Math.round(Math.sqrt((y - topo) / 14) * l)) + Math.round(azar(y >> 1, cx) * 1.6 - 0.8); for (let x = cx - k - 2; x <= cx + k + 2; x++) p(x, y, x < cx - k ? 'p6' : x > cx + k ? 'p8' : 'br'); } };
const torta = d => { const { linha, ret, p } = d; buraco(d, 16, 11, 8); for (const i of [0, 1, 2]) { linha(7 + i, 31, 9 + i, 13, [['t', 'b', 'B'][i]]); linha(23 + i, 31, 21 + i, 15, [['m', 'm', 'M'][i]]); linha(5, 10 + i, 27, 13 + i, [['a', 't', 'B'][i]]); }
  linha(3, 9, 12, 7, ['e1']); linha(3, 10, 12, 8, ['e2']); p(10, 11, 'L'); p(23, 13, 'L'); ret(24, 17, 4, 5, 'r'); ret(24, 17, 4, 1, 'c'); };
const remendada = d => { const { linha, ret, p } = d; buraco(d, 15, 9, 9); ret(5, 8, 21, 4, 'z2'); ret(5, 8, 21, 1, 'z1'); ret(13, 8, 1, 4, 'U'); for (const x of [6, 24]) p(x, 10, 'o'); // uma porta velha no lugar da viga
  for (const i of [0, 1, 2]) { linha(6 + i, 31, 5 + i, 12, [['w', 's', 'S'][i]]); linha(24 + i, 31, 23 + i, 12, [['e1', 'e1', 'e3'][i]]); } linha(8, 20, 14, 12, ['t', 'B']); ret(16, 12, 6, 7, 'v'); ret(16, 12, 6, 1, 'X'); ret(17, 19, 2, 2, 'v'); };
/** Metade do aço que alguém esqueceu, e uma lamparina de cada lado que coube. */
const acesa = (d, x) => { d.ret(15, 13, 2, 18, 'G'); d.ret(15, 13, 1, 18, 'L'); d.ret(12, 12, 8, 2, 'g'); d.ret(x - 1, 20, 5, 1, 'c'); d.ret(x, 21, 3, 5, 'j2'); d.ret(x + 1, 22, 1, 3, 'j1'); d.ret(x - 1, 26, 5, 1, 'q'); };
galeriaGrande('galeria_torta', 192, 112, torta); galeriaGrande('galeria_remendada', 224, 112, remendada);
galeriaGrande('galeria_torta_acesa', 0, 144, d => { torta(d); acesa(d, 11); }); galeriaGrande('galeria_remendada_acesa', 32, 144, d => { remendada(d); acesa(d, 19); });

// ---------- Prado das Ervas ----------
folha.peca('arado', 'Prado das Ervas', [176, 96, 16, 16], ({ linha, ret, p }) => { // de ferro enferrujado, com o cabo ainda de pé
  linha(1, 3, 6, 10, ['t', 'B']); linha(3, 2, 8, 9, ['b', 'B']); linha(4, 9, 14, 7, ['t']); linha(4, 10, 14, 8, ['B']);
  ret(6, 10, 5, 2, 'G'); ret(6, 10, 4, 1, 'L'); ret(8, 12, 4, 2, 'g'); p(10, 13, 'G'); p(7, 11, 'e1'); p(9, 12, 'e1'); p(8, 10, 'e1'); ret(12, 9, 3, 3, 'g'); p(13, 10, 'o'); p(5, 13, 'f'); p(4, 14, 'f'); p(13, 13, 'f'); });
folha.peca('trigo', 'Prado das Ervas', [192, 96, 16, 16], ({ ret, p }) => { // espigas altas e cheias, sem verde: não se confunde com a erva-do-sol, que se colhe
  for (const [x, y] of [[1, 4], [4, 2], [7, 3], [10, 1], [13, 4]]) { ret(x, y + 5, 2, 10 - y, 'j3'); ret(x, y + 5, 1, 10 - y, 'j2'); ret(x, y, 2, 6, 'j2'); p(x, y, 'j1'); p(x, y + 2, 'j1'); p(x, y + 4, 'j1'); p(x + 1, y + 1, 'j3'); p(x + 1, y + 3, 'j3'); p(x + 1, y + 5, 'j3'); }
  for (const x of [3, 6, 9, 12]) ret(x, 10, 1, 5, 't'); });

export default folha;
