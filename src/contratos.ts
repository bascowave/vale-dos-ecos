// Contratos e missões. Contrato: trabalho avulso, renovado uma vez por dia, que o jogador escolhe e aceita.
// Missão: capítulo da história de cada quadro, feito uma vez só. Os dois rendem confiança, e a confiança abre os próximos capítulos.
import {
  BONUS_TAMANHO, CICLO_CONTRATOS, CONFIANCA, CONTRATOS_ACEITOS, CONTRATOS_POR_QUADRO, CRIATURAS, HORA_DOS_QUADROS, ITENS, MINUTOS_TAMANHO, PERICIAS, RECEITAS, RECURSOS, TAMANHOS,
  type Pericia,
} from './conteudo.ts';
import { LUGARES } from './mapa.ts';
import { HISTORIAS, type Etapa, type Missao } from './missoes.ts';
import { ALCANCE_CONVERSA } from './npcs.ts';
import { VILAREJOS, type Pedido } from './vilarejos.ts';
import type { Jogador, Mundo, Resultado } from './mundo.ts';

export interface Contrato {
  id: number; quadro: string; tamanho: number; tipo: 'entregar' | 'cacar'; alvo: string; quantidade: number; feito: number;
  ouro: number; xp: number; pericia: Pericia; aceito?: boolean;
}
/** O que o personagem viveu com cada quadro. `missao` é o capítulo atual; `etapa` só existe depois de aceitá-lo. */
export interface Quadro { ciclo: number; postos: number; confianca: number; missao: number; etapa: { n: number; feito: number } | null }

export const QUADROS = ['vila', ...VILAREJOS.map(v => v.id)];
const falha = (erro: string): { ok: false; erro: string } => ({ ok: false, erro });
const nomeDo = (id: string) => LUGARES.find(l => l.id === id)?.nome ?? id;

/** De onde sai o que um pedido quer: a perícia e o nível que ele exige, e quanto ensina por unidade. */
export function fonteDoPedido(q: Pick<Pedido, 'tipo' | 'alvo'>): { pericia: Pericia; nivel: number; xp: number } {
  if (q.tipo === 'cacar') return { pericia: 'combate', ...CRIATURAS[q.alvo] };
  const r = Object.values(RECURSOS).find(x => x.item === q.alvo); if (r) return r;
  if (RECEITAS[q.alvo]) return { pericia: 'oficio', nivel: RECEITAS[q.alvo].nivel, xp: RECEITAS[q.alvo].xp };
  const c = quemLarga(q.alvo);
  if (!c) throw new Error(`Pedido sem origem: ${q.alvo}`);
  return { pericia: 'combate', nivel: c.nivel, xp: c.xp };
}
const quemLarga = (item: string) => Object.values(CRIATURAS).find(x => !x.chefe && x.saque.some(s => s.item === item));

/** Segundos por unidade, para quem está no nível do pedido e com o equipamento dele. Curvas ajustadas a rotinas simuladas de 15 min, com idas ao cofre e descanso. */
export function esforco(q: Pick<Pedido, 'tipo' | 'alvo'>): number {
  const luta = (c: { nivel: number }) => 4 + 0.9 * c.nivel + 0.017 * c.nivel ** 2;
  if (q.tipo === 'cacar') return luta(CRIATURAS[q.alvo]);
  const r = Object.values(RECURSOS).find(x => x.item === q.alvo); if (r) return r.tempo / 1000 + 0.6;
  const f = RECEITAS[q.alvo]; if (f) return f.tempo / 1000 + Object.entries(f.ingredientes).reduce((s, [alvo, n]) => s + n * esforco({ tipo: 'entregar', alvo }), 0);
  const c = quemLarga(q.alvo)!, s = c.saque.find(x => x.item === q.alvo)!;
  return luta(c) / ((s.chance * (s.min + s.max)) / 2);
}
/** Minutos de rotina para o que falta, sem a viagem. Null quando não dá para prever: chefe depende do grupo, visita depende da distância. */
export function minutosPara(q: { tipo: string; alvo: string }, falta: number): number | null {
  if (q.tipo === 'visitar' || (q.tipo === 'cacar' && CRIATURAS[q.alvo].chefe)) return null;
  return falta <= 0 ? 0 : Math.max(1, Math.ceil((falta * esforco({ tipo: q.tipo === 'cacar' ? 'cacar' : 'entregar', alvo: q.alvo })) / 60));
}
/** O tempo das etapas somadas. Entregar o que a etapa anterior mandou fabricar não conta de novo. */
export const minutosDaMissao = (m: Missao) => m.etapas.reduce((s, e, n) => s + (e.tipo === 'entregar' && m.etapas[n - 1]?.tipo === 'fabricar' && m.etapas[n - 1].alvo === e.alvo ? 0 : minutosPara(e, e.quantidade) ?? 0), 0);
const redondo = (n: number) => (n >= 100 ? Math.round(n / 10) * 10 : n >= 20 ? Math.round(n / 5) * 5 : Math.max(1, Math.round(n)));
/** Ouro por unidade: entregar paga um pouco mais que a mercadora com a demanda cheia, e sem o preço cair a cada unidade. */
const valor = (q: Pick<Pedido, 'tipo' | 'alvo'>) => (q.tipo === 'entregar' ? ITENS[q.alvo].preco * 1.1 : CRIATURAS[q.alvo].chefe ? CRIATURAS[q.alvo].ouro[1] * 2 : CRIATURAS[q.alvo].nivel * 1.5 + 3);
const pedidoDaEtapa = (e: Etapa): Pedido | null => (e.tipo === 'visitar' ? null : { tipo: e.tipo === 'cacar' ? 'cacar' : 'entregar', alvo: e.alvo, texto: '' });

