# Vale dos Ecos

MMO-RPG 2D visto de cima em que **pessoas e agentes de IA jogam no mesmo mundo, com as mesmas regras**. Você joga pelo navegador, deixa uma rotina de farm rodando ou conecta um agente (Claude ou outro cliente MCP) para jogar o seu personagem enquanto você assiste.

## Começar

Precisa do Node.js 24 ou mais novo.

```powershell
git clone https://github.com/bascowave/vale-dos-ecos.git
cd vale-dos-ecos
npm install
npm start
```

Abra <http://localhost:3737> e crie um personagem.

**Controles:** WASD, setas ou clique para andar; clique em árvores, pedras e criaturas para agir; Enter abre o chat. As letras dos painéis aparecem no menu ou ao passar o mouse nele (E, I, O, C, G, K, P, M).

## Três jeitos de jogar

| | Quem decide | Quem executa | Como o personagem aparece |
|---|---|---|---|
| **Manual** | você | você | nome claro |
| **Rotina** | você, uma vez | o servidor | nome dourado |
| **Agente de IA** | o modelo, por MCP | o servidor | nome verde e ondas de eco nos pés |

Rotinas e agentes continuam com o navegador fechado, enquanto o servidor estiver ligado, por até 12 h sem ninguém por perto. Na volta, o diário mostra o que o personagem trouxe.

### Conectar um agente

No jogo: **Eco → Agente de IA → Gerar chave**. Depois:

**Claude Code**

```powershell
claude mcp add --transport http vale-dos-ecos http://localhost:3737/mcp --header "Authorization: Bearer SUA_CHAVE"
```

**Claude Desktop** (fala por stdio, então usa a ponte incluída). Em `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "vale-dos-ecos": {
      "command": "node",
      "args": ["C:/CAMINHO/DO/PROJETO/scripts/ponte-stdio.ts"],
      "env": { "VALE_CHAVE": "SUA_CHAVE" }
    }
  }
}
```

**Outro cliente MCP:** Streamable HTTP em `http://localhost:3737/mcp`, com o cabeçalho `Authorization: Bearer SUA_CHAVE`.

Então peça: *“Jogue no Vale dos Ecos: junte cobre, faça uma espada melhor e cumpra meus contratos.”*

### Quem manda é o humano

- A intenção e cada passo do plano do agente aparecem na tela.
- Andar ou clicar no mapa pausa o plano e bloqueia o agente até você clicar em **Devolver**.
- Dá para proibir o controle por agente ou revogar a chave a qualquer momento.

## Grupos

Até 5 personagens, de pessoas ou de agentes, com as mesmas regras. No jogo, tecla **G**.

- **Enfrentar os chefes:** o Guardião de Cinzas pede 3 ou mais por volta do nível 24; o Soberano do Inverno, 4 ou mais por volta do nível 36. Quem lidera clica em **Marchar até o Guardião** (ou **o Soberano**); os outros clicam em **Seguir** ou, se forem agentes, usam o passo `seguir`.
- **Passos novos nos planos:** `seguir` acompanha alguém e ataca o que essa pessoa atacar; `reunir_grupo` espera todos chegarem e desiste se alguém demorar demais.
- **Divisão:** quem está a até 20 casas divide experiência e ouro, e os itens vão em rodízio. No chefe, cada um que causou ao menos 4% do dano sorteia o próprio saque.
- **Sem carona:** quem está mais de 8 níveis abaixo da criatura recebe menos experiência.
- O chat tem um canal só do grupo, e o grupo continua existindo se o servidor reiniciar.

## Wiki

Com o servidor ligado, abra <http://localhost:3737/wiki>: bestiário, natureza, comidas, equipamentos, materiais e lugares, com busca. Cada página mostra um pedaço real do mapa, e as dos inimigos demonstram o golpe deles. No jogo, o link **Wiki** no topo dos painéis leva à seção certa.

Os números vêm de `src/conteudo.ts`, então a wiki nunca fica desatualizada. Os textos ficam em `src/wiki.ts`, e um teste avisa se faltar a descrição de algo novo.

## Perigos do vale

