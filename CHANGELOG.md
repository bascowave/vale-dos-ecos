# Changelog — Vale dos Ecos

Todas as mudanças relevantes do **Vale dos Ecos** desde o primeiro commit (`6126cb3`, 24/12/2026) até o estado atual da branch `main` (`2e647b2`, 01/01/2027).

O formato segue a convenção [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/), organizado por data e marcos de entrega (mais recente no topo).

---

## [Não publicado / Estado atual da `main`] — 2027-01-01

**Head da `main`:** `2e647b2` · **Protocolo:** `vep-v2.2` · **Mapa:** `192×192` · **Nível máximo:** `50` · **127 PRs mergeados**

### Adicionado
- **Histórico versionado de migrações (`schema_migrations`):**
  - Novo arquivo `internal/jogo/migracoes.go` registrando as 9 migrações estruturais do banco (`1..8` legadas idempotentes + `9` `indices_limpeza_periodica` com `sempre: false`, atômica em transação) em SQLite e PostgreSQL 17.
  - Índices de limpeza periódica criados na migração 9: `idx_negocios_em`, `idx_oauth_tokens_expira` e `idx_contas_apagar_em` (parcial `WHERE apagar_em IS NOT NULL`), além de `idx_ofertas_vence` adicionado ao `indicesOfertas` do SQLite (e índices de `ofertas` no PG movidos para a migração 2).
  - Método `Banco.MigracoesAplicadas()` via `comLeitura` para inspeção do histórico ordenado, com execução unificada entre `preparar` (SQLite) e `prepararPostgres` (PostgreSQL 17).
