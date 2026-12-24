import { test } from 'node:test';
import assert from 'node:assert/strict';
import { novoMundo, plano } from './ajuda.ts';

test('carga: 200 agentes simultâneos cabem no tick', () => {
  const { mundo, jogador, avancar } = novoMundo(); const tipos = ['pinheiro', 'cobre', 'lambari', 'erva_sol'];
  // Cria contas sem o custo do scrypt em série pesar na medição.
  for (let n = 0; n < 200; n++) { const p = jogador('Robo' + n); mundo.iniciarPlano(p, plano([{ acao: 'coletar', alvo: tipos[n % 4], quantidade: 50 }, { acao: 'vender' }], { repetir: 0 }), 'agente'); }
  const t0 = performance.now(); avancar(60); const porTick = (performance.now() - t0) / 1200;
  console.log(`    média de ${porTick.toFixed(2)} ms por tick com 200 agentes (orçamento: 50 ms)`);
  assert.ok(porTick < 25);
});
