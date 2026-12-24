// Como o mundo é descrito em texto para um modelo de linguagem: curto, com ids prontos para uso.
import { CRIATURAS, type Criatura, DURA_NO_CHAO, ESPACOS_MOCHILA, ESPACOS_POR_ALFORJE, ITENS, NIVEL_MAXIMO, PRECO_ALFORJES, PERICIAS, PERICIA_DO_SLOT, RECEITAS, RECURSOS, CICLO_CONTRATOS, CONFIANCA, CONTRATOS_ACEITOS, CONTRATOS_POR_QUADRO, xpDoNivel, type Pericia, type Slot } from './conteudo.ts';
import { LUGARES } from './mapa.ts';
import { ALCANCE_CONVERSA, NPCS } from './npcs.ts';
import { contar, type Balanco, type Jogador, type Mundo } from './mundo.ts';
import { QUADROS, grauDe, nomeDoTamanho, premioDaMissao, type Contrato } from './contratos.ts';
import { HISTORIAS } from './missoes.ts';
import type { ResumoItem } from './mercado.ts';
import { descreverPasso } from './plano.ts';
import { MAX_GRUPO } from './grupos.ts';
import { VILAREJOS } from './vilarejos.ts';

const lista = (m: Record<string, number>) => Object.entries(m).map(([k, n]) => `${k}×${n}`).join(', ') || 'vazio';
const NOME_CONTROLE = { h: 'humano', r: 'rotina', a: 'agente de IA', m: 'morador do servidor' };

export function resumirBalanco(b: Balanco): string {
  const partes = [
    ...Object.entries(b.itens).map(([k, n]) => `+${n} ${k}`),
    ...Object.entries(b.xp).map(([k, n]) => `+${n} xp de ${k}`),
    ...Object.entries(b.abates).map(([k, n]) => `${n} ${k} abatido(s)`),
  ];
  if (b.ouro) partes.push(`${b.ouro > 0 ? '+' : ''}${b.ouro} de ouro`);
  if (b.mortes) partes.push(`${b.mortes} queda(s)`);
  return partes.join(', ') || 'nada novo';
}

export function resumirPlano(p: Jogador): string {
  const e = p.d.plano; if (!e) return 'Sem plano ativo (personagem parado).';
  const passo = e.plano.passos[e.indice], total = e.plano.passos.length;
  const conta = passo && (passo.acao === 'coletar' || passo.acao === 'cacar' || passo.acao === 'fabricar') ? ` [${e.feito}/${passo.quantidade}]` : '';
  const volta = e.plano.repetir === 1 ? '' : `, volta ${e.volta + 1}${e.plano.repetir ? `/${e.plano.repetir}` : ' (sem fim)'}`;
  const extra = p.fuga ? ' — recuando para se curar' : p.guardando ? ' — esvaziando a mochila' : '';
  return `Plano ${e.situacao}${e.plano.nome ? ` "${e.plano.nome}"` : ''}: passo ${Math.min(e.indice + 1, total)}/${total}${volta}: ${passo ? descreverPasso(passo) + conta : 'fechando a volta'}${extra}.${p.d.interrompido ? ' Depois, volta ao plano interrompido.' : ''}`;
}

export function resumirGrupo(m: Mundo, p: Jogador): string[] {
  const g = m.grupos.de(p), l: string[] = [];
  if (g) l.push(`Grupo (${g.membros.length}/${MAX_GRUPO}): ${g.membros.map(q => {
    const j = m.jogadores.get(q.id), papel = q.id === g.lider ? ', lidera' : '';
    return j ? `${q.nome}${j === p ? ' (você)' : ''} [vida ${Math.ceil(j.d.vida)}/${m.vidaMaxima(j)}, combate ${m.nivel(j, 'combate')}, ${NOME_CONTROLE[m.controle(j)]}, ${m.mapa.lugarEm(j.x, j.y)?.nome ?? 'campo aberto'} (${j.x},${j.y})${papel}]` : `${q.nome} [fora do vale${papel}]`;
  }).join('; ')}.`);
  const c = m.grupos.convitesPara(p); if (c.length) l.push(`Convites de grupo esperando resposta: ${c.map(q => q.nome).join(', ')}. Responda com a ferramenta grupo.`);
  return l;
}

