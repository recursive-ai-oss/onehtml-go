// Package atom interns the element and attribute names the parser compares
// against, so that hot paths compare integers rather than strings.
package atom

//go:generate go run gen/main.go

// Atom identifies an interned name. The zero Atom is no name.
type Atom uint32

var byName = func() map[string]Atom {
	m := make(map[string]Atom, Count)
	for i := 1; i < Count; i++ {
		m[names[i]] = Atom(i)
	}
	return m
}()

// Lookup returns the static atom for name, or zero if it has none. Matching
// is exact: callers fold ASCII case first where the standard asks for it.
func Lookup(name []byte) Atom { return byName[string(name)] }

// LookupString is Lookup for a string.
func LookupString(name string) Atom { return byName[name] }

// String returns the name of a static atom, and "" for any other value.
func (a Atom) String() string {
	if a < Count {
		return names[a]
	}
	return ""
}
