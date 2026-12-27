// Página /moderacao: alertas, relatos, jogadores e chat do vale, para quem tem o cargo. Usa a sessão do jogo.
import { el } from './dom.js';
import { pedir } from './sessao.js';

const raiz = document.querySelector('#moderacao');
const hora = t => new Date(t).toLocaleString('pt-BR', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' });
const num = n => n.toLocaleString('pt-BR'), sinal = n => (n > 0 ? '+' : '') + num(n);
const MODO = { h: 'Manual', r: 'Rotina', a: 'Agente' }, TIPO = { bug: 'Bug', conduta: 'Conduta', economia: 'Economia', sugestao: 'Sugestão' }, GRAVIDADE = { alta: 'Alta', media: 'Média', baixa: 'Baixa' };
const etiqueta = x => el('span', { class: 'etiqueta ' + x.gravidade }, `${TIPO[x.tipo]} · ${GRAVIDADE[x.gravidade]}`);
const lista = (itens, vazio) => (itens.length ? el('ul', {}, itens) : el('p', { class: 'vazio' }, vazio));
const secao = (titulo, ...resto) => el('section', {}, el('h2', {}, titulo), ...resto);

let resolvidos = false, pedido = 0;
const aviso = el('p', { role: 'status', class: 'aviso' }), dados = el('div');

async function carregar() {
  const n = ++pedido;
  const r = await fetch('/api/moderacao' + (resolvidos ? '?resolvidos=1' : '')).catch(() => null);
  if (n !== pedido) return;
  if (r?.status === 401 || r?.status === 404) {
    clearInterval(relogio);
    raiz.replaceChildren(el('h1', {}, 'Moderação'), el('p', {}, r.status === 401 ? 'Entre no jogo com a conta de moderador e volte aqui.' : 'Esta conta não tem o cargo de moderador.'), el('a', { href: '/' }, 'Ir para o jogo'));
    return;
  }
  if (!r?.ok) { aviso.textContent = 'Não deu para atualizar. Tentando de novo em instantes.'; return; }
  const d = await r.json(); aviso.textContent = 'Atualizado às ' + new Date().toLocaleTimeString('pt-BR'); desenhar(d);
}

function desenhar(d) {
  const abertos = new Set([...dados.querySelectorAll('details[open]')].map(x => x.dataset.id));
  dados.replaceChildren(
    secao('Alertas', lista(d.alertas.map(a => el('li', {}, etiqueta(a), ' ', el('strong', {}, a.jogador), ' ', a.texto)), 'Nada fora do normal agora.')),
    secao(resolvidos ? 'Relatos resolvidos' : 'Relatos abertos',
      el('button', { type: 'button', onclick: () => { resolvidos = !resolvidos; carregar(); } }, resolvidos ? 'Ver abertos' : 'Ver resolvidos'),
      lista(d.relatos.map(relato), resolvidos ? 'Nenhum relato resolvido.' : 'Nenhum relato aberto.')),
    d.erros.length ? secao('Erros do servidor', lista(d.erros.toReversed().map(e => el('li', {}, `${hora(e.t)} em ${e.onde}: ${e.texto}`)))) : '', // replaceChildren escreveria "false"
    secao(`Jogadores no vale (${d.jogadores.length})`, d.jogadores.length ? el('div', { class: 'larga' }, el('table', {},
      el('thead', {}, el('tr', {}, ['Nome', 'Modo', 'Combate', 'Ouro', 'Onde', 'XP na última hora', 'Ouro na última hora', 'Fazendo'].map(t => el('th', {}, t)))),
      el('tbody', {}, d.jogadores.map(j => el('tr', {}, [j.nome, MODO[j.controle] ?? '', num(j.combate), num(j.ouro), `${j.lugar} (${j.x}, ${j.y})`, sinal(j.xpHora), sinal(j.ouroHora), j.fazendo].map(t => el('td', {}, t))))))) : el('p', { class: 'vazio' }, 'Ninguém no vale.')),
    secao('Chat do vale', lista(d.falas.toReversed().map(f => el('li', {}, el('time', {}, hora(f.t)), ' ', el('strong', {}, f.de + (f.agente ? ' (agente)' : '')), ' ', f.texto)), 'Ninguém falou nas últimas 24 horas.')));
  for (const x of dados.querySelectorAll('details')) x.open = abertos.has(x.dataset.id);

  function relato(r) {
    const contexto = r.contexto && el('details', {}, el('summary', {}, 'O que o servidor anotou'), el('pre', {}, r.contexto));
    if (contexto) contexto.dataset.id = r.id;
    return el('li', {}, etiqueta(r), ' ', r.jogador && el('strong', {}, r.jogador), el('p', { class: 'texto' }, r.texto), el('p', { class: 'vazio' }, `Nº ${r.id}, por ${r.autor}, ${hora(r.criado)}`), contexto,
      !resolvidos && el('button', { type: 'button', onclick: async ev => { ev.target.disabled = true; try { await pedir('/api/moderacao/resolver', { id: r.id }); } catch (e) { aviso.textContent = e.message; } carregar(); } }, 'Marcar como resolvido'));
  }
}

const opcoes = (nome, m, padrao) => el('select', { name: nome }, Object.entries(m).map(([k, t]) => el('option', { value: k, defaultSelected: k === padrao }, t)));
const form = el('form', { onsubmit: async ev => {
  ev.preventDefault(); const botao = form.querySelector('button'); botao.disabled = true;
  try { const { id } = await pedir('/api/moderacao/relatar', Object.fromEntries(new FormData(form))); form.reset(); resolvidos = false; await carregar(); aviso.textContent = `Relato ${id} registrado.`; } catch (e) { aviso.textContent = e.message; }
  botao.disabled = false;
} },
el('label', {}, 'Tipo ', opcoes('tipo', TIPO, 'bug')), el('label', {}, 'Gravidade ', opcoes('gravidade', GRAVIDADE, 'media')), el('label', {}, 'Jogador (se houver) ', el('input', { name: 'jogador', maxLength: 16, autocomplete: 'off' })),
el('label', { class: 'inteiro' }, 'O que aconteceu', el('textarea', { name: 'texto', required: true, minLength: 5, maxLength: 1500, rows: 3 })), el('button', {}, 'Registrar relato'));

raiz.replaceChildren(el('h1', {}, 'Moderação'), el('p', {}, el('a', { href: '/' }, 'Voltar ao jogo')), aviso, secao('Novo relato', form), dados);
const relogio = setInterval(() => { if (!document.hidden) carregar(); }, 15_000);
carregar();
