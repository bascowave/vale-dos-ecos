import { after, before, test } from 'node:test';
import assert from 'node:assert/strict';
import { spawn, type ChildProcess } from 'node:child_process';
import { scryptSync } from 'node:crypto';
import { request } from 'node:http';
import { mkdtempSync, rmSync } from 'node:fs';
import { DatabaseSync } from 'node:sqlite';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { WebSocket } from 'ws';
import { Limitador, redeDoIp, senhaRuim } from '../src/acesso.ts';
import { Banco } from '../src/banco.ts';
import { Mundo } from '../src/mundo.ts';

// Abaixo de 32768: dali para cima o Linux empresta portas às conexões de saída, e a do teste podia já estar em uso.
const PORTA = 23_000 + (process.pid % 2000), BASE = `http://localhost:${PORTA}`, RAIZ = join(import.meta.dirname, '..'), SENHA = 'frase de teste';
let proc: ChildProcess;
const subir = (porta: number, env: Record<string, string>) => { const p = spawn(process.execPath, ['src/servidor.ts'], { cwd: RAIZ, env: { ...process.env, PORT: String(porta), BANCO: ':memory:', MORADORES: '0', URL_PUBLICA: '', LIMITE_CONTAS: '20', ...env }, stdio: ['ignore', 'pipe', 'inherit'] }); return new Promise<ChildProcess>((ok, nao) => { p.stdout!.on('data', d => { if (String(d).includes('no ar')) ok(p); }); p.on('exit', c => nao(new Error('saiu ' + c))); }); };
/** Como o navegador: Host, Origin e cookie sob controle. */
const pedir = (rota: string, corpo: unknown = {}, cab: Record<string, string> = {}, { porta = PORTA, metodo = 'POST' } = {}) => new Promise<{ status: number; j: any; cookie?: string; cab: Record<string, any> }>((ok, nao) => {
  const r = request({ host: '127.0.0.1', port: porta, path: rota, method: metodo, headers: { host: `localhost:${porta}`, 'content-type': 'application/json', ...cab } }, async res => { let s = ''; for await (const p of res) s += p; ok({ status: res.statusCode!, j: JSON.parse(s), cookie: res.headers['set-cookie']?.[0], cab: res.headers }); }); r.on('error', nao); r.end(metodo === 'GET' ? undefined : JSON.stringify(corpo));
});
const daPagina = { origin: BASE }, par = (c?: string) => c!.split(';')[0];
const ligar = async (cab: Record<string, string>) => { const ws = new WebSocket(`ws://localhost:${PORTA}/ws`, { headers: cab }), msgs: any[] = []; ws.on('message', d => msgs.push(JSON.parse(String(d)))); await new Promise((ok, nao) => { ws.on('open', ok); ws.on('error', nao); }); return { ws, ate: async (t: string) => { for (let k = 0; k < 100; k++) { const m = msgs.find(m => m.t === t); if (m) return m; await new Promise(r => setTimeout(r, 30)); } throw new Error(t + ' não chegou'); } }; };

const pastaDoServidor = mkdtempSync(join(tmpdir(), 'vale-'));
before(async () => {
  const banco = new Banco(join(pastaDoServidor, 'vale.db')), mundo = new Mundo(banco), p = mundo.entrar(banco.criarConta('Forte', SENHA)!)!; p.d.xp.combate = 500; mundo.salvarTudo(); banco.fechar();
  proc = await subir(PORTA, { HOST: '127.0.0.1', PROXY: '1', BANCO: join(pastaDoServidor, 'vale.db') });
});
after(async () => { const fim = new Promise(ok => proc.on('exit', ok)); proc.kill(); await fim; rmSync(pastaDoServidor, { recursive: true, force: true }); });
let n = 0; const ip = () => ({ 'x-forwarded-for': `203.0.113.${++n}` });

