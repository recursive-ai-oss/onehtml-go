package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// TestColumnCountInvalid: Multicol 1 section 3.1, column-count is auto or a
// positive <integer>; zero, negative and non-integer numbers (even 2.0) are
// invalid and the earlier declaration survives, in the longhand and in the
// columns shorthand.
func TestColumnCountInvalid(t *testing.T) {
	for _, c := range []struct{ name, css, prop, want string }{
		{"negative", `column-count: 4; column-count: -1`, "column-count", "4"},
		{"zero", `column-count: 4; column-count: 0`, "column-count", "4"},
		{"real", `column-count: 4; column-count: 2.1`, "column-count", "4"},
		{"real with integral value", `column-count: 4; column-count: 2.0`, "column-count", "4"},
		{"real exponent", `column-count: 4; column-count: 2e0`, "column-count", "4"},
		{"valid", `column-count: 4; column-count: 3`, "column-count", "3"},
		{"shorthand real", `column-count: 4; columns: 2.0`, "column-count", "4"},
		{"shorthand negative", `column-count: 4; columns: -2 10px`, "column-count", "4"},
		{"shorthand normal", `column-count: 4; columns: 8 normal`, "column-count", "4"},
		{"shorthand valid", `column-count: 4; columns: 3 10px`, "column-count", "3"},
	} {
		t.Run(c.name, func(t *testing.T) {
			doc, st := styled(t, `<div id=x style="`+c.css+`">`, onehtml.StyleContext{})
			if got := st.ComputedStyle(byID(t, doc, "x")).Get(c.prop); got != c.want {
				t.Errorf("%s = %q, want %q", c.prop, got, c.want)
			}
		})
	}
}

// TestColumnRuleColorInherit: Color 4 section 4.4, inherit takes the parent's
// specified currentcolor, which then resolves against the child's own color.
func TestColumnRuleColorInherit(t *testing.T) {
	doc, st := styled(t, `<div style="color:red;column-rule-color:currentcolor"><div id=x style="color:green;column-rule-color:inherit"></div></div>`, onehtml.StyleContext{})
	if got := st.ComputedStyle(byID(t, doc, "x")).Get("column-rule-color"); got != "rgb(0, 128, 0)" {
		t.Errorf("column-rule-color = %q, want the child's green", got)
	}
	doc, st = styled(t, `<div style="color:red"><div id=x style="color:green;column-rule-color:inherit"></div></div>`, onehtml.StyleContext{})
	if got := st.ComputedStyle(byID(t, doc, "x")).Get("column-rule-color"); got != "rgb(0, 128, 0)" {
		t.Errorf("initial parent: column-rule-color = %q, want the child's green", got)
	}
}

// TestTabSizeGrammar: Text 3 section 6.2, tab-size is a non-negative number or
// length; a percentage or a negative value is invalid.
func TestTabSizeGrammar(t *testing.T) {
	for _, c := range []struct{ name, css, want string }{
		{"percentage", `tab-size: 0; tab-size: 100%`, "0"},
		{"negative", `tab-size: 3; tab-size: -1`, "3"},
		{"negative length", `tab-size: 3; tab-size: -1px`, "3"},
		{"number", `tab-size: 3`, "3"},
		{"length", `tab-size: 10px`, "10px"},
		{"keyword", `tab-size: 3; tab-size: auto`, "3"},
	} {
		t.Run(c.name, func(t *testing.T) {
			doc, st := styled(t, `<pre id=x style="`+c.css+`">`, onehtml.StyleContext{})
			if got := st.ComputedStyle(byID(t, doc, "x")).Get("tab-size"); got != c.want {
				t.Errorf("tab-size = %q, want %q", got, c.want)
			}
		})
	}
}

// TestMediaSizeDiffersFromViewport: Paged Media 3 section 6, width and height
// media features see the default page area while viewport units measure the
// actual page area.
func TestMediaSizeDiffersFromViewport(t *testing.T) {
	const page = `<style>@media (min-width: 4in) and (max-width: 5in) and (min-height: 2in) and (max-height: 3in){p{color:green}}
@media (min-width: 9in){p{background-color:blue}}
p{width:50vw;height:10vh}</style><p id=x>`
	ctx := onehtml.StyleContext{Print: true, ViewportWidth: 480, ViewportHeight: 640, MediaWidth: 432, MediaHeight: 240}
	doc, st := styled(t, page, ctx)
	cs := st.ComputedStyle(byID(t, doc, "x"))
	for prop, want := range map[string]string{"color": "rgb(0, 128, 0)", "background-color": "rgba(0, 0, 0, 0)", "width": "240px", "height": "64px"} {
		if got := cs.Get(prop); got != want {
			t.Errorf("%s = %q, want %q", prop, got, want)
		}
	}
	// Without the media size both follow the viewport.
	ctx.MediaWidth, ctx.MediaHeight = 0, 0
	doc, st = styled(t, page, ctx)
	if got := st.ComputedStyle(byID(t, doc, "x")).Get("color"); got == "rgb(0, 128, 0)" {
		t.Errorf("color = %q without a media size, want the rule not to match", got)
	}
}
