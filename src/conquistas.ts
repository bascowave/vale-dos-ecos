// Catálogo de conquistas: só dados e contas puras. Quem conta os feitos e grava é feitos.ts.
// Depois de publicada, uma conquista não muda de meta: aposente-a (situacao) e crie outra, com id novo. "Todos" é sempre a lista fechada de uma edição.
import { CRIATURAS, ITENS, PERICIAS, RECURSOS } from './conteudo.ts';
import { LUGARES } from './mapa.ts';

export const RARIDADES = { comum: { nome: 'Comum', pontos: 10 }, rara: { nome: 'Rara', pontos: 35 }, epica: { nome: 'Épica', pontos: 100 } } as const;
export type Raridade = keyof typeof RARIDADES;
export const FAMILIAS = {
  coleta: 'Coleta', caca: 'Caça', chefes: 'Chefes', oficio: 'Ofício', pericias: 'Perícias e patentes', contratos: 'Contratos e histórias', exploracao: 'Exploração', colecoes: 'Coleções', eventos: 'Eventos', masmorras: 'Masmorras',
} as const;
export type Familia = keyof typeof FAMILIAS;
/** O que precisa estar ligado no servidor para a conquista existir para os jogadores. */
export type Requisito = 'eventos' | 'masmorras';
/** Todas as partes precisam chegar à meta. O valor de uma parte é a soma das chaves dela. */
export interface Parte { chaves: string[]; meta: number }
export interface Conquista {
  id: string; familia: Familia; cartao: string; cartaoNome: string; icone: string;
  raridade: Raridade | null; // null: marca, um registro sem raridade, sem pontos e fora da contagem
  edicao: number; nome: string; texto: string; partes: Parte[];
  situacao: 'ativa' | 'aposentada'; requer?: Requisito; titulo?: string; // titulo: o que a épica deixa exibir no perfil
}

const GRAUS: Raridade[] = ['comum', 'rara', 'epica'];
const n = (v: number) => v.toLocaleString('pt-BR');
const minuscula = (s: string) => s.replace(/^./, c => c.toLowerCase());
const uma = (chaves: string[], meta: number): Parte[] => [{ chaves, meta }];
const cada = (chaves: string[], meta: number): Parte[] => chaves.map(c => ({ chaves: [c], meta }));
type Trio<V> = [V, V, V];
type Base = Pick<Conquista, 'familia' | 'cartao' | 'cartaoNome' | 'icone'>;
const criar = (b: Base, sufixo: string | number, raridade: Raridade | null, nome: string, texto: string, partes: Parte[], extra: Partial<Conquista> = {}): Conquista =>
  ({ ...b, id: `${b.cartao}_${sufixo}`, raridade, edicao: 1, nome, texto, partes, situacao: 'ativa', ...(raridade === 'epica' ? { titulo: nome } : {}), ...extra });
const trio = (b: Base, nomes: Trio<string>, metas: Trio<number>, texto: (meta: number) => string, partes: (meta: number) => Parte[], extra?: Partial<Conquista>) =>
  metas.map((m, i) => criar(b, i + 1, GRAUS[i], nomes[i], texto(m), partes(m), extra));

