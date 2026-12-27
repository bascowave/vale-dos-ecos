// Excluir a conta: a janela aberta no Perfil e a página /excluir-conta, para quem não tem o jogo instalado.
import { el } from './dom.js';
import { cuidarDaSenha, pedir } from './sessao.js';

const quando = ms => new Date(ms).toLocaleDateString('pt-BR', { day: 'numeric', month: 'long', year: 'numeric' });

/** Explica, pede a senha e, dando certo, troca o formulário pela data em que a conta some. Sem `nome`, pergunta também o personagem. */
function montar({ nome = '', aoExcluir, aoFechar }) {
  const cNome = el('input', { id: 'ex-nome', name: 'username', autocomplete: 'username', autocapitalize: 'none', required: true, minLength: 3, maxLength: 16, spellcheck: false, value: nome, readOnly: !!nome });
  const cSenha = el('input', { id: 'ex-senha', name: 'password', type: 'password', autocomplete: 'current-password', required: true, maxLength: 200 });
  const olho = el('button', { type: 'button', class: 'fino', ariaLabel: 'Mostrar senha' }, 'Mostrar'), caps = el('p', { class: 'fraco', role: 'status' }), erro = el('p', { class: 'erro', role: 'alert' });
  const botao = el('button', { class: 'certeza' }, 'Excluir minha conta'), lugar = el('div', { class: 'exclusao' });
  let enviando = false;
  const form = el('form', { class: 'exclusao', method: 'post', onsubmit: async ev => {
    ev.preventDefault(); if (enviando) return; enviando = true; erro.textContent = ''; botao.textContent = 'Excluindo…'; form.setAttribute('aria-busy', 'true');
    try {
      const { apagaEm } = await pedir('/api/conta/excluir', { nome: cNome.value.trim(), senha: cSenha.value }); cSenha.value = '';
      const titulo = el('h2', { tabIndex: -1 }, 'Conta desativada');
      lugar.replaceChildren(titulo, el('p', {}, `Ela será apagada de vez em ${quando(apagaEm)}.`), el('p', {}, 'Mudou de ideia? Até lá, entre no jogo com o mesmo nome e senha: a exclusão é cancelada e seu personagem volta como estava.'), aoFechar ? el('div', { class: 'botoes' }, el('button', { type: 'button', class: 'forte', onclick: aoFechar }, 'Entendi')) : '');
      titulo.focus(); aoExcluir?.();
    } catch (x) { erro.textContent = x.status === 401 ? (nome ? 'A senha não confere.' : x.message) : x.message; cSenha.focus(); cSenha.select(); }
    enviando = false; botao.textContent = 'Excluir minha conta'; form.removeAttribute('aria-busy');
  } },
  el('h2', {}, 'Excluir minha conta'),
  el('p', {}, 'Você tem 7 dias para desistir: basta entrar no jogo de novo. Depois disso, não dá para recuperar:'),
  el('ul', {}, ...['O personagem, com níveis, equipamento, ouro e tudo o que está no cofre', 'Missões, conquistas e posição nos rankings', 'O nome, que fica livre para outra pessoa'].map(t => el('li', {}, t))),
  el('p', {}, 'Assim que você confirmar, o personagem sai do vale e do grupo, os anúncios no mercado são cancelados e a chave do agente e os aplicativos conectados param de funcionar.'),
  el('div', { class: 'entrada' }, el('label', { htmlFor: 'ex-nome' }, 'Nome do personagem'), cNome),
  el('div', { class: 'entrada' }, el('label', { htmlFor: 'ex-senha' }, 'Senha'), el('div', { class: 'com-olho' }, cSenha, olho), caps),
  erro, el('div', { class: 'botoes' }, botao, aoFechar && el('button', { type: 'button', onclick: aoFechar }, 'Cancelar')));
  cuidarDaSenha(cSenha, olho, caps); lugar.append(form);
  return { lugar, foco: nome ? cSenha : cNome };
}

export function abrirExclusao({ nome, aoExcluir }) {
  const d = el('dialog', { id: 'excluir', ariaLabel: 'Excluir minha conta' }), { lugar, foco } = montar({ nome, aoExcluir, aoFechar: () => d.close() });
  d.append(lugar); d.addEventListener('close', () => d.remove()); document.body.append(d); d.showModal(); foco.focus({ preventScroll: true });
}

const pagina = document.querySelector('#excluir-pagina');
if (pagina) pagina.append(montar({}).lugar);
