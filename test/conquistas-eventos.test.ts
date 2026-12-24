// Conquistas ligadas ao motor de eventos de verdade: nada aqui escreve o resultado na mão, a não ser onde está dito.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { novoMundo, plano, ultimo } from './ajuda.ts';
import { POR_ID } from '../src/conquistas.ts';
import { xpDoNivel } from '../src/conteudo.ts';
import { MODELOS, type ModeloId } from '../src/ocorrencias.ts';
import type { Jogador, Mundo } from '../src/mundo.ts';

type M = ReturnType<typeof novoMundo>;
const LIGADO = { eventos: true, conquistas: 'mostrar' } as const;
const por = (m: Mundo, p: Jogador, x: number, y: number) => { p.x = p.d.x = x; p.y = p.d.y = y; (m as any).reposicionar(p); };
const gente = (w: M, n: number, nivel = 12) => Array.from({ length: n }, (_, i) => { const p = w.jogador('Pessoa' + 'abcdefgh'[i]); p.d.xp.combate = xpDoNivel(nivel); p.d.vida = w.mundo.vidaMaxima(p); p.d.equipado = { arma: 'espada_cobre', armadura: 'gibao_couro' }; p.d.mochila = { lambari_assado: 30 }; p.conexoes = 1; return p; });
const abrir = (w: M, id: ModeloId) => { w.avancar(1); const o = w.mundo.eventos!.atual(id)!; w.mundo.tick(o.inicio - 1000); w.avancar(3); assert.equal(o.estado, 'aberta'); return o; };
const participar = (w: M, p: Jogador, id: ModeloId, origem: 'humano' | 'agente' = 'humano') => { const r = w.mundo.iniciarPlano(p, plano([{ acao: 'evento', alvo: id }]), origem); assert.ok(r.ok, r.ok ? '' : r.erro); };
const linhas = (w: M) => w.banco.db.prepare("SELECT conta, id, modo FROM conquistas WHERE id LIKE 'evento_%' ORDER BY conta, id").all().map(l => Object.values(l));
const vitorias = (w: M, p: Jogador, m = 'lobo_alfa') => w.mundo.feitos!.progresso(p.d, POR_ID.get(`evento_${m}_2`)!).valores[0];
const comArquivo = (f: (arq: string) => void) => { const d = mkdtempSync(join(tmpdir(), 'vale-ce-')); try { f(join(d, 'vale.db')); } finally { rmSync(d, { recursive: true, force: true }); } };
/** Erros esperados não sujam a saída. */
const calado = (f: () => void) => { const e = console.error; console.error = () => {}; try { f(); } finally { console.error = e; } };
const tiques = (w: M, n: number) => { for (let k = 0; k < n; k++) w.mundo.tick(w.mundo.agora + 50); };

test('Lobo Alfa vencido jogando: quem lutou ganha, quem só assistiu não, e a criatura do evento não dá abate comum', () => {
  const w = novoMundo(21, LIGADO), [a, b, fora] = gente(w, 3), o = abrir(w, 'lobo_alfa'); por(w.mundo, a, 33, 60); por(w.mundo, b, 34, 60); por(w.mundo, fora, 30, 61); participar(w, a, 'lobo_alfa'); participar(w, b, 'lobo_alfa', 'agente'); assert.ok(w.mundo.eventos!.inscrever(fora, o.id).ok);
  w.avancar(500, () => !!o.fim); assert.equal(o.estado, 'concluida'); w.avancar(5);
  const l = linhas(w).map(q => q[0]); assert.ok(l.includes(a.d.id) && l.includes(b.d.id), JSON.stringify(linhas(w))); assert.ok(!l.includes(fora.d.id)); assert.equal(vitorias(w, fora), 0);
  for (const p of [a, b]) { assert.equal(vitorias(w, p), 1); assert.match(p.eventos.filter(e => e.tipo === 'conquista').map(e => e.texto).join(), /Quem uiva por último|conquistas novas/); assert.ok(!Object.keys(p.d.feitos!.n).some(k => /lobo_alfa/.test(k))); }
  assert.equal(linhas(w).find(q => q[0] === a.d.id)![2], 'r', 'plano iniciado por pessoa é rotina'); assert.equal(linhas(w).find(q => q[0] === b.d.id)![2], 'a');
});

test('Invasão do Prado vencida jogando dá a conquista dela', () => {
  const w = novoMundo(31, LIGADO), g = gente(w, 3, 7), o = abrir(w, 'invasao_prado'); g.forEach((p, i) => { por(w.mundo, p, 100 + i, 95); participar(w, p, 'invasao_prado'); }); w.avancar(900, () => !!o.fim); w.avancar(5);
  assert.equal(o.estado, 'concluida'); const elegiveis = g.filter(p => w.mundo.eventos!.contou(o.id, p.d.id)); assert.ok(elegiveis.length); assert.deepEqual(linhas(w).map(q => [q[0], q[1]]), elegiveis.map(p => [p.d.id, 'evento_invasao_prado_1']));
});

