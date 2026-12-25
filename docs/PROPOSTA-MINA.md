# Mina Congelada, a terceira masmorra

Última das três masmorras, de 25/12/2026. Desligada por padrão: `MASMORRAS=1` abre a Mina, o [Covil das Raízes](PROPOSTA-COVIL.md) e o [Cofre das Cinzas](PROPOSTA-COFRE.md). As regras de grupo, sala, companheiros, queda, limite de 2 prêmios por dia e níveis são as mesmas do Covil. Aqui está só o que é próprio da Mina.

![Poses da Lanterneira de Gelo](../arte/mina/lanterneira-previa.png)

## Em resumo

- **Onde:** no paredão a oeste das Minas Altas. Os Picos do Inverno, onde o gelo faria mais sentido, são perigosos demais para quem tem o nível 16 do Normal.
- **Para quem:** 1 a 5 no time, com bots nas vagas livres.
- **Prêmio:** recursos e experiência, mais 10% de experiência por outra pessoa no time. Não dá ouro nem equipamento.
- **Duração:** cerca de 4 minutos no nível mínimo.

| Dificuldade | Combate | Recursos | Experiência | O que muda na luta |
|---|---|---|---|---|
| Normal | 16 | 6 barras de aço, 10 pratas-lua brutas, 3 núcleos de golem | 3.000 | a luta descrita abaixo |
| Difícil | 24 | 10 barras de prata-lua, 10 paus-brasa, 6 núcleos de golem, 4 estelitas brutas | 6.000 | mais vida e ataque, o gelo racha uma vez a mais, 15% menos espera |
| Pesadelo | 34 | 8 barras de estelita, 10 cedros-brancos, 4 núcleos de gelo, 4 peles brancas, 4 carapaças | 12.000 | mais vida e ataque, o gelo racha uma vez a mais, 30% menos espera |

São os materiais que as peças de cada etapa pedem. Vendidos na loja, rendem menos que o ouro do Cofre: ganha mais quem forja. Um teste garante isso.

## Quem é ela

*Proposta de história, ainda sem a aprovação de quem cuida do jogo.*

Quando o rei levou o badalo aos picos, os golens saíram das Minas Altas pela galeria velha. **Zulmira** era lanterneira: foi na frente, acendendo os lampiões, e ficou para trás com um pedido do rei: manter a luz acesa para a volta. Ninguém voltou. O inverno desceu pela mesma galeria e a cobriu de gelo. O gesto ficou, e é a **Lanterneira de Gelo**, que ainda guarda a luz de quem não voltou.

Segue a regra da história: não há vilã, e a chefe cumpre uma promessa. O nome Zulmira é para quem juntar as pistas; o jogo mostra só "Lanterneira de Gelo".

## A luta

1. **O turno** (100% a 65% da vida). O gelo racha **em xadrez**: metade da sala, depois a outra metade. O lugar seguro é onde acabou de rachar. A **avalanche** atravessa a sala e deixa duas passagens, sempre a até 3 passos.
2. **O apagão** (65% a 30%). Tudo se apaga por 13 s, menos um lampião, que muda de lugar no meio do caminho. Longe da luz, o frio fere a cada segundo; há 2,8 s para chegar a ela. Com **todos na luz no fim**, a lanterna dela racha por 5 s e ela recebe **60% mais dano**. Se faltar alguém, ela recupera 4% da vida.
3. **A última subida** (30% a 0). Os golpes da primeira fase, com o xadrez mais rápido.

## Medidas

Vitórias em 20 lutas por caso, no motor do jogo, com uma pessoa no nível mínimo e bots nas outras vagas ("atenta" percebe 85% dos avisos; "distraída", 50%). A coluna é o tamanho do time. Com 20 lutas, diferenças de uns 20 pontos podem ser acaso:

| Dificuldade | Pessoa | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|---|
| Normal, 16 | distraída | 5% | 50% | 55% | 90% | 95% |
| Normal, 16 | atenta | 100% | 100% | 100% | 100% | 100% |
| Difícil, 24 | distraída | 35% | 70% | 65% | 85% | 80% |
| Difícil, 24 | atenta | 100% | 95% | 100% | 100% | 90% |
| Pesadelo, 34 | distraída | 0% | 45% | 70% | 85% | 95% |
| Pesadelo, 34 | atenta | 90% | 95% | 100% | 90% | 95% |

São robôs, não pessoas: os números servem de ponto de partida, e a quantidade de recursos ainda precisa ser vista com gente jogando.

Para medir de novo: `COVIL_QUAL=mina COVIL_MEDIR=20 go test ./internal/jogo -run MasmorraMedicao -v`.

## Onde está no código

- `internal/jogo/mina.go`: a luta. `covil.go` guarda o que é comum às chefes, e `masmorra.go`, a lista `MASMORRAS`.
- `web/covil.js`: tela das três masmorras.
- `arte/mina/lanterneira.mjs` desenha a chefe; `python arte/mina/montar.py` gera a folha do jogo.