test('cookie: a página entra sem nunca receber o token, joga por ele e sair encerra todas as abas', async () => {
  const r = await pedir('/api/registrar', { nome: 'Ana', senha: SENHA, cookie: true }, { ...daPagina, ...ip() }); assert.equal(r.status, 200); assert.deepEqual(r.j, { nome: 'Ana' }); assert.match(r.cookie!, new RegExp(`^vale_${PORTA}=[\\w-]{43}; Path=/; Max-Age=2592000; HttpOnly; SameSite=Strict$`)); assert.equal(r.cab['cache-control'], 'no-store');
  const eu = { cookie: par(r.cookie) }; assert.match((await pedir('/api/chave', {}, { ...eu, ...daPagina })).j.chave, /^eco_/);
  const a = await ligar({ ...eu, origin: BASE }), b = await ligar({ ...eu, origin: BASE }); for (const x of [a, b]) { x.ws.send('{"t":"entrar"}'); assert.equal((await x.ate('entrou')).nome, 'Ana'); }
  const s = await pedir('/api/sair', {}, { ...eu, ...daPagina }); assert.match(s.cookie!, /=; Path=\/; Max-Age=0;/); await a.ate('sessao_invalida'); await b.ate('sessao_invalida'); a.ws.close(); b.ws.close(); assert.equal((await pedir('/api/chave', {}, { ...eu, ...daPagina })).status, 401);
  const v = await ligar({ origin: BASE }); v.ws.send('{"t":"entrar"}'); await v.ate('sessao_invalida'); v.ws.close();
});

test('cookie: entrar de novo troca a sessão, e o token antigo da página vira cookie uma vez só', async () => {
  const antigo = (await pedir('/api/entrar', { nome: 'ana', senha: SENHA }, ip())).j.token, bearer = { authorization: `Bearer ${antigo}` }; assert.match(antigo, /^[\w-]{43}$/, 'quem não pede cookie recebe o token, como antes');
  assert.equal((await pedir('/api/sessao', {}, bearer)).status, 400, 'só a página troca'); const t = await pedir('/api/sessao', {}, { ...bearer, ...daPagina }); assert.equal(t.status, 200); assert.equal((await pedir('/api/sessao', {}, { ...bearer, ...daPagina })).status, 401); const um = { cookie: par(t.cookie), ...daPagina };
  const dois = await pedir('/api/entrar', { nome: 'Ana', senha: SENHA, cookie: true }, { ...um, ...ip() }); assert.notEqual(par(dois.cookie), um.cookie); assert.equal((await pedir('/api/chave', {}, um)).status, 401); assert.equal((await pedir('/api/chave', {}, { ...daPagina, cookie: par(dois.cookie) })).status, 200);
});

test('ranking: o cookie mostra a própria posição a quem entrou', async () => {
  const c = par((await pedir('/api/entrar', { nome: 'Forte', senha: SENHA, cookie: true }, { ...daPagina, ...ip() })).cookie); assert.equal((await pedir('/api/ranking', 0, { cookie: c }, { metodo: 'GET' })).j.voce.nome, 'Forte'); assert.equal((await pedir('/api/ranking', 0, {}, { metodo: 'GET' })).j.voce, null);
});

test('CSRF: outra página não entra, não sai e não usa o cookie; sem origem o cookie não vale', async () => {
  const eu = { cookie: par((await pedir('/api/entrar', { nome: 'Ana', senha: SENHA, cookie: true }, { ...daPagina, ...ip() })).cookie) };
  for (const origin of ['https://malicioso.example', 'null', `http://localhost:${PORTA + 1}`, `http://localhost.malicioso.example:${PORTA}`]) for (const rota of ['/api/chave', '/api/sair', '/api/entrar']) assert.equal((await pedir(rota, { nome: 'Ana', senha: SENHA, cookie: true }, { ...eu, origin })).status, 403, origin + rota);
  assert.equal((await pedir('/api/chave', {}, eu)).status, 401); assert.equal((await pedir('/api/chave', {}, { ...eu, ...daPagina, 'content-type': 'text/plain' })).status, 415); assert.equal((await pedir('/api/chave', {}, { ...eu, ...daPagina, authorization: 'Bearer nada' })).status, 401, 'cabeçalho errado não cai para o cookie');
  assert.equal((await pedir('/api/chave', {}, { ...daPagina, cookie: `${eu.cookie}; ${eu.cookie}` })).status, 401, 'cookie repetido'); assert.equal((await pedir('/api/chave', {}, { ...eu, ...daPagina })).status, 200, 'continua dentro');
  assert.equal((await pedir('/api/entrar', { nome: 'x'.repeat(5000) }, ip())).status, 413);
});

