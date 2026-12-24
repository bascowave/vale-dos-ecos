// Motor dos eventos: agenda, inscrição, fases, contribuição, recuperação e fechamento. As regras em números estão em ocorrencias.ts.
// agendada → anunciada → aberta → ativa → concluida | fracassada | cancelada. O que está gravado basta para continuar depois de reiniciar.
import {
  ABANDONO, CREDITO_MINIMO, ESCALA_MAXIMA, FASE_DO_ALFA, FOLGA_DO_ALFA, FORA_DO_AR, GRACA, HORAS_DA_INVASAO, IDS_MODELOS, JANELA, LOBOS_DO_UIVO, MINIMO_DA_PARTE, MINIMO_DE_JANELAS, MODELOS, NIVEL_INVASOR, ONDAS,
  PESO_DO_LIDER, REUNIR, SEM_NINGUEM, TETO_DA_PARTE, TETO_DO_GOLPE, TROCAS, VIDA_DO_MORADOR, VIDA_DO_MOURAO, VIDA_POR_EXTRA, VIDA_POR_LIDER_EXTRA, VOLTA_DO_ALFA, ficha, type Modelo, type ModeloId,
} from './ocorrencias.ts';
import { FAIXAS, METAS, MODOS_ECO, classificarEco, inicioDaSemana, inicioDoDia, modoDe, parteLimitada, pontosDe, semanaDe, somarPontos, type Faixa, type ModoEco } from './eco.ts';
import { descreverPremio, sortearPremio, type Premio } from './premios.ts';
import type { Banco, LinhaOcorrencia } from './banco.ts';
import type { Criatura, Jogador, Mundo, Resultado } from './mundo.ts';

export type Estado = 'agendada' | 'anunciada' | 'aberta' | 'ativa' | 'concluida' | 'fracassada' | 'cancelada';
type Modo = 'h' | 'r' | 'a';
type PorModo = Record<Modo, number>;
/** `contado`: esteve na área com a entrada aberta, então vale na escala, luta e apanha. Tudo por conta: cair da conexão não apaga nada. */
interface Inscrito { conta: number; nome: string; nivel: number; contado: boolean; saiu: boolean; dano: PorModo; sofrido: PorModo; objetivo: PorModo; mortes: number; janelas: number; janela: number; golpeEm: number }
interface Ponto { nome: string; x: number; y: number; vida: number; max: number; pessoa?: boolean }
export interface Ocorrencia {
  id: string; modelo: ModeloId; inicio: number; fim: number | null; estado: Estado; fase: number; semana: number;
  inscritos: Map<number, Inscrito>; n: number; decorrido: number; abertaEm: number; reunirEm: number; vazioDesde: number; gracaAte: number;
  pontos: Ponto[]; fila: number; nasceEm: number; abatidos: number; ondas: number; danoLider: number;
  chefe: Criatura | null; ajudantes: Criatura[]; creditados: Map<string, Set<number>>; motivo?: string;
}
export interface ResultadoEvento { id: string; modelo: ModeloId; nome: string; estado: Estado; elegivel: boolean; parte: number; pontos: number; modo: ModoEco; mortes: number; premio: Premio | null; motivo: string }

const falha = (erro: string): { ok: false; erro: string } => ({ ok: false, erro });
const zero = (): PorModo => ({ h: 0, r: 0, a: 0 });
const soma = (m: PorModo) => m.h + m.r + m.a;
const longe = (a: { x: number; y: number }, b: { x: number; y: number }) => Math.max(Math.abs(a.x - b.x), Math.abs(a.y - b.y));
const DIA = 86_400_000, HORA = 3_600_000;
const LUGAR_DOS_PONTOS = [{ nome: 'Mourão do poente', x: 97, y: 94 }, { nome: 'Mourão do meio', x: 101, y: 97 }, { nome: 'Mourão do nascente', x: 106, y: 94 }, { nome: 'Seu Nico', x: 101, y: 92, pessoa: true }];
const NASCENTES = [[95, 106], [101, 107], [107, 106], [112, 99], [112, 91]];
const DEFENDE = 3; // casas em volta do ponto que contam como segurá-lo

export class Eventos {
  readonly vivas = new Map<string, Ocorrencia>();
  versao = 1; // muda quando a tela precisa saber
  readonly aoTerminar = new Set<(conta: number, r: ResultadoEvento) => void>();
  private readonly mundo: Mundo;
  private readonly banco: Banco;
  private readonly sorte: () => number;
  private readonly recentes = new Map<string, Map<number, ResultadoEvento>>();
  private readonly fechando: { o: Ocorrencia; gravar: () => void; depois: () => void }[] = [];
  private em = 0;
  private ultimo: number;
  private avisoEm = 0;

  constructor(mundo: Mundo, banco: Banco, sorte: () => number) {
    this.mundo = mundo; this.banco = banco; this.sorte = sorte; this.ultimo = mundo.agora;
    for (const l of banco.ocorrenciasAbertas()) this.carregar(l);
  }

