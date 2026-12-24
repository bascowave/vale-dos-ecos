// Painéis da interface. Todo texto entra por textContent: nada vindo de jogadores vira HTML.
import { iconeUrl } from './pintura.js';

const $ = s => document.querySelector(s);
export function el(tag, props = {}, ...filhos) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(props)) if (k === 'class') e.className = v; else if (k === 'style') e.style.cssText = v; else if (k.startsWith('on')) e.addEventListener(k.slice(2), v); else if (k.startsWith('aria')) e.setAttribute('aria-' + k.slice(4).toLowerCase(), v); else e[k] = v;
  e.append(...filhos.flat().filter(f => f !== null && f !== undefined && f !== false)); return e;
}
const img = id => el('img', { class: 'ic', src: iconeUrl(id), alt: '' });
const hora = t => new Date(t).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' });
const MENU = [['eco', 'Eco', 'e'], ['mochila', 'Mochila', 'i'], ['oficio', 'Ofício', 'o'], ['contratos', 'Contratos', 'c'], ['grupo', 'Grupo', 'g'], ['mercado', 'Mercado', 'k'], ['pericias', 'Perícias', 'p'], ['mapa', 'Mapa', 'm']];

// Crédito exigido pela licença (veja NOTICE): precisa continuar visível em versões modificadas.
const fora = (href, texto) => el('a', { href, target: '_blank', rel: 'noopener' }, texto);
const creditos = () => el('p', { class: 'creditos' }, 'Baseado em ', fora('https://github.com/bascowave/vale-dos-ecos', 'Vale dos Ecos'), ', de bascowave. ', fora('/codigo', 'Código-fonte'), ' sob AGPL-3.0, sem garantia.');

// Seção da wiki que cada painel abre.
const naWiki = (k, texto) => el('a', { class: 'wiki', href: `/wiki#/item/${k}`, target: '_blank', rel: 'noopener', title: 'Abre a wiki em outra aba' }, texto);
const WIKI = { mochila: 'materiais', oficio: 'equipamentos', contratos: 'bestiario', mercado: 'materiais', mapa: 'lugares' };

