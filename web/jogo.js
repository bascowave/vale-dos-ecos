// Cliente: conexão, desenho e entrada. As regras vivem no servidor; aqui só se mostra e se pede.
import { CRIATURA, CORES_MINIMAPA, ESTRUTURA, RECURSO, TAM_BLOCO, azar, casa, desenharCardume, desenharFogueira, desenharVolta, icone, pintarBloco } from './pintura.js';
import { animacao, atrasoContato, desenharQuadro, quadroDe, statsFolhas, vestirComo } from './animacao.js';
import { decodificarVisualLink } from './aparencia.js';
import { abrirCriador, abrirRegistro } from './criador.js';
import { arDe } from './atmosfera.js';
import { criarMotorIluminacao } from './iluminacao.js';
import { criarGerenciadorBlocos } from './blocos_mapa.js';
import { GALERIAS, LUZES, carregarFolhas, desenharEnfeite, desenharGrande, desenharSulco, espalharEnfeites, espalharMoldura, marcasDaHistoria, pecaDaHistoria, quadroGrande, rasa, spriteEnfeiteInfo, spriteGrandeInfo, statsCenario, tapa, temSulco } from './cenario.js';
import { PORTEIRA, desenharPorteira, porteiraAberta } from './porteira.js';
import { OBRAS, carregarObras, chaoSobObras, desenharCasa, encobre, folhaObras, naNeve } from './construcoes.js';
import { criarAudio } from './audio.js';
import { criarCena } from './cena.js';
import { criarCovil } from './covil.js';
import { el } from './dom.js';
import { abrirConfirmacaoExclusao, abrirDesafioExclusaoMfa, abrirExclusao } from './excluir.js';
import { criarMusica } from './musica.js';
import { criarPaineis } from './paineis.js';
import { decorarMapaBase, desenharMinimapaHud, renderizarMapaBase } from './mapa_arte.js';
import { LADO as PESSOA_LADO, SOLA as PESSOA_SOLA } from './corpo.js';
import { ACIMA, ATRASO_GOLPE_PESSOA, CICLO_BATIDA, CICLO_COLETA, CONTATO_BATIDA, CONTATO_COLETA, desenharPessoa, encerrarQuadroRender, enfileirarPreAquecimento, iniciarQuadroRender, limparCacheRender, pessoa, pessoaEmCache, poseDe, statsCache } from './personagem.js';
import { getConfigGPU, setModoGPU } from './gpu_paleta.js';
import { medidor, criarRelogioQuadros } from './medidor.js';
import { atrasoDe, desenharReflexos, lembrar, noLago } from './reflexo.js';
import { criarRede } from './rede.js';
import { criarVitrine } from './vitrine.js';
import { abrirTrocaSenha, ligarAcesso, pedir, tinhaAntigo, trocarAntigo } from './sessao.js';
import { abrirSeguranca, garantirStepUp } from './seguranca.js';
import { blocoSocial, concluirSocial, iniciarApple, iniciarGoogle, lerRetornoSocial, nomeProvedor, provedores } from './social.js';

const $ = s => document.querySelector(s);
const cv = $('#tela'), g = cv.getContext('2d', { alpha: false }) || cv.getContext('2d'), mini = $('#mini'), gm = mini.getContext('2d');
const SEM_SOMBRA = () => {};
const HUMANO = '#ffd27a', ECO = '#7fe3c4';
export const J = {
  mundo: null, eu: null, id: null, nome: '', temChave: false, ausencia: null, mercado: null, chaveNova: '', acesso: null, acessoErro: false, mfa: null, grupo: { membros: [], convites: [], lider: null },
  dentro: tinhaAntigo() || localStorage.getItem('vale.dentro') === '1', enviar, api: pedir, avisar, // dentro: só diz se vale mostrar o portal; quem decide é o servidor, pelo cookie
  lugarDe, minimapa: null, mapaBase: null, ent: new Map(),
};
let mapaTudoEmCurso = false, mapaTudoEm = -Infinity;
J.garantirMapaBase = () => {
  if (!mapaTudoEmCurso && gerenciadorBlocos && !gerenciadorBlocos.stats().completo) {
    const agora = performance.now();
    if (agora - mapaTudoEm >= 1000) {
      mapaTudoEmCurso = true;
      mapaTudoEm = agora;
      const gb = gerenciadorBlocos;
      Promise.resolve(gb.garantirTudo()).finally(() => {
        if (gerenciadorBlocos === gb) mapaTudoEmCurso = false;
      });
    }
  }
  return (J.mapaBase ??= J.minimapa ? decorarMapaBase(J.minimapa) : chao && J.mundo ? renderizarMapaBase(chao, J.mundo.lado, J.mundo.casas, J.mundo.estruturas, J.mundo.lugares, { cenario: J.mundo.cenario, ondeRecursos: J.mundo.ondeRecursos }) : null);
};
let doGrupo = new Set();
const apanhou = new Map(); // último golpe em cada ponto defendido de um evento
const comRecurso = new Map(); // (y * lado + x) -> quantidade de nós de recurso na casa
let chao = null, chaoVisto = null, blocos = new Map(), gerenciadorBlocos = null, timerAtualizaMapa = null, timerMinimapa = null, idleMinimapa = 0, ultimoBlocoCam = -1, casas = [], neveCasas = [], enfeites = new Map(), molduraMapa = [], cenarioComMoldura = [], salasCache = [], luzesEnfeites = [], cam = { x: 80 * 16, y: 80 * 16, pronta: false }, alvoCam = null;
const iluminacao = criarMotorIluminacao();
let qualidadeTravada = false;
const semMouse = matchMedia('(hover: none)');
const dprNativo = () => devicePixelRatio || 1;
const dprTeto = () => Math.min(dprNativo(), (semMouse.matches || innerWidth <= 900) ? 2 : dprNativo());
let dprEfetivo = dprTeto(), escalaTravada = false, cooldownDprAte = 0;
const relogioQuadros = criarRelogioQuadros();
let ultimoP95 = 0, ultimoFps = 0, janelasLentas = 0, janelasLeves = 0, dtsSoma = 0;
const dts = [], filaContato = [], relogioAcao = new Map(), tirosPend = new Map();
let Z = 3, W = 0, H = 0, flutuantes = [], perigos = [], tiros = [], baloes = new Map(), sussurros = [], rato = { x: -1, y: -1 }, marca = null, relogioGolpe = new Map(), relogioAviso = new Map(), relogioComemorar = new Map();
const paineis = criarPaineis(J);
const calmo = matchMedia('(prefers-reduced-motion: reduce)').matches;
const musica = criarMusica();
const som = criarAudio();
J.musica = musica;
J.som = som;
setTimeout(() => som.preaquecer(), 60);
let emCena = false, equipadoAntes = null, ultimoOficioEm = -1e9, quedaTocadaEm = -1e9;
const naVista = (wx, wy) => {
  if (document.hidden || intro || aguardandoIntro || !J.id || document.body.classList.contains('fora')) return false;
  const eu = J.ent.get(J.id), cx = cam.pronta ? cam.x / 16 : eu?.px ?? wx, cy = cam.pronta ? cam.y / 16 : eu?.py ?? wy;
  const rx = W ? W / (32 * Z) + 2 : 16, ry = H ? H / (32 * Z) + 2 : 12;
  return Math.abs(wx - cx) <= rx && Math.abs(wy - cy) <= ry;
};
const distDe = (wx, wy) => {
  const eu = J.ent.get(J.id), cx = eu?.px ?? cam.x / 16, cy = eu?.py ?? cam.y / 16;
  return Math.hypot(wx - cx, wy - cy);
};
const ganhoAcao = meu => (!meu ? 0.72 : (paineis.agenteJoga() && (!$('#painel').hidden || emCena) ? 0.45 : 1));
const sincronizarAtenuacao = () => musica.atenuar(!!J.eu?.caido || emCena);
const aoSomCovil = (tipo, x, y) => {
  if (tipo === 'estouro' && naVista(x, y)) som.perigo('estouro', { dist: distDe(x, y), canal: 'estouro:covil' });
  else if (tipo === 'vitoria') som.marco('evento_vitoria', { dist: 0 });
  else if (tipo === 'derrota') som.marco('evento_derrota', { dist: 0 });
  else if (tipo === 'chefe') som.chefe(x, { dist: 0, canal: 'chefe:covil' });
};
const cena = criarCena(J, {
  calmo,
  aoMudar: ativo => { emCena = ativo; sincronizarAtenuacao(); },
  aoClimax: chefeTipo => { if (!calmo) som.chefe(chefeTipo, { dist: 0, ganho: 0.55, canal: 'chefe:cena' }); },
}), covil = criarCovil(J, { avisar, calmo, cena, aoSom: aoSomCovil });
J.covilChefeId = () => covil.chefeAtivoId?.();
J.covilEmLuta = () => covil.emLuta?.();
let intro = null, aguardandoIntro = false;
const vitrine = criarVitrine(J, {
  calmo,
  chaoEm: (x, y) => chao?.[y * J.mundo.lado + x],
  alvo: () => alvoCam,
  lugarDe,
  medir,
  blocoPronto: (x, y) => !gerenciadorBlocos || gerenciadorBlocos.blocoCarregado(x >> 4, y >> 4),
  garantirArea: (x, y, r) => gerenciadorBlocos?.garantirArea(x, y, r),
});
const naEntrada = () => !J.id && !intro && document.body.classList.contains('fora');
/** Nestes momentos o #portal é a coluna de sempre, com o vale ao lado. Fora deles, a página de entrada é opaca. */
const emColuna = () => ['registrando', 'partindo', 'em-intro'].some(c => document.body.classList.contains(c));
const passeando = () => document.body.classList.contains('passeando');
function sincronizarMusica() {
  const modo = document.body.classList.contains('fora') || intro || aguardandoIntro ? 'login' : 'jogo';
  musica.definirModo(modo);
  if (typeof pintarSom === 'function') pintarSom();
}
const GESTOS = ['pointerdown', 'touchend', 'click', 'keydown']; // mantém listeners ativos p/ recuperar após bloqueio/ligação no mobile
const audioRodando = a => a.getCtx()?.state === 'running';
function destravarSom() {
  const parados = [musica, som].filter(a => !audioRodando(a));
  if (parados.length && parados.map(a => a.desbloquear()).some(Boolean)) sincronizarMusica();
}
for (const g of GESTOS) addEventListener(g, destravarSom, { passive: true });
/** A introdução só é baixada por quem vai criar um personagem ou pede para rever. Se não vier, joga-se sem ela. */
const baixarIntroducao = () => import('./introducao.js');
async function assistir(depois) {
  if (intro) { aguardandoIntro = false; return; }
  try {
    const { criarIntroducao } = await baixarIntroducao();
    if (!intro) {
      intro = criarIntroducao(J, { calmo, chaoEm: (x, y) => chao?.[y * J.mundo.lado + x], aoFim: () => { intro = null; aguardandoIntro = false; sincronizarMusica(); depois?.(); } });
    }
    aguardandoIntro = false;
    sincronizarMusica();
  } catch (e) { aguardandoIntro = false; sincronizarMusica(); console.warn('Sem introdução:', e.message); }
}

function marcarRecurso(e, delta) {
  if (!e || e.k !== 'r' || !J.mundo) return;
  const k = e.y * J.mundo.lado + e.x;
  const c = (comRecurso.get(k) ?? 0) + delta;
  if (c <= 0) comRecurso.delete(k); else comRecurso.set(k, c);
}
function limparEntidades() {
  J.ent.clear();
  comRecurso.clear();
  filaContato.length = 0;
  tirosPend.clear();
  relogioAcao.clear();
}

// ---------- rede ----------
/** Devolve se a mensagem saiu. Sem conexão, avisa que nada foi feito. */
function enviar(m) {
  if (!caiu && rede.enviar(m)) return true;
  const silencioso = (m.t === 'dir' && !m.x && !m.y);
  if (J.id && !silencioso && performance.now() - semRedeEm > 3000) { semRedeEm = performance.now(); avisar('Sem conexão: isso não foi feito.', 'ruim'); }
  return false;
}
let caiu = false, semRedeEm = -1e9, reciboEm = -1e9, semSessao = false, recemEntrou = false, motivoRede = '';
const FAIXA_MUITAS_ABAS = 'Muitas abas abertas nesta conta. Feche uma delas; esta entra sozinha em até 1 minuto.';
/** Faixa que fica na tela enquanto o vale não responde ou o personagem ainda não entrou. `motivo` é 'muitas_abas' na espera do fechamento 4029. */
function faixa(c = caiu, motivo = '') {
  caiu = c; motivoRede = c ? motivo : '';
  const espera = motivoRede === 'muitas_abas' ? FAIXA_MUITAS_ABAS : 'Sem conexão. Tentando voltar…';
  const f = $('#rede'), texto = !J.dentro || (J.id && !caiu) ? '' : caiu ? espera : 'Entrando no vale…';
  if (f.textContent !== texto) f.textContent = texto; f.className = (caiu ? 'ruim' : '') + (J.id ? '' : ' centro');
}
/** Alcance em casas (meia largura × meia altura + 4 de folga, limitado a [11..22]×[11..17]). */
export function calcularAlcanceTela() {
  const r = dprEfetivo;
  const w = W || Math.round(innerWidth * r);
  const h = H || Math.round(innerHeight * r);
  const pisoZ = Math.max(1, Math.ceil(Math.max(w / (44 * 16), h / (34 * 16))));
  const z = (W && H) ? Z : Math.max(pisoZ, Math.ceil(Math.max(w / (46 * 16), h / (30 * 16))), Math.round(Math.min(w / (24 * 16), h / (15 * 16))));
  const rx = Math.max(11, Math.min(22, Math.ceil(w / (32 * z)) + 4));
  const ry = Math.max(11, Math.min(17, Math.ceil(h / (32 * z)) + 4));
  return { rx, ry };
}
J.calcularAlcanceTela = calcularAlcanceTela;

function podarTirosPend(t) {
  for (const [k, arr] of tirosPend) {
    const vivos = arr.filter(p => t - p.t <= 120);
    if (vivos.length) tirosPend.set(k, vivos); else tirosPend.delete(k);
  }
}

function podarTransientes(t = performance.now()) {
  perigos = perigos.filter(p => t < p.ate + 160);
  tiros = tiros.filter(p => t - p.t < 220);
  sussurros = sussurros.filter(s => t - s.t < 6000);
  flutuantes = flutuantes.filter(f => t - f.t < 1100);
  filaContato.length = 0;
  relogioAcao.clear();
  podarTirosPend(t);
  for (const [id, b] of baloes) if (t > b.ate) baloes.delete(id);
  for (const [id, rg] of relogioGolpe) if (t - rg.t > 5000) relogioGolpe.delete(id);
  for (const [id, em] of relogioComemorar) if (t - em > 2000) relogioComemorar.delete(id);
  for (const [k, em] of apanhou) if (t - em > 5000) apanhou.delete(k);
  for (const [id, a] of relogioAviso) if (t - a.t > Math.max(5000, (a.dura ?? 0) + 1000)) relogioAviso.delete(id);
  covil.podar(t);
}
function reiniciarRelogioQuadros() {
  relogioQuadros.invalidar();
  dts.length = 0;
  dtsSoma = 0;
}
function onVisibilidade(oculto) {
  reiniciarRelogioQuadros();
  podarTransientes(performance.now());
  if (oculto) { filaContato.length = 0; tirosPend.clear(); som.pararTudo(); return; }
  paineis.aoVoltarFoco(true);
}
addEventListener('pagehide', reiniciarRelogioQuadros);
addEventListener('pageshow', (e) => { if (e?.persisted) reiniciarRelogioQuadros(); });
document.addEventListener('freeze', reiniciarRelogioQuadros);
document.addEventListener('resume', reiniciarRelogioQuadros);

