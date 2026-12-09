package onehtml_test

import (
	"math"
	"strconv"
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

// TestFlexShorthandInvalidDrops: Flexbox 1, 7.1.1 and Cascade 4. A flex
// shorthand with an invalid component is ignored whole, so every longhand keeps
// its earlier or initial value.
func TestFlexShorthandInvalidDrops(t *testing.T) {
	for _, decl := range []string{"flex:0 0 4", "flex:0 1 4", "flex:1 1 -5px", "flex:-1 1 0", "flex:1 -1", "flex:0 0 -1px"} {
		doc, st := shadowStyled(t, `<div id=x style="`+decl+`"></div>`)
		cs := st.ComputedStyle(doc.ElementByID("x"))
		g, s, b := cs.Get("flex-grow"), cs.Get("flex-shrink"), cs.Get("flex-basis")
		if g != "0" || s != "1" || b != "auto" {
			t.Errorf("%s: grow %q shrink %q basis %q, want 0 1 auto", decl, g, s, b)
		}
	}
	doc, st := shadowStyled(t, `<div id=x style="flex:2 3 10px;flex:0 0 4"></div>`)
	cs := st.ComputedStyle(doc.ElementByID("x"))
	if g, s, b := cs.Get("flex-grow"), cs.Get("flex-shrink"), cs.Get("flex-basis"); g != "2" || s != "3" || b != "10px" {
		t.Errorf("earlier valid flex lost: %q %q %q", g, s, b)
	}
	doc, st = shadowStyled(t, `<div id=x style="flex:0 0 0"></div>`)
	cs = st.ComputedStyle(doc.ElementByID("x"))
	if g, s, b := cs.Get("flex-grow"), cs.Get("flex-shrink"), cs.Get("flex-basis"); g != "0" || s != "0" || b != "0px" {
		t.Errorf("flex:0 0 0 = %q %q %q", g, s, b)
	}
}

// TestFlexFactorInfinity: CSS Values 4, 10.7 clamps infinity in calc() to the
// largest supported value, and Flexbox 1, 7.2.1 and 7.2.2 accept any
// non-negative number, so the factor stays infinite rather than turning finite.
func TestFlexFactorInfinity(t *testing.T) {
	cases := []struct{ decl, prop string }{
		{"flex-grow:calc(infinity)", "flex-grow"},
		{"flex-shrink:calc(infinity)", "flex-shrink"},
		{"flex:calc(infinity)", "flex-grow"},
		{"flex:calc(infinity) calc(infinity)", "flex-shrink"},
	}
	for _, c := range cases {
		doc, st := shadowStyled(t, `<div id=x style="`+c.decl+`"></div>`)
		got := st.ComputedStyle(doc.ElementByID("x")).Get(c.prop)
		if f, err := strconv.ParseFloat(got, 64); err != nil || f < 1e30 || math.IsInf(f, 0) {
			t.Errorf("%s: %s = %q, want a huge finite factor", c.decl, c.prop, got)
		}
	}
}
