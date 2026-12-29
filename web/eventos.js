// Eventos na tela: painel, barra de chefe/evento no topo central e lembretes. Só existe quando o servidor manda `eventos` ao entrar.
// Horários chegam absolutos; aqui viram a hora local de quem joga.
import { animacao, retratoAnimado } from './animacao.js';
import { CRIATURA } from './pintura.js';

const $ = s => document.querySelector(s);
const MIN = 60_000, LEMBRETES = [15, 5, 1], ECO_ESPERA = 20 * MIN; // o Eco só parte para esperar quando falta pouco: antes disso, a rotina rende mais
const retratoCache = new Map();
function retratoChefe(tipo) {
  if (!tipo) return '';
  const f = animacao(tipo);
  if (f) {
    const k = 'a:' + tipo;
    if (!retratoCache.has(k)) {
      const rc = retratoAnimado(f), rg = rc.getContext('2d'), id = rg.getImageData(0, 0, rc.width, rc.height).data;
      let minX = rc.width, minY = rc.height, maxX = 0, maxY = 0;
      for (let y = 0; y < rc.height; y++) for (let x = 0; x < rc.width; x++) {
        if (id[(y * rc.width + x) * 4 + 3] > 20) {
          if (x < minX) minX = x; if (x > maxX) maxX = x;
          if (y < minY) minY = y; if (y > maxY) maxY = y;
        }
      }
      const bw = Math.max(1, maxX - minX + 1), bh = Math.max(1, maxY - minY + 1), side = Math.max(bw, bh);
      const sx = minX - (side - bw) / 2, sy = minY - (side - bh) / 2;
      const out = document.createElement('canvas'); out.width = 48; out.height = 48;
      const og = out.getContext('2d'); og.imageSmoothingEnabled = false;
      og.drawImage(rc, sx, sy, side, side, 0, 0, 48, 48);
      retratoCache.set(k, out.toDataURL());
    }
    return retratoCache.get(k);
  }
  if (CRIATURA[tipo]) {
    const k = 'c:' + tipo;
    if (!retratoCache.has(k)) retratoCache.set(k, CRIATURA[tipo].toDataURL());
    return retratoCache.get(k);
  }
  return '';
}
function chipsDeCriatura(c, extras = []) {
  const out = [...extras];
  if (c?.pancada) out.push(['perigo', 'Área']);
  if (c?.veneno) out.push(['perigo', 'Veneno']);
  if (c?.alcance) out.push(['aviso', 'Distância']);
  if (c?.bando) out.push(['aviso', 'Bando']);
  return out;
}

