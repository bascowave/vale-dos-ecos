# Conquistas

170 conquistas na primeira edição: 54 comuns (10 pontos), 57 raras (35) e 59 épicas (100), 8.435 pontos ao todo. Outras 10 esperam os eventos e a masmorra e ficam ocultas até lá. Só dão insígnia e título: nada de ouro, experiência ou força. O ranking de níveis e os Pontos de Eco não mudam.

| Família | Conquistas | Conta |
|---|---|---|
| Coleta | 42 | unidades tiradas do ponto de recurso |
| Caça | 39 | abates com 10% ou mais da vida tirada pelo próprio personagem |
| Chefes | 8 | vitórias com 5% ou mais da vida; "sem cair" vale para a luta inteira |
| Ofício | 39 | itens feitos na bancada |
| Perícias e patentes | 21 | níveis e soma |
| Contratos e histórias | 12 | entregas, capítulos e quadros "Da casa" |
| Exploração | 3 | 2 minutos em cada um dos 20 lugares, 380 quadrantes, trabalho nas 12 regiões |
| Coleções | 6 | bestiário e natureza |

Comprar, receber ou recolher do chão não conta. Moradores ficam de fora. Níveis, contratos, capítulos e confiança de antes valem, porque há prova; coletas, abates, chefes e visitas começam do zero.

## A chave `CONQUISTAS`

| Valor | Efeito |
|---|---|
| `0` ou vazio | desligado, o padrão: sem tabela, contador, rota, ferramenta MCP ou tela |
| `contar` | conta em silêncio e mede o ritmo; ninguém vê nada e nenhuma conquista é gravada |
| `1` | tudo no ar |

Outro valor impede o servidor de subir.

## Publicar

1. Cópia de segurança do banco, como em [IMPLANTACAO-INTEGRIDADE.md](IMPLANTACAO-INTEGRIDADE.md).
2. `CONQUISTAS=contar` por duas semanas. As metas atuais vêm de simulação (1h30, 7h30 e 30h), não de jogo real.
3. Numa cópia do banco, fora do servidor: `node scripts/calibrar-conquistas.ts copia.db`. O script só lê e só trata coleta, caça e ofício. O ritmo é o intervalo entre feitos iguais seguidos, com até 5 minutos entre eles.
4. Ajuste as metas em `src/conquistas.ts` **antes** de publicar e rode `npm test`.
5. `CONQUISTAS=1`. Quem já tem direito recebe ao entrar, num aviso só, com a data da publicação.

Voltar para `0`, ou para uma versão sem conquistas, não apaga nada: a tabela `conquistas` e o campo `feitos` do personagem ficam parados. O que for feito nesse período não conta.

## Depois de publicada

- Não mude a meta. O servidor percebe, registra um erro e deixa de dar aquela conquista; quem tem não perde. Para mudar, marque `situacao: 'aposentada'` e crie outra com id novo.
- Mapa, chefe ou criatura novos entram em outra `edicao`. As listas de "todos" da edição 1 são fechadas. O teste do catálogo falha se um recurso, criatura ou receita nova ficar sem meta.

## Integrar com os eventos (pendente)

A branch `eventos/ecos-do-vale-fase-0-1` não foi tocada nem juntada. O adaptador `fonteDoBanco` lê `ocorrencias` e `participacoes` como estavam nela em 24/12/2026 (`04c6529`): foi testado com tabelas sintéticas e com o esquema criado pelo `banco.ts` dela, nunca com um evento jogado. Depois que ela for aprovada e integrada:

1. Em `servidor.ts`, junte as opções num só construtor: `new Mundo(banco, { eventos: ..., conquistas: ... })`. Em seguida: `if (mundo.eventos) mundo.feitos?.ligarOcorrencias(fonteDoBanco(banco.db), ['eventos']);`
2. Onde a ocorrência é encerrada, fora da transação, chame `mundo.feitos?.aoConcluir(conta)` para cada participante. Repetir a chamada não soma de novo.
3. `Mundo.atomico` restaura campos do personagem quando uma gravação falha: inclua `feitos` nas duas listas. Sem isso, um contrato desfeito deixaria o contador somado.
4. Confira que a criatura do evento chega com `c.evento`: ela não pode dar abate comum.
5. O título das conquistas fica em `perfil.conquistas.titulo`, separado do título dos eventos. Decidam qual aparece no topo do perfil.
6. Conflitos no ensaio com `04c6529`: `mcp.ts`, `mundo.ts`, `rede.ts`, `servidor.ts`, `test/ajuda.ts`, `paineis.js` e `pintura.js`. O número de ferramentas MCP nos testes também muda. Com `login/pq-ready` em `4e77a86`: `servidor.ts` e `jogo.js`.
7. Repita os testes com uma ocorrência real: vitória, derrota, participação sem direito, repetição e reinício.

A masmorra usa o mesmo caminho, com `categoria = 'masmorra'` e `ligarOcorrencias(..., ['eventos', 'masmorras'])`. Tentar deixa uma marca sem pontos; a primeira conclusão é rara; contam até 2 por dia (UTC).
