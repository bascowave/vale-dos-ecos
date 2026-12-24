import { test } from 'node:test';
import assert from 'node:assert/strict';
import { novoMundo, plano, ultimo } from './ajuda.ts';
import { Mundo } from '../src/mundo.ts';
import type { Jogador } from '../src/mundo.ts';
import { CRIATURAS, xpDoNivel } from '../src/conteudo.ts';

const comGrupo = (...nomes: string[]) => comGrupoDe(7, ...nomes);
function comGrupoDe(semente: number, ...nomes: string[]) {
  const w = novoMundo(semente), time = nomes.map(w.jogador);
  for (const p of time) w.mundo.conectar(p);
  for (const p of time.slice(1)) { assert.ok(w.mundo.grupos.convidar(time[0], p.d.nome).ok); assert.ok(w.mundo.grupos.responder(p, true).ok); }
  return { ...w, time };
}
const forte = (w: { mundo: Mundo }, p: Jogador, nv = 24) => { p.d.xp.combate = xpDoNivel(nv); p.d.vida = w.mundo.vidaMaxima(p); p.d.equipado = { arma: 'espada_lua', armadura: 'cota_lua' }; p.d.mochila = { pocao_vida: 10 }; };

test('convites: regras, validade, limite, liderança e dissolução', () => {
  const { mundo, jogador, avancar } = novoMundo(), g = mundo.grupos;
  const p = ['Ana', 'Bia', 'Caio', 'Davi', 'Eva', 'Fabi'].map(jogador); for (const q of p) mundo.conectar(q);
  assert.ok(!g.convidar(p[0], 'Ana').ok); assert.ok(!g.convidar(p[0], 'Ninguém').ok); assert.ok(!g.responder(p[1], true).ok);
  assert.ok(g.convidar(p[0], 'bia').ok); assert.ok(!g.convidar(p[0], 'Bia').ok, 'não repete convite');
  avancar(121); assert.ok(!g.responder(p[1], true).ok, 'convite vence');
  assert.ok(g.convidar(p[0], 'Bia').ok); assert.ok(g.responder(p[1], false).ok); assert.ok(!g.convidar(p[0], 'Bia').ok, 'recusado não insiste'); avancar(61);
  for (const q of p.slice(1, 5)) { assert.ok(g.convidar(p[0], q.d.nome).ok); assert.ok(g.responder(q, true).ok); }
  assert.ok(!g.convidar(p[0], 'Fabi').ok, 'cheio'); assert.ok(!g.convidar(p[1], 'Fabi').ok, 'só quem lidera');
  assert.ok(!g.expulsar(p[1], 'Caio').ok); assert.ok(g.expulsar(p[0], 'Caio').ok); assert.equal(g.de(p[2]), undefined);
  assert.ok(g.sair(p[0]).ok); assert.equal(g.de(p[1])!.lider, p[1].d.id, 'liderança passa adiante');
  g.sair(p[3]); g.sair(p[4]); assert.equal(g.de(p[1]), undefined, 'grupo de um se desfaz');
});

test('grupo sobrevive ao reinício do servidor', () => {
  const { banco, mundo, time } = comGrupo('Ana', 'Bia'); mundo.salvarTudo();
  const outro = new Mundo(banco, { agora: mundo.agora }); assert.equal(outro.grupos.de(time[0])!.membros.length, 2);
});

test('divisão: experiência, abate e ouro para quem está perto; nada para quem está longe', () => {
  const { mundo, time: [a, b, c], avancar } = comGrupo('Ana', 'Bia', 'Caio');
  forte({ mundo }, a, 12); const xpB = b.d.xp.combate, rato = mundo.criaturas.find(q => q.tipo === 'gosma' && Math.max(Math.abs(q.x - c.x), Math.abs(q.y - c.y)) > 28)!;
  a.x = a.d.x = b.x = b.d.x = rato.x; a.y = a.d.y = b.y = b.d.y = rato.y; // Caio fica na vila
  mundo.mirar(a, rato.id); avancar(20, () => rato.renasceEm > 0);
  assert.ok(rato.renasceEm > 0); assert.equal(b.balanco.abates.gosma, 1); assert.equal(b.d.xp.combate - xpB, Math.round(CRIATURAS.gosma.xp * 1.4 / 2));
  assert.equal(c.balanco.abates.gosma, undefined); assert.equal(c.d.xp.combate, 0);
  assert.ok(Math.abs(a.balanco.ouro - b.balanco.ouro) <= 1);
});

test('seguir: acompanha quem lidera pelo mapa e ajuda na luta', () => {
  const { mundo, time: [a, b], avancar } = comGrupo('Ana', 'Bia'); for (const p of [a, b]) { forte({ mundo }, p, 10); p.d.equipado.arma = 'espada_treino'; }
  assert.ok(mundo.iniciarPlano(b, plano([{ acao: 'seguir' }]), 'agente').ok);
  mundo.iniciarPlano(a, plano([{ acao: 'ir', alvo: 'bosque' }]), 'humano'); let pior = 0;
  avancar(40, () => { pior = Math.max(pior, Math.max(Math.abs(a.x - b.x), Math.abs(a.y - b.y))); return !a.d.plano; });
  assert.ok(pior <= 14, `ficou a ${pior} casas`); avancar(3);
  mundo.iniciarPlano(a, plano([{ acao: 'cacar', alvo: 'lobo', quantidade: 3 }]), 'humano'); let ajudou = false;
  avancar(90, () => { for (const q of mundo.criaturas) if (q.tipo === 'lobo' && (q.danos.get(b.d.id) ?? 0) > 0) ajudou = true; return !a.d.plano; });
  assert.ok(ajudou, 'atacou junto'); assert.ok(b.balanco.abates.lobo >= 1);
  mundo.grupos.sair(a); avancar(2); assert.match(ultimo(b, 'plano')!, /não está em um grupo/);
});

