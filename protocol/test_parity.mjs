import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { deflateRawSync } from 'node:zlib';
import * as P from '../web/protocolo.js';

const dir = dirname(fileURLToPath(import.meta.url));
const vectors = JSON.parse(readFileSync(join(dir, 'vectors.json'), 'utf8'));

function hexToBytes(h) {
  const out = new Uint8Array(h.length / 2);
  for (let i = 0; i < out.length; i++) out[i] = parseInt(h.slice(i * 2, i * 2 + 2), 16);
  return out;
}

function bytesToHex(b) {
  return [...b].map(x => x.toString(16).padStart(2, '0')).join('');
}

// 1. FNV-1a 32-bit & SchemaHash
assert.equal(vectors.schema_id, P.SCHEMA_ID);
assert.equal(vectors.version, P.VERSAO_PROTO);
for (const tc of vectors.fnv32a_vectors) {
  const got = P.fnv32a(tc.input).toString(16).padStart(8, '0');
  assert.equal(got, tc.hex, `fnv32a(${JSON.stringify(tc.input)})`);
}
assert.notEqual(P.SCHEMA_HASH, 0);

// 2. WireID (all 5 prefixes + max 29-bit num + invalid rejections)
for (const tc of vectors.wire_id_vectors) {
  assert.equal(P.parseWireId(tc.id), tc.u32, `parseWireId(${tc.id})`);
  assert.equal(P.formatWireId(tc.u32), tc.id, `formatWireId(${tc.u32})`);
}
for (const bad of ['x1', 'j', 'j-1', 'jabc', 'e_quadro_vila', 'j536870912']) {
  assert.equal(P.parseWireId(bad), -1, `parseWireId(${bad}) should be -1`);
}

// 3. Aparencia 9 nibbles -> 5 bytes
{
  const a = [1, 7, 12, 11, 5, 4, 2, 9, 5];
  const packed = P.empacotarAparencia(a);
  assert.equal(packed.length, 5);
  assert.equal(packed[4] & 0xf0, 0);
  assert.deepEqual(P.desempacotarAparencia(packed), a);
  assert.throws(() => P.empacotarAparencia([0, 0, 16, 0, 0, 0, 0, 0, 0]));
}

// 4. Catalogo deterministico incl. eventos.criaturas & covil.criaturas nao-enumeraveis
const mundoTeste = {
  itens: { pao: { nome: 'Pão' }, espada_cobre: { nome: 'Espada de cobre' } },
  criaturas: { rato: { nome: 'Rato' }, lobo: { nome: 'Lobo' } },
  recursos: { pinheiro: { nome: 'Pinheiro' }, cobre: { nome: 'Cobre' } },
  pericias: { pesca: 'Pesca', combate: 'Combate' },
  eventos: { criaturas: { lobo_alfa: { nome: 'Lobo Alfa' } } },
  covil: { criaturas: { escora_viva: { nome: 'Escora Viva' } } },
};
// Simula exatamente o Object.defineProperty nao-enumeravel de web/jogo.js:55 e web/covil.js:16
Object.defineProperty(mundoTeste.criaturas, 'lobo_alfa', { value: { nome: 'Lobo Alfa', chefe: true } });
Object.defineProperty(mundoTeste.criaturas, 'escora_viva', { value: { nome: 'Escora Viva', chefe: true }, configurable: true });
const cat = P.criarCatalogo(mundoTeste);
assert.deepEqual(cat.itens, ['espada_cobre', 'pao']);
assert.deepEqual(cat.criaturas, ['escora_viva', 'lobo', 'lobo_alfa', 'rato']);
assert.deepEqual(cat.recursos, ['cobre', 'pinheiro']);
assert.deepEqual(cat.pericias, ['combate', 'pesca']);
assert.equal(cat.periciaNome(0), 'Combate');
assert.equal(cat.itemNome(P.SEM_INDICE), '');

