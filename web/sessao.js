// Entrada na conta, usada pelo portal e pela página de autorizar aplicativos.
// O token da sessão fica num cookie que esta página não consegue ler; aqui não se guarda nenhum segredo.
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
