# Design system

Interface escura e quente, em roxo-ameixa, sobre um mundo de pixel art. Duas cores carregam o sentido do jogo: **dourado é a pessoa, verde-água é o agente de IA**. Todo o resto serve a essa leitura.

## As regras que não mudam

1. `humano` marca o que é da pessoa; `eco` marca o que é do agente. Não troque nem use como enfeite. São duas exceções: o foco do teclado, que também é `eco`, e o **eco da terra**, um gesto que se repete sem ninguém. No mundo, ele é verde-água **translúcido**, como na introdução. O agente se distingue pelas ondas no chão. É assim que um recurso esgotado volta: o eco sobe do chão e o corpo aparece em seguida, em 1,6 s (`desenharVolta`, em `web/pintura.js`). Já dá para colher desde o começo.
2. A cor nunca informa sozinha. Junte uma palavra, um ícone ou uma forma.
3. Tudo tem contorno em `tinta` (`#2a1b33`): sprites, molduras e letras sobre o mundo. Não use preto puro.
4. Pixels ficam inteiros. Amplie a arte só por 2x, 3x e assim por diante, com `image-rendering: pixelated`.

## Cores

- **Superfícies**, da mais funda à mais alta: `tinta`, `fundo-solido`, `alto`. Sobre a cena do jogo use `fundo`, que é translúcido.
- **Texto**: `texto` para ler e `fraco` para apoio. Os dois passam de 4,5:1 nas três superfícies.
- **Bordas**: `linha` para dividir e `borda-campo` para campos. `linha` tem contraste baixo de propósito e não pode ser o único sinal de um controle.
- **Estados**: `perigo` para texto de erro, `perigo-fundo` com branco para confirmar ou avisar queda de rede, `vida` só como preenchimento.
- **Sobre `humano` e `eco`** o texto é sempre `tinta`.
- **No mundo**: `sinal-`, `rotulo-`, `balao-`, `barra-` e `ponto-` são desenhados no canvas.
- **`chao-`** é o terreno, sempre em sombra, base e luz. **`arte-`** é a paleta de cenário e itens. **`obra-`** é a das construções.
- **`pele-`, `cabelo-`, `olhos-`, `roupa-`, `calca-` e `detalhe-`** são as opções do criador de personagem (10 campos empacotados em 5 bytes no `vep-v2.2`, incluindo tingimento duplo com `corDetalhe`, botão *Manter cores*, apelidos e link compartilhável `#visual=...`).

> **Atualização (01/01/2027):** os novos módulos e componentes de interface já estão integrados no cliente — portal de entrada pública com passeio ao vivo (`web/vitrine.js`, `#133`), Eco guiado (`web/jornada.js`, `web/evolucao.js`, `web/planos.js`, `web/comparar.js`, `#evolucao`, `#objetivo`, `#painel-pe`, `#129`), barra de fôlego na ficha (`#f-folego`), recoloração GPU WebGL (`web/gpu_paleta.js`, `#137`), mapa em blocos sob demanda (`web/blocos_mapa.js`, `#138`) e medidor de desempenho `?debug=true` (`web/medidor.js`, `#137`).

O jogo só tem tema escuro.

### O que é variável no código

Em `web/estilo.css` existem como variável: `tinta`, `fundo`, `fundo-solido`, `alto`, `linha`, `texto`, `fraco`, `humano`, `eco`, `perigo`, `vida`, `borda-campo` e `xp`. As demais cores são valores escritos direto no CSS ou no JavaScript, e os nomes delas foram dados neste documento.

A wiki tem variáveis próprias em `web/wiki.css`: lá `humano` se chama `--ouro`, `--fundo` é opaco e `--perigo` é `#ff9f8a` (neste documento, `perigo-wiki`).

## Tipografia

| Família no CSS | Fonte | Onde |
| --- | --- | --- |
| `Titulo` | Pixelify Sans, 500 e 700 | Nome do jogo, títulos de janela e de painel |
| `Texto` | Alegreya Sans, 400 e 700 | Todo o resto, inclusive títulos da wiki |

- Abaixo de uns 34px, use `Titulo` com peso 500. No 700 os vãos do "e" e do "c" fecham, e "Eco" parece "Eoo". A marca da wiki, em 24px, é a exceção.
- Desligue as ligaturas em `Titulo`.
- Na wiki, a fonte pixelada fica só na marca: o C se confunde com O nos nomes do vale.
- Números que mudam usam `tabular-nums`.
- O tamanho padrão é 16px. Listas usam 15px e nada passa abaixo de 10,5px.

## Forma e espaço

- **Moldura**: borda de 2px em `tinta`, linha interna `moldura` e `raio-5`. É a assinatura da interface.
- **Cantos** quase retos: 3px em botões, 4px em cartões, 5px em molduras. Redondo só em selos, pontos e na insígnia comum.
- **Relevo** só em botões `forte` e `eco`: friso claro em cima e escuro embaixo. Não há sombra projetada nem gradiente decorativo.
- **Espaço**: 8px é o vão mais comum; 10px por 12px é o padding das molduras; 12px separa a interface da borda da tela.
- **Toque**: alvos de 44px no mínimo.

## Movimento

- Trocas curtas: cerca de 0,2s nas barras e nos avisos, 0,4s quando o controle passa da pessoa para o agente.
- O pulso em `eco`, de 1,8s, só aparece enquanto o agente joga.
- Com "reduzir movimento" ligado, tudo isso para.

## Entrada

- O formulário fica à esquerda e o vale, vivo, à direita. Em tela estreita, a cena fica em cima e o formulário embaixo.
- A câmera passeia pela vila, por quem está jogando e pelas chefes. A pessoa escolhe a parada ou para o passeio. Com "reduzir movimento", ela já começa parada.
- Quem aparece com nome joga de verdade. Quem passeia ou luta só na vitrine não tem nome.
- No registro, cada escolha aparece no personagem que já está na praça. Ao concluir, ondas em `humano` e `eco` saem dos pés dele.

## Foco

Contorno sólido de 3px em `eco`, afastado 1px (2px na wiki). Ele passa de 7:1 nas três superfícies. Nunca o remova sem pôr outro no lugar.

## Como o vale fala

Português do Brasil, tratando a pessoa por "você". Frases curtas, ditas de forma direta, sem emoji nem exclamação.

- **Diz o que aconteceu**: "Sem conexão: isso não foi feito."
- **Diz o que fazer**: "Mochila cheia: abra espaço para retirar."
- **Botões são verbos**: "Entrar", "Assumir", "Devolver", "Parar".
- **História em itálico e no presente**: "No vale, o que se repete fica."

O agente se chama **Eco**. O mundo é **o vale**, em minúscula.

## Ícones e arte

