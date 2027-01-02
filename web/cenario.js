// Enfeites do vale. As folhas nascem em arte/cenario.
// Os pequenos são só aparência: não bloqueiam, não se coletam e o servidor não sabe deles. O sorteio depende só da casa, então todo mundo vê os mesmos.
// As árvores e os objetos grandes ocupam lugar: quem os põe no mapa é o servidor (internal/jogo/cenario.go), e aqui só se desenha.
const T = { relva: 0, mata: 1, terra: 2, areia: 3, agua: 4, rocha: 5, penhasco: 6, ruina: 7, muro: 8, brejo: 9, praca: 10, casa: 11, tabua: 12, neve: 13, fenda: 14 };

/** Onde cada peça está: [folha, coluna, linha], em casas de 16 × 16. `rasa`: deitada no chão, sem sombra e sob tudo. */
export const PECAS = {
  cerca_quebrada: ['cenario', 0, 0], feixe_trigo: ['cenario', 1, 0], pilha_lenha: ['cenario', 2, 0], cogumelos: ['cenario', 3, 0],
  carrinho_mina: ['cenario', 4, 0], trilho_mina: ['cenario', 5, 0, 'rasa'], ancora: ['cenario', 6, 0], arbusto_nevado: ['cenario', 7, 0],
  monte_cinza: ['ruinas', 0, 3, 'rasa'], viga_queimada: ['ruinas', 1, 3], pedra_lisa: ['ruinas', 2, 3], pedra_nome: ['ruinas', 3, 3], pedra_flores: ['ruinas', 4, 3], botas: ['ruinas', 5, 3], sino_trilha: ['ruinas', 6, 3],
  lamparina: ['vilarejos', 0, 0], galeria: ['vilarejos', 1, 0], galeria_escorada: ['vilarejos', 2, 0], pao: ['vilarejos', 3, 0], nucleos: ['vilarejos', 4, 0, 'rasa'],
  muda: ['vilarejos', 5, 0], lobo_sentado: ['vilarejos', 6, 0], lobo_deitado: ['vilarejos', 7, 0], branco_deitado: ['vilarejos', 8, 0], lata: ['vilarejos', 9, 0], lata_flor: ['vilarejos', 10, 0], raiz_brasa: ['vilarejos', 11, 0, 'rasa'], manta: ['vilarejos', 12, 0, 'rasa'],
  passarela: ['vilarejos', 0, 6, 'rasa'], passarela_partida: ['vilarejos', 1, 6, 'rasa'], passarela_afundada: ['vilarejos', 2, 6, 'rasa'], passarela_estacas: ['vilarejos', 3, 6, 'rasa'], passarela_flores: ['vilarejos', 4, 6, 'rasa'],
  fogueira_goblin: ['vilarejos', 5, 6], fogueira_goblin_alta: ['vilarejos', 6, 6], picareta: ['vilarejos', 7, 6], tralha_goblin: ['vilarejos', 8, 6],
  blocos: ['vilarejos', 9, 6], golem_parado: ['vilarejos', 10, 6],
  arado: ['vilarejos', 11, 6], trigo: ['vilarejos', 12, 6],
  ...Object.fromEntries(['barril', 'caixote', 'saco_graos', 'placa', 'balde', 'vaso_quebrado', 'abobora', 'colmeia', 'samambaia', 'moita_flores', 'vitoria_regia', 'estrela_mar', 'lapide', 'boneco_neve', 'fogueira_apagada', 'toco_machado']
    .map((k, i) => [k, ['natureza', i, 4.5, ...(k === 'vitoria_regia' || k === 'estrela_mar' ? ['rasa'] : [])]])),
};

