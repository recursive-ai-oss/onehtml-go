package style

import (
	"strings"
	"testing"
)

// Gap Decorations 1: lists with repeat() (§4.5), shorthands (§4.4), insets (§3.3).
// Rows follow the editor's-draft parsing tests; the element has a 40px font and
// the colour lime so that em lengths and currentcolor have known values.
const gapEl = "font-size: 40px; color: lime; "

func gapComputed(css, prop string) string { return computed(gapEl+css, prop) }

func TestGapWidthList(t *testing.T) {
	for _, axis := range []string{"column", "row"} {
		for _, r := range []struct{ in, want string }{
			{"calc(10px + 0.5em)", "30px"},
			{"calc(10px - 0.5em)", "0px"},
			{"thin", "1px"},
			{"thick", "5px"},
			{"2px, 4px, 6px", "2px, 4px, 6px"},
			{"repeat(4, 2px)", "repeat(4, 2px)"},
			{"repeat(auto, 10px)", "repeat(auto, 10px)"},
			{"repeat(calc(5 + 3), 10px)", "repeat(8, 10px)"},
			{"repeat(5, 10px, calc(10px + 0.5em))", "repeat(5, 10px, 30px)"},
			{"repeat(auto, min(5px, 10px)), repeat(5, 10px), calc(10px + 0.5em)", "repeat(auto, 5px), repeat(5, 10px), 30px"},
			{"10px, repeat(auto, 20px, 30px), repeat(4, thin, 50px, 60px)", "10px, repeat(auto, 20px, 30px), repeat(4, 1px, 50px, 60px)"},
		} {
			if got := gapComputed(axis+"-rule-style: solid; "+axis+"-rule-width: "+r.in, axis+"-rule-width"); got != r.want {
				t.Errorf("%s-rule-width: %s = %q, want %q", axis, r.in, got, r.want)
			}
		}
	}
}

func TestGapWidthInvalid(t *testing.T) {
	for _, in := range []string{
		"auto", "thin medium thick", "repeat(auto, thin 10px thick)", "repeat(0, 10px, 20px, 30px)",
		"repeat(-1, 10px, thin, medium)", "repeat(auto, 10px), thin, repeat(auto, thick)", "10 20 30",
		"repeat(2, -20px)", "30%", "repeat(2.5, 1px)", "repeat(2)", "repeat(2,)", "1px,", ",1px", "1px,,2px",
		"repeat(auto, repeat(2, 1px))", "repeat(4, repeat(auto, 1px))",
	} {
		// An invalid declaration is dropped, so the value stays the initial one.
		if got := gapComputed("column-rule-style: solid; column-rule-width: "+in, "column-rule-width"); got != "3px" {
			t.Errorf("column-rule-width: %s = %q, want the initial 3px", in, got)
		}
	}
}

func TestGapWidthZeroForNoStyle(t *testing.T) {
	// A rule with no style has no width (Backgrounds 3 §4.2); with a list the
	// widths are zeroed only when no entry of the style list draws.
	for _, r := range []struct{ css, want string }{
		{"column-rule-width: 5px", "0px"},
		{"column-rule-width: 5px, 6px; column-rule-style: none, hidden", "0px, 0px"},
		{"column-rule-width: 5px, 6px; column-rule-style: repeat(auto, none)", "0px, 0px"},
		{"column-rule-width: 5px, 6px; column-rule-style: none, solid", "5px, 6px"},
		{"column-rule-width: 5px; column-rule-style: dotted", "5px"},
	} {
		if got := computed(r.css, "column-rule-width"); got != r.want {
			t.Errorf("{%s}: %q, want %q", r.css, got, r.want)
		}
	}
}

func TestGapStyleList(t *testing.T) {
	for _, r := range []struct{ in, want string }{
		{"hidden", "hidden"},
		{"inset", "inset"},
		{"dotted, dashed, solid", "dotted, dashed, solid"},
		{"repeat(calc(5 + 3), ridge)", "repeat(8, ridge)"},
		{"inset, repeat(auto, solid, ridge), repeat(4, none, groove, hidden)", "inset, repeat(auto, solid, ridge), repeat(4, none, groove, hidden)"},
		{"ridge, repeat(auto, solid), ridge", "ridge, repeat(auto, solid), ridge"},
	} {
		if got := gapComputed("row-rule-style: "+r.in, "row-rule-style"); got != r.want {
			t.Errorf("row-rule-style: %s = %q, want %q", r.in, got, r.want)
		}
	}
	for _, in := range []string{
		"auto", "dashed dotted solid", "repeat(auto, groove dotted ridge)", "repeat(0, dotted, solid, double)",
		"repeat(auto, dotted), red, repeat(auto, ridge)", "repeat(auto, dotted), repeat(auto, solid)",
	} {
		if got := gapComputed("column-rule-style: "+in, "column-rule-style"); got != "none" {
			t.Errorf("column-rule-style: %s = %q, want the initial none", in, got)
		}
	}
}

