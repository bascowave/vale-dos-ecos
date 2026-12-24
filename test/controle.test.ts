import { test } from 'node:test';
import assert from 'node:assert/strict';
import { novoMundo, plano, ultimo } from './ajuda.ts';

const rotina = () => plano([{ acao: 'coletar', alvo: 'pinheiro', quantidade: 20 }, { acao: 'depositar' }], { repetir: 0 });
const curta = () => plano([{ acao: 'ir', x: 80, y: 84 }]);

test('controle: Assumir segura o agente mesmo sem andar, com ou sem plano', () => {
  const { mundo, jogador, avancar } = novoMundo(), p = jogador('Ana'); mundo.conectar(p); p.agenteEm = mundo.agora;
  mundo.iniciarPlano(p, rotina(), 'agente'); avancar(2); mundo.tomar(p);
  assert.equal(p.d.plano!.situacao, 'pausado'); assert.match(mundo.agentePode(p)!, /humano assumiu/);
  mundo.retomar(p); assert.equal(p.d.plano!.situacao, 'rodando'); assert.equal(mundo.agentePode(p), null);
  mundo.parar(p); mundo.tomar(p); assert.match(mundo.agentePode(p)!, /humano assumiu/, 'agente presente, mas sem plano');
});

test('controle: queda curta não devolve nada; depois de 1 minuto o Eco retoma e avisa', () => {
  const { mundo, jogador, avancar } = novoMundo(), p = jogador('Bia'); mundo.conectar(p); p.agenteEm = mundo.agora;
  mundo.iniciarPlano(p, rotina(), 'agente'); avancar(2); mundo.tomar(p);
  mundo.desconectar(p); avancar(50); assert.ok(mundo.agentePode(p)); assert.equal(p.d.plano!.situacao, 'pausado');
  mundo.conectar(p); avancar(30); assert.ok(p.assumido, 'voltou a tempo: continua no comando');
  mundo.desconectar(p); avancar(61); assert.equal(mundo.agentePode(p), null); assert.equal(p.d.plano!.situacao, 'rodando');
  assert.match(mundo.conectar(p)!.avisos!.join(), /Eco retomou/);
});

test('controle: sem plano, quem assumiu não some do vale durante a espera', () => {
  const { mundo, jogador, avancar } = novoMundo(), p = jogador('Caio'); mundo.conectar(p); p.agenteEm = mundo.agora;
  mundo.tomar(p); assert.ok(p.assumido); p.agenteEm = 1; mundo.desconectar(p); avancar(30); assert.ok(mundo.jogadores.has(p.d.id));
  avancar(40); assert.ok(!mundo.jogadores.has(p.d.id));
});

test('controle: reinício do servidor com o plano em pausa não o deixa parado para sempre', () => {
  const { banco, mundo, jogador, avancar } = novoMundo(), p = jogador('Duda'); mundo.conectar(p);
  mundo.iniciarPlano(p, rotina(), 'agente'); mundo.tomar(p); banco.salvar(p.d); mundo.jogadores.delete(p.d.id);
  const q = mundo.entrar(p.d.id)!; assert.notEqual(q, p); assert.ok(mundo.agentePode(q));
  avancar(61); assert.equal(q.d.plano!.situacao, 'rodando'); assert.equal(mundo.agentePode(q), null);
});

test('tarefa curta: passa na frente da rotina, que continua de onde estava', () => {
  const { mundo, jogador, avancar } = novoMundo(), p = jogador('Eva'); mundo.conectar(p);
  mundo.iniciarPlano(p, rotina(), 'humano'); avancar(120, () => p.d.plano!.feito >= 3); const feito = p.d.plano!.feito, antes = p.d.plano;
  mundo.iniciarPlano(p, curta(), 'humano', true); assert.ok(p.d.plano!.breve);
  mundo.iniciarPlano(p, plano([{ acao: 'ir', x: 80, y: 85 }]), 'humano', true); assert.equal(p.d.interrompido, antes, 'a segunda tarefa não esconde a rotina');
  avancar(90, () => !p.d.plano?.breve); assert.equal(p.d.plano, antes); assert.equal(p.d.plano!.situacao, 'rodando'); assert.equal(p.d.plano!.feito, feito);
  assert.equal(p.d.interrompido, null); assert.match(ultimo(p, 'plano')!, /De volta à rotina/);
  avancar(120, () => p.d.plano!.feito > feito); assert.ok(p.d.plano!.feito > feito, 'voltou a coletar');
});

