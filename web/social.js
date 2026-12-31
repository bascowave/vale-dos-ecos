// Login social (Google OIDC e Sign in with Apple), descoberta de provedores e cartão de acesso/recuperação em Perfil → Conta.
// Todo DOM usa textContent/createElementNS (zero HTML dinâmico).
import { el } from './dom.js';
import { garantirStepUp } from './seguranca.js';
import { cuidarDaSenha, pedir } from './sessao.js';

const ERROS_SOCIAL = {
  cancelado: 'Entrada cancelada.',
  sessao: 'Este acesso expirou ou foi aberto em outra aba. Tente de novo.',
  limite: 'Muitas tentativas agora. Espere alguns minutos e tente de novo.',
  falha: 'Não foi possível confirmar sua conta externa agora. Tente de novo.',
};

export function nomeProvedor(provedor) {
  return provedor === 'apple' ? 'Apple' : 'Google';
}

let cacheProvedores = null;

/** Consulta quais métodos opcionais (Google, Apple, e-mail) estão ligados neste servidor. */
export async function provedores(forcar = false) {
  if (cacheProvedores && !forcar) return cacheProvedores;
  try {
    const r = await fetch('/api/auth/provedores', { cache: 'no-store' });
    if (!r.ok) return { google: false, apple: false, email: false };
    const j = await r.json().catch(() => ({}));
    cacheProvedores = { google: !!j.google, apple: !!j.apple, email: !!j.email };
    return cacheProvedores;
  } catch {
    return { google: false, apple: false, email: false };
  }
}

/** Lê #social=<ticket> ou #social_erro=<cod> do fragmento da URL e limpa a barra imediatamente. */
export function lerRetornoSocial() {
  const raw = location.hash.startsWith('#') ? location.hash.slice(1) : '';
  if (!raw) return null;
  const p = new URLSearchParams(raw);
  const ticket = p.get('social');
  const codErro = p.get('social_erro');
  if (!ticket && !codErro) return null;
  history.replaceState(null, '', location.pathname + location.search);
  if (codErro) return { ticket: '', erro: ERROS_SOCIAL[codErro] ?? ERROS_SOCIAL.falha };
  return { ticket, erro: '' };
}

const HOSTS_LOOPBACK_SOCIAL = new Set(['localhost', '127.0.0.1', '[::1]', '::1']);
function urlSocialSegura(raw) {
  try {
    const u = new URL(raw);
    if (u.protocol === 'https:') return u.toString();
    if (u.protocol === 'http:' && location.protocol === 'http:' && HOSTS_LOOPBACK_SOCIAL.has(u.hostname.toLowerCase())) return u.toString();
  } catch { /* inválida */ }
  return '';
}

/** Inicia o fluxo social (Google OIDC ou Sign in with Apple) no servidor e redireciona. */
export async function iniciarSocial(provedor, { acao = 'entrar', pedido = '', outro = false, origem = '', senhaAtual = '' } = {}) {
  const nome = nomeProvedor(provedor);
  const body = { provedor, acao, pedido, outro, origem };
  if (senhaAtual) body.senhaAtual = senhaAtual;
  const chamar = () => pedir('/api/auth/social/iniciar', body);
  const { url } = acao === 'vincular'
    ? await garantirStepUp(chamar, { motivo: `Confirme o código do autenticador para conectar sua conta ${nome}.` })
    : await chamar();
  const destino = urlSocialSegura(url);
  if (!destino) throw new Error(`Endereço de autenticação ${nome} inválido.`);
  location.assign(destino);
}

/** Inicia o fluxo Google OIDC no servidor (com cookie SameSite=Lax temporário) e redireciona. */
export function iniciarGoogle(opcoes = {}) {
  return iniciarSocial('google', opcoes);
}

/** Inicia o fluxo Sign in with Apple no servidor e redireciona. */
export function iniciarApple(opcoes = {}) {
  return iniciarSocial('apple', opcoes);
}