test('fechamento do motor: derrota e participação abaixo do mínimo não contam; mais de um modo vira misto', () => {
  const w = novoMundo(5, LIGADO), [a, b] = gente(w, 2), ev = w.mundo.eventos! as any;
  const rodada = (estado: string, dano: object, janelas: number) => { const o = abrir(w, 'lobo_alfa'); for (const p of [a, b]) { p.d.vida = w.mundo.vidaMaxima(p); por(w.mundo, p, 33, 60); w.mundo.eventos!.inscrever(p, o.id); } w.avancar(12, () => o.estado === 'ativa'); const i = o.inscritos.get(a.d.id)!; assert.ok(i.contado); Object.assign(i.dano, dano); i.janelas = janelas; ev.terminar(o, estado, 'ok'); w.avancar(3); };
  rodada('fracassada', { h: 100 }, 9); assert.deepEqual(linhas(w), []); rodada('concluida', { h: 100 }, 0); assert.deepEqual(linhas(w), []); assert.equal(vitorias(w, a), 0);
  rodada('concluida', { h: 50, r: 0, a: 50 }, 9); assert.deepEqual(linhas(w), [[a.d.id, 'evento_lobo_alfa_1', 'x']]); assert.equal(vitorias(w, a), 1); assert.equal(vitorias(w, b), 0);
});

test('reinício, aviso repetido e chave desligada: uma vitória continua sendo uma, e a obtida fica no perfil', () => comArquivo(arq => {
  const a = novoMundo(9, { ...LIGADO, arquivo: arq }), [p] = gente(a, 1), conta = p.d.id, o = abrir(a, 'lobo_alfa'); por(a.mundo, p, 33, 60); participar(a, p, 'lobo_alfa'); a.avancar(500, () => !!o.fim); assert.equal(o.estado, 'concluida');
  a.banco.fechar(); // cai no mesmo tick em que o evento fechou: o resultado está no banco, o resto se refaz na entrada
  const b = novoMundo(10, { ...LIGADO, arquivo: arq, agora: a.mundo.agora + 5000 }), q = b.mundo.entrar(conta)!; q.conexoes = 1; for (let n = 0; n < 3; n++) { b.mundo.feitos!.aoConcluir(conta); b.avancar(3); } assert.equal(linhas(b).length, 1); assert.equal(vitorias(b, q), 1); b.mundo.salvarTudo(); b.banco.fechar();
  const c = novoMundo(11, { conquistas: 'mostrar', arquivo: arq, agora: b.mundo.agora + 5000 }), r = c.mundo.entrar(conta)!; c.mundo.conectar(r); c.avancar(2); const f = c.mundo.feitos!; assert.ok(!f.catalogo().conquistas.some(x => x.familia === 'eventos'), 'EVENTOS=0: ocultas no catálogo'); assert.equal(f.pessoal(r).itens.evento_lobo_alfa_1.fracao, 1); assert.equal(linhas(c).length, 1); c.mundo.salvarTudo(); c.banco.fechar();
  const d = novoMundo(12, { eventos: true, arquivo: arq, agora: c.mundo.agora + 5000 }); assert.equal(d.mundo.feitos, null); assert.ok(d.mundo.entrar(conta)); d.avancar(2); assert.equal(linhas(d).length, 1, 'CONQUISTAS=0 não apaga nada'); d.banco.fechar();
}));

test('cair durante o evento não derruba o tick nem conta como queda diante de um chefe comum', () => {
  const w = novoMundo(5, LIGADO), [p] = gente(w, 1), o = abrir(w, 'lobo_alfa'); por(w.mundo, p, 33, 60); participar(w, p, 'lobo_alfa'); w.avancar(60, () => o.estado === 'ativa' && !!o.chefe);
  assert.ok(w.mundo.criaturasEvento.length); por(w.mundo, p, o.chefe!.x + 1, o.chefe!.y); (w.mundo as any).atingir(o.chefe, p, 999); assert.ok(p.renasceEm || p.d.vida <= 0); w.avancar(3); assert.equal(w.mundo.falhas, 0); assert.ok(!Object.keys(p.d.feitos!.n).some(k => /^(vitoria|de_pe):/.test(k)));
});

