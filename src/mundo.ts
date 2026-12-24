// Simulação autoritativa do vale. Ninguém fora deste arquivo altera o estado do jogo.
// Todo o tempo vem de `this.agora`, então os testes podem acelerar o relógio.
import {
  CONSERTO, CRIATURAS, DESGASTE_CRITICO, DESGASTE_PESA, DURA_GOLPES, DURA_NO_CHAO, MAX_NO_CHAO, ESPACOS_COFRE, ESPACOS_MOCHILA, ESPACOS_POR_ALFORJE, ITENS, PERDA_MORTE, PATENTES, PERICIAS, PERICIA_DO_SLOT, PRECO_ALFORJES, RECEITAS, RECURSOS,
  nivelDoXp, patenteDaSoma, somaDosNiveis, type Pericia, type Slot,
} from './conteudo.ts';
import { LUGARES, Mapa, type Estrutura } from './mapa.ts';
import { aparenciaDe, lerAparencia, type Aparencia } from './aparencia.ts';
import type { Banco } from './banco.ts';
import { SUSSURROS } from './falas.ts';
import { Grupos, type Grupo } from './grupos.ts';
import { Mercado } from './mercado.ts';
import type { XpPorModo } from './ranking.ts';
import { Contratos, type Contrato, type Quadro } from './contratos.ts';
import { INSTINTOS_PADRAO, descreverPasso, prepararPlano, type Atividade, type EstadoPlano, type Guarda, type Instintos, type Plano } from './plano.ts';
import { conferirSequencia, guardavel, type Conferido } from './conferencia.ts';
import { Feitos, fonteDoBanco, type DadosFeitos, type FaseConquistas } from './feitos.ts';
import { MODELOS, ficha, type ModeloId } from './ocorrencias.ts';
import { inicioDoDia } from './eco.ts';
import { Eventos } from './eventos.ts';
import { Premios } from './premios.ts';

export const TICK = 50;
const PASSO = 200, PASSO_DIAGONAL = 300, GOLPE = 1200, GOLPE_CRIATURA = 1600;
const ALCANCE_X = 25, ALCANCE_Y = 17, BLOCO = 16;
const REACAO = 350; // quanto o piloto demora a perceber um golpe anunciado: não reage melhor que uma pessoa atenta
const DESCANSA_ABAIXO = 0.55;
const COLEIRA = 14, VISAO_CRIATURA = 4;
const LIMITE_AUSENCIA = Number(process.env.LIMITE_AUSENCIA_H ?? 12) * 3_600_000;
const AGENTE_PRESENTE = 180_000;
const RETOMAR_CHEFE = 60_000; // depois de reiniciar, tempo para voltar à luta antes de o chefe se recuperar
const VOLTA_DO_HUMANO = 60_000; // queda de rede ou página recarregada: o Eco espera isto antes de retomar o controle

export interface Balanco { desde: number; itens: Record<string, number>; xp: Partial<Record<Pericia, number>>; ouro: number; abates: Record<string, number>; mortes: number; avisos?: string[] }

/** O que o personagem já fez na vida, para o perfil. Contas antigas começam a contar da primeira vez que entram. */
export interface Historia extends Balanco { contratos: number; missoes?: number }
/** O que qualquer jogador pode ver de outro: nada de ouro, mochila ou lugar. */
export interface Perfil {
  id: string; nome: string; frase: string; aparencia: Aparencia; equipado: Partial<Record<Slot, string>>; criado: number; niveis: Record<Pericia, number>; patente: number | null; controle: string | null;
  titulo?: string; vidaMaxima: number; ataque: number; defesa: number; historia: { desde: number; abates: Record<string, number>; mortes: number; contratos: number; missoes: number; coletados: number };
  conquistas?: { total: number; pontos: number; desde: number; destaque: { id: string; nome: string; raridade: string | null; icone: string }[]; titulo: string | null };
}

/** Itens no chão, à espera do dono. Só ele vê e pega: não há roubo nem troca sem a taxa do mercado. `largado` só volta à mochila se pedirem. */
export interface Monte { id: number; item: string; n: number; x: number; y: number; ate: number; largado?: boolean }

export const PRIMEIROS = ['andar', 'coletar', 'rotina', 'contrato'] as const;
export type PrimeiroPasso = (typeof PRIMEIROS)[number];
export interface DadosPersonagem {
  id: number; nome: string; x: number; y: number; vida: number; ouro: number; aparencia: Aparencia; criado: number;
  xp: Record<Pericia, number>; mochila: Record<string, number>; cofre: Record<string, number>;
  equipado: Partial<Record<Slot, string>>; contratos: Contrato[]; proximoContrato: number; quadros?: Record<string, Quadro>;
  grimorio: Record<string, Plano>; plano: EstadoPlano | null; instintos: Instintos;
  interrompido?: EstadoPlano | null; // o que uma tarefa breve deixou esperando
  agentePermitido: boolean; ausencia: Balanco | null; ultimaPresenca: number; alforjes?: number;
  frase?: string; historia?: Historia; primeiros?: PrimeiroPasso[] | null; // null ou ausente: já fez todos, dispensou ou é de antes da lista
  xpModo?: XpPorModo; // conta a partir de quando os rankings por modo surgiram
  chao?: Monte[]; proximoMonte?: number;
  feitos?: DadosFeitos; // contadores das conquistas (feitos.ts)
  fragmentos?: number; titulos?: string[]; titulo?: string; // de eventos: saldo próprio, fora da mochila, para não ir ao mercado nem sumir ao voltar de versão
  desgaste?: Record<string, number>; // 0 a 100 por tipo de peça, para trocar de cópia não zerar
}

export interface Evento { seq: number; t: number; tipo: string; texto: string }
export interface Fala { t: number; de: string; id: number; agente: boolean; texto: string; grupo?: number }

interface Corpo { id: string; x: number; y: number; bloco: number; versao: number; json: string }

export interface Criatura extends Corpo {
  classe: 'c'; tipo: string; vida: number; origemX: number; origemY: number; alvo: Jogador | null;
  livreEm: number; golpeEm: number; renasceEm: number; dur: number; danos: Map<number, number>; voltando: boolean;
  aviso: { x: number; y: number; raio: number; desde: number; fim: number } | null; pancadaEm: number; lutaDesde: number; trocaEm: number; invocou: number; furioso: boolean;
  vidaMax: number; recuperaEm: number;
  evento?: string; // ocorrência a que pertence: só toca em quem se inscreveu, não renasce e não vale para contratos nem ranking
  meta?: { x: number; y: number }; rota?: number[];
}
/** O que um chefe guarda para continuar de onde estava depois de reiniciar. */
interface ChefeSalvo { vida: number; renasceEm: number; danos: [number, number][]; luta: number; invocou: number; furioso: boolean }
export interface NoRecurso extends Corpo { classe: 'r'; tipo: string; cargas: number; renasceEm: number }

export interface Jogador extends Corpo {
  classe: 'j'; d: DadosPersonagem; dur: number;
  livreEm: number; golpeEm: number; comerEm: number; combateEm: number; renasceEm: number; regenEm: number;
  direcao: { x: number; y: number } | null;
  rota: number[] | null; rotaPara: string; rotaEm: number;
  foco: { tipo: 'coletar' | 'atacar' | 'pegar'; id: string; auto?: boolean } | null; // auto: revide, sem ninguém ter mandado
  ordemEm: number; // última ordem do humano
  progresso: { tipo: 'coletar' | 'fabricar'; item: string; fim: number; dur: number } | null;
  agressor: Criatura | null; fuga: boolean; descansando: boolean; guardando: boolean; esperaAte: number;
  evitar: Map<string, number>;
  veneno: { dano: number; restam: number; em: number; de: string } | null;
  conexoes: number; agenteEm: number; assumido: boolean; soltaEm: number; // soltaEm: quando o controle volta ao Eco se o humano não reconectar; 0 = não está contando
  eventos: Evento[]; ouvintes: Set<(e: Evento) => void>;
  relogio: number; // última vez que o tempo do plano foi contado
  balanco: Balanco; sujo: boolean; falouEm: number; avisoChaoEm: number;
  recentes: Plano[]; // últimos planos iniciados, para salvar no grimório depois de ver que funcionaram
}
export type Entidade = Jogador | Criatura | NoRecurso;
export interface Efeito { x: number; y: number; f: Record<string, unknown> }

export type Resultado<V = unknown> = { ok: true; valor?: V; avisos?: string[] } | { ok: false; erro: string };
const falha = (erro: string): { ok: false; erro: string } => ({ ok: false, erro });

/** Ganhos em uma frase, para o diário. */
const rendeu = (b: Balanco) => {
  const l = [...Object.entries(b.itens).map(([k, n]) => `${n}× ${ITENS[k].nome}`), ...Object.entries(b.xp).map(([k, n]) => `${n} de experiência em ${PERICIAS[k as Pericia]}`)]; if (b.ouro) l.push(`${b.ouro > 0 ? '+' : ''}${b.ouro} de ouro`);
  return l.length ? `: ${l.join(', ')}` : '';
};
export const contar = (m: Record<string, number>) => { let n = 0; for (const k in m) n += m[k]; return n; };
const novoBalanco = (desde: number): Balanco => ({ desde, itens: {}, xp: {}, ouro: 0, abates: {}, mortes: 0 });
const FERRAMENTA_DA_PERICIA: Partial<Record<Pericia, Slot>> = { corte: 'machado', mineracao: 'picareta', pesca: 'vara', coleta: 'foice' };
const chebyshev = (a: { x: number; y: number }, b: { x: number; y: number }) => Math.max(Math.abs(a.x - b.x), Math.abs(a.y - b.y));
const VIGIA = 9;               // casas em volta da toca de uma criatura agressiva onde ela pode alcançar alguém: o passeio dela mais a visão
const MAX_RECUOS = 3;          // recuos da guarda até o plano ser dado como inviável
const SEM_ALVO = 5 * 60_000;   // tempo procurando um alvo seguro até desistir
export const tempoCurto = (ms: number) => (ms < 90_000 ? `${Math.round(ms / 1000)} s` : ms < 5_400_000 ? `${Math.round(ms / 60_000)} min` : `${(ms / 3_600_000).toFixed(1).replace('.', ',')} h`);

/** Ao carregar: o que não é contagem válida de um item que existe sai. Conta em ordem passa sem mudança; o que sair fica no log, para dar para conferir com o backup. */
function sanear(d: DadosPersonagem) {
  const conta = (n: unknown) => Number.isSafeInteger(n) && (n as number) > 0;
  const saiu: string[] = [];
  if (!Number.isFinite(d.ouro)) { saiu.push(`ouro ${d.ouro}`); d.ouro = 0; }
  for (const m of [d.mochila, d.cofre]) for (const k of Object.keys(m)) if (!Object.hasOwn(ITENS, k) || !conta(m[k])) { saiu.push(`${k.slice(0, 40)} ${m[k]}`); delete m[k]; }
  if (d.chao) d.chao = d.chao.filter(s => { const ok = Object.hasOwn(ITENS, s.item) && conta(s.n); if (!ok) saiu.push(`chão: ${String(s.item).slice(0, 40)} ${s.n}`); return ok; });
  if (saiu.length) console.warn(`Conta ${d.id}: valores inválidos retirados ao carregar: ${saiu.join(', ')}`);
}

export class Mundo {
  readonly mapa: Mapa;
  readonly banco: Banco;
  agora: number;
  readonly jogadores = new Map<number, Jogador>();
  readonly criaturas: Criatura[] = [];
  readonly criaturasEvento: Criatura[] = []; // separadas: contratos, caça, guarda e listas só enxergam as de cima
  private readonly chefes: Criatura[] = [];
  readonly recursos = new Map<string, NoRecurso>();
  readonly entidades = new Map<string, Entidade>();
  readonly moradores = new Set<number>();
  readonly grupos: Grupos;
  readonly mercado: Mercado;
  readonly contratos: Contratos;
  readonly feitos: Feitos | null; // null: CONQUISTAS desligado
  readonly premios: Premios;
  readonly eventos: Eventos | null; // null: EVENTOS desligado
  readonly falas: Fala[] = [];
  efeitos: Efeito[] = [];
  private readonly avisos = new Set<Criatura>(); // quem está com um golpe em área anunciado
  readonly aoFalar = new Set<(f: Fala) => void>();
  private readonly blocos = new Map<number, Set<Entidade>>();
  private readonly porTipo = new Map<string, NoRecurso[]>();
  private readonly demanda: Record<string, { fator: number; em: number }>;
  private readonly estrutura: Record<Estrutura['tipo'], Estrutura>;
  private readonly sorte: () => number;
  private seq: number; // parte do relógio, para os ids dos eventos continuarem crescendo depois de reiniciar
  private versoes = 1;
  private salvarEm = 0;
  private sussurroEm = 0;
  falhas = 0; // passos de personagem ou criatura que terminaram em erro
  private readonly calados = new Map<string, number>(); // quem já teve o erro registrado há pouco

  private retidos: { p: Jogador; tipo: string; texto: string }[] | null = null; // avisos de uma operação que ainda pode ser desfeita
  private readonly caixaDia = new Map<string, [number, number]>(); // ouro criado e destruído desde a última gravação

  constructor(banco: Banco, opcoes: { agora?: number; sorte?: () => number; seed?: number; eventos?: boolean; conquistas?: FaseConquistas | null } = {}) {
    this.banco = banco;
    this.agora = opcoes.agora ?? Date.now();
    this.seq = this.agora; this.sorte = opcoes.sorte ?? Math.random;
    this.mapa = new Mapa(opcoes.seed);
    this.estrutura = Object.fromEntries(this.mapa.estruturas.filter(e => !e.quadro).map(e => [e.tipo, e])) as Record<Estrutura['tipo'], Estrutura>;
    this.demanda = banco.ler('demanda') ?? {};
    this.grupos = new Grupos(this, banco);
    this.mercado = new Mercado(this, banco);
    this.contratos = new Contratos(this, this.sorte);
    this.feitos = opcoes.conquistas ? new Feitos(this, banco, opcoes.conquistas) : null;
    this.mapa.recursos.forEach((p, n) => {
      const r: NoRecurso = { ...this.corpo('r' + n, p.x, p.y), classe: 'r', tipo: p.tipo, cargas: RECURSOS[p.tipo].cargas, renasceEm: 0 };
      this.recursos.set(r.id, r); this.por(r);
      this.porTipo.set(p.tipo, [...(this.porTipo.get(p.tipo) ?? []), r]);
    });
    const salvos = banco.ler<Record<string, ChefeSalvo>>('chefes') ?? {};
    this.mapa.criaturas.forEach((p, n) => {
      const c = this.criar('c' + n, p.tipo, p.x, p.y, CRIATURAS[p.tipo].vida); c.livreEm = this.agora + this.sorte() * 4000;
      if (CRIATURAS[p.tipo].chefe) { this.chefes.push(c); if (Object.hasOwn(salvos, p.tipo)) this.restaurarChefe(c, salvos[p.tipo]); }
      this.criaturas.push(c); this.por(c);
    });
    this.premios = new Premios(this, banco); this.eventos = opcoes.eventos ? new Eventos(this, banco, this.sorte) : null;
    if (this.feitos) { // o resultado vale mesmo com os eventos desligados depois: a tabela é a prova
      this.feitos.ligarOcorrencias(fonteDoBanco(banco.db), this.eventos ? ['eventos'] : []); this.eventos?.aoTerminar.add(conta => this.feitos!.aoConcluir(conta));
    }
    for (const id of banco.comPlanoAtivo()) this.entrar(id);
  }
  private criar(id: string, tipo: string, x: number, y: number, vida: number): Criatura {
    return {
      ...this.corpo(id, x, y), classe: 'c', tipo, vida, vidaMax: vida, origemX: x, origemY: y,
      alvo: null, livreEm: this.agora, golpeEm: 0, renasceEm: 0, dur: 0, danos: new Map(), voltando: false,
      aviso: null, pancadaEm: 0, lutaDesde: 0, trocaEm: 0, invocou: 0, furioso: false, recuperaEm: 0,
    };
  }
  /** Reiniciar não pode reviver um chefe abatido nem apagar uma luta em curso. */
  private restaurarChefe(c: Criatura, s: ChefeSalvo) {
    const def = CRIATURAS[c.tipo];
    if (s.renasceEm > this.agora) { c.vida = 0; c.renasceEm = Math.min(s.renasceEm, this.agora + def.renasce * 1.15); return; }
    if (s.renasceEm || !(s.vida > 0 && s.vida < c.vidaMax)) return;
    c.vida = s.vida; c.danos = new Map(s.danos); c.invocou = s.invocou; c.furioso = s.furioso; c.lutaDesde = this.agora - s.luta; c.pancadaEm = this.agora + 3000;
    c.recuperaEm = this.agora + RETOMAR_CHEFE; // se ninguém voltar à luta, ele se recupera como sempre
  }
  private salvarChefes() {
    this.banco.gravar('chefes', Object.fromEntries(this.chefes.map(c => [c.tipo, { vida: c.vida, renasceEm: c.renasceEm, danos: [...c.danos], luta: c.lutaDesde ? this.agora - c.lutaDesde : 0, invocou: c.invocou, furioso: c.furioso } satisfies ChefeSalvo])));
  }

