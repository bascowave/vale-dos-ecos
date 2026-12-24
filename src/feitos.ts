// Feitos: conta o que cada personagem fez com as próprias mãos e grava as conquistas. Desligado por padrão (veja CONQUISTAS no servidor).
// Os contadores moram no personagem e são salvos com ele: uma queda desfaz os dois juntos. O desbloqueio mora em tabela própria e nunca é retirado.
// Nada aqui dá ouro, experiência ou item, nem muda os rankings antigos.
import type { DatabaseSync } from 'node:sqlite';
import type { Banco } from './banco.ts';
import {
  CONQUISTAS, FAMILIAS, LUGARES_1, MODOS_CONQUISTA, POR_ID, RARIDADES, REGIOES_1, SEGUNDOS_NO_LUGAR, assinatura, classificarConquistas, dominante, modoDas, pontosDe, rotulo,
  type Conquista, type Desbloqueio, type FiltroRanking, type ModoConquista, type Parcelas, type PosicaoConquistas, type Requisito,
} from './conquistas.ts';
import { CONFIANCA, CRIATURAS, PERICIAS, nivelDoXp, somaDosNiveis, type Pericia } from './conteudo.ts';
import { LUGARES } from './mapa.ts';
import type { Criatura, DadosPersonagem, Jogador, Mundo } from './mundo.ts';

/** 'contar': só os contadores, em silêncio, sem gravar conquista. 'mostrar': tudo no ar. */
export type FaseConquistas = 'contar' | 'mostrar';
export function lerFase(v: string | undefined): FaseConquistas | null {
  if (!v || v === '0') return null; if (v === 'contar') return 'contar'; if (v === '1') return 'mostrar';
  throw new Error(`CONQUISTAS precisa ser 0, contar ou 1, e veio "${v}".`);
}
/** [manual, rotina, agente, misto] */
type Contador = [number, number, number, number];
export interface DadosFeitos {
  v: 1; desde: number; n: Record<string, Contador>;
  base: Record<string, number>;       // o que já estava provado quando a contagem começou
  quadrantes?: string;                // um bit por quadrante, em hexadecimal
  ritmo?: Record<string, [feitos: number, segundos: number]>; // só na contagem silenciosa, para ajustar as metas
  conferido?: number;                 // publicação que já foi conferida com o que havia
  destaque?: string[]; titulo?: string;
}
export interface LinhaConquista { conta: number; id: string; em: number; modo: ModoConquista; modos: string; origem: 'jogo' | 'retroativa'; visto_em: number | null }

export const MINIMO_CRIATURA = 0.1, MINIMO_CHEFE = 0.05; // fração da vida que cada um precisa tirar
export const MASMORRAS_POR_DIA = 2, MAX_DESTAQUE = 3;
const LADO_QUADRANTE = 8, PERTO_DO_CHEFE = 12, TENTAR_DE_NOVO = 5000, PAUSA_DO_RITMO = 5 * 60_000, DIA = 86_400_000, ATIVO = 30 * DIA;
const MODO: Record<string, number> = { h: 0, r: 1, a: 2, x: 3 };
const DA_CASA = CONFIANCA.at(-1)!.pontos;
const total = (c?: readonly number[]) => (c ? c.reduce((s, v) => s + v, 0) : 0);

