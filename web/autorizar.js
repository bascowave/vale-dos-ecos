// Consentimento do OAuth: quem é o aplicativo, o que ele pede e a decisão da pessoa.
import { el } from './dom.js';
import { ligarAcesso, pedir, trocarAntigo } from './sessao.js';
import { blocoGoogle, concluirSocial, iniciarGoogle, lerRetornoSocial, provedores } from './social.js';

const $ = s => document.querySelector(s), pedido = new URLSearchParams(location.search).get('pedido') ?? '';
// "Usar outro personagem" vale só para este pedido: o token fica nesta variável, a sessão do jogo não muda e ele é encerrado no fim.
let outro = false, token = null;
const api = (rota, corpo) => pedir(rota, corpo, token);
const encerrar = async () => { if (token) await api('/api/sair').catch(() => {}); token = null; };
const mostrar = (qual, aviso = '') => { for (const id of ['porta', 'consentimento']) $('#' + id).hidden = id !== qual; $('#aviso').textContent = aviso; $('#aviso').hidden = !aviso; };

async function abrir() {
  try {
    const p = await api('/api/oauth/pedido', { pedido });
    $('#aplicativo').textContent = p.aplicativo; $('#personagem').textContent = p.personagem; $('#destino').textContent = p.destino;
    $('#escopos').replaceChildren($('#escopos legend'), ...p.escopos.map(e => {
      const l = document.createElement('label'), c = document.createElement('input'); c.type = 'checkbox'; c.value = e.id; c.checked = true; c.disabled = e.id === 'vale:ler';
      l.append(c, ' ' + e.texto); return l;
    }));
    mostrar('consentimento');
  } catch (e) {
    if (e.status === 401) { token = null; mostrar('porta'); $('#nome').focus(); return; }
    mostrar('', e.message);
  }
}
async function decidir(sim) {
  for (const b of document.querySelectorAll('#consentimento button')) b.disabled = true;
  try { const { ir } = await api('/api/oauth/consentir', { pedido, sim, escopos: [...document.querySelectorAll('#escopos input:checked')].map(c => c.value) }); await encerrar(); mostrar('', 'Voltando ao aplicativo…'); location.replace(ir); }
  catch (e) { for (const b of document.querySelectorAll('#consentimento button')) b.disabled = false; mostrar('', e.message); }
}
$('#permitir').addEventListener('click', () => decidir(true));
$('#recusar').addEventListener('click', () => decidir(false));
$('#trocar').addEventListener('click', async () => { await encerrar(); outro = true; mostrar('porta'); $('#nome').value = ''; $('#nome').focus(); });
ligarAcesso(async quem => { const r = await pedir('/api/entrar', { ...quem, cookie: !outro }); token = r.token ?? null; await abrir(); });

const socialBox = $('#acesso-social');
if (socialBox) {
  provedores().then(p => {
    if (!p.google) return;
    socialBox.replaceChildren(...blocoGoogle({
      texto: 'Entrar com Google',
      aoClicar: () => iniciarGoogle({ acao: 'autorizar', pedido, outro }),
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
    if (r.estado === 'entrou') {
      token = r.token ?? null;
      await abrir();
    } else if (r.estado === 'cadastro') {
      mostrar('porta');
      $('#acesso-erro').replaceChildren(
        'Essa conta Google ainda não tem personagem no vale. ',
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
