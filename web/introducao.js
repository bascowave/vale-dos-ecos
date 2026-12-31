// Introdução: cinco quadros contados uma vez a quem acaba de criar o personagem, e de novo a quem pedir na entrada.
// É só imagem: o mundo não para, e o personagem espera na praça, onde nada o ataca. O roteiro está em docs/ROTEIRO-INTRODUCAO.md.
// Os quadros 1 a 4 são pintados aqui, em 320 × 180. No 5 a cortina se abre e quem aparece é o próprio jogo.
import { desenharPessoa, pessoa, poseDe } from './personagem.js';
import { sortear } from './aparencia.js';

// Onde está cada peça em arte/introducao.png: cena, camada e quadro. Cada quadro é [x, y, largura, altura, x na cena, y na cena].
const FOLHA = {
  clareira: {
    anda: [[1358,1065,30,46,152,98],[1500,958,30,47,152,97],[526,1065,30,47,152,97],[1388,1065,30,46,152,98],[556,1065,30,47,152,97],[586,1065,30,47,152,97]],
    ceu: [[0,0,368,180,0,0]],
    chao: [[79,1065,368,58,0,122]],
    eco: [[1032,1299,26,19,142,92],[1383,1299,28,13,139,95],[1491,1134,38,30,140,85],[1457,1134,34,39,168,88],[1007,1299,25,23,177,104],[1517,0,18,26,171,95]],
    frente: [[616,1065,366,47,0,133]],
    golpe: [[447,1065,38,52,142,92],[485,1065,41,49,139,95],[1496,180,25,59,155,85],[0,1134,47,45,155,99],[47,1134,47,45,155,99],[1500,596,34,49,155,95]],
    lascas: [[266,1338,10,7,183,117],[1519,1299,16,11,175,122],[1101,1299,23,16,167,129]],
    longe: [[320,333,368,128,0,52]],
    perto: [[510,180,368,145,0,35]],
    pinheiro: [[1226,180,79,143,164,0],[1305,180,79,143,165,0]] },
  incendio: {
    brasas: [[1068,958,218,69,72,50],[1286,958,214,69,76,36],[842,958,226,75,61,22],[622,958,220,87,64,8],[1280,596,220,110,66,8],[0,958,223,107,64,8],[223,958,231,97,53,20],[1280,717,234,109,52,10]],
    fogo: [[276,1338,79,7,109,119],[0,1065,79,69,109,57],[1395,838,115,104,98,22],[1246,838,149,108,98,18],[1328,333,202,112,65,14],[1280,475,255,115,65,11],[960,838,286,119,34,7],[640,717,320,120,0,6],[688,333,320,121,0,5],[1008,333,320,121,0,5],[0,475,320,121,0,5],[320,475,320,121,0,5],[960,717,320,120,0,6],[640,475,320,121,0,5],[960,475,320,121,0,5],[0,596,320,121,0,5],[320,596,320,121,0,5],[640,596,320,121,0,5],[0,838,320,120,0,6],[960,596,320,121,0,5],[320,838,320,120,0,6],[640,838,320,120,0,6],[0,717,320,121,0,5],[320,717,320,121,0,5]],
    fumaca: [[0,0,0,0,0,0],[656,1299,22,26,147,12],[186,1299,132,33,117,5],[1203,1259,139,39,118,0],[1342,1259,184,39,81,0],[0,1299,186,39,80,0],[263,1134,293,40,20,0],[556,1134,299,40,18,0],[855,1134,302,40,18,0],[1157,1134,300,40,20,0],[0,1179,298,40,22,0],[298,1179,297,40,23,0],[595,1179,299,40,21,0],[894,1179,300,40,20,0],[1194,1179,301,40,19,0],[0,1219,303,40,17,0],[303,1219,303,40,17,0],[606,1219,301,40,19,0],[907,1219,299,40,21,0],[1206,1219,298,40,22,0],[0,1259,299,40,21,0],[299,1259,300,40,20,0],[599,1259,301,40,19,0],[900,1259,303,40,17,0]],
    gente: [[678,1299,14,25,116,122],[1521,180,11,26,110,121],[692,1299,14,25,104,122],[1514,717,11,26,98,121],[706,1299,14,25,92,122],[1525,717,11,26,86,121],[720,1299,14,25,80,122],[1517,1065,11,26,74,121],[734,1299,14,25,180,125],[1504,1219,13,26,187,124],[748,1299,14,25,192,125],[1517,1219,13,26,199,124],[762,1299,14,25,204,125],[441,1299,13,26,211,124],[776,1299,14,25,216,125],[454,1299,13,26,223,124],[467,1299,13,26,94,135],[790,1299,14,25,88,136],[480,1299,13,26,82,135],[804,1299,14,25,76,136],[493,1299,13,26,70,135],[818,1299,14,25,64,136],[506,1299,13,26,58,135],[832,1299,14,25,52,136],[1065,1299,9,18,112,145],[1528,1065,7,19,106,144],[1074,1299,9,18,100,145],[1529,1134,7,19,94,144],[1083,1299,9,18,88,145],[1526,1259,7,19,82,144],[1092,1299,9,18,76,145],[1058,1299,7,19,70,144],[519,1299,13,26,195,139],[846,1299,16,25,198,140],[532,1299,13,26,207,139],[862,1299,16,25,210,140],[545,1299,13,26,219,139],[878,1299,16,25,222,140],[558,1299,13,26,231,139],[894,1299,16,25,234,140],[571,1299,11,26,155,149],[910,1299,14,25,158,150],[582,1299,11,26,167,149],[924,1299,14,25,170,150],[593,1299,11,26,179,149],[938,1299,14,25,182,150],[604,1299,11,26,191,149],[952,1299,14,25,194,150]] },
  praca: {
    eco: [[94,1134,28,44,197,108],[1510,838,24,44,197,108],[122,1134,30,44,197,108],[152,1134,36,44,197,108],[188,1134,40,44,197,108],[228,1134,35,44,197,108]],
    fogueira: [[966,1299,41,25,140,146],[615,1299,41,26,140,145],[359,1299,41,28,140,143],[1495,1179,41,30,140,141],[318,1299,41,30,140,141],[400,1299,41,27,140,144]],
    fundo: [[368,0,320,180,0,0]],
    morador: [[982,1065,38,47,99,108],[1020,1065,40,47,99,108],[1060,1065,46,47,99,108],[1106,1065,51,47,99,108],[1157,1065,51,47,99,108],[1208,1065,51,47,99,108],[1259,1065,33,47,99,108],[1292,1065,33,47,99,108],[1418,1065,33,46,99,109],[1451,1065,33,46,99,109],[1484,1065,33,46,99,109],[1325,1065,33,47,99,108]],
    petalas: [[0,180,132,153,69,13],[380,180,130,150,51,11],[1285,0,127,157,61,9],[1008,0,133,163,65,7],[1141,0,144,160,69,13],[1384,180,112,143,56,11],[260,180,120,152,62,9],[997,180,123,144,67,7],[878,180,119,145,77,13],[1120,180,106,144,70,11],[1412,0,105,154,84,9],[132,180,128,153,60,7]] },
  rua: {
    casas: [[688,0,320,167,0,13]],
    ceu: [[0,333,320,142,0,0]],
    forno: [[133,1338,19,10,156,107],[152,1338,19,10,156,107],[171,1338,19,10,156,107],[0,1338,19,11,156,106],[190,1338,19,10,156,107],[209,1338,19,10,156,107],[228,1338,19,10,156,107],[247,1338,19,10,156,107]],
    fumaca: [[19,1338,22,11,192,2],[41,1338,22,11,195,1],[63,1338,23,11,198,0],[86,1338,23,11,192,2],[1448,1299,24,12,195,0],[109,1338,24,11,198,0],[1472,1299,23,12,193,1],[1495,1299,24,12,196,0]],
    luz: [[454,958,168,88,64,92]],
    pa: [[1124,1299,37,16,122,112],[1161,1299,37,16,125,111],[1198,1299,37,16,128,109],[1235,1299,37,16,131,107],[1411,1299,37,13,131,110],[1272,1299,37,16,128,109],[1309,1299,37,16,125,111],[1346,1299,37,16,122,112]] },
};
const LARGO = 320, ALTO = 180, SEGURO = 180; // SEGURO: o quadrado do meio, que toda tela mostra
const FUNDO = '#160d1c', ECO = '#7fe0c0', TROCA = 350, ESPERA = 6000; // ESPERA: até quando a arte pode demorar antes de se desistir

