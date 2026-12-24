import { test } from 'node:test';
import assert from 'node:assert/strict';
import { novoMundo, plano, ultimo } from './ajuda.ts';
import { TICK } from '../src/mundo.ts';
import { CRIATURAS, DURA_GOLPES, ITENS, RECEITAS, xpDoNivel } from '../src/conteudo.ts';
import type { Criatura, Jogador, Mundo } from '../src/mundo.ts';

/** Um personagem ao lado da criatura pedida, com todas as outras fora de cena. */
function duelo(tipo: string, nivel: number, dist = 1, semente = 7) {
  const w = novoMundo(semente), p = w.jogador('Ana'), c = w.mundo.criaturas.find(q => q.tipo === tipo)!;
  c.livreEm = 0; w.mundo.conectar(p); p.d.xp.combate = xpDoNivel(nivel); p.d.vida = w.mundo.vidaMaxima(p);
  for (const o of w.mundo.criaturas) if (o !== c) o.renasceEm = w.mundo.agora + 9e6;
  const vaga = [[dist, 0], [-dist, 0], [0, dist], [0, -dist]].find(([x, y]) => w.mundo.mapa.livre(c.x + x, c.y + y) && w.mundo.mapa.linhaLivre(c.x, c.y, c.x + x, c.y + y))!;
  por(w.mundo, p, c.x + vaga[0], c.y + vaga[1]);
  return { ...w, p, c };
}
function por(m: Mundo, e: Jogador | Criatura, x: number, y: number) { e.x = x; e.y = y; if (e.classe === 'j') { e.d.x = x; e.d.y = y; } (m as any).reposicionar(e); }

test('veneno: machuca depois do golpe, a poção corta e a vila também', () => {
  const { mundo, p, c, avancar } = duelo('aranha', 9);
  c.renasceEm = mundo.agora + 9e6; p.veneno = { dano: 3, restam: 5, em: mundo.agora, de: 'aranha' }; const antes = p.d.vida;
  avancar(6, () => !p.veneno); assert.equal(antes - p.d.vida, 15); assert.equal(p.veneno, null);
  p.veneno = { dano: 3, restam: 50, em: mundo.agora + 1000, de: 'aranha' }; p.d.mochila = { pocao_vida: 1 }; assert.ok(mundo.comer(p, 'pocao_vida').ok); assert.equal(p.veneno, null);
  p.veneno = { dano: 500, restam: 5, em: mundo.agora, de: 'aranha' }; avancar(1); assert.match(ultimo(p, 'morte')!, /Aranha-tecelã derrubou/); assert.equal(p.veneno, null);
});

test('arqueiro: acerta de longe, mas não através de paredes', () => {
  const { mundo, p, c, avancar } = duelo('arqueiro', 13, 4); c.alvo = p; const antes = p.d.vida, onde = [c.x, c.y];
  avancar(0.2); assert.ok(p.d.vida < antes); assert.deepEqual([c.x, c.y], onde, 'não precisou chegar perto');
  const m = mundo.mapa, muro = m.chao.findIndex((t, i) => t === 8 && m.livre(i % m.lado - 1, (i / m.lado) | 0) && m.livre(i % m.lado + 1, (i / m.lado) | 0));
  const x = muro % m.lado, y = (muro / m.lado) | 0; assert.equal(m.linhaLivre(x - 1, y, x + 1, y), false);
});

test('bando: bater em um lobo chama os vizinhos', () => {
  const { mundo, p, c, avancar } = duelo('lobo', 7); const outro = mundo.criaturas.find(q => q.tipo === 'lobo' && q !== c)!;
  const vaga = [[2, 0], [-2, 0], [0, 2], [0, -2], [2, 2]].find(([x, y]) => mundo.mapa.livre(c.x + x, c.y + y) && (c.x + x !== p.x || c.y + y !== p.y))!;
  outro.renasceEm = 0; outro.vida = 80; por(mundo, outro, c.x + vaga[0], c.y + vaga[1]); mundo.mirar(p, c.id); avancar(0.2);
  assert.equal(outro.alvo, p);
});

