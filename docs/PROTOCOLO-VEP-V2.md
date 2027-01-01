# Protocolo VEP-v2 (Vale Wire Protocol v2)

Especificação técnica e guia de desenvolvimento do protocolo de rede **VEP-v2** (`schema_id: "vep-v2.2"`, subprotocolo WebSocket `vale-v2`), com fallback transparente para o protocolo legado JSON (`vale-v1`).

- **SSOT (Single Source of Truth):** [`protocol/vep-v2.json`](../protocol/vep-v2.json)
- **Codec Go (stdlib pura):** [`internal/protocolo/protocolo.go`](../internal/protocolo/protocolo.go)
- **Codec JS (ES Modules vanilla, zero bundler, zero BigInt):** [`web/protocolo.js`](../web/protocolo.js)
- **Adaptador resiliente no navegador:** [`web/rede.js`](../web/rede.js)
- **Pipeline servidor (2 fases + AOI + cadência adaptativa):** [`internal/transporte/rede.go`](../internal/transporte/rede.go) e [`internal/transporte/envio.go`](../internal/transporte/envio.go)
- **Paridade bit-a-bit Go ↔ JS:** [`protocol/vectors.json`](../protocol/vectors.json) e [`protocol/test_parity.mjs`](../protocol/test_parity.mjs)

---

## 1. Por que VEP-v2 híbrido?

No protocolo legado (`vale-v1`), cada quadro envia entidades, FX, estado pessoal (`eu`), grupo e progresso como JSON textual completo — gerando `~31–37 KB/s` por jogador em L7 (`44–52 TB/mês` projetados para 500 jogadores em L3 + TLS 1.3 + 4% WAN), quase **10× acima** da cota mensal de `5 TB/mês` da VPS alvo (`2 vCPU / 12 GB RAM`).

O **VEP-v2** adota um desenho **híbrido**:

| Caminho | Formato | Motivo |
|---|---|---|
| **Hot-path** (`OP_TICK`, `OP_KEYFRAME`, controle) | Binário compacto sem esquema externo (uvarint, bitmasks, interning de catálogo, nibbles) | Elimina repetição de chaves JSON e strings em 100% dos ticks (`-96,85%` de bytes L7 vs `vale-v1`, `2,8×` menos CPU no servidor). |
| **Cold-path** (`OP_JSON_COLD`: mercado, perfil, wiki, `eu_cold`, `chats`, grupo estrutural, eventos, covil) | UTF-8 JSON com `deflate-raw` stateless seletivo (`>= 1024 B`) | Evolução aditiva trivial para painéis de UI, sem acoplamento binário e sem overhead em mensagens raras. |
| **Mundo estático** (`/dados.<ver>.json` + `/mapa.<ver>.bin` + `/mapa-blocos.<ver>.bin`) | HTTP imutável (`max-age=31536000, immutable`) + `localStorage` por `mundoHash` | Retira o mapa e as tabelas do handshake WebSocket; o chão usa 4 bits por casa (`2` tiles/byte) e blocos sob demanda (`web/blocos_mapa.js`) reduzem o download inicial. |

**Por que não Protobuf / FlatBuffers / MessagePack?**
- Protobuf e FlatBuffers exigem pipeline de codegen/bundler no frontend, quebrando o princípio do projeto de zero bundler/zero dependências em `web/` e stdlib pura em `internal/protocolo/`.
- MessagePack ainda serializa nomes de campos e strings repetidas a cada tick e não entrega bitmasks compactos nem `WireID` de 1–2 bytes.
- Compressão `permessage-deflate` do WebSocket é desabilitada intencionalmente (`EnableCompression: false` no `Upgrader`) para evitar `~32–64 KiB` de janela deslizante por conexão em RAM e custo de CPU em centenas de sockets.

---

## 2. Negociação de Subprotocolo e Cabeçalho Wire

O cliente solicita `new WebSocket(url, ['vale-v2', 'vale-v1'])` (ou apenas `['vale-v1']` quando `forceJsonFallback` está ativo ou `DecompressionStream` não existe no navegador). O servidor aceita `vale-v2` por padrão e cai graciosamente para `vale-v1` se o cliente negociar texto.

