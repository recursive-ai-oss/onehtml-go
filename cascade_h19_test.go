package onehtml_test

import (
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

// get reads one computed property of #x in a page whose body holds markup.
func get(t *testing.T, markup string, props ...string) []string {
	t.Helper()
	doc, st := styled(t, markup, onehtml.StyleContext{})
	cs := st.ComputedStyle(byID(t, doc, "x"))
	out := make([]string, len(props))
	for i, p := range props {
		out[i] = cs.Get(p)
	}
	return out
}

// TestAnchorFunctionsSurvive: Anchor Positioning 1 sections 3.2 and 5.1, an
// anchor function is a value of the properties the draft names, also inside
// calc(), min() and max(), and the computed value keeps it as text.
func TestAnchorFunctionsSurvive(t *testing.T) {
	cases := []struct{ prop, value, want string }{
		{"top", "anchor(--a bottom)", "anchor(--a bottom)"},
		{"left", "anchor(right)", "anchor(right)"},
		{"right", "ANCHOR(--a   LEFT , 3px)", "anchor(--a left, 3px)"},
		{"bottom", "anchor(top --a)", "anchor(--a top)"},
		{"bottom", "anchor(--a 50%, 1em)", "anchor(--a 50%, 16px)"},
		{"inset-block-start", "anchor(self-end)", "anchor(self-end)"},
		{"inset-inline-end", "anchor(center)", "anchor(center)"},
		{"left", "calc(anchor(--a right) + 5px)", "calc(anchor(--a right) + 5px)"},
		{"left", "calc(10% + anchor(right))", "calc(10% + anchor(right))"},
		{"top", "max(anchor(--a top), anchor(--b top), 4px)", "max(anchor(--a top), anchor(--b top), 4px)"},
		{"top", "calc(anchor-size(--a height) / 2)", "calc(anchor-size(--a height) / 2)"},
		{"width", "anchor-size(--a width)", "anchor-size(--a width)"},
		{"height", "anchor-size()", "anchor-size()"},
		{"min-width", "calc(anchor-size(inline) * 2)", "calc(anchor-size(inline) * 2)"},
		{"max-height", "anchor-size(self-block, 10px)", "anchor-size(self-block, 10px)"},
		{"margin-left", "anchor-size(--a width)", "anchor-size(--a width)"},
		{"margin-top", "calc(anchor-size(height) - 1px)", "calc(anchor-size(height) - 1px)"},
		{"inset-block-start", "anchor-size(height)", "anchor-size(height)"},
		{"block-size", "anchor-size(--a block)", "anchor-size(--a block)"},
		{"min-inline-size", "anchor-size(--a inline)", "anchor-size(--a inline)"},
	}
	for _, c := range cases {
		got := get(t, `<div id=x style="position:absolute;font-size:16px;`+c.prop+`:`+c.value+`"></div>`, c.prop)[0]
		if got != c.want {
			t.Errorf("%s: %s = %q, want %q", c.prop, c.value, got, c.want)
		}
	}

	// Shorthands pass anchor functions on to their longhands.
	got := get(t, `<div id=x style="position:absolute;inset:anchor(top) anchor(--a right) anchor(bottom) anchor(left);margin:anchor-size(width)"></div>`, "top", "right", "left", "margin-bottom")
	if got[0] != "anchor(top)" || got[1] != "anchor(--a right)" || got[2] != "anchor(left)" || got[3] != "anchor-size(width)" {
		t.Errorf("shorthands: %q", got)
	}
}

// TestAnchorFunctionsInvalid: a function in a property that does not take it,
// or with a bad argument, drops the declaration, so the earlier one stands.
func TestAnchorFunctionsInvalid(t *testing.T) {
	cases := []struct{ prop, value string }{
		{"width", "anchor(--a top)"},           // anchor() is for insets only
		{"margin-left", "anchor(--a left)"},    // so is it, not margins
		{"padding-left", "anchor-size(width)"}, // not a padding value
		{"top", "anchor()"},                    // anchor() needs a side
		{"top", "anchor(--a)"},
		{"top", "anchor(--a --b top)"},
		{"top", "anchor(a top)"}, // names are dashed idents
		{"top", "anchor(top bottom)"},
		{"top", "anchor(top,)"},
		{"top", "anchor(top, anchor(bottom))"}, // the fallback is a plain length
		{"top", "anchor(top, red)"},
		{"width", "anchor-size(top)"},
		{"width", "anchor-size(width height)"},
		{"width", "anchor-size(--a --b)"},
		{"top", "calc(anchor(top) + 1)"}, // a length and a number
		{"line-height", "anchor-size(width)"},
	}
	for _, c := range cases {
		got := get(t, `<div id=x style="position:absolute;`+c.prop+`:1px;`+c.prop+`:`+c.value+`"></div>`, c.prop)[0]
		if got != "1px" && got != "normal" {
			t.Errorf("%s: %s accepted: %q", c.prop, c.value, got)
		}
	}
}

// TestAnchorKnownProperties: the properties of the draft are known.
func TestAnchorKnownProperties(t *testing.T) {
	props := map[string]string{
		"anchor-name": "--a, --b", "anchor-scope": "all", "position-anchor": "--a", "position-area": "top left",
		"position-try-fallbacks": "flip-block, --below", "position-try-order": "most-height", "position-visibility": "no-overflow",
	}
	for p, v := range props {
		if got := get(t, `<div id=x style="`+p+`:`+v+`"></div>`, p)[0]; got != v {
			t.Errorf("%s = %q, want %q", p, got, v)
		}
	}
}

// TestPositionTryRule: Anchor Positioning 1 section 6.4.
func TestPositionTryRule(t *testing.T) {
	_, st := styled(t, `<style>
@position-try --below { top: anchor(bottom); bottom: auto; width: anchor-size(width); position-area: bottom; color: red; margin: 1px 2px; --x: 1 }
@position-try --below { position-anchor: --b; inset-inline: 0 !important; align-self: end }
@position-try --above { bottom: anchor(top) }
@position-try below { top: 0 }
@layer l { @position-try --lay { top: 1px } }
@media (min-width: 5000px) { @position-try --wide { top: 1px } }
</style><div id=x></div>`, onehtml.StyleContext{ViewportWidth: 800, ViewportHeight: 600})
	r, ok := st.PositionTry("--below")
	if !ok {
		t.Fatal("no --below rule")
	}
	var got []string
	for _, d := range r.Declarations {
		got = append(got, d.Property+":"+d.Value)
	}
	want := []string{"position-anchor:--b", "align-self:end"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("later rule of a name wins: %q, want %q", got, want)
	}
	r, _ = st.PositionTry("--above")
	if r == nil || len(r.Declarations) != 1 || r.Declarations[0].Value != "anchor(top)" {
		t.Errorf("--above: %+v", r)
	}
	if l, ok := st.PositionTry("--lay"); !ok || l.Layer != "l" {
		t.Errorf("--lay: %+v %v", l, ok)
	}
	if _, ok := st.PositionTry("below"); ok {
		t.Error("a name that is not dashed is a rule")
	}
	if _, ok := st.PositionTry("--wide"); ok {
		t.Error("a rule in a media query that does not match exists")
	}
}

// TestPositionTryDeclarations covers the properties the rule allows, with
// shorthands split into longhands.
func TestPositionTryDeclarations(t *testing.T) {
	_, st := styled(t, `<style>@position-try --a { top: anchor(bottom); width: anchor-size(width); position-area: bottom; color: red; margin: 1px 2px; --x: 1; inset-block: 0 !important; justify-self: center }</style><div id=x></div>`, onehtml.StyleContext{})
	r, ok := st.PositionTry("--a")
	if !ok {
		t.Fatal("no rule")
	}
	var got string
	for _, d := range r.Declarations {
		got += d.Property + ":" + d.Value + ";"
	}
	want := "top:anchor(bottom);width:anchor-size(width);position-area:bottom;margin-top:1px;margin-right:2px;margin-bottom:1px;margin-left:2px;justify-self:center;"
	if got != want {
		t.Errorf("declarations\n got %s\nwant %s", got, want)
	}
}

// TestLineClampShorthandsCompete: Overflow 4 section 5.1.1, line-clamp and
// -webkit-line-clamp are shorthands of the same longhands, so the later wins.
func TestLineClampShorthandsCompete(t *testing.T) {
	props := []string{"max-lines", "block-ellipsis", "continue", "line-clamp", "-webkit-line-clamp"}
	cases := []struct {
		css  string
		want []string
	}{
		{"line-clamp:2;-webkit-line-clamp:4", []string{"4", "ellipsis", "-webkit-legacy", "4 -webkit-legacy", "4"}},
		{"-webkit-line-clamp:4;line-clamp:2", []string{"2", "ellipsis", "collapse", "2", ""}},
		{"line-clamp:2;-webkit-line-clamp:none", []string{"auto", "no-ellipsis", "normal", "none", "none"}},
		{"line-clamp:none", []string{"auto", "no-ellipsis", "normal", "none", "none"}},
		{"line-clamp:3 ' etc '", []string{"3", `" etc "`, "collapse", `3 " etc "`, ""}},
		{"line-clamp:auto 8", []string{"8 auto", "ellipsis", "collapse", "8 auto", ""}},
		{"line-clamp:no-ellipsis -webkit-legacy", []string{"auto", "no-ellipsis", "-webkit-legacy", "auto no-ellipsis -webkit-legacy", ""}},
		{"line-clamp:3;max-lines:5", []string{"5", "ellipsis", "collapse", "5", ""}},
		{"line-clamp:3;line-clamp:0", []string{"3", "ellipsis", "collapse", "3", ""}},
		{"line-clamp:3;line-clamp:none 2", []string{"3", "ellipsis", "collapse", "3", ""}},
		{"line-clamp:3;-webkit-line-clamp:auto", []string{"3", "ellipsis", "collapse", "3", ""}},
		{"line-clamp:3;-webkit-line-clamp:1 no-ellipsis", []string{"3", "ellipsis", "collapse", "3", ""}},
		{"line-clamp:3;line-clamp:-webkit-legacy", []string{"3", "ellipsis", "collapse", "3", ""}},
	}
	for _, c := range cases {
		got := get(t, `<div id=x style="`+c.css+`"></div>`, props...)
		for i := range props {
			if got[i] != c.want[i] {
				t.Errorf("%s: %s = %q, want %q", c.css, props[i], got[i], c.want[i])
			}
		}
	}

	// Across rules, in cascade order.
	doc, st := styled(t, `<style>.c{line-clamp:2} .d{-webkit-line-clamp:4}</style><p id=x class="c d"></p><p id=y class="d c"></p>`, onehtml.StyleContext{})
	if got := st.ComputedStyle(byID(t, doc, "x")).Get("max-lines"); got != "4" {
		t.Errorf("x: max-lines %q, want 4 (the later rule)", got)
	}
	if got := st.ComputedStyle(byID(t, doc, "y")).Get("max-lines"); got != "4" {
		t.Errorf("y: max-lines %q, want 4 (rule order, not class order)", got)
	}
}

// TestListStyleTypeGrammar: Lists 3 section 3.3 and Counter Styles 3 section
// 6, an invalid list-style-type is dropped and the earlier declaration stands.
func TestListStyleTypeGrammar(t *testing.T) {
	invalid := []string{
		"symbols(a b c)", "symbols(alphabetic a b c)", "symbols(numeric 0 1 2)", "symbols(additive 'a' 'b')",
		"symbols(fixed)", "symbols(alphabetic 'a')", "symbols(numeric '0')", "symbols()", "symbols(foo 'a')",
		"symbols(cyclic 'a' x)", "foo bar", "default", "initial2 'x'", "'a' 'b'", "none none", "1", "red url(x.png)",
	}
	for _, v := range invalid {
		if got := get(t, `<div id=x style="list-style-type:lower-greek;list-style-type:`+v+`"></div>`, "list-style-type")[0]; got != "lower-greek" {
			t.Errorf("list-style-type: %s accepted: %q", v, got)
		}
	}
	valid := map[string]string{
		"symbols('a' 'b')":          `symbols("a" "b")`,
		"SYMBOLS(CYCLIC 'a')":       `symbols(cyclic "a")`,
		"symbols(fixed 'a')":        `symbols(fixed "a")`,
		"symbols(numeric '0' '1')":  `symbols(numeric "0" "1")`,
		"symbols(url(a.png) 'b')":   `symbols(url("a.png") "b")`,
		"'x'":                       `"x"`,
		"none":                      "none",
		"upper-roman":               "upper-roman",
		"--my-style":                "--my-style",
		"symbols(symbolic 'a' 'b')": `symbols(symbolic "a" "b")`,
	}
	for v, want := range valid {
		if got := get(t, `<div id=x style="list-style-type:lower-greek;list-style-type:`+v+`"></div>`, "list-style-type")[0]; got != want {
			t.Errorf("list-style-type: %s = %q, want %q", v, got, want)
		}
	}
	// The shorthand checks its type component the same way.
	if got := get(t, `<div id=x style="list-style-type:square;list-style:symbols(alphabetic 'a') inside"></div>`, "list-style-type", "list-style-position"); got[0] != "square" || got[1] != "outside" {
		t.Errorf("list-style with a bad symbols(): %q", got)
	}
}

// TestSourceTellsUAFromAuthor: the origin of the winning declaration is
// ComputedStyle.Source; an author counter-reset on an ol is told from the
// user agent's.
func TestSourceTellsUAFromAuthor(t *testing.T) {
	doc, st := styled(t, `<ol id=u reversed></ol><ol id=a reversed style="counter-reset:list-item"></ol><style>#s{counter-reset:list-item}</style><ol id=s reversed></ol>`, onehtml.StyleContext{})
	want := map[string]onehtml.Origin{"u": onehtml.OriginUserAgent, "a": onehtml.OriginAuthor, "s": onehtml.OriginAuthor}
	for id, o := range want {
		src, ok := st.ComputedStyle(byID(t, doc, id)).Source("counter-reset")
		if !ok || src.Origin != o {
			t.Errorf("#%s: counter-reset source %+v, want origin %v", id, src, o)
		}
	}
}

// TestBackgroundThreeValuePosition: Backgrounds 3 section 3.6 allows three
// values only when keywords lead, so the shorthand with 0 0 1em is dropped.
func TestBackgroundThreeValuePosition(t *testing.T) {
	props := []string{"background-position-x", "background-position-y", "background-repeat", "background-attachment"}
	bad := []string{
		"0 0 1em linear-gradient(red,red) repeat-x fixed", "0 0 1em", "left 10px 20px", "10px 20px 30px 40px", "left right", "top bottom",
		"left 10px top 20px right", "10px left",
	}
	for _, v := range bad {
		for _, decl := range []string{"background", "background-position"} {
			got := get(t, `<div id=x style="background-position:3px 4px;`+decl+`:`+v+`"></div>`, props[:2]...)
			if got[0] != "3px" || got[1] != "4px" {
				t.Errorf("%s: %s accepted: x=%q y=%q", decl, v, got[0], got[1])
			}
		}
	}
	good := []struct{ v, x, y string }{
		{"left 10px top", "10px", "0%"},
		{"top 10px left", "0%", "10px"},
		{"right 10px bottom 20px", "calc(100% - 10px)", "calc(100% - 20px)"},
		{"left center 5px", "", ""},
		{"10px 20px", "10px", "20px"},
		{"center", "50%", "50%"},
	}
	for _, g := range good[:2] {
		got := get(t, `<div id=x style="background:url(a.png) `+g.v+` no-repeat"></div>`, props[:2]...)
		if got[0] != g.x || got[1] != g.y {
			t.Errorf("background: %s: x=%q y=%q, want %q %q", g.v, got[0], got[1], g.x, g.y)
		}
	}
	for _, g := range []struct{ v, x, y string }{good[2], good[4], good[5]} {
		got := get(t, `<div id=x style="background:url(a.png) `+g.v+`"></div>`, props[:2]...)
		if got[0] != g.x || got[1] != g.y {
			t.Errorf("background: %s: x=%q y=%q, want %q %q", g.v, got[0], got[1], g.x, g.y)
		}
	}
}

// TestShadowCurrentColorInherits: Color 4 section 4.4, a shadow whose colour is
// currentcolor, written or implied, passes the keyword on to its children,
// which resolve it against their own color.
func TestShadowCurrentColorInherits(t *testing.T) {
	for _, parent := range []string{"", "box-shadow:1px 2px;text-shadow:1px 2px", "box-shadow:1px 2px currentcolor;text-shadow:currentcolor 1px 2px", "box-shadow:inset 0 0 3px currentcolor, 1px 1px red;text-shadow:1px 1px red, 2px 2px currentcolor"} {
		doc, st := styled(t, `<div style="color:red;`+parent+`"><div id=x style="color:green;box-shadow:inherit;text-shadow:inherit"><i id=y style="color:blue;box-shadow:inherit"></i></div></div>`, onehtml.StyleContext{})
		x := st.ComputedStyle(byID(t, doc, "x"))
		par := st.ComputedStyle(doc.Body().FirstChild())
		if parent == "" {
			continue
		}
		for _, p := range []string{"box-shadow", "text-shadow"} {
			want := strings.ReplaceAll(par.Get(p), "rgb(255, 0, 0)", "rgb(0, 128, 0)")
			// Entries written as red stay red.
			if strings.Contains(parent, "red") {
				want = strings.Replace(want, "rgb(0, 128, 0) 1px 1px", "rgb(255, 0, 0) 1px 1px", 1)
			}
			if got := x.Get(p); got != want {
				t.Errorf("parent %q: %s = %q, want %q", parent, p, got, want)
			}
		}
		if got := st.ComputedStyle(byID(t, doc, "y")).Get("box-shadow"); strings.Contains(got, "rgb(255, 0, 0) 0px") || strings.Contains(got, "rgb(0, 128, 0) 0px 0px 3px") {
			t.Errorf("parent %q: grandchild box-shadow %q kept an ancestor's colour", parent, got)
		}
	}
}
