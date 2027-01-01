// Criador de personagem. No registro ele fica na coluna da entrada e quem aparece é o personagem na praça (vitrine.js); dentro do jogo, é uma janela para mudar o visual.
import { CAMPOS, OPCOES, codificarVisualLink, decodificarVisualLink, normalizarAparencia, sortear } from './aparencia.js';
import { el } from './dom.js';
import { cuidarDaSenha } from './sessao.js';
import { busto, pintarRetrato } from './personagem.js';

const GRUPOS = [
  ['Corpo', [['corpo', 'Personagem'], ['pele', 'Tom de pele'], ['olhos', 'Cor dos olhos']]],
  ['Cabelo', [['cabelo', 'Corte'], ['corCabelo', 'Cor do cabelo'], ['barba', 'Barba']]],
  ['Roupa', [['traje', 'Modelo'], ['corRoupa', 'Cor da roupa'], ['corCalca', 'Cor da calça'], ['corDetalhe', 'Cor do detalhe']]],
];
const ROSTO = new Set(['cabelo', 'barba']);
const temIdle = typeof requestIdleCallback === 'function' && typeof cancelIdleCallback === 'function';
const agendarMiniatura = temIdle
  ? fn => requestIdleCallback(fn, { timeout: 80 })
  : fn => requestAnimationFrame(fn);
const cancelarMiniatura = id => {
  if (temIdle) cancelIdleCallback(id);
  else cancelAnimationFrame(id);
};

