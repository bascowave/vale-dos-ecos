// Como vão os eventos: participação, vitórias, prêmios e ouro, para decidir a próxima fase. Só lê; rode numa CÓPIA do banco.
// Uso: node scripts/relatorio-eventos.ts copia.db [dias=14]
// "Pares a conferir" é um motivo para olhar, não uma acusação: amigos e o dono com o próprio agente também jogam sempre juntos.
import { existsSync } from 'node:fs';
import { DatabaseSync } from 'node:sqlite';
import { MODELOS, type ModeloId } from '../src/ocorrencias.ts';

const DIA = 86_400_000, VEZES_JUNTOS = 5;
export interface Relatorio {
  modelos: { modelo: string; total: number; comGente: number; vitorias: number; derrotas: number; canceladas: number; participacoes: number; elegiveis: number; quedas: number; recomendados: number; recomendadosVenceram: number; minutos: number }[];
  modos: Record<string, number>; pendentes: number; pagamentos: number; semLinha: number; ouro: { dia: number; eventos: number; total: number }[]; pares: { a: string; b: string; juntos: number }[];
  portao: { participacao: number; vitorias: number; pior_dia_de_ouro: number; passa: boolean };
}
export function relatorio(arquivo: string, dias = 14, agora = Date.now()): Relatorio {
  const db = new DatabaseSync(arquivo, { readOnly: true }), desde = agora - dias * DIA;
  try {
    db.exec('PRAGMA query_only = ON');
    const oc = db.prepare("SELECT id, modelo, inicio, fim, estado FROM ocorrencias WHERE fim IS NOT NULL AND inicio >= ? ORDER BY inicio").all(desde) as { id: string; modelo: string; inicio: number; fim: number; estado: string }[];
    const pa = db.prepare('SELECT p.ocorrencia, p.conta, p.nivel, p.modo, p.mortes, p.elegivel, c.nome FROM participacoes p JOIN ocorrencias o ON o.id = p.ocorrencia JOIN contas c ON c.id = p.conta WHERE o.fim IS NOT NULL AND o.inicio >= ?').all(desde) as { ocorrencia: string; conta: number; nivel: number; modo: string; mortes: number; elegivel: number; nome: string }[];
    const por = Map.groupBy(pa, p => p.ocorrencia), modos: Record<string, number> = {}, pares = new Map<string, { a: string; b: string; juntos: number }>(); for (const p of pa) modos[p.modo] = (modos[p.modo] ?? 0) + 1;
    const modelos = [...Map.groupBy(oc, o => o.modelo)].map(([modelo, l]) => {
      const m = MODELOS[modelo as ModeloId], g = l.map(o => ({ o, p: por.get(o.id) ?? [] })), q = g.flatMap(x => x.p.map(p => ({ ...p, venceu: x.o.estado === 'concluida' }))), rec = m ? q.filter(p => p.nivel >= m.recomendado[0] && p.nivel <= m.recomendado[1]) : [], cheios = g.filter(x => x.p.length);
      return { modelo, total: l.length, comGente: cheios.length, vitorias: l.filter(o => o.estado === 'concluida').length, derrotas: l.filter(o => o.estado === 'fracassada').length, canceladas: l.filter(o => o.estado === 'cancelada').length, participacoes: q.length, elegiveis: q.filter(p => p.elegivel).length, quedas: q.reduce((s, p) => s + p.mortes, 0),
        recomendados: rec.length, recomendadosVenceram: rec.filter(p => p.venceu).length, minutos: cheios.length ? cheios.reduce((s, x) => s + x.o.fim - x.o.inicio, 0) / cheios.length / 60_000 : 0 };
    });
    // Poucos juntos, muitas vezes: o formato de quem combina contas para dividir pontos.
    for (const l of por.values()) if (l.length <= 3) for (const a of l) for (const b of l) if (a.conta < b.conta) { const k = `${a.conta}|${b.conta}`, x = pares.get(k) ?? { a: a.nome, b: b.nome, juntos: 0 }; x.juntos++; pares.set(k, x); }
    const ouro = (db.prepare("SELECT dia, SUM(CASE WHEN origem = 'eventos' THEN criado ELSE 0 END) eventos, SUM(criado) total FROM economia WHERE morador = 0 GROUP BY dia ORDER BY dia DESC LIMIT ?").all(dias) as { dia: number; eventos: number; total: number }[]).reverse();
    const um = (sql: string, ...v: number[]) => Number((db.prepare(sql).get(...v) as { n: number }).n), soma = (f: (m: (typeof modelos)[number]) => number) => modelos.reduce((s, m) => s + f(m), 0);
    const participacao = soma(m => m.comGente) / (soma(m => m.total) || 1), vitorias = soma(m => m.recomendadosVenceram) / (soma(m => m.recomendados) || 1), pior = Math.max(0, ...ouro.map(o => (o.total ? o.eventos / o.total : 0)));
    const semLinha = um('SELECT COUNT(*) n FROM recompensas r JOIN ocorrencias o ON o.id = r.origem LEFT JOIN participacoes p ON p.ocorrencia = r.origem AND p.conta = r.conta WHERE p.conta IS NULL OR p.elegivel = 0');
    return { modelos, modos, pendentes: um('SELECT COUNT(*) n FROM recompensas WHERE entregue_em IS NULL'), pagamentos: um('SELECT COUNT(*) n FROM recompensas WHERE pago_em >= ?', desde), semLinha, ouro, pares: [...pares.values()].filter(p => p.juntos >= VEZES_JUNTOS).sort((a, b) => b.juntos - a.juntos),
      portao: { participacao, vitorias, pior_dia_de_ouro: pior, passa: participacao >= 0.6 && vitorias >= 0.7 && !semLinha && pior < 0.05 } };
  } finally { db.close(); }
}

