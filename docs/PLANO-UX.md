# Plano de correção de UX/UI

> **Status histórico (01/01/2027):** auditoria UX/UI de 24/12/2026 sobre o commit `c532426` da fase pré-Go (cita `src/mundo.ts`, `src/rede.ts`, `test/controle.test.ts` e `test/primeiros.test.ts`). Todas as **7 etapas** listadas foram entregues, migradas para a base atual em **Go 1.27 + VEP-v2.2** e expandidas por entregas posteriores de interface, jornada guiada e motor gráfico (`#83`–`#85`, `#129`, `#133`, `#137`–`#140`). Veja a especificação visual e de fluxo vigente em [DESIGN-SYSTEM.md](DESIGN-SYSTEM.md) e [PLANO-ECO-GUIADO.md](PLANO-ECO-GUIADO.md). O texto original abaixo é preservado como registro histórico.

Auditoria de 24/12/2026, feita por cinco especialistas (direção visual, celular, primeira experiência, acessibilidade e painéis) numa cópia isolada do jogo.

**Base:** commit `c532426`. As linhas citadas são desse commit. Os itens no chão, ainda em andamento, já mudaram `jogo.js`, `paineis.js` e `estilo.css`: use o nome da função quando a linha não bater.

**Legenda**
- Gravidade: P1 atrapalha muito, P2 incomoda, P3 polimento. Nada impede o jogo por completo (P0).
- Esforço: P é um ajuste localizado, M mexe em algumas funções, G muda regra do servidor.
- Prova: ✔✔ reproduzido duas vezes (especialista e conferência final), ✔ reproduzido ou medido pelo especialista, ◌ só lido no código.

## Resumo

1. **A troca de controle com o Eco falha em três pontos.** "Parar" não segura o agente, uma queda de rede devolve o controle a ele, e qualquer ação de painel apaga a rotina.
2. **O jogo esconde o que aconteceu.** Sem conexão a tela parece normal, no celular os avisos ficam atrás do painel, e vender não mostra o valor.
3. **Os painéis se redesenham por cima de quem os usa.** Daí vêm o foco perdido, o detalhe do item fora da vista e o nome digitado que some.
4. **Quem chega não sabe o que fazer.** A primeira rotina está a dois cliques, mas nada aponta para ela.

A identidade está boa. O plano corrige e reforça, sem redesenhar.

## Etapa 1: defeitos rápidos

> **Feita em 24/12/2026.** Diferenças do previsto: em 1.2 a ficha manteve os 190 px e só nomes com mais de 11 letras encolhem, para não apertar os avisos; em 1.4 o detalhe foi para um rodapé fixo do painel, `#painel-pe`.

Isolados e de baixo risco. Cabem num commit só.

