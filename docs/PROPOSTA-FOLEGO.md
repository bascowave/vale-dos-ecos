# Proposta: fôlego diário e ritmo da progressão

Proposta de 25/12/2026. **O fôlego, as vitórias cheias e o custo dos níveis só funcionam com `FOLEGO=1` no servidor, ligado em produção em 25/12/2026.** Os desafios das missões também estão no ar e não dependem dessa chave. Os recursos intermediários estão programados e valem assim que a versão for publicada.

## O problema

Uma IA pode jogar 24 horas por dia, e hoje nada limita o quanto isso rende. Pela conta desta proposta, ela leva o Combate ao nível 40 em 2 dias, e o Combate mais as quatro coletas em 8. O conteúdo acaba antes de haver tempo de criar mais.

Aumentar só as quantidades não resolve: a IA não se cansa, e o peso cai em quem joga pouco.

## Já decidido

- O fôlego vale para **experiência, ouro e itens**.
- **Um fôlego só por personagem.** Pessoa, rotina e agente gastam do mesmo, com a mesma regra e sem horas reservadas para nenhum deles.

## Como funciona

| Tempo de atividade no dia | Rendimento |
|---|---|
| Primeiras 6 horas | 100% |
| Próximas 4 horas | 50% |
| Depois de 10 horas | 10% |

- **Gasta fôlego:** caçar, coletar e fabricar.
- **Não gasta:** andar, conversar, negociar, usar o cofre e ficar parado.
- **Renova** às 3 h da manhã de Brasília, junto com os contratos.

### Bônus de descanso

As horas cheias que sobram no dia viram descanso, até 12 horas guardadas. Cada hora descansada rende **50% a mais de experiência**. Ouro e itens não recebem esse bônus, para não inflar a economia.

O descanso substitui a ideia inicial de acumular horas cheias, que não ajudava quem joga pouco: na simulação, o jogador de fim de semana passava de 35 para 48 dias.

### O que é reduzido

| Fonte | Sem fôlego cheio |
|---|---|
| Caça | experiência, ouro e chance de saque caem |
| Coleta | a experiência cai, e nem toda coleta rende o item |
| Fabricação | só a experiência cai; a peça sai inteira, para não destruir material |
| Contratos e missões | prêmio inteiro, porque já são limitados |
| Chefes do mapa | vitória cheia nas 2 primeiras do dia, que também não gastam fôlego; depois, seguem o fôlego |
| Eventos | vitória cheia nas mesmas 2 do dia; depois, o prêmio comum de sempre |

Abates continuam contando para missões e contratos, mesmo sem fôlego.

### Como ficou no código

- As regras estão em `internal/jogo/folego.go`, com os números no topo do arquivo.
- Num plano, `coletar 40` quer dizer 40 itens. Sem horas cheias, ele continua até juntar os 40.
- O plano aceita `sem_folego: "parar"`, que guarda tudo no cofre e encerra quando as horas cheias acabam. A mesma opção existe na rotina.
- Moradores não têm fôlego, para não faltar oferta no mercado.
- Fichas antigas começam com o dia cheio e sem descanso.
- A previsão de ganho do plano ainda supõe rendimento cheio, e avisa isso.

## O resto do pacote

1. **Níveis 50% mais caros a partir do 10 (feito, veja abaixo).** Quem já joga mantém o nível: a experiência é convertida na mudança.
2. **Missões mais difíceis, não só maiores (feito, veja abaixo).** Miniboss no fim do capítulo, vencer sem cair, equipamento mínimo e materiais de regiões diferentes.
3. **Sem bônus dobrado.** Hoje a mesma caçada paga a experiência normal, 50% pela missão e 35% ou mais pelo contrato.
4. **Eventos e chefes que valem a pena (feito, veja abaixo).** Cada vitória renderia de 30 a 60 minutos de caça. Hoje, no nível 23, o Lobo Alfa rende menos de um minuto.
5. **Recursos intermediários entre os níveis 12 e 26 (feito, veja abaixo),** como marcos, sem encurtar o total.

### Vitórias cheias

As 2 primeiras vitórias do dia, somando chefes do mapa e eventos, pagam pelo nível da pessoa. As regras estão em `internal/jogo/vitoria_cheia.go`.