  // ===== agenda ============================================================
  /** A ocorrência em curso ou a próxima. */
  atual(modelo: ModeloId): Ocorrencia | undefined { for (const o of this.vivas.values()) if (o.modelo === modelo) return o; }
  private invasoes(perto: number) { const d = Math.floor(perto / DIA) * DIA; return [-1, 0, 1, 2].flatMap(n => HORAS_DA_INVASAO.map(h => d + n * DIA + h * HORA)); }
  private proximo(modelo: ModeloId): number {
    const t = this.mundo.agora;
    if (modelo === 'invasao_prado') return this.invasoes(t).find(i => i > t && !this.banco.existeOcorrencia(`${modelo}:${i}`))!;
    const [a, b] = this.banco.ultimaOcorrencia(modelo) ? VOLTA_DO_ALFA : [10 * 60_000, 20 * 60_000]; // na estreia não faz ninguém esperar uma hora
    const quando = Math.round(t + a + this.sorte() * (b - a)), perto = this.invasoes(t).find(i => Math.abs(quando - i) < FOLGA_DO_ALFA);
    return perto === undefined ? quando : perto + FOLGA_DO_ALFA + Math.round(this.sorte() * 600_000);
  }
  private agendar(modelo: ModeloId) {
    const inicio = this.proximo(modelo), o = this.nova(`${modelo}:${inicio}`, modelo, inicio);
    this.gravar(o); this.vivas.set(o.id, o); this.versao++;
  }
  private nova(id: string, modelo: ModeloId, inicio: number): Ocorrencia {
    return { id, modelo, inicio, fim: null, estado: 'agendada', fase: 0, semana: semanaDe(inicio), inscritos: new Map(), n: 0, decorrido: 0, abertaEm: 0, reunirEm: 0, vazioDesde: 0, gracaAte: 0, pontos: [], fila: 0, nasceEm: 0, abatidos: 0, ondas: 0, danoLider: 0, chefe: null, ajudantes: [], creditados: new Map() };
  }

  // ===== memória e disco ===================================================
  private linha(o: Ocorrencia): LinhaOcorrencia {
    const { inscritos, n, decorrido, pontos, abatidos, ondas, danoLider, motivo } = o;
    return { id: o.id, modelo: o.modelo, categoria: MODELOS[o.modelo].categoria, inicio: o.inicio, fim: o.fim, estado: o.estado, fase: o.fase, semana: o.semana, salvo: this.mundo.agora, dados: JSON.stringify({ inscritos: [...inscritos.values()], n, decorrido, pontos, abatidos, ondas, danoLider, motivo }) };
  }
  private gravar(o: Ocorrencia) { this.banco.gravarOcorrencia(this.linha(o)); }
  /** Junto com os personagens, na mesma transação: contribuição e prêmio andam no mesmo passo. */
  salvar() { for (const o of this.vivas.values()) if (o.estado !== 'agendada') this.gravar(o); }
  private carregar(l: LinhaOcorrencia) {
    const t = this.mundo.agora, d = JSON.parse(l.dados);
    if (!Object.hasOwn(MODELOS, l.modelo)) { this.banco.gravarOcorrencia({ ...l, fim: t, estado: 'cancelada', salvo: t }); return; }
    const o = this.nova(l.id, l.modelo as ModeloId, l.inicio); o.estado = l.estado as Estado; o.fase = l.fase;
    for (const i of d.inscritos ?? []) o.inscritos.set(i.conta, i);
    this.vivas.set(o.id, o);
    const parado = t - (o.estado === 'agendada' || o.estado === 'anunciada' ? Math.min(t, o.inicio) : l.salvo);
    if (parado > FORA_DO_AR) { this.cancelar(o, 'O servidor ficou fora do ar.'); return; }
    if (o.estado === 'aberta') { this.abrir(o); return; }
    if (o.estado !== 'ativa') return;
    // No meio da luta: volta ao começo da fase, com a contribuição de cada um e um tempo para chegarem.
    o.n = d.n; o.decorrido = d.decorrido; o.abatidos = d.abatidos; o.ondas = d.ondas; o.pontos = d.pontos; o.danoLider = 0; o.gracaAte = t + GRACA; o.nasceEm = t + 10_000;
    for (const i of o.inscritos.values()) i.golpeEm = 0;
    if (o.modelo === 'lobo_alfa') { this.surgirAlfa(o); const c = o.chefe!; c.vidaMax = this.vidaDoAlfa(o.n); c.vida = Math.round(c.vidaMax * FASE_DO_ALFA[o.fase]); if (o.fase === 1) this.uivar(o); }
    else if (o.fase === 3) this.surgirLider(o); else o.fila = this.tamanhoDaOnda(o);
  }

