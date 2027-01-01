// Painéis da interface. Todo texto entra por textContent: nada vindo de jogadores vira HTML.
import { ESTRUTURA, iconeUrl } from './pintura.js';
import { desenharSobreposicaoMapa, faixaNivel, iconeMapaUrl, INFO_LUGARES } from './mapa_arte.js';
import { criarConquistas } from './conquistas.js';
import { busto, pintarRetrato } from './personagem.js';
import { criarEventos } from './eventos.js';
import { criarAgenda } from './agenda.js';
import { garantirStepUp } from './seguranca.js';
import { el } from './dom.js';
import { cartaoAcessoConta } from './social.js';
import { criarJornada } from './jornada.js';
import { criarEvolucao } from './evolucao.js';
import { criarPlanos } from './planos.js';
import { comparar } from './comparar.js';
export { el };

const $ = s => document.querySelector(s);
const img = id => el('img', { class: 'ic', src: iconeUrl(id), alt: '' });
const num = n => n.toLocaleString('pt-BR', { maximumFractionDigits: 1 });
const hora = t => new Date(t).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' });
// O Eco fica no centro da barra, com o personagem à esquerda e o mundo à direita.
const MENU = [['perfil', 'Perfil', 'f'], ['mochila', 'Mochila', 'i'], ['oficio', 'Ofício', 'o'], ['pericias', 'Perícias', 'p'], ['eco', 'Eco', 'e'], ['contratos', 'Missões', 'c'], ['grupo', 'Grupo', 'g'], ['mercado', 'Mercado', 'k'], ['mapa', 'Mapa', 'm'], ['conquistas', 'Conquistas', 'n']]; // Conquistas só aparece se o servidor as tiver

// Crédito exigido pela licença (veja NOTICE): precisa continuar visível em versões modificadas.
const fora = (href, texto) => el('a', { href, target: '_blank', rel: 'noopener' }, texto);
const creditos = () => el('p', { class: 'creditos' }, 'Baseado em ', fora('https://github.com/bascowave/vale-dos-ecos', 'Vale dos Ecos'), ', de bascowave. ', fora('/codigo', 'Código-fonte'), ' sob AGPL-3.0, sem garantia.');

// As peças em volta do personagem, três de cada lado. O terceiro campo é o desenho que vira silhueta no espaço vazio.
const VESTE = [['arma', 'Arma', 'espada_treino'], ['armadura', 'Armadura', 'gibao_couro'], ['vara', 'Vara', 'vara_tosca'], ['machado', 'Machado', 'machado_tosco'], ['picareta', 'Picareta', 'picareta_tosca'], ['foice', 'Foice', 'foice_tosca']];
const PERICIA_DO_SLOT = { arma: 'combate', armadura: 'combate', machado: 'corte', picareta: 'mineracao', vara: 'pesca', foice: 'coleta' };
// Seção da wiki que cada painel abre.
const naWiki = (k, texto) => el('a', { class: 'wiki', href: `/wiki#/item/${k}`, target: '_blank', rel: 'noopener', title: 'Abre a wiki em outra aba' }, texto);
const WIKI = { eco: 'agente', mochila: 'materiais', oficio: 'equipamentos', contratos: 'bestiario', mercado: 'materiais', mapa: 'lugares', placa: 'historia' };

