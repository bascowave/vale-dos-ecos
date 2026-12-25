// Ponto de entrada: HTTP (página, contas), WebSocket, MCP e o laço do jogo.
import { createServer, type IncomingMessage, type ServerResponse } from 'node:http';
import { readFile } from 'node:fs/promises';
import { createHash } from 'node:crypto';
import { mkdirSync, readFileSync } from 'node:fs';
import { dirname, extname, join, resolve } from 'node:path';
import { localhostHostValidation } from '@modelcontextprotocol/node';
import { Cookies, Limitador, ipDe, senhaRuim } from './acesso.ts';
import { esquemaAparencia } from './aparencia.ts';
import { Banco, DIAS_SESSAO } from './banco.ts';
import { Ocupado } from './cripto.ts';
import { FAMILIAS, MODOS_CONQUISTA, RARIDADES, type FiltroRanking } from './conquistas.ts';
import { lerFase } from './feitos.ts';
import { Medidor } from './medidor.ts';
import { Mundo, TICK } from './mundo.ts';
import { Rede } from './rede.ts';
import { criarMcp } from './mcp.ts';
import { OAuth, lerUrlPublica } from './oauth.ts';
import { Moradores } from './moradores.ts';
import { CRIATURAS, ITENS } from './conteudo.ts';
import { LISTAS, MODOS, classificar, type Concorrente, type Modo } from './ranking.ts';
import { FAIXAS, MODOS_ECO, type Faixa, type ModoEco } from './eco.ts';
import { CRIATURAS_EVENTO } from './ocorrencias.ts';
import { dadosDaWiki } from './wiki.ts';

const PORTA = Number(process.env.PORT ?? 3737), HOST = process.env.HOST ?? '127.0.0.1';
const RAIZ = resolve(import.meta.dirname, '..');
const ARQUIVO = process.env.BANCO ?? join(RAIZ, 'dados', 'vale.db');
const QTD_MORADORES = Number(process.env.MORADORES ?? 10);
const LIMITE_CONTAS = Number(process.env.LIMITE_CONTAS ?? 20);   // tentativas de login/cadastro por IP a cada 10 min
const LIMITE_NOME = 30;                                          // senhas erradas por personagem a cada 10 min, somando todos os IPs
const ATRAS_DE_PROXY = process.env.PROXY === '1';                // confia em X-Forwarded-For
// A AGPL exige oferecer o código a quem joga pela rede: quem modificar o jogo aponta para o próprio repositório.
const CODIGO_FONTE = new URL(process.env.CODIGO_FONTE || 'https://github.com/bascowave/vale-dos-ecos').href;
if (!/^https?:/.test(CODIGO_FONTE)) throw new Error('CODIGO_FONTE precisa ser um endereço http ou https.');
const local = HOST === '127.0.0.1' || HOST === 'localhost' || HOST === '::1';
// Endereço que os aplicativos usam para entrar por OAuth. Sem ele, num servidor público, o OAuth fica desligado e só a chave do painel Eco vale.
const URL_PUBLICA = process.env.URL_PUBLICA ? lerUrlPublica(process.env.URL_PUBLICA) : local ? `http://localhost:${PORTA}` : null;

const HTTP_NA_REDE = process.env.HTTP_NA_REDE === '1';           // só para rede de teste: aceita entrar por http fora desta máquina
const SENHA_SCRYPT = process.env.SENHA_SCRYPT || 'manter';       // 'apagar' aposenta os hashes antigos e encerra a volta à versão anterior
if (!['manter', 'apagar'].includes(SENHA_SCRYPT)) throw new Error("SENHA_SCRYPT é 'manter' ou 'apagar'.");
const cookies = new Cookies(PORTA, HTTP_NA_REDE);

