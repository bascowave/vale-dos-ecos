// Imprime um resumo do mapa gerado: útil ao mexer em mapa.ts.
import { Mapa, LUGARES } from '../src/mapa.ts';
const t0 = performance.now(), m = new Mapa();
console.log('gerado em', (performance.now() - t0).toFixed(0), 'ms');
const s = '."-:~_^,#%o=+';
for (let y = 0; y < m.lado; y += 2) {
  let l = '';
  for (let x = 0; x < m.lado; x++) l += x === 80 && y === 82 ? '@' : s[m.chao[m.i(x, y)]];
  console.log(l);
}
const conta = (a: { tipo: string }[]) => a.reduce<Record<string, number>>((o, r) => (o[r.tipo] = (o[r.tipo] ?? 0) + 1, o), {});
console.log(conta(m.recursos), conta(m.criaturas));
for (const l of LUGARES) console.log(l.id, m.caminho(80, 82, l.x, l.y, 3)?.length ?? 'INALCANÇÁVEL');
