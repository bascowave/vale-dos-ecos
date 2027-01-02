// Toda a arte do jogo é desenhada aqui, por código: sprites em texto, chão por ruído.
// Cada letra de um sprite é uma cor da paleta; "." é transparente.

import { ITENS } from './itens.js';

const TINTA = '#2a1b33';
const BASE = { o: TINTA, k: '#1b1222', w: '#fff6e0', b: '#9a6238', B: '#6e4128', y: '#f2b63d', Y: '#b97a26', r: '#d9553f', R: '#a33a35' };

const tela = (l, a) => { const c = document.createElement('canvas'); c.width = l; c.height = a; return c; };
export function sprite(linhas, cores = {}, espelhar = false) {
  const p = { ...BASE, ...cores };
  const ls = linhas.trim().split('\n').map(l => l.trim()).map(l => (espelhar ? l + [...l].reverse().join('') : l));
  const c = tela(Math.max(...ls.map(l => l.length)), ls.length), g = c.getContext('2d');
  ls.forEach((l, y) => [...l].forEach((q, x) => { if (p[q]) { g.fillStyle = p[q]; g.fillRect(x, y, 1, 1); } }));
  return c;
}
const M = (l, c) => sprite(l, c, true);

// ---------- criaturas ---------- (os personagens ficam em personagem.js)
const GUARDIAO = `
.......o..o..o..o.......
......ofooaoofooao......
.....ofrwyYyyYywrfo.....
.....ooyyYYYYYYyyoo.....
......ooaAAAAAAaoo......
......oaAowaawoAao......
...ooooaAAAAAAAAaoooo...
..oyaaaoaafwwfaaoaaayo..
.oaaaaaaafwffwfaaaaaaao.
.oAAAAAaoaffffaooAAAAoo.
.occooaaaoaAAaooaoobBbo.
oCcco.oaAaaaaaaaoobaaBbo
oCccooaAaaaooaaaaoobBbo.
oCcccaaaaoo..ooaaaoooo..
oCcccaaao.....ofrwfo....
.oCccaAao....oafrrwfo...
.oCcoaAao...oaaaofrwfo..
..oooaAao...oaAaoofrwfo.
....oaaao...oaaao.ofrfo.
....oyYyo...oyYyo..ooo..
...oaaaaao.oaaaaao......
...oaAAAao.oaAAAao......
...oaAAAao.oaAAAao......
...ooooooo.ooooooo......`;
const SOBERANO = `
..o......o..o...o.......
.ogoo...ogoogooogo......
ogwwgo..ogcggcgggo......
.oggco..ooggcgggoo......
..oNo....ooNNNNNo.......
..oNo...oopgggggpoo.....
..oNo..opggNNNNNggpo....
.ooNoooopgNAcgAcaNpo....
.oaNaaNopgNNgggNNgpo....
oaaNaaaNopgpgggpggpo....
oAANaaaaNoopgvgpooNoo...
.ooNaaNaaNNoogooNaaaao..
..oNoaNaaaNccgcNaaAAaoo.
..oNooNaaaNNccNNaaNoogco
..oNo.oaaaNaccNaaNoogwco
..oNo.oNaaNaccNaNo..ogoo
..oNo.oNaaNaccNaNo...oo.
..oNo.oNaNNaccNNaNo.....
..oNooNaaNNaccNNaaNo....
..oNoNaaaNoooooNaaaNo...
..oNoNaaNo.oNo.oNaaNo...
..oNooggo..ooo..oggo....
..oNooAAo.......oAAo....
..ooooooo.......oooo....`;
const ECO_SINO = `
........o..oo..o........
.......oeooewooeo.......
......oeeoeeeeoeeo......
.....ooBBoaaaaaoBBoo....
......oBaaowaawoaaBo....
......ooaaaaaaaaaaoo....
.....oBBBBBeweBBBBBoo...
....oBbbbbbewebbbbbBo...
...oBbbbbbewbbebbbbbBo..
..oBbbbbbebbbbewbbbbbBo.
.oBBBBbebbBbbbebbbBBBBoo
.oaaaoBBBbbbewbbbBBBoaa.
.oAaaobbbbbewebbbbbboAao
..ooaobbbbbewbbbbbbboao.
...oo.oBBBBewBBBBBBoo...
.....oaaaoaeweaoaaao....
....oaaaaoaeweaoaaaao...
....oAAAAoeeeeeoAAAAo...
....oAAAAoooooooAAAAo...
....oaaao.......oaaao...
....oBBBo.......oBBBo...
...oBbbbBo.....oBbbbBo..
...oBBBBBo.....oBBBBBo..
...ooooooo.....ooooooo..`;
export const CRIATURA = {
  rato: sprite(`
................
................
................
................
................
................
...........oo...
..........ogoo..
....ooooooggggo.
...oggGggggGkgo.
..oggggggggggggp
..ogGggggggggoo.
.toogggggggoo...
t...oo..ooo.....
.tt.............
................`, { g: '#b08a63', G: '#8c6846', p: '#e58c8c', t: '#d18f7c' }),
  gosma: M(`
........
........
........
........
........
.....ooo
...oolll
..ollwgg
..olwggg
.olggkgg
.olggkgg
.olggggg
.oggggkk
.odggggg
..oddddd
...ooooo`, { l: '#b9e58a', g: '#7cc46a', d: '#4d9457' }),
  lobo: sprite(`
................
................
.............o..
...........ooao.
..........oaaaao
o.........oakaao
ao.......oaaaaok
aao.ooooooaaawo.
.oaoaaaaaaaaoo..
..oaaaaaaaaao...
..oaAaaaaaaao...
..oAaaaaaAaao...
..oAaoooooAao...
..oao....oao....
..oao....oao....
..oo.....oo.....`, { a: '#8d90a6', A: '#686a85' }),
  lobo_branco: sprite(`
................
................
.............o..
...........ooao.
..........oaaaao
o.........oakaao
ao.......oaaaaok
aao.ooooooaaawo.
.oaoaaaaaaaaoo..
..oaaaaaaaaao...
..oaAaaaaaaao...
..oAaaaaaAaao...
..oAaoooooAao...
..oao....oao....
..oao....oao....
..oo.....oo.....`, { a: '#eef4f8', A: '#a9bccb' }),
  aranha: M(`
........
........
........
........
o..o....
.o..o...
..o..ooo
.oo.oppp
o..oopPp
.oooppPP
...opppp
.oookppk
o..oopww
.oo..ooo
o...o...
...o....`, { p: '#7a5a8f', P: '#c79be0', k: '#ff6b5e', w: '#fff6e0' }),
  caranguejo: M(`
........
........
........
.oo.....
orro....
orrro.oo
orro..ok
.oro..oo
..oroooo
..oorrrr
.oorrwrr
o.orrrrr
.ooRrRrr
o..oRRRR
.oo.oooo
o..o.o..`, { r: '#e0734f', R: '#a8483f', w: '#ffb48c' }),
  goblin: M(`
........
........
........
.....ooo
....oggg
oo.ogggg
ogoggggg
.ogggkgg
..oggggG
...ogwGG
....oggg
...ovvvv
..ogvvvv
..ogvvvV
....ogo.
....oo..`, { g: '#7ea84a', G: '#587d38', v: '#8a5138', V: '#63382b' }),
  arqueiro: M(`
........
........
........
.....ooo
....oggg
oo.ogggg
ogoggggg
.ogggkgg
..oggggG
...ogwGG
....oggg
...ovvvv
..ogvvvv
..ogvvvV
....ogo.
....oo..`, { g: '#9aa84a', G: '#6d7a35', v: '#3f6b6b', V: '#2c4d50' }),
  esqueleto: M(`
........
.....ooo
....owww
...owwww
...owkkw
...owkkw
...owwwk
....owww
....owow
...oowww
..owowoo
..owowww
..oo.owo
.....oww
....owo.
....oo..`, { w: '#efe6cf', k: '#4d2f55' }),
  urso: M(`
........
........
...oo...
..obbo..
..obbboo
.obbbbbb
.obbkbbb
.obbbmMM
.obbbmmk
oobbBmmm
obbbBBbb
obBbbbBb
obBbbbbb
.oobBbb.
..obbo..
..oooo..`, { b: '#7d5238', B: '#573726', m: '#b98b63', M: '#d9b38c' }),
  rondante: M(`
........
.....ooo
....onnn
...onNNn
...onkkk
...onkck
...onkkk
....oNnn
...oonnn
..onNNnn
..onNnnn
..onnnNn
...onNnn
...on.on
...o...o
........`, { n: '#6f8799', N: '#4b5f73', c: '#9ff0e8' }),
  golem: M(`
........
.....ooo
....orrr
....oryy
..oooRrr
.orrrrrr
orrrrrRr
orRorrrr
orrorRrr
orRoorrr
.oo.orrR
....orrr
...orrro
...orRo.
...orro.
...oooo.`, { r: '#8f8a9c', R: '#6a6479', y: '#7fe0e8' }),
  golem_gelo: M(`
........
.....ooo
....orrr
....oryy
..oooRrr
.orrrrrr
orrrrrRr
orRorrrr
orrorRrr
orRoorrr
.oo.orrR
....orrr
...orrro
...orRo.
...orro.
...oooo.`, { r: '#a9d8ee', R: '#6fa3cc', y: '#f4feff' }),
  guardiao: sprite(GUARDIAO, { a: '#7b6e8a', A: '#594d66', f: '#ff8a3c', c: '#9c4349', C: '#6e2f38' }),
  soberano: sprite(SOBERANO, { a: '#6b96c2', A: '#42618f', N: '#2b3d63', g: '#f6fafc', w: '#f6fafc', c: '#8cc4e8', p: '#c5d7e6', v: '#cdeeff' }),
  cao_cinza: sprite(`
................
................
.............o..
...........ooao.
....f.....oaaaao
o..ff.....oafaao
ao.f..ooooaaaaok
aao.ooffffaaawo.
.oaoaaaaaaaaoo..
..oaaaaaaaaao...
..oaAaaaaaaao...
..oAaaaaaAaao...
..oAaoooooAao...
..oao....oao....
..oao....oao....
..oo.....oo.....`, { a: '#7a6c84', A: '#473558', f: '#f69a3a' }),
  colosso_sino: M(`
........
.....ooo
....obbb
....obyy
..ooobBb
.orrrrrr
orrrreRr
orRoreer
orroreRr
orRoorrr
.oo.orrR
....orrr
...orrro
...orRo.
...orro.
...oooo.`, { r: '#604a72', R: '#473558', b: '#e4a448', B: '#8e522e', e: '#c86ee8', y: '#ffd46c' }),
  eco_sino: sprite(ECO_SINO, { a: '#604a72', A: '#473558', b: '#e4a448', B: '#8e522e', e: '#c86ee8', w: '#ffd46c' }),
  lobo_alfa: sprite(`
................
.............o..
...........oojo.
...oo.....ojjjo.
..ojjo...ojpjjpo
.ojpjjooojaaaao.
.oajpjjjaaaesoao
ooaaajjjaaafaeoo
.oaaaaaaaajawao.
..oAAAAAAajaao..
..oAAoooAAAAo...
..oAo...oAoAo...
..oAo...oAoAo...
..oao...oaoao...
..ooo...ooooo...
................`, { a: '#565072', A: '#39344f', j: '#b2abc4', p: '#d7d2e2', s: '#e8c9b4', e: '#ff9c3c', f: '#ffd84a', w: '#fff6e0' }),
};

