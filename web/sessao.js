// Entrada na conta, usada pelo portal e pela página de autorizar aplicativos.
// O token da sessão fica num cookie que esta página não consegue ler; aqui não se guarda nenhum segredo.
import { el } from './dom.js';

const ANTIGO = 'vale.token'; // até 24/12/2026 o token ficava aqui

export async function pedir(rota, corpo = {}, token = null) {
  const r = await fetch(rota, { method: 'POST', headers: { 'content-type': 'application/json', ...(token ? { authorization: 'Bearer ' + token } : {}) }, body: JSON.stringify(corpo) }).catch(() => { throw new Error('Sem conexão com o vale. Confira a internet e tente de novo.'); });
  const j = await r.json().catch(() => ({}));
  if (!r.ok) {
    throw Object.assign(new Error(j.erro ?? 'O servidor não respondeu. Tente de novo.'), {
      status: r.status,
      dados: j,
      mfaNecessario: !!j.mfaNecessario,
      desafio: j.desafio ?? null,
    });
  }
  return j;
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

/** Cria um campo de código que alterna entre 6 dígitos (aplicativo) e código de recuperação. */
export function criarCampoCodigo({ id, erroId, aoAlternar } = {}) {
  let recuperacao = false;
  const rotulo = el('label', { htmlFor: id }, 'Código de verificação');
  const inp = el('input', {
    id,
    name: 'one-time-code',
    type: 'text',
    class: 'codigo-mfa',
    inputMode: 'numeric',
    autocomplete: 'one-time-code',
    autocapitalize: 'none',
    spellcheck: false,
    required: true,
    maxLength: 16,
    placeholder: '000 000',
  });
  if (erroId) inp.setAttribute('aria-describedby', erroId);
  const dica = el('span', { class: 'fraco' }, 'Digite os 6 dígitos do aplicativo autenticador.');
  const alternar = el('button', { type: 'button', class: 'nome', onclick: () => definirModo(!recuperacao) }, 'Usar código de recuperação');

  function definirModo(rec, focar = true) {
    recuperacao = !!rec;
    inp.value = '';
    inp.removeAttribute('aria-invalid');
    if (recuperacao) {
      rotulo.textContent = 'Código de recuperação';
      inp.name = 'recovery-code';
      inp.inputMode = 'text';
      inp.autocomplete = 'off';
      inp.autocapitalize = 'characters';
      inp.maxLength = 20;
      inp.placeholder = 'XXXX-XXXX-XXXX';
      dica.textContent = 'Use um dos códigos de 12 caracteres que você guardou. Cada código vale uma vez.';
      alternar.textContent = 'Usar código do aplicativo';
    } else {
      rotulo.textContent = 'Código de verificação';
      inp.name = 'one-time-code';
      inp.inputMode = 'numeric';
      inp.autocomplete = 'one-time-code';
      inp.autocapitalize = 'none';
      inp.maxLength = 16;
      inp.placeholder = '000 000';
      dica.textContent = 'Digite os 6 dígitos do aplicativo autenticador.';
      alternar.textContent = 'Usar código de recuperação';
    }
    aoAlternar?.(recuperacao);
    if (focar) inp.focus();
  }

  inp.addEventListener('input', () => inp.removeAttribute('aria-invalid'));
  return {
    bloco: el('div', { class: 'entrada' }, rotulo, inp, dica),
    inp,
    alternar,
    modoRecuperacao: () => recuperacao,
    definirModo,
  };
}

/**
 * Liga o formulário #acesso (etapa 1) e cria o formulário separado #acesso-mfa (etapa 2) dentro de #porta.
 * Se `concluir` for informado, `iniciar` devolve a resposta de /api/entrar e `concluir` recebe o resultado final
 * (tanto no login direto quanto após /api/mfa/verificar). Devolve uma função para voltar à etapa 1.
 */
export function ligarAcesso(iniciar, concluir = null) {
  const porta = document.querySelector('#porta');
  const tituloPorta = porta.querySelector('#porta-titulo');
  const tituloPadrao = tituloPorta?.textContent ?? '';
  const novoBloco = porta.querySelector('.novo');
  const form = porta.querySelector('#acesso'), nome = form.querySelector('#nome'), senha = form.querySelector('#senha'), erro = form.querySelector('#acesso-erro'), botao = form.querySelector('button.forte'), texto = botao.textContent;
  cuidarDaSenha(senha, form.querySelector('#ver-senha'), form.querySelector('#caps'));

  const dizer = s => { erro.textContent = s; for (const c of [nome, senha]) if (s) c.setAttribute('aria-invalid', 'true'); else c.removeAttribute('aria-invalid'); };
  for (const c of [nome, senha]) c.addEventListener('input', () => c.removeAttribute('aria-invalid'));

  // Etapa 2: formulário separado evita conflito de autofill e de grid em paisagem mobile.
  let desafioAtual = null, enviando = false, enviandoMfa = false;
  const quemTexto = el('p', { class: 'fraco' });
  const avisoExclusao = el('p', { class: 'fraco', hidden: true }, 'Ao confirmar, a exclusão pendente desta conta será cancelada.');
  const mfaErro = el('p', { id: 'mfa-acesso-erro', class: 'erro', role: 'alert' });
  const campoMfa = criarCampoCodigo({ id: 'mfa-codigo', erroId: 'mfa-acesso-erro', aoAlternar: () => { mfaErro.textContent = ''; } });
  const chkConfiar = el('input', { type: 'checkbox', id: 'mfa-confiar' });
  const blocoConfiar = el('div', { class: 'mfa-confiar', hidden: true },
    el('label', { class: 'chave' }, chkConfiar, el('span', {}, 'Confiar neste navegador por 30 dias')),
    el('p', { class: 'fraco' }, 'Ações sensíveis, como trocar a senha ou excluir a conta, continuam pedindo código.'),
  );
  const btnConfirmar = el('button', { class: 'forte' }, 'Confirmar');
  const btnVoltar = el('button', { type: 'button', onclick: () => voltarEtapa1(true) }, 'Voltar');
  const formMfa = el('form', { id: 'acesso-mfa', method: 'post', action: '/api/mfa/verificar', hidden: true },
    quemTexto,
    avisoExclusao,
    campoMfa.bloco,
    blocoConfiar,
    mfaErro,
    btnConfirmar,
    el('div', { class: 'mfa-links' }, campoMfa.alternar, btnVoltar),
  );
  form.insertAdjacentElement('afterend', formMfa);

  function voltarEtapa1(focar = false) {
    desafioAtual = null;
    enviandoMfa = false;
    porta.classList.remove('em-mfa');
    formMfa.hidden = true;
    formMfa.removeAttribute('aria-busy');
    form.hidden = false;
    if (novoBloco) novoBloco.hidden = false;
    if (tituloPorta) tituloPorta.textContent = tituloPadrao;
    mfaErro.textContent = '';
    campoMfa.definirModo(false, false);
    chkConfiar.checked = false;
    btnConfirmar.disabled = false;
    btnConfirmar.textContent = 'Confirmar';
    if (focar) nome.focus();
  }

  function entrarEtapa2(r, nomeDigitado) {
    desafioAtual = r.desafio;
    porta.classList.add('em-mfa');
    form.hidden = true;
    if (novoBloco) novoBloco.hidden = true;
    if (tituloPorta) tituloPorta.textContent = 'Confirme que é você';
    quemTexto.textContent = `Confirmando a entrada de ${r.nome || nomeDigitado}.`;
    avisoExclusao.hidden = !r.exclusaoPendente;
    blocoConfiar.hidden = !r.podeConfiar;
    chkConfiar.checked = false;
    mfaErro.textContent = '';
    campoMfa.definirModo(false, false);
    btnConfirmar.disabled = false;
    btnConfirmar.textContent = 'Confirmar';
    formMfa.hidden = false;
    campoMfa.inp.focus();
  }

  formMfa.addEventListener('submit', async e => {
    e.preventDefault();
    if (enviandoMfa || !desafioAtual) return;
    const codigo = campoMfa.inp.value.trim();
    if (!codigo) {
      mfaErro.textContent = 'Informe o código de verificação.';
      campoMfa.inp.setAttribute('aria-invalid', 'true');
      campoMfa.inp.focus();
      return;
    }
    enviandoMfa = true;
    mfaErro.textContent = '';
    btnConfirmar.disabled = btnVoltar.disabled = true;
    btnConfirmar.textContent = 'Confirmando…';
    formMfa.setAttribute('aria-busy', 'true');
    try {
      const r = await pedir('/api/mfa/verificar', {
        desafio: desafioAtual,
        codigo,
        recuperacao: campoMfa.modoRecuperacao(),
        confiar: !blocoConfiar.hidden && chkConfiar.checked,
      });
      enviandoMfa = false;
      btnConfirmar.disabled = btnVoltar.disabled = false;
      voltarEtapa1(false);
      await concluir?.(r);
      return;
    } catch (x) {
      mfaErro.textContent = x.message;
      campoMfa.inp.setAttribute('aria-invalid', 'true');
      if (x.status === 410 || x.status === 429) {
        desafioAtual = null;
        btnConfirmar.disabled = true;
        btnVoltar.disabled = false;
        btnVoltar.focus();
      } else {
        btnConfirmar.disabled = btnVoltar.disabled = false;
        campoMfa.inp.focus();
        campoMfa.inp.select();
      }
    }
    enviandoMfa = false;
    btnConfirmar.textContent = 'Confirmar';
    formMfa.removeAttribute('aria-busy');
  });

  form.addEventListener('submit', async e => {
    e.preventDefault(); if (enviando) return; enviando = true; dizer(''); form.setAttribute('aria-busy', 'true'); botao.textContent = 'Entrando…';
    const nomeDigitado = nome.value.trim();
    try {
      const r = await iniciar({ nome: nomeDigitado, senha: senha.value });
      senha.value = '';
      if (r?.mfa) {
        entrarEtapa2(r, nomeDigitado);
      } else if (concluir) {
        await concluir(r);
      }
    } catch (x) {
      if (x.status === 401) dizer(x.message); else erro.textContent = x.message;
      senha.focus(); senha.select();
    }
    enviando = false; form.removeAttribute('aria-busy'); botao.textContent = texto;
  });

  const voltar = () => voltarEtapa1(false);
  voltar.mostrarMfa = (r, nomeDigitado = '') => entrarEtapa2(r, nomeDigitado);
  return voltar;
}

/** Janela de troca ou criação de senha no Perfil: renova a sessão desta aba e derruba as outras. */
export function abrirTrocaSenha({ nome = '', semSenhaAtual = false, aoEnviar, aoTrocar }) {
  const focoAntes = document.activeElement;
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
      if (x.canceladoStepUp) {
        enviando = false; botao.disabled = cancelar.disabled = false; botao.textContent = tituloTexto; form.removeAttribute('aria-busy');
        botao.focus();
        return;
      }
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
  const d = el('dialog', { id: 'trocar-senha', ariaLabel: tituloTexto }, form);
  d.addEventListener('cancel', ev => { if (enviando) ev.preventDefault(); });
  d.addEventListener('close', () => { d.remove(); if (focoAntes && focoAntes !== document.body && focoAntes.isConnected) focoAntes.focus({ preventScroll: true }); });
  document.body.append(d); d.showModal(); (atual?.inp ?? nova.inp).focus({ preventScroll: true });
}
