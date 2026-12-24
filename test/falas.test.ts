import { test } from 'node:test';
import assert from 'node:assert/strict';
import { novoMundo } from './ajuda.ts';
import { TICK, type Jogador, type Mundo } from '../src/mundo.ts';
import { Moradores } from '../src/moradores.ts';
import { FALAS_MORADORES, SUSSURROS } from '../src/falas.ts';
import { criarSorteio } from '../src/mapa.ts';

const por = (m: Mundo, p: Jogador, x: number, y: number) => { p.x = p.d.x = x; p.y = p.d.y = y; (m as any).reposicionar(p); };
function ouvir(m: Mundo, k: string, segundos: number, cada = () => {}) {
  const l: { x: number; y: number; f: Record<string, unknown> }[] = [];
  for (let n = 0; n < segundos * 1000 / TICK; n++) { cada(); m.tick(m.agora + TICK); l.push(...m.efeitos.filter(e => e.f.k === k)); m.efeitos = []; }
  return l;
}

test('brejo: sussurra só para quem está lá, sem entregar o recado inteiro', () => {
  const { mundo, jogador } = novoMundo(), p = jogador('Ana'); mundo.conectar(p);
  assert.equal(ouvir(mundo, 'sussurro', 60).length, 0, 'na vila, silêncio');
  const x = 80, y = 122; const aqui = () => { p.d.vida = 100; por(mundo, p, x, y); }; aqui(); assert.equal(mundo.mapa.lugarEm(x, y)?.id, 'brejo');
  const l = ouvir(mundo, 'sussurro', 300, aqui); assert.ok(l.length >= 8 && l.length <= 21, String(l.length));
  for (const s of l) { assert.ok(SUSSURROS.includes(s.f.s as string)); assert.ok(Math.abs(s.x - x) <= 5 && Math.abs(s.y - y) <= 3); }
  for (const s of SUSSURROS) assert.match(s, /^\.\.\.\P{Lu}+\.\.\.$/u, 'só pedaços soltos, sem nome próprio');
});

test('moradores: comentam perto de gente, um de cada vez, sem encher o chat', () => {
  const { mundo, banco, jogador } = novoMundo(), m = new Moradores(mundo, banco, 10, criarSorteio(3)); m.pensar();
  const time = [...mundo.jogadores.values()]; assert.deepEqual(time.map(p => p.d.nome).sort(), Object.keys(FALAS_MORADORES).sort());
  let n = 0; const pensar = () => { if (n++ % Math.round(2000 / TICK) === 0) m.pensar(); };
  assert.equal(ouvir(mundo, 'fala', 60, pensar).length, 0, 'sem ninguém por perto, ninguém fala sozinho');
  const p = jogador('Ana'), quem = time[0]; mundo.conectar(p); const ditas: string[] = [];
  for (const f of ouvir(mundo, 'fala', 1800, () => { por(mundo, p, quem.x, quem.y); p.d.vida = 100; pensar(); })) if (f.f.i === quem.id) ditas.push(f.f.s as string);
  assert.ok(ditas.length >= 4, String(ditas.length)); assert.equal(new Set(ditas.slice(0, 4)).size, 4, 'passa por todas antes de repetir');
  for (const s of ditas) assert.ok(FALAS_MORADORES[quem.d.nome].includes(s)); assert.equal(mundo.falas.length, 0);
});
