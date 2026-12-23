# calc (raiz do módulo)

Pacote Go `calc` com operações aritméticas simples. Tem `Soma`, `Divide`, `Maior`, `Minimo` e `ChaveAPI`. `Maior` devolve o maior de três inteiros e `Minimo` o menor. `Divide` devolve erro quando o divisor é zero, em vez de gerar panic. `ChaveAPI` devolve a chave lida da variável de ambiente `CALC_API_KEY`, ou erro se ela estiver ausente ou vazia.

## Arquivos
- `calc.go`: `Soma`, `Divide`, `Maior`, `Minimo`, `ChaveAPI` e os erros `ErrDivisaoPorZero` e `ErrChaveAPIAusente`.
- `calc_test.go`: testes do pacote.
- `migrations_test.go`: testes que leem `db/migrations/0001_criar_vendas.sql` e `0002_vendas_timestamptz.sql` como texto, sem executá-los.

## Testes
- `TestSoma`: verifica que 2 + 3 dá 5.
- `TestDivide`: verifica a divisão normal (10/2 = 5), o truncamento (7/2 = 3) e um caso negativo (-9/3 = -3), sem erro.
- `TestDividePorZero`: verifica que dividir por zero devolve `ErrDivisaoPorZero` (checado com `errors.Is`) e resultado 0.
- `TestMaior`: verifica que `Maior` acha o maior quando ele está no início, no meio ou no fim, com três valores iguais, com dois iguais sendo o maior e com todos negativos.
- `TestMinimo`: verifica que `Minimo` acha o menor no início, no meio ou no fim, com três iguais, com dois iguais sendo o menor, com todos negativos e com os extremos de `int`.
- `TestChaveAPIPresente`: verifica que, com `CALC_API_KEY` definida com um valor fictício, `ChaveAPI` devolve esse valor sem erro.
- `TestChaveAPIVazia`: verifica que, com a variável vazia, `ChaveAPI` devolve `""` e `ErrChaveAPIAusente`, e que a mensagem do erro é a fixa.
- `TestChaveAPIAusente`: verifica que, com a variável removida do ambiente, `ChaveAPI` devolve `""` e `ErrChaveAPIAusente`.

Testes de `migrations_test.go`:
- `TestMigrationVendasCriaTabela`: verifica que a migration cria a tabela `vendas` com as quatro colunas, todas `NOT NULL`, e `valor` como `DECIMAL(12,2)`.
- `TestMigrationVendasTemChavePrimaria`: verifica que `id` é declarado como chave primária.
- `TestMigrationVendasTemIndiceCriadoEm`: verifica que existe o índice `ix_vendas_criado_em` sobre `criado_em`.
- `TestMigrationVendasTimestamptzExiste`: verifica que o arquivo da 0002 existe e não está vazio.
- `TestMigrationVendasTimestamptzAlteraCriadoEm`: verifica que a 0002 muda `criado_em` para `TIMESTAMPTZ` lendo os valores como UTC.
- `TestMigrationVendasTimestamptzNaoRemoveDados`: verifica que a 0002 não tem `drop table` nem `drop column`.
- `TestContemSQLSemTimestamptz`: verifica que o verificador acusa ausência quando o SQL muda para `TIMESTAMP` sem fuso.
- `TestContemSQLSemIndice`: verifica que o verificador acusa ausência quando o SQL não tem o índice.
- `TestContemSQLIgnoraFormatacao`: verifica que o verificador ignora maiúsculas, quebras de linha e espaços extras.

## Como rodar os testes
`go test ./...`

O gate completo é `scripts/gate.sh`.

## Decisões desta pasta
- Erro sentinela `ErrDivisaoPorZero` para a divisão por zero, divisão inteira com truncamento: [decisões](docs/decisoes/2026-12-22-adicionar-divide-com-erro-para-divisao-por-zero.md).
- `Maior` usa o `max` nativo do Go: [decisões](docs/decisoes/2026-12-22-adicionar-maior-que-devolve-o-maior-de-tres-inteir.md).
- `Minimo` usa o `min` nativo do Go: [decisões](docs/decisoes/2026-12-22-adicionar-minimo-que-devolve-o-menor-de-tres-intei.md).
- `ChaveAPI` lê `CALC_API_KEY`, usa um só erro para ausente e vazia e não expõe o valor em erros ou testes: [decisões](docs/decisoes/2026-12-22-adicionar-chaveapi-lendo-calc-api-key-do-ambiente.md). Variável descrita em [configuração](docs/configuracao.md).
- Testes da migration 0002 (PostgreSQL, escolhida pelo humano), sem executar SQL: [decisões](docs/decisoes/2026-12-23-adicionar-migration-0002-que-muda-vendas-criado-em.md).
- Testes estáticos da migration `vendas`, sem executar SQL: [decisões](docs/decisoes/2026-12-23-adicionar-migration-que-cria-a-tabela-vendas-com-i.md).