// 5. Todos os 10 vetores de ouro (decode + plain-object JSON.stringify + round-trip)
for (const tc of vectors.frames) {
  const raw = hexToBytes(tc.hex);
  const dec = P.decodificarFrameSync(raw, cat);
  assert.equal(dec.opcode, tc.opcode, `${tc.name} opcode`);
  // Garante que nenhum objeto decodificado usa Map/Set/BigInt (paineis.js JSON.stringify)
  assert.doesNotThrow(() => JSON.stringify(dec), `${tc.name} JSON.stringify`);

  if (tc.name === 'resync') {
    assert.deepEqual(dec.resync, { epoch: 3, seq: 42, reason: P.RESYNC_SEQ_GAP });
    assert.equal(bytesToHex(P.codificarResync(3, 42, P.RESYNC_SEQ_GAP)), tc.hex);
  } else if (tc.name === 'visibility_hidden') {
    assert.deepEqual(dec.visibility, { hidden: true });
    assert.equal(bytesToHex(P.codificarVisibility(true)), tc.hex);
  } else if (tc.name === 'viewport') {
    assert.deepEqual(dec.viewport, { rx: 16, ry: 11 });
    assert.equal(bytesToHex(P.codificarViewport(16, 11)), tc.hex);
  } else if (tc.name === 'hello_s') {
    assert.deepEqual(dec.helloS, { protoVer: 2, schemaHash: 1, mundoHash: 'ab', versao: 'v1', epoch: 1, tickHz: 5 });
  } else if (tc.name === 'json_cold_plain') {
    assert.deepEqual(dec.jsonCold, { t: 'erro', texto: 'ok' });
    assert.equal(bytesToHex(P.codificarJSONCold(dec.jsonCold)), tc.hex);
  } else if (tc.name === 'keyframe_spawns_meta') {
    const tf = dec.tick;
    assert.equal(tf.isKeyframe, true);
    assert.equal(tf.roomId, 7);
    assert.equal(tf.playerMetas.length, 1);
    assert.equal(tf.playerMetas[0].id, 'j5');
    assert.equal(tf.playerMetas[0].nome, 'Ana');
    assert.deepEqual(tf.playerMetas[0].aparencia, [1, 2, 12, 11, 5, 4, 2, 9, 3]);
    assert.deepEqual(tf.playerMetas[0].equip, ['pao', '']);
    assert.equal(tf.playerMetas[0].patente, null);
    assert.equal(tf.playerMetas[0].nivelCombate, 12);
    assert.equal(tf.playerMetas[0].vidaMax, 136);
    assert.equal(tf.spawns[1].id, 'e7');
    assert.equal(tf.spawns[1].t, 'lobo_alfa');
    assert.equal(tf.spawns[1].ev, true);
    assert.equal(tf.spawns[2].id, 'r10');
    assert.equal(tf.spawns[2].t, 'cobre');
    assert.deepEqual(tf.cam, [80, 80]);
    assert.equal(bytesToHex(P.codificarTick(tf)), tc.hex);
  } else if (tc.name === 'tick_removes_deltas_ext_unknown_sec') {
    const tf = dec.tick;
    assert.equal(tf.urgent, true);
    assert.deepEqual(tf.removes, ['c0', 's3']);
    assert.equal(tf.deltas.length, 2);
    assert.equal(tf.deltas[0].id, 'j5');
    assert.equal(tf.deltas[0].x, 81);
    assert.equal(tf.deltas[0].vida, 95);
    assert.equal(tf.deltas[1].id, 'r10');
    assert.equal(tf.deltas[1].cargas, 0);
  } else if (tc.name === 'tick_all_18_fx') {
    const tf = dec.tick;
    assert.equal(tf.fx.length, 18);
    assert.equal(tf.fx[0].k, 'dano');
    assert.equal(tf.fx[0].i, 'c0');
    assert.equal(tf.fx[0].de, 'j5');
    assert.equal(tf.fx[4].k, 'cura');
    assert.equal(tf.fx[4].i, 'j5');
    assert.equal(tf.fx[5].k, 'item');
    assert.equal(tf.fx[5].i, 'j5');
    assert.equal(tf.fx[5].t, 'pao');
    assert.equal(tf.fx[6].k, 'nivel');
    assert.equal(tf.fx[6].i, 'j5');
    assert.equal(tf.fx[6].p, 'Combate');
    assert.equal(tf.fx[7].k, 'conquista');
    assert.equal(tf.fx[7].i, 'j5');
    assert.equal(tf.fx[12].k, 'pose');
    assert.equal(tf.fx[12].p, 'prender');
    assert.equal(tf.fx[15].k, 'pedra_batch');
    assert.deepEqual(tf.fx[15].pontos, [[1, 2], [3, 4]]);
    assert.equal(tf.fx[16].k, 'morte');
    assert.equal(tf.fx[16].i, 'c0');
    assert.equal(tf.fx[16].t, 'lobo');
    assert.equal(tf.fx[16].criaturaIdx, 1);
    assert.equal(tf.fx[17].k, 'queda');
    assert.equal(tf.fx[17].i, 'j5');
    const exp = P.expandirFx([tf.fx[15]]);
    assert.deepEqual(exp, [{ k: 'pedra', x: 1, y: 2, ms: 900 }, { k: 'pedra', x: 3, y: 4, ms: 900 }]);
    assert.equal(bytesToHex(P.codificarTick(tf)), tc.hex);
  } else if (tc.name === 'tick_eu_hot_grupo_progresso') {
    const tf = dec.tick;
    assert.equal(tf.euHot.vida, 45);
    assert.equal(tf.euHot.ouro, 300);
    assert.equal(tf.euHot.xp[0].pericia, 'combate');
    assert.equal(tf.euHot.desgaste[0].val, 42.5);
    assert.equal(tf.euHot.desgaste[1].val, null);
    assert.equal(tf.euHot.chao[0].i, 's3');
    assert.equal(tf.euHot.alvo, 'c0');
    assert.deepEqual(tf.euHot.progresso, { resta: 200, dur: 300 });
    assert.equal(tf.euHot.caido, true);
    assert.equal(tf.euHot.assumido, true);
    assert.equal(tf.euHot.agenteVivo, true);
    assert.equal(tf.euHot.guarda, true);
    assert.equal(tf.euHot.fuga, false);
    assert.equal(tf.grupoVitals.length, 2);
    assert.equal(tf.grupoVitals[0].i, 'j5');
    assert.equal(tf.grupoVitals[1].v, undefined);
    assert.equal(tf.progresso.atividade, 'coletando');
    assert.equal(tf.progresso.falta_passo, '10 s');
    assert.equal(tf.progresso.falta_plano, '2 min');
    assert.deepEqual(tf.progresso.passo.previsao, { segundos: 10, piso: true });
    assert.equal(bytesToHex(P.codificarTick(tf)), tc.hex);
  } else if (tc.name === 'tick_progresso_inativo_e_eu_ext') {
    const tf = dec.tick;
    assert.equal(tf.euHot.vida, 10);
    assert.equal(tf.euHot.vidaMax, 20);
    assert.equal(tf.progresso.ativo, 0);
    assert.equal(tf.progresso.p, null);
  }
}

