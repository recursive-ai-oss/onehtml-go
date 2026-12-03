package onehtml

import (
	"sort"
	"strings"
	"testing"
)

// FuzzRegisteredProperties styles a page whose sheet is random @property,
// @media and keyframe text: no panic, registrations sorted and unique, and
// every animation resolves.
func FuzzRegisteredProperties(f *testing.F) {
	f.Add(`@property --a{syntax:'<length>';inherits:false;initial-value:1px}@keyframes k{to{--a:calc(1px + 2em)}}#x{--a:3px;animation:k 1s;width:var(--a)}`)
	f.Add(`@property --b{syntax:'<number>#|auto';inherits:true;initial-value:1,2}@media (min-width: calc(1px + 50vw)){#x{--b:3}}`)
	f.Add(`@property --c{syntax:'<color>+';inherits:true}@property --c{syntax:'*';inherits:true}@keyframes k{from{--c:red}}`)
	f.Fuzz(func(t *testing.T, css string) {
		d, err := ParseBytes([]byte("<style>" + css + "</style><div id=x style='animation:k 1s'><p id=y>"))
		if err != nil {
			return
		}
		s := d.Style()
		regs := s.Registrations()
		if !sort.SliceIsSorted(regs, func(i, j int) bool { return regs[i].Name < regs[j].Name }) {
			t.Fatal("registrations out of order")
		}
		for i := 1; i < len(regs); i++ {
			if regs[i-1].Name == regs[i].Name {
				t.Fatal("a name registered twice")
			}
		}
		for _, id := range []string{"x", "y"} {
			cs := s.ComputedStyle(d.ElementByID(id))
			for _, r := range regs {
				_ = cs.Get(r.Name)
			}
			_ = cs.Get("font-size")
		}
		_ = s.ResolveAnimations(d.ElementByID("x"))
	})
}

// FuzzComputedValueForms feeds random values to the properties that compute
// to a canonical form (positions, easing functions, text-indent, color-scheme,
// word-spacing, font-family, text-align): no panic, the same answer twice,
// and a computed value that computes to itself when written back.
func FuzzComputedValueForms(f *testing.F) {
	for _, s := range []string{
		"right 10px bottom 20px", "calc(5px + 10%) 0", "left top", "center 25%", "10% 5ex",
		"linear(0, 0.25 25% 75%, 1 100%, 2)", "steps(4, end)", "step-start", "cubic-bezier(.1, .7, 1, .1)",
		"2em each-line hanging", "only dark", "light dark", "10%", "calc(1em + 10%)",
		"serif x", "'A B', serif", "-webkit-center", "-internal-center",
	} {
		f.Add(s)
	}
	props := []string{"object-position", "transition-timing-function", "text-indent", "color-scheme", "word-spacing", "font-family", "text-align"}
	f.Fuzz(func(t *testing.T, v string) {
		if len(v) > 400 {
			return
		}
		for _, p := range props {
			d, err := ParseBytes([]byte("<meta charset=utf-8><div id=x style='" + p + ":" + strings.NewReplacer("'", "", "<", "", "&", "").Replace(v) + "'><p id=y>"))
			if err != nil {
				return
			}
			for _, withHook := range []bool{false, true} {
				var opts []StyleOption
				if withHook {
					opts = append(opts, WithFontMetrics(func(q FontQuery) FontMetrics { return FontMetrics{XHeight: 0.45, ZeroAdvance: 0.55} }))
				}
				s := d.Style(opts...)
				cs := s.ComputedStyle(d.ElementByID("x"))
				got := cs.Get(p)
				if again := cs.Get(p); again != got {
					t.Fatalf("%s: %q then %q", p, got, again)
				}
				_ = cs.InvalidDeclarations()
				_ = s.ComputedStyle(d.ElementByID("y")).Get(p)
				if got == "" || strings.ContainsAny(got, "'\"\\") {
					continue // font-family may hold quotes
				}
				d2, err := ParseBytes([]byte("<meta charset=utf-8><div id=x style='" + p + ":" + got + "'>"))
				if err != nil {
					continue
				}
				if back := d2.Style(opts...).ComputedStyle(d2.ElementByID("x")).Get(p); back != got && p != "text-align" {
					t.Fatalf("%s: %q does not compute to itself, but to %q (from %q)", p, got, back, v)
				}
			}
		}
	})
}
