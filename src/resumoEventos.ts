// Os eventos em palavras e dados para os agentes. A tela recebe os mesmos fatos por rede.ts.
import { ITENS } from './conteudo.ts';
import { FAIXAS, METAS, MODOS_ECO, type Faixa, type ModoEco } from './eco.ts';
import { catalogo } from './eventos.ts';
import { tempoCurto, type Jogador, type Mundo } from './mundo.ts';
import { IDS_MODELOS, type ModeloId } from './ocorrencias.ts';

const CATALOGO = catalogo(), itens = (l: Record<string, number>) => Object.entries(l).map(([k, n]) => `${n}× ${ITENS[k].nome}`).join(', ');
const faixa = ([a, b]: [number, number]) => (a === b ? `${a}` : `${a} a ${b}`);
type Vista = ReturnType<NonNullable<Mundo['eventos']>['vista']>[number];

function estado(m: Mundo, v: Vista) {
  const c = CATALOGO[v.modelo];
  if (v.estado === 'ativa') return `em luta, fase ${v.fase + 1} de ${c.fases.length} (${c.fases[v.fase].nome}), resta ${tempoCurto(v.ate! - m.agora)}${v.fechada ? ', entrada fechada' : ''}`;
  return v.estado === 'aberta' ? 'aberto, esperando gente na área' : `abre em ${tempoCurto(v.inicio - m.agora)}`;
}
/** Uma linha por evento, para o fim de observar. */
export const linhaDeEventos = (m: Mundo, p: Jogador) => 'Eventos (ferramenta eventos): ' + m.eventos!.vista().map(v => `${CATALOGO[v.modelo].nome} ${estado(m, v)}${m.eventos!.inscrito(v.id, p.d.id) ? ' (você está inscrito)' : ''}`).join('; ') + '.';

export function dadosCalendario(m: Mundo, p: Jogador) {
  const nivel = m.nivel(p, 'combate');
  return { agora: m.agora, eventos: m.eventos!.vista().map(v => { const c = CATALOGO[v.modelo]; return { evento: v.modelo, nome: c.nome, categoria: c.categoria, lugar: c.lugar, x: c.x, y: c.y, estado: v.estado, abre_em: v.inicio, abre_em_segundos: Math.max(0, Math.round((v.inicio - m.agora) / 1000)), fase: v.estado === 'ativa' ? c.fases[v.fase].nome : null, objetivo: v.estado === 'ativa' ? c.fases[v.fase].objetivo : null, resta_segundos: v.ate ? Math.max(0, Math.round((v.ate - m.agora) / 1000)) : null, entrada_fechada: v.fechada, inscritos: v.inscritos, combate_minimo: c.minimo, combate_recomendado: c.recomendado, pode_entrar: nivel >= c.minimo && !v.fechada, inscrito: m.eventos!.inscrito(v.id, p.d.id) }; }) };
}
export const resumirCalendario = (m: Mundo, p: Jogador) => m.eventos!.vista().map(v => {
  const c = CATALOGO[v.modelo];
  return `${v.modelo}: ${c.nome}, ${c.lugar} (${c.x},${c.y}), ${estado(m, v)}. Combate ${c.minimo}+, recomendado ${c.recomendado[0]} a ${c.recomendado[1]}. ${v.inscritos} inscrito(s)${m.eventos!.inscrito(v.id, p.d.id) ? ', você entre eles' : ''}.${v.estado === 'ativa' ? ` Objetivo: ${c.fases[v.fase].objetivo}` : ''}`;
}).join('\n') + '\nPara participar: executar_plano com {"acao":"evento","alvo":"<id>","segundos":<quanto esperar abrir>}. O passo inscreve, espera, vai até lá e luta. Leve comida e prefira guardar o que for valioso antes.';

