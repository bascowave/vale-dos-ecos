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
const CHAO = [ // [sombra, base, luz]
  ['#7fab55', '#8dba5c', '#a2ca68'], ['#4f8354', '#5b915a', '#6da262'], ['#b98a56', '#cb9c62', '#dbb074'], ['#dcc283', '#ead397', '#f5e3b1'],
  ['#3f86a3', '#4a97b0', '#5ba9bd'], ['#8b8390', '#9a929d', '#aba3ab'], ['#6f6579', '#81778a', '#968c9c'], ['#6f6461', '#82756f', '#958880'],
  ['#4d4148', '#5f5157', '#77686a'], ['#5d7355', '#6b8159', '#7c9263'], ['#bfa788', '#cfb897', '#dcc8a8'], ['#8dba5c', '#8dba5c', '#8dba5c'], ['#8d5c39', '#a26d43', '#b58052'],
  ['#cddbe6', '#e2ecf3', '#f6fafc'], ['#43344f', '#544162', '#6d5377'],
].map(l => l.map(rgb));
const T = { agua: 4, penhasco: 6, muro: 8, praca: 10, tabua: 12, casa: 11, fenda: 14 };
const tufo = (a, b) => sprite(`
a...a..
.a.a..a
.ba.aa.
..bab..`, { a, b });
const florzinha = (c, y) => sprite(`
.c..
cyc.
.c.g
.gg.`, { c, y, g: '#5d9148' });
const seixo = (l, m, e) => sprite(`
.ll...
lmmm.l
.eee.e`, { l, m, e });
const DETALHES = {
  0: { chance: 0.34, l: [tufo('#74a24d', '#639044'), tufo('#74a24d', '#639044'), tufo('#a6cd6e', '#74a24d'), florzinha('#fff6e0', '#f2b63d'), florzinha('#f3a7a0', '#fff6e0')] },
  1: { chance: 0.36, l: [tufo('#477a4e', '#3d6b47'), tufo('#70a666', '#477a4e'), sprite(`
.rrr.
rwrrr
.sss.
..s..`, { s: '#f0dcb8' })] },
  2: { chance: 0.1, l: [seixo('#dfba80', '#b98a56', '#a4774a')] }, 3: { chance: 0.12, l: [seixo('#fbeec6', '#d3b878', '#c0a566')] },
  5: { chance: 0.24, l: [seixo('#b9b1b9', '#857c8a', '#746b7b'), sprite(`
a....
.a.a.
..a..
...aa`, { a: '#857c8a' })] },
  7: { chance: 0.24, l: [seixo('#a3958c', '#665a58', '#574b4c'), seixo('#6f6461', '#5b4f4f', '#4a3f43'), tufo('#8f8468', '#6c6252')] },
  13: { chance: 0.16, l: [seixo('#ffffff', '#b9cbd8', '#a3b7c6'), tufo('#c3d3de', '#a9bdcb')] },
  14: { chance: 0.24, l: [seixo('#886a96', '#544162', '#3c2c48'), sprite(`
..a..
.aAa.
..a..`, { a: '#b868e0', A: '#ffd46c' }), sprite(`
a....
.b.a.
..b..
...aa`, { a: '#9e5b8a', b: '#e4a448' })] },
  9: { chance: 0.36, l: [tufo('#8aa36a', '#566b4c'), tufo('#4f6448', '#43563f'), sprite(`
..b..
..b.b
g.g.b
.gg.g
..gg.`, { b: '#8a5a3a', g: '#8aa36a' })] },
};
export const TAM_BLOCO = 16;
export function pintarBloco(chao, lado, bx, by) {
  const n = TAM_BLOCO * 16, c = tela(n, n), g = c.getContext('2d'), img = g.createImageData(n, n), d = img.data;
  const em = (x, y) => (x < 0 || y < 0 || x >= lado || y >= lado ? T.agua : chao[y * lado + x]);
  const duro = t => t === T.praca || t === T.tabua || t === T.muro || t === T.casa || t === T.penhasco;
  for (let j = 0; j < n; j++) for (let i = 0; i < n; i++) {
    const X = bx * n + i, Y = by * n + j, tx = X >> 4, ty = Y >> 4;
    let t = em(tx, ty);
    if (!duro(t)) {
      const q = em(Math.floor((X + (ruido(X / 5, Y / 5, 1) - 0.5) * 11) / 16), Math.floor((Y + (ruido(X / 5, Y / 5, 2) - 0.5) * 11) / 16));
      if (!duro(q)) t = q;
    }
    if (t === T.casa) t = 0;
    const mancha = ruido(X / 22, Y / 22, 5), grao = azar(X, Y, 7);
    // Manchas suaves, com a borda pontilhada em xadrez; o grão só aparece de vez em quando.
    const pontilha = ((X + Y) & 1) * 0.045, k = mancha + pontilha > 0.66 ? 2 : mancha - pontilha < 0.3 ? 0 : 1;
    const mescla = k === 1 ? 0 : t === 4 ? 0.6 : 0.42;
    let [r, v, b] = CHAO[t][1].map((q, z) => q + (CHAO[t][k][z] - q) * mescla), luz = grao > 0.985 ? 9 : grao < 0.015 ? -9 : 0;
    const lx = X & 15, ly = Y & 15;
    if (t === T.agua) {
      let raso = 0; for (const [a, o] of [[5, 0], [-5, 0], [0, 5], [0, -7]]) if (em((X + a) >> 4, (Y + o) >> 4) !== T.agua) raso++;
      if (raso) { [r, v, b] = raso > 1 || grao > 0.6 ? [132, 200, 203] : [104, 180, 191]; }
      if (em(tx, (Y - 6) >> 4) !== T.agua) { r -= 22; v -= 26; b -= 18; }
    } else if (t === T.praca) { // lajotas
      const f = ty * 2 + (ly >> 3), dx = (X + (f % 2) * 6) % 12, dy = Y % 8; if (dx === 0 || dy === 0) luz = -26; else if (dy === 1) luz = 10;
      luz += (azar(Math.floor((X + (f % 2) * 6) / 12), Y >> 3, 17) - 0.5) * 18;
    } else if (t === T.tabua) { if (lx % 5 === 0) luz = -30; if (ly === 0 || ly === 15) luz = -14; }
    else if (t === 7) { if ((lx === 0 || ly === 0) && grao > 0.25) luz = -20; }
    else if (t === T.fenda) { // basalto vitrificado com veios roxo-âmbar
      const veio = Math.abs(ruido(X / 13 + 7, Y / 13 - 3, 23) - 0.5);
      if (veio < 0.022) { [r, v, b] = [232, 166, 76]; luz = 8; }
      else if (veio < 0.048) { [r, v, b] = [148, 86, 188]; luz = 4; }
      else if ((lx === 0 || ly === 0) && grao > 0.65) luz = -14;
    }
    else if (t === T.penhasco || t === T.muro) { // topo claro e face escura voltada para baixo
      const abaixo = em(tx, ty + 1) !== em(tx, ty);
      if (abaixo && ly > 5) { luz = -34 - (ly - 5) * 2 + (ruido(X / 3, Y / 9, 19) - 0.5) * 34; if (t === T.muro && ((ly - 6) % 5 === 0 || (X + ((ly - 6) / 5 | 0) * 5) % 9 === 0)) luz -= 16; }
      else { if (abaixo && ly === 5) luz = 30; if (em(tx, ty - 1) !== em(tx, ty) && ly < 2) luz = 26; if (em(tx - 1, ty) !== em(tx, ty) && lx < 1) luz = 16; if (em(tx + 1, ty) !== em(tx, ty) && lx > 14) luz = -24; }
    }
    if (t !== T.penhasco && t !== T.muro && t !== T.agua) { const s = em(tx, ty - 1); if ((s === T.penhasco || s === T.muro) && ly < 5) luz -= 30 - ly * 4; }
    const p = (j * n + i) * 4; d[p] = r + luz; d[p + 1] = v + luz; d[p + 2] = b + luz; d[p + 3] = 255;
  }
  g.putImageData(img, 0, 0);
  // Detalhes soltos, sorteados por casa: sempre os mesmos para todo mundo.
  for (let y = 0; y < TAM_BLOCO; y++) for (let x = 0; x < TAM_BLOCO; x++) {
    const tx = bx * TAM_BLOCO + x, ty = by * TAM_BLOCO + y, t = em(tx, ty), q = azar(tx, ty, 31), ops = DETALHES[t];
    if (!ops || q > ops.chance || [[1, 0], [-1, 0], [0, 1], [0, -1]].some(([a, o]) => em(tx + a, ty + o) !== t)) continue;
    const d = ops.l[Math.floor(azar(tx, ty, 32) * ops.l.length)];
    g.drawImage(d, x * 16 + Math.floor(azar(tx, ty, 33) * (16 - d.width)), y * 16 + Math.floor(azar(tx, ty, 34) * (16 - d.height)));
  }
  return c;
}
export const CORES_MINIMAPA = CHAO.map(c => c[1]);
export { azar, tela };
