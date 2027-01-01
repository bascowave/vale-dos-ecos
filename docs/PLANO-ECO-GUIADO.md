# Plano técnico: jornada guiada pelo Eco

> **Status histórico (01/01/2027):** plano da base `107f9d6` entregue no PR `#129` (Eco guiado) e aprimorado nos PRs `#148`–`#156` (continuidade após reinício e guarda defensiva). Todos os módulos citados abaixo estão ativos no código atual (`internal/jogo/sessao.go`, `internal/jogo/jornada.go`, `internal/jogo/previa.go`, `internal/jogo/objetivos.go`, `internal/jogo/progresso.go`, `web/jornada.js`, `web/evolucao.js`, `web/planos.js`, `web/comparar.js`, além de `web/embed.go` e `PUBLICOS` em `internal/transporte/servidor.go`), no estado vigente em Go 1.27, VEP-v2.2, nível 50 e 41 capítulos. Veja também [DESIGN-SYSTEM.md](DESIGN-SYSTEM.md) e [ROTEIRO.md](ROTEIRO.md). O texto original abaixo é preservado como registro histórico.

Primeiro pacote do benchmark com o Alvorada. Objetivo: a experiência inteira funciona sem IA externa, e o agente por MCP continua opcional. Do Alvorada vem só a ideia de UX (objetivo guiado, painel de rendimento, comparação de peças); nenhum texto, arte ou código.

**Base:** commit `107f9d6` (`origin/main`).

**Fora do pacote:** fôlego, dificuldade, experiência, saque, economia, autenticação e classes não mudam. O formato do VEP-v2 também não: as mensagens novas são JSON frio (`OP_JSON_COLD`), como `progresso` e `rota`.

## O que já existe e fica

| Peça | Onde | O que o pacote faz com ela |
|---|---|---|
| Primeiros passos (4) | `Primeiros`, `#primeiros` | Crescem para 8, no mesmo campo e no mesmo cartão |
| Objetivos e rota | `objetivos.go` | Escolhem o próximo objetivo e montam o plano dele |
| Pré-conferência | `ConferirPlano` | A pessoa passa a vê-la antes de começar, não só o agente |
| Andamento e previsão | `progresso.go` | A mesma tabela prevê um plano ainda não iniciado |
| Rotina, grimório, Assumir/Parar/Devolver | `IniciarPlano`, painel Eco | Mesmo motor; ganham modelos, edição de passos e pausa segura |
| Balanços (`Balanco`) | `anotar` | Continuam iguais; a sessão é um registro à parte |
| Comparação na mochila, wiki | `paineis.js`, `wiki.js` | A comparação vira peça comum, usada também em Ofício e Mercado |

## O que faltava

1. A pessoa só descobria um plano impossível depois de mandar começar.
2. A rotina tinha uma tarefa só; sequência, só pelo agente.
3. Não havia medida de quem joga à mão, nem experiência por hora, nem ouro separado por origem.
4. Encomenda no mercado aparecia como gasto e, cancelada, como ganho.
5. Nada dizia o que fazer para destravar uma missão.

## Desenho

### 1. Sessão (`internal/jogo/sessao.go`)

- `DadosPersonagem.Sessao`, com `omitempty`: ficha antiga abre sem ele. Clonado em `clonarDadosPersonagem` e no retrato de `Atomico`, então transação desfeita não deixa rastro.
- **Começa** na primeira entrada ou depois de 30 min fora do vale; a rotina com o jogo fechado mantém a sessão aberta. A pessoa pode recomeçar a contagem. A sessão que termina vira uma linha no diário.
- **Ouro** por origem, em entradas e saídas. Negócio entre jogadores tem conta própria, e o ouro retido numa encomenda não é gasto nem, na volta, ganho. Vale sempre: `ouro agora − ouro no começo = entradas − saídas + recebido − pago − retido`.
- **Itens:** conseguidos, comprados, usados, vendidos e entregues, sem misturar. Mover entre mochila e cofre ou largar e pegar de volta não conta.
- **Ritmo** medido só em tempo de atividade, nos últimos 10 a 20 minutos. Com menos de 2 minutos não há número. Recomeça quando o rendimento do fôlego muda. A estimativa de nível avisa quando o fôlego muda antes dela.
- **Envio:** `{"t":"sessao"}` no máximo a cada 3 s, só se mudou e só com a aba à vista. O cliente não pergunta nada.

### 2. Jornada (`internal/jogo/jornada.go`)

- Lições: andar, lutar, curar, coletar, fabricar, contrato, rotina, equipar. Agente de IA é lição opcional e não conta.
- O servidor marca cada uma pelo que aconteceu, e reconhece o que a conta já fez: quem é antigo não refaz nada. `Primeiros` vazio continua querendo dizer "terminou ou dispensou".
- **Próximo objetivo**, nesta ordem: lição em aberto; entrega pronta; missão ou contrato em curso; missão ou contrato novo; missão travada. Traz requisitos, progresso, motivo da trava e um plano para destravar.
- `{"t":"jornada"}` é recalculado no máximo a cada 2 s, só quando algo do personagem mudou, e só vai se o resultado for outro.

### 3. Prévia (`internal/jogo/previa.go`)

- `{"t":"conferir_plano"}` devolve `{"t":"previa"}`: pode ou não começar, impedimentos, riscos, passos, tempo e ganho previstos. O material que vira peça é descontado: só aparece como ganho o que sobra. Não muda nada no personagem.
- Começar usa o `plano` de sempre: quem decide é `IniciarPlano`, que confere de novo.
- **Pausa segura:** o personagem vai a um lugar seguro e só então pausa; Retomar continua do mesmo passo. Enquanto a pausa não termina, o agente não recebe ordens.

### 4. Tela

- `web/jornada.js` (cartão e guia), `web/evolucao.js` (resumo e painel), `web/planos.js` (modelos, passos e prévia), `web/comparar.js` (atual × candidato). Todos em `embed.go` **e** `PUBLICOS`.
- Sem botão novo no menu: evolução é aba de Perícias, guia é aba do Eco.
- Tokens e classes do [design system](DESIGN-SYSTEM.md); toque de 44 px; cor nunca sozinha; foco preservado pelo redesenho de `paineis.js`.

## Provas

- Go: identidade do ouro, encomenda retida e devolvida, transação desfeita, clone, reinício, reconexão, lições em conta nova e antiga, prévia que não muda nada, pausa segura.
- Transporte: `sessao`, `jornada` e `previa` em `vale-v2`; nada repetido quando nada muda.
- Navegador, em servidor local: conta nova do primeiro passo ao primeiro contrato e plano; conta existente; manual, rotina e agente; queda de rede; celular em pé e deitado.
- `go vet`, `go test`, paridade VEP em Node e Bun, PostgreSQL 17 se houver como subir um.

## O que ficou de fora

- Tamanho dos contratos do dia: a lição sugere o menor oferecido, que num dia comum fica perto de 50 abates ou 45 barras. Mudar isso é economia.
- Entregar o primeiro contrato dentro dos 15 minutos não é garantido pelo mesmo motivo; aceitar e pôr o Eco para cumprir, sim.