const rede = criarRede({
  onMensagem: receber,
  onConexao: (ok, motivo) => { if (!ok) recemEntrou = false; faixa(!ok, motivo || ''); },
  onResetEntidades: limparEntidades,
  onVisibilidade,
  antesDeConectar: trocarAntigo,
  comandoEntrada: () => (semSessao ? { t: 'assistir' } : { t: 'entrar' }),
  calcularViewport: calcularAlcanceTela,
});
function conectar() { rede.conectar(); }
/** O servidor lê o cookie quando a conexão abre: depois de entrar ou sair, abre outra. */
function reconectar() { faixa(); rede.reconectar(); }
function guardarDentro(sim) { J.dentro = sim; if (sim) localStorage.setItem('vale.dentro', '1'); else localStorage.removeItem('vale.dentro'); }
function sessaoTerminou() {
  semSessao = true;
  const jaFora = !J.id && !J.dentro; // nunca entrou: não há o que desfazer, e o passeio ou o criador abertos continuam
  if (J.dentro) $('#acesso-erro').textContent = recemEntrou ? 'O navegador não guardou a sessão. Libere os cookies deste endereço e entre de novo.' : 'Sua sessão terminou. Entre de novo.';
  recemEntrou = false; guardarDentro(false); if (J.id) paineis.fechar(); if (!jaFora) paraFora(); enviar({ t: 'assistir' });
}
let trocandoSenha = false, sessaoCaiuNaTroca = false;
function receber(m) {
  const t = performance.now(); if (caiu) faixa(false);
  switch (m.t) {
    case 'mundo': {
      if (J.mundo && J.mundo.versao !== m.versao) { location.reload(); return; } // o jogo foi atualizado com esta aba aberta: a tela antiga não entende o servidor novo
      m.cenario = Array.isArray(m.cenario) ? m.cenario : [];
      if (m.eventos?.criaturas) {
        for (const [k, c] of Object.entries(m.eventos.criaturas)) {
          Object.defineProperty(m.criaturas, k, { value: { ...c, chefe: true }, configurable: true, enumerable: false });
        }
        paineis.ligarEventos();
      } // fora das listas do jogo comum: não viram opção de caça nem de ranking
      if (m.desafios) {
        for (const [k, d] of Object.entries(m.desafios)) {
          Object.defineProperty(m.criaturas, k, { value: { ...d.ficha, chefe: true }, configurable: true, enumerable: false });
          vestirComo(k, d.base);
          CRIATURA[k] = CRIATURA[d.base];
        }
      }
      const fallbackCompleto = !!J.mundo && J.mundo.versao === m.versao && !m.mapaBlocosUrl && !!gerenciadorBlocos && !gerenciadorBlocos.stats().completo && !!m.chao;
      const jaMontado = !!J.mundo && J.mundo.versao === m.versao && !!chao && !fallbackCompleto;
      J.mundo = m;
      if (m.covil) covil.ligar(m.covil);
      if (!jaMontado) {
        chao = m.chao instanceof Uint8Array
          ? m.chao
          : Uint8Array.from(atob(m.chao), c => { const v = c.charCodeAt(0); return v < 15 ? v : 0; });
        const atualizarChaoVisto = () => {
          if (!J.mundo || !chao) return;
          chaoVisto = chaoSobObras(chao, J.mundo.lado, J.mundo.casas);
          gerenciadorBlocos?.definirChaoPintura(chaoVisto);
        };
        const pintarBlocoComSalas = (c, l, bx, by) => pintarBloco(c, l, bx, by, { salas: salasCache });
        const atualizarDecoracaoMapa = () => {
          if (!J.mundo || !chao) return;
          atualizarChaoVisto();
          salasCache = (J.mundo?.covil?.masmorras ?? []).filter(q => q.sala).map(q => ({ id: q.id, ...q.sala }));
          casas = J.mundo.casas.map((k, i) => {
            const neve = naNeve(chao, J.mundo.lado, k);
            if (casas[i] && neveCasas[i] === neve && casas[i].x === k.x && casas[i].y === k.y && casas[i].l === k.l && casas[i].a === k.a) return casas[i];
            neveCasas[i] = neve;
            return { ...k, img: casa(k.l, k.a, k.cor, neve) };
          });
          enfeites = espalharEnfeites(J.mundo, chao, azar);
          molduraMapa = espalharMoldura(J.mundo, chao, azar);
          cenarioComMoldura = [...(J.mundo.cenario ?? []), ...molduraMapa];
          luzesEnfeites = [];
          for (const [idx, nome] of enfeites) if (LUZES[nome]) luzesEnfeites.push([idx, nome]);
        };
        const agendarMinimapa = () => {
          if (timerMinimapa !== null) return;
          timerMinimapa = setTimeout(() => {
            timerMinimapa = null;
            if (typeof requestIdleCallback === 'function') {
              idleMinimapa = requestIdleCallback(() => { idleMinimapa = 0; if (J.mundo && chao) fazerMinimapa(); }, { timeout: 500 });
            } else if (J.mundo && chao) {
              fazerMinimapa();
            }
          }, 2000);
        };
        gerenciadorBlocos?.destruir();
        if (timerAtualizaMapa !== null) { clearTimeout(timerAtualizaMapa); timerAtualizaMapa = null; }
        if (timerMinimapa !== null) { clearTimeout(timerMinimapa); timerMinimapa = null; }
        if (idleMinimapa && typeof cancelIdleCallback === 'function') { cancelIdleCallback(idleMinimapa); idleMinimapa = 0; }
        mapaTudoEmCurso = false;
        mapaTudoEm = -Infinity;
        neveCasas = [];
        casas = [];
        gerenciadorBlocos = criarGerenciadorBlocos({
          lado: m.lado,
          urlBlocos: m.mapaBlocosUrl || '',
          chao,
          blocosIniciais: m.blocosIniciais || null,
          pintarFn: pintarBlocoComSalas,
          aoAtualizar: () => {
            atualizarChaoVisto();
            if (timerAtualizaMapa === null) {
              timerAtualizaMapa = setTimeout(() => { timerAtualizaMapa = null; atualizarDecoracaoMapa(); }, 400);
            }
            agendarMinimapa();
          },
          aoCompletar: () => {
            if (timerAtualizaMapa !== null) { clearTimeout(timerAtualizaMapa); timerAtualizaMapa = null; }
            if (timerMinimapa !== null) { clearTimeout(timerMinimapa); timerMinimapa = null; }
            if (idleMinimapa && typeof cancelIdleCallback === 'function') { cancelIdleCallback(idleMinimapa); idleMinimapa = 0; }
            atualizarDecoracaoMapa();
            fazerMinimapa();
            rede.salvarMapaCompleto?.(chao);
          },
          aoLimiteTaxa: () => {
            const gb = gerenciadorBlocos;
            rede.baixarMapaCompleto?.().then(novoChao => {
              if (!novoChao || gerenciadorBlocos !== gb || !J.mundo) return;
              chao = novoChao;
              mapaTudoEmCurso = false;
              mapaTudoEm = -Infinity;
              if (timerAtualizaMapa !== null) { clearTimeout(timerAtualizaMapa); timerAtualizaMapa = null; }
              if (timerMinimapa !== null) { clearTimeout(timerMinimapa); timerMinimapa = null; }
              if (idleMinimapa && typeof cancelIdleCallback === 'function') { cancelIdleCallback(idleMinimapa); idleMinimapa = 0; }
              gb?.destruir();
              gerenciadorBlocos = null;
              ultimoBlocoCam = -1;
              blocos.clear();
              atualizarDecoracaoMapa();
              fazerMinimapa();
            });
          },
        });
        ultimoBlocoCam = -1;
        blocos.clear();
        atualizarDecoracaoMapa();
        fazerMinimapa();
      }
      break;
    }
    case 'entrou':
      if (registro) { registro.tirar(); registro = null; }
      fecharPasseio(false); vitrine.encerrar(); document.body.classList.remove('partindo', 'chegando');
      quadroRanking.close();
      if (J.id !== m.id) paineis.novoPersonagem();
      semSessao = false; recemEntrou = false; guardarDentro(true); J.id = m.id; J.nome = m.nome; J.temChave = m.chave; J.ausencia = m.ausencia; cam.pronta = false; document.body.classList.remove('fora'); $('#jogo').hidden = false; if (!localStorage.getItem('vale.ensino')) paineis.ensinar(); faixa(); $('#f-nome').textContent = m.nome; $('#f-nome').classList.toggle('longo', m.nome.length > 11);
      paineis.limparConversa(); for (const e of m.eventos) paineis.diario(e); paineis.boasVindas(m.ausencia); paineis.conquistas.entrou(); sincronizarMusica();
      if (visualDoLink) avisar('Visual do link carregado: abra Perfil → Mudar visual para experimentar.', 'bom');
      break;
    case 'sessao_invalida': if (trocandoSenha) { sessaoCaiuNaTroca = true; break; } sessaoTerminou(); break;
    case 'eu': {
      const eq = m.equipado ?? {};
      if (equipadoAntes) {
        if (eq.arma !== equipadoAntes.arma) som.cortar('arma:' + J.id);
        if (eq.armadura !== equipadoAntes.armadura) som.cortar('escudo:' + J.id);
        if (['machado', 'picareta', 'vara', 'foice'].some(k => eq[k] !== equipadoAntes[k])) som.cortar('coleta:' + J.id);
      }
      equipadoAntes = { ...eq };
      J.eu = m; m.recebido = t; paineis.atualizar(); $('#queda').hidden = !m.caido; sincronizarAtenuacao(); if (!m.caido) $('#q-causa').textContent = $('#q-dica').textContent = ''; else $('#q-causa').textContent ||= 'Voltando para a vila…'; break;
    }
    case 'q':
      if (m.reset) limparEntidades();
      for (const id of m.s) {
        const old = J.ent.get(id);
        if (old) { marcarRecurso(old, -1); J.ent.delete(id); }
      }
      for (const n of m.e) {
        const a = J.ent.get(n.i);
        if (!a) {
          const novo = { ...n, px: n.x, py: n.y, ax: n.x, ay: n.y, t0: 0, dir: 1, ate: 0 };
          J.ent.set(n.i, novo);
          marcarRecurso(novo, 1);
          if (novo.k === 'j' && novo.a) enfileirarPreAquecimento(novo.a, { arma: novo.q?.[0], armadura: novo.q?.[1] });
          continue;
        }
        const eraRec = a.k === 'r';
        const mudouCasa = a.x !== n.x || a.y !== n.y;
        if (eraRec && (mudouCasa || n.k !== 'r')) marcarRecurso(a, -1);
        if (mudouCasa) {
          if (n.x !== a.x) a.dir = n.x > a.x ? 1 : -1;
          const salto = Math.max(Math.abs(n.x - a.px), Math.abs(n.y - a.py)) > 3 || !n.d;
          a.ax = salto ? n.x : a.px; a.ay = salto ? n.y : a.py; a.t0 = t; a.dur = Math.max(60, n.d || 100); a.ate = t + a.dur + 85;
        }
        if (eraRec && n.k === 'r' && !mudouCasa && !a.g && n.g) a.voltou = t;
        Object.assign(a, n);
        if (a.k === 'r' && (!eraRec || mudouCasa)) marcarRecurso(a, 1);
      }
      for (const f of m.f) efeito(f, t);
      if (m.cam) alvoCam = { x: m.cam[0], y: m.cam[1] };
      break;
    case 'evento': paineis.diario(m);
      if (m.tipo === 'conquista') { avisar(m.texto, 'bom'); paineis.conquistas.pedir(); }
      if (m.tipo === 'morte') { setTimeout(() => { if (J.eu?.caido) tocarQuedaEu(performance.now()); }, 90); const comida = Object.keys(J.eu?.mochila ?? {}).some(k => J.mundo.itens[k].cura); $('#q-causa').textContent = m.texto; $('#q-dica').textContent = comida ? 'Tente um alvo mais fraco ou um equipamento melhor.' : 'Leve comida na mochila: seu personagem come sozinho quando a vida baixa.'; }
      if (m.tipo === 'oficio') { if (/consertad/i.test(m.texto)) som.oficio('conserto', { dist: 0, canal: 'oficio:' + J.id }); else if (t - ultimoOficioEm > 400) som.oficio('bancada', { dist: 0, canal: 'oficio:' + J.id }); }
      if (m.tipo === 'plano_concluido' && performance.now() - reciboEm < 1000) break; // o recibo já disse que terminou
      if (m.tipo === 'venda') { reciboEm = performance.now(); if (!m.texto.startsWith('Nada')) som.marco('moedas_venda', { dist: 0 }); avisar(m.texto, m.texto.startsWith('Nada') ? '' : 'bom'); paineis.vendeu(); }
      else if (['nivel', 'patente', 'contrato', 'contrato_pronto', 'missao', 'chefe', 'plano_concluido', 'primeiros', 'premio'].includes(m.tipo)) {
        if (m.tipo === 'patente') som.marco('subir_patente', { dist: 0 });
        else if (m.tipo === 'chefe') som.marco('evento_vitoria', { dist: 0 });
        else if (['contrato', 'contrato_pronto', 'missao', 'primeiros', 'premio'].includes(m.tipo)) som.marco('missao_pronta', { dist: 0 });
        avisar(m.texto, 'bom');
      } else if (['plano_falhou', 'aviso', 'luta'].includes(m.tipo)) {
        if (m.tipo === 'aviso' && /quebrou|para quebrar/i.test(m.texto)) som.perigo('quebra', { dist: 0, canal: 'quebra:eu' });
        else if (m.tipo === 'luta' && /enfureceu/i.test(m.texto)) som.marco('furia', { dist: 0 });
        avisar(m.texto, 'ruim');
      } else if (['mercado', 'pedido', 'humano', 'grupo', 'resposta_grupo', 'convite', 'ocorrencia', 'evento_cancelado', 'folego'].includes(m.tipo)) {
        if (m.tipo === 'mercado') som.marco('moedas_venda', { dist: 0 });
        avisar(m.texto);
      }
      break; // evento_fim tem cartão próprio
    case 'chat': paineis.chat(m); break;
    case 'grupo': J.grupo = m; doGrupo = new Set(m.membros.map(q => q.i)); paineis.grupoMudou(); break;
    case 'perfil': paineis.perfilChegou(m); break;
    case 'mercado': J.mercado = m; paineis.atualizar(); break;
    case 'conquistas': paineis.conquistasChegaram(m); break;
    case 'progresso': J.progresso = m.p; paineis.andou(); break;
    case 'sessao': paineis.sessaoChegou(m); break;
    case 'jornada': paineis.jornadaChegou(m); break;
    case 'licoes': paineis.licoesChegaram(m); break;
    case 'previa': paineis.planos.chegou(m); break;
    case 'rota': J.rota = m; paineis.rotaChegou(); break;
    case 'ocorrencias': paineis.ev.chegou(m); paineis.agenda.pintar(); break;
    case 'chefes': paineis.agenda.chegou(m); break;
    case 'covil': covil.chegou(m); break;
    case 'eventos': paineis.ev.pessoal(m); break;
    case 'resultado':
      if (m.estado === 'concluida') som.marco('evento_vitoria', { dist: 0 });
      else if (m.estado === 'fracassada') som.marco('evento_derrota', { dist: 0 });
      paineis.ev.resultado(m); break;
    case 'erro': avisar(m.texto, 'ruim'); break;
  }
}
function avisar(texto, classe = '') {
  const s = String(texto ?? '');
  const curto = s.length > 120 ? s.slice(0, 117).trimEnd() + '…' : s;
  const d = document.createElement('div'); d.textContent = curto; d.className = classe; d.onclick = () => d.remove();
  const a = $('#avisos'); a.append(d); while (a.children.length > 3) a.firstChild.remove();
  setTimeout(() => d.remove(), Math.min(3600, Math.max(2200, 1900 + curto.length * 22)));
}
function efeito(f, t) {
  if (f.k === 'pedra_batch') {
    if (!document.hidden) {
      covil.efeito(f.pedras ? f : { ...f, pedras: f.pontos ?? [] }, t);
      if (covil.dentro()) som.perigo('aviso', { dist: 0, canal: 'aoe:covil' });
    }
    return;
  }
  if (document.hidden) {
    if (f.k === 'pose' || f.k === 'abrigo') covil.efeito(f, t);
    return;
  }
  const cor = { dano: f.i === J.id ? '#ff8f78' : '#fff6e0', cura: '#a5e887', nivel: HUMANO };
  if (f.k === 'dano') {
    const a = J.ent.get(f.i), de = f.de ? J.ent.get(f.de) : null;
    let veioDeTiro = false;
    const tKey = `${f.x},${f.y}`, candTiros = tirosPend.get(tKey);
    if (candTiros?.length) {
      const vivos = candTiros.filter(p => t - p.t <= 120);
      let idx = de ? vivos.findIndex(p => p.dx === de.x && p.dy === de.y) : -1;
      if (idx < 0 && vivos.length) idx = 0;
      if (idx >= 0) { veioDeTiro = true; vivos.splice(idx, 1); }
      if (vivos.length) tirosPend.set(tKey, vivos); else tirosPend.delete(tKey);
    }
    const av = de?.k === 'c' ? relogioAviso.get(de.i) : null;
    const emPosAviso = !!(av && Math.abs(t - (av.t + av.dura)) <= 130);
    const danoAmbiental = !!(de?.k === 'c' && de.t === 'lanterneira_gelo' && a && Math.max(Math.abs(a.x - de.x), Math.abs(a.y - de.y)) > 1);
    if (f.de && !veioDeTiro && !emPosAviso && !danoAmbiental) {
      const prev = relogioGolpe.get(f.de);
      relogioGolpe.set(f.de, { t, n: prev ? (prev.n + 1) : 1 });
    }
    let atraso = 0;
    if (veioDeTiro) atraso = 220;
    else if (de?.k === 'j') atraso = ATRASO_GOLPE_PESSOA;
    else if (de?.k === 'c') {
      if (danoAmbiental) atraso = 0;
      else if (emPosAviso) atraso = Math.max(0, av.t + av.dura - t);
      else atraso = animacao(de.t) ? atrasoContato(de.t) : 45;
    }
    const aSnap = a ? { i: a.i, k: a.k, t: a.t, px: a.px, py: a.py, q: a.q } : null;
    const deSnap = de ? { i: de.i, k: de.k, t: de.t, q: de.q } : null;
    filaContato.push({ em: t + atraso, i: f.i, de: f.de, x: f.x, y: f.y, v: f.v, cor: cor.dano, veioDeTiro, aSnap, deSnap });
  } else if (f.k === 'veneno') {
    flutuantes.push({ x: f.x, y: f.y, s: String(f.v), cor: '#b6e36a', t }); const a = J.ent.get(f.i); if (a) a.ferido = t;
    if (f.i === J.id || naVista(f.x, f.y)) som.perigo('veneno', { dist: f.i === J.id ? 0 : distDe(f.x, f.y), canal: 'veneno:' + f.i });
  } else if (f.k === 'aviso') {
    perigos.push({ x: f.x, y: f.y, r: f.r, t, ate: t + f.ms, estourou: false }); relogioAviso.set(f.i, { t, dura: f.ms });
    if (naVista(f.x, f.y)) som.perigo('aviso', { dist: distDe(f.x, f.y), canal: 'aviso:' + (f.i || 'chao') });
  } else if (f.k === 'tiro') {
    podarTirosPend(t);
    tiros.push({ x: f.x, y: f.y, de: f.de, t });
    const tKey = `${f.x},${f.y}`, arr = tirosPend.get(tKey) ?? [];
    arr.push({ dx: f.de?.[0], dy: f.de?.[1], t });
    tirosPend.set(tKey, arr);
    if (naVista(f.x, f.y) || (f.de && naVista(f.de[0], f.de[1]))) som.perigo('tiro', { dist: distDe(f.x, f.y), canal: 'tiro:' + (f.de ? f.de[0] + ',' + f.de[1] : 'x') });
  } else if (f.k === 'cura') {
    flutuantes.push({ x: f.x, y: f.y, s: '+' + f.v, cor: cor.cura, t });
    const a = J.ent.get(f.i), meu = f.i === J.id;
    if (meu || naVista(f.x, f.y)) {
      if (a?.k === 'c') som.mobAtaque(a.t, { dist: distDe(f.x, f.y), canal: 'mob:' + a.i, prioridade: 1 });
      else {
        const recent = meu && J.ultimoConsumo && t - J.ultimoConsumo.em < 2000 ? J.ultimoConsumo.item : '';
        const item = recent || Object.entries(J.mundo?.itens ?? {}).find(([, it]) => it.tipo === 'comida' && it.cura === f.v)?.[0] || '';
        som.consumir(item, { dist: meu ? 0 : distDe(f.x, f.y), canal: 'consumo:' + (f.i || 'eu'), prioridade: meu ? 2 : 1 });
      }
    }
  } else if (f.k === 'item') {
    flutuantes.push({ x: f.x, y: f.y, s: '+' + f.q, item: f.t, cor: '#fff6e0', t });
    const meu = f.i === J.id;
    if (meu || naVista(f.x, f.y)) {
      const ator = J.ent.get(f.i), d = meu ? 0 : distDe(f.x, f.y), gn = ganhoAcao(meu), prioridade = meu ? 2 : 1;
      const rec = J.mundo?.receitas?.[f.t];
      const pertoEst = rec && (ator?.z === 'oficio' || (J.mundo?.estruturas ?? []).some(s => /fogueira|forja|bancada/.test(s.tipo) && Math.max(Math.abs(s.x - f.x), Math.abs(s.y - f.y)) <= 2));
      let recTipo = null;
      if (!pertoEst) {
        for (const e of J.ent.values()) if (e.k === 'r' && Math.max(Math.abs(e.x - f.x), Math.abs(e.y - f.y)) <= 2 && J.mundo?.recursos?.[e.t]?.item === f.t) { recTipo = e.t; break; }
        if (!recTipo && ['corte', 'mineracao', 'pesca', 'coleta'].includes(ator?.z)) {
          recTipo = Object.entries(J.mundo?.recursos ?? {}).find(([, r]) => r.item === f.t)?.[0] ?? null;
        }
      }
      const st = f.i ? relogioAcao.get(f.i) : null;
      const alvoEhCriatura = meu && J.ent.get(J.eu?.alvo)?.k === 'c';
      const jaTocadoNoGolpe = !!(st && t - st.ultimoSomEm < 920 && (recTipo || pertoEst));
      if (alvoEhCriatura) som.marco('saque_item', { dist: 0 });
      else if (!jaTocadoNoGolpe) {
        if (pertoEst) { ultimoOficioEm = t; som.oficio(rec.estacao, { dist: d, ganho: gn, canal: 'oficio:' + (f.i || 'eu'), prioridade }); }
        else if (recTipo && J.mundo?.recursos?.[recTipo]) som.coleta(J.mundo.recursos[recTipo].pericia, recTipo, { dist: d, ganho: gn, canal: 'coleta:' + (f.i || 'eu'), prioridade });
        else if (meu) som.marco('saque_item', { dist: 0 });
      }
    }
  } else if (f.k === 'nivel') {
    flutuantes.push({ x: f.x, y: f.y, s: `${f.p} ${f.n}`, cor: cor.nivel, t, grande: 1 });
    if (f.i) relogioComemorar.set(f.i, t);
    if (f.i === J.id) som.marco('subir_nivel', { dist: 0 });
  } else if (f.k === 'conquista') {
    flutuantes.push({ x: f.x, y: f.y, s: 'Conquista épica', cor: cor.nivel, t, grande: 1 });
    if (f.i) relogioComemorar.set(f.i, t);
    if (f.i === J.id) som.marco('conquista_epica', { dist: 0 });
  } else if (f.k === 'morte') {
    let pend = null;
    for (let i = filaContato.length - 1; i >= 0; i--) {
      const it = filaContato[i];
      if (!it.ehQueda && it.i === f.i) { pend = it; break; }
    }
    if (pend) pend.morte = f.t;
    else if (naVista(f.x, f.y)) tocarMorteFx(f.i, f.t, distDe(f.x, f.y));
  } else if (f.k === 'queda') {
    if (f.i === J.id) tocarQuedaEu(t);
    else if (naVista(f.x, f.y)) som.perigo('queda', { dist: distDe(f.x, f.y), ganho: 0.65, canal: 'queda:' + (f.i || 'eu'), prioridade: 1 });
  } else if (f.k === 'fala') baloes.set(f.i, { s: f.s, t, ate: t + 3500 + f.s.length * 45, px: f.x, py: f.y });
  else if (f.k === 'sussurro') {
    if (brejoCalado()) return;
    sussurros.push({ x: f.x, y: f.y, s: f.s, t });
    if (naVista(f.x, f.y)) som.marco('sussurro_vale', { dist: distDe(f.x, f.y) });
  } else if (f.k === 'ponto') {
    apanhou.set(f.x + ',' + f.y, t);
    if (naVista(f.x, f.y)) som.escudo('ponto_evento', { dist: distDe(f.x, f.y), canal: 'ponto:' + f.x + ',' + f.y });
  } else if (f.k === 'pensar') baloes.set(f.i, { s: f.s, t, ate: t + 5000, eco: 1 });
  else {
    covil.efeito(f, t);
    if (f.k === 'abrigo') som.chefe('escora_viva', { dist: 0, canal: 'chefe:covil' });
    else if ((f.k === 'brasa' || f.k === 'pedra') && naVista(f.x, f.y)) som.perigo('aviso', { dist: distDe(f.x, f.y), canal: 'aoe:covil' });
  }
  if (flutuantes.length > 80) flutuantes.shift();
}

