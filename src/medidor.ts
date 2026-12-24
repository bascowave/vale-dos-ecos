// Explica os ticks lentos: separa o que é do jogo (gravação, envio, simulação, limpeza de memória) do que é da máquina.
import { PerformanceObserver } from 'node:perf_hooks';
import { readFileSync } from 'node:fs';
import { availableParallelism, loadavg } from 'node:os';

/** Contadores do Linux, acumulados desde sempre. Fora dele (ou sem acesso), ficam de fora. */
export interface Maquina { total: number; roubado: number; barrado: number }
const ler = (arq: string) => { try { return readFileSync(arq, 'utf8'); } catch { return ''; } };
/** `stat` é o /proc/stat; `cgroup`, o cpu.stat do contêiner. */
export function interpretar(stat: string, cgroup: string): Maquina | null {
  const n = /^cpu\s+(.+)$/m.exec(stat)?.[1].trim().split(/\s+/).map(Number); if (!n || n.length < 8) return null;
  return { total: n.slice(0, 8).reduce((a, b) => a + b, 0), roubado: n[7], barrado: Number(/^throttled_usec (\d+)$/m.exec(cgroup)?.[1] ?? 0) / 1000 };
}
const maquina = () => interpretar(ler('/proc/stat'), ler('/sys/fs/cgroup/cpu.stat'));

export type Causa = 'congelada' | 'fila' | 'limite';
/** De onde veio uma pausa: o contêiner bateu no limite de CPU, outro processo estava na vez, ou o relógio andou sem ninguém na frente (máquina virtual congelada). Tudo em ms. */
export function causaDaPausa(pausa: number, fila: number, barrado: number): Causa { return barrado >= pausa / 2 ? 'limite' : fila >= pausa / 2 ? 'fila' : 'congelada'; }

/** Tempo que a thread principal passou pronta para rodar, mas esperando a CPU, em ms. Vem do Linux; fora dele, null. */
const filaDaCpu = () => { const m = /^(\d+) (\d+)/.exec(ler('/proc/self/schedstat')); return m && +m[1] ? +m[2] / 1e6 : null; };
const barrado = () => Number(/^throttled_usec (\d+)$/m.exec(ler('/sys/fs/cgroup/cpu.stat'))?.[1] ?? 0) / 1000;

const SONDA_CADA = 500, SONDA_DURA = 5, PAUSA = 10, SONDA_ATE = 15 * 60_000; // ms; ocupa cerca de 1% de um núcleo, só nos primeiros 15 min
/** Fica olhando o relógio, sem fazer mais nada: se ele salta, a culpa não é do jogo. Diz quem parou o processo. */
export class Sonda {
  private olhou = 0; private amostras = 0;
  private readonly pausas: Record<Causa, number[]> = { congelada: [], fila: [], limite: [] };
  constructor(avisar: (t: string) => void) {
    if (filaDaCpu() === null) return;
    const fim = performance.now() + SONDA_ATE;
    const olhar = setInterval(() => this.olhar(), SONDA_CADA).unref();
    const contar = setInterval(() => { avisar(this.resumo()); if (performance.now() >= fim) { clearInterval(olhar); clearInterval(contar); } }, 60_000).unref();
  }
  olhar() {
    const fila = filaDaCpu() ?? 0, limite = barrado(), inicio = performance.now(); let antes = inicio, agora = inicio; this.amostras++;
    while (agora - inicio < SONDA_DURA) {
      agora = performance.now();
      if (agora - antes >= PAUSA) { this.pausas[causaDaPausa(agora - antes, (filaDaCpu() ?? 0) - fila, barrado() - limite)].push(agora - antes); break; }
      antes = agora;
    }
    this.olhou += agora - inicio;
  }
  /** Acumulado desde o início: as pausas são raras numa amostra curta, e só a soma diz algo. */
  resumo() {
    const parte = (nome: string, l: number[]) => `${nome} ${l.length}${l.length ? ` (média ${(l.reduce((a, b) => a + b, 0) / l.length).toFixed(0)} ms, maior ${Math.max(...l).toFixed(0)})` : ''}`;
    return `Sonda de pausas: ${this.amostras} amostras, ${(this.olhou / 1000).toFixed(1)} s observados; ${parte('máquina congelada', this.pausas.congelada)}, ${parte('fila da CPU', this.pausas.fila)}, ${parte('limite do contêiner', this.pausas.limite)}`;
  }
}

export class Medidor {
  private antes = maquina();
  private limpezas: { de: number; ate: number }[] = [];
  private lentos = 0;
  private avisoEm = -Infinity;
  private readonly limite: number;
  private readonly avisar: (t: string) => void;
  constructor(limite: number, avisar: (t: string) => void = t => console.warn(t)) {
    this.limite = limite; this.avisar = avisar; new Sonda(avisar);
    new PerformanceObserver(l => {
      for (const e of l.getEntries()) this.limpezas.push({ de: e.startTime, ate: e.startTime + e.duration });
      this.limpezas = this.limpezas.slice(-50);
    }).observe({ entryTypes: ['gc'] });
  }
  /** Os instantes vêm de performance.now(); `gravacao` e `cpu`, em ms. */
  tick(t: { inicio: number; simulado: number; fim: number; gravacao: number; cpu: number }) {
    const ms = t.fim - t.inicio; if (ms <= this.limite) return;
    this.lentos++;
    if (t.fim - this.avisoEm < 10_000) return;
    this.avisoEm = t.fim; const lentos = this.lentos; this.lentos = 0;
    // As limpezas de memória só são avisadas depois que o tick termina: espera um pouco antes de escrever.
    setTimeout(() => {
      const f = (n: number) => Math.max(0, n).toFixed(0), envio = t.fim - t.simulado;
      const memoria = this.limpezas.reduce((s, g) => s + Math.max(0, Math.min(g.ate, t.fim) - Math.max(g.de, t.inicio)), 0);
      const m = maquina(), a = this.antes; this.antes = m;
      const fora = m && a ? `; máquina desde o último aviso: ${(100 * (m.roubado - a.roubado) / Math.max(1, m.total - a.total)).toFixed(1)}% roubado, ${f(m.barrado - a.barrado)} ms barrado pelo limite, carga ${loadavg()[0].toFixed(1)} em ${availableParallelism()} núcleo(s)` : '';
      this.avisar(`Tick lento: ${f(ms)} ms (gravação ${f(t.gravacao)}, envio ${f(envio)}, simulação ${f(ms - envio - t.gravacao)}; CPU ${f(t.cpu)}, memória ${f(memoria)}); ${lentos} desde o último aviso${fora}`);
    }, 100).unref();
  }
}
