import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { execFileSync } from 'node:child_process';
import { mkdtempSync, readFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { novoMundo, plano } from './ajuda.ts';
import { Banco } from '../src/banco.ts';
import { Mundo, TICK } from '../src/mundo.ts';
import { auditar } from '../scripts/auditoria-saldos.ts';
import { relatorio } from '../scripts/relatorio-eventos.ts';

const AGORA = 1_800_000_000_000;
const comArquivo = (f: (arq: string) => void) => { const d = mkdtempSync(join(tmpdir(), 'vale-')); try { f(join(d, 'vale.db')); } finally { rmSync(d, { recursive: true, force: true }); } };

test('conta em ordem passa pela conferência sem perder nada', () => {
  const { banco, mundo, jogador } = novoMundo(), p = jogador('Ana'), d = structuredClone(p.d) as any; mundo.jogadores.clear();
  Object.assign(d, { ouro: 4321, mochila: { pao: 3, minerio_cobre: 17 }, cofre: { madeira_pinho: 250, osso: 1 }, equipado: { arma: 'espada_cobre', machado: 'machado_tosco' }, desgaste: { espada_cobre: 42.5 }, alforjes: 2, frase: 'Oi' });
  d.grimorio = { Lenha: { nome: 'Lenha', passos: [{ acao: 'coletar', alvo: 'pinheiro', quantidade: 20 }, { acao: 'depositar' }], repetir: 0 } }; d.contratos[0].aceito = true; banco.salvar(d);
  const q = mundo.entrar(d.id)!; assert.deepEqual(JSON.parse(JSON.stringify(q.d)), JSON.parse(JSON.stringify(d)));
});

test('plano em andamento, plano interrompido e ouro retido no mercado sobrevivem à troca de versão', () => comArquivo(arq => {
  const b1 = new Banco(arq), id = b1.criarConta('Bia', 'senha-de-teste')!, m1 = new Mundo(b1, { agora: AGORA }), p = m1.entrar(id)!; p.d.ouro = 500;
  assert.ok(m1.mercado.encomendar(p, 'osso', 10, 5).ok); assert.equal(p.d.ouro, 450);
  m1.iniciarPlano(p, plano([{ acao: 'coletar', alvo: 'pinheiro', quantidade: 200 }], { repetir: 0 }), 'agente'); for (let k = 0; k < 600; k++) m1.tick(m1.agora + TICK); const feito = p.d.plano!.feito; assert.ok(feito > 0);
  m1.iniciarPlano(p, plano([{ acao: 'esperar', segundos: 600 }]), 'humano', true); m1.salvarTudo(); b1.fechar();
  const b2 = new Banco(arq), m2 = new Mundo(b2, { agora: m1.agora + 60_000 }), q = m2.jogadores.get(id)!; assert.ok(q, 'quem tinha plano volta sozinho');
  assert.equal(q.d.plano!.breve, true); assert.equal(q.d.interrompido!.feito, feito); assert.equal(q.d.interrompido!.origem, 'agente'); assert.equal(q.d.ouro, 450);
  const o = b2.ofertasDe(id)[0]; q.x = q.d.x = m2.mapa.nascimento.x; q.y = q.d.y = m2.mapa.nascimento.y; assert.ok(m2.mercado.cancelar(q, o.id).ok); assert.equal(q.d.ouro, 500); b2.fechar();
}));

test('senha e chave antigas valem, e dois cadastros ao mesmo tempo não dividem o nome', async () => {
  const banco = new Banco(':memory:'), id = banco.criarConta('Caio', 'senha-de-teste')!, chave = banco.gerarChave(id); // o formato gravado é o mesmo de antes
  assert.equal(await banco.conferirSenha('caio', 'senha-de-teste'), id); assert.equal(await banco.conferirSenha('Caio', 'errada-errada'), null); assert.equal(await banco.conferirSenha('Ninguem', 'senha-de-teste'), null); assert.equal(banco.contaDaChave(chave), id);
  const r = await Promise.all([banco.cadastrar('Davi', 'senha-de-teste'), banco.cadastrar('DAVI', 'outra-senha-1')]); assert.equal(r.filter(x => x !== null).length, 1);
});

test('auditoria: acha o que foge do padrão, não acusa conta comum e não altera o arquivo', () => comArquivo(arq => {
  const banco = new Banco(arq), mundo = new Mundo(banco, { agora: AGORA }), novo = (nome: string, ouro: unknown, extra: object = {}) => { const p = mundo.entrar(banco.criarConta(nome, 'senha-de-teste')!)!; Object.assign(p.d, { ouro, ...extra }); p.d.historia!.ouro = typeof ouro === 'number' && ouro < 50_000 ? ouro - 15 : 0; banco.salvar(p.d); return p.d.id; };
  for (let k = 0; k < 6; k++) novo('Comum' + 'abcdef'[k], 200 + k * 150); const rico = novo('Rico', 900_000), ruim = novo('Ruim', null, { cofre: { inexistente: 3, osso: -2 } });
  banco.registrarNegocio('osso', 10, 3, rico, AGORA); banco.registrarNegocio('pao', 1, 800_000, ruim, AGORA); banco.fechar();
  const hash = () => createHash('sha256').update(readFileSync(arq)).digest('hex'), antes = hash(), r = auditar(arq); assert.equal(hash(), antes); assert.equal(r.contas, 8);
  assert.deepEqual([...new Set(r.achados.map(a => a.conta))].sort((a, b) => a - b), [rico, ruim]); assert.equal(r.achados.filter(a => a.nivel === 'invalido').length, 3); assert.ok(r.achados.some(a => a.conta === ruim && /pagou 800\.000/.test(a.texto))); assert.ok(r.achados.some(a => a.conta === rico && a.nivel === 'conferir'));
}));

test('eventos: banco de antes ganha as tabelas ao abrir, e desligar a chave não perde prêmio nem ponto', () => comArquivo(arq => {
  const b1 = new Banco(arq), id = b1.criarConta('Eva', 'senha-de-teste')!, m1 = new Mundo(b1, { agora: AGORA }); m1.entrar(id)!.d.ouro = 77; m1.salvarTudo();
  for (const t of ['recompensas', 'participacoes', 'ocorrencias', 'economia']) b1.db.exec(`DROP TABLE ${t}`); b1.fechar(); // como o arquivo de quem ainda não atualizou
  const b2 = new Banco(arq), m2 = new Mundo(b2, { agora: AGORA + 1000, eventos: true }), p = m2.entrar(id)!; assert.equal(p.d.ouro, 77); m2.tick(m2.agora + TICK); assert.equal(m2.eventos!.vista().length, 2);
  b2.gravarOcorrencia({ id: 'lobo_alfa:1', modelo: 'lobo_alfa', categoria: 'minichefe', inicio: AGORA, fim: AGORA + 1, estado: 'concluida', fase: 2, semana: m2.eventos!.semana, salvo: AGORA, dados: '{}' });
  b2.registrarParticipacao({ ocorrencia: 'lobo_alfa:1', conta: id, nivel: 9, contribuicao: 1, desempenho: 1, modo: 'h', modos: '{}', mortes: 0, elegivel: 1, pontos: 24 }); m2.premios.criar('lobo_alfa:1', id, { nome: 'Lobo Alfa', xp: 0, ouro: 100, fragmentos: 1, itens: {}, modo: 'h' });
  const abertas = b2.ocorrenciasAbertas().length; b2.fechar(); // cai antes de pagar
  const b3 = new Banco(arq), m3 = new Mundo(b3, { agora: AGORA + 5000 }), q = m3.entrar(id)!; q.conexoes = 1; assert.equal(m3.eventos, null); for (let k = 0; k < 200; k++) m3.tick(m3.agora + TICK);
  assert.equal(q.d.ouro, 177, 'prêmio pendente sai com os eventos desligados'); assert.equal(q.d.fragmentos, 1); m3.salvarTudo(); assert.equal(b3.ocorrenciasAbertas().length, abertas, 'a agenda fica como estava'); b3.fechar();
  const b4 = new Banco(arq), m4 = new Mundo(b4, { agora: AGORA + 20_000, eventos: true }), r = m4.entrar(id)!; r.conexoes = 1; for (let k = 0; k < 200; k++) m4.tick(m4.agora + TICK); assert.equal(r.d.ouro, 177, 'não paga de novo'); assert.equal(m4.eventos!.pessoal(r).semana.pontos, 24); b4.fechar();
  const rel = relatorio(arq, 14, AGORA + 30_000), alfa = rel.modelos.find(m => m.modelo === 'lobo_alfa')!; assert.deepEqual([alfa.total, alfa.comGente, alfa.vitorias, alfa.recomendadosVenceram], [1, 1, 1, 1]); assert.equal(rel.semLinha, 0); assert.equal(rel.pagamentos, 1); assert.equal(rel.portao.vitorias, 1);
  assert.match(execFileSync(process.execPath, ['scripts/relatorio-eventos.ts', arq, '100000'], { encoding: 'utf8' }), /\d{4}-\d\d-\d\d: eventos [\s\S]*Portão da Fase 2/, 'a linha de comando também funciona');
}));
