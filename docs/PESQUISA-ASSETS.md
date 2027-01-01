# Pesquisa de arte 2D gratuita

> **Status histórico (01/01/2027):** levantamento exploratório de 24/12/2026 (fase pré-Go, citando `src/servidor.ts`, `src/conteudo.ts`, `src/mapa.ts` e `src/wiki.ts`). Nenhum dos pacotes externos listados abaixo foi adotado: o projeto optou por **arte 100% original** (`arte/` e `web/arte/`, com scripts próprios, recoloração GPU WebGL em `web/gpu_paleta.js`, sprites oversize e `corDetalhe`) e migrou o backend para **Go 1.27** (PR `#3`, com `web/embed.go` e lista fechada `PUBLICOS` em `internal/transporte/servidor.go`). Veja a documentação visual vigente em [DESIGN-SYSTEM.md](DESIGN-SYSTEM.md) e [../README.md](../README.md). O texto original abaixo é preservado como registro histórico.

Levantamento de 24/12/2026, feito nas páginas dos autores. Nenhum pacote foi baixado: conteúdo e estilo foram avaliados pelas descrições e imagens de prévia. Confira a licença de novo no dia de baixar e guarde o arquivo de licença junto da arte. Isto não é parecer jurídico.

## O filtro que mais elimina

O repositório é **público** e o projeto tem licença dupla (AGPL-3.0 e comercial). Pôr um PNG em `web/` entrega o arquivo a qualquer pessoa que clone o projeto. Por isso, "pode usar em jogo comercial, mas não pode redistribuir" **não serve para o repositório**, mesmo sendo grátis. Servem:

- **CC0:** sem condição nenhuma. É a preferida.
- **CC BY:** serve, com crédito visível e indicação de que houve mudança.

## Os links enviados