  private proximaDeEvento = 0;
  /** Põe no vale uma criatura de evento. Ela some com `remover`; nunca renasce. */
  surgir(tipo: string, x: number, y: number, evento: string, vida: number): Criatura {
    const c = this.criar('e' + ++this.proximaDeEvento, tipo, x, y, vida); c.evento = evento; c.pancadaEm = this.agora + 3000; c.livreEm = this.agora + 800;
    this.criaturasEvento.push(c); this.por(c); return c;
  }
  remover(c: Criatura) {
    this.avisos.delete(c); c.aviso = null; c.alvo = null; c.vida = 0; this.tirar(c);
    const n = this.criaturasEvento.indexOf(c); if (n >= 0) this.criaturasEvento.splice(n, 1);
  }

  // ===== espaço ============================================================
  private corpo(id: string, x: number, y: number): Corpo { return { id, x, y, bloco: -1, versao: 0, json: '' }; }
  private blocoDe(x: number, y: number) { return ((y / BLOCO) | 0) * 100 + ((x / BLOCO) | 0); }
  private por(e: Entidade) { this.entidades.set(e.id, e); this.reposicionar(e); }
  private tirar(e: Entidade) { this.blocos.get(e.bloco)?.delete(e); this.entidades.delete(e.id); }
  private reposicionar(e: Entidade) {
    const b = this.blocoDe(e.x, e.y);
    if (b !== e.bloco) {
      this.blocos.get(e.bloco)?.delete(e);
      let s = this.blocos.get(b); if (!s) this.blocos.set(b, s = new Set());
      s.add(e); e.bloco = b;
    }
    this.mudou(e);
  }
  mudou(e: Entidade) { e.versao = ++this.versoes; e.json = ''; }

  *vizinhos(x: number, y: number, ax = ALCANCE_X, ay = ALCANCE_Y): Generator<Entidade> {
    const x0 = Math.max(0, (x - ax) / BLOCO | 0), x1 = (x + ax) / BLOCO | 0, y0 = Math.max(0, (y - ay) / BLOCO | 0), y1 = (y + ay) / BLOCO | 0;
    for (let by = y0; by <= y1; by++) for (let bx = x0; bx <= x1; bx++) {
      for (const e of this.blocos.get(by * 100 + bx) ?? []) if (Math.abs(e.x - x) <= ax && Math.abs(e.y - y) <= ay) yield e;
    }
  }

  /** Estado público (o que qualquer cliente pode ver), serializado uma só vez por mudança. */
  publico(e: Entidade): string {
    if (e.json) return e.json;
    let o: Record<string, unknown>;
    if (e.classe === 'r') o = { i: e.id, k: 'r', t: e.tipo, x: e.x, y: e.y, g: e.cargas > 0 ? 1 : 0 };
    else if (e.classe === 'c') o = { i: e.id, k: 'c', t: e.tipo, x: e.x, y: e.y, d: e.dur, v: e.vida, m: e.vidaMax, ...(e.evento ? { ev: 1 } : {}) };
    else {
      o = {
        i: e.id, k: 'j', n: e.d.nome, x: e.x, y: e.y, d: e.dur, v: Math.ceil(e.d.vida), m: this.vidaMaxima(e), l: this.nivel(e, 'combate'), r: this.patente(e.d),
        c: this.controle(e), a: e.d.aparencia, q: [e.d.equipado.arma ?? '', e.d.equipado.armadura ?? ''],
        z: e.progresso ? (e.progresso.tipo === 'fabricar' ? 'oficio' : RECURSOS[(this.entidades.get(e.foco?.id ?? '') as NoRecurso | undefined)?.tipo ?? '']?.pericia ?? 'coleta') : '',
      };
    }
    return (e.json = JSON.stringify(o));
  }

  // ===== atributos =========================================================
  nivel(p: Jogador, per: Pericia) { return nivelDoXp(p.d.xp[per]); }
  /** Índice em PATENTES. Moradores não têm patente nem entram nos rankings. */
  patente(d: DadosPersonagem) { return this.moradores.has(d.id) ? null : patenteDaSoma(somaDosNiveis(d.xp)); }
  vidaMaxima(p: Jogador) { return 40 + 8 * this.nivel(p, 'combate'); }
  ataque(p: Jogador) { return 4 + 1.1 * this.nivel(p, 'combate') + (ITENS[p.d.equipado.arma ?? '']?.ataque ?? 0) * this.estado(p, 'arma'); }
  defesa(p: Jogador) { return 0.5 * this.nivel(p, 'combate') + (ITENS[p.d.equipado.armadura ?? '']?.defesa ?? 0) * this.estado(p, 'armadura'); }
  /** Quanto a peça ainda rende: inteira até DESGASTE_PESA, depois cai aos poucos até metade, quando quebra. */
  private estado(p: Jogador, s: Slot) { return 1 - 0.5 * Math.max(0, (p.d.desgaste?.[p.d.equipado[s] ?? ''] ?? 0) - DESGASTE_PESA) / (100 - DESGASTE_PESA); }
  /** Só peças fabricadas (com nível exigido) se gastam: o equipamento de quem começa não dá trabalho. */
  private gastar(p: Jogador, s: Slot) {
    const k = p.d.equipado[s]; if (!k || !ITENS[k].nivel) return;
    const m = (p.d.desgaste ??= {}), antes = m[k] ?? 0, depois = antes + 100 / DURA_GOLPES;
    if (depois > 100 - 1e-6) { this.quebrar(p, s, k); return; }
    m[k] = depois;
    if (antes < DESGASTE_PESA && depois >= DESGASTE_PESA) this.evento(p, 'aviso', `Desgaste: ${ITENS[k].nome} já rende menos. Conserte na forja antes que quebre.`);
    else if (antes < DESGASTE_CRITICO && depois >= DESGASTE_CRITICO) this.evento(p, 'aviso', `${ITENS[k].nome} está para quebrar! Conserte na forja.`);
  }
  /** A peça se perde. Se houver outra que sirva na mochila, a melhor entra no lugar: ninguém fica de mãos vazias no meio da luta. */
  private quebrar(p: Jogador, s: Slot, k: string) {
    delete p.d.equipado[s]; delete p.d.desgaste![k];
    const forca = (i: string) => (ITENS[i].ataque ?? 0) + (ITENS[i].defesa ?? 0) + (ITENS[i].rapidez ?? 0);
    const reserva = Object.keys(p.d.mochila).filter(i => ITENS[i].slot === s).sort((a, b) => forca(b) - forca(a)).find(i => this.equipar(p, i).ok);
    const texto = `${ITENS[k].nome} quebrou por falta de conserto.${reserva ? ` No lugar, da mochila: ${ITENS[reserva].nome}.` : ''}`;
    this.evento(p, 'aviso', texto); if (p.d.ausencia) p.d.ausencia.avisos = [...(p.d.ausencia.avisos ?? []), texto].slice(-10);
    p.sujo = true; this.mudou(p);
  }
  /** Conserta as peças equipadas com ao menos `minimo`% de desgaste, da mais gasta para a menos, até onde o ouro der. */
  private consertar(p: Jogador, minimo: number) {
    let total = 0; const gasto = (k: string) => p.d.desgaste?.[k] ?? 0;
    for (const k of Object.values(p.d.equipado).filter(k => gasto(k) >= minimo).sort((a, b) => gasto(b) - gasto(a))) { const custo = this.precoConserto(p, k); if (p.d.ouro < custo) continue; total += custo; p.d.ouro -= custo; delete p.d.desgaste![k]; }
    if (total) { p.d.ouro += total; this.gastarOuro(p, total, 'conserto'); this.evento(p, 'oficio', `Equipamento consertado por ${total} de ouro.`); this.mudou(p); }
    else this.evento(p, 'aviso', `Faltou ouro para o conserto (${this.custoConserto(p)}).`);
    p.sujo = true;
  }
  private precoConserto(p: Jogador, k: string) { return Math.ceil(ITENS[k].preco * CONSERTO * (p.d.desgaste?.[k] ?? 0) / 100); }
  custoConserto(p: Jogador) { return Object.values(p.d.equipado).reduce((s, k) => s + this.precoConserto(p, k), 0); }
  private golpe(ataque: number, defesa: number) { return Math.max(1, Math.round(ataque * (0.75 + this.sorte() * 0.5) * 100 / (100 + defesa * 4))); }

  /** Quem está no comando, visível para todos: 'h' humano, 'r' rotina do próprio humano, 'a' agente de IA, 'm' morador do servidor. */
  controle(p: Jogador): 'h' | 'r' | 'a' | 'm' {
    if (this.moradores.has(p.d.id)) return 'm';
    const e = p.d.plano;
    if (e?.situacao === 'rodando') return e.origem === 'agente' ? 'a' : 'r';
    return !p.assumido && p.agenteEm > 0 && this.agora - p.agenteEm < 60_000 ? 'a' : 'h';
  }

  // ===== entrada e saída ===================================================
  entrar(conta: number, aparencia?: Aparencia): Jogador | null {
    const ja = this.jogadores.get(conta); if (ja) return ja;
    let d = this.banco.carregar(conta);
    if (!d) {
      const nome = this.banco.nomeDaConta(conta); if (!nome) return null;
      d = {
        id: conta, nome, x: this.mapa.nascimento.x, y: this.mapa.nascimento.y, vida: 48, ouro: 15, aparencia: aparencia ?? aparenciaDe(conta), criado: this.agora,
        xp: Object.fromEntries(Object.keys(PERICIAS).map(k => [k, 0])) as Record<Pericia, number>,
        mochila: { pao: 3 }, cofre: {}, equipado: { arma: 'espada_treino' }, contratos: [], proximoContrato: 1, grimorio: {},
        plano: null, instintos: { ...INSTINTOS_PADRAO }, agentePermitido: true, ausencia: null, ultimaPresenca: this.agora, primeiros: [],
      };
    }
    sanear(d); d.aparencia = lerAparencia(d.aparencia); d.historia ??= { ...novoBalanco(this.agora), contratos: 0 };
    d.instintos = { ...INSTINTOS_PADRAO, ...d.instintos }; // contas antigas ganham os instintos novos
    for (const k in d.desgaste) if (d.desgaste[k] >= 100) d.desgaste[k] = DESGASTE_CRITICO; // de quando peça gasta não quebrava: dá tempo de chegar à forja
    if (d.vida <= 0 || !this.mapa.livre(d.x, d.y)) { d.x = this.mapa.nascimento.x; d.y = this.mapa.nascimento.y; }
    const p: Jogador = {
      ...this.corpo('j' + conta, d.x, d.y), classe: 'j', d, dur: 0, livreEm: 0, golpeEm: 0, comerEm: 0, combateEm: 0, renasceEm: 0, regenEm: this.agora + 1000,
      direcao: null, rota: null, rotaPara: '', rotaEm: 0, foco: null, ordemEm: 0, progresso: null, agressor: null, fuga: false, descansando: false, guardando: false, esperaAte: 0,
      evitar: new Map(), veneno: null, conexoes: 0, agenteEm: 0, eventos: [], ouvintes: new Set(),
      // O servidor reiniciou com o humano no comando: vale a mesma espera de quem perdeu a conexão.
      assumido: d.plano?.situacao === 'pausado' && d.plano.origem === 'agente', soltaEm: d.plano?.situacao === 'pausado' ? this.agora + VOLTA_DO_HUMANO : 0,
      relogio: this.agora, balanco: novoBalanco(this.agora), sujo: true, falouEm: 0, avisoChaoEm: 0, recentes: d.plano ? [d.plano.plano] : [],
    };
    if (d.vida <= 0) d.vida = this.vidaMaxima(p);
    this.contratos.renovar(p);
    this.jogadores.set(conta, p); this.por(p);
    this.feitos?.entrou(p);
    return p;
  }

  /** Troca o visual ou a frase do perfil. Não interrompe o que o personagem está fazendo. */
  personalizar(p: Jogador, m: { aparencia?: Aparencia; frase?: string }) {
    if (m.aparencia) p.d.aparencia = m.aparencia;
    if (m.frase !== undefined) p.d.frase = m.frase.replace(/[\p{C}]/gu, ' ').trim().slice(0, 80);
    p.sujo = true; this.mudou(p); this.banco.salvar(p.d);
  }

  perfil(nome: string): Perfil | null {
    const conta = this.banco.contaPorNome(nome); if (conta === null) return null;
    const p = this.jogadores.get(conta), d = p?.d ?? this.banco.carregar(conta); if (!d) return null;
    const j = p ?? { d } as Jogador, h = d.historia; // as contas de atributos só olham para os dados
    return {
      id: 'j' + conta, nome: d.nome, frase: d.frase ?? '', aparencia: lerAparencia(d.aparencia), equipado: d.equipado, criado: d.criado, controle: p ? this.controle(p) : null,
      niveis: Object.fromEntries(Object.entries(d.xp).map(([k, xp]) => [k, nivelDoXp(xp)])) as Record<Pericia, number>, patente: this.patente(d), ...(d.titulo ? { titulo: d.titulo } : {}),
      vidaMaxima: this.vidaMaxima(j), ataque: Math.round(this.ataque(j)), defesa: Math.round(this.defesa(j)),
      historia: { desde: h?.desde ?? this.agora, abates: h?.abates ?? {}, mortes: h?.mortes ?? 0, contratos: h?.contratos ?? 0, missoes: h?.missoes ?? 0, coletados: contar(h?.itens ?? {}) },
      ...this.feitos?.ficha(conta, d),
    };
  }

  conectar(p: Jogador): Balanco | null {
    p.conexoes++; p.soltaEm = 0; p.d.ultimaPresenca = this.agora; p.sujo = true;
    if (p.conexoes > 1) return null;
    const a = p.d.ausencia; p.d.ausencia = null;
    return a;
  }

  desconectar(p: Jogador) {
    p.conexoes = Math.max(0, p.conexoes - 1);
    if (p.conexoes) return;
    p.direcao = null; p.d.ultimaPresenca = this.agora;
    p.d.ausencia = novoBalanco(this.agora);
    if (p.assumido || p.d.plano?.situacao === 'pausado') p.soltaEm = this.agora + VOLTA_DO_HUMANO;
    this.banco.salvar(p.d);
  }
  /** O humano saiu no comando e não voltou a tempo: o Eco segue o plano. */
  private soltar(p: Jogador) {
    p.soltaEm = 0; this.retomar(p);
    if (p.d.ausencia) p.d.ausencia.avisos = [...(p.d.ausencia.avisos ?? []), 'Você saiu no comando e não voltou em 1 minuto: seu Eco retomou o controle.'].slice(-10);
  }

