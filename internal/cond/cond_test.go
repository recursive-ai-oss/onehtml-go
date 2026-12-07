package cond

import (
	"testing"

	"recursiveai.org/go/onehtml/internal/css"
)

func TestMedia(t *testing.T) {
	wide := &Env{Width: 1000, Height: 600, Scripting: true}
	narrow := &Env{Width: 500, Height: 800, Dark: true, ReducedMotion: true, Contrast: "more", ForcedColors: true}
	print := &Env{Print: true}
	cases := []struct {
		q    string
		env  *Env
		want bool
	}{
		{"", wide, true},
		{"all", wide, true},
		{"screen", wide, true},
		{"print", wide, false},
		{"print", print, true},
		{"not print", wide, true},
		{"only screen and (min-width: 900px)", wide, true},
		{"only screen and (min-width: 900px)", narrow, false},
		{"(max-width: 600px)", narrow, true},
		{"(width: 500px)", narrow, true},
		{"(width >= 500px)", narrow, true},
		{"(width > 500px)", narrow, false},
		{"(400px < width < 600px)", narrow, true},
		{"(400px <= width <= 450px)", narrow, false},
		{"(600px > width)", narrow, true},
		{"(min-width: 30em)", wide, true}, // 480px
		{"(min-width: 70em)", wide, false},
		{"(orientation: portrait)", narrow, true},
		{"(orientation: landscape)", narrow, false},
		{"(aspect-ratio: 5/8)", narrow, true},
		{"(min-aspect-ratio: 1/1)", narrow, false},
		{"(prefers-color-scheme: dark)", narrow, true},
		{"(prefers-color-scheme: dark)", wide, false},
		{"(prefers-reduced-motion: reduce)", narrow, true},
		{"(prefers-contrast: more)", narrow, true},
		{"(prefers-contrast)", narrow, true},
		{"(prefers-contrast)", wide, false},
		{"(forced-colors: active)", narrow, true},
		{"(hover: hover) and (pointer: fine)", wide, true},
		{"(color)", wide, true},
		{"(monochrome)", wide, false},
		{"(resolution >= 1dppx)", wide, true},
		{"(min-resolution: 192dpi)", wide, false},
		{"(scripting)", wide, true},
		{"(scripting)", narrow, false},
		{"(nonsense)", wide, false},
		{"not (nonsense)", wide, false}, // not unknown is unknown
		{"(width: 1000px) or (nonsense)", wide, true},
		{"(width: 1px) or (width: 1000px)", wide, true},
		{"(width: 1000px) and (height: 600px)", wide, true},
		{"(width: 1000px) and (width: 1px) or (height: 600px)", wide, false}, // and and or may not mix
		{"not ((width: 1px) or (height: 1px))", wide, true},
		{"tv", wide, false},
		{"tv, screen", wide, true},
		{"(width: 1px), (width: 1000px)", wide, true},
		{"screen and", wide, false},
		{"(min-width:", wide, false},
		{"(min-width: 1000px) and", wide, false},
		{"(min-width: 12)", wide, false},
	}
	for _, c := range cases {
		if got := MatchesText(c.q, c.env); got != c.want {
			t.Errorf("%q: got %v, want %v", c.q, got, c.want)
		}
	}
}

func TestMediaDepth(t *testing.T) {
	q := ""
	for i := 0; i < 5000; i++ {
		q += "("
	}
	q += "width"
	for i := 0; i < 5000; i++ {
		q += ")"
	}
	MatchesText(q, nil) // must return, not overflow
}

func TestSupports(t *testing.T) {
	p := &Probes{
		Declaration: func(name string, t *css.Tokens, lo, hi int) bool {
			return (name == "display" && t.Text(lo, hi) == "grid") || name == "--x"
		},
		Selector: func(t *css.Tokens, lo, hi int) bool { return t.Text(lo, hi) == "a:has(b)" },
	}
	cases := []struct {
		c    string
		want bool
	}{
		{"(display: grid)", true},
		{"(display: nope)", false},
		{"(--x: anything)", true},
		{"not (display: nope)", true},
		{"(display: grid) and (display: grid)", true},
		{"(display: grid) and (display: nope)", false},
		{"(display: nope) or (display: grid)", true},
		{"((display: grid))", true},
		{"(display: grid) and (display: grid) or (display: grid)", false},
		{"selector(a:has(b))", true},
		{"selector(a b)", false},
		{"unknown(x)", false},
		{"not unknown(x)", true},
		{"(display: grid !important)", true},
		{"font-tech(color-COLRv1)", true},
		{"font-tech(variations)", true},
		{"font-tech(bogus)", false},
		{"font-tech(variations, palettes)", false},
		{"font-tech()", false},
		{"not font-tech(bogus)", true},
		{"font-format(WOFF2)", true},
		{"font-format(truetype)", true},
		{"font-format(embedded-opentype)", false},
		{"font-format(\"woff2\")", false},
		{"", false},
	}
	for _, c := range cases {
		t0, _ := css.Tokenize(c.c, nil)
		if got := Supports(t0, 0, len(t0.Toks), p); got != c.want {
			t.Errorf("%q: got %v, want %v", c.c, got, c.want)
		}
	}
	for _, c := range []struct {
		c    string
		want bool
	}{{"display: grid", true}, {"display: nope", false}, {"(display: grid)", true}, {"not (display: nope)", true}} {
		t0, _ := css.Tokenize(c.c, nil)
		if got := SupportsImport(t0, 0, len(t0.Toks), p); got != c.want {
			t.Errorf("import %q: got %v, want %v", c.c, got, c.want)
		}
	}
}

func TestLegacyDevicePixelRatio(t *testing.T) {
	dpr2 := &Env{DevicePixelRatio: 2}
	print := &Env{Print: true, DevicePixelRatio: 3.125}
	def := &Env{}
	cases := []struct {
		q    string
		env  *Env
		want bool
	}{
		{"(-webkit-min-device-pixel-ratio: 2)", dpr2, true},
		{"(-webkit-min-device-pixel-ratio: 2.5)", dpr2, false},
		{"(-webkit-max-device-pixel-ratio: 2)", dpr2, true},
		{"(-webkit-max-device-pixel-ratio: 1.5)", dpr2, false},
		{"(-webkit-device-pixel-ratio: 2)", dpr2, true},
		{"(-webkit-device-pixel-ratio: 1)", dpr2, false},
		{"(-webkit-device-pixel-ratio: 1)", def, true},
		{"(-webkit-device-pixel-ratio)", def, true},
		{"print and (-webkit-min-device-pixel-ratio: 3)", print, true},
		{"(-webkit-min-device-pixel-ratio: 2dppx)", dpr2, false}, // number only
		{"(min--webkit-device-pixel-ratio: 1)", dpr2, false},
		{"(-webkit-device-pixel-ratio >= 1)", dpr2, false},
	}
	for _, c := range cases {
		if got := MatchesText(c.q, c.env); got != c.want {
			t.Errorf("%q: got %v, want %v", c.q, got, c.want)
		}
	}
}
