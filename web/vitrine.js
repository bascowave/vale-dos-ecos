// Vitrine: o que acontece atrás da entrada. A câmera passeia pela vila e pelas chefes; no registro, o personagem que se monta já está na praça.
// É só imagem, e só para quem ainda está fora: quem passeia e quem luta aqui não existe no servidor. Quem aparece com nome é gente de verdade.
import { animacao, carregarFolhasDoCovil, desenharQuadro, garantirFolha, quadroDe, retratoAnimado, temFolhaPronta } from './animacao.js';
import { sortear } from './aparencia.js';
import { el } from './dom.js';
import { ACIMA, busto, desenharPessoa, poseDe } from './personagem.js';
import { icone } from './pintura.js';

const FRASES = { // o que cada parada diz, além do nível e do lugar
  guardiao: 'Pede três pessoas ou mais', soberano: 'Pede um grupo cheio', eco_sino: 'Pede quatro ou cinco em ecolita', lobo_alfa: 'Caça em bando',
  escora_viva: 'Ainda segura o teto', contadora_cinzas: 'Ainda confere a conta', lanterneira_gelo: 'Ainda guarda a luz',
};
const LAR = { guardiao: 'ruinas', soberano: 'picos', eco_sino: 'fenda', lobo_alfa: 'bosque' };
const FECHA = 260, ABRE = 380, SEGURA = 160; // o véu entre uma parada e outra, em ms
const DURA = { vila: 14000, agora: 12000, chefe: 9500 };
const CICLO = 5200, AVISA = 2500, BATE = 3900; // a luta: quando a chefe ergue o golpe e quando ele cai
const FESTA = 2800, SOLIDO = new Set([4, 6, 8, 11]); // água, penhasco, muro e casa
const HUMANO = '#ffd27a', ECO = '#7fe3c4', TINTA = '#2a1b33';
const entre = (v, a, b) => Math.min(1, Math.max(0, (v - a) / (b - a))), suave = f => f * f * (3 - 2 * f);

