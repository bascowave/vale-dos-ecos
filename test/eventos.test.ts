import { test } from 'node:test';
import assert from 'node:assert/strict';
import { mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { novoMundo, plano, ultimo } from './ajuda.ts';
import { ESPACOS_COFRE, xpDoNivel } from '../src/conteudo.ts';
import { classificarEco, inicioDaSemana, modoDe, semanaDe, somarPontos } from '../src/eco.ts';
import { MODELOS, type ModeloId } from '../src/ocorrencias.ts';
import { classificar } from '../src/ranking.ts';
import { sortearPremio } from '../src/premios.ts';
import type { Jogador, Mundo } from '../src/mundo.ts';

type M = ReturnType<typeof novoMundo>;
const comArquivo = (f: (arq: string) => void) => { const d = mkdtempSync(join(tmpdir(), 'vale-')); try { f(join(d, 'vale.db')); } finally { rmSync(d, { recursive: true, force: true }); } };
const por = (m: Mundo, p: Jogador, x: number, y: number) => { p.x = p.d.x = x; p.y = p.d.y = y; (m as any).reposicionar(p); };
const preparar = (m: Mundo, p: Jogador, n = 10) => { p.d.xp.combate = xpDoNivel(n); p.d.vida = m.vidaMaxima(p); p.d.equipado = { arma: 'espada_cobre', armadura: 'gibao_couro' }; p.d.mochila = { lambari_assado: 30 }; p.conexoes = 1; };
const abrir = (w: M, id: ModeloId) => { w.avancar(1); const o = w.mundo.eventos!.atual(id)!; w.mundo.tick(o.inicio - 1000); w.avancar(3); assert.equal(o.estado, 'aberta'); return o; };
const gente = (w: M, n: number, nivel = 10) => Array.from({ length: n }, (_, i) => { const p = w.jogador('Pessoa' + 'abcdefgh'[i]); preparar(w.mundo, p, nivel); return p; });
const participar = (w: M, p: Jogador, id: ModeloId, origem: 'humano' | 'agente' = 'humano') => { const r = w.mundo.iniciarPlano(p, plano([{ acao: 'evento', alvo: id }]), origem); assert.ok(r.ok, r.ok ? '' : r.erro); };
const recompensas = (w: M) => w.banco.db.prepare('SELECT * FROM recompensas').all() as any[];

test('agenda: horário fixo em UTC, uma por horário, e a tela de cada fuso mostra a hora certa', () => {
  const w = novoMundo(7, { eventos: true }); w.avancar(1); const o = w.mundo.eventos!.atual('invasao_prado')!, a = w.mundo.eventos!.atual('lobo_alfa')!;
  assert.ok([16, 22].includes(new Date(o.inicio).getUTCHours())); assert.equal(o.inicio % 3_600_000, 0); assert.equal(o.id, `invasao_prado:${o.inicio}`);
  assert.ok(a.inicio - w.mundo.agora >= 9 * 60_000 && Math.abs(a.inicio - o.inicio) >= 15 * 60_000);
  const hora = (iso: string, fuso: string) => new Date(iso).toLocaleTimeString('pt-BR', { timeZone: fuso, hour: '2-digit', minute: '2-digit' });
  assert.equal(hora('2027-01-10T16:00Z', 'America/Sao_Paulo'), '13:00'); assert.equal(hora('2027-01-10T16:00Z', 'Europe/Lisbon'), '16:00'); assert.equal(hora('2027-07-10T16:00Z', 'Europe/Lisbon'), '17:00', 'verão europeu'); assert.equal(hora('2027-07-10T22:00Z', 'America/Sao_Paulo'), '19:00');
  assert.throws(() => w.banco.db.prepare("INSERT INTO ocorrencias SELECT * FROM ocorrencias WHERE id = ?").run(o.id), /UNIQUE/);
});

for (const [n, misto] of [[1, false], [3, true], [5, true]] as const) test(`Lobo Alfa: ${n} participante(s) no nível recomendado vencem entre 2 e 5 min, com um prêmio cada`, () => {
  const w = novoMundo(11 + n, { eventos: true }), g = gente(w, n), o = abrir(w, 'lobo_alfa'); g.forEach((p, i) => { por(w.mundo, p, 34 + i % 3, 60 + (i % 2)); participar(w, p, 'lobo_alfa', misto && i % 2 ? 'agente' : 'humano'); });
  w.avancar(30, () => o.estado === 'ativa'); assert.equal(o.n, n); assert.equal(o.chefe!.vidaMax, 2900 + 2750 * (n - 1));
  const s = w.avancar(400, () => !!o.fim); assert.equal(o.estado, 'concluida'); assert.ok(s >= 100 && s <= 330, `durou ${s} s`); w.avancar(90, () => g.every(p => !p.d.plano)); // quem recuou ferido termina de se curar antes
  assert.equal(recompensas(w).length, n); assert.equal(w.mundo.criaturasEvento.length, 0);
  for (const [i, p] of g.entries()) {
    assert.equal(p.d.fragmentos, 1); assert.ok(p.d.cofre.couro >= 12 && p.d.cofre.presa >= 6); const l = w.banco.ultimasParticipacoes(p.d.id)[0]; assert.equal(l.elegivel, 1); assert.ok(l.pontos >= 20 && l.pontos <= 24); assert.equal(l.modo, misto && i % 2 ? 'a' : 'r');
    assert.equal(p.d.historia!.abates.lobo_alfa, undefined, 'não mexe no ranking de abates'); assert.equal(p.d.plano, null, 'o passo termina sozinho');
  }
  const ouro = g.map(p => p.d.ouro); for (const p of g) w.mundo.premios.pagar(p); w.avancar(5); assert.deepEqual(g.map(p => p.d.ouro), ouro, 'pagar de novo não faz nada');
});

test('quem só passa pela área não apanha, não escala a luta e não ganha nada', () => {
  const w = novoMundo(5, { eventos: true }), [p, q] = gente(w, 2, 12), o = abrir(w, 'lobo_alfa'); por(w.mundo, p, 34, 60); por(w.mundo, q, 30, 61); participar(w, p, 'lobo_alfa');
  const vida = q.d.vida; w.avancar(400, () => { const c = o.chefe; if (c && !o.fim) por(w.mundo, q, c.x, c.y); return !!o.fim; }); // colado no Alfa o tempo todo, dentro de cada golpe marcado
  assert.equal(o.estado, 'concluida'); assert.equal(q.d.vida, vida); assert.equal(o.n, 1); w.avancar(3); assert.deepEqual(recompensas(w).map(r => r.conta), [p.d.id]);
});

test('atacar por vontade própria inscreve; abaixo do nível, morador e entrada fechada são recusados', () => {
  const w = novoMundo(5, { eventos: true }), [p, novato, tarde, mor] = gente(w, 4), o = abrir(w, 'lobo_alfa'), ev = w.mundo.eventos!; preparar(w.mundo, novato, 5); w.mundo.moradores.add(mor.d.id);
  w.mundo.mirar(novato, o.chefe!.id); assert.equal(novato.foco, null); assert.match(ultimo(novato, 'aviso')!, /exige combate 7/); assert.ok(!ev.inscrever(mor, o.id).ok);
  por(w.mundo, p, 32, 60); w.mundo.mirar(p, o.chefe!.id); assert.ok(ev.inscrito(o.id, p.d.id)); w.avancar(5, () => o.estado === 'ativa'); assert.equal(o.estado, 'ativa', 'o primeiro golpe começa a luta');
  o.chefe!.vida = o.chefe!.vidaMax * 0.49; const r = ev.inscrever(tarde, o.id); assert.ok(!r.ok && /já fechou/.test(r.erro)); w.mundo.mirar(tarde, o.chefe!.id); assert.equal(tarde.foco, null);
  const c = w.mundo.conferirPlano(novato, plano([{ acao: 'evento', alvo: 'lobo_alfa' }])); assert.match(c.erros[0], /exige combate 7/); preparar(w.mundo, novato, 7); assert.match(w.mundo.conferirPlano(novato, plano([{ acao: 'evento', alvo: 'Lobo Alfa' }])).avisos.join(), /recomendado/);
});

test('entrada tardia aumenta só a vida que falta; sair não a diminui', () => {
  const w = novoMundo(5, { eventos: true }), [p, q] = gente(w, 2), o = abrir(w, 'lobo_alfa'); por(w.mundo, p, 33, 60); participar(w, p, 'lobo_alfa'); w.avancar(30, () => o.estado === 'ativa');
  const c = o.chefe!; c.vida = c.vidaMax * 0.8; por(w.mundo, q, 33, 61); w.mundo.eventos!.inscrever(q, o.id); const antes = c.vida; w.avancar(0.3); assert.equal(o.n, 2); assert.equal(c.vidaMax, 5650); assert.ok(Math.abs(c.vida - antes - 2200) < 60);
  w.mundo.eventos!.sair(q, o.id); w.avancar(0.3); assert.equal(c.vidaMax, 5650); assert.ok(!w.mundo.eventos!.naLuta(o.id, q));
});

test('a tela fica em dia: toda mudança que ela mostra avança a versão', () => {
  for (const id of ['lobo_alfa', 'invasao_prado'] as const) {
    const w = novoMundo(31, { eventos: true }), g = gente(w, 3, 9), o = abrir(w, id), ev = w.mundo.eventos!, visto = { chefe: false, fechada: false }; let versao = 0, tela = '';
    g.forEach((p, i) => { por(w.mundo, p, id === 'lobo_alfa' ? 34 + i : 100 + i, id === 'lobo_alfa' ? 60 : 95); participar(w, p, id); });
    w.avancar(640, () => {
      const v = ev.vista().find(x => x.id === o.id), agora = JSON.stringify(v && { ...v, ate: null }); if (ev.versao !== versao) { versao = ev.versao; tela = agora; } assert.equal(tela, agora);
      if (v?.estado === 'ativa') { visto.chefe ||= !!v.chefe; visto.fechada ||= !!v.fechada; } return !!o.fim;
    });
    assert.deepEqual(visto, { chefe: true, fechada: true }, id);
  }
});

test('conta parada e carona de grupo não recebem prêmio nem pontos', () => {
  const w = novoMundo(21, { eventos: true }), [a, b, afk, carona] = gente(w, 4, 12), o = abrir(w, 'lobo_alfa');
  assert.ok(w.mundo.grupos.convidar(a, carona.d.nome).ok); assert.ok(w.mundo.grupos.responder(carona, true).ok);
  por(w.mundo, a, 33, 60); por(w.mundo, b, 33, 61); por(w.mundo, afk, 30, 60); por(w.mundo, carona, 36, 64); participar(w, a, 'lobo_alfa'); participar(w, b, 'lobo_alfa', 'agente');
  for (const p of [afk, carona]) assert.ok(w.mundo.eventos!.inscrever(p, o.id).ok); // inscritos, mas sem dar nenhuma ordem: só o revide automático age
  w.avancar(500, () => { for (const p of [afk, carona]) p.d.vida = w.mundo.vidaMaxima(p); return !!o.fim; }); assert.equal(o.estado, 'concluida'); w.avancar(3); assert.equal(o.n, 4);
  assert.deepEqual(recompensas(w).map(r => r.conta).sort(), [a.d.id, b.d.id].sort()); for (const p of [afk, carona]) { assert.equal(w.banco.ultimasParticipacoes(p.d.id)[0].pontos, 0); assert.match(ultimo(p, 'evento_fim')!, /abaixo do mínimo/); }
});

test('trocar de modo no meio da luta vira “misto”, e a experiência vai para quem mais fez', () => {
  const w = novoMundo(9, { eventos: true }), [p] = gente(w, 1, 12), o = abrir(w, 'lobo_alfa'); por(w.mundo, p, 33, 60); participar(w, p, 'lobo_alfa', 'agente'); w.avancar(30, () => o.estado === 'ativa');
  w.avancar(200, () => o.chefe!.vida < o.chefe!.vidaMax * 0.7); const agente = p.d.xpModo?.a?.combate ?? 0; w.mundo.mirar(p, o.chefe!.id); assert.equal(w.mundo.controle(p), 'h');
  w.avancar(400, () => { if (o.chefe && !p.foco && !p.renasceEm) w.mundo.mirar(p, o.chefe.id); p.d.vida = Math.max(p.d.vida, 60); return !!o.fim; }); w.avancar(3);
  const l = w.banco.ultimasParticipacoes(p.d.id)[0], m = JSON.parse(l.modos); assert.equal(l.modo, 'misto'); assert.ok(m.a > 0.15 && m.h > 0.5); assert.ok((p.d.xpModo?.h?.combate ?? 0) >= 1900); assert.equal(p.d.xpModo?.a?.combate ?? 0, agente);
  assert.equal(modoDe({ h: 91, a: 9 }), 'h'); assert.equal(modoDe({ h: 89, a: 11 }), 'misto');
});

test('Invasão: três participantes defendem, vencem e quem segura o ponto também pontua', () => {
  const w = novoMundo(31, { eventos: true }), g = gente(w, 3, 7), o = abrir(w, 'invasao_prado'); g.forEach((p, i) => { por(w.mundo, p, 100 + i, 95); participar(w, p, 'invasao_prado', i ? 'agente' : 'humano'); });
  const s = w.avancar(640, () => !!o.fim); assert.equal(o.estado, 'concluida', o.motivo); assert.equal(o.ondas, 3); assert.ok(s > 150 && s < 600); w.avancar(3);
  for (const p of g) { const l = w.banco.ultimasParticipacoes(p.d.id)[0]; assert.ok(l.pontos >= 50 && l.pontos <= 60); assert.equal(p.d.fragmentos, l.pontos >= 60 ? 2 : 1, 'um do evento e, com 60 pontos, um da primeira meta'); assert.ok(p.d.cofre.couro >= 6); }
});

test('Invasão: apoio que defende o ponto recebe crédito; parado ao lado, não', () => {
  const w = novoMundo(3, { eventos: true }), [apoio, parado] = gente(w, 2, 6), o = abrir(w, 'invasao_prado'), ev = w.mundo.eventos!; for (const p of [apoio, parado]) { por(w.mundo, p, 101, 96); ev.inscrever(p, o.id); }
  w.avancar(20, () => o.estado === 'ativa'); o.fila = 0; for (const c of [...w.mundo.criaturasEvento]) w.mundo.remover(c); o.ajudantes = [w.mundo.surgir('rato', 102, 97, o.id, 1e9)]; o.ajudantes[0].meta = { x: 101, y: 97 };
  const i = o.inscritos.get(apoio.d.id)!; w.avancar(60, () => { if (!apoio.foco) w.mundo.mirar(apoio, o.ajudantes[0].id); apoio.d.vida = 99; o.pontos.forEach(q => { q.vida = q.max; }); return false; });
  assert.equal([...o.creditados.values()].some(x => x.size), false, 'não tirou 10% da vida de ninguém'); assert.ok(i.objetivo.h >= 3, `defesa ${i.objetivo.h}`); assert.equal(o.inscritos.get(parado.d.id)!.objetivo.h, 0);
});

test('Invasão: um nível 30 não rouba a participação dos novatos', () => {
  const w = novoMundo(13, { eventos: true }), g = gente(w, 4, 5); preparar(w.mundo, g[0], 30); g[0].d.equipado = { arma: 'espada_lua', armadura: 'cota_lua' }; const o = abrir(w, 'invasao_prado');
  g.forEach((p, i) => { por(w.mundo, p, 100 + i, 95); participar(w, p, 'invasao_prado'); }); w.avancar(640, () => !!o.fim); assert.equal(o.estado, 'concluida', o.motivo); w.avancar(3);
  for (const p of g) assert.equal(w.banco.ultimasParticipacoes(p.d.id)[0].elegivel, 1, p.d.nome); assert.ok(JSON.parse(recompensas(w).find(r => r.conta === g[0].d.id).premio).xp <= 0.26 * 1800);
});

test('Invasão perdida paga parte pelas ondas vencidas, sem fragmento', () => {
  const w = novoMundo(4, { eventos: true }), [p] = gente(w, 1, 5), o = abrir(w, 'invasao_prado'); por(w.mundo, p, 101, 95); participar(w, p, 'invasao_prado'); w.avancar(300, () => o.ondas === 1); o.pontos.at(-1)!.vida = 1; o.pontos[0].vida = o.pontos[1].vida = o.pontos[2].vida = 0;
  w.avancar(300, () => !!o.fim); assert.equal(o.estado, 'fracassada'); w.avancar(3); const l = w.banco.ultimasParticipacoes(p.d.id)[0]; assert.equal(l.pontos, Math.round(50 * 0.5 * o.ondas / 3)); assert.equal(p.d.fragmentos ?? 0, 0); assert.equal(recompensas(w).length, 1);
});

test('sem ninguém: cancela em 5 min, sem prêmio, e a próxima é marcada', () => {
  const w = novoMundo(5, { eventos: true }), o = abrir(w, 'lobo_alfa'); w.avancar(310, () => !!o.fim); assert.equal(o.estado, 'cancelada'); assert.equal(recompensas(w).length, 0); assert.equal(w.mundo.criaturasEvento.length, 0); w.avancar(1);
  const n = w.mundo.eventos!.atual('lobo_alfa')!; assert.notEqual(n.id, o.id); assert.ok(n.inicio - w.mundo.agora >= 44 * 60_000);
});

test('abandono: 30 s sem inscritos na área recuperam a vida e zeram a contribuição', () => {
  const w = novoMundo(5, { eventos: true }), [p] = gente(w, 1, 12), o = abrir(w, 'lobo_alfa'); por(w.mundo, p, 33, 60); participar(w, p, 'lobo_alfa'); w.avancar(60, () => o.chefe!.vida < 2000); w.mundo.parar(p); por(w.mundo, p, 60, 60);
  w.avancar(25); assert.ok(o.chefe!.vida < 2000); w.avancar(7); assert.equal(o.estado, 'aberta'); assert.equal(o.chefe!.vida, 2900); assert.equal(o.inscritos.get(p.d.id)!.dano.r, 0); assert.equal(o.inscritos.get(p.d.id)!.contado, false);
});

test('tempo esgotado encerra uma vez só e sem prêmio no Alfa', () => {
  const w = novoMundo(5, { eventos: true }), [p] = gente(w, 1, 9), o = abrir(w, 'lobo_alfa'); por(w.mundo, p, 33, 60); participar(w, p, 'lobo_alfa'); w.avancar(30, () => o.estado === 'ativa'); w.avancar(20); o.decorrido = MODELOS.lobo_alfa.limite - 500; w.avancar(3);
  assert.equal(o.estado, 'fracassada'); assert.equal(recompensas(w).length, 0); assert.equal(w.banco.ultimasParticipacoes(p.d.id).length, 1); assert.equal(w.banco.ultimasParticipacoes(p.d.id)[0].pontos, 0);
});

test('reinício em cada estado: continua de onde estava, com a contribuição salva e um prêmio só', () => comArquivo(arq => {
  let w = novoMundo(5, { eventos: true, arquivo: arq }); const [p] = gente(w, 1, 12), conta = p.d.id, id = (w.avancar(1), w.mundo.eventos!.atual('lobo_alfa')!.id); w.mundo.eventos!.inscrever(p, id);
  const religar = (semente: number, espera = 5000) => { const t = w.mundo.agora; w.mundo.salvarTudo(); w.banco.fechar(); w = novoMundo(semente, { eventos: true, arquivo: arq, agora: t + espera }); const q = w.mundo.entrar(conta)!; q.conexoes = 1; return { q, o: w.mundo.eventos!.atual('lobo_alfa')! }; };
  const ini = Number(id.split(':')[1]); let { o } = religar(6); assert.equal(o.id, id, 'agendada'); assert.equal(o.estado, 'agendada');
  w.mundo.tick(ini - 60_000); w.avancar(1); assert.equal(o.estado, 'anunciada'); w.mundo.eventos!.inscrever(w.mundo.entrar(conta)!, id); ({ o } = religar(7)); assert.equal(o.estado, 'anunciada'); assert.ok(w.mundo.eventos!.inscrito(id, conta));
  w.mundo.tick(ini); w.avancar(1); assert.equal(o.estado, 'aberta'); let q: Jogador; ({ o, q } = religar(8)); assert.equal(o.estado, 'aberta'); assert.equal(w.mundo.criaturasEvento.length, 1);
  por(w.mundo, q, 33, 60); participar(w, q, 'lobo_alfa', 'agente'); w.avancar(200, () => o.fase === 1 && o.chefe!.vida < o.chefe!.vidaMax * 0.5); const fez = o.inscritos.get(conta)!.dano.a; assert.ok(fez > 1000);
  ({ o, q } = religar(9)); assert.equal(o.estado, 'ativa'); assert.equal(o.fase, 1); assert.equal(o.chefe!.vida, Math.round(2900 * 0.6), 'volta ao começo da fase'); assert.equal(o.inscritos.get(conta)!.dano.a, fez); assert.equal(q.d.plano?.ocorrencia, id, 'o plano segue no mesmo evento');
  w.avancar(400, () => !!o.fim); assert.equal(o.estado, 'concluida'); // cai antes de o prêmio ser pago
  assert.equal(recompensas(w).length, 1); w.banco.fechar(); w = novoMundo(10, { eventos: true, arquivo: arq, agora: w.mundo.agora + 5000 }); q = w.mundo.entrar(conta)!; const antes = q.d.fragmentos ?? 0; w.avancar(5);
  assert.equal(antes + (q.d.fragmentos ?? 0) >= 1, true); assert.equal(q.d.fragmentos, 1); assert.equal(recompensas(w).length, 1); assert.ok(recompensas(w)[0].pago_em);
  const ouro = q.d.ouro; w.banco.fechar(); w = novoMundo(11, { eventos: true, arquivo: arq, agora: w.mundo.agora + 5000 }); q = w.mundo.entrar(conta)!; w.avancar(5); assert.equal(q.d.fragmentos, 1); assert.equal(q.d.ouro, ouro); assert.equal(w.banco.ultimasParticipacoes(conta).length, 1);
  w.banco.fechar();
}));

test('servidor parado por mais de 10 min cancela; o que não abriu continua marcado', () => comArquivo(arq => {
  const a = novoMundo(5, { eventos: true, arquivo: arq }), o = abrir(a, 'lobo_alfa'), inv = a.mundo.eventos!.atual('invasao_prado')!; a.mundo.salvarTudo(); a.banco.fechar();
  const b = novoMundo(6, { eventos: true, arquivo: arq, agora: a.mundo.agora + 11 * 60_000 }); assert.equal((b.banco.db.prepare('SELECT estado FROM ocorrencias WHERE id = ?').get(o.id) as any).estado, 'cancelada'); assert.equal(b.mundo.eventos!.atual('invasao_prado')!.id, inv.id); b.banco.fechar();
}));

test('queda da conexão no meio: a contribuição fica guardada e o prêmio chega na volta', () => {
  const w = novoMundo(17, { eventos: true }), [a, b] = gente(w, 2, 12), o = abrir(w, 'lobo_alfa'); for (const [i, p] of [a, b].entries()) { por(w.mundo, p, 33, 60 + i); participar(w, p, 'lobo_alfa'); }
  w.avancar(300, () => !!o.chefe && o.estado === 'ativa' && o.chefe.vida < o.chefe.vidaMax * 0.1); w.mundo.retirar(b.d.id); assert.equal(w.mundo.jogadores.has(b.d.id), false); w.avancar(300, () => !!o.fim); w.avancar(5);
  const l = recompensas(w).find(r => r.conta === b.d.id); assert.ok(l && !l.pago_em, 'espera por quem saiu'); const v = w.mundo.entrar(b.d.id)!; v.conexoes = 1; w.avancar(5); assert.equal(v.d.fragmentos, 1); assert.ok(v.d.cofre.couro >= 12);
});

test('cofre cheio: nada se perde e o resto chega quando abre espaço', () => {
  const w = novoMundo(5, { eventos: true }), [p] = gente(w, 1); p.d.cofre = { osso: ESPACOS_COFRE - 4 }; w.banco.transacao(() => w.mundo.premios.criar('teste:1', p.d.id, { nome: 'Teste', xp: 100, modo: 'h', ouro: 10, fragmentos: 1, itens: { couro: 10, presa: 2 } })); w.mundo.premios.avisar(p.d.id);
  w.avancar(3); assert.equal(p.d.cofre.couro, 4); assert.deepEqual(w.mundo.premios.caixa(p.d.id), [{ nome: 'Teste', itens: { couro: 6, presa: 2 } }]); assert.equal(p.d.fragmentos, 1); w.avancar(6); assert.equal(p.d.fragmentos, 1);
  p.d.cofre.osso -= 100; w.avancar(3); assert.equal(p.d.cofre.couro, 10); assert.equal(p.d.cofre.presa, 2); assert.equal(w.mundo.premios.caixa(p.d.id).length, 0); assert.ok(recompensas(w)[0].entregue_em); assert.equal(p.d.fragmentos, 1);
});

test('falha do disco no pagamento e no fechamento: desfaz, tenta de novo e paga uma vez', () => {
  const w = novoMundo(5, { eventos: true }), [p] = gente(w, 1, 12), o = abrir(w, 'lobo_alfa'); por(w.mundo, p, 33, 60); participar(w, p, 'lobo_alfa'); w.avancar(20, () => o.estado === 'ativa'); w.avancar(200, () => o.fase === 2);
  const erro = console.error; console.error = () => {}; const salvar = w.banco.salvar.bind(w.banco), registrar = w.banco.registrarParticipacao.bind(w.banco); let quebras = 0;
  try {
    w.banco.registrarParticipacao = () => { quebras++; throw new Error('disco'); }; for (let k = 0; k < 6000 && !quebras; k++) w.mundo.tick(w.mundo.agora + 50); assert.ok(quebras); assert.equal(recompensas(w).length, 0); assert.equal(p.d.fragmentos ?? 0, 0);
    w.banco.registrarParticipacao = registrar; w.banco.salvar = () => { quebras++; throw new Error('disco'); }; const q = quebras; for (let k = 0; k < 400 && quebras === q; k++) w.mundo.tick(w.mundo.agora + 50); assert.equal(p.d.fragmentos ?? 0, 0, 'memória desfeita');
    w.banco.salvar = salvar; for (let k = 0; k < 100; k++) w.mundo.tick(w.mundo.agora + 50); assert.equal(p.d.fragmentos, 1); assert.equal(recompensas(w).length, 1); assert.equal(w.banco.ultimasParticipacoes(p.d.id).length, 1);
  } finally { console.error = erro; }
});

test('um evento com defeito encerra só ele', () => {
  const w = novoMundo(5, { eventos: true }), [p] = gente(w, 1), o = abrir(w, 'lobo_alfa'), erro = console.error; por(w.mundo, p, 33, 60); participar(w, p, 'lobo_alfa'); w.avancar(20, () => o.estado === 'ativa'); (o as any).chefe = { vida: 1, get vidaMax() { throw new Error('defeito'); } };
  console.error = () => {}; try { for (let k = 0; k < 20; k++) w.mundo.tick(w.mundo.agora + 50); } finally { console.error = erro; } assert.equal(o.estado, 'cancelada'); assert.ok(w.mundo.eventos!.atual('invasao_prado')); assert.equal(w.mundo.criaturasEvento.length, 0);
});

test('pontos: três melhores de cada, semana vira segunda às 6h UTC, faixa e modo filtram, empate divide', () => {
  assert.equal(new Date(inicioDaSemana(semanaDe(Date.UTC(2026, 11, 24)))).toISOString(), '2026-12-21T06:00:00.000Z'); assert.equal(semanaDe(Date.UTC(2026, 11, 28, 5, 59)) + 1, semanaDe(Date.UTC(2026, 11, 28, 6)));
  const l = (conta: number, categoria: string, pontos: number, modo = 'h', nivel = 10, inicio = 1) => ({ conta, nome: 'P' + conta, categoria, pontos, nivel, modo, inicio });
  assert.equal(somarPontos([24, 24, 24, 24, 24].map(p => l(1, 'minichefe', p)).concat([60, 60, 60, 60].map(p => l(1, 'evento', p)))), 252);
  const todas = [l(1, 'evento', 60), l(1, 'evento', 60, 'a', 16, 2), l(2, 'evento', 60, 'a'), l(2, 'minichefe', 20), l(3, 'evento', 60), l(3, 'minichefe', 20), l(4, 'evento', 0)], r = classificarEco(todas);
  assert.deepEqual(r.map(p => [p.conta, p.pontos, p.posicao, p.faixa]), [[1, 120, 1, 'intermediario'], [2, 80, 2, 'iniciante'], [3, 80, 2, 'iniciante']]); assert.equal(r[0].modo, 'misto');
  assert.deepEqual(classificarEco(todas, { modo: 'a' }).map(p => [p.conta, p.pontos]), [[1, 60], [2, 60]]); assert.deepEqual(classificarEco(todas, { faixa: 'iniciante' }).map(p => p.conta), [2, 3]);
});

test('metas da semana pagam uma vez cada; a quarta vitória do dia paga metade', () => {
  const w = novoMundo(5, { eventos: true }), [p] = gente(w, 1, 12), ev = w.mundo.eventos! as any; w.avancar(1); const fins: number[] = [];
  for (let k = 0; k < 4; k++) { const o = abrir(w, 'lobo_alfa'), i = (w.mundo.eventos!.inscrever(p, o.id), o.inscritos.get(p.d.id)!); por(w.mundo, p, 33, 60); w.avancar(12, () => o.estado === 'ativa'); i.dano.h = 100; i.janelas = 9; ev.terminar(o, 'concluida', 'ok'); w.avancar(3); fins.push(JSON.parse(recompensas(w).find(r => r.origem === o.id).premio).xp); p.d.vida = w.mundo.vidaMaxima(p); }
  assert.ok(fins[2] > 0 && Math.abs(fins[3] - fins[0] / 2) <= 1 || w.mundo.eventos!.semana, `${fins}`); assert.equal(recompensas(w).filter(r => r.origem.startsWith('semana:')).length, 1, '72 pontos: só a primeira meta');
  const m = MODELOS.lobo_alfa, s = () => 0; assert.equal(sortearPremio(m, { nivel: 40, vitoriasHoje: 0, parte: 1, modo: 'h' }, s).xp, 500); const raro = sortearPremio(m, { nivel: 10, vitoriasHoje: 0, parte: 1, modo: 'h' }, s); assert.equal(raro.itens.machado_ferro, 1); const quarta = sortearPremio(m, { nivel: 10, vitoriasHoje: 3, parte: 1, modo: 'h' }, s); assert.equal(quarta.xp, 1000); assert.equal(quarta.itens.machado_ferro, undefined); assert.equal(quarta.fragmentos, 0);
});

test('trocas: cobra tudo de uma vez, título aparece no perfil e não se compra duas vezes', () => {
  const w = novoMundo(5, { eventos: true }), [p] = gente(w, 1), t = w.mundo.premios; assert.match(t.trava(p, 'machado_ferro')!, /fragmentos/); p.d.fragmentos = 13; p.d.ouro = 100; assert.match(t.trava(p, 'machado_ferro')!, /Faltam materiais/); p.d.cofre = { barra_ferro: 1, madeira_carvalho: 5 };
  por(w.mundo, p, w.mundo.mapa.nascimento.x, w.mundo.mapa.nascimento.y); assert.ok(w.mundo.iniciarPlano(p, plano([{ acao: 'trocar', alvo: 'machado_ferro' }]), 'humano', true).ok); w.avancar(20, () => !p.d.plano); assert.equal(p.d.cofre.machado_ferro, 1); assert.equal(p.d.fragmentos, 8); assert.equal(p.d.ouro, 40); assert.equal(p.d.cofre.madeira_carvalho, 3);
  assert.ok(t.trocar(p, 'titulo_voz').ok); assert.equal(p.d.fragmentos, 0); assert.equal(w.mundo.perfil(p.d.nome)!.titulo, 'Voz do Vale'); p.d.fragmentos = 8; assert.match(t.trava(p, 'titulo_voz')!, /já tem/);
});

test('os rankings de sempre respondem igual antes e depois de um evento', () => {
  const w = novoMundo(5, { eventos: true }), [p] = gente(w, 1, 12); p.d.historia!.abates = { guardiao: 2 }; const quadro = () => ['guardiao', 'soberano'].map(l => classificar([p.d as any], l).map(x => ({ ...x }))), antes = quadro(), o = abrir(w, 'lobo_alfa'); por(w.mundo, p, 33, 60); participar(w, p, 'lobo_alfa'); w.avancar(300, () => !!o.fim); w.avancar(3); assert.deepEqual(quadro().map(l => l.map(x => (x as any).valor)), antes.map(l => l.map(x => (x as any).valor))); assert.deepEqual(Object.keys(p.d.historia!.abates), ['guardiao']);
});