- Ícones são sprites de 16 por 16, desenhados em texto no código e exibidos em 32px. Em preços, 16px.
- Não misture com ícones de traço, fontes de ícones ou emoji.
- Um material se pinta com 3 ou 4 tons da mesma família `arte-`, da luz à sombra, dentro do contorno em `tinta`.
- O branco da arte é `arte-claro-1` (`#fff6e0`), quente. O branco frio fica para a neve.
- O verde do Eco na arte é `arte-eco` (`#7fe0c0`); na interface, `eco` (`#7fe3c4`).

## Lugares

- **Um lugar, uma luz, uma marca.** Cada região deve ter luz própria e uma peça que só existe nela. A luz fica em `web/atmosfera.js`. Por ora têm a sua as Ruínas de Cinza, o Abrigo da Neve, onde o mundo é azul e só a porta aberta é quente, e a Ladeira, com pó de pedra na luz das lamparinas. Na Porteira, a luz é dourada e caem folhas do Pinheiral. No Pouso Seco, a bruma do brejo chega pelo oeste e some para quem entregou o recado. Na Grota, a bruma fica só na borda da tela e o meio, onde se luta, continua limpo. Nos Picos, a neve corre de lado e o vento amansa para quem levou a manta. No Brejo, a névoa abre para quem entregou o recado e ficam só os vaga-lumes. No Acampamento é sempre fim de tarde, e a única fogueira acesa muda de lugar a cada noite do vale. As Minas são escuras, e nelas as tochas valem de dia. O Lago Espelho é claro e parado, e o reflexo de quem chega à margem se atrasa (`web/reflexo.js`). No Prado, o sol mostra os sulcos retos das lavouras antigas sob a relva, e o trigo novo do Moinho nasce fora de fila. Na **Fenda do Sino**, o basalto vitrificado tinge o ar de roxo-âmbar (`ressonancia`) com centelhas que sobem devagar sem tapar a luta; na **Fundição Velha**, fagulhas quentes sobem diante da pousada dos ferreiros.
- **A mão e a repetição.** O que a vila fez é torto, remendado e quente, como a torre da Atalaia. O que a cidade antiga fez é reto, repetido e frio, como as fachadas das ruínas, todas iguais de propósito.
- **O ar nunca esconde perigo.** Névoa, cinza e neve não podem tapar um inimigo nem um golpe anunciado.
- **A história deixa marca.** O que muda com o progresso de cada pessoa é só desenho: o sino na capela, as pedras da Atalaia, as botas e os sinos do Abrigo, e as lamparinas, o pão e a galeria escorada da Ladeira, e a porteira nova, as mudas os lobos da Porteira, e a janela forrada e a lata do Pouso Seco.

## Componentes

As classes ficam em `web/estilo.css`.

### Botão

No CSS: `button`

Botão com borda de 2px, `raio-3` e texto em negrito; a variante diz quem age.

- **Comum** (sem classe): `alto` com borda `linha`. É o padrão.
- **`forte`**: ação principal da pessoa, em `humano` com texto em `tinta` e o relevo `relevo-humano`. Um por área.
- **`eco`**: ação que passa o jogo para o agente, como "Devolver". Não use só para variar a cor.
- **`fino`**: versão baixa, de 14px, para dentro de linhas e cartões. Combina com `forte` e `eco`.
- **`certeza`**: o segundo passo de ações sem volta. O primeiro clique troca o texto por "Confirmar?" por 4 segundos.

Ao pressionar, o botão desce 1px. Desativado fica com 50% de opacidade. No toque, botões finos têm no mínimo 44px.

### Campo

No CSS: `.entrada`, `input`, `select`, `.chave`

Entrada de texto, lista e caixa de marcar, com fundo `tinta` e borda `borda-campo`.

- Todo campo tem um rótulo em negrito acima, dentro de `.entrada`.
- Use `borda-campo`, nunca `linha`: a borda precisa se destacar do fundo.
- Erro: `aria-invalid="true"` pinta a borda em `perigo`, e a mensagem escrita vai logo abaixo, também em `perigo`.
- Caixas de marcar usam `eco`; controles deslizantes usam `humano`.

### Moldura

No CSS: `#painel`

Caixa de todos os painéis e quadros do jogo: borda de 2px em `tinta`, linha interna `moldura` e `raio-5`.

- Sobre a cena, o fundo é `fundo`. Em painéis de leitura, `fundo-solido`.
- O cabeçalho usa `titulo-painel` com peso 500. O peso 700 fecha o "e" e o "c" abaixo de 34px.
- Cada `h3` leva um losango de 8px em `humano`.
- `do-eco` troca linha, título e losango para `eco`. Só o painel do agente usa.
- Largura de 420px (`largo`: 640px). No celular ocupa a tela, com 12px de margem e até 60% da altura.

### Cartão

No CSS: `.cartao`

Bloco dentro de um painel, em `alto` com `raio-4`, para uma rotina, missão ou conquista.

- Título em negrito, texto em 15px e ações em `.acoes` com botões finos.
- `pronto` marca o que já pode ser entregue, com 4px em `humano`. Não use como enfeite.
- Não coloque um cartão dentro de outro.

### Vaga

No CSS: `.vaga`

Quadrado de item da mochila, do cofre e do equipamento, com ícone de 32px sobre `tinta`.

- A quantidade fica embaixo à direita e só aparece acima de 1.
- `sel` marca o item escolhido com `selecao`.
- `.uso` mostra o que resta do equipamento: `eco`, depois `humano` com 60% de desgaste (`gasto`) e `perigo` com 90% (`critico`).
- Passe o nome e a quantidade em `aria-label`; a imagem é decorativa.

### Oferta

No CSS: `.oferta`

Linha de lista com ícone, nome com detalhe e valor à direita.

- Colunas de 32px, o resto e o tamanho do valor. Com retrato de morador, a primeira passa a 36px.
- Preço sempre com a moeda de 16px antes do número.
- A linha inteira é um botão; a borda `linha` aparece sob o cursor.

### Insígnia

No CSS: `.insignia`, `.raridade`

Marca de conquista em que a raridade tem palavra e forma; a cor só reforça.

- Comum é círculo, rara é losango e épica é estrela.
- `falta` deixa a forma cinza e escura para o que ainda não foi obtido.
- Mostre sempre a etiqueta `.raridade` com o nome por perto.

### Barra

No CSS: `.barra`, `.medida`

Medidor de vida, experiência e perícia, com trilho em `tinta` e `raio-2`.

- **Vida**: 18px de altura, `vida`, sempre com o número por cima em `texto-numero`.
- **Experiência**: 6px, `xp`, sem número na própria barra.
- **`medida`**: 8px, `xp`, para o progresso de perícias.
- O número usa `tabular-nums`, para não tremer quando muda. Dê o valor também em `aria-label`.

### Comando

No CSS: `#ficha`, `#comando`

Coluna que mostra quem está jogando, e o componente mais importante do jogo.

