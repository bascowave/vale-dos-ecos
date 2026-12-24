// Ponte stdio → HTTP para aplicativos que só falam MCP por stdio (ex.: Claude Desktop).
// Uso: VALE_CHAVE=eco_... node scripts/ponte-stdio.ts   (VALE_URL opcional)
import { Client, StreamableHTTPClientTransport } from '@modelcontextprotocol/client';
import { Server } from '@modelcontextprotocol/server';
import { serveStdio } from '@modelcontextprotocol/server/stdio';

const url = process.env.VALE_URL ?? 'http://localhost:3737/mcp', chave = process.env.VALE_CHAVE;
if (!chave) { console.error('Defina VALE_CHAVE com a chave gerada no painel "Eco" do jogo.'); process.exit(1); }

const cliente = new Client({ name: 'ponte-vale-dos-ecos', version: '0.1.0' });
try { await cliente.connect(new StreamableHTTPClientTransport(new URL(url), { requestInit: { headers: { authorization: `Bearer ${chave}` } } })); }
catch (e) { console.error(`Não consegui falar com ${url}. O servidor do jogo está no ar e a chave é válida?`, e instanceof Error ? e.message : e); process.exit(1); }

serveStdio(() => {
  const s = new Server({ name: 'vale-dos-ecos', version: '0.1.0' }, { capabilities: { tools: {} }, instructions: cliente.getInstructions() });
  s.setRequestHandler('tools/list', () => cliente.listTools());
  s.setRequestHandler('tools/call', r => cliente.callTool(r.params));
  return s;
});