- **Fatia 4 — Tingimento duplo, memória de cor, apelidos e link do visual (#140):**
  - 10º campo de aparência (`corDetalhe`) empacotado nos mesmos **5 bytes** do protocolo (`vep-v2.2`, zero bytes extras na rede).
  - Botão **Manter cores** no criador/perfil para sortear apenas formas preservando a paleta.
  - Apelidos para peças/paletas e **link compartilhável `#visual=...`** para importar/enviar um visual direto pela URL.
  - Tingimento de rastro de movimento/efeito com a cor do detalhe.
- **Fatia 3 — Animações oversize, armas grandes e subcamadas (#139):**
  - Reaproveitamento de quadros em `web/personagem.js` / `web/corpo.js`, poses de combate parado e comemoração.
  - Armas grandes procedurais e ordenação de subcamadas com Z único.
  - Recorte automático de folhas de personagem (`arte/pessoa/recorte_auto.py` + `test_recorte_auto.py`).
- **Fatia 2 — Mapa em blocos sob demanda e lazy loading real (#138):**
  - Novo endpoint binário imutável `/mapa-blocos.<ver>.bin` (`web/blocos_mapa.js`) com carregamento por bloco (`X/Y/Z`), pool gzip, rate limit e suporte no `_worker.js` do Cloudflare Pages.
  - Carregamento preguiçoso real para folhas de criaturas, cenário, masmorras e vitrine.
  - Minimapa atualizado em tempo ocioso (`idle`) sem piscar.
- **Fatia 1 — Recoloração na GPU (WebGL), montagem em segundo plano e medidor (#137):**
  - `web/gpu_paleta.js`: pintura acelerada por GPU via WebGL com LUT `32×32` de paridade exata de cores e tratamento de perda de contexto (`context loss`).
  - `ImageBitmap` na introdução e montagem assíncrona de sprites fora da thread crítica.
  - `web/medidor.js`: medidor de desempenho in-game ativado via `?debug=true` (desktop e mobile).

### Corrigido
- **Ticks lentos e loop de expulsão dos moradores (GH#161):**
  - `Mundo.podeSair` agora isenta moradores (`m.Moradores[p.D.ID]`), eliminando o ciclo infinito de expulsão + 10 gravações síncronas no PostgreSQL a cada 2 s (~18.000 gravações/h inúteis) e os micro-engasgos no tick/healthcheck (`/api/estado`).
  - `NewMoradores` agora limita `quantos` ao intervalo `[0, len(nomesMoradores)]` e marca os excedentes como aposentados (`nomesMoradores[:quantos]`), fazendo `MORADORES=0` e reduções funcionarem mesmo em bancos já populados.
  - `Moradores.fabricar` reaproveita `vendasAbertas` e `Moradores.vender` faz uma única leitura de `OfertasDe` com falha fechada (abortando se o banco falhar) e filtra itens elegíveis em memória antes de consultar `oferecido(item)`.
- **Vazamento de memória em `Feitos.vivos` e gravação dupla ao sair:**
  - `Feitos.Saiu(p)` libera referências de jogadores que saem do mundo em `Retirar` e `podeSair` (aguardando `Feitos.Fechar()` se houver conquista pendente em `aGravar`).
  - `podeSair` grava no banco apenas se `p.DBSujo` for `true` (`Desconectar` e `EncerrarPlano` garantem `MarcarDBSujo(p)`), eliminando a segunda gravação síncrona redundante 50 ms após desconectar.

### Infraestrutura
- **Logs persistentes em `journald` (#158, refs #155):**
  - Persistência de logs em `journald` em `deploy/docker-compose.vps.yml`.

---

## 2026-12-31 — Expansão 3/3 (Fenda do Sino & Tier 5 Ecolita), E-mail Brevo, Hardening Ondas 2–3 e Continuidade do Eco

### Adicionado
- **Expansão (3/3): Fenda do Sino, Tier 5 (Ecolita), Fundição Velha e chefe Eco do Sino (#132):**
  - Nova região **Fenda do Sino** (Nv. 40–50) com basalto vitrificado, veios roxo-âmbar, recursos Tier 5 (*pau-sino*, *ecolita bruta*, *peixe-eco*, *flor-de-eco*).
  - Novo vilarejo **Fundição Velha** (8º vilarejo, 9º quadro de contratos com a Vila do Eco, NPC **Belchior**, totalizando **41 capítulos de história** e **26 desafios**).
  - Novas criaturas: **Cão-de-cinza** (Nv. 43), **Colosso do Sino** (Nv. 46) e chefe de mundo **Eco do Sino** (Nv. 48, 28.000 PV, grupo 4–5).
  - Novos equipamentos, consumíveis e receitas Tier 5 (*barra_eco*, *espada_eco*, *cota_eco*, ferramentas *eco*, *peixe_eco_assado*, *elixir_eco*), fechando o catálogo em **88 itens** (**22 recursos**, **17 materiais**, **10 comidas e poções**, **36 equipamentos**, **3 troféus**), **46 receitas** e **188 conquistas** (`170` base + `6` eventos + `12` masmorras).
- **E-mail transacional com Brevo HTTP v3, fallback automático e confirmação no cadastro (#141, refs #43):**
  - Suporte nativo à API HTTP v3 da **Brevo** (`EMAIL_BREVO_API_KEY` / `BREVO_API_KEY`) com encadeamento/fallback automático para **Resend** e **SMTP TLS/STARTTLS** (`EMAIL_PROVEDOR`).
  - Confirmação de e-mail no cadastro e recuperação de senha protegidas contra redirects abertos e exigindo HTTPS.

### Melhorado
- **Continuidade após reinício e guarda defensiva (#148, #149, #150, #151, #152, #156):**
  - Reinício do servidor não encerra mais o plano de um agente ativo (#148).
  - Plano de masmorra interrompido por reinício tenta de novo automaticamente (#149).
  - `parar` no MCP durante luta mantém cura, defesa e recuo (#150).
  - Fim do plano em campo aberto mantém guarda defensiva mesmo com o jogador assumindo o comando (#152).
  - Guarda avisa na tela quando um clique é recusado (ex.: mochila cheia ou casa atual) e não se desliga sozinha; cura veneno na vila (#156).
  - Rota de `objetivos` não repete entrega que uma entrega anterior já resolve (#151).
- **Versionamento consistente no Cloudflare Pages (#143):**
  - `deploy/cloudflare-pages/montar.mjs` aplica o mesmo hash `?v=` em todos os módulos JS e CSS publicados, evitando mistura de versões em cache.

### Segurança
- **Hardening Onda 2 (#134):** blindagem de simulação (C1/M5), prevenção de duplicação (anti-dupe), isolamento do tick sob `m.mu`, persistência e WebSocket.
- **Hardening Onda 3 (#142, refs #36):** endurecimento de economia, eventos, fôlego (teto exato de 5% no arredondamento estocástico em grupo), validação de entradas e cotas do Eco; devoluções do mercado enviadas ao cofre; pathfinding sem teto artificial de busca; anúncios abertos não ocupam espaço do cofre para encomendar.

---

## 2026-12-30 — Portal de Entrada, Eco Guiado, Blindagem WS/Mercado, Hardening Onda 1 e Backup R2

### Adicionado
- **Nova página de entrada pública (#133, refs #125):**
  - Hero ilustrado, ranking geral público sem precisar logar, passeio ao vivo **"Ver o vale"** (`#vitrine`) com paradas nos chefes e cenas reais em *"Três jeitos de jogar"*.
  - Compatibilidade garantida para quem tinha JavaScript antigo em cache (#136).
- **Eco Guiado — jornada completa sem IA externa (#129):**
  - `web/jornada.js` + `internal/jogo/jornada.go`: primeiros passos e cartão de próximo objetivo.
  - `web/evolucao.js` + `internal/jogo/sessao.go`: painel de rendimento da sessão.
  - `web/planos.js` + `internal/jogo/previa.go`: modelos, rascunho editável e prévia completa de planos.
  - `web/comparar.js`: comparação lado a lado entre peça vestida e candidata.

### Corrigido
- **Cinco avisos incorretos corrigidos (#131):** revanche, mochila cheia, evento abandonado, vitórias cheias e prêmio repetido.

### Segurança
- **Blindagem WebSocket / VEP-v2 e Mercado (#110):** atomicidade em transações de mercado, timeouts HTTP endurecidos e atualização de dependências Go.
- **Hardening Onda 1 (#116):** autenticação, MFA, OAuth/MCP, cabeçalhos de borda, shutdown gracioso e concorrência no PostgreSQL 17.

### Infraestrutura
- **Backup off-site criptografado no Cloudflare R2 (#108):** suporte opcional a R2 + `age` em `deploy/backup-pg.sh` e guia completo [docs/BACKUP-CLOUDFLARE-R2.md](docs/BACKUP-CLOUDFLARE-R2.md).

---

## 2026-12-29 — Expansão 2/3 (Mapa 192×192 & Nível 50), Auth Sprint 4 (Apple/Auditoria), Páginas Legais e Balanceamento 24/7

### Adicionado
- **Expansão (2/3): Mapa 192×192, nível 50, patente soma 300 e alforjes 5–6 (#103, refs #9):**
  - Terreno expandido a Leste e Sul para `192×192` casas (preparando a chegada da Fenda do Sino).
  - Teto de nível elevado para **50**, nova patente **Voz do Vale** (soma 300) e alforjes 5 (`10.000` ouro) e 6 (`25.000` ouro).
- **Auth Sprint 4 — dispositivos, auditoria e Sign in with Apple (#104, refs #18):**
  - Painel de dispositivos conectados com revogação individual.
  - Trilha de eventos de segurança (`eventos_seguranca`).
  - Integração opcional de **Sign in with Apple** (`APPLE_CLIENT_ID`, `APPLE_TEAM_ID`, `APPLE_KEY_ID`, `APPLE_PRIVATE_KEY`).
- **Páginas públicas legais (#107, refs #29):** `/privacy` (`web/privacy.html`) e `/terms` (`web/terms.html`) em conformidade com Google OAuth.
- **Auth Sprint 3 — Google OIDC, primeiro acesso e recuperação (#96):**
  - Login com Google OAuth 2.0 / OIDC, fluxo de primeiro acesso, exclusão de conta sem senha (para contas sociais) e base de recuperação por e-mail.

### Melhorado
- **Balanceamento 24/7 (#106, integrado via #109, refs #27):**
  - Faixa mínima de fôlego ajustada para **5%** após 10 h diárias.
  - Cotas diárias de contratos (**6/dia**, máx. **2** de *Trabalho de fôlego*) e até **3** revanches premiadas/dia.
  - Ajustes no Lobo Alfa, limites de mercado (`300/4 h` e `1.000/dia`, equipamentos `4/4 h` e `8/dia`, faixa de preço anti-funil) e integração de masmorras no MCP (`observar.masmorras`).
- **Endurecimento MCP e cache de autenticação (#102, #105):** correções técnicas de fôlego 24/7 e garantia de que credencial revogada nunca retorna ao cache.
- **Registro detalhado em eventos e Eco (#112):** quedas, cancelamentos e comida usada.

### Infraestrutura
- **Suporte nativo a Cloudflare Pages (#101):** `_worker.js` em mesma origem, IP real autenticado via `PROXY_SEGREDO` (`X-Vale-Client-IP`), wiki absoluta e script `deploy/cloudflare-pages/montar.mjs`.
- **CI/CD em produção (#100):** disparo de deploy (Dokploy + Cloudflare Pages) após pipeline de testes na `main`.

---

## 2026-12-28 — Auth Sprint 2 (MFA TOTP), CI Docker/Fatias e Melhorias do Eco

### Adicionado
- **Auth Sprint 2 — MFA TOTP completo (#95):** cofre AES-256-GCM (`MFA_ENCRYPTION_KEYS` / `MFA_ENCRYPTION_ACTIVE`), login em duas etapas, navegador confiável, reautenticação reforçada (*step-up*) e painel de segurança.

### Melhorado
- **Combate, contratos e Eco (#93, #97, #98):**
  - Lobo Alfa aguarda a contagem regressiva antes do combate.
  - Contratos aceitam entrega parcial (`entregar_parcial`).
  - Eco se cura antes de recuar; fim do plano não repete entrega parcial já paga; `executar_plano` valida o plano com os instintos da própria chamada.

### Infraestrutura
- **CI em fatias e validação Docker (#94):** divisão de `internal/jogo` em 3 fatias paralelas (`.github/fatia-testes.sh`) para SQLite e PostgreSQL 17 + job de build e `HEALTHCHECK` da imagem Docker.

---

## 2026-12-27 — Áudio Procedural v4, Trilha Mobile, Remake dos Chefes, Biomas Detalhados, Moderação e Segurança de Conta

### Adicionado
- **Trilha sonora e efeitos sonoros 100% Web Audio API (#58, #67, #75):**
  - `web/musica.js`: 4 trilhas originais procedurais (*O Chamado do Vale*, *Sol no Prado*, *Trilha da Bruma*, *Horizonte de Estelita*) com streaming double-buffer `OfflineAudioContext` otimizado para mobile (zero MP3).
  - `web/audio.js`: 32 efeitos sonoros v4 (foley estéreo offline-baked, ataque 0 ms, IR 0,22 s) sincronizados com corte instantâneo por canal.
- **Moderação (#88, #89):** cargo `MODERADORES`, página `/moderacao` e ferramenta MCP `moderar`.
- **Segurança e ciclo de vida da conta (#82, #90, #91):**
  - Exclusão de conta com janela de 7 dias para desistir (`/excluir-conta`).
  - Troca de senha segura no jogo com revogação imediata das outras sessões/abas.
  - Verificação anônima (k-anonymity) de senhas vazadas via HIBP (`HIBP_ATIVO=1`) e `ca-certificates` no container.
- **Minimapa e HUD responsivo 1:1 (#83, #84, #85, #87):**
  - Entrada com mundo vivo e registro em dois passos.
  - Arte cartográfica 1:1 (`4 px/casa`) no minimapa com pinos detalhados e HUD completo para mobile e desktop.
  - `vep-v2.1`, sincronia audiovisual, fluidez de chefes e DPR adaptativo.

### Melhorado
- **Remake visual dos 5 chefes e Lobo Alfa (#73):** nova arte pela Forja para Guardião de Cinzas, Soberano do Inverno, Lobo Alfa, Escora Viva, Contadora de Cinzas e Lanterneira de Gelo.
- **Ambientação e identidade de todos os biomas e vilarejos (#53, #55, #57, #59–#66, #68, #69):**
  - Ruínas com luz própria e torre na Atalaia; Abrigo da Neve; Ladeira com boca de mina; Porteira com cerca e galpão; Pouso Seco com estalagem; Grota da Bruma com luz própria e bruma; Picos do Inverno com neve lateral; Brejo Sussurrante com vaga-lumes; Acampamento Goblin com 5 tendas; Minas Altas com galerias retas/tortas; Lago Espelho com reflexo atrasado; Prado das Ervas com sulcos de lavoura e trigo.
  - Recurso esgotado retorna primeiro como eco verde-água (#56); último capítulo do Pouso Seco (escutar e entregar recado, #55).
- **Balanceamento Bússola e correções (#70–#72, #74, #76–#81, #92):** contratos, veneno, comida nos desafios, revanches diárias, planos avisam quando comida acaba, desafios dos Picos afastados do Soberano, criaturas sem travar, falas ajustadas, avisos mobile e mapa grande marcando desafios.

### Segurança
- **Hardening OAuth/MCP (#86):** consumo atômico de refresh token e limites de taxa aprimorados.

---

## 2026-12-26 — PWA, Introdução, Ritmo da História e Novos Capítulos

### Adicionado
- **Aplicativo instalável (PWA) (#51):** `app.webmanifest` e ícones próprios gerados por `arte/icone/gerar.py`.
- **Introdução cinematográfica e cenas dos chefes (#49):** `web/introducao.js` + `web/arte/introducao.png`.
- **Simulador de ritmo da história (`cmd/simular-historia`) (#38)** e novos capítulos:
  - 6 capítulos para Combate 26–34 (#37).
  - Capítulos do Moinho Velho e Porteira para Nv. 14–17 (#39).

### Melhorado
- Interface: aviso de área, ficha compacta, equipamento ao redor do personagem e "como jogar" (#48).
- Balanceamento de missões, prêmios e recursos: conferência de entregas (#36), prêmios dos quartos capítulos (#40), Salina 3 (#41), cedro-branco Corte 26 (#42), Ladeira 4 (#43), Porteira 5 (#46), Porteira 6 (#45).
- Escalonamento dinâmico da dificuldade de eventos conforme o nível do time (#54).
- Tooling: Bun nos scripts de arte e CI; wiki apontando para `cmd/ponte` em Go (#34).

### Corrigido
- Rota sugerida sem `[object HTMLParagraphElement]` (#44), depósito com quantidade (#47), botão "Mostrar" da senha (#52).

---

## 2026-12-25 — Migração para Go 1.27, Protocolo VEP-v2, PostgreSQL 17, 3 Masmorras, Fôlego e Arte Nova

### Adicionado
- **Migração completa do backend de Node/TypeScript para Go 1.27 (#3).**
- **Protocolo binário híbrido VEP-v2 + PostgreSQL 17 + Stack VPS (#22):**
  - Codec Go/JS com paridade bit-a-bit (`protocol/vep-v2.json`, `vectors.json`, `test_parity.mjs`) reduzindo banda L7 em ~96,85%.
  - Pipeline de tick em 2 fases, escritor assíncrono G2 (`envio.go`), persistência assíncrona em lotes de 15 s e `deploy/` completo (Docker Compose, PostgreSQL 17, Caddy 2, `backup-pg.sh`).
  - Benchmarks reais sustentando 500 sessões simultâneas em `2 vCPU / 12 GB RAM` (`docs/BENCHMARKS-VPS.md`).
- **Três masmorras de grupo (atrás de `MASMORRAS=1`) (#17, #24, #25, #27, #28, #29):**
  - **Covil das Raízes** (*Escora Viva*, equipamento), **Cofre das Cinzas** (*Contadora de Cinzas*, ouro) e **Mina Congelada** (*Lanterneira de Gelo*, recursos raros), com Normal, Difícil e Pesadelo, sala por grupo e bots nas vagas livres.
- **Fôlego diário, vitórias cheias e curva de XP (`FOLEGO=1`) (#19).**
- **Eventos no HUD (#18)** e inscrição antecipada com entrega segura de prêmios (#16).
- **Recursos intermediários (#21):** *aroeira*, *hulha*, *tucunaré* e *arnica*.
- **Desafios de missão (#20)** no fim dos capítulos 2 e 3.
- **Design System (#15):** `docs/DESIGN-SYSTEM.md`.
- **Arte de mundo e itens (#8–#13):** enfeites por região, árvores/objetos grandes com colisão, cenário animado (tochas, estandartes, juncos, cristais), construções próprias (taverna, ferraria, capela, moinho, casa de pescador) e 45 ícones próprios de itens.

### Melhorado
- Divisão de prêmio em grupo e transferência de liderança ao sair (#23).
- Correções de compra/transferência parcial, guarda em campo aberto, previsão honesta, grimório e teste da fila de senhas (#31, #32, #33).
- Ícone de volta em insígnias raras e épicas (#14) e compactação do painel de login (#f185c66).

---

## 2026-12-24 — Fundação do Vale dos Ecos (Do Primeiro Commit ao MVP Completo)

### Adicionado
- **Commit inicial (`6126cb3`):** Vale dos Ecos — MMO-RPG 2D para pessoas e agentes de IA (simulação, coleta, combate, ofício, mapa procedural, servidor MCP e cliente Canvas).
- **Reequilíbrio e níveis 28–40 (`d4a1ff4`).**
- **Wiki interativa do vale (`acbd182`):** bestiário, natureza, comidas, equipamentos e lugares — **último commit sob licença MIT**.
- **Licença dupla AGPL-3.0 + comercial (`2964a8a`).**
- **Mercado com encomendas, histórico de preços e moradores fabricantes (`0c99fb1`).**
- **Vilarejos com quadros de contratos, visual personalizável, perfil e história do vale (`3c4be82`).**
- **Contratos diários, missões com história e confiança (`059fbb1`), NPCs por serviço (`93d525c`), rankings e patentes (`409b330`).**
- **Mochila expansível, itens no chão (`c506718`) e desgaste que quebra (`232fe56`).**
- **Telemetria de ticks lentos e sonda de pausas (`1da4f26`, `2b21765`, `c532426`).**
- **Auditoria e 6 etapas de UX/UI (`34cded9` → `859d047`):** controle humano × Eco (**Assumir/Devolver**), feedback de conexão/vendas/confirmações, celular em pé/deitado, teclado/foco/contraste, primeiros passos, comparação de peças, busca e tecla `Q`.
- **Arte 3D→pixel art no Blender (`33531c2`, `ed753b9`):** personagens em camadas e todas as criaturas animadas.
- **Integridade de saldos (`b7f08a4`) e melhorias de playtest (`262ff08`):** planejador, andamento, conferência, guarda, MCP estruturado e OAuth 2.1.
- **Guia do Agente de IA (#1)** na wiki, README e painel Eco.
- **Expansão (1/3) (#2):** slots *vara* e *foice* + região **Grota da Bruma** (Nv. 15–25).
- **Login novo com Argon2id e sessão em cookie (#4, #5).**
- **Eventos com hora marcada (#6):** *Lobo Alfa* e *Invasão do Prado* (atrás de `EVENTOS=1`).
- **Conquistas (#7):** coleção, ranking e integração com eventos (atrás de `CONQUISTAS=1`).
