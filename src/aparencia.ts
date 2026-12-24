// Aparência do personagem: uma lista curta de números, um por campo, na ordem de CAMPOS.
// Só muda o desenho, nunca a regra. Nomes, cores e desenhos de cada opção ficam em web/aparencia.js.
import * as z from 'zod';

/** Quantas opções cada campo tem. Campo novo entra sempre no fim: quem não o tem recebe 0. */
export const CAMPOS = { corpo: 2, pele: 8, cabelo: 13, corCabelo: 12, olhos: 6, barba: 5, traje: 3, corRoupa: 10, corCalca: 6 } as const;
export type Aparencia = number[];

const LIMITES: number[] = Object.values(CAMPOS);
export const esquemaAparencia = z.array(z.int().min(0)).length(LIMITES.length).refine(a => a.every((v, i) => v < LIMITES[i]), 'Opção de aparência desconhecida.');

/** Os seis visuais de antes da personalização, guardados como um número só. */
const ANTIGOS: Aparencia[] = [
  [0, 2, 1, 2, 0, 0, 0, 0, 0], [1, 1, 6, 4, 2, 0, 0, 1, 1], [0, 5, 1, 0, 0, 0, 0, 2, 2],
  [1, 2, 6, 3, 1, 0, 0, 3, 1], [0, 3, 1, 6, 3, 0, 0, 4, 3], [1, 6, 6, 0, 0, 0, 0, 5, 0],
];
export function lerAparencia(a: unknown): Aparencia {
  if (Array.isArray(a)) return LIMITES.map((n, i) => (Number.isInteger(a[i]) && a[i] >= 0 && a[i] < n ? a[i] : 0));
  return [...ANTIGOS[(Number(a) || 0) % ANTIGOS.length]];
}

/** Visual variado e sempre igual para o mesmo id: serve a quem não escolheu e aos moradores. */
export function aparenciaDe(id: number, corpo?: 0 | 1): Aparencia {
  let s = Math.imul(id + 1, 2654435761) >>> 0;
  const a = LIMITES.map(n => { s = Math.imul(s ^ (s >>> 15), 2246822519) >>> 0; s = (s ^ (s >>> 13)) >>> 0; return s % n; });
  const [c, , , , , , t] = a, f = corpo ?? c; a[0] = f;
  if (f === 1) a[5] = 0; else if (t === 2) a[6] = 0; // o sorteio evita combinações raras; a escolha de cada um é livre
  return a;
}
