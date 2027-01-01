// Auxiliar de criação de elementos DOM compartilhado por painéis, wiki, criador e covil.
// Todo texto entra por textContent/nó de texto: nada vindo de jogadores vira HTML.
// Estilos dinâmicos passam por style.setProperty (CSSOM), compatível com CSP style-src 'self' sem 'unsafe-inline'.
function aplicarEstilo(el, estilo) {
  if (!estilo) return;
  if (typeof estilo === 'string') {
    for (const decl of estilo.split(';')) {
      const idx = decl.indexOf(':');
      if (idx <= 0) continue;
      const prop = decl.slice(0, idx).trim();
      const val = decl.slice(idx + 1).trim();
      if (prop && val) el.style.setProperty(prop, val);
    }
    return;
  }
  if (typeof estilo === 'object') {
    for (const [prop, val] of Object.entries(estilo)) {
      if (val !== null && val !== undefined && val !== '') el.style.setProperty(prop, String(val));
    }
  }
}

export function el(tag, props = {}, ...filhos) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(props)) {
    if (k === 'class') e.className = v;
    else if (k === 'style') aplicarEstilo(e, v);
    else if (k.startsWith('on')) e.addEventListener(k.slice(2), v);
    else if (k.startsWith('aria')) e.setAttribute('aria-' + k.slice(4).toLowerCase(), v);
    else e[k] = v;
  }
  e.append(...filhos.flat(Infinity).filter(f => f !== null && f !== undefined && f !== false));
  return e;
}
