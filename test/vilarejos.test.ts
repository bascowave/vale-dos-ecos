import { test } from 'node:test';
import assert from 'node:assert/strict';
import { novoMundo, plano, ultimo } from './ajuda.ts';
import { CRIATURAS, ITENS, VAGAS_VILA, VAGAS_VILAREJO, xpDoNivel, type Pericia } from '../src/conteudo.ts';
import { fonteDoPedido } from '../src/mundo.ts';
import { Mapa } from '../src/mapa.ts';
import { VILAREJOS } from '../src/vilarejos.ts';

test('vilarejos: todo pedido existe, tem origem e não se repete no quadro', () => {
  for (const v of VILAREJOS) {
    assert.equal(new Set(v.pedidos.map(q => q.tipo + q.alvo)).size, v.pedidos.length, v.id);
    for (const q of v.pedidos) {
      assert.ok(q.tipo === 'cacar' ? CRIATURAS[q.alvo] && !CRIATURAS[q.alvo].chefe : ['recurso', 'material'].includes(ITENS[q.alvo]?.tipo), `${v.id}: ${q.alvo}`);
      assert.ok(fonteDoPedido(q).nivel >= 1);
    }
    assert.ok(v.pedidos.length > VAGAS_VILAREJO, 'sobra pedido para variar');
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

test('vilarejos: os contratos seguem o nível, e subir de nível abre novos', () => {
  const { mundo, jogador } = novoMundo(), p = jogador('Ana'), do_ = (id: string) => p.d.contratos.filter(c => c.quadro === id);
  assert.equal(p.d.contratos.filter(c => !c.quadro).length, VAGAS_VILA); assert.equal(do_('moinho').length, VAGAS_VILAREJO); assert.equal(do_('salina').length, 0);
  for (const c of p.d.contratos.filter(c => c.quadro)) { const f = fonteDoPedido(c); assert.ok(f.nivel <= mundo.nivel(p, f.pericia) + 2); assert.ok(c.ouro > 0 && c.xp > 0); }
  for (const k of Object.keys(p.d.xp) as Pericia[]) p.d.xp[k] = xpDoNivel(39) + 1;
  (mundo as any).ganharXp(p, 'combate', xpDoNivel(40)); 
  for (const v of VILAREJOS) { const l = do_(v.id); assert.equal(l.length, VAGAS_VILAREJO, v.id); assert.equal(new Set(l.map(c => c.tipo + c.alvo)).size, l.length); }
});

test('vilarejos: só se entrega no quadro de quem pediu', () => {
  const { mundo, jogador, avancar } = novoMundo(), p = jogador('Bia'); mundo.conectar(p);
  const n = p.d.contratos.findIndex(c => c.quadro === 'moinho'); p.d.mochila = {};
  p.d.contratos[n] = { id: 99, tipo: 'entregar', alvo: 'couro', quantidade: 5, feito: 0, ouro: 77, xp: 5, pericia: 'combate', quadro: 'moinho' };
  p.d.mochila.couro = 5; const antes = p.d.ouro;
  mundo.iniciarPlano(p, plano([{ acao: 'entregar_contratos' }]), 'agente'); avancar(60, () => !p.d.plano);
  assert.equal(p.d.mochila.couro, 5, 'a vila não recebe o que é do moinho');
  mundo.iniciarPlano(p, plano([{ acao: 'entregar_contratos', alvo: 'Moinho Velho' }]), 'agente'); avancar(120, () => !p.d.plano);
  assert.match(ultimo(p, 'plano')!, /concluído/); assert.ok(p.d.ouro >= antes + 77); assert.equal(p.d.mochila.couro, undefined); assert.equal(mundo.mapa.lugarEm(p.x, p.y)?.id, 'moinho');
  const novo = p.d.contratos[n]; assert.equal(novo.quadro, 'moinho'); assert.ok(!mundo.contratoAberto(novo)); avancar(901); assert.ok(mundo.contratoAberto(novo));
  const r = mundo.iniciarPlano(p, plano([{ acao: 'entregar_contratos', alvo: 'brejo' }]), 'agente'); assert.ok(!r.ok); assert.match(r.erro, /não há quadro/);
});
