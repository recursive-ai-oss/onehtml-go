package onehtml_test

import (
	"testing"

	"recursiveai.org/go/onehtml"
)

// Every logical property group follows the used direction: under
// text-orientation: upright in a vertical mode that is ltr whatever direction
// computes to (CSS Writing Modes 4 section 5.1).
func TestLogicalGroupsFollowUsedDirection(t *testing.T) {
	for _, c := range []struct{ decl, prop, want string }{
		{"margin-inline-start:1px", "margin-top", "1px"},
		{"padding-inline-start:1px", "padding-top", "1px"},
		{"position:absolute;inset-inline-start:1px", "top", "1px"},
		{"scroll-margin-inline-start:1px", "scroll-margin-top", "1px"},
		{"scroll-padding-inline-start:1px", "scroll-padding-top", "1px"},
		{"border-inline-start-width:3px;border-inline-start-style:solid", "border-top-width", "3px"},
		{"border-inline-start-style:solid", "border-top-style", "solid"},
		{"border-inline-start-color:red", "border-top-color", "rgb(255, 0, 0)"},
		{"border-inline-start:2px dotted red", "border-top-style", "dotted"},
		{"border-start-start-radius:5px", "border-top-right-radius", "5px"},
		{"border-start-end-radius:5px", "border-bottom-right-radius", "5px"},
		{"overflow-inline:hidden", "overflow-y", "hidden"},
		{"contain-intrinsic-inline-size:7px", "contain-intrinsic-height", "7px"},
		{"margin-inline:1px 2px", "margin-bottom", "2px"},
		{"corner-start-start-shape:round", "corner-top-right-shape", "round"},
	} {
		for _, dir := range []string{"ltr", "rtl"} {
			doc, _ := onehtml.ParseBytes([]byte(`<p id=p style="writing-mode:vertical-rl;text-orientation:upright;direction:` + dir + `;` + c.decl + `">x</p>`))
			if got := doc.Style().ComputedStyle(byID(t, doc, "p")).Get(c.prop); got != c.want {
				t.Errorf("%s, direction %s: %s = %q, want %q", c.decl, dir, c.prop, got, c.want)
			}
		}
	}
}

// An inherited font size is the parent's computed pixels, so the child does not
// resolve the parent's em, percentage or keyword against its own size again.
func TestInheritedFontSizeIsComputed(t *testing.T) {
	for _, decl := range []string{"font: inherit", "font-size: inherit", "all: inherit"} {
		doc, _ := onehtml.ParseBytes([]byte(`<style>div { font: 1.25em/1 serif; width: 10em } #c { ` + decl + ` }</style><div><div id=c>x</div></div>`))
		st := doc.Style().ComputedStyle(byID(t, doc, "c"))
		if got := st.Get("font-size"); got != "20px" {
			t.Errorf("%s: font-size %q, want 20px", decl, got)
		}
	}
}

// An explicit inherit takes the parent's computed value: lengths in em and the
// like are the parent's pixels, not resolved again against the child's font.
func TestExplicitInheritTakesComputedValue(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<style>
div { font-size: 10px; outline: 1em solid; outline-offset: 2em; margin-left: calc(1em + 1px); }
p { font-size: 5px; outline-width: inherit; outline-offset: inherit; margin-left: inherit }
</style><div><p id=p>x</p></div>`))
	st := doc.Style().ComputedStyle(byID(t, doc, "p"))
	for prop, want := range map[string]string{"outline-width": "10px", "outline-offset": "20px", "margin-left": "11px"} {
		if got := st.Get(prop); got != want {
			t.Errorf("%s = %q, want %q", prop, got, want)
		}
	}
}

// Only a list box has rows: a drop-down select keeps block-size auto.
func TestSelectBlockSize(t *testing.T) {
	for _, c := range []struct{ attrs, want string }{
		{"", "auto"}, {"size=1", "auto"}, {"size=0", "auto"}, {"multiple", "96px"}, {"size=3", "72px"}, {"multiple size=0", "96px"},
	} {
		doc, _ := onehtml.ParseBytes([]byte(`<select id=s ` + c.attrs + `></select>`))
		if got := doc.Style().ComputedStyle(byID(t, doc, "s")).Get("block-size"); got != c.want {
			t.Errorf("<select %s> block-size %q, want %q", c.attrs, got, c.want)
		}
	}
}

// The legacy attr(<name> url) stays inside target-counter(), target-counters()
// and target-text(); anywhere else it is invalid.
func TestTargetCounterKeepsAttrURL(t *testing.T) {
	for _, c := range []struct {
		value string
		valid bool
	}{
		{"target-counter(attr(href url), page)", true},
		{`target-counters(attr(href url), page, ".")`, true},
		{"target-text(attr(href url))", true},
		{"attr(href url)", false},
	} {
		doc, _ := onehtml.ParseBytes([]byte(`<style>a::after { content: ` + c.value + ` }</style><a id=a href="#x">l</a>`))
		got := doc.Style().PseudoStyle(byID(t, doc, "a"), "after")
		valid := got != nil && got.Get("content") != "normal" && got.Get("content") != ""
		if valid != c.valid {
			t.Errorf("content: %s: valid %v (%q), want %v", c.value, valid, got.Get("content"), c.valid)
		}
	}
}

// outline-offset: inset and outline-color: auto are typed (CSS UI 4).
func TestOutlineInsetAndAuto(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<p id=a style="outline: 2px solid; outline-offset: inset">x</p><p id=b style="outline-style: auto; outline-color: auto">x</p>`))
	st := doc.Style()
	if got := st.ComputedStyle(byID(t, doc, "a")).Get("outline-offset"); got != "inset" {
		t.Errorf("outline-offset %q", got)
	}
	if got := st.ComputedStyle(byID(t, doc, "b")).Get("outline-color"); got != "auto" {
		t.Errorf("outline-color with an auto outline %q, want auto", got)
	}
}

// display: math alone is inline math, and blockifies to block math.
func TestDisplayMathBlockifies(t *testing.T) {
	doc, _ := onehtml.ParseBytes([]byte(`<style>p { display: math } #f { float: left } #b { display: block math }</style><p id=a>x</p><p id=f>x</p><p id=b>x</p>`))
	st := doc.Style()
	for id, want := range map[string]string{"a": "math", "f": "block math", "b": "block math"} {
		if got := st.ComputedStyle(byID(t, doc, id)).Get("display"); got != want {
			t.Errorf("#%s display %q, want %q", id, got, want)
		}
	}
}
