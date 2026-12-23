package calc

import (
	"errors"
	"math"
	"os"
	"testing"
)

func TestChaveAPIPresente(t *testing.T) {
	const valorFicticio = "valor-ficticio-de-teste"
	t.Setenv("CALC_API_KEY", valorFicticio)
	got, err := ChaveAPI()
	if err != nil {
		t.Fatalf("ChaveAPI() não deveria dar erro, deu %v", err)
	}
	if got != valorFicticio {
		t.Fatal("ChaveAPI() deveria devolver o valor configurado")
	}
}

func TestChaveAPIVazia(t *testing.T) {
	t.Setenv("CALC_API_KEY", "")
	got, err := ChaveAPI()
	if !errors.Is(err, ErrChaveAPIAusente) {
		t.Fatalf("ChaveAPI() deveria dar ErrChaveAPIAusente, deu %v", err)
	}
	if got != "" {
		t.Fatal("ChaveAPI() deveria devolver string vazia com erro")
	}
	if err.Error() != "variável de ambiente CALC_API_KEY ausente ou vazia" {
		t.Fatalf("mensagem de erro inesperada: %v", err)
	}
}

func TestChaveAPIAusente(t *testing.T) {
	t.Setenv("CALC_API_KEY", "")
	if err := os.Unsetenv("CALC_API_KEY"); err != nil {
		t.Fatalf("falha ao remover CALC_API_KEY: %v", err)
	}
	got, err := ChaveAPI()
	if !errors.Is(err, ErrChaveAPIAusente) {
		t.Fatalf("ChaveAPI() deveria dar ErrChaveAPIAusente, deu %v", err)
	}
	if got != "" {
		t.Fatal("ChaveAPI() deveria devolver string vazia com erro")
	}
}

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

func TestMaior(t *testing.T) {
	casos := []struct{ a, b, c, want int }{
		{9, 3, 5, 9},
		{3, 9, 5, 9},
		{3, 5, 9, 9},
		{4, 4, 4, 4},
		{7, 7, 2, 7},
		{-5, -1, -3, -1},
	}
	for _, c := range casos {
		got := Maior(c.a, c.b, c.c)
		if got != c.want {
			t.Fatalf("Maior(%d, %d, %d) deveria dar %d, deu %d", c.a, c.b, c.c, c.want, got)
		}
	}
}

func TestMinimo(t *testing.T) {
	casos := []struct{ a, b, c, want int }{
		{1, 5, 9, 1},
		{5, 1, 9, 1},
		{5, 9, 1, 1},
		{4, 4, 4, 4},
		{2, 2, 7, 2},
		{-5, -1, -3, -5},
		{math.MaxInt, 0, math.MinInt, math.MinInt},
	}
	for _, c := range casos {
		got := Minimo(c.a, c.b, c.c)
		if got != c.want {
			t.Fatalf("Minimo(%d, %d, %d) deveria dar %d, deu %d", c.a, c.b, c.c, c.want, got)
		}
	}
}
