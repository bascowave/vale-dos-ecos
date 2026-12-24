import { test } from 'node:test';
import assert from 'node:assert/strict';
import { novoMundo, plano } from './ajuda.ts';
import { CONTRATOS_POR_QUADRO, CRIATURAS, ITENS } from '../src/conteudo.ts';
import { fonteDoPedido } from '../src/contratos.ts';
import { Mapa } from '../src/mapa.ts';
import { VILAREJOS } from '../src/vilarejos.ts';

test('vilarejos: todo pedido existe, tem origem e não se repete no quadro', () => {
  for (const v of VILAREJOS) {
    assert.equal(new Set(v.pedidos.map(q => q.tipo + q.alvo)).size, v.pedidos.length, v.id);
    for (const q of v.pedidos) {
      assert.ok(q.tipo === 'cacar' ? CRIATURAS[q.alvo] && !CRIATURAS[q.alvo].chefe : ['recurso', 'material'].includes(ITENS[q.alvo]?.tipo), `${v.id}: ${q.alvo}`);
      assert.ok(fonteDoPedido(q).nivel >= 1);
    }
    assert.ok(v.pedidos.length > CONTRATOS_POR_QUADRO, 'sobra pedido para variar');
  }
});

test('vilarejos: quadro e encarregado alcançáveis, sem criatura nascendo dentro', () => {
  const m = new Mapa();
  for (const v of VILAREJOS) {
    for (const tipo of ['quadro', 'encarregado']) { const e = m.estruturas.find(q => q.quadro === v.id && q.tipo === tipo)!; assert.ok(m.caminho(80, 82, e.x, e.y, 1), `${v.id} ${tipo}`); }
    assert.ok(m.seguro(v.x, v.y)); assert.equal(m.lugarEm(v.x, v.y)?.id, v.id);
    assert.ok(!m.criaturas.some(c => m.seguro(c.x, c.y)));
  }
});

test('vilarejos: só se entrega onde há quadro', () => {
  const { mundo, jogador } = novoMundo(), p = jogador('Bia');
  const r = mundo.iniciarPlano(p, plano([{ acao: 'entregar_contratos', alvo: 'brejo' }]), 'agente'); assert.ok(!r.ok); assert.match(r.erro, /não há quadro/);
});
