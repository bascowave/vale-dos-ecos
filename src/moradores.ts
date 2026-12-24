// Moradores: personagens do próprio servidor que mantêm o vale vivo e o mercado abastecido.
// Usam a mesma linguagem de planos dos jogadores: são também o exemplo mais simples de "agente".
import { randomBytes } from 'node:crypto';
import type { Banco } from './banco.ts';
import type { Jogador, Mundo } from './mundo.ts';
import { ITENS, RECURSOS, type Pericia } from './conteudo.ts';
import type { Passo } from './plano.ts';

const NOMES = ['Tobias', 'Marina', 'Zeca', 'Jurema', 'Anselmo', 'Dalva', 'Benedito', 'Lindalva', 'Osvaldo', 'Rosalina'];
const OFICIOS: Pericia[] = ['corte', 'mineracao', 'pesca', 'coleta'];

export class Moradores {
  private readonly mundo: Mundo;
  private readonly banco: Banco;
  private readonly ids: Set<number>;
  constructor(mundo: Mundo, banco: Banco, quantos: number) {
    this.mundo = mundo; this.banco = banco; this.ids = mundo.moradores;
    const conhecidos = banco.ler<Record<string, number>>('moradores') ?? {};
    for (const nome of NOMES.slice(0, quantos)) {
      // Se um jogador já usa o nome, o morador simplesmente não aparece.
      const id = conhecidos[nome] ?? banco.criarConta(nome, randomBytes(24).toString('hex'));
      if (id) { conhecidos[nome] = id; this.ids.add(id); }
    }
    banco.gravar('moradores', conhecidos);
    for (const id of Object.values(conhecidos)) this.ids.add(id);
  }

  /** Chamar de tempos em tempos: quem está sem plano escolhe o próximo afazer. */
  pensar() {
    for (const id of this.ids) {
      const p = this.mundo.entrar(id);
      if (p && !p.d.plano && !p.renasceEm) { this.anunciarSobras(p); this.mundo.iniciarPlano(p, { passos: this.escolher(p), repetir: 1 }, 'humano'); }
    }
  }

  private escolher(p: Jogador): Passo[] {
    const m = this.mundo, fim: Passo[] = [{ acao: 'entregar_contratos' }, { acao: 'consertar' }, { acao: 'depositar' }, { acao: 'esperar', segundos: 5 + ((Math.random() * 20) | 0) }];
    const custo = m.precoAlforje(p); if (custo !== null && p.d.ouro > custo * 1.5) return [{ acao: 'ampliar_mochila' }, ...fim];
    const oficio = OFICIOS[p.d.id % OFICIOS.length];
    if (Math.random() < 0.25) {
      const nv = m.nivel(p, 'combate'), alvo = nv < 4 ? 'rato' : nv < 9 ? 'gosma' : 'lobo';
      return [...(p.d.ouro > 30 ? [{ acao: 'comprar', item: 'pao', quantidade: 3 } as Passo] : []), { acao: 'cacar', alvo, quantidade: 6 }, ...fim];
    }
    const contrato = p.d.contratos.find(c => c.tipo === 'entregar' && this.mundo.contratoAberto(c));
    const doContrato = contrato && Object.keys(RECURSOS).find(r => RECURSOS[r].item === contrato.alvo);
    const possiveis = Object.keys(RECURSOS).filter(r => RECURSOS[r].pericia === oficio && RECURSOS[r].nivel <= m.nivel(p, oficio));
    const alvo = doContrato && Math.random() < 0.5 ? doContrato : possiveis.at(-1)!;
    return [{ acao: 'coletar', alvo, quantidade: 12 + ((Math.random() * 16) | 0) }, ...fim];
  }

  private anunciarSobras(p: Jogador) {
    if (!this.mundo.mapa.naVila(p.x, p.y) || this.banco.ofertasDe(p.d.id) >= 2) return;
    const sobra = Object.keys(p.d.cofre).find(k => p.d.cofre[k] >= 40);
    if (sobra) this.mundo.anunciar(p, sobra, 20, Math.max(2, Math.round(ITENS[sobra].preco * (1.3 + Math.random() * 0.5))));
  }
}
