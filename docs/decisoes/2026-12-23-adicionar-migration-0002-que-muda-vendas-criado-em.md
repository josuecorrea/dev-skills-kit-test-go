# Adicionar migration 0002 que muda vendas.criado_em para TIMESTAMPTZ

- Card: ajustar a tabela vendas para PostgreSQL
- Branch: agent/ajustar-a-tabela-vendas-para-postgresql-1223111304
- Data: 2026-12-23
- Arquitetura: EXISTING
- Veredito: PASS (rodadas: 1/4)

## Problema
O card pedia ajustar a tabela `vendas` para PostgreSQL, mudando `criado_em` para `TIMESTAMPTZ` e tratando os valores existentes como UTC. A migration 0001 já está na base e não pode ser editada. A migration não deve ser executada.

## Decisões

### A engine é PostgreSQL, escolhida pelo humano
- **Onde**: `db/migrations/0002_vendas_timestamptz.sql:1-2`
- **Motivo**: o card informa a engine. Por isso a 0002 usa sintaxe própria do PostgreSQL (`TIMESTAMPTZ`, `AT TIME ZONE`). Isso substitui, só daqui para a frente, a premissa "SQL portátil" da entrega anterior. A 0001 continua como está.
- **Alternativas descartadas**: manter SQL portátil. Não registrado no plano além disso.
- **Pendente de revisão humana**: não. Decisão já tomada pelo humano.

### Nova migration 0002 em vez de editar a 0001
- **Onde**: `db/migrations/0002_vendas_timestamptz.sql`
- **Motivo**: migration já na base não é editada (`db/migrations/README.md`, hook `protect-files.sh`). Segue a numeração `NNNN_descricao.sql` de `0001_criar_vendas.sql`.
- **Alternativas descartadas**: editar a 0001. Proibido pelas regras do projeto.
- **Pendente de revisão humana**: não.

### Valores existentes lidos como UTC
- **Onde**: `db/migrations/0002_vendas_timestamptz.sql:5`
- **Motivo**: `USING criado_em AT TIME ZONE 'UTC'` segue a convenção UTC da 0001 (`0001_criar_vendas.sql:2`). O comando é o do card. O `NOT NULL` e o índice `ix_vendas_criado_em` são mantidos/reconstruídos pelo próprio PostgreSQL, sem recriação explícita.
- **Alternativas descartadas**: usar o fuso da sessão. Não registrado no plano.
- **Pendente de revisão humana**: sim. Se algum dado não estava em UTC, os horários ficam deslocados. O repositório não tem código que grave em `vendas`, então não dá para verificar.

### Reversão manual em comentário, sem arquivo `.down.sql`
- **Onde**: `db/migrations/0002_vendas_timestamptz.sql:3`
- **Motivo**: padrão da 0001 (`0001_criar_vendas.sql:3`). O repositório não usa `.down.sql`.
- **Alternativas descartadas**: arquivo `.down.sql`. Fora do padrão.
- **Pendente de revisão humana**: não. A volta para `TIMESTAMP` descarta o offset, aceitável porque a convenção é UTC.

### Testes estáticos, sem banco
- **Onde**: `migrations_test.go:80-106`
- **Motivo**: o card proíbe executar a migration e o repositório não tem driver. Os testes reaproveitam `contemSQL` e `normalizarSQL`. Há um helper novo `lerMigration` com caminho como parâmetro.
- **Alternativas descartadas**: teste de integração com PostgreSQL. Sem driver e proibido pelo card.
- **Pendente de revisão humana**: sim. O texto é conferido, mas o SQL não foi validado contra um PostgreSQL real.

## Premissas
- A engine PostgreSQL foi escolhida pelo humano, como diz o card.
- O comando é exatamente o do card.
- "Documento de decisões" é este arquivo. O da entrega anterior é histórico e não foi editado.
- Nenhuma dependência nova entrou (`go.mod` igual).
- O campo `Persistência` da seção Stack do `CLAUDE.md` não foi preenchido: o card não pede.

## Riscos
- `ALTER COLUMN ... TYPE` reescreve `vendas` e reconstrói `ix_vendas_criado_em` sob lock `ACCESS EXCLUSIVE`. Leituras e escritas ficam bloqueadas durante o ALTER. Risco HIGH.
- Com `TIMESTAMPTZ`, um insert sem fuso é lido no `TimeZone` da sessão. Quem gravar no futuro deve usar sessão em UTC ou valores com offset.
- HUMANO: confirmar quando aplicar a 0002 em ambientes reais (próximo deploy se a tabela for pequena ou vazia, ou janela de manutenção).

## Fora de escopo
- Geração do `id`, ferramenta de migration e preenchimento da Stack no `CLAUDE.md` (pendências da entrega anterior).
- Executar a migration ou subir um banco nos testes.