// 6. DecompressionStream('deflate-raw') em OP_JSON_COLD e OP_TICK comprimidos
{
  const obj = { t: 'mercado', ofertas: Array.from({ length: 40 }, (_, i) => ({ id: i + 1, item: 'madeira_pinho', q: 10, preco: 5 })) };
  const rawJson = new TextEncoder().encode(JSON.stringify(obj));
  const comp = deflateRawSync(rawJson);
  const frame = new Uint8Array(2 + comp.length);
  frame[0] = P.VERSAO_PROTO | P.FLAG_COMP;
  frame[1] = P.OP_JSON_COLD;
  frame.set(comp, 2);
  assert.throws(() => P.decodificarFrameSync(frame, cat));
  const dec = await P.decodificarFrame(frame, cat);
  assert.equal(dec.comp, true);
  assert.deepEqual(dec.jsonCold, obj);
}
{
  const rawTick = hexToBytes(vectors.frames.find(f => f.name === 'tick_all_18_fx').hex);
  const compBody = deflateRawSync(rawTick.subarray(6));
  const frame = new Uint8Array(6 + compBody.length);
  frame.set(rawTick.subarray(0, 6), 0);
  frame[0] |= P.FLAG_COMP;
  frame.set(compBody, 6);
  const dec = await P.decodificarFrame(frame, cat);
  assert.equal(dec.comp, true);
  assert.equal(dec.tick.fx.length, 18);
}