/** Consome o handoff ticket de 60 s na mesma origem para emitir __Host-vale (SameSite=Strict) ou concluir ação. */
export function concluirSocial(ticket) {
  return pedir('/api/auth/social/concluir', { ticket });
}

export function iconeGoogle() {
  const ns = 'http://www.w3.org/2000/svg';
  const svg = document.createElementNS(ns, 'svg');
  svg.setAttribute('viewBox', '0 0 18 18');
  svg.setAttribute('width', '16');
  svg.setAttribute('height', '16');
  svg.setAttribute('aria-hidden', 'true');
  const caminhos = [
    ['#ea4335', 'M9 3.48c1.69 0 2.83.73 3.48 1.34l2.54-2.48C13.46.89 11.43 0 9 0 5.48 0 2.44 2.02.96 4.96l2.91 2.26C4.6 5.05 6.62 3.48 9 3.48z'],
    ['#4285f4', 'M17.64 9.2c0-.74-.06-1.28-.19-1.84H9v3.34h4.96c-.1.83-.64 2.08-1.84 2.92l2.84 2.2c1.7-1.57 2.68-3.88 2.68-6.62z'],
    ['#fbbc05', 'M3.88 10.78A5.54 5.54 0 0 1 3.58 9c0-.62.11-1.22.29-1.78L.96 4.96A9.008 9.008 0 0 0 0 9c0 1.45.35 2.82.96 4.04l2.92-2.26z'],
    ['#34a853', 'M9 18c2.43 0 4.47-.8 5.96-2.18l-2.84-2.2c-.76.53-1.78.9-3.12.9-2.38 0-4.4-1.57-5.12-3.74L.97 13.04C2.45 15.98 5.48 18 9 18z'],
  ];
  for (const [fill, d] of caminhos) {
    const p = document.createElementNS(ns, 'path');
    p.setAttribute('fill', fill);
    p.setAttribute('d', d);
    svg.append(p);
  }
  return el('span', { class: 'selo-google', ariaHidden: 'true' }, svg);
}

export function iconeApple() {
  const ns = 'http://www.w3.org/2000/svg';
  const svg = document.createElementNS(ns, 'svg');
  svg.setAttribute('viewBox', '0 0 18 18');
  svg.setAttribute('width', '15');
  svg.setAttribute('height', '15');
  svg.setAttribute('aria-hidden', 'true');
  const p = document.createElementNS(ns, 'path');
  p.setAttribute('fill', 'currentColor');
  p.setAttribute('d', 'M14.37 9.57c-.02-1.88 1.54-2.79 1.61-2.83-.88-1.29-2.25-1.46-2.73-1.48-1.15-.12-2.26.68-2.85.68-.6 0-1.5-.66-2.47-.64-1.27.02-2.45.74-3.1 1.88-1.33 2.31-.34 5.73.95 7.6.63.92 1.38 1.95 2.37 1.91.95-.04 1.31-.61 2.46-.61 1.15 0 1.48.61 2.48.59 1.03-.02 1.67-.93 2.29-1.85.73-1.06 1.03-2.09 1.04-2.14-.02-.01-2.03-.78-2.05-3.11zM12.48 3.92c.53-.64.88-1.52.78-2.41-.76.03-1.68.5-2.22 1.14-.48.56-.91 1.46-.79 2.33.85.07 1.71-.42 2.23-1.06z');
  svg.append(p);
  return el('span', { class: 'selo-apple', ariaHidden: 'true' }, svg);
}

