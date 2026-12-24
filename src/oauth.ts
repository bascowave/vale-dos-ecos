// OAuth 2.1 para aplicativos que entram no MCP sem chave copiada à mão (ChatGPT e outros clientes remotos).
// Só código de autorização com PKCE S256, clientes públicos registrados na hora e tokens opacos guardados como hash.
// A chave eco_ do painel continua valendo como antes; isto é outra porta, não uma troca.
import { createHash, randomBytes, timingSafeEqual } from 'node:crypto';
import type { IncomingMessage, ServerResponse } from 'node:http';
import type { Banco } from './banco.ts';

export const ESCOPOS = { 'vale:ler': 'Ver o personagem, o andamento, os contratos e o chat por perto', 'vale:jogar': 'Jogar por você: planos, mercado, contratos, grupo e chat' } as const;
export type Escopo = keyof typeof ESCOPOS;
const TODOS = Object.keys(ESCOPOS) as Escopo[], MIN = 60_000, HORA = 60 * MIN, DIA = 24 * HORA;
const PRAZO_PEDIDO = 10 * MIN, PRAZO_CODIGO = MIN, PRAZO_ACESSO = HORA, PRAZO_RENOVACAO = 30 * DIA, MAX_PENDENTES = 5000;

interface Pedido { cliente: string; redirect: string; desafio: string; escopos: Escopo[]; estado?: string; ate: number }
interface Codigo extends Pedido { conta: number; autorizacao?: number }
export interface Acesso { conta: number; escopos: Set<string> }
class Recusa extends Error { readonly codigo: string; constructor(codigo: string, texto: string) { super(texto); this.codigo = codigo; } }

const sorteado = (prefixo = '') => prefixo + randomBytes(32).toString('base64url');
const LOOPBACK = new Set(['localhost', '127.0.0.1', '[::1]']);
/** O endereço público do servidor. Fora da própria máquina, só https. */
export function lerUrlPublica(texto: string): string {
  const u = new URL(texto); if (u.pathname !== '/' || u.search || u.hash || u.username) throw new Error('URL_PUBLICA é só o endereço, sem caminho: https://vale.exemplo.com');
  if (u.protocol !== 'https:' && !(u.protocol === 'http:' && LOOPBACK.has(u.hostname))) throw new Error('URL_PUBLICA precisa ser https.');
  return u.origin;
}

export class OAuth {
  readonly recurso: string;
  readonly metadados: string; // onde o cliente descobre como entrar
  private readonly banco: Banco;
  private readonly base: string;
  private readonly hosts: Set<string>;
  private readonly aoSair: (conta: number) => void;
  private readonly excedeu: (req: IncomingMessage, que: string, limite: number) => boolean;
  private readonly agora: () => number;
  private readonly pedidos = new Map<string, Pedido>();
  private readonly codigos = new Map<string, Codigo>();

  constructor(banco: Banco, base: string, o: { hosts?: string[]; aoSair?: (conta: number) => void; excedeu?: (req: IncomingMessage, que: string, limite: number) => boolean; agora?: () => number } = {}) {
    this.banco = banco; this.base = base; this.recurso = `${base}/mcp`; this.metadados = `${base}/.well-known/oauth-protected-resource/mcp`;
    this.hosts = new Set((o.hosts ?? []).map(h => h.trim().toLowerCase()).filter(Boolean)); this.aoSair = o.aoSair ?? (() => {}); this.excedeu = o.excedeu ?? (() => false); this.agora = o.agora ?? Date.now;
    setInterval(() => this.limpar(), MIN).unref();
  }
  limpar() { const t = this.agora(); for (const m of [this.pedidos, this.codigos]) for (const [k, v] of m) if (v.ate + (m === this.codigos ? PRAZO_PEDIDO : 0) < t) m.delete(k); this.banco.limparOAuth(t); }

