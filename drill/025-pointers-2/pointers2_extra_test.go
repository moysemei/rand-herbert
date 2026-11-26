//go:build extra

// The extras of drill 025 (the stack and IsBalanced). Run with: go test -v -tags extra
package pointers2

import "testing"

func TestIsBalanced(t *testing.T) {
	if got := IsBalanced("([]{})"); got != true {
		t.Errorf("IsBalanced(%q) = %v, want true", "([]{})", got)
	}
	if got := IsBalanced("a(b)c"); got != true {
		t.Errorf("IsBalanced(%q) = %v, want true (other characters are ignored)", "a(b)c", got)
	}
	if got := IsBalanced("([)]"); got != false {
		t.Errorf("IsBalanced(%q) = %v, want false (the ) closes before the ])", "([)]", got)
	}
	if got := IsBalanced("(("); got != false {
		t.Errorf("IsBalanced(%q) = %v, want false (left open)", "((", got)
	}
	if got := IsBalanced("())"); got != false {
		t.Errorf("IsBalanced(%q) = %v, want false (closed without opening)", "())", got)
	}
	if got := IsBalanced("}"); got != false {
		t.Errorf("IsBalanced(%q) = %v, want false", "}", got)
	}
	if got := IsBalanced(""); got != true {
		t.Errorf("IsBalanced(%q) = %v, want true", "", got)
	}
}

func TestPush(t *testing.T) {
	var s Stack
	s.Push('a')
	s.Push('b')
	if len(s.items) != 2 || s.items[1] != 'b' {
		t.Errorf("after Push('a'), Push('b'), items = %q, want ['a' 'b']", s.items)
	}
}

func TestPop(t *testing.T) {
	var s Stack
	s.Push('(')
	s.Push('[')
	if r, ok := s.Pop(); r != '[' || ok != true {
		t.Fatalf("1st Pop() after Push('('), Push('[') = %q, %v, want '[', true", r, ok)
	}
	if r, ok := s.Pop(); r != '(' || ok != true {
		t.Fatalf("2nd Pop() = %q, %v, want '(', true", r, ok)
	}
	if r, ok := s.Pop(); r != 0 || ok != false {
		t.Fatalf("Pop() on an empty stack = %q, %v, want 0, false", r, ok)
	}
	s.Push('x')
	if r, ok := s.Pop(); r != 'x' || ok != true {
		t.Errorf("Pop() after emptying and Push('x') = %q, %v, want 'x', true", r, ok)
	}
}