test('golpe anunciado: quem fica apanha forte, quem tem o instinto sai a tempo', () => {
  const dano = (esquivar: boolean) => {
    const { mundo, p, c, avancar } = duelo('golem', 22); p.d.instintos.esquivar = esquivar; p.d.instintos.curar_abaixo = 0;
    mundo.iniciarPlano(p, plano([{ acao: 'cacar', alvo: 'golem', quantidade: 1 }]), 'humano'); avancar(5, () => !!c.aviso); assert.ok(c.aviso, 'anunciou'); const vida = p.d.vida;
    avancar(1.3, () => !c.aviso); return vida - p.d.vida;
  };
  assert.ok(dano(false) > 25); assert.equal(dano(true), 0);
});

test('chefes: ninguém vence sozinho nem em dupla; três bastam para o Guardião', () => {
  const lutar = (n: number) => {
    const { mundo, jogador, avancar } = novoMundo(5), time = Array.from({ length: n }, (_, i) => jogador('Ana' + 'bcd'[i])), c = mundo.criaturas.find(q => q.tipo === 'guardiao')!;
    for (const p of time) { mundo.conectar(p); p.d.xp.combate = xpDoNivel(24); p.d.vida = mundo.vidaMaxima(p); p.d.equipado = { arma: 'espada_lua', armadura: 'cota_lua' }; p.d.mochila = { pocao_vida: 6 }; por(mundo, p, c.x, c.y); }
    for (const p of time.slice(1)) { mundo.grupos.convidar(time[0], p.d.nome); mundo.grupos.responder(p, true); }
    for (const p of time) mundo.iniciarPlano(p, plano([{ acao: 'cacar', alvo: 'guardiao', quantidade: 1 }]), 'humano');
    const avisos = new Set<string>(); for (const p of time) p.ouvintes.add(e => { if (e.tipo === 'luta') avisos.add(e.texto); });
    avancar(300, () => c.renasceEm > 0); return { venceu: c.renasceEm > 0, avisos: [...avisos].join() };
  };
  assert.equal(lutar(1).venceu, false); assert.equal(lutar(2).venceu, false);
  const tres = lutar(3); assert.equal(tres.venceu, true); assert.match(tres.avisos, /chamou ajuda/);
});

test('chefes: falam ao começar, a cada chamado, na fúria e ao cair, uma vez cada', () => {
  for (const tipo of ['guardiao', 'soberano']) {
    const { mundo, jogador } = novoMundo(5), p = jogador('Ana'), c = mundo.criaturas.find(q => q.tipo === tipo)!, def = CRIATURAS[tipo], f = def.falas!, ditas: unknown[] = [];
    assert.equal(f.ajuda.length, def.invoca!.em.length, 'uma fala por chamado');
    const passar = (s: number) => { for (let k = 0; k < s * 1000 / TICK; k++) { p.d.vida = 1e6; mundo.tick(mundo.agora + TICK); ditas.push(...mundo.efeitos.filter(e => e.f.k === 'fala').map(e => e.f.s)); mundo.efeitos = []; } };
    mundo.conectar(p); por(mundo, p, c.x, c.y); mundo.mirar(p, c.id); passar(3); assert.deepEqual(ditas, [f.inicio]);
    for (const em of def.invoca!.em) { c.vida = def.vida * em - 1; passar(2); }
    assert.deepEqual(ditas, [f.inicio, ...f.ajuda]);
    c.lutaDesde = mundo.agora - def.furia!.apos - 1; passar(2); assert.equal(ditas.at(-1), f.furia);
    c.vida = 1; mundo.mirar(p, c.id); passar(3); assert.deepEqual(ditas, [f.inicio, ...f.ajuda, f.furia, f.queda]);
  }
});

