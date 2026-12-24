// Persistência em SQLite (embutido no Node). Personagens são guardados como JSON:
// o mundo vive em memória e o banco é só a cópia durável.
import { DatabaseSync } from 'node:sqlite';
import { argonVelho, conferirArgon, guardarSenha, guardarSenhaJa, iguais, naVez, novoSal, novoToken, resumo, scryptAntigo, scryptAntigoJa } from './cripto.ts';
import { PRAZO_ANUNCIO } from './conteudo.ts';
import type { DadosPersonagem } from './mundo.ts';

export type Lado = 'venda' | 'compra';
/** Um anúncio de venda ou uma encomenda (lado 'compra'). */
export interface Oferta { id: number; lado: Lado; dono: number; dono_nome: string; item: string; quantidade: number; preco: number; criado: number; vence: number }

export const DIAS_SESSAO = 30;
/** No lugar do hash aposentado vai um sorteio: a versão anterior responde "não confere" em vez de quebrar. O sal vazio marca a troca. */
const SEM_SCRYPT = () => resumo(novoToken());
interface Senhas { argon: string; antiga: string; sal: string }

export class Banco {
  private readonly db: DatabaseSync;
  /** Tempo total gasto gravando, em ms: o laço do jogo usa para explicar os ticks lentos. */
  msGravando = 0;
  private medindo = false;

  /**
   * As senhas valem em Argon2id, na coluna `argon`. Enquanto `manterScrypt` estiver ligado, o hash antigo continua ao lado,
   * para que a versão anterior do servidor ainda deixe todos entrarem. Desligar apaga os antigos de quem já migrou: é o fim da volta.
   */
  private readonly manterScrypt: boolean;

  constructor(arquivo: string, { manterScrypt = true } = {}) {
    this.manterScrypt = manterScrypt;
    this.db = new DatabaseSync(arquivo);
    this.db.exec(`
      PRAGMA journal_mode = WAL;
      -- Não espera o disco a cada gravação: numa queda de energia perde os últimos instantes, sem corromper o banco.
      PRAGMA synchronous = NORMAL;
      PRAGMA foreign_keys = ON;
      CREATE TABLE IF NOT EXISTS contas (
        id INTEGER PRIMARY KEY, nome TEXT NOT NULL UNIQUE COLLATE NOCASE,
        senha TEXT NOT NULL, sal TEXT NOT NULL, criado INTEGER NOT NULL);
      CREATE TABLE IF NOT EXISTS sessoes (
        token TEXT PRIMARY KEY, conta INTEGER NOT NULL REFERENCES contas(id) ON DELETE CASCADE, expira INTEGER NOT NULL);
      CREATE TABLE IF NOT EXISTS chaves (
        conta INTEGER PRIMARY KEY REFERENCES contas(id) ON DELETE CASCADE, chave TEXT NOT NULL UNIQUE, criado INTEGER NOT NULL);
      -- Aplicativos ligados por OAuth. Apagar a autorização leva junto os tokens que ela gerou.
      CREATE TABLE IF NOT EXISTS oauth_clientes (
        id TEXT PRIMARY KEY, nome TEXT NOT NULL, redirects TEXT NOT NULL, usado INTEGER NOT NULL);
      CREATE TABLE IF NOT EXISTS oauth_autorizacoes (
        id INTEGER PRIMARY KEY AUTOINCREMENT, conta INTEGER NOT NULL REFERENCES contas(id) ON DELETE CASCADE, cliente TEXT NOT NULL REFERENCES oauth_clientes(id) ON DELETE CASCADE,
        escopos TEXT NOT NULL, recurso TEXT NOT NULL, criado INTEGER NOT NULL);
      CREATE TABLE IF NOT EXISTS oauth_tokens (
        token TEXT PRIMARY KEY, tipo TEXT NOT NULL, autorizacao INTEGER NOT NULL REFERENCES oauth_autorizacoes(id) ON DELETE CASCADE,
        escopos TEXT NOT NULL, expira INTEGER NOT NULL, usado INTEGER NOT NULL DEFAULT 0);
      CREATE INDEX IF NOT EXISTS oauth_tokens_da_autorizacao ON oauth_tokens(autorizacao);
      CREATE TABLE IF NOT EXISTS personagens (
        id INTEGER PRIMARY KEY REFERENCES contas(id) ON DELETE CASCADE, dados TEXT NOT NULL, salvo INTEGER NOT NULL);
      CREATE TABLE IF NOT EXISTS ofertas (
        id INTEGER PRIMARY KEY, vendedor INTEGER NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
        item TEXT NOT NULL, quantidade INTEGER NOT NULL CHECK (quantidade > 0),
        preco INTEGER NOT NULL CHECK (preco > 0), criado INTEGER NOT NULL);
      CREATE TABLE IF NOT EXISTS negocios (
        id INTEGER PRIMARY KEY, item TEXT NOT NULL, quantidade INTEGER NOT NULL, preco INTEGER NOT NULL, comprador INTEGER NOT NULL, em INTEGER NOT NULL);
      CREATE INDEX IF NOT EXISTS negocios_item ON negocios (item, em);
      CREATE INDEX IF NOT EXISTS negocios_comprador ON negocios (comprador, item, em);
      CREATE TABLE IF NOT EXISTS mundo (chave TEXT PRIMARY KEY, valor TEXT NOT NULL);
    `);
    // Bancos antigos só tinham anúncios de venda, sem prazo: ganham o prazo cheio a partir de agora. A coluna "vendedor" guarda o dono, dos dois lados.
    if (!this.db.prepare('PRAGMA table_info(ofertas)').all().some(c => c.name === 'lado')) this.transacao(() => {
      this.db.exec("ALTER TABLE ofertas ADD COLUMN lado TEXT NOT NULL DEFAULT 'venda'; ALTER TABLE ofertas ADD COLUMN vence INTEGER NOT NULL DEFAULT 0;");
      this.db.prepare('UPDATE ofertas SET vence = ?').run(Date.now() + PRAZO_ANUNCIO);
    });
    if (!this.db.prepare('PRAGMA table_info(contas)').all().some(c => c.name === 'argon')) this.db.exec('ALTER TABLE contas ADD COLUMN argon TEXT');
    if (!manterScrypt) this.transacao(() => { for (const { id } of this.db.prepare("SELECT id FROM contas WHERE argon IS NOT NULL AND sal <> ''").all() as { id: number }[]) this.aposentar(id); });
    this.db.exec('CREATE INDEX IF NOT EXISTS ofertas_item ON ofertas (item, lado, preco); CREATE INDEX IF NOT EXISTS ofertas_dono ON ofertas (vendedor);');
  }

