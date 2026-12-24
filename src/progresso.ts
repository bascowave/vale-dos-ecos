// Andamento do plano: o que já foi feito, há quanto tempo e quanto falta. Nada aqui é porcentagem inventada:
// a previsão diz de onde vem e, quando não há dado confiável, fica sem número e explica por quê.
import { CRIATURAS, ITENS, RECEITAS, RECURSOS } from './conteudo.ts';
import { esforco } from './contratos.ts';
import { descreverPasso, type Atividade, type EstadoPlano, type Passo } from './plano.ts';
import type { Jogador, Mundo } from './mundo.ts';

/** `piso`: falta algo na conta (viagem, passo sem previsão), então vai levar pelo menos isto. */
export interface Previsao { segundos: number | null; base: 'ritmo_atual' | 'volta_anterior' | 'tabela' | 'prazo' | 'rota' | 'soma' | null; piso: boolean; motivo?: string }
export interface Ganho { xp: Record<string, number>; itens: Record<string, number>; ouro: number }
export interface Progresso {
  situacao: 'rodando' | 'pausado'; atividade: Atividade | 'pausado';
  passo: { n: number; texto: string; feito: number | null; quantidade: number | null; ativo_segundos: number; previsao: Previsao } | null;
  passos: { n: number; texto: string; situacao: 'concluido' | 'atual' | 'pendente'; feito: number | null; quantidade: number | null }[];
  passos_concluidos: number; passos_total: number; volta: number; voltas: number | null;
  desde: number; ativo_segundos: number; tempos_segundos: Partial<Record<Atividade, number>>;
  previsao_volta: Previsao; previsao_plano: Previsao;
  ganho: { real: Ganho; previsto_ate_agora: Ganho; previsto: Ganho; previsto_escopo: 'plano' | 'volta'; premissas: string[] };
}

const CONTA = new Set(['coletar', 'cacar', 'fabricar']);
const seg = (ms: number) => Math.max(0, Math.round(ms / 1000));
const nada = (motivo: string): Previsao => ({ segundos: null, base: null, piso: false, motivo });
export const PREMISSAS = [
  'Coleta e fabricação: experiência e itens exatos por unidade.', 'Caça: média do saque e do ouro, matando tudo sozinho; em grupo ou com ajuda, muda.',
  'Vendas, anúncios e entregas não entram no ouro previsto: o preço varia. Compras e taxas da oficina entram como gasto.',
  'O real soma tudo que veio enquanto o plano rodava, inclusive lutas no caminho e entregas; itens gastos na fabricação não são descontados.',
];

