// Página /recuperar: pedir link de recuperação, redefinir senha (#redefinir=...) e confirmar e-mail (#verificar=...).
import { el } from './dom.js';
import { cuidarDaSenha, pedir } from './sessao.js';
import { provedores } from './social.js';

const lugar = document.querySelector('#recuperar-pagina');

function lerHashRecuperacao() {
  const raw = location.hash.startsWith('#') ? location.hash.slice(1) : '';
  if (!raw) return null;
  const p = new URLSearchParams(raw);
  const redefinir = p.get('redefinir');
  const verificar = p.get('verificar');
  if (!redefinir && !verificar) return null;
  history.replaceState(null, '', location.pathname + location.search);
  return { redefinir: redefinir ?? '', verificar: verificar ?? '' };
}

function mostrarAviso(titulo, textos, acao = null) {
  const h2 = el('h2', { tabIndex: -1 }, titulo);
  lugar.replaceChildren(
    el('div', { class: 'exclusao' },
      h2,
      ...textos.map(t => el('p', {}, t)),
      acao && el('div', { class: 'botoes' }, acao)),
  );
  h2.focus();
}

function montarPedido() {
  const cIdent = el('input', { id: 'rec-ident', autocomplete: 'username', autocapitalize: 'none', required: true, maxLength: 254, spellcheck: false, placeholder: 'Nome ou e-mail confirmado' });
  const erro = el('p', { class: 'erro', role: 'alert' });
  const botao = el('button', { class: 'forte' }, 'Enviar link de recuperação');
  let enviando = false;
  const form = el('form', {
    class: 'exclusao',
    method: 'post',
    onsubmit: async ev => {
      ev.preventDefault();
      if (enviando) return;
      enviando = true; erro.textContent = ''; botao.disabled = true; botao.textContent = 'Enviando…';
      form.setAttribute('aria-busy', 'true');
      try {
        const r = await pedir('/api/recuperar/pedir', { identificador: cIdent.value.trim() });
        mostrarAviso('Pedido recebido', [
          r.mensagem ?? 'Se houver uma conta com e-mail verificado para esses dados, enviamos um link de recuperação.',
          'Confira também a caixa de spam. O link vale por 15 minutos e funciona uma única vez.',
        ], el('a', { class: 'btn-link forte', href: '/' }, 'Voltar para entrar'));
        return;
      } catch (x) {
        erro.textContent = x.message;
        cIdent.focus();
      }
      enviando = false; botao.disabled = false; botao.textContent = 'Enviar link de recuperação';
      form.removeAttribute('aria-busy');
    },
  },
  el('h2', {}, 'Recuperar senha'),
  el('p', {}, 'Informe o nome do personagem ou o e-mail que você confirmou na conta. Se houver um e-mail confirmado, enviaremos um link válido por 15 minutos.'),
  el('div', { class: 'entrada' }, el('label', { htmlFor: 'rec-ident' }, 'Personagem ou e-mail'), cIdent),
  erro,
  el('div', { class: 'botoes' }, botao));
  lugar.replaceChildren(form);
  cIdent.focus();
}

