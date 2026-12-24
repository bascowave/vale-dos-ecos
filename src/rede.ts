// WebSocket dos navegadores: envia só o que mudou, só para quem está perto.
import { WebSocketServer, type WebSocket } from 'ws';
import type { IncomingMessage, Server } from 'node:http';
import * as z from 'zod';
import * as conteudo from './conteudo.ts';
import type { Banco } from './banco.ts';
import { esquemaAparencia } from './aparencia.ts';
import { LUGARES } from './mapa.ts';
import { ALCANCE_CONVERSA } from './npcs.ts';
import { VILAREJOS } from './vilarejos.ts';
import { HISTORIAS } from './missoes.ts';
import { QUADROS, minutosDaMissao, minutosPara, premioDaMissao } from './contratos.ts';
import { MODOS } from './ranking.ts';
import { TRATO } from './falas.ts';
import { FAIXAS, MODOS_ECO, catalogo } from './eventos.ts';
import { CRIATURAS_EVENTO } from './ocorrencias.ts';
import { descreverPremio } from './premios.ts';
import type { Evento, Fala, Jogador, Mundo } from './mundo.ts';
import { descreverPasso, esquemaInstintos, esquemaPlano, prepararPlano, resolver } from './plano.ts';
import { oportunidades } from './resumo.ts';
import { planejar } from './objetivos.ts';
import { dizerPrevisao, progresso } from './progresso.ts';

const nomeCurto = z.string().min(1).max(40);
const mensagem = z.discriminatedUnion('t', [
  z.object({ t: z.literal('entrar'), token: z.string().max(100).optional() }),
  z.object({ t: z.literal('assistir') }),
  z.object({ t: z.literal('dir'), x: z.int().min(-1).max(1), y: z.int().min(-1).max(1) }),
  z.object({ t: z.literal('ir'), x: z.int().min(0).max(159), y: z.int().min(0).max(159) }),
  z.object({ t: z.literal('alvo'), id: z.string().max(12) }),
  z.object({ t: z.literal('plano'), plano: esquemaPlano, breve: z.boolean().optional() }),
  z.object({ t: z.literal('parar') }), z.object({ t: z.literal('assumir') }), z.object({ t: z.literal('devolver') }),
  z.object({ t: z.literal('dispensar_passos') }),
  z.object({ t: z.literal('agente'), sim: z.boolean() }),
  z.object({ t: z.literal('instintos'), instintos: esquemaInstintos }),
  z.object({ t: z.literal('equipar'), item: nomeCurto }), z.object({ t: z.literal('comer'), item: nomeCurto }),
  z.object({ t: z.literal('largar'), item: nomeCurto, quantidade: z.int().min(1).max(5000).optional() }),
  z.object({ t: z.literal('chat'), texto: z.string().min(1).max(200), grupo: z.boolean().optional() }),
  z.object({ t: z.literal('grupo'), op: z.enum(['convidar', 'aceitar', 'recusar', 'sair', 'expulsar']), nome: nomeCurto.optional() }),
  z.object({ t: z.literal('personalizar'), aparencia: esquemaAparencia.optional(), frase: z.string().max(80).optional() }),
  z.object({ t: z.literal('perfil'), nome: nomeCurto }),
  z.object({ t: z.literal('mercado') }),
  z.object({ t: z.literal('conquistas'), vistas: z.boolean().optional(), destaque: z.array(z.string().max(60)).max(3).optional(), titulo: z.string().max(60).nullable().optional() }),
  z.object({ t: z.literal('contrato'), op: z.enum(['aceitar', 'desistir']), id: z.int() }),
  z.object({ t: z.literal('missao'), quadro: nomeCurto }),
  z.object({ t: z.literal('rota') }),
  z.object({ t: z.literal('anunciar'), item: nomeCurto, quantidade: z.int().min(1).max(2000), preco: z.int().min(1).max(1_000_000) }),
  z.object({ t: z.literal('encomendar'), item: nomeCurto, quantidade: z.int().min(1).max(2000), preco: z.int().min(1).max(1_000_000) }),
  z.object({ t: z.literal('fechar_oferta'), id: z.int(), quantidade: z.int().min(1).max(2000) }),
  z.object({ t: z.literal('cancelar_oferta'), id: z.int() }),
  z.object({ t: z.literal('eventos') }),
  z.object({ t: z.literal('evento'), op: z.enum(['participar', 'sair']), id: nomeCurto }),
  z.object({ t: z.literal('grimorio'), op: z.enum(['salvar', 'apagar']), nome: nomeCurto, plano: esquemaPlano.optional() }),
]);
type Mensagem = z.infer<typeof mensagem>;

