// Criaturas com quadros de animação: folhas PNG em web/arte, uma linha de quadros quadrados.
// Quem não está aqui, ou cuja folha ainda não carregou, usa o desenho parado de pintura.js.
// As folhas nascem no Blender; os modelos e os scripts ficam em arte/.
import { tela } from './pintura.js';

const FOLHAS = {
  // lado: tamanho do quadro; sola: pixels entre a sola e a borda de baixo; acima: quanto passa do topo da casa; sombra: meia largura
  // bater: recolhe, ergue, segura no alto, desce, impacto, volta
  golem: { arquivo: 'golem.png', lado: 40, sola: 8, acima: 8, sombra: 10, parado: [0, 1, 2, 3], andar: [4, 5, 6, 7, 8, 9], bater: [10, 11, 12, 13, 14, 15] },
};
const IMPACTO = 160, VOLTA = 420; // ms depois do golpe

/** Resolve quando todas as folhas carregaram ou falharam. */
export const folhasProntas = Promise.all(Object.values(FOLHAS).map(f => {
  const img = new Image(); img.src = `/arte/${f.arquivo}`;
  return img.decode().then(() => { f.img = img; }, () => { /* fica o desenho parado */ });
}));
export const animacao = tipo => (Object.hasOwn(FOLHAS, tipo) && FOLHAS[tipo].img ? FOLHAS[tipo] : null);

/**
 * Qual quadro mostrar. `golpe`: ms desde o último golpe dado. `aviso`: quanto do golpe anunciado já passou, em ms, e quanto dura.
 * `fase` desencontra a respiração de quem está lado a lado.
 */
export function quadroDe(f, t, { anda = false, golpe = Infinity, aviso = null, fase = 0, calmo = false } = {}) {
  const [recolhe, ergue, segura, desce, impacto, volta] = f.bater;
  if (aviso && aviso.passou < aviso.dura) {
    const falta = aviso.dura - aviso.passou, p = aviso.passou / aviso.dura;
    return falta < 90 ? desce : p < 0.25 ? recolhe : p < 0.4 ? ergue : segura;
  }
  const depois = Math.min(golpe, aviso ? aviso.passou - aviso.dura : Infinity);
  if (depois < IMPACTO) return impacto;
  if (depois < VOLTA) return volta;
  if (anda) return f.andar[Math.floor(t / 130) % f.andar.length];
  return calmo ? f.parado[0] : f.parado[Math.floor(t / 260 + fase) % f.parado.length];
}

/** Desenha um quadro com a sola no pé da casa em (x, y), na escala Z. */
export function desenharQuadro(g, f, n, x, y, Z, vira) {
  const l = f.lado * Z, px = x + (8 - f.lado / 2) * Z, py = y + (16 - f.lado + f.sola) * Z;
  g.save(); if (vira) { g.translate(px + l, py); g.scale(-1, 1); } else g.translate(px, py);
  g.drawImage(f.img, n * f.lado, 0, f.lado, f.lado, 0, 0, l, l); g.restore();
}

/** Retrato de 32 × 32 para as listas da wiki. */
export function retratoAnimado(f) {
  const c = tela(32, 32), m = (f.lado - 32) / 2; c.getContext('2d').drawImage(f.img, f.parado[0] * f.lado + m, m + 1, 32, 32, 0, 0, 32, 32); return c;
}
