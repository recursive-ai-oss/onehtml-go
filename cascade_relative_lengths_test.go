package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// Backgrounds 3 section 5.1 and Shapes 1 section 3: a corner radius and the
// lengths of a basic shape compute to absolute lengths, so em, rem, viewport
// units and the like never reach the consumer. The default viewport is 1280 by
// 800 and the default font size 16px.
func TestRadiusAndClipPathLengthsAreAbsolute(t *testing.T) {
	for _, c := range []struct{ css, prop, want string }{
		{"font-size:20px;border-radius:2em", "border-top-left-radius", "40px"},
		{"font-size:20px;border-radius:2em / 1rem", "border-top-left-radius", "40px 16px"},
		{"font-size:20px;border-radius:2em / 1rem", "border-radius", "40px / 16px"},
		{"border-radius:10% 5vw", "border-radius", "10% 64px"},
		{"border-radius:-1px", "border-top-left-radius", "0px"},
		{"font-size:20px;clip-path:circle(2em at 3rem 10vw)", "clip-path", "circle(40px at 48px 128px)"},
		{"font-size:20px;clip-path:inset(2em round 1em) border-box", "clip-path", "inset(40px round 20px) border-box"},
		{"font-size:20px;clip-path:polygon(0 0, 1em 50%, 1in 2ch)", "clip-path", "polygon(0 0, 20px 50%, 96px 20px)"},
	} {
		doc, st := styled(t, `<!DOCTYPE html><style>#x{`+c.css+`}</style><div id=x>`, onehtml.StyleContext{})
		if got := st.ComputedStyle(byID(t, doc, "x")).Get(c.prop); got != c.want {
			t.Errorf("%s: %s = %q, want %q", c.css, c.prop, got, c.want)
		}
	}
}
