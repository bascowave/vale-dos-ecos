// Medidor flutuante de desempenho (FPS, frame time, fases, fontes e memória).
// Custo zero quando desligado; criado sob demanda na primeira abertura.
import { el } from './dom.js';

const CHAVE_STORAGE = 'vale.perf';
const JANELA = 120;
const LIMITE_ENGASGO_MS = 33.4;
const INTERVALO_ATUALIZACAO_MS = 400;

const FASES_PADRAO = [
  ['terreno', 'Terreno'],
  ['entidades', 'Entidades'],
  ['luz', 'Luz'],
  ['hud', 'Painéis'],
];
const ROTULOS_FASE = Object.fromEntries(FASES_PADRAO);

const temWindow = typeof window !== 'undefined';
const temDoc = typeof document !== 'undefined';
const agora = typeof performance !== 'undefined' && typeof performance.now === 'function'
  ? () => performance.now()
  : () => Date.now();

const quadros = new Float64Array(JANELA);
const scratchOrdenado = new Float64Array(JANELA);
let cursorQuadro = 0;
let totalJanela = 0;
let quadrosTotal = 0;
let engasgosTotal = 0;

const fases = new Map();
const fontes = new Map();

let visivel = false;
let timerId = null;
let onAlternarGpu = null;
let onObterModoGpu = null;
let ultimoModoGpu = null;

let painel = null;
let refs = null;

function arred(n, casas = 2) {
  const f = 10 ** casas;
  return Math.round(n * f) / f;
}

function fmt(n, casas = 1) {
  return Number.isFinite(n) ? n.toFixed(casas) : '-';
}

function criarEstadoFase() {
  return {
    buf: new Float64Array(JANELA),
    idx: 0,
    qtd: 0,
    soma: 0,
    ultimo: 0,
    max: 0,
    t0: 0,
    aberta: false,
  };
}

function lerAtivacaoInicial() {
  if (!temWindow) return false;
  try {
    const q = new URLSearchParams(window.location.search).get('debug');
    if (q === 'false') return false;
    if (q === 'true') return true;
  } catch {
    // URL indisponível ou inválida.
  }
  try {
    return window.localStorage?.getItem(CHAVE_STORAGE) === '1';
  } catch {
    return false;
  }
}

function salvarPreferencia(ligado) {
  if (!temWindow) return;
  try {
    window.localStorage?.setItem(CHAVE_STORAGE, ligado ? '1' : '0');
  } catch {
    // Sem acesso a localStorage (ex.: modo restrito).
  }
}

function ativo() {
  return visivel;
}

function registrarQuadro(dtMs) {
  if (!visivel) return;
  if (!(dtMs > 0) || !Number.isFinite(dtMs)) return;
  quadros[cursorQuadro] = dtMs;
  cursorQuadro = (cursorQuadro + 1) % JANELA;
  if (totalJanela < JANELA) totalJanela++;
  quadrosTotal++;
  if (dtMs > LIMITE_ENGASGO_MS) engasgosTotal++;
}

function inicio(fase) {
  if (!visivel) return;
  let st = fases.get(fase);
  if (!st) {
    st = criarEstadoFase();
    fases.set(fase, st);
  }
  st.t0 = agora();
  st.aberta = true;
}

function fim(fase) {
  if (!visivel) return;
  const st = fases.get(fase);
  if (!st || !st.aberta) return;
  const dt = agora() - st.t0;
  st.aberta = false;
  if (!(dt >= 0) || !Number.isFinite(dt)) return;
  if (st.qtd < JANELA) {
    st.buf[st.idx] = dt;
    st.soma += dt;
    st.qtd++;
  } else {
    st.soma += dt - st.buf[st.idx];
    st.buf[st.idx] = dt;
  }
  st.idx = (st.idx + 1) % JANELA;
  st.ultimo = dt;
  if (dt > st.max) st.max = dt;
}

function registrarFonte(nome, fn) {
  if (!nome || typeof fn !== 'function') return;
  fontes.set(String(nome), fn);
}

function configurarAcoes(acoes = {}) {
  if (!acoes || typeof acoes !== 'object') return;
  if ('alternarGpu' in acoes) {
    onAlternarGpu = typeof acoes.alternarGpu === 'function' ? acoes.alternarGpu : null;
  }
  if ('modoGpu' in acoes) {
    if (typeof acoes.modoGpu === 'function') {
      onObterModoGpu = acoes.modoGpu;
    } else {
      onObterModoGpu = null;
      ultimoModoGpu = acoes.modoGpu;
    }
  }
  if (refs) atualizarBotaoGpu();
}

