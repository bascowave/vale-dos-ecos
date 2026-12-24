import { after, before, test } from 'node:test';
import assert from 'node:assert/strict';
import { createHash, randomBytes } from 'node:crypto';
import { spawn, type ChildProcess } from 'node:child_process';
import { join } from 'node:path';
import { Client, StreamableHTTPClientTransport } from '@modelcontextprotocol/client';
import { Banco } from '../src/banco.ts';
import { OAuth, lerUrlPublica } from '../src/oauth.ts';

const PORTA = 41_000 + (process.pid % 2000), BASE = `http://localhost:${PORTA}`, RAIZ = join(import.meta.dirname, '..'), VOLTA = 'https://chatgpt.com/connector_platform_oauth_redirect';
let proc: ChildProcess; const contas: Record<string, string> = {};
const post = async (rota: string, corpo: unknown = {}, cab: Record<string, string> = {}) => { const r = await fetch(BASE + rota, { method: 'POST', headers: { 'content-type': 'application/json', ...cab }, body: JSON.stringify(corpo) }); return { status: r.status, j: await r.json() as Record<string, any> }; };
const form = async (rota: string, campos: Record<string, string>) => { const r = await fetch(BASE + rota, { method: 'POST', body: new URLSearchParams(campos) }); return { status: r.status, cache: r.headers.get('cache-control'), j: await r.json() as Record<string, any> }; };
const como = (nome: string) => ({ authorization: `Bearer ${contas[nome]}` });
const pkce = () => { const prova = randomBytes(32).toString('base64url'); return { prova, desafio: createHash('sha256').update(prova).digest('base64url') }; };
const registrar = async (redirect = VOLTA) => (await post('/oauth/registrar', { client_name: 'ChatGPT', redirect_uris: [redirect] })).j.client_id as string;
const pedir = async (campos: Record<string, string>) => (await fetch(`${BASE}/oauth/autorizar?${new URLSearchParams(campos)}`, { redirect: 'manual' }));
const base = (cliente: string, desafio: string, mais: object = {}) => ({ response_type: 'code', client_id: cliente, redirect_uri: VOLTA, code_challenge: desafio, code_challenge_method: 'S256', scope: 'vale:ler vale:jogar', state: 'xyz', resource: BASE + '/mcp', ...mais });
const pedidoDe = (r: Response) => new URL(r.headers.get('location')!, BASE).searchParams.get('pedido')!;
/** Do pedido ao código, com a pessoa permitindo. */
const codigo = async (nome: string, cliente: string, desafio: string, mais: object = {}, escopos?: string[]) => { const id = pedidoDe(await pedir(base(cliente, desafio, mais))), r = await post('/api/oauth/consentir', { pedido: id, sim: true, escopos }, como(nome)); return new URL(r.j.ir); };
const entrar = async (nome: string, cliente: string, mais: object = {}, escopos?: string[]) => { const { prova, desafio } = pkce(), u = await codigo(nome, cliente, desafio, mais, escopos); return (await form('/oauth/token', { grant_type: 'authorization_code', client_id: cliente, code: u.searchParams.get('code')!, redirect_uri: VOLTA, code_verifier: prova, resource: BASE + '/mcp' })).j; };
const conectar = async (k: string) => { const c = new Client({ name: 'teste', version: '1' }); await c.connect(new StreamableHTTPClientTransport(new URL(BASE + '/mcp'), { requestInit: { headers: { authorization: `Bearer ${k}` } } })); return c; };

before(async () => {
  proc = spawn(process.execPath, ['src/servidor.ts'], { cwd: RAIZ, env: { ...process.env, PORT: String(PORTA), HOST: '127.0.0.1', BANCO: ':memory:', MORADORES: '0', URL_PUBLICA: '', OAUTH_HOSTS: '' }, stdio: ['ignore', 'pipe', 'inherit'] });
  await new Promise<void>((ok, nao) => { proc.stdout!.on('data', d => { if (String(d).includes('no ar')) ok(); }); proc.on('exit', c => nao(new Error('saiu ' + c))); });
  for (const nome of ['Ana', 'Beto']) contas[nome] = (await post('/api/registrar', { nome, senha: 'senha-de-teste' })).j.token;
});
after(() => { proc.kill(); });

