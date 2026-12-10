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
