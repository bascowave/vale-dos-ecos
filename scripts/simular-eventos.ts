// Balanceamento dos eventos: joga de verdade, com o motor do jogo, banco em memória e personagens fictícios.
// Uso: node scripts/simular-eventos.ts lobo_alfa 1x9,2x9,3x9,5x9 6     (evento, times "quantos x nível", sementes)
import { Banco } from '../src/banco.ts';
import { xpDoNivel } from '../src/conteudo.ts';
import { criarSorteio } from '../src/mapa.ts';
import { Mundo } from '../src/mundo.ts';
import { MODELOS, type ModeloId } from '../src/ocorrencias.ts';
import type { ResultadoEvento } from '../src/eventos.ts';

const [modelo = 'lobo_alfa', times = '1x9,2x9,3x9,5x9,1x12,3x12', sementes = '6'] = process.argv.slice(2), m = MODELOS[modelo as ModeloId];
if (!m) throw new Error(`Eventos: ${Object.keys(MODELOS).join(', ')}`);
const kit = (n: number) => (n >= 21 ? ['espada_lua', 'cota_lua'] : n >= 13 ? ['espada_ferro', 'cota_ferro'] : n >= 11 ? ['espada_ferro', 'manto_seda'] : n >= 7 ? ['espada_cobre', 'manto_seda'] : n >= 3 ? ['espada_cobre', 'gibao_couro'] : ['espada_treino', '']);

for (const time of times.split(',')) {
  const [q, nivel] = time.split('x').map(Number); let vitorias = 0, segundos = 0, mortes = 0, comida = 0; const partes: number[] = [], elegiveis: number[] = [], fins: string[] = [], pontos: number[] = [];
  for (let s = 1; s <= Number(sementes); s++) {
    const banco = new Banco(':memory:'), mundo = new Mundo(banco, { agora: 1_800_000_000_000, sorte: criarSorteio(s * 7919), eventos: true }); let t = mundo.agora;
    for (let i = 0; i < q; i++) {
      const p = mundo.entrar(banco.criarConta(`Teste${i}`, 'senha-de-teste')!)!;
      p.conexoes = 1; for (const k in p.d.xp) p.d.xp[k as 'combate'] = xpDoNivel(nivel); p.d.vida = mundo.vidaMaxima(p);
      const [arma, armadura] = kit(nivel); p.d.equipado = { arma, ...(armadura ? { armadura } : {}) }; p.d.mochila = { lambari_assado: 25 };
      const r = mundo.iniciarPlano(p, { passos: [{ acao: 'evento', alvo: modelo, segundos: 43_200 }], repetir: 1 }, i % 2 ? 'agente' : 'humano'); if (!r.ok) throw new Error(r.erro);
    }
    const res: ResultadoEvento[] = []; let abriu = 0, quedas = 0, ultima = ''; mundo.eventos!.aoTerminar.add((_, r) => { res.push(r); });
    while (!res.length && t < 1_800_000_000_000 + 9 * 3_600_000) {
      const o = mundo.eventos!.atual(m.id), perto = o && o.estado !== 'agendada'; t += 50; // longe da hora, só o tick de 1 em 1 s
      if (!perto) t += 950;
      mundo.tick(t); if (o?.estado === 'ativa' && !abriu) abriu = t; ultima = o ? `${o.fase + 1}:${o.pontos.map(x => x.vida).join('/')}` : '';
      for (const p of mundo.jogadores.values()) if (p.d.plano) p.d.plano.mortes = 0;
      mundo.efeitos = [];
    }
    for (const r of res) { partes.push(r.parte); elegiveis.push(+r.elegivel); quedas += r.mortes; pontos.push(r.pontos); }
    for (const p of mundo.jogadores.values()) comida += 25 - (p.d.mochila.lambari_assado ?? 0);
    if (res[0]?.estado === 'concluida') vitorias++; segundos += (t - abriu) / 1000; mortes += quedas; fins.push(`${res[0]?.estado === 'concluida' ? 'V' : 'D'}${ultima}`); banco.fechar();
  }
  const n = Number(sementes), med = (l: number[]) => l.reduce((a, b) => a + b, 0) / (l.length || 1);
  console.log(`${modelo} ${time}: ${vitorias}/${n} vitórias, ${Math.round(segundos / n)} s, ${(mortes / n / q).toFixed(2)} quedas e ${(comida / n / q).toFixed(1)} comidas por pessoa, parte ${Math.min(...partes).toFixed(2)}–${Math.max(...partes).toFixed(2)}, elegíveis ${Math.round(med(elegiveis) * 100)}%, ${med(pontos).toFixed(1)} pontos | ${fins.join(' ')}`);
}