function lerModoGpu() {
  if (onObterModoGpu) {
    try {
      const v = onObterModoGpu();
      ultimoModoGpu = v;
      return v;
    } catch {
      return ultimoModoGpu;
    }
  }
  return ultimoModoGpu;
}

function acionarAlternarGpu(valor) {
  if (!onAlternarGpu) return lerModoGpu();
  const ret = valor === undefined ? onAlternarGpu() : onAlternarGpu(valor);
  if (ret !== undefined) ultimoModoGpu = ret;
  if (visivel && refs) atualizarPainel();
  return lerModoGpu();
}

function calcularQuadros() {
  const n = totalJanela;
  if (n === 0) {
    return {
      total: quadrosTotal,
      amostra: 0,
      fps: 0,
      mediaMs: 0,
      p95Ms: 0,
      maxMs: 0,
      engasgosJanela: 0,
      engasgosTotal,
    };
  }
  let soma = 0;
  let max = 0;
  let engasgosJanela = 0;
  for (let i = 0; i < n; i++) {
    const dt = quadros[i];
    soma += dt;
    if (dt > max) max = dt;
    if (dt > LIMITE_ENGASGO_MS) engasgosJanela++;
    scratchOrdenado[i] = dt;
  }
  const fatia = scratchOrdenado.subarray(0, n);
  fatia.sort();
  const mediaMs = soma / n;
  const p95Idx = Math.min(n - 1, Math.max(0, Math.ceil(n * 0.95) - 1));
  return {
    total: quadrosTotal,
    amostra: n,
    fps: mediaMs > 0 ? arred(1000 / mediaMs, 1) : 0,
    mediaMs: arred(mediaMs, 2),
    p95Ms: arred(fatia[p95Idx], 2),
    maxMs: arred(max, 2),
    engasgosJanela,
    engasgosTotal,
  };
}

function coletarFases() {
  const out = {};
  for (const [chave] of FASES_PADRAO) {
    const st = fases.get(chave);
    out[chave] = st && st.qtd > 0
      ? {
          mediaMs: arred(st.soma / st.qtd, 2),
          ultimoMs: arred(st.ultimo, 2),
          maxMs: arred(st.max, 2),
          amostra: st.qtd,
        }
      : { mediaMs: 0, ultimoMs: 0, maxMs: 0, amostra: 0 };
  }
  for (const [chave, st] of fases) {
    if (chave in out) continue;
    out[chave] = st.qtd > 0
      ? {
          mediaMs: arred(st.soma / st.qtd, 2),
          ultimoMs: arred(st.ultimo, 2),
          maxMs: arred(st.max, 2),
          amostra: st.qtd,
        }
      : { mediaMs: 0, ultimoMs: 0, maxMs: 0, amostra: 0 };
  }
  return out;
}

function coletarFontes() {
  const out = {};
  for (const [nome, fn] of fontes) {
    try {
      const dado = fn();
      if (dado !== undefined) out[nome] = dado;
    } catch (erro) {
      out[nome] = { erro: erro?.message ? String(erro.message) : String(erro) };
    }
  }
  return out;
}

function lerMemoria() {
  const m = typeof performance !== 'undefined' ? performance.memory : null;
  if (!m || !(m.usedJSHeapSize >= 0)) return null;
  return {
    usadaMB: arred(m.usedJSHeapSize / 1048576, 1),
    totalMB: m.totalJSHeapSize >= 0 ? arred(m.totalJSHeapSize / 1048576, 1) : null,
    limiteMB: m.jsHeapSizeLimit >= 0 ? arred(m.jsHeapSizeLimit / 1048576, 1) : null,
  };
}

function snapshot() {
  return {
    ativo: visivel,
    quadros: calcularQuadros(),
    fases: coletarFases(),
    fontes: coletarFontes(),
    memoriaMB: lerMemoria(),
    modoGpu: lerModoGpu(),
  };
}

function formatarValor(v) {
  if (typeof v === 'number') return Number.isInteger(v) ? String(v) : fmt(v, 2);
  if (typeof v === 'boolean') return v ? 'sim' : 'não';
  if (v === null || v === undefined) return '-';
  if (typeof v === 'object') return JSON.stringify(v);
  return String(v);
}

