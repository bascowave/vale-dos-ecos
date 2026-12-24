// Planejador de contratos e missões: mostra cada objetivo com estado e requisitos e monta a rota que aproveita o que se sobrepõe.
// A mesma caçada vale para todos os pedidos aceitos daquela criatura; itens entregues, não: cada pedido leva os seus.
// Só recomenda. Aceitar, e mandar executar, continua sendo escolha de quem joga.
import { CONFIANCA, CONTRATOS_ACEITOS, CRIATURAS, ITENS, PERICIAS, RECEITAS, RECURSOS, nivelDoXp, type Pericia } from './conteudo.ts';
import { QUADROS, descreverPedido, esforco, exigenciaDaMissao, fonteDoPedido, grauDe, premioDaMissao, type Contrato } from './contratos.ts';
import { LUGARES } from './mapa.ts';
import { HISTORIAS, type Etapa } from './missoes.ts';
import type { Jogador, Mundo } from './mundo.ts';
import type { Passo } from './plano.ts';

export type Estado = 'pronto' | 'aceito' | 'disponivel' | 'bloqueado';
export interface EtapaVista { n: number; tipo: Etapa['tipo']; alvo: string; quantidade: number; feito: number; situacao: 'concluida' | 'atual' | 'pendente' }
export interface Objetivo {
  id: string; tipo: 'contrato' | 'missao'; contrato: number | null; quadro: string; lugar: string; nome: string; estado: Estado;
  etapa: number | null; etapas: EtapaVista[]; requisitos: { requisito: string; exige: number; atual: number; atende: boolean }[];
  motivo: string | null; premio: { ouro: number; xp: Record<string, number>; itens: Record<string, number> }; proximo_passo: string;
}
export interface Compartilhado { alvo: string; abates: number; sem_juntar: number; conta_para: { id: string; faltam: number }[] }
export interface Rota { passos: Passo[]; compartilhados: Compartilhado[]; minutos: number; avisos: string[]; paradas: { id: string; motivo: string }[]; cortada: boolean }
export interface Recomendacao { id: string; tipo: 'contrato' | 'missao'; contrato: number | null; quadro: string; porque: string; como: string }
export interface Planejamento { vagas: number; objetivos: Objetivo[]; rota: Rota; aceitar: Recomendacao[]; rota_se_aceitar: Rota | null }

const MAX_PASSOS = 30;
const lugarDe = (id: string) => LUGARES.find(l => l.id === id)!;
const daMissao = (q: string) => `missao:${q}`, doContrato = (c: Contrato) => `contrato:${c.id}`;

