# calc (raiz do módulo)

Pacote Go `calc` com operações aritméticas simples. Tem `Soma` e `Divide`. `Divide` devolve erro quando o divisor é zero, em vez de gerar panic.

## Arquivos
- `calc.go`: `Soma`, `Divide` e o erro `ErrDivisaoPorZero`.
- `calc_test.go`: testes do pacote.

## Testes
- `TestSoma`: verifica que 2 + 3 dá 5.
- `TestDivide`: verifica a divisão normal (10/2 = 5), o truncamento (7/2 = 3) e um caso negativo (-9/3 = -3), sem erro.
- `TestDividePorZero`: verifica que dividir por zero devolve `ErrDivisaoPorZero` (checado com `errors.Is`) e resultado 0.

## Como rodar os testes
`go test ./...`

O gate completo é `scripts/gate.sh`.

## Decisões desta pasta
- Erro sentinela `ErrDivisaoPorZero` para a divisão por zero, divisão inteira com truncamento: [decisões](docs/decisoes/2026-12-22-adicionar-divide-com-erro-para-divisao-por-zero.md).
