package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// Forced dark palette: the button border is white, as on the dark forced
// palette of browsers (CSS Color 4 section 6.2 lists the keyword).
func TestForcedDarkSystemColors(t *testing.T) {
	doc, st := styled(t, `<p id=p style="border:1px solid ButtonBorder">x</p>`, onehtml.StyleContext{ApplyForcedColors: true, ForcedColors: true, DarkScheme: true})
	if got := st.ComputedStyle(byID(t, doc, "p")).Get("border-top-color"); got != "rgb(255, 255, 255)" {
		t.Errorf("dark forced ButtonBorder = %q", got)
	}
	doc, st = styled(t, `<p id=p style="border:1px solid ButtonBorder">x</p>`, onehtml.StyleContext{ApplyForcedColors: true, ForcedColors: true})
	if got := st.ComputedStyle(byID(t, doc, "p")).Get("border-top-color"); got != "rgb(0, 0, 0)" {
		t.Errorf("light forced ButtonBorder = %q", got)
	}
}

// Forcing never paints a transparent background (CSS Color Adjust 1 section
// 3.1), in either scheme.
func TestForcedRangeStaysTransparent(t *testing.T) {
	for _, dark := range []bool{false, true} {
		doc, st := styled(t, `<style>input[type=range]{background-color:light-dark(transparent,#3b3b3b)}</style><input id=r type=range><input id=t><div id=d></div>`, onehtml.StyleContext{ApplyForcedColors: true, ForcedColors: true, DarkScheme: dark})
		for _, id := range []string{"r", "d"} {
			if got := st.ComputedStyle(byID(t, doc, id)).Get("background-color"); got != "rgba(0, 0, 0, 0)" {
				t.Errorf("dark=%v #%s background = %q", dark, id, got)
			}
		}
	}
}

// SVG under forced colors (CSS Color Adjust 1 sections 3.1 and 3.3): the
// initial fill is forced like any other colour, an svg keeps the colours its
// content states, and foreignObject is adjusted again.
func TestForcedSVG(t *testing.T) {
	// fill is a paint, which computes as written: a forced one reads CanvasText.
	for _, c := range []struct {
		dark       bool
		want, text string
	}{{false, "CanvasText", "rgb(0, 0, 0)"}, {true, "CanvasText", "rgb(255, 255, 255)"}} {
		doc, st := styled(t, `<div id=d></div><svg id=s style="color:red"><circle id=c fill="#f00"/><foreignObject id=f><div id=i style="color:red;fill:blue"></div></foreignObject></svg>`,
			onehtml.StyleContext{ApplyForcedColors: true, ForcedColors: true, DarkScheme: c.dark})
		get := func(id, prop string) string { return st.ComputedStyle(byID(t, doc, id)).Get(prop) }
		if got := get("d", "fill"); got != c.want {
			t.Errorf("dark=%v initial fill = %q, want %q", c.dark, got, c.want)
		}
		if got := get("d", "stroke"); got != "none" {
			t.Errorf("dark=%v initial stroke = %q, want none", c.dark, got)
		}
		if got := get("s", "forced-color-adjust"); got != "preserve-parent-color" {
			t.Errorf("svg forced-color-adjust = %q", got)
		}
		if got := get("c", "fill"); got != "#f00" {
			t.Errorf("dark=%v svg content fill = %q, want its own red", c.dark, got)
		}
		if got := get("f", "forced-color-adjust"); got != "auto" {
			t.Errorf("foreignObject forced-color-adjust = %q", got)
		}
		if got := get("i", "color"); got != c.text {
			t.Errorf("dark=%v html in foreignObject color = %q, want %q", c.dark, got, c.text)
		}
		if got := get("i", "fill"); got != c.want {
			t.Errorf("dark=%v html in foreignObject fill = %q, want %q", c.dark, got, c.want)
		}
	}
}