### 2.1 Cabeçalho Fixo

Todo frame binário VEP-v2 começa com **2 bytes** (ou **6 bytes** quando `has_seq = 1`):

```text
Offset 0 (uint8) — Flags + Versão:
  bits 0..2 : ver      (uint3, obrigatório == 2)
  bit  3    : comp     (1 = payload após cabeçalho comprimido com deflate-raw RFC 1951)
  bit  4    : has_seq  (1 = inclui epoch:u16_le + seq:u16_le nos offsets 2..5)
  bit  5    : urgent   (1 = frame liberado fora da cadência normal por evento urgente)
  bits 6..7 : reserved (0 ao codificar, ignorado ao decodificar)

Offset 1 (uint8) — opcode

Se has_seq == 1:
  Offset 2..3 (uint16 LE) : epoch
  Offset 4..5 (uint16 LE) : seq
```

### 2.2 Compressão e Limites de Segurança

- **Codec:** `deflate-raw` (RFC 1951, `compress/flate` no Go ↔ `DecompressionStream('deflate-raw')` no navegador).
- **Limiar:** `threshold_bytes = 1024` (só ativa `comp = 1` quando o corpo excede 1024 B e realmente encolhe).
- **Escopo:** apenas os bytes **após** o cabeçalho fixo (offset `2` se `has_seq = 0`, offset `6` se `has_seq = 1`).
- **Limites defensivos contra payloads malformados:**
  - `max_array = 4096`
  - `max_string = 2048`
  - `max_name = 64`
  - `max_frame = 1048576` (`1 MiB`)
- **Sentinelas:**
  - `no_wire_id = 0`
  - `no_index_u16 = 0xFFFF` (`65535`)
  - `no_patente_u8 = 0xFF` (`255`)
  - `no_prev_piso_u8 = 0xFF` (`255`)
  - `desgaste_delete_u16 = 0xFFFF` (`65535`)

---

## 3. Opcodes

| Opcode | Nome | Direção | `has_seq` | Payload |
|---|---|---|---:|---|
| `0x01` | `OP_HELLO_C` | `C → S` | 0 | JSON (`deflate-raw` opcional): `{protoVer, schemaHash, mundoHash, caps?, rx?, ry?, hidden?}` |
| `0x02` | `OP_HELLO_S` | `S → C` | 0 | JSON (`deflate-raw` opcional): `{protoVer, schemaHash, mundoHash, versao, caps?, conquistas?, eventosAtivo?, covilAtivo?, folegoAtivo?, dadosUrl?, mapaUrl?, mapaBlocosUrl?, epoch, tickHz, roomId?}` |
| `0x03` | `OP_TICK` | `S → C` | 1 | Sequência de seções `[sec_id:u8][byte_len:uvarint][body]` |
| `0x04` | `OP_KEYFRAME` | `S → C` | 1 | `[room_id:u32_le]` seguido de seções `[sec_id:u8][byte_len:uvarint][body]` |
| `0x05` | `OP_RESYNC` | `C → S` | 0 | `[epoch:u16_le][seq:u16_le][reason:u8]` (`1=seq_gap`, `2=unknown_ent`, `3=decode_err`, `4=tab_resume`) |
| `0x06` | `OP_VISIBILITY` | `C → S` | 0 | `[hidden:u8]` (`0` visível, `1` oculta) |
| `0x07` | `OP_VIEWPORT` | `C → S` | 0 | `[rx:u8][ry:u8]` (meia largura e meia altura em casas) |
| `0x10` | `OP_JSON_COLD` | `S ↔ C` | 0 | UTF-8 JSON (`deflate-raw` opcional quando `>= 1024 B`) |

Comandos de entrada do cliente (`entrar`, `mover`, `alvo`, `plano`, `falar`, `mercado`, etc.) também continuam aceitos como JSON (via texto ou `OP_JSON_COLD`).

---

## 4. Primitivas de Codificação

