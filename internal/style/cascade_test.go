package style

import (
	"strings"
	"testing"
	"time"
)

func TestCustomPropertiesAndVar(t *testing.T) {
	// CSS Custom Properties 1 §3 (var()), §2.2 (cycles), §3.1 (invalid at computed-value time).
	e := styleOf("", `--a: 1px; --b: var(--a) 2px; --c: var(--c); --d: var(--nope, 7); --e: var(--x);
		--f: var(--x, a, b); --g: var(--x,); --h: var(--x, var(--a)); --p: var(--q); --q: var(--p); --p2: var(--q2, 1); --q2: var(--p2, 2);
		--ws:   spaced   out  ; --upper: ABC`)
	for name, want := range map[string]string{
		"--a": "1px", "--b": "1px 2px", "--c": "", "--d": "7", "--e": "",
		"--f": "a, b",        // the fallback is everything after the first comma
		"--g": "",            // an empty fallback is valid
		"--h": "1px",         // a fallback may hold var()
		"--p": "", "--q": "", // a cycle makes every member invalid
		"--p2": "", "--q2": "", // ... even when a fallback could have broken it (Variables 1 §2.2)
		"--ws":    "spaced   out", // surrounding whitespace is trimmed, inner is kept
		"--upper": "ABC",          // custom property values are case-sensitive
	} {
		if got := e.Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if got := e.Custom("--nothing"); got != "" {
		t.Errorf("unset custom property = %q", got)
	}
	if got := strings.Join(e.CustomNames(), ","); got != "--a,--b,--d,--f,--g,--h,--upper,--ws" {
		t.Errorf("CustomNames = %s", got)
	}

	runRows(t, []row{
		{"--a: 5px; margin-left: var(--a)", "margin-left", "5px", "substitution"},
		{"--n: 10; margin-left: calc(var(--n) * 1px)", "margin-left", "10px", "values substitute as tokens"},
		{"--n: 10; margin-left: calc(var(--n)px)", "margin-left", "0px", "§3.1: tokens do not paste (10px is not formed)"},
		{"margin-left: var(--missing, 3px)", "margin-left", "3px", "fallback"},
		{"margin-left: var(--missing)", "margin-left", "0px", "§3.1: invalid at computed-value time computes as unset (initial for margin)"},
		{"margin-left: var(--missing, inherit)", "margin-left", "0px", "Cascade 5 §7.3: a CSS-wide keyword from a fallback applies (inherit: the parent has 0px)"},
		{"--x: 1px; margin: var(--x) var(--x)", "margin-bottom", "1px", "shorthand with var() expands after substitution"},
		{"--x: 1px 2px 3px; margin: var(--x)", "margin-left", "2px", "var() may hold several shorthand values"},
		{"--x: red; border-top-color: var(--x)", "border-top-color", "rgb(255, 0, 0)", "typed property with var()"},
		{"margin-left: var(--missing, 1px", "margin-left", "1px", "unclosed var() closes at end of input (CSS Syntax §5.4.7)"},
		{"margin-left: var(notdashed)", "margin-left", "0px", "Variables 2: the name argument parses; a name that is no custom property is invalid at computed-value time"},
		{"--empty:; --u: var(--empty); margin-left: 3px", "--u", "", "an empty value substitutes as nothing"},
	})

	// Inheritance: custom properties inherit, initial resets, unset inherits.
	p := styleOf("--i: from-parent; --j: j", "--j: initial; --k: unset")
	if p.Get("--i") != "from-parent" || p.Get("--j") != "" {
		t.Errorf("inheritance: --i=%q --j=%q", p.Get("--i"), p.Get("--j"))
	}
	// A non-inherited property declared invalid by var() does not inherit; an
	// inherited one does.
	q := styleOf("color: red; margin-left: 4px", "color: var(--nope); margin-left: var(--nope)")
	if q.Get("color") != "rgb(255, 0, 0)" || q.Get("margin-left") != "0px" {
		t.Errorf("IACVT: color=%q margin-left=%q", q.Get("color"), q.Get("margin-left"))
	}
}

func TestVarBounded(t *testing.T) {
	// A billion-laughs chain: each level doubles the previous one.
	var b strings.Builder
	b.WriteString("--a0: lol lol;")
	for i := 1; i < 40; i++ {
		b.WriteString("--a" + itoa(i) + ": var(--a" + itoa(i-1) + ") var(--a" + itoa(i-1) + ");")
	}
	b.WriteString("margin-left: var(--a39)")
	start := time.Now()
	s := styleOf("", b.String())
	if got := s.Get("--a39"); got != "" {
		t.Errorf("expansion beyond the limit produced %d bytes", len(got))
	}
	if d := time.Since(start); d > 5*raceScale*time.Second {
		t.Errorf("took %v", d)
	}
	// A long dependency chain is evaluated without recursion.
	b.Reset()
	b.WriteString("--c0: 1px;")
	for i := 1; i < 20000; i++ {
		b.WriteString("--c" + itoa(i) + ": var(--c" + itoa(i-1) + ");")
	}
	if got := styleOf("", b.String()).Get("--c19999"); got != "1px" {
		t.Errorf("chain end = %q", got)
	}
	// A long cycle is detected.
	b.Reset()
	for i := 0; i < 20000; i++ {
		b.WriteString("--d" + itoa(i) + ": var(--d" + itoa((i+1)%20000) + ");")
	}
	if got := styleOf("", b.String()).Get("--d5"); got != "" {
		t.Errorf("cycle member = %q", got)
	}
}

func itoa(i int) string { return fmtNum(float64(i)) }

func TestCSSWideKeywords(t *testing.T) {
	// CSS Cascade 5 §7.
	cases := []struct{ parent, css, prop, want string }{
		{"margin-left: 4px", "margin-left: inherit", "margin-left", "4px"},
		{"margin-left: 4px", "margin-left: unset", "margin-left", "0px"}, // not inherited: initial
		{"color: red", "color: unset", "color", "rgb(255, 0, 0)"},        // inherited: inherit
		{"color: red", "color: initial", "color", "rgb(0, 0, 0)"},
		{"color: red", "color: currentcolor", "color", "rgb(255, 0, 0)"}, // Color 4 §4.4
		{"color: red", "background-color: currentcolor", "background-color", "rgb(255, 0, 0)"},
		{"font-size: 20px", "font-size: initial", "font-size", "16px"},
		{"margin-left: 4px", "margin-left: 1px; margin-left: INHERIT", "margin-left", "4px"},            // keywords are case-insensitive
		{"", "margin-left: 1px; margin-left: bogus", "margin-left", "1px"},                              // an invalid declaration is dropped
		{"", "margin-left: 1px inherit", "margin-left", "0px"},                                          // a keyword must be alone
		{"margin-left: 4px", "margin: inherit", "margin-left", "4px"},                                   // a shorthand takes the keyword for all longhands
		{"margin-left: 4px; margin-top: 3px", "margin: 1px; margin-left: revert", "margin-left", "0px"}, // revert with nothing below: unset
		{"", "color: red; all: initial", "color", "rgb(0, 0, 0)"},                                       // all resets every property
		{"--v: 1", "all: initial", "--v", "1"},                                                          // all does not touch custom properties (Variables 1 §2)
		{"", "all: red", "color", "rgb(0, 0, 0)"},                                                       // all takes only a keyword
	}
	for _, c := range cases {
		if got := styleOf(c.parent, c.css).Get(c.prop); got != c.want {
			t.Errorf("{%s} / {%s}: %s = %q, want %q", c.parent, c.css, c.prop, got, c.want)
		}
	}
}

func TestRevertAndLayers(t *testing.T) {
	// CSS Cascade 5 §7.3 (revert) and §7.4 (revert-layer): declarations arrive in
	// ascending precedence with their group and layer.
	mk := func(group, layer int32, css string) []*Declaration {
		ds := ParseInline(css)
		for _, d := range ds {
			d.Group, d.Layer, d.LayerOrder = group, layer, layer
		}
		return ds
	}
	var ds []*Declaration
	ds = append(ds, mk(0, 0, "margin-left: 1px; margin-top: 10px")...) // user agent
	ds = append(ds, mk(1, 0, "margin-left: 2px")...)                   // user
	ds = append(ds, mk(2, 0, "margin-left: 3px")...)                   // author, layer 0
	ds = append(ds, mk(2, 1, "margin-left: 4px; margin-top: revert-layer")...)
	ds = append(ds, mk(2, 1, "margin-right: 5px")...)
	s := Compute(nil, nil, ds)
	if got := s.Get("margin-left"); got != "4px" {
		t.Errorf("plain winner = %q", got)
	}
	if got := s.Get("margin-top"); got != "10px" {
		t.Errorf("revert-layer to the user-agent value = %q", got)
	}
	ds = append(mk(0, 0, "margin-left: 1px"), mk(1, 0, "margin-left: 2px")...)
	ds = append(ds, mk(2, 0, "margin-left: 3px")...)
	ds = append(ds, mk(2, 1, "margin-left: revert-layer")...)
	if got := Compute(nil, nil, ds).Get("margin-left"); got != "3px" {
		t.Errorf("revert-layer inside the author origin = %q, want the lower layer's 3px", got)
	}
	ds[len(ds)-1] = mk(2, 1, "margin-left: revert")[0]
	if got := Compute(nil, nil, ds).Get("margin-left"); got != "2px" {
		t.Errorf("revert = %q, want the user origin's 2px", got)
	}
}

func TestRelativeUnitsAndInheritance(t *testing.T) {
	// em refers to the element's own computed font-size, except in font-size
	// itself, where it refers to the parent's (Values 4 §6.1; Fonts 4 §2.5).
	p := "font-size: 20px"
	runRows2(t, p, []row{
		{"font-size: 2em", "font-size", "40px", "em in font-size is the parent's"},
		{"font-size: 150%", "font-size", "30px", "percentages of the parent's"},
		{"font-size: 2em; margin-left: 1em", "margin-left", "40px", "em elsewhere is the element's own"},
		{"font-size: larger", "font-size", "24px", "Fonts 4 §2.5: larger scales by 1.2"},
		{"font-size: smaller", "font-size", "16.6667px", "Fonts 4 §2.5"},
		{"font-size: xx-large", "font-size", "32px", "absolute-size keyword table"},
		{"font-size: x-small", "font-size", "10px", "absolute-size keyword table"},
		{"font-size: calc(10px + 1em)", "font-size", "30px", "calc in font-size"},
		{"font-size: -1px", "font-size", "20px", "negative font sizes are invalid; inherited"},
		{"", "font-size", "20px", "font-size inherits"},
		{"margin-left: 1rem", "margin-left", "16px", "rem is the root element's font size"},
		{"line-height: 150%", "line-height", "30px", "Inline 3: percentage line-height computes to a length"},
		{"line-height: 1.5", "line-height", "30px", "a number reads as the length it multiplies out to"},
		{"line-height: normal", "line-height", "normal", "keyword"},
	})
	// rem follows the root, not the parent.
	root := Compute(nil, nil, ParseInline("font-size: 10px"))
	mid := Compute(nil, root, ParseInline("font-size: 30px"))
	el := Compute(nil, mid, ParseInline("margin-left: 2rem"))
	if got := el.Get("margin-left"); got != "20px" {
		t.Errorf("2rem under a 10px root = %q", got)
	}
}

func runRows2(t *testing.T, parent string, rows []row) {
	t.Helper()
	for _, r := range rows {
		if got := styleOf(parent, r.css).Get(r.prop); got != r.want {
			t.Errorf("{%s}: %s = %q, want %q (%s)", r.css, r.prop, got, r.want, r.clause)
		}
	}
}

func TestShorthandExpansion(t *testing.T) {
	runRows(t, []row{
		// CSS Box 4 / Cascade 5 §6.1: 1-4 value expansion, later longhands win.
		{"margin: 1px 2px 3px 4px", "margin-top", "1px", "four values"},
		{"margin: 1px 2px 3px 4px", "margin-left", "4px", "four values"},
		{"margin: 1px 2px 3px", "margin-left", "2px", "three values: left = right"},
		{"margin: 1px 2px", "margin-bottom", "1px", "two values: bottom = top"},
		{"margin: 1px", "margin-right", "1px", "one value"},
		{"margin: 1px; margin-top: 5px", "margin-top", "5px", "longhand after shorthand"},
		{"margin-top: 5px; margin: 1px", "margin-top", "1px", "shorthand after longhand resets it"},
		{"margin: 1px 2px 3px 4px", "margin", "1px 2px 3px 4px", "CSSOM shorthand serialization"},
		{"margin: 1px 2px 1px 2px", "margin", "1px 2px", "shortest form"},
		{"margin: 1px", "margin", "1px", "shortest form"},
		{"margin: auto", "margin-left", "auto", "auto margins"},
		{"margin: 1px 2px 3px 4px 5px", "margin-top", "0px", "five values are invalid"},
		{"padding: 1px -2px", "padding-top", "0px", "one invalid part drops the whole declaration"},
		{"inset: 1px 2px", "left", "2px", "inset sets the offsets"},
		{"overflow: hidden auto", "overflow-x", "hidden", "Overflow 3 §3.1 x then y"},
		{"overflow: hidden auto", "overflow-y", "auto", "Overflow 3 §3.1"},
		{"overflow: hidden auto", "overflow", "hidden auto", "CSSOM serialization of a pair"},
		{"overflow: scroll", "overflow", "scroll", "equal pair serializes as one"},
		{"overflow-x: visible; overflow-y: hidden", "overflow-x", "auto", "Overflow 3 §3.1: visible next to a scrolling axis computes to auto"},
		{"overflow-x: clip; overflow-y: hidden", "overflow-x", "clip", "clip stays clip"},
		{"border: 2px solid red", "border-left-width", "2px", "Backgrounds 3 §4.4"},
		{"border: 2px solid red", "border-bottom-style", "solid", "Backgrounds 3 §4.4"},
		{"border: 2px solid red", "border-right-color", "rgb(255, 0, 0)", "Backgrounds 3 §4.4"},
		{"border: red 2px", "border-top-width", "0px", "style omitted resets to none, which makes the width 0 (§4.2)"},
		{"border: solid", "border-top-width", "3px", "width omitted is medium"},
		{"border: solid; border-top-width: 1px", "border-top-width", "1px", "longhand after shorthand"},
		{"border-top: 1px dotted blue", "border-top-color", "rgb(0, 0, 255)", "side shorthand"},
		{"border-top: 1px dotted blue", "border-bottom-width", "0px", "only that side"},
		{"border: 1px solid red solid", "border-top-width", "0px", "a repeated component invalidates the declaration"},
		{"border-width: 1px 2px; border-style: solid", "border-left-width", "2px", "border-width box expansion"},
		{"border-color: red blue", "border-bottom-color", "rgb(255, 0, 0)", "border-color box expansion"},
		{"outline: 2px dashed blue", "outline-width", "2px", "UI 4 §4"},
		{"outline: 2px dashed blue", "outline-color", "rgb(0, 0, 255)", "UI 4 §4"},
		{"outline: auto", "outline-style", "auto", "UI 4 §4.2"},
		{"outline-width: 5px", "outline-width", "5px", "UI 4: the width does not depend on the outline style"},
		{"outline-style: solid; outline-width: thick", "outline-width", "5px", "thick = 5px (Backgrounds 3 §4.2)"},
		{"outline-style: solid; outline-width: thin", "outline-width", "1px", "thin = 1px"},
		{"font: italic bold 12px/1.5 Georgia, serif", "font-style", "italic", "Fonts 4 §3.7"},
		{"font: italic bold 12px/1.5 Georgia, serif", "font-weight", "700", "Fonts 4 §3.7"},
		{"font: italic bold 12px/1.5 Georgia, serif", "font-size", "12px", "Fonts 4 §3.7"},
		{"font: italic bold 12px/1.5 Georgia, serif", "line-height", "18px", "Fonts 4 §3.7"},
		{"font: italic bold 12px/1.5 Georgia, serif", "font-family", "Georgia, serif", "Fonts 4 §3.7"},
		{"font: 12px serif", "font-weight", "400", "omitted parts reset to initial"},
		{"font: 12px", "font-size", "16px", "a font without a family is invalid"},
		{"font-weight: bold; font: 12px serif", "font-weight", "400", "font resets font-weight"},
		{"font: oblique 10deg 12px serif", "font-style", "oblique 10deg", "oblique with an angle"},
		{"background: url(a.png) no-repeat red", "background-color", "rgb(255, 0, 0)", "Backgrounds 3 §2.10"},
		{"background: url(a.png) no-repeat red", "background-image", `url("a.png")`, "Backgrounds 3 §2.10"},
		{"background: url(a.png) no-repeat red", "background-repeat", "no-repeat", "Backgrounds 3 §2.10"},
		{"background: #fff", "background-image", "none", "omitted parts are initial"},
		{"background: left top / cover", "background-size", "cover", "position / size"},
		{"background: left top / cover", "background-position-x", "0%", "position"},
		{"background: none, #00f", "background-color", "rgb(0, 0, 255)", "the color belongs to the last layer"},
		{"border-radius: 1px 2px / 3px 4px", "border-top-left-radius", "1px 3px", "Backgrounds 3 §5.5"},
		{"border-radius: 1px 2px / 3px 4px", "border-top-right-radius", "2px 4px", "Backgrounds 3 §5.5"},
		{"text-decoration: underline red wavy", "text-decoration-color", "rgb(255, 0, 0)", "Text Decoration 3 §2"},
		{"text-decoration: underline red wavy", "text-decoration-style", "wavy", "Text Decoration 3 §2"},
		{"text-decoration: underline overline", "text-decoration-line", "underline overline", "multiple lines"},
	})
}

func TestDisplayAndPosition(t *testing.T) {
	// CSS Display 3 §2 (two-value syntax, legacy keywords) and §2.7 (blockification).
	runRows(t, []row{
		{"display: block flow", "display", "block", "§2.8 legacy keyword"},
		{"display: flow inline", "display", "inline", "keywords in any order"},
		{"display: inline flow-root", "display", "inline-block", "§2.8"},
		{"display: block flex", "display", "flex", "§2.8"},
		{"display: inline flex", "display", "inline-flex", "§2.8"},
		{"display: inline grid", "display", "inline-grid", "§2.8"},
		{"display: list-item", "display", "list-item", "§2.1"},
		{"display: inline list-item", "display", "inline list-item", "§2.1"},
		{"display: block flow list-item", "display", "list-item", "§2.1"},
		{"display: block block", "display", "inline", "two outside keywords are invalid; initial"},
		{"display: flex grid", "display", "inline", "two inside keywords are invalid"},
		{"display: none", "display", "none", "§2.5"},
		{"display: contents", "display", "contents", "§2.5"},
		{"display: table-cell", "display", "table-cell", "§2.6"},
		{"display: inline; float: left", "display", "block", "§2.7: floats are blockified"},
		{"display: inline-block; position: absolute", "display", "block", "§2.7: absolute positioning blockifies"},
		{"display: inline; position: fixed", "display", "block", "§2.7"},
		{"display: inline; position: relative", "display", "inline", "relative positioning does not"},
		{"display: inline-flex; float: right", "display", "flex", "§2.7"},
		{"display: none; float: left", "display", "none", "none is not blockified"},
		{"display: table-row; position: absolute", "display", "block", "§2.7 table-internal boxes"},
		{"position: STICKY", "position", "sticky", "keywords fold to lower case"},
		{"position: bogus", "position", "static", "invalid keyword"},
		{"visibility: hidden", "visibility", "hidden", "CSS2 §11.2"},
		{"visibility: collapse", "visibility", "collapse", "CSS2 §11.2"},
	})
	flex := styleOf("display: flex", "display: inline")
	if got := flex.Get("display"); got != "block" {
		t.Errorf("child of a flex container: display = %q, want block (Flexbox 1 §4)", got)
	}
	if got := styleOf("display: grid", "display: inline-block").Get("display"); got != "block" {
		t.Errorf("child of a grid container: %q", got)
	}
	if got := Compute(nil, nil, ParseInline("display: inline")).Get("display"); got != "block" {
		t.Errorf("root element: display = %q, want block (Display 3 §2.7)", got)
	}
	if got := styleOf("visibility: hidden", "").Get("visibility"); got != "hidden" {
		t.Errorf("visibility inherits: %q", got)
	}
}

func TestFontProperties(t *testing.T) {
	runRows(t, []row{
		{"font-weight: bold", "font-weight", "700", "Fonts 4 §2.2"},
		{"font-weight: 650", "font-weight", "650", "numbers 1..1000"},
		{"font-weight: 0", "font-weight", "400", "out of range is invalid"},
		{"font-weight: 1001", "font-weight", "400", "out of range is invalid"},
		{"font-weight: calc(1000 + 50)", "font-weight", "1000", "calculations clamp"},
		{`font-family: "Times New Roman", Georgia`, "font-family", "\"Times New Roman\", Georgia", "a multi-word name prints quoted"},
		{`font-family: "serif"`, "font-family", `"serif"`, "a quoted generic name must stay quoted"},
		{`font-family: "1abc"`, "font-family", `"1abc"`, "a word that is not an identifier keeps the quotes"},
		{"font-family: Foo  Bar", "font-family", "\"Foo Bar\"", "whitespace between identifiers collapses; the name prints quoted"},
		{"font-family: a,,b", "font-family", "serif", "an empty family is invalid"},
		{"font-style: oblique 100deg", "font-style", "normal", "oblique angle range is -90..90"},
		{"font-style: oblique", "font-style", "oblique", "keyword alone"},
	})
	// bolder and lighter depend on the inherited weight (Fonts 4 §2.2 table).
	for _, c := range []struct{ parent, css, want string }{
		{"font-weight: 100", "font-weight: bolder", "400"},
		{"font-weight: 400", "font-weight: bolder", "700"},
		{"font-weight: 600", "font-weight: bolder", "900"},
		{"font-weight: 400", "font-weight: lighter", "100"},
		{"font-weight: 600", "font-weight: lighter", "400"},
		{"font-weight: 800", "font-weight: lighter", "700"},
	} {
		if got := styleOf(c.parent, c.css).Get("font-weight"); got != c.want {
			t.Errorf("%s then %s = %q, want %q", c.parent, c.css, got, c.want)
		}
	}
}

func TestUntypedAndUnknown(t *testing.T) {
	runRows(t, []row{
		{"content: 'a'  \"b\"", "content", `"a" "b"`, "strings serialize with double quotes"},
		{"content: none", "content", "none", "keyword"},
		{"background-image: url( x.png )", "background-image", `url("x.png")`, "url() serializes with a quoted argument"},
		{"clip: rect(1px 2px 3px 4px)", "clip", "rect(1px, 2px, 3px, 4px)", "Masking 1 §6.1"},
		{"clip: rect(1px, auto, 3px, 4em)", "clip", "rect(1px, auto, 3px, 64px)", "Masking 1 §6.1"},
		{"clip: rect(1px, 2px)", "clip", "auto", "too few arguments are invalid"},
		{"clip-path: circle(50%  at 0 0)", "clip-path", "circle(50% at 0 0)", "untyped: whitespace normalized"},
		{"transition: opacity 1s, color 2s", "transition", "opacity 1s, color 2s", "a shorthand without a grammar keeps its text"},
		{"speak: never", "speak", "never", "keyword-only syntax from the property table"},
		{"speak: bogus", "speak", "auto", "keyword-only syntax validates"},
		{"pointer-events: none", "pointer-events", "none", "SVG 2 §"},
		{"no-such-property: 1", "no-such-property", "", "unknown properties are not known"},
		{"-webkit-align-items: center", "align-items", "center", "legacy aliases resolve to their property"},
	})
	if _, ok := Lookup("COLOR"); !ok {
		t.Error("Lookup is ASCII case-insensitive")
	}
	if p, _ := Lookup("margin"); !p.IsShorthand() || p.Inherited() {
		t.Error("margin is a non-inherited shorthand")
	}
	if p, _ := Lookup("color"); !p.Inherited() {
		t.Error("color inherits")
	}
	if p, _ := Lookup("font-size"); p.Initial() != "medium" {
		t.Errorf("font-size initial = %q", p.Initial())
	}
}

func TestStyleTableDedup(t *testing.T) {
	tab := NewTable(nil)
	root := tab.Compute(nil, nil)
	d1 := ParseInline("color: red; margin-left: 1em")
	a := tab.Compute(root, d1)
	b := tab.Compute(root, d1)
	if a != b {
		t.Error("same parent and declarations must share one style")
	}
	other := tab.Compute(a, d1)
	if other == a {
		t.Error("a different parent must not share a style (em and currentcolor resolve against it)")
	}
	if tab.Len() != 3 {
		t.Errorf("table holds %d styles, want 3", tab.Len())
	}
	if got := a.Get("margin-left"); got != "16px" {
		t.Errorf("margin-left = %q", got)
	}
}

func TestImportantAndDeclarations(t *testing.T) {
	ds := ParseInline("color: red !important; margin: 1px; bad; --x: 1 ; width: ")
	var names []string
	for _, d := range ds {
		n := d.Name()
		if d.Important {
			n += "!"
		}
		names = append(names, n)
	}
	if got := strings.Join(names, ","); got != "color!,margin,--x" {
		t.Errorf("declarations = %s (an empty or malformed one must be dropped)", got)
	}
}

func TestHostileValues(t *testing.T) {
	// Long untyped lists, many declarations and huge shorthand values stay linear.
	start := time.Now()
	long := "transition: " + strings.Repeat("a ,", 200000) + "b"
	_ = computed(long, "transition")
	if got := computed("will-change: a  ,   b", "will-change"); got != "a, b" {
		t.Errorf("comma normalization: %q", got)
	}
	_ = computed("margin: "+strings.Repeat("1px ", 100000), "margin-left")
	_ = computed("font: "+strings.Repeat("bold ", 100000)+"12px serif", "font-size")
	_ = computed("background: "+strings.Repeat("url(a) ,", 50000)+"red", "background-color")
	_ = computed("border: "+strings.Repeat("1px ", 100000), "border-top-width")
	_ = computed("font-family: "+strings.Repeat("a b c,", 100000)+"d", "font-family")
	if d := time.Since(start); d > 10*raceScale*time.Second {
		t.Errorf("hostile values took %v", d)
	}
}
