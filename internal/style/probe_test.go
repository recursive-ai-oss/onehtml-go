package style

import (
	"strings"
	"testing"
)

func lhString(l []Longhand) string {
	var b strings.Builder
	for _, x := range l {
		b.WriteString(x.Name + "=" + x.Value + ";")
	}
	return b.String()
}

func TestExpandShorthandGrammars(t *testing.T) {
	for _, c := range []struct{ prop, in, status, want string }{
		{"flex", "2", "expanded", "flex-grow=2;flex-shrink=1;flex-basis=0%;"},
		{"flex", "none", "expanded", "flex-grow=0;flex-shrink=0;flex-basis=auto;"},
		{"flex", "1 2 10px", "expanded", "flex-grow=1;flex-shrink=2;flex-basis=10px;"},
		{"flex", "10px 2", "expanded", "flex-grow=2;flex-shrink=1;flex-basis=10px;"},
		{"flex", "1 2 3 4", "invalid", ""},
		{"flex-flow", "wrap column", "expanded", "flex-direction=column;flex-wrap=wrap;"},
		{"flex-flow", "row row", "invalid", ""},
		{"flex-flow", "column wrap balance", "expanded", "flex-direction=column;flex-wrap=wrap balance;"},
		{"flex-flow", "balance column wrap", "invalid", ""},
		{"white-space", "pre-line", "expanded", "white-space-collapse=preserve-breaks;text-wrap-mode=wrap;"},
		{"text-wrap", "balance", "expanded", "text-wrap-mode=wrap;text-wrap-style=balance;"},
		{"list-style", "url(a.png) inside", "expanded", "list-style-type=initial;list-style-position=inside;list-style-image=url(a.png);"},
		{"list-style", "none", "expanded", "list-style-type=none;list-style-position=initial;list-style-image=none;"},
		{"list-style", "none none", "expanded", "list-style-type=none;list-style-position=initial;list-style-image=none;"},
		{"list-style", "none none none", "invalid", ""},
		{"list-style", "disc square", "invalid", ""},
		{"background-position", "right 10px bottom 5px", "expanded", "background-position-x=right 10px;background-position-y=bottom 5px;"},
		{"background-position", "top left, 5px", "expanded", "background-position-x=left, 5px;background-position-y=top, center;"},
		{"background-position", "left right", "invalid", ""},
		{"transition", "opacity 1s ease-in 2s, color .5s", "expanded",
			"transition-property=opacity, color;transition-duration=1s, .5s;transition-timing-function=ease-in, ease;transition-delay=2s, 0s;transition-behavior=normal, normal;"},
		{"transition", "-1s opacity", "invalid", ""},
		{"transition", "none, opacity 1s", "invalid", ""},
		{"animation", "spin 2s linear infinite", "expanded",
			"animation-name=spin;animation-duration=2s;animation-timing-function=linear;animation-delay-start=0s;animation-iteration-count=infinite;animation-direction=normal;animation-fill-mode=none;animation-play-state=running;animation-delay-end=initial;animation-timeline=initial;animation-range-start=initial;animation-range-end=initial;animation-trigger=initial;"},
		{"animation", "a b", "invalid", ""},
		{"animation-delay", "1s 2s, 3s", "expanded", "animation-delay-start=1s, 3s;animation-delay-end=2s, 0s;"},
		{"animation-delay", "1s 2s 3s", "invalid", ""},
		{"margin", "var(--x)", "pending-substitution", ""},
		{"color", "red", "not-shorthand", ""},
	} {
		st, lh := ExpandShorthand(c.prop, c.in)
		if st != c.status {
			t.Errorf("%s: %s: status %q, want %q", c.prop, c.in, st, c.status)
			continue
		}
		if c.want != "" && lhString(lh) != c.want {
			t.Errorf("%s: %s:\n got %s\nwant %s", c.prop, c.in, lhString(lh), c.want)
		}
	}
	// A nested shorthand left at its initial value is replaced by its own
	// longhands, each once; the legacy name of font-width is used.
	_, lh := ExpandShorthand("font", "12px serif")
	seen := map[string]bool{}
	for _, l := range lh {
		if seen[l.Name] {
			t.Errorf("font expands %s twice", l.Name)
		}
		seen[l.Name] = true
	}
	if !seen["font-variant-caps"] || seen["font-variant"] || !seen["font-stretch"] || seen["font-width"] {
		t.Errorf("font longhands: %s", lhString(lh))
	}
}

func TestValidDeclarationGrammars(t *testing.T) {
	for _, c := range []struct {
		prop, v string
		ok      bool
	}{
		{"animation-timing-function", "steps(4, jump-end), ease", true},
		{"animation-timing-function", "steps(1, jump-none)", false},
		{"animation-timing-function", "cubic-bezier(0.1, -1, 0.9, 2)", true},
		{"animation-timing-function", "cubic-bezier(2, 0, 1, 1)", false},
		{"animation-timing-function", "linear(0, 0.5 50%, 1)", true},
		{"animation-timing-function", "linear(0)", false},
		{"animation-timing-function", "ease,", false},
		{"animation-iteration-count", "infinite, 2.5", true},
		{"animation-iteration-count", "-1", false},
		{"animation-name", "'a', x", true},
		{"animation-name", "x, initial", false},
		{"animation-duration", "-1s", false},
		{"animation-duration", "auto, 1s", true},
		{"transition-property", "none, opacity", false},
		{"transition-property", "all", true},
		{"transition-duration", "-1s", false},
		{"transition-delay", "-1s", true},
		{"content", "'a' attr(x) counter(c) / 'alt'", true},
		{"content", "counter()", false},
		{"content", "open-quote /", false},
		{"content", "normal 'a'", false},
		{"background-image", "url(a.png), none", true},
		{"background-image", "url(a.png) none", false},
		{"clip-path", "circle(50%) border-box", true},
		{"clip-path", "border-box padding-box", false},
		{"speak-as", "spell-out digits", true},
		{"speak-as", "literal-punctuation no-punctuation", false},
		{"position", "running(header)", true},
		{"position", "running()", false},
		{"outline-style", "hidden", false},
		{"outline-style", "auto", true},
	} {
		if got := ValidDeclaration(c.prop, c.v); got != c.ok {
			t.Errorf("%s: %s = %v, want %v", c.prop, c.v, got, c.ok)
		}
	}
}

