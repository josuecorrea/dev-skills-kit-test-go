# Adicionar Minimo, que devolve o menor de três inteiros

- Card: Adicionar função `Minimo(a, b, c int) int` em `calc`
- Branch: agent/adicionar-fun-o-minimo-a-b-c-int-int-em-1222193141
- Data: 2026-12-22
- Arquitetura: EXISTING
- Veredito: PASS (rodadas: 1/4)

## Problema
O card pedia uma função `Minimo` que recebe três inteiros e devolve o menor. Os testes deveriam cobrir o menor no início, no meio e no fim, e valores iguais.

## Decisões

### Usar a função nativa `min`, espelhando `Maior`
- **Onde**: `calc.go` (função `Minimo`, logo após `Maior`)
- **Motivo**: `Maior` já usa `max` em uma linha (`calc.go:20-21`). O `go.mod` declara Go 1.27.5 e `min` existe desde o Go 1.21.
- **Alternativas descartadas**: comparações com `if`. Não registrado no plano além disso.
- **Pendente de revisão humana**: não. É detalhe de implementação, sem efeito no contrato.

### Nome `Minimo` sem acento
- **Onde**: `calc.go`
- **Motivo**: acompanha o padrão de nomes do repositório (`Maior`, `Divide`). Identificadores com acento são legais em Go, mas fogem do padrão.
- **Alternativas descartadas**: `Mínimo`.
- **Pendente de revisão humana**: não.

### Casos de borda nos testes, em vez de caso de erro
- **Onde**: `calc_test.go` (`TestMinimo`)
- **Motivo**: a função devolve só `int`, sem erro. Entram dois iguais sendo o menor, todos negativos e os extremos `math.MaxInt`/`math.MinInt`, como em `TestMaior`.
- **Alternativas descartadas**: não registrado no plano.
- **Pendente de revisão humana**: não.

## Premissas
- O nome é exatamente `Minimo`, sem acento.
- A implementação usa o builtin `min`, como `Maior` usa `max`.
- A função não tem caminho de erro: o card define retorno `int` puro.
- Funções e testes existentes não mudam.

## Fora de escopo
Nada além do card. Nenhuma função ou teste existente foi alterado.