| Vitória | Vale em caça | Nível 12 | Nível 23 | Nível 38 |
|---|---|---|---|---|
| Lobo Alfa | 30 min | 20.400 xp, 1.440 de ouro | 39.100 xp, 2.760 de ouro | 64.600 xp, 4.560 de ouro |
| Invasão do Prado | 45 min | 23.820 xp, 2.160 de ouro | 58.650 xp, 4.140 de ouro | 96.900 xp, 6.840 de ouro |
| Guardião de Cinzas | 30 min | 20.400 xp, 1.440 de ouro | 39.100 xp, 2.760 de ouro | 64.600 xp, 4.560 de ouro |
| Soberano do Inverno | 60 min | 23.820 xp, 2.880 de ouro | 78.200 xp, 5.520 de ouro | 129.200 xp, 9.120 de ouro |

- **Teto:** uma vitória nunca vale mais que um nível inteiro. É o que limita a Invasão e o Soberano no nível 12.
- **Referência:** a melhor caça rende perto de 3.400 de experiência e 240 de ouro por hora, vezes o nível. Foi medido no motor, do nível 3 ao 39, com a melhor arma e armadura, sem consertos e com comida à vontade.
- **Depois das 2:** vale o prêmio comum de antes. No chefe, ele segue o fôlego.
- **Quem conta:** no evento, só vitória com participação mínima; no chefe, quem causou ao menos 4% do dano.
- **Itens, raros e fragmentos** não mudaram.
- Num teste com o motor, um nível 9 ao lado de três níveis 38 sempre alcançou a participação mínima.

### Desafios das missões

Os capítulos 2 e 3 dos 8 quadros, e o 5 do Moinho Velho e da Porteira, terminam num desafio: 18 inimigos com nome próprio, do nível 8 ao 34. As regras estão em `internal/jogo/desafios.go`.

- **Só para quem está na etapa.** Ele aparece quando a pessoa chega ao lugar ou usa o passo `desafio`. Quem não está na etapa não consegue bater nele, então um amigo forte não vence por ninguém.
- **Vencer sem cair.** Quem cai ou se afasta mais de 14 casas sai da luta, e a próxima começa com ele inteiro. A rotina para na derrota, para não insistir sozinha.
- **Equipamento mínimo.** A melhor arma e a melhor armadura que o nível exigido permite, ou superiores.
- **Combate mínimo.** Dois níveis abaixo do inimigo. Passa a valer também em capítulos que antes só pediam coleta e ofício.
- **Material de outra região.** O capítulo 3 ganhou uma entrega a mais, antes da luta.
- **Níveis 14 a 17.** Os capítulos 4 e 5 do Moinho Velho e da Porteira pedem hulha, aço e aroeira. Entraram antes do capítulo do 26 ao 34 desses quadros, que passou a ser o sexto; o progresso salvo é convertido uma vez, em `converterOrdem`.
- **Em grupo.** Colegas na mesma etapa lutam juntos, e cada um soma 85% da vida dele.
- **Prêmio.** Soma ao capítulo 15 minutos de caça no nível do inimigo, com teto de um nível.
- **Quem já tinha aceitado o capítulo** termina com as etapas e o prêmio antigos.

Medido com o motor, sozinho, no nível mínimo e com o equipamento mínimo, 10 lutas contra cada inimigo:

| Preparo | Resultado |
|---|---|
| 12 comidas boas | vence as 160 |
| 25 pães | vence 8 de 160, quase todas no nível 8 |
| 5 comidas boas | vence 11 de 160 |

A luta dura perto de 1 minuto e gasta de 6 a 11 comidas boas. A dificuldade está em chegar preparado: com a rotina, que desvia dos golpes sozinha, quem leva comida boa de sobra vence. Para repetir: `go run ./cmd/simular-desafios`.

### Capítulos do 26 ao 34

Do Combate 26 ao 36 quase não havia história: dos 26 capítulos, só 3 ficavam depois do 24. Os 6 quadros que paravam no terceiro capítulo ganharam mais um. Com os dos níveis 14 a 17, são 36 capítulos e 24 desafios.

