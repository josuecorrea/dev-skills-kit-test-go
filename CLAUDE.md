# Contexto do projeto

> Template. Preencha a stack real do projeto. Os agentes leem este arquivo.

## Stack
- Linguagem e framework: `PREENCHER`
- Persistência: `PREENCHER`
- Outras dependências relevantes: `PREENCHER`

Se o projeto já existe, a arquitetura e os padrões **não** são definidos aqui. Eles são observados no código pela skill `architecture-context`. Se o projeto é novo, a arquitetura é proposta pela mesma skill e aprovada por um humano.

## Comandos
- Gate completo (o mesmo que o orquestrador roda): `scripts/gate.sh`
- Build, testes e formatação: o gate detecta a stack pela raiz (ver `scripts/stack.sh`). Se a stack não estiver na lista, `PREENCHER` em `scripts/gate.sh`.
- No CI, o mesmo gate roda com `GATE_MODE=check` (só verifica, sem alterar arquivos).

## Mapa do código
Uma linha por pasta de código, com link para o README dela. Mantido pelo agente `documenter` a cada entrega.
- [. (raiz)](README.md) — pacote `calc`: `Soma`, `Divide`, `Maior`, `Minimo` e `ChaveAPI`
- [db/migrations](db/migrations/README.md) — migrations SQL; PostgreSQL; cria a tabela `vendas` (0001) e muda `criado_em` para `TIMESTAMPTZ` (0002)

## Decisões do projeto
Índice dos arquivos em `docs/decisoes/`, um por entrega, com as escolhas feitas pela IA e o motivo de cada uma. Mantido pelo agente `documenter`; o revisor humano confere antes do merge.
- [2026-12-23 · Adicionar migration 0002 que muda vendas.criado_em para TIMESTAMPTZ](docs/decisoes/2026-12-23-adicionar-migration-0002-que-muda-vendas-criado-em.md)
- [2026-12-23 · Adicionar migration que cria a tabela vendas com índice em criado_em](docs/decisoes/2026-12-23-adicionar-migration-que-cria-a-tabela-vendas-com-i.md)
- [2026-12-22 · Adicionar ChaveAPI, que lê CALC_API_KEY do ambiente](docs/decisoes/2026-12-22-adicionar-chaveapi-lendo-calc-api-key-do-ambiente.md)
- [2026-12-22 · Adicionar Minimo, que devolve o menor de três inteiros](docs/decisoes/2026-12-22-adicionar-minimo-que-devolve-o-menor-de-tres-intei.md)
- [2026-12-22 · Adicionar Maior, que devolve o maior de três inteiros](docs/decisoes/2026-12-22-adicionar-maior-que-devolve-o-maior-de-tres-inteir.md)
- [2026-12-22 · Adicionar Divide com erro para divisão por zero](docs/decisoes/2026-12-22-adicionar-divide-com-erro-para-divisao-por-zero.md)

## Regras inegociáveis
- Nunca rode `git push`, `git merge`, `git rebase` nem `gh ...`: o orquestrador (`scripts/dev-flow.sh`) faz commit, push, PR e merge.
- Nunca altere `.env*`, `.github/workflows/**`, `.claude/**` nem migrations já existentes na `main`.
- Todo comportamento novo tem teste. Nunca remova, desative, ignore (`Skip`) ou afrouxe um teste para fazê-lo passar.
- Não existe ninguém para responder perguntas durante a execução. Em caso de ambiguidade, escolha a opção mais conservadora, registre em "Premissas" e siga.
- Mantenha o escopo do plano. Melhorias fora do plano viram uma nota no resumo final, não código.
- Commits e títulos de PR seguem Conventional Commits: feat, fix, perf, refactor, docs, test, chore, build, ci.