interface Conexao {
  ws: WebSocket; cookie: string | null; sessao: string | null; p: Jogador | null; assiste: boolean; visto: Map<string, number>; fichas: number; em: number; vivo: boolean; grupo: string; andamento: string; eventos: number;
  aoEvento: ((e: Evento) => void) | null;
}

export class Rede {
  private readonly conexoes = new Set<Conexao>();
  private readonly mundo: Mundo;
  private readonly banco: Banco;
  private readonly boasVindas: string;
  private quadros = 0;
  private eventosEm = 0; // até a próxima vez em que a tela pode receber os eventos
  private camera = { x: 80, y: 80, id: '' as string, ate: 0 };

  constructor(servidor: Server, mundo: Mundo, banco: Banco, versao: string, lerCookie: (req: IncomingMessage) => string | null) {
    this.mundo = mundo; this.banco = banco;
    this.boasVindas = JSON.stringify({
      t: 'mundo', versao, conquistas: !!mundo.feitos?.mostra, lado: mundo.mapa.lado, chao: Buffer.from(mundo.mapa.chao).toString('base64'), casas: mundo.mapa.casas, estruturas: mundo.mapa.estruturas, lugares: LUGARES.map(({ id, nome, x, y, raio, nivel, vilarejo }) => ({ id, nome, x, y, raio, nivel, vilarejo })),
      vilarejos: Object.fromEntries(VILAREJOS.map(v => [v.id, { quem: v.quem, saudacao: v.saudacao, pedidos: v.pedidos }])), trato: TRATO,
      historias: Object.fromEntries(Object.entries(HISTORIAS).map(([k, h]) => [k, { ...h, missoes: h.missoes.map(m => ({ ...m, premio: premioDaMissao(m), minutos: minutosDaMissao(m) })) }])), confianca: conteudo.CONFIANCA, alcanceConversa: ALCANCE_CONVERSA, tamanhos: conteudo.TAMANHOS, maxAceitos: conteudo.CONTRATOS_ACEITOS,
      itens: conteudo.ITENS, recursos: conteudo.RECURSOS, criaturas: conteudo.CRIATURAS, receitas: conteudo.RECEITAS, pericias: conteudo.PERICIAS, mochila: { base: conteudo.ESPACOS_MOCHILA, alforje: conteudo.ESPACOS_POR_ALFORJE, precos: conteudo.PRECO_ALFORJES }, patentes: conteudo.PATENTES, modos: MODOS, limites: Object.fromEntries(Object.keys(conteudo.ITENS).map(k => [k, conteudo.limiteDeCompra(k)])),
      niveis: Array.from({ length: conteudo.NIVEL_MAXIMO + 1 }, (_, n) => conteudo.xpDoNivel(n + 1)),
      ...(mundo.eventos ? { eventos: { modelos: catalogo(), criaturas: CRIATURAS_EVENTO, faixas: FAIXAS, modos: MODOS_ECO } } : {}), // sem a chave ligada, a mensagem é a de sempre
    });
    const wss = new WebSocketServer({
      server: servidor, path: '/ws', maxPayload: 16 * 1024,
      verifyClient: ({ req }: { req: IncomingMessage }) => { // só páginas servidas por este mesmo endereço
        const o = req.headers.origin; if (!o) return true;
        try { return new URL(o).host === req.headers.host; } catch { return false; }
      },
    });
    wss.on('connection', (ws, req) => this.aceitar(ws, lerCookie(req)));
    mundo.aoFalar.add(f => { const j = this.fala(f); for (const c of this.conexoes) if (!f.grupo || (c.p && mundo.grupos.de(c.p)?.id === f.grupo)) this.enviar(c, j); });
    mundo.eventos?.aoTerminar.add((conta, r) => { for (const c of this.conexoes) if (c.p?.d.id === conta) this.enviar(c, { t: 'resultado', id: r.id, modelo: r.modelo, nome: r.nome, estado: r.estado, elegivel: r.elegivel, contribuicao: Math.round(r.parte * 100), pontos: r.pontos, modo: MODOS_ECO[r.modo], mortes: r.mortes, motivo: r.motivo, premio: r.premio ? descreverPremio(r.premio) : '' }); });
    setInterval(() => { for (const c of this.conexoes) { if (!c.vivo) { c.ws.terminate(); continue; } c.vivo = false; c.ws.ping(); if (c.p && !this.banco.contaDaSessao(c.sessao!)) this.expulsar(c); } }, 30_000).unref();
  }