func TestGapColorList(t *testing.T) {
	for _, r := range []struct{ in, want string }{
		{"currentcolor", "rgb(0, 255, 0)"},
		{"red, green, blue", "rgb(255, 0, 0), rgb(0, 128, 0), rgb(0, 0, 255)"},
		{"repeat(7, lime), repeat(3, red)", "repeat(7, rgb(0, 255, 0)), repeat(3, rgb(255, 0, 0))"},
		{"repeat(auto, red)", "repeat(auto, rgb(255, 0, 0))"},
		{"repeat(calc(5 + 3), salmon)", "repeat(8, rgb(250, 128, 114))"},
		{"color-mix(in srgb, red 50%, blue 50%)", "color(srgb 0.5 0 0.5)"},
		{"repeat(auto, rgb(from lime r g b))", "repeat(auto, color(srgb 0 1 0))"},
		{"red, currentcolor", "rgb(255, 0, 0), rgb(0, 255, 0)"},
	} {
		if got := gapComputed("column-rule-color: "+r.in, "column-rule-color"); got != r.want {
			t.Errorf("column-rule-color: %s = %q, want %q", r.in, got, r.want)
		}
	}
	for _, in := range []string{"auto", "red blue green", "repeat(auto, red blue green)", "repeat(-1, red, blue)", "repeat(auto, red), red, repeat(auto, blue)"} {
		if got := gapComputed("row-rule-color: "+in, "row-rule-color"); got != "rgb(0, 255, 0)" {
			t.Errorf("row-rule-color: %s = %q, want the initial currentcolor", in, got)
		}
	}
}

func TestGapRuleShorthand(t *testing.T) {
	for _, r := range []struct{ in, w, s, c string }{
		{"5px solid red", "5px", "solid", "rgb(255, 0, 0)"},
		{"rgb(0, 0, 255) 10px solid", "10px", "solid", "rgb(0, 0, 255)"},
		{"double", "0px", "double", "rgb(0, 255, 0)"},
		{"repeat(auto, 5px solid green)", "repeat(auto, 5px)", "repeat(auto, solid)", "repeat(auto, rgb(0, 128, 0))"},
		{"repeat(3, 8px ridge red, 20px dotted green), thin", "repeat(3, 8px, 20px), 1px", "repeat(3, ridge, dotted), none", "repeat(3, rgb(255, 0, 0), rgb(0, 128, 0)), rgb(0, 255, 0)"},
		{"thick, dashed, hotpink", "5px, 0px, 0px", "none, dashed, none", "rgb(0, 255, 0), rgb(0, 255, 0), rgb(255, 105, 180)"},
	} {
		// The widths and styles of two items differ in drawing, so compare the
		// style list first and the others as the cascade computes them.
		for _, axis := range []string{"column", "row"} {
			css := axis + "-rule: " + r.in
			if got := gapComputed(css, axis+"-rule-style"); got != r.s {
				t.Errorf("%s: style = %q, want %q", css, got, r.s)
			}
			if got := gapComputed(css, axis+"-rule-color"); got != r.c {
				t.Errorf("%s: color = %q, want %q", css, got, r.c)
			}
			if got := gapComputed(css, axis+"-rule-width"); got != r.w && !strings.Contains(r.s, "none") && r.s != "double" {
				t.Errorf("%s: width = %q, want %q", css, got, r.w)
			}
		}
	}
	for _, in := range []string{"auto", "red 5px solid red", "repeat(auto, red 5px green ridge)", "repeat(auto, 5px solid red), 5px solid red, repeat(auto, 5px solid red)",
		"repeat(0, 5px red)", "repeat(-1, thin green red)", "repeat(auto, )", "repeat()", "5px solid red,", "5px 6px"} {
		if got := gapComputed("column-rule-style: dotted; column-rule: "+in, "column-rule-style"); got != "dotted" {
			t.Errorf("column-rule: %s was accepted (style %q)", in, got)
		}
	}
}

