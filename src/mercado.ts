// Mercado entre personagens: anúncios de venda e encomendas se cruzam sozinhos, pelo preço de quem chegou primeiro.
// O item anunciado e o ouro da encomenda ficam retidos aqui até o negócio, o cancelamento ou o vencimento.
import { ESPACOS_COFRE, ITENS, JANELA_COMPRA, MAX_ANUNCIOS, PRAZO_ANUNCIO, TAXA_MERCADO, limiteDeCompra } from './conteudo.ts';
import type { Banco, Lado, Oferta } from './banco.ts';
import { contar, type Jogador, type Mundo, type Resultado } from './mundo.ts';

/** O que aconteceu ao anunciar ou encomendar: quanto já fechou na hora e o que ficou aberto. */
export interface Fechado { id: number | null; aberto: number; feito: number; ouro: number; texto: string }
export interface ResumoItem { venda: number | null; compra: number | null; ultimo: number | null; media: number | null; volume: number }

const falha = (erro: string): { ok: false; erro: string } => ({ ok: false, erro });
const LONGE = 'Só dá para negociar estando na vila (passo {"acao":"ir","alvo":"vila"}).';
const inteiro = (n: number, max: number) => Number.isInteger(n) && n >= 1 && n <= max;

export class Mercado {
  private readonly mundo: Mundo;
  private readonly banco: Banco;
  private guardado: { em: number; r: Record<string, ResumoItem> } | null = null;
  private vencerEm = 0;

  constructor(mundo: Mundo, banco: Banco) { this.mundo = mundo; this.banco = banco; }

  /** Quanto o personagem já tem aberto deste item, de um dos lados. */
  aberto(p: Jogador, lado: Lado, item: string) { return this.banco.ofertasDe(p.d.id).reduce((s, o) => s + (o.lado === lado && o.item === item ? o.quantidade : 0), 0); }

  /** Quanto ainda pode comprar deste item agora: o limite conta o que comprou há pouco e o que já encomendou. */
  podeComprar(p: Jogador, item: string) {
    return Math.max(0, limiteDeCompra(item) - this.banco.compradoDesde(p.d.id, item, this.mundo.agora - JANELA_COMPRA) - this.aberto(p, 'compra', item));
  }
  espacoNoCofre(p: Jogador) { return ESPACOS_COFRE - contar(p.d.cofre) - this.banco.ofertasDe(p.d.id).reduce((s, o) => s + (o.lado === 'compra' ? o.quantidade : 0), 0); }

  private conferir(p: Jogador, item: string, quantidade: number, preco: number): string | null {
    if (!this.mundo.mapa.naVila(p.x, p.y)) return LONGE;
    if (!Object.hasOwn(ITENS, item)) return `Item "${item}" não existe.`;
    return inteiro(quantidade, 2000) && inteiro(preco, 1_000_000) ? null : 'Quantidade e preço precisam ser inteiros positivos.';
  }
  private barrarCompra(p: Jogador, item: string, n: number): string | null {
    const pode = this.podeComprar(p, item);
    if (n > pode) return `O limite é de ${limiteDeCompra(item)}× ${ITENS[item].nome} a cada 4 horas, contando as encomendas abertas; agora você pode comprar ${pode}.`;
    return n > this.espacoNoCofre(p) ? 'Seu cofre está cheio.' : null;
  }

  /** Põe à venda. Vende na hora para as encomendas que pagam o preço pedido ou mais. */
  anunciar(p: Jogador, item: string, quantidade: number, preco: number): Resultado<Fechado> {
    const e = this.conferir(p, item, quantidade, preco); if (e) return falha(e);
    const tem = this.posse(p, item);
    if (tem < quantidade) return falha(`Você tem ${tem}× ${ITENS[item].nome}, não ${quantidade}.`);
    return this.cruzar(p, 'venda', item, quantidade, preco);
  }

  /** Pede para comprar. Compra na hora o que estiver à venda por esse preço ou menos e retém o ouro do resto. */
  encomendar(p: Jogador, item: string, quantidade: number, preco: number): Resultado<Fechado> {
    const e = this.conferir(p, item, quantidade, preco) ?? this.barrarCompra(p, item, quantidade); if (e) return falha(e);
    if (p.d.ouro < quantidade * preco) return falha(`A encomenda retém ${quantidade * preco} de ouro e você tem ${p.d.ouro}.`);
    return this.cruzar(p, 'compra', item, quantidade, preco);
  }

