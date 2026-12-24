// Fundação dos eventos: chefe que sobrevive ao reinício, transação do mundo, criatura de evento fora das listas e medida de ouro.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { novoMundo, plano } from './ajuda.ts';
import { CRIATURAS, xpDoNivel } from '../src/conteudo.ts';
import type { Jogador, Mundo } from '../src/mundo.ts';

const comArquivo = (f: (arq: string) => void) => { const d = mkdtempSync(join(tmpdir(), 'vale-')); try { f(join(d, 'vale.db')); } finally { rmSync(d, { recursive: true, force: true }); } };
const por = (m: Mundo, p: Jogador, x: number, y: number) => { p.x = p.d.x = x; p.y = p.d.y = y; (m as any).reposicionar(p); };
const forte = (m: Mundo, p: Jogador, n = 40) => { p.d.xp.combate = xpDoNivel(n); p.d.vida = m.vidaMaxima(p); };

test('chefe abatido continua abatido depois de reiniciar, e volta na hora certa', () => comArquivo(arq => {
  const a = novoMundo(7, { arquivo: arq }), p = a.jogador('Ana'), c = a.mundo.criaturas.find(x => x.tipo === 'guardiao')!; forte(a.mundo, p); por(a.mundo, p, c.x + 1, c.y);
  c.vida = 1; a.mundo.mirar(p, c.id); a.avancar(5, () => !!c.renasceEm); assert.ok(c.renasceEm, 'caiu'); const volta = c.renasceEm, ouro = p.d.ouro, morreu = a.mundo.agora;
  a.banco.fechar(); // queda do processo: sem salvarTudo depois do abate
  const b = novoMundo(8, { arquivo: arq, agora: morreu + 5000 }), g = b.mundo.criaturas.find(x => x.tipo === 'guardiao')!;
  assert.equal(g.renasceEm, volta); assert.equal(g.vida, 0); assert.equal(b.mundo.criaturas.find(x => x.tipo === 'soberano')!.vida, CRIATURAS.soberano.vida);
  assert.equal(b.mundo.entrar(p.d.id)!.d.ouro, ouro, 'o saque foi gravado junto'); assert.equal(b.mundo.entrar(p.d.id)!.d.historia!.abates.guardiao, 1);
  b.mundo.tick(volta - 50); assert.ok(g.renasceEm); b.mundo.tick(volta + 50); assert.equal(g.renasceEm, 0); assert.equal(g.vida, CRIATURAS.guardiao.vida); b.banco.fechar();
  const d = novoMundo(9, { arquivo: arq, agora: volta + 60_000 }); assert.equal(d.mundo.criaturas.find(x => x.tipo === 'guardiao')!.vida, CRIATURAS.guardiao.vida, 'venceu com o servidor desligado'); d.banco.fechar();
}));

test('luta com chefe continua depois de reiniciar; sem ninguém, ele se recupera', () => comArquivo(arq => {
  const a = novoMundo(7, { arquivo: arq }), p = a.jogador('Ana'), c = a.mundo.criaturas.find(x => x.tipo === 'soberano')!;
  c.vida = 9000; c.danos.set(p.d.id, 12_000); c.lutaDesde = a.mundo.agora - 90_000; c.invocou = 2; a.mundo.salvarTudo(); a.banco.fechar();
  const b = novoMundo(8, { arquivo: arq, agora: 1_800_000_010_000 }), s = b.mundo.criaturas.find(x => x.tipo === 'soberano')!;
  assert.equal(s.vida, 9000); assert.equal(s.danos.get(p.d.id), 12_000); assert.equal(s.invocou, 2); assert.equal(b.mundo.agora - s.lutaDesde, 90_000, 'a fúria não recomeça do zero');
  b.avancar(55); assert.equal(s.vida, 9000); b.avancar(30); assert.equal(s.vida, CRIATURAS.soberano.vida); assert.equal(s.danos.size, 0); b.banco.fechar();
}));

