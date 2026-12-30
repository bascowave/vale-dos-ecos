# Backup off-site criptografado do PostgreSQL no Cloudflare R2

Este guia configura cópias externas automáticas e **criptografadas** do PostgreSQL de produção no **Cloudflare R2** (via **Dokploy** ou pelo script [`deploy/backup-pg.sh`](../deploy/backup-pg.sh)), mantendo o custo dentro da faixa gratuita de `10 GB-mês`, protegendo backups recentes contra exclusão acidental (**Bucket Lock**) e cumprindo a retenção máxima de **`30 dias`** declarada na Política de Privacidade (`/privacy`).

## 1. Arquitetura em 2 camadas (ambas criptografadas)

1. **Camada local (VPS / Docker):** dump verificado (`pg_dump -Fc` + `pg_restore --list`) cifrado imediatamente com chave pública assimétrica **`age`** (`vale-*.dump.age`, `umask 077`, diretórios `0700`; nenhum `.dump` novo fica em texto claro; os antigos, de antes da cifra, continuam no disco até a rotação e podem ser apagados à mão). Em produção no Dokploy, **não** mantenha sidecar local gravando `.dump` em claro — cifre com `age` ou remova o sidecar após validar o envio criptografado ao R2.
2. **Camada off-site (Cloudflare R2):** cópia a cada 12 horas enviada para um bucket privado fora do servidor, **criptografada ponta-a-ponta** antes do upload (`rclone crypt` no Dokploy ou `age` no `deploy/backup-pg.sh`), com retenção máxima de `30 dias` e trava temporária contra exclusão/sobrescrita (**Bucket Lock**).

## 2. Configuração do bucket R2 (Free Tier 10 GB-mês)

No painel da Cloudflare (**R2 Object Storage → Create bucket**):

- **Classe de armazenamento padrão:** `Standard` (obrigatória — o Free Tier mensal de `10 GB-mês`, `1 milhão` de operações Class A, `10 milhões` Class B e egress gratuito **não** se aplica a `InfrequentAccess`).
- **Acesso público:** manter **desativado** (`r2.dev` e Custom Domains desligados).
- **CORS / Basin Catalog:** não habilitar para backups.

## 3. Imutabilidade (Bucket Lock), ciclo de vida e teto de 10 GB

A Cloudflare **não** oferece trava dura de gasto (*Spend Limit*) para R2 (atualmente esse bloqueio existe apenas para Workers e Durable Objects). Para manter o bucket dentro dos `10 GB-mês` e dentro do prazo de `30 dias` da Política de Privacidade, combine quatro camadas compatíveis entre si:

1. **Regras de bloqueio do bucket (Bucket Lock):** retenção de **`14 dias`** (prefixo vazio). Impede sobrescrita ou exclusão — inclusive via API ou credencial vazada (`HTTP 409 ObjectLockedByBucketPolicy`). **Não** use bloqueio indefinido nem maior que `30 dias`.
2. **Retenção no Dokploy (`Keep latest`):** **`60`** (`30 dias × 2 backups/dia` em `0 */12 * * *`). Com folga acima dos `28` backups travados pelo Bucket Lock de `14 dias`, a limpeza roda sem conflito.
3. **Regras de ciclo de vida (Object Lifecycle Rules):**
   - Abortar uploads multipart incompletos após **`1 dia`** (ou manter a regra padrão de `7 dias`).
   - Excluir objetos após **`30 dias`** (prefixo vazio) — garante expiração dentro do limite informado em `/privacy` e protege contra estouro do Free Tier.
4. **Alerta de cobrança (Budget Alert):** em **Manage Account → Billing → Billable Usage → Budget alerts**, criar alerta por e-mail (por exemplo, `$1` ou `$5`). É apenas informativo; não pausa o R2.

## 4. Token R2 com privilégio mínimo

Em **R2 → Overview → Manage R2 API Tokens → Create Account API token**:

- **Permissão:** `Object Read & Write`.
- **Escopo:** aplicar **somente ao bucket `<BUCKET>`**.
- Guardar `<ACCESS_KEY_ID>` e `<SECRET_ACCESS_KEY>` em local seguro (o segredo só aparece uma vez).
- Endpoint S3 da conta: `https://<ACCOUNT_ID>.r2.cloudflarestorage.com` (**sem** `/<BUCKET>` no final).

*(Se criar o token via API da Cloudflare em vez do painel, `Access Key ID` é o `id` do token e `Secret Access Key` é o hash `SHA-256` em hexadecimal minúsculo do campo `value` — nunca o `value` cru.)*

## 5. Configuração no Dokploy (com criptografia obrigatória)

### 5.1 Destination (S3 + `rclone crypt`)

Em **Settings → Destinations → Add Destination**:

- **Name:** `Cloudflare R2 - Vale dos Ecos`
- **Provider:** `Cloudflare`
- **Bucket:** `<BUCKET>`
- **Region:** `auto`
- **Endpoint:** `https://<ACCOUNT_ID>.r2.cloudflarestorage.com` *(sem `/<BUCKET>` no final)*
- **Access Key ID:** `<ACCESS_KEY_ID>`
- **Secret Access Key:** `<SECRET_ACCESS_KEY>`
- **Encryption:** **LIGADO** *(obrigatório — use frase-senha forte com `>= 32` caracteres)*

