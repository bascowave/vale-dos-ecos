// Moradores: personagens do próprio servidor que mantêm o vale vivo e o mercado abastecido.
// Usam a mesma linguagem de planos e o mesmo mercado dos jogadores, só com o ouro que ganham: são também o exemplo mais simples de "agente".
import { randomBytes } from 'node:crypto';
import { aparenciaDe } from './aparencia.ts';
import type { Banco } from './banco.ts';
import { contar, type Jogador, type Mundo } from './mundo.ts';
import { ITENS, RECEITAS, RECURSOS, type Estacao, type Pericia } from './conteudo.ts';
import { FALAS_MORADORES } from './falas.ts';
import type { Passo } from './plano.ts';

const NOMES = ['Tobias', 'Marina', 'Zeca', 'Jurema', 'Anselmo', 'Dalva', 'Raimundo', 'Lindalva', 'Osvaldo', 'Rosalina'];
const MULHERES = new Set(['Marina', 'Jurema', 'Dalva', 'Lindalva', 'Rosalina']);
const OFICIOS: Pericia[] = ['corte', 'mineracao', 'pesca', 'coleta'];
const COLETORES = 4;      // os primeiros só coletam; do quinto em diante, também fabricam
const LOTE = 10;          // quantas peças um fabricante faz por vez
const PARTE_DO_OURO = 0.4; // quanto do próprio ouro arrisca numa encomenda
const PACIENCIA = 3_600_000; // oferta parada por este tempo cede um pouco no preço
const ESTOQUE = 500;      // o que passa disso num item é doado à vila: morador não acumula sem fim

const PERTO = 7;          // casas até onde um comentário faz sentido
const SILENCIO = 20_000;  // entre um comentário e outro, de quem quer que seja

export class Moradores {
  private readonly mundo: Mundo;
  private readonly banco: Banco;
  private readonly ids: Set<number>;
  private readonly aposentados = new Set<number>(); // já foram moradores: continuam fora dos rankings, mas não andam mais pelo vale
  private readonly oficinas = new Map<number, Estacao[]>();
  private readonly sorte: () => number;
  private readonly proxima = new Map<number, { n: number; em: number }>(); // próxima fala de cada um
  private calados = 0;
  constructor(mundo: Mundo, banco: Banco, quantos: number, sorte: () => number = Math.random) {
    this.mundo = mundo; this.banco = banco; this.ids = mundo.moradores; this.sorte = sorte;
    const conhecidos = banco.ler<Record<string, number>>('moradores') ?? {};
    NOMES.slice(0, quantos).forEach((nome, n) => {
      // Se um jogador já usa o nome, o morador simplesmente não aparece.
      const id = conhecidos[nome] ?? banco.criarConta(nome, randomBytes(24).toString('hex')); if (!id) return;
      conhecidos[nome] = id; this.ids.add(id);
      if (n >= COLETORES) this.oficinas.set(id, n % 2 ? ['fogueira', 'bancada'] : ['forja']);
    });
    banco.gravar('moradores', conhecidos);
    for (const [nome, id] of Object.entries(conhecidos)) { this.ids.add(id); if (!NOMES.includes(nome)) { this.aposentados.add(id); mundo.retirar(id); } }
  }

  /** Chamar de tempos em tempos: quem está sem plano escolhe o próximo afazer. */
  pensar() {
    this.conversar();
    for (const id of this.ids) {
      if (this.aposentados.has(id)) continue;
      const p = this.mundo.entrar(id);
      if (!p) continue;
      const visual = aparenciaDe(id, MULHERES.has(p.d.nome) ? 1 : 0);
      if (String(p.d.aparencia) !== String(visual)) this.mundo.personalizar(p, { aparencia: visual });
      if (p.d.plano || p.renasceEm) continue;
      if (this.mundo.mapa.naVila(p.x, p.y)) { this.doar(p); this.ceder(p); this.vender(p); }
      this.mundo.iniciarPlano(p, { passos: this.fabricar(p) ?? this.escolher(p), repetir: 1 }, 'humano');
    }
  }

  /** Quem tem gente por perto comenta alguma coisa. Um de cada vez, e cada um passa por todas as falas antes de repetir. */
  private conversar() {
    const m = this.mundo, t = m.agora; if (t < this.calados) return;
    const gente = [...m.jogadores.values()].filter(q => q.conexoes && !this.ids.has(q.d.id));
    const prontos = [...m.jogadores.values()].filter(p => this.ids.has(p.d.id) && FALAS_MORADORES[p.d.nome] && !p.renasceEm && t >= (this.proxima.get(p.d.id)?.em ?? 0) && t - p.combateEm > 5000
      && gente.some(q => Math.max(Math.abs(q.x - p.x), Math.abs(q.y - p.y)) <= PERTO));
    if (!prontos.length) return;
    const p = prontos[(this.sorte() * prontos.length) | 0], falas = FALAS_MORADORES[p.d.nome], n = this.proxima.get(p.d.id)?.n ?? (this.sorte() * falas.length) | 0;
    m.comentar(p, falas[n % falas.length]);
    this.proxima.set(p.d.id, { n: n + 1, em: t + this.entre(60_000, 120_000) }); this.calados = t + SILENCIO;
  }

