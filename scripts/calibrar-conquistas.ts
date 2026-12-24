// Compara as metas das conquistas com o ritmo medido na contagem silenciosa (CONQUISTAS=contar). Só leitura: rode numa cópia do banco, nunca no arquivo em uso.
// Uso: node scripts/calibrar-conquistas.ts copia-do-vale.db [amostra mínima em horas, padrão 2]
import { DatabaseSync } from 'node:sqlite';
import { CONQUISTAS } from '../src/conquistas.ts';
import type { DadosFeitos } from '../src/feitos.ts';

const [arquivo, minimo = '2'] = process.argv.slice(2); if (!arquivo || !(Number(minimo) >= 0)) { console.error('Uso: node scripts/calibrar-conquistas.ts copia-do-vale.db [amostra mínima em horas]'); process.exit(1); }
const db = new DatabaseSync(arquivo, { readOnly: true }), ler = (k: string) => { const l = db.prepare('SELECT valor FROM mundo WHERE chave = ?').get(k) as { valor: string } | undefined; return l && JSON.parse(l.valor); };
const moradores = new Set(Object.values((ler('moradores') ?? {}) as Record<string, number>)), ritmo = new Map<string, { n: number; s: number; gente: number }>(); let pessoas = 0;
for (const { id, dados } of db.prepare('SELECT id, dados FROM personagens').all() as { id: number; dados: string }[]) {
  const f = (JSON.parse(dados) as { feitos?: DadosFeitos }).feitos; if (!f || moradores.has(id)) continue; pessoas++;
  for (const [k, [n, s]] of Object.entries(f.ritmo ?? {})) { const r = ritmo.get(k) ?? { n: 0, s: 0, gente: 0 }; r.n += n; r.s += s; r.gente++; ritmo.set(k, r); }
}
const ALVO = { comum: 1.5, rara: 7.5, epica: 30 } as const, casas = (n: number) => n.toLocaleString('pt-BR', { maximumFractionDigits: 1 }), inicio = ler('conquistas');
console.log(`${pessoas} personagem(ns) com contagem${inicio ? `, desde ${new Date(inicio.desde).toLocaleDateString('pt-BR')}` : ''}. Moradores ficam de fora.`);
console.log('conquista | meta | horas no ritmo medido | esperado | amostra | leitura'); let sem = 0;
for (const c of CONQUISTAS) {
  if (c.requer || !c.raridade || c.partes.length !== 1 || !/^(coleta|abate|feito):/.test(c.partes[0].chaves[0])) continue;
  const p = c.partes[0], l = p.chaves.map(k => ritmo.get(k)).filter(r => r !== undefined), n = l.reduce((s, r) => s + r.n, 0), s = l.reduce((t, r) => t + r.s, 0); if (!n || s < Number(minimo) * 3600) { sem++; continue; }
  const horas = p.meta * s / n / 3600, vezes = horas / ALVO[c.raridade]; console.log([c.id, p.meta, casas(horas), casas(ALVO[c.raridade]), `${n} em ${casas(s / 3600)} h de ${Math.max(...l.map(r => r.gente))} pessoa(s)`, vezes > 1.5 ? 'puxada: considere baixar' : vezes < 0.67 ? 'folgada: considere subir' : 'dentro da faixa'].join(' | '));
}
if (sem) console.log(`${sem} conquista(s) ainda sem amostra de ${minimo} h.`); db.close();
