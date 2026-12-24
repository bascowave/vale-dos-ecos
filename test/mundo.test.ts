import { test } from 'node:test';
import assert from 'node:assert/strict';
import { novoMundo, plano, ultimo } from './ajuda.ts';
import { ITENS, RECEITAS, RECURSOS, CRIATURAS, xpDoNivel } from '../src/conteudo.ts';
import { LUGARES, Mapa } from '../src/mapa.ts';
import { contar } from '../src/mundo.ts';
import { esquemaPlano } from '../src/plano.ts';

test('conteúdo: toda referência aponta para um item que existe', () => {
  for (const r of Object.values(RECURSOS)) assert.ok(ITENS[r.item]);
  for (const [k, r] of Object.entries(RECEITAS)) { assert.ok(ITENS[k]); for (const i in r.ingredientes) assert.ok(ITENS[i], i); }
  for (const c of Object.values(CRIATURAS)) for (const s of c.saque) assert.ok(ITENS[s.item]);
});

test('mapa: é determinístico e todo lugar, recurso e criatura é alcançável', () => {
  const m = new Mapa(), n = new Mapa();
  assert.deepEqual(m.chao, n.chao);
  for (const l of LUGARES) assert.ok(m.caminho(80, 82, l.x, l.y, 3), l.id);
  for (const r of m.recursos) assert.ok(m.caminho(80, 82, r.x, r.y, 1), `${r.tipo} ${r.x},${r.y}`);
  for (const c of m.criaturas) assert.ok(m.caminho(80, 82, c.x, c.y, 0), c.tipo);
  // Grota da Bruma povoada com os recursos e criaturas especificados
  const naGrota = (p: { x: number; y: number }) => m.lugarEm(p.x, p.y)?.id === 'grota';
  assert.equal(m.criaturas.filter(c => c.tipo === 'urso' && naGrota(c)).length, 8);
  assert.equal(m.criaturas.filter(c => c.tipo === 'rondante' && naGrota(c)).length, 7);
  assert.equal(m.recursos.filter(r => r.tipo === 'arvore_brasa' && naGrota(r)).length, 8);
  assert.equal(m.recursos.filter(r => r.tipo === 'ferro' && naGrota(r)).length, 8);
  assert.equal(m.recursos.filter(r => r.tipo === 'prata_lua' && naGrota(r)).length, 5);
});

test('plano completo: coleta, deposita, funde no ofício buscando no cofre e vende', () => {
  const { mundo, jogador, avancar } = novoMundo(); const p = jogador('Ana');
  const r = mundo.iniciarPlano(p, plano([
    { acao: 'coletar', alvo: 'cobre', quantidade: 12 }, { acao: 'depositar' },
    { acao: 'fabricar', item: 'Barra de cobre', quantidade: 6 }, { acao: 'vender', item: 'barra_cobre' },
  ]), 'agente');
  assert.ok(r.ok);
  const s = avancar(600, () => !p.d.plano);
  assert.match(ultimo(p, 'plano')!, /concluído/); assert.ok(s < 300, `levou ${s}s`);
  assert.equal(p.d.cofre.minerio_cobre ?? 0, 0); assert.equal(p.d.mochila.barra_cobre ?? 0, 0);
  assert.ok(p.d.ouro > 60); assert.ok(p.d.xp.mineracao >= 132); assert.ok(p.d.xp.oficio >= 84);
});

test('mochila cheia: guarda no cofre e volta a coletar', () => {
  const { mundo, jogador, avancar } = novoMundo(); const p = jogador('Bia');
  mundo.iniciarPlano(p, plano([{ acao: 'coletar', alvo: 'pinheiro', quantidade: 90 }]), 'agente');
  avancar(1500, () => !p.d.plano);
  assert.match(ultimo(p, 'plano')!, /concluído/);
  assert.equal((p.d.cofre.madeira_pinho ?? 0) + (p.d.mochila.madeira_pinho ?? 0), 90);
  assert.ok(contar(p.d.mochila) <= 60);
});