- **Pessoa**: linha da moldura em `linha`, ponto e passo atual em `humano`.
- **Agente**: ficha, nome, retrato e comando mudam juntos para `eco`, em 0,4s. O ponto pulsa.
- A cor nunca vem sozinha: `#c-quem` escreve "Você", "Sua rotina" ou "Seu agente de IA".
- O botão principal fica sempre no mesmo lugar: "Parar", "Assumir", "Devolver" ou "Retomar". Antes dele, `#c-segundo` traz a saída com calma: "Pausar" (vai a um lugar seguro), "Continuar" (desiste da pausa) ou "Encerrar" (com o plano já em pausa).
- Passos: riscado para feito, `alto` com negrito para o atual e `fraco` para os próximos.
- **Fôlego e Eco guiado na lateral (`#lado`):** `#f-folego` mostra o fôlego diário e as vitórias cheias logo abaixo da ficha; `#evolucao` (`web/evolucao.js`) exibe o rendimento da sessão com atalho para Perícias; `#objetivo` (`web/jornada.js`) traz o cartão do próximo objetivo com cantoneiras em `humano`. No painel do Eco, `#painel-pe` fixa o resumo e os botões de confirmação da prévia (`web/planos.js`).

### Aviso

No CSS: `#avisos`

Mensagem curta que aparece no alto da tela e some sozinha.

- Neutro com borda `linha`, `bom` em `humano` e `ruim` com borda `perigo`.
- Uma frase, em negrito, que diga o que aconteceu. Se algo não foi feito, diga isso.
- No celular ficam embaixo, no máximo dois, acima do painel aberto.
- A área é `role="status"`, para o leitor de tela anunciar.

### Lista vazia

No CSS: `.vazio`

Espaço de uma lista sem itens: borda tracejada em `linha`, ícone e uma frase.

- Diga o que falta e como conseguir, nunca só "Vazio".
- Ofereça no máximo uma ação.

### Menu

No CSS: `#menu`

Barra de painéis no rodapé: ícones de 48px, com o Eco maior e no meio.

- O Eco tem 62px, fundo `eco-fundo` e sobe 14px. Pulsa enquanto o agente joga.
- Painel aberto: `humano-fundo` com borda `humano`.
- Cada botão mostra a tecla de atalho; no toque, o nome toma o lugar dela.
- O selo em `humano` conta o que espera pela pessoa.
- No celular em pé somem Perfil, Mapa e Conquistas: os dois primeiros abrem pelo rosto e pelo minimapa.

### Abas

No CSS: `.abas`

Troca de conteúdo dentro de um painel, com um traço de 3px sob a aba atual.

- Inativa em `fraco`; ativa em `texto` com traço `humano`, ou `eco` no painel do agente.
- Marque a ativa com `aria-pressed="true"`. Duas a quatro abas, com nomes de uma palavra.

## Tabela de cores

São **245 cores** no código atual (alinhadas a [imagens/paleta.svg](imagens/paleta.svg), incluindo os 3 tons `chao-fenda-*` de `web/mapa_arte.js`/`web/pintura.js` e os 10 tons `detalhe-*` de `web/aparencia.js`). Se mudar uma cor no jogo, mude aqui também.

![Paleta completa do Vale dos Ecos](imagens/paleta.svg)

<details>
<summary>Interface (37)</summary>

| Nome | Valor | Uso |
| --- | --- | --- |
| `tinta` | `#2a1b33` | Fundo da página, contorno de todo sprite e texto sobre botões claros. Trilho das barras e fundo das vagas. |
| `fundo` | `#33233dee` | Fundo das molduras sobre o jogo (fundo-solido com 93% de opacidade). |
| `fundo-solido` | `#33233d` | Fundo de painel, portal, criador e dicas, quando não há cena por trás para mostrar. |
| `alto` | `#46324f` | Superfície elevada: botão comum, cartão, linha de lista, passo atual. |
| `alto-hover` | `#5a4164` | Botão comum sob o cursor. |
| `linha` | `#63496b` | Bordas e divisórias decorativas. Só 2,1:1 em tinta: não serve para indicar um campo; use borda-campo. |
| `borda-campo` | `#9a7da3` | Borda de input e select, e barra de rolagem. Contraste: 4,5:1 em tinta, 4,0:1 em fundo-solido, 3,2:1 em alto. |
| `texto` | `#fdf1d8` | Texto principal. Contraste: 14,4:1 em tinta, 12,9:1 em fundo-solido, 10,2:1 em alto. |
| `fraco` | `#cbb5bd` | Texto de apoio, exemplo de campo, aba inativa. Contraste: 8,4:1 em tinta, 7,5:1 em fundo-solido, 5,9:1 em alto. |
| `humano` | `#ffd27a` | A pessoa no controle: ação principal, seleção, ouro, títulos do portal. Na wiki o mesmo valor se chama --ouro. Contraste: 11,3:1 em tinta, 10,2:1 em fundo-solido, 8,1:1 em alto. |
| `humano-hover` | `#ffe0a0` | Botão principal sob o cursor. |
| `humano-borda` | `#b97a26` | Borda do botão principal e sombra da vaga cheia. |
| `humano-luz` | `#ffeec2` | Friso claro de 2px no topo do botão principal. |
| `humano-sombra` | `#cf9038` | Friso escuro de 3px na base do botão principal. |
| `humano-fundo` | `#6b4a35` | Botão do menu com o painel aberto. Texto sobre ele: 7,1:1. |
| `eco` | `#7fe3c4` | O agente de IA no controle, foco do teclado, conclusão. Nunca use como enfeite. Contraste: 10,5:1 em tinta, 9,4:1 em fundo-solido, 7,5:1 em alto. |
| `eco-hover` | `#a6f0d9` | Botão do Eco sob o cursor. |
| `eco-borda` | `#3f9f85` | Borda do botão do Eco e do cabeçalho do painel do Eco. |
| `eco-luz` | `#c3f8e7` | Friso claro no topo do botão do Eco. |
| `eco-sombra` | `#4fb497` | Friso escuro na base do botão do Eco. |
| `eco-fundo` | `#234a4a` | Botão do Eco no menu. eco sobre ele: 6,4:1. |
| `eco-fundo-hover` | `#2f6460` | Botão do Eco no menu sob o cursor. |
| `eco-fundo-aberto` | `#3a7a70` | Botão do Eco no menu com o painel aberto. |
| `eco-fundo-rosto` | `#24564f` | Fundo do retrato enquanto o agente joga. |
| `perigo` | `#ff8f78` | Texto de erro, item em falta, borda de aviso ruim. Contraste: 7,3:1 em tinta, 6,5:1 em fundo-solido, 5,2:1 em alto. |
| `perigo-wiki` | `#ff9f8a` | O --perigo da wiki, um pouco mais claro que o do jogo. Contraste: 8,1:1 em tinta, 7,3:1 em fundo-solido, 5,8:1 em alto. |
| `perigo-fundo` | `#7d2038` | Botão no estado "Confirmar?" e faixa sem conexão, com texto branco (9,8:1). |
| `vida` | `#c43955` | Preenchimento da barra de vida. texto sobre ela: 4,6:1. Não use como cor de texto. |
| `xp` | `#7fb4e8` | Barra de experiência, barra de perícia e borda da raridade rara. Contraste: 7,4:1 em tinta, 6,6:1 em fundo-solido, 5,2:1 em alto. |
| `grupo` | `#9cc9ff` | Companheiros de grupo: nome no chat, ponto no mapa, canal do grupo. Contraste: 9,4:1 em tinta, 8,4:1 em fundo-solido, 6,7:1 em alto. |
| `grupo-borda` | `#5c86bd` | Borda do botão de canal do grupo. |
| `melhor` | `#b6e38a` | Atributo que melhora na comparação de itens. Contraste: 11,0:1 em tinta, 9,9:1 em fundo-solido, 7,8:1 em alto. |
| `calmo` | `#a5e887` | Criatura que não ataca, na wiki; número de cura, no jogo. Contraste: 11,1:1 em tinta, 10,0:1 em fundo-solido, 7,9:1 em alto. |
| `portal-fundo` | `#2a1b33f5` | Coluna de entrada sobre a cena. |
| `veu-queda` | `#2a1b33d9` | Véu da tela "Você caiu." |
| `veu-dialogo` | `#2a1b33b0` | Véu atrás do criador de personagem. |
| `rosto-fundo` | `#7fb4cf` | Céu atrás do retrato na ficha. |