// ---------- estruturas ----------
export const ESTRUTURA = {
  mourao: M(`
.....ooo
....obbb
....obbb
....obBb
...oyyyy
...oYYYY
....obbb
....obBb
....obbb
...oyyyy
...oYYYY
....obBb
....obbb
...oBBBB
..ogBBBB
..oooooo`, { g: '#7cc46a' }),
  mourao_caido: sprite(`
................
................
................
................
................
................
................
................
....oo..........
...oBBo.........
...obbo.....oo..
...obBooooooyyo.
..obbbbbbbbbyBo.
..oBBBBBBBBBYBo.
...ooooooooooo..
................`),
  covil: M(`
........oooo
......ooGGGG
.....oGGgggg
....oGggGggg
...oGgggBBBB
..oGgggBbbbb
..oGggBbbBBB
.oGgggBbBkkk
.oGggBbBkkkk
.oGggBbBkkkk
oGgggBbBkkkk
oGggBBbBkkkk
oGggBbBkkkkk
oGggBbBkkkBk
oGgGBbBkkkbk
oGggBbBBkkBk
oGggBbbBkkkb
oGgBBbBbBkkB
oGgBbBkBbkkk
oGgBbBkkBbkk
oGBBbBkkkBkk
oGBbbBkkkkkk
oBbbBkkkkkkk
.ooooooooooo`, { g: '#8b8494', G: '#69627a', b: '#8a5a3a', B: '#5f3a2a', k: '#160d1c' }),
  cofre_cinzas: M(`
........oooo
......oogggg
.....oggggGG
....ogggGkkk
...oggGkkkkk
..ogGGkkkkkk
..oGgkkkkooo
.oggGkkoyyyy
.oggkkoyyyYY
.ggGkoyyYccy
oGGGkyyYcccy
oggGoyyccccy
oggGoyYcccch
ogGGoyYyyyhh
oGgGoyYyyyhh
oggGoyYcccch
oggGoyyccccy
oGGGkyyYcccy
oggGkoyyYccy
oggGkkoyyyYY
ogGGkkkoyyyy
oggggggggggg
oGGGGGGGGGGG
.ooooooooooo`, { g: '#8b8494', G: '#69627a', c: '#524a63', y: '#f2b63d', Y: '#b97a26', h: '#ffe08a', k: '#160d1c' }),
  mina_congelada: M(`
...ooooooooo
..o999999999
o9E9EE9E9EE9
o9EE9E9EE9E9
oE9E9EE9E9EE
obbbbbbbbbbb
obbbbbbbbbbb
oBBBBBBBBBBB
ogbBE9E9E9E9
ogbBE9EkE9E9
ogbBEkEkE9K9
oGbBEkEkK9K9
ogbBkkEKK9KK
ogbBkkkKK9Kn
ogbBkkKKKKnn
oGbBkkKKKnOO
ogbBkkKKnnOO
ogbBkkKKnOOh
ogbBkkKKnOhh
oGbBkkKKnOOh
ogbBkkKKnnOO
ogbBEE9EEnOO
ogbBE9EE9Enn
.ooooooooooo`, { 9: '#e6f6fb', E: '#a8d3e6', b: '#8a5a3a', B: '#5f3a2a', g: '#8b8494', G: '#69627a', h: '#ffe08a', O: '#f2b63d', n: '#b97a26', K: '#2b2338', k: '#160d1c' }),
  cofre: M(`
........
........
........
...ooooo
..oBBBBB
.oBbbbbb
.oBbbbbb
.oyyyyyy
.oBbbbyy
.oBbbbyk
.oBbbbyy
.oBbbbbb
.oyyyyyy
.ooooooo
........`),
  forja: M(`
...ooooo
..ogGGGG
..oggggg
.ogGgggg
.ogggGgg
.oggoooo
.ogoRRRR
.ogoRrrr
.ogorryy
.ogoryyy
.oggoooo
.ogGgggg
.ogggGgg
.oGggggG
.ooooooo
........`, { g: '#8b8494', G: '#69627a' }),
  bancada: sprite(`
................
................
................
.....ooo........
....osswo.......
...osswo..oyo...
..ooowoooooyooo.
.obbbbbbbbbbbbbo
.oBBBBBBBBBBBBBo
.ooooooooooooooo
..obo.......obo.
..obo.......obo.
..obooooooooobo.
..oBo.......oBo.
..ooo.......ooo.
................`, { s: '#b9c2cc' }),
  quadro: M(`
........
.ooooooo
.obbbbbb
.obwwwbb
.obwkwbw
.obwwwbw
.obwkwbb
.obwwwbb
.oBBBBBB
.ooooooo
...obo..
...obo..
...obo..
...obo..
..ooooo.
........`, { k: '#a58a72' }),
  placa: M(`
........
...ooooo
..ogGGGG
.ogggggg
.oggkkkk
.ogggggg
.oggkkkg
.ogggggg
.oggkkkk
.ogggggg
.oggkkgg
.ogggggg
.ogggggg
.oDDDDDD
oooooooo
........`, { g: '#a8a2b4', G: '#c9c4d2', D: '#7b7489', k: '#5a5268' }),
  mercado: M(`
.ooooooo
.orrwwrr
.orrwwrr
.orrwwrr
.oRRwwRR
..oooooo
..ob....
..ob....
..ob....
oooooooo
obbbbbbb
obyrbgyb
oBBBBBBB
oBBBBBBB
oooooooo
........`, { g: '#7cc46a' }),
};