  fechar() { this.db.close(); }

  /** Soma o tempo de uma gravação; as que acontecem dentro de outra não contam duas vezes. */
  private medir<R>(f: () => R): R {
    if (this.medindo) return f();
    const t0 = performance.now(); this.medindo = true;
    try { return f(); } finally { this.medindo = false; this.msGravando += performance.now() - t0; }
  }
  transacao<R>(f: () => R): R {
    return this.medir(() => {
      this.db.exec('BEGIN');
      try { const r = f(); this.db.exec('COMMIT'); return r; } catch (e) { this.db.exec('ROLLBACK'); throw e; }
    });
  }

  // --- contas -------------------------------------------------------------
  criarConta(nome: string, senha: string): number | null {
    const sal = this.manterScrypt ? novoSal() : ''; return this.gravarConta(nome, { argon: guardarSenhaJa(senha), sal, antiga: sal ? scryptAntigoJa(senha, sal) : SEM_SCRYPT() });
  }
  /** O mesmo que criarConta, sem segurar o laço do jogo: cada hash custa mais que um tick inteiro. */
  async cadastrar(nome: string, senha: string): Promise<number | null> {
    if (this.contaPorNome(nome) !== null) return null;
    const sal = this.manterScrypt ? novoSal() : ''; return this.gravarConta(nome, await naVez(async () => ({ argon: await guardarSenha(senha), sal, antiga: sal ? await scryptAntigo(senha, sal) : SEM_SCRYPT() })));
  }
  private gravarConta(nome: string, s: Senhas): number | null {
    const r = this.db.prepare('INSERT OR IGNORE INTO contas (nome, senha, sal, argon, criado) VALUES (?, ?, ?, ?, ?)').run(nome, s.antiga, s.sal, s.argon, Date.now());
    return r.changes ? Number(r.lastInsertRowid) : null;
  }

