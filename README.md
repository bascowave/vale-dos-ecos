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

Fora de `localhost` (`127.0.0.1`/`::1`), a ponte exige `https://` para não enviar a chave em texto aberto; para testes em rede local isolada, defina `VALE_PERMITIR_HTTP=1` em `env`.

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
- **Claude Desktop em servidor remoto:** defina `VALE_URL` com `https://` ao usar `cmd/ponte` (fora de `localhost`/`127.0.0.1`/`::1`, `http://` é recusado sem `VALE_PERMITIR_HTTP=1`, que deve ser usado apenas em rede isolada de teste) ou use a configuração com `npx -y mcp-remote`.
- **Erro ao rodar `cmd/ponte`:** a ponte em Go exige **Go 1.27+**.
- **Servidor público sem HTTPS:** fora de `localhost`, use um proxy com HTTPS para proteger as chaves e atender aos clientes MCP.

### Quem manda é o humano

- A intenção e cada passo do plano do agente aparecem na tela.
- Andar ou clicar no mapa pausa o plano e bloqueia o agente até você clicar em **Devolver**. O botão **Assumir** faz o mesmo sem mover o personagem. Se a sua conexão cair, o Eco espera 1 minuto antes de retomar.
- **Pausar** leva o personagem a um lugar seguro antes de parar. Enquanto isso, o agente não recebe ordens novas.
- Todo plano montado na tela passa pela prévia: ela mostra os passos, o tempo, o que rende e o que impede, antes de começar.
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
- **Liderança:** se quem lidera sai do vale e não volta em 1 minuto, a liderança passa para outro membro presente.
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
- **Missões:** cada povoado conta uma história em capítulos, feita uma vez só, com prêmios em equipamento. A partir do segundo, quase todo capítulo termina num desafio: um inimigo com nome, só para quem está na etapa, que pede equipamento mínimo e é preciso vencer sem cair. Os textos ficam em `internal/jogo/missoes.go`.
- **Escutar e dizer:** algumas etapas pedem ficar parado num lugar até ouvir, ou escrever no chat o que alguém espera. O que se diz ali só o destinatário ouve, e vale igual para pessoa e agente.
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
  recado.go            as etapas de escutar e de dizer
  npcs.go              quem atende em cada serviço da vila
  resumo.go            mundo descrito em texto
  estado.go            os mesmos dados, estruturados
  mercado.go           anúncios, encomendas, prazos e histórico de preços
  grupos.go            convites, membros e liderança
  wiki.go              textos e dados da wiki
  cripto.go            senhas, tokens e envelope
  banco.go             SQLite                       banco_pg.go  PostgreSQL 17 (DATABASE_URL)
  snapshot.go          snapshot imutável p/ rede    moradores.go personagens do servidor
  aparencia.go         opções de visual             falas.go     falas dos moradores e sussurros
internal/protocolo/    codec binário VEP-v2 (stdlib pura, espelho de web/protocolo.js)
internal/transporte/   servidor HTTP, WebSocket, OAuth 2.1 e MCP
  servidor.go          rotas HTTP, contas, cache estático gzip e laço do jogo
  acesso.go            cookie, origem e limite de tentativas
  oauth.go             entrada de aplicativos por OAuth 2.1
  rede.go              WebSocket dos navegadores (VEP-v2 + fallback vale-v1, pipeline 2 fases)
  envio.go             escritor assíncrono limitado por socket (G2, close-on-overflow)
  mcp.go               ferramentas dos agentes (Streamable HTTP, lote <= 10)
protocol/              contrato VEP-v2 (vep-v2.json), vetores de ouro (vectors.json) e paridade JS (test_parity.mjs)
cmd/                   vale-dos-ecos (servidor), ponte (MCP stdio), bots, ver-mapa,
                       auditoria-saldos, copia-cifrada, importar-postgres, relatorio-eventos, simular-eventos, simular-desafios,
                       simular-historia, calibrar-conquistas
