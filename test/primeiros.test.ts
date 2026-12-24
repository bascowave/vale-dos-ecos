import { test } from 'node:test';
import assert from 'node:assert/strict';
import { novoMundo, plano } from './ajuda.ts';
import { ITENS } from '../src/conteudo.ts';
import { minutosDaMissao, minutosPara } from '../src/contratos.ts';
import { HISTORIAS } from '../src/missoes.ts';
import { oportunidades } from '../src/resumo.ts';

test('primeiros passos: cada um conta uma vez, pedido curto não vale como rotina, e a lista some no fim', () => {
  const { mundo, jogador } = novoMundo(), p = jogador('Novata'); mundo.conectar(p); p.d.primeiros = [];
  mundo.mover(p, 1, 0); mundo.mover(p, 0, 0); mundo.mover(p, 1, 0); assert.deepEqual(p.d.primeiros, ['andar']);
  mundo.iniciarPlano(p, plano([{ acao: 'esperar', segundos: 1 }]), 'humano', true); assert.deepEqual(p.d.primeiros, ['andar']);
  mundo.iniciarPlano(p, plano([{ acao: 'coletar', alvo: 'pinheiro', quantidade: 1 }]), 'humano'); assert.deepEqual(p.d.primeiros, ['andar', 'rotina']);
  mundo.primeiro(p, 'coletar'); mundo.contratos.renovar?.(p);
  const c = p.d.contratos.find(q => !q.aceito); assert.ok(c); assert.ok(mundo.contratos.aceitar(p, c.id).ok);
  assert.equal(p.d.primeiros, null);
});

test('estimativa: cresce com o que falta, zera quando acaba e não chuta chefe nem visita', () => {
  assert.equal(minutosPara({ tipo: 'entregar', alvo: 'minerio_cobre' }, 0), 0);
  assert.ok(minutosPara({ tipo: 'entregar', alvo: 'minerio_cobre' }, 110)! > minutosPara({ tipo: 'entregar', alvo: 'minerio_cobre' }, 10)!);
  assert.equal(minutosPara({ tipo: 'cacar', alvo: 'guardiao' }, 1), null); assert.equal(minutosPara({ tipo: 'visitar', alvo: 'lago' }, 1), null);
  const m = HISTORIAS.vila.missoes[0]; assert.equal(minutosDaMissao(m), minutosPara(m.etapas[0], 110)! + minutosPara(m.etapas[1], 40)!, 'entregar o que acabou de fabricar não conta de novo');
});

test('dicas: a pessoa lê nomes do jogo, o agente recebe ids e passos', () => {
  const { mundo, jogador } = novoMundo(), p = jogador('Leitora'); mundo.conectar(p);
  p.d.mochila = { cota_ferro: 1, espada_ferro: 1 }; p.d.ouro = 5000; p.d.xp.combate = 1e6; p.d.desgaste = { espada_treino: 90 };
  const pessoa = oportunidades(mundo, p, true).join('\n'), agente = oportunidades(mundo, p).join('\n');
  assert.doesNotMatch(pessoa, /[a-z]+_[a-z]+|\bpasso\b/); assert.match(pessoa, /Espada de ferro/);
  assert.match(agente, /passo ampliar_mochila/); assert.match(agente, /espada_ferro/);
  p.d.mochila = {}; p.d.desgaste = {}; p.d.ouro = 0;
  assert.match(oportunidades(mundo, p, true).join(), new RegExp(ITENS.pocao_vida.nome)); assert.match(oportunidades(mundo, p).join(), /pocao_vida/);
});