// ===== metas da primeira edição ============================================
// Referências simuladas: comum perto de 1h30 de trabalho dedicado, rara perto de 7h30, épica perto de 30h, no nível do alvo.
type Linha = [metas: Trio<number>, nomes: Trio<string>];
export const COLETA: Record<string, Linha> = {
  pinheiro: [[3000, 15_000, 60_000], ['Cheiro de resina', 'Clareira aberta', 'O Pinheiral lembra']],
  cobre: [[3000, 15_000, 60_000], ['Primeira faísca', 'Veio aberto', 'Pedreira acordada']],
  cardume_lambari: [[3000, 15_000, 60_000], ['Linha na água', 'Margem cheia', 'Espelho sem fundo']],
  erva_sol: [[3000, 15_000, 60_000], ['Punhado de sol', 'Canteiro inteiro', 'Verão guardado']],
  carvalho: [[2000, 10_000, 40_000], ['Casca grossa', 'Cem anéis', 'O bosque cede']],
  ferro: [[2000, 10_000, 40_000], ['Mão calejada', 'Galeria funda', 'Montanha oca']],
  cardume_dourado: [[2000, 10_000, 40_000], ['Brilho no anzol', 'Cardume cercado', 'Rio de ouro']],
  flor_noturna: [[2000, 10_000, 40_000], ['Colheita às escuras', 'Noite em flor', 'O brejo sussurra seu nome']],
  arvore_brasa: [[1500, 7500, 30_000], ['Lenha que não apaga', 'Braseiro', 'Coração de brasa']],
  prata_lua: [[1500, 7500, 30_000], ['Lua na pedra', 'Quarto crescente', 'Lua cheia']],
  cardume_lua: [[2000, 10_000, 40_000], ['Maré baixa', 'Maré alta', 'A lua mordeu a isca']],
  lirio: [[2000, 10_000, 40_000], ['Sal nos dedos', 'Jardim de sal', 'Mar de lírios']],
  arvore_cedro: [[1200, 6000, 24_000], ['Neve nos ombros', 'Mata branca', 'O silêncio dos cedros']],
  estelita: [[1200, 6000, 24_000], ['Caco de estrela', 'Céu minerado', 'Constelação']],
};
export const CACA: Record<string, Linha> = {
  rato: [[2000, 10_000, 40_000], ['Paiol fechado', 'Terror do paiol', 'Nem migalha sobrou']],
  gosma: [[1000, 5000, 20_000], ['Passo pegajoso', 'Fora do compasso', 'O último pulo']],
  lobo: [[800, 4000, 16_000], ['Olhos na trilha', 'Contra a matilha', 'A matilha recua']],
  aranha: [[450, 2250, 9000], ['Fio cortado', 'Estrada limpa', 'Tear vazio']],
  goblin: [[600, 3000, 12_000], ['Briga de acampamento', 'Acampamento em alerta', 'Sem tambores']],
  arqueiro: [[600, 3000, 12_000], ['Flecha desviada', 'Aljava vazia', 'Nenhuma flecha a mais']],
  esqueleto: [[350, 1750, 7000], ['Descanso devido', 'Ronda desfeita', 'Sétima cinza']],
  urso: [[300, 1500, 6000], ['Abraço recusado', 'Senhor da grota', 'Grota sem rugido']],
  rondante: [[300, 1500, 6000], ['Vulto na bruma', 'Bruma rasgada', 'Quem ronda agora']],
  golem: [[250, 1250, 5000], ['Pedra contra pedra', 'Pedreiro ao contrário', 'Expediente encerrado']],
  caranguejo: [[200, 1000, 4000], ['Casca dura', 'Quebra-couraça', 'Costa conquistada']],
  lobo_branco: [[100, 500, 2000], ['Rastro na neve', 'Uivo distante', 'O dono voltou']],
  golem_gelo: [[75, 375, 1500], ['Gelo rachado', 'Degelo', 'Primavera à força']],
};
export const PRODUTOS: Record<string, Linha> = {
  barra_cobre: [[800, 4000, 16_000], ['Forja acesa', 'Rubro constante', 'Rio de cobre']],
  barra_ferro: [[600, 3000, 12_000], ['Martelo firme', 'Bigorna gasta', 'Ferro sem fim']],
  barra_lua: [[400, 2000, 8000], ['Prata derretida', 'Luar em barras', 'Cofre da lua']],
  barra_estelar: [[300, 1500, 6000], ['Estrela fundida', 'Céu na forja', 'Forja celeste']],
  lambari_assado: [[1200, 6000, 24_000], ['Cheiro de brasa', 'Fogueira cheia', 'Banquete do vale']],
  pocao_vida: [[400, 2000, 8000], ['Primeiro frasco', 'Prateleira vermelha', 'Boticário do vale']],
  dourado_assado: [[1000, 5000, 20_000], ['Ponto certo', 'Mesa farta', 'Ninguém com fome']],
  peixe_lua_assado: [[1000, 5000, 20_000], ['Ceia ao luar', 'Cozinha da costa', 'Mestre-cuca da maré']],
  elixir: [[400, 2000, 8000], ['Gota de sal', 'Alambique', 'Essência do mar']],
};
const PECAS = ['espada', 'cota', 'machado', 'picareta', 'vara', 'foice'];
export const JOGOS: Record<string, { nome: string; pecas: string[]; linha: Linha }> = {
  ferro: { nome: 'Peças de ferro', pecas: PECAS.map(p => p + '_ferro'), linha: [[30, 150, 600], ['Aprendiz de ferreiro', 'Ferreiro da vila', 'Arsenal de ferro']] },
  lua: { nome: 'Peças de prata-lua', pecas: PECAS.map(p => p + '_lua'), linha: [[10, 40, 150], ['Fio de prata', 'Oficina da lua', 'Armeiro da lua']] },
  estelar: { nome: 'Peças de estelita', pecas: PECAS.map(p => p + '_estelar'), linha: [[3, 12, 40], ['Primeira estrela forjada', 'Mãos de estrela', 'Armeiro das estrelas']] },
};
/** Receitas do livro, na ordem do ofício exigido: até o 13, até o 23 e as demais. */
export const LIVRO: Trio<string[]> = [
  ['barra_cobre', 'lambari_assado', 'gibao_couro', 'espada_cobre', 'manto_seda', 'barra_ferro', 'pocao_vida', 'machado_ferro', 'picareta_ferro', 'vara_ferro', 'foice_ferro', 'espada_ferro', 'dourado_assado', 'cota_ferro'],
  ['barra_lua', 'machado_lua', 'picareta_lua', 'vara_lua', 'foice_lua', 'espada_lua', 'cota_lua'],
  ['peixe_lua_assado', 'elixir', 'barra_estelar', 'machado_estelar', 'picareta_estelar', 'vara_estelar', 'foice_estelar', 'espada_estelar', 'cota_estelar'],
];
export const NIVEIS: Record<string, Trio<string>> = {
  combate: ['Punho firme', 'Lâmina conhecida', 'Braço do vale'], corte: ['Bom de machado', 'Lenhador', 'Senhor das matas'], mineracao: ['Bom de picareta', 'Mineiro', 'Coração da montanha'],
  pesca: ['Bom de vara', 'Pescador', 'Senhor das águas'], coleta: ['Bom de foice', 'Herborista', 'Guardião dos jardins'], oficio: ['Bom de bancada', 'Artesão', 'Mestre do ofício'],
};
/** Os 20 lugares e as 12 regiões da primeira edição. Um mapa novo entra em outra edição. */
export const LUGARES_1 = ['vila', 'prado', 'pinheiral', 'pedreira', 'lago', 'bosque', 'brejo', 'acampamento', 'grota', 'minas', 'ruinas', 'costa', 'picos', 'moinho', 'porteira', 'ladeira', 'atalaia', 'pouso', 'salina', 'abrigo'];
export const REGIOES_1 = LUGARES_1.slice(1, 13);
const BESTIARIO: Trio<string[]> = [['rato', 'gosma', 'lobo', 'aranha', 'goblin', 'arqueiro'], ['esqueleto', 'urso', 'rondante', 'golem'], ['caranguejo', 'lobo_branco', 'golem_gelo']];
const NATUREZA: Trio<string[]> = [['pinheiro', 'cobre', 'cardume_lambari', 'erva_sol'], ['carvalho', 'ferro', 'cardume_dourado', 'flor_noturna', 'arvore_brasa', 'prata_lua'], ['cardume_lua', 'lirio', 'arvore_cedro', 'estelita']];
const CHEFES_1 = ['guardiao', 'soberano'];
/** Permanência que torna um lugar conhecido, em segundos somados. */
export const SEGUNDOS_NO_LUGAR = 120;