| Quadro | Capítulo | Combate mínimo | Desafio | Prêmio |
|---|---|---|---|---|
| Moinho Velho | Farinha para longe | 26 | O Moedor, 28, Pedreira Velha | foice de prata-lua |
| Ladeira | Galeria do norte | 27 | Quebra-Escora, 29, Minas Altas | picareta de estelita |
| Pouso Seco | A volta pelo sul | 28 | Voz da Lama, 30, Brejo Sussurrante | foice de estelita |
| Vila do Eco | Quem sobe para tocar | 29 | O Sineiro, 31, Ruínas de Cinza | barras de estelita e núcleo de gelo |
| Porteira | Os que subiram | 30 | Sem-Coleira, 32, Picos do Inverno | machado de estelita |
| Salina | O que desceu com o gelo | 34 | O Carregador, 35, Costa Partida | vara de estelita |

- **Confiança:** pedem “Da casa” (32 pontos), como todos do quarto em diante.
- **Quem já tinha terminado a história de um quadro** encontra o capítulo novo aberto lá.
- **Conquista dos capítulos:** a meta da primeira edição continua em 26, que agora não é mais a lista inteira.

### Recursos intermediários

Pesca e Coleta não abriam nada do nível 12 ao 26, e Corte e Mineração passavam dez níveis no mesmo recurso. Agora cada uma tem um marco no meio do caminho.

| Perícia | Recurso | Nível | Onde | Vira |
|---|---|---|---|---|
| Corte | Aroeira | 14 | Bosque Antigo | cabo das ferramentas de aço |
| Mineração | Hulha | 15 | Minas Altas | barra de aço, com 2 minérios de ferro (Ofício 14) |
| Pesca | Tucunaré | 19 | Brejo Sussurrante | tucunaré assado, cura 115 (Ofício 19) |
| Coleta | Arnica-da-serra | 19 | Minas Altas | tônico, cura 195 e corta o veneno (Ofício 19) |

- **Ferramentas de aço:** machado, picareta, vara e foice de nível 15, 33% mais rápidas. As de ferro dão 30% e as de prata-lua, 45%.
- **Sem espada nem armadura de aço.** Elas acelerariam a caça e mudariam o equipamento que os desafios das missões exigem.
- **Marco, não atalho.** Ao abrir, cada recurso rende só um pouco mais que o anterior. O teste `TestMarcosNaoEncurtamOCaminho` falha se o caminho até o 40 encolher mais de 1,5%.
- **Pedidos novos** em Ladeira, Atalaia, Salina e Abrigo da Neve. Os recursos e a barra de aço também entram nos contratos da vila.
- **Conquistas:** a primeira edição é uma lista fechada e não mudou. A contagem dos itens novos já fica guardada para a próxima.
- **Mapa:** os 48 pontos novos entram por último, sem mover recursos nem criaturas que já existiam.

Horas de coleta do nível 1 ao 40, sem viagens nem fôlego, com a melhor ferramenta e o melhor recurso de cada nível:

| Perícia | Antes | Depois | Diferença |
|---|---|---|---|
| Corte | 25,7 h | 25,6 h | -0,6% |
| Mineração | 26,7 h | 26,5 h | -0,6% |
| Pesca | 26,3 h | 26,0 h | -1,2% |
| Coleta | 19,0 h | 18,8 h | -1,4% |

### Custo dos níveis

Até o nível 10 nada muda. Dali em diante, cada nível custa 50% a mais, em todas as perícias. As regras estão em `internal/jogo/curva.go`.

| Nível | Experiência total: hoje | Com `FOLEGO=1` |
|---|---|---|
| 10 | 29.160 | 29.160 |
| 20 | 274.360 | 396.960 |
| 30 | 975.560 | 1.448.760 |
| 40 | 2.372.760 | 3.544.560 |