function rotuloFase(chave) {
  return ROTULOS_FASE[chave] || (chave.charAt(0).toUpperCase() + chave.slice(1));
}

function relatorio() {
  const snap = snapshot();
  const q = snap.quadros;
  const linhas = [
    `Desempenho (${q.amostra}/${JANELA} quadros, total ${q.total})`,
    `FPS: ${fmt(q.fps, 1)} | Média: ${fmt(q.mediaMs, 2)} ms | p95: ${fmt(q.p95Ms, 2)} ms | Máx: ${fmt(q.maxMs, 2)} ms | Engasgos (>33ms): ${q.engasgosJanela} (total ${q.engasgosTotal})`,
    'Fases:',
  ];
  for (const [chave, f] of Object.entries(snap.fases)) {
    linhas.push(`  ${rotuloFase(chave)}: ${fmt(f.mediaMs, 2)} ms (últ ${fmt(f.ultimoMs, 2)} | máx ${fmt(f.maxMs, 2)})`);
  }
  const nomesFontes = Object.keys(snap.fontes);
  if (nomesFontes.length > 0) {
    linhas.push('Fontes:');
    for (const nome of nomesFontes) {
      const dado = snap.fontes[nome];
      if (dado && typeof dado === 'object' && !Array.isArray(dado)) {
        const pares = Object.entries(dado).map(([k, v]) => `${k}: ${formatarValor(v)}`).join(', ');
        linhas.push(`  ${nome}: ${pares || '-'}`);
      } else {
        linhas.push(`  ${nome}: ${formatarValor(dado)}`);
      }
    }
  }
  if (snap.memoriaMB) {
    const tot = snap.memoriaMB.totalMB !== null ? ` / ${fmt(snap.memoriaMB.totalMB, 1)} MB` : '';
    linhas.push(`Memória JS: ${fmt(snap.memoriaMB.usadaMB, 1)} MB${tot}`);
  }
  if (snap.modoGpu !== null && snap.modoGpu !== undefined) {
    linhas.push(`Modo render: ${typeof snap.modoGpu === 'boolean' ? (snap.modoGpu ? 'GPU' : 'CPU') : String(snap.modoGpu)}`);
  }
  return linhas.join('\n');
}

function resetar() {
  quadros.fill(0);
  scratchOrdenado.fill(0);
  cursorQuadro = 0;
  totalJanela = 0;
  quadrosTotal = 0;
  engasgosTotal = 0;
  for (const st of fases.values()) {
    st.buf.fill(0);
    st.idx = 0;
    st.qtd = 0;
    st.soma = 0;
    st.ultimo = 0;
    st.max = 0;
    st.t0 = 0;
    st.aberta = false;
  }
  if (visivel && refs) atualizarPainel();
}

function estiloBotao() {
  return [
    'appearance:none',
    'border:1px solid rgba(214,224,218,0.22)',
    'background:rgba(255,255,255,0.08)',
    'color:#eef4f0',
    'font:600 10px/1 ui-monospace,SFMono-Regular,Menlo,Consolas,monospace',
    'padding:3px 6px',
    'border-radius:4px',
    'cursor:pointer',
  ].join(';');
}