### 4.1 `WireID` (5 prefixos)

Todo ID de entidade canônico é codificado como um `uvarint` (`uint32`) sem `BigInt`:

```text
wire_id = (kind3 & 0x07) | (num << 3)     // num ∈ [0 .. 536_870_911] (29 bits)
```

| `kind3` | Prefixo | Entidade | Exemplo |
|---:|---|---|---|
| `0` | `""` | Nenhum / nulo (sentinela `0`) | `""` |
| `1` | `j` | Jogador / morador | `j42` |
| `2` | `c` | Criatura comum / desafio | `c0` |
| `3` | `r` | Recurso coletável | `r10` |
| `4` | `e` | Entidade de evento / covil | `e7` |
| `5` | `s` | Monte de item no chão (`chao`) | `s3` |

### 4.2 `aparencia[10]` em 5 Bytes (Nibbles LSB-first)

Os 10 índices inteiros (`0..15`) de visual do personagem são compactados em 5 bytes:

```text
b[0] = a[0] | (a[1] << 4)   // corpo (2)      | pele (8)
b[1] = a[2] | (a[3] << 4)   // cabelo (13)    | corCabelo (12)
b[2] = a[4] | (a[5] << 4)   // olhos (6)      | barba (5)
b[3] = a[6] | (a[7] << 4)   // traje (3)      | corRoupa (10)
b[4] = a[8] | (a[9] << 4)   // corCalca (6)   | corDetalhe (10)
```

### 4.3 Enums Fixos

- **`acoes` (`u8`):** `0=""`, `1="corte"`, `2="mineracao"`, `3="pesca"`, `4="coleta"`, `5="oficio"`.
- **`controles` (`u8`):** `0="h"` (manual), `1="r"` (rotina), `2="a"` (agente), `3="m"` (morador).
- **`atividades` (`u8`):** `["andando", "coletando", "lutando", "fabricando", "descansando", "guardando", "reabastecendo", "esperando", "recuando", "caido", "pausado"]`.

### 4.4 `Catalogo`, `SchemaHash` e `MundoHash`

- **`SchemaHash`:** `FNV-1a 32-bit` de `"vep-v2.2"` (`0x3e0426bb`, calculado em Go e em JS sem `BigInt`). Qualquer divergência no `OP_HELLO_S` força downgrade seguro para `vale-v1`.
- **`Catalogo`:** tabelas de interning deduplicadas e ordenadas deterministicamente por code point ASCII/UTF-8 crescente:
  1. `Itens` (`jogo.ITENS`)
  2. `Criaturas` (`jogo.CRIATURAS` + `jogo.CRIATURAS_DESAFIO` + `jogo.CRIATURAS_EVENTO` se `EVENTOS=1` + `jogo.CRIATURAS_COVIL` se `COVIL=1`)
  3. `Recursos` (`jogo.RECURSOS`)
  4. `Pericias` (`jogo.PERICIAS`, chaves ordenadas + nomes legíveis para `FxNivel`)
- **`MundoHash`:** primeiros 8 bytes (16 dígitos hex) de `SHA-256` sobre as 4 listas em ordem (`itens`, `criaturas`, `recursos`, `pericias`), cada string terminada por `\x00` e cada lista terminada por `\n`.

---

## 5. As 9 Seções de `OP_TICK` e `OP_KEYFRAME`

Cada seção tem cabeçalho `[sec_id:u8][byte_len:uvarint][body]`. Seções com `sec_id` desconhecido são puladas intactas usando `byte_len`. Em `OP_KEYFRAME`, o frame começa com `room_id:u32_le` antes da primeira seção e reinicia o conjunto de entidades visíveis no cliente (`seq = 0`).

