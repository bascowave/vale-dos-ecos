// Wiki: lê os mesmos dados do jogo (wiki.json) e desenha cada verbete com a arte e o mapa de verdade.
import { CORES_MINIMAPA, CRIATURA, ESTRUTURA, RECURSO, TAM_BLOCO, casa, desenharCardume, desenharFogueira, iconeUrl, pintarBloco, tela } from './pintura.js';
import { animacao, desenharQuadro, folhasProntas, quadroDe, retratoAnimado } from './animacao.js';
import { carregarObras, chaoSobObras, desenharCasa, naNeve } from './construcoes.js';
import { renderizarMapaBase } from './mapa_arte.js';
import { el } from './dom.js';
import { busto, desenharPessoa, poseDe } from './personagem.js';

const HEROI = [1, 1, 6, 4, 2, 0, 0, 1, 1]; // aparência de quem luta nas cenas do bestiário

const $ = s => document.querySelector(s);
const calmo = matchMedia('(prefers-reduced-motion: reduce)').matches;
const num = (n, casas = 0) => n.toLocaleString('pt-BR', { maximumFractionDigits: casas });
const seg = ms => `${num(ms / 1000, 1)} s`;
const espera = ms => (ms >= 120_000 ? `${num(ms / 60_000, 1)} min` : seg(ms));
const faixa = (a, b) => (a === b ? num(a) : `${num(a)} a ${num(b)}`);
const plural = (n, um, varios) => `${num(n)} ${n === 1 ? um : varios}`;
const limpo = s => s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase();
const maiuscula = s => s[0].toUpperCase() + s.slice(1);

let D, chao, chaoVisto, casas, mini;
const SECOES = [
  ['jogar', 'Como jogar'], ['historia', 'História'], ['bestiario', 'Bestiário'], ['natureza', 'Natureza'], ['comidas', 'Comidas'],
  ['equipamentos', 'Equipamentos'], ['materiais', 'Materiais'], ['lugares', 'Lugares'], ['agente', 'Agente de IA'],
];
const secaoDoItem = i => ({ comida: 'comidas', equipamento: 'equipamentos' })[D.itens[i].tipo] ?? 'materiais';
const ESTACAO = { forja: 'na forja', bancada: 'na bancada', fogueira: 'na fogueira' };

// ---------- cenas: um pedaço do mapa com quem vive ali ----------
const blocos = new Map();
function bloco(bx, by) { const k = `${bx},${by}`; let c = blocos.get(k); if (!c) blocos.set(k, c = pintarBloco(chaoVisto, D.lado, bx, by)); return c; }
const livre = (x, y) => x >= 0 && y >= 0 && x < D.lado && y < D.lado && ![4, 6, 8, 11].includes(chao[y * D.lado + x]);
let ocupado, seres;

/** Escolhe, entre os pontos onde a coisa existe, o que dá a melhor vista (e onde cabe a demonstração do golpe). */
function melhorPonto(pontos, espaco = 0) {
  const conta = {}; for (const p of pontos) conta[p[2]] = (conta[p[2]] ?? 0) + 1;
  let melhor = null, nota = -Infinity;
  for (const [x, y, l] of pontos) for (const lado of [1, -1]) {
    let n = conta[l] / pontos.length * 3 + (lado > 0 ? 0.1 : 0);
    for (let k = 1; k <= espaco; k++) if (!livre(x + k * lado, y) || ocupado.has(`${x + k * lado},${y}`)) n -= 4;
    let verdes = 0;
    for (let dy = -2; dy <= 2; dy++) for (let dx = -4; dx <= 4; dx++) {
      if (!dx && !dy) continue; const k = `${x + dx},${y + dy}`;
      if (ocupado.has(k)) { verdes++; if (dy > 0 && Math.abs(dx) <= 1) n -= 3; } // árvore na frente esconde a cena
      if (seres.has(k)) n -= Math.abs(dx) <= 1 && Math.abs(dy) <= 1 ? 3 : -0.5;
      if (!livre(x + dx, y + dy)) n -= 0.12;
    }
    n += Math.min(verdes, 5) * 0.5;
    if (n > nota) { nota = n; melhor = { x, y, lado }; }
  }
  return melhor;
}

const ativas = new Set(); // cenas animadas da página atual
let fila = [], rodando = false;
const vigia = new IntersectionObserver(l => { for (const e of l) { e.target.visivel = e.isIntersecting; if (e.isIntersecting && !e.target.pintada) { fila.push(e.target); escoar(); } } }, { rootMargin: '200px' });
/** Uma cena por quadro: pintar o chão custa caro, e a página não pode travar. */
function escoar() { if (rodando) return; rodando = true; const passo = () => { const c = fila.shift(); if (!c) { rodando = false; return; } if (c.isConnected) c.pintar(performance.now()); requestAnimationFrame(passo); }; requestAnimationFrame(passo); }
const medidor = new ResizeObserver(l => { for (const e of l) if (e.target.pintada) e.target.pintar(performance.now()); });
function quadro(t) { requestAnimationFrame(quadro); for (const c of ativas) if (!c.isConnected) ativas.delete(c); else if (c.visivel && c.pintada) c.pintar(t); }