  /** Tira do vale um personagem do servidor que não existe mais. O que é dele fica guardado. */
  retirar(id: number) {
    const p = this.jogadores.get(id); if (!p) return;
    this.encerrarPlano(p, 'parado', 'Deixou a estrada.'); this.banco.salvar(p.d); this.tirar(p); this.jogadores.delete(id); this.esquecer(p);
  }
  private podeSair(p: Jogador) {
    if (p.conexoes || p.soltaEm || p.ouvintes.size || p.renasceEm || this.agora - p.agenteEm < AGENTE_PRESENTE || this.agora - p.combateEm < 10_000) return false;
    if (!p.d.plano) return true;
    if (this.agora - Math.max(p.d.ultimaPresenca, p.agenteEm) < LIMITE_AUSENCIA) return false;
    p.d.interrompido = null; this.encerrarPlano(p, 'parado', 'O Eco descansou: limite de tempo sem ninguém por perto.');
    return true;
  }

  salvarTudo() {
    const medido = [...this.caixaDia], dia = inicioDoDia(this.agora);
    this.banco.transacao(() => {
      for (const p of this.jogadores.values()) this.banco.salvar(p.d);
      this.banco.gravar('demanda', this.demanda); this.salvarChefes(); this.eventos?.salvar();
      for (const [k, [criado, destruido]] of medido) { const [origem, morador] = k.split('|'); this.banco.somarEconomia(dia, origem, morador === '1', criado, destruido); }
    });
    this.caixaDia.clear();
  }

  /** Tudo ou nada, no banco e na memória: se a gravação falhar, volta o que mudou em quem está no vale, e os avisos nem saem. */
  atomico<R>(contas: number[], f: () => R): R {
    const antes = [...new Set(contas)].flatMap(id => {
      const p = this.jogadores.get(id); if (!p) return [];
      const { ouro, vida, mochila, cofre, xp, xpModo, contratos, proximoContrato, quadros, fragmentos, titulos, titulo, ausencia, historia, feitos } = p.d;
      return [{ p, d: structuredClone({ ouro, vida, mochila, cofre, xp, xpModo, contratos, proximoContrato, quadros, fragmentos, titulos, titulo, ausencia, historia, feitos }), balanco: structuredClone(p.balanco), plano: p.d.plano, ganhos: structuredClone(p.d.plano?.ganhos) }];
    }), caixa = new Map([...this.caixaDia].map(([k, v]) => [k, [...v] as [number, number]])), efeitos = this.efeitos.length, desfazer = this.feitos?.foto(contas);
    const avisos: NonNullable<typeof this.retidos> = this.retidos = [];
    let r: R;
    try { r = this.banco.transacao(f); } catch (e) {
      for (const { p, d, balanco, plano, ganhos } of antes) { Object.assign(p.d, d); p.balanco = balanco; if (plano) plano.ganhos = ganhos; p.sujo = true; this.mudou(p); }
      this.caixaDia.clear(); for (const [k, v] of caixa) this.caixaDia.set(k, v); this.efeitos.length = efeitos; desfazer?.(); throw e;
    } finally { this.retidos = null; }
    for (const a of avisos) this.evento(a.p, a.tipo, a.texto);
    return r;
  }

  // ===== eventos ===========================================================
  evento(p: Jogador, tipo: string, texto: string) {
    if (this.retidos) { this.retidos.push({ p, tipo, texto }); return; }
    const e: Evento = { seq: ++this.seq, t: this.agora, tipo, texto };
    p.eventos.push(e); if (p.eventos.length > 80) p.eventos.shift();
    for (const f of [...p.ouvintes]) f(e);
  }
  efeito(e: { x: number; y: number }, f: Record<string, unknown>) { this.efeitos.push({ x: e.x, y: e.y, f }); }
  /** Marca um dos primeiros passos de quem acabou de chegar. */
  primeiro(p: Jogador, passo: PrimeiroPasso) {
    const l = p.d.primeiros; if (!l || l.includes(passo)) return;
    l.push(passo); p.sujo = true;
    if (l.length === PRIMEIROS.length) { p.d.primeiros = null; this.evento(p, 'primeiros', 'Primeiros passos completos. Daqui em diante, o vale é seu.'); }
  }
  private anotar(p: Jogador, f: (b: Balanco) => void) { f(p.balanco); if (p.d.ausencia) f(p.d.ausencia); if (p.d.historia) f(p.d.historia); const e = p.d.plano; if (e?.situacao === 'rodando') f(e.ganhos ??= novoBalanco(this.agora)); }
  tomarBalanco(p: Jogador) { const b = p.balanco; p.balanco = novoBalanco(this.agora); return b; }

  ganharXp(p: Jogador, per: Pericia, xp: number, modo = this.controle(p)) {
    const antes = this.nivel(p, per), patente = this.patente(p.d); p.d.xp[per] += Math.round(xp);
    if (modo !== 'm') { const m = ((p.d.xpModo ??= {})[modo] ??= {}); m[per] = (m[per] ?? 0) + Math.round(xp); }
    this.anotar(p, b => { b.xp[per] = (b.xp[per] ?? 0) + Math.round(xp); });
    const depois = this.nivel(p, per);
    if (depois > antes) {
      if (per === 'combate') p.d.vida = this.vidaMaxima(p);
      this.contratos.renovar(p); // nível novo pode preencher quadros que estavam sem pedido ao alcance
      this.efeito(p, { k: 'nivel', i: p.id, p: PERICIAS[per], n: depois });
      this.evento(p, 'nivel', `${PERICIAS[per]} subiu para o nível ${depois}.`);
      const nova = this.patente(p.d); if (nova !== null && nova !== patente) this.evento(p, 'patente', `Nova patente: ${PATENTES[nova].nome}!`);
      this.feitos?.subiu(p, per);
      this.mudou(p);
    }
    p.sujo = true;
  }
  /** Ouro novo no vale. `origem` alimenta a medida diária, que diz se um prêmio está pesando na economia. */
  ganharOuro(p: Jogador, n: number, origem: string) { if (n) { p.d.ouro += n; this.anotar(p, b => { b.ouro += n; }); this.medirOuro(p, origem, n); p.sujo = true; } }
  /** Ouro que sai do vale de vez. */
  gastarOuro(p: Jogador, n: number, origem: string) { if (n) { p.d.ouro -= n; this.anotar(p, b => { b.ouro -= n; }); this.medirOuro(p, origem, -n); p.sujo = true; } }
  medirOuro(p: Jogador | null, origem: string, n: number) {
    const k = `${origem}|${p && this.moradores.has(p.d.id) ? 1 : 0}`, v = this.caixaDia.get(k) ?? [0, 0]; v[n > 0 ? 0 : 1] += Math.abs(n); this.caixaDia.set(k, v);
  }
  /** Direto no cofre, sem conferir espaço: quem chama já conferiu. */
  guardar(p: Jogador, item: string, n: number) { p.d.cofre[item] = (p.d.cofre[item] ?? 0) + n; this.anotar(p, b => { b.itens[item] = (b.itens[item] ?? 0) + n; }); p.sujo = true; }
  capacidade(p: Jogador) { return ESPACOS_MOCHILA + ESPACOS_POR_ALFORJE * (p.d.alforjes ?? 0); }
  /** Preço da próxima ampliação, ou null se já está no máximo. */
  precoAlforje(p: Jogador): number | null { return PRECO_ALFORJES[p.d.alforjes ?? 0] ?? null; }
  espaco(p: Jogador) { return this.capacidade(p) - contar(p.d.mochila); }
  /** Guarda na mochila o que couber e devolve quanto coube. */
  private receber(p: Jogador, item: string, n: number) {
    const cabe = Math.min(n, this.espaco(p));
    if (cabe > 0) {
      p.d.mochila[item] = (p.d.mochila[item] ?? 0) + cabe; p.sujo = true;
      this.anotar(p, b => { b.itens[item] = (b.itens[item] ?? 0) + cabe; }); if (Object.values(RECURSOS).some(r => r.item === item)) this.primeiro(p, 'coletar');
    }
    return cabe;
  }
  /** Como receber, mas o que não couber fica no chão em vez de se perder. */
  private receberOuDeixar(p: Jogador, item: string, n: number, onde: { x: number; y: number }) {
    const veio = this.receber(p, item, n); if (veio >= n) return veio;
    this.porNoChao(p, item, n - veio, onde.x, onde.y);
    if (this.agora >= p.avisoChaoEm) { // uma caçada com a mochila cheia não pode virar uma chuva de avisos
      p.avisoChaoEm = this.agora + 30_000; this.evento(p, 'aviso', `Mochila cheia: ${n - veio}× ${ITENS[item].nome} no chão. Só você pode pegar, por ${DURA_NO_CHAO / 60_000} minutos.`);
    }
    return veio;
  }
  private porNoChao(p: Jogador, item: string, n: number, x: number, y: number, largado = false) {
    const l = (p.d.chao ??= []), ate = this.agora + DURA_NO_CHAO, igual = l.find(s => s.item === item && s.x === x && s.y === y && !!s.largado === largado);
    if (igual) { igual.n += n; igual.ate = ate; }
    else {
      const id = p.d.proximoMonte ?? 1; p.d.proximoMonte = id + 1; l.push({ id, item, n, x, y, ate, ...(largado ? { largado } : {}) });
      if (l.length > MAX_NO_CHAO) { const valor = (s: Monte) => ITENS[s.item].preco * s.n; l.splice(l.indexOf(l.reduce((a, b) => (valor(b) < valor(a) ? b : a))), 1); } // some o que vale menos
    }
    p.sujo = true;
  }
  /** Pega o que estiver a até uma casa e couber. Devolve quantas unidades vieram. */
  private recolher(p: Jogador, comLargados: boolean) {
    let total = 0;
    for (const s of p.d.chao ?? []) {
      if (chebyshev(p, s) > 1 || s.ate <= this.agora || (s.largado && !comLargados)) continue;
      const q = Math.min(s.n, this.espaco(p)); if (q < 1) break;
      if (s.largado) p.d.mochila[s.item] = (p.d.mochila[s.item] ?? 0) + q; else this.receber(p, s.item, q); // o largado já contou como ganho uma vez
      s.n -= q; total += q; this.efeito(p, { k: 'item', i: p.id, t: s.item, q });
    }
    if (total) { p.d.chao = p.d.chao!.filter(s => s.n > 0); p.sujo = true; }
    return total;
  }
  private montePerto(p: Jogador, comLargados: boolean, dist = Infinity): Monte | null {
    let melhor: Monte | null = null;
    for (const s of p.d.chao ?? []) if (s.ate > this.agora && (comLargados || !s.largado) && chebyshev(p, s) <= dist && (p.evitar.get('s' + s.id) ?? 0) < this.agora && (!melhor || chebyshev(p, s) < chebyshev(p, melhor))) melhor = s;
    return melhor;
  }
  tirarDe(m: Record<string, number>, item: string, n: number) {
    m[item] = (m[item] ?? 0) - n; if (m[item] <= 0) delete m[item];
  }

  // ===== comandos ==========================================================
  /** O humano mexeu no personagem: pausa o plano e, se havia agente, tranca o agente até ser devolvido. */
  private assumir(p: Jogador) {
    const e = p.d.plano; p.ordemEm = this.agora;
    if (!p.assumido && (e?.origem === 'agente' && e.situacao === 'rodando' || this.agora - p.agenteEm < 120_000 && p.agenteEm > 0)) {
      p.assumido = true; this.evento(p, 'humano', 'Você assumiu o controle. O agente espera até você devolver.');
    }
    if (e?.situacao === 'rodando') { e.situacao = 'pausado'; }
    if (p.d.interrompido) p.d.interrompido.situacao = 'pausado';
    p.foco = null; p.rota = null; p.fuga = false; p.guardando = false; p.esperaAte = 0;
    this.largar(p); p.sujo = true; this.mudou(p);
  }
  /** O botão "Assumir": segura o personagem sem precisar andar. Sem agente nem plano, só o deixa parado. */
  tomar(p: Jogador) { this.assumir(p); p.direcao = null; }
  private largar(p: Jogador) { if (p.progresso) { p.progresso = null; p.sujo = true; this.mudou(p); } }

  mover(p: Jogador, x: number, y: number) {
    const dx = Math.sign(x), dy = Math.sign(y);
    if (!dx && !dy) { p.direcao = null; return; }
    p.ordemEm = this.agora;
    if (!p.direcao) this.assumir(p); this.primeiro(p, 'andar');
    p.direcao = { x: dx, y: dy };
  }
  irPara(p: Jogador, x: number, y: number) {
    if (!this.mapa.dentro(x, y)) return;
    this.assumir(p); p.direcao = null; this.primeiro(p, 'andar');
    const rota = this.mapa.caminho(p.x, p.y, x, y, this.mapa.livre(x, y) ? 0 : 1);
    if (rota) { p.rota = rota; p.rotaPara = 'manual'; }
  }
  mirar(p: Jogador, id: string) {
    if (p.d.chao?.some(s => 's' + s.id === id)) { this.assumir(p); p.direcao = null; p.foco = { tipo: 'pegar', id }; return; }
    const e = this.entidades.get(id); if (!e || e.classe === 'j') return;
    this.assumir(p); p.direcao = null;
    if (e.classe === 'c' && e.evento) { const r = this.eventos!.entrarNaLuta(p, e.evento); if (!r.ok) { this.evento(p, 'aviso', r.erro); return; } } // atacar por vontade própria é se inscrever
    if (e.classe === 'r') {
      const r = RECURSOS[e.tipo];
      if (this.nivel(p, r.pericia) < r.nivel) { this.evento(p, 'aviso', `${r.nome} exige ${PERICIAS[r.pericia]} nível ${r.nivel}.`); return; }
    }
    p.foco = { tipo: e.classe === 'r' ? 'coletar' : 'atacar', id };
  }

  agentePode(p: Jogador): string | null {
    if (!p.d.agentePermitido) return 'O dono do personagem desligou o controle por agente. Peça para religar no painel "Eco" do jogo.';
    if (p.assumido) return 'O humano assumiu o controle do personagem. Espere ele devolver (use aguardar) e não insista.';
    return null;
  }

