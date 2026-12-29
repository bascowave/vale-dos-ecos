// Segurança da conta: confirmação reforçada (step-up 5 min) e painel de verificação em duas etapas (TOTP).
// Segue docs/DESIGN-SYSTEM.md: moldura humana (dourado), sem uso de --eco, texto sempre via dom.js (zero HTML dinâmico).
import { el } from './dom.js';
import { criarCampoCodigo, cuidarDaSenha, pedir } from './sessao.js';

const dataBR = ms => new Date(ms).toLocaleDateString('pt-BR', { day: 'numeric', month: 'long', year: 'numeric' });

/** Agrupa um segredo Base32 em blocos de 4 caracteres para leitura e digitação manual. */
export function formatarSegredo(s) {
  return String(s ?? '').replace(/\s+/g, '').replace(/(.{4})(?=.)/g, '$1 ');
}

/** Mostra modal #mfa-stepup para renovar a janela de 5 min de confirmação da sessão atual. */
export function confirmarStepUp({ motivo = 'Confirme o código do aplicativo autenticador para continuar.', token = null } = {}) {
  const focoAntes = document.activeElement;
  return new Promise(resolve => {
    const erroId = 'su-erro';
    const erro = el('p', { id: erroId, class: 'erro', role: 'alert' });
    const campo = criarCampoCodigo({ id: 'su-codigo', erroId, aoAlternar: () => { erro.textContent = ''; } });
    const botao = el('button', { class: 'forte' }, 'Confirmar');
    const cancelar = el('button', { type: 'button', onclick: () => { if (!enviando) fechar(false); } }, 'Cancelar');
    let enviando = false, resolvido = false;

    const fechar = (ok, dados = null) => {
      if (resolvido) return;
      resolvido = true;
      if (d.open) d.close();
      if (focoAntes && focoAntes !== document.body && focoAntes.isConnected) focoAntes.focus({ preventScroll: true });
      resolve({ ok, dados });
    };

    const form = el('form', {
      class: 'exclusao',
      method: 'post',
      onsubmit: async ev => {
        ev.preventDefault();
        if (enviando) return;
        const codigo = campo.inp.value.trim();
        if (!codigo) {
          erro.textContent = 'Informe o código de verificação.';
          campo.inp.setAttribute('aria-invalid', 'true');
          campo.inp.focus();
          return;
        }
        enviando = true;
        erro.textContent = '';
        botao.disabled = cancelar.disabled = true;
        botao.textContent = 'Confirmando…';
        form.setAttribute('aria-busy', 'true');
        try {
          const dados = await pedir('/api/mfa/confirmar', { codigo, recuperacao: campo.modoRecuperacao() }, token);
          enviando = false;
          fechar(true, dados);
          return;
        } catch (x) {
          erro.textContent = x.message;
          campo.inp.setAttribute('aria-invalid', 'true');
          campo.inp.focus();
          campo.inp.select();
        }
        enviando = false;
        botao.disabled = cancelar.disabled = false;
        botao.textContent = 'Confirmar';
        form.removeAttribute('aria-busy');
      },
    },
    el('h2', {}, 'Confirme que é você'),
    el('p', {}, motivo),
    el('p', { class: 'fraco' }, 'A confirmação vale por 5 minutos para ações sensíveis nesta aba.'),
    campo.bloco,
    erro,
    el('div', { class: 'botoes' }, botao, cancelar),
    el('div', { class: 'mfa-links' }, campo.alternar));

    const d = el('dialog', { id: 'mfa-stepup', ariaLabel: 'Confirme que é você' }, form);
    d.addEventListener('cancel', ev => { if (enviando) ev.preventDefault(); });
    d.addEventListener('close', () => { d.remove(); fechar(false); });
    document.body.append(d);
    d.showModal();
    campo.inp.focus({ preventScroll: true });
  });
}

/**
 * Executa uma ação sensível; se o servidor responder 403 com mfaNecessario,
 * abre #mfa-stepup e, se confirmado, refaz a ação automaticamente sem perder o contexto.
 */
export async function garantirStepUp(acao, { motivo, token = null } = {}) {
  try {
    return await acao();
  } catch (x) {
    if (!x?.mfaNecessario) throw x;
    const res = await confirmarStepUp({ motivo: motivo || x.message, token });
    if (!res.ok) throw Object.assign(new Error('Confirmação cancelada.'), { canceladoStepUp: true });
    return await acao();
  }
}

