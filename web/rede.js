// Adaptador de rede resiliente (VEP-v2 binário com fallback automático para vale-v1 JSON).
// ES Module vanilla (zero bundler, zero deps). Isola o estado de protocolo de J.ent
// e entrega apenas Plain Objects `{}` / Arrays `[]` (exceto `mundo.chao: Uint8Array`).
import * as P from './protocolo.js';
import { TAM_BLOCO_MAPA, desempacotarPacoteBlocos } from './blocos_mapa.js';

const urlRelativaSegura = (u, fallback) => (
  typeof u === 'string' && u.startsWith('/') && !u.startsWith('//') ? u : fallback
);

function criarTimeoutFetch(ms) {
  if (typeof AbortSignal !== 'undefined' && typeof AbortSignal.timeout === 'function') {
    return { signal: AbortSignal.timeout(ms), limpar: () => {} };
  }
  if (typeof AbortController === 'function') {
    const ctrl = new AbortController();
    const id = setTimeout(() => ctrl.abort(), ms);
    return { signal: ctrl.signal, limpar: () => clearTimeout(id) };
  }
  return { signal: undefined, limpar: () => {} };
}

const CACHE_PREFIXO = 'vale_mundo_';
const CACHE_HASH_ATUAL = 'vale_mundo_hash';
const CHAO_MAX_TILE = 14; // web/pintura.js CHAO tem 15 entradas (0..14)
const WATCHDOG_MS = 45_000;
const WATCHDOG_INTERVALO_MS = 5_000;
const RESYNC_MIN_INTERVALO_MS = 1_000;
const RESYNC_RETRY_MS = 2_000;
const RESYNC_JANELA_MS = 10_000;
const RESYNC_MAX_NA_JANELA = 3;
const VIEWPORT_DEBOUNCE_MS = 250;
const RING_CAP = 256;
const MAX_PLAYER_META = 4096;
const CODIGO_MUITAS_ABAS = 4029; // o servidor avisa e fecha com este código quando a conta passa de 5 abas
const ESPERA_MUITAS_ABAS_MS = 60_000; // tenta de novo só de minuto em minuto, em vez do backoff de até 8 s

const OP_NOMES = {
  [P.OP_HELLO_C]: 'OP_HELLO_C',
  [P.OP_HELLO_S]: 'OP_HELLO_S',
  [P.OP_TICK]: 'OP_TICK',
  [P.OP_KEYFRAME]: 'OP_KEYFRAME',
  [P.OP_RESYNC]: 'OP_RESYNC',
  [P.OP_VISIBILITY]: 'OP_VISIBILITY',
  [P.OP_VIEWPORT]: 'OP_VIEWPORT',
  [P.OP_JSON_COLD]: 'OP_JSON_COLD',
};

const CHAVES_MAPA_EU = ['xp', 'mochila', 'cofre', 'desgaste', 'venda', 'grimorio', 'equipado', 'quadros'];
const CHAVES_LISTA_EU = ['contratos', 'dicas', 'chao'];

const clamp = (v, min, max) => (v < min ? min : v > max ? max : v);

function bytesParaBase64(bytes) {
  let bin = '';
  for (let i = 0; i < bytes.length; i += 4096) {
    bin += String.fromCharCode.apply(null, bytes.subarray(i, i + 4096));
  }
  return btoa(bin);
}

function base64ParaBytes(b64) {
  const bin = atob(b64);
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
  return out;
}

function hexPreview(bytes, limite = 32) {
  const n = Math.min(bytes.length, limite);
  let s = '';
  for (let i = 0; i < n; i++) {
    if (i) s += ' ';
    s += bytes[i].toString(16).padStart(2, '0');
  }
  if (bytes.length > limite) s += ' …';
  return s;
}

/**
 * Desempacota `/mapa.<ver>.bin` (4 bits por casa: par = nibble baixo, ímpar = nibble alto)
 * em `Uint8Array(lado * lado)`, limitando índices inválidos para nunca estourar `CHAO[tile]`.
 * @param {Uint8Array} bytes
 * @param {number} lado
 * @returns {Uint8Array}
 */
export function desempacotarMapa4Bit(bytes, lado) {
  if (!Number.isInteger(lado) || lado <= 0) throw new RangeError(`lado invalido: ${lado}`);
  const total = lado * lado;
  const esperado = (total + 1) >> 1;
  if (bytes.length < esperado) throw new RangeError(`mapa truncado: ${bytes.length} < ${esperado}`);
  const chao = new Uint8Array(total);
  let j = 0;
  for (let k = 0; k < esperado; k++) {
    const b = bytes[k];
    const t0 = b & 0x0f;
    chao[j++] = t0 <= CHAO_MAX_TILE ? t0 : 0;
    if (j < total) {
      const t1 = (b >>> 4) & 0x0f;
      chao[j++] = t1 <= CHAO_MAX_TILE ? t1 : 0;
    }
  }
  return chao;
}

/**
 * Empacota `Uint8Array(lado * lado)` de volta em 4 bits por casa (espelho de `desempacotarMapa4Bit`, zero BigInt).
 * @param {Uint8Array} chao
 * @returns {Uint8Array}
 */
export function empacotarMapa4Bit(chao) {
  const total = chao.length;
  const out = new Uint8Array((total + 1) >> 1);
  for (let i = 0; i < total; i += 2) {
    const lo = (chao[i] <= CHAO_MAX_TILE ? chao[i] : 0) & 0x0f;
    const hi = i + 1 < total ? ((chao[i + 1] <= CHAO_MAX_TILE ? chao[i + 1] : 0) & 0x0f) : 0;
    out[i >> 1] = lo | (hi << 4);
  }
  return out;
}

/**
 * Normaliza o objeto `mundo` (fresco ou vindo do cache): garante `cenario` como Array,
 * `chao` como `Uint8Array` e propriedades não-enumeráveis `configurable: true` em
 * `mundo.criaturas` para `eventos.criaturas` e `covil.criaturas`.
 */
function normalizarMundo(dados, chao, hello) {
  const criaturas = { ...(dados.criaturas ?? {}) };
  const mundo = {
    ...dados,
    t: 'mundo',
    versao: dados.versao ?? hello?.versao ?? '',
    conquistas: dados.conquistas ?? Boolean(hello?.conquistas),
    cenario: Array.isArray(dados.cenario) ? dados.cenario : [],
    criaturas,
    chao,
  };
  if (mundo.eventos?.criaturas) {
    for (const [k, c] of Object.entries(mundo.eventos.criaturas)) {
      Object.defineProperty(mundo.criaturas, k, {
        value: { ...c, chefe: true },
        configurable: true,
        enumerable: false,
      });
    }
  }
  if (mundo.covil?.criaturas) {
    const chefes = (mundo.covil.masmorras ?? []).map(q => q.chefe);
    for (const [k, c] of Object.entries(mundo.covil.criaturas)) {
      Object.defineProperty(mundo.criaturas, k, {
        value: { ...c, chefe: chefes.includes(k) },
        configurable: true,
        enumerable: false,
      });
    }
  }
  if (mundo.desafios) {
    for (const [k, d] of Object.entries(mundo.desafios)) {
      Object.defineProperty(mundo.criaturas, k, {
        value: { ...d.ficha, chefe: true },
        configurable: true,
        enumerable: false,
      });
    }
  }
  return mundo;
}

function lerCacheHash() {
  try {
    const h = localStorage.getItem(CACHE_HASH_ATUAL) || '';
    return h && localStorage.getItem(CACHE_PREFIXO + h) ? h : '';
  } catch {
    return '';
  }
}

