// Evolução: o que a sessão rendeu e custou, contado pelo servidor do mesmo jeito para mão, rotina e agente.
import { el } from './dom.js';

const ORIGEM = { missoes: 'Missões', contratos: 'Contratos', desafios: 'Desafios', mercadora: 'Mercadora', chefes: 'Chefes', eventos: 'Eventos', conserto: 'Conserto', quedas: 'Quedas', alforjes: 'Alforjes', trocas: 'Trocas de evento', oficina: 'Taxa da oficina', caca: 'Caça', criaturas: 'Caça', outros: 'Outros' };
const MODO = { humano: 'Você', rotina: 'Rotina', agente: 'Agente de IA' };
const FIM = { concluido: 'Concluído', falhou: 'Parou', parado: 'Interrompido' };

export function criarEvolucao(J, { img, num, nome, tempo, confirma, abrirSessao }) {
  const b = document.querySelector('#evolucao');
  let visto = '';
  b.addEventListener('click', ev => { if (ev.detail) b.blur(); abrirSessao(); });
  const soma = o => Object.values(o).reduce((a, n) => a + n, 0), sinal = n => (n > 0 ? '+' : n < 0 ? '−' : '') + num(Math.abs(n));
  const hora = t => new Date(t).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' });

  /** Resumo em uma linha, no canto da tela. Sem nada feito, não ocupa espaço. */
  function pintar() {
    const s = J.sessao, xp = s ? soma(s.xp) : 0; b.hidden = !s || !(xp || s.ouro.saldo || soma(s.itens.conseguidos)); if (b.hidden) return;
    const partes = [['XP', s.ritmo ? `${num(s.ritmo.xp)}/h` : sinal(xp)], ['Ouro', s.ritmo ? `${sinal(s.ritmo.ouro)}/h` : sinal(s.ouro.saldo)], ['Ativo', tempo(s.ativo_segundos)]], k = JSON.stringify(partes); if (k === visto) return; visto = k;
    b.replaceChildren(...partes.map(([r, v]) => el('span', {}, el('small', {}, r), el('strong', {}, v))));
    b.setAttribute('aria-label', `Sessão: ${partes.map(p => p.join(' ')).join(', ')}. Abrir detalhes`);
  }
  const itens = l => Object.entries(l).sort((a, c) => c[1] - a[1]);
  const lista = (titulo, l) => (Object.keys(l).length ? el('div', {}, el('p', { class: 'fraco' }, titulo), el('ul', { class: 'itens-sessao' }, itens(l).map(([k, n]) => el('li', { title: nome(k) }, img(k), el('span', {}, `${num(n)}× ${nome(k)}`))))) : null);
  const conta = (r, v, c = '') => el('div', { class: 'linha' }, el('span', {}, r), el('strong', { class: c }, v));
  const numero = (v, r) => el('div', {}, el('strong', {}, v), el('span', { class: 'fraco' }, r));

  function painel() {
    const s = J.sessao; if (!s) return [el('p', { class: 'fraco' }, 'A sessão começa quando você fizer alguma coisa.')];
    const m = J.mundo, r = s.ritmo, o = s.ouro, l = s.luta, xp = Object.entries(s.xp).sort((a, c) => c[1] - a[1]), niveis = Object.fromEntries((r?.niveis ?? []).map(n => [n.pericia, n]));
    const modos = Object.entries(s.modos).filter(([, q]) => q.segundos > 0), trocou = o.recebido || o.pago || o.retido;
    return [
      el('div', { class: 'linha' }, el('p', { class: 'fraco' }, `Desde ${hora(s.desde)} · ${tempo(s.ativo_segundos)} de atividade`), confirma('recomecar sessao', 'Recomeçar', () => J.enviar({ t: 'sessao', op: 'recomecar' }), { class: 'fino', title: 'Zera só esta contagem. O resumo vai para o diário' })),
      el('div', { class: 'numeros' }, numero(r ? num(r.xp) : '–', 'XP por hora'), numero(r ? sinal(r.ouro) : '–', 'ouro por hora'), numero(l.dano_por_segundo ? num(l.dano_por_segundo) : '–', 'dano por segundo'), numero(num(soma(l.abates)), 'abates')),
      el('p', { class: 'fraco' }, r ? `Ritmo dos últimos ${tempo(r.segundos)} de atividade. Ficar parado não conta.` : s.sem_ritmo),
      xp.length > 0 && el('div', { class: 'cartao' }, el('h3', {}, 'Experiência'), xp.map(([k, n]) => { const q = niveis[k]; return el('div', {}, conta(m.pericias[k], `+${num(n)}`), q && el('p', { class: 'fraco' }, `${num(q.por_hora)} por hora. `, q.segundos != null ? `Nível ${q.nivel} em cerca de ${tempo(q.segundos)}${q.motivo ? `; ${q.motivo}` : ''}.` : q.falta ? `Nível ${q.nivel}: ${q.motivo}.` : `Nível ${q.nivel}, ${q.motivo}.`)); })),
      el('div', { class: 'cartao' }, el('h3', {}, 'Ouro'), conta('Ganho', num(o.ganho)), itens(o.entradas).map(([k, n]) => el('p', { class: 'fraco' }, `${ORIGEM[k] ?? k}: ${num(n)}`)), conta('Gasto', num(o.gasto)), itens(o.saidas).map(([k, n]) => el('p', { class: 'fraco' }, `${ORIGEM[k] ?? k}: ${num(n)}`)), conta('Saldo', sinal(o.saldo), o.saldo > 0 ? 'melhor' : o.saldo < 0 ? 'pior' : ''),
        trocou ? el('p', { class: 'fraco' }, `Entre jogadores, fora do saldo: recebeu ${num(o.recebido)}, pagou ${num(o.pago)}${o.retido > 0 ? `, reservou ${num(o.retido)} em encomendas` : o.retido < 0 ? `, ${num(-o.retido)} de reservas antigas voltaram ou foram usadas` : ''}.`) : null),
      Object.values(s.itens).some(q => Object.keys(q).length) && el('div', { class: 'cartao' }, el('h3', {}, 'Itens'), lista('Conseguidos', s.itens.conseguidos), lista('Usados', s.itens.usados), lista('Entregues', s.itens.entregues), lista('Vendidos', s.itens.vendidos), lista('Comprados', s.itens.comprados)),
      (l.dano || l.sofrido || l.quedas) > 0 && el('div', { class: 'cartao' }, el('h3', {}, 'Luta'), conta('Dano causado', num(l.dano)), conta('Dano sofrido', num(l.sofrido)), conta('Curado com comida', num(l.curado)), conta('Vida que voltou sozinha', num(l.descansou)), conta('Quedas', num(l.quedas), l.quedas ? 'pior' : ''),
        Object.keys(l.abates).length > 0 && el('p', { class: 'fraco' }, `Venceu ${itens(l.abates).map(([k, n]) => `${num(n)}× ${m.criaturas[k]?.nome ?? k}`).join(', ')}.`)),
      (Object.keys(s.desgaste).length > 0 || s.quebras > 0) && el('div', { class: 'cartao' }, el('h3', {}, 'Equipamento'), itens(s.desgaste).map(([k, n]) => conta(nome(k), `−${num(n)}%`)), s.quebras > 0 && conta('Peças quebradas', num(s.quebras), 'pior')),
      s.folego_segundos > 0 && el('p', { class: 'fraco' }, `Fôlego gasto: ${tempo(s.folego_segundos)}.`),
      modos.length > 0 && el('div', { class: 'cartao' }, el('h3', {}, 'Quem jogou'), modos.map(([k, q]) => conta(MODO[k] ?? k, `${tempo(q.segundos)} · ${num(q.xp)} XP`))),
      s.fins.length > 0 && el('div', { class: 'cartao' }, el('h3', {}, 'Planos encerrados'), [...s.fins].reverse().map(f => el('p', {}, el('span', { class: 'fraco' }, `${hora(f.em)} · ${FIM[f.como] ?? f.como}: `), f.texto))),
    ];
  }
  /** Por que o último plano terminou, para quem abre o Eco sem plano nenhum. */
  function ultimoFim() {
    const f = J.sessao?.fins.at(-1); if (!f || J.eu.plano) return null;
    return el('div', { class: 'cartao' + (f.como === 'falhou' ? ' alerta' : '') }, el('div', { class: 'linha' }, el('strong', {}, `Último plano: ${(FIM[f.como] ?? f.como).toLowerCase()}`), el('span', { class: 'fraco' }, hora(f.em))), el('p', {}, f.texto));
  }
  return { pintar, painel, ultimoFim };
}