/** Monta a tela de exibição única dos 8 códigos de recuperação (com copiar, baixar .txt e trava de saída). */
function telaCodigos({ nome, codigos, tituloTexto, avisoTexto, aoConcluir, travarSaida }) {
  const textoArquivo = [
    'Vale dos Ecos — Códigos de recuperação',
    `Personagem: ${nome || 'sua conta'}`,
    `Gerados em: ${dataBR(Date.now())}`,
    '',
    'Cada código pode ser usado uma única vez se você perder acesso ao aplicativo autenticador.',
    '',
    ...codigos,
    '',
  ].join('\n');

  const statusCopia = el('p', { class: 'so-leitor', role: 'status' });
  const btnCopiar = el('button', {
    type: 'button',
    onclick: async () => {
      try {
        await navigator.clipboard.writeText(codigos.join('\n'));
        btnCopiar.textContent = 'Códigos copiados';
        statusCopia.textContent = 'Códigos de recuperação copiados.';
      } catch {
        btnCopiar.textContent = 'Selecione e copie';
        statusCopia.textContent = 'Não foi possível copiar automaticamente. Selecione e copie os códigos.';
      }
    },
  }, 'Copiar códigos');

  const btnBaixar = el('button', {
    type: 'button',
    onclick: () => {
      const blob = new Blob([textoArquivo], { type: 'text/plain;charset=utf-8' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      const slug = String(nome || 'conta').toLowerCase().replace(/[^a-z0-9_-]+/g, '-');
      a.download = `vale-dos-ecos-codigos-${slug}.txt`;
      document.body.append(a);
      a.click();
      a.remove();
      setTimeout(() => URL.revokeObjectURL(url), 1000);
      btnBaixar.textContent = 'Arquivo baixado';
      statusCopia.textContent = 'Arquivo com os códigos de recuperação baixado.';
    },
  }, 'Baixar .txt');

  const btnConcluir = el('button', { type: 'button', class: 'forte', disabled: true, onclick: () => aoConcluir() }, 'Concluir');
  const check = el('input', {
    type: 'checkbox',
    onchange: () => {
      const ok = check.checked;
      btnConcluir.disabled = !ok;
      travarSaida(!ok);
    },
  });

  const titulo = el('h2', { tabIndex: -1 }, tituloTexto);
  const bloco = el('div', { class: 'exclusao' },
    titulo,
    el('p', {}, avisoTexto),
    el('ul', { class: 'mfa-codigos', ariaLabel: 'Códigos de recuperação' }, codigos.map(c => el('li', {}, c))),
    el('div', { class: 'botoes' }, btnCopiar, btnBaixar),
    statusCopia,
    el('label', { class: 'chave' }, check, el('span', {}, 'Guardei os códigos em lugar seguro')),
    el('div', { class: 'botoes' }, btnConcluir),
  );
  travarSaida(true);
  return { bloco, foco: titulo };
}

function barraPassos(atual, temSenha = true) {
  const nomes = [temSenha ? 'Senha' : 'Conta', 'Aplicativo', 'Códigos'];
  return el('ol', { class: 'progresso-conta', ariaLabel: 'Etapas da ativação' },
    nomes.map((n, i) => {
      const idx = i + 1;
      const li = el('li', { class: idx < atual ? 'feito' : '' }, n, idx < atual ? el('span', { class: 'so-leitor' }, ' (feito)') : null);
      if (idx === atual) li.setAttribute('aria-current', 'step');
      return li;
    }),
  );
}

/** Janela de gestão e ativação da verificação em duas etapas em Perfil → Conta. */
export function abrirSeguranca({ nome = '', status = null, aoMudar } = {}) {
  const focoAntes = document.activeElement;
  let st = status ? { ...status } : null;
  let saidaTravada = false;
  let enviando = false;

  const corpo = el('div', { class: 'exclusao' });
  const d = el('dialog', { id: 'mfa-seguranca', ariaLabel: 'Segurança da conta' }, corpo);
  d.addEventListener('cancel', ev => { if (enviando || saidaTravada) ev.preventDefault(); });
  d.addEventListener('close', () => {
    d.remove();
    if (focoAntes && focoAntes !== document.body && focoAntes.isConnected) focoAntes.focus({ preventScroll: true });
  });

  const travarSaida = sim => { saidaTravada = !!sim; };
  const mostrar = (nos, foco) => {
    corpo.replaceChildren(...(Array.isArray(nos) ? nos : [nos]).filter(Boolean));
    d.scrollTop = 0;
    foco?.focus({ preventScroll: true });
  };

  function campoSenha(id, rotulo) {
    const inp = el('input', { id, name: 'current-password', type: 'password', autocomplete: 'current-password', required: true, maxLength: 200 });
    const olho = el('button', { type: 'button', class: 'fino', ariaLabel: 'Mostrar senha' }, 'Mostrar');
    const caps = el('p', { class: 'fraco', role: 'status' });
    cuidarDaSenha(inp, olho, caps);
    inp.addEventListener('input', () => inp.removeAttribute('aria-invalid'));
    const bloco = el('div', { class: 'entrada' }, el('label', { htmlFor: id }, rotulo), el('div', { class: 'com-olho' }, inp, olho), caps);
    return { inp, bloco };
  }

  const contaTemSenha = () => st?.temSenha !== false;

  // ---- Fluxo de ativação (3 passos) ----
  function passo1Senha() {
    travarSaida(false);
    const temSenha = contaTemSenha();
    const s = temSenha ? campoSenha('mfa-senha', 'Senha atual') : null;
    const erro = el('p', { id: 'mfa-p1-erro', class: 'erro', role: 'alert' });
    if (s) s.inp.setAttribute('aria-describedby', 'mfa-p1-erro');
    const btn = el('button', { class: 'forte' }, 'Continuar');
    const cancelar = el('button', { type: 'button', onclick: () => { if (!enviando) d.close(); } }, 'Cancelar');
    const form = el('form', {
      class: 'exclusao',
      method: 'post',
      onsubmit: async ev => {
        ev.preventDefault();
        if (enviando) return;
        enviando = true;
        erro.textContent = '';
        btn.disabled = cancelar.disabled = true;
        btn.textContent = temSenha ? 'Verificando…' : 'Preparando…';
        form.setAttribute('aria-busy', 'true');
        try {
          const cad = await pedir('/api/mfa/iniciar', s ? { senhaAtual: s.inp.value } : {});
          if (s) s.inp.value = '';
          enviando = false;
          passo2Aplicativo(cad);
          return;
        } catch (x) {
          erro.textContent = x.message;
          if (s) {
            s.inp.setAttribute('aria-invalid', 'true');
            s.inp.focus();
            s.inp.select();
          }
        }
        enviando = false;
        btn.disabled = cancelar.disabled = false;
        btn.textContent = 'Continuar';
        form.removeAttribute('aria-busy');
      },
    },
    el('h2', {}, 'Ativar verificação em duas etapas'),
    barraPassos(1, temSenha),
    el('p', {}, 'Use um aplicativo autenticador no celular ou no computador (como Aegis, Ente Auth, 1Password, Bitwarden ou Google Authenticator).'),
    !temSenha ? el('p', { class: 'fraco' }, 'Sua conta entra pelo Google (sem senha local). Depois de ativar, o código do autenticador também será pedido ao entrar com Google e em ações sensíveis.') : null,
    temSenha ? el('input', { class: 'so-leitor', name: 'username', autocomplete: 'username', value: nome, readOnly: true, tabIndex: -1, ariaHidden: 'true' }) : null,
    s?.bloco,
    erro,
    el('div', { class: 'botoes' }, btn, cancelar));
    mostrar(form, s ? s.inp : btn);
  }

  function passo2Aplicativo(cad) {
    travarSaida(false);
    const erro = el('p', { id: 'mfa-p2-erro', class: 'erro', role: 'alert' });
    const inp = el('input', {
      id: 'mfa-codigo-ativar',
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
    inp.setAttribute('aria-describedby', 'mfa-p2-erro');
    inp.addEventListener('input', () => inp.removeAttribute('aria-invalid'));

    const chaveFormatada = formatarSegredo(cad.segredo);
    const statusChave = el('p', { class: 'so-leitor', role: 'status' });
    const btnCopiarChave = el('button', {
      type: 'button',
      class: 'fino',
      onclick: async () => {
        try {
          await navigator.clipboard.writeText(cad.segredo);
          btnCopiarChave.textContent = 'Chave copiada';
          statusChave.textContent = 'Chave manual copiada.';
        } catch {
          btnCopiarChave.textContent = 'Selecione e copie';
          statusChave.textContent = 'Não foi possível copiar automaticamente. Selecione e copie a chave.';
        }
      },
    }, 'Copiar chave');

    const btn = el('button', { class: 'forte' }, 'Ativar verificação');
    const voltar = el('button', { type: 'button', onclick: () => { if (!enviando) passo1Senha(); } }, 'Voltar');
    const cancelar = el('button', { type: 'button', onclick: () => { if (!enviando) d.close(); } }, 'Cancelar');

    const form = el('form', {
      class: 'exclusao',
      method: 'post',
      onsubmit: async ev => {
        ev.preventDefault();
        if (enviando) return;
        const codigo = inp.value.trim();
        if (!codigo) {
          erro.textContent = 'Informe o código de 6 dígitos do aplicativo.';
          inp.setAttribute('aria-invalid', 'true');
          inp.focus();
          return;
        }
        enviando = true;
        erro.textContent = '';
        btn.disabled = voltar.disabled = cancelar.disabled = true;
        btn.textContent = 'Ativando…';
        form.setAttribute('aria-busy', 'true');
        try {
          const res = await pedir('/api/mfa/ativar', { codigo });
          enviando = false;
          aoMudar?.('');
          passo3Codigos(res.codigos);
          return;
        } catch (x) {
          erro.textContent = x.message;
          inp.setAttribute('aria-invalid', 'true');
          inp.focus();
          inp.select();
        }
        enviando = false;
        btn.disabled = voltar.disabled = cancelar.disabled = false;
        btn.textContent = 'Ativar verificação';
        form.removeAttribute('aria-busy');
      },
    },
    el('h2', {}, 'Conecte o aplicativo'),
    barraPassos(2, contaTemSenha()),
    el('p', {}, 'Leia o QR Code no aplicativo autenticador e digite abaixo o código de 6 dígitos que aparecer.'),
    el('div', { class: 'mfa-qr' }, el('img', { src: cad.qrDataUri, width: 200, height: 200, alt: 'QR Code para cadastrar o aplicativo autenticador' })),
    el('details', { class: 'mfa-manual' },
      el('summary', {}, 'Não consegue ler o QR Code? Inserir chave manualmente'),
      el('div', { class: 'mfa-manual-corpo' },
        el('p', { class: 'fraco' }, 'Escolha a opção TOTP (6 dígitos, 30 segundos) e informe esta chave:'),
        el('pre', {}, chaveFormatada),
        el('div', {}, btnCopiarChave),
        statusChave)),
    el('div', { class: 'entrada' }, el('label', { htmlFor: 'mfa-codigo-ativar' }, 'Código de verificação'), inp),
    erro,
    el('div', { class: 'botoes' }, btn, voltar, cancelar));
    mostrar(form, inp);
  }

  function passo3Codigos(codigos) {
    const { bloco, foco } = telaCodigos({
      nome,
      codigos,
      tituloTexto: 'Guarde seus códigos de recuperação',
      avisoTexto: 'Guarde estes 8 códigos em lugar seguro. Eles não serão mostrados de novo. Cada código substitui o aplicativo uma única vez.',
      travarSaida,
      aoConcluir: () => {
        travarSaida(false);
        d.close();
        aoMudar?.('Verificação em duas etapas ativada.');
      },
    });
    bloco.insertBefore(barraPassos(3, contaTemSenha()), bloco.children[1]);
    mostrar(bloco, foco);
  }

  // ---- Fluxo de gestão (quando MFA já está ativo) ----
  function painelGestao() {
    travarSaida(false);
    const titulo = el('h2', { tabIndex: -1 }, 'Segurança da conta');
    const codRest = st?.codigosRestantes ?? 0;
    const dispAtivos = st?.dispositivosAtivos ?? 0;
    const erroGeral = el('p', { class: 'erro', role: 'alert' });
    const avisoGeral = el('p', { class: 'fraco', role: 'status' });

    const areaAcao = el('div', { class: 'exclusao' });

    function abrirAcaoComSenha({ modo }) {
      const ehDesativar = modo === 'desativar';
      const temSenha = contaTemSenha();
      const s = temSenha ? campoSenha('mfa-acao-senha', 'Senha atual') : null;
      const erro = el('p', { id: 'mfa-acao-erro', class: 'erro', role: 'alert' });
      if (s) s.inp.setAttribute('aria-describedby', 'mfa-acao-erro');
      const btnConfirmar = el('button', { class: ehDesativar ? 'certeza' : 'forte' }, ehDesativar ? 'Desativar verificação' : 'Gerar novos códigos');
      const btnVoltar = el('button', { type: 'button', onclick: () => { if (!enviando) areaAcao.replaceChildren(); } }, 'Cancelar');

      const form = el('form', {
        class: 'exclusao mfa-secao',
        method: 'post',
        onsubmit: async ev => {
          ev.preventDefault();
          if (enviando) return;
          enviando = true;
          erro.textContent = '';
          btnConfirmar.disabled = btnVoltar.disabled = true;
          btnConfirmar.textContent = ehDesativar ? 'Desativando…' : 'Gerando…';
          form.setAttribute('aria-busy', 'true');
          const corpo = s ? { senhaAtual: s.inp.value } : {};
          try {
            if (ehDesativar) {
              await garantirStepUp(
                () => pedir('/api/mfa/desativar', corpo),
                { motivo: 'Confirme o código do autenticador para desativar a verificação em duas etapas.' },
              );
              if (s) s.inp.value = '';
              enviando = false;
              d.close();
              aoMudar?.('Verificação em duas etapas desativada.');
              return;
            }
            const res = await garantirStepUp(
              () => pedir('/api/mfa/codigos/regenerar', corpo),
              { motivo: 'Confirme o código do autenticador para gerar novos códigos de recuperação.' },
            );
            if (s) s.inp.value = '';
            enviando = false;
            const { bloco, foco } = telaCodigos({
              nome,
              codigos: res.codigos,
              tituloTexto: 'Novos códigos de recuperação',
              avisoTexto: 'Os códigos anteriores foram invalidados. Guarde estes 8 códigos em lugar seguro. Eles não serão mostrados de novo.',
              travarSaida,
              aoConcluir: () => {
                travarSaida(false);
                d.close();
                aoMudar?.('Novos códigos de recuperação gerados.');
              },
            });
            mostrar(bloco, foco);
            return;
          } catch (x) {
            if (!x.canceladoStepUp) {
              erro.textContent = x.message;
              if (s) {
                s.inp.setAttribute('aria-invalid', 'true');
                s.inp.focus();
                s.inp.select();
              }
            }
          }
          enviando = false;
          btnConfirmar.disabled = btnVoltar.disabled = false;
          btnConfirmar.textContent = ehDesativar ? 'Desativar verificação' : 'Gerar novos códigos';
          form.removeAttribute('aria-busy');
        },
      },
      el('strong', {}, ehDesativar ? 'Confirmar desativação' : 'Confirmar novos códigos'),
      el('p', { class: 'fraco' }, ehDesativar
        ? (temSenha
          ? 'Sua conta voltará a pedir apenas nome e senha. Os códigos de recuperação e navegadores confiáveis serão apagados.'
          : 'Sua conta deixará de exigir o código do autenticador. Os códigos de recuperação e navegadores confiáveis serão apagados.')
        : 'Gerar novos códigos invalida imediatamente todos os anteriores.'),
      temSenha ? el('input', { class: 'so-leitor', name: 'username', autocomplete: 'username', value: nome, readOnly: true, tabIndex: -1, ariaHidden: 'true' }) : null,
      s?.bloco,
      erro,
      el('div', { class: 'botoes' }, btnConfirmar, btnVoltar));
      areaAcao.replaceChildren(form);
      (s ? s.inp : btnConfirmar).focus({ preventScroll: true });
    }

    let confirmarRevogar = false, timerRevogar = 0;
    const btnRevogar = el('button', {
      type: 'button',
      disabled: dispAtivos === 0,
      onclick: async () => {
        if (enviando || dispAtivos === 0) return;
        if (!confirmarRevogar) {
          confirmarRevogar = true;
          btnRevogar.className = 'certeza';
          btnRevogar.textContent = 'Confirmar revogação';
          clearTimeout(timerRevogar);
          timerRevogar = setTimeout(() => {
            confirmarRevogar = false;
            btnRevogar.className = '';
            btnRevogar.textContent = 'Revogar navegadores';
          }, 4000);
          return;
        }
        clearTimeout(timerRevogar);
        confirmarRevogar = false;
        enviando = true;
        erroGeral.textContent = '';
        btnRevogar.disabled = true;
        btnRevogar.textContent = 'Revogando…';
        try {
          await pedir('/api/mfa/dispositivos/revogar');
          st = { ...st, dispositivosAtivos: 0 };
          enviando = false;
          aoMudar?.('Navegadores confiáveis revogados.');
          painelGestao();
          return;
        } catch (x) {
          erroGeral.textContent = x.message;
        }
        enviando = false;
        btnRevogar.className = '';
        btnRevogar.disabled = false;
        btnRevogar.textContent = 'Revogar navegadores';
      },
    }, 'Revogar navegadores');

    const textoCodigos = codRest === 0
      ? 'Nenhum código de recuperação restante: gere novos para não perder o acesso.'
      : codRest <= 2
        ? `Resta${codRest === 1 ? '' : 'm'} ${codRest} código${codRest === 1 ? '' : 's'} de recuperação: gere novos para não perder o acesso.`
        : `Códigos de recuperação restantes: ${codRest} de 8.`;

    const textoDisp = dispAtivos === 0
      ? 'Nenhum navegador confiável ativo.'
      : `${dispAtivos} navegador${dispAtivos === 1 ? ' confiável ativo' : 'es confiáveis ativos'}.`;

    const fecharBtn = el('button', { type: 'button', onclick: () => { if (!enviando) d.close(); } }, 'Fechar');

    mostrar([
      titulo,
      el('div', { class: 'linha' },
        el('strong', {}, 'Verificação em duas etapas'),
        el('span', { class: 'mfa-status ativa' }, 'Ativa')),
      st?.ativadoEm ? el('p', { class: 'fraco' }, `Ativada em ${dataBR(st.ativadoEm)}.`) : null,
      el('div', { class: 'mfa-secao' },
        el('strong', {}, 'Códigos de recuperação'),
        el('p', { class: codRest <= 2 ? 'erro' : 'fraco' }, textoCodigos),
        el('div', { class: 'botoes' }, el('button', { type: 'button', onclick: () => abrirAcaoComSenha({ modo: 'regenerar' }) }, 'Gerar novos códigos'))),
      el('div', { class: 'mfa-secao' },
        el('strong', {}, 'Navegadores confiáveis'),
        el('p', { class: 'fraco' }, `${textoDisp} Navegadores confiáveis pulam o código apenas ao entrar por até 30 dias.`),
        el('div', { class: 'botoes' }, btnRevogar)),
      el('div', { class: 'mfa-secao' },
        el('strong', {}, 'Desativar verificação'),
        el('p', { class: 'fraco' }, contaTemSenha() ? 'Exige sua senha atual e um código de verificação recente.' : 'Exige um código de verificação recente.'),
        el('div', { class: 'botoes' }, el('button', { type: 'button', onclick: () => abrirAcaoComSenha({ modo: 'desativar' }) }, 'Desativar verificação'))),
      areaAcao,
      erroGeral,
      avisoGeral,
      el('div', { class: 'botoes' }, fecharBtn),
    ], titulo);
  }

  document.body.append(d);
  d.showModal();

  if (st) {
    if (!st.disponivel && !st.ativo) {
      const t = el('h2', { tabIndex: -1 }, 'Segurança da conta');
      mostrar([t, el('p', {}, 'A verificação em duas etapas não está ativada neste servidor.'), el('div', { class: 'botoes' }, el('button', { type: 'button', onclick: () => d.close() }, 'Fechar'))], t);
    } else if (st.ativo) {
      painelGestao();
    } else {
      passo1Senha();
    }
    return;
  }

  // Fallback: busca status se ainda não foi carregado.
  const carregando = el('p', { class: 'fraco' }, 'Carregando segurança da conta…');
  mostrar(carregando);
  pedir('/api/mfa/status').then(res => {
    st = res;
    if (!st.disponivel && !st.ativo) {
      const t = el('h2', { tabIndex: -1 }, 'Segurança da conta');
      mostrar([t, el('p', {}, 'A verificação em duas etapas não está ativada neste servidor.'), el('div', { class: 'botoes' }, el('button', { type: 'button', onclick: () => d.close() }, 'Fechar'))], t);
    } else if (st.ativo) {
      painelGestao();
    } else {
      passo1Senha();
    }
  }).catch(x => {
    const t = el('h2', { tabIndex: -1 }, 'Segurança da conta');
    mostrar([t, el('p', { class: 'erro', role: 'alert' }, x.message), el('div', { class: 'botoes' }, el('button', { type: 'button', onclick: () => d.close() }, 'Fechar'))], t);
  });
}