const ate = (l: Trio<string[]>, g: number) => l.slice(0, g + 1).flat();
const produto = (k: string) => minuscula(ITENS[k].nome);

function montar(): Conquista[] {
  const l: Conquista[] = [];
  for (const [k, [metas, nomes]] of Object.entries(COLETA)) l.push(...trio({ familia: 'coleta', cartao: 'coleta_' + k, cartaoNome: RECURSOS[k].nome, icone: RECURSOS[k].item }, nomes, metas, m => `Tire ${n(m)} unidades de ${produto(RECURSOS[k].item)} da natureza.`, m => uma(['coleta:' + k], m)));
  for (const [k, [metas, nomes]] of Object.entries(CACA)) l.push(...trio({ familia: 'caca', cartao: 'caca_' + k, cartaoNome: CRIATURAS[k].nome, icone: 'c:' + k }, nomes, metas, m => `Vença ${n(m)} vezes: ${CRIATURAS[k].nome}.`, m => uma(['abate:' + k], m)));

  const g: Base = { familia: 'chefes', cartao: 'chefe_guardiao', cartaoNome: CRIATURAS.guardiao.nome, icone: 'c:guardiao' }, s: Base = { familia: 'chefes', cartao: 'chefe_soberano', cartaoNome: CRIATURAS.soberano.nome, icone: 'c:soberano' };
  l.push(
    criar(g, 1, 'rara', 'Quem assume o turno', 'Vença o Guardião de Cinzas pela primeira vez.', uma(['vitoria:guardiao'], 1)),
    criar(g, 'de_pe', 'rara', 'Turno sem baixa', 'Vença o Guardião de Cinzas sem cair na luta.', uma(['de_pe:guardiao'], 1)),
    criar(g, 2, 'rara', 'Vigia das Cinzas', 'Vença o Guardião de Cinzas 30 vezes.', uma(['vitoria:guardiao'], 30)),
    criar(g, 3, 'epica', 'O último anel', 'Vença o Guardião de Cinzas 100 vezes.', uma(['vitoria:guardiao'], 100)),
    criar(s, 1, 'epica', 'Escutem, começou de novo', 'Vença o Soberano do Inverno pela primeira vez.', uma(['vitoria:soberano'], 1)),
    criar(s, 'de_pe', 'epica', 'De pé na neve', 'Vença o Soberano do Inverno sem cair na luta.', uma(['de_pe:soberano'], 1)),
    criar(s, 2, 'epica', 'Inverno sem fim', 'Vença o Soberano do Inverno 60 vezes.', uma(['vitoria:soberano'], 60)),
    criar({ familia: 'chefes', cartao: 'chefes_edicao', cartaoNome: 'Chefes do vale, primeira edição', icone: 'coroa' }, 1, 'epica', 'Duas coroas', 'Vença os dois chefes da primeira edição: o Guardião de Cinzas e o Soberano do Inverno.', cada(CHEFES_1.map(c => 'vitoria:' + c), 1)),
  );

  for (const [k, [metas, nomes]] of Object.entries(PRODUTOS)) l.push(...trio({ familia: 'oficio', cartao: 'oficio_' + k, cartaoNome: ITENS[k].nome, icone: k }, nomes, metas, m => `Faça ${n(m)} unidades de ${produto(k)}.`, m => uma(['feito:' + k], m)));
  for (const [k, j] of Object.entries(JOGOS)) l.push(...trio({ familia: 'oficio', cartao: 'oficio_pecas_' + k, cartaoNome: j.nome, icone: j.pecas[0] }, j.linha[1], j.linha[0], m => `Faça ${n(m)} ${minuscula(j.nome)}, de qualquer tipo.`, m => uma(j.pecas.map(p => 'feito:' + p), m)));
  const livro: Base = { familia: 'oficio', cartao: 'oficio_livro', cartaoNome: 'Livro de receitas', icone: 'ui_oficio' };
  ['Caderno de receitas', 'Livro manchado', 'Livro completo'].forEach((nome, i) => { const r = ate(LIVRO, i); l.push(criar(livro, i + 1, GRAUS[i], nome, `Faça ao menos uma vez cada uma destas ${r.length} receitas.`, cada(r.map(k => 'feito:' + k), 1))); });

  for (const [k, nomes] of Object.entries(NIVEIS)) l.push(...trio({ familia: 'pericias', cartao: 'nivel_' + k, cartaoNome: PERICIAS[k as keyof typeof PERICIAS], icone: 'ui_pericias' }, nomes, [15, 25, 40], m => `Chegue ao nível ${m} em ${PERICIAS[k as keyof typeof PERICIAS]}.`, m => uma(['nivel:' + k], m)));
  l.push(...trio({ familia: 'pericias', cartao: 'patente', cartaoNome: 'Patente', icone: 'ui_perfil' }, ['Rosto conhecido', 'Palavra de mestre', 'Lenda viva'], [110, 170, 240], m => `Chegue à patente ${{ 110: 'Veterano', 170: 'Mestre', 240: 'Lenda do Vale' }[m]}, com soma ${m} dos níveis.`, m => uma(['soma'], m)));

  const c = (cartao: string, cartaoNome: string): Base => ({ familia: 'contratos', cartao, cartaoNome, icone: 'ui_contratos' });
  l.push(
    ...trio(c('contratos', 'Contratos cumpridos'), ['Palavra cumprida', 'Braço de confiança', 'Trezentas palavras'], [15, 75, 300], m => `Entregue ${m} contratos.`, m => uma(['contrato'], m)),
    ...trio(c('folego', 'Trabalhos de fôlego'), ['Dia puxado', 'Sem descanso', 'Fôlego de ferro'], [5, 25, 100], m => `Entregue ${m} contratos do tamanho Trabalho de fôlego.`, m => uma(['contrato:folego'], m)),
    ...trio(c('capitulos', 'Histórias do vale'), ['Bom ouvinte', 'Quem conta um conto', 'O vale inteiro numa voz'], [8, 16, 26], m => `Conclua ${m} capítulos das histórias dos quadros.`, m => uma(['capitulo'], m)),
    ...trio(c('casa', 'Confiança'), ['Uma cadeira à mesa', 'Quatro portas abertas', 'Casa em todo lugar'], [1, 4, 8], m => `Seja “Da casa” em ${m} ${m === 1 ? 'quadro' : 'quadros'}.`, m => uma(['casa'], m)),
  );

  const x = (cartao: string, cartaoNome: string): Base => ({ familia: 'exploracao', cartao, cartaoNome, icone: 'ui_mapa' });
  l.push(
    criar(x('lugares', 'Lugares do vale'), 1, 'comum', 'Pé na estrada', 'Conheça os 20 lugares do vale. Fique 2 minutos em cada um, sem contar o tempo caído.', cada(LUGARES_1.map(k => 'lugar:' + k), SEGUNDOS_NO_LUGAR)),
    criar(x('quadrantes', 'Cantos do vale'), 1, 'rara', 'Palmo a palmo', 'Pise em 380 quadrantes diferentes do mapa. Cada um tem 8 por 8 casas.', uma(['quadrante'], 380)),
    criar(x('raizes', 'Trabalho em cada região'), 1, 'epica', 'Raízes em toda parte', 'Faça 2.000 coletas ou caçadas válidas em cada uma das 12 regiões fora da vila.', cada(REGIOES_1.map(k => 'regiao:' + k), 2000)),
  );

  const b: Base = { familia: 'colecoes', cartao: 'bestiario', cartaoNome: 'Bestiário', icone: 'c:lobo' }, a: Base = { familia: 'colecoes', cartao: 'natureza', cartaoNome: 'Natureza', icone: 'flor_noturna' };
  const bichos = (i: number) => ate(BESTIARIO, i).map(k => 'abate:' + k), plantas = (i: number) => ate(NATUREZA, i).map(k => 'coleta:' + k);
  l.push(
    criar(b, 1, 'comum', 'Caderno de campo', 'Vença 200 vezes cada uma das 6 criaturas até o nível 13.', cada(bichos(0), 200)),
    criar(b, 2, 'rara', 'Naturalista', 'Vença 200 vezes cada uma das 10 criaturas até o nível 22.', cada(bichos(1), 200)),
    criar(b, 3, 'epica', 'Bestiário completo', 'Vença 300 vezes cada uma das 13 criaturas da primeira edição e, uma vez, cada um dos 2 chefes.', [...cada(bichos(2), 300), ...cada(CHEFES_1.map(k => 'vitoria:' + k), 1)]),
    criar(a, 1, 'comum', 'Cesta variada', 'Tire da natureza 750 de cada um dos 4 recursos iniciais.', cada(plantas(0), 750)),
    criar(a, 2, 'rara', 'Despensa do vale', 'Tire da natureza 1.000 de cada um dos 10 recursos até o nível 20.', cada(plantas(1), 1000)),
    criar(a, 3, 'epica', 'Um pouco de tudo, e muito', 'Tire da natureza 3.000 de cada um dos 14 recursos da primeira edição.', cada(plantas(2), 3000)),
  );
  return l;
}
/** Esperam o conteúdo existir. Até lá não aparecem, não entram no total e nada as pede. */
function montarFuturas(): Conquista[] {
  const ev = { requer: 'eventos' as const }, ma = { requer: 'masmorras' as const };
  const alfa: Base = { familia: 'eventos', cartao: 'evento_lobo_alfa', cartaoNome: 'Lobo Alfa', icone: 'presa' }, prado: Base = { familia: 'eventos', cartao: 'evento_invasao_prado', cartaoNome: 'Invasão do Prado', icone: 'erva_sol' };
  const covil: Base = { familia: 'masmorras', cartao: 'masmorra_covil_raizes', cartaoNome: 'Covil das Raízes', icone: 'madeira_brasa' };
  return [
    ...trio(alfa, ['Quem uiva por último', 'Matilha de um só', 'O bosque obedece'], [1, 25, 100], m => (m === 1 ? 'Vença o Lobo Alfa com participação válida.' : `Vença o Lobo Alfa ${m} vezes com participação válida.`), m => uma(['evento:lobo_alfa'], m), ev),
    ...trio(prado, ['Mourão em pé', 'Cerca do Seu Nico', 'O Prado não cai'], [1, 15, 60], m => (m === 1 ? 'Vença uma Invasão do Prado com participação válida.' : `Vença ${m} Invasões do Prado com participação válida.`), m => uma(['evento:invasao_prado'], m), ev),
    criar(covil, 'tentativa', null, 'Boca do Covil', 'Vá até o fim do Covil das Raízes com participação válida, mesmo perdendo.', uma(['tentativa:covil_raizes'], 1), ma),
    criar(covil, 1, 'rara', 'Fundo do Covil', 'Conclua o Covil das Raízes pela primeira vez.', uma(['masmorra:covil_raizes'], 1), ma),
    criar(covil, 2, 'rara', 'Raiz por raiz', 'Conclua o Covil das Raízes 10 vezes. Valem até 2 por dia.', uma(['masmorra:covil_raizes'], 10), ma),
    criar(covil, 3, 'epica', 'O que cresce no escuro', 'Conclua o Covil das Raízes 50 vezes. Valem até 2 por dia.', uma(['masmorra:covil_raizes'], 50), ma),
  ];
}
export const CONQUISTAS: Conquista[] = [...montar(), ...montarFuturas()];
export const POR_ID = new Map(CONQUISTAS.map(c => [c.id, c]));
/** O que muda aqui muda a exigência. Serve para perceber a troca de meta de uma conquista já publicada. */
export const assinatura = (c: Conquista) => c.partes.map(p => `${[...p.chaves].sort().join('+')}>=${p.meta}`).sort().join(' & ');
export const pontosDe = (c: Conquista) => (c.raridade ? RARIDADES[c.raridade].pontos : 0);

