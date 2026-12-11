package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

func TestSpecified(t *testing.T) {
	doc, st := styled(t, `<style>
#a{color:CanvasText;background-color:red !important;border-color:Highlight red;outline-color:currentcolor;caret-color:inherit}
#b{--c:LinkText;color:var(--c);background-color:var(--missing);fill:var(--w,revert)}
#c{color:revert;stroke:unset;border-top-color:INITIAL}
#d{border-inline-start-color:ButtonBorder}
</style><div id=a><i id=a2>x</i></div><div id=b></div><div id=c></div><div id=d></div><a id=l href=x>l</a>`, onehtml.StyleContext{})
	get := func(id, prop string) onehtml.Specified { return st.ComputedStyle(byID(t, doc, id)).Specified(prop) }
	for _, c := range []struct {
		id, prop string
		want     onehtml.Specified
	}{
		{"a", "color", onehtml.Specified{Kind: onehtml.SpecifiedSystemColor, SystemColor: "canvastext", Origin: onehtml.OriginAuthor}},
		{"a", "background-color", onehtml.Specified{Kind: onehtml.SpecifiedValue, Origin: onehtml.OriginAuthor, Important: true}},
		{"a", "border-top-color", onehtml.Specified{Kind: onehtml.SpecifiedSystemColor, SystemColor: "highlight", Origin: onehtml.OriginAuthor}},
		{"a", "border-right-color", onehtml.Specified{Kind: onehtml.SpecifiedValue, Origin: onehtml.OriginAuthor}},
		{"a", "outline-color", onehtml.Specified{Kind: onehtml.SpecifiedCurrentColor, Origin: onehtml.OriginAuthor}},
		{"a", "caret-color", onehtml.Specified{Kind: onehtml.SpecifiedCSSWide, Keyword: "inherit", Origin: onehtml.OriginAuthor}},
		{"a2", "color", onehtml.Specified{}},
		{"a", "border-color", onehtml.Specified{}}, // a shorthand reports through its longhands
		{"b", "color", onehtml.Specified{Kind: onehtml.SpecifiedSystemColor, SystemColor: "linktext", Origin: onehtml.OriginAuthor}},
		{"b", "background-color", onehtml.Specified{}}, // invalid at computed-value time
		{"b", "fill", onehtml.Specified{Kind: onehtml.SpecifiedCSSWide, Keyword: "revert", Origin: onehtml.OriginAuthor}},
		{"c", "color", onehtml.Specified{Kind: onehtml.SpecifiedCSSWide, Keyword: "revert", Origin: onehtml.OriginAuthor}},
		{"c", "stroke", onehtml.Specified{Kind: onehtml.SpecifiedCSSWide, Keyword: "unset", Origin: onehtml.OriginAuthor}},
		{"c", "border-top-color", onehtml.Specified{Kind: onehtml.SpecifiedCSSWide, Keyword: "initial", Origin: onehtml.OriginAuthor}},
		{"d", "border-left-color", onehtml.Specified{Kind: onehtml.SpecifiedSystemColor, SystemColor: "buttonborder", Origin: onehtml.OriginAuthor}},
		{"d", "border-inline-start-color", onehtml.Specified{Kind: onehtml.SpecifiedSystemColor, SystemColor: "buttonborder", Origin: onehtml.OriginAuthor}},
		{"d", "--c", onehtml.Specified{}},
		{"d", "no-such-property", onehtml.Specified{}},
	} {
		if got := get(c.id, c.prop); got != c.want {
			t.Errorf("#%s %s = %+v, want %+v", c.id, c.prop, got, c.want)
		}
	}
	var nilStyle *onehtml.ComputedStyle
	if nilStyle.Specified("color") != (onehtml.Specified{}) {
		t.Error("nil style")
	}
	// The user agent sheet's own colour for a link is a system colour under forced colors.
	doc, st = styled(t, `<a id=l href=x>l</a>`, onehtml.StyleContext{ApplyForcedColors: true, ForcedColors: true})
	if got := st.ComputedStyle(byID(t, doc, "l")).Specified("color"); got.Kind != onehtml.SpecifiedSystemColor || got.Origin != onehtml.OriginUserAgent {
		t.Errorf("forced link color = %+v", got)
	}
}

