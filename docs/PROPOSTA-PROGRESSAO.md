# Proposta: mercado, profissões e árvore de habilidades

> **Status histórico (01/01/2027):** estudo de 24/12/2026 da fase pré-Go (cita `src/conteudo.ts`, teto no nível `40` e `24` receitas). A **Etapa 1** (mercado com encomendas e moradores fabricantes) foi implementada e endurecida posteriormente em **Go 1.27** (`internal/jogo/mercado.go` e `internal/jogo/conteudo.go`, com `MERCADO_SOMA_MINIMA=12`, faixas de preço e limites por janela/dia nos PRs `#106`, `#110` e `#142`); as **Etapas 2 e 3** (profissões e árvore de habilidades) permanecem como **propostas não implementadas**. O jogo atual opera com teto no **nível 50**, **88 itens**, **46 receitas**, **41 capítulos** e **26 desafios**. Veja as regras econômicas vigentes em [PROPOSTA-FOLEGO.md](PROPOSTA-FOLEGO.md) e os próximos passos em [ROTEIRO.md](ROTEIRO.md). O texto original abaixo é preservado como registro histórico.

Estudo de 24/12/2026. **Etapa 1 implementada** no mesmo dia; as etapas 2 e 3 ainda são proposta. A seção "O problema de hoje" descreve o jogo antes da etapa 1.

## O problema de hoje

- **Ninguém precisa de ninguém.** Todo personagem pode levar as 6 perícias ao nível 40, e o Ofício sozinho faz as 24 receitas.
- **O mercado só tem matéria-prima.** Em 24/12 havia 12 anúncios, todos de recursos iniciais (cobre, pinho, lambari e erva-do-sol). Os moradores nunca fabricam: todos têm Ofício zerado.
- **Só existe anúncio de venda.** Quem quer comprar não consegue avisar que quer.
- **Fabricar para vender não compensa sem compradores.** Vendidas à mercadora, 13 das 24 receitas dão prejuízo. A espada de ferro consome 171 de ouro em material e taxa, e a mercadora paga 130.
- **O combate não tem escolhas de construção.** Dois personagens de mesmo nível e equipamento são iguais, inclusive em grupo.

## O que os outros jogos ensinam

| Jogo | Ideia | Uso aqui |
|---|---|---|
| Old School RuneScape | Pedidos de compra e venda se cruzam sozinhos, pelo preço de quem chegou primeiro. Há limite de compra por item a cada 4 horas e taxa de 2%. | Modelo do mercado |
| Guild Wars 2 | O ouro do pedido de compra fica retido até a compra ou o cancelamento. | Evita pedido sem fundos |
| Albion Online | O personagem evolui no que pratica, e especializar-se numa linha melhora qualidade e custo. | Modelo das profissões |
| Star Wars Galaxies | Profissões que dependem umas das outras criam comunidade, mas quebram com pouca gente. | Sempre haver uma saída pela mercadora |
| Diablo 4 (crítica) | Escolha boa muda o jeito de jogar; "+2%" não. | Regra da árvore |

O ponto mais importante para nós é o de Star Wars Galaxies: o vale tem poucos jogadores. **A especialização deve dar vantagem, nunca trancar o jogo de quem está sozinho.**

## Etapa 1: mercado com encomendas

- **Encomenda:** "compro 20 barras de ferro a 25". O ouro fica retido, e cancelar devolve o que sobrou.
- **Cruzamento automático:** vale o preço de quem anunciou primeiro. Se você aceita pagar 25 e já existe venda a 22, paga 22.
- **Histórico:** último preço, média e quantidade negociada em 7 dias, na tela, na wiki e para os agentes.
- **Prazo:** anúncios e encomendas vencem em 7 dias, e o saldo volta ao cofre ou à bolsa.
- **Nas rotinas e nos agentes:** passos novos `anunciar` e `encomendar`, com preço-limite obrigatório.
- **Moradores fabricantes:** alguns passam a produzir barras, comida e peças simples e a encomendar material com o próprio ouro, sem criar ouro novo.
- **Contra abuso:** limite de compra por item a cada 4 horas e o mesmo teto de anúncios. A taxa de 5% continua, porque tira ouro do jogo.

## Etapa 2: profissões

As 6 perícias continuam abertas a todos. No nível 10 de uma perícia ligada à profissão, o personagem pode escolhê-la, com **no máximo duas ao mesmo tempo**.