  private fala(f: Fala) { return JSON.stringify({ t: 'chat', em: f.t, de: f.de, id: f.id, agente: f.agente, grupo: !!f.grupo, texto: f.texto }); }
  private enviar(c: Conexao, dado: string | object) { if (c.ws.readyState === 1 && c.ws.bufferedAmount < 1_000_000) c.ws.send(typeof dado === 'string' ? dado : JSON.stringify(dado)); }

  /** Sair numa aba, ou o fim do prazo, vale para todas as conexões daquela sessão. */
  encerrarSessao(token: string) { for (const c of this.conexoes) if (c.p && c.sessao === token) this.expulsar(c); }
  private expulsar(c: Conexao) { this.sair(c); c.visto.clear(); this.enviar(c, { t: 'sessao_invalida' }); }

  private aceitar(ws: WebSocket, cookie: string | null) {
    if (this.conexoes.size >= 1000) { ws.close(1013, 'cheio'); return; }
    const c: Conexao = { ws, cookie, sessao: null, p: null, assiste: false, visto: new Map(), fichas: 60, em: Date.now(), vivo: true, grupo: '', andamento: '', eventos: 0, aoEvento: null };
    this.conexoes.add(c); this.enviar(c, this.boasVindas);
    ws.on('pong', () => { c.vivo = true; });
    ws.on('error', () => ws.terminate());
    ws.on('close', () => { this.conexoes.delete(c); this.sair(c); });
    ws.on('message', dado => {
      const t = Date.now(); c.fichas = Math.min(60, c.fichas + (t - c.em) * 0.03); c.em = t;
      if (c.fichas < 1) return; c.fichas--;
      let bruto: unknown; try { bruto = JSON.parse(String(dado)); } catch { return; }
      const m = mensagem.safeParse(bruto); if (m.success && ['ir', 'rota', 'conquistas', 'eventos'].includes(m.data.t)) c.fichas -= 2; // procurar caminho e planejar custam mais que as outras mensagens
      if (!m.success) { this.enviar(c, { t: 'erro', texto: 'Pedido inválido.' }); return; }
      try { this.tratar(c, m.data); } catch (e) { console.error('Erro ao tratar mensagem', m.data.t, e); this.enviar(c, { t: 'erro', texto: 'Algo deu errado no servidor.' }); }
    });
  }

  private sair(c: Conexao) {
    if (!c.p) return;
    if (c.aoEvento) c.p.ouvintes.delete(c.aoEvento);
    this.mundo.desconectar(c.p); c.p = null;
  }