  /** O destino da resposta precisa ser de um aplicativo conhecido: senão qualquer página poderia se registrar e pescar códigos. */
  private redirectAceito(texto: string): boolean {
    let u: URL; try { u = new URL(texto); } catch { return false; }
    if (u.hash || u.username || u.password || texto.length > 500) return false;
    if (u.protocol === 'http:') return LOOPBACK.has(u.hostname); // programa na máquina da própria pessoa
    if (u.protocol !== 'https:' || u.port) return false;
    return (u.hostname === 'chatgpt.com' && (u.pathname === '/connector_platform_oauth_redirect' || /^\/connector\/oauth\/[\w-]+$/.test(u.pathname))) || this.hosts.has(u.hostname);
  }
  /** Igual ao registrado. Em loopback a porta pode mudar, porque o programa abre a que estiver livre (RFC 8252). */
  private mesmoRedirect(registrado: string, pedido: string) {
    if (registrado === pedido) return true;
    try { const a = new URL(registrado), b = new URL(pedido); if (a.protocol !== 'http:' || !LOOPBACK.has(a.hostname)) return false; a.port = b.port = ''; return a.href === b.href; } catch { return false; }
  }
  private lerEscopos(texto: string | null | undefined): Escopo[] {
    if (!texto?.trim()) return ['vale:ler'];
    const l = texto.trim().split(/\s+/); if (l.some(e => !Object.hasOwn(ESCOPOS, e) && e !== 'offline_access')) throw new Recusa('invalid_scope', `Escopos aceitos: ${TODOS.join(' ')}.`);
    return TODOS.filter(e => e === 'vale:ler' || l.includes(e)); // jogar sem ver não faz sentido
  }

  registrar(j: Record<string, unknown>) {
    const l = j.redirect_uris; if (!Array.isArray(l) || !l.length || l.length > 5 || !l.every(u => typeof u === 'string' && this.redirectAceito(u))) throw new Recusa('invalid_redirect_uri', 'redirect_uris: de 1 a 5 endereços de aplicativos aceitos por este servidor.');
    const nome = (typeof j.client_name === 'string' ? j.client_name : '').replace(/[^\p{L}\p{N} ._()-]/gu, '').trim().slice(0, 60) || 'Aplicativo sem nome', id = 'vc_' + randomBytes(16).toString('base64url');
    if (!this.banco.criarCliente(id, nome, l as string[], this.agora())) throw new Recusa('temporarily_unavailable', 'Registros demais. Tente mais tarde.');
    return { client_id: id, client_id_issued_at: Math.floor(this.agora() / 1000), client_name: nome, redirect_uris: l, grant_types: ['authorization_code', 'refresh_token'], response_types: ['code'], token_endpoint_auth_method: 'none', scope: TODOS.join(' ') };
  }

  private responder(redirect: string, estado: string | undefined, campos: Record<string, string>) {
    const u = new URL(redirect); for (const [k, v] of Object.entries({ ...campos, ...(estado !== undefined ? { state: estado } : {}), iss: this.base })) u.searchParams.set(k, v); return u.href;
  }
  /** Confere o pedido e devolve para onde mandar o navegador. Cliente ou destino errado nunca redireciona. */
  autorizar(q: URLSearchParams): string {
    const um = (k: string) => { const l = q.getAll(k); if (l.length > 1) throw new Recusa('invalid_request', `${k} repetido.`); return l[0]; };
    const cliente = this.banco.cliente(um('client_id') ?? ''), redirect = um('redirect_uri'); if (!cliente) throw new Recusa('invalid_client', 'Este aplicativo não está registrado aqui. Conecte de novo a partir dele.');
    if (!redirect || !this.redirectAceito(redirect) || !cliente.redirects.some(r => this.mesmoRedirect(r, redirect))) throw new Recusa('invalid_request', 'O endereço de retorno não é o que o aplicativo registrou.');
    let estado: string | undefined;
    try {
      estado = um('state'); if ((estado?.length ?? 0) > 2000) { estado = undefined; throw new Recusa('invalid_request', 'state grande demais.'); }
      if (um('response_type') !== 'code') throw new Recusa('unsupported_response_type', 'Use response_type=code.');
      const desafio = um('code_challenge') ?? ''; if (um('code_challenge_method') !== 'S256' || !/^[\w-]{43}$/.test(desafio)) throw new Recusa('invalid_request', 'PKCE com S256 é obrigatório.');
      const recurso = um('resource'); if (recurso !== undefined && recurso !== this.recurso) throw new Recusa('invalid_target', `O recurso é ${this.recurso}.`);
      const escopos = this.lerEscopos(um('scope')); if (this.pedidos.size >= MAX_PENDENTES) throw new Recusa('temporarily_unavailable', 'Pedidos demais agora.');
      const id = sorteado(); this.pedidos.set(id, { cliente: cliente.id, redirect, desafio, escopos, estado, ate: this.agora() + PRAZO_PEDIDO }); return `/autorizar?pedido=${id}`;
    } catch (e) { if (e instanceof Recusa) return this.responder(redirect, estado, { error: e.codigo, error_description: e.message }); throw e; }
  }
  private pendente(id: unknown) { const p = typeof id === 'string' ? this.pedidos.get(id) : undefined; return p && p.ate > this.agora() ? p : null; }
  /** O que a página de consentimento mostra. */
  verPedido(id: unknown) {
    const p = this.pendente(id), c = p && this.banco.cliente(p.cliente); if (!p || !c) return null;
    return { aplicativo: c.nome, destino: new URL(p.redirect).host, escopos: p.escopos.map(e => ({ id: e, texto: ESCOPOS[e] })) };
  }
  /** A decisão da pessoa. Cada pedido vale uma vez. Devolve o endereço de volta ao aplicativo. */
  consentir(conta: number, id: unknown, sim: boolean, escopos?: unknown): string | null {
    const p = this.pendente(id); if (!p) return null; this.pedidos.delete(id as string);
    if (!sim) return this.responder(p.redirect, p.estado, { error: 'access_denied', error_description: 'A pessoa recusou.' });
    const aceitos = Array.isArray(escopos) ? p.escopos.filter(e => e === 'vale:ler' || escopos.includes(e)) : p.escopos; // dá para conceder menos do que foi pedido, nunca mais
    const codigo = sorteado('vco_'); this.codigos.set(codigo, { ...p, conta, escopos: aceitos, ate: this.agora() + PRAZO_CODIGO }); return this.responder(p.redirect, p.estado, { code: codigo });
  }

