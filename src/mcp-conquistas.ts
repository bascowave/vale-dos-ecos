// Ferramenta MCP das conquistas: só leitura. Fica fora do mcp.ts para que ligar ou desligar seja uma linha.
import type { McpServer } from '@modelcontextprotocol/server';
import * as z from 'zod';
import { FAMILIAS, MODOS_CONQUISTA, POR_ID, RARIDADES, type Familia, type ModoConquista, type Raridade } from './conquistas.ts';
import type { Feitos } from './feitos.ts';
import type { Jogador } from './mundo.ts';

const chaves = <K extends string>(o: Record<K, unknown>) => Object.keys(o) as [K, ...K[]];
const LIMITE = 15, num = (n: number) => n.toLocaleString('pt-BR');

export function registrarConquistas(s: McpServer, feitos: Feitos, eu: () => Jogador, meta: Record<string, unknown>) {
  s.registerTool('conquistas', {
    title: 'Conquistas', description: 'Só leitura: não rende experiência, ouro nem itens. proximas lista o que está mais perto de sair; obtidas, o que o personagem já tem; todas, o catálogo com o progresso; ranking, quem tem mais conquistas. O que vale é o trabalho do próprio personagem: coletar, vencer (com parte real do dano), fabricar, entregar e visitar. Comprar não conta.',
    inputSchema: z.object({
      operacao: z.enum(['proximas', 'obtidas', 'todas', 'ranking']).default('proximas'), familia: z.enum(chaves(FAMILIAS) as [Familia, ...Familia[]]).optional(), raridade: z.enum(chaves(RARIDADES) as [Raridade, ...Raridade[]]).optional(),
      modo: z.enum(chaves(MODOS_CONQUISTA) as [ModoConquista, ...ModoConquista[]]).optional().describe('Só em ranking: h manual, r rotina, a agente de IA, x misto, s antes do registro'),
      ordem: z.enum(['total', 'pontos']).default('total').describe('Só em ranking: total de conquistas ou pontos (comum 10, rara 35, épica 100)'), pagina: z.int().min(1).max(50).default(1),
    }), _meta: meta, annotations: { readOnlyHint: true, destructiveHint: false, openWorldHint: false },
  }, async a => {
    const p = eu(), texto = (l: string[]) => ({ content: [{ type: 'text' as const, text: l.join('\n') }] });
    if (a.operacao === 'ranking') {
      const r = feitos.ranking({ ordem: a.ordem, modo: a.modo, familia: a.familia, raridade: a.raridade }, p.d.id), linha = (q: (typeof r.linhas)[number]) => `${q.pos}. ${q.nome}: ${num(q.total)} conquistas, ${num(q.pontos)} pontos (${q.epicas} épicas, ${q.raras} raras, ${q.comuns} comuns)`;
      return texto([`Ranking de conquistas por ${a.ordem === 'pontos' ? 'pontos' : 'quantidade'}, ${r.total} personagem(ns):`, ...(r.linhas.length ? r.linhas.map(linha) : ['Ninguém ainda.']), r.voce ? `Você: ${linha(r.voce)}` : 'Você ainda não aparece nesta lista.']);
    }
    const g = feitos.pessoal(p), l = Object.entries(g.itens).map(([id, i]) => ({ c: POR_ID.get(id)!, i })).filter(({ c, i }) => (!a.familia || c.familia === a.familia) && (!a.raridade || c.raridade === a.raridade) && (a.operacao === 'todas' || !!i.tem === (a.operacao === 'obtidas')));
    if (a.operacao === 'proximas') l.sort((x, y) => y.i.fracao - x.i.fracao); if (a.operacao === 'obtidas') l.sort((x, y) => y.i.tem!.em - x.i.tem!.em);
    const paginas = Math.max(1, Math.ceil(l.length / LIMITE)), n = Math.min(a.pagina, paginas);
    const linha = ({ c, i }: (typeof l)[number]) => {
      const raridade = c.raridade ? RARIDADES[c.raridade].nome : 'Marca'; if (i.tem) return `- [${raridade}] ${c.nome}: obtida, modo ${MODOS_CONQUISTA[i.tem.modo]}. ${c.texto}`;
      const cheias = c.partes.filter((q, k) => i.valores[k] >= q.meta).length; return `- [${raridade}] ${c.nome}: ${Math.floor(i.fracao * 100)}%, ${c.partes.length > 1 ? `${cheias} de ${c.partes.length} partes` : `${num(Math.floor(i.valores[0]))} de ${num(c.partes[0].meta)}`}. ${c.texto}`;
    };
    return texto([`Você tem ${g.total} de ${g.disponiveis} conquistas e ${num(g.pontos)} pontos.`, ...(l.length ? l.slice((n - 1) * LIMITE, n * LIMITE).map(linha) : ['Nada nesta seleção.']), ...(paginas > 1 ? [`Página ${n} de ${paginas}.`] : [])]);
  });
}