test('desgaste: a peça gasta rende menos, trocar de cópia não engana e o conserto cobra', () => {
  const { mundo, jogador, avancar } = novoMundo(), p = jogador('Ana'); mundo.conectar(p); p.d.xp.combate = xpDoNivel(12); p.d.equipado = { arma: 'espada_ferro' }; p.d.mochila = { espada_ferro: 1 };
  const cheio = mundo.ataque(p); const usar = (n: number) => { for (let k = 0; k < n; k++) (mundo as any).gastar(p, 'arma'); };
  usar(DURA_GOLPES * 0.6); assert.ok(Math.abs(cheio - mundo.ataque(p)) < 0.01); usar(1); assert.match(ultimo(p, 'aviso')!, /rende menos/);
  usar(DURA_GOLPES * 0.2 - 1); assert.ok(Math.abs(cheio - mundo.ataque(p) - ITENS.espada_ferro.ataque! / 4) < 0.01, 'em 80% perdeu um quarto'); usar(DURA_GOLPES * 0.1 + 1); assert.match(ultimo(p, 'aviso')!, /para quebrar/);
  assert.ok(mundo.equipar(p, 'espada_ferro').ok); assert.ok(mundo.ataque(p) < cheio);
  const custo = mundo.custoConserto(p); assert.equal(custo, Math.ceil(ITENS.espada_ferro.preco * p.d.desgaste!.espada_ferro / 100));
  p.d.ouro = custo - 1; mundo.iniciarPlano(p, plano([{ acao: 'consertar' }]), 'humano'); avancar(30, () => !p.d.plano); assert.match(ultimo(p, 'aviso')!, /Faltou ouro/); assert.equal(p.d.ouro, custo - 1);
  p.d.ouro = custo + 5; mundo.iniciarPlano(p, plano([{ acao: 'consertar' }]), 'humano'); avancar(30, () => !p.d.plano); assert.equal(p.d.ouro, 5); assert.equal(mundo.ataque(p), cheio);
  p.d.equipado = { arma: 'espada_treino' }; (mundo as any).gastar(p, 'arma'); assert.equal(mundo.custoConserto(p), 0, 'equipamento inicial não se gasta');
});

test('desgaste: sem conserto a peça quebra, a melhor reserva entra no lugar e nova vem inteira', () => {
  const { mundo, jogador } = novoMundo(), p = jogador('Ana'); mundo.conectar(p); p.d.xp.combate = xpDoNivel(12); p.d.xp.corte = xpDoNivel(10);
  p.d.equipado = { arma: 'espada_ferro', machado: 'machado_ferro' }; p.d.mochila = { espada_treino: 1, espada_cobre: 1, espada_lua: 1 }; p.d.desgaste = { espada_ferro: 99.99, machado_ferro: 99.99 };
  (mundo as any).gastar(p, 'arma'); assert.equal(p.d.equipado.arma, 'espada_cobre', 'a melhor que o nível permite'); assert.deepEqual(p.d.mochila, { espada_treino: 1, espada_lua: 1 }); assert.match(ultimo(p, 'aviso')!, /Espada de ferro quebrou.*Espada de cobre/);
  mundo.desconectar(p); (mundo as any).gastar(p, 'machado'); assert.equal(p.d.equipado.machado, undefined); assert.match(p.d.ausencia!.avisos!.join(), /Machado de ferro quebrou/, 'quem estava fora fica sabendo');
  p.d.mochila = { machado_ferro: 1 }; assert.ok(mundo.equipar(p, 'machado_ferro').ok); assert.equal(mundo.custoConserto(p), 0, 'a nova não herda o desgaste da que quebrou');
});

test('desgaste: rotina com conserto larga o passo para ir à forja; sem ouro, segue trabalhando', () => {
  for (const ouro of [500, 0]) {
    const { mundo, jogador, avancar } = novoMundo(), p = jogador('Ana'); mundo.conectar(p); p.d.xp.corte = xpDoNivel(10); p.d.ouro = ouro; p.d.equipado = { machado: 'machado_ferro' }; p.d.desgaste = { machado_ferro: 89.99 };
    mundo.iniciarPlano(p, plano([{ acao: 'coletar', alvo: 'pinheiro', quantidade: 15 }, { acao: 'consertar' }], { repetir: 0 }), 'humano'); avancar(600, () => p.d.plano?.indice === 1);
    assert.equal(p.d.plano!.feito, 0); assert.equal(p.d.plano!.indice, 1, 'terminou a coleta'); assert.ok(ouro ? p.d.desgaste.machado_ferro < 1 && p.d.ouro < ouro : p.d.desgaste.machado_ferro > 90);
  }
});