// ---------- ícones de itens ----------
const F = {
  tora: [`
................
................
..........ooo...
........oobbbo..
......oobbbbyyo.
....oobbbbbyoyyo
...obbbBbbboyoyo
..obbbbbbBboyyyo
.obbBbbbbbboyyo.
.obbbbBbbbboooo.
.oBbbbbbbboo....
..oBBbbboo......
...ooBoo........
.....o..........
................
................`],
  minerio: [`
................
................
......oooo......
....ooggggoo....
...ogggcCgggo...
..oggggcccgggo..
..oggGggcggggGo.
.ogccgggggGgggo.
.ogcCcgggggcCgo.
.oggcggGgggccggo
.oGggggggggggGgo
..oGGggcCgggGGo.
...oGGgccgGGGo..
....oooooooooo..
................
................`, false, { g: '#8b8494', G: '#69627a' }],
  gota: [`
........
........
.......o
......oc
.....occ
....occc
...occcc
..ocwccc
..owcccc
..occccc
..occccC
...occCC
....oooo
........
........
........`, true],
  presa: [`
................
................
................
..oooo..........
.occcco.........
.occcccoo.......
..occccccoo.....
...ocwcccccoo...
....ooccccccCo..
......oocccccCo.
........oocccCo.
..........oooo..
................
................
................
................`],
  osso: [`
................
................
..oo............
.occo.oo........
.occcocco.......
..occccco.......
...occcco.......
...oocccco......
.....occcco.....
......occccoo...
.......occccco..
.......occcccco.
.......occoocco.
........oo..oo..
................
................`],
  gema: [`
........
........
.....ooo
....ocww
...occwc
..occccc
..oCcccc
..oCCccc
...oCCcc
....oCCc
.....oCC
......oo
........
........
........
........`, true],
  barra: [`
................
................
................
......ooooooooo.
.....occcccccwo.
....occcccccwoCo
...occcccccwoCCo
..owwwwwwwwoCCCo
..occcccccCoCCo.
..occcccccCoCo..
..oCCCCCCCCoo...
..ooooooooooo...
................
................
................
................`],
  pao: [`
........
........
........
........
....oooo
..oobbbb
.obbwbbw
.obwbbwb
obbbbbbb
obbbbbbb
oBbbbbbb
.oBBBBBB
..oooooo
........
........
........`, true, { b: '#dfa050', B: '#b0713a', w: '#f7d79a' }],
  // interface: barra de atalhos e ouro
  cadeado: [`
........
........
.....ooo
....oFFF
...oFFoo
...oFo..
...oFo..
..oooooo
.obbbbbb
.obbbbbb
.obbbboo
.obbbboo
.obbbbbo
.oBBBBBB
..oooooo
........`, true, { b: '#f2b63d', B: '#c17f28', F: '#cbb5bd' }],
  ui_mochila: [`
........
.....ooo
....obbb
....obo.
...ooooo
..obbbbb
.obbbbbb
.obBBBBB
.obbbbyy
.obbbbyY
.obooooo
.obobbbb
.obobbbb
.obobBBB
.oBBBBBB
..oooooo`, true, { b: '#c07a45', B: '#87502f' }],
  ui_perfil: [`
........
.....ooo
...oohhh
..ohhhhh
..ohhhhh
..ohhsss
..ohssss
..ohsoss
..ohsoss
...ossss
...oosss
..oaaoss
.oaaaaoo
.oaaaaaa
.oAaaaaa
..oooooo`, true, { h: '#d98a2b', s: '#f6cfa0', a: '#3f9f96', A: '#2c7472' }],
  ui_oficio: [`
................
......oo........
.....occoo......
....occcccoo....
...owccccccco...
..owccccccCo....
..occccccCo.....
...ooccCCobo....
.....oCCobbbo...
......oo.obbbo..
..........obbbo.
...........obbbo
............oBBo
.............oo.
................
................`, false, { c: '#b7c0ca', C: '#808b9a', b: '#c07a45' }],
  ui_pericias: [`
........
.......o
......oy
......oy
.....oyw
.....oyw
oooooyww
oyyyyyyw
.oyyyyyy
..oyyyyy
...oyyyy
...oyyyy
..oyyyyY
..oyyYYo
..oYYoo.
...oo...`, true, {}],
  ui_conquistas: [`
................
..oooooooooooo..
ooowyyyyyyyYoooo
oyowyyyyyyyYoyyo
oyowyyyyyyyYo.yo
oyoowyyyyyYoo.yo
.oyowyyyyyYooyo.
..ooowyyyYooo...
.....oyyYo......
......oYo.......
......oYo.......
.....oyyYo......
....obbbbBo.....
....oBBBBBo.....
....ooooooo.....
................`, false, {}],
  ui_eco: [`
.......o
......ow
.....owc
.....occ
....owcc
....occc
...owccc
...occcc
...occcC
...occcC
....ocCC
....ocCC
.....oCC
.....oCC
......oC
.......o`, true, { w: '#eafff7', c: '#7fe3c4', C: '#3f9f85' }],
  ui_contratos: [`
................
..oooooooooo....
.oppppppppppo...
.oPopppppppppo..
.ooopkkkkkkppo..
...opppppppppo..
...opkkkkkkppo..
...opppppppppo..
...opkkkkppppo..
...opppppporroo.
...oppppporrrro.
.oooooooporrrro.
.oPPPPPPPoRrrRo.
.oPPPPPPPPoRRo..
..oooooooooooo..
................`, false, { p: '#f7e3b5', P: '#cda86c', k: '#8d6a52' }],
  ui_grupo: [`
................
................
...oooo...oooo..
..ohhhho.oggggo.
..ohssso.ogssso.
..osssso.osssso.
..osssso.osssso.
...osso...osso..
..oooooo.oooooo.
.oaaaaaaoeeeeeeo
.oaaaaaaoeeeeeeo
.oaaaaaaoeeeeeeo
.oaaaaaaoeeeeeeo
.ooooooooooooooo
................
................`, false, { h: '#d98a2b', g: '#a33a35', s: '#f6cfa0', a: '#5c9fd6', e: '#f2b63d' }],
  ui_mercado: [`
........
...ooo.o
...obbob
....obbb
....oooo
....oRRR
...obbbb
..obbbbb
.obbbbyy
.obbbyyw
.obbbyyY
.obbbbyy
.oBbbbbb
.oBBBBBB
..oooooo
........`, true, { b: '#d9a566', B: '#a8713f' }],
  ui_mapa: [`
................
.oooo......oooo.
.oggpoo..oopppo.
.ogggPPooPPprpo.
.ogggPPPPPPrrro.
.oggpPPPPPPprpo.
.oggpPPPPkPpppo.
.oppppPPkPPpppo.
.opppPPkPPPpppo.
.oppkPkPPPPppao.
.oppPkPPPPPpaao.
.opppPPPPPPaaao.
.opppPPooPPaaao.
.oppooo..oooaao.
.ooo........ooo.
................`, false, { g: '#7cc46a', p: '#f7e3b5', P: '#dcbc84', k: '#8d6a52', a: '#5cb0d0' }],
  ui_eventos: [`
................
.oo.............
.oboooooooooooo.
.obrrrrrrrrrro..
.obrryrrryrro...
.obrryyryyro....
.obrryyyyyro....
.obrryyyyyrro...
.obrrryyyrrrro..
.obRRRRRRRRRRRo.
.obooooooooooo..
.obo............
.obo............
.oBo............
.oBo............
.ooo............
................`, false],
  moeda: [`
........
........
.....ooo
...ooyyy
..oyywww
..oywyyy
.oywyyYY
.oywyyYy
.oywyyYy
.oywyyYY
..oyyyyy
..oYyyyy
...ooYYY
.....ooo
........
........`, true, {}],
};
const COBRE = { c: '#dd8450', C: '#aa5a3a' }, FERRO = { c: '#b7c0ca', C: '#808b9a' }, ACO = { c: '#8499bd', C: '#50648c' }, LUA = { c: '#cdeaf6', C: '#86b6d6' }, ESTELAR = { c: '#a998f5', C: '#6a56c4' }, ECOLITA = { c: '#d88cf4', C: '#7c38a8', w: '#ffe49c' };
const ICONES = {
  madeira_pinho: ['tora', { b: '#a8713f', B: '#7d4f2c', y: '#e8bd7c' }], madeira_carvalho: ['tora', { b: '#7c5238', B: '#573726', y: '#d3a068' }], madeira_aroeira: ['tora', { b: '#8a5f52', B: '#5f3d3c', y: '#e3a58a' }], madeira_brasa: ['tora', { b: '#9c3b35', B: '#6f2732', y: '#f08a4a' }],
  minerio_cobre: ['minerio', COBRE], minerio_ferro: ['minerio', { c: '#d9b9a4', C: '#a97e6c' }], hulha: ['minerio', { c: '#4c5f8f', C: '#1f1826' }], minerio_lua: ['minerio', LUA], minerio_estelar: ['minerio', ESTELAR], minerio_eco: ['minerio', { c: '#de9ef8', C: '#f2a83b', g: '#544162', G: '#3b2b4a' }], madeira_cedro: ['tora', { b: '#cfc4cc', B: '#9a8d9c', y: '#fff3e2' }], madeira_sino: ['tora', { b: '#5c4166', B: '#3d2a4a', y: '#f2b63d' }],
  barra_estelar: ['barra', ESTELAR], barra_eco: ['barra', ECOLITA],
  gosma: ['gota', { c: '#8ed07a', C: '#569a5c' }], presa: ['presa', { c: '#f4ead2', C: '#cdb99a' }], osso: ['osso', { c: '#efe6cf' }],
  barra_cobre: ['barra', { ...COBRE, w: '#f4b183' }], barra_ferro: ['barra', FERRO], barra_aco: ['barra', ACO], barra_lua: ['barra', LUA],
  pao: ['pao'],
  cadeado: ['cadeado'], ui_mochila: ['ui_mochila'], ui_perfil: ['ui_perfil'], ui_oficio: ['ui_oficio'], ui_pericias: ['ui_pericias'], ui_eco: ['ui_eco'], ui_contratos: ['ui_contratos'], ui_grupo: ['ui_grupo'], ui_mercado: ['ui_mercado'], ui_mapa: ['ui_mapa'], ui_conquistas: ['ui_conquistas'], ui_eventos: ['ui_eventos'], eco: ['gema', { g: '#7fe3c4' }], moeda: ['moeda'],
};
const cacheIcone = new Map();
export function icone(id) {
  let c = cacheIcone.get(id);
  if (!c && ITENS[id]) cacheIcone.set(id, c = sprite(...ITENS[id]));
  if (!c) { const [f, cores] = ICONES[id] ?? ['gema']; const [l, e, extra] = F[f]; cacheIcone.set(id, c = sprite(l, { ...extra, ...cores }, e)); }
  return c;
}
const cacheUrl = new Map();
export const iconeUrl = id => cacheUrl.get(id) ?? (cacheUrl.set(id, icone(id).toDataURL()), cacheUrl.get(id));

