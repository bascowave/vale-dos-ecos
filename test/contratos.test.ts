import { test } from 'node:test';
import assert from 'node:assert/strict';
import { novoMundo, plano, ultimo } from './ajuda.ts';
import { CONFIANCA, CRIATURAS, ITENS, MINUTOS_TAMANHO, RECEITAS, xpDoNivel, type Pericia } from '../src/conteudo.ts';
import { QUADROS, confiancaDoContrato, esforco, exigenciaDaMissao, fonteDoPedido, premioDaMissao, type Contrato } from '../src/contratos.ts';
import { LUGARES } from '../src/mapa.ts';
import { HISTORIAS } from '../src/missoes.ts';
import { VILAREJOS } from '../src/vilarejos.ts';
import type { Jogador, Mundo } from '../src/mundo.ts';
import { observar, verQuadros } from '../src/resumo.ts';

/** Põe o personagem ao lado de quem cuida do quadro. */
const visitar = (mundo: Mundo, p: Jogador, id: string) => { const e = mundo.contratos.encarregado(id); p.x = p.d.x = e.x; p.y = p.d.y = e.y + 1; };
const DIA = 24 * 3_600_000;
const doQuadro = (p: Jogador, id: string) => p.d.contratos.filter(c => c.quadro === id);
const pedido = (extra: Partial<Contrato> = {}): Contrato => ({ id: 99, quadro: 'vila', tamanho: 0, tipo: 'entregar', alvo: 'lambari', quantidade: 5, feito: 0, ouro: 40, xp: 20, pericia: 'pesca', aceito: true, ...extra });
const mestre = (p: Jogador) => { for (const k of Object.keys(p.d.xp) as Pericia[]) p.d.xp[k] = xpDoNivel(40); };

test('contratos: três por quadro, um de cada tamanho, com trabalho de verdade', () => {
  const { mundo, jogador } = novoMundo(), p = jogador('Ana');
  assert.equal(doQuadro(p, 'vila').length, 3); assert.equal(doQuadro(p, 'moinho').length, 3); assert.equal(doQuadro(p, 'salina').length, 0);
  for (const c of p.d.contratos) {
    const f = fonteDoPedido(c), min = (c.quantidade * esforco(c)) / 60; assert.ok(f.nivel <= mundo.nivel(p, f.pericia) + 2); assert.ok(c.ouro > 0 && c.xp > 0);
    assert.ok(min > MINUTOS_TAMANHO[c.tamanho] * 0.75 && min < MINUTOS_TAMANHO[c.tamanho] * 1.25, `${c.alvo} ×${c.quantidade}: ${min} min`);
  }
  mestre(p); mundo.contratos.renovar(p);
  for (const id of QUADROS) { const l = doQuadro(p, id); assert.deepEqual(l.map(c => c.tamanho).sort(), [0, 1, 2], id); assert.equal(new Set(l.map(c => c.tipo + c.alvo)).size, 3); }
});

test('contratos: cumprir, desistir ou subir de nível não traz outro no mesmo dia', () => {
  const { mundo, jogador } = novoMundo(), p = jogador('Caio'), k = mundo.contratos;
  const [a, b, c] = doQuadro(p, 'vila'); assert.ok(k.aceitar(p, a.id).ok); assert.ok(k.aceitar(p, b.id).ok); assert.ok(k.desistir(p, b.id).ok);
  a.feito = a.quantidade; p.d.mochila = { [a.alvo]: a.quantidade }; assert.equal(k.entregar(p, 'vila'), 1);
  mundo.ganharXp(p, 'combate', xpDoNivel(8)); k.renovar(p); assert.deepEqual(doQuadro(p, 'vila').map(q => q.id), [c.id]);
  assert.ok(k.aceitar(p, c.id).ok); mundo.agora += DIA; k.renovar(p);
  assert.equal(doQuadro(p, 'vila').length, 4, 'o aceito fica e entram três novos'); assert.ok(p.d.contratos.includes(c));
});

