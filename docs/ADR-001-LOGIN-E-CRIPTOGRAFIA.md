# ADR 001: login e criptografia

> **Status histórico (01/01/2027):** registro original de 24/12/2026 redigido na fase pré-Go (cita `src/cripto.ts`, `node:crypto`, `npm run check` e concorrência "dois por vez"). Após a migração para **Go 1.27** (`internal/jogo/cripto.go` e `internal/transporte/acesso.go`), o servidor adotou `ARGON_CONCORRENCIA=1` por padrão (configurável de `1` a `4`, fila de `40`), **MFA TOTP** cifrado em cofre AES-256-GCM (`MFA_ENCRYPTION_KEYS` / `MFA_ENCRYPTION_ACTIVE`), verificação **HIBP** (`HIBP_ATIVO`), **Google OIDC**, **Sign in with Apple** (`internal/transporte/apple.go`) e envio transacional de e-mail (`internal/transporte/email.go`). Veja o estado operacional vigente em [IMPLANTACAO-LOGIN.md](IMPLANTACAO-LOGIN.md) e a auditoria posterior em [AUDITORIA-SEGURANCA-AUTH.md](AUDITORIA-SEGURANCA-AUTH.md). O texto original abaixo é preservado como registro histórico.

24/12/2026 · aceito para teste, ainda não implantado

## Contexto

O jogo guarda contas (nome e senha), sessões, chaves de agente e tokens de OAuth. Não guarda e-mail, documento nem segredo que precise ser lido de volta. A preocupação que motivou a revisão é "colher agora, decifrar depois": alguém copia tráfego ou backup hoje e espera um computador quântico.

O que esse computador quebraria são as chaves assimétricas clássicas (RSA, ECDH, ECDSA, Ed25519). Simétricos de 256 bits, SHA-2, HMAC e Argon2id continuam de pé.

## O que continua igual

Tokens aleatórios guardados só como SHA-256, OAuth 2.1 com PKCE S256, destinos de retorno em lista fechada, mensagem de login igual para nome e senha errados.

## Decisões

1. **Um módulo só.** Senhas, tokens e envelope ficam em `src/cripto.ts`, com `node:crypto` e nenhuma dependência nova. Sem Argon2id no Node, o servidor não sobe: não existe plano B mais fraco. O resumo da versão da página, em `servidor.ts`, não protege nada e ficou fora.
2. **Senha em Argon2id**, 46 MiB, 2 voltas, 1 via, sal de 16 bytes, no formato PHC. Tem a memória da configuração mais pesada da OWASP e o dobro das voltas. A RFC 9106 sugere 64 MiB, 3 voltas e 4 vias; as 4 vias disputariam os núcleos com o laço do jogo. Roda fora da thread do jogo, no máximo dois por vez, com fila de 40; além disso, 503.
3. **Migração sem redefinir senha.** A conta antiga migra quando a pessoa entra. Enquanto `SENHA_SCRYPT=manter` (padrão), o hash antigo fica ao lado, para dar para voltar de versão. A migração só se completa com `apagar`.
4. **Sessão opaca, sem JWT.** O token não diz nada, vale 30 dias e pode ser revogado na hora. Um JWT exigiria um segredo a mais e uma lista de revogação para fazer o mesmo, e continuaria aceito até vencer. Por isso não há `JWT_SECRET_KEY` nem HS512 aqui.
5. **Cookie `__Host-vale`**, `Secure`, `HttpOnly`, `SameSite=Strict`. Em `localhost` o nome leva a porta e não há `Secure`. Entrar de novo encerra a sessão anterior do navegador. Quem já estava dentro troca o token por cookie sem digitar a senha.
6. **CSRF:** todo POST da API confere `Origin`, exige JSON e, com cookie, só aceita a própria página. O WebSocket já conferia a origem.
7. **Força bruta:** 20 tentativas por IP (ou /64 no IPv6) e 30 por personagem a cada 10 minutos. De um endereço onde a pessoa já entrou, o limite por personagem não vale, para ninguém trancar o dono de fora. Esses contadores ficam em memória e zeram ao reiniciar.
8. **Regras de senha:** 8 caracteres ou mais, sem exigir tipos de caractere, recusando as óbvias e o próprio nome. Vale só para contas novas.
9. **Envelope AES-256-GCM só para backup.** DEK sorteada por objeto, KEK por HKDF-SHA256, chaves versionadas: `v1.<kid>.<b64url>.<b64url>`, com prefixo `vale-dos-ecos/kek/`. O contexto autenticado inclui a data da cópia. As chaves ficam fora do servidor.

## O que não foi feito, e por quê

- **ML-KEM e ML-DSA no login.** O login não troca chave nem assina nada; não há onde pôr. O par híbrido não foi escrito: seria código sem uso. O teste `plataforma:` confere os dois algoritmos do Node contra vetores do NIST ACVP. Se surgir uso, a regra é híbrido (X25519 + ML-KEM-768, Ed25519 + ML-DSA-65), nunca clássico sozinho.
- **Cifrar dados do banco no ar.** Nenhum dado geral precisa ser lido de volta em segredo (`DATA_ENCRYPTION_KEYS` não existe). A única exceção controlada, introduzida na Sprint 2 de autenticação (MFA TOTP), é o segredo TOTP em `mfa_totp.segredo`, que reaproveita o mesmo `jogo.Cofre` (AES-256-GCM + HKDF-SHA256 com AAD `totp:conta:<id>`) carregado por `MFA_ENCRYPTION_KEYS` / `MFA_ENCRYPTION_ACTIVE` — exigindo backup da chave mestra separado do dump do banco (veja [IMPLANTACAO-LOGIN.md](IMPLANTACAO-LOGIN.md)).
- **2FA, recuperação por e-mail e login externo.** Aprovados no roadmap de autenticação pós-ADR 001 (iniciando pelo MFA TOTP com QR code gerado localmente e 8 códigos de recuperação salvos como hash).

## O que dá para afirmar

Senhas, tokens e cópias cifradas usam primitivas que resistem a Shor. **Isso não torna o vale "PQ-ready" em produção**: falta conferir o TLS da borda, que protege a senha em trânsito. Os testes com vetores também não são certificação FIPS.

## Verificação

`npm run check`, `npm test`. Vetores: RFC 9106 (Argon2id), RFC 5869 (HKDF), AES-256-GCM caso 16, NIST ACVP (ML-KEM-768 e ML-DSA-65, origem anotada em `test/vetores/acvp.json`). O Node não aceita a semente do encapsulamento nem da assinatura, então desses dois se confere a volta (decapsular e verificar), não a geração.

## Pendências

- Mínimo de 15 caracteres: é o que a NIST SP 800-63B-4 pede quando a senha é o único fator. Aqui continua 8, para decidir com quem cuida do produto.
- Ampliar a lista de senhas óbvias com uma de senhas vazadas.
- TLS da borda e guarda das chaves de backup: veja [IMPLANTACAO-LOGIN.md](IMPLANTACAO-LOGIN.md).