// ---------- recursos ----------
const azar = (x, y, s = 0) => { let n = Math.imul(x, 374761393) ^ Math.imul(y, 668265263) ^ Math.imul(s + 1, 1442695041); n = Math.imul(n ^ (n >>> 13), 1274126177); return ((n ^ (n >>> 16)) >>> 0) / 4294967296; };

function conifera(claro, medio, escuro) {
  const c = tela(26, 36), g = c.getContext('2d');
  const px = (x, y, cor, l = 1) => { g.fillStyle = cor; g.fillRect(x, y, l, 1); };
  for (let y = 29; y < 35; y++) { px(11, y, TINTA); px(12, y, BASE.b, 1); px(13, y, BASE.B, 1); px(14, y, TINTA); }
  for (const [topo, base, meia] of [[17, 31, 11], [9, 22, 9], [1, 13, 7]]) {
    for (let y = topo; y <= base; y++) {
      const m = Math.max(0, Math.round(((y - topo) / (base - topo)) * meia - (y % 3 === 0 ? 1 : 0)));
      px(12 - m, y, TINTA, 2 * m + 2);
      for (let x = 13 - m; x < 12 + m; x++) { const q = (x - 12) / (m + 1) + azar(x, y, topo) * 0.5; px(x, y, q < -0.15 ? claro : q < 0.5 ? medio : escuro); }
    }
    px(13 - meia, base + 1, TINTA, 2 * meia);
  }
  return c;
}
function frondosa(claro, medio, escuro, brilho) {
  const c = tela(30, 34), g = c.getContext('2d');
  const px = (x, y, cor, l = 1) => { g.fillStyle = cor; g.fillRect(x, y, l, 1); };
  for (let y = 22; y < 33; y++) { const a = y > 30 ? 1 : 0; px(11 - a, y, TINTA); px(12 - a, y, BASE.b, 3 + a); px(15, y, BASE.B, 2 + a); px(17 + a, y, TINTA); }
  const bolas = [[15, 10, 9.5], [8, 15, 7.5], [22, 15, 7.5], [15, 18, 8.5]];
  const d = (x, y) => Math.max(...bolas.map(([a, b, r]) => 1 - Math.hypot(x - a, (y - b) * 1.08) / r));
  for (let y = 0; y < 28; y++) for (let x = 0; x < 30; x++) {
    const v = d(x, y); if (v <= 0) continue;
    if (v < 0.12 || Math.min(d(x - 1, y), d(x + 1, y), d(x, y - 1), d(x, y + 1)) <= 0) { px(x, y, TINTA); continue; }
    const luz = (15 - x) * 0.02 + (13 - y) * 0.035 + (azar(x >> 1, y >> 1, 3) - 0.5) * 0.7;
    px(x, y, luz > 0.22 ? claro : luz > -0.24 ? medio : escuro);
    if (brilho && azar(x, y, 9) > 0.95) px(x, y, brilho);
  }
  return c;
}
function toco(cor) {
  return sprite(`
................
................
................
................
................
................
................
................
................
....oooooo......
...ottttttoo....
...otTttTtto....
...obttttbBo....
..obbbbbbBBoo...
..oooooooooo....
................`, { t: cor, T: '#b07b48' });
}
const pedra = (c, C) => sprite(`
................
.....ooooo......
...oollllloo....
..olllllgcggo...
.ollcClgcCcgGo..
.olccClggccgGGo.
.ollcclggggggGo.
olggggggcCgggGGo
olgcCgggccggcCGo
olgccggggggGcCGo
oggggGgcCgggGGGo
oGggggGccggGGGGo
.oGGGggggGGGGGo.
..oooooooooooo..
................
................`, { l: '#aaa3b2', g: '#8b8494', G: '#645d73', c, C });
const pedraVazia = sprite(`
................
................
................
................
................
................
................
................
.....ooo........
...oollgoo.ooo..
..olggggGoolgGo.
..oggGgGGoogGGo.
..oGGGGGGo.ooo..
...oooooo.......
................
................`, { l: '#aaa3b2', g: '#8b8494', G: '#645d73' });
const planta = (c, y) => sprite(`
................
................
................
.....oo.........
....occo..oo....
...occyco.occo..
....occo.occyco.
.oo..oo...occo..
occo..go.goooo..
cyco..go.go.oo..
occo.ogo.goo.g..
.oogoogogo.og...
..og.gggGgog....
...oGgGggGo.....
....ooGoGo......
................`, { c, y, g: '#7cc46a', G: '#4d9457' });
const plantaVazia = sprite(`
................
................
................
................
................
................
................
................
................
................
......g..g......
...g..g.gg......
...gg.g.g..g....
....gGgGg.gg....
.....GgGGgG.....
................`, { g: '#7fa860', G: '#58814b' });

const tocoPinho = toco('#e8bd7c'), tocoCarvalho = toco('#d3a068'), tocoBrasa = toco('#f08a4a');
export const RECURSO = { // [cheio, esgotado]
  pinheiro: [conifera('#6fa866', '#467f5a', '#2f5d52'), tocoPinho],
  arvore_cedro: [conifera('#f4f8fb', '#a9c4cf', '#5f8794'), toco('#fff3e2')],
  arvore_sino: [frondosa('#e4a448', '#8e5268', '#4b2a58', '#ffe49c'), toco('#f2b63d')],
  estelita: [pedra('#c3b5ff', '#7a66d8'), pedraVazia], ecolita: [pedra('#de9ef8', '#f2a83b'), pedraVazia], lirio: [planta('#f6f1ff', '#ff9db0'), plantaVazia], flor_eco: [planta('#de9ef8', '#ffd46c'), plantaVazia],
  carvalho: [frondosa('#a9b84c', '#748f3e', '#4d6a38'), tocoCarvalho],
  arvore_aroeira: [frondosa('#5f9a78', '#3f6f66', '#2c4a52', '#e58a86'), toco('#e3a58a')],
  arvore_brasa: [frondosa('#ec8a48', '#c4503e', '#86333f', '#ffd36b'), tocoBrasa],
  cobre: [pedra('#ee9a62', '#b8623c'), pedraVazia], ferro: [pedra('#e6cbb8', '#b08a78'), pedraVazia], hulha: [pedra('#1f1826', '#4c5f8f'), pedraVazia], prata_lua: [pedra('#dff4fc', '#86c2e2'), pedraVazia],
  arnica: [planta('#f0743c', '#ffe08a'), plantaVazia], erva_sol: [planta('#f7cf4e', '#e07a35'), plantaVazia], flor_noturna: [planta('#a98bee', '#f3e6a2'), plantaVazia],
};