if (import.meta.main) {
  const [arquivo, dias = '14'] = process.argv.slice(2); if (!arquivo || !existsSync(arquivo)) { console.error('Uso: node scripts/relatorio-eventos.ts copia.db [dias]'); process.exit(1); }
  const r = relatorio(arquivo, Number(dias)), pct = (n: number) => `${(n * 100).toFixed(1).replace('.', ',')}%`, sim = (b: boolean) => (b ? 'ok' : 'FORA');
  for (const m of r.modelos) console.log(`${m.modelo}: ${m.total} encerrados, ${m.comGente} com participante; ${m.vitorias} vitórias, ${m.derrotas} derrotas, ${m.canceladas} cancelados; ${m.participacoes} participações (${m.elegiveis} com prêmio), ${m.quedas} quedas, ${m.minutos.toFixed(1)} min em média desde a abertura.`);
  console.log(`Participações por modo: ${Object.entries(r.modos).map(([k, n]) => `${k} ${n}`).join(', ') || 'nenhuma'}. Prêmios pagos: ${r.pagamentos}; ainda na caixa: ${r.pendentes}.`);
  for (const o of r.ouro) console.log(`  ${new Date(o.dia).toISOString().slice(0, 10)}: eventos ${o.eventos} de ${o.total} de ouro criado (${pct(o.total ? o.eventos / o.total : 0)})`);
  if (r.pares.length) console.log(`Pares a conferir:\n${r.pares.map(p => `  ${p.a} e ${p.b}: ${p.juntos} eventos com até 3 pessoas`).join('\n')}`);
  const p = r.portao; console.log(`Portão da Fase 2: com participante ${pct(p.participacao)} (mín. 60%) ${sim(p.participacao >= 0.6)}; vitórias no nível recomendado ${pct(p.vitorias)} (mín. 70%) ${sim(p.vitorias >= 0.7)}; prêmio sem participação elegível ${r.semLinha} ${sim(!r.semLinha)}; pior dia de ouro ${pct(p.pior_dia_de_ouro)} (máx. 5%) ${sim(p.pior_dia_de_ouro < 0.05)}. ${p.passa ? 'PASSA' : 'NÃO PASSA'}`);
}
