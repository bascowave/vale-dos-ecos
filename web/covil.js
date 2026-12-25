// Covil das Raízes: entrada, time, poses da Escora Viva, avisos no chão e cartão da luta.
// Só liga quando o servidor manda `covil` ao entrar (MASMORRAS=1).
import { animacao, carregarFolhasDoCovil, desenharQuadro } from './animacao.js';
import { el } from './dom.js';

const CHEFE = 'escora_viva', CASULO = 'covil_casulo', RAIZ = 'covil_raiz';
const MAX_CHAO = 256;
const chaveCasa = (x, y) => ((y & 0xffff) << 16) | (x & 0xffff);

export function criarCovil(J, { avisar, calmo }) {
  let sala = null, v = null, caixa = null, visto = '';
  let chao = [], abrigo = null, sobras = [], folhasCarregadas = false, temporizador = 0, casulosQuadro = -1;
  const poses = new Map(), pecas = new Map(), casulos = new Set();
  J.relogio ??= 0;
  const agora = () => Date.now() + (J.relogio || 0), resta = ate => Math.max(0, Math.ceil((ate - agora()) / 1000));
  const tempo = ms => { const s = Math.max(0, Math.round(ms / 1000)); return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`; };

  function pararTemporizador() { if (temporizador) { clearInterval(temporizador); temporizador = 0; } }
  function atualizarTemporizador() {
    const ativo = !document.hidden && !!v && !!J.id && !!caixa && !caixa.hidden && (v.estado === 'luta' || v.estado === 'vitoria' || v.estado === 'derrota');
    if (ativo && !temporizador) temporizador = setInterval(andar, 250);
    else if (!ativo) pararTemporizador();
  }

  function ligar(m) {
    if (!m) return;
    sala = m;
    if (J.mundo?.criaturas && m.criaturas) {
      for (const [k, c] of Object.entries(m.criaturas)) {
        Object.defineProperty(J.mundo.criaturas, k, { value: { ...c, chefe: k === CHEFE }, configurable: true }); // fora das listas do jogo comum
      }
    }
    if (!caixa) {
      caixa = el('section', { id: 'covil', ariaLabel: 'Covil das Raízes', hidden: true });
      document.querySelector('#evento')?.after(caixa);
    }
  }

  function podar(t = performance.now()) {
    if (sobras.length) sobras = sobras.filter(s => t < s.ate);
    if (chao.length) chao = chao.filter(c => t < c.ate + 160);
    if (abrigo && t > abrigo.ate) abrigo = null;
    for (const [id, p] of poses) if (t > p.ate) poses.delete(id);
  }

  // ----- o que chega -----
  function chegou(m) {
    const antes = v; v = m;
    if (typeof m.agora === 'number') J.relogio = m.agora - Date.now();
    if (m.dentro && !folhasCarregadas) { folhasCarregadas = true; carregarFolhasDoCovil(); }
    if (!m.dentro) abrigo = null;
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
    else if (f.k === 'brasa' || f.k === 'pedra') {
      podar(t);
      chao.push({ k: f.k, x: f.x, y: f.y, t, ate: t + f.ms });
      if (chao.length > MAX_CHAO) chao.splice(0, chao.length - MAX_CHAO);
    } else if (f.k === 'pedra_batch') {
      podar(t);
      const ate = t + f.ms;
      for (const p of f.pedras ?? []) {
        const x = Array.isArray(p) ? p[0] : p.x, y = Array.isArray(p) ? p[1] : p.y;
        chao.push({ k: 'pedra', x, y, t, ate });
      }
      if (chao.length > MAX_CHAO) chao.splice(0, chao.length - MAX_CHAO);
    } else return false;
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
  /** Indexa os casulos ativos uma vez por quadro para `guardado(e)` rodar em O(1). */
  function prepararQuadro(entidades = J.ent, stamp = 0) {
    casulos.clear();
    for (const q of entidades.values()) if (q.t === CASULO) casulos.add(chaveCasa(q.x, q.y));
    casulosQuadro = stamp;
  }
  function guardado(e) {
    if (casulosQuadro === -1) prepararQuadro(J.ent, 0);
    return casulos.size > 0 && casulos.has(chaveCasa(e.x, e.y));
  }

  function noChao(g, t, X, Y, Z) {
    if (!sala) return;
    const indexar = casulosQuadro !== t;
    if (indexar) { casulos.clear(); casulosQuadro = t; }
    for (const e of J.ent.values()) {
      if (e.t === RAIZ || e.t === CASULO) {
        if (indexar && e.t === CASULO) casulos.add(chaveCasa(e.x, e.y));
        const p = pecas.get(e.i); if (p) { p.v = e.v; } else pecas.set(e.i, { nasceu: t, x: e.x, y: e.y, t: e.t });
      }
    }
    for (const [i, p] of pecas) if (!J.ent.has(i)) { pecas.delete(i); sobras.push({ ...p, ate: t + 500 }); }
    podar(t);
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
  const dificuldade = () => sala?.dificuldades?.[v?.dificuldade ?? 0];
  const op = (o, mais) => J.enviar({ t: 'covil', op: o, ...mais });
  const relogioDe = (ate, texto) => { const s = el('span', { className: 'contagem' }); s.dataset.ate = ate; s.dataset.texto = texto; return s; };
  function andar() {
    if (document.hidden || !caixa || caixa.hidden || !v || !J.id) { pararTemporizador(); return; }
    for (const s of caixa.querySelectorAll('.contagem')) s.textContent = s.dataset.desde ? tempo(agora() - s.dataset.desde) : `${s.dataset.texto} ${resta(+s.dataset.ate)} s`;
    const c = v && J.ent.get(v.chefe), b = caixa.querySelector('.barra'); if (c && b) { b.firstChild.style.width = `${100 * Math.max(0, c.v) / c.m}%`; b.setAttribute('aria-label', `Escora Viva: ${Math.max(0, c.v)} de ${c.m}`); }
  }
  function cartao() {
    if (!caixa) return; if (!v || !J.id || v.estado === 'longe') { caixa.hidden = true; visto = ''; pararTemporizador(); return; }
    caixa.hidden = false; atualizarTemporizador();
    const k = JSON.stringify({ ...v, agora: 0 }); if (k === visto) return; visto = k;
    const titulo = (t, ...mais) => el('div', { class: 'linha' }, el('strong', {}, t), ...mais), p = (...x) => el('p', {}, ...x);
    const sair = el('button', { class: 'fino', onclick: () => op('sair') }, 'Sair');
    let corpo;
    if (v.estado === 'porta') {
      corpo = [titulo('Covil das Raízes'), v.teste && p('Servidor de teste: nível, equipamento e comida emprestados.'),
        p('A Escora Viva espera no fundo. Entre com seu grupo ou só: bots completam o time.'),
        p(v.premios ? `Prêmio: uma peça de equipamento e experiência, melhores nas dificuldades maiores. ${v.premios === 1 ? 'Resta 1 prêmio' : `Restam ${v.premios} prêmios`} hoje.` : 'Os prêmios de hoje já foram. Dá para lutar assim mesmo.'),
        v.gente.length > 0 && p(`${v.lutando ? 'Seu grupo está lutando' : 'Seu grupo já entrou'}: ${v.gente.join(', ')}. Dificuldade: ${dificuldade()?.nome}.`),
        el('button', { class: 'forte', disabled: v.lutando, onclick: () => op('entrar') }, v.gente.length ? 'Entrar com o grupo' : 'Entrar')];
    } else if (v.estado === 'espera') {
      const s = el('select', { disabled: !v.dono, onchange: e => op('time', { n: +e.target.value }) }, Array.from({ length: v.maximo - v.pessoas + 1 }, (_, i) => v.pessoas + i).map(n => { const b = n - v.pessoas; return el('option', { value: n, selected: n === v.time }, `${n}${b ? ` (${b} ${b === 1 ? 'bot' : 'bots'})` : ''}`); }));
      const d = el('select', { disabled: !v.dono, onchange: e => { const n = +e.target.value; e.target.value = v.dificuldade; op('dificuldade', { n }); } }, (sala.dificuldades ?? []).map((q, i) => el('option', { value: i, selected: i === v.dificuldade }, `${q.nome} (combate ${q.nivel})`))), q = dificuldade(); // o servidor confirma antes de a escolha aparecer
      corpo = [titulo('Covil das Raízes', sair), el('label', { class: 'campo' }, 'Dificuldade', d), el('label', { class: 'campo' }, 'Time', s), q && p(`Prêmio: uma peça de ${q.material} e ${q.xp.toLocaleString('pt-BR')} de experiência.`), p(`${v.gente.join(', ')}.`), p('A força da chefe acompanha o tamanho do time.'),
        v.dono ? el('button', { class: 'forte', onclick: () => op('comecar') }, 'Começar a luta') : p(`${v.gente[0]} começa a luta.`)];
    } else if (v.estado === 'luta') {
      const fases = v.fases ?? sala?.fases ?? [], f = fases[v.fase] ?? { nome: '', objetivo: '' };
      const d = el('span', { className: 'contagem' }); d.dataset.desde = v.inicio;
      const aviso = v.casulo ? ['Você está num casulo. ', relogioDe(v.casulos, 'Resta')] : v.escora ? ['Fique junto dela! ', relogioDe(v.escora, 'O teto cai por')] : v.preso ? ['Preso! Golpeie a raiz.'] : v.casulos ? ['Quebre os casulos! ', relogioDe(v.casulos, 'Resta')] : v.aberta && v.aberta > agora() ? ['Peito aberto: golpeie agora!'] : null;
      corpo = [titulo(v.dificuldade ? `Escora Viva, ${dificuldade()?.nome}` : 'Escora Viva', d), el('div', { class: 'ponto inimigo' }, el('div', { class: 'barra', role: 'img' }, el('i'))), p(el('b', {}, `${v.fase + 1}. ${f.nome}. `), f.objetivo), aviso && el('p', { class: 'destaque' }, ...aviso), v.dentro ? sair : p('Você caiu. Se o time vencer, seu prêmio vem do mesmo jeito.')];
    } else {
      const partes = v.partes ?? [], total = partes.reduce((s, q) => s + q.dano, 0) || 1;
      corpo = [titulo(v.estado === 'vitoria' ? 'Vitória' : 'Derrota', el('span', {}, tempo(v.fim - v.inicio))), p(v.estado === 'vitoria' ? 'A Escora Viva pode descansar.' : 'O Covil segurou todo mundo.'), v.premio && el('p', { class: 'destaque' }, `Você ganhou: ${v.premio}. Está no cofre.`),
        ...partes.map(q => p(`${q.nome}: ${Math.round(100 * q.dano / total)}% do dano, ${q.comeu} ${q.comeu === 1 ? 'comida' : 'comidas'}${q.caiu ? ', caiu' : ''}.`)), el('p', {}, relogioDe(v.volta, 'A sala fecha em')), v.dentro && sair];
    }
    caixa.replaceChildren(...corpo.filter(Boolean)); andar();
  }

  function aoVoltarFoco() {
    podar();
    if (document.hidden) { pararTemporizador(); return; }
    cartao(); andar(); atualizarTemporizador();
  }
  document.addEventListener('visibilitychange', aoVoltarFoco);

  /** Nível que a chefe e as peças dela mostram: muda com a dificuldade da sala. */
  const nivelDe = c => v?.dentro && [CHEFE, CASULO, RAIZ].some(k => c === J.mundo.criaturas[k]) ? dificuldade()?.chefe ?? c.nivel : c.nivel;

  return { ligar, nivelDe, chegou, efeito, quadro, frente, guardado, prepararQuadro, podar, aoVoltarFoco, noChao, noAr,
    dentro: () => !!v?.dentro, ligado: () => !!sala, sair: () => { v = null; abrigo = null; chao = []; sobras = []; poses.clear(); pecas.clear(); casulos.clear(); casulosQuadro = -1; pararTemporizador(); cartao(); } };
}
