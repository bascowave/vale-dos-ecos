import { test } from 'node:test';
import assert from 'node:assert/strict';
import { CAMPOS, aparenciaDe, esquemaAparencia, lerAparencia } from '../src/aparencia.ts';
import { novoMundo } from './ajuda.ts';

test('aparência: cliente e servidor têm os mesmos campos e a mesma quantidade de opções', async () => {
  const caminho = '../web/aparencia.js', { OPCOES } = await import(caminho) as { OPCOES: Record<string, unknown[]> };
  assert.deepEqual(Object.entries(OPCOES).map(([k, l]) => [k, l.length]), Object.entries(CAMPOS));
});

test('aparência: contas antigas, dados incompletos e sorteio viram sempre algo válido', () => {
  for (const a of [0, 5, 11, undefined, [1], [1, 99, -1, 'x']]) assert.ok(esquemaAparencia.safeParse(lerAparencia(a)).success, String(a));
  assert.deepEqual(lerAparencia([1, 2])[1], 2);
  for (let id = 0; id < 300; id++) assert.ok(esquemaAparencia.safeParse(aparenciaDe(id)).success);
  for (let c = 0; c < Object.keys(CAMPOS).length; c++) if (c !== 5 && c !== 6) assert.ok(new Set(Array.from({ length: 300 }, (_, id) => aparenciaDe(id)[c])).size === Object.values(CAMPOS)[c], `campo ${c} varia`);
  assert.deepEqual(aparenciaDe(7), aparenciaDe(7)); assert.equal(aparenciaDe(7, 1)[0], 1);
});

test('perfil: a história guarda abates e quedas, inclusive de quem está fora', () => {
  const { banco, mundo, jogador } = novoMundo(), p = jogador('Nina');
  p.d.historia!.abates.rato = 3; p.d.historia!.contratos = 2; mundo.personalizar(p, { frase: 'x'.repeat(200) });
  assert.equal(p.d.frase!.length, 80);
  mundo.jogadores.delete(p.d.id); const f = mundo.perfil('nina')!;
  assert.equal(f.controle, null); assert.deepEqual(f.historia.abates, { rato: 3 }); assert.equal(f.historia.contratos, 2); assert.equal(f.vidaMaxima, 48);
  assert.equal(mundo.perfil('Fulano'), null); banco.fechar();
});
