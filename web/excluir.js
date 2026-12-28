// Excluir a conta: a janela aberta no Perfil e a página /excluir-conta, para quem não tem o jogo instalado.
import { el } from './dom.js';
import { cuidarDaSenha, pedir } from './sessao.js';
import { concluirSocial, iconeGoogle, iniciarGoogle, lerRetornoSocial, provedores } from './social.js';

const quando = ms => new Date(ms).toLocaleDateString('pt-BR', { day: 'numeric', month: 'long', year: 'numeric' });

function mostrarDesativada(lugar, apagaEm, { aoFechar, modoSocial = false } = {}) {
  const titulo = el('h2', { tabIndex: -1 }, 'Conta desativada');
  const voltaTexto = modoSocial
    ? 'Mudou de ideia? Até lá, entre no jogo de novo com a mesma conta Google: a exclusão é cancelada e seu personagem volta como estava.'
    : 'Mudou de ideia? Até lá, entre no jogo com o mesmo nome e senha: a exclusão é cancelada e seu personagem volta como estava.';
  lugar.replaceChildren(
    titulo,
    el('p', {}, `Ela será apagada de vez em ${quando(apagaEm)}.`),
    el('p', {}, voltaTexto),
    aoFechar ? el('div', { class: 'botoes' }, el('button', { type: 'button', class: 'forte', onclick: aoFechar }, 'Entendi')) : '',
  );
  titulo.focus();
}

/** Diálogo reutilizável para mostrar a confirmação após retorno do Google na exclusão pelo jogo. */
export function abrirConfirmacaoExclusao({ apagaEm }) {
  const lugar = el('div', { class: 'exclusao' });
  const d = el('dialog', { id: 'excluir', ariaLabel: 'Conta desativada' }, lugar);
  d.addEventListener('close', () => d.remove());
  document.body.append(d); d.showModal();
  mostrarDesativada(lugar, apagaEm, { aoFechar: () => d.close(), modoSocial: true });
}

