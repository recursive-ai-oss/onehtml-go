package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// A colour function that uses currentcolor stays tied to the element that
// inherits it (Color 5 sections 3 and 4).
func TestInheritedCurrentColorFunctions(t *testing.T) {
	for _, c := range []struct{ decl, want string }{
		{"background-color: color-mix(in srgb, currentColor 50%, green)", "color(srgb 0 0.501961 0)"},
		{"background-color: rgb(from currentColor r g b)", "color(srgb 0 0.501961 0)"},
	} {
		doc, st := styled(t, `<div style="color:red;`+c.decl+`"><div id=x style="color:green;background-color:inherit"></div></div>`, onehtml.StyleContext{})
		if got := st.ComputedStyle(byID(t, doc, "x")).Get("background-color"); got != c.want {
			t.Errorf("%s: inherited = %q, want %q", c.decl, got, c.want)
		}
	}
}

// filter() is an image function (Filter Effects 1 section 13).
func TestFilterImageFunction(t *testing.T) {
	const v = "filter(url(a.png), blur(2px))"
	doc, st := styled(t, `<div id=x style="background-image:`+v+`;mask-image:`+v+`"></div>`, onehtml.StyleContext{})
	cs := st.ComputedStyle(byID(t, doc, "x"))
	for _, p := range []string{"background-image", "mask-image"} {
		if got := cs.Get(p); got == "none" || got == "" {
			t.Errorf("%s dropped: %q", p, got)
		}
	}
}

// Resolved lengths keep every digit for a consumer that lays text out, while
// Get serializes them as the CSSOM does.
func TestGetExactKeepsPrecision(t *testing.T) {
	doc, st := styled(t, `<div id=x style="font-size:13.333333333333334px;width:calc(7ch + 1em / 3);margin-left:calc(10px / 3)"></div>`, onehtml.StyleContext{})
	cs := st.ComputedStyle(byID(t, doc, "x"))
	if got := cs.Get("margin-left"); got != "3.33333px" {
		t.Errorf("Get margin-left = %q", got)
	}
	if got := cs.GetExact("margin-left"); got != "3.3333333333333335px" {
		t.Errorf("GetExact margin-left = %q", got)
	}
	if got := cs.Get("font-size"); got != "13.3333px" {
		t.Errorf("Get font-size = %q", got)
	}
	if got := cs.GetExact("font-size"); got != "13.333333333333334px" {
		t.Errorf("GetExact font-size = %q", got)
	}
}

// A length in a font-relative unit resolves to the exact product of the
// measured advance and the font size; only Get rounds it, for serialization.
func TestGetExactFontRelativeProduct(t *testing.T) {
	metrics := onehtml.WithFontMetrics(func(onehtml.FontQuery) onehtml.FontMetrics {
		return onehtml.FontMetrics{ZeroAdvance: 1229.0 / 2048}
	})
	doc, st := styled(t, `<div id=x style="position:absolute;font-size:16px;font-family:monospace;width:50ch;top:calc(52px + 3px + 50ch + 3px);margin-left:calc(50ch + 1px)"></div>`, onehtml.StyleContext{}, metrics)
	cs := st.ComputedStyle(byID(t, doc, "x"))
	for _, c := range []struct{ prop, serialized, exact string }{
		{"width", "480.078px", "480.078125px"},
		{"top", "538.078px", "538.078125px"},
		{"margin-left", "481.078px", "481.078125px"},
	} {
		if got := cs.Get(c.prop); got != c.serialized {
			t.Errorf("Get %s = %q, want %q", c.prop, got, c.serialized)
		}
		if got := cs.GetExact(c.prop); got != c.exact {
			t.Errorf("GetExact %s = %q, want %q", c.prop, got, c.exact)
		}
	}
}