function tocarMorteFx(id, tipo, d) {
  if (tipo === 'covil_casulo' || tipo === 'covil_raiz') som.perigo('quebra', { dist: d, canal: 'ferido:' + (id || tipo) });
  else if (tipo && J.mundo?.criaturas?.[tipo]?.chefe) som.chefe(tipo, { dist: d, rate: 0.88, canal: 'chefe:' + tipo });
  else som.mobFerido(tipo, { dist: d, rate: 0.88, ganho: 0.95, canal: 'ferido:' + (id || tipo) });
}

function tocarQuedaEu(t) {
  let emGolpe = 0;
  for (const item of filaContato) {
    if (!item.ehQueda && item.i === J.id && item.em > emGolpe) emGolpe = item.em;
  }
  if (emGolpe > t) {
    if (Math.abs(emGolpe - quedaTocadaEm) <= 400) return;
    quedaTocadaEm = emGolpe;
    filaContato.push({ ehQueda: true, em: emGolpe, i: J.id });
    return;
  }
  if (Math.abs(t - quedaTocadaEm) <= 400) return;
  quedaTocadaEm = t;
  som.perigo('queda', { dist: 0, ganho: 1, canal: 'queda:' + (J.id || 'eu') });
}

function processarContatos(t) {
  if (!filaContato.length) return;
  let w = 0;
  for (let i = 0; i < filaContato.length; i++) {
    const item = filaContato[i];
    if (t < item.em) { filaContato[w++] = item; continue; }
    if (item.ehQueda) {
      if (!document.hidden && t - item.em <= 250) {
        som.perigo('queda', { dist: 0, ganho: 1, canal: 'queda:' + (item.i || 'eu') });
      }
      continue;
    }
    const a = J.ent.get(item.i), de = item.de ? J.ent.get(item.de) : null;
    if (a) a.ferido = t;
    if (document.hidden || t - item.em > 250) continue;
    flutuantes.push({ x: item.x, y: item.y, s: String(item.v), cor: item.cor, t });
    if (flutuantes.length > 80) flutuantes.shift();
    const aEnt = a ?? item.aSnap, deEnt = de ?? item.deSnap;
    const ax = aEnt?.px ?? item.x, ay = aEnt?.py ?? item.y;
    const meu = (deEnt?.i ?? item.de) === J.id, euAlvo = item.i === J.id;
    if (meu || euAlvo || naVista(ax, ay)) {
      const d = meu || euAlvo ? 0 : distDe(ax, ay), gn = ganhoAcao(meu || euAlvo), prioridade = (meu || euAlvo) ? 2 : 1;
      if (deEnt?.k === 'j') som.espada(meu ? J.eu?.equipado?.arma : deEnt.q?.[0], { dist: d, ganho: gn, canal: 'arma:' + deEnt.i, prioridade });
      else if (deEnt?.k === 'c' && !item.veioDeTiro) som.mobAtaque(deEnt.t, { dist: d, ganho: gn, canal: 'mob:' + deEnt.i, prioridade });
      if (item.morte !== undefined) tocarMorteFx(aEnt?.i || item.i, item.morte, d);
      else if (aEnt?.k === 'c') som.mobFerido(aEnt.t, { dist: d, ganho: gn * 0.85, canal: 'ferido:' + aEnt.i, prioridade });
      else if (euAlvo || aEnt?.k === 'j') som.escudo(euAlvo ? J.eu?.equipado?.armadura : aEnt?.q?.[1], { dist: d, ganho: euAlvo ? 1 : 0.72, canal: 'escudo:' + (aEnt?.i || item.i || 'eu'), prioridade });
    }
  }
  filaContato.length = w;
}

function acharRecursoAlvo(ator) {
  if (!ator) return null;
  if (ator.i === J.id) {
    const alvo = J.ent.get(J.eu?.alvo);
    if (alvo?.k === 'r') return alvo;
  }
  for (const e of J.ent.values()) {
    if (e.k !== 'r' || e.g <= 0) continue;
    if (Math.max(Math.abs(e.x - ator.x), Math.abs(e.y - ator.y)) > 1) continue;
    if (J.mundo?.recursos?.[e.t]?.pericia === ator.z) return e;
  }
  return null;
}

function sincronizarColetas(t) {
  for (const e of J.ent.values()) {
    if (e.k !== 'j' || e.v <= 0) continue;
    if (!e.z || t < e.ate) { relogioAcao.delete(e.i); e._tAcao = null; continue; }
    const meu = e.i === J.id;
    const alvoId = meu ? (J.eu?.alvo ?? null) : null;
    const prog = meu ? J.eu?.progresso : null;
    const dur = prog?.dur ?? null, resta = prog?.resta ?? null;
    const alvoEnt = alvoId ? J.ent.get(alvoId) : null;
    let st = relogioAcao.get(e.i);
    const trocouAlvo = !!(st && meu && (st.alvoId !== alvoId || (e.z !== 'oficio' && alvoId && alvoEnt && alvoEnt.k !== 'r')));
    const mudouAlvo = !!(st && meu && (trocouAlvo || st.dur !== dur || (resta != null && st.resta != null && resta - st.resta > 150)));
    if (!st || st.z !== e.z || mudouAlvo) {
      if (trocouAlvo) som.cortar('coleta:' + e.i);
      let ini = t;
      if (meu && prog) {
        const cand = J.eu.recebido - Math.max(0, prog.dur - prog.resta);
        if (cand >= t - 10000 && cand <= t) ini = cand;
      }
      st = { z: e.z, alvoId, dur, resta, ini, ultimoCiclo: -1, ultimoSomEm: -1e9 };
      relogioAcao.set(e.i, st);
    } else if (meu) {
      st.alvoId = alvoId; st.dur = dur; st.resta = resta;
    }
    const ta = Math.max(0, t - st.ini);
    e._tAcao = ta;
    let ciclo = -1;
    if (e.z === 'corte' || e.z === 'mineracao') ciclo = ta >= CONTATO_BATIDA ? Math.floor((ta - CONTATO_BATIDA) / CICLO_BATIDA) : -1;
    else if (e.z === 'coleta' || e.z === 'oficio') ciclo = ta >= CONTATO_COLETA ? Math.floor((ta - CONTATO_COLETA) / CICLO_COLETA) : -1;
    else if (e.z === 'pesca') ciclo = ta >= 350 ? Math.floor((ta - 350) / 1400) : -1;
    if (ciclo > st.ultimoCiclo) {
      st.ultimoCiclo = ciclo;
      const emFinalizacao = meu && prog && (prog.resta - (t - J.eu.recebido)) <= 0;
      if (!document.hidden && !emFinalizacao && (meu || naVista(e.px, e.py))) {
        st.ultimoSomEm = t;
        const d = meu ? 0 : distDe(e.px, e.py), gn = ganhoAcao(meu), prioridade = meu ? 2 : 1;
        if (e.z === 'oficio') {
          const est = (J.mundo?.estruturas ?? []).find(s => /fogueira|forja|bancada/.test(s.tipo) && Math.max(Math.abs(s.x - e.x), Math.abs(s.y - e.y)) <= 2);
          const estacao = est?.tipo.includes('forja') ? 'forja' : est?.tipo.includes('fogueira') ? 'fogueira' : 'bancada';
          ultimoOficioEm = t;
          som.oficio(estacao, { dist: d, ganho: gn, canal: 'oficio:' + e.i, prioridade });
        } else {
          const rec = acharRecursoAlvo(e);
          const recTipo = rec?.t ?? Object.entries(J.mundo?.recursos ?? {}).find(([, r]) => r.pericia === e.z)?.[0] ?? '';
          som.coleta(e.z, recTipo, { dist: d, ganho: gn, canal: 'coleta:' + e.i, prioridade });
        }
      }
    }
  }
}

// ---------- mapa ----------
function fazerMinimapa() {
  J.mapaBase = null;
  J.minimapa = renderizarMapaBase(chao, J.mundo.lado, J.mundo.casas, J.mundo.estruturas, J.mundo.lugares, { cenario: J.mundo.cenario, ondeRecursos: J.mundo.ondeRecursos, moldura: false, rosa: false });
}
function lugarDe(x, y) {
  let m = null, d = 1.15; for (const l of J.mundo?.lugares ?? []) { const q = Math.hypot(l.x - x, l.y - y) / l.raio; if (q < d) { d = q; m = l; } } return m;
}
/** O nome da área, grande, ao entrar nela. Entra-se pelo raio e só se sai 15% além dele (o alcance de lugarDe): na divisa o aviso não pisca. */
const area = { atual: null, vista: null, desde: 0, ate: 0, ditas: new Map() };
function anunciarArea(eu, t) {
  const b = $('#area'); if (!b.hidden && t > area.ate) b.hidden = true; if (!eu || !J.eu || cena.ativa() || intro) return;
  let l = covil.dentro() ? { id: 'masmorra', nome: covil.nome() } : lugarDe(eu.x, eu.y);
  if (l?.raio && l.id !== area.atual && Math.hypot(l.x - eu.x, l.y - eu.y) > l.raio) l = null;
  const id = l?.id ?? null; if (id !== area.vista) { area.vista = id; area.desde = t; }
  if (id === area.atual || t - area.desde < 600) return; // só de passagem pela borda
  if (!l) { area.atual = null; return; }
  if (J.eu.caido || !$('#painel').hidden || J.ent.get(J.eu.alvo)?.k === 'c') return; // no meio da luta ou lendo um painel, espera
  area.atual = id; if (t - (area.ditas.get(id) ?? -1e9) < 60_000) return; area.ditas.set(id, t);
  const alto = l.nivel && !l.vilarejo && parseInt(l.nivel, 10) > paineis.nivelEm('combate');
  const texto = id === 'masmorra' ? 'Masmorra' : id === 'vila' || l.vilarejo ? 'Zona segura' : `Nível ${l.nivel.replace('-', ' a ')}${alto ? ', acima do seu' : ''}`; // seguras são a vila e os vilarejos: Mapa.Seguro, no servidor
  b.hidden = true; b.firstElementChild.textContent = l.nome; b.lastElementChild.textContent = texto; b.classList.toggle('alto', !!alto); void b.offsetWidth; b.hidden = false; area.ate = t + 2800; // o reflow recomeça a animação
  $('#dito').textContent = `${l.nome}. ${texto}.`;
}
function esquecerArea() { area.atual = area.vista = null; area.ditas.clear(); $('#area').hidden = true; }
function bloco(bx, by) {
  const k = by * 100 + bx; let c = blocos.get(k);
  if (!c) {
    c = pintarBloco(chaoVisto, J.mundo.lado, bx, by, { salas: salasCache });
    blocos.set(k, c);
    if (blocos.size > 60) blocos.delete(blocos.keys().next().value);
  }
  return c;
}

// ---------- desenho ----------
let largura = 0;
function medir() {
  if (!escalaTravada) { const teto = dprTeto(); if (dprEfetivo > teto) dprEfetivo = teto; }
  const W0 = W, H0 = H, r = dprEfetivo;
  const teclado = semMouse.matches && innerWidth === largura && document.activeElement?.matches('input:not([type=checkbox])');
  largura = innerWidth; W = cv.width = Math.round(innerWidth * r); H = cv.height = Math.round(innerHeight * r);
  if (W0 && H0 && (W !== W0 || H !== H0)) {
    const sx = W / W0, sy = H / H0, esc = p => ({ x: p.x * sx, y: p.y * sy });
    if (rato.x >= 0) rato = esc(rato);
    if (arrasto) { arrasto.p = esc(arrasto.p); arrasto.p0 = esc(arrasto.p0); }
  }
  // O servidor só mostra 25×17 casas ao redor: o zoom garante que as bordas nunca apareçam vazias.
  const pisoZ = Math.max(1, Math.ceil(Math.max(W / (44 * 16), H / (34 * 16))));
  if (!teclado) Z = Math.max(pisoZ, Math.ceil(Math.max(W / (46 * 16), H / (30 * 16))), Math.round(Math.min(W / (24 * 16), H / (15 * 16)))) + vitrine.zoom(); // com o teclado do celular aberto, o zoom fica como estava
  g.imageSmoothingEnabled = false;
}
addEventListener('resize', medir); medir();

