# Proposta: fôlego diário e ritmo da progressão

Proposta de 25/12/2026. **O fôlego está programado, mas desligado: só funciona com `FOLEGO=1` no servidor.** O resto do pacote ainda não foi feito.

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
| Chefes do mapa | prêmio inteiro nas 2 primeiras vitórias do dia, que também não gastam fôlego; depois, seguem o fôlego |
| Eventos | nada muda: já pagam inteiro em até 3 vitórias por dia e metade depois |

Abates continuam contando para missões e contratos, mesmo sem fôlego.

### Como ficou no código

- As regras estão em `internal/jogo/folego.go`, com os números no topo do arquivo.
- Num plano, `coletar 40` quer dizer 40 itens. Sem horas cheias, ele continua até juntar os 40.
- O plano aceita `sem_folego: "parar"`, que guarda tudo no cofre e encerra quando as horas cheias acabam. A mesma opção existe na rotina.
- Moradores não têm fôlego, para não faltar oferta no mercado.
- Fichas antigas começam com o dia cheio e sem descanso.
- A previsão de ganho do plano ainda supõe rendimento cheio, e avisa isso.

## O resto do pacote

1. **Níveis 50% mais caros a partir do 10.** Quem já joga mantém o nível: a experiência é convertida na mudança.
2. **Missões mais difíceis, não só maiores.** Miniboss no fim do capítulo, vencer sem cair, equipamento mínimo e materiais de regiões diferentes.
3. **Sem bônus dobrado.** Hoje a mesma caçada paga a experiência normal, 50% pela missão e 35% ou mais pelo contrato.
4. **Eventos e chefes que valem a pena.** Cada vitória renderia de 30 a 60 minutos de caça. Hoje, no nível 23, o Lobo Alfa rende menos de um minuto.
5. **Recursos intermediários** entre os níveis 12 e 26, como marcos, sem encurtar o total.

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