  /** Valida o plano e simula os pré-requisitos passo a passo, sem começar nada. */
  conferirPlano(p: Jogador, bruto: Plano): { plano: Plano; erros: string[]; avisos: string[]; conferencia: Conferido[] } {
    const { plano, erros, avisos } = prepararPlano(bruto, per => this.nivel(p, per)), d = p.d; if (erros.length) return { plano, erros, avisos, conferencia: [] };
    const abertas = this.banco.ofertasDe(d.id), chao: Record<string, number> = {}; for (const s of d.chao ?? []) chao[s.item] = (chao[s.item] ?? 0) + s.n;
    const conferencia = conferirSequencia(plano, {
      xp: d.xp, mochila: d.mochila, cofre: d.cofre, chao, equipado: d.equipado, ouro: d.ouro, capacidade: this.capacidade(p), instintos: d.instintos,
      temTrabalho: d.contratos.some(c => c.aceito) || Object.values(d.quadros ?? {}).some(q => q.etapa), encomendas: new Set(abertas.filter(o => o.lado === 'compra').map(o => o.item)),
      vendasAbertas: abertas.some(o => o.lado === 'venda'), emPerigo: !this.mapa.seguro(p.x, p.y),
    });
    this.conferirAlvos(p, plano, conferencia); this.conferirEventos(p, plano, conferencia);
    return { plano, conferencia, erros: conferencia.filter(c => c.tipo === 'impossivel').map(c => c.texto), avisos: [...avisos, ...conferencia.filter(c => c.tipo !== 'impossivel').map(c => c.texto)] };
  }
  private conferirEventos(p: Jogador, plano: Plano, r: Conferido[]) {
    const nivel = this.nivel(p, 'combate');
    plano.passos.forEach((s, n) => {
      if (s.acao !== 'evento' && s.acao !== 'trocar') return;
      const anota = (tipo: Conferido['tipo'], texto: string) => { r.push({ passo: n + 1, tipo, texto: `Passo ${n + 1} (${s.acao}): ${texto}` }); };
      if (!this.eventos) { anota('impossivel', 'os eventos estão desligados neste servidor.'); return; }
      if (s.acao === 'trocar') { const nao = this.premios.trava(p, s.alvo!); if (nao) anota(plano.passos.length === 1 ? 'impossivel' : 'condicional', nao); return; }
      const m = MODELOS[s.alvo as ModeloId];
      if (nivel < m.minimo) anota('impossivel', `${m.nome} exige combate ${m.minimo}; o seu é ${nivel}.`);
      else if (nivel < m.recomendado[0]) anota('risco', `${m.nome} é recomendado do nível ${m.recomendado[0]} ao ${m.recomendado[1]} e o seu é ${nivel}: vá com mais gente e leve comida.`);
      const abre = this.eventos.atual(m.id); if (abre && abre.inicio - this.agora > s.segundos! * 1000) anota('condicional', `o próximo abre em ${tempoCurto(abre.inicio - this.agora)} e o passo espera no máximo ${tempoCurto(s.segundos! * 1000)}. Aumente "segundos" ou ponha este passo mais tarde.`);
    });
  }
  /** Onde ficam os alvos: com guarda, recusa o que não existe dentro dela; sem guarda, avisa que há alvos ao lado de criaturas fortes demais. */
  private conferirAlvos(p: Jogador, plano: Plano, r: Conferido[]) {
    const g = plano.guarda, combate = this.nivel(p, 'combate'), vistos = new Set<string>();
    plano.passos.forEach((s, n) => {
      if ((s.acao !== 'coletar' && s.acao !== 'cacar') || (s.acao === 'cacar' && (CRIATURAS[s.alvo!].chefe || CRIATURAS[s.alvo!].nivel > combate + 3)) || vistos.has(s.alvo!)) return; vistos.add(s.alvo!);
      const todos = this.pontos(s.acao, s.alvo!), nome = s.acao === 'coletar' ? RECURSOS[s.alvo!].nome : CRIATURAS[s.alvo!].nome, serve = this.dentroDa(g ?? { acima_do_nivel: 3 }, combate), bons = todos.filter(serve);
      const lugares = (l: { x: number; y: number }[]) => [...new Set(l.map(q => this.mapa.lugarEm(q.x, q.y)).filter(q => q).map(q => q!.id))].join(', ') || 'campo aberto';
      if (g && !bons.length) r.push({ passo: n + 1, tipo: 'impossivel', texto: `Passo ${n + 1} (${s.acao}): nenhum ponto de ${nome} cabe na guarda deste plano. Há em: ${lugares(todos)}.` });
      else if (!g && bons.length < todos.length) r.push({ passo: n + 1, tipo: 'risco', menor: bons.length > todos.length * 0.67, texto: `Passo ${n + 1} (${s.acao}): ${todos.length - bons.length} de ${todos.length} pontos de ${nome} ficam perto de criaturas agressivas bem acima do seu nível (${lugares(todos.filter(q => !serve(q)))}). Para ficar longe delas, use a guarda do plano.` });
    });
  }
  /** Todos os pontos onde o alvo existe, com o lugar de origem no caso das criaturas. */
  pontos(acao: 'coletar' | 'cacar', tipo: string) { return acao === 'coletar' ? this.porTipo.get(tipo) ?? [] : this.criaturas.filter(c => c.tipo === tipo).map(c => ({ x: c.origemX, y: c.origemY })); }
  /** Teste de um ponto contra a guarda: região permitida e longe de criaturas acima do limite. */
  private dentroDa(g: Pick<Guarda, 'regioes' | 'acima_do_nivel'>, combate: number) {
    const m = this.mascara(combate + g.acima_do_nivel), l = g.regioes?.map(id => LUGARES.find(q => q.id === id)!);
    return (q: { x: number; y: number }) => !m[this.mapa.i(q.x, q.y)] && (!l || l.some(a => Math.hypot(q.x - a.x, q.y - a.y) <= a.raio + 1));
  }
  private readonly mascaras = new Map<number, Uint8Array>();
  /** Casas ao alcance de criaturas agressivas acima do nível dado. As tocas não mudam, então cada máscara é feita uma vez. */
  private mascara(teto: number) {
    let m = this.mascaras.get(teto); if (m) return m;
    this.mascaras.set(teto, m = new Uint8Array(this.mapa.lado ** 2));
    for (const c of this.criaturas) if (CRIATURAS[c.tipo].agressivo && CRIATURAS[c.tipo].nivel > teto) for (let y = c.origemY - VIGIA; y <= c.origemY + VIGIA; y++) for (let x = c.origemX - VIGIA; x <= c.origemX + VIGIA; x++) if (this.mapa.dentro(x, y) && !this.mapa.seguro(x, y)) m[this.mapa.i(x, y)] = 1;
    return m;
  }
  private guarda(p: Jogador): Guarda | undefined { return p.d.plano?.situacao === 'rodando' ? p.d.plano.plano.guarda : undefined; }
  private tetoDa(p: Jogador, g: Guarda) { return this.nivel(p, 'combate') + g.acima_do_nivel; }
  /** Caminho do piloto: com guarda, contorna o perigo; `rigido` recusa a rota que só existe por dentro dele. */
  private rota(p: Jogador, x: number, y: number, dist: number, rigido = false) { const g = this.guarda(p); return this.mapa.caminho(p.x, p.y, x, y, dist, g && this.mascara(this.tetoDa(p, g)), rigido); }

  /** `breve`: tarefa curta de um painel, que não substitui o plano em andamento, só passa na frente dele. */
  iniciarPlano(p: Jogador, bruto: Plano, origem: 'humano' | 'agente', breve = false): Resultado {
    const { plano, erros, avisos: todos, conferencia } = this.conferirPlano(p, bruto);
    if (erros.length) return falha(erros.join('\n'));
    const avisos = origem === 'agente' ? todos : todos.filter(a => !conferencia.some(c => c.menor && c.texto === a)); // na tela, risco pequeno viraria alarme em quase toda rotina
    const atual = p.d.plano, espera = breve ? (atual?.breve ? p.d.interrompido : atual) ?? null : null, situacao = espera?.situacao;
    if (origem === 'humano') { this.assumir(p); if (!breve) this.primeiro(p, 'rotina'); }
    p.d.interrompido = espera; if (espera) espera.situacao = situacao!; // tarefa curta não pausa: o plano volta como estava
    p.direcao = null; p.foco = null; p.rota = null; p.fuga = false; p.guardando = false; p.esperaAte = 0; p.evitar.clear(); this.largar(p);
    p.d.plano = { plano, indice: 0, feito: 0, volta: 0, situacao: 'rodando', origem, inicio: this.agora, avancou: false, mortes: 0, ativo: 0, ativoPasso: 0, tempos: {}, duracoes: [], ganhos: novoBalanco(this.agora), ...(breve ? { breve } : {}) }; p.relogio = this.agora;
    p.recentes = [...p.recentes.slice(-7), plano];
    if (plano.intencao) this.efeito(p, { k: 'pensar', i: p.id, s: plano.intencao });
    this.evento(p, 'plano', `Plano iniciado${plano.nome ? `: ${plano.nome}` : ''}. ${descreverPasso(plano.passos[0])}${plano.passos.length > 1 ? ` e mais ${plano.passos.length - 1} passo(s)` : ''}.`);
    p.sujo = true; this.mudou(p);
    return { ok: true, avisos };
  }
  encerrarPlano(p: Jogador, como: 'concluido' | 'falhou' | 'parado', texto: string) {
    const fim = p.d.plano; if (!fim) return;
    if (como !== 'parado' && (fim.ativo ?? 0) >= 60_000 && fim.ganhos) this.evento(p, 'resumo', `${tempoCurto(fim.ativo!)} de trabalho${rendeu(fim.ganhos)}.`);
    p.d.plano = null; p.foco = null; p.rota = null; p.guardando = false; p.fuga = false; p.esperaAte = 0; this.largar(p);
    p.sujo = true; this.mudou(p); this.evento(p, 'plano_' + como, texto);
    const volta = p.d.interrompido; if (!volta) return;
    p.d.interrompido = null; p.d.plano = volta; p.evitar.clear();
    // Quem mandou parar com o jogo aberto quer o personagem parado; e o plano do agente espera a devolução.
    if (p.conexoes && como === 'parado' || p.assumido && volta.origem === 'agente') volta.situacao = 'pausado';
    this.evento(p, 'plano', volta.situacao === 'rodando' ? `De volta ${volta.origem === 'agente' ? 'ao plano do agente' : 'à rotina'}${volta.plano.nome ? `: ${volta.plano.nome}` : ''}.` : 'O plano anterior ficou em pausa.');
  }
  parar(p: Jogador) {
    p.foco = null; p.rota = null; p.direcao = null; this.largar(p);
    this.encerrarPlano(p, 'parado', 'Plano interrompido.');
  }
  retomar(p: Jogador) {
    p.assumido = false; p.direcao = null; p.rota = null; p.foco = null;
    if (p.d.plano) p.d.plano.situacao = 'rodando';
    if (p.d.interrompido) p.d.interrompido.situacao = 'rodando';
    this.evento(p, 'devolvido', 'Controle devolvido ao Eco.'); p.sujo = true; this.mudou(p);
  }
  permitirAgente(p: Jogador, sim: boolean) {
    p.d.agentePermitido = sim;
    if (!sim && p.d.interrompido?.origem === 'agente') p.d.interrompido = null;
    if (!sim && p.d.plano?.origem === 'agente') this.encerrarPlano(p, 'parado', 'Controle por agente desligado pelo dono.');
    p.sujo = true;
  }

  /** A chave ou o acesso do agente foi revogado: o que ele deixou rodando para junto. */
  dispensarAgente(p: Jogador) {
    if (p.d.interrompido?.origem === 'agente') p.d.interrompido = null;
    if (p.d.plano?.origem === 'agente') this.encerrarPlano(p, 'parado', 'Acesso do agente revogado: o plano dele parou.');
    p.agenteEm = 0; p.assumido = false; p.sujo = true; this.mudou(p);
  }

  /** Sem `plano`, guarda o recente que tem esse nome ou, se não houver, o último iniciado. */
  salvarNoGrimorio(p: Jogador, nome: string, plano?: Plano): Resultado {
    const n = nome.trim().slice(0, 40);
    plano ??= p.recentes.findLast(r => r.nome === n) ?? p.recentes.at(-1);
    if (!n || n === '__proto__') return falha('Dê um nome ao plano.');
    if (!plano) return falha('Você ainda não executou nenhum plano para salvar.');
    if (!Object.hasOwn(p.d.grimorio, n) && Object.keys(p.d.grimorio).length >= 20) return falha('O grimório está cheio (20 planos). Apague um antes.');
    p.d.grimorio[n] = { ...plano, nome: n }; p.sujo = true;
    return { ok: true };
  }

  equipar(p: Jogador, item: string): Resultado {
    const i = Object.hasOwn(ITENS, item) ? ITENS[item] : undefined;
    if (!i?.slot) return falha(`${i?.nome ?? item} não é equipamento.`);
    if (!p.d.mochila[item]) return falha(`${i.nome} não está na mochila.`);
    const per = PERICIA_DO_SLOT[i.slot];
    if (this.nivel(p, per) < (i.nivel ?? 1)) return falha(`${i.nome} exige ${PERICIAS[per]} nível ${i.nivel}.`);
    const antes = p.d.equipado[i.slot];
    this.tirarDe(p.d.mochila, item, 1);
    if (antes) p.d.mochila[antes] = (p.d.mochila[antes] ?? 0) + 1;
    p.d.equipado[i.slot] = item; p.sujo = true; this.mudou(p);
    return { ok: true };
  }
  largarItem(p: Jogador, item: string, n = Infinity): Resultado {
    // Só itens da tabela e quantidades inteiras chegam às contas.
    if (!Object.hasOwn(ITENS, item)) return falha(`Item "${item}" não existe.`);
    if (n !== Infinity && !(Number.isInteger(n) && n >= 1)) return falha('Quantidade inválida.');
    const q = Math.min(n, p.d.mochila[item] ?? 0);
    if (q < 1) return falha(`${ITENS[item]?.nome ?? item} não está na mochila.`);
    if (p.renasceEm) return falha('Você está caído.');
    if ((p.d.chao?.length ?? 0) >= MAX_NO_CHAO) return falha('Você já tem coisas demais no chão. Pegue algumas antes.');
    this.tirarDe(p.d.mochila, item, q); this.porNoChao(p, item, q, p.x, p.y, true);
    return { ok: true };
  }
  comer(p: Jogador, item: string): Resultado {
    const i = Object.hasOwn(ITENS, item) ? ITENS[item] : undefined;
    if (!i?.cura) return falha(`${i?.nome ?? item} não se come.`);
    if (!p.d.mochila[item]) return falha(`Você não tem ${i.nome}.`);
    if (this.agora < p.comerEm) return falha('Ainda mastigando.');
    if (p.renasceEm) return falha('Você está caído.');
    this.tirarDe(p.d.mochila, item, 1); p.comerEm = this.agora + 3000;
    p.d.vida = Math.min(this.vidaMaxima(p), p.d.vida + i.cura); if (i.antidoto) p.veneno = null;
    this.efeito(p, { k: 'cura', i: p.id, v: i.cura }); p.sujo = true; this.mudou(p);
    return { ok: true };
  }

  falar(p: Jogador, texto: string, agente: boolean, paraGrupo = false): Resultado {
    const limpo = texto.replace(/[\p{C}]/gu, ' ').trim().slice(0, 200);
    if (!limpo) return falha('Mensagem vazia.');
    if (this.agora - p.falouEm < 1500) return falha('Espere um instante antes de falar de novo.');
    const grupo = this.grupos.de(p);
    if (paraGrupo && !grupo) return falha('Você não está em um grupo.');
    p.falouEm = this.agora;
    const f: Fala = { t: this.agora, de: p.d.nome, id: p.d.id, agente, texto: limpo };
    if (paraGrupo && grupo) {
      f.grupo = grupo.id; this.grupos.registrarFala(grupo, f);
      for (const g of this.aoFalar) g(f);
      for (const q of this.grupos.presentes(grupo)) if (q !== p && q.agenteEm > 0 && this.agora - q.agenteEm < AGENTE_PRESENTE) this.evento(q, 'fala_grupo', `${p.d.nome} falou no chat do grupo.`);
      return { ok: true };
    }
    this.falas.push(f); if (this.falas.length > 60) this.falas.shift();
    this.efeito(p, { k: 'fala', i: p.id, s: limpo });
    for (const g of this.aoFalar) g(f);
    const minusculo = limpo.toLowerCase();
    for (const q of this.jogadores.values()) if (q !== p && minusculo.includes(q.d.nome.toLowerCase())) this.evento(q, 'mencao', `${p.d.nome} mencionou você no chat.`);
    return { ok: true };
  }

  // ===== economia ==========================================================
  private fator(item: string) {
    const d = this.demanda[item]; if (!d) return 1;
    return 1 - (1 - d.fator) * 0.5 ** (Math.max(0, this.agora - d.em) / 600_000); // metade da queda se recupera a cada 10 min
  }
  precoDeVenda(item: string) { return Math.max(1, Math.round(ITENS[item].preco * this.fator(item))); }
  /** A mercadora paga menos a cada unidade: farm em massa derruba o próprio preço. */
  /** Quanto a mercadora paga agora por `n` unidades: o preço cai a cada uma. */
  orcar(item: string, n: number) {
    let f = this.fator(item), total = 0;
    for (let k = 0; k < n; k++) { total += ITENS[item].preco * f; f = Math.max(0.25, f * 0.99); }
    return { ouro: Math.max(1, Math.floor(total)), fator: f };
  }
  private venderNpc(p: Jogador, item: string, n: number) {
    const { ouro, fator } = this.orcar(item, n);
    this.demanda[item] = { fator, em: this.agora };
    this.tirarDe(p.d.mochila, item, n); this.ganharOuro(p, ouro, 'mercadora');
    return ouro;
  }

