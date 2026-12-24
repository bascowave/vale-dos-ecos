import { test } from 'node:test';
import assert from 'node:assert/strict';
import { PATENTES, patenteDaSoma, xpDoNivel, type Pericia } from '../src/conteudo.ts';
import { classificar, type Concorrente } from '../src/ranking.ts';
import { novoMundo, plano, ultimo } from './ajuda.ts';

const zero = { combate: 0, corte: 0, mineracao: 0, pesca: 0, coleta: 0, oficio: 0 };
const quem = (id: number, xp: Partial<Record<Pericia, number>>, resto: Partial<Concorrente> = {}): Concorrente => ({ id, nome: 'J' + id, xp: { ...zero, ...xp }, ...resto });
const nomes = (l: { nome: string }[]) => l.map(p => p.nome);

test('ranking: ordena por nível, desempata por experiência e empate exato divide a posição', () => {
  const t = [quem(1, { pesca: xpDoNivel(10) }), quem(2, { pesca: xpDoNivel(10) + 5 }), quem(3, { pesca: xpDoNivel(10) }), quem(4, {}), quem(5, { corte: xpDoNivel(5) })];
  const g = classificar(t, 'geral'); assert.deepEqual(nomes(g), ['J2', 'J1', 'J3', 'J5']); assert.deepEqual(g.map(p => p.pos), [1, 2, 2, 4]); assert.equal(g[0].valor, 15);
  assert.deepEqual(nomes(classificar(t, 'pesca')), ['J2', 'J1', 'J3']);
});

test('ranking: por modo só vale a experiência daquele modo; chefe conta abates', () => {
  const h = { desde: 0, itens: {}, xp: {}, ouro: 0, mortes: 0, contratos: 0 };
  const t = [quem(1, { pesca: 9000 }, { xpModo: { a: { pesca: 9000 } }, historia: { ...h, abates: { guardiao: 1, rato: 99 } } }), quem(2, { pesca: 500 }, { xpModo: { h: { pesca: 500 } }, historia: { ...h, abates: { guardiao: 3 } } })];
  assert.deepEqual(nomes(classificar(t, 'geral', 'h')), ['J2']); assert.deepEqual(nomes(classificar(t, 'pesca', 'a')), ['J1']); assert.deepEqual(classificar(t, 'pesca', 'r'), []);
  assert.deepEqual(classificar(t, 'guardiao').map(p => [p.nome, p.valor]), [['J2', 3], ['J1', 1]]); assert.deepEqual(classificar(t, 'soberano'), []);
});

test('patentes: os cortes valem a partir da soma exata', () => {
  PATENTES.forEach((p, i) => { assert.equal(patenteDaSoma(p.soma), i); if (i) assert.equal(patenteDaSoma(p.soma - 1), i - 1); });
});

test('experiência por modo: separa manual, rotina e agente, e a soma bate com o total', () => {
  const { mundo, jogador, avancar } = novoMundo(); const p = jogador('Lina'); mundo.conectar(p);
  const pescar = () => plano([{ acao: 'coletar', alvo: 'lambari', quantidade: 2 }]);
  mundo.iniciarPlano(p, pescar(), 'humano'); avancar(200, () => !p.d.plano); const r = p.d.xpModo?.r?.pesca ?? 0; assert.ok(r > 0); assert.ok(!('a' in p.d.xpModo!));
  p.assumido = false; mundo.iniciarPlano(p, pescar(), 'agente'); avancar(200, () => !p.d.plano); const a = p.d.xpModo?.a?.pesca ?? 0; assert.ok(a > 0);
  (mundo as any).ganharXp(p, 'pesca', 7); assert.equal(p.d.xpModo?.h?.pesca, 7);
  assert.equal(r + a + 7, p.d.xp.pesca);
});

test('patente: avisa ao subir, aparece no perfil e moradores não têm', () => {
  const { mundo, jogador } = novoMundo(); const p = jogador('Nico'), m = jogador('Tobias'); mundo.moradores.add(m.d.id);
  assert.equal(mundo.perfil('Nico')!.patente, 0); assert.equal(mundo.perfil('Tobias')!.patente, null);
  (mundo as any).ganharXp(p, 'combate', xpDoNivel(24)); assert.equal(ultimo(p, 'patente'), undefined);
  (mundo as any).ganharXp(p, 'corte', xpDoNivel(2)); assert.equal(ultimo(p, 'patente'), 'Nova patente: Aprendiz!'); assert.equal(mundo.perfil('Nico')!.patente, 1);
  (mundo as any).ganharXp(m, 'combate', xpDoNivel(40)); assert.equal(ultimo(m, 'patente'), undefined); assert.equal(m.d.xpModo, undefined);
});
