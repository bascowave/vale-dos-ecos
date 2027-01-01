# Implantação: Cloudflare Pages (frontend) + Dokploy/Traefik (backend Go)

Este guia descreve como publicar a pasta `web/` no **Cloudflare Pages** mantendo o backend Go rodando no **Dokploy** (com Traefik embutido), sem quebrar cookies `__Host-*`, verificação em duas etapas (MFA), OAuth 2.1, login social, recuperação por e-mail nem o WebSocket binário VEP-v2.

## 1. Arquitetura na mesma origem

- **Domínio público (Cloudflare Pages):** `https://valedosecos.com` — entrega HTML, JS, CSS, fontes, sprites e `/arte/pessoa.bin` direto pela CDN sem invocar Functions.
- **Domínio de origem (Dokploy/Traefik):** `https://origem.valedosecos.com` — recebe apenas as rotas dinâmicas encaminhadas pelo `_worker.js` do Pages (`/ws`, `/api/*`, `/auth/*`, `/oauth/*`, `/.well-known/*`, `/mcp`, `/codigo`, `/wiki.json`, `/mercado.json`, `/dados.<ver>.json`, `/mapa.<ver>.bin`, `/mapa-blocos.<ver>.bin`).

Como o navegador fala apenas com o domínio público do Pages:

- cookies `__Host-vale`, `__Host-vale-confianca` e `__Host-vale-oidc` continuam `SameSite=Strict` / `SameSite=Lax` sem abrir CORS;
- `Origin` chega ao Go igual a `URL_PUBLICA` (`https://valedosecos.com`), aceito nativamente por `Cookies.Origem`;
- múltiplos cabeçalhos `Set-Cookie` (como sessão + navegador confiável no MFA) e redirecionamentos `302`/`303` passam intactos (`redirect: "manual"`).

## 2. Montagem do pacote para publicação

Nunca publique a pasta `web/` crua no Pages (ela contém `embed.go`, usa `excluir.html` em vez de `/excluir-conta` e não traz `_worker.js`, `_routes.json`, `_headers` nem `404.html`).

Use o script de montagem sem dependências:

```sh
node deploy/cloudflare-pages/montar.mjs dist/cloudflare-pages
```

O script:

1. copia todos os ativos públicos de `web/`, excluindo `embed.go` e arquivos ocultos;
2. publica `web/excluir.html` como `excluir-conta.html` (para o Clean URL do Pages servir `/excluir-conta`);
3. inclui `_worker.js`, `_routes.json`, `_headers` (com `! Cache-Control` em `/fontes/*` e `application/octet-stream` em `/arte/pessoa.bin`) e `404.html`;
4. põe a mesma `?v=` (tirada do conteúdo) em todo `.js` e `.css` pedido pelas páginas e pelos módulos (`versao.mjs`). O Browser Cache TTL da Cloudflare pode guardar esses arquivos por horas; sem isso, o navegador mistura módulos de versões diferentes depois de uma publicação. Não ponha `?v=` à mão nos módulos de `web/`: a montagem falha.

Validação local do pacote e do worker (Node 24 ou Bun):

```sh
node deploy/cloudflare-pages/test_worker.mjs
bun deploy/cloudflare-pages/test_worker.mjs
```

## 3. Variáveis no backend Go (Dokploy)

Gere um segredo compartilhado forte (mínimo 16 caracteres; recomendado 32 bytes base64url):

```sh
go run ./cmd/copia-cifrada chave
```

Configure no serviço `vale-dos-ecos` no Dokploy:

- `HOST=0.0.0.0`
- `PORT=3737`
- `URL_PUBLICA=https://valedosecos.com` (o domínio público do Pages, **não** o subdomínio de origem)
- `PROXY=1`
- `PROXY_SEGREDO=<segredo-gerado>` (o mesmo valor configurado como Secret no Cloudflare Pages)
- `DATABASE_URL=...` e chaves de MFA (`MFA_ENCRYPTION_KEYS`, `MFA_ENCRYPTION_ACTIVE`) conforme [docs/IMPLANTACAO-LOGIN.md](IMPLANTACAO-LOGIN.md)

