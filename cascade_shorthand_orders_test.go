package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// Flexbox 1 section 7.2 and Values 4: a unitless non-zero flex-basis, a
// negative length and a negative flex-shrink are invalid and dropped. The
// logical border shorthands take their parts in any order (Logical 1 section
// 4.4 and Borders 3 section 4.4), and background takes a calc() position
// (Backgrounds 3 section 3.10).
func TestShorthandValueRules(t *testing.T) {
	for _, c := range []struct{ css, prop, want string }{
		{"flex-basis:4", "flex-basis", "auto"},
		{"flex-basis:-50px", "flex-basis", "auto"},
		{"flex-basis:0", "flex-basis", "0px"},
		{"flex-shrink:-2", "flex-shrink", "1"},
		{"flex:1 1 4", "flex-basis", "auto"},
		{"border-block-start: solid 2px red", "border-top-style", "solid"},
		{"border-block-start: 2px red solid", "border-top-width", "2px"},
		{"border-inline-end: red 2px solid", "border-right-color", "rgb(255, 0, 0)"},
		{"border-block-end: dotted red 3px", "border-bottom-width", "3px"},
		{"background: url(a) calc(10px + 5%) 3px no-repeat", "background-position", "calc(5% + 10px) 3px"},
		{"background: red calc(10px + 5%) top", "background-position", "calc(5% + 10px) 0%"},
		{"background: red center calc(10px + 5%) / 5px", "background-position", "50% calc(5% + 10px)"},
	} {
		doc, st := styled(t, `<!DOCTYPE html><style>#x{`+c.css+`}</style><div id=x>`, onehtml.StyleContext{})
		if got := st.ComputedStyle(byID(t, doc, "x")).Get(c.prop); got != c.want {
			t.Errorf("%s: %s = %q, want %q", c.css, c.prop, got, c.want)
		}
	}
}

// Logical properties on a table row follow the row's own writing mode even
// though writing-mode does not apply to it (Writing Modes 4 section 6).
func TestLogicalBordersOnTableRow(t *testing.T) {
	doc, st := styled(t, `<!DOCTYPE html><style>tr{writing-mode:vertical-rl;border-inline-start:5px green solid;border-block-end:red 3px dotted}</style><table><tr id=r><td>x</table>`, onehtml.StyleContext{})
	cs := st.ComputedStyle(byID(t, doc, "r"))
	for prop, want := range map[string]string{"border-top-style": "solid", "border-top-width": "5px", "border-left-style": "dotted", "border-left-width": "3px"} {
		if got := cs.Get(prop); got != want {
			t.Errorf("%s = %q, want %q", prop, got, want)
		}
	}
}

// ch in an upright vertical mode is measured along the column: the font query
// carries the writing mode and text orientation (Values 4 section 6.1.1).
func TestChInVerticalUsesFontQueryMode(t *testing.T) {
	var got []onehtml.FontQuery
	f := func(q onehtml.FontQuery) onehtml.FontMetrics {
		got = append(got, q)
		return onehtml.FontMetrics{ZeroAdvance: 0.5}
	}
	doc, st := styled(t, `<!DOCTYPE html><div id=x style="writing-mode:vertical-rl;text-orientation:upright;width:4ch;font-size:10px">`, onehtml.StyleContext{}, onehtml.WithFontMetrics(f))
	st.ComputedStyle(byID(t, doc, "x")).Get("width")
	ok := false
	for _, q := range got {
		ok = ok || q.WritingMode == "vertical-rl" && q.TextOrientation == "upright"
	}
	if !ok {
		t.Errorf("no font query carried the vertical mode: %+v", got)
	}
}