</details>

<details>
<summary>Sinais, nomes e raridades (15)</summary>

| Nome | Valor | Uso |
| --- | --- | --- |
| `sinal-missao` | `#ffd84a` | Sinal de missão nova ("!") no mundo e no mapa. A entrega usa "?" em eco. |
| `sinal-evento` | `#ff9a76` | Evento em curso no mapa, no minimapa e sobre criaturas do evento. |
| `sinal-golpe` | `#ff7a5c` | Contorno da área de um golpe anunciado. |
| `barra-jogador` | `#7cc46a` | Vida de jogadores no mundo; ponto de defesa em bom estado. |
| `barra-criatura` | `#e0506a` | Vida de criaturas no mundo. |
| `ponto-criatura` | `#d9405a` | Criatura no minimapa. |
| `rotulo-mundo` | `#fff6e0` | Nomes e números no mundo, sempre com contorno em tinta. |
| `rotulo-morador` | `#d9c8d2` | Nome de morador no mundo. |
| `rotulo-agressivo` | `#ffb3a0` | Nome de criatura que ataca primeiro. |
| `balao-fundo` | `#fff6e0f2` | Balão de fala de pessoa, com texto em tinta. |
| `balao-eco-fundo` | `#24483fee` | Balão de fala de agente, com borda eco. |
| `balao-eco-texto` | `#e6fff6` | Texto do balão de agente. |
| `raridade-comum` | `#8a7391` | Insígnia comum, em círculo. |
| `raridade-rara` | `#3d79a8` | Insígnia rara, em losango. |
| `raridade-epica` | `#c98a2a` | Insígnia épica, em estrela. |

</details>

<details>
<summary>Terreno (43)</summary>

| Nome | Valor | Uso |
| --- | --- | --- |
| `chao-relva-sombra` | `#7fab55` | Relva, manchas escuras do ruído. |
| `chao-relva-base` | `#8dba5c` | Relva, tom principal; também é a cor no minimapa. |
| `chao-relva-luz` | `#a2ca68` | Relva, manchas claras do ruído. |
| `chao-mata-sombra` | `#4f8354` | Mata, manchas escuras do ruído. |
| `chao-mata-base` | `#5b915a` | Mata, tom principal; também é a cor no minimapa. |
| `chao-mata-luz` | `#6da262` | Mata, manchas claras do ruído. |
| `chao-terra-sombra` | `#b98a56` | Terra batida, manchas escuras do ruído. |
| `chao-terra-base` | `#cb9c62` | Terra batida, tom principal; também é a cor no minimapa. |
| `chao-terra-luz` | `#dbb074` | Terra batida, manchas claras do ruído. |
| `chao-areia-sombra` | `#dcc283` | Areia, manchas escuras do ruído. |
| `chao-areia-base` | `#ead397` | Areia, tom principal; também é a cor no minimapa. |
| `chao-areia-luz` | `#f5e3b1` | Areia, manchas claras do ruído. |
| `chao-agua-sombra` | `#3f86a3` | Água, manchas escuras do ruído. |
| `chao-agua-base` | `#4a97b0` | Água, tom principal; também é a cor no minimapa. |
| `chao-agua-luz` | `#5ba9bd` | Água, manchas claras do ruído. |
| `chao-rocha-sombra` | `#8b8390` | Rocha, manchas escuras do ruído. |
| `chao-rocha-base` | `#9a929d` | Rocha, tom principal; também é a cor no minimapa. |
| `chao-rocha-luz` | `#aba3ab` | Rocha, manchas claras do ruído. |
| `chao-penhasco-sombra` | `#6f6579` | Penhasco, manchas escuras do ruído. |
| `chao-penhasco-base` | `#81778a` | Penhasco, tom principal; também é a cor no minimapa. |
| `chao-penhasco-luz` | `#968c9c` | Penhasco, manchas claras do ruído. |
| `chao-ruina-sombra` | `#6f6461` | Ruína, manchas escuras do ruído. |
| `chao-ruina-base` | `#82756f` | Ruína, tom principal; também é a cor no minimapa. |
| `chao-ruina-luz` | `#958880` | Ruína, manchas claras do ruído. |
| `chao-muro-sombra` | `#4d4148` | Muro, manchas escuras do ruído. |
| `chao-muro-base` | `#5f5157` | Muro, tom principal; também é a cor no minimapa. |
| `chao-muro-luz` | `#77686a` | Muro, manchas claras do ruído. |
| `chao-brejo-sombra` | `#5d7355` | Brejo, manchas escuras do ruído. |
| `chao-brejo-base` | `#6b8159` | Brejo, tom principal; também é a cor no minimapa. |
| `chao-brejo-luz` | `#7c9263` | Brejo, manchas claras do ruído. |
| `chao-praca-sombra` | `#bfa788` | Praça, manchas escuras do ruído. |
| `chao-praca-base` | `#cfb897` | Praça, tom principal; também é a cor no minimapa. |
| `chao-praca-luz` | `#dcc8a8` | Praça, manchas claras do ruído. |
| `chao-casa` | `#8dba5c` | Chão sob as casas: sempre o tom base da relva. |
| `chao-tabua-sombra` | `#8d5c39` | Tábua, manchas escuras do ruído. |
| `chao-tabua-base` | `#a26d43` | Tábua, tom principal; também é a cor no minimapa. |
| `chao-tabua-luz` | `#b58052` | Tábua, manchas claras do ruído. |
| `chao-neve-sombra` | `#cddbe6` | Neve, manchas escuras do ruído. |
| `chao-neve-base` | `#e2ecf3` | Neve, tom principal; também é a cor no minimapa. |
| `chao-neve-luz` | `#f6fafc` | Neve, manchas claras do ruído. |
| `chao-fenda-sombra` | `#43344f` | Fenda do Sino (basalto vitrificado), manchas escuras do ruído. |
| `chao-fenda-base` | `#544162` | Fenda do Sino (basalto vitrificado), tom principal; também é a cor no minimapa. |
| `chao-fenda-luz` | `#6d5377` | Fenda do Sino (basalto vitrificado), manchas claras do ruído. |

