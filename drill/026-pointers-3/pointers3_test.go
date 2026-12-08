package pointers3

import (
	"slices"
	"testing"
)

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

func TestPush(t *testing.T) {
	var s IntStack
	s.Push(10)
	s.Push(20)
	if !slices.Equal(s.items, []int{10, 20}) {
		t.Errorf("after Push(10), Push(20), items = %v, want [10 20]", s.items)
	}
}

func TestPeek(t *testing.T) {
	var s IntStack
	if top, ok := s.Peek(); top != 0 || ok != false {
		t.Fatalf("Peek() on an empty stack = %d, %v, want 0, false", top, ok)
	}
	s.Push(10)
	s.Push(20)
	if top, ok := s.Peek(); top != 20 || ok != true {
		t.Fatalf("Peek() after Push(10), Push(20) = %d, %v, want 20, true", top, ok)
	}
	if top, ok := s.Peek(); top != 20 || ok != true {
		t.Errorf("2nd Peek() in a row = %d, %v, want 20, true (Peek must not remove the top)", top, ok)
	}
	if !slices.Equal(s.items, []int{10, 20}) {
		t.Errorf("after Peek(), items = %v, want [10 20] (Peek must not change the stack)", s.items)
	}
}

func TestPop(t *testing.T) {
	var s IntStack
	s.Push(10)
	s.Push(20)
	if top, ok := s.Pop(); top != 20 || ok != true {
		t.Fatalf("1st Pop() after Push(10), Push(20) = %d, %v, want 20, true", top, ok)
	}
	if top, ok := s.Pop(); top != 10 || ok != true {
		t.Fatalf("2nd Pop() = %d, %v, want 10, true", top, ok)
	}
	if top, ok := s.Pop(); top != 0 || ok != false {
		t.Fatalf("Pop() on an empty stack = %d, %v, want 0, false", top, ok)
	}
	s.Push(7)
	if top, ok := s.Pop(); top != 7 || ok != true {
		t.Errorf("Pop() after emptying and Push(7) = %d, %v, want 7, true", top, ok)
	}
}