const folha = new Image(); folha.src = '/arte/introducao.png';
const chegou = folha.decode();

let g = null;
function peca(cena, camada, i = 0, dx = 0) { const [x, y, l, a, px, py] = FOLHA[cena][camada][i]; if (l) g.drawImage(folha, x, y, l, a, px + dx, py, l, a); }

// 1. Três golpes do lenhador; do quarto em diante, quem bate é o eco, sem perder o ritmo.
function clareira(ms, calmo) {
  const n = calmo ? 27 : Math.min(47, Math.floor(ms / 125)), q = n % 6, foi = n >= 18, anda = calmo ? 0 : (ms / 6000) * 48, d = f => -Math.round(anda * f);
  peca('clareira', 'ceu', 0, d(0.25)); peca('clareira', 'longe', 0, d(0.5)); peca('clareira', 'perto', 0, d(0.75)); peca('clareira', 'chao', 0, d(1));
  peca('clareira', 'pinheiro', !foi && q === 3 ? 1 : 0, d(1));
  if (foi) { peca('clareira', 'anda', q, d(1) - (n - 18) * 5); peca('clareira', 'eco', q, d(1)); } else { peca('clareira', 'golpe', q, d(1)); if (q > 2) peca('clareira', 'lascas', q - 3, d(1)); }
  peca('clareira', 'frente', 0, d(1));
}
// 2. A pá leva a massa e traz o pão.
function rua(ms, calmo) {
  const q = calmo ? 3 : Math.floor(ms / 167) % 8;
  peca('rua', 'ceu'); peca('rua', 'casas'); peca('rua', 'forno', q); peca('rua', 'luz'); peca('rua', 'pa', q); peca('rua', 'fumaca', q);
}
// 3. O fogo cresce por dois segundos e não para mais: do desenho 16 ao 23 ele queima em ciclo, sempre no auge. A gente corre e não volta.
const FOGE = [-1, 1, -1, -1, 1, 1]; // para que lado vai cada um
function incendio(ms, calmo) {
  const n = calmo ? 20 : Math.floor(ms / 125), q = n < 24 ? n : 16 + n % 8, f = Math.min(1, (1 + n * 0.6) / 8);
  peca('rua', 'ceu'); peca('incendio', 'fumaca', q); peca('rua', 'casas'); peca('rua', 'luz');
  for (const [y, a, alfa] of [[45, 81, 0.08 + 0.16 * f], [126, 25, 0.12 + 0.24 * f], [151, 15, 0.07 + 0.24 * f], [166, 14, 0.02 + 0.24 * f]]) { g.fillStyle = `rgba(232,97,43,${alfa})`; g.fillRect(0, y, LARGO, a); }
  peca('incendio', 'fogo', q); FOGE.forEach((lado, k) => peca('incendio', 'gente', k * 8 + n % 8, lado * 48 * Math.floor(n / 8)));
  peca('incendio', 'brasas', n % 8);
}
// 4. O morador varre, o eco aparece e repete, e o dono para e fica olhando.
function praca(ms, calmo) {
  const n = calmo ? 40 : Math.floor(ms / 125), q = n % 6;
  peca('praca', 'fundo'); peca('praca', 'fogueira', q); peca('praca', 'morador', n < 30 ? q : 6 + q);
  g.globalAlpha = Math.min(1, Math.max(0, (n - 11) / 6)); peca('praca', 'eco', q); g.globalAlpha = 1;
  peca('praca', 'petalas', n % 12);
}

