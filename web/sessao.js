// Entrada na conta, usada pelo portal e pela página de autorizar aplicativos.
// O token da sessão fica num cookie que esta página não consegue ler; aqui não se guarda nenhum segredo.
import { el } from './dom.js';

const ANTIGO = 'vale.token'; // até 24/12/2026 o token ficava aqui

export async function pedir(rota, corpo = {}, token = null) {
  const r = await fetch(rota, { method: 'POST', headers: { 'content-type': 'application/json', ...(token ? { authorization: 'Bearer ' + token } : {}) }, body: JSON.stringify(corpo) }).catch(() => { throw new Error('Sem conexão com o vale. Confira a internet e tente de novo.'); });
  const j = await r.json().catch(() => ({})); if (!r.ok) throw Object.assign(new Error(j.erro ?? 'O servidor não respondeu. Tente de novo.'), { status: r.status }); return j;
}
/** Quem já estava dentro continua: o token guardado aqui vira cookie e some da página. Sem rede, fica para a próxima tentativa. */
export async function trocarAntigo() {
  const t = localStorage.getItem(ANTIGO); if (!t) return;
  try { await pedir('/api/sessao', {}, t); } catch (e) { if (e.status !== 401) return; }
  localStorage.removeItem(ANTIGO);
}
export const tinhaAntigo = () => !!localStorage.getItem(ANTIGO);

/** Botão que mostra a senha e aviso de Caps Lock. Ao enviar, o campo volta a ser senha, para o gerenciador do navegador reconhecer. */
export function cuidarDaSenha(campo, botao, aviso) {
  const ver = sim => { campo.type = sim ? 'text' : 'password'; botao.textContent = sim ? 'Ocultar' : 'Mostrar'; botao.setAttribute('aria-label', sim ? 'Ocultar senha' : 'Mostrar senha'); };
  botao.addEventListener('click', () => { ver(campo.type === 'password'); campo.focus(); });
  campo.form?.addEventListener('submit', () => ver(false));
  const caps = e => { aviso.textContent = e.getModifierState?.('CapsLock') ? 'Caps Lock está ligado.' : ''; };
  campo.addEventListener('keydown', caps); campo.addEventListener('keyup', caps); campo.addEventListener('blur', () => { aviso.textContent = ''; });
  return ver;
}

/** Liga o formulário #acesso: envia, mostra que está trabalhando e devolve o foco ao lugar certo quando dá errado. */
export function ligarAcesso(entrar) {
  const form = document.querySelector('#acesso'), nome = form.querySelector('#nome'), senha = form.querySelector('#senha'), erro = form.querySelector('#acesso-erro'), botao = form.querySelector('button.forte'), texto = botao.textContent;
  cuidarDaSenha(senha, form.querySelector('#ver-senha'), form.querySelector('#caps'));
  const dizer = s => { erro.textContent = s; for (const c of [nome, senha]) if (s) c.setAttribute('aria-invalid', 'true'); else c.removeAttribute('aria-invalid'); };
  for (const c of [nome, senha]) c.addEventListener('input', () => c.removeAttribute('aria-invalid'));
  let enviando = false;
  form.addEventListener('submit', async e => {
    e.preventDefault(); if (enviando) return; enviando = true; dizer(''); form.setAttribute('aria-busy', 'true'); botao.textContent = 'Entrando…';
    try { await entrar({ nome: nome.value.trim(), senha: senha.value }); senha.value = ''; }
    catch (x) { if (x.status === 401) dizer(x.message); else erro.textContent = x.message; senha.focus(); senha.select(); }
    enviando = false; form.removeAttribute('aria-busy'); botao.textContent = texto;
  });
}