  private tratar(c: Conexao, m: Mensagem) {
    const w = this.mundo;
    if (m.t === 'assistir') { this.sair(c); c.assiste = true; c.visto.clear(); c.eventos = 0; return; }
    if (m.t === 'entrar') {
      const token = m.token ?? c.cookie, conta = token && this.banco.contaDaSessao(token), p = conta && w.entrar(conta);
      if (!p) { this.enviar(c, { t: 'sessao_invalida' }); return; }
      this.sair(c); c.p = p; c.sessao = token; c.assiste = false; c.visto.clear();
      const ausencia = w.conectar(p);
      c.aoEvento = e => this.enviar(c, { t: 'evento', tipo: e.tipo, texto: e.texto, em: e.t }); p.ouvintes.add(c.aoEvento);
      this.enviar(c, { t: 'entrou', id: p.id, nome: p.d.nome, ausencia, chave: this.banco.temChave(p.d.id), eventos: p.eventos.slice(-30).map(e => ({ tipo: e.tipo, texto: e.texto, em: e.t })) });
      c.grupo = ''; c.andamento = ''; c.eventos = 0;
      for (const f of [...w.falas.slice(-20), ...w.grupos.falasDe(p)].sort((a, b) => a.t - b.t)) this.enviar(c, this.fala(f));
      this.enviar(c, this.eu(p)); return;
    }
    const p = c.p; if (!p) return;
    const erro = (r: { ok: boolean; erro?: string }) => { if (!r.ok) this.enviar(c, { t: 'erro', texto: r.erro }); return r.ok; };
    const feito = (texto: string) => { w.evento(p, 'mercado', texto); this.mercado(c, p); };
    switch (m.t) {
      case 'dir': w.mover(p, m.x, m.y); break;
      case 'ir': w.irPara(p, m.x, m.y); break;
      case 'alvo': w.mirar(p, m.id); break;
      case 'plano': { const r = w.iniciarPlano(p, m.plano, 'humano', m.breve); if (erro(r) && r.ok) for (const a of r.avisos ?? []) this.enviar(c, { t: 'erro', texto: a }); break; }
      case 'dispensar_passos': p.d.primeiros = null; p.sujo = true; break;
      case 'assumir': w.tomar(p); break;
      case 'parar': if (w.controle(p) === 'a') w.tomar(p); else w.parar(p); break; // parar sem trancar deixaria o agente recomeçar em seguida
      case 'devolver': w.retomar(p); break;
      case 'agente': w.permitirAgente(p, m.sim); break;
      case 'instintos': p.d.instintos = m.instintos; p.sujo = true; break;
      case 'equipar': erro(w.equipar(p, m.item)); break;
      case 'comer': erro(w.comer(p, m.item)); break;
      case 'largar': erro(w.largarItem(p, m.item, m.quantidade)); break;
      case 'chat': erro(w.falar(p, m.texto, false, m.grupo)); break;
      case 'grupo': {
        const g = w.grupos, nome = m.nome ?? '';
        const r = m.op === 'convidar' ? g.convidar(p, nome) : m.op === 'expulsar' ? g.expulsar(p, nome) : m.op === 'sair' ? g.sair(p) : g.responder(p, m.op === 'aceitar', m.nome);
        if (erro(r) && m.op === 'convidar') this.enviar(c, { t: 'evento', tipo: 'grupo', texto: `Convite enviado a ${nome}.`, em: w.agora });
        break;
      }
      case 'personalizar': w.personalizar(p, m); break;
      case 'perfil': { const f = w.perfil(m.nome); if (f) this.enviar(c, { t: 'perfil', ...f }); else this.enviar(c, { t: 'erro', texto: 'Ninguém com esse nome.' }); break; }
      case 'mercado': this.mercado(c, p); break;
      case 'conquistas': {
        const f = w.feitos; if (!f?.mostra) break; if (m.vistas) f.marcarVistas(p);
        if (m.destaque || m.titulo !== undefined) erro(f.enfeitar(p, m)); this.enviar(c, { t: 'conquistas', ...f.pessoal(p) }); break;
      }
      case 'eventos': if (w.eventos) this.enviar(c, { t: 'eventos', ...w.eventos.pessoal(p) }); break;
      case 'evento': {
        if (!w.eventos) { erro({ ok: false, erro: 'Os eventos estão desligados neste servidor.' }); break; }
        const r = m.op === 'participar' ? w.eventos.inscrever(p, m.id) : w.eventos.sair(p, m.id); if (erro(r) && r.ok) w.evento(p, 'ocorrencia', r.valor!); break;
      }
      case 'contrato': case 'missao': {
        const r = m.t === 'missao' ? w.contratos.aceitarMissao(p, m.quadro) : m.op === 'aceitar' ? w.contratos.aceitar(p, m.id) : w.contratos.desistir(p, m.id);
        if (erro(r) && r.ok) w.evento(p, 'pedido', r.valor!); break;
      }
      case 'rota': {
        const j = planejar(w, p), textos = (r: typeof j.rota) => ({ ...r, textos: r.passos.map(descreverPasso) });
        this.enviar(c, { t: 'rota', objetivos: j.objetivos, rota: textos(j.rota), aceitar: j.aceitar, rotaSeAceitar: j.rota_se_aceitar && textos(j.rota_se_aceitar) }); break;
      }
      case 'anunciar': case 'encomendar': { const r = w.mercado[m.t](p, resolver(conteudo.ITENS, m.item) ?? m.item, m.quantidade, m.preco); if (erro(r) && r.ok) feito(r.valor!.texto); break; }
      case 'fechar_oferta': { const r = w.mercado.fechar(p, m.id, m.quantidade); if (erro(r) && r.ok) feito(r.valor!); break; }
      case 'cancelar_oferta': { const r = w.mercado.cancelar(p, m.id); if (erro(r) && r.ok) feito(r.valor!); break; }
      case 'grimorio':
        if (m.op === 'apagar') { if (Object.hasOwn(p.d.grimorio, m.nome)) delete p.d.grimorio[m.nome]; p.sujo = true; }
        else {
          const pronto = m.plano && prepararPlano(m.plano, () => 99);
          erro(pronto?.erros.length ? { ok: false, erro: pronto.erros[0] } : w.salvarNoGrimorio(p, m.nome, pronto?.plano));
        }
        break;
    }
  }

