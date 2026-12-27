// O reflexo no Lago Espelho: repete quem está na margem, só que um instante depois. Quanto mais se anda pela história do vale,
// menos ele se atrasa. É só aparência, desenhada na água, onde ninguém pisa: não esconde criatura nem golpe anunciado.
import { desenharPessoa } from './personagem.js';

const AGUA = 4, GUARDA = 1400, rastros = new Map();

/** O atraso, em milésimos de segundo, para quem já terminou tantos capítulos quantos dizem os quadros das vilas. */
export const atrasoDe = quadros => Math.max(250, 1100 - 30 * Object.values(quadros ?? {}).reduce((n, q) => n + (q?.missao ?? 0), 0));

/** Se a casa (x, y) é do lago. A água dele é parada. */
export const noLago = (lugares, x, y) => { const l = lugares?.lago ?? lugares?.find?.(q => q.id === 'lago'); return !!l && Math.hypot(l.x + 8 - x, l.y - y) < l.raio + 4; };

/** Onde a imagem cai: na água logo abaixo ou, sem ela, na do lado, a até duas casas. Devolve [casas para o lado, linha em que os pés se tocam]. */
export function ondeReflete(agua, x, y) {
  const cx = Math.round(x), cy = Math.round(y);
  for (let k = 1; k <= 2; k++) if (agua(cx, cy + k)) return [0, Math.max(y + 1, cy + k)];
  for (let k = 1; k <= 2; k++) for (const s of [1, -1]) if (agua(cx + s * k, cy)) return [s * k, y + 0.25];
  return null;
}

/** Guarda como cada pessoa está agora. `pessoas` são [id, { x, y, pose, vira, a, eq }]; quem não veio some do espelho. */
export function lembrar(t, pessoas) {
  const vistos = new Set();
  for (const [id, p] of pessoas) {
    vistos.add(id); let r = rastros.get(id); if (!r) rastros.set(id, r = []);
    const u = r.at(-1); if (u && Math.hypot(u.x - p.x, u.y - p.y) > 3) r.length = 0; // foi levado para longe: não atravessa o lago
    r.push({ t, ...p }); while (r.length && r[0].t < t - GUARDA) r.shift();
  }
  for (const id of rastros.keys()) if (!vistos.has(id)) rastros.delete(id);
}

/** Desenha na água cada pessoa como estava há `atraso` milésimos. */
export function desenharReflexos(g, t, atraso, agua, X, Y, Z) {
  for (const r of rastros.values()) {
    const p = r.findLast(q => q.t <= t - atraso); if (!p) continue; // acabou de chegar: o reflexo ainda vem
    const onde = ondeReflete(agua, p.x, p.y); if (!onde) continue;
    const x = p.x + onde[0], pes = Y(onde[1]), cx = Math.round(x), cy = Math.floor(onde[1]);
    g.save(); g.beginPath();
    for (let b = -1; b <= 2; b++) for (let a = -2; a <= 2; a++) if (agua(cx + a, cy + b)) g.rect(X(cx + a), Y(cy + b), 16 * Z, 16 * Z);
    g.clip(); g.translate(0, 2 * pes); g.scale(1, -1); g.globalAlpha = 0.65;
    desenharPessoa(g, p.a, p.eq, p.pose, X(x), pes - 16 * Z, Z, p.vira); g.restore();
  }
}
