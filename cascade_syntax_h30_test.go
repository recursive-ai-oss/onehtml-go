package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// TestURLSyntaxCases: CSS Syntax 3 section 4. An escape can spell the name of
// the url() function, and a url() left open at the end of the style sheet is
// closed there.
func TestURLSyntaxCases(t *testing.T) {
	for _, c := range []struct{ name, css, want string }{
		{"escaped name", `p { background: red; background: red U\r\4c ("a.png"); }`, `url("a.png")`},
		{"escaped name, unquoted", `p { background-image: U\72 l(a.png); }`, `url("a.png")`},
		{"unclosed quoted url at end", `p { background-image: url("a.png"); background-image: url("b.png`, `url("b.png")`},
		{"unclosed unquoted url at end", `p { background-image: url(a.png); background-image: url(b.png`, `url("b.png")`},
		{"unclosed quoted url with space", `p { background: url( "b.png"`, `url("b.png")`},
	} {
		t.Run(c.name, func(t *testing.T) {
			doc, st := styled(t, `<style>`+c.css+`</style><p id=x>`, onehtml.StyleContext{})
			if got := st.ComputedStyle(byID(t, doc, "x")).Get("background-image"); got != c.want {
				t.Errorf("background-image = %q, want %q", got, c.want)
			}
		})
	}
}

// TestLetterSpacingPercentage: Text 4 section 7.2 allows a percentage of the
// used font size and the computed value keeps it.
func TestLetterSpacingPercentage(t *testing.T) {
	for _, c := range []struct{ value, want string }{
		{"200%", "200%"},
		{"-5%", "-5%"},
		{"calc(10% + 2px)", "calc(10% + 2px)"},
		{"3px", "3px"},
		{"normal", "normal"},
		{"bogus", "normal"},
	} {
		doc, st := styled(t, `<p id=x style="letter-spacing: `+c.value+`">`, onehtml.StyleContext{})
		if got := st.ComputedStyle(byID(t, doc, "x")).Get("letter-spacing"); got != c.want {
			t.Errorf("letter-spacing: %s computes to %q, want %q", c.value, got, c.want)
		}
	}
}

// TestAnimationNameEmptyString: an empty string is not a <keyframes-name>
// (Animations 1 section 3.2), so the declaration is dropped.
func TestAnimationNameEmptyString(t *testing.T) {
	for _, c := range []struct{ decl, want string }{
		{`animation-name: 'string'; animation-name: ''`, `"string"`},
		{`animation-name: x; animation-name: "", y`, `x`},
		{`animation-name: x; animation: 1s ''`, `x`},
		{`animation-name: 'a b'`, `"a b"`},
	} {
		doc, st := styled(t, `<p id=x style="`+c.decl+`">`, onehtml.StyleContext{})
		if got := st.ComputedStyle(byID(t, doc, "x")).Get("animation-name"); got != c.want {
			t.Errorf("%s: animation-name = %q, want %q", c.decl, got, c.want)
		}
	}
}
