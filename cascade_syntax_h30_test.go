package onehtml_test

import (
	"strings"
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

// TestRevertLayerImportant: Cascade 5 section 7.3.2. An important revert-layer
// rolls back to the declarations of earlier layers in layer order; the later
// layers' important declarations, which would otherwise rank below it, are
// rolled back too.
func TestRevertLayerImportant(t *testing.T) {
	for _, c := range []struct{ name, css, want string }{
		{"important revert-layer skips later layers", `
@layer { #x { color: green } }
@layer { #x { color: red; color: red !important; color: revert-layer !important } }
@layer { #x { color: red; color: red !important } }`, "rgb(0, 128, 0)"},
		{"normal revert-layer", `
@layer { #x { color: green } }
@layer { #x { color: revert-layer } }
@layer { #x { color: red } }`, "rgb(255, 0, 0)"},
		{"normal revert-layer without earlier layer", `
@layer { #x { color: revert-layer } }
#x { color: green }`, "rgb(0, 128, 0)"},
		{"revert-layer keeps an earlier important", `
@layer { #x { color: green !important } }
@layer { #x { color: revert-layer !important } }
@layer { #x { color: red !important } }`, "rgb(0, 128, 0)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			doc, st := styled(t, `<style>`+c.css+`</style><p id=x>`, onehtml.StyleContext{})
			if got := st.ComputedStyle(byID(t, doc, "x")).Get("color"); got != c.want {
				t.Errorf("color = %q, want %q", got, c.want)
			}
		})
	}
}

// TestRevertLayerInKeyframe: Cascade 5 section 7.3 and Animations 1 section
// 4.3. A keyframe is in the animation origin, so revert-layer there gives the
// author-origin value of the element and revert gives the user origin's.
func TestRevertLayerInKeyframe(t *testing.T) {
	for _, c := range []struct{ kw, want string }{
		{"revert-layer", "150px"},
		{"revert", "auto"},
	} {
		doc, _ := onehtml.Parse(strings.NewReader(`<style>
#x { width: 150px; animation: anim linear 2s -1s paused }
@keyframes anim { from { width: 50px } to { width: ` + c.kw + ` } }
</style><div id=x>`))
		st := doc.Style()
		anims := st.ResolveAnimations(doc.ElementByID("x"))
		if len(anims) != 1 {
			t.Fatalf("%s: %d animations", c.kw, len(anims))
		}
		last := anims[0].Keyframes[len(anims[0].Keyframes)-1]
		if got := last.Values[0].Value; got != c.want {
			t.Errorf("%s: to width = %q, want %q", c.kw, got, c.want)
		}
	}
}
