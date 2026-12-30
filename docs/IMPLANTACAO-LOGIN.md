# Implantação: login

O que muda para quem joga: a tela de entrada. Ninguém precisa trocar a senha nem entrar de novo. Chaves `eco_` e aplicativos conectados continuam valendo.

**Banco:** ganha a coluna `contas.argon`, as colunas `sessoes.mfa_em`, `sessoes.id_publico`, `sessoes.rotulo`, `sessoes.criado`, `sessoes.ultimo_uso`, `mfa_dispositivos.id_publico`, `mfa_dispositivos.rotulo`, as tabelas de segundo fator (`mfa_totp`, `mfa_codigos` e `mfa_dispositivos`), as colunas de acesso social e e-mail (`contas.tem_senha`, `contas.email`, `contas.email_verificado_em`), as tabelas `identidades_sociais` e `tokens_recuperacao`, e a trilha de segurança (`eventos_seguranca`). Nada é apagado enquanto `SENHA_SCRYPT` não for `apagar`.

## 1. Antes

- [ ] Backup, como em [IMPLANTACAO-INTEGRIDADE.md](IMPLANTACAO-INTEGRIDADE.md), e cópia levada para fora do servidor.
- [ ] Imagem com o binário Go compilado (Go 1.27 ou mais novo).
- [ ] O site abre em https e o proxy preserva o `Host`. Fora de `localhost`, entrar por http passa a ser recusado.
- [ ] Memória livre: ~46 MiB por hash simultâneo de Argon2id (`ARGON_CONCORRENCIA=1` por padrão; configurável de `1` a `4`, até ~184 MiB). A fila de 40 requisições responde `503 Retry-After: 5` em picos extremos.
- [ ] `PROXY=1` se houver proxy, para o limite de tentativas contar o IP certo.

## 2. Cópia cifrada

**Em produção com PostgreSQL (`DATABASE_URL`):** gere e valide o dump com `BACKUP_AGE_RECIPIENT="age1..." ./deploy/backup-pg.sh` (`pg_dump -Fc` + `pg_restore --list`), que já entrega o arquivo cifrado (`.dump.age`) pronto para armazenamento externo. Sem a chave pública `age`, o script para com erro e não gera backup.

**Em bancos SQLite (`BANCO`):** na sua máquina, com a cópia `.db` já baixada:

```sh
go run ./cmd/copia-cifrada chave      # guarde num cofre de senhas, fora do servidor
# defina BACKUP_ENCRYPTION_KEYS="v1:<chave>" e BACKUP_ENCRYPTION_ACTIVE="v1"
go run ./cmd/copia-cifrada fechar copia.db pasta
go run ./cmd/copia-cifrada abrir pasta/vale-<data>.cofre conferencia.db
```

- [ ] `abrir` (SQLite) ou `pg_restore --list` / restauração de teste (PostgreSQL) validou a integridade e o número de contas esperado. Cópia que nunca foi verificada não conta como backup.
- [ ] Apague `copia.db` e `conferencia.db` depois.

**Trocar a chave:** acrescente `v2:<nova>` a `BACKUP_ENCRYPTION_KEYS`, mude `ACTIVE` para `v2` e mantenha a `v1` enquanto existir cópia feita com ela. **Chave vazada:** faça uma cópia nova com chave nova e destrua as antigas; quem tiver a chave e uma cópia velha consegue abri-la.

## 3. Conferir

- [ ] Entrar com uma conta de teste criada antes da atualização. O cookie `__Host-vale` aparece com `Secure` e `HttpOnly`.
- [ ] Recarregar mantém dentro; sair numa aba tira das outras.
- [ ] Uma chave `eco_` antiga e um aplicativo já conectado respondem.
- [ ] Com `MFA_ENCRYPTION_KEYS`/`MFA_ENCRYPTION_ACTIVE` definidos: ativar a verificação em duas etapas em Perfil → Conta → Segurança da conta, baixar os 8 códigos de recuperação, entrar novamente marcando "Confiar neste navegador por 30 dias" (`__Host-vale-confianca` com `Secure` e `HttpOnly`) e confirmar que ações sensíveis (troca de senha, consentimento OAuth, chave Eco e exclusão de conta) continuam pedindo o código de 6 dígitos quando passam 5 minutos.
- [ ] Em Perfil → Conta → Gerenciar segurança: validar a aba **Aparelhos** (listagem de sessões ativas com "Este aparelho" no topo, desconexão individual derrubando a aba WebSocket na hora, "Sair de todos os outros" preservando chave Eco/apps OAuth e remoção individual de navegadores confiáveis) e a aba **Atividade** (registro dos eventos críticos em ordem decrescente).
- [ ] TLS da borda: `openssl s_client -connect <site>:443 -tls1_3 -groups X25519MLKEM768 </dev/null` (OpenSSL 3.5 ou mais novo) conclui e mostra esse grupo. Confira também o trecho entre a borda e o servidor. Sem os dois, não diga que o transporte é pós-quântico.

