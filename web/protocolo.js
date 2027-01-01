// Codec VEP-v2 em ES Modules vanilla (zero bundler, zero deps, zero BigInt).
// Espelho bit-a-bit de internal/protocolo/protocolo.go.
// Todos os objetos decodificados são Plain Objects `{}` e Arrays `[]` normais
// (nunca Map/Set/TypedArray expostos na saída, preservando JSON.stringify em paineis.js).

export const VERSAO_PROTO = 2;
export const SCHEMA_ID = 'vep-v2.1';
export const SUBPROTOCOLO_V2 = 'vale-v2';
export const SUBPROTOCOLO_V1 = 'vale-v1';
export const LIMIAR_COMPRESSAO = 1024;
export const SEM_INDICE = 0xffff;
export const SEM_PATENTE = 0xff;
export const SEM_PREV_PISO = 0xff;
export const DESGASTE_REMOVER = 0xffff;

export const MAX_ARRAY = 4096;
export const MAX_STRING = 2048;
export const MAX_NOME = 64;
export const MAX_FRAME = 1 << 20; // 1 MiB
export const MAX_NUM_ID = 0x1fffffff;

export const FLAG_VER_MASK = 0x07;
export const FLAG_COMP = 0x08;
export const FLAG_HAS_SEQ = 0x10;
export const FLAG_URGENT = 0x20;

export const OP_HELLO_C = 0x01;
export const OP_HELLO_S = 0x02;
export const OP_TICK = 0x03;
export const OP_KEYFRAME = 0x04;
export const OP_RESYNC = 0x05;
export const OP_VISIBILITY = 0x06;
export const OP_VIEWPORT = 0x07;
export const OP_JSON_COLD = 0x10;

export const SEC_REMOVES = 0x01;
export const SEC_PLAYER_META = 0x02;
export const SEC_SPAWNS = 0x03;
export const SEC_DELTAS = 0x04;
export const SEC_FX = 0x05;
export const SEC_CAM = 0x06;
export const SEC_EU_HOT = 0x07;
export const SEC_GRUPO_VITALS = 0x08;
export const SEC_PROGRESSO_TICK = 0x09;

export const KIND_NONE = 0;
export const KIND_JOGADOR = 1;
export const KIND_CRIATURA = 2;
export const KIND_RECURSO = 3;
export const KIND_EVENTO = 4;
export const KIND_CHAO = 5;

export const SPAWN_JOGADOR = 1;
export const SPAWN_CRIATURA = 2;
export const SPAWN_RECURSO = 3;

export const DELTA_POS = 0x01;
export const DELTA_VIDA = 0x02;
export const DELTA_VIDA_MAX_NIVEL = 0x04;
export const DELTA_ACAO_CONTROLE = 0x08;
export const DELTA_CARGAS = 0x10;
export const DELTA_LOOK_VER = 0x20;
export const DELTA_HAS_EXT = 0x80;

export const EU_VIDA = 0x0001;
export const EU_OURO = 0x0002;
export const EU_XP = 0x0004;
export const EU_INV = 0x0008;
export const EU_DESGASTE = 0x0010;
export const EU_CHAO = 0x0020;
export const EU_ALVO = 0x0040;
export const EU_PROGRESSO = 0x0080;
export const EU_FLAGS = 0x0100;
export const EU_HAS_EXT = 0x8000;

export const EU_FLAG_CAIDO = 0x01;
export const EU_FLAG_VENENO = 0x02;
export const EU_FLAG_FUGA = 0x04;
export const EU_FLAG_ASSUMIDO = 0x08;
export const EU_FLAG_AGENTE = 0x10;
export const EU_FLAG_AGENTE_VIVO = 0x20;
export const EU_FLAG_GUARDA = 0x40;

export const FX_DANO = 0;
export const FX_VENENO = 1;
export const FX_AVISO = 2;
export const FX_TIRO = 3;
export const FX_CURA = 4;
export const FX_ITEM = 5;
export const FX_NIVEL = 6;
export const FX_CONQUISTA = 7;
export const FX_FALA = 8;
export const FX_SUSSURRO = 9;
export const FX_PONTO = 10;
export const FX_PENSAR = 11;
export const FX_POSE = 12;
export const FX_ABRIGO = 13;
export const FX_BRASA = 14;
export const FX_PEDRA_BATCH = 15;
export const FX_MORTE = 16;
export const FX_QUEDA = 17;

export const RESYNC_SEQ_GAP = 1;
export const RESYNC_UNKNOWN_ENT = 2;
export const RESYNC_DECODE_ERR = 3;
export const RESYNC_TAB_RESUME = 4;

export const SPAWN_FLAG_EVENTO = 0x01;
export const SPAWN_FLAG_DESAFIO = 0x02;
export const GRUPO_HAS_STATS = 0x01;
export const PROG_INATIVO = 0;
export const PROG_PAUSADO = 128;

export const ACOES_PADRAO = ['', 'corte', 'mineracao', 'pesca', 'coleta', 'oficio'];
export const CONTROLES_PADRAO = ['h', 'r', 'a', 'm'];
export const ATIVIDADES_PADRAO = [
  'andando', 'coletando', 'lutando', 'fabricando', 'descansando',
  'guardando', 'reabastecendo', 'esperando', 'recuando', 'caido', 'pausado',
];

const encUTF8 = new TextEncoder();
const decUTF8 = new TextDecoder('utf-8', { fatal: true });

/**
 * FNV-1a 32-bit em aritmética unsigned 32-bit pura (sem BigInt).
 * @param {Uint8Array | string} dado
 * @returns {number}
 */
export function fnv32a(dado) {
  const bytes = typeof dado === 'string' ? encUTF8.encode(dado) : dado;
  let h = 0x811c9dc5;
  for (let i = 0; i < bytes.length; i++) {
    h ^= bytes[i];
    h = Math.imul(h, 0x01000193) >>> 0;
  }
  return h >>> 0;
}

export const SCHEMA_HASH = fnv32a(SCHEMA_ID);

const KIND_PREFIX = ['', 'j', 'c', 'r', 'e', 's'];

/**
 * Converte ID canônico ("j42", "c0", "r10", "e7", "s3") para WireID uint32.
 * "" -> 0; inválido -> -1.
 * @param {string} id
 * @returns {number}
 */
export function parseWireId(id) {
  if (!id) return 0;
  if (typeof id !== 'string' || id.length < 2) return -1;
  let kind = 0;
  const c0 = id.charCodeAt(0);
  if (c0 === 106) kind = KIND_JOGADOR;      // 'j'
  else if (c0 === 99) kind = KIND_CRIATURA; // 'c'
  else if (c0 === 114) kind = KIND_RECURSO; // 'r'
  else if (c0 === 101) kind = KIND_EVENTO;  // 'e'
  else if (c0 === 115) kind = KIND_CHAO;    // 's'
  else return -1;
  let n = 0;
  for (let i = 1; i < id.length; i++) {
    const d = id.charCodeAt(i) - 48;
    if (d < 0 || d > 9) return -1;
    n = n * 10 + d;
    if (n > MAX_NUM_ID) return -1;
  }
  return (((n << 3) | kind) >>> 0);
}