export function criarPaineis(J) {
  let aberto = null, sel = null, abaEco = 'rotina', assinatura = '', ultimoPlano = '';
  // O formulário de rotina guarda a escolha entre redesenhos.
  const rot = { tipo: 'coletar', alvo: 'pinheiro', quantidade: 20, depois: 'depositar', repetir: true, consertar: true };
  const corpo = $('#painel-corpo'), nome = i => J.mundo.itens[i]?.nome ?? i;
  const plano = (passos, extra = {}) => J.enviar({ t: 'plano', plano: { passos, repetir: 1, ...extra } });
  const nivel = xp => { let n = 1; while (n < J.mundo.niveis.length - 1 && xp >= J.mundo.niveis[n]) n++; return n; };
  const nv = p => nivel(J.eu.xp[p]);

  for (const [id, rotulo, tecla] of MENU) $('#menu').append(el('button', { class: id === 'eco' ? 'eco' : '', onclick: () => alternar(id), ariaPressed: 'false', title: `Tecla ${tecla.toUpperCase()}` }, rotulo, el('kbd', {}, tecla.toUpperCase())));
  $('#fechar').addEventListener('click', fechar);
  // Ao entrar, o servidor reenvia as últimas falas: `entrouEm` evita contá-las como não lidas.
  // A conversa fica recolhida até ser chamada. `rapida`: aberta pelo Enter, recolhe sozinha depois do envio ou do Esc.
  const abasConversa = [...document.querySelectorAll('[data-aba]')];
  let abaConversa = 'chat', conversaAberta = localStorage.getItem('vale.conversa') === 'aberta', rapida = false, naoLidas = 0, entrouEm = 0;
  function pintarConversa() {
    $('#conversa').classList.toggle('min', !conversaAberta);
    for (const b of abasConversa) { const id = b.dataset.aba, s = conversaAberta && id === abaConversa, r = $('#' + id); b.setAttribute('aria-pressed', s); if (s && r.hidden) { r.hidden = false; r.scrollTop = r.scrollHeight; } else r.hidden = !s; }
    if (conversaAberta && abaConversa === 'chat') naoLidas = 0;
    const n = $('#nao-lidas'); n.hidden = !naoLidas; n.textContent = naoLidas > 99 ? '99+' : naoLidas; n.setAttribute('aria-label', `${naoLidas} não lidas`);
  }
  function mostrarConversa(abrir, aba = abaConversa) { conversaAberta = abrir; abaConversa = aba; rapida = false; localStorage.setItem('vale.conversa', abrir ? 'aberta' : 'recolhida'); pintarConversa(); }
  for (const b of abasConversa) b.addEventListener('click', () => mostrarConversa(!(conversaAberta && abaConversa === b.dataset.aba), b.dataset.aba));
  $('#minimizar').addEventListener('click', () => mostrarConversa(false));
  function falar() { if (!conversaAberta) { conversaAberta = rapida = true; } abaConversa = 'chat'; pintarConversa(); $('#fala').focus(); }
  function falou() { $('#fala').blur(); if (rapida) { conversaAberta = rapida = false; pintarConversa(); } }
  pintarConversa();
  $('#c-botao').addEventListener('click', () => { const e = J.eu; if (e.assumido || e.plano?.situacao === 'pausado') J.enviar({ t: 'devolver' }); else J.enviar({ t: 'parar' }); });

  let noGrupo = false;
  $('#canal').addEventListener('click', () => { noGrupo = !noGrupo; pintarCanal(); $('#fala').focus(); });
  function pintarCanal() { const b = $('#canal'); b.textContent = noGrupo ? 'Grupo' : 'Vale'; b.className = 'fino' + (noGrupo ? ' grupo' : ''); $('#fala').placeholder = noGrupo ? 'Enter para falar com o grupo' : 'Enter para falar com o vale'; }
  /** Quadro lateral, aviso de convite e canal do chat. */
  function grupoMudou() {
    const { membros, lider, convites } = J.grupo, outros = membros.filter(m => m.i !== J.id), q = $('#equipe'); q.hidden = !outros.length;
    q.replaceChildren(...outros.map(m => el('div', { class: m.v === undefined ? 'ausente' : '' }, el('div', { class: 'linha' }, el('strong', { class: 'q-' + m.c }, m.nome + (m.i === lider ? ' · lidera' : '')), el('span', { class: 'fraco peq' }, m.v === undefined ? 'fora do vale' : m.v <= 0 ? 'caiu' : J.mundo && Math.max(Math.abs(m.x - (J.ent.get(J.id)?.x ?? m.x)), Math.abs(m.y - (J.ent.get(J.id)?.y ?? m.y))) > 20 ? 'longe' : `combate ${m.l}`)), el('div', { class: 'barra vida', role: 'img', ariaLabel: `Vida ${m.v ?? 0} de ${m.m ?? 0}` }, el('i', { style: `width:${m.m ? (100 * Math.max(0, m.v)) / m.m : 0}%` })))));
    $('#canal').hidden = !membros.length; if (!membros.length && noGrupo) { noGrupo = false; pintarCanal(); }
    $('#menu').children[MENU.findIndex(m => m[0] === 'grupo')].classList.toggle('novo', convites.length > 0 && aberto !== 'grupo');
    if (aberto === 'grupo') desenhar();
  }

  // Quem está por perto muda sem que nada do próprio personagem mude.
  setInterval(() => { if (aberto === 'grupo') desenhar(); }, 1000);

  function marcar() { [...$('#menu').children].forEach((b, i) => b.setAttribute('aria-pressed', MENU[i][0] === aberto)); }
  function abrir(id) { if (!id) return; aberto = id; sel = null; assinatura = ''; if (id === 'mercado') J.enviar({ t: 'mercado' }); $('#painel').hidden = false; $('#ajuda').href = `/wiki#/${WIKI[id] ?? ''}`; $('#painel').classList.toggle('largo', id === 'mapa'); marcar(); corpo.scrollTop = 0; desenhar(); }
  function fechar() { aberto = null; $('#painel').hidden = true; marcar(); }
  const alternar = id => (aberto === id ? fechar() : abrir(id));

  function atualizar() {
    const e = J.eu; if (!e || !J.mundo) return;
    const [bv, bx] = document.querySelectorAll('#ficha .barra'), n = nv('combate'), de = J.mundo.niveis[n - 1], ate = J.mundo.niveis[n];
    bv.firstElementChild.style.width = (100 * e.vida) / e.vidaMax + '%'; bv.lastElementChild.textContent = `${e.vida} / ${e.vidaMax}`; bv.setAttribute('aria-label', `Vida ${e.vida} de ${e.vidaMax}`);
    bx.firstElementChild.style.width = Math.min(100, (100 * (e.xp.combate - de)) / (ate - de)) + '%'; bx.setAttribute('aria-label', 'Experiência de combate'); $('#f-nivel').textContent = `Combate ${n}`; $('#f-ouro').textContent = `${e.ouro} de ouro`;
    comando(e); if (aberto) desenhar();
  }

  function comando(e) {
    const p = e.plano, ag = !e.assumido && (p?.origem === 'agente' || (e.agenteVivo && !p)), botao = $('#c-botao');
    $('#comando').classList.toggle('eco', ag); const pausado = p?.situacao === 'pausado';
    $('#c-quem').textContent = e.assumido ? 'Você, no lugar do agente' : ag ? 'Seu agente de IA' : p ? (pausado ? 'Você (rotina em pausa)' : 'Sua rotina') : 'Você';
    botao.hidden = !p && !e.assumido; botao.textContent = e.assumido ? 'Devolver' : pausado ? 'Retomar' : 'Parar'; botao.className = 'fino ' + (e.assumido || pausado ? 'eco' : '');
    $('#c-intencao').textContent = e.fuga ? 'Vida baixa: recuando para a vila.' : ag && e.pensamento ? `“${e.pensamento}”` : '';
    const chave = JSON.stringify(p && [p.indice, p.feito, p.volta, p.situacao, p.passos.length, p.passos[0]?.texto]); if (chave === ultimoPlano) return; ultimoPlano = chave;
    const l = $('#c-passos'); l.replaceChildren(...(p ? p.passos.map((s, i) => el('li', { class: i < p.indice ? 'feito' : i === p.indice ? 'agora' : '' }, s.texto + (i === p.indice && s.q ? ` · ${p.feito}/${s.q}` : ''))) : []));
    if (p && p.repetir !== 1) l.append(el('li', {}, `Volta ${p.volta + 1}${p.repetir ? ` de ${p.repetir}` : ', sem fim'}`));
    const agora = l.querySelector('.agora'); if (agora) l.scrollTop = agora.offsetTop - l.offsetTop - 40;
  }

  // Redesenha só quando os dados do painel mudam, e nunca enquanto se digita nele.
  function desenhar(forcar) {
    if (!aberto || !J.eu) return; const e = J.eu;
    const dados = { eco: [abaEco, e.grimorio, e.instintos, e.agente, J.chaveNova, J.temChave, !!e.plano, e.agenteVivo, forcar && Math.random()], mochila: [sel, e.conserto, e.mochila, e.cofre, e.equipado, e.espacos, e.ouro >= e.alforje], oficio: [e.mochila, e.cofre, e.xp.oficio, Object.values(J.mundo.receitas).filter(r => (r.ouro ?? 0) <= e.ouro).length], grupo: [J.grupo.lider, J.grupo.convites, J.grupo.membros.map(m => [m.i, m.l, m.c, J.lugarDe(m.x, m.y)?.nome]), perto().map(q => q.i)], contratos: [e.contratos.map(c => [c.id, c.feito, c.pronto, Math.ceil(c.espera / 60)]), e.dicas], mercado: [J.mercado, e.mochila, e.cofre, e.ouro], pericias: [e.xp, e.ataque, e.defesa], mapa: [Math.floor(performance.now() / 1000)] }[aberto];
    const s = aberto + JSON.stringify(dados); if (s === assinatura) return;
    if (!forcar && corpo.contains(document.activeElement) && /INPUT|SELECT/.test(document.activeElement.tagName)) return;
    assinatura = s; $('#painel h2').textContent = MENU.find(m => m[0] === aberto)[1]; const rolo = corpo.scrollTop; corpo.replaceChildren(...PAINEIS[aberto]().flat().filter(Boolean)); corpo.scrollTop = rolo;
  }
  const abas = (l, atual, f) => el('div', { class: 'abas' }, l.map(([id, r]) => el('button', { ariaPressed: String(id === atual), onclick: () => f(id) }, r)));

  const PAINEIS = {
    eco: () => [abas([['rotina', 'Rotinas'], ['agente', 'Agente de IA'], ['instintos', 'Instintos']], abaEco, id => { abaEco = id; desenhar(true); }), { rotina, agente, instintos }[abaEco]()],
    mochila, oficio, contratos, grupo, mercado, pericias, mapa,
  };

  // ----- Eco -----
  const selecao = (ops, valor, f) => el('select', { onchange: ev => f(ev.target.value) }, ops.map(([v, r, d]) => el('option', { value: v, selected: v === valor, disabled: !!d }, r)));
  function rotina() {
    const m = J.mundo, coleta = rot.tipo === 'coletar', mudar = () => desenhar(true);
    const alvos = coleta ? Object.entries(m.recursos).map(([k, r]) => [k, `${r.nome} (${m.pericias[r.pericia]} ${r.nivel})`, nv(r.pericia) < r.nivel]) : Object.entries(m.criaturas).map(([k, c]) => [k, `${c.nome} (nível ${c.nivel})`]);
    if (!alvos.some(a => a[0] === rot.alvo && !a[2])) rot.alvo = alvos[0][0];
    const uso = coleta ? Object.entries(m.receitas).filter(([, r]) => m.recursos[rot.alvo].item in r.ingredientes && nv('oficio') >= r.nivel && Object.keys(r.ingredientes).length === 1) : [];
    const depois = [['depositar', 'Guardar no cofre'], ['vender', 'Vender para a mercadora'], ...uso.map(([k]) => ['fab:' + k, `Fabricar ${nome(k)} e vender`])]; if (!depois.some(d => d[0] === rot.depois)) rot.depois = 'depositar';
    const montar = () => {
      const passos = [{ acao: rot.tipo, alvo: rot.alvo, quantidade: rot.quantidade }];
      if (rot.depois.startsWith('fab:')) { const k = rot.depois.slice(4), n = Math.max(1, Math.floor(rot.quantidade / m.receitas[k].ingredientes[m.recursos[rot.alvo].item])); passos.push({ acao: 'fabricar', item: k, quantidade: n }, { acao: 'vender', item: k }); } else passos.push({ acao: rot.depois });
      if (rot.consertar) passos.push({ acao: 'consertar' });
      return { passos, repetir: rot.repetir ? 0 : 1 };
    };
    const g = Object.entries(J.eu.grimorio), nomeSalvo = el('input', { placeholder: 'Nome para salvar', maxLength: 40, ariaLabel: 'Nome da rotina' });
    return [
      el('p', { class: 'fraco' }, 'Seu Eco repete a tarefa sozinho, mesmo com o jogo fechado. Andar ou clicar no mapa pausa a rotina.'),
      el('div', { class: 'cartao' },
        el('label', { class: 'campo' }, 'Atividade', selecao([['coletar', 'Coletar'], ['cacar', 'Caçar']], rot.tipo, v => { rot.tipo = v; mudar(); })),
        el('label', { class: 'campo' }, 'Alvo', selecao(alvos, rot.alvo, v => { rot.alvo = v; mudar(); })),
        el('label', { class: 'campo' }, 'Quantidade', el('input', { type: 'number', min: 1, max: 500, value: rot.quantidade, onchange: ev => { rot.quantidade = Math.min(500, Math.max(1, Math.round(+ev.target.value) || 1)); ev.target.value = rot.quantidade; } })),
        el('label', { class: 'campo' }, 'Depois', selecao(depois, rot.depois, v => { rot.depois = v; })),
        el('label', { class: 'chave' }, el('input', { type: 'checkbox', checked: rot.consertar, onchange: ev => { rot.consertar = ev.target.checked; } }), 'Consertar o equipamento quando gastar'),
        el('label', { class: 'chave' }, el('input', { type: 'checkbox', checked: rot.repetir, onchange: ev => { rot.repetir = ev.target.checked; } }), 'Repetir até eu parar'),
        el('div', { class: 'acoes' }, el('button', { class: 'forte', onclick: () => { document.activeElement.blur(); J.enviar({ t: 'plano', plano: montar() }); } }, 'Começar'), nomeSalvo, el('button', { onclick: () => { const n = nomeSalvo.value.trim(); if (!n) return nomeSalvo.focus(); nomeSalvo.blur(); J.enviar({ t: 'grimorio', op: 'salvar', nome: n, plano: { ...montar(), nome: n } }); } }, 'Salvar'))),
      el('h3', {}, 'Grimório'), g.length ? g.map(([n, p]) => el('div', { class: 'cartao' }, el('div', { class: 'linha' }, el('strong', {}, n), el('div', { class: 'acoes' }, el('button', { class: 'fino', onclick: () => J.enviar({ t: 'plano', plano: { ...p, nome: n } }) }, 'Executar'), el('button', { class: 'fino', onclick: () => J.enviar({ t: 'grimorio', op: 'apagar', nome: n }) }, 'Apagar'))), el('p', { class: 'fraco' }, `${p.passos.length} passo(s)${p.repetir === 0 ? ', sem fim' : p.repetir > 1 ? `, ${p.repetir} voltas` : ''}`))) : el('p', { class: 'fraco' }, 'Nada salvo ainda. Planos que seu agente guardar também aparecem aqui.'),
    ];
  }
  function agente() {
    const url = location.origin + '/mcp', k = J.chaveNova || 'SUA_CHAVE', copiar = t => el('button', { class: 'fino', onclick: async ev => { try { await navigator.clipboard.writeText(t); ev.target.textContent = 'Copiado'; } catch { ev.target.textContent = 'Selecione e copie'; } } }, 'Copiar');
    const cmd = `claude mcp add --transport http vale-dos-ecos ${url} --header "Authorization: Bearer ${k}"`;
    return [
      el('p', {}, J.eu.agenteVivo ? 'Seu agente está conectado e jogando.' : 'Conecte um agente de IA por MCP e ele joga este personagem: planeja, coleta, luta e negocia. Você assiste e assume quando quiser.'),
      el('label', { class: 'chave' }, el('input', { type: 'checkbox', checked: J.eu.agente, onchange: ev => { J.enviar({ t: 'agente', sim: ev.target.checked }); ev.target.blur(); } }), el('span', {}, 'Permitir que o agente controle o personagem')),
      el('div', { class: 'cartao' }, el('h3', {}, '1. Chave do agente'), J.chaveNova ? [el('pre', {}, J.chaveNova), el('p', { class: 'fraco' }, 'Copie agora: ela não será mostrada de novo. Quem tem a chave joga com o seu personagem.'), el('div', {}, copiar(J.chaveNova))] : el('p', {}, J.temChave ? 'Você já tem uma chave ativa. Gerar outra desliga a anterior.' : 'Ainda não há chave.'),
        el('div', { class: 'acoes' }, el('button', { class: 'eco', onclick: async () => { try { J.chaveNova = (await J.api('/api/chave')).chave; J.temChave = true; desenhar(true); } catch (x) { J.avisar(x.message, 'ruim'); } } }, J.temChave ? 'Gerar outra' : 'Gerar chave'), J.temChave && el('button', { onclick: async () => { try { await J.api('/api/chave/revogar'); J.temChave = false; J.chaveNova = ''; desenhar(true); } catch (x) { J.avisar(x.message, 'ruim'); } } }, 'Revogar'))),
      el('div', { class: 'cartao' }, el('h3', {}, '2. Conecte'), el('p', {}, 'No Claude Code, rode no terminal:'), el('pre', {}, cmd), el('div', {}, copiar(cmd)), el('p', { class: 'fraco' }, `Em outro cliente MCP, use o endereço ${url} (Streamable HTTP) com o cabeçalho Authorization: Bearer e a chave. Para o Claude Desktop, veja o README.`)),
      el('div', { class: 'cartao' }, el('h3', {}, '3. Peça'), el('p', {}, '“Jogue no Vale dos Ecos: junte cobre, faça uma espada melhor e cumpra meus contratos.”')),
    ];
  }
  function instintos() {
    const i = { ...J.eu.instintos }, mandar = () => J.enviar({ t: 'instintos', instintos: i });
    const faixa = (rotulo, k, max) => { const v = el('strong', {}, i[k] ? i[k] + '%' : 'nunca'); return el('label', { class: 'cartao' }, el('span', { class: 'linha' }, rotulo, v), el('input', { type: 'range', min: 0, max, step: 5, value: i[k], oninput: ev => { i[k] = +ev.target.value; v.textContent = i[k] ? i[k] + '%' : 'nunca'; }, onchange: ev => { mandar(); ev.target.blur(); } })); };
    return [el('p', { class: 'fraco' }, 'Reações automáticas durante rotinas e planos do agente.'), faixa('Comer quando a vida cair abaixo de', 'curar_abaixo', 95), faixa('Recuar para a vila abaixo de', 'fugir_abaixo', 90),
      el('label', { class: 'cartao' }, 'Quando a mochila encher', selecao([['depositar', 'Guardar no cofre e voltar'], ['vender', 'Vender tudo e voltar'], ['parar', 'Parar o plano']], i.mochila_cheia, v => { i.mochila_cheia = v; mandar(); document.activeElement.blur(); })),
      el('label', { class: 'chave' }, el('input', { type: 'checkbox', checked: i.revidar, onchange: ev => { i.revidar = ev.target.checked; mandar(); ev.target.blur(); } }), 'Revidar quando for atacado'),
      el('label', { class: 'chave' }, el('input', { type: 'checkbox', checked: i.esquivar, onchange: ev => { i.esquivar = ev.target.checked; mandar(); ev.target.blur(); } }), 'Sair dos golpes anunciados no chão')];
  }

  // ----- Mochila -----
  function mochila() {
    const e = J.eu, m = J.mundo, total = Object.values(e.mochila).reduce((a, b) => a + b, 0);
    const vaga = (k, n, onde) => el('button', { class: 'vaga' + (sel?.k === k && sel.onde === onde ? ' sel' : ''), title: nome(k), ariaLabel: `${nome(k)}, ${n}`, onclick: () => { sel = sel?.k === k && sel.onde === onde ? null : { k, onde }; desenhar(); } }, img(k), n > 1 ? el('span', {}, n) : null);
    const detalhe = () => {
      if (!sel) return null; const { k, onde } = sel, i = m.itens[k], n = (onde === 'cofre' ? e.cofre : onde === 'eq' ? (Object.values(e.equipado).includes(k) ? { [k]: 1 } : {}) : e.mochila)[k]; if (!n) return null;
      const info = [i.cura && `Cura ${i.cura}`, i.antidoto && 'Corta veneno', i.ataque && `Ataque ${i.ataque}`, i.defesa && `Defesa ${i.defesa}`, i.rapidez && `Coleta ${Math.round(i.rapidez * 100)}% mais rápida`, i.nivel && `Exige nível ${i.nivel}`, e.desgaste[k] >= 1 && `${Math.floor(e.desgaste[k])}% gasto${e.desgaste[k] >= 100 ? ': rende metade' : ''}`].filter(Boolean).join(' · ');
      const b = (r, f, c = '') => el('button', { class: 'fino ' + c, onclick: f }, r);
      return el('div', { class: 'cartao' }, el('div', { class: 'acoes' }, img(k), el('strong', {}, `${nome(k)}${n > 1 ? ` × ${n}` : ''}`), naWiki(k, 'Ver na wiki')), info && el('p', { class: 'fraco' }, info),
        el('div', { class: 'acoes' }, onde === 'mochila' ? [i.cura && b('Comer', () => J.enviar({ t: 'comer', item: k }), 'forte'), i.slot && b('Equipar', () => J.enviar({ t: 'equipar', item: k }), 'forte'), b('Guardar', () => plano([{ acao: 'depositar', item: k }])), b('Vender', () => plano([{ acao: 'vender', item: k }]))] : onde === 'cofre' ? [b('Retirar 1', () => plano([{ acao: 'retirar', item: k, quantidade: 1 }])), n > 1 && b(`Retirar ${Math.min(n, 60)}`, () => plano([{ acao: 'retirar', item: k, quantidade: Math.min(n, 60) }]))] : null));
    };
    const eq = Object.values(e.equipado), cofre = Object.entries(e.cofre);
    return [el('h3', {}, 'Equipado'), el('div', { class: 'grade' }, eq.map(k => vaga(k, 1, 'eq'))), e.conserto > 0 && el('div', {}, el('button', { class: 'fino' + (eq.some(k => e.desgaste[k] >= 60) ? ' forte' : ''), disabled: e.ouro < 1, onclick: () => plano([{ acao: 'consertar' }]) }, `Consertar equipamento por ${e.conserto} de ouro`)), el('div', { class: 'linha' }, el('h3', {}, `Mochila ${total}/${e.espacos}`), el('button', { class: 'fino', disabled: !total, onclick: () => plano([{ acao: 'depositar' }]) }, 'Guardar recursos')), total ? el('div', { class: 'grade' }, Object.entries(e.mochila).map(([k, n]) => vaga(k, n, 'mochila'))) : el('p', { class: 'fraco' }, 'Vazia.'), detalhe(), e.alforje && el('div', {}, el('button', { class: 'fino', disabled: e.ouro < e.alforje, onclick: () => plano([{ acao: 'ampliar_mochila' }]) }, `Ampliar mochila (+20) por ${e.alforje} de ouro`)), el('h3', {}, 'Cofre da vila'), cofre.length ? el('div', { class: 'grade' }, cofre.map(([k, n]) => vaga(k, n, 'cofre'))) : el('p', { class: 'fraco' }, 'Vazio. O que você guardar fica seguro aqui.')];
  }

  function oficio() {
    const e = J.eu, m = J.mundo, n = nv('oficio'), tem = k => (e.mochila[k] ?? 0) + (e.cofre[k] ?? 0);
    const max = r => Math.min(...Object.entries(r.ingredientes).map(([k, q]) => Math.floor(tem(k) / q)));
    return [el('p', { class: 'fraco' }, `Ofício nível ${n}. Os materiais podem estar na mochila ou no cofre; o personagem busca sozinho.`), Object.entries(m.receitas).sort((a, b) => a[1].nivel - b[1].nivel).map(([k, r]) => {
      const pode = n >= r.nivel, q = Math.min(max(r), r.ouro ? Math.floor(e.ouro / r.ouro) : Infinity);
      return el('div', { class: 'cartao' + (pode && q ? ' pronto' : ''), style: pode ? '' : 'opacity:.6' }, el('div', { class: 'linha' }, el('div', { class: 'acoes' }, img(k), el('strong', {}, naWiki(k, nome(k)))), pode ? el('div', { class: 'acoes' }, el('button', { class: 'fino', disabled: !q, onclick: () => plano([{ acao: 'fabricar', item: k, quantidade: 1 }]) }, 'Fazer 1'), q > 1 && el('button', { class: 'fino', onclick: () => plano([{ acao: 'fabricar', item: k, quantidade: Math.min(q, 50) }]) }, `Fazer ${Math.min(q, 50)}`)) : el('span', {}, `Nível ${r.nivel}`)), el('p', { class: 'fraco' }, Object.entries(r.ingredientes).map(([i, x]) => `${nome(i)} ${tem(i)}/${x}`).concat(r.ouro ? `Taxa: ${r.ouro} de ouro` : []).join(' · ')));
    })];
  }
  function contratos() {
    const e = J.eu, algum = e.contratos.some(c => c.pronto);
    return [e.contratos.map(c => c.espera ? el('div', { class: 'cartao' }, el('p', { class: 'fraco' }, `Vaga em renovação: contrato novo em ${Math.ceil(c.espera / 60)} min.`)) : el('div', { class: 'cartao' + (c.pronto ? ' pronto' : '') }, el('div', { class: 'linha' }, el('strong', {}, c.tipo === 'cacar' ? `Caçar ${c.quantidade}× ${J.mundo.criaturas[c.alvo].nome}` : `Entregar ${c.quantidade}× ${nome(c.alvo)}`), el('span', {}, `${c.feito}/${c.quantidade}`)), el('div', { class: 'medida' }, el('i', { style: `width:${(100 * c.feito) / c.quantidade}%` })), el('div', { class: 'linha' }, el('p', { class: 'fraco' }, `${c.ouro} de ouro e ${c.xp} de experiência em ${J.mundo.pericias[c.pericia]}`), !c.pronto && el('button', { class: 'fino', onclick: () => { const r = Object.keys(J.mundo.recursos).find(q => J.mundo.recursos[q].item === c.alvo); plano([{ acao: c.tipo === 'cacar' ? 'cacar' : 'coletar', alvo: c.tipo === 'cacar' ? c.alvo : r, quantidade: c.quantidade - c.feito }, { acao: 'entregar_contratos' }]); } }, 'Mandar o Eco')))),
      el('button', { class: 'forte', disabled: !algum, onclick: () => plano([{ acao: 'entregar_contratos' }]) }, 'Entregar os prontos'), e.dicas.length ? el('div', { class: 'cartao' }, el('h3', {}, 'Dá para fazer agora'), e.dicas.map(d => el('p', {}, d.replace(/\b[a-z]+(_[a-z]+)+\b/g, k => (J.mundo.itens[k] ? nome(k) : k.replaceAll('_', ' ')))))) : null];
  }
  const perto = () => [...J.ent.values()].filter(q => q.k === 'j' && q.i !== J.id && q.c !== 'm' && !J.grupo.membros.some(m => m.i === q.i));
  function grupo() {
    const { membros, lider, convites } = J.grupo, mando = lider === J.id, op = (o, nome) => J.enviar({ t: 'grupo', op: o, ...(nome ? { nome } : {}) }), NOME = { h: 'jogando', r: 'em rotina', a: 'agente de IA' };
    const nomeC = el('input', { placeholder: 'Nome do personagem', maxLength: 16, ariaLabel: 'Nome de quem convidar', style: 'flex:1' });
    const pode = !membros.length || (mando && membros.length < 5);
    return [
      convites.map(n => el('div', { class: 'cartao pronto' }, el('strong', {}, `${n} convidou você`), el('div', { class: 'acoes' }, el('button', { class: 'fino forte', disabled: membros.length > 0, onclick: () => op('aceitar', n) }, 'Aceitar'), el('button', { class: 'fino', onclick: () => op('recusar', n) }, 'Recusar')))),
      membros.length ? membros.map(m => el('div', { class: 'cartao' }, el('div', { class: 'linha' }, el('strong', { class: 'q-' + m.c }, m.nome + (m.i === J.id ? ' (você)' : '')), el('span', { class: 'fraco' }, m.i === lider ? 'lidera' : '')), el('div', { class: 'linha' }, el('p', { class: 'fraco' }, m.v === undefined ? 'Fora do vale' : `Combate ${m.l} · ${NOME[m.c] ?? ''} · ${J.lugarDe(m.x, m.y)?.nome ?? 'Campo aberto'}`), el('div', { class: 'acoes junto' }, m.i !== J.id && m.v !== undefined && el('button', { class: 'fino', onclick: () => plano([{ acao: 'seguir', alvo: m.nome }]) }, 'Seguir'), mando && m.i !== J.id && el('button', { class: 'fino', onclick: () => op('expulsar', m.nome) }, 'Remover'))))) : el('p', { class: 'fraco' }, 'Junte até 5 personagens, de pessoas ou de agentes. Perto um do outro, vocês dividem experiência, ouro e saque.'),
      pode && el('div', { class: 'cartao' }, el('h3', {}, 'Convidar'), perto().slice(0, 6).map(q => el('div', { class: 'linha' }, el('span', {}, `${q.n} · combate ${q.l}`), el('button', { class: 'fino', onclick: () => op('convidar', q.n) }, 'Convidar'))), el('form', { class: 'acoes', onsubmit: ev => { ev.preventDefault(); const n = nomeC.value.trim(); if (n) op('convidar', n); nomeC.value = ''; nomeC.blur(); } }, nomeC, el('button', { class: 'fino forte' }, 'Convidar'))),
      membros.length ? el('div', { class: 'acoes' }, mando && el('button', { class: 'forte', onclick: () => plano([{ acao: 'ir', alvo: 'ruinas' }, { acao: 'reunir_grupo', segundos: 180 }, { acao: 'cacar', alvo: 'guardiao', quantidade: 1 }]) }, 'Marchar até o Guardião'), mando && el('button', { onclick: () => plano([{ acao: 'ir', alvo: 'picos' }, { acao: 'reunir_grupo', segundos: 180 }, { acao: 'cacar', alvo: 'soberano', quantidade: 1 }]) }, 'Marchar até o Soberano'), el('button', { onclick: () => op('sair') }, 'Sair do grupo')) : null,
    ];
  }
  function mercado() {
    const d = J.mercado, e = J.eu, m = J.mundo; if (!d) return [el('p', {}, 'Consultando preços…')];
    const loja = Object.entries(m.itens).filter(([, i]) => i.loja), posse = {}; for (const c of [e.mochila, e.cofre]) for (const k in c) posse[k] = (posse[k] ?? 0) + c[k];
    const itens = Object.keys(posse), q = el('input', { type: 'number', min: 1, value: 1, ariaLabel: 'Quantidade' }), pr = el('input', { type: 'number', min: 1, value: itens[0] ? Math.ceil(m.itens[itens[0]].preco * 1.5) : 1, ariaLabel: 'Preço por unidade' });
    const s = selecao(itens.map(k => [k, `${nome(k)} (${posse[k]})`]), itens[0], v => { pr.value = Math.ceil(m.itens[v].preco * 1.5); q.value = Math.min(posse[v], 10); }); s.setAttribute('aria-label', 'Item para anunciar');
    const vendaveis = Object.entries(e.mochila);
    return [
      el('h3', {}, 'Ofertas de jogadores'), d.ofertas.length ? d.ofertas.map(o => el('div', { class: 'oferta' }, img(o.item), el('div', {}, el('strong', {}, `${nome(o.item)} × ${o.q}`), el('p', { class: 'fraco' }, `${o.preco} cada, de ${o.de}`)), o.minha ? el('button', { class: 'fino', onclick: () => J.enviar({ t: 'cancelar_oferta', id: o.id }) }, 'Cancelar') : el('div', { class: 'acoes' }, el('button', { class: 'fino', disabled: e.ouro < o.preco, onclick: () => J.enviar({ t: 'comprar_oferta', id: o.id, quantidade: 1 }) }, 'Comprar 1'), o.q > 1 && el('button', { class: 'fino', disabled: e.ouro < o.preco * o.q, onclick: () => J.enviar({ t: 'comprar_oferta', id: o.id, quantidade: o.q }) }, 'Tudo')))) : el('p', { class: 'fraco' }, 'Nenhuma oferta agora.'),
      itens.length ? el('div', { class: 'cartao' }, el('h3', {}, 'Anunciar'), s, el('div', { class: 'acoes' }, q, 'un. a', pr, 'cada', el('button', { class: 'fino forte', onclick: () => { document.activeElement.blur(); J.enviar({ t: 'anunciar', item: s.value, quantidade: +q.value || 1, preco: +pr.value || 1 }); } }, 'Anunciar')), el('p', { class: 'fraco' }, 'Na venda, 5% ficam com a vila. É preciso estar nela para negociar.')) : null,
      el('h3', {}, 'Iara, a mercadora'), el('p', { class: 'fraco' }, 'Quanto mais do mesmo item ela recebe, menos paga. O preço volta em alguns minutos.'),
      vendaveis.map(([k, n]) => el('div', { class: 'oferta' }, img(k), el('div', {}, el('strong', {}, `${nome(k)} × ${n}`), el('p', { class: 'fraco' }, `paga ${d.precos[k]}${d.precos[k] < m.itens[k].preco ? ` (cheio: ${m.itens[k].preco})` : ''}`)), el('button', { class: 'fino', onclick: () => { plano([{ acao: 'vender', item: k }]); setTimeout(() => J.enviar({ t: 'mercado' }), 4000); } }, 'Vender'))),
      loja.map(([k, i]) => el('div', { class: 'oferta' }, img(k), el('div', {}, el('strong', {}, i.nome), el('p', { class: 'fraco' }, `custa ${i.loja}`)), el('button', { class: 'fino', disabled: e.ouro < i.loja, onclick: () => plano([{ acao: 'comprar', item: k, quantidade: 1 }]) }, 'Comprar'))),
    ];
  }
  function pericias() {
    const e = J.eu, m = J.mundo, corpoRank = el('div', { class: 'cartao' }, el('h3', {}, 'Maiores do vale'), el('p', { class: 'fraco' }, 'Carregando…'));
    fetch('/api/ranking').then(r => r.json()).then(l => corpoRank.replaceChildren(el('h3', {}, 'Maiores do vale'), ...l.slice(0, 10).map((r, i) => el('div', { class: 'linha' }, el('span', {}, `${i + 1}. ${r.nome}`), el('span', { class: 'fraco' }, `soma ${r.total}`))))).catch(() => {});
    return [el('p', {}, `Ataque ${e.ataque} · Defesa ${e.defesa}`), Object.entries(m.pericias).map(([k, r]) => { const n = nv(k), de = m.niveis[n - 1], ate = m.niveis[n]; return el('div', { class: 'cartao' }, el('div', { class: 'linha' }, el('strong', {}, r), el('span', {}, `Nível ${n}`)), el('div', { class: 'medida' }, el('i', { style: `width:${Math.min(100, (100 * (e.xp[k] - de)) / (ate - de))}%` })), el('p', { class: 'fraco' }, `${e.xp[k]} / ${ate}`)); }), corpoRank, el('div', {}, el('button', { onclick: () => J.sair() }, 'Sair da conta')), creditos()];
  }
  function mapa() {
    const c = el('canvas', { id: 'mapa-grande', width: 640, height: 640 }), g = c.getContext('2d'), eu = J.ent.get(J.id); g.imageSmoothingEnabled = false; g.drawImage(J.minimapa, 0, 0, 640, 640);
    for (const l of J.mundo.lugares) { g.textAlign = 'center'; g.lineWidth = 5; g.lineJoin = 'round'; g.strokeStyle = '#2a1b33'; for (const [s, y, f] of [[l.nome, 0, '700 19px Texto'], [`nível ${l.nivel}`, 17, '700 15px Texto']]) { g.font = f; g.strokeText(s, l.x * 4, l.y * 4 + y); g.fillStyle = y ? '#fdf1d8' : '#ffd27a'; g.fillText(s, l.x * 4, l.y * 4 + y); } }
    if (eu) { g.fillStyle = '#2a1b33'; g.fillRect(eu.x * 4 - 7, eu.y * 4 - 7, 15, 15); g.fillStyle = '#ffd27a'; g.fillRect(eu.x * 4 - 4, eu.y * 4 - 4, 9, 9); }
    c.addEventListener('click', ev => { const r = c.getBoundingClientRect(); J.enviar({ t: 'ir', x: Math.min(159, Math.floor(((ev.clientX - r.left) / r.width) * 160)), y: Math.min(159, Math.floor(((ev.clientY - r.top) / r.height) * 160)) }); });
    return [c, el('p', { class: 'fraco' }, 'Clique em um ponto do mapa para caminhar até lá.')];
  }

  // ----- conversa -----
  function linha(onde, ...f) { const r = $(onde), fim = r.scrollHeight - r.scrollTop - r.clientHeight < 30; r.append(el('p', {}, ...f)); while (r.children.length > 120) r.firstChild.remove(); if (fim || r.hidden) r.scrollTop = r.scrollHeight; }
  const chat = m => { linha('#chat', m.grupo ? el('b', { class: 'gr' }, '[Grupo] ') : '', el('b', { class: m.agente ? 'ag' : '', title: m.agente ? 'Escrito por um agente de IA' : '' }, m.de + (m.agente ? ' (IA)' : '')), ': ' + m.texto); if (m.de !== J.nome && $('#chat').hidden && performance.now() - entrouEm > 1500) { naoLidas++; pintarConversa(); } };
  const diario = m => linha('#diario', el('time', {}, hora(m.em)), m.texto);
  function boasVindas(a) {
    if (!a) return; const min = Math.round((Date.now() - a.desde) / 60000), itens = Object.entries(a.itens), xp = Object.entries(a.xp); if (!itens.length && !xp.length && !a.ouro && !a.mortes) return;
    const p = [...itens.map(([k, n]) => `${n}× ${nome(k)}`), ...xp.map(([k, n]) => `${n} de experiência em ${J.mundo.pericias[k]}`)]; if (a.ouro) p.push(`${a.ouro} de ouro`); if (a.mortes) p.push(`${a.mortes} queda(s)`);
    const t = `Enquanto você esteve fora (${min < 60 ? min + ' min' : (min / 60).toFixed(1).replace('.', ',') + ' h'}), seu Eco trouxe: ${p.join(', ')}.`; diario({ em: Date.now(), texto: t }); J.avisar(t, 'bom');
  }
  return { falar, falou, limparConversa: () => { $('#chat').replaceChildren(); $('#diario').replaceChildren(); naoLidas = 0; entrouEm = performance.now(); pintarConversa(); }, grupoMudou, canalGrupo: () => noGrupo, abrir, fechar, atualizar, chat, diario, boasVindas, redesenhar: id => { if (aberto === id) { assinatura = ''; desenhar(true); } }, atalho: t => { const m = MENU.find(q => q[2] === t); if (m) alternar(m[0]); } };
}
