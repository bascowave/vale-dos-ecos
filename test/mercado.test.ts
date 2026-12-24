import { test } from 'node:test';
import assert from 'node:assert/strict';
import { mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { DatabaseSync } from 'node:sqlite';
import { novoMundo, plano, ultimo } from './ajuda.ts';
import { Banco } from '../src/banco.ts';
import { ITENS, PRAZO_ANUNCIO } from '../src/conteudo.ts';
import { criarSorteio } from '../src/mapa.ts';
import { Mundo } from '../src/mundo.ts';
import { Moradores } from '../src/moradores.ts';

/** Tudo o que existe de ouro e de um item: bolsas, cofres, mochilas e o que está retido no mercado. */
function total(mundo: Mundo, banco: Banco, item: string) {
  let ouro = 0, n = 0;
  for (const { dados: g } of banco.ranking()) { const d = mundo.jogadores.get(g.id)?.d ?? g; ouro += d.ouro; n += (d.mochila[item] ?? 0) + (d.cofre[item] ?? 0); for (const o of banco.ofertasDe(d.id)) if (o.lado === 'compra') ouro += o.quantidade * o.preco; else if (o.item === item) n += o.quantidade; }
  return { ouro, n };
}

test('anúncio: valida, vende em partes, cobra a taxa e devolve ao cancelar', () => {
  const { mundo, banco, jogador } = novoMundo(), a = jogador('Ana'), b = jogador('Bia'), m = mundo.mercado;
  a.d.mochila = { osso: 4 }; a.d.cofre = { osso: 6 }; a.d.ouro = 0; b.d.ouro = 500;
  assert.ok(!m.anunciar(a, 'osso', 11, 20).ok); assert.ok(!m.anunciar(a, 'nada', 1, 20).ok); assert.ok(!m.anunciar(a, 'constructor', 1, 20).ok); assert.ok(!m.anunciar(a, 'osso', 1.5, 20).ok); assert.ok(!m.anunciar(a, 'osso', 1, -1).ok);
  const o = m.anunciar(a, 'osso', 10, 20); assert.ok(o.ok); const id = o.valor!.id!;
  assert.deepEqual([a.d.mochila, a.d.cofre], [{}, {}]);
  assert.ok(!m.fechar(a, id, 1).ok, 'não compra de si mesmo'); assert.ok(!m.fechar(b, id, -3).ok); assert.ok(!m.fechar(b, id, 1.5).ok);
  assert.ok(m.fechar(b, id, 4).ok);
  assert.equal(b.d.ouro, 420); assert.equal(a.d.ouro, 76); assert.equal(b.d.cofre.osso, 4); assert.equal(banco.oferta(id)!.quantidade, 6);
  assert.ok(!m.cancelar(b, id).ok); assert.ok(m.cancelar(a, id).ok); assert.equal(a.d.cofre.osso, 6); assert.ok(!m.cancelar(a, id).ok, 'não devolve duas vezes');
});

test('encomenda: retém o ouro, é atendida em partes e devolve o resto ao cancelar', () => {
  const { mundo, banco, jogador } = novoMundo(), a = jogador('Ana'), b = jogador('Bia'), m = mundo.mercado;
  a.d.ouro = 100; b.d.ouro = 0; b.d.mochila = { osso: 3 }; b.d.cofre = { osso: 2 };
  assert.ok(!m.encomendar(a, 'osso', 11, 10).ok, 'sem fundos');
  const id = (m.encomendar(a, 'osso', 10, 10) as any).valor.id; assert.equal(a.d.ouro, 0);
  assert.ok(!m.fechar(b, id, 6).ok, 'não vende o que não tem');
  assert.ok(m.fechar(b, id, 5).ok); assert.equal(b.d.ouro, 47); assert.equal(b.d.cofre.osso, undefined); assert.equal(a.d.cofre.osso, 5);
  assert.match(ultimo(a, 'mercado')!, /Bia/);
  assert.ok(m.cancelar(a, id).ok); assert.equal(a.d.ouro, 50); assert.equal(banco.oferta(id), undefined);
});

test('cruzamento: melhor preço primeiro, vale o preço de quem chegou antes, sobra vira oferta', () => {
  const { mundo, banco, jogador } = novoMundo(), m = mundo.mercado, [a, b, c, d] = ['Ana', 'Bia', 'Caio', 'Davi'].map(n => jogador(n));
  a.d.cofre = { osso: 5 }; b.d.cofre = { osso: 5 }; c.d.ouro = 1000; a.d.ouro = b.d.ouro = 0;
  m.anunciar(a, 'osso', 5, 22); m.anunciar(b, 'osso', 5, 20);
  const r = m.encomendar(c, 'osso', 12, 25); assert.ok(r.ok);
  assert.deepEqual([r.valor!.feito, r.valor!.ouro, r.valor!.aberto], [10, 210, 2]);
  assert.equal(c.d.ouro, 1000 - 210 - 50); assert.equal(c.d.cofre.osso, 10); assert.equal(b.d.ouro, 95); assert.equal(a.d.ouro, 104);
  d.d.cofre = { osso: 3 }; d.d.ouro = 0; const v = m.anunciar(d, 'osso', 3, 18); assert.ok(v.ok);
  assert.deepEqual([v.valor!.feito, v.valor!.aberto], [2, 1]); assert.equal(d.d.ouro, 47, 'recebe os 25 da encomenda, não os 18 que pediu'); assert.equal(banco.ofertas('osso').length, 1);
  const h = m.resumo().osso; assert.deepEqual([h.volume, h.ultimo, h.media, h.venda, h.compra], [12, 25, Math.round(260 / 12 * 10) / 10, 18, null]);
  // as próprias ofertas não se cruzam
  d.d.ouro = 100; assert.equal((m.encomendar(d, 'osso', 1, 30) as any).valor.feito, 0);
});

test('mercado conserva ouro e itens: só a taxa some', () => {
  const { mundo, banco, jogador } = novoMundo(), m = mundo.mercado, gente = ['Ana', 'Bia', 'Caio', 'Davi', 'Eva'].map(n => jogador(n)); const rnd = criarSorteio(7), ale = (n: number) => (rnd() * n) | 0;
  for (const p of gente) { p.d.ouro = 2000; p.d.cofre = { osso: 200 }; p.d.mochila = {}; banco.salvar(p.d); }
  const antes = total(mundo, banco, 'osso'); let fechou = 0;
  for (let k = 0; k < 600; k++) {
    const p = gente[ale(5)], o = banco.ofertas(undefined, 50), x = ale(8) % 5 % 4; // cancelar é menos comum
    const r = x === 0 ? m.anunciar(p, 'osso', 1 + ale(20), 5 + ale(10)) : x === 1 ? m.encomendar(p, 'osso', 1 + ale(20), 5 + ale(10)) : !o.length ? null : x === 2 ? m.fechar(p, o[ale(o.length)].id, 1 + ale(10)) : m.cancelar(p, o[ale(o.length)].id);
    if (r?.ok) fechou++;
    const t = total(mundo, banco, 'osso'); assert.equal(t.n, antes.n); assert.ok(t.ouro <= antes.ouro); for (const q of gente) assert.ok(q.d.ouro >= 0);
  }
  assert.ok(fechou > 150, String(fechou));
  const vendido = banco.historico(0)[0], sumiu = antes.ouro - total(mundo, banco, 'osso').ouro, valor = vendido.volume * vendido.media;
  assert.ok(sumiu >= valor * 0.05 - 1 && sumiu < valor * 0.12, `taxa ${sumiu} de ${valor}`);
});

test('prazo: vencido volta ao dono, também para quem está fora, com aviso', () => {
  const { mundo, banco, jogador } = novoMundo(), a = jogador('Ana'), b = jogador('Bia'), m = mundo.mercado;
  a.conexoes = 1; a.d.cofre = { osso: 5 }; b.d.ouro = 100; m.anunciar(a, 'osso', 5, 20); m.encomendar(b, 'couro', 5, 10); assert.equal(b.d.ouro, 50);
  banco.salvar(b.d); mundo.jogadores.delete(b.d.id); mundo.entidades.delete(b.id);
  mundo.tick(mundo.agora + PRAZO_ANUNCIO - 1000); assert.equal(banco.ofertasDe(a.d.id).length, 1);
  mundo.tick(mundo.agora + 60_000);
  assert.equal(banco.ofertasDe(a.d.id).length, 0); assert.equal(a.d.cofre.osso, 5); assert.match(ultimo(a, 'mercado')!, /venceu/);
  const fora = banco.carregar(b.d.id)!; assert.equal(fora.ouro, 100); assert.match(fora.ausencia!.avisos![0], /encomenda.*venceu/);
});

test('limites: 12 abertos, compra a cada 4 horas, só na vila', () => {
  const { mundo, jogador } = novoMundo(), a = jogador('Ana'), b = jogador('Bia'), m = mundo.mercado;
  a.d.cofre = { osso: 100, couro: 1 }; b.d.ouro = 1e6; b.d.cofre = {};
  for (let k = 0; k < 12; k++) assert.ok(m.anunciar(a, 'osso', 1, 100 + k).ok);
  assert.ok(!m.anunciar(a, 'osso', 1, 200).ok);
  m.encomendar(b, 'couro', 1, 5); assert.ok(m.anunciar(a, 'couro', 1, 5).ok, 'venda imediata não precisa de vaga');
  assert.ok(!m.encomendar(b, 'gosma', 401, 1).ok); assert.ok(m.encomendar(b, 'gosma', 400, 1).ok); assert.ok(!m.encomendar(b, 'gosma', 1, 1).ok);
  assert.ok(!m.encomendar(b, 'espada_cobre', 11, 1).ok);
  a.d.cofre = { seda: 1000 }; for (const o of mundo.banco.ofertasDe(a.d.id)) m.cancelar(a, o.id);
  const id = (m.anunciar(a, 'seda', 800, 1) as any).valor.id; assert.ok(m.fechar(b, id, 400).ok); assert.ok(!m.fechar(b, id, 1).ok);
  mundo.tick(mundo.agora + 4 * 3_600_000 + 1000); b.x = 80; b.y = 82; assert.ok(m.fechar(b, id, 1).ok, 'o limite se renova');
  b.x = 10; b.y = 10; assert.ok(!m.fechar(b, id, 1).ok); assert.ok(!m.encomendar(b, 'osso', 1, 1).ok);
});

test('rotina: encomenda, espera, fabrica e anuncia, sem empilhar anúncios', () => {
  const { mundo, banco, jogador, avancar } = novoMundo(), a = jogador('Ana'), b = jogador('Bia');
  a.d.ouro = 500; b.d.cofre = { minerio_cobre: 40 };
  const r = mundo.iniciarPlano(a, plano([{ acao: 'encomendar', item: 'Minério de cobre', quantidade: 20, preco: 6, segundos: 300 }, { acao: 'fabricar', item: 'barra_cobre', quantidade: 10 }, { acao: 'anunciar', item: 'barra_cobre', quantidade: 10, preco: 15 }], { repetir: 2 }), 'humano'); assert.ok(r.ok);
  avancar(20); assert.equal(mundo.mercado.aberto(a, 'compra', 'minerio_cobre'), 20); assert.ok(a.d.plano);
  assert.ok(mundo.mercado.anunciar(b, 'minerio_cobre', 20, 5).ok); avancar(120, () => mundo.mercado.aberto(a, 'compra', 'minerio_cobre') === 20);
  assert.equal(mundo.mercado.aberto(a, 'venda', 'barra_cobre'), 10); assert.ok(mundo.mercado.anunciar(b, 'minerio_cobre', 20, 5).ok);
  avancar(200, () => !a.d.plano); assert.match(ultimo(a, 'plano')!, /concluído/);
  assert.equal(banco.ofertasDe(a.d.id).length, 1); assert.equal((a.d.mochila.barra_cobre ?? 0) + (a.d.cofre.barra_cobre ?? 0), 10);
});

test('rotina: preço é obrigatório e falta de ouro para com explicação', () => {
  const { mundo, jogador, avancar } = novoMundo(), a = jogador('Ana'); a.d.ouro = 3;
  const sem = mundo.iniciarPlano(a, plano([{ acao: 'anunciar', item: 'osso' }]), 'humano'); assert.ok(!sem.ok && /preco/.test(sem.erro));
  assert.ok(mundo.iniciarPlano(a, plano([{ acao: 'encomendar', item: 'osso', preco: 20 }]), 'humano').ok); avancar(30, () => !a.d.plano); assert.match(ultimo(a, 'plano')!, /não cabe/);
});

test('banco antigo: anúncios ganham prazo cheio e continuam valendo', () => {
  const pasta = mkdtempSync(join(tmpdir(), 'vale-')), arq = join(pasta, 'a.db');
  try {
    let b = new Banco(arq); const id = b.criarConta('Ana', 'senha-de-teste')!; b.fechar();
    const cru = new DatabaseSync(arq); cru.exec('DROP TABLE ofertas; DROP TABLE negocios; CREATE TABLE ofertas (id INTEGER PRIMARY KEY, vendedor INTEGER NOT NULL REFERENCES contas(id) ON DELETE CASCADE, item TEXT NOT NULL, quantidade INTEGER NOT NULL CHECK (quantidade > 0), preco INTEGER NOT NULL CHECK (preco > 0), criado INTEGER NOT NULL)');
    cru.prepare('INSERT INTO ofertas (vendedor, item, quantidade, preco, criado) VALUES (?, ?, 20, 5, 1)').run(id, 'lambari'); cru.close();
    b = new Banco(arq); const [o] = b.ofertas(); assert.equal(o.lado, 'venda'); assert.equal(o.quantidade, 20); assert.ok(o.vence > Date.now() + PRAZO_ANUNCIO - 60_000); b.fechar();
    b = new Banco(arq); assert.equal(b.ofertas().length, 1, 'abrir de novo não migra outra vez'); b.fechar();
  } finally { rmSync(pasta, { recursive: true, force: true }); }
});

test('moradores: coletam, encomendam, fabricam e abastecem o mercado', () => {
  const { mundo, banco, avancar } = novoMundo(); const m = new Moradores(mundo, banco, 6, criarSorteio(11)); for (let k = 0; k < 3600; k++) { m.pensar(); avancar(2); }
  mundo.salvarTudo(); const h = Object.keys(mundo.mercado.resumo()), feitos = [...mundo.moradores].filter(i => banco.carregar(i)!.xp.oficio > 0).length;
  assert.equal(feitos, 2); assert.ok(h.some(k => ['barra_cobre', 'lambari_assado'].includes(k)), h.join());
  for (const p of mundo.jogadores.values()) assert.ok(p.d.ouro >= 0 && Object.keys(p.d.cofre).every(k => ITENS[k] && p.d.cofre[k] > 0));
});