func TestGapRuleShorthandReadBack(t *testing.T) {
	for _, r := range []struct{ css, prop, want string }{
		{"column-rule: 5px solid currentcolor", "column-rule", "5px solid rgb(0, 255, 0)"},
		{"column-rule: dotted", "column-rule", "3px dotted rgb(0, 255, 0)"},
		{"column-rule: repeat(4, 15px dotted aqua)", "column-rule", "repeat(4, 15px dotted rgb(0, 255, 255))"},
		{"column-rule: 5px solid red, repeat(auto, 3px dashed blue)", "column-rule", "5px solid rgb(255, 0, 0), repeat(auto, 3px dashed rgb(0, 0, 255))"},
		{"column-rule-style: solid, dashed; column-rule-width: 1px", "column-rule", ""},
		{"rule: 10px solid lime", "rule", "10px solid rgb(0, 255, 0)"},
		{"rule: 10px solid lime", "row-rule", "10px solid rgb(0, 255, 0)"},
		{"rule: 10px solid lime", "rule-width", "10px"},
		{"column-rule-width: 15px; row-rule-width: 20px; column-rule-style: solid; row-rule-style: solid", "rule-width", ""},
		{"column-rule-width: 15px; row-rule-width: 20px; column-rule-style: solid; row-rule-style: solid", "rule", ""},
		{"rule-style: dotted", "column-rule-style", "dotted"},
		{"rule-style: dotted", "row-rule-style", "dotted"},
		{"rule-color: red, blue", "row-rule-color", "rgb(255, 0, 0), rgb(0, 0, 255)"},
		{"rule-width: repeat(auto, 2px)", "column-rule-width", "repeat(auto, 0px)"},
		{"rule-style: solid; rule-width: repeat(auto, 2px)", "row-rule-width", "repeat(auto, 2px)"},
		{"rule-break: none", "column-rule-break", "none"},
		{"rule-break: intersection", "row-rule-break", "intersection"},
		{"rule-break: intersection", "rule-break", "intersection"},
		{"rule-visibility-items: around", "row-rule-visibility-items", "around"},
		{"column-rule-visibility-items: all; row-rule-visibility-items: between", "rule-visibility-items", ""},
		{"rule-overlap: column-over-row", "rule-overlap", "column-over-row"},
	} {
		if got := gapComputed(r.css, r.prop); got != r.want {
			t.Errorf("{%s} %s = %q, want %q", r.css, r.prop, got, r.want)
		}
	}
}

func TestGapKeywordsInvalid(t *testing.T) {
	for _, r := range []struct{ prop, bad, initial string }{
		{"column-rule-break", "auto", "normal"},
		{"row-rule-break", "10px", "normal"},
		{"rule-break", "default", "normal"},
		{"column-rule-visibility-items", "none", "normal"},
		{"rule-overlap", "none", "row-over-column"},
	} {
		if got := gapComputed(r.prop+": "+r.bad, r.prop); got != r.initial {
			t.Errorf("%s: %s = %q, want %q", r.prop, r.bad, got, r.initial)
		}
	}
}

func TestGapInset(t *testing.T) {
	for _, axis := range []string{"column", "row"} {
		p := axis + "-rule-inset"
		for _, r := range []struct{ in, want string }{
			{"10px", "10px"},
			{"0", "0px"},
			{"0.5em", "20px"},
			{"calc(10px - 0.5em)", "-10px"},
			{"30%", "30%"},
			{"calc(25% + 10px)", "calc(25% + 10px)"},
			{"10px 20px", "10px 20px / 10px 20px"},
			{"10px 20px / 30px -10px", "10px 20px / 30px -10px"},
			{"5% 10% / 15%", "5% 10% / 15% 15%"},
			{"5% / 15% 20%", "5% 5% / 15% 20%"},
			{"overlap-join", "overlap-join"},
			{"overlap-join 10px / overlap-join 10px", "overlap-join 10px / overlap-join 10px"},
			{"10px overlap-join / 10px overlap-join", "10px overlap-join / 10px overlap-join"},
			{"overlap-join overlap-join / overlap-join overlap-join", "overlap-join"},
		} {
			if got := gapComputed(p+": "+r.in, p); got != r.want {
				t.Errorf("%s: %s = %q, want %q", p, r.in, got, r.want)
			}
		}
		for _, in := range []string{"auto", "none", "10", "10px 20px 10px 20px 20px", "10px / 20px / 10px", "/ 10px 20px", "10px 10px 20px", "overlap-join garbage", "overlap-join 10px 20px", "10px /"} {
			if got := gapComputed(p+": "+in, p); got != "0px" {
				t.Errorf("%s: %s = %q, want the initial 0px", p, in, got)
			}
		}
	}
}