  /** `todos`: o que a renovação continua podendo, mesmo que este acesso tenha pedido menos. */
  private emitir(autorizacao: number, escopos: string[], todos = escopos) {
    const access_token = sorteado('vat_'), refresh_token = sorteado('vrt_'), t = this.agora();
    this.banco.guardarToken(access_token, 'acesso', autorizacao, escopos.join(' '), t + PRAZO_ACESSO); this.banco.guardarToken(refresh_token, 'renovacao', autorizacao, todos.join(' '), t + PRAZO_RENOVACAO);
    return { access_token, token_type: 'Bearer', expires_in: PRAZO_ACESSO / 1000, refresh_token, scope: escopos.join(' ') };
  }
  private derrubar(autorizacao: number) { const conta = this.banco.apagarAutorizacao(autorizacao); if (conta) this.aoSair(conta); }
  trocar(q: URLSearchParams) {
    const nao = (texto: string) => new Recusa('invalid_grant', texto), cliente = q.get('client_id') ?? '', recurso = q.get('resource');
    if (!this.banco.cliente(cliente)) throw new Recusa('invalid_client', 'Aplicativo desconhecido.');
    if (recurso !== null && recurso !== this.recurso) throw new Recusa('invalid_target', `O recurso é ${this.recurso}.`);
    if (q.get('grant_type') === 'authorization_code') {
      const c = this.codigos.get(q.get('code') ?? ''); if (!c || c.cliente !== cliente) throw nao('Código inválido.');
      if (c.autorizacao !== undefined) { this.derrubar(c.autorizacao); throw nao('Código já usado: o acesso que ele deu foi revogado.'); } // alguém copiou o código
      if (c.ate <= this.agora()) throw nao('Código vencido.');
      if (q.get('redirect_uri') !== c.redirect) throw nao('redirect_uri diferente do pedido.');
      const prova = q.get('code_verifier') ?? '', conta = Buffer.from(createHash('sha256').update(prova).digest('base64url')), desafio = Buffer.from(c.desafio);
      if (!/^[A-Za-z0-9._~-]{43,128}$/.test(prova) || conta.length !== desafio.length || !timingSafeEqual(conta, desafio)) { this.codigos.delete(q.get('code')!); throw nao('PKCE não confere.'); }
      c.autorizacao = this.banco.criarAutorizacao(c.conta, cliente, c.escopos.join(' '), this.recurso, this.agora()); return this.emitir(c.autorizacao, c.escopos);
    }
    if (q.get('grant_type') === 'refresh_token') {
      const t = this.banco.token(q.get('refresh_token') ?? '', 'renovacao'); if (!t || t.cliente !== cliente || t.recurso !== this.recurso) throw nao('Token inválido.');
      if (t.usado) { this.derrubar(t.autorizacao); throw nao('Token já usado: por segurança, o acesso foi revogado. Conecte de novo.'); }
      if (t.expira <= this.agora()) throw nao('Token vencido.');
      const tem = t.escopos.split(' '), quer = q.get('scope') ? this.lerEscopos(q.get('scope')) : tem; if (quer.some(e => !tem.includes(e))) throw new Recusa('invalid_scope', 'Não dá para pedir mais do que foi autorizado.');
      this.banco.gastarToken(q.get('refresh_token')!); return this.emitir(t.autorizacao, quer, tem);
    }
    throw new Recusa('unsupported_grant_type', 'Use authorization_code ou refresh_token.');
  }
  revogar(q: URLSearchParams) { const s = q.get('token') ?? '', t = this.banco.token(s, 'renovacao') ?? this.banco.token(s, 'acesso'); if (t && t.cliente === q.get('client_id')) this.derrubar(t.autorizacao); }
  /** Quem é o dono deste token de acesso, se ele vale agora e foi emitido para este servidor. */
  acesso(token: string): Acesso | null { const t = this.banco.token(token, 'acesso'); return t && t.expira > this.agora() && t.recurso === this.recurso ? { conta: t.conta, escopos: new Set(t.escopos.split(' ')) } : null; }
  conectados(conta: number) { return this.banco.autorizacoes(conta).map(a => ({ id: a.id, aplicativo: a.nome, desde: a.criado, joga: a.escopos.split(' ').includes('vale:jogar') })); }
  desconectar(conta: number, id: number) { if (!this.banco.autorizacoes(conta).some(a => a.id === id)) return false; this.derrubar(id); return true; }