const falta = (ms: number) => (ms > 86_400_000 ? `${Math.round(ms / 86_400_000)} d` : `${Math.max(1, Math.round(ms / 3_600_000))} h`);
/** O que o personagem tem aberto no mercado. */
export function minhasOfertas(m: Mundo, p: Jogador): string[] {
  return m.banco.ofertasDe(p.d.id).map(o => `#${o.id} ${o.lado === 'venda' ? 'vende' : 'encomenda'} ${o.item}×${o.quantidade} a ${o.preco} cada (vence em ${falta(o.vence - m.agora)})`);
}
const historia = (r?: ResumoItem) => (r?.volume ? `7 dias: média ${r.media}, último ${r.ultimo}, ${r.volume} un.` : 'sem negócios em 7 dias');
export function resumirMercado(m: Mundo): string {
  const l = Object.entries(m.mercado.resumo()).map(([k, r]) => `${k}: ${r.venda ? `à venda desde ${r.venda}` : 'ninguém vende'}; ${r.compra ? `encomendas até ${r.compra}` : 'ninguém procura'}; ${historia(r)}; mercadora paga ${m.precoDeVenda(k)}`);
  return l.length ? l.join('\n') + '\nUse listar com item para ver as ofertas e os ids.' : 'Mercado vazio no momento.';
}
export function verMercado(m: Mundo, item: string): string {
  const o = m.banco.ofertas(item, 15), l = (lado: string) => o.filter(x => x.lado === lado).map(x => `  #${x.id} ${x.quantidade}× a ${x.preco}, de ${x.dono_nome}`);
  return [`${item}: ${historia(m.mercado.resumo()[item])}; a mercadora paga ${m.precoDeVenda(item)}.`, 'À venda (use fechar para comprar):', ...(l('venda').length ? l('venda') : ['  nada']), 'Encomendas (use fechar para vender):', ...(l('compra').length ? l('compra') : ['  nenhuma'])].join('\n');
}

const pedido = (q: { tipo: string; alvo: string; quantidade: number }, feito?: number) => `${q.tipo} ${q.alvo} ${feito === undefined ? '×' : feito + '/'}${q.quantidade}`;
const pago = (c: Contrato) => `${c.ouro} de ouro, ${c.xp} xp de ${c.pericia}`;
export function emAndamento(m: Mundo, p: Jogador): string[] {
  const k = m.contratos;
  return [
    ...QUADROS.filter(id => k.quadro(p, id).etapa).map(id => {
      const q = k.quadro(p, id), s = HISTORIAS[id].missoes[q.missao], e = k.etapa(p, id);
      return `  - missão "${s.nome}" (${id}), etapa ${Math.min(q.etapa!.n + 1, s.etapas.length)}/${s.etapas.length}: ${e ? pedido(e, e.feito) : 'tudo feito'}${k.missaoPronta(p, id) ? ' → PRONTA, entregue no quadro' : ''}`;
    }),
    ...p.d.contratos.filter(c => c.aceito).map(c => `  - contrato #${c.id} (${c.quadro}): ${pedido(c, k.feito(p, c))} → ${k.pronto(p, c) ? 'PRONTO, entregue no quadro; ' : ''}${pago(c)}`),
  ];
}
/** Todos os quadros: ofertas do dia, confiança e a missão disponível em cada um. */
export function verQuadros(m: Mundo, p: Jogador): string {
  const k = m.contratos, andamento = emAndamento(m, p);
  return ['Em andamento:', ...(andamento.length ? andamento : ['  - nada']), `Quadros (ofertas trocam em ${falta(k.renovaEm)}; até ${CONTRATOS_ACEITOS} contratos aceitos por vez):`, ...QUADROS.flatMap(id => {
    const q = k.quadro(p, id), h = HISTORIAS[id], s = h.missoes[q.missao], trava = k.trava(p, id);
    return [`${id}: confiança ${q.confianca} (${CONFIANCA[grauDe(q.confianca)].nome})`,
      !s ? `  história "${h.nome}" concluída` : q.etapa ? `  missão "${s.nome}" em andamento` : `  missão "${s.nome}", com ${h.quem} em (${k.encarregado(id).x},${k.encarregado(id).y}): "${s.abertura}" Etapas: ${s.etapas.map(e => pedido(e)).join(' → ')}. Prêmio: ${premioDaMissao(s).ouro} de ouro, ${lista(s.itens)}.${trava ? ` BLOQUEADA: ${trava}` : ''}`,
      ...p.d.contratos.filter(c => c.quadro === id && !c.aceito).map(c => `  #${c.id} ${nomeDoTamanho(c)}: ${pedido(c)} → ${pago(c)}`)];
  })].join('\n');
}

