# Limites atuais e próximos passos

## Limites conhecidos

- **Um processo, um mundo.** Com o protocolo binário híbrido [VEP-v2](PROTOCOLO-VEP-V2.md), pipeline de tick em 2 fases, persistência assíncrona e PostgreSQL 17, foi medido em **2 vCPU** sustentando **500 sessões simultâneas** (425 humanos + 75 agentes MCP) com folga de CPU/RAM e egress abaixo de 5 TB/mês ([BENCHMARKS-VPS.md](BENCHMARKS-VPS.md)). Para milhares de jogadores simultâneos, será preciso dividir o mapa em instâncias.
- **Movimento sem predição no cliente.** Em rede local é imperceptível; com 150 ms ou mais, o personagem demora a reagir à tecla.
- **Sem recuperação de senha nem punições.** A moderação (`MODERADORES`) observa e relata, mas ainda não silencia nem suspende. Necessários antes de um lançamento público.
- **Várias contas por pessoa.** O limite por IP atrapalha, mas não impede quem queira encher o vale de contas.
- **Equilíbrio medido por simulação, não por horas de jogo de pessoas.** Jogando sem parar, com equipamento adequado ao nível e sem contar viagens entre regiões ou o tempo de juntar esse equipamento, o combate leva cerca de 2,5 h até o nível 10, 12 h até o 20, 21 h até o 26 e 47 h até o 40. Pesca e coleta são as mais lentas depois do 26 (63 a 73 h até o 40).

## Ordem sugerida

1. **Predição de movimento no cliente**, antes de hospedar longe dos jogadores.
2. **Masmorras para grupos:** as três estão prontas, com Normal, Difícil e Pesadelo, desligadas por padrão: [Covil das Raízes](PROPOSTA-COVIL.md), [Cofre das Cinzas](PROPOSTA-COFRE.md) e [Mina Congelada](PROPOSTA-MINA.md). Falta ver o equilíbrio com gente jogando.
3. **Guildas e projetos coletivos** (construir uma ponte, abrir uma região): ralo de ouro e motivo para cooperar.
4. **Feira de planos:** vender um grimório bom a outros jogadores.
5. **Ranking semanal, de contratos e temporadas.** As listas gerais, por perícia, por chefe e por modo de jogo já existem.
6. **Som.**