/** Tamanho da letra no cenário, com um mínimo em px de CSS: em tela densa, o zoom sozinho a deixaria ilegível. */
const letra = (tam, piso = tam < 11 ? 11 : 12) => Math.round(Math.max(tam * Math.max(1, Z / 2.6), piso * dprEfetivo));
const contorno = (s, x, y, cor, tam = 11, alinhar = 'center') => {
  g.font = `700 ${letra(tam)}px Texto, sans-serif`; g.textAlign = alinhar; g.lineJoin = 'round'; g.lineWidth = Math.max(3, Z); g.strokeStyle = '#2a1b33d0'; g.strokeText(s, x, y); g.fillStyle = cor; g.fillText(s, x, y);
};
/** Nome que sobe até não cobrir outro já escrito neste quadro. Devolve a altura em que ficou, ou null se não coube. */
let postos = [];
function rotulo(s, x, y, cor, { tam = 11, sempre = false } = {}) {
  const h = letra(tam); g.font = `700 ${h}px Texto, sans-serif`; const l = g.measureText(s).width / 2 + Z;
  for (let k = 0; k < 6; k++) { const q = postos.find(q => x - l < q[1] && x + l > q[0] && y - h < q[3] && y > q[2]); if (!q) break; if (k === 5 && !sempre) return null; y = q[2] - 1; }
  postos.push([x - l, x + l, y - h, y]); contorno(s, x, y, cor, tam); return y;
}
const sombra = (x, y, l) => { g.fillStyle = '#2a1b3340'; g.beginPath(); g.ellipse(x, y, l * Z, l * 0.42 * Z, 0, 0, 7); g.fill(); };
function balao(b, x, y) {
  const tam = Math.round(Math.max(13 * Math.max(1, Z / 3), 13 * dprEfetivo)), cabe = Math.max(190 * Z / 3, tam * 13); g.font = `${b.eco ? 'italic ' : ''}${tam}px Texto, sans-serif`; g.textAlign = 'center';
  const linhas = []; let l = ''; for (const p of b.s.split(' ')) { if (g.measureText(l + ' ' + p).width > cabe && l) { linhas.push(l); l = p; } else l = l ? l + ' ' + p : p; } linhas.push(l); if (linhas.length > 4) { linhas.length = 4; linhas[3] += '…'; }
  const larg = Math.max(...linhas.map(q => g.measureText(q).width)) + 6 * Z, alt = linhas.length * tam * 1.2 + 3 * Z; y -= alt;
  g.fillStyle = b.eco ? '#24483fee' : '#fff6e0f2'; g.strokeStyle = b.eco ? ECO : '#2a1b33'; g.lineWidth = Math.max(2, Z * 0.7); g.beginPath(); g.roundRect(x - larg / 2, y, larg, alt, Z * 1.5); g.fill(); g.stroke();
  g.fillStyle = b.eco ? '#e6fff6' : '#2a1b33'; linhas.forEach((q, i) => g.fillText(q, x, y + (i + 0.95) * tam * 1.2 + Z * 0.6));
}

/** Canto do mundo na tela. O desenho e o toque usam a mesma conta. */
const desvio = { x: 0, y: 0 }; let livre = { x: 0, y: 0 };
const origem = () => [Math.round(W / 2 + desvio.x - cam.x * Z), Math.round(H / 2 + desvio.y - cam.y * Z)];
/** Se o painel aberto cobre o meio da tela, o personagem vai para o espaço que sobrou. */
function abrirEspaco() {
  const p = $('#painel'), r = p.getBoundingClientRect(), k = W / innerWidth, mx = innerWidth / 2, my = innerHeight / 2; livre = { x: 0, y: 0 };
  if (p.hidden) {
    const b = $('#covil:not([hidden]), #evento:not([hidden])');
    if (b) {
      const rb = b.getBoundingClientRect();
      livre.y = Math.round(Math.min(innerHeight * 0.15, Math.max(0, rb.bottom - 16) * 0.42) * k);
    }
    return;
  }
  if (p.classList.contains('largo') || r.left > mx + 24 || r.right < mx - 24 || r.top > my + 24 || r.bottom < my - 24) return;
  if (r.width > innerWidth * 0.7) livre.y = (Math.max(r.top - 48, r.top / 2) - my) * k; else livre.x = (($('#lado').getBoundingClientRect().right + r.left) / 2 - mx) * k;
}

/** Na entrada, a cena fica no meio do que o formulário deixa livre: à direita dele ou, em tela estreita, acima. */
function vagaDaEntrada() {
  const r = $('#portal').getBoundingClientRect(), k = W / innerWidth;
  return r.top > 40 ? { x: 0, y: (Math.min(r.top, innerHeight) / 2 - innerHeight / 2) * k } : { x: innerWidth > 460 ? Math.max(0, r.right) / 2 * k : 0, y: 0 };
}