// 7. HelloC round-trip
{
  const h = { protoVer: 2, schemaHash: P.SCHEMA_HASH, mundoHash: '0123456789abcdef', caps: 7, rx: 16, ry: 11, hidden: false };
  const buf = P.codificarHelloC(h);
  const dec = P.decodificarFrameSync(buf);
  assert.deepEqual(dec.helloC, h);
}

// 8. Truncamento e buffers corrompidos nunca escapam sem erro limpo
for (const tc of vectors.frames) {
  const raw = hexToBytes(tc.hex);
  for (let cut = 0; cut < raw.length; cut++) {
    if (tc.opcode !== P.OP_TICK && tc.opcode !== P.OP_KEYFRAME) {
      assert.throws(() => P.decodificarFrameSync(raw.subarray(0, cut), cat), `${tc.name} cut ${cut}`);
    } else {
      try { P.decodificarFrameSync(raw.subarray(0, cut), cat); } catch (e) { assert.ok(e instanceof Error); }
    }
  }
}
for (const bad of [
  new Uint8Array([]),
  new Uint8Array([0x01, P.OP_RESYNC, 0, 0, 0, 0, 1]),
  new Uint8Array([0x02, 0xfe]),
  new Uint8Array([0x12, P.OP_TICK, 1, 0, 0, 0, 0x01, 0x7f]),
]) {
  assert.throws(() => P.decodificarFrameSync(bad, cat));
}

// 9. Catalogo inclui desafios (nao-enumeraveis) e SPAWN_FLAG_DESAFIO faz round-trip
{
  const mundoDesafio = {
    itens: { pao: { nome: 'Pão' } },
    criaturas: { rato: { nome: 'Rato' } },
    desafios: { rebenta_forno: { base: 'goblin', ficha: { nome: 'Rebenta-Forno' } } },
    recursos: { pinheiro: { nome: 'Pinheiro' } },
    pericias: { combate: 'Combate' },
  };
  Object.defineProperty(mundoDesafio.criaturas, 'rebenta_forno', { value: { nome: 'Rebenta-Forno', chefe: true }, configurable: true, enumerable: false });
  const catD = P.criarCatalogo(mundoDesafio);
  assert.deepEqual(catD.criaturas, ['rato', 'rebenta_forno']);
  const buf = P.codificarTick({
    isKeyframe: true, epoch: 1, seq: 0, roomId: 0,
    spawns: [{
      kind: P.SPAWN_CRIATURA, id: 'e42', tipoIdx: catD.criaturaIdx.rebenta_forno,
      x: 50, y: 60, dur10: 20, vida: 500, vidaMax: 500,
      flags: P.SPAWN_FLAG_EVENTO | P.SPAWN_FLAG_DESAFIO,
    }],
  });
  const dec = P.decodificarFrameSync(buf, catD);
  assert.equal(dec.tick.spawns.length, 1);
  assert.equal(dec.tick.spawns[0].t, 'rebenta_forno');
  assert.equal(dec.tick.spawns[0].ev, true);
  assert.equal(dec.tick.spawns[0].desafio, true);
}