/** `luta` põe um aventureiro na cena e repete o golpe especial da criatura. */
function cena(centro, rotulo, { zoom = 3, foco = null, animar = false, luta = null, desce = 0 } = {}) {
  const cv = el('canvas', { class: 'cena', role: 'img', ariaLabel: rotulo });
  cv.pintar = t => {
    const r = devicePixelRatio || 1, W = Math.round(cv.clientWidth * r), H = Math.round(cv.clientHeight * r); if (!W || !H) return;
    if (cv.width !== W || cv.height !== H) { cv.width = W; cv.height = H; }
    const g = cv.getContext('2d'), Z = Math.max(1, Math.round(zoom * r)); cv.pintada = true; g.imageSmoothingEnabled = false;
    const ox = Math.round(W / 2 - (centro.x + 0.5) * 16 * Z), oy = Math.round(H / 2 - ((centro.y + 0.4) * 16 - desce) * Z), X = x => ox + Math.round(x * 16 * Z), Y = y => oy + Math.round(y * 16 * Z), B = TAM_BLOCO * 16 * Z;
    for (let by = Math.floor(-oy / B); by * B + oy < H; by++) for (let bx = Math.floor(-ox / B); bx * B + ox < W; bx++) g.drawImage(bloco(bx, by), bx * B + ox, by * B + oy, B, B);
    const x0 = -ox / 16 / Z - 2, x1 = x0 + W / 16 / Z + 4, y0 = -oy / 16 / Z - 2, y1 = y0 + H / 16 / Z + 5, dentro = (x, y) => x > x0 && x < x1 && y > y0 && y < y1;
    const sombra = (x, y, l) => { g.fillStyle = '#2a1b3340'; g.beginPath(); g.ellipse(x, y, l * Z, l * 0.42 * Z, 0, 0, 7); g.fill(); };
    const figura = (img, x, y, pulo = 0, vira = false) => { const l = img.width * Z, h = img.height * Z, px = x + Math.round((8 - img.width / 2) * Z), py = y + (16 - img.height - pulo) * Z; g.save(); if (vira) { g.translate(px + l, py); g.scale(-1, 1); g.drawImage(img, 0, 0, l, h); } else g.drawImage(img, px, py, l, h); g.restore(); };
    const bicho = (tipo, x, y, vira, avanco = 0, aviso = null, bate = Infinity) => { const folha = animacao(tipo); if (folha) { sombra(X(x) + 8 * Z, Y(y) + 14.5 * Z, folha.sombra); desenharQuadro(g, folha, quadroDe(folha, t, { aviso, golpe: bate, fase: x, calmo }), X(x), Y(y), Z, vira); return; } const img = CRIATURA[tipo], pulo = tipo === 'gosma' ? Math.round(Math.abs(Math.sin(t / 420 + x))) : Math.sin(t / 520 + x * 2) > 0.55 ? 1 : 0; sombra(X(x) + 8 * Z, Y(y) + 14.5 * Z, img.width * 0.36); figura(img, X(x) + avanco * Z, Y(y), calmo ? 0 : pulo, vira); };
    const golpe = luta && lutar(luta, foco, centro.lado, t);

    if (golpe?.area) {
      const { x, y, raio, f, estouro } = golpe.area, l = (raio * 2 + 1) * 16 * Z, a = X(x - raio), b = Y(y - raio), k = l * f;
      g.fillStyle = estouro ? '#fff0c8b0' : '#e0402c48'; g.fillRect(a, b, l, l); if (!estouro) { g.fillStyle = '#e0402c70'; g.fillRect(a + (l - k) / 2, b + (l - k) / 2, k, k); }
      g.strokeStyle = '#ff7a5c'; g.lineWidth = Z; g.strokeRect(a + Z / 2, b + Z / 2, l - Z, l - Z);
    }
    const coisas = [];
    for (const k of casas) if (dentro(k.x + k.l, k.y + k.a) || dentro(k.x, k.y)) coisas.push([k.y + k.a - 0.6, () => desenharCasa(g, k, X(k.x), Y(k.y), Z)]);
    for (const s of D.estruturas) if (dentro(s.x, s.y)) coisas.push([s.y, () => { sombra(X(s.x) + 8 * Z, Y(s.y) + 14 * Z, 8); if (s.tipo === 'fogueira') desenharFogueira(g, X(s.x), Y(s.y), Z, t); else if (s.aparencia) desenharPessoa(g, s.aparencia, {}, poseDe(t, { fase: s.x + s.y, calmo }), X(s.x), Y(s.y), Z); else { const i = ESTRUTURA[s.tipo]; g.drawImage(i, X(s.x), Y(s.y) - (16 - Math.min(16, i.height)) * Z, i.width * Z, i.height * Z); } }]);
    for (const [tipo, l] of Object.entries(D.ondeRecursos)) for (const [x, y] of l) if (dentro(x, y)) coisas.push([y, () => {
      if (tipo.startsWith('cardume')) return desenharCardume(g, tipo, X(x), Y(y), Z, t, x, y);
      const i = RECURSO[tipo][0]; sombra(X(x) + 8 * Z, Y(y) + 14 * Z, i.height > 16 ? 9 : 6); figura(i, X(x), Y(y));
    }]);
    for (const [tipo, l] of Object.entries(D.ondeCriaturas)) for (const [x, y] of l) if (dentro(x, y)) {
      const principal = foco && x === foco.x && y === foco.y; if (golpe && !principal && Math.abs(y - foco.y) < 2 && Math.abs(x - foco.x) < 6) continue; // deixa o palco livre
      coisas.push([y, () => bicho(tipo, x, y, principal ? centro.lado < 0 : x % 2 > 0, principal ? golpe?.avanco ?? 0 : 0, principal ? golpe?.aviso : null, principal ? golpe?.golpe : Infinity)]);
    }
    if (golpe) coisas.push([foco.y + 0.01, () => {
      const p = golpe.heroi, x = X(p.x), y = Y(foco.y);
      sombra(x + 8 * Z, y + 14.5 * Z, 6); if (p.ferido) g.filter = 'brightness(1.9)'; desenharPessoa(g, HEROI, { arma: 'espada_ferro', armadura: 'cota_ferro' }, poseDe(t, { anda: p.anda && !calmo, ferido: p.ferido ? 0 : Infinity, calmo }), x, y, Z, p.x > foco.x !== !!p.anda && !p.volta); g.filter = 'none';
      if (p.veneno) for (let k = 0; k < 3; k++) { const f = (t / 900 + k / 3) % 1; g.fillStyle = `rgba(182,227,106,${1 - f})`; g.fillRect(x + (3 + k * 4) * Z, y + (4 - f * 9) * Z, 2 * Z, 2 * Z); }
    }]);
    coisas.sort((a, b) => a[0] - b[0]); for (const c of coisas) c[1]();
    if (golpe?.flecha !== undefined) {
      const s = centro.lado, x = X(foco.x + (golpe.heroi.x - foco.x) * golpe.flecha) + 8 * Z, y = Y(foco.y) + 7 * Z;
      for (const [cor, l] of [['#2a1b33', 2.4], ['#ffe2a8', 1]]) { g.strokeStyle = cor; g.lineWidth = l * Z; g.beginPath(); g.moveTo(x - 5 * s * Z, y); g.lineTo(x + 3 * s * Z, y); g.stroke(); }
    }
  };
  vigia.observe(cv); medidor.observe(cv); if (animar && !calmo) ativas.add(cv);
  return cv;
}

/** Onde está cada um no instante t da demonstração. Os tempos e tamanhos são os do jogo. */
function lutar(c, foco, lado, t) {
  if (c.pancada) {
    const { aviso, raio, onde } = c.pancada, casaDele = foco.x + lado, alvo = onde === 'si' ? foco.x : casaDele, fora = alvo + lado * (raio + 1);
    const INI = 1100, REACAO = 350, total = INI + aviso + 2000; if (calmo) return { heroi: { x: fora }, area: { x: alvo, y: foco.y, raio, f: 0.6 }, aviso: { passou: aviso * 0.6, dura: aviso } };
    const q = t % total, anda = (de, dur) => Math.min(1, Math.max(0, (q - de) / dur)), dist = Math.abs(fora - casaDele), saida = anda(INI + REACAO, dist * 200), volta = anda(INI + aviso + 900, dist * 220);
    const area = q > INI && q < INI + aviso + 160 ? { x: alvo, y: foco.y, raio, f: Math.min(1, (q - INI) / aviso), estouro: q > INI + aviso } : null;
    return { area, aviso: q > INI ? { passou: q - INI, dura: aviso } : null, avanco: q > INI + aviso && q < INI + aviso + 160 ? 3 * lado : 0, heroi: { x: casaDele + (fora - casaDele) * (saida - volta), anda: (saida > 0 && saida < 1) || (volta > 0 && volta < 1), volta: volta > 0 && volta < 1 } };
  }
  const q = calmo ? 90 : t % 1800, x = foco.x + lado * (c.alcance ? c.alcance - 1 : 1);
  if (c.alcance) return { golpe: q, heroi: { x, ferido: q > 220 && q < 330 }, flecha: q < 220 ? q / 220 : undefined, avanco: q < 120 ? -lado : 0 };
  return { golpe: q, heroi: { x, ferido: !calmo && q < 110, veneno: true }, avanco: q < 160 ? 3 * lado : 0 };
}

