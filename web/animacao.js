// Criaturas com quadros de animação: folhas PNG em web/arte, uma linha de quadros quadrados.
// Quem não está aqui, ou cuja folha ainda não carregou, usa o desenho parado de pintura.js.
// As folhas nascem no Blender; os modelos e os scripts ficam em arte/.
import { tela } from './pintura.js';

const QUADROS = { parado: [0, 1, 2, 3], andar: [4, 5, 6, 7, 8, 9], bater: [10, 11, 12, 13, 14, 15] }, PADRAO = { ...QUADROS, dano: 16 };
const FOLHAS = {
  // Quadros: 0-3 parado, 4-9 andar, 10-15 bater, 16 levar dano (só quem tem `dano`).
  // lado: tamanho do quadro; sola: pixels entre a sola e a borda de baixo; acima: quanto passa do topo da casa; sombra: meia largura
  // bater: recolhe, ergue, segura no alto, desce, impacto, volta
  golem: { arquivo: 'golem.png', lado: 40, sola: 8, acima: 8, sombra: 10, ...QUADROS },
  aranha: { ...PADRAO, arquivo: 'aranha.png', lado: 56, sola: 12, acima: 0, sombra: 10 },
  arqueiro: { ...PADRAO, arquivo: 'arqueiro.png', lado: 48, sola: 12, acima: 3, sombra: 6 },
  cao_cinza: { ...PADRAO, arquivo: 'cao_cinza.png', lado: 64, sola: 12, acima: 2, sombra: 11 },
  caranguejo: { ...PADRAO, arquivo: 'caranguejo.png', lado: 56, sola: 12, acima: 0, sombra: 12 },
  colosso_sino: { ...PADRAO, arquivo: 'colosso_sino.png', lado: 64, sola: 12, acima: 12, sombra: 13 },
  eco_sino: { ...PADRAO, arquivo: 'eco_sino.png', lado: 128, sola: 24, acima: 68, sombra: 24 },
  esqueleto: { ...PADRAO, arquivo: 'esqueleto.png', lado: 56, sola: 12, acima: 6, sombra: 6 },
  espantalho: { ...PADRAO, arquivo: 'espantalho.png', lado: 96, sola: 12, acima: 15, sombra: 8 },
  goblin: { ...PADRAO, arquivo: 'goblin.png', lado: 48, sola: 12, acima: 1, sombra: 6 },
  golem_gelo: { ...PADRAO, arquivo: 'golem_gelo.png', lado: 64, sola: 12, acima: 11, sombra: 12 },
  gosma: { ...PADRAO, arquivo: 'gosma.png', lado: 32, sola: 12, acima: 0, sombra: 7 },
  guardiao: { ...PADRAO, arquivo: 'guardiao.png', lado: 128, sola: 24, acima: 66, sombra: 22 },
  lobo: { ...PADRAO, arquivo: 'lobo.png', lado: 56, sola: 12, acima: 0, sombra: 10 },
  lobo_branco: { ...PADRAO, arquivo: 'lobo_branco.png', lado: 64, sola: 12, acima: 1, sombra: 11 },
  lobo_alfa: { ...PADRAO, arquivo: 'lobo_alfa.png', lado: 128, sola: 24, acima: 49, sombra: 38 },
  rato: { ...PADRAO, arquivo: 'rato.png', lado: 32, sola: 12, acima: 0, sombra: 8 },
  rondante: { ...PADRAO, arquivo: 'rondante.png', lado: 48, sola: 12, acima: 8, sombra: 7 },
  soberano: { ...PADRAO, arquivo: 'soberano.png', lado: 128, sola: 24, acima: 71, sombra: 24 },
  urso: { ...PADRAO, arquivo: 'urso.png', lado: 80, sola: 12, acima: 5, sombra: 12 },
};
const IMPACTO_GRANDE = 380, VOLTA_GRANDE = 620, FIM_GRANDE = 880;
const IMPACTO_PEQUENO = 90, VOLTA_PEQUENO = 220, FIM_PEQUENO = 450;

