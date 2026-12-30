// Rascunho de plano: a pessoa monta ou recebe uma sequência, ajusta os passos e lê a conferência do servidor antes de começar.
import { el } from './dom.js';

const TIPO = { impossivel: ['pior', 'Impede'], interrompe: ['pior', 'Para no meio'], condicional: ['destaque', 'Depende'], risco: ['destaque', 'Risco'] };
const COM_QUANTIDADE = { coletar: 500, cacar: 500, fabricar: 500, comprar: 500, retirar: 500 };

export function criarPlanos(J, { img, num, nome, nivelEm, selecao, abrirEco, soltarFoco, redesenhar }) {
  let r = null, n = 0, relogio = 0, vista = null; // r: o rascunho; vista: o que a resposta do servidor atualiza sem refazer a tela
  let novo = { acao: 'coletar', alvo: 'pinheiro', quantidade: 10 };
  const copiar = p => JSON.parse(JSON.stringify(p)), inteiro = (v, max) => Math.min(max, Math.max(1, Math.round(+v) || 1));

  /** Abre o rascunho no painel Eco. `breve`: passa na frente do plano em andamento, que volta depois. */
  function conferir(plano, { breve = false, nome: titulo = plano.nome ?? '' } = {}) {
    const { passos, repetir = 1, nome: _, ...extras } = copiar(plano);
    r = { passos, repetir, extras, nome: titulo, breve: breve && repetir !== 0, previa: null, versao: (r?.versao ?? 0) + 1, falhou: false };
    pedir(0); soltarFoco(); abrirEco();
  }
  const montar = () => ({ ...r.extras, passos: r.passos, repetir: r.repetir, ...(r.nome.trim() ? { nome: r.nome.trim() } : {}) });
  /** Pede a conferência. O atraso junta as mudanças de quem está digitando. */
  function pedir(espera = 350) {
    if (!r) return; r.pedido = ++n; r.previa = null; r.falhou = false; pintarPrevia();
    clearTimeout(relogio); if (!r.passos.length) return;
    const este = r.pedido;
    relogio = setTimeout(() => { if (r?.pedido !== este) return; if (!J.enviar({ t: 'conferir_plano', n: este, plano: montar() })) { r.falhou = true; pintarPrevia(); } }, espera);
  }
  function chegou(m) { if (!r || m.n !== r.pedido) return; r.previa = m; pintarPrevia(); }
  const mudou = () => { r.versao++; vista = null; pedir(); redesenhar(); }; // as linhas da tela antiga já não batem com os passos
  function fechar() { r = null; vista = null; clearTimeout(relogio); }

  /** Texto do passo enquanto a conferência não chega. */
  function dizer(p) {
    const m = J.mundo, q = p.quantidade ? `${num(p.quantidade)}× ` : '', i = p.item ? nome(p.item) : 'recursos e materiais';
    return { coletar: () => `Coletar ${q}${nome(m.recursos[p.alvo]?.item)}`, cacar: () => `Caçar ${q}${m.criaturas[p.alvo]?.nome}`, fabricar: () => `Fabricar ${q}${i}`, comprar: () => `Comprar ${q}${i}`, vender: () => `Vender ${q}${i}`, depositar: () => `Depositar ${q}${i}`, retirar: () => `Retirar ${q}${i}`, equipar: () => `Equipar ${i}`, consertar: () => 'Consertar o equipamento', entregar_contratos: () => `Entregar no quadro em ${m.lugares.find(l => l.id === (p.alvo ?? 'vila'))?.nome}`, ir: () => `Ir até ${m.lugares.find(l => l.id === p.alvo)?.nome ?? `(${p.x}, ${p.y})`}` }[p.acao]?.() ?? p.acao;
  }
  const aviso = a => el('p', { class: 'aviso-passo' }, el('strong', { class: TIPO[a.tipo]?.[0] ?? 'fraco' }, `${TIPO[a.tipo]?.[1] ?? 'Atenção'}: `), a.texto.replace(/^Passo \d+ \([^)]*\): /, '').replace(/^./, c => c.toUpperCase()));

  /** Atualiza só o que depende da conferência: quem está num campo não perde o cursor. */
  function pintarPrevia() {
    if (!vista?.resumo.isConnected || !r) return; const v = r.previa;
    vista.linhas.forEach((l, i) => { const p = v?.passos[i]; l.texto.textContent = p?.texto ?? dizer(r.passos[i]); l.tempo.textContent = p?.tempo ?? ''; l.avisos.replaceChildren(...(v?.avisos ?? []).filter(a => a.passo === i + 1).map(aviso)); });
    vista.comecar.disabled = !v?.pode; vista.comecar.textContent = r.breve && J.eu.plano ? 'Fazer agora' : 'Começar';
    vista.status.replaceChildren(...situacao(v).flat(Infinity).filter(Boolean));
    vista.resumo.replaceChildren(...resumo(v).flat(Infinity).filter(Boolean));
  }
  /** A linha de situação, presa no rodapé do painel. */
  function situacao(v) {
    if (!r.passos.length) return [el('p', {}, 'Adicione pelo menos um passo.')];
    if (!v) return [el('p', { class: 'fraco' }, r.falhou ? 'Sem conexão: não deu para conferir.' : 'Conferindo…')];
    const outros = v.avisos.filter(a => a.tipo !== 'impossivel').length;
    return [el('p', {}, el('strong', { class: v.pode ? 'melhor' : 'pior' }, v.pode ? (outros ? `Pode começar, com ${outros} ${outros === 1 ? 'aviso' : 'avisos'}.` : 'Pode começar.') : 'Assim não dá para começar.'))];
  }
  /** Os detalhes da conferência, que rolam com o resto do painel. */
  function resumo(v) {
    if (!r.passos.length) return [];
    if (!v) return [r.falhou && el('button', { class: 'fino', onclick: () => pedir(0) }, 'Tentar de novo')];
    const g = v.ganho, m = J.mundo, ganhos = [...Object.entries(g.xp).map(([k, q]) => `${num(q)} de experiência em ${m.pericias[k]}`), ...Object.entries(g.itens).filter(([, q]) => q > 0).map(([k, q]) => `${num(q)}× ${nome(k)}`), g.ouro > 0 && `${num(g.ouro)} de ouro`].filter(Boolean);
    const gastos = [...Object.entries(g.itens).filter(([, q]) => q < 0).map(([k, q]) => `${num(-q)}× ${nome(k)}`), g.ouro < 0 && `${num(-g.ouro)} de ouro`].filter(Boolean);
    const atual = v.substitui === 'sem nome' ? 'O plano atual' : `“${v.substitui}”`;
    return [
      v.avisos.filter(a => !a.passo).map(aviso),
      v.passos.length > 0 && [el('p', {}, r.repetir === 0 ? `Cada volta: ${v.volta}. Roda até você parar.` : `Tempo: ${v.total}.`), r.repetir > 1 && el('p', { class: 'fraco' }, `Cada volta: ${v.volta}.`)],
      ganhos.length > 0 && el('p', {}, `Em média, rende ${v.escopo === 'volta' ? 'por volta' : 'ao todo'}: ${ganhos.join(', ')}.`), gastos.length > 0 && el('p', {}, `Gasta ${v.escopo === 'volta' ? 'por volta' : 'ao todo'}: ${gastos.join(', ')}.`),
      v.substitui && el('p', { class: 'fraco' }, r.breve ? `${atual} espera e volta quando este terminar.` : `Entra no lugar ${v.substitui === 'sem nome' ? 'do plano atual' : `de ${atual}`}, ${v.interrompe === 'pausado' ? 'que está em pausa' : 'que está em andamento'}.`),
      v.premissas.length > 0 && el('details', {}, el('summary', { class: 'fraco' }, 'Como a previsão é feita'), v.premissas.map(t => el('p', { class: 'fraco' }, t))),
    ];
  }
  function comecar() {
    if (!r?.previa?.pode) return;
    if (!J.enviar({ t: 'plano', conferido: true, ...(r.breve ? { breve: true } : {}), plano: montar() })) return;
    fechar(); soltarFoco(); redesenhar();
  }

  // ----- novo passo -----
  const porNivel = o => Object.entries(o).sort((a, b) => a[1].nivel - b[1].nivel);
  function alvos(acao) {
    const m = J.mundo;
    return { coletar: () => porNivel(m.recursos).map(([k, q]) => [k, `${q.nome} (${m.pericias[q.pericia]} ${q.nivel})`, nivelEm(q.pericia) < q.nivel]), cacar: () => porNivel(m.criaturas).map(([k, q]) => [k, `${q.nome} (nível ${q.nivel})`]),
      fabricar: () => porNivel(m.receitas).map(([k, q]) => [k, `${nome(k)} (Ofício ${q.nivel})`, nivelEm('oficio') < q.nivel]), comprar: () => Object.entries(m.itens).filter(([, q]) => q.loja).map(([k, q]) => [k, `${q.nome} (${q.loja} de ouro)`]),
      vender: () => [['', 'Recursos e materiais'], ...Object.keys(m.itens).filter(k => J.eu.mochila[k] || J.eu.cofre[k] || r.passos.some(p => p.item === k || m.recursos[p.alvo]?.item === k)).map(k => [k, nome(k)])], entregar_contratos: () => m.lugares.filter(l => l.id === 'vila' || l.vilarejo).map(l => [l.id, l.nome]), ir: () => m.lugares.map(l => [l.id, l.nome]) }[acao]?.() ?? null;
  }
  const ACOES = [['coletar', 'Coletar'], ['cacar', 'Caçar'], ['fabricar', 'Fabricar'], ['depositar', 'Guardar no cofre'], ['vender', 'Vender'], ['comprar', 'Comprar'], ['entregar_contratos', 'Entregar contratos'], ['consertar', 'Consertar'], ['ir', 'Ir a um lugar']];
  const usaItem = a => a === 'fabricar' || a === 'comprar' || a === 'vender';
  function passoNovo() {
    const l = alvos(novo.acao); if (l && !l.some(a => a[0] === novo.alvo && !a[2])) novo.alvo = l.find(a => !a[2])?.[0];
    const p = { acao: novo.acao }; if (l && novo.alvo && !(novo.acao === 'entregar_contratos' && novo.alvo === 'vila')) p[usaItem(novo.acao) ? 'item' : 'alvo'] = novo.alvo;
    if (COM_QUANTIDADE[novo.acao]) p.quantidade = novo.quantidade; return p;
  }
  function formNovo() {
    const l = alvos(novo.acao); passoNovo();
    return el('details', { class: 'novo-passo', open: !!novo.aberto, ontoggle: ev => { novo.aberto = ev.target.open; } }, el('summary', {}, 'Adicionar passo'),
      el('label', { class: 'campo' }, 'Ação', selecao(ACOES, novo.acao, v => { novo.acao = v; r.versao++; redesenhar(); })), l && el('label', { class: 'campo' }, 'Alvo', selecao(l, novo.alvo, v => { novo.alvo = v; })),
      COM_QUANTIDADE[novo.acao] && el('label', { class: 'campo' }, 'Quantidade', el('input', { type: 'number', min: 1, max: 500, value: novo.quantidade, oninput: ev => { novo.quantidade = inteiro(ev.target.value, 500); }, onchange: ev => { ev.target.value = novo.quantidade; } })),
      el('div', {}, el('button', { class: 'fino', disabled: r.passos.length >= 30, onclick: () => { r.passos.push(passoNovo()); mudou(); } }, 'Adicionar')));
  }

  /** A tela do rascunho. */
  function painel() {
    const e = J.eu, linhas = r.passos.map((p, i) => {
      const v = { texto: el('strong', {}, dizer(p)), tempo: el('span', { class: 'fraco' }), avisos: el('div', { class: 'avisos-passo' }) }, max = COM_QUANTIDADE[p.acao];
      const troca = d => () => { const [q] = r.passos.splice(i, 1); r.passos.splice(i + d, 0, q); mudou(); };
      v.li = el('li', { class: 'cartao' }, el('div', { class: 'passo-dito' }, v.texto, v.tempo), v.avisos, el('div', { class: 'acoes' },
        max && el('label', { class: 'junto' }, 'Quantidade ', el('input', { type: 'number', min: 1, max, value: p.quantidade ?? 1, ariaLabel: `Quantidade do passo ${i + 1}`, oninput: ev => { p.quantidade = inteiro(ev.target.value, max); pedir(); }, onchange: ev => { ev.target.value = p.quantidade; } })),
        el('button', { class: 'fino', disabled: !i, ariaLabel: `Subir o passo ${i + 1}`, title: 'Subir', onclick: troca(-1) }, '↑'), el('button', { class: 'fino', disabled: i === r.passos.length - 1, ariaLabel: `Descer o passo ${i + 1}`, title: 'Descer', onclick: troca(1) }, '↓'),
        el('button', { class: 'fino', ariaLabel: `Remover o passo ${i + 1}`, onclick: () => { r.passos.splice(i, 1); mudou(); } }, 'Remover')));
      return v;
    });
    const salvar = el('button', { onclick: () => { const t = r.nome.trim(); if (!t) return campoNome.focus(); if (J.enviar({ t: 'grimorio', op: 'salvar', nome: t, plano: montar() })) J.avisar(`“${t}” está no grimório.`, 'bom'); } }, 'Salvar');
    const campoNome = el('input', { value: r.nome, maxLength: 40, placeholder: 'Nome do plano', ariaLabel: 'Nome do plano', oninput: ev => { r.nome = ev.target.value; } });
    const sem = r.repetir === 0;
    // A situação e o botão de começar ficam no rodapé do painel, sempre à vista; o resto rola em cima.
    vista = { linhas, status: el('div', { class: 'previa-status', role: 'status' }), resumo: el('div', { class: 'cartao previa-plano' }), comecar: el('button', { class: 'eco', onclick: comecar }, 'Começar') };
    const partes = [
      el('div', { class: 'linha' }, el('h3', {}, 'Conferir plano'), el('button', { class: 'fino', onclick: () => { fechar(); soltarFoco(); redesenhar(); } }, 'Voltar')), campoNome,
      el('ol', { class: 'passos-plano' }, linhas.map(l => l.li)), formNovo(),
      el('div', { class: 'cartao' }, el('label', { class: 'chave' }, el('input', { type: 'checkbox', checked: sem, onchange: ev => { r.repetir = ev.target.checked ? 0 : 1; if (!r.repetir) r.breve = false; mudou(); } }), 'Repetir até eu parar'),
        !sem && el('label', { class: 'campo' }, 'Voltas', el('input', { type: 'number', min: 1, max: 1000, value: r.repetir, oninput: ev => { r.repetir = inteiro(ev.target.value, 1000); pedir(); }, onchange: ev => { ev.target.value = r.repetir; } })),
        e.plano && !sem && el('label', { class: 'chave' }, el('input', { type: 'checkbox', checked: r.breve, onchange: ev => { r.breve = ev.target.checked; pintarPrevia(); } }), 'Fazer agora e voltar ao plano atual depois')),
      vista.resumo,
      el('div', { class: 'detalhe previa-pe' }, vista.status, el('div', { class: 'acoes' }, vista.comecar, salvar)),
    ];
    queueMicrotask(pintarPrevia); return partes;
  }

  // ----- modelos -----
  /** Pontos de partida. Caçar, coletar e fabricar levam ao formulário; entregar e reparar já saem prontos. */
  function modelos(rot, escolher) {
    const e = J.eu, prontos = Object.entries(e.quadros).filter(([id, q]) => q.pronta || e.contratos.some(c => c.quadro === id && c.aceito && c.pronto)).map(([id]) => id);
    const b = (icone, rotulo, f, props = {}) => el('button', { type: 'button', onclick: f, ...props }, img(icone), el('span', {}, rotulo));
    const tipo = (t, icone, rotulo) => b(icone, rotulo, () => escolher(t), { ariaPressed: String(rot.tipo === t) });
    return el('div', { class: 'modelos', role: 'group', ariaLabel: 'Modelos de plano' }, tipo('cacar', 'espada_ferro', 'Caçar'), tipo('coletar', 'machado_ferro', 'Coletar'), tipo('fabricar', 'ui_oficio', 'Fabricar'),
      b('ui_contratos', 'Entregar', () => conferir({ passos: (prontos.length ? prontos : ['vila']).map(id => ({ acao: 'entregar_contratos', ...(id === 'vila' ? {} : { alvo: id }) })), repetir: 1 }, { breve: true, nome: 'Entregar contratos' }), { title: prontos.length ? `Pronto em ${prontos.length} ${prontos.length === 1 ? 'quadro' : 'quadros'}` : 'Nada pronto agora' }),
      b('moeda', 'Reparar', () => conferir({ passos: [{ acao: 'consertar' }], repetir: 1 }, { breve: true, nome: 'Consertar equipamento' }), { title: e.conserto ? `Custa ${num(e.conserto)} de ouro` : 'Nada gasto' }));
  }
  return { conferir, chegou, painel, modelos, fechar, aberto: () => !!r, dados: () => r && [r.versao, !!J.eu.plano, r.repetir === 0] };
}
