import { test } from 'node:test';
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdtempSync, readFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { novoMundo, plano, ultimo } from './ajuda.ts';
import { Banco } from '../src/banco.ts';
import { CONQUISTAS, POR_ID, REGIOES_1 } from '../src/conquistas.ts';
import { CONFIANCA, CRIATURAS, ITENS, RECEITAS, xpDoNivel, type Pericia } from '../src/conteudo.ts';
import { contarOcorrencias, fonteDoBanco, lerFase, type ResultadoOcorrencia } from '../src/feitos.ts';
import { LUGARES } from '../src/mapa.ts';
import { Moradores } from '../src/moradores.ts';
import type { Criatura, Jogador, Mundo } from '../src/mundo.ts';

const total = (p: Jogador, k: string) => (p.d.feitos?.n[k] ?? [0, 0, 0, 0]).reduce((s, v) => s + v, 0);
const linhas = (b: Banco, conta?: number) => b.db.prepare('SELECT * FROM conquistas WHERE ? IS NULL OR conta = ? ORDER BY id').all(conta ?? null, conta ?? null) as unknown as { conta: number; id: string; em: number; modo: string; origem: string; visto_em: number | null }[];
const ids = (b: Banco, p: Jogador) => linhas(b, p.d.id).map(l => l.id);
const forte = (mundo: Mundo, p: Jogador, nv = 40) => { p.d.xp.combate = xpDoNivel(nv); p.d.equipado = { arma: 'espada_estelar', armadura: 'cota_estelar' }; p.d.vida = mundo.vidaMaxima(p); };
const perto = (p: Jogador, o: { x: number; y: number }) => { p.x = p.d.x = o.x; p.y = p.d.y = o.y; };
/** Falta só `resta` para a meta: o resto entra pronto, no comando que se quiser. */
const quase = (p: Jogador, chave: string, n: number, modo = 0) => { const c: [number, number, number, number] = [0, 0, 0, 0]; c[modo] = n; p.d.feitos!.n[chave] = c; };
/** Um golpe com o mesmo caminho do jogo, mas de dano escolhido. */
const golpe = (mundo: Mundo, p: Jogador, c: Criatura, dano: number) => {
  c.vida -= dano; c.danos.set(p.d.id, (c.danos.get(p.d.id) ?? 0) + dano); (mundo as any).abrirLuta(c); mundo.feitos!.feriu(p, c, dano); if (c.vida <= 0) (mundo as any).abater(c);
};
const criatura = (mundo: Mundo, tipo: string) => { const c = mundo.criaturas.find(q => q.tipo === tipo && !q.renasceEm)!; assert.ok(c, tipo); return c; };
const calado = <T>(f: () => T): [T, unknown[]] => { const e = console.error, w = console.warn, l: unknown[] = []; console.error = console.warn = (...a: unknown[]) => { l.push(a[0]); }; try { return [f(), l]; } finally { console.error = e; console.warn = w; } };

test('chave de ativação: desligado por padrão e valor estranho não passa em silêncio', () => {
  assert.equal(lerFase(undefined), null); assert.equal(lerFase(''), null); assert.equal(lerFase('0'), null); assert.equal(lerFase('contar'), 'contar'); assert.equal(lerFase('1'), 'mostrar'); assert.throws(() => lerFase('sim'), /CONQUISTAS/);
});
test('desligado: nem tabela, nem contador, nem campo no perfil', () => {
  const { banco, mundo, jogador, avancar } = novoMundo(), p = jogador('Ana'); mundo.conectar(p);
  mundo.iniciarPlano(p, plano([{ acao: 'coletar', alvo: 'pinheiro', quantidade: 2 }]), 'humano'); avancar(90, () => !p.d.plano);
  assert.equal(mundo.feitos, null); assert.equal(p.d.feitos, undefined); assert.ok(!('conquistas' in mundo.perfil('Ana')!));
  assert.equal((banco.db.prepare("SELECT COUNT(*) n FROM sqlite_master WHERE name = 'conquistas'").get() as { n: number }).n, 0); assert.equal(banco.ler('conquistas'), null);
});
test('contagem silenciosa: conta e mede o ritmo, sem gravar conquista nem avisar', () => {
  const { banco, mundo, jogador, avancar } = novoMundo(7, { conquistas: 'contar' }), p = jogador('Ana'); mundo.conectar(p); avancar(1); quase(p, 'coleta:pinheiro', 2999);
  mundo.iniciarPlano(p, plano([{ acao: 'coletar', alvo: 'pinheiro', quantidade: 4 }]), 'agente'); avancar(120, () => !p.d.plano);
  assert.equal(total(p, 'coleta:pinheiro'), 3003); assert.equal(total(p, 'acao:pinheiro'), 4); assert.deepEqual(linhas(banco), []); assert.ok(!p.eventos.some(e => e.tipo.startsWith('conquista'))); assert.ok(!('conquistas' in mundo.perfil('Ana')!));
  const [q, s] = p.d.feitos!.ritmo!['coleta:pinheiro']; assert.equal(q, 3, 'intervalos entre quatro coletas'); assert.ok(s > 3 && s < 60, String(s));
  assert.equal(mundo.feitos!.inicio.publicado, null);
});
test('publicar depois da contagem: reconhece o que foi contado, com a data da publicação e sem repetir', () => {
  const a = novoMundo(7, { conquistas: 'contar' }), p = a.jogador('Ana'); a.mundo.conectar(p); a.avancar(1); quase(p, 'coleta:pinheiro', 15_000, 2); a.mundo.salvarTudo();
  const b = novoMundo(7, { conquistas: 'mostrar', banco: a.banco }), q = b.mundo.entrar(p.d.id)!; b.mundo.conectar(q); b.avancar(5);
  assert.deepEqual(linhas(a.banco).map(l => [l.id, l.modo, l.origem, l.em]), [['coleta_pinheiro_1', 'a', 'jogo', b.mundo.feitos!.inicio.publicado], ['coleta_pinheiro_2', 'a', 'jogo', b.mundo.feitos!.inicio.publicado]]);
  const avisos = q.eventos.filter(e => e.tipo === 'conquista'); assert.equal(avisos.length, 1, 'um aviso só'); assert.match(avisos[0].texto, /2 conquistas novas/);
});

