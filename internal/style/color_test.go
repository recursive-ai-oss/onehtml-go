package style

import (
	"math"
	"testing"
)

// Expected values come from the clause named in each row: Color 4 §15 for
// serialization, §6-§9 for the syntaxes, Color 5 for color-mix() and relative
// colors, and the sRGB / Lab / OKLab reference values the specification gives.

func TestColorSerialization(t *testing.T) {
	runRows(t, []row{
		{"color: #f00", "color", "rgb(255, 0, 0)", "Color 4 §15.2 legacy colors serialize as rgb()"},
		{"color: #F00", "color", "rgb(255, 0, 0)", "hex digits are case-insensitive §5.1"},
		{"color: #ff000080", "color", "rgba(255, 0, 0, 0.5)", "0x80/255 = 0.502, two decimals round-trip to 8 bits §15.2"},
		{"color: #0000", "color", "rgba(0, 0, 0, 0)", "§5.1 four-digit hex"},
		{"color: #00000088", "color", "rgba(0, 0, 0, 0.533)", "0.53 would read back as 135, so three decimals §15.2"},
		{"color: RED", "color", "rgb(255, 0, 0)", "named colors are ASCII case-insensitive §6.1"},
		{"color: rebeccapurple", "color", "rgb(102, 51, 153)", "§6.1"},
		{"color: transparent", "color", "rgba(0, 0, 0, 0)", "§6.3"},
		{"color: rgb(255 0 0 / 50%)", "color", "rgba(255, 0, 0, 0.5)", "§7 modern rgb()"},
		{"color: rgb(300, -5, 0)", "color", "rgb(255, 0, 0)", "§7: channels clamp"},
		{"color: rgb(100%, 0%, 50%)", "color", "rgb(255, 0, 128)", "§7 percentages: 50% of 255 rounds to 128"},
		{"color: rgba(1, 2, 3, 0.25)", "color", "rgba(1, 2, 3, 0.25)", "§7 legacy alias"},
		{"color: hsl(120 100% 50%)", "color", "rgb(0, 255, 0)", "§7.1"},
		{"color: hsl(120deg, 100%, 25%)", "color", "rgb(0, 128, 0)", "§7.1"},
		{"color: hsla(0, 0%, 100%, 0.5)", "color", "rgba(255, 255, 255, 0.5)", "§7.1"},
		{"color: hwb(0 0% 0%)", "color", "rgb(255, 0, 0)", "§8"},
		{"color: hwb(0 60% 60%)", "color", "rgb(128, 128, 128)", "§8: whiteness+blackness >= 100% gives gray w/(w+b)"},
		{"color: lab(50% 40 59.5)", "color", "lab(50 40 59.5)", "§9.2 keeps its own space"},
		{"color: lab(200 0 0)", "color", "lab(100 0 0)", "§9.2 lightness clamps to 0..100"},
		{"color: lch(50% 100% 120deg)", "color", "lch(50 150 120)", "§9.3 100% chroma is 150"},
		{"color: oklab(40% 0.1 -0.1)", "color", "oklab(0.4 0.1 -0.1)", "§9.4"},
		{"color: oklch(0.5 0.2 480)", "color", "oklch(0.5 0.2 120)", "hue is taken modulo 360 §9.4"},
		{"color: color(srgb 1 0 0 / 0.5)", "color", "color(srgb 1 0 0 / 0.5)", "§10.1"},
		{"color: color(display-p3 100% 0% 0%)", "color", "color(display-p3 1 0 0)", "§10.1"},
		{"color: color(xyz 0.2 0.3 0.4)", "color", "color(xyz-d65 0.2 0.3 0.4)", "§10.4: xyz is xyz-d65"},
		{"color: rgb(none 0 0)", "color", "color(srgb none 0 0)", "§15.2.2 missing components need color()"},
		{"color: lab(50 none 0 / none)", "color", "lab(50 none 0 / none)", "§15.2.2"},
		{"color: CanvasText", "color", "rgb(0, 0, 0)", "§6.2 light scheme"},
		{"color: light-dark(red, blue)", "color", "rgb(255, 0, 0)", "Color 5 light-dark(): first value in the light scheme"},
		{"color: calc(1 + 1)", "color", "rgb(0, 0, 0)", "invalid: a number is not a color, so the declaration is dropped"},
		{"color: rgb(1 2)", "color", "rgb(0, 0, 0)", "invalid: too few channels"},
		{"color: rgb(1, 2 3)", "color", "rgb(0, 0, 0)", "invalid: mixed comma and space syntax"},
		{"color: rgb(10%, 20, 30)", "color", "rgb(0, 0, 0)", "invalid: legacy syntax cannot mix percentages and numbers"},
		{"color: #12", "color", "rgb(0, 0, 0)", "invalid: two hex digits"},
		{"color: #gggggg", "color", "rgb(0, 0, 0)", "invalid hex digits"},
		{"color: red blue", "color", "rgb(0, 0, 0)", "invalid: two colors"},
		{"background-color: currentcolor", "background-color", "rgb(0, 0, 0)", "Color 4 §4.4: currentcolor is the color property's value"},
		{"background-color: initial", "background-color", "rgba(0, 0, 0, 0)", "initial value transparent"},
	})
}

