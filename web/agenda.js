// Botão "Eventos" abaixo do minimapa: o que dá para fazer agora, onde e a que horas.
// Reúne eventos com hora marcada, chefes do mundo e masmorras. O painel completo (V) continua com prêmios e ranking.
import { desenho } from './conquistas.js';


const RETRATO = { lobo_alfa: 'c:lobo_alfa', invasao_prado: 'c:goblin' };

/** `f`: el, confirma, nivelEm, abrir, pequena e ev (o módulo de eventos), de paineis.js. */
export function criarAgenda(J, f) {
  const { el, ev } = f, raiz = document.querySelector('#agenda');
  let chefes = [], aberta = localStorage.getItem('vale.agenda') === 'aberta', visto = '';
  const chefeDe = c => (c ? J.mundo?.criaturas?.[c.tipo] ?? null : null), temEventos = () => !!J.mundo?.eventos;

  /** O que vem primeiro: luta em curso, depois a próxima hora marcada, depois um chefe de pé. */
  function resumo() {
    const l = temEventos() ? [...J.ocorrencias].filter(o => ev.modelo(o)).sort((a, b) => a.inicio - b.inicio) : [], vivo = l.find(ev.emCurso);
    const conhecidos = chefes.filter(c => chefeDe(c)), pe = conhecidos.find(c => !c.volta);
    if (vivo) return { nome: ev.modelo(vivo).nome, texto: 'agora', vivo: true };
    if (l[0]) return { nome: ev.modelo(l[0]).nome, ate: l[0].inicio };
    return pe ? { nome: chefeDe(pe).nome, texto: 'de pé' } : conhecidos.length ? { nome: chefeDe(conhecidos[0]).nome, ate: Math.min(...conhecidos.map(c => c.volta)) } : null;
  }
  const linha = (id, nome, estado, detalhe, acoes, classe = '') => el('li', { class: classe }, el('img', { src: desenho(id), alt: '' }),
    el('div', {}, el('strong', {}, nome), el('p', { class: 'ag-estado' }, ...estado), el('p', { class: 'fraco' }, detalhe)), acoes.length ? el('div', { class: 'acoes' }, acoes) : null);

  function evento(o) {
    const m = ev.modelo(o); if (!m) return null;
    const meu = ev.inscrito(o), nao = ev.trava(o), ja = ev.emCurso(o);
    const estado = o.estado === 'ativa' ? ['Em luta, resta ', ev.contagem(o.ate)] : ja ? ['Aberto agora'] : [`${ev.quando(o.inicio).replace(/^./, c => c.toUpperCase())}, em `, ev.contagem(o.inicio)];
    return linha(RETRATO[o.modelo] ?? 'coroa', m.nome, estado, nao || `Combate ${m.recomendado[0]} a ${m.recomendado[1]}${meu ? '. Você está inscrito.' : ''}`,
      [!meu && !nao && el('button', { class: 'forte fino', onclick: () => ev.participar(o) }, 'Participar'), el('button', { class: 'fino', ariaLabel: `Ir até ${m.nome}`, onclick: () => { ev.ir(o); partiu(); } }, 'Ir até lá')].filter(Boolean), ja ? 'agora' : '');
  }
  function chefe(c) {
    const q = chefeDe(c); if (!q) return null;
    const fraco = f.nivelEm('combate') < c.nivel, ir = () => { if (J.enviar({ t: 'ir', x: c.x, y: c.y })) { J.irPara(c.x, c.y); partiu(); } };
    const estado = c.volta ? ['Volta em ', ev.contagem(c.volta)] : [c.luta ? `Em luta, ${c.vida}% de vida` : 'De pé agora'];
    const v = J.eu?.folego?.vitorias_cheias > 0 && J.eu.folego.vitoria_cheia[c.tipo];
    return linha('c:' + c.tipo, q.nome, estado, `${c.pessoas} pessoas ou mais, combate ${c.nivel}${fraco ? '. Perigoso para o seu nível.' : ''}${v ? `. Vitória cheia: ${v.xp.toLocaleString('pt-BR')} de experiência.` : ''}`.replace('..', '.'),
      [fraco ? f.confirma('chefe' + c.tipo, 'Ir até lá', ir, { class: 'fino' }) : el('button', { class: 'fino', ariaLabel: `Ir até ${q.nome}`, onclick: ir }, 'Ir até lá')], c.volta ? 'longe' : '');
  }
  function masmorra(c) {
    const fraco = f.nivelEm('combate') < c.dificuldades[0].nivel, ir = () => { if (J.enviar({ t: 'ir', ...c.entrada })) { J.irPara(c.entrada.x, c.entrada.y); partiu(); } };
    const niveis = c.dificuldades.map(q => q.nivel).join(', ').replace(/, (\d+)$/, ' ou $1'), d = c.dificuldades[0], premio = d.ouro ? 'ouro, mais' : d.recursos ? 'recursos raros, melhores' : 'equipamento, melhor';
    return linha('coroa', c.nome, ['Aberto'], `1 a 5 no time, com bots nas vagas livres. Exige combate ${niveis}${fraco ? ', e o caminho é perigoso para o seu nível' : ''}. Prêmio: ${premio} nas dificuldades maiores.`,
      [fraco ? f.confirma(c.id, 'Ir até lá', ir, { class: 'fino' }) : el('button', { class: 'fino', ariaLabel: `Ir até ${c.artigo} ${c.nome}`, onclick: ir }, 'Ir até lá')]);
  }
  const masmorras = () => J.mundo.covil?.masmorras.map(masmorra) ?? [linha('coroa', 'Covil das Raízes', ['Em preparação'], 'Ainda não dá para entrar.', [], 'longe')];
  const secao = (titulo, itens) => itens.length ? [el('h3', {}, titulo), el('ul', {}, itens)] : [];

  /** Refaz só quando algo além da contagem muda: assim o foco e o clique não se perdem. */
  function pintar() {
    if (!J.id || !J.mundo) { raiz.hidden = true; return; }
    const r = resumo(); raiz.hidden = !r; if (!r) return;
    const k = JSON.stringify([aberta, r, J.ocorrencias.map(o => [o.id, o.estado, o.ate, o.fechada]), J.seusEventos, chefes, f.nivelEm('combate'), J.eu?.folego?.vitorias_cheias, new Date(ev.agora()).getDate()]); if (k === visto) return; visto = k;
    const foco = [...raiz.querySelectorAll('button')].indexOf(document.activeElement);
    raiz.replaceChildren(el('button', { id: 'ag-botao', class: r.vivo ? 'vivo' : '', ariaExpanded: String(aberta), onclick: e => { alternar(); if (e.detail) document.activeElement?.blur(); } },
      el('span', {}, el('b', {}, 'Eventos'), el('i', { ariaHidden: 'true' }, aberta ? '▴' : '▾')), el('small', {}, el('span', {}, r.nome), r.ate ? ev.contagem(r.ate) : el('span', { class: 'contagem fixa' }, r.texto))),
      ...(aberta ? [el('div', { id: 'ag-lista' },
        ...secao('Com hora marcada', temEventos() ? [...J.ocorrencias].sort((a, b) => a.inicio - b.inicio).map(evento).filter(Boolean) : []),
        ...secao('Chefes do mundo', chefes.map(chefe).filter(Boolean)),
        ...secao('Masmorras', masmorras()),
        temEventos() ? el('button', { class: 'fino', onclick: () => f.abrir('eventos') }, 'Prêmios e ranking') : '')] : []));
    if (foco >= 0) raiz.querySelectorAll('button')[foco]?.focus({ preventScroll: true });
  }
  /** Em tela pequena a lista cobre o caminho: recolhe ao partir. */
  function partiu() { if (aberta && f.pequena()) alternar(); }
  function alternar() { aberta = !aberta; if (aberta) f.aoAbrir?.(); localStorage.setItem('vale.agenda', aberta ? 'aberta' : 'fechada'); pintar(); }
  function fechar() { if (aberta) { aberta = false; localStorage.setItem('vale.agenda', 'fechada'); pintar(); } }
  setInterval(() => { if (!document.hidden) pintar(); }, 1000);
  document.addEventListener('visibilitychange', () => { if (!document.hidden) pintar(); });
  return { pintar, fechar, chefes: () => chefes, chegou: m => { if (typeof m.agora === 'number') J.relogio = m.agora - Date.now(); chefes = m.lista ?? []; pintar(); }, sair: () => { chefes = []; visto = ''; raiz.hidden = true; } };
}