web/                   cliente em Canvas (ES Modules vanilla, zero bundler);
                       protocolo.js e rede.js implementam VEP-v2 resiliente com fallback vale-v1;
                       dom.js centraliza criação segura de DOM;
                       quase toda a arte é desenhada por código em pintura.js;
                       as criaturas animadas são folhas PNG em web/arte, tocadas por animacao.js;
                       os enfeites do chão são sorteados por região em cenario.js, e a luz e o ar de cada uma ficam em atmosfera.js;
                       as construções com desenho próprio ficam em construcoes.js;
                       itens.js é gerado por arte/itens/gerar.mjs, não edite à mão;
                       as peças dos personagens ficam em pessoa.bin, e corpo.js junta e pinta
deploy/                stack de produção VPS (docker-compose.vps.yml, postgresql.conf, Caddyfile, backup-pg.sh)
arte/                  modelos do Blender e scripts que geram esses arquivos; as folhas de cenário ficam em arte/cenario
                       os ícones de itens em arte/itens e as construções em arte/construcoes;
                       python arte/folha.py <arquivo.mjs> grava uma folha e a copia para web/arte
```

```powershell
go test ./...
node protocol/test_parity.mjs
bun protocol/test_parity.mjs
```

`go vet ./...` confere o código e `node protocol/test_parity.mjs` valida a paridade bit-a-bit do protocolo VEP-v2 entre Go e JS; o CI repete o teste com `bun`, que usa o motor do Safari (com `TEST_DATABASE_URL`, `go test ./internal/jogo/...` também executa a suíte de integração contra PostgreSQL 17). `go run ./cmd/bots -- 50 30` simula 50 jogadores por 30 s (veja o cabeçalho do comando).

## Configuração

| Variável | Padrão | |
|---|---|---|
| `PORT` | 3737 | porta |
| `HOST` | 127.0.0.1 | use `0.0.0.0` para aceitar outros computadores |
| `DATABASE_URL` | | URL PostgreSQL 17 para produção (`postgres://usuario:senha@host:5432/banco?sslmode=disable`); sobrepõe `BANCO` |
| `BANCO` | `dados/vale.db` | arquivo SQLite usado quando `DATABASE_URL` não está definida (`:memory:` em memória); faça backup dele |
| `ARGON_CONCORRENCIA` | 1 | hashes Argon2id simultâneos no login/cadastro (`1` a `4`, ~46 MiB cada; fila de 40 responde `503 Retry-After: 5`) |
| `SONDA` | | `1` ativa sonda de diagnóstico de ticks lentos/CPU do host nos primeiros 15 min após o boot |
| `EVENTOS` | | `1` liga os eventos (Lobo Alfa e Invasão do Prado). Desligado, o jogo é o de sempre e só prêmios já ganhos são entregues. Veja [docs/HOMOLOGACAO-EVENTOS.md](docs/HOMOLOGACAO-EVENTOS.md) |
| `MASMORRAS` | | `1` abre as masmorras: o Covil das Raízes, na Grota da Bruma (dá equipamento), o Cofre das Cinzas, nas Ruínas de Cinza (dá ouro), e a Mina Congelada, nas Minas Altas (dá recursos raros). Uma sala por grupo, três dificuldades, bots nas vagas livres e até 2 prêmios por dia. Veja [docs/PROPOSTA-COVIL.md](docs/PROPOSTA-COVIL.md), [docs/PROPOSTA-COFRE.md](docs/PROPOSTA-COFRE.md) e [docs/PROPOSTA-MINA.md](docs/PROPOSTA-MINA.md) |
| `FOLEGO` | | `1` liga as horas cheias por dia: 6 h rendendo tudo, 4 h pela metade e depois um décimo, com bônus de descanso, as 2 vitórias cheias por dia em chefes e eventos, e os níveis 50% mais caros a partir do 10. Ao ligar ou desligar, a experiência das fichas é convertida na partida, sem mudar o nível de ninguém. Desligado, tudo rende sempre por inteiro, e os prêmios e os níveis são os de sempre. Antes de voltar para uma versão sem isso, reinicie com ele desligado. Veja [docs/PROPOSTA-FOLEGO.md](docs/PROPOSTA-FOLEGO.md) |
| `MORADORES` | 10 | personagens do servidor (0 a 10) |
| `CONQUISTAS` | 0 | `contar` conta em silêncio; `1` põe conquistas e ranking no ar ([guia](docs/CONQUISTAS.md)) |
| `MODERADORES` | | contas com cargo de moderador, separadas por vírgula (`Basco`). Veem o vale inteiro em `/moderacao` e, pelo MCP, na ferramenta `moderar`: alertas, jogadores, chat do vale e relatos. A conta precisa existir quando o servidor parte |
| `LIMITE_AUSENCIA_H` | 12 | horas que um plano roda sem ninguém por perto |
| `LIMITE_CONTAS` | 20 | logins e cadastros por IP a cada 10 min |
| `HTTP_NA_REDE` | | `1` aceita entrar por http fora desta máquina. Só para rede de teste: a senha viaja aberta |
| `SENHA_SCRYPT` | `manter` | `apagar` aposenta os hashes de senha antigos; depois disso a versão anterior do servidor não aceita mais as senhas |
| `HIBP_ATIVO` | `1` | `0` desliga a consulta anônima (k-anonymity) de senhas vazadas no cadastro e na troca de senha |
| `MFA_ENCRYPTION_KEYS` | | chaves mestras do cofre AES-256-GCM de MFA (`v1:<chave-32B-base64url>,v2:<chave>`); guarde backup separado do banco (veja [docs/IMPLANTACAO-LOGIN.md](docs/IMPLANTACAO-LOGIN.md)) |
| `MFA_ENCRYPTION_ACTIVE` | | identificador da chave ativa em `MFA_ENCRYPTION_KEYS` (ex.: `v1`) para cifrar e rotacionar segredos TOTP |
| `CODIGO_FONTE` | este repositório | endereço do código que está rodando; mude se você modificou o jogo |
| `URL_PUBLICA` | | endereço https do servidor, sem caminho (`https://vale.exemplo.com`). Liga o OAuth, o login com Google e links de recuperação por e-mail; sem ele, num servidor público, só a chave do painel Eco vale |
| `OAUTH_HOSTS` | | hosts extras para onde o OAuth pode devolver a pessoa, separados por vírgula. `chatgpt.com` e programas na própria máquina já valem |
| `GOOGLE_CLIENT_ID` / `GOOGLE_CLIENT_SECRET` | | credenciais OAuth 2.0/OIDC do Google (opcionais; callback `<URL_PUBLICA>/auth/google/callback`). Sem elas o botão Google fica oculto |
| `EMAIL_REMETENTE` | | remetente transacional (ex.: `Vale dos Ecos <nao-responder@valedosecos.com>`), obrigatório quando algum provedor de e-mail está configurado |
| `EMAIL_PROVEDOR` | `brevo,resend,smtp` | ordem ou seleção explícita de provedores de e-mail (ex.: `brevo`, `brevo,resend`, `brevo,smtp`); vazio encadeia automaticamente os configurados com fallback |
| `EMAIL_BREVO_API_KEY` (ou `BREVO_API_KEY`) | | chave da API HTTP v3 da Brevo para envio transacional (padrão recomendado; veja limites e fallback em [docs/IMPLANTACAO-LOGIN.md](docs/IMPLANTACAO-LOGIN.md)) |
| `EMAIL_BREVO_URL` | `https://api.brevo.com/v3/smtp/email` | endpoint customizado da API da Brevo (opcional) |
| `EMAIL_RESEND_API_KEY` | | chave da API HTTP da Resend para envio transacional ou fallback automático (opcional) |
| `EMAIL_SMTP_HOST` / `EMAIL_SMTP_PORT` / `EMAIL_SMTP_USER` / `EMAIL_SMTP_PASS` / `EMAIL_SMTP_TLS` | porta `587`, `starttls` | alternativa ou fallback SMTP com TLS/STARTTLS (Brevo SMTP Relay `smtp-relay.brevo.com`, SES, Postmark etc.) |
| `PROXY` | | `1` se houver um proxy na frente que preencha `X-Forwarded-For` |
| `PROXY_SEGREDO` | | segredo compartilhado (>= 16 caracteres) com proxy de borda (ex.: Cloudflare Pages `_worker.js`) para autenticar `X-Vale-Client-IP` no limite de tentativas |