/** O que uma criatura faz além de bater, para decidir se vale a luta. */
function manhas(c: Criatura): string {
  const l = [c.veneno && `veneno ${Math.round(c.veneno.chance * 100)}% (${c.veneno.dano}/s por ${c.veneno.vezes}s)`, c.alcance && `ataca a até ${c.alcance} casas`, c.bando && 'chama o bando', c.pancada && `golpe em área anunciado (raio ${c.pancada.raio}, ${c.pancada.forca}× o dano)`,
    c.invoca && `chama ${c.invoca.tipo}`, c.furia && `enfurece após ${c.furia.apos / 1000}s de luta`].filter(Boolean);
  return l.length ? `; ${l.join(', ')}` : '';
}

/** Oportunidades concretas agora. Poupam o agente de cruzar tabelas sozinho. */
/** O que dá para fazer agora. O agente recebe os ids e os nomes dos passos; a pessoa, o texto do jogo. */
export function oportunidades(m: Mundo, p: Jogador, pessoa = false): string[] {
  const nome = (k: string) => (pessoa ? ITENS[k].nome : k);
  const o: string[] = [], tem = (k: string) => (p.d.mochila[k] ?? 0) + (p.d.cofre[k] ?? 0);
  const k = m.contratos, prontos = QUADROS.map(id => [id, p.d.contratos.filter(c => c.quadro === id && k.pronto(p, c)).length + (k.missaoPronta(p, id) ? 1 : 0)] as const).filter(q => q[1]);
  if (prontos.length) o.push(`Pronto para entregar: ${prontos.map(([id, n]) => `${n} em ${LUGARES.find(l => l.id === id)!.nome}${id === 'vila' || pessoa ? '' : ` (alvo ${id})`}`).join(', ')}.${pessoa ? '' : ' Use o passo entregar_contratos.'}`);
  const novas = QUADROS.filter(id => HISTORIAS[id].missoes[k.quadro(p, id).missao] && !k.quadro(p, id).etapa && !k.trava(p, id));
  if (novas.length) o.push(`Missão esperando você em: ${novas.map(id => LUGARES.find(l => l.id === id)!.nome).join(', ')}.`);
  const custo = m.precoAlforje(p);
  if (custo !== null && p.d.ouro >= custo) o.push(`Dá para ampliar a mochila por ${custo} de ouro${pessoa ? ', com Iara, na vila' : ': passo ampliar_mochila'}.`);
  const gastas = Object.values(p.d.equipado).filter(k => (p.d.desgaste?.[k] ?? 0) >= 60);
  if (gastas.length) o.push(`${gastas.map(k => (pessoa ? `${nome(k)}: ${Math.floor(p.d.desgaste![k])}% de desgaste` : `${k} está ${Math.floor(p.d.desgaste![k])}% gasto`)).join(', ')}${pessoa ? `. Conserte na forja da vila por ${m.custoConserto(p)} de ouro.` : `: passo consertar (${m.custoConserto(p)} de ouro).`} Rende cada vez menos e, em 100%, quebra e se perde.`);
  const forca = (k?: string) => { const i = ITENS[k ?? '']; return i ? (i.ataque ?? 0) + (i.defesa ?? 0) + (i.rapidez ?? 0) * 100 : 0; };
  for (const [k, i] of Object.entries(ITENS)) {
    if (!i.slot || forca(k) <= forca(p.d.equipado[i.slot])) continue;
    const podeUsar = m.nivel(p, PERICIA_DO_SLOT[i.slot]) >= (i.nivel ?? 1), r = RECEITAS[k];
    if (tem(k) && podeUsar) o.push(pessoa ? `Você tem algo melhor para usar: ${nome(k)}. ${p.d.mochila[k] ? 'Equipe pela mochila' : 'Está no cofre: retire e equipe'}.` : `Você tem ${k}, melhor que o equipado: ${p.d.mochila[k] ? '' : 'retirar e '}equipar.`);
    else if (!tem(k) && podeUsar && r && m.nivel(p, 'oficio') >= r.nivel && p.d.ouro >= (r.ouro ?? 0) && Object.entries(r.ingredientes).every(([g, n]) => tem(g) >= n)) o.push(pessoa ? `Dá para fabricar agora, e é melhor que o que você usa: ${nome(k)}.` : `Dá para fabricar ${k} agora, melhor que o equipado.`);
    else if (!tem(k) && podeUsar && i.loja && !p.d.equipado[i.slot] && p.d.ouro >= i.loja) o.push(`Dá para comprar ${nome(k)} por ${i.loja} de ouro.`);
  }
  if (!Object.keys(p.d.mochila).some(k => ITENS[k].cura)) o.push(`Sem comida na mochila: leve ${nome('pao')}, ${nome('lambari_assado')} ou ${nome('pocao_vida')} antes de lutar.`);
  return o.slice(0, 5);
}