const palco = c => (c.pancada ? c.pancada.raio + (c.pancada.onde === 'si' ? 1 : 2) : c.alcance ? c.alcance - 1 : c.veneno ? 1 : 0);
const cenaDoBicho = (id, op = {}) => { const c = D.criaturas[id], p = melhorPonto(D.ondeCriaturas[id], palco(c)), l = op.luta ? palco(c) / 2 * p.lado : 0; return cena({ ...p, x: p.x + l }, `${c.nome} em seu ambiente`, { ...op, foco: p, desce: (animacao(id)?.acima ?? 0) * (op.luta ? 0.65 : 0.5) }); };
const cenaDoRecurso = (id, op) => cena(melhorPonto(D.ondeRecursos[id]), `${D.recursos[id].nome} no vale`, op);

// ---------- peças de texto ----------
const HREF = { bicho: id => `#/bicho/${id}`, recurso: id => `#/recurso/${id}`, item: id => `#/item/${id}`, lugar: id => `#/lugar/${id}` };
const urls = new Map();
function figuraUrl(tipo, id) {
  if (tipo === 'item') return iconeUrl(id);
  if (tipo === 'recurso' && id.startsWith('cardume')) return iconeUrl(D.recursos[id].item);
  const k = tipo + id; if (!urls.has(k)) urls.set(k, (tipo === 'bicho' ? (animacao(id) ? retratoAnimado(animacao(id)) : CRIATURA[id]) : tipo === 'recurso' ? RECURSO[id][0] : ESTRUTURA[id]).toDataURL()); return urls.get(k);
}
const img = (tipo, id, classe = 'ic') => el('img', { class: classe, src: figuraUrl(tipo, id), alt: '' });
/** Figura de quem atende ou do posto: gente aparece de rosto, como no mapa. */
const figuraDe = s => { if (!s.aparencia) return img('estrutura', s.tipo); const c = busto(s.aparencia, '', 16); c.className = 'ic'; c.setAttribute('aria-hidden', 'true'); return c; };
const nomeDe = (tipo, id) => ({ bicho: D.criaturas, recurso: D.recursos, item: D.itens })[tipo][id].nome;
const link = (tipo, id) => el('a', { href: HREF[tipo](id) }, tipo === 'lugar' ? D.lugares.find(l => l.id === id).nome : nomeDe(tipo, id));
const linha = (tipo, id, fim) => el('li', {}, img(tipo, id), link(tipo, id), el('span', { class: 'fim' }, fim));
const secao = (titulo, ...f) => el('section', {}, el('h2', {}, titulo), ...f);
const fatos = l => el('dl', {}, l.filter(Boolean).flatMap(([a, b]) => [el('dt', {}, a), el('dd', {}, b)]));
const abertura = (titulo, texto) => el('div', { class: 'abertura' }, el('h1', {}, titulo), el('p', {}, texto));
const migalha = s => el('p', { class: 'migalha' }, el('a', { href: `#/${s}` }, SECOES.find(q => q[0] === s)[1]));
const comVirgulas = l => l.flatMap((x, i) => (i ? [i === l.length - 1 ? ' e ' : ', ', x] : [x]));
function vizinhos(tipo, lista, id) {
  const i = lista.indexOf(id), v = (k, r) => (lista[k] ? el('div', {}, el('span', { class: 'fraco' }, r + ' '), link(tipo, lista[k])) : null);
  return el('nav', { class: 'vizinhos', ariaLabel: 'Outros verbetes' }, v(i - 1, 'Antes:'), v(i + 1, 'Depois:'));
}

function desenharMini() { const c = tela(mini.width, mini.height), g = c.getContext('2d'); g.imageSmoothingEnabled = false; g.drawImage(mini, 0, 0, c.width, c.height); return [c, g]; }
function onde(pontos, rotulo) {
  const [c, g] = desenharMini(), S = c.width / D.lado; c.className = 'onde'; c.setAttribute('role', 'img'); c.setAttribute('aria-label', rotulo); g.globalAlpha = 0.45; g.fillStyle = '#2a1b33'; g.fillRect(0, 0, c.width, c.height); g.globalAlpha = 1;
  for (const [cor, l] of [['#2a1b33', 16], ['#ffd27a', 10]]) { g.fillStyle = cor; for (const [x, y] of pontos) g.fillRect(x * S + S / 2 - l / 2, y * S + S / 2 - l / 2, l, l); }
  return c;
}
function ondeEncontrar(pontos, nome) {
  const conta = new Map(); for (const p of pontos) conta.set(p[2], (conta.get(p[2]) ?? 0) + 1);
  return secao('Onde encontrar', onde(pontos, `Mapa do vale com os pontos de ${nome}`), el('ul', { class: 'lista' }, [...conta].sort((a, b) => b[1] - a[1]).map(([l, n]) => el('li', {}, l < 0 ? 'Campo aberto' : link('lugar', D.lugares[l].id), el('span', { class: 'fim' }, plural(n, 'ponto', 'pontos'))))));
}

