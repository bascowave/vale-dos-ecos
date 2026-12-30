// Versão nos endereços dos .js e .css do pacote. A Cloudflare manda o navegador guardar esses arquivos por horas;
// com `?v=` só no jogo.js, os módulos que ele importa podiam vir da versão anterior e quebrar a tela.
// web/ fica sem versão: só o pacote publicado muda, e tirarVersao desfaz a troca para comparar com a origem.

import { createHash } from 'node:crypto';
import { existsSync, readdirSync, readFileSync, writeFileSync } from 'node:fs';
import path from 'node:path';

const VERSAO = '\\?v=[0-9a-f]{12}';
// `from './x.js'`, `import './x.js'` e `import('./x.js')`
const IMPORTACAO = /(\bfrom\s*|\bimport\s*\(?\s*)(['"])(\.\/[\w./-]+\.js)(\?[^'"]*)?\2/g;
const ETIQUETA = /(\b(?:src|href)=")(\/[\w./-]+\.(?:js|css))(\?[^"]*)?"/g;

const listar = dir => readdirSync(dir, { recursive: true })
  .map(nome => nome.split(path.sep).join('/'))
  .filter(nome => !nome.startsWith('_'))
  .sort();

/** Põe a mesma versão, tirada do conteúdo, em todo .js e .css que as páginas e os módulos pedem. */
export function versionar(saida) {
  const nomes = listar(saida), ler = nome => readFileSync(path.join(saida, nome), 'utf8');
  const codigo = nomes.filter(nome => /\.(js|css)$/.test(nome));
  const soma = createHash('sha256');
  for (const nome of codigo) soma.update(`${nome}\0`).update(ler(nome)).update('\0');
  const versao = soma.digest('hex').slice(0, 12);
  const conferir = (de, alvo) => {
    if (!existsSync(path.join(saida, alvo))) throw new Error(`${de} pede ${alvo}, que não está no pacote.`);
  };
  let trocas = 0;
  for (const nome of nomes.filter(n => /\.(js|html)$/.test(n))) {
    const antes = ler(nome);
    const depois = nome.endsWith('.html')
      ? antes.replace(ETIQUETA, (_, abre, url) => { conferir(nome, url.slice(1)); trocas++; return `${abre}${url}?v=${versao}"`; })
      : antes.replace(IMPORTACAO, (_, abre, aspas, url, busca) => {
        if (busca) throw new Error(`${nome} já traz versão em ${url}${busca}: quem põe é este script.`);
        conferir(nome, path.posix.join(path.posix.dirname(nome), url)); trocas++;
        return `${abre}${aspas}${url}?v=${versao}${aspas}`;
      });
    if (depois === antes) continue;
    if (nome.endsWith('.js') && tirarVersao(depois) !== antes) throw new Error(`${nome}: a versão não pode ser desfeita.`);
    writeFileSync(path.join(saida, nome), depois);
  }
  return { versao, trocas };
}

/** Desfaz `versionar` num módulo: o texto volta a ser o de web/, que é o que a origem serve. */
export const tirarVersao = texto => texto.replace(new RegExp(`(\\.js)${VERSAO}(?=['"])`, 'g'), '$1');
