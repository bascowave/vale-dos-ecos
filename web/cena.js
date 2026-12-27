// Cenas: a câmera sai do personagem, mostra a chefe e volta. É só imagem: o mundo não para e nada aqui muda a luta.
// Toca enquanto a sala espera o começo, quando a chefe ainda não ataca; se alguém começar a luta, a cena acaba na hora.
import { animacao } from './animacao.js';

// poses: [a partir de quantos ms do clímax, quadros da folha que se alternam]. O clímax é quando o nome aparece e a tela treme.
const ROTEIROS = {
  escora_viva: { nome: 'Escora Viva', frase: 'Ainda segura o teto', poses: [[-280, [17]], [0, [18, 19]]] }, // agacha, ergue a viga e o peito acende
  contadora_cinzas: { nome: 'Contadora de Cinzas', frase: 'Ainda confere a conta', poses: [[-900, [17, 18]], [0, [21]]] }, // fecha a porta / trava o selo e ergue a chave em brasa
  lanterneira_gelo: { nome: 'Lanterneira de Gelo', frase: 'Ainda guarda a luz', poses: [[-900, [17, 18]], [0, [21]]] }, // o lampião apagado se acende quando ela crava a vara
};
// ms: ir até a chefe, o clímax, começar a voltar e acabar. Quem já viu recebe a curta.
const INTEIRA = { ir: 1000, climax: 1400, voltar: 3900, fim: 4600 }, CURTA = { ir: 450, climax: 500, voltar: 1700, fim: 2150 };
const ESPERA = 2500, TREMOR = 450; // ESPERA: até quando a folha da chefe pode demorar a chegar antes de se desistir da cena
const suave = f => { const q = Math.min(1, Math.max(0, f)); return q * q * (3 - 2 * q); };

export function criarCena(J, { calmo, aoMudar, aoClimax }) {
  const caixa = document.querySelector('#cena'), titulo = caixa.querySelector('strong'), frase = caixa.querySelector('span');
  let pedida = null, atual = null, climaxTocado = false;

  /** Pede a cena de entrada de uma chefe. Ela começa quando a chefe e a folha dela tiverem chegado. */
  function tocar(tipo) { if (Object.hasOwn(ROTEIROS, tipo) && !document.hidden) pedida = { tipo, ate: performance.now() + ESPERA }; }
  function parar() {
    pedida = null; climaxTocado = false; if (!atual) return;
    atual = null; document.body.classList.remove('em-cena'); caixa.classList.remove('climax');
    aoMudar?.(false);
  }
  function comecar(t) {
    const { tipo, ate } = pedida; if (t > ate) { pedida = null; return; }
    const chefe = [...J.ent.values()].find(e => e.t === tipo); if (!chefe || !animacao(tipo)) return;
    const r = ROTEIROS[tipo], chave = `vale.cena.${tipo}`, vista = localStorage.getItem(chave) === '1';
    pedida = null; climaxTocado = false; atual = { r, chefe, t0: t, tempo: vista ? CURTA : INTEIRA }; localStorage.setItem(chave, '1');
    titulo.textContent = r.nome; frase.textContent = r.frase; document.body.classList.add('em-cena');
    document.querySelector('#dito').textContent = `${r.nome}. ${r.frase}.`;
    aoMudar?.(true);
  }

  /** Um passo por quadro. `eu` é o centro da câmera sobre o personagem; devolve o centro da cena, ou null se não há cena. */
  function camera(t, eu) {
    if (pedida && eu) comecar(t);
    if (!atual) return null;
    const { chefe, t0, tempo } = atual, p = t - t0;
    if (p >= tempo.fim || !eu || !J.ent.has(chefe.i)) { parar(); return null; }
    const emClimax = p >= tempo.climax && p < tempo.voltar;
    caixa.classList.toggle('climax', emClimax);
    if (emClimax && !climaxTocado) { climaxTocado = true; aoClimax?.(chefe.t); }
    const alvo = { x: chefe.px * 16 + 8, y: chefe.py * 16 - 20 }; // o meio do corpo, e não os pés
    if (calmo) return p < tempo.voltar ? alvo : eu;
    const f = p < tempo.voltar ? suave(p / tempo.ir) : 1 - suave((p - tempo.voltar) / (tempo.fim - tempo.voltar));
    const q = p - tempo.climax, forca = q >= 0 && q < TREMOR ? 3 * (1 - q / TREMOR) : 0;
    return { x: eu.x + (alvo.x - eu.x) * f + Math.sin(q / 17) * forca, y: eu.y + (alvo.y - eu.y) * f + Math.cos(q / 13) * forca };
  }
  /** O quadro que a chefe mostra na cena, ou null para o de sempre. */
  function pose(e, t) {
    if (!atual || e.i !== atual.chefe.i) return null;
    const { r, t0, tempo } = atual, p = t - t0; if (p >= tempo.voltar) return null;
    let quadros = null; for (const [desde, q] of r.poses) if (p - tempo.climax >= desde) quadros = q;
    return quadros && quadros[calmo ? 0 : Math.floor(t / 240) % quadros.length];
  }

  caixa.addEventListener('click', parar);
  // Na captura, antes das teclas do jogo: Esc, Enter e Espaço só pulam a cena; qualquer outra pula e ainda faz o que faria.
  addEventListener('keydown', e => {
    if (!atual || e.repeat || ['Shift', 'Control', 'Alt', 'Meta'].includes(e.key)) return;
    if (['Escape', 'Enter', ' '].includes(e.key)) { e.preventDefault(); e.stopImmediatePropagation(); }
    parar();
  }, true);
  document.addEventListener('visibilitychange', () => { if (document.hidden) parar(); });

  return { tocar, parar, camera, pose, ativa: () => !!atual };
}
