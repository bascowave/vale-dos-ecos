import { test } from 'node:test';
import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { Client, StreamableHTTPClientTransport } from '@modelcontextprotocol/client';
import { WebSocket } from 'ws';
import { Banco } from '../src/banco.ts';
import { semanaDe } from '../src/eco.ts';
import { Mundo } from '../src/mundo.ts';

// Abaixo de 32768, como nos outros: dali para cima o Linux empresta portas às conexões de saída.
const PORTA = 27_000 + (process.pid % 2000), BASE = `http://localhost:${PORTA}`, RAIZ = join(import.meta.dirname, '..');
async function subir(arq: string, CONQUISTAS: string, EVENTOS = '0') {
  const proc = spawn(process.execPath, ['src/servidor.ts'], { cwd: RAIZ, env: { ...process.env, PORT: String(PORTA), HOST: '127.0.0.1', BANCO: arq, MORADORES: '2', CONQUISTAS, EVENTOS }, stdio: ['ignore', 'pipe', 'pipe'] }); let erros = ''; proc.stderr.on('data', d => { erros += d; });
  await new Promise<void>((ok, nao) => { proc.stdout.on('data', d => { if (String(d).includes('no ar')) ok(); }); proc.on('exit', c => nao(new Error(`saiu ${c}: ${erros}`))); });
  return { erros: () => erros, derrubar: () => new Promise<void>(ok => { proc.removeAllListeners('exit'); proc.on('exit', () => ok()); proc.kill('SIGKILL'); }) };
}
async function tela(token: string) {
  const ws = new WebSocket(`ws://localhost:${PORTA}/ws`), msgs: any[] = []; ws.on('message', d => msgs.push(JSON.parse(String(d)))); await new Promise(ok => ws.on('open', ok));
  const ate = async (f: (m: any) => boolean, seg = 10) => { for (let k = 0; k < seg * 20; k++) { const m = msgs.findLast(f); if (m) return m; await new Promise(ok => setTimeout(ok, 50)); } throw new Error('não chegou'); };
  const pedir = async (m: object) => { msgs.length = 0; ws.send(JSON.stringify(m)); return ate(x => x.t === 'conquistas' || x.t === 'erro'); };
  ws.send(JSON.stringify({ t: 'entrar', token })); await ate(m => m.t === 'eu'); return { ws, msgs, ate, pedir, mundo: await ate(m => m.t === 'mundo') };
}
const mcp = async (chave: string) => { const c = new Client({ name: 'teste', version: '1' }); await c.connect(new StreamableHTTPClientTransport(new URL(BASE + '/mcp'), { requestInit: { headers: { authorization: `Bearer ${chave}` } } })); return c; };
const chamar = async (c: Client, args: object = {}) => { const r = await c.callTool({ name: 'conquistas', arguments: args as Record<string, unknown> }); return { erro: !!r.isError, texto: (r.content as { text: string }[])[0].text }; };
const get = async (rota: string, cab: Record<string, string> = {}) => { const r = await fetch(BASE + rota, { headers: cab }); return { status: r.status, j: await r.json() as any }; };