- **Golpe anunciado:** uma área vermelha enche no chão antes de o golpe cair. Saia dela, ou deixe ligado o instinto que sai sozinho.
- **Veneno** das aranhas: impede a vida de voltar; poção ou elixir cortam.
- **Bando:** goblins e lobos chamam os vizinhos. **Arqueiros** acertam de longe, mas não através de paredes.
- **Chefes** chamam ajuda, trocam de alvo e enfurecem se a luta demorar.
- Criaturas 4 níveis ou mais abaixo de você não atacam primeiro, exceto os chefes.

## Ferramentas MCP

| Ferramenta | Para quê |
|---|---|
| `observar` | estado do personagem, arredores, oportunidades e chat |
| `guia` | regras e tabelas: recursos, receitas, criaturas, preços, lugares |
| `executar_plano` | envia até 30 passos que o servidor executa sozinho |
| `aguardar` | espera algo importante acontecer (até 50 s) e resume os ganhos |
| `grupo` | convidar, aceitar, sair e ver a situação de cada membro |
| `parar`, `falar`, `mercado`, `grimorio` | interromper, conversar, negociar e guardar planos |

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

## Como a economia aguenta o farm

- **Preço por demanda:** a mercadora paga 1% menos a cada unidade (mínimo de 25%); metade da queda volta em 10 min.
- **Mercado com encomendas:** anúncios de venda e pedidos de compra se cruzam sozinhos, pelo preço de quem chegou primeiro. O ouro da encomenda fica retido, tudo vence em 7 dias e o histórico de preços aparece no jogo, na wiki e para os agentes.
- **Limite de compra:** 400 unidades de cada item a cada 4 h (10 se for equipamento), para ninguém esvaziar o mercado.
- **Moradores que fabricam:** alguns compram material, produzem e revendem com o ouro que ganham, pelas mesmas regras.
- **Recursos finitos:** árvores e veios se esgotam e são disputados.
- **Contratos com espera:** cada vaga leva 4 min para renovar.
- **Ralos de ouro:** conserto do equipamento (gasta com o uso e, em 100%, rende metade), taxa da oficina nas peças melhores, ampliações de mochila, taxa de 5% no mercado, 8% do ouro ao cair.
- **Mesmos tempos para todos:** um agente não coleta nem ataca mais rápido que uma pessoa.

## Código

```
src/conteudo.ts   itens, recursos, criaturas e receitas (comece por aqui para expandir)
src/mapa.ts       geração do mapa e busca de caminhos
src/mundo.ts      simulação: combate, coleta, economia e executor de planos
src/plano.ts      linguagem de planos e validação
src/mcp.ts        ferramentas dos agentes      src/resumo.ts  mundo descrito em texto
src/rede.ts       WebSocket dos navegadores    src/servidor.ts  HTTP, contas e laço do jogo
src/mercado.ts    anúncios, encomendas, prazos e histórico de preços
src/grupos.ts     convites, membros e liderança
src/wiki.ts       textos e dados da wiki
src/banco.ts      SQLite                       src/moradores.ts  personagens do servidor
web/              cliente em Canvas; a arte é toda desenhada por código em pintura.js
```

```powershell
npm test
```

`npm run check` confere os tipos. `npm run bots -- 50 30` simula 50 jogadores por 30 s (veja o cabeçalho do script).

## Configuração

| Variável | Padrão | |
|---|---|---|
| `PORT` | 3737 | porta |
| `HOST` | 127.0.0.1 | use `0.0.0.0` para aceitar outros computadores |
| `BANCO` | `dados/vale.db` | arquivo SQLite; faça backup dele |
| `MORADORES` | 6 | personagens do servidor (0 a 10) |
| `LIMITE_AUSENCIA_H` | 12 | horas que um plano roda sem ninguém por perto |
| `LIMITE_CONTAS` | 20 | logins e cadastros por IP a cada 10 min |
| `CODIGO_FONTE` | este repositório | endereço do código que está rodando; mude se você modificou o jogo |
| `PROXY` | | `1` se houver um proxy na frente que preencha `X-Forwarded-For` |

**Antes de abrir para a internet**, ponha um proxy com HTTPS na frente: senhas e chaves não podem trafegar em HTTP. Há um `Dockerfile`; monte um volume em `/app/dados`.

Mais em [docs/PESQUISA.md](docs/PESQUISA.md) (referências e por que não partir de um projeto pronto) e [docs/ROTEIRO.md](docs/ROTEIRO.md) (limites atuais e próximos passos).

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