/** Peças grandes: [folha, x, y, largura, altura], em pixels. As de 32 de largura ocupam duas casas, menos as árvores, de 40 de altura, que ocupam uma. */
export const GRANDES = {
  macieira: ['natureza', 0, 0, 32, 40], betula: ['natureza', 32, 0, 32, 40], salgueiro: ['natureza', 64, 0, 32, 40], carvalho_anciao: ['natureza', 96, 0, 32, 40],
  arvore_seca: ['natureza', 128, 0, 32, 40], ipe_rosa: ['natureza', 160, 0, 32, 40], pinheiro_alto: ['natureza', 192, 0, 32, 40], coqueiro: ['natureza', 224, 0, 32, 40],
  pedregulho: ['natureza', 0, 40, 32, 32], tronco_caido: ['natureza', 32, 40, 32, 32], poco: ['natureza', 64, 40, 32, 32], barraca: ['natureza', 96, 40, 32, 32],
  barco: ['natureza', 128, 40, 32, 32], arco_ruina: ['natureza', 160, 40, 32, 32], cristais_estelita: ['natureza', 192, 40, 32, 32], monte_feno: ['natureza', 224, 40, 32, 32],
  juncos: ['cenario', 0, 16, 16, 32], coluna: ['cenario', 16, 16, 16, 32], coluna_quebrada: ['cenario', 32, 16, 16, 32], estandarte: ['cenario', 48, 16, 16, 32],
  tocha: ['cenario', 64, 16, 16, 32], lampiao: ['cenario', 80, 16, 16, 32], mastro_partido: ['cenario', 96, 16, 16, 32], pinheiro_nevado: ['cenario', 112, 16, 16, 32],
  carroca: ['vilarejos', 64, 64, 32, 32], carroca_lona: ['vilarejos', 96, 64, 32, 32], mula: ['vilarejos', 128, 64, 32, 32],
  escora: ['vilarejos', 160, 64, 32, 32], escora_brotada: ['vilarejos', 192, 64, 32, 32], lampiao_apagado: ['vilarejos', 224, 64, 16, 32],
  tenda_couro: ['vilarejos', 0, 112, 32, 32], tenda_lona: ['vilarejos', 32, 112, 32, 32], tenda_barco: ['vilarejos', 64, 112, 32, 32], tenda_ossos: ['vilarejos', 96, 112, 32, 32], tenda_galhos: ['vilarejos', 128, 112, 32, 32],
  galeria_reta: ['vilarejos', 160, 112, 32, 32], galeria_torta: ['vilarejos', 192, 112, 32, 32], galeria_remendada: ['vilarejos', 224, 112, 32, 32],
  galeria_torta_acesa: ['vilarejos', 0, 144, 32, 32], galeria_remendada_acesa: ['vilarejos', 32, 144, 32, 32],
  cerca: ['vilarejos', 0, 64, 16, 16], cerca_aroeira: ['vilarejos', 16, 64, 16, 16],
  fachada_queimada: ['ruinas', 0, 0, 32, 48], fachada_caida: ['ruinas', 32, 0, 32, 48],
};
const ocupaDuas = (l, a) => l === 32 && a !== 40;
/** A fachada `q` tapa quem está em (x, y)? */
export const tapa = (q, x, y) => q.p.startsWith('fachada') && x > q.x - 0.8 && x < q.x + 1.8 && y < q.y && y > q.y - 3;
/** Peças que se mexem: seis quadros por linha na folha `animado`. `ms` é o tempo de cada quadro; `pausa`, quantos quadros fica parada entre um ciclo e outro. */
export const ANIMADAS = {
  tocha: { y: 0, ms: 110, pausa: 0 }, estandarte: { y: 32, ms: 190, pausa: 0 }, juncos: { y: 64, ms: 280, pausa: 0 }, cristais_estelita: { y: 96, ms: 110, pausa: 26 },
};
const QUADROS = 6;
/** Quadro de uma peça no instante `t`, ou -1 se ela está parada. A casa muda o começo, para as vizinhas não se mexerem juntas. */
export function quadroGrande(nome, t, x, y) {
  const a = ANIMADAS[nome]; if (!a) return -1;
  const n = (Math.floor(t / a.ms) + x * 5 + y * 11) % (QUADROS + a.pausa); return n < QUADROS ? n : -1;
}
/** Altura da chama, em casas acima da base, das peças que iluminam a noite: [x, y, raio]. */
export const LUZES = { tocha: [0.5, -0.6, 4.8], lampiao: [0.7, -0.3, 5.4], lamparina: [0.5, 0.3, 3.8], escora_brotada: [1, -0.2, 3.4], fogueira_goblin: [0.5, 0.4, 6.2], fogueira_goblin_alta: [0.5, 0.4, 6.4], galeria_torta_acesa: [0.4, 0.4, 4.4], galeria_remendada_acesa: [1.6, 0.4, 4.4], cristais_estelita: [1, 0.3, 5.4] };

