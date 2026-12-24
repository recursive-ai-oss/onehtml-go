package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// CSS Flexbox 2: flex-wrap is nowrap | [ wrap | wrap-reverse ] || balance, in
// the longhand and in flex-flow.
func TestFlexWrapBalanceBothWords(t *testing.T) {
	for _, c := range []struct{ decl, direction, wrap string }{
		{"flex-wrap: balance", "row", "balance"},
		{"flex-wrap: wrap balance", "row", "wrap balance"},
		{"flex-wrap: Balance WRAP-REVERSE", "row", "wrap-reverse balance"},
		{"flex-wrap: wrap-reverse balance", "row", "wrap-reverse balance"},
		{"flex-flow: balance wrap-reverse", "row", "wrap-reverse balance"},
		{"flex-flow: column balance wrap", "column", "wrap balance"},
		{"flex-flow: wrap-reverse balance column", "column", "wrap-reverse balance"},
		{"--w: balance wrap; flex-wrap: var(--w)", "row", "wrap balance"},
		{"flex-wrap: nowrap balance", "row", "nowrap"},
		{"flex-wrap: wrap wrap-reverse", "row", "nowrap"},
		{"flex-wrap: balance balance", "row", "nowrap"},
		{"flex-flow: balance column wrap", "row", "nowrap"},
	} {
		doc, err := onehtml.ParseBytes([]byte(`<div id=a style="` + c.decl + `">`))
		if err != nil {
			t.Fatal(err)
		}
		st := doc.Style().ComputedStyle(byID(t, doc, "a"))
		if d, w := st.Get("flex-direction"), st.Get("flex-wrap"); d != c.direction || w != c.wrap {
			t.Errorf("%s: direction %q wrap %q, want %q %q", c.decl, d, w, c.direction, c.wrap)
		}
	}
}
