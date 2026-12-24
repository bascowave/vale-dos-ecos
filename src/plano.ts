// A linguagem de planos: a mesma para o piloto automático do humano e para o agente de IA.
// O modelo de linguagem decide o "quê"; o servidor executa o "como", passo a passo, sem gastar tokens.
import * as z from 'zod';
import { CRIATURAS, ITENS, RECEITAS, RECURSOS, type Pericia } from './conteudo.ts';
import { LUGARES } from './mapa.ts';
import { IDS_MODELOS, MODELOS, TROCAS, type ModeloId } from './ocorrencias.ts';
import { VILAREJOS } from './vilarejos.ts';
import type { Balanco } from './mundo.ts';

export const ACOES = ['coletar', 'cacar', 'ir', 'fabricar', 'vender', 'comprar', 'anunciar', 'encomendar', 'depositar', 'retirar', 'largar', 'pegar', 'equipar', 'comer', 'entregar_contratos', 'ampliar_mochila', 'consertar', 'seguir', 'reunir_grupo', 'esperar'] as const;
/** Só existem com os eventos ligados; com eles desligados, o esquema que os agentes recebem é o de sempre. */
export const ACOES_EVENTO = ['evento', 'trocar'] as const;

export const esquemaPasso = z.object({
  acao: z.enum(ACOES).describe('O que fazer neste passo'),
  alvo: z.string().max(40).optional().describe('coletar: id do recurso (ex. "pinheiro"). cacar: id da criatura (ex. "rato"). ir: id do lugar (ex. "vila"). seguir: nome de um membro do grupo; omita para seguir quem lidera. entregar_contratos: id do vilarejo do quadro; omita para o da vila (entrega contratos aceitos e etapas de missão)'),
  item: z.string().max(40).optional().describe('Id do item em fabricar, vender, comprar, anunciar, encomendar, depositar, retirar, largar, equipar e comer. Em vender/depositar, omita para levar todos os recursos e materiais'),
  quantidade: z.int().min(1).max(5000).optional().describe('Quantas unidades (ou abates). Padrão: 10 em coletar, 5 em cacar, 1 em fabricar/comprar, tudo em vender/depositar/largar, 10 em anunciar/encomendar (nesses dois é o total aberto: repetir só completa o que falta)'),
  preco: z.int().min(1).max(1_000_000).optional().describe('Obrigatório em anunciar (mínimo que você aceita por unidade) e encomendar (máximo que você paga por unidade)'),
  x: z.int().min(0).max(159).optional().describe('Somente em ir: coordenada x, no lugar de alvo'),
  y: z.int().min(0).max(159).optional().describe('Somente em ir: coordenada y'),
  segundos: z.int().min(1).max(43_200).optional().describe('Duração em esperar; tempo máximo em reunir_grupo (padrão 60); em seguir, omita para acompanhar sem prazo; em encomendar, quanto esperar a entrega antes de seguir (padrão: não espera; até 43200). Nos demais, até 600'),
});

export const esquemaPassoEventos = esquemaPasso.extend({
  acao: z.enum([...ACOES, ...ACOES_EVENTO]).describe('O que fazer neste passo'),
  alvo: z.string().max(40).optional().describe(`${esquemaPasso.shape.alvo.description}. evento: ${IDS_MODELOS.join(' ou ')}; o passo é a inscrição, espera abrir, vai até lá e luta até o fim. trocar: o que levar por fragmentos de eco (${Object.keys(TROCAS).join(', ')})`),
  segundos: z.int().min(1).max(43_200).optional().describe(`${esquemaPasso.shape.segundos.description}. Em evento, quanto esperar a abertura (padrão 1200; até 43200)`),
});

export const esquemaInstintos = z.object({
  curar_abaixo: z.int().min(0).max(95).describe('Come algo da mochila quando a vida cai abaixo desta porcentagem'),
  fugir_abaixo: z.int().min(0).max(90).describe('Foge para a vila e descansa abaixo desta porcentagem'),
  mochila_cheia: z.enum(['depositar', 'vender', 'parar']).describe('O que fazer quando a mochila enche durante a coleta ou a caça'),
  revidar: z.boolean().describe('Contra-atacar quem ataca'),
  esquivar: z.boolean().describe('Sair da área quando um inimigo anuncia um golpe forte no chão'),
});

