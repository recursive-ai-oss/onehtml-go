package atom

import "testing"

func TestLookup(t *testing.T) {
	for i := 1; i < Count; i++ {
		name := names[i]
		if got := Lookup([]byte(name)); got != Atom(i) {
			t.Errorf("Lookup(%q) = %d, want %d", name, got, i)
		}
		if got := LookupString(name); got != Atom(i) {
			t.Errorf("LookupString(%q) = %d, want %d", name, got, i)
		}
		// Neighbouring strings are not atoms.
		for _, miss := range []string{name + "x", name[:len(name)-1] + "~", "x" + name} {
			if got := LookupString(miss); got != 0 {
				if names[got] != miss {
					t.Errorf("LookupString(%q) = %q", miss, names[got])
				}
			}
		}
	}
	for _, miss := range []string{"", "nonesuch", "DIV"} {
		if Lookup([]byte(miss)) != 0 || LookupString(miss) != 0 {
			t.Errorf("%q is not an atom", miss)
		}
	}
}
