// Prêmios de evento: sorteio, registro e entrega única. Experiência, ouro e fragmentos saem na hora; itens vão ao cofre e, sem lugar, esperam na caixa.
import { ESPACOS_COFRE, ITENS, PERICIAS } from './conteudo.ts';
import { TROCAS, type Modelo } from './ocorrencias.ts';
import type { Banco } from './banco.ts';
import type { Jogador, Mundo, Resultado } from './mundo.ts';

export interface Premio { nome: string; xp: number; modo: 'h' | 'r' | 'a'; ouro: number; fragmentos: number; itens: Record<string, number> }
const falha = (erro: string): { ok: false; erro: string } => ({ ok: false, erro });
const contar = (m: Record<string, number>) => Object.values(m).reduce((a, b) => a + b, 0);

export const VITORIAS_INTEIRAS = 3; // por dia e por evento; depois, metade e sem raros
/** Sorteia uma vez só, no fim do evento: o resultado é gravado e nunca refeito. `parte` < 1 é derrota. */
export function sortearPremio(m: Modelo, d: { nivel: number; vitoriasHoje: number; parte: number; modo: 'h' | 'r' | 'a' }, sorte: () => number): Premio {
  const t = m.premio, cheio = d.vitoriasHoje < VITORIAS_INTEIRAS, q = d.parte * (cheio ? 1 : 0.5), entre = ([a, b]: [number, number]) => a + sorte() * (b - a);
  const acima = Math.max(0, d.nivel - m.recomendado[1]); // quem já passou do evento aprende menos com ele
  const itens: Record<string, number> = {}; for (const [k, f] of Object.entries(t.itens)) { const n = Math.round(entre(f) * q); if (n) itens[k] = n; }
  if (cheio && d.parte >= 1) for (const r of t.raros) if (sorte() < r.chance) itens[r.item] = (itens[r.item] ?? 0) + 1;
  return { nome: m.nome, modo: d.modo, xp: Math.round(t.xp * q * Math.max(0.25, 1 - acima * 0.075)), ouro: Math.round(entre(t.ouro) * q), fragmentos: d.parte >= 1 && cheio ? t.fragmentos : 0, itens };
}
export function descreverPremio(p: Pick<Premio, 'xp' | 'ouro' | 'fragmentos' | 'itens'>) {
  return [p.xp && `${p.xp} de experiência em ${PERICIAS.combate}`, p.ouro && `${p.ouro} de ouro`, p.fragmentos && `${p.fragmentos} fragmento${p.fragmentos > 1 ? 's' : ''} de eco`, ...Object.entries(p.itens).map(([k, n]) => `${n}× ${ITENS[k].nome}`)].filter(Boolean).join(', ') || 'nada';
}

export class Premios {
  private readonly mundo: Mundo;
  private readonly banco: Banco;
  private readonly pendentes: Set<number>;
  private em = 0;
  constructor(mundo: Mundo, banco: Banco) { this.mundo = mundo; this.banco = banco; this.pendentes = new Set(banco.contasComPendencia()); }

  /** Registra um prêmio. A mesma origem nunca vale duas vezes para a mesma conta. Só dentro de uma transação. */
  criar(origem: string, conta: number, premio: Premio) { return this.banco.criarRecompensa(origem, conta, JSON.stringify(premio), JSON.stringify(premio.itens), this.mundo.agora); }
  /** Depois de confirmada a transação: há algo a entregar. */
  avisar(conta: number) { this.pendentes.add(conta); this.em = 0; }

  tick() {
    if (!this.pendentes.size || this.mundo.agora < this.em) return; this.em = this.mundo.agora + 2000;
    for (const conta of this.pendentes) { const p = this.mundo.jogadores.get(conta); if (p) this.mundo.isolar('premio' + conta, () => { this.pagar(p); }); }
  }