test('falha do disco ao pagar o prêmio: nada conta nem avisa; depois a conquista vem uma vez só', () => {
  const w = novoMundo(5, LIGADO), [p] = gente(w, 1, 9); w.mundo.conectar(p); w.avancar(2);
  const alvo = [...w.mundo.feitos!.catalogo().conquistas].filter(c => c.partes.length === 1 && POR_ID.get(c.id)!.partes[0].chaves[0] === 'nivel:combate').sort((a, b) => a.partes[0].meta - b.partes[0].meta).find(c => c.partes[0].meta > 9)!, meta = alvo.partes[0].meta;
  p.d.xp.combate = xpDoNivel(meta) - 10; w.avancar(2); const base = linhasTodas(w); assert.ok(!base.includes(alvo.id)); const foto = JSON.stringify(p.d.feitos), contarAvisos = () => p.eventos.filter(e => e.tipo === 'conquista').length, avisos = contarAvisos();
  w.banco.transacao(() => w.mundo.premios.criar('teste:1', p.d.id, { nome: 'Teste', xp: 100, modo: 'h', ouro: 10, fragmentos: 1, itens: { couro: 2 } })); const salvar = w.banco.salvar.bind(w.banco); let quebras = 0;
  calado(() => {
    w.banco.salvar = () => { quebras++; throw new Error('disco'); }; assert.throws(() => w.mundo.premios.pagar(p), /disco/); const f = w.mundo.feitos! as any;
    assert.equal(quebras, 1); assert.equal(f.aGravar.has(p), false); assert.equal(f.vivo(p).pendentes.size, 0); assert.equal(JSON.stringify(p.d.feitos), foto); assert.equal(p.d.fragmentos ?? 0, 0); w.mundo.premios.avisar(p.d.id);
    tiques(w, 100); assert.ok(quebras > 1, 'tentou de novo'); assert.deepEqual(linhasTodas(w), base); assert.equal(contarAvisos(), avisos);
    w.banco.salvar = salvar; tiques(w, 200); w.mundo.falhas = 0; // as falhas eram as provocadas aqui
  });
  assert.equal(p.d.fragmentos, 1); assert.equal(linhasTodas(w).filter(i => i === alvo.id).length, 1); assert.equal(contarAvisos(), avisos + 1); w.mundo.premios.pagar(p); w.avancar(8); assert.equal(p.d.fragmentos, 1); assert.equal(contarAvisos(), avisos + 1); assert.ok(ultimo(p, 'conquista'));
});
const linhasTodas = (w: M) => (w.banco.db.prepare('SELECT id FROM conquistas ORDER BY id').all() as { id: string }[]).map(l => l.id);

test('operação desfeita: contadores, filas e progresso voltam ao que eram; a que vale, vale', () => {
  const w = novoMundo(5, { conquistas: 'mostrar' }), p = w.jogador('Ana'); w.mundo.conectar(p); w.avancar(2); const f = w.mundo.feitos! as any; p.d.feitos!.n['contrato:folego'] = [1, 0, 0, 0]; p.d.feitos!.n['coleta:cobre'] = [2999, 0, 0, 0]; f.fechar();
  const ver = () => JSON.stringify([p.d.feitos, [...f.vivo(p).fracao], [...f.vivo(p).pendentes], f.vivo(p).quadrante, f.aGravar.has(p), f.chegaram.has(p), f.ausentes.length]), antes = ver();
  const faz = () => { f.contrato(p, 2); f.capitulo(p); f.coletou(p, 'cobre', 1, p); f.aoConcluir(p.d.id); }; assert.throws(() => w.mundo.atomico([p.d.id], () => { faz(); assert.notEqual(ver(), antes); assert.ok(f.aGravar.has(p)); throw new Error('disco'); }), /disco/); assert.equal(ver(), antes); w.avancar(8); assert.deepEqual(linhasTodas(w), []); assert.ok(!p.eventos.some(e => e.tipo.startsWith('conquista')));
  w.mundo.atomico([p.d.id], faz); w.avancar(2); assert.deepEqual(linhasTodas(w), ['coleta_cobre_1']);
  // O que já esperava gravação antes da operação continua na fila.
  p.d.feitos!.n['coleta:pinheiro'] = [2999, 0, 0, 0]; f.coletou(p, 'pinheiro', 1, p); assert.ok(f.aGravar.has(p)); assert.throws(() => w.mundo.atomico([p.d.id], () => { throw new Error('disco'); })); assert.ok(f.aGravar.has(p)); w.avancar(2); assert.deepEqual(linhasTodas(w), ['coleta_cobre_1', 'coleta_pinheiro_1']);
});

test('as duas chaves são independentes e desligadas por padrão; masmorra segue oculta', () => {
  const n = novoMundo(); assert.equal(n.mundo.feitos, null); assert.equal(n.mundo.eventos, null); const e = novoMundo(7, { eventos: true }); assert.equal(e.mundo.feitos, null); assert.equal(e.mundo.eventos!.aoTerminar.size, 0);
  assert.equal(novoMundo(7, { conquistas: 'mostrar' }).mundo.feitos!.catalogo().total, 170); const c = novoMundo(7, LIGADO).mundo.feitos!.catalogo(); assert.equal(c.total, 176); assert.ok(!c.conquistas.some(q => q.familia === 'masmorras')); assert.deepEqual(new Set(c.conquistas.filter(q => q.familia === 'eventos').map(q => q.cartao)), new Set(Object.keys(MODELOS).map(m => 'evento_' + m)));
});
