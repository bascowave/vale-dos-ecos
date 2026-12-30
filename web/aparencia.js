// Opções de personalização: nomes e cores. A ordem dos campos e a quantidade de opções são as mesmas de internal/jogo/aparencia.go.
export const OPCOES = {
  corpo: ['Homem', 'Mulher'],
  pele: [['Porcelana', '#f9dcc4'], ['Clara', '#f6cfa6'], ['Rosada', '#f0be94'], ['Dourada', '#d79a6a'], ['Morena', '#c07f50'], ['Castanha', '#a9683f'], ['Escura', '#7f4a2f'], ['Retinta', '#5a3322']],
  cabelo: ['Careca', 'Curto', 'Raspado', 'Espetado', 'Franja de lado', 'Chanel', 'Longo', 'Rabo de cavalo', 'Coque', 'Black power', 'Tranças', 'Moicano', 'Cacheado'],
  corCabelo: [['Preto', '#2b2233'], ['Castanho-escuro', '#43291f'], ['Castanho', '#6b3f28'], ['Ruivo', '#a3422f'], ['Acobreado', '#d98f2f'], ['Loiro', '#ecc865'], ['Platinado', '#e8dcc2'], ['Grisalho', '#9a93a3'], ['Azul', '#4a78c8'], ['Verde', '#4f9a6a'], ['Rosa', '#d77aa0'], ['Roxo', '#7a5aa8']],
  olhos: [['Castanhos', '#7a4a2c'], ['Verdes', '#4f9a4a'], ['Azuis', '#4a90d0'], ['Âmbar', '#d9962f'], ['Cinza', '#8d93a0'], ['Violeta', '#9a62c8']],
  barba: ['Sem barba', 'Por fazer', 'Bigode', 'Cavanhaque', 'Cheia'],
  traje: ['Túnica', 'Colete', 'Vestido'],
  corRoupa: [['Vermelho', '#c8503f'], ['Petróleo', '#3f8f8a'], ['Mostarda', '#e0a43a'], ['Roxo', '#7a5aa8'], ['Verde', '#5a8f45'], ['Rosa', '#d77aa0'], ['Azul', '#4a6fb0'], ['Linho', '#e6dcc8'], ['Cinza', '#6d667a'], ['Preto', '#453a50']],
  corCalca: [['Anil', '#4a4a78'], ['Marrom', '#5d4037'], ['Petróleo', '#3b5363'], ['Couro', '#8a6a48'], ['Musgo', '#55604a'], ['Preto', '#3a3145']],
  corDetalhe: [['Ouro', '#f2b63d'], ['Carmim', '#c8503f'], ['Prata', '#cfd8e3'], ['Esmeralda', '#4fb477'], ['Safira', '#4a82d0'], ['Ametista', '#9b6bd8'], ['Cobre', '#d98a4e'], ['Obsidiana', '#3a3145'], ['Marfim', '#f5ecd8'], ['Turquesa', '#52c7b8']],
};
export const CAMPOS = Object.keys(OPCOES);

const normTexto = s => String(s ?? '').trim().toLowerCase().normalize('NFD').replace(/[\u0300-\u036f]/g, '');

export const APELIDOS_CAMPOS = {
  corpo: 'corpo',
  genero: 'corpo',
  sexo: 'corpo',
  pele: 'pele',
  cabelo: 'cabelo',
  corcabelo: 'corCabelo',
  cor_cabelo: 'corCabelo',
  cabelo_cor: 'corCabelo',
  olhos: 'olhos',
  corolhos: 'olhos',
  cor_olhos: 'olhos',
  barba: 'barba',
  traje: 'traje',
  roupa: 'traje',
  corroupa: 'corRoupa',
  cor_roupa: 'corRoupa',
  corcalca: 'corCalca',
  cor_calca: 'corCalca',
  cordetalhe: 'corDetalhe',
  cor_detalhe: 'corDetalhe',
  detalhe: 'corDetalhe',
  enfeite: 'corDetalhe',
};

export const APELIDOS_OPCOES = {
  corDetalhe: {
    ouro: 0, dourado: 0,
    carmim: 1, vermelho: 1,
    prata: 2, prateado: 2, cinza: 2,
    esmeralda: 3, verde: 3,
    safira: 4, azul: 4,
    ametista: 5, roxo: 5,
    cobre: 6, bronze: 6, laranja: 6,
    obsidiana: 7, preto: 7,
    marfim: 8, branco: 8,
    turquesa: 9, ciano: 9, eco: 9,
  },
  traje: {
    tunica: 0, camisa: 0,
    colete: 1,
    vestido: 2, saia: 2,
  },
};

