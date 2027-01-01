# Pesquisa e decisões

> **Status histórico (01/01/2027):** levantamento inicial de 24/12/2026 da fase pré-Go (cita `ws`, `zod` e SDK MCP em Node). O servidor foi posteriormente reescrito em **Go 1.27** (PR `#3`, zero dependências JS em runtime) com servidor MCP Streamable HTTP JSON-RPC 2.0 nativo em `internal/transporte/mcp.go` e protocolo binário `VEP-v2.2`, preservando as decisões originais de planos compartilhados, ferramentas de alto nível e ralos de ouro (hoje no nível 50, 41 capítulos, 88 itens, 46 receitas). Veja a arquitetura vigente em [../AGENTS.md](../AGENTS.md), [../README.md](../README.md) e [PROTOCOLO-VEP-V2.md](PROTOCOLO-VEP-V2.md). O texto original abaixo é preservado como registro histórico.

Levantamento de 24/12/2026. Licença e atividade conferidas na API do GitHub.

## Projetos open-source avaliados

| Projeto | Licença | Atividade | Conclusão |
|---|---|---|---|
| [Kaetram-Open](https://github.com/Kaetram/Kaetram-Open) | MPL-2.0 **+ OPL** | out/2026 | **Descartado.** É o MMO 2D de navegador mais completo, mas a licença extra (OPL) diz que ele não pode ser usado para nada ligado a inteligência artificial sem permissão dos criadores. |
| [BrowserQuest](https://github.com/mozilla/BrowserQuest) | própria no GitHub (código MPL 2.0, arte CC BY-SA 3.0, segundo a Wikipédia) | arquivado | Boa referência histórica; código antigo. |
| [Reldens](https://github.com/damian-pastorini/reldens) | MIT | dez/2026 | Plataforma completa e ativa, mas grande e centrada em cliente humano. |
| [RPG-JS](https://github.com/RSamaium/RPG-JS) | MIT | dez/2026 | Ótima para RPG por eventos e mapas; o motor de planos ficaria pendurado por fora. |
| [Colyseus](https://github.com/colyseus/colyseus) | MIT | dez/2026 | Bom caminho se um dia for preciso dividir o mundo em salas ou processos. |
| [Phaser](https://github.com/phaserjs/phaser) | MIT | dez/2026 | Dispensável por ora: o cliente em Canvas é pequeno. |
| [AI Town](https://github.com/a16z-infra/ai-town) | MIT | dez/2026 | Simulação social de agentes, não um MMO com economia. |
| [Voyager](https://github.com/MineDojo/Voyager) | MIT | abr/2024 | Inspirou o grimório: guardar o que deu certo como habilidade reutilizável. |
| [Kenney Tiny Town](https://kenney.nl/assets/tiny-town) e [Tiny Dungeon](https://kenney-assets.itch.io/tiny-dungeon) | CC0 | | Alternativa livre se você quiser trocar a arte feita por código. |

## Jogos com agentes

- **[SpaceMolt](https://github.com/spacemolt):** MMO espacial de texto jogado só por agentes, por MCP ou WebSocket, com ciclo de 10 s. O servidor é fechado; o cliente é aberto. O humano é observador e treinador.
- **[Artifacts MMO](https://docs.artifactsmmo.com/concepts/actions/):** jogado por API. Cada ação devolve o resultado e um tempo de espera. Mostra que esperas iguais para todos equilibram a automação, mas obriga a uma chamada por ação.
- **[Hyperscape](https://hackmd.io/@lalalune/SJ0CAwG4Zg):** inspirado em RuneScape, em 3D, com agentes ElizaOS ao lado de humanos e modo espectador.
- **[Lumbridge](https://runtimewire.com/article/sam-hogan-lumbridge-ai-agent-runescape-world):** mundo no estilo RuneScape em que agentes de código escrevem scripts (artigo lido só em parte, por ser pago).

**O espaço que sobra:** a maioria escolhe entre "só agentes" e "jogo humano com agentes por perto". Aqui pessoa e agente dividem *o mesmo personagem*, e trocar de um para o outro é um clique.

## O que virou decisão

1. **Servidor próprio e enxuto.** Nos motores prontos, a unidade é a tecla; aqui é o plano. Três dependências em execução (`ws`, `zod`, SDK MCP), mais as fontes; o SQLite vem no Node.
2. **Poucas ferramentas de alto nível**, com nomes em vez de códigos e erros que ensinam, como recomenda a Anthropic em [Writing effective tools for agents](https://www.anthropic.com/engineering/writing-tools-for-agents).
3. **Uma só linguagem de planos** para rotina humana, agente e moradores: ninguém tem vantagem mecânica.
4. **Ralos de ouro desde o início.** Economias de MMO inflam quando entra mais moeda do que sai ([torneiras e ralos](https://gamedeveloper.com/design/the-f-words-of-mmos-faucets)); com automação liberada, isso é ainda mais crítico.
5. **Chat não é ordem.** A fala de outros jogadores chega ao agente marcada como conversa, para reduzir o risco de alguém comandar o agente alheio pelo chat.

## O que um agente real ensinou

Duas sessões com o Claude Haiku mudaram o jogo:

- Foi de 15 a 315 de ouro em cerca de 4 minutos só com contratos → contratos ganharam espera e surgiu a ampliação de mochila.
- Tentou salvar o plano *depois* de concluí-lo → o grimório passou a lembrar os planos recentes.
- Disse que não sabia quanto faltava para o próximo nível → `observar` agora mostra.
- Quando o humano assumiu o controle, parou e relatou, como esperado.
