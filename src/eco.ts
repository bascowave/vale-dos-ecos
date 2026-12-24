// Pontos de Eco: semana, faixas e a conta do ranking. Só contas puras; quem grava é o motor de eventos.
import { HORA_DOS_QUADROS } from './conteudo.ts';
import { TETO_DA_PARTE, MODELOS, type Categoria } from './ocorrencias.ts';
import type { LinhaParticipacao } from './banco.ts';

const DIA = 86_400_000, SEMANA = 7 * DIA, SEGUNDA = 4 * DIA + HORA_DOS_QUADROS; // 1970-01-05, uma segunda, às 6h UTC
export const semanaDe = (t: number) => Math.floor((t - SEGUNDA) / SEMANA);
export const inicioDaSemana = (s: number) => s * SEMANA + SEGUNDA;
/** Começo do dia do jogo, que vira às 6h UTC como os quadros de contratos. */
export const inicioDoDia = (t: number) => Math.floor((t - HORA_DOS_QUADROS) / DIA) * DIA + HORA_DOS_QUADROS;

export const MELHORES = 3; // de cada categoria por semana: constância vale, maratona não
export const FAIXAS = { iniciante: { nome: 'Níveis 1 a 14', de: 1, ate: 14 }, intermediario: { nome: 'Níveis 15 a 25', de: 15, ate: 25 }, avancado: { nome: 'Níveis 26 a 40', de: 26, ate: 40 } };
export type Faixa = keyof typeof FAIXAS;
export const faixaDe = (nivel: number): Faixa => (nivel <= 14 ? 'iniciante' : nivel <= 25 ? 'intermediario' : 'avancado');
export type ModoEco = 'h' | 'r' | 'a' | 'misto';
export const MODOS_ECO: Record<ModoEco, string> = { h: 'Manual', r: 'Rotina', a: 'Agente', misto: 'Misto' };
export const METAS = [
  { pontos: 60, premio: { fragmentos: 1, ouro: 100, itens: {} as Record<string, number> } },
  { pontos: 130, premio: { fragmentos: 2, ouro: 200, itens: { pocao_vida: 3 } as Record<string, number> } },
  { pontos: 200, premio: { fragmentos: 3, ouro: 400, itens: {} as Record<string, number> } },
];

/** Um modo só quando ele fez ao menos 90% da contribuição; senão, misto. */
export function modoDe(m: Partial<Record<string, number>>): ModoEco {
  const total = Object.values(m).reduce<number>((s, n) => s + (n ?? 0), 0);
  return (['h', 'r', 'a'] as const).find(k => total > 0 && (m[k] ?? 0) >= 0.9 * total) ?? 'misto';
}
/** Base da categoria mais até 20% pelo desempenho. Derrota paga parte da base, sem bônus. */
export const pontosDe = (c: Categoria, desempenho: number, parte = 1) => Math.round(Object.values(MODELOS).find(m => m.categoria === c)!.pontos * (parte < 1 ? parte : 1 + 0.2 * Math.max(0, Math.min(1, desempenho))));
/** Quanto alguém fez em relação à parte justa, já com o teto. */
export const parteLimitada = (n: number) => Math.min(TETO_DA_PARTE, n);

type Linha = Pick<LinhaParticipacao, 'conta' | 'nome' | 'categoria' | 'pontos' | 'nivel' | 'modo' | 'inicio'>;
export function somarPontos(l: Pick<Linha, 'categoria' | 'pontos'>[]): number {
  const por = new Map<string, number[]>(); for (const x of l) por.set(x.categoria, [...(por.get(x.categoria) ?? []), x.pontos]);
  return [...por.values()].reduce((s, v) => s + v.sort((a, b) => b - a).slice(0, MELHORES).reduce((a, b) => a + b, 0), 0);
}
export interface Colocado { conta: number; nome: string; pontos: number; participacoes: number; nivel: number; faixa: Faixa; posicao: number; modo: ModoEco }
/** Ranking de uma semana. Com `modo`, só valem as participações feitas daquele jeito. A faixa é a do nível mais recente da semana; empate divide a posição. */
export function classificarEco(linhas: Linha[], f: { modo?: ModoEco; faixa?: Faixa } = {}): Colocado[] {
  const por = new Map<number, Linha[]>(); for (const l of linhas) por.set(l.conta, [...(por.get(l.conta) ?? []), l]);
  const r = [...por].map(([conta, todas]) => {
    const valem = f.modo ? todas.filter(l => l.modo === f.modo) : todas, ultima = todas.reduce((a, b) => (b.inicio >= a.inicio ? b : a)), modos: Record<string, number> = {};
    for (const l of valem) modos[l.modo] = (modos[l.modo] ?? 0) + l.pontos;
    return { conta, nome: ultima.nome, pontos: somarPontos(valem), participacoes: valem.filter(l => l.pontos > 0).length, nivel: ultima.nivel, faixa: faixaDe(ultima.nivel), posicao: 0, modo: modoDe(modos) };
  }).filter(p => p.pontos > 0 && (!f.faixa || p.faixa === f.faixa)).sort((a, b) => b.pontos - a.pontos || a.nome.localeCompare(b.nome));
  r.forEach((p, n) => { p.posicao = n && r[n - 1].pontos === p.pontos ? r[n - 1].posicao : n + 1; });
  return r;
}
