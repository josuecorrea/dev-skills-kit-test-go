package calc

import (
	"errors"
	"testing"
)

func TestSoma(t *testing.T) {
	if Soma(2, 3) != 5 {
		t.Fatal("Soma(2, 3) deveria dar 5")
	}
}

func TestDivide(t *testing.T) {
	casos := []struct{ a, b, want int }{
		{10, 2, 5},
		{7, 2, 3},
		{-9, 3, -3},
	}
	for _, c := range casos {
		got, err := Divide(c.a, c.b)
		if err != nil {
			t.Fatalf("Divide(%d, %d) não deveria dar erro, deu %v", c.a, c.b, err)
		}
		if got != c.want {
			t.Fatalf("Divide(%d, %d) deveria dar %d, deu %d", c.a, c.b, c.want, got)
		}
	}
}

func TestDividePorZero(t *testing.T) {
	got, err := Divide(5, 0)
	if !errors.Is(err, ErrDivisaoPorZero) {
		t.Fatalf("Divide(5, 0) deveria dar ErrDivisaoPorZero, deu %v", err)
	}
	if got != 0 {
		t.Fatalf("Divide(5, 0) deveria dar 0, deu %d", got)
	}
}