test('oauth: o cliente acha sozinho por onde entrar', async () => {
  const r = await fetch(BASE + '/mcp', { method: 'POST', headers: { 'content-type': 'application/json' }, body: '{}' }); assert.equal(r.status, 401);
  const onde = /resource_metadata="([^"]+)"/.exec(r.headers.get('www-authenticate')!)![1], rec = await (await fetch(onde)).json() as any; assert.equal(rec.resource, BASE + '/mcp'); assert.deepEqual(rec.scopes_supported, ['vale:ler', 'vale:jogar']);
  const as = await (await fetch(rec.authorization_servers[0] + '/.well-known/oauth-authorization-server')).json() as any; assert.equal(as.issuer, rec.authorization_servers[0]); assert.deepEqual(as.code_challenge_methods_supported, ['S256']); assert.ok(as.authorization_response_iss_parameter_supported && as.registration_endpoint);
});

test('oauth: o cliente MCP oficial registra, autoriza e joga', async () => {
  let info: any, tokens: any, prova = '', destino!: URL; const volta = 'http://127.0.0.1:9/volta';
  const provedor = { redirectUrl: volta, clientMetadata: { client_name: 'Cliente oficial', redirect_uris: [volta], scope: 'vale:ler vale:jogar' }, clientInformation: () => info, saveClientInformation: (i: any) => { info = i; }, tokens: () => tokens, saveTokens: (t: any) => { tokens = t; }, redirectToAuthorization: (u: URL) => { destino = u; }, saveCodeVerifier: (v: string) => { prova = v; }, codeVerifier: () => prova } as any;
  const t = new StreamableHTTPClientTransport(new URL(BASE + '/mcp'), { authProvider: provedor }); await assert.rejects(new Client({ name: 'x', version: '1' }).connect(t)); assert.equal(destino.searchParams.get('resource'), BASE + '/mcp');
  const r = await post('/api/oauth/consentir', { pedido: pedidoDe(await fetch(destino, { redirect: 'manual' })), sim: true }, como('Ana')), u = new URL(r.j.ir); assert.equal(u.origin + u.pathname, volta); assert.equal(u.searchParams.get('iss'), BASE);
  await t.finishAuth(u.searchParams); assert.match(tokens.access_token, /^vat_/);
  const c = new Client({ name: 'x', version: '1' }); await c.connect(new StreamableHTTPClientTransport(new URL(BASE + '/mcp'), { authProvider: provedor }));
  assert.equal(((await c.callTool({ name: 'observar', arguments: {} })).structuredContent as any).nome, 'Ana'); assert.ok(!(await c.callTool({ name: 'parar', arguments: {} })).isError); await c.close();
});

test('oauth: cada conta só alcança o próprio personagem', async () => {
  const cliente = await registrar(), [a, b] = [await entrar('Ana', cliente), await entrar('Beto', cliente)];
  for (const [t, nome] of [[a, 'Ana'], [b, 'Beto']] as const) { const c = await conectar(t.access_token); assert.equal(((await c.callTool({ name: 'observar', arguments: {} })).structuredContent as any).nome, nome); await c.close(); }
  const lista = async (n: string) => (await post('/api/oauth/conectados', {}, como(n))).j.aplicativos as { id: number }[], daAna = await lista('Ana'), doBeto = await lista('Beto'); assert.ok(!daAna.some(x => doBeto.some(y => y.id === x.id)));
  assert.equal((await post('/api/oauth/desconectar', { id: daAna[0].id }, como('Beto'))).status, 404, 'não derruba o acesso de outra conta'); await (await conectar(a.access_token)).close();
  assert.equal((await post('/api/oauth/desconectar', { id: daAna[0].id }, como('Ana'))).status, 200); await assert.rejects(conectar(a.access_token)); await (await conectar(b.access_token)).close();
  assert.equal((await form('/oauth/token', { grant_type: 'refresh_token', client_id: cliente, refresh_token: a.refresh_token })).j.error, 'invalid_grant');
});

test('oauth: só leitura vê, mas não joga; a resposta diz qual permissão falta', async () => {
  const t = await entrar('Beto', await registrar(), {}, ['vale:ler']); assert.equal(t.scope, 'vale:ler', 'a pessoa pode conceder menos'); const c = await conectar(t.access_token);
  assert.ok(!(await c.callTool({ name: 'objetivos', arguments: {} })).isError);
  for (const [name, args] of [['parar', {}], ['falar', { texto: 'oi' }], ['executar_plano', { intencao: 'x', passos: [{ acao: 'esperar' }] }], ['contratos', { operacao: 'aceitar', contrato: 1 }], ['mercado', { operacao: 'cancelar', oferta: 1 }], ['grupo', { operacao: 'sair' }], ['grimorio', { operacao: 'apagar', nome: 'x' }]] as const) {
    const r = await c.callTool({ name, arguments: args as any }); assert.ok(r.isError, name); if (name !== 'grimorio') assert.match((r._meta as any)['mcp/www_authenticate'][0], /insufficient_scope/, name);
  }
  await c.close();
});

