# CLAUDE.md — Guia Rápido do Repositório

Referência concisa para trabalho diário no **Vale dos Ecos**. Para o manual completo de arquitetura e invariantes, consulte [AGENTS.md](AGENTS.md), [docs/PROTOCOLO-VEP-V2.md](docs/PROTOCOLO-VEP-V2.md) e [docs/BENCHMARKS-VPS.md](docs/BENCHMARKS-VPS.md).

## Alvo e Stack

- **Linguagem/Runtime:** Go `1.27` (stdlib + `gorilla/websocket`, `pgx/v5`, `modernc.org/sqlite`, `x/crypto`, `x/text`) e frontend Canvas em ES Modules vanilla (zero bundler, zero deps).
- **VPS alvo:** `2 vCPU / 12 GB RAM / 100 GB disco NVMe-SSD / 5 TB/mês egress` (`deploy/docker-compose.vps.yml`: PostgreSQL 17 + binário Go + Caddy 2).
- **Mapa rápido:**
  - `cmd/vale-dos-ecos/`: entrypoint do servidor (e utilitários em `cmd/`).
  - `internal/jogo/`: simulação (`mundo.go`, `snapshot.go`), regras (`conteudo.go` — 88 itens, 46 receitas, 18 criaturas, 22 recursos, mapa `192×192`, nível máx. `50`, Tier 5 Ecolita; `desafios.go` — 26 desafios; `conquistas.go` — 188 conquistas), banco SQLite/PG (`banco.go`, `banco_pg.go`, `migracoes.go`, `curva.go`), cripto (`cripto.go`).
  - `internal/protocolo/`: codec binário VEP-v2.2 (`protocolo.go`, 10 campos de aparência em 5 bytes com `corDetalhe`).
  - `internal/transporte/`: HTTP/cache + `/mapa-blocos.<ver>.bin` (`servidor.go`), WebSocket 2 fases (`rede.go`), writer assíncrono G2 (`envio.go`), MCP (`mcp.go`), OAuth 2.1 (`oauth.go`), Google OIDC, Sign in with Apple e e-mail (Brevo/Resend/SMTP).
  - `protocol/`: SSOT `vep-v2.json` (`vep-v2.2`), vetores de ouro `vectors.json`, teste de paridade `test_parity.mjs`.
  - `web/`: cliente JS (`protocolo.js`, `rede.js`, `jogo.js`, `dom.js`, `gpu_paleta.js`, `blocos_mapa.js`, `medidor.js`, `audio.js`, `musica.js`, `embed.go`).
  - `deploy/`: `docker-compose.vps.yml` (logs em journald), `postgresql.conf`, `Caddyfile`, `backup-pg.sh`, `cloudflare-pages/`.
  - `scripts/`: `test_personagem.mjs`.
  - Histórico completo: [CHANGELOG.md](CHANGELOG.md).

## Invariantes Inegociáveis

### Protocolo VEP-v2 & Frontend
- `protocol/vep-v2.json` é o SSOT. Mudanças no formato exigem atualização simultânea de `internal/protocolo/protocolo.go`, `web/protocolo.js` e `protocol/vectors.json`, validada por `node protocol/test_parity.mjs`.
- `web/protocolo.js` e `web/rede.js`: zero bundler, zero dependências e **zero `BigInt`**.
- `web/rede.js` deve emitir apenas **Plain Objects `{}` e Arrays `[]`** (exceto `mundo.chao: Uint8Array`) com IDs canônicos `j/c/r/e/s` — `web/paineis.js` usa `JSON.stringify` para dirty-check.
- Criaturas de `eventos`, `covil` e `desafios` são anexadas em `mundo.criaturas` como propriedades **não-enumeráveis** (`configurable: true, enumerable: false`), mas incluídas no `Catalogo` (ordenado por ASCII/UTF-8) e no `mundoHash`.
- **NUNCA comprimir `web/arte/pessoa.bin`** (nem `.png`/`.woff2`) no HTTP ou no proxy — `pessoa.bin` já é gzip interno para `DecompressionStream`.
- Novo arquivo em `web/` exige atualizar **ambos**: `//go:embed` em `web/embed.go` **e** a lista `PUBLICOS` em `internal/transporte/servidor.go`.

