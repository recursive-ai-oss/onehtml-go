package style

import "testing"

// FuzzValueDefinitions matches arbitrary values against the properties that
// have a value definition: nothing panics or hangs, and the answer is the same
// when asked again.
func FuzzValueDefinitions(f *testing.F) {
	for _, s := range []string{
		"none", "--a, --b", "top left", "--a flip-block, top left", "inset(1px 2px round 3px)", "url(#a) red",
		"5, 3 2", "x 45deg", "1 2 3 45deg", "auto 2 auto", "calc(1px + 2%)", "(", "f(", "url(", "[ a", "--", "1e999 1e999",
	} {
		f.Add(s)
	}
	var props []string
	for _, d := range grammarDefs {
		props = append(props, splitSpace(d.names)...)
	}
	f.Fuzz(func(t *testing.T, src string) {
		for _, p := range props {
			a := ValidDeclaration(p, src)
			if b := ValidDeclaration(p, src); a != b {
				t.Fatalf("%s: %q is valid and then not", p, src)
			}
		}
	})
}
