// Persistência em SQLite (embutido no Node). Personagens são guardados como JSON:
// o mundo vive em memória e o banco é só a cópia durável.
import { DatabaseSync } from 'node:sqlite';
import { randomBytes, scryptSync, timingSafeEqual, createHash } from 'node:crypto';
import type { DadosPersonagem } from './mundo.ts';

export interface Oferta { id: number; vendedor: number; vendedor_nome: string; item: string; quantidade: number; preco: number; criado: number }

const resumo = (s: string) => createHash('sha256').update(s).digest('hex');
const DIAS_SESSAO = 30;

export class Banco {
  private readonly db: DatabaseSync;

  constructor(arquivo: string) {
    this.db = new DatabaseSync(arquivo);
    this.db.exec(`
      PRAGMA journal_mode = WAL;
      PRAGMA foreign_keys = ON;
      CREATE TABLE IF NOT EXISTS contas (
        id INTEGER PRIMARY KEY, nome TEXT NOT NULL UNIQUE COLLATE NOCASE,
        senha TEXT NOT NULL, sal TEXT NOT NULL, criado INTEGER NOT NULL);
      CREATE TABLE IF NOT EXISTS sessoes (
        token TEXT PRIMARY KEY, conta INTEGER NOT NULL REFERENCES contas(id) ON DELETE CASCADE, expira INTEGER NOT NULL);
      CREATE TABLE IF NOT EXISTS chaves (
        conta INTEGER PRIMARY KEY REFERENCES contas(id) ON DELETE CASCADE, chave TEXT NOT NULL UNIQUE, criado INTEGER NOT NULL);
      CREATE TABLE IF NOT EXISTS personagens (
        id INTEGER PRIMARY KEY REFERENCES contas(id) ON DELETE CASCADE, dados TEXT NOT NULL, salvo INTEGER NOT NULL);
      CREATE TABLE IF NOT EXISTS ofertas (
        id INTEGER PRIMARY KEY, vendedor INTEGER NOT NULL REFERENCES contas(id) ON DELETE CASCADE,
        item TEXT NOT NULL, quantidade INTEGER NOT NULL CHECK (quantidade > 0),
        preco INTEGER NOT NULL CHECK (preco > 0), criado INTEGER NOT NULL);
      CREATE TABLE IF NOT EXISTS mundo (chave TEXT PRIMARY KEY, valor TEXT NOT NULL);
    `);
  }

  fechar() { this.db.close(); }

  transacao<R>(f: () => R): R {
    this.db.exec('BEGIN');
    try { const r = f(); this.db.exec('COMMIT'); return r; } catch (e) { this.db.exec('ROLLBACK'); throw e; }
  }

  // --- contas -------------------------------------------------------------
  criarConta(nome: string, senha: string): number | null {
    const sal = randomBytes(16).toString('hex');
    const hash = scryptSync(senha, sal, 32).toString('hex');
    const r = this.db.prepare('INSERT OR IGNORE INTO contas (nome, senha, sal, criado) VALUES (?, ?, ?, ?)').run(nome, hash, sal, Date.now());
    return r.changes ? Number(r.lastInsertRowid) : null;
  }

  conferirSenha(nome: string, senha: string): number | null {
    const c = this.db.prepare('SELECT id, senha, sal FROM contas WHERE nome = ?').get(nome) as { id: number; senha: string; sal: string } | undefined;
    // Calcula o hash mesmo sem conta, para o tempo de resposta não revelar quais nomes existem.
    const hash = scryptSync(senha, c?.sal ?? 'sal-inexistente', 32);
    return c && timingSafeEqual(hash, Buffer.from(c.senha, 'hex')) ? c.id : null;
  }

  nomeDaConta(id: number) { return (this.db.prepare('SELECT nome FROM contas WHERE id = ?').get(id) as { nome: string } | undefined)?.nome; }

  criarSessao(conta: number) {
    const token = randomBytes(32).toString('base64url');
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
    const chave = 'eco_' + randomBytes(24).toString('base64url');
    this.db.prepare('INSERT OR REPLACE INTO chaves VALUES (?, ?, ?)').run(conta, resumo(chave), Date.now());
    return chave;
  }
  revogarChave(conta: number) { this.db.prepare('DELETE FROM chaves WHERE conta = ?').run(conta); }
  temChave(conta: number) { return !!this.db.prepare('SELECT 1 FROM chaves WHERE conta = ?').get(conta); }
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
    this.db.prepare('INSERT OR REPLACE INTO personagens VALUES (?, ?, ?)').run(d.id, JSON.stringify(d), Date.now());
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
  ofertas(item?: string): Oferta[] {
    return this.db.prepare(`SELECT o.*, c.nome AS vendedor_nome FROM ofertas o JOIN contas c ON c.id = o.vendedor
      WHERE ?1 IS NULL OR o.item = ?1 ORDER BY o.item, o.preco, o.id LIMIT 200`).all(item ?? null) as unknown as Oferta[];
  }
  oferta(id: number) {
    return this.db.prepare('SELECT o.*, c.nome AS vendedor_nome FROM ofertas o JOIN contas c ON c.id = o.vendedor WHERE o.id = ?').get(id) as unknown as Oferta | undefined;
  }
  ofertasDe(conta: number) { return (this.db.prepare('SELECT COUNT(*) n FROM ofertas WHERE vendedor = ?').get(conta) as { n: number }).n; }
  criarOferta(vendedor: number, item: string, quantidade: number, preco: number) {
    return Number(this.db.prepare('INSERT INTO ofertas (vendedor, item, quantidade, preco, criado) VALUES (?, ?, ?, ?, ?)').run(vendedor, item, quantidade, preco, Date.now()).lastInsertRowid);
  }
  baixarOferta(id: number, quantidade: number) {
    this.db.prepare('DELETE FROM ofertas WHERE id = ? AND quantidade <= ?').run(id, quantidade);
    this.db.prepare('UPDATE ofertas SET quantidade = quantidade - ? WHERE id = ?').run(quantidade, id);
  }

  // --- estado global ------------------------------------------------------
  ler<V>(chave: string): V | null {
    const r = this.db.prepare('SELECT valor FROM mundo WHERE chave = ?').get(chave) as { valor: string } | undefined;
    return r ? JSON.parse(r.valor) : null;
  }
  gravar(chave: string, valor: unknown) { this.db.prepare('INSERT OR REPLACE INTO mundo VALUES (?, ?)').run(chave, JSON.stringify(valor)); }
}