/** Janela de troca ou criação de senha no Perfil: renova a sessão desta aba e derruba as outras. */
export function abrirTrocaSenha({ nome = '', semSenhaAtual = false, aoEnviar, aoTrocar }) {
  const campo = (id, name, auto, extras = {}) => {
    const inp = el('input', { id, name, type: 'password', autocomplete: auto, required: true, maxLength: 200, ...extras });
    const olho = el('button', { type: 'button', class: 'fino', ariaLabel: 'Mostrar senha' }, 'Mostrar');
    const caps = el('p', { class: 'fraco', role: 'status' });
    return { inp, olho, caps };
  };
  const atual = semSenhaAtual ? null : campo('ts-atual', 'current-password', 'current-password');
  const nova = campo('ts-nova', 'new-password', 'new-password', { minLength: 8 });
  nova.inp.setAttribute('aria-describedby', 'ts-dica');
  const confirma = campo('ts-confirma', 'confirm-password', 'new-password', { minLength: 8 });
  const campos = [atual?.inp, nova.inp, confirma.inp].filter(Boolean);
  const erro = el('p', { class: 'erro', role: 'alert' });
  const tituloTexto = semSenhaAtual ? 'Criar senha' : 'Trocar senha';
  const botao = el('button', { class: 'forte' }, tituloTexto);
  const cancelar = el('button', { type: 'button', onclick: () => { if (!enviando) d.close(); } }, 'Cancelar');
  const limparInvalidos = () => { for (const c of campos) c.removeAttribute('aria-invalid'); };
  for (const c of campos) c.addEventListener('input', () => c.removeAttribute('aria-invalid'));
  const marcar = (c, msg) => { limparInvalidos(); erro.textContent = msg; c.setAttribute('aria-invalid', 'true'); c.focus(); c.select(); };
  let enviando = false;
  const form = el('form', { class: 'exclusao', method: 'post', onsubmit: async ev => {
    ev.preventDefault(); if (enviando) return;
    limparInvalidos(); erro.textContent = '';
    if (nova.inp.value !== confirma.inp.value) { marcar(confirma.inp, 'As duas novas senhas não conferem.'); return; }
    if (atual && nova.inp.value === atual.inp.value) { marcar(nova.inp, 'A nova senha precisa ser diferente da atual.'); return; }
    enviando = true; botao.disabled = cancelar.disabled = true; botao.textContent = semSenhaAtual ? 'Salvando…' : 'Trocando…'; form.setAttribute('aria-busy', 'true');
    try {
      await aoEnviar(atual ? { senhaAtual: atual.inp.value, novaSenha: nova.inp.value } : { novaSenha: nova.inp.value });
      for (const c of campos) c.value = '';
      enviando = false; d.close(); aoTrocar?.(semSenhaAtual);
      return;
    } catch (x) {
      if (x.sessaoCaiu) { enviando = false; d.close(); return; }
      if (atual && x.status === 401) marcar(atual.inp, x.message);
      else if (x.status === 400) marcar(nova.inp, x.message);
      else { erro.textContent = x.message; (atual?.inp ?? nova.inp).focus(); }
    }
    enviando = false; botao.disabled = cancelar.disabled = false; botao.textContent = tituloTexto; form.removeAttribute('aria-busy');
  } },
  el('h2', {}, tituloTexto),
  el('p', {}, semSenhaAtual
    ? 'Depois de criar uma senha, você pode entrar com nome e senha ou pelo Google. Outras abas abertas são desconectadas na hora.'
    : 'Ao trocar a senha, todas as outras abas e aparelhos conectados nesta conta são desconectados na hora. Você continua jogando aqui.'),
  el('input', { class: 'so-leitor', name: 'username', autocomplete: 'username', value: nome, readOnly: true, tabIndex: -1, ariaHidden: 'true' }),
  atual && el('div', { class: 'entrada' }, el('label', { htmlFor: 'ts-atual' }, 'Senha atual'), el('div', { class: 'com-olho' }, atual.inp, atual.olho), atual.caps),
  el('div', { class: 'entrada' }, el('label', { htmlFor: 'ts-nova' }, 'Nova senha'), el('div', { class: 'com-olho' }, nova.inp, nova.olho), el('span', { class: 'fraco', id: 'ts-dica' }, '8 caracteres ou mais; uma frase curta funciona bem.'), nova.caps),
  el('div', { class: 'entrada' }, el('label', { htmlFor: 'ts-confirma' }, 'Confirmar nova senha'), el('div', { class: 'com-olho' }, confirma.inp, confirma.olho), confirma.caps),
  erro, el('div', { class: 'botoes' }, botao, cancelar));
  if (atual) cuidarDaSenha(atual.inp, atual.olho, atual.caps);
  cuidarDaSenha(nova.inp, nova.olho, nova.caps);
  cuidarDaSenha(confirma.inp, confirma.olho, confirma.caps);
  const abridor = document.activeElement;
  const d = el('dialog', { id: 'trocar-senha', ariaLabel: tituloTexto }, form);
  d.addEventListener('cancel', ev => { if (enviando) ev.preventDefault(); });
  d.addEventListener('close', () => { d.remove(); if (abridor?.isConnected) abridor.focus({ preventScroll: true }); });
  document.body.append(d); d.showModal(); (atual?.inp ?? nova.inp).focus({ preventScroll: true });
}
