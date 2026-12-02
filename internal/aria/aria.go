// Package aria holds the WAI-ARIA taxonomy: every role, state and property of
// WAI-ARIA 1.3 (Editor's Draft), Digital Publishing WAI-ARIA 1.1 and WAI-ARIA
// Graphics 1.0, with the characteristics the specifications give them. The
// tables are generated from the documents (see gen/).
package aria

//go:generate go run ./gen

// A Role is one WAI-ARIA role.
type Role struct {
	Name                   string
	Module                 string // "ARIA", "DigitalPublishing" or "Graphics"
	Abstract               bool
	Superclasses           []string // direct superclass roles
	RequiredContext        []string // roles one of which must be an ancestor
	RequiredOwned          []string // roles required among the owned elements
	Required               []string // required states and properties
	Supported              []string // own, required and inherited, flattened
	Deprecated             []string // supported attributes deprecated on this role
	Prohibited             []string // attributes the role prohibits
	NameRequired           bool
	ChildrenPresentational bool
	// RequiredWhenFocusable lists the attributes in Required that the role
	// requires only when the element is focusable.
	RequiredWhenFocusable []string
	// ImplicitValues are the values the role gives attributes the author
	// left out, as name/value pairs.
	ImplicitValues [][2]string
	nameFrom       []string
}

// NameFrom reports whether the role's name may come from the given source:
// "author", "contents" or "prohibited".
func (r *Role) NameFrom(source string) bool {
	for _, s := range r.nameFrom {
		if s == source {
			return true
		}
	}
	return false
}

// A Property is one WAI-ARIA state or property.
type Property struct {
	Name       string
	Module     string // as for Role
	IsState    bool
	Type       string // boolean, booleanUndefined, tristate, idref, idrefList, integer, number, string, token, tokenList
	Tokens     []string
	Default    string // the default token or value, when the specification names one
	Global     bool
	Deprecated bool
}

var (
	roleIndex = map[string]*Role{}
	propIndex = map[string]*Property{}
)

func init() {
	for i := range roleTable {
		roleIndex[roleTable[i].Name] = &roleTable[i]
	}
	for i := range propertyTable {
		propIndex[propertyTable[i].Name] = &propertyTable[i]
	}
}

// fold lower-cases ASCII letters only, as role and attribute names are
// compared case-insensitively in the ARIA and HTML specifications.
func fold(s string) string {
	for i := 0; i < len(s); i++ {
		if c := s[i]; 'A' <= c && c <= 'Z' {
			b := []byte(s)
			for j := i; j < len(b); j++ {
				if 'A' <= b[j] && b[j] <= 'Z' {
					b[j] += 'a' - 'A'
				}
			}
			return string(b)
		}
	}
	return s
}

// LookupRole finds a role by name, ignoring ASCII case.
func LookupRole(name string) (*Role, bool) {
	r, ok := roleIndex[fold(name)]
	return r, ok
}

// LookupProperty finds a state or property by name, ignoring ASCII case.
func LookupProperty(name string) (*Property, bool) {
	p, ok := propIndex[fold(name)]
	return p, ok
}

// Roles lists every role, abstract ones included, sorted by name.
func Roles() []*Role {
	out := make([]*Role, len(roleTable))
	for i := range roleTable {
		out[i] = &roleTable[i]
	}
	return out
}

// Properties lists every state and property, sorted by name.
func Properties() []*Property {
	out := make([]*Property, len(propertyTable))
	for i := range propertyTable {
		out[i] = &propertyTable[i]
	}
	return out
}

// OwnedClosure returns the roles reachable from the named role through
// required owned elements, transitively, sorted by name. The role itself is
// included only when its own chain leads back to it.
func OwnedClosure(name string) []string {
	r, ok := LookupRole(name)
	if !ok {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	todo := append([]string(nil), r.RequiredOwned...)
	for len(todo) > 0 {
		n := todo[0]
		todo = todo[1:]
		if seen[n] {
			continue
		}
		seen[n] = true
		out = append(out, n)
		if rr, ok := roleIndex[n]; ok {
			todo = append(todo, rr.RequiredOwned...)
		}
	}
	sortStrings(out)
	return out
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}