// ===== resultado de eventos e masmorras =====================================
/** Uma participação já encerrada. A chave (ocorrencia, conta) é única na origem: repetir o aviso não soma de novo. */
export interface ResultadoOcorrencia { ocorrencia: string; modelo: string; categoria: string; conta: number; em: number; elegivel: boolean; venceu: boolean; modos: { h?: number; r?: number; a?: number } }
export interface FonteOcorrencias { de(conta: number): ResultadoOcorrencia[] }
/** Lê as tabelas da frente de eventos (ocorrencias e participacoes). Sem elas, não há resultado nenhum. */
export function fonteDoBanco(db: DatabaseSync): FonteOcorrencias {
  const existe = () => (db.prepare("SELECT COUNT(*) n FROM sqlite_master WHERE type = 'table' AND name IN ('ocorrencias', 'participacoes')").get() as { n: number }).n === 2;
  let tem = false;
  return {
    de(conta) {
      if (!(tem ||= existe())) return [];
      const l = db.prepare(`SELECT p.ocorrencia, p.conta, p.elegivel, p.modos, o.modelo, o.categoria, o.estado, COALESCE(o.fim, o.inicio) AS em FROM participacoes p JOIN ocorrencias o ON o.id = p.ocorrencia
        WHERE p.conta = ? AND o.estado IN ('concluida', 'fracassada')`).all(conta) as { ocorrencia: string; conta: number; elegivel: number; modos: string; modelo: string; categoria: string; estado: string; em: number }[];
      return l.map(({ estado, elegivel, modos, ...r }) => { let m = {}; try { m = JSON.parse(modos) ?? {}; } catch { /* sem parcelas: fica misto */ } return { ...r, elegivel: !!elegivel, venceu: estado === 'concluida', modos: m }; });
    },
  };
}
/** Só participação elegível vale. Vitória: elegível e vencida. Masmorra: até 2 por dia, e a tentativa vale mesmo perdendo. */
export function contarOcorrencias(l: ResultadoOcorrencia[]): Record<string, Contador> {
  const n: Record<string, Contador> = {}, vistas = new Set<string>(), porDia = new Map<string, number>();
  for (const o of [...l].sort((a, b) => a.em - b.em)) {
    if (!o.elegivel || vistas.has(o.ocorrencia)) continue; vistas.add(o.ocorrencia);
    const p = [o.modos.h ?? 0, o.modos.r ?? 0, o.modos.a ?? 0], m = MODO[dominante(p, total(p)) ?? 'x'], somar = (k: string) => { (n[k] ??= [0, 0, 0, 0])[m]++; };
    if (o.categoria !== 'masmorra') { if (o.venceu) somar('evento:' + o.modelo); continue; }
    somar('tentativa:' + o.modelo); if (!o.venceu) continue;
    const dia = `${o.modelo}|${Math.floor(o.em / DIA)}`, q = (porDia.get(dia) ?? 0) + 1; porDia.set(dia, q); if (q <= MASMORRAS_POR_DIA) somar('masmorra:' + o.modelo);
  }
  return n;
}

// ===== leitura dos contadores ===============================================
/** O que tem prova de antes da contagem: níveis, capítulos, confiança e contratos entregues. */
const COM_PROVA = [...Object.keys(PERICIAS).map(k => 'nivel:' + k), 'soma', 'capitulo', 'casa', 'contrato'];
function provado(d: DadosPersonagem, chave: string): number | null {
  if (chave.startsWith('nivel:')) return nivelDoXp(d.xp[chave.slice(6) as Pericia] ?? 0);
  if (chave === 'soma') return somaDosNiveis(d.xp);
  if (chave === 'contrato') return d.historia?.contratos ?? 0;
  if (chave === 'capitulo') return Object.values(d.quadros ?? {}).reduce((s, q) => s + q.missao, 0);
  if (chave === 'casa') return Object.values(d.quadros ?? {}).filter(q => q.confianca >= DA_CASA).length;
  return null;
}
const inteiro = (v: unknown): v is number => Number.isSafeInteger(v) && (v as number) >= 0;
/** Garante o registro no personagem. Repetir não muda nada; o que estiver corrompido sai, o resto fica. */
export function iniciarFeitos(d: DadosPersonagem, agora: number): DadosFeitos {
  const f = d.feitos;
  if (!f || typeof f !== 'object' || f.v !== 1 || !f.n || typeof f.n !== 'object') {
    if (f) console.warn(`Conta ${d.id}: registro de feitos ilegível, recomeçado.`);
    return d.feitos = { v: 1, desde: agora, n: {}, base: Object.fromEntries(COM_PROVA.map(k => [k, provado(d, k)!])) };
  }
  for (const [k, c] of Object.entries(f.n)) if (!Array.isArray(c) || c.length !== 4 || !c.every(inteiro)) { delete f.n[k]; console.warn(`Conta ${d.id}: contador ${k.slice(0, 40)} inválido, retirado.`); }
  f.base ??= {}; return f;
}

interface Vivo { tem: Map<string, LinhaConquista>; fracao: Map<string, number>; pendentes: Map<string, { em: number; retro: boolean }>; quadrante: number; ultimo: { chave: string; em: number } | null }
interface Luta { golpes: Map<number, Contador>; desde: number; cairam: Set<number> }
export interface Progresso { fracao: number; valores: number[]; parcelas: Parcelas }

export class Feitos {
  readonly fase: FaseConquistas;
  /** Quando a contagem começou neste servidor e quando as conquistas foram publicadas. */
  readonly inicio: { desde: number; publicado: number | null; regras: Record<string, string> };
  private readonly mundo: Mundo;
  private readonly banco: Banco;
  private readonly db: DatabaseSync;
  private readonly recursos = new Set<Requisito>();
  private fonte: FonteOcorrencias | null = null;
  private readonly ocorrencias = new Map<number, Record<string, Contador>>();
  private visiveis: Conquista[] = [];
  private porChave = new Map<string, Conquista[]>();
  private readonly suspensas = new Set<string>(); // publicadas com outra meta
  private readonly vivos = new WeakMap<Jogador, Vivo>();
  private readonly lutas = new WeakMap<Criatura, Luta>();
  private readonly chegaram = new Set<Jogador>();
  private readonly aGravar = new Set<Jogador>();
  private readonly ausentes: { conta: number; chaves: string[]; modo: number }[] = []; // quem mereceu e já tinha saído do vale
  private tentarEm = 0;
  private lista: { em: number; velha: boolean; todos: Desbloqueio[]; nomes: Map<number, string>; ativos: number; porId: Map<string, number>; prontas: Map<string, PosicaoConquistas[]> } | null = null;

