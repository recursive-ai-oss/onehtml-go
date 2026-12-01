package style

import (
	"strings"
	"testing"
)

const bench30 = `display: block; position: relative; top: 10px; left: 2em; width: calc(100% - 20px); height: 50px;
	margin: 1px 2px 3px 4px; padding: 5px; border: 1px solid #ccc; color: rgb(10 20 30 / 0.8);
	background: url(a.png) no-repeat #fff; font: italic bold 14px/1.4 Georgia, serif; opacity: 0.9;
	outline: 2px dashed blue; overflow: hidden; visibility: visible; --brand: #336699; border-color: var(--brand);
	z-index: 3; text-align: center`

func BenchmarkComputeStyle30(b *testing.B) {
	ds := ParseInline(bench30)
	parent := Compute(nil, nil, ParseInline("font-size: 16px; color: #222"))
	probe := []string{"display", "color", "font-size", "margin-left", "outline-width", "opacity", "visibility", "background-color", "overflow-x", "top"}
	if s := Compute(nil, parent, ds); s.Get("margin-left") != "4px" || s.Get("font-size") != "14px" {
		b.Fatal("setup computed wrong values")
	}
	b.ReportAllocs()
	for b.Loop() {
		s := Compute(nil, parent, ds)
		for _, p := range probe {
			s.Get(p)
		}
	}
}

func BenchmarkParseDeclarations30(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if len(ParseInline(bench30)) < 18 {
			b.Fatal("declarations dropped")
		}
	}
}

func BenchmarkColorParse(b *testing.B) {
	cases := []string{"#336699", "rgb(10 20 30 / 0.5)", "hsl(120 50% 40%)", "oklch(0.6 0.2 30)", "color-mix(in srgb, red 30%, blue)"}
	var ds [][]*Declaration
	for _, c := range cases {
		ds = append(ds, ParseInline("color: "+c))
	}
	if Compute(nil, nil, ds[0]).Get("color") != "rgb(51, 102, 153)" {
		b.Fatal("wrong color")
	}
	b.ReportAllocs()
	for b.Loop() {
		for _, d := range ds {
			Compute(nil, nil, d).Get("color")
		}
	}
}

func BenchmarkCalcSimplify(b *testing.B) {
	expr := "calc(2 * (1em + 3px) - min(10px, 4px, 1rem) + clamp(1px, 2vw, 9px) / 2)"
	ds := ParseInline("margin-left: " + expr)
	// 2*(16px+3px) - min(10px, 4px, 16px) + clamp(1px, 25.6px, 9px)/2 = 38 - 4 + 4.5
	if got := Compute(nil, nil, ds).Get("margin-left"); got != "38.5px" {
		b.Fatalf("calc = %q", got)
	}
	b.ReportAllocs()
	for b.Loop() {
		Compute(nil, nil, ds).Get("margin-left")
	}
}

func BenchmarkVarSubstitution(b *testing.B) {
	ds := ParseInline(strings.Repeat("--k: 1px;", 1) + "margin-left: var(--k); padding-left: var(--k, 2px); width: calc(var(--k) * 4)")
	b.ReportAllocs()
	for b.Loop() {
		s := Compute(nil, nil, ds)
		s.Get("margin-left")
		s.Get("padding-left")
		s.Get("width")
	}
}