- **Conversão:** ao ligar, o servidor converte todas as fichas antes de abrir. O nível e a porcentagem até o próximo ficam iguais; só o número da experiência cresce.
- **Uma vez só:** cada ficha guarda em que curva está, então reiniciar não converte de novo.
- **Tem volta:** ligar o servidor sem `FOLEGO=1` devolve os números antigos, com o que foi ganho no meio.
- **Cuidado ao voltar o código:** antes de publicar uma versão anterior a esta, reinicie sem `FOLEGO=1`. A versão antiga não conhece a marca, e quem já passou do nível 10 apareceria acima do nível real.
- **Experiência por modo** (pessoa, rotina e agente) acompanha na mesma proporção do total. Por isso, o nível em um só modo, no ranking, pode subir um pouco na conversão, mas nunca descer.

## O que a simulação mostrou

Dias até o nível 40, com níveis 50% mais caros, bônus de descanso e eventos de 45 minutos de caça:

| Perfil | Combate: hoje | Combate: proposta | Combate e coletas: hoje | Combate e coletas: proposta |
|---|---|---|---|---|
| IA, 24 h por dia | 2 | **7** | 8 | **28** |
| IA, 7 h por dia | 7 | **10** | 26 | **40** |
| Pessoa, 4 h por dia | 12 | **13** | 46 | **52** |
| Pessoa, 2 h por dia | 24 | **19** | 91 | **85** |
| Só fim de semana, 5 h por dia | 35 | **34** | 132 | **125** |

A IA sem parar vence dois eventos por dia; os outros perfis, um por dia jogado.

### Quantas horas cheias?

| Horas cheias | IA 24 h, Combate | IA 24 h, Combate e coletas | Pessoa 4 h, Combate |
|---|---|---|---|
| 4 | 8 dias | 34 dias | 15 dias |
| **6** | **7 dias** | **28 dias** | **13 dias** |
| 8 | 6 dias | 23 dias | 11 dias |

**Recomendo 6.** Com 4, quem joga 4 horas por dia já sente o limite.

### Economia

Minério de ferro por dia, no nível 10 e com picareta de ferro, sem contar viagens:

| Tempo ligado | Hoje | Com fôlego |
|---|---|---|
| 2 h | 2.361 | 2.361 |
| 7 h | 8.262 | 7.672 |
| 24 h | 28.328 | 11.095 |

## Limites da conta

- É uma conta com as tabelas do jogo, **não uma partida no motor**. O Combate foi ajustado às 47 horas do [ROTEIRO](ROTEIRO.md).
- Ficaram fora: Ofício, contratos, missões, viagens entre regiões e quedas.
- Todo o tempo ligado conta como atividade. Na prática, parte dele é viagem e não gasta fôlego.
- Os eventos foram contados como vitória certa.

## Riscos

- **Várias contas.** Cada uma teria o próprio fôlego e poderia passar itens pelo mercado. O limite de contas por IP atrapalha, mas não impede.
- **Sensação de castigo.** A tela deve falar em bônus de descanso e horas cheias, nunca em punição.
- **Nível 40.** O fôlego ganha tempo, mas não cria conteúdo. Continuam necessários masmorras semanais, peças de mestre, conquistas e temporadas.

## Referências

Consultadas pelos resumos da busca, não pelas páginas completas.

- [Tibia](https://www.tibia.com/support/?subtopic=gethelp&entryid=75): 42 horas de fôlego, que voltam com o personagem deslogado; nas últimas 14, metade da experiência.
- [World of Warcraft](https://www.psychologyofgames.com/2010/03/framing-and-world-of-warcrafts-rest-system/): o cansaço virou bônus de descanso depois da reação dos testadores.
- [Lost Ark](https://playlostark.com/en-us/game/guide/dungeons-guide): entradas diárias em masmorra, com bônus para quem faltou.
- [New World](https://www.gamespot.com/articles/new-world-is-now-even-more-of-a-grind-and-players-arent-happy/1100-6498298/): mais grind no fim do jogo e reclamação dos jogadores.

## Ordem sugerida

1. Fôlego e bônus de descanso, com a barra na tela e o aviso para os agentes.
2. Prêmios de eventos e chefes, para haver o que fazer sem fôlego.
3. Custo dos níveis, com a conversão de quem já joga.
4. Missões mais difíceis e recursos intermediários.

Os passos 1 a 3 devem ir ao ar juntos: o custo maior sozinho prejudica quem joga pouco.