  /** Endpoints do protocolo. Devolve false se a rota não é daqui. */
  async atender(req: IncomingMessage, res: ServerResponse, url: URL): Promise<boolean> {
    const json = (status: number, corpo: unknown) => { res.writeHead(status, { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store', pragma: 'no-cache', 'x-content-type-options': 'nosniff' }); res.end(JSON.stringify(corpo)); return true; };
    const r = url.pathname, pega = req.method === 'GET', posta = req.method === 'POST';
    if (r === '/.well-known/oauth-protected-resource' || r === '/.well-known/oauth-protected-resource/mcp') return json(200, { resource: this.recurso, authorization_servers: [this.base], scopes_supported: TODOS, bearer_methods_supported: ['header'], resource_name: 'Vale dos Ecos' });
    if (r === '/.well-known/oauth-authorization-server') return json(200, {
      issuer: this.base, authorization_endpoint: `${this.base}/oauth/autorizar`, token_endpoint: `${this.base}/oauth/token`, registration_endpoint: `${this.base}/oauth/registrar`, revocation_endpoint: `${this.base}/oauth/revogar`,
      scopes_supported: TODOS, response_types_supported: ['code'], response_modes_supported: ['query'], grant_types_supported: ['authorization_code', 'refresh_token'], code_challenge_methods_supported: ['S256'],
      token_endpoint_auth_methods_supported: ['none'], revocation_endpoint_auth_methods_supported: ['none'], authorization_response_iss_parameter_supported: true, client_id_metadata_document_supported: false,
    });
    if (!r.startsWith('/oauth/')) return false;
    try {
      if (r === '/oauth/autorizar' && pega) {
        if (this.excedeu(req, 'autorizar', 60)) throw new Recusa('temporarily_unavailable', 'Muitas tentativas. Espere alguns minutos.');
        res.writeHead(302, { location: this.autorizar(url.searchParams), 'cache-control': 'no-store', 'referrer-policy': 'no-referrer' }); res.end(); return true;
      }
      if (!posta) return json(405, { error: 'invalid_request', error_description: 'Método não permitido.' });
      let s = ''; for await (const p of req) { s += p; if (s.length > 16_384) throw new Recusa('invalid_request', 'Pedido grande demais.'); }
      const tipo = req.headers['content-type'] ?? '';
      if (r === '/oauth/registrar') {
        if (this.excedeu(req, 'registrar', 60)) return json(429, { error: 'temporarily_unavailable', error_description: 'Muitos registros. Espere alguns minutos.' });
        let j: unknown; try { j = JSON.parse(s); } catch { j = null; } if (!/^application\/json/i.test(tipo) || !j || typeof j !== 'object') throw new Recusa('invalid_client_metadata', 'Envie JSON.');
        return json(201, this.registrar(j as Record<string, unknown>));
      }
      if (!/^application\/x-www-form-urlencoded/i.test(tipo)) throw new Recusa('invalid_request', 'Envie como formulário.');
      const q = new URLSearchParams(s); for (const k of new Set(q.keys())) if (q.getAll(k).length > 1) throw new Recusa('invalid_request', `${k} repetido.`);
      if (r === '/oauth/token') return json(200, this.trocar(q));
      if (r === '/oauth/revogar') { this.revogar(q); return json(200, {}); }
      return json(404, { error: 'invalid_request', error_description: 'Não existe.' });
    } catch (e) {
      if (!(e instanceof Recusa)) throw e;
      return json(e.codigo === 'invalid_client' ? 401 : 400, { error: e.codigo, error_description: e.message });
    }
  }
}
