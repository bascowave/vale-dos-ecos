# Implantação: login

O que muda para quem joga: a tela de entrada. Ninguém precisa trocar a senha nem entrar de novo. Chaves `eco_` e aplicativos conectados continuam valendo.

**Banco:** ganha a coluna `contas.argon`, as colunas de acesso social e e-mail (`contas.tem_senha`, `contas.email`, `contas.email_verificado_em`) e as tabelas `identidades_sociais` e `tokens_recuperacao`. Nada é apagado enquanto `SENHA_SCRYPT` não for `apagar`.

## 1. Antes

- [ ] Backup, como em [IMPLANTACAO-INTEGRIDADE.md](IMPLANTACAO-INTEGRIDADE.md), e cópia levada para fora do servidor.
- [ ] Imagem com o binário Go compilado (Go 1.27 ou mais novo).
- [ ] O site abre em https e o proxy preserva o `Host`. Fora de `localhost`, entrar por http passa a ser recusado.
- [ ] Memória livre: ~46 MiB por hash simultâneo de Argon2id (`ARGON_CONCORRENCIA=1` por padrão; configurável de `1` a `4`, até ~184 MiB). A fila de 40 requisições responde `503 Retry-After: 5` em picos extremos.
- [ ] `PROXY=1` se houver proxy, para o limite de tentativas contar o IP certo.

## 2. Cópia cifrada

**Em produção com PostgreSQL (`DATABASE_URL`):** gere e valide o dump com `./deploy/backup-pg.sh` (`pg_dump -Fc` + `pg_restore --list`) e cifre o arquivo `.dump` fora do servidor (ex.: `age` ou `gpg`) antes de enviar para armazenamento externo.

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
- [ ] TLS da borda: `openssl s_client -connect <site>:443 -tls1_3 -groups X25519MLKEM768 </dev/null` (OpenSSL 3.5 ou mais novo) conclui e mostra esse grupo. Confira também o trecho entre a borda e o servidor. Sem os dois, não diga que o transporte é pós-quântico.

## 4. Voltar atrás

Com `SENHA_SCRYPT=manter`, basta subir a versão anterior no mesmo banco: todas as senhas valem, inclusive de contas novas. Quem entrou pelo navegador terá de entrar de novo, porque a versão anterior não lê o cookie.

## 5. Encerrar a volta

Depois de alguns dias sem problema, suba com `SENHA_SCRYPT=apagar` e mantenha assim. Isso retira os hashes scrypt de quem já migrou e não tem desfazer. Backups anteriores ainda os contêm: descarte-os quando não servirem mais. O log ao ligar diz quantas contas faltam migrar.

## 6. Login com Google e e-mail opcional de recuperação

Os dois recursos são **opcionais** e ficam desligados automaticamente quando as variáveis de ambiente não estão preenchidas. Ambos exigem `URL_PUBLICA` configurada.

### 6.1 Google OIDC

No Google Cloud Console (APIs & Services › Credentials › OAuth 2.0 Client IDs, tipo *Web application*):

- **Authorized JavaScript origins:** `<URL_PUBLICA>` (ex.: `https://vale.exemplo.com`)
- **Authorized redirect URIs:** `<URL_PUBLICA>/auth/google/callback`

Defina em `deploy/.env`:

```sh
GOOGLE_CLIENT_ID="<seu-client-id>.apps.googleusercontent.com"
GOOGLE_CLIENT_SECRET="<seu-client-secret>"
```

- [ ] A tela de entrada (`/`) e `/autorizar` passam a mostrar **Continuar com Google** / **Entrar com Google**.
- [ ] O cookie temporário `__Host-vale-oidc` (`SameSite=Lax`) é apagado no retorno e a sessão do jogo continua em `__Host-vale` com `SameSite=Strict`.
- [ ] A primeira entrada com Google abre o criador (Visual + Nome, sem exigir senha); contas existentes podem conectar/desconectar o Google em Perfil → Conta.

### 6.2 E-mail verificado e recuperação de senha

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

- [ ] Em Perfil → Conta, adicionar um e-mail envia o link `/recuperar#verificar=...` (validade 30 min, uso único).
- [ ] Em `/recuperar`, pedir recuperação sempre responde de forma neutra; o link `/recuperar#redefinir=...` (validade 15 min, uso único) redefine a senha, derruba todas as sessões e WebSockets abertos e preserva chaves `eco_` e aplicativos OAuth conectados.