/** O que cada missão paga e exige, calculado das etapas. */
export function premioDaMissao(m: Missao): { ouro: number; xp: Partial<Record<Pericia, number>> } {
  let ouro = 0; const xp: Partial<Record<Pericia, number>> = {};
  for (const e of m.etapas) {
    const q = pedidoDaEtapa(e); if (!q) { ouro += 40; continue; }
    const f = fonteDoPedido(q);
    if (e.tipo !== 'fabricar') ouro += e.quantidade * valor(q); // fabricar já é seguido da entrega: paga uma vez só
    if (e.tipo !== 'entregar' || f.pericia !== 'oficio') xp[f.pericia] = Math.round((xp[f.pericia] ?? 0) + e.quantidade * f.xp * 0.5);
  }
  return { ouro: Math.round(ouro / 10) * 10, xp };
}
export function exigenciaDaMissao(m: Missao): Partial<Record<Pericia, number>> {
  const r: Partial<Record<Pericia, number>> = { ...m.exige };
  for (const e of m.etapas) { const q = pedidoDaEtapa(e); if (!q) continue; const f = fonteDoPedido(q); r[f.pericia] = Math.max(r[f.pericia] ?? 1, f.nivel - (f.pericia === 'combate' ? 2 : 0)); }
  return r;
}
export const grauDe = (pontos: number) => CONFIANCA.findLastIndex(c => pontos >= c.pontos);
/** Quanto rende de confiança: contratos pelo tamanho, capítulos pela posição na história. */
export const confiancaDoContrato = (tamanho: number) => [1, 2, 4][tamanho];
export const confiancaDaMissao = (n: number) => 3 + 2 * n;

export class Contratos {
  private readonly mundo: Mundo;
  private readonly sorte: () => number;
  constructor(mundo: Mundo, sorte: () => number) { this.mundo = mundo; this.sorte = sorte; }

  get ciclo() { return Math.floor((this.mundo.agora - HORA_DOS_QUADROS) / CICLO_CONTRATOS); }
  /** Milissegundos até os quadros trocarem. */
  get renovaEm() { return (this.ciclo + 1) * CICLO_CONTRATOS + HORA_DOS_QUADROS - this.mundo.agora; }
  quadro(p: Jogador, id: string): Quadro { return ((p.d.quadros ??= {})[id] ??= { ciclo: -1, postos: 0, confianca: 0, missao: 0, etapa: null }); }

  /**
   * Troca as ofertas quando vira o dia. Cada quadro põe no máximo três por dia: cumprir, desistir ou subir de nível não traz outras no lugar.
   * Só completa vagas que ficaram em branco porque nenhum pedido cabia no nível.
   */
  renovar(p: Jogador) {
    if (!p.d.quadros) p.d.contratos = []; // contratos do sistema antigo: curtos demais para valer aqui
    for (const id of QUADROS) {
      const q = this.quadro(p, id);
      if (q.ciclo !== this.ciclo) { p.d.contratos = p.d.contratos.filter(c => c.quadro !== id || c.aceito); q.ciclo = this.ciclo; q.postos = 0; p.sujo = true; }
      while (q.postos < CONTRATOS_POR_QUADRO) { const c = this.sortear(p, id, q.postos); if (!c) break; p.d.contratos.push(c); q.postos++; p.sujo = true; }
    }
  }