  private mercado(c: Conexao, p: Jogador) {
    this.enviar(c, {
      t: 'mercado', precos: Object.fromEntries(Object.keys(conteudo.ITENS).map(k => [k, this.mundo.precoDeVenda(k)])),
      resumo: this.mundo.mercado.resumo(), perto: this.mundo.mapa.naVila(p.x, p.y),
      ofertas: this.banco.ofertas().map(o => ({ id: o.id, lado: o.lado, item: o.item, q: o.quantidade, preco: o.preco, de: o.dono_nome, minha: o.dono === p.d.id })),
      minhas: this.banco.ofertasDe(p.d.id).map(o => ({ id: o.id, lado: o.lado, item: o.item, q: o.quantidade, preco: o.preco, resta: o.vence - this.mundo.agora })),
    });
  }

  private eu(p: Jogador) {
    const d = p.d, e = d.plano;
    return JSON.stringify({
      t: 'eu', aparencia: d.aparencia, desgaste: d.desgaste ?? {}, conserto: this.mundo.custoConserto(p), veneno: !!p.veneno, venda: Object.fromEntries(Object.entries(d.mochila).map(([k, n]) => [k, this.mundo.orcar(k, n).ouro])), espacos: this.mundo.capacidade(p), alforje: this.mundo.precoAlforje(p), vida: Math.ceil(d.vida), vidaMax: this.mundo.vidaMaxima(p), ouro: d.ouro, xp: d.xp, mochila: d.mochila, cofre: d.cofre, equipado: d.equipado,
      ataque: Math.round(this.mundo.ataque(p)), defesa: Math.round(this.mundo.defesa(p)), instintos: d.instintos, grimorio: d.grimorio,
      agente: d.agentePermitido, agenteVivo: p.agenteEm > 0 && this.mundo.agora - p.agenteEm < 60_000, assumido: p.assumido, pensamento: e?.plano.intencao ?? '', caido: p.renasceEm > 0, fuga: p.fuga,
      chao: (d.chao ?? []).map(s => ({ i: 's' + s.id, item: s.item, n: s.n, x: s.x, y: s.y, resta: s.ate - this.mundo.agora })),
      progresso: p.progresso ? { dur: p.progresso.dur, resta: p.progresso.fim - this.mundo.agora, item: p.progresso.item } : null, alvo: p.foco?.id ?? null,
      contratos: d.contratos.map(k => ({ ...k, minutos: minutosPara(k, k.quantidade - (k.aceito ? this.mundo.contratos.feito(p, k) : 0)), feito: k.aceito ? this.mundo.contratos.feito(p, k) : 0, pronto: this.mundo.contratos.pronto(p, k) })), renova: Math.ceil(this.mundo.contratos.renovaEm / 60_000),
      quadros: Object.fromEntries(QUADROS.map(id => { const q = this.mundo.contratos.quadro(p, id), s = this.mundo.contratos.etapa(p, id); return [id, { minutos: s && minutosPara(s, s.quantidade - s.feito), confianca: q.confianca, missao: q.missao, etapa: q.etapa?.n ?? null, feito: this.mundo.contratos.etapa(p, id)?.feito ?? 0, pronta: this.mundo.contratos.missaoPronta(p, id), trava: this.mundo.contratos.trava(p, id) }]; })),
      plano: e ? { breve: !!e.breve, depois: d.interrompido ? d.interrompido.origem : null, nome: e.plano.nome, situacao: e.situacao, origem: e.origem, indice: e.indice, feito: e.feito, volta: e.volta, repetir: e.plano.repetir, passos: e.plano.passos.map(s => ({ texto: descreverPasso(s), q: ['coletar', 'cacar', 'fabricar'].includes(s.acao) ? s.quantidade : 0 })) } : null,
      dicas: oportunidades(this.mundo, p, true), primeiros: d.primeiros ?? null,
    });
  }