export function listarObjetivos(m: Mundo, p: Jogador): Objetivo[] {
  const k = m.contratos, l: Objetivo[] = [], vagas = CONTRATOS_ACEITOS - p.d.contratos.filter(c => c.aceito).length;
  const requisito = (per: Pericia, exige: number) => ({ requisito: per as string, exige, atual: m.nivel(p, per), atende: m.nivel(p, per) >= exige });
  for (const id of QUADROS) {
    const q = k.quadro(p, id), s = HISTORIAS[id].missoes[q.missao]; if (!s) continue;
    const trava = k.trava(p, id), pronta = k.missaoPronta(p, id), grau = CONFIANCA[Math.min(q.missao, CONFIANCA.length - 1)], n = q.etapa?.n ?? null, viva = k.etapa(p, id), e = k.encarregado(id);
    const premio = premioDaMissao(s), estado: Estado = pronta ? 'pronto' : q.etapa ? 'aceito' : trava ? 'bloqueado' : 'disponivel';
    l.push({
      id: daMissao(id), tipo: 'missao', contrato: null, quadro: id, lugar: lugarDe(id).nome, nome: s.nome, estado, etapa: n === null ? null : Math.min(n + 1, s.etapas.length),
      etapas: s.etapas.map((x, i) => ({ n: i + 1, tipo: x.tipo, alvo: x.alvo, quantidade: x.quantidade, feito: n === null || i > n ? 0 : i < n ? x.quantidade : viva?.feito ?? 0, situacao: n !== null && i < n ? 'concluida' as const : i === n ? 'atual' as const : 'pendente' as const })),
      requisitos: [...Object.entries(exigenciaDaMissao(s)).map(([per, x]) => requisito(per as Pericia, x)), ...(grau.pontos ? [{ requisito: 'confianca', exige: grau.pontos, atual: q.confianca, atende: grauDe(q.confianca) >= Math.min(q.missao, CONFIANCA.length - 1) }] : [])],
      motivo: trava || null, premio: { ouro: premio.ouro, xp: premio.xp as Record<string, number>, itens: s.itens },
      proximo_passo: pronta ? `entregar_contratos${id === 'vila' ? '' : ` com alvo ${id}`}` : viva ? descreverPedido({ ...viva, quantidade: viva.quantidade - viva.feito }) : trava ? trava : `falar com ${e.nome}: ir a x ${e.x}, y ${e.y} e usar contratos(operacao "aceitar_missao", quadro "${id}")`,
    });
  }
  for (const c of p.d.contratos) {
    const feito = c.aceito ? k.feito(p, c) : 0, pronto = k.pronto(p, c), f = fonteDoPedido(c);
    l.push({
      id: doContrato(c), tipo: 'contrato', contrato: c.id, quadro: c.quadro, lugar: lugarDe(c.quadro).nome, nome: descreverPedido(c), estado: pronto ? 'pronto' : c.aceito ? 'aceito' : 'disponivel', etapa: c.aceito ? 1 : null,
      etapas: [{ n: 1, tipo: c.tipo, alvo: c.alvo, quantidade: c.quantidade, feito, situacao: pronto ? 'concluida' : c.aceito ? 'atual' : 'pendente' }],
      requisitos: [requisito(f.pericia, f.pericia === 'combate' ? Math.max(1, f.nivel - 2) : f.nivel)], motivo: !c.aceito && vagas < 1 ? `Limite de ${CONTRATOS_ACEITOS} contratos aceitos: entregue um ou desista antes.` : null,
      premio: { ouro: c.ouro, xp: { [c.pericia]: c.xp }, itens: {} },
      proximo_passo: pronto ? `entregar_contratos${c.quadro === 'vila' ? '' : ` com alvo ${c.quadro}`}` : c.aceito ? descreverPedido({ ...c, quantidade: c.quantidade - feito }) : vagas < 1 ? 'esperar uma vaga' : `contratos(operacao "aceitar", contrato ${c.id})`,
    });
  }
  return l;
}

/** Um pedido como fila de etapas. `faltam` em entregar é o total: o que já se tem sai do estoque comum, para dois pedidos não contarem com o mesmo item. */
interface Fila { id: string; quadro: string; missao: boolean; etapas: { tipo: Etapa['tipo']; alvo: string; faltam: number }[]; parou?: boolean }
const fila = (o: Objetivo): Fila => ({ id: o.id, quadro: o.quadro, missao: o.tipo === 'missao', etapas: o.etapas.filter(e => e.situacao !== 'concluida' || (o.tipo === 'contrato' && e.tipo === 'entregar')).map(e => ({ tipo: e.tipo, alvo: e.alvo, faltam: e.tipo === 'entregar' ? e.quantidade : e.quantidade - e.feito })).filter(e => e.faltam > 0) });