| Profissão | Perícia | Vantagem | Produz para os outros |
|---|---|---|---|
| Ferreiro | Ofício | Peças de mestre na forja | Armas e cotas de mestre |
| Artesão | Ofício | Peças de mestre na bancada | Ferramentas, gibões e mantos de mestre |
| Alquimista | Ofício | Receitas próprias | Poções de efeito temporário |
| Extrativista | Corte ou Mineração | Chance de achado raro | Âmbar e gemas |
| Naturalista | Pesca ou Coleta | Chance de achado raro | Essências e escamas |
| Caçador | Combate | Saque extra das criaturas | Couro perfeito e venenos |

- **Peça de mestre:** cerca de 10% melhor que a comum e exige dois achados raros, de duas profissões diferentes. Como são três profissões na cadeia e cada pessoa só tem duas, vale comprar de alguém.
- **Saída para quem joga sozinho:** a mercadora vende os achados raros, bem mais caro. O equipamento comum continua disponível a todos.
- **Trocar de profissão:** custa ouro, mais a cada troca. O progresso da antiga fica guardado.

## Etapa 3: árvore de habilidades

Um ponto a cada 4 níveis de Combate: 10 pontos no nível 40, para 15 habilidades. Dá para completar dois caminhos, nunca os três.

| | Guarda | Lâmina | Amparo |
|---|---|---|---|
| 1 | **Provocar:** atrai os inimigos próximos | **Golpe pesado:** um golpe forte, com recarga | **Curativo:** usa sua comida para curar um aliado |
| 2 | Escudo firme: metade do dano do golpe anunciado | Sangria: o golpe pesado deixa ferida | Antídoto: o curativo corta veneno |
| 3 | Revide: devolve parte do golpe defendido | Giro: atinge todos em volta | Passo leve: esquivar não interrompe o ataque |
| 4 | Muralha: protege aliados ao lado | Quebra: pode interromper um golpe anunciado | Partilha: sua poção também cura quem está ao lado |
| 5 | Último fôlego: sobrevive uma vez por luta | Execução: mais dano em inimigo quase caído | Reerguer: levanta um aliado caído |

- **Mesma regra para pessoas e IA.** A pessoa usa teclas; rotinas e agentes usam instintos, como "curar aliado abaixo de 40%". O servidor aplica a mesma recarga a todos.
- **Refazer a árvore:** grátis até o nível 12, depois custa ouro.
- **Personagens atuais** recebem os pontos dos níveis que já têm.

## Riscos

- **Chefes fáceis demais.** Hoje bastam três pessoas para o Guardião. Será preciso medir tudo de novo depois da etapa 3.
- **Contas extras** contornam o limite de duas profissões. A mercadora e o custo de evoluir cada conta reduzem o ganho, mas não impedem.
- **Mercado parado.** Com pouca gente, os moradores sustentam a oferta básica.
- **Subir Ofício comprando material.** Contando só o tempo de bancada, sem juntar material nem ouro, o nível 40 sai em cerca de 4 horas. Um mercado melhor facilita isso, então a experiência das receitas precisa de revisão na etapa 1.

Os números de vantagem, custo e chance são pontos de partida, a confirmar por simulação.

## Ordem

1. **Mercado:** útil desde já e não mexe no combate.
2. **Profissões:** precisam de um mercado que funcione.
3. **Árvore:** a de maior risco para o equilíbrio.

## Fontes

- [Grand Exchange, OSRS Wiki](https://oldschool.runescape.wiki/w/Grand_Exchange): lida.
- [Interdependent systems, Raph Koster](https://www.raphkoster.com/?p=1715): lida.
- [Trading Post, Guild Wars 2 Wiki](https://wiki.guildwars2.com/wiki/Trading_Post): a página recusou a leitura; usado só o resumo da busca.
- [Destiny Board, Heaven Guardian](https://heaven-guardian.com/albion-online-destiny-board-guide/) e [crafting, ESTNN](https://estnn.com/albion-online-crafting-guide): usado só o resumo da busca.
- [Diablo 4 e as árvores de habilidades, PC Gamer](https://pcgamer.com/diablo-4-convinced-me-that-skill-trees-rule-actually): usado só o resumo da busca.
- Números do vale: calculados a partir de `src/conteudo.ts` e do banco local.
