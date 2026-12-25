// Gera web/itens.js a partir de itens.mjs. Rode da raiz do projeto: node arte/itens/gerar.mjs
import fs from 'node:fs';
import folha from './itens.mjs';

const LETRAS = 'abcdefghijklmnopqrstuvwxyz', cor = new Map(folha.pixels().map(([x, y, c]) => [`${x},${y}`, c]));
const linhas = Object.entries(folha.pecas).map(([nome, { x, y, l, a }]) => {
  const cores = {}, letra = new Map();
  const desenho = Array.from({ length: a }, (_, j) => Array.from({ length: l }, (_, i) => {
    const c = cor.get(`${x + i},${y + j}`); if (!c) return '.';
    if (!letra.has(c)) { const q = LETRAS[letra.size]; letra.set(c, q); cores[q] = c; }
    return letra.get(c);
  }).join(''));
  return `  ${nome}: [\`\n${desenho.join('\n')}\`, { ${Object.entries(cores).map(([q, c]) => `${q}: '${c}'`).join(', ')} }],\n`;
});
fs.writeFileSync(new URL('../../web/itens.js', import.meta.url), `// Gerado por arte/itens/gerar.mjs a partir de arte/itens/itens.mjs. Não edite aqui.\n// Ícones de itens com desenho próprio: [linhas, cores], no formato de sprite() em pintura.js.\nexport const ITENS = {\n${linhas.join('')}};\n`);