/** `J`: o estado do jogo. `chaoEm(x, y)`: o tipo de chão da casa. `alvo()`: a casa que o servidor está mostrando. `medir()`: refaz o zoom. */
export function criarVitrine(J, { calmo, chaoEm, alvo, lugarDe, medir, blocoPronto = () => true, garantirArea = null }) {
  const caixa = document.querySelector('#vitrine'), nome = caixa.querySelector('strong'), linha = caixa.querySelector('p'), elenco = caixa.querySelector('.elenco'), pausa = caixa.querySelector('.pausa');
  let paradas = [], atual = null, desde = 0, parado = calmo, troca = null, veu = 0, montadoCom = null, agora = 0;
  let gente = [], registro = null, festa = null, zoom = 0, visto = '', pintadoEm = -1e9, querPasseio = false;

  // ---------- onde se pode pisar ----------
  const ocupadas = new Set();
  function mapear() {
    const M = J.mundo; ocupadas.clear();
    const por = (x, y) => ocupadas.add(y * M.lado + x);
    for (const s of M.estruturas) por(s.x, s.y);
    for (const q of M.cenario ?? []) { por(q.x, q.y); por(q.x + 1, q.y); }
    for (const k of M.casas) for (let y = k.y; y < k.y + k.a; y++) for (let x = k.x; x < k.x + k.l; x++) por(x, y);
  }
  const livre = (x, y) => !SOLIDO.has(chaoEm(x, y)) && !ocupadas.has(y * J.mundo.lado + x);
  /** A casa mais folgada perto de (cx, cy), com `l` casas livres para cada lado e `a` para cima e para baixo. */
  function folga(cx, cy, raio, l, a) {
    let melhor = { x: cx, y: cy }, nota = -1e9;
    for (let y = cy - raio; y <= cy + raio; y++) for (let x = cx - raio; x <= cx + raio; x++) {
      if (!livre(x, y)) continue; let n = -Math.hypot(x - cx, y - cy) * 0.6;
      for (let j = -a; j <= a; j++) for (let i = -l; i <= l; i++) if (!livre(x + i, y + j)) n -= 3;
      if (n > nota) { nota = n; melhor = { x, y }; }
    }
    return melhor;
  }
  /** Caminho em casas, sem diagonal. Curto de propósito: ninguém sai da praça. */
  function caminho(de, ate, c) {
    const L = J.mundo.lado, k = p => p.y * L + p.x, veio = new Map([[k(de), null]]), fila = [de];
    for (let i = 0; i < fila.length && i < 500; i++) {
      const p = fila[i]; if (p.x === ate.x && p.y === ate.y) { const r = []; for (let q = p; q; q = veio.get(k(q))) r.unshift(q); return r; }
      for (const [a, b] of [[1, 0], [-1, 0], [0, 1], [0, -1]]) { const q = { x: p.x + a, y: p.y + b }; if (Math.abs(q.x - c.x) > 10 || Math.abs(q.y - c.y) > 7 || !livre(q.x, q.y) || veio.has(k(q))) continue; veio.set(k(q), p); fila.push(q); }
    }
    return null;
  }

  // ---------- paradas ----------
  function montar() {
    const M = J.mundo; montadoCom = M; mapear();
    const v = M.lugares.find(l => l.id === 'vila') ?? { x: 80, y: 80, nome: 'Vila do Eco' };
    const chefe = (tipo, perto, onde) => { const c = M.criaturas[tipo]; return c && { id: tipo, tipo, nome: c.nome, linha: `Nível ${c.nivel}, ${onde}. ${FRASES[tipo]}.`, perto, dura: DURA.chefe }; };
    paradas = [{ id: 'vila', nome: v.nome, linha: 'Forja, mercado e fogueira. Aqui nada ataca você.', x: v.x, y: v.y, dura: DURA.vila }, { id: 'agora', nome: 'Agora no vale', dura: DURA.agora }];
    for (const [tipo, id] of Object.entries(LAR)) { const l = M.lugares.find(q => q.id === id), p = l && chefe(tipo, { x: l.x, y: l.y, raio: 8 }, l.nome); if (p) paradas.push(p); }
    for (const q of M.covil?.masmorras ?? []) { const s = M.estruturas.find(e => e.papel === 'Masmorra' && e.nome === q.nome), p = s && chefe(q.chefe, { x: s.x, y: s.y + 4, raio: 4 }, q.nome); if (p) paradas.push(p); }
    if (M.covil?.masmorras?.length) setTimeout(() => { if (!J.id && !registro) carregarFolhasDoCovil(); }, 2500); // depois do que a primeira tela precisa
    if (querPasseio && !registro) for (const p of paradas) if (p.tipo) garantirFolha(p.tipo);
    gente = Array.from({ length: 7 }, (_, i) => passante(v, i));
    atual = paradas[0]; desde = agora; zoom = 0; visto = ''; caixa.hidden = false;
  }
  const deVerdade = () => { const a = alvo(); if (!a) return null; let m = null, d = 2.5; for (const e of J.ent.values()) if (e.k === 'j' && e.v > 0) { const q = Math.hypot(e.x - a.x, e.y - a.y); if (q < d) { d = q; m = e; } } return m; };
  const da = p => (p.id === 'vila' ? true : p.id === 'agora' ? !!deVerdade() : temFolhaPronta(p.tipo));
  function preparar(p) {
    if (!p.tipo) return;
    if (p.tipo) garantirFolha(p.tipo);
    if (!blocoPronto(p.perto.x, p.perto.y)) {
      garantirArea?.(p.perto.x, p.perto.y, 1);
      if (!p.x) { p.x = p.perto.x; p.y = p.perto.y; p.time = []; }
      p.posicionada = false;
      return;
    }
    if (p.posicionada) return;
    p.posicionada = true;
    Object.assign(p, folga(p.perto.x, p.perto.y, p.perto.raio, 4, 2));
    p.time = [[-3, 1, 'espada_lua', 'cota_ferro'], [3, 0, 'espada_ferro', 'gibao_couro'], [-2, 2, 'espada_estelar', 'cota_lua']].filter(([a, b]) => livre(p.x + a, p.y + b)).map(([dx, dy, arma, armadura], i) => ({ dx, dy, eq: { arma, armadura }, a: sortear(), eco: i === 1, i }));
  }
  /** Fecha o véu, faz a mudança no escuro e abre. Sem animação, muda na hora. */
  function trocar(faz) { if (calmo) { faz(); return; } if (troca && !troca.feita) { troca.faz = faz; return; } troca = { t: agora - veu * FECHA, faz, feita: 0 }; }
  function ir(p) { trocar(() => { preparar(p); atual = p; desde = agora; }); }
  function proxima() { const i = paradas.indexOf(atual); for (let k = 1; k <= paradas.length; k++) { const p = paradas[(i + k) % paradas.length]; if (da(p)) { if (p !== atual) ir(p); else desde = agora; return; } } }

  // ---------- quem passeia na praça ----------
  function passante(c, i) {
    const p = { c, a: sortear(), eq: { arma: ['espada_treino', 'espada_cobre', 'espada_ferro'][i % 3], armadura: i % 3 === 2 ? 'gibao_couro' : undefined }, eco: i % 3 === 1, fase: i, dir: 1, via: null, t0: 0, ate: 0 };
    Object.assign(p, sorteada(c)); return p;
  }
  function sorteada(c) { for (let k = 0; k < 40; k++) { const x = c.x + Math.round((Math.random() - 0.5) * 16), y = c.y + Math.round((Math.random() - 0.5) * 10); if (livre(x, y)) return { x, y }; } return { x: c.x, y: c.y }; }
  const PASSO = 330;
  function andar(p, t) {
    if (calmo) return { x: p.x, y: p.y, anda: false };
    if (!p.via) { if (t < p.ate || festa) return { x: p.x, y: p.y, anda: false }; p.via = caminho({ x: p.x, y: p.y }, sorteada(p.c), p.c); p.t0 = t; if (!p.via || p.via.length < 2) { p.via = null; p.ate = t + 1000; return { x: p.x, y: p.y, anda: false }; } }
    const f = (t - p.t0) / PASSO, i = Math.floor(f);
    if (i >= p.via.length - 1) { Object.assign(p, p.via.at(-1)); p.via = null; p.ate = t + 1200 + Math.random() * 4200; return { x: p.x, y: p.y, anda: false }; }
    const a = p.via[i], b = p.via[i + 1]; if (b.x !== a.x) p.dir = b.x > a.x ? 1 : -1;
    return { x: a.x + (b.x - a.x) * (f - i), y: a.y + (b.y - a.y) * (f - i), anda: true };
  }

  // ---------- registro ----------
  /** Põe quem se monta na praça. Sem o mundo ainda, fica para o primeiro quadro que o tiver. */
  function assentar() {
    if (!registro || !J.mundo) return;
    if (montadoCom !== J.mundo) montar(); // o desenho pode nunca ter rodado atrás da página
    const v = paradas[0]; Object.assign(registro, folga(v.x, v.y, 6, 2, 1), { pronto: true, t0: agora }); zoom = innerWidth > 820 && innerHeight > 500 ? 2 : 0; medir();
  }
  /** O personagem que se está montando. Chame de novo a cada mudança; `null` volta ao passeio. */
  function provar(a, comoSeChama = '') {
    if (!a) { if (registro) trocar(() => { registro = null; zoom = 0; atual = paradas[0]; desde = agora; medir(); }); return; }
    if (!registro) {
      agora = performance.now(); // o desenho pode ter ficado parado atrás da página
      registro = { a, nome: comoSeChama, em: -1e9, pronto: false };
      trocar(assentar);
      return;
    }
    if (String(a) !== String(registro.a)) registro.em = agora;
    registro.a = a; registro.nome = comoSeChama;
  }
  /** O personagem ficou pronto: a praça comemora. Resolve quando a cena termina. */
  function festejar() { if (!registro) return Promise.resolve(); festa = { t: agora }; return new Promise(r => { setTimeout(r, calmo ? 1400 : FESTA); }); }
  function encerrar() { registro = festa = troca = null; veu = 0; querPasseio = false; if (zoom) { zoom = 0; medir(); } atual = paradas[0] ?? null; desde = agora; }

  /** O passeio vai aparecer: conta o tempo de agora, não de quando o desenho parou. */
  function acordar() {
    agora = performance.now(); desde = agora; pintadoEm = -1e9; querPasseio = true;
    for (const p of paradas) if (p.tipo) garantirFolha(p.tipo);
  }

  // ---------- por quadro ----------
  /** Um passo por quadro. Devolve o centro da câmera em pixels do mundo, ou null para seguir quem o servidor mostra. */
  function camera(t) {
    agora = t; if (montadoCom !== J.mundo) montar();
    if (registro && !registro.pronto && !troca) assentar();
    if (troca) {
      if (!troca.feita) { veu = entre(t - troca.t, 0, FECHA); if (veu === 1) { troca.feita = t; troca.faz(); } }
      else { veu = 1 - entre(t - troca.feita, SEGURA, SEGURA + ABRE); if (!veu) troca = null; }
    } else if (!registro && !parado && t - desde > atual.dura) proxima();
    if (atual.id === 'agora' && !registro && !deVerdade() && !troca && t - desde > 3000) ir(paradas[0]);
    if (t - pintadoEm > 250) { pintadoEm = t; pintar(); }
    if (registro?.pronto) return { x: registro.x * 16 + 8, y: registro.y * 16 - 4 };
    if (atual?.tipo && !atual.posicionada) preparar(atual);
    if (atual.id === 'agora') return null;
    const f = calmo ? 0 : Math.sin((t - desde) / 5200) * 20; // a câmera nunca fica bem parada
    return atual.tipo ? { x: atual.x * 16 + 8 + f * 0.6, y: atual.y * 16 - 14 } : { x: atual.x * 16 + 8 + f, y: atual.y * 16 + 4 };
  }
  const naPraca = () => registro?.pronto || atual?.id === 'vila';
  /** Onde o personagem do registro está: ele experimenta a roupa andando um pouco para cada lado. */
  function ensaio(t) {
    if (calmo || festa || t - registro.em < 900) return { dx: 0, anda: false, dir: 1 };
    const u = (t - registro.t0) % 9000; if (u < 4200) return { dx: 0, anda: false, dir: 1 };
    const v = (u - 4200) / 4800 * 4; return v < 1 ? { dx: v, anda: true, dir: 1 } : v < 3 ? { dx: 2 - v, anda: true, dir: -1 } : { dx: v - 4, anda: true, dir: 1 };
  }
  /** Todo mundo que a vitrine põe na cena: { z, x, y, eco, f(g, X, Y, Z, sombra) }. */
  function atores(t) {
    const l = [];
    if (naPraca()) for (const p of gente) {
      const { x, y, anda } = andar(p, t); if (registro && Math.abs(x - registro.x) < 2.6 && Math.abs(y - registro.y) < 1.8) continue;
      const pulo = festa && !calmo ? Math.abs(Math.sin((t - festa.t) / 150 + p.fase)) * 4 : 0, vira = festa ? registro.x < x : p.dir < 0;
      l.push({ z: y + 0.01, x, y, eco: p.eco, f: (g, X, Y, Z, sombra) => { sombra(X(x) + 8 * Z, Y(y) + 14.5 * Z, 6); desenharPessoa(g, p.a, p.eq, poseDe(t, { anda, fase: p.fase, calmo }), X(x), Y(y) - Math.round(pulo) * Z, Z, vira); } });
    }
    if (registro?.pronto) {
      const { dx, anda, dir } = ensaio(t), x = registro.x + dx, y = registro.y, golpe = festa ? t - festa.t - 250 : Infinity, salto = calmo ? 0 : Math.sin(entre(t - registro.em, 0, 260) * Math.PI) * 5;
      registro.px = x; l.push({ z: y + 0.03, x, y, f: (g, X, Y, Z, sombra) => { sombra(X(x) + 8 * Z, Y(y) + 14.5 * Z, 6); desenharPessoa(g, registro.a, { arma: 'espada_treino' }, poseDe(t, { anda, golpe: golpe < 0 ? Infinity : golpe, calmo }), X(x), Y(y) - Math.round(salto) * Z, Z, dir < 0); } });
    } else if (atual?.tipo && animacao(atual.tipo)) {
      const p = atual, folha = animacao(p.tipo), u = calmo ? 0 : (t - desde) % CICLO, vira = Math.floor((t - desde) / CICLO) % 2 === 1;
      const quadro = quadroDe(folha, t, { calmo, golpe: u >= BATE ? u - BATE : Infinity, aviso: u >= AVISA && u < BATE ? { passou: u - AVISA, dura: BATE - AVISA } : null });
      l.push({ z: p.y, x: p.x, y: p.y, f: (g, X, Y, Z, sombra) => { sombra(X(p.x) + 8 * Z, Y(p.y) + 14.5 * Z, folha.sombra); desenharQuadro(g, folha, quadro, X(p.x), Y(p.y), Z, vira); } });
      for (const h of p.time) { // avançam, batem e recuam quando a chefe ergue o golpe
        const recua = suave(entre(u, AVISA + 350, AVISA + 850)) * (1 - suave(entre(u, BATE + 350, BATE + 900))), lado = Math.sign(h.dx), x = p.x + h.dx + lado * 1.6 * recua, y = p.y + h.dy;
        const volta = u > BATE + 350 && u < BATE + 900, anda = !calmo && ((u > AVISA + 350 && u < AVISA + 850) || volta), g0 = (u + h.i * 310) % 930, golpe = !calmo && u < AVISA && g0 < 360 ? g0 : Infinity;
        l.push({ z: y + 0.02, x, y, eco: h.eco, f: (g, X, Y, Z, sombra) => { sombra(X(x) + 8 * Z, Y(y) + 14.5 * Z, 6); desenharPessoa(g, h.a, h.eq, poseDe(t, { anda, golpe, fase: h.i, calmo }), X(x), Y(y), Z, anda && !volta ? lado < 0 : lado > 0); } });
      }
    }
    return l;
  }
  /** Quem do servidor não aparece: na luta, a chefe de verdade viria em dobro; no registro, ninguém fica em cima de quem chega. */
  const esconde = e => (registro?.pronto ? e.k === 'j' && Math.abs(e.px - registro.x) < 2 && Math.abs(e.py - registro.y) < 1.5 : !!atual?.tipo && Math.abs(e.px - atual.x) < 8 && Math.abs(e.py - atual.y) < 6);

  function noChao(g, t, X, Y, Z) {
    if (!registro && atual?.tipo && !calmo) { // o mesmo aviso de golpe do jogo
      const u = (t - desde) % CICLO, p = atual; if (u >= AVISA && u < BATE + 160) {
        const l = 5 * 16 * Z, x = X(p.x - 2), y = Y(p.y - 2), f = entre(u, AVISA, BATE), estouro = u >= BATE; g.fillStyle = estouro ? '#fff0c8b0' : '#e0402c48'; g.fillRect(x, y, l, l);
        if (!estouro) { const k = l * f; g.fillStyle = '#e0402c70'; g.fillRect(x + (l - k) / 2, y + (l - k) / 2, k, k); } g.strokeStyle = '#ff7a5c'; g.lineWidth = Z; g.strokeRect(x + Z / 2, y + Z / 2, l - Z, l - Z);
      }
    }
    if (!registro?.pronto) return;
    const cx = X(registro.x) + 8 * Z, cy = Y(registro.y) + 14.5 * Z, anel = (r, cor, alfa) => { g.globalAlpha = alfa; g.strokeStyle = cor; g.lineWidth = Z; g.beginPath(); g.ellipse(cx, cy, r * Z, r * 0.5 * Z, 0, 0, 7); g.stroke(); g.globalAlpha = 1; };
    if (!festa) { anel(15 + (calmo ? 0 : Math.sin(t / 500)), HUMANO, 0.75); return; }
    if (calmo) { anel(20, HUMANO, 1); anel(30, ECO, 0.8); return; }
    for (let k = 0; k < 6; k++) { const f = entre(t - festa.t, 350 + k * 260, 1750 + k * 260); if (f > 0 && f < 1) anel(8 + f * 110, k % 2 ? ECO : HUMANO, 1 - f); } // a terra decora quem chegou
  }
  /** Depois da luz: faíscas e o nome de quem está sendo criado. */
  function noAr(g, t, X, Y, Z, escrever) {
    if (!registro?.pronto) return; const cx = X(registro.px ?? registro.x) + 8 * Z, cy = Y(registro.y) + 4 * Z;
    const faisca = (f, n, alto, longe, semente) => { for (let k = 0; k < n; k++) { const a = k * 2.399 + semente, r = longe * (0.45 + 0.55 * ((k * 7) % 10) / 10); g.globalAlpha = 1 - f; g.fillStyle = k % 3 ? HUMANO : ECO; const l = (k % 2 ? 1 : 2) * Z; g.fillRect(Math.round(cx + Math.cos(a) * r * f * Z), Math.round(cy + (Math.sin(a) * r * 0.6 * f - alto * f + alto * 0.7 * f * f) * Z), l, l); } g.globalAlpha = 1; };
    if (!calmo) {
      const m = entre(t - registro.em, 0, 520); if (m > 0 && m < 1) faisca(m, 12, 14, 24, 0);
      if (festa) for (const [em, s] of [[300, 0], [800, 1], [1300, 2]]) { const f = entre(t - festa.t, em, em + 1300); if (f > 0 && f < 1) faisca(f, 34, 60, 95, s); }
    }
    if (registro.nome && !festa) escrever(registro.nome, cx, Y(registro.y) - (3 + ACIMA) * Z, HUMANO);
  }
  function cortina(g, l, a) { if (veu > 0) { g.globalAlpha = veu; g.fillStyle = TINTA; g.fillRect(0, 0, l, a); g.globalAlpha = 1; } }

  // ---------- legenda e elenco ----------
  function rosto(p) {
    if (p.id === 'agora') { const e = deVerdade(); return e && busto(e.a, e.q[1], 24); }
    return p.tipo ? animacao(p.tipo) && retratoAnimado(animacao(p.tipo)) : icone('ui_mapa');
  }
  function pintar() {
    if (registro) return;
    const vivo = deVerdade(); // só o que existe agora: a folha que não chegou e a hora sem ninguém ficam de fora
    const l = paradas.filter(da), quem = atual.id === 'agora' && vivo, chave = `${l.map(p => p.id)}|${atual.id}|${vivo?.i}|${parado}`;
    nome.textContent = atual.nome;
    linha.textContent = atual.id !== 'agora' ? atual.linha : quem ? `${quem.n}${quem.c === 'a' ? ', jogando por IA,' : quem.c === 'm' ? ', que mora aqui,' : ''} está em ${lugarDe(quem.x, quem.y)?.nome ?? 'campo aberto'}.` : 'Procurando quem está por aí.';
    if (chave === visto) return; visto = chave;
    const foco = elenco.contains(document.activeElement) ? document.activeElement.dataset.id : null;
    elenco.replaceChildren(...l.map(p => { const b = el('button', { type: 'button', title: p.nome, ariaLabel: `Ver ${p.nome}`, ariaPressed: String(p === atual), onclick: () => { if (p !== atual) ir(p); } }, rosto(p)); b.dataset.id = p.id; return b; }));
    if (foco) elenco.querySelector(`[data-id="${foco}"]`)?.focus();
    pausa.textContent = parado ? 'Seguir' : 'Parar'; pausa.setAttribute('aria-label', parado ? 'Seguir o passeio' : 'Parar o passeio');
  }
  pausa.addEventListener('click', () => { parado = !parado; desde = agora; pintar(); });

  return { acordar, camera, atores, esconde, noChao, noAr, cortina, provar, festejar, encerrar, zoom: () => zoom };
}
