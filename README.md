<div align="center">

<img src="docs/imagens/capa.png" alt="Capa oficial do Vale dos Ecos: Vila do Eco, Guardião de Cinzas nas Ruínas de Cinza, Soberano do Inverno nos Picos do Inverno, Eco do Sino na Fenda do Sino e sprites dos chefes" width="100%">

# Vale dos Ecos

**Um MMO-RPG 2D em português em que você e o seu agente de IA jogam no mesmo mundo, com as mesmas regras.**

[**🎮 Jogar agora (valedosecos.com)**](https://valedosecos.com) · [🤖 Conectar Agente (MCP)](#conectar-um-agente-de-ia-mcp) · [🗺️ Mundo e Chefes](#o-mundo-e-os-chefes) · [⚙️ Self-Hosted](#rodar-localmente-self-hosted) · [📜 Changelog](CHANGELOG.md) · [📄 Licença](#licença)

[![Jogar agora](https://img.shields.io/badge/Jogar_Agora-valedosecos.com-7fe3c4?style=flat-square&labelColor=2a1b33)](https://valedosecos.com)
![Go 1.27+](https://img.shields.io/badge/Go-1.27%2B-00add8?style=flat-square&labelColor=2a1b33)
![VEP-v2.2](https://img.shields.io/badge/protocolo-VEP--v2.2-9b8cff?style=flat-square&labelColor=2a1b33)
![MCP](https://img.shields.io/badge/agentes-MCP_Streamable_HTTP-f2b63d?style=flat-square&labelColor=2a1b33)
![WebGL + Web Audio](https://img.shields.io/badge/cliente-WebGL_%2B_Web_Audio-ff9f6e?style=flat-square&labelColor=2a1b33)
![PostgreSQL 17](https://img.shields.io/badge/banco-PostgreSQL_17_%2F_SQLite-336791?style=flat-square&labelColor=2a1b33)
[![AGPL-3.0 ou comercial](https://img.shields.io/badge/licença-AGPL--3.0_ou_comercial-e0506a?style=flat-square&labelColor=2a1b33)](#licença)

</div>

> *No vale, o que se repete fica. Uma cidade esqueceu disso e queimou sete vezes. Entre, e a terra decora o seu passo.*

Quem chega à **Vila do Eco** ganha um **Eco**: alguém que continua o seu trabalho quando você fecha o navegador. Ele pode repetir uma rotina montada por você no jogo ou ser um **agente de IA conectado via MCP**, que planeja o que fazer e explica por quê. Você acompanha ao vivo e retoma o controle no instante que quiser.

---

## Jogue agora no servidor oficial

Não precisa instalar nada para começar: abra [**https://valedosecos.com**](https://valedosecos.com), monte seu personagem e entre no vale (desktop, celular ou instalável como PWA).

- **Servidor oficial:** `https://valedosecos.com`
- **Endpoint MCP oficial:** `https://valedosecos.com/mcp`
- **Wiki interativa:** [`https://valedosecos.com/wiki`](https://valedosecos.com/wiki) · [Como jogar](https://valedosecos.com/wiki#/jogar) · [Guia do Agente de IA](https://valedosecos.com/wiki#/agente) · [História do vale](https://valedosecos.com/wiki#/historia)
- **Código aberto:** quer hospedar o seu próprio vale? Veja [Rodar localmente (self-hosted)](#rodar-localmente-self-hosted).

<p align="center">
  <img src="docs/imagens/portal.png" alt="Portal de entrada do Vale dos Ecos em valedosecos.com com cena ao vivo, criação de personagem e login" width="49%">
  <img src="docs/imagens/vila.png" alt="Vila do Eco ao vivo: praça de pedra, casas, cerejeiras, NPCs nomeados e barra da vitrine" width="49%">
</p>

*À esquerda, o portal oficial em [valedosecos.com](https://valedosecos.com) com cena viva ao fundo. À direita, a praça da Vila do Eco na vitrine em tempo real.*

---

## Três jeitos de jogar

| Modo | Quem decide | Quem executa | Como aparece no vale |
|---|---|---|---|
| **À mão** | Você | Você | Nome claro |
| **Com uma rotina** | Você, uma vez | O servidor | Nome dourado |
| **Com um agente de IA** *(opcional)* | Seu modelo, via MCP | O servidor | Nome verde e ondas de eco nos pés |

<p align="center">
  <img src="web/arte/entrada-mao.webp" alt="À mão: personagem atacando uma gosma no Prado das Ervas" width="32%">
  <img src="web/arte/entrada-rotina.webp" alt="Com uma rotina: Luar pesca no Lago Espelho enquanto o painel Sua rotina acompanha os passos" width="32%">
  <img src="web/arte/entrada-agente.webp" alt="Com um agente de IA: Luar corta madeira no Pinheiral com o painel Seu agente de IA e botão Assumir" width="32%">
</p>

Rotinas e agentes continuam rodando com o navegador fechado (por até `12 h` sem ninguém por perto no servidor). Ao voltar, o painel da sessão mostra o rendimento, a experiência e o que o personagem trouxe.

<p align="center">
  <img src="docs/imagens/jogo_hud.png" alt="Interface real do Vale dos Ecos em jogo: ficha do personagem, fôlego diário, progresso atual, primeiros passos, minimapa, evento ativo e barra de atalhos" width="100%">
</p>

*Tela real do jogo autenticado: ficha (`#ficha` + `#f-folego`), comando atual (`#comando`), primeiros passos (`#ensino`), minimapa cartográfico 1:1, eventos e barra de painéis.*

### Eco guiado e controles

A jornada inteira funciona mesmo sem IA externa:
- **Primeiros passos** e cartão de **próximo objetivo** (`web/jornada.js` + `internal/jogo/jornada.go`), sugerindo a melhor rota para contratos e capítulos.
- **Painel da sessão** (`web/evolucao.js`) com XP/hora, ouro/hora e tempo decorrido.
- **Prévia de planos** (`web/planos.js`) mostrando passos, tempo estimado, ganhos e bloqueios antes de iniciar.
- **Comparador de peças** (`web/comparar.js`) lado a lado entre o item vestido e o candidato.
- **Guarda defensiva** que revida ameaças próximas, come, usa poções/antídotos e recua antes de cair — mesmo após `parar` em luta, fim do plano em campo aberto ou reinício do servidor.

| Tecla / Ação | O que faz |
|---|---|
| **WASD**, setas ou clique | Anda (no celular, toque e arraste) |
| **Espaço** | Coleta ou ataca o alvo mais próximo; novamente, alterna para o próximo |
| **Clique** em árvores, veios, peixes ou criaturas | Coleta ou ataca |
| **Q** | Come o alimento da mochila que melhor cobre a vida perdida |
| **Enter** | Abre o chat |
| **F** · **E** · **I** · **O** · **C** | Perfil · Eco · Mochila · Ofício · Missões |
| **G** · **K** · **P** · **M** | Grupo · Mercado · Perícias · Mapa |
| **`?debug=true` na URL** | Liga o medidor de desempenho (FPS, quadros, rede, blocos e memória) |

---

## Conectar um agente de IA (MCP)

O servidor implementa **Model Context Protocol (MCP)** sobre **Streamable HTTP** com suporte a **chave Bearer (`eco_...`)** e **OAuth 2.1 com PKCE**.

1. Crie sua conta em [**valedosecos.com**](https://valedosecos.com) (ou no seu servidor local).
2. No jogo, abra **Eco (`E`) → Agente de IA → Gerar chave**.
3. Copie a configuração do seu cliente abaixo e troque `SUA_CHAVE` pela chave `eco_...` gerada.

O guia interativo já preenchido também está disponível em [`https://valedosecos.com/wiki#/agente`](https://valedosecos.com/wiki#/agente).

### Endpoint oficial (`https://valedosecos.com/mcp`)

**Claude Code** (Streamable HTTP nativo)

```bash
claude mcp add --transport http vale-dos-ecos https://valedosecos.com/mcp --header "Authorization: Bearer SUA_CHAVE"
```

**Claude Desktop — sem clonar o repositório** (requer Node.js; funciona no Windows, macOS e Linux). Em `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "vale-dos-ecos": {
      "command": "npx",
      "args": [
        "-y",
        "mcp-remote",
        "https://valedosecos.com/mcp",
        "--header",
        "Authorization:${AUTH_HEADER}"
      ],
      "env": { "AUTH_HEADER": "Bearer SUA_CHAVE" }
    }
  }
}
```

> Mantenha `Authorization:${AUTH_HEADER}` sem espaço e troque a chave apenas em `env`: no Windows, o Claude Desktop corrompe argumentos com espaços.

**Claude Desktop — com a ponte Go do repositório** (requer Go 1.27+):

```json
{
  "mcpServers": {
    "vale-dos-ecos": {
      "command": "go",
      "args": ["-C", "/CAMINHO/DO/PROJETO", "run", "./cmd/ponte"],
      "env": {
        "VALE_CHAVE": "SUA_CHAVE",
        "VALE_URL": "https://valedosecos.com/mcp"
      }
    }
  }
}
```

**Cursor / Windsurf** (`.cursor/mcp.json`):

```json
{
  "mcpServers": {
    "vale-dos-ecos": {
      "url": "https://valedosecos.com/mcp",
      "headers": { "Authorization": "Bearer SUA_CHAVE" }
    }
  }
}
```

**VS Code / GitHub Copilot** (`.vscode/mcp.json`):

```json
{
  "servers": {
    "vale-dos-ecos": {
      "type": "http",
      "url": "https://valedosecos.com/mcp",
      "headers": { "Authorization": "Bearer SUA_CHAVE" }
    }
  }
}
```

**ChatGPT e clientes com OAuth 2.1 (PKCE):** adicione apenas o endereço **`https://valedosecos.com/mcp`**, sem chave. O servidor abre uma página de consentimento em que você escolhe entre *só ler* ou *ler e jogar*.

**Qualquer outro cliente MCP:** aponte para `https://valedosecos.com/mcp` (Streamable HTTP) com o cabeçalho `Authorization: Bearer SUA_CHAVE`.

Depois é só pedir ao seu agente:
> *"Jogue no Vale dos Ecos: veja meus objetivos, junte cobre, faça uma espada melhor e cumpra meus contratos."*

### Usando em servidor local / self-hosted

Se você estiver rodando sua própria instância (veja [Rodar localmente (self-hosted)](#rodar-localmente-self-hosted)), basta substituir `https://valedosecos.com/mcp` por:
- `http://localhost:3737/mcp` (rodando localmente)
- `https://seu-dominio.exemplo.com/mcp` (em produção própria com `URL_PUBLICA` configurada)

Na ponte `cmd/ponte`, omitir `VALE_URL` usa `http://localhost:3737/mcp` por padrão.

### Ferramentas MCP disponíveis

| Ferramenta | Modo | Para quê |
|---|---|---|
| `observar` | leitura | Estado completo do personagem, arredores, chat, `folego` e `masmorras` (quando ativos) |
| `guia` | leitura | Regras e tabelas do jogo: recursos, receitas, criaturas, preços e lugares |
| `objetivos` | leitura | Contratos e missões com requisitos, próximo passo e rota otimizada (sem repetir entregas já cobertas) |
| `conferir_plano` | leitura | Simula pré-requisitos e previsões de um plano sem iniciá-lo (aceita `sem_folego`) |
| `executar_plano` | ação | Envia até **30 passos** executados pelo servidor sem gastar tokens; aceita `guarda` e `sem_folego` |
| `aguardar` | leitura | Espera algo relevante acontecer (até 50 s, fora de `m.mu`) e resume os ganhos |
| `parar` | ação | Interrompe o plano; em luta, mantém cura, defesa e recuo |
| `falar` | ação | Conversa no chat local/global ou de grupo (também usado em etapas de *dizer*) |
| `grupo` | ação | Ver, convidar, aceitar, recusar, expulsar e sair de grupos (até 5) |
| `mercado` | ação | Consultar histórico, anunciar venda, encomendar compra e cancelar |
| `contratos` | ação | Ver os 9 quadros, cotas diárias, aceitar/desistir de contratos e aceitar missões perto do NPC |
| `grimorio` | ação | Listar, salvar, executar e apagar planos reutilizáveis |
| `conquistas` | leitura | *(quando `CONQUISTAS=1`)* Próximas, obtidas, catálogo completo e ranking de conquistas |
| `eventos` | leitura | *(quando `EVENTOS=1`)* Calendário, detalhes, ranking semanal e resultados de eventos |
| `moderar` | ação | *(exclusiva para contas em `MODERADORES`)* Alertas, jogadores, chat do vale e relatos |

`observar`, `aguardar`, `objetivos`, `conferir_plano` e `executar_plano` também retornam `structuredContent` com `outputSchema` validado. Um plano pode rodar por horas no servidor **sem gastar nenhum token**:

```json
{
  "intencao": "Juntar ouro e barras de cobre",
  "guarda": true,
  "sem_folego": "minimo",
  "passos": [
    { "acao": "coletar", "alvo": "cobre", "quantidade": 40 },
    { "acao": "fabricar", "item": "barra_cobre", "quantidade": 20 },
    { "acao": "vender", "item": "barra_cobre" }
  ],
  "repetir": 5
}
```

### Quem manda é o humano

- A intenção e o passo atual do agente ficam sempre visíveis na tela.
- Andar ou clicar no mapa pausa o plano e bloqueia o agente até você clicar em **Devolver** (o botão **Assumir** faz o mesmo sem mover). Se a conexão cair, o Eco aguarda `1 min` antes de retomar.
- **Pausar** leva o personagem a uma zona segura antes de parar.
- Reinícios do servidor **preservam** planos ativos de agentes e retentam planos de masmorra interrompidos.
- Você pode desativar o controle por agente ou revogar a chave a qualquer momento em **Eco (`E`) → Agente de IA**.

### Solução de problemas MCP

- **`401 Unauthorized`:** chave incorreta, revogada ou substituída (cada conta mantém 1 chave ativa). Confira o prefixo `Bearer `.
- **`429 Too Many Requests`:** limite de `240` chamadas/minuto por conta (ou `60` falhas `401` por IP a cada 10 min). Prefira `executar_plano` + `aguardar`.
- **Agente conectado mas parado:** confirme que **Permitir que o agente controle o personagem** está ativo e clique em **Devolver** caso esteja em modo manual.
- **OAuth no ChatGPT em servidor próprio:** exige `URL_PUBLICA` com HTTPS.

---

## O mundo e os chefes

O Vale dos Ecos é um mapa determinístico de **`192×192` casas** com **14 regiões**, **8 vilarejos** (+ Vila do Eco = **9 quadros de contratos** e **41 capítulos de história** com **26 desafios**), **18 criaturas**, **88 itens** (**22 recursos**, **17 materiais**, **10 comidas e poções**, **36 equipamentos** até o **Tier 5 — Ecolita** e **3 troféus**), **46 receitas**, **3 masmorras**, **188 conquistas** no catálogo, **6 perícias** até o **nível 50**, **6 ampliações de mochila (alforjes)** e **7 patentes** (*Forasteiro*, soma 6, até *Voz do Vale*, soma 300).

### Regiões e vilarejos

| Região | Nível | Destaque |
|---|---|---|
| **Vila do Eco** | 1+ | Zona segura, cofre, mercadora, forja, bancada, fogueira, mercado e quadro central |
| **Prado das Ervas** | 1–4 | Ratos-do-campo, gosmas, erva-do-sol e lavouras antigas |
| **Pinheiral** | 1–6 | Pinheiros e ratos |
| **Pedreira Velha** | 1–6 | Veios de cobre e gosmas |
| **Lago Espelho** | 1–8 | Cardumes de lambari e reflexo d'água |
| **Bosque Antigo** | 7–14 | Carvalhos, aroeiras e lobos em bando |
| **Brejo Sussurrante** | 9–15 | Flor-noturna, dourados, tucunarés, vaga-lumes e gosmas |
| **Acampamento Goblin** | 11–20 | Goblins, arqueiros, tendas e pau-brasa |
| **Grota da Bruma** | 15–25 | Pau-brasa, prata-lua, ursos-da-grota, rondantes e entrada do *Covil das Raízes* |
| **Minas Altas** | 10–24 | Ferro, hulha, prata-lua, arnica, golens de pedra e entrada da *Mina Congelada* |
| **Ruínas de Cinza** | 16–30 | Esqueletos, **Guardião de Cinzas** e entrada do *Cofre das Cinzas* |
| **Costa Partida** | 26–32 | Peixe-lua, lírio-de-sal e caranguejos-couraça |
| **Picos do Inverno** | 28–40 | Cedro-branco, estelita, lobos-brancos, golens de gelo e **Soberano do Inverno** |
| **Fenda do Sino** | 40–50 | Pau-sino, **ecolita**, peixe-eco, flor-de-eco, cães-de-cinza, colossos e **Eco do Sino** |

Os **8 vilarejos** (*Moinho Velho*, *Porteira*, *Ladeira*, *Atalaia*, *Pouso Seco*, *Salina*, *Abrigo da Neve* e *Fundição Velha*) são zonas seguras com quadro próprio, NPC encarregado e linha de história exclusiva.

<p align="center">
  <img src="docs/imagens/ruinas.png" alt="Guardião de Cinzas (nível 26) em combate nas Ruínas de Cinza" width="32%">
  <img src="docs/imagens/picos.png" alt="Soberano do Inverno (nível 38) nos Picos do Inverno durante passeio ao vivo na vitrine" width="32%">
  <img src="docs/imagens/fenda.png" alt="Eco do Sino (nível 48) na Fenda do Sino entre cristais e veios roxo-âmbar" width="32%">
</p>

*Cenas capturadas direto da vitrine ao vivo: Ruínas de Cinza (Guardião de Cinzas), Picos do Inverno (Soberano do Inverno) e Fenda do Sino (Eco do Sino).*

### Bestiário de chefes (sprites reais do jogo)

#### Chefes de mundo

<table>
  <tr>
    <th align="center" width="33%">Guardião de Cinzas</th>
    <th align="center" width="33%">Soberano do Inverno</th>
    <th align="center" width="33%">Eco do Sino</th>
  </tr>
  <tr>
    <td align="center"><img src="arte/criaturas/guardiao.gif" alt="Sprite animado do Guardião de Cinzas" width="180"></td>
    <td align="center"><img src="arte/criaturas/soberano.gif" alt="Sprite animado do Soberano do Inverno" width="180"></td>
    <td align="center"><img src="docs/imagens/eco_sino.gif" alt="Sprite animado do Eco do Sino" width="180"></td>
  </tr>
  <tr>
    <td><strong>Nível 26</strong> · 8.000 PV · Ruínas de Cinza<br>Grupo recomendado: <strong>3+</strong><br>Invoca esqueletos (66% e 33%), golpe em área, troca de alvo e fúria. Drop: <em>núcleo</em> e <em>coroa</em>.</td>
    <td><strong>Nível 38</strong> · 21.000 PV · Picos do Inverno<br>Grupo recomendado: <strong>4+</strong><br>Invoca lobos-brancos (75%, 50%, 25%), pancada ampla e fúria. Drop: <em>núcleo de gelo</em> e <em>coroa de gelo</em>.</td>
    <td><strong>Nível 48</strong> · 28.000 PV · Fenda do Sino<br>Grupo recomendado: <strong>4–5 em Ecolita</strong><br>Invoca cães-de-cinza (75%, 50%, 25%), três badaladas e fúria. Drop: <em>núcleo de eco</em> e <em>badalo do sino</em>.</td>
  </tr>
</table>

#### Evento do vale & chefes de masmorra

<table>
  <tr>
    <th align="center" width="25%">Lobo Alfa <em>(Evento)</em></th>
    <th align="center" width="25%">Escora Viva <em>(Covil)</em></th>
    <th align="center" width="25%">Contadora de Cinzas <em>(Cofre)</em></th>
    <th align="center" width="25%">Lanterneira de Gelo <em>(Mina)</em></th>
  </tr>
  <tr>
    <td align="center"><img src="arte/criaturas/lobo_alfa.gif" alt="Sprite animado do Lobo Alfa" width="140"></td>
    <td align="center"><img src="arte/covil/escora.gif" alt="Sprite animado da Escora Viva" width="140"></td>
    <td align="center"><img src="arte/cofre/contadora.gif" alt="Sprite animado da Contadora de Cinzas" width="140"></td>
    <td align="center"><img src="arte/mina/lanterneira.gif" alt="Sprite animado da Lanterneira de Gelo" width="140"></td>
  </tr>
  <tr>
    <td><strong>Evento com hora marcada</strong> (+ <em>Invasão do Prado</em>). Ranking semanal por modo e faixa de nível. Liga com <code>EVENTOS=1</code>.</td>
    <td><strong>Covil das Raízes</strong> (Grota da Bruma). 3 dificuldades, 3 fases. Recompensa: <strong>equipamento</strong>. Liga com <code>MASMORRAS=1</code>.</td>
    <td><strong>Cofre das Cinzas</strong> (Ruínas de Cinza). 3 dificuldades, 3 fases. Recompensa: <strong>ouro</strong>. Liga com <code>MASMORRAS=1</code>.</td>
    <td><strong>Mina Congelada</strong> (Minas Altas). 3 dificuldades, 3 fases. Recompensa: <strong>recursos raros</strong>. Liga com <code>MASMORRAS=1</code>.</td>
  </tr>
</table>

- **Mecânicas de perigo:** golpes anunciados no chão (saia da área vermelha), veneno contínuo (cortado por poção/elixir), bandos que chamam vizinhos, arqueiros com linha de visão, invocação de reforços, troca de alvo e fúria.
- **Masmorras em grupo:** sala dedicada por grupo nas dificuldades **Normal**, **Difícil** e **Pesadelo**, com bots opcionais nas vagas livres e até **2 prêmios por dia**. Detalhes em [Covil](docs/PROPOSTA-COVIL.md), [Cofre](docs/PROPOSTA-COFRE.md) e [Mina](docs/PROPOSTA-MINA.md).
- **Grupos (até 5, pessoas e agentes misturados):** tecla **`G`**, passos `seguir` e `reunir_grupo`, divisão de XP/ouro até 20 casas, saque individual nos chefes com ≥ 4% do dano, anti-carona (> 8 níveis abaixo), itens sobressalentes no chão por 10 min (visíveis só ao dono) e passagem automática de liderança após 1 min de ausência.

---

## Personalização, conquistas e wiki

O criador de personagens suporta **10 campos de aparência empacotados em apenas 5 bytes** no protocolo `vep-v2.2`: corpo, pele, cabelo (13 modelos), cor do cabelo, olhos, barba, traje, cor da roupa, cor da calça e **cor do detalhe (tingimento duplo)** — além do botão **Manter cores**, apelidos de peça/cor e **link compartilhável `#visual=...`**.

<p align="center">
  <img src="docs/imagens/criador.png" alt="Criador de personagem mostrando a aba Roupa, cor do detalhe, Manter cores e Copiar link do visual" width="49%">
  <img src="docs/imagens/wiki.png" alt="Wiki interativa do Vale dos Ecos com mapa clicável de regiões, níveis e listas do catálogo" width="49%">
</p>

*À esquerda, o criador com tingimento duplo (`corDetalhe`), `Manter cores` e link compartilhável. À direita, a wiki interativa gerada direto de `internal/jogo/conteudo.go`.*

- **Conquistas (`CONQUISTAS=1`):** **170 conquistas base** da edição 1 (comum 10 pts, rara 35, épica 100), **6 de eventos** (`EVENTOS=1`) e **12 de masmorras** (`MASMORRAS=1` — tentativa + 1/10/50 conclusões para cada uma das três). Dão apenas insígnias e títulos, nunca força ou ouro. Detalhes em [docs/CONQUISTAS.md](docs/CONQUISTAS.md).
- **Rankings:** ranking geral público na entrada e rankings completos em **Perícias → Ranking** (soma dos níveis, cada perícia e abates por chefe), filtráveis por jogo manual, rotina ou agente de IA.
- **Wiki interativa (`/wiki`):** números lidos direto de `internal/jogo/conteudo.go` com demonstração de mapa real e ataques das criaturas.

---

## Economia, contratos e fôlego diário

- **Demanda dinâmica na mercadora:** cada unidade vendida reduz o preço em 1% (mínimo 25%); metade da queda recupera em 10 min.
- **Mercado com encomendas:** cruzamento automático por preço e ordem de chegada, soma mínima de nível **12**, faixa de preço anti-funil (`FaixaDePreco`), prazo de **7 dias**, até **12** anúncios/encomendas abertos, taxa de **5%** destruída por venda, e limites de compra de **300 unid. / 4 h e 1.000 / dia** (equipamentos/troféus: **4 / 4 h e 8 / dia**).
- **Moradores artesãos:** compram material, fabricam e revendem seguindo as mesmas regras dos jogadores.
- **Contratos diários e missões:** **9 quadros** com 3 ofertas/dia (*Serviço*, *Empreitada*, *Trabalho de fôlego*), até **3 aceitos** ao mesmo tempo, cota diária de **6 contratos concluídos/dia** (máximo **2** *Trabalho de fôlego*), entrega parcial (`entregar_parcial`), até **3 revanches premiadas/dia**, **41 capítulos de história** (com desafios, etapas de *escutar* e de *dizer*) e confiança até **+15%**.
- **Fôlego diário (`FOLEGO=1`):** **6 h** em `100%`, **4 h** em `50%`, depois piso de **`5%`** (balanceamento 24/7), com bônus de descanso e **2 vitórias cheias/dia** em chefes e eventos.
- **Ralos de ouro:** desgaste de equipamento (rende menos a partir de `60%` e quebra em `100%`), taxas da oficina, 6 ampliações de mochila (`150` → `25.000`), taxa de `5%` no mercado e perda de `8%` do ouro ao cair.

---

## Tecnologia e arquitetura

| Camada | Tecnologias e decisões |
|---|---|
| **Backend** | **Go 1.27**, tick de **20 Hz (50 ms)** em 2 fases (`m.mu` isolado), pipeline de rede paralelo (`workerScratch`), escritor assíncrono G2 por socket (*close-on-overflow*, `64` msgs / `128 KiB`), persistência assíncrona a cada 15 s. |
| **Protocolo** | **VEP-v2.2** binário híbrido (`protocol/vep-v2.json` SSOT, zero `BigInt` no JS, fallback automático `vale-v1`), `-96,85%` de banda L7 vs JSON, **500 sessões simultâneas** medidas em `2 vCPU / 12 GB RAM` ([docs/BENCHMARKS-VPS.md](docs/BENCHMARKS-VPS.md)). |
| **Banco de dados** | **PostgreSQL 17** (`pgx/v5`) em produção (multi-row upsert, índice parcial `plano_ativo`, `ranking_resumo` denormalizado) e **SQLite** (`modernc.org/sqlite`, WAL) para uso local e testes. |
| **Cliente Web** | **ES Modules vanilla (zero bundler, zero deps):** Canvas + **recoloração GPU WebGL (LUT 32×32)** (`gpu_paleta.js`), **mapa em blocos sob demanda (`/mapa-blocos.<ver>.bin`)** (`blocos_mapa.js`), lazy loading de sprites, armas grandes e subcamadas, **medidor `?debug=true`** (`medidor.js`). |
| **Áudio & Música** | **100% Web Audio API (zero MP3):** `audio.js` (32 SFX v4 foley estéreo offline-baked, IR `0,22 s`) e `musica.js` (4 trilhas originais com streaming double-buffer `OfflineAudioContext`). |
| **Auth & Segurança** | Argon2id fora de `m.mu` (`ARGON_CONCORRENCIA`), HIBP k-anonymity, **MFA TOTP** (cofre AES-256-GCM + navegador confiável), **OAuth 2.1 PKCE**, **Google OIDC**, **Sign in with Apple**, e-mail transacional **Brevo HTTP v3** (com fallback Resend/SMTP), dispositivos conectados, trilha de segurança, `/privacy`, `/terms` e `/excluir-conta`. |
| **Borda & Produção** | **Docker Compose** (PostgreSQL 17 + Go + Caddy 2 + logs `journald`), **Cloudflare Pages** (`_worker.js` mesma origem + hash `?v=` unificado + `PROXY_SEGREDO`) e envio opcional de backup cifrado ao **Cloudflare R2** (`deploy/backup-pg.sh`). |

### Estrutura do repositório

```text
cmd/
  vale-dos-ecos/          entrypoint do servidor HTTP / WebSocket / OAuth / MCP
  ponte/                  ponte MCP stdio -> Streamable HTTP
  importar-postgres/      migração completa de SQLite -> PostgreSQL 17
  bots/, ver-mapa/, auditoria-saldos/, copia-cifrada/, relatorio-eventos/,
  simular-eventos/, simular-desafios/, simular-historia/, calibrar-conquistas/

internal/
  jogo/                   simulação 20 Hz, conteúdo, mapa 192×192, economia, masmorras,
                          eventos, conquistas, fôlego, missões, wiki, cripto, SQLite/PG
  protocolo/              codec binário VEP-v2.2 em Go (stdlib pura)
  transporte/             HTTP, cache pré-comprimido, /mapa-blocos.<ver>.bin, WebSocket 2 fases,
                          envio G2, MCP, OAuth 2.1, Google OIDC, Apple Sign-In, e-mail

protocol/                 vep-v2.json (SSOT), vectors.json, test_parity.mjs (Node 24 + Bun)
web/                      cliente Canvas/WebGL/Web Audio vanilla (embutido via //go:embed)
  gpu_paleta.js, blocos_mapa.js, medidor.js, audio.js, musica.js,
  protocolo.js, rede.js, jogo.js, paineis.js, jornada.js, evolucao.js, planos.js,
  comparar.js, criador.js, corpo.js, personagem.js, animacao.js, cenario.js,
  atmosfera.js, construcoes.js, itens.js, wiki.js, autorizar.js, excluir.js,
  recuperar.js, seguranca.js, social.js, moderacao.js, privacy.html, terms.html
deploy/
  docker-compose.vps.yml  PostgreSQL 17 + vale-dos-ecos + Caddy 2 + logs journald
  postgresql.conf         tuning 2 vCPU / 12 GB RAM / 100 GB NVMe
  Caddyfile               TLS 1.2/1.3, HTTP/2, WebSocket sem dupla compressão
  backup-pg.sh            pg_dump -Fc verificado + rotação + envio opcional Cloudflare R2
  cloudflare-pages/       _worker.js, _routes.json, _headers, montar.mjs, test_worker.mjs
arte/                     modelos Blender, scripts de folha, sprites/GIFs dos chefes e ícones
scripts/                  test_personagem.mjs (regressão de poses, camadas e aparencia)
docs/                     especificações, arquitetura, benchmarks, implantação e imagens
```

---

## Rodar localmente (self-hosted)

Requisito mínimo: **Go 1.27+**. Usa SQLite por padrão (`dados/vale.db`), sem precisar de PostgreSQL ou bundler.

```bash
git clone https://github.com/bascowave/vale-dos-ecos.git
cd vale-dos-ecos
go build -o vale-dos-ecos ./cmd/vale-dos-ecos
./vale-dos-ecos
```

Acesse:
- **Jogo:** `http://localhost:3737`
- **MCP local:** `http://localhost:3737/mcp`
- **Wiki local:** `http://localhost:3737/wiki`

Para habilitar todos os sistemas de produção localmente:

```bash
EVENTOS=1 MASMORRAS=1 CONQUISTAS=1 FOLEGO=1 ./vale-dos-ecos
```

> **Modo de teste de masmorra (`COVIL=1`):** só funciona em `127.0.0.1` sem proxy/URL pública, entrega nível e equipamento emprestados e usa `dados/covil-teste.db` (nunca toca em `DATABASE_URL`).

### Implantação em VPS (Docker Compose: PostgreSQL 17 + Caddy 2)

```bash
# crie deploy/.env com POSTGRES_PASSWORD, DOMINIO e URL_PUBLICA
docker compose -f deploy/docker-compose.vps.yml --env-file deploy/.env up -d --build
```

- **Migrar de SQLite para PostgreSQL 17:** suba apenas o serviço `postgres` e rode `importar-postgres` contra o banco vazio (contas, senhas, sessões, chaves, personagens, mercado, conquistas e eventos vão juntos com os mesmos IDs):

  ```bash
  C="docker compose -f deploy/docker-compose.vps.yml --env-file deploy/.env"
  $C up -d --wait postgres
  $C run --rm --build --no-deps --user root -v /caminho/dados:/origem vale-dos-ecos ./importar-postgres /origem/vale.db
  $C up -d --build
  ```

- **Backup verificado + Cloudflare R2:** [deploy/backup-pg.sh](deploy/backup-pg.sh) e [docs/BACKUP-CLOUDFLARE-R2.md](docs/BACKUP-CLOUDFLARE-R2.md).
- **Frontend em Cloudflare Pages + backend no Dokploy/Traefik:** [docs/IMPLANTACAO-CLOUDFLARE-PAGES.md](docs/IMPLANTACAO-CLOUDFLARE-PAGES.md).

---

## Configuração (variáveis de ambiente)

| Variável | Padrão | Descrição |
|---|---|---|
| `PORT` / `HOST` | `3737` / `127.0.0.1` | Porta e interface (`0.0.0.0` em containers/VPS) |
| `DATABASE_URL` | — | URL PostgreSQL 17 (`postgres://...`); sobrepõe `BANCO` |
| `BANCO` | `dados/vale.db` | Caminho SQLite (`:memory:` para memória) |
| `ARGON_CONCORRENCIA` | `1` | Hashes Argon2id simultâneos (`1..4`, ~46 MiB cada; fila 40 → `503`) |
| `SONDA` | — | `1` ativa sonda de diagnóstico de ticks lentos nos primeiros 15 min |
| `EVENTOS` | — | `1` liga *Lobo Alfa* e *Invasão do Prado* |
| `MASMORRAS` | — | `1` abre *Covil das Raízes*, *Cofre das Cinzas* e *Mina Congelada* |
| `COVIL` | — | `1` ativa modo teste local de masmorra (exige `127.0.0.1` e ignora `DATABASE_URL`) |
| `FOLEGO` | — | `1` liga fôlego diário (6 h 100%, 4 h 50%, piso 5%), vitórias cheias e curva de XP (`UsarCurva`) |
| `CONQUISTAS` | `0` | `0` desligado, `contar` mede em silêncio, `1` ativa conquistas e ranking |
| `MORADORES` | `10` | Personagens NPC do servidor (`0` a `10`) |
| `MODERADORES` | — | Contas moderadoras separadas por vírgula (`/moderacao` e ferramenta MCP `moderar`) |
| `LIMITE_AUSENCIA_H` | `12` | Horas que um plano roda sem ninguém por perto |
| `LIMITE_CONTAS` | `20` | Logins/cadastros por IP a cada 10 min |
| `LIMITE_CADASTRO_HORA` / `LIMITE_CADASTRO_DIA` | `3` / `5` | Limite de novos cadastros por IP por hora / dia |
| `HTTP_NA_REDE` | — | `1` permite HTTP fora de `localhost` (apenas rede de teste) |
| `SENHA_SCRYPT` | `manter` | `apagar` aposenta hashes scrypt legados |
| `HIBP_ATIVO` | `1` | `0` desliga consulta anônima (k-anonymity) de senhas vazadas |
| `MFA_ENCRYPTION_KEYS` / `MFA_ENCRYPTION_ACTIVE` | — | Cofre AES-256-GCM de segredos TOTP (`v1:<base64url>,...` / `v1`) |
| `URL_PUBLICA` | — | Endereço HTTPS público; liga OAuth, login social e links de e-mail |
| `OAUTH_HOSTS` | — | Hosts extras permitidos no `redirect_uri` do OAuth |
| `GOOGLE_CLIENT_ID` / `GOOGLE_CLIENT_SECRET` | — | Login Google OIDC (callback `<URL_PUBLICA>/auth/google/callback`) |
| `APPLE_CLIENT_ID` / `APPLE_TEAM_ID` / `APPLE_KEY_ID` / `APPLE_PRIVATE_KEY` | — | Sign in with Apple (callback `form_post`: `<URL_PUBLICA>/auth/apple/callback`) |
| `EMAIL_REMETENTE` | — | Remetente transacional (obrigatório ao ativar envio de e-mail) |
| `EMAIL_PROVEDOR` | `brevo,resend,smtp` | Ordem/seleção explícita de provedores com fallback automático |
| `EMAIL_BREVO_API_KEY` *(ou `BREVO_API_KEY`)* / `EMAIL_BREVO_URL` | — | API HTTP v3 da Brevo (endpoint padrão: `api.brevo.com/v3/smtp/email`) |
| `EMAIL_RESEND_API_KEY` / `EMAIL_RESEND_URL` | — | API HTTP da Resend (provedor ou fallback) |
| `EMAIL_SMTP_HOST` / `PORT` / `USER` / `PASS` / `TLS` | `587` / `starttls` | Alternativa/fallback SMTP com TLS/STARTTLS |
| `PROXY` / `PROXY_SEGREDO` | — | `PROXY=1` + segredo ≥ 16 chars para autenticar `X-Vale-Client-IP` da borda |
| `CODIGO_FONTE` | este repo | URL servida em `/codigo` (exigida pela AGPL-3.0) |

---

## Verificação e CI

O pipeline oficial em [`.github/workflows/testes.yml`](.github/workflows/testes.yml) roda automaticamente em `push` (`main`) e `pull_request`:

1. **`testes`:** `go vet ./...`, `govulncheck`, `go build ./...`, `go test -race -count=1` (todos os pacotes exceto `internal/jogo`), paridade VEP-v2 (`node` e `bun protocol/test_parity.mjs`), worker Cloudflare Pages (`node` e `bun deploy/cloudflare-pages/test_worker.mjs`) e regressão de personagem (`node` e `bun scripts/test_personagem.mjs`).
2. **`jogo` (SQLite, 3 fatias paralelas):** `bash .github/fatia-testes.sh <1..3> 3 -race -count=1 ./internal/jogo`.
3. **`postgres` (PostgreSQL 17, 3 fatias paralelas):** mesma suíte com `TEST_DATABASE_URL`.
4. **`docker`:** `docker build` + espera pelo `HEALTHCHECK` saudável.

---

## Documentação completa

| Categoria | Documentos |
|---|---|
| **Histórico & Contribuição** | [CHANGELOG.md](CHANGELOG.md) · [CONTRIBUTING.md](CONTRIBUTING.md) · [AGENTS.md](AGENTS.md) · [CLAUDE.md](CLAUDE.md) |
| **Protocolo & Desempenho** | [PROTOCOLO-VEP-V2.md](docs/PROTOCOLO-VEP-V2.md) · [BENCHMARKS-VPS.md](docs/BENCHMARKS-VPS.md) · [ROTEIRO.md](docs/ROTEIRO.md) |
| **Implantação & Operação** | [IMPLANTACAO-LOGIN.md](docs/IMPLANTACAO-LOGIN.md) · [IMPLANTACAO-CLOUDFLARE-PAGES.md](docs/IMPLANTACAO-CLOUDFLARE-PAGES.md) · [BACKUP-CLOUDFLARE-R2.md](docs/BACKUP-CLOUDFLARE-R2.md) · [IMPLANTACAO-INTEGRIDADE.md](docs/IMPLANTACAO-INTEGRIDADE.md) |
| **Segurança & Decisões** | [ADR-001-LOGIN-E-CRIPTOGRAFIA.md](docs/ADR-001-LOGIN-E-CRIPTOGRAFIA.md) · [AUDITORIA-SEGURANCA-AUTH.md](docs/AUDITORIA-SEGURANCA-AUTH.md) |
| **Design & UX** | [DESIGN-SYSTEM.md](docs/DESIGN-SYSTEM.md) · [PLANO-UX.md](docs/PLANO-UX.md) · [PLANO-ECO-GUIADO.md](docs/PLANO-ECO-GUIADO.md) · [ROTEIRO-INTRODUCAO.md](docs/ROTEIRO-INTRODUCAO.md) · [HISTORIA-PUBLICA.md](docs/HISTORIA-PUBLICA.md) |
| **Sistemas & Conteúdo** | [CONQUISTAS.md](docs/CONQUISTAS.md) · [PROPOSTA-FOLEGO.md](docs/PROPOSTA-FOLEGO.md) · [PROPOSTA-COVIL.md](docs/PROPOSTA-COVIL.md) · [PROPOSTA-COFRE.md](docs/PROPOSTA-COFRE.md) · [PROPOSTA-MINA.md](docs/PROPOSTA-MINA.md) · [PROPOSTA-PROGRESSAO.md](docs/PROPOSTA-PROGRESSAO.md) · [RITMO-DA-HISTORIA.md](docs/RITMO-DA-HISTORIA.md) |
| **Homologação & Pesquisa** | [HOMOLOGACAO.md](docs/HOMOLOGACAO.md) · [HOMOLOGACAO-EVENTOS.md](docs/HOMOLOGACAO-EVENTOS.md) · [PESQUISA.md](docs/PESQUISA.md) · [PESQUISA-ASSETS.md](docs/PESQUISA-ASSETS.md) |

---

## Licença

**[AGPL-3.0](LICENSE) + [licença comercial](LICENCA-COMERCIAL.md)** (licença dupla). Este resumo não substitui os textos.

**Pode, de graça:** usar, modificar, hospedar em servidor próprio, usar comercialmente, cobrar mensalidade e usar sua própria marca, mantendo o crédito original.

**Não pode, na versão gratuita:**
- remover o crédito obrigatório ([NOTICE](NOTICE));
- distribuir ou oferecer pela rede uma versão modificada sem disponibilizar o código-fonte aos usuários;
- distribuir versões derivadas sob licença proprietária.

**Com a licença comercial**, conforme o contrato: modificações em código fechado, remoção do crédito e white label.

Se você modificar o jogo e disponibilizá-lo na rede, publique seu código e defina `CODIGO_FONTE` com o endereço dele: o link **Código-fonte** do jogo passa a apontar para lá.

Versões até o commit `acbd182` saíram sob MIT e continuam disponíveis sob ela. Código e arte são originais; referências consultadas estão em [docs/PESQUISA.md](docs/PESQUISA.md). Para contribuir, leia [CONTRIBUTING.md](CONTRIBUTING.md).
