package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// TestCurrentColorInheritsAsKeyword: Color 4 section 4.4, a colour property
// whose value is currentcolor inherits the keyword, which each child resolves
// against its own color.
func TestCurrentColorInheritsAsKeyword(t *testing.T) {
	props := []string{"column-rule-color", "row-rule-color", "border-top-color", "border-left-color", "outline-color", "text-decoration-color", "border-block-start-color"}
	for _, p := range props {
		for _, parent := range []string{"", p + ":currentcolor"} {
			doc, st := styled(t, `<div style="color:red;font:20px/1 sans-serif;`+parent+`"><div id=x style="color:green;display:inline-block;column-count:3;`+p+`:inherit"></div></div>`, onehtml.StyleContext{})
			if got := st.ComputedStyle(byID(t, doc, "x")).Get(p); got != "rgb(0, 128, 0)" {
				t.Errorf("%s (parent %q) = %q, want the child's green", p, parent, got)
			}
		}
	}
}

// TestGapRuleColorsInheritKeyword covers the typed read path of the same rule.
func TestGapRuleColorsInheritKeyword(t *testing.T) {
	for _, parent := range []string{"", "column-rule-color:currentcolor", "column-rule-color:currentcolor,red"} {
		doc, st := styled(t, `<div style="color:red;`+parent+`"><div id=x style="color:green;column-rule-color:inherit"></div></div>`, onehtml.StyleContext{})
		cs := st.ComputedStyle(byID(t, doc, "x"))
		l := cs.GapRuleColors(onehtml.GapColumn)
		if len(l) == 0 || len(l[0].Values) == 0 {
			t.Fatalf("parent %q: no colours: %q", parent, cs.Get("column-rule-color"))
		}
		if c := l[0].Values[0]; c.String() != "rgb(0, 128, 0)" {
			t.Errorf("parent %q: colour %v (Get %q)", parent, c, cs.Get("column-rule-color"))
		}
	}
}

// TestWithContextViewportUnits: Values 4 section 6.1.2, vw and vh follow the
// viewport on every context change, also when a media size is set and stays.
func TestWithContextViewportUnits(t *testing.T) {
	ctx := onehtml.StyleContext{Print: true, ViewportWidth: 480, ViewportHeight: 640, MediaWidth: 432, MediaHeight: 240}
	doc, st := styled(t, `<p id=x style="width:50vw;height:10vh">`, ctx)
	ctx.ViewportWidth, ctx.ViewportHeight = 800, 1000
	st = st.WithContext(ctx)
	cs := st.ComputedStyle(byID(t, doc, "x"))
	if w, h := cs.Get("width"), cs.Get("height"); w != "400px" || h != "100px" {
		t.Errorf("width %q height %q, want 400px and 100px", w, h)
	}
}

// TestColumnPseudoElement: Multicol 2 section 4.8, ::column is accepted by the
// cascade and by @supports selector(), styles a multicol container's columns
// with only the properties the draft allows, and is absent elsewhere.
func TestColumnPseudoElement(t *testing.T) {
	doc, st := styled(t, `<style>
#m::column { background-color: red; scroll-margin: 4px; scroll-snap-align: start; --k: v }
#n::column { scroll-snap-stop: always }
@supports selector(::column) { #s { color: green } }
</style><div id=m style="column-count:2"></div><div id=n></div><div id=s></div>`, onehtml.StyleContext{})
	cs := st.PseudoStyle(byID(t, doc, "m"), "column")
	if cs == nil {
		t.Fatal("no ::column style on a multicol container")
	}
	for prop, want := range map[string]string{"scroll-margin-top": "4px", "scroll-snap-align": "start", "background-color": "rgba(0, 0, 0, 0)", "--k": "v"} {
		if got := cs.Get(prop); got != want {
			t.Errorf("%s = %q, want %q", prop, got, want)
		}
	}
	if st.PseudoStyle(byID(t, doc, "n"), "::column") != nil {
		t.Error("::column style on an element that is not a multicol container")
	}
	if got := st.ComputedStyle(byID(t, doc, "s")).Get("color"); got != "rgb(0, 128, 0)" {
		t.Errorf("@supports selector(::column) false: color %q", got)
	}
}

// TestFontSynthesisSetsPosition: Fonts 4 section 7, the font-synthesis
// shorthand covers font-synthesis-position as well as weight, style and
// small-caps.
func TestFontSynthesisSetsPosition(t *testing.T) {
	for _, c := range []struct{ decl, want string }{
		{"font-variant-position:sub;font-synthesis:none", "none"},
		{"font-synthesis:weight", "none"},
		{"font-synthesis:weight position", "auto"},
		{"font-synthesis-position:none;font-synthesis:position", "auto"},
	} {
		doc, st := styled(t, `<div id=x style="`+c.decl+`"></div>`, onehtml.StyleContext{})
		if got := st.ComputedStyle(byID(t, doc, "x")).Get("font-synthesis-position"); got != c.want {
			t.Errorf("%s: font-synthesis-position = %q, want %q", c.decl, got, c.want)
		}
	}
}