// 10. Preservacao semantica de WireID (i) e tipo (t) nos 18 FX (incl. i vazio "" -> 0)
{
  const fxIn = [
    { tipo: P.FX_DANO, i: 'c0', de: 'j5', x: 1, y: 2, v: 9 },
    { tipo: P.FX_VENENO, i: 'j5', x: 1, y: 2, v: 2 },
    { tipo: P.FX_AVISO, i: 'e7', x: 3, y: 4, r: 1, ms: 500 },
    { tipo: P.FX_TIRO, de: [1, 2], x: 3, y: 4 },
    { tipo: P.FX_CURA, i: 'j5', x: 5, y: 6, v: 12 },
    { tipo: P.FX_ITEM, i: 'j5', x: 5, y: 6, itemIdx: cat.itemIdx.espada_cobre, q: 1 },
    { tipo: P.FX_NIVEL, i: 'j5', x: 5, y: 6, periciaIdx: cat.periciaIdx.pesca, n: 3 },
    { tipo: P.FX_CONQUISTA, i: 'j5', x: 5, y: 6 },
    { tipo: P.FX_FALA, i: 'j5', x: 5, y: 6, s: 'ola' },
    { tipo: P.FX_SUSSURRO, x: 7, y: 8, s: 'psiu' },
    { tipo: P.FX_PONTO, x: 9, y: 10 },
    { tipo: P.FX_PENSAR, i: 'j5', s: 'hmm' },
    { tipo: P.FX_POSE, i: 'e7', p: 'rugir', ms: 300 },
    { tipo: P.FX_ABRIGO, i: 'e7', r: 2, ms: 2000 },
    { tipo: P.FX_BRASA, x: 11, y: 12, ms: 1000 },
    { tipo: P.FX_PEDRA_BATCH, ms: 800, pontos: [[2, 3]] },
    { tipo: P.FX_MORTE, i: 'e7', x: 13, y: 14, criaturaIdx: cat.criaturaIdx.lobo_alfa },
    { tipo: P.FX_QUEDA, i: 'j5', x: 15, y: 16 },
  ];
  const dec = P.decodificarFrameSync(P.codificarTick({ epoch: 2, seq: 9, fx: fxIn }), cat);
  assert.equal(dec.tick.fx.length, 18);
  assert.equal(dec.tick.fx[P.FX_DANO].i, 'c0');
  assert.equal(dec.tick.fx[P.FX_DANO].de, 'j5');
  assert.equal(dec.tick.fx[P.FX_CURA].i, 'j5');
  assert.equal(dec.tick.fx[P.FX_ITEM].i, 'j5');
  assert.equal(dec.tick.fx[P.FX_ITEM].t, 'espada_cobre');
  assert.equal(dec.tick.fx[P.FX_NIVEL].i, 'j5');
  assert.equal(dec.tick.fx[P.FX_NIVEL].p, 'Pesca');
  assert.equal(dec.tick.fx[P.FX_CONQUISTA].i, 'j5');
  assert.equal(dec.tick.fx[P.FX_MORTE].i, 'e7');
  assert.equal(dec.tick.fx[P.FX_MORTE].t, 'lobo_alfa');
  assert.equal(dec.tick.fx[P.FX_QUEDA].i, 'j5');

  const semAtor = P.decodificarFrameSync(P.codificarTick({
    epoch: 2, seq: 10,
    fx: [
      { tipo: P.FX_CURA, i: '', x: 1, y: 2, v: 3 },
      { tipo: P.FX_ITEM, x: 1, y: 2, itemIdx: P.SEM_INDICE, q: 1 },
      { tipo: P.FX_NIVEL, i: '', x: 1, y: 2, periciaIdx: 0, n: 2 },
      { tipo: P.FX_CONQUISTA, x: 1, y: 2 },
      { tipo: P.FX_MORTE, i: '', x: 1, y: 2, criaturaIdx: P.SEM_INDICE },
      { tipo: P.FX_QUEDA, x: 1, y: 2 },
    ],
  }), cat);
  for (const fx of semAtor.tick.fx) assert.equal(fx.i, '');
  assert.equal(semAtor.tick.fx[1].t, '');
  assert.equal(semAtor.tick.fx[4].t, '');
}

// 11. O4-11 (B8): descomprimirDeflateRaw interrompe bomba de descompressao em streaming (> MAX_FRAME)
{
  const { deflateRawSync } = await import('node:zlib');
  const bomba = deflateRawSync(new Uint8Array(P.MAX_FRAME + 65536)); // zeros comprimem para ~1 KiB
  assert.ok(bomba.byteLength < 8192, 'bomba deveria ser pequena comprimida');
  await assert.rejects(
    () => P.descomprimirDeflateRaw(bomba),
    err => err instanceof RangeError && /MAX_FRAME/.test(err.message),
  );
}

console.log(`VEP-v2 parity OK (${vectors.frames.length} golden vectors + deflate-raw + desafios + fuzz)`);