  /** Andamento do plano: na hora quando muda de passo, volta ou situação; no resto, a cada 2 s. */
  private andamento(c: Conexao, p: Jogador) {
    const e = p.d.plano, chave = e ? [e.inicio, e.indice, e.volta, e.situacao].join() : 'nada'; if (chave === c.andamento && (!e || this.quadros % 40)) return;
    c.andamento = chave; const g = progresso(this.mundo, p);
    this.enviar(c, { t: 'progresso', p: g && { ...g, falta_passo: g.passo ? dizerPrevisao(g.passo.previsao) : null, falta_volta: dizerPrevisao(g.previsao_volta), falta_plano: dizerPrevisao(g.previsao_plano) } });
  }

  /** Os eventos do vale para quem ainda não viu esta versão; no máximo uma vez por segundo. */
  private ocorrencias() {
    const e = this.mundo.eventos; if (!e || this.quadros < this.eventosEm) return;
    let lista = '';
    for (const c of this.conexoes) {
      if (c.eventos === e.versao || (!c.p && !c.assiste)) continue; c.eventos = e.versao; lista ||= JSON.stringify(e.vista());
      this.enviar(c, `{"t":"ocorrencias","agora":${this.mundo.agora},"lista":${lista},"seus":${JSON.stringify(c.p ? e.marcados(c.p.d.id) : [])}}`);
    }
    if (lista) this.eventosEm = this.quadros + 20;
  }

  private grupo(p: Jogador) {
    const w = this.mundo, g = w.grupos.de(p);
    return JSON.stringify({
      t: 'grupo', convites: w.grupos.convitesPara(p).map(c => c.nome), lider: g ? 'j' + g.lider : null,
      membros: g ? g.membros.map(m => { const j = w.jogadores.get(m.id); return { i: 'j' + m.id, nome: m.nome, ...(j ? { v: Math.ceil(j.d.vida), m: w.vidaMaxima(j), l: w.nivel(j, 'combate'), c: w.controle(j), x: j.x, y: j.y } : {}) }; }) : [],
    });
  }

  /** Câmera de quem ainda não entrou: acompanha alguém em ação e troca de tempos em tempos. */
  private moverCamera() {
    const w = this.mundo, k = this.camera, alvo = w.entidades.get(k.id);
    if (!alvo || w.agora > k.ate) {
      const ativos = [...w.jogadores.values()].filter(p => p.d.plano || p.conexoes);
      const novo = ativos[(Math.random() * ativos.length) | 0];
      k.id = novo?.id ?? ''; k.ate = w.agora + 20_000;
    }
    const e = w.entidades.get(k.id); if (e) { k.x = e.x; k.y = e.y; } else { k.x = 80; k.y = 80; }
  }

  /** Um quadro de rede por tick. */
  transmitir() {
    const w = this.mundo, efeitos = w.efeitos; w.efeitos = []; this.quadros++; this.moverCamera();
    for (const c of this.conexoes) {
      const p = c.p; if (!p && !c.assiste) continue;
      const x = p ? p.x : this.camera.x, y = p ? p.y : this.camera.y;
      const novos: string[] = [], perto = new Set<string>();
      for (const e of w.vizinhos(x, y)) {
        if (e.classe === 'c' && e.renasceEm) continue; // criaturas abatidas somem
        perto.add(e.id);
        if (c.visto.get(e.id) !== e.versao) { c.visto.set(e.id, e.versao); novos.push(w.publico(e)); }
      }
      const foram: string[] = [];
      for (const id of c.visto.keys()) if (!perto.has(id)) { foram.push(id); c.visto.delete(id); }
      const fx = efeitos.filter(f => Math.abs(f.x - x) <= 25 && Math.abs(f.y - y) <= 17).map(f => ({ x: f.x, y: f.y, ...f.f }));
      if (novos.length || foram.length || fx.length || !p) {
        this.enviar(c, `{"t":"q","e":[${novos.join(',')}],"s":${JSON.stringify(foram)},"f":${JSON.stringify(fx)}${p ? '' : `,"cam":[${x},${y}]`}}`);
      }
      if (p?.sujo) this.enviar(c, this.eu(p));
      if (p) this.andamento(c, p);
      if (p && this.quadros % 8 === 0) { const j = this.grupo(p); if (j !== c.grupo) { c.grupo = j; this.enviar(c, j); } }
    }
    this.ocorrencias();
    for (const p of w.jogadores.values()) p.sujo = false;
  }

  get online() { return this.conexoes.size; }
  fechar() { for (const c of this.conexoes) c.ws.close(1001, 'servidor reiniciando'); }
}