| `sec_id` | Nome | Layout do Corpo |
|---:|---|---|
| `0x01` | `SEC_REMOVES` | `count:uvarint`, `wire_id:uvarint[count]` |
| `0x02` | `SEC_PLAYER_META` | `count:uvarint`, itens `{wire_id:uvarint, look_ver:u16_le, nome:str(<=64), aparencia:5B, arma:u16_le, armadura:u16_le, patente:u8(0xFF=null), nivel_combate:u8, vida_max:uvarint, controle:u8}` |
| `0x03` | `SEC_SPAWNS` | `count:uvarint`, itens `[kind:u8]`:<br>• `1 (j)`: `{wire_id, look_ver:u16_le, x:u8, y:u8, dur10:u8, vida:uvarint, acao:u8}`<br>• `2 (c)`: `{wire_id, tipo_idx:u16_le, x:u8, y:u8, dur10:u8, vida:uvarint, vida_max:uvarint, flags:u8 (bit0=ev, bit1=desafio)}`<br>• `3 (r)`: `{wire_id, tipo_idx:u16_le, x:u8, y:u8, cargas:u8}` |
| `0x04` | `SEC_DELTAS` | `count:uvarint`, itens `{wire_id:uvarint, mask:u8, campos...}`:<br>• bit 0 (`0x01`): `pos` (`x:u8, y:u8, dur10:u8`)<br>• bit 1 (`0x02`): `vida:uvarint`<br>• bit 2 (`0x04`): `vida_max:uvarint, nivel_combate:u8`<br>• bit 3 (`0x08`): `acao:u8, controle:u8`<br>• bit 4 (`0x10`): `cargas:u8`<br>• bit 5 (`0x20`): `look_ver:u16_le`<br>• bit 7 (`0x80`): `has_ext` (`[ext_len:uvarint][tlv_bytes]`, pulado se desconhecido) |
| `0x05` | `SEC_FX` | `count:uvarint`, itens `[tipo:u8][corpo]` (18 tipos — tabela na seção 5.1) |
| `0x06` | `SEC_CAM` | `x:u8, y:u8` (enviado apenas a espectadores quando a câmera muda ou em keyframe) |
| `0x07` | `SEC_EU_HOT` | `dirty_mask:u16_le` + campos presentes (tabela na seção 5.2) |
| `0x08` | `SEC_GRUPO_VITALS` | `count:uvarint`, membros `{wire_id:uvarint, ctrl:u8, flags:u8 (bit0=has_stats), se has_stats: [vida:uvarint, vida_max:uvarint, lv:u8, x:u8, y:u8]}` |
| `0x09` | `SEC_PROGRESSO_TICK` | `ativo:u8` (`0=inativo/null`, `1..11=rodando + atividade[ativo-1]`, `128=pausado`). Se `ativo != 0`: `[voltas:uvarint(0=null), volta:uvarint, passos_concluidos:uvarint, passos_total:uvarint, ativo_seg:uvarint, falta_passo:str, falta_plano:str, passo_feito:uvarint, passo_qtd:uvarint, prev_seg:uvarint, prev_piso:u8(0=false,1=true,0xFF=null)]` |

### 5.1 Todos os 18 Tipos de `SEC_FX`

