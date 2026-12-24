import { test } from 'node:test';
import assert from 'node:assert/strict';
import { xpDoNivel } from '../src/conteudo.ts';
import type { Jogador } from '../src/mundo.ts';
import { novoMundo, plano } from './ajuda.ts';

test('carga: 200 agentes simultâneos cabem no tick', () => {
  const { mundo, jogador, avancar } = novoMundo(); const tipos = ['pinheiro', 'cobre', 'lambari', 'erva_sol'];
  // Cria contas sem o custo do scrypt em série pesar na medição.
  for (let n = 0; n < 200; n++) { const p = jogador('Robo' + n); mundo.iniciarPlano(p, plano([{ acao: 'coletar', alvo: tipos[n % 4], quantidade: 50 }, { acao: 'vender' }], { repetir: 0 }), 'agente'); }
  const t0 = performance.now(); avancar(60); const porTick = (performance.now() - t0) / 1200;
  console.log(`    média de ${porTick.toFixed(2)} ms por tick com 200 agentes (orçamento: 50 ms)`);
  assert.ok(porTick < 25);
});

test('carga: 200 agentes, 30 deles na Invasão do Prado, com folga no p99', () => {
  const { mundo, banco, jogador, avancar } = novoMundo(11, { eventos: true }), tipos = ['pinheiro', 'cobre', 'lambari', 'erva_sol'], gente: Jogador[] = [];
  for (let n = 0; n < 200; n++) {
    const p = jogador('Robo' + n); p.conexoes = 1; gente.push(p); if (n < 30) { p.d.xp.combate = xpDoNivel(8); p.d.vida = mundo.vidaMaxima(p); p.d.mochila = { lambari_assado: 25 }; p.x = 101 + (n % 7) - 3; p.y = 95 + (n % 4); }
    const r = mundo.iniciarPlano(p, n < 30 ? plano([{ acao: 'evento', alvo: 'invasao_prado', segundos: 43_200 }]) : plano([{ acao: 'coletar', alvo: tipos[n % 4], quantidade: 50 }, { acao: 'vender' }], { repetir: 0 }), 'agente'); assert.ok(r.ok);
  }
  avancar(1); const o = mundo.eventos!.atual('invasao_prado')!; o.inicio = mundo.agora + 5000; o.estado = 'anunciada'; avancar(40, () => o.estado === 'ativa'); assert.equal(o.estado, 'ativa'); avancar(5);
  const t: number[] = [], g0 = banco.msGravando; for (let k = 0; k < 1200; k++) { const a = performance.now(); mundo.tick(mundo.agora + 50); mundo.efeitos = []; t.push(performance.now() - a); }
  t.sort((a, b) => a - b); const p99 = t[1187], pior = t.at(-1)!; assert.ok(o.n >= 25, `${o.n} lutando`); assert.equal(mundo.falhas, 0);
  console.log(`    com evento: média ${(t.reduce((a, b) => a + b) / 1200).toFixed(2)} ms, p99 ${p99.toFixed(2)} ms, pior ${pior.toFixed(2)} ms, gravação ${(banco.msGravando - g0).toFixed(0)} ms em 60 s, ${o.n} lutando`); assert.ok(p99 < 25);
});