let caido = 0, podadoEm = 0;
function quadro(t) {
  requestAnimationFrame(quadro);
  if (!J.mundo) return;
  const rawDt = relogioQuadros.passo(t, document.hidden);
  const dt = Math.min(250, Math.max(1, rawDt ?? 16.67));
  if (rawDt !== null) medidor.registrarQuadro(rawDt);
  if (rawDt !== null && rawDt <= 250) {
    dts.push(rawDt);
    dtsSoma += rawDt;
    if (dts.length >= 90 || (dtsSoma >= 1500 && dts.length >= 12)) {
      const ord = dts.slice().sort((a, b) => a - b);
      ultimoP95 = ord[Math.floor(ord.length * 0.95)];
      ultimoFps = 1000 / (dtsSoma / dts.length);
      dts.length = 0; dtsSoma = 0;
      if (!escalaTravada && t >= cooldownDprAte) {
        const teto = dprTeto();
        if (ultimoP95 > 33.4) {
          janelasLentas++; janelasLeves = 0;
          if (janelasLentas >= (ultimoP95 > 55 ? 1 : 2)) {
            if (dprEfetivo > 1) { dprEfetivo = 1; janelasLentas = 0; cooldownDprAte = t + 10_000; medir(); rede.atualizarViewport?.(); }
            else if (!qualidadeTravada && iluminacao.getQualidade() !== 'baixa') {
              iluminacao.setQualidade(iluminacao.getQualidade() === 'alta' ? 'media' : 'baixa');
              janelasLentas = 0; cooldownDprAte = t + 10_000;
            }
          }
        } else if (ultimoP95 < 20.0) {
          janelasLeves++; janelasLentas = 0;
          if (janelasLeves >= 6 && dprEfetivo < teto) { dprEfetivo = teto; janelasLeves = 0; cooldownDprAte = t + 10_000; medir(); rede.atualizarViewport?.(); }
          else if (janelasLeves >= 8 && !qualidadeTravada && dprEfetivo >= teto) {
            const qAtual = iluminacao.getQualidade();
            const qPadrao = iluminacao.getQualidadePadrao();
            if (qAtual === 'baixa' && qPadrao !== 'baixa') {
              iluminacao.setQualidade('media');
              janelasLeves = 0; cooldownDprAte = t + 15_000;
            } else if (qAtual === 'media' && qPadrao === 'alta') {
              iluminacao.setQualidade('alta');
              janelasLeves = 0; cooldownDprAte = t + 15_000;
            }
          }
        } else { janelasLentas = 0; janelasLeves = 0; }
      }
    }
  }
  for (const e of J.ent.values()) if (e.t0) { const f = Math.min(1, (t - e.t0) / e.dur); e.px = e.ax + (e.x - e.ax) * f; e.py = e.ay + (e.y - e.ay) * f; if (f === 1) e.t0 = 0; }
  processarContatos(t);
  sincronizarColetas(t);
  if (naEntrada() && !emColuna() && !passeando()) return; // ninguém vê o canvas atrás da página: não gasta bateria
  const eu = J.ent.get(J.id), foco = eu ? { x: eu.px, y: eu.py } : alvoCam;
  const naCena = intro?.camera() ?? cena.camera(t, eu ? { x: eu.px * 16 + 8, y: eu.py * 16 + 4 } : null);
  const entrada = naEntrada(), naVitrine = entrada && !naCena ? vitrine.camera(t) : null;
  if (naCena) { cam.x = naCena.x; cam.y = naCena.y; livre = { x: 0, y: 0 }; } else if (naVitrine) { cam.x = naVitrine.x; cam.y = naVitrine.y; cam.pronta = true; } else if (foco) {
    const fx = foco.x * 16 + 8, fy = foco.y * 16 + 4;
    if (!cam.pronta || Math.hypot(fx - cam.x, fy - cam.y) > 400) { cam.x = fx; cam.y = fy; cam.pronta = true; } else { const s = 1 - Math.exp(-dt / (eu ? 86 : 310)); cam.x += (fx - cam.x) * s; cam.y += (fy - cam.y) * s; }
  }
  const f = calmo || !eu ? 1 : (1 - Math.exp(-dt / 75)); if (!eu && !naCena) livre = emColuna() ? vagaDaEntrada() : { x: 0, y: 0 }; // no passeio, a câmera fica no centro
  desvio.x += (livre.x - desvio.x) * f; desvio.y += (livre.y - desvio.y) * f; arrastar(t);
  const [ox, oy] = origem(), X = x => ox + Math.round(x * 16 * Z), Y = y => oy + Math.round(y * 16 * Z);
  const B = TAM_BLOCO * 16 * Z, nb = Math.ceil(J.mundo.lado / TAM_BLOCO);
  iniciarQuadroRender();
  gerenciadorBlocos?.iniciarQuadro();
  if (gerenciadorBlocos) {
    const cbx = Math.floor((cam.x - 8) / 16 / TAM_BLOCO), cby = Math.floor((cam.y - 4) / 16 / TAM_BLOCO);
    const chaveCam = ((cby + 16) << 12) | (cbx + 16);
    if (chaveCam !== ultimoBlocoCam) {
      ultimoBlocoCam = chaveCam;
      gerenciadorBlocos.garantirArea((cam.x - 8) / 16, (cam.y - 4) / 16, 1);
    }
  }
  medidor.inicio('terreno');
  const sol = iluminacao.solAtual(Date.now() + (J.relogio || 0));
  g.fillStyle = '#3c86a4'; g.fillRect(0, 0, W, H);
  let novos = 0;
  for (let by = Math.floor(-oy / B); by * B + oy < H; by++) for (let bx = Math.floor(-ox / B); bx * B + ox < W; bx++) {
    if (bx < 0 || by < 0 || bx >= nb || by >= nb) continue;
    if (gerenciadorBlocos) {
      const imgBloco = gerenciadorBlocos.obterCanvas(bx, by, chaoVisto);
      if (!imgBloco) continue;
      g.drawImage(imgBloco, bx * B + ox, by * B + oy, B, B);
      continue;
    }
    if (!blocos.has(by * 100 + bx) && novos++ > 1) continue; // no máximo dois blocos novos por quadro
    g.drawImage(bloco(bx, by), bx * B + ox, by * B + oy, B, B);
  }
  // brilhos na água (tom acompanha o horário do sol)
  const x0 = Math.floor(-ox / 16 / Z), y0 = Math.floor(-oy / 16 / Z), x1 = x0 + W / 16 / Z + 2, y1 = y0 + H / 16 / Z + 2, n = J.mundo.lado;
  g.fillStyle = sol.nightFactor > 0.55 ? '#b8d4f488' : sol.goldenFactor > 0.3 ? '#ffe0a8b0' : '#d8f3f0b0';
  for (let y = Math.max(0, y0); y < Math.min(n, y1); y++) for (let x = Math.max(0, x0); x < Math.min(n, x1); x++) {
    if (gerenciadorBlocos && !gerenciadorBlocos.blocoCarregado(x >> 4, y >> 4)) continue;
    if (chao[y * n + x] !== 4) continue; const parada = noLago(J.mundo.lugares, x, y), f = (t / (parada ? 7000 : 2600) + azar(x, y, 21) * (parada ? 9 : 5)) % (parada ? 9 : 5); if (f > 1) continue;
    const l = Math.round(2 + Math.sin(f * Math.PI) * (parada ? 8 : 5)); g.fillRect(X(x) + Math.round(azar(x, y, 22) * 9) * Z, Y(y) + Math.round(3 + azar(x, y, 23) * 9) * Z, l * Z, Z);
  }
  if (!covil.dentro()) { // o espelho do lago, por baixo das vitórias-régias
    const agua = (x, y) => x >= 0 && y >= 0 && x < n && y < n && chao[y * n + x] === 4, perto = [];
    for (const e of J.ent.values()) if (e.k === 'j' && e.a && noLago(J.mundo.lugares, e.px, e.py)) {
      const rg = relogioGolpe.get(e.i);
      const emCombate = e.i === J.id && J.ent.get(J.eu?.alvo)?.k === 'c';
      const comemorando = t - (relogioComemorar.get(e.i) ?? -1e9) < 1500;
      perto.push([e.i, { x: e.px, y: e.py, a: e.a, eq: { arma: e.q[0], armadura: e.q[1] }, vira: e.dir < 0, pose: poseDe(t, { anda: t < e.ate, golpe: rg ? t - rg.t : Infinity, combo: rg?.n ?? 0, acao: e.z, tAcao: e._tAcao, morto: e.v <= 0, fase: Number(e.i.slice(1)) || 0, calmo, emCombate, comemorando }) }]);
    }
    lembrar(t, perto); desenharReflexos(g, t, atrasoDe(J.eu?.quadros), agua, X, Y, Z);
  }
  const prado = covil.dentro() ? null : J.mundo.lugares?.find(l => l.id === 'prado');
  if (prado) for (let y = Math.max(0, y0, prado.y - prado.raio); y < Math.min(n, y1, prado.y + prado.raio); y++) for (let x = Math.max(0, x0, prado.x - prado.raio); x < Math.min(n, x1, prado.x + prado.raio); x++) if ((!gerenciadorBlocos || gerenciadorBlocos.blocoCarregado(x >> 4, y >> 4)) && chao[y * n + x] === 0 && temSulco(prado, x, y, azar)) desenharSulco(g, X(x), Y(y), Z);
  medidor.fim('terreno');
  medidor.inicio('entidades');
  // Enfeites: os deitados vão já para o chão; os de pé entram na cena, atrás de quem pisa na mesma casa. Onde nasce um recurso, ele é que vale.
  const pilha = [], marcas = marcasVistas = marcasDaHistoria(J.eu?.quadros, n);
  const sala = covil.dentro() ? 1000 : 0;
  const oxW = ox / Z, oyW = oy / Z;
  const qIlum = iluminacao.getQualidade();
  const somVol = !sala && qIlum !== 'baixa';
  const qualAlta = qIlum === 'alta';
  const sombraEnt = somVol ? SEM_SOMBRA : sombra;
  const extO = somVol && sol.sx > 0 ? Math.min(10, Math.ceil(sol.sx * 4.2) + 1) : 1;
  const extL = somVol && sol.sx < 0 ? Math.min(10, Math.ceil(-sol.sx * 4.2) + 1) : 1;
  const extN = somVol ? Math.min(8, Math.ceil(Math.abs(sol.sy) * 4.2) + 2) : 2;
  const extS = 2;
  const extEO = somVol && qualAlta && sol.sx > 0 ? 3 : 1;
  const extEL = somVol && qualAlta && sol.sx < 0 ? 3 : 1;
  iluminacao.iniciarSombras(W, H, Z, ox, oy, sol, !!sala);
  if (somVol) {
    iluminacao.sombrearPenhascos(chaoVisto ?? chao, n, x0, y0, x1, y1, gerenciadorBlocos ? (bx, by) => gerenciadorBlocos.blocoCarregado(bx, by) : null);
  }

  for (let y = Math.max(0, y0 - 2); y < Math.min(n, y1 + 2); y++) for (let x = Math.max(0, x0 - extO); x < Math.min(n, x1 + extL); x++) {
    const nome = marcas.get(y * n + x) ?? enfeites.get(y * n + x); if (!nome || comRecurso.has(y * n + x)) continue;
    const naVisao = x >= x0 - 1 && x <= x1 + 1 && y >= y0 - 1 && y <= y1 + 1;
    if (rasa(nome)) {
      if (naVisao) desenharEnfeite(g, nome, X(x), Y(y), Z);
    } else {
      const desenho = nome === 'fogueira_goblin' && !calmo && Math.floor(t / 220) % 2 ? 'fogueira_goblin_alta' : nome;
      if (somVol && !desenho.startsWith('fogueira_goblin')) {
        if (qualAlta) {
          if (x >= x0 - extEO && x <= x1 + extEL) {
            const info = spriteEnfeiteInfo(desenho);
            if (info) iluminacao.sombrearSprite(info.img, info.sx, info.sy, info.w, info.h, oxW + x * 16, oyW + y * 16, oyW + y * 16 + 15, false, 0.85, 5.5);
          }
        } else if (naVisao) {
          iluminacao.sombrearContato(oxW + x * 16 + 8, oyW + y * 16 + 15, 5.5, 2.2);
        }
      }
      if (naVisao) pilha.push({ z: y - 0.5, f: () => desenharEnfeite(g, desenho, X(x), Y(y), Z, sombraEnt) });
    }
  }
  if (!sala) for (const q of GALERIAS) if (q.x > x0 - 3 && q.x < x1 + 1 && q.y > y0 - 1 && q.y < y1 + 2) pilha.push({ z: q.y, f: () => desenharGrande(g, pecaDaHistoria(q.p, J.eu?.quadros), X(q.x), Y(q.y), Z, SEM_SOMBRA) });
  const cenarioVis = sala ? (J.mundo.cenario ?? []) : cenarioComMoldura;
  for (let ci = 0; ci < cenarioVis.length; ci++) {
    const q = cenarioVis[ci];
    if (q.x <= x0 - extO - 3 || q.x >= x1 + extL + 2 || q.y <= y0 - extN - 1 || q.y >= y1 + extS + 1) continue;
    const peca = pecaDaHistoria(q.p, J.eu?.quadros), qAnim = calmo ? -1 : quadroGrande(q.p, t, q.x, q.y);
    if (somVol) {
      const info = spriteGrandeInfo(peca, qAnim);
      if (info) iluminacao.sombrearSprite(info.img, info.sx, info.sy, info.w, info.h, oxW + q.x * 16 + info.dx, oyW + q.y * 16 + info.dy, oyW + q.y * 16 + 14.5, false, info.h >= 40 ? 1.08 : 0.94, info.contatoRx);
    }
    if (q.x > x0 - 3 && q.x < x1 + 1 && q.y > y0 - 1 && q.y < y1 + 2) {
      pilha.push({ z: q.y, f: () => { g.globalAlpha = eu && tapa(q, eu.px, eu.py) ? 0.5 : 1; desenharGrande(g, peca, X(q.x), Y(q.y), Z, sombraEnt, qAnim); g.globalAlpha = 1; } });
    }
  }
  if (!sala && PORTEIRA.x + 4 > x0 && PORTEIRA.x < x1 && PORTEIRA.y > y0 - 1 && PORTEIRA.y - 2 < y1) pilha.push({ z: PORTEIRA.y + 0.05, f: () => desenharPorteira(g, X(PORTEIRA.x), Y(PORTEIRA.y), Z, porteiraAberta(J.ent.values()), J.eu?.quadros) });
  if (marca && t - marca.t < 500) { const r = (6 - ((t - marca.t) / 500) * 5) * Z; g.strokeStyle = HUMANO; g.lineWidth = Z; g.strokeRect(X(marca.x) + 8 * Z - r, Y(marca.y) + 8 * Z - r, r * 2, r * 2); }

  // Golpe anunciado: a área enche de dentro para fora e estoura quando completa.
  perigos = perigos.filter(p => t < p.ate + 160);
  for (const p of perigos) {
    const l = (p.r * 2 + 1) * 16 * Z, x = X(p.x - p.r), y = Y(p.y - p.r), f = Math.min(1, (t - p.t) / (p.ate - p.t)), estouro = t > p.ate;
    if (estouro && !p.estourou) { p.estourou = true; if (naVista(p.x, p.y)) som.perigo('estouro', { dist: distDe(p.x, p.y), canal: 'estouro:' + p.x + ',' + p.y }); }
    g.fillStyle = estouro ? '#fff0c8b0' : '#e0402c48'; g.fillRect(x, y, l, l); if (!estouro) { const k = l * f; g.fillStyle = '#e0402c70'; g.fillRect(x + (l - k) / 2, y + (l - k) / 2, k, k); }
    g.strokeStyle = '#ff7a5c'; g.lineWidth = Z; g.strokeRect(x + Z / 2, y + Z / 2, l - Z, l - Z);
  }

  covil.prepararQuadro(J.ent, t);
  covil.noChao(g, t, X, Y, Z); intro?.noChao(g, X, Y, Z); if (entrada) vitrine.noChao(g, t, X, Y, Z);
  for (const d of meusDesafios()) { const l = 7 * 16 * Z; g.save(); g.setLineDash([4 * Z, 4 * Z]); g.lineWidth = Z; g.strokeStyle = '#ff7a5caa'; g.strokeRect(X(d.x - 3), Y(d.y - 3), l, l); g.restore(); } // onde o desafio da missão aparece
  for (const o of paineis.ev.minhas()) { // até onde vale a luta de que se participa
    const m = paineis.ev.modelo(o), l = (m.raio * 2 + 1) * 16 * Z; g.save(); g.setLineDash([6 * Z, 5 * Z]); g.lineWidth = Z; g.strokeStyle = '#ffd27a90'; g.strokeRect(X(m.x - m.raio), Y(m.y - m.raio), l, l); g.restore();
  }

  const folhaObra = folhaObras();
  for (const k of casas) {
    if (k.x + k.l <= x0 - extO - 1 || k.x >= x1 + extL + 1 || k.y + k.a <= y0 - extN - 2 || k.y - 5 >= y1 + extS + 2) continue;
    if (somVol) {
      const o = folhaObra && OBRAS[k.obra];
      if (o) {
        const [sx, sy, l, a] = o;
        iluminacao.sombrearSprite(folhaObra, sx, sy, l, a, oxW + k.x * 16 + (k.l * 16 - l) / 2, oyW + k.y * 16 + (k.a * 16 - a), oyW + (k.y + k.a) * 16 - 1, false, 1.04, Math.min(28, l * 0.44));
      } else if (k.img) {
        iluminacao.sombrearSprite(k.img, 0, 0, k.img.width, k.img.height, oxW + k.x * 16, oyW + k.y * 16 - 10, oyW + (k.y + k.a) * 16 - 1, false, 1.02, Math.min(24, k.img.width * 0.44));
      }
    }
    if (k.x + k.l > x0 - 1 && k.x < x1 && k.y + k.a > y0 - 1 && k.y - 4 < y1) {
      pilha.push({ z: k.y + k.a - 0.6, f: () => { const eu = J.ent.get(J.id); g.globalAlpha = eu && encobre(k, eu.px, eu.py) ? 0.5 : 1; desenharCasa(g, k, X(k.x), Y(k.y), Z, J.eu?.quadros, calmo ? 0 : t); g.globalAlpha = 1; } });
    }
  }
  for (const s of J.mundo.estruturas) {
    if (s.x <= x0 - extO - 2 || s.x >= x1 + extL + 2 || s.y <= y0 - extN - 1 || s.y >= y1 + extS + 1) continue;
    const vis = s.x > x0 - 2 && s.x < x1 && s.y > y0 - 2 && s.y < y1;
    let poseNpc = null;
    if (s.tipo !== 'fogueira') {
      if (s.aparencia) {
        if (somVol || vis) poseNpc = poseDe(t, { fase: s.x + s.y, calmo });
        if (somVol) {
          const imgNpc = vis ? pessoa(s.aparencia, {}, poseNpc.q) : pessoaEmCache(s.aparencia, {}, poseNpc.q);
          if (imgNpc) iluminacao.sombrearSprite(imgNpc, 0, 0, PESSOA_LADO, PESSOA_LADO, oxW + s.x * 16 + (8 - PESSOA_LADO / 2), oyW + s.y * 16 + (16 - PESSOA_LADO + PESSOA_SOLA), oyW + s.y * 16 + 15, false, 0.96, 6);
        }
      } else if (somVol) {
        const img = ESTRUTURA[s.tipo];
        if (img) {
          const dx = s.papel === 'Masmorra' ? -4 : 0, dy = s.papel === 'Masmorra' ? -8 : -(16 - Math.min(16, img.height));
          iluminacao.sombrearSprite(img, 0, 0, img.width, img.height, oxW + s.x * 16 + dx, oyW + s.y * 16 + dy, oyW + s.y * 16 + 15, false, 0.95, 8);
        }
      }
    }
    if (vis) pilha.push({ z: s.y, f: () => desenharEstrutura(s, X(s.x), Y(s.y), t, sombraEnt, poseNpc) });
  }
  const pontos = J.ocorrencias.filter(paineis.ev.emCurso).flatMap(o => o.pontos).filter(p => p.x > x0 - 2 && p.x < x1 && p.y > y0 - 2 && p.y < y1);
  for (const p of pontos) pilha.push({ z: p.y, f: () => desenharPonto(p, X(p.x), Y(p.y), t) });
  for (const s of montes()) pilha.push({ z: s.y - 0.3, f: () => desenharMonte(s, X(s.x), Y(s.y), t) });
  const naTela = e => !(entrada && vitrine.esconde(e)) && e.px >= x0 - 2 && e.px <= x1 + 2 && e.py >= y0 - 2 && e.py <= y1 + 3;
  const naSombra = e => somVol && !(entrada && vitrine.esconde(e)) && e.px >= x0 - extO - 2 && e.px <= x1 + extL + 2 && e.py >= y0 - extN - 2 && e.py <= y1 + extS + 2;
  if (sala) pilha.push({ z: 999, f: () => covil.escurecer(g, X, Y) }); // na masmorra: o cenário, o escuro e só então quem está nela
  const chega = intro?.quemChega(t); if (chega) pilha.push({ z: chega.z, f: () => chega.f(g, X, Y, Z, sombra) }); // na introdução, no lugar do personagem parado
  for (const e of J.ent.values()) {
    const vis = naTela(e);
    if ((!vis && !naSombra(e)) || chega?.esconde(e)) continue;
    let poseCache = null, quadroCache = -1;
    if (somVol) {
      if (e.k === 'r') {
        if (!e.t.startsWith('cardume')) {
          const img = RECURSO[e.t][e.g ? 0 : 1], grande = img.height > 16;
          iluminacao.sombrearSprite(img, 0, 0, img.width, img.height, oxW + e.px * 16 + Math.round((16 - img.width) / 2), oyW + e.py * 16 + (16 - img.height), oyW + e.py * 16 + 14.5, false, grande ? 1.06 : 0.86, grande ? 9 : 6);
        }
      } else if (e.k === 'j') {
        if (!(covil.dentro() && covil.guardado(e))) {
          const rg = relogioGolpe.get(e.i), anda = t < e.ate, golpe = rg ? t - rg.t : Infinity, combo = rg?.n ?? 0;
          const morto = e.v <= 0, ferido = t - (e.ferido ?? -1e9);
          const emCombate = e.i === J.id && J.ent.get(J.eu?.alvo)?.k === 'c';
          const comemorando = t - (relogioComemorar.get(e.i) ?? -1e9) < 1500;
          poseCache = poseDe(t, { anda, golpe, combo, ferido, acao: e.z, tAcao: e._tAcao, morto, fase: Number(e.i.slice(1)) || 0, calmo, emCombate, comemorando });
          const uso = poseCache.ferramenta ? { armadura: e.q[1], arma: e.q[0], ferramenta: poseCache.ferramenta } : { arma: e.q[0], armadura: e.q[1] };
          const imgPessoa = vis ? pessoa(e.a, uso, poseCache.q) : pessoaEmCache(e.a, uso, poseCache.q);
          if (imgPessoa) iluminacao.sombrearSprite(imgPessoa, 0, 0, PESSOA_LADO, PESSOA_LADO, oxW + e.px * 16 + (8 - PESSOA_LADO / 2), oyW + e.py * 16 + (16 - PESSOA_LADO + PESSOA_SOLA), oyW + e.py * 16 + 15, e.dir < 0, morto ? 0.25 : 0.96, morto ? 11 : 6);
        }
      } else {
        const rg = relogioGolpe.get(e.i), anda = t < e.ate, golpe = rg ? t - rg.t : Infinity;
        const folha = animacao(e.t);
        if (folha) {
          const a = relogioAviso.get(e.i), passou = a && t - a.t; if (passou > a?.dura + 1000) relogioAviso.delete(e.i);
          quadroCache = cena.pose(e, t) ?? covil.quadro(e, t, quadroDe(folha, t, { anda, golpe, ferido: t - (e.ferido ?? -1e9), aviso: a && { passou, dura: a.dura }, fase: Number(e.i.slice(1)) || 0, calmo }));
          iluminacao.sombrearSprite(folha.img, quadroCache * folha.lado, 0, folha.lado, folha.lado, oxW + e.px * 16 + (8 - folha.lado / 2), oyW + e.py * 16 + (16 - folha.lado + folha.sola), oyW + e.py * 16 + 15, e.dir < 0, folha.lado >= 96 ? 1.04 : 0.96, folha.sombra);
        } else {
          const img = CRIATURA[e.t] ?? CRIATURA.lobo;
          iluminacao.sombrearSprite(img, 0, 0, img.width, img.height, oxW + e.px * 16 + (8 - img.width / 2), oyW + e.py * 16 + (16 - img.height), oyW + e.py * 16 + 15, e.dir < 0, 0.92, img.width * 0.36);
        }
      }
    }
    if (vis) pilha.push({ z: sala + e.py + covil.frente(e) + (e.k === 'j' ? 0.01 : 0) + (e.i === J.id ? 0.01 : 0), f: () => desenharEntidade(e, X(e.px), Y(e.py), t, poseCache, quadroCache, sombraEnt) });
  }
  const atores = entrada ? vitrine.atores(t) : []; for (const a of atores) pilha.push({ z: a.z, f: () => a.f(g, X, Y, Z, sombra) });
  // Aplica a camada única de sombras volumétricas solares sob todos os sprites em pé
  if (somVol) iluminacao.finalizarSombras(g, W, H);
  pilha.sort((a, b) => a.z - b.z); for (const c of pilha) c.f(); covil.noAr(g, t, X, Y, Z);
  medidor.fim('entidades');
  medidor.inicio('luz');
  const ar = sala ? null : arDe(J.mundo.lugares, (cam.x - 8) / 16, (cam.y - 4) / 16, J.eu?.quadros);
  iluminacao.desenharLuz(g, { t, W, H, Z, ox, oy, X, Y, ar, sol, mundo: J.mundo, casas, galerias: GALERIAS, marcasVistas, luzesEnfeites, ent: J.ent, pecaDaHistoria, luzesCenario: LUZES, quadros: J.eu?.quadros, emMasmorra: !!sala, calmo });
  ar?.ar(g, calmo ? 0 : t, ox, oy, W, H, Z, ar.forca); intro?.noAr(g, t, X, Y, Z);
  medidor.fim('luz');
  for (const e of J.ent.values()) if (e.k === 'j' && e.c === 'a' && e.v > 0 && naTela(e)) ondas(X(e.px), Y(e.py), t);
  for (const a of atores) if (a.eco) ondas(X(a.x), Y(a.y), t);
  const escolhido = J.ent.get(J.eu?.alvo) ?? (tocado?.i && t < tocado.ate ? J.ent.get(tocado.i) : null); if (escolhido && (escolhido.k === 'c' || escolhido.k === 'r')) moldura(escolhido, X(escolhido.px), Y(escolhido.py), t);
  tiros = tiros.filter(p => t - p.t < 220);
  for (const p of tiros) { const f = (t - p.t) / 220, ax = X(p.de[0]) + 8 * Z, ay = Y(p.de[1]) + 6 * Z, bx = X(p.x) + 8 * Z, by = Y(p.y) + 6 * Z, a = Math.atan2(by - ay, bx - ax), x = ax + (bx - ax) * f, y = ay + (by - ay) * f; g.strokeStyle = '#2a1b33'; g.lineWidth = 2.4 * Z; for (let k = 0; k < 2; k++) { g.beginPath(); g.moveTo(x - Math.cos(a) * 5 * Z, y - Math.sin(a) * 5 * Z); g.lineTo(x + Math.cos(a) * 3 * Z, y + Math.sin(a) * 3 * Z); g.stroke(); g.strokeStyle = '#ffe2a8'; g.lineWidth = Z; } }

  const mirado = achar(rato.x, rato.y) ?? alvoTocado(t); postos = [];
  const nomear = eu ? [eu] : []; // o seu nome não sai do lugar; depois quem atende, e os outros se ajeitam em volta
  for (const s of J.mundo.estruturas) if (s.papel && s.x > x0 - 2 && s.x < x1 && s.y > y0 - 2 && s.y < y1) nomear.push(s);
  const visiveis = [];
  for (const e of J.ent.values()) if (e !== eu && naTela(e)) visiveis.push(e);
  visiveis.sort((a, b) => (b === mirado) - (a === mirado) || b.y - a.y || (a.i < b.i ? -1 : 1));
  nomear.push(...visiveis); if (naCena) nomear.length = 0; // o nome da chefe já está na cena
  for (const e of nomear) {
    if (e.papel) { // quem atende tem o nome sempre à vista
      const cx = X(e.x) + 8 * Z, sinal = paineis.sinalDe(e), y = rotulo(mirado === e ? `${e.nome} · ${e.papel}` : e.nome, cx, Y(e.y) - (e.aparencia ? 3 + ACIMA : 3) * Z, HUMANO, { sempre: true });
      if (sinal) { const h = letra(24), ys = y - letra(11) + 5 * Z - (calmo ? 0 : Math.sin(t / 300)) * Z; postos.push([cx - h / 4, cx + h / 4, y - letra(11) + 4 * Z - h, y]); contorno(sinal, cx, ys - 5 * Z, sinal === '?' ? ECO : '#ffd84a', 24); }
      continue;
    }
    const cx = X(e.px) + 8 * Z, topo = Y(e.py) - (2 + (e.k === 'j' ? ACIMA : animacao(e.t)?.acima ?? (J.mundo.criaturas[e.t]?.chefe ? 8 : 0))) * Z;
    if (e.k === 'j') {
      const cor = e.c === 'a' ? ECO : e.c === 'm' ? '#d9c8d2' : e.c === 'r' ? HUMANO : '#fff6e0';
      const y = rotulo(e.n, cx, topo - Z, cor, { sempre: e === eu || e === mirado || doGrupo.has(e.i) });
      if (y !== null && e.i !== J.id && doGrupo.has(e.i)) { const q = cx - g.measureText(e.n).width / 2 - 4 * Z, w = y - 2.5 * Z; for (const [r, c] of [[2.4, '#2a1b33'], [1.6, '#9cc9ff']]) { g.fillStyle = c; g.beginPath(); g.moveTo(q, w - r * Z); g.lineTo(q + r * Z, w); g.lineTo(q, w + r * Z); g.lineTo(q - r * Z, w); g.fill(); } }
      if (e.r != null && e.r >= 0 && J.mundo.patentes[e.r] && (mirado === e || (e === eu && e.r > 0))) rotulo(J.mundo.patentes[e.r].nome, cx, (y ?? topo) - letra(11), '#cbb5bd', { tam: 9, sempre: true }); // a patente dos outros só ao apontar
      if (e.v < e.m && e.v > 0) vida(cx, topo + 0.5 * Z, e, 16);
    } else if (e.k === 'c' && (e.ev || e.v < e.m || mirado === e || J.mundo.criaturas[e.t].chefe)) {
      const c = J.mundo.criaturas[e.t]; vida(cx, topo + Z, e, c.chefe ? 34 : 16); if (mirado === e || c.chefe) rotulo(`${c.nome} · ${covil.nivelDe(c)}`, cx, topo - Z, c.agressivo ? '#ffb3a0' : '#fff6e0', { sempre: true });
      if (e.ev && !c.chefe && mirado !== e) { const y = topo - 2 * Z - (calmo ? 0 : Math.round((Math.sin(t / 250) + 1) / 2) * Z); for (const [r, cor] of [[4, '#2a1b33'], [2.6, '#ff9a76']]) { g.fillStyle = cor; g.beginPath(); g.moveTo(cx - r * Z, y - r * Z); g.lineTo(cx + r * Z, y - r * Z); g.lineTo(cx, y + r * 0.6 * Z); g.fill(); } } // invasor: igual ao bicho comum, então leva uma marca
    } else if (e.k === 'r' && mirado === e) { const r = J.mundo.recursos[e.t]; rotulo(e.g ? `${r.nome} · ${J.mundo.pericias[r.pericia]} ${r.nivel}` : `${r.nome} (esgotado)`, cx, Y(e.py) - (e.t.startsWith('cardume') ? 0 : /pinheiro|carvalho|arvore/.test(e.t) && e.g ? 18 : 2) * Z, '#fff6e0', { sempre: true }); }
  }
  for (const [a, texto] of licoes(eu)) desenharLicao(texto, X(a.px) + 8 * Z, Y(a.py) - (a.k === 'c' ? animacao(a.t)?.acima ?? 2 : /pinheiro|carvalho|arvore/.test(a.t) ? 18 : 2) * Z, t);
  for (const p of pontos) { const cx = X(p.x) + 8 * Z, topo = Y(p.y) - (p.pessoa ? 2 + ACIMA : 3) * Z; if (p.v > 0) { vida(cx, topo + Z, { k: 'j', v: p.v, m: p.m }, 18); rotulo(p.nome, cx, topo - Z, HUMANO); } }
  if (mirado?.item) contorno(`${mirado.n}× ${J.mundo.itens[mirado.item].nome}`, X(mirado.x) + 8 * Z, Y(mirado.y) - Z, HUMANO);
  if (mirado?.tipo && !mirado.papel) contorno(mirado.nome, X(mirado.x) + 8 * Z, Y(mirado.y) - 3 * Z, HUMANO);
  if (J.eu?.progresso && eu) { const p = J.eu.progresso, f = Math.min(1, Math.max(0, 1 - (p.resta - (t - J.eu.recebido)) / p.dur)), l = 16 * Z, x = X(eu.px), y = Y(eu.py) + 18 * Z; g.fillStyle = '#2a1b33'; g.fillRect(x - Z, y - Z, l + 2 * Z, 4 * Z); g.fillStyle = HUMANO; g.fillRect(x, y, l * f, 2 * Z); }
  sussurros = sussurros.filter(s => t - s.t < 6000);
  for (const s of sussurros) { // aparece e some devagar, subindo como névoa
    const a = (t - s.t) / 6000, tam = letra(12); g.globalAlpha = Math.sin(a * Math.PI) * 0.9; g.font = `italic ${tam}px Texto, sans-serif`; g.textAlign = 'center'; g.lineJoin = 'round';
    const x = X(s.x) + 8 * Z, y = Y(s.y) - (calmo ? 0 : a * 10 * Z); g.lineWidth = Math.max(2, Z); g.strokeStyle = '#1d2b2ba0'; g.strokeText(s.s, x, y); g.fillStyle = '#d5ece2'; g.fillText(s.s, x, y); g.globalAlpha = 1;
  }
  for (const [id, b] of baloes) { // criatura abatida some do mapa, mas a última fala fica onde ela caiu
    const e = J.ent.get(id) ?? ('ce'.includes(id[0]) ? b : null); if (t > b.ate) baloes.delete(id); else if (e) balao(b, X(e.px) + 8 * Z, Y(e.py) - (7 + (e.k === 'j' ? ACIMA : animacao(e.t)?.acima ?? 2)) * Z); }
  flutuantes = flutuantes.filter(f => t - f.t < 1100);
  for (const f of flutuantes) {
    const a = (t - f.t) / 1100, x = X(f.x) + 8 * Z, y = Y(f.y) - ((f.item ? 16 + ACIMA : 4) + (calmo ? 6 : 14 * (1 - (1 - a) ** 2))) * Z; g.globalAlpha = Math.min(1, (1 - a) * 2.5);
    if (f.item) { g.drawImage(icone(f.item), x - 13 * Z, y - 9 * Z, 12 * Z, 12 * Z); contorno(f.s, x, y, f.cor, 13, 'left'); } else contorno(f.s, x, y, f.cor, f.grande ? 18 : 14);
    g.globalAlpha = 1;
  }
  if (entrada) { vitrine.noAr(g, t, X, Y, Z, (s, x, y, cor) => contorno(s, x, y, cor, 13)); vitrine.cortina(g, W, H); }
  if (t - caido > 200) { medidor.inicio('hud'); caido = t; abrirEspaco(); encontrar(eu); rumar(eu, t); desenharMini(eu); paineis.pintarMapa(); paineis.pintarHud(eu, t, covil.dentro() ? { nome: covil.nome() } : null, sol); anunciarArea(eu, t); paineis.seguirMissao(covil.dentro() ? null : eu); medidor.fim('hud'); }
  gerenciadorBlocos?.encerrarQuadro();
  encerrarQuadroRender();
  if (t - podadoEm > 5000) { podadoEm = t; podarTirosPend(t); for (const [id] of relogioAcao) if (!J.ent.has(id)) relogioAcao.delete(id); for (const [id, rg] of relogioGolpe) if (t - rg.t > 5000) relogioGolpe.delete(id); for (const [id, em] of relogioComemorar) if (t - em > 2000) relogioComemorar.delete(id); for (const [k, em] of apanhou) if (t - em > 5000) apanhou.delete(k); for (const [id, a] of relogioAviso) if (t - a.t > Math.max(5000, (a.dura ?? 0) + 1000)) relogioAviso.delete(id); }
}
const vida = (cx, y, e, l) => { const w = l * Z, x = Math.round(cx - w / 2); g.fillStyle = '#2a1b33'; g.fillRect(x - Z, y - Z, w + 2 * Z, 4 * Z); g.fillStyle = e.k === 'j' ? '#7cc46a' : '#e0506a'; g.fillRect(x, y, Math.max(0, w * e.v / e.m), 2 * Z); };