// falas: [a partir de quantos ms, texto]. `seco`: troca sem escurecer, porque a rua é a mesma.
const QUADROS = [
  { dura: 6000, pinta: clareira, falas: [[700, 'No vale, o que se repete fica.']] },
  { dura: 6000, pinta: rua, seco: true, falas: [[500, 'Uma cidade viveu disso.'], [2200, 'O pão assava sem padeiro acordado.']] },
  { dura: 8000, pinta: incendio, falas: [[300, 'Uma noite, o fogo também ficou.'], [3500, 'A cidade queimou sete vezes.']] },
  { dura: 7000, pinta: praca, falas: [[500, 'Quem saiu vivo fez um trato:'], [2800, 'todo eco tem dono.']] },
  { dura: 6500, falas: [[500, 'Agora é você quem chega.'], [2400, 'A terra decora o seu passo.']] },
];
// Quadro 5, em ms: chega andando, a pegada do meio do caminho acende, o Eco se levanta dela e se desfaz no jogo.
const ANDA = [300, 1500], ACENDE = 1600, LEVANTA = [2300, 3500], DESFAZ = [5400, 6300];
const entre = (v, [a, b]) => Math.min(1, Math.max(0, (v - a) / (b - a)));

/** Toca a introdução. `J`: o estado do jogo. `chaoEm(x, y)`: o tipo de chão da casa. `aoFim` é chamado uma vez, acabando ou pulando. */
export function criarIntroducao(J, { calmo, chaoEm, aoFim }) {
  const tela = document.createElement('canvas'), texto = document.createElement('p'), pular = document.createElement('button'), d = document.createElement('dialog');
  d.id = 'intro'; d.setAttribute('aria-label', 'Introdução'); tela.setAttribute('aria-hidden', 'true'); texto.setAttribute('aria-live', 'polite');
  pular.type = 'button'; pular.className = 'fino'; pular.textContent = 'Pular'; d.append(tela, texto, pular);
  const c = tela.getContext('2d'); let i = -1, ms = 0, ditas = 0, antes = 0, laco = 0, vivo = true, vista = LARGO, palco = null, ecos = new Map();

  /** O maior múltiplo inteiro que cabe, em pixels da tela. As laterais podem sobrar para fora; o quadrado do meio, não. */
  function medir() {
    const dpr = devicePixelRatio || 1, k = Math.max(1, Math.floor(Math.min(innerWidth, innerHeight - Math.min(160, innerHeight * 0.3)) * dpr / SEGURO));
    vista = Math.min(LARGO, 2 * Math.floor(innerWidth * dpr / k / 2)); tela.width = vista; tela.height = ALTO; tela.style.width = `${vista * k / dpr}px`; tela.style.height = `${ALTO * k / dpr}px`;
  }
  function parar() {
    if (!vivo) return; vivo = false; cancelAnimationFrame(laco); removeEventListener('resize', medir); removeEventListener('keydown', tecla, true);
    document.body.classList.remove('em-intro'); d.close(); d.remove(); aoFim();
  }
  function ir(n) {
    if (n >= QUADROS.length || (n === 4 && !J.mundo)) { parar(); return; }
    i = n; ms = 0; ditas = 0; texto.replaceChildren(); d.classList.toggle('no-vale', n === 4); if (n === 4) palco = montarPalco();
  }
  function passo(t) {
    laco = requestAnimationFrame(passo); ms += Math.min(100, Math.max(0, t - antes)); antes = t; // com a aba escondida, a história espera
    if (ms >= QUADROS[i].dura) { ir(i + 1); if (!vivo) return; }
    const q = QUADROS[i];
    while (ditas < q.falas.length && (calmo || ms >= q.falas[ditas][0])) { const s = document.createElement('span'); s.textContent = q.falas[ditas++][1]; texto.append(s, ' '); }
    if (!q.pinta) return;
    g = c; g.imageSmoothingEnabled = false; g.setTransform(1, 0, 0, 1, -(LARGO - vista) / 2, 0); q.pinta(ms, calmo);
    const entra = QUADROS[i - 1]?.seco ? 1 : ms / TROCA, sai = q.seco ? 1 : (q.dura - ms) / TROCA, claro = Math.min(1, entra, sai);
    if (claro < 1) { g.globalAlpha = 1 - claro; g.fillStyle = FUNDO; g.fillRect(0, 0, LARGO, ALTO); g.globalAlpha = 1; }
  }
  // Na captura: enquanto a introdução toca, nenhuma tecla chega ao jogo.
  function tecla(e) {
    if (e.key === 'Tab' || e.ctrlKey || e.metaKey || e.altKey) return;
    e.stopImmediatePropagation(); if (e.repeat) { e.preventDefault(); return; }
    if (['Escape', 'Enter', ' '].includes(e.key)) { e.preventDefault(); parar(); } else if (e.key === 'ArrowRight' && i >= 0) { e.preventDefault(); ir(i + 1); }
  }

  // ---------- quadro 5: dentro do jogo ----------
  /** Quem chega, onde para e de que lado vem. Na entrada ainda não há personagem: vem alguém sorteado. */
  function montarPalco() {
    const eu = J.ent.get(J.id), { x, y } = onde(), M = J.mundo;
    const livre = (a, b) => !new Set([4, 6, 8, 11]).has(chaoEm(a, b)) && !M.estruturas.some(s => s.x === a && s.y === b) && !(M.cenario ?? []).some(s => (s.x === a || s.x + 1 === a) && s.y === b)
      && !M.casas.some(k => a >= k.x && a < k.x + k.l && b >= k.y && b < k.y + k.a) && ![...J.ent.values()].some(e => e.i !== J.id && Math.round(e.px) === a && Math.round(e.py) === b);
    const lado = [-1, 1].find(s => livre(x + s, y) && livre(x + 2 * s, y)) ?? [-1, 1].find(s => livre(x + s, y)) ?? -1;
    return { x, y, lado, a: eu?.a ?? sortear(), eq: { arma: eu ? eu.q[0] : 'espada_treino', armadura: eu?.q[1] } };
  }
  function onde() { const eu = J.ent.get(J.id); if (eu) return { x: eu.x, y: eu.y }; const v = J.mundo.lugares.find(l => l.id === 'vila'); return { x: v.x, y: v.y + 2 }; }
  /** O mesmo boneco, visto pela luz do eco: claro vira claro, escuro vira fundo. */
  function fantasma(q) {
    if (ecos.has(q)) return ecos.get(q);
    const o = pessoa(palco.a, palco.eq, q), e = document.createElement('canvas'); e.width = o.width; e.height = o.height;
    const x = e.getContext('2d'); x.drawImage(o, 0, 0);
    const im = x.getImageData(0, 0, o.width, o.height), p = im.data;
    for (let k = 0; k < p.length; k += 4) { if (!p[k + 3]) continue; const l = (p[k] * 0.3 + p[k + 1] * 0.59 + p[k + 2] * 0.11) / 255; [p[k], p[k + 1], p[k + 2]] = l < 0.2 ? [63, 159, 133] : l > 0.62 ? [195, 248, 231] : [127, 224, 192]; }
    x.putImageData(im, 0, 0); ecos.set(q, e); return e;
  }
  const noVale = () => vivo && i === 4 && !!palco;
  /** O centro da câmera, o tempo todo: assim o chão da praça já está pronto quando a cortina abre. */
  function camera() { if (!vivo || !J.mundo) return null; const { x, y } = noVale() ? palco : onde(); return { x: x * 16 + 8, y: y * 16 + 4 }; }
  function noChao(j, X, Y, Z) {
    if (!noVale()) return; const { x, y, lado } = palco, andou = calmo ? 1 : entre(ms, ANDA), some = 1 - entre(ms, DESFAZ);
    for (let k = 0; k < 4; k++) { // as pegadas: a do meio é a que fica
      const f = (k + 0.5) / 4, forte = k === 2; if (andou < f) continue;
      const brilho = forte ? 0.55 + 0.45 * entre(ms, [ACENDE, LEVANTA[0]]) : 0.35 * (1 - entre(ms, [ACENDE, LEVANTA[1]])); if (brilho * some <= 0) continue;
      const cx = X(x + lado * (forte ? 1 : 2 * (1 - f))) + 8 * Z, cy = Y(y) + (k % 2 ? 15 : 13) * Z; j.globalAlpha = brilho * some; j.fillStyle = ECO;
      if (forte) { const r = entre(ms, [ACENDE, LEVANTA[0]]); j.globalAlpha *= 0.4; j.beginPath(); j.ellipse(cx, cy, (3 + 8 * r) * Z, (1.5 + 3 * r) * Z, 0, 0, 7); j.fill(); j.globalAlpha = brilho * some; }
      j.fillRect(cx - 2 * Z, cy - Z, 3 * Z, 2 * Z); j.fillRect(cx + (lado < 0 ? 2 : -4) * Z, cy - Z, Z, Z);
    }
    j.globalAlpha = 1;
  }
  /** Quem chega, para entrar na fila de desenho do jogo no lugar do personagem parado. */
  function quemChega(t) {
    if (!noVale()) return null; const { x, y, lado, a, eq } = palco, f = calmo ? 1 : entre(ms, ANDA), anda = f > 0 && f < 1;
    const esconde = e => e.i === J.id || (e.k === 'j' && Math.round(e.py) === y && (Math.round(e.px) - x) * lado >= 0 && (Math.round(e.px) - x) * lado <= 2); // e quem estiver parado no caminho
    return { z: y + 0.02, esconde, f: (j, X, Y, Z, sombra) => { const px = X(x + lado * 2 * (1 - f)), py = Y(y); sombra(px + 8 * Z, py + 14.5 * Z, 6); desenharPessoa(j, a, eq, poseDe(t, { anda, calmo }), px, py, Z, lado > 0); } };
  }
  function noAr(j, t, X, Y, Z) {
    if (!noVale()) return; const sobe = calmo ? 1 : entre(ms, LEVANTA), some = 1 - entre(ms, DESFAZ); if (!sobe || !some) return;
    const { x, y, lado } = palco, e = fantasma(poseDe(t, { calmo, fase: 2 }).q), l = e.width, pe = 36, h = Math.ceil(pe * sobe); // os pés ficam na linha 36 do quadro de 48
    j.save(); j.globalAlpha = 0.85 * some; j.imageSmoothingEnabled = false; j.translate(X(x + lado) + (lado > 0 ? 8 + l / 2 : 8 - l / 2) * Z, Y(y) - 20 * Z); if (lado > 0) j.scale(-1, 1);
    j.drawImage(e, 0, 0, l, h, 0, (pe - h) * Z, l * Z, h * Z); j.restore(); // sai do chão inteiro, da cabeça aos pés
  }

  d.addEventListener('cancel', e => { e.preventDefault(); parar(); }); pular.addEventListener('click', e => { e.stopPropagation(); parar(); });
  d.addEventListener('click', () => { if (i >= 0) ir(i + 1); }); // um toque na imagem passa ao próximo quadro
  addEventListener('resize', medir); addEventListener('keydown', tecla, true);
  document.body.append(d); document.body.classList.add('em-intro'); d.showModal(); pular.focus({ preventScroll: true }); medir();
  Promise.race([chegou, new Promise((_, nao) => { setTimeout(nao, ESPERA); })]).then(() => { if (!vivo) return; ir(0); antes = performance.now(); laco = requestAnimationFrame(passo); }, parar);
  return { parar, camera, noChao, quemChega, noAr, noVale };
}
