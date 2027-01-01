# Auditoria Final de Segurança — Trilha de Autenticação (Sprint 4)

> **Status histórico (01/01/2027):** relatório pontual de 29/12/2026 referente às Sprints 1–4 da trilha de autenticação (quando `github.com/jackc/pgx/v5` foi elevado para `v5.9.2`; hoje o módulo está em `v5.14.1` sobre Go 1.27). Os achados e o checklist permanecem válidos para aquela base; entregas posteriores incluíram o endurecimento **Hardening Ondas 1–3** (`#116`, `#134`, `#142`) e o envio de e-mail via **Brevo HTTP v3** com fallback Resend/SMTP (`#141`, `internal/transporte/email.go`). Veja o procedimento operacional vigente em [IMPLANTACAO-LOGIN.md](IMPLANTACAO-LOGIN.md) e o histórico completo em [../CHANGELOG.md](../CHANGELOG.md). O texto original abaixo é preservado como registro histórico.

Data: 29/12/2026  
Escopo: Sprints 1 a 4 da trilha de autenticação e segurança do **Vale dos Ecos** (`bascowave/vale-dos-ecos`), cobrindo dependências Go, cabeçalhos HTTP (incluindo espelhamento no Cloudflare Pages), CSRF/cookies, limites de taxa, gestão de sessões/dispositivos, trilha de segurança completa, rotação de chaves e integração Sign in with Apple.

## 1. Vulnerabilidades em Dependências Go (`govulncheck`)

Varredura executada sobre todos os 16 pacotes do módulo e a biblioteca padrão (`go1.27.5`):

- **Antes da correção (`github.com/jackc/pgx/v5@v5.7.2`):**
  - `GO-2026-5004` (símbolo alcançável): SQL Injection via confusão de placeholders com literais dollar-quoted no `pgx` — corrigida em `v5.9.2`.
  - `GO-2026-4772` (`CVE-2026-33816`, nível de pacote): corrigida em `v5.9.0`.
  - `GO-2026-4771` (`CVE-2026-33815`, nível de pacote): corrigida em `v5.9.0`.
- **Ação aplicada:** atualização de `github.com/jackc/pgx/v5` para `v5.9.2` em `go.mod` / `go.sum`.
- **Depois da correção (`govulncheck ./...`):** **0 vulnerabilidades encontradas** (`No vulnerabilities found.`).

## 2. Matriz de Cabeçalhos HTTP e Cookies

