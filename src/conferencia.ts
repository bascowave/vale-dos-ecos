// Confere um plano passo a passo, na ordem em que será executado, com o que os passos anteriores garantem ou podem trazer.
// Cada conta tem piso (garantido) e teto (possível). Só é impossível o que nem o teto alcança; o que depende de sorte ou de outros vira aviso.
// Vale para a primeira volta, sem ajuda de fora: se o humano intervier no meio, o que era impossível pode deixar de ser.
import { CRIATURAS, ESPACOS_COFRE, ESPACOS_POR_ALFORJE, ITENS, PERICIAS, PERICIA_DO_SLOT, RECEITAS, RECURSOS, nivelDoXp, type Pericia, type Slot } from './conteudo.ts';
import type { Instintos, Plano } from './plano.ts';

/** `impossivel` recusa o plano; `interrompe` é certo que para ali depois de fazer uma parte; `condicional` depende de sorte, ouro ou outros jogadores; `risco` é perigo. */
export type TipoAviso = 'impossivel' | 'interrompe' | 'condicional' | 'risco';
export interface Conferido { passo: number; tipo: TipoAviso; texto: string; menor?: boolean }

export interface Partida {
  xp: Record<Pericia, number>; mochila: Record<string, number>; cofre: Record<string, number>; chao: Record<string, number>;
  equipado: Partial<Record<Slot, string>>; ouro: number; capacidade: number; instintos: Instintos;
  temTrabalho: boolean;      // há contrato aceito ou missão em andamento: a entrega pode dar experiência e itens
  encomendas: Set<string>;   // itens que o mercado ainda pode entregar no cofre
  vendasAbertas: boolean;    // anúncios que ainda podem virar ouro
  emPerigo: boolean;         // começa fora de zona segura
}
type Faixa = { min: number; max: number };
export const guardavel = (id: string) => ITENS[id].tipo === 'recurso' || ITENS[id].tipo === 'material';
const VIAGEM = new Set(['coletar', 'cacar', 'ir', 'seguir', 'entregar_contratos', 'evento']);
const DE_CRIATURA = new Set(Object.values(CRIATURAS).flatMap(c => c.saque.map(s => s.item)));