| # | Problema | Correção | Grav. | Esf. | Prova |
|---|---|---|---|---|---|
| 1.1 | Grimório com rotina salva mostra `[object HTMLDivElement]`; Executar e Apagar somem | Em `desenhar`, trocar `.flat()` por `.flat(Infinity)` (`paineis.js:125`) | P1 | P | ✔✔ |
| 1.2 | No celular, nome de 16 letras empurra as barras 32 px para fora da ficha | `#ficha{grid-template-columns:52px minmax(0,1fr)}`; `#f-nome` com reticências e fonte menor; `#lado` em `min(230px, calc(100vw - 128px))` em pé; ajustar `#avisos`, que supõe 190 px | P1 | P | ✔✔ |
| 1.3 | Mapa grande congela a sua posição enquanto você anda | Criar o canvas uma vez e repintar a cada ~200 ms, junto de `desenharMini` | P1 | P/M | ✔✔ |
| 1.4 | Clicar num item do cofre rolado abre o detalhe fora da vista e empurra a grade | Classe `.detalhe` com `position:sticky; bottom:0`, igual para equipado, mochila e cofre | P1 | P | ✔✔ |
| 1.5 | Enter não abre links dentro do jogo, inclusive os créditos da licença | Em `keydown`, poupar `closest('a,button,summary')`, não só `BUTTON` | P1 | P | ✔✔ |
| 1.6 | Marcar uma caixa em Rotinas trava atalhos e movimento | Tirar `checkbox` e `range` de `digitando()` e do bloqueio em `desenhar` | P1 | P | ✔✔ |
| 1.7 | Títulos ilegíveis: "Eco" parece "Eoo", "Perfil" parece "Porfil" | Peso 500 e 26 px em `#painel h2`; peso 500 em `#criador h2` e no nome do perfil; 700 só acima de ~34 px | P1 | P | ✔✔ |
| 1.8 | Texto e créditos do portal caem sobre o cenário (contraste de até 2,16:1) | Fundo sólido em `#portal` e esfumado só depois do texto, com `::after` | P1 | P | ✔ |
| 1.9 | "Failed to fetch" em inglês; sessão expirada volta ao portal sem explicar | Tratar a falha em `api()`; escrever "Sua sessão terminou. Entre de novo." | P2 | P | ✔ |
| 1.10 | Perícias mostra "31000 / 40000" com a barra em 17% | Mostrar o que falta no nível: "7.000 de 16.000 para o nível N" (números de exemplo) | P2 | P | ✔ |
| 1.11 | Mercado: "1 a 4 para Dalva" parece intervalo | `1×`, ícone de moeda, `4 cada` | P2 | P | ✔ |
| 1.12 | Enter reabre o painel fechado em vez de abrir o chat | Em `fechar()`, soltar o foco do botão se ele foi clicado com o mouse | P2 | P | ✔ |
| 1.13 | Wiki: clicar no resultado do verbete já aberto não faz nada | Chamar `rota()` quando o hash não muda | P2 | P | ✔ |
| 1.14 | Nome da rotina some ao mudar outro campo | Guardar em `rot.nome` | P3 | P | ✔ |

**Pronto quando:** cada item for refeito em 1440×900, 390×844 e 844×390 sem erro no console.

## Etapa 2: controle entre você e o Eco

> **Feita em 24/12/2026.** A espera na queda de rede ficou em 60 s, e a rotina interrompida volta sozinha. Pedidos curtos vão com `breve: true`; testes em `test/controle.test.ts`.

É o coração do produto e mexe em `src/mundo.ts` e `src/rede.ts`. Pede testes automáticos.

| # | Problema | Correção | Grav. | Esf. | Prova |
|---|---|---|---|---|---|
| 2.1 | "Parar" não segura o agente: ele aceita outro plano logo depois, e o HUD fica sem botão | Com agente no controle, o botão vira **Assumir** e tranca o personagem; **Devolver** aparece no mesmo lugar. Tratar no caso `parar` de `rede.ts`, não em `mundo.parar`, que o MCP também usa | P1 | P/M | ✔✔ |
| 2.2 | Recarregar a página ou perder a rede devolve o controle ao agente, sem aviso | Em `desconectar`, esperar ~60 s antes de soltar; cancelar se a pessoa voltar; avisar se soltou | P1 | M | ✔✔ |
| 2.3 | "Guardar recursos", "Vender", "Fazer 1" e outros apagam a rotina sem fim | O servidor guarda a rotina interrompida e a retoma ao fim da tarefa curta | P1 | G | ✔✔ |
| 2.4 | A troca de controle quase não aparece na tela | Ficha, retrato e nome ganham verde-água quando o agente joga, com transição de 0,4 s (CSS já testado) | P2 | P | ✔ |
| 2.5 | Em `#equipe`, agente e rotina só diferem pela cor | Escrever "IA" ou "rotina" ao lado do nome | P2 | P | ◌ |

**Pronto quando** houver testes para: agente recusado após Assumir; controle mantido numa reconexão curta e solto após o prazo; rotina retomada após a tarefa curta.

