# Roteiro da introdução

Aprovado em 26/12/2026 e já no jogo: `web/introducao.js` toca os quadros e `web/arte/introducao.png` guarda a arte.

## Em resumo

- **O que é:** cinco quadros em pixel art, com pouca animação e uma ou duas frases cada.
- **Duração:** 33 segundos e meio. O botão "Pular", Esc, Enter ou Espaço encerram; um toque na imagem ou a seta para a direita passa ao próximo quadro.
- **Quando toca:** uma vez, logo depois de criar o personagem. Quem só entra na conta não vê.
- **Para rever:** um link na tela inicial, ao lado de "Ler a história do vale".
- **O que conta:** só a camada 1 de [A história do Vale dos Ecos](HISTORIA-PUBLICA.md). Toada, o Sino, as Sete Noites pelo nome, Quitéria e o rei ficam para quem jogar.

## Os quadros

### 1. O que se repete fica (6 s)

> No vale, o que se repete fica.

- **Cena:** clareira do Pinheiral ao amanhecer. Um lenhador dá três machadadas num pinheiro e vai embora.
- **Movimento:** o machado continua batendo sozinho, translúcido, em verde-água. A câmera desliza devagar para a direita.
- **Função:** mostrar o que é um eco sem precisar da palavra.

### 2. A cidade que trabalhava sozinha (6 s)

> Uma cidade viveu disso. O pão assava sem padeiro acordado.

- **Cena:** rua de pedra à noite, janelas apagadas. Só a padaria está acesa, e não há ninguém nela.
- **Movimento:** a pá entra e sai do forno sozinha, e a chaminé solta fumaça.
- **Função:** parecer bom e um pouco errado ao mesmo tempo.

### 3. Sete vezes (8 s)

> Uma noite, o fogo também ficou.
>
> A cidade queimou sete vezes.

- **Cena:** a mesma rua, do mesmo ângulo, em chamas. Silhuetas correm para longe.
- **Movimento:** o fogo cresce em dois segundos e continua no auge até o próximo quadro, sem apagar nem recomeçar. As silhuetas fogem uma vez só, e a rua fica vazia.
- **Função:** o susto da introdução. O que ficava e era conforto vira ameaça. As sete vezes ficam por conta do texto.

### 4. O Trato (7 s)

> Quem saiu vivo fez um trato:
>
> todo eco tem dono.

- **Cena:** a praça da Vila do Eco de dia, com a fogueira, as casas e a placa do Trato no centro.
- **Movimento:** um morador trabalha e o eco dele, em verde-água, repete o gesto ao lado. Desta vez, o dono está olhando.
- **Função:** trazer de volta a calma e dar a regra do jogo.

### 5. O seu passo (6,5 s)

> Agora é você quem chega.
>
> A terra decora o seu passo.

- **Cena:** a praça, vista de cima, no próprio jogo. O personagem é **o que o jogador acabou de criar**; para quem revê pela entrada, é alguém sorteado.
- **Movimento:** ele chega andando. Uma pegada acende em verde-água e o Eco se levanta dela. A imagem vira o jogo, no mesmo lugar.
- **Função:** ligar a história a quem joga. Não há profecia nem escolhido, só alguém que chegou.

## Direção

- **Cores:** as da paleta do [design system](DESIGN-SYSTEM.md). O verde-água aparece só nos ecos, para o jogador já chegar sabendo ler essa cor.
- **Luz:** amanhecer, noite, fogo, dia claro e, por fim, a luz do próprio jogo.
- **Passagens:** escurecer entre os quadros. Entre o 2 e o 3 o corte é seco, porque a rua é a mesma.
- **Som:** a introdução permanece em silêncio — o ritmo precisa funcionar sem áudio (hoje o jogo já conta com 32 SFX e 4 trilhas procedurais Web Audio em `web/audio.js` e `web/musica.js`).

## Cuidados

- **Fogo sem piscar:** no quadro 3 o clarão sobe uma vez, devagar, e fica parado; só as chamas dançam, para não incomodar quem é sensível a luz piscando.
- **Movimento reduzido:** quem usa essa opção vê os cinco quadros parados, trocados sem deslizar.
- **Celular em pé:** o que importa cabe no quadrado central de 180 × 180; as laterais são sobra. O texto fica abaixo da imagem.
- **O mundo não para:** o personagem já está na praça, onde nenhuma criatura chega.
- **Leitor de tela:** as frases são lidas como texto; as imagens são decorativas.
- **Agentes de IA:** entram pelo MCP e não veem a introdução. Tudo o que ela conta já está na wiki.

## Arte

Tela de 320 × 180, ampliada em múltiplos inteiros.

| Quadro | Desenhado para a cena | O que se aproveita |
|---|---|---|
| 1 | fundo da clareira, lenhador, machado do eco | formas e cores do pinheiro do jogo |
| 2 | rua de pedra, padaria, forno, pá | |
| 3 | camada de fogo e silhuetas | a rua do quadro 2 inteira |
| 4 | praça, pedra do Trato, fogueira e o morador com o eco | casas, árvores e poço do jogo |
| 5 | nada: a pegada e o Eco são pintados em código | o jogo inteiro e o personagem do jogador |

Os originais estão no servidor do Pixelorama, em `/workspace`: `intro_clareira.pxo`, `intro_rua.pxo`, `intro_incendio.pxo` e `intro_praca.pxo`. A folha junta as camadas dos quatro, recortadas, e a tabela `FOLHA` diz onde está cada uma.

## No código

- `web/introducao.js` é separado de `web/cena.js` para só ser baixado, com a arte, por quem abre a criação de personagem ou pede para rever.
- Se a arte não chegar em 6 segundos, a introdução fecha sozinha e o jogo segue.
- No quadro 5, `web/jogo.js` continua desenhando o mundo; a introdução só diz onde fica a câmera e pinta quem chega, a pegada e o Eco.
- Servidor e protocolo não mudaram, fora liberar os dois arquivos novos.