/**
 * Reconstrói o ID canônico em string ("j42", "e7", "s3"). 0 -> "".
 * @param {number} w
 * @returns {string}
 */
export function formatWireId(w) {
  const u = w >>> 0;
  if (u === 0) return '';
  const p = KIND_PREFIX[u & 7];
  if (!p) return '';
  return p + (u >>> 3);
}

/**
 * Compacta 9 inteiros (0..15) em 5 bytes (nibbles LSB-first).
 * @param {number[]} a
 * @returns {Uint8Array}
 */
export function empacotarAparencia(a) {
  if (!Array.isArray(a) || a.length < 9) throw new RangeError('aparencia requer 9 campos');
  for (let i = 0; i < 9; i++) {
    const v = a[i];
    if (!Number.isInteger(v) || v < 0 || v > 15) throw new RangeError(`aparencia[${i}] fora de 0..15`);
  }
  const out = new Uint8Array(5);
  out[0] = (a[0] & 0x0f) | ((a[1] & 0x0f) << 4);
  out[1] = (a[2] & 0x0f) | ((a[3] & 0x0f) << 4);
  out[2] = (a[4] & 0x0f) | ((a[5] & 0x0f) << 4);
  out[3] = (a[6] & 0x0f) | ((a[7] & 0x0f) << 4);
  out[4] = a[8] & 0x0f;
  return out;
}

/**
 * Desempacota 5 bytes para Array normal de 9 inteiros (0..15).
 * @param {Uint8Array} b
 * @param {number} [off=0]
 * @returns {number[]}
 */
export function desempacotarAparencia(b, off = 0) {
  return [
    b[off] & 0x0f, (b[off] >>> 4) & 0x0f,
    b[off + 1] & 0x0f, (b[off + 1] >>> 4) & 0x0f,
    b[off + 2] & 0x0f, (b[off + 2] >>> 4) & 0x0f,
    b[off + 3] & 0x0f, (b[off + 3] >>> 4) & 0x0f,
    b[off + 4] & 0x0f,
  ];
}

const cmpASCII = (a, b) => (a < b ? -1 : a > b ? 1 : 0);

function dedupOrdenar(lista) {
  const s = new Set(lista);
  return [...s].sort(cmpASCII);
}

/**
 * Constrói tabelas determinísticas de interning a partir do objeto `mundo` (ou `/dados.<ver>.json`).
 * Inclui explicitamente `eventos.criaturas`, `covil.criaturas` e `desafios` (não-enumeráveis em `mundo.criaturas`).
 * @param {object} mundo
 */
export function criarCatalogo(mundo) {
  const itens = dedupOrdenar(Object.keys(mundo?.itens ?? {}));
  const criaturas = dedupOrdenar([
    ...Object.keys(mundo?.criaturas ?? {}),
    ...Object.keys(mundo?.eventos?.criaturas ?? {}),
    ...Object.keys(mundo?.covil?.criaturas ?? {}),
    ...Object.keys(mundo?.desafios ?? {}),
  ]);
  const recursos = dedupOrdenar(Object.keys(mundo?.recursos ?? {}));
  const periciasMap = mundo?.pericias ?? {};
  const pericias = dedupOrdenar(Object.keys(periciasMap));
  const periciasNomes = pericias.map(k => periciasMap[k] || k);

  const itemIdx = Object.create(null);
  itens.forEach((k, i) => { itemIdx[k] = i; });
  const criaturaIdx = Object.create(null);
  criaturas.forEach((k, i) => { criaturaIdx[k] = i; });
  const recursoIdx = Object.create(null);
  recursos.forEach((k, i) => { recursoIdx[k] = i; });
  const periciaIdx = Object.create(null);
  pericias.forEach((k, i) => {
    periciaIdx[k] = i;
    periciaIdx[periciasNomes[i]] = i;
  });

  return {
    itens,
    criaturas,
    recursos,
    pericias,
    periciasNomes,
    acoes: ACOES_PADRAO,
    controles: CONTROLES_PADRAO,
    atividades: ATIVIDADES_PADRAO,
    itemIdx,
    criaturaIdx,
    recursoIdx,
    periciaIdx,
    itemNome: idx => (idx === SEM_INDICE ? '' : (itens[idx] ?? '')),
    criaturaNome: idx => (idx === SEM_INDICE ? '' : (criaturas[idx] ?? '')),
    recursoNome: idx => (idx === SEM_INDICE ? '' : (recursos[idx] ?? '')),
    periciaChave: idx => pericias[idx] ?? '',
    periciaNome: idx => periciasNomes[idx] ?? pericias[idx] ?? '',
  };
}

// ===== Escritor binário com buffer reaproveitável (zero BigInt) =============

let poolEscrita = new Uint8Array(1024);

class Escritor {
  /** @param {Uint8Array} [buf] */
  constructor(buf) {
    this.b = buf || new Uint8Array(256);
    this.dv = new DataView(this.b.buffer, this.b.byteOffset, this.b.byteLength);
    this.pos = 0;
  }

  _garantir(n) {
    const req = this.pos + n;
    if (req <= this.b.length) return;
    let cap = this.b.length;
    while (cap < req) cap *= 2;
    const novo = new Uint8Array(cap);
    novo.set(this.b.subarray(0, this.pos));
    this.b = novo;
    this.dv = new DataView(this.b.buffer, this.b.byteOffset, this.b.byteLength);
  }

  u8(v) {
    this._garantir(1);
    this.b[this.pos++] = v & 0xff;
  }

  u16(v) {
    this._garantir(2);
    this.dv.setUint16(this.pos, v & 0xffff, true);
    this.pos += 2;
  }

  u32(v) {
    this._garantir(4);
    this.dv.setUint32(this.pos, v >>> 0, true);
    this.pos += 4;
  }

  uvarint(v) {
    if (!Number.isInteger(v) || v < 0 || v > Number.MAX_SAFE_INTEGER) {
      throw new RangeError(`uvarint invalido: ${v}`);
    }
    this._garantir(10);
    if (v < 0x80) {
      this.b[this.pos++] = v;
      return;
    }
    if (v <= 0x7fffffff) {
      let x = v;
      while (x >= 0x80) {
        this.b[this.pos++] = (x & 0x7f) | 0x80;
        x >>>= 7;
      }
      this.b[this.pos++] = x;
      return;
    }
    let x = v;
    while (x >= 0x80) {
      this.b[this.pos++] = (x % 128) | 0x80;
      x = Math.floor(x / 128);
    }
    this.b[this.pos++] = x;
  }

