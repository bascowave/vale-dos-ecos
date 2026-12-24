import { test } from 'node:test';
import assert from 'node:assert/strict';
import { novoMundo, plano, ultimo } from './ajuda.ts';
import { contar } from '../src/mundo.ts';

const oficina = [
  { acao: 'coletar', alvo: 'cobre', quantidade: 24 }, { acao: 'coletar', alvo: 'pinheiro', quantidade: 8 }, { acao: 'fabricar', item: 'barra_cobre', quantidade: 12 },
  { acao: 'fabricar', item: 'gibao_couro', quantidade: 1 }, { acao: 'equipar', item: 'gibao_couro' }, { acao: 'fabricar', item: 'espada_cobre', quantidade: 1 }, { acao: 'equipar', item: 'espada_cobre' },
];
/** Como Basco na produção: combate 6, ofício 1, couro no cofre. */
const basco = () => { const w = novoMundo(), p = w.jogador('Basco'); p.d.xp.combate = 40 * 125; p.d.cofre = { couro: 5 }; return { ...w, p }; };

test('sequência: o ofício que as barras garantem vale para as peças, sem aviso falso, e o plano funciona', () => {
  const { mundo, p, avancar } = basco(); assert.equal(mundo.nivel(p, 'oficio'), 1);
  const r = mundo.conferirPlano(p, plano(oficina)); assert.deepEqual(r.erros, []); assert.deepEqual(r.conferencia.filter(c => c.tipo !== 'risco'), []);
  assert.ok(mundo.iniciarPlano(p, plano(oficina), 'agente').ok); avancar(1800, () => !p.d.plano);
  assert.match(ultimo(p, 'plano')!, /concluído/); assert.equal(p.d.equipado.arma, 'espada_cobre'); assert.equal(p.d.equipado.armadura, 'gibao_couro'); assert.ok(mundo.nivel(p, 'oficio') >= 3);
});

test('sequência: nível que nada no plano alcança é recusado antes de gastar tempo, com o motivo', () => {
  const { mundo, p } = basco(), ferro = [{ acao: 'coletar', alvo: 'cobre', quantidade: 4 }, { acao: 'fabricar', item: 'barra_cobre', quantidade: 2 }, { acao: 'fabricar', item: 'barra_ferro', quantidade: 1 }];
  p.d.cofre = { minerio_ferro: 2, madeira_pinho: 1 }; const r = mundo.iniciarPlano(p, plano(ferro), 'agente');
  assert.ok(!r.ok); assert.match(r.erro, /Passo 3 \(fabricar\).*oficio nível 9; o seu é 1 e os passos anteriores só levam a 2/); assert.equal(p.d.plano, null);
  const ordem = mundo.conferirPlano(p, plano([oficina[5], ...oficina.slice(0, 3)])); assert.match(ordem.erros.join(), /Passo 1 .*nível 3/, 'a ordem dos passos conta');
});

test('sequência: material que não vai existir recusa; o que só dá em parte avisa onde para', () => {
  const { mundo, p, avancar } = basco(); p.d.cofre = {};
  assert.match(mundo.conferirPlano(p, plano([{ acao: 'fabricar', item: 'barra_cobre' }])).erros.join(), /não haverá material.*Minério de cobre 0\/2/);
  const meio = plano([{ acao: 'coletar', alvo: 'cobre', quantidade: 6 }, { acao: 'fabricar', item: 'barra_cobre', quantidade: 12 }]), r = mundo.conferirPlano(p, meio);
  assert.deepEqual(r.erros, []); assert.deepEqual(r.conferencia.filter(c => c.tipo !== 'risco').map(c => [c.passo, c.tipo]), [[2, 'interrompe']]); assert.match(r.avisos.join(), /3 de 12/);
  mundo.iniciarPlano(p, meio, 'agente'); avancar(600, () => !p.d.plano); assert.match(ultimo(p, 'plano')!, /Fez 3 de 12/); assert.equal(p.d.mochila.barra_cobre, 3);
  p.d.cofre = {}; p.d.mochila = {}; assert.match(mundo.conferirPlano(p, plano([{ acao: 'coletar', alvo: 'cobre', quantidade: 2 }, { acao: 'fabricar', item: 'barra_cobre' }, { acao: 'fabricar', item: 'barra_cobre' }])).erros.join(), /Passo 3/, 'o que um passo gasta não serve ao outro');
});