  /** Quantas contas ainda só têm o hash antigo. Elas migram quando a pessoa entra. */
  senhasAntigas() { return (this.db.prepare('SELECT COUNT(*) n FROM contas WHERE argon IS NULL').get() as { n: number }).n; }
  async conferirSenha(nome: string, senha: string): Promise<number | null> {
    return naVez(async () => {
      const c = this.db.prepare('SELECT id, senha, sal, argon FROM contas WHERE nome = ?').get(nome) as { id: number; senha: string; sal: string; argon: string | null } | undefined, antiga = c && !c.argon;
      // O tempo de resposta não pode revelar quais nomes existem. Enquanto houver conta por migrar, toda tentativa faz as duas contas.
      const velho = antiga || this.senhasAntigas() ? await scryptAntigo(senha, antiga ? c.sal : 'sal-inexistente') : '', novo = await conferirArgon(senha, c?.argon ?? null);
      if (!c || !(antiga ? iguais(velho, c.senha) : novo)) return null;
      if (antiga || argonVelho(c.argon!)) this.migrar(c.id, c.argon, await guardarSenha(senha));
      return c.id;
    });
  }
  /** Só troca se ninguém trocou antes: dois logins ao mesmo tempo não brigam. */
  private migrar(id: number, de: string | null, para: string) { if (this.db.prepare('UPDATE contas SET argon = ? WHERE id = ? AND argon IS ?').run(para, id, de).changes && !this.manterScrypt) this.aposentar(id); }
  private aposentar(id: number) { this.db.prepare("UPDATE contas SET senha = ?, sal = '' WHERE id = ?").run(SEM_SCRYPT(), id); }

  contaPorNome(nome: string) { return (this.db.prepare('SELECT id FROM contas WHERE nome = ?').get(nome) as { id: number } | undefined)?.id ?? null; }
  nomeDaConta(id: number) { return (this.db.prepare('SELECT nome FROM contas WHERE id = ?').get(id) as { nome: string } | undefined)?.nome; }

  criarSessao(conta: number) {
    const token = novoToken();
    this.db.prepare('DELETE FROM sessoes WHERE expira < ?').run(Date.now());
    this.db.prepare('INSERT INTO sessoes VALUES (?, ?, ?)').run(resumo(token), conta, Date.now() + DIAS_SESSAO * 86_400_000);
    return token;
  }
  contaDaSessao(token: string): number | null {
    const r = this.db.prepare('SELECT conta FROM sessoes WHERE token = ? AND expira > ?').get(resumo(token), Date.now()) as { conta: number } | undefined;
    return r?.conta ?? null;
  }
  encerrarSessao(token: string) { this.db.prepare('DELETE FROM sessoes WHERE token = ?').run(resumo(token)); }