  // ===== inscrição =========================================================
  private dentro(o: Ocorrencia, p: { x: number; y: number }) { return longe(p, MODELOS[o.modelo]) <= MODELOS[o.modelo].raio; }
  private fechada(o: Ocorrencia) { return o.estado === 'ativa' && (o.modelo === 'lobo_alfa' ? !!o.chefe && o.chefe.vida <= o.chefe.vidaMax * 0.5 : o.fase === 3 && !!o.chefe && o.chefe.vida <= o.chefe.vidaMax * 0.5); }
  inscrever(p: Jogador, id: string): Resultado<string> {
    const o = this.vivas.get(id); if (!o) return falha('Esse evento já terminou.');
    const m = MODELOS[o.modelo], nivel = this.mundo.nivel(p, 'combate'), ja = o.inscritos.get(p.d.id);
    if (this.mundo.moradores.has(p.d.id)) return falha('Moradores não participam de eventos.');
    if (ja && !ja.saiu) return { ok: true, valor: `Você já está em ${m.nome}.` };
    if (nivel < m.minimo) return falha(`${m.nome} exige combate ${m.minimo}; o seu é ${nivel}.`);
    if (this.fechada(o)) return falha(`A entrada em ${m.nome} já fechou: a luta passou da metade.`);
    if (ja) ja.saiu = false;
    else o.inscritos.set(p.d.id, { conta: p.d.id, nome: p.d.nome, nivel, contado: false, saiu: false, dano: zero(), sofrido: zero(), objetivo: zero(), mortes: 0, janelas: 0, janela: -1, golpeEm: 0 });
    this.versao++;
    return { ok: true, valor: `Inscrição feita: ${m.nome}. ${o.estado === 'ativa' ? 'A luta já começou.' : o.estado === 'aberta' ? 'Está aberto: vá até lá.' : 'Esteja na área quando abrir.'}` };
  }
  sair(p: Jogador, id: string): Resultado<string> {
    const o = this.vivas.get(id), i = o?.inscritos.get(p.d.id); if (!o || !i || i.saiu) return falha('Você não está nesse evento.');
    if (i.contado) i.saiu = true; else o.inscritos.delete(p.d.id);
    for (const c of this.dela(o)) if (c.alvo === p) c.alvo = null;
    this.versao++; return { ok: true, valor: `Você saiu de ${MODELOS[o.modelo].nome}.` };
  }
  inscrito(id: string, conta: number) { const i = this.vivas.get(id)?.inscritos.get(conta); return !!i && !i.saiu; }
  /** Atacar o alvo por vontade própria é um jeito de se inscrever. */
  entrarNaLuta(p: Jogador, id: string): Resultado<string> { const o = this.vivas.get(id); return o && this.fechada(o) && !o.inscritos.get(p.d.id)?.contado ? falha('A entrada nesta luta já fechou.') : this.inscrever(p, id); }
  /** Pode mirar e bater. */
  luta(id: string, p: Jogador) { const o = this.vivas.get(id), i = o?.inscritos.get(p.d.id); return !!o && !!i && !i.saiu && (o.estado === 'aberta' || o.estado === 'ativa') && (i.contado || !this.fechada(o)); }
  /** Pode ser perseguido e ferido: quem só passa pela área nunca é. */
  naLuta(id: string, p: Jogador) { const o = this.vivas.get(id), i = o?.inscritos.get(p.d.id); return !!o && o.estado === 'ativa' && !!i && i.contado && !i.saiu; }
  /** Teve parte na luta que acabou. */
  contou(id: string, conta: number) { return !!this.recentes.get(id)?.get(conta)?.elegivel; }

  private presentes(o: Ocorrencia) { return [...o.inscritos.values()].flatMap(i => { const p = i.saiu ? undefined : this.mundo.jogadores.get(i.conta); return p && this.dentro(o, p) ? [{ i, p }] : []; }); }
  private contar(o: Ocorrencia, i: Inscrito, p: Jogador) {
    if (i.contado) return; i.contado = true; i.nivel = this.mundo.nivel(p, 'combate'); o.n++; this.versao++;
    if (o.estado !== 'ativa' || o.n < 2 || o.n > ESCALA_MAXIMA || !o.chefe) return;
    const extra = o.modelo === 'lobo_alfa' ? VIDA_POR_EXTRA : VIDA_POR_LIDER_EXTRA, c = o.chefe; // quem chega tarde soma só à vida que falta
    c.vida += Math.round(extra * c.vida / c.vidaMax); c.vidaMax += extra; this.mundo.mudou(c);
  }

  // ===== laço ==============================================================
  tick() {
    const t = this.mundo.agora; if (t < this.em) return; this.em = t + 250; const dt = Math.min(1000, Math.max(0, t - this.ultimo)); this.ultimo = t;
    for (const o of [...this.vivas.values()]) {
      try { this.passo(o, dt); } catch (e) { // um evento com defeito para sozinho: o vale e os outros eventos continuam
        this.mundo.falhas++; console.error(`Evento ${o.id} encerrado por erro`, e); if (this.vivas.has(o.id)) this.cancelar(o, 'Falha no evento.');
      }
    }
    for (const f of [...this.fechando]) this.fechar(f);
    for (const m of IDS_MODELOS) if (!this.atual(m)) this.agendar(m);
  }
  private passo(o: Ocorrencia, dt: number) {
    const t = this.mundo.agora, m = MODELOS[o.modelo];
    if (o.estado === 'agendada') { if (t >= o.inicio - m.anuncio) { o.estado = 'anunciada'; this.gravar(o); this.versao++; this.avisar(o, `${m.nome} abre em ${Math.max(1, Math.round((o.inicio - t) / 60_000))} min.`); } return; }
    if (o.estado === 'anunciada') { if (t >= o.inicio) { this.abrir(o); this.avisar(o, `${m.nome} abriu! Vá até a área para lutar.`); } return; }
    const la = this.presentes(o);
    if (o.estado === 'aberta') {
      if (!la.length) { o.reunirEm = 0; if (t - o.abertaEm >= SEM_NINGUEM) this.cancelar(o, 'Ninguém apareceu.'); return; }
      o.abertaEm = t; if (!o.reunirEm) { o.reunirEm = t + REUNIR; this.versao++; } if (t >= o.reunirEm) this.iniciar(o);
      return;
    }
    if (!this.fechada(o)) for (const { i, p } of la) this.contar(o, i, p);
    if (la.some(x => x.i.contado)) { o.vazioDesde = 0; o.gracaAte = 0; o.decorrido += dt; }
    else if (t >= o.gracaAte) { o.vazioDesde ||= t; o.decorrido += dt; if (t - o.vazioDesde >= ABANDONO) { this.reabrir(o); return; } }
    else return;
    if (o.decorrido >= m.limite) { this.terminar(o, 'fracassada', 'O tempo acabou.'); return; }
    if (o.modelo === 'lobo_alfa') this.passoDoAlfa(o); else this.passoDaInvasao(o, la);
  }
  private avisar(o: Ocorrencia, texto: string, tipo = 'ocorrencia') { for (const i of o.inscritos.values()) { const p = i.saiu ? undefined : this.mundo.jogadores.get(i.conta); if (p) this.mundo.evento(p, tipo, texto); } }

