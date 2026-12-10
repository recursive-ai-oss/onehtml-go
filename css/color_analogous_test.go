package css_test

import (
	"fmt"
	"testing"

	"recursiveai.org/go/onehtml/css"
)

// A missing component moves to the component of the same role when a colour
// changes space, and a whole analogous set moves together (CSS Color 4 section
// 13.4).
func TestConvertCarriesMissingComponents(t *testing.T) {
	for _, c := range []struct {
		in   string
		to   css.ColorSpace
		want string
	}{
		{"lab(50% none none)", css.LCH, "lch(50 none none)"},
		{"rgb(none none none / 50%)", css.OKLab, "oklab(none none none / 0.5)"},
		{"color(srgb none 1 0)", css.XYZD65, "color(xyz-d65 none 0.715169 0.119195)"},
		{"lch(50% 0.02 none)", css.OKLCH, "oklch(0.568972 0.000059 none)"},
		{"hwb(none 20% 30%)", css.HSL, "hsl(none 55.555556% 45%)"},
		{"oklab(none 0.1 0.1)", css.Lab, "lab(none -1.964852 6.299372)"},
		// Nothing missing: nothing is carried.
		{"red", css.LCH, "lch(54.290541 106.837182 40.857657)"},
	} {
		col, err := css.ParseColor(c.in)
		if err != nil {
			t.Fatal(err)
		}
		got, err := col.Convert(c.to)
		if err != nil {
			t.Fatal(err)
		}
		if got.String() != c.want {
			t.Errorf("%s in %s = %s, want %s", c.in, c.to, got, c.want)
		}
	}
}

// Mixing in a space where the other colour's missing component is analogous
// keeps it missing before interpolation, so it takes the other colour's value.
func TestColorMixKeepsAnalogousMissing(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		// The missing hue of the lch colour is analogous to oklch's hue: only the
		// display-p3 colour's hue counts.
		{"color-mix(in oklch, lch(50% 0.02 none), color(display-p3 0.7 0.5 none))", "oklch(0.602544 0.076122 78.747907)"},
		{"color-mix(in xyz, color(srgb none 1 0), color(srgb 0.5 0 1))", "color(xyz-d65 0.268749 0.416437 0.536932)"},
		{"color-mix(in srgb, color(srgb none 1 0), color(srgb 0.5 0 1))", "color(srgb 0.5 0.5 0.5)"},
	} {
		col, err := css.ParseColor(c.in)
		if err != nil {
			t.Fatal(err)
		}
		if col.String() != c.want {
			t.Errorf("%s = %s, want %s", c.in, col, c.want)
		}
	}
}

func ExampleComponentRole() {
	fmt.Println(css.ComponentRole(css.LCH, 2) == css.RoleHue)
	fmt.Println(css.ComponentRole(css.HSL, 0) == css.ComponentRole(css.OKLCH, 2))
	fmt.Println(css.ComponentRole(css.XYZD65, 0) == css.ComponentRole(css.DisplayP3, 0))
	fmt.Println(css.ComponentRole(css.HWB, 1) == css.RoleNone)
	// Output:
	// true
	// true
	// true
	// true
}