/** Tempo de tabela por unidade, sem viagem. Null quando o nível do personagem torna a tabela enganosa. */
function tabela(m: Mundo, p: Jogador, s: Passo): number | null {
  if (s.acao === 'coletar') return esforco({ tipo: 'entregar', alvo: RECURSOS[s.alvo!].item });
  if (s.acao === 'fabricar') return RECEITAS[s.item!].tempo / 1000;
  const c = CRIATURAS[s.alvo!]; return c.chefe || c.nivel > m.nivel(p, 'combate') + 3 ? null : esforco({ tipo: 'cacar', alvo: s.alvo! });
}
function futuro(m: Mundo, p: Jogador, e: EstadoPlano, i: number): Previsao {
  const s = e.plano.passos[i], antes = e.duracoes?.[i]; if (antes && e.volta > 0) return { segundos: seg(antes.ms), base: 'volta_anterior', piso: false };
  if (CONTA.has(s.acao)) { const t = tabela(m, p, s); return t === null ? nada(CRIATURAS[s.alvo!]?.chefe ? 'luta com chefe não tem tempo previsível' : 'alvo bem acima do seu nível') : { segundos: Math.round(t * s.quantidade!), base: 'tabela', piso: true }; }
  if (s.acao === 'esperar') return { segundos: s.segundos!, base: 'prazo', piso: false };
  if (s.acao === 'evento') return nada('depende do horário e da luta do evento');
  if (s.acao === 'seguir' && !s.segundos) return nada('seguir sem prazo não termina sozinho');
  return { segundos: 0, base: 'tabela', piso: true }; // ação de balcão: rápida, mas a caminhada até ela não está na conta
}
function atual(m: Mundo, p: Jogador, e: EstadoPlano): Previsao {
  const s = e.plano.passos[e.indice]; if (!s) return { segundos: 0, base: 'soma', piso: false };
  if (CONTA.has(s.acao)) {
    const resta = s.quantidade! - e.feito, ms = e.ativoPasso ?? 0, ritmo = e.feito >= 3 && e.primeiroEm !== undefined ? (ms - e.primeiroEm) / (e.feito - 1) : 0;
    if (ritmo > 0 && ms - e.primeiroEm! >= 15_000 && !CRIATURAS[s.alvo ?? '']?.chefe) return { segundos: seg(ritmo * resta), base: 'ritmo_atual', piso: false }; // já inclui andar, descansar, guardar e lutar no caminho
    const antes = e.duracoes?.[e.indice]; if (antes?.feito && e.volta > 0) return { segundos: seg((antes.ms / antes.feito) * resta), base: 'volta_anterior', piso: false };
    const t = tabela(m, p, s); return t === null ? nada(CRIATURAS[s.alvo!]?.chefe ? 'luta com chefe não tem tempo previsível' : 'alvo bem acima do seu nível; a previsão aparece depois dos primeiros abates') : { segundos: Math.round(t * resta), base: 'tabela', piso: true };
  }
  if (s.acao === 'esperar') return { segundos: seg(e.feito ? p.esperaAte - m.agora : s.segundos! * 1000), base: 'prazo', piso: false };
  if (s.acao === 'evento') return nada(e.ocorrencia ? 'luta de evento não tem tempo previsível' : 'esperando o evento abrir');
  if (e.prazo) return { segundos: seg(e.prazo - m.agora), base: 'prazo', piso: false, motivo: 'no máximo; pode terminar antes' };
  if (s.acao === 'seguir') return nada('seguir sem prazo não termina sozinho');
  if (p.rota?.length) return { segundos: Math.round(p.rota.length * 0.23), base: 'rota', piso: false };
  return nada('sem dados ainda');
}
const somar = (l: Previsao[]): Previsao => {
  const sem = l.find(x => x.segundos === null); if (sem) return nada(sem.motivo!);
  return { segundos: l.reduce((s, x) => s + x.segundos!, 0), base: 'soma', piso: l.some(x => x.piso) };
};

function renda(g: Ganho, s: Passo, n: number) {
  if (n <= 0) return;
  const xp = (k: string, q: number) => { g.xp[k] = (g.xp[k] ?? 0) + q; }, item = (k: string, q: number) => { g.itens[k] = (g.itens[k] ?? 0) + q; };
  if (s.acao === 'coletar') { const r = RECURSOS[s.alvo!]; xp(r.pericia, r.xp * n); item(r.item, n); }
  else if (s.acao === 'cacar') { const c = CRIATURAS[s.alvo!]; xp('combate', c.xp * n); g.ouro += ((c.ouro[0] + c.ouro[1]) / 2) * n; for (const q of c.saque) item(q.item, q.chance * ((q.min + q.max) / 2) * n); }
  else if (s.acao === 'fabricar') { const r = RECEITAS[s.item!]; xp('oficio', r.xp * n); item(s.item!, n); g.ouro -= (r.ouro ?? 0) * n; }
  else if (s.acao === 'comprar') { item(s.item!, n); g.ouro -= ITENS[s.item!].loja! * n; }
}
const RENDE = new Set(['coletar', 'cacar', 'fabricar', 'comprar']);
const arredondar = (g: Ganho): Ganho => ({ ouro: Math.round(g.ouro), xp: g.xp, itens: Object.fromEntries(Object.entries(g.itens).map(([k, n]) => [k, Math.round(n * 10) / 10])) });

