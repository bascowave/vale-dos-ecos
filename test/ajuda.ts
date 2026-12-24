import { Banco } from '../src/banco.ts';
import { Mundo, TICK, type Jogador } from '../src/mundo.ts';
import type { FaseConquistas } from '../src/feitos.ts';
import { criarSorteio } from '../src/mapa.ts';
import { esquemaPlano, type Plano } from '../src/plano.ts';

export function novoMundo(semente = 7, opcoes: { eventos?: boolean; conquistas?: FaseConquistas | null; arquivo?: string; banco?: Banco; agora?: number } = {}) {
  const banco = opcoes.banco ?? new Banco(opcoes.arquivo ?? ':memory:');
  const mundo = new Mundo(banco, { agora: opcoes.agora ?? 1_800_000_000_000, sorte: criarSorteio(semente), eventos: opcoes.eventos, conquistas: opcoes.conquistas });
  const jogador = (nome: string) => mundo.entrar(banco.criarConta(nome, 'senha-de-teste')!)!;
  /** Avança o relógio do jogo até a condição valer ou o tempo acabar. Devolve os segundos passados. */
  const avancar = (segundos: number, ate?: () => boolean) => {
    const ini = mundo.agora, fim = ini + segundos * 1000;
    while (mundo.agora < fim) { mundo.tick(mundo.agora + TICK); mundo.efeitos = []; if (ate?.()) break; }
    if (mundo.falhas) throw new Error(`${mundo.falhas} passo(s) terminaram em erro; veja o registro acima.`); // em jogo o tick segue; no teste, não passa batido
    return (mundo.agora - ini) / 1000;
  };
  return { banco, mundo, jogador, avancar };
}
export const plano = (passos: unknown[], extra: object = {}): Plano => esquemaPlano.parse({ passos, ...extra });
export const ultimo = (p: Jogador, tipo: string) => p.eventos.findLast(e => e.tipo.startsWith(tipo))?.texto;