  private abrir(o: Ocorrencia) {
    o.estado = 'aberta'; o.abertaEm = this.mundo.agora; o.reunirEm = 0; o.fase = 0; o.n = 0;
    if (o.modelo === 'lobo_alfa') this.surgirAlfa(o); else o.pontos = this.montarPontos(1);
    this.gravar(o); this.versao++;
  }
  private iniciar(o: Ocorrencia) {
    const la = this.presentes(o); for (const { i, p } of la) this.contar(o, i, p);
    o.estado = 'ativa'; o.decorrido = 0; o.vazioDesde = 0; o.reunirEm = 0;
    if (o.modelo === 'lobo_alfa') { const c = o.chefe!, perdeu = c.vidaMax - c.vida; c.vidaMax = this.vidaDoAlfa(o.n); c.vida = c.vidaMax - perdeu; this.mundo.mudou(c); }
    else { o.pontos = this.montarPontos(o.n); o.fila = this.tamanhoDaOnda(o); o.nasceEm = this.mundo.agora + 3000; }
    this.gravar(o); this.versao++; this.avisar(o, `${MODELOS[o.modelo].nome} começou. ${MODELOS[o.modelo].fases[0].objetivo}`);
  }
  /** Todos foram embora: recomeça do zero, para ninguém voltar a uma luta já gasta. */
  private reabrir(o: Ocorrencia) {
    this.limpar(o); for (const i of [...o.inscritos.values()]) if (i.saiu) o.inscritos.delete(i.conta); else Object.assign(i, { contado: false, dano: zero(), sofrido: zero(), objetivo: zero(), mortes: 0, janelas: 0, janela: -1 });
    o.decorrido = 0; o.abatidos = 0; o.ondas = 0; o.danoLider = 0; o.vazioDesde = 0; o.gracaAte = 0; o.fila = 0; this.abrir(o);
    this.avisar(o, `${MODELOS[o.modelo].nome}: a área ficou vazia e a luta recomeçou do zero.`);
  }
  private dela(o: Ocorrencia) { return this.mundo.criaturasEvento.filter(c => c.evento === o.id); }
  private limpar(o: Ocorrencia) { for (const c of this.dela(o)) this.mundo.remover(c); o.chefe = null; o.ajudantes = []; o.creditados.clear(); }
  private mudarFase(o: Ocorrencia, n: number) { o.fase = n; this.gravar(o); this.versao++; this.avisar(o, `${MODELOS[o.modelo].fases[n].nome}: ${MODELOS[o.modelo].fases[n].objetivo}`, 'luta'); }
  private vaga(x: number, y: number) { for (let r = 0; r < 5; r++) for (let b = -r; b <= r; b++) for (let a = -r; a <= r; a++) if (Math.max(Math.abs(a), Math.abs(b)) === r && this.mundo.mapa.livre(x + a, y + b)) return { x: x + a, y: y + b }; return { x, y }; }

  // ===== Lobo Alfa =========================================================
  private vidaDoAlfa(n: number) { return ficha('lobo_alfa').vida + VIDA_POR_EXTRA * (Math.min(ESCALA_MAXIMA, Math.max(1, n)) - 1); }
  private surgirAlfa(o: Ocorrencia) { const m = MODELOS.lobo_alfa; o.chefe = this.mundo.surgir('lobo_alfa', m.x, m.y, o.id, this.vidaDoAlfa(1)); o.chefe.meta = { x: m.x, y: m.y }; }
  private uivar(o: Ocorrencia) {
    const c = o.chefe!, voltas = [[2, 0], [-2, 0], [0, 2], [0, -2], [2, 2]]; this.mundo.dizer(c, ficha('lobo_alfa').falas!.ajuda[0]);
    for (const [a, b] of voltas.slice(0, LOBOS_DO_UIVO[Math.min(ESCALA_MAXIMA, Math.max(1, o.n)) - 1])) { const v = this.vaga(c.x + a, c.y + b), l = this.mundo.surgir('lobo', v.x, v.y, o.id, ficha('lobo').vida); l.meta = { x: c.origemX, y: c.origemY }; o.ajudantes.push(l); }
  }
  private passoDoAlfa(o: Ocorrencia) {
    const c = o.chefe!, f = c.vida / c.vidaMax;
    if (o.fase === 0 && f <= FASE_DO_ALFA[1]) { this.mudarFase(o, 1); this.uivar(o); }
    if (o.fase === 1 && f <= FASE_DO_ALFA[2]) { this.mudarFase(o, 2); this.mundo.dizer(c, ficha('lobo_alfa').falas!.furia); }
  }

