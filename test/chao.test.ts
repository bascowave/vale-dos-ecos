import test from 'node:test';
import assert from 'node:assert/strict';
import { contar } from '../src/mundo.ts';
import { DURA_NO_CHAO, MAX_NO_CHAO, xpDoNivel } from '../src/conteudo.ts';
import { novoMundo, plano, ultimo } from './ajuda.ts';

test('chão: largar tira da mochila, só volta se pedirem e não conta como ganho de novo', () => {
  const { mundo, jogador, avancar } = novoMundo(), p = jogador('Ana'); mundo.conectar(p); p.d.mochila = { couro: 5 };
  assert.ok(mundo.largarItem(p, 'couro', 3).ok); assert.equal(p.d.mochila.couro, 2); assert.equal(p.d.chao![0].n, 3);
  mundo.irPara(p, p.x + 3, p.y); avancar(3); mundo.irPara(p, p.d.chao![0].x, p.d.chao![0].y); avancar(3);
  assert.equal(p.d.mochila.couro, 2, 'passar por cima não recolhe o que foi largado');
  mundo.mirar(p, 's' + p.d.chao![0].id); avancar(5, () => !p.d.chao!.length);
  assert.equal(p.d.mochila.couro, 5); assert.equal(p.balanco.itens.couro, undefined);
  assert.equal(mundo.largarItem(p, 'osso').ok, false);
});

test('chão: some no prazo e há limite de montes', () => {
  const { mundo, jogador, avancar } = novoMundo(), p = jogador('Ana'); mundo.conectar(p); p.d.mochila = { couro: 1 };
  mundo.largarItem(p, 'couro'); avancar(DURA_NO_CHAO / 1000 - 5); assert.equal(p.d.chao!.length, 1); avancar(10); assert.equal(p.d.chao!.length, 0);
  p.d.mochila = { couro: MAX_NO_CHAO + 1 }; for (let k = 0; k < MAX_NO_CHAO; k++) { p.d.x = p.x = 80 + k; assert.ok(mundo.largarItem(p, 'couro', 1).ok); }
  assert.match((mundo.largarItem(p, 'couro') as { erro: string }).erro, /demais/); assert.equal(p.d.mochila.couro, 1);
});

test('chão: o saque que não cabe espera o dono, sobrevive a sair do jogo e a caçada volta para buscar', () => {
  const { banco, mundo, jogador, avancar } = novoMundo(), p = jogador('Ana'), b = jogador('Bia'); mundo.conectar(p); mundo.conectar(b);
  p.d.xp.combate = xpDoNivel(20); p.d.vida = mundo.vidaMaxima(p); p.d.equipado = { arma: 'espada_ferro' }; p.d.mochila = { pao: 60 };
  for (let k = 0; k < 40 && !p.d.chao?.length; k++) { const c = mundo.criaturas.find(q => q.tipo === 'rato' && !q.renasceEm)!; mundo.mirar(p, c.id); avancar(90, () => c.renasceEm > 0); }
  assert.equal(p.d.chao![0].item, 'couro'); assert.equal(p.d.mochila.couro, undefined); assert.match(ultimo(p, 'aviso')!, /no chão/);
  banco.salvar(p.d); assert.equal(banco.carregar(p.d.id)!.chao!.length, p.d.chao!.length);
  mundo.mirar(b, 's' + p.d.chao![0].id); assert.equal(b.foco, null);
  p.d.mochila = { pao: 50 }; mundo.iniciarPlano(p, plano([{ acao: 'cacar', alvo: 'rato', quantidade: 1 }]), 'agente');
  avancar(120, () => !p.d.chao!.length); assert.ok(p.d.mochila.couro >= 1); assert.ok(contar(p.d.mochila) <= mundo.capacidade(p));
});

test('chão: planos largam e pegam, e pegar com a mochila cheia explica o motivo', () => {
  const { mundo, jogador, avancar } = novoMundo(), p = jogador('Ana'); mundo.conectar(p); p.d.mochila = { couro: 5, osso: 2 };
  mundo.iniciarPlano(p, plano([{ acao: 'largar', item: 'couro' }, { acao: 'largar', item: 'osso', quantidade: 1 }, { acao: 'pegar' }]), 'agente');
  avancar(10, () => !p.d.plano); assert.match(ultimo(p, 'plano')!, /concluído/); assert.deepEqual([p.d.mochila.couro, p.d.mochila.osso, p.d.chao!.length], [5, 2, 0]);
  mundo.largarItem(p, 'couro'); p.d.mochila = { pao: 58 }; mundo.iniciarPlano(p, plano([{ acao: 'pegar' }]), 'agente');
  avancar(10, () => !p.d.plano); assert.match(ultimo(p, 'plano')!, /cheia/); assert.deepEqual([p.d.mochila.couro, p.d.chao![0].n], [2, 3]);
});