export function progresso(m: Mundo, p: Jogador): Progresso | null {
  const e = p.d.plano; if (!e) return null;
  const l = e.plano.passos, s = l[e.indice], parado = e.situacao === 'pausado', voltas = e.plano.repetir || null, conta = (x: Passo) => CONTA.has(x.acao);
  const agora = parado ? nada('em pausa') : atual(m, p, e), volta = parado ? agora : somar([agora, ...l.slice(e.indice + 1).map((_, i) => futuro(m, p, e, e.indice + 1 + i))]);
  // As voltas seguintes repetem a última medida; sem nenhuma completa, valem a tabela.
  const restam = voltas ? voltas - e.volta - 1 : 0, cheia = restam > 0 ? somar(l.map((_, i) => futuro(m, p, e, i))) : null;
  const plano = parado ? agora : !voltas ? nada('rotina sem fim: roda até alguém parar') : cheia ? somar([volta, { ...cheia, segundos: cheia.segundos === null ? null : cheia.segundos * restam }]) : volta;
  const previsto: Ganho = { xp: {}, itens: {}, ouro: 0 }, feito: Ganho = { xp: {}, itens: {}, ouro: 0 };
  l.forEach((x, i) => { if (!RENDE.has(x.acao)) return; renda(previsto, x, x.quantidade! * (voltas ?? 1)); renda(feito, x, x.quantidade! * (e.volta + (i < e.indice ? 1 : 0)) + (i === e.indice && conta(x) ? e.feito : 0)); });
  return {
    situacao: e.situacao, atividade: parado ? 'pausado' : m.atividade(p),
    passo: s ? { n: e.indice + 1, texto: descreverPasso(s), feito: conta(s) ? e.feito : null, quantidade: conta(s) ? s.quantidade! : null, ativo_segundos: seg(e.ativoPasso ?? 0), previsao: agora } : null,
    passos: l.map((x, i) => ({ n: i + 1, texto: descreverPasso(x), situacao: i < e.indice ? 'concluido' as const : i === e.indice ? 'atual' as const : 'pendente' as const, feito: conta(x) ? (i < e.indice ? x.quantidade! : i === e.indice ? e.feito : 0) : null, quantidade: conta(x) ? x.quantidade! : null })),
    passos_concluidos: Math.min(e.indice, l.length), passos_total: l.length, volta: e.volta + 1, voltas,
    desde: e.inicio, ativo_segundos: seg(e.ativo ?? 0), tempos_segundos: Object.fromEntries(Object.entries(e.tempos ?? {}).map(([k, v]) => [k, seg(v)])),
    previsao_volta: volta, previsao_plano: plano,
    ganho: { real: { xp: { ...e.ganhos?.xp } as Record<string, number>, itens: { ...e.ganhos?.itens }, ouro: e.ganhos?.ouro ?? 0 }, previsto_ate_agora: arredondar(feito), previsto: arredondar(previsto), previsto_escopo: voltas ? 'plano' : 'volta', premissas: PREMISSAS },
  };
}

export const duracao = (s: number) => (s < 90 ? `${s} s` : s < 5400 ? `${Math.round(s / 60)} min` : `${(s / 3600).toFixed(1).replace('.', ',')} h`);
const BASE = { ritmo_atual: 'no ritmo medido', volta_anterior: 'pela volta anterior', tabela: 'pela tabela, sem a viagem', prazo: 'pelo prazo', rota: 'pela rota', soma: 'somando os passos' };
export const dizerPrevisao = (v: Previsao) => (v.segundos === null ? `indeterminado (${v.motivo})` : `${v.piso ? 'pelo menos ' : 'cerca de '}${duracao(v.segundos)} ${BASE[v.base!]}${v.motivo ? ` (${v.motivo})` : ''}`);
/** O andamento em texto, para o agente. */
export function resumirProgresso(g: Progresso): string {
  const lista = (x: Ganho) => [...Object.entries(x.xp).map(([k, n]) => `${n} xp de ${k}`), ...Object.entries(x.itens).map(([k, n]) => `${n} ${k}`), ...(x.ouro ? [`${x.ouro} de ouro`] : [])].join(', ') || 'nada';
  return [
    `Andamento: ${g.passos_concluidos}/${g.passos_total} passos concluídos${g.passo?.quantidade ? `; passo atual ${g.passo.feito}/${g.passo.quantidade}` : ''}. Agora: ${g.atividade}. ${duracao(g.ativo_segundos)} de trabalho (${Object.entries(g.tempos_segundos).filter(([, v]) => v).map(([k, v]) => `${k} ${duracao(v)}`).join(', ') || 'começando'}).`,
    `Falta neste passo: ${g.passo ? dizerPrevisao(g.passo.previsao) : 'fechando a volta'}. Falta no plano: ${dizerPrevisao(g.previsao_plano)}${g.voltas === 1 ? '' : `; nesta volta: ${dizerPrevisao(g.previsao_volta)}`}.`,
    `Ganho real: ${lista(g.ganho.real)}. Previsto até aqui (média de caça, sem vendas): ${lista(g.ganho.previsto_ate_agora)}.`,
  ].join('\n');
}