  private cruzar(p: Jogador, lado: Lado, item: string, quantidade: number, preco: number): Resultado<Fechado> {
    const outros = this.banco.contrapartes(lado, item, preco, p.d.id), nome = ITENS[item].nome;
    if (outros.reduce((s, o) => s + o.quantidade, 0) < quantidade && this.banco.ofertasDe(p.d.id).length >= MAX_ANUNCIOS) return falha(`Limite de ${MAX_ANUNCIOS} anúncios e encomendas abertos por personagem.`);
    const f: Fechado = { id: null, aberto: quantidade, feito: 0, ouro: 0, texto: '' };
    this.atomico([p.d.id, ...outros.map(o => o.dono)], () => {
      for (const o of outros) {
        const n = Math.min(f.aberto, o.quantidade); if (!n) break;
        f.ouro += this.negociar(p, o, n); f.feito += n; f.aberto -= n;
      }
      if (!f.aberto) return;
      if (lado === 'venda') this.entregarDe(p, item, f.aberto); else this.mundo.lancar(p.d.id, { ouro: -f.aberto * preco });
      f.id = this.banco.criarOferta(lado, p.d.id, item, f.aberto, preco, this.mundo.agora, this.mundo.agora + PRAZO_ANUNCIO);
      this.banco.salvar(p.d);
    });
    this.guardado = null;
    f.texto = [
      f.feito && (lado === 'venda' ? `Vendeu ${f.feito}× ${nome} na hora: +${f.ouro} de ouro.` : `Comprou ${f.feito}× ${nome} na hora por ${f.ouro} de ouro; está no cofre.`),
      f.aberto && (lado === 'venda' ? `Anunciou ${f.aberto}× ${nome} a ${preco} cada.` : `Encomendou ${f.aberto}× ${nome} a ${preco} cada; ${f.aberto * preco} de ouro ficam retidos.`),
    ].filter(Boolean).join(' ');
    return { ok: true, valor: f };
  }

  /** Fecha negócio direto com um anúncio (compra) ou com uma encomenda (vende). */
  fechar(p: Jogador, id: number, quantidade: number): Resultado<string> {
    if (!this.mundo.mapa.naVila(p.x, p.y)) return falha(LONGE);
    const o = this.banco.oferta(id); if (!o || o.vence <= this.mundo.agora) return falha('Essa oferta não existe mais.');
    if (!inteiro(quantidade, 2000)) return falha('Quantidade inválida.');
    if (o.dono === p.d.id) return falha('A oferta é sua; use cancelar.');
    const n = Math.min(quantidade, o.quantidade), nome = ITENS[o.item].nome;
    if (o.lado === 'compra') { const tem = this.posse(p, o.item); if (tem < n) return falha(`Você tem ${tem}× ${nome}, não ${n}.`); }
    else {
      const e = this.barrarCompra(p, o.item, n); if (e) return falha(e);
      if (p.d.ouro < n * o.preco) return falha(`Custa ${n * o.preco} de ouro e você tem ${p.d.ouro}.`);
    }
    const ouro = this.atomico([p.d.id, o.dono], () => this.negociar(p, o, n)); this.guardado = null;
    return { ok: true, valor: o.lado === 'compra' ? `Vendeu ${n}× ${nome}: +${ouro} de ouro.` : `Comprou ${n}× ${nome} por ${ouro} de ouro; está no seu cofre.` };
  }

  cancelar(p: Jogador, id: number): Resultado<string> {
    const o = this.banco.oferta(id);
    if (!o || o.dono !== p.d.id) return falha('Essa oferta não é sua ou não existe mais.');
    this.atomico([o.dono], () => this.devolver(o)); this.guardado = null;
    return { ok: true, valor: o.lado === 'venda' ? 'Anúncio cancelado; os itens voltaram para o cofre.' : `Encomenda cancelada; ${o.quantidade * o.preco} de ouro voltaram para você.` };
  }