  // ===== Invasão do Prado ==================================================
  private montarPontos(n: number): Ponto[] { const k = Math.min(8, Math.max(1, n)); return LUGAR_DOS_PONTOS.map(p => { const max = Math.round((p.pessoa ? VIDA_DO_MORADOR : VIDA_DO_MOURAO) * (0.75 + 0.25 * k)); return { ...p, vida: max, max }; }); }
  private tamanhoDaOnda(o: Ocorrencia) { const w = ONDAS[o.fase]; return w.base + w.porPessoa * Math.min(8, Math.max(1, o.n)); }
  private pontoPara(x: number, y: number, o: Ocorrencia): Ponto {
    const deBoa = o.pontos.filter(p => !p.pessoa && p.vida > 0); if (deBoa.length < 3 && this.sorte() < 0.5 || !deBoa.length) return o.pontos.at(-1)!; // com um mourão no chão, parte da onda passa
    return deBoa[(this.sorte() * deBoa.length) | 0];
  }
  private surgirInvasor(o: Ocorrencia) {
    const w = ONDAS[o.fase], [x, y] = NASCENTES[(this.sorte() * NASCENTES.length) | 0], v = this.vaga(x, y), c = this.mundo.surgir(w.tipos[(this.sorte() * w.tipos.length) | 0], v.x, v.y, o.id, w.vida), p = this.pontoPara(v.x, v.y, o);
    c.meta = { x: p.x, y: p.y }; o.ajudantes.push(c);
  }
  private surgirLider(o: Ocorrencia) {
    const v = this.vaga(101, 106), nico = o.pontos.at(-1)!; o.chefe = this.mundo.surgir('espantalho', v.x, v.y, o.id, ficha('espantalho').vida + VIDA_POR_LIDER_EXTRA * (Math.min(ESCALA_MAXIMA, Math.max(1, o.n)) - 1)); o.chefe.meta = { x: nico.x, y: nico.y };
    this.versao++; this.mundo.dizer(o.chefe, ficha('espantalho').falas!.inicio);
  }
  private passoDaInvasao(o: Ocorrencia, la: { i: Inscrito; p: Jogador }[]) {
    const t = this.mundo.agora;
    if (o.fase < 3) {
      if (o.fila > 0 && t >= o.nasceEm) { o.fila--; o.nasceEm = t + 6000 / Math.min(8, Math.max(1, o.n)); this.surgirInvasor(o); }
      if (!o.fila && !o.ajudantes.length) { o.ondas++; o.nasceEm = t + 6000; this.mudarFase(o, o.fase + 1); if (o.fase < 3) o.fila = this.tamanhoDaOnda(o); }
    } else if (!o.chefe && t >= o.nasceEm) this.surgirLider(o);
    if (t < this.avisoEm) return; this.avisoEm = t + 5000;
    // Segurar o ponto vale crédito a quem está mesmo brigando por ele, não a quem fica parado ao lado.
    for (const { i, p } of la) if (i.contado && !p.renasceEm && t - i.golpeEm < 10_000 && this.valida(p) && o.pontos.some(q => q.vida > 0 && longe(p, q) <= DEFENDE && this.dela(o).some(c => longe(c, q) <= DEFENDE))) { i.objetivo[this.modo(p)] += 0.4; this.marcar(o, i); }
  }

  // ===== o que o mundo pergunta e conta ====================================
  /** Ordem humana recente, plano que está mesmo no evento ou alvo escolhido. Ficar parado revidando sozinho não conta. */
  private valida(p: Jogador) {
    const e = p.d.plano; if (e?.situacao === 'rodando') { const a = e.plano.passos[e.indice]?.acao; return a === 'evento' || a === 'seguir'; }
    return p.foco?.tipo === 'atacar' && !p.foco.auto || this.mundo.agora - p.ordemEm < 30_000;
  }
  private modo(p: Jogador): Modo { const m = this.mundo.controle(p); return m === 'm' ? 'r' : m; }
  private marcar(o: Ocorrencia, i: Inscrito) { const j = Math.floor(o.decorrido / JANELA); if (j !== i.janela) { i.janela = j; i.janelas++; } }
  private capanga(o: Ocorrencia, c: Criatura) { return o.modelo === 'invasao_prado' && c !== o.chefe; }
  tetoDoGolpe(c: Criatura) { const o = this.vivas.get(c.evento!); return o && this.capanga(o, c) ? Math.ceil(c.vidaMax * TETO_DO_GOLPE) : Infinity; }
  forca(c: Criatura) { const o = this.vivas.get(c.evento!); return !o ? 1 : this.capanga(o, c) ? NIVEL_INVASOR : c.tipo === 'lobo_alfa' && o.fase === 2 ? ficha(c.tipo).furia!.forca : 1; }