  // --- chave do agente (uma por conta; gerar outra revoga a anterior) ------
  gerarChave(conta: number) {
    const chave = novoToken('eco_', 24);
    this.db.prepare('INSERT OR REPLACE INTO chaves VALUES (?, ?, ?)').run(conta, resumo(chave), Date.now());
    return chave;
  }
  revogarChave(conta: number) { this.db.prepare('DELETE FROM chaves WHERE conta = ?').run(conta); }
  temChave(conta: number) { return !!this.db.prepare('SELECT 1 FROM chaves WHERE conta = ?').get(conta); }
  // ===== OAuth: os tokens ficam só como hash ===============================
  criarCliente(id: string, nome: string, redirects: string[], agora: number): boolean {
    if ((this.db.prepare('SELECT COUNT(*) n FROM oauth_clientes').get() as { n: number }).n >= 20_000) return false;
    this.db.prepare('INSERT INTO oauth_clientes VALUES (?, ?, ?, ?)').run(id, nome, JSON.stringify(redirects), agora); return true;
  }
  cliente(id: string): { id: string; nome: string; redirects: string[] } | null {
    const r = this.db.prepare('SELECT id, nome, redirects FROM oauth_clientes WHERE id = ?').get(id) as { id: string; nome: string; redirects: string } | undefined; return r ? { ...r, redirects: JSON.parse(r.redirects) } : null;
  }
  criarAutorizacao(conta: number, cliente: string, escopos: string, recurso: string, agora: number): number {
    this.db.prepare('UPDATE oauth_clientes SET usado = ? WHERE id = ?').run(agora, cliente);
    return Number(this.db.prepare('INSERT INTO oauth_autorizacoes (conta, cliente, escopos, recurso, criado) VALUES (?, ?, ?, ?, ?)').run(conta, cliente, escopos, recurso, agora).lastInsertRowid);
  }
  /** Devolve a conta que perdeu o acesso. */
  apagarAutorizacao(id: number): number | null { return (this.db.prepare('DELETE FROM oauth_autorizacoes WHERE id = ? RETURNING conta').get(id) as { conta: number } | undefined)?.conta ?? null; }
  autorizacoes(conta: number) { return this.db.prepare('SELECT a.id, c.nome, a.escopos, a.criado FROM oauth_autorizacoes a JOIN oauth_clientes c ON c.id = a.cliente WHERE a.conta = ? ORDER BY a.id DESC').all(conta) as { id: number; nome: string; escopos: string; criado: number }[]; }
  guardarToken(token: string, tipo: 'acesso' | 'renovacao', autorizacao: number, escopos: string, expira: number) { this.db.prepare('INSERT INTO oauth_tokens (token, tipo, autorizacao, escopos, expira) VALUES (?, ?, ?, ?, ?)').run(resumo(token), tipo, autorizacao, escopos, expira); }
  token(token: string, tipo: 'acesso' | 'renovacao') {
    return this.db.prepare('SELECT t.autorizacao, t.escopos, t.expira, t.usado, a.conta, a.cliente, a.recurso FROM oauth_tokens t JOIN oauth_autorizacoes a ON a.id = t.autorizacao WHERE t.token = ? AND t.tipo = ?').get(resumo(token), tipo) as { autorizacao: number; escopos: string; expira: number; usado: number; conta: number; cliente: string; recurso: string } | undefined;
  }
  gastarToken(token: string) { this.db.prepare('UPDATE oauth_tokens SET usado = 1 WHERE token = ?').run(resumo(token)); }
  /** Tokens vencidos, ligações sem nenhum token e aplicativos parados há 90 dias sem ninguém ligado. */
  limparOAuth(agora: number) {
    this.db.prepare('DELETE FROM oauth_tokens WHERE expira < ?').run(agora); this.db.prepare('DELETE FROM oauth_autorizacoes WHERE id NOT IN (SELECT autorizacao FROM oauth_tokens)').run();
    this.db.prepare('DELETE FROM oauth_clientes WHERE usado < ? AND id NOT IN (SELECT cliente FROM oauth_autorizacoes)').run(agora - 90 * 86_400_000);
  }

  contaDaChave(chave: string): number | null {
    const r = this.db.prepare('SELECT conta FROM chaves WHERE chave = ?').get(resumo(chave)) as { conta: number } | undefined;
    return r?.conta ?? null;
  }

  // --- personagens --------------------------------------------------------
  carregar(id: number): DadosPersonagem | null {
    const r = this.db.prepare('SELECT dados FROM personagens WHERE id = ?').get(id) as { dados: string } | undefined;
    return r ? JSON.parse(r.dados) : null;
  }
  salvar(d: DadosPersonagem) {
    this.medir(() => this.db.prepare('INSERT OR REPLACE INTO personagens VALUES (?, ?, ?)').run(d.id, JSON.stringify(d), Date.now()));
  }
  comPlanoAtivo(): number[] {
    return (this.db.prepare("SELECT id FROM personagens WHERE json_extract(dados, '$.plano') IS NOT NULL").all() as { id: number }[]).map(r => r.id);
  }
  ranking(): { nome: string; dados: DadosPersonagem }[] {
    return (this.db.prepare('SELECT dados FROM personagens').all() as { dados: string }[]).map(r => {
      const dados = JSON.parse(r.dados) as DadosPersonagem; return { nome: dados.nome, dados };
    });
  }

