// Cloudflare Pages Advanced Mode (_worker.js): encaminha apenas as rotas dinâmicas
// do Vale dos Ecos para o backend Go (Dokploy/Traefik) mantendo mesma origem,
// cookies __Host-*, WebSocket VEP-v2 e IP real autenticado via PROXY_SEGREDO.

const ROTAS_EXATAS = new Set([
  '/ws',
  '/mcp',
  '/codigo',
  '/wiki.json',
  '/mercado.json',
]);

const PREFIXOS_DINAMICOS = [
  '/api/',
  '/auth/',
  '/oauth/',
  '/.well-known/',
];

const RE_DADOS_VERSIONADO = /^\/dados\.[A-Za-z0-9_-]+\.json$/;
const RE_MAPA_VERSIONADO = /^\/mapa\.[A-Za-z0-9_-]+\.bin$/;
const RE_MAPA_BLOCOS_VERSIONADO = /^\/mapa-blocos\.[A-Za-z0-9_-]+\.bin$/;

export const HEADER_PROXY_IP = 'x-vale-client-ip';
export const HEADER_PROXY_SEGREDO = 'x-vale-proxy-segredo';

export function deveEncaminhar(pathname) {
  if (typeof pathname !== 'string' || !pathname.startsWith('/')) {
    return false;
  }
  if (ROTAS_EXATAS.has(pathname)) {
    return true;
  }
  for (const prefixo of PREFIXOS_DINAMICOS) {
    if (pathname.startsWith(prefixo)) {
      return true;
    }
  }
  return RE_DADOS_VERSIONADO.test(pathname) || RE_MAPA_VERSIONADO.test(pathname) || RE_MAPA_BLOCOS_VERSIONADO.test(pathname);
}

export function validarOrigemBackend(valor) {
  if (typeof valor !== 'string') {
    return null;
  }
  const limpo = valor.trim().replace(/\/+$/, '');
  if (!limpo) {
    return null;
  }
  let u;
  try {
    u = new URL(limpo);
  } catch {
    return null;
  }
  if (u.protocol !== 'https:' && u.protocol !== 'http:') {
    return null;
  }
  if (!u.host || u.username || u.password || u.search || u.hash) {
    return null;
  }
  if (u.pathname && u.pathname !== '/') {
    return null;
  }
  return new URL(u.origin);
}

export function montarPedidoOrigem(request, env) {
  const origem = validarOrigemBackend(env?.BACKEND_ORIGIN);
  if (!origem) {
    return { erro: 'BACKEND_ORIGIN ausente ou inválido.' };
  }
  const reqURL = new URL(request.url);
  const alvo = new URL(origem.href);
  alvo.pathname = reqURL.pathname;
  alvo.search = reqURL.search;
  if (alvo.origin !== origem.origin) {
    return { erro: 'Destino inválido.' };
  }

  const headers = new Headers(request.headers);
  headers.delete('host');
  headers.delete('x-forwarded-for');
  headers.delete('x-real-ip');
  headers.delete(HEADER_PROXY_IP);
  headers.delete(HEADER_PROXY_SEGREDO);

  const clientIP = (request.headers.get('cf-connecting-ip') || '').trim();
  const segredo = typeof env?.PROXY_SEGREDO === 'string' ? env.PROXY_SEGREDO.trim() : '';
  if (clientIP && segredo) {
    headers.set(HEADER_PROXY_IP, clientIP);
    headers.set(HEADER_PROXY_SEGREDO, segredo);
  }

  const init = {
    method: request.method,
    headers,
    redirect: 'manual',
  };
  const rotaImutavel = (request.method === 'GET' || request.method === 'HEAD') && (
    RE_DADOS_VERSIONADO.test(reqURL.pathname)
    || RE_MAPA_VERSIONADO.test(reqURL.pathname)
    || RE_MAPA_BLOCOS_VERSIONADO.test(reqURL.pathname)
  );
  if (rotaImutavel) {
    headers.delete('cookie');
    headers.delete('authorization');
    init.cf = {
      cacheEverything: true,
      cacheTtlByStatus: { '200-299': 31536000, '400-599': -1 },
    };
  }
  if (request.method !== 'GET' && request.method !== 'HEAD' && request.body != null) {
    init.body = request.body;
    init.duplex = 'half';
  }
  return { url: alvo.toString(), init };
}

function respostaErroJSON(status, mensagem) {
  return new Response(JSON.stringify({ erro: mensagem }), {
    status,
    headers: {
      'content-type': 'application/json; charset=utf-8',
      'cache-control': 'no-store',
      'x-content-type-options': 'nosniff',
    },
  });
}

export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    const ehUpgradeWS = (request.headers.get('upgrade') || '').toLowerCase() === 'websocket';

    if (!deveEncaminhar(url.pathname) || (ehUpgradeWS && url.pathname !== '/ws')) {
      if (env?.ASSETS && typeof env.ASSETS.fetch === 'function') {
        return env.ASSETS.fetch(request);
      }
      return new Response('Não encontrado', {
        status: 404,
        headers: {
          'content-type': 'text/plain; charset=utf-8',
          'x-content-type-options': 'nosniff',
        },
      });
    }

    const pedido = montarPedidoOrigem(request, env);
    if (pedido.erro) {
      return respostaErroJSON(503, 'Servidor do vale ainda não está configurado na borda.');
    }

    try {
      // Devolve a resposta diretamente do fetch para preservar upgrade WebSocket (101),
      // redirecionamentos 302/303 (redirect: 'manual') e múltiplos Set-Cookie sem alteração.
      return await fetch(pedido.url, pedido.init);
    } catch {
      return respostaErroJSON(502, 'Servidor do vale indisponível no momento.');
    }
  },
};