// Por região: em que chão, com que chance por casa e o quê. Repetir uma peça a deixa mais comum.
// A placa fica de fora: no vale, placa é coisa que se lê, e esta não diz nada.
const BEIRA_DE_CASA = { chao: [T.relva, T.mata], chance: 0.22, l: ['barril', 'caixote', 'saco_graos', 'balde', 'barril', 'caixote'], casa: true };
const REGIOES = {
  vila: [BEIRA_DE_CASA], vilarejo: [BEIRA_DE_CASA, { chao: [T.relva, T.mata], chance: 0.05, l: ['abobora', 'feixe_trigo', 'moita_flores'] }],
  abrigo: [{ chao: [T.neve], chance: 0.3, l: ['pilha_lenha', 'pilha_lenha', 'barril', 'caixote'], casa: true }, { chao: [T.neve], chance: 0.06, l: ['arbusto_nevado', 'arbusto_nevado', 'toco_machado'] }],
  ladeira: [{ chao: [T.rocha], chance: 0.3, l: ['caixote', 'balde', 'carrinho_mina', 'barril'], casa: true }, { chao: [T.rocha], chance: 0.03, l: ['carrinho_mina', 'balde', 'caixote'] }],
  porteira: [{ chao: [T.relva, T.mata], chance: 0.35, l: ['pilha_lenha', 'pilha_lenha', 'toco_machado', 'barril'], casa: true }, { chao: [T.relva, T.mata], chance: 0.05, l: ['toco_machado', 'pilha_lenha', 'samambaia', 'moita_flores'] }],
  pouso: [{ chao: [T.terra], chance: 0.3, l: ['saco_graos', 'saco_graos', 'barril', 'caixote', 'balde'], casa: true }, { chao: [T.terra], chance: 0.03, l: ['saco_graos', 'fogueira_apagada', 'balde', 'feixe_trigo'] }],
  prado: [{ chao: [T.relva], chance: 0.065, l: ['moita_flores', 'moita_flores', 'feixe_trigo', 'cerca_quebrada', 'abobora', 'colmeia'] }],
  lago: [{ chao: [T.relva], chance: 0.05, l: ['moita_flores', 'samambaia'] }, { chao: [T.agua], chance: 0.09, l: ['vitoria_regia'] }],
  pinheiral: [{ chao: [T.mata], chance: 0.06, l: ['pilha_lenha', 'toco_machado', 'samambaia', 'samambaia', 'fogueira_apagada'] }],
  bosque: [{ chao: [T.mata], chance: 0.085, l: ['cogumelos', 'cogumelos', 'samambaia', 'samambaia', 'toco_machado'] }],
  grota: [{ chao: [T.mata], chance: 0.11, l: ['cogumelos', 'samambaia', 'samambaia'] }, { chao: [T.rocha], chance: 0.06, l: ['raiz_brasa', 'raiz_brasa', 'samambaia'] }],
  brejo: [{ chao: [T.agua], chance: 0.22, l: ['vitoria_regia'] }, { chao: [T.brejo], chance: 0.06, l: ['samambaia', 'cogumelos'] }],
  acampamento: [{ chao: [T.terra], chance: 0.03, l: ['tralha_goblin', 'tralha_goblin', 'fogueira_apagada', 'caixote', 'saco_graos', 'barril'] }],
  pedreira: [{ chao: [T.rocha], chance: 0.02, l: ['carrinho_mina', 'balde', 'caixote'] }],
  minas: [{ chao: [T.rocha], chance: 0.045, l: ['trilho_mina', 'trilho_mina', 'carrinho_mina', 'balde', 'caixote'] }],
  ruinas: [{ chao: [T.ruina], chance: 0.05, l: ['monte_cinza', 'monte_cinza', 'monte_cinza', 'viga_queimada', 'viga_queimada', 'vaso_quebrado', 'lapide'] }],
  costa: [{ chao: [T.areia], chance: 0.055, l: ['estrela_mar', 'estrela_mar', 'ancora', 'caixote', 'barril'] }],
  picos: [{ chao: [T.neve], chance: 0.05, l: ['arbusto_nevado'] }],
  fenda: [{ chao: [T.fenda], chance: 0.03, l: ['monte_cinza', 'monte_cinza', 'viga_queimada'] }],
  fundicao_velha: [{ chao: [T.rocha], chance: 0.3, l: ['barril', 'caixote', 'balde', 'carrinho_mina'], casa: true }, { chao: [T.rocha], chance: 0.04, l: ['pilha_lenha', 'barril', 'balde'] }],
};