## 4. Voltar atrás

**Regra para senhas (`SENHA_SCRYPT=manter`):** todas as senhas continuam valendo na versão anterior, inclusive de contas novas. Quem entrou pelo navegador usando o formato de cookie novo terá de entrar de novo se a versão anterior não ler esse cookie.

**Atenção crítica com MFA (risco de bypass silencioso no downgrade):** uma versão anterior do servidor **não conhece** `mfa_totp`, `mfa_codigos`, `mfa_dispositivos` nem `sessoes.mfa_em` — e como as consultas de `sessoes` da versão anterior listam colunas explicitamente, ela **sobe normalmente sem erro de esquema e passa a ignorar o segundo fator** de quem ativou MFA, permitindo login e ações sensíveis apenas com senha.

Antes de decidir voltar o binário para uma versão sem MFA, consulte quantas contas já têm segundo fator ativo:

```sql
-- PostgreSQL
SELECT COUNT(*) FROM mfa_totp WHERE ativo = TRUE;

-- SQLite
SELECT COUNT(*) FROM mfa_totp WHERE ativo = 1;
```

- **Se o resultado for `0` (nenhuma conta com MFA ativo):** o rollback de binário no mesmo banco é seguro; a versão anterior ignora as tabelas `mfa_*` vazias e a coluna `sessoes.mfa_em`. Por isso, na primeira subida em produção, recomenda-se implantar primeiro com `MFA_ENCRYPTION_KEYS` / `MFA_ENCRYPTION_ACTIVE` vazios, validar a estabilidade e só então habilitar as chaves de MFA.
- **Se o resultado for maior que `0` (já há contas com MFA ativo):**
  1. **Prefira corrigir para frente (hotfix / roll-forward)** em vez de subir um binário que ignora MFA.
  2. **Se o rollback de emergência para uma versão sem MFA for inevitável:**
     - Pare o servidor (ou coloque o acesso em modo de manutenção) antes da troca e faça backup completo do banco (`BACKUP_AGE_RECIPIENT="age1..." ./deploy/backup-pg.sh` ou `copia-cifrada`).
     - **Não apague** as tabelas `mfa_totp`, `mfa_codigos` e `mfa_dispositivos` nem descarte `MFA_ENCRYPTION_KEYS` / `MFA_ENCRYPTION_ACTIVE` do cofre externo, para que o MFA volte a valer integralmente ao retornar à versão corrigida.
     - Liste as contas afetadas antes da troca e avise explicitamente que o segundo fator ficará temporariamente suspenso durante a janela de rollback (ou mantenha o jogo em manutenção até subir o hotfix com MFA):
       ```sql
       -- PostgreSQL (no SQLite troque TRUE por 1)
       SELECT c.id, c.nome, m.ativado_em
       FROM mfa_totp m JOIN contas c ON c.id = m.conta
       WHERE m.ativo = TRUE;
       ```
     - Ao retornar para a versão com MFA (com as mesmas `MFA_ENCRYPTION_KEYS` e `MFA_ENCRYPTION_ACTIVE`), invalide todas as sessões abertas sem segundo fator para contas com MFA antes de reabrir o tráfego, forçando nova entrada com autenticador:
       ```sql
       -- PostgreSQL (no SQLite troque TRUE por 1)
       DELETE FROM sessoes
       WHERE mfa_em IS NULL
         AND conta IN (SELECT conta FROM mfa_totp WHERE ativo = TRUE);
       ```
  3. **Nunca use `importar-postgres` de uma versão anterior** para migrar um banco com MFA, pois ela não copia `sessoes.mfa_em` nem as tabelas `mfa_*`.
  4. **Não restaure backup antigo** apenas para voltar versão (isso apaga progresso dos jogadores); siga a restauração em [IMPLANTACAO-INTEGRIDADE.md](IMPLANTACAO-INTEGRIDADE.md) apenas em caso de banco corrompido.

## 5. Encerrar a volta

Depois de alguns dias sem problema, suba com `SENHA_SCRYPT=apagar` e mantenha assim. Isso retira os hashes scrypt de quem já migrou e não tem desfazer. Backups anteriores ainda os contêm: descarte-os quando não servirem mais. O log ao ligar diz quantas contas faltam migrar.

