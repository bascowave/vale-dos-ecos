import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { CRIATURAS, ITENS, RECEITAS, RECURSOS } from '../src/conteudo.ts';
import { CRIATURAS_EVENTO } from '../src/ocorrencias.ts';
import { LUGARES, Mapa } from '../src/mapa.ts';
import { BICHOS, COISAS, LENDAS, NATUREZA, SERVICOS, dadosDaWiki } from '../src/wiki.ts';

const mapa = new Mapa(), d = dadosDaWiki(mapa);

test('wiki: tudo o que existe tem descrição, e nenhuma descrição sobra', () => {
  assert.deepEqual(Object.keys(BICHOS).sort(), Object.keys(CRIATURAS).sort());
  assert.deepEqual(Object.keys(NATUREZA).sort(), Object.keys(RECURSOS).sort());
  assert.deepEqual(Object.keys(COISAS).sort(), Object.keys(ITENS).sort());
  assert.deepEqual(Object.keys(LENDAS).sort(), LUGARES.map(l => l.id).sort());
  for (const e of mapa.estruturas) assert.ok(SERVICOS[e.tipo], e.tipo);
});

test('wiki: toda criatura e todo recurso tem onde ser encontrado', () => {
  for (const k in CRIATURAS) assert.ok(d.ondeCriaturas[k]?.length, k);
  for (const k in RECURSOS) assert.ok(d.ondeRecursos[k]?.length, k);
  const total = Object.values(d.ondeCriaturas).reduce((s, l) => s + l.length, 0); assert.equal(total, mapa.criaturas.length);
});

test('wiki: todo item tem de onde vir', () => {
  for (const [k, i] of Object.entries(ITENS)) assert.ok(i.loja || RECEITAS[k] || Object.values(RECURSOS).some(r => r.item === k) || Object.values(CRIATURAS).some(c => c.saque.some(s => s.item === k)), k);
});

test('wiki: todo item, criatura e recurso tem desenho próprio', () => {
  const s = readFileSync(new URL('../web/pintura.js', import.meta.url), 'utf8'), parte = (a: string, b: string) => s.slice(s.indexOf(a), s.indexOf(b, s.indexOf(a)));
  const tem = (t: string, k: string) => new RegExp(`\\b${k}: `).test(t);
  for (const k in ITENS) assert.ok(tem(parte('const ICONES', 'const cacheIcone'), k), k);
  for (const e of mapa.estruturas) if (e.tipo !== 'fogueira' && !e.aparencia) assert.ok(tem(parte('export const ESTRUTURA', '\n};'), e.tipo), e.tipo);
  for (const k in CRIATURAS) assert.ok(tem(parte('export const CRIATURA', '// ---------- estruturas'), k), k);
  for (const k in RECURSOS) assert.ok(tem(parte('export const RECURSO', '// ---------- casas'), k), k);
});

test('criaturas: cada uma tem sua folha animada, no tamanho que o jogo espera', () => {
  const s = readFileSync(new URL('../web/animacao.js', import.meta.url), 'utf8');
  for (const k in { ...CRIATURAS, ...CRIATURAS_EVENTO }) {
    const linha = s.match(new RegExp(`^  ${k}: \\{.*lado: (\\d+)`, 'm')); assert.ok(linha, k);
    const png = readFileSync(new URL(`../web/arte/${k}.png`, import.meta.url)), lado = Number(linha[1]);
    assert.deepEqual([png.readUInt32BE(16), png.readUInt32BE(20)], [lado * (linha[0].includes('PADRAO') ? 17 : 16), lado], k);
  }
});
