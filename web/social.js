// Login social (Google OIDC), descoberta de provedores e cartão de acesso/recuperação em Perfil → Conta.
// Todo DOM usa textContent/createElementNS (zero HTML dinâmico).
import { el } from './dom.js';
import { cuidarDaSenha, pedir } from './sessao.js';

const ERROS_SOCIAL = {
  cancelado: 'Entrada com Google cancelada.',
  sessao: 'Este acesso expirou ou foi aberto em outra aba. Tente de novo.',
  limite: 'Muitas tentativas agora. Espere alguns minutos e tente de novo.',
  falha: 'Não foi possível confirmar sua conta Google agora. Tente de novo.',
};

let cacheProvedores = null;

/** Consulta quais métodos opcionais (Google, e-mail) estão ligados neste servidor. */
export async function provedores(forcar = false) {
  if (cacheProvedores && !forcar) return cacheProvedores;
  try {
    const r = await fetch('/api/auth/provedores', { cache: 'no-store' });
    if (!r.ok) return { google: false, email: false };
    const j = await r.json().catch(() => ({}));
    cacheProvedores = { google: !!j.google, email: !!j.email };
    return cacheProvedores;
  } catch {
    return { google: false, email: false };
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

/** Inicia o fluxo Google OIDC no servidor (com cookie SameSite=Lax temporário) e redireciona. */
export async function iniciarGoogle({ acao = 'entrar', pedido = '', outro = false, origem = '' } = {}) {
  const { url } = await pedir('/api/auth/social/iniciar', { provedor: 'google', acao, pedido, outro, origem });
  location.assign(url);
}

/** Consome o handoff ticket de 60 s na mesma origem para emitir __Host-vale (SameSite=Strict) ou concluir ação. */
export function concluirSocial(ticket) {
  return pedir('/api/auth/social/concluir', { ticket });
}

function iconeGoogle() {
  const ns = 'http://www.w3.org/2000/svg';
  const svg = document.createElementNS(ns, 'svg');
  svg.setAttribute('viewBox', '0 0 18 18');
  svg.setAttribute('width', '18');
  svg.setAttribute('height', '18');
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
  return svg;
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
        aoErro?.(x);
      }
    },
  }, iconeGoogle(), rotulo);
  return btn;
}

/** Divisor "ou" + botão Google para telas de login, /autorizar e /excluir-conta. */
export function blocoGoogle({ texto = 'Continuar com Google', aoClicar, aoErro } = {}) {
  return [
    el('div', { class: 'divisor-ou', role: 'separator', ariaLabel: 'ou' }, el('span', {}, 'ou')),
    botaoGoogle({ texto, aoClicar, aoErro }),
  ];
}

/** Diálogo para desconectar o Google de uma conta que possui senha local (exige senha atual). */
export function abrirDesvincularGoogle({ nome = '', aoConcluir }) {
  const inp = el('input', { id: 'ds-senha', name: 'current-password', type: 'password', autocomplete: 'current-password', required: true, maxLength: 200 });
  const olho = el('button', { type: 'button', class: 'fino', ariaLabel: 'Mostrar senha' }, 'Mostrar');
  const caps = el('p', { class: 'fraco', role: 'status' });
  const erro = el('p', { class: 'erro', role: 'alert' });
  const botao = el('button', { class: 'forte' }, 'Desconectar Google');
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
        await pedir('/api/auth/social/desvincular', { provedor: 'google', senhaAtual: inp.value });
        inp.value = ''; enviando = false; d.close(); aoConcluir?.();
        return;
      } catch (x) {
        erro.textContent = x.message;
        inp.setAttribute('aria-invalid', 'true');
        inp.focus(); inp.select();
      }
      enviando = false; botao.disabled = cancelar.disabled = false; botao.textContent = 'Desconectar Google';
      form.removeAttribute('aria-busy');
    },
  },
  el('h2', {}, 'Desconectar Google'),
  el('p', {}, 'Você continuará entrando com seu nome e senha local. Informe a senha atual para confirmar.'),
  el('input', { class: 'so-leitor', name: 'username', autocomplete: 'username', value: nome, readOnly: true, tabIndex: -1, ariaHidden: 'true' }),
  el('div', { class: 'entrada' }, el('label', { htmlFor: 'ds-senha' }, 'Senha atual'), el('div', { class: 'com-olho' }, inp, olho), caps),
  erro,
  el('div', { class: 'botoes' }, botao, cancelar));
  cuidarDaSenha(inp, olho, caps);
  const d = el('dialog', { id: 'desvincular-social', ariaLabel: 'Desconectar Google' }, form);
  d.addEventListener('cancel', ev => { if (enviando) ev.preventDefault(); });
  d.addEventListener('close', () => d.remove());
  document.body.append(d); d.showModal(); inp.focus({ preventScroll: true });
}