test('caça: iniciante derruba ratos e sobrevive', () => {
  const { mundo, jogador, avancar } = novoMundo(); const p = jogador('Caio');
  mundo.iniciarPlano(p, plano([{ acao: 'cacar', alvo: 'rato', quantidade: 8 }]), 'agente');
  avancar(900, () => !p.d.plano);
  assert.match(ultimo(p, 'plano')!, /concluído/); assert.equal(p.balanco.abates.rato, 8); assert.equal(p.balanco.mortes, 0);
});

test('morte: perde ouro, renasce na vila e desiste do plano na segunda queda', () => {
  const { mundo, jogador, avancar } = novoMundo(); const p = jogador('Davi');
  p.d.ouro = 1000; p.d.instintos.fugir_abaixo = 0;
  const r = mundo.iniciarPlano(p, plano([{ acao: 'cacar', alvo: 'esqueleto', quantidade: 5 }]), 'agente');
  assert.ok(r.ok && r.avisos!.length === 1);
  avancar(900, () => !p.d.plano); avancar(5);
  assert.match(ultimo(p, 'plano')!, /caiu 2 vezes/); assert.ok(p.d.ouro < 860); assert.ok(mundo.mapa.naVila(p.x, p.y));
});

test('validação: erros dizem o que corrigir', () => {
  const { mundo, jogador } = novoMundo(); const p = jogador('Eva');
  const erro = (passos: unknown[]) => { const r = mundo.iniciarPlano(p, plano(passos), 'agente'); assert.ok(!r.ok); return r.erro; };
  assert.match(erro([{ acao: 'coletar', alvo: 'dragão' }]), /Opções: pinheiro/);
  assert.match(erro([{ acao: 'coletar', alvo: 'prata_lua' }]), /nível 20/);
  assert.match(erro([{ acao: 'comprar', item: 'coroa' }]), /mercadora só vende/);
  assert.match(erro([{ acao: 'coletar', alvo: 'constructor' }]), /não existe/);
  assert.equal(esquemaPlano.safeParse({ passos: [{ acao: 'coletar', alvo: 'cobre', quantidade: -5 }] }).success, false);
});

test('controle: humano assume, agente fica bloqueado até a devolução', () => {
  const { mundo, jogador, avancar } = novoMundo(); const p = jogador('Fabi');
  mundo.conectar(p); p.agenteEm = mundo.agora;
  mundo.iniciarPlano(p, plano([{ acao: 'coletar', alvo: 'cobre', quantidade: 5 }]), 'agente'); avancar(3);
  assert.equal(mundo.controle(p), 'a');
  mundo.mover(p, 1, 0); avancar(1); mundo.mover(p, 0, 0);
  assert.equal(p.d.plano!.situacao, 'pausado'); assert.match(mundo.agentePode(p)!, /humano assumiu/); assert.equal(mundo.controle(p), 'h');
  mundo.retomar(p); assert.equal(mundo.agentePode(p), null);
  avancar(200, () => !p.d.plano); assert.match(ultimo(p, 'plano')!, /concluído/);
  mundo.permitirAgente(p, false); assert.match(mundo.agentePode(p)!, /desligou/);
});

test('ausência: o plano segue sem ninguém conectado e o resumo aparece na volta', () => {
  const { banco, mundo, jogador, avancar } = novoMundo(); const p = jogador('Gil');
  mundo.conectar(p); mundo.iniciarPlano(p, plano([{ acao: 'coletar', alvo: 'pinheiro', quantidade: 20 }], { repetir: 0 }), 'humano');
  mundo.desconectar(p); avancar(400);
  assert.ok(mundo.jogadores.has(p.d.id)); assert.ok(banco.comPlanoAtivo().includes(p.d.id));
  const a = mundo.conectar(p)!; assert.ok(a.itens.madeira_pinho > 30); assert.ok(a.xp.corte! > 300);
  mundo.parar(p); mundo.desconectar(p); avancar(200); assert.ok(!mundo.jogadores.has(p.d.id), 'sem plano, sai do mundo');
});

