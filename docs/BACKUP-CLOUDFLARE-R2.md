# Backup off-site do PostgreSQL no Cloudflare R2

Este guia configura cópias externas automáticas do PostgreSQL de produção no **Cloudflare R2** (via **Dokploy** ou pelo script [`deploy/backup-pg.sh`](../deploy/backup-pg.sh)), mantendo o custo dentro da faixa gratuita de `10 GB-mês` e protegendo backups recentes contra exclusão acidental.

## 1. Arquitetura em 2 camadas

1. **Camada local (VPS / Docker):** dump diário verificado (`pg_dump -Fc` + `pg_restore --list`) no volume de backup local (`7 diários + 4 semanais` em `deploy/backup-pg.sh`, ou sidecar local no Compose).
2. **Camada off-site (Cloudflare R2):** cópia diária enviada para um bucket privado fora do servidor, com retenção automática e trava temporária contra exclusão/sobrescrita (**Bucket Lock**).

## 2. Configuração do bucket R2 (Free Tier 10 GB-mês)

No painel da Cloudflare (**R2 Object Storage → Create bucket**):

- **Classe de armazenamento padrão:** `Standard` (obrigatória — o Free Tier mensal de `10 GB-mês`, `1 milhão` de operações Class A, `10 milhões` Class B e egress gratuito **não** se aplica a `InfrequentAccess`).
- **Acesso público:** manter **desativado** (`r2.dev` e Custom Domains desligados).
- **CORS / Basin Catalog:** não habilitar para backups.

## 3. Imutabilidade (Bucket Lock), ciclo de vida e teto de 10 GB

A Cloudflare **não** oferece trava dura de gasto (*Spend Limit*) para R2 (atualmente esse bloqueio existe apenas para Workers e Durable Objects). Para evitar cobrança inesperada e manter o bucket dentro dos `10 GB-mês`, combine quatro camadas compatíveis entre si:

1. **Regras de bloqueio do bucket (Bucket Lock):** retenção de **`14 dias`** (prefixo vazio). Impede sobrescrita ou exclusão — inclusive via API ou credencial vazada (retorna `HTTP 409 ObjectLockedByBucketPolicy`). **Não** use bloqueio indefinido nem maior que a retenção/expiração se quiser poda automática dentro dos `10 GB`.
2. **Retenção no Dokploy (`keepLatestCount`):** **`30`**. Como os backups mais antigos já passaram dos `14 dias` de bloqueio, a limpeza roda sem conflito.
3. **Regras de ciclo de vida (Object Lifecycle Rules):**
   - Abortar uploads multipart incompletos após **`1 dia`** (ou manter a regra padrão de `7 dias`).
   - Excluir objetos após **`35 dias`** (prefixo vazio) — rede de segurança caso o agendador pare de podar.
4. **Alerta de cobrança (Budget Alert):** em **Manage Account → Billing → Billable Usage → Budget alerts**, criar alerta por e-mail (por exemplo, `$1` ou `$5`). É apenas informativo; não pausa o R2.

## 4. Token R2 com privilégio mínimo

Em **R2 → Overview → Manage R2 API Tokens → Create Account API token**:

- **Permissão:** `Object Read & Write`.
- **Escopo:** aplicar **somente ao bucket `<BUCKET>`**.
- Guardar `<ACCESS_KEY_ID>` e `<SECRET_ACCESS_KEY>` em local seguro (o segredo só aparece uma vez).
- Endpoint S3 da conta: `https://<ACCOUNT_ID>.r2.cloudflarestorage.com` (**sem** `/<BUCKET>` no final).

*(Se criar o token via API da Cloudflare em vez do painel, `Access Key ID` é o `id` do token e `Secret Access Key` é o hash `SHA-256` em hexadecimal minúsculo do campo `value` — nunca o `value` cru.)*

## 5. Configuração no Dokploy

### 5.1 Destination (S3)

Em **Settings → Destinations → Add Destination**:

- **Name:** `Cloudflare R2 - Vale dos Ecos`
- **Provider:** `Cloudflare`
- **Bucket:** `<BUCKET>`
- **Region:** `auto`
- **Endpoint:** `https://<ACCOUNT_ID>.r2.cloudflarestorage.com` *(sem `/<BUCKET>` no final)*
- **Access Key ID:** `<ACCESS_KEY_ID>`
- **Secret Access Key:** `<SECRET_ACCESS_KEY>`

Salve e valide com o botão de teste de conexão.

### 5.2 Backup agendado do PostgreSQL (Compose)

No serviço Compose do backend → aba **Backups → Add Backup**:

- **Destination:** `Cloudflare R2 - Vale dos Ecos`
- **Database Type:** `PostgreSQL`
- **Service:** `postgres`
- **Database:** `<POSTGRES_DB>`
- **Database User:** `<POSTGRES_USER>`
- **Schedule:** `15 3 * * *` (03:15 UTC diário)
- **Prefix:** `postgres/<POSTGRES_DB>`
- **Keep Latest:** `30`
- **Enabled:** ligado

Execute um backup manual após salvar e confirme que o arquivo apareceu no bucket `<BUCKET>` com tamanho maior que zero.

## 6. Alternativa / complemento via `deploy/backup-pg.sh`

Quando usar a stack diretamente com `cron` na VPS (sem o agendador do Dokploy), defina as variáveis opcionais de R2. O script usa `rclone` (preferencial) ou `aws` CLI, lê credenciais apenas de variáveis de ambiente, usa nomes únicos com timestamp UTC (compatíveis com Bucket Lock) e **não** apaga objetos remotos (a poda fica nas Lifecycle Rules do R2):

```sh
R2_BUCKET="<BUCKET>" \
R2_ENDPOINT="https://<ACCOUNT_ID>.r2.cloudflarestorage.com" \
R2_PREFIX="postgres/<POSTGRES_DB>" \
R2_REGION="auto" \
R2_ACCESS_KEY_ID="<ACCESS_KEY_ID>" \
R2_SECRET_ACCESS_KEY="<SECRET_ACCESS_KEY>" \
BACKUP_AGE_RECIPIENT="age1..." \
./deploy/backup-pg.sh
```

- Sem `R2_BUCKET`, o script mantém exatamente o comportamento local anterior.
- `BACKUP_AGE_RECIPIENT` (opcional) cifra o `.dump` em `.dump.age` com `age` antes do envio ao R2; o arquivo temporário cifrado é removido ao final.

## 7. Segurança das chaves de MFA

**Nunca** armazene `MFA_ENCRYPTION_KEYS` ou `MFA_ENCRYPTION_ACTIVE` no mesmo bucket dos dumps do banco. Conforme [docs/IMPLANTACAO-LOGIN.md](IMPLANTACAO-LOGIN.md), o dump sozinho não abre os segredos TOTP, e manter as chaves em um cofre separado reduz o impacto de eventual exposição do bucket.

## 8. Teste de restauração periódica

Cópia nunca testada não conta como backup. Periodicamente, baixe um arquivo do R2 para um ambiente isolado (nunca sobre produção):

- **Dump formato custom (`deploy/backup-pg.sh`):**
  ```sh
  # se cifrado com age:
  # age -d -i chave-privada.txt vale-<DATA>.dump.age > vale-<DATA>.dump
  pg_restore --list vale-<DATA>.dump > /dev/null
  pg_restore --clean --if-exists --no-owner --no-privileges -d "$TEST_DATABASE_URL" vale-<DATA>.dump
  ```
- **Backup `.sql.gz` gerado pelo Dokploy:**
  ```sh
  gzip -dc backup.sql.gz | psql "$TEST_DATABASE_URL" -v ON_ERROR_STOP=1
  ```

Confira a contagem de registros principais (ex.: `SELECT COUNT(*) FROM personagens;`) e apague o dump temporário após a verificação.
