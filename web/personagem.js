// Desenho dos personagens em camadas: corpo, traje, cabelo e barba. 16×18: as duas linhas de cima são folga para cabelos altos.
import { CAMPOS, OPCOES } from './aparencia.js';
import { icone, sprite, tela } from './pintura.js';

const TINTA = '#2a1b33', ALTO = 18;
// Cada desenho é meio corpo (8 colunas, espelhado) ou inteiro (16). A chave é a linha em que ele começa.
const CORPO = [`
.....ooo
....osss
...ossss
...ossss
...ossss
...osksS
...ossss
....osss
...occcc
..occccc
..oscccC
..osbbbb
....pppp
....ppo.
....oo..`, `
.....ooo
....osss
...ossss
...ossss
...ossss
...osksS
...ossss
....ossl
....occc
...occcc
...osccC
...osbbb
...opppp
....ppo.
....oo..`];
const TRAJES = [null, [11, `
......ww
......ww
......wW`], [14, `
...obbbb
...occcc
..occccc
..occccC`]];
const CABELOS = [null,
  [3, `
.....ooo
....ohhh
...ohHhh
...ohhhh
...oh...`],
  [3, `
.....ooo
....oHHH
...oHHHH
...oH.H.`],
  [1, `
....o..o
...oho.o
...ohhoh
...ohhhh
..ohhHhh
...ohhhh
...ohh.h`],
  [3, `
.....oooooo.....
....ohhhhhho....
...ohhHHhhhho...
...ohhhhhhhho...
...ohhhhh..ho...
...oh......ho...`],
  [3, `
.....ooo
....ohhh
...ohHHh
..ohhhhh
..ohhhhh
..ohh...
..ohh...
..ohh...
...oo...`],
  [3, `
.....ooo
....ohhh
...ohHhh
..ohhhhh
..ohh...
..ohh...
..oh....
..oh....
..ohh...
..oHh...
..ohh...
...oo...`],
  [3, `
.....oooooo.....
....ohhhhhho....
...ohhHHhhhho...
...ohhhhhhhhooo.
...ohhh...hhohho
...oh......hohho
............ohho
............oHho
.............oho
..............o.`],
  [0, `
......oo
.....ohh
.....ohH
.....ohh
....ohoo
...ohhhh
...ohHhh
...ohh..
...oh...`],
  [0, `
.....ooo
...oohhh
..ohhHhh
.ohHhhhH
.ohhhHhh
ohhHhhhh
ohhhhhHh
ohHhh...
ohhh....
.ohh....
..oo....`],
  [3, `
.....ooo
....ohhh
...ohhhH
...ohhhH
...ohh..
..ohh...
..oHh...
..ohh...
..oHh...
..ohh...
..oHh...
..oyy...
...oo...`],
  [0, `
.......o
......oh
......oh
......oh
......oH
......hh
......hH
.......h`],
  [1, `
.....ooo
...oohhh
..ohhHhh
..ohHhhH
.ohhhhHh
.ohHhhhh
.ohhhh.h
.ohHh...
.ohhh...
..ohH...
.ohhh...
..ohh...
...oo...`]];
const BARBAS = [null, [9, `
....d...
.....ddd`], [10, `
.....hhh`], [10, `
......h.
......hh`], [8, `
....h...
....h..h
....ohhh
.....ohh`]];
const ARMADURAS = { gibao_couro: ['#a8713f', '#7d4f2c'], cota_ferro: ['#a9b3bd', '#76818f'], cota_lua: ['#cfe6f2', '#8fb4d0'], manto_seda: ['#e9dcf0', '#b79cc8'], cota_estelar: ['#8f7be8', '#5b48b0'] };

const mistura = (a, b, f) => '#' + [1, 3, 5].map(i => Math.round(parseInt(a.slice(i, i + 2), 16) * (1 - f) + parseInt(b.slice(i, i + 2), 16) * f).toString(16).padStart(2, '0')).join('');
const claro = c => [1, 3, 5].reduce((s, i) => s + parseInt(c.slice(i, i + 2), 16), 0) > 330;
const camada = (g, [y, linhas], cores) => { const espelha = linhas.trim().split('\n')[0].length === 8; g.drawImage(sprite(linhas, cores, espelha), 0, y); };