  private daConta(p: Jogador, q: Pedido) { const f = fonteDoPedido(q); return this.mundo.nivel(p, f.pericia) + (f.pericia === 'combate' ? 2 : 0) >= f.nivel; }
  /** Na vila cabe de tudo um pouco; os vilarejos têm lista própria. Ficam os seis pedidos mais avançados que o personagem alcança. */
  private pedidos(p: Jogador, id: string): Pedido[] {
    const tudo: Pedido[] = VILAREJOS.find(v => v.id === id)?.pedidos ?? [
      ...Object.keys(CRIATURAS).filter(k => !CRIATURAS[k].chefe).map(alvo => ({ tipo: 'cacar' as const, alvo, texto: '' })),
      ...[...Object.values(RECURSOS).map(r => r.item), ...Object.keys(RECEITAS).filter(k => ITENS[k].tipo === 'material')].map(alvo => ({ tipo: 'entregar' as const, alvo, texto: '' })),
    ];
    const pode = tudo.filter(q => this.daConta(p, q)).sort((a, b) => fonteDoPedido(b).nivel - fonteDoPedido(a).nivel);
    if (id !== 'vila') return pode.slice(0, 6);
    return [...pode.filter(q => q.tipo === 'cacar').slice(0, 2), ...pode.filter(q => q.tipo === 'entregar').slice(0, 6)];
  }
  private sortear(p: Jogador, id: string, tamanho: number): Contrato | null {
    const usados = new Set(p.d.contratos.filter(c => c.quadro === id).map(c => c.tipo + c.alvo)), ops = this.pedidos(p, id).filter(q => !usados.has(q.tipo + q.alvo));
    if (!ops.length) return null;
    const { tipo, alvo } = ops[(this.sorte() * ops.length) | 0], f = fonteDoPedido({ tipo, alvo });
    const quantidade = redondo((MINUTOS_TAMANHO[tamanho] * 60 * (0.85 + this.sorte() * 0.3)) / esforco({ tipo, alvo }));
    const bonus = BONUS_TAMANHO[tamanho] * (1 + CONFIANCA[grauDe(this.quadro(p, id).confianca)].bonus);
    return { id: p.d.proximoContrato++, quadro: id, tamanho, tipo, alvo, quantidade, feito: 0, ouro: Math.round(quantidade * valor({ tipo, alvo }) * bonus), xp: Math.round(quantidade * f.xp * 0.35 * bonus), pericia: f.pericia };
  }