  constructor(mundo: Mundo, banco: Banco, fase: FaseConquistas) {
    this.mundo = mundo; this.banco = banco; this.db = banco.db; this.fase = fase;
    // Ligado a "contas", nunca a "personagens": salvar um personagem troca a linha dele e levaria o histórico junto.
    this.db.exec(`CREATE TABLE IF NOT EXISTS conquistas (
      conta INTEGER NOT NULL REFERENCES contas(id) ON DELETE CASCADE, id TEXT NOT NULL, em INTEGER NOT NULL, modo TEXT NOT NULL, modos TEXT NOT NULL,
      origem TEXT NOT NULL CHECK (origem IN ('jogo', 'retroativa')), visto_em INTEGER, PRIMARY KEY (conta, id)) WITHOUT ROWID`);
    const salvo = banco.ler<Feitos['inicio']>('conquistas');
    this.inicio = { desde: salvo?.desde ?? mundo.agora, publicado: salvo?.publicado ?? (fase === 'mostrar' ? mundo.agora : null), regras: salvo?.regras ?? {} };
    this.recalcular();
  }
  get mostra() { return this.fase === 'mostrar'; }

  /** Uma linha na integração: a frente de eventos entrega os resultados e diz o que está no ar. */
  ligarOcorrencias(fonte: FonteOcorrencias, recursos: Requisito[]) { this.fonte = fonte; for (const r of recursos) this.recursos.add(r); this.ocorrencias.clear(); this.recalcular(); for (const p of this.mundo.jogadores.values()) this.chegaram.add(p); }
  /** Avisar ao fechar uma ocorrência. A conta sai da tabela, então chamar duas vezes, ou depois de reiniciar, dá no mesmo. */
  aoConcluir(conta: number) { this.ocorrencias.delete(conta); const p = this.mundo.jogadores.get(conta); if (p) this.chegaram.add(p); }

  private recalcular() {
    this.visiveis = CONQUISTAS.filter(c => c.situacao === 'ativa' && (!c.requer || this.recursos.has(c.requer))); this.suspensas.clear();
    if (this.mostra) for (const c of this.visiveis) {
      const antes = this.inicio.regras[c.id]; this.inicio.regras[c.id] ??= assinatura(c);
      if (antes && antes !== assinatura(c)) { this.suspensas.add(c.id); console.error(`Conquista ${c.id}: a meta mudou depois de publicada. Ninguém novo a recebe; aposente-a e crie outra com id novo.`); }
    }
    this.porChave = new Map(); for (const c of this.visiveis) if (!this.suspensas.has(c.id)) for (const k of new Set(c.partes.flatMap(p => p.chaves))) this.porChave.set(k, [...(this.porChave.get(k) ?? []), c]);
    this.banco.gravar('conquistas', this.inicio);
  }

  /** Antes de uma operação que pode ser desfeita (Mundo.atomico): devolve como voltar atrás. Os contadores ficam com a foto do personagem. */
  foto(contas: number[]): () => void {
    const antes = [...new Set(contas)].flatMap(id => { const p = this.mundo.jogadores.get(id); if (!p) return []; const v = this.vivos.get(p); return [{ p, v: v && { ...v, tem: new Map(v.tem), fracao: new Map(v.fracao), pendentes: new Map(v.pendentes) }, chegou: this.chegaram.has(p), grava: this.aGravar.has(p) }]; }), fora = this.ausentes.length;
    return () => {
      for (const { p, v, chegou, grava } of antes) { if (v) this.vivos.set(p, v); else this.vivos.delete(p); this.chegaram[chegou ? 'add' : 'delete'](p); this.aGravar[grava ? 'add' : 'delete'](p); this.ocorrencias.delete(p.d.id); }
      this.ausentes.length = fora;
    };
  }

