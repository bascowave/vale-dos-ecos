# Benchmarks de Produção — VPS (2 vCPU / 12 GB RAM / 5 TB/mês)

> **Status histórico (01/01/2027):** relatório de carga de 25/12/2026 (Round 1 `caf9798` vs Round 2 `09170e0`) medido com `vep-v2.0`, mapa `160×160` e PostgreSQL `18.7` de benchmark. A stack de produção atual em [../deploy/docker-compose.vps.yml](../deploy/docker-compose.vps.yml) utiliza **PostgreSQL 17** (`postgres:17-alpine`), e o jogo evoluiu para **Go 1.27**, **nível 50**, **41 capítulos**, **26 desafios**, mapa **`192×192`**, protocolo **`vep-v2.2`** e carregamento do mapa em blocos (`/mapa-blocos.<ver>.bin`, Fatias 1–4). Veja a especificação vigente do protocolo em [PROTOCOLO-VEP-V2.md](PROTOCOLO-VEP-V2.md) e os limites atuais em [ROTEIRO.md](ROTEIRO.md). O texto original abaixo é preservado como registro histórico.

Registro reproduzível das medições de carga realistas do **Vale dos Ecos** com protocolo **VEP-v2**, agentes **MCP** e **PostgreSQL real**, comparando a rodada base (**Round 1**, commit `caf9798`) com a rodada final após otimizações de banco, salvamento assíncrono, batching de chat e integração dos PRs #19 (`FOLEGO=1`) e #20 (`Desafios`) (**Round 2**, commit `09170e0`).

---

## 1. Envelope Alvo da VPS e Metodologia

### 1.1 Envelope de Referência
- **VPS alvo:** `2 vCPU / 12 GB RAM / 100 GB disco NVMe-SSD / 5 TB/mês egress`.
- **Meta:** sustentar até **500 sessões simultâneas** (humanos em navegador + agentes MCP) com folga de CPU/RAM, baixa latência de API/tick e projeção mensal de saída de rede abaixo de `5,0 TB/mês` (decimal, `1 TB = 10^12 B`).

### 1.2 Configuração Exata do Experimento
- **Servidor Go:** binário compilado com **Go 1.27.3** (`linux/amd64`, `27 MB`), fixado estritamente em **2 núcleos via `taskset -c 0,1`**, rodando com:
  - `EVENTOS=1`, `CONQUISTAS=1`, `COVIL=1`, `FOLEGO=1` (Round 2), `ARGON_CONCORRENCIA=1`, `MORADORES=10`, `LIMITE_CONTAS=100000`, `DATABASE_URL` + `BANCO` apontando para PostgreSQL real.
- **Banco de Dados:** **PostgreSQL 18.7** real em contêiner (`postgres:18-alpine`, `--cpus=2 --memory=1536m`), parametrizado conforme `deploy/postgresql.conf`:
  - `max_connections=40`, `shared_buffers=512MB`, `wal_compression=lz4`, `synchronous_commit=on`;
  - `log_min_duration_statement=50` no Round 2 (5× mais rigoroso que `250 ms` no Round 1).
- **Massa de dados real (seed):** **560 contas reais** (460 humanos + 100 agentes MCP) + **10 moradores** = **570 personagens**, 560 sessões válidas, 100 chaves `eco_...` e **70 planos ativos** (60 agentes MCP + 10 moradores) no Round 2. O seed inicial do Round 2 foi criado em `FOLEGO=0` para exercitar de verdade a migração `UsarCurva(true)` e o índice `idx_personagens_plano_ativo` no reinício.
- **Gerador de carga:** **Grafana k6 v1.4.2** (`grafana/k6:1.4.2`, `--network host`), executando:
  - WebSocket binário genuíno (`Sec-WebSocket-Protocol: vale-v2`): `OP_HELLO_C`/`OP_HELLO_S`, validação de `OP_KEYFRAME` e continuidade de `seq` em `OP_TICK`, `OP_VISIBILITY`, `OP_VIEWPORT`, `OP_JSON_COLD` e detecção de `OP_RESYNC`;
  - Ativos estáticos com gzip + `If-None-Match` (`ETag`) e hidratação `/dados.<ver>.json` + `/mapa.<ver>.bin`;
  - Logins reais `/api/entrar` com Argon2id (~12% das sessões), polling periódico de `/api/ranking` e `/api/estado` (pausado quando aba oculta);
  - Agentes IA via JSON-RPC 2.0 `POST /mcp` (`initialize`, `tools/list`, lotes `observar`/`objetivos`, `executar_plano`, `aguardar(5s)` assíncrono, lotes `contratos`/`eventos`/`conquistas`).