export function montarRota(m: Mundo, p: Jogador, objetivos: Objetivo[]): Rota {
  const r: Rota = { passos: [], compartilhados: [], minutos: 0, avisos: [], paradas: [], cortada: false }, filas = objetivos.map(fila);
  const estoque: Record<string, number> = { ...p.d.cofre }, xp = { ...p.d.xp }; for (const [k, n] of Object.entries(p.d.mochila)) estoque[k] = (estoque[k] ?? 0) + n;
  let aqui: { x: number; y: number } = p, segundos = 0; const longe = (q: { x: number; y: number }) => Math.max(Math.abs(q.x - aqui.x), Math.abs(q.y - aqui.y));
  const perto = <V extends { x: number; y: number }>(l: V[]) => l.reduce((a, b) => (longe(b) < longe(a) ? b : a));
  const por = (s: Passo) => { const u = r.passos.at(-1); if (u && u.acao === s.acao && u.alvo === s.alvo && u.item === s.item && u.quantidade && s.quantidade) u.quantidade += s.quantidade; else r.passos.push(s); };
  const parar = (f: Fila, motivo: string) => { f.parou = true; r.paradas.push({ id: f.id, motivo }); };
  const atual = (f: Fila) => (f.parou ? undefined : f.etapas[0]);

  const cacar = (alvo: string, abates: number) => {
    por({ acao: 'cacar', alvo, quantidade: abates }); segundos += abates * esforco({ tipo: 'cacar', alvo }); aqui = perto(m.pontos('cacar', alvo));
    if (CRIATURAS[alvo].nivel > nivelDoXp(xp.combate) + 3) r.avisos.push(`${CRIATURAS[alvo].nome} é nível ${CRIATURAS[alvo].nivel}, bem acima do seu combate.`);
    const juntos = filas.filter(f => atual(f)?.tipo === 'cacar' && atual(f)!.alvo === alvo);
    if (juntos.length > 1) r.compartilhados.push({ alvo, abates, sem_juntar: juntos.reduce((s, f) => s + f.etapas[0].faltam, 0), conta_para: juntos.map(f => ({ id: f.id, faltam: f.etapas[0].faltam })) });
    for (const f of juntos) if ((f.etapas[0].faltam -= abates) <= 0) f.etapas.shift();
  };
  /** Consegue n unidades: do estoque, colhendo, fabricando ou caçando quem larga. Devolve o que impede, ou ''. */
  const obter = (item: string, n: number): string => {
    const usa = Math.min(n, estoque[item] ?? 0); if (usa) estoque[item] -= usa; n -= usa; if (n <= 0) return '';
    const alvo = Object.keys(RECURSOS).find(k => RECURSOS[k].item === item), c = RECEITAS[item];
    if (alvo) {
      const f = RECURSOS[alvo]; if (nivelDoXp(xp[f.pericia]) < f.nivel) return `${f.nome} exige ${PERICIAS[f.pericia]} ${f.nivel}.`;
      por({ acao: 'coletar', alvo, quantidade: n }); xp[f.pericia] += f.xp * n; segundos += n * esforco({ tipo: 'entregar', alvo: item }); aqui = perto(m.pontos('coletar', alvo)); return '';
    }
    if (c) {
      for (const [i, q] of Object.entries(c.ingredientes)) { const nao = obter(i, q * n); if (nao) return nao; }
      if (nivelDoXp(xp.oficio) < c.nivel) return `${ITENS[item].nome} exige Ofício ${c.nivel}.`;
      por({ acao: 'fabricar', item, quantidade: n }); xp.oficio += c.xp * n; segundos += (n * c.tempo) / 1000; aqui = m.mapa.nascimento; return '';
    }
    const [bicho, b] = Object.entries(CRIATURAS).find(([, q]) => !q.chefe && q.saque.some(s => s.item === item)) ?? []; if (!bicho || !b) return `Não há como conseguir ${ITENS[item].nome}.`;
    const s = b.saque.find(q => q.item === item)!; r.avisos.push(`${ITENS[item].nome} vem de saque: a quantidade de abates é uma média com 20% de folga e pode faltar.`);
    cacar(bicho, Math.ceil((n / ((s.chance * (s.min + s.max)) / 2)) * 1.2)); return '';
  };
  const entregar = (quadro: string) => { por({ acao: 'entregar_contratos', ...(quadro === 'vila' ? {} : { alvo: quadro }) }); aqui = lugarDe(quadro); for (const f of filas) if (f.quadro === quadro && !f.parou && !f.etapas.length) f.parou = true; };

  for (let guarda = 0; guarda < 100; guarda++) {
    const vivas = filas.filter(atual); if (!vivas.length) break;
    // Primeiro tudo que não é caça: assim, quando a caçada começar, já conta para mais pedidos.
    const outras = vivas.filter(f => atual(f)!.tipo !== 'cacar');
    if (outras.length) {
      const chegar: Fila[] = [];
      for (const f of outras) {
        const e = atual(f); if (!e || e.tipo === 'cacar') continue; // uma caça por saque pode ter avançado a fila
        if (e.tipo === 'visitar') { por({ acao: 'ir', alvo: e.alvo }); aqui = lugarDe(e.alvo); f.etapas.shift(); continue; }
        if (e.tipo === 'fabricar') {
          const guardado = estoque[e.alvo] ?? 0; estoque[e.alvo] = 0; const nao = obter(e.alvo, e.faltam); estoque[e.alvo] = guardado + (nao ? 0 : e.faltam); // só vale o que se fabricar agora
          if (nao) parar(f, nao); else f.etapas.shift(); continue;
        }
        const nao = obter(e.alvo, e.faltam); if (nao) { parar(f, nao); continue; }
        if (f.missao) chegar.push(f); else f.etapas.shift();
      }
      while (chegar.length) { // a entrega destrava a próxima etapa, então não espera o fim
        const quadro = perto(chegar.map(f => ({ ...lugarDe(f.quadro), quadro: f.quadro }))).quadro;
        for (const f of chegar.filter(q => q.quadro === quadro)) { f.etapas.shift(); chegar.splice(chegar.indexOf(f), 1); }
        entregar(quadro);
      }
      continue;
    }
    for (const f of vivas) if (CRIATURAS[atual(f)!.alvo].chefe) parar(f, `${CRIATURAS[atual(f)!.alvo].nome} é chefe: vá em grupo.`);
    const caca = filas.filter(atual); if (!caca.length) continue;
    const alvos = [...new Set(caca.map(f => atual(f)!.alvo))], quantos = (a: string) => caca.filter(f => atual(f)!.alvo === a).length;
    const depois = (a: string) => caca.some(f => atual(f)!.alvo !== a && f.etapas.slice(1).some(e => e.tipo === 'cacar' && e.alvo === a)); // alguém ainda vai pedir este bicho: melhor esperar
    const alvo = alvos.sort((a, b) => Number(depois(a)) - Number(depois(b)) || quantos(b) - quantos(a) || Math.min(...m.pontos('cacar', a).map(longe)) - Math.min(...m.pontos('cacar', b).map(longe)))[0];
    cacar(alvo, Math.max(...caca.filter(f => atual(f)!.alvo === alvo).map(f => atual(f)!.faltam)));
  }
  for (;;) { const l = filas.filter(f => !f.parou && !f.etapas.length); if (!l.length) break; entregar(perto(l.map(f => ({ ...lugarDe(f.quadro), quadro: f.quadro }))).quadro); }
  r.minutos = Math.ceil(segundos / 60); r.avisos = [...new Set(r.avisos)];
  if (r.passos.length > MAX_PASSOS) { r.passos.length = MAX_PASSOS; r.cortada = true; r.avisos.push(`A rota passa de ${MAX_PASSOS} passos: estes são os primeiros. Planeje de novo quando terminarem.`); }
  return r;
}