export function observar(m: Mundo, p: Jogador): string {
  const l = m.mapa.lugarEm(p.x, p.y), pericias = (Object.keys(PERICIAS) as Pericia[]).map(k => { const n = m.nivel(p, k); return `${k} ${n}${n < NIVEL_MAXIMO ? ` (faltam ${xpDoNivel(n + 1) - p.d.xp[k]} xp)` : ''}`; }).join(', ');
  const perto = new Map<string, { n: number; d: number }>(), pessoas: string[] = [];
  for (const e of m.vizinhos(p.x, p.y)) {
    if (e === p) continue;
    const d = Math.max(Math.abs(e.x - p.x), Math.abs(e.y - p.y));
    if (e.classe === 'j') { pessoas.push(`${e.d.nome} (combate ${m.nivel(e, 'combate')}, ${NOME_CONTROLE[m.controle(e)]}, a ${d} casas)`); continue; }
    if (e.classe === 'r' ? e.cargas <= 0 : e.renasceEm > 0) continue;
    const v = perto.get(e.tipo) ?? { n: 0, d }; v.n++; v.d = Math.min(v.d, d); perto.set(e.tipo, v);
  }
  // Aqui só o que está em andamento; as ofertas dos quadros ficam na ferramenta contratos.
  const contratos = emAndamento(m, p);
  const dicas = oportunidades(m, p), minhas = minhasOfertas(m, p);
  return [
    `${p.d.nome}: vida ${Math.ceil(p.d.vida)}/${m.vidaMaxima(p)}, ouro ${p.d.ouro}, em ${l?.nome ?? 'campo aberto'} (${p.x},${p.y}).${p.renasceEm ? ' CAÍDO, renascendo.' : ''}`,
    `Perícias: ${pericias}.`,
    `Equipado: ${Object.entries(p.d.equipado).map(([s, i]) => `${s}=${i}${p.d.desgaste?.[i] ? ` (${Math.floor(p.d.desgaste[i])}% gasto)` : ''}`).join(', ') || 'nada'}.`,
    `Mochila (${contar(p.d.mochila)}/${m.capacidade(p)}): ${lista(p.d.mochila)}.`,
    `Cofre: ${lista(p.d.cofre)}.`,
    ...(p.d.chao?.length ? [`No chão, só para você: ${p.d.chao.map(s => `${s.n} ${s.item} em (${s.x},${s.y}), some em ${Math.max(1, Math.ceil((s.ate - m.agora) / 60_000))} min`).join('; ')}. Use o passo pegar.`] : []),
    resumirPlano(p),
    `Instintos: ${JSON.stringify(p.d.instintos)}`,
    ...resumirGrupo(m, p),
    'Contratos e missões em andamento:', ...(contratos.length ? contratos : ['  - nada; veja os quadros com contratos(operacao: "ver")']),
    ...(minhas.length ? ['No mercado:', ...minhas.map(o => '  - ' + o)] : []),
    `Perto: ${[...perto].sort((a, b) => a[1].d - b[1].d).slice(0, 10).map(([t, v]) => `${t}×${v.n} (a ${v.d})`).join(', ') || 'nada de interesse'}.`,
    pessoas.length ? `Personagens por perto: ${pessoas.slice(0, 8).join('; ')}.` : 'Ninguém por perto.',
    ...(dicas.length ? ['Oportunidades:', ...dicas.map(d => '  - ' + d)] : []),
  ].join('\n');
}