const CARDUME = { cardume_lambari: '#dff2f4', cardume_dourado: '#f2c14d', cardume_tucunare: '#8fdc6a', cardume_lua: '#b9adf5', cardume_eco: '#ffd46c' };
/** Peixes rodando na água. (sx, sy) é a casa, para cada cardume girar no seu tempo. */
export function desenharCardume(g, tipo, x, y, Z, t, sx, sy, cor = CARDUME[tipo]) {
  const c = cor;
  for (let k = 0; k < 3; k++) { const a = t / 900 + k * 2.1 + sx, px = Math.round(8 + Math.cos(a) * 4 - 2), py = Math.round(8 + Math.sin(a) * 3); g.fillStyle = '#2b607d90'; g.fillRect(x + (px - 1) * Z, y + (py + 1) * Z, 6 * Z, 2 * Z); g.fillStyle = c; g.fillRect(x + px * Z, y + py * Z, 4 * Z, Z); }
  const f = (t / 1500 + sy) % 1; g.strokeStyle = `rgba(230,248,246,${0.7 * (1 - f)})`; g.lineWidth = Z; g.beginPath(); g.ellipse(x + 8 * Z, y + 9 * Z, f * 9 * Z, f * 6 * Z, 0, 0, 7); g.stroke();
}
const ECO = '#7fe3c4', VOLTA = 1600, silhuetas = new Map();
/** O desenho inteiro em verde-água, com um resto da luz original. Um por imagem, guardado. */
function silhueta(img) {
  let c = silhuetas.get(img); if (c) return c;
  c = tela(img.width, img.height); const g = c.getContext('2d');
  g.drawImage(img, 0, 0); g.globalCompositeOperation = 'source-atop'; g.globalAlpha = 0.78; g.fillStyle = ECO; g.fillRect(0, 0, c.width, c.height);
  silhuetas.set(img, c); return c;
}
/** Um recurso que voltou há `passou` ms: primeiro o eco da terra, translúcido, e só depois o corpo. Devolve false quando já acabou. */
export function desenharVolta(g, e, x, y, Z, t, passou, calmo) {
  if (!(passou >= 0 && passou < VOLTA)) return false;
  const p = passou / VOLTA, corpo = calmo ? 0 : Math.max(0, (p - 0.55) / 0.45), antes = g.globalAlpha;
  if (e.t.startsWith('cardume')) {
    g.globalAlpha = antes * (calmo ? 0.7 : Math.min(1, p / 0.3) * 0.7); desenharCardume(g, e.t, x, y, Z, t, e.x, e.y, ECO);
    if (corpo) { g.globalAlpha = antes * corpo; desenharCardume(g, e.t, x, y, Z, t, e.x, e.y); }
    g.globalAlpha = antes; return true;
  }
  const [cheio, gasto] = RECURSO[e.t], s = silhueta(cheio), h = calmo ? s.height : Math.ceil(s.height * Math.min(1, p / 0.4)), px = x + Math.round((16 - s.width) / 2) * Z, py = y + (16 - s.height) * Z;
  g.drawImage(gasto, x + Math.round((16 - gasto.width) / 2) * Z, y + (16 - gasto.height) * Z, gasto.width * Z, gasto.height * Z);
  g.globalAlpha = antes * 0.7; g.drawImage(s, 0, s.height - h, s.width, h, px, py + (s.height - h) * Z, s.width * Z, h * Z); // sobe do chão, em linhas inteiras
  if (corpo) { g.globalAlpha = antes * corpo; g.drawImage(cheio, px, py, cheio.width * Z, cheio.height * Z); }
  g.globalAlpha = antes; return true;
}
export function desenharFogueira(g, x, y, Z, t) {
  const r = (a, b, l, h, c) => { g.fillStyle = c; g.fillRect(x + a * Z, y + b * Z, l * Z, h * Z); };
  r(1, 11, 14, 4, '#2a1b33'); r(2, 12, 12, 2, '#6e4128'); r(3, 9, 10, 3, '#2a1b33'); r(4, 10, 8, 1, '#9a6238');
  for (const [l, h, c] of [[8, 11, '#d9553f'], [6, 8, '#f08a3c'], [3, 5, '#ffe08a']]) for (let k = 0; k < l; k++) { const a = Math.max(1, Math.round((h - Math.abs(k - l / 2 + 0.5) * 2.2) * (0.75 + 0.25 * Math.sin(t / 90 + k * 2.1 + l)))); r(8 - l / 2 + k, 11 - a, 1, a, c); }
}

// ---------- casas ----------
const TELHADOS = [['#cf5f49', '#a7443f', '#7d3138'], ['#4f8f93', '#3a6d78', '#2b5060'], ['#d39a45', '#ab7336', '#7d5029']];
/** `neve`: a casa fica com neve no telhado e pingentes no beiral. */
export function casa(l, a, cor, neve = false) {
  const L = l * 16, A = a * 16 + 10, c = tela(L, A), g = c.getContext('2d'), [t1, t2, t3] = TELHADOS[cor];
  const parede = A - 22, r = (x, y, w, h, q) => { g.fillStyle = q; g.fillRect(x, y, w, h); };
  r(3, parede - 4, L - 6, 26, TINTA); r(4, parede - 4, L - 8, 25, '#efdcb4'); r(4, parede - 4, L - 8, 5, '#cbb084');
  for (let x = 4; x < L - 5; x += 16) r(x, parede - 4, 2, 25, '#8a5a3a');
  r(4, A - 3, L - 8, 2, '#8a7f8c');
  const p = Math.floor(L / 2) - 6; r(p - 1, parede + 3, 14, 19, TINTA); r(p, parede + 4, 12, 17, '#7c4a30'); r(p + 5, parede + 4, 1, 17, '#5b3424'); r(p + 9, parede + 12, 2, 2, '#f2b63d');
  for (const x of [10, L - 21]) { r(x - 1, parede + 4, 13, 11, TINTA); r(x, parede + 5, 11, 9, '#ffd98a'); r(x + 5, parede + 5, 1, 9, '#8a5a3a'); r(x, parede + 9, 11, 1, '#8a5a3a'); }
  r(0, 1, L, parede, TINTA);
  for (let y = 2; y < parede; y++) for (let x = 1; x < L - 1; x++) {
    const fila = Math.floor(y / 5), dx = (x + (fila % 2) * 4) % 8;
    g.fillStyle = y < 5 ? t1 : y % 5 === 4 || dx === 0 ? t3 : azar(Math.floor((x + (fila % 2) * 4) / 8), fila, cor) > 0.6 ? t1 : t2; g.fillRect(x, y, 1, 1);
  }
  r(1, 2, L - 2, 2, t1); r(1, parede - 1, L - 2, 1, t3);
  r(L - 18, 0, 9, 11, TINTA); r(L - 17, 1, 7, 9, '#a49aa8'); r(L - 17, 1, 7, 2, '#c9c0c9');
  if (neve) {
    for (let x = 1; x < L - 1; x++) {
      const fim = 7 + Math.round(azar(x >> 2, 3, cor) * 4 + Math.sin(x / 5 + cor) * 2); r(x, 2, 1, fim, '#f6fafc'); r(x, 1 + fim, 1, 2, '#cddbe6');
      if (azar(x >> 2, 7, cor) > 0.45) { r(x, parede - 2, 1, 2, '#f6fafc'); if (x % 4 === 1) r(x, parede, 1, 2 + Math.round(azar(x, 8, cor) * 3), '#dfeaf2'); }
    }
    r(L - 18, 0, 9, 11, TINTA); r(L - 17, 1, 7, 9, '#a49aa8'); r(L - 17, 1, 7, 3, '#f6fafc'); r(L - 17, 4, 7, 1, '#cddbe6');
  }
  return c;
}

// ---------- chão ----------
// O chão é amostrado pixel a pixel com um leve tremor de ruído: as bordas entre biomas saem orgânicas.
const suave = t => t * t * (3 - 2 * t);
function ruido(x, y, s) {
  const xi = Math.floor(x), yi = Math.floor(y), u = suave(x - xi), v = suave(y - yi);
  return (azar(xi, yi, s) * (1 - u) + azar(xi + 1, yi, s) * u) * (1 - v) + (azar(xi, yi + 1, s) * (1 - u) + azar(xi + 1, yi + 1, s) * u) * v;
}
const rgb = h => [parseInt(h.slice(1, 3), 16), parseInt(h.slice(3, 5), 16), parseInt(h.slice(5, 7), 16)];
const CHAO = [ // [sombra, base, luz] — paleta mais calma para destacar personagens, chefes e avisos de golpe
  ['#6c9252', '#7ca45c', '#90b666'], // 0 relva
  ['#447052', '#50805a', '#629262'], // 1 mata
  ['#a87c52', '#bc8e5e', '#d0a26e'], // 2 terra
  ['#ceb47c', '#e0c68e', '#eed8a6'], // 3 areia
  ['#2e6c8a', '#3e88a2', '#56a6b8'], // 4 água
  ['#7c7486', '#8c8494', '#9e96a4'], // 5 rocha
  ['#5c526a', '#72667e', '#8a7e94'], // 6 penhasco
  ['#5c5258', '#6c6064', '#7e7272'], // 7 ruína (mais calma)
  ['#443848', '#544656', '#685866'], // 8 muro
  ['#4e624c', '#5e7254', '#70845e'], // 9 brejo
  ['#b09a82', '#c2ae94', '#d4c2a8'], // 10 praça
  ['#7ca45c', '#7ca45c', '#7ca45c'], // 11 casa
  ['#825436', '#986642', '#ac7850'], // 12 tábua
  ['#bccee0', '#d6e2ee', '#eef6fc'], // 13 neve
  ['#342642', '#403050', '#523e64'], // 14 fenda (basalto obsidiana calmo)
].map(l => l.map(rgb));
const T = { relva: 0, mata: 1, terra: 2, areia: 3, agua: 4, rocha: 5, penhasco: 6, ruina: 7, muro: 8, brejo: 9, praca: 10, casa: 11, tabua: 12, neve: 13, fenda: 14 };
const tufo = (a, b) => sprite(`
a...a..
.a.a..a
.ba.aa.
..bab..`, { a, b });
const florzinha = (c, y) => sprite(`
.c..
cyc.
.c.g
.gg.`, { c, y, g: '#4f7f44' });
const seixo = (l, m, e) => sprite(`
.ll...
lmmm.l
.eee.e`, { l, m, e });
const DETALHES = {
  0: { chance: 0.3, l: [tufo('#689248', '#557d3e'), tufo('#689248', '#557d3e'), tufo('#90b662', '#689248'), florzinha('#fff6e0', '#f2b63d'), florzinha('#f3a7a0', '#fff6e0')] },
  1: { chance: 0.34, l: [tufo('#3d6a49', '#325a41'), tufo('#60925c', '#3d6a49'), sprite(`
.rrr.
rwrrr
.sss.
..s..`, { s: '#f0dcb8' })] },
  2: { chance: 0.08, l: [seixo('#cfa874', '#a87c52', '#8e6642')] }, 3: { chance: 0.11, l: [seixo('#f5e5ba', '#c8ac72', '#b0945a')] },
  5: { chance: 0.22, l: [seixo('#a8a0ae', '#7a7282', '#665e70'), sprite(`
a....
.a.a.
..a..
...aa`, { a: '#7a7282' })] },
  7: { chance: 0.16, l: [seixo('#887c78', '#5e5254', '#4d4348'), seixo('#62585c', '#4e454a', '#3f363e'), tufo('#7c7660', '#5e5a4a')] },
  13: { chance: 0.14, l: [seixo('#f6fafc', '#b4c6d6', '#9ab0c2'), tufo('#bcced8', '#a1b6c6')] },
  14: { chance: 0.13, l: [seixo('#6e5680', '#483758', '#342642'), sprite(`
..a..
.aAa.
..a..`, { a: '#8c56b0', A: '#c89464' })] },
  9: { chance: 0.34, l: [tufo('#7c9460', '#4c6044'), tufo('#465a40', '#3a4c38'), sprite(`
..b..
..b.b
g.g.b
.gg.g
..gg.`, { b: '#7c5238', g: '#7c9460' })] },
};
export const TAM_BLOCO = 16;

