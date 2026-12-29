// Segurança da conta: confirmação reforçada (step-up 5 min), verificação em duas etapas (TOTP),
// dispositivos conectados (sessões ativas e navegadores confiáveis) e atividade recente de segurança.
// Segue docs/DESIGN-SYSTEM.md: moldura humana (dourado), --eco apenas para eventos do agente/apps,
// texto sempre via dom.js (zero HTML dinâmico).
import { el } from './dom.js';
import { criarCampoCodigo, cuidarDaSenha, pedir } from './sessao.js';

const dataBR = ms => new Date(ms).toLocaleDateString('pt-BR', { day: 'numeric', month: 'long', year: 'numeric' });
const dataCurta = ms => new Date(ms).toLocaleDateString('pt-BR', { day: 'numeric', month: 'short' }).replace(/\.$/, '');
const dataHoraBR = ms => new Date(ms).toLocaleString('pt-BR', { day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit' });
const dataHoraCurta = ms => `${dataCurta(ms)}, ${new Date(ms).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' })}`;

/** Formata um timestamp (ms) de forma relativa curta para metadados de aparelhos. */
function tempoRelativo(ms) {
  if (!ms || ms <= 0) return 'sem registro';
  const diff = Math.max(0, Date.now() - ms);
  const min = Math.floor(diff / 60_000);
  if (min < 1) return 'agora';
  if (min < 60) return `há ${min} min`;
  const h = Math.floor(min / 60);
  if (h < 24) return `há ${h} h`;
  const dias = Math.floor(h / 24);
  if (dias < 7) return `há ${dias} d`;
  return `em ${dataCurta(ms)}`;
}

function noTempo(ms, texto) {
  if (!ms || ms <= 0) return el('span', {}, texto);
  return el('time', { dateTime: new Date(ms).toISOString(), title: dataHoraBR(ms) }, texto);
}

/** Agrupa um segredo Base32 em blocos de 4 caracteres para leitura e digitação manual. */
export function formatarSegredo(s) {
  return String(s ?? '').replace(/\s+/g, '').replace(/(.{4})(?=.)/g, '$1 ');
}

/** Classificação semântica da trilha de segurança seguindo docs/DESIGN-SYSTEM.md. */
function classeEventoSeguranca(tipo) {
  switch (tipo) {
    case 'chave_eco_criada':
    case 'chave_eco_revogada':
    case 'oauth_autorizado':
    case 'oauth_revogado':
      return 'seg-ev-eco';
    case 'mfa_desativado':
    case 'mfa_recuperacao_usado':
    case 'exclusao_agendada':
      return 'seg-ev-perigo';
    case 'senha_alterada':
    case 'mfa_ativado':
    case 'mfa_codigos_regenerados':
    case 'exclusao_cancelada':
    case 'social_vinculado':
    case 'email_verificado':
    case 'senha_recuperada':
      return 'seg-ev-bom';
    default:
      return 'seg-ev-neutro';
  }
}

function tituloEventoExibicao(ev) {
  const base = ev?.titulo || 'Atividade de segurança';
  if ((ev?.tipo === 'oauth_autorizado' || ev?.tipo === 'oauth_revogado') && ev?.detalhe) {
    return `${base}: ${ev.detalhe}`;
  }
  return base;
}

function contextoEventoExibicao(ev) {
  if (ev?.tipo === 'oauth_autorizado' || ev?.tipo === 'oauth_revogado') return '';
  return ev?.detalhe || '';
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

/**
 * Janela unificada de Segurança da conta em Perfil → Conta, disponível para contas com e sem autenticador.
 * Organizada nas abas Autenticador, Aparelhos e Atividade (ocultadas apenas durante o assistente de ativação MFA).
 */
export function abrirSeguranca({ nome = '', status = null, abaInicial = 'autenticador', aoMudar } = {}) {
  const focoAntes = document.activeElement;
  let st = status ? { ...status } : null;
  let aba = ['autenticador', 'aparelhos', 'atividade'].includes(abaInicial) ? abaInicial : 'autenticador';
  let saidaTravada = false;
  let enviando = false;

  // Estado sob demanda das abas Aparelhos e Atividade.
  let disp = null, dispCarregando = false, dispErro = '';
  let atv = null, atvCarregando = false, atvErro = '', atvVisiveis = 6;
  let avisoGlobal = '', erroGlobal = '';

  // Confirmação em dois cliques centralizada (trava de 350 ms + 4 s, limpa ao trocar aba ou fechar).
  let pedindo = null;
  function limparConfirmacoes() {
    if (!pedindo) return;
    clearTimeout(pedindo.fim);
    const anterior = pedindo;
    pedindo = null;
    anterior.soltar?.();
  }
  function botaoConfirma(chave, texto, acao, { className = '', disabled = false, title = '', ariaLabel = '' } = {}) {
    const props = { type: 'button', class: className, disabled };
    if (title) props.title = title;
    if (ariaLabel) props.ariaLabel = ariaLabel;
    const btn = el('button', props, texto);
    const repintar = () => {
      const armado = pedindo?.chave === chave;
      btn.textContent = armado ? 'Confirmar?' : texto;
      btn.classList.toggle('certeza', armado);
    };
    btn.addEventListener('click', () => {
      if (enviando || btn.disabled) return;
      if (pedindo?.chave === chave) {
        if (performance.now() - pedindo.em < 350) return; // impede duplo toque acidental
        clearTimeout(pedindo.fim);
        pedindo = null;
        repintar();
        acao(btn);
        return;
      }
      limparConfirmacoes();
      pedindo = {
        chave,
        em: performance.now(),
        soltar: repintar,
        fim: setTimeout(() => {
          if (pedindo?.chave === chave) {
            pedindo = null;
            repintar();
          }
        }, 4000),
      };
      repintar();
    });
    return btn;
  }

  const corpo = el('div', { class: 'exclusao' });
  const d = el('dialog', { id: 'mfa-seguranca', ariaLabel: 'Segurança da conta' }, corpo);
  d.addEventListener('cancel', ev => { if (enviando || saidaTravada) ev.preventDefault(); });
  d.addEventListener('close', () => {
    limparConfirmacoes();
    d.remove();
    if (focoAntes && focoAntes !== document.body && focoAntes.isConnected) focoAntes.focus({ preventScroll: true });
  });

  const travarSaida = sim => { saidaTravada = !!sim; };
  // Estrutura persistente do painel principal (cabeçalho + abas não são recriados ao trocar aba ou carregar dados).
  let painelMontado = false;
  let painelTitulo = null;
  let painelBotoesAba = {};
  let painelConteudo = null;
  let painelErro = null;
  let painelAviso = null;

  const mostrar = (nos, foco = null) => {
    limparConfirmacoes();
    painelMontado = false;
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

  async function recarregarStatus() {
    try {
      st = await pedir('/api/mfa/status');
    } catch {
      // mantém estado atual em caso de falha transitória
    }
  }

  async function carregarDispositivos(forcar = false) {
    if (dispCarregando || (disp && !forcar)) return;
    dispCarregando = true;
    dispErro = '';
    if (aba === 'aparelhos') renderPainel({ manterFoco: true });
    try {
      disp = await pedir('/api/conta/dispositivos');
      if (st) {
        st = { ...st, sessoesAtivas: disp.totalSessoes, dispositivosAtivos: disp.totalConfiaveis, ativo: disp.mfaAtivo };
      }
    } catch (x) {
      dispErro = x.message;
    }
    dispCarregando = false;
    if (d.open && aba === 'aparelhos') renderPainel({ manterFoco: true });
  }

  async function carregarAtividade(forcar = false) {
    if (atvCarregando || (atv && !forcar)) return;
    atvCarregando = true;
    atvErro = '';
    if (aba === 'atividade') renderPainel({ manterFoco: true });
    try {
      const res = await pedir('/api/conta/seguranca/atividade', { limite: 30 });
      atv = Array.isArray(res.eventos) ? res.eventos : [];
    } catch (x) {
      atvErro = x.message;
    }
    atvCarregando = false;
    if (d.open && aba === 'atividade') renderPainel({ manterFoco: true });
  }

  // ---- Fluxo de ativação MFA (3 passos, oculta as abas) ----
  function passo1Senha() {
    travarSaida(false);
    const temSenha = contaTemSenha();
    const s = temSenha ? campoSenha('mfa-senha', 'Senha atual') : null;
    const erro = el('p', { id: 'mfa-p1-erro', class: 'erro', role: 'alert' });
    if (s) s.inp.setAttribute('aria-describedby', 'mfa-p1-erro');
    const btn = el('button', { class: 'forte' }, 'Continuar');
    const voltar = el('button', { type: 'button', onclick: () => { if (!enviando) { aba = 'autenticador'; renderPainel({ focarTitulo: true }); } } }, 'Voltar');
    const form = el('form', {
      class: 'exclusao',
      method: 'post',
      onsubmit: async ev => {
        ev.preventDefault();
        if (enviando) return;
        enviando = true;
        erro.textContent = '';
        btn.disabled = voltar.disabled = true;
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
        btn.disabled = voltar.disabled = false;
        btn.textContent = 'Continuar';
        form.removeAttribute('aria-busy');
      },
    },
    el('h2', {}, 'Ativar verificação em duas etapas'),
    barraPassos(1, temSenha),
    el('p', {}, 'Use um aplicativo autenticador no celular ou no computador (como Aegis, Ente Auth, 1Password, Bitwarden ou Google Authenticator).'),
    !temSenha ? el('p', { class: 'fraco' }, 'Sua conta usa acesso externo (sem senha local). Depois de ativar, o código do autenticador também será pedido ao entrar e em ações sensíveis.') : null,
    temSenha ? el('input', { class: 'so-leitor', name: 'username', autocomplete: 'username', value: nome, readOnly: true, tabIndex: -1, ariaHidden: 'true' }) : null,
    s?.bloco,
    erro,
    el('div', { class: 'botoes' }, btn, voltar));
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
    const cancelar = el('button', { type: 'button', onclick: () => { if (!enviando) { aba = 'autenticador'; renderPainel({ focarTitulo: true }); } } }, 'Cancelar');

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
          atv = null;
          disp = null;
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
      aoConcluir: async () => {
        travarSaida(false);
        await recarregarStatus();
        avisoGlobal = 'Verificação em duas etapas ativada.';
        aba = 'autenticador';
        aoMudar?.('Verificação em duas etapas ativada.');
        renderPainel({ focarTitulo: true });
      },
    });
    bloco.insertBefore(barraPassos(3, contaTemSenha()), bloco.children[1]);
    mostrar(bloco, foco);
  }

  // ---- Aba 1: Autenticador ----
  function conteudoAutenticador() {
    if (!st) {
      return [el('p', { class: 'fraco' }, 'Carregando estado do autenticador…')];
    }
    if (!st.disponivel && !st.ativo) {
      return [
        el('div', { class: 'linha' },
          el('strong', {}, 'Verificação em duas etapas'),
          el('span', { class: 'mfa-status indisponivel' }, 'Indisponível')),
        el('p', { class: 'fraco' }, 'A verificação em duas etapas não está ativada neste servidor. Você ainda pode gerenciar seus aparelhos e acompanhar a atividade da conta nas outras abas.'),
      ];
    }
    if (!st.ativo) {
      return [
        el('div', { class: 'linha' },
          el('strong', {}, 'Verificação em duas etapas'),
          el('span', { class: 'mfa-status desativada' }, 'Desativada')),
        el('p', { class: 'fraco' }, 'Proteja sua conta com um aplicativo autenticador na entrada e em ações sensíveis (troca de senha, chave do agente, aplicativos e exclusão).'),
        el('div', { class: 'botoes' }, el('button', { type: 'button', class: 'forte', onclick: () => passo1Senha() }, 'Ativar autenticador')),
      ];
    }

    const codRest = st.codigosRestantes ?? 0;
    const dispAtivos = st.dispositivosAtivos ?? 0;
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
              disp = null;
              atv = null;
              await recarregarStatus();
              avisoGlobal = 'Verificação em duas etapas desativada.';
              aoMudar?.('Verificação em duas etapas desativada.');
              renderPainel({ focarTitulo: true });
              return;
            }
            const res = await garantirStepUp(
              () => pedir('/api/mfa/codigos/regenerar', corpo),
              { motivo: 'Confirme o código do autenticador para gerar novos códigos de recuperação.' },
            );
            if (s) s.inp.value = '';
            enviando = false;
            atv = null;
            const { bloco, foco } = telaCodigos({
              nome,
              codigos: res.codigos,
              tituloTexto: 'Novos códigos de recuperação',
              avisoTexto: 'Os códigos anteriores foram invalidados. Guarde estes 8 códigos em lugar seguro. Eles não serão mostrados de novo.',
              travarSaida,
              aoConcluir: async () => {
                travarSaida(false);
                await recarregarStatus();
                avisoGlobal = 'Novos códigos de recuperação gerados.';
                aoMudar?.('Novos códigos de recuperação gerados.');
                renderPainel({ focarTitulo: true });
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

    const textoCodigos = codRest === 0
      ? 'Nenhum código de recuperação restante: gere novos para não perder o acesso.'
      : codRest <= 2
        ? `Resta${codRest === 1 ? '' : 'm'} ${codRest} código${codRest === 1 ? '' : 's'} de recuperação: gere novos para não perder o acesso.`
        : `Códigos de recuperação restantes: ${codRest} de 8.`;

    const textoDisp = dispAtivos === 0
      ? 'Nenhum navegador confiável salvo.'
      : `${dispAtivos} navegador${dispAtivos === 1 ? ' confiável ativo' : 'es confiáveis ativos'}.`;

    return [
      el('div', { class: 'linha' },
        el('strong', {}, 'Verificação em duas etapas'),
        el('span', { class: 'mfa-status ativa' }, 'Ativa')),
      st.ativadoEm ? el('p', { class: 'fraco' }, `Ativada em ${dataBR(st.ativadoEm)}.`) : null,
      el('div', { class: 'mfa-secao' },
        el('strong', {}, 'Códigos de recuperação'),
        el('p', { class: codRest <= 2 ? 'erro' : 'fraco' }, textoCodigos),
        el('div', { class: 'botoes' }, el('button', { type: 'button', onclick: () => abrirAcaoComSenha({ modo: 'regenerar' }) }, 'Gerar novos códigos'))),
      el('div', { class: 'mfa-secao' },
        el('strong', {}, 'Navegadores confiáveis'),
        el('p', { class: 'fraco' }, `${textoDisp} Você pode ver e remover cada navegador na aba Aparelhos.`),
        el('div', { class: 'acoes' }, el('button', { type: 'button', class: 'fino', onclick: () => trocarAba('aparelhos') }, 'Gerenciar aparelhos'))),
      el('div', { class: 'mfa-secao' },
        el('strong', {}, 'Desativar verificação'),
        el('p', { class: 'fraco' }, contaTemSenha() ? 'Exige sua senha atual e um código de verificação recente.' : 'Exige um código de verificação recente.'),
        el('div', { class: 'botoes' }, el('button', { type: 'button', onclick: () => abrirAcaoComSenha({ modo: 'desativar' }) }, 'Desativar verificação'))),
      areaAcao,
    ];
  }

  // ---- Aba 2: Aparelhos (Dispositivos conectados) ----
  function conteudoAparelhos() {
    if (dispCarregando && !disp) {
      return [el('p', { class: 'fraco' }, 'Carregando aparelhos conectados…')];
    }
    if (dispErro && !disp) {
      return [
        el('p', { class: 'erro', role: 'alert' }, dispErro),
        el('div', { class: 'acoes' }, el('button', { type: 'button', class: 'fino', onclick: () => carregarDispositivos(true) }, 'Tentar de novo')),
      ];
    }
    const sessoes = disp?.sessoes ?? [];
    const confiaveis = disp?.confiaveis ?? [];
    const outrasQtd = sessoes.filter(s => !s.atual).length;
    const mostrarConfiaveis = !!(disp?.mfaAtivo || st?.ativo || confiaveis.length > 0);

    const itensSessao = sessoes.map(s => {
      const meta = el('p', { class: 'seg-meta fraco' },
        'Entrou em ', noTempo(s.criadoEm, dataCurta(s.criadoEm)),
        ' · último acesso ', noTempo(s.ultimoUso, tempoRelativo(s.ultimoUso)),
      );
      const topo = el('div', { class: 'seg-item-topo' },
        el('strong', { class: 'seg-rotulo' }, s.rotulo || 'Navegador desconhecido'),
        s.atual ? el('span', { class: 'seg-badge-atual' }, el('i', { ariaHidden: 'true' }), 'Este aparelho') : null,
      );
      const acao = s.atual
        ? null
        : el('div', { class: 'acoes' }, botaoConfirma(
          'sess:' + s.id,
          'Desconectar',
          async btn => {
            enviando = true;
            erroGlobal = avisoGlobal = '';
            btn.disabled = true;
            btn.textContent = 'Desconectando…';
            try {
              await pedir('/api/conta/dispositivos/sessoes/revogar', { id: s.id });
              enviando = false;
              atv = null;
              avisoGlobal = `${s.rotulo || 'Aparelho'} desconectado.`;
              await carregarDispositivos(true);
              aoMudar?.('');
              renderPainel({ focarTitulo: true });
              return;
            } catch (x) {
              erroGlobal = x.message;
            }
            enviando = false;
            renderPainel({ manterFoco: true });
          },
          { className: 'fino', ariaLabel: `Desconectar ${s.rotulo || 'aparelho'}` },
        ));
      return el('li', { class: 'seg-item' + (s.atual ? ' atual' : '') },
        el('div', { class: 'seg-item-info' }, topo, meta),
        acao,
      );
    });

    const btnOutras = botaoConfirma(
      'sess:outras',
      'Sair de todos os outros',
      async btn => {
        enviando = true;
        erroGlobal = avisoGlobal = '';
        btn.disabled = true;
        btn.textContent = 'Desconectando…';
        try {
          const res = await pedir('/api/conta/dispositivos/sessoes/revogar-outras');
          enviando = false;
          atv = null;
          const n = res.removidas ?? 0;
          avisoGlobal = n === 0
            ? 'Nenhum outro aparelho estava conectado.'
            : n === 1
              ? '1 outro aparelho foi desconectado.'
              : `${n} outros aparelhos foram desconectados.`;
          await carregarDispositivos(true);
          aoMudar?.('');
          renderPainel({ focarTitulo: true });
          return;
        } catch (x) {
          erroGlobal = x.message;
        }
        enviando = false;
        renderPainel({ manterFoco: true });
      },
      { disabled: outrasQtd === 0 },
    );

    const blocos = [
      el('div', { class: 'mfa-secao seg-secao-topo' },
        el('strong', {}, 'Sessões ativas'),
        el('p', { class: 'fraco' }, 'Encerrar sessões não desconecta a chave do agente nem aplicativos conectados (gerenciados em Eco → Agente de IA).'),
        sessoes.length
          ? el('ul', { class: 'seg-lista', ariaLabel: 'Sessões ativas' }, itensSessao)
          : el('p', { class: 'fraco' }, 'Nenhuma sessão ativa encontrada.'),
        outrasQtd === 0 ? el('p', { class: 'fraco' }, 'Só este aparelho está conectado agora.') : null,
        el('div', { class: 'botoes' }, btnOutras)),
    ];

    if (mostrarConfiaveis) {
      const itensConf = confiaveis.map(c => {
        const meta = el('p', { class: 'seg-meta fraco' },
          'Salvo em ', noTempo(c.criadoEm, dataCurta(c.criadoEm)),
          ' · último uso ', noTempo(c.ultimoUso, tempoRelativo(c.ultimoUso)),
          ' · vale até ', noTempo(c.expiraEm, dataCurta(c.expiraEm)),
        );
        const topo = el('div', { class: 'seg-item-topo' },
          el('strong', { class: 'seg-rotulo' }, c.rotulo || 'Navegador desconhecido'),
          c.atual ? el('span', { class: 'seg-badge-atual' }, el('i', { ariaHidden: 'true' }), 'Este navegador') : null,
        );
        const acao = el('div', { class: 'acoes' }, botaoConfirma(
          'conf:' + c.id,
          'Remover',
          async btn => {
            enviando = true;
            erroGlobal = avisoGlobal = '';
            btn.disabled = true;
            btn.textContent = 'Removendo…';
            try {
              await pedir('/api/conta/dispositivos/confiaveis/revogar', { id: c.id });
              enviando = false;
              atv = null;
              avisoGlobal = `${c.rotulo || 'Navegador confiável'} removido.`;
              await carregarDispositivos(true);
              aoMudar?.('');
              renderPainel({ focarTitulo: true });
              return;
            } catch (x) {
              erroGlobal = x.message;
            }
            enviando = false;
            renderPainel({ manterFoco: true });
          },
          { className: 'fino', ariaLabel: `Remover navegador confiável ${c.rotulo || ''}`.trim() },
        ));
        return el('li', { class: 'seg-item' + (c.atual ? ' atual' : '') },
          el('div', { class: 'seg-item-info' }, topo, meta),
          acao,
        );
      });

      const btnRevogarTodos = botaoConfirma(
        'conf:todos',
        'Revogar todos',
        async btn => {
          enviando = true;
          erroGlobal = avisoGlobal = '';
          btn.disabled = true;
          btn.textContent = 'Revogando…';
          try {
            await pedir('/api/conta/dispositivos/confiaveis/revogar-todos');
            enviando = false;
            atv = null;
            avisoGlobal = 'Todos os navegadores confiáveis foram revogados.';
            await carregarDispositivos(true);
            aoMudar?.('');
            renderPainel({ focarTitulo: true });
            return;
          } catch (x) {
            erroGlobal = x.message;
          }
          enviando = false;
          renderPainel({ manterFoco: true });
        },
        { disabled: confiaveis.length === 0 },
      );

      blocos.push(el('div', { class: 'mfa-secao' },
        el('strong', {}, 'Navegadores confiáveis'),
        el('p', { class: 'fraco' }, 'Remover um navegador confiável não encerra sessões abertas; apenas volta a pedir o código ao entrar.'),
        confiaveis.length
          ? el('ul', { class: 'seg-lista', ariaLabel: 'Navegadores confiáveis' }, itensConf)
          : el('p', { class: 'fraco' }, 'Nenhum navegador confiável salvo no momento.'),
        el('div', { class: 'botoes' }, btnRevogarTodos)));
    }

    return blocos;
  }

  // ---- Aba 3: Atividade recente de segurança ----
  function conteudoAtividade() {
    if (atvCarregando && !atv) {
      return [el('p', { class: 'fraco' }, 'Carregando atividade recente…')];
    }
    if (atvErro && !atv) {
      return [
        el('p', { class: 'erro', role: 'alert' }, atvErro),
        el('div', { class: 'acoes' }, el('button', { type: 'button', class: 'fino', onclick: () => carregarAtividade(true) }, 'Tentar de novo')),
      ];
    }
    const lista = atv ?? [];
    if (!lista.length) {
      return [
        el('div', { class: 'mfa-secao seg-secao-topo' },
          el('strong', {}, 'Atividade recente de segurança'),
          el('p', { class: 'fraco' }, 'Nenhuma atividade registrada ainda. Mudanças de senha, autenticador, aparelhos e chaves do agente aparecem aqui.'),
          el('p', { class: 'fraco' }, 'Viu algo que não reconhece? Troque sua senha e saia de todos os outros aparelhos.')),
      ];
    }

    const fatia = lista.slice(0, atvVisiveis);
    const itens = fatia.map(ev => {
      const ctx = contextoEventoExibicao(ev);
      const meta = el('p', { class: 'seg-meta fraco' },
        noTempo(ev.criadoEm, dataHoraCurta(ev.criadoEm)),
        ctx ? ` · ${ctx}` : null,
      );
      return el('li', { class: `seg-item ${classeEventoSeguranca(ev.tipo)}` },
        el('div', { class: 'seg-item-info' },
          el('strong', { class: 'seg-rotulo' }, tituloEventoExibicao(ev)),
          meta,
        ),
      );
    });

    const mais = lista.length > atvVisiveis
      ? el('div', { class: 'acoes' }, el('button', {
        type: 'button',
        class: 'fino',
        onclick: () => {
          atvVisiveis = Math.min(lista.length, atvVisiveis + 12);
          renderPainel({ manterFoco: true });
        },
      }, 'Mostrar mais'))
      : null;

    return [
      el('div', { class: 'mfa-secao seg-secao-topo' },
        el('strong', {}, 'Atividade recente de segurança'),
        el('ol', { class: 'seg-lista', ariaLabel: 'Atividade recente de segurança' }, itens),
        mais,
        el('p', { class: 'fraco' }, 'Viu algo que não reconhece? Troque sua senha e saia de todos os outros aparelhos.')),
    ];
  }

  function trocarAba(nova, focarBotao = false) {
    if (enviando) return;
    aba = nova;
    erroGlobal = '';
    if (aba === 'aparelhos' && !disp) carregarDispositivos(false);
    if (aba === 'atividade' && !atv) carregarAtividade(false);
    renderPainel({ focarAba: focarBotao ? nova : null });
  }

  function montarMolduraPainel() {
    painelTitulo = el('h2', { tabIndex: -1 }, 'Segurança da conta');
    const fecharTopo = el('button', {
      type: 'button',
      class: 'fino seg-fechar',
      ariaLabel: 'Fechar segurança da conta',
      onclick: () => { if (!enviando) d.close(); },
    }, '✕');

    const abasDef = [
      ['autenticador', 'Autenticador'],
      ['aparelhos', 'Aparelhos'],
      ['atividade', 'Atividade'],
    ];
    painelBotoesAba = {};
    const barraAbas = el('div', { class: 'abas', role: 'group', ariaLabel: 'Seções de segurança' },
      abasDef.map(([id, rotulo]) => {
        const b = el('button', {
          type: 'button',
          ariaPressed: String(aba === id),
          onclick: () => trocarAba(id, true),
        }, rotulo);
        b.dataset.segAba = id;
        painelBotoesAba[id] = b;
        return b;
      }),
    );

    painelConteudo = el('div', { class: 'exclusao' });
    painelErro = el('p', { class: 'erro', role: 'alert' });
    painelAviso = el('p', { class: 'fraco', role: 'status' });
    const fecharBtn = el('button', { type: 'button', onclick: () => { if (!enviando) d.close(); } }, 'Fechar');

    corpo.replaceChildren(
      el('div', { class: 'seg-topo' }, painelTitulo, fecharTopo),
      barraAbas,
      painelConteudo,
      painelErro,
      painelAviso,
      el('div', { class: 'botoes' }, fecharBtn),
    );
    painelMontado = true;
  }

  function renderPainel({ focarTitulo = false, focarAba = null, manterFoco = false } = {}) {
    travarSaida(false);
    limparConfirmacoes();
    if (!painelMontado) montarMolduraPainel();

    for (const [id, b] of Object.entries(painelBotoesAba)) {
      b.setAttribute('aria-pressed', String(aba === id));
    }

    const conteudo = aba === 'aparelhos'
      ? conteudoAparelhos()
      : aba === 'atividade'
        ? conteudoAtividade()
        : conteudoAutenticador();

    painelConteudo.replaceChildren(...conteudo.filter(Boolean));
    painelErro.textContent = erroGlobal;
    painelAviso.textContent = avisoGlobal;

    if (focarAba && painelBotoesAba[focarAba]) {
      painelBotoesAba[focarAba].focus({ preventScroll: true });
    } else if (focarTitulo) {
      painelTitulo.focus({ preventScroll: true });
    } else if (manterFoco && !d.contains(document.activeElement)) {
      painelTitulo.focus({ preventScroll: true });
    }
  }

  document.body.append(d);
  d.showModal();

  if (aba === 'aparelhos') carregarDispositivos(false);
  if (aba === 'atividade') carregarAtividade(false);

  if (st) {
    renderPainel({ focarTitulo: true });
    return;
  }

  renderPainel({ focarTitulo: true });
  pedir('/api/mfa/status').then(res => {
    st = res;
    if (d.open) renderPainel({ manterFoco: true });
  }).catch(x => {
    erroGlobal = x.message;
    if (d.open) renderPainel({ manterFoco: true });
  });
}
