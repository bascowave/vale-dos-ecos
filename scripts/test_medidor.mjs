// Teste de regressão do medidor de FPS e relógio de quadros (Issue #159).
// Executa em Node 24 (V8) e Bun (JSC) sem navegador.
import assert from 'node:assert/strict';
import { criarRelogioQuadros, medidor } from '../web/medidor.js';

function rodarPasso(relogio, t, oculto = false) {
  const rawDt = relogio.passo(t, oculto);
  if (rawDt !== null) medidor.registrarQuadro(rawDt);
  return rawDt;
}

medidor.mostrar(false);

// 1. Controles e travamentos reais em aba visível (150, 250, 251, 500, 1000, 5000 ms)
for (const gap of [150, 250, 251, 500, 1000, 5000]) {
  medidor.resetar();
  const relogio = criarRelogioQuadros();
  let t = 1000;
  assert.equal(rodarPasso(relogio, t, false), null, `gap=${gap}: 1º quadro só ancora`);
  for (let i = 0; i < 119; i++) {
    t += 16.67;
    const dt = rodarPasso(relogio, t, false);
    assert.ok(dt !== null && Math.abs(dt - 16.67) < 1e-6);
  }
  t += gap;
  const dtGap = rodarPasso(relogio, t, false);
  assert.ok(dtGap !== null && Math.abs(dtGap - gap) < 1e-6, `gap=${gap} deve ser medido`);

  const q = medidor.snapshot().quadros;
  const mediaEsperada = (119 * 16.67 + gap) / 120;
  const fpsEsperado = Math.round((1000 / mediaEsperada) * 10) / 10;
  assert.equal(q.amostra, 120, `gap=${gap}: amostra`);
  assert.equal(q.total, 120, `gap=${gap}: total`);
  assert.equal(q.maxMs, gap, `gap=${gap}: maxMs`);
  assert.equal(q.fps, fpsEsperado, `gap=${gap}: fps esperado=${fpsEsperado} obtido=${q.fps}`);
  assert.equal(q.engasgosJanela, 1, `gap=${gap}: engasgosJanela`);
  assert.equal(q.engasgosTotal, 1, `gap=${gap}: engasgosTotal`);
}

// 2. Primeiro quadro (t = 0 e t > 0) apenas ancora, sem 16.67 ms sintético
for (const t0 of [0, 100]) {
  medidor.resetar();
  const relogio = criarRelogioQuadros();
  assert.equal(rodarPasso(relogio, t0, false), null, `t0=${t0} deve retornar null`);
  assert.equal(medidor.snapshot().quadros.amostra, 0, `t0=${t0} não pode fabricar amostra`);
  const dt1 = rodarPasso(relogio, t0 + 20, false);
  assert.equal(dt1, 20, `t0=${t0}: próximo quadro mede exatamente 20 ms`);
  assert.equal(medidor.snapshot().quadros.amostra, 1);
}

// 3. Troca de aba sem rAF intermediário (invalidar + salto de 60000 ms)
{
  medidor.resetar();
  const relogio = criarRelogioQuadros();
  rodarPasso(relogio, 1000, false);
  rodarPasso(relogio, 1016.67, false);
  relogio.invalidar(); // visibilitychange / pagehide / freeze
  assert.equal(rodarPasso(relogio, 61016.67, false), null, '1º quadro pós-retorno apenas reancora');
  assert.equal(medidor.snapshot().quadros.amostra, 1);
  assert.equal(medidor.snapshot().quadros.engasgosTotal, 0);
  assert.equal(medidor.snapshot().quadros.maxMs, 16.67);
  const dtFreeze = rodarPasso(relogio, 61516.67, false);
  assert.ok(dtFreeze !== null && Math.abs(dtFreeze - 500) < 1e-6, 'freeze subsequente visível é registrado');
  assert.equal(medidor.snapshot().quadros.amostra, 2);
  assert.equal(medidor.snapshot().quadros.maxMs, 500);
  assert.equal(medidor.snapshot().quadros.engasgosTotal, 1);
}

// 4. rAF throttled com oculto = true invalida âncora
{
  medidor.resetar();
  const relogio = criarRelogioQuadros();
  rodarPasso(relogio, 500, false);
  rodarPasso(relogio, 516.67, false);
  assert.equal(rodarPasso(relogio, 10516.67, true), null, 'quadro oculto é ignorado');
  assert.equal(rodarPasso(relogio, 20516.67, false), null, '1º quadro visível após oculto reancora');
  assert.equal(rodarPasso(relogio, 20536.67, false), 20);
  const q = medidor.snapshot().quadros;
  assert.equal(q.amostra, 2);
  assert.equal(q.engasgosTotal, 0);
  assert.equal(q.maxMs, 20);
}

// 5. medidor.resetar() preserva âncora em aba visível e não vaza gap após invalidar()
{
  medidor.resetar();
  const relogio = criarRelogioQuadros();
  rodarPasso(relogio, 1000, false);
  rodarPasso(relogio, 1016.67, false);
  medidor.resetar();
  const dtPosReset = rodarPasso(relogio, 1516.67, false);
  assert.ok(dtPosReset !== null && Math.abs(dtPosReset - 500) < 1e-6, 'travamento logo após resetar() visível é capturado');
  assert.equal(medidor.snapshot().quadros.maxMs, 500);
  assert.equal(medidor.snapshot().quadros.engasgosTotal, 1);

  relogio.invalidar();
  medidor.resetar();
  assert.equal(rodarPasso(relogio, 61516.67, false), null, 'gap oculto não vaza mesmo após resetar()');
  assert.equal(medidor.snapshot().quadros.amostra, 0);
  assert.equal(medidor.snapshot().quadros.engasgosTotal, 0);
}

// 6. Timestamps inválidos (NaN, Infinity), duplicados (dt === 0) e salto reverso (t < ultimoT)
{
  medidor.resetar();
  const relogio = criarRelogioQuadros();
  rodarPasso(relogio, 1000, false);
  assert.equal(rodarPasso(relogio, NaN, false), null, 'NaN invalidado');
  assert.equal(rodarPasso(relogio, 1020, false), null, 'pós-NaN reancora');
  assert.equal(rodarPasso(relogio, Infinity, false), null, 'Infinity invalidado');
  assert.equal(rodarPasso(relogio, 1040, false), null, 'pós-Infinity reancora');
  assert.equal(rodarPasso(relogio, 1040, false), null, 'duplicado dt === 0 ignorado');
  assert.equal(rodarPasso(relogio, 1056, false), 16, 'próximo quadro após duplicado funciona');
  assert.equal(rodarPasso(relogio, 900, false), null, 'salto reverso ignorado e reancorado');
  assert.equal(rodarPasso(relogio, 925, false), 25, 'próximo quadro após salto reverso funciona');
  const q = medidor.snapshot().quadros;
  assert.equal(q.amostra, 2);
  assert.equal(q.maxMs, 25);
  assert.equal(q.engasgosTotal, 0);
}

console.log('test_medidor.mjs: OK');
