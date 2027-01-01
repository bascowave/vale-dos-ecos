# AGENTS.md — Manual de Engenharia do Vale dos Ecos

Guia técnico de referência para agentes de IA e contribuidores trabalhando neste repositório. Leia este documento antes de alterar código de simulação, protocolo, transporte, banco de dados ou cliente web.

## 1. Visão Geral e Envelope de Produção (VPS)

O **Vale dos Ecos** é um MMO-RPG 2D em Go (`go 1.27`) com cliente Canvas em ES Modules vanilla (zero bundler, zero dependências de frontend) e servidor MCP integrado para agentes de IA.

- **Envelope alvo de produção (VPS única):** `2 vCPU / 12 GB RAM / 100 GB disco NVMe-SSD / 5 TB/mês egress`.
- **Alocação recomendada (`deploy/docker-compose.vps.yml`):**
  - `postgres` (`postgres:17-alpine`): `mem_limit: 4g`, `shm_size: 256m`, `shared_buffers = 2GB`, `max_connections = 40`.
  - `vale-dos-ecos` (binário Go): `mem_limit: 2g`, `stop_grace_period: 30s`.
  - `caddy` (`caddy:2-alpine`): `mem_limit: 512m` (TLS 1.2/1.3, HTTP/2, WebSocket, `flush_interval -1`).
  - Restante (~5,5 GB): page cache do SO e folga operacional.
- **Capacidade medida em 2 vCPU:** 500 sessões simultâneas (425 humanos VEP-v2 + 75 agentes MCP) com folga de CPU/RAM e egress abaixo de `5 TB/mês` em cenários realistas. Detalhes completos em [docs/BENCHMARKS-VPS.md](docs/BENCHMARKS-VPS.md).

## 2. Mapa de Arquitetura e Diretórios

