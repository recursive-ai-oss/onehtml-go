package onehtml

import "testing"

// A rule inserted at the end of a rule whose block ends in a declaration with
// no semicolon needs one first, or the new rule becomes part of the value.
func TestInsertNestedRuleAfterBareDeclaration(t *testing.T) {
	d := mustParse(t, `<style>.q{color:red}</style><p class=q>`)
	var r Rule
	for x := range d.Stylesheets()[0].Rules() {
		r = x
	}
	res := Rewrite(d, []Edit{InsertRuleAtEndOf(r, "&.q{color:green}")})
	if !res.Applied() {
		t.Fatal(res.Reasons)
	}
	want := "<style>.q{color:red;\n  &.q{color:green}}</style><p class=q>"
	if got := string(res.Document); got != want {
		t.Fatalf("got %q", got)
	}
}

func FuzzKeyframes(f *testing.F) {
	f.Add(`@keyframes k{from{opacity:0}50%,to{width:var(--x);animation-timing-function:steps(2,jump-none)}}p{animation:k 1s}`)
	f.Add(`@-webkit-keyframes "a"{0%{margin:1px}100.1%{}}@keyframes{}@keyframes k{`)
	f.Fuzz(func(t *testing.T, css string) {
		d, err := ParseBytes([]byte("<style>" + css + "</style><p id=a style='animation-name:k,a'>"))
		if err != nil {
			return
		}
		s := d.Style()
		if r, ok := s.Keyframes("k"); ok && r == nil {
			t.Fatal("nil rule")
		}
		for _, a := range s.ResolveAnimations(d.ElementByID("a")) {
			if a == nil {
				continue
			}
			for i := 1; i < len(a.Keyframes); i++ {
				if a.Keyframes[i-1].Offset > a.Keyframes[i].Offset {
					t.Fatal("keyframes out of order")
				}
			}
		}
	})
}
