import { test } from 'node:test';
import assert from 'node:assert/strict';
import { Medidor, Sonda, causaDaPausa, interpretar } from '../src/medidor.ts';

test('medidor: lê os contadores do Linux e aceita quando faltam', () => {
  assert.deepEqual(interpretar('cpu  100 0 50 800 10 0 5 35 7 0\ncpu0 1 2 3 4 5 6 7 8\n', 'usage_usec 9\nnr_throttled 3\nthrottled_usec 2500\n'), { total: 1000, roubado: 35, barrado: 2.5 });
  assert.equal(interpretar('cpu  1 1 1 1 1 1 1 1', '')!.barrado, 0); assert.equal(interpretar('', ''), null);
});

test('medidor: avisa só ticks lentos, um a cada 10 s, com as partes somando o total', async () => {
  const avisos: string[] = [], m = new Medidor(50, t => avisos.push(t)), t = performance.now();
  m.tick({ inicio: t, simulado: t + 10, fim: t + 20, gravacao: 0, cpu: 20 });
  m.tick({ inicio: t, simulado: t + 70, fim: t + 100, gravacao: 30, cpu: 5 });
  m.tick({ inicio: t + 5000, simulado: t + 5080, fim: t + 5080, gravacao: 0, cpu: 5 });
  m.tick({ inicio: t + 20000, simulado: t + 20080, fim: t + 20080, gravacao: 0, cpu: 5 });
  await new Promise(r => setTimeout(r, 200));
  assert.equal(avisos.length, 2);
  assert.match(avisos[0], /^Tick lento: 100 ms \(gravação 30, envio 30, simulação 40; CPU 5, memória \d+\); 1 desde/);
  assert.match(avisos[1], /; 2 desde o último aviso/);
});

test('sonda: separa máquina congelada, fila da CPU e limite do contêiner', () => {
  assert.equal(causaDaPausa(60, 1, 0), 'congelada'); assert.equal(causaDaPausa(60, 55, 0), 'fila'); assert.equal(causaDaPausa(60, 55, 58), 'limite');
  const s = new Sonda(() => {}); s.olhar(); s.olhar(); assert.match(s.resumo(), /^Sonda de pausas: 2 amostras, .*máquina congelada \d+.*fila da CPU \d+.*limite do contêiner \d+/);
});
