package redo

import "testing"

func TestFindByOwner(t *testing.T) {
	accs := []Account{{Owner: "Ana", Balance: 100}, {Owner: "Bia", Balance: 50}}
	p := FindByOwner(accs, "Bia")
	if p == nil {
		t.Fatalf("FindByOwner(accs, %q) = nil, want a pointer to Bia's account", "Bia")
	}
	if *p != (Account{Owner: "Bia", Balance: 50}) {
		t.Fatalf("FindByOwner(accs, %q) points to %+v, want {Owner:Bia Balance:50}", "Bia", *p)
	}
	p.Balance += 5
	if accs[1].Balance != 55 {
		t.Errorf("after p.Balance += 5, accs[1].Balance = %d, want 55 (p must point into the slice, not to a copy)", accs[1].Balance)
	}
	if got := FindByOwner(accs, "Caio"); got != nil {
		t.Errorf("FindByOwner(accs, %q) = %+v, want nil", "Caio", *got)
	}
	if got := FindByOwner([]Account{}, "Ana"); got != nil {
		t.Errorf("FindByOwner([], %q) = %+v, want nil", "Ana", *got)
	}
}
