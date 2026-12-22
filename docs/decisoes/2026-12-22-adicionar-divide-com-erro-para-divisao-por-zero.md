# Adicionar Divide com erro para divisão por zero

- Card: adicionar função `Divide(a, b int) (int, error)`
- Branch: agent/adicionar-fun-o-divide-a-b-int-int-error-1222184522
- Data: 2026-12-22
- Arquitetura: EXISTING
- Veredito: PASS (rodada 1 de 4)

## Problema
O card pedia uma função `Divide` que devolve o quociente inteiro e um erro. Quando o divisor é zero, ela deve devolver erro e não gerar panic.

## Decisões

### Expor o erro como variável sentinela `ErrDivisaoPorZero`
- **Onde**: `calc.go:5-6`
- **Motivo**: é o idioma da biblioteca padrão Go e permite `errors.Is`. O repositório ainda não tinha erros como precedente.
- **Alternativas descartadas**: não registrado no plano.
- **Pendente de revisão humana**: sim. É parte do contrato público do pacote, e o texto da mensagem ("divisão por zero") não foi fixado pelo card.

### Devolver 0 com o erro e usar a divisão inteira nativa do Go
- **Onde**: `calc.go:10-17`
- **Motivo**: `0` é o zero value idiomático. `a / b` trunca em direção a zero, e o card não pede outro arredondamento.
- **Alternativas descartadas**: não registrado no plano.
- **Pendente de revisão humana**: sim, o truncamento é regra de negócio.

### Testar o erro com `errors.Is`, não pela string
- **Onde**: `calc_test.go:32-39`
- **Motivo**: o texto da mensagem pode mudar sem quebrar quem chama.
- **Alternativas descartadas**: comparar a string da mensagem (não registrado no plano).
- **Pendente de revisão humana**: não.

## Premissas
- Divisão inteira nativa do Go: `7/2 == 3`, `-7/2 == -3`.
- Com `b == 0`, o valor devolvido é `0`.
- Mensagem do erro em minúsculas e sem pontuação final, pela convenção Go.
- `math.MinInt / -1` (overflow com wrap-around) não recebe tratamento especial.
- `Soma` e `TestSoma` não mudam.

## Fora de escopo
- Tratamento de overflow em `math.MinInt / -1`: o card não pede.
- Alterações em `go.mod`.