  // ===== escolhas do jogador ===============================================
  aceitar(p: Jogador, id: number): Resultado<string> {
    const c = p.d.contratos.find(q => q.id === id); if (!c) return falha('Esse contrato não está mais no quadro.');
    if (c.aceito) return falha('Você já aceitou esse contrato.');
    if (p.d.contratos.filter(q => q.aceito).length >= CONTRATOS_ACEITOS) return falha(`Você já tem ${CONTRATOS_ACEITOS} contratos em andamento. Entregue um ou desista dele.`);
    c.aceito = true; p.sujo = true; this.mundo.primeiro(p, 'contrato');
    return { ok: true, valor: `Contrato aceito: ${descreverPedido(c)}. Entregue em ${nomeDo(c.quadro)}.` };
  }
  desistir(p: Jogador, id: number): Resultado<string> {
    const n = p.d.contratos.findIndex(q => q.id === id && q.aceito); if (n < 0) return falha('Você não tem esse contrato em andamento.');
    p.d.contratos.splice(n, 1); p.sujo = true;
    return { ok: true, valor: 'Contrato devolvido. Nada do que você juntou se perde, mas o pedido não volta hoje.' };
  }
  /** Por que o capítulo atual ainda não pode começar, ou '' se pode. */
  trava(p: Jogador, id: string): string {
    const q = this.quadro(p, id), m = HISTORIAS[id].missoes[q.missao]; if (!m || q.etapa) return '';
    const grau = Math.min(q.missao, CONFIANCA.length - 1);
    if (grauDe(q.confianca) < grau) return `Confiança “${CONFIANCA[grau].nome}” (${q.confianca} de ${CONFIANCA[grau].pontos}): cumpra contratos daqui.`;
    const falta = Object.entries(exigenciaDaMissao(m)).filter(([k, n]) => this.mundo.nivel(p, k as Pericia) < n);
    return falta.length ? `Exige ${falta.map(([k, n]) => `${PERICIAS[k as Pericia]} ${n}`).join(' e ')}.` : '';
  }
  /** Quem conta a história deste quadro. */
  encarregado(id: string) { return this.mundo.mapa.estruturas.find(e => e.tipo === 'encarregado' && e.quadro === id)!; }
  /** Missão se aceita conversando: vale para quem joga na tela, para a rotina e para o agente. */
  aceitarMissao(p: Jogador, id: string): Resultado<string> {
    if (!Object.hasOwn(HISTORIAS, id)) return falha(`Não há quadro em "${id}". Opções: ${QUADROS.join(', ')}.`);
    const q = this.quadro(p, id), m = HISTORIAS[id].missoes[q.missao];
    if (!m) return falha('Você já concluiu essa história.');
    if (q.etapa) return falha('Você já está nessa missão.');
    const trava = this.trava(p, id); if (trava) return falha(trava);
    const e = this.encarregado(id);
    if (p.renasceEm) return falha('Você está caído.');
    if (Math.max(Math.abs(p.x - e.x), Math.abs(p.y - e.y)) > ALCANCE_CONVERSA) return falha(`Para aceitar esta missão é preciso falar com ${e.nome}, em ${nomeDo(id)}. Vá até lá (passo ir com x ${e.x} e y ${e.y}) e aceite quando chegar.`);
    q.etapa = { n: 0, feito: 0 }; p.sujo = true;
    return { ok: true, valor: `Missão aceita: ${m.nome}. Primeira etapa: ${descreverPedido(m.etapas[0])}.` };
  }

  // ===== progresso =========================================================
  private tem(p: Jogador, item: string) { return (p.d.mochila[item] ?? 0) + (p.d.cofre[item] ?? 0); }
  feito(p: Jogador, c: Pick<Contrato, 'tipo' | 'alvo' | 'quantidade' | 'feito'>) { return c.tipo === 'cacar' ? c.feito : Math.min(c.quantidade, this.tem(p, c.alvo)); }
  pronto(p: Jogador, c: Contrato) { return !!c.aceito && this.feito(p, c) >= c.quantidade; }
  /** A etapa em curso, já com o quanto foi feito; null se não há missão ou se falta só voltar ao quadro. */
  etapa(p: Jogador, id: string): (Etapa & { feito: number }) | null {
    const q = this.quadro(p, id), e = q.etapa && HISTORIAS[id].missoes[q.missao]?.etapas[q.etapa.n]; if (!e) return null;
    return { ...e, feito: e.tipo === 'entregar' ? Math.min(e.quantidade, this.tem(p, e.alvo)) : q.etapa!.feito };
  }
  /** Há algo a fazer no quadro: entregar a etapa ou concluir o capítulo. */
  missaoPronta(p: Jogador, id: string) {
    if (!this.quadro(p, id).etapa) return false;
    const e = this.etapa(p, id); return !e || (e.tipo === 'entregar' && e.feito >= e.quantidade);
  }

  /** Um abate, uma peça feita ou um lugar visitado: conta para o que estiver aceito. */
  registrar(p: Jogador, tipo: 'cacar' | 'fabricar' | 'visitar', alvo: string) {
    if (tipo === 'cacar') for (const c of p.d.contratos) {
      if (!c.aceito || c.tipo !== 'cacar' || c.alvo !== alvo || c.feito >= c.quantidade) continue;
      p.sujo = true;
      if (++c.feito === c.quantidade) this.mundo.evento(p, 'contrato_pronto', `Contrato pronto: ${descreverPedido(c)}. Volte a ${nomeDo(c.quadro)}.`);
    }
    for (const id of QUADROS) {
      const q = this.quadro(p, id); if (!q.etapa) continue;
      const e = HISTORIAS[id].missoes[q.missao]?.etapas[q.etapa.n]; if (!e || e.tipo !== tipo || e.alvo !== alvo) continue;
      p.sujo = true;
      if (++q.etapa.feito >= e.quantidade) this.avancar(p, id);
    }
  }
  private avancar(p: Jogador, id: string) {
    const q = this.quadro(p, id), m = HISTORIAS[id].missoes[q.missao]; q.etapa = { n: q.etapa!.n + 1, feito: 0 }; p.sujo = true;
    const e = m.etapas[q.etapa.n];
    this.mundo.evento(p, 'missao', e ? `${m.nome}: etapa cumprida. Agora: ${descreverPedido(e)}.` : `${m.nome}: tudo feito. Volte a ${nomeDo(id)} e fale com ${HISTORIAS[id].quem}.`);
  }