</details>

<details>
<summary>Arte: cenário e itens (60)</summary>

| Nome | Valor | Uso |
| --- | --- | --- |
| `arte-madeira-1` | `#e8bd7c` | Madeira, luz. Letra "a" em arte/cenario/folha.mjs. |
| `arte-madeira-2` | `#c98a4e` | Madeira, claro. Letra "t" em arte/cenario/folha.mjs. |
| `arte-madeira-3` | `#9a6238` | Madeira, meio. Letra "b" em arte/cenario/folha.mjs. |
| `arte-madeira-4` | `#6e4128` | Madeira, sombra. Letra "B" em arte/cenario/folha.mjs. |
| `arte-pedra-1` | `#c9c3cf` | Pedra e metal, luz. Letra "L" em arte/cenario/folha.mjs. |
| `arte-pedra-2` | `#aaa3b2` | Pedra e metal, claro. Letra "l" em arte/cenario/folha.mjs. |
| `arte-pedra-3` | `#8b8494` | Pedra e metal, meio. Letra "g" em arte/cenario/folha.mjs. |
| `arte-pedra-4` | `#645d73` | Pedra e metal, sombra. Letra "G" em arte/cenario/folha.mjs. |
| `arte-palha-1` | `#ffe08a` | Palha e fogo, luz. Letra "h" em arte/cenario/folha.mjs. |
| `arte-palha-2` | `#f2b63d` | Palha, ouro e fogo. Letra "y" em arte/cenario/folha.mjs. |
| `arte-palha-3` | `#b97a26` | Palha e ouro, sombra. Letra "Y" em arte/cenario/folha.mjs. |
| `arte-fogo` | `#f08a3c` | Laranja do fogo. Letra "n" em arte/cenario/folha.mjs. |
| `arte-vermelho-1` | `#d9553f` | Vermelho. Letra "r" em arte/cenario/folha.mjs. |
| `arte-vermelho-2` | `#a33a35` | Vermelho, sombra. Letra "R" em arte/cenario/folha.mjs. |
| `arte-claro-1` | `#fff6e0` | Branco quente: o branco da arte. Letra "w" em arte/cenario/folha.mjs. |
| `arte-claro-2` | `#f0dcb8` | Pano cru. Letra "s" em arte/cenario/folha.mjs. |
| `arte-claro-3` | `#cfb48c` | Pano cru, sombra. Letra "S" em arte/cenario/folha.mjs. |
| `arte-roxo-1` | `#7a5bb0` | Estandarte roxo. Letra "v" em arte/cenario/folha.mjs. |
| `arte-roxo-2` | `#573f86` | Estandarte roxo, sombra. Letra "V" em arte/cenario/folha.mjs. |
| `arte-eco` | `#7fe0c0` | Verde do Eco na arte; quase igual ao eco da interface, mas não o mesmo. Letra "e" em arte/cenario/folha.mjs. |
| `arte-folha-1` | `#6fa866` | Folha, luz. Letra "f" em arte/cenario/folha.mjs. |
| `arte-folha-2` | `#467f5a` | Folha, meio. Letra "F" em arte/cenario/folha.mjs. |
| `arte-folha-3` | `#2f5d52` | Folha, sombra. Letra "D" em arte/cenario/folha.mjs. |
| `arte-brejo-1` | `#8aa36a` | Planta de brejo. Letra "j" em arte/cenario/folha.mjs. |
| `arte-brejo-2` | `#566b4c` | Planta de brejo, sombra. Letra "J" em arte/cenario/folha.mjs. |
| `arte-neve-1` | `#f6fafc` | Neve, luz. Letra "i" em arte/cenario/folha.mjs. |
| `arte-neve-2` | `#cddbe6` | Neve, meio. Letra "I" em arte/cenario/folha.mjs. |
| `arte-neve-3` | `#a3b7c6` | Neve, sombra. Letra "K" em arte/cenario/folha.mjs. |
| `arte-cobre-1` | `#ee9a62` | Cobre. Letra "c" em arte/cenario/folha.mjs. |
| `arte-cobre-2` | `#b8623c` | Cobre, sombra. Letra "q" em arte/cenario/folha.mjs. |
| `arte-copa-1` | `#a9c45c` | Copa quente, luz. Letra "1" em arte/cenario/folha.mjs. |
| `arte-copa-2` | `#7d9f45` | Copa quente, claro. Letra "2" em arte/cenario/folha.mjs. |
| `arte-copa-3` | `#55783c` | Copa quente, meio. Letra "3" em arte/cenario/folha.mjs. |
| `arte-copa-4` | `#3b5a38` | Copa quente, sombra. Letra "4" em arte/cenario/folha.mjs. |
| `arte-florida-1` | `#ffc9d3` | Copa florida, luz. Letra "5" em arte/cenario/folha.mjs. |
| `arte-florida-2` | `#f08fae` | Copa florida, claro. Letra "6" em arte/cenario/folha.mjs. |
| `arte-florida-3` | `#c45d8c` | Copa florida, meio. Letra "7" em arte/cenario/folha.mjs. |
| `arte-florida-4` | `#873f6f` | Copa florida, sombra. Letra "8" em arte/cenario/folha.mjs. |
| `arte-estelita-1` | `#dcd0ff` | Estelita, luz. Letra "x" em arte/cenario/folha.mjs. |
| `arte-estelita-2` | `#a996f0` | Estelita, claro. Letra "X" em arte/cenario/folha.mjs. |
| `arte-estelita-3` | `#7a66d8` | Estelita, meio. Letra "z" em arte/cenario/folha.mjs. |
| `arte-estelita-4` | `#4f3f9c` | Estelita, sombra. Letra "Z" em arte/cenario/folha.mjs. |
| `arte-morta-1` | `#8d7a86` | Madeira morta. Letra "m" em arte/cenario/folha.mjs. |
| `arte-morta-2` | `#5f4d5e` | Madeira morta, sombra. Letra "M" em arte/cenario/folha.mjs. |
| `arte-agua-1` | `#5ba9bd` | Água em objetos, luz. Letra "u" em arte/cenario/folha.mjs. |
| `arte-agua-2` | `#3f86a3` | Água em objetos, sombra. Letra "U" em arte/cenario/folha.mjs. |
| `arte-prata-1` | `#cdeaf6` | Prata-lua, luz. Letra "A" em arte/itens/itens.mjs. |
| `arte-prata-2` | `#86b6d6` | Prata-lua, meio. Letra "d" em arte/itens/itens.mjs. |
| `arte-prata-3` | `#5f86b8` | Prata-lua, sombra. Letra "E" em arte/itens/itens.mjs. |
| `arte-cobre-3` | `#8a4430` | Cobre escuro. Letra "H" em arte/itens/itens.mjs. |
| `arte-olho` | `#1b1222` | Olho e ponto mais escuro. Letra "k" em arte/itens/itens.mjs. |
| `arte-lambari-1` | `#9fc6d6` | Lambari, claro. Letra "N" em arte/itens/itens.mjs. |
| `arte-lambari-2` | `#5f8ba8` | Lambari, sombra. Letra "O" em arte/itens/itens.mjs. |
| `arte-assado-1` | `#d9954f` | Comida assada, claro. Letra "p" em arte/itens/itens.mjs. |
| `arte-assado-2` | `#a85f33` | Comida assada, meio. Letra "Q" em arte/itens/itens.mjs. |
| `arte-assado-3` | `#6b3826` | Comida assada, sombra. Letra "T" em arte/itens/itens.mjs. |
| `arte-seda-1` | `#efe4f5` | Peixe-lua e seda, luz. Letra "0" em arte/itens/itens.mjs. |
| `arte-seda-2` | `#c9c2f2` | Peixe-lua, claro. Letra "W" em arte/itens/itens.mjs. |
| `arte-seda-3` | `#b79cc8` | Seda, meio. Letra "P" em arte/itens/itens.mjs. |
| `arte-seda-4` | `#8b80c8` | Peixe-lua, sombra. Letra "9" em arte/itens/itens.mjs. |

