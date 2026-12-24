// Grupos: até 5 personagens, jogados por gente ou por agentes, com as mesmas regras.
import type { Banco } from './banco.ts';
import type { Fala, Jogador, Mundo, Resultado } from './mundo.ts';

export const MAX_GRUPO = 5;
const VALIDADE_CONVITE = 120_000, ESPERA_RECUSA = 60_000, PERTO = 20;

export interface Membro { id: number; nome: string }
export interface Grupo { id: number; lider: number; membros: Membro[]; vez: number }

const falha = (erro: string): { ok: false; erro: string } => ({ ok: false, erro });
const igual = (a: string, b: string) => a.toLowerCase() === b.trim().toLowerCase();

export class Grupos {
  private readonly mundo: Mundo;
  private readonly banco: Banco;
  private readonly todos = new Map<number, Grupo>();
  private readonly doPersonagem = new Map<number, Grupo>();
  private readonly convites = new Map<number, Map<number, number>>(); // convidado → quem convidou → validade
  private readonly recusas = new Map<string, number>(); // "quem>convidado" → até quando não pode insistir
  private readonly falas = new Map<number, Fala[]>();
  private proximo = 1;

  constructor(mundo: Mundo, banco: Banco) {
    this.mundo = mundo; this.banco = banco;
    for (const g of banco.ler<Grupo[]>('grupos') ?? []) { this.todos.set(g.id, g); this.proximo = Math.max(this.proximo, g.id + 1); for (const m of g.membros) this.doPersonagem.set(m.id, g); }
  }
  private gravar() { this.banco.gravar('grupos', [...this.todos.values()]); }

  de(p: { d: { id: number } }): Grupo | undefined { return this.doPersonagem.get(p.d.id); }
  /** Membros que estão no mundo agora, inclusive o próprio. */
  presentes(g: Grupo): Jogador[] { return g.membros.map(m => this.mundo.jogadores.get(m.id)).filter(p => p !== undefined); }
  perto(g: Grupo, onde: { x: number; y: number }, dist = PERTO) { return this.presentes(g).filter(p => Math.max(Math.abs(p.x - onde.x), Math.abs(p.y - onde.y)) <= dist); }
  private avisar(g: Grupo, tipo: string, texto: string) { for (const p of this.presentes(g)) { this.mundo.evento(p, tipo, texto); p.sujo = true; } }

  convitesPara(p: Jogador): Membro[] {
    const c = this.convites.get(p.d.id); if (!c) return [];
    for (const [id, ate] of c) if (ate < this.mundo.agora || !this.mundo.jogadores.has(id)) c.delete(id);
    return [...c.keys()].map(id => ({ id, nome: this.mundo.jogadores.get(id)!.d.nome }));
  }

  convidar(p: Jogador, nome: string): Resultado {
    const g = this.de(p), q = [...this.mundo.jogadores.values()].find(j => igual(j.d.nome, nome));
    if (g && g.lider !== p.d.id) return falha('Só quem lidera o grupo pode convidar.');
    if (g && g.membros.length >= MAX_GRUPO) return falha(`O grupo já tem ${MAX_GRUPO} membros.`);
    if (!q) return falha(`${nome} não está no vale agora.`);
    if (q === p) return falha('Você não pode convidar a si mesmo.');
    if (this.mundo.moradores.has(q.d.id)) return falha('Moradores do vale não entram em grupos.');
    if (this.de(q)) return falha(`${q.d.nome} já está em um grupo.`);
    if ((this.recusas.get(`${p.d.id}>${q.d.id}`) ?? 0) > this.mundo.agora) return falha(`${q.d.nome} recusou há pouco. Espere um minuto para convidar de novo.`);
    const atuais = this.convitesPara(q);
    if (atuais.some(c => c.id === p.d.id)) return falha(`${q.d.nome} ainda não respondeu ao seu convite.`);
    if (atuais.length >= 5) return falha(`${q.d.nome} já tem convites demais esperando.`);
    let c = this.convites.get(q.d.id); if (!c) this.convites.set(q.d.id, c = new Map());
    c.set(p.d.id, this.mundo.agora + VALIDADE_CONVITE);
    this.mundo.evento(q, 'convite', `${p.d.nome} convidou você para um grupo.`);
    return { ok: true };
  }

