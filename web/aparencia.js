// Opções de personalização: nomes e cores. A ordem dos campos e a quantidade de opções são as mesmas de internal/jogo/aparencia.go.
export const OPCOES = {
  corpo: ['Homem', 'Mulher'],
  pele: [['Porcelana', '#f9dcc4'], ['Clara', '#f6cfa6'], ['Rosada', '#f0be94'], ['Dourada', '#d79a6a'], ['Morena', '#c07f50'], ['Castanha', '#a9683f'], ['Escura', '#7f4a2f'], ['Retinta', '#5a3322']],
  cabelo: ['Careca', 'Curto', 'Raspado', 'Espetado', 'Franja de lado', 'Chanel', 'Longo', 'Rabo de cavalo', 'Coque', 'Black power', 'Tranças', 'Moicano', 'Cacheado'],
  corCabelo: [['Preto', '#2b2233'], ['Castanho-escuro', '#43291f'], ['Castanho', '#6b3f28'], ['Ruivo', '#a3422f'], ['Acobreado', '#d98f2f'], ['Loiro', '#ecc865'], ['Platinado', '#e8dcc2'], ['Grisalho', '#9a93a3'], ['Azul', '#4a78c8'], ['Verde', '#4f9a6a'], ['Rosa', '#d77aa0'], ['Roxo', '#7a5aa8']],
  olhos: [['Castanhos', '#7a4a2c'], ['Verdes', '#4f9a4a'], ['Azuis', '#4a90d0'], ['Âmbar', '#d9962f'], ['Cinza', '#8d93a0'], ['Violeta', '#9a62c8']],
  barba: ['Sem barba', 'Por fazer', 'Bigode', 'Cavanhaque', 'Cheia'],
  traje: ['Túnica', 'Colete', 'Vestido'],
  corRoupa: [['Vermelho', '#c8503f'], ['Petróleo', '#3f8f8a'], ['Mostarda', '#e0a43a'], ['Roxo', '#7a5aa8'], ['Verde', '#5a8f45'], ['Rosa', '#d77aa0'], ['Azul', '#4a6fb0'], ['Linho', '#e6dcc8'], ['Cinza', '#6d667a'], ['Preto', '#453a50']],
  corCalca: [['Anil', '#4a4a78'], ['Marrom', '#5d4037'], ['Petróleo', '#3b5363'], ['Couro', '#8a6a48'], ['Musgo', '#55604a'], ['Preto', '#3a3145']],
};
export const CAMPOS = Object.keys(OPCOES);
export const sortear = () => {
  const a = CAMPOS.map(c => Math.floor(Math.random() * OPCOES[c].length));
  if (a[0] === 1) a[5] = 0; else if (a[6] === 2) a[6] = 0; // só o sorteio evita isso; à mão, tudo combina com tudo
  return a;
};