test('contratos: só três aceitos, e só vale depois de aceitar', () => {
  const { mundo, jogador } = novoMundo(), p = jogador('Davi'), k = mundo.contratos, l = [...p.d.contratos];
  p.d.mochila = { [l[0].alvo]: 9999 }; assert.equal(k.entregar(p, l[0].quadro), 0);
  for (const c of l.slice(0, 3)) assert.ok(k.aceitar(p, c.id).ok);
  assert.ok(!k.aceitar(p, l[0].id).ok); assert.ok(!k.aceitar(p, l[3].id).ok); assert.ok(!k.desistir(p, l[3].id).ok);
  const x = pedido({ id: 500, tipo: 'cacar', alvo: 'rato', quantidade: 2, aceito: false }); p.d.contratos.push(x);
  k.registrar(p, 'cacar', 'rato'); assert.equal(x.feito, 0); x.aceito = true; for (let n = 0; n < 5; n++) k.registrar(p, 'cacar', 'rato'); assert.equal(x.feito, 2);
});

test('contratos: a rotina junta, entrega no quadro certo, recebe e ganha confiança', () => {
  const { mundo, jogador, avancar } = novoMundo(), p = jogador('Olga'); mundo.conectar(p);
  p.d.contratos.push(pedido({ quadro: 'moinho' }));
  mundo.iniciarPlano(p, plano([{ acao: 'coletar', alvo: 'lambari', quantidade: 5 }, { acao: 'entregar_contratos' }]), 'agente'); avancar(300, () => !p.d.plano);
  assert.equal(p.d.mochila.lambari, 5, 'a vila não recebe o que é do moinho');
  mundo.iniciarPlano(p, plano([{ acao: 'entregar_contratos', alvo: 'Moinho Velho' }]), 'agente'); avancar(120, () => !p.d.plano);
  assert.match(ultimo(p, 'plano')!, /concluído/); assert.ok(p.d.ouro >= 55); assert.equal(p.d.mochila.lambari, undefined); assert.ok(!p.d.contratos.some(c => c.id === 99));
  assert.equal(p.d.quadros!.moinho.confianca, confiancaDoContrato(0)); assert.equal(p.d.historia!.contratos, 1);
});

test('contratos: os do sistema antigo saem, sem mexer no resto', () => {
  const { banco, mundo, jogador } = novoMundo(), p = jogador('Eva'), id = p.d.id;
  p.d.contratos = [{ ...pedido(), aceito: undefined, tamanho: undefined, quadro: undefined } as unknown as Contrato]; delete p.d.quadros; p.d.ouro = 77; banco.salvar(p.d);
  mundo.jogadores.delete(id); const q = mundo.entrar(id)!; assert.ok(!q.d.contratos.some(c => c.id === 99)); assert.equal(q.d.ouro, 77); assert.equal(doQuadro(q, 'vila').length, 3);
});

test('missões: todo quadro tem história, e toda etapa existe e tem como ser feita', () => {
  assert.deepEqual(Object.keys(HISTORIAS).sort(), [...QUADROS].sort());
  for (const v of VILAREJOS) assert.equal(HISTORIAS[v.id].quem, v.quem);
  for (const [id, h] of Object.entries(HISTORIAS)) for (const m of h.missoes) {
    m.etapas.forEach((e, n) => { if (e.tipo === 'fabricar') assert.equal(m.etapas[n + 1]?.quantidade, e.quantidade, m.nome); });
    const onde = `${id}: ${m.nome}`; assert.ok(m.abertura && m.fim && m.etapas.length, onde);
    for (const e of m.etapas) {
      assert.ok(e.texto && e.quantidade > 0, onde);
      assert.ok(e.tipo === 'cacar' ? CRIATURAS[e.alvo] : e.tipo === 'visitar' ? LUGARES.some(l => l.id === e.alvo) : e.tipo === 'fabricar' ? RECEITAS[e.alvo] : ['recurso', 'material'].includes(ITENS[e.alvo]?.tipo), `${onde}: ${e.alvo}`);
    }
    for (const k of Object.keys(m.itens)) assert.ok(ITENS[k], onde);
    assert.ok(premioDaMissao(m).ouro > 0); for (const n of Object.values(exigenciaDaMissao(m))) assert.ok(n <= 40);
  }
});

