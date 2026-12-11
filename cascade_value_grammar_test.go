package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/css"
)

// A declaration whose value is outside the property's grammar is dropped at
// parse time (CSS Syntax 3 section 8), so an earlier valid one wins.
func TestInvalidValueIsDropped(t *testing.T) {
	for _, c := range []struct{ prop, good, bad string }{
		{"stroke-width", "3px", "-1px"},
		{"column-span", "all", "0"},
		{"rotate", "45deg", "45"},
		{"position-area", "top left", "left right"},
		{"anchor-name", "--a", "a"},
		{"appearance", "none", "base"},
		{"border-inline-start-color", "red", "1px"},
	} {
		doc, st := styled(t, `<p id=x style="`+c.prop+`: `+c.good+`; `+c.prop+`: `+c.bad+`">`, onehtml.StyleContext{})
		got := st.ComputedStyle(byID(t, doc, "x")).Get(c.prop)
		doc2, st2 := styled(t, `<p id=x style="`+c.prop+`: `+c.good+`">`, onehtml.StyleContext{})
		want := st2.ComputedStyle(byID(t, doc2, "x")).Get(c.prop)
		if got != want {
			t.Errorf("%s: %s after %s computes to %q, want %q", c.prop, c.bad, c.good, got, want)
		}
	}
}

// CSS.supports() and @supports answer with the same grammars.
func TestSupportsUsesValueGrammars(t *testing.T) {
	for _, c := range []struct {
		prop, value string
		want        bool
	}{
		{"fill", "url(#a) red", true},
		{"fill", "red blue", false},
		{"stroke-dasharray", "5, 3", true},
		{"stroke-dasharray", "-5", false},
		{"mask-image", "foo", false},
		{"-webkit-appearance", "base", false},
		{"hyphenate-limit-chars", "auto 2", true},
		{"x", "10", true},
	} {
		if got := css.DeclarationSupported(c.prop, c.value); got != c.want {
			t.Errorf("DeclarationSupported(%q, %q) = %v, want %v", c.prop, c.value, got, c.want)
		}
	}
}
