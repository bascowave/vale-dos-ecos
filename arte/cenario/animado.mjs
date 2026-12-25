// Quadros do cenário que se mexe. Folha de 192×128: uma peça por linha, seis quadros em cada, em ciclo.
// Tudo parte do desenho parado, em cenario.mjs e natureza.mjs: mudou lá, basta exportar esta folha de novo.
import { TINTA, criarFolha } from './folha.mjs';
import cenario from './cenario.mjs';
import natureza from './natureza.mjs';

export const QUADROS = 6;
/** Pixels de uma peça pronta: [x, y, cor], a partir do canto dela. */
const pronta = (f, nome) => { const { x: X, y: Y, l, a } = f.pecas[nome]; return f.pixels().filter(([x, y]) => x >= X && x < X + l && y >= Y && y < Y + a).map(([x, y, c]) => [x - X, y - Y, c]); };
const semTinta = l => l.filter(([, , c]) => c !== TINTA);
const TOCHA = semTinta(pronta(cenario, 'tocha')), PANO = semTinta(pronta(cenario, 'estandarte')), CRISTAIS = pronta(natureza, 'cristais_estelita');

const cores = Object.fromEntries([...TOCHA, ...PANO, ...CRISTAIS].map(([, , c]) => [c, c]));
const folha = criarFolha(192, 32 * 4, cores);
const giro = (n, fase = 0) => Math.sin((n / QUADROS + fase) * Math.PI * 2);
const quadros = (nome, regiao, linha, l, desenhar, contorno) => { for (let n = 0; n < QUADROS; n++) folha.peca(`${nome}_${n}`, regiao, [n * l, linha * 32, l, 32], f => desenhar(f, n), contorno); };

// ---------- tocha: a chama estica, encolhe e pende; uma fagulha sobe ----------
quadros('tocha', 'Minas Altas', 0, 16, ({ p, tem }, n) => {
  const pe = 10, chama = new Map(TOCHA.filter(([, y]) => y <= pe).map(([x, y, c]) => [`${x},${y}`, c]));
  for (const [x, y, c] of TOCHA) if (y > pe) p(x, y, c);
  const estica = 1 + giro(n, 0.1) * 0.13;
  for (let y = 1; y <= pe; y++) {
    const de = Math.round(pe - (pe - y) / estica), alto = (pe - y) / 9, dx = Math.round((giro(n) * 0.7 + Math.sin(n / QUADROS * Math.PI * 4 + y * 0.8) * 0.75) * alto * 1.5);
    for (let x = 0; x < 16; x++) { const c = chama.get(`${x},${de}`); if (c) p(Math.min(14, Math.max(1, x + dx)), y, c); }
  }
  // fecha os furos que o balanço abre
  for (let y = 1; y <= pe; y++) for (let x = 2; x < 14; x++) if (!tem(x, y) && [[1, 0], [-1, 0], [0, 1], [0, -1]].filter(([a, b]) => tem(x + a, y + b)).length >= 3) p(x, y, 'r');
  // o miolo claro pulsa
  if (n % 3 === 1) { p(7, 7, 'w'); p(8, 7, 'w'); } if (n % 3 === 2) p(7, 6, 'h');
  if (n === 2 || n === 3) p(12, n === 2 ? 3 : 1, 'n');
});

// ---------- estandarte: a onda desce pelo pano, preso na travessa ----------
quadros('estandarte', 'Ruínas de Cinza', 1, 16, ({ p }, n) => {
  const pano = ([x, y]) => y >= 5 && y <= 19 && x >= 3 && x <= 12 , claro = '#7a5bb0', escuro = '#573f86';
  for (const q of PANO) if (!pano(q)) p(...q);
  const deslize = y => Math.round(Math.sin(n / QUADROS * Math.PI * 2 - (y - 5) * 0.34) * Math.min(1, (y - 5) / 9) * 1.45);
  for (const [x, y, c] of PANO.filter(pano)) {
    const dobra = Math.sin(x * 0.75 + y * 0.28 - n / QUADROS * Math.PI * 2);
    p(x + deslize(y), y, c === claro && dobra > 0.82 && y > 6 ? escuro : c);
  }
});

// ---------- juncos: cada haste balança no seu tempo ----------
quadros('juncos', 'Brejo Sussurrante', 2, 16, ({ p, ret }, n) => {
  const haste = (x, topo, cor, fase, forca, espiga) => {
    const em = y => x + Math.round(giro(n, fase) * forca * ((29 - y) / 24) ** 1.6);
    if (espiga) p(em(topo - 1), topo - 1, 'a');
    for (let y = topo; y < 30; y++) p(em(y), y, cor);
    if (espiga) for (let y = topo + 1; y < topo + 7; y++) { p(em(y), y, 't'); p(em(y) + 1, y, 'B'); }
  };
  for (const [x, topo, cor, fase] of [[3, 12, 'j', 0], [7, 5, 'j', 0.12], [12, 9, 'J', 0.24]]) haste(x, topo, cor, fase, 1.9, true);
  for (const [x, y, c, fase] of [[1, 23, 'j', 0.3], [5, 21, 'J', 0.05], [9, 20, 'j', 0.2], [10, 24, 'J', 0.4], [14, 22, 'j', 0.1]]) haste(x, y, c, fase, 3.2, false);
  ret(2, 26, 12, 3, 'J'); for (const x of [2, 4, 6, 8, 11, 13]) p(x, 26, 'j');
  ret(1, 29, 14, 1, 'j'); ret(3, 30, 10, 1, 'J');
});

// ---------- cristais: um brilho passa de um lado a outro e deixa uma estrela na ponta ----------
quadros('cristais_estelita', 'Minas Altas', 3, 32, ({ p }, n) => {
  const claro = { '#4f3f9c': '#7a66d8', '#7a66d8': '#a996f0', '#a996f0': '#dcd0ff', '#dcd0ff': '#fff6e0' };
  const tem = new Map(CRISTAIS.map(([x, y, c]) => [`${x},${y}`, c]));
  for (const [x, y, c] of CRISTAIS) { const d = x + y * 0.5 - (n * 7 + 3); p(x, y, n > 0 && Math.abs(d) <= 1.9 && claro[c] ? (Math.abs(d) <= 0.6 && claro[claro[c]] ? claro[claro[c]] : claro[c]) : c); }
  const estrela = [null, null, [8, 15, 1], [16, 8, 2], [16, 8, 1], [24, 13, 1]][n];
  if (estrela) { const [cx, cy, r] = estrela; for (let k = -r; k <= r; k++) for (const [x, y] of [[cx + k, cy], [cx, cy + k]]) if (tem.has(`${x},${y}`)) p(x, y, 'w'); }
}, false);

export default folha;