test('força bruta: por endereço, por personagem vindo de muitos endereços, e o dono conhecido continua entrando', async () => {
  const errar = (nome: string, cab: object) => pedir('/api/entrar', { nome, senha: 'errada-errada' }, cab as any), dono = ip(); await pedir('/api/registrar', { nome: 'Vitima', senha: SENHA }, ip()); assert.equal((await pedir('/api/entrar', { nome: 'Vitima', senha: SENHA }, dono)).status, 200);
  const a = await errar('Vitima', ip()), b = await errar('Ninguem', ip()); assert.deepEqual([a.status, a.j], [b.status, b.j], 'a resposta não diz se o nome existe'); assert.equal(a.status, 401);
  const um = ip(), r: number[] = []; for (let k = 0; k < 22; k++) r.push((await errar('Outro' + k, um)).status); assert.deepEqual(r.slice(18), [401, 401, 429, 429]);
  const s = await Promise.all(Array.from({ length: 32 }, () => errar('vitima', ip()))); assert.ok(s.some(x => x.status === 429 && x.cab['retry-after'])); assert.equal((await pedir('/api/entrar', { nome: 'Vitima', senha: SENHA }, ip())).status, 429); assert.equal((await pedir('/api/entrar', { nome: 'Vitima', senha: SENHA }, dono)).status, 200);
});

test('produção: https usa cookie __Host- com Secure, http aberto é recusado', async () => {
  const porta = PORTA + 2000, p = await subir(porta, { HOST: '0.0.0.0', PROXY: '1', URL_PUBLICA: 'https://vale.example' }); try {
    const site = { host: 'vale.example', origin: 'https://vale.example', ...ip() }, r = await pedir('/api/registrar', { nome: 'Pub', senha: SENHA, cookie: true }, site, { porta }); assert.match(r.cookie!, /^__Host-vale=[\w-]{43}; Path=\/; Max-Age=2592000; HttpOnly; SameSite=Strict; Secure$/);
    assert.equal((await pedir('/api/chave', {}, { ...site, cookie: par(r.cookie) }, { porta })).status, 200); assert.equal((await pedir('/api/chave', {}, { ...site, cookie: par(r.cookie).replace('__Host-vale', `vale_${porta}`) }, { porta })).status, 401, 'o nome sem prefixo não vale em produção');
    const aberto = await pedir('/api/entrar', { nome: 'Pub', senha: SENHA, cookie: true }, { ...site, origin: 'http://vale.example' }, { porta }); assert.equal(aberto.status, 403); assert.match(aberto.j.erro, /https/); assert.equal(aberto.cookie, undefined);
  } finally { p.kill(); }
});

test('página: formulário pronto para gerenciador de senhas e sem segredo ao alcance do script', async () => {
  for (const rota of ['/', '/autorizar']) { const r = await fetch(BASE + rota), h = await r.text(); assert.match(h, /<form id="acesso" method="post"/, 'sem script, a senha não vai para o endereço'); for (const q of ['autocomplete="username"', 'autocomplete="current-password"', '<label for="nome">', '<label for="senha">', 'role="alert"']) assert.ok(h.includes(q), rota + q); assert.match(r.headers.get('content-security-policy')!, /form-action 'self'/); }
  const js = await (await fetch(BASE + '/jogo.js')).text(); assert.doesNotMatch(js, /vale\.token|J\.token/);
});