function garantirPainel() {
  if (painel || !temDoc || !document.body) return painel;

  const btnGpu = el('button', {
    type: 'button',
    style: estiloBotao(),
    title: 'Alternar modo GPU/CPU',
    onclick: () => acionarAlternarGpu(),
  }, 'GPU/CPU');

  const btnZerar = el('button', {
    type: 'button',
    style: estiloBotao(),
    title: 'Zerar amostras',
    onclick: () => resetar(),
  }, 'Zerar');

  const btnFechar = el('button', {
    type: 'button',
    style: estiloBotao(),
    title: 'Fechar (Alt+P)',
    ariaLabel: 'Fechar medidor',
    onclick: () => ocultar(true),
  }, '✕');

  const valorFps = el('strong', { style: 'font-size:18px;line-height:1.1;color:#8be9a8' }, '-');
  const valorResumo = el('span', { style: 'font-size:10px;color:#c9d6cf' }, 'méd - · p95 - · máx -');
  const valorEngasgos = el('span', { style: 'font-size:10px;color:#f6c177' }, 'Engasgos (>33ms): 0');

  const listaFases = el('div', { style: 'display:grid;gap:2px' });
  const blocoFontes = el('div', { style: 'display:none;gap:4px;border-top:1px solid rgba(255,255,255,0.12);padding-top:6px', hidden: true });
  const blocoMemoria = el('div', { style: 'display:none;border-top:1px solid rgba(255,255,255,0.12);padding-top:6px;font-size:10px;color:#b8d0c4', hidden: true });

  const cabecalho = el('header', {
    style: 'display:flex;align-items:center;justify-content:space-between;gap:6px;border-bottom:1px solid rgba(255,255,255,0.12);padding-bottom:6px',
  },
    el('span', { style: 'font-weight:700;font-size:11px;letter-spacing:0.04em;text-transform:uppercase;color:#f2f7f4' }, 'Desempenho'),
    el('div', { style: 'display:flex;gap:4px;align-items:center' }, btnGpu, btnZerar, btnFechar),
  );

  const secaoResumo = el('div', { style: 'display:grid;gap:2px' },
    el('div', { style: 'display:flex;align-items:baseline;justify-content:space-between;gap:8px' },
      el('div', { style: 'display:flex;align-items:baseline;gap:4px' },
        valorFps,
        el('span', { style: 'font-size:10px;color:#9cb0a5' }, 'FPS'),
      ),
      valorEngasgos,
    ),
    valorResumo,
  );

  const secaoFases = el('div', { style: 'display:grid;gap:3px;border-top:1px solid rgba(255,255,255,0.12);padding-top:6px' },
    el('div', { style: 'font-size:10px;text-transform:uppercase;letter-spacing:0.05em;color:#9cb0a5' }, 'Fases (méd / últ ms)'),
    listaFases,
  );

  painel = el('aside', {
    id: 'vale-perf',
    ariaLabel: 'Medidor de desempenho',
    hidden: true,
    style: [
      'position:fixed',
      'bottom:12px',
      'right:12px',
      'z-index:99999',
      'width:270px',
      'max-height:calc(100vh - 24px)',
      'overflow:auto',
      'box-sizing:border-box',
      'display:none',
      'gap:6px',
      'padding:8px 10px',
      'border-radius:8px',
      'border:1px solid rgba(205,224,212,0.22)',
      'background:rgba(14,20,18,0.88)',
      'backdrop-filter:blur(6px)',
      'color:#eef4f0',
      'font:11px/1.35 ui-monospace,SFMono-Regular,Menlo,Consolas,monospace',
      'font-variant-numeric:tabular-nums',
      'box-shadow:0 8px 24px rgba(0,0,0,0.45)',
    ].join(';'),
  }, cabecalho, secaoResumo, secaoFases, blocoFontes, blocoMemoria);

  document.body.appendChild(painel);
  refs = { btnGpu, valorFps, valorResumo, valorEngasgos, listaFases, blocoFontes, blocoMemoria };
  atualizarBotaoGpu();
  return painel;
}

function atualizarBotaoGpu() {
  if (!refs) return;
  const modo = lerModoGpu();
  refs.btnGpu.disabled = !onAlternarGpu;
  refs.btnGpu.style.opacity = onAlternarGpu ? '1' : '0.45';
  refs.btnGpu.style.cursor = onAlternarGpu ? 'pointer' : 'default';
  if (modo === true || modo === 'gpu') refs.btnGpu.textContent = 'GPU';
  else if (modo === false || modo === 'cpu') refs.btnGpu.textContent = 'CPU';
  else if (typeof modo === 'string' && modo) refs.btnGpu.textContent = modo.toUpperCase();
  else refs.btnGpu.textContent = 'GPU/CPU';
}