/** Cartão único de acesso e recuperação para Perfil → Conta (sem cartão aninhado). */
export function cartaoAcessoConta({ nome, acesso, avisar, aoTrocarSenha, aoAtualizar, extras = [] }) {
  if (!acesso) {
    return el('div', { class: 'cartao acesso-cartao' },
      el('div', { class: 'acesso-item' },
        el('div', { class: 'acesso-info' }, el('strong', {}, 'Senha local'), el('span', { class: 'fraco' }, 'Carregando dados de acesso…')),
        el('button', { class: 'fino', onclick: () => aoTrocarSenha(false) }, 'Trocar senha')));
  }
  const temSenha = !!acesso.temSenha;
  const ids = acesso.identidades ?? [];
  const google = ids.find(i => i.provedor === 'google');
  const itens = [];

  // 1. Senha local
  itens.push(el('div', { class: 'acesso-item' },
    el('div', { class: 'acesso-info' },
      el('strong', {}, 'Senha local'),
      el('span', { class: 'fraco' }, temSenha ? 'Ativa nesta conta.' : 'Ainda não definida (entrada pelo Google).')),
    el('button', { class: temSenha ? 'fino' : 'forte fino', onclick: () => aoTrocarSenha(!temSenha) }, temSenha ? 'Trocar senha' : 'Criar senha')));

  // 2. Google
  if (acesso.googleAtivo || google) {
    const unicoMetodo = !temSenha && ids.length <= 1;
    let acaoGoogle;
    if (google) {
      acaoGoogle = unicoMetodo
        ? el('button', { class: 'fino', disabled: true, title: 'Crie uma senha antes de desconectar o Google' }, 'Desconectar')
        : el('button', {
            class: 'fino',
            onclick: () => {
              if (temSenha) {
                abrirDesvincularGoogle({ nome, aoConcluir: () => { avisar('Conta Google desconectada.', 'bom'); aoAtualizar?.(); } });
              } else {
                pedir('/api/auth/social/desvincular', { provedor: 'google' })
                  .then(() => { avisar('Conta Google desconectada.', 'bom'); aoAtualizar?.(); })
                  .catch(x => avisar(x.message, 'ruim'));
              }
            },
          }, 'Desconectar');
    } else {
      acaoGoogle = botaoGoogle({
        texto: 'Conectar Google',
        classe: 'btn-social fino',
        aoClicar: () => iniciarGoogle({ acao: 'vincular' }),
        aoErro: x => avisar(x.message, 'ruim'),
      });
    }
    itens.push(el('div', { class: 'acesso-item' },
      el('div', { class: 'acesso-info' },
        el('strong', {}, 'Conta Google'),
        el('span', { class: 'fraco' }, google
          ? (google.email ? `Conectada (${google.email}).` : 'Conectada.') + (unicoMetodo ? ' Crie uma senha antes de desconectar.' : '')
          : 'Conecte para entrar sem digitar a senha.')),
      acaoGoogle));
  }

  for (const extra of extras) {
    if (extra) itens.push(extra);
  }
  return el('div', { class: 'cartao acesso-cartao' }, ...itens);
}