test('tarefa curta: falha também devolve a rotina; Parar a deixa em pausa; uma rotina nova a substitui', () => {
  const { mundo, jogador, avancar } = novoMundo(), p = jogador('Fabi'); mundo.conectar(p); mundo.iniciarPlano(p, rotina(), 'humano');
  mundo.iniciarPlano(p, plano([{ acao: 'comprar', item: 'machado_tosco', quantidade: 1 }]), 'humano', true); avancar(60, () => !p.d.plano?.breve);
  assert.equal(p.d.plano!.situacao, 'rodando'); assert.ok(p.eventos.some(e => e.tipo === 'plano_falhou'));
  mundo.iniciarPlano(p, curta(), 'humano', true); mundo.parar(p); assert.equal(p.d.plano!.plano.repetir, 0); assert.equal(p.d.plano!.situacao, 'pausado');
  mundo.iniciarPlano(p, curta(), 'humano', true); avancar(60, () => !p.d.plano?.breve); assert.equal(p.d.plano!.situacao, 'pausado', 'estava em pausa, volta em pausa');
  mundo.iniciarPlano(p, curta(), 'humano', true); mundo.iniciarPlano(p, curta(), 'humano'); avancar(60, () => !p.d.plano); assert.equal(p.d.plano, null);
});

test('tarefa curta por cima do agente: o plano dele espera a devolução; andar pausa tudo', () => {
  const { mundo, jogador, avancar } = novoMundo(), p = jogador('Gil'); mundo.conectar(p); p.agenteEm = mundo.agora;
  mundo.iniciarPlano(p, rotina(), 'agente'); mundo.iniciarPlano(p, curta(), 'humano', true); assert.ok(p.assumido); avancar(60, () => !p.d.plano?.breve);
  assert.equal(p.d.plano!.origem, 'agente'); assert.equal(p.d.plano!.situacao, 'pausado'); mundo.retomar(p); assert.equal(mundo.controle(p), 'a');
  mundo.parar(p); p.agenteEm = 0; mundo.iniciarPlano(p, rotina(), 'humano'); mundo.iniciarPlano(p, curta(), 'humano', true); mundo.mover(p, 1, 0); mundo.mover(p, 0, 0);
  assert.deepEqual([p.d.plano!.situacao, p.d.interrompido!.situacao], ['pausado', 'pausado']);
  mundo.retomar(p); avancar(60, () => !p.d.plano?.breve); assert.equal(p.d.plano!.situacao, 'rodando');
  mundo.iniciarPlano(p, rotina(), 'agente'); mundo.iniciarPlano(p, curta(), 'humano', true); mundo.permitirAgente(p, false); avancar(60, () => !p.d.plano);
  assert.equal(p.d.plano, null, 'agente desligado: o plano dele não volta');
});

test('tarefa curta: a rotina própria volta a rodar mesmo com o agente ainda bloqueado', () => {
  const { mundo, jogador, avancar } = novoMundo(), p = jogador('Hugo'); mundo.conectar(p); p.agenteEm = mundo.agora; mundo.tomar(p);
  mundo.iniciarPlano(p, rotina(), 'humano'); mundo.iniciarPlano(p, curta(), 'humano', true); avancar(60, () => !p.d.plano?.breve);
  assert.ok(p.assumido); assert.equal(p.d.plano!.origem, 'humano'); assert.equal(p.d.plano!.situacao, 'rodando');
});
