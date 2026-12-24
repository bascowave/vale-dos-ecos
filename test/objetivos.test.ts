import { test } from 'node:test';
import assert from 'node:assert/strict';
import { novoMundo, plano } from './ajuda.ts';
import { CONTRATOS_ACEITOS, CRIATURAS, xpDoNivel, type Pericia } from '../src/conteudo.ts';
import { QUADROS, type Contrato } from '../src/contratos.ts';
import { listarObjetivos, planejar, resumirPlanejamento } from '../src/objetivos.ts';
import { esquemaPlano } from '../src/plano.ts';
import type { Jogador, Mundo } from '../src/mundo.ts';

const visitar = (m: Mundo, p: Jogador, id: string) => { const e = m.contratos.encarregado(id); p.x = p.d.x = e.x; p.y = p.d.y = e.y + 1; };
const caca = (id: number, quadro: string, quantidade: number, aceito = true, alvo = 'rato'): Contrato => ({ id, quadro, tamanho: 1, tipo: 'cacar', alvo, quantidade, feito: 0, ouro: 100, xp: 50, pericia: 'combate', aceito });
const nivel = (p: Jogador, n: Partial<Record<Pericia, number>>) => { for (const [k, v] of Object.entries(n)) p.d.xp[k as Pericia] = xpDoNivel(v!); };
const foto = (p: Jogador) => JSON.stringify([p.d.contratos, p.d.quadros, p.d.plano, p.d.mochila, p.d.cofre]);

test('objetivos: missão que destrava a mesma caça vem antes, e uma caçada de 170 vale para os três pedidos', () => {
  const { mundo, jogador, avancar } = novoMundo(), p = jogador('Basco'); nivel(p, { combate: 14, corte: 5 });
  p.d.contratos = [caca(901, 'porteira', 170), caca(902, 'moinho', 65)]; visitar(mundo, p, 'porteira'); assert.ok(mundo.contratos.aceitarMissao(p, 'porteira').ok);
  const antes = foto(p), j = planejar(mundo, p), passos = j.rota.passos; assert.equal(foto(p), antes, 'planejar não muda nada');
  const n = passos.findIndex(s => s.acao === 'cacar' && s.alvo === 'rato'); assert.equal(passos[n].quantidade, 170); assert.equal(passos.filter(s => s.acao === 'cacar' && s.alvo === 'rato').length, 1);
  assert.ok(passos.slice(0, n).some(s => s.acao === 'entregar_contratos' && s.alvo === 'porteira'), 'a lenha é entregue antes da caça, para a etapa seguinte abrir');
  const c = j.rota.compartilhados.find(q => q.alvo === 'rato')!; assert.deepEqual(c.conta_para.map(q => q.faltam).sort((a, b) => a - b), [55, 65, 170]); assert.equal(c.abates, 170); assert.equal(c.sem_juntar, 290);
  // A prova de verdade: executar a rota sugerida resolve os três pedidos.
  p.d.instintos.fugir_abaixo = 20; p.d.ouro = 50; const r = mundo.iniciarPlano(p, esquemaPlano.parse({ passos }), 'agente'); assert.ok(r.ok, JSON.stringify(r));
  avancar(6000, () => !p.d.plano); assert.equal(p.d.plano, null); assert.deepEqual(p.d.contratos.filter(x => x.aceito), []); assert.equal(mundo.contratos.quadro(p, 'porteira').missao, 1, 'o capítulo foi concluído');
});

