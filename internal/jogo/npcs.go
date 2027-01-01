// Quem atende em cada serviço da vila. Cada pessoa cuida de uma coisa só; quem cuida dos quadros dos vilarejos está em vilarejos.go.
// O serviço continua sendo a estrutura ao lado: planos e agentes vão até ela, e a pessoa é a porta de entrada de quem joga na tela.
package jogo

// AlcanceConversa é a quantas casas alguém ouve o outro: é a distância para aceitar uma missão.
const AlcanceConversa = 3

// Npc é uma pessoa que atende em um serviço da vila.
type Npc struct {
	ID        string    `json:"id"`
	Nome      string    `json:"nome"`
	Papel     string    `json:"papel"`
	Servico   string    `json:"servico"`
	X         int       `json:"x"`
	Y         int       `json:"y"`
	Aparencia Aparencia `json:"aparencia"`
	Saudacao  string    `json:"saudacao"`
}

// NPCS lista quem atende cada serviço da praça da vila.
var NPCS = []Npc{
	{ID: "evaristo", Nome: "Evaristo", Papel: "Guarda do cofre", Servico: "cofre", X: 77, Y: 76, Aparencia: Aparencia{0, 1, 1, 7, 0, 4, 1, 6, 5, 0}, Saudacao: "O que entra aqui, sai igual. Nem mais novo, nem mais velho."},
	{ID: "rufina", Nome: "Rufina", Papel: "Ferreira", Servico: "forja", X: 74, Y: 79, Aparencia: Aparencia{1, 3, 7, 3, 1, 0, 0, 9, 1, 0}, Saudacao: "Este forno só fica aceso comigo do lado. Fale o que precisa."},
	{ID: "cosme", Nome: "Cosme", Papel: "Artesão", Servico: "bancada", X: 76, Y: 84, Aparencia: Aparencia{0, 4, 12, 1, 0, 1, 1, 2, 3, 0}, Saudacao: "Couro, cabo e costura. O que é de bater no ferro é com a Rufina."},
	{ID: "zulmira", Nome: "Zulmira", Papel: "Cozinheira", Servico: "fogueira", X: 81, Y: 79, Aparencia: Aparencia{1, 5, 10, 0, 0, 0, 2, 4, 1, 0}, Saudacao: "Peixe ou poção? A panela é outra, o fogo é o mesmo."},
	{ID: "leocadio", Nome: "Leocádio", Papel: "Leiloeiro", Servico: "mercado", X: 86, Y: 79, Aparencia: Aparencia{0, 2, 4, 2, 2, 2, 1, 3, 5, 0}, Saudacao: "Eu não compro nem vendo. Só apresento quem tem a quem procura."},
	{ID: "benedito", Nome: "Benedito", Papel: "Cuida do quadro", Servico: "quadro", X: 81, Y: 75, Aparencia: Aparencia{0, 6, 1, 0, 0, 3, 0, 1, 1, 0}, Saudacao: "O quadro é da praça toda. O sino é ideia minha."},
}