| Superfície | Cabeçalhos aplicados | Observações |
|---|---|---|
| Páginas e ativos estáticos (`servirCache`) | `Content-Security-Policy`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `X-Frame-Options: DENY`, `Permissions-Policy: camera=(), microphone=(), geolocation=()` | `pessoa.bin` servido sem `Content-Encoding: gzip` (já é gzip interno p/ `DecompressionStream`). |
| Rotas JSON da API (`responderJSON`) | `Cache-Control: no-store`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `X-Frame-Options: DENY` | Aplicado também às rotas novas `/api/conta/dispositivos*` e `/api/conta/seguranca/atividade`. |
| Descoberta e endpoints OAuth (`oauth.go`) | `Cache-Control: no-store`, `Pragma: no-cache`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `X-Frame-Options: DENY` | PKCE S256 obrigatório; lista fechada de `redirect_uri`. |
| Respostas 404 estáticas | `Content-Type: text/plain; charset=utf-8`, `X-Content-Type-Options: nosniff` | Endurecido na Sprint 4 para evitar MIME sniffing. |
| Proxy de borda (`deploy/Caddyfile` e `deploy/cloudflare-pages/_headers`) | `Strict-Transport-Security` (Caddy), `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `X-Frame-Options: DENY`, `Permissions-Policy: camera=(), microphone=(), geolocation=()`, `Content-Security-Policy` | Espelhado entre `servidor.go` e Cloudflare Pages `_headers`, sem dupla compressão nem recompressão de `pessoa.bin`. |
| Cookies de produção | `__Host-vale` e `__Host-vale-confianca` com `Path=/; HttpOnly; SameSite=Strict; Secure`; `__Host-vale-oidc` efêmero (`SameSite=Lax` no Google GET e `SameSite=None; Secure` no Apple `form_post`) | Rejeita cookies duplicados e formatos inválidos; estado OIDC preso ao provedor e ao hash do cookie efêmero. |

## 3. Proteção CSRF e Limites de Taxa

Todas as mutações `POST /api/*` exigem `Content-Type: application/json` e verificação estrita de `Origin` (recusando `Origin` externo ou HTTP em produção).

| Rota | Limite de taxa | Proteções adicionais |
|---|---|---|
| `/api/registrar`, `/api/entrar`, `/api/conta/excluir` | IP (`LIMITE_CONTAS`/10 min) + conta (`30`/10 min) | Fila Argon2id (`NaVez`), HIBP k-anonymity, desafio MFA quando ativo |
| `/api/conta/senha` | IP + conta (`10`/10 min) | Step-up MFA (5 min), HIBP, revogação imediata de outras sessões e dispositivos confiáveis |
| `/api/mfa/verificar`, `/api/mfa/ativar`, `/api/mfa/confirmar` | IP + desafio (`5` tentativas) + conta (`10`/10 min) | Anti-replay atômico `ultimo_passo < ?`, códigos de recuperação uso único |
| `/api/conta/dispositivos/sessoes/revogar`, `revogar-outras`, `confiaveis/revogar`, `revogar-todos`, `/api/mfa/dispositivos/revogar` | IP (`dispositivos`, `LIMITE_CONTAS`/10 min) — **endurecido na Sprint 4** | Isolamento estrito por `conta`, expulsão imediata de WS via hash SHA-256, `id_publico` opaco |
| `/api/chave`, `/api/chave/revogar` | IP (`chave`, `LIMITE_CONTAS`/10 min) — **endurecido na Sprint 4** | Step-up MFA em `/api/chave`, evento registrado na trilha |
| `/api/oauth/desconectar` | IP (`oauth_desc`, `LIMITE_CONTAS`/10 min) — **endurecido na Sprint 4** | Evento registrado na trilha |
| `/mcp` | `240` req/min por conta + `60` falhas `401`/10 min por IP | Lote máx. 10, gzip `>= 1024 B`, pré-validação de Bearer |

## 4. Privacidade e Exposição Mínima

- **Dispositivos conectados (`sessoes` e `mfa_dispositivos`):** a API devolve somente `id_publico` opaco (`ses_*` / `dsp_*`), rótulo resumido (`Navegador · SO`, sem User-Agent bruto nem IP), datas e indicador `atual`. Nenhum token ou hash SHA-256 é exposto.
- **Trilha de segurança (`eventos_seguranca`):** visível apenas para o dono autenticado da conta, sem armazenar senhas, segredos TOTP, códigos de recuperação nem tokens; retenção automática limitada aos últimos 100 eventos por conta e remoção em cascata ao apagar a conta.

## 5. Checklist de Rotação de Chaves (Validado por Teste Automatizado)

Validado programaticamente em `TestAuditoriaRotacaoChavesBackupEMFA` (`internal/transporte/auditoria_seguranca_test.go`):

- [x] **Backup cifrado (`BACKUP_ENCRYPTION_KEYS` / `BACKUP_ENCRYPTION_ACTIVE`):** geração `v1`, adição `v1,v2` com `ACTIVE=v2`, detecção via `PrecisaRotacao`, re-cifração para `v2`, abertura apenas com `v2` e recusa de envelopes `v1` após retirada de `v1`.
- [x] **Cofre MFA (`MFA_ENCRYPTION_KEYS` / `MFA_ENCRYPTION_ACTIVE`):** fail-closed na partida quando a chave ativa de segredos existentes não está presente, recifração automática na subida (`RotacionarCofreMFA`) com transição `v1,v2` → `v2`, verificação pós-rotação e continuidade da validação TOTP sem derrubar contas.

## 6. Sign in with Apple integrado (Task 4.1)

O provedor `ClienteApple` (`internal/transporte/apple.go`, 100% Go stdlib) está integrado ao `ControladorSocial`, à rota `POST /auth/apple/callback`, ao endpoint `/api/auth/provedores` e às telas de entrada, `/autorizar`, `/excluir-conta` e `Perfil → Conta`, permanecendo **desligado por padrão** quando as variáveis abaixo estão vazias:

- `APPLE_CLIENT_ID` (Services ID web)
- `APPLE_TEAM_ID` (Team ID Apple Developer)
- `APPLE_KEY_ID` (Key ID da chave Sign in with Apple)
- `APPLE_PRIVATE_KEY` (chave `.p8` PKCS#8 P-256 em PEM literal, com `\n` escapado ou base64)

Cobre geração e rotação em cache do `client_secret` JWT em **ES256** (assinatura IEEE P1363 64 bytes), URL de autorização com `response_mode=form_post`, parser de callback `form_post` (incluindo o JSON `user` enviado somente no primeiro acesso), isolamento de `state` por provedor (impedindo cruzamento entre Google e Apple), cookie efêmero `SameSite=None; Secure` no `POST` cross-site, troca de código e verificação JWKS (`https://appleid.apple.com/auth/keys`) com suporte a `email_verified`/`is_private_email` (booleano ou string) para Private Email Relay.

Além disso, a proteção anti-corrida de cache (`Banco.revogacoes` / `guardarNoCache`, introduzida no PR #105) foi aplicada em `CriarSessaoDetalhada`, `RevogarSessaoPorID` e `RevogarOutrasSessoes`, e os fluxos sociais e de e-mail registram rótulo de dispositivo nas sessões e eventos na trilha (`social_vinculado`, `social_desvinculado`, `email_verificado`, `senha_recuperada`, `exclusao_agendada` e `exclusao_cancelada`).
