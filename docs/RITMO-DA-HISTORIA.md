# Ritmo da história

> **Status histórico (01/01/2027):** esta medição histórica de 26/12/2026 cobriu os **36 capítulos** antes da Expansão 3/3 (PR `#132`). Hoje o jogo (Go 1.27, VEP-v2.2) conta com **9 quadros**, **41 capítulos**, **26 desafios** e teto no **nível 50** (incluindo *Fundição Velha*, Nv. 28–50). As flags de linha de comando documentadas abaixo (`-dias`, `-aproveita`, `-minutos`, `-vitorias`, `-csv`, além de `-sementes`) foram validadas em `cmd/simular-historia/main.go`. Veja também [PROPOSTA-FOLEGO.md](PROPOSTA-FOLEGO.md) e [ROTEIRO.md](ROTEIRO.md). O texto original abaixo é preservado como registro histórico.

Medição de 26/12/2026 com `go run ./cmd/simular-historia`: em que dia cada perfil termina cada um dos 36 capítulos, e o que o segura entre um e outro.

## Perfis

| Perfil | Tempo por dia | Caça | Vitórias cheias por dia |
|---|---|---|---|
| Agente rápido | 24 h | sozinho | 2 |
| Humano | 1 h 30 | sozinho | 1 |
| Cooperativo | 1 h 30 | grupo de 3, todos no mesmo ponto | 1 |

## Resultado

Capítulos terminados. A faixa vai de 65% a 95% do tempo conectado em atividade.

| Até o dia | Agente rápido | Humano | Cooperativo |
|---|---|---|---|
| 1 | 13 | 4–5 | 5 |
| 7 | 28–29 | 10–14 | 12–14 |
| 14 | 34 | 15–17 | 15–18 |
| 30 | 34 | 20–27 | 23–28 |
| 60 | 34 | 30–34 | 32–36 |
| 90 | 34 | 34 | 36 |

- **Quem joga sozinho termina no máximo 34:** `atalaia 4` e `abrigo 4` pedem chefes, que o simulador só libera para grupo.
- **Fim da história:** o agente esgota a que pode fazer entre os dias 10 e 11; o humano, entre 55 e 79; o grupo termina tudo entre 53 e 75. Com 4 h por dia (`-minutos 240`), são 21 a 28 dias para o humano e 21 a 27 para o grupo.
- **A maior espera** é de 6 a 8 dias, já no fim da história: até `vila 4` ou `salina 4` para o humano, até `salina 4` para o grupo.
- **`porteira 5`** pede Corte 17 e barras de ferro. Com barras de aço, pedia também o treino até Ofício 14, e a espera era de 6 a 8 dias. Agora é de no máximo 2.
- **`porteira 6`** pede Pesca 22, no meio do treino que vai do 19 de `moinho 6` ao 26 de `salina 3`. A espera até ele, que era de 6 a 9 dias, caiu para 2 a 4.
- **`moinho 6`** pede Pesca 19 e Coleta 19. A `ladeira 4`, que vem antes, agora pede a Coleta, e a espera até ele caiu de 6 a 9 dias para 3 a 5.
- **O cedro** passou de Corte 28 para 26, o nível do peixe-lua e do lírio-de-sal. `vila 4` termina entre os dias 50 e 71, e `salina 3`, entre 45 e 63.
- **Cooperar quase não acelera:** o grupo ajuda no Combate, e o que segura a história são as perícias de coleta e o Ofício.
- **Os eventos também não:** sem nenhuma vitória cheia, o humano termina 21 capítulos em 30 dias (com 65% de atividade), praticamente os mesmos. A vitória só paga Combate, que já sobra.
- **Repetição:** perto de 70% do tempo do humano, e de 90% do agente, é treino para liberar o próximo capítulo.

**Depois desta medição** entrou o `pouso 5`, e a história passou a ter 37 capítulos. Numa rodada de 90 dias, ele termina no mesmo dia do `pouso 4` ou no seguinte e não cria espera: não pede perícia nova, e só o Combate 24, abaixo do 28 do capítulo anterior.

## Prêmios de estelita

`abrigo 3` e `salina 4` exigem a lâmina e a cota de estelita. Foram medidas três trocas nos prêmios dos quartos capítulos, com 3 rodadas cada, quando a história tinha 32 capítulos (o `porteira 4` da tabela é hoje o `porteira 6`). O dia é o do último capítulo que o humano termina sozinho:

| Prêmio | 1 h 30 por dia, 95% | 4 h por dia, 80% |
|---|---|---|
| Os da primeira versão | 56,9 | 23,9 |
| 5 barras de estelita em `ladeira 4` | 56,9 | 23,9 |
| Cota de estelita pronta em `porteira 4` | 56,2 | 23,6 |
| Cota pronta em `porteira 4` e lâmina pronta em `vila 4` | 52,6 | 22,3 |

- **Barras não ajudam:** os 50 golens de gelo de `salina 4` já largam estelita bruta de sobra. O que segura é o Ofício, 30 para a lâmina e 31 para a cota.
- **Só as duas peças prontas encurtam**, e aí ninguém precisa mais do Ofício acima do 24 para terminar a história. Por isso as duas peças continuam por conta de quem joga.
- **Sem ferramentas de estelita como prêmio:** elas pedem nível 29 na perícia, e a história não passa de Corte 26, Pesca 26, Coleta 26 e Mineração 20. Quatro capítulos davam uma que quase ninguém podia usar ainda; agora dão barras de prata-lua, cedro, elixires e a vara de prata-lua. A troca não mudou o ritmo.

## Como a conta é feita

- Contratos, missões, confiança, fôlego, níveis e prêmios são os do jogo, num mundo em memória.
- O tempo de cada ação é de tabela, com a ferramenta e o nível do personagem. A viagem entra só como uma parte fixa do tempo conectado (`-aproveita`).
- O personagem sempre faz o que falta menos para avançar a história, aceita contratos da perícia que está treinando e faz o próprio equipamento.

## Limites

- **Aproveitamento:** na partida real de 25/12/2026, foram 5 h 12 de atividade em 7 h 57 (65%), mas o farm contínuo ficou perto de 100%. Como o fim da história é quase só farm, o valor real deve ficar entre as duas pontas.
- **Uma partida só** serviu de referência: 1.020 pinhos em 39 minutos, contra 44 pela tabela.
- Ninguém cai, perde desafio, compra no mercado ou se cansa. Pessoas de verdade tendem a demorar mais.
- No grupo, cada um coleta e fabrica o próprio material. Dividir as tarefas aceleraria.

## Para repetir

```
go run ./cmd/simular-historia
go run ./cmd/simular-historia -dias 120 -aproveita 0.95
go run ./cmd/simular-historia -dias 60 -minutos 240
go run ./cmd/simular-historia -minutos 60 -vitorias 0
go run ./cmd/simular-historia -csv
```