/** A passarela do brejo, que ia para o lado do Pouso Seco: inteira só em terra firme, porque na água ninguém anda. Uma letra por casa. */
const PASSARELA = [{ x: 79, y: 126, t: 'iiiiipaea e  a iii' }, { x: 76, y: 134, t: 'e aaiii' }];
const TABUAS = { i: 'passarela', p: 'passarela_partida', a: 'passarela_afundada', e: 'passarela_estacas' };
/** As bocas de galeria das Minas Altas, desenhadas no pé dos paredões: (x, y) é a casa de baixo, à esquerda. As dos golens são iguais e
 * de três em três casas; as dos goblins, não. O servidor não sabe delas: já era pedra. */
export const GALERIAS = [
  { p: 'galeria_reta', x: 107, y: 19 }, { p: 'galeria_reta', x: 110, y: 19 }, { p: 'galeria_reta', x: 115, y: 32 }, { p: 'galeria_reta', x: 118, y: 32 },
  { p: 'galeria_torta', x: 125, y: 24 }, { p: 'galeria_remendada', x: 129, y: 19 }, { p: 'galeria_remendada', x: 99, y: 28 }, { p: 'galeria_torta', x: 112, y: 37 },
];
/** Mapa de casa (y * lado + x) para o nome da peça. `azar(x, y, s)` devolve sempre o mesmo número de 0 a 1 para a mesma casa. */
export function espalharEnfeites({ lado, lugares, estruturas, cenario = [], casas = [] }, chao, azar) {
  const postos = new Map(), em = (x, y) => (x < 0 || y < 0 || x >= lado || y >= lado ? -1 : chao[y * lado + x]);
  const perto = (x, y, r, ok) => { for (let b = -r; b <= r; b++) for (let a = -r; a <= r; a++) if (ok(x + a, y + b)) return true; return false; };
  const ocupadas = new Set(estruturas.map(s => s.y * lado + s.x));
  // Nada embaixo das peças grandes nem escondido atrás delas.
  const cobertas = new Set(cenario.flatMap(({ p, x, y }) => { const [, , , l, a] = GRANDES[p] ?? [], colunas = l !== 32 ? [0] : ocupaDuas(l, a) ? [0, 1] : [-1, 0, 1]; return (a === 48 ? [0, 1, 2] : [0, 1]).flatMap(b => colunas.map(k => (y - b) * lado + x + k)); }));
  for (const k of casas) if (k.obra === 'casa_aberta' || k.obra === 'boca_mina' || k.obra === 'galpao' || k.obra === 'estalagem') for (let i = 0; i < k.l; i++) cobertas.add((k.y + k.a) * lado + k.x + i); // nada na frente da porta aberta
  const lugarEm = (x, y) => { let m = null, d = 1; for (const l of lugares) { const q = Math.hypot(l.x - x, l.y - y) / l.raio; if (q < d) { d = q; m = l; } } return m; };
  const serve = (x, y, c) => em(x, y) === c && !cobertas.has(y * lado + x) && !postos.has(y * lado + x) && !perto(x, y, 1, (a, b) => ocupadas.has(b * lado + a));
  for (const { p, x, y } of GALERIAS) for (const [a, nome] of p === 'galeria_reta' ? [[-1, 'blocos'], [2, 'blocos']] : [[2, 'tralha_goblin']]) if (serve(x + a, y + 1, T.rocha)) postos.set((y + 1) * lado + x + a, nome);
  for (const { x, y, t } of PASSARELA) [...t].forEach((c, i) => { if (TABUAS[c]) postos.set(y * lado + x + i, TABUAS[c]); });
  for (let y = 1; y < lado - 1; y++) for (let x = 1; x < lado - 1; x++) {
    const l = lugarEm(x, y), c = em(x, y); if (!l) continue;
    const regra = (REGIOES[l.id] ?? (l.vilarejo ? REGIOES.vilarejo : [])).find(r => r.chao.includes(c) && (!r.casa || perto(x, y, 1, (a, b) => em(a, b) === T.casa)));
    if ([-1, 0, 1].some(k => em(x + k, y + 1) === T.casa)) continue; // o telhado cobriria a peça
    if (!regra || azar(x, y, 41) >= regra.chance || !serve(x, y, c) || perto(x, y, 1, (a, b) => postos.has(b * lado + a))) continue;
    const nome = regra.l[Math.floor(azar(x, y, 42) * regra.l.length)];
    if (nome === 'trilho_mina') { // um dormente sozinho parece erro: só entra em trecho de três
      const trecho = [0, 1, 2]; if (trecho.every(k => serve(x + k, y, c))) for (const k of trecho) postos.set(y * lado + x + k, nome);
    } else postos.set(y * lado + x, nome);
  }
  // Quebra campos vazios longe das vilas com vegetação rasteira em bolsões orgânicos (sem bloquear rotas).
  for (let y = 3; y < lado - 3; y++) for (let x = 3; x < lado - 3; x++) {
    const c = em(x, y);
    if ((c !== T.relva && c !== T.mata) || lugarEm(x, y) || em(x - 1, y + 1) === T.casa || em(x, y + 1) === T.casa || em(x + 1, y + 1) === T.casa) continue;
    const bolso = Math.sin(x * 0.27 + y * 0.19) * 0.5 + Math.cos(x * 0.13 - y * 0.31) * 0.5;
    if (bolso < 0.18 || azar(x, y, 47) >= 0.085 || !serve(x, y, c) || perto(x, y, 1, (a, b) => postos.has(b * lado + a) || em(a, b) === T.terra)) continue;
    postos.set(y * lado + x, c === T.mata ? (azar(x, y, 48) < 0.65 ? 'samambaia' : 'cogumelos') : (azar(x, y, 48) < 0.55 ? 'moita_flores' : 'samambaia'));
  }
  // Marcos acesos de longe em longe nas beiradas das estradas entre vilas (fora do leito da trilha).
  const marcos = [];
  for (let gy = 18; gy < lado - 18; gy += 14) for (let gx = 18; gx < lado - 18; gx += 14) {
    let rx = -1, ry = -1;
    for (let dy = 0; dy < 14 && rx < 0; dy++) for (let dx = 0; dx < 14; dx++) if (em(gx + dx, gy + dy) === T.terra) { rx = gx + dx; ry = gy + dy; break; }
    if (rx < 0 || Math.hypot(rx - 80, ry - 80) < 13 || Math.hypot(rx - 38, ry - 126) < 14) continue;
    if (marcos.some(([mx, my]) => Math.hypot(rx - mx, ry - my) < 17)) continue;
    for (const [ox, oy] of [[0, -1], [1, 0], [-1, 0], [0, 1], [1, -1], [-1, -1]]) {
      const nx = rx + ox, ny = ry + oy, ct = em(nx, ny);
      if (nx < 3 || ny < 3 || nx >= lado - 3 || ny >= lado - 3) continue;
      if ((ct === T.relva || ct === T.mata || ct === T.neve || ct === T.rocha || ct === T.areia || ct === T.brejo) && serve(nx, ny, ct)) {
        postos.set(ny * lado + nx, 'lamparina');
        marcos.push([nx, ny]);
        break;
      }
    }
  }
  return postos;
}