```text
cmd/
  vale-dos-ecos/        entrypoint do servidor HTTP/WS/MCP/OAuth
  ponte/                ponte MCP stdio -> Streamable HTTP
  bots/                 simulador de carga local
  ver-mapa/             inspeção do mapa gerado
  auditoria-saldos/     auditoria somente leitura em cópia SQLite
  copia-cifrada/        envelope cifrado para cópias SQLite
  importar-postgres/    leva um SQLite inteiro para um PostgreSQL vazio (tabela ou coluna nova entra em tabelasImportar)
  relatorio-eventos/    relatório de ocorrências/eventos
  simular-eventos/      simulação de eventos
  simular-desafios/     simulação de desafios de missão
  simular-historia/     ritmo da história por perfil de jogador (docs/RITMO-DA-HISTORIA.md)
  calibrar-conquistas/  calibração de conquistas

internal/jogo/          núcleo da simulação, regras, economia e persistência
  conteudo.go           itens, recursos, criaturas, receitas (ponto de entrada p/ conteúdo)
  mundo.go              simulação (TICK = 50 ms / 20 Hz), combate, coleta, planos, SalvarTudoAssincrono
  snapshot.go           CapturarQuadro (QuadroSnap imutável p/ serialização fora de m.mu)
  banco.go              persistência SQLite (modernc.org/sqlite), API pública do Banco, cache de sessões
  banco_pg.go           backend PostgreSQL 17 (pgx/v5/stdlib), DDL, tradutor b.q(), multi-row upsert
  migracoes.go          histórico versionado de migrações (schema_migrations, MigracoesAplicadas())
  curva.go              curva de XP (FOLEGO=1) e migração atômica UsarCurva()
  cripto.go             Argon2id (ARGON_CONCORRENCIA), scrypt legado, tokens, PKCE, envelope
  medidor.go            telemetria de ticks lentos e SONDA=1
  mapa.go, plano.go, conferencia.go, previsao_entregas.go, previa.go, progresso.go, sessao.go, jornada.go, objetivos.go, contratos.go,
  missoes.go, desafios.go, npcs.go, eventos.go, ocorrencias.go, covil.go,
  cofre.go, mina.go, masmorra.go, companheiros.go,
  conquistas.go, feitos.go, folego.go, mercado.go, grupos.go, ranking.go,
  moradores.go, wiki.go, aparencia.go, tipos.go

internal/protocolo/     codec binário VEP-v2 em Go (stdlib pura)
  protocolo.go          header, opcodes, 9 seções, WireID, aparencia 5B, Catalogo/MundoHash, deflate-raw
  protocolo_test.go     testes unitários, geração/verificação de vetores de ouro

internal/transporte/    camada HTTP, WebSocket, OAuth 2.1 e MCP
  servidor.go           rotas HTTP, PUBLICOS, cache estático pré-comprimido, /dados.<ver>.json, /mapa.<ver>.bin, /mapa-blocos.<ver>.bin, laço do tick
  rede.go               pipeline 2 fases (CapturarQuadro -> TransmitirQuadro), VEP-v2 + fallback vale-v1, AOI, cadência adaptativa
  envio.go              escritor assíncrono G2 por socket (fila limitada, close-on-overflow)
  mcp.go                JSON-RPC 2.0 Streamable HTTP (/mcp), lote <= 10, gzip >= 1024 B, rate limit 240/min
  oauth.go              OAuth 2.1 com PKCE
  acesso.go             cookies (__Host-vale), origem, limitadores de taxa

protocol/               contrato e testes de paridade entre Go e JS
  vep-v2.json           SSOT (Single Source of Truth) do protocolo VEP-v2
  vectors.json          10 vetores de ouro binários + FNV-1a + WireID
  test_parity.mjs       suite (Node 24 e Bun) de paridade bit-a-bit contra web/protocolo.js

web/                    cliente Canvas em ES Modules vanilla (embutido via //go:embed)
  embed.go              declaração //go:embed sincronizada com PUBLICOS
  protocolo.js          codec VEP-v2 em JS (espelho bit-a-bit de internal/protocolo/protocolo.go)
  rede.js               adaptador resiliente WS (máquina de estados, resync, fallback vale-v1, __VALE_PROTO__)
  jogo.js               laço principal, entrada, câmera, cálculo de viewport AOI
  dom.js                helper seguro de DOM (textContent, zero HTML vindo de jogadores)
  paineis.js, pintura.js, animacao.js, aparencia.js, personagem.js, corpo.js,
  gpu_paleta.js         recoloração GPU WebGL com LUT 32×32 (paridade exata + context loss)
  blocos_mapa.js        mapa 192×192 em blocos sob demanda (/mapa-blocos.<ver>.bin) e lazy loading
  medidor.js            medidor de desempenho in-game ativado via ?debug=true
  audio.js, musica.js   SFX v4 stereo offline-baked e 4 trilhas procedurais Web Audio (zero MP3)
  mapa_arte.js, entrada.js, porteira.js, reflexo.js, recuperar.js, seguranca.js, social.js, moderacao.js,
  privacy.html, terms.html,
  criador.js, conquistas.js, eventos.js, agenda.js, covil.js, cena.js, introducao.js, vitrine.js, cenario.js, atmosfera.js,
  itens.js, construcoes.js, wiki.js, autorizar.js, sessao.js,
  jornada.js            cartão do próximo objetivo e aba Guia (o servidor escolhe em jornada.go; aqui só se mostra)
  planos.js             modelos, rascunho editável e prévia de plano; evolucao.js: painel da sessão; comparar.js: peça vestida × candidata
  excluir.js            excluir a conta: janela no Perfil e página /excluir-conta (excluir.html)
  app.webmanifest       aplicativo instalável (PWA); ícones em web/arte/icone-*.png, gerados por arte/icone/gerar.py

deploy/                 stack pronta de produção VPS + borda Cloudflare Pages
  docker-compose.vps.yml  PostgreSQL 17 + vale-dos-ecos + Caddy 2 (logs em journald)
  postgresql.conf         tuning para 2 vCPU / 12 GB RAM / 100 GB NVMe
  Caddyfile               TLS 1.2/1.3, headers de segurança, proxy WebSocket sem dupla compressão
  backup-pg.sh            backup pg_dump -Fc verificado com pg_restore --list (7 diários + 4 semanais; envio opcional R2/age)
  cloudflare-pages/       _worker.js (mesma origem + PROXY_SEGREDO), _routes.json, _headers, montar.mjs (?v= unificado), conferir_origem.mjs, test_worker.mjs
```

## 3. Regras e Invariantes do Protocolo VEP-v2 e Frontend

Especificação completa em [docs/PROTOCOLO-VEP-V2.md](docs/PROTOCOLO-VEP-V2.md).

