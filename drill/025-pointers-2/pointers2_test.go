package pointers2

import "testing"

func TestAbs(t *testing.T) {
	if got := Abs(-7); got != 7 {
		t.Errorf("Abs(-7) = %d, want 7", got)
	}
	if got := Abs(3); got != 3 {
		t.Errorf("Abs(3) = %d, want 3", got)
	}
	if got := Abs(0); got != 0 {
		t.Errorf("Abs(0) = %d, want 0", got)
	}
}

func TestMakeAbs(t *testing.T) {
	x := -7
	MakeAbs(&x)
	if x != 7 {
		t.Errorf("after MakeAbs(&x) with x = -7, x = %d, want 7", x)
	}
	y := 3
	MakeAbs(&y)
	if y != 3 {
		t.Errorf("after MakeAbs(&y) with y = 3, y = %d, want 3", y)
	}
}