## Etapa 3: retorno do que acontece

> **Feita em 24/12/2026.** Diferença do plano: no celular, com um painel aberto, os avisos ficam acima dele (ou à esquerda, com o aparelho deitado), e não sobre a barra, porque ali cobriam os botões do item.

| # | Problema | Correção | Grav. | Esf. | Prova |
|---|---|---|---|---|---|
| 3.1 | Sem conexão, a tela parece normal e os comandos somem | Faixa fixa "Sem conexão. Tentando voltar…"; `enviar` avisa quando nada foi feito | P1 | P | ✔ |
| 3.2 | Abrir o jogo já logado com o servidor fora mostra uma tela sem texto algum | Tirar `#avisos` e a faixa de dentro de `#jogo`; mostrar "Entrando no vale…" | P1 | P | ✔✔ |
| 3.3 | No celular, os avisos ficam atrás do painel aberto | Levar os avisos para logo acima da barra, com `z-index` maior, no máximo 2. Só subir o `z-index` cobre o ✕ | P1 | P | ✔✔ |
| 3.4 | "Vender" leva a pilha inteira, sem preço nem recibo | "Vender 1" e "Vender tudo por cerca de N"; mostrar o evento `venda` como aviso | P2 | P | ✔ |
| 3.5 | Gerar ou revogar chave, desistir, apagar e sair agem num clique | Um auxiliar único: o primeiro clique vira "Confirmar?" por 4 s | P2 | P | ✔ |
| 3.6 | A queda não diz a causa nem o que fazer | Levar o texto do evento `morte` para `#queda`, com uma dica | P3 | P | ✔ |

## Etapa 4: celular

> **Feita em 24/12/2026.** Falta conferir o teclado virtual (4.6) em aparelhos reais: o teste só reduziu a altura da tela, e o Safari do iPhone pode ignorar `interactive-widget`.

| # | Problema | Correção | Grav. | Esf. | Prova |
|---|---|---|---|---|---|
| 4.1 | No toque, nome e nível do alvo nunca aparecem | Guardar o alvo tocado por 4 s; em criaturas, enquanto durar a luta | P1 | P | ✔ |
| 4.2 | Nomes no cenário com cerca de 8,5 px; patente com 7 px ou menos | Piso de 12 px (nome), 11 (patente) e 13 (balão) em px de CSS. Fazer junto com 4.3 | P1 | P | ✔ |
| 4.3 | Nomes se sobrepõem quando há gente junta | Subir o rótulo que colidir; patente dos outros só ao apontar | P2 | M | ✔ |
| 4.4 | Chat ou painel cobrem o botão "Parar" em 844×390 e 320×568 | Deitado, abrir o chat ao lado da coluna; em pé, repetir o botão no topo do painel Eco | P1 | P/M | ✔ |
| 4.5 | Áreas de toque pequenas (fechar 35×26, Parar 50×25) | `@media (hover:none)` com mínimo de 44 px em botões finos, abas e fechar | P1 | P | ✔ |
| 4.6 | Teclado virtual espreme a conversa | `interactive-widget=resizes-content`, esconder o menu ao digitar, `dvh`. **Conferir em aparelho real** | P1 | M | ✔ altura reduzida, ◌ teclado real |
| 4.7 | Barra com 9 botões de 32 a 40 px e letra de 10,5 px | Em pé, tirar Perfil e Mapa, que já abrem pelo rosto e pelo minimapa | P2 | P | ✔ |
| 4.8 | Chat e painel abertos juntos se cobrem | Em tela pequena, abrir um recolhe o outro | P2 | P | ✔ |
| 4.9 | Mapa não cabe deitado e tem letras de ~6 px | Limitar pela altura; dividir a fonte pela escala de exibição | P2 | M | ✔ |
| 4.10 | Tablet deitado mostra teclas em vez de nomes | Em `hover:none`, esconder `kbd` e mostrar `small` | P2 | P | ✔ |
| 4.11 | Painel esconde o próprio personagem | Deslocar a câmera; mudar também `achar` e o toque no chão, ou o toque erra a casa | P2 | M | ✔ |
| 4.12 | Segurar e arrastar não continua a caminhada | Reenviar `ir` quando a casa mudar, no máximo a cada 200 ms | P3 | P/M | ✔ |