// The corner shorthands set a radius and a shape together (CSS Borders 4
// section 3.9); what they leave out resets.
func TestCornerShorthands(t *testing.T) {
	doc, st := styled(t, `<style>
#a{corner:10px 20px / 5px bevel}
#b{corner-top-left:scoop 8px 4px}
#c{corner-shape:notch;border-radius:3px;corner-top:square 7px 9px}
#d{corner-bottom-right:bogus 3px}
#e{corner:round 1px 2px 3px 4px}
#f{corner-inline-end:2px 4px superellipse(3)}
</style><div id=a></div><div id=b></div><div id=c></div><div id=d></div><div id=e></div><div id=f></div>`, onehtml.StyleContext{})
	for _, c := range []struct{ id, prop, want string }{
		{"a", "corner-top-left-shape", "bevel"}, {"a", "corner-bottom-left-shape", "bevel"},
		{"a", "border-top-left-radius", "10px 5px"}, {"a", "border-top-right-radius", "20px 5px"},
		{"b", "corner-top-left-shape", "scoop"}, {"b", "border-top-left-radius", "8px 4px"},
		{"b", "corner-top-right-shape", "round"}, {"b", "border-top-right-radius", "0px"},
		{"c", "corner-top-left-shape", "square"}, {"c", "corner-top-right-shape", "square"},
		{"c", "corner-bottom-left-shape", "notch"}, {"c", "border-top-left-radius", "7px"},
		{"c", "border-top-right-radius", "9px"}, {"c", "border-bottom-left-radius", "3px"},
		{"d", "corner-bottom-right-shape", "round"}, {"d", "border-bottom-right-radius", "0px"},
		{"e", "corner-bottom-right-shape", "round"}, {"e", "border-bottom-right-radius", "3px"}, {"e", "border-bottom-left-radius", "4px"},
		{"f", "corner-top-right-shape", "superellipse(3)"}, {"f", "corner-bottom-right-shape", "superellipse(3)"},
		{"f", "border-top-right-radius", "2px"}, {"f", "border-bottom-right-radius", "4px"},
	} {
		if got := st.ComputedStyle(byID(t, doc, c.id)).Get(c.prop); got != c.want {
			t.Errorf("#%s %s = %q, want %q", c.id, c.prop, got, c.want)
		}
	}
}

// A slider keeps the author's fill where forced-color-adjust is none or
// preserve-parent-color (CSS Color Adjust 1 section 3.2); only adjusted
// elements are held transparent.
func TestForcedSliderOptOutKeepsAuthorFill(t *testing.T) {
	doc, st := styled(t, `<style>input{background-color:#123456}</style>
<input id=a type=range><input id=n type=range style="forced-color-adjust:none"><div style="forced-color-adjust:preserve-parent-color"><input id=p type=range></div>`,
		onehtml.StyleContext{ApplyForcedColors: true, ForcedColors: true})
	for id, want := range map[string]string{"a": "rgba(0, 0, 0, 0)", "n": "rgb(18, 52, 86)", "p": "rgb(18, 52, 86)"} {
		if got := st.ComputedStyle(byID(t, doc, id)).Get("background-color"); got != want {
			t.Errorf("#%s background = %q, want %q", id, got, want)
		}
	}
}

// Upright text in a vertical writing mode lays out left to right whatever
// direction says (CSS Writing Modes 4 section 5.1); sideways and horizontal
// text keep the computed direction.
func TestUsedDirectionUpright(t *testing.T) {
	doc, st := styled(t, `<!DOCTYPE html><style>div{direction:rtl}
#a{writing-mode:vertical-rl;text-orientation:upright}#b{writing-mode:vertical-lr;text-orientation:upright}
#c{writing-mode:vertical-rl}#d{writing-mode:sideways-rl;text-orientation:upright}#e{text-orientation:upright}</style>
<div id=a><p id=a2></p></div><div id=b></div><div id=c></div><div id=d></div><div id=e></div>`, onehtml.StyleContext{})
	for id, want := range map[string]string{"a": "ltr", "b": "ltr", "c": "rtl", "d": "rtl", "e": "rtl", "a2": "ltr"} {
		cs := st.ComputedStyle(byID(t, doc, id))
		if got := cs.UsedDirection(); got != want {
			t.Errorf("#%s used direction = %q, want %q", id, got, want)
		}
	}
	if got := st.ComputedStyle(byID(t, doc, "a")).Get("direction"); got != "rtl" {
		t.Errorf("computed direction = %q, want rtl", got)
	}
}
