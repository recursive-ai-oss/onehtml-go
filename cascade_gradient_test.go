package onehtml_test

import (
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

// TestGradientSyntaxAtParseTime: CSS Images 3 section 3 and CSS Syntax 3. A
// gradient that does not match its grammar drops the declaration, so the
// earlier one stands.
func TestGradientSyntaxAtParseTime(t *testing.T) {
	const earlier = "linear-gradient(green, green)"
	for _, c := range []struct {
		name, value string
		valid       bool
	}{
		{"angle", `linear-gradient(90deg, red, blue)`, true},
		{"unitless zero angle", `linear-gradient(0, red, blue)`, true},
		{"bad angle unit", `linear-gradient(90degree, red, red)`, false},
		{"bad grad unit", `linear-gradient(100gradian, red, red)`, false},
		{"bad turn unit", `linear-gradient(0.25turns, red, red)`, false},
		{"unitless angle", `linear-gradient(90, red, red)`, false},
		{"to corner", `linear-gradient(to top right, red, blue)`, true},
		{"to opposite axes only", `linear-gradient(to left right, red, blue)`, false},
		{"to without side", `linear-gradient(to, red, blue)`, false},
		{"stops with positions", `linear-gradient(red 10%, blue 20px 50%)`, true},
		{"three positions", `linear-gradient(red 1px 2px 3px, blue)`, false},
		{"hint", `linear-gradient(red, 30%, blue)`, true},
		{"hint first", `linear-gradient(30%, red, blue)`, false},
		{"hint last", `linear-gradient(red, blue, 30%)`, false},
		{"adjacent hints", `linear-gradient(red, 20%, 30%, blue)`, false},
		{"one stop", `linear-gradient(red)`, true},
		{"no stops", `linear-gradient(to right)`, false},
		{"unknown word", `linear-gradient(red, bogus)`, false},
		{"trailing comma", `linear-gradient(red, blue,)`, false},
		{"empty", `linear-gradient()`, false},
		{"interpolation", `linear-gradient(in oklch longer hue, red, blue)`, true},
		{"interpolation with angle", `linear-gradient(to right in srgb, red, blue)`, true},
		{"bad interpolation space", `linear-gradient(in bogus, red, blue)`, false},
		{"calc stops", `linear-gradient(red calc(10px + 5%), blue)`, true},
		{"repeating", `repeating-linear-gradient(red, blue 10px)`, true},
		{"repeating bad", `repeating-linear-gradient(red 10px 20px 30px, blue)`, false},
		{"radial", `radial-gradient(circle closest-side at 10px 20%, red, blue)`, true},
		{"radial two sizes", `radial-gradient(10px 20px, red, blue)`, true},
		{"radial bad position", `radial-gradient(at bogus, red, blue)`, false},
		{"radial stray word", `radial-gradient(circle wobble, red, blue)`, false},
		{"conic", `conic-gradient(from 45deg at center, red 0deg, blue 50%)`, true},
		{"conic bad from", `conic-gradient(from 45, red, blue)`, false},
		{"conic stop angle", `conic-gradient(red 90deg, blue 1turn)`, true},
		{"conic length stop", `conic-gradient(red 10px, blue)`, false},
		{"nested in list", `url(a.png), linear-gradient(1deg, red, bogus)`, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			for _, prop := range []string{"background-image", "background", "mask-image", "list-style-image"} {
				if prop == "list-style-image" && strings.Contains(c.value, ",") {
					continue
				}
				doc, st := styled(t, `<div id=x style="`+prop+`: `+earlier+`; `+prop+`: `+c.value+`">`, onehtml.StyleContext{})
				read := prop
				if prop == "background" {
					read = "background-image"
				}
				got := st.ComputedStyle(byID(t, doc, "x")).Get(read)
				survived := strings.Contains(got, "green")
				if survived == c.valid {
					t.Errorf("%s: %s: computed %q, valid=%v", prop, c.value, got, c.valid)
				}
			}
		})
	}
}
