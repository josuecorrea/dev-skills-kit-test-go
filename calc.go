package calc

import "errors"

// ErrDivisaoPorZero é devolvido por Divide quando o divisor é zero.
var ErrDivisaoPorZero = errors.New("divisão por zero")

// Soma devolve a soma de a e b.
func Soma(a, b int) int { return a + b }

// Divide devolve o quociente inteiro de a por b.
// Devolve ErrDivisaoPorZero quando b é zero.
func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, ErrDivisaoPorZero
	}
	return a / b, nil
}

// Maior devolve o maior entre a, b e c.
func Maior(a, b, c int) int { return max(a, b, c) }

// Minimo devolve o menor entre a, b e c.
func Minimo(a, b, c int) int { return min(a, b, c) }