### Implantação em VPS (PostgreSQL 17 + Caddy)

Para produção numa VPS (`2 vCPU / 12 GB RAM / 100 GB NVMe / 5 TB/mês egress`), a pasta `deploy/` traz a stack pronta com **PostgreSQL 17**, **binário Go** e **Caddy 2** (TLS 1.3 + HTTP/2 + WebSocket):

```sh
# crie deploy/.env com POSTGRES_PASSWORD, DOMINIO e URL_PUBLICA
docker compose -f deploy/docker-compose.vps.yml --env-file deploy/.env up -d --build
```

O fôlego vem ligado nesta stack; `FOLEGO=0` em `deploy/.env` desliga.

**Trazer os jogadores do SQLite.** Faça isto antes do primeiro `up` do jogo, porque o importador só aceita um banco vazio. Pare o servidor antigo e copie a pasta `dados` inteira (o `vale.db` e, se existirem, o `-wal` e o `-shm`) para a VPS:

```sh
C="docker compose -f deploy/docker-compose.vps.yml --env-file deploy/.env"
$C up -d --wait postgres
$C run --rm --build --no-deps --user root -v /caminho/dados:/origem vale-dos-ecos ./importar-postgres /origem/vale.db
$C up -d --build
```

Contas, senhas, sessões, chaves, personagens, mercado, conquistas e eventos vão juntos, com os mesmos ids. O arquivo de origem não é alterado, e se algo falhar nada fica gravado no destino. Fora do Docker: `DATABASE_URL=... go run ./cmd/importar-postgres dados/vale.db`.