test('servidor real: conquista jogando, aviso, painel, ranking, MCP, queda e volta da chave', { timeout: 120_000 }, async () => {
  const dir = mkdtempSync(join(tmpdir(), 'vale-cq-')), arq = join(dir, 'vale.db'); let s: Awaited<ReturnType<typeof subir>> | null = null;
  try {
    const banco = new Banco(arq), w = new Mundo(banco, { conquistas: 'contar' }), ana = w.entrar(banco.criarConta('Ana', 'senha-de-teste')!)!, bia = w.entrar(banco.criarConta('Bia', 'senha-de-teste')!)!;
    for (const p of [ana, bia]) w.conectar(p); w.tick(w.agora + 50); ana.d.feitos!.n['coleta:pinheiro'] = [2999, 0, 0, 0]; const r = [...w.recursos.values()].filter(q => q.tipo === 'pinheiro').find(q => w.mapa.livre(q.x + 1, q.y))!; ana.d.x = r.x + 1; ana.d.y = r.y; w.salvarTudo();
    const token = banco.criarSessao(ana.d.id), chave = banco.gerarChave(ana.d.id); banco.fechar();

    s = await subir(arq, '0'); assert.equal((await get('/api/conquistas')).status, 404); assert.equal((await get('/api/conquistas/ranking')).status, 404);
    let c = await mcp(chave); assert.equal((await c.listTools()).tools.length, 12); await c.close(); let t = await tela(token); assert.equal(t.mundo.conquistas, false); t.ws.close(); await s.derrubar();

    s = await subir(arq, '1'); t = await tela(token); assert.equal(t.mundo.conquistas, true); t.ws.send(JSON.stringify({ t: 'plano', plano: { passos: [{ acao: 'coletar', alvo: 'pinheiro', quantidade: 3 }], repetir: 1 } }));
    const aviso = await t.ate(m => m.t === 'evento' && m.tipo === 'conquista', 60); assert.match(aviso.texto, /Conquista comum: Cheiro de resina/);
    const meu = await t.pedir({ t: 'conquistas' }); assert.equal(meu.total, 1); assert.equal(meu.disponiveis, 170); assert.equal(meu.novas, 1); assert.equal(Object.keys(meu.itens).length, 170); assert.deepEqual([meu.itens.coleta_pinheiro_1.tem.modo, meu.itens.coleta_pinheiro_1.tem.nova], ['h', true]);
    assert.equal((await t.pedir({ t: 'conquistas', vistas: true })).novas, 0); assert.deepEqual((await t.pedir({ t: 'conquistas', destaque: ['coleta_pinheiro_1'] })).destaque, ['coleta_pinheiro_1']); assert.equal((await t.pedir({ t: 'conquistas', destaque: ['chefe_soberano_1'] })).destaque.length, 1, 'não destaca o que não tem'); assert.equal((await t.pedir({ t: 'conquistas', destaque: ['a', 'b', 'c', 'd'] })).t, 'erro');

    const cat = (await get('/api/conquistas')).j; assert.equal(cat.total, 170); assert.equal(cat.conquistas.length, 170); assert.ok(!cat.conquistas.some((q: any) => ['eventos', 'masmorras'].includes(q.familia)));
    const rk = (await get('/api/conquistas/ranking?ordem=pontos&modo=h&familia=coleta&raridade=comum', { authorization: `Bearer ${token}` })).j; assert.deepEqual(rk.linhas, [{ pos: 1, nome: 'Ana', total: 1, pontos: 10, epicas: 0, raras: 0, comuns: 1 }]); assert.equal(rk.voce.nome, 'Ana'); assert.equal((await get('/api/conquistas/ranking')).j.voce, null);
    for (const q of ['ordem=ouro', 'modo=m', 'modo=toString', 'familia=x', 'raridade=constructor']) assert.equal((await get('/api/conquistas/ranking?' + q)).status, 400, q); assert.equal((await fetch(BASE + '/api/conquistas', { method: 'POST' })).status, 405);
    assert.equal((await get('/api/ranking')).status, 200, 'o ranking antigo continua'); assert.equal((await fetch(BASE + '/conquistas.js')).status, 200);

    c = await mcp(chave); const nomes = (await c.listTools()).tools; assert.equal(nomes.length, 13); assert.equal(nomes.find(q => q.name === 'conquistas')!.annotations!.readOnlyHint, true);
    assert.match((await chamar(c)).texto, /1 de 170 conquistas e 10 pontos/); assert.match((await chamar(c, { operacao: 'obtidas' })).texto, /\[Comum\] Cheiro de resina: obtida, modo Manual/); assert.match((await chamar(c, { operacao: 'todas', raridade: 'epica', pagina: 4 })).texto, /Página 4 de 4/); assert.match((await chamar(c, { operacao: 'ranking' })).texto, /1\. Ana: 1 conquistas/); assert.ok((await chamar(c, { operacao: 'dar' })).erro); await c.close();
    t.ws.close(); await s.derrubar(); // morte bruta, sem salvar na saída

    s = await subir(arq, '1'); t = await tela(token); const depois = await t.pedir({ t: 'conquistas' }); assert.equal(depois.total, 1); assert.equal(depois.novas, 0); await new Promise(ok => setTimeout(ok, 500)); assert.ok(!t.msgs.some(m => m.t === 'evento' && m.tipo === 'conquista'), 'não avisa de novo'); t.ws.close(); assert.equal(s.erros(), ''); await s.derrubar();
    s = await subir(arq, '0'); t = await tela(token); assert.equal(t.mundo.conquistas, false); t.ws.close(); await s.derrubar(); s = null;
    const b = new Banco(arq); assert.equal((b.db.prepare('SELECT COUNT(*) n FROM conquistas').get() as { n: number }).n, 1); assert.equal((b.db.prepare('PRAGMA integrity_check').get() as { integrity_check: string }).integrity_check, 'ok'); b.fechar();
  } finally { await s?.derrubar(); rmSync(dir, { recursive: true, force: true }); }
});
test('servidor real: login por cookie, eventos e conquistas juntos; depois, só um de cada', { timeout: 120_000 }, async () => {
  const dir = mkdtempSync(join(tmpdir(), 'vale-cq-')), arq = join(dir, 'vale.db'); let s: Awaited<ReturnType<typeof subir>> | null = null;
  try {
    const banco = new Banco(arq), t0 = Date.now(), conta = banco.criarConta('Ana', 'senha-de-teste')!, w = new Mundo(banco); w.entrar(conta); w.salvarTudo(); const chave = banco.gerarChave(conta);
    banco.gravarOcorrencia({ id: 'lobo_alfa:1', modelo: 'lobo_alfa', categoria: 'minichefe', inicio: t0 - 1000, fim: t0, estado: 'concluida', fase: 3, semana: semanaDe(t0), salvo: t0, dados: '{}' }); banco.registrarParticipacao({ ocorrencia: 'lobo_alfa:1', conta, nivel: 12, contribuicao: 1, desempenho: 1, modo: 'misto', modos: '{"h":0.5,"r":0.5,"a":0}', mortes: 0, elegivel: 1, pontos: 24 }); banco.fechar();

    s = await subir(arq, '1', '1'); const r = await fetch(BASE + '/api/entrar', { method: 'POST', headers: { 'content-type': 'application/json', origin: BASE }, body: JSON.stringify({ nome: 'Ana', senha: 'senha-de-teste', cookie: true }) }); assert.equal(r.status, 200); assert.ok(!('token' in (await r.json() as object)), 'a página não recebe o token'); const cookie = r.headers.get('set-cookie')!; assert.match(cookie, /HttpOnly/i); const cab = { cookie: cookie.split(';')[0], origin: BASE };
    const ws = new WebSocket(`ws://localhost:${PORTA}/ws`, { headers: cab }), msgs: any[] = []; ws.on('message', d => msgs.push(JSON.parse(String(d)))); await new Promise(ok => ws.on('open', ok)); const ate = async (f: (m: any) => boolean) => { for (let k = 0; k < 200; k++) { const m = msgs.find(f); if (m) return m; await new Promise(ok => setTimeout(ok, 50)); } throw new Error('não chegou'); };
    ws.send(JSON.stringify({ t: 'entrar' })); const mundo = await ate(m => m.t === 'mundo'); assert.equal(mundo.conquistas, true); assert.ok(mundo.eventos.modelos.lobo_alfa); await ate(m => m.t === 'ocorrencias'); await ate(m => m.t === 'evento' && m.tipo === 'conquista');
    ws.send(JSON.stringify({ t: 'conquistas' })); const meu = await ate(m => m.t === 'conquistas'); assert.equal(meu.disponiveis, 176); assert.equal(meu.itens.evento_lobo_alfa_1.tem.modo, 'x'); const rk = (await get('/api/conquistas/ranking', cab)).j; assert.equal(rk.voce.nome, 'Ana'); assert.equal((await get('/api/conquistas/ranking')).j.voce, null); assert.equal((await get('/api/eventos/ranking', cab)).j.voce.pontos, 24); ws.close();
    let c = await mcp(chave), nomes = (await c.listTools()).tools.map(q => q.name); assert.equal(nomes.length, 14); assert.ok(nomes.includes('eventos') && nomes.includes('conquistas')); assert.match((await chamar(c, { operacao: 'obtidas' })).texto, /Quem uiva por último: obtida, modo Misto/); await c.close(); assert.equal(s.erros(), ''); await s.derrubar();

    s = await subir(arq, '1', '0'); c = await mcp(chave); nomes = (await c.listTools()).tools.map(q => q.name); assert.equal(nomes.length, 13); assert.ok(!nomes.includes('eventos')); assert.match((await chamar(c, { operacao: 'obtidas' })).texto, /Quem uiva por último/); await c.close(); assert.equal((await get('/api/conquistas')).j.total, 170); await s.derrubar();
    s = await subir(arq, '0', '0'); c = await mcp(chave); assert.equal((await c.listTools()).tools.length, 12); await c.close(); assert.equal((await fetch(BASE + '/api/entrar', { method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ nome: 'Ana', senha: 'senha-de-teste' }) })).status, 200); await s.derrubar(); s = null;
    const b = new Banco(arq); assert.equal((b.db.prepare('SELECT COUNT(*) n FROM conquistas').get() as { n: number }).n, 1); assert.equal((b.db.prepare('PRAGMA integrity_check').get() as { integrity_check: string }).integrity_check, 'ok'); b.fechar();
  } finally { await s?.derrubar(); rmSync(dir, { recursive: true, force: true }); }
});
test('servidor real: valor desconhecido em CONQUISTAS impede de subir, com o motivo', async () => { await assert.rejects(subir(':memory:', 'talvez'), /CONQUISTAS precisa ser/); });
