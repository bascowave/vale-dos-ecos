// Pacote web embute os arquivos estáticos do jogo no binário (//go:embed).
// O servidor HTTP em internal/transporte resolve cada rota contra este FS,
// replicando a lista fechada de arquivos públicos de internal/transporte/servidor.go.
package web

import "embed"

// FS contém index.html, wiki.html, o CSS/JS do jogo e as fontes woff2.
//
//go:embed index.html wiki.html estilo.css wiki.css jogo.js pintura.js aparencia.js personagem.js criador.js paineis.js wiki.js icone.svg fontes
var FS embed.FS
