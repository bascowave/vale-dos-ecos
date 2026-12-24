// O servidor de verdade, em banco temporário, com a chave EVENTOS ligada; no fim, o mesmo banco com ela desligada.
import { after, before, test } from 'node:test';
import assert from 'node:assert/strict';
import { spawn, type ChildProcess } from 'node:child_process';
import { mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { Client, StreamableHTTPClientTransport } from '@modelcontextprotocol/client';
import { WebSocket } from 'ws';
import { Banco } from '../src/banco.ts';
import { semanaDe } from '../src/eco.ts';
import { Mundo } from '../src/mundo.ts';
import { xpDoNivel } from '../src/conteudo.ts';

// Abaixo de 32768, como em acesso.test.ts: dali para cima o Linux empresta portas às conexões de saída.
const PORTA = 19_000 + (process.pid % 2000), BASE = `http://localhost:${PORTA}`, RAIZ = join(import.meta.dirname, '..'), pasta = mkdtempSync(join(tmpdir(), 'vale-eventos-')), ARQUIVO = join(pasta, 'v.db');
const ids = { alfa: '', invasao: '' }; let proc: ChildProcess, sessao = '', chave = '';
const ligar = async (EVENTOS: string) => {
  proc = spawn(process.execPath, ['src/servidor.ts'], { cwd: RAIZ, env: { ...process.env, PORT: String(PORTA), HOST: '127.0.0.1', BANCO: ARQUIVO, MORADORES: '0', EVENTOS }, stdio: ['ignore', 'pipe', 'inherit'] });
  await new Promise<void>((ok, nao) => { proc.stdout!.on('data', d => { if (String(d).includes('no ar')) ok(); }); proc.on('exit', c => nao(new Error('saiu ' + c))); });
};
const desligar = () => new Promise<void>(ok => { proc.once('exit', () => ok()); proc.kill(); });
const agente = async () => { const c = new Client({ name: 'teste', version: '1' }); await c.connect(new StreamableHTTPClientTransport(new URL(BASE + '/mcp'), { requestInit: { headers: { authorization: `Bearer ${chave}` } } })); return c; };
const chamar = async (c: Client, name: string, args: Record<string, unknown> = {}) => { const r = await c.callTool({ name, arguments: args }); return { erro: !!r.isError, texto: (r.content as { text: string }[])[0].text, dados: r.structuredContent as any }; };
const navegador = async (headers: Record<string, string> = {}) => {
  const ws = new WebSocket(`ws://localhost:${PORTA}/ws`, { headers }), msgs: any[] = []; ws.on('message', d => msgs.push(JSON.parse(String(d)))); await new Promise(ok => ws.on('open', ok));
  const ate = async (f: (m: any) => boolean) => { for (let k = 0; k < 160; k++) { const m = msgs.findLast(f); if (m) return m; await new Promise(ok => setTimeout(ok, 50)); } throw new Error('não chegou'); };
  return { msgs, ate, enviar: (m: object) => ws.send(JSON.stringify(m)), fechar: () => ws.close() };
};

before(async () => {
  const banco = new Banco(ARQUIVO), mundo = new Mundo(banco, { agora: Date.now() }), id = banco.criarConta('Teste', 'senha-de-teste')!, p = mundo.entrar(id)!, t = Date.now();
  p.d.xp.combate = xpDoNivel(5); banco.salvar(p.d); sessao = banco.criarSessao(id); chave = banco.gerarChave(id);
  for (const [k, modelo, categoria, min] of [['alfa', 'lobo_alfa', 'minichefe', 40], ['invasao', 'invasao_prado', 'evento', 10]] as const) {
    const inicio = t + min * 60_000; ids[k] = `${modelo}:${inicio}`; banco.gravarOcorrencia({ id: ids[k], modelo, categoria, inicio, fim: null, estado: 'agendada', fase: 0, semana: semanaDe(inicio), salvo: t, dados: '{"inscritos":[]}' });
  }
  banco.gravarOcorrencia({ id: 'invasao_prado:1', modelo: 'invasao_prado', categoria: 'evento', inicio: t - 1000, fim: t, estado: 'concluida', fase: 3, semana: semanaDe(t), salvo: t, dados: '{}' });
  banco.registrarParticipacao({ ocorrencia: 'invasao_prado:1', conta: id, nivel: 5, contribuicao: 1, desempenho: 1, modo: 'h', modos: '{"h":1,"r":0,"a":0}', mortes: 0, elegivel: 1, pontos: 60 });
  banco.fechar(); await ligar('1');
});
after(() => { proc.kill(); setTimeout(() => rmSync(pasta, { recursive: true, force: true }), 300); });

test('eventos ligados: a tela recebe catálogo e agenda, participa, sai e ouve o motivo da recusa', async () => {
  const n = await navegador(); const m = await n.ate(q => q.t === 'mundo'); assert.deepEqual(Object.keys(m.eventos.modelos), ['lobo_alfa', 'invasao_prado']); assert.ok(m.eventos.criaturas.lobo_alfa); assert.ok(!m.criaturas.lobo_alfa, 'fora da lista de criaturas comuns');
  n.enviar({ t: 'entrar', token: sessao }); const o = await n.ate(q => q.t === 'ocorrencias' && q.lista.some((x: any) => x.estado === 'anunciada')); assert.deepEqual(o.seus, []);
  n.enviar({ t: 'evento', op: 'participar', id: ids.invasao }); await n.ate(q => q.t === 'ocorrencias' && q.seus.includes(ids.invasao));
  n.enviar({ t: 'evento', op: 'participar', id: ids.alfa }); await n.ate(q => q.t === 'erro' && /exige combate 7/.test(q.texto));
  n.enviar({ t: 'eventos' }); const p = await n.ate(q => q.t === 'eventos'); assert.equal(p.semana.pontos, 60); assert.equal(p.resultados.length, 1); assert.equal(p.trocas.length, 2);
  n.enviar({ t: 'evento', op: 'sair', id: ids.invasao }); await n.ate(q => q.t === 'ocorrencias' && !q.seus.length && q.agora > o.agora); assert.equal(n.msgs.findLast((q: any) => q.t === 'ocorrencias').seus.length, 0); n.fechar();
});

test('login por cookie: a página joga eventos e vê a própria posição; sair encerra, e entrar de novo traz a agenda', async () => {
  const cookie = `vale_${PORTA}=${sessao}`, posicao = async (cab = {}) => (await (await fetch(BASE + '/api/eventos/ranking', { headers: cab })).json() as any).voce;
  assert.equal((await posicao({ cookie })).posicao, 1); assert.equal(await posicao({ cookie: `vale_${PORTA}=outro` }), null);
  const n = await navegador({ cookie, origin: BASE }); n.enviar({ t: 'entrar' }); await n.ate(q => q.t === 'ocorrencias'); n.enviar({ t: 'evento', op: 'participar', id: ids.invasao }); await n.ate(q => q.t === 'ocorrencias' && q.seus.includes(ids.invasao));
  const s = await fetch(BASE + '/api/sair', { method: 'POST', headers: { cookie, origin: BASE, 'content-type': 'application/json' }, body: '{}' }); assert.equal(s.status, 200); await n.ate(q => q.t === 'sessao_invalida'); assert.equal(await posicao({ cookie }), null);
  const e = await fetch(BASE + '/api/entrar', { method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ nome: 'Teste', senha: 'senha-de-teste' }) }); sessao = (await e.json() as any).token;
  n.msgs.length = 0; n.enviar({ t: 'entrar', token: sessao }); const o = await n.ate(q => q.t === 'ocorrencias'); assert.deepEqual(o.seus, [ids.invasao], 'na mesma conexão, a inscrição volta'); n.enviar({ t: 'evento', op: 'sair', id: ids.invasao }); await n.ate(q => q.t === 'ocorrencias' && !q.seus.length); n.fechar();
});