## 6. Cofre de MFA (chaves mestras, backup separado e rotação)

Os segredos TOTP (`mfa_totp.segredo`) precisam ser lidos em claro na validação do código de 6 dígitos, por isso ficam cifrados com o mesmo `jogo.Cofre` (AES-256-GCM + HKDF-SHA256) usado nas cópias do banco, amarrados ao identificador da conta via AAD (`totp:conta:<id>`).

### 6.1 Gerar e configurar a chave mestra

Gere uma chave aleatória de 32 bytes em base64url fora do Git:

```sh
go run ./cmd/copia-cifrada chave
```

Defina em `deploy/.env` (ou no gerenciador de segredos da hospedagem):

```sh
MFA_ENCRYPTION_KEYS="v1:<chave-gerada>"
MFA_ENCRYPTION_ACTIVE="v1"
```

- [ ] **Backup separado do banco (obrigatório):** salve `MFA_ENCRYPTION_KEYS` e `MFA_ENCRYPTION_ACTIVE` num cofre de segredos **fora do servidor e separado do dump do PostgreSQL** (`./deploy/backup-pg.sh`) ou do `.cofre` do SQLite. Nunca coloque as chaves no mesmo bucket/arquivo do dump: o dump sozinho não abre os segredos TOTP, e perder a chave sem backup impede todos os jogadores com MFA de validar o autenticador.
- [ ] **Proteção contra partida incompleta:** se o banco já tiver contas com MFA ativo e `MFA_ENCRYPTION_KEYS`/`MFA_ENCRYPTION_ACTIVE` estiverem ausentes ou incompatíveis, o servidor recusa iniciar na subida para evitar abrir sem conseguir validar o segundo fator. Cadastros pendentes não concluídos vencem em 30 minutos e, se ficarem irrecuperáveis após uma troca de chave, são descartados automaticamente na partida sem bloquear a inicialização. Para voltar versão com contas MFA ativas, siga a seção **4. Voltar atrás**.

### 6.2 Rotação planejada de chaves (sem derrubar contas com MFA)

1. Gere uma nova chave (`v2`) com `go run ./cmd/copia-cifrada chave` e guarde-a imediatamente no cofre de segredos externo.
2. Atualize `deploy/.env` mantendo a chave antiga junto da nova e apontando `ACTIVE` para a nova:
   ```sh
   MFA_ENCRYPTION_KEYS="v1:<chave-v1>,v2:<chave-v2>"
   MFA_ENCRYPTION_ACTIVE="v2"
   ```
3. Reinicie o servidor (`docker compose -f deploy/docker-compose.vps.yml --env-file deploy/.env up -d`). Na partida, o servidor valida cada envelope existente com o AAD da conta, recifra automaticamente os registros antigos para `v2` e imprime `Segredos MFA recifrados para a chave v2: <N>`.
4. Confirme que não restou nenhum segredo na chave anterior:
   ```sql
   SELECT COUNT(*) FROM mfa_totp WHERE segredo NOT LIKE 'v1.v2.%';
   ```
5. Com o resultado igual a `0`, remova `v1` de `MFA_ENCRYPTION_KEYS` (deixando apenas `v2:<chave-v2>`), reinicie novamente e confirme no log que a subida ocorreu sem erros.
6. Mantenha `v1` arquivada no cofre externo apenas enquanto ainda existir algum backup antigo do banco que contenha segredos cifrados com `v1`.

### 6.3 Resposta a vazamento da chave mestra

- **Somente a chave vazou (sem acesso ao banco):** execute imediatamente a rotação da seção 6.2 para uma nova chave (`v2`) e descarte a `v1` da configuração ativa.
- **Chave e banco (ou dump) expostos juntos:** rotacione imediatamente para `v2`, revogue sessões e dispositivos confiáveis (`sessoes` e `mfa_dispositivos`) e oriente as contas afetadas a recadastrar o aplicativo autenticador (gerando novo segredo TOTP e novos códigos de recuperação).

## 7. Login social (Google e Apple) e e-mail opcional de recuperação

Os recursos abaixo são **opcionais** e ficam desligados automaticamente quando as variáveis de ambiente não estão preenchidas. Todos exigem `URL_PUBLICA` configurada.

### 7.1 Google OIDC

No Google Cloud Console (Google Auth Platform › Branding e Clients › OAuth 2.0 Client IDs, tipo *Web application*):