// ---------- verbetes ----------
const temperamento = c => (c.agressivo ? el('span', { class: 'perigo' }, 'Ataca primeiro') : el('span', { class: 'calmo' }, 'Pacífico'));
function golpes(c) {
  const l = [], g = (t, d) => l.push(el('li', {}, el('strong', {}, t), d));
  if (c.pancada) g('Golpe no chão', `Marca uma área de ${c.pancada.raio * 2 + 1} por ${c.pancada.raio * 2 + 1} casas ${c.pancada.onde === 'si' ? 'em volta de si' : 'em volta de quem ataca'} e bate ${seg(c.pancada.aviso)} depois, com ${num(c.pancada.forca, 1)} vezes a força normal. Saia do vermelho antes que ele encha.`);
  if (c.veneno) g('Veneno', `Cada golpe tem ${num(c.veneno.chance * 100)}% de chance de envenenar: ${num(c.veneno.dano)} de dano por segundo, durante ${c.veneno.vezes} segundos. Só poção de vida, tônico de arnica e elixir do sal cortam o efeito: entrar na vila não adianta.`);
  if (c.alcance) g('Ataque à distância', `Acerta a até ${c.alcance} casas. Paredes, árvores e pedras barram o tiro, então use-as para chegar perto.`);
  if (c.bando) g('Bando', `Quando apanha, chama os iguais que estiverem a até ${c.bando} casas. Atraia um de cada vez para longe dos outros.`);
  if (c.invoca) g('Reforços', ['Chama ajuda ', plural(c.invoca.em.length, 'vez', 'vezes'), ' durante a luta: até ', String(c.invoca.quantos), ' por vez de ', link('bicho', c.invoca.tipo), ', se houver algum por perto.']);
  if (c.troca) g('Muda de alvo', `Escolhe outra pessoa do grupo a cada ${seg(c.troca)}. Todo mundo precisa levar cura.`);
  if (c.furia) g('Fúria', `Depois de ${seg(c.furia.apos)} de luta, passa a bater com ${num(c.furia.forca, 1)} vezes a força.`);
  if (!l.length) l.push(el('li', {}, 'Só o ataque comum, sem truques.'));
  return el('ul', { class: 'golpes' }, l);
}
function verBicho(id) {
  const c = D.criaturas[id], b = D.textos.bichos[id], demo = palco(c) > 0, tipo = c.chefe ? 'Chefe' : b.classe === 'fauna' ? 'Fauna' : 'Monstro';
  const legenda = c.pancada ? `Demonstração: a área enche em ${seg(c.pancada.aviso)}, o mesmo tempo do jogo.` : c.alcance ? 'Demonstração: o tiro atravessa o campo livre.' : c.veneno ? 'Demonstração: as bolhas verdes são o veneno agindo.' : null;
  return { titulo: c.nome, secao: 'bestiario', nos: [migalha('bestiario'), abertura(c.nome, b.texto),
    el('figure', {}, cenaDoBicho(id, { zoom: c.chefe ? 2 : 4, animar: true, luta: demo ? c : null }), legenda && el('figcaption', {}, legenda)),
    el('div', { class: 'verbete' },
      el('div', { class: 'corpo' }, secao('Como luta', golpes(c), c.agressivo && !c.chefe && el('p', { class: 'fraco' }, `Deixa de atacar primeiro quem chega ao nível ${c.nivel + 4} de combate.`)),
        secao('O que deixa ao cair', el('ul', { class: 'lista' }, c.saque.map(s => linha('item', s.item, `${num(s.chance * 100)}% de chance, ${faixa(s.min, s.max)}`)), el('li', {}, 'Ouro', el('span', { class: 'fim' }, faixa(...c.ouro)))))),
      el('div', { class: 'corpo' }, el('div', { class: 'ficha' }, fatos([['Nível', num(c.nivel)], ['Tipo', tipo], ['Temperamento', temperamento(c)], ['Vida', num(c.vida)], ['Ataque', num(c.ataque)], ['Defesa', num(c.defesa)], ['Velocidade', `${num(1000 / c.passo, 1)} casas/s`], ['Experiência', num(c.xp)], ['Volta em', espera(c.renasce)]])), ondeEncontrar(D.ondeCriaturas[id], c.nome))),
    vizinhos('bicho', Object.keys(D.criaturas), id)] };
}
function verRecurso(id) {
  const r = D.recursos[id];
  return { titulo: r.nome, secao: 'natureza', nos: [migalha('natureza'), abertura(r.nome, D.textos.natureza[id]), el('figure', {}, cenaDoRecurso(id, { zoom: 4, animar: true })),
    el('div', { class: 'verbete' }, el('div', { class: 'corpo' }, secao('O que dá', el('ul', { class: 'lista' }, linha('item', r.item, `até ${r.cargas} antes de esgotar`))), usos(r.item)),
      el('div', { class: 'corpo' }, el('div', { class: 'ficha' }, fatos([['Perícia', D.pericias[r.pericia]], ['Nível', num(r.nivel)], ['Tempo sem ferramenta', seg(r.tempo)], ['Experiência', num(r.xp)], ['Volta em', espera(r.renasce)]])), ondeEncontrar(D.ondeRecursos[id], r.nome))),
    vizinhos('recurso', Object.keys(D.recursos), id)] };
}
function usos(id) {
  const l = Object.entries(D.receitas).filter(([, r]) => id in r.ingredientes);
  return l.length ? secao('Serve para fazer', el('ul', { class: 'lista' }, l.map(([k, r]) => linha('item', k, `usa ${r.ingredientes[id]}`)))) : null;
}
const PERICIA_DO_SLOT = { arma: 'combate', armadura: 'combate', machado: 'corte', picareta: 'mineracao', vara: 'pesca', foice: 'coleta' };
const efeito = i => (i.ataque ? `+${i.ataque} de ataque` : i.defesa ? `+${i.defesa} de defesa` : i.rapidez ? `${num(i.rapidez * 100)}% mais rápido` : '');
/** Preços do momento, buscados no jogo. Se não vierem, a seção não aparece. */
function noMercado(id) {
  const s = secao('No mercado agora'); s.hidden = true; const fato = (t, v) => el('li', {}, t, el('span', { class: 'fim' }, v));
  fetch('/mercado.json').then(r => r.json()).then(({ precos, resumo }) => {
    const r = resumo[id] ?? {}, ouro = n => `${num(n, 1)} de ouro`; s.hidden = false;
    s.append(el('ul', { class: 'lista' }, fato('Jogadores vendem a partir de', r.venda ? ouro(r.venda) : 'ninguém vende'), fato('Encomendas pagam até', r.compra ? ouro(r.compra) : 'ninguém procura'),
      fato('Média em 7 dias', r.volume ? `${ouro(r.media)}, ${plural(r.volume, 'unidade', 'unidades')}` : 'sem negócios'), fato('Iara paga', ouro(precos[id]))));
  }).catch(() => {});
  return s;
}
function verItem(id) {
  const i = D.itens[id], r = D.receitas[id], fontes = Object.entries(D.recursos).filter(([, q]) => q.item === id), quem = Object.entries(D.criaturas).filter(([, c]) => c.saque.some(s => s.item === id)), s = secaoDoItem(id);
  const iguais = Object.keys(D.itens).filter(k => secaoDoItem(k) === s);
  return { titulo: i.nome, secao: s, nos: [migalha(s), el('div', { class: 'titulo-item' }, el('div', { class: 'moldura' }, img('item', id, 'ic grande')), abertura(i.nome, D.textos.coisas[id])),
    el('div', { class: 'verbete' }, el('div', { class: 'corpo' },
      r && secao('Como fazer', el('p', {}, maiuscula(ESTACAO[r.estacao]), `, com Ofício ${r.nivel}. Os materiais podem estar na mochila ou no cofre.`), el('ul', { class: 'lista' }, Object.entries(r.ingredientes).map(([k, n]) => linha('item', k, `${n}`)), r.ouro && el('li', {}, 'Taxa da oficina', el('span', { class: 'fim' }, `${num(r.ouro)} de ouro`)))),
      (fontes.length > 0 || quem.length > 0 || i.loja) && secao(r ? 'Outras formas de conseguir' : 'Como conseguir', el('ul', { class: 'lista' }, fontes.map(([k, q]) => linha('recurso', k, `${D.pericias[q.pericia]} ${q.nivel}`)), quem.map(([k, c]) => { const q = c.saque.find(z => z.item === id); return linha('bicho', k, `${num(q.chance * 100)}% de chance, ${faixa(q.min, q.max)}`); }), i.loja && el('li', {}, figuraDe(D.estruturas.find(s => s.tipo === 'mercadora')), el('span', {}, 'Iara, a mercadora, na ', link('lugar', 'vila')), el('span', { class: 'fim' }, `${num(i.loja)} de ouro`)))),
      usos(id), noMercado(id)),
    el('div', { class: 'ficha' }, fatos([i.cura && ['Cura', `${num(i.cura)} de vida`], i.tipo === 'comida' && ['Corta veneno', i.antidoto ? 'Sim' : 'Não'], i.slot && ['Efeito', efeito(i)], i.slot && ['Exige', i.nivel ? `${D.pericias[PERICIA_DO_SLOT[i.slot]]} ${i.nivel}` : 'Nada'], ['Iara paga até', `${num(i.preco)} de ouro`]]))),
    vizinhos('item', iguais, id)] };
}
const quemAtende = s => { const n = D.estruturas.find(q => q.servico === s.tipo && q !== s && (q.tipo === 'npc' || q.quadro === 'vila')); return n ? ` Quem atende: ${n.nome}, ${n.papel.toLowerCase()}.` : ''; };
function verLugar(id) {
  const k = D.lugares.findIndex(l => l.id === id), l = D.lugares[k], aqui = o => Object.entries(o).map(([t, p]) => [t, p.filter(q => q[2] === k).length]).filter(q => q[1]).sort((a, b) => b[1] - a[1]);
  const bichos = aqui(D.ondeCriaturas), plantas = aqui(D.ondeRecursos), pontos = plural;
  return { titulo: l.nome, secao: 'lugares', nos: [migalha('lugares'), abertura(l.nome, l.descricao), el('figure', { class: 'vista' }, cena(l, `Vista de ${l.nome}`, { zoom: 2, animar: true })),
    el('div', { class: 'verbete' }, el('div', { class: 'corpo' },
      D.textos.lugares?.[id] && secao('O que se conta', el('p', {}, D.textos.lugares[id])),
      id === 'vila' && secao('Serviços', el('ul', { class: 'lista' }, D.estruturas.filter(s => !s.quadro && s.tipo !== 'npc').map(s => el('li', {}, s.tipo === 'fogueira' ? img('item', 'lambari_assado') : figuraDe(s), el('div', {}, el('strong', {}, s.nome), el('p', { class: 'fraco' }, D.textos.servicos[s.tipo] + quemAtende(s))))))),
      D.vilarejos[id] && secao('O que se pede no quadro', el('p', {}, `${D.vilarejos[id].quem} cuida do quadro: “${D.vilarejos[id].saudacao}”`), el('p', { class: 'fraco' }, 'Aparecem até três contratos por dia, um de cada tamanho, sorteados entre os mais avançados que o seu nível alcança.'), el('ul', { class: 'lista' }, D.vilarejos[id].pedidos.map(q => linha(q.tipo === 'cacar' ? 'bicho' : 'item', q.alvo, q.tipo === 'cacar' ? 'caça' : 'entrega')))),
      bichos.length > 0 && secao('Quem vive aqui', el('ul', { class: 'lista' }, bichos.map(([t, n]) => linha('bicho', t, `nível ${D.criaturas[t].nivel}, ${pontos(n, 'ponto', 'pontos')}`)))),
      plantas.length > 0 && secao('O que se coleta', el('ul', { class: 'lista' }, plantas.map(([t, n]) => linha('recurso', t, `${D.pericias[D.recursos[t].pericia]} ${D.recursos[t].nivel}, ${pontos(n, 'ponto', 'pontos')}`))))),
    el('div', { class: 'ficha' }, fatos([['Nível indicado', l.nivel.replace('-', ' a ')], (id === 'vila' || l.vilarejo) && ['Perigo', el('span', { class: 'calmo' }, 'Nenhum')]]), onde([[l.x, l.y]], `Posição de ${l.nome} no mapa`))),
    vizinhos('lugar', D.lugares.map(q => q.id), id)] };
}

