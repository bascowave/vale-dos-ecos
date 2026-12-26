// Auxiliar de criação de elementos DOM compartilhado por painéis, wiki, criador e covil.
// Todo texto entra por textContent/nó de texto: nada vindo de jogadores vira HTML.
export function el(tag, props = {}, ...filhos) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(props)) {
    if (k === 'class') e.className = v;
    else if (k === 'style') e.style.cssText = v;
    else if (k.startsWith('on')) e.addEventListener(k.slice(2), v);
    else if (k.startsWith('aria')) e.setAttribute('aria-' + k.slice(4).toLowerCase(), v);
    else e[k] = v;
  }
  e.append(...filhos.flat(Infinity).filter(f => f !== null && f !== undefined && f !== false));
  return e;
}