function atualizarPainel() {
  if (!refs || !visivel) return;
  const snap = snapshot();
  const q = snap.quadros;

  atualizarBotaoGpu();
  refs.valorFps.textContent = q.amostra > 0 ? fmt(q.fps, 1) : '-';
  refs.valorFps.style.color = q.amostra === 0
    ? '#c9d6cf'
    : q.fps >= 55 ? '#8be9a8' : q.fps >= 30 ? '#f6c177' : '#f28b82';
  refs.valorResumo.textContent = q.amostra > 0
    ? `méd ${fmt(q.mediaMs, 1)} · p95 ${fmt(q.p95Ms, 1)} · máx ${fmt(q.maxMs, 1)} ms (${q.amostra}/${JANELA})`
    : `méd - · p95 - · máx - ms (0/${JANELA})`;
  refs.valorEngasgos.textContent = `Engasgos (>33ms): ${q.engasgosJanela}`;

  const linhasFase = [];
  for (const [chave, f] of Object.entries(snap.fases)) {
    linhasFase.push(
      el('div', { style: 'display:flex;justify-content:space-between;gap:8px;font-size:10px' },
        el('span', { style: 'color:#c9d6cf' }, rotuloFase(chave)),
        el('span', { style: 'color:#eef4f0' }, f.amostra > 0 ? `${fmt(f.mediaMs, 2)} / ${fmt(f.ultimoMs, 2)}` : '-'),
      ),
    );
  }
  refs.listaFases.replaceChildren(...linhasFase);

  const entradasFontes = Object.entries(snap.fontes);
  if (entradasFontes.length === 0) {
    refs.blocoFontes.hidden = true;
    refs.blocoFontes.style.display = 'none';
    refs.blocoFontes.replaceChildren();
  } else {
    refs.blocoFontes.hidden = false;
    refs.blocoFontes.style.display = 'grid';
    const itens = [];
    for (const [nome, dado] of entradasFontes) {
      itens.push(el('div', { style: 'font-size:10px;text-transform:uppercase;letter-spacing:0.05em;color:#9cb0a5' }, nome));
      if (dado && typeof dado === 'object' && !Array.isArray(dado)) {
        for (const [k, v] of Object.entries(dado)) {
          itens.push(
            el('div', { style: 'display:flex;justify-content:space-between;gap:8px;font-size:10px' },
              el('span', { style: 'color:#c9d6cf' }, k),
              el('span', { style: 'color:#eef4f0;text-align:right;word-break:break-word' }, formatarValor(v)),
            ),
          );
        }
      } else {
        itens.push(el('div', { style: 'font-size:10px;color:#eef4f0' }, formatarValor(dado)));
      }
    }
    refs.blocoFontes.replaceChildren(...itens);
  }

  if (snap.memoriaMB) {
    const tot = snap.memoriaMB.totalMB !== null ? ` / ${fmt(snap.memoriaMB.totalMB, 1)}` : '';
    refs.blocoMemoria.hidden = false;
    refs.blocoMemoria.style.display = 'block';
    refs.blocoMemoria.textContent = `Memória JS: ${fmt(snap.memoriaMB.usadaMB, 1)}${tot} MB`;
  } else {
    refs.blocoMemoria.hidden = true;
    refs.blocoMemoria.style.display = 'none';
  }
}

function iniciarTimer() {
  if (timerId !== null || !temWindow) return;
  timerId = window.setInterval(atualizarPainel, INTERVALO_ATUALIZACAO_MS);
}

function pararTimer() {
  if (timerId === null || !temWindow) return;
  window.clearInterval(timerId);
  timerId = null;
}

function abrirPainelSePronto() {
  if (!visivel || !temDoc) return;
  if (document.body) {
    garantirPainel();
    if (painel) {
      painel.hidden = false;
      painel.style.display = 'grid';
      atualizarPainel();
      iniciarTimer();
    }
  } else {
    document.addEventListener('DOMContentLoaded', abrirPainelSePronto, { once: true });
  }
}

function mostrar(persistir = true) {
  if (persistir) salvarPreferencia(true);
  visivel = true;
  abrirPainelSePronto();
  return true;
}

function ocultar(persistir = true) {
  if (persistir) salvarPreferencia(false);
  visivel = false;
  pararTimer();
  for (const st of fases.values()) st.aberta = false;
  if (painel) {
    painel.hidden = true;
    painel.style.display = 'none';
  }
  return false;
}

function alternar() {
  return visivel ? ocultar(true) : mostrar(true);
}

function tratarTecla(e) {
  if (!e || !e.altKey || e.ctrlKey || e.metaKey || e.shiftKey) return;
  if (e.key?.toLowerCase() !== 'p') return;
  const tag = e.target?.tagName;
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || e.target?.isContentEditable) return;
  e.preventDefault();
  alternar();
}

export const medidor = {
  ativo,
  mostrar,
  ocultar,
  alternar,
  inicio,
  fim,
  registrarQuadro,
  registrarFonte,
  configurarAcoes,
  snapshot,
  relatorio,
  resetar,
};

if (temWindow) {
  window.__VALE_PERF__ = {
    mostrar,
    ocultar,
    alternar,
    relatorio,
    snapshot,
    resetar,
    modoGpu: (valor) => (valor === undefined ? lerModoGpu() : acionarAlternarGpu(valor)),
  };
  window.addEventListener('keydown', tratarTecla);
  if (lerAtivacaoInicial()) mostrar(false);
}