/** O que o painel usa vem de paineis.js: `f` traz el, img, num, abas, selecao, plano, desenhar, selo, verPerfil e nome. */
export function criarEventos(J, f) {
  const { el, img, num } = f;
  const st = { aba: 'agenda', detalhes: new Set(), modo: '', faixa: '', semana: 'atual', rank: null, falhou: false, pedido: 0, pessoalEm: 0, depois: 0, resultado: null };
  J.ocorrencias = []; J.seusEventos = []; J.pessoal = null; J.relogio ??= 0;
  const agora = () => Date.now() + (J.relogio || 0), modelo = o => J.mundo?.eventos?.modelos?.[o.modelo];
  const inscrito = o => J.seusEventos.includes(o.id), eu = () => J.ent.get(J.id);
  const dentro = (o, p, folga = 0) => { const m = modelo(o); return !!p && !!m && Math.max(Math.abs(p.x - m.x), Math.abs(p.y - m.y)) <= m.raio + folga; };
  const emCurso = o => o.estado === 'aberta' || o.estado === 'ativa';

  const conta = ms => { const s = Math.max(0, Math.ceil(ms / 1000)); return s < 3600 ? `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}` : `${Math.floor(s / 3600)} h ${Math.floor((s % 3600) / 60)} min`; };
  /** Contagem que anda sozinha, sem redesenhar o painel. */
  const contagem = ate => { const e = el('span', { class: 'contagem' }, conta(ate - agora())); e.dataset.ate = ate; return e; };
  const quando = t => { const d = new Date(t), dias = Math.round((new Date(d).setHours(0, 0, 0, 0) - new Date(agora()).setHours(0, 0, 0, 0)) / 86_400_000), h = d.toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' }); return `${dias === 0 ? 'hoje' : dias === 1 ? 'amanhã' : d.toLocaleDateString('pt-BR', { weekday: 'long', day: 'numeric' })} às ${h}`; };
  const entre = ([a, b]) => (a === b ? num(a) : `${num(a)} a ${num(b)}`);

  // ----- ações -----
  const ir = o => { const m = modelo(o); if (J.enviar({ t: 'ir', x: m.x, y: m.y })) J.irPara(m.x, m.y); };
  const participar = o => J.enviar({ t: 'evento', op: 'participar', id: o.id }), sair = o => J.enviar({ t: 'evento', op: 'sair', id: o.id });
  const trava = o => { const m = modelo(o), n = f.nivelEm('combate'); return n < m.minimo ? `Exige combate ${m.minimo}; o seu é ${n}.` : o.fechada && !inscrito(o) ? 'A inscrição fechou: a luta passou da metade.' : ''; };

  // ----- painel -----
  function pedirPessoal() {
    if (document.hidden) return;
    const resta = 3000 - (performance.now() - st.pessoalEm); clearTimeout(st.depois);
    if (resta > 0) { st.depois = setTimeout(pedirPessoal, resta); return; }
    st.pessoalEm = performance.now(); J.enviar({ t: 'eventos' });
  }
  async function buscarRanking() {
    const pedido = ++st.pedido, q = new URLSearchParams({ semana: st.semana, ...(st.modo ? { modo: st.modo } : {}), ...(st.faixa ? { faixa: st.faixa } : {}) });
    let d; try { const r = await fetch('/api/eventos/ranking?' + q); d = r.ok ? await r.json() : null; } catch { d = null; }
    if (pedido !== st.pedido) return; st.rank = d; st.falhou = !d; if (f.aberto()) f.desenhar();
  }
  const situacao = o => o.estado === 'ativa' ? [`Em luta: ${modelo(o).fases[o.fase].nome}. Resta `, contagem(o.ate)] : o.estado === 'aberta' ? (o.comeca ? ['Reunindo gente. A luta começa em ', contagem(o.comeca)] : ['Aberto agora. A contagem para a luta começa quando alguém inscrito chegar.']) : [`Abre ${quando(o.inicio)}, em `, contagem(o.inicio)];
  /** Quanto vale a vitória cheia aqui, ou null se o servidor não tem ou se as de hoje já foram. */
  const cheia = id => (J.eu?.folego?.vitorias_cheias > 0 && J.eu.folego.vitoria_cheia[id]) || null;
  const avisoDaVitoria = id => { const q = J.eu?.folego?.vitorias_cheias; return !J.eu?.folego?.vitoria_cheia[id] ? null : el('p', { class: q ? 'destaque' : 'fraco' }, q ? `Vitória cheia: vale mais, conforme o seu nível. ${q === 1 ? 'Resta 1' : `Restam ${q}`} hoje, somando chefes e eventos.` : 'As vitórias cheias de hoje já foram. Até as 3 h, vale o prêmio comum.'); };
  const premioDe = (p, v) => el('ul', { class: 'premios', ariaLabel: 'Prêmio de cada participante' }, [
    el('li', {}, `${num(v ? Math.max(v.xp, p.xp) : p.xp)} de experiência`), el('li', {}, img('moeda'), v && v.ouro >= p.ouro[1] ? num(v.ouro) : entre(p.ouro)), el('li', {}, img('eco'), `${p.fragmentos} fragmento de eco`),
    ...Object.entries(p.itens).map(([k, q]) => el('li', { title: f.nome(k) }, img(k), `${entre(q)}× ${f.nome(k)}`)), ...p.raros.map(r => el('li', { class: 'fraco' }, img(r.item), `${f.nome(r.item)}, ${num(r.chance * 100)}% de chance`))]);
  function agenda() {
    if (!J.ocorrencias.length) return [el('p', { class: 'fraco' }, 'Preparando a agenda…')];
    return J.ocorrencias.map(o => {
      const m = modelo(o), meu = inscrito(o), nao = trava(o), espera = o.inicio - agora() > ECO_ESPERA && !emCurso(o);
      const d = el('details', { open: st.detalhes.has(o.modelo), ontoggle: ev => { if (ev.target.open) st.detalhes.add(o.modelo); else st.detalhes.delete(o.modelo); } }, el('summary', { class: 'fraco' }, 'Fases e prêmio'),
        el('ol', { class: 'fases' }, m.fases.map(q => el('li', {}, el('strong', {}, q.nome + '. '), q.objetivo))), premioDe(m.premio, cheia(o.modelo)), avisoDaVitoria(o.modelo),
        el('p', { class: 'fraco' }, `Vale ${m.pontos} pontos de eco, até 20% a mais pela contribuição. O prêmio é de cada participante e pede ao menos um quarto da parte justa; repetir no mesmo dia rende menos.`));
      return el('div', { class: 'cartao' + (emCurso(o) ? ' pronto' : '') },
        el('div', { class: 'linha' }, el('h3', {}, m.nome), el('span', { class: 'fraco' }, { minichefe: 'Minichefe', evento: 'Evento comunitário' }[m.categoria])),
        el('p', { class: emCurso(o) ? 'destaque' : '' }, ...situacao(o)), el('p', {}, m.resumo),
        el('p', { class: 'fraco' }, `Combate ${m.minimo} ou mais; melhor entre ${m.recomendado[0]} e ${m.recomendado[1]}. Acima disso, os inimigos crescem com o nível do time. ${o.inscritos === 1 ? '1 inscrito' : `${num(o.inscritos)} inscritos`}.`), d,
        meu ? el('p', { class: 'destaque' }, 'Você está inscrito.') : nao ? el('p', { class: 'falta' }, nao) : null,
        el('div', { class: 'acoes' },
          meu ? f.confirma('sair' + o.id, 'Sair', () => sair(o)) : el('button', { class: 'forte', disabled: !!nao, onclick: () => participar(o) }, 'Participar'),
          el('button', { onclick: () => ir(o) }, 'Ir até lá'),
          el('button', { class: 'eco', disabled: !!nao || espera, title: espera ? 'Disponível 20 minutos antes de abrir' : 'Vai até lá, luta e depois volta à rotina', onclick: () => f.plano([{ acao: 'evento', alvo: o.modelo, segundos: 1800 }], { nome: m.nome }) }, 'Mandar o Eco')));
    });
  }
  function semana() {
    const p = J.pessoal; if (!p) return [el('p', { class: 'fraco' }, 'Carregando…')]; const topo = p.semana.metas.at(-1).pontos, proxima = p.semana.metas.find(m => !m.feita);
    return [
      p.caixa.length > 0 && el('div', { class: 'cartao pronto' }, el('h3', {}, 'Esperando espaço no cofre'), p.caixa.map(c => el('p', {}, `${c.nome}: ${Object.entries(c.itens).map(([k, n]) => `${n}× ${f.nome(k)}`).join(', ')}`)), el('p', { class: 'fraco' }, 'Abra espaço no cofre e o prêmio entra sozinho.')),
      el('div', { class: 'cartao' }, el('div', { class: 'linha' }, el('h3', {}, 'Pontos de eco'), el('strong', {}, num(p.semana.pontos))), el('div', { class: 'medida' }, el('i', { style: `width:${Math.min(100, 100 * p.semana.pontos / topo)}%` })),
        el('p', { class: 'fraco' }, proxima ? `Faltam ${num(proxima.pontos - p.semana.pontos)} para a próxima meta. ` : 'Todas as metas da semana cumpridas. ', `A semana vira ${quando(p.semana.termina)}.`),
        el('ul', { class: 'metas' }, p.semana.metas.map(m => el('li', { class: m.feita ? 'feita' : '' }, el('strong', {}, num(m.pontos)), el('span', {}, m.premio), m.feita ? el('span', { class: 'destaque' }, 'Feita') : null))),
        el('p', { class: 'fraco' }, 'Contam as três melhores participações de cada tipo.')),
      el('div', { class: 'linha' }, el('h3', {}, 'Trocar fragmentos'), el('span', { class: 'junto' }, img('eco'), `${num(p.fragmentos)} fragmentos`)),
      el('p', { class: 'fraco' }, 'A troca é com a mercadora, na vila: seu personagem vai até lá.'),
      p.trocas.map(t => el('div', { class: 'cartao' }, el('div', { class: 'linha' }, el('strong', {}, t.nome), el('button', { class: 'fino', disabled: !!t.trava, onclick: () => f.plano([{ acao: 'trocar', alvo: t.id }], { nome: `Trocar por ${t.nome}`.slice(0, 40) }) }, 'Trocar')),
        el('p', { class: 'fraco' }, [`${t.fragmentos} fragmentos`, t.ouro && `${t.ouro} de ouro`, ...Object.entries(t.itens).map(([k, n]) => `${n}× ${f.nome(k)}`)].filter(Boolean).join(', ')), t.trava && el('p', { class: 'fraco' }, t.trava))),
    ];
  }
  function ranking() {
    const d = st.rank, x = J.mundo.eventos, trocar = (k, v) => { st[k] = v; st.rank = null; st.falhou = false; buscarRanking(); f.desenhar(true); };
    const linha = p => el('div', { class: 'linha posicao' + (p.nome === J.nome ? ' eu' : '') }, el('button', { class: 'nome', title: 'Ver perfil', onclick: () => f.verPerfil(p.nome) }, `${p.posicao}. ${p.nome}`), el('span', { class: 'fraco' }, `${num(p.pontos)} pontos · ${x.modos[p.modo]} · nível ${p.nivel}`));
    return [
      f.abas([['atual', 'Esta semana'], ['passada', 'Semana passada']], st.semana, v => trocar('semana', v)),
      el('label', { class: 'campo' }, 'Modo', f.selecao([['', 'Todos'], ...Object.entries(x.modos)], st.modo, v => trocar('modo', v))),
      el('label', { class: 'campo' }, 'Faixa', f.selecao([['', 'Todas'], ...Object.entries(x.faixas).map(([k, q]) => [k, q.nome])], st.faixa, v => trocar('faixa', v))),
      !d ? el('p', { class: 'fraco' }, st.falhou ? 'Não deu para carregar o ranking. Tentando de novo em instantes.' : 'Carregando…') : !d.linhas.length ? el('p', { class: 'fraco' }, 'Ninguém pontuou aqui ainda. O primeiro lugar está vago.')
        : el('div', { class: 'cartao' }, d.linhas.map(linha), d.voce && !d.linhas.some(p => p.nome === d.voce.nome) && [el('p', { class: 'fraco' }, `Você, entre ${num(d.total)}:`), linha(d.voce)]),
      el('p', { class: 'fraco' }, 'Mede contribuição em eventos. Os rankings de níveis e chefes, em Perícias, seguem separados.'),
    ];
  }
  const FIM = { concluida: 'Vitória', fracassada: 'Derrota', cancelada: 'Cancelado' };
  const resultados = () => !J.pessoal ? [el('p', { class: 'fraco' }, 'Carregando…')] : !J.pessoal.resultados.length ? [el('p', { class: 'fraco' }, 'Você ainda não participou de nenhum evento.')]
    : J.pessoal.resultados.map(r => el('div', { class: 'cartao' }, el('div', { class: 'linha' }, el('strong', {}, `${r.nome}: ${FIM[r.estado]?.toLowerCase() ?? r.estado}`), el('span', { class: 'fraco' }, quando(r.em))),
      r.estado === 'cancelada' ? el('p', {}, r.mortes ? `Sem pontos nem prêmio. ${r.mortes} ${r.mortes === 1 ? 'queda' : 'quedas'}.` : 'Sem pontos nem prêmio.') : el('p', {}, `Contribuição de ${r.contribuicao}% da parte justa, ${num(r.pontos)} pontos, ${r.modo}${r.mortes ? `, ${r.mortes} ${r.mortes === 1 ? 'queda' : 'quedas'}` : ''}.`), r.motivo && el('p', {}, r.motivo), r.estado !== 'cancelada' && el('p', { class: 'fraco' }, r.premio ? `Prêmio: ${r.premio}.` : r.elegivel ? 'Sem prêmio.' : 'Abaixo do mínimo para prêmio e pontos.')));
  const PARTES = { agenda, semana, ranking, resultados };
  const irPara = v => { st.aba = v; if (v === 'ranking') buscarRanking(); if (v === 'semana' || v === 'resultados') pedirPessoal(); f.desenhar(true); };
  const painel = () => [f.abas([['agenda', 'Agenda'], ['semana', 'Semana'], ['ranking', 'Ranking'], ['resultados', 'Resultados']], st.aba, irPara), ...PARTES[st.aba]()];
  /** O que faz o painel ser refeito. A luta muda a toda hora: vida dos pontos fica só no cartão. */
  const dados = () => [J.eu?.folego?.vitorias_cheias, J.eu?.folego?.vitoria_cheia, st.aba, J.ocorrencias.map(o => [o.id, o.estado, o.fase, o.fechada, o.inscritos, emCurso(o) || o.inicio - agora() > ECO_ESPERA]), J.seusEventos, J.pessoal, st.rank, st.falhou, f.nivelEm('combate')];
  function aoAbrir() { if (st.aba === 'ranking') buscarRanking(); else if (st.aba !== 'agenda') pedirPessoal(); }

  // ----- barra de chefe / evento no topo central -----
  let visto = '', chefeAtivo = null;
  const barra = (nome, v, m, classe) => el('div', { class: 'ponto ' + classe }, el('span', {}, nome.startsWith('Mourão do ') ? [el('span', { class: 'resto' }, 'Mourão do '), nome.slice(10)] : nome), el('div', { class: 'barra', role: 'img', ariaLabel: `${nome}: ${Math.max(0, v)} de ${m}` }, el('i', { style: `width:${m ? 100 * Math.max(0, v) / m : 0}%` })));
  const barraChefe = (v, m) => el('div', { class: 'barra chefe', role: 'img', ariaLabel: `${Math.max(0, v)} de ${m}` },
    el('i', { style: `width:${m ? 100 * Math.max(0, v) / m : 0}%` }),
    el('div', { class: 'seg-ticks', ariaHidden: 'true' }, el('i'), el('i'), el('i')),
    el('span', {}, `${num(Math.max(0, v))} / ${num(m)} · ${m ? Math.round(100 * Math.max(0, v) / m) : 0}%`));
  const boxRetrato = tipo => {
    const src = retratoChefe(tipo);
    return el('div', { class: 'ev-retrato' }, src ? el('img', { src, alt: '' }) : img('ui_eventos'));
  };
  const bossProximo = () => {
    const eu = J.ent.get(J.id);
    if (!eu || !J.mundo) return null;
    const desafios = new Set((J.meusDesafios?.() ?? []).map(d => d.id));
    let melhor = null, dist = 16;
    for (const e of J.ent.values()) {
      if (e.k !== 'c' || e.v <= 0) continue;
      const c = J.mundo.criaturas[e.t];
      const ehChefe = !!c?.chefe && e.ev !== 1 && (e.v < e.m || J.eu?.alvo === e.i || Math.max(Math.abs(e.x - eu.x), Math.abs(e.y - eu.y)) <= 10);
      const ehDesafio = e.ev === 2 && desafios.has(e.t);
      if (!ehChefe && !ehDesafio) continue;
      const d = Math.max(Math.abs(e.x - eu.x), Math.abs(e.y - eu.y));
      if (d < dist) { dist = d; melhor = e; }
    }
    return melhor;
  };
  function cartao() {
    const s = $('#evento'), p = eu(), r = st.resultado; if (r && performance.now() > r.ate) st.resultado = null;
    const o = J.id && J.mundo?.eventos ? [...J.ocorrencias].sort((a, b) => emCurso(b) - emCurso(a)).find(q => (inscrito(q) && (emCurso(q) || q.estado === 'anunciada')) || (emCurso(q) && dentro(q, p))) : null;
    if (!o && !st.resultado) {
      const bp = J.id ? bossProximo() : null;
      if (!bp) { chefeAtivo = null; s.hidden = true; s.classList.remove('focado'); visto = ''; return; }
      chefeAtivo = bp.i;
      const c = J.mundo.criaturas[bp.t], focado = J.eu?.alvo === bp.i, tipoTag = bp.ev === 2 ? 'Desafio' : 'Chefe', k = `b|${bp.i}|${bp.v}|${bp.m}|${focado}|${!!animacao(bp.t)}`;
      s.hidden = false; s.classList.toggle('focado', focado);
      if (k === visto) return; visto = k;
      const tags = chipsDeCriatura(c, [['aviso', `${tipoTag} · Nv. ${c.nivel}`]]);
      s.replaceChildren(
        el('div', { class: 'ev-topo' }, boxRetrato(bp.t),
          el('div', { class: 'ev-corpo' },
            el('div', { class: 'linha' }, el('strong', {}, c.nome), el('span', { class: 'fraco' }, `Nv. ${c.nivel}`)),
            barraChefe(bp.v, bp.m))),
        el('div', { class: 'ev-rodape' },
          el('span', { class: 'fraco' }, bp.ev === 2 ? 'Alvo da sua missão' : 'Chefe do vale'),
          el('div', { class: 'ev-chips' }, tags.map(([cl, tx]) => el('span', { class: 'chip ' + cl }, tx)))));
      return;
    }
    if (st.resultado) {
      chefeAtivo = null; s.classList.remove('focado');
      const k = 'r' + r.id; s.hidden = false; if (visto === k) return; visto = k;
      s.replaceChildren(...[
        el('div', { class: 'linha' }, el('strong', {}, `${r.nome}: ${FIM[r.estado]?.toLowerCase()}`), el('button', { class: 'fino', ariaLabel: 'Fechar resultado', onclick: () => { st.resultado = null; cartao(); } }, '✕')),
        ...(r.elegivel ? [el('p', {}, `Contribuição de ${r.contribuicao}% da parte justa. +${r.pontos} pontos de eco.`), r.premio ? el('p', {}, `Prêmio: ${r.premio}.`) : null] : [el('p', {}, r.motivo)]),
      ].filter(Boolean)); return;
    }
    const m = modelo(o), meu = inscrito(o), la = dentro(o, p), chefe = o.chefe && J.ent.get(o.chefe), ate = o.estado === 'ativa' ? o.ate : o.estado === 'aberta' ? o.comeca : o.inicio;
    if (!m) { chefeAtivo = null; s.hidden = true; s.classList.remove('focado'); visto = ''; return; }
    chefeAtivo = chefe && o.estado === 'ativa' ? chefe.i : null;
    const focado = !!chefeAtivo && J.eu?.alvo === chefeAtivo;
    s.hidden = false; s.classList.toggle('focado', focado);
    const tipoRetrato = chefe?.t ?? (o.modelo === 'lobo_alfa' ? 'lobo_alfa' : 'goblin');
    const k = JSON.stringify([o.id, o.estado, o.fase, o.pontos.map(q => q.v), meu, la, chefe && [chefe.v, chefe.m], o.lutando, !!o.comeca, o.inscritos, trava(o), focado, !!animacao(tipoRetrato)]);
    if (k === visto) return; visto = k;
    const cMeta = chefe ? J.mundo.criaturas[chefe.t] : null;
    const chips = cMeta ? chipsDeCriatura(cMeta, o.inscritos ? [['aviso', `${num(o.inscritos)} inscritos`]] : []) : (o.inscritos ? [['aviso', `${num(o.inscritos)} inscritos`]] : []);
    const acao = !meu ? (trava(o) ? el('span', { class: 'fraco' }, trava(o)) : el('button', { class: 'forte fino', onclick: () => participar(o) }, 'Participar'))
      : !la ? el('button', { class: 'fino', onclick: () => ir(o) }, 'Ir até lá') : null;
    const desc = o.estado === 'ativa' ? [el('b', {}, `Fase ${o.fase + 1}: ${m.fases[o.fase].nome}`), ` · ${m.fases[o.fase].objetivo}`]
      : [o.estado === 'aberta' ? (o.comeca ? 'Reunindo gente: ninguém ataca antes do fim da contagem.' : 'Aberto: vá até a área.') : 'Prepare comida e esteja na área quando abrir.'];
    s.replaceChildren(...[
      el('div', { class: 'ev-topo' }, boxRetrato(tipoRetrato),
        el('div', { class: 'ev-corpo' },
          el('div', { class: 'linha' }, el('strong', {}, m.nome), el('div', { class: 'ev-dir' }, ate ? contagem(ate) : null, acao)),
          chefe && o.estado === 'ativa' ? barraChefe(chefe.v, chefe.m)
            : el('p', { class: 'ev-sub' }, ...desc))),
      emCurso(o) && o.pontos.length ? el('div', { class: 'pontos' }, o.pontos.map(q => barra(q.nome, q.v, q.m, q.v <= 0 ? 'caiu' : 'nosso'))) : null,
      (chefe && o.estado === 'ativa') || chips.length
        ? el('div', { class: 'ev-rodape' },
            chefe && o.estado === 'ativa' ? el('span', { class: 'ev-sub' }, ...desc) : el('span'),
            chips.length ? el('div', { class: 'ev-chips' }, chips.map(([cl, tx]) => el('span', { class: 'chip ' + cl }, tx))) : null)
        : null,
    ].filter(Boolean));
  }

  // ----- o que chega e o que passa com o tempo -----
  const faltava = new Map();
  function tique() {
    if (!J.id || document.hidden) return;
    for (const e of document.querySelectorAll('.contagem[data-ate]')) e.textContent = conta(e.dataset.ate - agora());
    if (!J.mundo?.eventos) return;
    for (const o of J.ocorrencias) {
      const m = modelo(o); if (!m) continue;
      const resta = (o.inicio - agora()) / MIN, antes = faltava.get(o.id); faltava.set(o.id, resta); if (!inscrito(o) || emCurso(o) || antes === undefined) continue;
      const n = LEMBRETES.find(q => antes > q && resta <= q && resta > 0); if (n) J.avisar(`${m.nome} abre em ${n} min.`);
    }
    cartao(); if (f.aberto()) f.desenhar();
  }
  setInterval(tique, 1000);
  setInterval(() => { if (!document.hidden && f.aberto() && st.aba === 'ranking') buscarRanking(); }, 30_000);
  let focoEm = 0;
  function aoVoltarFoco() {
    if (document.hidden || !J.id) return;
    const t = performance.now(); if (t - focoEm < 500) return; focoEm = t;
    tique();
    if (f.aberto() && st.aba === 'ranking') buscarRanking();
    else if (f.aberto() && (st.aba === 'semana' || st.aba === 'resultados')) pedirPessoal();
  }
  document.addEventListener('visibilitychange', aoVoltarFoco);
  function chegou(m) {
    if (typeof m.agora === 'number') J.relogio = m.agora - Date.now();
    J.ocorrencias = m.lista; J.seusEventos = m.seus; for (const id of faltava.keys()) if (!m.lista.some(o => o.id === id)) faltava.delete(id);
    const vivo = m.lista.find(emCurso), mv = vivo && modelo(vivo); f.selo(vivo ? '!' : 0, mv ? `${mv.nome} em andamento` : ''); cartao(); if (f.aberto()) f.desenhar();
  }
  return {
    painel, dados, aoAbrir, aoVoltarFoco, chegou, cartao, agora, contagem, quando, trava, participar, ir,
    pessoal: m => { J.pessoal = m; if (f.aberto()) f.desenhar(); },
    resultado: r => { st.resultado = { ...r, ate: performance.now() + 20_000 }; cartao(); if (f.aberto() && st.aba !== 'agenda') { pedirPessoal(); if (st.aba === 'ranking') buscarRanking(); } },
    /** Algo do personagem mudou: a troca pode ter ficado possível. */
    mudou: () => { if (f.aberto() && (st.aba === 'semana' || st.aba === 'resultados')) pedirPessoal(); },
    /** Área das lutas em curso de que se participa. */
    minhas: () => J.ocorrencias.filter(o => emCurso(o) && inscrito(o)), dentro, emCurso, modelo, inscrito,
    chefeAtivoId: () => chefeAtivo,
    sair: () => { J.ocorrencias = []; J.seusEventos = []; J.pessoal = null; st.resultado = null; faltava.clear(); chefeAtivo = null; visto = ''; const e = $('#evento'); e.hidden = true; e.classList.remove('focado'); },
  };
}