| ID | Tipo (`k`) | Campos binários | Notas |
|---:|---|---|---|
| `0` | `dano` | `i:wire_id, de:wire_id(0=none), x:u8, y:u8, v:uvarint` | Urgente se `i == eu` |
| `1` | `veneno` | `i:wire_id, x:u8, y:u8, v:uvarint` | Urgente se `i == eu` |
| `2` | `aviso` | `i:wire_id, x:u8, y:u8, r:u8, ms:u16_le` | Telegrafia de golpe; sempre urgente |
| `3` | `tiro` | `de_x:u8, de_y:u8, x:u8, y:u8` | Projétil de arqueiro |
| `4` | `cura` | `i:wire_id, x:u8, y:u8, v:uvarint` | Flutuante cosmético (`0` = sem ator) |
| `5` | `item` | `i:wire_id, x:u8, y:u8, item_idx:u16_le, q:uvarint` | Flutuante de coleta/saque (`0` = sem ator) |
| `6` | `nivel` | `i:wire_id, x:u8, y:u8, pericia_idx:u8, n:u8` | Subida de nível (resolve nome via catálogo) |
| `7` | `conquista` | `i:wire_id, x:u8, y:u8` | Desbloqueio de conquista |
| `8` | `fala` | `i:wire_id, x:u8, y:u8, s:str` | Balão de fala no mapa |
| `9` | `sussurro` | `x:u8, y:u8, s:str` | Sussurro ambiental |
| `10` | `ponto` | `x:u8, y:u8` | Marcação de ponto |
| `11` | `pensar` | `i:wire_id, s:str` | Pensamento do agente |
| `12` | `pose` | `i:wire_id, p:str, ms:u16_le` | Animação especial (Covil); urgente |
| `13` | `abrigo` | `i:wire_id, r:u8, ms:u16_le` | Área de abrigo (Covil); urgente |
| `14` | `brasa` | `x:u8, y:u8, ms:u16_le` | Brasa no chão; urgente |
| `15` | `pedra_batch` | `ms:u16_le, n:u8, pontos[n]: (x:u8, y:u8)` | Queda múltipla de pedras no Covil; urgente; `expandirFx` / `web/rede.js` entrega `pedras` prontas para o cliente |
| `16` | `morte` | `i:wire_id, x:u8, y:u8, criatura_idx:u16_le` | Morte de criatura (resolve `t` via catálogo); prioritário |
| `17` | `queda` | `i:wire_id, x:u8, y:u8` | Queda de jogador; urgente se `i == eu`; prioritário |

### 5.2 Campos de `SEC_EU_HOT` vs `eu_cold`

O estado pessoal `eu` é dividido entre dados de alta frequência (binários) e dados frios (JSON):

**`SEC_EU_HOT` (`dirty_mask:u16_le`, dentro de `OP_TICK`/`OP_KEYFRAME`):**
- bit 0 (`0x0001`): `vida:uvarint`, `vida_max:uvarint`
- bit 1 (`0x0002`): `ouro:uvarint`
- bit 2 (`0x0004`): `xp_delta` — `count:uvarint` + `[pericia_idx:u8, val:uvarint]`
- bit 3 (`0x0008`): `inv_delta` — `count:uvarint` + `[item_idx:u16_le, qtd:uvarint]` (`0` remove da mochila)
- bit 4 (`0x0010`): `desgaste_delta` — `count:uvarint` + `[item_idx:u16_le, val100:u16_le]` (`0xFFFF` remove; `val = val100 / 100.0`)
- bit 5 (`0x0020`): `chao` — `count:uvarint` + `[i:wire_id, x:u8, y:u8, item_idx:u16_le, n:uvarint, resta:uvarint]`
- bit 6 (`0x0040`): `alvo:wire_id` (`0 = null`)
- bit 7 (`0x0080`): `progresso` — `ativo:u8` + se `ativo != 0`: `[resta:uvarint, dur:uvarint]`
- bit 8 (`0x0100`): `flags:u8` (`bit0=caido`, `bit1=veneno`, `bit2=fuga`, `bit3=assumido`, `bit4=agente`, `bit5=agenteVivo`, `bit6=guarda`)
- bit 15 (`0x8000`): `has_ext` (`[ext_len:uvarint][tlv_bytes]`, pulado se desconhecido)

**`eu_cold` (`OP_JSON_COLD`, `{"t":"eu_cold", ...}`):**
- No primeiro ingresso (`entrar`), envia o retrato completo (`euColdInicialBytes`).
- Nos ticks seguintes, envia **apenas os subcampos frios sujos** (`euColdParcialBytes`): `contratos`/`renova`, `quadros`, `cofre`, `grimorio`, `instintos`, `plano`/`pensamento`, `dicas`, `primeiros`, `aparencia`, `equipado`/`ataque`/`defesa`, `folego`, além de `venda` e `conserto` deduplicados contra o último valor enviado (`ultimoVenda`/`ultimoConserto`) para evitar frames redundantes.

### 5.3 Hidratação Estática (`/dados.<ver>.json`, `/mapa.<ver>.bin` e `/mapa-blocos.<ver>.bin`) e Batching de `chats`