test('oauth: código vale uma vez, só com a prova certa; repetir derruba o acesso', async () => {
  const cliente = await registrar(), { prova, desafio } = pkce(), code = (await codigo('Ana', cliente, desafio)).searchParams.get('code')!, troca = { grant_type: 'authorization_code', client_id: cliente, code, redirect_uri: VOLTA, code_verifier: prova };
  assert.equal((await form('/oauth/token', { ...troca, client_id: await registrar() })).j.error, 'invalid_grant'); assert.equal((await form('/oauth/token', { ...troca, resource: 'https://outro.example/mcp' })).j.error, 'invalid_target'); assert.equal((await form('/oauth/token', { ...troca, redirect_uri: VOLTA + '/x' })).j.error, 'invalid_grant');
  const ok = await form('/oauth/token', troca); assert.equal(ok.status, 200); assert.equal(ok.cache, 'no-store'); await (await conectar(ok.j.access_token)).close();
  assert.equal((await form('/oauth/token', troca)).j.error, 'invalid_grant'); await assert.rejects(conectar(ok.j.access_token));
  const p = pkce(), outro = (await codigo('Ana', cliente, p.desafio)).searchParams.get('code')!; assert.equal((await form('/oauth/token', { ...troca, code: outro, code_verifier: pkce().prova })).j.error, 'invalid_grant');
  assert.equal((await form('/oauth/token', { ...troca, code: outro, code_verifier: p.prova })).status, 400, 'errar a prova queima o código');
});

test('oauth: renovar troca os dois tokens e o reuso revoga a ligação inteira', async () => {
  const cliente = await registrar(), a = await entrar('Ana', cliente), renovar = (t: string) => form('/oauth/token', { grant_type: 'refresh_token', client_id: cliente, refresh_token: t }), b = (await renovar(a.refresh_token)).j;
  assert.notEqual(b.refresh_token, a.refresh_token); await (await conectar(b.access_token)).close(); assert.equal((await renovar(a.refresh_token)).j.error, 'invalid_grant'); await assert.rejects(conectar(b.access_token)); assert.equal((await renovar(b.refresh_token)).status, 400);
  const c = await entrar('Ana', cliente); assert.equal((await form('/oauth/revogar', { token: c.access_token, client_id: 'outro' })).status, 200); await (await conectar(c.access_token)).close(); await form('/oauth/revogar', { token: c.refresh_token, client_id: cliente }); await assert.rejects(conectar(c.access_token));
  await assert.rejects(conectar(c.refresh_token), 'renovação não serve de acesso');
});

test('oauth: destino estranho não entra no registro nem recebe resposta', async () => {
  for (const u of ['https://malicioso.example/x', 'http://chatgpt.com/connector_platform_oauth_redirect', 'https://chatgpt.com/', 'https://chatgpt.com@malicioso.example/x', 'https://chatgpt.com.malicioso.example/connector/oauth/a', 'javascript:alert(1)', VOLTA + '#x', 'https://chatgpt.com:8443/connector_platform_oauth_redirect']) assert.equal((await post('/oauth/registrar', { redirect_uris: [u] })).status, 400, u);
  const cliente = await registrar(), { desafio } = pkce(); for (const mais of [{ redirect_uri: 'https://malicioso.example/x' }, { redirect_uri: 'https://chatgpt.com/connector/oauth/abc' }, { client_id: 'nada' }]) { const r = await pedir(base(cliente, desafio, mais)); assert.ok(r.status >= 400, JSON.stringify(mais)); assert.equal(r.headers.get('location'), null); }
  for (const [mais, erro] of [[{ code_challenge_method: 'plain' }, 'invalid_request'], [{ code_challenge: '' }, 'invalid_request'], [{ response_type: 'token' }, 'unsupported_response_type'], [{ resource: 'https://outro.example/mcp' }, 'invalid_target'], [{ scope: 'admin' }, 'invalid_scope']] as const) { const u = new URL((await pedir(base(cliente, desafio, mais))).headers.get('location')!); assert.equal(u.origin + u.pathname, VOLTA); assert.equal(u.searchParams.get('error'), erro); assert.equal(u.searchParams.get('state'), 'xyz'); assert.equal(u.searchParams.get('iss'), BASE); }
});