/** Carrega uma folha sob demanda com backoff em erros; nunca rejeita. */
const carregar = f => {
  if (!f) return Promise.resolve();
  if (f.img) return Promise.resolve();
  if (f._promessa) return f._promessa;
  if (Date.now() < (f._retryAte || 0)) return Promise.resolve();
  f._estado = 'carregando';
  const img = new Image(); img.src = `/arte/${f.arquivo}`;
  f._promessa = img.decode().then(
    () => {
      if (!img.complete || !(img.naturalWidth > 0)) throw new Error('imagem vazia');
      f.img = img;
      f._estado = 'pronta';
      f._falhas = 0;
      f._retryAte = 0;
    },
    () => {
      f._promessa = null;
      f._estado = 'erro';
      const n = Math.min(4, f._falhas || 0);
      f._falhas = n + 1;
      f._retryAte = Date.now() + Math.min(30_000, 3000 * (2 ** n));
    },
  );
  return f._promessa;
};
for (const f of Object.values(FOLHAS)) { f._estado = 'ocioso'; f._promessa = null; f._falhas = 0; f._retryAte = 0; }
if (typeof window !== 'undefined' && typeof window.addEventListener === 'function') {
  window.addEventListener('online', () => {
    for (const f of Object.values(FOLHAS)) {
      if (!f.img) { f._retryAte = 0; f._falhas = 0; }
    }
  });
}
/** Leitura pura: diz se a folha já está pronta na memória, sem disparar download. */
export function temFolhaPronta(tipo) {
  return Object.hasOwn(FOLHAS, tipo) && !!FOLHAS[tipo].img;
}
/** Dispara o carregamento sob demanda de uma única folha, se existir. */
export function garantirFolha(tipo) {
  if (!Object.hasOwn(FOLHAS, tipo)) return Promise.resolve();
  return carregar(FOLHAS[tipo]);
}
/** Dispara e aguarda o carregamento de todas as folhas registradas (ex.: wiki). */
export function carregarTodasFolhas() {
  return Promise.all([...new Set(Object.values(FOLHAS))].map(carregar));
}
/** Thenable preguiçoso: só dispara downloads se algum consumidor fizer await. */
export const folhasProntas = {
  then(ok, err) { return carregarTodasFolhas().then(ok, err); },
  catch(err) { return carregarTodasFolhas().catch(err); },
  finally(fn) { return carregarTodasFolhas().finally(fn); },
};
/** Masmorras: apenas registra as entradas ociosas; cada folha baixa quando aparecer na sala ativa. */
export function carregarFolhasDoCovil() {
  if (FOLHAS.escora_viva) return;
  Object.assign(FOLHAS, {
    escora_viva: { ...PADRAO, arquivo: 'escora_viva.png', lado: 128, sola: 24, acima: 72, sombra: 28, _estado: 'ocioso', _promessa: null, _falhas: 0, _retryAte: 0 },
    covil_casulo: { ...PADRAO, arquivo: 'covil_casulo.png', lado: 48, sola: 4, acima: 22, sombra: 16, _estado: 'ocioso', _promessa: null, _falhas: 0, _retryAte: 0 },
    covil_raiz: { ...PADRAO, arquivo: 'covil_raiz.png', lado: 48, sola: 5, acima: 20, sombra: 15, _estado: 'ocioso', _promessa: null, _falhas: 0, _retryAte: 0 },
    contadora_cinzas: { ...PADRAO, arquivo: 'contadora_cinzas.png', lado: 128, sola: 24, acima: 68, sombra: 28, _estado: 'ocioso', _promessa: null, _falhas: 0, _retryAte: 0 },
    lanterneira_gelo: { ...PADRAO, arquivo: 'lanterneira_gelo.png', lado: 128, sola: 24, acima: 70, sombra: 24, _estado: 'ocioso', _promessa: null, _falhas: 0, _retryAte: 0 },
  });
}
/** Os inimigos das missões usam o corpo de uma criatura do vale. */
export function vestirComo(tipo, base) { if (FOLHAS[base]) FOLHAS[tipo] = FOLHAS[base]; }
export const animacao = tipo => {
  if (!Object.hasOwn(FOLHAS, tipo)) return null;
  const f = FOLHAS[tipo];
  if (f.img) return f;
  garantirFolha(tipo);
  return null;
};
/** Contagem das folhas distintas (deduplica aliases de vestirComo). */
export function statsFolhas() {
  const unicas = new Set(Object.values(FOLHAS));
  let carregadas = 0, carregando = 0;
  for (const f of unicas) {
    if (f._estado === 'pronta' || f.img) carregadas++;
    else if (f._estado === 'carregando') carregando++;
  }
  return { carregadas, carregando, total: unicas.size };
}
/** Atraso em ms até o quadro de impacto: 380 para grandes/chefes, 90 para menores, 45 sem folha. */
export const atrasoContato = tipo => {
  const f = animacao(tipo);
  return !f ? 45 : f.lado >= 96 ? IMPACTO_GRANDE : IMPACTO_PEQUENO;
};

