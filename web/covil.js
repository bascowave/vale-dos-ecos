// Covil das Raízes: entrada, time, poses da Escora Viva, avisos no chão e cartão da luta.
// Só liga quando o servidor manda `covil` ao entrar (MASMORRAS=1).
import { animacao, carregarFolhasDoCovil, desenharQuadro } from './animacao.js';

const CHEFE = 'escora_viva', CASULO = 'covil_casulo', RAIZ = 'covil_raiz';
const el = (tag, props = {}, ...filhos) => { const e = Object.assign(document.createElement(tag), props); e.append(...filhos.flat().filter(Boolean)); return e; };

export function criarCovil(J, { avisar, calmo }) {
  let sala = null, v = null, relogio = 0, caixa = null, visto = '';
  let chao = [], abrigo = null, sobras = [];
  const poses = new Map(), pecas = new Map();
  const agora = () => Date.now() + relogio, resta = ate => Math.max(0, Math.ceil((ate - agora()) / 1000));
  const tempo = ms => { const s = Math.max(0, Math.round(ms / 1000)); return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`; };

  function ligar(m) {
    sala = m; for (const [k, c] of Object.entries(m.criaturas)) Object.defineProperty(J.mundo.criaturas, k, { value: { ...c, chefe: k === CHEFE }, configurable: true }); // fora das listas do jogo comum
    carregarFolhasDoCovil();
    if (!caixa) { caixa = el('section', { id: 'covil', ariaLabel: 'Covil das Raízes', hidden: true }); document.querySelector('#evento').after(caixa); setInterval(andar, 250); }
  }

  // ----- o que chega -----
  function chegou(m) {
    const antes = v; v = m; relogio = m.agora - Date.now(); if (!m.dentro) abrigo = null;
    if (m.dentro && antes) {
      if (m.escora && !antes.escora) avisar('O teto está caindo: corra para perto da Escora!', 'ruim');
      if (m.casulos && !antes.casulos && !m.casulo) avisar('Quebre o casulo antes que ele se feche!', 'ruim');
      if (m.aberta && !antes.aberta) avisar('O peito dela se abriu: golpeie a brasa!', 'bom');
    }
    cartao();
  }
  function efeito(f, t) {
    if (f.k === 'pose') poses.set(f.i, { p: f.p, t, ate: t + f.ms });
    else if (f.k === 'abrigo') abrigo = { i: f.i, r: f.r, t, ate: t + f.ms };
    else if (f.k === 'brasa' || f.k === 'pedra') chao.push({ k: f.k, x: f.x, y: f.y, t, ate: t + f.ms });
    else return false;
    return true;
  }

  // ----- desenho -----
  function quadro(e, t, comum) {
    if (e.t === CASULO) return e.v <= e.m / 2 ? 2 : calmo ? 0 : Math.floor(t / 420) % 2;
    if (e.t === RAIZ) { const p = pecas.get(e.i); return p && t - p.nasceu < 160 ? 1 : 2; }
    if (e.t !== CHEFE) return comum;
    if (e.v <= 0) { e.caiu ??= t; return t - e.caiu < 700 ? 22 : 23; }
    e.caiu = undefined;
    const p = poses.get(e.i); if (!p) return comum; if (t > p.ate) { poses.delete(e.i); return comum; }
    if (p.p === 'prender') return t - p.t < 250 ? 20 : 21;
    return t - p.t < 220 || p.ate - t < 180 ? 17 : calmo ? 18 : 18 + Math.floor(t / 240) % 2; // escorar, ou o peito aberto pelos casulos
  }
  /** Raiz e casulo ficam na frente de quem prendem. */
  const frente = e => (e.t === RAIZ || e.t === CASULO ? 0.3 : 0);
  const guardado = e => { for (const q of J.ent.values()) if (q.t === CASULO && q.x === e.x && q.y === e.y) return true; return false; };

  function noChao(g, t, X, Y, Z) {
    if (!sala) return;
    for (const e of J.ent.values()) if (e.t === RAIZ || e.t === CASULO) { const p = pecas.get(e.i); if (p) { p.v = e.v; } else pecas.set(e.i, { nasceu: t, x: e.x, y: e.y, t: e.t }); }
    for (const [i, p] of pecas) if (!J.ent.has(i)) { pecas.delete(i); sobras.push({ ...p, ate: t + 500 }); }
    sobras = sobras.filter(s => t < s.ate); chao = chao.filter(c => t < c.ate + 160);
    if (abrigo && t > abrigo.ate) abrigo = null;
    const c = abrigo && J.ent.get(abrigo.i);
    if (c) { // o lugar seguro é tracejado e claro; o perigo é cheio e vermelho
      const l = (abrigo.r * 2 + 1) * 16 * Z, x = X(c.x - abrigo.r), y = Y(c.y - abrigo.r); g.save();
      g.fillStyle = '#7fe0c03c'; g.fillRect(x, y, l, l); g.setLineDash([6 * Z, 4 * Z]); g.lineDashOffset = calmo ? 0 : -t / 40; g.lineWidth = 2 * Z; g.strokeStyle = '#b8f5df'; g.strokeRect(x + Z, y + Z, l - 2 * Z, l - 2 * Z); g.restore();
    }
    for (const p of chao) {
      const x = X(p.x), y = Y(p.y), l = 16 * Z, f = Math.min(1, (t - p.t) / (p.ate - p.t)), k = l * f, estouro = t > p.ate;
      g.fillStyle = estouro ? '#fff0c8b0' : '#e0402c48'; g.fillRect(x, y, l, l); if (!estouro) { g.fillStyle = '#e0402c70'; g.fillRect(x + (l - k) / 2, y + (l - k) / 2, k, k); }
      g.strokeStyle = '#ff7a5c'; g.lineWidth = Z; g.strokeRect(x + Z / 2, y + Z / 2, l - Z, l - Z);
      const folha = p.k === 'brasa' && !estouro && animacao(RAIZ); if (folha) desenharQuadro(g, folha, 0, x, y, Z, false);
    }
    for (const s of sobras) { const folha = animacao(s.t); if (folha) { g.save(); g.globalAlpha = Math.min(1, (s.ate - t) / 250); desenharQuadro(g, folha, 3, X(s.x), Y(s.y), Z, false); g.restore(); } }
  }
  /** Pedras no ar, por cima de tudo. */
  function noAr(g, t, X, Y, Z) {
    if (v?.dentro) { // debaixo da terra não se vê o vale: escurece tudo além das paredes
      const s = sala.sala, a = X(s.X - 2), b = Y(s.Y - 2), c = X(s.X + s.L + 2), d = Y(s.Y + s.A + 2), { width: l, height: h } = g.canvas; g.fillStyle = '#160d1c';
      g.fillRect(0, 0, l, Math.max(0, b)); g.fillRect(0, d, l, Math.max(0, h - d)); g.fillRect(0, 0, Math.max(0, a), h); g.fillRect(c, 0, Math.max(0, l - c), h);
    }
    for (const p of chao) {
      if (p.k !== 'pedra' || t > p.ate) continue; const f = (t - p.t) / (p.ate - p.t), x = X(p.x), y = Y(p.y) - Math.round((1 - f * f) * 90) * Z;
      for (const [a, b, l, h, cor] of [[2, 3, 12, 11, '#2a1b33'], [4, 1, 8, 14, '#2a1b33'], [3, 4, 10, 9, '#645d73'], [5, 2, 6, 12, '#645d73'], [4, 4, 7, 6, '#8b8494'], [5, 3, 4, 3, '#c9c3cf']]) { g.fillStyle = cor; g.fillRect(x + a * Z, y + b * Z, l * Z, h * Z); }
    }
  }

  // ----- cartão -----
  const op = (o, mais) => J.enviar({ t: 'covil', op: o, ...mais });
  const relogioDe = (ate, texto) => { const s = el('span', { className: 'contagem' }); s.dataset.ate = ate; s.dataset.texto = texto; return s; };
  function andar() {
    if (!caixa || caixa.hidden) return;
    for (const s of caixa.querySelectorAll('.contagem')) s.textContent = s.dataset.desde ? tempo(agora() - s.dataset.desde) : `${s.dataset.texto} ${resta(+s.dataset.ate)} s`;
    const c = v && J.ent.get(v.chefe), b = caixa.querySelector('.barra'); if (c && b) { b.firstChild.style.width = `${100 * Math.max(0, c.v) / c.m}%`; b.setAttribute('aria-label', `Escora Viva: ${Math.max(0, c.v)} de ${c.m}`); }
  }
  function cartao() {
    if (!caixa) return; if (!v || !J.id) { caixa.hidden = true; visto = ''; return; }
    caixa.hidden = false; const k = JSON.stringify({ ...v, agora: 0 }); if (k === visto) return; visto = k;
    const titulo = (t, ...mais) => el('div', { className: 'linha' }, el('strong', {}, t), ...mais), p = (...x) => el('p', {}, ...x);
    const sair = el('button', { className: 'fino', onclick: () => op('sair') }, 'Sair');
    let corpo;
    if (v.estado === 'longe') { caixa.hidden = true; return; }
    if (v.estado === 'porta') {
      corpo = [titulo('Covil das Raízes'), v.teste && p('Servidor de teste: nível, equipamento e comida emprestados.'),
        p('A Escora Viva espera no fundo. Entre com seu grupo ou só: bots completam o time.'),
        p(v.premios ? `Prêmio: uma peça de ferro e experiência. ${v.premios === 1 ? 'Resta 1 prêmio' : `Restam ${v.premios} prêmios`} hoje.` : 'Os prêmios de hoje já foram. Dá para lutar assim mesmo.'),
        v.gente.length > 0 && p(`${v.lutando ? 'Seu grupo está lutando' : 'Seu grupo já entrou'}: ${v.gente.join(', ')}.`),
        el('button', { className: 'forte', disabled: v.lutando, onclick: () => op('entrar') }, v.gente.length ? 'Entrar com o grupo' : 'Entrar')];
    } else if (v.estado === 'espera') {
      const s = el('select', { disabled: !v.dono, onchange: e => op('time', { n: +e.target.value }) }, Array.from({ length: v.maximo - v.pessoas + 1 }, (_, i) => v.pessoas + i).map(n => { const b = n - v.pessoas; return el('option', { value: n, selected: n === v.time }, `${n}${b ? ` (${b} ${b === 1 ? 'bot' : 'bots'})` : ''}`); }));
      corpo = [titulo('Covil das Raízes', sair), el('label', { className: 'campo' }, 'Time', s), p(`${v.gente.join(', ')}.`), p('A força da chefe acompanha o tamanho do time.'),
        v.dono ? el('button', { className: 'forte', onclick: () => op('comecar') }, 'Começar a luta') : p(`${v.gente[0]} começa a luta.`)];
    } else if (v.estado === 'luta') {
      const f = v.fases[v.fase], d = el('span', { className: 'contagem' }); d.dataset.desde = v.inicio;
      const aviso = v.casulo ? ['Você está num casulo. ', relogioDe(v.casulos, 'Resta')] : v.escora ? ['Fique junto dela! ', relogioDe(v.escora, 'O teto cai por')] : v.preso ? ['Preso! Golpeie a raiz.'] : v.casulos ? ['Quebre os casulos! ', relogioDe(v.casulos, 'Resta')] : v.aberta && v.aberta > agora() ? ['Peito aberto: golpeie agora!'] : null;
      corpo = [titulo('Escora Viva', d), el('div', { className: 'ponto inimigo' }, el('div', { className: 'barra', role: 'img' }, el('i'))), p(el('b', {}, `${v.fase + 1}. ${f.nome}. `), f.objetivo), aviso && el('p', { className: 'destaque' }, ...aviso), v.dentro ? sair : p('Você caiu. Se o time vencer, seu prêmio vem do mesmo jeito.')];
    } else {
      const total = v.partes.reduce((s, q) => s + q.dano, 0) || 1;
      corpo = [titulo(v.estado === 'vitoria' ? 'Vitória' : 'Derrota', el('span', {}, tempo(v.fim - v.inicio))), p(v.estado === 'vitoria' ? 'A Escora Viva pode descansar.' : 'O Covil segurou todo mundo.'), v.premio && el('p', { className: 'destaque' }, `Você ganhou: ${v.premio}. Está no cofre.`),
        ...v.partes.map(q => p(`${q.nome}: ${Math.round(100 * q.dano / total)}% do dano, ${q.comeu} ${q.comeu === 1 ? 'comida' : 'comidas'}${q.caiu ? ', caiu' : ''}.`)), el('p', {}, relogioDe(v.volta, 'A sala fecha em')), v.dentro && sair];
    }
    caixa.replaceChildren(...corpo.filter(Boolean)); andar();
  }

  return { ligar, chegou, efeito, quadro, frente, guardado, noChao, noAr,
    dentro: () => !!v?.dentro, ligado: () => !!sala, sair: () => { v = null; abrigo = null; chao = []; cartao(); } };
}