- **Pré-voo:** `node protocol/test_parity.mjs` aprovado (`10 golden vectors + deflate-raw + desafios + fuzz`).
- **Folga da máquina geradora:** host de 8 threads / 11 GiB RAM manteve CPU média de `7,4%–37,1%` e `MemAvail >= 3,17 GiB` — **zero saturação do gerador de carga**.

### 1.3 Fórmula de Projeção de Rede (L3 + TLS 1.3 + 4% WAN @ 500p)

Toda projeção mensal em `TB/mês` usa a fórmula conservadora abaixo (incluindo cabeçalhos WebSocket, TLS 1.3, IPv4/TCP, polling HTTP e 4% de retransmissões WAN):

```text
WS_L3_TLS        = L7_ws_Bps + ws_frames_per_sec * (4B WS + 22B TLS1.3 + 52B IPv4/TCP)
HTTP_poll_L3_TLS = 200 B/s + 0.133 rps * (250B hdr + 74B TLS/TCP)
Wire_Total       = (WS_L3_TLS + HTTP_poll_L3_TLS) * 1.04
TB_por_mes       = Wire_Total * 500 * 2_592_000 / 1e12
```

---

## 2. Controle A/B (`vale-v1` JSON vs `vale-v2` Binário — 100p, 30 s)

Medição controlada de 100 jogadores humanos simultâneos por 30 s comparando o protocolo legado JSON (`vale-v1`) contra o binário híbrido (`vale-v2`):

| Métrica | R2 `ab_v1` (100p JSON) | R2 `ab_v2` (100p Binário) | Delta R2 (`v2` vs `v1`) | R1 `ab_v2` (`caf9798`) | R2 vs R1 (`ab_v2`) |
|---|---:|---:|---:|---:|---:|
| Sessões WS OK / Erros / `OP_RESYNC` | 100 / 0 / 0 | 100 / 0 / 0 | 100% limpo | 100 / 0 / 0 | Paridade (0 err) |
| Frames WS (`V1_TXT` vs `KF+TK+COLD`) | 65.267 texto (22,80/s/p) | 152 KF + 22.504 TK + 3.245 COLD (9,18/s/p, 830 comp) | **-59,7% frames** | 149 KF + 22.972 TK + 6.984 COLD (10,63/s/p) | **-53,5% COLD, -13,6% frm/s** |
| **WS L7 Estacionário** | **36.797,5 B/s/p** | **1.159,9 B/s/p** | **-96,85% (31,7×)** | 1.193,6 B/s/p | **-2,8%** |
| WS L7 Total (incl. handshake) | 42.169,4 B/s/p | 1.374,3 B/s/p | **-96,74% (30,7×)** | 1.368,3 B/s/p | +0,4% |
| k6 `data_received` total (30 s) | 142,11 MB | 27,34 MB | **-80,8%** | 26,99 MB | +1,3% (`desafios`+`folego`) |
| **500p L3+TLS1.3+4%WAN (só WS)** | **52,00 TB/mês** | **2,53 TB/mês** | **-95,1%** | 2,73 TB/mês | **-7,3%** |
| **500p L3+TLS1.3+4%WAN (WS+poll)** | **52,32 TB/mês** (10,5× acima) | **2,86 TB/mês** (**43% abaixo de 5 TB**) | **-94,5%** | 3,05 TB/mês | **-6,5%** |
| CPU Go (2 núcleos média / máx) | 15,2% / 25,4% | 5,4% / 18,5% | **-64,5% (2,8× menos)** | 5,2% / 16,8% | Estável |
| Go RSS pico / FDs pico→fim | 64,9 MB / 771→74 | 68,0 MB / 741→75 | Limpo, plano | 75,8 MB / 774→74 | **-10,3% RSS** |
| PostgreSQL CPU média / máx / RSS / conns | 1,3% / 8,7% / 59,5 MB / 2 | 1,5% / 11,3% / 61,6 MB / 3 | Desprezível | 1,5% / 12,4% / 91,5 MB / 2 | **-32,7% PG RSS** |

