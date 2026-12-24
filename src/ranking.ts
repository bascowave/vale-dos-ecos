// Listas de classificação do vale. Só leem o que os personagens já guardam; nada aqui altera o jogo.
import { CRIATURAS, PERICIAS, nivelDoXp, somaDosNiveis, type Pericia } from './conteudo.ts';
import type { DadosPersonagem } from './mundo.ts';

export const MODOS = { h: 'Manual', r: 'Rotina', a: 'Agente de IA' } as const;
export type Modo = keyof typeof MODOS;
/** Experiência separada por quem estava no comando quando ela foi ganha. */
export type XpPorModo = Partial<Record<Modo, Partial<Record<Pericia, number>>>>;

const CHEFES = Object.keys(CRIATURAS).filter(k => CRIATURAS[k].chefe);
export const LISTAS: string[] = ['geral', ...Object.keys(PERICIAS), ...CHEFES];

export type Concorrente = Pick<DadosPersonagem, 'id' | 'nome' | 'xp' | 'xpModo' | 'historia'>;
/** `valor` ordena a lista; `xp` desempata (nas listas de chefe não há experiência). */
export interface Posicao { id: number; pos: number; nome: string; valor: number; xp: number }

/**
 * Ordena todo mundo em uma lista. Com `modo`, vale só a experiência ganha naquele modo: o nível mostrado é o que ela daria sozinha.
 * Abates de chefe não são separados por modo. Quem ainda não pontuou fica de fora.
 */
export function classificar(todos: Concorrente[], lista: string, modo?: Modo): Posicao[] {
  const chefe = CHEFES.includes(lista);
  return todos.map(d => {
    if (chefe) return { id: d.id, pos: 0, nome: d.nome, valor: d.historia?.abates[lista] ?? 0, xp: 0 };
    const xp = modo ? d.xpModo?.[modo] ?? {} : d.xp;
    if (lista !== 'geral') { const v = xp[lista as Pericia] ?? 0; return { id: d.id, pos: 0, nome: d.nome, valor: nivelDoXp(v), xp: v }; }
    return { id: d.id, pos: 0, nome: d.nome, valor: somaDosNiveis(xp), xp: Object.values(xp).reduce((s, v) => s + v, 0) };
  }).filter(p => (chefe ? p.valor : p.xp) > 0)
    .sort((a, b) => b.valor - a.valor || b.xp - a.xp || a.id - b.id)
    .map((p, i, l) => { const antes = l[i - 1]; p.pos = antes && antes.valor === p.valor && antes.xp === p.xp ? antes.pos : i + 1; return p; }); // empate divide a posição
}