- Ajuste de banco: [deploy/postgresql.conf](deploy/postgresql.conf) (`max_connections=40`, `shared_buffers=2GB`, `wal_compression=lz4`, autovacuum ajustado aos lotes de 15 s).
- Proxy reverso: [deploy/Caddyfile](deploy/Caddyfile) (preserva `Host`, headers de segurança e não recomprime estáticos nem `pessoa.bin`).
- Backup diário verificado (`pg_dump -Fc` + `pg_restore --list`, 7 diários + 4 semanais, envio opcional ao Cloudflare R2): [deploy/backup-pg.sh](deploy/backup-pg.sh) e [docs/BACKUP-CLOUDFLARE-R2.md](docs/BACKUP-CLOUDFLARE-R2.md).

**Antes de abrir para a internet**, ponha um proxy com HTTPS na frente: senhas e chaves não podem trafegar em HTTP, e fora de `localhost` o login só funciona em https. O proxy precisa preservar o `Host`. Se rodar em contêiner avulso com SQLite, monte um volume em `/app/dados`.

Para bancos SQLite, `go run ./cmd/copia-cifrada` cifra cópias do banco para guardar fora do servidor e `go run ./cmd/auditoria-saldos` audita saldos e negócios numa cópia (só leitura). As decisões de login e criptografia estão no [ADR 001](docs/ADR-001-LOGIN-E-CRIPTOGRAFIA.md), a implantação do login em [docs/IMPLANTACAO-LOGIN.md](docs/IMPLANTACAO-LOGIN.md), a de integridade em [docs/IMPLANTACAO-INTEGRIDADE.md](docs/IMPLANTACAO-INTEGRIDADE.md), o guia de Cloudflare Pages + Dokploy/Traefik em [docs/IMPLANTACAO-CLOUDFLARE-PAGES.md](docs/IMPLANTACAO-CLOUDFLARE-PAGES.md), o backup off-site no Cloudflare R2 em [docs/BACKUP-CLOUDFLARE-R2.md](docs/BACKUP-CLOUDFLARE-R2.md) e a homologação em [docs/HOMOLOGACAO.md](docs/HOMOLOGACAO.md).

Documentação de engenharia e desempenho: [docs/PROTOCOLO-VEP-V2.md](docs/PROTOCOLO-VEP-V2.md) (especificação do protocolo binário híbrido VEP-v2), [docs/BENCHMARKS-VPS.md](docs/BENCHMARKS-VPS.md) (provas de carga reais com k6 e PostgreSQL em 2 vCPU), [AGENTS.md](AGENTS.md) e [CLAUDE.md](CLAUDE.md) (manual de arquitetura e invariantes).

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
