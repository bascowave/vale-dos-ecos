// Consentimento do OAuth: quem é o aplicativo, o que ele pede e a decisão da pessoa.
import { garantirStepUp } from './seguranca.js';
import { ligarAcesso, pedir, trocarAntigo } from './sessao.js';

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
    $('#aviso-stepup').hidden = !p.precisaStepUp;
    $('#escopos').replaceChildren($('#escopos legend'), ...p.escopos.map(e => {
      const l = document.createElement('label'), c = document.createElement('input'); c.type = 'checkbox'; c.value = e.id; c.checked = true; c.disabled = e.id === 'vale:ler';
      l.append(c, ' ' + e.texto); return l;
    }));
    mostrar('consentimento');
  } catch (e) {
    if (e.status === 401) { token = null; resetarAcesso(); mostrar('porta'); $('#nome').focus(); return; }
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
    await encerrar();
    mostrar('', 'Voltando ao aplicativo…');
    location.replace(ir);
  } catch (e) {
    for (const b of document.querySelectorAll('#consentimento button')) b.disabled = false;
    if (e.canceladoStepUp) { $('#permitir').focus(); return; }
    mostrar('', e.message);
  }
}
$('#permitir').addEventListener('click', () => decidir(true));
$('#recusar').addEventListener('click', () => decidir(false));
$('#trocar').addEventListener('click', async () => { await encerrar(); outro = true; resetarAcesso(); mostrar('porta'); $('#nome').value = ''; $('#nome').focus(); });
const resetarAcesso = ligarAcesso(
  quem => pedir('/api/entrar', { ...quem, cookie: !outro }),
  async r => { token = r.token ?? null; await abrir(); },
);
await trocarAntigo(); abrir();
