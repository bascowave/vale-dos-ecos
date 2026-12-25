import { after, before, test } from 'node:test';
import assert from 'node:assert/strict';
import { spawn, type ChildProcess } from 'node:child_process';
import { join } from 'node:path';
import { request } from 'node:http';
import { Client, StreamableHTTPClientTransport } from '@modelcontextprotocol/client';
import { StdioClientTransport } from '@modelcontextprotocol/client/stdio';
import { WebSocket } from 'ws';

const PORTA = 38_000 + (process.pid % 2000), BASE = `http://localhost:${PORTA}`, RAIZ = join(import.meta.dirname, '..');
let proc: ChildProcess, token = '', chave = '';
const post = async (rota: string, corpo: unknown = {}, cab: Record<string, string> = {}) => {
  const r = await fetch(BASE + rota, { method: 'POST', headers: { 'content-type': 'application/json', ...cab }, body: JSON.stringify(corpo) });
  return { status: r.status, j: await r.json() as Record<string, any> };
};
const conectar = async (k: string) => {
  const c = new Client({ name: 'teste', version: '1' });
  await c.connect(new StreamableHTTPClientTransport(new URL(BASE + '/mcp'), { requestInit: { headers: { authorization: `Bearer ${k}` } } }));
  return c;
};
const chamar = async (c: Client, name: string, args: Record<string, unknown> = {}) => {
  const r = await c.callTool({ name, arguments: args }); return { erro: !!r.isError, texto: (r.content as { text: string }[])[0].text };
};

before(async () => {
  proc = spawn(process.execPath, ['src/servidor.ts'], { cwd: RAIZ, env: { ...process.env, PORT: String(PORTA), HOST: '127.0.0.1', BANCO: ':memory:', MORADORES: '2', LIMITE_CONTAS: '14' }, stdio: ['ignore', 'pipe', 'inherit'] });
  await new Promise<void>((ok, nao) => { proc.stdout!.on('data', d => { if (String(d).includes('no ar')) ok(); }); proc.on('exit', c => nao(new Error('saiu ' + c))); });
});
after(() => { proc.kill(); });

test('contas: cadastro, senha errada, nome repetido e nome inválido', async () => {
  const r = await post('/api/registrar', { nome: 'Teste', senha: 'senha-de-teste' }); assert.equal(r.status, 200); token = r.j.token;
  assert.equal((await post('/api/registrar', { nome: 'teste', senha: 'senha-de-teste' })).status, 409);
  assert.equal((await post('/api/entrar', { nome: 'Teste', senha: 'errada-errada' })).status, 401);
  assert.equal((await post('/api/registrar', { nome: '<b>x</b>', senha: 'senha-de-teste' })).status, 400);
  assert.equal((await post('/api/chave')).status, 401);
  chave = (await post('/api/chave', {}, { authorization: `Bearer ${token}` })).j.chave; assert.match(chave, /^eco_/);
});