/** Limites que o próprio plano se impõe. Sem ela, tudo segue como sempre foi. */
export const esquemaGuarda = z.object({
  regioes: z.array(z.string().max(40)).min(1).max(6).optional().describe('Só coleta e caça alvos destes lugares (ids de guia(tema "lugares")). Não limita idas à vila para guardar, vender ou consertar'),
  acima_do_nivel: z.int().min(0).max(40).default(3).describe('Quantos níveis acima do seu combate ainda se aceita. Evita alvos e caminhos perto de criaturas agressivas acima disso e recua se uma delas atacar'),
  comida_minima: z.int().min(0).max(50).default(0).describe('Com menos comidas que isto na mochila, para e reabastece antes do próximo alvo. 0 desliga'),
  comida_alvo: z.int().min(1).max(100).default(10).describe('Até quantas comidas levar ao reabastecer'),
  orcamento_comida: z.int().min(0).max(100_000).default(0).describe('Ouro do jogo que o plano inteiro pode gastar com pão. 0: só usa a comida do cofre'),
  sem_comida: z.enum(['voltar', 'continuar']).default('voltar').describe('Se não der para reabastecer: voltar à vila e encerrar o plano, ou seguir sem comida'),
});

export const esquemaPlano = z.object({
  nome: z.string().trim().max(40).optional(),
  intencao: z.string().trim().max(200).optional(),
  passos: z.array(esquemaPassoEventos).min(1).max(30),
  repetir: z.int().min(0).max(1000).default(1),
  guarda: esquemaGuarda.optional(),
});

export type Passo = z.infer<typeof esquemaPassoEventos>;
export type Instintos = z.infer<typeof esquemaInstintos>;
export type Plano = z.infer<typeof esquemaPlano>;
export type Guarda = z.infer<typeof esquemaGuarda>;
export type Atividade = 'andando' | 'coletando' | 'lutando' | 'fabricando' | 'descansando' | 'guardando' | 'reabastecendo' | 'esperando' | 'recuando' | 'caido';

export interface EstadoPlano {
  plano: Plano; indice: number; feito: number; volta: number;
  situacao: 'rodando' | 'pausado'; origem: 'humano' | 'agente';
  inicio: number; avancou: boolean; mortes: number; ultimaQueda?: number;
  ocorrencia?: string; // evento em que o passo atual se inscreveu
  prazo?: number; // fim do passo atual, em seguir e reunir_grupo
  // Medidas do andamento. Só contam com o plano rodando: pausa e servidor desligado ficam de fora. Tudo em ms.
  ativo?: number; ativoPasso?: number; primeiroEm?: number; // primeiroEm: quando saiu a primeira unidade do passo, para a viagem até lá não entrar no ritmo
  tempos?: Partial<Record<Atividade, number>>;
  duracoes?: ({ ms: number; feito: number } | null)[]; // da última vez que cada passo terminou
  ganhos?: Balanco;
  // Situação da guarda.
  gastoComida?: number; abastecendo?: boolean; semComida?: boolean; recuos?: number; semAlvoDesde?: number;
  recolher?: string; // motivo para voltar à vila e encerrar
  breve?: boolean; // tarefa curta pedida num painel: ao terminar, volta o que estava em andamento
}

export const INSTINTOS_PADRAO: Instintos = { curar_abaixo: 50, fugir_abaixo: 20, mochila_cheia: 'depositar', revidar: true, esquivar: true };

const normal = (s: string) => s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase().trim().replace(/[\s-]+/g, '_');

/** Aceita id ou nome ("Pinheiro", "erva-do-sol") e devolve o id. */
export function resolver(tabela: Record<string, { nome: string }>, texto: string): string | null {
  const t = normal(texto);
  if (Object.hasOwn(tabela, t)) return t;
  for (const [id, v] of Object.entries(tabela)) if (normal(v.nome) === t) return id;
  return null;
}