Quando `PROXY_SEGREDO` está definido, o servidor Go valida `X-Vale-Proxy-Segredo` em tempo constante e lê o IP real do jogador em `X-Vale-Client-IP` (preenchido pelo `_worker.js` a partir de `CF-Connecting-IP`), evitando que todos os jogadores da mesma região compartilhem o limite de 20 tentativas de login/MFA ou 60 falhas no MCP. Com o segredo definido, o `X-Forwarded-For` é ignorado: requisições sem o segredo (como o `HEALTHCHECK` interno em `127.0.0.1`) são identificadas pelo `RemoteAddr`. Por isso, se o segredo não for igual nos dois lados, todos os jogadores aparecem com o IP do proxy e dividem os mesmos limites. Sem `PROXY_SEGREDO` e com `PROXY=1`, vale o último IP do `X-Forwarded-For`.

## 4. Configuração no Cloudflare Pages e Traefik (Dokploy)

### Cloudflare Pages

1. Em **Settings → Environment variables (Production)** do projeto `vale-dos-ecos`, defina:
   - `BACKEND_ORIGIN` = `https://origem.valedosecos.com` (sem barra final nem caminho)
   - `PROXY_SEGREDO` = `<mesmo-segredo-do-Dokploy>` (marcado como **Encrypt / Secret**)
2. Na zona DNS da Cloudflare:
   - **SSL/TLS:** `Full (Strict)`
   - **Network → WebSockets:** ligado (o servidor Go envia `Ping` a cada 30 s, abaixo do timeout ocioso de 100 s da Cloudflare).
   - Não crie regra forçando compressão em `.bin` (`pessoa.bin` já é gzip interno lido via `DecompressionStream`).

### Dokploy / Traefik

- Não habilite middleware de compressão HTTP em `/ws` nem sobre `/arte/pessoa.bin`.
- Restrinja o acesso direto a `origem.valedosecos.com` fora da borda da Cloudflare (por exemplo, liberando apenas as faixas de IP da Cloudflare no firewall da VPS, usando Cloudflare Tunnel `cloudflared`, ou exigindo o cabeçalho `X-Vale-Proxy-Segredo` no Traefik).

## 5. Integração no workflow do GitHub Actions (`.github/workflows/pages.yml`)

O workflow [`.github/workflows/pages.yml`](../.github/workflows/pages.yml) já automatiza toda a sequência segura após o sucesso do workflow **Testes** na `main` (ou por disparo manual `workflow_dispatch`):

1. valida o worker (`node deploy/cloudflare-pages/test_worker.mjs`);
2. monta o pacote versionado (`node deploy/cloudflare-pages/montar.mjs dist/cloudflare-pages`);
3. aciona o webhook de deploy do backend Go no Dokploy (`DOKPLOY_DEPLOY_WEBHOOK`);
4. aguarda a origem já servir a mesma versão (`node deploy/cloudflare-pages/conferir_origem.mjs dist/cloudflare-pages https://origem.valedosecos.com 720`), evitando publicar frontend incompatível se o build do backend falhar;
5. publica no Cloudflare Pages (`wrangler-action@v3`) e valida HTTP `200` em `/`, `/api/estado`, `/wiki`, `/excluir-conta` e `/arte/pessoa.bin`.

## 6. Observação de escala (plano gratuito do Pages Functions)

No plano gratuito, o Cloudflare Pages Functions inclui **100 mil invocações/dia**:

- ativos estáticos (`index.html`, JS, CSS, fontes, `/arte/*`) têm **custo zero** graças ao `_routes.json`;
- cada sessão de jogo no WebSocket consome **1 invocação** no handshake `/ws`;
- chamadas contínuas de muitos agentes de IA em `/mcp` consomem 1 invocação por requisição HTTP; ao crescer o uso de MCP, basta ativar **Workers Paid** (10 milhões de requisições incluídas) ou configurar **Settings → Runtime → Fail open / closed** conforme a política do ambiente.