test('coleta: conta quem tira da natureza; compra, encomenda, chão e cofre não contam', () => {
  const { banco, mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), a = jogador('Ana'), b = jogador('Bia'); mundo.conectar(a); mundo.conectar(b); avancar(1); quase(a, 'coleta:pinheiro', 2998); quase(b, 'coleta:pinheiro', 2999);
  mundo.iniciarPlano(a, plano([{ acao: 'coletar', alvo: 'pinheiro', quantidade: 2 }]), 'humano'); avancar(90, () => !a.d.plano);
  assert.equal(total(a, 'coleta:pinheiro'), 3000); assert.deepEqual(ids(banco, a), ['coleta_pinheiro_1']); assert.equal(linhas(banco, a.d.id)[0].modo, 'h'); assert.match(ultimo(a, 'conquista')!, /Conquista comum: Cheiro de resina/);
  const item = Object.keys(a.d.mochila).find(k => k.startsWith('madeira'))!; assert.ok(item); a.d.mochila[item] = 50; b.d.ouro = 9999; perto(a, mundo.mapa.nascimento);
  const o = mundo.mercado.anunciar(a, item, 20, 10); assert.ok(o.ok, JSON.stringify(o)); assert.ok(mundo.mercado.fechar(b, o.valor!.id!, 20).ok); b.d.mochila[item] = 20;
  assert.ok(mundo.largarItem(b, item, 10).ok); avancar(2); (mundo as any).recolher(b, true); avancar(1);
  assert.equal(total(b, 'coleta:pinheiro'), 2999); assert.deepEqual(ids(banco, b), []);
});
test('coleta com a mochila cheia: o que cai no chão conta uma vez, na coleta, e não de novo ao recolher', () => {
  const { mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), p = jogador('Ana'); mundo.conectar(p); const r = [...mundo.recursos.values()].find(q => q.tipo === 'pinheiro')!;
  mundo.feitos!.coletou(p, 'pinheiro', 1, r); (mundo as any).receberOuDeixar(p, 'madeira', 1, p); avancar(1); (mundo as any).recolher(p, true); avancar(1); assert.equal(total(p, 'coleta:pinheiro'), 1);
});
test('ofício: conta quem fabrica; produto comprado ou ganho não conta', () => {
  const { banco, mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), p = jogador('Ana'), b = jogador('Bia'); mundo.conectar(p); mundo.conectar(b); avancar(1); quase(p, 'feito:lambari_assado', 1198); quase(b, 'feito:lambari_assado', 1199);
  p.d.mochila = { ...RECEITAS.lambari_assado.ingredientes }; for (const k in p.d.mochila) p.d.mochila[k] *= 2; p.d.ouro = 500;
  mundo.iniciarPlano(p, plano([{ acao: 'fabricar', item: 'lambari_assado', quantidade: 2 }]), 'agente'); avancar(120, () => !p.d.plano);
  assert.equal(total(p, 'feito:lambari_assado'), 1200, ultimo(p, 'plano')); assert.ok(ids(banco, p).includes('oficio_lambari_assado_1')); assert.equal(linhas(banco, p.d.id).find(l => l.id === 'oficio_lambari_assado_1')!.modo, 'h', 'quem fez 1198 de 1200 foi a pessoa');
  b.d.ouro = 9999; const o = mundo.mercado.anunciar(p, 'lambari_assado', 2, 9); assert.ok(o.ok); assert.ok(mundo.mercado.fechar(b, o.valor!.id!, 2).ok); avancar(1); assert.equal(total(b, 'feito:lambari_assado'), 1199);
});
test('livro de receitas: precisa de todas; faltando uma, não vem', () => {
  const { banco, mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), p = jogador('Ana'); mundo.conectar(p); avancar(1); const l = POR_ID.get('oficio_livro_1')!.partes.map(q => q.chaves[0].slice(6));
  for (const k of l.slice(1)) for (let n = 0; n < 3; n++) mundo.feitos!.fabricou(p, k); avancar(1); assert.ok(!ids(banco, p).includes('oficio_livro_1')); mundo.feitos!.fabricou(p, l[0]); avancar(1); assert.ok(ids(banco, p).includes('oficio_livro_1'));
});