/** Confere os passos, troca nomes por ids e preenche os padrões. Os erros dizem como corrigir. */
export function prepararPlano(plano: Plano, nivel: (p: Pericia) => number): { plano: Plano; erros: string[]; avisos: string[] } {
  const erros: string[] = [], avisos: string[] = [];
  const passos = plano.passos.map((bruto, n): Passo => {
    const p = { ...bruto }, onde = `Passo ${n + 1} (${p.acao})`;
    const precisaItem = (tabela: Record<string, unknown> = ITENS, dica = 'consulte guia(tema: "itens")') => {
      if (!p.item) { erros.push(`${onde}: faltou "item".`); return; }
      const id = resolver(ITENS, p.item);
      if (!id || !Object.hasOwn(tabela, id)) erros.push(`${onde}: item "${p.item}" não serve aqui; ${dica}.`); else p.item = id;
    };
    if (p.acao !== 'encomendar' && p.acao !== 'evento' && (p.segundos ?? 0) > 600) erros.push(`${onde}: "segundos" vai até 600.`);
    switch (p.acao) {
      case 'coletar': {
        const texto = p.alvo ?? p.item ?? '';
        let id = resolver(RECURSOS, texto);
        if (!id) { // pediu pelo item ("madeira_pinho"): acha o recurso que o fornece
          const item = resolver(ITENS, texto);
          id = Object.keys(RECURSOS).find(r => RECURSOS[r].item === item) ?? null;
        }
        if (!id) { erros.push(`${onde}: recurso "${texto}" não existe. Opções: ${Object.keys(RECURSOS).join(', ')}.`); break; }
        p.alvo = id; delete p.item; p.quantidade ??= 10; break;
      }
      case 'cacar': {
        const id = resolver(CRIATURAS, p.alvo ?? '');
        if (!id) { erros.push(`${onde}: criatura "${p.alvo ?? ''}" não existe. Opções: ${Object.keys(CRIATURAS).join(', ')}.`); break; }
        if (CRIATURAS[id].nivel > nivel('combate') + 3) avisos.push(`${onde}: ${CRIATURAS[id].nome} é nível ${CRIATURAS[id].nivel} e você tem combate ${nivel('combate')}; risco alto de cair.`);
        p.alvo = id; p.quantidade ??= 5; break;
      }
      case 'ir': {
        if (p.x !== undefined && p.y !== undefined) { delete p.alvo; break; }
        const id = resolver(Object.fromEntries(LUGARES.map(l => [l.id, l])), p.alvo ?? '');
        if (!id) erros.push(`${onde}: informe alvo (${LUGARES.map(l => l.id).join(', ')}) ou x e y.`); else p.alvo = id;
        break;
      }
      case 'fabricar':
        precisaItem(RECEITAS, 'consulte guia(tema: "receitas")'); p.quantidade ??= 1;
        break;
      case 'comprar':
        precisaItem(Object.fromEntries(Object.entries(ITENS).filter(([, i]) => i.loja)), 'a mercadora só vende pao, espada_treino, machado_tosco, picareta_tosca, vara_tosca e foice_tosca'); p.quantidade ??= 1; break;
      case 'anunciar': case 'encomendar':
        precisaItem(); p.quantidade ??= 10;
        if (!p.preco) erros.push(`${onde}: faltou "preco", o ouro por unidade; consulte mercado(operacao: "listar").`);
        break;
      case 'retirar': case 'largar': case 'equipar': case 'comer': precisaItem(); if (p.acao === 'retirar') p.quantidade ??= 1; break;
      case 'vender': case 'depositar': if (p.item) precisaItem(); break;
      case 'entregar_contratos': { // sem alvo é o quadro da vila, como nas rotinas de sempre
        if (!p.alvo) break;
        const id = resolver(Object.fromEntries(LUGARES.map(l => [l.id, l])), p.alvo);
        if (id === 'vila') delete p.alvo; else if (VILAREJOS.some(v => v.id === id)) p.alvo = id!;
        else erros.push(`${onde}: não há quadro em "${p.alvo}". Opções: vila, ${VILAREJOS.map(v => v.id).join(', ')}.`);
        break;
      }
      case 'evento': case 'trocar': {
        const tabela: Record<string, { nome: string }> = p.acao === 'evento' ? MODELOS : TROCAS, id = resolver(tabela, p.alvo ?? p.item ?? '');
        if (!id) { erros.push(`${onde}: "${p.alvo ?? ''}" não existe. Opções: ${Object.keys(tabela).join(', ')}.`); break; }
        p.alvo = id; delete p.item; if (p.acao === 'evento') p.segundos ??= 1200; break;
      }
      case 'esperar': p.segundos ??= 10; break;
      case 'reunir_grupo': p.segundos ??= 60; break;
    }
    return p;
  });
  let guarda = plano.guarda;
  if (guarda) {
    const lugares = Object.fromEntries(LUGARES.map(l => [l.id, l])), teto = nivel('combate') + guarda.acima_do_nivel;
    const regioes = guarda.regioes?.map(t => { const id = resolver(lugares, t); if (!id) erros.push(`Guarda: o lugar "${t}" não existe. Opções: ${Object.keys(lugares).join(', ')}.`); return id ?? t; });
    guarda = { ...guarda, ...(regioes ? { regioes } : {}), comida_alvo: Math.max(guarda.comida_alvo, guarda.comida_minima) };
    passos.forEach((p, n) => { const c = p.acao === 'cacar' ? CRIATURAS[p.alvo ?? ''] : undefined; if (c && c.nivel > teto) erros.push(`Passo ${n + 1} (cacar): ${c.nome} é nível ${c.nivel} e a guarda deste plano só aceita até ${teto}. Aumente acima_do_nivel ou troque o alvo.`); });
  }
  return { plano: { ...plano, passos, ...(guarda ? { guarda } : {}) }, erros, avisos };
}