/** Minutos de caça poupados por juntar pedidos da mesma criatura. */
const poupados = (r: Rota) => r.compartilhados.reduce((s, c) => s + ((c.sem_juntar - c.abates) * esforco({ tipo: 'cacar', alvo: c.alvo })) / 60, 0);

export function planejar(m: Mundo, p: Jogador): Planejamento {
  const objetivos = listarObjetivos(m, p), ativos = objetivos.filter(o => o.estado === 'pronto' || o.estado === 'aceito'), rota = montarRota(m, p, ativos);
  const vagas = Math.max(0, CONTRATOS_ACEITOS - p.d.contratos.filter(c => c.aceito).length); let livres = vagas, escolhidos: Objetivo[] = [], melhor = poupados(rota);
  const cacas = (o: Objetivo) => o.etapas.filter(e => e.tipo === 'cacar' && e.situacao !== 'concluida' && !CRIATURAS[e.alvo].chefe).map(e => e.alvo);
  const opcoes = objetivos.filter(o => o.estado === 'disponivel');
  // Escolhe por criatura: junta todos os pedidos dela que cabem e fica com a que mais poupa; repete enquanto valer a pena.
  for (let volta = 0; volta < CONTRATOS_ACEITOS + 1; volta++) {
    let achou: { l: Objetivo[]; vale: number } | null = null;
    for (const alvo of new Set(opcoes.flatMap(cacas))) {
      const novos = opcoes.filter(o => !escolhidos.includes(o) && cacas(o).includes(alvo)), cs = novos.filter(o => o.tipo === 'contrato').sort((a, b) => b.etapas[0].quantidade - a.etapas[0].quantidade).slice(0, livres), l = [...novos.filter(o => o.tipo === 'missao'), ...cs]; if (!l.length) continue;
      const vale = poupados(montarRota(m, p, [...ativos, ...escolhidos, ...l])); if (vale > (achou?.vale ?? melhor) + 0.5) achou = { l, vale };
    }
    if (!achou) break;
    escolhidos = [...escolhidos, ...achou.l]; melhor = achou.vale; livres -= achou.l.filter(o => o.tipo === 'contrato').length;
  }
  const junto = escolhidos.length ? montarRota(m, p, [...ativos, ...escolhidos]) : null;
  const aceitar = escolhidos.filter(o => junto!.compartilhados.some(c => c.conta_para.some(x => x.id === o.id))).map((o): Recomendacao => {
    const c = junto!.compartilhados.find(q => q.conta_para.some(x => x.id === o.id))!;
    return { id: o.id, tipo: o.tipo, contrato: o.contrato, quadro: o.quadro, como: o.proximo_passo, porque: `A mesma caçada de ${c.abates}× ${CRIATURAS[c.alvo].nome} conta para ${c.conta_para.length} pedidos; separados, seriam ${c.sem_juntar}.` };
  });
  const uteis = aceitar.map(a => a.id);
  return { vagas, objetivos, rota, aceitar, rota_se_aceitar: aceitar.length ? montarRota(m, p, [...ativos, ...escolhidos.filter(o => uteis.includes(o.id))]) : null };
}