test('aparência: vale desde o cadastro, muda no jogo e aparece no perfil', async () => {
  const visual = [1, 6, 9, 0, 3, 0, 2, 5, 0];
  assert.equal((await post('/api/registrar', { nome: 'Bela', senha: 'senha-de-teste', aparencia: [9, 0, 0, 0, 0, 0, 0, 0, 0] })).status, 400);
  const r = await post('/api/registrar', { nome: 'Bela', senha: 'senha-de-teste', aparencia: visual }); assert.equal(r.status, 200, 'o erro de aparência não ocupa o nome');
  const ws = new WebSocket(`ws://localhost:${PORTA}/ws`), msgs: any[] = []; ws.on('message', d => msgs.push(JSON.parse(String(d)))); await new Promise(ok => ws.on('open', ok));
  const ate = async (f: (m: any) => boolean) => { for (let k = 0; k < 100; k++) { const m = msgs.findLast(f); if (m) return m; await new Promise(ok => setTimeout(ok, 50)); } throw new Error('não chegou'); };
  ws.send(JSON.stringify({ t: 'entrar', token: r.j.token })); assert.deepEqual((await ate(m => m.t === 'eu')).aparencia, visual);
  const outro = [0, 1, 1, 1, 1, 1, 1, 1, 1]; ws.send(JSON.stringify({ t: 'personalizar', aparencia: outro, frase: ' Olá\u0007 vale ' })); ws.send(JSON.stringify({ t: 'perfil', nome: 'bela' }));
  const p = await ate(m => m.t === 'perfil'); assert.deepEqual(p.aparencia, outro); assert.equal(p.frase, 'Olá  vale'); assert.equal(p.niveis.combate, 1);
  for (const k of ['ouro', 'mochila', 'cofre', 'x', 'y']) assert.ok(!(k in p), `${k} é privado`);
  ws.send(JSON.stringify({ t: 'personalizar', aparencia: [0, 99, 0, 0, 0, 0, 0, 0, 0] })); await ate(m => m.t === 'erro' && m.texto === 'Pedido inválido.');
  ws.send(JSON.stringify({ t: 'perfil', nome: 'Ninguem' })); await ate(m => m.t === 'erro' && /Ninguém/.test(m.texto)); ws.close();
});

test('ranking: responde sem conta, mostra a própria posição a quem entrou e recusa listas inventadas', async () => {
  const r = await (await fetch(BASE + '/api/ranking')).json() as Record<string, any>; assert.ok(Array.isArray(r.linhas)); assert.equal(r.voce, null);
  for (const l of r.linhas) assert.deepEqual(Object.keys(l).sort(), ['nome', 'pos', 'valor', 'xp']);
  for (const q of ['lista=guardiao', 'lista=pesca&modo=a']) assert.equal((await fetch(`${BASE}/api/ranking?${q}`)).status, 200, q);
  for (const q of ['lista=ouro', 'lista=constructor', 'modo=m', 'modo=toString']) assert.equal((await fetch(`${BASE}/api/ranking?${q}`)).status, 400, q);
});

test('HTTP: não serve arquivos fora da lista e recusa Host estranho', async () => {
  for (const r of ['/../package.json', '/%2e%2e/dados/vale.db', '/src/servidor.ts', '/constructor']) assert.equal((await fetch(BASE + r)).status, 404, r);
  const estranho = await new Promise<number>((ok, nao) => request({ host: '127.0.0.1', port: PORTA, path: '/', headers: { host: 'malicioso.example' } }, r => { r.resume(); ok(r.statusCode!); }).on('error', nao).end());
  assert.equal(estranho, 403);
  assert.equal((await fetch(BASE + '/mcp', { method: 'POST', headers: { 'content-type': 'application/json' }, body: '{}' })).status, 401);
});

test('versão: o servidor diz qual é a da página, para abas antigas recarregarem', async () => {
  const ws = new WebSocket(`ws://localhost:${PORTA}/ws`), m = await new Promise<any>(ok => ws.once('message', d => ok(JSON.parse(String(d))))); ws.close();
  assert.equal(m.t, 'mundo'); assert.match(m.versao, /^[0-9a-f]{12}$/);
});

test('wiki: página e dados abrem sem conta', async () => {
  for (const [r, tipo] of [['/wiki', 'text/html'], ['/wiki.js', 'text/javascript'], ['/wiki.css', 'text/css'], ['/criador.js', 'text/javascript'], ['/personagem.js', 'text/javascript'], ['/aparencia.js', 'text/javascript'], ['/animacao.js', 'text/javascript'], ['/cenario.js', 'text/javascript'], ['/arte/cenario.png', 'image/png'], ['/arte/natureza.png', 'image/png'], ['/arte/golem.png', 'image/png'], ['/arte/soberano.png', 'image/png'], ['/corpo.js', 'text/javascript'], ['/arte/pessoa.bin', 'application/octet-stream']]) { const q = await fetch(BASE + r); assert.equal(q.status, 200, r); assert.ok(q.headers.get('content-type')!.startsWith(tipo), r); }
  const d = await (await fetch(BASE + '/wiki.json')).json() as Record<string, any>; assert.equal(d.criaturas.lobo.nome, 'Lobo'); assert.ok(d.ondeCriaturas.lobo.length > 0);
});

