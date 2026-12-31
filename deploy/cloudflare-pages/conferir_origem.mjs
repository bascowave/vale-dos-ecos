#!/usr/bin/env node
// Espera a origem (backend Go) servir os mesmos .js e .css do pacote montado para o Cloudflare Pages.
// HTTP 200 não basta: durante o build, ou se ele falhar, o container antigo segue respondendo 200.
// Uso: node deploy/cloudflare-pages/conferir_origem.mjs <pacote> <url-da-origem> [prazo-em-segundos]
//
// O HTML fica de fora porque a Cloudflare pode alterá-lo no caminho. Uma mudança só em Go também não
// aparece aqui: a conferência garante que o site publicado não é mais novo que o servidor.

import { createHash } from 'node:crypto';
import { readdirSync, readFileSync } from 'node:fs';
import path from 'node:path';
import { tirarVersao } from './versao.mjs';

const RODADAS_IGUAIS = 2;
const PAUSA_MS = 10_000;

const [pacote, origemArg, prazoArg = '720'] = process.argv.slice(2);
const prazoMs = Number(prazoArg) * 1000;
if (!pacote || !origemArg || !(prazoMs > 0)) {
  console.error('Uso: conferir_origem.mjs <pacote> <url-da-origem> [prazo-em-segundos]');
  process.exit(2);
}
const origem = origemArg.replace(/\/+$/, '');
const resumo = dados => createHash('sha256').update(dados).digest('hex');

// A origem serve os módulos como estão em web/, sem o `?v=` que montar.mjs põe no pacote.
const conteudo = nome => {
  const dados = readFileSync(path.join(pacote, nome));
  return nome.endsWith('.js') ? tirarVersao(dados.toString('utf8')) : dados;
};
const esperados = readdirSync(pacote, { recursive: true })
  .map(nome => nome.split(path.sep).join('/'))
  .filter(nome => /\.(js|css)$/.test(nome) && !nome.startsWith('_'))
  .map(nome => ({ nome, hash: resumo(conteudo(nome)) }));
if (esperados.length === 0) {
  console.error(`::error::Nenhum .js ou .css em ${pacote}.`);
  process.exit(1);
}

async function diferenca({ nome, hash }) {
  try {
    // O parâmetro evita receber da borda da Cloudflare uma cópia guardada da versão anterior.
    const r = await fetch(`${origem}/${nome}?conferir=${Date.now()}`, {
      cache: 'no-store',
      signal: AbortSignal.timeout(15_000),
    });
    if (r.status !== 200) {
      return `${nome} (HTTP ${r.status})`;
    }
    return resumo(Buffer.from(await r.arrayBuffer())) === hash ? null : `${nome} (outra versão)`;
  } catch (e) {
    return `${nome} (${e.name})`;
  }
}

const fim = Date.now() + prazoMs;
let iguais = 0;
for (let tentativa = 1; ; tentativa++) {
  const faltam = (await Promise.all(esperados.map(diferenca))).filter(Boolean);
  iguais = faltam.length === 0 ? iguais + 1 : 0;
  console.log(faltam.length === 0
    ? `[${tentativa}] ${esperados.length} arquivos iguais (${iguais}/${RODADAS_IGUAIS})`
    : `[${tentativa}] ${faltam.length} de ${esperados.length} diferentes: ${faltam.slice(0, 5).join(', ')}`);
  if (iguais >= RODADAS_IGUAIS) {
    console.log(`${origem} está na mesma versão do pacote.`);
    process.exit(0);
  }
  if (Date.now() + PAUSA_MS > fim) {
    console.error(`::error::${origem} não chegou à versão do pacote em ${prazoArg} s. O site não foi publicado.`);
    process.exit(1);
  }
  await new Promise(r => setTimeout(r, PAUSA_MS));
}