  /** Entrega o que houver. Repetir, reconectar ou reiniciar encontra a linha já paga e não faz nada. */
  pagar(p: Jogador) {
    const w = this.mundo, conta = p.d.id;
    for (const l of this.banco.recompensasPendentes(conta)) {
      const cabem = ESPACOS_COFRE - contar(p.d.cofre); if (l.pago_em && cabem <= 0) continue;
      w.atomico([conta], () => {
        const premio = JSON.parse(l.premio) as Premio, resta = JSON.parse(l.resta) as Record<string, number>, nova = this.banco.marcarPaga(l.origem, conta, w.agora);
        if (!nova && !l.pago_em) return; // alguém já pagou depois da leitura
        if (nova) {
          if (premio.xp) w.ganharXp(p, 'combate', premio.xp, premio.modo);
          w.ganharOuro(p, premio.ouro, 'eventos'); if (premio.fragmentos) p.d.fragmentos = (p.d.fragmentos ?? 0) + premio.fragmentos;
        }
        let vaga = cabem, veio = 0;
        for (const [k, n] of Object.entries(resta)) { const q = Math.min(n, vaga); if (q <= 0) continue; vaga -= q; veio += q; w.guardar(p, k, q); if (q === n) delete resta[k]; else resta[k] = n - q; }
        const falta = contar(resta); this.banco.baixarRecompensa(l.origem, conta, JSON.stringify(resta), falta ? null : w.agora);
        if (nova) w.evento(p, 'premio', `${premio.nome}: ${descreverPremio(premio)}.${contar(premio.itens) ? falta ? ` O cofre encheu: ${falta} item(ns) esperam na caixa de recompensas, sem prazo.` : ' Os itens estão no cofre.' : ''}`);
        else if (veio) w.evento(p, 'premio', `Caixa de recompensas: ${veio} item(ns) de ${premio.nome} foram para o cofre.`);
        p.sujo = true; this.banco.salvar(p.d);
      });
    }
    if (!this.banco.recompensasPendentes(conta).length) this.pendentes.delete(conta);
  }
  /** O que ainda espera lugar no cofre. */
  caixa(conta: number) { return this.pendentes.has(conta) ? this.banco.recompensasPendentes(conta).filter(l => l.pago_em).map(l => ({ nome: (JSON.parse(l.premio) as Premio).nome, itens: JSON.parse(l.resta) as Record<string, number> })) : []; }

  /** Por que a troca não pode ser feita agora, ou null. */
  trava(p: Jogador, id: string): string | null {
    const t = Object.hasOwn(TROCAS, id) ? TROCAS[id] : undefined; if (!t) return `Não há troca "${id}". Opções: ${Object.keys(TROCAS).join(', ')}.`;
    if (t.titulo && p.d.titulos?.includes(t.titulo)) return 'Você já tem esse título.';
    if ((p.d.fragmentos ?? 0) < t.fragmentos) return `${t.nome} custa ${t.fragmentos} fragmentos de eco e você tem ${p.d.fragmentos ?? 0}.`;
    if (p.d.ouro < t.ouro) return `${t.nome} custa também ${t.ouro} de ouro.`;
    const falta = Object.entries(t.itens).filter(([k, n]) => (p.d.mochila[k] ?? 0) + (p.d.cofre[k] ?? 0) < n);
    return falta.length ? `Faltam materiais: ${falta.map(([k, n]) => `${n}× ${ITENS[k].nome}`).join(', ')}.` : t.item && contar(p.d.cofre) >= ESPACOS_COFRE ? 'O cofre está cheio.' : null;
  }
  trocar(p: Jogador, id: string): Resultado<string> {
    const nao = this.trava(p, id); if (nao) return falha(nao);
    const t = TROCAS[id], w = this.mundo;
    w.atomico([p.d.id], () => {
      p.d.fragmentos! -= t.fragmentos; w.gastarOuro(p, t.ouro, 'trocas');
      for (const [k, n] of Object.entries(t.itens)) { const m = Math.min(n, p.d.mochila[k] ?? 0); if (m) w.tirarDe(p.d.mochila, k, m); if (n > m) w.tirarDe(p.d.cofre, k, n - m); }
      if (t.item) w.guardar(p, t.item, 1); if (t.titulo) { p.d.titulos = [...(p.d.titulos ?? []), t.titulo]; p.d.titulo = t.titulo; }
      p.sujo = true; this.banco.salvar(p.d);
    });
    return { ok: true, valor: `${t.nome}: troca feita.${t.item ? ' Está no cofre.' : ' Aparece no seu perfil.'}` };
  }
}
