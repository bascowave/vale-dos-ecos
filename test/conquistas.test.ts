import { test } from 'node:test';
import assert from 'node:assert/strict';
import { CRIATURAS, ITENS, RECEITAS, RECURSOS } from '../src/conteudo.ts';
import { CACA, COLETA, CONQUISTAS, JOGOS, LIVRO, LUGARES_1, NIVEIS, POR_ID, PRODUTOS, REGIOES_1, RARIDADES, assinatura, classificarConquistas, modoDas, pontosDe, rotulo, type Desbloqueio } from '../src/conquistas.ts';
import { LUGARES, Mapa } from '../src/mapa.ts';
import { HISTORIAS } from '../src/missoes.ts';
import { QUADROS } from '../src/contratos.ts';

const primeira = CONQUISTAS.filter(c => !c.requer), conta = (f: (c: (typeof CONQUISTAS)[number]) => unknown) => { const r: Record<string, number> = {}; for (const c of primeira) { const k = String(f(c)); r[k] = (r[k] ?? 0) + 1; } return r; };

test('catálogo: 170 conquistas, 54 comuns, 57 raras e 59 épicas, nas famílias do plano', () => {
  assert.equal(primeira.length, 170); assert.deepEqual(conta(c => c.raridade), { comum: 54, rara: 57, epica: 59 });
  assert.deepEqual(conta(c => c.familia), { coleta: 42, caca: 39, chefes: 8, oficio: 39, pericias: 21, contratos: 12, exploracao: 3, colecoes: 6 });
  assert.equal(primeira.reduce((s, c) => s + pontosDe(c), 0), 8435);
});
test('catálogo: ids e nomes não se repetem, e toda meta é possível', () => {
  assert.equal(new Set(CONQUISTAS.map(c => c.id)).size, CONQUISTAS.length); assert.equal(new Set(CONQUISTAS.map(c => c.nome)).size, CONQUISTAS.length, 'nomes');
  for (const c of CONQUISTAS) {
    assert.ok(c.partes.length && c.partes.every(p => p.meta > 0 && p.chaves.length), c.id); assert.match(c.id, /^[a-z0-9_]+$/); assert.equal(!!c.titulo, c.raridade === 'epica', c.id);
    for (const k of c.partes.flatMap(p => p.chaves)) if (/^(coleta|abate|vitoria|de_pe|feito|lugar|regiao):/.test(k)) assert.notEqual(rotulo(k), k.split(':')[1], `${c.id}: ${k} não existe no jogo`);
  }
  assert.equal(POR_ID.get('capitulos_3')!.partes[0].meta, Object.values(HISTORIAS).reduce((s, h) => s + h.missoes.length, 0)); assert.equal(POR_ID.get('casa_3')!.partes[0].meta, QUADROS.length);
});
test('catálogo: os três degraus crescem e a rara fica entre 4 e 6 vezes a comum', () => {
  for (const l of [COLETA, CACA, PRODUTOS]) for (const [k, [[a, b, c]]] of Object.entries(l)) { assert.ok(a < b && b < c, k); assert.equal(b / a, 5, k); assert.equal(c / a, 20, k); }
});
test('catálogo: todo recurso, criatura e receita tem meta; conteúdo novo precisa de meta ou de dispensa aqui', () => {
  const dispensa = new Set<string>(), chaves = new Set(primeira.flatMap(c => c.partes.flatMap(p => p.chaves))), falta = (l: string[], t: (k: string) => string) => l.filter(k => !dispensa.has(k) && !chaves.has(t(k)));
  assert.deepEqual(falta(Object.keys(RECURSOS), k => 'coleta:' + k), []); assert.deepEqual(falta(Object.keys(CRIATURAS), k => (CRIATURAS[k].chefe ? 'vitoria:' : 'abate:') + k), []); assert.deepEqual(falta(Object.keys(RECEITAS), k => 'feito:' + k), []);
  assert.deepEqual(LIVRO.flat().sort(), Object.keys(RECEITAS).sort()); assert.deepEqual(LIVRO.map(l => l.length), [14, 7, 9]);
  assert.ok(LIVRO[0].every(k => RECEITAS[k].nivel <= 13) && LIVRO[1].every(k => RECEITAS[k].nivel > 13 && RECEITAS[k].nivel <= 23) && LIVRO[2].every(k => RECEITAS[k].nivel > 23));
  for (const j of Object.values(JOGOS)) assert.ok(j.pecas.every(k => RECEITAS[k] && ITENS[k].tipo === 'equipamento')); assert.equal(Object.keys(NIVEIS).length, 6);
});
test('catálogo: os 20 lugares, as 12 regiões e os quadrantes alcançáveis conferem com o mapa', () => {
  assert.deepEqual([...LUGARES_1].sort(), LUGARES.map(l => l.id).sort()); assert.equal(LUGARES_1.length, 20); assert.deepEqual([...REGIOES_1].sort(), LUGARES.filter(l => !l.vilarejo && l.id !== 'vila').map(l => l.id).sort());
  const m = new Mapa(), v = new Set([m.i(m.nascimento.x, m.nascimento.y)]), fila = [...v]; while (fila.length) { const k = fila.pop()!, x = k % m.lado, y = (k / m.lado) | 0; for (const [a, b] of [[1, 0], [-1, 0], [0, 1], [0, -1]]) { const q = m.i(x + a, y + b); if (m.livre(x + a, y + b) && !v.has(q)) { v.add(q); fila.push(q); } } }
  const quadrantes = new Set([...v].map(k => `${(k % m.lado) >> 3},${((k / m.lado) | 0) >> 3}`)).size; assert.ok(quadrantes >= 380 + 10, `só ${quadrantes} quadrantes alcançáveis`);
  for (const r of REGIOES_1) { const l = LUGARES.find(q => q.id === r)!; assert.ok([...m.recursos, ...m.criaturas].some(p => Math.hypot(p.x - l.x, p.y - l.y) <= l.raio), `${r} não tem o que coletar nem caçar`); }
});
test('edição: "todos" é uma lista fechada, que um chefe novo não muda', () => {
  assert.equal(assinatura(POR_ID.get('chefes_edicao_1')!), 'vitoria:guardiao>=1 & vitoria:soberano>=1');
  assert.deepEqual(CONQUISTAS.filter(c => c.requer).map(c => [c.requer, c.raridade]), [['eventos', 'comum'], ['eventos', 'rara'], ['eventos', 'epica'], ['eventos', 'comum'], ['eventos', 'rara'], ['eventos', 'epica'], ['masmorras', null], ['masmorras', 'rara'], ['masmorras', 'rara'], ['masmorras', 'epica']]);
});