// ---------- seções ----------
const cartaoBicho = id => { const c = D.criaturas[id]; return el('a', { href: HREF.bicho(id) }, cenaDoBicho(id, c.chefe ? { zoom: 2 } : {}), el('div', { class: 'legenda' }, el('h3', {}, c.nome), el('span', { class: 'fraco' }, `nível ${c.nivel}`)), temperamento(c)); };
const tabela = (cab, linhas) => el('div', { class: 'rolagem' }, el('table', {}, el('thead', {}, el('tr', {}, cab.map(c => el('th', { scope: 'col' }, c)))), el('tbody', {}, linhas.map(l => el('tr', {}, l.map(c => el('td', {}, c)))))));
const celulaItem = id => el('span', { class: 'nome' }, img('item', id), link('item', id));
const doTipo = (...t) => Object.keys(D.itens).filter(k => t.includes(D.itens[k].tipo));
function origem(id) {
  const l = []; if (D.receitas[id]) l.push(`${maiuscula(D.receitas[id].estacao)}, Ofício ${D.receitas[id].nivel}`); if (D.itens[id].loja) l.push(`Iara, ${D.itens[id].loja} de ouro`);
  for (const [k, r] of Object.entries(D.recursos)) if (r.item === id) l.push(link('recurso', k)); for (const [k, c] of Object.entries(D.criaturas)) if (c.saque.some(s => s.item === id)) l.push(link('bicho', k));
  return l.length > 2 ? [...comVirgulas(l.slice(0, 2)).map(x => (x === ' e ' ? ', ' : x)), ` e mais ${l.length - 2}`] : comVirgulas(l);
}
function blocoCodigo(texto) {
  const copiar = async ev => {
    try { await navigator.clipboard.writeText(texto); ev.target.textContent = 'Copiado'; }
    catch { ev.target.textContent = 'Selecione e copie'; }
  };
  return el('div', { class: 'codigo' }, el('pre', {}, texto), el('button', { class: 'copiar', type: 'button', onclick: copiar }, 'Copiar'));
}
function guiaAgente() {
  const url = `${location.origin}/mcp`;
  const cmdClaudeCode = `claude mcp add --transport http vale-dos-ecos ${url} --header "Authorization: Bearer SUA_CHAVE"`;
  const cfgMcpRemote = JSON.stringify({
    mcpServers: {
      'vale-dos-ecos': {
        command: 'npx',
        args: ['-y', 'mcp-remote', url, '--header', 'Authorization:${AUTH_HEADER}'], // sem espaço: o Claude Desktop no Windows corrompe argumentos com espaços
        env: { AUTH_HEADER: 'Bearer SUA_CHAVE' },
      },
    },
  }, null, 2);
  const cfgPonteLocal = JSON.stringify({
    mcpServers: {
      'vale-dos-ecos': {
        command: 'go',
        args: ['-C', 'CAMINHO/DO/PROJETO', 'run', './cmd/ponte'],
        env: { VALE_CHAVE: 'SUA_CHAVE', VALE_URL: url },
      },
    },
  }, null, 2);
  const cfgHttpCliente = JSON.stringify({
    mcpServers: {
      'vale-dos-ecos': {
        url,
        headers: { Authorization: 'Bearer SUA_CHAVE' },
      },
    },
  }, null, 2);
  const cfgVsCode = JSON.stringify({
    servers: {
      'vale-dos-ecos': {
        type: 'http',
        url,
        headers: { Authorization: 'Bearer SUA_CHAVE' },
      },
    },
  }, null, 2);
  return [
    abertura('Conectar um Agente de IA', 'Conecte seu assistente por MCP para jogar com o seu personagem no mesmo mundo e com as mesmas regras. O modelo planeja e o servidor executa sem gastar tokens, inclusive com o navegador fechado (por até 12 h).'),
    el('section', { class: 'guia' },
      el('h2', {}, '1. Gerar a chave no jogo'),
      el('ol', {},
        el('li', {}, 'Entre no jogo pelo navegador e abra o painel ', el('strong', {}, 'Eco'), ' (tecla ', el('code', {}, 'E'), ').'),
        el('li', {}, 'Vá na aba ', el('strong', {}, 'Agente de IA'), ' e confirme que a opção ', el('strong', {}, 'Permitir que o agente controle o personagem'), ' está marcada.'),
        el('li', {}, 'Clique em ', el('strong', {}, 'Gerar chave'), ' e copie a chave ', el('code', {}, 'eco_...'), ' na hora — ela aparece uma única vez. Gerar outra revoga a anterior automaticamente.'),
      ),
    ),
    el('section', { class: 'guia' },
      el('h2', {}, '2. Configurar o cliente MCP'),
      el('p', {}, 'Substitua ', el('code', {}, 'SUA_CHAVE'), ' pela chave gerada no passo anterior. O endereço MCP deste servidor é ', el('code', {}, url), '.'),
      el('h3', {}, 'ChatGPT e outros aplicativos com OAuth'),
      el('p', {}, 'Não precisam de chave. Crie um conector MCP com o endereço ', el('code', {}, url), ' e escolha OAuth. Uma página do jogo pede seu personagem e mostra o que o aplicativo quer; dá para permitir só ver, sem jogar. Desconecte quando quiser em ', el('strong', {}, 'Eco → Agente de IA'), '. Isso só funciona em servidores que ligaram essa entrada: se o aplicativo não achar como entrar, use a chave.'),
      el('h3', {}, 'Claude Code (Streamable HTTP)'),
      el('p', {}, 'Rode no terminal:'),
      blocoCodigo(cmdClaudeCode),
      el('h3', {}, 'Claude Desktop (sem clonar o repositório)'),
      el('p', {}, 'O Claude Desktop fala MCP por stdio. A forma mais simples, inclusive para servidores online, é usar ', el('code', {}, 'mcp-remote'), ' no ', el('code', {}, 'claude_desktop_config.json'), ' (requer Node.js instalado):'),
      blocoCodigo(cfgMcpRemote),
      el('p', {}, 'Troque a chave só em ', el('code', {}, 'env'), ' e deixe o cabeçalho em ', el('code', {}, 'args'), ' sem espaço: no Windows, o Claude Desktop corrompe argumentos com espaços.'),
      el('h3', {}, 'Claude Desktop (com a ponte local do repositório)'),
      el('p', {}, 'Se você já tem o repositório local e Go 1.27+, pode usar ', el('code', {}, 'cmd/ponte'), '. Informe ', el('code', {}, 'VALE_URL'), ' se o servidor não estiver em ', el('code', {}, 'http://localhost:3737/mcp'), ' (fora de ', el('code', {}, 'localhost'), ', exige ', el('code', {}, 'https://'), '; use ', el('code', {}, 'VALE_PERMITIR_HTTP=1'), ' apenas para testes em rede local isolada):'),
      blocoCodigo(cfgPonteLocal),
      el('h3', {}, 'Cursor e Windsurf (Streamable HTTP)'),
      el('p', {}, 'Adicione no arquivo de configuração MCP (', el('code', {}, '.cursor/mcp.json'), ' ou configuração do Windsurf):'),
      blocoCodigo(cfgHttpCliente),
      el('h3', {}, 'VS Code / GitHub Copilot (Streamable HTTP)'),
      el('p', {}, 'Adicione em ', el('code', {}, '.vscode/mcp.json'), ':'),
      blocoCodigo(cfgVsCode),
    ),
    el('section', { class: 'guia' },
      el('h2', {}, '3. Dar o primeiro comando'),
      el('p', {}, 'Depois de reiniciar ou recarregar o cliente MCP, basta pedir ao agente em linguagem natural. O próprio servidor já envia as instruções iniciais no handshake.'),
      el('ul', {},
        el('li', {}, '“Jogue no Vale dos Ecos: observe minha situação, junte cobre, faça uma espada melhor e cumpra meus contratos.”'),
        el('li', {}, '“Confira o mercado da vila, venda o que estiver em excesso na mochila e amplie o espaço quando tiver ouro.”'),
      ),
    ),
    el('section', { class: 'guia' },
      el('h2', {}, 'Controle humano e segurança'),
      el('ul', {},
        el('li', {}, 'A intenção e cada passo do plano do agente aparecem na barra lateral do jogo.'),
        el('li', {}, 'Andar ou clicar no mapa pausa o plano e bloqueia ações do agente até você clicar em ', el('strong', {}, 'Devolver'), '.'),
        el('li', {}, 'Você pode desmarcar ', el('strong', {}, 'Permitir que o agente controle o personagem'), ' ou clicar em ', el('strong', {}, 'Revogar'), ' a qualquer momento em ', el('strong', {}, 'Eco → Agente de IA'), '.'),
      ),
    ),
    el('section', { class: 'guia' },
      el('h2', {}, 'Solução de problemas'),
      el('ul', {},
        el('li', {}, el('strong', {}, 'Erro 401 (não autorizado): '), 'a chave está incorreta, foi revogada ou você gerou uma nova (só a última chave gerada fica ativa). Confirme também o prefixo ', el('code', {}, 'Bearer '), ' no cabeçalho ', el('code', {}, 'Authorization'), '.'),
        el('li', {}, el('strong', {}, 'Erro 429 (muitas requisições): '), 'o limite é de 240 chamadas por minuto por conta. Peça ao agente para usar ', el('code', {}, 'executar_plano'), ' e ', el('code', {}, 'aguardar'), ' em vez de consultar ', el('code', {}, 'observar'), ' em loop.'),
        el('li', {}, el('strong', {}, 'Agente conectado mas não age: '), 'verifique se ', el('strong', {}, 'Permitir que o agente controle o personagem'), ' está marcado e se o topo da tela não mostra “Você, no lugar do agente” (clique em ', el('strong', {}, 'Devolver'), ').'),
        el('li', {}, el('strong', {}, 'Claude Desktop não conecta a servidor online: '), 'ao usar ', el('code', {}, 'cmd/ponte'), ', defina ', el('code', {}, 'VALE_URL'), ' com o endereço ', el('code', {}, '/mcp'), ' em ', el('code', {}, 'https://'), ' (sem ela, a ponte tenta ', el('code', {}, 'http://localhost:3737/mcp'), '; fora de ', el('code', {}, 'localhost'), ', ', el('code', {}, 'http://'), ' é recusado sem ', el('code', {}, 'VALE_PERMITIR_HTTP=1'), ' em rede local isolada). Ou prefira ', el('code', {}, 'npx -y mcp-remote'), '.'),
        el('li', {}, el('strong', {}, 'Erro ao rodar cmd/ponte: '), 'a ponte em Go exige ', el('strong', {}, 'Go 1.27 ou mais novo'), '.'),
        el('li', {}, el('strong', {}, 'Servidor público sem HTTPS: '), 'clientes MCP e a própria segurança da chave exigem HTTPS fora de ', el('code', {}, 'localhost'), '.'),
      ),
    ),
  ];
}
const PAGINAS = {
  jogar: () => [abertura('Como jogar', 'O que você precisa saber para começar. O resto se aprende andando.'),
    ...(D.textos.jogar ?? []).map(c => el('section', { class: 'capitulo', id: 'jogar-' + c.id }, el('h2', {}, c.titulo), c.texto.map(p => el('p', {}, p)), c.id === 'agente' && el('p', {}, el('a', { href: '#/agente' }, 'Passo a passo para conectar'))))],
  historia: () => [abertura('A história do vale', 'O que se conta na praça. O resto, cada um descobre andando.'),
    ...(D.textos.historia ?? []).map((c, n) => el('section', { class: 'capitulo', id: 'historia-' + n }, el('h2', {}, c.titulo), c.texto.map(p => el('p', {}, p)), c.regras && el('ol', { class: 'trato' }, c.regras.map(r => el('li', {}, r)))))],
  bestiario() {
    const ids = Object.keys(D.criaturas), de = f => el('div', { class: 'cenas' }, ids.filter(f).map(cartaoBicho)), b = D.textos.bichos;
    return [abertura('Bestiário', 'Todas as criaturas do vale, das mais fracas às mais fortes, cada uma no lugar onde vive.'), secao('Fauna', de(k => b[k].classe === 'fauna' && !D.criaturas[k].chefe)), secao('Monstros', de(k => b[k].classe === 'monstro' && !D.criaturas[k].chefe)), secao('Chefes', el('p', { class: 'fraco' }, 'Sozinho não dá. Reúna um grupo antes de ir.'), de(k => D.criaturas[k].chefe))];
  },
  natureza: () => [abertura('Natureza', 'Árvores, minérios, peixes e ervas. Tudo se esgota e volta a crescer depois de um tempo.'), ...[['corte', 'Árvores'], ['mineracao', 'Minérios'], ['pesca', 'Peixes'], ['coleta', 'Ervas e flores']].map(([p, t]) => secao(t, el('div', { class: 'cenas' }, Object.entries(D.recursos).filter(([, r]) => r.pericia === p).map(([k, r]) => el('a', { href: HREF.recurso(k) }, cenaDoRecurso(k), el('div', { class: 'legenda' }, el('h3', {}, r.nome), el('span', { class: 'fraco' }, `${D.pericias[p]} ${r.nivel}`)))))))],
  comidas: () => [abertura('Comidas e poções', 'O que comer no meio da luta. Só as poções cortam veneno.'), tabela(['Comida', 'Cura', 'Corta veneno', 'Como conseguir'], doTipo('comida').sort((a, b) => D.itens[a].cura - D.itens[b].cura).map(k => [celulaItem(k), num(D.itens[k].cura), D.itens[k].antidoto ? el('span', { class: 'calmo' }, 'Sim') : 'Não', origem(k)]))],
  equipamentos: () => [abertura('Equipamentos', 'Peças fabricadas se gastam com o uso: depois de 60% rendem cada vez menos e, em 100%, quebram e se perdem. A forja da vila conserta.'), ...[['arma', 'Espadas'], ['armadura', 'Armaduras'], ['machado', 'Machados'], ['picareta', 'Picaretas'], ['vara', 'Varas'], ['foice', 'Foices']].map(([s, t]) => secao(t, tabela(['Peça', D.pericias[PERICIA_DO_SLOT[s]], 'Efeito', 'Como conseguir'], doTipo('equipamento').filter(k => D.itens[k].slot === s).map(k => [celulaItem(k), num(D.itens[k].nivel ?? 1), efeito(D.itens[k]), origem(k)]))))],
  materiais: () => [abertura('Materiais', 'O que se colhe, se tira das criaturas e se funde na forja. O preço cai quando muita gente vende a mesma coisa.'), ...[['recurso', 'Da natureza'], ['material', 'De criaturas e da forja'], ['trofeu', 'Troféus']].map(([t, n]) => secao(n, tabela(['Material', 'Iara paga até', 'De onde vem'], doTipo(t).map(k => [celulaItem(k), num(D.itens[k].preco), origem(k)]))))],
  lugares: () => [abertura('Lugares', 'Da vila aos picos. Quanto mais longe da praça, mais perigoso.'), ...D.lugares.map(l => el('a', { class: 'faixa', href: HREF.lugar(l.id) }, cena(l, `Vista de ${l.nome}`, { zoom: 2 }), el('div', { class: 'legenda' }, el('h2', {}, l.nome), el('span', { class: 'fraco' }, `nível ${l.nivel.replace('-', ' a ')}`)), el('p', {}, l.descricao)))],
  agente: guiaAgente,
};
function inicio() {
  const [c] = desenharMini(); c.setAttribute('aria-hidden', 'true');
  const tiras = { bestiario: Object.keys(D.criaturas).filter(k => !D.criaturas[k].chefe).map(k => ['bicho', k]), natureza: Object.keys(D.recursos).filter(k => RECURSO[k]).map(k => ['recurso', k]), comidas: doTipo('comida').map(k => ['item', k]), equipamentos: ['espada_ferro', 'cota_ferro', 'machado_ferro', 'picareta_ferro', 'vara_ferro', 'foice_ferro', 'espada_lua', 'espada_estelar', 'espada_eco'].map(k => ['item', k]), materiais: ['madeira_pinho', 'minerio_ferro', 'barra_lua', 'couro', 'presa', 'nucleo', 'osso', 'coroa', 'badalo_sino'].map(k => ['item', k]) };
  const total = { bestiario: plural(Object.keys(D.criaturas).length, 'criatura', 'criaturas'), natureza: plural(Object.keys(D.recursos).length, 'recurso', 'recursos'), comidas: plural(doTipo('comida').length, 'receita e compra', 'comidas e poções'), equipamentos: plural(doTipo('equipamento').length, 'peça', 'peças'), materiais: plural(doTipo('recurso', 'material', 'trofeu').length, 'material', 'materiais') };
  return [abertura('Wiki do Vale', 'Tudo o que vive, cresce e se fabrica no Vale dos Ecos. Os números são os mesmos que o jogo usa.'),
    el('p', {}, 'Chegou agora? Veja ', el('a', { href: '#/jogar' }, 'como jogar'), ' ou ', el('a', { href: '#/historia' }, 'leia a história do vale'), '. Tem um assistente de IA? ', el('a', { href: '#/agente' }, 'Conecte-o ao seu personagem'), '.'),
    el('div', { class: 'indice' }, el('div', { class: 'mundo' }, c, D.lugares.map(l => el('a', { class: l.vilarejo ? 'vilarejo' : '', href: HREF.lugar(l.id), style: `left:${l.x / D.lado * 100}%;top:${l.y / D.lado * 100}%` }, l.nome, !l.vilarejo && el('span', {}, `nível ${l.nivel.replace('-', ' a ')}`)))),
      el('nav', { class: 'portas', ariaLabel: 'Seções' }, Object.keys(tiras).map(s => el('a', { href: `#/${s}` }, el('div', { class: 'legenda' }, el('h2', {}, SECOES.find(q => q[0] === s)[1]), el('span', { class: 'fraco' }, total[s])), el('div', { class: 'tira' }, tiras[s].map(([t, k]) => img(t, k, ''))))))) ];
}