  /** Acerta ouro e cofre de um personagem, esteja ele no vale ou não. Quem está fora lê o aviso ao voltar. Só dentro de uma transação. */
  lancar(conta: number, l: { ouro?: number; item?: string; n?: number; devolucao?: boolean; aviso?: string }) {
    const p = this.jogadores.get(conta), d = p?.d ?? this.banco.carregar(conta); if (!d) throw new Error(`Personagem ${conta} não encontrado.`);
    const contas = (b: Balanco) => { b.ouro += l.ouro ?? 0; if (l.item && !l.devolucao) b.itens[l.item] = (b.itens[l.item] ?? 0) + l.n!; };
    d.ouro += l.ouro ?? 0; if (l.item) d.cofre[l.item] = (d.cofre[l.item] ?? 0) + l.n!;
    if (p) { this.anotar(p, contas); p.sujo = true; if (l.aviso) this.evento(p, 'mercado', l.aviso); }
    else { contas(d.ausencia ??= novoBalanco(this.agora)); if (l.aviso) d.ausencia.avisos = [...(d.ausencia.avisos ?? []), l.aviso].slice(-10); }
    this.banco.salvar(d);
  }

  // ===== simulação =========================================================
  tick(agora: number) {
    this.agora = agora;
    for (const p of [...this.jogadores.values()]) {
      if (p.soltaEm && agora >= p.soltaEm) this.soltar(p);
      this.isolar(p.id, () => this.passoJogador(p));
      if (this.podeSair(p)) { this.banco.salvar(p.d); this.tirar(p); this.jogadores.delete(p.d.id); this.esquecer(p); }
    }
    for (const c of this.criaturas) this.isolar(c.id, () => this.passoCriatura(c));
    if (this.eventos) { for (const c of [...this.criaturasEvento]) this.isolar(c.id, () => this.passoDeEvento(c)); this.isolar('eventos', () => this.eventos!.tick()); }
    this.isolar('premios', () => this.premios.tick());
    for (const r of this.recursos.values()) if (r.renasceEm && agora >= r.renasceEm) { r.renasceEm = 0; r.cargas = RECURSOS[r.tipo].cargas; this.mudou(r); }
    this.mercado.tick();
    this.feitos?.fechar();
    if (agora >= this.sussurroEm) this.sussurrar();
    if (agora >= this.salvarEm) { this.salvarEm = agora + 15_000; this.salvarTudo(); }
  }
  /** Um dado ruim em alguém não pode parar o vale para os outros: o erro fica registrado e o tick continua. */
  isolar(id: string, f: () => void) {
    try { f(); } catch (e) {
      this.falhas++; if ((this.calados.get(id) ?? 0) > this.agora) return;
      this.calados.set(id, this.agora + 60_000); console.error(`Erro no passo de ${id}`, e);
    }
  }
  /** O brejo sussurra de vez em quando, por perto de quem está passando por lá. */
  private sussurrar() {
    this.sussurroEm = this.agora + 3000;
    const la = [...this.jogadores.values()].filter(p => p.conexoes && !p.renasceEm && this.mapa.lugarEm(p.x, p.y)?.id === 'brejo'); if (!la.length) return;
    const p = la[(this.sorte() * la.length) | 0], x = p.x + Math.round(this.sorte() * 10 - 5), y = p.y + (this.sorte() < 0.5 ? -3 : 3);
    this.efeito({ x, y }, { k: 'sussurro', s: SUSSURROS[(this.sorte() * SUSSURROS.length) | 0] });
    this.sussurroEm = this.agora + 15_000 + this.sorte() * 20_000;
  }
  /** Fala só em balão, para quem está perto: não entra no chat. */
  comentar(p: Jogador, s: string) { this.efeito(p, { k: 'fala', i: p.id, s }); }
  private esquecer(p: Jogador) { for (const l of [this.criaturas, this.criaturasEvento]) for (const c of l) if (c.alvo === p) c.alvo = null; }

  private andar(e: Jogador | Criatura, dx: number, dy: number, passo: number, diagonal: number) {
    e.x += dx; e.y += dy; e.dur = dx && dy ? diagonal : passo;
    e.livreEm = Math.max(e.livreEm, this.agora - TICK) + e.dur;
    if (e.classe === 'j') { e.d.x = e.x; e.d.y = e.y; if (e.d.chao?.length) this.recolher(e, false); }
    if (e.classe === 'j') this.feitos?.pisou(e);
    this.reposicionar(e);
  }

  /** O que o personagem está fazendo agora, para separar trabalho de viagem, descanso e espera. */
  atividade(p: Jogador): Atividade {
    const e = p.d.plano, f = p.foco, c = f?.tipo === 'atacar' ? this.entidades.get(f.id) : undefined;
    return p.renasceEm ? 'caido' : p.fuga || e?.recolher ? 'recuando' : p.progresso ? (p.progresso.tipo === 'fabricar' ? 'fabricando' : 'coletando') : c && chebyshev(p, c) <= 1 ? 'lutando'
      : p.guardando ? 'guardando' : e?.abastecendo ? 'reabastecendo' : p.descansando && !p.agressor && !f ? 'descansando' : p.rota?.length || f ? 'andando' : 'esperando';
  }
  private cronometrar(p: Jogador) {
    const e = p.d.plano, dt = Math.min(1000, Math.max(0, this.agora - p.relogio)); p.relogio = this.agora; if (e?.situacao !== 'rodando') return;
    const a = this.atividade(p), m = (e.tempos ??= {}); m[a] = (m[a] ?? 0) + dt; e.ativo = (e.ativo ?? 0) + dt; e.ativoPasso = (e.ativoPasso ?? 0) + dt;
  }

  private passoJogador(p: Jogador) {
    const t = this.agora; this.cronometrar(p);
    if (p.renasceEm) {
      if (t >= p.renasceEm) {
        p.renasceEm = 0; p.d.vida = this.vidaMaxima(p) * 0.6; p.x = p.d.x = this.mapa.nascimento.x; p.y = p.d.y = this.mapa.nascimento.y;
        p.dur = 0; p.sujo = true; this.reposicionar(p);
      }
      return;
    }
    if (p.veneno && t >= p.veneno.em) {
      const v = p.veneno; v.em = t + 1000; if (--v.restam <= 0 || this.mapa.seguro(p.x, p.y)) p.veneno = null;
      this.ferir(p, v.dano, v.de, 'veneno'); if (p.renasceEm) return;
    }
    if (t >= p.regenEm) {
      if (p.d.chao?.some(s => s.ate <= t)) { p.d.chao = p.d.chao.filter(s => s.ate > t); p.sujo = true; }
      p.regenEm = t + 1000; const max = this.vidaMaxima(p), lugar = this.mapa.lugarEm(p.x, p.y);
      if (p.d.quadros!.vila.ciclo !== this.contratos.ciclo) this.contratos.renovar(p);
      if (lugar) this.contratos.registrar(p, 'visitar', lugar.id);
      this.feitos?.permaneceu(p);
      if (p.d.vida < max && !p.veneno && t - p.combateEm > 6000) {
        p.d.vida = Math.min(max, p.d.vida + max * (this.mapa.seguro(p.x, p.y) ? 0.07 : 0.02)); p.sujo = true; this.mudou(p);
      }
    }
    if (p.agressor && (p.agressor.renasceEm || p.agressor.alvo !== p)) p.agressor = null;
    if (t < p.livreEm) return;
    if (p.direcao) {
      const { x, y } = p.direcao, m = this.mapa;
      if (m.podePasso(p.x, p.y, x, y)) this.andar(p, x, y, PASSO, PASSO_DIAGONAL);
      else if (x && m.podePasso(p.x, p.y, x, 0)) this.andar(p, x, 0, PASSO, PASSO_DIAGONAL);
      else if (y && m.podePasso(p.x, p.y, 0, y)) this.andar(p, 0, y, PASSO, PASSO_DIAGONAL);
      return;
    }
    const rodando = p.d.plano?.situacao === 'rodando';
    if (rodando && this.instintos(p)) return;
    if (p.foco) { this.seguirFoco(p); return; }
    if (p.rota?.length) { this.seguirRota(p); return; }
    if (rodando) { this.conduzir(p); return; }
    if (p.agressor && p.d.instintos.revidar && chebyshev(p, p.agressor) <= 2) p.foco = { tipo: 'atacar', id: p.agressor.id, auto: true };
  }

  private seguirRota(p: Jogador) {
    const k = p.rota!.shift()!, x = k % this.mapa.lado, y = (k / this.mapa.lado) | 0;
    this.andar(p, x - p.x, y - p.y, PASSO, PASSO_DIAGONAL);
  }

  /** Anda rumo ao alvo. Devolve 'chegou', 'indo' ou 'impossivel'. */
  private aproximar(p: Jogador, x: number, y: number, dist: number): 'chegou' | 'indo' | 'impossivel' {
    if (Math.max(Math.abs(p.x - x), Math.abs(p.y - y)) <= dist) { p.rota = null; return 'chegou'; }
    const chave = `${x},${y},${dist}`;
    if (!p.rota?.length || p.rotaPara !== chave) {
      const r = this.rota(p, x, y, dist);
      if (!r) return 'impossivel';
      p.rota = r; p.rotaPara = chave;
    }
    if (p.rota.length) this.seguirRota(p);
    return 'indo';
  }

  private seguirFoco(p: Jogador) {
    const f = p.foco!, e = this.entidades.get(f.id), t = this.agora;
    const soltar = () => { p.foco = null; p.rota = null; this.largar(p); };
    if (f.tipo === 'pegar') {
      const s = p.d.chao?.find(q => 's' + q.id === f.id); if (!s) { soltar(); return; }
      const r = this.aproximar(p, s.x, s.y, 1); if (r === 'indo') return;
      if (r === 'impossivel') p.evitar.set(f.id, t + 60_000);
      else if (!this.recolher(p, true)) this.evento(p, 'aviso', 'A mochila está cheia.');
      soltar(); return;
    }
    if (f.tipo === 'atacar') {
      const c = e as Criatura | undefined;
      if (!c || c.renasceEm || c.evento && !this.eventos!.luta(c.evento, p)) { soltar(); return; }
      if (chebyshev(p, c) > 1) {
        // A criatura se mexe: só recalcula a rota quando ela muda de casa.
        if (this.aproximar(p, c.x, c.y, 1) === 'impossivel') { p.evitar.set(c.id, t + 20_000); soltar(); }
        return;
      }
      p.rota = null;
      if (t < p.golpeEm) return;
      p.golpeEm = t + GOLPE; p.combateEm = t;
      const dano = Math.min(c.vida, c.evento ? this.eventos!.tetoDoGolpe(c) : Infinity, this.golpe(this.ataque(p), ficha(c.tipo).defesa));
      c.vida -= dano; c.danos.set(p.d.id, (c.danos.get(p.d.id) ?? 0) + dano);
      if (!c.alvo) c.alvo = p;
      this.abrirLuta(c);
      this.feitos?.feriu(p, c, dano);
      const bando = ficha(c.tipo).bando;
      if (bando) for (const o of this.vizinhos(c.x, c.y, bando, bando)) if (o.classe === 'c' && o.tipo === c.tipo && o.evento === c.evento && !o.alvo && !o.renasceEm && !o.voltando) o.alvo = p;
      this.gastar(p, 'arma');
      this.efeito(c, { k: 'dano', i: c.id, v: dano, de: p.id }); this.mudou(c);
      if (c.evento) this.eventos!.aoFerir(c, p, dano);
      if (c.vida <= 0) { if (c.evento) this.eventos!.aoAbater(c); else this.abater(c); soltar(); }
      return;
    }
    const r = e as NoRecurso | undefined;
    if (!r || r.cargas <= 0) { soltar(); return; }
    if (chebyshev(p, r) > 1) {
      if (this.aproximar(p, r.x, r.y, 1) === 'impossivel') { p.evitar.set(r.id, t + 60_000); soltar(); }
      return;
    }
    const def = RECURSOS[r.tipo], slot = FERRAMENTA_DA_PERICIA[def.pericia];
    if (!p.progresso) {
      if (this.espaco(p) < 1) { if (p.d.plano?.situacao !== 'rodando') this.evento(p, 'aviso', 'A mochila está cheia.'); soltar(); return; }
      const ferramenta = slot ? p.d.equipado[slot] : undefined;
      const bonus = (ITENS[ferramenta ?? '']?.rapidez ?? 0) * (slot ? this.estado(p, slot) : 1) + Math.min(0.25, (this.nivel(p, def.pericia) - def.nivel) * 0.012);
      const dur = Math.round(def.tempo * (1 - bonus));
      p.progresso = { tipo: 'coletar', item: def.item, fim: t + dur, dur }; p.sujo = true; this.mudou(p);
      return;
    }
    if (t < p.progresso.fim) return;
    p.progresso = null; r.cargas--;
    if (r.cargas <= 0) { r.renasceEm = t + def.renasce * (0.8 + this.sorte() * 0.4); this.mudou(r); }
    if (slot) this.gastar(p, slot);
    this.feitos?.coletou(p, r.tipo, 1, r);
    if (this.receberOuDeixar(p, def.item, 1, p)) this.efeito(p, { k: 'item', i: p.id, t: def.item, q: 1 });
    this.ganharXp(p, def.pericia, def.xp);
    const ep = p.d.plano, passo = ep?.plano.passos[ep.indice];
    if (ep?.situacao === 'rodando' && passo?.acao === 'coletar' && passo.alvo === r.tipo) {
      this.contarFeito(ep);
      if (ep.feito >= passo.quantidade!) { soltar(); this.proximoPasso(p); }
    }
    if (r.cargas <= 0) soltar();
  }

  private abater(c: Criatura) {
    const def = CRIATURAS[c.tipo];
    this.feitos?.abateu(c);
    c.vida = 0; c.renasceEm = this.agora + def.renasce * (0.85 + this.sorte() * 0.3); c.alvo = null; this.acalmar(c);
    this.efeito(c, { k: 'morte', i: c.id, t: c.tipo }); this.dizer(c, def.falas?.queda);
    // Cada grupo conta como um time só; quem está sozinho é um time de um.
    const times = new Map<object, { g?: Grupo; membros: Jogador[]; dano: number }>();
    for (const [id, dano] of c.danos) {
      const j = this.jogadores.get(id); if (!j) continue;
      const g = this.grupos.de(j), chave = g ?? j;
      let time = times.get(chave);
      if (!time) times.set(chave, time = { g, membros: g ? this.grupos.perto(g, c) : [], dano: 0 });
      if (!time.membros.includes(j)) time.membros.push(j);
      time.dano += dano;
    }
    [...times.values()].sort((a, b) => b.dano - a.dano).forEach(({ g, membros, dano }, n) => {
      const parte = dano / c.vidaMax, k = membros.length;
      // O total cresce com o grupo: juntos, ninguém ganha menos do que ganharia lutando lado a lado sem grupo.
      const xp = (def.xp * Math.min(1, parte * 1.4) * (1 + 0.4 * (k - 1))) / k;
      // Em grupo, quem está mais de 8 níveis abaixo da criatura aprende menos: contas fracas não sobem de carona.
      const porMembro = new Map(membros.map(j => [j, k > 1 ? xp * Math.min(1, (this.nivel(j, 'combate') + 8) / def.nivel) : xp]));
      for (const [j, q] of porMembro) this.ganharXp(j, 'combate', q);
      if (parte < 0.15 && n > 0 && !def.chefe) return;
      for (const j of membros) this.creditarAbate(j, c.tipo);
      const ouro = () => def.ouro[0] + this.sorte() * (def.ouro[1] - def.ouro[0]);
      const dar = (j: Jogador, item: string, q: number) => { const r = this.receberOuDeixar(j, item, q, c); if (r) this.efeito(j, { k: 'item', i: j.id, t: item, q: r }); return r; };
      const partilha: string[] = [];
      if (def.chefe) { // chefe: cada um que causou ao menos 4% do dano sorteia o próprio saque
        for (const j of membros) if ((c.danos.get(j.d.id) ?? 0) / c.vidaMax >= 0.04) {
          const moedas = Math.round(ouro() * Math.max(0.35, parte / k)), veio = [`${moedas} de ouro`]; this.ganharOuro(j, moedas, 'chefes');
          for (const s of def.saque) if (this.sorte() < s.chance) { const q = s.min + ((this.sorte() * (s.max - s.min + 1)) | 0), r = dar(j, s.item, q); veio.push(`${q}× ${ITENS[s.item].nome}${r < q ? ' (ficou no chão)' : ''}`); }
          partilha.push(`${j.d.nome}: ${veio.join(', ')}`);
        }
      } else if (n === 0) { // criatura comum: ouro dividido e itens em rodízio
        const total = Math.round(ouro()), vez = g ? g.vez++ : 0;
        membros.forEach((j, z) => this.ganharOuro(j, Math.floor(total / k) + ((z + vez) % k < total % k ? 1 : 0), 'caca'));
        for (const s of def.saque) if (this.sorte() < s.chance) {
          const q = s.min + ((this.sorte() * (s.max - s.min + 1)) | 0);
          let quem = membros[vez % k]; for (let z = 0; z < k && this.espaco(quem) < q; z++) quem = membros[(vez + z) % k];
          dar(quem, s.item, q);
        }
      }
      if (def.chefe) for (const j of membros) this.evento(j, 'chefe', `${def.nome} caiu!${partilha.length ? ` ${partilha.join('. ')}.` : ''}`);
    });
    const lutaram = def.chefe ? [...times.values()].flatMap(t => t.membros) : [];
    c.danos.clear(); this.mudou(c);
    // O abate de um chefe vai para o disco junto com o saque: cair logo depois não traz o chefe de volta nem some com o prêmio.
    if (def.chefe) this.banco.transacao(() => { for (const j of lutaram) this.banco.salvar(j.d); this.salvarChefes(); });
  }