test('caça de verdade: o golpe do jogo conta o abate e o modo de quem comandava', () => {
  const { banco, mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), p = jogador('Ana'); mundo.conectar(p); avancar(1); forte(mundo, p); quase(p, 'abate:rato', 1998, 1);
  mundo.iniciarPlano(p, plano([{ acao: 'cacar', alvo: 'rato', quantidade: 2 }]), 'humano'); avancar(120, () => !p.d.plano);
  assert.deepEqual(p.d.feitos!.n['abate:rato'], [0, 2000, 0, 0], ultimo(p, 'plano')); assert.equal(linhas(banco, p.d.id).find(l => l.id === 'caca_rato_1')!.modo, 'r');
});
test('carona: menos de 10% da vida não vale, no grupo ou fora dele; exatamente 10% vale', () => {
  const { mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), [a, b, c, d] = ['Ana', 'Bia', 'Caio', 'Davi'].map(jogador); for (const p of [a, b, c, d]) mundo.conectar(p); avancar(1);
  assert.ok(mundo.grupos.convidar(a, 'Bia').ok); assert.ok(mundo.grupos.responder(b, true).ok); const u = criatura(mundo, 'urso'), v = CRIATURAS.urso.vida; assert.equal(v % 10, 0, 'o teste do limite pede vida múltipla de 10'); for (const p of [a, b, c, d]) perto(p, u);
  golpe(mundo, b, u, v / 10 - 1); golpe(mundo, c, u, v / 10); golpe(mundo, a, u, u.vida);
  assert.equal(total(a, 'abate:urso'), 1); assert.equal(total(b, 'abate:urso'), 0, 'carregado pelo grupo'); assert.equal(total(c, 'abate:urso'), 1, 'fora do grupo e com 10%'); assert.equal(total(d, 'abate:urso'), 0, 'só assistiu'); assert.equal(b.balanco.abates.urso, 1, 'o prêmio do grupo continua como era');
});
test('grupo de três com parte igual: os três contam', () => {
  const { mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), l = ['Ana', 'Bia', 'Caio'].map(jogador); for (const p of l) mundo.conectar(p); avancar(1); const u = criatura(mundo, 'golem'), v = CRIATURAS.golem.vida; for (const p of l.slice(1)) golpe(mundo, p, u, Math.floor(v / 3)); golpe(mundo, l[0], u, u.vida); for (const p of l) assert.equal(total(p, 'abate:golem'), 1);
});
test('chefe: 5% da vida, primeira vitória, sem cair, e quem caiu fica sem a de pé', () => {
  const { banco, mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), [a, b, c] = ['Ana', 'Bia', 'Caio'].map(jogador); for (const p of [a, b, c]) mundo.conectar(p); avancar(1);
  const g = criatura(mundo, 'guardiao'), v = CRIATURAS.guardiao.vida; for (const p of [a, b, c]) perto(p, g);
  golpe(mundo, b, g, Math.ceil(v * 0.2)); (mundo as any).derrubar(b, 'guardiao'); golpe(mundo, c, g, Math.ceil(v * 0.05) - 1); golpe(mundo, a, g, g.vida); avancar(1);
  assert.deepEqual(ids(banco, a), ['chefe_guardiao_1', 'chefe_guardiao_de_pe']); assert.deepEqual(ids(banco, b), ['chefe_guardiao_1']); assert.deepEqual(ids(banco, c), []);
});
test('chefe: a queda de uma luta não pesa na seguinte, e uma luta partida por reinício não afirma "sem cair"', () => {
  const { mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), a = jogador('Ana'); mundo.conectar(a); avancar(1); const g = criatura(mundo, 'guardiao'), v = CRIATURAS.guardiao.vida; perto(a, g);
  golpe(mundo, a, g, 10); (mundo as any).derrubar(a, 'guardiao'); (mundo as any).acalmar(g); g.vida = v; g.danos.clear(); mundo.agora += 1000; a.renasceEm = 0; perto(a, g); golpe(mundo, a, g, v); assert.equal(total(a, 'de_pe:guardiao'), 1);
  const s = criatura(mundo, 'soberano'); s.danos.set(a.d.id, 100); s.vida -= 100; golpe(mundo, a, s, s.vida); assert.equal(total(a, 'vitoria:soberano'), 1); assert.equal(total(a, 'de_pe:soberano'), 0);
});
test('luta decidida depois que a pessoa saiu do vale: conta no personagem salvo', () => {
  const { banco, mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), a = jogador('Ana'), b = jogador('Bia'); mundo.conectar(a); mundo.conectar(b); avancar(1); quase(b, 'abate:urso', 299); banco.salvar(b.d);
  const u = criatura(mundo, 'urso'), v = CRIATURAS.urso.vida; perto(a, u); golpe(mundo, b, u, Math.ceil(v / 2)); banco.salvar(b.d); (mundo as any).tirar(b); mundo.jogadores.delete(b.d.id); golpe(mundo, a, u, u.vida); avancar(1);
  assert.equal(banco.carregar(b.d.id)!.feitos!.n['abate:urso'].reduce((s, x) => s + x, 0), 300); assert.ok(ids(banco, b).includes('caca_urso_1'));
});
test('modo de um abate: quem trocou de comando no meio fica com misto', () => {
  const { mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), p = jogador('Ana'); mundo.conectar(p); avancar(1); const u = criatura(mundo, 'urso'); golpe(mundo, p, u, Math.ceil(CRIATURAS.urso.vida / 2)); mundo.iniciarPlano(p, plano([{ acao: 'esperar', segundos: 60 }]), 'agente'); assert.equal(mundo.controle(p), 'a'); golpe(mundo, p, u, u.vida); assert.deepEqual(p.d.feitos!.n['abate:urso'], [0, 0, 0, 1]);
});