  /** Sem nome, vale o convite mais recente. */
  responder(p: Jogador, aceita: boolean, nome?: string): Resultado {
    const l = this.convitesPara(p), c = nome ? l.find(m => igual(m.nome, nome)) : l.at(-1);
    if (!c) return falha(nome ? `Não há convite de ${nome}.` : 'Não há convites esperando resposta.');
    if (aceita && this.de(p)) return falha('Saia do grupo atual antes de entrar em outro.');
    this.convites.get(p.d.id)!.delete(c.id);
    const quem = this.mundo.jogadores.get(c.id)!;
    if (!aceita) {
      for (const [k, ate] of this.recusas) if (ate <= this.mundo.agora) this.recusas.delete(k);
      this.recusas.set(`${c.id}>${p.d.id}`, this.mundo.agora + ESPERA_RECUSA);
      this.mundo.evento(quem, 'resposta_grupo', `${p.d.nome} recusou o convite.`); return { ok: true }; }
    let g = this.de(quem);
    if (g && g.lider !== c.id) return falha(`${c.nome} não lidera mais um grupo. Peça outro convite.`);
    if (g && g.membros.length >= MAX_GRUPO) return falha('Esse grupo já encheu.');
    if (!g) { g = { id: this.proximo++, lider: c.id, membros: [{ id: c.id, nome: c.nome }], vez: 0 }; this.todos.set(g.id, g); this.doPersonagem.set(c.id, g); }
    g.membros.push({ id: p.d.id, nome: p.d.nome }); this.doPersonagem.set(p.d.id, g); this.convites.delete(p.d.id);
    this.gravar(); this.avisar(g, 'resposta_grupo', `${p.d.nome} entrou no grupo de ${g.membros.find(m => m.id === g.lider)!.nome}.`);
    return { ok: true };
  }

  sair(p: Jogador): Resultado {
    const g = this.de(p); if (!g) return falha('Você não está em um grupo.');
    this.remover(g, p.d.id); this.mundo.evento(p, 'grupo', 'Você saiu do grupo.'); return { ok: true };
  }
  expulsar(p: Jogador, nome: string): Resultado {
    const g = this.de(p); if (!g || g.lider !== p.d.id) return falha('Só quem lidera o grupo pode remover alguém.');
    const m = g.membros.find(q => igual(q.nome, nome)); if (!m) return falha(`${nome} não está no seu grupo.`);
    if (m.id === p.d.id) return falha('Para deixar o grupo, use sair.');
    this.remover(g, m.id); const q = this.mundo.jogadores.get(m.id); if (q) this.mundo.evento(q, 'grupo', 'Você foi removido do grupo.');
    return { ok: true };
  }
  private remover(g: Grupo, id: number) {
    const m = g.membros.find(q => q.id === id)!;
    g.membros = g.membros.filter(q => q !== m); this.doPersonagem.delete(id);
    if (g.membros.length < 2) {
      this.avisar(g, 'grupo', `${m.nome} saiu e o grupo se desfez.`);
      for (const q of g.membros) this.doPersonagem.delete(q.id);
      this.todos.delete(g.id); this.falas.delete(g.id);
    } else {
      if (g.lider === id) g.lider = (this.presentes(g)[0]?.d ?? g.membros[0]).id;
      this.avisar(g, 'grupo', `${m.nome} saiu do grupo. Quem lidera é ${g.membros.find(q => q.id === g.lider)!.nome}.`);
    }
    this.gravar();
  }

  registrarFala(g: Grupo, f: Fala) {
    const l = this.falas.get(g.id) ?? []; l.push(f); if (l.length > 30) l.shift(); this.falas.set(g.id, l);
  }
  falasDe(p: Jogador): Fala[] { const g = this.de(p); return g ? this.falas.get(g.id) ?? [] : []; }
}
