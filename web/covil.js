// Masmorras (Covil das Raízes, Cofre das Cinzas e Mina Congelada): entrada, time, poses das chefes, avisos no chão e cartão da luta.
// Só liga quando o servidor manda `covil` ao entrar (MASMORRAS=1).
import { animacao, carregarFolhasDoCovil, desenharQuadro } from './animacao.js';
import { el } from './dom.js';

const ESCORA = 'escora_viva', CONTADORA = 'contadora_cinzas', LANTERNEIRA = 'lanterneira_gelo', CASULO = 'covil_casulo', RAIZ = 'covil_raiz';
const MAX_CHAO = 256;
const chaveCasa = (x, y) => ((y & 0xffff) << 16) | (x & 0xffff);

export function criarCovil(J, { avisar, calmo, cena, aoSom }) {
  let dados = null, sala = null, v = null, // dados: todas as masmorras; sala: a do cartão
    caixa = null, visto = '', ultimoEstouro = -1e9;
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
    dados = m; sala = m.masmorras[0];
    if (J.mundo?.criaturas && m.criaturas) {
      for (const [k, c] of Object.entries(m.criaturas)) {
        Object.defineProperty(J.mundo.criaturas, k, { value: { ...c, chefe: m.masmorras.some(q => q.chefe === k) }, configurable: true }); // fora das listas do jogo comum
      }
    }
    if (!caixa) {
      caixa = el('section', { id: 'covil', ariaLabel: 'Masmorra', hidden: true });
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
    const antes = v; v = m; sala = dados?.masmorras.find(q => q.id === m.masmorra) ?? sala;
    if (typeof m.agora === 'number') J.relogio = m.agora - Date.now();
    if (m.dentro && !folhasCarregadas) { folhasCarregadas = true; carregarFolhasDoCovil(); }
    if (!m.dentro) abrigo = null;
    if (!m.dentro || m.estado !== 'espera') cena.parar(); else if (antes && !antes.dentro) cena.tocar(sala.chefe); // só ao entrar: quem reconecta já está na sala
    if (m.dentro && antes) {
      if (m.escora && !antes.escora) avisar('O teto está caindo: corra para perto da Escora!', 'ruim');
      if (m.casulos && !antes.casulos && !m.casulo) avisar('Quebre o casulo antes que ele se feche!', 'ruim');
      if (m.aberta && !antes.aberta) avisar(m.masmorra === 'cofre_cinzas' ? 'A porta se abriu: golpeie!' : m.masmorra === 'mina_congelada' ? 'A lanterna dela rachou: golpeie!' : 'O peito dela se abriu: golpeie a brasa!', 'bom');
      if (m.fechada && !antes.fechada) avisar(m.pratos.length > 1 ? 'Ela se fechou: ocupem todos os pratos ao mesmo tempo!' : 'Ela se fechou: fique no prato!', 'ruim');
      if (m.lampiao && !antes.lampiao) avisar('Tudo se apagou: corra para o lampião aceso!', 'ruim');
      else if (m.lampiao && (m.lampiao.x !== antes.lampiao.x || m.lampiao.y !== antes.lampiao.y)) avisar('A luz mudou de lugar: siga o lampião!', 'ruim');
      if (antes.estado === 'luta' && m.estado === 'vitoria') aoSom?.('vitoria');
      else if (antes.estado === 'luta' && m.estado === 'derrota') aoSom?.('derrota');
      else if ((m.escora && !antes.escora) || (m.aberta && !antes.aberta) || (m.fechada && !antes.fechada) || (m.lampiao && !antes.lampiao)) aoSom?.('chefe', sala?.chefe);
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
    if (e.t !== ESCORA && e.t !== CONTADORA && e.t !== LANTERNEIRA) return comum;
    if (e.v <= 0) { e.caiu ??= t; return t - e.caiu < 700 ? 22 : 23; }
    e.caiu = undefined;
    const p = poses.get(e.i); if (!p) return comum; if (t > p.ate) { poses.delete(e.i); return comum; }
    const par = calmo ? 0 : Math.floor(t / 420) % 2;
    if (e.t === LANTERNEIRA) return p.p === 'apagar' ? (v?.apagao ? 17 + par : comum) : p.p === 'aberta' ? 19 + par : 21; // ou a vara cravada no gelo
    if (e.t === CONTADORA) {
      if (p.p === 'fechar') return v?.fechada ? 17 + par : comum;
      return p.p === 'aberta' ? 19 + par : 21; // ou a chave erguida
    }
    if (p.p === 'prender') return t - p.t < 250 ? 20 : 21;
    return t - p.t < 220 || p.ate - t < 180 ? 17 : calmo ? 18 : 18 + Math.floor(t / 360) % 2; // escorar, ou o peito aberto pelos casulos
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
    if (v?.dentro) {
      if (v.lampiao) { // até onde a luz aquece
        const { x: a, y: b } = v.lampiao, r = v.luzRaio, l = (r * 2 + 1) * 16 * Z, x = X(a - r), y = Y(b - r);
        g.save(); g.fillStyle = '#ffcf6a48'; g.fillRect(x, y, l, l); g.setLineDash([6 * Z, 4 * Z]); g.lineDashOffset = calmo ? 0 : -t / 40; g.lineWidth = 2 * Z; g.strokeStyle = '#ffe08a'; g.strokeRect(x + Z, y + Z, l - 2 * Z, l - 2 * Z); g.restore();
      }
      for (const q of v.pratos ?? []) { // prato vazio pisca; ocupado fica verde
        const x = X(q.x), y = Y(q.y), l = 16 * Z; let cheio = false; for (const e of J.ent.values()) cheio ||= e.k === 'j' && e.x === q.x && e.y === q.y;
        g.fillStyle = cheio ? '#7fe0c080' : calmo || t % 700 < 450 ? '#ffe08a90' : '#ffe08a50'; g.fillRect(x, y, l, l); g.strokeStyle = cheio ? '#b8f5df' : '#ffe08a'; g.lineWidth = 2 * Z; g.strokeRect(x + Z, y + Z, l - 2 * Z, l - 2 * Z);
        g.lineWidth = Z; g.beginPath(); g.arc(x + l / 2, y + l / 2, 4 * Z, 0, 7); g.stroke();
      }
      for (const i of v.marcados ?? []) { // o anel mostra até onde a moeda vai alcançar
        const e = J.ent.get(i); if (!e) continue; const l = 80 * Z, x = X(e.px - 2), y = Y(e.py - 2);
        g.save(); g.fillStyle = '#ff9a3c24'; g.fillRect(x, y, l, l); g.setLineDash([4 * Z, 4 * Z]); g.lineWidth = Z; g.strokeStyle = '#ffb45c'; g.strokeRect(x + Z / 2, y + Z / 2, l - Z, l - Z); g.restore();
      }
    }
    for (const p of chao) {
      const x = X(p.x), y = Y(p.y), l = 16 * Z, f = Math.min(1, (t - p.t) / (p.ate - p.t)), k = l * f, estouro = t > p.ate;
      if (estouro && !p.estourou) { p.estourou = true; if (t - ultimoEstouro >= 60) { ultimoEstouro = t; aoSom?.('estouro', p.x, p.y); } }
      g.fillStyle = estouro ? '#fff0c8b0' : '#e0402c48'; g.fillRect(x, y, l, l); if (!estouro) { g.fillStyle = '#e0402c70'; g.fillRect(x + (l - k) / 2, y + (l - k) / 2, k, k); }
      g.strokeStyle = '#ff7a5c'; g.lineWidth = Z; g.strokeRect(x + Z / 2, y + Z / 2, l - Z, l - Z);
      const folha = p.k === 'brasa' && !estouro && animacao(RAIZ); if (folha) desenharQuadro(g, folha, 0, x, y, Z, false);
    }
    for (const s of sobras) { const folha = animacao(s.t); if (folha) { g.save(); g.globalAlpha = Math.min(1, (s.ate - t) / 250); desenharQuadro(g, folha, 3, X(s.x), Y(s.y), Z, false); g.restore(); } }
  }
  /** Debaixo da terra não se vê o vale: escurece tudo além das paredes, antes de desenhar quem está na sala. */
  function escurecer(g, X, Y) {
    const s = sala.sala, a = X(s.X - 2), b = Y(s.Y - 2), c = X(s.X + s.L + 2), d = Y(s.Y + s.A + 2), { width: l, height: h } = g.canvas; g.fillStyle = '#160d1c';
    g.fillRect(0, 0, l, Math.max(0, b)); g.fillRect(0, d, l, Math.max(0, h - d)); g.fillRect(0, 0, Math.max(0, a), h); g.fillRect(c, 0, Math.max(0, l - c), h);
  }
  /** Pedras, fogo e moeda, por cima de tudo. */
  function noAr(g, t, X, Y, Z) {
    for (const i of (v?.dentro && v.marcados) || []) { // a moeda, sobre a cabeça de quem a leva
      const e = J.ent.get(i); if (!e) continue; const x = X(e.px), y = Y(e.py) - (33 + (calmo ? 0 : Math.round(Math.sin(t / 160)))) * Z;
      for (const [a, b, l, h, cor] of [[3, 1, 10, 10, '#2a1b33'], [2, 2, 12, 8, '#2a1b33'], [4, 2, 8, 8, '#ff6a2c'], [3, 3, 10, 6, '#ff6a2c'], [4, 3, 8, 6, '#f2b63d'], [5, 3, 3, 5, '#ffe08a'], [7, 4, 2, 4, '#b97a26']]) { g.fillStyle = cor; g.fillRect(x + a * Z, y + b * Z, l * Z, h * Z); }
    }
    if (v?.dentro && v.lampiao) { // o apagão: escurece tudo, menos em volta da luz
      const { width: l, height: h } = g.canvas, px = X(v.lampiao.x), py = Y(v.lampiao.y), cx = px + 8 * Z, cy = py + 8 * Z, r = (v.luzRaio + 1.6) * 16 * Z;
      g.fillStyle = '#0b1030a0'; g.beginPath(); g.rect(0, 0, l, h); g.moveTo(cx + r, cy); g.arc(cx, cy, r, 0, Math.PI * 2); g.fill('evenodd');
      for (const [i, j, w, h, cor] of [[3, 0, 10, 15, '#2a1b33'], [5, -2, 6, 3, '#2a1b33'], [6, -1, 4, 2, '#f2b63d'], [4, 1, 8, 2, '#b97a26'], [4, 12, 8, 2, '#b97a26'], [4, 3, 8, 9, '#ffcf6a'], [6, 5, 4, 6, '#fff6e0']]) { g.fillStyle = cor; g.fillRect(px + i * Z, py + j * Z, w * Z, h * Z); }
    }
    if (sala?.id === 'mina_congelada') { // na Mina, o gelo sobe do chão
      for (const p of chao) {
        if (p.k !== 'pedra') continue; const f = Math.min(1, (t - p.t) / (p.ate - p.t)), fim = t > p.ate, x = X(p.x), y = Y(p.y) + 15 * Z;
        for (const [a, l, k] of [[1, 5, 8], [5, 6, 14], [10, 5, 9]]) { // três lascas: rentes ao chão no aviso, inteiras na hora
          const alto = Math.round(fim ? k : 1 + f * 3) * Z, m = x + (a + l / 2) * Z; g.fillStyle = '#e6f6fb'; g.beginPath(); g.moveTo(x + a * Z, y); g.lineTo(m, y - alto); g.lineTo(m, y); g.fill(); g.fillStyle = '#6b9fc4'; g.beginPath(); g.moveTo(m, y); g.lineTo(m, y - alto); g.lineTo(x + (a + l) * Z, y); g.fill();
        }
      }
      return;
    }
    if (sala?.id === 'cofre_cinzas') { // no Cofre, o que cai é fogo
      for (const p of chao) {
        if (p.k !== 'pedra') continue; const f = (t - p.t) / (p.ate - p.t), s = (p.x * 7 + p.y * 13) % 5, h = t > p.ate ? 13 : Math.round(2 + 4 * f + (calmo ? 0 : 1.5 * Math.sin(t / 90 + s))), x = X(p.x), y = Y(p.y) + 14 * Z;
        for (const [a, l, k, cor] of [[3 + s % 3, 8, h, '#d9553f'], [4 + s % 3, 6, h * 0.75, '#f08a3c'], [6 + s % 3, 3, h * 0.45, '#ffe08a']]) { g.fillStyle = cor; g.fillRect(x + a * Z, y - Math.round(k) * Z, l * Z, Math.round(k) * Z); }
      }
      return;
    }
    for (const p of chao) {
      if (p.k !== 'pedra' || t > p.ate) continue; const f = (t - p.t) / (p.ate - p.t), x = X(p.x), y = Y(p.y) - Math.round((1 - f * f) * 90) * Z;
      for (const [a, b, l, h, cor] of [[2, 3, 12, 11, '#2a1b33'], [4, 1, 8, 14, '#2a1b33'], [3, 4, 10, 9, '#645d73'], [5, 2, 6, 12, '#645d73'], [4, 4, 7, 6, '#8b8494'], [5, 3, 4, 3, '#c9c3cf']]) { g.fillStyle = cor; g.fillRect(x + a * Z, y + b * Z, l * Z, h * Z); }
    }
  }

  // ----- cartão -----
  const nomeChefe = () => dados?.criaturas[sala?.chefe]?.nome ?? '';
  const premioDe = q => {
    if (q.chance_peca) {
      const pct = Math.round(q.chance_peca * 100);
      const alt = [q.recursos, q.ouro && `${q.ouro.toLocaleString('pt-BR')} de ouro`].filter(Boolean).join(' + ');
      return `${pct}% peça de ${q.material} ou ${alt}`;
    }
    return q.ouro ? `${q.ouro.toLocaleString('pt-BR')} de ouro` : q.recursos ? q.recursos : `uma peça de ${q.material}`;
  };
  const dificuldade = () => sala?.dificuldades?.[v?.dificuldade ?? 0];
  const op = (o, mais) => J.enviar({ t: 'covil', op: o, ...mais });
  // `prazo`, e não `ate`: as contagens com `ate` são dos eventos, que escreveriam por cima.
  const relogioDe = (ate, texto) => { const s = el('span', { className: 'contagem' }); s.dataset.prazo = ate; s.dataset.texto = texto; return s; };
  function andar() {
    if (document.hidden || !caixa || caixa.hidden || !v || !J.id) { pararTemporizador(); return; }
    for (const s of caixa.querySelectorAll('.contagem')) s.textContent = s.dataset.desde ? tempo(agora() - s.dataset.desde) : `${s.dataset.texto} ${resta(+s.dataset.prazo)} s`;
    const c = v && J.ent.get(v.chefe), b = caixa.querySelector('.barra'); if (c && b) { b.firstChild.style.width = `${100 * Math.max(0, c.v) / c.m}%`; b.setAttribute('aria-label', `${nomeChefe()}: ${Math.max(0, c.v)} de ${c.m}`); }
  }
  function cartao() {
    if (!caixa) return; if (!v || !J.id || v.estado === 'longe') { caixa.hidden = true; visto = ''; pararTemporizador(); return; }
    caixa.hidden = false; atualizarTemporizador();
    const k = JSON.stringify({ ...v, agora: 0 }); if (k === visto) return; visto = k;
    const titulo = (t, ...mais) => el('div', { class: 'linha' }, el('strong', {}, t), ...mais), p = (...x) => el('p', {}, ...x);
    const sair = el('button', { class: 'fino', onclick: () => op('sair') }, 'Sair');
    let corpo;
    if (v.estado === 'porta') {
      corpo = [titulo(sala.nome), v.teste && p('Servidor de teste: nível, equipamento e comida emprestados.'),
        p(`A ${nomeChefe()} espera no fundo. Entre com seu grupo ou só: bots completam o time.`),
        p(v.premios ? `Prêmio: ${sala.dificuldades[0].ouro ? 'ouro' : sala.dificuldades[0].recursos ? 'recursos raros' : 'uma peça de equipamento'} e experiência, melhores nas dificuldades maiores. ${v.premios === 1 ? 'Resta 1 prêmio' : `Restam ${v.premios} prêmios`} hoje.` : 'Os prêmios de hoje já foram. Dá para lutar assim mesmo.'),
        v.gente.length > 0 && p(`${v.lutando ? 'Seu grupo está lutando' : 'Seu grupo já entrou'}: ${v.gente.join(', ')}. Dificuldade: ${dificuldade()?.nome}.`),
        el('button', { class: 'forte', disabled: v.lutando, onclick: () => op('entrar') }, v.gente.length ? 'Entrar com o grupo' : 'Entrar'),
        ...(v.teste ? dados.masmorras.filter(q => q !== sala).map(q => el('button', { class: 'fino', onclick: () => op('entrar', { masmorra: q.id }) }, `Entrar n${q.artigo} ${q.nome}`)) : [])];
    } else if (v.estado === 'espera') {
      const s = el('select', { disabled: !v.dono, onchange: e => op('time', { n: +e.target.value }) }, Array.from({ length: v.maximo - v.pessoas + 1 }, (_, i) => v.pessoas + i).map(n => { const b = n - v.pessoas; return el('option', { value: n, selected: n === v.time }, `${n}${b ? ` (${b} ${b === 1 ? 'bot' : 'bots'})` : ''}`); }));
      const d = el('select', { disabled: !v.dono, onchange: e => { const n = +e.target.value; e.target.value = v.dificuldade; op('dificuldade', { n }); } }, (sala.dificuldades ?? []).map((q, i) => el('option', { value: i, selected: i === v.dificuldade }, `${q.nome} (combate ${q.nivel})`))), q = dificuldade(); // o servidor confirma antes de a escolha aparecer
      corpo = [titulo(sala.nome, sair), el('label', { class: 'campo' }, 'Dificuldade', d), el('label', { class: 'campo' }, 'Time', s), q && p(`Prêmio: ${premioDe(q)} e ${q.xp.toLocaleString('pt-BR')} de experiência.`), p(`${v.gente.join(', ')}.`), p('A força da chefe acompanha o tamanho do time.'),
        v.dono ? el('button', { class: 'forte', onclick: () => op('comecar') }, 'Começar a luta') : p(`${v.gente[0]} começa a luta.`)];
    } else if (v.estado === 'luta') {
      const fases = v.fases ?? sala?.fases ?? [], f = fases[v.fase] ?? { nome: '', objetivo: '' };
      const d = el('span', { className: 'contagem' }); d.dataset.desde = v.inicio;
      const cofre = v.marcados?.includes(J.id) ? ['A moeda está com você! ', relogioDe(v.moeda, 'Cai em')] : v.fechada ? [v.pratos.length > 1 ? 'Ocupem todos os pratos! ' : 'Fique no prato! ', relogioDe(v.fechada, 'Resta')] : v.lampiao ? ['Fique na luz! ', relogioDe(v.apagao, 'O escuro dura')] : null;
      const aviso = cofre ?? (v.casulo ? ['Você está num casulo. ', relogioDe(v.casulos, 'Resta')] : v.escora ? ['Fique junto dela! ', relogioDe(v.escora, 'O teto cai por')] : v.preso ? ['Preso! Golpeie a raiz.'] : v.casulos ? ['Quebre os casulos! ', relogioDe(v.casulos, 'Resta')] : v.aberta && v.aberta > agora() ? ['Aberta: golpeie agora!'] : null);
      corpo = [titulo(v.dificuldade ? `${nomeChefe()}, ${dificuldade()?.nome}` : nomeChefe(), d), el('div', { class: 'ponto inimigo' }, el('div', { class: 'barra', role: 'img' }, el('i'))), p(el('b', {}, `${v.fase + 1}. ${f.nome}. `), f.objetivo), aviso && el('p', { class: 'destaque' }, ...aviso), v.dentro ? sair : p('Você caiu. Se o time vencer, seu prêmio vem do mesmo jeito.')];
    } else {
      const partes = v.partes ?? [], total = partes.reduce((s, q) => s + q.dano, 0) || 1;
      corpo = [titulo(v.estado === 'vitoria' ? 'Vitória' : 'Derrota', el('span', {}, tempo(v.fim - v.inicio))), p(v.estado === 'vitoria' ? `A ${nomeChefe()} pode descansar.` : sala.id === 'cofre_cinzas' ? 'A conta não fechou.' : sala.id === 'mina_congelada' ? 'A luz ficou sem ninguém.' : 'O Covil segurou todo mundo.'), v.premio && el('p', { class: 'destaque' }, `Você ganhou: ${v.premio}.`),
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
  const nivelDe = c => v?.dentro && [sala.chefe, CASULO, RAIZ].some(k => c === J.mundo.criaturas[k]) ? dificuldade()?.chefe ?? c.nivel : c.nivel;

  return { ligar, nivelDe, chegou, efeito, quadro, frente, guardado, prepararQuadro, podar, aoVoltarFoco, noChao, noAr,
    chefeAtivoId: () => (v && !caixa?.hidden && v.estado === 'luta' ? v.chefe : null),
    emLuta: () => !!(v && v.dentro && v.estado === 'luta'),
    dentro: () => !!v?.dentro, escurecer, nome: () => sala?.nome ?? '', ligado: () => !!sala, sair: () => { cena.parar(); v = null; abrigo = null; chao = []; sobras = []; poses.clear(); pecas.clear(); casulos.clear(); casulosQuadro = -1; pararTemporizador(); cartao(); } };
}