1. **SSOT obrigatório:** `protocol/vep-v2.json` é a fonte única de verdade (`schema_id: "vep-v2.2"`, `schema_hash_algo: "fnv1a-32"`, subprotocolos `["vale-v2", "vale-v1"]`, 10 campos de aparência em 5 bytes com `corDetalhe`). Qualquer mudança no formato binário precisa atualizar simultaneamente `protocol/vep-v2.json`, `internal/protocolo/protocolo.go`, `web/protocolo.js` e `protocol/vectors.json`.
2. **Paridade Go ↔ JS:** Toda alteração no codec precisa passar em `go test ./internal/protocolo/...` e `node protocol/test_parity.mjs` (10 vetores de ouro + `deflate-raw` + desafios + fuzz).
3. **Zero bundler e zero BigInt no frontend:** `web/protocolo.js` e `web/rede.js` são ES Modules puros sem dependências externas e **sem `BigInt`** (aritmética unsigned 32-bit com `>>> 0` e `Math.imul`).
4. **IDs canônicos na fronteira JS:** `web/rede.js` sempre reconstrói IDs de string canônicos (`j<n>`, `c<n>`, `r<n>`, `e<n>`, `s<n>`) antes de entregar ao resto do cliente.
5. **Somente Plain Objects `{}` e Arrays `[]` para a UI:** `web/protocolo.js` e `web/rede.js` nunca devem expor `Map`, `Set` ou `TypedArray` nos objetos entregues a `web/jogo.js` e `web/paineis.js` (única exceção: `mundo.chao: Uint8Array`). O dirty-check de painéis depende de `JSON.stringify` funcionar sem falhas nem perda de chaves.
6. **Criaturas de eventos, covil e desafios são não-enumeráveis em `mundo.criaturas`:** `web/rede.js` registra `eventos.criaturas`, `covil.criaturas` e `desafios` em `mundo.criaturas` via `Object.defineProperty(..., { configurable: true, enumerable: false })` para não poluir listas/iterações da UI, enquanto `Catalogo` inclui todos os quatro conjuntos ordenados deterministicamente por code point ASCII/UTF-8 e validados por `mundoHash`.
7. **NUNCA comprimir `web/arte/pessoa.bin`:** `pessoa.bin` já é gzip interno lido via `DecompressionStream` no navegador. A função `extensaoComprimivel()` em `internal/transporte/servidor.go` só comprime `.html`, `.js`, `.css`, `.svg` e `.json` — nunca `.bin`, `.png` ou `.woff2`. O proxy reverso (`deploy/Caddyfile`) também não deve recomprimir respostas estáticas.
8. **Sincronia obrigatória ao adicionar arquivo em `web/`:** Sempre atualizar **ambos**:
   - a diretiva `//go:embed` em `web/embed.go`;
   - a lista fechada `PUBLICOS` em `internal/transporte/servidor.go`.

## 4. Regras de Banco de Dados (PostgreSQL 17 + SQLite)

1. **Seleção de backend:**
   - `DATABASE_URL` começando com `postgres://` ou `postgresql://` ativa PostgreSQL (`pgx/v5/stdlib`, `MaxOpenConns=16`, `MaxIdleConns=6`, `ConnMaxLifetime=30m`, `ConnMaxIdleTime=5m`).
   - Sem `DATABASE_URL`, usa SQLite (`BANCO`, padrão `dados/vale.db`, `:memory:` em testes), com WAL + pool separado somente leitura (`dbLeitura`).
   - Exceção de segurança em `cmd/vale-dos-ecos/main.go`: com `COVIL=1`, `DATABASE_URL` é ignorada e cai para `BANCO` (`dados/covil-teste.db`) para nunca contaminar banco de produção.
2. **Tradução de dialeto (`b.q`):** Nunca execute SQL cru diretamente em `b.DB` ignorando o dialeto. Use `b.exec`, `b.query`, `b.queryRow`, `b.prepare` ou `b.q(sql)` para traduzir `?` → `$1..$N` (respeitando literais `'...'` e comentários `--`).
3. **SQL portável entre PG 17 e SQLite:**
   - Prefira `INSERT INTO ... VALUES (...) ON CONFLICT (...) DO UPDATE SET ...` e `ON CONFLICT DO NOTHING` em vez de `INSERT OR REPLACE` / `INSERT OR IGNORE`.
   - Use `b.inserirRetornandoID(...)` (`RETURNING id` no PG vs `LastInsertId` no SQLite) para inserções que retornam ID.
   - Use `b.boolVal(v)` ou condições explícitas quando a coluna for `BOOLEAN` no PG e `INTEGER` no SQLite (ex.: `plano_ativo`).