---

## 3. Os 4 Cenários de Usuários Reais — Round 1 (`caf9798`) vs Round 2 (`09170e0`)

Todos os 4 cenários combinam humanos (`vale-v2`) + agentes IA (`POST /mcp`) contra PostgreSQL real em 2 vCPU:

| Cenário | Métrica | Round 1 (`caf9798`) | Round 2 (`09170e0`) | Delta (R2 vs R1) |
|---|---|---:|---:|---:|
| **1. Dinâmico (90 s)**<br>500 VUs (425 hum + 75 MCP)<br>Estresse de chat global (~5,7–6,5/s)\* | HTTP Static p50 / p95 / p99 | 0,7 / 5,8 / 14,4 ms | 1,0 / 13,8 / 36,7 ms | +22,3 ms p99 (0,00% err) |
| | **HTTP API p50 / p95 / p99** | 1,1 / 29,1 / **210,8 ms** | 2,0 / 33,6 / **112,0 ms** | **-46,9% p99 (-98,8 ms)** |
| | **MCP Fast p50 / p95 / p99 (Err)** | 3,3 / 46,0 / **238,7 ms** (0,00%) | 5,0 / 54,1 / **175,7 ms** (0,00%) | **-26,4% p99 (-63,0 ms)** |
| | WS Conn / Hello / Entrar p95 | 4,2 / 4,0 / 70,5 ms | 9,3 / 6,0 / **62,4 ms** | **-11,5% entrar p95** |
| | WS Sessões OK / Erros / `OP_RESYNC` | 1.000 / 17 / 0 | **1.025 / 0 / 0** | **17 → 0 erros** |
| | WS `OP_JSON_COLD` / frm/s/p | 214.595 / 12,04 | **129.951 / 9,17** | **-39,4% COLD / -23,8% frm/s** |
| | Batching de `chats` (frames / itens) | Individual | 93.335 frm / 181.867 itens (1,95 méd, máx 10) | **-48,7% frames chat (0 avulsos)** |
| | WS L7 / 500p TB/mês (só WS / +poll) | 3.329,2 B/s/p / 5,75 / 6,08 | 3.667,9 B/s/p / 5,91 / 6,24\* | +2,6% (estresse chat + `folego`) |
| | Go CPU (2c méd/máx) / RSS pico→fim | 41,3% / 76,9% / 308→241 MB | 46,1% / 91,9% / 350→204 MB | RSS final **-15,2%** |
| | `Tick lento` máx / máx `gravação` | 257 ms / 251 ms | **152 ms / 188 ms†** | **-40,9% tick máx** |
| **2. Estático (60 s)**<br>425 VUs (350 hum + 75 MCP)<br>2 ondas simultâneas (*thundering herd*) | HTTP Static p50 / p95 / p99 | 181,7 / 393,5 / 530,9 ms | 186,0 / 482,5 / 606,9 ms | +14% (0,12% = 9× `503` Argon) |
| | **HTTP API p50 / p95 / p99** | 3,2 / 116,0 / **167,6 ms** | 8,8 / **85,4 / 111,0 ms** | **-26,4% p95 / -33,8% p99** |
| | MCP Fast p50 / p95 / p99 (Err) | 22,1 / 526,9 / 1.049,4 ms (0,00%) | 19,6 / 1.037,4 / 1.429,1 ms (0,00%) | p50 -11%, 0,00% err |
| | WS Sessões OK / Erros / `OP_RESYNC` | 700 / 0 / 0 | **700 / 0 / 0** | 100% limpo |
| | WS `OP_JSON_COLD` / frm/s/p | 48.972 / 7,24 | **28.865 / 5,88** | **-41,1% COLD / -18,8% frm/s** |
| | Batching de `chats` (frames / itens) | Individual | 12.465 frm / 17.784 itens (1,43 méd, máx 5) | **-29,9% frames chat (0 avulsos)** |
| | WS L7 / **500p TB/mês (só WS / +poll)** | 2.829,6 B/s/p / 4,58 / 4,90 | 2.960,0 B/s/p / **4,61 / 4,94** | **Abaixo de 5,0 TB/mês** |
| | Go CPU (2c méd/máx) / PG CPU máx | 32,5% / 82,9% / PG 49,0% | 33,0% / 85,2% / **PG 33,2%** | **-32,2% PG CPU máx** |
| | `Tick lento` máx / máx `gravação` | 433 ms / 242 ms | **205 ms / 65 ms** | **-52,7% tick / -73,1% gravação** |
| **3. Escalonado (150 s)**<br>Patamares 50 → 150 → 300 → 500<br>(425 hum + 75 MCP) | HTTP Static p50 / p95 / p99 | 3,4 / 77,2 / 88,7 ms | 5,7 / 75,5 / 101,8 ms | p95 -2,2% (0,05% = 5× `503` Argon) |
| | **HTTP API p50 / p95 / p99** | 1,0 / 7,6 / **121,5 ms** | 1,1 / 9,7 / **35,1 ms** | **-71,1% p99 (-86,4 ms)** |
| | MCP Fast p50 / p95 / p99 (Err) | 2,4 / 20,0 / 247,9 ms (0,00%) | 2,7 / 24,1 / 280,3 ms (0,00%) | 3.215 chamadas, 0,00% err |
| | WS 101 OK / Proto OK / `OP_RESYNC` | 823/823 / 819/823 (4) / 0 | **822/822** / 779/822 (43‡) / **0** | 0 falhas handshake, 0 RESYNC |
| | WS `OP_JSON_COLD` / frm/s/p | 75.649 / 7,53 | **52.375 / 6,78** | **-30,8% COLD / -10,0% frm/s** |
| | Batching de `chats` (frames / itens) | Individual | 22.159 frm / 28.120 itens (1,27 méd, máx 10) | **-21,2% frames chat (0 avulsos)** |
| | WS L7 / **500p TB/mês (só WS / +poll)** | 2.474,7 B/s/p / 4,13 / 4,45 | 2.569,8 B/s/p / **4,18 / 4,50** | **Abaixo de 5,0 TB/mês** |
| | Go CPU (2c méd) / PG máx / RSS fim | 19,0% / 15,2% / 305,7 MB | 20,8% / **13,7%** / **248,9 MB** | **-18,6% RSS final** |
| | `Tick lento` em 0–149 s / teardown | **8×** stalls `SalvarLote` (`178–933 ms`, máx grav **905 ms**) | **0×** stalls `SalvarLote` em 0–149 s (`gravação 0 ms`); 1× `1.491 ms` em T=152 s‡ | **100% dos stalls de 15 s eliminados** |
| **4. Escalonado Rápido / Spike (75 s)**<br>0 → 500 → 50 | HTTP Static p50 / p95 / p99 | 1,2 / 10,1 / 24,7 ms | 1,3 / 11,5 / 24,2 ms | Paridade (**0,00% err**) |
| | HTTP API p50 / p95 / p99 | 1,0 / 8,5 / 21,6 ms | 1,2 / 10,9 / 26,4 ms | Paridade (**0,00% err**) |
| | **MCP Fast p50 / p95 / p99 (Err)** | 3,0 / **106,5** / 610,2 ms (0,04%§) | 3,2 / **78,4** / 610,8 ms (**0,00%**) | **-26,4% p95, 0,00% err** |
| | WS Sessões OK / Erros / `OP_RESYNC` | 752 / 0 / 0 | **743 / 0 / 0** | 100% limpo |
| | WS `OP_JSON_COLD` / frm/s/p | 61.636 / 7,76 | **46.230 / 6,94** | **-25,0% COLD / -10,6% frm/s** |
| | Batching de `chats` (frames / itens) | Individual | 23.584 frm / 27.544 itens (1,17 méd, máx 10) | **-14,4% frames chat (0 avulsos)** |
| | WS L7 / **500p TB/mês (só WS / +poll)** | 2.896,8 B/s/p / 4,72 / 5,05 | 2.919,8 B/s/p / **4,67 / 4,99** | **Abaixo de 5,0 TB/mês (-1,1%)** |
| | Go CPU (2c méd) / Recup. 50p CPU | 34,2% / 9,7% | 34,1% / **7,9%** | **-18,6% CPU recuperação** |
| | **`Tick lento` máx / máx `gravação`** | **519 ms / 321 ms** | **214 ms / 45 ms** | **-58,8% tick / -86,0% gravação** |