function lerCacheMundo(hello) {
  if (!hello?.mundoHash) return null;
  try {
    const bruto = localStorage.getItem(CACHE_PREFIXO + hello.mundoHash);
    if (!bruto) return null;
    const item = JSON.parse(bruto);
    if (!item || item.v !== 1 || item.mundoHash !== hello.mundoHash) return null;
    if (hello.versao && item.versao !== hello.versao) return null;
    const d = item.dados;
    if (!d || typeof d !== 'object' || !Number.isInteger(d.lado) || d.lado <= 0) return null;
    if (!d.itens || !d.criaturas || !d.recursos || !d.pericias) return null;
    if (typeof item.mapa4b !== 'string' || !item.mapa4b) return null;
    if (Boolean(d.eventos) !== Boolean(hello.eventosAtivo)) return null;
    if (Boolean(d.covil) !== Boolean(hello.covilAtivo)) return null;
    if (Boolean(d.folego) !== Boolean(hello.folegoAtivo)) return null;
    if (d.conquistas !== undefined && Boolean(d.conquistas) !== Boolean(hello.conquistas)) return null;
    const mapaBytes = base64ParaBytes(item.mapa4b);
    const chao = desempacotarMapa4Bit(mapaBytes, d.lado);
    return normalizarMundo(d, chao, hello);
  } catch {
    return null;
  }
}

function salvarCacheMundo(hello, dados, mapaBytes) {
  if (!hello?.mundoHash) return;
  try {
    const chaveAlvo = CACHE_PREFIXO + hello.mundoHash;
    const apagar = [];
    for (let i = 0; i < localStorage.length; i++) {
      const k = localStorage.key(i);
      if (k && k.startsWith(CACHE_PREFIXO) && k !== chaveAlvo && k !== CACHE_HASH_ATUAL) {
        apagar.push(k);
      }
    }
    for (const k of apagar) localStorage.removeItem(k);
    const dadosLimpos = { ...dados };
    delete dadosLimpos.chao;
    const pacote = JSON.stringify({
      v: 1,
      versao: hello.versao ?? dados.versao ?? '',
      mundoHash: hello.mundoHash,
      dados: dadosLimpos,
      mapa4b: bytesParaBase64(mapaBytes),
    });
    localStorage.setItem(chaveAlvo, pacote);
    localStorage.setItem(CACHE_HASH_ATUAL, hello.mundoHash);
  } catch {
    // Modo privado ou cota cheia: segue operando normalmente em memória.
  }
}

function clonarEntidadePublica(ent) {
  if (ent.k === 'j') {
    return {
      i: ent.i,
      k: 'j',
      n: ent.n,
      x: ent.x,
      y: ent.y,
      d: ent.d,
      v: ent.v,
      m: ent.m,
      l: ent.l,
      r: ent.r,
      c: ent.c,
      a: ent.a.slice(),
      q: [ent.q[0], ent.q[1]],
      z: ent.z,
    };
  }
  if (ent.k === 'c') {
    return {
      i: ent.i,
      k: 'c',
      t: ent.t,
      x: ent.x,
      y: ent.y,
      d: ent.d,
      v: ent.v,
      m: ent.m,
      ev: ent.ev,
    };
  }
  return {
    i: ent.i,
    k: 'r',
    t: ent.t,
    x: ent.x,
    y: ent.y,
    g: ent.g,
  };
}

function normAparencia(a) {
  return Array.isArray(a) && a.length === 9 ? [...a, 0] : a;
}

function normalizarFx(lista) {
  if (!lista?.length) return [];
  const out = new Array(lista.length);
  for (let i = 0; i < lista.length; i++) {
    const f = lista[i];
    if (f.k === 'pedra_batch') {
      out[i] = { k: 'pedra_batch', ms: f.ms, pedras: f.pedras ?? f.pontos ?? [] };
    } else {
      out[i] = f;
    }
  }
  return out;
}

function criarEuPadrao(cat) {
  const xp = {};
  if (cat?.pericias) {
    for (let i = 0; i < cat.pericias.length; i++) xp[cat.pericias[i]] = 0;
  }
  return {
    vida: 1,
    vidaMax: 1,
    ouro: 0,
    xp,
    mochila: {},
    cofre: {},
    desgaste: {},
    venda: {},
    grimorio: {},
    equipado: {},
    quadros: {},
    contratos: [],
    dicas: [],
    chao: [],
    aparencia: [0, 0, 0, 0, 0, 0, 0, 0, 0, 0],
    instintos: { curar_abaixo: 0, fugir_abaixo: 0, mochila_cheia: 'depositar', revidar: false, esquivar: false },
    ataque: 0,
    defesa: 0,
    espacos: 20,
    alforje: null,
    conserto: 0,
    renova: 0,
    plano: null,
    pensamento: '',
    primeiros: null,
    alvo: null,
    progresso: null,
    caido: false,
    veneno: false,
    fuga: false,
    assumido: false,
    agente: false,
    agenteMercado: true,
    agenteTetoOuroHora: 0,
    agenteGastoHora: 0,
    agenteVivo: false,
    guarda: false,
  };
}

function resumirFrame(frame) {
  if (!frame) return '';
  switch (frame.opcode) {
    case P.OP_HELLO_C:
      return `helloC v=${frame.helloC?.protoVer} hash=${frame.helloC?.mundoHash || '-'}`;
    case P.OP_HELLO_S:
      return `helloS v=${frame.helloS?.versao} ep=${frame.helloS?.epoch} hz=${frame.helloS?.tickHz}`;
    case P.OP_KEYFRAME:
    case P.OP_TICK: {
      const t = frame.tick;
      if (!t) return '';
      const partes = [];
      if (t.isKeyframe) partes.push(`room=${t.roomId}`);
      if (t.removes.length) partes.push(`rem=${t.removes.length}`);
      if (t.playerMetas.length) partes.push(`meta=${t.playerMetas.length}`);
      if (t.spawns.length) partes.push(`sp=${t.spawns.length}`);
      if (t.deltas.length) partes.push(`d=${t.deltas.length}`);
      if (t.fx.length) partes.push(`fx=${t.fx.length}`);
      if (t.cam) partes.push(`cam=${t.cam[0]},${t.cam[1]}`);
      if (t.euHot) partes.push(`eu=0x${t.euHot.dirtyMask.toString(16)}`);
      if (t.grupoVitals) partes.push(`grp=${t.grupoVitals.length}`);
      if (t.progresso) partes.push(`prog=${t.progresso.ativo}`);
      return partes.join(' ');
    }
    case P.OP_RESYNC:
      return `resync ep=${frame.resync?.epoch} seq=${frame.resync?.seq} r=${frame.resync?.reason}`;
    case P.OP_VISIBILITY:
      return `hidden=${frame.visibility?.hidden ? 1 : 0}`;
    case P.OP_VIEWPORT:
      return `vp=${frame.viewport?.rx}x${frame.viewport?.ry}`;
    case P.OP_JSON_COLD:
      return `cold t=${frame.jsonCold?.t ?? '?'}`;
    default:
      return `op=0x${frame.opcode?.toString(16)}`;
  }
}

/**
 * Cria o adaptador resiliente de WebSocket para `web/jogo.js`.
 * @param {{
 *   url?: string,
 *   onMensagem: (msg: object) => void,
 *   onConexao?: (conectado: boolean, motivo?: 'muitas_abas' | '') => void,
 *   onResetEntidades?: () => void,
 *   onVisibilidade?: (oculto: boolean) => void,
 *   antesDeConectar?: () => Promise<void> | void,
 *   comandoEntrada?: () => object,
 *   calcularViewport?: () => { rx: number, ry: number },
 * }} opts
 */