- **Ativos imutáveis do mundo:** `OP_HELLO_S` informa `versao`, `mundoHash`, `dadosUrl` (`/dados.<ver>.json`), `mapaUrl` (`/mapa.<ver>.bin`) e `mapaBlocosUrl` (`/mapa-blocos.<ver>.bin`). São pré-gerados no boot e servidos com `Cache-Control: public, max-age=31536000, immutable` e `ETag` SHA-256.
- **Mapa 4-bit:** cada byte de `/mapa.<ver>.bin` empacota dois tiles (`0..14`, cobrindo até `Fenda=14`): `byte[k] = (chao[2k] & 0x0F) | ((chao[2k+1] & 0x0F) << 4)`. O cliente desempacota em `Uint8Array(lado * lado)` clampando tiles `> 14` para `0` (`CHAO_MAX_TILE = 14`).
- **Blocos sob demanda (`/mapa-blocos.<ver>.bin`):** `web/blocos_mapa.js` solicita blocos de `16 × 16` casas (`TamanhoBlocoMapa = 16`, lotes de até `24` blocos) com cache LRU (`LIMITE_LRU_BLOCOS = 48`). Cada pacote começa com `[versao:u8=1][tamBloco:u8][count:u16_le]`, seguido por `[bx:u8][by:u8][z:u8][flags:u8]` + tiles empacotados em 4 bits.
- **Cache em 3 camadas no cliente:** (1) memória da aba (`mundoMemoria`), (2) `localStorage` chaveado por `vale_mundo_<mundoHash>` (validando `versao`, `eventosAtivo`, `covilAtivo`, `folegoAtivo` e `conquistas`), (3) `fetch` paralelo de `/dados.<ver>.json` + `/mapa.<ver>.bin`.
- **Grupo:** o retrato completo (`{"t":"grupo"}`, em `OP_JSON_COLD`) só vai a quem teve membros, liderança ou convites mudados, conferidos a cada `grupoCada = 8` quadros por `chaveGrupo`. Vida, posição e presença dos membros vão em `SEC_GRUPO_VITALS`, só para quem é do grupo.
- **Guia e sessão:** `{"t":"jornada"}` e `{"t":"sessao"}` são JSON frio, enviados só quando mudam e nunca a uma aba oculta (`jornada` recalculada no máximo a cada 40 quadros; `sessao` enviada no máximo a cada 60). `{"t":"previa"}` e `{"t":"licoes"}` só respondem a um pedido do cliente.
- **Batching de `chats`:** em `vale-v2`, mensagens de chat (globais ou de grupo) entram em `c.pendChats` (teto `64`) e são enviadas coalescidas num único `OP_JSON_COLD` `{"t":"chats","lista":[...]}` por ciclo de flush (`web/rede.js` expande cada item para `{t: 'chat', ...}` na UI). Zero frames individuais `{"t":"chat"}` em `vale-v2`. O chat global também possui balde suave de `3` mensagens em rajada com recarga de `1 msg/s` (chat de grupo sem limite).

---

## 6. Otimizações de Multidão, Viewport e Salas

1. **Viewport AOI dinâmico (`OP_VIEWPORT`):**
   - `web/jogo.js` calcula `rx = clamp(ceil(w / (32 * z)) + 4, 11, 22)` e `ry = clamp(ceil(h / (32 * z)) + 4, 11, 17)` (meia tela + `4` casas de folga).
   - Enviado no `OP_HELLO_C` e atualizado via `OP_VIEWPORT` com debounce de `250 ms`.
   - O servidor consulta apenas as células da grade espacial (`QuadroSnap.VizinhosNoBuffer`) dentro de `(rx, ry)` e recorta FX em `(rx + 2, ry + 2)`.
2. **Cache de sessão `playerMeta`:**
   - Nome, `aparencia[10]`, arma, armadura, patente, nível de combate e `vidaMax` são enviados via `SEC_PLAYER_META` somente quando o jogador entra em cena pela primeira vez ou quando `look_ver` muda (`seenLook` no servidor, poda acima de 1000 entradas fora de vista; `playerMeta` no cliente limitado a 4096 entradas).
   - `SEC_SPAWNS` de jogador e `SEC_DELTAS` carregam apenas estado dinâmico + `look_ver`.
