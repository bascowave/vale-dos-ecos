// Criador de personagem: serve para criar a conta e, dentro do jogo, para mudar o visual.
import { CAMPOS, OPCOES, sortear } from './aparencia.js';
import { el } from './paineis.js';
import { cuidarDaSenha } from './sessao.js';
import { busto, pintarRetrato } from './personagem.js';

const GRUPOS = [
  ['Corpo', [['corpo', 'Personagem'], ['pele', 'Tom de pele'], ['olhos', 'Cor dos olhos']]],
  ['Cabelo', [['cabelo', 'Corte'], ['corCabelo', 'Cor do cabelo'], ['barba', 'Barba']]],
  ['Roupa', [['traje', 'Modelo'], ['corRoupa', 'Cor da roupa'], ['corCalca', 'Cor da calça']]],
];
const ROSTO = new Set(['cabelo', 'barba']);

// O que já foi escolhido sobrevive a um Esc ou a um recarregar. A senha nunca é guardada.
const RASCUNHO = 'vale.rascunho';
const lerRascunho = () => { try { const r = JSON.parse(sessionStorage.getItem(RASCUNHO)); return r?.a?.length === CAMPOS.length && r.a.every((v, i) => OPCOES[CAMPOS[i]][v] !== undefined) ? r : null; } catch { return null; } };
/**
 * Abre o criador. Com `criar`, pede nome e senha e chama `criar({ nome, senha, aparencia })`; sem ele, chama `salvar(aparencia)`.
 * As duas podem falhar: a mensagem do erro aparece no próprio formulário.
 */
export function abrirCriador({ aparencia, equipado, criar, salvar, nome = '', senha = '' }) {
  const rascunho = criar ? lerRascunho() : null; nome ||= rascunho?.nome ?? '';
  let feito = false, a = aparencia ? [...aparencia] : rascunho?.a ?? sortear(), aba = 0, quadro = 0;
  const calmo = matchMedia('(prefers-reduced-motion: reduce)').matches;
  const palco = el('canvas', { class: 'retrato', role: 'img', ariaLabel: 'Prévia do personagem' }), opcoes = el('div', { class: 'opcoes' }), abas = el('div', { class: 'abas' });
  const erro = el('p', { class: 'erro', role: 'alert' }), veste = equipado ?? { arma: 'espada_treino' };
  const cNome = el('input', { name: 'username', autocomplete: 'username', required: true, minLength: 3, maxLength: 16, spellcheck: false, value: nome }); cNome.setAttribute('aria-describedby', 'dica-nome');
  const cSenha = el('input', { name: 'new-password', type: 'password', autocomplete: 'new-password', required: true, minLength: 8, maxLength: 200, value: senha, id: 'nova-senha' }); cSenha.setAttribute('aria-describedby', 'dica-senha caps-novo');
  const olho = el('button', { type: 'button', class: 'fino', ariaLabel: 'Mostrar senha' }, 'Mostrar'), caps = el('span', { class: 'fraco', id: 'caps-novo', role: 'status' });
  const pronto = el('button', { class: 'forte' }, criar ? 'Entrar no vale' : 'Salvar visual');

  const escolher = (i, v) => { a[i] = v; const foco = document.activeElement?.dataset?.op; pintar(); opcoes.querySelector(`[data-op="${foco}"]`)?.focus(); };
  function campo(chave, rotulo) {
    const i = CAMPOS.indexOf(chave), cores = Array.isArray(OPCOES[chave][0]), atual = OPCOES[chave][a[i]];
    const botoes = OPCOES[chave].map((o, v) => {
      const nomeOp = cores ? o[0] : o, b = el('button', { type: 'button', class: cores ? 'cor' : ROSTO.has(chave) ? 'rosto' : 'fino', title: nomeOp, ariaLabel: nomeOp, ariaPressed: String(a[i] === v), onclick: () => escolher(i, v) });
      b.dataset.op = `${chave}-${v}`;
      if (cores) b.style.background = o[1]; else if (ROSTO.has(chave)) b.append(busto(a.map((x, k) => (k === i ? v : x)), '', chave === 'barba' ? 16 : 24)); else b.append(nomeOp);
      return b;
    });
    return el('div', { class: 'escolha', role: 'group', ariaLabel: rotulo }, el('div', { class: 'linha' }, el('strong', {}, rotulo), el('span', { class: 'fraco' }, cores ? atual[0] : atual)), el('div', { class: 'botoes' }, botoes));
  }
  function pintar() {
    abas.replaceChildren(...GRUPOS.map(([r], n) => el('button', { type: 'button', ariaPressed: String(n === aba), onclick: () => { aba = n; pintar(); abas.children[n].focus(); } }, r)));
    opcoes.replaceChildren(...GRUPOS[aba][1].map(([k, r]) => campo(k, r)), aba === 2 && equipado?.armadura ? el('p', { class: 'fraco' }, 'A armadura equipada cobre a roupa. A roupa inteira aparece quando você estiver sem armadura.') : '');
  }
  const form = el('form', { onsubmit: async ev => {
    ev.preventDefault(); erro.textContent = ''; pronto.disabled = true; if (criar) pronto.textContent = 'Criando…';
    try { await (criar ? criar({ nome: cNome.value.trim(), senha: cSenha.value, aparencia: a }) : salvar(a)); feito = true; d.close(); } catch (x) { erro.textContent = x.message; }
    pronto.disabled = false; if (criar) pronto.textContent = 'Entrar no vale';
  } },
    el('header', {}, el('h2', {}, criar ? 'Crie seu personagem' : 'Mudar visual'), el('button', { type: 'button', class: 'fino', ariaLabel: 'Fechar', onclick: () => d.close() }, '✕')),
    el('div', { class: 'previa' }, palco, el('button', { type: 'button', onclick: () => { a = sortear(); pintar(); } }, 'Sortear visual')),
    el('div', { class: 'ajustes' }, abas, opcoes),
    el('footer', {}, criar && el('div', { class: 'conta' }, el('label', {}, 'Nome do personagem', cNome, el('span', { class: 'fraco', id: 'dica-nome' }, 'De 3 a 16 letras, números ou _, começando por letra. Sem espaços.')), el('div', { class: 'entrada' }, el('label', { htmlFor: 'nova-senha' }, 'Senha'), el('div', { class: 'com-olho' }, cSenha, olho), el('span', { class: 'fraco', id: 'dica-senha' }, '8 caracteres ou mais; uma frase curta funciona bem. Guarde-a: ainda não dá para recuperar.'), caps)), erro,
      el('div', { class: 'acoes' }, pronto, el('span', { class: 'fraco' }, criar ? 'Dá para mudar o visual depois, no seu perfil.' : ''))));
  if (criar) cuidarDaSenha(cSenha, olho, caps);
  const d = el('dialog', { id: 'criador', ariaLabel: criar ? 'Crie seu personagem' : 'Mudar visual' }, form);
  const guardar = () => { if (!criar) return; if (feito) sessionStorage.removeItem(RASCUNHO); else sessionStorage.setItem(RASCUNHO, JSON.stringify({ nome: cNome.value.trim(), a })); };
  addEventListener('pagehide', guardar);
  d.addEventListener('close', () => { guardar(); removeEventListener('pagehide', guardar); cancelAnimationFrame(quadro); d.remove(); });
  const animar = t => { quadro = requestAnimationFrame(animar); pintarRetrato(palco, a, veste, t, !calmo && t % 6000 > 3500); };
  pintar(); document.body.append(d); d.showModal(); animar(0); (criar && !nome ? cNome : abas.firstChild).focus({ preventScroll: true });
  return d;
}