  aoFerir(c: Criatura, p: Jogador, dano: number) {
    const o = this.vivas.get(c.evento!), i = o?.inscritos.get(p.d.id); if (!o || !i) return;
    if (o.estado === 'aberta') this.iniciar(o); if (!i.contado) this.contar(o, i, p);
    if (c === o.chefe && c.vida <= c.vidaMax * 0.5 && c.vida + dano > c.vidaMax * 0.5) this.versao++; // a entrada fechou: o botão some da tela
    i.golpeEm = this.mundo.agora; if (!this.valida(p)) return;
    const m = this.modo(p); i.dano[m] += dano; this.marcar(o, i);
    if (o.modelo !== 'invasao_prado') return;
    if (c === o.chefe) { const teto = TETO_DA_PARTE / o.n, fez = (c.danos.get(p.d.id) ?? 0) / c.vidaMax; i.objetivo[m] += PESO_DO_LIDER * (Math.min(teto, fez) - Math.min(teto, fez - dano / c.vidaMax)); o.danoLider += dano / c.vidaMax; return; }
    let s = o.creditados.get(c.id); if (!s) o.creditados.set(c.id, s = new Set());
    if (!s.has(p.d.id) && (c.danos.get(p.d.id) ?? 0) >= c.vidaMax * CREDITO_MINIMO) { s.add(p.d.id); i.objetivo[m]++; }
  }
  aoSofrer(c: Criatura, p: Jogador, dano: number) {
    const i = this.vivas.get(c.evento!)?.inscritos.get(p.d.id); if (i && this.mundo.agora - i.golpeEm < 10_000 && this.valida(p)) i.sofrido[this.modo(p)] += dano;
  }
  aoCair(p: Jogador) { for (const o of this.vivas.values()) { const i = o.inscritos.get(p.d.id); if (o.estado === 'ativa' && i?.contado && this.dentro(o, p)) i.mortes++; } }
  aoAbater(c: Criatura) {
    const o = this.vivas.get(c.evento!); this.mundo.efeito(c, { k: 'morte', i: c.id, t: c.tipo }); this.mundo.dizer(c, ficha(c.tipo).falas?.queda);
    const lider = o?.chefe === c; this.mundo.remover(c); if (!o) return;
    if (lider) { this.terminar(o, 'concluida', o.modelo === 'lobo_alfa' ? 'O Alfa caiu.' : 'O Prado está a salvo.'); return; }
    o.ajudantes = o.ajudantes.filter(a => a !== c); o.creditados.delete(c.id); if (o.modelo === 'invasao_prado') o.abatidos++;
  }
  escolherAlvo(c: Criatura): Jogador | null {
    const o = this.vivas.get(c.evento!); if (!o || o.estado !== 'ativa') return null;
    const t = this.mundo.agora, serve = (p: Jogador | null | undefined): p is Jogador => !!p && !p.renasceEm && p.d.vida > 0 && this.mundo.jogadores.get(p.d.id) === p && this.naLuta(o.id, p) && this.dentro(o, p) && !this.mundo.mapa.seguro(p.x, p.y);
    if (this.capanga(o, c)) return serve(c.alvo) && longe(c, c.alvo) <= 6 ? c.alvo : null; // invasor vai para o ponto; só larga dele por quem o ataca
    const alcance = o.modelo === 'invasao_prado' ? 8 : Infinity;
    if (serve(c.alvo) && longe(c, c.alvo) <= alcance && (c !== o.chefe || t < c.trocaEm)) return c.alvo;
    const gente = this.presentes(o).map(x => x.p).filter(p => serve(p) && longe(c, p) <= alcance); if (!gente.length) return null;
    if (c === o.chefe) { c.trocaEm = t + ficha(c.tipo).troca!; const outros = gente.filter(p => p !== c.alvo); if (outros.length) return outros[(this.sorte() * outros.length) | 0]; }
    return gente.reduce((a, b) => (longe(c, b) < longe(c, a) ? b : a));
  }
  /** A criatura alcançou o que veio buscar e bate. */
  golpearMeta(c: Criatura) {
    const o = this.vivas.get(c.evento!); if (!o || o.modelo !== 'invasao_prado' || o.estado !== 'ativa') return;
    const q = o.pontos.find(p => p.x === c.meta!.x && p.y === c.meta!.y)!;
    if (q.vida <= 0) { const novo = this.pontoPara(c.x, c.y, o); c.meta = { x: novo.x, y: novo.y }; c.rota = undefined; return; }
    q.vida = Math.max(0, q.vida - (c === o.chefe ? 3 : 1)); this.versao++; this.mundo.efeito(q, { k: 'ponto', x: q.x, y: q.y });
    if (q.vida > 0) return;
    if (q.pessoa) this.terminar(o, 'fracassada', 'O Seu Nico precisou fugir.'); else this.avisar(o, `${q.nome} caiu!`, 'luta');
  }