</details>

<details>
<summary>Construções (38)</summary>

| Nome | Valor | Uso |
| --- | --- | --- |
| `obra-taverna-1` | `#c9573f` | Telha da taverna, tom 1 (do claro ao escuro). Chave "t1" em arte/construcoes/construcoes.mjs. |
| `obra-taverna-2` | `#96383c` | Telha da taverna, tom 2 (do claro ao escuro). Chave "t2" em arte/construcoes/construcoes.mjs. |
| `obra-taverna-3` | `#6b2836` | Telha da taverna, tom 3 (do claro ao escuro). Chave "t3" em arte/construcoes/construcoes.mjs. |
| `obra-ferraria-1` | `#76708a` | Ardósia da ferraria, tom 1 (do claro ao escuro). Chave "a1" em arte/construcoes/construcoes.mjs. |
| `obra-ferraria-2` | `#575169` | Ardósia da ferraria, tom 2 (do claro ao escuro). Chave "a2" em arte/construcoes/construcoes.mjs. |
| `obra-ferraria-3` | `#3d374d` | Ardósia da ferraria, tom 3 (do claro ao escuro). Chave "a3" em arte/construcoes/construcoes.mjs. |
| `obra-capela-1` | `#8f7be8` | Telha da capela, tom 1 (do claro ao escuro). Chave "e1" em arte/construcoes/construcoes.mjs. |
| `obra-capela-2` | `#6553b8` | Telha da capela, tom 2 (do claro ao escuro). Chave "e2" em arte/construcoes/construcoes.mjs. |
| `obra-capela-3` | `#453886` | Telha da capela, tom 3 (do claro ao escuro). Chave "e3" em arte/construcoes/construcoes.mjs. |
| `obra-pescador-1` | `#e8c874` | Palha do pescador, tom 1 (do claro ao escuro). Chave "p1" em arte/construcoes/construcoes.mjs. |
| `obra-pescador-2` | `#c99f4c` | Palha do pescador, tom 2 (do claro ao escuro). Chave "p2" em arte/construcoes/construcoes.mjs. |
| `obra-pescador-3` | `#8f6a35` | Palha do pescador, tom 3 (do claro ao escuro). Chave "p3" em arte/construcoes/construcoes.mjs. |
| `obra-moinho-1` | `#a8713f` | Madeira do moinho, tom 1 (do claro ao escuro). Chave "m1" em arte/construcoes/construcoes.mjs. |
| `obra-moinho-2` | `#855530` | Madeira do moinho, tom 2 (do claro ao escuro). Chave "m2" em arte/construcoes/construcoes.mjs. |
| `obra-moinho-3` | `#5b3424` | Madeira do moinho, tom 3 (do claro ao escuro). Chave "m3" em arte/construcoes/construcoes.mjs. |
| `obra-reboco-1` | `#fff0cd` | Reboco, tom 1 (do claro ao escuro). Chave "ri" em arte/construcoes/construcoes.mjs. |
| `obra-reboco-2` | `#efdcb4` | Reboco, tom 2 (do claro ao escuro). Chave "re" em arte/construcoes/construcoes.mjs. |
| `obra-reboco-3` | `#cbb084` | Reboco, tom 3 (do claro ao escuro). Chave "rs" em arte/construcoes/construcoes.mjs. |
| `obra-viga-1` | `#8a5a3a` | Vigas, tom 1 (do claro ao escuro). Chave "vg" em arte/construcoes/construcoes.mjs. |
| `obra-viga-2` | `#6a4029` | Vigas, tom 2 (do claro ao escuro). Chave "vG" em arte/construcoes/construcoes.mjs. |
| `obra-alvenaria-1` | `#b7b0bf` | Pedra das paredes, tom 1 (do claro ao escuro). Chave "p5" em arte/construcoes/construcoes.mjs. |
| `obra-alvenaria-2` | `#978fa1` | Pedra das paredes, tom 2 (do claro ao escuro). Chave "p6" em arte/construcoes/construcoes.mjs. |
| `obra-alvenaria-3` | `#736b80` | Pedra das paredes, tom 3 (do claro ao escuro). Chave "p7" em arte/construcoes/construcoes.mjs. |
| `obra-alvenaria-4` | `#544c62` | Pedra das paredes, tom 4 (do claro ao escuro). Chave "p8" em arte/construcoes/construcoes.mjs. |
| `obra-janela-1` | `#ffd98a` | Janela acesa, tom 1 (do claro ao escuro). Chave "j1" em arte/construcoes/construcoes.mjs. |
| `obra-janela-2` | `#ffb95c` | Janela acesa, tom 2 (do claro ao escuro). Chave "j2" em arte/construcoes/construcoes.mjs. |
| `obra-porta-1` | `#7c4a30` | Porta, tom 1 (do claro ao escuro). Chave "po" em arte/construcoes/construcoes.mjs. |
| `obra-porta-2` | `#5b3424` | Porta, tom 2 (do claro ao escuro). Chave "pO" em arte/construcoes/construcoes.mjs. |
| `obra-tabua-1` | `#8fb3bd` | Tábua pintada, tom 1 (do claro ao escuro). Chave "z1" em arte/construcoes/construcoes.mjs. |
| `obra-tabua-2` | `#6d929f` | Tábua pintada, tom 2 (do claro ao escuro). Chave "z2" em arte/construcoes/construcoes.mjs. |
| `obra-tabua-3` | `#4e7080` | Tábua pintada, tom 3 (do claro ao escuro). Chave "z3" em arte/construcoes/construcoes.mjs. |
| `obra-forja-1` | `#ffe9a0` | Forja: do fogo claro à boca escura, tom 1 (do claro ao escuro). Chave "f1" em arte/construcoes/construcoes.mjs. |
| `obra-forja-2` | `#ffb03c` | Forja: do fogo claro à boca escura, tom 2 (do claro ao escuro). Chave "f2" em arte/construcoes/construcoes.mjs. |
| `obra-forja-3` | `#e8602c` | Forja: do fogo claro à boca escura, tom 3 (do claro ao escuro). Chave "f3" em arte/construcoes/construcoes.mjs. |
| `obra-forja-4` | `#3b2433` | Forja: do fogo claro à boca escura, tom 4 (do claro ao escuro). Chave "br" em arte/construcoes/construcoes.mjs. |
| `obra-cal-1` | `#fff8ea` | Cal, tom 1 (do claro ao escuro). Chave "c1" em arte/construcoes/construcoes.mjs. |
| `obra-cal-2` | `#e6dccf` | Cal, tom 2 (do claro ao escuro). Chave "c2" em arte/construcoes/construcoes.mjs. |
| `obra-cal-3` | `#c4b7b4` | Cal, tom 3 (do claro ao escuro). Chave "c3" em arte/construcoes/construcoes.mjs. |