## Etapa 5: teclado, foco e contraste

> **Feita em 24/12/2026.** Barra de vida em `#c43955`, e não `#b8344e`: assim ela também se destaca do fundo. A opção dos atalhos fica no fim de Perícias. Falta ouvir a interface com um leitor de tela real.

| # | Problema | Correção | Grav. | Esf. | Prova |
|---|---|---|---|---|---|
| 5.1 | Cada redesenho do painel perde o foco, mesmo sem a pessoa tocar em nada | Em `desenhar`, guardar e restaurar o elemento focado (protótipo testado) | P1 | P/M | ✔✔ |
| 5.2 | Ajustar um controle pelas setas faz o personagem andar e pausa a rotina | Remover os `blur()` dos campos; depende de 5.1 | P1 | P | ✔ |
| 5.3 | Abrir e fechar painel não conduz o foco; o painel não tem nome | `aria-labelledby`; focar o título se abriu pelo teclado; devolver o foco ao botão | P1 | P | ✔ |
| 5.4 | Contraste baixo: vida (3,39), texto de exemplo (3,50), receita bloqueada (3,22) | Vida em `#b8344e`; texto de exemplo em `--fraco`; esmaecer só o ícone da receita | P2 | P | ✔ |
| 5.5 | Bordas de campos quase invisíveis (2,07:1) | `--borda-campo: #9a7da3` só em `input, select` | P2 | P | ✔ calculado |
| 5.6 | Chat não é anunciado; criador e barra de XP sem nome ou valor | `role="log"` no chat; `aria-label` no criador e na barra | P2 | P | ✔ atributos |
| 5.7 | Coletar e atacar só com mouse ou toque | Espaço age no alvo mais próximo; lista "Ir para" sob o mapa | P1 | M | ◌ mundo, ✔ mapa |
| 5.8 | Atalhos de uma letra não podem ser desligados | Opção salva no navegador; não capturar setas dentro do painel | P2 | P | ✔ |

## Etapa 6: primeiros minutos

> **Feita em 24/12/2026.** Em 6.2 entrou só a estimativa de tempo; o contrato inicial menor continua na decisão 3. Em 6.6 a opção dos atalhos foi para o Perfil junto com a saída. A lista de 6.1 aparece só para contas novas e, no celular, mostra um passo por vez. Testes em `test/primeiros.test.ts`.

| # | Problema | Correção | Grav. | Esf. | Prova |
|---|---|---|---|---|---|
| 6.1 | Quem chega não recebe objetivo nem controles | Lista "Primeiros passos" no espaço do `#comando`: andar, coletar, começar uma rotina no Eco, aceitar um contrato | P1 | M | ✔ |
| 6.2 | A primeira meta pede 110 minérios e 40 barras, sem dizer quanto demora | Mostrar a estimativa que o servidor já tem; avaliar um contrato inicial de 10 a 15 itens | P2 | P/M | ✔ |
| 6.3 | A regra do nome só aparece no erro; Esc descarta o personagem criado | Dica fixa sob o campo; guardar nome e aparência, nunca a senha | P2 | P | ✔ |
| 6.4 | Dicas com texto de máquina: "leve pao", "passo ampliar mochila" | Textos próprios para a pessoa em `resumo.ts` | P2 | P | ✔✔ |
| 6.5 | A wiki não ensina a jogar e não acha "agente", "contrato" ou "veneno" | Seção "Como jogar" e busca também nos textos | P2 | M | ✔ |
| 6.6 | "Sair da conta" fica no fim de Perícias | Mover para o Perfil | P3 | P | ✔ |

