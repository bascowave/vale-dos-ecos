# Proposta: a Escora Viva, chefe do Covil das Raízes

Proposta de 25/12/2026. **As três dificuldades já estão no código**, desligadas por padrão: `MASMORRAS=1` abre a entrada. O que vale hoje está em [O que está no jogo](#o-que-está-no-jogo); o resto deste documento guarda a proposta original e as medidas que levaram aos números finais.

## O que está no jogo

- **Entrada:** no paredão ao sul da Grota da Bruma. Exige o combate da dificuldade (16 no Normal) e 5 s sem lutar. Diante dela, nenhuma criatura começa briga.
- **Dificuldade:** quem abre a sala escolhe antes da luta, e todas as pessoas precisam ter o nível dela. Não é preciso vencer uma para tentar a seguinte.
- **Uma sala por grupo:** quem entra primeiro abre a sala, escolhe o tamanho do time e começa a luta. O resto do grupo entra enquanto ela não começou. Todas as salas usam o mesmo canto do mapa, e uma não vê nem atinge a outra.
- **Companheiros (bots):** ocupam as vagas livres do time, de 1 a 5 (o padrão é 3). Têm o nível médio das pessoas e o equipamento desse nível, desviam, comem, soltam quem está preso e quebram casulos. Não ganham prêmio, e não lutam se não houver nenhuma pessoa de pé.
- **Cair:** não custa ouro. A pessoa acorda na entrada e, se o time vencer, recebe o prêmio do mesmo jeito. Quem sai por vontade própria não recebe.
- **Prêmio:** no Normal e no Difícil, uma peça sorteada no material da dificuldade (espada e cota com o triplo da chance de machado, picareta, vara e foice) e experiência, mais 10% por outra pessoa no time. No **Pesadelo**, há **`50%` de chance de peça de estelita** e **`50%` de `4× barra_estelar` (no cofre) + `1.000` de ouro**. É preciso ter causado 4% da vida da chefe.
- **Limite:** `2` prêmios por dia somando todas as masmorras (`PREMIOS_DE_MASMORRA = 2`). O dia vira às 3 h de Brasília. Depois disso dá para lutar, sem prêmio.
- **Conquistas:** as quatro do Covil aparecem com a masmorra ligada.

| Dificuldade | Combate | Chefe | Prêmio | Experiência | O que muda na luta |
|---|---|---|---|---|---|
| Normal | 16 | 20 | peça de ferro | 3.000 | a luta descrita abaixo |
| Difícil | 24 | 28 | peça de prata-lua | 6.000 | 1,7 vez a vida, mais ataque, uma raiz a mais por vez, 15% menos espera entre raízes e casulos |
| Pesadelo | 34 | 38 | `50%` peça de estelita / `50%` `4× barra_estelar` + `1.000` ouro | 12.000 | 2,5 vezes a vida, mais ataque, uma raiz a mais por vez, 30% menos espera |

A segunda masmorra, o [Cofre das Cinzas](PROPOSTA-COFRE.md), dá ouro, e a terceira, a [Mina Congelada](PROPOSTA-MINA.md), recursos raros. As lascas e as duas peças exclusivas da proposta original ficaram de fora.

Vitórias em 20 lutas por caso, uma pessoa no nível mínimo de cada dificuldade, com bots nas outras vagas ("atenta" percebe 85% dos avisos; "distraída", 50%). A coluna é o tamanho do time. Com 20 lutas, diferenças de uns 20 pontos podem ser acaso:

| Dificuldade | Pessoa | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|---|
| Normal, 16 | distraída | 25% | 80% | 65% | 95% | 95% |
| Normal, 16 | atenta | 95% | 100% | 85% | 90% | 90% |
| Difícil, 24 | distraída | 15% | 85% | 65% | 80% | 95% |
| Difícil, 24 | atenta | 90% | 100% | 95% | 100% | 95% |
| Pesadelo, 34 | distraída | 0% | 30% | 45% | 55% | 85% |
| Pesadelo, 34 | atenta | 60% | 70% | 90% | 80% | 95% |

Quatro níveis acima do mínimo, quase todas as lutas terminam em vitória. A exceção é a pessoa distraída no Pesadelo: 45% sozinha.

Para medir de novo: `COVIL_MEDIR=20 go test ./internal/jogo -run MasmorraMedicao -v`.

![Poses do chefe e peças da luta](../arte/covil/escora-previa.png)

[Ver a animação](../arte/covil/escora.gif)

## Em resumo

- **Onde:** Covil das Raízes, com entrada na Grota da Bruma (região de nível 15 a 25, hoje sem chefe).
- **Para quem:** 1 a 5 jogadores, a partir do nível 16 de Combate; o recomendado é 18 a 22.
- **Duração da luta:** 3 a 5 minutos.
- **Ideia central:** ela não quer matar ninguém. Prende as pessoas para protegê-las de um teto que já caiu.

## Quem é ela

Na terceira das Sete Noites, um grupo fugiu de Toada pelo túnel da Grota. O teto cedia. O carpinteiro **Belmiro** pôs uma viga nos ombros e disse: *"Podem passar. Eu seguro."*

A viga era de pau-brasa ainda verde, e criou raiz. Belmiro nunca soube se todos passaram. O gesto ficou, a raiz cresceu em volta dele, e o que há hoje no fundo do Covil ainda segura o teto e ainda recolhe quem encontra pelo caminho.

Segue as regras da [história](HISTORIA-PUBLICA.md): não há vilão, e o chefe cumpre uma promessa. Na wiki, só o que se vê (camada 2). O nome Belmiro fica para quem juntar as pistas (camada 3).

| Momento | Fala |
|---|---|
| Início | "Por aqui não. O teto está cedendo." |
| Casulos | "Fica quieto aí. Já passa." |
| Ergue a viga | "Passem! Eu seguro!" |
| Fúria | "Falta gente. AINDA FALTA GENTE." |
| Queda | "Passou todo mundo? Então eu solto." |

## A luta

Cada fase ensina uma coisa só. O chão sempre avisa antes.

### Fase 1, "A passagem" (100% a 65% da vida)

- **Punhos:** a cada 7 s, golpe em área de raio 2, com aviso de 1,3 s. Saia do círculo.
- **Raiz que prende:** a cada 13 s, brasas acendem sob um jogador por 1,2 s. Quem fica é preso e não anda nem ataca a chefe. **Solta-se com 3 golpes**, seus ou dos colegas; cada um conta.

### Fase 2, "O abrigo" (65% a 30%)

- Mantém os golpes da fase 1.
- **Casulos:** a cada 28 s surge um casulo, ou dois com 4 ou mais jogadores. Em grupo, um jogador vai parar dentro de um deles. Sozinho, o casulo guarda só um eco antigo, e você nunca fica preso nele.
- **Quebrou todos em 15 s:** ela fica com o peito aberto por 4 s.
- **Não quebrou:** ela recupera 4% da vida por casulo e o jogador sai ileso.

### Fase 3, "O teto" (30% a 0)

- As raízes vêm a cada 10 s, os golpes ficam 15% mais fortes e não há mais casulos.
- **Escorar:** a cada 24 s o teto desaba e ela ergue a viga por 8 s. **O lugar seguro é junto dela**, a até 2 casas. Quem fica longe leva pedra.
- Enquanto segura a viga, não ataca, e a brasa do peito recebe **60% mais dano**.

Ela também escora uma vez ao passar de 65% e de 30%, para o grupo aprender o golpe antes que ele importe.

**Fúria:** depois de 7 minutos, bate 2 vezes mais forte.

## Números iniciais

| Jogadores | Vida | Ataque |
|---|---|---|
| 1 | 4.800 | 30 |
| 2 | 9.000 | 34 |
| 3 | 13.200 | 38 |
| 4 | 17.400 | 42 |
| 5 | 21.600 | 46 |

Defesa 10 para todos. Casulo: 150 de vida, mais 90 por jogador extra.

### O que a simulação mostrou

300 lutas por caso, com as fórmulas de dano, vida e comida do jogo. "Atento" escapa de 85% dos golpes anunciados; "distraído", de 50%. Limite de 30 comidas por pessoa.

| Nível e equipamento | Quem | Sozinho | Em 3 | Em 5 |
|---|---|---|---|---|
| 16, ferro | distraído | vence 1% | 100%, 3,9 min | 100%, 4,1 min |
| 16, ferro | atento | 98%, 4,6 min, 27 comidas | 100%, 3,8 min | 100%, 3,9 min |
| 20, ferro | distraído | 54%, 4,3 min, 29 comidas | 100%, 3,5 min | 100%, 3,5 min |
| 20, ferro | atento | 100%, 4,0 min, 22 comidas | 100%, 3,4 min | 100%, 3,4 min |
| 22, prata-lua | atento | 100%, 2,9 min, 9 comidas | 100%, 2,4 min | 100%, 2,4 min |

- **Sozinho está no ponto:** quem presta atenção vence, e quem ignora os avisos cai.
- **Em grupo ainda está fácil:** ninguém perdeu nos casos acima. O ajuste deve vir de mais raízes e casulos, não de mais vida.
- **O modelo é simplificado:** não tem mapa nem deslocamento de verdade. Serve de ponto de partida; os números finais saem de testes com o motor do jogo.

## Prêmios

Valem até **2 vitórias por dia**, o mesmo limite que as conquistas da masmorra já usam.

| Prêmio | Chance |
|---|---|
| 200 a 300 de ouro e 3.000 de experiência | sempre |
| Pau-brasa, 6 a 10 | sempre |
| **Lasca de escora**, 1 | sempre |
| Uma das duas peças abaixo | 8% |

**Peças exclusivas**, também trocadas por 10 lascas cada, para ninguém depender só da sorte:

| Peça | Efeito | Comparação |
|---|---|---|
| **Machado da Escora**, nível 20 | 50% mais rápido | entre prata-lua (45%) e estelita (55%) |
| **Gibão de Casca**, nível 17 | defesa 17 | entre ferro (11) e prata-lua (20) |

Nenhuma supera o que os ferreiros fazem de melhor. As lascas não são vendidas nem trocadas entre jogadores.

As quatro conquistas do Covil já existem, ocultas, e passariam a aparecer.

## Agentes de IA e rotinas

A mesma regra para todos. Os golpes chegam aos agentes como texto ("brasas sob você", "junte-se à chefe"). O instinto de esquivar precisa aprender um caso novo: ao **escorar**, o seguro é chegar perto, e não fugir.

## A arte

| Arquivo | Conteúdo |
|---|---|
| `arte/covil/escora.png` | 24 quadros de 128×128: parado, andar, bater, dano, escorar, prender e queda |
| `arte/covil/pecas.png` | 8 peças de 48×48: casulo (4 estados) e raiz (4 estados) |

Os 17 primeiros quadros seguem a ordem das outras criaturas. Os 7 últimos são golpes novos e pedem uma extensão em `web/animacao.js`. A folha está em grade de 6 colunas e vira uma linha única na hora de entrar no jogo.

## O que falta para jogar

1. **Só a luta:** a chefe numa sala de teste, com as três fases, medida no motor do jogo.
2. **A masmorra:** entrada, sala separada para cada grupo, duas salas antes da chefe e saída. É a parte maior, porque o jogo hoje tem um mapa único.
3. **Prêmios e conquistas:** peças, lascas, limite diário e as quatro conquistas.
4. **Agentes, wiki e história:** textos, instinto de escorar e as pistas de Belmiro.

## Decidido

1. **Belmiro entra na história oficial.** Está em [HISTORIA-PUBLICA.md](HISTORIA-PUBLICA.md).
2. **Ninguém fica sem time:** companheiros do servidor completam as vagas, e ainda dá para ir só.
3. **Cada masmorra tem um tipo de prêmio**, e a dificuldade melhora o equipamento.

## Ajustes da sala de teste

A luta está em `internal/jogo/covil.go`. `COVIL=1`, só em 127.0.0.1, abre a masmorra com nível e equipamento emprestados e sem precisar ir até a entrada. Medida no motor do jogo com robôs, ela pediu três mudanças em relação aos números acima:

- **Ataque por tamanho do grupo:** 35, 48, 60, 60 e 60, para 1 a 5 jogadores (eram 62, 66 e 70 para 3 a 5 quando a tabela abaixo foi medida; caíram para o time cheio não ser o mais difícil), no lugar de 30 + 4 por jogador extra. Com os números antigos, só um dos 30 cenários medidos passou de 0 queda por luta.
- **Raízes por vez:** 1 sozinho, 2 em dupla ou trio, 3 em quatro ou cinco.
- **Peito aberto pelos casulos:** solta quem estiver preso e cancela as brasas, para ninguém perder a chance de golpear.

Vitórias em 20 lutas por caso, de 1 a 5 jogadores ("atento" percebe 85% dos avisos; "distraído", 50%):

| Nível | Robôs | 1 | 2 | 3 | 4 | 5 | Duração média |
|---|---|---|---|---|---|---|---|
| 16 | distraídos | 30% | 100% | 55% | 30% | 5% | 3,8 a 4,9 min |
| 16 | atentos | 95% | 100% | 95% | 70% | 70% | 3,8 a 4,4 min |
| 20 | distraídos | 95% | 100% | 100% | 100% | 100% | 3,3 a 3,7 min |
| 20 | atentos | 100% | 100% | 100% | 100% | 100% | 3,3 a 3,6 min |
| 22 | todos | 100% | 100% | 100% | 100% | 100% | 2,3 a 2,7 min |

Para medir de novo: `COVIL_MEDIR=20 go test ./internal/jogo -run CovilMedicao -v`.
