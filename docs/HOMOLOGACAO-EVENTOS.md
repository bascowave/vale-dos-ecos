# Homologação dos eventos: Lobo Alfa e Invasão do Prado

> **Status histórico (01/01/2027):** roteiro histórico de homologação de eventos (`Lobo Alfa` e `Invasão do Prado`). As mecânicas e ferramentas conferidas abaixo (`EVENTOS=1`, `Reunir` de `30 s` e `10 s` em `internal/jogo/ocorrencias.go`, `internal/jogo/escala_eventos.go`, `cmd/relatorio-eventos` e `cmd/simular-eventos`) permanecem válidas no código atual (Go 1.27, VEP-v2.2, nível 50, 41 capítulos, 26 desafios); o balanceamento vigente adicionou o limite de `VITORIAS_INTEIRAS = 3` prêmios/dia por evento (`internal/jogo/premios.go`, PR `#106`) e `6` conquistas específicas de eventos quando `CONQUISTAS=1`. Veja as regras econômicas vigentes em [PROPOSTA-FOLEGO.md](PROPOSTA-FOLEGO.md) e as conquistas em [CONQUISTAS.md](CONQUISTAS.md). O texto original abaixo é preservado como registro histórico.

Roteiro para conferir num servidor separado, com contas fictícias. A chave `EVENTOS=1` liga tudo; sem ela, o jogo é o de sempre.

## Antes

0. Esta versão traz junto o login novo: siga antes [IMPLANTACAO-LOGIN.md](IMPLANTACAO-LOGIN.md).
1. Copie o banco. Ao ligar, quatro tabelas são criadas (`economia`, `ocorrencias`, `participacoes`, `recompensas`), mesmo com a chave desligada; nenhuma antiga muda.
2. Suba primeiro com `EVENTOS` desligado e confira o jogo comum. Uma mudança vale para todos: quem derruba chefe não o vê renascer num reinício, porque o tempo de volta passou a ser gravado.
3. Suba com `EVENTOS=1`. A primeira aparição do Lobo Alfa é de 10 a 20 min depois; as seguintes, de 45 a 75 min depois da última. A Invasão é às 13h e às 19h de Brasília (16h e 22h UTC).

## Conferir

| O quê | Como | Esperado |
|---|---|---|
| Agenda | botão Eventos (V) | horário local, contagem, requisito, prêmio |
| Participar | inscrever-se e ir até lá | cartão com fase, objetivo e tempo; área tracejada no chão |
| Contagem do Alfa | chegar antes da hora e clicar no Alfa, ou mandar o Eco | 30 s visíveis desde a primeira chegada; ninguém tira vida dele antes do fim, nem ele de ninguém |
| Quem só passa | atravessar a área sem se inscrever | não apanha, não conta, não recebe |
| Agente | passo `evento` em `executar_plano` | inscreve quando é anunciado, vai, luta e segue o plano |
| Assumir | tomar o controle no meio da luta | contribuição dividida entre os modos; menos de 90% num só vira Misto |
| Reinício | parar o servidor no meio da luta e ligar em até 10 min | volta ao começo da fase, com a contribuição de todos |
| Cofre cheio | ganhar sem espaço | itens em "Esperando espaço no cofre", em Eventos → Semana; entram sozinhos |
| Troca | 5 fragmentos, 60 de ouro e materiais | machado de ferro no cofre |
| Rankings | Perícias → Ranking | iguais aos de antes: evento não conta abate de chefe |

## Quem entra, e quando

Vale para os dois eventos e para quem joga na mão ou pelo Eco. Quem decide é o servidor.

| Momento | Regra |
|---|---|
| Anunciado ou com a área aberta | qualquer um se inscreve |
| Primeira pessoa inscrita na área | começa a contagem: 30 s no Alfa, 10 s na Invasão |
| Durante a contagem | dá para se inscrever e chegar. O chefe não pode ser ferido e não ataca. Se a área esvazia, a contagem zera |
| Fim da contagem | a luta começa com o chefe de vida cheia, já medida para quem está na área |
| Luta, chefe com mais de 50% da vida | inscrição nova aceita |
| Luta, chefe com 50% ou menos | só entra quem já estava inscrito; quem sai perde a vaga |
| Prêmio | critérios de sempre: presença, parte justa e participação mínima. Chegar no fim não rende |

Os 30 s do Alfa (`Reunir`, em `internal/jogo/ocorrencias.go`) cobrem a caminhada até lá: 10 s da vila e 26 s do lugar mais distante.

Um reinício durante a contagem, ou uma luta abandonada que recomeça, dá uma contagem nova e inteira. Uma luta ativa volta ativa.

## Acompanhar

`go run ./cmd/relatorio-eventos copia.db 14`, numa cópia do banco, mostra participação, vitórias, quedas, prêmios, peso no ouro do dia e se o portão da Fase 2 passa. "Pares a conferir" pede olhar humano: amigos e o próprio agente também jogam juntos.

`go run ./cmd/simular-eventos invasao_prado 1x5,3x5 4` repete o balanceamento em memória. Um time de níveis diferentes se escreve com `+`: `1x24+2x5`.

## Dificuldade por nível

Até o topo do nível recomendado (8 na Invasão, 12 no Alfa), nada muda. Acima dele, as regras de `internal/jogo/escala_eventos.go` valem assim:

- **Vida dos inimigos:** segue a média de quem entrou na luta. Quem chega no meio pode aumentar a vida do chefe, nunca diminuir.
- **Dano recebido:** segue o nível de quem apanha. Um nível 5 ao lado de um 38 apanha como sempre.
- **Participação:** o golpe mínimo por invasor e o dano sofrido são medidos pelo nível de cada um.
- **Prêmio:** não muda.

| Time | Invasão antes | Invasão agora | Alfa antes | Alfa agora |
|---|---|---|---|---|
| 1 de nível 24 | 205 s | 328 s | 70 s | 282 s |
| 2 de nível 24 | 183 s | 294 s | 68 s | 275 s |

Medido com a melhor arma e armadura do nível e 25 comidas por pessoa.

## Desligar e voltar atrás

- **Desligar:** reinicie com `EVENTOS=0`. A luta em curso não continua. Prêmios já ganhos ainda são pagos; pontos, fragmentos e títulos ficam guardados. Ao religar, o que ficou parado mais de 10 min é cancelado e a agenda segue.
- **Voltar à versão anterior:** antes, desligue os eventos e pare os planos que tenham os passos `evento` ou `trocar`, inclusive os guardados no grimório: a versão antiga não os conhece. O mesmo vale para o passo `entregar_parcial`. Contratos com uma parte já entregue precisam ser concluídos antes: a versão antiga ignora o que foi entregue e, ao salvar a ficha, apaga essa conta. Ela ignora as tabelas e os campos novos, e tudo reaparece ao atualizar de novo. Prêmios pendentes esperam a volta.