## Etapa 7: visual e uso contínuo

> **Feita em 24/12/2026.** Diferenças do plano: em 7.4 o filtro de mercado é "Só o que eu tenho", e a busca do cofre aparece com mais de cinco itens; em 7.6 o nome dos companheiros só aparece no mapa grande, porque no celular cobria os lugares; em 7.7 `Q` come o que cura mais perto do que falta, como o personagem já faz sozinho.

| # | Melhoria | Grav. | Esf. | Prova |
|---|---|---|---|---|
| 7.1 | Abas com sublinhado dourado, em vez de parecerem botões; um só visual de "selecionado" | P2 | P | ✔ CSS testado |
| 7.2 | Dourado só para humano, ação e recompensa: títulos `h3` em cor de texto com losango dourado | P2 | M | ✔ CSS testado |
| 7.3 | Mochila: comparar com o equipado ("Ataque 8 (−8)") e mostrar "Exige 21, você tem 9" | P2 | M | ✔ |
| 7.4 | Busca, filtro por tipo e "Posso fazer" em Cofre, Ofício e Mercado; quantidade livre ao retirar | P2 | M | ✔ |
| 7.5 | Ofício: ingredientes com ícone, e o que falta em destaque | P2 | M | ✔ |
| 7.6 | Mapa grande: destino, grupo, quadros e legenda | P2 | M | ✔ |
| 7.7 | Tecla `Q` e botão junto à vida para comer; moldura no alvo escolhido | P2 | M | ✔ |
| 7.8 | Ondas do Eco desenhadas depois da luz, para brilharem à noite | P3 | P | não testado |
| 7.9 | Painel do Eco com moldura verde-água; "Começar" na cor do Eco | P3 | P | não testado |
| 7.10 | Relevo de pixel nos botões principais, algarismos alinhados, rolagem na cor do jogo | P3 | P | ✔ CSS testado |
| 7.11 | Estados vazios com ícone e botão ("Ver quadros") | P3 | M | não testado |

Descartado após teste: cantos recortados com `clip-path`, porque quebram a moldura dupla.

## Ordem e dependências

- **Antes de tudo:** fechar os itens no chão, que mexem nos mesmos arquivos.
- **1 → 2 → 3** primeiro: defeitos visíveis, coração do produto e retorno ao jogador.
- **4 e 5** depois. 4.2 vai com 4.3; 5.1 vem antes de 5.2.
- **6** depois de 2 e 3, para não ensinar um fluxo que vai mudar.
- **7** por último, em partes. 2.4 pode ser adiantado: é só CSS.

## Decisões em aberto

1. ~~Rotina interrompida (2.3)~~: retoma sozinha.
2. **Prazo na queda de rede (2.2):** ficou em 60 s (`VOLTA_DO_HUMANO`, em `src/mundo.ts`); mude ali se quiser outro.
3. **Contrato inicial menor (6.2):** muda o balanceamento, não só a interface.
4. **Barra de 7 botões no celular (4.7):** depende de deixar claro que o rosto e o minimapa são tocáveis.

## O que preservar

- Arte em pixel, luz noturna, moldura dupla roxa e o cristal do Eco no centro da barra.
- Dourado para humano e verde-água para agente.
- Rotina já preenchida, que começa em dois cliques; "Mandar o Eco" cumprindo contrato com um clique.
- Mercado que explica reserva, taxa e preço antes de confirmar.
- Desktop sem sobreposições de 1024×768 a 1920×1080, e o layout próprio para celular deitado.

## Limites desta auditoria

- Chrome sem janela, com toque simulado. Faltam celular físico, teclado virtual real, Safari, Firefox e leitor de tela.
- As correções marcadas como testadas foram injetadas na página de teste, não aplicadas ao projeto.
- Os itens no chão entraram durante a auditoria e não foram avaliados.