| Pacote | Grátis? | Licença | Veredito |
|---|---|---|---|
| [0x72 DungeonTileset II](https://0x72.itch.io/dungeontileset-ii) | Tudo | CC0 | **Usar.** 16×16, igual ao jogo |
| [Shikashi's Fantasy Icons](https://shikashipx.itch.io/shikashis-fantasy-icons-pack) | Tudo (284 ícones) | CC BY 4.0; creditar "Matt Firth (shikashipx)" e "game-icons.net" | **Pode usar.** É 32×32: melhor em painéis do que no mapa |
| [Tiny RPG 01](https://zerie.itch.io/tiny-rpg-character-asset-pack) | Só Soldier e Orc; os 22 custam US$ 2,50 | Uso comercial sim; redistribuir não | Só com autorização |
| [Tiny RPG 02](https://zerie.itch.io/tiny-rpg-character-asset-pack-02) | Só Demon_A e Blood Monster_A; os 20 custam US$ 2,50 | Igual à do 01 | Não: demônios contrariam a lore |
| [Raven Fantasy Icons](https://clockworkraven.itch.io/raven-fantasy-icons) | Parte; o completo custa US$ 21 | Uso comercial sim; distribuir os arquivos não | Só com autorização |
| [Pixel_Poem Dungeon](https://pixel-poem.itch.io/dungeon-assetpuck) | Versão antiga; a nova custa US$ 2,75 | Uso comercial sim; redistribuir não | Dispensável: o 0x72 cobre |
| [BDragon1727 Health Bar](https://bdragon1727.itch.io/basic-pixel-health-bar-and-scroll-bar) | Sim, para jogo não comercial | Jogo comercial pede contribuição de qualquer valor; redistribuir não | Não |
| [Mystic Woods](https://game-endeavor.itch.io/mystic-woods) | Versão grátis | **Só não comercial**; a comercial custa US$ 3,99; redistribuir não | Não |
| [32rogues](https://sethbb.itch.io/32rogues) | Tudo | Proíbe uso "in conjunction with" projetos de IA generativa; redistribuir não | **Não.** O jogo existe para agentes de IA |

## Outros que encontrei

| Pacote | Licença | Para quê |
|---|---|---|
| [Tiny Creatures](https://opengameart.org/content/tiny-creatures), de Clint Bellanger | CC0 | 180 bichos e monstros 16×16, sem animação, como os nossos. **A melhor fonte de criaturas** |
| [Kenney Tiny Town](https://kenney.nl/assets/tiny-town) e [Tiny Dungeon](https://kenney.nl/assets/tiny-dungeon) | CC0 | Construções, cercas, trilhos de mina, objetos |
| [Ninja Adventure](https://pixel-boy.itch.io/ninja-adventure-asset-pack) | CC0 | Efeitos visuais, chefes animados, cenários e também **37 músicas e mais de 100 sons**. Evitar os ninjas |
| [Puny World](https://merchant-shade.itch.io/16x16-puny-world) | CC0 | Árvores, desníveis, água animada |
| [DungeonTileset II Extended](https://nijikokun.itch.io/dungeontileset-ii-extended) | CC0 | Escadas, tochas, portas e placas que completam o 0x72 |
| [Pixel Magic Effects](https://foozlecc.itch.io/pixel-magic-sprite-effects), da Foozle | CC0 | 10 efeitos 32×32: fogo, água, terra, vento, explosão |
| [Free Pixel Effects Pack](https://opengameart.org/content/free-pixel-effects-pack), da CodeManu | CC0 | 20 efeitos 100×100, para chefes |
| [496 ícones de RPG](https://opengameart.org/content/496-pixel-art-icons-for-medievalfantasy-rpg) | CC0 | Alternativa livre ao Raven |
| [Eman Quest](https://opengameart.org/content/forest-and-dungeon-tilesets-from-eman-quest) | CC0 | Floresta de gelo e lava |
| Superdark: [Enchanted Forest](https://superdark.itch.io/enchanted-forest-characters) e [NPCs](https://superdark.itch.io/16x16-free-npc-pack) | "Use como quiser", sem licença formal | Muito bons, no estilo do 0x72. **Pedir ao autor que confirme CC0** |

Descartado: [Ulerinn Forest](https://ulerinn.itch.io/free-forest-tilesets), que diz ser CC0 e, na mesma página, proíbe redistribuir. As [peças do Dungeon Crawl](https://opengameart.org/content/dungeon-crawl-32x32-tiles-supplemental) são CC0, mas 32×32 e de outro estilo.

## Onde cada coisa entra no vale

Propostas; nada disto existe no jogo. Lobos, goblins, golens, esqueletos e os dois chefes ficam com a arte atual, que tem identidade própria.

| Lugar | Criaturas novas | Cenário novo |
|---|---|---|
| Prado das Ervas | abelha, coelho | cercas caídas, restos de lavoura |
| Pinheiral | cervo, esquilo | tocos, pilhas de lenha |
| Bosque Antigo | urso, coruja | árvores maiores, cogumelos |
| Brejo Sussurrante | cobra, crocodilo | água animada, juncos |
| Pedreira e Minas Altas | morcego | trilhos, escoras, tochas |
| Ruínas de Cinza | nenhuma: a guarda basta | colunas, portas, grades e estandartes do 0x72 |
| Costa Partida | gaivota ou outra ave | destroços |
| Picos do Inverno | urso-branco | pinheiros nevados |

**Fora da lore:** demônios, ninjas, magos de chapéu e dragões. A regra é não haver mal sobrenatural nem vilão puro.

**Armaduras e personagens:** manter os nossos. O personagem é montado por camadas (corpo, cabelo, barba, roupa, armadura), e um boneco pronto de pacote perderia essa personalização. Pacotes servem de referência para elmos e escudos, que hoje não existem.

**Mapas diferentes:** o maior ganho contra a repetição é um interior, como as Minas Altas por dentro, com o 0x72. Exige suporte a mais de um mapa no servidor; o cenário novo da tabela não exige.

## Como implementar

1. **Base.** Pasta `web/arte/`, uma folha PNG por tema e um arquivo que diz onde está cada peça. Em `src/servidor.ts`, incluir `.png` em `TIPOS`, as folhas em `PUBLICOS` e também no cálculo de `VERSAO`, que hoje só olha html, js e css.
2. **Mesma tinta.** Trocar o contorno dos pacotes pelo nosso (`#2a1b33`) e aproximar as cores da paleta, para não parecer colagem.
3. **Créditos.** `web/arte/CREDITOS.md` com autor, link, licença e mudanças; citar em `NOTICE` e na tela de créditos do jogo, inclusive os CC0, por gentileza.
4. **Primeira leva: cenário.** Objetos por região, usando o sorteio de `DETALHES` em `web/pintura.js`. Não muda regra nem equilíbrio.
5. **Segunda leva: efeitos.** Golpe, veneno e pancada dos chefes. O tocador de quadros já existe em `web/animacao.js`, hoje só para criaturas.
6. **Terceira leva: criaturas.** Cada uma precisa de atributos e saque (`src/conteudo.ts`), lugar (`src/mapa.ts`), texto (`src/wiki.ts`) e equilíbrio. Começar por morcego, cobra e urso.
7. **Depois:** interior das Minas, som e música.