  private entre(a: number, b: number) { return a + this.sorte() * (b - a); }
  private tem(p: Jogador, item: string) { return (p.d.mochila[item] ?? 0) + (p.d.cofre[item] ?? 0); }
  private fim(quadro?: string): Passo[] { return [{ acao: 'entregar_contratos', ...(quadro ? { alvo: quadro } : {}) }, { acao: 'consertar' }, { acao: 'depositar' }, { acao: 'esperar', segundos: Math.round(this.entre(5, 25)) }]; }

  private escolher(p: Jogador): Passo[] {
    const m = this.mundo, fim = this.fim();
    const custo = m.precoAlforje(p); if (custo !== null && p.d.ouro > custo * 1.5) return [{ acao: 'ampliar_mochila' }, ...fim];
    // Quem fabrica não colhe o próprio material: depende dos coletores e dos jogadores.
    const oficio = this.oficinas.has(p.d.id) ? (this.oficinas.get(p.d.id)!.includes('forja') ? 'corte' : 'coleta') : OFICIOS[p.d.id % OFICIOS.length];
    if (this.sorte() < 0.25) {
      const nv = m.nivel(p, 'combate'), alvo = nv < 4 ? 'rato' : nv < 9 ? 'gosma' : 'lobo';
      return [...this.lanche(p), { acao: 'cacar', alvo, quantidade: 6 }, ...fim];
    }
    // Um pedido qualquer, da vila ou dos vilarejos: é o que põe gente nas estradas.
    const servico = m.contratos, pronto = p.d.contratos.find(c => servico.pronto(p, c)); if (pronto) return this.fim(pronto.quadro === 'vila' ? undefined : pronto.quadro);
    const pedidos = p.d.contratos.filter(c => c.tipo === 'entregar' && Object.values(RECURSOS).some(r => r.item === c.alvo)), aceitos = pedidos.filter(c => c.aceito), menores = pedidos.filter(c => c.tamanho === 0);
    const contrato = aceitos[0] ?? menores[(this.sorte() * menores.length) | 0]; if (contrato && !contrato.aceito) servico.aceitar(p, contrato.id);
    const doContrato = contrato && Object.keys(RECURSOS).find(r => RECURSOS[r].item === contrato.alvo);
    const possiveis = Object.keys(RECURSOS).filter(r => RECURSOS[r].pericia === oficio && RECURSOS[r].nivel <= m.nivel(p, oficio));
    const alvo = doContrato && this.sorte() < 0.5 ? doContrato : possiveis.at(-1)!;
    return [{ acao: 'coletar', alvo, quantidade: Math.round(this.entre(12, 27)) }, ...fim];
  }

  /** Comida para a caça: peixe assado, que vem de quem cozinha, ou pão da mercadora enquanto a encomenda não chega. */
  private lanche(p: Jogador): Passo[] {
    if (this.tem(p, 'lambari_assado') < 4 && !this.fabrica(p, 'lambari_assado')) this.pedir(p, 'lambari_assado', 8);
    if ((p.d.cofre.lambari_assado ?? 0) >= 3) return [{ acao: 'retirar', item: 'lambari_assado', quantidade: 3 }];
    return p.d.ouro > 30 ? [{ acao: 'comprar', item: 'pao', quantidade: 3 }] : [];
  }

