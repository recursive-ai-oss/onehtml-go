package onehtml_test

import (
	"testing"
)

// TestFlexValuesValidate: Flexbox 1, 7.2 and 7.3. A unitless non-zero basis, a
// negative basis and a negative shrink factor are invalid, so the declaration
// is dropped and the initial value stays.
func TestFlexValuesValidate(t *testing.T) {
	cases := []struct{ decl, prop, want string }{
		{"flex-basis:4", "flex-basis", "auto"},
		{"flex-basis:-50px", "flex-basis", "auto"},
		{"flex-shrink:-2", "flex-shrink", "1"},
		{"flex-grow:-1", "flex-grow", "0"},
		{"flex-basis:0", "flex-basis", "0px"},
		{"flex-basis:10px", "flex-basis", "10px"},
		{"flex-basis:content", "flex-basis", "content"},
		{"flex-basis:25%", "flex-basis", "25%"},
		{"flex-shrink:2.5", "flex-shrink", "2.5"},
		{"flex-grow:calc(1 + 1)", "flex-grow", "2"},
		{"flex:1", "flex-basis", "0%"},
		{"flex:2 3 10px", "flex-shrink", "3"},
	}
	for _, c := range cases {
		doc, st := shadowStyled(t, `<div id=x style="`+c.decl+`"></div>`)
		if got := st.ComputedStyle(doc.ElementByID("x")).Get(c.prop); got != c.want {
			t.Errorf("%s: %s = %q, want %q", c.decl, c.prop, got, c.want)
		}
	}
}