- \* `Dinâmico` manteve intencionalmente a cadência de estresse de chat global (`CHAT_RATE=0.035`, `517` falas globais → `181.867` entregas) para comparar o batching de `chats` contra o Round 1; os cenários 2–4 usam razões realistas de MMO (~1,5 chat global/s) e ficaram todos abaixo de `5,0 TB/mês`.
- † Detalhado na seção 8 (`banco.medir()` soma tempo de escrita assíncrona no contador global de `gravação`; simulação real foi `0 ms`).
- ‡ Detalhado na seção 8 (desconexão simultânea de 425 VUs no teardown de `T=149 s`).
- § No Round 1, `0,04%` correspondeu a 1 chamada `aguardar` cancelada pelo teardown do k6 entre 2.260 chamadas; no Round 2, `0,00%` de erro.
- Todas as respostas HTTP não-200/304 em todas as execuções (`9` em `estatico`, `5` em `escalonado` no R2; `2` e `12` no R1) foram **100% respostas intencionais `503 Retry-After: 5`** da fila de proteção Argon2id (`ARGON_CONCORRENCIA=1`, fila de 40).

---

## 4. Detalhamento por Patamar — Escalonado (`50 → 150 → 300 → 500`)

Cada patamar foi mantido por `30 s` com rampas de transição intermediárias:

| Patamar (30 s) | WS L7 B/s/p (R1 → R2) | 500p TB/mês WS+poll (R1 → R2) | HTTP p50/p95 (R1 → R2) | MCP Fast p50/p95 (R1 → R2) | Go CPU 2c méd (R1 → R2) | Go RSS Máx (R1 → R2) | PG CPU méd / conns (R2) |
|---|---:|---:|---:|---:|---:|---:|---:|
| **50p** (12–39 s) | 858,5 → **1.019,4** | 2,28 → **2,41** (2,09 WS) | 0,9/1,2 → **0,7/1,5 ms** | 1,6/3,5 → **1,6/4,1 ms** | 4,3% → **5,1%** | 124,3 → **198,9 MB** | 0,6% / 4 |
| **150p** (50–77 s) | 2.135,7 → **2.014,6** | 4,00 → **3,75** (3,43 WS) | 0,9/1,8 → **1,0/1,6 ms** | 1,6/5,6 → **1,7/7,0 ms** | 10,7% → **11,9%** | 195,6 → **223,0 MB** | 2,8% / 4 |
| **300p** (88–115 s) | 2.248,1 → **2.316,1** | 4,15 → **4,16** (3,83 WS) | 0,9/3,4 → **1,1/5,3 ms** | 1,8/5,9 → **2,1/9,6 ms** | 18,4% → **16,8%** | 201,5 → **166,8 MB** | 3,4% / 4 |
| **500p** (122–149 s) | 2.965,3 → **3.245,3** | 5,12 → **5,41** (5,09 WS) | 1,0/10,5 → **1,2/12,4 ms** | 2,6/18,9 → **3,0/19,9 ms** | 39,3% → **45,7%** | 290,3 → **328,5 MB** | 3,8% / 6 |

*(Nos patamares de 150p–300p o Round 2 manteve ou reduziu egress, CPU e RSS. No pico estático de 500p com apenas 18,7% de abas ocultas + 60 agentes extras pré-semeados em planos ativos, o patamar atingiu `5,41 TB/mês` pontuais enquanto a média estacionária da corrida inteira permaneceu em `4,50 TB/mês`.)*