  bytes(arr) {
    this._garantir(arr.length);
    this.b.set(arr, this.pos);
    this.pos += arr.length;
  }

  str(s, maxLen = MAX_STRING) {
    const raw = encUTF8.encode(s ?? '');
    if (raw.length > maxLen) throw new RangeError(`string excede limite ${maxLen}`);
    this.uvarint(raw.length);
    this.bytes(raw);
  }

  secao(secId, corpo) {
    this.u8(secId);
    this.uvarint(corpo.length);
    this.bytes(corpo);
  }

  copia() {
    return this.b.slice(0, this.pos);
  }
}

// ===== Leitor binário estrito (zero BigInt) =================================

class Leitor {
  /**
   * @param {Uint8Array} b
   * @param {number} [inicio=0]
   * @param {number} [fim=b.length]
   */
  constructor(b, inicio = 0, fim = b.length) {
    this.b = b;
    this.dv = new DataView(b.buffer, b.byteOffset, b.byteLength);
    this.pos = inicio;
    this.fim = fim;
  }

  resto() { return this.fim - this.pos; }

  u8() {
    if (this.pos >= this.fim) throw new RangeError('buffer truncado (u8)');
    return this.b[this.pos++];
  }

  u16() {
    if (this.pos + 2 > this.fim) throw new RangeError('buffer truncado (u16)');
    const v = this.dv.getUint16(this.pos, true);
    this.pos += 2;
    return v;
  }

  u32() {
    if (this.pos + 4 > this.fim) throw new RangeError('buffer truncado (u32)');
    const v = this.dv.getUint32(this.pos, true);
    this.pos += 4;
    return v;
  }

  uvarint() {
    if (this.pos >= this.fim) throw new RangeError('buffer truncado (uvarint)');
    const b0 = this.b[this.pos++];
    if (b0 < 0x80) return b0;
    let val = b0 & 0x7f;
    let mult = 128;
    for (let i = 1; i < 8; i++) {
      if (this.pos >= this.fim) throw new RangeError('buffer truncado (uvarint)');
      const b = this.b[this.pos++];
      val += (b & 0x7f) * mult;
      if (val > Number.MAX_SAFE_INTEGER) throw new RangeError('uvarint excede safe integer');
      if (b < 0x80) return val;
      mult *= 128;
    }
    throw new RangeError('uvarint muito longo');
  }

  uvarint32() {
    const v = this.uvarint();
    if (v > 0xffffffff) throw new RangeError('uvarint excede uint32');
    return v >>> 0;
  }

  count(max) {
    const n = this.uvarint();
    if (n > max) throw new RangeError(`array excede limite ${max}`);
    return n;
  }

  bytesN(n) {
    if (n < 0 || this.pos + n > this.fim) throw new RangeError('buffer truncado (bytes)');
    const sub = this.b.subarray(this.pos, this.pos + n);
    this.pos += n;
    return sub;
  }

  str(maxLen = MAX_STRING) {
    const n = this.count(maxLen);
    return decUTF8.decode(this.bytesN(n));
  }
}

function montarByte0(comp, hasSeq, urgent) {
  return (VERSAO_PROTO & FLAG_VER_MASK) | (comp ? FLAG_COMP : 0) | (hasSeq ? FLAG_HAS_SEQ : 0) | (urgent ? FLAG_URGENT : 0);
}

function paraUint8(buf) {
  if (buf instanceof Uint8Array) return buf;
  if (buf instanceof ArrayBuffer) return new Uint8Array(buf);
  if (ArrayBuffer.isView(buf)) return new Uint8Array(buf.buffer, buf.byteOffset, buf.byteLength);
  throw new TypeError('esperado ArrayBuffer ou Uint8Array');
}

// ===== Codificadores C->S e utilitários =====================================

/** @param {{protoVer?:number, schemaHash?:number, mundoHash?:string, caps?:number, rx?:number, ry?:number, hidden?:boolean}} h */
export function codificarHelloC(h) {
  const raw = encUTF8.encode(JSON.stringify(h));
  const out = new Uint8Array(2 + raw.length);
  out[0] = montarByte0(false, false, false);
  out[1] = OP_HELLO_C;
  out.set(raw, 2);
  return out;
}

/** @param {number} epoch @param {number} seq @param {number} reason */
export function codificarResync(epoch, seq, reason) {
  const out = new Uint8Array(7);
  const dv = new DataView(out.buffer);
  out[0] = montarByte0(false, false, false);
  out[1] = OP_RESYNC;
  dv.setUint16(2, epoch & 0xffff, true);
  dv.setUint16(4, seq & 0xffff, true);
  out[6] = reason & 0xff;
  return out;
}

/** @param {boolean} hidden */
export function codificarVisibility(hidden) {
  return new Uint8Array([montarByte0(false, false, false), OP_VISIBILITY, hidden ? 1 : 0]);
}

/** @param {number} rx @param {number} ry */
export function codificarViewport(rx, ry) {
  return new Uint8Array([montarByte0(false, false, false), OP_VIEWPORT, rx & 0xff, ry & 0xff]);
}

/** @param {object | string} obj */
export function codificarJSONCold(obj) {
  const raw = encUTF8.encode(typeof obj === 'string' ? obj : JSON.stringify(obj));
  const out = new Uint8Array(2 + raw.length);
  out[0] = montarByte0(false, false, false);
  out[1] = OP_JSON_COLD;
  out.set(raw, 2);
  return out;
}

/**
 * Codifica OP_TICK / OP_KEYFRAME (usado em testes de paridade e ferramentas).
 * @param {object} f
 */
