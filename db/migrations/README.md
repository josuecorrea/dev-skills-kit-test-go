# db/migrations

Esta pasta guarda as migrations SQL do banco. Hoje tem uma só, que cria a tabela `vendas` com índice em `criado_em`. Ela não é executada por nenhum comando do repositório. A engine de banco ainda não foi escolhida.

## Arquivos
- `0001_criar_vendas.sql`: cria `vendas` (`id`, `produto`, `valor`, `criado_em`, todas `NOT NULL`), a chave primária `pk_vendas` em `id` e o índice `ix_vendas_criado_em`. A reversão manual está em comentário no topo.

## Testes
Os testes ficam na raiz, em `migrations_test.go` (ver [README da raiz](../../README.md)). Eles só leem o texto do arquivo; não executam SQL.

## Como rodar os testes
`go test ./...` (ou `scripts/gate.sh`)

## Decisões desta pasta
- Tipos ANSI, `id` sem geração automática, `DECIMAL(12,2)` para valor, `criado_em` em UTC e nomes das restrições: [decisões](../../docs/decisoes/2026-12-23-adicionar-migration-que-cria-a-tabela-vendas-com-i.md).
- Depois do merge este arquivo não pode ser editado; ajustes viram `0002_...`.
