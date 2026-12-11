package style

import "testing"

// The hashed lookup answers exactly as the binary search over the table does,
// for every name, an unknown spelling and the aliases.
func TestLookupEqualsSearch(t *testing.T) {
	for i := range propTable {
		n := propTable[i].name
		wp, wok := lookupSearch(n)
		if p, ok := Lookup(n); p != wp || ok != wok {
			t.Errorf("%s: %d,%v want %d,%v", n, p, ok, wp, wok)
		}
		if p, ok := Lookup("X" + n); ok || p != 0 {
			t.Errorf("X%s found", n)
		}
	}
	for _, n := range []string{"-webkit-user-select", "-WEBKIT-User-Select", "COLOR", "", "nope"} {
		wp, wok := lookupSearch(asciiLower(n))
		if p, ok := Lookup(n); p != wp || ok != wok {
			t.Errorf("%q: %d,%v want %d,%v", n, p, ok, wp, wok)
		}
	}
}