export function criarRede(opts) {
  const {
    onMensagem,
    onConexao,
    onResetEntidades,
    onVisibilidade,
    antesDeConectar,
    comandoEntrada = () => ({ t: 'entrar' }),
    calcularViewport = () => ({ rx: 16, ry: 12 }),
  } = opts;

  const wsUrl = opts.url || `${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/ws`;
  const suportaStream = typeof DecompressionStream === 'function' && typeof TextDecoder === 'function';
  const prevInspector = typeof window !== 'undefined' ? window.__VALE_PROTO__ : null;

  let debugAtivo = false;
  try {
    debugAtivo = new URLSearchParams(location.search).get('proto_debug') === '1';
  } catch { /* ambiente sem location.search */ }

  let forcarV1 = Boolean(prevInspector?.forceV1 || prevInspector?.forcarV1 || !suportaStream);
  let ws = null;
  let connAtual = null;
  let geracaoConexao = 0;
  let voltarTimer = 0;
  let tentativas = 0;
  let muitasAbasAte = 0;
  let ultimoRxMs = 0;
  let estavaOffline = false;

  /** @type {'HANDSHAKE' | 'SYNCING' | 'SYNCED' | 'FALLBACK_V1'} */
  let state = forcarV1 ? 'FALLBACK_V1' : 'HANDSHAKE';
  let modoAtual = 'none'; // 'vale-v2' | 'vale-v1' | 'none'

  // Estado de sessão VEP-v2 (completamente isolado de J.ent)
  const protoEnt = new Map();
  const playerMeta = new Map();
  let curEpoch = 0;
  let lastSeq = -1;
  let curRoomId = 0;
  let catalogo = null;
  let versaoCarregada = null;
  let mundoHashAtual = '';
  let mundoMemoria = null;
  let mundoMemoriaMeta = null;
  let ultimoHelloMundo = null;
  let ultimoDadosMundo = null;
  let ultimoMapaUrl = '';

  let euBase = null;
  let euColdRecebido = false;
  let euUltRecebido = 0;
  let grupoBase = null;
  let progressoBase = null;
  let entradaEnviada = false;

  // Controle de resync e auto-downgrade (>3 resyncs em 10s -> vale-v1)
  let ultimoResyncMs = -1e9;
  const resyncJanela = [];

  // Fila assíncrona ordenada (zero Promise quando filaAsync === null no hot-path!)
  let filaAsync = null;

  // Viewport atual negociado
  let ultimoRx = 16;
  let ultimoRy = 12;
  let viewportTimer = 0;

  // Contadores leves (zero alocação por frame) + ring buffer (só quando debugAtivo)
  let rxBytes = 0;
  let txBytes = 0;
  let totalFrames = 0;
  let totalResyncs = 0;
  let totalErros = 0;
  const bpsBuckets = new Uint32Array(5);
  const bpsSegs = new Int32Array(5);
  let ring = new Array(RING_CAP);
  let ringPos = 0;
  let ringLen = 0;

  function registrarBps(n) {
    const seg = Math.floor(performance.now() / 1000);
    const idx = seg % 5;
    if (bpsSegs[idx] !== seg) {
      bpsSegs[idx] = seg;
      bpsBuckets[idx] = n;
    } else {
      bpsBuckets[idx] += n;
    }
  }

  function calcularBps() {
    const agoraSeg = Math.floor(performance.now() / 1000);
    let soma = 0;
    for (let i = 0; i < 5; i++) {
      if (bpsSegs[i] > 0 && agoraSeg - bpsSegs[i] < 5) soma += bpsBuckets[i];
    }
    return Math.round(soma / 5);
  }

  function registrarFrameDebug(dir, mode, op, bytesLen, rawBytes, comp, epoch, seq, summary) {
    if (!debugAtivo) return;
    ring[ringPos] = {
      ts: Date.now(),
      dir,
      mode,
      op,
      opName: typeof op === 'number' ? (OP_NOMES[op] ?? `0x${op.toString(16)}`) : String(op),
      bytes: bytesLen,
      comp: !!comp,
      epoch: epoch ?? 0,
      seq: seq ?? 0,
      hex: rawBytes ? hexPreview(rawBytes) : '',
      summary: summary || '',
    };
    ringPos = (ringPos + 1) % RING_CAP;
    if (ringLen < RING_CAP) ringLen++;
  }

  function lerViewportSeguro() {
    const vp = calcularViewport?.() ?? { rx: 16, ry: 12 };
    return {
      rx: clamp(Math.round(vp.rx || 16), 11, 22),
      ry: clamp(Math.round(vp.ry || 12), 11, 17),
    };
  }

  function resetarEstadoSessao() {
    protoEnt.clear();
    playerMeta.clear();
    curEpoch = 0;
    lastSeq = -1;
    curRoomId = 0;
    euBase = null;
    euColdRecebido = false;
    euUltRecebido = 0;
    grupoBase = null;
    progressoBase = null;
    entradaEnviada = false;
    filaAsync = null;
  }

  function resetarEstadoPersonagem() {
    euBase = null;
    euColdRecebido = false;
    euUltRecebido = 0;
    grupoBase = null;
    progressoBase = null;
  }

  function enviarBinario(bytes, op, summary) {
    if (!ws || ws.readyState !== 1) return false;
    ws.send(bytes);
    txBytes += bytes.byteLength;
    registrarFrameDebug('tx', 'vale-v2', op, bytes.byteLength, bytes, false, 0, 0, summary);
    return true;
  }

  function enviarTextoJSON(obj) {
    if (!ws || ws.readyState !== 1) return false;
    const str = JSON.stringify(obj);
    ws.send(str);
    txBytes += str.length;
    if (debugAtivo) {
      registrarFrameDebug('tx', modoAtual, 'json', str.length, null, false, 0, 0, `t=${obj?.t ?? '?'}`);
    }
    return true;
  }

  function downgradeParaV1(motivo) {
    if (forcarV1 && modoAtual === 'vale-v1') return;
    forcarV1 = true;
    state = 'FALLBACK_V1';
    resyncJanela.length = 0;
    if (debugAtivo) {
      registrarFrameDebug('tx', 'vale-v1', 'downgrade', 0, null, false, curEpoch, lastSeq, motivo);
    }
    reconectar();
  }

  function pedirResync(reason, forcarAgora = false) {
    if (modoAtual !== 'vale-v2' || state === 'FALLBACK_V1') return false;
    state = 'SYNCING';
    const agora = performance.now();
    if (!forcarAgora && agora - ultimoResyncMs < RESYNC_MIN_INTERVALO_MS) {
      return false;
    }
    while (resyncJanela.length && agora - resyncJanela[0] > RESYNC_JANELA_MS) {
      resyncJanela.shift();
    }
    resyncJanela.push(agora);
    ultimoResyncMs = agora;
    totalResyncs++;

    if (!forcarAgora && resyncJanela.length > RESYNC_MAX_NA_JANELA) {
      downgradeParaV1(`resync_storm:${reason}`);
      return false;
    }

    const seqEnvio = lastSeq < 0 ? 0 : (lastSeq & 0xffff);
    const frame = P.codificarResync(curEpoch & 0xffff, seqEnvio, reason);
    return enviarBinario(frame, P.OP_RESYNC, `resync ep=${curEpoch} seq=${seqEnvio} r=${reason}`);
  }

  function atualizarTimersEuAntesDeEmitir(agora, maskAtualizada) {
    if (!euBase) return;
    const dt = euUltRecebido > 0 ? Math.max(0, agora - euUltRecebido) : 0;
    if (dt > 0) {
      if (!(maskAtualizada & P.EU_PROGRESSO) && euBase.progresso) {
        euBase.progresso = { ...euBase.progresso, resta: Math.max(0, euBase.progresso.resta - dt) };
      }
      if (!(maskAtualizada & P.EU_CHAO) && euBase.chao?.length) {
        euBase.chao = euBase.chao.map(s => ({ ...s, resta: Math.max(0, s.resta - dt) }));
      }
    }
    euUltRecebido = agora;
  }

  function emitirEu(agora) {
    if (!euBase || !euColdRecebido) return;
    onMensagem({ t: 'eu', ...euBase, recebido: agora });
  }

  function aplicarEuHot(eh) {
    if (!euBase) euBase = criarEuPadrao(catalogo);
    const agora = performance.now();
    const mask = eh.dirtyMask ?? 0;
    atualizarTimersEuAntesDeEmitir(agora, mask);

    if (mask & P.EU_VIDA) {
      euBase.vida = eh.vida;
      euBase.vidaMax = eh.vidaMax;
    }
    if (mask & P.EU_OURO) {
      euBase.ouro = eh.ouro;
    }
    if (mask & P.EU_XP) {
      const xp = { ...(euBase.xp ?? {}) };
      for (const x of eh.xp) {
        if (x.pericia) xp[x.pericia] = x.val;
      }
      euBase.xp = xp;
    }
    if (mask & P.EU_INV) {
      const mochila = { ...(euBase.mochila ?? {}) };
      for (const iv of eh.inv) {
        if (!iv.item) continue;
        if (iv.qtd <= 0) delete mochila[iv.item];
        else mochila[iv.item] = iv.qtd;
      }
      euBase.mochila = mochila;
    }
    if (mask & P.EU_DESGASTE) {
      const desgaste = { ...(euBase.desgaste ?? {}) };
      for (const dg of eh.desgaste) {
        if (!dg.item) continue;
        if (dg.val === null || dg.val100 === P.DESGASTE_REMOVER) delete desgaste[dg.item];
        else desgaste[dg.item] = dg.val;
      }
      euBase.desgaste = desgaste;
    }
    if (mask & P.EU_CHAO) {
      euBase.chao = eh.chao.map(ch => ({
        i: ch.i,
        x: ch.x,
        y: ch.y,
        item: ch.item,
        n: ch.n,
        resta: ch.resta,
      }));
    }
    if (mask & P.EU_ALVO) {
      euBase.alvo = eh.alvo;
    }
    if (mask & P.EU_PROGRESSO) {
      euBase.progresso = eh.progresso ? { resta: eh.progresso.resta, dur: eh.progresso.dur } : null;
    }
    if (mask & P.EU_FLAGS) {
      euBase.caido = !!eh.caido;
      euBase.veneno = !!eh.veneno;
      euBase.fuga = !!eh.fuga;
      euBase.assumido = !!eh.assumido;
      euBase.agente = !!eh.agente;
      euBase.agenteVivo = !!eh.agenteVivo;
      euBase.guarda = !!eh.guarda;
    }

    emitirEu(agora);
  }

  function aplicarEuCold(msg) {
    if (!euBase) euBase = criarEuPadrao(catalogo);
    const agora = performance.now();
    const maskCold = (msg.chao !== undefined ? P.EU_CHAO : 0) | (msg.progresso !== undefined ? P.EU_PROGRESSO : 0);
    atualizarTimersEuAntesDeEmitir(agora, maskCold);

    for (const [k, v] of Object.entries(msg)) {
      if (k === 't') continue;
      if (v === null && CHAVES_MAPA_EU.includes(k)) {
        euBase[k] = {};
      } else if (v === null && CHAVES_LISTA_EU.includes(k)) {
        euBase[k] = [];
      } else if (k === 'aparencia') {
        euBase[k] = normAparencia(v);
      } else {
        euBase[k] = v;
      }
    }
    euColdRecebido = true;
    emitirEu(agora);
  }

  function aplicarGrupoVitals(vitals) {
    if (!grupoBase || !Array.isArray(grupoBase.membros)) return;
    const porId = Object.create(null);
    for (let i = 0; i < vitals.length; i++) {
      const gv = vitals[i];
      if (gv.i) porId[gv.i] = gv;
    }
    const novosMembros = grupoBase.membros.map(mb => {
      const gv = porId[mb.i];
      if (!gv) return { ...mb };
      if (gv.flags & P.GRUPO_HAS_STATS) {
        return { i: mb.i, nome: mb.nome, v: gv.v, m: gv.m, l: gv.l, c: gv.c, x: gv.x, y: gv.y };
      }
      return { i: mb.i, nome: mb.nome };
    });
    grupoBase = { ...grupoBase, membros: novosMembros };
    onMensagem({
      t: 'grupo',
      convites: Array.isArray(grupoBase.convites) ? grupoBase.convites.slice() : [],
      lider: grupoBase.lider ?? null,
      membros: novosMembros,
    });
  }

  function aplicarProgressoTick(pr) {
    if (pr.ativo === P.PROG_INATIVO) {
      progressoBase = null;
      onMensagem({ t: 'progresso', p: null });
      return;
    }
    const ganhoSeguro = progressoBase?.ganho ?? {
      real: { xp: {}, itens: {}, ouro: 0 },
      previsto_ate_agora: { xp: {}, itens: {}, ouro: 0 },
      premissas: [],
    };
    const passoBase = progressoBase?.passo ?? {};
    progressoBase = {
      ...(progressoBase ?? {}),
      situacao: pr.situacao,
      atividade: pr.atividade,
      voltas: pr.voltas,
      volta: pr.volta,
      passos_concluidos: pr.passos_concluidos,
      passos_total: pr.passos_total,
      ativo_segundos: pr.ativo_segundos,
      falta_passo: pr.falta_passo,
      falta_plano: pr.falta_plano,
      passo: {
        ...passoBase,
        feito: pr.passo.feito,
        quantidade: pr.passo.quantidade,
        previsao: {
          ...(passoBase.previsao ?? {}),
          segundos: pr.passo.previsao.segundos,
          piso: pr.passo.previsao.piso,
        },
      },
      ganho: ganhoSeguro,
    };
    onMensagem({ t: 'progresso', p: { ...progressoBase } });
  }

  function salvarPlayerMetas(metas) {
    if (!metas?.length) return null;
    let tocadosMeta = null;
    for (let i = 0; i < metas.length; i++) {
      const m = metas[i];
      if (!m.id) continue;
      const meta = {
        lookVer: m.lookVer,
        n: m.nome,
        a: m.aparencia.slice(),
        q: [m.equip?.[0] ?? '', m.equip?.[1] ?? ''],
        r: m.patente,
        l: m.nivelCombate,
        m: m.vidaMax,
        c: m.c,
      };
      playerMeta.set(m.id, meta);
      const ent = protoEnt.get(m.id);
      if (ent && ent.k === 'j') {
        ent.lookVer = meta.lookVer;
        ent.n = meta.n;
        ent.a = meta.a.slice();
        ent.q = [meta.q[0], meta.q[1]];
        ent.r = meta.r;
        ent.l = meta.l;
        ent.m = meta.m;
        ent.c = meta.c;
        if (!tocadosMeta) tocadosMeta = new Set();
        tocadosMeta.add(m.id);
      }
    }
    if (playerMeta.size > MAX_PLAYER_META) {
      for (const id of playerMeta.keys()) {
        if (!protoEnt.has(id)) {
          playerMeta.delete(id);
          if (playerMeta.size <= MAX_PLAYER_META) break;
        }
      }
    }
    return tocadosMeta;
  }

  function construirSpawn(sp) {
    if (!sp.id) return null;
    if (sp.kind === P.SPAWN_JOGADOR) {
      const meta = playerMeta.get(sp.id);
      if (!meta || meta.lookVer !== sp.lookVer) return null;
      return {
        i: sp.id,
        k: 'j',
        lookVer: sp.lookVer,
        n: meta.n,
        x: sp.x,
        y: sp.y,
        d: sp.d,
        v: sp.vida,
        m: meta.m,
        l: meta.l,
        r: meta.r,
        c: meta.c,
        a: meta.a.slice(),
        q: [meta.q[0], meta.q[1]],
        z: sp.z,
      };
    }
    if (sp.kind === P.SPAWN_CRIATURA) {
      if (!sp.t) return null;
      return {
        i: sp.id,
        k: 'c',
        t: sp.t,
        x: sp.x,
        y: sp.y,
        d: sp.d,
        v: sp.vida,
        m: sp.vidaMax,
        ev: (sp.flags & P.SPAWN_FLAG_DESAFIO) ? 2 : (sp.ev ? 1 : 0),
      };
    }
    if (sp.kind === P.SPAWN_RECURSO) {
      if (!sp.t) return null;
      return {
        i: sp.id,
        k: 'r',
        t: sp.t,
        x: sp.x,
        y: sp.y,
        g: sp.cargas > 0 ? 1 : 0,
      };
    }
    return null;
  }

  function aplicarDeltaEm(ent, d) {
    const mask = d.mask;
    if (mask & P.DELTA_LOOK_VER) {
      const meta = playerMeta.get(d.id);
      if (!meta || meta.lookVer !== d.lookVer) return false;
      ent.lookVer = meta.lookVer;
      ent.n = meta.n;
      ent.a = meta.a.slice();
      ent.q = [meta.q[0], meta.q[1]];
      ent.r = meta.r;
      ent.l = meta.l;
      ent.m = meta.m;
      ent.c = meta.c;
    }
    if (mask & P.DELTA_POS) {
      ent.x = d.x;
      ent.y = d.y;
      ent.d = d.d;
    }
    if (mask & P.DELTA_VIDA) {
      ent.v = d.vida;
    }
    if (mask & P.DELTA_VIDA_MAX_NIVEL) {
      ent.m = d.vidaMax;
      if (ent.k === 'j') {
        ent.l = d.nivelCombate;
        const meta = playerMeta.get(d.id);
        if (meta) { meta.m = d.vidaMax; meta.l = d.nivelCombate; }
      }
    }
    if (mask & P.DELTA_ACAO_CONTROLE) {
      if (ent.k === 'j') {
        ent.z = d.z;
        ent.c = d.c;
        const meta = playerMeta.get(d.id);
        if (meta) meta.c = d.c;
      }
    }
    if (mask & P.DELTA_CARGAS) {
      if (ent.k === 'r') ent.g = d.cargas > 0 ? 1 : 0;
    }
    return true;
  }

  function processarKeyframe(tf) {
    salvarPlayerMetas(tf.playerMetas);

    const novas = new Map();
    for (let i = 0; i < tf.spawns.length; i++) {
      const ent = construirSpawn(tf.spawns[i]);
      if (!ent) {
        pedirResync(P.RESYNC_UNKNOWN_ENT);
        return;
      }
      novas.set(ent.i, ent);
    }
    for (let i = 0; i < tf.deltas.length; i++) {
      const d = tf.deltas[i];
      const ent = d.id ? novas.get(d.id) : null;
      if (!ent || !aplicarDeltaEm(ent, d)) {
        pedirResync(P.RESYNC_UNKNOWN_ENT);
        return;
      }
    }

    // Reset atômico de protoEnt (também limpa entidades de outra sala/Covil quando roomId muda)
    protoEnt.clear();
    const listaE = new Array(novas.size);
    let idx = 0;
    for (const [id, ent] of novas) {
      protoEnt.set(id, ent);
      listaE[idx++] = clonarEntidadePublica(ent);
    }

    curEpoch = tf.epoch;
    lastSeq = tf.seq;
    curRoomId = tf.roomId;
    state = 'SYNCED';

    const msgQ = { t: 'q', reset: true, e: listaE, s: [], f: normalizarFx(tf.fx) };
    if (tf.cam) msgQ.cam = [tf.cam[0], tf.cam[1]];
    onMensagem(msgQ);

    if (tf.euHot) aplicarEuHot(tf.euHot);
    if (tf.grupoVitals) aplicarGrupoVitals(tf.grupoVitals);
    if (tf.progresso) aplicarProgressoTick(tf.progresso);
  }

  function processarTick(tf) {
    if (state !== 'SYNCED') {
      if (state === 'SYNCING' && performance.now() - ultimoResyncMs >= RESYNC_RETRY_MS) {
        pedirResync(P.RESYNC_SEQ_GAP);
      }
      return;
    }
    const seqEsperado = (lastSeq + 1) & 0xffff;
    if (tf.epoch !== curEpoch || tf.seq !== seqEsperado) {
      pedirResync(P.RESYNC_SEQ_GAP);
      return;
    }

    // Atualiza playerMeta antes de validar spawns/deltas do mesmo tick
    const tocadosMeta = salvarPlayerMetas(tf.playerMetas);

    // Pré-validação atômica: nunca mutar protoEnt nem inserir entidade parcial em J.ent
    const removidos = tf.removes.length ? new Set(tf.removes) : null;
    const spawnsConstruidos = tf.spawns.length ? new Map() : null;
    for (let i = 0; i < tf.spawns.length; i++) {
      const ent = construirSpawn(tf.spawns[i]);
      if (!ent) {
        pedirResync(P.RESYNC_UNKNOWN_ENT);
        return;
      }
      spawnsConstruidos.set(ent.i, ent);
    }

    for (let i = 0; i < tf.deltas.length; i++) {
      const d = tf.deltas[i];
      if (!d.id) {
        pedirResync(P.RESYNC_UNKNOWN_ENT);
        return;
      }
      const existe = (spawnsConstruidos && spawnsConstruidos.has(d.id))
        || (protoEnt.has(d.id) && !(removidos && removidos.has(d.id)));
      if (!existe) {
        pedirResync(P.RESYNC_UNKNOWN_ENT);
        return;
      }
      if (d.mask & P.DELTA_LOOK_VER) {
        const meta = playerMeta.get(d.id);
        if (!meta || meta.lookVer !== d.lookVer) {
          pedirResync(P.RESYNC_UNKNOWN_ENT);
          return;
        }
      }
    }

    // Aplicação atômica
    const s = [];
    for (let i = 0; i < tf.removes.length; i++) {
      const id = tf.removes[i];
      if (!id) continue;
      protoEnt.delete(id);
      s.push(id);
    }

    const tocados = new Set();
    if (tocadosMeta) {
      for (const id of tocadosMeta) {
        if (protoEnt.has(id)) tocados.add(id);
      }
    }
    if (spawnsConstruidos) {
      for (const [id, ent] of spawnsConstruidos) {
        protoEnt.set(id, ent);
        tocados.add(id);
      }
    }
    for (let i = 0; i < tf.deltas.length; i++) {
      const d = tf.deltas[i];
      const ent = protoEnt.get(d.id);
      if (!ent || !aplicarDeltaEm(ent, d)) {
        pedirResync(P.RESYNC_UNKNOWN_ENT);
        return;
      }
      tocados.add(d.id);
    }

    lastSeq = tf.seq;

    const e = [];
    for (const id of tocados) {
      const ent = protoEnt.get(id);
      if (ent) e.push(clonarEntidadePublica(ent));
    }
    const f = normalizarFx(tf.fx);
    if (e.length || s.length || f.length || tf.cam) {
      const msgQ = { t: 'q', e, s, f };
      if (tf.cam) msgQ.cam = [tf.cam[0], tf.cam[1]];
      onMensagem(msgQ);
    }

    if (tf.euHot) aplicarEuHot(tf.euHot);
    if (tf.grupoVitals) aplicarGrupoVitals(tf.grupoVitals);
    if (tf.progresso) aplicarProgressoTick(tf.progresso);
  }

  function processarJsonCold(msg) {
    if (!msg || typeof msg !== 'object') return;
    if (msg.t === 'chats' && Array.isArray(msg.lista)) {
      for (let i = 0; i < msg.lista.length; i++) {
        onMensagem({ t: 'chat', ...msg.lista[i] });
      }
      return;
    }
    if (msg.t === 'eu_cold' || msg.t === 'eu') {
      aplicarEuCold(msg);
      return;
    }
    if (msg.t === 'grupo') {
      grupoBase = {
        convites: Array.isArray(msg.convites) ? msg.convites.slice() : [],
        lider: msg.lider ?? null,
        membros: Array.isArray(msg.membros) ? msg.membros.map(m => ({ ...m })) : [],
      };
      onMensagem(msg);
      return;
    }
    if (msg.t === 'progresso') {
      progressoBase = msg.p ? { ...msg.p, passo: msg.p.passo ? { ...msg.p.passo } : null } : null;
      onMensagem(msg);
      return;
    }
    if (msg.t === 'entrou' || msg.t === 'sessao_invalida') {
      resetarEstadoPersonagem();
      onMensagem(msg);
      return;
    }
    onMensagem(msg);
  }

  async function hidratarMundo(hello) {
    // 1. Reuso em memória na mesma aba
    if (
      mundoMemoria
      && mundoMemoriaMeta
      && mundoMemoriaMeta.mundoHash === hello.mundoHash
      && mundoMemoriaMeta.versao === hello.versao
      && mundoMemoriaMeta.eventosAtivo === Boolean(hello.eventosAtivo)
      && mundoMemoriaMeta.covilAtivo === Boolean(hello.covilAtivo)
      && mundoMemoriaMeta.folegoAtivo === Boolean(hello.folegoAtivo)
      && mundoMemoriaMeta.conquistas === Boolean(hello.conquistas)
    ) {
      return normalizarMundo(mundoMemoria, mundoMemoria.chao, hello);
    }

    // 2. Cache imutável em localStorage (`vale_mundo_<mundoHash>`)
    const doCache = lerCacheMundo(hello);
    if (doCache) {
      mundoMemoria = doCache;
      mundoMemoriaMeta = {
        mundoHash: hello.mundoHash,
        versao: hello.versao,
        eventosAtivo: Boolean(hello.eventosAtivo),
        covilAtivo: Boolean(hello.covilAtivo),
        folegoAtivo: Boolean(hello.folegoAtivo),
        conquistas: Boolean(hello.conquistas),
      };
      return doCache;
    }

    // 3. Download paralelo `/dados.<ver>.json` + blocos iniciais (ou `/mapa.<ver>.bin` completo)
    const dadosUrl = urlRelativaSegura(hello.dadosUrl, `/dados.${hello.versao}.json`);
    const mapaUrl = urlRelativaSegura(hello.mapaUrl, `/mapa.${hello.versao}.bin`);
    const blocosUrl = hello.mapaBlocosUrl ? urlRelativaSegura(hello.mapaBlocosUrl, '') : '';
    ultimoMapaUrl = mapaUrl;
    let dados;
    let chao;
    let blocosIniciais = null;
    let mapaBlocosUsado = '';

    if (blocosUrl) {
      const qsIniciais = '4:4,5:4,6:4,4:5,5:5,6:5,4:6,5:6,6:6';
      const sep = blocosUrl.includes('?') ? '&' : '?';
      const { signal, limpar } = criarTimeoutFetch(8000);
      let resDados;
      let resBlocos;
      try {
        [resDados, resBlocos] = await Promise.all([
          fetch(dadosUrl),
          fetch(`${blocosUrl}${sep}b=${qsIniciais}&z=0`, signal ? { signal } : undefined).catch(() => null),
        ]);
      } finally {
        limpar();
      }
      if (!resDados.ok) {
        const err = new Error(`falha ao baixar dados do mundo (${resDados.status})`);
        err.httpStatus = resDados.status;
        throw err;
      }
      dados = await resDados.json();
      if (resBlocos && resBlocos.ok) {
        try {
          const pacote = desempacotarPacoteBlocos(await resBlocos.arrayBuffer());
          const lado = dados.lado;
          const tam = pacote.tamBloco;
          if (tam !== TAM_BLOCO_MAPA || pacote.blocos.length === 0) {
            throw new Error(`pacote inicial inválido (tam=${tam}, count=${pacote.blocos.length})`);
          }
          const nb = Math.ceil(lado / TAM_BLOCO_MAPA);
          chao = new Uint8Array(lado * lado);
          chao.fill(4); // blocos ainda não baixados começam como água, nunca grama
          blocosIniciais = [];
          for (const bl of pacote.blocos) {
            if (bl.z !== 0 || bl.bx >= nb || bl.by >= nb) continue;
            for (let dy = 0; dy < tam; dy++) {
              const wy = bl.by * tam + dy;
              if (wy >= lado) break;
              for (let dx = 0; dx < tam; dx++) {
                const wx = bl.bx * tam + dx;
                if (wx >= lado) break;
                chao[wy * lado + wx] = bl.tiles[dy * tam + dx];
              }
            }
            blocosIniciais.push({ bx: bl.bx, by: bl.by, z: bl.z });
          }
          if (blocosIniciais.length === 0) throw new Error('nenhum bloco inicial válido');
          mapaBlocosUsado = blocosUrl;
        } catch {
          chao = null;
          blocosIniciais = null;
        }
      }
    } else {
      const [resDados, resMapa] = await Promise.all([fetch(dadosUrl), fetch(mapaUrl)]);
      if (!resDados.ok || !resMapa.ok) {
        const err = new Error(`falha ao baixar mundo (${resDados.status}/${resMapa.status})`);
        err.httpStatus = !resDados.ok ? resDados.status : resMapa.status;
        throw err;
      }
      const [dadosJson, mapaBuf] = await Promise.all([resDados.json(), resMapa.arrayBuffer()]);
      dados = dadosJson;
      const mapaBytes = new Uint8Array(mapaBuf);
      chao = desempacotarMapa4Bit(mapaBytes, dados.lado);
      salvarCacheMundo(hello, dados, mapaBytes);
    }

    if (!chao) {
      const resMapa = await fetch(mapaUrl);
      if (!resMapa.ok) {
        const err = new Error(`falha ao baixar mapa (${resMapa.status})`);
        err.httpStatus = resMapa.status;
        throw err;
      }
      const mapaBytes = new Uint8Array(await resMapa.arrayBuffer());
      chao = desempacotarMapa4Bit(mapaBytes, dados.lado);
      salvarCacheMundo(hello, dados, mapaBytes);
    }

    const mundo = normalizarMundo(dados, chao, hello);
    ultimoHelloMundo = hello;
    ultimoDadosMundo = dados;
    if (mapaBlocosUsado && blocosIniciais) {
      mundo.mapaBlocosUrl = mapaBlocosUsado;
      mundo.blocosIniciais = blocosIniciais;
    }
    mundoMemoria = mundo;
    mundoMemoriaMeta = {
      mundoHash: hello.mundoHash,
      versao: hello.versao,
      eventosAtivo: Boolean(hello.eventosAtivo),
      covilAtivo: Boolean(hello.covilAtivo),
      folegoAtivo: Boolean(hello.folegoAtivo),
      conquistas: Boolean(hello.conquistas),
    };
    return mundo;
  }

  async function processarHelloS(hello, conn) {
    if (conn !== connAtual) return;
    if (!hello || hello.protoVer !== P.VERSAO_PROTO || hello.schemaHash !== P.SCHEMA_HASH) {
      downgradeParaV1('hello_incompativel');
      return;
    }
    if (versaoCarregada !== null && hello.versao && hello.versao !== versaoCarregada) {
      location.reload();
      return;
    }

    let mundo;
    try {
      mundo = await hidratarMundo(hello);
    } catch (err) {
      if (conn !== connAtual) return;
      totalErros++;
      if (err?.httpStatus === 404 || err?.httpStatus === 501) {
        downgradeParaV1(`http_${err.httpStatus}`);
      } else {
        ws?.close(4001, 'mundo_fetch_erro');
      }
      return;
    }

    if (conn !== connAtual) return;
    versaoCarregada = mundo.versao || hello.versao || versaoCarregada;
    mundoHashAtual = hello.mundoHash || '';
    catalogo = P.criarCatalogo(mundo);
    curEpoch = hello.epoch ?? 0;
    lastSeq = -1;
    curRoomId = hello.roomId ?? 0;
    state = 'SYNCING';

    onMensagem(mundo);
    if (conn !== connAtual) return;
    if (!entradaEnviada) {
      entradaEnviada = true;
      enviarTextoJSON(comandoEntrada());
    }
  }

  function despacharFrameV2(frame, conn, rawBytes) {
    if (conn !== connAtual) return;
    if (debugAtivo) {
      registrarFrameDebug(
        'rx', 'vale-v2', frame.opcode, rawBytes.byteLength, rawBytes,
        frame.comp, frame.epoch, frame.seq, resumirFrame(frame),
      );
    }
    switch (frame.opcode) {
      case P.OP_HELLO_S:
        return processarHelloS(frame.helloS, conn);
      case P.OP_KEYFRAME:
        if (!catalogo) return;
        processarKeyframe(frame.tick);
        return;
      case P.OP_TICK:
        if (!catalogo) return;
        processarTick(frame.tick);
        return;
      case P.OP_JSON_COLD:
        processarJsonCold(frame.jsonCold);
        return;
      default:
        return;
    }
  }

  function tratarErroFrame(err, conn) {
    if (conn !== connAtual) return;
    totalErros++;
    if (debugAtivo) {
      registrarFrameDebug('rx', modoAtual, 'error', 0, null, false, curEpoch, lastSeq, String(err?.message || err));
    }
    if (modoAtual === 'vale-v2') {
      pedirResync(P.RESYNC_DECODE_ERR);
    }
  }

  function enfileirar(conn, fn) {
    if (!filaAsync) {
      try {
        const res = fn();
        if (res && typeof res.then === 'function') {
          const p = res.catch(err => tratarErroFrame(err, conn)).finally(() => {
            if (filaAsync === p) filaAsync = null;
          });
          filaAsync = p;
        }
      } catch (err) {
        tratarErroFrame(err, conn);
      }
      return;
    }
    const p = filaAsync.then(() => {
      if (conn !== connAtual) return;
      return fn();
    }).catch(err => tratarErroFrame(err, conn)).finally(() => {
      if (filaAsync === p) filaAsync = null;
    });
    filaAsync = p;
  }

  function tratarMensagemWS(ev, conn) {
    if (conn !== connAtual) return;
    estavaOffline = false;
    ultimoRxMs = performance.now();
    totalFrames++;

    try {
      const dado = ev.data;
      if (typeof dado === 'string') {
        rxBytes += dado.length;
        registrarBps(dado.length);
        enfileirar(conn, () => {
          if (conn !== connAtual) return;
          // Se o servidor rebaixou para vale-v1 durante o handshake, aceita sem atrito.
          if (modoAtual === 'vale-v2') {
            modoAtual = 'vale-v1';
            state = 'FALLBACK_V1';
            onResetEntidades?.();
          }
          const msg = JSON.parse(dado);
          if (msg?.t === 'q' && Array.isArray(msg.e)) {
            for (let i = 0; i < msg.e.length; i++) {
              const ent = msg.e[i];
              if (Array.isArray(ent?.a) && ent.a.length === 9) ent.a = [...ent.a, 0];
            }
          } else if (msg?.t === 'eu' && Array.isArray(msg.aparencia) && msg.aparencia.length === 9) {
            msg.aparencia = [...msg.aparencia, 0];
          }
          if (debugAtivo) {
            registrarFrameDebug('rx', 'vale-v1', 'json', dado.length, null, false, 0, 0, `t=${msg?.t ?? '?'}`);
          }
          if (msg?.t === 'mundo' && msg.versao) versaoCarregada = msg.versao;
          onMensagem(msg);
          if (!entradaEnviada && msg?.t === 'mundo') {
            entradaEnviada = true;
            enviarTextoJSON(comandoEntrada());
          }
        });
        return;
      }

      if (dado instanceof Blob) {
        enfileirar(conn, async () => {
          if (conn !== connAtual) return;
          const ab = await dado.arrayBuffer();
          if (conn !== connAtual) return;
          const u8 = new Uint8Array(ab);
          rxBytes += u8.byteLength;
          registrarBps(u8.byteLength);
          const frame = await P.decodificarFrame(u8, catalogo);
          return despacharFrameV2(frame, conn, u8);
        });
        return;
      }

      const u8 = dado instanceof Uint8Array ? dado : new Uint8Array(dado);
      rxBytes += u8.byteLength;
      registrarBps(u8.byteLength);

      enfileirar(conn, () => {
        if (conn !== connAtual) return;
        const cab = P.decodificarCabecalho(u8);
        if (cab.comp) {
          return P.decodificarFrame(u8, catalogo).then(frame => despacharFrameV2(frame, conn, u8));
        }
        const frame = P.decodificarFrameSync(u8, catalogo);
        return despacharFrameV2(frame, conn, u8);
      });
    } catch (err) {
      tratarErroFrame(err, conn);
    }
  }

  function agendarReconexao(espera = null) {
    clearTimeout(voltarTimer);
    if (espera != null) {
      voltarTimer = setTimeout(conectar, espera);
      return;
    }
    const teto = Math.min(8000, 500 * (2 ** Math.min(tentativas, 5)));
    tentativas++;
    const atraso = Math.random() * teto;
    voltarTimer = setTimeout(conectar, atraso);
  }

  async function conectar() {
    clearTimeout(voltarTimer);
    if (muitasAbasAte) {
      const falta = muitasAbasAte - performance.now();
      if (falta > 0) {
        voltarTimer = setTimeout(conectar, Math.ceil(falta));
        onConexao?.(false, 'muitas_abas');
        return;
      }
      muitasAbasAte = 0;
    }
    const minhaGeracao = ++geracaoConexao;
    if (antesDeConectar) await antesDeConectar();
    if (minhaGeracao !== geracaoConexao) return;

    const protocolos = forcarV1 ? [P.SUBPROTOCOLO_V1] : [P.SUBPROTOCOLO_V2, P.SUBPROTOCOLO_V1];
    const sock = new WebSocket(wsUrl, protocolos);
    sock.binaryType = 'arraybuffer';
    const conn = { sock, geracao: minhaGeracao };
    ws = sock;
    connAtual = conn;

    sock.onopen = () => {
      if (conn !== connAtual) return;
      tentativas = 0;
      muitasAbasAte = 0;
      estavaOffline = false;
      ultimoRxMs = performance.now();
      resetarEstadoSessao();
      onConexao?.(true);

      const usaV2 = !forcarV1 && sock.protocol === P.SUBPROTOCOLO_V2;
      if (usaV2) {
        modoAtual = 'vale-v2';
        state = 'HANDSHAKE';
        const { rx, ry } = lerViewportSeguro();
        ultimoRx = rx;
        ultimoRy = ry;
        const cachedHash = mundoHashAtual || lerCacheHash();
        const hello = P.codificarHelloC({
          protoVer: P.VERSAO_PROTO,
          schemaHash: P.SCHEMA_HASH,
          mundoHash: cachedHash,
          caps: 1,
          rx,
          ry,
          hidden: !!document.hidden,
        });
        enviarBinario(hello, P.OP_HELLO_C, `helloC hash=${cachedHash || '-'} vp=${rx}x${ry}`);
      } else {
        modoAtual = 'vale-v1';
        state = 'FALLBACK_V1';
        onResetEntidades?.();
        entradaEnviada = true;
        enviarTextoJSON(comandoEntrada());
      }
    };

    sock.onmessage = ev => tratarMensagemWS(ev, conn);

    sock.onclose = ev => {
      if (conn !== connAtual) return;
      ws = null;
      connAtual = null;
      modoAtual = 'none';
      resetarEstadoSessao();
      const muitasAbas = ev?.code === CODIGO_MUITAS_ABAS;
      onConexao?.(false, muitasAbas ? 'muitas_abas' : '');
      if (muitasAbas) {
        // Espera longa própria: não depende de `tentativas` (que onopen zera a cada tentativa).
        muitasAbasAte = performance.now() + ESPERA_MUITAS_ABAS_MS;
        agendarReconexao(ESPERA_MUITAS_ABAS_MS);
      } else {
        agendarReconexao();
      }
    };
  }

  function silenciar() {
    if (ws) {
      ws.onopen = ws.onmessage = ws.onclose = null;
    }
  }

  function reconectar() {
    clearTimeout(voltarTimer);
    muitasAbasAte = 0;
    geracaoConexao++;
    if (ws) {
      ws.onopen = ws.onmessage = ws.onclose = null;
      try { ws.close(); } catch { /* já fechado */ }
      ws = null;
    }
    connAtual = null;
    modoAtual = 'none';
    tentativas = 0;
    resetarEstadoSessao();
    onResetEntidades?.();
    conectar();
  }

  function enviar(msg) {
    if (!ws || ws.readyState !== 1) return false;
    return enviarTextoJSON(msg);
  }

  function conectado() {
    return !!ws && ws.readyState === 1;
  }

  // ----- Ciclo de vida: visibilitychange, viewport debounced, offline/online, watchdog 45s -----
  function aoMudarVisibilidade() {
    const oculto = !!document.hidden;
    if (!oculto && ws?.readyState === 1) {
      // Janela de tolerância de 10s ao voltar do background para o servidor responder ao OP_VISIBILITY
      ultimoRxMs = Math.max(ultimoRxMs, performance.now() - (WATCHDOG_MS - 10_000));
    }
    if (ws?.readyState === 1 && modoAtual === 'vale-v2' && state !== 'HANDSHAKE' && state !== 'FALLBACK_V1') {
      enviarBinario(P.codificarVisibility(oculto), P.OP_VISIBILITY, `hidden=${oculto ? 1 : 0}`);
    }
    onVisibilidade?.(oculto);
  }
  document.addEventListener('visibilitychange', aoMudarVisibilidade);

  function enviarViewportSeMudou() {
    const { rx, ry } = lerViewportSeguro();
    if (rx === ultimoRx && ry === ultimoRy) return;
    ultimoRx = rx;
    ultimoRy = ry;
    if (ws?.readyState === 1 && modoAtual === 'vale-v2' && state !== 'HANDSHAKE' && state !== 'FALLBACK_V1') {
      enviarBinario(P.codificarViewport(rx, ry), P.OP_VIEWPORT, `vp=${rx}x${ry}`);
    }
  }
  addEventListener('resize', () => {
    clearTimeout(viewportTimer);
    viewportTimer = setTimeout(enviarViewportSeMudou, VIEWPORT_DEBOUNCE_MS);
  });

  addEventListener('offline', () => {
    estavaOffline = true;
    onConexao?.(false);
  });
  addEventListener('online', () => {
    const tinhaCaido = estavaOffline;
    estavaOffline = false;
    if (!ws || ws.readyState === 3) {
      clearTimeout(voltarTimer);
      conectar();
    } else if (tinhaCaido || (ws.readyState === 1 && performance.now() - ultimoRxMs > 10_000)) {
      ws.close(4002, 'online_refresh');
    }
  });

  setInterval(() => {
    if (!ws || ws.readyState !== 1 || document.hidden) return;
    if (ultimoRxMs > 0 && performance.now() - ultimoRxMs > WATCHDOG_MS) {
      ws.close(4000, 'watchdog');
    }
  }, WATCHDOG_INTERVALO_MS);

  // ----- Inspetor DevTools: window.__VALE_PROTO__ -----
  const inspetor = {
    enable() {
      debugAtivo = true;
      return true;
    },
    disable() {
      debugAtivo = false;
      ring = new Array(RING_CAP);
      ringPos = 0;
      ringLen = 0;
      return false;
    },
    stats() {
      return {
        enabled: debugAtivo,
        mode: modoAtual,
        state,
        epoch: curEpoch,
        seq: lastSeq,
        roomId: curRoomId,
        rxBytes,
        txBytes,
        frames: totalFrames,
        resyncs: totalResyncs,
        errors: totalErros,
        bps: calcularBps(),
        playerMetaCount: playerMeta.size,
        entCount: protoEnt.size,
        forceJsonFallback: forcarV1,
        rx: ultimoRx,
        ry: ultimoRy,
        hidden: !!document.hidden,
        mundoHash: mundoHashAtual,
      };
    },
    frames() {
      const out = new Array(ringLen);
      const inicio = ringLen < RING_CAP ? 0 : ringPos;
      for (let i = 0; i < ringLen; i++) {
        out[i] = ring[(inicio + i) % RING_CAP];
      }
      return out;
    },
    dumpState() {
      const entities = {};
      for (const [id, ent] of protoEnt) entities[id] = clonarEntidadePublica(ent);
      const meta = {};
      for (const [id, m] of playerMeta) {
        meta[id] = { ...m, a: m.a.slice(), q: [m.q[0], m.q[1]] };
      }
      const agora = performance.now();
      return {
        stats: inspetor.stats(),
        entities,
        playerMeta: meta,
        euBase: euBase ? { ...euBase } : null,
        grupoBase: grupoBase ? { ...grupoBase, membros: grupoBase.membros?.map(m => ({ ...m })) ?? [] } : null,
        progressoBase: progressoBase ? { ...progressoBase } : null,
        resyncWindowCount: resyncJanela.filter(t => agora - t <= RESYNC_JANELA_MS).length,
      };
    },
    forceJsonFallback(sim) {
      forcarV1 = Boolean(sim);
      if (!forcarV1) {
        if (!suportaStream) {
          forcarV1 = true;
          return forcarV1;
        }
        resyncJanela.length = 0;
        state = 'HANDSHAKE';
      } else {
        state = 'FALLBACK_V1';
      }
      reconectar();
      return forcarV1;
    },
    resync() {
      if (modoAtual !== 'vale-v2' || !conectado()) return false;
      return pedirResync(P.RESYNC_TAB_RESUME, true);
    },
  };

  if (typeof window !== 'undefined') {
    window.__VALE_PROTO__ = inspetor;
  }

  function salvarMapaCompleto(chao) {
    if (!ultimoHelloMundo || !ultimoDadosMundo || !(chao instanceof Uint8Array)) return;
    if (chao.length !== ultimoDadosMundo.lado * ultimoDadosMundo.lado) return;
    salvarCacheMundo(ultimoHelloMundo, ultimoDadosMundo, empacotarMapa4Bit(chao));
    if (mundoMemoria) {
      mundoMemoria.chao = chao;
      mundoMemoria.mapaBlocosUrl = '';
      mundoMemoria.blocosIniciais = null;
    }
  }

  async function baixarMapaCompleto() {
    if (!ultimoHelloMundo || !ultimoDadosMundo || !ultimoMapaUrl) return null;
    const { signal, limpar } = criarTimeoutFetch(10_000);
    try {
      const resp = await fetch(ultimoMapaUrl, signal ? { signal } : undefined);
      if (!resp.ok) return null;
      const mapaBytes = new Uint8Array(await resp.arrayBuffer());
      const chao = desempacotarMapa4Bit(mapaBytes, ultimoDadosMundo.lado);
      salvarCacheMundo(ultimoHelloMundo, ultimoDadosMundo, mapaBytes);
      if (mundoMemoria) {
        mundoMemoria.chao = chao;
        mundoMemoria.mapaBlocosUrl = '';
        mundoMemoria.blocosIniciais = null;
      }
      return chao;
    } catch {
      return null;
    } finally {
      limpar();
    }
  }

  return {
    conectar,
    reconectar,
    silenciar,
    enviar,
    conectado,
    atualizarViewport: enviarViewportSeMudou,
    salvarMapaCompleto,
    baixarMapaCompleto,
    inspetor,
  };
}