/** Botão padrão para iniciar fluxo Google com estado de carregamento seguro. */
export function botaoGoogle({ texto = 'Continuar com Google', classe = 'btn-social', aoClicar, aoErro } = {}) {
  let indo = false;
  const rotulo = el('span', {}, texto);
  const btn = el('button', {
    type: 'button',
    class: classe,
    onclick: async () => {
      if (indo) return;
      indo = true; btn.disabled = true; btn.setAttribute('aria-busy', 'true'); rotulo.textContent = 'Abrindo Google…';
      try {
        await aoClicar();
      } catch (x) {
        indo = false; btn.disabled = false; btn.removeAttribute('aria-busy'); rotulo.textContent = texto;
        if (!x?.canceladoStepUp) aoErro?.(x);
      }
    },
  }, iconeGoogle(), rotulo);
  return btn;
}

/** Botão padrão para iniciar fluxo Apple com estado de carregamento seguro. */
export function botaoApple({ texto = 'Continuar com Apple', classe = 'btn-social', aoClicar, aoErro } = {}) {
  let indo = false;
  const rotulo = el('span', {}, texto);
  const btn = el('button', {
    type: 'button',
    class: classe,
    onclick: async () => {
      if (indo) return;
      indo = true; btn.disabled = true; btn.setAttribute('aria-busy', 'true'); rotulo.textContent = 'Abrindo Apple…';
      try {
        await aoClicar();
      } catch (x) {
        indo = false; btn.disabled = false; btn.removeAttribute('aria-busy'); rotulo.textContent = texto;
        if (!x?.canceladoStepUp) aoErro?.(x);
      }
    },
  }, iconeApple(), rotulo);
  return btn;
}

/** Divisor "ou" + botão Google para telas de login, /autorizar e /excluir-conta. */
export function blocoGoogle({ texto = 'Continuar com Google', aoClicar, aoErro } = {}) {
  return [
    el('div', { class: 'divisor-ou', ariaHidden: 'true' }, el('span', {}, 'ou')),
    botaoGoogle({ texto, aoClicar, aoErro }),
  ];
}

/** Divisor "ou" + botões dos provedores sociais ativos (Google e/ou Apple). */
export function blocoSocial({
  google = false,
  apple = false,
  textoGoogle = 'Continuar com Google',
  textoApple = 'Continuar com Apple',
  aoGoogle,
  aoApple,
  aoErro,
} = {}) {
  const botoes = [];
  if (google) botoes.push(botaoGoogle({ texto: textoGoogle, aoClicar: aoGoogle, aoErro }));
  if (apple) botoes.push(botaoApple({ texto: textoApple, aoClicar: aoApple, aoErro }));
  if (!botoes.length) return [];
  return [
    el('div', { class: 'divisor-ou', ariaHidden: 'true' }, el('span', {}, 'ou')),
    ...botoes,
  ];
}

