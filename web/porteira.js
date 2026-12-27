// A porteira de Gaspar, na trilha ao sul do vilarejo. Abre sozinha para quem chega perto e fecha depois: é só desenho, a passagem está sempre livre.
// Qual delas aparece depende de até onde cada pessoa foi na história do lugar.
import { folhaPronta } from './cenario.js';

/** A casa do poste esquerdo; a passagem são as duas à direita dele. O mesmo lugar de PORTEIRA, em internal/jogo/cenario.go. */
export const PORTEIRA = { x: 60, y: 63 };
/** Quadros de 64 × 48 na linha 16 da folha: velha fechada e aberta, nova fechada e aberta. E as presas, penduradas na travessa. */
const QUADRO = { l: 64, a: 48, y: 16 }, PRESAS = { x: 32, y: 64, l: 32, a: 16, dx: 16, dy: 8 };

/** Tem alguém passando? */
export const porteiraAberta = gente => { for (const e of gente) if (e.k === 'j' && Math.abs(e.px - PORTEIRA.x - 1.5) < 2 && Math.abs(e.py - PORTEIRA.y) < 2) return true; return false; };

/** Desenha a porteira com o canto da casa do poste em (x, y). */
export function desenharPorteira(g, x, y, Z, aberta, quadros) {
  const img = folhaPronta('vilarejos'), feitos = quadros?.porteira?.missao ?? 0; if (!img) return;
  const n = (feitos >= 3 ? 2 : 0) + (aberta ? 1 : 0), topo = y + (16 - QUADRO.a) * Z;
  g.drawImage(img, n * QUADRO.l, QUADRO.y, QUADRO.l, QUADRO.a, x, topo, QUADRO.l * Z, QUADRO.a * Z);
  if (feitos >= 2) g.drawImage(img, PRESAS.x, PRESAS.y, PRESAS.l, PRESAS.a, x + PRESAS.dx * Z, topo + PRESAS.dy * Z, PRESAS.l * Z, PRESAS.a * Z);
}