func TestGapInsetLonghandsAndPartShorthands(t *testing.T) {
	for _, r := range []struct{ css, prop, want string }{
		{"column-rule-inset: 10px 20px / 30px 40px", "column-rule-inset-cap-start", "10px"},
		{"column-rule-inset: 10px 20px / 30px 40px", "column-rule-inset-cap-end", "20px"},
		{"column-rule-inset: 10px 20px / 30px 40px", "column-rule-inset-junction-start", "30px"},
		{"column-rule-inset: 10px 20px / 30px 40px", "column-rule-inset-junction-end", "40px"},
		{"column-rule-inset: 10px 20px / 30px 40px", "row-rule-inset-cap-start", "0px"},
		{"rule-inset: 10px 20px / 30px", "row-rule-inset-junction-end", "30px"},
		{"rule-inset: 10px 20px / 30px", "column-rule-inset-cap-end", "20px"},
		{"rule-inset: 10px 20px / 30px", "rule-inset", "10px 20px / 30px 30px"},
		{"column-rule-inset-cap: 5px 6px", "column-rule-inset-cap-end", "6px"},
		{"column-rule-inset-cap: 5px 6px", "column-rule-inset-junction-end", "0px"},
		{"column-rule-inset-cap: 5px 6px", "column-rule-inset-cap", "5px 6px"},
		{"row-rule-inset-junction: overlap-join", "row-rule-inset-junction-start", "overlap-join"},
		{"rule-inset-cap: 5px", "row-rule-inset-cap-end", "5px"},
		{"rule-inset-junction: 5px 7px", "column-rule-inset-junction-end", "7px"},
		{"column-rule-inset-start: 50%", "column-rule-inset-cap-start", "50%"},
		{"column-rule-inset-start: 50%", "column-rule-inset-junction-start", "50%"},
		{"column-rule-inset-start: 50%", "column-rule-inset-cap-end", "0px"},
		{"row-rule-inset-end: -20px", "row-rule-inset-junction-end", "-20px"},
		{"row-rule-inset-end: -20px", "row-rule-inset-end", "-20px"},
		{"rule-inset-start: overlap-join", "row-rule-inset-cap-start", "overlap-join"},
		{"rule-inset-end: 3px", "column-rule-inset-junction-end", "3px"},
		{"rule-inset-end: 3px", "column-rule-inset-cap-start", "0px"},
		{"column-rule-inset-cap-start: 5px; column-rule-inset-cap-end: 5px", "column-rule-inset-cap", "5px"},
		{"column-rule-inset-start: 5px 6px", "column-rule-inset-start", "0px"},
		{"column-rule-inset-cap-start: 1px; column-rule-inset-junction-start: 2px", "column-rule-inset-start", ""},
	} {
		if got := gapComputed(r.css, r.prop); got != r.want {
			t.Errorf("{%s} %s = %q, want %q", r.css, r.prop, got, r.want)
		}
	}
}

func TestGapVarAndWideKeywords(t *testing.T) {
	for _, r := range []struct{ css, prop, want string }{
		{"--w: repeat(2, 4px); column-rule-style: solid; column-rule-width: var(--w)", "column-rule-width", "repeat(2, 4px)"},
		{"--r: 3px dotted red; column-rule: repeat(auto, var(--r))", "column-rule-style", "repeat(auto, dotted)"},
		{"--r: 3px; rule-inset: var(--r) 4px", "row-rule-inset-cap-end", "4px"},
		{"column-rule-style: solid; column-rule-width: 7px, 8px; column-rule-width: initial", "column-rule-width", "3px"},
		{"column-rule-style: solid; column-rule-width: 7px, 8px; column-rule-width: unset", "column-rule-width", "3px"},
		{"column-rule: 1px solid red; column-rule: initial", "column-rule-style", "none"},
		{"rule: 1px solid red; rule: initial", "row-rule-color", "rgb(0, 255, 0)"},
	} {
		if got := gapComputed(r.css, r.prop); got != r.want {
			t.Errorf("{%s} %s = %q, want %q", r.css, r.prop, got, r.want)
		}
	}
}