### Banco de Dados (PostgreSQL 17 em produção + SQLite em testes)
- `DATABASE_URL` (`postgres://...`) seleciona PostgreSQL 17; sem ela, `BANCO` seleciona SQLite. (`COVIL=1` ignora `DATABASE_URL` por segurança.)
- Passe toda query por `b.q(...)` / métodos do `Banco` (`?` → `$1..$N`), use `ON CONFLICT` portável, `inserirRetornandoID` e `b.Transacao(fn)` (`BeginTx` unificado e reentrante).
- Toda mudança persistente no jogador deve marcar `DBSujo`; o autosave de 15 s roda via `SalvarTudoAssincrono` fora de `m.mu` (no PG: multi-row upsert em blocos de 200 com `SET LOCAL synchronous_commit = off`, mantendo `on` em auth/mercado). Moradores ativos ficam isentos de `podeSair` e usam esse mesmo autosave.
- Histórico de migrações em `schema_migrations` (`migracoes.go`, versões `1..9`: `1..8` legadas idempotentes, `9` `indices_limpeza_periodica` com `sempre: false` atômica em transação; consultável via `MigracoesAplicadas()`); fica fora de `tabelasImportar` de propósito pois `Abrir(dsn)` já a inicializa no destino.
- Mantenha `ranking_resumo` e `personagens.plano_ativo` (índice parcial `idx_personagens_plano_ativo`) sempre atualizados atomicamente; `UsarCurva` (`FOLEGO=1`) converte XP + `ranking_resumo` na mesma transação antes de abrir o mundo.
- `ContaDaSessaoRapida` usa `sessoesCache`: revogue sessões apenas via `EncerrarSessao`, `EncerrarSessoesDaConta`, `AlterarSenha` ou `RemoverConta`.

### Concorrência & Transporte
- **Ordem estrita de locks (nunca inverter):** `m.mu` → `r.mu` → `c.stMu` → `c.envio.mu` (folha).
- **Tick em 2 fases (`50 ms`):** Fase 1 sob `m.mu` (`Tick` + `CapturarQuadro`), Fase 2 fora de `m.mu` (`TransmitirQuadro`, 2 workers paralelos com `workerScratch` quando online ≥ 16).
- **Writer G2 (`envio.go`):** 1 goroutine por socket, fila máxima `64` msgs / `128 KiB`, **close-on-overflow** (nunca descarta delta nem trava o tick).
- **`ARGON_CONCORRENCIA=1`** por padrão (`1..4`, fila 40 → `503 Retry-After: 5`), sempre fora de `m.mu`.
- **MCP (`/mcp`):** lote JSON-RPC `<= 10`, gzip `>= 1024 B`, `240` req/min por conta, `aguardar` fora de `m.mu`.

## Verificação (CI)

Definida em [`.github/workflows/testes.yml`](.github/workflows/testes.yml):
- Job `testes`: `go vet ./...`, `govulncheck`, `go build ./...`, `go test -race -count=1` em tudo menos `internal/jogo`, `test_parity.mjs`, `deploy/cloudflare-pages/test_worker.mjs` e `scripts/test_personagem.mjs` (em Node 24 e Bun 1.4.5).
- Job `jogo`: `internal/jogo` com `-race` em 3 fatias paralelas (`.github/fatia-testes.sh`).
- Job `postgres`: as mesmas 3 fatias com `TEST_DATABASE_URL=...` sobre `postgres:17-alpine`.
- Job `docker`: monta a imagem e espera o `HEALTHCHECK` do container.
