# calc (raiz do módulo)

Pacote Go `calc` com operações aritméticas simples. Tem `Soma`, `Divide`, `Maior` e `Minimo`. `Maior` devolve o maior de três inteiros e `Minimo` devolve o menor. `Divide` devolve erro quando o divisor é zero, em vez de gerar panic.

## Arquivos
- `calc.go`: `Soma`, `Divide`, `Maior`, `Minimo` e o erro `ErrDivisaoPorZero`.
- `calc_test.go`: testes do pacote.

## Testes
- `TestSoma`: verifica que 2 + 3 dá 5.
- `TestDivide`: verifica a divisão normal (10/2 = 5), o truncamento (7/2 = 3) e um caso negativo (-9/3 = -3), sem erro.
- `TestDividePorZero`: verifica que dividir por zero devolve `ErrDivisaoPorZero` (checado com `errors.Is`) e resultado 0.
- `TestMaior`: verifica que `Maior` acha o maior quando ele está no início, no meio ou no fim, com três valores iguais, com dois iguais sendo o maior e com todos negativos.
- `TestMinimo`: verifica que `Minimo` acha o menor quando ele está no início, no meio ou no fim, com três valores iguais, com dois iguais sendo o menor e com todos negativos.

## Como rodar os testes
`go test ./...`

O gate completo é `scripts/gate.sh`.

## Estado atual
A entrega de `Minimo` terminou com veredito FAIL após 4 rodadas. O código de `Minimo` e o `TestMinimo` estão no lugar e parecem corretos na leitura, mas não consegui rodar os testes aqui. Não sei qual teste ou etapa do gate falhou; confira a saída de `scripts/gate.sh`. Não considere a entrega pronta.

## Decisões desta pasta
- `Minimo` usa o `min` nativo do Go: [decisões](docs/decisoes/2026-12-22-adicionar-minimo-que-devolve-o-menor-de-tres-intei.md).
- Erro sentinela `ErrDivisaoPorZero` para a divisão por zero, divisão inteira com truncamento: [decisões](docs/decisoes/2026-12-22-adicionar-divide-com-erro-para-divisao-por-zero.md).
- `Maior` usa o `max` nativo do Go: [decisões](docs/decisoes/2026-12-22-adicionar-maior-que-devolve-o-maior-de-tres-inteir.md).
