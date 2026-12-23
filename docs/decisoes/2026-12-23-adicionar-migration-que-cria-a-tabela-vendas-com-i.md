# Adicionar migration que cria a tabela vendas com índice em criado_em

- Card: criar a tabela vendas (id, produto, valor, criado_em) com chave primária e índice em criado_em
- Branch: agent/criar-a-tabela-vendas-id-produto-valor-c-1223100355
- Data: 2026-12-23
- Arquitetura: EXISTING
- Veredito: PASS (rodadas: 1/4)

## Problema
O card pedia a primeira migration do repositório: a tabela `vendas` com `id`, `produto`, `valor` e `criado_em`, chave primária em `id` e índice em `criado_em` (campo de busca por período). A migration não é executada; um teste Go confere o texto do arquivo.

## Decisões

### SQL no subconjunto ANSI, sem sintaxe de engine
- **Onde**: `db/migrations/0001_criar_vendas.sql`
- **Motivo**: o repositório não define engine de banco. Por isso não há `SERIAL`, `AUTO_INCREMENT`, `TIMESTAMPTZ`, `CONCURRENTLY` nem `IF NOT EXISTS`.
- **Alternativas descartadas**: sintaxe de uma engine específica (não registrado no plano o motivo além da falta de engine).
- **Pendente de revisão humana**: sim. A engine pode exigir ajuste, e depois do merge o arquivo só muda por uma migration `0002_...`.

### `id` é `BIGINT NOT NULL` sem geração automática
- **Onde**: `db/migrations/0001_criar_vendas.sql`
- **Motivo**: a sintaxe de geração depende da engine.
- **Alternativas descartadas**: identity/sequence, UUID (decisão adiada).
- **Pendente de revisão humana**: sim, a forma de gerar o id.

### `valor` como `DECIMAL(12,2)`
- **Onde**: `db/migrations/0001_criar_vendas.sql`
- **Motivo**: é dinheiro, então nunca ponto flutuante. Cobre até 9.999.999.999,99.
- **Alternativas descartadas**: ponto flutuante (impreciso para dinheiro).
- **Pendente de revisão humana**: sim, a precisão é regra de negócio.

### `criado_em` é `TIMESTAMP NOT NULL`, em UTC, sem `DEFAULT`
- **Onde**: `db/migrations/0001_criar_vendas.sql`
- **Motivo**: não depender do fuso do servidor. A aplicação preenche o valor; a convenção UTC está em comentário no SQL.
- **Alternativas descartadas**: `DEFAULT CURRENT_TIMESTAMP`, `TIMESTAMPTZ` (dependem de engine).
- **Pendente de revisão humana**: sim.

### Nomes de restrição e índice: `pk_vendas` e `ix_vendas_criado_em`
- **Onde**: `db/migrations/0001_criar_vendas.sql`
- **Motivo**: snake_case com prefixo, no mesmo estilo dos nomes do card. Não há convenção anterior no repositório.
- **Alternativas descartadas**: não registrado no plano.
- **Pendente de revisão humana**: sim, a convenção de nomes do banco.

### Sem chave estrangeira, sem `UNIQUE`, todas as colunas `NOT NULL`
- **Onde**: `db/migrations/0001_criar_vendas.sql`
- **Motivo**: o card não cita tabela de produtos nem campo opcional; várias vendas podem ter o mesmo produto.
- **Alternativas descartadas**: não registrado no plano.
- **Pendente de revisão humana**: não.

### Arquivo único `0001_criar_vendas.sql`, reversão em comentário
- **Onde**: `db/migrations/0001_criar_vendas.sql:1-3`
- **Motivo**: o nome vem do card. A reversão (`DROP INDEX ix_vendas_criado_em; DROP TABLE vendas;`) fica no topo do arquivo.
- **Alternativas descartadas**: par `.up.sql`/`.down.sql` do golang-migrate.
- **Pendente de revisão humana**: sim. Um migrator futuro pode exigir renomear o arquivo antes da primeira execução.

### Teste estático com texto normalizado
- **Onde**: `migrations_test.go` (`normalizarSQL`, `contemSQL`)
- **Motivo**: o card proíbe executar a migration. O teste usa só `os`, `strings` e `testing`, como `calc_test.go`. A normalização ignora caixa, quebras de linha e espaços em volta de parênteses.
- **Alternativas descartadas**: teste de integração com banco (sem engine definida).
- **Pendente de revisão humana**: não. O teste não valida se o SQL é válido.

## Premissas
- Sem engine definida, o SQL é portátil.
- Nenhuma coluna é opcional.
- O teste lê o caminho relativo `db/migrations/0001_criar_vendas.sql`; `go test` roda na raiz do pacote.
- Tipo de aplicação incerto: foi escolhida a opção conservadora (API transacional).
- Nenhuma dependência nova: `go.mod` e `go.sum` não mudam.

## Fora de escopo
- Executar a migration, driver de banco, `database/sql` e ferramenta de migration: o card proíbe executar e a engine não foi escolhida.
- Pendências humanas: engine de banco, convenção de nomes (para registrar em CLAUDE.md), geração do `id`, ferramenta de migration. Risco: HIGH.