  // --- mercado ------------------------------------------------------------
  private readonly colunas = 'o.id, o.lado, o.vendedor AS dono, c.nome AS dono_nome, o.item, o.quantidade, o.preco, o.criado, o.vence';
  /** As melhores ofertas de cada item, dos dois lados: vendas da mais barata, encomendas da que paga mais. */
  ofertas(item?: string, porLado = 8): Oferta[] {
    return this.db.prepare(`SELECT * FROM (SELECT ${this.colunas}, ROW_NUMBER() OVER (PARTITION BY o.item, o.lado ORDER BY CASE o.lado WHEN 'venda' THEN o.preco ELSE -o.preco END, o.id) AS ordem
      FROM ofertas o JOIN contas c ON c.id = o.vendedor WHERE ?1 IS NULL OR o.item = ?1) WHERE ordem <= ?2 ORDER BY item, lado DESC, ordem`).all(item ?? null, porLado) as unknown as Oferta[];
  }
  oferta(id: number) { return this.db.prepare(`SELECT ${this.colunas} FROM ofertas o JOIN contas c ON c.id = o.vendedor WHERE o.id = ?`).get(id) as unknown as Oferta | undefined; }
  ofertasDe(conta: number) { return this.db.prepare(`SELECT ${this.colunas} FROM ofertas o JOIN contas c ON c.id = o.vendedor WHERE o.vendedor = ? ORDER BY o.id`).all(conta) as unknown as Oferta[]; }
  vencidas(agora: number) { return this.db.prepare(`SELECT ${this.colunas} FROM ofertas o JOIN contas c ON c.id = o.vendedor WHERE o.vence <= ?`).all(agora) as unknown as Oferta[]; }
  /** Com quem dá para fechar agora, do melhor preço para o pior e, no empate, de quem chegou primeiro. */
  contrapartes(lado: Lado, item: string, preco: number, menos: number): Oferta[] {
    return this.db.prepare(`SELECT ${this.colunas} FROM ofertas o JOIN contas c ON c.id = o.vendedor WHERE o.item = ? AND o.vendedor <> ? AND ${lado === 'venda' ? "o.lado = 'compra' AND o.preco >= ? ORDER BY o.preco DESC" : "o.lado = 'venda' AND o.preco <= ? ORDER BY o.preco"}, o.id`).all(item, menos, preco) as unknown as Oferta[];
  }
  criarOferta(lado: Lado, dono: number, item: string, quantidade: number, preco: number, criado: number, vence: number) {
    return Number(this.db.prepare('INSERT INTO ofertas (lado, vendedor, item, quantidade, preco, criado, vence) VALUES (?, ?, ?, ?, ?, ?, ?)').run(lado, dono, item, quantidade, preco, criado, vence).lastInsertRowid);
  }
  baixarOferta(id: number, quantidade: number) {
    this.db.prepare('DELETE FROM ofertas WHERE id = ? AND quantidade <= ?').run(id, quantidade);
    this.db.prepare('UPDATE ofertas SET quantidade = quantidade - ? WHERE id = ?').run(quantidade, id);
  }
  melhoresPrecos() { return this.db.prepare("SELECT item, lado, CASE lado WHEN 'venda' THEN MIN(preco) ELSE MAX(preco) END AS preco FROM ofertas GROUP BY item, lado").all() as unknown as { item: string; lado: Lado; preco: number }[]; }
  registrarNegocio(item: string, quantidade: number, preco: number, comprador: number, em: number) { this.db.prepare('INSERT INTO negocios (item, quantidade, preco, comprador, em) VALUES (?, ?, ?, ?, ?)').run(item, quantidade, preco, comprador, em); }
  compradoDesde(conta: number, item: string, desde: number) { return (this.db.prepare('SELECT COALESCE(SUM(quantidade), 0) n FROM negocios WHERE comprador = ? AND item = ? AND em > ?').get(conta, item, desde) as { n: number }).n; }
  historico(desde: number) {
    return this.db.prepare(`SELECT item, SUM(quantidade) AS volume, 1.0 * SUM(quantidade * preco) / SUM(quantidade) AS media, (SELECT preco FROM negocios u WHERE u.item = n.item ORDER BY u.id DESC LIMIT 1) AS ultimo
      FROM negocios n WHERE em > ? GROUP BY item`).all(desde) as unknown as { item: string; volume: number; media: number; ultimo: number }[];
  }
  esquecerNegocios(antesDe: number) { this.db.prepare('DELETE FROM negocios WHERE em < ?').run(antesDe); }

  // --- estado global ------------------------------------------------------
  ler<V>(chave: string): V | null {
    const r = this.db.prepare('SELECT valor FROM mundo WHERE chave = ?').get(chave) as { valor: string } | undefined;
    return r ? JSON.parse(r.valor) : null;
  }
  gravar(chave: string, valor: unknown) { this.medir(() => this.db.prepare('INSERT OR REPLACE INTO mundo VALUES (?, ?)').run(chave, JSON.stringify(valor))); }
}