export function normalizarAparencia(a) {
  const out = new Array(CAMPOS.length).fill(0);
  if (!Array.isArray(a)) return out;
  for (let i = 0; i < CAMPOS.length; i++) {
    const v = a[i];
    const max = OPCOES[CAMPOS[i]].length;
    out[i] = Number.isInteger(v) && v >= 0 && v < max ? v : 0;
  }
  return out;
}

export function codificarVisualLink(aparencia) {
  return `v1-${normalizarAparencia(aparencia).join('.')}`;
}

function decodificarVisualCompacto(texto) {
  const m = /^v1-(\d+(?:\.\d+)*)$/.exec(texto.trim());
  if (!m) return null;
  const partes = m[1].split('.');
  if (partes.length !== 9 && partes.length !== CAMPOS.length) return null;
  const out = new Array(CAMPOS.length).fill(0);
  for (let i = 0; i < partes.length; i++) {
    const n = Number(partes[i]);
    if (!Number.isInteger(n) || n < 0 || n >= OPCOES[CAMPOS[i]].length) return null;
    out[i] = n;
  }
  return out;
}

function resolverOpcao(campo, bruto) {
  const s = String(bruto ?? '').trim();
  if (!s) return -1;
  const lista = OPCOES[campo];
  if (/^\d+$/.test(s)) {
    const n = Number(s);
    return Number.isInteger(n) && n >= 0 && n < lista.length ? n : -1;
  }
  const nv = normTexto(s);
  const apelido = APELIDOS_OPCOES[campo];
  if (apelido && Object.hasOwn(apelido, nv)) return apelido[nv];
  for (let i = 0; i < lista.length; i++) {
    const nome = Array.isArray(lista[i]) ? lista[i][0] : lista[i];
    if (normTexto(nome) === nv) return i;
  }
  return -1;
}

function decodificarParamsVisual(qs) {
  const params = new URLSearchParams(qs);
  if (params.has('visual')) return decodificarVisualCompacto(params.get('visual') || '');
  const out = new Array(CAMPOS.length).fill(0);
  const vistos = new Set();
  let achou = false;
  for (const [k, v] of params.entries()) {
    const nk = normTexto(k);
    const campo = Object.hasOwn(APELIDOS_CAMPOS, nk) ? APELIDOS_CAMPOS[nk] : '';
    if (!campo) continue;
    if (vistos.has(campo)) return null;
    vistos.add(campo);
    const idx = resolverOpcao(campo, v);
    if (idx < 0) return null;
    out[CAMPOS.indexOf(campo)] = idx;
    achou = true;
  }
  return achou ? out : null;
}

export function decodificarVisualLink(entrada) {
  if (typeof entrada !== 'string' || entrada.length === 0 || entrada.length > 512) return null;
  const s = entrada.trim();
  if (!s) return null;
  const direto = decodificarVisualCompacto(s);
  if (direto) return direto;
  const iHash = s.indexOf('#');
  if (iHash >= 0) {
    const frag = s.slice(iHash + 1);
    const fComp = decodificarVisualCompacto(frag);
    if (fComp) return fComp;
    if (frag.includes('=')) {
      const fParams = decodificarParamsVisual(frag);
      if (fParams) return fParams;
    }
  }
  const iQuery = s.indexOf('?');
  if (iQuery >= 0) {
    const fim = iHash > iQuery ? iHash : s.length;
    const qs = s.slice(iQuery + 1, fim);
    if (qs.includes('=')) {
      const qParams = decodificarParamsVisual(qs);
      if (qParams) return qParams;
    }
  }
  if (iHash < 0 && iQuery < 0 && s.includes('=')) return decodificarParamsVisual(s);
  return null;
}
export const sortear = () => {
  const a = CAMPOS.map(c => Math.floor(Math.random() * OPCOES[c].length));
  if (a[0] === 1) a[5] = 0; else if (a[6] === 2) a[6] = 0; // só o sorteio evita isso; à mão, tudo combina com tudo
  return a;
};
