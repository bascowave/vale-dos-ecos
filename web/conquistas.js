// Painel de conquistas: em andamento, coleção e ranking. Só entra em cena quando o servidor diz que elas estão no ar.
// O catálogo vem uma vez por conexão; o progresso, ao abrir e enquanto o painel fica aberto.
import { animacao, retratoAnimado } from './animacao.js';
import { CRIATURA, iconeUrl } from './pintura.js';

const num = n => Math.floor(n).toLocaleString('pt-BR'), num1 = n => n.toLocaleString('pt-BR', { maximumFractionDigits: 1 });
const data = t => new Date(t).toLocaleDateString('pt-BR', { day: 'numeric', month: 'short', year: 'numeric' });
const RARIDADE = { comum: 'Comum', rara: 'Rara', epica: 'Épica' };
const MAX_DESTAQUE = 3;
const retratos = new Map();
/** Desenho da criatura ou do item. A folha animada pode ainda não ter carregado: aí vale o desenho parado, sem guardar. */
export function desenho(id) {
  if (!id.startsWith('c:')) return iconeUrl(id); const k = id.slice(2); if (retratos.has(k)) return retratos.get(k);
  const f = animacao(k); if (f) { const u = retratoAnimado(f).toDataURL(); retratos.set(k, u); return u; } return CRIATURA[k]?.toDataURL?.() ?? iconeUrl('coroa');
}

