package onehtml_test

import (
	"fmt"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

// TestAnchorFallbackNests: Anchor Positioning 1 sections 3.2 and 5.1, the
// fallback is a <length-percentage> and may hold anchor functions itself, up
// to a bound on the nesting.
func TestAnchorFallbackNests(t *testing.T) {
	nest := func(n int) string {
		return strings.Repeat("anchor(top, ", n-1) + "anchor(top" + strings.Repeat(")", n)
	}
	cases := []struct{ prop, value, want string }{
		{"top", "anchor(top, anchor(--a1 bottom))", "anchor(top, anchor(--a1 bottom))"},
		{"top", "anchor(--a top, anchor(bottom, 3px))", "anchor(--a top, anchor(bottom, 3px))"},
		{"left", "anchor(left, calc(anchor(--a right) + 1em))", "anchor(left, calc(anchor(--a right) + 16px))"},
		{"width", "anchor-size(width, anchor-size(--a height, 2px))", "anchor-size(width, anchor-size(--a height, 2px))"},
		{"top", "anchor(top, anchor-size(width))", "anchor(top, anchor-size(width))"},
		{"top", nest(8), nest(8)},
	}
	for _, c := range cases {
		got := get(t, `<div id=x style="position:absolute;`+c.prop+`:1px;`+c.prop+`:`+c.value+`"></div>`, c.prop)[0]
		if got != c.want {
			t.Errorf("%s: %s = %q, want %q", c.prop, c.value, got, c.want)
		}
	}
	// Past the bound, a bad inner function, or a sizing function where only
	// an inset takes anchor(), the declaration is dropped.
	for _, c := range []struct{ prop, value string }{
		{"top", nest(9)},
		{"top", nest(1000)},
		{"top", "anchor(top, anchor(--a))"},
		{"top", "anchor(top, anchor(bottom, red))"},
		{"width", "anchor-size(width, anchor(top))"},
	} {
		got := get(t, `<div id=x style="position:absolute;`+c.prop+`:1px;`+c.prop+`:`+c.value+`"></div>`, c.prop)[0]
		if got != "1px" {
			t.Errorf("%s: %.40s accepted: %q", c.prop, c.value, got)
		}
	}
}

// TestLogicalBorderShorthandsAnyOrder: Logical Properties 1 section 4.4, the
// one-side border shorthands take width, style and colour in any order.
func TestLogicalBorderShorthandsAnyOrder(t *testing.T) {
	for _, v := range []string{"5px green solid", "green 5px solid", "solid green 5px", "solid 5px green", "5px solid green"} {
		for _, side := range []string{"inline-start", "inline-end", "block-start", "block-end"} {
			doc, st := styled(t, `<div id=x style="border-`+side+`:`+v+`"></div>`, onehtml.StyleContext{})
			cs := st.ComputedStyle(byID(t, doc, "x"))
			phys := map[string]string{"inline-start": "left", "inline-end": "right", "block-start": "top", "block-end": "bottom"}[side]
			if w, s, c := cs.Get("border-"+phys+"-width"), cs.Get("border-"+phys+"-style"), cs.Get("border-"+phys+"-color"); w != "5px" || s != "solid" || c != "rgb(0, 128, 0)" {
				t.Errorf("border-%s: %s = %s %s %s", side, v, w, s, c)
			}
		}
	}
	got := get(t, `<div id=x style="border-block:solid red 3px;border-inline:green 2px dotted"></div>`, "border-top-width", "border-bottom-color", "border-left-style", "border-right-color")
	if got[0] != "3px" || got[1] != "rgb(255, 0, 0)" || got[2] != "dotted" || got[3] != "rgb(0, 128, 0)" {
		t.Errorf("border-block/inline: %q", got)
	}
}

// TestBackgroundShorthandPositionReadsBack: Backgrounds 3 section 3.6, the
// position the background shorthand sets reads back from background-position
// as the pair of its axes, calc() included.
func TestBackgroundShorthandPositionReadsBack(t *testing.T) {
	for _, c := range []struct{ decl, want string }{
		{"background:url(x.png) no-repeat calc(100% - 358px) 8px", "calc(100% - 358px) 8px"},
		{"background:transparent url(x.png) no-repeat 358px 8px", "358px 8px"},
		{"background:url(x.png), url(y.png) 10px 20px", "0% 0%, 10px 20px"},
		{"background-position:calc(100% - 3px) 1px", "calc(100% - 3px) 1px"},
	} {
		if got := get(t, `<div id=x style="`+c.decl+`"></div>`, "background-position")[0]; got != c.want {
			t.Errorf("%s: background-position = %q, want %q", c.decl, got, c.want)
		}
	}
}

// TestChInUprightVerticalText: Values 4 section 6.1.1, ch is the advance of "0"
// along the inline axis; unmeasured it is 0.5em wide by 1em tall, so upright
// vertical text gets 1em, and the font query says which writing mode the
// advance is wanted in.
func TestChInUprightVerticalText(t *testing.T) {
	var seen []onehtml.FontQuery
	metrics := func(q onehtml.FontQuery) onehtml.FontMetrics {
		seen = append(seen, q)
		if q.WritingMode != "horizontal-tb" && q.TextOrientation == "upright" {
			return onehtml.FontMetrics{ZeroAdvance: 1.2}
		}
		return onehtml.FontMetrics{ZeroAdvance: 0.6}
	}
	for _, c := range []struct{ style, withMetrics, without string }{
		{"font:20px serif", "12px", "10px"},
		{"font:20px serif;writing-mode:vertical-rl", "12px", "10px"},
		{"font:20px serif;writing-mode:vertical-rl;text-orientation:upright", "24px", "20px"},
		{"font:20px serif;writing-mode:vertical-lr;text-orientation:upright", "24px", "20px"},
		{"font:20px serif;writing-mode:sideways-rl", "12px", "10px"},
		{"font:20px serif;text-orientation:upright", "12px", "10px"},
	} {
		html := `<div id=x style="` + c.style + `;width:1ch"></div>`
		for i, want := range []string{c.without, c.withMetrics} {
			var opts []onehtml.StyleOption
			if i == 1 {
				opts = append(opts, onehtml.WithFontMetrics(metrics))
			}
			doc, st := styled(t, html, onehtml.StyleContext{}, opts...)
			if got := st.ComputedStyle(byID(t, doc, "x")).Get("width"); got != want {
				t.Errorf("%s (metrics %v): width:1ch = %q, want %q", c.style, i == 1, got, want)
			}
		}
	}
	if len(seen) == 0 {
		t.Fatal("no font query")
	}
}

func ExampleFontQuery() {
	doc, _ := onehtml.Parse(strings.NewReader(`<!DOCTYPE html>
<p id=a style="font: 20px Inter; writing-mode: vertical-rl; text-orientation: upright; width: 2ch">`))
	// In upright vertical text ch is measured down the column, so a caller
	// that has both advances answers with the vertical one.
	inter := func(q onehtml.FontQuery) onehtml.FontMetrics {
		if q.WritingMode != "horizontal-tb" && q.TextOrientation == "upright" {
			return onehtml.FontMetrics{ZeroAdvance: 1.1}
		}
		return onehtml.FontMetrics{ZeroAdvance: 0.62}
	}
	cs := doc.Style(onehtml.WithFontMetrics(inter)).ComputedStyle(doc.ElementByID("a"))
	fmt.Println(cs.Get("width"))
	// Output:
	// 44px
}