// O que já foi escolhido sobrevive a um Esc ou a um recarregar. A senha nunca é guardada.
const RASCUNHO = 'vale.rascunho';
const MEMORIA_CORES = 'vale.cores';
const CANAIS_COR = ['pele', 'olhos', 'corCabelo', 'corRoupa', 'corCalca', 'corDetalhe'];
const lerMemoriaCores = () => {
  try {
    const bruto = JSON.parse(sessionStorage.getItem(MEMORIA_CORES));
    if (!bruto || typeof bruto !== 'object') return {};
    const out = {};
    for (const c of CANAIS_COR) {
      const v = bruto[c];
      if (Number.isInteger(v) && OPCOES[c]?.[v] !== undefined) out[c] = v;
    }
    return out;
  } catch { return {}; }
};
const salvarMemoriaCores = a => {
  try {
    const mem = lerMemoriaCores();
    for (const c of CANAIS_COR) {
      const v = a[CAMPOS.indexOf(c)];
      if (Number.isInteger(v) && OPCOES[c]?.[v] !== undefined) mem[c] = v;
    }
    sessionStorage.setItem(MEMORIA_CORES, JSON.stringify(mem));
  } catch { /* modo privado ou cota cheia */ }
};
const aplicarMemoriaCores = base => {
  const a = normalizarAparencia(base), mem = lerMemoriaCores();
  for (const c of CANAIS_COR) {
    if (mem[c] !== undefined) a[CAMPOS.indexOf(c)] = mem[c];
  }
  return a;
};
const lerRascunho = () => {
  try {
    const r = JSON.parse(sessionStorage.getItem(RASCUNHO));
    if (!Array.isArray(r?.a) || (r.a.length !== 9 && r.a.length !== CAMPOS.length)) return null;
    if (!r.a.every((v, i) => OPCOES[CAMPOS[i]]?.[v] !== undefined)) return null;
    return { ...r, a: normalizarAparencia(r.a) };
  } catch { return null; }
};
const apEnvio = a => (a.length === 10 && a[9] === 0 ? a.slice(0, 9) : a);
function criarBotaoCopiarLink(obterAparencia) {
  let timer = 0, fechado = false;
  const btn = el('button', {
    type: 'button',
    class: 'fino',
    onclick: async () => {
      const base = location.origin && location.origin !== 'null'
        ? `${location.origin}${location.pathname}`
        : location.href.split(/[?#]/)[0];
      const url = `${base}#visual=${codificarVisualLink(obterAparencia())}`;
      let copiado = false;
      try {
        if (navigator.clipboard?.writeText) {
          await navigator.clipboard.writeText(url);
          copiado = true;
        }
      } catch { copiado = false; }
      if (fechado) return;
      if (!copiado) window.prompt('Copie o link do visual:', url);
      else {
        btn.textContent = 'Link copiado!';
        const dito = document.querySelector('#dito');
        if (dito) dito.textContent = 'Link do visual copiado.';
        clearTimeout(timer);
        timer = setTimeout(() => { if (!fechado) btn.textContent = 'Copiar link do visual'; }, 2000);
      }
    },
  }, 'Copiar link do visual');
  return { btn, limpar: () => { fechado = true; clearTimeout(timer); } };
}
/** As abas com todas as opções de visual. `aoMudar(a)` é chamado a cada escolha. */
function montarAjustes(inicial, { equipado, aoMudar = () => {} } = {}) {
  let a = normalizarAparencia(inicial), aba = 0, jobMini = null, geracao = 0, manterCores = true; const opcoes = el('div', { class: 'opcoes' }), abas = el('div', { class: 'abas' });
  const cancelarFila = () => { geracao++; if (jobMini !== null) { cancelarMiniatura(jobMini); jobMini = null; } };
  const escolher = (i, v) => { a[i] = v; if (CANAIS_COR.includes(CAMPOS[i])) salvarMemoriaCores(a); const foco = document.activeElement?.dataset?.op; pintar(); aoMudar(a); opcoes.querySelector(`[data-op="${foco}"]`)?.focus(); };
  const btnManterCores = el('button', {
    type: 'button',
    class: 'fino',
    title: 'Preservar suas cores ao sortear',
    ariaPressed: String(manterCores),
    onclick: () => { manterCores = !manterCores; btnManterCores.setAttribute('aria-pressed', String(manterCores)); },
  }, 'Manter cores');
  function campo(chave, rotulo, filaMini) {
    const i = CAMPOS.indexOf(chave), cores = Array.isArray(OPCOES[chave][0]), atual = OPCOES[chave][a[i]];
    const botoes = OPCOES[chave].map((o, v) => {
      const nomeOp = cores ? o[0] : o, b = el('button', { type: 'button', class: cores ? 'cor' : ROSTO.has(chave) ? 'rosto' : 'fino', title: nomeOp, ariaLabel: nomeOp, ariaPressed: String(a[i] === v), onclick: () => escolher(i, v) });
      b.dataset.op = `${chave}-${v}`;
      if (cores) b.style.background = o[1];
      else if (ROSTO.has(chave)) filaMini.push(() => b.append(busto(a.map((x, k) => (k === i ? v : x)), '', chave === 'barba' ? 16 : 24)));
      else b.append(nomeOp);
      return b;
    });
    return el('div', { class: 'escolha', role: 'group', ariaLabel: rotulo }, el('div', { class: 'linha' }, el('strong', {}, rotulo), el('span', { class: 'fraco' }, cores ? atual[0] : atual)), el('div', { class: 'botoes' }, botoes));
  }
  function drenarFila(filaMini, gen) {
    if (gen !== geracao) return;
    const inicio = performance.now();
    while (filaMini.length && performance.now() - inicio < 4) filaMini.shift()();
    jobMini = filaMini.length ? agendarMiniatura(() => drenarFila(filaMini, gen)) : null;
  }
  function pintar() {
    cancelarFila();
    const filaMini = [], gen = geracao;
    abas.replaceChildren(...GRUPOS.map(([r], n) => el('button', { type: 'button', ariaPressed: String(n === aba), onclick: () => { aba = n; pintar(); abas.children[n].focus(); } }, r)));
    opcoes.replaceChildren(...GRUPOS[aba][1].map(([k, r]) => campo(k, r, filaMini)), aba === 2 && equipado?.armadura ? el('p', { class: 'fraco' }, 'A armadura equipada cobre a roupa. A roupa inteira aparece quando você estiver sem armadura.') : '');
    if (filaMini.length) jobMini = agendarMiniatura(() => drenarFila(filaMini, gen));
  }
  pintar();
  const sortearEstilo = () => {
    const novo = sortear();
    if (manterCores) {
      for (const c of CANAIS_COR) {
        const idx = CAMPOS.indexOf(c);
        novo[idx] = a[idx];
      }
    }
    a = novo;
    pintar();
    aoMudar(a);
  };
  return { no: el('div', { class: 'ajustes' }, abas, opcoes), valor: () => [...a], sortear: sortearEstilo, btnManterCores, focar: () => abas.firstChild.focus({ preventScroll: true }), limpar: cancelarFila };
}

/** Muda o visual de quem já joga: chama `salvar(aparencia)`. Se falhar, a mensagem do erro aparece no próprio formulário. */
export function abrirCriador({ aparencia, equipado, salvar }) {
  let quadro = 0; const calmo = matchMedia('(prefers-reduced-motion: reduce)').matches, veste = equipado ?? { arma: 'espada_treino' };
  const palco = el('canvas', { class: 'retrato', role: 'img', ariaLabel: 'Prévia do personagem' }), erro = el('p', { class: 'erro', role: 'alert' }), pronto = el('button', { class: 'forte' }, 'Salvar visual'), ajustes = montarAjustes(aparencia, { equipado }), copiarLink = criarBotaoCopiarLink(() => ajustes.valor());
  const form = el('form', { onsubmit: async ev => {
    ev.preventDefault(); erro.textContent = ''; pronto.disabled = true;
    try { await salvar(ajustes.valor()); d.close(); } catch (x) { erro.textContent = x.message; }
    pronto.disabled = false;
  } },
    el('header', {}, el('h2', {}, 'Mudar visual'), el('button', { type: 'button', class: 'fino', ariaLabel: 'Fechar', onclick: () => d.close() }, '✕')),
    el('div', { class: 'previa' }, palco, el('div', { class: 'acoes' }, el('button', { type: 'button', onclick: ajustes.sortear }, 'Sortear visual'), ajustes.btnManterCores, copiarLink.btn)),
    ajustes.no,
    el('footer', {}, erro, el('div', { class: 'acoes' }, pronto)));
  const d = el('dialog', { id: 'criador', ariaLabel: 'Mudar visual' }, form);
  d.addEventListener('close', () => { cancelAnimationFrame(quadro); copiarLink.limpar(); ajustes.limpar(); d.remove(); });
  const animar = t => { quadro = requestAnimationFrame(animar); pintarRetrato(palco, ajustes.valor(), veste, t, !calmo && t % 6000 > 3500); };
  document.body.append(d); d.showModal(); animar(0); ajustes.focar();
  return d;
}

/**
 * Registro, na coluna da entrada, em dois passos: o visual e a conta. `aoMudar(aparencia, nome)` mostra o personagem na praça.
 * Em modo social (`social: { cadastro, email }`), o passo 2 pede apenas o nome do personagem, sem senha local.
 * `criar(...)` pode falhar: a mensagem aparece no formulário. Quando dá certo, chama `aoConcluir(nome)`.
 */
export function abrirRegistro({ nome = '', senha = '', social = null, emailAtivo = false, inicialVisual = null, criar, aoMudar, aoConcluir, aoVoltar }) {
  const rascunho = lerRascunho(), portal = document.querySelector('#portal'); nome ||= rascunho?.nome ?? '';
  const visualLink = inicialVisual ? normalizarAparencia(inicialVisual) : (decodificarVisualLink(location.hash) ?? decodificarVisualLink(location.search));
  const visualInicial = visualLink ?? (rascunho?.a ? normalizarAparencia(rascunho.a) : aplicarMemoriaCores(sortear()));
  const modoSocial = !!social;
  let passo = 0, feito = false, enviando = false, respCriar = null;
  const cNome = el('input', { id: 'novo-nome', name: 'username', autocomplete: 'username', autocapitalize: 'none', required: true, minLength: 3, maxLength: 16, pattern: '\\p{L}[\\p{L}\\p{N}_]{2,15}', title: 'De 3 a 16 letras, números ou _, começando por letra', spellcheck: false, value: nome, oninput: () => { cNome.removeAttribute('aria-invalid'); mudou(); } }); cNome.setAttribute('aria-describedby', 'dica-nome registro-erro');
  const cSenha = !modoSocial ? el('input', { name: 'new-password', type: 'password', autocomplete: 'new-password', required: true, minLength: 8, maxLength: 200, value: senha, id: 'nova-senha' }) : null;
  if (cSenha) { cSenha.setAttribute('aria-describedby', 'dica-senha caps-novo registro-erro'); cSenha.addEventListener('input', () => cSenha.removeAttribute('aria-invalid')); }
  const cEmail = !modoSocial && emailAtivo ? el('input', { id: 'novo-email', name: 'email', type: 'email', autocomplete: 'email', autocapitalize: 'none', maxLength: 254, spellcheck: false, placeholder: 'voce@exemplo.com' }) : null;
  if (cEmail) { cEmail.setAttribute('aria-describedby', 'dica-email registro-erro'); cEmail.addEventListener('input', () => cEmail.removeAttribute('aria-invalid')); }
  const olho = !modoSocial ? el('button', { type: 'button', class: 'fino', ariaLabel: 'Mostrar senha' }, 'Mostrar') : null;
  const caps = !modoSocial ? el('span', { class: 'fraco', id: 'caps-novo', role: 'status' }) : null;
  const erro = el('p', { id: 'registro-erro', class: 'erro', role: 'alert' });
  const ajustes = montarAjustes(visualInicial, { aoMudar: () => mudou() }), mudou = () => aoMudar(ajustes.valor(), cNome.value.trim()), copiarLink = criarBotaoCopiarLink(() => ajustes.valor());
  const titulo = el('h2', { id: 'registro-titulo', tabIndex: -1 }), passos = el('ol', { class: 'progresso-conta' }, ['Visual', modoSocial ? 'Nome' : 'Nome e senha'].map(s => el('li', {}, s, el('span', { class: 'so-leitor', hidden: true }, ' (feito)'))));
  const nomeProv = social?.provedor === 'apple' ? 'Apple' : 'Google';
  const avisoSocial = modoSocial ? el('p', { class: 'fraco social-aviso' }, social.email ? [`Conta ${nomeProv}: `, el('strong', {}, social.email), '. Se quiser, você pode criar uma senha depois em Perfil → Conta.'] : `Você vai entrar pela sua conta ${nomeProv}. Se quiser, pode criar uma senha depois em Perfil → Conta.`) : null;
  const visual = el('fieldset', { ariaLabel: 'Visual' }, el('div', { class: 'acoes' }, el('button', { type: 'button', class: 'sortear', onclick: ajustes.sortear }, 'Sortear visual'), ajustes.btnManterCores, copiarLink.btn), ajustes.no);
  const conta = el('fieldset', { ariaLabel: modoSocial ? 'Nome do personagem' : 'Nome e senha' },
    el('div', { class: 'entrada' }, el('label', { htmlFor: 'novo-nome' }, 'Nome do personagem'), cNome, el('span', { class: 'fraco', id: 'dica-nome' }, 'De 3 a 16 letras, números ou _, começando por letra. Sem espaços.')),
    !modoSocial && el('div', { class: 'entrada' }, el('label', { htmlFor: 'nova-senha' }, 'Senha'), el('div', { class: 'com-olho' }, cSenha, olho), el('span', { class: 'fraco', id: 'dica-senha' }, '8 caracteres ou mais; uma frase curta funciona bem.'), caps),
    cEmail && el('div', { class: 'entrada' }, el('label', { htmlFor: 'novo-email' }, 'E-mail de recuperação (opcional)'), cEmail, el('span', { class: 'fraco', id: 'dica-email' }, 'Opcional: enviaremos um link para confirmar e permitir recuperar sua senha.')));
  const voltar = el('button', { type: 'button', onclick: () => (passo ? ir(0) : fechar()) }, 'Voltar'), pronto = el('button', { class: 'forte' });

  function ir(n, focar = true) {
    passo = n; erro.textContent = ''; visual.hidden = visual.disabled = n !== 0; conta.hidden = conta.disabled = n !== 1; // o passo escondido não conta na validação
    titulo.textContent = n ? (modoSocial ? 'Escolha o nome' : 'Nome e senha') : 'Monte seu personagem'; pronto.textContent = n ? 'Entrar no vale' : 'Continuar';
    [...passos.children].forEach((li, i) => { li.classList.toggle('feito', i < n); const sl = li.querySelector('.so-leitor'); if (sl) sl.hidden = i >= n; if (i === n) li.setAttribute('aria-current', 'step'); else li.removeAttribute('aria-current'); });
    portal.scrollTop = 0; if (focar) (n ? cNome : titulo).focus({ preventScroll: true });
  }
  const secao = el('section', { id: 'registro', ariaLabelledby: 'registro-titulo' }, el('form', { onsubmit: async ev => {
    ev.preventDefault(); if (!passo) { ir(1); return; } if (enviando) return;
    enviando = true; erro.textContent = ''; pronto.textContent = 'Criando…'; voltar.disabled = true; const quem = cNome.value.trim();
    try {
      const emailCad = cEmail ? cEmail.value.trim() : '';
      const payload = modoSocial
        ? { nome: quem, aparencia: apEnvio(ajustes.valor()), cadastro: social.cadastro }
        : { nome: quem, senha: cSenha.value, aparencia: apEnvio(ajustes.valor()), ...(emailCad ? { email: emailCad } : {}) };
      respCriar = await criar(payload); feito = true;
    } catch (x) {
      erro.textContent = x.message; pronto.textContent = 'Entrar no vale';
      if (modoSocial && x.status === 410) {
        erro.replaceChildren(x.message, ' ', el('button', { type: 'button', class: 'fino', onclick: () => fechar() }, 'Voltar e entrar de novo'));
      } else {
        const alvo = (cEmail && /e-mail/i.test(x.message)) ? cEmail : (modoSocial || x.status === 409 ? cNome : cSenha);
        alvo.setAttribute('aria-invalid', 'true');
        alvo.focus();
      }
    }
    enviando = false; voltar.disabled = false; if (feito) { if (cSenha) cSenha.value = ''; aoConcluir(quem, respCriar); }
  } }, passos, titulo, avisoSocial, visual, conta, erro, el('div', { class: 'acoes' }, voltar, pronto)));
  if (cSenha) cuidarDaSenha(cSenha, olho, caps);
  const guardar = () => {
    try {
      if (feito) sessionStorage.removeItem(RASCUNHO);
      else sessionStorage.setItem(RASCUNHO, JSON.stringify({ nome: cNome.value.trim(), a: ajustes.valor() }));
    } catch { /* modo privado ou cota cheia */ }
  };
  const tecla = e => { if (e.key === 'Escape' && !feito && !enviando) voltar.click(); };
  function tirar() { copiarLink.limpar(); ajustes.limpar(); guardar(); removeEventListener('pagehide', guardar); secao.removeEventListener('keydown', tecla); secao.remove(); document.body.classList.remove('registrando'); }
  function fechar() { tirar(); aoVoltar(); }
  addEventListener('pagehide', guardar); secao.addEventListener('keydown', tecla);
  portal.append(secao); document.body.classList.add('registrando'); ir(0); mudou();
  return { tirar };
}