  /** O alvo de um plano com o passo `evento`. */
  alvoPara(p: Jogador, id: string): Criatura | null {
    const o = this.vivas.get(id); if (!o || o.estado !== 'ativa' || !this.luta(id, p) || !this.dentro(o, p)) return null;
    const lista = this.dela(o).filter(c => (p.evitar.get(c.id) ?? 0) < this.mundo.agora), perto = o.modelo === 'lobo_alfa' ? lista.filter(c => c !== o.chefe && longe(c, p) <= 2) : lista;
    if (o.modelo === 'lobo_alfa' && !perto.length) return o.chefe;
    const focos = new Map<string, number>(); for (const { p: q } of this.presentes(o)) if (q !== p && q.foco) focos.set(q.foco.id, (focos.get(q.foco.id) ?? 0) + 1);
    const nota = (c: Criatura) => longe(c, p) + (c === o.chefe ? 0 : (focos.get(c.id) ?? 0) * 3) - (c.meta && longe(c, c.meta) <= 2 ? 4 : 0); // primeiro quem já está batendo num ponto
    return perto.length ? perto.reduce((a, b) => (nota(b) < nota(a) ? b : a)) : null;
  }
  postoPara(p: Jogador, id: string): { x: number; y: number; dist: number } {
    const o = this.vivas.get(id)!, m = MODELOS[o.modelo]; if (o.modelo === 'lobo_alfa') return { x: m.x, y: m.y, dist: 5 };
    const q = o.pontos.filter(x => x.vida > 0).sort((a, b) => a.vida / a.max - b.vida / b.max)[0] ?? m; return { x: q.x, y: q.y, dist: 3 };
  }

  // ===== fim ===============================================================
  /** Quanto cada um fez, em partes justas: 1 é o que caberia a cada pessoa se todos fizessem igual. */
  private partes(o: Ocorrencia): Map<number, { parte: number; modos: PorModo }> {
    const l = [...o.inscritos.values()].filter(i => i.contado), n = Math.max(1, l.length), r = new Map<number, { parte: number; modos: PorModo }>();
    const D = l.reduce((s, i) => s + soma(i.dano), 0), S = l.reduce((s, i) => s + soma(i.sofrido), 0), T = Math.max(o.abatidos + PESO_DO_LIDER * Math.min(1, o.danoLider), l.reduce((s, i) => s + soma(i.objetivo), 0)), peso = S ? 0.8 : 1; // o crédito não é exclusivo: quando sobra, a medida é a média do grupo
    for (const i of l) {
      const modos = zero(); for (const k of ['h', 'r', 'a'] as const) modos[k] = (o.modelo === 'lobo_alfa' ? (D ? peso * i.dano[k] / D : 0) + (S ? 0.2 * i.sofrido[k] / S : 0) : T ? i.objetivo[k] / T : 0) * n;
      r.set(i.conta, { parte: parteLimitada(soma(modos)), modos });
    }
    return r;
  }
  private cancelar(o: Ocorrencia, motivo: string) { this.avisar(o, `${MODELOS[o.modelo].nome} foi cancelado. ${motivo}`); this.encerrar(o, 'cancelada', motivo, [], new Map()); }
  private terminar(o: Ocorrencia, estado: 'concluida' | 'fracassada', motivo: string) {
    const m = MODELOS[o.modelo], t = this.mundo.agora, venceu = estado === 'concluida', fracao = venceu ? 1 : o.modelo === 'invasao_prado' ? 0.5 * o.ondas / 3 : 0; // defender em parte também paga
    const partes = this.partes(o), total = Math.max(1, Math.ceil(o.decorrido / JANELA)), dia = inicioDoDia(t), resultados = new Map<number, ResultadoEvento>(), linhas: (() => void)[] = [];
    for (const i of o.inscritos.values()) {
      if (!i.contado) continue;
      const { parte, modos } = partes.get(i.conta)!, elegivel = parte >= MINIMO_DA_PARTE && i.janelas >= MINIMO_DE_JANELAS * total, desempenho = Math.max(0, Math.min(1, parte) - 0.25 * i.mortes), modo = modoDe(modos);
      const maior = (['h', 'r', 'a'] as const).reduce((a, b) => (modos[b] > modos[a] ? b : a)), pontos = elegivel && fracao ? pontosDe(m.categoria, desempenho, fracao) : 0;
      const premio = elegivel && fracao ? sortearPremio(m, { nivel: i.nivel, vitoriasHoje: this.banco.vitoriasDesde(i.conta, m.id, dia), parte: fracao, modo: maior }, this.sorte) : null;
      resultados.set(i.conta, { id: o.id, modelo: m.id, nome: m.nome, estado, elegivel, parte, pontos, modo, mortes: i.mortes, premio, motivo: elegivel ? motivo : `${motivo} Sua participação ficou abaixo do mínimo para prêmio e pontos.` });
      linhas.push(() => {
        this.banco.registrarParticipacao({ ocorrencia: o.id, conta: i.conta, nivel: i.nivel, contribuicao: parte, desempenho, modo, modos: JSON.stringify(modos), mortes: i.mortes, elegivel: +elegivel, pontos });
        if (premio) this.mundo.premios.criar(o.id, i.conta, premio);
        if (pontos) this.darMetas(o.semana, i.conta, maior);
      });
    }
    this.encerrar(o, estado, motivo, linhas, resultados);
  }
  private darMetas(semana: number, conta: number, modo: Modo) {
    const tem = somarPontos(this.banco.participacoesDaSemana(semana, conta));
    for (const m of METAS) if (tem >= m.pontos) this.mundo.premios.criar(`semana:${semana}:${m.pontos}`, conta, { nome: `Meta da semana, ${m.pontos} pontos de eco`, xp: 0, modo, ...m.premio });
  }
  /** O resultado é calculado uma vez e gravado inteiro numa transação. Se o disco falhar, a mesma gravação é repetida, sem sortear de novo. */
  private encerrar(o: Ocorrencia, estado: Estado, motivo: string, linhas: (() => void)[], resultados: Map<number, ResultadoEvento>) {
    this.limpar(o); this.vivas.delete(o.id); o.estado = estado; o.fim = this.mundo.agora; o.motivo = motivo; this.versao++;
    this.recentes.set(o.id, resultados); if (this.recentes.size > 20) this.recentes.delete(this.recentes.keys().next().value!);
    const f = { o, gravar: () => { this.gravar(o); for (const g of linhas) g(); }, depois: () => {
      for (const [conta, r] of resultados) {
        this.mundo.premios.avisar(conta); const p = this.mundo.jogadores.get(conta);
        if (p) this.mundo.evento(p, 'evento_fim', `${r.nome}: ${r.estado === 'concluida' ? 'vitória' : 'derrota'}. ${r.motivo}${r.elegivel ? ` Contribuição de ${Math.round(r.parte * 100)}% da parte justa. +${r.pontos} pontos de eco.${r.premio ? ` Prêmio: ${descreverPremio(r.premio)}.` : ''}` : ''}`);
        for (const g of this.aoTerminar) g(conta, r);
      }
    } };
    this.fechando.push(f); this.fechar(f);
  }
  private fechar(f: (typeof this.fechando)[number]) {
    try { this.banco.transacao(f.gravar); } catch (e) { this.mundo.falhas++; console.error(`Não foi possível gravar o fim de ${f.o.id}; nova tentativa em seguida`, e); return; }
    this.fechando.splice(this.fechando.indexOf(f), 1); f.depois();
  }