</details>

<details>
<summary>Criador de personagem (52)</summary>

| Nome | Valor | Uso |
| --- | --- | --- |
| `pele-porcelana` | `#f9dcc4` | Pele: opção "Porcelana" do criador de personagem. |
| `pele-clara` | `#f6cfa6` | Pele: opção "Clara" do criador de personagem. |
| `pele-rosada` | `#f0be94` | Pele: opção "Rosada" do criador de personagem. |
| `pele-dourada` | `#d79a6a` | Pele: opção "Dourada" do criador de personagem. |
| `pele-morena` | `#c07f50` | Pele: opção "Morena" do criador de personagem. |
| `pele-castanha` | `#a9683f` | Pele: opção "Castanha" do criador de personagem. |
| `pele-escura` | `#7f4a2f` | Pele: opção "Escura" do criador de personagem. |
| `pele-retinta` | `#5a3322` | Pele: opção "Retinta" do criador de personagem. |
| `cabelo-preto` | `#2b2233` | Cabelo e barba: opção "Preto" do criador de personagem. |
| `cabelo-castanho-escuro` | `#43291f` | Cabelo e barba: opção "Castanho-escuro" do criador de personagem. |
| `cabelo-castanho` | `#6b3f28` | Cabelo e barba: opção "Castanho" do criador de personagem. |
| `cabelo-ruivo` | `#a3422f` | Cabelo e barba: opção "Ruivo" do criador de personagem. |
| `cabelo-acobreado` | `#d98f2f` | Cabelo e barba: opção "Acobreado" do criador de personagem. |
| `cabelo-loiro` | `#ecc865` | Cabelo e barba: opção "Loiro" do criador de personagem. |
| `cabelo-platinado` | `#e8dcc2` | Cabelo e barba: opção "Platinado" do criador de personagem. |
| `cabelo-grisalho` | `#9a93a3` | Cabelo e barba: opção "Grisalho" do criador de personagem. |
| `cabelo-azul` | `#4a78c8` | Cabelo e barba: opção "Azul" do criador de personagem. |
| `cabelo-verde` | `#4f9a6a` | Cabelo e barba: opção "Verde" do criador de personagem. |
| `cabelo-rosa` | `#d77aa0` | Cabelo e barba: opção "Rosa" do criador de personagem. |
| `cabelo-roxo` | `#7a5aa8` | Cabelo e barba: opção "Roxo" do criador de personagem. |
| `olhos-castanhos` | `#7a4a2c` | Olhos: opção "Castanhos" do criador de personagem. |
| `olhos-verdes` | `#4f9a4a` | Olhos: opção "Verdes" do criador de personagem. |
| `olhos-azuis` | `#4a90d0` | Olhos: opção "Azuis" do criador de personagem. |
| `olhos-ambar` | `#d9962f` | Olhos: opção "Âmbar" do criador de personagem. |
| `olhos-cinza` | `#8d93a0` | Olhos: opção "Cinza" do criador de personagem. |
| `olhos-violeta` | `#9a62c8` | Olhos: opção "Violeta" do criador de personagem. |
| `roupa-vermelho` | `#c8503f` | Roupa: opção "Vermelho" do criador de personagem. |
| `roupa-petroleo` | `#3f8f8a` | Roupa: opção "Petróleo" do criador de personagem. |
| `roupa-mostarda` | `#e0a43a` | Roupa: opção "Mostarda" do criador de personagem. |
| `roupa-roxo` | `#7a5aa8` | Roupa: opção "Roxo" do criador de personagem. |
| `roupa-verde` | `#5a8f45` | Roupa: opção "Verde" do criador de personagem. |
| `roupa-rosa` | `#d77aa0` | Roupa: opção "Rosa" do criador de personagem. |
| `roupa-azul` | `#4a6fb0` | Roupa: opção "Azul" do criador de personagem. |
| `roupa-linho` | `#e6dcc8` | Roupa: opção "Linho" do criador de personagem. |
| `roupa-cinza` | `#6d667a` | Roupa: opção "Cinza" do criador de personagem. |
| `roupa-preto` | `#453a50` | Roupa: opção "Preto" do criador de personagem. |
| `calca-anil` | `#4a4a78` | Calça: opção "Anil" do criador de personagem. |
| `calca-marrom` | `#5d4037` | Calça: opção "Marrom" do criador de personagem. |
| `calca-petroleo` | `#3b5363` | Calça: opção "Petróleo" do criador de personagem. |
| `calca-couro` | `#8a6a48` | Calça: opção "Couro" do criador de personagem. |
| `calca-musgo` | `#55604a` | Calça: opção "Musgo" do criador de personagem. |
| `calca-preto` | `#3a3145` | Calça: opção "Preto" do criador de personagem. |
| `detalhe-ouro` | `#f2b63d` | Detalhe (`corDetalhe`): opção "Ouro" do criador de personagem. |
| `detalhe-carmim` | `#c8503f` | Detalhe (`corDetalhe`): opção "Carmim" do criador de personagem. |
| `detalhe-prata` | `#cfd8e3` | Detalhe (`corDetalhe`): opção "Prata" do criador de personagem. |
| `detalhe-esmeralda` | `#4fb477` | Detalhe (`corDetalhe`): opção "Esmeralda" do criador de personagem. |
| `detalhe-safira` | `#4a82d0` | Detalhe (`corDetalhe`): opção "Safira" do criador de personagem. |
| `detalhe-ametista` | `#9b6bd8` | Detalhe (`corDetalhe`): opção "Ametista" do criador de personagem. |
| `detalhe-cobre` | `#d98a4e` | Detalhe (`corDetalhe`): opção "Cobre" do criador de personagem. |
| `detalhe-obsidiana` | `#3a3145` | Detalhe (`corDetalhe`): opção "Obsidiana" do criador de personagem. |
| `detalhe-marfim` | `#f5ecd8` | Detalhe (`corDetalhe`): opção "Marfim" do criador de personagem. |
| `detalhe-turquesa` | `#52c7b8` | Detalhe (`corDetalhe`): opção "Turquesa" do criador de personagem. |

