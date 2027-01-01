# Limites atuais e próximos passos

> **Atualizado em 01/01/2027** (head `2e647b2`). Veja o histórico completo do que já foi entregue em [CHANGELOG.md](../CHANGELOG.md).

## Já entregue (saiu da lista de pendências)

- **Recuperação de senha e verificação por e-mail:** implementado com Brevo HTTP v3 + fallback automático Resend/SMTP (`#96`, `#141`).
- **Som e música:** áudio procedural 100% Web Audio API com 32 SFX v4 foley estéreo (`web/audio.js`) e 4 trilhas musicais originais em streaming double-buffer (`web/musica.js`) (`#58`, `#67`, `#75`).
- **Expansão até nível 50:** mapa `192×192`, Fenda do Sino (Nv. 40–50), vilarejo Fundição Velha (41 capítulos), Tier 5 Ecolita e chefe Eco do Sino (`#103`, `#132`).
- **Motor gráfico otimizado:** recoloração GPU WebGL (`gpu_paleta.js`), mapa em blocos sob demanda (`/mapa-blocos.<ver>.bin`), animações oversize e `corDetalhe` (`vep-v2.2`) (`#137`–`#140`).
- **Login social, MFA e páginas legais:** MFA TOTP em cofre AES-256-GCM, Google OIDC, Sign in with Apple, dispositivos conectados, trilha de segurança, `/privacy`, `/terms` e `/excluir-conta` (`#82`, `#95`, `#96`, `#104`, `#107`).

## Limites conhecidos

- **Um processo, um mundo.** Com o protocolo binário híbrido [VEP-v2.2](PROTOCOLO-VEP-V2.md), pipeline de tick em 2 fases, persistência assíncrona e PostgreSQL 17, foi medido em **2 vCPU** sustentando **500 sessões simultâneas** (425 humanos + 75 agentes MCP) com folga de CPU/RAM e egress abaixo de 5 TB/mês ([BENCHMARKS-VPS.md](BENCHMARKS-VPS.md)). Para milhares de jogadores simultâneos, será preciso dividir o mapa em instâncias.
- **Movimento sem predição no cliente.** Em rede local é imperceptível; com 150 ms ou mais, o personagem demora a reagir à tecla.
- **Moderação sem punições automáticas.** O cargo `MODERADORES` (`/moderacao` e ferramenta MCP `moderar`) observa alertas, jogadores, chat e relatos, mas ainda não silencia nem suspende contas diretamente pela interface.
- **Várias contas por pessoa.** Os limites por IP (`LIMITE_CONTAS`, `LIMITE_CADASTRO_HORA`, `LIMITE_CADASTRO_DIA`) dificultam abuso, mas não impedem totalmente contas múltiplas.
- **Equilíbrio fino pós-nível 40 e masmorras com jogadores reais.** O ritmo até o nível 40 e os 41 capítulos são acompanhados via simuladores (`cmd/simular-historia`, `cmd/simular-desafios`, `cmd/simular-eventos`); o balanceamento da Fenda do Sino e das três masmorras continua sendo ajustado com feedback real.

## Ordem sugerida

1. **Punições na moderação** (silenciar/suspender com log de auditoria).
2. **Predição de movimento no cliente**, para reduzir a latência percebida em conexões distantes.
3. **Ajuste fino das três masmorras com jogadores reais** (todas prontas atrás de `MASMORRAS=1`: [Covil das Raízes](PROPOSTA-COVIL.md), [Cofre das Cinzas](PROPOSTA-COFRE.md) e [Mina Congelada](PROPOSTA-MINA.md)).
4. **Guildas e projetos coletivos** (construir uma ponte, abrir uma região): ralo de ouro e motivo para cooperar.
5. **Feira de planos:** vender um grimório bom a outros jogadores.
6. **Ranking semanal, de contratos e temporadas.** As listas gerais, por perícia, por chefe e por modo de jogo já existem (inclusive públicas na entrada).
