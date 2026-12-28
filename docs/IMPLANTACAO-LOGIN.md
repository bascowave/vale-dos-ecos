# Implantação: login

O que muda para quem joga: a tela de entrada. Ninguém precisa trocar a senha nem entrar de novo. Chaves `eco_` e aplicativos conectados continuam valendo.

**Banco:** ganha a coluna `contas.argon`, a coluna `sessoes.mfa_em` e as tabelas de segundo fator (`mfa_totp`, `mfa_codigos` e `mfa_dispositivos`). Nada é apagado enquanto `SENHA_SCRYPT` não for `apagar`.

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
- [ ] Com `MFA_ENCRYPTION_KEYS`/`MFA_ENCRYPTION_ACTIVE` definidos: ativar a verificação em duas etapas em Perfil → Conta → Segurança da conta, baixar os 8 códigos de recuperação, entrar novamente marcando "Confiar neste navegador por 30 dias" (`__Host-vale-confianca` com `Secure` e `HttpOnly`) e confirmar que ações sensíveis (troca de senha, consentimento OAuth, chave Eco e exclusão de conta) continuam pedindo o código de 6 dígitos quando passam 5 minutos.
- [ ] TLS da borda: `openssl s_client -connect <site>:443 -tls1_3 -groups X25519MLKEM768 </dev/null` (OpenSSL 3.5 ou mais novo) conclui e mostra esse grupo. Confira também o trecho entre a borda e o servidor. Sem os dois, não diga que o transporte é pós-quântico.

## 4. Voltar atrás

Com `SENHA_SCRYPT=manter`, basta subir a versão anterior no mesmo banco: todas as senhas valem, inclusive de contas novas. Quem entrou pelo navegador terá de entrar de novo, porque a versão anterior não lê o cookie.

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
- [ ] **Proteção contra partida incompleta:** se o banco já tiver contas com MFA ativo e `MFA_ENCRYPTION_KEYS`/`MFA_ENCRYPTION_ACTIVE` estiverem ausentes ou incompatíveis, o servidor recusa iniciar na subida para evitar abrir sem conseguir validar o segundo fator.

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
