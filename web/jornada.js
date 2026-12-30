// Jornada: o cartão do próximo objetivo e o guia do Eco. O servidor escolhe o objetivo e diz o que falta; aqui só se mostra e se pede.
import { el } from './dom.js';

/** O que cada lição ensina. `faz` muda com toque ou mouse. */
const LICOES = {
  andar: { nome: 'Andar', faz: t => (t ? 'Toque no chão para andar até lá.' : 'Use WASD, as setas ou clique no chão.'), porque: 'No mapa, escolha um lugar e o personagem acha o caminho.' },
  combate: { nome: 'Combater', faz: t => `${t ? 'Toque' : 'Clique'} num rato-do-campo. O personagem chega perto e continua batendo sozinho.`, porque: 'Cada abate dá experiência de combate, e às vezes ouro e itens. Alvo mais de três níveis acima do seu costuma ganhar a luta.' },
  cura: { nome: 'Curar-se', faz: t => (t ? 'Com a vida baixa, toque na comida, no canto de baixo.' : 'Com a vida baixa, aperte Q para comer.'), porque: 'Fora de luta a vida volta aos poucos, e mais rápido em lugar seguro. Numa rotina, o Eco come sozinho: ajuste em Instintos.' },
  coletar: { nome: 'Coletar', faz: t => `${t ? 'Toque' : 'Clique'} num pinheiro. Pedra, erva e peixe funcionam do mesmo jeito.`, porque: 'Cada recurso tem uma perícia. Subir o nível dela abre recursos melhores.' },
  fabricar: { nome: 'Fabricar', faz: () => 'Em Ofício, escolha uma receita. O personagem vai à oficina e busca o material no cofre.', porque: 'Comida feita na fogueira cura mais do que o material cru vale. Armas e ferramentas também saem do Ofício.' },
  contrato: { nome: 'Aceitar um contrato', faz: () => 'Em Missões, abra um quadro e aceite um pedido. Depois de cumprir, entregue no mesmo quadro.', porque: 'Contrato paga ouro, experiência e confiança do lugar. Na caça, só contam os abates feitos depois de aceitar.' },
  rotina: { nome: 'Começar uma rotina', faz: () => 'Em Eco, monte um plano, confira a previsão e comece.', porque: 'Seu Eco repete a tarefa sozinho, mesmo com o jogo fechado, pelas mesmas regras de quem joga à mão. Andar ou clicar no mapa pausa.' },
  equipar: { nome: 'Vestir uma peça', faz: () => 'Em Mochila, escolha a peça, compare com a que você veste e toque em Equipar.', porque: 'Arma e armadura mudam a luta; ferramenta acelera a coleta. Toda peça gasta com o uso e se conserta na forja.' },
  agente: { nome: 'Agente de IA (opcional)', faz: () => 'Em Eco, na aba Agente de IA, há o passo a passo para conectar um assistente.', porque: 'Nada no jogo exige um agente. Ele usa os mesmos planos, com as mesmas regras, e você assume quando quiser.' },
};

