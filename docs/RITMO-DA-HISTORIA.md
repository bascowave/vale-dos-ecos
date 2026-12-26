# Ritmo da história

Medição de 26/12/2026 com `go run ./cmd/simular-historia`: em que dia cada perfil termina cada um dos 26 capítulos, e o que o segura entre um e outro.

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
| 7 | 22 | 10–13 | 12–13 |
| 14 | 24 | 15–17 | 16–18 |
| 30 | 24 | 17–22 | 20–23 |
| 60 | 24 | 22–23 | 23–24 |

- **Quem joga sozinho termina no máximo 24:** `atalaia 4` e `abrigo 4` pedem chefes, que o simulador só libera para grupo.
- **O agente** faz metade da história no primeiro dia e esgota a que pode fazer entre os dias 12 e 13.
- **O humano** fica de 10 a 15 dias sem terminar nada depois do capítulo 17, até Corte 19 ou Mineração 20. Mais adiante há outra espera, de mais de 20 dias, até `salina 3`.
- **Cooperar quase não acelera:** o grupo ajuda no Combate, e o que segura a história são as perícias de coleta e o Ofício.
- **Os eventos também não:** sem nenhuma vitória cheia, o humano termina 19 capítulos em 30 dias, em vez de 17 (com 65% de atividade): sobra tempo para coletar. A vitória só paga Combate, que já sobra.
- **Repetição:** de 60% a 80% do tempo do humano, e mais de 90% do agente, é treino para liberar o próximo capítulo.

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
go run ./cmd/simular-historia -dias 60 -aproveita 0.95
go run ./cmd/simular-historia -minutos 60 -vitorias 0
go run ./cmd/simular-historia -csv
```
