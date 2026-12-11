package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// Relative lengths in basic shapes compute to px at computed-value time, also
// inside calc(); percentages stay (CSS Values 4 section 6, CSS Shapes 1
// section 3, CSS Masking 1 clip-path).
func TestShapeLengthsCompute(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<style>html{font-size:20px}
#a{font-size:10px;clip-path:circle(2em at 3rem 10vw);shape-outside:inset(1em 2vh round 3vh 4vmin);offset-path:circle(calc(1em + 2px))}
#b{shape-outside:polygon(1em 2em, 3vw 4vh, 50% calc(10% + 1em));clip-path:ellipse(calc(1em * 2) 2rem at calc(1em + 10%) 50%)}
#c{shape-outside:linear-gradient(red 1em, blue 2em);offset-path:path("M 0 0 L 1em 1em")}
#d{shape-outside:margin-box circle(1em)}</style><i id=a></i><i id=b></i><i id=c></i><i id=d></i>`))
	st := doc.Style(onehtml.WithStyleContext(onehtml.StyleContext{ViewportWidth: 800, ViewportHeight: 600}))
	for _, c := range []struct{ id, prop, want string }{
		{"a", "clip-path", "circle(20px at 60px 80px)"},
		{"a", "shape-outside", "inset(10px 12px round 18px 24px)"},
		{"a", "offset-path", "circle(12px)"},
		{"b", "shape-outside", "polygon(20px 40px, 24px 24px, 50% calc(10% + 20px))"},
		{"b", "clip-path", "ellipse(40px 40px at calc(10% + 20px) 50%)"},
		{"c", "shape-outside", "linear-gradient(red 1em, blue 2em)"},
		{"c", "offset-path", `path("M 0 0 L 1em 1em")`},
		{"d", "shape-outside", "margin-box circle(20px)"},
	} {
		if got := st.ComputedStyle(byID(t, doc, c.id)).Get(c.prop); got != c.want {
			t.Errorf("#%s %s = %q, want %q", c.id, c.prop, got, c.want)
		}
	}
}