func TestColorMix(t *testing.T) {
	runRows(t, []row{
		{"color: color-mix(in srgb, red, blue)", "color", "color(srgb 0.5 0 0.5)", "Color 5 §3: equal parts"},
		{"color: color-mix(in srgb, red 25%, blue)", "color", "color(srgb 0.25 0 0.75)", "§3.1 percentages"},
		{"color: color-mix(in srgb, red, blue 25%)", "color", "color(srgb 0.75 0 0.25)", "§3.1 omitted percentage is 100% minus the other"},
		{"color: color-mix(in srgb, red 10%, blue 10%)", "color", "color(srgb 0.5 0 0.5 / 0.2)", "§3.1: percentages summing to less than 100 scale the alpha"},
		{"color: color-mix(in srgb, red 60%, blue 60%)", "color", "color(srgb 0.5 0 0.5)", "§3.1: sums above 100 are normalized"},
		{"color: color-mix(in srgb, transparent, white)", "color", "color(srgb 1 1 1 / 0.5)", "§3.2 premultiplied interpolation"},
		{"color: color-mix(in srgb, red, blue 120%)", "color", "rgb(0, 0, 0)", "percentages above 100% are invalid"},
		{"color: color-mix(in hsl, hsl(10 50% 50%), hsl(350 50% 50%))", "color", "color(srgb 0.75 0.25 0.25)", "§3.3 shorter hue: 10 and 350 meet at 0"},
		{"color: color-mix(in hsl longer hue, hsl(10 50% 50%), hsl(350 50% 50%))", "color", "color(srgb 0.25 0.75 0.75)", "longer hue: through 180"},
		{"color: color-mix(in lch, lch(50 20 40), lch(30 40 60))", "color", "lch(40 30 50)", "§3.3"},
		{"color: color-mix(in oklab, oklab(0.2 0.1 0), oklab(0.4 0 0.1))", "color", "oklab(0.3 0.05 0.05)", "§3.3"},
		{"color: color-mix(in lch, lch(none 20 40), lch(30 40 60))", "color", "lch(30 30 50)", "§3.4 a missing component takes the other's value"},
		{"color: color-mix(in srgb, red)", "color", "rgb(0, 0, 0)", "two colors are required"},
		{"color: color-mix(srgb, red, blue)", "color", "rgb(0, 0, 0)", "the 'in' keyword is required"},
	})
}

func TestRelativeColor(t *testing.T) {
	runRows(t, []row{
		{"color: rgb(from rgb(10 20 30) b g r)", "color", "color(srgb 0.117647 0.078431 0.039216)", "Color 5 §4: channel keywords"},
		{"color: rgb(from red r g b / 0.5)", "color", "color(srgb 1 0 0 / 0.5)", "§4"},
		{"color: rgb(from red calc(r / 2) g b)", "color", "color(srgb 0.5 0 0)", "calc() over channel keywords: 255 / 2 = 127.5 = 0.5 of 255"},
		{"color: lab(from lab(50 20 30) calc(l + 10) a b)", "color", "lab(60 20 30)", "§4"},
		{"color: lab(from lab(50 20 30) l a b / alpha)", "color", "lab(50 20 30)", "alpha keyword is the origin's alpha"},
		{"color: color(from color(srgb 0.2 0.4 0.6) srgb b g r)", "color", "color(srgb 0.6 0.4 0.2)", "§4 color() relative"},
		{"color: rgb(from red x g b)", "color", "rgb(0, 0, 0)", "unknown channel keyword is invalid"},
	})
}

