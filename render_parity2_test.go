package onehtml_test

import (
	"strings"
	"testing"

	"recursiveai.org/go/onehtml"
)

// More behaviour the cascade must share with browsers, one minimal page each.
// The expectations are what Chrome 156 gives for getComputedStyle on the same
// markup; where the value is derived from the cited clause instead, the row
// says so.
func TestCascadeBrowserParityMore(t *testing.T) {
	dark := onehtml.StyleContext{DarkScheme: true}
	cases := []struct {
		name, html, id, prop, want string
		ctx                        onehtml.StyleContext
	}{
		// Text 4, word-spacing: a percentage is of the width of a space.
		{"word-spacing percentage", `<div id=x style="word-spacing:10%">`, "x", "word-spacing", "10%", onehtml.StyleContext{}},
		{"word-spacing calc percentage", `<div id=x style="word-spacing:calc(10% + 2px)">`, "x", "word-spacing", "calc(10% + 2px)", onehtml.StyleContext{}},

		// Backgrounds 3: inherit copies the width the parent specified, even
		// where its missing style makes the parent's own width 0.
		{"border width inherit from unstyled parent", `<div><span id=x style="border-top-width:inherit;border-top-style:solid">x</span></div>`, "x", "border-top-width", "3px", onehtml.StyleContext{}},
		{"border width inherit keeps parent width", `<div style="border-top-width:5px"><span id=x style="border-top-width:inherit;border-top-style:solid">x</span></div>`, "x", "border-top-width", "5px", onehtml.StyleContext{}},
		{"border width inherit parent reads zero", `<div id=x style="border-top-width:5px"></div>`, "x", "border-top-width", "0px", onehtml.StyleContext{}},
		{"border width inherit own style none", `<div style="border-top-width:5px"><span id=x style="border-top-width:inherit">x</span></div>`, "x", "border-top-width", "0px", onehtml.StyleContext{}},

		// Values Chrome 156 does not accept.
		{"align-items anchor-center", `<div id=x style="align-items:anchor-center">`, "x", "align-items", "normal", onehtml.StyleContext{}},
		{"page string", `<div id=x style='page:"x"'>`, "x", "page", "auto", onehtml.StyleContext{}},
		{"page ident", `<div id=x style="page:foo-bar">`, "x", "page", "foo-bar", onehtml.StyleContext{}},
		{"text-transform full-width", `<div id=x style="text-transform:full-width">`, "x", "text-transform", "full-width", onehtml.StyleContext{}},
		{"text-transform full-size-kana", `<div id=x style="text-transform:full-size-kana">`, "x", "text-transform", "full-size-kana", onehtml.StyleContext{}},
		{"text-transform uppercase full-width", `<div id=x style="text-transform:uppercase full-width">`, "x", "text-transform", "uppercase full-width", onehtml.StyleContext{}},
		{"text-transform uppercase", `<div id=x style="text-transform:UPPERCASE">`, "x", "text-transform", "uppercase", onehtml.StyleContext{}},
		{"font-family generic then word", `<div id=x style="font-family:Caladea;font-family:serif x">`, "x", "font-family", "Caladea", onehtml.StyleContext{}},
		{"font-family word then generic", `<div id=x style="font-family:x serif">`, "x", "font-family", "\"x serif\"", onehtml.StyleContext{}},

		// Easing Functions 1 and 2: serialization.
		{"steps end", `<div id=x style="transition:color 1s steps(4, end)">`, "x", "transition-timing-function", "steps(4)", onehtml.StyleContext{}},
		{"step-start", `<div id=x style="transition-timing-function:step-start">`, "x", "transition-timing-function", "steps(1, start)", onehtml.StyleContext{}},
		{"step-end", `<div id=x style="transition-timing-function:step-end">`, "x", "transition-timing-function", "steps(1)", onehtml.StyleContext{}},
		{"linear stops", `<div id=x style="transition-timing-function:linear(0, 0.5, 1)">`, "x", "transition-timing-function", "linear(0 0%, 0.5 50%, 1 100%)", onehtml.StyleContext{}},
		{"linear explicit input", `<div id=x style="transition-timing-function:linear(0 10%, 0.5, 1)">`, "x", "transition-timing-function", "linear(0 10%, 0.5 55%, 1 100%)", onehtml.StyleContext{}},
		{"linear two inputs", `<div id=x style="transition-timing-function:linear(0, 0.25 25% 75%, 1)">`, "x", "transition-timing-function", "linear(0 0%, 0.25 25%, 0.25 75%, 1 100%)", onehtml.StyleContext{}},
		{"linear input clamped", `<div id=x style="transition-timing-function:linear(0, 1 60%, 0.5 30%, 1)">`, "x", "transition-timing-function", "linear(0 0%, 1 60%, 0.5 60%, 1 100%)", onehtml.StyleContext{}},

		// Values 4, 9.4: a position computes to two length-percentages.
		{"object-position keywords", `<img id=x style="object-position:left top">`, "x", "object-position", "0% 0%", onehtml.StyleContext{}},
		{"object-position edge offsets", `<img id=x style="object-position:right 10px bottom 20px">`, "x", "object-position", "calc(100% - 10px) calc(100% - 20px)", onehtml.StyleContext{}},
		{"object-position one value", `<img id=x style="object-position:10px">`, "x", "object-position", "10px 50%", onehtml.StyleContext{}},
		{"object-position center", `<img id=x style="object-position:center 25%">`, "x", "object-position", "50% 25%", onehtml.StyleContext{}},
		{"object-position em", `<img id=x style="object-position:1em 2em">`, "x", "object-position", "16px 32px", onehtml.StyleContext{}},
		{"object-position calc order", `<img id=x style="object-position:calc(5px + 10%) 0">`, "x", "object-position", "calc(10% + 5px) 0px", onehtml.StyleContext{}},
		{"object-position zero length plus percentage", `<img id=x style="object-position:calc(0px + 10%) 0">`, "x", "object-position", "10% 0px", onehtml.StyleContext{}},
		{"object-position percent offset", `<img id=x style="object-position:right 10% top 5px">`, "x", "object-position", "90% 5px", onehtml.StyleContext{}},

		// Text 3: text-align keeps the -webkit- forms; th is centred by default.
		{"text-align -webkit-center", `<div id=x style="text-align:-webkit-center">`, "x", "text-align", "-webkit-center", onehtml.StyleContext{}},
		{"text-align -webkit-left", `<div id=x style="text-align:-webkit-left">`, "x", "text-align", "-webkit-left", onehtml.StyleContext{}},
		{"text-align -webkit-right", `<div id=x style="text-align:-webkit-right">`, "x", "text-align", "-webkit-right", onehtml.StyleContext{}},
		{"center element", `<center id=x>x</center>`, "x", "text-align", "-webkit-center", onehtml.StyleContext{}},
		{"caption element", `<table><caption id=x>x</caption></table>`, "x", "text-align", "-webkit-center", onehtml.StyleContext{}},
		{"th centred", `<table><tr><th id=x>x</table>`, "x", "text-align", "center", onehtml.StyleContext{}},
		{"th follows the table alignment", `<table style="text-align:right"><tr><th id=x>x</table>`, "x", "text-align", "right", onehtml.StyleContext{}},
		{"td not centred", `<table><tr><td id=x>x</table>`, "x", "text-align", "start", onehtml.StyleContext{}},

		// Text 3, text-indent: hanging and each-line.
		{"text-indent hanging", `<div id=x style="text-indent:2em hanging">`, "x", "text-indent", "32px hanging", onehtml.StyleContext{}},
		{"text-indent each-line", `<div id=x style="text-indent:20px each-line">`, "x", "text-indent", "20px each-line", onehtml.StyleContext{}},
		{"text-indent both", `<div id=x style="text-indent:10% hanging each-line">`, "x", "text-indent", "10% hanging each-line", onehtml.StyleContext{}},
		{"text-indent both reversed", `<div id=x style="text-indent:each-line hanging 4em">`, "x", "text-indent", "64px hanging each-line", onehtml.StyleContext{}},
		{"text-indent twice", `<div id=x style="text-indent:4em;text-indent:hanging hanging 2em">`, "x", "text-indent", "64px", onehtml.StyleContext{}},

		// Fonts 4, font: system fonts, as Chrome 156 reports them on Linux.
		{"font caption family", `<p id=x style="font:caption">`, "x", "font-family", "Arial", onehtml.StyleContext{}},
		{"font menu size", `<p id=x style="font:menu">`, "x", "font-size", "16px", onehtml.StyleContext{}},
		{"font status-bar weight", `<p id=x style="font:status-bar">`, "x", "font-weight", "400", onehtml.StyleContext{}},

		// Color Adjust 1: the color scheme of an element decides its system
		// colors; the host's preference does not unless the page allows it.
		{"system color without scheme under a dark host", `<div id=x style="color:Canvas">`, "x", "color", "rgb(255, 255, 255)", dark},
		{"system color text without scheme under a dark host", `<div id=x style="color:CanvasText">`, "x", "color", "rgb(0, 0, 0)", dark},
		{"color-scheme normal under a dark host", `<div id=x style="color-scheme:normal;color:Canvas">`, "x", "color", "rgb(255, 255, 255)", dark},
		{"color-scheme dark under a light host", `<div id=x style="color-scheme:dark;color:Canvas">`, "x", "color", "rgb(18, 18, 18)", onehtml.StyleContext{}},
		{"color-scheme dark field", `<div id=x style="color-scheme:dark;color:Field">`, "x", "color", "rgb(59, 59, 59)", onehtml.StyleContext{}},
		{"color-scheme light dark under a light host", `<div id=x style="color-scheme:light dark;color:Canvas">`, "x", "color", "rgb(255, 255, 255)", onehtml.StyleContext{}},
		{"color-scheme light dark under a dark host", `<div id=x style="color-scheme:light dark;color:Canvas">`, "x", "color", "rgb(18, 18, 18)", dark},
		{"color-scheme dark light-dark", `<div id=x style="color-scheme:dark;color:light-dark(red, blue)">`, "x", "color", "rgb(0, 0, 255)", onehtml.StyleContext{}},
		{"light-dark without scheme under a dark host", `<div id=x style="color:light-dark(red, blue)">`, "x", "color", "rgb(255, 0, 0)", dark},
		{"color-scheme inherited", `<div style="color-scheme:dark"><p id=x style="color:Canvas">x</p></div>`, "x", "color", "rgb(18, 18, 18)", onehtml.StyleContext{}},
		{"color-scheme only last", `<div id=x style="color-scheme:only dark">`, "x", "color-scheme", "dark only", onehtml.StyleContext{}},
		{"color-scheme unknown word", `<div id=x style="color-scheme:foo">`, "x", "color-scheme", "foo", onehtml.StyleContext{}},
		{"root color follows its scheme", `<html style="color-scheme:dark"><body id=x>`, "x", "color", "rgb(255, 255, 255)", onehtml.StyleContext{}},
		{"initial color of a dark element stays inherited", `<div style="color-scheme:dark"><p id=x>x</p></div>`, "x", "color", "rgb(0, 0, 0)", onehtml.StyleContext{}},

		// Color 4, 6.3: deprecated system colors stand for system colors.
		{"ActiveBorder", `<div id=x style="color:ActiveBorder">`, "x", "color", "rgb(0, 0, 0)", onehtml.StyleContext{}},
		{"AppWorkspace", `<div id=x style="color:AppWorkspace">`, "x", "color", "rgb(255, 255, 255)", onehtml.StyleContext{}},
		{"Background", `<div id=x style="color:Background">`, "x", "color", "rgb(255, 255, 255)", onehtml.StyleContext{}},
		{"ButtonHighlight", `<div id=x style="color:ButtonHighlight">`, "x", "color", "rgb(239, 239, 239)", onehtml.StyleContext{}},
		{"CaptionText", `<div id=x style="color:CaptionText">`, "x", "color", "rgb(0, 0, 0)", onehtml.StyleContext{}},
		{"InfoBackground", `<div id=x style="color:InfoBackground">`, "x", "color", "rgb(255, 255, 255)", onehtml.StyleContext{}},
		{"Menu", `<div id=x style="color:Menu">`, "x", "color", "rgb(255, 255, 255)", onehtml.StyleContext{}},
		{"ThreeDFace", `<div id=x style="color:ThreeDFace">`, "x", "color", "rgb(239, 239, 239)", onehtml.StyleContext{}},
		{"Window", `<div id=x style="color:Window">`, "x", "color", "rgb(255, 255, 255)", onehtml.StyleContext{}},
		{"WindowText", `<div id=x style="color:WindowText">`, "x", "color", "rgb(0, 0, 0)", onehtml.StyleContext{}},
		{"deprecated in dark scheme", `<div id=x style="color-scheme:dark;color:Menu">`, "x", "color", "rgb(18, 18, 18)", onehtml.StyleContext{}},
		{"ButtonBorder", `<div id=x style="color:ButtonBorder">`, "x", "color", "rgb(0, 0, 0)", onehtml.StyleContext{}},
		{"Highlight", `<div id=x style="color:Highlight">`, "x", "color", "rgba(0, 65, 198, 0.8)", onehtml.StyleContext{}},
		{"SelectedItem", `<div id=x style="color:SelectedItem">`, "x", "color", "rgb(25, 103, 210)", onehtml.StyleContext{}},
		{"GrayText", `<div id=x style="color:GrayText">`, "x", "color", "rgb(128, 128, 128)", onehtml.StyleContext{}},

		// HTML, Rendering, tables: the border attribute is read as an integer.
		{"table border 05", `<table id=x border=05>`, "x", "border-top-style", "outset", onehtml.StyleContext{}},
		{"table border 05 width", `<table id=x border=05>`, "x", "border-top-width", "5px", onehtml.StyleContext{}},
		{"table border leading space zero", `<table id=x border=" 0">`, "x", "border-top-style", "none", onehtml.StyleContext{}},
		{"table border zero px", `<table id=x border=0px>`, "x", "border-top-style", "none", onehtml.StyleContext{}},
		{"td border 05", `<table border=05><tr><td id=x>`, "x", "border-top-style", "inset", onehtml.StyleContext{}},
		{"td border plus zero", `<table border=+0><tr><td id=x>`, "x", "border-top-style", "none", onehtml.StyleContext{}},
		{"frame beats border", `<table id=x border=1 frame=void>`, "x", "border-top-style", "hidden", onehtml.StyleContext{}},

		// Values browsers write differently from the bare computed value.
		{"font-family multi-word quoted", `<div id=x style="font-family:Open Sans, fantasy">`, "x", "font-family", `"Open Sans", fantasy`, onehtml.StyleContext{}},
		{"font-family escaped identifier quoted", `<div id=x style="font-family:\31 23">`, "x", "font-family", `"123"`, onehtml.StyleContext{}},
		{"font-family quoted single word bare", `<div id=x style="font-family:'Carlito'">`, "x", "font-family", "Carlito", onehtml.StyleContext{}},
		{"font-stretch keyword", `<div id=x style="font-stretch:semi-expanded">`, "x", "font-stretch", "112.5%", onehtml.StyleContext{}},
		{"font-stretch initial", `<div id=x>`, "x", "font-stretch", "100%", onehtml.StyleContext{}},
		{"line-height number is px", `<div id=x style="line-height:1.5">`, "x", "line-height", "24px", onehtml.StyleContext{}},
		{"line-height number inherits as a number", `<div style="line-height:1.5;font-size:20px"><b id=x style="font-size:10px">y</b></div>`, "x", "line-height", "15px", onehtml.StyleContext{}},
		{"line-height from font shorthand", `<div id=x style="font:100 xx-large/2 serif">`, "x", "line-height", "64px", onehtml.StyleContext{}},
		{"animation-duration initial", `<div id=x>`, "x", "animation-duration", "0s", onehtml.StyleContext{}},
		{"animation-duration auto with a scroll timeline", `<div id=x style="animation-timeline:scroll()">`, "x", "animation-duration", "auto", onehtml.StyleContext{}},
		{"animation-delay ms", `<div id=x style="animation-delay:100ms">`, "x", "animation-delay", "0.1s", onehtml.StyleContext{}},
		{"background-position-x right offset", `<div id=x style="background-position:right 10px top 5%">`, "x", "background-position-x", "calc(100% - 10px)", onehtml.StyleContext{}},
		{"background-position-y keyword", `<div id=x style="background-position:left bottom">`, "x", "background-position-y", "100%", onehtml.StyleContext{}},
		{"background-position calc order", `<div id=x style="background-position-x:calc(10px + 5%)">`, "x", "background-position-x", "calc(5% + 10px)", onehtml.StyleContext{}},
		{"registered angle in degrees", `<style>@property --a{syntax:'<angle>';inherits:false;initial-value:0.5turn}</style><div id=x>`, "x", "--a", "180deg", onehtml.StyleContext{}},
		{"registered time in seconds", `<style>@property --t{syntax:'<time>';inherits:false;initial-value:1s}</style><div id=x style="--t:500ms">`, "x", "--t", "0.5s", onehtml.StyleContext{}},
		{"registered em uses own font size", `<style>@property --l{syntax:'<length>';inherits:false;initial-value:0px}</style><div id=x style="font-size:10px;--l:2em">`, "x", "--l", "20px", onehtml.StyleContext{}},
		{"button padding and cursor", `<button id=x>`, "x", "padding-left", "6px", onehtml.StyleContext{}},
		{"text input cursor", `<input id=x>`, "x", "cursor", "text", onehtml.StyleContext{}},
		{"textarea resizes both ways", `<textarea id=x></textarea>`, "x", "resize", "both", onehtml.StyleContext{}},
		{"progress is inline-block", `<progress id=x></progress>`, "x", "display", "inline-block", onehtml.StyleContext{}},
		{"length keeps six significant digits", `<small id=x>x</small>`, "x", "font-size", "13.3333px", onehtml.StyleContext{}},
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

// align-self keeps anchor-center, which only the items properties refuse.
func TestAnchorCenterOnSelf(t *testing.T) {
	doc, st := styled(t, `<div id=x style="align-self:anchor-center;justify-self:anchor-center;justify-items:anchor-center">`, onehtml.StyleContext{})
	cs := st.ComputedStyle(byID(t, doc, "x"))
	for prop, want := range map[string]string{"align-self": "anchor-center", "justify-self": "anchor-center", "justify-items": "legacy"} {
		if got := cs.Get(prop); got != want {
			t.Errorf("%s = %q, want %q", prop, got, want)
		}
	}
}

// The ex, ch, cap and ic units follow the metrics the caller supplies and
// fall back to estimates for what it leaves out (Values 4, 6.1.1).
func TestFontMetricsHook(t *testing.T) {
	const page = `<style>
html{font-size:20px;font-family:Sans}
#a{margin-left:2ex;margin-right:3ch;padding-left:1cap;padding-right:1ic}
#b{font-family:Mono, serif;margin-left:2ex;margin-right:2rex;width:10rch}
#c{font-family:Sans;font-weight:700;margin-left:1ex}
#d{font-size:2ex}
#e{margin-left:calc(1ex + 1ch)}
</style><div id=a></div><div id=b></div><div id=c></div><div id=d></div><div id=e></div>`
	var queries []onehtml.FontQuery
	metrics := func(q onehtml.FontQuery) onehtml.FontMetrics {
		queries = append(queries, q)
		switch {
		case q.Families[0] == "Mono":
			return onehtml.FontMetrics{XHeight: 0.5, ZeroAdvance: 0.6, CapHeight: 0.7}
		case q.Weight == 700:
			return onehtml.FontMetrics{XHeight: 0.6}
		}
		return onehtml.FontMetrics{XHeight: 0.4, ZeroAdvance: 0.5, CapHeight: 0.65, IdeographAdvance: 0.9}
	}
	doc, err := onehtml.ParseBytes([]byte(page))
	if err != nil {
		t.Fatal(err)
	}
	st := doc.Style(onehtml.WithFontMetrics(metrics))
	get := func(id, prop string) string { return st.ComputedStyle(byID(t, doc, id)).Get(prop) }
	for _, c := range []struct{ id, prop, want string }{
		{"a", "margin-left", "16px"},  // 2ex of a 0.4em x-height at 20px
		{"a", "margin-right", "30px"}, // 3ch, zero advance 0.5em
		{"a", "padding-left", "13px"}, // 1cap
		{"a", "padding-right", "18px"},
		{"b", "margin-left", "20px"},  // Mono: 0.5em
		{"b", "margin-right", "16px"}, // 2rex from the root font: 0.4em
		{"b", "width", "100px"},       // 10rch: 0.5em of the root
		{"c", "margin-left", "12px"},  // weight 700 is asked for
		{"d", "font-size", "16px"},    // font-size in ex is of the parent's font
		{"e", "margin-left", "18px"},
	} {
		if got := get(c.id, c.prop); got != c.want {
			t.Errorf("#%s %s = %q, want %q", c.id, c.prop, got, c.want)
		}
	}
	// Mono has no ideograph advance: ic keeps the estimate of one em.
	if got, want := queries[0].Families[0], "Sans"; got != want {
		t.Errorf("first query asked for %v, want %s", queries[0].Families, want)
	}
	n := len(queries)
	get("a", "margin-left")
	get("a", "margin-right")
	if len(queries) != n {
		t.Errorf("a repeated query asked the function again: %d, then %d", n, len(queries))
	}

	// Without the hook, or where it answers zero, the estimates stay.
	doc2, st2 := styled(t, `<div id=x style="font-size:20px;margin-left:2ex;margin-right:2ch;padding-left:1cap;padding-right:1ic">`, onehtml.StyleContext{})
	cs := st2.ComputedStyle(byID(t, doc2, "x"))
	for prop, want := range map[string]string{"margin-left": "20px", "margin-right": "20px", "padding-left": "14px", "padding-right": "20px"} {
		if got := cs.Get(prop); got != want {
			t.Errorf("no hook: %s = %q, want %q", prop, got, want)
		}
	}
	st3 := doc2.Style(onehtml.WithFontMetrics(func(onehtml.FontQuery) onehtml.FontMetrics { return onehtml.FontMetrics{} }))
	if got := st3.ComputedStyle(byID(t, doc2, "x")).Get("margin-left"); got != "20px" {
		t.Errorf("zero metrics: margin-left = %q, want the estimate 20px", got)
	}
}

// A declaration whose var() leaves it without a value is reported, per
// element, as invalid at computed-value time (Custom Properties 1, 3.1).
func TestInvalidDeclarations(t *testing.T) {
	const page = `<style>
@property --len{syntax:'<length>';inherits:false;initial-value:1px}
#a{--x:3em;width:var(--x) var(--x);color:red}
#b{--len:blue;height:var(--missing);margin:var(--none)}
#c{--ref:var(--nowhere);padding-left:var(--ok);--ok:4px}
#d{width:var(--fine, 5px)}
@media print{#d{width:var(--x)}}
</style><p id=a><p id=b><p id=c><p id=d><p id=e style="width:var(--z)">`
	doc, st := styled(t, page, onehtml.StyleContext{})
	got := map[string][]string{}
	for n, d := range st.InvalidDeclarations() {
		id, _ := n.Get("id")
		got[id] = append(got[id], d.Property+":"+d.Value+":"+d.Source.Kind.String())
	}
	want := map[string]string{
		"a": "width:var(--x) var(--x):sheet",
		"b": "height:var(--missing):sheet|margin:var(--none):sheet|--len:blue:sheet",
		"c": "--ref:var(--nowhere):sheet",
		"e": "width:var(--z):inline",
	}
	for id, w := range want {
		if g := strings.Join(got[id], "|"); g != w {
			t.Errorf("#%s: invalid %q, want %q", id, g, w)
		}
	}
	if len(got["d"]) != 0 {
		t.Errorf("#d is valid, got %v", got["d"])
	}
	if got := st.ComputedStyle(byID(t, doc, "a")).InvalidDeclarations(); len(got) != 1 || got[0].Source.Selector != "#a" {
		t.Errorf("a's report: %+v", got)
	}
	if (*onehtml.ComputedStyle)(nil).InvalidDeclarations() != nil {
		t.Error("a nil style has no invalid declarations")
	}
}