/** Diálogo para conectar um provedor externo (Google ou Apple) a uma conta que possui senha local. */
export function abrirVincularSocial({ provedor = 'google', nome = '' }) {
  const rotuloProv = nomeProvedor(provedor);
  const inp = el('input', { id: 'vs-senha', name: 'current-password', type: 'password', autocomplete: 'current-password', required: true, maxLength: 200 });
  const olho = el('button', { type: 'button', class: 'fino', ariaLabel: 'Mostrar senha' }, 'Mostrar');
  const caps = el('p', { class: 'fraco', role: 'status' });
  const erro = el('p', { class: 'erro', role: 'alert' });
  const botao = el('button', { class: 'forte' }, `Conectar ${rotuloProv}`);
  const cancelar = el('button', { type: 'button', onclick: () => { if (!enviando) d.close(); } }, 'Cancelar');
  let enviando = false;
  inp.addEventListener('input', () => inp.removeAttribute('aria-invalid'));
  const form = el('form', {
    class: 'exclusao',
    method: 'post',
    onsubmit: async ev => {
      ev.preventDefault();
      if (enviando) return;
      enviando = true; erro.textContent = ''; botao.disabled = cancelar.disabled = true; botao.textContent = `Abrindo ${rotuloProv}…`;
      form.setAttribute('aria-busy', 'true');
      try {
        const senhaAtual = inp.value;
        await iniciarSocial(provedor, { acao: 'vincular', senhaAtual });
        inp.value = ''; enviando = false; d.close();
        return;
      } catch (x) {
        if (!x?.canceladoStepUp) {
          erro.textContent = x.message;
          inp.setAttribute('aria-invalid', 'true');
          inp.focus(); inp.select();
        }
      }
      enviando = false; botao.disabled = cancelar.disabled = false; botao.textContent = `Conectar ${rotuloProv}`;
      form.removeAttribute('aria-busy');
    },
  },
  el('h2', {}, `Conectar ${rotuloProv}`),
  el('p', {}, `Informe sua senha atual para conectar sua conta ${rotuloProv} a este personagem.`),
  el('input', { class: 'so-leitor', name: 'username', autocomplete: 'username', value: nome, readOnly: true, tabIndex: -1, ariaHidden: 'true' }),
  el('div', { class: 'entrada' }, el('label', { htmlFor: 'vs-senha' }, 'Senha atual'), el('div', { class: 'com-olho' }, inp, olho), caps),
  erro,
  el('div', { class: 'botoes' }, botao, cancelar));
  cuidarDaSenha(inp, olho, caps);
  const abridor = document.activeElement;
  const d = el('dialog', { id: 'vincular-social', ariaLabel: `Conectar ${rotuloProv}` }, form);
  d.addEventListener('cancel', ev => { if (enviando) ev.preventDefault(); });
  d.addEventListener('close', () => { d.remove(); if (abridor?.isConnected) abridor.focus({ preventScroll: true }); });
  document.body.append(d); d.showModal(); inp.focus({ preventScroll: true });
}

/** Diálogo para desconectar um provedor externo (Google ou Apple) de uma conta que possui senha local. */
export function abrirDesvincularSocial({ provedor = 'google', nome = '', aoConcluir }) {
  const rotuloProv = nomeProvedor(provedor);
  const inp = el('input', { id: 'ds-senha', name: 'current-password', type: 'password', autocomplete: 'current-password', required: true, maxLength: 200 });
  const olho = el('button', { type: 'button', class: 'fino', ariaLabel: 'Mostrar senha' }, 'Mostrar');
  const caps = el('p', { class: 'fraco', role: 'status' });
  const erro = el('p', { class: 'erro', role: 'alert' });
  const botao = el('button', { class: 'forte' }, `Desconectar ${rotuloProv}`);
  const cancelar = el('button', { type: 'button', onclick: () => { if (!enviando) d.close(); } }, 'Cancelar');
  let enviando = false;
  inp.addEventListener('input', () => inp.removeAttribute('aria-invalid'));
  const form = el('form', {
    class: 'exclusao',
    method: 'post',
    onsubmit: async ev => {
      ev.preventDefault();
      if (enviando) return;
      enviando = true; erro.textContent = ''; botao.disabled = cancelar.disabled = true; botao.textContent = 'Desconectando…';
      form.setAttribute('aria-busy', 'true');
      try {
        await garantirStepUp(
          () => pedir('/api/auth/social/desvincular', { provedor, senhaAtual: inp.value }),
          { motivo: `Confirme o código do autenticador para desconectar sua conta ${rotuloProv}.` },
        );
        inp.value = ''; enviando = false; d.close(); aoConcluir?.();
        return;
      } catch (x) {
        if (!x?.canceladoStepUp) {
          erro.textContent = x.message;
          inp.setAttribute('aria-invalid', 'true');
          inp.focus(); inp.select();
        }
      }
      enviando = false; botao.disabled = cancelar.disabled = false; botao.textContent = `Desconectar ${rotuloProv}`;
      form.removeAttribute('aria-busy');
    },
  },
  el('h2', {}, `Desconectar ${rotuloProv}`),
  el('p', {}, 'Você continuará entrando com seu nome e senha local. Informe a senha atual para confirmar.'),
  el('input', { class: 'so-leitor', name: 'username', autocomplete: 'username', value: nome, readOnly: true, tabIndex: -1, ariaHidden: 'true' }),
  el('div', { class: 'entrada' }, el('label', { htmlFor: 'ds-senha' }, 'Senha atual'), el('div', { class: 'com-olho' }, inp, olho), caps),
  erro,
  el('div', { class: 'botoes' }, botao, cancelar));
  cuidarDaSenha(inp, olho, caps);
  const abridor = document.activeElement;
  const d = el('dialog', { id: 'desvincular-social', ariaLabel: `Desconectar ${rotuloProv}` }, form);
  d.addEventListener('cancel', ev => { if (enviando) ev.preventDefault(); });
  d.addEventListener('close', () => { d.remove(); if (abridor?.isConnected) abridor.focus({ preventScroll: true }); });
  document.body.append(d); d.showModal(); inp.focus({ preventScroll: true });
}