  // ===== o que o mundo avisa ================================================
  /** Entrou no vale. A conferência espera o fim do tick: no começo do servidor, os moradores ainda não foram marcados. */
  entrou(p: Jogador) { if (p.d.feitos) iniciarFeitos(p.d, this.mundo.agora); this.chegaram.add(p); }
  /** Uma coleta tirada do ponto de recurso, antes da mochila: o que cai no chão e é recolhido não passa aqui de novo. */
  coletou(p: Jogador, tipo: string, unidades: number, onde: { x: number; y: number }) {
    const f = this.dados(p); if (!f) return; this.somar(p, f, 'acao:' + tipo, 1); this.somar(p, f, 'coleta:' + tipo, unidades); this.naRegiao(p, f, onde);
  }
  fabricou(p: Jogador, item: string) { const f = this.dados(p); if (f) this.somar(p, f, 'feito:' + item, 1); }
  contrato(p: Jogador, tamanho: number) { const f = this.dados(p); if (!f) return; this.somar(p, f, 'contrato', 1); if (tamanho === 2) this.somar(p, f, 'contrato:folego', 1); }
  capitulo(p: Jogador) { const f = this.dados(p); if (f) this.somar(p, f, 'capitulo', 1); }
  confianca(p: Jogador, antes: number, depois: number) { if (antes >= DA_CASA || depois < DA_CASA) return; const f = this.dados(p); if (f) this.somar(p, f, 'casa', 1); }
  subiu(p: Jogador, per: Pericia) { if (!this.dados(p)) return; this.conferir(p, 'nivel:' + per); this.conferir(p, 'soma'); }
  /** Um segundo de presença, de quem está de pé. Vale o raio do lugar, sem a folga que o mapa usa para escrever o nome. */
  permaneceu(p: Jogador) {
    const f = this.dados(p); if (!f) return;
    for (const l of LUGARES) if (LUGARES_1.includes(l.id) && Math.hypot(l.x - p.x, l.y - p.y) <= l.raio && total(f.n['lugar:' + l.id]) < SEGUNDOS_NO_LUGAR) this.somar(p, f, 'lugar:' + l.id, 1);
  }
  pisou(p: Jogador) {
    const lado = Math.ceil(this.mundo.mapa.lado / LADO_QUADRANTE), q = ((p.y / LADO_QUADRANTE) | 0) * lado + ((p.x / LADO_QUADRANTE) | 0), v = this.vivo(p); if (v.quadrante === q) return; v.quadrante = q;
    const f = this.dados(p); if (!f) return; const vazio = '0'.repeat(Math.ceil(lado * lado / 4)); let h = f.quadrantes ?? vazio; if (!/^[0-9a-f]+$/.test(h) || h.length < vazio.length) h = h.replace(/[^0-9a-f]/g, '0').padEnd(vazio.length, '0');
    const i = q >> 2, bit = 1 << (q & 3), d = parseInt(h[i], 16); if (d & bit) return;
    f.quadrantes = h.slice(0, i) + (d | bit).toString(16) + h.slice(i + 1); this.somar(p, f, 'quadrante', 1);
  }
  /** Cada golpe, com quem estava no comando naquele instante. Criatura de evento fica com o motor dos eventos. */
  feriu(p: Jogador, c: Criatura, dano: number) {
    if (c.evento || this.mundo.moradores.has(p.d.id)) return;
    const l = this.luta(c); let g = l.golpes.get(p.d.id); if (!g || c.danos.get(p.d.id) === dano) l.golpes.set(p.d.id, g = [0, 0, 0, 0]); // primeiro golpe desta luta: o que havia era de outra
    g[MODO[this.mundo.controle(p)]] += dano;
  }
  caiu(p: Jogador) {
    for (const c of this.mundo.criaturas) if (CRIATURAS[c.tipo]?.chefe && c.lutaDesde && !c.renasceEm && (c.danos.has(p.d.id) || c.alvo === p || Math.max(Math.abs(c.x - p.x), Math.abs(c.y - p.y)) <= PERTO_DO_CHEFE)) this.luta(c).cairam.add(p.d.id);
  }
  /** Antes de o mundo limpar a luta. Vale o dano de cada um, esteja no vale ou não; grupo não empresta crédito. */
  abateu(c: Criatura) {
    const def = CRIATURAS[c.tipo], l = this.luta(c); if (c.evento) return;
    for (const [conta, dano] of c.danos) {
      if (dano / def.vida < (def.chefe ? MINIMO_CHEFE : MINIMO_CRIATURA) - 1e-9 || this.mundo.moradores.has(conta)) continue;
      const g = l.golpes.get(conta) ?? [0, 0, 0, 0], modo = MODO[dominante(g, dano) ?? 'x'], inteira = total(g) === dano; // registro partido (servidor reiniciou no meio): não dá para dizer que não caiu
      const chaves = def.chefe ? ['vitoria:' + c.tipo, ...(inteira && !l.cairam.has(conta) ? ['de_pe:' + c.tipo] : [])] : ['abate:' + c.tipo];
      const regiao = REGIOES_1.find(id => { const q = LUGARES.find(o => o.id === id)!; return Math.hypot(q.x - c.x, q.y - c.y) <= q.raio; }); if (regiao) chaves.push('regiao:' + regiao);
      const p = this.mundo.jogadores.get(conta), f = p && this.dados(p);
      if (p && f) for (const k of chaves) this.somar(p, f, k, 1, modo); else this.ausentes.push({ conta, chaves, modo });
    }
    this.lutas.delete(c);
  }
  private luta(c: Criatura): Luta {
    let l = this.lutas.get(c); if (!l) this.lutas.set(c, l = { golpes: new Map(), desde: c.lutaDesde, cairam: new Set() });
    if (c.lutaDesde && l.desde !== c.lutaDesde) { l.desde = c.lutaDesde; l.cairam.clear(); } return l;
  }
  private naRegiao(p: Jogador, f: DadosFeitos, o: { x: number; y: number }) { const l = LUGARES.find(q => REGIOES_1.includes(q.id) && Math.hypot(q.x - o.x, q.y - o.y) <= q.raio); if (l) this.somar(p, f, 'regiao:' + l.id, 1); }

