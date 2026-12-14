//go:build extra

// The extras of drill 026 (the stack). Run with: go test -v -tags extra
package pointers3

import (
	"slices"
	"testing"
)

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