function desenharEstrutura(s, x, y, t, sombraFn = SEM_SOMBRA, poseCache = null) {
  sombraFn(x + 8 * Z, y + 14 * Z, 8);
  if (s.tipo === 'fogueira') {
    desenharFogueira(g, x, y, Z, t); return;
  }
  if (s.aparencia) { desenharPessoa(g, s.aparencia, {}, poseCache ?? poseDe(t, { fase: s.x + s.y, calmo }), x, y, Z); return; }
  const img = ESTRUTURA[s.tipo]; if (s.papel === 'Masmorra') { g.drawImage(img, x - 4 * Z, y - 8 * Z, img.width * Z, img.height * Z); return; } // a boca da masmorra é maior que uma casa
  g.drawImage(img, x, y - (16 - Math.min(16, img.height)) * Z, img.width * Z, img.height * Z);
}

const NICO = [0, 5, 4, 9, 1, 3, 1, 3, 1, 0];
/** O que os invasores vieram buscar: os mourões e quem cuida da horta. */
function desenharPonto(p, x, y, t) {
  const golpe = t - (apanhou.get(p.x + ',' + p.y) ?? -1e9), img = ESTRUTURA[p.v > 0 ? 'mourao' : 'mourao_caido']; sombra(x + 8 * Z, y + 14.5 * Z, 6); g.save(); if (golpe < 110) g.filter = 'brightness(1.9)';
  if (p.pessoa) desenharPessoa(g, NICO, {}, poseDe(t, { fase: 3, ferido: golpe, calmo }), x, y, Z); else g.drawImage(img, x + (golpe < 160 && !calmo ? Math.round(Math.sin(golpe / 12)) * Z : 0), y, img.width * Z, img.height * Z); g.restore();
}

// O que é seu e está no chão: chega em `eu`, porque ninguém mais vê.
const restaMonte = s => s.resta - (performance.now() - J.eu.recebido);
const montes = () => J.eu?.chao.filter(s => restaMonte(s) > 0) ?? [];
function desenharMonte(s, x, y, t) {
  const iguais = J.eu.chao.filter(q => q.x === s.x && q.y === s.y), k = iguais.indexOf(s) - (iguais.length - 1) / 2, dx = Math.round(k * 5) * Z, pulo = calmo ? 0 : Math.round(Math.sin(t / 400 + s.x + k)) * Z;
  if (restaMonte(s) < 30_000 && t % 700 < 250) return; // pisca antes de sumir
  g.strokeStyle = HUMANO; g.lineWidth = Math.max(1, Z / 2); g.beginPath(); g.ellipse(x + 8 * Z, y + 13 * Z, 7 * Z, 3 * Z, 0, 0, 7); g.stroke();
  sombra(x + 8 * Z + dx, y + 13 * Z, 4); g.drawImage(icone(s.item), x + 2 * Z + dx, y + 2 * Z - pulo, 12 * Z, 12 * Z);
}

/** A assinatura do jogo: ondas de eco sob quem é jogado por IA. Vêm depois da luz, para brilhar à noite; a parte de trás não passa sobre o corpo. */
function ondas(x, y, t) {
  for (const [de, ate, atras] of [[0, Math.PI, false], [Math.PI, 2 * Math.PI, true]]) {
    g.save(); if (atras) { g.beginPath(); g.rect(x - 9 * Z, y, 12 * Z, 16 * Z); g.rect(x + 13 * Z, y, 12 * Z, 16 * Z); g.clip(); }
    for (let k = 0; k < 2; k++) { const f = calmo ? 0.5 + k * 0.4 : (t / 2000 + k / 2) % 1; g.strokeStyle = `rgba(127,227,196,${(1 - f) * 0.95})`; g.lineWidth = Z; g.beginPath(); g.ellipse(x + 8 * Z, y + 14.5 * Z, (4 + f * 11) * Z, (2 + f * 5.5) * Z, 0, de, ate); g.stroke(); }
    g.restore();
  }
}
/** Cantos em volta do alvo escolhido, na cor de quem está jogando. */
function moldura(e, x, y, t) {
  const c = J.mundo.criaturas[e.t], img = e.k === 'c' ? CRIATURA[e.t] : RECURSO[e.t]?.[e.g ? 0 : 1], folha = e.k === 'c' && animacao(e.t), l = folha ? folha.sombra * 2 + 4 : Math.max(16, img?.width ?? 16), h = folha ? 16 + folha.acima : Math.max(16, img?.height ?? 16), p = calmo ? 1 : 1 + Math.round((Math.sin(t / 220) + 1) / 2), b = (c?.chefe ? 6 : 4) * Z;
  const x0 = x + ((16 - l) / 2 - p) * Z, y0 = y + (16 - h - p - (e.k === 'c' ? 4 : 0)) * Z, x1 = x + ((16 + l) / 2 + p) * Z, y1 = y + (16 + p) * Z;
  for (const [cor, o] of [['#2a1b33', Z], [paineis.agenteJoga() ? ECO : HUMANO, 0]]) { g.fillStyle = cor; for (const [cx, sx] of [[x0, 1], [x1, -1]]) for (const [cy, sy] of [[y0, 1], [y1, -1]]) { g.fillRect(Math.min(cx, cx + sx * b) - o, Math.min(cy, cy + sy * Z) - o, b + 2 * o, Z + 2 * o); g.fillRect(Math.min(cx, cx + sx * Z) - o, Math.min(cy, cy + sy * b) - o, Z + 2 * o, b + 2 * o); } }
}
function desenharEntidade(e, x, y, t, poseCache = null, quadroCache = -1, sombraFn = SEM_SOMBRA) {
  if (e.k === 'r') {
    const volta = e.g && e.voltou !== undefined ? t - e.voltou : -1;
    if (e.t.startsWith('cardume')) {
      if (desenharVolta(g, e, x, y, Z, t, volta, calmo)) return;
      if (e.g) desenharCardume(g, e.t, x, y, Z, t, e.x, e.y); return;
    }
    const img = RECURSO[e.t][e.g ? 0 : 1], grande = img.height > 16;
    sombraFn(x + 8 * Z, y + 14 * Z, grande ? 9 : 6);
    if (desenharVolta(g, e, x, y, Z, t, volta, calmo)) return; g.drawImage(img, x + Math.round((16 - img.width) / 2) * Z, y + (16 - img.height) * Z, img.width * Z, img.height * Z); return;
  }
  const rg = relogioGolpe.get(e.i);
  const anda = t < e.ate, golpe = rg ? t - rg.t : Infinity, combo = rg?.n ?? 0;
  const folha = e.k === 'c' && animacao(e.t);
  if (folha) {
    const a = relogioAviso.get(e.i), passou = a && t - a.t; if (passou > a?.dura + 1000) relogioAviso.delete(e.i);
    const q = quadroCache >= 0 ? quadroCache : cena.pose(e, t) ?? covil.quadro(e, t, quadroDe(folha, t, { anda, golpe, ferido: t - (e.ferido ?? -1e9), aviso: a && { passou, dura: a.dura }, fase: Number(e.i.slice(1)) || 0, calmo }));
    sombraFn(x + 8 * Z, y + 14.5 * Z, folha.sombra);
    g.save(); if (t - (e.ferido ?? -1e9) < 110) g.filter = 'brightness(1.9)';
    desenharQuadro(g, folha, q, x, y, Z, e.dir < 0); g.restore(); return;
  }
  if (e.k === 'j') {
    if (covil.dentro() && covil.guardado(e)) return; // dentro do casulo
    const morto = e.v <= 0, ferido = t - (e.ferido ?? -1e9);
    const emCombate = e.i === J.id && J.ent.get(J.eu?.alvo)?.k === 'c';
    const comemorando = t - (relogioComemorar.get(e.i) ?? -1e9) < 1500;
    const pose = poseCache ?? poseDe(t, { anda, golpe, combo, ferido, acao: e.z, tAcao: e._tAcao, morto, fase: Number(e.i.slice(1)) || 0, calmo, emCombate, comemorando });
    sombraFn(x + 8 * Z, y + 14.5 * Z, morto ? 11 : 6);
    g.save(); if (morto) g.globalAlpha = 0.75; if (ferido < 110) g.filter = 'brightness(1.9)';
    desenharPessoa(g, e.a, { arma: e.q[0], armadura: e.q[1] }, pose, x, y, Z, e.dir < 0); g.restore();
    if (e.i === J.id && J.eu?.veneno && !morto) for (let k = 0; k < 3; k++) { const f = (t / 900 + k / 3) % 1; g.fillStyle = `rgba(182,227,106,${1 - f})`; g.fillRect(x + (3 + k * 4) * Z, y + (2 - f * 9) * Z, 2 * Z, 2 * Z); }
    return;
  }
  const img = CRIATURA[e.t] ?? CRIATURA.lobo; let pulo = 0; // as de evento só têm folha: sem ela, um lobo parado
  sombraFn(x + 8 * Z, y + 14.5 * Z, img.width * 0.36);
  pulo = e.t === 'gosma' ? Math.round(Math.abs(Math.sin(t / (anda ? 120 : 420) + e.x)) * (anda ? 4 : 1)) : anda ? Math.floor(t / 100) % 2 : 0;
  const inv = golpe < 160 ? 3 * e.dir : 0, l = img.width * Z, h = img.height * Z, px = x + (8 - img.width / 2 + inv) * Z, py = y + (16 - img.height - pulo) * Z;
  g.save();
  if (t - (e.ferido ?? -1e9) < 110) g.filter = 'brightness(1.9)';
  if (e.dir < 0) { g.translate(px + l, py); g.scale(-1, 1); g.drawImage(img, 0, 0, l, h); } else g.drawImage(img, px, py, l, h);
  g.restore();
}

let marcasVistas = new Map();
function desenharMini(eu) {
  if (!J.minimapa || !J.mundo) return;
  desenharMinimapaHud(gm, J.minimapa, {
    lado: J.mundo.lado,
    criaturas: J.mundo.criaturas,
    lugares: J.mundo.lugares,
    estruturas: J.mundo.estruturas,
    masmorras: J.mundo.covil?.masmorras ?? [],
    ent: J.ent,
    eu,
    destino: covil.dentro() ? null : J.destino,
    ecoAtivo: paineis.agenteJoga(),
    doGrupo,
    grupo: J.grupo.membros,
    ocorrencias: J.ocorrencias,
    desafios: meusDesafios(),
    montes: montes(),
    sinalDe: s => paineis.sinalDe(s),
    modeloEvento: o => paineis.ev.modelo(o),
    eventoInscrito: o => paineis.ev.inscrito(o),
  });
}