  private creditarAbate(j: Jogador, tipo: string) {
    this.anotar(j, b => { b.abates[tipo] = (b.abates[tipo] ?? 0) + 1; });
    this.contratos.registrar(j, 'cacar', tipo);
    j.sujo = true;
    const ep = j.d.plano; if (ep?.situacao !== 'rodando') return;
    const passos = ep.plano.passos, agora = passos[ep.indice]?.acao, seguinte = passos[ep.indice + 1];
    if (agora === 'seguir') ep.avancou = true;
    // Revidou a caminho da caçada: o abate já vale para o passo de caça que vem a seguir.
    if ((agora === 'ir' || agora === 'reunir_grupo') && seguinte?.acao === 'cacar' && seguinte.alvo === tipo) this.proximoPasso(j);
    const passo = passos[ep.indice];
    if (passo?.acao === 'cacar' && passo.alvo === tipo) { this.contarFeito(ep); if (ep.feito >= passo.quantidade!) this.proximoPasso(j); }
  }

  /** O alvo caiu ou fugiu: a criatura vira para outro agressor por perto; sem nenhum, volta e se recupera. */
  private trocarAlvo(c: Criatura) {
    let melhor: Jogador | null = null, dano = 0;
    for (const [id, d] of c.danos) {
      const j = this.jogadores.get(id);
      if (j && j !== c.alvo && j.d.vida > 0 && !j.renasceEm && d > dano && chebyshev(c, j) <= 10 && !this.mapa.seguro(j.x, j.y)) { melhor = j; dano = d; }
    }
    c.alvo = melhor; c.voltando = !melhor;
  }

  private acalmar(c: Criatura) { c.aviso = null; this.avisos.delete(c); c.lutaDesde = 0; c.trocaEm = 0; c.invocou = 0; c.furioso = false; c.recuperaEm = 0; }

  private ferir(p: Jogador, dano: number, tipo: string, k = 'dano', de?: string) {
    p.d.vida -= dano; this.efeito(p, { k, i: p.id, v: dano, de }); p.sujo = true; this.mudou(p);
    if (p.d.vida <= 0) this.derrubar(p, tipo);
  }

  /** Golpe de uma criatura já com a fúria aplicada. */
  private atingir(c: Criatura, p: Jogador, forca = 1) {
    const def = ficha(c.tipo), f = c.evento ? this.eventos!.forca(c) : c.furioso ? def.furia!.forca : 1, antes = p.d.vida;
    p.combateEm = this.agora; this.gastar(p, 'armadura');
    if (def.veneno && this.sorte() < def.veneno.chance) p.veneno = { dano: def.veneno.dano, restam: def.veneno.vezes, em: this.agora + 1000, de: c.tipo };
    this.ferir(p, this.golpe(def.ataque * forca * f, this.defesa(p)), c.tipo, 'dano', c.id);
    if (c.evento) this.eventos!.aoSofrer(c, p, Math.min(antes, antes - p.d.vida));
  }

  private envolvidos(c: Criatura) { return [...c.danos.keys()].map(id => this.jogadores.get(id)).filter(j => j !== undefined && !j.renasceEm && chebyshev(c, j) <= 12) as Jogador[]; }

  private abrirLuta(c: Criatura) {
    if (c.lutaDesde) return;
    c.lutaDesde = this.agora; c.pancadaEm = this.agora + 3000; this.dizer(c, ficha(c.tipo).falas?.inicio);
  }
  dizer(c: Criatura, s?: string) { if (s) this.efeito(c, { k: 'fala', i: c.id, s }); }

  /** O que só um chefe faz: chamar ajuda, trocar de alvo e se enfurecer. */
  private manhas(c: Criatura) {
    const def = CRIATURAS[c.tipo], t = this.agora, gente = this.envolvidos(c); if (!gente.length) return;
    if (def.invoca && c.invocou < def.invoca.em.length && c.vida / c.vidaMax <= def.invoca.em[c.invocou]) {
      this.dizer(c, def.falas?.ajuda[c.invocou]); c.invocou++;
      const perto = this.criaturas.filter(o => o.tipo === def.invoca!.tipo && !o.alvo && Math.max(Math.abs(o.origemX - c.x), Math.abs(o.origemY - c.y)) < COLEIRA - 1).slice(0, def.invoca.quantos);
      for (const o of perto) {
        const vaga = [[2, 0], [-2, 0], [0, 2], [0, -2], [2, 2], [-2, -2]].find(([a, b]) => this.mapa.livre(c.x + a, c.y + b)); if (!vaga) continue;
        o.renasceEm = 0; o.vida = o.vidaMax; o.danos.clear(); o.voltando = false; o.x = c.x + vaga[0]; o.y = c.y + vaga[1]; o.dur = 0; o.alvo = gente[(this.sorte() * gente.length) | 0]; this.reposicionar(o);
      }
      if (perto.length) for (const p of gente) this.evento(p, 'luta', `${def.nome} chamou ajuda!`);
    }
    if (def.troca && t >= c.trocaEm) { c.trocaEm = t + def.troca; const outros = gente.filter(p => p !== c.alvo); if (outros.length) c.alvo = outros[(this.sorte() * outros.length) | 0]; }
    if (def.furia && !c.furioso && t - c.lutaDesde > def.furia.apos) { c.furioso = true; this.dizer(c, def.falas?.furia); for (const p of gente) this.evento(p, 'luta', `${def.nome} se enfureceu!`); }
  }

  private derrubar(p: Jogador, tipo: string) {
    this.feitos?.caiu(p);
    const perda = Math.floor(p.d.ouro * PERDA_MORTE);
    p.d.vida = 0; p.renasceEm = this.agora + 4000; p.combateEm = 0;
    p.foco = null; p.rota = null; p.direcao = null; p.fuga = false; p.agressor = null; p.guardando = false; p.progresso = null; p.dur = 0; p.veneno = null;
    this.gastarOuro(p, perda, 'quedas'); this.anotar(p, b => { b.mortes++; });
    this.efeito(p, { k: 'queda', i: p.id });
    this.evento(p, 'morte', `${ficha(tipo).nome} derrubou você. Perdeu ${perda} de ouro e volta à vila.`);
    for (const o of this.criaturas) if (o.alvo === p) this.trocarAlvo(o);
    for (const o of this.criaturasEvento) if (o.alvo === p) o.alvo = null;
    this.eventos?.aoCair(p);
    const e = p.d.plano;
    if (e && this.agora - (e.ultimaQueda ?? 0) > 1_800_000) e.mortes = 0; // rotinas longas: só quedas seguidas contam
    if (e) e.ultimaQueda = this.agora;
    if (e && ++e.mortes >= 2) this.encerrarPlano(p, 'falhou', 'Plano abandonado: caiu 2 vezes em menos de meia hora. Tente um alvo mais fraco, comida na mochila ou equipamento melhor.');
    p.sujo = true; this.mudou(p);
  }

  private passoCriatura(c: Criatura) {
    const t = this.agora, def = CRIATURAS[c.tipo];
    if (c.renasceEm) {
      if (t < c.renasceEm) return;
      c.renasceEm = 0; c.vida = c.vidaMax; c.x = c.origemX; c.y = c.origemY; c.dur = 0; c.voltando = false; c.danos.clear(); this.reposicionar(c); return;
    }
    if (t < c.livreEm) return;
    if (c.aviso) { this.soltarPancada(c); return; }
    if (c.recuperaEm && t >= c.recuperaEm) { c.recuperaEm = 0; if (!c.alvo) c.voltando = true; }
    const longe = Math.max(Math.abs(c.x - c.origemX), Math.abs(c.y - c.origemY));
    if (c.alvo && (c.alvo.renasceEm || !this.jogadores.has(c.alvo.d.id) || longe > COLEIRA || this.mapa.seguro(c.alvo.x, c.alvo.y) || chebyshev(c, c.alvo) > 12)) { if (longe > COLEIRA) { c.alvo = null; c.voltando = true; } else this.trocarAlvo(c); }
    if (c.voltando) {
      this.acalmar(c);
      if (longe <= 1) { c.voltando = false; c.vida = c.vidaMax; c.danos.clear(); this.mudou(c); return; }
      if (!this.rumo(c, c.origemX, c.origemY, def.passo * 0.7)) { c.x = c.origemX; c.y = c.origemY; c.dur = 0; this.reposicionar(c); }
      return;
    }
    if (!c.alvo && def.agressivo) {
      let d = VISAO_CRIATURA + 1;
      for (const e of this.vizinhos(c.x, c.y, VISAO_CRIATURA, VISAO_CRIATURA)) {
        if (e.classe === 'j' && !e.renasceEm && !this.mapa.seguro(e.x, e.y) && (def.chefe || this.nivel(e, 'combate') < def.nivel + 4) && chebyshev(c, e) < d) { d = chebyshev(c, e); c.alvo = e; }
      }
    }
    if (c.alvo) {
      const p = c.alvo;
      if (!p.agressor) p.agressor = c;
      this.abrirLuta(c);
      if (def.chefe) { this.manhas(c); if (c.alvo !== p) return; }
      this.lutar(c, p); return;
    }
    if (this.sorte() < 0.3) {
      const dx = ((this.sorte() * 3) | 0) - 1, dy = ((this.sorte() * 3) | 0) - 1;
      if ((dx || dy) && Math.abs(c.x + dx - c.origemX) <= 4 && Math.abs(c.y + dy - c.origemY) <= 4 && this.mapa.podePasso(c.x, c.y, dx, dy)) this.andar(c, dx, dy, def.passo * 1.6, def.passo * 2.2);
    }
    c.livreEm = Math.max(c.livreEm, t + 700 + this.sorte() * 1800);
  }

  /** O golpe anunciado cai agora, em quem ainda estiver na área. O de evento só atinge quem se inscreveu. */
  private soltarPancada(c: Criatura) {
    const a = c.aviso!, g = ficha(c.tipo).pancada!, t = this.agora; c.aviso = null; this.avisos.delete(c); c.pancadaEm = t + g.cada; c.golpeEm = t + GOLPE_CRIATURA;
    for (const e of [...this.vizinhos(a.x, a.y, a.raio, a.raio)]) if (e.classe === 'j' && !e.renasceEm && !this.mapa.seguro(e.x, e.y) && (!c.evento || this.eventos!.naLuta(c.evento, e))) this.atingir(c, e, g.forca);
  }
  /** Com um alvo: anuncia o golpe forte, atira, persegue ou bate. */
  private lutar(c: Criatura, p: Jogador) {
    const t = this.agora, def = ficha(c.tipo), dist = chebyshev(c, p), g = def.pancada;
    if (g && t >= c.pancadaEm && dist <= (g.onde === 'si' ? g.raio : g.raio + 1)) {
      const o = g.onde === 'si' ? c : p; c.aviso = { x: o.x, y: o.y, raio: g.raio, desde: t, fim: t + g.aviso }; c.livreEm = t + g.aviso; this.avisos.add(c);
      this.efeito(o, { k: 'aviso', i: c.id, r: g.raio, ms: g.aviso }); return;
    }
    if (def.alcance && dist > 1 && dist <= def.alcance && this.mapa.linhaLivre(c.x, c.y, p.x, p.y)) {
      if (t < c.golpeEm) return;
      c.golpeEm = t + GOLPE_CRIATURA; this.efeito(p, { k: 'tiro', de: [c.x, c.y] }); this.atingir(c, p); return;
    }
    if (dist > 1) { if (!this.rumo(c, p.x, p.y, def.passo)) c.livreEm = t + 400; return; }
    if (t < c.golpeEm) return;
    c.golpeEm = t + GOLPE_CRIATURA; this.atingir(c, p);
  }
  /** Vez de uma criatura de evento. Quem escolhe o alvo e o destino é o motor; sem inscrito por perto, ela segue para a meta. */
  private passoDeEvento(c: Criatura) {
    const t = this.agora; if (t < c.livreEm) return;
    if (c.aviso) { this.soltarPancada(c); return; }
    const def = ficha(c.tipo), p = c.alvo = this.eventos!.escolherAlvo(c);
    if (p) { c.rota = undefined; if (!p.agressor) p.agressor = c; this.abrirLuta(c); this.lutar(c, p); return; }
    const m = c.meta; if (!m) { c.livreEm = t + 500; return; }
    if (chebyshev(c, m) <= 1) { if (t >= c.golpeEm) { c.golpeEm = t + GOLPE_CRIATURA; this.eventos!.golpearMeta(c); } return; }
    if (!c.rota?.length) c.rota = this.mapa.caminho(c.x, c.y, m.x, m.y, 1) ?? [];
    const k = c.rota.shift(); if (k === undefined) { c.livreEm = t + 1000; return; }
    this.andar(c, k % this.mapa.lado - c.x, ((k / this.mapa.lado) | 0) - c.y, def.passo, Math.round(def.passo * 1.4));
  }

  private rumo(c: Criatura, x: number, y: number, passo: number) {
    const dx = Math.sign(x - c.x), dy = Math.sign(y - c.y);
    for (const [a, b] of [[dx, dy], [dx, 0], [0, dy], [dx, dy ? -dy : 1], [dx ? -dx : 1, dy]]) {
      if ((a || b) && this.mapa.podePasso(c.x, c.y, a, b)) { this.andar(c, a, b, Math.round(passo), Math.round(passo * 1.4)); return true; }
    }
    return false;
  }

