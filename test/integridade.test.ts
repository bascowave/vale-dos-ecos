import { test } from 'node:test';
import assert from 'node:assert/strict';
import { novoMundo, plano } from './ajuda.ts';
import { Mapa } from '../src/mapa.ts';
import { ITENS } from '../src/conteudo.ts';

test('itens: só os da tabela e em quantidade inteira são aceitos', () => {
  const { mundo, jogador, avancar } = novoMundo(), p = jogador('Ana'); mundo.conectar(p); const antes = structuredClone(p.d.mochila);
  for (const item of ['constructor', '__proto__', 'toString', 'hasOwnProperty', 'nada']) {
    assert.ok(!mundo.largarItem(p, item).ok, item); assert.ok(!mundo.equipar(p, item).ok, item); assert.ok(!mundo.comer(p, item).ok, item);
  }
  for (const n of [NaN, 0, -1, 1.5]) assert.ok(!mundo.largarItem(p, 'pao', n).ok, String(n));
  assert.deepEqual(p.d.mochila, antes); assert.equal(p.d.chao?.length ?? 0, 0); assert.ok(Number.isFinite(mundo.espaco(p)));
  mundo.iniciarPlano(p, plano([{ acao: 'comprar', item: 'pao', quantidade: 1 }]), 'humano'); avancar(60, () => !p.d.plano); assert.equal(p.d.ouro, 8);
  assert.ok(mundo.largarItem(p, 'pao', 2).ok, 'largar de verdade continua funcionando');
});

test('conta com valores inválidos volta ao normal ao entrar', () => {
  const { banco, mundo, jogador } = novoMundo(), d = structuredClone(jogador('Ana').d) as any; mundo.jogadores.clear();
  d.ouro = NaN; d.mochila = { pao: 3, constructor: NaN, inexistente: 2, osso: -4 }; d.cofre = { seda: 5, lambari: 1.5 }; d.chao = [{ id: 1, item: 'constructor', n: NaN, x: 80, y: 82, ate: mundo.agora + 1000 }]; banco.salvar(d);
  const aviso = console.warn, avisos: string[] = []; console.warn = t => { avisos.push(t); }; const q = mundo.entrar(d.id)!; console.warn = aviso; assert.equal(avisos.length, 1); assert.match(avisos[0], /inexistente 2/); assert.equal(q.d.ouro, 0); assert.deepEqual(q.d.mochila, { pao: 3 }); assert.deepEqual(q.d.cofre, { seda: 5 }); assert.deepEqual(q.d.chao, []);
});

test('um personagem com dado ruim não para o vale para os outros', () => {
  const { mundo, jogador } = novoMundo(), ruim = jogador('Ana'), bom = jogador('Bia'); mundo.conectar(ruim); mundo.conectar(bom);
  const erro = console.error; let registros = 0; console.error = () => { registros++; };
  try { Object.defineProperty(ruim.d, 'quadros', { enumerable: false, get() { throw new Error('dado ruim'); } }); const x = bom.x; mundo.mover(bom, 1, 0); for (let k = 0; k < 100; k++) mundo.tick(mundo.agora + 50); assert.notEqual(bom.x, x); } finally { console.error = erro; }
  assert.ok(mundo.falhas > 1); assert.equal(registros, 1, 'o mesmo erro não enche o registro');
});

test('caminho: destino inalcançável responde sem varrer o mapa, e o alcançável continua achado', () => {
  const m = new Mapa(); let testados = 0;
  for (let y = 2; y < 158; y += 6) for (let x = 2; x < 158; x += 6) {
    let ilha = true; for (let j = -1; j <= 1; j++) for (let i = -1; i <= 1; i++) if (m.livre(x + i, y + j)) ilha = false;
    if (!ilha) continue; testados++;
    const rodada = (m as any).rodada; assert.equal(m.caminho(80, 82, x, y, 1), null); assert.equal((m as any).rodada, rodada, 'a busca nem começou');
  }
  assert.ok(testados > 20); assert.ok(m.caminho(80, 82, 24, 56, 3)!.length > 40);
});

test('revogar o acesso para o plano que o agente deixou rodando, e só o dele', () => {
  const { mundo, jogador } = novoMundo(), p = jogador('Ana'); mundo.conectar(p);
  mundo.iniciarPlano(p, plano([{ acao: 'coletar', alvo: 'pinheiro' }]), 'agente'); mundo.dispensarAgente(p); assert.equal(p.d.plano, null);
  mundo.iniciarPlano(p, plano([{ acao: 'coletar', alvo: 'pinheiro' }]), 'humano'); mundo.dispensarAgente(p); assert.equal(p.d.plano!.origem, 'humano');
});

test('mercado: se a gravação falha no meio, ouro e itens de todos voltam como estavam', () => {
  const { banco, mundo, jogador } = novoMundo(), a = jogador('Ana'), b = jogador('Bia'); mundo.conectar(a); mundo.conectar(b);
  a.d.mochila = { osso: 5 }; b.d.ouro = 1000; const oferta = mundo.mercado.anunciar(a, 'osso', 5, 20); assert.ok(oferta.ok);
  const antes = [structuredClone(a.d), structuredClone(b.d)], salvar = banco.salvar.bind(banco); let n = 0;
  banco.salvar = d => { if (++n === 2) throw new Error('disco cheio'); salvar(d); };
  assert.throws(() => mundo.mercado.fechar(b, oferta.valor!.id!, 5), /disco cheio/); banco.salvar = salvar;
  for (const [p, d] of [[a, antes[0]], [b, antes[1]]] as const) { assert.equal(p.d.ouro, d.ouro); assert.deepEqual(p.d.cofre, d.cofre); assert.deepEqual(p.d.mochila, d.mochila); }
  assert.ok(mundo.mercado.fechar(b, oferta.valor!.id!, 5).ok); assert.equal(b.d.cofre.osso, 5); assert.equal(b.d.ouro, 900); assert.ok(ITENS.osso);
});