const passoCurto = (s: Passo) => JSON.stringify(s);
/** O planejamento em texto, com ids prontos para uso. */
export function resumirPlanejamento(j: Planejamento): string {
  const visto = (o: Objetivo) => `  - ${o.id} [${o.estado}] ${o.tipo === 'missao' ? `"${o.nome}", ` : ''}${o.lugar}: ${o.etapas.map(e => `${e.situacao === 'concluida' ? '✓ ' : e.situacao === 'atual' ? '→ ' : ''}${e.tipo} ${e.alvo} ${e.feito}/${e.quantidade}`).join(' · ')}. Próximo: ${o.proximo_passo}${o.estado === 'bloqueado' ? '' : '.'}`;
  const rota = (r: Rota) => [
    ...(r.compartilhados.length ? r.compartilhados.map(c => `  Aproveita: ${c.abates}× ${c.alvo} conta para ${c.conta_para.map(x => `${x.id} (faltam ${x.faltam})`).join(', ')}; separados, ${c.sem_juntar}.`) : []),
    `  passos: [${r.passos.map(passoCurto).join(', ')}]`, `  Cerca de ${r.minutos} min de trabalho pela tabela, sem viagem nem descanso.`, ...r.avisos.map(a => `  Atenção: ${a}`), ...r.paradas.map(a => `  ${a.id} fica de fora: ${a.motivo}`),
  ];
  const por = (e: Estado) => j.objetivos.filter(o => o.estado === e);
  return [
    `Contratos aceitos: ${CONTRATOS_ACEITOS - j.vagas} de ${CONTRATOS_ACEITOS}. Missões não ocupam vaga.`,
    ...(['pronto', 'aceito', 'disponivel', 'bloqueado'] as const).flatMap(e => (por(e).length ? [`${{ pronto: 'Prontos para entregar', aceito: 'Em andamento', disponivel: 'Disponíveis', bloqueado: 'Bloqueados' }[e]}:`, ...por(e).map(visto)] : [])),
    ...(j.rota.passos.length ? ['Rota para o que já está aceito (envie em executar_plano, se quiser):', ...rota(j.rota)] : ['Nada aceito para montar uma rota.']),
    ...(j.aceitar.length ? ['Vale aceitar antes (sugestão, nada foi aceito):', ...j.aceitar.map(a => `  - ${a.id}: ${a.porque} Como: ${a.como}.`), 'Rota depois de aceitar tudo isso:', ...rota(j.rota_se_aceitar!)] : []),
  ].join('\n');
}