4. **Transações unificadas (`BeginTx`):** `b.Transacao(fn)` usa `b.DB.BeginTx` para ambos os backends, é reentrante na mesma goroutine via `txOwner` e protege contra `panic` via `semPanico` (garantindo `ROLLBACK`). Nunca abra `BEGIN` manual por fora de `b.Transacao`.
5. **Persistência assíncrona (`DBSujo` + `SalvarTudoAssincrono`):**
   - Toda mutação persistente de jogador deve chamar `MarcarDBSujo(p)` (ou `MarcarEuSujo` com bit persistente).
   - A cada 15 s, `SalvarTudoAssincrono()` clona apenas jogadores com `DBSujo` sob `m.mu` (`< 1 ms`) e executa `persistirLote` numa goroutine serializada fora de `m.mu`.
   - No PostgreSQL, `salvarLotePostgres` faz multi-row `INSERT ... ON CONFLICT DO UPDATE` em blocos de `200` linhas com `SET LOCAL synchronous_commit = off` (mantendo `synchronous_commit = on` para contas, sessões, OAuth e mercado), deduplicando IDs no lote e respeitando a sequência monotônica `gravPorID` (`SalvarLoteComSeq`).
   - `m.Fechar()` bloqueia novos salvamentos assíncronos, drena o em curso (`AguardarSalvamento`) e faz `SalvarAgora()` síncrono.
6. **Tabela `ranking_resumo`:** Denormalizada e atualizada atomicamente junto com `personagens` em `Salvar`, `SalvarLote` e `UsarCurva`. O ranking lê `RankingResumo()` / `ConcorrentesRapido()` fora de `m.mu` sem desserializar o JSON completo do personagem.
7. **Índice parcial `plano_ativo`:** `personagens.plano_ativo` é mantida atomicamente com `d.Plano != nil` e coberta por `idx_personagens_plano_ativo` (`WHERE plano_ativo = TRUE` no PG / `= 1` no SQLite). `ComPlanoAtivo()` usa Index Only Scan (`~0,11 ms`) no boot — nunca reintroduza varredura JSON na tabela `personagens`.
8. **Cache de sessões (`ContaDaSessaoRapida`):** `sessoesCache` (`sync.Map`) evita tocar no banco e em `m.mu` na sonda WS e em rotas HTTP. Toda revogação precisa passar por `EncerrarSessao`, `EncerrarSessoesDaConta`, `AlterarSenha` ou `RemoverConta` para manter invalidação síncrona do cache.
9. **Migração de curva (`UsarCurva` / `FOLEGO=1`):** `banco.UsarCurva(folego)` converte a XP de todas as fichas e atualiza `ranking_resumo` numa única transação antes de `jogo.NewMundo` abrir.
10. **Histórico de migrações (`schema_migrations`):** `internal/jogo/migracoes.go` unifica as migrações estruturais (versões `1..9`) entre SQLite (`preparar`) e PostgreSQL 17 (`prepararPostgres`), gravando versão, nome e timestamp (`MigracoesAplicadas()` via `comLeitura`). As versões legadas `1..8` permanecem idempotentes (`sempre: true`) para suportar bancos antigos e testes que derrubam colunas; novas migrações (a partir da `9`, `indices_limpeza_periodica`) usam `sempre: false` e executam uma única vez na mesma `b.Transacao(...)` do `INSERT INTO schema_migrations` (usando `b.exec`, nunca `b.DB.ExecContext`). `schema_migrations` fica intencionalmente fora de `tabelasImportar` (`importar.go`), pois o destino já é aberto com `Abrir(dsn)` antes da cópia.

## 5. Regras de Concorrência e Transporte

1. **Hierarquia estrita de travas (NUNCA inverter):**
   ```text
   1. m.mu        (estado da simulação: Tick, CapturarQuadro, comandos, entrada/saída)
   2. r.mu        (mapa r.conexoes: apenas adicionar, remover ou copiar fatia)
   3. c.stMu      (estado de protocolo de uma única conexão WebSocket)
   4. c.envio.mu  (fila FIFO G2 — trava folha; NUNCA adquire outra trava)
   ```
   A goroutine assíncrona de `SalvarTudoAssincrono` **nunca** adquire `m.mu`.
2. **Pipeline de tick em 2 fases (`TICK = 50 ms` / 20 Hz):**
   - **Fase 1 (sob `m.mu`):** `s.mundo.Tick(proximo)` + `s.rede.CapturarQuadro(snap)` produzem um `quadroRede` / `QuadroSnap` imutável em double-buffer (`slots[2]`).
   - **Fase 2 (fora de `m.mu`):** `s.rede.TransmitirQuadro(snap)` executa AOI, priorização de FX e codificação VEP-v2 em paralelo (`2` workers quando `len(conns) >= 16`, cada um com seu `workerScratch` dedicado — zero data race) e enfileira bytes nos escritores G2.