/**
 * Moldura natural sobre os cantos externos de penhasco das 3 salas de masmorra (tiles já bloqueados no servidor),
 * suavizando o contorno quadrado das caixas sem nunca criar colisão fantasma em terreno andável.
 */
export function espalharMoldura(mundo, chao, azar) {
  const out = [], masmorras = mundo?.covil?.masmorras ?? [], lado = mundo?.lado ?? 0;
  if (!masmorras.length || !chao || !lado) return out;
  const em = (x, y) => (x < 0 || y < 0 || x >= lado || y >= lado ? -1 : chao[y * lado + x]);
  const usados = new Set();
  for (const m of masmorras) {
    const s = m.sala; if (!s) continue;
    const x0 = s.X - 3, y0 = s.Y - 3, x1 = s.X + s.L + 2, y1 = s.Y + s.A + 2;
    const neve = m.id === 'mina_congelada';
    const cantos = [
      [x0, y0], [x0 + 1, y0], [x0, y0 + 2],
      [x1, y0], [x1 - 1, y0], [x1, y0 + 2],
      [x0, y1], [x0 + 1, y1], [x0, y1 - 2],
      [x1, y1], [x1 - 1, y1], [x1, y1 - 2],
      [Math.round((x0 + x1) / 2), y0], [Math.round((x0 + x1) / 2), y1],
    ];
    for (const [cx, cy] of cantos) {
      if (cx < 2 || cy < 2 || cx >= lado - 2 || cy >= lado - 2) continue;
      if (em(cx, cy) !== T.penhasco || usados.has(cy * lado + cx)) continue;
      const r = azar(cx, cy, 317);
      const p = neve
        ? (r < 0.65 ? 'pinheiro_nevado' : 'pedregulho')
        : (r < 0.45 ? 'carvalho_anciao' : r < 0.8 ? 'pinheiro_alto' : 'pedregulho');
      if (p === 'pedregulho' && em(cx + 1, cy) !== T.penhasco) continue;
      usados.add(cy * lado + cx);
      out.push({ p, x: cx, y: cy });
    }
  }
  return out;
}

