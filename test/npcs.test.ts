import { test } from 'node:test';
import assert from 'node:assert/strict';
import { novoMundo, plano, ultimo } from './ajuda.ts';
import { Mapa } from '../src/mapa.ts';
import { Moradores } from '../src/moradores.ts';
import { HISTORIAS } from '../src/missoes.ts';
import { QUADROS } from '../src/contratos.ts';
import { NPCS } from '../src/npcs.ts';
import { esquemaAparencia } from '../src/aparencia.ts';
import { guia, verQuadros } from '../src/resumo.ts';

test('npcs: todo serviço da vila tem uma pessoa só, ao lado dele e ao alcance', () => {
  const m = new Mapa(), daVila = m.estruturas.filter(e => m.naVila(e.x, e.y));
  for (const s of ['cofre', 'mercadora', 'forja', 'bancada', 'fogueira', 'quadro', 'mercado'] as const) {
    const quem = daVila.filter(e => e.servico === s); assert.equal(quem.length, 1, s);
    const [n] = quem, obra = daVila.find(e => e.tipo === s)!; assert.ok(n.papel && n.saudacao, s);
    assert.ok(Math.max(Math.abs(n.x - obra.x), Math.abs(n.y - obra.y)) <= 1, s); assert.ok(m.caminho(80, 82, n.x, n.y, 1), s);
    assert.ok(m.caminho(80, 82, obra.x, obra.y, 1), `${s}: o NPC não pode tapar o serviço`);
    if (n.aparencia) assert.ok(esquemaAparencia.safeParse(n.aparencia).success, s);
  }
  assert.equal(new Set(m.estruturas.map(e => `${e.x},${e.y}`)).size, m.estruturas.length, 'ninguém em cima de ninguém');
});

test('npcs: quem conta a história é quem está no quadro', () => {
  const { mundo } = novoMundo();
  for (const id of QUADROS) { const e = mundo.contratos.encarregado(id); assert.equal(e.nome, HISTORIAS[id].quem); assert.ok(e.saudacao); }
});

test('npcs: missão só se aceita perto, e o agente consegue chegar lá', () => {
  const { mundo, jogador, avancar } = novoMundo(), p = jogador('Ana'), k = mundo.contratos; mundo.conectar(p);
  const e = k.encarregado('vila'), por = (dx: number) => { p.x = p.d.x = e.x + dx; p.y = p.d.y = e.y + 1; };
  por(4); const longe = k.aceitarMissao(p, 'vila'); assert.ok(!longe.ok); assert.match(longe.erro, /falar com Benedito.*x 81 e y 75/); assert.equal(p.d.quadros!.vila.etapa, null);
  assert.ok(k.aceitar(p, p.d.contratos.find(c => c.quadro === 'moinho')!.id).ok, 'contrato continua valendo de longe');
  p.x = p.d.x = 80; p.y = p.d.y = 82; assert.match(verQuadros(mundo, p), /com Benedito em \(81,75\)/); assert.match(guia(mundo, p, 'geral'), /Rufina \(forja\)/);
  for (const id of ['vila', 'moinho']) {
    const n = k.encarregado(id); assert.ok(!k.aceitarMissao(p, id).ok, id);
    mundo.iniciarPlano(p, plano([{ acao: 'ir', x: n.x, y: n.y }]), 'agente'); avancar(120, () => !p.d.plano);
    assert.match(ultimo(p, 'plano')!, /concluído/); assert.ok(k.aceitarMissao(p, id).ok, id);
  }
});

test('npcs: Benedito deixa de ser morador sem voltar como jogador', () => {
  const { mundo, banco, jogador } = novoMundo(), velho = jogador('Benedito'); velho.d.cofre.minerio_cobre = 9;
  banco.gravar('moradores', { Benedito: velho.d.id });
  mundo.iniciarPlano(velho, plano([{ acao: 'esperar', segundos: 60 }]), 'humano');
  const m = new Moradores(mundo, banco, 10); for (let n = 0; n < 3; n++) m.pensar();
  assert.ok(!mundo.jogadores.has(velho.d.id)); assert.ok(mundo.moradores.has(velho.d.id), 'segue fora dos rankings');
  assert.equal(mundo.jogadores.size, 10); assert.equal(banco.carregar(velho.d.id)!.cofre.minerio_cobre, 9); assert.ok(!banco.comPlanoAtivo().includes(velho.d.id));
});

test('npcs: quem estava parado onde agora há alguém consegue sair', () => {
  const { mundo, jogador, avancar } = novoMundo(), p = jogador('Bia'); mundo.conectar(p);
  for (const n of NPCS) {
    p.x = p.d.x = n.x; p.y = p.d.y = n.y; mundo.iniciarPlano(p, plano([{ acao: 'ir', x: 80, y: 82 }]), 'agente'); avancar(60, () => !p.d.plano);
    assert.match(ultimo(p, 'plano')!, /concluído/, n.nome);
  }
});