/** Explica, pede a senha (ou reautenticação Google / confirmação de nome para contas sem senha) e troca pela data final. */
function montar({ nome = '', temSenha = true, googleAtivo = false, temGoogle = false, aoExcluir, aoFechar }) {
  const lugar = el('div', { class: 'exclusao' });
  const erro = el('p', { class: 'erro', role: 'alert' });
  const avisosBase = [
    el('h2', {}, 'Excluir minha conta'),
    el('p', {}, 'Você tem 7 dias para desistir: basta entrar no jogo de novo. Depois disso, não dá para recuperar:'),
    el('ul', {}, ...['O personagem, com níveis, equipamento, ouro e tudo o que está no cofre', 'Missões, conquistas e posição nos rankings', 'O nome, que fica livre para outra pessoa'].map(t => el('li', {}, t))),
    el('p', {}, 'Assim que você confirmar, o personagem sai do vale e do grupo, os anúncios no mercado são cancelados e a chave do agente e os aplicativos conectados param de funcionar.'),
  ];

  let ocupado = false;
  // Conta autenticada dentro do jogo SEM senha local
  if (nome && !temSenha) {
    if (googleAtivo && temGoogle) {
      let armado = false, armadoEm = 0, timer = 0;
      const rotulo = el('span', {}, 'Excluir com Google');
      const btnGoogle = el('button', {
        type: 'button',
        class: 'btn-social',
        onclick: async () => {
          if (ocupado) return;
          if (!armado) {
            armado = true; armadoEm = performance.now(); btnGoogle.classList.add('certeza'); rotulo.textContent = 'Confirmar?';
            clearTimeout(timer);
            timer = setTimeout(() => { armado = false; btnGoogle.classList.remove('certeza'); rotulo.textContent = 'Excluir com Google'; }, 4000);
            return;
          }
          if (performance.now() - armadoEm < 350) return;
          clearTimeout(timer); ocupado = true; btnGoogle.disabled = true; rotulo.textContent = 'Abrindo Google…'; erro.textContent = '';
          try { await iniciarGoogle({ acao: 'excluir', origem: 'jogo' }); }
          catch (x) { ocupado = false; armado = false; btnGoogle.classList.remove('certeza'); btnGoogle.disabled = false; rotulo.textContent = 'Excluir com Google'; erro.textContent = x.message; }
        },
      }, iconeGoogle(), rotulo);
      const bloco = el('div', { class: 'exclusao' },
        ...avisosBase,
        el('p', {}, `Sua conta ${nome} não usa senha local. Confirme entrando novamente na sua conta Google para desativar o personagem.`),
        erro,
        el('div', { class: 'botoes' }, btnGoogle, aoFechar && el('button', { type: 'button', onclick: () => { if (!ocupado) aoFechar(); } }, 'Cancelar')));
      lugar.append(bloco);
      return { lugar, foco: btnGoogle, ocupado: () => ocupado };
    }

    // Fallback seguro quando conta não tem senha e o provedor social está desligado
    const cConf = el('input', { id: 'ex-conf-nome', autocomplete: 'off', autocapitalize: 'none', required: true, minLength: 3, maxLength: 16, spellcheck: false, placeholder: nome });
    const botao = el('button', { class: 'certeza' }, 'Excluir minha conta');
    const form = el('form', {
      class: 'exclusao',
      method: 'post',
      onsubmit: async ev => {
        ev.preventDefault(); if (ocupado) return;
        ocupado = true; erro.textContent = ''; botao.textContent = 'Excluindo…'; form.setAttribute('aria-busy', 'true');
        try {
          const { apagaEm } = await pedir('/api/conta/excluir', { nome: cConf.value.trim(), confirmarNome: true });
          ocupado = false;
          mostrarDesativada(lugar, apagaEm, { aoFechar, modoSocial: true });
          aoExcluir?.();
          return;
        } catch (x) { erro.textContent = x.message; cConf.focus(); cConf.select(); }
        ocupado = false; botao.textContent = 'Excluir minha conta'; form.removeAttribute('aria-busy');
      },
    },
    ...avisosBase,
    el('div', { class: 'entrada' }, el('label', { htmlFor: 'ex-conf-nome' }, `Digite ${nome} para confirmar`), cConf),
    erro,
    el('div', { class: 'botoes' }, botao, aoFechar && el('button', { type: 'button', onclick: () => { if (!ocupado) aoFechar(); } }, 'Cancelar')));
    lugar.append(form);
    return { lugar, foco: cConf, ocupado: () => ocupado };
  }

  // Fluxo padrão com nome e senha (usado no Perfil com senha e na página pública /excluir-conta)
  const cNome = el('input', { id: 'ex-nome', name: 'username', autocomplete: 'username', autocapitalize: 'none', required: true, minLength: 3, maxLength: 16, spellcheck: false, value: nome, readOnly: !!nome });
  const cSenha = el('input', { id: 'ex-senha', name: 'password', type: 'password', autocomplete: 'current-password', required: true, maxLength: 200 });
  const olho = el('button', { type: 'button', class: 'fino', ariaLabel: 'Mostrar senha' }, 'Mostrar'), caps = el('p', { class: 'fraco', role: 'status' });
  const botao = el('button', { class: 'certeza' }, 'Excluir minha conta');
  const form = el('form', {
    class: 'exclusao',
    method: 'post',
    onsubmit: async ev => {
      ev.preventDefault(); if (ocupado) return; ocupado = true; erro.textContent = ''; botao.textContent = 'Excluindo…'; form.setAttribute('aria-busy', 'true');
      try {
        const { apagaEm } = await pedir('/api/conta/excluir', { nome: cNome.value.trim(), senha: cSenha.value }); cSenha.value = '';
        ocupado = false;
        mostrarDesativada(lugar, apagaEm, { aoFechar });
        aoExcluir?.();
        return;
      } catch (x) { erro.textContent = x.status === 401 ? (nome ? 'A senha não confere.' : x.message) : x.message; cSenha.focus(); cSenha.select(); }
      ocupado = false; botao.textContent = 'Excluir minha conta'; form.removeAttribute('aria-busy');
    },
  },
  ...avisosBase,
  el('div', { class: 'entrada' }, el('label', { htmlFor: 'ex-nome' }, 'Nome do personagem'), cNome),
  el('div', { class: 'entrada' }, el('label', { htmlFor: 'ex-senha' }, 'Senha'), el('div', { class: 'com-olho' }, cSenha, olho), caps),
  erro, el('div', { class: 'botoes' }, botao, aoFechar && el('button', { type: 'button', onclick: () => { if (!ocupado) aoFechar(); } }, 'Cancelar')));
  cuidarDaSenha(cSenha, olho, caps); lugar.append(form);

  // Na página pública /excluir-conta, oferece também exclusão para quem entra pelo Google
  const socialWrap = el('div', { class: 'exclusao', hidden: true });
  lugar.append(socialWrap);
  if (!nome) {
    provedores().then(p => {
      if (!p.google) return;
      let armado = false, armadoEm = 0, indo = false, timer = 0;
      const errSocial = el('p', { class: 'erro', role: 'alert' });
      const divOu = el('div', { class: 'divisor-ou', ariaHidden: 'true' }, el('span', {}, 'ou'));
      const rotulo = el('span', {}, 'Excluir com Google');
      const btn = el('button', {
        type: 'button',
        class: 'btn-social',
        onclick: async () => {
          if (indo) return;
          errSocial.textContent = '';
          if (!armado) {
            armado = true; armadoEm = performance.now(); btn.classList.add('certeza'); rotulo.textContent = 'Confirmar?';
            clearTimeout(timer);
            timer = setTimeout(() => { armado = false; btn.classList.remove('certeza'); rotulo.textContent = 'Excluir com Google'; }, 4000);
            return;
          }
          if (performance.now() - armadoEm < 350) return;
          clearTimeout(timer); indo = true; btn.disabled = true; rotulo.textContent = 'Abrindo Google…';
          try { await iniciarGoogle({ acao: 'excluir', origem: 'excluir' }); }
          catch (x) { indo = false; armado = false; btn.disabled = false; btn.classList.remove('certeza'); rotulo.textContent = 'Excluir com Google'; errSocial.textContent = x.message; }
        },
      }, iconeGoogle(), rotulo);
      socialWrap.replaceChildren(divOu, el('p', { class: 'fraco' }, 'Entrou com Google e não tem senha local? Confirme diretamente na sua conta Google.'), btn, errSocial);
      socialWrap.hidden = false;
    });
  }
  return { lugar, foco: nome ? cSenha : cNome, erro, ocupado: () => ocupado };
}

export function abrirExclusao({ nome, temSenha = true, googleAtivo = false, temGoogle = false, aoExcluir }) {
  const abridor = document.activeElement;
  const d = el('dialog', { id: 'excluir', ariaLabel: 'Excluir minha conta' });
  const { lugar, foco, ocupado } = montar({ nome, temSenha, googleAtivo, temGoogle, aoExcluir, aoFechar: () => d.close() });
  d.append(lugar);
  d.addEventListener('cancel', ev => { if (ocupado()) ev.preventDefault(); });
  d.addEventListener('close', () => { d.remove(); if (abridor?.isConnected) abridor.focus({ preventScroll: true }); });
  document.body.append(d); d.showModal(); foco.focus({ preventScroll: true });
}

const pagina = document.querySelector('#excluir-pagina');
if (pagina) {
  const ret = lerRetornoSocial();
  const { lugar, erro } = montar({});
  pagina.append(lugar);
  if (ret?.erro) {
    erro.textContent = ret.erro;
  } else if (ret?.ticket) {
    concluirSocial(ret.ticket)
      .then(r => { if (r.estado === 'excluido') mostrarDesativada(lugar, r.apagaEm, { modoSocial: true }); })
      .catch(x => { erro.textContent = x.message; });
  }
}