// As pedras da guarda, ao sul da Atalaia, em três fileiras. Quantas há, e quais têm nome, depende de até onde cada pessoa foi na história do lugar.
const PEDRAS = [104, 106, 108].flatMap(y => [120, 121, 122, 123].map(x => [x, y]));
// No Abrigo: o par de botas que sobrou, do lado de fora da porta, e os sinos nas curvas da trilha de baixo. Quando os sinos chegam, alguém já calçou as botas.
const BOTAS = [64, 19];
const SINOS = [[67, 25], [72, 27], [73, 31], [74, 43]];
// Na Ladeira: uma lamparina para cada curva; na galeria do norte, o pão que deixaram no lugar da picareta e, por fim, as escoras; e, perto das casas, os núcleos que pararam de bater.
const LAMPARINAS = [[105, 49], [108, 57], [102, 60], [102, 63], [99, 66]];
const GALERIA = [117, 40];
const PAO = [116, 41];
const NUCLEOS = [116, 50];
// Na Porteira: as mudas de aroeira, fora de fila de propósito, e os lobos, do lado de lá e do lado de cá da cerca.
const MUDAS = [[65, 60], [67, 58], [69, 61], [66, 56], [70, 57]];
const LOBOS = [[58, 65], [58, 61], [66, 65], [55, 65], [68, 66]];
// No Pouso Seco: a lata do recado, embaixo da janela do oeste. Depois de entregue, lavada e com flor dentro.
const LATA = [100, 129];
// Na Grota da Bruma: as lamparinas que a carroça de farinha do Moinho deixou na passagem.
const PASSAGEM = [[24, 98], [26, 101], [29, 104], [32, 107]];
// Nos Picos do Inverno: a manta que Quirina mandou, deixada perto de quem não desce.
const MANTA = [33, 27];
// No Brejo Sussurrante: flores na beira da passarela, onde alguém parou para escutar.
const FLORES = [83, 126];
// No Acampamento Goblin: os lugares de fogueira. Só uma está acesa, e a cada noite do vale é outra: caminho repetido é coleira.
const FOGUEIRAS = [[36, 126], [42, 122], [31, 125], [41, 129], [35, 134], [46, 121], [27, 126]];
// A picareta da Ladeira, que veio parar aqui; no lugar dela ficou um pão.
const PICARETA = [43, 127];
/** Qual das fogueiras está acesa. Muda ao meio-dia do vale, quando ninguém vê, e nunca repete a da véspera. */
const acesa = (agora, n = FOGUEIRAS.length) => { const dia = Math.floor(agora / 1_200_000 + 0.5); return (dia * 5 + Math.floor(dia / n)) % n; };
// Nas Minas Altas: os golens que pararam quando alguém disse que podiam.
const GOLENS = [[108, 23], [107, 30], [119, 35]];
// No Prado das Ervas: o arado que ficou no fim de uma fileira; e o trigo novo do Moinho, plantado à mão e fora de fila.
const ARADO = [104, 104];
const TRIGO = [[96, 107], [97, 107], [98, 106], [99, 106], [100, 107], [96, 109], [97, 109], [98, 109], [99, 108], [100, 109], [101, 109]];
/** As lavouras antigas do Prado: talhões iguais, em linha reta, que ainda se veem sob a relva. Uns pedaços já sumiram. */
export const temSulco = (prado, x, y, azar) => Math.hypot(x - prado.x, y - prado.y) < prado.raio && (x + 6) % 10 < 8 && y % 7 < 5 && azar(x, y, 113) > 0.16;
/** Dois sulcos por casa, sempre à mesma distância: cor de sombra em cima e um fio de luz embaixo. */
export function desenharSulco(g, x, y, Z) {
  for (const k of [3, 11]) { g.fillStyle = '#3f6b3a48'; g.fillRect(x, y + k * Z, 16 * Z, 2 * Z); g.fillStyle = '#e4eda440'; g.fillRect(x, y + (k + 2) * Z, 16 * Z, Z); }
}
/** Marcas que a história deixou no vale para quem está jogando: casa (y * lado + x) para nome da peça. `quadros` é o progresso do personagem. */
export function marcasDaHistoria(quadros, lado) {
  const feitos = quadros?.atalaia?.missao ?? 0, m = new Map();
  PEDRAS.slice(0, feitos >= 3 ? 12 : 4).forEach(([x, y], i) => m.set(y * lado + x, feitos < 3 || i === 11 ? 'pedra_lisa' : i % 3 === 1 ? 'pedra_flores' : 'pedra_nome'));
  if (feitos >= 4) m.set(108 * lado + 125, (quadros.pouso?.missao ?? 0) >= 5 ? 'pedra_flores' : 'pedra_lisa'); // a que ficou à parte, sem nome até o recado ser entregue
  const abrigo = quadros?.abrigo?.missao ?? 0;
  if (abrigo === 1) m.set(BOTAS[1] * lado + BOTAS[0], 'botas');
  if (abrigo >= 4) m.set(MANTA[1] * lado + MANTA[0], 'manta');
  if (abrigo >= 2) for (const [x, y] of SINOS) m.set(y * lado + x, 'sino_trilha');
  const ladeira = quadros?.ladeira?.missao ?? 0, por = ([x, y], nome) => m.set(y * lado + x, nome);
  por(GALERIA, ladeira >= 4 ? 'galeria_escorada' : 'galeria');
  if (ladeira >= 1) for (const p of LAMPARINAS) por(p, 'lamparina');
  if (ladeira >= 2) por(PAO, 'pao');
  if (ladeira >= 3) por(NUCLEOS, 'nucleos');
  const porteira = quadros?.porteira?.missao ?? 0;
  if (porteira >= 4) for (const p of MUDAS) por(p, 'muda');
  if (porteira >= 2 && porteira < 5) por(LOBOS[0], 'lobo_sentado');
  if (porteira >= 5) { por(LOBOS[1], 'lobo_deitado'); por(LOBOS[2], 'branco_deitado'); }
  if (porteira >= 6) for (const p of LOBOS.slice(3)) por(p, 'branco_deitado'); // os que desceram
  const pouso = quadros?.pouso?.missao ?? 0;
  if (pouso >= 3) por(LATA, pouso >= 5 ? 'lata_flor' : 'lata');
  const fogo = acesa(Date.now()); FOGUEIRAS.forEach((p, i) => por(p, i === fogo ? 'fogueira_goblin' : 'fogueira_apagada'));
  if (ladeira >= 3) for (const p of GOLENS) por(p, 'golem_parado');
  if (ladeira >= 2) por(PICARETA, 'picareta');
  if (pouso >= 5) por(FLORES, 'passarela_flores');
  por(ARADO, 'arado');
  if ((quadros?.moinho?.missao ?? 0) >= 4) for (const p of TRIGO) por(p, 'trigo');
  if ((quadros?.moinho?.missao ?? 0) >= 6) for (const p of PASSAGEM) por(p, 'lamparina');
  return m;
}