  // ===== leitura ===========================================================
  /** O que a tela precisa a todo momento. Horários absolutos: cada navegador converte para o fuso dele. */
  vista() {
    return IDS_MODELOS.flatMap(id => {
      const o = this.atual(id); if (!o) return []; const c = o.chefe;
      return [{ id: o.id, modelo: o.modelo, estado: o.estado, inicio: o.inicio, fase: o.fase, inscritos: [...o.inscritos.values()].filter(i => !i.saiu).length, lutando: o.n, fechada: this.fechada(o), comeca: o.reunirEm || null,
        ate: o.estado === 'ativa' ? this.mundo.agora + MODELOS[o.modelo].limite - o.decorrido : null, chefe: c ? c.id : null, pontos: o.pontos.map(p => ({ nome: p.nome, x: p.x, y: p.y, v: p.vida, m: p.max, ...(p.pessoa ? { pessoa: true } : {}) })) }];
    });
  }
  marcados(conta: number) { return [...this.vivas.values()].filter(o => this.inscrito(o.id, conta)).map(o => o.id); }
  ranking(f: { modo?: ModoEco; faixa?: Faixa; semana?: number } = {}) { return classificarEco(this.banco.participacoesDaSemana(f.semana ?? this.semana), f).filter(p => !this.mundo.moradores.has(p.conta)); }
  get semana() { return semanaDe(this.mundo.agora); }
  /** Situação pessoal: semana, caixa, trocas e últimos resultados. */
  pessoal(p: Jogador) {
    const minhas = this.banco.participacoesDaSemana(this.semana, p.d.id), pontos = somarPontos(minhas);
    return {
      semana: { pontos, termina: inicioDaSemana(this.semana + 1), metas: METAS.map(m => ({ pontos: m.pontos, premio: descreverPremio({ xp: 0, ...m.premio }), feita: pontos >= m.pontos })) },
      fragmentos: p.d.fragmentos ?? 0, titulos: p.d.titulos ?? [], caixa: this.mundo.premios.caixa(p.d.id),
      trocas: Object.entries(TROCAS).map(([id, t]) => ({ id, nome: t.nome, fragmentos: t.fragmentos, ouro: t.ouro, itens: t.itens, trava: this.mundo.premios.trava(p, id) })),
      resultados: this.banco.ultimasParticipacoes(p.d.id).map(l => {
        const r = this.banco.recompensa(l.ocorrencia, p.d.id);
        return { id: l.ocorrencia, nome: MODELOS[l.modelo as ModeloId]?.nome ?? l.modelo, em: l.inicio, estado: l.estado, elegivel: !!l.elegivel, contribuicao: Math.round(l.contribuicao * 100), pontos: l.pontos, modo: MODOS_ECO[l.modo as ModoEco] ?? l.modo, mortes: l.mortes, premio: r ? descreverPremio(JSON.parse(r.premio)) : '' };
      }),
    };
  }
}
/** O que a tela e o agente precisam saber de cada modelo, sem os números internos. */
export const catalogo = () => Object.fromEntries(Object.values(MODELOS).map((m: Modelo) => {
  const t = m.premio; return [m.id, { nome: m.nome, categoria: m.categoria, lugar: m.lugar, resumo: m.resumo, x: m.x, y: m.y, raio: m.raio, minimo: m.minimo, recomendado: m.recomendado, limite: m.limite, fases: m.fases, pontos: m.pontos,
    premio: { xp: t.xp, ouro: t.ouro, fragmentos: t.fragmentos, itens: t.itens, raros: t.raros } }];
}));
export { FAIXAS, MODOS_ECO };