</details>

## Tabela de textos

### Título (Pixelify Sans)

| Nome | Tamanho | Linha | Peso | Uso |
| --- | --- | --- | --- | --- |
| `titulo-portal` | 49px | 1.05 | 700 | Nome do jogo no portal: clamp(36px, 12vw, 49px), em humano. |
| `titulo-queda` | 44px | normal | 700 | Tela de queda, em perigo. |
| `titulo-janela` | 30px | 1.05 | 500 | Criador de personagem e caixa de entrada. |
| `titulo-painel` | 26px | 1.05 | 500 | Cabeçalho de painel e nome no perfil. |
| `titulo-marca` | 24px | 1.1 | 700 | Só a marca no topo da wiki. |

### Texto no jogo (Alegreya Sans)

| Nome | Tamanho | Linha | Peso | Uso |
| --- | --- | --- | --- | --- |
| `texto-nome` | 21px | 1.1 | 700 | Nome na ficha; cai para 15px se for longo, em tela pequena. |
| `texto-chamada` | 20px | 1.3 | 400 | Frase de abertura do portal. |
| `texto-lenda` | 19px | 1.3 | 400 | Texto de história, em itálico. |
| `texto-secao` | 17px | 1.35 | 700 | h3 de painel, com o losango de 8px antes. |
| `texto-corpo` | 16px | 1.35 | 400 | Corpo padrão da interface. |
| `texto-botao` | 16px | 1.35 | 700 | Botões, rótulos de campo e avisos. |
| `texto-lista` | 15px | 1.35 | 400 | Listas, cartões, chat e dicas: o tamanho mais usado. |
| `texto-apoio` | 14px | 1.35 | 400 | Botão fino, progresso e legendas de números. |
| `texto-numero` | 13px | 1.35 | 700 | Número nas barras e vagas, selo e raridade. Use tabular-nums. |
| `texto-tecla` | 12px | 1.2 | 700 | Tecla de atalho no menu; piso dos nomes no mundo. |
| `texto-minimo` | 10.5px | 1.1 | 400 | Nome no menu do celular. Nada menor que isto. |

### Wiki

| Nome | Tamanho | Linha | Peso | Uso |
| --- | --- | --- | --- | --- |
| `wiki-titulo` | 54px | 1.1 | 700 | h1: clamp(36px, 6vw, 54px), em humano (--ouro). |
| `wiki-secao` | 26px | 1.1 | 700 | h2. |
| `wiki-verbete` | 18px | 1.25 | 700 | h3. |
| `wiki-corpo` | 18px | 1.5 | 400 | Corpo da wiki, com até 62 a 72ch; 17px até 560px de largura. |

### Código

| Nome | Tamanho | Linha | Peso | Uso |
| --- | --- | --- | --- | --- |
| `codigo` | 13px | 1.45 | 400 | Chaves e exemplos para conectar o agente. |

## Medidas

### Espaço

O código não tem variáveis de espaço. Estes são os valores que mais se repetem em estilo.css e wiki.css.

| Nome | Valor | Uso |
| --- | --- | --- |
| `esp-2` | `2px` | Entre linhas coladas e passos. |
| `esp-4` | `4px` | Itens de menu, abas e lista do mercado. |
| `esp-6` | `6px` | Grade de vagas, ações e campos lado a lado. |
| `esp-8` | `8px` | O vão mais comum: linhas, coluna lateral, filtros. |
| `esp-10` | `10px` | Padding vertical das molduras; vão de ofertas. |
| `esp-12` | `12px` | Padding horizontal das molduras, corpo do painel e distância da borda da tela. |
| `esp-14` | `14px` | Entre campos de formulário e grupos de ajuste. |
| `esp-16` | `16px` | Padding da caixa de entrada; colunas de dados. |
| `esp-20` | `20px` | Margem lateral da wiki e do criador. |
| `esp-32` | `32px` | Margens do portal e da página da wiki. |
| `esp-40` | `40px` | Entre seções da wiki. |

### Cantos

| Nome | Valor | Uso |
| --- | --- | --- |
| `raio-2` | `2px` | Barras e medidas. |
| `raio-3` | `3px` | Botões, campos, vagas e etiquetas. |
| `raio-4` | `4px` | Cartões, avisos e quadros da wiki. |
| `raio-5` | `5px` | Molduras do jogo. É o maior raio de caixa. |
| `raio-selo` | `10px` | Selo de contagem. |
| `raio-ponto` | `50%` | Ponto de quem joga e insígnia comum. |

### Sombras

| Nome | Valor | Uso |
| --- | --- | --- |
| `moldura` | `inset 0 0 0 2px #63496b` | Segunda linha da moldura, por dentro da borda de 2px em tinta. |
| `moldura-eco` | `inset 0 0 0 2px #7fe3c4` | A mesma moldura enquanto o agente joga. |
| `relevo-humano` | `inset 0 2px 0 #ffeec2, inset 0 -3px 0 #cf9038` | Relevo do botão principal. |
| `relevo-eco` | `inset 0 2px 0 #c3f8e7, inset 0 -3px 0 #4fb497` | Relevo do botão do Eco. |
| `selecao` | `0 0 0 2px #ffd27a` | Vaga ou opção escolhida, junto da borda em humano. |

### Tamanhos

Medidas fixas de componentes.

| Nome | Valor | Uso |
| --- | --- | --- |
| `borda` | `2px` | Borda de tudo: moldura, botão, campo. |
| `foco` | `3px` | Contorno de foco, em eco. |
| `toque` | `44px` | Altura mínima de alvos em telas de toque. |
| `vaga-menu` | `48px` | Botão do menu; 60px no toque e 42px até 1000px de largura. |
| `vaga-menu-eco` | `62px` | Botão do Eco no menu, 14px maior que os outros. |
| `vaga-item` | `52px` | Largura mínima da vaga de item. |
| `icone` | `32px` | Ícone de 16 pixels em 2x. |
| `icone-peq` | `16px` | Ícone em 1x, ao lado de preços. |
| `painel` | `420px` | Largura do painel; o largo tem 640px. |
| `lado` | `274px` | Coluna lateral (`#lado`); até `236px` em retrato estreito e `212px` em paisagem baixa. |

## O que falta aqui

- Cores próprias de cada criatura, que ficam em `arte/criaturas/criaturas.py`.
- Componentes de portal, evento, equipe, mapa, perfil e criador de personagem, que existem em `web/estilo.css`.