  // ===== piloto (executor de planos) =======================================
  /** Reações de sobrevivência. Devolve true se já usou a vez do personagem. */
  private instintos(p: Jogador): boolean {
    const i = p.d.instintos, pct = (p.d.vida / this.vidaMaxima(p)) * 100;
    if (pct < i.curar_abaixo && this.agora >= p.comerEm) {
      const falta = this.vidaMaxima(p) - p.d.vida;
      const comidas = Object.keys(p.d.mochila).filter(k => ITENS[k].cura).sort((a, b) => Math.abs(ITENS[a].cura! - falta) - Math.abs(ITENS[b].cura! - falta));
      if (comidas.length) this.comer(p, comidas[0]);
    }
    if (i.esquivar && this.avisos.size && this.esquivar(p)) return true;
    const g = this.guarda(p), forte = p.agressor; // inimigo que a guarda não aceita: recua antes de apanhar
    if (g && forte && !forte.evento && !p.fuga && CRIATURAS[forte.tipo].nivel > this.tetoDa(p, g) && !this.mapa.seguro(p.x, p.y)) {
      const e = p.d.plano!; if (p.foco) p.evitar.set(p.foco.id, this.agora + 10 * 60_000);
      p.fuga = true; p.foco = null; p.rota = null; this.largar(p); e.recuos = (e.recuos ?? 0) + 1;
      this.evento(p, 'fuga', `${CRIATURAS[forte.tipo].nome} (nível ${CRIATURAS[forte.tipo].nivel}) passa do limite da guarda: recuando para a vila.`);
      if (e.recuos >= MAX_RECUOS) e.recolher = `${MAX_RECUOS} recuos por criaturas acima do limite da guarda.`;
    }
    if (!p.fuga && p.d.vida / this.vidaMaxima(p) * 100 < i.fugir_abaixo) {
      p.fuga = true; p.foco = null; p.rota = null; this.largar(p); this.evento(p, 'fuga', 'Vida baixa: recuando para a vila.');
    }
    if (p.fuga) {
      if (this.mapa.seguro(p.x, p.y)) { p.rota = null; if (p.d.vida >= this.vidaMaxima(p) * 0.85) p.fuga = false; else return true; }
      else { this.aproximar(p, this.mapa.nascimento.x, this.mapa.nascimento.y, 3); return true; }
    }
    if (p.d.plano?.recolher) return false;
    const a = p.agressor;
    if (a && i.revidar && p.foco?.tipo !== 'atacar' && chebyshev(p, a) <= 2 && ficha(a.tipo).nivel <= this.nivel(p, 'combate') + 6) {
      this.largar(p); p.rota = null; p.foco = { tipo: 'atacar', id: a.id, auto: true };
    }
    return false;
  }

  /** Sai de um golpe anunciado, depois de um tempo de reação. Devolve true se usou a vez. */
  private esquivar(p: Jogador): boolean {
    for (const c of this.avisos) {
      const a = c.aviso!, d = chebyshev(p, a); if (d > a.raio + 1 || c.evento && !this.eventos!.naLuta(c.evento, p)) continue;
      if (d > a.raio) return p.foco?.tipo === 'atacar' && chebyshev(p, this.entidades.get(p.foco.id) ?? p) > 1; // já fora: não volta para dentro
      if (this.agora < a.desde + REACAO) return false;
      let melhor: number[] | null = null, nota = -Infinity;
      for (const [x, y] of [[1, 0], [-1, 0], [0, 1], [0, -1], [1, 1], [1, -1], [-1, 1], [-1, -1]]) {
        const longe = Math.max(Math.abs(p.x + x - a.x), Math.abs(p.y + y - a.y)); if (longe <= d) continue;
        // Entre saídas iguais, a que fica perto da toca da criatura: levá-la para longe faria a luta recomeçar.
        const n = -Math.hypot(p.x + x - c.origemX, p.y + y - c.origemY) - (x && y ? 0.5 : 0);
        if (n > nota && this.mapa.podePasso(p.x, p.y, x, y)) { nota = n; melhor = [x, y]; }
      }
      if (!melhor) return false;
      this.largar(p); p.rota = null; this.andar(p, melhor[0], melhor[1], PASSO, PASSO_DIAGONAL); return true;
    }
    return false;
  }

  private contarFeito(e: EstadoPlano) { e.avancou = true; if (++e.feito === 1) e.primeiroEm = e.ativoPasso ?? 0; }
  private proximoPasso(p: Jogador) {
    const e = p.d.plano!, s = e.plano.passos[e.indice], ms = e.ativoPasso ?? 0; (e.duracoes ??= [])[e.indice] = { ms, feito: e.feito };
    if (ms >= 60_000 && s.quantidade && e.feito >= s.quantidade) this.evento(p, 'etapa', `Passo ${e.indice + 1} de ${e.plano.passos.length} concluído em ${tempoCurto(ms)}: ${descreverPasso(s)}.`);
    e.ativoPasso = 0; delete e.primeiroEm; delete e.semAlvoDesde; delete e.ocorrencia; e.indice++; e.feito = 0; delete e.prazo; p.guardando = false; p.esperaAte = 0; p.sujo = true;
  }

  /** Caminha até uma estrutura; falha o plano se não houver caminho. */
  private naEstrutura(p: Jogador, tipo: Estrutura['tipo'], quadro?: string) {
    const e = quadro ? this.mapa.estruturas.find(q => q.tipo === tipo && q.quadro === quadro)! : this.estrutura[tipo], r = this.aproximar(p, e.x, e.y, 1);
    if (r === 'impossivel') this.encerrarPlano(p, 'falhou', `Sem caminho até ${e.nome}.`);
    return r === 'chegou';
  }

  private depositar(p: Jogador, item?: string, n = Infinity) {
    let total = 0;
    for (const k of item ? [item] : Object.keys(p.d.mochila).filter(guardavel)) {
      const q = Math.min(n, p.d.mochila[k] ?? 0, ESPACOS_COFRE - contar(p.d.cofre)); if (q <= 0) continue;
      this.tirarDe(p.d.mochila, k, q); p.d.cofre[k] = (p.d.cofre[k] ?? 0) + q; total += q;
    }
    if (total) p.sujo = true;
    return total;
  }

  private conduzir(p: Jogador) {
    const e = p.d.plano!, t = this.agora, passo = e.plano.passos[e.indice];
    const falhar = (texto: string) => this.encerrarPlano(p, 'falhou', `Passo ${e.indice + 1} falhou: ${texto}`);
    if (!passo) {
      e.volta++; e.indice = 0;
      if (e.plano.repetir !== 0 && e.volta >= e.plano.repetir) this.encerrarPlano(p, 'concluido', `Plano concluído${e.plano.nome ? `: ${e.plano.nome}` : ''}.`);
      else if (!e.avancou) this.encerrarPlano(p, 'falhou', 'A última volta não rendeu nada, então o plano parou.');
      e.avancou = false; p.sujo = true; return;
    }
    if (e.recolher) { // a guarda deu o plano como inviável: primeiro a segurança, depois o motivo
      if (this.mapa.seguro(p.x, p.y) || this.aproximar(p, this.mapa.nascimento.x, this.mapa.nascimento.y, 3) !== 'indo') this.encerrarPlano(p, 'falhou', `Plano encerrado pela guarda, em segurança: ${e.recolher}`);
      return;
    }
    if (p.guardando) { // mochila cheia no meio da coleta
      const vende = p.d.instintos.mochila_cheia === 'vender';
      if (!this.naEstrutura(p, vende ? 'mercadora' : 'cofre')) return;
      if (vende) { let o = 0; for (const k of Object.keys(p.d.mochila).filter(guardavel)) o += this.venderNpc(p, k, p.d.mochila[k]); if (o) this.evento(p, 'venda', `Mochila cheia: vendeu tudo por ${o} de ouro.`); }
      else this.depositar(p);
      p.guardando = false;
      if (this.espaco(p) < 1) falhar('a mochila está cheia de comida ou equipamento, ou o cofre lotou.');
      return;
    }
    if (t < p.esperaAte) return;

    switch (passo.acao) {
      case 'coletar': case 'cacar': {
        const g = e.plano.guarda;
        if (passo.acao === 'coletar') { const r = RECURSOS[passo.alvo!]; if (this.nivel(p, r.pericia) < r.nivel) { falhar(`${r.nome} exige ${PERICIAS[r.pericia]} nível ${r.nivel}; o seu é ${this.nivel(p, r.pericia)}.`); return; } }
        if (g && this.abastecer(p, e, g)) return;
        // Um passo longo gasta uma peça inteira: se a rotina prevê conserto e o ouro dá, não espera chegar a vez dele.
        if (!CRIATURAS[passo.alvo!]?.chefe && e.plano.passos.some(s => s.acao === 'consertar') && Object.values(p.d.equipado).some(k => (p.d.desgaste?.[k] ?? 0) >= DESGASTE_CRITICO && p.d.ouro >= this.precoConserto(p, k))) {
          if (this.naEstrutura(p, 'forja')) this.consertar(p, 30);
          return;
        }
        if (this.espaco(p) < 1) {
          if (p.d.instintos.mochila_cheia === 'parar') { falhar('mochila cheia (o instinto está em "parar").'); return; }
          p.guardando = true; return;
        }
        if (!CRIATURAS[passo.alvo!]?.chefe) { // recupera o fôlego entre uma luta e outra; na próxima pancada, volta a lutar
          const v = p.d.vida / this.vidaMaxima(p);
          if (v < DESCANSA_ABAIXO) p.descansando = true; else if (v > 0.9) p.descansando = false;
          if (p.descansando && !p.agressor) { p.esperaAte = t + 500; return; }
        }
        const sobra = this.montePerto(p, false, 25); // o que não coube da outra vez vem antes do próximo alvo
        if (sobra) { p.foco = { tipo: 'pegar', id: 's' + sobra.id }; return; }
        const alvo = this.procurar(p, passo.acao, passo.alvo!);
        if (alvo) { p.foco = { tipo: passo.acao === 'coletar' ? 'coletar' : 'atacar', id: alvo.id }; delete e.semAlvoDesde; }
        else {
          p.esperaAte = t + 1500; // tudo esgotado: aproxima-se da região e espera renascer
          const todos: (NoRecurso | Criatura)[] = passo.acao === 'coletar' ? this.porTipo.get(passo.alvo!)! : this.criaturas.filter(c => c.tipo === passo.alvo), lista = g ? todos.filter(this.permitido(p, g)) : todos;
          e.semAlvoDesde ??= e.ativo ?? 0;
          if (!lista.length || g && !CRIATURAS[passo.alvo!]?.chefe && (e.ativo ?? 0) - e.semAlvoDesde > SEM_ALVO) { e.recolher = 'nenhum alvo ao alcance por um caminho que a guarda aceite.'; p.esperaAte = 0; return; }
          const perto = lista.reduce((a, b) => (chebyshev(p, a) <= chebyshev(p, b) ? a : b));
          if (chebyshev(p, perto) > 8) { const r = this.rota(p, perto.x, perto.y, 6, true); if (r) { p.rota = r; p.rotaPara = 'espera'; } }
        }
        return;
      }
      case 'ir': {
        const l = LUGARES.find(q => q.id === passo.alvo), x = l?.x ?? passo.x!, y = l?.y ?? passo.y!;
        const r = this.aproximar(p, x, y, l ? 3 : this.mapa.livre(x, y) ? 0 : 1);
        if (r === 'impossivel') falhar('não há caminho até lá.'); else if (r === 'chegou') this.proximoPasso(p);
        return;
      }
      case 'fabricar': this.fabricar(p, passo.item!, passo.quantidade!, falhar); return;
      case 'vender': {
        if (!this.naEstrutura(p, 'mercadora')) return;
        const itens = passo.item ? [passo.item] : Object.keys(p.d.mochila).filter(guardavel); let ouro = 0, total = 0;
        for (const k of itens) { const n = Math.min(passo.quantidade ?? Infinity, p.d.mochila[k] ?? 0); if (n > 0) { ouro += this.venderNpc(p, k, n); total += n; } }
        if (ouro) e.avancou = true;
        this.evento(p, 'venda', ouro ? `Vendeu ${total}× ${passo.item ? ITENS[passo.item].nome : 'itens'} por ${ouro} de ouro.` : 'Nada para vender na mochila.'); this.proximoPasso(p); return;
      }
      case 'comprar': {
        if (!this.naEstrutura(p, 'mercadora')) return;
        const n = Math.min(passo.quantidade!, this.espaco(p)), custo = n * ITENS[passo.item!].loja!;
        if (n < 1) { falhar('a mochila está cheia.'); return; }
        if (p.d.ouro < custo) { falhar(`custa ${custo} de ouro e você tem ${p.d.ouro}.`); return; }
        this.gastarOuro(p, custo, 'mercadora'); this.receber(p, passo.item!, n); this.proximoPasso(p); return;
      }
      case 'ampliar_mochila': {
        const custo = this.precoAlforje(p);
        if (custo === null) { falhar('a mochila já está no tamanho máximo.'); return; }
        if (p.d.ouro < custo) { falhar(`a próxima ampliação custa ${custo} de ouro e você tem ${p.d.ouro}.`); return; }
        if (!this.naEstrutura(p, 'mercadora')) return;
        this.gastarOuro(p, custo, 'alforjes'); p.d.alforjes = (p.d.alforjes ?? 0) + 1; e.avancou = true;
        this.evento(p, 'melhoria', `Mochila ampliada: agora leva ${this.capacidade(p)} unidades.`); this.proximoPasso(p); return;
      }
      case 'consertar': { // no meio de uma rotina, só vale a viagem se algo estiver bem gasto
        const minimo = e.plano.repetir === 1 ? 1 : 30;
        if (!Object.values(p.d.equipado).some(k => (p.d.desgaste?.[k] ?? 0) >= minimo)) { this.proximoPasso(p); return; }
        if (!this.naEstrutura(p, 'forja')) return;
        this.consertar(p, minimo); this.proximoPasso(p); return;
      }
      case 'anunciar': { // "até N à venda": repetir a rotina não empilha anúncios
        if (!this.naEstrutura(p, 'mercado')) return;
        const k = passo.item!, falta = passo.quantidade! - this.mercado.aberto(p, 'venda', k), n = Math.min(falta, (p.d.mochila[k] ?? 0) + (p.d.cofre[k] ?? 0));
        if (n > 0) { const r = this.mercado.anunciar(p, k, n, passo.preco!); this.evento(p, r.ok ? 'mercado' : 'aviso', r.ok ? r.valor!.texto : r.erro); if (r.ok) e.avancou = true; }
        else if (falta > 0) this.evento(p, 'aviso', `Não há ${ITENS[k].nome} para anunciar.`);
        this.proximoPasso(p); return;
      }
      case 'encomendar': {
        if (!this.naEstrutura(p, 'mercado')) return;
        const k = passo.item!, preco = passo.preco!, aberto = this.mercado.aberto(p, 'compra', k);
        if (!e.feito) { // na chegada: completa a encomenda até N, com o ouro que houver
          e.feito = 1; const falta = passo.quantidade! - aberto, n = Math.min(falta, Math.floor(p.d.ouro / preco), this.mercado.podeComprar(p, k), this.mercado.espacoNoCofre(p));
          if (n > 0) {
            const r = this.mercado.encomendar(p, k, n, preco); if (!r.ok) { falhar(r.erro); return; }
            this.evento(p, 'mercado', r.valor!.texto + (n < falta ? ` Pediu ${n} de ${falta}: o ouro, o cofre ou o limite de compra não deu para mais.` : '')); e.avancou = true;
          } else if (falta > 0 && !aberto) { falhar(p.d.ouro < preco ? `uma unidade de ${ITENS[k].nome} a ${preco} não cabe nos seus ${p.d.ouro} de ouro.` : `o cofre ou o limite de compra a cada 4 horas não permite encomendar mais ${ITENS[k].nome}.`); return; }
          if (passo.segundos) { e.prazo = t + passo.segundos * 1000; return; }
        } else if (aberto && t < e.prazo!) { p.esperaAte = t + 1000; return; }
        this.proximoPasso(p); return;
      }
      case 'depositar': if (this.naEstrutura(p, 'cofre')) { this.depositar(p, passo.item, passo.quantidade); this.proximoPasso(p); } return;
      case 'retirar': {
        if (!this.naEstrutura(p, 'cofre')) return;
        const n = Math.min(passo.quantidade!, p.d.cofre[passo.item!] ?? 0, this.espaco(p));
        if (n < 1) { falhar(p.d.cofre[passo.item!] ? 'a mochila está cheia.' : `não há ${ITENS[passo.item!].nome} no cofre.`); return; }
        this.tirarDe(p.d.cofre, passo.item!, n); p.d.mochila[passo.item!] = (p.d.mochila[passo.item!] ?? 0) + n; this.proximoPasso(p); return;
      }
      case 'largar': { const r = this.largarItem(p, passo.item!, passo.quantidade); if (r.ok) this.proximoPasso(p); else falhar(r.erro); return; }
      case 'pegar': {
        const s = this.montePerto(p, true); if (!s) { this.proximoPasso(p); return; }
        if (this.espaco(p) < 1) { falhar('a mochila está cheia.'); return; }
        p.foco = { tipo: 'pegar', id: 's' + s.id }; return;
      }
      case 'equipar': case 'comer': {
        if (passo.acao === 'comer' && t < p.comerEm) return;
        if (passo.acao === 'equipar' && p.d.equipado[ITENS[passo.item!].slot!] === passo.item) { this.proximoPasso(p); return; }
        const r = passo.acao === 'equipar' ? this.equipar(p, passo.item!) : this.comer(p, passo.item!);
        if (r.ok) this.proximoPasso(p); else falhar(r.erro); return;
      }
      case 'entregar_contratos': {
        if (!this.naEstrutura(p, 'quadro', passo.alvo)) return;
        if (this.contratos.entregar(p, passo.alvo ?? 'vila')) e.avancou = true; else this.evento(p, 'aviso', 'Nada pronto para entregar neste quadro.');
        this.proximoPasso(p); return;
      }
      case 'seguir': {
        const g = this.grupos.de(p); if (!g) { falhar('você não está em um grupo.'); return; }
        const m = passo.alvo ? g.membros.find(q => q.nome.toLowerCase() === passo.alvo!.trim().toLowerCase()) : g.membros.find(q => q.id === g.lider);
        if (!m) { falhar(`${passo.alvo} não está no seu grupo (${g.membros.map(q => q.nome).join(', ')}).`); return; }
        if (m.id === p.d.id) { falhar('quem lidera é você; diga em "alvo" quem seguir.'); return; }
        const l = this.jogadores.get(m.id); if (!l) { falhar(`${m.nome} saiu do vale.`); return; }
        if (passo.segundos) { e.prazo ??= t + passo.segundos * 1000; if (t >= e.prazo) { this.proximoPasso(p); return; } }
        const luta = this.lutaDoGrupo(p, l, g); if (luta) { p.foco = { tipo: 'atacar', id: luta.id }; return; }
        if (l.renasceEm || chebyshev(p, l) <= 2) { p.esperaAte = t + 150; return; }
        const r = this.mapa.caminho(p.x, p.y, l.x, l.y, 2);
        if (!r) { p.esperaAte = t + 1000; return; }
        // Quem é seguido se mexe: anda um trecho curto e recalcula.
        p.rota = r.slice(0, r.length > 14 ? 8 : 3); p.rotaPara = 'seguir'; if (p.rota.length) this.seguirRota(p); return;
      }
      case 'reunir_grupo': {
        const g = this.grupos.de(p); if (!g) { falhar('você não está em um grupo.'); return; }
        const outros = this.grupos.presentes(g).filter(q => q !== p); if (!outros.length) { falhar('ninguém mais do grupo está no vale.'); return; }
        const faltam = outros.filter(q => q.renasceEm || chebyshev(p, q) > 6); e.prazo ??= t + passo.segundos! * 1000;
        if (!faltam.length) { this.evento(p, 'grupo', 'Grupo reunido.'); this.proximoPasso(p); }
        else if (t >= e.prazo) falhar(`o grupo não se reuniu a tempo; faltou ${faltam.map(q => q.d.nome).join(', ')}.`);
        else p.esperaAte = t + 400;
        return;
      }
      case 'evento': this.passoEvento(p, e, falhar); return;
      case 'trocar': {
        if (!this.eventos) { falhar('os eventos estão desligados neste servidor.'); return; }
        if (!this.naEstrutura(p, 'mercadora')) return;
        const r = this.premios.trocar(p, passo.alvo!); if (!r.ok) { falhar(r.erro); return; }
        e.avancou = true; this.evento(p, 'premio', r.valor!); this.proximoPasso(p); return;
      }
      case 'esperar': if (e.feito) this.proximoPasso(p); else { e.feito = 1; p.esperaAte = t + passo.segundos! * 1000; } return;
    }
  }