export function criarPaineis(J) {
  let perfil = null, quem = null, rosto = ''; // perfil mostrado e de quem ele é (null: o próprio)
  let aberto = null, sel = null, abaEco = 'rotina', assinatura = '', ultimoPlano = '';
  // O formulário de rotina guarda a escolha entre redesenhos.
  const rot = { tipo: 'coletar', alvo: 'pinheiro', quantidade: 20, depois: 'depositar', repetir: true, semFolego: 'continuar', consertar: true, encomendar: false, precos: {}, nome: '', guarda: { ligada: false, regiao: '', acima: 3, comida: 0, orcamento: 0 } };
  const mk = { aba: 'itens', item: null, lado: 'compra', q: null, preco: null }; // o que está escolhido no mercado
  const rk = { aba: 'pericias', lista: 'geral', modo: '', dados: null, falhou: false, pedido: 0 };
  let quadro = null; // quadro aberto em Missões; null mostra as abas
  let abaMissoes = 'andamento';
  let falando = null; // o NPC com quem se conversa: o painel mostra só o que ele faz. null: aberto pelo menu
  const corpo = $('#painel-corpo'), pe = el('div', { id: 'painel-pe', hidden: true }); corpo.after(pe); // o detalhe do item fica no pé, à vista mesmo com a lista rolada
  let mostrarSel = false;
  const nome = i => J.mundo.itens[i]?.nome ?? i;
  // Ação sem volta: o primeiro clique vira "Confirmar?" por 4 s. O pedido fica fora do botão porque o painel é refeito o tempo todo.
  let pedindo = null;
  function confirma(chave, texto, f, props = {}) {
    const b = el('button', { ...props, onclick: ev => {
      if (pedindo?.chave === chave) { if (performance.now() - pedindo.em < 350) return; clearTimeout(pedindo.fim); pedindo = null; pintar(ev.currentTarget); f(); return; } // clique duplo não confirma
      if (pedindo) { clearTimeout(pedindo.fim); const antes = pedindo; pedindo = null; antes.soltar(); }
      const soltar = () => { const q = [...document.querySelectorAll('[data-confirma]')].find(q => q.dataset.confirma === chave); if (q) q.repintar(); };
      pedindo = { chave, em: performance.now(), soltar, fim: setTimeout(() => { pedindo = null; soltar(); }, 4000) }; pintar(ev.currentTarget);
    } });
    const pintar = q => { const sim = pedindo?.chave === chave; q.textContent = sim ? 'Confirmar?' : texto; q.classList.toggle('certeza', sim); };
    b.dataset.confirma = chave; b.repintar = () => pintar(b); pintar(b); return b;
  }
  /** Botões de venda à mercadora, com o que ela paga pela pilha. */
  const vender = (k, n, unit) => {
    const v = n === 1 && unit !== undefined ? unit : (J.eu.venda[k] ?? 0);
    const b = (r, extra, disabled = false, title = '') => el('button', { class: 'fino', disabled, title, onclick: () => plano([{ acao: 'vender', item: k, ...extra }]) }, r);
    if (n > 1) {
      const semUnit = unit !== undefined && unit < 1;
      return [
        b('Vender 1', { quantidade: 1 }, semUnit, semUnit ? 'A mercadora paga 0 por 1 unidade agora; venda mais de uma vez.' : ''),
        b(`Vender tudo por cerca de ${num(v)}`, {}, v < 1, v < 1 ? 'A mercadora não paga nem 1 de ouro por essa quantidade agora.' : ''),
      ];
    }
    return [b(`Vender por cerca de ${num(v)}`, {}, v < 1, v < 1 ? 'A mercadora paga 0 por 1 unidade agora; junte mais ou espere o preço subir.' : '')];
  };
  /** Tarefa curta: passa na frente da rotina, que continua depois. */
  const plano = (passos, extra = {}) => J.enviar({ t: 'plano', breve: true, plano: { passos, repetir: 1, ...extra } });
  const nivel = xp => { let n = 1; while (n < J.mundo.niveis.length - 1 && xp >= J.mundo.niveis[n]) n++; return n; };
  const nv = p => nivel(J.eu.xp[p]);

  // Quem usa o teclado precisa que o foco fique onde está; quem usa o mouse, que ele saia, para as teclas voltarem ao personagem.
  let porTeclado = false, abridor = null;
  addEventListener('keydown', () => { porTeclado = true; }, true); addEventListener('pointerdown', () => { porTeclado = false; }, true);
  for (const f of ['click', 'change']) $('#painel').addEventListener(f, ev => { const a = document.activeElement; if (!porTeclado && $('#painel').contains(a) && a.matches(f === 'change' ? 'button, [type=checkbox], [type=range], select' : 'button, a, [type=checkbox], [type=range]') && (f === 'change' || ev.detail)) a.blur(); });
  let comLetras = localStorage.getItem('vale.atalhos') !== 'nao';
  function ligarLetras(sim) { comLetras = sim; localStorage.setItem('vale.atalhos', sim ? 'sim' : 'nao'); document.body.classList.toggle('sem-letras', !sim); for (const [id, , t] of MENU) sim ? botoes[id].setAttribute('aria-keyshortcuts', t.toUpperCase()) : botoes[id].removeAttribute('aria-keyshortcuts'); }
  // Clique de mouse não deixa o foco no botão; senão o próximo Enter o aciona de novo em vez de abrir o chat. Pelo teclado (detail 0) o foco fica.
  const soltar = ev => { if (ev.detail) ev.currentTarget.blur(); };
  const botoes = {};
  const menuEl = $('#menu'), maisPop = $('#mais-pop');
  const ROTULO_CURTO = { mochila: 'Bolsa', mercado: 'Troca' };
  const btnMais = el('button', { id: 'btn-mais', type: 'button', ariaExpanded: 'false', ariaControls: 'mais-pop', ariaLabel: 'Mais painéis', onclick: ev => { soltar(ev); alternarMais(); } },
    el('span', { class: 'mais-ico', ariaHidden: 'true' }, '⋯'),
    el('small', { ariaHidden: 'true' }, 'Mais'),
    el('span', { class: 'selo', hidden: true }));
  btnMais.dataset.nome = 'Mais';
  const atualizarMeiaMenu = () => { if (menuEl) document.documentElement.style.setProperty('--meia-menu', Math.round(menuEl.getBoundingClientRect().width / 2) + 'px'); };
  if (typeof ResizeObserver !== 'undefined') new ResizeObserver(atualizarMeiaMenu).observe(menuEl);
  function fecharMais() {
    if (!maisPop.hidden) { maisPop.hidden = true; btnMais.setAttribute('aria-expanded', 'false'); }
  }
  function atualizarSeloMais() {
    let soma = 0, temAlerta = false;
    for (const [id] of MENU) {
      const b = botoes[id]; if (!b || b.hidden) continue;
      if (getComputedStyle(b).display === 'none') {
        const s = b.lastElementChild;
        if (s && !s.hidden && s.textContent) { const n = Number(s.textContent); if (Number.isFinite(n)) soma += n; else temAlerta = true; }
      }
    }
    const sm = btnMais.lastElementChild;
    const txt = soma > 0 ? String(soma) : temAlerta ? '!' : '';
    sm.hidden = !txt; sm.textContent = txt;
  }
  function renderMais() {
    const ocultos = MENU.filter(([id]) => botoes[id] && !botoes[id].hidden && getComputedStyle(botoes[id]).display === 'none');
    maisPop.replaceChildren(...ocultos.map(([id, rotulo]) => {
      const s = botoes[id].lastElementChild, badge = s && !s.hidden && s.textContent;
      return el('button', { type: 'button', role: 'menuitem', onclick: () => { fecharMais(); alternar(id); } },
        img('ui_' + id), el('span', {}, rotulo), badge ? el('span', { class: 'selo' }, badge) : null);
    }));
  }
  function alternarMais() {
    const abrirPop = maisPop.hidden;
    if (abrirPop) { J.fecharSom?.(); agenda.fechar?.(); renderMais(); }
    maisPop.hidden = !abrirPop; btnMais.setAttribute('aria-expanded', String(abrirPop));
  }
  document.addEventListener('pointerdown', e => { if (!maisPop.hidden && !e.target.closest?.('#mais-pop, #btn-mais')) fecharMais(); });
  addEventListener('resize', () => { fecharMais(); atualizarSeloMais(); atualizarMeiaMenu(); });
  function botaoDoMenu([id, rotulo, tecla], antes = null) {
    const T = tecla.toUpperCase(), curto = ROTULO_CURTO[id] ?? rotulo;
    const b = botoes[id] = el('button', { class: id === 'eco' ? 'eco' : '', onclick: ev => { soltar(ev); fecharMais(); alternar(id); }, ariaPressed: 'false', ariaLabel: rotulo, ariaKeyshortcuts: T }, img('ui_' + id), el('kbd', { ariaHidden: 'true' }, T), el('small', { ariaHidden: 'true' }, curto), el('span', { class: 'selo', hidden: true }));
    b.dataset.nome = rotulo; b.dataset.painel = id; menuEl.insertBefore(b, antes);
  }
  for (const m of MENU) botaoDoMenu(m);
  menuEl.append(btnMais);
  ligarLetras(comLetras); botoes.conquistas.hidden = true;
  /** Selo no canto do botão; `motivo` entra na dica e no nome lido em voz alta. */
  function selo(id, texto, motivo) {
    const b = botoes[id], s = b.lastElementChild, nome = MENU.find(m => m[0] === id)[1] + (texto ? `: ${motivo}` : '');
    if (b.dataset.nome !== nome) { b.dataset.nome = nome; b.setAttribute('aria-label', nome); s.hidden = !texto; s.textContent = texto || ''; }
    atualizarSeloMais();
  }
  $('#f-ouro').append(img('moeda'), el('span'));
  $('#fechar').addEventListener('click', fechar); $('#f-rosto').addEventListener('click', ev => { soltar(ev); verPerfil(null); });
  // Ao entrar, o servidor reenvia as últimas falas: `entrouEm` evita contá-las como não lidas.
  // A conversa fica recolhida até ser chamada. `rapida`: aberta pelo Enter, recolhe sozinha depois do envio ou do Esc.
  // Em tela pequena, conversa e painel não cabem juntos: abrir um recolhe o outro.
  const pequena = matchMedia('(max-width: 820px), (orientation: landscape) and (max-height: 500px)');
  const abasConversa = [...document.querySelectorAll('[data-aba]')];
  let abaConversa = 'chat', conversaAberta = localStorage.getItem('vale.conversa') === 'aberta', rapida = false, naoLidas = 0, entrouEm = 0;
  function pintarConversa() {
    $('#conversa').classList.toggle('min', !conversaAberta);
    for (const b of abasConversa) { const id = b.dataset.aba, s = conversaAberta && id === abaConversa, r = $('#' + id); b.setAttribute('aria-pressed', s); if (s && r.hidden) { r.hidden = false; r.scrollTop = r.scrollHeight; } else r.hidden = !s; }
    if (conversaAberta && abaConversa === 'chat') naoLidas = 0;
    const n = $('#nao-lidas'); n.hidden = !naoLidas; n.textContent = naoLidas > 99 ? '99+' : naoLidas; n.setAttribute('aria-label', `${naoLidas} não lidas`);
  }
  function mostrarConversa(abrir, aba = abaConversa) { conversaAberta = abrir; abaConversa = aba; rapida = false; if (abrir && pequena.matches) fechar(); localStorage.setItem('vale.conversa', abrir ? 'aberta' : 'recolhida'); pintarConversa(); }
  for (const b of abasConversa) b.addEventListener('click', () => mostrarConversa(!(conversaAberta && abaConversa === b.dataset.aba), b.dataset.aba));
  $('#minimizar').addEventListener('click', () => mostrarConversa(false));
  function falar() { if (pequena.matches) fechar(); if (!conversaAberta) { conversaAberta = rapida = true; } abaConversa = 'chat'; pintarConversa(); $('#fala').focus(); }
  function falou() { $('#fala').blur(); if (rapida) { conversaAberta = rapida = false; pintarConversa(); } }
  pintarConversa();
  /** Quem está jogando e os botões que mudam isso: no quadro lateral e, em tela pequena, também no painel Eco. */
  function controle(e) {
    const p = e.plano, ag = agenteNoComando(e), pausado = p?.situacao === 'pausado';
    // O segundo botão: parar com calma enquanto o plano roda, ou desistir dele quando já está em pausa.
    const segundo = !p || J.covilEmLuta?.() ? null : pausado ? { texto: 'Encerrar', t: 'parar', dica: 'Termina o plano. Ele não volta sozinho' } : p.pausar ? { texto: 'Continuar', t: 'devolver', dica: 'Desiste da pausa: o plano segue de onde está' } : { texto: 'Pausar', t: 'pausar', dica: 'Leva você a um lugar seguro e pausa o plano' };
    return { segundo,
      quem: e.assumido ? 'Você, no lugar do agente' : ag ? 'Seu agente de IA' : p ? p.pausar ? 'Indo pausar' : (pausado ? 'Você, em pausa' : p.breve ? 'Seu pedido' : 'Sua rotina') : 'Você', temBotao: !!p || e.assumido || ag,
      texto: e.assumido ? 'Devolver ao agente' : pausado ? 'Retomar' : ag ? 'Assumir' : 'Parar', classe: 'fino ' + (e.assumido || pausado ? 'eco' : ag ? 'forte' : ''), dica: e.assumido ? 'O agente volta a jogar' : pausado ? 'O plano segue de onde parou' : ag ? 'O agente para e espera você devolver' : 'Encerra o plano agora, onde você está',
    };
  }
  /** Como se joga: aparece uma vez em cada aparelho e volta pelo Perfil. */
  function ensinar() {
    const s = $('#ensino'), v = J.semMouse.matches ? 'Toque' : 'Clique', l = (icone, onde, faz) => el('li', {}, img(icone), el('span', {}, `${v} ${onde}`), el('strong', {}, faz));
    s.replaceChildren(el('h2', { id: 'ensino-titulo' }, 'Como jogar'), el('ul', {}, l('ui_mapa', 'no chão', 'para andar'), l('espada_ferro', 'num bicho', 'para atacar'), l('machado_ferro', 'em árvore, pedra ou erva', 'para coletar')),
      el('button', { class: 'forte', onclick: ev => { soltar(ev); s.hidden = true; localStorage.setItem('vale.ensino', 'visto'); } }, 'Entendi'));
    s.hidden = false;
  }
  const emBossLuta = () => !!(ev.chefeAtivoId?.() || J.covilEmLuta?.());
  J.telaPequena = pequena;
  /** O que comer agora: poção se houver veneno; senão, o que cura mais perto do que falta, como o personagem faz sozinho. */
  function comida() {
    const e = J.eu, falta = e.vidaMax - e.vida, sobra = k => Math.abs(J.mundo.itens[k].cura - falta), l = Object.keys(e.mochila).filter(k => J.mundo.itens[k].cura).sort((a, b) => sobra(a) - sobra(b));
    return (e.veneno && l.find(k => J.mundo.itens[k].antidoto)) || l[0];
  }
  function comer() {
    const e = J.eu; if (!e || !J.mundo) return; const k = comida();
    if (!k) J.avisar('Sem comida na mochila. O cofre, a fogueira e Iara, na vila, resolvem isso.', 'ruim'); else if (e.vida >= e.vidaMax && !e.veneno) J.avisar('Sua vida já está cheia.'); else { J.ultimoConsumo = { item: k, em: performance.now() }; J.enviar({ t: 'comer', item: k }); }
  }
  $('#f-comer').addEventListener('click', ev => { soltar(ev); comer(); });
  let comidaVista = '';
  function botaoDeComer(e) {
    const b = $('#f-comer'), k = comida(), n = k ? (e.mochila[k] ?? 0) : 0, al = !!(k && e.veneno && J.mundo.itens[k].antidoto);
    const v = k ? `${k}|${n}|${al ? 1 : 0}` : '';
    b.hidden = !k; b.classList.toggle('chama', !!k && (e.vida < e.vidaMax / 2 || e.veneno));
    if (v === comidaVista) return; comidaVista = v; if (!k) return;
    b.replaceChildren(img(k), el('kbd', { ariaHidden: 'true' }, 'Q'), el('span', { class: 'qtd', ariaHidden: 'true' }, `×${n}`), ...(al ? [el('span', { class: 'alerta-ven', ariaHidden: 'true' }, '!')] : []));
    b.title = `Comer ${nome(k)} (Q): cura ${J.mundo.itens[k].cura}. Você tem ${n}`;
    b.setAttribute('aria-label', `Comer ${nome(k)}, cura ${J.mundo.itens[k].cura}, ${n} na mochila`);
  }
  const trocarControle = () => { const e = J.eu; J.enviar({ t: e.assumido || e.plano?.situacao === 'pausado' ? 'devolver' : agenteNoComando(e) ? 'assumir' : 'parar' }); };
  $('#c-botao').addEventListener('click', trocarControle);
  const segundoControle = () => { const q = controle(J.eu).segundo; if (q) J.enviar({ t: q.t }); };
  $('#c-segundo').addEventListener('click', ev => { soltar(ev); segundoControle(); });
  $('#c-quem-btn')?.addEventListener('click', ev => {
    soltar(ev); const cm = $('#comando'), exp = cm.classList.toggle('expandido');
    ev.currentTarget.setAttribute('aria-expanded', String(exp));
  });

  let noGrupo = false;
  $('#canal').addEventListener('click', () => { noGrupo = !noGrupo; pintarCanal(); $('#fala').focus(); });
  function pintarCanal() { const b = $('#canal'); b.textContent = noGrupo ? 'Grupo' : 'Vale'; b.className = 'fino' + (noGrupo ? ' grupo' : ''); $('#fala').placeholder = noGrupo ? 'Enter para falar com o grupo' : 'Enter para falar com o vale'; }
  /** Quadro lateral, aviso de convite e canal do chat. */
  function grupoMudou() {
    const { membros, lider, convites } = J.grupo, outros = membros.filter(m => m.i !== J.id), q = $('#equipe'); q.hidden = !outros.length;
    q.replaceChildren(
      el('div', { class: 'eq-topo' }, el('strong', {}, `Grupo (${membros.length})`), el('span', {}, lider === J.id ? 'Líder: você' : '')),
      ...outros.map(m => {
        const estado = m.v === undefined ? 'fora do vale' : m.v <= 0 ? 'caiu' : J.mundo && Math.max(Math.abs(m.x - (J.ent.get(J.id)?.x ?? m.x)), Math.abs(m.y - (J.ent.get(J.id)?.y ?? m.y))) > 20 ? 'longe' : `${m.v}/${m.m}`;
        return el('div', { class: 'eq-membro' + (m.v === undefined ? ' ausente' : '') },
          el('div', { class: 'linha' }, el('strong', { class: 'q-' + m.c }, m.nome + ({ a: ' · IA', r: ' · rotina' }[m.c] ?? '')), el('span', { class: 'eq-hp fraco' }, estado)),
          el('div', { class: 'barra vida', role: 'img', ariaLabel: `Vida ${m.v ?? 0} de ${m.m ?? 0}` }, el('i', { style: `width:${m.m ? (100 * Math.max(0, m.v)) / m.m : 0}%;background:${m.v > 0 ? '#7cc46a' : 'var(--vida)'}` })));
      }),
    );
    $('#canal').hidden = !membros.length; if (!membros.length && noGrupo) { noGrupo = false; pintarCanal(); }
    selo('grupo', convites.length, convites.length === 1 ? '1 convite' : `${convites.length} convites`);
    if (aberto === 'grupo') desenhar();
  }

  // Quem está por perto muda sem que nada do próprio personagem mude.
  setInterval(() => { if (!document.hidden && aberto === 'grupo') desenhar(); }, 1000);
  setInterval(() => { if (!document.hidden && J.id && aberto === 'mercado') J.enviar({ t: 'mercado' }); }, 5000); // as ofertas dos outros mudam sozinhas

  // ----- NPCs -----
  const encarregado = id => J.mundo.estruturas.find(s => s.tipo === 'encarregado' && s.quadro === id);
  /** Quem atende numa estrutura: a própria pessoa ou quem fica ao lado do serviço. */
  const atendente = s => (s.papel ? s : s.tipo === 'quadro' ? encarregado(s.quadro ?? 'vila') : J.mundo.estruturas.find(n => n.tipo === 'npc' && n.servico === s.tipo)) ?? null;
  const pertoDe = s => { const e = J.ent.get(J.id); return !!e && Math.max(Math.abs(e.x - s.x), Math.abs(e.y - s.y)) <= J.mundo.alcanceConversa; };
  function conversar(s) { abrir({ cofre: 'mochila', mercadora: 'mercado', mercado: 'mercado', quadro: 'contratos' }[s.servico] ?? 'oficio', s.servico === 'mercadora' ? 'iara' : s.quadro, s); }
  const rostoDoNpc = s => el('div', { class: 'rosto-peq' }, s.aparencia ? busto(s.aparencia, '', 18) : el('img', { class: 'ic', src: ESTRUTURA[s.tipo].toDataURL(), alt: '' }));
  const saudacao = s => el('div', { class: 'encarregado' }, rostoDoNpc(s), el('div', {}, el('p', { class: 'fraco' }, s.papel), el('p', { class: 'pedido' }, `“${s.saudacao}”`)));
  /** O sinal sobre a cabeça de quem cuida de um quadro: '?' há o que entregar, '!' há missão nova. */
  const sinalDe = s => (s.tipo !== 'encarregado' || !J.eu ? '' : prontosEm(s.quadro) ? '?' : podeComecar(s.quadro) ? '!' : '');
  setInterval(() => { if (!document.hidden && aberto === 'contratos') desenhar(); }, 500); // aceitar missão depende de onde se está

  function marcar() { for (const id in botoes) botoes[id].setAttribute('aria-pressed', id === aberto && !falando && !(aberto === 'perfil' && quem)); }
  const pedirPerfil = () => J.enviar({ t: 'perfil', nome: quem ?? J.nome });
  setInterval(() => { if (!document.hidden && J.id && aberto === 'perfil') pedirPerfil(); }, 3000);
  function verPerfil(nome) { quem = nome === J.nome ? null : nome; if (perfil?.nome !== (quem ?? J.nome)) perfil = null; abrir('perfil'); }
  // ----- andamento do plano -----
  const tempo = s => (s < 90 ? `${s} s` : s < 5400 ? `${Math.round(s / 60)} min` : `${num(s / 3600)} h`);
  const ATIVIDADE = { andando: 'Andando', coletando: 'Coletando', lutando: 'Lutando', fabricando: 'Fabricando', descansando: 'Descansando', guardando: 'Esvaziando a mochila', reabastecendo: 'Buscando comida', esperando: 'Esperando', recuando: 'Recuando', caido: 'Caído', pausado: 'Em pausa' };
  /** Chega a cada 2 s: troca só o texto, sem refazer o painel, para não atrapalhar quem está no formulário. */
  function andou() {
    const g = J.progresso, parado = g?.situacao === 'pausado';
    const v = g?.passo?.previsao, l = $('#c-progresso'); l.title = g?.falta_passo ? `Falta neste passo: ${g.falta_passo}` : '';
    l.textContent = !g || parado ? '' : `${ATIVIDADE[g.atividade] ?? g.atividade}${v?.segundos != null ? ` · ${v.piso ? 'mais de' : 'cerca de'} ${tempo(v.segundos)}` : ''}`;
    const c = $('#andamento'); if (!c) return; const aberta = c.querySelector('details')?.open; c.replaceChildren(...conteudoDoAndamento()); const d = c.querySelector('details'); if (d && aberta) d.open = true;
  }
  function conteudoDoAndamento() {
    const g = J.progresso; if (!g) return [];
    const r = g.ganho.real, v = g.ganho.previsto_ate_agora, linhas = [...new Set([...Object.keys(v.xp), ...Object.keys(r.xp)])].map(k => [`Experiência em ${J.mundo.pericias[k]}`, v.xp[k] ?? 0, r.xp[k] ?? 0]);
    linhas.push(...[...new Set([...Object.keys(v.itens), ...Object.keys(r.itens)])].map(k => [nome(k), v.itens[k] ?? 0, r.itens[k] ?? 0])); if (v.ouro || r.ouro) linhas.push(['Ouro', v.ouro, r.ouro]);
    return [
      el('div', { class: 'linha' }, el('strong', {}, ATIVIDADE[g.atividade] ?? g.atividade), el('span', { class: 'fraco' }, g.voltas === 1 ? '' : `volta ${g.volta}${g.voltas ? ` de ${g.voltas}` : ''}`)),
      el('p', {}, `${g.passos_concluidos} de ${g.passos_total} ${g.passos_total === 1 ? 'passo concluído' : 'passos concluídos'}${g.passo?.quantidade ? `; no atual, ${num(g.passo.feito)} de ${num(g.passo.quantidade)}` : ''}. ${tempo(g.ativo_segundos)} de trabalho.`),
      g.situacao === 'pausado' ? el('p', { class: 'fraco' }, 'Em pausa: o tempo não conta.') : el('p', {}, `Falta neste passo: ${g.falta_passo ?? 'fechando a volta'}. No plano: ${g.falta_plano}.`),
      linhas.length ? el('table', {}, el('thead', {}, el('tr', {}, el('th', {}, 'Até agora'), el('th', {}, 'previsto'), el('th', {}, 'real'))), el('tbody', {}, linhas.slice(0, 10).map(([k, a, b]) => el('tr', {}, el('td', {}, k), el('td', {}, num(a)), el('td', {}, num(b)))))) : null,
      g.ganho.consumido && el('p', { class: 'fraco' }, `Comida usada: ${Object.entries(g.ganho.consumido).map(([k, n]) => `${num(n)}× ${nome(k)}`).join(', ')}.`),
      el('details', {}, el('summary', { class: 'fraco' }, 'Como a previsão é feita'), g.ganho.premissas.map(t => el('p', { class: 'fraco' }, t))),
    ].filter(Boolean);
  }

  // ----- rota sugerida -----
  let pedidoDaRota = '', rotaEm = 0, rotaDepois = 0;
  /** Pede a rota de novo só quando algo que a muda mudou, e no máximo a cada 3 s. */
  function pedirRota() {
    if (document.hidden || aberto !== 'contratos' || quadro || abaMissoes !== 'andamento' || !J.eu) return;
    const k = JSON.stringify([J.eu.contratos.map(c => [c.id, c.aceito, c.feito, c.entregue]), J.eu.quadros]), resta = 3000 - (performance.now() - rotaEm); if (k === pedidoDaRota && J.rota) return;
    if (resta > 0) { clearTimeout(rotaDepois); rotaDepois = setTimeout(pedirRota, resta); return; }
    pedidoDaRota = k; rotaEm = performance.now(); J.enviar({ t: 'rota' });
  }
  function rotaChegou() { if (aberto === 'contratos') desenhar(); }
  function cartaoDaRota() {
    const j = J.rota; if (!j) return null;
    const quem = id => { const o = j.objetivos.find(q => q.id === id); return o ? (o.tipo === 'missao' ? `“${o.nome}”` : `contrato em ${o.lugar} (${o.nome.replace(/^./, c => c.toLowerCase())})`) : id; };
    const mostra = r => [r.compartilhados.map(c => el('p', {}, `${c.abates}× ${J.mundo.criaturas[c.alvo].nome} de uma vez, em vez de ${c.sem_juntar}: conta para ${c.conta_para.map(q => quem(q.id)).join(', ')}.`)), el('ol', { class: 'passos-rota' }, r.textos.map(t => el('li', {}, t))),
      el('p', { class: 'fraco' }, `Cerca de ${tempo(r.minutos * 60)} de trabalho, sem contar viagem e descanso.`), r.avisos.map(t => el('p', { class: 'fraco' }, t)), r.paradas.map(q => el('p', { class: 'fraco' }, `Fica de fora: ${quem(q.id)}. ${q.motivo}`))];
    if (!j.rota.passos.length && !j.aceitar.length && !j.rota.paradas.length) return null;
    return [
      j.rota.passos.length || j.rota.paradas.length ? el('div', { class: 'cartao' }, el('h3', {}, 'Rota sugerida'), mostra(j.rota), j.rota.passos.length > 0 && el('div', { class: 'acoes' }, el('button', { class: 'eco', title: 'O plano em andamento volta depois', onclick: () => plano(j.rota.passos, { nome: 'Rota dos objetivos' }) }, 'Fazer a rota'))) : null,
      j.aceitar.length ? el('div', { class: 'cartao' }, el('h3', {}, 'Combina com o que você faz'), el('p', { class: 'fraco' }, 'Nada foi aceito: a escolha é sua.'), [...new Set(j.aceitar.map(a => a.porque))].flatMap(motivo => [el('p', {}, motivo), ...j.aceitar.filter(a => a.porque === motivo).map(a => el('div', { class: 'linha' }, el('span', {}, quem(a.id).replace(/^./, c => c.toUpperCase())), a.tipo === 'contrato' ? el('button', { class: 'fino', onclick: () => J.enviar({ t: 'contrato', op: 'aceitar', id: a.contrato }) }, 'Aceitar') : el('button', { class: 'fino', onclick: () => verQuadro(a.quadro) }, 'Ver')))])) : null,
    ];
  }

  // ----- Eventos -----
  const ev = criarEventos(J, { el, img, num, nome, abas: (...a) => abas(...a), selecao: (...a) => selecao(...a), confirma, plano, nivelEm: nv, verPerfil, aberto: () => aberto === 'eventos', desenhar, selo: (t, motivo) => botoes.eventos && selo('eventos', t, motivo) });
  const agenda = criarAgenda(J, { el, ev, confirma, nivelEm: nv, abrir: id => abrir(id), pequena: () => pequena.matches, aoAbrir: () => { J.fecharSom?.(); fecharMais(); } });
  /** O botão só entra no menu se o servidor tem eventos; conquistas vai antes do Eco para manter simetria 5 + Eco + 5 no desktop. */
  function ligarEventos() {
    if (botoes.eventos) return;
    const m = ['eventos', 'Eventos', 'v'];
    MENU.splice(MENU.findIndex(q => q[0] === 'mapa'), 0, m);
    botaoDoMenu(m, botoes.mapa);
    const ic = MENU.findIndex(q => q[0] === 'conquistas'), ie = MENU.findIndex(q => q[0] === 'eco');
    if (ic >= 0 && ie >= 0 && ic > ie) {
      const [mc] = MENU.splice(ic, 1);
      MENU.splice(ie, 0, mc);
      menuEl.insertBefore(botoes.conquistas, botoes.eco);
    }
    document.body.classList.add('com-eventos');
    ligarLetras(comLetras);
    atualizarMeiaMenu();
  }

  function perfilChegou(m) { if (aberto === 'perfil' && m.nome === (quem ?? J.nome)) { perfil = m; desenhar(); } }
  function abrir(id, aba, npc = null) { if (!id) return; if (aberto === 'eco' && id !== 'eco') J.chaveNova = ''; if ($('#painel').hidden || aberto !== id) J.som?.ui('abrir'); if (pequena.matches && conversaAberta) { conversaAberta = rapida = false; pintarConversa(); } aberto = id; falando = npc; for (const f of Object.values(filtros)) f.q = ''; $('#painel').classList.toggle('do-eco', id === 'eco'); if (id === 'perfil') { pedirPerfil(); if (!quem) J.carregarAcesso?.(); } if (id === 'eventos') ev.aoAbrir(); if (id === 'pericias' && rk.aba === 'ranking') buscarRanking(); sel = null; assinatura = ''; if (id === 'conquistas') cq.abriu(); if (id === 'mercado' || id === 'eco') J.enviar({ t: 'mercado' }); if (id === 'contratos') quadro = aba ?? null; if (id === 'mercado') { mk.aba = aba ?? 'itens'; mk.item = null; } $('#painel').hidden = false; $('#ajuda').href = `/wiki#/${WIKI[id] ?? ''}`; $('#painel').classList.toggle('largo', id === 'mapa'); marcar(); corpo.scrollTop = 0; desenhar(true);
    if (!$('#painel').contains(document.activeElement)) abridor = document.activeElement; if (porTeclado) $('#painel-titulo').focus({ preventScroll: true }); }
  function fechar() {
    if (aberto === 'eco') J.chaveNova = '';
    if (!$('#painel').hidden) J.som?.ui('clique');
    const dentro = $('#painel').contains(document.activeElement); aberto = falando = null; if (dentro) document.activeElement.blur(); $('#painel').hidden = true; marcar();
    if (dentro && porTeclado && abridor !== document.body && abridor?.isConnected) abridor.focus(); abridor = null;
  }
  /** Esc num campo: no painel volta ao título, e um segundo Esc fecha. */
  function sairDoCampo() { if (porTeclado && $('#painel').contains(document.activeElement)) $('#painel-titulo').focus(); else document.activeElement.blur(); }
  const alternar = id => (aberto === id && !falando && !(id === 'perfil' && quem) ? fechar() : id === 'perfil' ? verPerfil(null) : abrir(id));

  const horasMin = min => [Math.floor(min / 60) && `${Math.floor(min / 60)} h`, (min % 60 || !min) && `${min % 60} min`].filter(Boolean).join(' ');
  /** As horas cheias do dia. Num servidor sem fôlego a linha não aparece. */
  function folego(f) {
    const c = $('#f-folego'); c.hidden = !f; if (!f) return;
    const cheio = f.rendimento === 100, texto = cheio ? `Horas cheias: ${horasMin(f.resta_minutos)}` : f.resta_minutos ? `Rende ${f.rendimento}% por ${horasMin(f.resta_minutos)}` : `Rende ${f.rendimento}% até as 3 h`;
    const meta = f.vitorias_cheias > 0 ? `${f.vitorias_cheias} ${f.vitorias_cheias === 1 ? 'vitória cheia' : 'vitórias cheias'}` : '';
    const n = f.vitorias_cheias, restam = `${n === 1 ? 'Resta 1 vitória cheia' : `Restam ${n} vitórias cheias`} hoje, em chefes e eventos`;
    const b = c.querySelector('.barra.folego'); c.classList.toggle('menor', !cheio); c.classList.toggle('cheio', cheio && !f.descanso_minutos);
    $('#f-folego-txt').textContent = texto;
    $('#f-folego-meta').textContent = meta;
    b.firstElementChild.style.width = (f.faixa_minutos ? (100 * f.resta_minutos) / f.faixa_minutos : 0) + '%';
    b.setAttribute('aria-label', `${texto} · ${restam}`);
    c.title = `Caçar, coletar e fabricar gastam o fôlego do dia; andar, conversar e negociar não.${f.descanso_minutos ? ` Descansado: 50% a mais de experiência por ${horasMin(f.descanso_minutos)}.` : ''} Renova às 3 h de Brasília, em ${horasMin(f.renova_minutos)}. ${restam}.`;
  }

  let xpAnterior = null, ultimoGanho = null, periciaAtiva = 'combate', lugarSig = '', alvoSig = '', agirSig = '', chipsSig = '';
  const ABREV_SLOT = { arma: 'Esp.', armadura: 'Cota', machado: 'Mac.', picareta: 'Pic.', vara: 'Vara', foice: 'Foice' };
  const SVG_NS = 'http://www.w3.org/2000/svg';
  const RETS_CICLO = {
    dia: [
      [4, 4, 4, 4, '#ffd27a'], [3, 5, 6, 2, '#ffd27a'], [5, 3, 2, 6, '#ffd27a'],
      [5, 0, 2, 2, '#ffd27a'], [5, 10, 2, 2, '#ffd27a'], [0, 5, 2, 2, '#ffd27a'], [10, 5, 2, 2, '#ffd27a'],
      [2, 2, 1, 1, '#ffeec2'], [9, 2, 1, 1, '#ffeec2'], [2, 9, 1, 1, '#ffeec2'], [9, 9, 1, 1, '#ffeec2'],
    ],
    noite: [
      [4, 2, 4, 2, '#9cc9ff'], [3, 4, 3, 4, '#9cc9ff'], [4, 8, 4, 2, '#9cc9ff'], [8, 3, 1, 1, '#fff6e0'],
    ],
  };
  function criarIconeCiclo(noite) {
    const svg = document.createElementNS(SVG_NS, 'svg');
    svg.setAttribute('class', 'lg-ico');
    svg.setAttribute('viewBox', '0 0 12 12');
    svg.setAttribute('shape-rendering', 'crispEdges');
    svg.setAttribute('aria-hidden', 'true');
    for (const [x, y, w, h, fill] of noite ? RETS_CICLO.noite : RETS_CICLO.dia) {
      const r = document.createElementNS(SVG_NS, 'rect');
      r.setAttribute('x', String(x));
      r.setAttribute('y', String(y));
      r.setAttribute('width', String(w));
      r.setAttribute('height', String(h));
      r.setAttribute('fill', fill);
      svg.append(r);
    }
    return svg;
  }
  function atualizarBarraXp(e, euEnt) {
    const z = euEnt?.z, pAcao = z && J.mundo.pericias[z] ? z : null;
    if (pAcao) periciaAtiva = pAcao;
    else if (ultimoGanho && performance.now() < ultimoGanho.ate) periciaAtiva = ultimoGanho.pericia;
    else periciaAtiva = 'combate';
    const p = periciaAtiva, n = nv(p), max = n >= J.mundo.niveis.length - 1, de = J.mundo.niveis[n - 1], ate = J.mundo.niveis[n];
    const pct = !max && ate > de ? Math.min(100, Math.floor((100 * (e.xp[p] - de)) / (ate - de))) : 100;
    const bx = document.querySelector('#ficha .barra.xp');
    bx.firstElementChild.style.width = pct + '%';
    bx.setAttribute('aria-label', !max && ate > de ? `${J.mundo.pericias[p]}: ${pct}% para o nível ${n + 1}` : `${J.mundo.pericias[p]}: nível máximo`);
    const bonus = ultimoGanho && ultimoGanho.pericia === p && performance.now() < ultimoGanho.ate ? ` · +${num(ultimoGanho.delta)} XP` : '';
    const fx = $('#f-xp');
    fx.textContent = !max && ate > de ? `${J.mundo.pericias[p]} ${pct}%${bonus}` : `${J.mundo.pericias[p]} máx.`;
    fx.classList.toggle('pulso', !!bonus);
    const sec = p === 'combate' ? Object.keys(e.xp).filter(k => k !== 'combate').sort((a, b) => e.xp[b] - e.xp[a])[0] : 'combate';
    $('#f-xp-sec').textContent = sec ? `${J.mundo.pericias[sec]} ${nv(sec)}` : '';
  }
  function atualizarEstadoChips(e) {
    const eq = Object.entries(e.equipado ?? {}).filter(([, k]) => !!k);
    const gastos = eq.filter(([, k]) => (e.desgaste[k] ?? 0) >= 60).sort((a, b) => (e.desgaste[b[1]] ?? 0) - (e.desgaste[a[1]] ?? 0));
    const chips = [];
    if (e.veneno) chips.push(['perigo', 'Veneno']);
    if (e.fuga) chips.push(['aviso', 'Recuando']); else if (e.guarda) chips.push(['eco', 'Em guarda']);
    if (e.folego?.descanso_minutos > 0) chips.push(['eco', 'Descanso +50%']);
    if (e.chao?.length > 0) chips.push(['aviso', `${e.chao.length} no chão`]);
    if (gastos.length) {
      const [sl, k] = gastos[0], resta = Math.max(0, Math.floor(100 - (e.desgaste[k] ?? 0)));
      chips.push([resta <= 10 ? 'perigo' : 'aviso', `⚠ ${ABREV_SLOT[sl] ?? sl} ${resta}%`, 'so-chip-mobile']);
    }
    const visSlots = eq.filter(([sl]) => ['arma', 'armadura', 'machado', 'picareta'].includes(sl)).slice(0, 4);
    const sig = JSON.stringify([chips, visSlots.map(([sl, k]) => [sl, k, Math.floor(e.desgaste[k] ?? 0)])]);
    if (sig === chipsSig) return; chipsSig = sig;
    $('#f-chips').replaceChildren(...chips.map(([cl, tx, extra]) => el('span', { class: `chip ${cl}` + (extra ? ' ' + extra : '') }, tx)));
    $('#f-desgaste').replaceChildren(...visSlots.map(([sl, k]) => {
      const dg = Math.floor(e.desgaste[k] ?? 0), resta = Math.max(0, 100 - dg);
      return el('div', { class: 'eq-mini' + (dg >= 90 ? ' crit' : dg >= 60 ? ' gasto' : ''), title: `${nome(k)}: ${resta}% restante` },
        img(k), el('div', { class: 'uso-mini' }, el('i', { style: `width:${resta}%` })));
    }));
    $('#f-estado').hidden = !chips.length && !visSlots.length;
  }

  function atualizar() {
    const e = J.eu; if (!e || !J.mundo) return;
    if (xpAnterior) {
      for (const [k, v] of Object.entries(e.xp)) {
        const d = v - (xpAnterior[k] ?? v);
        if (d > 0) { ultimoGanho = { pericia: k, delta: d, ate: performance.now() + 3500 }; break; }
      }
    }
    xpAnterior = { ...e.xp };
    const bv = document.querySelector('#ficha .barra.vida'), n = nv('combate');
    bv.firstElementChild.style.width = (100 * e.vida) / e.vidaMax + '%'; $('#f-pv').textContent = `${e.vida} / ${e.vidaMax}`; bv.setAttribute('aria-label', `Vida ${e.vida} de ${e.vidaMax}`);
    $('#f-nivel').textContent = `Nv. ${n}`; $('#f-nivel').title = `Nível de combate ${n}`; $('#f-rosto').setAttribute('aria-label', `Abrir perfil. Nível de combate ${n}`);
    $('#f-ouro').lastElementChild.textContent = num(e.ouro); $('#f-ouro').title = `${num(e.ouro)} de ouro`;
    $('#f-atq').replaceChildren('ATQ ', el('b', {}, num(e.ataque)));
    $('#f-def').replaceChildren('DEF ', el('b', {}, num(e.defesa)));
    const total = Object.values(e.mochila).reduce((a, b) => a + b, 0), quase = total >= Math.ceil(e.espacos * 0.8), cheia = total >= e.espacos;
    const fBolsa = $('#f-bolsa'); fBolsa.textContent = `Bolsa ${total}/${e.espacos}`; fBolsa.classList.toggle('quase', quase && !cheia); fBolsa.classList.toggle('cheia', cheia);
    atualizarBarraXp(e, J.ent.get(J.id));
    atualizarEstadoChips(e);
    const prontos = Object.keys(e.quadros).reduce((s, id) => s + prontosEm(id), 0); selo('contratos', prontos, prontos === 1 ? '1 pronto para entregar' : `${prontos} prontos para entregar`);
    const seloBolsa = e.chao.length ? String(e.chao.length) : cheia ? '!' : quase ? String(total) : 0;
    selo('mochila', seloBolsa, [cheia && 'cheia', quase && `${total}/${e.espacos}`, e.chao.length && `${e.chao.length} no chão`].filter(Boolean).join(', '));
    const r = e.aparencia + '|' + (e.equipado.armadura ?? ''); if (r !== rosto) { rosto = r; $('#f-rosto').replaceChildren(busto(e.aparencia, e.equipado.armadura)); if (aberto === 'perfil' && !quem) pedirPerfil(); }
    botoes.conquistas.hidden = !cq.ligadas(); selo('conquistas', ...cq.selo()); botaoDeComer(e); folego(e.folego); comando(e); ev.mudou(); atualizarMeiaMenu(); if (aberto) desenhar();
  }

  /** Atualização periódica (200 ms): lugar/ciclo dia-noite/coordenadas, Target Frame, Boss Bar e botão contextual Agir. */
  function pintarHud(euEnt, t, lugarOverride = null) {
    if (!J.mundo || !J.eu) return;
    atualizarBarraXp(J.eu, euEnt);
    ev.cartao();
    // Pílula unificada #f-lugar
    const fl = $('#f-lugar');
    if (euEnt) {
      const l = lugarOverride ?? J.lugarDe(euEnt.x, euEnt.y), seguro = !lugarOverride && !!l && (l.id === 'vila' || l.vilarejo);
      const fase = ((Date.now() + (J.relogio || 0)) / 1_200_000) % 1, noite = Math.max(0, Math.cos(fase * Math.PI * 2)) ** 1.4 >= 0.25;
      const nomeL = l?.nome ?? 'Campo aberto', faixaL = lugarOverride ? 'Masmorra' : seguro ? 'Seguro' : l?.nivel ? `Nv. ${l.nivel}` : 'Aberto';
      const sig = `${nomeL}|${faixaL}|${noite ? 1 : 0}|${euEnt.x},${euEnt.y}`;
      if (sig !== lugarSig) {
        lugarSig = sig;
        fl.classList.toggle('seguro', seguro);
        fl.replaceChildren(
          el('div', { class: 'lg-linha1' }, criarIconeCiclo(noite), el('span', {}, nomeL)),
          el('div', { class: 'lg-linha2' },
            el('span', { class: seguro ? 'lg-seg' : '' }, faixaL),
            el('span', { class: 'so-desktop' }, `(${euEnt.x}, ${euEnt.y}) · ${noite ? 'Noite' : 'Dia'}`)));
      }
    } else if (lugarSig) { lugarSig = ''; fl.replaceChildren(); }
    // Target Frame (#alvo): nunca duplica o chefe já exibido na Boss Bar
    const alvoEl = $('#alvo'), a = J.alvoAtual?.(t), chefeId = ev.chefeAtivoId?.() || J.covilChefeId?.();
    jornada.pintar(emBossLuta()); jornada.rumar(euEnt);
    alvoEl.classList.toggle('compacto', !!(chefeId && a && a.i !== chefeId));
    if (!a || a.i === chefeId || (a.k !== 'c' && a.k !== 'r')) {
      alvoEl.hidden = true; alvoSig = '';
    } else if (a.k === 'c') {
      const c = J.mundo.criaturas[a.t], dif = c.nivel - nv('combate');
      const clNv = dif <= -3 ? 'facil' : dif <= 2 ? 'ok' : 'duro';
      const sig = `c|${a.i}|${a.v}|${a.m}|${clNv}`;
      alvoEl.hidden = false;
      if (sig !== alvoSig) {
        alvoSig = sig;
        const chips = [[c.agressivo ? 'perigo' : 'eco', c.agressivo ? 'Agressivo' : 'Pacífico']];
        if (c.pancada) chips.push(['perigo', 'Área']);
        if (c.veneno) chips.push(['perigo', 'Veneno']);
        if (c.alcance) chips.push(['aviso', 'Distância']);
        if (c.bando) chips.push(['aviso', 'Bando']);
        alvoEl.replaceChildren(
          el('div', { class: 'alvo-cab' }, el('strong', {}, c.nome), el('span', { class: 'alvo-nv ' + clNv }, `Nv. ${c.nivel}`)),
          el('div', { class: 'barra vida', role: 'img', ariaLabel: `${c.nome}: ${Math.max(0, a.v)} de ${a.m}` },
            el('i', { style: `width:${a.m ? 100 * Math.max(0, a.v) / a.m : 0}%;background:#e0506a` }),
            el('span', {}, `${Math.max(0, a.v)} / ${a.m}`)),
          el('div', { class: 'alvo-chips' }, chips.slice(0, 3).map(([cl, tx]) => el('span', { class: 'chip ' + cl }, tx))));
      }
    } else {
      const r = J.mundo.recursos[a.t], prog = J.eu.progresso, pct = prog ? Math.min(100, Math.max(0, Math.round(100 * (1 - (prog.resta - (t - J.eu.recebido)) / prog.dur)))) : 0;
      const sig = `r|${a.i}|${a.g}|${pct}`;
      alvoEl.hidden = false;
      if (sig !== alvoSig) {
        alvoSig = sig;
        alvoEl.replaceChildren(
          el('div', { class: 'alvo-cab' }, el('strong', {}, r.nome), el('span', { class: 'alvo-nv ' + (nv(r.pericia) >= r.nivel ? 'ok' : 'duro') }, `${J.mundo.pericias[r.pericia]} ${r.nivel}`)),
          el('div', { class: 'alvo-rec' }, img(r.item), el('span', {}, a.g ? (prog ? `Coletando (${pct}%)` : 'Disponível') : 'Esgotado')),
          ...(prog ? [el('div', { class: 'barra xp' }, el('i', { style: `width:${pct}%` }))] : []));
      }
    }
    // Botão contextual mobile Agir
    const btnAgir = $('#btn-agir');
    if (btnAgir) {
      const ac = J.acaoProxima?.();
      const sig = ac ? `${ac.verbo}|${ac.icone}|${ac.rotulo}` : 'nenhum';
      if (sig !== agirSig) {
        agirSig = sig;
        btnAgir.disabled = !ac;
        btnAgir.querySelector('img').src = iconeUrl(ac?.icone ?? 'espada_treino');
        btnAgir.querySelector('span').textContent = ac?.verbo ?? 'Agir';
        btnAgir.setAttribute('aria-label', ac?.rotulo ?? 'Nada perto para agir');
      }
    }
  }

  const tempoDe = min => (min < 60 ? `${min} min` : `${num(min / 60)} h`);
  const demora = (min, resto = 'de rotina') => min > 0 && el('p', { class: 'fraco', title: 'Para quem está no nível do pedido, sem contar a viagem' }, `Leva cerca de ${tempoDe(min)} ${resto}.`);
  const agenteNoComando = e => !e.assumido && (e.plano?.origem === 'agente' || (e.agenteVivo && !e.plano));
  function comando(e) {
    const p = e.plano, ag = agenteNoComando(e), botao = $('#c-botao');
    $('#comando').classList.toggle('eco', ag); const pausado = p?.situacao === 'pausado';
    jornada.pintar(emBossLuta());
    $('#comando').hidden = !p && !ag && !e.assumido && !e.fuga && !(e.guarda && !pequena.matches); // no celular, a etiqueta da ficha já diz; jogando à mão, não há o que mostrar
    botoes.eco.classList.toggle('ativo', ag || (!!p && !pausado && !e.assumido));
    const c = controle(e); $('#c-quem').textContent = c.quem; botao.hidden = !c.temBotao; botao.textContent = c.texto; botao.className = c.classe; botao.title = c.dica;
    const dois = $('#c-segundo'); dois.hidden = !c.segundo; if (c.segundo) { dois.textContent = c.segundo.texto; dois.title = c.segundo.dica; }
    $('#c-intencao').textContent = e.fuga ? (100 * e.vida < e.vidaMax * e.instintos.fugir_abaixo ? 'Vida baixa: recuando para a vila.' : 'Recuando para a vila.') : ag && e.pensamento ? `“${e.pensamento}”` : e.guarda ? 'Em guarda: seu Eco se cura e se defende até a próxima ordem.' : '';
    const chave = JSON.stringify(p && [p.indice, p.feito, p.volta, p.situacao, p.passos.length, p.passos[0]?.texto, p.depois]); if (chave === ultimoPlano) return; ultimoPlano = chave;
    const l = $('#c-passos'); l.replaceChildren(...(p ? p.passos.map((s, i) => el('li', { class: i < p.indice ? 'feito' : i === p.indice ? 'agora' : '' }, s.texto + (i === p.indice && s.q ? ` · ${p.feito}/${s.q}` : ''))) : []));
    if (p && p.repetir !== 1) l.append(el('li', {}, `Volta ${p.volta + 1}${p.repetir ? ` de ${p.repetir}` : ', sem fim'}`));
    if (p?.depois) l.append(el('li', {}, p.depois === 'agente' ? 'Depois, volta ao plano do agente' : 'Depois, volta à rotina'));
    const agora = l.querySelector('.agora'); if (agora) l.scrollTop = agora.offsetTop - l.offsetTop - 40;
  }

  // O painel é refeito inteiro a cada mudança. O foco volta ao controle equivalente: mesmo tipo e mesmo nome, sem contar os números.
  const focaveis = () => [...$('#painel').querySelectorAll('#painel-corpo :is(a, button, input, select), #painel-pe :is(a, button, input, select)')];
  const nomeDe = q => q.tagName + '|' + (q.dataset.confirma ?? (q.getAttribute('aria-label') || q.closest('label')?.firstChild.textContent || q.closest('label')?.textContent || q.placeholder || q.textContent)).replace(/[\d.]+/g, '#');
  function lembrarFoco() {
    const a = document.activeElement, l = focaveis(), i = l.indexOf(a); if (i < 0) return () => {};
    const n = nomeDe(a), k = l.slice(0, i).filter(q => nomeDe(q) === n).length;
    return () => {
      const novos = focaveis(), iguais = novos.filter(q => nomeDe(q) === n); (iguais[k] ?? iguais.at(-1) ?? novos[Math.min(i, novos.length - 1)])?.focus({ preventScroll: true });
      if (!$('#painel').contains(document.activeElement)) $('#painel-titulo').focus({ preventScroll: true }); // sumiu ou ficou desligado
    };
  }

  // Redesenha só quando os dados do painel mudam, e nunca enquanto se digita nele.
  function desenhar(forcar) {
    if (!aberto || !J.eu) return; const e = J.eu; pedirRota();
    const dados = { perfil: [quem, perfil, !quem && [e.xp, e.ouro, e.vida, J.mfa, J.acesso, J.acessoErro]], eco: abaEco === 'guia' ? [abaEco, jornada.dadosDoGuia(), controle(e)] : abaEco === 'rotina' && planos.aberto() ? [abaEco, planos.dados(), controle(e)] : [abaEco, !e.plano && J.sessao?.fins.at(-1), abaEco === 'rotina' && [e.conserto, e.contratos.filter(c => c.pronto).length], !!J.mercado, e.xp.oficio, e.grimorio, e.instintos, e.agente, e.agenteMercado, e.agenteTetoOuroHora, e.agenteGastoHora, J.chaveNova, J.temChave, J.apps, !!e.plano, e.agenteVivo, controle(e), forcar && Math.random()], mochila: [sel, sel && e.venda[sel.k], e.conserto, e.mochila, e.cofre, e.equipado, e.aparencia, e.espacos, Math.min(e.ouro, e.alforje ?? 0), ampliando(), e.chao.map(s => [s.i, s.n, restaNoChao(s)])], oficio: [e.mochila, e.cofre, e.xp, e.ouro, e.equipado], grupo: [J.grupo.lider, J.grupo.convites, J.grupo.membros.map(m => [m.i, m.l, m.c, J.lugarDe(m.x, m.y)?.nome]), perto().map(q => q.i)], contratos: [quadro, abaMissoes, e.contratos.map(contaDoContrato).map(c => [c.id, c.aceito, c.feito, c.pronto, c.entregue, c.disponivel]), e.quadros, !quadro && abaMissoes === 'andamento' ? [e.dicas, J.rota] : e.renova], mercado: [mk.aba, mk.item, mk.lado, mk.item && e.equipado, J.mercado && { ...J.mercado, minhas: J.mercado.minhas.map(o => [o.id, o.q, prazo(o.resta)]) }, e.mochila, e.cofre, e.ouro, forcar && Math.random()], pericias: rk.aba === 'sessao' ? [rk.aba, J.sessao] : rk.aba === 'ranking' ? [rk.lista, rk.modo, rk.dados, rk.falhou] : [e.xp, e.ataque, e.defesa], mapa: [], eventos: aberto === 'eventos' && ev.dados(), conquistas: cq.dados() }[aberto];
    const s = aberto + JSON.stringify([dados, falando?.id, aberto === 'contratos' && Object.keys(e.quadros).filter(id => pertoDe(encarregado(id))), falando && [e.conserto, e.ouro, e.espacos, ampliando()]]); if (s === assinatura) return;
    if (!forcar && $('#painel').contains(document.activeElement) && document.activeElement.matches('input:not([type=checkbox]), select')) return;
    assinatura = s; $('#painel h2').textContent = falando ? falando.nome : MENU.find(m => m[0] === aberto)?.[1] ?? 'O Trato'; const rolo = corpo.scrollTop; const partes = [falando && aberto !== 'contratos' && saudacao(falando), ...PAINEIS[aberto]()].flat(Infinity).filter(Boolean), rodape = partes.filter(p => p.classList?.contains('detalhe'));
    const devolver = lembrarFoco(); corpo.replaceChildren(...partes.filter(p => !rodape.includes(p))); pe.replaceChildren(...rodape); pe.hidden = !rodape.length; filtrar(); corpo.scrollTop = rolo; devolver();
    if (mostrarSel) { mostrarSel = false; corpo.querySelector('.vaga.sel')?.scrollIntoView({ block: 'nearest' }); }
  }
  const abas = (l, atual, f) => el('div', { class: 'abas' }, l.map(([id, r]) => el('button', { ariaPressed: String(id === atual), onclick: () => { if (id !== atual) J.som?.ui('clique'); f(id); } }, r)));

  const irAoEco = aba => { abaEco = aba; abrir('eco'); };
  const planos = criarPlanos(J, { soltarFoco: () => sairDoCampo(), img, num, nome, nivelEm: nv, selecao: (...a) => selecao(...a), abrirEco: () => irAoEco('rotina'), redesenhar: () => desenhar(true) });
  const jornada = criarJornada(J, { num, nome, medida: (...a) => medida(...a), soltar, plano, conferir: planos.conferir, comer, abrirAba: irAoEco, abrirGuia: () => { jornada.aoAbrirGuia(); irAoEco('guia'); } });
  const evolucao = criarEvolucao(J, { img, num, nome, tempo, confirma, abrirSessao: () => { rk.aba = 'sessao'; if (aberto === 'pericias') desenhar(true); else abrir('pericias'); } });
  const cq = criarConquistas(J, { el, abas, selecao: (...a) => selecao(...a), verPerfil, abrir, redesenhar: () => desenhar(true), aberto: () => aberto });
  const PAINEIS = {
    eco: () => [((c = controle(J.eu)) => c.temBotao && el('div', { class: 'cartao so-pequena' }, el('div', { class: 'linha' }, el('strong', {}, c.quem), el('div', { class: 'acoes junto' }, c.segundo && el('button', { class: 'fino', title: c.segundo.dica, onclick: segundoControle }, c.segundo.texto), el('button', { class: c.classe, title: c.dica, onclick: trocarControle }, c.texto)))))(), abas([['rotina', 'Planos'], ['guia', 'Guia'], ['instintos', 'Instintos'], ['agente', 'Agente de IA']], abaEco, id => { abaEco = id; if (id === 'guia') jornada.aoAbrirGuia(); desenhar(true); }), { rotina: () => (planos.aberto() ? planos.painel() : rotina()), guia: jornada.guia, agente, instintos }[abaEco]()],
    mochila, oficio, contratos, grupo, mercado, pericias, mapa, perfil: fichaDePerfil, placa, eventos: ev.painel, conquistas: () => cq.painel(),
  };

  /** A placa da praça: só abre clicando nela, não está no menu. */
  function placa() {
    return [el('p', {}, 'Letras gravadas fundo na pedra, gastas de tanto passarem a mão:'), el('ol', { class: 'trato' }, J.mundo.trato.map(r => el('li', {}, r))),
      el('p', { class: 'fraco' }, 'Embaixo, riscado à mão por outra pessoa: “Volta para ver.”')];
  }

  // ----- Perfil -----
  const TITULOS = [[40, 'Lenda em'], [30, 'Mestre em'], [20, 'Especialista em'], [10, 'Experiente em'], [5, 'Aprendiz de'], [0, '']];
  const data = t => new Date(t).toLocaleDateString('pt-BR', { day: 'numeric', month: 'long', year: 'numeric' });
  /** O personagem com o que veste em volta. `peca` desenha a vaga ocupada; a vazia mostra a silhueta do que falta. */
  function boneco(dono, { aparencia, equipado }, peca) {
    const vaga = ([s, r, molde]) => el('div', { class: 'peca' }, equipado[s] ? peca(equipado[s]) : el('div', { class: 'vaga falta', title: `Sem ${r.toLowerCase()}`, role: 'img', ariaLabel: `Sem ${r.toLowerCase()}` }, img(molde)), el('span', { class: 'fraco' }, r));
    return el('div', { class: 'boneco' }, el('div', {}, VESTE.slice(0, 3).map(vaga)), pintarRetrato(el('canvas', { class: 'retrato', role: 'img', ariaLabel: `Retrato de ${dono}` }), aparencia, equipado), el('div', {}, VESTE.slice(3).map(vaga)));
  }
  let mfaEm = 0, mfaDe = null;
  function verMfa() {
    mfaEm = performance.now();
    mfaDe = J.id;
    J.atualizarMfa?.();
  }
  function cartaoSeguranca() {
    if (mfaDe !== J.id || performance.now() - mfaEm > 15_000) verMfa();
    const s = J.mfa;
    if (!s) {
      return el('div', { class: 'cartao' },
        el('div', { class: 'linha' }, el('strong', {}, 'Segurança da conta'), el('span', { class: 'fraco' }, 'Verificando…')),
        el('p', { class: 'fraco' }, 'Autenticador, aparelhos conectados e atividade recente.'),
        el('div', { class: 'acoes' }, el('button', { class: 'fino', onclick: () => J.abrirSeguranca() }, 'Gerenciar segurança')));
    }
    const sess = s.sessoesAtivas ?? 0;
    const textoSessoes = sess > 0
      ? `${sess} aparelho${sess === 1 ? ' conectado' : 's conectados'}`
      : '';
    if (!s.disponivel && !s.ativo) {
      return el('div', { class: 'cartao' },
        el('div', { class: 'linha' }, el('strong', {}, 'Segurança da conta'), el('span', { class: 'mfa-status indisponivel' }, 'Indisponível')),
        el('p', { class: 'fraco' }, textoSessoes ? `${textoSessoes} · Autenticador indisponível neste servidor.` : 'Gerencie aparelhos conectados e acompanhe a atividade da conta.'),
        el('div', { class: 'acoes' }, el('button', { class: 'fino', onclick: () => J.abrirSeguranca('aparelhos') }, 'Gerenciar segurança')));
    }
    if (!s.ativo) {
      return el('div', { class: 'cartao' },
        el('div', { class: 'linha' }, el('strong', {}, 'Segurança da conta'), el('span', { class: 'mfa-status desativada' }, 'Desativada')),
        el('p', { class: 'fraco' }, textoSessoes ? `${textoSessoes} · Ative um autenticador para proteger a entrada e ações sensíveis.` : 'Proteja sua conta com um aplicativo autenticador na entrada e em ações sensíveis.'),
        el('div', { class: 'acoes' }, el('button', { class: 'fino', onclick: () => J.abrirSeguranca() }, 'Gerenciar segurança')));
    }
    const rest = s.codigosRestantes ?? 0;
    const disp = s.dispositivosAtivos ?? 0;
    const resumoDisp = [
      textoSessoes,
      disp > 0 ? `${disp} navegador${disp === 1 ? ' confiável' : 'es confiáveis'}` : '',
    ].filter(Boolean).join(' · ');
    const avisoCodigos = rest === 0
      ? 'Nenhum código de recuperação restante: gere novos para não perder o acesso.'
      : rest <= 2
        ? `Resta${rest === 1 ? '' : 'm'} ${rest} código${rest === 1 ? '' : 's'} de recuperação: gere novos para não perder o acesso.`
        : `Códigos de recuperação: ${rest} de 8${resumoDisp ? ` · ${resumoDisp}` : ''}.`;
    return el('div', { class: 'cartao' },
      el('div', { class: 'linha' }, el('strong', {}, 'Segurança da conta'), el('span', { class: 'mfa-status ativa' }, 'Ativa')),
      el('p', { class: rest <= 2 ? 'erro' : 'fraco' }, avisoCodigos),
      rest <= 2 && resumoDisp ? el('p', { class: 'fraco' }, `${resumoDisp}.`) : null,
      el('div', { class: 'acoes' }, el('button', { class: 'fino', onclick: () => J.abrirSeguranca() }, 'Gerenciar segurança')));
  }
  function fichaDePerfil() {
    const p = perfil, m = J.mundo, eu = !quem; if (!p) return [el('p', { class: 'fraco' }, 'Procurando…')];
    const e = J.eu, niveis = Object.entries(p.niveis), [melhor, topo] = niveis.reduce((a, b) => (b[1] > a[1] ? b : a)), t = TITULOS.find(q => topo >= q[0])[1];
    const CONTROLE = { h: 'No vale agora', r: 'Em rotina', a: 'Jogando por agente de IA', m: 'Morador do vale' }, membro = J.grupo.membros.some(q => q.i === p.id), lidero = !J.grupo.membros.length || (J.grupo.lider === J.id && J.grupo.membros.length < 5);
    const abates = Object.entries(p.historia.abates).sort((a, b) => b[1] - a[1]), num1 = (n, r) => el('div', {}, el('strong', {}, num(n)), el('span', { class: 'fraco' }, r));
    const frase = el('input', { value: p.frase, maxLength: 80, placeholder: 'Uma frase para quem visitar seu perfil', ariaLabel: 'Frase do perfil', onkeydown: ev => { if (ev.key === 'Enter') ev.target.blur(); }, onchange: ev => { p.frase = ev.target.value.trim(); J.enviar({ t: 'personalizar', frase: ev.target.value }); } });
    return [
      el('div', { class: 'perfil-topo' }, el('h3', {}, p.nome), p.patente !== null && el('p', { class: 'patente' }, m.patentes[p.patente].nome), p.titulo && (p.patente === null || p.titulo !== m.patentes[p.patente]?.nome) && el('p', { class: 'titulo' }, p.titulo), p.conquistas?.titulo && el('p', { class: 'titulo-cq' }, `“${p.conquistas.titulo}”`), el('p', { class: 'fraco' }, `${t ? `${t} ${m.pericias[melhor]}` : 'Começando no vale'} · soma ${niveis.reduce((s, q) => s + q[1], 0)}`), el('p', { class: 'q-' + p.controle }, CONTROLE[p.controle] ?? 'Fora do vale')),
      boneco(p.nome, p, k => el('div', { class: 'vaga', title: nome(k) }, img(k))),
      eu ? frase : p.frase && el('p', { class: 'frase' }, `“${p.frase}”`),
      el('div', { class: 'acoes' }, eu ? el('button', { class: 'forte', onclick: () => J.mudarVisual() }, 'Mudar visual') : p.controle && p.controle !== 'm' && !membro && lidero && el('button', { class: 'forte', onclick: () => J.enviar({ t: 'grupo', op: 'convidar', nome: p.nome }) }, 'Convidar para o grupo')),
      el('div', { class: 'numeros' }, num1(eu ? e.vidaMax : p.vidaMaxima, 'vida'), num1(eu ? e.ataque : p.ataque, 'ataque'), num1(eu ? e.defesa : p.defesa, 'defesa'), eu && num1(e.ouro, 'de ouro')),
      el('h3', {}, 'Perícias'), el('div', { class: 'niveis' }, niveis.map(([k, n]) => el('div', { class: 'linha' }, el('span', {}, m.pericias[k]), el('strong', {}, n)))),
      ...cq.noPerfil(p, eu),
      el('h3', {}, 'História'), el('div', { class: 'numeros' }, num1(abates.reduce((s, q) => s + q[1], 0), 'criaturas vencidas'), num1(p.historia.missoes, 'missões'), num1(p.historia.contratos, 'contratos'), num1(p.historia.coletados, 'itens reunidos'), num1(p.historia.mortes, 'quedas')),
      abates.length ? el('p', {}, `Mais enfrentou: ${abates.slice(0, 3).map(([k, n]) => `${m.criaturas[k]?.nome ?? k} (${num(n)})`).join(', ')}.`) : null,
      el('p', { class: 'fraco' }, `No vale desde ${data(p.criado)}.${p.historia.desde - p.criado > 86_400_000 ? ` Os números da história contam a partir de ${data(p.historia.desde)}.` : ''}`),
      ...(eu ? [el('h3', {}, 'Ajuda'), el('div', {}, el('button', { onclick: () => { fechar(); J.reensinar(); } }, 'Como jogar')), el('h3', {}, 'Conta'), el('label', { class: 'chave' }, el('input', { type: 'checkbox', checked: comLetras, onchange: ev => ligarLetras(ev.target.checked) }), 'Usar letras como atalho: WASD para andar e uma letra para cada painel'), cartaoSeguranca(), cartaoAcessoConta({ nome: J.nome, acesso: J.acesso, acessoErro: J.acessoErro, avisar: J.avisar, aoTrocarSenha: sem => J.trocarSenha(sem), aoAtualizar: () => J.carregarAcesso(true) }), el('div', {}, confirma('sair da conta', 'Sair da conta', () => J.sair())), el('div', {}, el('button', { class: 'fino', onclick: () => J.excluirConta() }, 'Excluir minha conta'))] : []),
    ];
  }

  // ----- Eco -----
  const selecao = (ops, valor, f) => el('select', { onchange: ev => f(ev.target.value) }, ops.map(([v, r, d]) => el('option', { value: v, selected: v === valor, disabled: !!d }, r)));
  const inteiro = (v, max) => Math.min(max, Math.max(1, Math.round(+v) || 1));
  function opcoesDaGuarda() {
    const q = rot.guarda, numero = (rotulo, k, max) => el('label', { class: 'campo' }, rotulo, el('input', { type: 'number', min: 0, max, value: q[k], onchange: ev => { ev.target.value = q[k] = Math.min(max, Math.max(0, Math.round(+ev.target.value) || 0)); } }));
    const tetoNivel = Math.max(40, (J.mundo?.niveis?.length ?? 41) - 1);
    return el('div', { class: 'guarda' }, numero('Níveis acima do meu', 'acima', tetoNivel), el('label', { class: 'campo' }, 'Só nesta região', selecao([['', 'Qualquer uma'], ...J.mundo.lugares.map(l => [l.id, l.nome]), ['campo_aberto', 'Campo aberto']], q.regiao, v => { q.regiao = v; })),
      numero('Buscar comida abaixo de', 'comida', 50), numero('Ouro para comprar pão', 'orcamento', 100_000), el('p', { class: 'fraco' }, 'Se atacarem acima do limite, o Eco recua para a vila. Sem comida e sem ouro reservado, ele volta e encerra a rotina.'));
  }
  function rotina() {
    const m = J.mundo, coleta = rot.tipo === 'coletar', oficina = rot.tipo === 'fabricar', mudar = () => desenhar(true);
    const porNivel = o => Object.entries(o).sort((a, b) => a[1].nivel - b[1].nivel), alvos = coleta ? porNivel(m.recursos).map(([k, r]) => [k, `${r.nome} (${m.pericias[r.pericia]} ${r.nivel})`, nv(r.pericia) < r.nivel])
      : oficina ? porNivel(m.receitas).map(([k, r]) => [k, `${nome(k)} (Ofício ${r.nivel})`, nv('oficio') < r.nivel]) : porNivel(m.criaturas).map(([k, c]) => [k, `${c.nome} (nível ${c.nivel})`]);
    if (!alvos.some(a => a[0] === rot.alvo && !a[2])) rot.alvo = (alvos.find(a => !a[2]) ?? alvos[0])[0]; // o liberado de menor nível
    const uso = coleta ? Object.entries(m.receitas).filter(([, r]) => m.recursos[rot.alvo].item in r.ingredientes && nv('oficio') >= r.nivel && Object.keys(r.ingredientes).length === 1) : [];
    const produto = coleta ? m.recursos[rot.alvo].item : oficina ? rot.alvo : null;
    const depois = [['depositar', 'Guardar no cofre'], ['vender', 'Vender para a mercadora'], produto && ['anunciar', `Anunciar ${nome(produto)} no mercado`], ...uso.flatMap(([k]) => [['fab:' + k, `Fabricar ${nome(k)} e vender`], ['anu:' + k, `Fabricar ${nome(k)} e anunciar`]])].filter(Boolean); if (!depois.some(d => d[0] === rot.depois)) rot.depois = 'depositar';
    const anuncia = rot.depois === 'anunciar' ? produto : rot.depois.startsWith('anu:') ? rot.depois.slice(4) : null;
    const material = oficina ? Object.entries(m.receitas[rot.alvo].ingredientes) : [], precoDe = (k, lado) => rot.precos[lado + k] ?? sugerido(k, lado);
    const campoPreco = (rotulo, k, lado) => el('label', { class: 'campo' }, rotulo, el('input', { type: 'number', min: 1, max: 1_000_000, value: precoDe(k, lado), onchange: ev => { ev.target.value = rot.precos[lado + k] = inteiro(ev.target.value, 1_000_000); } }));
    const montar = () => {
      const passos = [];
      if (oficina && rot.encomendar) for (const [k, n] of material) passos.push({ acao: 'encomendar', item: k, quantidade: Math.min(m.limites[k], n * rot.quantidade), preco: precoDe(k, 'compra'), segundos: 14_400 });
      passos.push(oficina ? { acao: 'fabricar', item: rot.alvo, quantidade: rot.quantidade } : { acao: rot.tipo, alvo: rot.alvo, quantidade: rot.quantidade });
      let n = rot.quantidade; const feito = /^(fab|anu):/.test(rot.depois) ? rot.depois.slice(4) : null;
      if (feito) { n = Math.max(1, Math.floor(rot.quantidade / m.receitas[feito].ingredientes[produto])); passos.push({ acao: 'fabricar', item: feito, quantidade: n }); }
      if (anuncia) passos.push({ acao: 'anunciar', item: anuncia, quantidade: n, preco: precoDe(anuncia, 'venda') }, { acao: 'depositar', item: anuncia });
      else if (feito) passos.push({ acao: 'vender', item: feito }); else passos.push({ acao: rot.depois, ...(oficina ? { item: rot.alvo } : {}) });
      if (rot.consertar) passos.push({ acao: 'consertar' });
      const q = rot.guarda;
      return { passos, repetir: rot.repetir ? 0 : 1, ...(rot.semFolego !== 'continuar' && J.eu.folego ? { sem_folego: rot.semFolego } : {}), ...(q.ligada && !oficina ? { guarda: { acima_do_nivel: q.acima, comida_minima: q.comida, orcamento_comida: q.orcamento, ...(q.regiao ? { regioes: [q.regiao] } : {}) } } : {}) };
    };
    const g = Object.entries(J.eu.grimorio), nomeSalvo = el('input', { placeholder: 'Nome para salvar', maxLength: 40, ariaLabel: 'Nome da rotina', value: rot.nome, oninput: ev => { rot.nome = ev.target.value; } });
    return [
      el('p', { class: 'fraco' }, 'Seu Eco segue o plano sozinho, mesmo com o jogo fechado. Andar ou clicar no mapa pausa. Escolha um modelo:'),
      planos.modelos(rot, t => { rot.tipo = t; mudar(); }), evolucao.ultimoFim(),
      J.eu.plano && el('div', { class: 'cartao andamento', id: 'andamento' }, conteudoDoAndamento()),
      el('div', { class: 'cartao' },
        el('label', { class: 'campo' }, 'Alvo', selecao(alvos, rot.alvo, v => { rot.alvo = v; mudar(); })),
        el('label', { class: 'campo' }, 'Quantidade', el('input', { type: 'number', min: 1, max: 500, value: rot.quantidade, onchange: ev => { ev.target.value = rot.quantidade = inteiro(ev.target.value, 500); } })),
        el('label', { class: 'campo' }, 'Depois', selecao(depois, rot.depois, v => { rot.depois = v; mudar(); })),
        anuncia && campoPreco('Preço de venda', anuncia, 'venda'),
        oficina && el('label', { class: 'chave' }, el('input', { type: 'checkbox', checked: rot.encomendar, onchange: ev => { rot.encomendar = ev.target.checked; mudar(); } }), 'Encomendar o material no mercado e esperar até 4 horas por ele'),
        oficina && rot.encomendar && material.map(([k]) => campoPreco(`Pago por ${nome(k)}`, k, 'compra')),
        el('label', { class: 'chave' }, el('input', { type: 'checkbox', checked: rot.consertar, onchange: ev => { rot.consertar = ev.target.checked; } }), 'Consertar o equipamento quando gastar'),
        !oficina && el('label', { class: 'chave' }, el('input', { type: 'checkbox', checked: rot.guarda.ligada, onchange: ev => { rot.guarda.ligada = ev.target.checked; mudar(); } }), 'Jogar na defensiva: contornar e evitar criaturas fortes demais'),
        !oficina && rot.guarda.ligada && opcoesDaGuarda(),
        el('label', { class: 'chave' }, el('input', { type: 'checkbox', checked: rot.repetir, onchange: ev => { rot.repetir = ev.target.checked; } }), 'Repetir até eu parar'),
        J.eu.folego && el('label', { class: 'campo' }, 'Quando o fôlego cair', selecao([['continuar', 'Continuar com rendimento menor'], ['parar', 'Guardar no cofre e parar após 6 h (100%)'], ['minimo', 'Guardar no cofre e parar após 10 h (5%)']], rot.semFolego, v => { rot.semFolego = v; })),
        el('div', { class: 'acoes' }, el('button', { class: 'eco', title: 'Mostra os passos, os avisos e o tempo previsto. Nada começa ainda', onclick: () => planos.conferir(montar(), { nome: rot.nome }) }, 'Conferir'), nomeSalvo, el('button', { onclick: () => { const n = nomeSalvo.value.trim(); if (!n) return nomeSalvo.focus(); if (!J.enviar({ t: 'grimorio', op: 'salvar', nome: n, plano: { ...montar(), nome: n } })) return; nomeSalvo.blur(); nomeSalvo.value = rot.nome = ''; } }, 'Salvar'))),
      el('h3', {}, 'Grimório'), g.length ? g.map(([n, p]) => el('div', { class: 'cartao' }, el('div', { class: 'linha' }, el('strong', {}, n), el('div', { class: 'acoes' }, el('button', { class: 'fino', onclick: () => J.enviar({ t: 'plano', plano: { ...p, nome: n } }) }, 'Executar'), el('button', { class: 'fino', title: 'Abre os passos para conferir ou mudar', onclick: () => planos.conferir(p, { nome: n }) }, 'Conferir'), confirma('apagar ' + n, 'Apagar', () => J.enviar({ t: 'grimorio', op: 'apagar', nome: n }), { class: 'fino' }))), el('p', { class: 'fraco' }, `${p.passos.length} passo(s)${p.repetir === 0 ? ', sem fim' : p.repetir > 1 ? `, ${p.repetir} voltas` : ''}`))) : vazio('ui_eco', 'Nada salvo ainda. Planos que seu agente guardar também aparecem aqui.'),
    ];
  }
  let appsEm = 0, appsDe = null;
  /** Quem entrou por OAuth. Num servidor sem OAuth a resposta é 404 e a parte some da tela. */
  async function verApps() { appsEm = performance.now(); appsDe = J.id; try { J.apps = (await J.api('/api/oauth/conectados')).aplicativos; } catch { J.apps = null; } desenhar(); }
  function agente() {
    if (appsDe !== J.id || performance.now() - appsEm > 15_000) verApps();
    const url = location.origin + '/mcp', k = J.chaveNova || 'SUA_CHAVE', copiar = t => el('button', { class: 'fino', onclick: async ev => { try { await navigator.clipboard.writeText(t); ev.target.textContent = 'Copiado'; } catch { ev.target.textContent = 'Selecione e copie'; } } }, 'Copiar');
    const cmd = `claude mcp add --transport http vale-dos-ecos ${url} --header "Authorization: Bearer ${k}"`;
    const mercadoOk = J.eu.agenteMercado !== false;
    const teto = J.eu.agenteTetoOuroHora ?? 0;
    const gasto = J.eu.agenteGastoHora ?? 0;
    const campoTeto = el('input', {
      type: 'number', min: 0, max: 10000000, step: 50, value: teto, ariaLabel: 'Teto de ouro por hora do agente',
      onkeydown: ev => { if (ev.key === 'Enter') { campoTeto.blur(); salvarTeto(); } },
    });
    const salvarTeto = () => {
      const v = Math.max(0, Math.min(10000000, Math.floor(Number(campoTeto.value) || 0)));
      campoTeto.value = v;
      J.enviar({ t: 'agente_limites', tetoOuroHora: v });
    };
    return [
      el('p', {}, J.eu.agenteVivo ? 'Seu agente está conectado e jogando.' : 'Conecte um agente de IA por MCP e ele joga este personagem: planeja, coleta, luta e negocia. Você assiste e assume quando quiser.'),
      el('label', { class: 'chave' }, el('input', { type: 'checkbox', checked: J.eu.agente, onchange: ev => { J.enviar({ t: 'agente', sim: ev.target.checked }); } }), el('span', {}, 'Permitir que o agente controle o personagem')),
      el('div', { class: 'cartao' },
        el('h3', {}, 'Limites econômicos do agente'),
        el('p', { class: 'fraco' }, 'Regras aplicadas no servidor para mercado e planos do agente (loja, oficina, conserto, mochila e encomendas).'),
        el('label', { class: 'chave' }, el('input', { type: 'checkbox', checked: mercadoOk, onchange: ev => { J.enviar({ t: 'agente_limites', mercado: ev.target.checked }); } }), el('span', {}, 'Permitir que o agente use o mercado')),
        el('label', { class: 'campo' }, 'Teto de ouro por hora (0 = sem limite)', campoTeto),
        el('div', { class: 'acoes' },
          el('button', { class: 'fino eco', onclick: salvarTeto }, 'Salvar teto'),
          teto > 0 && el('button', { class: 'fino', onclick: () => J.enviar({ t: 'agente_limites', tetoOuroHora: 0 }) }, 'Remover teto')),
        el('p', { class: 'fraco' }, teto > 0 ? `Na última hora: ${num(gasto)} de ${num(teto)} de ouro (restam ${num(Math.max(0, teto - gasto))}).` : `Sem teto ativo · gasto pelo agente na última hora: ${num(gasto)} de ouro.`)),
      el('div', { class: 'cartao' }, el('h3', {}, '1. Chave do agente'), J.chaveNova ? [el('pre', {}, J.chaveNova), el('p', { class: 'fraco' }, 'Copie agora: ela não será mostrada de novo. Quem tem a chave joga com o seu personagem.'), el('div', {}, copiar(J.chaveNova))] : el('p', {}, J.temChave ? 'Você já tem uma chave ativa. Gerar outra desliga a anterior.' : 'Ainda não há chave.'),
        el('div', { class: 'acoes' }, J.temChave ? confirma('outra chave', 'Gerar outra', gerarChave, { class: 'eco', title: 'A chave atual para de funcionar' }) : el('button', { class: 'eco', onclick: gerarChave }, 'Gerar chave'), J.temChave && confirma('revogar', 'Revogar', async () => { try { await J.api('/api/chave/revogar'); J.temChave = false; J.chaveNova = ''; desenhar(true); } catch (x) { J.avisar(x.message, 'ruim'); } }))),
      el('div', { class: 'cartao' }, el('h3', {}, '2. Conecte'), el('p', {}, 'No Claude Code, rode no terminal:'), el('pre', {}, cmd), el('div', {}, copiar(cmd)), el('p', { class: 'fraco' }, `Em outro cliente MCP, use ${url} (Streamable HTTP) com Authorization: Bearer e a chave. `, fora('/wiki#/agente', 'Veja o passo a passo completo na wiki'), ' (Claude Desktop, Cursor, VS Code e solução de problemas).')),
      J.apps && el('div', { class: 'cartao' }, el('h3', {}, 'Aplicativos conectados'), el('p', { class: 'fraco' }, `No ChatGPT e em outros aplicativos que entram com a sua conta, use só o endereço ${url}: uma página do jogo pergunta o que você permite.`),
        J.apps.length ? J.apps.map(a => el('div', { class: 'linha' }, el('span', {}, `${a.aplicativo} · ${a.joga ? 'vê e joga' : 'só vê'} · desde ${data(a.desde)}`), confirma('desconectar ' + a.id, 'Desconectar', async () => { try { await J.api('/api/oauth/desconectar', { id: a.id }); } catch (x) { J.avisar(x.message, 'ruim'); } verApps(); }, { class: 'fino' }))) : el('p', {}, 'Nenhum no momento.')),
      el('div', { class: 'cartao' }, el('h3', {}, '3. Peça'), el('p', {}, '“Jogue no Vale dos Ecos: junte cobre, faça uma espada melhor e cumpra meus contratos.”')),
    ];
  }
  function instintos() {
    const i = { ...J.eu.instintos }, mandar = () => J.enviar({ t: 'instintos', instintos: i });
    const faixa = (rotulo, k, max) => { const v = el('strong', {}, i[k] ? i[k] + '%' : 'nunca'); return el('label', { class: 'cartao' }, el('span', { class: 'linha' }, rotulo, v), el('input', { type: 'range', min: 0, max, step: 5, value: i[k], oninput: ev => { i[k] = +ev.target.value; v.textContent = i[k] ? i[k] + '%' : 'nunca'; }, onchange: mandar })); };
    return [el('p', { class: 'fraco' }, 'Reações automáticas durante rotinas e planos do agente.'), faixa('Comer quando a vida cair abaixo de', 'curar_abaixo', 95), faixa('Recuar para a vila abaixo de', 'fugir_abaixo', 90),
      el('label', { class: 'cartao' }, 'Quando a mochila encher', selecao([['depositar', 'Guardar no cofre e voltar'], ['vender', 'Vender tudo e voltar'], ['parar', 'Parar o plano']], i.mochila_cheia, v => { i.mochila_cheia = v; mandar(); })),
      el('label', { class: 'chave' }, el('input', { type: 'checkbox', checked: i.revidar, onchange: ev => { i.revidar = ev.target.checked; mandar(); } }), 'Revidar quando for atacado'),
      el('label', { class: 'chave' }, el('input', { type: 'checkbox', checked: i.esquivar, onchange: ev => { i.esquivar = ev.target.checked; mandar(); } }), 'Sair dos golpes anunciados no chão')];
  }

  // ----- busca e filtros -----
  // Filtrar só esconde o que já está na tela: não refaz o painel, então quem digita não perde o cursor.
  const filtros = {}, TIPOS = { comida: 'Comidas e poções', equipamento: 'Equipamentos', material: 'Materiais', recurso: 'Recursos', trofeu: 'Troféus' };
  const limpo = s => s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase();
  /** `so`: rótulo da caixa que deixa só os itens marcados com `so`. */
  function filtro(chave, ids, so) {
    const f = filtros[chave] ??= { q: '', tipo: '', so: false }, tipos = Object.keys(TIPOS).filter(t => ids.some(k => J.mundo.itens[k].tipo === t)); if (!tipos.includes(f.tipo)) f.tipo = '';
    const s = selecao([['', 'Todos os tipos'], ...tipos.map(t => [t, TIPOS[t]])], f.tipo, v => { f.tipo = v; filtrar(); }); s.setAttribute('aria-label', 'Tipo de item');
    const r = el('div', { class: 'filtro' }, el('input', { type: 'search', placeholder: 'Buscar item', ariaLabel: 'Buscar item', value: f.q, autocomplete: 'off', spellcheck: false, oninput: ev => { f.q = ev.target.value; filtrar(); } }), tipos.length > 1 && s,
      so && el('label', { class: 'chave' }, el('input', { type: 'checkbox', checked: f.so, onchange: ev => { f.so = ev.target.checked; filtrar(); } }), so), el('p', { class: 'fraco sem-achado', role: 'status', hidden: true }, 'Nada com esse filtro.'));
    r.dataset.chave = chave; return r;
  }
  /** Marca um elemento como filtrável. `calado`: só aparece quando há algum filtro. */
  const filtravel = (q, k, so = false, calado = false) => { q.dataset.item = k; if (so) q.dataset.so = 1; if (calado) q.dataset.calado = 1; return q; };
  function filtrar() {
    const r = corpo.querySelector('[data-chave]'); if (!r) return; const f = filtros[r.dataset.chave], q = limpo(f.q.trim()), ativo = !!(q || f.tipo || f.so); let n = 0;
    for (const i of corpo.querySelectorAll('[data-item]')) { const k = i.dataset.item, d = i.dataset; i.hidden = !((!q || limpo(nome(k)).includes(q)) && (!f.tipo || J.mundo.itens[k].tipo === f.tipo) && (!f.so || d.so) && (ativo || !d.calado)); n += !i.hidden; }
    r.querySelector('.sem-achado').hidden = n > 0 || !ativo; for (const v of corpo.querySelectorAll('.so-sem-filtro')) v.hidden = ativo;
  }
  /** Lista vazia: diz o que falta e leva até lá. */
  const vazio = (icone, texto, rotulo, f) => el('div', { class: 'vazio' }, img(icone), el('p', { class: 'fraco' }, texto), rotulo && el('button', { class: 'fino', onclick: f }, rotulo));
  const verQuadros = () => { abaMissoes = 'quadros'; corpo.scrollTop = 0; desenhar(true); };

  // ----- Mochila -----
  function mochila() {
    const e = J.eu, m = J.mundo, total = Object.values(e.mochila).reduce((a, b) => a + b, 0);
    const vaga = (k, n, onde) => el('button', { class: 'vaga' + (sel?.k === k && sel.onde === onde ? ' sel' : ''), title: nome(k), ariaLabel: `${nome(k)}, ${n}`, onclick: () => { sel = sel?.k === k && sel.onde === onde ? null : { k, onde }; mostrarSel = true; desenhar(true); } }, img(k), n > 1 ? el('span', {}, n) : null, onde === 'eq' && m.itens[k].nivel && el('i', { class: 'uso' + (e.desgaste[k] >= 90 ? ' critico' : e.desgaste[k] >= 60 ? ' gasto' : ''), title: `${Math.floor(e.desgaste[k] ?? 0)}% gasto`, style: `--resta:${100 - (e.desgaste[k] ?? 0)}%` }));
    const detalhe = () => {
      if (!sel) return null; const { k, onde } = sel, i = m.itens[k], n = (onde === 'cofre' ? e.cofre : onde === 'eq' ? (Object.values(e.equipado).includes(k) ? { [k]: 1 } : {}) : e.mochila)[k]; if (!n) return null;
      // Contra o que está vestido: a diferença vai em cor e com sinal.
      const posto = i.slot && onde !== 'eq' ? m.itens[e.equipado[i.slot]] ?? {} : null, cem = v => Math.round((v ?? 0) * 100);
      const contra = (texto, d, u = '') => (posto && d ? el('span', {}, `${texto} `, el('span', { class: d > 0 ? 'melhor' : 'pior' }, `(${d > 0 ? '+' : '−'}${Math.abs(d)}${u})`)) : texto);
      const per = i.slot && m.pericias[PERICIA_DO_SLOT[i.slot]], meu = i.slot ? nv(PERICIA_DO_SLOT[i.slot]) : 0, podeVestir = !i.nivel || meu >= i.nivel;
      const info = [i.cura && `Cura ${i.cura}`, i.antidoto && 'Corta veneno', i.ataque && contra(`Ataque ${i.ataque}`, i.ataque - (posto?.ataque ?? 0)), i.defesa && contra(`Defesa ${i.defesa}`, i.defesa - (posto?.defesa ?? 0)), i.rapidez && contra(`Coleta ${cem(i.rapidez)}% mais rápida`, cem(i.rapidez) - cem(posto?.rapidez), '%'), i.nivel && (podeVestir ? `Exige ${per} ${i.nivel}` : el('span', { class: 'pior' }, `Exige ${per} ${i.nivel}, você tem ${meu}`)), e.desgaste[k] >= 1 && `${Math.floor(e.desgaste[k])}% gasto${e.desgaste[k] >= 90 ? ': está para quebrar!' : e.desgaste[k] >= 60 ? ': rende menos' : ''}`].filter(Boolean).flatMap((q, n) => (n ? [' · ', q] : [q])), cabem = Math.min(n, Math.max(0, e.espacos - total));
      const retirar = () => { const q = Math.min(cabem, sel.q ?? 1); if (q) plano([{ acao: 'retirar', item: k, quantidade: q }]); };
      const b = (r, f, c = '') => el('button', { class: 'fino ' + c, onclick: f }, r);
      return el('div', { class: 'cartao detalhe' }, el('div', { class: 'acoes' }, img(k), el('strong', {}, `${nome(k)}${n > 1 ? ` × ${n}` : ''}`), naWiki(k, 'Ver na wiki')), info.length > 0 && el('p', { class: 'fraco' }, info), onde !== 'eq' && comparar(J, k, { num, nivelEm: nv }),
        el('div', { class: 'acoes' }, onde === 'mochila' ? [i.cura && b('Comer', () => { J.ultimoConsumo = { item: k, em: performance.now() }; J.enviar({ t: 'comer', item: k }); }, 'forte'), i.slot && el('button', { class: 'fino forte', disabled: !podeVestir, title: podeVestir ? '' : `Precisa de ${per} ${i.nivel}`, onclick: () => { const c = i.slot === 'arma' ? 'arma:' : i.slot === 'armadura' ? 'escudo:' : 'coleta:'; J.som?.cortar(c + J.id); J.som?.ui('clique'); J.enviar({ t: 'equipar', item: k }); } }, 'Equipar'), b('Guardar', () => plano([{ acao: 'depositar', item: k }])), ...falando ? [] : [...vender(k, n), b('Largar 1', () => J.enviar({ t: 'largar', item: k, quantidade: 1 })), n > 1 && b('Largar tudo', () => J.enviar({ t: 'largar', item: k }))]] : onde === 'cofre' ? cabem ? [cabem > 1 && el('input', { type: 'number', min: 1, max: cabem, value: Math.min(cabem, sel.q ?? 1), ariaLabel: 'Quantidade para retirar', oninput: ev => { sel.q = inteiro(ev.target.value, cabem); }, onchange: ev => { ev.target.value = sel.q = inteiro(ev.target.value, cabem); }, onkeydown: ev => { if (ev.key === 'Enter') { sel.q = inteiro(ev.target.value, cabem); retirar(); } } }), b('Retirar', retirar, 'forte'), cabem > 1 && b(`Retirar ${cabem}`, () => plano([{ acao: 'retirar', item: k, quantidade: cabem }]))] : el('p', { class: 'fraco' }, 'Mochila cheia: abra espaço para retirar.') : null));
    };
    const eq = Object.values(e.equipado), cofre = Object.entries(e.cofre);
    const livres = Math.max(0, e.espacos - total), porTipo = l => Object.entries(l).sort(([a], [b]) => ORDEM.indexOf(m.itens[a].tipo) - ORDEM.indexOf(m.itens[b].tipo) || nome(a).localeCompare(nome(b)));
    return [!falando && boneco(J.nome, e, k => vaga(k, 1, 'eq')), !falando && e.conserto > 0 && el('div', {}, el('button', { class: 'fino' + (eq.some(k => e.desgaste[k] >= 60) ? ' forte' : ''), disabled: e.ouro < 1, onclick: () => plano([{ acao: 'consertar' }]) }, `Consertar equipamento por ${e.conserto} de ouro`)), sel?.onde === 'eq' && detalhe(),
      el('div', { class: 'linha' }, el('h3', {}, `Mochila ${total}/${e.espacos}`), el('button', { class: 'fino', disabled: !total, onclick: () => plano([{ acao: 'depositar' }]) }, 'Guardar recursos')),
      total ? el('div', { class: 'grade' }, porTipo(e.mochila).map(([k, n]) => vaga(k, n, 'mochila'))) : vazio('ui_mochila', 'Nada na mochila. Uma rotina de coleta enche rápido.', !falando && 'Abrir Eco', () => { abaEco = 'rotina'; abrir('eco'); }), sel?.onde === 'mochila' && detalhe(),
      !falando && espacos(total), livres < 1 && el('p', { class: 'cheia' }, 'Mochila cheia: o que você conseguir agora fica no chão.'),
      !falando && e.chao.length > 0 && [el('div', { class: 'linha' }, el('h3', {}, 'No chão'), el('button', { class: 'fino', disabled: !livres, onclick: () => plano([{ acao: 'pegar' }]) }, 'Pegar tudo')),
        el('div', { class: 'grade' }, e.chao.map(s => el('button', { class: 'vaga', title: `${nome(s.item)}, some em ${restaNoChao(s)} min`, ariaLabel: `Pegar ${s.n} ${nome(s.item)}, some em ${restaNoChao(s)} minutos`, onclick: () => J.enviar({ t: 'alvo', id: s.i }) }, img(s.item), el('span', {}, s.n), el('small', {}, `${restaNoChao(s)} min`)))),
        el('p', { class: 'fraco' }, 'Só você vê e pode pegar. Clique em um item para ir buscá-lo antes que suma.')],
      el('h3', {}, 'Cofre da vila'), cofre.length > 5 && filtro('cofre', Object.keys(e.cofre)), cofre.length ? el('div', { class: 'grade' }, porTipo(e.cofre).map(([k, n]) => (cofre.length > 5 ? filtravel(vaga(k, n, 'cofre'), k) : vaga(k, n, 'cofre')))) : vazio('cadeado', 'Cofre vazio. O que você guardar fica seguro aqui.'), sel?.onde === 'cofre' && detalhe()];
  }
  const ORDEM = ['comida', 'equipamento', 'trofeu', 'material', 'recurso'];
  const restaNoChao = s => Math.max(1, Math.ceil((s.resta - (performance.now() - J.eu.recebido)) / 60_000));
  const ampliando = () => { const p = J.eu.plano; return p?.situacao === 'rodando' && p.passos[p.indice]?.texto === 'Ampliar a mochila'; };
  /** Um quadradinho por unidade. Os alforjes ainda não comprados aparecem trancados, com o preço de cada um. */
  function espacos(total) {
    const e = J.eu, { base, alforje, precos } = J.mundo.mochila, tem = (e.espacos - base) / alforje, casas = (de, n, aberta) => Array.from({ length: n }, (_, i) => el('i', { class: !aberta ? 'trava' : de + i < total ? 'cheio' : '' }));
    return el('div', { class: 'espacos' }, el('div', { class: 'bolsa', role: 'img', ariaLabel: `${total} de ${e.espacos} espaços ocupados` }, casas(0, base, true)),
      precos.map((preco, k) => {
        const aberto = k < tem, proximo = k === tem, falta = preco - e.ouro, indo = proximo && ampliando();
        return el('div', { class: 'alforje' + (aberto ? '' : ' fechado') }, casas(base + k * alforje, alforje, aberto),
          !aberto && el('button', { class: 'fino' + (proximo && falta <= 0 ? ' forte' : ''), disabled: !proximo || falta > 0 || indo, title: proximo ? `Mais ${alforje} espaços por ${num(preco)} de ouro, com Iara, na vila${falta > 0 ? `. Faltam ${num(falta)}` : ''}` : 'Abra o alforje anterior primeiro', onclick: () => plano([{ acao: 'ampliar_mochila' }]) },
            img('cadeado'), indo ? 'Indo até Iara…' : [`+${alforje} por ${num(preco)}`, img('moeda')]));
      }));
  }

  /** A comparação das receitas fica fechada até alguém pedir; o que se abriu continua aberto entre redesenhos. */
  const comparando = new Set();
  const comparador = k => el('details', { class: 'compara', open: comparando.has(k), ontoggle: ev => { if (ev.target.open) comparando.add(k); else comparando.delete(k); } }, el('summary', {}, J.eu.equipado[J.mundo.itens[k].slot] === k ? 'Você já veste esta' : 'Comparar com o que visto'), comparar(J, k, { num, nivelEm: nv, origem: false }));

  function oficio() {
    const e = J.eu, m = J.mundo, n = nv('oficio'), tem = k => (e.mochila[k] ?? 0) + (e.cofre[k] ?? 0);
    const max = r => Math.min(...Object.entries(r.ingredientes).map(([k, q]) => Math.floor(tem(k) / q)));
    const daqui = ([, r]) => !falando || r.estacao === falando.servico;
    const receitas = Object.entries(m.receitas).filter(daqui).sort((a, b) => a[1].nivel - b[1].nivel);
    const precisa = (icone, texto, tenho, x) => el('li', { class: tenho < x ? 'falta' : '' }, img(icone), `${texto} ${num(tenho)}/${num(x)}`, tenho < x ? el('strong', {}, `falta${x - tenho > 1 ? 'm' : ''} ${num(x - tenho)}`) : null);
    return [falando?.servico === 'forja' && el('div', { class: 'cartao' }, el('div', { class: 'linha' }, el('strong', {}, 'Consertar o que está vestido'), el('button', { class: 'fino forte', disabled: !e.conserto || e.ouro < 1, onclick: () => plano([{ acao: 'consertar' }]) }, e.conserto ? `Por ${num(e.conserto)} de ouro` : 'Nada gasto'))),
      el('p', { class: 'fraco' }, `Ofício nível ${n}. Os materiais podem estar na mochila ou no cofre; o personagem busca sozinho.`), filtro('oficio', receitas.map(r => r[0]), 'Só o que posso fazer agora'), receitas.map(([k, r]) => {
      const pode = n >= r.nivel, q = Math.min(max(r), r.ouro ? Math.floor(e.ouro / r.ouro) : Infinity);
      return filtravel(el('div', { class: 'cartao' + (pode && q ? ' pronto' : '') + (pode ? '' : ' travada') }, el('div', { class: 'linha' }, el('div', { class: 'acoes' }, img(k), el('strong', {}, naWiki(k, nome(k)))), pode ? el('div', { class: 'acoes' }, el('button', { class: 'fino', disabled: !q, onclick: () => plano([{ acao: 'fabricar', item: k, quantidade: 1 }]) }, 'Fazer 1'), q > 1 && el('button', { class: 'fino', onclick: () => plano([{ acao: 'fabricar', item: k, quantidade: Math.min(q, 50) }]) }, `Fazer ${Math.min(q, 50)}`)) : el('span', {}, `Nível ${r.nivel}`)), el('ul', { class: 'precisa' }, Object.entries(r.ingredientes).map(([i, x]) => precisa(i, nome(i), tem(i), x)), r.ouro ? precisa('moeda', 'Taxa', e.ouro, r.ouro) : null), m.itens[k].slot && comparador(k)), k, pode && q > 0);
    })];
  }
  // ----- Missões e contratos -----
  const aceitos = () => J.eu.contratos.filter(c => c.aceito), ofertasDe = id => J.eu.contratos.filter(c => c.quadro === id && !c.aceito), lugarDoQuadro = id => J.mundo.lugares.find(l => l.id === id);
  const entregarEm = id => ({ acao: 'entregar_contratos', ...(id === 'vila' ? {} : { alvo: id }) });
  const prontosEm = id => J.eu.contratos.filter(c => c.quadro === id && contaDoContrato(c).pronto).length + (J.eu.quadros[id].pronta ? 1 : 0);
  const verQuadro = id => { quadro = id; corpo.scrollTop = 0; desenhar(true); };
  const oQuePede = q => (q.tipo === 'desafio' ? `Enfrentar ${J.mundo.criaturas[q.alvo].nome}, nível ${J.mundo.criaturas[q.alvo].nivel}, em ${lugarDoQuadro(J.mundo.desafios[q.alvo].lugar).nome}` : q.tipo === 'visitar' ? `Ir até ${lugarDoQuadro(q.alvo).nome}` : q.tipo === 'escutar' ? `Ficar parado em ${lugarDoQuadro(q.alvo).nome}, escutando, por ${num(q.quantidade)} segundos` : q.tipo === 'dizer' ? `Dizer o recado, com o nome, ao ${J.mundo.criaturas[q.alvo].nome}` : `${{ cacar: 'Caçar', entregar: 'Entregar', fabricar: 'Fabricar' }[q.tipo]} ${num(q.quantidade)}× ${q.tipo === 'cacar' ? J.mundo.criaturas[q.alvo].nome : nome(q.alvo)}`);
  const medida = (feito, total) => el('div', { class: 'medida' }, el('i', { style: `width:${Math.min(100, (100 * feito) / total)}%` }));
  const tempoAte = min => (min >= 60 ? `${Math.floor(min / 60)} h${min % 60 ? ` ${min % 60} min` : ''}` : `${min} min`);
  function contratos() {
    if (quadro) return umQuadro(lugarDoQuadro(quadro));
    return [abas([['andamento', 'Em andamento'], ['quadros', 'Quadros']], abaMissoes, id => { abaMissoes = id; corpo.scrollTop = 0; desenhar(true); }), ...(abaMissoes === 'quadros' ? listaDeQuadros() : andamento())];
  }
  function andamento() {
    const e = J.eu, ids = Object.keys(e.quadros).filter(id => e.quadros[id].etapa !== null), revs = Object.entries(e.quadros).flatMap(([id, q]) => (q.revanches ?? []).filter(r => r.ativa && !r.vencida).map(r => ({ ...r, quadro: id }))), cs = aceitos(), novas = Object.keys(e.quadros).filter(id => podeComecar(id)), dicas = e.dicas.filter(d => !d.startsWith('Missão esperando')); // essa a lista abaixo já diz
    return [
      el('h3', {}, 'Missões'),
      ids.length ? ids.map(id => cartaoDeMissao(id, true)) : vazio('ui_contratos', 'Nenhuma missão em andamento.', 'Ver quadros', verQuadros),
      revs.length ? [el('h3', {}, 'Revanches marcadas'), ...revs.map(r => cartaoDeRevanche(r, true))] : null,
      novas.length ? el('p', { class: 'fraco' }, 'Esperando você em ', novas.flatMap((id, n) => [n ? ', ' : '', el('button', { class: 'nome', onclick: () => verQuadro(id) }, lugarDoQuadro(id).nome)]), '.') : null,
      el('h3', {}, `Contratos (${cs.length} de ${J.mundo.maxAceitos} · concluídos hoje: ${e.contratosHoje ?? 0}/${J.mundo.maxContratosDia ?? 6})`),
      cs.length ? cs.map(c => cartaoDeContrato(c, true)) : vazio('moeda', 'Nenhum contrato aceito. Nas caças, só contam os abates feitos depois de aceitar.', ids.length > 0 && 'Ver quadros', verQuadros),
      cartaoDaRota(),
      dicas.length ? el('div', { class: 'cartao' }, el('h3', {}, 'Dá para fazer agora'), dicas.map(d => el('p', {}, d))) : null,
    ];
  }
  const podeComecar = id => { const q = J.eu.quadros[id]; return q.etapa === null && !q.trava && !!J.mundo.historias[id].missoes[q.missao]; };
  /** A missão que vale seguir agora: a pronta primeiro, depois a que tem ponto certo no mapa, da mais perto para a mais longe. */
  function missaoSeguida(eu) {
    const longe = p => (p ? Math.max(Math.abs(p.x - eu.x), Math.abs(p.y - eu.y)) : 1e6);
    return Object.entries(J.eu.quadros).filter(([, q]) => q.etapa !== null).map(([id, q]) => {
      const m = J.mundo.historias[id].missoes[q.missao], e = q.etapa < q.etapas ? m.etapas[q.etapa] : null, dono = encarregado(id);
      if (q.pronta || !e) return { nome: m.nome, texto: `Falar com ${dono.nome}, em ${lugarDoQuadro(id).nome}`, onde: dono, pronta: true };
      return { nome: m.nome, texto: oQuePede(e) + (e.quantidade > 1 ? ` · ${num(q.feito)}/${num(e.quantidade)}` : ''), onde: e.tipo === 'desafio' ? J.mundo.desafios[e.alvo] : e.tipo === 'visitar' || e.tipo === 'escutar' ? lugarDoQuadro(e.alvo) : null, pronta: false };
    }).map(q => ({ ...q, casas: longe(q.onde) })).sort((a, b) => b.pronta - a.pronta || a.casas - b.casas)[0];
  }
  /** O laço do jogo chama a cada 200 ms: a seta gira enquanto se anda, e o texto só é refeito quando muda. */
  let missaoVista = '';
  function seguirMissao(eu) {
    const b = $('#missao'), q = eu && J.eu && !jornada.segueMissao() ? missaoSeguida(eu) : null; b.hidden = !q; if (!q) return; // o cartão do objetivo já mostra a missão que segue
    const k = JSON.stringify([q.nome, q.texto, !!q.onde]);
    if (k !== missaoVista) { missaoVista = k; b.classList.toggle('pronto', q.pronta); b.replaceChildren(el('strong', {}, q.nome), el('span', {}, q.texto), ...(q.onde ? [el('span', { class: 'rumo' }, el('i', { ariaHidden: 'true' }), el('span'))] : [])); }
    if (!q.onde) return; const [seta, casas] = b.querySelector('.rumo').children, texto = q.casas <= 2 ? 'Bem aqui' : `${q.casas} casas`;
    seta.style.rotate = Math.round(Math.atan2(q.onde.y - eu.y, q.onde.x - eu.x) * 180 / Math.PI) + 'deg'; if (casas.textContent !== texto) casas.textContent = texto;
  }
  $('#missao').addEventListener('click', ev => { soltar(ev); abaMissoes = 'andamento'; abrir('contratos'); });
  const grauEm = id => J.mundo.confianca.findLastIndex(c => J.eu.quadros[id].confianca >= c.pontos);
  function listaDeQuadros() {
    const m = J.mundo, e = J.eu, maxC = m.maxContratosDia ?? 6, maxG = m.maxContratosGrandesDia ?? 2, maxR = m.maxRevanchesDia ?? 3;
    return [
      el('p', { class: 'fraco' }, `Cada quadro tem uma história e até três contratos por dia. Hoje: ${e.contratosHoje ?? 0}/${maxC} concluídos (${e.contratosGrandesHoje ?? 0}/${maxG} grandes) · ${e.revanchesHoje ?? 0}/${maxR} revanches premiadas. As ofertas trocam em ${tempoAte(e.renova)}.`),
      el('div', { class: 'lista-mercado' }, J.mundo.lugares.filter(l => l.id === 'vila' || l.vilarejo).map(l => {
        const prontos = prontosEm(l.id), n = ofertasDe(l.id).length, q = J.eu.quadros[l.id], revs = (q.revanches ?? []).filter(r => !r.vencida).length;
        const partes = [q.etapa !== null ? 'missão em andamento' : podeComecar(l.id) ? 'missão nova' : '', revs ? `${revs} ${revs === 1 ? 'revanche' : 'revanches'}` : '', n ? `${n} ${n === 1 ? 'contrato' : 'contratos'}` : ''].filter(Boolean);
        return el('button', { class: 'oferta' + (prontos ? ' pronto' : ''), onclick: () => verQuadro(l.id) }, rostoDe(l.id), el('span', {}, el('strong', {}, l.nome), el('span', { class: 'fraco' }, partes.join(' · ') || 'nada novo hoje')), el('span', { class: prontos ? 'destaque' : 'fraco' }, prontos ? `${prontos} ${prontos === 1 ? 'pronto' : 'prontos'}` : `nível ${l.nivel}`));
      })),
    ];
  }
  const rostoDe = id => rostoDoNpc(encarregado(id));
  function umQuadro(l) {
    const v = encarregado(l.id), cs = aceitos().filter(c => c.quadro === l.id), ofertas = ofertasDe(l.id), revs = J.eu.quadros[l.id].revanches ?? [], g = grauEm(l.id), grau = J.mundo.confianca[g], prox = J.mundo.confianca[g + 1], pontos = J.eu.quadros[l.id].confianca;
    return [
      !falando && el('div', {}, el('button', { class: 'fino', onclick: () => verQuadro(null) }, 'Voltar')),
      el('div', { class: 'encarregado' }, rostoDe(l.id), el('div', {}, el('h3', {}, l.nome), el('p', {}, `${v.nome}: “${falaDoCapitulo(l.id) ?? saudacaoDoFim(l.id) ?? v.saudacao}”`))),
      cartaoDeMissao(l.id, false),
      revs.length ? [el('h3', {}, 'Revanches de hoje'), ...revs.map(r => cartaoDeRevanche({ ...r, quadro: l.id }, false))] : null,
      el('div', { class: 'cartao' }, el('div', { class: 'linha' }, el('strong', {}, `Confiança: ${grau.nome}`), el('span', {}, prox ? `${pontos}/${prox.pontos}` : num(pontos))), medida(prox ? pontos - grau.pontos : 1, prox ? prox.pontos - grau.pontos : 1), el('p', { class: 'fraco' }, [grau.bonus ? `Contratos daqui pagam ${Math.round(grau.bonus * 100)}% a mais.` : '', prox ? `Em “${prox.nome}”, ${Math.round(prox.bonus * 100)}% a mais.` : ''].filter(Boolean).join(' '))),
      cs.length ? [el('h3', {}, 'Aceitos aqui'), ...cs.map(c => cartaoDeContrato(c, false))] : null,
      el('h3', {}, 'Contratos de hoje'),
      ofertas.length ? ofertas.map(c => cartaoDeContrato(c, false)) : el('p', { class: 'fraco' }, `Nada mais por hoje. O quadro troca em ${tempoAte(J.eu.renova)}. Nível indicado: ${l.nivel}.`),
      el('div', { class: 'acoes' }, el('button', { class: 'forte', disabled: !prontosEm(l.id), onclick: () => plano([entregarEm(l.id)]) }, 'Entregar o que está pronto'), el('button', { onclick: () => J.falarCom(v) }, `Falar com ${v.nome}`)),
    ].flat();
  }
  // Quem já ouviu a história inteira é recebido de outro jeito.
  const saudacaoDoFim = id => { const h = J.mundo.historias[id]; return J.eu.quadros[id].missao >= h.missoes.length ? h.depois : null; };
  const textoDoCapitulo = (q, m) => q.etapa === null ? m.abertura : q.etapa < q.etapas ? m.etapas[q.etapa].texto : 'Tudo feito? Venha contar.';
  // Na conversa, quem conta já começa pelo capítulo. Enquanto ele está trancado, fica a saudação de sempre.
  const falaDoCapitulo = id => { const q = J.eu.quadros[id], m = J.mundo.historias[id].missoes[q.missao]; return m && !(q.etapa === null && q.trava) ? textoDoCapitulo(q, m) : null; };
  function cartaoDeMissao(id, comLugar) {
    const h = J.mundo.historias[id], q = J.eu.quadros[id], m = h.missoes[q.missao];
    if (!m) return el('div', { class: 'cartao' }, el('strong', {}, h.nome), el('p', { class: 'fraco' }, 'História concluída.'));
    const ativa = q.etapa !== null, etapas = m.etapas.slice(0, q.etapas), e = ativa ? etapas[q.etapa] : null, desafio = etapas.find(s => s.tipo === 'desafio'), pr = q.premio ?? m.premio, chefe = e?.tipo === 'cacar' && J.mundo.criaturas[e.alvo].chefe;
    const premio = [`${num(pr.ouro)} de ouro`, ...Object.entries(pr.xp).map(([k, n]) => `${num(n)} de experiência em ${J.mundo.pericias[k]}`), ...Object.entries(m.itens).map(([k, n]) => `${n}× ${nome(k)}`)].join(', ');
    return el('div', { class: 'cartao missao' + (q.pronta ? ' pronto' : '') },
      el('div', { class: 'linha' }, el('strong', {}, m.nome), el('span', { class: 'fraco' }, `Capítulo ${q.missao + 1} de ${h.missoes.length}`)),
      el('p', { class: 'fraco' }, comLugar ? `${h.nome} · ${h.quem}, em ${lugarDoQuadro(id).nome}` : `${h.nome} · ${h.quem}`),
      (comLugar || !falaDoCapitulo(id)) && el('p', { class: 'pedido' }, `“${textoDoCapitulo(q, m)}”`), // na conversa, a fala já está no topo
      el('ol', { class: 'etapas' }, etapas.map((s, n) => el('li', { class: !ativa ? '' : n < q.etapa ? 'feita' : n === q.etapa ? 'agora' : '' }, oQuePede(s) + (ativa && n === q.etapa && s.quantidade > 1 ? ` · ${num(q.feito)}/${num(s.quantidade)}` : '')))),
      e && e.quantidade > 1 ? medida(q.feito, e.quantidade) : null,
      ativa ? demora(q.minutos, 'para terminar esta etapa') : demora(m.minutos, 'somando as etapas'),
      el('p', { class: 'fraco' }, `Prêmio: ${premio}.`),
      !ativa && q.trava ? el('p', { class: 'destaque' }, q.trava) : null, chefe ? el('p', { class: 'destaque' }, 'Vá em grupo: sozinho não dá.') : null,
      e?.tipo === 'dizer' ? el('p', { class: 'destaque' }, 'Chegue a até 3 casas e escreva no chat do vale. Só ele ouve. Ele não ataca antes de você falar, mas, se a frase estiver errada, a luta começa.') : null,
      desafio && !q.pronta ? el('p', { class: e === desafio ? 'destaque' : 'fraco' }, `${J.mundo.criaturas[desafio.alvo].nome} só aparece para quem está nesta etapa. Vista ${J.mundo.desafios[desafio.alvo].exige}, e leve ${J.mundo.desafios[desafio.alvo].comida}: quem cai ou se afasta recomeça a luta.`) : null,
      el('div', { class: 'acoes' },
        !ativa ? (q.trava || pertoDe(encarregado(id)) ? el('button', { class: 'fino forte', disabled: !!q.trava, onclick: () => J.enviar({ t: 'missao', quadro: id }) }, 'Aceitar missão')
          : el('button', { class: 'fino forte', title: 'Missão se aceita conversando com quem pede', onclick: () => J.falarCom(encarregado(id)) }, `Ir falar com ${encarregado(id).nome}`))
          : q.pronta ? el('button', { class: 'fino forte', onclick: () => plano([entregarEm(id)]) }, e ? 'Entregar' : 'Concluir')
          : !chefe && e.tipo !== 'dizer' && el('button', { class: 'fino', onclick: () => plano(e.tipo === 'visitar' || e.tipo === 'escutar' ? [{ acao: 'ir', alvo: e.alvo }] : e.tipo === 'desafio' ? [{ acao: 'desafio', alvo: e.alvo }] : [...cumprir({ ...e, feito: q.feito }), ...(e.tipo === 'entregar' ? [entregarEm(id)] : [])]) }, 'Mandar o Eco')));
  }
  const gerarChave = async () => {
    try {
      const r = await garantirStepUp(
        () => J.api('/api/chave'),
        { motivo: 'Confirme o código do autenticador para gerar a chave do agente.' },
      );
      J.chaveNova = r.chave; J.temChave = true; desenhar(true);
    } catch (x) {
      if (!x.canceladoStepUp) J.avisar(x.message, 'ruim');
    }
  };
  function cartaoDeRevanche(r, comLugar) {
    const d = J.mundo.desafios[r.id], c = J.mundo.criaturas[r.id], maxR = J.mundo.maxRevanchesDia ?? 3, esgotou = !r.vencida && (J.eu.revanchesHoje ?? 0) >= maxR;
    return el('div', { class: 'cartao' },
      el('div', { class: 'linha' }, el('strong', {}, `${c.nome}, nível ${c.nivel}`), el('span', { class: 'fraco' }, r.vencida ? 'vencida hoje' : esgotou ? `limite ${maxR}/dia` : r.ativa ? 'no mapa' : '1× por dia')),
      comLugar ? el('p', { class: 'fraco' }, `${lugarDoQuadro(d.lugar).nome} · ${lugarDoQuadro(r.quadro).nome}`) : el('p', { class: 'fraco' }, lugarDoQuadro(d.lugar).nome),
      el('p', { class: 'fraco' }, r.vencida || esgotou ? `Volta em ${tempoAte(J.eu.renova)}.` : `Leve ${d.comida}. Sorteio de itens do nível dele (gasta Fôlego).`),
      !r.vencida && !esgotou && el('div', { class: 'acoes' },
        el('button', { class: 'fino' + (r.ativa ? '' : ' forte'), onclick: () => J.enviar({ t: 'revanche', alvo: r.id }) }, r.ativa ? 'Desmarcar' : 'Marcar no mapa'),
        el('button', { class: 'fino', onclick: () => plano([{ acao: 'desafio', alvo: r.id }]) }, 'Mandar o Eco')));
  }
  /** O que o quadro já recebeu e o que ainda está com o personagem. A mochila e o cofre chegam antes da lista de contratos, então a conta é daqui. */
  function contaDoContrato(c) {
    if (!c.aceito || c.tipo !== 'entregar') return { ...c, entregue: 0, disponivel: 0, parte: false };
    const entregue = c.entregue ?? 0, disponivel = Math.min(posse(c.alvo), c.quantidade - entregue), feito = entregue + disponivel, pronto = feito >= c.quantidade;
    return { ...c, entregue, disponivel, feito, pronto, minutos: pronto || feito !== c.feito ? null : c.minutos, parte: true };
  }
  function cartaoDeContrato(bruto, comLugar) {
    const c = contaDoContrato(bruto), m = J.mundo, e = J.eu, texto = m.vilarejos[c.quadro]?.pedidos.find(q => q.tipo === c.tipo && q.alvo === c.alvo)?.texto, op = o => () => J.enviar({ t: 'contrato', op: o, id: c.id });
    const cheio = aceitos().length >= m.maxAceitos, cotaDia = (e.contratosHoje ?? 0) >= (m.maxContratosDia ?? 6), cotaGrande = c.tamanho === 2 && (e.contratosGrandesHoje ?? 0) >= (m.maxContratosGrandesDia ?? 2);
    const bloqueado = cheio || cotaDia || cotaGrande;
    const motivoBloq = cotaDia ? `Limite de ${m.maxContratosDia ?? 6} contratos por dia atingido` : cotaGrande ? `Limite de ${m.maxContratosGrandesDia ?? 2} grandes por dia atingido` : cheio ? 'Você já tem o máximo de contratos aceitos' : '';
    const rotuloAceitar = cotaDia ? 'Limite do dia' : cotaGrande ? 'Limite grandes/dia' : cheio ? 'Limite de aceitos' : 'Aceitar';
    return el('div', { class: 'cartao' + (c.pronto ? ' pronto' : '') }, el('div', { class: 'linha' }, el('strong', {}, oQuePede(c)), el('span', { class: c.aceito ? '' : 'fraco' }, c.aceito ? (c.parte ? `${num(c.entregue)}/${num(c.quantidade)} entregues` : `${num(c.feito)}/${num(c.quantidade)}`) : m.tamanhos[c.tamanho])),
      comLugar && el('p', { class: 'fraco' }, `${m.tamanhos[c.tamanho]} · ${lugarDoQuadro(c.quadro).nome}`), texto && el('p', { class: 'pedido' }, `“${texto}”`), c.aceito && medida(c.parte ? c.entregue : c.feito, c.quantidade),
      c.parte && el('p', { class: 'fraco' }, `Entregue: ${num(c.entregue)}. Disponível com você: ${num(c.disponivel)}${c.disponivel ? ', ainda não entregue' : ''}.${c.pronto ? '' : ` Falta conseguir ${num(c.quantidade - c.feito)}.`}`),
      el('p', { class: 'fraco' }, `${num(c.ouro)} de ouro e ${num(c.xp)} de experiência em ${m.pericias[c.pericia]}`), !c.pronto && demora(c.minutos),
      el('div', { class: 'acoes' }, !c.aceito ? el('button', { class: 'fino forte', disabled: bloqueado, title: motivoBloq, onclick: op('aceitar') }, rotuloAceitar)
        : [c.pronto ? el('button', { class: 'fino forte', onclick: () => plano([entregarEm(c.quadro)]) }, 'Entregar') : el('button', { class: 'fino', onclick: () => plano([...cumprir(c), entregarEm(c.quadro)]) }, 'Mandar o Eco'),
          !c.pronto && c.disponivel > 0 && el('button', { class: 'fino', title: 'Leva o que você tem e abre espaço. O pagamento sai inteiro quando completar', onclick: () => plano([{ acao: 'entregar_parcial', contrato: c.id }]) }, `Entregar parte (${num(c.disponivel)})`),
          confirma('desistir ' + c.id, c.entregue ? `Desistir e perder ${num(c.entregue)}` : 'Desistir', op('desistir'), { class: 'fino', title: c.entregue ? 'O que já foi entregue não volta, e o pedido também não volta hoje' : 'O pedido não volta hoje' })]));
  }
  /** Passos para conseguir o que falta: colher, caçar quem carrega o item, ou juntar o material e fabricar. */
  function cumprir(c) {
    const m = J.mundo, falta = c.quantidade - c.feito, recurso = i => Object.keys(m.recursos).find(q => m.recursos[q].item === i), r = m.receitas[c.alvo];
    if (c.tipo === 'cacar') return [{ acao: 'cacar', alvo: c.alvo, quantidade: falta }];
    if (recurso(c.alvo)) return [{ acao: 'coletar', alvo: recurso(c.alvo), quantidade: falta }];
    if (r) return [...Object.entries(r.ingredientes).map(([i, n]) => [recurso(i), n * falta - posse(i)]).filter(([a, n]) => a && n > 0).map(([alvo, quantidade]) => ({ acao: 'coletar', alvo, quantidade })), { acao: 'fabricar', item: c.alvo, quantidade: falta }];
    const [bicho, b] = Object.entries(m.criaturas).find(([, q]) => !q.chefe && q.saque.some(s => s.item === c.alvo)), s = b.saque.find(q => q.item === c.alvo);
    return [{ acao: 'cacar', alvo: bicho, quantidade: Math.ceil((falta / (s.chance * (s.min + s.max) / 2)) * 1.2) }];
  }
  const perto = () => [...J.ent.values()].filter(q => q.k === 'j' && q.i !== J.id && q.c !== 'm' && !J.grupo.membros.some(m => m.i === q.i));
  function grupo() {
    const { membros, lider, convites } = J.grupo, mando = lider === J.id, op = (o, nome) => J.enviar({ t: 'grupo', op: o, ...(nome ? { nome } : {}) }), NOME = { h: 'jogando', r: 'em rotina', a: 'agente de IA' };
    const nomeC = el('input', { placeholder: 'Nome do personagem', maxLength: 16, ariaLabel: 'Nome de quem convidar', style: 'flex:1' });
    const pode = !membros.length || (mando && membros.length < 5);
    return [
      convites.map(n => el('div', { class: 'cartao pronto' }, el('strong', {}, `${n} convidou você`), el('div', { class: 'acoes' }, el('button', { class: 'fino forte', disabled: membros.length > 0, onclick: () => op('aceitar', n) }, 'Aceitar'), el('button', { class: 'fino', onclick: () => op('recusar', n) }, 'Recusar')))),
      membros.length ? membros.map(m => el('div', { class: 'cartao' }, el('div', { class: 'linha' }, el('button', { class: 'nome q-' + m.c, title: 'Ver perfil', onclick: () => verPerfil(m.nome) }, m.nome + (m.i === J.id ? ' (você)' : '')), el('span', { class: 'fraco' }, m.i === lider ? 'lidera' : '')), el('div', { class: 'linha' }, el('p', { class: 'fraco' }, m.v === undefined ? 'Fora do vale' : `Combate ${m.l} · ${NOME[m.c] ?? ''} · ${J.lugarDe(m.x, m.y)?.nome ?? 'Campo aberto'}`), el('div', { class: 'acoes junto' }, m.i !== J.id && m.v !== undefined && el('button', { class: 'fino', onclick: () => plano([{ acao: 'seguir', alvo: m.nome }]) }, 'Seguir'), mando && m.i !== J.id && el('button', { class: 'fino', onclick: () => op('expulsar', m.nome) }, 'Remover'))))) : vazio('ui_grupo', 'Junte até 5 personagens, de pessoas ou de agentes. Perto um do outro, vocês dividem experiência, ouro e saque.'),
      pode && el('div', { class: 'cartao' }, el('h3', {}, 'Convidar'), perto().slice(0, 6).map(q => el('div', { class: 'linha' }, el('button', { class: 'nome', title: 'Ver perfil', onclick: () => verPerfil(q.n) }, `${q.n} · combate ${q.l}`), el('button', { class: 'fino', onclick: () => op('convidar', q.n) }, 'Convidar'))), el('form', { class: 'acoes', onsubmit: ev => { ev.preventDefault(); const n = nomeC.value.trim(); if (n) op('convidar', n); nomeC.value = ''; nomeC.blur(); } }, nomeC, el('button', { class: 'fino forte' }, 'Convidar'))),
      membros.length ? el('div', { class: 'acoes' }, mando && el('button', { class: 'forte', onclick: () => plano([{ acao: 'ir', alvo: 'ruinas' }, { acao: 'reunir_grupo', segundos: 180 }, { acao: 'cacar', alvo: 'guardiao', quantidade: 1 }]) }, 'Marchar até o Guardião'), mando && el('button', { onclick: () => plano([{ acao: 'ir', alvo: 'picos' }, { acao: 'reunir_grupo', segundos: 180 }, { acao: 'cacar', alvo: 'soberano', quantidade: 1 }]) }, 'Marchar até o Soberano'), mando && el('button', { onclick: () => plano([{ acao: 'ir', alvo: 'fenda' }, { acao: 'reunir_grupo', segundos: 180 }, { acao: 'cacar', alvo: 'eco_sino', quantidade: 1 }]) }, 'Marchar até o Eco do Sino'), confirma('sair do grupo', 'Sair do grupo', () => op('sair'))) : null,
    ];
  }
  /** Preço sugerido: o que se pratica no mercado ou, sem negócios, um pouco acima do que a mercadora paga. */
  function sugerido(k, lado) {
    const r = J.mercado?.resumo[k] ?? {}, base = J.mundo.itens[k].preco;
    return Math.max(1, Math.round((lado === 'compra' ? r.venda ?? r.media ?? r.compra : r.compra ?? r.media ?? r.venda) ?? base * 1.4));
  }
  function mercado() {
    const d = J.mercado; if (!d) return [el('p', {}, 'Consultando preços…')];
    const soma = Object.keys(J.mundo.pericias).reduce((s, k) => s + nv(k), 0), minM = J.mundo.mercadoSomaMinima ?? 12;
    return [
      falando?.servico !== 'mercadora' && abas([['itens', 'Negociar'], ['meus', `Meus anúncios (${d.minhas.length})`], ...falando ? [] : [['iara', 'Mercadora']]], mk.aba, id => { mk.aba = id; mk.item = null; desenhar(true); }),
      !d.perto && el('p', { class: 'fraco' }, 'Você está longe da vila: dá para ver os preços, mas só se negocia lá.'),
      mk.aba !== 'iara' && soma < minM && el('p', { class: 'fraco' }, `O mercado entre jogadores libera com soma de níveis ${minM} (você está em ${soma}). Até lá, negocie com a Iara.`),
      ...{ itens: mk.item ? itemDoMercado : listaDoMercado, meus: meusAnuncios, iara: mercadora }[mk.aba](d),
    ];
  }
  const verItem = k => { mk.item = k; mk.q = null; mk.preco = null; corpo.scrollTop = 0; desenhar(true); };
  const posse = k => (J.eu.mochila[k] ?? 0) + (J.eu.cofre[k] ?? 0);
  function listaDoMercado(d) {
    const m = J.mundo, ordem = Object.keys(m.itens).sort((a, b) => nome(a).localeCompare(nome(b), 'pt-BR'));
    const vivos = ordem.filter(k => d.resumo[k]);
    return [filtro('mercado', ordem, 'Só o que eu tenho'), el('h3', { class: 'so-sem-filtro' }, 'Com movimento agora'), el('div', { class: 'lista-mercado' }, ordem.map(k => {
      const r = d.resumo[k] ?? {}, tenho = posse(k), o = [r.venda && `à venda por ${num(r.venda)}`, r.compra && `procuram a ${num(r.compra)}`].filter(Boolean).join(' · ') || 'nenhuma oferta aberta';
      return filtravel(el('button', { class: 'oferta', onclick: () => verItem(k) }, img(k), el('span', {}, el('strong', {}, nome(k)), el('span', { class: 'fraco' }, o + (tenho ? ` · você tem ${num(tenho)}` : ''))), el('span', { class: 'fraco' }, r.volume ? `média ${num(r.media)}` : '')), k, tenho > 0, !d.resumo[k]);
    })), vivos.length ? el('p', { class: 'fraco so-sem-filtro' }, 'Para negociar outro item, busque pelo nome.') : el('div', { class: 'so-sem-filtro' }, vazio('ui_mercado', 'Ninguém está negociando. Busque um item acima e faça a primeira oferta.'))];
  }
  function itemDoMercado(d) {
    const k = mk.item, e = J.eu, r = d.resumo[k] ?? {}, tenho = posse(k), compra = mk.lado === 'compra', de = lado => d.ofertas.filter(o => o.item === k && o.lado === lado);
    mk.q ??= compra ? 10 : Math.min(tenho || 1, 10); mk.preco ??= sugerido(k, mk.lado);
    const conta = el('p', { class: 'fraco' }), botao = el('button', { class: 'forte', onclick: () => { J.enviar({ t: compra ? 'encomendar' : 'anunciar', item: k, quantidade: mk.q, preco: mk.preco }); } }, compra ? 'Encomendar' : 'Anunciar');
    const contar = () => {
      const total = mk.q * mk.preco, falta = compra ? e.ouro < total : tenho < mk.q; botao.disabled = !d.perto || falta;
      conta.textContent = compra ? (falta ? `Precisa de ${num(total)} de ouro e você tem ${num(e.ouro)}.` : `Reserva ${num(total)} de ouro. O que já estiver à venda por até ${num(mk.preco)} é comprado na hora.`)
        : falta ? `Você tem ${num(tenho)}.` : `Rende ${num(total - Math.ceil(total * m5))} de ouro, já sem os 5% da vila. Quem já procura por ${num(mk.preco)} ou mais compra na hora.`;
    };
    const campo = (rotulo, chave, max) => el('label', { class: 'campo' }, rotulo, el('input', { type: 'number', min: 1, max, value: mk[chave], oninput: ev => { mk[chave] = Math.min(max, Math.max(1, Math.round(+ev.target.value) || 1)); contar(); }, onchange: ev => { ev.target.value = mk[chave]; } }));
    const m5 = 0.05, form = el('div', { class: 'cartao' }, abas([['compra', 'Quero comprar'], ['venda', 'Quero vender']], mk.lado, v => { mk.lado = v; mk.q = null; mk.preco = null; desenhar(true); }), campo('Quantidade', 'q', 2000), campo(compra ? 'Pago até' : 'Aceito a partir de', 'preco', 1_000_000), conta, el('div', {}, botao)); contar();
    const oferta = o => {
      const max = o.lado === 'venda' ? Math.min(o.q, Math.floor(e.ouro / o.preco)) : Math.min(o.q, tenho), verbo = o.lado === 'venda' ? 'Comprar' : 'Vender', b = n => el('button', { class: 'fino', disabled: !d.perto || max < n || !n, onclick: () => J.enviar({ t: 'fechar_oferta', id: o.id, quantidade: n }) }, `${verbo} ${n}`);
      return el('div', { class: 'linha' }, el('span', {}, el('strong', { class: 'preco' }, `${num(o.q)}×`, img('moeda'), num(o.preco)), el('span', { class: 'fraco' }, o.minha ? ' cada, sua' : ` cada, ${o.lado === 'venda' ? 'de' : 'para'} ${o.de}`)),
        o.minha ? el('button', { class: 'fino', onclick: () => J.enviar({ t: 'cancelar_oferta', id: o.id }) }, 'Cancelar') : el('div', { class: 'acoes junto' }, b(1), max > 1 && b(max)));
    };
    const lados = [['venda', 'À venda', 'Ninguém está vendendo.'], ['compra', 'Encomendas', 'Ninguém está procurando.']].map(([l, t, vazio]) => el('div', { class: 'cartao' }, el('h3', {}, t), de(l).length ? de(l).map(oferta) : el('p', { class: 'fraco' }, vazio)));
    return [
      el('div', {}, el('button', { class: 'fino', onclick: () => { mk.item = null; desenhar(true); } }, 'Voltar aos itens')),
      el('div', { class: 'oferta' }, img(k), el('div', {}, el('strong', {}, nome(k)), el('p', { class: 'fraco' }, `Você tem ${num(tenho)}. A mercadora paga ${num(d.precos[k])}.`)), naWiki(k, 'Wiki')),
      comparar(J, k, { num, nivelEm: nv }),
      el('p', {}, r.volume ? `Em 7 dias: média de ${num(r.media)}, último negócio a ${num(r.ultimo)}, ${num(r.volume)} ${r.volume === 1 ? 'unidade negociada' : 'unidades negociadas'}.` : 'Nenhum negócio nos últimos 7 dias.'),
      form, lados,
    ];
  }
  const prazo = ms => (ms > 129_600_000 ? `${Math.round(ms / 86_400_000)} dias` : ms > 5_400_000 ? `${Math.round(ms / 3_600_000)} horas` : 'menos de 2 horas');
  function meusAnuncios(d) {
    return [d.minhas.length ? d.minhas.map(o => el('div', { class: 'oferta' }, img(o.item), el('div', {}, el('strong', {}, `${o.lado === 'venda' ? 'Vendendo' : 'Comprando'} ${num(o.q)}× ${nome(o.item)}`), el('p', { class: 'fraco' }, `${num(o.preco)} cada${o.lado === 'compra' ? `, ${num(o.q * o.preco)} de ouro reservados` : ''}. Vence em ${prazo(o.resta)}.`)), el('button', { class: 'fino', onclick: () => J.enviar({ t: 'cancelar_oferta', id: o.id }) }, 'Cancelar'))) : vazio('ui_mercado', 'Nada aberto. Anuncie o que sobra ou encomende o que falta.', 'Negociar', () => { mk.aba = 'itens'; mk.item = null; desenhar(true); }),
      el('p', { class: 'fraco' }, 'Dá para ter 12 abertos ao mesmo tempo. O que vence volta sozinho: itens para o cofre, ouro para você.')];
  }
  function mercadora(d) {
    const e = J.eu, m = J.mundo, loja = Object.entries(m.itens).filter(([, i]) => i.loja), vendaveis = Object.entries(e.mochila);
    return [
      el('p', { class: 'fraco' }, 'Iara compra o que está na sua mochila. Quanto mais do mesmo item ela recebe, menos paga; o preço volta em alguns minutos.'),
      vendaveis.map(([k, n]) => el('div', { class: 'oferta venda' }, img(k), el('div', {}, el('strong', {}, `${nome(k)} × ${n}`), el('p', { class: 'fraco' }, d.precos[k] < 1 ? `paga 0 por unidade (cheio: ${m.itens[k].preco}) — venda mais de uma vez` : `paga cerca de ${d.precos[k]} cada${d.precos[k] < m.itens[k].preco ? ` (cheio: ${m.itens[k].preco})` : ''}`)), el('div', { class: 'acoes' }, vender(k, n, d.precos[k])))),
      el('h3', {}, 'À venda na loja'),
      loja.map(([k, i]) => el('div', { class: 'oferta' }, img(k), el('div', {}, el('strong', {}, i.nome), el('p', { class: 'fraco' }, `custa ${i.loja}`)), el('button', { class: 'fino', disabled: e.ouro < i.loja, onclick: () => plano([{ acao: 'comprar', item: k, quantidade: 1 }]) }, 'Comprar'))),
      falando && [el('h3', {}, 'Ampliar a mochila'), espacos(vendaveis.reduce((s, [, n]) => s + n, 0))],
    ].flat();
  }
  function pericias() {
    const abasDaqui = abas([['pericias', 'Perícias'], ['sessao', 'Sessão'], ['ranking', 'Ranking']], rk.aba, id => { rk.aba = id; if (id === 'ranking') buscarRanking(); desenhar(true); });
    if (rk.aba === 'ranking') return [abasDaqui, ...ranking()];
    if (rk.aba === 'sessao') return [abasDaqui, ...evolucao.painel()];
    const e = J.eu, m = J.mundo;
    return [abasDaqui, minhaPatente(), el('p', {}, `Ataque ${e.ataque} · Defesa ${e.defesa}`), Object.entries(m.pericias).map(([k, r]) => { const n = nv(k), max = n >= m.niveis.length - 1, de = m.niveis[n - 1], ate = m.niveis[n]; return el('div', { class: 'cartao' }, el('div', { class: 'linha' }, el('strong', {}, r), el('span', {}, `Nível ${n}`)), el('div', { class: 'medida' }, el('i', { style: `width:${max ? 100 : Math.min(100, (100 * (e.xp[k] - de)) / (ate - de))}%` })), el('p', { class: 'fraco' }, max ? 'Nível máximo' : `${num(e.xp[k] - de)} de ${num(ate - de)} para o nível ${n + 1}`)); }), creditos()];
  }
  function minhaPatente() {
    const ps = J.mundo.patentes, soma = Object.keys(J.mundo.pericias).reduce((s, k) => s + nv(k), 0), i = ps.findLastIndex(p => soma >= p.soma), prox = ps[i + 1];
    return el('div', { class: 'cartao' }, el('div', { class: 'linha' }, el('strong', { class: 'patente' }, ps[i].nome), el('span', {}, `soma ${soma}`)),
      prox && el('div', { class: 'medida' }, el('i', { style: `width:${(100 * (soma - ps[i].soma)) / (prox.soma - ps[i].soma)}%` })),
      el('p', { class: 'fraco' }, prox ? `${prox.nome} com soma ${prox.soma} dos níveis` : 'A maior patente do vale'));
  }

  // ----- Ranking -----
  async function buscarRanking() {
    const pedido = ++rk.pedido, chefe = !!J.mundo?.criaturas?.[rk.lista], q = new URLSearchParams({ lista: rk.lista, ...(rk.modo && !chefe ? { modo: rk.modo } : {}) });
    let dados; try { const r = await fetch('/api/ranking?' + q); dados = r.ok ? await r.json() : null; } catch { dados = null; }
    if (pedido !== rk.pedido) return; // chegou depois de trocar de lista
    rk.dados = dados; rk.falhou = !dados; if (aberto === 'pericias') desenhar();
  }
  setInterval(() => { if (!document.hidden && aberto === 'pericias' && rk.aba === 'ranking') buscarRanking(); }, 30_000);
  function ranking() {
    const m = J.mundo, d = rk.dados, chefe = !!m.criaturas[rk.lista], trocar = f => { f(); rk.dados = null; rk.falhou = false; buscarRanking(); desenhar(true); };
    const listas = [['geral', 'Geral (soma dos níveis)'], ...Object.entries(m.pericias), ...Object.entries(m.criaturas).filter(([, c]) => c.chefe).map(([k, c]) => [k, `Chefe: ${c.nome}`])];
    const pontos = p => chefe ? `${num(p.valor)} ${p.valor === 1 ? 'abate' : 'abates'}` : `${rk.lista === 'geral' ? 'soma' : 'nível'} ${p.valor} · ${num(p.xp)} xp`;
    const linha = p => el('div', { class: 'linha posicao' + (p.nome === J.nome ? ' eu' : '') }, el('button', { class: 'nome', title: 'Ver perfil', onclick: () => verPerfil(p.nome) }, `${p.pos}. ${p.nome}`), el('span', { class: 'fraco' }, pontos(p)));
    return [
      el('label', { class: 'campo' }, 'Lista', selecao(listas, rk.lista, v => trocar(() => { rk.lista = v; }))),
      !chefe && abas([['', 'Todos'], ...Object.entries(m.modos)], rk.modo, v => trocar(() => { rk.modo = v; })),
      !chefe && rk.modo && el('p', { class: 'fraco' }, 'Só a experiência ganha neste modo, contada desde que esta lista existe.'),
      !d ? el('p', { class: 'fraco' }, rk.falhou ? 'Não deu para carregar o ranking. Tentando de novo em instantes.' : 'Carregando…')
        : !d.linhas.length ? el('p', { class: 'fraco' }, 'Ninguém pontuou aqui ainda. O primeiro lugar está vago.')
        : el('div', { class: 'cartao' }, d.linhas.map(linha), d.voce && !d.linhas.some(p => p.nome === d.voce.nome) && [el('p', { class: 'fraco' }, `Você, entre ${num(d.total)}:`), linha(d.voce)]),
    ];
  }

  let destino = null, hoverLugar = null, mapaAssinatura = '', mapaBaseUsada = null;
  const NOME_ICONE = { escudo: 'Zona segura', vilarejo: 'Vilarejo', pesca: 'Pesca', minerio: 'Minério', madeira: 'Madeira', erva: 'Ervas', combate: 'Combate', chefe: 'Chefe', masmorra: 'Masmorra' };
  const icMapa = t => el('img', { class: 'ic-mapa', src: iconeMapaUrl(t), alt: '' });
  const mapaGrande = el('canvas', { role: 'img', ariaLabel: 'Mapa do vale', id: 'mapa-grande', width: 768, height: 768 });
  const fichaMapa = el('div', { class: 'mapa-info' });

  function lugarEmTile(x, y) {
    let m = null, d = 1.2;
    for (const l of J.mundo?.lugares ?? []) {
      const q = Math.hypot(l.x - x, l.y - y) / Math.max(4, l.raio);
      if (q < d) { d = q; m = l; }
    }
    return m?.id ?? null;
  }

  function atualizarFichaMapa() {
    if (!J.mundo || !J.eu) return;
    const id = hoverLugar ?? destino ?? 'vila';
    const l = J.mundo.lugares.find(q => q.id === id);
    if (!l) return;
    const info = INFO_LUGARES[l.id] ?? { icones: l.vilarejo ? ['vilarejo'] : [], resumo: l.descricao };
    const faixa = faixaNivel(l, nv('combate'));
    const badges = (info.icones ?? []).map(ic => el('span', { class: 'mapa-badge' }, icMapa(ic), NOME_ICONE[ic] ?? ic));
    const chefeMeta = info.chefe;
    let chefeLinha = null;
    if (chefeMeta) {
      const cVivo = (agenda.chefes?.() ?? []).find(c => c.tipo === chefeMeta.tipo);
      const estado = cVivo?.volta ? 'Renascendo' : cVivo?.luta ? `Em luta (${cVivo.vida}%)` : 'De pé agora';
      const icChefe = cVivo?.volta ? 'chefe_renascendo' : cVivo?.luta ? 'chefe_luta' : 'chefe';
      chefeLinha = el('div', { class: 'mapa-chefe ' + (cVivo?.volta ? 'longe' : cVivo?.luta ? 'luta' : 'vivo') },
        icMapa(icChefe), el('strong', {}, chefeMeta.nome), el('span', {}, `Nv. ${chefeMeta.nivel}, ${chefeMeta.pessoas}+ pessoas · ${estado}`));
    }
    const masmorraMeta = info.masmorra;
    const masmorraAberta = masmorraMeta && J.mundo.covil?.masmorras?.some(m => m.id === masmorraMeta.id);
    const masmorraLinha = masmorraMeta
      ? el('div', { class: 'mapa-masmorra' },
          icMapa('masmorra'),
          el('strong', {}, masmorraMeta.nome),
          el('span', {}, `${masmorraMeta.chefe} · Nv. ${masmorraMeta.nivel}+, ${masmorraMeta.pessoas} pessoas · ${masmorraAberta ? 'Aberta' : 'Em preparação'}`))
      : null;
    fichaMapa.replaceChildren(...[
      el('div', { class: 'mapa-info-topo' },
        el('strong', { class: 'mapa-info-nome' }, l.nome),
        el('span', { class: 'mapa-nivel ' + faixa.classe }, faixa.texto)),
      badges.length ? el('div', { class: 'mapa-badges' }, badges) : null,
      chefeLinha,
      masmorraLinha,
      el('p', { class: 'fraco' }, info.resumo),
    ].filter(Boolean));
  }

  mapaGrande.addEventListener('pointermove', ev => {
    if (ev.pointerType !== 'mouse' || !J.mundo) return;
    const r = mapaGrande.getBoundingClientRect(), n = J.mundo.lado;
    const x = Math.min(n - 1, Math.max(0, Math.floor(((ev.clientX - r.left) / r.width) * n)));
    const y = Math.min(n - 1, Math.max(0, Math.floor(((ev.clientY - r.top) / r.height) * n)));
    const achado = lugarEmTile(x, y);
    if (achado !== hoverLugar) { hoverLugar = achado; atualizarFichaMapa(); pintarMapa(); }
  });
  mapaGrande.addEventListener('pointerleave', () => {
    if (hoverLugar !== null) { hoverLugar = null; atualizarFichaMapa(); pintarMapa(); }
  });
  mapaGrande.addEventListener('click', ev => {
    const r = mapaGrande.getBoundingClientRect(), n = J.mundo.lado;
    const x = Math.min(n - 1, Math.max(0, Math.floor(((ev.clientX - r.left) / r.width) * n)));
    const y = Math.min(n - 1, Math.max(0, Math.floor(((ev.clientY - r.top) / r.height) * n)));
    const clicado = lugarEmTile(x, y);
    if (clicado) { destino = clicado; atualizarFichaMapa(); }
    if (J.enviar({ t: 'ir', x, y })) { J.irPara(x, y); pintarMapa(); }
  });

  /** O laço do jogo chama a cada 200 ms: só redesenha quando algo visível realmente muda. */
  function pintarMapa() {
    if (aberto !== 'mapa') { mapaAssinatura = ''; return; }
    const base = J.garantirMapaBase?.() ?? J.mapaBase ?? J.minimapa;
    if (!base) return;
    const eu = J.ent.get(J.id), ecoAtivo = !!J.eu && agenteNoComando(J.eu);
    const grupo = J.grupo.membros.filter(m => m.i !== J.id);
    const chefes = agenda.chefes?.() ?? [];
    const desafios = J.meusDesafios?.() ?? [];
    const masmorras = J.mundo.covil?.masmorras ?? [];
    const sinais = J.mundo.estruturas.map(sinalDe).join('');
    const sig = JSON.stringify([
      mapaGrande.clientWidth, eu?.px, eu?.py, ecoAtivo,
      J.destino?.x, J.destino?.y, destino, hoverLugar, nv('combate'),
      grupo.map(m => [m.x, m.y, m.nome]),
      J.ocorrencias.map(o => [o.id, o.estado]),
      chefes.map(c => [c.tipo, c.x, c.y, c.luta, c.volta, c.vida]),
      desafios.map(d => [d.id, d.x, d.y]),
      masmorras.map(m => m.id),
      sinais,
    ]);
    if (sig === mapaAssinatura && base === mapaBaseUsada) return;
    mapaAssinatura = sig; mapaBaseUsada = base;
    const W = base.width || J.mundo.lado * 4;
    if (mapaGrande.width !== W || mapaGrande.height !== W) {
      mapaGrande.width = W;
      mapaGrande.height = W;
    }
    const g = mapaGrande.getContext('2d');
    g.imageSmoothingEnabled = false;
    g.drawImage(base, 0, 0, W, W);
    desenharSobreposicaoMapa(g, {
      lado: J.mundo.lado,
      lugares: J.mundo.lugares,
      estruturas: J.mundo.estruturas,
      eu,
      destino: J.destino,
      ecoAtivo,
      grupo,
      ocorrencias: J.ocorrencias,
      chefes,
      desafios,
      masmorras,
      sinalDe,
      nivelCombate: nv('combate'),
      selecionado: destino,
      hover: hoverLugar,
      escalaCss: W / (mapaGrande.clientWidth || W),
      modeloEvento: o => ev.modelo(o),
      eventoEmCurso: o => ev.emCurso(o),
      eventoInscrito: o => ev.inscrito(o),
    });
  }
  function mapa() {
    const l = [...J.mundo.lugares].sort((a, b) => a.nome.localeCompare(b.nome));
    destino ??= 'vila';
    if (!l.some(q => q.id === destino)) destino = l[0].id;
    atualizarFichaMapa();
    pintarMapa();
    const legendaItens = [
      ['img', 'voce', 'Você'],
      ['img', 'eco', 'Eco'],
      ['img', 'destino', 'Destino'],
      ['img', 'grupo', 'Grupo'],
      ['img', 'escudo', 'Zona segura'],
      ['img', 'vilarejo', 'Vilarejo'],
      ['img', 'chefe', 'Chefe'],
      ...(J.mundo.covil ? [['img', 'masmorra', 'Masmorra']] : []),
      ['img', 'pesca', 'Pesca'],
      ['img', 'minerio', 'Minério'],
      ['img', 'madeira', 'Madeira'],
      ['img', 'erva', 'Ervas'],
      ['txt', 'nova', '!', 'Missão nova'],
      ['txt', 'pronta', '?', 'Entregar'],
      ...(J.mundo.eventos ? [['img', 'evento', 'Evento']] : []),
    ];
    return [mapaGrande, el('div', { class: 'ir-para' },
      fichaMapa,
      el('p', { class: 'fraco' }, 'Toque em um ponto do mapa para caminhar até lá, ou escolha um lugar.'),
      el('div', { class: 'acoes' },
        el('label', { class: 'junto' }, 'Ir para ', selecao(l.map(q => [q.id, q.nome + (q.vilarejo ? ' (seguro)' : ` (Nv. ${q.nivel})`)]), destino, v => { destino = v; atualizarFichaMapa(); pintarMapa(); })),
        el('button', { class: 'forte', onclick: () => { const q = l.find(o => o.id === destino); if (q && plano([{ acao: 'ir', alvo: destino }])) J.irPara(q.x, q.y); } }, 'Ir')),
      el('ul', { class: 'legenda', ariaLabel: 'Legenda do mapa' },
        legendaItens.map(item => item[0] === 'img'
          ? el('li', {}, icMapa(item[1]), item[2])
          : el('li', {}, el('i', { class: item[1], ariaHidden: 'true' }, item[2]), item[3]))))];
  }

  // ----- conversa -----
  function linha(onde, ...f) { const r = $(onde), fim = r.scrollHeight - r.scrollTop - r.clientHeight < 30; r.append(el('p', {}, ...f)); while (r.children.length > 120) r.firstChild.remove(); if (fim || r.hidden) r.scrollTop = r.scrollHeight; }
  const chat = m => { linha('#chat', m.grupo ? el('b', { class: 'gr' }, '[Grupo] ') : '', el('b', { class: m.agente ? 'ag' : '', title: m.agente ? 'Escrito por um agente de IA' : '' }, m.de + (m.agente ? ' (IA)' : '')), ': ' + m.texto); if (m.de !== J.nome && $('#chat').hidden && performance.now() - entrouEm > 1500) { naoLidas++; pintarConversa(); } };
  const diario = m => linha('#diario', el('time', {}, hora(m.em)), m.texto);
  function boasVindas(a) {
    if (!a) return; const min = Math.round((Date.now() - a.desde) / 60000), itens = Object.entries(a.itens), xp = Object.entries(a.xp), comidos = Object.entries(a.comidos ?? {});
    for (const t of a.avisos ?? []) diario({ em: Date.now(), texto: t });
    if (!itens.length && !xp.length && !a.ouro && !a.mortes) { if (a.avisos?.length) J.avisar(a.avisos.at(-1)); return; }
    const dur = min < 60 ? min + ' min' : (min / 60).toFixed(1).replace('.', ',') + ' h';
    let gasto = ''; const p = [...itens.map(([k, n]) => `${n}× ${nome(k)}`), ...xp.map(([k, n]) => `${n} de experiência em ${J.mundo.pericias[k]}`)]; if (a.ouro > 0) p.push(`${a.ouro} de ouro`); if (a.ouro < 0) gasto = ` Gastou ${-a.ouro} de ouro.`; if (comidos.length) gasto += ` Comeu ${comidos.map(([k, n]) => `${n}× ${nome(k)}`).join(', ')}.`; if (a.mortes) p.push(`${a.mortes} queda(s)`);
    const t = `Enquanto você esteve fora (${dur}), ${p.length ? `seu Eco trouxe: ${p.join(', ')}` : 'seu Eco trabalhou'}.${gasto}`; diario({ em: Date.now(), texto: t });
    const r = [];
    if (itens.length === 1) r.push(`${num(itens[0][1])}× ${nome(itens[0][0])}`);
    else if (itens.length > 1) r.push(`${num(itens.reduce((s, [, n]) => s + n, 0))} itens`);
    if (xp.length === 1) r.push(`+${num(xp[0][1])} XP (${J.mundo.pericias[xp[0][0]]})`);
    else if (xp.length > 1) r.push(`+${num(xp.reduce((s, [, n]) => s + n, 0))} XP`);
    if (a.ouro > 0) r.push(`+${num(a.ouro)} ouro`); else if (a.ouro < 0) r.push(`-${num(-a.ouro)} ouro`);
    if (a.mortes) r.push(`${a.mortes} ${a.mortes === 1 ? 'queda' : 'quedas'}`);
    J.avisar(r.length ? `Eco (${dur}): ${r.join(' · ')}.` : `Eco trabalhou por ${dur}.`, 'bom');
  }
  let focoEm = 0;
  function aoVoltarFoco(forcar = false) {
    if (document.hidden || !J.id) return;
    const t = performance.now(); if (!forcar && t - focoEm < 500) return; focoEm = t;
    if (aberto === 'mercado') J.enviar({ t: 'mercado' });
    else if (aberto === 'perfil') pedirPerfil();
    else if (aberto === 'pericias' && rk.aba === 'ranking') buscarRanking();
    else if (aberto === 'grupo' || aberto === 'contratos') desenhar();
    else if (aberto === 'mapa') pintarMapa();
    if (forcar) { ev.aoVoltarFoco?.(); cq.aoVoltarFoco?.(); agenda.pintar(); }
  }
  document.addEventListener('visibilitychange', () => aoVoltarFoco());
  return { ensinar, seguirMissao, jornada, planos,
    jornadaChegou: m => { jornada.chegou(m); if (J.eu) jornada.pintar(emBossLuta()); if (aberto === 'eco' && abaEco === 'guia') desenhar(); }, licoesChegaram: m => { jornada.licoes(m); if (aberto === 'eco' && abaEco === 'guia') desenhar(); },
    sessaoChegou: m => { J.sessao = m.s; if (!J.mundo || !J.eu) return; evolucao.pintar(); if (aberto === 'pericias' && rk.aba === 'sessao') desenhar(); },
    novoPersonagem: () => { J.sessao = null; jornada.esquecer(); planos.fechar(); }, ev, agenda, aoVoltarFoco, ligarEventos, andou, rotaChegou, comer, pintarHud, fecharMais, agenteJoga: () => !!J.eu && agenteNoComando(J.eu), atalhos: () => comLetras, nivelEm: nv, sairDoCampo, vendeu: () => { if (aberto === 'mercado') J.enviar({ t: 'mercado' }); }, conversar, atendente, sinalDe, pintarMapa, verPerfil, perfilChegou, falar, falou, limparConversa: () => { $('#chat').replaceChildren(); $('#diario').replaceChildren(); naoLidas = 0; entrouEm = performance.now(); pintarConversa(); }, grupoMudou, canalGrupo: () => noGrupo, abrir, fechar, atualizar, chat, diario, boasVindas, redesenhar: id => { if (aberto === id) { assinatura = ''; desenhar(true); } }, atalho: t => { const m = MENU.find(q => q[2] === t); if (m && !botoes[m[0]].hidden) alternar(m[0]); }, conquistas: cq, conquistasChegaram: m => { cq.chegou(m); atualizar(); } };
}
