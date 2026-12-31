package mathutil

import "testing"

func TestDivide(t *testing.T) {
	got := Divide(6, 2)
	if got != 3 {
		t.Fatalf("Divide(6, 2) = %v, want 3", got)
	}
}
