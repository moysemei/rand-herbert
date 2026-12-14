package pointers3

import "testing"

func TestNegate(t *testing.T) {
	if got := Negate(5); got != -5 {
		t.Errorf("Negate(5) = %d, want -5", got)
	}
	if got := Negate(-3); got != 3 {
		t.Errorf("Negate(-3) = %d, want 3", got)
	}
	if got := Negate(0); got != 0 {
		t.Errorf("Negate(0) = %d, want 0", got)
	}
}

func TestNegateInPlace(t *testing.T) {
	x := 5
	NegateInPlace(&x)
	if x != -5 {
		t.Errorf("after NegateInPlace(&x) with x = 5, x = %d, want -5", x)
	}
	y := -8
	NegateInPlace(&y)
	if y != 8 {
		t.Errorf("after NegateInPlace(&y) with y = -8, y = %d, want 8", y)
	}
}