---

## 5. Pico vs Recuperação — Escalonado Rápido / Spike (`0 → 500 → 50`)

Rampa de `0 → 500` em `10 s`, sustentação por `35 s`, queda para `50` em `10 s` e observação por `20 s`:

| Fase | WS L7 B/s/p (R1 → R2) | HTTP p50/p95 (R1 → R2) | MCP Fast p50/p95 (R1 → R2) | Go CPU 2c méd (R1 → R2) | Go RSS Fim (R1 → R2) | FDs Fim (R1 → R2) |
|---|---:|---:|---:|---:|---:|---:|
| **Pico 500p** (12–44 s) | 3.102,5 → **3.092,4** | 1,0/8,2 → **1,2/8,5 ms** | 2,7/17,0 → **2,9/18,9 ms** | 43,0% → **43,2%** | 174,1 → **177,9 MB** | 3.106 → **3.082** |
| **Recuperação 50p** (57–74 s) | 1.544,3 → **1.507,8** | 0,4/1,4 → **0,4/1,9 ms** | 1,5/4,2 → **1,5/3,4 ms** | 9,7% → **7,9%** | 246,7 → **212,9 MB** | 2.720 → **2.702** (→ **78** pós-saída) |

---

## 6. Prova Antes → Depois das 3 Otimizações + Integração PR #19 / PR #20

| Otimização / Entrega | Antes (Round 1 `caf9798`) | Depois (Round 2 `09170e0`) | Evidência Verificada |
|---|---|---|---|
| **1. Boot `ComPlanoAtivo()` (`plano_ativo`)** | **260–324 ms** (Seq Scan + cast `dados::jsonb`) | **0,111 ms** (70 linhas) / **0,191 ms** (364 linhas, 0 Heap Fetches) | `Index Only Scan using idx_personagens_plano_ativo` (`idx_scan=12`, **1.360×–2.900× mais rápido**, **0** slow logs `>50 ms` no boot) |
| **2. `SalvarTudoAssincrono` + Multi-Row Upsert PG** | **8×** stalls de 15 s em `escalonado` (até **933 ms**, `gravação 905 ms`); `dinamico` `257 ms`; `spike` `519 ms` (`grav 321 ms`) | **0 ms** de stalls de autosave durante gameplay (`escalonado` 0–149 s: `gravação 0 ms`; `spike` máx `45 ms`; `estatico` `65 ms`) | Upsert multi-row de 200 linhas (`SET LOCAL synchronous_commit = off`) roda em `53–56 ms` fora de `m.mu`; HTTP API p99 caiu **-71,1%** (`escalonado`), **-46,9%** (`dinamico`) e **-33,8%** (`estatico`) |
| **3. Batching de `chats` (`{"t":"chats","lista":[...]}`)** | 1 frame `OP_JSON_COLD` por fala (`214.595` COLD em `dinamico`) | **0** frames individuais `{"t":"chat"}` em `vale-v2` | `OP_JSON_COLD` caiu **-25,0% a -53,5%** em todas as corridas V2; em `dinamico`, `181.867` itens couberam em `93.335` frames (`1,95` méd, máx `10`, **-48,7%** frames de chat); `ab_v2` caiu `3,05 → 2,86 TB/mês` e `spike` caiu abaixo do teto (`5,05 → 4,99 TB/mês`) |
| **PR #19 (`FOLEGO=1` + `UsarCurva`)** | N/A | **570 fichas convertidas em 812 ms** de boot total (`0` queries PG >50 ms) | `OP_HELLO_S` `folegoAtivo=true` (`3.695/3.695`), `/dados.<ver>.json` `folego=true`, MCP `tools/list` (`sem_folego`) e `observar` (`folego`) validados em `2.845` chamadas (`0,00%` erro) |
| **PR #20 (`Desafios` + `SpawnFlagDesafio`)** | N/A | **16 desafios** no catálogo e hash verificados | `/dados.7b37de91662a.json` validado em `1.725/1.725` cargas frias; `SpawnFlagDesafio` (`0x02`) verificado em `protocol/test_parity.mjs` |