/** A cerca da Porteira ganha mourões de aroeira para quem os trouxe, e as galerias dos goblins têm luz para quem esqueceu metade do aço lá. */
export const pecaDaHistoria = (peca, quadros) => (peca === 'cerca' && (quadros?.porteira?.missao ?? 0) >= 4 ? 'cerca_aroeira'
  : (peca === 'galeria_torta' || peca === 'galeria_remendada') && (quadros?.ladeira?.missao ?? 0) >= 4 ? `${peca}_acesa` : peca);

const FOLHAS = {}, ESTADO_FOLHA = {}, FALHAS_FOLHA = {}, RETRY_FOLHA = {};
const CONJUNTO_FOLHAS = new Set([...Object.values({ ...PECAS, ...GRANDES }).map(p => p[0]), 'animado']);
if (typeof window !== 'undefined' && typeof window.addEventListener === 'function') {
  window.addEventListener('online', () => {
    for (const n of CONJUNTO_FOLHAS) {
      if (!FOLHAS[n]) { RETRY_FOLHA[n] = 0; FALHAS_FOLHA[n] = 0; }
    }
  });
}
/** Dispara o download de uma folha de cenário sob demanda com retry em erro. */
function garantirFolhaCenario(nome) {
  if (!nome || !CONJUNTO_FOLHAS.has(nome) || FOLHAS[nome] || ESTADO_FOLHA[nome] === 'carregando') return;
  if (Date.now() < (RETRY_FOLHA[nome] || 0)) return;
  ESTADO_FOLHA[nome] = 'carregando';
  const img = new Image(); img.src = `/arte/${nome}.png`;
  img.decode().then(
    () => {
      if (!img.complete || !(img.naturalWidth > 0)) throw new Error('imagem vazia');
      FOLHAS[nome] = img;
      ESTADO_FOLHA[nome] = 'pronta';
      FALHAS_FOLHA[nome] = 0;
      RETRY_FOLHA[nome] = 0;
    },
    () => {
      ESTADO_FOLHA[nome] = '';
      const n = Math.min(4, FALHAS_FOLHA[nome] || 0);
      FALHAS_FOLHA[nome] = n + 1;
      RETRY_FOLHA[nome] = Date.now() + Math.min(30_000, 3000 * (2 ** n));
    },
  );
}
/** Mantida por compatibilidade: folhas agora são carregadas sob demanda ao desenhar. */
export function carregarFolhas() {}
/** Uma folha já carregada, ou nada (disparando carga sob demanda). */
export const folhaPronta = nome => { if (!FOLHAS[nome]) garantirFolhaCenario(nome); return FOLHAS[nome]; };
export const rasa = nome => PECAS[nome][3] === 'rasa';
export function desenharEnfeite(g, nome, x, y, Z, sombra) {
  const [folha, col, lin] = PECAS[nome], img = FOLHAS[folha]; if (!img) { garantirFolhaCenario(folha); return; }
  sombra?.(x + 8 * Z, y + 14.5 * Z, 6); g.drawImage(img, col * 16, lin * 16, 16, 16, x, y, 16 * Z, 16 * Z);
}
const _infoEnfeite = { img: null, sx: 0, sy: 0, w: 16, h: 16 };
/** Metadados do recorte de um enfeite pequeno já carregado (objeto reutilizado; use antes da próxima chamada). */
export function spriteEnfeiteInfo(nome) {
  const p = PECAS[nome]; if (!p) return null;
  const img = FOLHAS[p[0]]; if (!img) return null;
  _infoEnfeite.img = img;
  _infoEnfeite.sx = p[1] * 16;
  _infoEnfeite.sy = p[2] * 16;
  return _infoEnfeite;
}
/** Desenha uma peça grande com o pé na casa em (x, y), no `quadro` dado; com -1, ou sem a folha animada, parada. As de uma casa só ficam centradas nela, mesmo quando a copa é mais larga. */
export function desenharGrande(g, nome, x, y, Z, sombra, quadro = -1) {
  const [folha, sx, sy, l, a] = GRANDES[nome] ?? [], img = FOLHAS[folha]; if (!img) { garantirFolhaCenario(folha); return; }
  const larga = ocupaDuas(l, a); sombra?.(x + (larga ? 16 : 8) * Z, y + 14 * Z, larga ? 15 : l === 32 ? 9 : 7);
  if (quadro >= 0 && !FOLHAS.animado) garantirFolhaCenario('animado');
  const viva = quadro >= 0 && FOLHAS.animado;
  g.drawImage(viva || img, viva ? quadro * l : sx, viva ? ANIMADAS[nome].y : sy, l, a, x + (larga ? 0 : (16 - l) / 2) * Z, y + (16 - a) * Z, l * Z, a * Z);
}
const _infoGrande = { img: null, sx: 0, sy: 0, w: 0, h: 0, dx: 0, dy: 0, contatoRx: 0 };
/** Metadados do recorte de uma peça grande já carregada (objeto reutilizado; use antes da próxima chamada). */
export function spriteGrandeInfo(nome, quadro = -1) {
  const spec = GRANDES[nome]; if (!spec) return null;
  const [folha, sx, sy, l, a] = spec, img = FOLHAS[folha]; if (!img) return null;
  const larga = ocupaDuas(l, a), viva = quadro >= 0 && FOLHAS.animado;
  _infoGrande.img = viva || img;
  _infoGrande.sx = viva ? quadro * l : sx;
  _infoGrande.sy = viva ? ANIMADAS[nome].y : sy;
  _infoGrande.w = l;
  _infoGrande.h = a;
  _infoGrande.dx = larga ? 0 : (16 - l) / 2;
  _infoGrande.dy = 16 - a;
  _infoGrande.contatoRx = larga ? 15 : l === 32 ? 9 : 7;
  return _infoGrande;
}
/** Contagem das folhas de cenário já carregadas. */
export function statsCenario() {
  let carregadas = 0;
  for (const n of CONJUNTO_FOLHAS) if (FOLHAS[n]) carregadas++;
  return { carregadas, total: CONJUNTO_FOLHAS.size };
}