export function codificarTick(f) {
  const w = new Escritor(poolEscrita);
  w.pos = 0;
  const s = new Escritor();
  const isKf = !!f.isKeyframe;
  w.u8(montarByte0(false, true, !!f.urgent));
  w.u8(isKf ? OP_KEYFRAME : OP_TICK);
  w.u16(f.epoch ?? 0);
  w.u16(f.seq ?? 0);
  if (isKf) w.u32(f.roomId ?? 0);

  if (f.removes?.length) {
    s.pos = 0;
    s.uvarint(f.removes.length);
    for (const id of f.removes) s.uvarint(typeof id === 'string' ? parseWireId(id) : id);
    w.secao(SEC_REMOVES, s.b.subarray(0, s.pos));
  }

  if (f.playerMetas?.length) {
    s.pos = 0;
    s.uvarint(f.playerMetas.length);
    for (const m of f.playerMetas) {
      s.uvarint(typeof m.id === 'string' ? parseWireId(m.id) : m.id);
      s.u16(m.lookVer);
      s.str(m.nome, MAX_NOME);
      s.bytes(empacotarAparencia(m.aparencia));
      s.u16(m.arma ?? SEM_INDICE);
      s.u16(m.armadura ?? SEM_INDICE);
      s.u8(m.patente === null || m.patente === undefined ? SEM_PATENTE : m.patente);
      s.u8(m.nivelCombate ?? 0);
      s.uvarint(m.vidaMax ?? 0);
      s.u8(m.controle ?? 0);
    }
    w.secao(SEC_PLAYER_META, s.b.subarray(0, s.pos));
  }

  if (f.spawns?.length) {
    s.pos = 0;
    s.uvarint(f.spawns.length);
    for (const sp of f.spawns) {
      s.u8(sp.kind);
      s.uvarint(typeof sp.id === 'string' ? parseWireId(sp.id) : sp.id);
      if (sp.kind === SPAWN_JOGADOR) {
        s.u16(sp.lookVer ?? 0);
        s.u8(sp.x); s.u8(sp.y); s.u8(sp.dur10 ?? 0);
        s.uvarint(sp.vida ?? 0);
        s.u8(sp.acao ?? 0);
      } else if (sp.kind === SPAWN_CRIATURA) {
        s.u16(sp.tipoIdx);
        s.u8(sp.x); s.u8(sp.y); s.u8(sp.dur10 ?? 0);
        s.uvarint(sp.vida ?? 0);
        s.uvarint(sp.vidaMax ?? 0);
        s.u8(sp.flags ?? 0);
      } else if (sp.kind === SPAWN_RECURSO) {
        s.u16(sp.tipoIdx);
        s.u8(sp.x); s.u8(sp.y); s.u8(sp.cargas ?? 0);
      } else {
        throw new RangeError(`spawn kind invalido: ${sp.kind}`);
      }
    }
    w.secao(SEC_SPAWNS, s.b.subarray(0, s.pos));
  }

  if (f.deltas?.length) {
    s.pos = 0;
    s.uvarint(f.deltas.length);
    for (const d of f.deltas) {
      const mask = (d.mask ?? 0) | (d.ext?.length ? DELTA_HAS_EXT : 0);
      s.uvarint(typeof d.id === 'string' ? parseWireId(d.id) : d.id);
      s.u8(mask);
      if (mask & DELTA_POS) { s.u8(d.x); s.u8(d.y); s.u8(d.dur10 ?? 0); }
      if (mask & DELTA_VIDA) s.uvarint(d.vida);
      if (mask & DELTA_VIDA_MAX_NIVEL) { s.uvarint(d.vidaMax); s.u8(d.nivelCombate); }
      if (mask & DELTA_ACAO_CONTROLE) { s.u8(d.acao); s.u8(d.controle); }
      if (mask & DELTA_CARGAS) s.u8(d.cargas);
      if (mask & DELTA_LOOK_VER) s.u16(d.lookVer);
      if (mask & DELTA_HAS_EXT) {
        const ext = d.ext ? paraUint8(d.ext) : new Uint8Array(0);
        s.uvarint(ext.length);
        s.bytes(ext);
      }
    }
    w.secao(SEC_DELTAS, s.b.subarray(0, s.pos));
  }

  if (f.fx?.length) {
    s.pos = 0;
    s.uvarint(f.fx.length);
    for (const x of f.fx) {
      s.u8(x.tipo);
      const wid = v => (typeof v === 'string' ? parseWireId(v) : (v ?? 0));
      switch (x.tipo) {
        case FX_DANO:
          s.uvarint(wid(x.i)); s.uvarint(wid(x.de)); s.u8(x.x); s.u8(x.y); s.uvarint(x.v); break;
        case FX_VENENO:
          s.uvarint(wid(x.i)); s.u8(x.x); s.u8(x.y); s.uvarint(x.v); break;
        case FX_AVISO:
          s.uvarint(wid(x.i)); s.u8(x.x); s.u8(x.y); s.u8(x.r); s.u16(x.ms); break;
        case FX_TIRO:
          s.u8(x.de ? x.de[0] : x.deX); s.u8(x.de ? x.de[1] : x.deY); s.u8(x.x); s.u8(x.y); break;
        case FX_CURA:
          s.uvarint(wid(x.i)); s.u8(x.x); s.u8(x.y); s.uvarint(x.v); break;
        case FX_ITEM:
          s.uvarint(wid(x.i)); s.u8(x.x); s.u8(x.y); s.u16(x.itemIdx); s.uvarint(x.q); break;
        case FX_NIVEL:
          s.uvarint(wid(x.i)); s.u8(x.x); s.u8(x.y); s.u8(x.periciaIdx); s.u8(x.n); break;
        case FX_CONQUISTA:
          s.uvarint(wid(x.i)); s.u8(x.x); s.u8(x.y); break;
        case FX_FALA:
          s.uvarint(wid(x.i)); s.u8(x.x); s.u8(x.y); s.str(x.s, MAX_STRING); break;
        case FX_SUSSURRO:
          s.u8(x.x); s.u8(x.y); s.str(x.s, MAX_STRING); break;
        case FX_PONTO:
          s.u8(x.x); s.u8(x.y); break;
        case FX_PENSAR:
          s.uvarint(wid(x.i)); s.str(x.s, MAX_STRING); break;
        case FX_POSE:
          s.uvarint(wid(x.i)); s.str(x.s ?? x.p, MAX_NOME); s.u16(x.ms); break;
        case FX_ABRIGO:
          s.uvarint(wid(x.i)); s.u8(x.r); s.u16(x.ms); break;
        case FX_BRASA:
          s.u8(x.x); s.u8(x.y); s.u16(x.ms); break;
        case FX_PEDRA_BATCH: {
          const pts = x.pontos ?? [];
          s.u16(x.ms); s.u8(pts.length);
          for (const pt of pts) { s.u8(pt[0]); s.u8(pt[1]); }
          break;
        }
        case FX_MORTE:
          s.uvarint(wid(x.i)); s.u8(x.x); s.u8(x.y); s.u16(x.criaturaIdx); break;
        case FX_QUEDA:
          s.uvarint(wid(x.i)); s.u8(x.x); s.u8(x.y); break;
        default:
          throw new RangeError(`fx tipo invalido: ${x.tipo}`);
      }
    }
    w.secao(SEC_FX, s.b.subarray(0, s.pos));
  }

  if (f.cam) {
    s.pos = 0;
    s.u8(f.cam[0]); s.u8(f.cam[1]);
    w.secao(SEC_CAM, s.b.subarray(0, s.pos));
  }

  if (f.euHot) {
    const eh = f.euHot;
    const mask = (eh.dirtyMask ?? 0) | (eh.ext?.length ? EU_HAS_EXT : 0);
    s.pos = 0;
    s.u16(mask);
    if (mask & EU_VIDA) { s.uvarint(eh.vida); s.uvarint(eh.vidaMax); }
    if (mask & EU_OURO) s.uvarint(eh.ouro);
    if (mask & EU_XP) {
      s.uvarint(eh.xp.length);
      for (const x of eh.xp) { s.u8(x.periciaIdx); s.uvarint(x.val); }
    }
    if (mask & EU_INV) {
      s.uvarint(eh.inv.length);
      for (const iv of eh.inv) { s.u16(iv.itemIdx); s.uvarint(iv.qtd); }
    }
    if (mask & EU_DESGASTE) {
      s.uvarint(eh.desgaste.length);
      for (const dg of eh.desgaste) { s.u16(dg.itemIdx); s.u16(dg.val100); }
    }
    if (mask & EU_CHAO) {
      s.uvarint(eh.chao.length);
      for (const ch of eh.chao) {
        const cid = ch.i ?? ch.id;
        s.uvarint(typeof cid === 'string' ? parseWireId(cid) : cid);
        s.u8(ch.x); s.u8(ch.y); s.u16(ch.itemIdx); s.uvarint(ch.n); s.uvarint(ch.resta);
      }
    }
    if (mask & EU_ALVO) s.uvarint(typeof eh.alvo === 'string' ? parseWireId(eh.alvo) : (eh.alvo ?? 0));
    if (mask & EU_PROGRESSO) {
      const ativo = eh.progAtivo !== undefined ? !!eh.progAtivo : !!eh.progresso;
      if (ativo) {
        s.u8(1);
        s.uvarint(eh.progResta ?? eh.progresso.resta);
        s.uvarint(eh.progDur ?? eh.progresso.dur);
      } else {
        s.u8(0);
      }
    }
    if (mask & EU_FLAGS) s.u8(eh.flags ?? 0);
    if (mask & EU_HAS_EXT) {
      const ext = eh.ext ? paraUint8(eh.ext) : new Uint8Array(0);
      s.uvarint(ext.length);
      s.bytes(ext);
    }
    w.secao(SEC_EU_HOT, s.b.subarray(0, s.pos));
  }

  if (f.grupoVitals !== undefined && f.grupoVitals !== null) {
    s.pos = 0;
    s.uvarint(f.grupoVitals.length);
    for (const m of f.grupoVitals) {
      const mid = m.i ?? m.id;
      s.uvarint(typeof mid === 'string' ? parseWireId(mid) : mid);
      s.u8(m.ctrl ?? 0);
      const fl = m.flags ?? 0;
      s.u8(fl);
      if (fl & GRUPO_HAS_STATS) {
        s.uvarint(m.vida ?? m.v); s.uvarint(m.vidaMax ?? m.m); s.u8(m.nivel ?? m.l); s.u8(m.x); s.u8(m.y);
      }
    }
    w.secao(SEC_GRUPO_VITALS, s.b.subarray(0, s.pos));
  }

  if (f.progresso) {
    const pr = f.progresso;
    s.pos = 0;
    s.u8(pr.ativo);
    if (pr.ativo !== PROG_INATIVO) {
      const prev = pr.passo?.previsao;
      const prevPiso = pr.prevPiso !== undefined
        ? pr.prevPiso
        : (prev?.segundos === null || prev?.segundos === undefined ? SEM_PREV_PISO : (prev.piso ? 1 : 0));
      s.uvarint(pr.voltas ?? 0);
      s.uvarint(pr.volta ?? 0);
      s.uvarint(pr.passosConcluidos ?? pr.passos_concluidos ?? 0);
      s.uvarint(pr.passosTotal ?? pr.passos_total ?? 0);
      s.uvarint(pr.ativoSeg ?? pr.ativo_segundos ?? 0);
      s.str(pr.faltaPasso ?? pr.falta_passo ?? '', MAX_STRING);
      s.str(pr.faltaPlano ?? pr.falta_plano ?? '', MAX_STRING);
      s.uvarint(pr.passoFeito ?? pr.passo?.feito ?? 0);
      s.uvarint(pr.passoQtd ?? pr.passo?.quantidade ?? 0);
      s.uvarint(pr.prevSeg ?? prev?.segundos ?? 0);
      s.u8(prevPiso);
    }
    w.secao(SEC_PROGRESSO_TICK, s.b.subarray(0, s.pos));
  }

  if (w.b.length <= 65536) poolEscrita = w.b;
  return w.copia();
}