export function conferirSequencia(plano: Plano, d: Partida): Conferido[] {
  const r: Conferido[] = [], xp = Object.fromEntries((Object.keys(PERICIAS) as Pericia[]).map(k => [k, { min: d.xp[k], max: d.xp[k] }])) as Record<Pericia, Faixa>;
  const total: Record<string, Faixa> = {}, bolsa: Record<string, Faixa> = {}; // bolsa: só o que não se guarda sozinho (comida, peças), porque aí o lugar importa
  const de = (m: Record<string, Faixa>, k: string) => (m[k] ??= { min: 0, max: 0 });
  for (const [k, n] of Object.entries(d.mochila)) { de(total, k).min += n; total[k].max += n; if (!guardavel(k)) bolsa[k] = { min: n, max: n }; }
  for (const [k, n] of Object.entries(d.cofre)) { de(total, k).min += n; total[k].max += n; }
  for (const k of d.encomendas) de(total, k).max = Infinity;
  const vestido = { ...d.equipado }; let ouroMax = d.vendasAbertas ? Infinity : d.ouro, cap = d.capacidade, entraram = Object.values(d.mochila).reduce((a, b) => a + b, 0), perigo = false;
  const somar = (k: string, min: number, max: number) => { const t = de(total, k); t.min += min; t.max += max; if (!guardavel(k)) { const b = de(bolsa, k); b.min += min; b.max += max; } };
  const tirar = (k: string, n: number, certo = true) => { for (const m of guardavel(k) ? [total] : [total, bolsa]) { const f = de(m, k); f.min = Math.max(0, f.min - n); if (certo) f.max = Math.max(0, f.max - n); } };
  const presos = () => Object.values(bolsa).reduce((s, f) => s + f.min, 0);
  const max = (m: Record<string, Faixa>, k: string) => (perigo && DE_CRIATURA.has(k) ? Infinity : m[k]?.max ?? 0);

  plano.passos.forEach((p, n) => {
    const anota = (tipo: TipoAviso, texto: string) => { r.push({ passo: n + 1, tipo, texto: `Passo ${n + 1} (${p.acao}): ${texto}` }); };
    /** Compara o nível que o passo pede com o garantido e o possível até ali. */
    const exigir = (per: Pericia, nivel: number, oQue: string) => {
      const agora = nivelDoXp(d.xp[per]), certo = nivelDoXp(xp[per].min), talvez = nivelDoXp(xp[per].max === Infinity ? 1e12 : xp[per].max);
      if (certo >= nivel) return;
      if (talvez >= nivel) anota('condicional', `${oQue} exige ${per} nível ${nivel}; o seu é ${agora} e os passos anteriores garantem ${certo}. Só funciona se a caça ou as entregas no caminho renderem o resto.`);
      else anota('impossivel', `${oQue} exige ${per} nível ${nivel}; o seu é ${agora}${certo > agora ? ` e os passos anteriores só levam a ${certo}` : ''}.`);
    };
    const q = p.quantidade ?? 1, k = p.item ?? '', nome = ITENS[k]?.nome ?? '';
    const pagar = (custo: number, oQue: string) => { if (ouroMax < custo) anota('condicional', `${oQue} custa ${custo} de ouro e, sem ganhar mais no caminho, você terá no máximo ${ouroMax}.`); ouroMax = Math.max(0, ouroMax - custo); };
    switch (p.acao) {
      case 'coletar': {
        const f = RECURSOS[p.alvo!]; exigir(f.pericia, f.nivel, f.nome);
        entraram += q; const enche = entraram > cap;
        if (enche && d.instintos.mochila_cheia === 'parar') anota('condicional', `a mochila leva ${cap} e o instinto está em "parar": o plano pode parar antes de juntar ${q}.`);
        else if (presos() >= cap) anota('condicional', 'a mochila está cheia de comida e equipamento; libere espaço antes.');
        somar(f.item, q, q); xp[f.pericia].min += q * f.xp; xp[f.pericia].max += q * f.xp;
        if (enche && d.instintos.mochila_cheia === 'vender') for (const i in total) if (guardavel(i)) total[i].min = 0; // esvaziou vendendo tudo
        const guardado = Object.entries(total).reduce((s, [i, t]) => s + (guardavel(i) ? t.min : 0), 0);
        if (guardado > ESPACOS_COFRE + cap) anota('condicional', `o cofre guarda ${ESPACOS_COFRE} unidades e já não caberá tudo.`);
        break;
      }
      case 'cacar': entraram += q; xp.combate.max = Infinity; ouroMax = Infinity; break;
      case 'fabricar': {
        const c = RECEITAS[k]; exigir('oficio', c.nivel, nome);
        if (c.ouro) pagar(c.ouro * q, `a taxa da oficina por ${q}× ${nome}`);
        const faz = (lado: 'min' | 'max') => Math.min(...Object.entries(c.ingredientes).map(([i, n]) => Math.floor((lado === 'max' ? max(total, i) : total[i]?.min ?? 0) / n)));
        const falta = (lado: 'min' | 'max') => Object.entries(c.ingredientes).filter(([i, n]) => (lado === 'max' ? max(total, i) : total[i]?.min ?? 0) < n * q).map(([i, n]) => `${ITENS[i].nome} ${lado === 'max' ? total[i]?.max ?? 0 : total[i]?.min ?? 0}/${n * q}`).join(', ');
        if (faz('max') < 1) anota('impossivel', `não haverá material para ${nome} (${falta('max')}). Colete, retire ou encomende antes.`);
        else if (faz('max') < q) anota('interrompe', `o material só dá para ${faz('max')} de ${q}× ${nome} (${falta('max')}); o plano para aí.`);
        else if (faz('min') < q) anota('condicional', `${nome} depende de material não garantido (${falta('min')}): saque, compra ou o que não for vendido antes.`);
        if (Object.values(c.ingredientes).reduce((a, b) => a + b, 0) > cap - presos()) anota('condicional', `a mochila precisa de espaço para os materiais de ${nome}.`);
        for (const [i, n] of Object.entries(c.ingredientes)) tirar(i, n * q);
        somar(k, q, q); xp.oficio.min += q * c.xp; xp.oficio.max += q * c.xp; break;
      }
      case 'equipar': {
        const s = ITENS[k].slot; if (!s) { anota('impossivel', `${nome} não é equipamento.`); break; }
        if (vestido[s] === k) break;
        exigir(PERICIA_DO_SLOT[s], ITENS[k].nivel ?? 1, nome);
        if (max(bolsa, k) < 1) anota('impossivel', max(total, k) >= 1 ? `${nome} estará no cofre; ponha retirar antes.` : `você não terá ${nome}. Fabrique, compre ou retire antes.`);
        else if ((bolsa[k]?.min ?? 0) < 1) anota('condicional', `não é certo que ${nome} esteja na mochila.`);
        tirar(k, 1); if (vestido[s]) somar(vestido[s]!, 1, 1); vestido[s] = k; break;
      }
      case 'comer':
        if (!ITENS[k].cura) { anota('impossivel', `${nome} não se come.`); break; }
        if (max(bolsa, k) < 1) anota('impossivel', max(total, k) >= 1 ? `${nome} estará no cofre; ponha retirar antes.` : `você não terá ${nome}.`);
        else if ((bolsa[k]?.min ?? 0) < 1) anota('condicional', `${nome} pode acabar antes: o personagem come sozinho quando se fere.`);
        tirar(k, 1); break;
      case 'comprar': pagar(ITENS[k].loja! * q, `${q}× ${nome}`); somar(k, 1, q); if (total[k].max - 1 >= q && entraram + q <= cap) { total[k].min += q - 1; if (bolsa[k]) bolsa[k].min += q - 1; } entraram += q; break;
      case 'vender': case 'anunciar':
        if (p.acao === 'vender' && !k) { for (const i in total) if (guardavel(i)) total[i].min = 0; }
        else if (p.quantidade) tirar(k, q, false); else { de(total, k).min = guardavel(k) ? 0 : Math.max(0, de(total, k).min - (bolsa[k]?.max ?? 0)); if (bolsa[k]) bolsa[k] = { min: 0, max: 0 }; }
        ouroMax = Infinity; break;
      case 'depositar': if (k && !guardavel(k)) { const b = de(bolsa, k), s = p.quantidade ?? Infinity; b.min = Math.max(0, b.min - s); b.max = s === Infinity ? 0 : Math.max(0, b.max - s); } entraram = Math.min(entraram, presos()); break;
      case 'retirar': {
        const noCofre = guardavel(k) ? max(total, k) : (total[k]?.max ?? 0) - (bolsa[k]?.min ?? 0);
        if (noCofre < 1) { anota('impossivel', `não haverá ${nome} no cofre.`); break; }
        if (!guardavel(k)) { const b = de(bolsa, k), certo = Math.max(0, (total[k]?.min ?? 0) - b.max); b.min += Math.min(q, certo); b.max += q; }
        entraram += q; break;
      }
      case 'largar':
        if ((guardavel(k) ? max(total, k) : max(bolsa, k)) < 1) { anota('impossivel', `você não terá ${nome} na mochila.`); break; }
        tirar(k, p.quantidade ?? Infinity, false); break;
      case 'pegar': for (const [i, n] of Object.entries(d.chao)) somar(i, 0, n); break;
      case 'encomendar': pagar(p.preco!, `uma unidade de ${nome}`); de(total, k).max = Infinity; break;
      case 'ampliar_mochila': cap += ESPACOS_POR_ALFORJE; break;
      case 'entregar_contratos':
        if (d.temTrabalho) { ouroMax = Infinity; for (const x of Object.values(xp)) x.max = Infinity; for (const i of Object.keys(ITENS)) de(total, i).max = Infinity; for (const i in total) if (guardavel(i)) total[i].min = 0; }
        break;
    }
    if (VIAGEM.has(p.acao) || d.emPerigo) { // no caminho se luta: revidar dá experiência e saque, e a comida pode ir embora
      perigo = true; xp.combate.max = Infinity; ouroMax = Infinity;
      for (const [i, f] of Object.entries(bolsa)) if (ITENS[i].cura) f.min = 0;
      for (const [i, f] of Object.entries(total)) if (ITENS[i].cura) f.min = Math.min(f.min, d.cofre[i] ?? 0);
    }
  });
  return r;
}