// Buffers reutilizáveis para pintarBloco (256×256 + bordas de segurança sem costura entre blocos).
const BLOCO_PX = TAM_BLOCO * 16;
const PAD_X = 24, PAD_N = 40, PAD_S = 24;
const PW = BLOCO_PX + PAD_X * 2, PH = BLOCO_PX + PAD_N + PAD_S;
const DIST_ESCALA = 16, INV_DIST_ESCALA = 1 / 16, DIST_DIAG = 23;
const bufTipo = new Uint8Array(PW * PH);
const bufDistAgua = new Uint16Array(PW * PH);
const bufDistTerra = new Uint16Array(PW * PH);
const bufDistEstrada = new Uint16Array(PW * PH);
const bufDistPraca = new Uint16Array(PW * PH);
const bufRgb = new Uint8Array(BLOCO_PX * (BLOCO_PX + PAD_N) * 3);
const bufTileMisto = new Uint8Array(24 * 24);
const NW = (BLOCO_PX >> 2) + 2, NH = ((BLOCO_PX + PAD_N) >> 2) + 2;
const bufMacro = new Float32Array(NW * NH);
const bufMid = new Float32Array(NW * NH);
const FW = (BLOCO_PX >> 1) + 2, FH = ((BLOCO_PX + PAD_N) >> 1) + 2;
const bufFine = new Float32Array(FW * FH);

/** Distância chamfer 2-passadas em ponto fixo ×16 (O(N), erro < 3%) dentro de uma máscara de tipo. */
function calcularDistancia(dist, tipoAlvo, igual, maxDist) {
  const N = PW * PH;
  const maxFix = maxDist * DIST_ESCALA;
  for (let i = 0; i < N; i++) dist[i] = ((bufTipo[i] === tipoAlvo) === igual) ? maxFix : 0;
  for (let y = 0; y < PH; y++) {
    const row = y * PW, prev = row - PW;
    for (let x = 0; x < PW; x++) {
      let d = dist[row + x]; if (d === 0) continue;
      if (x > 0) { const v = dist[row + x - 1] + DIST_ESCALA; if (v < d) d = v; }
      if (y > 0) {
        let v = dist[prev + x] + DIST_ESCALA; if (v < d) d = v;
        if (x > 0) { v = dist[prev + x - 1] + DIST_DIAG; if (v < d) d = v; }
        if (x + 1 < PW) { v = dist[prev + x + 1] + DIST_DIAG; if (v < d) d = v; }
      }
      dist[row + x] = d;
    }
  }
  for (let y = PH - 1; y >= 0; y--) {
    const row = y * PW, next = row + PW;
    for (let x = PW - 1; x >= 0; x--) {
      let d = dist[row + x]; if (d === 0) continue;
      if (x + 1 < PW) { const v = dist[row + x + 1] + DIST_ESCALA; if (v < d) d = v; }
      if (y + 1 < PH) {
        let v = dist[next + x] + DIST_ESCALA; if (v < d) d = v;
        if (x + 1 < PW) { v = dist[next + x + 1] + DIST_DIAG; if (v < d) d = v; }
        if (x > 0) { v = dist[next + x - 1] + DIST_DIAG; if (v < d) d = v; }
      }
      dist[row + x] = d;
    }
  }
}

const duroTerreno = t => t === T.praca || t === T.tabua || t === T.muro || t === T.casa || t === T.penhasco;
const ehPenhasco = t => t === T.penhasco || t === T.muro;
const clampByte = v => (v < 0 ? 0 : v > 255 ? 255 : v);

