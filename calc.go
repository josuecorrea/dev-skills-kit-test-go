package calc

import (
	"errors"
	"os"
)

// ErrDivisaoPorZero é devolvido por Divide quando o divisor é zero.
var ErrDivisaoPorZero = errors.New("divisão por zero")

// ErrChaveAPIAusente é devolvido por ChaveAPI quando CALC_API_KEY está ausente ou vazia.
var ErrChaveAPIAusente = errors.New("variável de ambiente CALC_API_KEY ausente ou vazia")

const envChaveAPI = "CALC_API_KEY"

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

// ChaveAPI devolve a chave de API lida da variável de ambiente CALC_API_KEY.
// Devolve ErrChaveAPIAusente quando a variável está ausente ou vazia.
func ChaveAPI() (string, error) {
	v, ok := os.LookupEnv(envChaveAPI)
	if !ok || v == "" {
		return "", ErrChaveAPIAusente
	}
	return v, nil
}