/** Nome de um contador para a tela. */
export function rotulo(chave: string): string {
  const [tipo, k] = chave.split(':');
  if (tipo === 'coleta') return RECURSOS[k]?.nome ?? k;
  if (tipo === 'abate' || tipo === 'vitoria' || tipo === 'de_pe') return CRIATURAS[k]?.nome ?? k;
  if (tipo === 'feito') return ITENS[k]?.nome ?? k;
  if (tipo === 'lugar' || tipo === 'regiao') return LUGARES.find(l => l.id === k)?.nome ?? k;
  return '';
}

// ===== modos ================================================================
/** Quanto de um feito cabe a cada comando: manual, rotina, agente, misto dentro de um mesmo feito e sem registro (de antes da contagem). */
export type Parcelas = [h: number, r: number, a: number, x: number, s: number];
export const MODOS_CONQUISTA = { h: 'Manual', r: 'Rotina', a: 'Agente de IA', x: 'Misto', s: 'Antes do registro' } as const;
export type ModoConquista = keyof typeof MODOS_CONQUISTA;
const COMANDOS = ['h', 'r', 'a'] as const;
export const DOMINIO = 0.9;
/** O comando que fez 90% ou mais do total, ou null. */
export const dominante = (l: readonly number[], total: number): 'h' | 'r' | 'a' | null => (total > 0 ? COMANDOS.find((_, i) => l[i] / total >= DOMINIO - 1e-9) ?? null : null);
/** Com mais de 10% sem registro, não há como afirmar o modo. */
export function modoDas(p: Parcelas): ModoConquista {
  const t = p.reduce((s, v) => s + v, 0); if (!(t > 0) || p[4] / t > 1 - DOMINIO + 1e-9) return 's';
  return dominante(p, t) ?? 'x';
}

