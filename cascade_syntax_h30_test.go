package onehtml_test

import (
	"image/color"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/css"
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

// TestSupportsAtRuleAndForgivenSelector: Conditional 5 section 2.3.1 defines
// at-rule(); Conditional 4 section 2.3.2 does not forgive an invalid selector
// inside :is(), :where(), :has() or :not() in selector().
func TestSupportsAtRuleAndForgivenSelector(t *testing.T) {
	for _, c := range []struct {
		cond string
		want bool
	}{
		{`at-rule(@supports)`, true},
		{`at-rule( @media )`, true},
		{`at-rule(@MEDIA)`, true},
		{`at-rule(@support\73)`, true},
		{`at-rule(@doesnotexist)`, false},
		{`not at-rule(@doesnotexist)`, true},
		{`at-rule(@supports) and at-rule( @media )`, true},
		{`at-rule(@supports) and (background: green)`, true},
		{`at-rule(@supports) and at-rule(@doesnotexist)`, false},
		{`at-rule(@doesnotexist) or (color: red)`, true},
		{`at-rule(supports)`, false},
		{`at-rule(@media @media)`, false},
		{`at-rule()`, false},
		{`selector(:is(.a))`, true},
		{`selector(:is(:foo, .a))`, false},
		{`selector(:where(:foo, .a))`, false},
		{`selector(:has(:foo, .a))`, false},
		{`selector(:not(:foo, .a))`, false},
		{`selector(:is(.a, :not(:foo)))`, false},
		{`selector(:is(.a, .b))`, true},
	} {
		if sc, err := css.ParseSupports(c.cond); err != nil || sc.Evaluate() != c.want {
			t.Errorf("@supports %s = %v, want %v", c.cond, !c.want, c.want)
		}
		doc, st := styled(t, `<style>p{color:red} @supports `+c.cond+` {p{color:green}}</style><p id=x>`, onehtml.StyleContext{})
		want := "rgb(255, 0, 0)"
		if c.want {
			want = "rgb(0, 128, 0)"
		}
		if got := st.ComputedStyle(byID(t, doc, "x")).Get("color"); got != want {
			t.Errorf("sheet @supports %s: color = %q, want %q", c.cond, got, want)
		}
	}
}

// TestMediaCalc: Media Queries 4 section 2.4.3 and Values 4 section 10: a
// range value may be a calculation, with resolution units mixed and sign() of
// lengths that use font-relative units (which resolve against the initial
// font size in a media query).
func TestMediaCalc(t *testing.T) {
	ctx := onehtml.StyleContext{ViewportWidth: 800, ViewportHeight: 600}
	for _, c := range []struct {
		query string
		want  bool
	}{
		{`(resolution >= calc(2x - 96dpi))`, true},
		{`(resolution > calc(2x - 96dpi))`, false},
		{`(resolution = calc(1dppx))`, true},
		{`(width > calc(1px * (1 + sign(16px - 1rem))))`, true},
		{`(width > calc(-1px * sign(15px - 1rem)))`, true},
		{`(width < calc(-1px * sign(15px - 1rem)))`, false},
		{`(width > calc(900px * (1 + sign(16px - 1rem))))`, false},
		{`screen and (aspect-ratio > calc(sign(17px - 1rem) * 59) / calc(79 * sign(17px - 1rem)))`, true},
		{`(resolution > calc(-1dppx * sign(17px - 1rem)))`, true},
		{`(resolution < calc(-1dppx * sign(17px - 1rem)))`, false},
		{`(grid: calc(2 * sign(16px - 1rem)))`, true},
		{`(grid: calc(2 * sign(17px - 1rem)))`, false},
		{`(grid: calc(1 - sign(17px - 1rem)))`, true},
		{`(grid: calc(0.5))`, false},
		{`(resolution: calc(1dppx + 1px))`, false},
		{`(aspect-ratio: calc(4 * 2) / 6)`, true},
		{`(width: calc(1px / 0))`, false},
	} {
		doc, st := styled(t, `<style>p{color:red} @media `+c.query+` {p{color:green}}</style><p id=x>`, ctx)
		want := "rgb(255, 0, 0)"
		if c.want {
			want = "rgb(0, 128, 0)"
		}
		if got := st.ComputedStyle(byID(t, doc, "x")).Get("color"); got != want {
			t.Errorf("@media %s: color = %q, want %q", c.query, got, want)
		}
	}
}

// TestNestingForgivingAndHas: Nesting 1 section 3.1. A forgiving list that
// mentions "&" in an item it dropped still makes the selector nest-containing,
// so it is not made relative to the parent; and :has() cannot hold a nesting
// selector whose parent has :has() itself.
func TestNestingForgivingAndHas(t *testing.T) {
	for _, c := range []struct {
		name, css, html string
		want            map[string]string
	}{
		{"has in has",
			`ul { color: green } li:has(strong) { display: none; :has(> &) { color: red } }`,
			`<ul id=u><li id=a><strong>Foo</strong></li><li id=b>Bar</li></ul>`,
			map[string]string{"u": "rgb(0, 128, 0)"}},
		{"has in has without the inner :has",
			`ul { color: green } li.k { :has(> &) { color: red } }`,
			`<ul id=u><li class=k>Foo</li></ul>`,
			map[string]string{"u": "rgb(255, 0, 0)"}},
		{"nest-containing forgiving, invalid delimiter",
			`.none { :is(.t1, !&) { color: green } }`,
			`<p id=a class=t1></p>`,
			map[string]string{"a": "rgb(0, 128, 0)"}},
		{"nest-containing forgiving, unknown pseudo",
			`.none { :is(.t2, :unknown(div, &)) { color: green } }`,
			`<p id=a class=t2></p>`,
			map[string]string{"a": "rgb(0, 128, 0)"}},
		{"forgiving without a nesting selector stays relative",
			`.none { :is(.t3, !x) { color: green } }`,
			`<p id=a class=t3></p>`,
			map[string]string{"a": "rgb(0, 0, 0)"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			doc, st := styled(t, `<style>`+c.css+`</style>`+c.html, onehtml.StyleContext{})
			for id, want := range c.want {
				if got := st.ComputedStyle(byID(t, doc, id)).Get("color"); got != want {
					t.Errorf("#%s color = %q, want %q", id, got, want)
				}
			}
		})
	}
}

// TestScopeStartInNestedRule: Cascade 6 section 2.2. In an @scope inside a
// style rule, "&" in the scoping root is that rule's selector, not :scope of
// the whole document.
func TestScopeStartInNestedRule(t *testing.T) {
	doc, st := styled(t, `<style>
.k { @scope (&) { :scope { color: green } } }
</style><div id=a class=k><div id=b class=k></div></div><div id=c></div>`, onehtml.StyleContext{})
	for id, want := range map[string]string{"a": "rgb(0, 128, 0)", "b": "rgb(0, 128, 0)", "c": "rgb(0, 0, 0)"} {
		if got := st.ComputedStyle(byID(t, doc, id)).Get("color"); got != want {
			t.Errorf("#%s color = %q, want %q", id, got, want)
		}
	}
	if got := st.ComputedStyle(doc.DocumentElement()).Get("color"); got != "rgb(0, 0, 0)" {
		t.Errorf("root color = %q: the scope root was the document element", got)
	}
}

// TestLangNumberRangeInvalid: :lang() takes identifiers and strings
// (Selectors 4 section 9.1), so a bare number makes the selector invalid and
// drops its rule.
func TestLangNumberRangeInvalid(t *testing.T) {
	for _, c := range []struct {
		sel  string
		want string
	}{
		{`:lang(0)`, "rgb(0, 128, 0)"},
		{`:lang(de, nl, 0, fr)`, "rgb(0, 128, 0)"},
		{`:lang(fr)`, "rgb(255, 0, 0)"},
		{`:lang("0")`, "rgb(255, 0, 0)"},
		{`:lang(*-1996)`, "rgb(0, 128, 0)"},
	} {
		doc, st := styled(t, `<style>p{color:green} `+c.sel+`{color:red}</style><p id=x lang="`+map[bool]string{true: "fr", false: "0"}[c.sel != `:lang("0")`]+`">`, onehtml.StyleContext{})
		if got := st.ComputedStyle(byID(t, doc, "x")).Get("color"); got != c.want {
			t.Errorf("%s: color = %q, want %q", c.sel, got, c.want)
		}
	}
}

// TestGamutMapExtremeLightness: Color 4 section 13.2. A colour whose lightness
// is at either end of its range is white or black however large its chroma,
// including in the CIE spaces.
func TestGamutMapExtremeLightness(t *testing.T) {
	for _, c := range []struct {
		css  string
		want color.NRGBA
	}{
		{"lch(100% 150 40)", color.NRGBA{255, 255, 255, 255}},
		{"lch(0% 150 40)", color.NRGBA{0, 0, 0, 255}},
		{"lch(100% 10 75)", color.NRGBA{255, 255, 255, 255}},
		{"lch(100% 10 135)", color.NRGBA{255, 255, 255, 255}},
		{"lch(0 230 300)", color.NRGBA{0, 0, 0, 255}},
		{"lab(100% 120 -90)", color.NRGBA{255, 255, 255, 255}},
		{"lab(0% 120 90)", color.NRGBA{0, 0, 0, 255}},
		{"oklch(100% 0.4 40)", color.NRGBA{255, 255, 255, 255}},
		{"oklab(0 0.4 0.3)", color.NRGBA{0, 0, 0, 255}},
		{"lch(120% 150 40 / 0.5)", color.NRGBA{255, 255, 255, 128}},
	} {
		col, err := css.ParseColor(c.css)
		if err != nil {
			t.Fatalf("%s: %v", c.css, err)
		}
		if got := col.NRGBA(); got != c.want {
			t.Errorf("%s: NRGBA = %v, want %v", c.css, got, c.want)
		}
	}
}