test('reunir_grupo: espera os outros e falha com o nome de quem faltou', () => {
  const { mundo, time: [a, b], avancar } = comGrupo('Ana', 'Bia');
  mundo.iniciarPlano(a, plano([{ acao: 'ir', alvo: 'pinheiral' }, { acao: 'reunir_grupo', segundos: 5 }]), 'agente'); avancar(60, () => !a.d.plano);
  assert.match(ultimo(a, 'plano')!, /faltou Bia/);
  mundo.iniciarPlano(a, plano([{ acao: 'reunir_grupo', segundos: 60 }]), 'agente'); mundo.iniciarPlano(b, plano([{ acao: 'seguir' }]), 'agente');
  avancar(60, () => !a.d.plano); assert.match(ultimo(a, 'plano')!, /concluído/);
});

test('chefe: não recupera a vida quando um cai e o grupo segue lutando', () => {
  const { mundo, time, avancar } = comGrupo('Ana', 'Bia', 'Caio'); const chefe = mundo.criaturas.find(q => q.tipo === 'guardiao')!;
  for (const p of time) forte({ mundo }, p); const [a, b, c] = time;
  for (const q of mundo.criaturas) if (q.tipo === 'esqueleto') q.renasceEm = mundo.agora + 9e6; // isola a luta
  for (const p of time) { p.x = p.d.x = chefe.x; p.y = p.d.y = chefe.y; }
  mundo.mirar(a, chefe.id); avancar(1); mundo.mirar(b, chefe.id); mundo.mirar(c, chefe.id); avancar(3);
  chefe.alvo = a; chefe.trocaEm = mundo.agora + 60_000; // o chefe troca de alvo sozinho; aqui interessa a queda de quem ele ataca
  a.d.vida = 1; a.d.mochila = {}; avancar(4, () => a.renasceEm > 0);
  assert.ok(a.renasceEm > 0); const vida = chefe.vida; assert.ok(vida < CRIATURAS.guardiao.vida); assert.ok(chefe.alvo === b || chefe.alvo === c); avancar(2); assert.ok(chefe.vida < vida);
});

test('chefe: líder reúne, os outros seguem, e todos recebem', () => {
  // Em algumas sementes o chefe cai antes de o grupo acabar de se reunir, e quem lidera fica esperando o próximo.
  const { mundo, time, avancar } = comGrupoDe(3, 'Ana', 'Bia', 'Caio', 'Davi'); for (const p of time) forte({ mundo }, p);
  mundo.iniciarPlano(time[0], plano([{ acao: 'ir', alvo: 'ruinas' }, { acao: 'reunir_grupo' }, { acao: 'cacar', alvo: 'guardiao', quantidade: 1 }]), 'agente');
  for (const p of time.slice(1)) mundo.iniciarPlano(p, plano([{ acao: 'seguir' }]), 'agente');
  const s = avancar(200, () => !time[0].d.plano); console.log(`    chefe derrotado em ${s.toFixed(0)}s, com a viagem`);
  assert.match(ultimo(time[1], 'chefe')!, /caiu! .*Ana: \d+ de ouro, .*Davi: \d+ de ouro/, 'todos veem a divisão');
  assert.match(ultimo(time[0], 'plano')!, /concluído/); for (const p of time) { assert.equal(p.balanco.abates.guardiao, 1, p.d.nome); assert.ok(p.balanco.ouro > 50, p.d.nome); }
});

test('chefe: quem só assiste não leva saque, e o novato aprende menos', () => {
  const { mundo, time, avancar } = comGrupo('Ana', 'Bia', 'Caio', 'Nina'); const [a, b, c, nina] = time, chefe = mundo.criaturas.find(q => q.tipo === 'guardiao')!;
  for (const p of [a, b, c]) forte({ mundo }, p);
  for (const q of mundo.criaturas) if (q.tipo === 'esqueleto') q.renasceEm = mundo.agora + 9e6;
  for (const p of time) { p.x = p.d.x = chefe.x; p.y = p.d.y = chefe.y; } nina.x = nina.d.x = chefe.x - 6;
  const antes = a.d.xp.combate; for (const p of [a, b, c]) mundo.iniciarPlano(p, plano([{ acao: 'cacar', alvo: 'guardiao', quantidade: 1 }]), 'humano'); avancar(300, () => { nina.d.vida = 48; return chefe.renasceEm > 0; });
  assert.ok(chefe.renasceEm > 0); assert.equal(nina.d.mochila.nucleo, undefined); assert.equal(nina.balanco.ouro, 0); assert.ok(a.d.mochila.nucleo >= 1);
  assert.ok(nina.d.xp.combate > 0 && nina.d.xp.combate < (a.d.xp.combate - antes) / 2);
});