export function pintarBloco(chao, lado, bx, by, op = null) {
  const n = BLOCO_PX, c = tela(n, n), g = c.getContext('2d', { alpha: false }) || c.getContext('2d'), img = g.createImageData(n, n), d = img.data;
  const em = (x, y) => (x < 0 || y < 0 || x >= lado || y >= lado ? T.agua : chao[y * lado + x]);
  const baseX = bx * n, baseY = by * n;
  const salas = op?.salas ?? null;

  // 1) Tipo de terreno com 2 oitavas de ruído orgânico na área expandida (zero costura entre blocos).
  // Tiles cercados pelo mesmo terreno nos 8 vizinhos nunca cruzam fronteira com deslocamento <= 12px: pula ruído!
  let temAgua = false, temTerra = false, temPraca = false;
  const txMin = (baseX - PAD_X) >> 4, tyMin = (baseY - PAD_N) >> 4;
  const twGrid = ((baseX + n + PAD_X) >> 4) - txMin + 1;
  const thGrid = ((baseY + n + PAD_S) >> 4) - tyMin + 1;
  const tileMisto = twGrid * thGrid <= bufTileMisto.length ? bufTileMisto : new Uint8Array(twGrid * thGrid);
  for (let gy = 0; gy < thGrid; gy++) {
    const ty = tyMin + gy;
    for (let gx = 0; gx < twGrid; gx++) {
      const tx = txMin + gx, t0 = em(tx, ty), gIdx = gy * twGrid + gx;
      if (duroTerreno(t0)) { tileMisto[gIdx] = 0; continue; }
      let misto = 0;
      for (let dy = -1; dy <= 1 && !misto; dy++) {
        for (let dx = -1; dx <= 1; dx++) {
          if (em(tx + dx, ty + dy) !== t0) { misto = 1; break; }
        }
      }
      tileMisto[gIdx] = misto;
    }
  }
  for (let py = 0; py < PH; py++) {
    const Y = baseY + py - PAD_N, ty = Y >> 4, row = py * PW, gRow = (ty - tyMin) * twGrid;
    for (let px = 0; px < PW; px++) {
      const X = baseX + px - PAD_X, tx = X >> 4;
      let t = em(tx, ty);
      if (tileMisto[gRow + (tx - txMin)]) {
        const n1 = (ruido(X / 7.5, Y / 7.5, 1) - 0.5) + (ruido(X / 3.2, Y / 3.2, 11) - 0.5) * 0.38;
        const n2 = (ruido(X / 7.5, Y / 7.5, 2) - 0.5) + (ruido(X / 3.2, Y / 3.2, 12) - 0.5) * 0.38;
        const q = em(Math.floor((X + n1 * 12) / 16), Math.floor((Y + n2 * 12) / 16));
        if (!duroTerreno(q)) t = q;
      }
      if (t === T.casa) t = T.relva;
      bufTipo[row + px] = t;
      if (t === T.agua) temAgua = true;
      else if (t === T.terra) temTerra = true;
      else if (t === T.praca) temPraca = true;
    }
  }

  // 2) Campos de distância locais (só calcula o que o bloco usa).
  if (temAgua) {
    calcularDistancia(bufDistAgua, T.agua, true, 34);
    calcularDistancia(bufDistTerra, T.agua, false, 8);
  }
  if (temTerra) calcularDistancia(bufDistEstrada, T.terra, true, 12);
  if (temPraca) calcularDistancia(bufDistPraca, T.praca, true, 6);

  // 3) Pintura pixel a pixel (inclui PAD_N linhas acima do bloco para reflexo planar contínuo na água).
  // Pré-amostra ruídos macro/mid em grade 4×4px e fine em 2×2px para reduzir chamadas em ~4×.
  const totalLinhas = n + PAD_N;
  const yIni = temAgua ? 0 : PAD_N;
  const gyIni = yIni >> 2, gyFim = (totalLinhas >> 2) + 1;
  for (let gy = gyIni; gy <= gyFim; gy++) {
    const Y = baseY + (gy << 2) - PAD_N, rowN = gy * NW;
    for (let gx = 0; gx < NW; gx++) {
      const X = baseX + (gx << 2);
      bufMacro[rowN + gx] = ruido(X / 46, Y / 46, 51);
      bufMid[rowN + gx] = ruido(X / 18, Y / 18, 5);
    }
  }
  const fyIni = yIni >> 1, fyFim = (totalLinhas >> 1) + 1;
  for (let fyIdx = fyIni; fyIdx <= fyFim; fyIdx++) {
    const Y = baseY + (fyIdx << 1) - PAD_N, rowF = fyIdx * FW;
    for (let fxIdx = 0; fxIdx < FW; fxIdx++) {
      const X = baseX + (fxIdx << 1);
      bufFine[rowF + fxIdx] = ruido(X / 6, Y / 6, 53);
    }
  }
  for (let lyBuf = yIni; lyBuf < totalLinhas; lyBuf++) {
    const py = lyBuf, Y = baseY + py - PAD_N, ty = Y >> 4, ly = Y & 15, tyf = Y / 16;
    const rowP = py * PW, rowRgb = lyBuf * n * 3;
    const gy = lyBuf >> 2, fy = (lyBuf & 3) * 0.25, gRow0 = gy * NW, gRow1 = gRow0 + NW;
    const fRow0 = (lyBuf >> 1) * FW, fRow1 = fRow0 + FW, fOddY = (lyBuf & 1) !== 0;
    for (let i = 0; i < n; i++) {
      const px = i + PAD_X, X = baseX + i, tx = X >> 4, lx = X & 15, txf = X / 16;
      const idx = rowP + px, t = bufTipo[idx];
      const gx = i >> 2, fx = (i & 3) * 0.25, i0 = gRow0 + gx, i1 = gRow1 + gx;
      const macro = (bufMacro[i0] + (bufMacro[i0 + 1] - bufMacro[i0]) * fx) * (1 - fy) + (bufMacro[i1] + (bufMacro[i1 + 1] - bufMacro[i1]) * fx) * fy;
      const mid = (bufMid[i0] + (bufMid[i0 + 1] - bufMid[i0]) * fx) * (1 - fy) + (bufMid[i1] + (bufMid[i1 + 1] - bufMid[i1]) * fx) * fy;
      const fxIdx = i >> 1, fi0 = fRow0 + fxIdx, fi1 = fRow1 + fxIdx;
      let fine;
      if ((i & 1) === 0) {
        fine = fOddY ? (bufFine[fi0] + bufFine[fi1]) * 0.5 : bufFine[fi0];
      } else {
        fine = fOddY
          ? (bufFine[fi0] + bufFine[fi0 + 1] + bufFine[fi1] + bufFine[fi1 + 1]) * 0.25
          : (bufFine[fi0] + bufFine[fi0 + 1]) * 0.5;
      }
      const grao = azar(X, Y, 7);
      const bayer = (((X & 1) * 2 + (Y & 1)) * 0.25 - 0.375) * 0.14;
      const pal = CHAO[t] ?? CHAO[0];

      // 3 tons da família com dither ordenado 2×2
      const mixV = mid * 0.65 + macro * 0.35 + bayer;
      let r = pal[1][0], v = pal[1][1], b = pal[1][2];
      if (mixV > 0.60) { r = r * 0.38 + pal[2][0] * 0.62; v = v * 0.38 + pal[2][1] * 0.62; b = b * 0.38 + pal[2][2] * 0.62; }
      else if (mixV < 0.37) { r = r * 0.38 + pal[0][0] * 0.62; v = v * 0.38 + pal[0][1] * 0.62; b = b * 0.38 + pal[0][2] * 0.62; }
      if (fine > 0.72 && grao > 0.88) { r += 9; v += 9; b += 9; }
      else if (fine < 0.28 && grao < 0.12) { r -= 10; v -= 10; b -= 10; }

      if (t === T.agua) {
        const dA = bufDistAgua[idx] * INV_DIST_ESCALA;
        const onda = Math.sin(X * 0.16 + Y * 0.09 + mid * 4.2) * 0.9;
        const dw = dA + onda * 0.65 + bayer * 3;
        const dBrejo = Math.hypot(txf - 80, tyf - 128);
        const wBrejo = dBrejo < 26 ? Math.min(1, (26 - dBrejo) / 10) : 0;

        // Faixas de profundidade (Sea of Stars)
        let wr = 34, wv = 68, wb = 108;
        if (dw < 7.5) { wr = 92; wv = 180; wb = 194; }
        else if (dw < 15) { wr = 60; wv = 134; wb = 164; }
        else if (dw < 26) { wr = 42; wv = 92; wb = 132; }
        const espuma = dA > 0 && dA <= 2.3 + Math.max(0, onda) * 0.8 && fine > 0.25;
        if (espuma) { wr = 218; wv = 244; wb = 242; }

        if (wBrejo > 0) {
          let br = 40, bv = 72, bb = 76;
          if (espuma) { br = 170; bv = 204; bb = 178; }
          else if (dw < 6.5) { br = 76; bv = 128; bb = 112; }
          else if (dw < 13) { br = 54; bv = 96; bb = 92; }
          wr = wr * (1 - wBrejo) + br * wBrejo;
          wv = wv * (1 - wBrejo) + bv * wBrejo;
          wb = wb * (1 - wBrejo) + bb * wBrejo;
        }
        // Sombra suave da margem norte
        if (dA < 8 && py >= 6 && bufTipo[(py - 6) * PW + px] !== T.agua) {
          wr *= 0.74; wv *= 0.72; wb *= 0.84;
        }
        // Brilho horizontal discreto na água
        if (dA > 3.5 && fine > 0.56 && Math.sin(Y * 0.45 + Math.sin(X * 0.09) * 3) > 0.96) {
          wr = wr * 0.45 + 218 * 0.55; wv = wv * 0.45 + 245 * 0.55; wb = wb * 0.45 + 244 * 0.55;
        }
        r = wr; v = wv; b = wb;
      } else if (t === T.terra) {
        const dE = bufDistEstrada[idx] * INV_DIST_ESCALA;
        if (dE <= 3.5) { r *= 0.89; v *= 0.88; b *= 0.84; }
        else if (dE >= 5.5) { r *= 0.94; v *= 0.92; b *= 0.9; }
        if (grao > 0.975 && dE > 2) { r = r * 0.5 + 109; v = v * 0.5 + 99; b = b * 0.5 + 81; }
      } else if (t === T.praca) {
        const f = Y >> 3, stag = (f & 1) * 6, dx = (X + stag) % 12, dy = Y & 7;
        const sidX = Math.floor((X + stag) / 12);
        const stVar = (azar(sidX, f, 17) - 0.5) * 18, stWarm = (azar(sidX, f, 18) - 0.5) * 8;
        r += stVar + stWarm; v += stVar + stWarm * 0.4; b += stVar - stWarm * 0.6;
        const seam = dx === 0 || dy === 0;
        if (seam) { r *= 0.74; v *= 0.70; b *= 0.78; }
        else if (dy === 1) { r += 10; v += 9; b += 7; }
        const dCamp = Math.hypot(X - 80.5 * 16, Y - 79.5 * 16);
        if (Math.abs(dCamp - 28) < 2.2 || Math.abs(dCamp - 54) < 2) { r = r * 0.55 + 224 * 0.45; v = v * 0.55 + 198 * 0.45; b = b * 0.55 + 146 * 0.45; }
        const dPr = bufDistPraca[idx] * INV_DIST_ESCALA;
        if (dPr <= 2.2) { r *= 0.82; v *= 0.80; b *= 0.85; }
        else if (dPr <= 4.5 && seam && fine > 0.55) { r = 104; v = 138; b = 86; }
      } else if (t === T.tabua) {
        if (lx % 5 === 0 || ly === 0 || ly === 15) { r *= 0.66; v *= 0.62; b *= 0.68; }
        else if (lx % 5 === 1) { r += 10; v += 10; b += 10; }
      } else if (t === T.ruina) {
        const rf = Y >> 4, rStag = (rf & 1) * 8, rx = (X + rStag) & 15;
        if ((rx === 0 || ly === 0) && fine > 0.42) { r *= 0.84; v *= 0.81; b *= 0.86; }
        if (macro > 0.64) { r = r * 0.88 + 138 * 0.12; v = v * 0.88 + 130 * 0.12; b = b * 0.88 + 134 * 0.12; }
      } else if (t === T.fenda) {
        // Basalto calmo na arena do Eco do Sino
        const dSino = Math.hypot(txf - 165, tyf - 161.5);
        const calma = Math.max(0.22, Math.min(1, (dSino - 3.5) / 9));
        if ((lx === 0 || ly === 0) && grao > 0.55) { r *= 0.86; v *= 0.86; b *= 0.86; }
        const veio = Math.abs(ruido(X / 15 + 7, Y / 15 - 3, 23) - 0.5);
        if (veio < 0.011 && fine > 0.45 && dSino > 5) {
          const w = 0.52 * calma;
          r = r * (1 - w) + 186 * w; v = v * (1 - w) + 132 * w; b = b * (1 - w) + 92 * w;
        } else if (veio < 0.032 && fine > 0.32) {
          const w = 0.45 * calma;
          r = r * (1 - w) + 116 * w; v = v * (1 - w) + 76 * w; b = b * (1 - w) + 152 * w;
        }
      } else if (ehPenhasco(t)) {
        // Penhasco/Muro esculpido com topo por bioma e face sul sedimentar
        const sulAberto = py + 11 < PH && !ehPenhasco(bufTipo[(py + 11) * PW + px]);
        const sulImm = py + 1 < PH && !ehPenhasco(bufTipo[(py + 1) * PW + px]);
        const norteAberto = py >= 3 && !ehPenhasco(bufTipo[(py - 3) * PW + px]);
        const oesteAberto = px >= 2 && !ehPenhasco(bufTipo[rowP + px - 2]);
        const lesteAberto = px + 2 < PW && !ehPenhasco(bufTipo[rowP + px + 2]);
        const naNeveZona = (txf < 78 && tyf < 44) || (txf > 110 && txf < 144 && tyf > 168);
        const naFendaZona = txf > 142 && tyf > 136;
        const naRuinaZona = txf > 116 && tyf > 95 && !naFendaZona && !naNeveZona;
        const naRochaZona = txf > 68 && txf < 138 && tyf < 60;

        if (sulAberto) {
          if (sulImm) { r = 42; v = 27; b = 51; }
          else {
            const estrato = (ruido(X / 4.5, Y / 10, 19) - 0.5) * (naNeveZona ? 28 : 34);
            const fendaP = ruido(X / 2.6, Y / 14, 29);
            if (t === T.muro) { r = 74 + estrato; v = 64 + estrato; b = 82 + estrato; }
            else if (naNeveZona) { r = 76 + estrato; v = 92 + estrato; b = 122 + estrato; }
            else { r = 86 + estrato; v = 74 + estrato; b = 98 + estrato; }
            const racha = fendaP < 0.24 || (Y % 5 === 0 && fine > 0.45) || (t === T.muro && ((Y % 5 === 0) || ((X + ((Y / 5) | 0) * 5) % 9 === 0)));
            if (racha) { r *= 0.74; v *= 0.70; b *= 0.78; }
          }
        } else {
          // Topo por bioma
          const tex = (mid - 0.5) * 26 + bayer * 14;
          if (t === T.muro) { r = 96 + tex; v = 84 + tex; b = 98 + tex; }
          else if (naNeveZona) { r = 100 + tex; v = 116 + tex; b = 142 + tex; }
          else if (naFendaZona) { r = 86 + tex; v = 66 + tex; b = 104 + tex; }
          else if (naRuinaZona) { r = 116 + tex; v = 104 + tex; b = 108 + tex; }
          else if (naRochaZona) { r = 138 + tex; v = 130 + tex; b = 146 + tex; }
          else { r = 106 + tex; v = 140 + tex; b = 88 + tex; }
          // Borda iluminada no beiral superior da face sul
          if (py + 13 < PH && !ehPenhasco(bufTipo[(py + 13) * PW + px])) { r += 22; v += 20; b += 16; }
          if (norteAberto || oesteAberto || lesteAberto) { r = r * 0.72 + 42 * 0.28; v = v * 0.72 + 27 * 0.28; b = b * 0.72 + 51 * 0.28; }
        }
      } else if (t === T.neve) {
        const ondaN = Math.sin(X * 0.06 + Y * 0.14 + macro * 4.5);
        if (ondaN > 0.55) { r += 8; v += 8; b += 10; }
        else if (ondaN < -0.55) { r -= 12; v -= 8; b -= 2; }
      } else if (t === T.relva) {
        if (grao > 0.968 && mid > 0.42) { r *= 0.82; v *= 0.88; b *= 0.80; }
        else if (grao > 0.9965 && macro > 0.45) { r = 255; v = 246; b = 224; }
        else if (grao < 0.0028 && macro > 0.52) { r = 242; v = 198; b = 92; }
      }

      // Margem úmida na terra que encosta na água
      if (temAgua && t !== T.agua && !ehPenhasco(t) && t !== T.tabua) {
        const dL = bufDistTerra[idx] * INV_DIST_ESCALA;
        if (dL > 0 && dL <= 4.2) {
          const wf = Math.min(1, (4.5 - dL) / 4.5) * 0.16;
          r *= 1 - wf * 1.05; v *= 1 - wf * 0.98; b *= 1 - wf * 0.82;
        }
      }

      // Contato AO suave logo abaixo de penhasco/muro (a sombra projetada longa acompanha o Sol em iluminacao.js)
      if (!ehPenhasco(t) && t !== T.agua && ly < 3 && ehPenhasco(em(tx, ty - 1))) {
        const ao = (3 - ly) * 0.07;
        r = r * (1 - ao) + 42 * ao; v = v * (1 - ao) + 27 * ao; b = b * (1 - ao) + 51 * ao;
      }

      // Anéis de santuário gravados no piso interno das salas de masmorra
      if (salas && !ehPenhasco(t)) {
        for (let sIdx = 0; sIdx < salas.length; sIdx++) {
          const s = salas[sIdx];
          if (tx >= s.X && tx < s.X + s.L && ty >= s.Y && ty < s.Y + s.A) {
            const dc = Math.hypot(txf - (s.X + s.L * 0.5), tyf - (s.Y + s.A * 0.5));
            if (Math.abs(dc - 4.2) < 0.25 || Math.abs(dc - 1.8) < 0.22) {
              const cor = s.id === 'cofre_cinzas' ? [158, 146, 144] : s.id === 'mina_congelada' ? [128, 198, 236] : [124, 162, 102];
              r = r * 0.55 + cor[0] * 0.45; v = v * 0.55 + cor[1] * 0.45; b = b * 0.55 + cor[2] * 0.45;
            }
            break;
          }
        }
      }

      const o = rowRgb + i * 3;
      bufRgb[o] = clampByte(r); bufRgb[o + 1] = clampByte(v); bufRgb[o + 2] = clampByte(b);
    }
  }

  // 4) Reflexo planar da margem na água + saída final no ImageData
  for (let j = 0; j < n; j++) {
    const py = j + PAD_N, rowP = py * PW, rowRgb = py * n * 3, rowOut = j * n * 4;
    for (let i = 0; i < n; i++) {
      const o = rowRgb + i * 3;
      let r = bufRgb[o], v = bufRgb[o + 1], b = bufRgb[o + 2];
      if (temAgua) {
        const idx = rowP + i + PAD_X;
        if (bufTipo[idx] === T.agua) {
          const dA = bufDistAgua[idx] * INV_DIST_ESCALA;
          if (dA >= 2 && dA < 19.2) {
            const dyRef = Math.max(3, Math.min(18, Math.round(dA)));
            const srcPy = py - dyRef * 2;
            if (srcPy >= 0 && bufTipo[srcPy * PW + i + PAD_X] !== T.agua) {
              const fade = Math.max(0, 0.28 * (1 - dyRef / 19));
              const so = srcPy * n * 3 + i * 3;
              r = r * (1 - fade) + bufRgb[so] * fade;
              v = v * (1 - fade) + bufRgb[so + 1] * fade;
              b = b * (1 - fade) + bufRgb[so + 2] * fade;
            }
          }
        }
      }
      const p = rowOut + i * 4;
      d[p] = clampByte(r); d[p + 1] = clampByte(v); d[p + 2] = clampByte(b); d[p + 3] = 255;
    }
  }
  g.putImageData(img, 0, 0);

  // 5) Detalhes soltos, sorteados por casa: sempre os mesmos para todo mundo.
  for (let y = 0; y < TAM_BLOCO; y++) for (let x = 0; x < TAM_BLOCO; x++) {
    const tx = bx * TAM_BLOCO + x, ty = by * TAM_BLOCO + y, t = em(tx, ty), q = azar(tx, ty, 31), ops = DETALHES[t];
    if (!ops || q > ops.chance || [[1, 0], [-1, 0], [0, 1], [0, -1]].some(([a, o]) => em(tx + a, ty + o) !== t)) continue;
    const det = ops.l[Math.floor(azar(tx, ty, 32) * ops.l.length)];
    g.drawImage(det, x * 16 + Math.floor(azar(tx, ty, 33) * (16 - det.width)), y * 16 + Math.floor(azar(tx, ty, 34) * (16 - det.height)));
  }
  return c;
}
export const CORES_MINIMAPA = CHAO.map(c => c[1]);
export { azar, ruido, tela };