  /** Chamado a cada tick; de tempos em tempos devolve o que venceu. */
  tick() {
    if (this.mundo.agora < this.vencerEm) return; this.vencerEm = this.mundo.agora + 30_000;
    const vencidas = this.banco.vencidas(this.mundo.agora);
    for (const o of vencidas) {
      const oQue = `${o.quantidade}× ${ITENS[o.item].nome}`;
      this.atomico([o.dono], () => this.devolver(o, o.lado === 'venda' ? `Seu anúncio de ${oQue} venceu; os itens voltaram para o cofre.` : `Sua encomenda de ${oQue} venceu; ${o.quantidade * o.preco} de ouro voltaram para você.`));
    }
    if (vencidas.length) this.guardado = null;
    this.banco.esquecerNegocios(this.mundo.agora - PRAZO_ANUNCIO);
  }

  /** Por item: melhor preço de cada lado agora e o que foi negociado em 7 dias. Só entram itens com movimento. */
  resumo(): Record<string, ResumoItem> {
    const agora = this.mundo.agora; if (this.guardado && agora - this.guardado.em < 60_000) return this.guardado.r;
    const r: Record<string, ResumoItem> = {}, de = (k: string) => (r[k] ??= { venda: null, compra: null, ultimo: null, media: null, volume: 0 });
    for (const x of this.banco.melhoresPrecos()) de(x.item)[x.lado] = x.preco;
    for (const x of this.banco.historico(agora - PRAZO_ANUNCIO)) Object.assign(de(x.item), { ultimo: x.ultimo, media: Math.round(x.media * 10) / 10, volume: x.volume });
    this.guardado = { em: agora, r }; return r;
  }

  // --- por dentro ----------------------------------------------------------
  /** Se a gravação falhar, o que mudou na memória de quem está no vale também volta: banco e jogo não podem discordar. */
  private atomico<R>(contas: number[], f: () => R): R {
    const antes = [...new Set(contas)].flatMap(id => { const p = this.mundo.jogadores.get(id); if (!p) return [];
      const { ouro, mochila, cofre, ausencia, historia } = p.d; return [{ p, d: structuredClone({ ouro, mochila, cofre, ausencia, historia }), balanco: structuredClone(p.balanco) }]; });
    try { return this.banco.transacao(f); } catch (e) { for (const { p, d, balanco } of antes) { Object.assign(p.d, d); p.balanco = balanco; p.sujo = true; } throw e; }
  }
  private posse(p: Jogador, item: string) { return (p.d.mochila[item] ?? 0) + (p.d.cofre[item] ?? 0); }
  /** Tira da mochila primeiro e do cofre depois. */
  private entregarDe(p: Jogador, item: string, n: number) {
    const m = Math.min(n, p.d.mochila[item] ?? 0);
    if (m) this.mundo.tirarDe(p.d.mochila, item, m);
    if (n > m) this.mundo.tirarDe(p.d.cofre, item, n - m);
    p.sujo = true;
  }
  private devolver(o: Oferta, aviso?: string) {
    this.banco.baixarOferta(o.id, o.quantidade);
    this.mundo.lancar(o.dono, o.lado === 'venda' ? { item: o.item, n: o.quantidade, devolucao: true, aviso } : { ouro: o.quantidade * o.preco, aviso });
  }
  /** Um negócio de n unidades entre p e a oferta o. Devolve o ouro que p pagou ou recebeu. Só dentro de uma transação. */
  private negociar(p: Jogador, o: Oferta, n: number): number {
    const total = n * o.preco, recebe = total - Math.ceil(total * TAXA_MERCADO), oQue = `${n}× ${ITENS[o.item].nome}`, vendi = o.lado === 'compra';
    this.banco.baixarOferta(o.id, n);
    this.banco.registrarNegocio(o.item, n, o.preco, vendi ? o.dono : p.d.id, this.mundo.agora);
    if (vendi) {
      this.entregarDe(p, o.item, n); this.mundo.lancar(p.d.id, { ouro: recebe });
      this.mundo.lancar(o.dono, { item: o.item, n, aviso: `Encomenda atendida por ${p.d.nome}: ${oQue} a ${o.preco} cada, no seu cofre.` });
      return recebe;
    }
    this.mundo.lancar(p.d.id, { ouro: -total, item: o.item, n });
    this.mundo.lancar(o.dono, { ouro: recebe, aviso: `${p.d.nome} comprou ${oQue}: +${recebe} de ouro (taxa já descontada).` });
    return total;
  }
}
