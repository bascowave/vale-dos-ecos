// O ar de cada região: a luz que tinge a cena e o que flutua nela. Uma região sem entrada aqui fica com a luz comum do vale.
// É só aparência: nada aqui pode esconder um inimigo ou um golpe anunciado.
import { azar } from './pintura.js';

/** `luz` multiplica as cores da cena, em 0 a 255. `brilho` é quanto das luzes da noite aparece de dia. */
const AR = {
  ruinas: { luz: [230, 213, 206], brilho: 0.4, ar: cinzas },
};

/** O ar em (x, y), com a força de 0 a 1: cresce aos poucos, da borda do lugar até 30% para dentro. */
export function arDe(lugares, x, y) {
  let melhor = null, forca = 0;
  for (const l of lugares ?? []) {
    if (!AR[l.id]) continue;
    const f = Math.min(1, Math.max(0, (1.05 - Math.hypot(l.x - x, l.y - y) / l.raio) / 0.35)), suave = f * f * (3 - 2 * f);
    if (suave > forca) { forca = suave; melhor = AR[l.id]; }
  }
  return melhor && { ...melhor, forca };
}

const volta = (v, n) => ((v % n) + n) % n;
/** Cinza que desce de lado e, entre ela, umas poucas brasas que sobem e apagam. (ox, oy) prende os grãos ao mundo: andar não os arrasta. */
function cinzas(g, t, ox, oy, W, H, Z, forca) {
  const L = W + 40 * Z, A = H + 40 * Z, quantos = Math.round(W * H / (Z * Z) / 480);
  for (let i = 0; i < quantos; i++) {
    const a = azar(i, 1, 61), b = azar(i, 2, 61), c = azar(i, 3, 61), brasa = i % 7 === 0, s = t / 1000;
    const x = volta(ox + a * L + s * (4 + c * 5) * Z + Math.sin(s * (0.5 + c) + i) * 3 * Z, L) - 20 * Z;
    const y = volta(oy + b * A + s * (brasa ? -9 - c * 6 : 5 + c * 6) * Z, A) - 20 * Z;
    const vida = brasa ? Math.sin(volta(s / (3 + c * 2) + a, 1) * Math.PI) : 1;
    g.globalAlpha = forca * vida * (brasa ? 0.95 : 0.5 + c * 0.4); g.fillStyle = brasa ? (c > 0.5 ? '#f08a3c' : '#d9553f') : c > 0.6 ? '#c7beb8' : '#aaa09b';
    g.fillRect(Math.round(x / Z) * Z, Math.round(y / Z) * Z, (c > 0.85 && !brasa ? 2 : 1) * Z, Z);
  }
  g.globalAlpha = 1;
}