test('sequência: saque de caça é condicional, nunca promessa nem recusa', () => {
  const { mundo, p } = basco(); p.d.cofre = {}; p.d.xp.oficio = 40;
  const r = mundo.conferirPlano(p, plano([{ acao: 'cacar', alvo: 'rato', quantidade: 20 }, { acao: 'fabricar', item: 'gibao_couro' }, { acao: 'equipar', item: 'gibao_couro' }]));
  assert.deepEqual(r.erros, []); assert.deepEqual(r.conferencia.filter(c => c.tipo !== 'risco').map(c => [c.passo, c.tipo]), [[2, 'condicional']]);
  assert.match(mundo.conferirPlano(p, plano([{ acao: 'fabricar', item: 'gibao_couro' }])).erros.join(), /não haverá material/, 'sem caçar antes, não há de onde vir');
});

test('sequência: equipar e comer olham a mochila, retirar olha o cofre', () => {
  const { mundo, p } = basco(); p.d.cofre = { espada_cobre: 1 }; p.d.mochila = { pao: 1 };
  assert.match(mundo.conferirPlano(p, plano([{ acao: 'equipar', item: 'espada_cobre' }])).erros.join(), /estará no cofre; ponha retirar antes/);
  assert.deepEqual(mundo.conferirPlano(p, plano([{ acao: 'retirar', item: 'espada_cobre' }, { acao: 'equipar', item: 'espada_cobre' }])).conferencia, []);
  assert.match(mundo.conferirPlano(p, plano([{ acao: 'comer', item: 'pao' }, { acao: 'comer', item: 'pao' }])).erros.join(), /Passo 2 .*não terá/);
  assert.match(mundo.conferirPlano(p, plano([{ acao: 'retirar', item: 'seda' }])).erros.join(), /não haverá Seda/);
  p.d.xp.combate = 0; assert.match(mundo.conferirPlano(p, plano([{ acao: 'retirar', item: 'espada_cobre' }, { acao: 'equipar', item: 'espada_cobre' }])).erros.join(), /combate nível 4/);
});

test('sequência: mochila pequena com instinto "parar" avisa; ouro curto avisa sem recusar', () => {
  const { mundo, p } = basco(); p.d.instintos.mochila_cheia = 'parar';
  assert.match(mundo.conferirPlano(p, plano([{ acao: 'coletar', alvo: 'cobre', quantidade: 90 }])).avisos.join(), /mochila leva 60/);
  p.d.instintos.mochila_cheia = 'depositar'; assert.doesNotMatch(mundo.conferirPlano(p, plano([{ acao: 'coletar', alvo: 'cobre', quantidade: 90 }])).avisos.join(), /mochila/);
  const r = mundo.conferirPlano(p, plano([{ acao: 'comprar', item: 'pao', quantidade: 10 }])); assert.deepEqual(r.erros, []); assert.match(r.avisos.join(), /custa 70 de ouro.*no máximo 15/);
  assert.ok(contar(p.d.mochila) <= mundo.capacidade(p));
});

test('execução: coletar acima do nível falha na hora do passo, mesmo se a promessa não se cumpriu', () => {
  const { mundo, p, avancar } = basco(); mundo.iniciarPlano(p, plano([{ acao: 'coletar', alvo: 'pinheiro', quantidade: 2 }]), 'agente');
  p.d.plano!.plano.passos.push({ acao: 'coletar', alvo: 'carvalho', quantidade: 1 }); avancar(300, () => !p.d.plano); assert.match(ultimo(p, 'plano')!, /Passo 2 falhou: Carvalho exige Corte nível 9/);
});