// ---------- entrada ----------
function achar(sx, sy) { // entidade sob o cursor (coordenadas de tela em px físicos)
  if (sx < 0 || !J.mundo || !J.id) return null;
  const [ox, oy] = origem(), wx = (sx - ox) / Z / 16, wy = (sy - oy) / Z / 16; let m = null, d = 1.05;
  for (const e of J.ent.values()) {
    if (e.k === 'j') continue; const alto = J.mundo.criaturas[e.t]?.chefe || (e.g && /pinheiro|carvalho|arvore/.test(e.t)) ? 1 : 0;
    const q = Math.max(Math.abs(wx - e.px - 0.5), Math.max(0, Math.abs(wy - e.py - 0.4 + alto * 0.5) - alto * 0.5)) + (e.k === 'r' ? 0.25 : 0); if (q < d) { d = q; m = e; }
  }
  if (!m) for (const s of montes()) if (Math.abs(wx - s.x - 0.5) < 0.6 && Math.abs(wy - s.y - 0.5) < 0.6) m = s;
  for (const s of J.mundo.estruturas) if (Math.abs(wx - s.x - 0.5) < 0.6 && Math.abs(wy - s.y - 0.4) < 0.7) m = s;
  if (!m) for (const e of J.ent.values()) if (e.k === 'j' && e.i !== J.id && Math.abs(wx - e.px - 0.5) < 0.5 && Math.abs(wy - e.py - 0.4) < 0.6) m = e; // outro jogador: abre o perfil
  return m;
}
/** Para onde se está indo, mostrado no mapa. Some ao chegar, ou depois de alguns segundos sem andar. */
let rumo = null;
J.irPara = (x, y) => { rumo = { x, y }; J.destino = { x, y }; };
function rumar(eu, t) {
  if (!J.destino) return; if (!eu || Math.max(Math.abs(eu.x - J.destino.x), Math.abs(eu.y - J.destino.y)) <= 1) { J.destino = null; return; }
  if (rumo.de !== eu.x + ',' + eu.y) { rumo.de = eu.x + ',' + eu.y; rumo.t = t; } else if (t - rumo.t > 4000) J.destino = null;
}
/** Anda até a pessoa e só então abre a conversa. Qualquer outro comando no meio do caminho desiste dela. */
let aoEncontro = null;
J.falarCom = s => { J.irPara(s.x, s.y); enviar({ t: 'ir', x: s.x, y: s.y }); marca = { x: s.x, y: s.y, t: performance.now() }; aoEncontro = s; };
function encontrar(eu) { if (aoEncontro && eu && Math.max(Math.abs(eu.x - aoEncontro.x), Math.abs(eu.y - aoEncontro.y)) <= 1) { const s = aoEncontro; aoEncontro = null; if (s.papel !== 'Masmorra') paineis.conversar(s); } }
// No toque não existe "apontar": o que foi tocado mostra o nome por 4 s e, se for criatura, enquanto durar a luta.
let tocado = null;
function alvoTocado(t) {
  if (!tocado) return null; const a = tocado.i ? J.ent.get(tocado.i) ?? montes().find(s => s === tocado.a) : tocado.a;
  if (!a || (t > tocado.ate && !(a.k === 'c' && J.eu?.alvo === a.i))) { tocado = null; return null; } return a;
}
const casaEm = p => { const [ox, oy] = origem(), x = Math.floor((p.x - ox) / Z / 16), y = Math.floor((p.y - oy) / Z / 16); return x >= 0 && y >= 0 && x < J.mundo.lado && y < J.mundo.lado ? { x, y } : null; };
const irAte = c => { J.irPara(c.x, c.y); enviar({ t: 'ir', x: c.x, y: c.y }); marca = { ...c, t: performance.now() }; };
/** Segurar o chão continua a caminhada: a casa sob o dedo muda quando ele arrasta ou quando a câmera anda. */
let arrasto = null;
function arrastar(t) {
  if (!arrasto || !J.id || t - arrasto.t < 200) return; if (t - arrasto.ini < 350 && Math.hypot(arrasto.p.x - arrasto.p0.x, arrasto.p.y - arrasto.p0.y) < 12 * dprEfetivo) return; // toque comum
  const c = casaEm(arrasto.p); if (c && (c.x !== arrasto.c.x || c.y !== arrasto.c.y)) { arrasto.c = c; arrasto.t = t; irAte(c); }
}
for (const f of ['pointerup', 'pointercancel', 'pointerleave']) cv.addEventListener(f, () => { arrasto = null; });
addEventListener('blur', () => { arrasto = null; });
// O que o jogador ainda não fez por toque: enquanto falta, o alvo mais próximo diz como se faz.
const aprendeu = new Set((localStorage.getItem('vale.aprendeu') ?? '').split(',').filter(Boolean));
function aprender(id) { if (!aprendeu.has(id)) { aprendeu.add(id); localStorage.setItem('vale.aprendeu', [...aprendeu].join(',')); } }
J.reensinar = () => { aprendeu.clear(); localStorage.removeItem('vale.aprendeu'); paineis.ensinar(); };
/** Uma lição por vez: o bicho e, depois, o recurso mais próximo que dá para o nível de quem joga, longe o bastante para a dica não parecer apontar para o próprio personagem. Some se é a rotina ou o agente que está jogando. */
function licoes(eu) {
  if (aprendeu.size > 1 || !eu || !J.eu || J.eu.caido || J.eu.alvo || J.eu.plano?.situacao === 'rodando' || paineis.agenteJoga() || covil.dentro() || !$('#ensino').hidden) return [];
  const v = semMouse.matches ? 'Toque' : 'Clique', longe = a => Math.max(Math.abs(a.x - eu.x), Math.abs(a.y - eu.y)), perto = f => [...J.ent.values()].filter(a => longe(a) <= 7 && (Math.abs(a.x - eu.x) > 1 || a.y - eu.y > 2 || eu.y - a.y > 3) && f(a)).sort((a, b) => longe(a) - longe(b))[0], l = [];
  if (!aprendeu.has('atacar')) l.push([perto(a => a.k === 'c' && a.v > 0 && !a.ev && J.mundo.criaturas[a.t].nivel <= paineis.nivelEm('combate') + 1), `${v} para atacar`]);
  if (!aprendeu.has('coletar')) l.push([perto(a => a.k === 'r' && a.g > 0 && paineis.nivelEm(J.mundo.recursos[a.t].pericia) >= J.mundo.recursos[a.t].nivel), `${v} para coletar`]);
  return l.filter(q => q[0]).slice(0, 1);
}
function desenharLicao(texto, cx, y, t) {
  const h = letra(12, 13); g.font = `700 ${h}px Texto, sans-serif`; g.textAlign = 'center'; const l = g.measureText(texto).width + h * 1.2, a = h * 1.7, b = y - h * 0.6 - (calmo ? 0 : (Math.sin(t / 260) + 1) * Z);
  g.fillStyle = '#ffd27a'; g.strokeStyle = '#2a1b33'; g.lineWidth = Math.max(2, Z * 0.7); g.beginPath(); g.roundRect(cx - l / 2, b - a, l, a, h * 0.4); g.stroke(); g.fill();
  g.beginPath(); g.moveTo(cx - h * 0.45, b - 1); g.lineTo(cx + h * 0.45, b - 1); g.lineTo(cx, b + h * 0.5); g.fill(); g.fillStyle = '#2a1b33'; g.fillText(texto, cx, b - a * 0.31);
}
const pos = e => { const r = W / innerWidth; return { x: e.clientX * r, y: e.clientY * r }; };
cv.addEventListener('pointermove', e => { rato = pos(e); if (arrasto) arrasto.p = rato; cv.style.cursor = achar(rato.x, rato.y) ? 'pointer' : 'default'; });
cv.addEventListener('pointerleave', () => { rato = { x: -1, y: -1 }; });
cv.addEventListener('pointerdown', e => {
  if (e.button !== 0 || !J.id || !J.mundo) return; document.activeElement?.blur(); const p = pos(e), a = achar(p.x, p.y);
  aoEncontro = null; tocado = a && e.pointerType !== 'mouse' ? { a, i: a.k ? a.i : null, ate: performance.now() + 4000 } : null;
  if (a?.tipo) { const quem = paineis.atendente(a); if (quem) J.falarCom(quem); else { enviar({ t: 'ir', x: a.x, y: a.y }); paineis.abrir(a.tipo); } return; }
  if (a?.k === 'j') { if (+a.i.slice(1) > 5e8) avisar('Um companheiro do servidor: ajuda na masmorra e não ganha prêmio.'); else paineis.verPerfil(a.n); return; }
  if (a) { if (a.k === 'r' && !a.g) { avisar('Esgotado. Volta a crescer em instantes.'); return; } if (a.k) aprender(a.k === 'c' ? 'atacar' : 'coletar'); enviar({ t: 'alvo', id: a.i }); marca = { x: a.x, y: a.y, t: performance.now() }; return; }
  const c = casaEm(p), t = performance.now(); if (c) { irAte(c); arrasto = { p, p0: p, c, t, ini: t }; }
});
const teclas = new Set(), RUMO = { KeyW: [0, -1], ArrowUp: [0, -1], KeyS: [0, 1], ArrowDown: [0, 1], KeyA: [-1, 0], ArrowLeft: [-1, 0], KeyD: [1, 0], ArrowRight: [1, 0] };
let ultima = '0,0';
function direcao() { let x = 0, y = 0; for (const k of teclas) { x += RUMO[k][0]; y += RUMO[k][1]; } x = Math.sign(x); y = Math.sign(y); if (`${x},${y}` !== ultima) { ultima = `${x},${y}`; enviar({ t: 'dir', x, y }); } }
const digitando = () => !!document.activeElement?.matches('input:not([type=checkbox]), select, textarea');
addEventListener('keydown', e => {
  if (!J.id || e.ctrlKey || e.metaKey || e.altKey || document.querySelector('dialog[open]')) return;
  if (e.code === 'Escape') { if (document.activeElement === $('#fala')) paineis.falou(); else if (digitando()) paineis.sairDoCampo(); else paineis.fechar(); return; }
  if (digitando()) return;
  const seta = e.code.startsWith('Arrow'), foco = document.activeElement;
  if (seta && foco?.matches('#painel :not(h2)')) return; // dentro do painel as setas são do controle ou da rolagem
  if (!seta && RUMO[e.code] && !paineis.atalhos()) return;
  if (RUMO[e.code]) { e.preventDefault(); aoEncontro = J.destino = null; teclas.add(e.code); direcao(); return; }
  if (e.code === 'Enter' && !document.activeElement?.closest('a, button, summary')) { e.preventDefault(); paineis.falar(); return; }
  if (e.code === 'Space' && !foco?.closest('a, button, input, summary')) { e.preventDefault(); if (!e.repeat) agir(); return; }
  if (!e.repeat && paineis.atalhos() && e.key.toLowerCase() === 'q') { paineis.comer(); return; }
  if (!e.repeat && paineis.atalhos()) paineis.atalho(e.key.toLowerCase());
});
/** Espaço: coleta, ataca ou pega o que estiver mais perto. Apertar de novo em seguida passa para o próximo. */
let pulados = new Set(), agiuEm = 0;
// O sussurro sai para todos que estão perto; quem já entregou o recado não o ouve mais.
const brejoCalado = () => J.eu?.quadros.pouso?.missao >= J.mundo.historias.pouso.missoes.length;
/** Os inimigos com nome que são a etapa atual de alguma missão ou revanches marcadas, com o lugar em que aparecem. */
const meusDesafios = () => [
  ...Object.entries(J.eu?.quadros ?? {}).filter(([, q]) => q.etapa !== null && q.etapa < q.etapas).map(([id, q]) => J.mundo.historias[id].missoes[q.missao].etapas[q.etapa]).filter(e => e.tipo === 'desafio').map(e => ({ id: e.alvo, ...J.mundo.desafios[e.alvo] })),
  ...Object.values(J.eu?.quadros ?? {}).flatMap(q => q.revanches ?? []).filter(r => r.ativa && !r.vencida).map(r => ({ id: r.id, ...J.mundo.desafios[r.id] })),
];
J.meusDesafios = meusDesafios;
J.alvoAtual = t => J.ent.get(J.eu?.alvo) ?? alvoTocado(t);
const VERBO_PERICIA = { corte: 'Cortar', mineracao: 'Minerar', pesca: 'Pescar', coleta: 'Colher' };
const ICONE_PERICIA = { corte: 'machado_ferro', mineracao: 'picareta_ferro', pesca: 'vara_ferro', coleta: 'foice_ferro' };
function candidatoAcao(eu) {
  if (!eu || !J.mundo || !J.eu) return null;
  const longe = a => Math.max(Math.abs(a.x - eu.x), Math.abs(a.y - eu.y));
  const minhas = paineis.ev.minhas();
  const serve = a => a.k === 'c'
    ? a.v > 0 && (!a.ev || covil.dentro() || (a.ev === 2 && meusDesafios().some(d => d.id === a.t)) || minhas.some(o => paineis.ev.dentro(o, a, 2)))
    : a.k === 'r' && a.g > 0 && paineis.nivelEm(J.mundo.recursos[a.t].pericia) >= J.mundo.recursos[a.t].nivel;
  let perto = [...[...J.ent.values()].filter(serve), ...montes()].filter(a => longe(a) <= 12).sort((a, b) => longe(a) - longe(b));
  if (perto.some(a => a.ev)) perto = perto.filter(a => a.ev);
  if (covil.dentro()) perto.sort((a, b) => !!J.mundo.criaturas[a.t]?.chefe - !!J.mundo.criaturas[b.t]?.chefe);
  if (perto.length) return perto[0];
  const est = J.mundo.estruturas.filter(s => Math.max(Math.abs(s.x - eu.x), Math.abs(s.y - eu.y)) <= 3).sort((a, b) => longe(a) - longe(b))[0];
  return est ? { ...est, _est: true } : null;
}
J.acaoProxima = () => {
  const a = candidatoAcao(J.ent.get(J.id)); if (!a) return null;
  if (a._est) {
    const temNpc = !!a.papel || !!paineis.atendente(a);
    return { alvo: a, verbo: temNpc ? 'Falar' : 'Usar', icone: a.servico === 'mercadora' ? 'moeda' : 'ui_contratos', rotulo: `${temNpc ? 'Falar com' : 'Usar'} ${a.nome}` };
  }
  if (a.item) return { alvo: a, verbo: 'Pegar', icone: a.item, rotulo: `Pegar ${J.mundo.itens[a.item].nome}` };
  if (a.k === 'c') {
    const c = J.mundo.criaturas[a.t];
    return { alvo: a, verbo: 'Atacar', icone: J.eu?.equipado?.arma ?? 'espada_treino', rotulo: `Atacar ${c.nome}, nível ${covil.nivelDe(c)}` };
  }
  const r = J.mundo.recursos[a.t], slot = { corte: 'machado', mineracao: 'picareta', pesca: 'vara', coleta: 'foice' }[r.pericia];
  return { alvo: a, verbo: VERBO_PERICIA[r.pericia] ?? 'Coletar', icone: J.eu?.equipado?.[slot] ?? ICONE_PERICIA[r.pericia] ?? r.item, rotulo: `${VERBO_PERICIA[r.pericia] ?? 'Coletar'} ${r.nome}` };
};
$('#btn-agir')?.addEventListener('click', () => {
  const ac = J.acaoProxima(); if (!ac) { avisar('Nada perto para agir.'); return; }
  if (ac.alvo._est) { const q = paineis.atendente(ac.alvo); if (q) J.falarCom(q); else paineis.abrir(ac.alvo.tipo); return; }
  agir();
});
function agir() {
  const eu = J.ent.get(J.id), t = performance.now(); if (!eu || !J.mundo || !J.eu) return; if (t - agiuEm > 4000) pulados.clear();
  const longe = a => Math.max(Math.abs(a.x - eu.x), Math.abs(a.y - eu.y)), minhas = paineis.ev.minhas(), serve = a => a.k === 'c' ? a.v > 0 && (!a.ev || covil.dentro() || (a.ev === 2 && meusDesafios().some(d => d.id === a.t)) || minhas.some(o => paineis.ev.dentro(o, a, 2))) : a.k === 'r' && a.g > 0 && paineis.nivelEm(J.mundo.recursos[a.t].pericia) >= J.mundo.recursos[a.t].nivel;
  let perto = [...[...J.ent.values()].filter(serve), ...montes()].filter(a => longe(a) <= 12).sort((a, b) => longe(a) - longe(b)); if (perto.some(a => a.ev)) perto = perto.filter(a => a.ev); // no meio de um evento, só os inimigos dele
  if (covil.dentro()) perto.sort((a, b) => !!J.mundo.criaturas[a.t]?.chefe - !!J.mundo.criaturas[b.t]?.chefe); // primeiro raízes e casulos
  if (!perto.length) { avisar('Nada para coletar ou atacar por perto.'); return; }
  let a = perto.find(q => !pulados.has(q.i)); if (!a) { pulados.clear(); a = perto[0]; } pulados.add(a.i); agiuEm = t;
  aoEncontro = null; if (!enviar({ t: 'alvo', id: a.i })) return; marca = { x: a.x, y: a.y, t }; tocado = { a, i: a.k ? a.i : null, ate: t + 4000 };
  const c = J.mundo.criaturas[a.t]; $('#dito').textContent = a.item ? `Pegar ${J.mundo.itens[a.item].nome}` : a.k === 'c' ? `Atacar ${c.nome}, nível ${covil.nivelDe(c)}` : `Coletar ${J.mundo.recursos[a.t].nome}`;
}
addEventListener('keyup', e => { if (teclas.delete(e.code)) direcao(); });
addEventListener('blur', () => { teclas.clear(); direcao(); });
mini.addEventListener('click', () => paineis.abrir('mapa'));
$('#falar').addEventListener('submit', e => { e.preventDefault(); const f = $('#fala'), s = f.value.trim(); if (s && !enviar({ t: 'chat', texto: s, grupo: paineis.canalGrupo() })) return; f.value = ''; paineis.falou(); });