test('eventos ligados: ranking filtra, mostra a própria posição e não entrega o id da conta', async () => {
  const pegar = async (q = '', cab = {}) => { const r = await fetch(`${BASE}/api/eventos/ranking${q}`, { headers: cab }); return { status: r.status, j: await r.json() as any }; };
  const r = await pegar(); assert.equal(r.j.voce, null); assert.equal(r.j.linhas[0].nome, 'Teste'); assert.equal(r.j.linhas[0].pontos, 60); assert.ok(!('conta' in r.j.linhas[0]));
  assert.equal((await pegar('?modo=h', { authorization: `Bearer ${sessao}` })).j.voce.posicao, 1);
  assert.equal((await pegar('?modo=a')).j.total, 0); assert.equal((await pegar('?faixa=avancado')).j.total, 0); assert.equal((await pegar('?semana=passada')).j.total, 0);
  for (const q of ['?modo=m', '?modo=toString', '?faixa=constructor', '?semana=9']) assert.equal((await pegar(q)).status, 400, q);
  for (const a of ['/arte/lobo_alfa.png', '/arte/espantalho.png', '/eventos.js']) assert.equal((await fetch(BASE + a)).status, 200, a);
});

test('eventos ligados: o agente ganha a 13ª ferramenta, só de leitura, e participa por um passo do plano', async () => {
  const c = await agente(), { tools } = await c.listTools(); assert.equal(tools.length, 13); assert.equal(tools.find(t => t.name === 'eventos')!.annotations!.readOnlyHint, true);
  const cal = await chamar(c, 'eventos'); assert.match(cal.texto, /invasao_prado: Invasão do Prado/); assert.equal(cal.dados.eventos.find((e: any) => e.evento === 'lobo_alfa').pode_entrar, false);
  assert.match((await chamar(c, 'eventos', { operacao: 'detalhe', evento: 'lobo_alfa' })).texto, /O uivo/); assert.ok((await chamar(c, 'eventos', { operacao: 'detalhe' })).erro);
  assert.equal((await chamar(c, 'eventos', { operacao: 'ranking', modo: 'h', faixa: 'iniciante' })).dados.voce.pontos, 60); assert.match((await chamar(c, 'eventos', { operacao: 'resultados' })).texto, /60 pontos de eco/);
  assert.match((await chamar(c, 'guia', { tema: 'planos' })).texto, /evento\{alvo/); assert.match((await chamar(c, 'observar')).texto, /Eventos \(ferramenta eventos\)/);
  const nao = await chamar(c, 'executar_plano', { intencao: 'x', passos: [{ acao: 'evento', alvo: 'lobo_alfa' }] }); assert.ok(nao.erro); assert.match(nao.texto, /combate 7/i);
  const sim = await chamar(c, 'executar_plano', { intencao: 'Defender o Prado', passos: [{ acao: 'evento', alvo: 'invasao_prado' }] }); assert.ok(!sim.erro, sim.texto);
  let e: any; for (let k = 0; k < 40 && !e?.inscrito; k++) { await new Promise(ok => setTimeout(ok, 100)); e = (await chamar(c, 'eventos')).dados.eventos.find((q: any) => q.evento === 'invasao_prado'); } assert.equal(e.inscrito, true); await c.close();
});

test('eventos desligados no mesmo banco: 12 ferramentas, nenhuma mensagem nova e ranking 404', async () => {
  await desligar(); await ligar('0');
  const n = await navegador(), m = await n.ate(q => q.t === 'mundo'); assert.ok(!('eventos' in m)); n.enviar({ t: 'entrar', token: sessao }); await n.ate(q => q.t === 'eu');
  n.enviar({ t: 'evento', op: 'participar', id: ids.invasao }); await n.ate(q => q.t === 'erro' && /desligados/.test(q.texto)); assert.ok(!n.msgs.some((q: any) => q.t === 'ocorrencias')); n.fechar();
  const c = await agente(), { tools } = await c.listTools(); assert.equal(tools.length, 12); assert.ok(!JSON.stringify(tools).includes('lobo_alfa')); assert.ok(!/evento\{alvo/.test((await chamar(c, 'guia', { tema: 'planos' })).texto)); await c.close();
  assert.equal((await fetch(BASE + '/api/eventos/ranking')).status, 404); assert.equal((await fetch(BASE + '/api/ranking')).status, 200);
});
