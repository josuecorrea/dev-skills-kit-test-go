package calc

import "testing"

func TestSoma(t *testing.T) {
	if Soma(2, 3) != 5 {
		t.Fatal("Soma(2, 3) deveria dar 5")
	}
}
