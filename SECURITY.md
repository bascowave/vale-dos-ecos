# Política de Segurança — Vale dos Ecos

Levamos a segurança do **Vale dos Ecos** (`bascowave/vale-dos-ecos`), das contas dos jogadores e da economia do jogo a sério.

## Versões suportadas

Apenas a branch principal (`main`) e a implantação atual em produção (`valedosecos.com`) recebem correções de segurança.

## Como reportar uma vulnerabilidade

**Não abra uma issue pública** para relatar falhas de segurança, vulnerabilidades de autenticação/OAuth/MCP, duplicação de itens/ouro ou problemas que possam comprometer contas ou infraestrutura.

Use o canal privado oficial do GitHub (**Private Vulnerability Reporting**):

- **Relatar em privado:** https://github.com/bascowave/vale-dos-ecos/security/advisories/new

Inclua no relato, sempre que possível:

1. Descrição clara do problema e impacto potencial (conta, sessão, economia, servidor ou cliente web).
2. Passos mínimos de reprodução (preferencialmente contra uma instância local de testes, nunca contra contas de terceiros em produção).
3. Arquivos, rotas ou commits envolvidos e, se desejar, uma sugestão de correção.

## Prazos de resposta

- **Confirmação de recebimento:** até 48 horas.
- **Triagem inicial e severidade:** até 5 dias úteis.
- **Correção e divulgação coordenada:** priorizamos correções críticas/altas o mais rápido possível e combinamos a data de publicação do aviso de segurança após o patch entrar em produção.

## Regras para testes responsáveis

- **Teste localmente:** o repositório roda integralmente em ambiente local (`go run ./cmd/vale-dos-ecos`, SQLite em memória ou PostgreSQL local).
- **Não teste contra produção de forma destrutiva:** não crie contas em massa, não execute força bruta, não sobrecarregue o servidor público e não acesse, altere ou exclua dados de outras pessoas.
- **Segredos e dados pessoais:** nunca compartilhe senhas, tokens, chaves `eco_`, cookies ou e-mails reais em issues, pull requests ou anexos.

---

*English summary: Please report security vulnerabilities privately via [GitHub Security Advisories](https://github.com/bascowave/vale-dos-ecos/security/advisories/new) instead of opening public issues. Prefer testing against a local instance and avoid testing against other users' accounts or production availability.*
