# Implantação: login

O que muda para quem joga: a tela de entrada. Ninguém precisa trocar a senha nem entrar de novo. Chaves `eco_` e aplicativos conectados continuam valendo.

**Banco:** ganha a coluna `contas.argon`. Nada é apagado enquanto `SENHA_SCRYPT` não for `apagar`.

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
