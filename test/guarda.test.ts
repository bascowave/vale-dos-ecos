import { test } from 'node:test';
import assert from 'node:assert/strict';
import { novoMundo, plano, ultimo } from './ajuda.ts';
import { CRIATURAS, xpDoNivel } from '../src/conteudo.ts';
import { TICK, contar, type Criatura, type Jogador, type Mundo } from '../src/mundo.ts';

const basco = (seed?: number) => { const w = novoMundo(seed), p = w.jogador('Basco'); w.mundo.conectar(p); p.d.xp.combate = xpDoNivel(7); p.d.vida = w.mundo.vidaMaxima(p); p.d.equipado = { arma: 'espada_cobre', armadura: 'gibao_couro' }; p.d.mochila = { pao: 30 }; return { ...w, p }; };
const por = (m: Mundo, e: Jogador | Criatura, x: number, y: number) => { e.x = x; e.y = y; if (e.classe === 'j') { e.d.x = x; e.d.y = y; } (m as any).reposicionar(e); };
const caca = (guarda?: object, quantidade = 60, extra = {}) => plano([{ acao: 'cacar', alvo: 'gosma', quantidade }], { ...(guarda ? { guarda } : {}), ...extra });

test('guarda: a caça de gosma fica longe do brejo e de quem está acima do limite', () => {
  const { mundo, p, avancar } = basco(), aviso = mundo.conferirPlano(p, caca()).conferencia; assert.ok(aviso.some(c => c.tipo === 'risco' && /brejo/.test(c.texto)), 'sem guarda, avisa do perigo');
  assert.ok(mundo.iniciarPlano(p, caca({}), 'agente').ok); const agressores = new Set<string>(), lugares = new Set<string | undefined>();
  avancar(3600, () => { if (p.agressor) agressores.add(p.agressor.tipo); lugares.add(mundo.mapa.lugarEm(p.x, p.y)?.id); return !p.d.plano; });
  assert.match(ultimo(p, 'plano')!, /concluído/); assert.equal(p.balanco.abates.gosma, 60);
  for (const t of agressores) assert.ok(CRIATURAS[t].nivel <= mundo.nivel(p, 'combate') + 3, t); assert.ok(!lugares.has('acampamento'));
});

test('guarda: a região restringe os alvos, e região sem o alvo é recusada dizendo onde há', () => {
  const { mundo, p, avancar } = basco(); mundo.iniciarPlano(p, caca({ regioes: ['Prado das Ervas'] }, 15), 'agente'); const focos: { x: number; y: number }[] = [];
  avancar(1800, () => { const f = p.foco && mundo.entidades.get(p.foco.id) as Criatura | undefined; if (f?.classe === 'c') focos.push({ x: f.origemX, y: f.origemY }); return !p.d.plano; });
  assert.match(ultimo(p, 'plano')!, /concluído/); for (const f of focos) assert.ok(Math.hypot(f.x - 101, f.y - 99) <= 16);
  const r = mundo.iniciarPlano(p, caca({ regioes: ['picos'] }), 'agente'); assert.ok(!r.ok); assert.match(r.erro, /nenhum ponto de Gosma.*Há em:.*prado/);
  const s = mundo.iniciarPlano(p, plano([{ acao: 'cacar', alvo: 'goblin' }], { guarda: { acima_do_nivel: 2 } }), 'agente'); assert.ok(!s.ok); assert.match(s.erro, /nível 11.*só aceita até 9/);
});

test('guarda: o caminho contorna as tocas perigosas quando há volta', () => {
  const { mundo, p } = basco(), m = mundo as any, mascara: Uint8Array = m.mascara(10); mundo.iniciarPlano(p, caca({}), 'agente'); const passa = (r: number[]) => r.filter(k => mascara[k]).length;
  let menos = 0; for (const [x, y] of [[80, 128], [38, 126], [134, 130], [116, 24]]) { const livre = mundo.mapa.caminho(80, 82, x, y, 3)!, cuidado = mundo.mapa.caminho(80, 82, x, y, 3, mascara)!; assert.ok(passa(cuidado) <= passa(livre)); menos += passa(livre) - passa(cuidado); }
  assert.ok(menos > 0); const goblin = mundo.criaturas.find(c => c.tipo === 'goblin')!; assert.equal(mundo.mapa.caminho(80, 82, goblin.origemX, goblin.origemY, 1, mascara, true), null, 'rígido não entra');
});

test('guarda: inimigo inesperado acima do limite faz recuar, não lutar; insistindo, encerra em segurança', () => {
  const { mundo, p, avancar } = basco(); mundo.iniciarPlano(p, caca({}, 200), 'agente'); const goblin = mundo.criaturas.find(c => c.tipo === 'goblin')!; let bateu = false;
  for (let k = 0; k < 3 && p.d.plano; k++) {
    avancar(300, () => !mundo.mapa.seguro(p.x, p.y) && Math.hypot(p.x - 80, p.y - 80) > 18 && !p.fuga);
    goblin.renasceEm = 0; goblin.vida = 120; goblin.origemX = p.x; goblin.origemY = p.y; por(mundo, goblin, p.x + 1, p.y); goblin.alvo = p; p.agressor = goblin;
    avancar(1); assert.ok(p.fuga, 'recuou'); assert.equal(p.foco, null); avancar(120, () => { bateu ||= goblin.danos.has(p.d.id); return !p.fuga; });
    goblin.alvo = null; goblin.origemX = 38; goblin.origemY = 126; por(mundo, goblin, 38, 126); // vai embora: cada recuo é um encontro novo
  }
  avancar(120, () => !p.d.plano); assert.match(ultimo(p, 'plano')!, /encerrado pela guarda, em segurança: 3 recuos/); assert.ok(mundo.mapa.seguro(p.x, p.y)); assert.ok(!bateu, 'não revidou');
});

