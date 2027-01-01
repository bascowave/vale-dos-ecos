# Homologação: planejador, andamento, guarda e OAuth

> **Status histórico (01/01/2027):** roteiro de homologação de 24/12/2026 já concluído e integrado ao jogo atual (Go 1.27, VEP-v2.2, nível 50, 41 capítulos). O planejador e o guarda evoluíram posteriormente com a entrega do **Eco guiado** (PR `#129`) e das melhorias de continuidade após reinício e guarda defensiva (`#148`–`#156`). Veja os fluxos evoluídos em [PLANO-ECO-GUIADO.md](PLANO-ECO-GUIADO.md) e [ROTEIRO.md](ROTEIRO.md). O texto original abaixo é preservado como registro histórico.

Roteiro para conferir esta entrega num servidor separado, com contas criadas para o teste. Nada aqui usa personagens de verdade.

## Antes

1. Faça cópia do banco. As tabelas novas (`oauth_clientes`, `oauth_autorizacoes`, `oauth_tokens`) são criadas ao ligar; nenhuma antiga muda.
2. Suba com um banco **novo** e com HTTPS na frente: `HOST=0.0.0.0 PROXY=1 URL_PUBLICA=https://homologacao.exemplo.com BANCO=/app/dados/homologacao.db`.
3. O proxy precisa deixar passar `/mcp`, `/oauth/*`, `/autorizar` e `/.well-known/oauth-*` sem cache, e não pode registrar em log a query de `/oauth/autorizar` nem o corpo de `/oauth/token`.

## Conferir

| O quê | Como | Esperado |
|---|---|---|
| Chave antiga | cliente MCP com `Authorization: Bearer eco_…` | tudo como antes |
| Descoberta | `curl -i -X POST https://…/mcp` | 401 com `resource_metadata` no `WWW-Authenticate` |
| ChatGPT | criar conector com `https://…/mcp` e OAuth | página do jogo pede permissão e volta ao ChatGPT |
| Só ver | desmarcar "Jogar por você" | `observar` responde; `executar_plano` diz qual permissão falta |
| Duas contas | conectar cada uma no seu aplicativo | cada uma só vê o próprio personagem |
| Desconectar | Eco → Agente de IA → Desconectar | próxima chamada dá 401 e o plano do agente para |
| Rota | aceitar pedidos da mesma criatura e abrir Missões | uma caçada só, contando para todos |
| Andamento | começar uma rotina e abrir Eco | previsto e real mudam sem recarregar |
| Prévia | Eco → Fabricar sem material → Conferir | diz o que impede e não deixa começar; nada muda no personagem |
| Pausa segura | rotina longe da vila → Pausar | vai a um lugar seguro, pausa, e Retomar segue do mesmo passo |
| Primeiros passos | conta nova; depois Pular e Eco → Guia → Mostrar no cartão | o cartão some, volta e mantém o que já foi feito |
| Sessão | jogar, reiniciar o servidor e abrir Perícias → Sessão | os números continuam de onde estavam |
| Guarda | rotina com "Jogar na defensiva" | contorna criaturas fortes e volta sem comida |

## Voltar atrás

Suba a versão anterior com o mesmo banco: ela ignora as tabelas novas e os campos a mais do plano. Para desligar só o OAuth, tire `URL_PUBLICA`.