/** `ui`: el, abas, selecao, verPerfil, abrir, redesenhar e aberto(), do painel que hospeda este. */
export function criarConquistas(J, ui) {
  const { el } = ui; let catalogo = null, catalogoVersao = null, pedindo = false, meu = null, novas = new Set(), veio = 0;
  const v = { aba: 'andamento', aberto: null, ordem: 'total', lista: null, falhou: false, pedido: 0 };
  const daColecao = { familia: '', raridade: '' }, doRanking = { modo: '', familia: '', raridade: '' }; // cada aba com os seus filtros
  const ligadas = () => !!J.mundo?.conquistas, visivel = () => ui.aberto() === 'conquistas';
  const pedir = extra => { if (ligadas() && J.id) J.enviar({ t: 'conquistas', ...extra }); };
  async function buscarCatalogo() {
    const versao = J.mundo?.versao ?? null;
    if ((catalogo && catalogoVersao === versao) || pedindo) return;
    pedindo = true;
    try { const r = await fetch('/api/conquistas'); if (r.ok) { catalogo = await r.json(); catalogo.porId = new Map(catalogo.conquistas.map(c => [c.id, c])); catalogoVersao = versao; } } catch { /* tenta de novo na próxima leitura */ }
    pedindo = false; if (visivel()) ui.redesenhar();
  }
  async function buscarRanking() {
    const pedido = ++v.pedido, q = new URLSearchParams(Object.entries({ ordem: v.ordem, ...doRanking }).filter(([, x]) => x)); let d = null;
    try { const r = await fetch('/api/conquistas/ranking?' + q); if (r.ok) d = await r.json(); } catch { /* fica o aviso na tela */ }
    if (pedido !== v.pedido) return; v.lista = d; v.falhou = !d; if (visivel()) ui.redesenhar();
  }
  setInterval(() => { if (!visivel() || document.hidden) return; if (v.aba === 'ranking') { if (++veio % 3 === 0) buscarRanking(); } else pedir(); }, 10_000);
  let focoEm = 0;
  function aoVoltarFoco() {
    if (document.hidden || !visivel() || !J.id) return;
    const t = performance.now(); if (t - focoEm < 500) return; focoEm = t;
    if (v.aba === 'ranking') buscarRanking(); else pedir();
  }
  document.addEventListener('visibilitychange', aoVoltarFoco);

  /** Raridade em palavra e em forma: círculo, losango e estrela. A cor só reforça. */
  const insignia = (c, tem = true) => el('span', { class: `insignia ${c.raridade ?? 'marca'}${tem ? '' : ' falta'}`, ariaHidden: 'true' }, el('i'), el('img', { src: desenho(c.icone), alt: '' }));
  const selo = c => el('span', { class: 'raridade ' + (c.raridade ?? 'marca') }, RARIDADE[c.raridade] ?? 'Marca');
  const barra = (fracao, texto) => el('div', { class: 'medida', role: 'progressbar', ariaLabel: texto, ariaValuemin: 0, ariaValuemax: 100, ariaValuenow: Math.floor(fracao * 100) }, el('i', { style: `width:${Math.floor(fracao * 100)}%` }));
  const situacao = (c, i) => (i.tem ? `Obtida em ${data(i.tem.em)}` : c.partes.length > 1 ? `${c.partes.filter((p, k) => i.valores[k] >= p.meta).length} de ${c.partes.length}` : `${num(Math.min(i.valores[0], c.partes[0].meta))} de ${num(c.partes[0].meta)}`);

  function detalhe(c, i) {
    const l = [el('p', {}, c.texto)], modos = catalogo.modos, chaves = Object.keys(modos);
    if (!i.tem && c.partes.length > 1) l.push(el('ul', { class: 'partes' }, c.partes.map((p, k) => { const ok = i.valores[k] >= p.meta; return el('li', { class: ok ? 'feito' : '' }, `${ok ? '✓ ' : ''}${p.nome}`, el('span', { class: 'fraco' }, ok ? ' feito' : p.meta > 1 ? ` ${num(i.valores[k])} de ${num(p.meta)}` : ' falta')); })));
    if (i.tem) l.push(el('p', {}, `Modo: ${modos[i.tem.modo]}.${i.tem.origem === 'retroativa' ? ' Reconhecida pelo que você já tinha feito antes de a contagem começar.' : ''}`));
    else if (i.modos.some(x => x)) l.push(el('p', { class: 'fraco' }, `Até aqui: ${i.modos.map((x, k) => [x, modos[chaves[k]]]).filter(q => q[0]).map(([x, r]) => `${r} ${x}%`).join(', ')}.`));
    l.push(el('p', { class: 'fraco' }, i.pct ? `${num1(i.pct)}% de quem jogou no último mês tem esta.` : 'Ninguém que jogou no último mês tem esta ainda.'));
    if (c.aposentada) l.push(el('p', { class: 'fraco' }, 'Saiu de circulação. Quem tem não perde.'));
    if (i.tem) {
      const d = meu.destaque, esta = d.includes(c.id), usa = meu.titulo === c.id;
      l.push(el('div', { class: 'acoes' }, el('button', { class: 'fino', disabled: !esta && d.length >= MAX_DESTAQUE, title: !esta && d.length >= MAX_DESTAQUE ? `O destaque leva até ${MAX_DESTAQUE}` : '', onclick: () => pedir({ destaque: esta ? d.filter(x => x !== c.id) : [...d, c.id] }) }, esta ? 'Tirar do destaque' : 'Destacar no perfil'),
        c.titulo && el('button', { class: 'fino', onclick: () => pedir({ titulo: usa ? null : c.id }) }, usa ? 'Tirar o título' : 'Usar como título')));
    }
    return el('div', { class: 'cq-detalhe' }, l);
  }
  function linha(c) {
    const i = meu.itens[c.id]; if (!i) return null; const aberta = v.aberto === c.id, s = situacao(c, i);
    return el('div', { class: 'cartao conquista' + (i.tem ? ' obtida' : '') }, el('button', { class: 'cq-linha', ariaExpanded: String(aberta), ariaLabel: `${c.nome}, ${RARIDADE[c.raridade] ?? 'Marca'}. ${s}${novas.has(c.id) ? '. Nova' : ''}`, onclick: () => { v.aberto = aberta ? null : c.id; ui.redesenhar(); } },
      insignia(c, !!i.tem), el('span', { class: 'cq-nome' }, el('strong', {}, c.nome), el('span', { class: 'fraco' }, s)), el('span', { class: 'cq-lado' }, novas.has(c.id) && el('b', { class: 'nova' }, 'Nova'), selo(c))),
    !i.tem && barra(i.fracao, `Progresso de ${c.nome}`), aberta && detalhe(c, i));
  }

  const filtro = (onde, rotulo, k, todas, tabela, depois) => el('label', { class: 'campo' }, rotulo, ui.selecao([['', todas], ...Object.entries(tabela).filter(([id]) => k !== 'familia' || catalogo.conquistas.some(c => c.familia === id)).map(([id, r]) => [id, r.nome ?? r])], onde[k], x => { onde[k] = x; depois(); }));
  const passa = c => (!daColecao.familia || c.familia === daColecao.familia) && (!daColecao.raridade || c.raridade === daColecao.raridade);
  function andamento() {
    const l = catalogo.conquistas.filter(c => meu.itens[c.id] && !meu.itens[c.id].tem && !c.aposentada && meu.itens[c.id].fracao > 0).sort((a, b) => meu.itens[b.id].fracao - meu.itens[a.id].fracao).slice(0, 8);
    const chegaram = catalogo.conquistas.filter(c => novas.has(c.id)).sort((a, b) => (meu.itens[b.id].tem?.em ?? 0) - (meu.itens[a.id].tem?.em ?? 0)).slice(0, 6);
    return [chegaram.length ? [el('h3', {}, 'Acabaram de sair'), chegaram.map(linha)] : null, el('h3', {}, 'Mais perto de sair'), l.length ? l.map(linha) : el('p', { class: 'fraco' }, 'Nada começado ainda. Colete, cace, fabrique ou viaje: conta o que o seu personagem fizer.')];
  }
  function colecao() {
    const l = catalogo.conquistas.filter(c => meu.itens[c.id] && passa(c)), grupos = Map.groupBy(l, c => c.familia), redesenhar = () => ui.redesenhar();
    return [filtro(daColecao, 'Família', 'familia', 'Todas', catalogo.familias, redesenhar), filtro(daColecao, 'Raridade', 'raridade', 'Todas', catalogo.raridades, redesenhar), l.length ? null : el('p', { class: 'fraco' }, 'Nada com esses filtros.'),
      [...grupos].map(([f, cs]) => { const dela = cs.filter(c => c.raridade); return [el('h3', {}, `${catalogo.familias[f]} · ${dela.filter(c => meu.itens[c.id].tem).length} de ${dela.length}`), [...Map.groupBy(cs, c => c.cartao).values()].map(g => [g.length > 1 && el('p', { class: 'fraco cq-cartao' }, g[0].cartaoNome), g.map(linha)])]; })];
  }
  function ranking() {
    const d = v.lista, trocar = f => { f(); v.lista = null; v.falhou = false; buscarRanking(); ui.redesenhar(); }, depois = () => trocar(() => {});
    const pos = p => el('div', { class: 'posicao' + (p.nome === J.nome ? ' eu' : '') }, el('div', { class: 'linha' }, el('button', { class: 'nome', title: 'Ver perfil', onclick: () => ui.verPerfil(p.nome) }, `${p.pos}. ${p.nome}`), el('strong', {}, v.ordem === 'pontos' ? `${num(p.pontos)} pontos` : `${num(p.total)} ${p.total === 1 ? 'conquista' : 'conquistas'}`)),
      el('p', { class: 'fraco' }, `${v.ordem === 'pontos' ? `${num(p.total)} ${p.total === 1 ? 'conquista' : 'conquistas'}` : `${num(p.pontos)} pontos`} · épicas ${p.epicas}, raras ${p.raras}, comuns ${p.comuns}`));
    return [
      ui.abas([['total', 'Quantidade'], ['pontos', 'Pontos']], v.ordem, x => trocar(() => { v.ordem = x; })), filtro(doRanking, 'Modo', 'modo', 'Todos', catalogo.modos, depois), filtro(doRanking, 'Família', 'familia', 'Todas', catalogo.familias, depois), filtro(doRanking, 'Raridade', 'raridade', 'Todas', catalogo.raridades, depois),
      v.ordem === 'pontos' && el('p', { class: 'fraco' }, `Comum vale ${catalogo.raridades.comum.pontos}, rara ${catalogo.raridades.rara.pontos} e épica ${catalogo.raridades.epica.pontos}.`),
      !d ? el('p', { class: 'fraco' }, v.falhou ? 'Não deu para carregar o ranking. Tentando de novo em instantes.' : 'Carregando…') : !d.linhas.length ? el('p', { class: 'fraco' }, 'Ninguém aparece aqui ainda. O primeiro lugar está vago.')
        : el('div', { class: 'cartao' }, d.linhas.map(pos), d.voce && !d.linhas.some(p => p.nome === d.voce.nome) && [el('p', { class: 'fraco' }, `Você, entre ${num(d.total)}:`), pos(d.voce)]),
    ];
  }
  function painel() {
    if (!catalogo || !meu) { buscarCatalogo(); return [el('p', { class: 'fraco' }, 'Carregando…')]; }
    return [el('div', { class: 'linha cq-topo' }, el('strong', {}, `${meu.total} de ${meu.disponiveis} conquistas`), el('span', { class: 'fraco' }, `${num(meu.pontos)} pontos`)),
      ui.abas([['andamento', 'Em andamento'], ['colecao', 'Coleção'], ['ranking', 'Ranking']], v.aba, id => { v.aba = id; if (id === 'ranking') { v.lista = null; buscarRanking(); } else pedir(); ui.redesenhar(); }),
      { andamento, colecao, ranking }[v.aba](), v.aba !== 'ranking' && el('p', { class: 'fraco' }, `Coletas, caçadas, ofício e visitas contam desde ${data(meu.desde)}. Não dão ouro, experiência nem força.`)];
  }

  return {
    ligadas, painel, aoVoltarFoco, dados: () => [!!catalogo, meu, [...novas], v.aba, v.aberto, v.ordem, v.lista, v.falhou, daColecao, doRanking], pedir, selo: () => (meu?.novas ? [meu.novas, meu.novas === 1 ? '1 nova' : `${meu.novas} novas`] : ['', '']),
    chegou(m) { meu = m; if (visivel()) for (const [id, i] of Object.entries(m.itens)) if (i.tem?.nova) novas.add(id); if (visivel() && m.novas) pedir({ vistas: true }); },
    abriu() { if (ligadas()) { novas = new Set(Object.entries(meu?.itens ?? {}).filter(([, i]) => i.tem?.nova).map(([id]) => id)); buscarCatalogo(); pedir({ vistas: true }); if (v.aba === 'ranking') buscarRanking(); } },
    entrou() {
      meu = null; novas = new Set();
      if (catalogoVersao !== (J.mundo?.versao ?? null)) { catalogo = null; catalogoVersao = null; }
      pedir();
    },
    /** Parte do perfil de qualquer personagem. No próprio, leva ao painel: no celular em pé é por aqui que se chega. */
    noPerfil(p, eu) {
      const c = p.conquistas; if (!ligadas() || !c) return [];
      return [el('h3', {}, 'Conquistas'), el('div', { class: 'linha' }, el('span', {}, `${num(c.total)} ${c.total === 1 ? 'conquista' : 'conquistas'} · ${num(c.pontos)} pontos`), eu && el('button', { class: 'fino', onclick: () => ui.abrir('conquistas') }, 'Ver conquistas')),
        c.destaque.length ? el('ul', { class: 'cq-destaque' }, c.destaque.map(d => el('li', {}, insignia(d), el('strong', {}, d.nome), selo(d)))) : null];
    },
  };
}