function montarRedefinir(token) {
  const campo = (id, name, auto) => {
    const inp = el('input', { id, name, type: 'password', autocomplete: auto, required: true, minLength: 8, maxLength: 200 });
    const olho = el('button', { type: 'button', class: 'fino', ariaLabel: 'Mostrar senha' }, 'Mostrar');
    const caps = el('p', { class: 'fraco', role: 'status' });
    return { inp, olho, caps };
  };
  const nova = campo('rec-nova', 'new-password', 'new-password');
  nova.inp.setAttribute('aria-describedby', 'rec-dica');
  const confirma = campo('rec-conf', 'confirm-password', 'new-password');
  const erro = el('p', { class: 'erro', role: 'alert' });
  const botao = el('button', { class: 'forte' }, 'Salvar nova senha');
  let enviando = false;
  const marcar = (c, msg) => {
    nova.inp.removeAttribute('aria-invalid'); confirma.inp.removeAttribute('aria-invalid');
    erro.textContent = msg; c.setAttribute('aria-invalid', 'true'); c.focus(); c.select();
  };
  for (const c of [nova.inp, confirma.inp]) c.addEventListener('input', () => c.removeAttribute('aria-invalid'));

  const form = el('form', {
    class: 'exclusao',
    method: 'post',
    onsubmit: async ev => {
      ev.preventDefault();
      if (enviando) return;
      erro.textContent = '';
      if (nova.inp.value !== confirma.inp.value) { marcar(confirma.inp, 'As duas novas senhas não conferem.'); return; }
      enviando = true; botao.disabled = true; botao.textContent = 'Salvando…';
      form.setAttribute('aria-busy', 'true');
      try {
        const r = await pedir('/api/recuperar/redefinir', { token, novaSenha: nova.inp.value });
        nova.inp.value = confirma.inp.value = '';
        mostrarAviso('Senha redefinida', [
          r.nome ? `A senha de ${r.nome} foi atualizada.` : 'Sua senha foi atualizada.',
          'Sessões abertas em navegadores, a chave do agente e os aplicativos conectados foram desligados na hora. Depois é preciso conectar o agente de novo.',
        ], el('a', { class: 'btn-link forte', href: '/' }, 'Entrar no vale'));
        return;
      } catch (x) {
        if (x.status === 410) {
          mostrarAviso('Link vencido ou já usado', [x.message], el('a', { class: 'btn-link forte', href: '/recuperar' }, 'Pedir novo link'));
          return;
        }
        if (x.status === 400) marcar(nova.inp, x.message);
        else erro.textContent = x.message;
      }
      enviando = false; botao.disabled = false; botao.textContent = 'Salvar nova senha';
      form.removeAttribute('aria-busy');
    },
  },
  el('h2', {}, 'Nova senha'),
  el('p', {}, 'Escolha uma nova senha para voltar ao vale. Ao salvar, as sessões abertas em navegadores, a chave do agente e os aplicativos conectados serão desligados; depois é preciso conectar o agente de novo.'),
  el('div', { class: 'entrada' }, el('label', { htmlFor: 'rec-nova' }, 'Nova senha'), el('div', { class: 'com-olho' }, nova.inp, nova.olho), el('span', { class: 'fraco', id: 'rec-dica' }, '8 caracteres ou mais; uma frase curta funciona bem.'), nova.caps),
  el('div', { class: 'entrada' }, el('label', { htmlFor: 'rec-conf' }, 'Confirmar nova senha'), el('div', { class: 'com-olho' }, confirma.inp, confirma.olho), confirma.caps),
  erro,
  el('div', { class: 'botoes' }, botao));
  cuidarDaSenha(nova.inp, nova.olho, nova.caps);
  cuidarDaSenha(confirma.inp, confirma.olho, confirma.caps);
  lugar.replaceChildren(form);
  nova.inp.focus();
}

async function iniciar() {
  if (!lugar) return;
  const h = lerHashRecuperacao();
  if (h?.verificar) {
    mostrarAviso('Confirmando e-mail…', ['Aguarde um instante.']);
    try {
      const r = await pedir('/api/conta/email/confirmar', { token: h.verificar });
      mostrarAviso('E-mail confirmado', [
        `O endereço ${r.email} agora está ligado à sua conta para recuperação de senha.`,
      ], el('a', { class: 'btn-link forte', href: '/' }, 'Voltar ao jogo'));
    } catch (x) {
      mostrarAviso('Não foi possível confirmar', [x.message], el('a', { class: 'btn-link', href: '/' }, 'Voltar ao jogo'));
    }
    return;
  }
  if (h?.redefinir) {
    montarRedefinir(h.redefinir);
    return;
  }
  const p = await provedores();
  if (!p.email) {
    mostrarAviso('Recuperação por e-mail desligada', [
      'Este servidor não tem envio de e-mail configurado no momento.',
    ], el('a', { class: 'btn-link', href: '/' }, 'Voltar ao jogo'));
    return;
  }
  montarPedido();
}

addEventListener('hashchange', iniciar);
iniciar();
