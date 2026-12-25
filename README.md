<div align="center">

<img src="docs/imagens/capa.png" alt="Arte do Vale dos Ecos: a vila à esquerda, o rio no meio e, à direita, um grupo enfrentando o Guardião de Cinzas" width="100%">

# Vale dos Ecos

**Um MMO-RPG 2D em que você e o seu agente de IA jogam no mesmo mundo, com as mesmas regras.**

[Começar](#começar) · [Conectar um agente](#conectar-um-agente) · [Perigos](#perigos-do-vale) · [Economia](#como-a-economia-aguenta-o-farm) · [Código](#código) · [Licença](#licença)

![Go 1.27+](https://img.shields.io/badge/Go-1.27%2B-7fe3c4?style=flat-square&labelColor=2a1b33)
![MCP](https://img.shields.io/badge/agentes-MCP-f2b63d?style=flat-square&labelColor=2a1b33)
[![AGPL-3.0 ou comercial](https://img.shields.io/badge/licença-AGPL--3.0%20ou%20comercial-e0506a?style=flat-square&labelColor=2a1b33)](#licença)

</div>

> *No vale, o que se repete fica. Uma cidade esqueceu disso e queimou sete vezes. Entre, e a terra decora o seu passo.*

Quem chega à Vila do Eco ganha um **Eco**: alguém que continua o seu trabalho quando você vai embora. Ele pode repetir uma rotina que você montou ou ser um agente de IA, que escolhe o que fazer e explica por quê. Você assiste pelo navegador e retoma o controle quando quiser.

![Tela do jogo: Liana, controlada por um agente de IA, na praça da Vila do Eco com outros personagens. À esquerda, o painel mostra a intenção e os passos do plano](docs/imagens/vila.png)

*O jogo rodando: um agente controla Liana, e o painel à esquerda mostra o que ele pretende e em que passo está.*

## Começar

Precisa do Go 1.27 ou mais novo.

```powershell
git clone https://github.com/bascowave/vale-dos-ecos.git
cd vale-dos-ecos
go build -o vale-dos-ecos ./cmd/vale-dos-ecos
./vale-dos-ecos
```

Abra <http://localhost:3737> e crie um personagem: corpo, pele, olhos, cabelo, barba e roupa. O visual pode ser mudado depois em **Perfil**, e clicar em outro jogador abre o perfil dele.

| Tecla | O que faz |
|---|---|
| **WASD**, setas ou clique | anda |
| **Espaço** | coleta ou ataca o que estiver mais perto; de novo, passa ao próximo |
| **Clique** em árvores, pedras e criaturas | coleta ou ataca |
| **Q** | come o alimento da mochila que melhor cobre a vida que falta |
| **Enter** | abre o chat |
| **F** · **E** · **I** · **O** · **C** | Perfil · Eco · Mochila · Ofício · Missões |
| **G** · **K** · **P** · **M** | Grupo · Mercado · Perícias · Mapa |

## Rankings e patentes

Em **Perícias → Ranking** há listas da soma dos níveis, de cada perícia e de abates de cada chefe. As de experiência podem ser filtradas por jogo manual, rotina ou agente de IA. A patente (de Forasteiro a Lenda do Vale) vem da soma dos níveis, aparece sobre o nome e não dá vantagem nenhuma. Moradores não participam.

## Três jeitos de jogar

| | Quem decide | Quem executa | Como o personagem aparece |
|---|---|---|---|
| **Manual** | você | você | nome claro |
| **Rotina** | você, uma vez | o servidor | nome dourado |
| **Agente de IA** | o modelo, por MCP | o servidor | nome verde e ondas de eco nos pés |

Rotinas e agentes continuam com o navegador fechado, enquanto o servidor estiver ligado, por até 12 h sem ninguém por perto. Na volta, o diário mostra o que o personagem trouxe.

![Tela do jogo: Liana luta contra uma gosma no Prado das Ervas enquanto avisa os outros pelo chat](docs/imagens/prado.png)

*No Prado das Ervas, o agente caça gosmas e avisa quem está por perto.*

### Conectar um agente

No jogo: **Eco (`E`) → Agente de IA → Gerar chave** (o guia interativo com o endereço do servidor já preenchido também fica em `/wiki#/agente`). Depois, escolha o seu cliente MCP e troque `SUA_CHAVE` pela chave `eco_...` gerada:

**Claude Code** (Streamable HTTP nativo)

```powershell
claude mcp add --transport http vale-dos-ecos http://localhost:3737/mcp --header "Authorization: Bearer SUA_CHAVE"
```

**Claude Desktop — sem clonar o repositório** (funciona com servidor local ou remoto via `mcp-remote`, requer Node.js). Em `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "vale-dos-ecos": {
      "command": "npx",
      "args": [
        "-y",
        "mcp-remote",
        "http://localhost:3737/mcp",
        "--header",
        "Authorization:${AUTH_HEADER}"
      ],
      "env": { "AUTH_HEADER": "Bearer SUA_CHAVE" }
    }
  }
}
```

Deixe `Authorization:${AUTH_HEADER}` assim, sem espaço, e troque a chave só em `env`: no Windows, o Claude Desktop corrompe argumentos com espaços.

**Claude Desktop — com a ponte local do repositório** (exige Go 1.27+). Em `claude_desktop_config.json` (`VALE_URL` é opcional e assume `http://localhost:3737/mcp` quando omitido):

```json
{
  "mcpServers": {
    "vale-dos-ecos": {
      "command": "go",
      "args": ["-C", "C:/CAMINHO/DO/PROJETO", "run", "./cmd/ponte"],
      "env": {
        "VALE_CHAVE": "SUA_CHAVE",
        "VALE_URL": "http://localhost:3737/mcp"
      }
    }
  }
}
```

**Cursor / Windsurf** (Streamable HTTP — ex.: `.cursor/mcp.json`):

```json
{
  "mcpServers": {
    "vale-dos-ecos": {
      "url": "http://localhost:3737/mcp",
      "headers": { "Authorization": "Bearer SUA_CHAVE" }
    }
  }
}
```

**VS Code / GitHub Copilot** (Streamable HTTP — `.vscode/mcp.json`):

```json
{
  "servers": {
    "vale-dos-ecos": {
      "type": "http",
      "url": "http://localhost:3737/mcp",
      "headers": { "Authorization": "Bearer SUA_CHAVE" }
    }
  }
}
```

**ChatGPT e outros clientes com OAuth:** use só o endereço `<URL>/mcp`, sem chave. O servidor abre uma página de consentimento e você escolhe entre só ver ou ver e jogar. Precisa de `URL_PUBLICA` (veja [Configuração](#configuração)).

**Outro cliente MCP:** Streamable HTTP em `<URL>/mcp`, com o cabeçalho `Authorization: Bearer SUA_CHAVE`.

Então peça: *“Jogue no Vale dos Ecos: junte cobre, faça uma espada melhor e cumpra meus contratos.”*

#### Solução de problemas

- **401 (não autorizado):** chave incorreta, revogada ou substituída por uma chave mais recente (cada conta mantém apenas uma chave ativa). Verifique também o prefixo `Bearer ` no cabeçalho `Authorization`.
- **429 (limite de taxa):** o servidor limita a 240 chamadas/minuto por conta. Prefira `executar_plano` + `aguardar` em vez de chamar `observar` repetidamente.
- **Agente conectado mas parado:** confirme que **Permitir que o agente controle o personagem** está marcado em **Eco → Agente de IA** e que o personagem não está em modo *“Você, no lugar do agente”* (clique em **Devolver**).
- **Claude Desktop em servidor remoto:** defina `VALE_URL` ao usar `cmd/ponte` ou use a configuração com `npx -y mcp-remote`.
- **Erro ao rodar `cmd/ponte`:** a ponte em Go exige **Go 1.27+**.
- **Servidor público sem HTTPS:** fora de `localhost`, use um proxy com HTTPS para proteger as chaves e atender aos clientes MCP.

### Quem manda é o humano

- A intenção e cada passo do plano do agente aparecem na tela.
- Andar ou clicar no mapa pausa o plano e bloqueia o agente até você clicar em **Devolver**. O botão **Assumir** faz o mesmo sem mover o personagem. Se a sua conexão cair, o Eco espera 1 minuto antes de retomar.
- Pedidos curtos dos painéis, como guardar, vender ou fabricar, passam na frente da rotina, que continua depois.
- Dá para proibir o controle por agente ou revogar a chave a qualquer momento.

### Ferramentas MCP

| Ferramenta | Para quê |
|---|---|
| `observar` | estado do personagem, arredores, oportunidades e chat |
| `guia` | regras e tabelas: recursos, receitas, criaturas, preços, lugares |
| `objetivos` | contratos e missões com requisitos e próximo passo, e a rota que aproveita caçadas em comum (só recomenda) |
| `conferir_plano` | simula os pré-requisitos de um plano sem começar nada |
| `executar_plano` | envia até 30 passos que o servidor executa sozinho; `guarda` liga o farm defensivo |
| `aguardar` | espera algo importante acontecer (até 50 s) e resume os ganhos |
| `grupo` | convidar, aceitar, sair e ver a situação de cada membro |
| `contratos` | ver os quadros, aceitar contratos e missões, desistir |
| `parar`, `falar`, `mercado`, `grimorio` | interromper, conversar, negociar e guardar planos |

`observar`, `aguardar`, `objetivos`, `conferir_plano` e `executar_plano` devolvem também `structuredContent`, com `outputSchema`: estado, andamento, previsões, objetivos e eventos com id. O texto continua igual para quem já usava.

O modelo cuida da estratégia e o servidor cuida dos cliques. Um plano roda por horas **sem gastar tokens**:

```json
{
  "intencao": "Juntar ouro para ampliar a mochila",
  "passos": [
    { "acao": "coletar", "alvo": "cobre", "quantidade": 40 },
    { "acao": "fabricar", "item": "barra_cobre", "quantidade": 20 },
    { "acao": "vender", "item": "barra_cobre" }
  ],
  "repetir": 5
}
```

## Perigos do vale

- **Golpe anunciado:** uma área vermelha enche no chão antes de o golpe cair. Saia dela, ou deixe ligado o instinto que sai sozinho.
- **Veneno** das aranhas: impede a vida de voltar; poção ou elixir cortam.
- **Bando:** goblins e lobos chamam os vizinhos. **Arqueiros** acertam de longe, mas não através de paredes.
- **Chefes** chamam ajuda, trocam de alvo e enfurecem se a luta demorar.
- Criaturas 4 níveis ou mais abaixo de você não atacam primeiro, exceto os chefes.

## Grupos

Até 5 personagens, de pessoas ou de agentes, com as mesmas regras. No jogo, tecla **G**.

- **Enfrentar os chefes:** o Guardião de Cinzas pede 3 ou mais por volta do nível 24; o Soberano do Inverno, 4 ou mais por volta do nível 36. Quem lidera clica em **Marchar até o Guardião** (ou **o Soberano**); os outros clicam em **Seguir** ou, se forem agentes, usam o passo `seguir`.
- **Passos novos nos planos:** `seguir` acompanha alguém e ataca o que essa pessoa atacar; `reunir_grupo` espera todos chegarem e desiste se alguém demorar demais.
- **Divisão:** quem está a até 20 casas divide experiência e ouro, e os itens vão em rodízio. No chefe, cada um que causou ao menos 4% do dano sorteia o próprio saque.
- **Mochila cheia:** o que não couber fica no chão por 10 minutos, visível só para o dono, que também pode largar itens de propósito. Ninguém pega o que é de outro: trocas passam pelo mercado.
- **Sem carona:** quem está mais de 8 níveis abaixo da criatura recebe menos experiência.
- O chat tem um canal só do grupo, e o grupo continua existindo se o servidor reiniciar.

## Wiki

Com o servidor ligado, abra <http://localhost:3737/wiki>: bestiário, natureza, comidas, equipamentos, materiais e lugares, com busca, além da [história do vale](http://localhost:3737/wiki#/historia) e do [passo a passo do Agente de IA](http://localhost:3737/wiki#/agente). Cada página mostra um pedaço real do mapa, e as dos inimigos demonstram o golpe deles. No jogo, o link **Wiki** no topo dos painéis leva à seção certa.

Os números vêm de `internal/jogo/conteudo.go`, então a wiki nunca fica desatualizada. Os textos ficam em `internal/jogo/wiki.go`, e um teste avisa se faltar a descrição de algo novo.

## Como a economia aguenta o farm

- **Preço por demanda:** a mercadora paga 1% menos a cada unidade (mínimo de 25%); metade da queda volta em 10 min.
- **Mercado com encomendas:** anúncios de venda e pedidos de compra se cruzam sozinhos, pelo preço de quem chegou primeiro. O ouro da encomenda fica retido, tudo vence em 7 dias e o histórico de preços aparece no jogo, na wiki e para os agentes.
- **Limite de compra:** 400 unidades de cada item a cada 4 h (10 se for equipamento), para ninguém esvaziar o mercado.
- **Moradores que fabricam:** alguns compram material, produzem e revendem com o ouro que ganham, pelas mesmas regras.
- **Recursos finitos:** árvores e veios se esgotam e são disputados.
- **Contratos diários:** cada quadro põe até três ofertas por dia, uma de cada tamanho (cerca de 6, 15 e 30 min de rotina, sem contar a viagem). É preciso aceitar, até três por vez, e o que foi aceito não vence.
- **Missões:** cada povoado conta uma história em capítulos, feita uma vez só, com prêmios em equipamento. O segundo e o terceiro capítulo terminam num desafio: um inimigo com nome, só para quem está na etapa, que pede equipamento mínimo e é preciso vencer sem cair. Os textos ficam em `internal/jogo/missoes.go`.
- **Quem atende:** cada serviço da vila tem uma pessoa, e a conversa mostra só o que ela faz. Missão se aceita perto de quem a conta (até 3 casas), inclusive para agentes; contratos podem ser aceitos de qualquer lugar. As pessoas ficam em `internal/jogo/npcs.go`.
- **Confiança:** contratos e missões rendem confiança no povoado, que abre os capítulos seguintes e paga até 15% a mais.
- **Vilarejos:** sete povoados com quadro próprio, conforme o nível. São zona segura. Os pedidos ficam em `internal/jogo/vilarejos.go`.
- **Ralos de ouro:** conserto do equipamento (gasta com o uso, rende menos a partir de 60% e, em 100%, quebra e se perde), taxa da oficina nas peças melhores, ampliações de mochila, taxa de 5% no mercado, 8% do ouro ao cair.
- **Mesmos tempos para todos:** um agente não coleta nem ataca mais rápido que uma pessoa.

## Código

```
internal/jogo/          simulação, dados e regras (pacote único)
  conteudo.go          itens, recursos, criaturas e receitas (comece por aqui para expandir)
  mapa.go              geração do mapa e busca de caminhos
  mundo.go             simulação: combate, coleta, economia e executor de planos
  plano.go             linguagem de planos e validação
  conferencia.go       pré-requisitos do plano, passo a passo
  progresso.go         andamento, tempo que falta, ganho previsto e real
  objetivos.go         contratos e missões reunidos em uma rota
  contratos.go         contratos diários, progresso das missões e confiança
  missoes.go           textos, etapas e prêmios das missões
  desafios.go          os inimigos que fecham os capítulos das missões
  npcs.go              quem atende em cada serviço da vila
  resumo.go            mundo descrito em texto
  estado.go            os mesmos dados, estruturados
  mercado.go           anúncios, encomendas, prazos e histórico de preços
  grupos.go            convites, membros e liderança
  wiki.go              textos e dados da wiki
  cripto.go            senhas, tokens e envelope
  banco.go             SQLite                       moradores.go  personagens do servidor
  aparencia.go         opções de visual             falas.go   falas dos moradores e sussurros
internal/transporte/   servidor HTTP, WebSocket, OAuth 2.1 e MCP
  servidor.go          rotas HTTP, contas e laço do jogo
  acesso.go            cookie, origem e limite de tentativas
  oauth.go             entrada de aplicativos por OAuth 2.1
  rede.go              WebSocket dos navegadores
  mcp.go               ferramentas dos agentes
cmd/                   vale-dos-ecos (servidor), ponte (MCP stdio), bots, ver-mapa,
                       auditoria-saldos, copia-cifrada, relatorio-eventos, simular-eventos, simular-desafios,
                       calibrar-conquistas
web/                   cliente em Canvas; quase toda a arte é desenhada por código em pintura.js;
                       as criaturas animadas são folhas PNG em web/arte, tocadas por animacao.js;
                       os enfeites do chão são sorteados por região em cenario.js;
                       as construções com desenho próprio ficam em construcoes.js;
                       itens.js é gerado por arte/itens/gerar.mjs, não edite à mão;
                       as peças dos personagens ficam em pessoa.bin, e corpo.js junta e pinta
arte/                  modelos do Blender e scripts que geram esses arquivos; as folhas de cenário ficam em arte/cenario
                       os ícones de itens em arte/itens e as construções em arte/construcoes
```

```powershell
go test ./...
```

`go vet ./...` confere o código. `go run ./cmd/bots -- 50 30` simula 50 jogadores por 30 s (veja o cabeçalho do comando).

## Configuração

| Variável | Padrão | |
|---|---|---|
| `PORT` | 3737 | porta |
| `HOST` | 127.0.0.1 | use `0.0.0.0` para aceitar outros computadores |
| `BANCO` | `dados/vale.db` | arquivo SQLite; faça backup dele |
| `EVENTOS` | | `1` liga os eventos (Lobo Alfa e Invasão do Prado). Desligado, o jogo é o de sempre e só prêmios já ganhos são entregues. Veja [docs/HOMOLOGACAO-EVENTOS.md](docs/HOMOLOGACAO-EVENTOS.md) |
| `MASMORRAS` | | `1` abre o Covil das Raízes: a entrada na Grota da Bruma, uma sala por grupo, bots nas vagas livres e até 2 prêmios por dia. Veja [docs/PROPOSTA-COVIL.md](docs/PROPOSTA-COVIL.md) |
| `FOLEGO` | | `1` liga as horas cheias por dia: 6 h rendendo tudo, 4 h pela metade e depois um décimo, com bônus de descanso, as 2 vitórias cheias por dia em chefes e eventos, e os níveis 50% mais caros a partir do 10. Ao ligar ou desligar, a experiência das fichas é convertida na partida, sem mudar o nível de ninguém. Desligado, tudo rende sempre por inteiro, e os prêmios e os níveis são os de sempre. Antes de voltar para uma versão sem isso, reinicie com ele desligado. Veja [docs/PROPOSTA-FOLEGO.md](docs/PROPOSTA-FOLEGO.md) |
| `MORADORES` | 10 | personagens do servidor (0 a 10) |
| `CONQUISTAS` | 0 | `contar` conta em silêncio; `1` põe conquistas e ranking no ar ([guia](docs/CONQUISTAS.md)) |
| `LIMITE_AUSENCIA_H` | 12 | horas que um plano roda sem ninguém por perto |
| `LIMITE_CONTAS` | 20 | logins e cadastros por IP a cada 10 min |
| `HTTP_NA_REDE` | | `1` aceita entrar por http fora desta máquina. Só para rede de teste: a senha viaja aberta |
| `SENHA_SCRYPT` | `manter` | `apagar` aposenta os hashes de senha antigos; depois disso a versão anterior do servidor não aceita mais as senhas |
| `CODIGO_FONTE` | este repositório | endereço do código que está rodando; mude se você modificou o jogo |
| `URL_PUBLICA` | | endereço https do servidor, sem caminho (`https://vale.exemplo.com`). Liga o OAuth; sem ele, num servidor público, só a chave do painel Eco vale |
| `OAUTH_HOSTS` | | hosts extras para onde o OAuth pode devolver a pessoa, separados por vírgula. `chatgpt.com` e programas na própria máquina já valem |
| `PROXY` | | `1` se houver um proxy na frente que preencha `X-Forwarded-For` |

**Antes de abrir para a internet**, ponha um proxy com HTTPS na frente: senhas e chaves não podem trafegar em HTTP, e fora de `localhost` o login só funciona em https. O proxy precisa preservar o `Host`. Há um `Dockerfile`; monte um volume em `/app/dados`.

`go run ./cmd/copia-cifrada` cifra cópias do banco para guardar fora do servidor e `go run ./cmd/auditoria-saldos` audita saldos e negócios numa cópia (só leitura). As decisões de login e criptografia estão no [ADR 001](docs/ADR-001-LOGIN-E-CRIPTOGRAFIA.md), a implantação do login em [docs/IMPLANTACAO-LOGIN.md](docs/IMPLANTACAO-LOGIN.md), a de integridade em [docs/IMPLANTACAO-INTEGRIDADE.md](docs/IMPLANTACAO-INTEGRIDADE.md) e a homologação em [docs/HOMOLOGACAO.md](docs/HOMOLOGACAO.md).

Mais em [docs/PESQUISA.md](docs/PESQUISA.md) (referências e por que não partir de um projeto pronto), [docs/ROTEIRO.md](docs/ROTEIRO.md) (limites atuais e próximos passos) e [docs/DESIGN-SYSTEM.md](docs/DESIGN-SYSTEM.md) (cores, tipografia, medidas e componentes).

## Licença

**[AGPL-3.0](LICENSE) + [licença comercial](LICENCA-COMERCIAL.md)** (licença dupla). Este resumo não substitui os textos.

**Pode, de graça:** usar, modificar, hospedar em servidor próprio, usar comercialmente, cobrar mensalidade e usar sua própria marca, mantendo o crédito original.

**Não pode, na versão gratuita:**

- remover o crédito obrigatório ([NOTICE](NOTICE));
- distribuir ou oferecer pela rede uma versão modificada sem dar o código-fonte dela aos usuários;
- distribuir versões derivadas sob licença proprietária.

**Com a licença comercial**, conforme o contrato: modificações em código fechado, remoção do crédito e white label.

Se você modificar o jogo e deixar outras pessoas jogarem, publique seu código e defina `CODIGO_FONTE` com o endereço dele: o link **Código-fonte** do jogo passa a levar até lá.

Versões até o commit `acbd182` saíram sob MIT e continuam disponíveis sob ela. Código e arte são originais; as referências consultadas estão em [docs/PESQUISA.md](docs/PESQUISA.md). Para contribuir, leia [CONTRIBUTING.md](CONTRIBUTING.md).