test('licença: crédito e código-fonte ao alcance de quem joga', async () => {
  const r = await fetch(BASE + '/codigo', { redirect: 'manual' }); assert.equal(r.status, 302); assert.match(r.headers.get('location')!, /^https:\/\/github\.com\//);
  for (const p of ['/', '/wiki', '/paineis.js']) { const t = await (await fetch(BASE + p)).text(); assert.match(t, /Baseado em/, p); assert.match(t, /bascowave/, p); assert.match(t, /codigo['"]/, p); }
});

test('MCP: o agente se orienta, planeja, espera, erra com clareza e guarda o plano', async () => {
  const c = await conectar(chave);
  const nomes = (await c.listTools()).tools.map(t => t.name).sort();
  assert.deepEqual(nomes, ['aguardar', 'conferir_plano', 'contratos', 'executar_plano', 'falar', 'grimorio', 'grupo', 'guia', 'mercado', 'objetivos', 'observar', 'parar']);
  assert.match((await chamar(c, 'observar')).texto, /Teste: vida 48\/48, ouro 15, em Vila do Eco/);
  for (const tema of ['geral', 'planos', 'recursos', 'criaturas', 'receitas', 'itens', 'lugares', 'precos']) assert.ok((await chamar(c, 'guia', { tema })).texto.length > 80);
  const ruim = await chamar(c, 'executar_plano', { intencao: 'x', passos: [{ acao: 'coletar', alvo: 'ouro' }] });
  assert.ok(ruim.erro); assert.match(ruim.texto, /Opções: pinheiro/);
  const bom = await chamar(c, 'executar_plano', { intencao: 'Testar o plano', passos: [{ acao: 'comprar', item: 'pao', quantidade: 1 }, { acao: 'comer', item: 'pao' }] });
  assert.ok(!bom.erro, bom.texto);
  assert.ok(!(await chamar(c, 'grimorio', { operacao: 'salvar', nome: 'Lanche' })).erro);
  const fim = await chamar(c, 'aguardar', { segundos: 20 }); assert.match(fim.texto, /Plano concluído/); assert.match(fim.texto, /-7 de ouro/);
  assert.match((await chamar(c, 'grimorio', { operacao: 'listar' })).texto, /Lanche/);
  assert.ok((await chamar(c, 'mercado', { operacao: 'fechar', oferta: 999 })).erro);
  assert.ok((await chamar(c, 'mercado', { operacao: 'encomendar', item: 'nada', quantidade: 1, preco_unitario: 1 })).erro);
  const pedido = await chamar(c, 'mercado', { operacao: 'encomendar', item: 'Osso antigo', quantidade: 2, preco_unitario: 3 }); assert.match(pedido.texto, /Encomendou 2× Osso antigo a 3 cada.*Oferta #\d+/);
  assert.match((await chamar(c, 'mercado', { operacao: 'listar', item: 'osso' })).texto, /2× a 3, de Teste/); assert.match((await chamar(c, 'mercado', { operacao: 'listar' })).texto, /osso: ninguém vende; encomendas até 3/);
  assert.match((await chamar(c, 'observar')).texto, /encomenda osso×2 a 3 cada \(vence em 7 d\)/);
  const { resumo } = await (await fetch(BASE + '/mercado.json')).json() as any; assert.equal(resumo.osso.compra, 3);
  const meu = /#(\d+)/.exec((await chamar(c, 'mercado', { operacao: 'minhas' })).texto)![1]; assert.match((await chamar(c, 'mercado', { operacao: 'cancelar', oferta: +meu })).texto, /6 de ouro voltaram/);
  await c.close();
});

test('MCP: dados estruturados ao lado do texto, anotações certas e nenhum segredo', async () => {
  const c = await conectar(chave), { tools } = await c.listTools(), le = tools.filter(t => t.annotations?.readOnlyHint).map(t => t.name).sort(); // listar antes faz o cliente conferir cada resposta contra o outputSchema
  assert.deepEqual(le, ['aguardar', 'conferir_plano', 'guia', 'objetivos', 'observar']); assert.ok(tools.every(t => typeof t.annotations?.readOnlyHint === 'boolean' && typeof t.annotations?.destructiveHint === 'boolean' && (t._meta as any).securitySchemes));
  const dados = async (name: string, args: Record<string, unknown> = {}) => { const r = await c.callTool({ name, arguments: args }); assert.ok(!r.isError, JSON.stringify(r.content)); assert.ok(!/eco_|vat_|vrt_|senha|token/i.test(JSON.stringify(r.structuredContent)), name); return r.structuredContent as any; };
  const nao = await dados('conferir_plano', { passos: [{ acao: 'fabricar', item: 'barra_cobre', quantidade: 5 }] }); assert.equal(nao.pode_comecar, false); assert.equal(nao.conferencia[0].tipo, 'impossivel');
  assert.equal((await dados('observar')).plano, null, 'conferir não começa nada'); assert.equal((await dados('conferir_plano', { passos: [{ acao: 'coletar', alvo: 'cobre', quantidade: 10 }, { acao: 'fabricar', item: 'barra_cobre', quantidade: 5 }] })).pode_comecar, true);
  const x = await dados('executar_plano', { intencao: 'Juntar lenha', passos: [{ acao: 'coletar', alvo: 'pinheiro', quantidade: 5 }], guarda: { regioes: ['Pinheiral'], comida_minima: 0 } }); assert.equal(x.plano.passo.quantidade, 5); assert.equal(x.plano.situacao, 'rodando');
  const recusa = await chamar(c, 'executar_plano', { intencao: 'x', passos: [{ acao: 'cacar', alvo: 'golem' }], guarda: { acima_do_nivel: 0 } }); assert.ok(recusa.erro); assert.match(recusa.texto, /guarda deste plano/);
  const a = await dados('aguardar', { segundos: 1 }), o = await dados('observar'); assert.equal(a.plano.passos_total, 1); assert.ok(o.pericias.combate.nivel >= 1 && o.mochila.capacidade > 0); assert.ok(o.eventos.length && o.eventos.every((e: any, n: number) => !n || e.id > o.eventos[n - 1].id), 'ids crescentes');
  const j = await dados('objetivos'); assert.equal(j.vagas, 3); assert.equal(j.objetivos.filter((q: any) => q.tipo === 'missao').length, 8); assert.match((await chamar(c, 'objetivos')).texto, /Contratos aceitos: 0 de 3/); assert.match((await chamar(c, 'observar')).texto, /Andamento: 0\/1 passos/);
  await chamar(c, 'parar'); await c.close();
});

test('MCP: chave inválida é recusada e gerar outra revoga a anterior', async () => {
  await assert.rejects(conectar('eco_falsa'));
  const nova = (await post('/api/chave', {}, { authorization: `Bearer ${token}` })).j.chave;
  await assert.rejects(conectar(chave)); chave = nova; await (await conectar(chave)).close();
});

test('MCP: executar do grimório não devolve aviso do plano anterior', async () => {
  const c = await conectar(chave);
  assert.ok(!(await chamar(c, 'executar_plano', { nome: 'Vigia', intencao: 'Esperar', passos: [{ acao: 'esperar', segundos: 60 }] })).erro);
  assert.ok(!(await chamar(c, 'grimorio', { operacao: 'salvar', nome: 'Vigia' })).erro);
  assert.ok(!(await chamar(c, 'parar')).erro); // deixa "Plano interrompido" sem ler
  assert.ok(!(await chamar(c, 'grimorio', { operacao: 'executar', nome: 'Vigia' })).erro);
  const ini = Date.now(), r = await chamar(c, 'aguardar', { segundos: 1 });
  assert.doesNotMatch(r.texto, /Plano interrompido/); assert.ok(Date.now() - ini >= 900, 'aguardar voltou antes da hora');
  await chamar(c, 'parar'); await c.close();
});

test('WebSocket: humano vê o agente jogar e assume o controle', async () => {
  const ws = new WebSocket(`ws://localhost:${PORTA}/ws`), msgs: any[] = []; ws.on('message', d => msgs.push(JSON.parse(String(d))));
  await new Promise(r => ws.on('open', r)); ws.send('lixo'); ws.send('{"t":"nada"}'); ws.send(JSON.stringify({ t: 'entrar', token }));
  const ate = async (f: (m: any) => boolean) => { for (let k = 0; k < 100; k++) { const m = msgs.findLast(f); if (m) return m; await new Promise(r => setTimeout(r, 50)); } throw new Error('não chegou'); };
  assert.equal((await ate(m => m.t === 'entrou')).nome, 'Teste'); assert.equal((await ate(m => m.t === 'mundo')).lado, 160);
  const c = await conectar(chave); await chamar(c, 'executar_plano', { intencao: 'Juntar madeira', passos: [{ acao: 'coletar', alvo: 'pinheiro', quantidade: 30 }] });
  assert.equal((await ate(m => m.t === 'eu' && m.plano?.origem === 'agente')).pensamento, 'Juntar madeira');
  const espera = chamar(c, 'aguardar', { segundos: 20 }); await new Promise(r => setTimeout(r, 200));
  ws.send(JSON.stringify({ t: 'dir', x: 0, y: 1 })); assert.match((await espera).texto, /Você assumiu o controle/);
  const nao = await chamar(c, 'executar_plano', { intencao: 'x', passos: [{ acao: 'ir', alvo: 'vila' }] }); assert.ok(nao.erro); assert.match(nao.texto, /humano assumiu/);
  ws.send(JSON.stringify({ t: 'dir', x: 0, y: 0 })); ws.send(JSON.stringify({ t: 'devolver' })); await ate(m => m.t === 'eu' && !m.assumido && m.plano?.situacao === 'rodando');
  assert.ok(!(await chamar(c, 'parar')).erro);
  await chamar(c, 'falar', { texto: 'Olá, vale!' }); const f = await ate(m => m.t === 'chat'); assert.equal(f.texto, 'Olá, vale!'); assert.equal(f.agente, true);
  await c.close(); ws.close();
});

test('WebSocket: andamento chega sozinho, rota só recomenda e a guarda da tela vale', async () => {
  const ws = new WebSocket(`ws://localhost:${PORTA}/ws`), msgs: any[] = []; ws.on('message', d => msgs.push(JSON.parse(String(d)))); await new Promise(r => ws.on('open', r));
  const ate = async (f: (m: any) => boolean) => { for (let k = 0; k < 160; k++) { const m = msgs.findLast(f); if (m) return m; await new Promise(r => setTimeout(r, 50)); } throw new Error('não chegou'); }, manda = (m: object) => ws.send(JSON.stringify(m));
  manda({ t: 'entrar', token }); await ate(m => m.t === 'eu'); manda({ t: 'plano', plano: { passos: [{ acao: 'cacar', alvo: 'golem', quantidade: 1 }], guarda: { acima_do_nivel: 3 } } }); assert.match((await ate(m => m.t === 'erro')).texto, /guarda deste plano/);
  manda({ t: 'plano', plano: { passos: [{ acao: 'coletar', alvo: 'pinheiro', quantidade: 30 }], guarda: {} } }); const g = (await ate(m => m.t === 'progresso' && m.p)).p; assert.equal(g.passos_total, 1); assert.match(g.falta_passo, /pelo menos/);
  const n = msgs.filter(m => m.t === 'progresso').length; await new Promise(r => setTimeout(r, 2300)); assert.ok(msgs.filter(m => m.t === 'progresso').length > n, 'atualiza sem pedir');
  manda({ t: 'rota' }); const r = await ate(m => m.t === 'rota'); assert.ok(r.objetivos.length >= 8 && r.rota.textos.length === r.rota.passos.length); assert.ok(!(await ate(m => m.t === 'eu')).contratos.some((c: any) => c.aceito), 'nada foi aceito');
  manda({ t: 'parar' }); await ate(m => m.t === 'progresso' && m.p === null); ws.close();
});

test('grupo: humano convida, agente aceita por MCP e o chat do grupo não vaza', async () => {
  const novo = async (nome: string) => { const t = (await post('/api/registrar', { nome, senha: 'senha-de-teste' })).j.token; return { t, k: (await post('/api/chave', {}, { authorization: `Bearer ${t}` })).j.chave }; };
  const outro = await novo('Parceira'), fora = await novo('Alheio');
  const abrir = async (t: string) => { const ws = new WebSocket(`ws://localhost:${PORTA}/ws`), msgs: any[] = []; ws.on('message', d => msgs.push(JSON.parse(String(d)))); await new Promise(r => ws.on('open', r)); ws.send(JSON.stringify({ t: 'entrar', token: t })); return { ws, msgs, ate: async (f: (m: any) => boolean) => { for (let k = 0; k < 100; k++) { const m = msgs.findLast(f); if (m) return m; await new Promise(r => setTimeout(r, 50)); } throw new Error('não chegou'); } }; };
  const a = await abrir(token), z = await abrir(fora.t); await a.ate(m => m.t === 'entrou');
  const c = await conectar(outro.k); await chamar(c, 'observar');
  const espera = chamar(c, 'aguardar', { segundos: 10 }); await new Promise(r => setTimeout(r, 150));
  a.ws.send(JSON.stringify({ t: 'grupo', op: 'convidar', nome: 'parceira' })); assert.match((await espera).texto, /Teste convidou você/);
  assert.match((await chamar(c, 'grupo', { operacao: 'aceitar' })).texto, /Grupo \(2\/5\).*Parceira \(você\)/);
  assert.equal((await a.ate(m => m.t === 'grupo' && m.membros.length === 2)).lider, a.msgs.find(m => m.t === 'entrou').id);
  assert.ok(!(await chamar(c, 'falar', { texto: 'segredo do grupo', canal: 'grupo' })).erro);
  assert.equal((await a.ate(m => m.t === 'chat' && m.texto === 'segredo do grupo')).grupo, true);
  await new Promise(r => setTimeout(r, 200)); assert.ok(!z.msgs.some(m => m.t === 'chat' && m.texto === 'segredo do grupo'));
  assert.ok((await chamar(c, 'grupo', { operacao: 'expulsar', nome: 'Teste' })).erro, 'só quem lidera expulsa');
  a.ws.close(); z.ws.close(); await c.close();
});

test('WebSocket: recusa páginas de outra origem', async () => {
  const ws = new WebSocket(`ws://localhost:${PORTA}/ws`, { origin: 'http://malicioso.example' });
  await assert.rejects(new Promise((ok, nao) => { ws.on('open', ok); ws.on('error', nao); }));
});

test('ponte stdio: expõe as mesmas ferramentas', async () => {
  const c = new Client({ name: 'teste-stdio', version: '1' });
  await c.connect(new StdioClientTransport({ command: process.execPath, args: ['scripts/ponte-stdio.ts'], cwd: RAIZ, env: { ...process.env as Record<string, string>, VALE_CHAVE: chave, VALE_URL: BASE + '/mcp' } }));
  assert.equal((await c.listTools()).tools.length, 12); assert.match((await chamar(c, 'observar')).texto, /Teste: vida/);
  assert.equal(((await c.callTool({ name: 'observar', arguments: {} })).structuredContent as any).nome, 'Teste', 'os dados estruturados atravessam a ponte'); await c.close();
});

test('contas: excesso de tentativas é barrado', async () => {
  let s = 0; for (let n = 0; n < 16 && s !== 429; n++) s = (await post('/api/entrar', { nome: 'Teste', senha: 'errada-errada' })).status; assert.equal(s, 429);
});