export function dadosDetalhe(id: ModeloId) { return { evento: id, ...CATALOGO[id] }; }
export function resumirDetalhe(id: ModeloId) {
  const c = CATALOGO[id], t = c.premio;
  return [`${c.nome}: ${c.resumo}`, `Área: ${c.raio} casas em volta de (${c.x},${c.y}). Dura no máximo ${tempoCurto(c.limite)}. Combate ${c.minimo}+, recomendado ${c.recomendado[0]} a ${c.recomendado[1]}.`,
    'Fases:', ...c.fases.map((f, n) => `${n + 1}. ${f.nome}: ${f.objetivo}`),
    `Prêmio de cada participante: ${t.xp} de experiência, ${faixa(t.ouro)} de ouro, ${t.fragmentos} fragmento(s) de eco, ${Object.entries(t.itens).map(([k, q]) => `${faixa(q)}× ${ITENS[k].nome}`).join(', ')}; chance de ${t.raros.map(r => `${ITENS[r.item].nome} (${Math.round(r.chance * 100)}%)`).join(', ')}. Diminui nas vitórias repetidas do mesmo dia e para quem está muito acima do nível.`,
    `Vale ${c.pontos} pontos de eco, até 20% a mais pela contribuição; contam as 3 melhores participações de cada tipo por semana.`,
    'Prêmio e pontos pedem contribuição de pelo menos um quarto da parte justa e presença em boa parte da luta. O prêmio é seu: ninguém disputa saque.'].join('\n');
}

export function dadosRanking(m: Mundo, p: Jogador, f: { modo?: ModoEco; faixa?: Faixa }) {
  const l = m.eventos!.ranking(f), publica = ({ conta: _, modo, ...q }: (typeof l)[number]) => ({ ...q, modo: MODOS_ECO[modo] }), eu = l.find(q => q.conta === p.d.id);
  return { modo: f.modo ? MODOS_ECO[f.modo] : 'todos', faixa: f.faixa ? FAIXAS[f.faixa].nome : 'todas', total: l.length, linhas: l.slice(0, 20).map(publica), voce: eu ? publica(eu) : null };
}
export const resumirRanking = (d: ReturnType<typeof dadosRanking>) => [`Contribuição da semana (modo: ${d.modo}; faixa: ${d.faixa}):`, ...(d.linhas.length ? d.linhas.map(l => `${l.posicao}. ${l.nome}: ${l.pontos} pontos, ${l.participacoes} participação(ões), ${l.modo}`) : ['Ninguém pontuou ainda.']), d.voce ? `Você: ${d.voce.posicao}º, ${d.voce.pontos} pontos.` : 'Você ainda não pontuou nesta lista.'].join('\n');

export function resumirResultados(m: Mundo, p: Jogador) {
  const r = m.eventos!.pessoal(p);
  return [`Semana: ${r.semana.pontos} pontos de eco; metas em ${METAS.map(x => x.pontos).join(', ')}. Vira em ${tempoCurto(r.semana.termina - m.agora)}.`, ...r.semana.metas.map(x => `- ${x.pontos} pontos: ${x.premio}${x.feita ? ' (alcançada)' : ''}`),
    `Fragmentos de eco: ${r.fragmentos}. Trocas, com o passo {"acao":"trocar","alvo":"<id>"}:`, ...r.trocas.map(t => `- ${t.id}: ${t.nome}, ${t.fragmentos} fragmentos${t.ouro ? `, ${t.ouro} de ouro` : ''}${Object.keys(t.itens).length ? `, ${itens(t.itens)}` : ''}${t.trava ? ` (${t.trava})` : ' (pode trocar)'}`),
    ...(r.caixa.length ? ['Esperando espaço no cofre:', ...r.caixa.map(c => `- ${c.nome}: ${itens(c.itens)}`)] : []),
    'Últimos eventos:', ...(r.resultados.length ? r.resultados.map(x => `- ${x.nome}, ${x.estado}: contribuição ${x.contribuicao}% da parte justa, ${x.pontos} pontos, ${x.modo}, ${x.mortes} queda(s)${x.premio ? `. Prêmio: ${x.premio}` : ''}${x.elegivel ? '' : '. Abaixo do mínimo para prêmio'}`) : ['- nenhum ainda'])].join('\n');
}