test('desgaste: peça de conta antiga, já toda gasta, ganha uma folga antes de quebrar', () => {
  const { banco, mundo, jogador } = novoMundo(), d = structuredClone(jogador('Ana').d); d.desgaste = { espada_ferro: 100, cota_ferro: 40 }; mundo.jogadores.clear(); banco.salvar(d);
  assert.deepEqual(mundo.entrar(d.id)!.d.desgaste, { espada_ferro: 90, cota_ferro: 40 });
});

test('ferramentas: vara e foice aceleram pesca e coleta, desgastam, consertam e toscas vêm da Iara', () => {
  const { mundo, jogador, avancar } = novoMundo(), p = jogador('Bia'); mundo.conectar(p);
  p.d.ouro = 60;
  mundo.iniciarPlano(p, plano([{ acao: 'comprar', item: 'vara_tosca' }, { acao: 'comprar', item: 'foice_tosca' }]), 'humano');
  avancar(30, () => !p.d.plano);
  assert.equal(p.d.mochila.vara_tosca, 1); assert.equal(p.d.mochila.foice_tosca, 1); assert.equal(p.d.ouro, 10);
  assert.ok(mundo.equipar(p, 'vara_tosca').ok); assert.ok(mundo.equipar(p, 'foice_tosca').ok);
  (mundo as any).gastar(p, 'vara'); (mundo as any).gastar(p, 'foice');
  assert.equal(mundo.custoConserto(p), 0, 'ferramentas toscas não se gastam');

  // Nível exigido para ferro (9)
  p.d.mochila.vara_ferro = 1; p.d.mochila.foice_ferro = 1;
  assert.ok(!mundo.equipar(p, 'vara_ferro').ok); assert.ok(!mundo.equipar(p, 'foice_ferro').ok);
  p.d.xp.pesca = xpDoNivel(9); p.d.xp.coleta = xpDoNivel(9);
  assert.ok(mundo.equipar(p, 'vara_ferro').ok); assert.ok(mundo.equipar(p, 'foice_ferro').ok);

  // Aceleração real e desgaste ao pescar/coletar
  const cardume = [...mundo.recursos.values()].find(r => r.tipo === 'cardume_lambari')!;
  por(mundo, p, cardume.x, cardume.y);
  p.foco = { tipo: 'coletar', id: cardume.id }; avancar(1);
  assert.ok(p.progresso && p.progresso.dur < 2500 * 0.75, `duração com vara_ferro: ${p.progresso?.dur}`);
  avancar(3); assert.ok((p.d.desgaste?.vara_ferro ?? 0) > 0, 'vara desgastou ao pescar');

  const erva = [...mundo.recursos.values()].find(r => r.tipo === 'erva_sol')!;
  por(mundo, p, erva.x, erva.y);
  p.foco = { tipo: 'coletar', id: erva.id }; avancar(1);
  assert.ok(p.progresso && p.progresso.dur < 1700 * 0.75, `duração com foice_ferro: ${p.progresso?.dur}`);
  avancar(3); assert.ok((p.d.desgaste?.foice_ferro ?? 0) > 0, 'foice desgastou ao coletar');

  // Quase quebrada rende menos, o conserto devolve a rapidez e, em 100%, quebra e a reserva entra no lugar
  p.d.desgaste = { vara_ferro: 99, foice_ferro: 99 };
  por(mundo, p, cardume.x, cardume.y); p.foco = { tipo: 'coletar', id: cardume.id }; avancar(1);
  const durGasta = p.progresso!.dur;
  p.foco = null; p.progresso = null;
  p.d.ouro = mundo.custoConserto(p) + 10;
  mundo.iniciarPlano(p, plano([{ acao: 'consertar' }]), 'humano'); avancar(60, () => !p.d.plano);
  assert.equal(mundo.custoConserto(p), 0);
  assert.equal(p.d.desgaste?.vara_ferro ?? 0, 0);
  assert.equal(p.d.desgaste?.foice_ferro ?? 0, 0);
  por(mundo, p, cardume.x, cardume.y); p.foco = { tipo: 'coletar', id: cardume.id }; avancar(1);
  assert.ok(p.progresso!.dur < durGasta, `consertada (${p.progresso!.dur}) deve ser mais rápida que gasta (${durGasta})`);
  p.foco = null; p.progresso = null; p.d.desgaste = { vara_ferro: 99.99, foice_ferro: 99.99 };
  (mundo as any).gastar(p, 'vara'); (mundo as any).gastar(p, 'foice');
  assert.equal(p.d.equipado.vara, 'vara_tosca'); assert.equal(p.d.equipado.foice, 'foice_tosca');
  assert.ok(!p.d.mochila.vara_ferro && !p.d.mochila.foice_ferro, 'as peças quebradas se perdem');
});