test('lugares: visitar o mesmo não soma como outro, e passar correndo não basta', () => {
  const { banco, mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), p = jogador('Ana'); mundo.conectar(p); avancar(1);
  for (let n = 0; n < 300; n++) mundo.feitos!.permaneceu(p); assert.equal(total(p, 'lugar:vila'), 120, 'para no limite'); avancar(1); assert.deepEqual(ids(banco, p), []);
  const todos = LUGARES.filter(l => l.id !== 'vila'); for (const l of todos) { perto(p, l); for (let n = 0; n < (l === todos.at(-1) ? 119 : 125); n++) mundo.feitos!.permaneceu(p); }
  avancar(0.1); assert.ok(!ids(banco, p).includes('lugares_1'), '119 segundos não bastam'); perto(p, todos.at(-1)!); mundo.feitos!.permaneceu(p); avancar(0.1); assert.ok(ids(banco, p).includes('lugares_1'));
});
test('lugares: quem está caído não acumula permanência', () => {
  const { mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), p = jogador('Ana'); mundo.conectar(p); avancar(5); const antes = total(p, 'lugar:vila'); assert.ok(antes >= 3 && antes <= 6, String(antes)); (mundo as any).derrubar(p, 'rato'); avancar(3); assert.equal(total(p, 'lugar:vila'), antes);
});
test('quadrantes: ir e voltar no mesmo não soma; andar de verdade soma; registro sobrevive ao salvar', () => {
  const { banco, mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), p = jogador('Ana'); mundo.conectar(p);
  for (let n = 0; n < 10; n++) { perto(p, { x: 80, y: 80 }); mundo.feitos!.pisou(p); perto(p, { x: 90, y: 80 }); mundo.feitos!.pisou(p); } assert.equal(total(p, 'quadrante'), 2);
  banco.salvar(p.d); assert.equal(banco.carregar(p.d.id)!.feitos!.quadrantes, p.d.feitos!.quadrantes); const antes = total(p, 'quadrante'); perto(p, mundo.mapa.nascimento); mundo.iniciarPlano(p, plano([{ acao: 'ir', alvo: 'pinheiral' }]), 'humano'); avancar(60, () => !p.d.plano); assert.ok(total(p, 'quadrante') > antes + 2);
});
test('raízes: coleta e caça na região contam; compra e trabalho fora dela não', () => {
  const { mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), p = jogador('Ana'); mundo.conectar(p); avancar(1); const l = LUGARES.find(q => q.id === 'prado')!; mundo.feitos!.coletou(p, 'erva_sol', 1, l); mundo.feitos!.coletou(p, 'erva_sol', 1, mundo.mapa.nascimento); assert.equal(total(p, 'regiao:prado'), 1); assert.equal(REGIOES_1.reduce((s, r) => s + total(p, 'regiao:' + r), 0), 1);
});

test('retroativo: níveis, contratos, capítulos e confiança antigos valem; coletas, abates e visitas antigos não', () => {
  const a = novoMundo(), p = a.jogador('Ana'); for (const k of Object.keys(p.d.xp) as Pericia[]) p.d.xp[k] = xpDoNivel(25);
  p.d.historia = { ...p.d.historia!, contratos: 80, itens: { madeira: 99_999 }, abates: { rato: 99_999, guardiao: 50 } }; p.d.quadros!.vila.missao = 3; p.d.quadros!.vila.confianca = CONFIANCA.at(-1)!.pontos; a.mundo.salvarTudo();
  const b = novoMundo(7, { conquistas: 'mostrar', banco: a.banco }), q = b.mundo.entrar(p.d.id)!; b.mundo.conectar(q); b.avancar(1); const l = linhas(a.banco, p.d.id);
  assert.deepEqual(l.map(x => x.id), ['casa_1', 'contratos_1', 'contratos_2', ...['coleta', 'combate', 'corte', 'mineracao', 'oficio', 'pesca'].flatMap(k => [`nivel_${k}_1`, `nivel_${k}_2`]), 'patente_1'].sort());
  assert.ok(l.every(x => x.origem === 'retroativa' && x.modo === 's' && x.em === b.mundo.feitos!.inicio.publicado)); assert.equal(total(q, 'abate:rato'), 0); assert.equal(q.d.historia!.abates.rato, 99_999, 'o histórico antigo fica como estava');
  assert.equal(q.eventos.filter(e => e.tipo === 'conquista').length, 1); const ouro = q.d.ouro, xp = JSON.stringify(q.d.xp); b.avancar(2); assert.equal(q.d.ouro, ouro); assert.equal(JSON.stringify(q.d.xp), xp);
});
test('contratos e capítulos: a entrega real conta uma vez, com o tamanho certo', () => {
  const { mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), p = jogador('Ana'); mundo.conectar(p); avancar(1); const antes = p.d.historia!.contratos;
  for (const [id, tamanho] of [[900, 2], [901, 0]]) p.d.contratos.push({ id, quadro: 'vila', tamanho, tipo: 'entregar', alvo: 'lambari', quantidade: 5, feito: 0, ouro: 40, xp: 20, pericia: 'pesca', aceito: true } as never);
  p.d.mochila = { lambari: 10 }; const e = mundo.contratos.encarregado('vila'); perto(p, { x: e.x, y: e.y + 1 }); assert.equal(mundo.contratos.entregar(p, 'vila'), 2); assert.equal(mundo.contratos.entregar(p, 'vila'), 0);
  assert.equal(total(p, 'contrato'), 2); assert.equal(total(p, 'contrato:folego'), 1); assert.equal(p.d.historia!.contratos, antes + 2);
});
test('nível: vem na hora em que sobe, com o modo da experiência', () => {
  const { banco, mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), p = jogador('Ana'); mundo.conectar(p); avancar(1); mundo.iniciarPlano(p, plano([{ acao: 'esperar', segundos: 60 }]), 'agente'); mundo.ganharXp(p, 'pesca', xpDoNivel(15)); avancar(0.1); assert.deepEqual(linhas(banco, p.d.id).map(l => [l.id, l.modo, l.origem]), [['nivel_pesca_1', 'a', 'jogo']]);
});

