# Adicionar Maior, que devolve o maior de três inteiros

- Card: Adicionar função `Maior(a, b, c int) int` em `calc`
- Branch: agent/adicionar-fun-o-maior-a-b-c-int-int-em-c-1222185425
- Data: 2026-12-22
- Arquitetura: EXISTING
- Veredito: PASS (rodadas: 1/4)

## Problema
O card pedia uma função `Maior` que recebe três inteiros e devolve o maior. Os testes deveriam cobrir o maior no início, no meio e no fim, e valores iguais.

## Decisões

### Usar a função nativa `max` em vez de comparações explícitas
- **Onde**: `calc.go:19-20`
- **Motivo**: mantém o estilo de uma linha de `Soma` (`calc.go:8-9`). O `go.mod` declara Go 1.27.5, e `max` existe desde o Go 1.21.
- **Alternativas descartadas**: comparações com `if`. O plano as cita como saída caso o toolchain do gate seja mais antigo. O comportamento seria o mesmo.
- **Pendente de revisão humana**: não. É um detalhe de implementação, sem efeito no contrato.

### Cobrir valores iguais e negativos nos testes
- **Onde**: `calc_test.go` (`TestMaior`)
- **Motivo**: "valores iguais" no card era ambíguo. Foram testados três iguais (4, 4, 4) e dois iguais sendo o maior (7, 7, 2). O caso com todos negativos mostra que a função não usa zero como piso. Segue o padrão de tabela de `TestDivide` (`calc_test.go:14-29`).
- **Alternativas descartadas**: não registrado no plano.
- **Pendente de revisão humana**: não.

## Premissas
- `max` nativo é aceito (Go 1.21 ou mais novo).
- "Valores iguais" significa três iguais e dois iguais sendo o maior.
- A função não tem casos de erro e não altera nenhuma função existente.
- README e `docs/decisoes/` ficam com o documenter.

## Fora de escopo
Nenhuma mudança em `Soma`, `Divide` ou nos testes que já existiam.
