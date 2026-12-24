// Consentimento do OAuth: quem é o aplicativo, o que ele pede e a decisão da pessoa.
const $ = s => document.querySelector(s), pedido = new URLSearchParams(location.search).get('pedido') ?? '';
let token = localStorage.getItem('vale.token');
const api = async (rota, corpo = {}) => {
  const r = await fetch(rota, { method: 'POST', headers: { 'content-type': 'application/json', ...(token ? { authorization: 'Bearer ' + token } : {}) }, body: JSON.stringify(corpo) });
  const j = await r.json().catch(() => ({})); if (!r.ok) throw Object.assign(new Error(j.erro ?? 'Algo deu errado. Tente de novo.'), { status: r.status }); return j;
};
const mostrar = (qual, aviso = '') => { for (const id of ['acesso', 'consentimento']) $('#' + id).hidden = id !== qual; $('#aviso').textContent = aviso; $('#aviso').hidden = !aviso; };

async function abrir() {
  if (!token) { mostrar('acesso'); $('#nome').focus(); return; }
  try {
    const p = await api('/api/oauth/pedido', { pedido });
    $('#aplicativo').textContent = p.aplicativo; $('#personagem').textContent = p.personagem; $('#destino').textContent = p.destino;
    $('#escopos').replaceChildren($('#escopos legend'), ...p.escopos.map(e => {
      const l = document.createElement('label'), c = document.createElement('input'); c.type = 'checkbox'; c.value = e.id; c.checked = true; c.disabled = e.id === 'vale:ler';
      l.append(c, ' ' + e.texto); return l;
    }));
    mostrar('consentimento');
  } catch (e) {
    if (e.status === 401) { token = null; mostrar('acesso'); return; } // a sessão do jogo continua guardada; só não serviu aqui
    mostrar('', e.message);
  }
}
async function decidir(sim) {
  for (const b of document.querySelectorAll('#consentimento button')) b.disabled = true;
  try { const { ir } = await api('/api/oauth/consentir', { pedido, sim, escopos: [...document.querySelectorAll('#escopos input:checked')].map(c => c.value) }); mostrar('', 'Voltando ao aplicativo…'); location.replace(ir); }
  catch (e) { for (const b of document.querySelectorAll('#consentimento button')) b.disabled = false; mostrar('', e.message); }
}
$('#permitir').addEventListener('click', () => decidir(true));
$('#recusar').addEventListener('click', () => decidir(false));
$('#trocar').addEventListener('click', () => { token = null; mostrar('acesso'); $('#nome').focus(); });
$('#acesso').addEventListener('submit', async e => {
  e.preventDefault(); $('#acesso-erro').textContent = '';
  try { token = null; const r = await api('/api/entrar', { nome: $('#nome').value.trim(), senha: $('#senha').value }); token = r.token; $('#senha').value = ''; if (!localStorage.getItem('vale.token')) localStorage.setItem('vale.token', token); await abrir(); }
  catch (x) { $('#acesso-erro').textContent = x.message; }
});
abrir();