test('idempotência: reconectar, repetir a conferência e reiniciar não duplicam nem avisam de novo', () => {
  const a = novoMundo(7, { conquistas: 'mostrar' }), p = a.jogador('Ana'); a.mundo.conectar(p); a.avancar(1); quase(p, 'coleta:cobre', 2999); a.mundo.feitos!.coletou(p, 'cobre', 1, p); a.mundo.feitos!.coletou(p, 'cobre', 1, p); a.avancar(1); const em = linhas(a.banco)[0].em; assert.equal(linhas(a.banco).length, 1);
  for (let n = 0; n < 3; n++) { a.mundo.desconectar(p); a.avancar(1); a.mundo.entrar(p.d.id); a.mundo.conectar(p); a.avancar(1); } a.mundo.salvarTudo();
  const b = novoMundo(8, { conquistas: 'mostrar', banco: a.banco }); b.mundo.agora += 9e6; const q = b.mundo.entrar(p.d.id)!; b.mundo.conectar(q); b.avancar(2); b.mundo.feitos!.coletou(q, 'cobre', 1, q); b.avancar(1);
  assert.deepEqual(linhas(a.banco).map(l => l.em), [em]); assert.equal(q.eventos.filter(e => e.tipo === 'conquista').length, 0); assert.equal(p.eventos.filter(e => e.tipo === 'conquista').length, 1);
});
test('falha ao gravar: o jogo segue, nada fica pela metade e a conquista vem na próxima tentativa', () => {
  const { banco, mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), p = jogador('Ana'); mundo.conectar(p); avancar(1); quase(p, 'coleta:cobre', 2999); const salvar = banco.salvar.bind(banco); let falhar = true; banco.salvar = d => { if (falhar) throw new Error('disco cheio'); salvar(d); };
  const [, erros] = calado(() => { mundo.feitos!.coletou(p, 'cobre', 1, p); avancar(2); }); assert.equal(erros.length, 1, 'um registro só, não um por tick'); assert.equal(mundo.falhas, 0); assert.deepEqual(linhas(banco), []); assert.ok(!p.eventos.some(e => e.tipo === 'conquista'), 'não avisa o que não gravou');
  falhar = false; avancar(6); assert.deepEqual(ids(banco, p), ['coleta_cobre_1']); assert.equal(p.eventos.filter(e => e.tipo === 'conquista').length, 1);
});
test('queda do servidor: contador e conquista voltam juntos ao último ponto salvo, e a que faltou gravar vem ao entrar', () => {
  const dir = mkdtempSync(join(tmpdir(), 'vale-')), arq = join(dir, 'vale.db');
  try {
    let banco = new Banco(arq); const a = novoMundo(7, { conquistas: 'mostrar', banco }), p = a.jogador('Ana'); a.mundo.conectar(p); a.avancar(1); quase(p, 'coleta:cobre', 2998); a.mundo.salvarTudo();
    a.mundo.feitos!.coletou(p, 'cobre', 1, p); banco.fechar(); // cai sem salvar: 2999 se perde
    banco = new Banco(arq); const b = novoMundo(7, { conquistas: 'mostrar', banco }), q = b.mundo.entrar(p.d.id)!; b.mundo.conectar(q); b.avancar(1); assert.equal(total(q, 'coleta:cobre'), 2998); assert.deepEqual(linhas(banco), []);
    b.mundo.feitos!.coletou(q, 'cobre', 2, q); banco.salvar(q.d); banco.fechar(); // salvou o personagem e caiu antes do fim do tick
    banco = new Banco(arq); const c = novoMundo(7, { conquistas: 'mostrar', banco }), r = c.mundo.entrar(p.d.id)!; c.mundo.conectar(r); c.avancar(1); assert.deepEqual(ids(banco, r), ['coleta_cobre_1']); assert.equal(total(r, 'coleta:cobre'), 3000); banco.fechar();
  } finally { rmSync(dir, { recursive: true, force: true }); }
});
test('histórico: salvar, voltar para o jogo sem conquistas e ligar de novo não apaga nada', () => {
  const a = novoMundo(7, { conquistas: 'mostrar' }), p = a.jogador('Ana'); a.mundo.conectar(p); a.avancar(1); quase(p, 'coleta:cobre', 3000); a.mundo.feitos!.coletou(p, 'cobre', 1, p); a.avancar(1); a.mundo.salvarTudo();
  const b = novoMundo(7, { banco: a.banco }), q = b.mundo.entrar(p.d.id)!; b.mundo.conectar(q); b.avancar(20); b.mundo.salvarTudo(); assert.equal(total(q, 'coleta:cobre'), 3001, 'os contadores passam intactos'); assert.equal(linhas(a.banco).length, 1);
  const c = novoMundo(7, { conquistas: 'mostrar', banco: a.banco }), r = c.mundo.entrar(p.d.id)!; c.mundo.conectar(r); c.avancar(1); assert.equal(linhas(a.banco).length, 1); assert.equal(c.mundo.feitos!.pessoal(r).total, 1); assert.equal(a.banco.db.prepare('PRAGMA foreign_key_check').all().length, 0);
});
test('registro corrompido: sai só o contador ruim; ilegível recomeça sem derrubar a entrada', () => {
  const { banco, mundo, jogador } = novoMundo(7, { conquistas: 'mostrar' }), d = structuredClone(jogador('Ana').d) as any; mundo.jogadores.clear(); d.feitos = { v: 1, desde: 1, base: {}, n: { 'coleta:cobre': [5, 0, 0, 0], 'coleta:ferro': [NaN, 0, 0, 0], 'abate:rato': [-1, 0, 0, 0], 'abate:lobo': 'x' } }; banco.salvar(d);
  const [p, avisos] = calado(() => mundo.entrar(d.id)!); assert.deepEqual(Object.keys(p.d.feitos!.n), ['coleta:cobre']); assert.equal(avisos.length, 3); mundo.jogadores.clear(); d.feitos = { v: 9 }; banco.salvar(d); const [q] = calado(() => mundo.entrar(d.id)!); assert.equal(q.d.feitos!.v, 1); assert.deepEqual(q.d.feitos!.n, {});
});
test('conquista com meta trocada depois de publicada: suspensa para novos e intacta para quem tem', () => {
  const a = novoMundo(7, { conquistas: 'mostrar' }), p = a.jogador('Ana'), n = a.jogador('Bia'); for (const x of [p, n]) a.mundo.conectar(x); a.avancar(1); quase(p, 'coleta:cobre', 3000); a.mundo.feitos!.coletou(p, 'cobre', 1, p); a.avancar(1); a.mundo.salvarTudo(); const c = POR_ID.get('coleta_cobre_1')!; c.partes[0].meta = 10;
  try { const [b, erros] = calado(() => novoMundo(7, { conquistas: 'mostrar', banco: a.banco })); assert.match(String(erros[0]), /coleta_cobre_1/); const q = b.mundo.entrar(n.d.id)!; b.mundo.conectar(q); b.avancar(1); b.mundo.feitos!.coletou(q, 'cobre', 50, q); b.avancar(1); assert.deepEqual(ids(a.banco, q), []); assert.equal(linhas(a.banco, p.d.id).length, 1); } finally { c.partes[0].meta = 3000; }
});
test('aposentada: quem tem mantém no perfil e na contagem, e ninguém novo recebe', () => {
  const a = novoMundo(7, { conquistas: 'mostrar' }), p = a.jogador('Ana'), n = a.jogador('Bia'); for (const x of [p, n]) a.mundo.conectar(x); a.avancar(1); quase(p, 'coleta:cobre', 3000); a.mundo.feitos!.coletou(p, 'cobre', 1, p); a.avancar(1); a.mundo.salvarTudo(); const c = POR_ID.get('coleta_cobre_1')!; c.situacao = 'aposentada';
  try { const b = novoMundo(7, { conquistas: 'mostrar', banco: a.banco }), q = b.mundo.entrar(p.d.id)!, r = b.mundo.entrar(n.d.id)!; b.mundo.conectar(q); b.mundo.conectar(r); b.avancar(1); quase(r, 'coleta:cobre', 3000); b.mundo.feitos!.coletou(r, 'cobre', 1, r); b.avancar(1); assert.deepEqual(ids(a.banco, r), []); assert.equal(b.mundo.feitos!.pessoal(q).total, 1); assert.equal(b.mundo.feitos!.catalogo().total, 169); assert.equal(b.mundo.feitos!.ranking({}).linhas[0].total, 1); } finally { c.situacao = 'ativa'; }
});
test('moradores do vale: não contam, não recebem e não entram no ranking', () => {
  const { banco, mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), m = new Moradores(mundo, banco, 3); for (let n = 0; n < 45; n++) { m.pensar(); avancar(2); } m.pensar(); const gente = [...mundo.jogadores.values()].filter(p => mundo.moradores.has(p.d.id)); assert.equal(gente.length, 3);
  for (const p of gente) { assert.equal(p.d.feitos, undefined); mundo.feitos!.coletou(p, 'cobre', 99_999, p); golpe(mundo, p, criatura(mundo, 'urso'), CRIATURAS.urso.vida); } avancar(1); assert.deepEqual(linhas(banco), []); assert.ok(jogador('Ana')); assert.equal(mundo.feitos!.ranking({}).total, 0); assert.ok(!('conquistas' in mundo.perfil(gente[0].d.nome)!));
});

