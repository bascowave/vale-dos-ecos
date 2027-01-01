#!/usr/bin/env node
// Testes do pacote de build (montar.mjs) e do proxy de borda (_worker.js) para Cloudflare Pages.
// Roda em Node 24 e Bun sem dependências externas.

import assert from 'node:assert/strict';
import { cpSync, existsSync, mkdtempSync, mkdirSync, readFileSync, readdirSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';

import worker, {
  HEADER_PROXY_IP,
  HEADER_PROXY_SEGREDO,
  deveEncaminhar,
  montarPedidoOrigem,
  validarOrigemBackend,
} from './_worker.js';
import { montarPacotePages } from './montar.mjs';
import { tirarVersao, versionar } from './versao.mjs';

// Todo .js e .css que uma página carrega, direto ou por importação, precisa sair com a versão do pacote:
// um só endereço sem ela pode vir do cache do navegador e misturar versões.
function testarVersao() {
  const tmp = mkdtempSync(path.join(tmpdir(), 'vale-cf-versao-'));
  try {
    const { saida, versao } = montarPacotePages(path.join(tmp, 'a'));
    assert.match(versao, /^[0-9a-f]{12}$/);
    assert.equal(montarPacotePages(path.join(tmp, 'b')).versao, versao, 'o mesmo conteúdo deve dar a mesma versão');

    const web = new URL('../../web/', import.meta.url);
    const vistos = new Set();
    const visitar = (de, url) => {
      assert.ok(url.endsWith(`?v=${versao}`), `${de} pede ${url} sem a versão do pacote`);
      const nome = url.split('?')[0];
      if (vistos.has(nome)) return;
      vistos.add(nome);
      const texto = readFileSync(path.join(saida, nome), 'utf8');
      if (!nome.endsWith('.js')) return;
      assert.equal(tirarVersao(texto), readFileSync(new URL(nome, web), 'utf8'), `${nome} não volta ao original`);
      // mais larga que a de versao.mjs, para pegar uma forma de importar que ela não conheça
      for (const [, alvo] of texto.matchAll(/(?:\bfrom|\bimport)\s*\(?\s*['"`]\.?\/([^'"`]+)['"`]/g)) visitar(nome, alvo);
    };
    for (const pagina of readdirSync(saida).filter(n => n.endsWith('.html') && n !== '404.html')) {
      for (const [, alvo] of readFileSync(path.join(saida, pagina), 'utf8').matchAll(/(?:src|href)="\/([^"?]+\.(?:js|css)(?:\?[^"]*)?)"/g)) visitar(pagina, alvo);
    }
    const modulos = readdirSync(saida).filter(n => n.endsWith('.js') && !n.startsWith('_'));
    assert.deepEqual(modulos.filter(n => !vistos.has(n)), [], 'módulo que nenhuma página alcança');

    // Mudar um módulo qualquer troca a versão de todos.
    const mudado = path.join(tmp, 'c');
    mkdirSync(mudado);
    cpSync(web, mudado, { recursive: true });
    writeFileSync(path.join(mudado, 'pintura.js'), readFileSync(path.join(mudado, 'pintura.js'), 'utf8') + '\n// outra\n');
    assert.notEqual(versionar(mudado).versao, versao);

    const quebrado = path.join(tmp, 'd');
    mkdirSync(quebrado);
    writeFileSync(path.join(quebrado, 'a.js'), "import './sumiu.js';\n");
    assert.throws(() => versionar(quebrado), /não está no pacote/);
  } finally {
    rmSync(tmp, { recursive: true, force: true });
  }
}

async function testarMontagem() {
  const tmp = mkdtempSync(path.join(tmpdir(), 'vale-cf-pages-'));
  try {
    const { saida, total } = montarPacotePages(tmp);
    assert.ok(total > 30, `esperado pacote completo, obteve ${total} arquivos`);
    assert.equal(existsSync(path.join(saida, 'embed.go')), false, 'embed.go não pode ser publicado');
    assert.equal(existsSync(path.join(saida, 'excluir.html')), false, 'excluir.html deve sair apenas como excluir-conta.html');
    assert.equal(existsSync(path.join(saida, 'excluir-conta.html')), true, 'excluir-conta.html ausente');
    assert.equal(existsSync(path.join(saida, 'index.html')), true, 'index.html ausente');
    assert.equal(existsSync(path.join(saida, 'wiki.html')), true, 'wiki.html ausente');
    assert.equal(existsSync(path.join(saida, 'autorizar.html')), true, 'autorizar.html ausente');
    assert.equal(existsSync(path.join(saida, 'privacy.html')), true, 'privacy.html ausente');
    assert.equal(existsSync(path.join(saida, 'terms.html')), true, 'terms.html ausente');
    assert.equal(existsSync(path.join(saida, 'legal.css')), true, 'legal.css ausente');
    assert.equal(existsSync(path.join(saida, 'arte/pessoa.bin')), true, 'arte/pessoa.bin ausente');
    assert.equal(existsSync(path.join(saida, '_worker.js')), true, '_worker.js ausente');
    assert.equal(existsSync(path.join(saida, '_routes.json')), true, '_routes.json ausente');
    assert.equal(existsSync(path.join(saida, '_headers')), true, '_headers ausente');
    assert.equal(existsSync(path.join(saida, '404.html')), true, '404.html ausente');

    const routes = JSON.parse(readFileSync(path.join(saida, '_routes.json'), 'utf8'));
    assert.equal(routes.version, 1);
    assert.ok(routes.include.includes('/ws'));
    assert.ok(routes.include.includes('/api/*'));
    assert.ok(routes.include.includes('/auth/*'));
    assert.ok(routes.include.includes('/oauth/*'));
    assert.ok(routes.include.includes('/.well-known/*'));
    assert.ok(routes.include.includes('/mcp'));
    assert.ok(routes.include.includes('/codigo'));
    assert.ok(routes.include.includes('/*.json'));
    assert.ok(routes.include.includes('/*.bin'));
    assert.ok(routes.exclude.includes('/arte/*'));
  } finally {
    rmSync(tmp, { recursive: true, force: true });
  }
}

function testarRoteamentoEOrigem() {
  const dinamicas = [
    '/ws',
    '/api/estado',
    '/api/entrar',
    '/api/mfa/verificar',
    '/auth/google/callback',
    '/auth/apple/callback',
    '/oauth/autorizar',
    '/.well-known/oauth-authorization-server',
    '/mcp',
    '/codigo',
    '/wiki.json',
    '/mercado.json',
    '/dados.012345abcdef.json',
    '/mapa.012345abcdef.bin',
    '/mapa-blocos.012345abcdef.bin',
  ];
  for (const r of dinamicas) {
    assert.equal(deveEncaminhar(r), true, `deveria encaminhar ${r}`);
  }

  const estaticas = [
    '/',
    '/index.html',
    '/wiki',
    '/wiki/',
    '/excluir-conta',
    '/autorizar',
    '/recuperar',
    '/privacy',
    '/terms',
    '/legal.css',
    '/jogo.js',
    '/arte/pessoa.bin',
    '/fontes/texto-400.woff2',
    '/outro.json',
    '/outro.bin',
    '/dados..json',
    '/mapa-blocos..bin',
    '/mapa-blocos.v1.bin/extra',
    '/mapa-blocos.a/b.bin',
    '/api',
  ];
  for (const r of estaticas) {
    assert.equal(deveEncaminhar(r), false, `não deveria encaminhar ${r}`);
  }

  assert.equal(validarOrigemBackend('https://origem.valedosecos.com/').origin, 'https://origem.valedosecos.com');
  assert.equal(validarOrigemBackend('https://origem.valedosecos.com').origin, 'https://origem.valedosecos.com');
  assert.equal(validarOrigemBackend('https://origem.valedosecos.com/sub'), null);
  assert.equal(validarOrigemBackend('https://u:p@origem.valedosecos.com'), null);
  assert.equal(validarOrigemBackend('ftp://origem.valedosecos.com'), null);
  assert.equal(validarOrigemBackend(''), null);
}

async function testarWorkerFetch() {
  const fetchOriginal = globalThis.fetch;
  try {
    // 1. Sem BACKEND_ORIGIN -> 503.
    {
      const req = new Request('https://valedosecos.com/api/estado');
      const res = await worker.fetch(req, {});
      assert.equal(res.status, 503);
      assert.equal(res.headers.get('cache-control'), 'no-store');
    }

    // 2. Rota estática cai para env.ASSETS.fetch sem chamar origem.
    {
      let assetsChamado = false;
      globalThis.fetch = () => { throw new Error('não deveria chamar fetch da origem'); };
      const req = new Request('https://valedosecos.com/arte/pessoa.bin');
      const res = await worker.fetch(req, {
        BACKEND_ORIGIN: 'https://origem.valedosecos.com',
        ASSETS: {
          async fetch(r) {
            assetsChamado = true;
            assert.equal(new URL(r.url).pathname, '/arte/pessoa.bin');
            return new Response('ok-static', { status: 200 });
          },
        },
      });
      assert.equal(assetsChamado, true);
      assert.equal(res.status, 200);
    }

    // 3. Sanitiza cabeçalhos forjados, injeta IP autenticado e preserva Origin, Cookie, redirect manual e múltiplos Set-Cookie.
    {
      let capturado = null;
      globalThis.fetch = async (url, init) => {
        capturado = { url, init };
        const h = new Headers();
        h.append('set-cookie', '__Host-vale=sess123; Path=/; HttpOnly; Secure; SameSite=Strict');
        h.append('set-cookie', '__Host-vale-confianca=conf456; Path=/; HttpOnly; Secure; SameSite=Strict');
        h.set('location', '/#social=ticket1');
        return new Response(null, { status: 303, headers: h });
      };

      const req = new Request('https://valedosecos.com/auth/google/callback?code=abc&state=xyz', {
        method: 'GET',
        headers: {
          host: 'valedosecos.com',
          origin: 'https://valedosecos.com',
          cookie: '__Host-vale-oidc=tok1',
          'cf-connecting-ip': '198.51.100.42',
          'x-forwarded-for': '198.51.100.99',
          'x-real-ip': '198.51.100.98',
          [HEADER_PROXY_IP]: '1.2.3.4',
          [HEADER_PROXY_SEGREDO]: 'forjado',
        },
      });
      const res = await worker.fetch(req, {
        BACKEND_ORIGIN: 'https://origem.valedosecos.com/',
        PROXY_SEGREDO: 'segredo-borda-muito-forte-1234',
      });

      assert.equal(capturado.url, 'https://origem.valedosecos.com/auth/google/callback?code=abc&state=xyz');
      assert.equal(capturado.init.redirect, 'manual');
      assert.equal(capturado.init.headers.get('host'), null);
      assert.equal(capturado.init.headers.get('x-forwarded-for'), null);
      assert.equal(capturado.init.headers.get('x-real-ip'), null);
      assert.equal(capturado.init.headers.get('origin'), 'https://valedosecos.com');
      assert.equal(capturado.init.headers.get('cookie'), '__Host-vale-oidc=tok1');
      assert.equal(capturado.init.headers.get(HEADER_PROXY_IP), '198.51.100.42');
      assert.equal(capturado.init.headers.get(HEADER_PROXY_SEGREDO), 'segredo-borda-muito-forte-1234');

      assert.equal(res.status, 303);
      assert.equal(res.headers.get('location'), '/#social=ticket1');
      const setCookies = res.headers.getSetCookie();
      assert.equal(setCookies.length, 2, `esperado 2 Set-Cookie, obteve ${setCookies.length}`);
      assert.ok(setCookies.some(c => c.startsWith('__Host-vale=')));
      assert.ok(setCookies.some(c => c.startsWith('__Host-vale-confianca=')));
    }

    // 3b. POST /auth/apple/callback (form_post) preserva corpo form-urlencoded, Cookie e 303 See Other.
    {
      let capturado = null;
      globalThis.fetch = async (url, init) => {
        capturado = { url, init, corpo: await new Response(init.body).text() };
        const h = new Headers();
        h.set('location', '/#social=ticket-apple');
        return new Response(null, { status: 303, headers: h });
      };
      const formBody = 'code=apple-code-1&state=apple-state-1';
      const req = new Request('https://valedosecos.com/auth/apple/callback', {
        method: 'POST',
        headers: {
          'content-type': 'application/x-www-form-urlencoded',
          cookie: '__Host-vale-oidc=tok-apple',
          'cf-connecting-ip': '198.51.100.77',
        },
        body: formBody,
      });
      const res = await worker.fetch(req, {
        BACKEND_ORIGIN: 'https://origem.valedosecos.com',
        PROXY_SEGREDO: 'segredo-borda-muito-forte-1234',
      });
      assert.equal(capturado.url, 'https://origem.valedosecos.com/auth/apple/callback');
      assert.equal(capturado.init.method, 'POST');
      assert.equal(capturado.init.redirect, 'manual');
      assert.equal(capturado.init.headers.get('cookie'), '__Host-vale-oidc=tok-apple');
      assert.equal(capturado.corpo, formBody);
      assert.equal(res.status, 303);
      assert.equal(res.headers.get('location'), '/#social=ticket-apple');
    }

    // 3c. /mapa-blocos.<ver>.bin preserva query, remove Cookie/Authorization e ativa cache na borda.
    {
      let capturado = null;
      globalThis.fetch = async (url, init) => {
        capturado = { url, init };
        return new Response(new Uint8Array([1, 16, 0, 0]), { status: 200 });
      };
      const req = new Request('https://valedosecos.com/mapa-blocos.012345abcdef.bin?b=4:4,5:4&z=0', {
        method: 'GET',
        headers: {
          cookie: '__Host-vale=sess123',
          authorization: 'Bearer eco_abc',
          'cf-connecting-ip': '198.51.100.55',
        },
      });
      const res = await worker.fetch(req, {
        BACKEND_ORIGIN: 'https://origem.valedosecos.com',
        PROXY_SEGREDO: 'segredo-borda-muito-forte-1234',
      });
      assert.equal(res.status, 200);
      assert.equal(capturado.url, 'https://origem.valedosecos.com/mapa-blocos.012345abcdef.bin?b=4:4,5:4&z=0');
      assert.equal(capturado.init.headers.get('cookie'), null);
      assert.equal(capturado.init.headers.get('authorization'), null);
      assert.equal(capturado.init.headers.get(HEADER_PROXY_IP), '198.51.100.55');
      assert.equal(capturado.init.headers.get(HEADER_PROXY_SEGREDO), 'segredo-borda-muito-forte-1234');
      assert.equal(capturado.init.cf?.cacheEverything, true);
      assert.equal(capturado.init.cf?.cacheTtlByStatus?.['200-299'], 31536000);
      assert.equal(capturado.init.cf?.cacheTtlByStatus?.['400-599'], -1);
    }

    // 4. Sem PROXY_SEGREDO no env, remove qualquer X-Vale-Client-IP/Segredo vindo do cliente.
    {
      const req = new Request('https://valedosecos.com/api/entrar', {
        method: 'POST',
        headers: {
          'content-type': 'application/json',
          'cf-connecting-ip': '198.51.100.42',
          [HEADER_PROXY_IP]: '203.0.113.9',
          [HEADER_PROXY_SEGREDO]: 'tentativa',
        },
        body: JSON.stringify({ nome: 'Ana', senha: 'teste' }),
      });
      const pedido = montarPedidoOrigem(req, { BACKEND_ORIGIN: 'https://origem.valedosecos.com' });
      assert.equal(pedido.erro, undefined);
      assert.equal(pedido.init.headers.get(HEADER_PROXY_IP), null);
      assert.equal(pedido.init.headers.get(HEADER_PROXY_SEGREDO), null);
    }

    // 5. Tentativa de path //evil.com mantém o host da origem (sem SSRF).
    {
      const req = new Request('https://valedosecos.com/api/estado');
      const pedido = montarPedidoOrigem(
        { url: 'https://valedosecos.com//evil.com/api/estado', method: 'GET', headers: req.headers, body: null },
        { BACKEND_ORIGIN: 'https://origem.valedosecos.com' },
      );
      assert.equal(pedido.erro, undefined);
      assert.equal(new URL(pedido.url).origin, 'https://origem.valedosecos.com');
    }

    // 6. Upgrade WebSocket só em /ws e preserva Sec-WebSocket-Protocol.
    {
      let capturado = null;
      globalThis.fetch = async (url, init) => {
        capturado = { url, init };
        return new Response(null, { status: 200, headers: { 'sec-websocket-protocol': 'vale-v2' } });
      };
      const req = new Request('https://valedosecos.com/ws', {
        headers: {
          upgrade: 'websocket',
          origin: 'https://valedosecos.com',
          cookie: '__Host-vale=sess123',
          'sec-websocket-protocol': 'vale-v2, vale-v1',
          'cf-connecting-ip': '2001:db8:0:1::9999',
        },
      });
      await worker.fetch(req, {
        BACKEND_ORIGIN: 'https://origem.valedosecos.com',
        PROXY_SEGREDO: 'segredo-borda-muito-forte-1234',
      });
      assert.equal(capturado.url, 'https://origem.valedosecos.com/ws');
      assert.equal(capturado.init.headers.get('sec-websocket-protocol'), 'vale-v2, vale-v1');
      assert.equal(capturado.init.headers.get(HEADER_PROXY_IP), '2001:db8:0:1::9999');
    }

    // 7. Falha de rede na origem -> 502 JSON no-store.
    {
      globalThis.fetch = async () => { throw new Error('ECONNREFUSED'); };
      const req = new Request('https://valedosecos.com/api/estado');
      const res = await worker.fetch(req, { BACKEND_ORIGIN: 'https://origem.valedosecos.com' });
      assert.equal(res.status, 502);
      assert.equal(res.headers.get('cache-control'), 'no-store');
    }
  } finally {
    globalThis.fetch = fetchOriginal;
  }
}

await testarMontagem();
testarVersao();
testarRoteamentoEOrigem();
await testarWorkerFetch();
console.log('OK: deploy/cloudflare-pages (montar.mjs + _worker.js)');
