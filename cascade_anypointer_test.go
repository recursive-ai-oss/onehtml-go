package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// With a mouse and a touchscreen both accuracies match any-pointer, and none
// matches only the empty set (Media Queries 4 section 5.3); pointer stays the
// primary device.
func TestAnyPointerSet(t *testing.T) {
	both := onehtml.StyleContext{AnyPointers: onehtml.PointerCapFine | onehtml.PointerCapCoarse, Pointer: onehtml.PointerFine}
	coarse := onehtml.StyleContext{AnyPointers: onehtml.PointerCapCoarse}
	cases := []struct {
		query string
		ctx   onehtml.StyleContext
		want  bool
	}{
		{"(any-pointer: fine)", both, true},
		{"(any-pointer: coarse)", both, true},
		{"(any-pointer: none)", both, false},
		{"(any-pointer)", both, true},
		{"(pointer: coarse)", both, false},
		{"(any-pointer: fine)", coarse, false},
		{"(any-pointer: coarse)", coarse, true},
		{"(any-pointer: none)", onehtml.StyleContext{AnyPointer: onehtml.PointerNone}, true},
		{"(any-pointer: fine)", onehtml.StyleContext{}, true},
		{"(any-pointer: coarse)", onehtml.StyleContext{AnyPointer: onehtml.PointerCoarse}, true},
	}
	for _, c := range cases {
		doc, s := styled(t, `<style>@media `+c.query+`{p{color:red}}</style><p id=p>x`, c.ctx)
		got := s.ComputedStyle(byID(t, doc, "p")).Get("color") == red
		if got != c.want {
			t.Errorf("%s with %+v: matches %v, want %v", c.query, c.ctx.AnyPointers, got, c.want)
		}
	}
}