test('eventos: sem resultado não há crédito; vitória elegível conta uma vez, repetida ou depois de reiniciar', () => {
  const { banco, mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), a = jogador('Ana'), b = jogador('Bia'); mundo.conectar(a); mundo.conectar(b); avancar(1); const f = mundo.feitos!; assert.ok(!f.catalogo().conquistas.some(c => c.familia === 'eventos'), 'ocultas até ligar'); f.ligarOcorrencias(fonteDoBanco(banco.db), ['eventos']); avancar(1); assert.deepEqual(linhas(banco), []); assert.equal(f.catalogo().total, 176);
  const oc = (id: string, estado: string, fim: number | null) => banco.gravarOcorrencia({ id, modelo: 'lobo_alfa', categoria: 'minichefe', inicio: 1, fim, estado, fase: 1, semana: 0, salvo: 1, dados: '{}' }), pa = (ocorrencia: string, conta: number, elegivel: number, modos: string) => banco.registrarParticipacao({ ocorrencia, conta, nivel: 10, contribuicao: 1, desempenho: 1, modo: 'h', modos, mortes: 0, elegivel, pontos: 0 });
  oc('o1', 'concluida', 2); oc('o2', 'fracassada', 2); oc('o3', 'ativa', null); pa('o1', a.d.id, 1, '{"h":95,"a":5}'); pa('o1', b.d.id, 0, '{"h":3}'); pa('o2', b.d.id, 1, '{"h":300}'); pa('o3', b.d.id, 1, 'lixo');
  for (let n = 0; n < 4; n++) { f.aoConcluir(a.d.id); f.aoConcluir(b.d.id); avancar(1); } assert.deepEqual(linhas(banco).map(l => [l.conta, l.id, l.modo]), [[a.d.id, 'evento_lobo_alfa_1', 'h']]); assert.equal(f.progresso(a.d, POR_ID.get('evento_lobo_alfa_2')!).valores[0], 1); assert.equal(total(a, 'abate:lobo'), 0);
  mundo.salvarTudo(); const c = novoMundo(7, { conquistas: 'mostrar', banco }); c.mundo.feitos!.ligarOcorrencias(fonteDoBanco(banco.db), ['eventos']); const q = c.mundo.entrar(a.d.id)!; c.mundo.conectar(q); c.avancar(1); assert.equal(linhas(banco).length, 1); assert.equal(c.mundo.feitos!.progresso(q.d, POR_ID.get('evento_lobo_alfa_2')!).valores[0], 1);
  const d = novoMundo(7, { conquistas: 'mostrar', banco }), s = d.mundo.entrar(a.d.id)!; d.mundo.conectar(s); d.avancar(1); assert.equal(d.mundo.feitos!.pessoal(s).total, 1, 'com os eventos desligados, a obtida continua no perfil');
});
test('evento: criatura marcada não dá abate comum', () => { const { mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), p = jogador('Ana'); mundo.conectar(p); avancar(1); const u = criatura(mundo, 'lobo') as Criatura & { evento?: string }; u.evento = 'o1'; golpe(mundo, p, u, u.vida); assert.equal(total(p, 'abate:lobo'), 0); });
test('masmorra: tentativa é marca, a primeira conclusão é rara, até 2 por dia, e repetir a mesma não soma', () => {
  const dia = 86_400_000, r = (o: string, em: number, venceu = true, elegivel = true): ResultadoOcorrencia => ({ ocorrencia: o, modelo: 'covil_raizes', categoria: 'masmorra', conta: 1, em, elegivel, venceu, modos: { r: 10 } }), l = [r('a', 1), r('a', 1), r('b', 2), r('c', 3), r('d', dia + 1), r('e', dia + 2, false), r('f', dia + 3, true, false)], n = contarOcorrencias(l);
  assert.deepEqual(n['masmorra:covil_raizes'], [0, 3, 0, 0]); assert.deepEqual(n['tentativa:covil_raizes'], [0, 5, 0, 0]);
  const { banco, mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), p = jogador('Ana'); mundo.conectar(p); let lista = [r('x', 1, false)]; mundo.feitos!.ligarOcorrencias({ de: () => lista }, ['masmorras']); avancar(1); assert.deepEqual(ids(banco, p), ['masmorra_covil_raizes_tentativa']); assert.equal(mundo.feitos!.pessoal(p).total, 0); assert.equal(mundo.feitos!.pessoal(p).pontos, 0); assert.equal(mundo.feitos!.ranking({}).total, 0);
  lista = [...lista, r('y', 2)]; mundo.feitos!.aoConcluir(p.d.id); avancar(6); assert.equal(mundo.feitos!.pessoal(p).pontos, 35);
});

