# Conquistas

O catálogo em `internal/jogo/conquistas.go` (`CONQUISTAS`) soma **188 entradas ao todo**:

- **170 conquistas base (Edição 1 congelada):** 54 comuns (10 pontos), 57 raras (35) e 59 épicas (100), **8.435 pontos ao todo** (`42 + 39 + 8 + 39 + 21 + 12 + 3 + 6`).
- **6 conquistas de eventos** (atrás de `EVENTOS=1`).
- **12 conquistas de masmorras** (atrás de `MASMORRAS=1` — 4 por masmorra: 3 marcas de tentativa sem pontos + 9 com pontos).

Só dão insígnia e título: nada de ouro, experiência ou força. O ranking de níveis e os Pontos de Eco não mudam.

| Família | Conquistas | Conta |
|---|---|---|
| Coleta | 42 | unidades tiradas do ponto de recurso |
| Caça | 39 | abates com 10% ou mais da vida tirada pelo próprio personagem |
| Chefes | 8 | vitórias com 5% ou mais da vida; "sem cair" vale para a luta inteira |
| Ofício | 39 | itens feitos na bancada |
| Perícias e patentes | 21 | níveis e soma |
| Contratos e histórias | 12 | entregas, capítulos e quadros "Da casa" |
| Exploração | 3 | 2 minutos em cada um dos 20 lugares (`LUGARES_1=20`), 380 quadrantes, trabalho nas 12 regiões da edição 1 (`REGIOES_1=12`) |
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
3. Numa cópia do banco, fora do servidor: `go run ./cmd/calibrar-conquistas copia.db`. O utilitário só lê e só trata coleta, caça e ofício. O ritmo é o intervalo entre feitos iguais seguidos, com até 5 minutos entre eles.
4. Ajuste as metas em `internal/jogo/conquistas.go` **antes** de publicar e rode `go test ./...`.
5. `CONQUISTAS=1`. Quem já tem direito recebe ao entrar, num aviso só, com a data da publicação.

Voltar para `0`, ou para uma versão sem conquistas, não apaga nada: a tabela `conquistas` e o campo `feitos` do personagem ficam parados. O que for feito nesse período não conta.

## Depois de publicada

- Não mude a meta. O servidor percebe, registra um erro e deixa de dar aquela conquista; quem tem não perde. Para mudar, marque `situacao: 'aposentada'` e crie outra com id novo.
- Mapa, chefe ou criatura novos entram em outra `edicao`. As listas de "todos" da edição 1 são fechadas. O teste do catálogo falha se um recurso, criatura ou receita nova ficar sem meta.

## Eventos

Com `CONQUISTAS=1` e `EVENTOS=1` entram as **6 conquistas de eventos**: 3 do Lobo Alfa e 3 da Invasão do Prado (somando com as 170 da edição 1 dá 176; com as 12 de masmorras, o catálogo completo tem 188). As chaves são independentes, e vêm desligadas por padrão.

- Conta a vitória com participação elegível, pela regra do motor de eventos. Derrota e participação abaixo do mínimo não contam. O modo vem das parcelas gravadas em `participacoes`.
- `Eventos.aoTerminar` avisa depois que o resultado está gravado, e a conta é refeita a partir de `ocorrencias` e `participacoes`. Aviso repetido, queda ou reinício não somam de novo.
- Vitórias com `CONQUISTAS=0` contam quando as conquistas forem ligadas, porque há prova na tabela.
- Com `EVENTOS=0` elas somem do catálogo, mas quem já tem não perde.
- Criatura de evento não dá abate nem vitória de chefe comum.
- `Mundo.atomico` desfaz também os contadores e a fila de conquistas: prêmio ou contrato que falhou não conta.
- O perfil mostra os dois títulos, o dos eventos e o das conquistas, em linhas separadas.

Falta homologar com gente de verdade: os testes jogam os eventos com o motor real, mas com personagens fictícios.

## Masmorras

As **3 masmorras** já estão implementadas atrás de `MASMORRAS=1` (**Covil das Raízes**, **Cofre das Cinzas** e **Mina Congelada**). O catálogo em `internal/jogo/conquistas.go` define **12 conquistas** com `ReqMasmorras` (4 por masmorra):

- **Tentativa** (sem pontos): ir até o fim da masmorra com participação válida, mesmo perdendo (*Boca do Covil*, *Do lado de dentro*, *Fim da linha*).
- **1ª conclusão** (rara, 35 pts): *Fundo do Covil*, *A conta fechou*, *Luz acesa*.
- **10ª conclusão** (rara, 35 pts; valem até 2/dia): *Raiz por raiz*, *Prova dos nove*, *Turno da noite*.
- **50ª conclusão** (épica, 100 pts; valem até 2/dia): *O que cresce no escuro*, *Tesouro de Toada*, *Quem volta da montanha*.

> **Nota de expansão (`DEPOIS_DA_1`):** a **Edição 1 permanece congelada** em `LUGARES_1=20` e `REGIOES_1=12`, embora o mapa atual já conte com **14 regiões** (Vila do Eco + 13 regiões externas) e **8 vilarejos**. Em `internal/jogo/conquistas.go`, o mapa `DEPOIS_DA_1` já grava desde já os contadores das expansões — recursos intermediários (*aroeira*, *hulha*, *tucunaré*, *arnica*, aço) e conteúdos da **Fenda do Sino** / **Fundição Velha** / **Eco do Sino** (`coleta:arvore_sino`, `coleta:ecolita`, `coleta:cardume_eco`, `coleta:flor_eco`, peças `*_eco`, `abate:cao_cinza`, `abate:colosso_sino`, `vitoria:eco_sino`, `lugar:fenda`, `lugar:fundicao_velha`, `regiao:fenda`) — preservando a integridade do catálogo sem quebrar a edição 1.