// ===== ranking ==============================================================
export interface Desbloqueio { conta: number; id: string; em: number; modo: ModoConquista }
export interface FiltroRanking { ordem?: 'total' | 'pontos'; modo?: ModoConquista; familia?: Familia; raridade?: Raridade }
export interface PosicaoConquistas { conta: number; pos: number; nome: string; total: number; pontos: number; epicas: number; raras: number; comuns: number }
/** Os pontos saem do catálogo na hora da leitura: mudar um peso não mexe em nenhum desbloqueio. Marcas não contam. */
export function classificarConquistas(todos: Desbloqueio[], nomes: Map<number, string>, f: FiltroRanking = {}): PosicaoConquistas[] {
  const porConta = new Map<number, PosicaoConquistas & { ultimo: number }>();
  for (const d of todos) {
    const c = POR_ID.get(d.id), nome = nomes.get(d.conta); if (!c?.raridade || nome === undefined) continue;
    if ((f.modo && d.modo !== f.modo) || (f.familia && c.familia !== f.familia) || (f.raridade && c.raridade !== f.raridade)) continue;
    let p = porConta.get(d.conta); if (!p) porConta.set(d.conta, p = { conta: d.conta, pos: 0, nome, total: 0, pontos: 0, epicas: 0, raras: 0, comuns: 0, ultimo: 0 });
    p.total++; p.pontos += pontosDe(c); p[({ epica: 'epicas', rara: 'raras', comum: 'comuns' } as const)[c.raridade]]++; p.ultimo = Math.max(p.ultimo, d.em);
  }
  const chave = (p: PosicaoConquistas & { ultimo: number }) => (f.ordem === 'pontos' ? [p.pontos, p.epicas, p.raras, -p.ultimo] : [p.total, p.pontos, -p.ultimo]);
  const comparar = (a: number[], b: number[]) => { for (let i = 0; i < a.length; i++) if (a[i] !== b[i]) return b[i] - a[i]; return 0; };
  const l = [...porConta.values()].map(p => ({ p, k: chave(p) })).sort((a, b) => comparar(a.k, b.k) || a.p.conta - b.p.conta);
  l.forEach(({ p, k }, i) => { p.pos = i && !comparar(l[i - 1].k, k) ? l[i - 1].p.pos : i + 1; });
  return l.map(({ p: { ultimo: _, ...p } }) => p);
}
