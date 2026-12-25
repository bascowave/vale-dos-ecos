import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { LUGARES, Mapa, T } from '../src/mapa.ts';
// @ts-expect-error módulo do navegador, sem tipos
import { PECAS, espalharEnfeites } from '../web/cenario.js';

const azar = (x: number, y: number, s = 0) => { let n = Math.imul(x, 374761393) ^ Math.imul(y, 668265263) ^ Math.imul(s + 1, 1442695041); n = Math.imul(n ^ (n >>> 13), 1274126177); return ((n ^ (n >>> 16)) >>> 0) / 4294967296; };
const mapa = new Mapa(), n = mapa.lado;
const sortear = (): Map<number, string> => espalharEnfeites({ lado: n, lugares: LUGARES, estruturas: mapa.estruturas }, mapa.chao, azar);
const enfeites = sortear();

test('enfeites: o sorteio é sempre o mesmo e usa todas as peças, menos a placa', () => {
  assert.deepEqual([...sortear()], [...enfeites]);
  const usadas = new Set(enfeites.values()); assert.deepEqual(Object.keys(PECAS).filter(k => !usadas.has(k)), ['placa']);
  assert.ok(enfeites.size > 150 && enfeites.size < 700, `${enfeites.size} enfeites`);
});

test('enfeites: a vila e todo vilarejo têm algum', () => {
  for (const l of LUGARES.filter(q => q.vilarejo || q.id === 'vila')) assert.ok([...enfeites.keys()].some(k => Math.hypot(k % n - l.x, ((k / n) | 0) - l.y) < l.raio), l.nome);
});

test('enfeites: nada sobre estruturas, casas, praça, muros ou pontes; na água, só vitória-régia', () => {
  for (const [k, nome] of enfeites) {
    const x = k % n, y = (k / n) | 0, c = mapa.chao[k];
    assert.ok(![T.praca, T.casa, T.tabua, T.muro, T.penhasco].includes(c as never), `${nome} em ${x},${y}`);
    assert.ok(![-1, 0, 1].some(d => mapa.chao[k + n + d] === T.casa), `${nome} atrás do telhado em ${x},${y}`);
    assert.equal(c === T.agua, nome === 'vitoria_regia', `${nome} em ${x},${y}`);
    assert.ok(!mapa.estruturas.some(s => Math.max(Math.abs(s.x - x), Math.abs(s.y - y)) <= 1), `${nome} colado numa estrutura em ${x},${y}`);
  }
});

test('enfeites: as folhas do jogo são as de arte/cenario e cada peça aponta para o lugar certo', () => {
  for (const f of ['cenario', 'natureza']) {
    assert.ok(readFileSync(new URL(`../web/arte/${f}.png`, import.meta.url)).equals(readFileSync(new URL(`../arte/cenario/${f}.png`, import.meta.url))), f);
    const onde = JSON.parse(readFileSync(new URL(`../arte/cenario/${f}.json`, import.meta.url), 'utf8'));
    for (const [k, [folha, col, lin]] of Object.entries(PECAS as Record<string, [string, number, number]>)) if (folha === f) assert.deepEqual([onde[k].x, onde[k].y, onde[k].a], [col * 16, lin * 16, 16], k);
  }
});