> **Atenção:** a opção **Encryption** no Dokploy é **imutável na criação** da Destination (não pode ser ativada depois). Se já existir uma Destination sem criptografia, apague e recrie antes de agendar os backups. Guarde a chave de criptografia em um cofre externo **fora da VPS** e **separada de `MFA_ENCRYPTION_KEYS`** — perdê-la impede restaurar qualquer cópia do R2.

Salve e valide com o botão de teste de conexão.

### 5.2 Backup agendado do PostgreSQL (Compose, 12 em 12h)

No serviço Compose do backend → aba **Backups → Add Backup**:

- **Destination:** `Cloudflare R2 - Vale dos Ecos` *(com Encryption ativa)*
- **Database Type:** `PostgreSQL`
- **Service:** `postgres`
- **Database:** `<POSTGRES_DB>`
- **Database User:** `<POSTGRES_USER>`
- **Schedule:** `0 */12 * * *` *(2×/dia, a cada 12 horas)*
- **Prefix:** `postgres/<POSTGRES_DB>`
- **File name:** vazio *(timestamp único; evita conflito com Bucket Lock)*
- **Keep latest:** `60` *(30 dias × 2/dia)*
- **Enabled:** ligado

Execute um backup manual após salvar e confirme que o arquivo **cifrado** apareceu no bucket `<BUCKET>` com tamanho maior que zero (arquivos gerados com `rclone crypt` no Dokploy não são legíveis como SQL/gzip sem a chave).

## 6. Criptografia assimétrica com `deploy/backup-pg.sh` (`age`)

O script [`deploy/backup-pg.sh`](../deploy/backup-pg.sh) exige criptografia **`age`** por padrão (fail-closed):

> [!WARNING]
> **Se você já usa o script:** ao atualizar sem configurar `BACKUP_AGE_RECIPIENT`, ele para com erro e você fica **SEM backup novo** até configurar a chave. Se o processo for morto à força (queda, `kill -9`), uma sobra temporária **em claro** pode ficar em `daily/` e só some na execução seguinte (depois de 60 minutos parada).

1. **Na sua máquina (nunca no servidor):** gere o par de chaves e guarde `vale-backup.age.key` apenas no cofre offline:
   ```sh
   age-keygen -o vale-backup.age.key
   ```
2. **No servidor / cron:** informe **apenas a chave pública** (`age1...`) em `BACKUP_AGE_RECIPIENT`:
   ```sh
   BACKUP_AGE_RECIPIENT="age1..." \
   R2_BUCKET="<BUCKET>" \
   R2_ENDPOINT="https://<ACCOUNT_ID>.r2.cloudflarestorage.com" \
   R2_PREFIX="postgres/<POSTGRES_DB>" \
   R2_REGION="auto" \
   R2_ACCESS_KEY_ID="<ACCESS_KEY_ID>" \
   R2_SECRET_ACCESS_KEY="<SECRET_ACCESS_KEY>" \
   ./deploy/backup-pg.sh
   ```

Garantias do script:
- `umask 077`, diretórios `0700` e arquivos temporários via `mktemp` (sem janela TOCTOU legível por outros usuários).
- Com `DATABASE_URL`, o `pg_dump` recebe a URL sem a senha em `--dbname` e a senha em `PGPASSWORD`, nunca em `argv`/`ps`. Senha nos parâmetros (`?password=`) é recusada.
- Valida `pg_restore --list`, cifra em `.dump.age` e apaga o temporário em claro logo após cifrar ou ao sair com erro (se o processo for morto à força, a sobra só é apagada numa execução seguinte, após 60 minutos).
- Recusa execução com `R2_BUCKET` sem `BACKUP_AGE_RECIPIENT` (`BACKUP_SEM_CIFRA=1` só é aceito em uso local/dev sem R2).
- Não apaga objetos remotos (a poda no R2 fica nas Lifecycle Rules de `30 dias`).

## 7. Segurança das chaves de MFA e de backup

**Nunca** armazene `MFA_ENCRYPTION_KEYS`, `MFA_ENCRYPTION_ACTIVE`, a chave do Dokploy Encryption ou a chave privada `age` no mesmo bucket dos dumps do banco. Conforme [docs/IMPLANTACAO-LOGIN.md](IMPLANTACAO-LOGIN.md), mantenha cada segredo em cofre externo separado para que um eventual vazamento do bucket não abra nem os dumps nem os segredos TOTP.

## 8. Teste de restauração periódica

Cópia nunca testada não conta como backup. Periodicamente, baixe um arquivo do R2 para um ambiente isolado (nunca sobre produção):

- **Backup `age` (`deploy/backup-pg.sh`):**
  ```sh
  age -d -i vale-backup.age.key vale-<DATA>.dump.age > vale-<DATA>.dump
  pg_restore --list vale-<DATA>.dump > /dev/null
  pg_restore --clean --if-exists --no-owner --no-privileges -d "$TEST_DATABASE_URL" vale-<DATA>.dump
  rm -f vale-<DATA>.dump
  ```
- **Backup criptografado do Dokploy (`rclone crypt`):**
  Restaure usando a Destination recriada com a mesma `Encryption Key` (ou `rclone crypt` apontando para o mesmo bucket/prefixo) e valide o SQL/dump em um banco isolado:
  ```sh
  gzip -dc backup.sql.gz | psql "$TEST_DATABASE_URL" -v ON_ERROR_STOP=1
  ```

Confira a contagem de registros principais (ex.: `SELECT COUNT(*) FROM personagens;`) e apague o dump decifrado temporário logo após a verificação.