test('oficina: cobra a taxa ao terminar e recusa quem não tem ouro', () => {
  const { mundo, jogador, avancar } = novoMundo(), p = jogador('Ana'); mundo.conectar(p); p.d.xp.oficio = xpDoNivel(15); p.d.cofre = { barra_ferro: 6, madeira_carvalho: 4, presa: 2 }; const taxa = RECEITAS.espada_ferro.ouro!;
  p.d.ouro = taxa - 1; mundo.iniciarPlano(p, plano([{ acao: 'fabricar', item: 'espada_ferro' }]), 'humano'); avancar(60, () => !p.d.plano); assert.match(ultimo(p, 'plano')!, /cobra/); assert.equal(p.d.cofre.barra_ferro, 6);
  p.d.ouro = taxa + 7; mundo.iniciarPlano(p, plano([{ acao: 'fabricar', item: 'espada_ferro' }]), 'humano'); avancar(60, () => !p.d.plano); assert.equal(p.d.ouro, 7); assert.equal(p.d.mochila.espada_ferro, 1);
});

test('conta antiga: ganha os instintos novos sem perder os seus', () => {
  const { banco, mundo, jogador } = novoMundo(), p = jogador('Ana'), d = structuredClone(p.d) as any; delete d.instintos.esquivar; d.instintos.curar_abaixo = 35; mundo.jogadores.clear(); banco.salvar(d);
  const q = mundo.entrar(d.id)!; assert.equal(q.d.instintos.esquivar, true); assert.equal(q.d.instintos.curar_abaixo, 35);
});

test('ritmo: uma hora no começo não passa do nível 9, e coletar no nível 1 é seguro', () => {
  const caça = novoMundo(), p = caça.jogador('Ana'); caça.mundo.conectar(p); caça.mundo.iniciarPlano(p, plano([{ acao: 'cacar', alvo: 'rato', quantidade: 20 }, { acao: 'vender' }], { repetir: 0 }), 'humano'); caça.avancar(3600);
  const n = caça.mundo.nivel(p, 'combate'); assert.ok(n >= 5 && n <= 9, `nível ${n}`); assert.equal(p.balanco.mortes, 0);
  for (const alvo of ['pinheiro', 'cobre', 'cardume_lambari', 'erva_sol']) { const w = novoMundo(), q = w.jogador('Bia'); w.mundo.conectar(q); w.mundo.iniciarPlano(q, plano([{ acao: 'coletar', alvo, quantidade: 40 }, { acao: 'vender' }], { repetir: 0 }), 'humano'); w.avancar(1200); assert.equal(q.balanco.mortes, 0, alvo); assert.ok(q.balanco.ouro > 150, alvo); }
});

test('mundo aberto: há vida fora das regiões e perto da vila nada ataca primeiro', () => {
  const { mundo } = novoMundo(), fora = mundo.criaturas.filter(c => !mundo.mapa.lugarEm(c.origemX, c.origemY)); assert.ok(fora.length >= 50);
  for (const c of fora) if (Math.hypot(c.origemX - 80, c.origemY - 80) < 42) assert.ok(!CRIATURAS[c.tipo].agressivo, c.tipo);
  for (const c of mundo.criaturas) assert.ok(mundo.mapa.caminho(80, 82, c.origemX, c.origemY, 1), `${c.tipo} fora de alcance`);
});