func TestParseQuantityContexts(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	for _, c := range []struct {
		in    string
		o     QuantityOptions
		valid bool
		css   string
		res   float64
	}{
		{"10vi", QuantityOptions{Allow: []string{"length"}, Context: LengthContext{ViewportWidth: 800, ViewportHeight: 600, VerticalWritingMode: true}}, true, "10vi", 60},
		{"10lvw", QuantityOptions{Allow: []string{"length"}, Context: LengthContext{ViewportWidth: 800, LargeWidth: 1000}}, true, "10lvw", 100},
		{"10cqw", QuantityOptions{Allow: []string{"length"}, Context: LengthContext{ContainerWidth: 200}}, true, "10cqw", 20},
		{"2ex", QuantityOptions{Allow: []string{"length"}, Context: LengthContext{ExRatio: 0.625}}, true, "2ex", 20},
		{"clamp(10px, 50%, 100px)", QuantityOptions{Allow: []string{"length-percentage"}, PercentBase: f(300)}, true, "calc(clamp(10px, 50%, 100px))", 100},
		{"1PX", QuantityOptions{Allow: []string{"length"}}, true, "1px", 1},
		{"5.5", QuantityOptions{Allow: []string{"integer"}}, false, "", 0},
		{"0", QuantityOptions{Allow: []string{"length", "unitless-zero-length"}}, true, "0", 0},
		{"-3px", QuantityOptions{Allow: []string{"length", "non-negative"}}, false, "", 0},
		{"calc(1px + 1)", QuantityOptions{Allow: []string{"length"}}, false, "", 0},
	} {
		q := ParseQuantity(c.in, c.o)
		if q.Valid != c.valid || q.Valid && (q.CSS != c.css || q.Resolved != c.res) {
			t.Errorf("%s: got %+v, want valid=%v css=%q resolved=%v", c.in, q, c.valid, c.css, c.res)
		}
	}
}

func TestGamutMapping(t *testing.T) {
	// In-gamut colours are untouched; out-of-gamut ones are mapped by reducing
	// OKLCH chroma (Color 4 section 14), which keeps more of the hue than
	// clipping each channel would. The pinned values come from this
	// implementation of that algorithm and guard against drift.
	for _, c := range []struct {
		in   string
		want [4]int
	}{
		{"color(display-p3 1 1 1)", [4]int{255, 255, 255, 255}},
		{"color(srgb 0.2 0.4 0.6)", [4]int{51, 102, 153, 255}},
		{"oklch(1 0.2 40)", [4]int{255, 255, 255, 255}},
		{"oklch(0 0.2 40)", [4]int{0, 0, 0, 255}},
		{"color(display-p3 0 1 0)", [4]int{0, 251, 41, 255}},
		{"color(display-p3 1 0 0 / 0.5)", [4]int{255, 11, 12, 128}},
		{"lab(50 100 0)", [4]int{238, 0, 125, 255}},
	} {
		got := ParseColorInfo(c.in, false, "").RGBA8
		if got != c.want {
			t.Errorf("%s: rgba8 %v, want %v", c.in, got, c.want)
		}
	}
	// Whatever the input, the result is a valid sRGB colour, and mapping a
	// mapped colour changes nothing.
	for _, in := range []string{"oklch(0.7 0.4 150)", "lch(90 150 200)", "color(rec2020 0 1 0)", "color(prophoto-rgb 1 0 0)", "lab(20 -120 120)"} {
		a := ParseColorInfo(in, false, "")
		if !a.Valid {
			t.Fatalf("%s invalid", in)
		}
		again := ParseColorInfo("rgb("+itoa3(a.RGBA8)+")", false, "")
		if again.RGBA8 != a.RGBA8 {
			t.Errorf("%s: %v maps again to %v", in, a.RGBA8, again.RGBA8)
		}
	}
}

func itoa3(v [4]int) string {
	return strings.Join([]string{fmtNum(float64(v[0])), fmtNum(float64(v[1])), fmtNum(float64(v[2]))}, " ")
}

func TestLookupPropertyAndVar(t *testing.T) {
	p := LookupProperty("MARGIN-INLINE-START")
	if !p.Known || p.LogicalGroup != "margin" {
		t.Errorf("margin-inline-start: %+v", p)
	}
	if LookupProperty("-webkit-align-items").AliasOf != "align-items" {
		t.Errorf("alias not reported")
	}
	if LookupProperty("nope").Known {
		t.Errorf("unknown property known")
	}
	out, ok, _ := SubstituteVar("1px var(--a) var(--b, 3px)", map[string]string{"--a": "2px"})
	if !ok || out != "1px 2px 3px" {
		t.Errorf("var: %q %v", out, ok)
	}
	if _, ok, _ := SubstituteVar("var(--a)", map[string]string{"--a": "var(--b)", "--b": "var(--a)"}); ok {
		t.Errorf("a cycle must be invalid")
	}
}