test('economia: vender em massa derruba o preço, que se recupera com o tempo', () => {
  const { mundo, jogador, avancar } = novoMundo(); const p = jogador('Hugo');
  p.d.mochila = { minerio_ferro: 60 }; const antes = mundo.precoDeVenda('minerio_ferro');
  mundo.iniciarPlano(p, plano([{ acao: 'vender' }]), 'agente'); avancar(30, () => !p.d.plano);
  assert.ok(p.d.ouro - 15 < 60 * antes * 0.8); const depois = mundo.precoDeVenda('minerio_ferro');
  assert.ok(depois < antes * 0.65); avancar(3600); assert.ok(mundo.precoDeVenda('minerio_ferro') >= antes * 0.95);
});

test('venda: o orçamento mostrado é o que a mercadora paga, e o recibo diz o que saiu', () => {
  const { mundo, jogador, avancar } = novoMundo(); const p = jogador('Hebe'); mundo.conectar(p); p.d.mochila = { minerio_ferro: 40 };
  const vender = (extra: object) => { const antes = p.d.ouro; mundo.iniciarPlano(p, plano([{ acao: 'vender', item: 'minerio_ferro', ...extra }]), 'humano'); avancar(30, () => !p.d.plano); return p.d.ouro - antes; };
  const um = mundo.orcar('minerio_ferro', 1).ouro; assert.equal(vender({ quantidade: 1 }), um); assert.equal(p.d.mochila.minerio_ferro, 39);
  const tudo = mundo.orcar('minerio_ferro', 39).ouro, ouro = vender({}); assert.ok(Math.abs(ouro - tudo) <= tudo * 0.03, `estimou ${tudo}, pagou ${ouro}`);
  assert.ok(ultimo(p, 'venda')!.startsWith('Vendeu 39×')); assert.ok(ultimo(p, 'venda')!.includes(`por ${ouro} de ouro`));
});

test('chefe: um grupo vence e todos os participantes são recompensados', () => {
  const { mundo, jogador, avancar } = novoMundo();
  const time = ['Kai', 'Lia', 'Max', 'Nina'].map(jogador);
  for (const p of time) {
    p.d.xp.combate = xpDoNivel(24); p.d.vida = mundo.vidaMaxima(p); p.d.equipado = { arma: 'espada_lua', armadura: 'cota_lua' }; p.d.mochila = { pocao_vida: 10 };
    mundo.iniciarPlano(p, plano([{ acao: 'ir', alvo: 'ruinas' }, { acao: 'cacar', alvo: 'guardiao', quantidade: 1 }]), 'agente');
  }
  const s = avancar(400, () => time.every(p => !p.d.plano));
  for (const p of time) { assert.equal(p.balanco.abates.guardiao, 1, `${p.d.nome}: ${ultimo(p, 'plano')} (${s}s)`); }
  assert.ok(time.filter(p => p.balanco.ouro > 60).length >= 3, 'quem contribuiu recebeu saque');
});

test('grimório: guarda um plano que já terminou, pelo nome ou o mais recente', () => {
  const { mundo, jogador, avancar } = novoMundo(); const p = jogador('Lina');
  assert.ok(!mundo.salvarNoGrimorio(p, 'x').ok);
  for (const [nome, item] of [['a', 'pao'], ['b', 'machado_tosco']]) { p.d.ouro = 100; mundo.iniciarPlano(p, plano([{ acao: 'comprar', item }], { nome }), 'agente'); avancar(60, () => !p.d.plano); }
  assert.ok(mundo.salvarNoGrimorio(p, 'a').ok); assert.equal(p.d.grimorio.a.passos[0].item, 'pao');
  assert.ok(mundo.salvarNoGrimorio(p, 'novo').ok); assert.equal(p.d.grimorio.novo.passos[0].item, 'machado_tosco');
});

test('ralo de ouro: a mochila pode ser ampliada', () => {
  const { mundo, jogador, avancar } = novoMundo(); const p = jogador('Rui'); mundo.conectar(p); p.d.ouro = 215;
  mundo.iniciarPlano(p, plano([{ acao: 'ampliar_mochila' }]), 'agente'); avancar(30, () => !p.d.plano);
  assert.equal(mundo.capacidade(p), 80); assert.equal(p.d.ouro, 65);
  mundo.iniciarPlano(p, plano([{ acao: 'ampliar_mochila' }]), 'agente'); avancar(1); assert.match(ultimo(p, 'plano')!, /custa 500/);
});