// ---------- navegação e busca ----------
const VERBETE = { bicho: [verBicho, id => Object.hasOwn(D.criaturas, id)], recurso: [verRecurso, id => Object.hasOwn(D.recursos, id)], item: [verItem, id => Object.hasOwn(D.itens, id)], lugar: [verLugar, id => D.lugares.some(l => l.id === id)] };
function mostrar(titulo, atual, nos) {
  ativas.clear(); fila = []; vigia.disconnect(); medidor.disconnect();
  document.title = titulo ? `${titulo} · Wiki do Vale dos Ecos` : 'Wiki do Vale dos Ecos';
  for (const a of $('#secoes').children) if (a.hash === `#/${atual}`) { a.setAttribute('aria-current', 'page'); a.scrollIntoView({ block: 'nearest', inline: 'nearest' }); } else a.removeAttribute('aria-current');
  $('#pagina').replaceChildren(...nos.filter(Boolean));
  for (const c of document.querySelectorAll('.cena')) { vigia.observe(c); medidor.observe(c); }
}
function rota(primeira) {
  const [, a = '', b] = location.hash.split('/'); $('#busca').value = '';
  let p; const animadas = () => { for (const c of document.querySelectorAll('figure .cena')) if (!calmo) ativas.add(c); };
  if (!a) mostrar('', '', inicio());
  else if (Object.hasOwn(PAGINAS, a)) mostrar(SECOES.find(s => s[0] === a)[1], a, PAGINAS[a]());
  else if (Object.hasOwn(VERBETE, a) && VERBETE[a][1](b)) { p = VERBETE[a][0](b); mostrar(p.titulo, p.secao, p.nos); animadas(); }
  else mostrar('Página não encontrada', '', [abertura('Essa página não existe', 'O endereço pode ter mudado. Use a busca ou volte ao início.'), el('p', {}, el('a', { href: '#/' }, 'Ir para o início'))]);
  if (!primeira) { scrollTo(0, 0); $('#pagina').focus({ preventScroll: true }); }
  if (b && Object.hasOwn(PAGINAS, a)) document.getElementById(`${a}-${b}`)?.scrollIntoView();
}
function buscar() {
  const q = limpo($('#busca').value.trim()); if (!q) return rota(true);
  const tudo = [...Object.entries(D.criaturas).map(([k, c]) => ['bicho', k, c.nome, `Criatura, nível ${c.nivel}`]), ...Object.entries(D.recursos).map(([k, r]) => ['recurso', k, r.nome, `${D.pericias[r.pericia]} ${r.nivel}`]), ...Object.entries(D.itens).map(([k, i]) => ['item', k, i.nome, SECOES.find(s => s[0] === secaoDoItem(k))[1]]), ...D.lugares.map(l => ['lugar', l.id, l.nome, `Lugar, nível ${l.nivel.replace('-', ' a ')}`])];
  const x = D.textos, textoDe = { bicho: k => x.bichos[k]?.texto ?? '', recurso: k => x.natureza[k], item: k => x.coisas[k], lugar: k => `${x.lugares[k]} ${D.lugares.find(l => l.id === k).descricao}` };
  for (const c of x.jogar ?? []) tudo.push(['pagina', `jogar/${c.id}`, c.titulo, 'Como jogar', c.texto.join(' ')]);
  tudo.push(['pagina', 'agente', 'Conectar um agente de IA', 'Guia', 'agente inteligência artificial mcp chave claude desktop code cursor windsurf vs code copilot erro 401 429']);
  (x.historia ?? []).forEach((c, n) => tudo.push(['pagina', `historia/${n}`, c.titulo, 'História', [...c.texto, ...(c.regras ?? [])].join(' ')]));
  // Primeiro o que tem a palavra no nome; depois, onde o texto fala dela.
  const peso = r => (limpo(r[2]).startsWith(q) ? 3 : limpo(r[2]).includes(q) ? 2 : q.length > 2 && limpo(r[4] ?? textoDe[r[0]](r[1]) ?? '').includes(q) ? 1 : 0);
  const achados = tudo.map(r => [peso(r), r]).filter(r => r[0]).sort((a, b) => b[0] - a[0] || (b[1][0] === 'pagina') - (a[1][0] === 'pagina')).map(r => r[1]);
  mostrar('Busca', '', [el('div', { class: 'abertura' }, el('h1', {}, 'Busca'), el('p', { role: 'status' }, achados.length ? plural(achados.length, 'resultado', 'resultados') : 'Nada encontrado. Tente uma parte menor da palavra.')), achados.length > 0 && el('ul', { class: 'lista' }, achados.map(([t, k, n, d]) => (t === 'pagina' ? el('li', {}, el('a', { href: `#/${k}` }, n), el('span', { class: 'fim' }, d)) : t === 'lugar' ? el('li', {}, link(t, k), el('span', { class: 'fim' }, d)) : linha(t, k, d))))]);
}

