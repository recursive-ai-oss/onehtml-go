package css_test

import (
	"errors"
	"fmt"
	"image/color"
	"sort"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
	"recursiveai.org/go/onehtml/css"
)

func ExampleParseQuantity() {
	q, err := css.ParseQuantity("calc(1em + 4px)", css.AcceptLength,
		css.WithLengthContext(css.LengthContext{FontSize: 20}))
	fmt.Println(q.CSS, q.Dimension, q.Value, err)

	q, _ = css.ParseQuantity("calc(50% + 10px)", css.AcceptLengthPercentage, css.WithPercentBase(200))
	fmt.Println(q.CSS, q.Value, q.HasPercentage)

	_, err = css.ParseQuantity("10deg", css.AcceptLength)
	fmt.Println(errors.Is(err, css.ErrInvalidValue))
	// Output:
	// calc(24px) length 24 <nil>
	// calc(50% + 10px) 110 true
	// true
}

func ExampleParseColor() {
	c, _ := css.ParseColor("#ff8000")
	fmt.Println(c.Space(), c, c.NRGBA())

	c, _ = css.ParseColor("oklch(70% 0.2 none / 0.5)")
	h, none := c.Component(2)
	a, _ := c.Alpha()
	fmt.Println(c.Space(), h, none, a)

	dark, _ := css.ParseColor("light-dark(white, black)", css.WithDarkScheme())
	fmt.Println(dark.NRGBA())
	// Output:
	// srgb rgb(255, 128, 0) {255 128 0 255}
	// oklch 0 true 0.5
	// {0 0 0 255}
}

func ExampleColor_Convert() {
	red, _ := css.ParseColor("color(display-p3 1 0 0)")
	lab, _ := red.Convert(css.Lab)
	l, _ := lab.Component(0)
	fmt.Printf("%s %.1f\n", lab.Space(), l)
	// Out of the sRGB gamut: mapped by reducing chroma.
	fmt.Println(red.NRGBA())
	var _ color.Color = red
	// Output:
	// lab 56.2
	// {255 11 12 255}
}

func ExampleNewColor() {
	c, _ := css.NewColor(css.SRGB, 0.2, 0.4, 0.6, 1)
	fmt.Println(c)
	// Output: color(srgb 0.2 0.4 0.6)
}

func ExampleLookupProperty() {
	p, _ := css.LookupProperty("margin-inline-start")
	fmt.Println(p.Name, p.LogicalGroup, p.Inheritance == css.NotInherited, p.Initial)
	m, _ := css.LookupProperty("margin")
	fmt.Println(m.IsShorthand(), m.Longhands)
	// Output:
	// margin-inline-start margin true 0
	// true [margin-top margin-right margin-bottom margin-left]
}

func ExampleProperties() {
	n := 0
	for p := range css.Properties() {
		if p.AliasOf != "" {
			n++
		}
	}
	fmt.Println(n > 0)
	// Output: true
}

func ExampleExpandShorthand() {
	lh, status := css.ExpandShorthand("margin", "1px 2px")
	fmt.Println(status)
	for _, l := range lh {
		fmt.Println(l.Name, l.Value)
	}
	_, status = css.ExpandShorthand("margin", "var(--m)")
	fmt.Println(status)
	// Output:
	// expanded
	// margin-top 1px
	// margin-right 2px
	// margin-bottom 1px
	// margin-left 2px
	// pending-substitution
}

func ExampleValidDeclaration() {
	fmt.Println(css.ValidDeclaration("display", "grid"), css.ValidDeclaration("display", "grd"),
		css.ValidDeclaration("width", "calc(1px + 2%)"))
	// Output: true false true
}

func ExampleSubstituteVars() {
	props := map[string]string{"--gap": "4px", "--pad": "calc(var(--gap) * 2)"}
	s, err := css.SubstituteVars("var(--pad) var(--missing, 1px)", props)
	fmt.Println(s, err)
	_, err = css.SubstituteVars("var(--missing)", props)
	fmt.Println(err)
	// Output:
	// calc(4px * 2) 1px <nil>
	// css: invalid value
}

func ExampleResolveCustomProperties() {
	got := css.ResolveCustomProperties(map[string]string{"--a": "1px", "--b": "var(--a) 2px", "--x": "var(--y)", "--y": "var(--x)"})
	keys := make([]string, 0, len(got))
	for k := range got {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Println(k, got[k])
	}
	// Output:
	// --a 1px
	// --b 1px 2px
}

func TestValueLimits(t *testing.T) {
	big := strings.Repeat("1", 17<<20)
	if _, err := css.ParseQuantity(big, css.AcceptNumber); !errors.Is(err, onehtml.ErrLimit) {
		t.Errorf("quantity: %v", err)
	}
	if _, err := css.ParseColor(big); !errors.Is(err, onehtml.ErrLimit) {
		t.Errorf("color: %v", err)
	}
	if _, err := css.SubstituteVars(big, nil); !errors.Is(err, onehtml.ErrLimit) {
		t.Errorf("var: %v", err)
	}
	if css.ValidDeclaration("width", big) {
		t.Error("oversize declaration valid")
	}
	// Deep nesting must not recurse on the stack.
	deep := strings.Repeat("calc(", 100000) + "1" + strings.Repeat(")", 100000)
	if _, err := css.ParseQuantity(deep, css.AcceptNumber); err == nil {
		t.Error("deep calc accepted")
	}
	if _, err := css.ParseColor(strings.Repeat("color-mix(in srgb, ", 100000) + "red" + strings.Repeat(")", 100000)); err == nil {
		t.Error("deep color-mix accepted")
	}
}

func TestValueZeroValues(t *testing.T) {
	var c css.Color
	if c.String() == "" || c.IsCurrentColor() {
		t.Error("zero colour")
	}
	if _, err := c.Convert("nonsense"); err == nil {
		t.Error("bad space")
	}
	if _, ok := css.LookupProperty("--custom"); ok {
		t.Error("custom property in table")
	}
	var p css.Property
	if p.IsShorthand() {
		t.Error("zero property")
	}
}

func FuzzValues(f *testing.F) {
	for _, s := range []string{"calc(1px + 2%)", "#abc", "color-mix(in oklch, red 30%, blue)", "var(--a, var(--b))",
		"rgb(from red r g b / 50%)", "clamp(1px, 2em, 3rem)", "1e999px", "none", ""} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		css.ParseQuantity(s, css.AcceptLengthPercentage|css.AcceptNumber|css.AcceptAngle, css.WithPercentBase(100))
		if c, err := css.ParseColor(s); err == nil {
			_ = c.String()
			c.NRGBA()
			c.Convert(css.OKLCH)
		}
		css.ExpandShorthand("font", s)
		css.ExpandShorthand("background", s)
		css.ValidDeclaration("grid-template-areas", s)
		css.SubstituteVars(s, map[string]string{"--a": s, "--b": "var(--a)"})
		css.ResolveCustomProperties(map[string]string{"--a": s, "--b": "var(--a)", "--c": "var(--c)"})
	})
}