test('modo: 90% dá o nome, abaixo é misto e sem prova suficiente não se afirma', () => {
  assert.equal(modoDas([90, 10, 0, 0, 0]), 'h'); assert.equal(modoDas([89, 11, 0, 0, 0]), 'x'); assert.equal(modoDas([0, 100, 0, 0, 0]), 'r'); assert.equal(modoDas([5, 0, 95, 0, 0]), 'a');
  assert.equal(modoDas([0, 0, 0, 5, 0]), 'x'); assert.equal(modoDas([50, 0, 0, 0, 50]), 's'); assert.equal(modoDas([95, 0, 0, 0, 5]), 'h'); assert.equal(modoDas([0, 0, 0, 0, 0]), 's');
});
test('ranking: principal por quantidade, secundário por pontos, com desempate, empate e filtros', () => {
  const nomes = new Map([[1, 'Ana'], [2, 'Bia'], [3, 'Caio'], [4, 'Davi']]), d = (c: number, id: string, em = 1, modo: Desbloqueio['modo'] = 'h'): Desbloqueio => ({ conta: c, id, em, modo });
  const l = [d(1, 'coleta_pinheiro_1'), d(1, 'coleta_cobre_1'), d(1, 'caca_rato_1', 5, 'r'), d(2, 'coleta_pinheiro_3', 2, 'a'), d(3, 'caca_lobo_1', 9), d(4, 'caca_lobo_1', 9), d(4, 'masmorra_covil_raizes_tentativa'), d(4, 'conquista_de_outra_versao'), d(99, 'caca_lobo_1')];
  assert.deepEqual(classificarConquistas(l, nomes).map(p => [p.pos, p.nome, p.total, p.pontos]), [[1, 'Ana', 3, 30], [2, 'Bia', 1, 100], [3, 'Caio', 1, 10], [3, 'Davi', 1, 10]]);
  assert.deepEqual(classificarConquistas(l, nomes, { ordem: 'pontos' }).map(p => p.nome), ['Bia', 'Ana', 'Caio', 'Davi']);
  assert.deepEqual(classificarConquistas(l, nomes, { modo: 'h' }).map(p => [p.nome, p.total]), [['Ana', 2], ['Caio', 1], ['Davi', 1]]); assert.deepEqual(classificarConquistas(l, nomes, { familia: 'caca', raridade: 'comum' }).map(p => p.nome), ['Ana', 'Caio', 'Davi']);
  assert.deepEqual(classificarConquistas([d(1, 'caca_lobo_1', 9), d(2, 'caca_lobo_1', 3)], nomes).map(p => p.nome), ['Bia', 'Ana'], 'quem chegou antes'); assert.deepEqual(Object.values(RARIDADES).map(r => r.pontos), [10, 35, 100]);
});