  // ----- quem fabrica -----
  private receitas(p: Jogador) {
    const e = this.oficinas.get(p.d.id) ?? [], nv = this.mundo.nivel(p, 'oficio');
    return Object.entries(RECEITAS).filter(([, r]) => e.includes(r.estacao) && r.nivel <= nv);
  }
  /** Fabrica o que o estoque permite; sem material, encomenda e vai trabalhar em outra coisa enquanto não chega. */
  private fabricar(p: Jogador): Passo[] | null {
    const minhas = this.receitas(p).reverse(); if (!minhas.length) return null; // das mais difíceis para as mais simples
    for (const [k, r] of minhas) {
      const peca = !!ITENS[k].slot, da = Math.min(...Object.entries(r.ingredientes).map(([i, n]) => Math.floor(this.tem(p, i) / n)));
      if (this.tem(p, k) + this.mundo.mercado.aberto(p, 'venda', k) >= (peca ? 1 : 3 * LOTE)) continue; // já tem o bastante para vender
      if (da < (peca ? 1 : LOTE / 2) || (r.ouro ?? 0) > p.d.ouro * PARTE_DO_OURO) continue;
      return [{ acao: 'fabricar', item: k, quantidade: peca ? 1 : Math.min(da, LOTE) }, ...this.fim()];
    }
    // Encalhou: um lote vai para a mercadora, e só com o preço cheio, para não estragar a venda dos jogadores.
    const parado = minhas.find(([k]) => !ITENS[k].slot && this.tem(p, k) >= LOTE && this.tem(p, k) + this.mundo.mercado.aberto(p, 'venda', k) >= 3 * LOTE && this.mundo.precoDeVenda(k) >= ITENS[k].preco * 0.95);
    if (parado) return [{ acao: 'retirar', item: parado[0], quantidade: LOTE }, { acao: 'vender', item: parado[0] }, ...this.fim()];
    if (this.mundo.mapa.naVila(p.x, p.y)) {
      const [k, r] = minhas[(this.sorte() * minhas.length) | 0], lotes = ITENS[k].slot ? 1 : LOTE;
      for (const [i, n] of Object.entries(r.ingredientes)) if (this.tem(p, i) < n * lotes) this.pedir(p, i, n * lotes - this.tem(p, i));
    }
    return null;
  }

  /** Encomenda um item, se ainda não encomendou, arriscando só parte do ouro. */
  private pedir(p: Jogador, item: string, n: number) {
    const m = this.mundo.mercado; if (!this.mundo.mapa.naVila(p.x, p.y) || m.aberto(p, 'compra', item) || contar(p.d.cofre) > 1500) return;
    const preco = Math.max(2, Math.round(ITENS[item].preco * this.entre(1.15, 1.5))), q = Math.min(n, Math.floor((p.d.ouro * PARTE_DO_OURO) / preco));
    if (q > 0) m.encomendar(p, item, q, preco);
  }

  private doar(p: Jogador) { for (const k of Object.keys(p.d.cofre)) if (p.d.cofre[k] > ESTOQUE) { this.mundo.tirarDe(p.d.cofre, k, p.d.cofre[k] - ESTOQUE); p.sujo = true; } }

  /** Oferta parada há muito tempo muda de preço, até um limite: é assim que quem vende e quem procura se encontram. */
  private ceder(p: Jogador) {
    const m = this.mundo.mercado, cheio = (i: string) => ITENS[i].preco;
    for (const o of this.banco.ofertasDe(p.d.id)) {
      if (this.mundo.agora - o.criado < PACIENCIA) continue;
      const preco = o.lado === 'venda' ? Math.max(Math.ceil(cheio(o.item) * 1.1), Math.min(o.preco - 1, Math.floor(o.preco * 0.93))) : Math.min(Math.floor(cheio(o.item) * 1.6), Math.max(o.preco + 1, Math.ceil(o.preco * 1.07)));
      if (o.lado === 'venda' ? preco >= o.preco : preco <= o.preco) continue; // já chegou ao limite
      if (m.cancelar(p, o.id).ok) { if (o.lado === 'venda') m.anunciar(p, o.item, o.quantidade, preco); else m.encomendar(p, o.item, Math.min(o.quantidade, Math.max(1, Math.floor(p.d.ouro / preco))), preco); }
    }
  }
  private oferecido(item: string) { return this.banco.ofertas(item).reduce((s, o) => s + (o.lado === 'venda' ? o.quantidade : 0), 0); }

  /** Anuncia o que fabricou e as sobras da coleta, um item por vez, sem empilhar anúncios iguais. */
  private vender(p: Jogador) {
    if (this.banco.ofertasDe(p.d.id).filter(o => o.lado === 'venda').length >= 3) return;
    const uso = new Set(this.receitas(p).flatMap(([, r]) => Object.keys(r.ingredientes)));
    const k = Object.keys(p.d.cofre).find(i => this.mundo.mercado.aberto(p, 'venda', i) === 0 && (!uso.has(i) || this.fabrica(p, i)) && this.oferecido(i) < 40 && (ITENS[i].slot ? RECEITAS[i] : p.d.cofre[i] >= (this.fabrica(p, i) ? 5 : 40)))
      ?? Object.keys(p.d.mochila).find(i => this.fabrica(p, i) && this.mundo.mercado.aberto(p, 'venda', i) === 0);
    if (!k) return;
    const feito = this.fabrica(p, k), preco = Math.max(2, Math.round(ITENS[k].preco * (feito ? this.entre(1.35, 1.65) : this.entre(1.1, 1.7))));
    this.mundo.mercado.anunciar(p, k, Math.min(this.tem(p, k), ITENS[k].slot ? 1 : feito ? LOTE : 20), preco);
  }
  private fabrica(p: Jogador, item: string) { return this.receitas(p).some(([k]) => k === item); }
}