  // ===== contas =============================================================
  private dados(p: Jogador): DadosFeitos | null { return this.mundo.moradores.has(p.d.id) ? null : p.d.feitos?.v === 1 ? p.d.feitos : iniciarFeitos(p.d, this.mundo.agora); }
  private vivo(p: Jogador): Vivo {
    let v = this.vivos.get(p); if (!v) this.vivos.set(p, v = { tem: this.mostra ? this.gravadas(p.d.id) : new Map(), fracao: new Map(), pendentes: new Map(), quadrante: -1, ultimo: null }); return v;
  }
  private somar(p: Jogador, f: DadosFeitos, chave: string, q: number, modo = MODO[this.mundo.controle(p)]) {
    (f.n[chave] ??= [0, 0, 0, 0])[modo] += q;
    if (this.mostra) this.conferir(p, chave); else if (/^(coleta|abate|feito):/.test(chave)) this.medirRitmo(p, f, chave, q);
  }
  /** Tempo entre dois feitos iguais e seguidos, com viagem e descanso no meio. É a base para ajustar as metas antes de publicar. */
  private medirRitmo(p: Jogador, f: DadosFeitos, chave: string, q: number) {
    const v = this.vivo(p), u = v.ultimo, t = this.mundo.agora; v.ultimo = { chave, em: t }; if (u?.chave !== chave || t - u.em > PAUSA_DO_RITMO) return;
    const r = ((f.ritmo ??= {})[chave] ??= [0, 0]); r[0] += q; r[1] = Math.round((r[1] + (t - u.em) / 1000) * 100) / 100;
  }
  private deOcorrencias(conta: number) {
    let o = this.ocorrencias.get(conta); if (!o) { if (this.ocorrencias.size > 2000) this.ocorrencias.clear(); this.ocorrencias.set(conta, o = this.fonte ? contarOcorrencias(this.fonte.de(conta)) : {}); } return o;
  }
  /** Quanto há de uma chave, repartido por modo. */
  private parcelas(d: DadosPersonagem, chave: string): Parcelas {
    if (/^(evento|masmorra|tentativa):/.test(chave)) return [...(this.deOcorrencias(d.id)[chave] ?? [0, 0, 0, 0]), 0];
    const c = d.feitos?.n[chave] ?? [0, 0, 0, 0], valor = provado(d, chave); if (valor === null) return [...c, 0];
    if (chave !== 'soma' && !chave.startsWith('nivel:')) return [...c, Math.max(0, valor - total(c))];
    // Nível: quem estava no comando quando a experiência veio, na mesma conta do ranking por modo.
    const pers = chave === 'soma' ? Object.keys(PERICIAS) as Pericia[] : [chave.slice(6) as Pericia], xp = pers.reduce((s, k) => s + (d.xp[k] ?? 0), 0), m = (['h', 'r', 'a'] as const).map(k => pers.reduce((s, q) => s + (d.xpModo?.[k]?.[q] ?? 0), 0));
    return [m[0], m[1], m[2], 0, Math.max(0, xp - total(m))];
  }
  private valor(d: DadosPersonagem, chave: string) { return provado(d, chave) ?? (/^(evento|masmorra|tentativa):/.test(chave) ? total(this.deOcorrencias(d.id)[chave]) : total(d.feitos?.n[chave])); }
  private fracao(d: DadosPersonagem, c: Conquista) { let s = 0; for (const p of c.partes) { let v = 0; for (const k of p.chaves) v += this.valor(d, k); s += v >= p.meta ? 1 : v / p.meta; } return s === c.partes.length ? 1 : Math.min(s / c.partes.length, 1 - 1e-12); }
  progresso(d: DadosPersonagem, c: Conquista): Progresso {
    const valores = c.partes.map(p => p.chaves.reduce((s, k) => s + this.valor(d, k), 0)), parcelas: Parcelas = [0, 0, 0, 0, 0];
    for (const p of c.partes) { const l = p.chaves.map(k => this.parcelas(d, k)), t = l.reduce((s, q) => s + total(q), 0); if (t) for (let i = 0; i < 5; i++) parcelas[i] += l.reduce((s, q) => s + q[i], 0) / t / c.partes.length; }
    return { fracao: this.fracao(d, c), valores, parcelas };
  }
  /** Um fato mexeu nesta chave: vê só as conquistas ligadas a ela. */
  private conferir(p: Jogador, chave: string) {
    if (!this.mostra) return; const v = this.vivo(p);
    for (const c of this.porChave.get(chave) ?? []) {
      if (v.tem.has(c.id) || v.pendentes.has(c.id)) continue; const f = this.fracao(p.d, c), antes = v.fracao.get(c.id); v.fracao.set(c.id, f);
      if (f >= 1) { v.pendentes.set(c.id, { em: this.mundo.agora, retro: false }); this.aGravar.add(p); continue; }
      if (antes !== undefined && c.raridade && c.raridade !== 'comum') for (const m of [0.9, 0.5]) if (antes < m && f >= m) { this.mundo.evento(p, 'conquista_progresso', `${c.nome}: ${m * 100}% do caminho.`); break; }
    }
  }
  /** Tudo contra tudo, ao entrar: completa o que faltar gravar e, na primeira vez, reconhece o que tem prova antiga. */
  private conferirTudo(p: Jogador) {
    const f = this.dados(p); if (!f || !this.mostra) return; const v = this.vivo(p), primeira = f.conferido !== this.inicio.publicado;
    for (const c of this.visiveis) {
      if (this.suspensas.has(c.id) || v.tem.has(c.id) || v.pendentes.has(c.id)) continue; const q = this.fracao(p.d, c); v.fracao.set(c.id, q); if (q < 1) continue;
      // Todos os que já tinham direito recebem a data da publicação: quem entrou primeiro no dia não passa na frente.
      const retro = c.partes.every(s => s.chaves.reduce((t, k) => t + (f.base[k] ?? 0), 0) >= s.meta); v.pendentes.set(c.id, { em: primeira ? this.inicio.publicado! : this.mundo.agora, retro }); this.aGravar.add(p);
    }
    f.conferido = this.inicio.publicado!;
  }