3. **Cadência adaptativa (10 → 5 → 1 Hz) + Flush urgente imediato:**
   - Simulação interna fixa em **20 Hz** (`TICK = 50 ms`).
   - Envio por conexão:
     - **10 Hz** (`flushCada = 2` ticks) quando `online <= 250` e aba visível;
     - **5 Hz** (`flushCada = 4` ticks, casando 1:1 com `PASSO = 200 ms`) quando `online > 250` e aba visível;
     - **1 Hz** (`flushCada = 20` ticks) quando a aba está oculta (`OP_VISIBILITY hidden=1`).
   - Entre ticks sem flush, FX, `euHotMask` e `pendChats` são acumulados em `conexao` (zero perda de eventos transitórios).
   - **Flush imediato (`FlagUrgent = 1`):** dispara no próprio tick de 50 ms em keyframes, `pendChats >= 64`, ou FX urgentes enquanto a aba estiver visível (`aviso`, `abrigo`, `brasa`, `pedra_batch`, `pedra`, `pose`, e `dano`/`veneno`/`queda` no próprio personagem).
4. **Orçamento de FX em multidões:**
   - Quando há mais de `limiteMultidao = 20` entidades no viewport (`len(sc.perto) > 20`), FX cosméticos de estranhos (`dano`, `cura`, `item` que não envolvem o próprio jogador, seu grupo nem chefes/eventos) são limitados a **`capFxEstranhos = 8`** por flush.
   - `pendFX` tem capacidade máxima de `256` por conexão, substituindo itens não prioritários se encher em aba oculta.
5. **Isolamento das salas de masmorra:**
   - Entidades e FX carregam `SalaID`: `0` (`SalaMundo`) é o vale, e cada sala aberta recebe um número próprio a partir de `1`. As salas dividem as mesmas casas do mapa; só o `SalaID` separa uma da outra.
   - Entrar ou sair altera `curSala != c.salaVista` e dispara um `OP_KEYFRAME` atômico com o novo `room_id`, limpando imediatamente as entidades da sala anterior.
   - A vista fria do Covil (`covilV2`) sai quando `Masmorra.Chave(p)` muda: para quem está na sala, para quem caiu e ainda acompanha o time e para quem está diante da entrada.
   - Os companheiros (bots) usam IDs `j` do fim da faixa (`j536870910` para baixo), longe das contas reais.

---

## 7. Resiliência no Frontend (`web/rede.js`) e Depuração

### 7.1 Máquina de Estados

```mermaid
stateDiagram-v2
    [*] --> HANDSHAKE : WS open (subprotocolo vale-v2)
    [*] --> FALLBACK_V1 : forceV1 ou sem DecompressionStream
    HANDSHAKE --> SYNCING : OP_HELLO_S valido + mundo hidratado
    HANDSHAKE --> FALLBACK_V1 : versao/schemaHash incompativel ou HTTP 404/501
    SYNCING --> SYNCED : OP_KEYFRAME recebido (seq = 0)
    SYNCED --> SYNCING : seq_gap / unknown_ent / decode_err / tab_resume (envia OP_RESYNC)
    SYNCING --> FALLBACK_V1 : >3 OP_RESYNC em 10 s (auto-downgrade)
    SYNCED --> FALLBACK_V1 : servidor respondeu texto (vale-v1)
```

### 7.2 Mecanismos de Proteção

