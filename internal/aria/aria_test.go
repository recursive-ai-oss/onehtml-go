package aria

import (
	"slices"
	"testing"
)

func TestLookups(t *testing.T) {
	r, ok := LookupRole("BUTTON")
	if !ok || r.Name != "button" || r.Abstract || !r.NameFrom("contents") || !r.ChildrenPresentational {
		t.Errorf("button: %+v, %v", r, ok)
	}
	if r, ok := LookupRole("widget"); !ok || !r.Abstract {
		t.Errorf("widget should be an abstract role: %+v", r)
	}
	if _, ok := LookupRole("nosuchrole"); ok {
		t.Error("found a role that does not exist")
	}
	p, ok := LookupProperty("ARIA-Checked")
	if !ok || !p.IsState || p.Type != "tristate" {
		t.Errorf("aria-checked: %+v", p)
	}
	if p, _ := LookupProperty("aria-live"); !slices.Equal(p.Tokens, []string{"assertive", "off", "polite"}) {
		t.Errorf("aria-live tokens: %v", p.Tokens)
	}
}

func TestOwnedClosure(t *testing.T) {
	got := OwnedClosure("table")
	for _, want := range []string{"row", "rowgroup", "cell", "columnheader"} {
		if !slices.Contains(got, want) {
			t.Errorf("closure of table lacks %s: %v", want, got)
		}
	}
	if !slices.IsSorted(got) {
		t.Errorf("closure is not sorted: %v", got)
	}
	if OwnedClosure("nosuchrole") != nil {
		t.Error("closure of an unknown role")
	}
}

func TestSorted(t *testing.T) {
	var names []string
	for _, r := range Roles() {
		names = append(names, r.Name)
	}
	if !slices.IsSorted(names) || len(names) < 140 {
		t.Errorf("roles: %d, sorted %v", len(names), slices.IsSorted(names))
	}
}