  // ===== gravação ===========================================================
  private gravadas(conta: number) { return new Map((this.db.prepare('SELECT * FROM conquistas WHERE conta = ?').all(conta) as unknown as LinhaConquista[]).map(l => [l.id, l])); }
  /** Fim do tick, fora de qualquer outra transação. Se a gravação falhar, tudo continua na fila e o jogo segue. */
  fechar() {
    for (const p of this.chegaram) if (this.mundo.jogadores.get(p.d.id) === p) this.conferirTudo(p); this.chegaram.clear();
    if ((!this.aGravar.size && !this.ausentes.length) || this.mundo.agora < this.tentarEm) return;
    for (let i = this.ausentes.length - 1; i >= 0; i--) { // voltou antes da gravação: conta nele
      const a = this.ausentes[i], p = this.mundo.jogadores.get(a.conta), f = p && this.dados(p); if (p && f) { this.ausentes.splice(i, 1); for (const k of a.chaves) this.somar(p, f, k, 1, a.modo); }
    }
    const novas = new Map<Jogador, LinhaConquista[]>(); let n = 0;
    try {
      this.banco.transacao(() => {
        for (const p of this.aGravar) {
          const agora = this.mundo.jogadores.get(p.d.id); if (agora && agora !== p) continue; // saiu e voltou: a entrada confere de novo
          const l: LinhaConquista[] = []; for (const [id, q] of this.vivo(p).pendentes) { const linha = this.inserir(p.d, id, q.em, q.retro); if (linha) l.push(linha); }
          novas.set(p, l); if (agora) this.banco.salvar(p.d);
        }
        const fora = Map.groupBy(this.ausentes, a => a.conta);
        for (const [conta, l] of fora) {
          const d = this.banco.carregar(conta); if (!d) continue; const f = iniciarFeitos(d, this.mundo.agora);
          for (const a of l) for (const k of a.chaves) (f.n[k] ??= [0, 0, 0, 0])[a.modo]++;
          if (this.mostra && f.conferido === this.inicio.publicado) { const tem = this.gravadas(conta); for (const c of new Set(l.flatMap(a => a.chaves).flatMap(k => this.porChave.get(k) ?? []))) if (!tem.has(c.id) && this.inserir(d, c.id, this.mundo.agora, false)) n++; }
          this.banco.salvar(d);
        }
      });
    } catch (e) { this.tentarEm = this.mundo.agora + TENTAR_DE_NOVO; console.error('Conquistas: a gravação falhou; tentando de novo em instantes.', e); return; }
    this.tentarEm = 0; this.aGravar.clear(); this.ausentes.length = 0;
    for (const [p, l] of novas) { const v = this.vivo(p); v.pendentes.clear(); for (const q of l) v.tem.set(q.id, q); n += l.length; if (l.length) this.anunciar(p, l.map(q => POR_ID.get(q.id)!)); }
    if (n && this.lista) this.lista.velha = true;
  }
  /** Confere de novo na hora de gravar: uma operação desfeita não deixa conquista para trás. Devolve a linha só se ela é nova. */
  private inserir(d: DadosPersonagem, id: string, em: number, retro: boolean): LinhaConquista | null {
    const c = POR_ID.get(id)!, q = this.progresso(d, c); if (q.fracao < 1) return null;
    const l: LinhaConquista = { conta: d.id, id, em, modo: retro ? 's' : modoDas(q.parcelas), modos: JSON.stringify(q.parcelas.map(v => Math.round(v * 1000) / 1000)), origem: retro ? 'retroativa' : 'jogo', visto_em: null };
    return this.db.prepare('INSERT OR IGNORE INTO conquistas (conta, id, em, modo, modos, origem) VALUES (?, ?, ?, ?, ?, ?)').run(l.conta, l.id, l.em, l.modo, l.modos, l.origem).changes ? l : null;
  }
  /** Um aviso só, mesmo que venham várias juntas. */
  private anunciar(p: Jogador, l: Conquista[]) {
    const peso = (c: Conquista) => pontosDe(c), o = [...l].sort((a, b) => peso(b) - peso(a)), c = o[0];
    this.mundo.evento(p, 'conquista', o.length === 1 ? `${c.raridade ? `Conquista ${RARIDADES[c.raridade].nome.toLowerCase()}` : 'Marca'}: ${c.nome}.` : `${o.length} conquistas novas: ${o.slice(0, 3).map(q => q.nome).join(', ')}${o.length > 3 ? ` e mais ${o.length - 3}` : ''}.`);
    if (this.mundo.jogadores.get(p.d.id) === p && o.some(q => q.raridade === 'epica')) this.mundo.efeitos.push({ x: p.x, y: p.y, f: { k: 'conquista', i: p.id } });
  }

