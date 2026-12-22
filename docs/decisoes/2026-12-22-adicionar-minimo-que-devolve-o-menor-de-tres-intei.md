# Adicionar Minimo, que devolve o menor de três inteiros

- Card: adicionar função `Minimo(a, b, c int) int`
- Branch: agent/adicionar-fun-o-minimo-a-b-c-int-int-em-1222192009
- Data: 2026-12-22
- Arquitetura: EXISTING
- Veredito: FAIL (4 de 4 rodadas usadas). A causa da falha não consta no pedido e eu não consegui reproduzi-la aqui. Veja `scripts/gate.sh` para o motivo.

## Problema
O card pedia uma função exportada `Minimo(a, b, c int) int` no pacote `calc`, com testes para o menor no início, no meio e no fim, e para valores iguais.

## Decisões

### `Minimo` usa o `min` nativo do Go
- **Onde**: `calc.go:24`
- **Motivo**: simetria com `Maior`, que usa `max` (`calc.go:21`). O `go.mod` declara Go 1.27.5, e `min` existe desde o Go 1.21.
- **Alternativas descartadas**: comparações com `if` manuais. Não registrado no plano além disso.
- **Pendente de revisão humana**: não. A função é pura e sem regra de negócio.

### Teste table-driven com seis casos, incluindo todos negativos
- **Onde**: `calc_test.go:58-73`
- **Motivo**: segue `TestMaior` (`calc_test.go:41-55`). O caso negativo foi acrescentado para igualar a cobertura de `TestMaior`.
- **Alternativas descartadas**: não registrado no plano.
- **Pendente de revisão humana**: não.

## Premissas
- O nome é `Minimo`, sem acento, como no card.
- "Valores iguais" cobre três iguais e dois iguais que são o menor.
- A função é total para qualquer `int`; não há erro nem tratamento de overflow.
- `Soma`, `Divide` e `Maior` não foram alterados (o diff só toca `calc.go` e `calc_test.go`).
- Não consegui rodar `go test` neste ambiente, então não sei dizer qual etapa do gate falhou.

## Fora de escopo
Nada além do card. Não há mudança em API existente.
