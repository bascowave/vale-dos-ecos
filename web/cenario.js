// Enfeites do vale: peças pequenas espalhadas por região. Só aparência: não bloqueiam, não se coletam e o servidor não sabe delas.
// O sorteio depende só da casa, então todo mundo vê os mesmos. As folhas nascem em arte/cenario.
const T = { relva: 0, mata: 1, terra: 2, areia: 3, agua: 4, rocha: 5, penhasco: 6, ruina: 7, muro: 8, brejo: 9, praca: 10, casa: 11, tabua: 12, neve: 13 };

/** Onde cada peça está: [folha, coluna, linha], em casas de 16 × 16. `rasa`: deitada no chão, sem sombra e sob tudo. */
export const PECAS = {
  cerca_quebrada: ['cenario', 0, 0], feixe_trigo: ['cenario', 1, 0], pilha_lenha: ['cenario', 2, 0], cogumelos: ['cenario', 3, 0],
  carrinho_mina: ['cenario', 4, 0], trilho_mina: ['cenario', 5, 0, 'rasa'], ancora: ['cenario', 6, 0], arbusto_nevado: ['cenario', 7, 0],
  ...Object.fromEntries(['barril', 'caixote', 'saco_graos', 'placa', 'balde', 'vaso_quebrado', 'abobora', 'colmeia', 'samambaia', 'moita_flores', 'vitoria_regia', 'estrela_mar', 'lapide', 'boneco_neve', 'fogueira_apagada', 'toco_machado']
    .map((k, i) => [k, ['natureza', i, 4.5, ...(k === 'vitoria_regia' || k === 'estrela_mar' ? ['rasa'] : [])]])),
};

// Por região: em que chão, com que chance por casa e o quê. Repetir uma peça a deixa mais comum.
// A placa fica de fora: no vale, placa é coisa que se lê, e esta não diz nada.
const BEIRA_DE_CASA = { chao: [T.relva, T.mata], chance: 0.22, l: ['barril', 'caixote', 'saco_graos', 'balde', 'barril', 'caixote'], casa: true };
const REGIOES = {
  vila: [BEIRA_DE_CASA], vilarejo: [BEIRA_DE_CASA, { chao: [T.relva, T.mata], chance: 0.05, l: ['abobora', 'feixe_trigo', 'moita_flores'] }],
  prado: [{ chao: [T.relva], chance: 0.06, l: ['moita_flores', 'moita_flores', 'feixe_trigo', 'cerca_quebrada', 'abobora', 'colmeia'] }],
  lago: [{ chao: [T.relva], chance: 0.035, l: ['moita_flores', 'samambaia'] }, { chao: [T.agua], chance: 0.06, l: ['vitoria_regia'] }],
  pinheiral: [{ chao: [T.mata], chance: 0.05, l: ['pilha_lenha', 'toco_machado', 'samambaia', 'samambaia', 'fogueira_apagada'] }],
  bosque: [{ chao: [T.mata], chance: 0.07, l: ['cogumelos', 'cogumelos', 'samambaia', 'samambaia', 'toco_machado'] }],
  grota: [{ chao: [T.mata], chance: 0.06, l: ['cogumelos', 'samambaia'] }],
  brejo: [{ chao: [T.agua], chance: 0.18, l: ['vitoria_regia'] }, { chao: [T.brejo], chance: 0.03, l: ['samambaia', 'cogumelos'] }],
  acampamento: [{ chao: [T.terra], chance: 0.025, l: ['fogueira_apagada', 'caixote', 'saco_graos', 'barril'] }],
  pedreira: [{ chao: [T.rocha], chance: 0.02, l: ['carrinho_mina', 'balde', 'caixote'] }],
  minas: [{ chao: [T.rocha], chance: 0.045, l: ['trilho_mina', 'trilho_mina', 'carrinho_mina', 'balde', 'caixote'] }],
  ruinas: [{ chao: [T.ruina], chance: 0.05, l: ['vaso_quebrado', 'vaso_quebrado', 'lapide'] }],
  costa: [{ chao: [T.areia], chance: 0.05, l: ['estrela_mar', 'estrela_mar', 'ancora', 'caixote', 'barril'] }],
  picos: [{ chao: [T.neve], chance: 0.05, l: ['arbusto_nevado', 'arbusto_nevado', 'arbusto_nevado', 'boneco_neve'] }],
};

/** Mapa de casa (y * lado + x) para o nome da peça. `azar(x, y, s)` devolve sempre o mesmo número de 0 a 1 para a mesma casa. */
export function espalharEnfeites({ lado, lugares, estruturas }, chao, azar) {
  const postos = new Map(), em = (x, y) => (x < 0 || y < 0 || x >= lado || y >= lado ? -1 : chao[y * lado + x]);
  const perto = (x, y, r, ok) => { for (let b = -r; b <= r; b++) for (let a = -r; a <= r; a++) if (ok(x + a, y + b)) return true; return false; };
  const ocupadas = new Set(estruturas.map(s => s.y * lado + s.x));
  const lugarEm = (x, y) => { let m = null, d = 1; for (const l of lugares) { const q = Math.hypot(l.x - x, l.y - y) / l.raio; if (q < d) { d = q; m = l; } } return m; };
  const serve = (x, y, c) => em(x, y) === c && !postos.has(y * lado + x) && !perto(x, y, 1, (a, b) => ocupadas.has(b * lado + a));
  for (let y = 1; y < lado - 1; y++) for (let x = 1; x < lado - 1; x++) {
    const l = lugarEm(x, y), c = em(x, y); if (!l) continue;
    const regra = (REGIOES[l.vilarejo ? 'vilarejo' : l.id] ?? []).find(r => r.chao.includes(c) && (!r.casa || perto(x, y, 1, (a, b) => em(a, b) === T.casa)));
    if ([-1, 0, 1].some(k => em(x + k, y + 1) === T.casa)) continue; // o telhado cobriria a peça
    if (!regra || azar(x, y, 41) >= regra.chance || !serve(x, y, c) || perto(x, y, 1, (a, b) => postos.has(b * lado + a))) continue;
    const nome = regra.l[Math.floor(azar(x, y, 42) * regra.l.length)];
    if (nome === 'trilho_mina') { // um dormente sozinho parece erro: só entra em trecho de três
      const trecho = [0, 1, 2]; if (trecho.every(k => serve(x + k, y, c))) for (const k of trecho) postos.set(y * lado + x + k, nome);
    } else postos.set(y * lado + x, nome);
  }
  return postos;
}

const FOLHAS = {};
/** Carrega as folhas no navegador. Enquanto não chegam, ou se falharem, o vale aparece sem enfeites. */
export function carregarFolhas() {
  for (const n of new Set(Object.values(PECAS).map(p => p[0]))) { const img = new Image(); img.src = `/arte/${n}.png`; img.decode().then(() => { FOLHAS[n] = img; }, () => { /* sem enfeites */ }); }
}
export const rasa = nome => PECAS[nome][3] === 'rasa';
export function desenharEnfeite(g, nome, x, y, Z, sombra) {
  const [folha, col, lin] = PECAS[nome], img = FOLHAS[folha]; if (!img) return;
  sombra?.(x + 8 * Z, y + 14.5 * Z, 6); g.drawImage(img, col * 16, lin * 16, 16, 16, x, y, 16 * Z, 16 * Z);
}