test('operação que falha não deixa rastro: experiência, itens, ouro, avisos e medida voltam', () => {
  const { banco, mundo, jogador } = novoMundo(), p = jogador('Ana'), antes = structuredClone(p.d), n = p.eventos.length;
  assert.throws(() => mundo.atomico([p.d.id], () => { mundo.ganharXp(p, 'combate', 50_000); mundo.ganharOuro(p, 99, 'teste'); mundo.guardar(p, 'couro', 5); p.d.fragmentos = 3; mundo.evento(p, 'x', 'não pode sair'); throw new Error('disco'); }), /disco/);
  assert.deepEqual(JSON.parse(JSON.stringify(p.d)), JSON.parse(JSON.stringify(antes))); assert.equal(p.eventos.length, n);
  mundo.salvarTudo(); assert.equal(banco.economia(1_799_992_800_000).length, 0);
  mundo.atomico([p.d.id], () => { mundo.evento(p, 'x', 'agora sim'); }); assert.equal(p.eventos.at(-1)!.texto, 'agora sim');
});

test('medida de ouro: separa criado de destruído, por origem, e soma entre gravações', () => {
  const { banco, mundo, jogador } = novoMundo(), p = jogador('Ana'), dia = Math.floor((mundo.agora - 6 * 3_600_000) / 86_400_000) * 86_400_000 + 6 * 3_600_000;
  mundo.ganharOuro(p, 100, 'contratos'); mundo.salvarTudo(); mundo.ganharOuro(p, 50, 'contratos'); mundo.gastarOuro(p, 30, 'mercadora'); mundo.salvarTudo(); mundo.salvarTudo();
  assert.deepEqual(banco.economia(dia).map(l => ({ ...l })), [{ origem: 'contratos', morador: 0, criado: 150, destruido: 0 }, { origem: 'mercadora', morador: 0, criado: 0, destruido: 30 }]); assert.equal(p.d.ouro, 135);
});

test('criatura de evento não entra em caça, contratos, guarda nem bando', () => {
  const { mundo, jogador, avancar } = novoMundo(7, { eventos: true }), p = jogador('Ana'); forte(mundo, p, 12);
  const l = mundo.criaturas.filter(c => c.tipo === 'lobo'), e = mundo.surgir('lobo', l[0].x + 1, l[0].y, 'outro', 80);
  assert.equal(mundo.criaturas.filter(c => c.tipo === 'lobo').length, l.length); assert.equal(mundo.pontos('cacar', 'lobo').length, l.length);
  por(mundo, p, l[0].x, l[0].y - 1); mundo.mirar(p, l[0].id); avancar(3); assert.equal(e.alvo, null, 'o bando do mapa não chama a de evento');
  mundo.mirar(p, e.id); assert.equal(p.foco, null, 'evento que não existe não aceita ataque'); avancar(2); assert.equal(e.vida, 80);
  mundo.remover(e); assert.equal(mundo.entidades.has(e.id), false); assert.equal(mundo.criaturasEvento.length, 0);
});

test('eventos desligados: nada surge, passo é recusado com clareza e nenhuma linha é criada', () => {
  const { banco, mundo, jogador, avancar } = novoMundo(), p = jogador('Ana'); p.conexoes = 1; forte(mundo, p, 12); avancar(120);
  assert.equal(mundo.eventos, null); assert.equal(mundo.criaturasEvento.length, 0); assert.equal(banco.ocorrenciasAbertas().length, 0);
  const r = mundo.iniciarPlano(p, plano([{ acao: 'evento', alvo: 'lobo_alfa' }]), 'agente'); assert.ok(!r.ok && /desligados/.test(r.erro));
  p.d.plano = { plano: plano([{ acao: 'evento', alvo: 'lobo_alfa', segundos: 60 }]), indice: 0, feito: 0, volta: 0, situacao: 'rodando', origem: 'agente', inicio: 0, avancou: false, mortes: 0 }; avancar(1); assert.equal(p.d.plano, null, 'plano salvo com a chave ligada não trava ninguém');
});