if (ARQUIVO !== ':memory:') mkdirSync(dirname(ARQUIVO), { recursive: true });
const banco = new Banco(ARQUIVO, { manterScrypt: SENHA_SCRYPT === 'manter' });
// Eventos desligados: nada de novo começa; prêmios já ganhos continuam sendo entregues. Conquistas: 0 desligadas; contar, só os contadores, em silêncio; 1 no ar.
const mundo = new Mundo(banco, { eventos: process.env.EVENTOS === '1', conquistas: lerFase(process.env.CONQUISTAS) });
const moradores = new Moradores(mundo, banco, QTD_MORADORES);
const dispensar = (conta: number) => { const p = mundo.jogadores.get(conta); if (p) mundo.dispensarAgente(p); };
const oauth = URL_PUBLICA ? new OAuth(banco, URL_PUBLICA, { hosts: (process.env.OAUTH_HOSTS ?? '').split(','), aoSair: dispensar, excedeu: (req, que, limite) => excedeu(req, que, limite) }) : null;
const mcp = criarMcp(mundo, banco, oauth);
const wiki = JSON.stringify(dadosDaWiki(mundo.mapa)); // não muda enquanto o servidor roda

const TIPOS: Record<string, string> = { '.html': 'text/html; charset=utf-8', '.js': 'text/javascript; charset=utf-8', '.css': 'text/css; charset=utf-8', '.svg': 'image/svg+xml', '.png': 'image/png', '.bin': 'application/octet-stream', '.woff2': 'font/woff2' };
const fonte = (familia: string, arq: string) => join(RAIZ, 'node_modules', '@fontsource', familia, 'files', arq);
// Lista fechada de arquivos públicos: nada fora dela é servido.
const PUBLICOS: Record<string, string> = {
  '/': join(RAIZ, 'web/index.html'), '/wiki': join(RAIZ, 'web/wiki.html'), '/autorizar': join(RAIZ, 'web/autorizar.html'),
  ...Object.fromEntries(['estilo.css', 'jogo.js', 'pintura.js', 'animacao.js', 'aparencia.js', 'personagem.js', 'corpo.js', 'criador.js', 'paineis.js', 'conquistas.js', 'eventos.js', 'cenario.js', 'arte/cenario.png', 'arte/natureza.png', 'icone.svg', 'wiki.js', 'wiki.css', 'autorizar.js', 'sessao.js', 'arte/pessoa.bin', ...Object.keys({ ...CRIATURAS, ...CRIATURAS_EVENTO }).map(c => `arte/${c}.png`)].map(f => ['/' + f, join(RAIZ, 'web', f)])),
  '/fontes/titulo-500.woff2': fonte('pixelify-sans', 'pixelify-sans-latin-500-normal.woff2'),
  '/fontes/titulo-700.woff2': fonte('pixelify-sans', 'pixelify-sans-latin-700-normal.woff2'),
  '/fontes/texto-400.woff2': fonte('alegreya-sans', 'alegreya-sans-latin-400-normal.woff2'),
  '/fontes/texto-700.woff2': fonte('alegreya-sans', 'alegreya-sans-latin-700-normal.woff2'),
};
// Muda quando a página muda: uma aba que ficou aberta durante a atualização percebe ao reconectar e recarrega.
const VERSAO = Object.values(PUBLICOS).filter(a => /\.(html|js|css|png|bin)$/.test(a)).reduce((h, a) => h.update(readFileSync(a)), createHash('sha256')).digest('hex').slice(0, 12);