test('oauth: o consentimento exige a sessão, a página do jogo e vale uma vez', async () => {
  const cliente = await registrar(), id = pedidoDe(await pedir(base(cliente, pkce().desafio))); assert.equal((await post('/api/oauth/consentir', { pedido: id, sim: true })).status, 401);
  assert.equal((await post('/api/oauth/consentir', { pedido: id, sim: true }, { ...como('Ana'), origin: 'https://malicioso.example' })).status, 403); assert.equal((await fetch(BASE + '/api/oauth/consentir', { method: 'POST', headers: como('Ana'), body: '{}' })).status, 415);
  const v = await post('/api/oauth/pedido', { pedido: id }, como('Ana')); assert.equal(v.j.destino, 'chatgpt.com'); assert.equal(v.j.personagem, 'Ana');
  const u = new URL((await post('/api/oauth/consentir', { pedido: id, sim: false }, { ...como('Ana'), origin: BASE })).j.ir); assert.equal(u.searchParams.get('error'), 'access_denied'); assert.equal(u.searchParams.get('code'), null); assert.equal(u.searchParams.get('iss'), BASE);
  assert.equal((await post('/api/oauth/consentir', { pedido: id, sim: true }, como('Ana'))).status, 410);
  const pagina = await fetch(BASE + '/autorizar?pedido=x'); assert.equal(pagina.status, 200); assert.match(pagina.headers.get('content-security-policy')!, /frame-ancestors 'none'/);
});

test('oauth: a chave do painel continua valendo, e uma não derruba a outra', async () => {
  const chave = (await post('/api/chave', {}, como('Beto'))).j.chave, t = await entrar('Beto', await registrar()); const c = await conectar(chave); assert.ok(!(await c.callTool({ name: 'parar', arguments: {} })).isError); await c.close();
  assert.equal((await post('/api/chave/revogar', {}, como('Beto'))).status, 200); await assert.rejects(conectar(chave)); await (await conectar(t.access_token)).close();
});

test('oauth: prazos vencem, tokens ficam só como hash e a faxina limpa', () => {
  const banco = new Banco(':memory:'), conta = banco.criarConta('Ciro', 'senha-de-teste')!; let agora = 1_800_000_000_000; const o = new OAuth(banco, 'https://vale.example', { agora: () => agora });
  const cliente = o.registrar({ redirect_uris: [VOLTA] }).client_id, { prova, desafio } = pkce(), ida = () => new URL(o.consentir(conta, o.autorizar(new URLSearchParams({ response_type: 'code', client_id: cliente, redirect_uri: VOLTA, code_challenge: desafio, code_challenge_method: 'S256', scope: 'vale:jogar' })).split('=')[1], true)!).searchParams.get('code')!;
  const troca = (code: string) => o.trocar(new URLSearchParams({ grant_type: 'authorization_code', client_id: cliente, code, redirect_uri: VOLTA, code_verifier: prova })), velho = ida(); agora += 61_000; assert.throws(() => troca(velho), /vencido/);
  const t = troca(ida()); assert.equal(o.acesso(t.access_token)!.conta, conta); assert.equal(new OAuth(banco, 'https://outro.example').acesso(t.access_token), null, 'token de outro servidor não vale'); assert.ok(!JSON.stringify((banco as any).db.prepare('SELECT * FROM oauth_tokens').all()).includes(t.access_token));
  agora += 3_600_001; assert.equal(o.acesso(t.access_token), null); const menos = o.trocar(new URLSearchParams({ grant_type: 'refresh_token', client_id: cliente, refresh_token: t.refresh_token, scope: 'vale:ler' })); assert.equal(menos.scope, 'vale:ler');
  agora += 31 * 86_400_000; assert.throws(() => o.trocar(new URLSearchParams({ grant_type: 'refresh_token', client_id: cliente, refresh_token: menos.refresh_token })), /vencido/); o.limpar(); assert.deepEqual(o.conectados(conta), []);
  for (const ruim of ['http://vale.example', 'https://vale.example/jogo', 'ftp://x']) assert.throws(() => lerUrlPublica(ruim)); assert.equal(lerUrlPublica('https://vale.example/'), 'https://vale.example');
});