- **`OP_RESYNC`:** disparado em gap de `seq` (`1`), delta para entidade desconhecida (`2`), erro de decodificação (`3`) ou retorno de aba (`4`). Rate-limit mínimo de `1 s`, retry automático a cada `2 s` enquanto em `SYNCING`.
- **Auto-downgrade para `vale-v1`:** mais de `3` resyncs numa janela deslizante de `10 s` aciona `downgradeParaV1` e reconecta em `vale-v1` sem quebrar a sessão do usuário.
- **Hot-path sem `Promise`:** frames sem compressão (`comp = 0`, `ArrayBuffer`) são decodificados sincronamente (`decodificarFrameSync`) quando `filaAsync === null`. Frames comprimidos (`comp = 1`) passam por uma fila encadeada para preservar estritamente a ordem de entrega enquanto `DecompressionStream('deflate-raw')` executa.
- **Watchdog e reconexão:** fecha e reconecta (`4000`) após `45 s` sem recepção com a aba visível; trata eventos `online`/`offline` e recarrega a página se `hello.versao` mudar entre reconexões.
- **Garantia de Plain Objects:** `clonarEntidadePublica`, `aplicarEuHot` e `aplicarEuCold` entregam apenas objetos `{}` e arrays `[]` para preservar o dirty-check `JSON.stringify` de `web/paineis.js`.

### 7.3 Inspetor DevTools (`window.__VALE_PROTO__`)

Disponível em runtime no console do navegador (ative log em anel de 256 frames via `?proto_debug=1` ou `window.__VALE_PROTO__.enable()`):

| Método | O que faz |
|---|---|
| `window.__VALE_PROTO__.enable()` / `.disable()` | Liga/desliga a captura de até 256 frames (com hex preview) |
| `window.__VALE_PROTO__.stats()` | Modo (`vale-v2`/`vale-v1`), estado, `epoch`, `seq`, `roomId`, bytes RX/TX, `bps`, `resyncs`, `errors`, `entCount`, `playerMetaCount`, `rx`/`ry`, `mundoHash` |
| `window.__VALE_PROTO__.frames()` | Retorna o histórico do ring buffer (direção, opcode, tamanho, `comp`, resumo) |
| `window.__VALE_PROTO__.dumpState()` | Snapshot completo de `entities`, `playerMeta`, `euBase`, `grupoBase` e `progressoBase` |
| `window.__VALE_PROTO__.forceJsonFallback(true/false)` | Alterna imediatamente entre `vale-v1` e `vale-v2` reconectando |
| `window.__VALE_PROTO__.resync()` | Força um `OP_RESYNC` manual (`tab_resume`) para testar recuperação |

---

## 8. Regras de Evolução Segura do Schema

1. **Adicionar item, recurso, perícia ou criatura (comum, evento, covil ou desafio):**
   - Basta registrar em `internal/jogo/conteudo.go` (ou `CRIATURAS_EVENTO`/`CRIATURAS_COVIL`/`CRIATURAS_DESAFIO`) e expor em `/dados.<ver>.json`.
   - `Catalogo` reordena automaticamente, `MundoHash` e `versao` mudam e invalidam o cache no cliente — **não exige mudar o codec binário**.
   - Lembre de manter a propriedade não-enumerável em `normalizarMundo()` (`web/rede.js`) se criar uma nova categoria especial de criaturas.
2. **Adicionar dado frio de UI (painel, configuração, status pouco frequente):**
   - Adicione campo JSON em `OP_JSON_COLD` (ex.: `eu_cold`, `grupo`, `covil`) — evolução puramente aditiva e retrocompatível.
3. **Adicionar campo em `SEC_DELTAS` ou `SEC_EU_HOT` sem quebrar clientes antigos:**
   - Use o bit de extensão reservado (`DeltaHasExt = 0x80` ou `EuHasExt = 0x8000`) com formato `[ext_len:uvarint][tlv_bytes]`, ou crie uma nova seção (`sec_id >= 0x0A`) cujo envelope `[sec_id:u8][byte_len:uvarint]` é pulado automaticamente por decodificadores antigos.
4. **Mudança incompatível no formato binário:**
   - Incremente `schema_id` em `protocol/vep-v2.json`, `internal/protocolo/protocolo.go` e `web/protocolo.js` (o `SchemaHash` FNV-1a mudará automaticamente e protegerá clientes antigos via fallback `vale-v1`).
   - Atualize `protocol/vectors.json` e garanta aprovação nos testes de Go e `node protocol/test_parity.mjs` no CI.