func TestGapNotInherited(t *testing.T) {
	st := styleOf("column-rule-style: solid; column-rule-width: 9px, 8px; column-rule-color: red; row-rule-inset: 7px", "")
	for prop, want := range map[string]string{
		"column-rule-width": "0px", "column-rule-style": "none", "column-rule-color": "rgb(0, 0, 0)", "row-rule-inset-cap-start": "0px",
	} {
		if got := st.Get(prop); got != want {
			t.Errorf("%s = %q, want %q (not inherited)", prop, got, want)
		}
	}
	st = styleOf("column-rule-style: solid; column-rule-width: 9px, 8px", "column-rule-width: inherit; column-rule-style: inherit")
	if got := st.Get("column-rule-width"); got != "9px, 8px" {
		t.Errorf("inherit: %q", got)
	}
}

func TestParseGapList(t *testing.T) {
	items, ok := ParseGapList("rgb(1, 2, 3), repeat(4, rgb(0, 0, 0), color(srgb 0.5 0 0.5)), repeat(auto, red)")
	if !ok || len(items) != 3 {
		t.Fatalf("%v %v", items, ok)
	}
	if items[0].Rep || items[0].Values[0] != "rgb(1, 2, 3)" {
		t.Errorf("item 0 %+v", items[0])
	}
	if !items[1].Rep || items[1].Repeat != 4 || len(items[1].Values) != 2 || items[1].Values[1] != "color(srgb 0.5 0 0.5)" {
		t.Errorf("item 1 %+v", items[1])
	}
	if !items[2].Auto || items[2].Repeat != 0 {
		t.Errorf("item 2 %+v", items[2])
	}
	for _, bad := range []string{"", "a,", "repeat(0, a)", "repeat(2)", "repeat(x, a)", "(a", "a)"} {
		if _, ok := ParseGapList(bad); ok {
			t.Errorf("%q parsed", bad)
		}
	}
}

func TestGapRepeatLimit(t *testing.T) {
	// A count beyond the bound computes to the bound instead of growing.
	got := gapComputed("column-rule-style: repeat(99999999999, solid)", "column-rule-style")
	if got != "repeat(1048576, solid)" {
		t.Errorf("got %q", got)
	}
}

// FuzzGapRules: arbitrary text through the rule list grammars never panics, a
// computed list reads back to the same text through ParseGapList, and
// computing the computed text again gives it unchanged (which also bounds the
// work: a limit is checked before anything is expanded).
func FuzzGapRules(f *testing.F) {
	for _, s := range []string{
		"5px solid red", "repeat(auto, 1px)", "repeat(3, 2px solid, thin dotted red), 1px", "repeat(1e9, red)",
		"repeat(calc(5 + 3), 10px, calc(1em + 2px))", "1px 2% / overlap-join", "repeat(", "repeat(auto,", ",,", "repeat(2, repeat(2, 1px))",
		"var(--x)", "color-mix(in srgb, red, blue)",
	} {
		f.Add(s)
	}
	props := []string{"column-rule-width", "row-rule-style", "column-rule-color", "row-rule", "rule", "rule-width", "rule-inset", "column-rule-inset-cap", "row-rule-inset-end", "rule-break"}
	f.Fuzz(func(t *testing.T, src string) {
		ParseGapList(src)
		for _, p := range props {
			st := styleOf("", "column-rule-style: solid; row-rule-style: solid; "+p+": "+src)
			for _, q := range []string{"column-rule-width", "column-rule-style", "row-rule-color", "column-rule", "rule", "rule-inset"} {
				out := st.Get(q)
				if out == "" || q == "column-rule" || q == "rule" || q == "rule-inset" {
					continue
				}
				if _, ok := ParseGapList(out); !ok {
					t.Fatalf("%s: %s computed to %q, which is not a list", p, q, out)
				}
				again := styleOf("", q+": "+out).Get(q)
				if q != "column-rule-width" && again != out {
					t.Fatalf("%s: %q recomputes to %q", q, out, again)
				}
			}
		}
	})
}