func approx(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

// The reference conversions: sRGB red in the other spaces (Color 4 §10 and the
// sample values of the OKLab definition).
func TestColorConversions(t *testing.T) {
	red := Color{Space: SRGB, C: [3]float64{1, 0, 0}, Alpha: 1}
	lab := red.To(Lab)
	for i, want := range []float64{54.2905, 80.8049, 69.8910} {
		if !approx(lab.C[i], want, 2e-3) {
			t.Errorf("red in lab[%d] = %v, want %v", i, lab.C[i], want)
		}
	}
	ok := red.To(OKLab)
	for i, want := range []float64{0.627955, 0.224863, 0.125846} {
		if !approx(ok.C[i], want, 2e-5) {
			t.Errorf("red in oklab[%d] = %v, want %v", i, ok.C[i], want)
		}
	}
	white := Color{Space: SRGB, C: [3]float64{1, 1, 1}, Alpha: 1}.To(XYZD65)
	for i, want := range []float64{0.95046, 1, 1.08906} {
		if !approx(white.C[i], want, 1e-4) {
			t.Errorf("white in xyz-d65[%d] = %v, want %v", i, white.C[i], want)
		}
	}
	// Round trips through every space return the color.
	c := Color{Space: SRGB, C: [3]float64{0.2, 0.5, 0.8}, Alpha: 1}
	for _, sp := range []Space{SRGBLinear, DisplayP3, DisplayP3Linear, A98RGB, ProPhotoRGB, Rec2020, XYZD50, XYZD65, Lab, LCH, OKLab, OKLCH, HSL, HWB} {
		back := c.To(sp).To(SRGB)
		for i := range back.C {
			if !approx(back.C[i], c.C[i], 1e-6) {
				t.Errorf("round trip through space %d: %v, want %v", sp, back.C, c.C)
				break
			}
		}
	}
	// Display P3 white is sRGB white.
	p3 := Color{Space: DisplayP3, C: [3]float64{1, 1, 1}, Alpha: 1}.To(SRGB)
	for i := range p3.C {
		if !approx(p3.C[i], 1, 1e-4) {
			t.Errorf("p3 white in srgb = %v", p3.C)
		}
	}
}

func TestSchemeAndSystemColors(t *testing.T) {
	// A page that lists dark among its schemes follows a dark host (Color
	// Adjust 1, section 2).
	ctx := &Context{DarkScheme: true}
	s := Compute(ctx, nil, ParseInline("color-scheme: light dark; color: light-dark(red, blue); background-color: Canvas"))
	if got := s.Get("color"); got != "rgb(0, 0, 255)" {
		t.Errorf("dark light-dark() = %q", got)
	}
	if got := s.Get("background-color"); got != "rgb(18, 18, 18)" {
		t.Errorf("dark Canvas = %q", got)
	}
	// One that does not opt in stays light, whatever the host prefers.
	plain := Compute(ctx, nil, ParseInline("color: light-dark(red, blue); background-color: Canvas"))
	if got := plain.Get("color"); got != "rgb(255, 0, 0)" {
		t.Errorf("light-dark() without color-scheme = %q", got)
	}
	if got := plain.Get("background-color"); got != "rgb(255, 255, 255)" {
		t.Errorf("Canvas without color-scheme = %q", got)
	}
	if got := Compute(ctx, nil, nil).Get("color"); got != "rgb(0, 0, 0)" {
		t.Errorf("initial color = %q", got)
	}
	darkRoot := Compute(&Context{}, nil, ParseInline("color-scheme: dark"))
	if got := darkRoot.Get("color"); got != "rgb(255, 255, 255)" {
		t.Errorf("initial color of a dark root = %q", got)
	}
}

func TestColorDepthBounded(t *testing.T) {
	src := "color: "
	for i := 0; i < 5000; i++ {
		src += "color-mix(in srgb, "
	}
	src += "red"
	for i := 0; i < 5000; i++ {
		src += ", blue)"
	}
	if got := computed(src, "color"); got != "rgb(0, 0, 0)" {
		t.Errorf("deeply nested color-mix: %q", got)
	}
}