export const TEMAS = ['geral', 'planos', 'recursos', 'criaturas', 'receitas', 'itens', 'lugares', 'precos'] as const;
export function guia(m: Mundo, p: Jogador, tema: (typeof TEMAS)[number]): string {
  switch (tema) {
    case 'geral': return `Vale dos Ecos é um MMO-RPG persistente: humanos e agentes de IA jogam com as mesmas regras, tempos e limites.
Ciclo: coletar → fabricar → vender ou cumprir contratos → melhorar equipamento → ir a regiões mais difíceis. Os grandes desafios são o Guardião de Cinzas (ruinas, 3 ou mais por volta do nível 24) e o Soberano do Inverno (picos, 4 ou mais por volta do nível 36).
- A mochila começa com ${ESPACOS_MOCHILA} espaços e cada ampliação dá mais ${ESPACOS_POR_ALFORJE} (custos em ouro: ${PRECO_ALFORJES.join(', ')}); o cofre da vila guarda o resto. Itens nunca se perdem ao cair, mas 8% do ouro sim.
- O que não couber na mochila fica no chão por ${DURA_NO_CHAO / 60_000} minutos e só o dono pode pegar; coletar e cacar já buscam o que ficou por perto. O passo largar joga um item no chão pelo mesmo tempo, e pegar recolhe tudo.
- A mercadora paga menos a cada unidade do mesmo item e o preço se recupera em minutos: diversifique, fabrique, ou negocie com outros jogadores.
- No mercado, anúncios de venda e encomendas se cruzam sozinhos, pelo preço de quem chegou primeiro. A encomenda retém o ouro; tudo vence em 7 dias e volta para você. Quem vende paga 5%. Limites: 12 abertos por personagem e, por item a cada 4 horas, compra de 400 unidades (10 se for equipamento).
- Contratos: há oito quadros (${QUADROS.join(', ')}), cada um com até ${CONTRATOS_POR_QUADRO} ofertas, que trocam a cada ${CICLO_CONTRATOS / 3_600_000} horas. É preciso aceitar com a ferramenta contratos (até ${CONTRATOS_ACEITOS} por vez) e só abates feitos depois disso contam. Aceito, não vence. Entregue no quadro de quem pediu com o passo entregar_contratos, com itens da mochila ou do cofre.
- Missões: cada quadro conta uma história em capítulos, feita uma vez só, com etapas em ordem e prêmio melhor. Não ocupam vaga de contrato. Para aceitar, é preciso estar a até ${ALCANCE_CONVERSA} casas de quem cuida do quadro: contratos(operacao: "ver") traz as coordenadas; use ir{x,y} e aceite ao chegar. Contratos e missões dão confiança, que libera os capítulos seguintes e aumenta o pagamento em até 15%.
- Na vila, cada serviço tem quem o atenda: ${NPCS.map(n => `${n.nome} (${n.servico})`).join(', ')} e Iara (mercadora). Os passos já vão ao lugar certo sozinhos.
- Vilarejos também são zona segura: nada ataca ali e a vida volta rápido.
- Ferramentas (machado, picareta, vara, foice) aceleram a coleta. Comida cura no meio da luta. Na vila a vida volta rápido.
- Peças fabricadas se gastam com o uso: a partir de 60% rendem cada vez menos e, em 100%, quebram e se perdem. Ponha o passo consertar em toda rotina longa: na vez dele, vai à forja se algo passou de 30%; e, se algo chegar a 90% no meio de um passo coletar ou cacar, vai na hora, desde que haja ouro. Se uma peça quebrar, a melhor reserva na mochila é equipada sozinha. Peças de nível alto cobram taxa da oficina.
- Inimigos têm truques (veneno, bando, tiro, golpe em área): veja guia(tema: "criaturas"). pocao_vida e elixir cortam o veneno. Criaturas 4 níveis abaixo de você não atacam primeiro.
- O instinto esquivar sai dos golpes anunciados; entre lutas, o personagem descansa sozinho se a vida estiver baixa.
- Grupos têm até 5 membros. Quem está a até 20 casas do abate divide a experiência (o total cresce com o grupo) e o ouro; os itens vão em rodízio. No chefe, cada um que causou ao menos 4% do dano sorteia o próprio saque. Quem está mais de 8 níveis abaixo da criatura recebe menos experiência.
- Para o chefe: quem lidera usa ir ruinas → reunir_grupo → cacar guardiao; os demais usam seguir. Leve poções. Se a luta passar de 150 s, ele enfurece; se todos se afastarem, recupera a vida.
- Seu dono pode assistir a tudo e assumir o controle a qualquer momento.`;
    case 'planos': return `Um plano é uma lista de passos que o servidor executa sozinho, sem precisar de você a cada ação.
Passos: coletar{alvo,quantidade} cacar{alvo,quantidade} ir{alvo | x,y} fabricar{item,quantidade} vender{item?,quantidade?} comprar{item,quantidade} anunciar{item,quantidade,preco} encomendar{item,quantidade,preco,segundos?} depositar{item?,quantidade?} retirar{item,quantidade} largar{item,quantidade?} pegar{} equipar{item} comer{item} entregar_contratos{alvo?} ampliar_mochila{} consertar{} seguir{alvo?,segundos?} reunir_grupo{segundos?} esperar{segundos}
- O personagem anda sozinho até onde o passo precisa; não é preciso "ir" antes de coletar, vender ou fabricar.
- Em grupo: seguir acompanha um membro e ataca o que ele atacar; reunir_grupo espera os outros chegarem perto e falha se não vierem a tempo.
- fabricar busca no cofre o que faltar na mochila. vender só vende o que está na mochila (use retirar antes).
- comprar é na mercadora; anunciar e encomendar são no mercado entre jogadores. Neles, quantidade é o total que você quer aberto: numa rotina, a volta seguinte só completa o que falta. encomendar com segundos espera a entrega antes de seguir; o que chega fica no cofre, onde fabricar encontra.
- repetir: 1 = uma vez, N = N voltas, 0 = sem fim. Para se uma volta inteira não render nada.
- Antes de começar, os passos são conferidos em ordem: cada um conta com o que os anteriores rendem (nível, material, ouro, ferramenta). O que é impossível impede o plano; o resto vira aviso. conferir_plano faz só essa conferência.
- objetivos mostra contratos e missões com o próximo passo e monta uma rota que aproveita caçadas em comum. É sugestão: aceitar continua com você.
- guarda (opcional) é o farm defensivo: {"regioes":["prado"],"acima_do_nivel":2,"comida_minima":3,"comida_alvo":10,"orcamento_comida":100,"sem_comida":"voltar"}. Contorna criaturas agressivas acima do limite, recua se uma atacar, repõe comida do cofre ou comprando até o orçamento e, sem saída segura, volta à vila e encerra. Sem guarda, nada muda.
- O andamento traz tempo por atividade, quanto falta e ganho previsto e real. "Pelo menos" é conta de tabela, sem viagem; "no ritmo medido" já inclui tudo. Quando não dá para prever, diz por quê.
Exemplo de farm: passos [{"acao":"coletar","alvo":"cobre","quantidade":40},{"acao":"fabricar","item":"barra_cobre","quantidade":20},{"acao":"vender","item":"barra_cobre"}], repetir 5.`;
    case 'recursos': return Object.entries(RECURSOS).map(([k, r]) => `${k}: ${r.pericia} ${r.nivel}+, dá ${r.item}, ${r.xp} xp, ${r.tempo / 1000}s${m.nivel(p, r.pericia) < r.nivel ? ' (bloqueado para você)' : ''}`).join('\n');
    case 'criaturas': return Object.entries(CRIATURAS).map(([k, c]) => `${k}: nível ${c.nivel}, vida ${c.vida}, ataque ${c.ataque}, ${c.xp} xp, ${c.agressivo ? 'agressivo' : 'pacífico'}${c.chefe ? ', CHEFE (vá em grupo)' : ''}${manhas(c)}; saque: ${c.saque.map(s => `${s.item} ${Math.round(s.chance * 100)}%`).join(', ')}`).join('\n');
    case 'receitas': return Object.entries(RECEITAS).map(([k, r]) => `${k}: ofício ${r.nivel}+, ${Object.entries(r.ingredientes).map(([i, n]) => `${n} ${i}`).join(' + ')}${r.ouro ? ` + ${r.ouro} de ouro` : ''}, ${r.xp} xp${m.nivel(p, 'oficio') < r.nivel ? ' (bloqueado para você)' : ''}`).join('\n');
    case 'itens': return Object.entries(ITENS).map(([k, i]) => `${k}: ${i.tipo}${i.cura ? `, cura ${i.cura}` : ''}${i.antidoto ? ', corta veneno' : ''}${i.ataque ? `, ataque ${i.ataque}` : ''}${i.defesa ? `, defesa ${i.defesa}` : ''}${i.rapidez ? `, coleta ${Math.round(i.rapidez * 100)}% mais rápida` : ''}${i.nivel ? `, exige ${PERICIA_DO_SLOT[i.slot as Slot]} ${i.nivel}` : ''}${i.loja ? `, à venda por ${i.loja}` : ''}`).join('\n');
    case 'lugares': return LUGARES.map(l => `${l.id} (${l.x},${l.y}) níveis ${l.nivel}: ${l.descricao}`).join('\n');
    case 'precos': return 'A mercadora paga agora (preço cheio entre parênteses):\n' + Object.entries(ITENS).map(([k, i]) => `${k} ${m.precoDeVenda(k)} (${i.preco})`).join(', ') + '\n\nMercado entre jogadores:\n' + resumirMercado(m);
  }
}