const responder = (res: ServerResponse, status: number, corpo: unknown, extra: Record<string, string> = {}) => { res.writeHead(status, { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store', 'x-content-type-options': 'nosniff', ...extra }); res.end(JSON.stringify(corpo)); };
class Grande extends Error {}
async function corpo(req: IncomingMessage): Promise<Record<string, unknown>> {
  req.setEncoding('utf8'); let s = ''; for await (const p of req) { s += p; if (s.length > 4096) throw new Grande(); }
  const j = JSON.parse(s || '{}'); return j && typeof j === 'object' ? j : {};
}

const porIp = new Limitador(), porNome = new Limitador(), conhecidos = new Set<string>(); // conhecidos: de onde cada personagem já entrou
const excedeu = (req: IncomingMessage, que = '', limite = LIMITE_CONTAS) => porIp.excedeu(`${que}|${ipDe(req, ATRAS_DE_PROXY)}`, limite);
/**
 * Muita senha errada para o mesmo personagem trava novas tentativas, mesmo vindo de vários endereços.
 * De onde ele já entrou, a trava não vale: senão bastaria errar de propósito para deixar o dono de fora.
 */
function travado(nome: string, lugar: string) { return !conhecidos.has(lugar) && porNome.excedeu(nome, LIMITE_NOME); }
function acertou(nome: string, lugar: string) { if (conhecidos.size > 50_000) conhecidos.clear(); conhecidos.add(lugar); porNome.esquecer(nome); }
/** A sessão vem no cabeçalho (programas) ou no cookie (navegador). O cookie só vale num POST feito pela nossa página. */
const sessao = (req: IncomingMessage) => {
  const cab = req.headers.authorization, t = cab !== undefined ? /^Bearer (\S+)$/.exec(cab)?.[1] : req.method === 'GET' || cookies.origem(req, URL_PUBLICA) === 'propria' ? cookies.ler(req) : null;
  return t ? { token: t, conta: banco.contaDaSessao(t) } : null;
};
const derrubar = (token: string) => { banco.encerrarSessao(token); rede.encerrarSessao(token); };
/** Sessão nova no cookie. A que estava nele acaba: não fica uma porta aberta sem ninguém saber. */
function abrirSessao(req: IncomingMessage, conta: number) { const velha = cookies.ler(req); if (velha) derrubar(velha); return { 'set-cookie': cookies.escrever(req, banco.criarSessao(conta), DIAS_SESSAO * 86_400) }; }

// Ler todos os personagens custa caro e roda junto com o jogo: a leitura vale por 30 s.
let concorrentes: Concorrente[] = [], lidosEm = 0;
function lerConcorrentes() {
  if (Date.now() - lidosEm > 30_000) {
    concorrentes = banco.ranking().filter(r => !mundo.moradores.has(r.dados.id)).map(({ dados: d }) => { const { id, nome, xp, xpModo, historia } = mundo.jogadores.get(d.id)?.d ?? d; return { id, nome, xp, xpModo, historia }; });
    lidosEm = Date.now();
  }
  return concorrentes;
}

// O ranking de eventos também: cada combinação de filtros vale por 10 s.
const rankings = new Map<string, { em: number; linhas: ReturnType<NonNullable<typeof mundo.eventos>['ranking']> }>();
function rankingDeEventos(modo?: ModoEco, faixa?: Faixa, passada = false) {
  const k = `${modo}|${faixa}|${passada}`; let r = rankings.get(k);
  if (!r || Date.now() - r.em > 10_000) rankings.set(k, r = { em: Date.now(), linhas: mundo.eventos!.ranking({ modo, faixa, semana: mundo.eventos!.semana - +passada }) });
  return r.linhas;
}

async function api(req: IncomingMessage, res: ServerResponse, rota: string) {
  if (rota === '/api/estado') {
    const ativos = [...mundo.jogadores.values()], conta = { humanos: 0, rotinas: 0, agentes: 0, moradores: 0 };
    for (const p of ativos) { conta[({ h: 'humanos', r: 'rotinas', a: 'agentes', m: 'moradores' } as const)[mundo.controle(p)]]++; }
    return responder(res, 200, conta);
  }
  if (rota === '/api/ranking') {
    const q = new URL(req.url ?? '/', 'http://x').searchParams, lista = q.get('lista') ?? 'geral', modo = q.get('modo');
    if (!LISTAS.includes(lista) || (modo && !Object.hasOwn(MODOS, modo))) return responder(res, 400, { erro: 'Esse ranking não existe.' });
    const todos = classificar(lerConcorrentes(), lista, (modo || undefined) as Modo | undefined), conta = sessao(req)?.conta;
    const publica = ({ id, ...p }: (typeof todos)[number]) => p, eu = todos.find(p => p.id === conta);
    return responder(res, 200, { linhas: todos.slice(0, 20).map(publica), total: todos.length, voce: eu ? publica(eu) : null });
  }
  if (rota === '/api/conquistas' || rota === '/api/conquistas/ranking') {
    const f = mundo.feitos; if (!f?.mostra) return responder(res, 404, { erro: 'Não existe.' }); if (req.method !== 'GET') return responder(res, 405, { erro: 'Método não permitido.' });
    if (rota === '/api/conquistas') return responder(res, 200, f.catalogo());
    const q = new URL(req.url ?? '/', 'http://x').searchParams, ordem = q.get('ordem') || 'total', um = (nome: string, tabela: object) => { const v = q.get(nome) || undefined; return v === undefined || Object.hasOwn(tabela, v) ? v : null; };
    const modo = um('modo', MODOS_CONQUISTA), familia = um('familia', FAMILIAS), raridade = um('raridade', RARIDADES);
    if (!['total', 'pontos'].includes(ordem) || modo === null || familia === null || raridade === null) return responder(res, 400, { erro: 'Esse ranking não existe.' });
    return responder(res, 200, f.ranking({ ordem, modo, familia, raridade } as FiltroRanking, sessao(req)?.conta));
  }
  if (rota === '/api/eventos/ranking') {
    if (!mundo.eventos) return responder(res, 404, { erro: 'Os eventos estão desligados neste servidor.' });
    const q = new URL(req.url ?? '/', 'http://x').searchParams, modo = q.get('modo'), faixa = q.get('faixa'), semana = q.get('semana') || 'atual';
    if ((modo && !Object.hasOwn(MODOS_ECO, modo)) || (faixa && !Object.hasOwn(FAIXAS, faixa)) || !['atual', 'passada'].includes(semana)) return responder(res, 400, { erro: 'Esse ranking não existe.' });
    const todos = rankingDeEventos((modo || undefined) as ModoEco | undefined, (faixa || undefined) as Faixa | undefined, semana === 'passada'), conta = sessao(req)?.conta;
    const publica = ({ conta: _, ...p }: (typeof todos)[number]) => p, eu = todos.find(p => p.conta === conta);
    return responder(res, 200, { linhas: todos.slice(0, 20).map(publica), total: todos.length, voce: eu ? publica(eu) : null });
  }
  if (req.method !== 'POST') return responder(res, 405, { erro: 'Método não permitido.' });
  if (!/^application\/json/i.test(req.headers['content-type'] ?? '')) return responder(res, 415, { erro: 'Envie JSON.' });
  const origem = cookies.origem(req, URL_PUBLICA);
  if (origem === 'outra') return responder(res, 403, { erro: 'Pedido de outra página.' });
  if (origem === 'sem_https') return responder(res, 403, { erro: 'Este endereço não usa https, e a senha viajaria aberta. Abra o vale pelo endereço https.' });
  if (rota === '/api/registrar' || rota === '/api/entrar') {
    const espere = () => responder(res, 429, { erro: 'Muitas tentativas. Espere alguns minutos.' }, { 'retry-after': '600' });
    if (excedeu(req)) return espere();
    const { nome, senha, aparencia, cookie } = await corpo(req);
    if (typeof nome !== 'string' || typeof senha !== 'string' || senha.length > 200) return responder(res, 400, { erro: 'Informe nome e senha.' });
    let conta: number | null;
    if (rota === '/api/registrar') {
      if (!/^[\p{L}][\p{L}\p{N}_]{2,15}$/u.test(nome)) return responder(res, 400, { erro: 'O nome precisa ter de 3 a 16 letras ou números, começando por letra.' });
      const ruim = senhaRuim(senha, nome); if (ruim) return responder(res, 400, { erro: ruim });
      const visual = esquemaAparencia.optional().safeParse(aparencia);
      if (!visual.success) return responder(res, 400, { erro: 'Essa aparência não existe.' });
      conta = await banco.cadastrar(nome, senha);
      if (!conta) return responder(res, 409, { erro: 'Esse nome já tem dono.' });
      if (visual.data) { const p = mundo.entrar(conta, visual.data); if (p) banco.salvar(p.d); }
    } else {
      const quem = nome.slice(0, 40).toLowerCase(), lugar = `${quem}|${ipDe(req, ATRAS_DE_PROXY)}`; if (travado(quem, lugar)) return espere();
      conta = await banco.conferirSenha(nome, senha);
      if (!conta) return responder(res, 401, { erro: 'Nome ou senha não conferem.' });
      acertou(quem, lugar);
    }
    // A página pede cookie e nunca vê o token. Quem não é navegador (robôs de teste, abas de antes da atualização) recebe o token, como sempre.
    if (cookie === true && origem === 'propria') return responder(res, 200, { nome: banco.nomeDaConta(conta) }, abrirSessao(req, conta));
    return responder(res, 200, { token: banco.criarSessao(conta), nome: banco.nomeDaConta(conta) });
  }
  if (rota === '/api/sair') { const s = sessao(req); if (s) derrubar(s.token); return responder(res, 200, { ok: true }, req.headers.authorization === undefined && origem === 'propria' ? { 'set-cookie': cookies.apagar(req) } : {}); }
  const s = sessao(req); if (!s?.conta) return responder(res, 401, { erro: 'Entre de novo.' });
  // Quem já estava dentro antes dos cookies troca o token guardado na página por um cookie, sem digitar a senha de novo.
  if (rota === '/api/sessao') {
    if (origem !== 'propria' || req.headers.authorization === undefined) return responder(res, 400, { erro: 'Nada para trocar.' });
    const cab = abrirSessao(req, s.conta); derrubar(s.token); return responder(res, 200, { nome: banco.nomeDaConta(s.conta) }, cab);
  }
  if (rota === '/api/chave') return responder(res, 200, { chave: banco.gerarChave(s.conta) });
  if (rota === '/api/chave/revogar') { banco.revogarChave(s.conta); dispensar(s.conta); return responder(res, 200, { ok: true }); }
  if (rota.startsWith('/api/oauth/')) {
    if (!oauth) return responder(res, 404, { erro: 'Entrar por aplicativo não está ligado neste servidor.' });
    const j = await corpo(req), sumiu = { erro: 'Este pedido venceu ou já foi respondido. Volte ao aplicativo e conecte de novo.' };
    if (rota === '/api/oauth/pedido') { const v = oauth.verPedido(j.pedido); return v ? responder(res, 200, { ...v, personagem: banco.nomeDaConta(s.conta) }) : responder(res, 410, sumiu); }
    if (rota === '/api/oauth/consentir') { const ir = oauth.consentir(s.conta, j.pedido, j.sim === true, j.escopos); return ir ? responder(res, 200, { ir }) : responder(res, 410, sumiu); }
    if (rota === '/api/oauth/conectados') return responder(res, 200, { aplicativos: oauth.conectados(s.conta) });
    if (rota === '/api/oauth/desconectar') return oauth.desconectar(s.conta, Number(j.id)) ? responder(res, 200, { ok: true }) : responder(res, 404, { erro: 'Esse aplicativo não está conectado.' });
  }
  responder(res, 404, { erro: 'Não existe.' });
}

const validarHost = localhostHostValidation();
const servidor = createServer(async (req, res) => {
  try {
    const url = new URL(req.url ?? '/', 'http://x'), rota = url.pathname;
    // Em modo local, recusa nomes de host estranhos (proteção contra DNS rebinding).
    if (local && !validarHost(req, res)) return;
    if (rota === '/mcp') return await mcp(req, res);
    if (oauth && await oauth.atender(req, res, url)) return;
    if (rota.startsWith('/api/')) return await api(req, res, rota);
    if (rota === '/codigo') { res.writeHead(302, { location: CODIGO_FONTE, 'cache-control': 'no-store' }); return res.end(); }
    if (rota === '/wiki.json' && req.method === 'GET') { res.writeHead(200, { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-cache', 'x-content-type-options': 'nosniff' }); return res.end(wiki); }
    if (rota === '/mercado.json' && req.method === 'GET') return responder(res, 200, { precos: Object.fromEntries(Object.keys(ITENS).map(k => [k, mundo.precoDeVenda(k)])), resumo: mundo.mercado.resumo() });
    const arq = Object.hasOwn(PUBLICOS, rota) ? PUBLICOS[rota] : null;
    if (!arq || (req.method !== 'GET' && req.method !== 'HEAD')) { res.writeHead(404, { 'content-type': 'text/plain; charset=utf-8' }); return res.end('Não encontrado'); }
    const dado = await readFile(arq);
    res.writeHead(200, {
      'content-type': TIPOS[extname(arq)], 'cache-control': extname(arq) === '.woff2' ? 'public, max-age=604800' : 'no-cache', 'x-content-type-options': 'nosniff', 'referrer-policy': 'no-referrer',
      'content-security-policy': "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; connect-src 'self' ws: wss:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'",
    });
    res.end(req.method === 'HEAD' ? undefined : dado);
  } catch (e) {
    if (e instanceof Grande) return responder(res, 413, { erro: 'Pedido grande demais.' }, { connection: 'close' });
    if (e instanceof Ocupado) return responder(res, 503, { erro: 'Muita gente entrando agora. Tente de novo em instantes.' }, { 'retry-after': '5' });
    if (e instanceof SyntaxError) return responder(res, 400, { erro: 'JSON inválido.' });
    console.error('Erro HTTP', e); if (!res.headersSent) responder(res, 500, { erro: 'Erro interno.' }); else res.end();
  }
});
const rede = new Rede(servidor, mundo, banco, VERSAO, req => cookies.ler(req));

// Laço de passo fixo: se o processo atrasar, recupera alguns ticks em vez de esticar o tempo.
const medidor = new Medidor(TICK);
let proximo = Date.now();
const laco = setInterval(() => {
  let n = 0;
  while (Date.now() >= proximo && n++ < 5) {
    const inicio = performance.now(), g0 = banco.msGravando, c0 = process.cpuUsage(); let simulado = inicio;
    try { mundo.tick(proximo); simulado = performance.now(); rede.transmitir(); } catch (e) { console.error('Erro no tick', e); }
    const fim = performance.now(), c = process.cpuUsage(c0);
    medidor.tick({ inicio, simulado, fim, gravacao: banco.msGravando - g0, cpu: (c.user + c.system) / 1000 });
    proximo += TICK;
  }
  if (Date.now() - proximo > 1000) proximo = Date.now();
}, TICK / 2);
const pensar = setInterval(() => { try { moradores.pensar(); } catch (e) { console.error('Erro nos moradores', e); } }, 2000);

servidor.on('error', (e: NodeJS.ErrnoException) => { console.error(e.code === 'EADDRINUSE' ? `A porta ${PORTA} já está em uso. Defina outra com PORT.` : e); process.exit(1); });
servidor.listen(PORTA, HOST, () => console.log(`Vale dos Ecos no ar\n  Jogo: http://localhost:${PORTA}\n  MCP:  http://localhost:${PORTA}/mcp`));
const antigas = banco.senhasAntigas(); if (antigas) console.log(`Senhas: ${antigas} conta(s) ainda no formato antigo; cada uma migra quando a pessoa entrar.`);

let saindo = false;
function encerrar() {
  if (saindo) return; saindo = true;
  clearInterval(laco); clearInterval(pensar); rede.fechar(); mundo.salvarTudo(); banco.fechar();
  servidor.close(); setTimeout(() => process.exit(0), 200);
}
process.on('SIGINT', encerrar); process.on('SIGTERM', encerrar);
