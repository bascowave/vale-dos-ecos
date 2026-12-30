#!/usr/bin/env node
// Monta a pasta de publicação do Cloudflare Pages a partir de web/ e deploy/cloudflare-pages/.
// Uso: node deploy/cloudflare-pages/montar.mjs [diretorio-destino]

import { cpSync, existsSync, mkdirSync, readdirSync, readFileSync, rmSync, statSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { versionar } from './versao.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const RAIZ_PADRAO = path.resolve(__dirname, '..', '..');

const RENOMEAR_RAIZ = new Map([
  ['excluir.html', 'excluir-conta.html'],
]);

const ARQUIVOS_CONTROLE = [
  '_worker.js',
  '_routes.json',
  '_headers',
  '404.html',
];

const OBRIGATORIOS = [
  'index.html',
  'wiki.html',
  'autorizar.html',
  'excluir-conta.html',
  'privacy.html',
  'terms.html',
  'legal.css',
  'moderacao.html',
  'arte/pessoa.bin',
  '_worker.js',
  '_routes.json',
  '_headers',
  '404.html',
];

function deveIgnorar(nome) {
  return nome.startsWith('.') || nome.endsWith('.go');
}

function copiarWeb(origemDir, destinoDir, rel = '') {
  mkdirSync(destinoDir, { recursive: true });
  let copiados = 0;
  for (const entrada of readdirSync(origemDir, { withFileTypes: true })) {
    if (deveIgnorar(entrada.name)) {
      continue;
    }
    const orig = path.join(origemDir, entrada.name);
    if (entrada.isDirectory()) {
      const proxRel = rel ? `${rel}/${entrada.name}` : entrada.name;
      copiados += copiarWeb(orig, path.join(destinoDir, entrada.name), proxRel);
      continue;
    }
    if (!entrada.isFile()) {
      continue;
    }
    const nomeDestino = rel === '' && RENOMEAR_RAIZ.has(entrada.name)
      ? RENOMEAR_RAIZ.get(entrada.name)
      : entrada.name;
    cpSync(orig, path.join(destinoDir, nomeDestino));
    copiados++;
  }
  return copiados;
}

export function montarPacotePages(destino, raizRepo = RAIZ_PADRAO) {
  const dirWeb = path.join(raizRepo, 'web');
  const dirCf = path.join(raizRepo, 'deploy', 'cloudflare-pages');
  const saida = path.resolve(destino || path.join(raizRepo, 'dist', 'cloudflare-pages'));

  if (!existsSync(dirWeb) || !statSync(dirWeb).isDirectory()) {
    throw new Error(`Pasta web/ não encontrada em ${dirWeb}`);
  }
  rmSync(saida, { recursive: true, force: true });
  mkdirSync(saida, { recursive: true });

  let total = copiarWeb(dirWeb, saida);
  for (const arq of ARQUIVOS_CONTROLE) {
    const orig = path.join(dirCf, arq);
    if (!existsSync(orig)) {
      throw new Error(`Arquivo de controle ausente: ${orig}`);
    }
    cpSync(orig, path.join(saida, arq));
    total++;
  }

  for (const proibido of ['embed.go', 'excluir.html']) {
    if (existsSync(path.join(saida, proibido))) {
      throw new Error(`Arquivo proibido presente no pacote final: ${proibido}`);
    }
  }
  for (const obrig of OBRIGATORIOS) {
    if (!existsSync(path.join(saida, obrig))) {
      throw new Error(`Arquivo obrigatório ausente no pacote final: ${obrig}`);
    }
  }

  const { versao } = versionar(saida);

  const routes = JSON.parse(readFileSync(path.join(saida, '_routes.json'), 'utf8'));
  if (routes.version !== 1 || !Array.isArray(routes.include) || routes.include.length === 0) {
    throw new Error('_routes.json inválido: esperado version=1 e include não vazio.');
  }
  const totalRegras = routes.include.length + (Array.isArray(routes.exclude) ? routes.exclude.length : 0);
  if (totalRegras > 100) {
    throw new Error(`_routes.json excede o limite de 100 regras (${totalRegras}).`);
  }

  return { saida, total, versao };
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const { saida, total, versao } = montarPacotePages(process.argv[2]);
  console.log(`Pacote Cloudflare Pages montado em ${saida} (${total} arquivos, versão ${versao}).`);
}
