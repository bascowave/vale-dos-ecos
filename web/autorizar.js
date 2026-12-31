// Consentimento do OAuth: quem é o aplicativo, o que ele pede e a decisão da pessoa.
import { el } from './dom.js';
import { garantirStepUp } from './seguranca.js';
import { ligarAcesso, pedir, trocarAntigo } from './sessao.js';
import { blocoSocial, concluirSocial, iniciarApple, iniciarGoogle, lerRetornoSocial, nomeProvedor, provedores } from './social.js';

const $ = s => document.querySelector(s);
const CHAVE_PEDIDO = 'vale.oauth.pedido';
const lerPedidoSalvo = () => { try { return sessionStorage.getItem(CHAVE_PEDIDO) ?? ''; } catch { return ''; } };
const salvarPedido = v => { try { sessionStorage.setItem(CHAVE_PEDIDO, v); return true; } catch { return false; } };
const limparPedido = () => { try { sessionStorage.removeItem(CHAVE_PEDIDO); } catch { /* indisponível */ } };
const pedidoUrl = new URLSearchParams(location.search).get('pedido') ?? '';
const pedido = pedidoUrl || lerPedidoSalvo();
// Guarda o pedido em sessionStorage e remove ?pedido= da barra (preservando #hash do retorno social)
// para não vazar no histórico ou Referer, sem perder o pedido ao recarregar ou ao voltar do autenticador.
if (pedidoUrl && salvarPedido(pedidoUrl)) {
  history.replaceState(null, '', location.pathname + location.hash);
}
const HOSTS_LOOPBACK = new Set(['localhost', '127.0.0.1', '[::1]', '::1']);
function urlRetornoSegura(raw) {
  try {
    const u = new URL(raw);
    if (u.protocol === 'https:') return u.toString();
    if (u.protocol === 'http:' && HOSTS_LOOPBACK.has(u.hostname.toLowerCase())) return u.toString();
  } catch { /* inválida */ }
  return '';
}
// "Usar outro personagem" vale só para este pedido: o token fica nesta variável (sessão curta de 15 min), a sessão do jogo não muda e ele é encerrado no fim.
let outro = false, token = null;
const api = (rota, corpo) => pedir(rota, corpo, token);
const encerrar = async () => { if (token) await api('/api/sair').catch(() => {}); token = null; };
const mostrar = (qual, aviso = '') => { for (const id of ['porta', 'consentimento']) $('#' + id).hidden = id !== qual; $('#aviso').textContent = aviso; $('#aviso').hidden = !aviso; };

async function abrir() {
  try {
    const p = await api('/api/oauth/pedido', { pedido });
    $('#aplicativo').textContent = p.aplicativo; $('#personagem').textContent = p.personagem; $('#destino').textContent = p.destino;
    $('#aviso-stepup').hidden = !p.precisaStepUp;
    $('#escopos').replaceChildren($('#escopos legend'), ...p.escopos.map(e => {
      const l = document.createElement('label'), c = document.createElement('input'); c.type = 'checkbox'; c.value = e.id; c.checked = true; c.disabled = e.id === 'vale:ler';
      l.append(c, ' ' + e.texto); return l;
    }));
    mostrar('consentimento');
  } catch (e) {
    if (e.status === 401) { token = null; resetarAcesso(); mostrar('porta'); $('#nome').focus(); return; }
    if (e.status === 400 || e.status === 404 || e.status === 410) limparPedido();
    mostrar('', e.message);
  }
}
async function decidir(sim) {
  for (const b of document.querySelectorAll('#consentimento button')) b.disabled = true;
  try {
    const escopos = [...document.querySelectorAll('#escopos input:checked')].map(c => c.value);
    const enviar = () => api('/api/oauth/consentir', { pedido, sim, escopos });
    const { ir } = sim
      ? await garantirStepUp(enviar, { motivo: 'Confirme o código do autenticador para conectar este aplicativo.', token })
      : await enviar();
    limparPedido();
    if (location.search) history.replaceState(null, '', location.pathname);
    const destinoSeguro = urlRetornoSegura(ir);
    if (!destinoSeguro) throw new Error('Endereço de retorno inválido.');
    await encerrar();
    mostrar('', 'Voltando ao aplicativo…');
    location.replace(destinoSeguro);
  } catch (e) {
    for (const b of document.querySelectorAll('#consentimento button')) b.disabled = false;
    if (e.canceladoStepUp) { $('#permitir').focus(); return; }
    if (e.status === 400 || e.status === 404 || e.status === 410) limparPedido();
    mostrar('', e.message);
  }
}
$('#permitir').addEventListener('click', () => decidir(true));
$('#recusar').addEventListener('click', () => decidir(false));
$('#trocar').addEventListener('click', async () => { await encerrar(); outro = true; resetarAcesso(); mostrar('porta'); $('#nome').value = ''; $('#nome').focus(); });
const resetarAcesso = ligarAcesso(
  quem => pedir('/api/entrar', { ...quem, cookie: !outro, temporaria: outro }),
  async r => { token = r.token ?? null; await abrir(); },
);

const socialBox = $('#acesso-social');
if (socialBox) {
  provedores().then(p => {
    if (!p.google && !p.apple) return;
    socialBox.replaceChildren(...blocoSocial({
      google: p.google,
      apple: p.apple,
      textoGoogle: 'Entrar com Google',
      textoApple: 'Entrar com Apple',
      aoGoogle: () => iniciarGoogle({ acao: 'autorizar', pedido, outro }),
      aoApple: () => iniciarApple({ acao: 'autorizar', pedido, outro }),
      aoErro: x => { $('#acesso-erro').textContent = x.message; },
    }));
    socialBox.hidden = false;
  });
}

await trocarAntigo();
const ret = lerRetornoSocial();
if (ret?.erro) {
  mostrar('porta');
  $('#acesso-erro').textContent = ret.erro;
} else if (ret?.ticket) {
  try {
    const r = await concluirSocial(ret.ticket);
    if (r.estado === 'mfa' || r.mfa) {
      mostrar('porta');
      resetarAcesso.mostrarMfa(r, r.nome);
    } else if (r.estado === 'entrou') {
      token = r.token ?? null;
      await abrir();
    } else if (r.estado === 'cadastro') {
      mostrar('porta');
      $('#acesso-erro').replaceChildren(
        `Essa conta ${nomeProvedor(r.provedor)} ainda não tem personagem no vale. `,
        el('a', { href: '/' }, 'Crie seu personagem primeiro'),
        ' e depois volte ao aplicativo.',
      );
    } else {
      await abrir();
    }
  } catch (x) {
    mostrar('porta');
    $('#acesso-erro').textContent = x.message;
  }
} else {
  abrir();
}
