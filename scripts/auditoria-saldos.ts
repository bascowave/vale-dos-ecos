// Procura saldos e negócios fora do padrão. Só lê, e é para rodar numa CÓPIA do banco, longe do servidor do jogo.
// Uso: node scripts/auditoria-saldos.ts copia.db [--nomes]
// Um achado é um motivo para olhar, não uma acusação: sorte, chefe e venda feita com o jogo fechado também fogem da média.
import { DatabaseSync } from 'node:sqlite';
import { existsSync } from 'node:fs';
import { ITENS } from '../src/conteudo.ts';
import type { DadosPersonagem } from '../src/mundo.ts';

export interface Achado { nivel: 'invalido' | 'alto' | 'conferir'; conta: number; nome: string; texto: string }
const OURO_INICIAL = 15, FOLGA = 1000, VEZES_O_PRECO = 20, NEGOCIO_MINIMO = 2000, VEZES_A_MEDIANA = 20, SALDO_MINIMO = 20_000;
const num = (n: number) => n.toLocaleString('pt-BR');

export function auditar(arquivo: string): { contas: number; negocios: number; desde: number | null; achados: Achado[] } {
  const db = new DatabaseSync(arquivo, { readOnly: true });
  try {
    db.exec('PRAGMA query_only = ON');
    const gente = (db.prepare('SELECT dados FROM personagens').all() as { dados: string }[]).map(r => JSON.parse(r.dados) as DadosPersonagem), achados: Achado[] = [], nomes = new Map(gente.map(d => [d.id, d.nome]));
    const achar = (nivel: Achado['nivel'], conta: number, texto: string) => achados.push({ nivel, conta, nome: nomes.get(conta) ?? '?', texto });
    const saldos = gente.map(d => d.ouro).filter(n => Number.isFinite(n) && n > 0).sort((a, b) => a - b), mediana = saldos[saldos.length >> 1] ?? 0;
    for (const d of gente) {
      if (!Number.isSafeInteger(d.ouro) || d.ouro < 0) achar('invalido', d.id, `saldo não é um número válido (${JSON.stringify(d.ouro)})`);
      else {
        if (d.ouro >= SALDO_MINIMO && d.ouro > mediana * VEZES_A_MEDIANA) achar('alto', d.id, `saldo de ${num(d.ouro)}; a mediana é ${num(mediana)}`);
        const h = d.historia; // tudo que entrou e saiu desde que a história começou a ser contada
        if (h && Number.isFinite(h.ouro) && h.desde - d.criado < 60_000 && d.ouro - OURO_INICIAL - h.ouro > FOLGA) achar('conferir', d.id, `saldo de ${num(d.ouro)}, ${num(d.ouro - OURO_INICIAL - h.ouro)} acima do que a história registra (vendas com o jogo fechado explicam parte)`);
        if (h && !Number.isFinite(h.ouro)) achar('invalido', d.id, 'o total de ouro da história não é um número válido');
      }
      const guardados: [string, Record<string, unknown>][] = [['mochila', d.mochila], ['cofre', d.cofre]]; if (d.chao?.length) guardados.push(['chão', Object.fromEntries(d.chao.map(s => [s.item, s.n]))]);
      for (const [onde, l] of guardados) for (const [k, n] of Object.entries(l ?? {})) {
        if (!Object.hasOwn(ITENS, k)) achar('invalido', d.id, `${onde}: item desconhecido "${k.slice(0, 40)}"`); else if (!Number.isSafeInteger(n) || (n as number) <= 0) achar('invalido', d.id, `${onde}: quantidade inválida de ${k} (${JSON.stringify(n)})`);
      }
    }
    const negocios = db.prepare('SELECT item, quantidade, preco, comprador, em FROM negocios ORDER BY em').all() as { item: string; quantidade: number; preco: number; comprador: number; em: number }[];
    for (const n of negocios) { const base = ITENS[n.item]?.preco ?? 1, total = n.quantidade * n.preco; if (total >= NEGOCIO_MINIMO && n.preco > base * VEZES_O_PRECO) achar('alto', n.comprador, `pagou ${num(total)} por ${n.quantidade}× ${n.item} (a mercadora avalia em ${base}) em ${new Date(n.em).toISOString()}`); }
    // A tabela de negócios não guarda quem vendeu: compare a hora com os saldos altos. As ofertas abertas têm dono.
    const abertas = db.prepare('SELECT * FROM ofertas').all() as { vendedor: number; item: string; quantidade: number; preco: number; lado?: string }[];
    for (const o of abertas) if (o.quantidade * o.preco >= NEGOCIO_MINIMO && o.preco > (ITENS[o.item]?.preco ?? 1) * VEZES_O_PRECO) achar('conferir', o.vendedor, `${o.lado === 'compra' ? 'encomenda' : 'anúncio'} aberto: ${o.quantidade}× ${o.item} a ${num(o.preco)} cada`);
    const ordem = { invalido: 0, alto: 1, conferir: 2 }; achados.sort((a, b) => ordem[a.nivel] - ordem[b.nivel] || a.conta - b.conta);
    return { contas: gente.length, negocios: negocios.length, desde: negocios[0]?.em ?? null, achados };
  } finally { db.close(); }
}

if (import.meta.main) {
  const arq = process.argv[2]; if (!arq || !existsSync(arq)) { console.error('Uso: node scripts/auditoria-saldos.ts copia.db [--nomes]'); process.exit(2); }
  const r = auditar(arq), comNome = process.argv.includes('--nomes');
  console.log(`${r.contas} personagens, ${r.negocios} negócios${r.desde ? ` desde ${new Date(r.desde).toISOString()}` : ''}. ${r.achados.length ? `${r.achados.length} achado(s):` : 'Nada fora do padrão.'}`);
  for (const a of r.achados) console.log(`[${a.nivel}] conta ${a.conta}${comNome ? ` (${a.nome})` : ''}: ${a.texto}`);
}
