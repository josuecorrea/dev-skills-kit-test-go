# Adicionar ChaveAPI, que lê CALC_API_KEY do ambiente

- Card: adicionar função ChaveAPI() (string, error) em calc
- Branch: agent/adicionar-fun-o-chaveapi-string-error-em-1222213616
- Data: 2026-12-22
- Arquitetura: EXISTING
- Veredito: PASS (rodadas: 1/4). Risco HIGH: revisão humana antes do merge.

## Problema
O card pedia uma função `ChaveAPI` que devolve a chave de API lida da variável de ambiente `CALC_API_KEY`. Se a variável faltar ou estiver vazia, devolve erro. O valor da chave nunca pode aparecer em erro, log ou teste.

## Decisões

### Ausente e vazia devolvem o mesmo erro sentinela `ErrChaveAPIAusente`
- **Onde**: `calc.go` (`ErrChaveAPIAusente`, `ChaveAPI`)
- **Motivo**: o card não pede dois erros. Segue o padrão de `ErrDivisaoPorZero` (`calc.go:5-6`), com valor `""` junto do erro, como `Divide`.
- **Alternativas descartadas**: dois erros distintos (ausente e vazia); o card não pede.
- **Pendente de revisão humana**: não.

### Mensagem de erro fixa, sem o valor da variável
- **Onde**: `calc.go` (`ErrChaveAPIAusente`); `calc_test.go` (`TestChaveAPIVazia`)
- **Motivo**: evitar vazamento de segredo. A mensagem cita só o nome da variável.
- **Alternativas descartadas**: não registrado no plano.
- **Pendente de revisão humana**: sim, por envolver segredo.

### "Vazia" é só a string `""`; espaços são aceitos
- **Onde**: `calc.go` (`ChaveAPI`)
- **Motivo**: leitura mais literal do card; muda menos coisa.
- **Alternativas descartadas**: `strings.TrimSpace` para rejeitar valores só com espaços. Pode virar outro card.
- **Pendente de revisão humana**: sim, é regra de negócio.

### Sem cache: cada chamada lê o ambiente
- **Onde**: `calc.go` (`ChaveAPI`)
- **Motivo**: sem estado global; testes isolados com `t.Setenv`.
- **Alternativas descartadas**: não registrado no plano.
- **Pendente de revisão humana**: não.

### Testes usam valor fictício e não imprimem o valor devolvido
- **Onde**: `calc_test.go` (`TestChaveAPIPresente`, `TestChaveAPIVazia`, `TestChaveAPIAusente`)
- **Motivo**: o valor devolvido não vai para o log do CI. Os testes não usam `t.Parallel()`, porque `t.Setenv` não permite.
- **Alternativas descartadas**: não registrado no plano.
- **Pendente de revisão humana**: não.

## Premissas
- "Vazia" é exatamente `""`; um valor só com espaços é devolvido como está.
- Ausente e vazia dão o mesmo erro, com mensagem fixa.
- Com erro, a função devolve `""` e o erro.
- Não há log no pacote, e a função não loga nada.
- "A chave nunca aparece em teste" quer dizer que nenhuma chave real entra no código. O teste usa `valor-ficticio-de-teste`.
- Para o caso ausente, o teste chama `t.Setenv` com `""` para registrar a restauração e depois `os.Unsetenv`.

## Fora de escopo
- Autenticação: não existe no repositório e o card não pede.
- Rejeitar valor só com espaços (possível card futuro).
- HUMANO: definir onde o valor real de `CALC_API_KEY` fica em cada ambiente (arquivo local fora do git, gerenciador de segredos ou secrets do CI). O CLAUDE.md não define.