test('objetivos: cinco missões abertas e três bloqueadas, com o requisito que falta', () => {
  const { mundo, jogador } = novoMundo(), p = jogador('Igor'); nivel(p, { combate: 8, oficio: 5, mineracao: 6, herbalismo: 6, corte: 5, pesca: 5 } as Partial<Record<Pericia, number>>);
  const l = listarObjetivos(mundo, p).filter(o => o.tipo === 'missao'); assert.equal(l.length, QUADROS.length);
  const presos = l.filter(o => o.estado === 'bloqueado'); assert.deepEqual(presos.map(o => o.quadro).sort(), ['abrigo', 'atalaia', 'salina']); assert.equal(l.filter(o => o.estado === 'disponivel').length, 5);
  for (const o of presos) { const falta = o.requisitos.filter(r => !r.atende); assert.ok(falta.length, o.quadro); assert.match(o.motivo!, /Exige/); assert.ok(falta.every(r => r.atual < r.exige)); }
  assert.ok(presos.find(o => o.quadro === 'atalaia')!.requisitos.some(r => r.requisito === 'corte' && !r.atende)); assert.ok(presos.find(o => o.quadro === 'salina')!.requisitos.some(r => r.requisito === 'pesca' && !r.atende));
  assert.match(resumirPlanejamento(planejar(mundo, p)), /Bloqueados:/);
});

test('objetivos: sugere aceitar o que se sobrepõe, respeita as três vagas e não aceita nada', () => {
  const { mundo, jogador } = novoMundo(), p = jogador('Lia'); nivel(p, { combate: 8, corte: 3 });
  p.d.contratos = [caca(1, 'moinho', 65, true), caca(2, 'vila', 40, true, 'gosma'), caca(3, 'porteira', 170, false), caca(4, 'vila', 30, false)];
  const antes = foto(p), j = planejar(mundo, p); assert.equal(foto(p), antes); assert.equal(j.vagas, 1);
  const cs = j.aceitar.filter(a => a.tipo === 'contrato'); assert.equal(cs.length, 1, 'só cabe mais um contrato'); assert.equal(cs[0].contrato, 3, 'o que mais aproveita');
  assert.ok(j.aceitar.some(a => a.id === 'missao:porteira'), 'missão não ocupa vaga'); assert.ok(j.rota_se_aceitar!.compartilhados.some(c => c.conta_para.length >= 3));
  p.d.contratos[2].aceito = true; assert.equal(p.d.contratos.filter(c => c.aceito).length, CONTRATOS_ACEITOS);
  const cheio = planejar(mundo, p); assert.equal(cheio.vagas, 0); assert.ok(!cheio.aceitar.some(a => a.tipo === 'contrato')); assert.match(cheio.objetivos.find(o => o.contrato === 4)!.motivo!, /Limite de 3/);
});

test('objetivos: dois pedidos do mesmo item não contam com o mesmo estoque', () => {
  const { mundo, jogador } = novoMundo(), p = jogador('Noa'), quer = (id: number, quadro: string): Contrato => ({ ...caca(id, quadro, 20), tipo: 'entregar', alvo: 'madeira_pinho', pericia: 'corte' });
  p.d.contratos = [quer(1, 'vila'), quer(2, 'porteira')]; p.d.cofre = { madeira_pinho: 25 };
  assert.equal(listarObjetivos(mundo, p).filter(o => o.estado === 'pronto').length, 2, 'cada um, sozinho, está pronto');
  const { passos } = planejar(mundo, p).rota; assert.equal(passos.filter(s => s.acao === 'coletar').reduce((s, x) => s + x.quantidade!, 0), 15); assert.equal(passos.filter(s => s.acao === 'entregar_contratos').length, 2);
});

test('objetivos: em qualquer nível a rota passa na conferência do jogo ou explica o que ficou de fora', () => {
  for (const n of [1, 6, 12, 20, 30, 40]) {
    const { mundo, jogador } = novoMundo(n), p = jogador('Rui'); for (const k of Object.keys(p.d.xp) as Pericia[]) p.d.xp[k] = xpDoNivel(n);
    mundo.contratos.renovar(p); for (const id of QUADROS) { visitar(mundo, p, id); mundo.contratos.aceitarMissao(p, id); }
    for (const c of p.d.contratos.slice(0, 3)) c.aceito = true; p.d.ouro = 1000;
    const j = planejar(mundo, p); assert.ok(j.rota.passos.length > 0 && j.rota.passos.length <= 30); assert.ok(!j.rota.passos.some(s => s.acao === 'cacar' && CRIATURAS[s.alvo!].chefe));
    const r = mundo.conferirPlano(p, plano(j.rota.passos)); assert.deepEqual(r.erros, [], `nível ${n}`);
  }
});