- **Application home page:** `<URL_PUBLICA>` (ex.: `https://valedosecos.com`)
- **Application privacy policy link:** `<URL_PUBLICA>/privacy`
- **Application terms of service link:** `<URL_PUBLICA>/terms`
- **Authorized JavaScript origins:** `<URL_PUBLICA>` (ex.: `https://valedosecos.com`)
- **Authorized redirect URIs:** `<URL_PUBLICA>/auth/google/callback`

Defina em `deploy/.env`:

```sh
GOOGLE_CLIENT_ID="<seu-client-id>.apps.googleusercontent.com"
GOOGLE_CLIENT_SECRET="<seu-client-secret>"
```

- [ ] A tela de entrada (`/`) e `/autorizar` passam a mostrar **Continuar com Google** / **Entrar com Google**.
- [ ] O cookie temporário `__Host-vale-oidc` (`SameSite=Lax`) é apagado no retorno e a sessão do jogo continua em `__Host-vale` com `SameSite=Strict`.
- [ ] A primeira entrada com Google abre o criador (Visual + Nome, sem exigir senha); contas existentes podem conectar/desconectar o Google em Perfil → Conta.
- [ ] Contas com MFA ativo continuam exigindo o segundo fator (ou navegador confiável de 30 dias) ao entrar com Google, além de step-up de 5 min ao vincular/desvincular o Google ou excluir a conta.

### 7.2 E-mail verificado e recuperação de senha

Configure SPF, DKIM e DMARC no domínio remetente e defina `EMAIL_REMETENTE` junto com **um** dos provedores abaixo em `deploy/.env`:

**Opção A — Resend (API HTTP):**

```sh
EMAIL_REMETENTE="Vale dos Ecos <nao-responder@vale.exemplo.com>"
EMAIL_RESEND_API_KEY="re_..."
```

**Opção B — SMTP com TLS/STARTTLS (AWS SES, Postmark, Brevo etc.):**

```sh
EMAIL_REMETENTE="Vale dos Ecos <nao-responder@vale.exemplo.com>"
EMAIL_SMTP_HOST="email-smtp.us-east-1.amazonaws.com"
EMAIL_SMTP_PORT="587"
EMAIL_SMTP_USER="..."
EMAIL_SMTP_PASS="..."
EMAIL_SMTP_TLS="starttls"   # ou "tls" na porta 465
```

- [ ] Em Perfil → Conta, adicionar ou remover e-mail exige step-up de MFA quando a conta tem verificação em duas etapas ativa, e envia o link `/recuperar#verificar=...` (validade 30 min, uso único).
- [ ] Em `/recuperar`, pedir recuperação sempre responde de forma neutra; o link `/recuperar#redefinir=...` (validade 15 min, uso único) redefine a senha, derruba todas as sessões, WebSockets e navegadores confiáveis (`mfa_dispositivos`) abertos, mantendo o MFA ativo e preservando chaves `eco_` e aplicativos OAuth conectados.

### 7.3 Sign in with Apple

No portal Apple Developer (Certificates, Identifiers & Profiles › Identifiers › Services IDs):

- **Domains and Subdomains:** domínio de `URL_PUBLICA` (ex.: `valedosecos.com`)
- **Return URLs:** `<URL_PUBLICA>/auth/apple/callback` (a Apple envia o callback via `POST` `application/x-www-form-urlencoded`, `response_mode=form_post`)
- Em **Keys**, crie uma chave com **Sign in with Apple** habilitado e baixe o arquivo `.p8` (PKCS#8 P-256).

Defina em `deploy/.env` (todos os 4 obrigatórios para ativar; vazios mantêm o provedor desligado):

```sh
APPLE_CLIENT_ID="com.bascowave.valedosecos.web"
APPLE_TEAM_ID="TEAM123456"
APPLE_KEY_ID="KEY1234567"
APPLE_PRIVATE_KEY="-----BEGIN PRIVATE KEY-----\n...\n-----END PRIVATE KEY-----" # ou base64 do arquivo .p8
```

- [ ] A tela de entrada (`/`), `/autorizar`, `/excluir-conta` e `Perfil → Conta` passam a exibir **Apple** ao lado de Google (quando ambos estiverem ligados) ou sozinho.
- [ ] O cookie temporário `__Host-vale-oidc` usa `SameSite=None; Secure` no fluxo Apple para acompanhar o `POST` cross-site (`form_post`) e é apagado imediatamente no retorno `303 See Other`, enquanto a sessão `__Host-vale` permanece `SameSite=Strict`.
- [ ] Contas criadas via Apple (inclusive com Private Email Relay) seguem o mesmo primeiro acesso, vínculo/desvínculo, MFA/step-up, rótulo de aparelho e trilha de segurança.