test('regras: senhas óbvias, rede do IP e janela do limitador', () => {
  for (const s of ['curta', '12345678', 'Password1', 'aaaaaaaaaa', 'Marina2026', 'marina!!']) assert.ok(senhaRuim(s, 'Marina'), s); for (const s of ['senha-de-teste', 'marina gosta de chuva', 'ção ção é bom']) assert.equal(senhaRuim(s, 'Marina'), null, s);
  assert.equal(redeDoIp('::ffff:10.0.0.7'), '10.0.0.7'); assert.equal(redeDoIp('2001:db8:1:2:3:4:5:6'), redeDoIp('2001:0DB8:1:2::9')); assert.notEqual(redeDoIp('2001:db8:1:2::1'), redeDoIp('2001:db8:1:3::1')); assert.equal(redeDoIp('2001:db8::1'), '2001:db8:0:0::/64');
  let t = 0; const l = new Limitador(1000, () => t); assert.deepEqual([l.excedeu('a', 2), l.excedeu('a', 2), l.excedeu('a', 2), l.excedeu('b', 2)], [false, false, true, false]); t = 1000; assert.equal(l.excedeu('a', 2), false); l.limpar();
});

test('migração: conta antiga entra, ganha Argon2id e a versão anterior ainda a aceita até o fim da volta', async () => {
  const pasta = mkdtempSync(join(tmpdir(), 'vale-')), arq = join(pasta, 'vale.db'); try {
    const d = new DatabaseSync(arq), sal = 'ab'.repeat(16), antigo = scryptSync(SENHA, sal, 32).toString('hex'); // como a versão anterior gravava
    d.exec('CREATE TABLE contas (id INTEGER PRIMARY KEY, nome TEXT NOT NULL UNIQUE COLLATE NOCASE, senha TEXT NOT NULL, sal TEXT NOT NULL, criado INTEGER NOT NULL)'); for (const nome of ['Velha', 'Parada']) d.prepare('INSERT INTO contas (nome, senha, sal, criado) VALUES (?, ?, ?, 1)').run(nome, antigo, sal); d.close();
    const linha = (b: Banco, nome: string) => (b as any).db.prepare('SELECT * FROM contas WHERE nome = ?').get(nome), versaoAnterior = (l: any) => scryptSync(SENHA, l.sal, 32).toString('hex') === l.senha;
    let b = new Banco(arq); assert.equal(b.senhasAntigas(), 2); const token = b.criarSessao(1); assert.equal(await b.conferirSenha('Velha', 'errada-errada'), null); assert.equal(linha(b, 'Velha').argon, null, 'senha errada não migra');
    assert.deepEqual(await Promise.all([b.conferirSenha('velha', SENHA), b.conferirSenha('Velha', SENHA)]), [1, 1]); assert.match(linha(b, 'Velha').argon, /^\$argon2id\$/); assert.ok(versaoAnterior(linha(b, 'Velha'))); assert.equal(b.contaDaSessao(token), 1, 'ninguém é desconectado'); await b.cadastrar('Nova', SENHA); assert.ok(versaoAnterior(linha(b, 'Nova'))); b.fechar();
    b = new Banco(arq, { manterScrypt: false }); for (const nome of ['Velha', 'Nova']) { assert.ok(!versaoAnterior(linha(b, nome))); assert.match(linha(b, nome).senha, /^[0-9a-f]{64}$/); assert.ok(await b.conferirSenha(nome, SENHA)); } assert.ok(versaoAnterior(linha(b, 'Parada')), 'quem não migrou fica intacto');
    assert.equal(await b.conferirSenha('Parada', SENHA), 2); assert.equal(linha(b, 'Parada').sal, ''); assert.equal(await b.conferirSenha('Parada', SENHA), 2); assert.equal(b.senhasAntigas(), 0); b.fechar();
  } finally { rmSync(pasta, { recursive: true, force: true }); }
});