test('enfeites e vistas: só o que a pessoa tem, sem nenhum efeito no jogo', () => {
  const { mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), p = jogador('Ana'), f = mundo.feitos!; mundo.conectar(p); avancar(1); quase(p, 'coleta:cobre', 60_000); f.coletou(p, 'cobre', 1, p); const xp = JSON.stringify(p.d.xp), ouro = p.d.ouro, mochila = JSON.stringify(p.d.mochila), at = mundo.ataque(p), df = mundo.defesa(p); mundo.tick(mundo.agora + 50); assert.equal(mundo.efeitos.filter(e => e.f.k === 'conquista').length, 1, 'efeito só na épica, uma vez');
  assert.ok(!f.enfeitar(p, { destaque: ['coleta_ferro_1'] }).ok); assert.ok(!f.enfeitar(p, { destaque: ['coleta_cobre_1', 'coleta_cobre_1'] }).ok); assert.ok(!f.enfeitar(p, { titulo: 'coleta_cobre_1' }).ok); assert.ok(f.enfeitar(p, { destaque: ['coleta_cobre_3'], titulo: 'coleta_cobre_3' }).ok);
  assert.deepEqual([JSON.stringify(p.d.xp), p.d.ouro, JSON.stringify(p.d.mochila), mundo.ataque(p), mundo.defesa(p)], [xp, ouro, mochila, at, df]); const c = mundo.perfil('Ana')!.conquistas!; assert.equal(c.titulo, 'Pedreira acordada'); assert.equal(c.total, 3); assert.equal(c.pontos, 145);
  assert.equal(f.pessoal(p).novas, 3); f.marcarVistas(p); assert.equal(f.pessoal(p).novas, 0); assert.ok(f.enfeitar(p, { titulo: null }).ok); assert.equal(mundo.perfil('Ana')!.conquistas!.titulo, null);
});
test('progresso: avisa em 50% e 90% das raras e épicas, uma vez cada', () => {
  const { mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), p = jogador('Ana'), f = mundo.feitos!; mundo.conectar(p); avancar(1); for (let n = 0; n < 150; n++) f.coletou(p, 'cobre', 100, p); avancar(1); assert.deepEqual(p.eventos.filter(e => e.tipo === 'conquista_progresso').map(e => e.texto), ['Veio aberto: 50% do caminho.', 'Veio aberto: 90% do caminho.']);
});
test('todas as 170 são alcançáveis: com os contadores na meta, cada uma vem', () => {
  const { banco, mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), p = jogador('Ana'); mundo.conectar(p); avancar(1); const prova = /^(nivel|soma|capitulo|casa|contrato$)/;
  for (const c of CONQUISTAS.filter(q => !q.requer)) for (const t of c.partes) for (const k of t.chaves) if (!prova.test(k)) quase(p, k, Math.max(t.meta, total(p, k)));
  for (const k of Object.keys(p.d.xp) as Pericia[]) p.d.xp[k] = xpDoNivel(40); p.d.historia!.contratos = 300; for (const [id, q] of Object.entries(p.d.quadros!)) { q.missao = id === 'vila' ? 26 : 0; q.confianca = CONFIANCA.at(-1)!.pontos; }
  for (const id of ['moinho', 'porteira', 'ladeira', 'atalaia', 'pouso', 'salina', 'abrigo']) mundo.contratos.quadro(p, id).confianca = CONFIANCA.at(-1)!.pontos;
  mundo.feitos!.entrou(p); avancar(0.1); const tem = new Set(ids(banco, p)); assert.deepEqual(CONQUISTAS.filter(c => !c.requer && !tem.has(c.id)).map(c => c.id), []); assert.equal(tem.size, 170); assert.equal(mundo.feitos!.pessoal(p).pontos, 8435); assert.ok(ITENS.pao);
});
test('calibração: o script lê a contagem de uma cópia, julga a meta e não altera o arquivo', () => {
  const dir = mkdtempSync(join(tmpdir(), 'vale-')), arq = join(dir, 'copia.db');
  try {
    const banco = new Banco(arq), { mundo, jogador, avancar } = novoMundo(7, { conquistas: 'contar', banco }), p = jogador('Ana'); mundo.conectar(p); avancar(1); p.d.feitos!.ritmo = { 'coleta:pinheiro': [6000, 10_800], 'coleta:cobre': [1000, 10_800], 'abate:rato': [10, 60] }; mundo.salvarTudo(); banco.fechar();
    const antes = readFileSync(arq), r = spawnSync(process.execPath, ['scripts/calibrar-conquistas.ts', arq], { cwd: join(import.meta.dirname, '..'), encoding: 'utf8' }); assert.equal(r.status, 0, r.stderr);
    assert.match(r.stdout, /coleta_pinheiro_1 \| 3000 \| 1,5 \| 1,5 .*dentro da faixa/); assert.match(r.stdout, /coleta_cobre_1 \| 3000 \| 9 \| 1,5 .*puxada/); assert.doesNotMatch(r.stdout, /caca_rato_1/); assert.doesNotMatch(r.stdout, /Ana/); assert.deepEqual(readFileSync(arq), antes);
  } finally { rmSync(dir, { recursive: true, force: true }); }
});
test('evento: criatura fora da tabela comum (como o Lobo Alfa) não quebra golpe, queda nem abate', () => {
  const { mundo, jogador, avancar } = novoMundo(7, { conquistas: 'mostrar' }), p = jogador('Ana'), f = mundo.feitos!; mundo.conectar(p); avancar(1); const c = { ...criatura(mundo, 'lobo'), id: 'e1', tipo: 'lobo_alfa', evento: 'lobo_alfa:1', lutaDesde: mundo.agora, danos: new Map([[p.d.id, 50]]) } as Criatura;
  mundo.criaturas.push(c); try { f.feriu(p, c, 50); f.caiu(p); f.abateu(c); } finally { mundo.criaturas.pop(); } assert.equal(total(p, 'abate:lobo_alfa'), 0);
});
