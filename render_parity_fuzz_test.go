package onehtml

import (
	"sort"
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