// ---------- portal ----------
function paraFora() { fecharPasseio(false); registro?.tirar(); registro = null; vitrine.encerrar(); document.body.classList.remove('partindo', 'chegando'); som.pararTudo(); filaContato.length = 0; tirosPend.clear(); relogioAcao.clear(); relogioGolpe.clear(); relogioComemorar.clear(); equipadoAntes = null; intro?.parar(); aguardandoIntro = false; emCena = false; paineis.ev.sair(); paineis.agenda.sair(); covil.sair(); esquecerArea(); J.id = null; J.eu = null; J.nome = ''; J.chaveNova = ''; J.temChave = false; J.ausencia = null; J.mercado = null; J.progresso = J.rota = J.apps = J.acesso = J.mfa = null; J.acessoErro = false; cam.pronta = false; document.body.classList.add('fora'); $('#jogo').hidden = true; $('#queda').hidden = true; sincronizarAtenuacao(); sincronizarMusica(); faixa(); }
J.semMouse = semMouse;
let carregandoAcesso = false;
J.carregarAcesso = async (forcar = false) => {
  if (carregandoAcesso || (!forcar && J.acesso)) return;
  carregandoAcesso = true;
  J.acessoErro = false;
  try {
    const r = await fetch('/api/conta/acesso', { cache: 'no-store' });
    if (r.ok) { J.acesso = await r.json(); J.acessoErro = false; }
    else J.acessoErro = true;
  } catch {
    J.acessoErro = true;
  }
  carregandoAcesso = false;
  paineis.redesenhar('perfil');
};
J.sair = async () => { rede.silenciar(); try { await pedir('/api/sair'); } catch { avisar('Sem conexão: você ainda não saiu.', 'ruim'); reconectar(); return; } semSessao = true; guardarDentro(false); paineis.fechar(); paraFora(); reconectar(); };
J.atualizarMfa = async () => {
  try { J.mfa = await pedir('/api/mfa/status'); } catch { J.mfa = null; }
  paineis.redesenhar('perfil');
  return J.mfa;
};
J.abrirSeguranca = abaInicial => abrirSeguranca({
  nome: J.nome,
  status: J.mfa,
  abaInicial,
  aoMudar: async msg => {
    await J.atualizarMfa();
    if (msg) avisar(msg, 'bom');
  },
});
J.trocarSenha = (semSenhaAtual = false) => abrirTrocaSenha({
  nome: J.nome,
  semSenhaAtual,
  aoEnviar: async dados => {
    trocandoSenha = true; sessaoCaiuNaTroca = false;
    try {
      await garantirStepUp(
        () => pedir('/api/conta/senha', dados),
        { motivo: semSenhaAtual ? 'Confirme o código do autenticador para criar a senha.' : 'Confirme o código do autenticador para trocar a senha.' },
      );
      trocandoSenha = false; sessaoCaiuNaTroca = false;
      J.acesso = null;
      rede.silenciar();
      reconectar();
    } catch (x) {
      trocandoSenha = false;
      if (sessaoCaiuNaTroca) { sessaoCaiuNaTroca = false; sessaoTerminou(); x.sessaoCaiu = true; }
      throw x;
    }
  },
  aoTrocar: criada => {
    avisar(criada ? 'Senha criada. As outras sessões foram encerradas.' : 'Senha alterada. As outras sessões foram encerradas.', 'bom');
    J.carregarAcesso(true);
    J.atualizarMfa();
  },
});
/** O servidor já encerrou a sessão e apagou o cookie: aqui só se volta ao portal. */
J.excluirConta = async () => {
  if (!J.acesso) await J.carregarAcesso(true);
  const ids = J.acesso?.identidades ?? [];
  abrirExclusao({
    nome: J.nome,
    temSenha: J.acesso ? !!J.acesso.temSenha : true,
    googleAtivo: !!J.acesso?.googleAtivo,
    temGoogle: ids.some(i => i.provedor === 'google'),
    appleAtivo: !!J.acesso?.appleAtivo,
    temApple: ids.some(i => i.provedor === 'apple'),
    aoExcluir: () => { rede.silenciar(); semSessao = true; guardarDentro(false); paineis.fechar(); if (J.id) paraFora(); $('#acesso-erro').textContent = ''; reconectar(); },
  });
};
function entrou() { $('#senha').value = $('#acesso-erro').textContent = ''; document.activeElement?.blur(); semSessao = false; guardarDentro(true); recemEntrou = true; reconectar(); }
let registro = null, emailAtivoPortal = false, visualDoLink = null;
const lerVisualDaUrl = () => decodificarVisualLink(location.hash) ?? decodificarVisualLink(location.search);
function limparHashVisual() {
  try {
    if (decodificarVisualLink(location.hash)) history.replaceState(null, '', location.pathname + location.search);
  } catch { /* sandbox ou iframe restrito */ }
}
function abrirCadastroNovo(inicialVisualExplicito = null) {
  if (registro) return;
  baixarIntroducao().catch(() => {}); // já vem vindo enquanto se escolhe o visual
  let antes = ''; const nome = $('#nome').value.trim(), senha = $('#senha').value; $('#acesso-erro').textContent = '';
  const inicialVisual = inicialVisualExplicito ?? visualDoLink ?? lerVisualDaUrl();
  registro = abrirRegistro({
    nome, senha, emailAtivo: emailAtivoPortal, inicialVisual, criar: m => pedir('/api/registrar', { ...m, cookie: true }),
    aoMudar: (a, n) => { if (antes && antes !== String(a)) som.ui('clique'); antes = String(a); vitrine.provar(a, n); },
    aoVoltar: () => { registro = null; visualDoLink = null; limparHashVisual(); vitrine.encerrar(); $('#criar').focus({ preventScroll: true }); },
    aoConcluir: chegar,
  });
}
$('#criar').addEventListener('click', () => abrirCadastroNovo());
/** A conta existe: a coluna sai, a praça comemora e só então se entra no jogo, com a introdução. */
async function chegar(nome, resp = null) {
  visualDoLink = null;
  aguardandoIntro = true; guardarDentro(true); document.activeElement?.blur(); document.body.classList.add('partindo', 'chegando');
  $('#chegada strong').textContent = nome; $('#dito').textContent = `${nome} chegou ao vale.`; som.marco('conquista_epica');
  await vitrine.festejar(); registro?.tirar(); registro = null; entrou(); assistir();
  if (resp?.emailConfirmacao) setTimeout(() => avisar('Se esse e-mail puder ser usado, enviamos um link de confirmação.', 'bom'), 600);
}
function passear() { document.body.classList.add('passeando'); $('#voltar-entrada').hidden = false; cam.pronta = false; vitrine.acordar(); $('#voltar-entrada').focus(); }
function fecharPasseio(devolverFoco = true) {
  if (!passeando()) return;
  document.body.classList.remove('passeando'); $('#voltar-entrada').hidden = true; vitrine.encerrar();
  if (devolverFoco) $('.ver-vale').focus({ preventScroll: true });
}
$('.ver-vale').addEventListener('click', passear);
// Ranking da entrada: só é pedido quando alguém abre. Está no endereço (#ranking) para o Voltar do aparelho fechar.
const quadroRanking = $('#ranking');
let pedidoRanking = 0;
async function buscarRankingGeral() {
  const pedido = ++pedidoRanking, corpo = $('#ranking-corpo');
  corpo.replaceChildren(el('p', { class: 'fraco' }, 'Carregando ranking…'));
  let linhas = null;
  try { const r = await fetch('/api/ranking?lista=geral'); if (r.ok) linhas = (await r.json()).linhas; } catch { /* sem rede: oferece tentar de novo */ }
  if (pedido !== pedidoRanking) return;
  if (!linhas) corpo.replaceChildren(el('p', { role: 'alert' }, 'Não foi possível carregar o ranking.'), el('button', { type: 'button', onclick: () => { $('#ranking-fechar').focus(); buscarRankingGeral(); } }, 'Tentar de novo'));
  else if (!linhas.length) corpo.replaceChildren(el('p', { class: 'fraco' }, 'Ainda não há posições.'));
  else corpo.replaceChildren(el('ol', {}, linhas.map(p => el('li', {}, el('span', {}, `${p.pos}. ${p.nome}`), el('span', { class: 'fraco' }, `${p.valor} ${p.valor === 1 ? 'nível' : 'níveis'}`)))));
}
function rankingPeloEndereco() {
  const quer = location.hash === '#ranking' && !J.id && document.body.classList.contains('fora');
  if (quer && !quadroRanking.open) { buscarRankingGeral(); quadroRanking.showModal(); } else if (!quer && quadroRanking.open) quadroRanking.close();
}
$('.ir-ranking').addEventListener('click', e => { e.preventDefault(); history.pushState({ ranking: true }, '', '#ranking'); rankingPeloEndereco(); });
$('#ranking-fechar').addEventListener('click', () => quadroRanking.close());
quadroRanking.addEventListener('close', () => {
  if (location.hash === '#ranking') { if (history.state?.ranking) history.back(); else history.replaceState(null, '', location.pathname + location.search); }
  if (!J.id) $(passeando() ? '#voltar-entrada' : '.ir-ranking').focus({ preventScroll: true });
});
addEventListener('popstate', rankingPeloEndereco);
addEventListener('hashchange', () => {
  rankingPeloEndereco();
  const v = decodificarVisualLink(location.hash);
  if (v) visualDoLink = v;
});
$('#voltar-entrada').addEventListener('click', () => fecharPasseio());
$('#rever').addEventListener('click', () => {
  const rolagem = $('#portal').scrollTop; // a introdução desmonta a página e a rolagem se perde
  assistir(() => { $('#portal').scrollTop = rolagem; });
});
J.mudarVisual = () => {
  const base = visualDoLink ?? J.eu.aparencia;
  visualDoLink = null;
  limparHashVisual();
  abrirCriador({
    aparencia: base,
    equipado: J.eu.equipado,
    salvar: a => {
      if (!rede.conectado()) throw new Error('Sem conexão. Tente de novo em instantes.');
      enviar({ t: 'personalizar', aparencia: a.length === 10 && a[9] === 0 ? a.slice(0, 9) : a });
    },
  });
};
const resetarAcesso = ligarAcesso(
  quem => pedir('/api/entrar', { ...quem, cookie: true }),
  async r => {
    document.body.classList.add('partindo'); if (!calmo) await new Promise(res => { setTimeout(res, 420); }); entrou(); // a coluna sai antes de a cena mudar
    if (r?.voltou) avisar('A exclusão da conta foi cancelada. Tudo continua como estava.', 'bom');
    if (r?.usouRecuperacao) {
      const rest = r.codigosRestantes ?? 0;
      avisar(rest === 0
        ? 'Você usou seu último código de recuperação. Gere novos em Perfil, em Conta.'
        : `Entrada feita com código de recuperação. Resta${rest === 1 ? '' : 'm'} ${rest} código${rest === 1 ? '' : 's'}.`,
      rest <= 2 ? 'ruim' : '');
    }
  },
);
// ---------- controle de som (efeitos e música) ----------
const somBtn = $('#som-btn'), somPop = $('#som-pop'), somFaixa = $('#som-faixa'), somSfxVol = $('#som-vol'), somSfxPct = $('#som-pct'), somVol = $('#som-mus-vol'), somPct = $('#som-mus-pct'), somMudo = $('#som-mudo');
let timerSom = null, ultimoCliqueSom = -1e9;
function pintarSom() {
  const s = musica.estado(), e = som.estado(), pctM = Math.round(s.vol * 100), pctS = Math.round(e.vol * 100);
  const off = (s.mudo || pctM === 0) && (e.mudo || pctS === 0);
  somBtn.classList.toggle('mudo', off);
  somBtn.setAttribute('aria-label', off ? 'Som desligado' : `Som ligado. Efeitos ${pctS}%, música ${pctM}%`);
  somFaixa.textContent = s.titulo;
  somSfxVol.value = String(pctS); somSfxPct.textContent = `${pctS}%`;
  somVol.value = String(pctM); somPct.textContent = `${pctM}%`;
  somMudo.textContent = s.mudo && e.mudo ? 'Ativar' : 'Silenciar';
}
function fecharSom() {
  if (!somPop.hidden) { somPop.hidden = true; somBtn.setAttribute('aria-expanded', 'false'); }
  if (timerSom) { clearInterval(timerSom); timerSom = null; }
}
J.fecharSom = fecharSom;
somBtn.addEventListener('click', e => {
  e.stopPropagation(); destravarSom(); const abrir = somPop.hidden;
  if (abrir) { paineis.fecharMais?.(); paineis.agenda.fechar?.(); }
  somPop.hidden = !abrir; somBtn.setAttribute('aria-expanded', String(abrir));
  if (abrir) { som.ui('clique'); pintarSom(); timerSom ??= setInterval(pintarSom, 1000); }
  else if (timerSom) { clearInterval(timerSom); timerSom = null; }
});
somSfxVol.addEventListener('input', () => {
  const v = Number(somSfxVol.value) / 100;
  destravarSom();
  if (v > 0 && som.estado().mudo) som.setMudo(false);
  som.setVolume(v); pintarSom();
  const agora = performance.now(); if (v > 0 && agora - ultimoCliqueSom >= 90) { ultimoCliqueSom = agora; som.ui('clique'); }
});
somVol.addEventListener('input', () => {
  const v = Number(somVol.value) / 100;
  destravarSom();
  if (v > 0 && musica.estado().mudo) musica.setMudo(false);
  musica.setVolume(v); pintarSom();
});
somMudo.addEventListener('click', () => {
  destravarSom();
  const novoMudo = !(musica.estado().mudo && som.estado().mudo);
  musica.setMudo(novoMudo); som.setMudo(novoMudo);
  if (novoMudo) som.pararTudo();
  pintarSom();
});
document.addEventListener('pointerdown', e => { if (!somPop.hidden && !e.target.closest?.('#som')) fecharSom(); });
addEventListener('keydown', e => { if (e.code !== 'Escape' || quadroRanking.open) return; if (!somPop.hidden) fecharSom(); else fecharPasseio(); }); // o som fecha primeiro
pintarSom();
function abrirCadastroSocial({ cadastro, provedor, email, nomeSugerido }) {
  baixarIntroducao().catch(() => {});
  fecharPasseio(false);
  let antes = ''; $('#acesso-erro').textContent = '';
  const inicialVisual = visualDoLink ?? lerVisualDaUrl();
  registro = abrirRegistro({
    nome: nomeSugerido || '',
    inicialVisual,
    social: { cadastro, provedor: provedor || 'google', email: email || '' },
    criar: m => pedir('/api/auth/social/completar', { ...m, cookie: true }),
    aoMudar: (a, n) => { if (antes && antes !== String(a)) som.ui('clique'); antes = String(a); vitrine.provar(a, n); },
    aoVoltar: () => { registro = null; vitrine.encerrar(); $('#criar').focus({ preventScroll: true }); },
    aoConcluir: chegar,
  });
}
async function iniciarPortalSocial() {
  const linkVisual = lerVisualDaUrl();
  if (linkVisual) visualDoLink = linkVisual;
  const ret = lerRetornoSocial();
  const promProvedores = provedores().then(p => {
    const box = $('#acesso-social');
    if (box && (p.google || p.apple)) {
      box.replaceChildren(...blocoSocial({
        google: p.google,
        apple: p.apple,
        textoGoogle: 'Continuar com Google',
        textoApple: 'Continuar com Apple',
        aoGoogle: () => iniciarGoogle({ acao: 'entrar' }),
        aoApple: () => iniciarApple({ acao: 'entrar' }),
        aoErro: x => { $('#acesso-erro').textContent = x.message; },
      }));
      box.hidden = false;
    }
    emailAtivoPortal = !!p.email;
    const recWrap = $('#link-recuperar-wrap');
    if (recWrap) recWrap.hidden = !p.email;
  }).catch(() => {});
  if (linkVisual && !J.dentro && !ret && !registro && location.hash !== '#ranking') {
    Promise.race([
      promProvedores,
      new Promise(res => { setTimeout(res, 3000); }),
    ]).then(() => {
      if (!J.id && !J.dentro && !registro && visualDoLink && location.hash !== '#ranking') {
        abrirCadastroNovo(visualDoLink);
      }
    });
  }
  if (!ret) return;
  if (ret.erro) {
    if (J.dentro) avisar(ret.erro, 'ruim');
    else $('#acesso-erro').textContent = ret.erro;
    return;
  }
  if (!ret.ticket) return;
  try {
    const r = await concluirSocial(ret.ticket);
    if (r.estado === 'mfa' && r.acao === 'excluir' && r.desafio) {
      abrirDesafioExclusaoMfa({
        desafio: r.desafio,
        nome: r.nome,
        aoExcluir: () => { rede.silenciar(); semSessao = true; guardarDentro(false); paineis.fechar(); if (J.id) paraFora(); $('#acesso-erro').textContent = ''; reconectar(); },
      });
    } else if (r.estado === 'mfa' || r.mfa) {
      semSessao = true; guardarDentro(false); document.body.classList.add('fora');
      fecharPasseio(false);
      resetarAcesso.mostrarMfa(r, r.nome);
    } else if (r.estado === 'entrou') {
      semSessao = false; guardarDentro(true); recemEntrou = true;
      document.body.classList.remove('fora');
      if (r.voltou) setTimeout(() => avisar('A exclusão da conta foi cancelada. Tudo continua como estava.', 'bom'), 600);
    } else if (r.estado === 'cadastro') {
      semSessao = true; guardarDentro(false); document.body.classList.add('fora');
      setTimeout(() => abrirCadastroSocial(r), 50);
    } else if (r.estado === 'vinculado') {
      J.acesso = null;
      const rotuloProv = nomeProvedor(r.provedor);
      setTimeout(() => { avisar(`Conta ${rotuloProv} conectada ao seu personagem.`, 'bom'); J.carregarAcesso(true); }, 500);
    } else if (r.estado === 'excluido') {
      semSessao = true; guardarDentro(false); document.body.classList.add('fora');
      abrirConfirmacaoExclusao({ apagaEm: r.apagaEm });
    }
  } catch (x) {
    if (J.dentro) setTimeout(() => avisar(x.message, 'ruim'), 500);
    else $('#acesso-erro').textContent = x.message;
  }
}
if (J.dentro) document.body.classList.remove('fora');
rankingPeloEndereco();
sincronizarMusica();
faixa(); carregarFolhas(); carregarObras();
iniciarPortalSocial().finally(() => conectar());
requestAnimationFrame(quadro);
medidor.configurarAcoes({
  modoGpu: () => (getConfigGPU().ativo ? 'gpu' : 'cpu'),
  alternarGpu: valor => {
    const antes = getConfigGPU().ativo;
    const prox = valor === 'gpu' || valor === 'webgl' ? 'webgl' : valor === 'cpu' ? 'cpu' : (antes ? 'cpu' : 'webgl');
    setModoGPU(prox);
    const depois = getConfigGPU().ativo;
    if (antes !== depois) limparCacheRender();
    return depois ? 'gpu' : 'cpu';
  },
});
medidor.registrarFonte('personagens', () => {
  const s = statsCache();
  return {
    pintura: s.gpu.ativo ? `GPU (${s.gpu.versaoGL})` : 'CPU',
    cache: `${s.quente + s.morno}/${s.limite}`,
    acertos: `${s.hits}/${s.hits + s.misses}`,
    bitmaps: s.bitmaps,
    fila: s.filaPendente,
  };
});
medidor.registrarFonte('render', () => {
  const sol = iluminacao.solAtual(Date.now() + (J.relogio || 0));
  return {
    escala: `DPR ${dprEfetivo} · Z${Z}`,
    clima: `${sol.rotulo} (${sol.hora.toFixed(1)}h) · ${iluminacao.getQualidade()}`,
    entidades: J.ent.size,
    blocosPintados: gerenciadorBlocos?.stats().pintados ?? blocos.size,
  };
});
medidor.registrarFonte('mapa', () => {
  const sb = gerenciadorBlocos?.stats();
  const sf = statsFolhas();
  const sc = statsCenario();
  return {
    blocos: sb ? `${sb.carregados}/${sb.total} (fila ${sb.filaPintura})` : '-',
    criaturas: `${sf.carregadas}/${sf.total}`,
    cenario: `${sc.carregadas}/${sc.total}`,
  };
});
medidor.registrarFonte('rede', () => {
  const p = window.__VALE_PROTO__;
  const st = typeof p?.stats === 'function' ? p.stats() : null;
  if (!st) return { status: rede.conectado() ? 'online' : 'offline' };
  return {
    proto: `${st.mode || '?'} (${st.state || '?'})`,
    resyncs: st.resyncs ?? 0,
    erros: st.errors ?? 0,
  };
});
window.__VALE_RENDER__ = {
  stats: () => ({ dprNat: dprNativo(), dprEfetivo, W, H, Z, p95Ms: +ultimoP95.toFixed(2), fps: +ultimoFps.toFixed(1), qualidade: iluminacao.getQualidade(), clima: iluminacao.solAtual(Date.now() + (J.relogio || 0)).rotulo }),
  fixarDpr: v => { escalaTravada = v != null; dprEfetivo = v ?? dprTeto(); medir(); rede.atualizarViewport?.(); },
  setQualidade: q => { qualidadeTravada = q != null; return iluminacao.setQualidade(q ?? iluminacao.getQualidadePadrao()); },
  fixarHora: h => iluminacao.fixarHora(h),
  sol: () => iluminacao.solAtual(Date.now() + (J.relogio || 0)),
};