// ===== Decodificadores (síncrono no hot-path + async p/ deflate-raw) ========

/**
 * Lê apenas o cabeçalho (2 ou 6 bytes) sem alocar payload.
 * @param {ArrayBuffer | Uint8Array} raw
 */
export function decodificarCabecalho(raw) {
  const b = paraUint8(raw);
  if (b.length < 2) throw new RangeError('frame truncado (<2 B)');
  if (b.length > MAX_FRAME) throw new RangeError('frame excede MAX_FRAME');
  const b0 = b[0];
  const versao = b0 & FLAG_VER_MASK;
  if (versao !== VERSAO_PROTO) throw new RangeError(`versao invalida: ${versao}`);
  const comp = (b0 & FLAG_COMP) !== 0;
  const hasSeq = (b0 & FLAG_HAS_SEQ) !== 0;
  const urgent = (b0 & FLAG_URGENT) !== 0;
  const opcode = b[1];
  if (!hasSeq) return { versao, comp, hasSeq, urgent, opcode, epoch: 0, seq: 0, offset: 2 };
  if (b.length < 6) throw new RangeError('frame truncado (<6 B)');
  const dv = new DataView(b.buffer, b.byteOffset, b.byteLength);
  return {
    versao, comp, hasSeq, urgent, opcode,
    epoch: dv.getUint16(2, true),
    seq: dv.getUint16(4, true),
    offset: 6,
  };
}

/**
 * Descomprime bytes RFC 1951 deflate-raw usando DecompressionStream nativo
 * com limite estrito em streaming (interrompe antes de alocar > MAX_FRAME).
 * @param {Uint8Array} comp
 * @returns {Promise<Uint8Array>}
 */
export async function descomprimirDeflateRaw(comp) {
  const ds = new DecompressionStream('deflate-raw');
  const writer = ds.writable.getWriter();
  const reader = ds.readable.getReader();
  const escrever = (async () => {
    try {
      await writer.write(comp);
      await writer.close();
    } catch {
      // Cancelamento do leitor ao detectar bomba de descompressão fecha o writer.
    }
  })();
  const partes = [];
  let total = 0;
  try {
    for (;;) {
      const { value, done } = await reader.read();
      if (done) break;
      if (!value || value.byteLength === 0) continue;
      total += value.byteLength;
      if (total > MAX_FRAME) {
        await reader.cancel().catch(() => {});
        throw new RangeError('payload descomprimido excede MAX_FRAME');
      }
      partes.push(value);
    }
  } finally {
    reader.releaseLock();
    await escrever.catch(() => {});
  }
  const out = new Uint8Array(total);
  let off = 0;
  for (const p of partes) {
    out.set(p, off);
    off += p.byteLength;
  }
  return out;
}

