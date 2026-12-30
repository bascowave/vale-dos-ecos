// Comparação de equipamento: a peça vestida e a candidata, lado a lado, com o que cada uma exige e de onde vem.
import { el } from './dom.js';

const PERICIA = { arma: 'combate', armadura: 'combate', machado: 'corte', picareta: 'mineracao', vara: 'pesca', foice: 'coleta' };
const link = (rota, texto) => el('a', { href: `/wiki#/${rota}`, target: '_blank', rel: 'noopener', title: 'Abre a wiki em outra aba' }, texto);

/** De onde a peça sai: receita, criatura que a deixa cair ou loja. */
export function origemDe(J, k) {
  const m = J.mundo, i = m.itens[k], r = m.receitas[k], quem = Object.entries(m.criaturas).filter(([, c]) => c.saque?.some(s => s.item === k)).slice(0, 3);
  const partes = [r && ['Fabrica-se com ', ...Object.entries(r.ingredientes).flatMap(([q, n], x) => [x ? ', ' : '', `${n}× `, link(`item/${q}`, m.itens[q].nome)]), ` (Ofício ${r.nivel})`], quem.length && ['Cai de ', ...quem.flatMap(([q, c], x) => [x ? ', ' : '', link(`bicho/${q}`, c.nome)])], i.loja && [`Iara vende por ${i.loja}`]].filter(Boolean);
  return partes.length ? el('p', { class: 'fraco origem' }, partes.flatMap((p, x) => [x ? '. ' : '', ...p]), '.') : null;
}

/** Tabela "vestido × esta". Devolve null se não é equipamento. */
export function comparar(J, k, { num, nivelEm, origem = true } = {}) {
  const m = J.mundo, e = J.eu, i = m.itens[k]; if (!i?.slot) return null;
  const atual = e.equipado[i.slot], a = m.itens[atual] ?? {}, igual = atual === k, per = PERICIA[i.slot], meu = nivelEm(per), cem = v => Math.round((v ?? 0) * 100);
  const linhas = [['Ataque', a.ataque ?? 0, i.ataque ?? 0, ''], ['Defesa', a.defesa ?? 0, i.defesa ?? 0, ''], ['Rapidez na coleta', cem(a.rapidez), cem(i.rapidez), '%']].filter(([, x, y]) => x || y);
  const dif = (x, y, u) => { const d = y - x; return el('td', { class: d > 0 ? 'melhor' : d < 0 ? 'pior' : 'fraco' }, d ? `${d > 0 ? '+' : '−'}${num(Math.abs(d))}${u}` : 'igual'); };
  const gasto = atual && Math.floor(e.desgaste[atual] ?? 0), pode = !i.nivel || meu >= i.nivel;
  if (igual) return el('div', { class: 'comparar' }, el('p', { class: 'fraco' }, 'É a peça que você veste.'), origem && origemDe(J, k));
  return el('div', { class: 'comparar' },
    el('table', {}, el('caption', { class: 'so-leitor' }, `Comparação entre ${a.nome ?? 'nada'} e ${i.nome}`), el('thead', {}, el('tr', {}, el('td'), el('th', { scope: 'col' }, atual ? link(`item/${atual}`, a.nome) : 'Nada vestido'), el('th', { scope: 'col' }, link(`item/${k}`, i.nome)), el('th', { scope: 'col' }, 'Muda'))),
      el('tbody', {}, linhas.map(([r, x, y, u]) => el('tr', {}, el('th', { scope: 'row' }, r), el('td', {}, num(x) + u), el('td', {}, num(y) + u), dif(x, y, u))),
        el('tr', {}, el('th', { scope: 'row' }, `Exige ${m.pericias[per]}`), el('td', {}, a.nivel ?? (atual ? 1 : '–')), el('td', {}, i.nivel ?? 1), el('td', { class: pode ? 'melhor' : 'pior' }, pode ? `você tem ${meu}` : `faltam ${i.nivel - meu}`)))),
    gasto >= 1 ? el('p', { class: 'fraco' }, `A peça vestida está ${gasto}% gasta${gasto >= 60 ? ' e já rende menos. O conserto devolve' : ''}.`) : null,
    origem && origemDe(J, k));
}