export function abrirDesvincularGoogle({ nome = '', aoConcluir }) {
  return abrirDesvincularSocial({ provedor: 'google', nome, aoConcluir });
}

/** Diálogo para adicionar ou trocar o e-mail opcional de recuperação (exige senha atual se houver senha local). */
export function abrirEmailRecuperacao({ nome = '', temSenha = true, emailAtual = '', aoEnviar }) {
  const cEmail = el('input', { id: 'em-addr', name: 'email', type: 'email', autocomplete: 'email', autocapitalize: 'none', required: true, maxLength: 254, spellcheck: false, placeholder: 'voce@exemplo.com', value: emailAtual });
  const cSenha = temSenha ? el('input', { id: 'em-senha', name: 'current-password', type: 'password', autocomplete: 'current-password', required: true, maxLength: 200 }) : null;
  const olho = temSenha ? el('button', { type: 'button', class: 'fino', ariaLabel: 'Mostrar senha' }, 'Mostrar') : null;
  const caps = temSenha ? el('p', { class: 'fraco', role: 'status' }) : null;
  const erro = el('p', { class: 'erro', role: 'alert' });
  const titulo = emailAtual ? 'Trocar e-mail de recuperação' : 'Adicionar e-mail de recuperação';
  const botao = el('button', { class: 'forte' }, 'Enviar link de confirmação');
  const cancelar = el('button', { type: 'button', onclick: () => { if (!enviando) d.close(); } }, 'Cancelar');
  const lugar = el('div', { class: 'exclusao' });
  let enviando = false;
  for (const c of [cEmail, cSenha].filter(Boolean)) c.addEventListener('input', () => c.removeAttribute('aria-invalid'));
  const form = el('form', {
    class: 'exclusao',
    method: 'post',
    onsubmit: async ev => {
      ev.preventDefault();
      if (enviando) return;
      enviando = true; erro.textContent = ''; botao.disabled = cancelar.disabled = true; botao.textContent = 'Enviando…';
      form.setAttribute('aria-busy', 'true');
      try {
        const body = temSenha ? { email: cEmail.value.trim(), senhaAtual: cSenha.value } : { email: cEmail.value.trim() };
        const r = await garantirStepUp(
          () => pedir('/api/conta/email/iniciar', body),
          { motivo: 'Confirme o código do autenticador para definir ou alterar o e-mail de recuperação.' },
        );
        if (cSenha) cSenha.value = '';
        enviando = false;
        const h2 = el('h2', { tabIndex: -1 }, 'Confira seu e-mail');
        lugar.replaceChildren(
          h2,
          el('p', {}, r.mensagem ?? 'Se esse endereço puder ser usado, enviamos um link de confirmação.'),
          el('p', { class: 'fraco' }, 'O link vale por 30 minutos. Seu e-mail só passa a valer na conta depois da confirmação.'),
          el('div', { class: 'botoes' }, el('button', { type: 'button', class: 'forte', onclick: () => d.close() }, 'Entendi')),
        );
        h2.focus();
        aoEnviar?.();
        return;
      } catch (x) {
        if (!x?.canceladoStepUp) {
          erro.textContent = x.message;
          const alvo = temSenha && x.status === 401 ? cSenha : cEmail;
          alvo.setAttribute('aria-invalid', 'true');
          alvo.focus(); alvo.select();
        }
      }
      enviando = false; botao.disabled = cancelar.disabled = false; botao.textContent = 'Enviar link de confirmação';
      form.removeAttribute('aria-busy');
    },
  },
  el('h2', {}, titulo),
  el('p', {}, 'O e-mail é opcional e usado para recuperar o acesso se você esquecer a senha e receber avisos de segurança em alterações críticas da conta. Enviaremos um link de confirmação antes de ativá-lo.'),
  el('input', { class: 'so-leitor', name: 'username', autocomplete: 'username', value: nome, readOnly: true, tabIndex: -1, ariaHidden: 'true' }),
  el('div', { class: 'entrada' }, el('label', { htmlFor: 'em-addr' }, 'E-mail'), cEmail),
  temSenha && el('div', { class: 'entrada' }, el('label', { htmlFor: 'em-senha' }, 'Senha atual'), el('div', { class: 'com-olho' }, cSenha, olho), caps),
  erro,
  el('div', { class: 'botoes' }, botao, cancelar));
  if (cSenha) cuidarDaSenha(cSenha, olho, caps);
  lugar.append(form);
  const abridor = document.activeElement;
  const d = el('dialog', { id: 'email-modal', ariaLabel: titulo }, lugar);
  d.addEventListener('cancel', ev => { if (enviando) ev.preventDefault(); });
  d.addEventListener('close', () => { d.remove(); if (abridor?.isConnected) abridor.focus({ preventScroll: true }); });
  document.body.append(d); d.showModal(); cEmail.focus({ preventScroll: true });
}