  /** Espera abrir, se inscreve, vai até lá e luta até o fim. É o ingresso explícito de rotinas e agentes. */
  private passoEvento(p: Jogador, e: EstadoPlano, falhar: (t: string) => void) {
    const ev = this.eventos, t = this.agora, passo = e.plano.passos[e.indice], m = MODELOS[passo.alvo as ModeloId]; if (!ev || !m) { falhar('os eventos estão desligados neste servidor.'); return; }
    const o = ev.atual(m.id);
    if (e.ocorrencia && o?.id !== e.ocorrencia) { if (ev.contou(e.ocorrencia, p.d.id)) e.avancou = true; this.proximoPasso(p); return; } // acabou, com vitória ou não
    if (!o || o.estado === 'agendada') {
      e.prazo ??= t + passo.segundos! * 1000; if (t >= e.prazo) { this.evento(p, 'aviso', `${m.nome} não abriu a tempo.`); this.proximoPasso(p); return; }
      p.esperaAte = t + 1000; return;
    }
    if (!e.ocorrencia) {
      const r = ev.inscrever(p, o.id); if (!r.ok) { if (this.nivel(p, 'combate') < m.minimo) falhar(r.erro); else { this.evento(p, 'aviso', r.erro); this.proximoPasso(p); } return; }
      e.ocorrencia = o.id; delete e.prazo;
    }
    if (!ev.inscrito(o.id, p.d.id)) { this.proximoPasso(p); return; } // saiu do evento
    const v = p.d.vida / this.vidaMaxima(p); if (o.estado !== 'ativa' && v < 0.9 && !p.agressor) { p.esperaAte = t + 500; return; }
    const alvo = ev.alvoPara(p, o.id); if (alvo) { p.foco = { tipo: 'atacar', id: alvo.id }; return; }
    const onde = ev.postoPara(p, o.id), r = this.aproximar(p, onde.x, onde.y, onde.dist);
    if (r === 'impossivel') falhar('não há caminho até lá.'); else if (r === 'chegou') p.esperaAte = t + 300;
  }

  private permitido(p: Jogador, g: Guarda) { const f = this.dentroDa(g, this.nivel(p, 'combate')); return (e: NoRecurso | Criatura) => f(e.classe === 'c' ? { x: e.origemX, y: e.origemY } : e); }

  /** Comida abaixo do mínimo da guarda: busca no cofre, depois compra pão dentro do orçamento. Devolve true se usou a vez. */
  private abastecer(p: Jogador, e: EstadoPlano, g: Guarda): boolean {
    const come = (m: Record<string, number>) => Object.keys(m).filter(k => ITENS[k].cura), tem = () => come(p.d.mochila).reduce((s, k) => s + p.d.mochila[k], 0);
    if (!g.comida_minima) return false;
    if (tem() >= g.comida_minima && (!e.abastecendo || tem() >= g.comida_alvo)) { e.abastecendo = false; e.semComida = false; return false; }
    if (e.semComida) return false; // já decidiu seguir assim
    e.abastecendo = true; const cheia = p.d.instintos.mochila_cheia, falta = g.comida_alvo - tem();
    if (this.espaco(p) < 1 && cheia !== 'parar') { p.guardando = true; return true; } // esvazia do jeito que o instinto manda e volta aqui
    if (come(p.d.cofre).length && this.espaco(p) >= 1) {
      if (!this.naEstrutura(p, 'cofre')) return true;
      if (cheia === 'depositar' && this.espaco(p) < falta) this.depositar(p);
      const antes = tem();
      for (const k of come(p.d.cofre).sort((a, b) => ITENS[a].preco - ITENS[b].preco)) { // a mais simples primeiro: poção fica para quando fizer falta
        const n = Math.min(g.comida_alvo - tem(), p.d.cofre[k], this.espaco(p)); if (n < 1) break;
        this.tirarDe(p.d.cofre, k, n); p.d.mochila[k] = (p.d.mochila[k] ?? 0) + n;
      }
      if (tem() > antes) { p.sujo = true; this.evento(p, 'reabastecer', `Reabasteceu no cofre: ${tem() - antes} comida(s).`); }
      if (tem() >= g.comida_alvo) return true;
    }
    const preco = ITENS.pao.loja!, verba = Math.min(g.orcamento_comida - (e.gastoComida ?? 0), p.d.ouro);
    if (Math.min(g.comida_alvo - tem(), Math.floor(verba / preco), this.espaco(p)) >= 1) {
      if (!this.naEstrutura(p, 'mercadora')) return true;
      if (cheia === 'vender' && this.espaco(p) < g.comida_alvo - tem()) { let o = 0; for (const k of Object.keys(p.d.mochila).filter(guardavel)) o += this.venderNpc(p, k, p.d.mochila[k]); if (o) this.evento(p, 'venda', `Abriu espaço para a comida: vendeu tudo por ${o} de ouro.`); }
      const n = Math.min(g.comida_alvo - tem(), Math.floor(verba / preco), this.espaco(p)), custo = n * preco;
      if (n >= 1) {
        this.gastarOuro(p, custo, 'mercadora'); e.gastoComida = (e.gastoComida ?? 0) + custo; this.receber(p, 'pao', n);
        this.evento(p, 'reabastecer', `Comprou ${n}× ${ITENS.pao.nome} por ${custo} de ouro (${e.gastoComida} de ${g.orcamento_comida} do orçamento de comida).`);
      }
    }
    e.abastecendo = false; if (tem() >= g.comida_minima) return true;
    const porque = `só ${tem()} comida(s) na mochila, nada no cofre e o orçamento de comida (${e.gastoComida ?? 0} de ${g.orcamento_comida}) ou o ouro (${p.d.ouro}) não dá para mais.`;
    if (g.sem_comida === 'continuar') { e.semComida = true; this.evento(p, 'aviso', `Seguindo sem reabastecer: ${porque}`); } else e.recolher = porque;
    return true;
  }

  private fabricar(p: Jogador, item: string, quantidade: number, falhar: (t: string) => void) {
    const e = p.d.plano!, r = RECEITAS[item], ing = Object.entries(r.ingredientes);
    if (this.nivel(p, 'oficio') < r.nivel) { falhar(`${ITENS[item].nome} exige Ofício nível ${r.nivel}; o seu é ${this.nivel(p, 'oficio')}.`); return; }
    if (p.d.ouro < (r.ouro ?? 0)) { falhar(`a oficina cobra ${r.ouro} de ouro por ${ITENS[item].nome} e você tem ${p.d.ouro}.`); return; }
    if (p.progresso) {
      if (this.agora < p.progresso.fim) return;
      p.progresso = null; this.mudou(p);
      if (ing.every(([k, n]) => (p.d.mochila[k] ?? 0) >= n)) {
        for (const [k, n] of ing) this.tirarDe(p.d.mochila, k, n);
        if (r.ouro) this.gastarOuro(p, r.ouro, 'oficina');
        this.receber(p, item, 1); this.ganharXp(p, 'oficio', r.xp); this.efeito(p, { k: 'item', i: p.id, t: item, q: 1 });
        this.contratos.registrar(p, 'fabricar', item); this.contarFeito(e);
        this.feitos?.fabricou(p, item);
        if (e.feito >= quantidade) { this.evento(p, 'oficio', `Fabricou ${quantidade}× ${ITENS[item].nome}.`); this.proximoPasso(p); }
      }
      return;
    }
    if (ing.every(([k, n]) => (p.d.mochila[k] ?? 0) >= n)) {
      if (!this.naEstrutura(p, r.estacao)) return;
      p.progresso = { tipo: 'fabricar', item, fim: this.agora + r.tempo, dur: r.tempo }; p.sujo = true; this.mudou(p); return;
    }
    // Faltou material na mochila: busca no cofre, tantos conjuntos quanto couberem.
    const falta = ing.filter(([k, n]) => (p.d.mochila[k] ?? 0) + (p.d.cofre[k] ?? 0) < n);
    if (falta.length) { falhar(`faltam materiais para ${ITENS[item].nome} (${falta.map(([k, n]) => `${ITENS[k].nome} ${(p.d.mochila[k] ?? 0) + (p.d.cofre[k] ?? 0)}/${n}`).join(', ')}).${e.feito ? ` Fez ${e.feito} de ${quantidade}.` : ''}`); return; }
    if (!this.naEstrutura(p, 'cofre')) return;
    for (const k of Object.keys(p.d.mochila)) if (guardavel(k) && !(k in r.ingredientes)) this.depositar(p, k);
    const porConjunto = ing.reduce((s, [, n]) => s + n, 0);
    const naMochila = ing.reduce((s, [k]) => s + (p.d.mochila[k] ?? 0), 0);
    const conjuntos = Math.min(quantidade - e.feito, Math.floor((this.espaco(p) + naMochila) / porConjunto));
    if (conjuntos < 1) { falhar('não há espaço na mochila para os materiais.'); return; }
    for (const [k, n] of ing) { const quer = n * conjuntos - (p.d.mochila[k] ?? 0); if (quer < 0) this.depositar(p, k, -quer); }
    for (const [k, n] of ing) {
      const q = Math.min(n * conjuntos - (p.d.mochila[k] ?? 0), p.d.cofre[k] ?? 0);
      if (q > 0) { this.tirarDe(p.d.cofre, k, q); p.d.mochila[k] = (p.d.mochila[k] ?? 0) + q; }
    }
    p.sujo = true;
  }

  /** Criatura que o seguido ataca ou que ameaça alguém do grupo ali perto. */
  private lutaDoGrupo(p: Jogador, l: Jogador, g: Grupo): Criatura | null {
    const vale = (c: Criatura | null | undefined) => (c && c.classe === 'c' && !c.renasceEm && !c.voltando && (!c.evento || this.eventos!.luta(c.evento, p)) && chebyshev(p, c) <= 12 && (p.evitar.get(c.id) ?? 0) < this.agora ? c : null);
    const doFoco = l.foco?.tipo === 'atacar' ? vale(this.entidades.get(l.foco.id) as Criatura | undefined) : null;
    if (doFoco && chebyshev(l, doFoco) <= 6) return doFoco;
    for (const q of [l, ...this.grupos.perto(g, p, 10)]) { const c = vale(q.agressor); if (c && chebyshev(q, c) <= 3) return c; }
    return null;
  }

  /** Alvo mais próximo que ninguém está usando, com caminho até ele. */
  private procurar(p: Jogador, acao: 'coletar' | 'cacar', tipo: string): NoRecurso | Criatura | null {
    const ocupados = new Map<string, number>();
    for (const q of this.jogadores.values()) if (q !== p && q.foco) ocupados.set(q.foco.id, (ocupados.get(q.foco.id) ?? 0) + 1);
    const chefe = acao === 'cacar' && CRIATURAS[tipo].chefe;
    const lista: (NoRecurso | Criatura)[] = acao === 'coletar'
      ? this.porTipo.get(tipo)!.filter(r => r.cargas > 0)
      : this.criaturas.filter(c => c.tipo === tipo && !c.renasceEm && !c.voltando);
    const g = this.guarda(p), serve = g && this.permitido(p, g);
    const ordenada = lista.filter(e => (!serve || serve(e)) && (p.evitar.get(e.id) ?? 0) < this.agora)
      .map(e => ({ e, d: chebyshev(p, e) + (chefe ? 0 : (ocupados.get(e.id) ?? 0) * 10) })).sort((a, b) => a.d - b.d);
    for (const { e } of ordenada.slice(0, 4)) {
      const rota = this.rota(p, e.x, e.y, 1, true);
      if (rota) { p.rota = rota; p.rotaPara = `${e.x},${e.y},1`; return e; }
      p.evitar.set(e.id, this.agora + 60_000);
    }
    return null;
  }
}