test('guarda: comida baixa busca no cofre, depois compra só até o orçamento, e volta em segurança quando acaba', () => {
  const { mundo, p, avancar } = basco(); p.d.mochila = { pao: 1 }; p.d.cofre = { lambari_assado: 6, pocao_vida: 1 }; p.d.ouro = 1000; const comida = () => contar(Object.fromEntries(Object.entries(p.d.mochila).filter(([k]) => ['pao', 'lambari_assado', 'pocao_vida'].includes(k))));
  mundo.iniciarPlano(p, caca({ comida_minima: 3, comida_alvo: 10, orcamento_comida: 35 }, 5000), 'agente');
  avancar(200, () => comida() >= 10); assert.equal(comida(), 10); assert.equal(p.d.cofre.lambari_assado, undefined); assert.equal(p.d.plano!.gastoComida, 14, '1 + 7 do cofre + 2 comprados');
  p.d.mochila = {}; avancar(300, () => comida() >= 3); assert.equal(comida(), 3); assert.equal(p.d.plano!.gastoComida, 35);
  p.d.mochila = {}; avancar(300, () => !p.d.plano); assert.match(ultimo(p, 'plano')!, /em segurança: só 0 comida.*35 de 35/); assert.ok(mundo.mapa.seguro(p.x, p.y)); assert.equal(p.balanco.mortes, 0);
});

test('guarda: sem orçamento não gasta um ouro; "continuar" segue sem comida', () => {
  for (const [sem_comida, para] of [['voltar', true], ['continuar', false]] as const) {
    const { mundo, p, avancar } = basco(); p.d.mochila = {}; p.d.ouro = 1000; mundo.iniciarPlano(p, caca({ comida_minima: 1, sem_comida }, 500), 'agente'); let menor = p.d.ouro; avancar(200, () => { menor = Math.min(menor, p.d.ouro); return !p.d.plano; });
    assert.equal(!p.d.plano, para, sem_comida); assert.ok(menor >= 1000); if (!para) assert.ok(p.balanco.abates.gosma > 0);
  }
});

test('guarda: mochila cheia guarda o saque, abre espaço para a comida e volta à caça', () => {
  const { mundo, p, avancar } = basco(); p.d.mochila = { madeira_pinho: 60 }; p.d.ouro = 100; mundo.iniciarPlano(p, caca({ comida_minima: 2, comida_alvo: 5, orcamento_comida: 70 }, 5), 'agente');
  avancar(900, () => !p.d.plano); assert.match(ultimo(p, 'plano')!, /concluído/); assert.equal(p.d.cofre.madeira_pinho, 60);
  const cheio = basco(); cheio.p.d.mochila = { espada_treino: 60 }; cheio.p.d.ouro = 100; cheio.mundo.iniciarPlano(cheio.p, caca({ comida_minima: 2, orcamento_comida: 70 }, 5), 'agente'); cheio.avancar(200, () => !cheio.p.d.plano); assert.match(ultimo(cheio.p, 'plano')!, /mochila está cheia/);
});

test('guarda: o humano interrompe o reabastecimento, e o plano retoma de onde estava', () => {
  const { mundo, p, avancar } = basco(); p.d.mochila = {}; p.d.ouro = 100; por(mundo, p, 101, 99); mundo.iniciarPlano(p, caca({ comida_minima: 2, comida_alvo: 4, orcamento_comida: 50 }, 3), 'agente');
  avancar(3); assert.ok(p.d.plano!.abastecendo); mundo.mover(p, 0, 1); assert.equal(p.d.plano!.situacao, 'pausado'); mundo.mover(p, 0, 0); const onde = [p.x, p.y], ouro = p.d.ouro; avancar(20); assert.deepEqual([p.x, p.y], onde); assert.equal(p.d.ouro, ouro);
  mundo.retomar(p); avancar(900, () => !p.d.plano); assert.match(ultimo(p, 'plano')!, /concluído/);
});

test('guarda: os instintos de cura e fuga continuam valendo dentro dela', () => {
  const { mundo, p, avancar } = basco(); mundo.iniciarPlano(p, caca({}, 500), 'agente'); avancar(120, () => p.foco?.tipo === 'atacar' && !mundo.mapa.seguro(p.x, p.y));
  p.d.vida = mundo.vidaMaxima(p) * 0.3; p.comerEm = 0; avancar(TICK / 1000 * 8); assert.ok(p.d.mochila.pao < 30, 'comeu');
  p.d.mochila = {}; p.d.vida = mundo.vidaMaxima(p) * 0.1; avancar(1); assert.ok(p.fuga, 'fugiu');
});

test('sem guarda: plano salvo antes desta versão roda igual', () => {
  const { banco, mundo, p, avancar } = basco(); mundo.iniciarPlano(p, caca(undefined, 5), 'agente'); assert.equal(p.d.plano!.plano.guarda, undefined);
  const d = structuredClone(p.d) as any; for (const k of ['ativo', 'ativoPasso', 'tempos', 'duracoes', 'ganhos']) delete d.plano[k]; mundo.jogadores.clear(); mundo.entidades.delete(p.id); banco.salvar(d);
  const q = mundo.entrar(d.id)!; avancar(900, () => !q.d.plano); assert.match(ultimo(q, 'plano')!, /concluído/);
});
