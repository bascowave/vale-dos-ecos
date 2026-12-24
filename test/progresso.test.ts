import { test } from 'node:test';
import assert from 'node:assert/strict';
import { novoMundo, plano } from './ajuda.ts';
import { progresso, resumirProgresso } from '../src/progresso.ts';

test('progresso: sem plano não há nada a mostrar; antes do primeiro item a previsão é só um piso de tabela', () => {
  const { mundo, jogador } = novoMundo(), p = jogador('Ana'); assert.equal(progresso(mundo, p), null);
  assert.ok(mundo.iniciarPlano(p, plano([{ acao: 'coletar', alvo: 'pinheiro', quantidade: 20 }, { acao: 'depositar' }]), 'agente').ok);
  const g = progresso(mundo, p)!; assert.equal(g.passo!.feito, 0); assert.equal(g.passo!.quantidade, 20); assert.equal(g.passos_concluidos, 0); assert.equal(g.passos_total, 2);
  assert.equal(g.passo!.previsao.base, 'tabela'); assert.equal(g.passo!.previsao.piso, true); assert.match(resumirProgresso(g), /pelo menos/);
  assert.equal(g.ganho.previsto.itens.madeira_pinho, 20); assert.deepEqual(g.ganho.previsto_ate_agora.itens, {}); assert.deepEqual(g.ganho.real.itens, {});
});

test('progresso: o ritmo medido prevê o fim do passo e o real acompanha o previsto', () => {
  const { mundo, jogador, avancar } = novoMundo(), p = jogador('Bia');
  assert.ok(mundo.iniciarPlano(p, plano([{ acao: 'coletar', alvo: 'pinheiro', quantidade: 40 }]), 'agente').ok);
  avancar(600, () => p.d.plano!.feito >= 15); const g = progresso(mundo, p)!, v = g.passo!.previsao;
  assert.equal(v.base, 'ritmo_atual'); assert.equal(v.piso, false); assert.equal(g.passo!.feito, 15); assert.equal(g.ganho.real.itens.madeira_pinho, 15); assert.equal(g.ganho.previsto_ate_agora.itens.madeira_pinho, 15);
  assert.equal(g.ganho.real.xp.corte, g.ganho.previsto_ate_agora.xp.corte);
  const levou = avancar(1200, () => !p.d.plano); assert.ok(Math.abs(levou - v.segundos!) < v.segundos! * 0.4 + 5, `previu ${v.segundos}s, levou ${levou}s`);
});

test('progresso: pausa não conta tempo, sem fim e chefe ficam sem número, com o motivo', () => {
  const { mundo, jogador, avancar } = novoMundo(), p = jogador('Caio');
  assert.ok(mundo.iniciarPlano(p, plano([{ acao: 'coletar', alvo: 'pinheiro', quantidade: 30 }], { repetir: 0 }), 'agente').ok); avancar(30);
  const g = progresso(mundo, p)!; assert.equal(g.voltas, null); assert.equal(g.previsao_plano.segundos, null); assert.match(g.previsao_plano.motivo!, /sem fim/); assert.equal(g.ganho.previsto_escopo, 'volta'); assert.notEqual(g.previsao_volta.segundos, null);
  mundo.tomar(p); const antes = progresso(mundo, p)!; assert.equal(antes.situacao, 'pausado'); assert.equal(antes.passo!.previsao.segundos, null); avancar(60); assert.equal(progresso(mundo, p)!.ativo_segundos, antes.ativo_segundos);
  const q = jogador('Davi'); mundo.iniciarPlano(q, plano([{ acao: 'coletar', alvo: 'pinheiro', quantidade: 2 }, { acao: 'cacar', alvo: 'guardiao', quantidade: 1 }]), 'agente');
  if (q.d.plano) { const h = progresso(mundo, q)!; assert.equal(h.previsao_plano.segundos, null); assert.match(h.previsao_plano.motivo!, /chefe/); } else assert.fail('o plano com chefe devia começar');
});

test('progresso: a segunda volta usa a duração da primeira e soma as voltas que faltam', () => {
  const { mundo, jogador, avancar } = novoMundo(), p = jogador('Eva');
  assert.ok(mundo.iniciarPlano(p, plano([{ acao: 'coletar', alvo: 'pinheiro', quantidade: 4 }, { acao: 'depositar' }], { repetir: 3 }), 'agente').ok);
  avancar(600, () => p.d.plano!.volta === 1); const g = progresso(mundo, p)!;
  assert.equal(g.volta, 2); assert.equal(g.voltas, 3); assert.equal(g.passo!.previsao.base, 'volta_anterior'); assert.equal(g.previsao_plano.piso, false);
  assert.ok(g.previsao_plano.segundos! > g.previsao_volta.segundos!); assert.equal(g.ganho.previsto.itens.madeira_pinho, 12); assert.equal(g.ganho.previsto_ate_agora.itens.madeira_pinho, 4);
  const soma = Object.values(g.tempos_segundos).reduce((s, n) => s + n!, 0); assert.ok(Math.abs(soma - g.ativo_segundos) <= 4, 'os tempos por atividade somam o tempo de trabalho');
});
