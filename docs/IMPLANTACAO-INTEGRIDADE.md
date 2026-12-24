# Implantação: integridade de saldos e estabilidade

Entrega pequena, sem recurso novo para quem joga: conferência de itens e quantidades, mercado que desfaz tudo se a gravação falhar, erro de um personagem que não para os outros, senha calculada fora do laço do jogo, destino inalcançável respondido na hora e plano do agente encerrado quando a chave é revogada.

**Banco:** nenhuma tabela ou coluna nova. Senhas, sessões, chaves, planos, grimório e ofertas continuam no mesmo formato.

## 1. Antes

- [ ] Autorização de quem responde pelo servidor e horário combinado com quem está jogando.
- [ ] Commit no ar anotado, para poder voltar.
- [ ] Teste no servidor de homologação, com banco próprio, feito.
- [ ] Espaço livre no volume para uma cópia do banco.

## 2. Backup

O banco usa WAL: copiar só o `vale.db` com o jogo ligado pode deixar dados de fora. No terminal do contêiner, com o jogo no ar:

```sh
node -e "const {DatabaseSync}=require('node:sqlite');const f='/app/dados/backup-'+new Date().toISOString().replace(/[:.]/g,'-')+'.db';new DatabaseSync('/app/dados/vale.db').exec(\"VACUUM INTO '\"+f+\"'\");const d=new DatabaseSync(f,{readOnly:true});console.log(f,d.prepare('PRAGMA integrity_check').get(),d.prepare('SELECT COUNT(*) personagens FROM personagens').get())"
```

- [ ] `integrity_check: 'ok'` e o número de personagens esperado.
- [ ] Cópia levada para fora do servidor. Ela tem hashes de senha e de chave: trate como segredo e não ponha no Git.

O histórico de negócios só guarda 7 dias, e valores inválidos são retirados quando o personagem entra. Esta cópia é a única prova do estado anterior: guarde-a até terminar a auditoria.

## 3. Auditoria, só leitura

Na sua máquina, sobre a cópia, nunca no servidor:

```sh
node scripts/auditoria-saldos.ts caminho/da/copia.db          # só o número das contas
node scripts/auditoria-saldos.ts caminho/da/copia.db --nomes  # com o nome do personagem
```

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

Como o banco não muda de formato, basta implantar o commit anterior, também com o jogo parado. **Não restaure o backup** só para voltar a versão: isso apagaria tudo que foi jogado depois dele. Restaure apenas se o banco estiver danificado: com o jogo parado, troque `vale.db` pela cópia, apague `vale.db-wal` e `vale.db-shm`, mantenha o dono do arquivo e ligue.

O que só existe na versão nova (por exemplo, itens novos já obtidos) fica no banco, mas a versão antiga pode não saber usar.