/** Diálogo para remover o e-mail verificado de recuperação da conta. */
export function abrirRemoverEmail({ nome = '', temSenha = true, email = '', aoConcluir }) {
  const cSenha = temSenha ? el('input', { id: 'em-rem-senha', name: 'current-password', type: 'password', autocomplete: 'current-password', required: true, maxLength: 200 }) : null;
  const olho = temSenha ? el('button', { type: 'button', class: 'fino', ariaLabel: 'Mostrar senha' }, 'Mostrar') : null;
  const caps = temSenha ? el('p', { class: 'fraco', role: 'status' }) : null;
  const erro = el('p', { class: 'erro', role: 'alert' });
  const botao = el('button', { class: 'certeza' }, 'Remover e-mail');
  const cancelar = el('button', { type: 'button', onclick: () => { if (!enviando) d.close(); } }, 'Cancelar');
  let enviando = false;
  if (cSenha) cSenha.addEventListener('input', () => cSenha.removeAttribute('aria-invalid'));
  const form = el('form', {
    class: 'exclusao',
    method: 'post',
    onsubmit: async ev => {
      ev.preventDefault();
      if (enviando) return;
      enviando = true; erro.textContent = ''; botao.disabled = cancelar.disabled = true; botao.textContent = 'Removendo…';
      form.setAttribute('aria-busy', 'true');
      try {
        await garantirStepUp(
          () => pedir('/api/conta/email/remover', temSenha ? { senhaAtual: cSenha.value } : {}),
          { motivo: 'Confirme o código do autenticador para remover o e-mail de recuperação.' },
        );
        if (cSenha) cSenha.value = '';
        enviando = false; d.close(); aoConcluir?.();
        return;
      } catch (x) {
        if (!x?.canceladoStepUp) {
          erro.textContent = x.message;
          if (cSenha) { cSenha.setAttribute('aria-invalid', 'true'); cSenha.focus(); cSenha.select(); }
        }
      }
      enviando = false; botao.disabled = cancelar.disabled = false; botao.textContent = 'Remover e-mail';
      form.removeAttribute('aria-busy');
    },
  },
  el('h2', {}, 'Remover e-mail de recuperação'),
  el('p', {}, email ? `Sem o e-mail ${email}, não será possível redefinir a senha por link caso você a esqueça.` : 'Sem e-mail confirmado, não será possível redefinir a senha por link.'),
  el('input', { class: 'so-leitor', name: 'username', autocomplete: 'username', value: nome, readOnly: true, tabIndex: -1, ariaHidden: 'true' }),
  temSenha && el('div', { class: 'entrada' }, el('label', { htmlFor: 'em-rem-senha' }, 'Senha atual'), el('div', { class: 'com-olho' }, cSenha, olho), caps),
  erro,
  el('div', { class: 'botoes' }, botao, cancelar));
  if (cSenha) cuidarDaSenha(cSenha, olho, caps);
  const abridor = document.activeElement;
  const d = el('dialog', { id: 'email-modal', ariaLabel: 'Remover e-mail de recuperação' }, form);
  d.addEventListener('cancel', ev => { if (enviando) ev.preventDefault(); });
  d.addEventListener('close', () => { d.remove(); if (abridor?.isConnected) abridor.focus({ preventScroll: true }); });
  document.body.append(d); d.showModal(); (cSenha ?? botao).focus({ preventScroll: true });
}