/**
 * Decodifica qualquer frame VEP-v2 (usa caminho síncrono quando comp=false,
 * e DecompressionStream('deflate-raw') nativo quando comp=true).
 * @param {ArrayBuffer | Uint8Array} raw
 * @param {ReturnType<typeof criarCatalogo>} [cat]
 */
export async function decodificarFrame(raw, cat = null) {
  const b = paraUint8(raw);
  const cab = decodificarCabecalho(b);
  const payload = cab.comp
    ? await descomprimirDeflateRaw(b.subarray(cab.offset))
    : b.subarray(cab.offset);
  return decodificarPayload(cab, payload, cat);
}

/**
 * Versão 100% síncrona (zero Promise no hot-path). Lança erro se comp === true.
 * @param {ArrayBuffer | Uint8Array} raw
 * @param {ReturnType<typeof criarCatalogo>} [cat]
 */
export function decodificarFrameSync(raw, cat = null) {
  const b = paraUint8(raw);
  const cab = decodificarCabecalho(b);
  if (cab.comp) throw new Error('frame comprimido requer decodificarFrame() async');
  return decodificarPayload(cab, b.subarray(cab.offset), cat);
}

function decodificarPayload(cab, payload, cat) {
  const base = {
    versao: cab.versao,
    comp: cab.comp,
    hasSeq: cab.hasSeq,
    urgent: cab.urgent,
    opcode: cab.opcode,
    epoch: cab.epoch,
    seq: cab.seq,
  };

  switch (cab.opcode) {
    case OP_HELLO_C:
      return { ...base, helloC: JSON.parse(decUTF8.decode(payload)) };
    case OP_HELLO_S:
      return { ...base, helloS: JSON.parse(decUTF8.decode(payload)) };
    case OP_JSON_COLD:
      return { ...base, jsonCold: JSON.parse(decUTF8.decode(payload)) };
    case OP_RESYNC: {
      if (payload.length !== 5) throw new RangeError('OP_RESYNC tamanho invalido');
      const dv = new DataView(payload.buffer, payload.byteOffset, payload.byteLength);
      return {
        ...base,
        resync: { epoch: dv.getUint16(0, true), seq: dv.getUint16(2, true), reason: payload[4] },
      };
    }
    case OP_VISIBILITY:
      if (payload.length !== 1) throw new RangeError('OP_VISIBILITY tamanho invalido');
      return { ...base, visibility: { hidden: payload[0] !== 0 } };
    case OP_VIEWPORT:
      if (payload.length !== 2) throw new RangeError('OP_VIEWPORT tamanho invalido');
      return { ...base, viewport: { rx: payload[0], ry: payload[1] } };
    case OP_TICK:
    case OP_KEYFRAME:
      if (!cab.hasSeq) throw new RangeError('OP_TICK/OP_KEYFRAME exige hasSeq=1');
      return { ...base, tick: decodificarTickPayload(cab, payload, cat) };
    default:
      throw new RangeError(`opcode desconhecido: 0x${cab.opcode.toString(16)}`);
  }
}