  // ===== leitura para tela, perfil, ranking e MCP ===========================
  /** Obtida nunca some do perfil, mesmo aposentada ou com o conteúdo desligado. Oculta que ninguém obteve não aparece. */
  private daPessoa(tem: Map<string, LinhaConquista>) { return [...this.visiveis, ...CONQUISTAS.filter(c => tem.has(c.id) && !this.visiveis.includes(c))]; }
  catalogo() {
    const v = new Set(this.visiveis);
    return {
      familias: FAMILIAS, raridades: RARIDADES, modos: MODOS_CONQUISTA, desde: this.inicio.desde, total: this.visiveis.filter(c => c.raridade).length,
      conquistas: CONQUISTAS.filter(c => v.has(c) || c.situacao === 'aposentada').map(c => ({ id: c.id, familia: c.familia, cartao: c.cartao, cartaoNome: c.cartaoNome, icone: c.icone, raridade: c.raridade, edicao: c.edicao, nome: c.nome, texto: c.texto, titulo: c.titulo ?? null, aposentada: c.situacao === 'aposentada', partes: c.partes.map(p => ({ nome: c.partes.length > 1 ? rotulo(p.chaves[0]) : '', meta: p.meta })) })),
    };
  }
  pessoal(p: Jogador) {
    const v = this.vivo(p), d = p.d, f = this.dados(p), l = this.daPessoa(v.tem), raras = this.contagem();
    const dela = l.filter(c => v.tem.has(c.id) && c.raridade);
    return {
      total: dela.length, disponiveis: l.filter(c => c.raridade).length, pontos: dela.reduce((s, c) => s + pontosDe(c), 0), desde: f?.desde ?? this.inicio.desde, novas: [...v.tem.values()].filter(q => q.visto_em === null).length,
      destaque: (f?.destaque ?? []).filter(id => v.tem.has(id)), titulo: f?.titulo && v.tem.has(f.titulo) ? f.titulo : null,
      itens: Object.fromEntries(l.map(c => {
        const t = v.tem.get(c.id), q = this.progresso(d, c), pct = raras.ativos ? Math.round(1000 * (raras.porId.get(c.id) ?? 0) / raras.ativos) / 10 : 0;
        return [c.id, { fracao: t ? 1 : Math.floor(q.fracao * 1000) / 1000, valores: q.valores, modos: q.parcelas.map(x => Math.round(x * 100)), pct, tem: t ? { em: t.em, modo: t.modo, origem: t.origem, nova: t.visto_em === null } : null }];
      })),
    };
  }
  marcarVistas(p: Jogador) { this.db.prepare('UPDATE conquistas SET visto_em = ? WHERE conta = ? AND visto_em IS NULL').run(this.mundo.agora, p.d.id); for (const l of this.vivo(p).tem.values()) l.visto_em ??= this.mundo.agora; }
  /** Insígnias em destaque e título. Só entra o que a pessoa tem. */
  enfeitar(p: Jogador, m: { destaque?: string[]; titulo?: string | null }): { ok: true } | { ok: false; erro: string } {
    const f = this.dados(p), tem = this.vivo(p).tem; if (!f || !this.mostra) return { ok: false, erro: 'Conquistas estão desligadas neste servidor.' };
    if (m.destaque && (m.destaque.length > MAX_DESTAQUE || new Set(m.destaque).size !== m.destaque.length || !m.destaque.every(id => tem.has(id)))) return { ok: false, erro: `Escolha até ${MAX_DESTAQUE} insígnias suas para o destaque.` };
    if (m.titulo && !(tem.has(m.titulo) && POR_ID.get(m.titulo)?.titulo)) return { ok: false, erro: 'Você ainda não tem esse título.' };
    if (m.destaque) f.destaque = [...m.destaque]; if (m.titulo) f.titulo = m.titulo; else if (m.titulo === null) delete f.titulo;
    p.sujo = true; this.banco.salvar(p.d); return { ok: true };
  }
  /** O que qualquer um vê no perfil. */
  ficha(conta: number, d: DadosPersonagem) {
    if (!this.mostra || this.mundo.moradores.has(conta)) return {}; const p = this.mundo.jogadores.get(conta), tem = p ? this.vivo(p).tem : this.gravadas(conta), dela = [...tem.keys()].map(id => POR_ID.get(id)).filter(c => c !== undefined);
    const mostrar = (id: string) => { const c = POR_ID.get(id)!; return { id, nome: c.nome, raridade: c.raridade, icone: c.icone }; }, t = d.feitos?.titulo;
    return { conquistas: { total: dela.filter(c => c.raridade).length, pontos: dela.reduce((s, c) => s + pontosDe(c), 0), desde: d.feitos?.desde ?? this.inicio.desde, destaque: (d.feitos?.destaque ?? []).filter(id => tem.has(id) && POR_ID.has(id)).map(mostrar), titulo: t && tem.has(t) ? POR_ID.get(t)?.titulo ?? null : null } };
  }
  /** Ler a tabela inteira junto com o jogo custa caro: vale por 30 s; com desbloqueio novo, por 5 s. */
  private contagem() {
    const t = this.mundo.agora; if (this.lista && t - this.lista.em < (this.lista.velha ? 5000 : 30_000)) return this.lista;
    const fora = this.mundo.moradores, todos = (this.db.prepare('SELECT conta, id, em, modo FROM conquistas').all() as unknown as Desbloqueio[]).filter(l => !fora.has(l.conta));
    const nomes = new Map((this.db.prepare('SELECT id, nome FROM contas').all() as { id: number; nome: string }[]).map(c => [c.id, c.nome])), ativos = new Set((this.db.prepare('SELECT id FROM personagens WHERE salvo > ?').all(t - ATIVO) as { id: number }[]).map(q => q.id).filter(id => !fora.has(id)));
    const porId = new Map<string, number>(); for (const l of todos) if (ativos.has(l.conta)) porId.set(l.id, (porId.get(l.id) ?? 0) + 1);
    return this.lista = { em: t, velha: false, todos, nomes, ativos: ativos.size, porId, prontas: new Map<string, PosicaoConquistas[]>() };
  }
  ranking(f: FiltroRanking, conta?: number | null) {
    const c = this.contagem(), chave = [f.ordem, f.modo, f.familia, f.raridade].join(); const l = c.prontas.get(chave) ?? classificarConquistas(c.todos, c.nomes, f); c.prontas.set(chave, l); // cada filtro é classificado uma vez por leitura
    const publica = ({ conta: _, ...p }: PosicaoConquistas) => p, eu = l.find(p => p.conta === conta);
    return { linhas: l.slice(0, 20).map(publica), total: l.length, voce: eu ? publica(eu) : null, desde: this.inicio.desde };
  }
}