  /** No quadro: conclui o que estiver pronto, contratos e missão. Devolve quantas coisas foram resolvidas. */
  entregar(p: Jogador, id: string): number {
    const w = this.mundo; let n = 0;
    for (const c of [...p.d.contratos]) {
      if (c.quadro !== id || !this.pronto(p, c)) continue;
      if (c.tipo === 'entregar') this.tomar(p, c.alvo, c.quantidade);
      p.d.contratos.splice(p.d.contratos.indexOf(c), 1); n++;
      w.ganharOuro(p, c.ouro, 'contratos'); w.ganharXp(p, c.pericia, c.xp); if (p.d.historia) p.d.historia.contratos++;
      w.evento(p, 'contrato', `Contrato cumprido: +${c.ouro} de ouro e +${c.xp} de experiência em ${PERICIAS[c.pericia]}.`);
      w.feitos?.contrato(p, c.tamanho);
      this.confiar(p, id, confiancaDoContrato(c.tamanho));
    }
    while (this.missaoPronta(p, id)) {
      n++; const e = this.etapa(p, id);
      if (e) { this.tomar(p, e.alvo, e.quantidade); this.avancar(p, id); continue; }
      const q = this.quadro(p, id), h = HISTORIAS[id], m = h.missoes[q.missao], g = premioDaMissao(m);
      q.etapa = null; q.missao++; if (p.d.historia) p.d.historia.missoes = (p.d.historia.missoes ?? 0) + 1;
      w.ganharOuro(p, g.ouro, 'missoes'); for (const [k, xp] of Object.entries(g.xp)) w.ganharXp(p, k as Pericia, xp);
      for (const [k, x] of Object.entries(m.itens)) p.d.cofre[k] = (p.d.cofre[k] ?? 0) + x; // prêmio vai direto ao cofre, mesmo cheio: não pode se perder
      w.evento(p, 'missao', `${h.quem}: “${m.fim}”`);
      w.evento(p, 'missao', `Missão concluída: ${m.nome}. +${g.ouro} de ouro e, no cofre, ${Object.entries(m.itens).map(([k, x]) => `${x}× ${ITENS[k].nome}`).join(', ')}.`);
      w.feitos?.capitulo(p);
      this.confiar(p, id, confiancaDaMissao(q.missao - 1));
    }
    return n;
  }
  private tomar(p: Jogador, item: string, n: number) {
    const daMochila = Math.min(n, p.d.mochila[item] ?? 0);
    if (daMochila) this.mundo.tirarDe(p.d.mochila, item, daMochila);
    if (n > daMochila) this.mundo.tirarDe(p.d.cofre, item, n - daMochila);
    p.sujo = true;
  }
  private confiar(p: Jogador, id: string, n: number) {
    const q = this.quadro(p, id), antes = grauDe(q.confianca); q.confianca += n; const g = grauDe(q.confianca); p.sujo = true;
    this.mundo.feitos?.confianca(p, q.confianca - n, q.confianca);
    if (g > antes) this.mundo.evento(p, 'missao', `${nomeDo(id)}: agora você é “${CONFIANCA[g].nome}”. Contratos novos daqui pagam ${Math.round(CONFIANCA[g].bonus * 100)}% a mais.`);
  }
}

export function descreverPedido(q: { tipo: Etapa['tipo']; alvo: string; quantidade: number }): string {
  if (q.tipo === 'visitar') return `Ir até ${nomeDo(q.alvo)}`;
  return `${{ cacar: 'Caçar', entregar: 'Entregar', fabricar: 'Fabricar' }[q.tipo]} ${q.quantidade}× ${q.tipo === 'cacar' ? CRIATURAS[q.alvo].nome : ITENS[q.alvo].nome}`;
}
export const nomeDoTamanho = (c: Contrato) => TAMANHOS[c.tamanho];