3. **Escritor assíncrono G2 (`internal/transporte/envio.go`):** Uma goroutine escritora por socket, fila FIFO limitada a `64` mensagens ou `128 KiB` (`envioPrazoEscrita = 5 s`). Ao estourar o limite, aplica **close-on-overflow** apenas naquele cliente lento — nunca descarta deltas silenciosamente nem trava o tick ou outros clientes.
4. **Argon2id fora de `m.mu` (`ARGON_CONCORRENCIA`):** Padrão `1` hash simultâneo (configurável `1..4`, ~`46 MiB` por hash), fila de até `40` esperando; excedendo, responde HTTP `503` com `Retry-After: 5`. Nunca calcule Argon2id segurando `m.mu`.
5. **Endurecimento do MCP (`internal/transporte/mcp.go`):**
   - Lote JSON-RPC 2.0 limitado a no máximo `10` chamadas (`mcpMaxLote = 10`).
   - Respostas `>= 1024 B` comprimidas com gzip via `sync.Pool` (`mcpGzipMin = 1024`).
   - Limite de taxa de `240` chamadas/minuto por conta; limpeza periódica de baldes (TTL `5 min`) e cursores (TTL `7 dias`).
   - Pré-validação de formato/tamanho do Bearer (`eco_`/`vat_`) antes do banco e limite por IP de `60` falhas `401` a cada 10 min (`429 Retry-After: 600`), que nunca barra quem tem chave válida.
   - `aguardar` espera fora de `m.mu`.
6. **Chat global e batching VEP-v2:** Chat global tem balde suave (`chatGlobalMax = 3.0`, recarga `1 msg/s`; chat de grupo sem limite). Em `vale-v2`, falas são coalescidas por ciclo de flush num único `OP_JSON_COLD` `{"t":"chats","lista":[...]}` (até `64` pendentes por conexão).

## 6. CI e Verificação

O pipeline oficial está em [`.github/workflows/testes.yml`](.github/workflows/testes.yml) com quatro jobs executados em `push` (`main`) e `pull_request`:

1. **Job `testes` (Go + Node 24 + Bun, SQLite):**
   - `go vet ./...`
   - `go run golang.org/x/vuln/cmd/govulncheck@latest ./...`
   - `go build ./...`
   - `go test -race -count=1` em todos os pacotes, menos `internal/jogo`
   - `node protocol/test_parity.mjs` e `bun protocol/test_parity.mjs` (V8 + JavaScriptCore)
   - `node deploy/cloudflare-pages/test_worker.mjs` e `bun deploy/cloudflare-pages/test_worker.mjs`
   - `node scripts/test_personagem.mjs` e `bun scripts/test_personagem.mjs`
2. **Job `jogo` (SQLite, 3 fatias paralelas):**
   - `bash .github/fatia-testes.sh <fatia> 3 -race -count=1 ./internal/jogo` (a lista vem do `go test -list`, então teste novo entra sozinho)
3. **Job `postgres` (serviço `postgres:17-alpine`, 3 fatias paralelas):**
   - o mesmo comando, com `TEST_DATABASE_URL=postgres://vale:vale@127.0.0.1:5432/vale_test?sslmode=disable`
4. **Job `docker`:**
   - `docker build` e espera o `HEALTHCHECK` do container ficar `healthy`

## 7. Documentação Relacionada

- [CHANGELOG.md](CHANGELOG.md) — histórico completo do projeto desde o primeiro commit (`6126cb3`) até a `main` atual.
- [CLAUDE.md](CLAUDE.md) — resumo executivo e checklist rápido das invariantes.
- [docs/IMPLANTACAO-CLOUDFLARE-PAGES.md](docs/IMPLANTACAO-CLOUDFLARE-PAGES.md) — frontend no Cloudflare Pages com `_worker.js` mesma origem e Dokploy/Traefik.
- [docs/PROTOCOLO-VEP-V2.md](docs/PROTOCOLO-VEP-V2.md) — especificação completa do protocolo VEP-v2, máquina de estados do cliente e guia de evolução de schema.
- [docs/BENCHMARKS-VPS.md](docs/BENCHMARKS-VPS.md) — provas de desempenho com k6 + PostgreSQL real em 2 vCPU (Round 1 vs Round 2).
- [docs/BACKUP-CLOUDFLARE-R2.md](docs/BACKUP-CLOUDFLARE-R2.md) — backup off-site no Cloudflare R2 (Dokploy, Bucket Lock, Lifecycle e `backup-pg.sh`).
- [CONTRIBUTING.md](CONTRIBUTING.md) — termos de contribuição (licença dupla AGPL-3.0 + comercial).
