// Teste de carga: N navegadores simulados por WebSocket, cada um com sua rotina.
// Uso: npm run bots -- 50 30     (50 jogadores por 30 segundos)
// O servidor precisa aceitar muitos cadastros: inicie-o com LIMITE_CONTAS=10000 e, de preferência, BANCO=:memory:
import { WebSocket } from 'ws';

const [n, segundos] = [Number(process.argv[2] ?? 50), Number(process.argv[3] ?? 30)];
const base = process.env.VALE_URL ?? 'http://localhost:3737';
const alvos = ['pinheiro', 'cobre', 'cardume_lambari', 'erva_sol'], lote = Date.now().toString(36).slice(-5);
let bytes = 0, quadros = 0, ganhos = 0; const intervalos: number[] = [];

async function criar(i: number) {
  const r = await fetch(base + '/api/registrar', { method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ nome: `Bot${lote}${i}`, senha: crypto.randomUUID() }) });
  const j = await r.json() as { token?: string; erro?: string }; if (!j.token) throw new Error(j.erro);
  const ws = new WebSocket(base.replace('http', 'ws') + '/ws'); let ultimo = 0;
  ws.on('message', d => {
    bytes += (d as Buffer).length; const m = JSON.parse(String(d));
    if (m.t === 'q') { quadros++; const t = performance.now(); if (ultimo && i === 0) intervalos.push(t - ultimo); ultimo = t; ganhos += m.f.filter((f: { k: string }) => f.k === 'item').length; }
  });
  await new Promise((ok, nao) => { ws.on('open', ok); ws.on('error', nao); });
  ws.send(JSON.stringify({ t: 'entrar', token: j.token }));
  ws.send(JSON.stringify({ t: 'plano', plano: { passos: [{ acao: 'coletar', alvo: alvos[i % 4], quantidade: 20 }, { acao: 'vender' }], repetir: 0 } }));
  return ws;
}
const todos: WebSocket[] = [];
for (let i = 0; i < n; i += 10) todos.push(...await Promise.all(Array.from({ length: Math.min(10, n - i) }, (_, k) => criar(i + k))));
console.log(`${n} jogadores conectados. Medindo por ${segundos}s…`); bytes = quadros = ganhos = 0; intervalos.length = 0;
await new Promise(r => setTimeout(r, segundos * 1000));
intervalos.sort((a, b) => a - b);
console.log(`Por jogador: ${(bytes / n / segundos / 1024).toFixed(1)} KB/s, ${(quadros / n / segundos).toFixed(1)} quadros/s. Intervalo entre quadros do 1º: mediana ${intervalos[intervalos.length >> 1]?.toFixed(0)} ms, p99 ${intervalos[Math.floor(intervalos.length * 0.99)]?.toFixed(0)} ms.`);
for (const w of todos) { w.send('{"t":"parar"}'); w.close(); }
setTimeout(() => process.exit(0), 300);
