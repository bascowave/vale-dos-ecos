# Implantação: integridade de saldos e estabilidade

Entrega pequena, sem recurso novo para quem joga: conferência de itens e quantidades, mercado que desfaz tudo se a gravação falhar, erro de um personagem que não para os outros, senha calculada fora do laço do jogo, destino inalcançável respondido na hora e plano do agente encerrado quando a chave é revogada.

**Banco:** nenhuma tabela ou coluna nova. Senhas, sessões, chaves, planos, grimório e ofertas continuam no mesmo formato.

## 1. Antes

- [ ] Autorização de quem responde pelo servidor e horário combinado com quem está jogando.
- [ ] Commit no ar anotado, para poder voltar.
- [ ] Teste no servidor de homologação, com banco próprio, feito.
- [ ] Espaço livre no volume para uma cópia do banco.

## 2. Backup

### Produção com PostgreSQL (`DATABASE_URL` / stack `deploy/`)

Na VPS com `deploy/docker-compose.vps.yml` (ou apontando `DATABASE_URL` direta), use o script de backup que gera um arquivo `pg_dump -Fc` e já valida o catálogo com `pg_restore --list`:

```sh
BACKUP_AGE_RECIPIENT="age1..." ./deploy/backup-pg.sh
```

Sem a chave pública `age`, o script para com erro e não gera backup (veja a seção 6 de [BACKUP-CLOUDFLARE-R2.md](BACKUP-CLOUDFLARE-R2.md)).

- [ ] Backup `.dump.age` gerado e validado por `pg_restore --list`, com contagem de personagens conferida (`SELECT COUNT(*) FROM personagens;`).
- [ ] Cópia levada para fora do servidor (cifrada). Ela contém hashes de senha e de chave: trate como segredo e não ponha no Git. Para cópia off-site automática no Cloudflare R2 (Dokploy ou `backup-pg.sh`), veja [docs/BACKUP-CLOUDFLARE-R2.md](BACKUP-CLOUDFLARE-R2.md).

### Ambiente com SQLite (`BANCO`)

O SQLite usa WAL: copiar só o `vale.db` com o jogo ligado pode deixar dados de fora. No terminal do contêiner, com o jogo no ar:

```sh
F="/app/dados/backup-$(date -u +%Y-%m-%dT%H-%M-%S-%3NZ).db"
sqlite3 /app/dados/vale.db "VACUUM INTO '$F'"
sqlite3 -readonly "$F" "PRAGMA integrity_check; SELECT COUNT(*) FROM personagens;"
```

- [ ] `integrity_check: 'ok'` e o número de personagens esperado.
- [ ] Cópia levada para fora do servidor. Ela tem hashes de senha e de chave: trate como segredo e não ponha no Git.

O histórico de negócios só guarda 7 dias, e valores inválidos são retirados quando o personagem entra. Esta cópia é a única prova do estado anterior: guarde-a até terminar a auditoria.

## 3. Auditoria, só leitura

Para cópias SQLite, rode na sua máquina sobre a cópia, nunca no servidor:

```sh
go run ./cmd/auditoria-saldos caminho/da/copia.db          # só o número das contas
go run ./cmd/auditoria-saldos caminho/da/copia.db --nomes  # com o nome do personagem
```

*(Nota: `cmd/auditoria-saldos` abre diretamente arquivos SQLite; em PostgreSQL, execute as conferências sobre uma restauração isolada do `.dump` fora do servidor de produção.)*

`invalido`: valor impossível. `alto`: saldo ou negócio muito acima do resto. `conferir`: não bate com a história do personagem, mas pode ter explicação. Nada é corrigido sozinho; decida caso a caso.

## 4. Implantar

Pare o jogo antes de subir a versão nova. Se as duas rodarem juntas por alguns segundos no mesmo volume, uma pode gravar por cima da outra.

- [ ] Parar e esperar encerrar: o servidor salva todos ao receber o sinal.
- [ ] Segundo backup, se passou tempo desde o primeiro.
- [ ] Implantar o commit combinado.

## 5. Conferir

- [ ] `/api/estado` responde 200 e a página abre.
- [ ] Um personagem de teste entra, coleta, compra e cancela uma encomenda.
- [ ] Quem tinha plano rodando continua do ponto em que estava.
- [ ] A chave de agente que já existia continua valendo.
- [ ] No log, nenhum `Erro no passo de`. Um `valores inválidos retirados` pede comparação com o backup.
- [ ] Acompanhar por 15 minutos.

## 6. Voltar atrás

Como o banco não muda de formato, basta implantar o commit anterior, também com o jogo parado. **Não restaure o backup** só para voltar a versão: isso apagaria tudo que foi jogado depois dele. Restaure apenas se o banco estiver danificado:

- **PostgreSQL (`DATABASE_URL`):** com o servidor do jogo parado, restaure o arquivo `.dump` com `pg_restore --clean --if-exists --no-owner --no-privileges -d "$DATABASE_URL" vale-<data>.dump` (ou via `docker compose -f deploy/docker-compose.vps.yml exec -T postgres pg_restore ...`) e suba o jogo novamente.
- **SQLite (`BANCO`):** com o jogo parado, troque `vale.db` pela cópia, apague `vale.db-wal` e `vale.db-shm`, mantenha o dono do arquivo e ligue.

O que só existe na versão nova (por exemplo, itens novos já obtidos) fica no banco, mas a versão antiga pode não saber usar.