func TestSpecifiedAllocs(t *testing.T) {
	doc, st := styled(t, `<style>#a{color:CanvasText;border-color:HIGHLIGHT red}</style><div id=a></div>`, onehtml.StyleContext{})
	cs := st.ComputedStyle(byID(t, doc, "a"))
	if n := testing.AllocsPerRun(100, func() { cs.Specified("color"); cs.Specified("border-top-color") }); n != 0 {
		t.Errorf("allocs = %v", n)
	}
}

// A system color the author wrote survives forced colors on every adjusted
// property, however important; any other color is replaced, including one
// inherited through an element that opted out (Color Adjust 1 section 3.1).
func TestForcedKeepsAuthorSystemColors(t *testing.T) {
	doc, st := styled(t, `<style>
#a{color:Highlight !important;background-color:Field;border:2px solid LinkText;outline:1px solid GrayText;column-rule:1px solid GrayText;text-decoration:underline Highlight;caret-color:Highlight;fill:Highlight;stroke:LinkText}
#b{--c:Highlight;color:var(--c);border-color:LinkText red}
#c{color:color-mix(in srgb,CanvasText,Canvas)}
#n{forced-color-adjust:none;color:red;caret-color:red;fill:red}#n2{forced-color-adjust:auto}
#n3{forced-color-adjust:auto;color:inherit}
</style><div id=a>x</div><div id=b>x</div><div id=c>x</div><div id=n><i id=n2>x</i><i id=n3>y</i></div>`,
		onehtml.StyleContext{ApplyForcedColors: true, ForcedColors: true})
	for _, c := range []struct{ id, prop, want string }{
		{"a", "color", "rgb(55, 0, 110)"},
		{"a", "border-top-color", "rgb(0, 0, 159)"},
		{"a", "outline-color", "rgb(96, 0, 0)"},
		{"a", "column-rule-color", "rgb(96, 0, 0)"},
		{"a", "text-decoration-color", "rgb(55, 0, 110)"},
		{"a", "caret-color", "rgb(55, 0, 110)"},
		{"a", "fill", "Highlight"},
		{"b", "color", "rgb(55, 0, 110)"},
		{"b", "border-top-color", "rgb(0, 0, 159)"},
		{"b", "border-right-color", "rgb(0, 0, 0)"},
		{"c", "color", "rgb(0, 0, 0)"},
		{"n", "color", "rgb(255, 0, 0)"},
		{"n2", "color", "rgb(0, 0, 0)"},
		{"n2", "caret-color", "rgb(0, 0, 0)"},
		{"n2", "fill", "CanvasText"},
		{"n3", "color", "rgb(0, 0, 0)"},
	} {
		if got := st.ComputedStyle(byID(t, doc, c.id)).Get(c.prop); got != c.want {
			t.Errorf("#%s %s = %q, want %q", c.id, c.prop, got, c.want)
		}
	}
}

// Under forced colors Specified still describes what the author wrote, and
// Forced says whether forcing replaced it.
func TestSpecifiedUnderForcedColors(t *testing.T) {
	doc, st := styled(t, `<style>#a{color:CanvasText} #b{color:red} #c{color:Highlight} a.k{color:CanvasText}</style><a id=k class=k href=x>l</a><div id=a>x</div><div id=b>x</div><div id=c>x</div>`, onehtml.StyleContext{ApplyForcedColors: true, ForcedColors: true})
	get := func(id string) onehtml.Specified { return st.ComputedStyle(byID(t, doc, id)).Specified("color") }
	if g := get("a"); g.Kind != onehtml.SpecifiedSystemColor || g.SystemColor != "canvastext" || g.Forced {
		t.Errorf("author CanvasText = %+v", g)
	}
	if g := get("b"); g.Kind != onehtml.SpecifiedValue || !g.Forced || g.Origin != onehtml.OriginAuthor {
		t.Errorf("author red = %+v", g)
	}
	if g := get("k"); g.Kind != onehtml.SpecifiedSystemColor || g.SystemColor != "canvastext" || g.Forced {
		t.Errorf("author CanvasText link = %+v", g)
	}
	if g := get("c"); g.Kind != onehtml.SpecifiedSystemColor || g.SystemColor != "highlight" || g.Forced {
		t.Errorf("author Highlight = %+v", g)
	}
}
