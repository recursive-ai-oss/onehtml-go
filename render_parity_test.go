package onehtml_test

import (
	"fmt"
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

// Behaviour the cascade must share with browsers, one minimal page each.
// Expectations come from the cited specifications; the values are what
// getComputedStyle returns in Chrome.
func TestCascadeBrowserParity(t *testing.T) {
	wide := onehtml.StyleContext{ViewportWidth: 1000, ViewportHeight: 600}
	cases := []struct {
		name, html, id, prop, want string
		ctx                        onehtml.StyleContext
	}{
		// Media Queries 4, 2.4.1: viewport-relative and math-function lengths.
		{"media vw", `<style>@media (min-width: 50vw){#x{color:red}}</style><p id=x>`, "x", "color", "rgb(255, 0, 0)", wide},
		{"media vw too wide", `<style>@media (min-width: 101vw){#x{color:red}}</style><p id=x>`, "x", "color", "rgb(0, 0, 0)", wide},
		{"media vh", `<style>@media (max-height: 100vh) and (min-height: 99vh){#x{color:red}}</style><p id=x>`, "x", "color", "rgb(255, 0, 0)", wide},
		{"media vmin", `<style>@media (width = 100vmax) and (height = 100vmin){#x{color:red}}</style><p id=x>`, "x", "color", "rgb(255, 0, 0)", wide},
		{"media calc", `<style>@media (min-width: calc(400px + 400px)){#x{color:red}}</style><p id=x>`, "x", "color", "rgb(255, 0, 0)", wide},
		{"media calc too wide", `<style>@media (min-width: calc(400px + 700px)){#x{color:red}}</style><p id=x>`, "x", "color", "rgb(0, 0, 0)", wide},
		{"media calc nested", `<style>@media (width > calc(2 * (100px + 100px))) and (width < min(2000px, 90vw * 2)){#x{color:red}}</style><p id=x>`, "x", "color", "rgb(255, 0, 0)", wide},
		{"media calc range left", `<style>@media (calc(400px + 400px) <= width){#x{color:red}}</style><p id=x>`, "x", "color", "rgb(255, 0, 0)", wide},
		{"media calc type error", `<style>@media (min-width: calc(400px + 4)){#x{color:red}}</style><p id=x>`, "x", "color", "rgb(0, 0, 0)", wide},

		// CSS Values 4, 10: a percentage and a length stay a sum.
		{"calc percent minus px", `<style>#x{display:block;width:calc(50% - 10px)}</style><p id=x>`, "x", "width", "calc(50% - 10px)", onehtml.StyleContext{}},
		{"calc percent plus em", `<style>#x{display:block;width:calc(100% + 2em)}</style><p id=x>`, "x", "width", "calc(100% + 32px)", onehtml.StyleContext{}},

		// HTML, Rendering, bidirectional text: isolate, not override.
		{"p bidi", `<p id=x>`, "x", "unicode-bidi", "isolate", onehtml.StyleContext{}},
		{"span bidi", `<span id=x>`, "x", "unicode-bidi", "normal", onehtml.StyleContext{}},
		{"bdo bidi", `<bdo id=x>`, "x", "unicode-bidi", "isolate-override", onehtml.StyleContext{}},
		{"dir attr bidi", `<span id=x dir=rtl>`, "x", "unicode-bidi", "isolate", onehtml.StyleContext{}},

		// HTML, Rendering, tables: the border attribute.
		{"td border 0", `<table border=0><tr><td id=x>`, "x", "border-top-style", "none", onehtml.StyleContext{}},
		{"td border 0 width", `<table border=0><tr><td id=x>`, "x", "border-top-width", "0px", onehtml.StyleContext{}},
		{"td border 00", `<table border=00><tr><td id=x>`, "x", "border-top-style", "none", onehtml.StyleContext{}},
		{"td border 1", `<table border=1><tr><td id=x>`, "x", "border-top-style", "inset", onehtml.StyleContext{}},
		{"td border 1 width", `<table border=1><tr><td id=x>`, "x", "border-top-width", "1px", onehtml.StyleContext{}},
		{"td border empty", `<table border><tr><td id=x>`, "x", "border-top-style", "inset", onehtml.StyleContext{}},
		{"table border 0", `<table id=x border=0>`, "x", "border-top-style", "none", onehtml.StyleContext{}},
		{"table border 0 width", `<table id=x border=0>`, "x", "border-top-width", "0px", onehtml.StyleContext{}},
		{"table border 3", `<table id=x border=3>`, "x", "border-top-style", "outset", onehtml.StyleContext{}},
		{"table border 3 width", `<table id=x border=3>`, "x", "border-left-width", "3px", onehtml.StyleContext{}},
		{"table border error", `<table id=x border=abc>`, "x", "border-top-width", "1px", onehtml.StyleContext{}},
		{"table no border", `<table id=x>`, "x", "border-top-style", "none", onehtml.StyleContext{}},

		// HTML, Rendering and CSS Fonts 4: the fixed default size.
		{"pre size", `<pre id=x>`, "x", "font-size", "13px", onehtml.StyleContext{}},
		{"code size", `<code id=x>`, "x", "font-size", "13px", onehtml.StyleContext{}},
		{"code nested size", `<pre><code id=x>`, "x", "font-size", "13px", onehtml.StyleContext{}},
		{"mono medium", `<span id=x style="font-family:monospace;font-size:medium">`, "x", "font-size", "13px", onehtml.StyleContext{}},
		{"mono large", `<span id=x style="font-family:monospace;font-size:large">`, "x", "font-size", "16px", onehtml.StyleContext{}},
		{"mono small", `<span id=x style="font-family:monospace;font-size:small">`, "x", "font-size", "12px", onehtml.StyleContext{}},
		{"mono 1em", `<span id=x style="font-family:monospace;font-size:1em">`, "x", "font-size", "13px", onehtml.StyleContext{}},
		{"mono inherit", `<span id=x style="font-family:monospace;font-size:inherit">`, "x", "font-size", "13px", onehtml.StyleContext{}},
		{"mono explicit", `<span id=x style="font-family:monospace;font-size:16px">`, "x", "font-size", "16px", onehtml.StyleContext{}},
		{"mono smaller", `<span id=x style="font-family:monospace;font-size:smaller">`, "x", "font-size", "10.833333px", onehtml.StyleContext{}},
		{"mono larger", `<span id=x style="font-family:monospace;font-size:larger">`, "x", "font-size", "15.6px", onehtml.StyleContext{}},
		{"mono with serif", `<span id=x style="font-family:monospace,serif">`, "x", "font-size", "16px", onehtml.StyleContext{}},
		{"serif then mono", `<span id=x style="font-family:serif,monospace">`, "x", "font-size", "16px", onehtml.StyleContext{}},
		{"ui-monospace", `<span id=x style="font-family:ui-monospace">`, "x", "font-size", "16px", onehtml.StyleContext{}},
		{"named mono", `<span id=x style="font-family:'Courier New'">`, "x", "font-size", "16px", onehtml.StyleContext{}},
		{"mono under 20px", `<div style="font-size:20px"><span id=x style="font-family:monospace">`, "x", "font-size", "16.25px", onehtml.StyleContext{}},
		{"mono in mono", `<div style="font-family:monospace;font-size:20px"><span id=x style="font-family:monospace">`, "x", "font-size", "20px", onehtml.StyleContext{}},
		{"sans in mono", `<div style="font-family:monospace"><span id=x style="font-family:Carlito">`, "x", "font-size", "13px", onehtml.StyleContext{}},
		// Shorthands that set longhands (Multicol 1; Grid 2; Box Alignment 3; Fonts 4).
		{"columns count and width", `<div id=x style="columns:3 100px">`, "x", "column-count", "3", onehtml.StyleContext{}},
		{"columns width", `<div id=x style="columns:3 100px">`, "x", "column-width", "100px", onehtml.StyleContext{}},
		{"columns width only", `<div id=x style="columns:100px">`, "x", "column-count", "auto", onehtml.StyleContext{}},
		{"columns reversed", `<div id=x style="columns:100px 3">`, "x", "column-count", "3", onehtml.StyleContext{}},
		{"columns auto then width", `<div id=x style="columns:auto 120px">`, "x", "column-width", "120px", onehtml.StyleContext{}},
		{"columns count then auto", `<div id=x style="columns:2 auto">`, "x", "column-width", "auto", onehtml.StyleContext{}},
		{"columns count then auto count", `<div id=x style="columns:2 auto">`, "x", "column-count", "2", onehtml.StyleContext{}},
		{"columns resets", `<div id=x style="column-count:4;columns:100px">`, "x", "column-count", "auto", onehtml.StyleContext{}},
		{"columns two counts invalid", `<div id=x style="column-count:4;columns:2 3">`, "x", "column-count", "4", onehtml.StyleContext{}},
		{"grid-area four", `<div id=x style="grid-area:1 / 2 / 3 / 4">`, "x", "grid-row-start", "1", onehtml.StyleContext{}},
		{"grid-area four col start", `<div id=x style="grid-area:1 / 2 / 3 / 4">`, "x", "grid-column-start", "2", onehtml.StyleContext{}},
		{"grid-area four row end", `<div id=x style="grid-area:1 / 2 / 3 / 4">`, "x", "grid-row-end", "3", onehtml.StyleContext{}},
		{"grid-area four col end", `<div id=x style="grid-area:1 / 2 / 3 / 4">`, "x", "grid-column-end", "4", onehtml.StyleContext{}},
		{"grid-area name", `<div id=x style="grid-area:main">`, "x", "grid-column-end", "main", onehtml.StyleContext{}},
		{"grid-area two numbers", `<div id=x style="grid-area:1 / 2">`, "x", "grid-row-end", "auto", onehtml.StyleContext{}},
		{"grid-area two numbers col end", `<div id=x style="grid-area:1 / 2">`, "x", "grid-column-end", "auto", onehtml.StyleContext{}},
		{"grid-area two names", `<div id=x style="grid-area:a / b">`, "x", "grid-row-end", "a", onehtml.StyleContext{}},
		{"grid-area two names col", `<div id=x style="grid-area:a / b">`, "x", "grid-column-end", "b", onehtml.StyleContext{}},
		{"grid-row span", `<div id=x style="grid-row:2 / span 3">`, "x", "grid-row-end", "span 3", onehtml.StyleContext{}},
		{"grid-row start", `<div id=x style="grid-row:2 / span 3">`, "x", "grid-row-start", "2", onehtml.StyleContext{}},
		{"grid-row one", `<div id=x style="grid-row:span 2">`, "x", "grid-row-end", "auto", onehtml.StyleContext{}},
		{"grid-column name", `<div id=x style="grid-column:side">`, "x", "grid-column-end", "side", onehtml.StyleContext{}},
		{"grid-column pair", `<div id=x style="grid-column:1/-1">`, "x", "grid-column-end", "-1", onehtml.StyleContext{}},
		{"grid-column too many", `<div id=x style="grid-column-start:3;grid-column:1/2/3">`, "x", "grid-column-start", "3", onehtml.StyleContext{}},
		{"place-items safe align", `<div id=x style="place-items:safe center">`, "x", "align-items", "safe center", onehtml.StyleContext{}},
		{"place-items safe justify", `<div id=x style="place-items:safe center">`, "x", "justify-items", "safe center", onehtml.StyleContext{}},
		{"place-items pair", `<div id=x style="place-items:start unsafe end">`, "x", "justify-items", "unsafe end", onehtml.StyleContext{}},
		{"place-items pair align", `<div id=x style="place-items:start unsafe end">`, "x", "align-items", "start", onehtml.StyleContext{}},
		{"place-content unsafe", `<div id=x style="place-content:unsafe end">`, "x", "align-content", "unsafe end", onehtml.StyleContext{}},
		{"place-content baseline", `<div id=x style="place-content:baseline">`, "x", "justify-content", "start", onehtml.StyleContext{}},
		{"place-self safe", `<div id=x style="place-self:safe end center">`, "x", "align-self", "safe end", onehtml.StyleContext{}},
		{"place-self safe justify", `<div id=x style="place-self:safe end center">`, "x", "justify-self", "center", onehtml.StyleContext{}},
		{"place-items lone safe invalid", `<div id=x style="align-items:end;place-items:safe">`, "x", "align-items", "end", onehtml.StyleContext{}},
		{"font-variant caps", `<p id=x style="font-variant:small-caps">`, "x", "font-variant-caps", "small-caps", onehtml.StyleContext{}},
		{"font-variant resets", `<p id=x style="font-variant-numeric:ordinal;font-variant:small-caps">`, "x", "font-variant-numeric", "normal", onehtml.StyleContext{}},
		{"font-variant numeric order", `<p id=x style="font-variant:tabular-nums oldstyle-nums slashed-zero">`, "x", "font-variant-numeric", "oldstyle-nums tabular-nums slashed-zero", onehtml.StyleContext{}},
		{"font-variant none", `<p id=x style="font-variant:none">`, "x", "font-variant-ligatures", "none", onehtml.StyleContext{}},
		{"font-variant ligatures", `<p id=x style="font-variant:no-common-ligatures discretionary-ligatures">`, "x", "font-variant-ligatures", "no-common-ligatures discretionary-ligatures", onehtml.StyleContext{}},
		{"font-variant position", `<p id=x style="font-variant:super">`, "x", "font-variant-position", "super", onehtml.StyleContext{}},
		{"font-variant east asian", `<p id=x style="font-variant:ruby jis78">`, "x", "font-variant-east-asian", "jis78 ruby", onehtml.StyleContext{}},
		{"font-variant duplicate invalid", `<p id=x style="font-variant-caps:unicase;font-variant:small-caps petite-caps">`, "x", "font-variant-caps", "unicase", onehtml.StyleContext{}},
		{"font small-caps", `<p id=x style="font:small-caps 12px serif">`, "x", "font-variant-caps", "small-caps", onehtml.StyleContext{}},
		{"font resets variant", `<p id=x style="font-variant-caps:unicase;font:12px serif">`, "x", "font-variant-caps", "normal", onehtml.StyleContext{}},
		{"font-synthesis none", `<p id=x style="font-synthesis:none">`, "x", "font-synthesis-weight", "none", onehtml.StyleContext{}},
		{"font-synthesis some", `<p id=x style="font-synthesis:weight small-caps">`, "x", "font-synthesis-weight", "auto", onehtml.StyleContext{}},
		{"font-synthesis some style", `<p id=x style="font-synthesis:weight small-caps">`, "x", "font-synthesis-style", "none", onehtml.StyleContext{}},
		{"font-synthesis small-caps", `<p id=x style="font-synthesis:weight small-caps">`, "x", "font-synthesis-small-caps", "auto", onehtml.StyleContext{}},
		{"font-synthesis duplicate invalid", `<p id=x style="font-synthesis-weight:none;font-synthesis:weight weight">`, "x", "font-synthesis-weight", "none", onehtml.StyleContext{}},
		{"font caption family", `<p id=x style="font:caption">`, "x", "font-family", "system-ui", onehtml.StyleContext{}},
		{"font menu size", `<p id=x style="font:menu">`, "x", "font-size", "13.333333px", onehtml.StyleContext{}},
		{"font status-bar weight", `<p id=x style="font-weight:700;font:status-bar">`, "x", "font-weight", "400", onehtml.StyleContext{}},
		{"font icon line-height", `<p id=x style="font:icon">`, "x", "line-height", "normal", onehtml.StyleContext{}},
		{"font not a system font", `<p id=x style="font-size:20px;font:bogus">`, "x", "font-size", "20px", onehtml.StyleContext{}},

		// CSS Variables 1: var() in the logical shorthands.
		{"var padding-inline", `<div id=x style="--a:3px;padding-inline:var(--a) 5px">`, "x", "padding-left", "3px", onehtml.StyleContext{}},
		{"var padding-inline end", `<div id=x style="--a:3px;padding-inline:var(--a) 5px">`, "x", "padding-right", "5px", onehtml.StyleContext{}},
		{"var margin-block", `<div id=x style="--a:7px;margin-block:var(--a)">`, "x", "margin-bottom", "7px", onehtml.StyleContext{}},
		{"var inset-inline", `<div id=x style="--a:4px;position:absolute;inset-inline:var(--a)">`, "x", "right", "4px", onehtml.StyleContext{}},
		{"var border-inline width", `<div id=x style="--a:3px;border-inline:var(--a) solid red">`, "x", "border-left-width", "3px", onehtml.StyleContext{}},
		{"var border-inline style", `<div id=x style="--a:3px;border-inline:var(--a) solid red">`, "x", "border-right-style", "solid", onehtml.StyleContext{}},
		{"var border-block-start", `<div id=x style="--a:2px;border-block-start:var(--a) dashed">`, "x", "border-top-width", "2px", onehtml.StyleContext{}},
		{"var border-inline-width", `<div id=x style="--a:6px;border-style:solid;border-inline-width:var(--a)">`, "x", "border-right-width", "6px", onehtml.StyleContext{}},
		{"var logical rtl", `<div id=x dir=rtl style="--a:3px;padding-inline:var(--a) 5px">`, "x", "padding-left", "5px", onehtml.StyleContext{}},

		// Backgrounds 3: quoted url() and data: URLs in the shorthand.
		{"background quoted url", `<div id=x style="background:url('a.png') no-repeat">`, "x", "background-image", `url("a.png")`, onehtml.StyleContext{}},
		{"background double quoted url", `<div id=x style='background:#fff url("a.png") center / cover'>`, "x", "background-image", `url("a.png")`, onehtml.StyleContext{}},
		{"background data url", `<div id=x style="background:url('data:image/png;base64,AAA=') no-repeat">`, "x", "background-image", `url("data:image/png;base64,AAA=")`, onehtml.StyleContext{}},
		{"background data url repeat", `<div id=x style="background:url('data:image/png;base64,AAA=') no-repeat">`, "x", "background-repeat", "no-repeat", onehtml.StyleContext{}},
		{"background-image data url", `<div id=x style="background-image:url(data:image/gif;base64,R0lGOD==)">`, "x", "background-image", `url("data:image/gif;base64,R0lGOD==")`, onehtml.StyleContext{}},

		// animation-delay is a longhand in browsers.
		{"animation-delay", `<div id=x style="animation-delay:1s, 2s">`, "x", "animation-delay", "1s, 2s", onehtml.StyleContext{}},
		{"animation shorthand delay", `<div id=x style="animation:k 1s ease 2s">`, "x", "animation-delay", "2s", onehtml.StyleContext{}},
		{"animation delay default", `<div id=x style="animation:k 1s">`, "x", "animation-delay", "0s", onehtml.StyleContext{}},

		// Properties and Values API 1: @property.
		{"registered initial", `<style>@property --a{syntax:'<length>';inherits:false;initial-value:5px}#x{width:var(--a)}</style><div id=x>`, "x", "width", "5px", onehtml.StyleContext{}},
		{"registered initial custom", `<style>@property --a{syntax:'<length>';inherits:false;initial-value:5px}</style><div id=x>`, "x", "--a", "5px", onehtml.StyleContext{}},
		{"registered universal initial", `<style>@property --tw{syntax:'*';inherits:false;initial-value:0 0 #0000}</style><div id=x>`, "x", "--tw", "0 0 #0000", onehtml.StyleContext{}},
		{"registered no inherit", `<style>@property --a{syntax:'<length>';inherits:false;initial-value:5px}</style><div style="--a:9px"><p id=x>`, "x", "--a", "5px", onehtml.StyleContext{}},
		{"registered inherit", `<style>@property --a{syntax:'<length>';inherits:true;initial-value:5px}</style><div style="--a:9px"><p id=x>`, "x", "--a", "9px", onehtml.StyleContext{}},
		{"registered length computed", `<style>@property --a{syntax:'<length>';inherits:true;initial-value:0px}</style><div id=x style="--a:calc(1px + 2px)">`, "x", "--a", "3px", onehtml.StyleContext{}},
		{"registered mismatch unset", `<style>@property --a{syntax:'<length>';inherits:false;initial-value:5px}</style><div id=x style="--a:red">`, "x", "--a", "5px", onehtml.StyleContext{}},
		{"registered mismatch inherits", `<style>@property --a{syntax:'<length>';inherits:true;initial-value:5px}</style><div style="--a:8px"><p id=x style="--a:red">`, "x", "--a", "8px", onehtml.StyleContext{}},
		{"registered color", `<style>@property --c{syntax:'<color>';inherits:true;initial-value:#f00}</style><div id=x style="--c:blue">`, "x", "--c", "rgb(0, 0, 255)", onehtml.StyleContext{}},
		{"registered color initial", `<style>@property --c{syntax:'<color>';inherits:true;initial-value:#f00}</style><div id=x>`, "x", "--c", "rgb(255, 0, 0)", onehtml.StyleContext{}},
		{"registered number list", `<style>@property --n{syntax:'<number>#';inherits:true;initial-value:1, 2}</style><div id=x style="--n:3,4.50">`, "x", "--n", "3, 4.5", onehtml.StyleContext{}},
		{"registered alternatives", `<style>@property --a{syntax:'<length> | auto';inherits:true;initial-value:auto}</style><div id=x style="--a:auto">`, "x", "--a", "auto", onehtml.StyleContext{}},
		{"registered missing initial", `<style>@property --a{syntax:'<length>';inherits:true}</style><div id=x>`, "x", "--a", "", onehtml.StyleContext{}},
		{"registered missing inherits", `<style>@property --a{syntax:'*';initial-value:1}</style><div id=x>`, "x", "--a", "", onehtml.StyleContext{}},
		{"registered relative initial refused", `<style>@property --a{syntax:'<length>';inherits:true;initial-value:2em}</style><div id=x>`, "x", "--a", "", onehtml.StyleContext{}},
		{"registered later rule wins", `<style>@property --a{syntax:'*';inherits:true;initial-value:1}@property --a{syntax:'*';inherits:true;initial-value:2}</style><div id=x>`, "x", "--a", "2", onehtml.StyleContext{}},
		{"mono em margin", `<span id=x style="font-family:monospace;margin-left:2em">`, "x", "margin-left", "26px", onehtml.StyleContext{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			doc, st := styled(t, c.html, c.ctx)
			got := st.ComputedStyle(byID(t, doc, c.id)).Get(c.prop)
			if got != c.want {
				t.Errorf("%s = %q, want %q", c.prop, got, c.want)
			}
		})
	}
}

// Keyframes name properties the way browsers do and carry registered custom
// properties (CSS Animations 1, section 3; Properties and Values API 1).
func TestResolveAnimationsBrowserNames(t *testing.T) {
	doc, st := styled(t, `<style>
@property --w{syntax:'<length>';inherits:false;initial-value:10px}
@property --block-size{syntax:'<number>';inherits:false;initial-value:1}
@keyframes k{
  from{box-shadow:0 0 1px red;font-stretch:condensed;--w:20px;--plain:1}
  to{box-shadow:2px 2px 3px blue;font-stretch:expanded;--w:calc(10px + 1em);--block-size:4}
}
#x{animation:k 1s}
</style><p id=x>`, onehtml.StyleContext{})
	as := st.ResolveAnimations(byID(t, doc, "x"))
	if len(as) != 1 || as[0] == nil {
		t.Fatalf("animations: %v", as)
	}
	got := strings.Join(as[0].AnimatedProperties, ",")
	if want := "--block-size,--w,box-shadow,font-stretch"; got != want {
		t.Fatalf("animated properties %q, want %q", got, want)
	}
	vals := map[string]string{}
	for _, k := range as[0].Keyframes {
		for _, v := range k.Values {
			vals[fmt.Sprintf("%g %s", k.Offset, v.Property)] = v.Value
		}
	}
	for key, want := range map[string]string{
		"0 box-shadow":   "0 0 1px red",
		"1 box-shadow":   "2px 2px 3px blue",
		"0 font-stretch": "condensed",
		"1 font-stretch": "expanded",
		"0 --w":          "20px",
		"1 --w":          "26px",
		"0 --block-size": "1",
		"1 --block-size": "4",
	} {
		if vals[key] != want {
			t.Errorf("%s = %q, want %q", key, vals[key], want)
		}
	}
	if regs := st.Registrations(); len(regs) != 2 || regs[0].Name != "--block-size" || regs[1].Syntax != "<length>" ||
		regs[1].Inherits || regs[1].InitialValue != "10px" || !regs[1].HasInitialValue {
		t.Errorf("registrations: %+v", regs)
	}
}
