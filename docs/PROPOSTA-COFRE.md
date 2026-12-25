# Cofre das Cinzas, a segunda masmorra

Etapa 3 das masmorras, de 25/12/2026. Desligada por padrão: `MASMORRAS=1` abre o Cofre e o [Covil das Raízes](PROPOSTA-COVIL.md). As regras de grupo, sala, companheiros, queda, limite de 2 prêmios por dia e níveis são as mesmas do Covil. Aqui está só o que é próprio do Cofre.

![Poses da Contadora de Cinzas](../arte/cofre/contadora-previa.png)

## Em resumo

- **Onde:** no muro a noroeste das Ruínas de Cinza.
- **Para quem:** 1 a 5 no time, com bots nas vagas livres.
- **Prêmio:** ouro e experiência, mais 10% de experiência por outra pessoa no time. Não dá equipamento.
- **Duração:** 4 a 6 minutos no nível mínimo.

| Dificuldade | Combate | Ouro | Experiência | O que muda na luta |
|---|---|---|---|---|
| Normal | 16 | 600 | 3.000 | a luta descrita abaixo |
| Difícil | 24 | 1.200 | 6.000 | 1,5 vez a vida, mais ataque, uma moeda a mais por vez, 15% menos espera |
| Pesadelo | 34 | 2.400 | 12.000 | 2,1 vezes a vida, mais ataque, uma moeda a mais por vez, 30% menos espera |

## Quem é ela

*Proposta de história, ainda sem a aprovação de quem cuida do jogo.*

Eulália era a tesoureira de Toada. Na quinta das Sete Noites, enquanto a cidade fugia, ela se trancou no cofre para separar o que era de cada um e devolver tudo quando o fogo passasse. Os donos nunca voltaram. O gesto de contar ficou, e é a **Contadora de Cinzas**, que não protege o ouro de ninguém: só não entrega a conta sem conferir.

Segue a regra da história: não há vilão, e a chefe cumpre uma promessa. O nome Eulália é para quem juntar as pistas; o jogo mostra só "Contadora de Cinzas".

## A luta

1. **A conta** (100% a 65% da vida). O fogo queima quatro faixas da sala, uma por vez. A ordem é sorteada no começo e **se repete a luta inteira**: quem decora sabe para onde ir. A **moeda em brasa** marca uma pessoa por 4 s e cai onde ela estiver: afaste-se dos colegas e saia do lugar.
2. **A balança** (65% a 30%). Ela se fecha e não recebe dano. Surgem até três pratos no chão, um por pessoa de pé, e todos precisam ficar ocupados ao mesmo tempo por 1,5 s, em até 11 s. Se der certo, a porta do peito abre por 5 s e ela recebe **60% mais dano**. Se não, ela bate em todos e recupera 4% da vida.
3. **A sétima noite** (30% a 0). A mesma ordem do fogo, mais rápida.

Os bots sempre atendem aos pratos: a luta nunca trava por causa deles.

## Medidas

Vitórias em 20 lutas por caso, no motor do jogo, com uma pessoa no nível mínimo e bots nas outras vagas ("atenta" percebe 85% dos avisos; "distraída", 50%). A coluna é o tamanho do time. Com 20 lutas, diferenças de uns 20 pontos podem ser acaso:

| Dificuldade | Pessoa | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|---|
| Normal, 16 | distraída | 5% | 45% | 65% | 60% | 70% |
| Normal, 16 | atenta | 75% | 100% | 95% | 100% | 95% |
| Difícil, 24 | distraída | 55% | 75% | 75% | 30% | 55% |
| Difícil, 24 | atenta | 100% | 100% | 90% | 80% | 85% |
| Pesadelo, 34 | distraída | 5% | 50% | 75% | 65% | 65% |
| Pesadelo, 34 | atenta | 90% | 100% | 100% | 75% | 90% |

São robôs, não pessoas: os números servem de ponto de partida, e o valor do ouro ainda precisa ser visto com gente jogando.

Para medir de novo: `COVIL_QUAL=cofre COVIL_MEDIR=20 go test ./internal/jogo -run MasmorraMedicao -v`. Sem `COVIL_QUAL`, mede o Covil; com `mina`, a [Mina Congelada](PROPOSTA-MINA.md).

## Onde está no código

- `internal/jogo/cofre.go`: a luta. `covil.go` guarda o que é comum às chefes, e `masmorra.go`, a lista `MASMORRAS` com entrada, dificuldades e prêmio de cada uma.
- `web/covil.js`: tela das masmorras.
- `arte/cofre/contadora.mjs` desenha a chefe; `python arte/cofre/montar.py` gera a folha do jogo.