for (const [id, nome] of SECOES) $('#secoes').append(el('a', { href: `#/${id}` }, nome));
try {
  const r = await fetch('/wiki.json'); if (!r.ok) throw new Error(r.status); D = await r.json(); await Promise.all([folhasProntas, carregarObras()]);
  chao = Uint8Array.from(atob(D.chao), c => c.charCodeAt(0)); chaoVisto = chaoSobObras(chao, D.lado, D.casas); casas = D.casas.map(k => ({ ...k, img: casa(k.l, k.a, k.cor, naNeve(chao, D.lado, k)) }));
  ocupado = new Set(Object.values(D.ondeRecursos).flat().map(p => `${p[0]},${p[1]}`)); seres = new Set(Object.values(D.ondeCriaturas).flat().map(p => `${p[0]},${p[1]}`));
  mini = renderizarMapaBase(chao, D.lado, D.casas, D.estruturas, D.lugares, { cenario: D.cenario, ondeRecursos: D.ondeRecursos, moldura: false, rosa: false });
  addEventListener('hashchange', () => rota());
  addEventListener('click', e => { const a = e.target.closest?.('a[href^="#/"]'); if (a && a.hash === location.hash && !e.ctrlKey && !e.metaKey && !e.shiftKey) { e.preventDefault(); rota(); } }); // o endereço não muda, então não há hashchange: sem isto a busca não sai da tela
  $('#busca').addEventListener('input', buscar);
  $('#busca').addEventListener('keydown', e => { if (e.key === 'Enter') { const a = $('#pagina .lista a'); if (a) a.click(); } else if (e.key === 'Escape') { e.target.value = ''; buscar(); } });
  rota(true); requestAnimationFrame(quadro);
} catch (e) {
  console.error(e); $('#pagina').replaceChildren(abertura('A wiki não abriu', 'Não foi possível carregar os dados do vale. Confira se o servidor está ligado e recarregue a página.'));
}
