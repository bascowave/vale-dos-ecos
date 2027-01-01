# Como contribuir

1. Abra uma issue antes de mudanças grandes.
2. Crie um ramo, faça a mudança e valide:
   - `go vet ./...` e `go test ./...`
   - `node protocol/test_parity.mjs` e `bun protocol/test_parity.mjs` (quando mexer no protocolo ou em `web/protocolo.js`)
   - `node deploy/cloudflare-pages/test_worker.mjs` (quando mexer em `deploy/cloudflare-pages/`)
   - `node scripts/test_personagem.mjs` (quando mexer em `web/personagem.js` ou `web/corpo.js`)
   - Consulte as invariantes de arquitetura em [AGENTS.md](AGENTS.md) e o histórico em [CHANGELOG.md](CHANGELOG.md).
   - O CI oficial roda no GitHub Actions ([`.github/workflows/testes.yml`](.github/workflows/testes.yml)).
3. Abra um pull request explicando o que mudou e escreva nele: **"Li e aceito os termos de contribuição."**

## Termos de contribuição

O projeto é oferecido sob duas licenças, a AGPL-3.0 e uma [comercial](LICENCA-COMERCIAL.md). Para isso, quem contribui precisa autorizar as duas. Ao enviar código, texto ou arte para este repositório e aceitar estes termos:

- **Você continua dono** do que criou e pode usá-lo como quiser.
- **Você autoriza bascowave**, e quem suceder essa conta na titularidade do projeto, a usar, modificar, distribuir e sublicenciar sua contribuição, no mundo todo, sem prazo, sem pagamento e de forma irrevogável, sob a AGPL-3.0 e também sob outras licenças, inclusive comerciais e de código fechado.
- **A autorização inclui patentes** suas que a contribuição necessariamente use.
- **Você declara** que a contribuição é sua, ou que tem permissão para enviá-la, e avisa no pull request se houver material de terceiros e qual é a licença dele. Isso vale também para o que foi feito com ajuda de IA.
- **Você não dá garantia** nem assume obrigação de suporte.

Quem não quiser aceitar esses termos pode manter uma versão própria sob a AGPL-3.0.