function decodificarTickPayload(cab, payload, cat) {
  const l = new Leitor(payload);
  const isKeyframe = cab.opcode === OP_KEYFRAME;
  const tf = {
    epoch: cab.epoch,
    seq: cab.seq,
    urgent: cab.urgent,
    isKeyframe,
    roomId: isKeyframe ? l.u32() : 0,
    removes: [],
    playerMetas: [],
    spawns: [],
    deltas: [],
    fx: [],
    cam: null,
    euHot: null,
    grupoVitals: null,
    progresso: null,
  };

  while (l.resto() > 0) {
    const secId = l.u8();
    const secLen = l.uvarint();
    if (secLen > l.resto()) throw new RangeError('secao truncada');
    const inicio = l.pos;
    l.pos += secLen;
    const sl = new Leitor(payload, inicio, inicio + secLen);

    switch (secId) {
      case SEC_REMOVES: {
        const n = sl.count(MAX_ARRAY);
        const out = new Array(n);
        for (let i = 0; i < n; i++) out[i] = formatWireId(sl.uvarint32());
        tf.removes = out;
        break;
      }

      case SEC_PLAYER_META: {
        const n = sl.count(MAX_ARRAY);
        const out = new Array(n);
        for (let i = 0; i < n; i++) {
          const id = formatWireId(sl.uvarint32());
          const lookVer = sl.u16();
          const nome = sl.str(MAX_NOME);
          const apBytes = sl.bytesN(5);
          const aparencia = desempacotarAparencia(apBytes, 0);
          const armaIdx = sl.u16();
          const armaduraIdx = sl.u16();
          const patRaw = sl.u8();
          const nivelCombate = sl.u8();
          const vidaMax = sl.uvarint32();
          const controleIdx = sl.u8();
          out[i] = {
            id,
            lookVer,
            nome,
            aparencia,
            arma: armaIdx,
            armadura: armaduraIdx,
            equip: [cat ? cat.itemNome(armaIdx) : '', cat ? cat.itemNome(armaduraIdx) : ''],
            patente: patRaw === SEM_PATENTE ? null : patRaw,
            nivelCombate,
            vidaMax,
            controle: controleIdx,
            c: CONTROLES_PADRAO[controleIdx] ?? 'h',
          };
        }
        tf.playerMetas = out;
        break;
      }

      case SEC_SPAWNS: {
        const n = sl.count(MAX_ARRAY);
        const out = new Array(n);
        for (let i = 0; i < n; i++) {
          const kind = sl.u8();
          const id = formatWireId(sl.uvarint32());
          if (kind === SPAWN_JOGADOR) {
            const lookVer = sl.u16();
            const x = sl.u8(), y = sl.u8(), dur10 = sl.u8();
            const vida = sl.uvarint32();
            const acaoIdx = sl.u8();
            out[i] = {
              kind, k: 'j', id, lookVer, x, y, dur10, d: dur10 * 10, vida,
              acao: acaoIdx, z: ACOES_PADRAO[acaoIdx] ?? '',
            };
          } else if (kind === SPAWN_CRIATURA) {
            const tipoIdx = sl.u16();
            const x = sl.u8(), y = sl.u8(), dur10 = sl.u8();
            const vida = sl.uvarint32(), vidaMax = sl.uvarint32();
            const flags = sl.u8();
            out[i] = {
              kind, k: 'c', id, tipoIdx, t: cat ? cat.criaturaNome(tipoIdx) : '',
              x, y, dur10, d: dur10 * 10, vida, vidaMax, flags,
              ev: (flags & SPAWN_FLAG_EVENTO) !== 0,
              desafio: (flags & SPAWN_FLAG_DESAFIO) !== 0,
            };
          } else if (kind === SPAWN_RECURSO) {
            const tipoIdx = sl.u16();
            const x = sl.u8(), y = sl.u8(), cargas = sl.u8();
            out[i] = {
              kind, k: 'r', id, tipoIdx, t: cat ? cat.recursoNome(tipoIdx) : '',
              x, y, cargas,
            };
          } else {
            throw new RangeError(`spawn kind desconhecido: ${kind}`);
          }
        }
        tf.spawns = out;
        break;
      }

      case SEC_DELTAS: {
        const n = sl.count(MAX_ARRAY);
        const out = new Array(n);
        for (let i = 0; i < n; i++) {
          const id = formatWireId(sl.uvarint32());
          const mask = sl.u8();
          const d = { id, mask };
          if (mask & DELTA_POS) {
            d.x = sl.u8(); d.y = sl.u8(); d.dur10 = sl.u8(); d.d = d.dur10 * 10;
          }
          if (mask & DELTA_VIDA) d.vida = sl.uvarint32();
          if (mask & DELTA_VIDA_MAX_NIVEL) { d.vidaMax = sl.uvarint32(); d.nivelCombate = sl.u8(); }
          if (mask & DELTA_ACAO_CONTROLE) {
            d.acao = sl.u8(); d.z = ACOES_PADRAO[d.acao] ?? '';
            d.controle = sl.u8(); d.c = CONTROLES_PADRAO[d.controle] ?? 'h';
          }
          if (mask & DELTA_CARGAS) d.cargas = sl.u8();
          if (mask & DELTA_LOOK_VER) d.lookVer = sl.u16();
          if (mask & DELTA_HAS_EXT) {
            const extLen = sl.count(MAX_STRING);
            sl.bytesN(extLen); // extensão futura ignorada com segurança
          }
          out[i] = d;
        }
        tf.deltas = out;
        break;
      }

      case SEC_FX: {
        const n = sl.count(MAX_ARRAY);
        const out = new Array(n);
        for (let i = 0; i < n; i++) {
          const tipo = sl.u8();
          switch (tipo) {
            case FX_DANO: {
              const id = formatWireId(sl.uvarint32());
              const deW = sl.uvarint32();
              const x = sl.u8(), y = sl.u8(), v = sl.uvarint32();
              const obj = { tipo, k: 'dano', i: id, x, y, v };
              if (deW !== 0) obj.de = formatWireId(deW);
              out[i] = obj;
              break;
            }
            case FX_VENENO: {
              const id = formatWireId(sl.uvarint32());
              out[i] = { tipo, k: 'veneno', i: id, x: sl.u8(), y: sl.u8(), v: sl.uvarint32() };
              break;
            }
            case FX_AVISO: {
              const id = formatWireId(sl.uvarint32());
              out[i] = { tipo, k: 'aviso', i: id, x: sl.u8(), y: sl.u8(), r: sl.u8(), ms: sl.u16() };
              break;
            }
            case FX_TIRO: {
              const deX = sl.u8(), deY = sl.u8(), x = sl.u8(), y = sl.u8();
              out[i] = { tipo, k: 'tiro', de: [deX, deY], x, y };
              break;
            }
            case FX_CURA: {
              const id = formatWireId(sl.uvarint32());
              out[i] = { tipo, k: 'cura', i: id, x: sl.u8(), y: sl.u8(), v: sl.uvarint32() };
              break;
            }
            case FX_ITEM: {
              const id = formatWireId(sl.uvarint32());
              const x = sl.u8(), y = sl.u8(), itemIdx = sl.u16(), q = sl.uvarint32();
              out[i] = { tipo, k: 'item', i: id, x, y, itemIdx, t: cat ? cat.itemNome(itemIdx) : '', q };
              break;
            }
            case FX_NIVEL: {
              const id = formatWireId(sl.uvarint32());
              const x = sl.u8(), y = sl.u8(), periciaIdx = sl.u8(), nv = sl.u8();
              out[i] = { tipo, k: 'nivel', i: id, x, y, periciaIdx, p: cat ? cat.periciaNome(periciaIdx) : '', n: nv };
              break;
            }
            case FX_CONQUISTA: {
              const id = formatWireId(sl.uvarint32());
              out[i] = { tipo, k: 'conquista', i: id, x: sl.u8(), y: sl.u8() };
              break;
            }
            case FX_FALA: {
              const id = formatWireId(sl.uvarint32());
              out[i] = { tipo, k: 'fala', i: id, x: sl.u8(), y: sl.u8(), s: sl.str(MAX_STRING) };
              break;
            }
            case FX_SUSSURRO:
              out[i] = { tipo, k: 'sussurro', x: sl.u8(), y: sl.u8(), s: sl.str(MAX_STRING) };
              break;
            case FX_PONTO:
              out[i] = { tipo, k: 'ponto', x: sl.u8(), y: sl.u8() };
              break;
            case FX_PENSAR: {
              const id = formatWireId(sl.uvarint32());
              out[i] = { tipo, k: 'pensar', i: id, s: sl.str(MAX_STRING) };
              break;
            }
            case FX_POSE: {
              const id = formatWireId(sl.uvarint32());
              const p = sl.str(MAX_NOME);
              out[i] = { tipo, k: 'pose', i: id, p, ms: sl.u16() };
              break;
            }
            case FX_ABRIGO: {
              const id = formatWireId(sl.uvarint32());
              out[i] = { tipo, k: 'abrigo', i: id, r: sl.u8(), ms: sl.u16() };
              break;
            }
            case FX_BRASA:
              out[i] = { tipo, k: 'brasa', x: sl.u8(), y: sl.u8(), ms: sl.u16() };
              break;
            case FX_PEDRA_BATCH: {
              const ms = sl.u16();
              const cnt = sl.u8();
              const pontos = new Array(cnt);
              for (let j = 0; j < cnt; j++) pontos[j] = [sl.u8(), sl.u8()];
              out[i] = { tipo, k: 'pedra_batch', ms, pontos };
              break;
            }
            case FX_MORTE: {
              const id = formatWireId(sl.uvarint32());
              const x = sl.u8(), y = sl.u8(), criaturaIdx = sl.u16();
              out[i] = { tipo, k: 'morte', i: id, x, y, criaturaIdx, t: cat ? cat.criaturaNome(criaturaIdx) : '' };
              break;
            }
            case FX_QUEDA: {
              const id = formatWireId(sl.uvarint32());
              out[i] = { tipo, k: 'queda', i: id, x: sl.u8(), y: sl.u8() };
              break;
            }
            default:
              throw new RangeError(`fx tipo desconhecido: ${tipo}`);
          }
        }
        tf.fx = out;
        break;
      }

      case SEC_CAM:
        tf.cam = [sl.u8(), sl.u8()];
        break;

      case SEC_EU_HOT: {
        const mask = sl.u16();
        const eh = { dirtyMask: mask };
        if (mask & EU_VIDA) {
          eh.vida = sl.uvarint32();
          eh.vidaMax = sl.uvarint32();
        }
        if (mask & EU_OURO) eh.ouro = sl.uvarint();
        if (mask & EU_XP) {
          const n = sl.count(MAX_ARRAY);
          const xp = new Array(n);
          for (let i = 0; i < n; i++) {
            const periciaIdx = sl.u8();
            xp[i] = { periciaIdx, pericia: cat ? cat.periciaChave(periciaIdx) : '', val: sl.uvarint() };
          }
          eh.xp = xp;
        }
        if (mask & EU_INV) {
          const n = sl.count(MAX_ARRAY);
          const inv = new Array(n);
          for (let i = 0; i < n; i++) {
            const itemIdx = sl.u16();
            inv[i] = { itemIdx, item: cat ? cat.itemNome(itemIdx) : '', qtd: sl.uvarint32() };
          }
          eh.inv = inv;
        }
        if (mask & EU_DESGASTE) {
          const n = sl.count(MAX_ARRAY);
          const desg = new Array(n);
          for (let i = 0; i < n; i++) {
            const itemIdx = sl.u16();
            const val100 = sl.u16();
            desg[i] = {
              itemIdx,
              item: cat ? cat.itemNome(itemIdx) : '',
              val100,
              val: val100 === DESGASTE_REMOVER ? null : val100 / 100,
            };
          }
          eh.desgaste = desg;
        }
        if (mask & EU_CHAO) {
          const n = sl.count(MAX_ARRAY);
          const chao = new Array(n);
          for (let i = 0; i < n; i++) {
            const id = formatWireId(sl.uvarint32());
            const x = sl.u8(), y = sl.u8(), itemIdx = sl.u16();
            const q = sl.uvarint32(), resta = sl.uvarint32();
            chao[i] = { i: id, x, y, itemIdx, item: cat ? cat.itemNome(itemIdx) : '', n: q, resta };
          }
          eh.chao = chao;
        }
        if (mask & EU_ALVO) {
          const aw = sl.uvarint32();
          eh.alvo = aw === 0 ? null : formatWireId(aw);
        }
        if (mask & EU_PROGRESSO) {
          const ativo = sl.u8() !== 0;
          eh.progresso = ativo ? { resta: sl.uvarint32(), dur: sl.uvarint32() } : null;
        }
        if (mask & EU_FLAGS) {
          const fl = sl.u8();
          eh.flags = fl;
          eh.caido = (fl & EU_FLAG_CAIDO) !== 0;
          eh.veneno = (fl & EU_FLAG_VENENO) !== 0;
          eh.fuga = (fl & EU_FLAG_FUGA) !== 0;
          eh.assumido = (fl & EU_FLAG_ASSUMIDO) !== 0;
          eh.agente = (fl & EU_FLAG_AGENTE) !== 0;
          eh.agenteVivo = (fl & EU_FLAG_AGENTE_VIVO) !== 0;
          eh.guarda = (fl & EU_FLAG_GUARDA) !== 0;
        }
        if (mask & EU_HAS_EXT) {
          const extLen = sl.count(MAX_STRING);
          sl.bytesN(extLen); // extensão futura ignorada com segurança
        }
        tf.euHot = eh;
        break;
      }

      case SEC_GRUPO_VITALS: {
        const n = sl.count(MAX_ARRAY);
        const out = new Array(n);
        for (let i = 0; i < n; i++) {
          const id = formatWireId(sl.uvarint32());
          const ctrlIdx = sl.u8();
          const flags = sl.u8();
          const m = { i: id, ctrl: ctrlIdx, c: CONTROLES_PADRAO[ctrlIdx] ?? 'h', flags };
          if (flags & GRUPO_HAS_STATS) {
            m.v = sl.uvarint32();
            m.m = sl.uvarint32();
            m.l = sl.u8();
            m.x = sl.u8();
            m.y = sl.u8();
          }
          out[i] = m;
        }
        tf.grupoVitals = out;
        break;
      }

      case SEC_PROGRESSO_TICK: {
        const ativo = sl.u8();
        if (ativo === PROG_INATIVO) {
          tf.progresso = { ativo: 0, p: null };
        } else {
          const voltasRaw = sl.uvarint32();
          const volta = sl.uvarint32();
          const passosConcluidos = sl.uvarint32();
          const passosTotal = sl.uvarint32();
          const ativoSeg = sl.uvarint32();
          const faltaPasso = sl.str(MAX_STRING);
          const faltaPlano = sl.str(MAX_STRING);
          const passoFeito = sl.uvarint32();
          const passoQtd = sl.uvarint32();
          const prevSeg = sl.uvarint32();
          const prevPiso = sl.u8();
          const pausado = ativo === PROG_PAUSADO;
          const atividade = pausado ? 'pausado' : (ATIVIDADES_PADRAO[ativo - 1] ?? 'andando');
          tf.progresso = {
            ativo,
            situacao: pausado ? 'pausado' : 'rodando',
            atividade,
            voltas: voltasRaw === 0 ? null : voltasRaw,
            volta,
            passos_concluidos: passosConcluidos,
            passos_total: passosTotal,
            ativo_segundos: ativoSeg,
            falta_passo: faltaPasso || null,
            falta_plano: faltaPlano || null,
            passo: {
              feito: passoQtd > 0 ? passoFeito : null,
              quantidade: passoQtd > 0 ? passoQtd : null,
              previsao: prevPiso === SEM_PREV_PISO
                ? { segundos: null, piso: false }
                : { segundos: prevSeg, piso: prevPiso !== 0 },
            },
          };
        }
        break;
      }

      default:
        // Seção futura desconhecida: ignorada com segurança pelo byte_len.
        continue;
    }

    if (sl.resto() !== 0) throw new RangeError(`bytes excedentes na secao 0x${secId.toString(16)}`);
  }

  return tf;
}

/**
 * Expande `pedra_batch` em efeitos individuais `{ k: 'pedra', x, y, ms }` compatíveis com `covil.efeito`.
 * @param {object[]} lista
 * @returns {object[]}
 */
export function expandirFx(lista) {
  const out = [];
  for (const f of lista) {
    if (f.k === 'pedra_batch') {
      for (const pt of f.pontos) out.push({ k: 'pedra', x: pt[0], y: pt[1], ms: f.ms });
    } else {
      out.push(f);
    }
  }
  return out;
}