export function criarJornada(J, { num, nome, medida, soltar, plano, conferir, comer, abrirGuia, abrirAba }) {
  const s = document.querySelector('#objetivo');
  let visto = '', lista = null, pedidoEm = -1e9, aberta = '';
  const guardado = () => localStorage.getItem('vale.objetivo');
  const toque = () => J.semMouse.matches;
  const nomeDe = o => (o.tipo === 'licao' ? LICOES[o.aprender].nome : o.titulo);
  const NOME_REQ = r => ({ ouro: 'Ouro', confianca: 'Confiança' }[r] ?? J.mundo.pericias[r] ?? r);
  const requisitos = l => l?.length > 0 && el('ul', { class: 'precisa' }, l.map(r => el('li', { class: r.atende ? '' : 'falta' }, `${NOME_REQ(r.requisito)} ${num(r.atual)}/${num(r.exige)}`, el('strong', {}, r.atende ? 'ok' : `faltam ${num(r.exige - r.atual)}`))));
  const wiki = o => o.wiki && el('a', { class: 'wiki', href: `/wiki#/${o.wiki}`, target: '_blank', rel: 'noopener', title: 'Abre a wiki em outra aba' }, 'Wiki');

  /** Diz se o plano rodando agora é o deste objetivo ou outro (agente, rotina, outro pedido). */
  function cuidandoDe(o) {
    const p = J.eu?.plano;
    if (p?.situacao !== 'rodando') return '';
    const pl = o.destravar?.plano ?? o.plano;
    if (!pl) return 'seguindo';
    const textos = (o.destravar?.plano ? o.destravar.textos : o.textos) ?? [];
    const passos = p.passos ?? [];
    if (textos.length && passos.length === textos.length && passos.every((s, i) => s.texto === textos[i])) return 'cuidando';
    if (!textos.length && pl.nome && p.nome && pl.nome === p.nome) return 'cuidando';
    return 'seguindo';
  }

  /** Os botões de um objetivo, do que resolve agora ao que explica. Com um plano rodando, a frase (e Comer agora, se preciso). */
  function acoes(o, noGuia = false, cuidado = '') {
    const b = (r, f, c = '', dica = '') => el('button', { type: 'button', class: 'fino ' + c, title: dica, onclick: ev => { soltar(ev); f(); } }, r), l = [];
    const ferido = J.eu.vida < J.eu.vidaMax, temComida = Object.keys(J.eu.mochila).some(k => J.mundo.itens[k].cura);
    const comerAgora = o.id === 'licao:cura' && ferido && temComida;
    if (!noGuia && cuidado) {
      return el('div', { class: 'acoes' }, comerAgora && b('Comer agora', comer, 'forte'), el('p', { class: 'fraco eco-cuidando' }, cuidado === 'cuidando' ? 'Seu Eco está cuidando disso.' : 'Seu Eco está seguindo um plano.'));
    }
    const breve = o.aprender !== 'rotina' || o.tipo !== 'licao';
    if (comerAgora) l.push(b('Comer agora', comer, 'forte'));
    if (o.contrato && o.estado !== 'concluida') l.push(b('Aceitar', () => J.enviar({ t: 'contrato', op: 'aceitar', id: o.contrato }), 'forte'));
    if (o.id === 'licao:agente') l.push(b('Ver como conectar', () => abrirAba('agente')));
    const pl = o.destravar?.plano ?? o.plano, encontro = o.tipo === 'missao' && (o.estado === 'disponivel' || o.estado === 'pronto');
    if (encontro && o.onde) l.push(b(`Ir até ${o.onde.nome}`, () => { const q = J.mundo.estruturas.find(e => e.tipo === 'encarregado' && e.quadro === o.quadro); if (q) J.falarCom(q); }, 'forte'));
    else {
      if (pl) l.push(b(o.destravar ? 'Plano para destravar' : 'Fazer plano', () => conferir(pl, { breve }), l.length ? '' : 'forte', 'Mostra os passos e a previsão antes de começar'));
      if (o.onde) l.push(b('Ir', () => { if (plano([{ acao: 'ir', x: o.onde.x, y: o.onde.y }])) J.irPara(o.onde.x, o.onde.y); }, '', `Vai até ${o.onde.nome} e deixa o resto com você`));
    }
    if (!noGuia && o.aprender) l.push(b('Aprender', () => { aberta = o.aprender; abrirGuia(); }));
    if (!noGuia && o.tipo === 'licao' && J.jornada.primeiros) l.push(el('button', { type: 'button', class: 'fino', title: 'As lições continuam em Eco, na aba Guia', ariaLabel: 'Pular os primeiros passos', onclick: ev => { soltar(ev); J.enviar({ t: 'dispensar_passos' }); } }, 'Pular'));
    return el('div', { class: 'acoes' }, l, noGuia && wiki(o));
  }
  function corpoDe(o, cuidado = '') {
    const licao = o.tipo === 'licao';
    return [licao && el('p', {}, LICOES[o.aprender].faz(toque())), o.texto && el('p', { class: licao ? 'fraco' : '' }, o.texto),
      o.total > 1 && el('div', { class: 'linha' }, medida(o.feito, o.total), el('span', { class: 'fraco' }, `${num(o.feito)}/${num(o.total)}`)),
      requisitos(o.requisitos), o.destravar && el('p', { class: 'destaque' }, o.destravar.texto), acoes(o, false, cuidado)];
  }

  /** Desenha o cartão. Em luta com chefe ele se recolhe sozinho para não cobrir a cena. */
  function pintar(emChefe = false) {
    const j = J.jornada, o = j?.objetivo; s.hidden = !o; if (!o) { visto = ''; return; }
    const g = guardado(), aberto = !emChefe && (g ? g === 'aberto' : j.primeiros && !J.telaPequena.matches);
    const cuidado = cuidandoDe(o);
    const ferido = o.id === 'licao:cura' && [J.eu.vida < J.eu.vidaMax, Object.keys(J.eu.mochila).length];
    const k = JSON.stringify([j, aberto, emChefe, ferido, toque(), cuidado]); if (k === visto) return; visto = k;
    const foco = s.contains(document.activeElement) ? document.activeElement.textContent : null;
    s.classList.toggle('recolhido', !aberto); s.classList.toggle('pronto', o.estado === 'pronto');
    const alternar = el('button', { type: 'button', class: 'c-titulo', id: 'ob-abrir', ariaExpanded: String(aberto), ariaControls: 'ob-corpo', onclick: ev => { soltar(ev); localStorage.setItem('vale.objetivo', aberto ? 'recolhido' : 'aberto'); pintar(); } },
      el('span', { class: 'ob-sobre' }, j.primeiros && o.tipo === 'licao' ? `Primeiros passos · ${j.feitas.length} de ${j.total}` : o.estado === 'pronto' ? 'Pronto para entregar' : 'Próximo objetivo'), el('strong', {}, nomeDe(o)));
    // Recolhido nos primeiros passos: a frase da lição continua à vista, em uma ou duas linhas.
    const faz = !aberto && j.primeiros && o.tipo === 'licao' && LICOES[o.aprender] ? el('p', { class: 'ob-faz' }, LICOES[o.aprender].faz(toque())) : null;
    s.replaceChildren(el('div', { class: 'linha' }, alternar, el('i', { class: 'dobra', ariaHidden: 'true' })), ...(faz ? [faz] : []),
      ...(aberto ? [el('div', { id: 'ob-corpo' }, corpoDe(o, cuidado))] : []),
      ...(o.onde ? [el('span', { class: 'rumo' }, el('i', { ariaHidden: 'true' }), el('span'))] : []));
    if (foco) [...s.querySelectorAll('button')].find(b => b.textContent === foco)?.focus({ preventScroll: true });
  }
  /** O laço do jogo chama a cada 200 ms: só a seta e a distância mudam. */
  function rumar(eu) {
    const o = J.jornada?.objetivo?.onde, r = s.querySelector('.rumo'); if (!o || !r || !eu) return;
    const casas = Math.max(Math.abs(o.x - eu.x), Math.abs(o.y - eu.y)), t = casas <= 2 ? `${o.nome}: bem aqui` : `${o.nome}: ${casas} casas`;
    r.firstChild.style.rotate = Math.round(Math.atan2(o.y - eu.y, o.x - eu.x) * 180 / Math.PI) + 'deg'; if (r.lastChild.textContent !== t) r.lastChild.textContent = t;
  }
  function pedirLicoes() { if (performance.now() - pedidoEm < 1500) return; pedidoEm = performance.now(); J.enviar({ t: 'jornada', op: 'licoes' }); }
  /** Aba Guia: todas as lições, feitas ou não, com o plano de cada uma. */
  function guia() {
    if (!lista) { pedirLicoes(); return [el('p', { class: 'fraco' }, 'Abrindo o guia…')]; }
    const j = J.jornada, faltam = j ? j.total - j.feitas.length : 0;
    return [el('p', { class: 'fraco' }, 'O básico do vale, na ordem que quiser. Tudo aqui funciona sem agente de IA.'),
      j && !j.primeiros && faltam > 0 && el('div', { class: 'linha' }, el('span', {}, `${faltam} ${faltam === 1 ? 'lição em aberto' : 'lições em aberto'}`), el('button', { class: 'fino', onclick: () => J.enviar({ t: 'jornada', op: 'retomar' }) }, 'Mostrar no cartão')),
      lista.map(o => { const t = LICOES[o.aprender], feita = o.estado === 'concluida', d = el('details', { class: 'cartao licao' + (feita ? ' feita' : ''), open: aberta === o.aprender, ontoggle: () => { if (d.open) aberta = o.aprender; else if (aberta === o.aprender) aberta = ''; } },
        el('summary', {}, el('strong', {}, t.nome), el('span', { class: 'fraco' }, feita ? 'Feita' : o.estado === 'opcional' ? '' : 'Em aberto')),
        el('p', {}, t.faz(toque())), el('p', { class: 'fraco' }, t.porque), !feita && o.texto && el('p', {}, o.texto), !feita && requisitos(o.requisitos), !feita && o.destravar && el('p', { class: 'destaque' }, o.destravar.texto),
        o.textos?.length > 0 && el('p', { class: 'fraco' }, `Plano de exemplo: ${o.textos.join(', ')}.`), acoes(o, true)); return d; })];
  }
  return {
    pintar, rumar, guia, dadosDoGuia: () => [lista, J.jornada?.primeiros, J.jornada?.feitas],
    chegou(m) { const antes = JSON.stringify(J.jornada?.feitas); J.jornada = m.j; if (lista && antes !== JSON.stringify(m.j.feitas)) { pedidoEm = -1e9; pedirLicoes(); } },
    licoes(m) { lista = m.lista; }, aoAbrirGuia: pedirLicoes, esquecer() { lista = null; J.jornada = null; aberta = ''; },
    segueMissao: () => { const o = J.jornada?.objetivo; return !s.hidden && o?.tipo === 'missao' && (o.estado === 'aceito' || o.estado === 'pronto'); },
  };
}