/**
 * Qual quadro mostrar. `golpe` e `ferido`: ms desde o último golpe dado e levado. `aviso`: quanto do golpe anunciado já passou, em ms, e quanto dura.
 * `fase` desencontra a respiração de quem está lado a lado.
 */
export function quadroDe(f, t, { anda = false, golpe = Infinity, ferido = Infinity, aviso = null, fase = 0, calmo = false } = {}) {
  const [recolhe, ergue, segura, desce, impacto, volta] = f.bater, grande = f.lado >= 96;
  if (aviso && aviso.passou < aviso.dura) {
    const p = aviso.passou / aviso.dura;
    if (p < 0.20) return recolhe;
    if (p < 0.38) return ergue;
    if (p < 0.86) return !calmo && Math.floor((aviso.passou - aviso.dura * 0.38) / 220) % 2 === 1 ? ergue : segura;
    return desce;
  }
  if (aviso && aviso.passou >= aviso.dura) {
    const posAviso = aviso.passou - aviso.dura;
    if (posAviso < 180) return impacto;
    if (posAviso < 440) return volta;
  }
  if (grande) {
    if (golpe < 90) return recolhe;
    if (golpe < 185) return ergue;
    if (golpe < 285) return segura;
    if (golpe < IMPACTO_GRANDE) return desce;
    if (golpe < VOLTA_GRANDE) return impacto;
    if (golpe < FIM_GRANDE) return volta;
  } else {
    if (golpe < 30) return ergue;
    if (golpe < 60) return segura;
    if (golpe < IMPACTO_PEQUENO) return desce;
    if (golpe < VOLTA_PEQUENO) return impacto;
    if (golpe < FIM_PEQUENO) return volta;
  }
  if (f.dano !== undefined && ferido < 200) return f.dano;
  if (anda) return f.andar[Math.floor(t / (grande ? 175 : 105)) % f.andar.length];
  return calmo ? f.parado[0] : f.parado[Math.floor(t / (grande ? 280 : 260) + fase) % f.parado.length];
}

/** Desenha um quadro com a sola no pé da casa em (x, y), na escala Z. */
export function desenharQuadro(g, f, n, x, y, Z, vira, deslize = 0) {
  const l = f.lado * Z, px = x + (8 - f.lado / 2) * Z, py = y + (16 - f.lado + f.sola + Math.round(deslize)) * Z;
  g.save(); if (vira) { g.translate(px + l, py); g.scale(-1, 1); } else g.translate(px, py);
  g.drawImage(f.img, n * f.lado, 0, f.lado, f.lado, 0, 0, l, l); g.restore();
}

/** Retrato quadrado para as listas da wiki: 32 × 32, ou maior se a criatura não couber. */
export function retratoAnimado(f) {
  const l = 2 * Math.ceil(Math.max(32, f.acima + 24, f.sombra * 2.7) / 2), c = tela(l, l);
  c.getContext('2d').drawImage(f.img, f.parado[0] * f.lado + (f.lado - l) / 2, f.lado - f.sola + 3 - l, l, l, 0, 0, l, l); return c;
}