const cache = new Map();
/** `passo`: 0 parado, 1 e 2 andando. O resultado é guardado: não desenhe por cima dele. */
export function pessoa(aparencia, armadura = '', passo = 0) {
  const k = `${aparencia}|${armadura}|${passo}`; let c = cache.get(k); if (c) return c;
  const a = Object.fromEntries(CAMPOS.map((n, i) => [n, aparencia[i] ?? 0])), cor = n => OPCOES[n][a[n]][1];
  const pele = cor('pele'), h = cor('corCabelo'), [r, R] = ARMADURAS[armadura] ?? [cor('corRoupa'), mistura(cor('corRoupa'), TINTA, 0.35)];
  const cores = { s: pele, S: mistura(pele, '#7a2f2a', 0.18), l: mistura(pele, '#c0304a', 0.55), k: TINTA, c: r, C: R, p: cor('corCalca'), h, H: claro(h) ? mistura(h, '#7a4a2c', 0.3) : mistura(h, '#ffe2c0', 0.22), d: mistura(pele, h, 0.4), W: '#cbb9a0' };
  c = tela(16, ALTO); const g = c.getContext('2d');
  camada(g, [3, CORPO[a.corpo]], cores);
  g.fillStyle = cor('olhos'); g.fillRect(5, 9, 1, 1); g.fillRect(10, 9, 1, 1); // a íris fica logo abaixo da pupila
  g.fillStyle = '#fff6e0'; g.fillRect(6, 9, 1, 1); g.fillRect(9, 9, 1, 1); // sem o branco, os olhos somem na pele escura
  if (passo) { g.clearRect(passo === 1 ? 4 : 8, 16, 4, 2); g.fillStyle = TINTA; g.fillRect(passo === 1 ? 4 : 9, 16, 3, 1); } // um pé por vez
  if (TRAJES[a.traje] && !ARMADURAS[armadura]) camada(g, TRAJES[a.traje], cores);
  if (BARBAS[a.barba]) camada(g, BARBAS[a.barba], cores);
  if (CABELOS[a.cabelo]) camada(g, CABELOS[a.cabelo], cores);
  if (cache.size > 1500) cache.delete(cache.keys().next().value);
  cache.set(k, c); return c;
}

/** Cabeça e ombros, para miniaturas ampliadas pelo CSS. `perto` mostra só o rosto. */
export function busto(aparencia, armadura, perto = false) {
  const l = perto ? 12 : 16, c = tela(l, l); c.getContext('2d').drawImage(pessoa(aparencia, armadura), perto ? -2 : 0, perto ? -2 : 0); return c;
}

/** Retrato de corpo inteiro com paisagem, em pixels de jogo: 48×44, ampliado pelo CSS. */
export function pintarRetrato(c, aparencia, equipado = {}, t = 0, andar = false) {
  c.width = 48; c.height = 44; const g = c.getContext('2d'), px = (x, y, l, a, cor) => { g.fillStyle = cor; g.fillRect(x, y, l, a); };
  ['#7fb4cf', '#93c2d3', '#aed2d6', '#cbe0d3'].forEach((cor, i) => px(0, i * 7, 48, 7, cor));
  for (let x = 0; x < 48; x++) { const m = Math.round(20 + Math.sin(x / 7) * 3 + Math.sin(x / 3 + 1)); px(x, m, 1, 20, '#7ba58c'); const n = Math.round(25 + Math.sin(x / 9 + 2) * 2); px(x, n, 1, 20, '#5f9159'); }
  px(0, 31, 48, 13, '#79ad52'); for (const [x, y] of [[4, 34], [11, 40], [38, 35], [43, 41], [31, 42], [7, 42]]) { px(x, y, 1, 2, '#5d9142'); px(x + 1, y + 1, 1, 1, '#a5cf6b'); }
  px(17, 38, 14, 3, '#5d9142'); px(19, 41, 10, 1, '#5d9142');
  const passo = andar ? 1 + (Math.floor(t / 150) % 2) : 0, sobe = andar ? passo - 1 : 0;
  g.drawImage(pessoa(aparencia, equipado.armadura, passo), 16, 22 - sobe);
  if (equipado.arma) g.drawImage(icone(equipado.arma), 27, 20 - sobe);
  return c;
}
