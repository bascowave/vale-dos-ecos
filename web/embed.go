// Pacote web embute os arquivos estáticos do jogo no binário (//go:embed).
// O servidor HTTP em internal/transporte resolve cada rota contra este FS,
// replicando a lista fechada de arquivos públicos de internal/transporte/servidor.go.
package web

import "embed"

// FS contém index.html, wiki.html, autorizar.html, excluir.html, recuperar.html, privacy.html, terms.html, o CSS/JS do jogo, arte e fontes woff2.
//
//go:embed index.html wiki.html autorizar.html excluir.html recuperar.html moderacao.html privacy.html terms.html estilo.css wiki.css legal.css entrada.js jogo.js audio.js musica.js pintura.js animacao.js aparencia.js personagem.js corpo.js gpu_paleta.js medidor.js criador.js paineis.js conquistas.js eventos.js agenda.js jornada.js evolucao.js planos.js comparar.js covil.js cena.js introducao.js vitrine.js cenario.js atmosfera.js iluminacao.js itens.js construcoes.js porteira.js reflexo.js mapa_arte.js blocos_mapa.js dom.js protocolo.js rede.js wiki.js autorizar.js excluir.js recuperar.js moderacao.js moderacao.css sessao.js seguranca.js social.js icone.svg app.webmanifest arte fontes
var FS embed.FS