export function descreverPasso(p: Passo): string {
  const q = p.quantidade, item = p.item ? ITENS[p.item]?.nome ?? p.item : '';
  switch (p.acao) {
    case 'coletar': return `Coletar ${q}× ${ITENS[RECURSOS[p.alvo!].item].nome}`;
    case 'cacar': return `Caçar ${q}× ${CRIATURAS[p.alvo!].nome}`;
    case 'ir': return p.alvo ? `Ir até ${LUGARES.find(l => l.id === p.alvo)?.nome}` : `Ir até (${p.x}, ${p.y})`;
    case 'fabricar': return `Fabricar ${q}× ${item}`;
    case 'comprar': return `Comprar ${q}× ${item}`;
    case 'anunciar': return `Anunciar até ${q}× ${item} a ${p.preco} cada`;
    case 'encomendar': return `Encomendar até ${q}× ${item} a ${p.preco} cada`;
    case 'retirar': return `Retirar ${q}× ${item}`;
    case 'vender': return `Vender ${q ? q + '× ' : ''}${item || 'recursos e materiais'}`;
    case 'depositar': return `Depositar ${q ? q + '× ' : ''}${item || 'recursos e materiais'}`;
    case 'largar': return `Largar ${q ? q + '× ' : ''}${item}`;
    case 'pegar': return 'Pegar o que está no chão';
    case 'equipar': return `Equipar ${item}`;
    case 'comer': return `Consumir ${item}`;
    case 'entregar_contratos': return `Entregar no quadro ${p.alvo ? `em ${LUGARES.find(l => l.id === p.alvo)?.nome}` : 'na vila'}`;
    case 'ampliar_mochila': return 'Ampliar a mochila';
    case 'consertar': return 'Consertar o equipamento';
    case 'seguir': return `Seguir ${p.alvo ?? 'quem lidera o grupo'}${p.segundos ? ` por ${p.segundos}s` : ''}`;
    case 'reunir_grupo': return 'Reunir o grupo';
    case 'evento': return `Participar: ${MODELOS[p.alvo as ModeloId]?.nome ?? p.alvo}`;
    case 'trocar': return `Trocar fragmentos: ${TROCAS[p.alvo!]?.nome ?? p.alvo}`;
    case 'esperar': return `Esperar ${p.segundos}s`;
  }
}
