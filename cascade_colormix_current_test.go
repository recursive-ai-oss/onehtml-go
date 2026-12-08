package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// TestCurrentColorInColorMix: Color 5 sections 3 and 4, currentcolor as an
// operand of color-mix() is the element's color. A border shorthand whose
// colour is such a mix was dropped whole (width and style too), so the border
// vanished.
func TestCurrentColorInColorMix(t *testing.T) {
	const mix = "color-mix(in oklab, currentColor 10%, #0000)"
	for _, d := range []string{
		"border-right:1px dashed " + mix,
		"border-inline-end:1px dashed " + mix,
		"border-inline-end:1px " + mix + " dashed",
		"--border:1px;border-inline-end:var(--border) dashed " + mix,
		"border:1px dashed " + mix,
	} {
		doc, st := styled(t, `<div id=x style="color:red;`+d+`"></div>`, onehtml.StyleContext{})
		cs := st.ComputedStyle(byID(t, doc, "x"))
		if w, s := cs.Get("border-right-width"), cs.Get("border-right-style"); w != "1px" || s != "dashed" {
			t.Errorf("%s: right border %s %s, want 1px dashed", d, w, s)
		}
		if c := cs.Get("border-right-color"); c != "oklab(0.627955 0.224863 0.125846 / 0.1)" {
			t.Errorf("%s: colour %q", d, c)
		}
	}
	// The mix follows the element's color, and a relative colour may start
	// from currentcolor.
	for _, c := range []struct{ decl, prop, want string }{
		{"color:blue;background-color:color-mix(in srgb, currentcolor, red)", "background-color", "color(srgb 0.5 0 0.5)"},
		{"color:rgb(0 0 255);outline-color:rgb(from currentcolor r g b / 50%)", "outline-color", "color(srgb 0 0 1 / 0.5)"},
		{"color:blue;color:color-mix(in srgb, currentcolor, red)", "color", "color(srgb 0.5 0 0.5)"},
	} {
		doc, st := styled(t, `<div style="color:blue"><div id=x style="`+c.decl+`"></div></div>`, onehtml.StyleContext{})
		if got := st.ComputedStyle(byID(t, doc, "x")).Get(c.prop); got != c.want {
			t.Errorf("%s: %s = %q, want %q", c.decl, c.prop, got, c.want)
		}
	}
}