---

## 7. Saúde Acumulada do PostgreSQL 18.7 e Prova de Zero Regressão

### 7.1 PostgreSQL 18.7 (todas as 7 rodadas + seed, `log_min_duration_statement = 50 ms`)
- **Commits acumulados:** `56.324`
- **Deadlocks / arquivos temporários:** `0` deadlocks, `0` temp files
- **Buffer cache hit:** `99,96%`
- **Tamanho em disco:** `13 MB`
- **Conexões simultâneas:** pico `8 / 40` (`active_max = 3`)
- **RSS do PostgreSQL:** `61–82 MB` (reduzido de `91–103 MB` no Round 1)
- **Uso de `idx_personagens_plano_ativo`:** `idx_scan = 12`, `idx_tup_read = 2.274`, `idx_tup_fetch = 495`
- **Auditoria de queries `> 50 ms`:**
  - `ab_v1`: `0` queries;
  - `ab_v2`: `1` (`154,9 ms` `commit`);
  - `dinamico`: `29` `commit`s (`50,8–841,2 ms`), **todos** durante o ramp-down final de teardown — **`0` queries lentas durante 85 s de jogo ativo a 500 VUs**;
  - `estatico`: `36` (`35` `commit`s de `52–166 ms` nas desconexões sincronizadas de onda + `1` multi-row upsert de 200 linhas em `56,7 ms`);
  - `escalonado`: `2` (upserts em lote de 200 linhas a `53,7 ms`; **`0` commits lentos em 150 s**);
  - `spike`: `1` (`60,5 ms` `commit` em 75 s).

### 7.2 Integridade Fim-a-Fim (Round 2)
- **WebSocket 101:** `0` falhas em **3.795** conexões.
- **Sincronia VEP-v2:** **`0` `OP_RESYNC`** em **467.521 `OP_TICK` + 5.531 `OP_KEYFRAME`**.
- **MCP JSON-RPC 2.0:** **`0,00%`** de erro em **10.678** chamadas.
- **Estabilidade do servidor:** `0` panics, `0` vazamentos de memória, FDs devolvidos integralmente após encerramento (`3.122 → 78`).

---

## 8. Observações Transparentes (Não-Bloqueantes)

Para transparência total sobre o comportamento observado sob carga sintética extrema:

1. **Cliff de desconexão simultânea no teardown (`T=149–152 s` em `escalonado`):**
   - No encerramento simultâneo de 425 VUs no exato mesmo tick, `Desconectar()` (`internal/jogo/mundo.go`) e `podeSair()` ainda chamam `m.Banco.Salvar(p.D.ID, p.D)` sincronamente por jogador sob `m.mu`, produzindo `+947` commits em `3,6 s` (um único tick de `1.491 ms` em `T=152 s`, cortando 43 tentativas tardias de `entrar` no `gracefulStop` do k6) e os 29 commits lentos de teardown em `dinamico`.
   - Não afeta operação normal (jogadores humanos não encerram 425 abas no mesmo milissegundo), mas é uma micro-otimização simples para o futuro: marcar `p.DBSujo = true` ou enfileirar saídas no flusher assíncrono em lote.
2. **Atribuição do contador `gravação` em `banco.medir()`:**
   - Em `dinamico`, apareceu o log `Tick lento: 152 ms (gravação 188, envio 1, simulação 0)`, onde `gravação` excede a duração total do tick porque `banco.medir()` acumula o tempo de banco da goroutine assíncrona de `SalvarLote` no contador global `MSGravando` lido pelo `Medidor`. A simulação do tick levou `0 ms`. Isolar a contabilidade da goroutine de background deixará a atribuição de `Tick lento` exata.
3. **Salvaguarda de `COVIL=1` em `cmd/vale-dos-ecos/main.go`:**
   - Quando `COVIL=1` está ativo, `main.go` ignora `DATABASE_URL` e cai para `BANCO` (padrão `dados/covil-teste.db`) para proteger bancos de produção. Para testar `COVIL=1` contra PostgreSQL num ambiente isolado de benchmark, basta informar a mesma URL também em `BANCO`.