test('missões: etapas em ordem, prêmio uma vez e o próximo capítulo pede confiança', () => {
  const { mundo, jogador } = novoMundo(), p = jogador('Fábio'), k = mundo.contratos, q = p.d.quadros!.moinho;
  k.registrar(p, 'cacar', 'rato'); assert.equal(q.etapa, null);
  visitar(mundo, p, 'moinho'); assert.ok(k.aceitarMissao(p, 'moinho').ok); assert.ok(!k.aceitarMissao(p, 'moinho').ok); assert.ok(!k.aceitarMissao(p, 'nada').ok);
  const [ratos, madeira] = HISTORIAS.moinho.missoes[0].etapas.map(e => e.quantidade); p.d.cofre.madeira_pinho = madeira; assert.equal(k.entregar(p, 'moinho'), 0, 'a madeira é a segunda etapa');
  for (let n = 0; n < ratos; n++) k.registrar(p, 'cacar', 'rato'); assert.equal(q.etapa!.n, 1); assert.match(observar(mundo, p), /PRONTA/);
  const ouro = p.d.ouro; k.entregar(p, 'moinho');
  assert.equal(q.missao, 1); assert.equal(q.etapa, null); assert.equal(p.d.cofre.madeira_pinho, undefined); assert.equal(p.d.cofre.pao, 12); assert.equal(p.d.ouro, ouro + premioDaMissao(HISTORIAS.moinho.missoes[0]).ouro); assert.equal(p.d.historia!.missoes, 1);
  mestre(p); assert.match(k.trava(p, 'moinho'), /Confiança/); q.confianca = CONFIANCA[1].pontos; assert.equal(k.trava(p, 'moinho'), ''); assert.match(verQuadros(mundo, p), /No mesmo compasso/);
});

test('missões: ir ao lugar e fabricar contam pela rotina', () => {
  const { mundo, jogador, avancar } = novoMundo(), p = jogador('Gil'); mundo.conectar(p); mestre(p);
  const q = p.d.quadros!.vila, barras = HISTORIAS.vila.missoes[2].etapas[1].quantidade; q.missao = 2; q.confianca = 99; visitar(mundo, p, 'vila'); assert.ok(mundo.contratos.aceitarMissao(p, 'vila').ok);
  p.d.vida = mundo.vidaMaxima(p); p.d.cofre = { minerio_lua: 2 * barras, madeira_carvalho: barras };
  mundo.iniciarPlano(p, plano([{ acao: 'ir', alvo: 'minas' }, { acao: 'fabricar', item: 'barra_lua', quantidade: barras }, { acao: 'entregar_contratos' }]), 'agente'); avancar(900, () => !p.d.plano);
  assert.match(ultimo(p, 'plano')!, /concluído/); assert.equal(q.missao, 3); assert.equal(p.d.cofre.elixir, 5);
  assert.ok(!mundo.contratos.aceitarMissao(p, 'vila').ok, 'a história acabou');
});

test('missões: toda história pode ser terminada em ordem', () => {
  const { mundo, jogador } = novoMundo(), p = jogador('Hugo'), k = mundo.contratos; mestre(p);
  for (const id of QUADROS) {
    p.d.quadros![id].confianca = 99; visitar(mundo, p, id);
    for (const m of HISTORIAS[id].missoes) {
      assert.ok(k.aceitarMissao(p, id).ok, m.nome);
      for (const e of m.etapas) if (e.tipo === 'entregar') { p.d.cofre[e.alvo] = (p.d.cofre[e.alvo] ?? 0) + e.quantidade; k.entregar(p, id); } else for (let n = 0; n < e.quantidade; n++) k.registrar(p, e.tipo, e.alvo);
      k.entregar(p, id);
    }
    assert.equal(p.d.quadros![id].missao, HISTORIAS[id].missoes.length, id);
  }
});
