// Carregamento sob demanda e pintura progressiva dos blocos do mapa (16 × 16 casas).
// Zero bundler, zero dependências externas, zero BigInt.

export const TAM_BLOCO_MAPA = 16;
export const LIMITE_LRU_BLOCOS = 48;
export const MAX_BLOCOS_LOTE = 24;

const COOLDOWN_ERRO_MS = 3000;
const MAX_COOLDOWN_ERRO_MS = 30_000;
const TIMEOUT_LOTE_MS = 10_000;
const ORCAMENTO_IDLE_MS = 4;
const MAX_CONCORRENCIA_LOTES = 2;
const MAX_TILE_TERRENO = 14;

function criarSinalTimeout(ms) {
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

const agendarOcioso = fn => {
  if (typeof requestIdleCallback === 'function') return { tipo: 'idle', id: requestIdleCallback(fn, { timeout: 200 }) };
  return { tipo: 'timeout', id: setTimeout(() => fn({ timeRemaining: () => ORCAMENTO_IDLE_MS, didTimeout: false }), 16) };
};
const cancelarOcioso = handle => {
  if (!handle) return;
  if (handle.tipo === 'idle' && typeof cancelIdleCallback === 'function') cancelIdleCallback(handle.id);
  else clearTimeout(handle.id);
};

function fecharBitmap(valor) {
  if (!valor) return;
  if (typeof ImageBitmap !== 'undefined' && valor instanceof ImageBitmap) valor.close();
  else if (typeof valor.close === 'function') valor.close();
}

function paraBytes(buf) {
  if (buf instanceof Uint8Array) return buf;
  if (ArrayBuffer.isView(buf)) return new Uint8Array(buf.buffer, buf.byteOffset, buf.byteLength);
  if (buf instanceof ArrayBuffer) return new Uint8Array(buf);
  throw new TypeError('Pacote de blocos inválido: esperado ArrayBuffer ou TypedArray.');
}

/**
 * Decodifica pacote binário de blocos do mapa:
 * cabeçalho (4 bytes): versao (u8=1), tamBloco (u8=1..64), count (u16 LE)
 * bloco: bx (u8), by (u8), z (u8), flags (u8), tiles empacotados 4-bit (ceil(tam^2/2) bytes).
 */
export function desempacotarPacoteBlocos(buf) {
  const b = paraBytes(buf);
  if (b.byteLength < 4) throw new Error('Pacote de blocos truncado: cabeçalho menor que 4 bytes.');
  const view = new DataView(b.buffer, b.byteOffset, b.byteLength);
  const versao = b[0];
  if (versao !== 1) throw new Error(`Versão de pacote de blocos não suportada: ${versao}.`);
  const tamBloco = b[1];
  if (tamBloco < 1 || tamBloco > 64) throw new Error(`Tamanho de bloco inválido: ${tamBloco}.`);
  const count = view.getUint16(2, true);
  const nTiles = tamBloco * tamBloco;
  const bytesTiles = (nTiles + 1) >> 1;
  const tamanhoBloco = 4 + bytesTiles;
  const esperado = 4 + count * tamanhoBloco;
  if (b.byteLength < esperado) {
    throw new Error(`Pacote de blocos truncado: ${b.byteLength} < ${esperado} bytes.`);
  }
  const blocos = new Array(count);
  for (let i = 0; i < count; i++) {
    const off = 4 + i * tamanhoBloco;
    const bx = b[off];
    const by = b[off + 1];
    const z = b[off + 2];
    const flags = b[off + 3];
    const tiles = new Uint8Array(nTiles);
    const base = off + 4;
    for (let j = 0; j < bytesTiles; j++) {
      const byte = b[base + j];
      const idx = j << 1;
      const lo = byte & 0x0F;
      tiles[idx] = lo <= MAX_TILE_TERRENO ? lo : 0;
      if (idx + 1 < nTiles) {
        const hi = (byte >>> 4) & 0x0F;
        tiles[idx + 1] = hi <= MAX_TILE_TERRENO ? hi : 0;
      }
    }
    blocos[i] = { bx, by, z, flags, tiles };
  }
  return { versao, tamBloco, blocos };
}

/**
 * Gerenciador de streaming de blocos do mapa com LRU, conversão ociosa para ImageBitmap
 * e fila de pintura respeitando orçamento por quadro.
 */
export function criarGerenciadorBlocos({
  lado,
  urlBlocos,
  chao,
  blocosIniciais,
  pintarFn,
  aoAtualizar,
  aoCompletar,
  aoLimiteTaxa,
}) {
  const nb = Math.ceil(lado / TAM_BLOCO_MAPA);
  const total = nb * nb;
  const temUrl = typeof urlBlocos === 'string' && urlBlocos.length > 0;
  const carregados = new Uint8Array(total);
  const emVoo = new Set();
  const cooldownAte = new Map();
  const falhasBloco = new Map();
  const cache = new Map();
  const bitmapEmCurso = new Set();
  const filaPintura = [];
  const emFilaSet = new Set();
  const sujos = new Set();
  const pendentesQuadro = new Set();
  const filaLotes = [];
  const ctrlGerenciador = typeof AbortController === 'function' ? new AbortController() : null;

  let ativo = true;
  let lotesEmCurso = 0;
  let totalCarregados = 0;
  let completouNotificado = false;
  let limiteTaxaNotificado = false;
  let emQuadro = false;
  let pinturasNoQuadro = 0;
  let idIdlePintura = null;
  let chaoPintura = chao;

  const aoVoltarOnline = () => {
    if (!ativo) return;
    cooldownAte.clear();
    falhasBloco.clear();
  };
  if (typeof window !== 'undefined' && typeof window.addEventListener === 'function') {
    window.addEventListener('online', aoVoltarOnline);
  }

  const emLimite = (bx, by) => bx >= 0 && by >= 0 && bx < nb && by < nb;
  const chaveIdx = (bx, by) => by * nb + bx;

  function marcarCarregado(idx) {
    if (!carregados[idx]) {
      carregados[idx] = 1;
      totalCarregados++;
    }
  }

  function gravarBlocoNoChao(bx, by, tiles, tamBloco = TAM_BLOCO_MAPA) {
    if (!chao || !tiles) return;
    const baseX = bx * tamBloco;
    const baseY = by * tamBloco;
    for (let ty = 0; ty < tamBloco; ty++) {
      const gy = baseY + ty;
      if (gy >= lado) break;
      const rowChao = gy * lado;
      const rowTiles = ty * tamBloco;
      for (let tx = 0; tx < tamBloco; tx++) {
        const gx = baseX + tx;
        if (gx >= lado) break;
        chao[rowChao + gx] = tiles[rowTiles + tx];
      }
    }
  }

  if (!temUrl) {
    carregados.fill(1);
    totalCarregados = total;
    completouNotificado = true;
  } else if (Array.isArray(blocosIniciais)) {
    for (const item of blocosIniciais) {
      if (typeof item === 'number') {
        if (item >= 0 && item < total) marcarCarregado(item);
      } else if (item && typeof item === 'object') {
        const { bx, by, z = 0, tiles } = item;
        if (!emLimite(bx, by) || z !== 0) continue;
        if (tiles) gravarBlocoNoChao(bx, by, tiles, TAM_BLOCO_MAPA);
        marcarCarregado(chaveIdx(bx, by));
      }
    }
    if (totalCarregados >= total) completouNotificado = true;
  }

  function invalidarBloco(idx) {
    if (!cache.has(idx)) return;
    const valor = cache.get(idx);
    cache.delete(idx);
    fecharBitmap(valor);
  }

  function invalidarVizinhanca(bx, by) {
    for (let dy = -1; dy <= 1; dy++) {
      for (let dx = -1; dx <= 1; dx++) {
        const nx = bx + dx;
        const ny = by + dy;
        if (!emLimite(nx, ny)) continue;
        const nIdx = chaveIdx(nx, ny);
        if (dx === 0 && dy === 0) {
          sujos.delete(nIdx);
          invalidarBloco(nIdx);
        } else if (cache.has(nIdx)) {
          sujos.add(nIdx);
          enfileirarPintura(nIdx);
        }
      }
    }
  }

  function cacheGet(idx) {
    if (!cache.has(idx)) return null;
    const valor = cache.get(idx);
    cache.delete(idx);
    cache.set(idx, valor);
    return valor;
  }

  function cacheSet(idx, valor) {
    if (cache.has(idx)) {
      const anterior = cache.get(idx);
      cache.delete(idx);
      if (anterior !== valor) fecharBitmap(anterior);
    }
    cache.set(idx, valor);
    while (cache.size > LIMITE_LRU_BLOCOS) {
      const antigoKey = cache.keys().next().value;
      const antigoVal = cache.get(antigoKey);
      cache.delete(antigoKey);
      sujos.delete(antigoKey);
      fecharBitmap(antigoVal);
    }
  }

  function agendarConversaoBitmap(idx, canvas) {
    if (!ativo || typeof createImageBitmap !== 'function' || bitmapEmCurso.has(idx)) return;
    if (!canvas || (typeof ImageBitmap !== 'undefined' && canvas instanceof ImageBitmap)) return;
    agendarOcioso(() => {
      if (!ativo || cache.get(idx) !== canvas || bitmapEmCurso.has(idx)) return;
      bitmapEmCurso.add(idx);
      createImageBitmap(canvas).then(
        bmp => {
          bitmapEmCurso.delete(idx);
          if (!ativo || cache.get(idx) !== canvas) {
            fecharBitmap(bmp);
            return;
          }
          // set() em chave existente preserva a posição atual no LRU.
          cache.set(idx, bmp);
        },
        () => { bitmapEmCurso.delete(idx); },
      );
    });
  }

  function pintarECachear(bx, by, chaoRef) {
    if (typeof pintarFn !== 'function') return null;
    const idx = chaveIdx(bx, by);
    const canvas = pintarFn(chaoRef ?? chaoPintura, lado, bx, by);
    if (!canvas) return null;
    emFilaSet.delete(idx);
    sujos.delete(idx);
    cacheSet(idx, canvas);
    agendarConversaoBitmap(idx, canvas);
    return canvas;
  }

  function processarFilaPintura(deadline) {
    idIdlePintura = null;
    if (!ativo) return;
    const inicio = performance.now();
    let feitos = 0;
    while (filaPintura.length > 0) {
      if (feitos > 0 && (
        performance.now() - inicio >= ORCAMENTO_IDLE_MS
        || (deadline && !deadline.didTimeout && deadline.timeRemaining() <= 0.2)
      )) break;
      const idx = filaPintura.shift();
      emFilaSet.delete(idx);
      if (!carregados[idx] || (cache.has(idx) && !sujos.has(idx))) continue;
      const bx = idx % nb;
      const by = Math.floor(idx / nb);
      pintarECachear(bx, by, chaoPintura);
      feitos++;
    }
    if (filaPintura.length > 0) agendarProcessarFila();
  }

  function agendarProcessarFila() {
    if (idIdlePintura || filaPintura.length === 0) return;
    idIdlePintura = agendarOcioso(processarFilaPintura);
  }

  function enfileirarPintura(idx) {
    if (emFilaSet.has(idx) || (cache.has(idx) && !sujos.has(idx)) || !carregados[idx]) return;
    emFilaSet.add(idx);
    filaPintura.push(idx);
    if (!emQuadro) agendarProcessarFila();
  }

  function normalizarChave(item) {
    let bx = -1;
    let by = -1;
    if (typeof item === 'number') {
      if (item < 0 || item >= total) return null;
      bx = item % nb;
      by = Math.floor(item / nb);
    } else if (Array.isArray(item)) {
      bx = item[0];
      by = item[1];
    } else if (typeof item === 'string') {
      const partes = item.split(':');
      if (partes.length !== 2) return null;
      bx = Number(partes[0]);
      by = Number(partes[1]);
    } else if (item && typeof item === 'object') {
      bx = item.bx;
      by = item.by;
    }
    if (!Number.isInteger(bx) || !Number.isInteger(by) || !emLimite(bx, by)) return null;
    return { bx, by, idx: chaveIdx(bx, by) };
  }

  function aplicarPacote(buf) {
    if (!ativo) return [];
    const pacote = desempacotarPacoteBlocos(buf);
    if (pacote.tamBloco !== TAM_BLOCO_MAPA) {
      throw new Error(`Tamanho de bloco incompatível: ${pacote.tamBloco} != ${TAM_BLOCO_MAPA}.`);
    }
    const afetados = [];
    for (const bloco of pacote.blocos) {
      const { bx, by, z, flags, tiles } = bloco;
      if (!emLimite(bx, by)) continue;
      if (z === 0) {
        gravarBlocoNoChao(bx, by, tiles, pacote.tamBloco);
        const idx = chaveIdx(bx, by);
        marcarCarregado(idx);
        cooldownAte.delete(idx);
        falhasBloco.delete(idx);
        invalidarVizinhanca(bx, by);
      }
      afetados.push({ bx, by, z, flags });
    }
    if (afetados.length > 0) aoAtualizar?.(afetados);
    if (totalCarregados >= total && !completouNotificado) {
      completouNotificado = true;
      aoCompletar?.();
    }
    return afetados;
  }

  function registrarFalhaBloco(idx, retryAfterMs = 0) {
    const n = Math.min(4, falhasBloco.get(idx) ?? 0);
    falhasBloco.set(idx, n + 1);
    const backoff = Math.min(MAX_COOLDOWN_ERRO_MS, COOLDOWN_ERRO_MS * (2 ** n));
    cooldownAte.set(idx, Date.now() + Math.max(backoff, retryAfterMs));
  }

  function parseRetryAfterMs(header) {
    if (!header) return 0;
    const seg = Number(header.trim());
    if (Number.isFinite(seg) && seg > 0) return Math.min(60_000, Math.round(seg * 1000));
    return 0;
  }

  function criarSinalLote() {
    const timeout = criarSinalTimeout(TIMEOUT_LOTE_MS);
    if (!ctrlGerenciador) return timeout;
    if (typeof AbortSignal !== 'undefined' && typeof AbortSignal.any === 'function' && timeout.signal) {
      return { signal: AbortSignal.any([ctrlGerenciador.signal, timeout.signal]), limpar: timeout.limpar };
    }
    const local = typeof AbortController === 'function' ? new AbortController() : null;
    if (!local) return timeout;
    const abortar = () => local.abort();
    ctrlGerenciador.signal.addEventListener('abort', abortar, { once: true });
    if (timeout.signal) timeout.signal.addEventListener('abort', abortar, { once: true });
    return {
      signal: local.signal,
      limpar: () => {
        timeout.limpar();
        ctrlGerenciador.signal.removeEventListener('abort', abortar);
        timeout.signal?.removeEventListener('abort', abortar);
      },
    };
  }

  async function buscarUmLote(lote) {
    if (!ativo) {
      for (const p of lote) emVoo.delete(p.idx);
      return;
    }
    lote.sort((a, b) => a.idx - b.idx);
    const sep = urlBlocos.includes('?') ? '&' : '?';
    const bParam = lote.map(p => `${p.bx}:${p.by}`).join(',');
    const url = `${urlBlocos}${sep}b=${bParam}&z=0`;
    const { signal, limpar } = criarSinalLote();
    let retryAfterMs = 0;
    try {
      const resp = await fetch(url, signal ? { signal } : undefined);
      if (!ativo) return;
      if (!resp.ok) {
        if (resp.status === 429) {
          retryAfterMs = parseRetryAfterMs(resp.headers?.get?.('retry-after'));
          if (!limiteTaxaNotificado) {
            limiteTaxaNotificado = true;
            aoLimiteTaxa?.();
          }
        }
        throw new Error(`Falha ao baixar blocos (${resp.status}).`);
      }
      const buf = await resp.arrayBuffer();
      if (!ativo) return;
      aplicarPacote(buf);
      for (const p of lote) {
        emVoo.delete(p.idx);
        if (carregados[p.idx]) {
          cooldownAte.delete(p.idx);
          falhasBloco.delete(p.idx);
        } else {
          registrarFalhaBloco(p.idx, 0);
        }
      }
    } catch {
      for (const p of lote) {
        emVoo.delete(p.idx);
        if (ativo) registrarFalhaBloco(p.idx, retryAfterMs);
      }
    } finally {
      limpar();
    }
  }

  function drenarFilaLotes() {
    while (ativo && lotesEmCurso < MAX_CONCORRENCIA_LOTES && filaLotes.length > 0) {
      const item = filaLotes.shift();
      lotesEmCurso++;
      buscarUmLote(item.lote).finally(() => {
        lotesEmCurso--;
        item.resolve();
        drenarFilaLotes();
      });
    }
  }

  function baixarLote(chaves) {
    if (!ativo || !temUrl || !Array.isArray(chaves) || chaves.length === 0) return Promise.resolve();
    if (typeof navigator !== 'undefined' && navigator.onLine === false) return Promise.resolve();
    const agora = Date.now();
    const vistos = new Set();
    const pendentes = [];
    for (const item of chaves) {
      const norm = normalizarChave(item);
      if (!norm) continue;
      if (carregados[norm.idx] || emVoo.has(norm.idx) || vistos.has(norm.idx)) continue;
      if (agora < (cooldownAte.get(norm.idx) ?? 0)) continue;
      vistos.add(norm.idx);
      emVoo.add(norm.idx);
      pendentes.push(norm);
    }
    if (pendentes.length === 0) return Promise.resolve();

    const promessas = [];
    for (let i = 0; i < pendentes.length; i += MAX_BLOCOS_LOTE) {
      const lote = pendentes.slice(i, i + MAX_BLOCOS_LOTE);
      promessas.push(new Promise(resolve => { filaLotes.push({ lote, resolve }); }));
    }
    drenarFilaLotes();
    return Promise.all(promessas).then(() => {});
  }

  function garantirArea(tileX, tileY, raioBlocos = 1) {
    if (!temUrl) return Promise.resolve();
    const r = Math.max(0, Math.floor(raioBlocos));
    const bx0 = Math.floor(tileX / TAM_BLOCO_MAPA);
    const by0 = Math.floor(tileY / TAM_BLOCO_MAPA);
    const faltantes = [];
    for (let by = Math.max(0, by0 - r); by <= Math.min(nb - 1, by0 + r); by++) {
      for (let bx = Math.max(0, bx0 - r); bx <= Math.min(nb - 1, bx0 + r); bx++) {
        const idx = chaveIdx(bx, by);
        if (!carregados[idx]) {
          const d2 = (bx - bx0) * (bx - bx0) + (by - by0) * (by - by0);
          faltantes.push({ bx, by, idx, d2 });
        }
      }
    }
    if (faltantes.length === 0) return Promise.resolve();
    faltantes.sort((a, b) => a.d2 - b.d2);
    return baixarLote(faltantes);
  }

  function garantirTudo() {
    if (!temUrl || totalCarregados >= total) return Promise.resolve();
    const faltantes = [];
    for (let idx = 0; idx < total; idx++) {
      if (!carregados[idx] && !emVoo.has(idx)) faltantes.push(idx);
    }
    return baixarLote(faltantes);
  }

  function blocoCarregado(bx, by) {
    return emLimite(bx, by) && carregados[chaveIdx(bx, by)] === 1;
  }

  function obterCanvas(bx, by, chaoRef) {
    if (!emLimite(bx, by)) return null;
    if (chaoRef) chaoPintura = chaoRef;
    const idx = chaveIdx(bx, by);
    if (!carregados[idx]) {
      if (emQuadro) {
        pendentesQuadro.add(idx);
      } else if (!emVoo.has(idx) && Date.now() >= (cooldownAte.get(idx) ?? 0)) {
        baixarLote([idx]);
      }
      return null;
    }
    const pronto = cacheGet(idx);
    if (pronto) return pronto;
    if (emQuadro && pinturasNoQuadro >= 1) {
      enfileirarPintura(idx);
      return null;
    }
    if (emQuadro) pinturasNoQuadro++;
    return pintarECachear(bx, by, chaoRef ?? chaoPintura);
  }

  function definirChaoPintura(novoChao) {
    if (novoChao) chaoPintura = novoChao;
  }

  function invalidarTodos() {
    if (idIdlePintura) {
      cancelarOcioso(idIdlePintura);
      idIdlePintura = null;
    }
    for (const valor of cache.values()) fecharBitmap(valor);
    cache.clear();
    filaPintura.length = 0;
    emFilaSet.clear();
    sujos.clear();
  }

  function destruir() {
    ativo = false;
    ctrlGerenciador?.abort();
    if (typeof window !== 'undefined' && typeof window.removeEventListener === 'function') {
      window.removeEventListener('online', aoVoltarOnline);
    }
    invalidarTodos();
    pendentesQuadro.clear();
    while (filaLotes.length > 0) {
      const item = filaLotes.shift();
      for (const p of item.lote) emVoo.delete(p.idx);
      item.resolve();
    }
    emVoo.clear();
    cooldownAte.clear();
    falhasBloco.clear();
  }

  function iniciarQuadro() {
    emQuadro = true;
    pinturasNoQuadro = 0;
    pendentesQuadro.clear();
  }

  function encerrarQuadro() {
    emQuadro = false;
    if (pendentesQuadro.size > 0) {
      const faltam = [...pendentesQuadro];
      pendentesQuadro.clear();
      baixarLote(faltam);
    }
    if (filaPintura.length > 0) agendarProcessarFila();
  }

  function stats() {
    return {
      carregados: totalCarregados,
      total,
      emVoo: emVoo.size,
      pintados: cache.size,
      filaPintura: filaPintura.length,
      completo: totalCarregados >= total,
    };
  }

  return {
    iniciarQuadro,
    encerrarQuadro,
    aplicarPacote,
    baixarLote,
    garantirArea,
    garantirTudo,
    blocoCarregado,
    obterCanvas,
    definirChaoPintura,
    invalidarTodos,
    destruir,
    stats,
  };
}