/** Cartão único de acesso e recuperação para Perfil → Conta (sem cartão aninhado). */
export function cartaoAcessoConta({ nome, acesso, acessoErro = false, avisar, aoTrocarSenha, aoAtualizar, extras = [] }) {
  if (!acesso) {
    return el('div', { class: 'cartao acesso-cartao' },
      el('div', { class: 'acesso-item' },
        el('div', { class: 'acesso-info' },
          el('strong', {}, 'Acesso e recuperação'),
          el('span', { class: 'fraco' }, acessoErro ? 'Não foi possível carregar os dados de acesso.' : 'Carregando dados de acesso…')),
        acessoErro
          ? el('button', { class: 'fino', onclick: () => aoAtualizar?.() }, 'Tentar de novo')
          : el('button', { class: 'fino', disabled: true }, 'Carregando…')));
  }
  const temSenha = !!acesso.temSenha;
  const ids = acesso.identidades ?? [];
  const google = ids.find(i => i.provedor === 'google');
  const apple = ids.find(i => i.provedor === 'apple');
  const nomesLigados = ids.map(i => nomeProvedor(i.provedor));
  const descSemSenha = nomesLigados.length
    ? `Sem senha local (entrada via ${nomesLigados.join(' e ')}).`
    : 'Sem senha local.';
  const itens = [];

  // 1. Senha local
  itens.push(el('div', { class: 'acesso-item' },
    el('div', { class: 'acesso-info' },
      el('strong', {}, 'Senha local'),
      el('span', { class: 'fraco' }, temSenha ? 'Ativa nesta conta.' : descSemSenha)),
    el('button', { class: temSenha ? 'fino' : 'forte fino', onclick: () => aoTrocarSenha(!temSenha) }, temSenha ? 'Trocar senha' : 'Criar senha')));

  const adicionarItemProvedor = (provedor, ativo, vinculo, criarBotao) => {
    if (!ativo && !vinculo) return;
    const rotuloProv = nomeProvedor(provedor);
    const unicoMetodo = !temSenha && ids.length <= 1;
    const descId = `acesso-${provedor}-desc`;
    let acao;
    if (vinculo) {
      if (unicoMetodo) {
        acao = el('button', { class: 'fino', disabled: true, ariaDescribedby: descId }, 'Desconectar');
      } else {
        acao = el('button', {
          class: 'fino',
          onclick: () => {
            if (temSenha) {
              abrirDesvincularSocial({ provedor, nome, aoConcluir: () => { avisar(`Conta ${rotuloProv} desconectada.`, 'bom'); aoAtualizar?.(); } });
            } else {
              garantirStepUp(
                () => pedir('/api/auth/social/desvincular', { provedor }),
                { motivo: `Confirme o código do autenticador para desconectar sua conta ${rotuloProv}.` },
              )
                .then(() => { avisar(`Conta ${rotuloProv} desconectada.`, 'bom'); aoAtualizar?.(); })
                .catch(x => { if (!x?.canceladoStepUp) avisar(x.message, 'ruim'); });
            }
          },
        }, 'Desconectar');
      }
    } else {
      acao = criarBotao();
    }
    itens.push(el('div', { class: 'acesso-item' },
      el('div', { class: 'acesso-info' },
        el('strong', {}, `Conta ${rotuloProv}`),
        el('span', { id: descId, class: 'fraco' }, vinculo
          ? (vinculo.email ? `Conectada (${vinculo.email}).` : 'Conectada.') + (unicoMetodo ? ' Crie uma senha antes de desconectar.' : '')
          : 'Conecte para entrar sem digitar a senha.')),
      acao));
  };

  // 2. Google e Apple
  adicionarItemProvedor('google', acesso.googleAtivo, google, () => (temSenha
    ? el('button', {
      type: 'button',
      class: 'btn-social fino',
      onclick: () => abrirVincularSocial({ provedor: 'google', nome }),
    }, iconeGoogle(), el('span', {}, 'Conectar Google'))
    : botaoGoogle({
      texto: 'Conectar Google',
      classe: 'btn-social fino',
      aoClicar: () => iniciarGoogle({ acao: 'vincular' }),
      aoErro: x => avisar(x.message, 'ruim'),
    })));
  adicionarItemProvedor('apple', acesso.appleAtivo, apple, () => (temSenha
    ? el('button', {
      type: 'button',
      class: 'btn-social fino',
      onclick: () => abrirVincularSocial({ provedor: 'apple', nome }),
    }, iconeApple(), el('span', {}, 'Conectar Apple'))
    : botaoApple({
      texto: 'Conectar Apple',
      classe: 'btn-social fino',
      aoClicar: () => iniciarApple({ acao: 'vincular' }),
      aoErro: x => avisar(x.message, 'ruim'),
    })));

  // 3. E-mail opcional de recuperação
  if (acesso.emailAtivo || acesso.email) {
    const botoesEmail = [];
    if (acesso.emailAtivo) {
      botoesEmail.push(el('button', {
        class: 'fino',
        onclick: () => abrirEmailRecuperacao({
          nome,
          temSenha,
          emailAtual: acesso.email || '',
          aoEnviar: () => aoAtualizar?.(),
        }),
      }, acesso.email ? 'Trocar' : 'Adicionar'));
    }
    if (acesso.email) {
      botoesEmail.push(el('button', {
        class: 'fino',
        onclick: () => abrirRemoverEmail({
          nome,
          temSenha,
          email: acesso.email,
          aoConcluir: () => { avisar('E-mail de recuperação removido.', 'bom'); aoAtualizar?.(); },
        }),
      }, 'Remover'));
    }
    itens.push(el('div', { class: 'acesso-item' },
      el('div', { class: 'acesso-info' },
        el('strong', {}, 'E-mail de recuperação'),
        acesso.email
          ? el('span', {}, el('span', { class: 'acesso-ok' }, 'Verificado'), ` · ${acesso.email}`)
          : el('span', { class: 'fraco' }, 'Opcional: permite recuperar a senha se você esquecer.')),
      el('div', { class: 'acesso-acoes' }, ...botoesEmail)));
  }

  for (const extra of extras) {
    if (extra) itens.push(extra);
  }
  return el('div', { class: 'cartao acesso-cartao' }, ...itens);
}
